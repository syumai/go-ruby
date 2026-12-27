package p89

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p79"
	"math"
	"unsafe"
)

func Fn505(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, cr, cs, ct, cu, cv, K, cw, cx, cy, cz, cA, S, a5, bz, bA int32
	var H, cB, cC, cD, cE, cF, cG, cH, e, cI, cJ, bB, aJ, c, cK, bC int32
	var bD, bE, bF, a6, I, L, cL, bG, cM, cN, o, cO, cP, bH, bI, a7 int32
	var Y, Z, cQ, aK, a8, a9, cR, bJ, cS, cT, bK, cU, ba, cV, bL, cW int32
	var u, aL, bM, bb, cX, aa, cY, bN, cZ, c0, c1, c2, c3, bc, c4, c5 int32
	var c6, aM, T, bO, c7, c8, c9, da, db, dc, dd, bP, de, df, bQ, U int32
	var dg, bR, dh, di, J, dj, bS, bT, dk, dl, bd, bU, aN, be, ab, bf int32
	var bV, bW, dm, bg, dn, bX, bh, do, dp, dq, dr, ds, dt, bi, du, dv int32
	var dw, bY, dx, aO, dy, bZ, dz, dA, N, dB, dC, b0, b1, aP, v, dD int32
	var ac, dE, b2, dF, dG, dH, w, dI, b3, b4, b5, bj, O, dJ, dK, dL int32
	var p, dM, dN, b6, b7, bk, ad, ae, dO, aQ, bl, bm, dP, dQ, dR, b8 int32
	var dS, bn, dT, b9, dU, aR, af, ag, ah, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, aS, d3, d4, d5, d6, d7, d8, d9, ea, ca, cb, eb, ec, cc, ed int32
	var ee, ef, eg, eh, ei, cd, ej, ek, el, em, en, ce, eo, aT, ep, eq int32
	var er, es, bo, et, P, s, cf, t, eu, aU, ev, x, ew, cg, ex, ey int32
	var ez, eA, eB, eC, q, eD, eE, ch, ci, bp, ai, aj, eF, aV, bq, br int32
	var eG, eH, eI, cj, eJ, bs, eK, ck, eL, ak, al, am, an, eM, eN, eO int32
	var eP, eQ, bt, eR, aW, bu, ao, ap, eS, eT, eU, aq, eV, cl, eW, eX int32
	var cm, aX, ar, eY, bv, eZ, e0, aY, e1, e2, e3, cn, y, C, D, E int32
	var e4, V, as, at, au, e5, e6, e7, W, av, aw, ax, e8, e9, fa, ay int32
	var aZ, a0, a1, a2, fb, fc, fd, f, g, h, i, j, k, fe, ff, fg int32
	var fh, fi, fj, Q, fk, fl, fm int32
	var co, fn, fo, bw, d, z, R, A, bx, az, aA, fp, r, cp, B, by int64
	var aB, fq, aC, aD, aE, cq, F, G, aF, aG, aH, aI, a3, a4, l, n int64
	X = 0
	co = 0
	cr = m.G1
	if cr == 2 {
		goto i
	}
	S = l0
	a5 = X
	bz = X
	bA = X
	H = X
	bw = co
	d = co
j:
	cB = m.G1
	if cB == 2 {
		goto k
	}
	e = X
l:
	cI = m.G1
	if cI == 0 {
		goto m
	}
	aJ = bz
	c = bA
n:
	cK = m.G1
	if cK == 0 {
		goto o
	}
	a6 = S
	I = a5
	L = aJ
	z = bw
p:
	cL = m.G1
	bG = 0
	if base.B2i32(cL == bG)|base.B2i32(e == bG) != 0 {
		goto q
	}
	o = a6
r:
	cO = m.G1
	if cO == 0 {
		goto s
	}
	a7 = I
	Y = L
	Z = H
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	a9 = a7
v:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	bK = a9
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	u = o
	aL = bK
	bM = Y
	bb = Z
	R = z
B:
	cX = m.G1
	if cX != 0 {
		goto C
	}
	aa = c + 44
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aO = bb
F:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	N = aL
H:
	dB = m.G1
	if dB == 0 {
		goto I
	}
	aP = aa
	v = aO
J:
	dD = m.G1
	if dD == 0 {
		goto K
	}
	ac = aP
L:
	dE = m.G1
	if ac != 0 {
		goto M
	}
	b2 = 1
N:
	if b2 != 0 {
		goto O
	}
	aR = u
	af = N
	ag = ac
	ah = v
	bx = R
P:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
	aT = aR
R:
	ep = m.G1
	if ep != 0 {
		goto S
	}
	az = base.I64_extend_i32_u(aT)
T:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
	bo = aT
V:
	et = m.G1
	if et == 0 {
		y = bo
		C = af
		D = ag
		E = ah
		F = az
		G = d
		goto b
	}
	P = bo
	s = af
	cf = ag
	t = ah
	aA = az
W:
	eu = m.G1
	if eu != 0 {
		goto X
	}
	aU = base.B2i32(8 < uint32(t))
Y:
	ev = m.G1
	if ev == 0 {
		goto Z
	}
	x = aU
aa:
	ew = m.G1
	if x != 0 {
		goto ab
	}
	cg = 1
ac:
	if cg != 0 {
		goto ad
	}
	ak = P
	al = s
	am = x
	an = t
	by = aA
	aB = d
ae:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 12) != 0 {
		goto af
	}
	aC = by
ag:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 13) != 0 {
		goto ah
	}
	bt = ak
ai:
	eR = m.G1
	if eR == 0 {
		y = bt
		C = al
		D = am
		E = an
		F = aC
		G = aB
		goto b
	}
	aW = bt
	bu = al
	ao = am
	ap = an
	aD = aC
	aE = aB
aj:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 14) != 0 {
		goto ak
	}
	aq = aW
al:
	eV = m.G1
	if eV == 0 {
		goto am
	}
	aX = aq
	ar = bu
an:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 15) != 0 {
		goto ao
	}
ap:
	e0 = m.G1
	if e0 == 0 {
		goto aq
	}
	aY = aX
ar:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 16) != 0 {
		goto as
	}
	cn = aY
at:
	y = cn
	C = ar
	D = ao
	E = ap
	F = aD
	G = aE
b:
	e4 = m.G1
	if e4 == 0 {
		goto au
	}
	V = y
	as = C
	at = D
	au = E
	aF = F
	aG = G
c:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 17) != 0 {
		goto av
	}
aw:
	e7 = m.G1
	if e7 == 0 {
		goto ax
	}
	W = V
	av = as
	aw = at
	ax = au
	aH = aF
	aI = aG
d:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 18) != 0 {
		goto ay
	}
az:
	fa = m.G1
	if fa == 0 {
		goto aA
	}
	ay = W
	aZ = av
	a0 = aw
	a1 = c
	a2 = ax
	a3 = aH
	a4 = aI
e:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 19) != 0 {
		goto aB
	}
aC:
	fd = m.G1
	if fd == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 36
	cv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	cx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fn = *(*int64)(unsafe.Add(a, uint32(K)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(K)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+24))
	fo = *(*int64)(unsafe.Add(a, uint32(K)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	S = cw
	a5 = cA
	bz = cx
	bA = cy
	H = cz
	bw = fn
	d = fo
	goto j
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = k
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(Q)+28)) = n
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 36
	m.StepsLeft = b
	return 0
k:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	e = cH
	goto l
m:
	cJ = m.G0
	bB = cJ - 48
	m.G0 = bB
	aJ = base.B2i32(S&1 == 0)
	c = bB
	goto n
o:
	if aJ != 0 {
		u = S
		aL = a5
		bM = aJ
		bb = H
		R = bw
		goto B
	}
	bC = S >> 1
	bD = S >> 31
	bE = bC ^ bD
	bF = bE - bD
	a6 = bF
	I = bC
	L = bE
	z = base.I64_extend_i32_u(bF)
	goto p
q:
	m.StepsLeft = b - 1
	cM = Fn528(m, z)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		f = a6
		g = I
		h = L
		i = c
		j = H
		l = z
		n = d
		k = 0
		goto a
	}
	o = cM
	goto r
s:
	if 0 <= I {
		y = o
		C = I
		D = L
		E = H
		F = z
		G = d
		goto b
	}
	if o == 0 {
		V = o
		as = I
		at = L
		au = H
		aF = z
		aG = d
		goto c
	}
	if o&3 != 0 {
		V = o
		as = I
		at = L
		au = H
		aF = z
		aG = d
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(o)))
	if cP&31 != 12 {
		V = o
		as = I
		at = L
		au = H
		aF = z
		aG = d
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bI = bH & -2
	a7 = bI
	Y = bI
	Z = bH
	goto t
u:
	aK = a7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 17208896 {
		bK = aK
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	if a8 != 0 {
		aK = a8
		goto aE
	}
	a9 = a8
	goto v
w:
	m.StepsLeft = b - 1
	Fn3913(m, Y, 17208896)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	cS = m.G1
	if cS == bJ {
		f = o
		g = a9
		h = Y
		i = c
		j = Z
		l = z
		n = d
		k = bJ
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ba = o + 20
	if Z&1 != 0 {
		goto aF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	bL = cV
aG:
	cW = 65534
	*(*uint16)(unsafe.Add(a, uint32(bL)+12)) = uint16(cW)
	y = o
	C = ba
	D = Y
	E = Z
	F = z
	G = d
	goto b
aF:
	bL = ba
	goto aG
C:
	aa = bM
	goto D
E:
	bN = 0
	cZ = m.G1
	if cZ == 2 {
		goto aH
	}
	aM = u
	T = aa
	bO = bN
aI:
	c7 = m.G1
	if c7 == 2 {
		goto aJ
	}
	bP = bN
aK:
	de = m.G1
	if de == 0 {
		goto aL
	}
	U = bO
aM:
	dg = m.G1
	bR = 0
	if base.B2i32(dg == bR)|base.B2i32(bP == bR) != 0 {
		goto aN
	}
	J = aM
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dx = m.G1
	if dx == 1 {
		f = u
		g = aL
		h = aa
		i = c
		j = bb
		l = R
		n = d
		k = 2
		goto a
	}
	aO = bY
	goto F
aH:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aM = c4
	T = c6
	bO = c5
	goto aI
aQ:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aM
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = U
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bY = 0
	goto f
aJ:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bP = dd
	goto aK
aL:
	df = m.G0
	bQ = df - 16
	m.G0 = bQ
	U = bQ
	goto aM
aN:
	m.StepsLeft = b - 1
	dh = Fn5989(m, aM)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aQ
	}
	J = dh
	goto aO
aP:
	if J&1 != 0 {
		goto aR
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if bT&16384 == 0 {
		goto aS
	}
	bd = J + 12
	bU = int32(uint32(bT)>>15) & 511
aT:
	aN = bd
	be = bU<<2 + bd
aU:
	ab = be
	bf = aN - be
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(aN) {
		goto aW
	}
	bV = 4
	bW = ab - bV
	dm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dm == 0 {
		ab = bW
		bf = bf + bV
		goto aV
	}
aW:
	if ab == aN {
		goto aX
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	bX = base.I32_clz(dn)
	if T != 0 {
		goto aY
	}
aZ:
	bh = 0 - (bf + int32(uint32(bX)>>3))
g:
	m.G0 = U + 16
	bY = bh
	goto f
aR:
	bS = J >> 31
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = J>>1 ^ bS - bS
	aN = U + 12
	be = U + 16
	goto aU
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(J+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bd = dk
	bU = dl
	goto aT
aX:
	bg = 0
	if T == bg {
		bh = bg
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	bh = bg
	goto g
aY:
	*(*int32)(unsafe.Add(a, uint32(T))) = bX & 7
	goto aZ
G:
	bZ = 1
	m.StepsLeft = b - 1
	dz = Fn3198(m, u, bZ)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bZ {
		f = u
		g = aL
		h = aa
		i = c
		j = aO
		l = R
		n = d
		k = 3
		goto a
	}
	N = dz
	goto H
I:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b0 = 0
	b1 = aO + base.B2i32(dC == b0)&base.B2i32(N < b0)
	aP = base.B2i32(4 < uint32(b1))
	v = b1
	goto J
K:
	if aP != 0 {
		P = u
		s = N
		cf = aP
		t = v
		aA = R
		goto W
	}
	ac = base.B2i32(0 <= N)
	goto L
M:
	b2 = dE
	goto N
O:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 4) != 0 {
		goto a0
	}
	w = N
a1:
	dI = m.G1
	if dI == 0 {
		goto a2
	}
	bj = u
	O = ac
	A = R
a3:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 5) != 0 {
		goto a4
	}
	p = bj
a5:
	dM = m.G1
	if dM == 0 {
		goto a6
	}
	bk = w
	ad = O
	ae = v
a7:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
	bm = bk
a9:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 6) != 0 {
		goto ba
	}
bb:
	dR = m.G1
	if dR == 0 {
		goto bc
	}
	b8 = bm
bd:
	dS = m.G1
	if dS == 0 {
		goto be
	}
	aR = p
	af = b8
	ag = ad
	ah = ae
	bx = A
	goto P
a0:
	m.StepsLeft = b - 1
	dG = Fn5792(m, u)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = u
		g = N
		h = ac
		i = c
		j = v
		l = R
		n = d
		k = 4
		goto a
	}
	w = dG
	goto a1
a2:
	b3 = w >> 31
	b4 = w ^ b3
	b5 = b4 - b3
	bj = b5
	O = b4
	A = base.I64_extend_i32_u(b5)
	goto a3
a4:
	m.StepsLeft = b - 1
	dK = Fn528(m, A)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		f = bj
		g = w
		h = O
		i = c
		j = v
		l = A
		n = d
		k = 5
		goto a
	}
	p = dK
	goto a5
a6:
	if 0 <= w {
		y = p
		C = w
		D = O
		E = v
		F = A
		G = d
		goto b
	}
	if p == 0 {
		W = p
		av = w
		aw = O
		ax = v
		aH = A
		aI = d
		goto d
	}
	if p&3 != 0 {
		W = p
		av = w
		aw = O
		ax = v
		aH = A
		aI = d
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(p)))
	if dN&31 != 12 {
		W = p
		av = w
		aw = O
		ax = v
		aH = A
		aI = d
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b7 = b6 & -2
	bk = b7
	ad = b7
	ae = b6
	goto a7
a8:
	aQ = bk
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 17208896 {
		b8 = aQ
		goto bd
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	if bl != 0 {
		aQ = bl
		goto bf
	}
	bm = bl
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn3913(m, ad, 17208896)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		f = p
		g = bm
		h = ad
		i = c
		j = ae
		l = A
		n = d
		k = 6
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	bn = p + 20
	if ae&1 != 0 {
		goto bg
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bn)))
	b9 = dT
bh:
	dU = 65534
	*(*uint16)(unsafe.Add(a, uint32(b9)+12)) = uint16(dU)
	y = p
	C = bn
	D = ad
	E = ae
	F = A
	G = d
	goto b
bg:
	b9 = bn
	goto bh
Q:
	dW = m.G1
	if dW == 2 {
		goto bi
	}
	aS = aR
bj:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto bk
	}
	ca = 0
bl:
	if base.B2i32(d3 == 0)|base.B2i32(ca == 0) != 0 {
		goto bm
	}
	cc = aS
bn:
	ed = m.G1
	if ed == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eo = m.G1
	if eo == 1 {
		f = aR
		g = af
		h = ag
		i = c
		j = ah
		l = bx
		n = d
		k = 7
		goto a
	}
	aT = ce
	goto R
bi:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aS = d2
	goto bj
bp:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = cb
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + cd
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aS
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + cd
	ce = 0
	goto h
bk:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ca = ea
	goto bl
bm:
	cb = 0
	m.StepsLeft = b - 1
	eb = Fn5817(m, aS, cb)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bp
	}
	cc = eb
	goto bn
bo:
	ce = cc
	goto h
S:
	az = bx
	goto T
U:
	m.StepsLeft = b - 1
	er = Fn528(m, az)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = aT
		g = af
		h = ag
		i = c
		j = ah
		l = az
		n = d
		k = 8
		goto a
	}
	bo = er
	goto V
X:
	aU = cf
	goto Y
Z:
	if aU != 0 {
		aW = P
		bu = s
		ao = aU
		ap = t
		aD = aA
		aE = d
		goto aj
	}
	x = base.B2i32(0 <= s)
	goto aa
ab:
	cg = ew
	goto ac
ad:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 9) != 0 {
		goto bq
	}
	r = d
br:
	ez = m.G1
	if ez == 0 {
		goto bs
	}
	B = aA
bt:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 10) != 0 {
		goto bu
	}
	q = P
bv:
	eD = m.G1
	if eD == 0 {
		goto bw
	}
	bp = s
	ai = x
	aj = t
bx:
	eF = m.G1
	if eF == 0 {
		goto by
	}
	br = bp
bz:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 11) != 0 {
		goto bA
	}
bB:
	eI = m.G1
	if eI == 0 {
		goto bC
	}
	cj = br
bD:
	eJ = m.G1
	if eJ == 0 {
		goto bE
	}
	ak = q
	al = cj
	am = ai
	an = aj
	by = B
	aB = r
	goto ae
bq:
	m.StepsLeft = b - 1
	fp = Fn5819(m, P)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = P
		g = s
		h = x
		i = c
		j = t
		l = aA
		n = d
		k = 9
		goto a
	}
	r = fp
	goto br
bs:
	cp = r >> 63
	B = cp ^ r - cp
	goto bt
bu:
	m.StepsLeft = b - 1
	eB = Fn528(m, B)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = P
		g = s
		h = x
		i = c
		j = t
		l = B
		n = r
		k = 10
		goto a
	}
	q = eB
	goto bv
bw:
	if 0 <= r {
		y = q
		C = s
		D = x
		E = t
		F = B
		G = r
		goto b
	}
	if q == 0 {
		ay = q
		aZ = s
		a0 = x
		a1 = c
		a2 = t
		a3 = B
		a4 = r
		goto e
	}
	if q&3 != 0 {
		ay = q
		aZ = s
		a0 = x
		a1 = c
		a2 = t
		a3 = B
		a4 = r
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if eE&31 != 12 {
		ay = q
		aZ = s
		a0 = x
		a1 = c
		a2 = t
		a3 = B
		a4 = r
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ci = ch & -2
	bp = ci
	ai = ci
	aj = ch
	goto bx
by:
	aV = bp
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == 17208896 {
		cj = aV
		goto bD
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	if bq != 0 {
		aV = bq
		goto bF
	}
	br = bq
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn3913(m, ai, 17208896)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = q
		g = br
		h = ai
		i = c
		j = aj
		l = B
		n = r
		k = 11
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	bs = q + 20
	if aj&1 != 0 {
		goto bG
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bs)))
	ck = eK
bH:
	eL = 65534
	*(*uint16)(unsafe.Add(a, uint32(ck)+12)) = uint16(eL)
	y = q
	C = bs
	D = ai
	E = aj
	F = B
	G = r
	goto b
bG:
	ck = bs
	goto bH
af:
	m.StepsLeft = b - 1
	fq = Fn5820(m, ak)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		f = ak
		g = al
		h = am
		i = c
		j = an
		l = by
		n = aB
		k = 12
		goto a
	}
	aC = fq
	goto ag
ah:
	m.StepsLeft = b - 1
	eP = Fn528(m, aC)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = ak
		g = al
		h = am
		i = c
		j = an
		l = aC
		n = aB
		k = 13
		goto a
	}
	bt = eP
	goto ai
ak:
	m.StepsLeft = b - 1
	eT = Fn3187(m, aW, 10)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = aW
		g = bu
		h = ao
		i = c
		j = ap
		l = aD
		n = aE
		k = 14
		goto a
	}
	aq = eT
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aq
	cl = aq + 16
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if eW&32 != 0 {
		goto bI
	}
	cm = cl
bJ:
	aX = c + 24
	ar = cm
	goto an
bI:
	eX = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = eX
	goto bJ
ao:
	bv = 1
	m.StepsLeft = b - 1
	Fn510(m, aX, ar, bv, bv)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bv {
		f = aX
		g = ar
		h = ao
		i = c
		j = ap
		l = aD
		n = aE
		k = 15
		goto a
	}
	goto ap
aq:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cq
	aY = c + 8
	goto ar
as:
	m.StepsLeft = b - 1
	e2 = Fn511(m, aY)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = aY
		g = ar
		h = ao
		i = c
		j = ap
		l = aD
		n = aE
		k = 16
		goto a
	}
	cn = e2
	goto at
au:
	m.G0 = c + 48
	m.StepsLeft = b
	return y
av:
	m.StepsLeft = b - 1
	Fn3914(m, V, 16851092)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		f = V
		g = as
		h = at
		i = c
		j = au
		l = aF
		n = aG
		k = 17
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn3914(m, W, 16851092)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		f = W
		g = av
		h = aw
		i = c
		j = ax
		l = aH
		n = aI
		k = 18
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn3914(m, ay, 16851092)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		f = ay
		g = aZ
		h = a0
		i = a1
		j = a2
		l = a3
		n = a4
		k = 19
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, bl, bm, bn, bo, bp, f, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, b, y, k, N, aC, aD, aE, O, z, A, bA, bB, bC, bD, bE int32
	var bF, bG, B, bH, bI, aF, C, P, e, Q, c, bJ, bK, r, bL, aG int32
	var bM, aH, aI, bN, bO, R, bP, aJ, bQ, S, bR, aK, bS, bT, s, aL int32
	var aM, bU, bV, bW, aN, t, T, U, bX, aO, bY, V, bZ, b0, D, b1 int32
	var aP, aQ, aR, b2, g, l, E, W, X, b3, u, v, b4, b5, F, Y int32
	var b6, Z, aS, aa, b7, b8, n, b9, aT, ab, ca, cb, cc, aU, ac, cd int32
	var aV, ce, o, ad, G, aW, cf, aX, cg, ae, aY, ch, aZ, ci, af, a0 int32
	var cj, a1, ck, ag, a2, cl, ah, ai, cm, aj, cn, co, H, ak, al, cp int32
	var a3, cq, cr, w, cs, a4, ct, I, cu, cv, cw, J, am, cx, an, a5 int32
	var ao, cy, cz, p, cA, a6, ap, cB, cC, cD, a7, a8, q, a9, aq, ba int32
	var cE, bb, cF, ar, bc, cG, bd, cH, as, be, cI, bf, cJ, K, cK, cL int32
	var cM, at, cN, cO, cP, au, cQ, x, cR, cS, cT, cU, av, cV, bg, cW int32
	var i, cX, bh, L, cY, bi, bj, cZ, aw, ax, ay, az, aA, aB, c0, c1 int32
	var c2, c3, c4, c5, h, c6, c7, c8 int32
	var bk, c9, da, db, dc int64
	j = 0
	bl = m.G1
	if bl == 2 {
		goto h
	}
	b = l0
	y = l1
	k = l2
	N = l3
	aC = j
	aD = j
	aE = j
	O = j
	z = j
	A = j
i:
	bA = m.G1
	if bA == 2 {
		goto j
	}
	B = j
k:
	bH = m.G1
	if bH == 0 {
		goto l
	}
	e = aC
	Q = aD
	c = aE
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	r = Q
o:
	bL = m.G1
	if r != 0 {
		goto p
	}
	aG = 1
q:
	if aG != 0 {
		goto r
	}
	aJ = r
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	t = e
	T = aJ
	U = O
u:
	bX = m.G1
	if t != 0 {
		goto v
	}
	aO = 1
w:
	if aO != 0 {
		goto x
	}
	aR = t
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	g = U
	l = z
	E = A
A:
	W = aR
	X = T
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	ak = W
	al = X
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(B == 2) != 0 {
		goto D
	}
	w = ak
E:
	cs = m.G1
	if w != 0 {
		goto F
	}
	a4 = 1
G:
	if a4 == 0 {
		W = w
		X = al
		goto e
	}
	ct = m.G1
	if ct == 0 {
		i = w
		goto a
	}
	I = w
H:
	cu = m.G1
	if cu == 0 {
		goto I
	}
	au = I
f:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	av = au
K:
	cV = m.G1
	if cV == 0 {
		goto L
	}
	bg = av
M:
	cW = m.G1
	if cW == 0 {
		goto N
	}
O:
	i = bg
a:
	cX = m.G1
	if cX == 0 {
		goto P
	}
	L = i
b:
	cY = m.G1
	if cY != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	bi = 1
R:
	bj = bi
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 40
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	by = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bq
	y = bz
	k = br
	N = bs
	aC = bt
	aD = bu
	aE = bv
	O = bw
	z = bx
	A = by
	goto i
c:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aB
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aA
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 40
	m.StepsLeft = d
	return 0
j:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	B = bG
	goto k
l:
	bI = m.G0
	aF = 16
	C = bI - aF
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	m.StepsLeft = d - 1
	P = Fn9751(m, aF)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = P
	e = P
	Q = base.B2i32(P == 0)
	c = C
	goto m
n:
	if Q != 0 {
		av = e
		goto K
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 16
	*(*int64)(unsafe.Add(a, uint32(e))) = bk
	bK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	r = bK
	goto o
p:
	aG = bL
	goto q
r:
	bM = m.G1
	aH = 0
	if base.B2i32(bM == aH)|base.B2i32(B == aH) != 0 {
		goto U
	}
	R = r
V:
	bP = m.G1
	if bP|R == 0 {
		i = e
		goto a
	}
	aJ = R
	goto s
U:
	aI = 1
	m.StepsLeft = d - 1
	bN = Fn684(m, b, aI)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == aI {
		aw = e
		ax = r
		ay = O
		az = z
		aA = A
		aB = 0
		goto c
	}
	R = bN
	goto V
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bR == 33 {
		s = 1
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + s
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
		aM = e + s
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aL)
		bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU + s
		bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV + s
		bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
		aN = bW - s
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
		t = aN
		T = aL
		U = aM
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16976873
	if y != 0 {
		goto W
	}
	aK = 16861877
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	c9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	da = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	bT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	i = e
	goto a
W:
	aK = 16864299
	goto X
v:
	aO = bX
	goto w
x:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(B == 1) != 0 {
		goto Y
	}
	D = t
Z:
	b1 = m.G1
	if b1 == 0 {
		goto aa
	}
	aQ = D
ab:
	aR = aQ
	goto y
Y:
	V = 1
	m.StepsLeft = d - 1
	bZ = Fn684(m, b, V)
	a = m.M
	d = m.StepsLeft
	b0 = m.G1
	if b0 == V {
		aw = t
		ax = T
		ay = U
		az = z
		aA = A
		aB = V
		goto c
	}
	D = bZ
	goto Z
aa:
	aP = base.B2i32(D == 0)
	if D == 0 {
		i = aP
		goto a
	}
	aQ = aP
	goto ab
z:
	g = c + 8
	l = c + 12
	E = b + 112
	goto A
B:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((v-48)&255) < 10 {
		goto d
	}
	if uint32((v&223-65)&255) < 26 {
		goto d
	}
	switch v - 33 {
	case 0:
		I = u
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		au = u
		goto f
	case 12:
		goto d
	default:
	}
	if v != 95 {
		au = u
		goto f
	}
d:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(b4) <= uint32(b5+5) {
		goto ac
	}
	o = u
	ad = v
ad:
	if base.I32_extend8_s(ad) < 0 {
		goto ae
	}
	ag = o
af:
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + a2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah + a2
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cl)
	ai = ah
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm + aj
	cn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn + aj
	co = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = co - aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	if H != 0 {
		W = H
		X = ai
		goto e
	}
	ak = H
	al = ai
	goto C
ac:
	F = c + 4
	Y = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	aS = (b6 - Z) << (uint(Y) % 32)
	if uint32(aS) <= uint32(Y) {
		goto ah
	}
	aa = aS
ai:
	if Z != 0 {
		goto aj
	}
	m.StepsLeft = d - 1
	b8 = Fn9751(m, aa)
	a = m.M
	d = m.StepsLeft
	n = b8
ak:
	if n == 0 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = b9 - aT
	if ab != 0 {
		goto am
	}
an:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + (ca - aT)
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n + (cb-cc)<<(uint(aU)%32)
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	ac = aU
ao:
	cd = base.B2i32(ac == 0)
	if ac == 0 {
		bg = cd
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	o = aV
	ad = ce
	goto ad
ah:
	aa = Y
	goto ai
aj:
	m.StepsLeft = d - 1
	b7 = Fn9754(m, Z, aa)
	a = m.M
	d = m.StepsLeft
	n = b7
	goto ak
al:
	ac = 0
	goto ao
am:
	base.MemoryFill(m, n+ab, int32(0), ab)
	goto an
ae:
	G = ad & 255
	if G&224 != 192 {
		goto ap
	}
	af = o
aq:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af + a0
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1 + a0
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = ck
	goto af
ap:
	if G&240 != 224 {
		goto ar
	}
	ae = o
as:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae + aY
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ + aY
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = ci
	goto aq
ar:
	if G&248 != 240 {
		ai = G
		goto ag
	}
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o + aW
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX + aW
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = cg
	goto as
D:
	a3 = 1
	m.StepsLeft = d - 1
	cq = Fn684(m, b, a3)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == a3 {
		aw = ak
		ax = al
		ay = g
		az = l
		aA = E
		aB = 2
		goto c
	}
	w = cq
	goto E
F:
	a4 = cs
	goto G
I:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cw+5) < uint32(cv) {
		K = I
		goto g
	}
	J = c + 4
	am = 1
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	a5 = (cx - an) << (uint(am) % 32)
	if uint32(a5) <= uint32(am) {
		goto at
	}
	ao = a5
au:
	if an != 0 {
		goto av
	}
	m.StepsLeft = d - 1
	cz = Fn9751(m, ao)
	a = m.M
	d = m.StepsLeft
	p = cz
aw:
	if p == 0 {
		goto ax
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = cA - a6
	if ap != 0 {
		goto ay
	}
az:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p + (cB - a6)
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p + (cC-cD)<<(uint(a7)%32)
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	a8 = a7
aA:
	if a8 == 0 {
		goto aB
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 0 <= a9 {
		K = q
		goto g
	}
	aq = a9 & 255
	if aq&224 != 192 {
		goto aC
	}
	as = q
aD:
	be = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as + be
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf + be
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = cJ
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K + 1
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(cL)
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM + at
	cN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cN + at
	cO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO - at
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = cP
	goto b
at:
	ao = am
	goto au
av:
	m.StepsLeft = d - 1
	cy = Fn9754(m, an, ao)
	a = m.M
	d = m.StepsLeft
	p = cy
	goto aw
ax:
	a8 = 0
	goto aA
ay:
	base.MemoryFill(m, p+ap, int32(0), ap)
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = I
	goto a
aC:
	if aq&240 != 224 {
		goto aF
	}
	ar = q
aG:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar + bc
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd + bc
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	as = cH
	goto aD
aF:
	if aq&248 != 240 {
		goto aE
	}
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + ba
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb + ba
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ar = cF
	goto aG
J:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 0 {
		L = x
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cR == 33 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16864269
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16976873
	db = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	cT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	dc = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	cU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU
	i = x
	goto a
aH:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if cS == 0 {
		L = x
		goto b
	}
	goto aI
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = av
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto O
P:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bh != 0 {
		goto aJ
	}
aK:
	bj = 0
	goto S
aJ:
	m.StepsLeft = d - 1
	Fn9752(m, bh)
	a = m.M
	d = m.StepsLeft
	goto aK
Q:
	bi = b
	goto R
T:
	m.G0 = c + 16
	m.StepsLeft = d
	return bj
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bO, bP, bQ, bR, bS, e, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b, z, k, C, q, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, b6, b7, b8, b9, ca, cb, cc, D, cd, aS, aT, d, aU, r, l int32
	var aV, ab, ac, j, ad, ce, cf, A, cg, aW, ch, aX, aY, ci, cj, E int32
	var ck, ae, af, ag, ah, F, cl, s, n, cm, G, cn, co, aZ, a0, ai int32
	var a1, aj, a2, H, cp, cq, I, ak, al, a3, am, a4, B, t, an, ao int32
	var J, K, L, cr, ap, cs, ct, N, cu, a5, cv, a6, a7, O, a8, a9 int32
	var cw, ba, aq, P, bb, Q, ar, cx, cy, cz, bc, bd, R, S, be, cA int32
	var bf, bg, cB, bh, bi, bj, bk, u, bl, o, as, at, cC, bm, T, U int32
	var cD, V, cE, cF, cG, cH, W, cI, X, h, cJ, bn, cK, bo, cL, cM int32
	var bp, cN, cO, cP, cQ, au, cR, av, bq, aw, cS, cT, v, cU, br, ax int32
	var cV, cW, cX, bs, bt, g, Y, bu, Z, cY, cZ, p, c0, bv, bw, c1 int32
	var bx, by, c2, bz, bA, ay, c3, c4, bB, c5, c6, az, aA, c7, c8, c9 int32
	var bC, bD, da, db, aB, aC, aD, bE, bF, dc, dd, bG, w, x, y, bH int32
	var de, bI, bJ, bK, aa, bL, bM, bN, aE, aF, aG, aH, aI, aJ, df, dg int32
	var dh, di, dj, dk, f, dl, dm, dn int32
	var do, dp, dq, dr int64
	i = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	b = l0
	z = l1
	k = l2
	C = l3
	q = l4
	aK = i
	aL = i
	aM = i
	aN = i
	aO = i
	aP = i
	aQ = i
	aR = i
l:
	b6 = m.G1
	if b6 == 2 {
		goto m
	}
	D = i
n:
	cd = m.G1
	if cd == 0 {
		goto o
	}
	aT = aK
	d = aN
	aU = aO
	r = aQ
	l = aR
p:
	aV = aT
	ab = aL
	ac = aM
	j = aU
	ad = aP
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ce = m.G1
	if ce == 0 {
		goto r
	}
	A = aV
s:
	cg = m.G1
	if A != 0 {
		goto t
	}
	aW = 1
u:
	if aW == 0 {
		ae = A
		goto f
	}
	ch = m.G1
	aX = 0
	if base.B2i32(ch == aX)|base.B2i32(D == aX) != 0 {
		goto v
	}
	E = A
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	ae = E
f:
	af = ae
	ag = ab
	ah = ac
	F = ad
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = m.G1
	if cl == 0 {
		goto y
	}
	ao = af
	J = ag
	K = ah
	L = F
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	N = ao
B:
	cu = m.G1
	if N != 0 {
		goto C
	}
	a5 = 1
D:
	if a5 == 0 {
		af = N
		ag = J
		ah = K
		F = L
		goto g
	}
	cv = m.G1
	if cv == 0 {
		goto E
	}
	a6 = N
	a7 = J
	O = K
	a8 = L
F:
	if j < O {
		goto G
	}
	a9 = j
H:
	cw = m.G1
	if cw != 0 {
		goto I
	}
	ba = a9
J:
	aq = a6
	P = a7
	bb = O
	Q = a8
	ar = ba
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	bc = aq
	bd = P
	R = bb
	S = ar
	be = Q
M:
	cA = m.G1
	if cA != 0 {
		goto N
	}
	if S < R {
		goto O
	}
	bf = S
P:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = bf
	bj = cB
	bk = 0
Q:
	u = bh
	bl = bd
	o = bi
	as = bj
	at = bk
R:
	cC = m.G1
	if cC == 0 {
		goto S
	}
	T = bl
	U = as
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	X = u
	h = U
V:
	cJ = m.G1
	if X != 0 {
		goto W
	}
	bn = 1
X:
	if bn == 0 {
		goto h
	}
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(D == 2) != 0 {
		goto Y
	}
	bp = X
Z:
	cN = m.G1
	if cN == 0 {
		goto aa
	}
h:
	cO = m.G1
	if cO == 0 {
		goto ab
	}
a:
	de = m.G1
	if de == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 52
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bT
	z = b5
	k = bU
	C = bV
	q = bW
	aK = bX
	aL = bY
	aM = bZ
	aN = b0
	aO = b1
	aP = b2
	aQ = b3
	aR = b4
	goto l
c:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 52
	m.StepsLeft = c
	return 0
m:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aS
	do = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(q))) = do
	aT = aS
	d = k + 8
	aU = 0
	r = b + 112
	l = k + 4
	goto p
r:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A = cf
	goto s
t:
	aW = cg
	goto u
v:
	aY = 1
	m.StepsLeft = c - 1
	ci = Fn684(m, b, aY)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == aY {
		aE = A
		aF = ab
		aG = ac
		aH = j
		aI = ad
		aJ = 0
		goto c
	}
	E = ci
	goto w
x:
	if E != 0 {
		ae = E
		goto f
	}
	m.StepsLeft = c
	return 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if s != 0 {
		goto ad
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a1 != 32 {
		a6 = ai
		a7 = s
		O = a0
		a8 = a1
		goto F
	}
	aj = ai
	a2 = a0
ae:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2 + H
	cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp + H
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = cq - H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if 0 <= ak {
		B = ak
		t = H
		goto d
	}
	al = ak & 255
	a3 = base.B2i32(al&224 != 192)
	if a3 == 0 {
		B = a3
		t = 2
		goto d
	}
	am = base.B2i32(al&240 != 224)
	if am == 0 {
		B = am
		t = 3
		goto d
	}
	if al&248 == 240 {
		goto af
	}
	a4 = 0
ag:
	B = am
	t = a4
d:
	an = t + aj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if I != 0 {
		af = an
		ag = t
		ah = I
		F = B
		goto g
	}
	ao = an
	J = t
	K = I
	L = B
	goto z
ad:
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cm = base.B2i32(s <= n)
	if s <= n {
		bc = cm
		bd = s
		R = n
		S = j
		be = F
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cn == 32 {
		aj = G
		a2 = n
		goto ae
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if j < n {
		goto ah
	}
	aZ = j
ai:
	aq = G
	P = s
	bb = n
	Q = co
	ar = aZ
	goto K
ah:
	aZ = n
	goto ai
af:
	a4 = 4
	goto ag
A:
	ap = 1
	m.StepsLeft = c - 1
	cs = Fn684(m, b, ap)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == ap {
		aE = ao
		aF = J
		aG = K
		aH = j
		aI = L
		aJ = ap
		goto c
	}
	N = cs
	goto B
C:
	a5 = cu
	goto D
E:
	m.StepsLeft = c
	return 0
G:
	a9 = O
	goto H
I:
	ba = j
	goto J
L:
	if Q&255 != 9 {
		u = aq
		bl = P
		o = ar
		as = Q
		at = base.B2i32(P == 0)
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16831181
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16896113
	dp = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	cy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	dq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	m.StepsLeft = c
	return 0
N:
	bh = bc
	bi = S
	bj = be
	bk = R
	goto Q
O:
	bf = R
	goto P
S:
	bm = as & 255
	T = bm
	U = bm - 10
	goto T
U:
	switch U {
	case 0, 3:
		W = U
		goto e
	case 1, 2:
		goto a
	default:
	}
	V = base.B2i32(T == 226)
	if V == 0 {
		goto aj
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cF != 128 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if cG == 168 {
		W = V
		goto e
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if cH != 169 {
		goto a
	}
	W = V
e:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = base.B2i32(1 < uint32(cI))
	h = W
	goto V
aj:
	if T != 194 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cE == 133 {
		W = V
		goto e
	}
	goto a
W:
	bn = cJ
	goto X
Y:
	bo = 2
	m.StepsLeft = c - 1
	cL = Fn684(m, b, bo)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aE = X
		aF = T
		aG = at
		aH = o
		aI = h
		aJ = bo
		goto c
	}
	bp = cL
	goto Z
aa:
	if bp != 0 {
		goto h
	}
	m.StepsLeft = c
	return 0
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cQ+5) < uint32(cP) {
		goto ak
	}
	au = 1
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = (cR - av) << (uint(au) % 32)
	if uint32(bq) <= uint32(au) {
		goto al
	}
	aw = bq
am:
	if av != 0 {
		goto an
	}
	m.StepsLeft = c - 1
	cT = Fn9751(m, aw)
	a = m.M
	c = m.StepsLeft
	v = cT
ao:
	if v == 0 {
		goto ap
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = cU - br
	if ax != 0 {
		goto aq
	}
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + (cV - br)
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = v + (cW-cX)<<(uint(bs)%32)
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	bt = bs
as:
	if bt == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		m.StepsLeft = c
		return 0
	}
ak:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bu = Y - 10
	switch bu {
	case 0:
		goto at
	case 1, 2:
		w = g
		x = bu
		y = h
		goto b
	case 3:
		goto au
	default:
	}
	Z = base.B2i32(Y == 194)
	if Y == 194 {
		goto av
	}
	if Y != 226 {
		w = g
		x = Z
		y = h
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cY != 128 {
		w = g
		x = Z
		y = h
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cZ&254 != 168 {
		w = g
		x = Z
		y = h
		goto b
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g + p
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + p
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(c0)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw + p
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + p
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(c1)
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by + p
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = bz + p
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(c2)
	aB = bA
	aC = p
i:
	aD = aC
	bE = aB
	bF = -1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG + bF
	w = bG
	x = aD
	y = bE
b:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bH
	dr = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dr
	aV = bH
	ab = w
	ac = x
	j = o
	ad = y
	goto q
al:
	aw = au
	goto am
an:
	m.StepsLeft = c - 1
	cS = Fn9754(m, av, aw)
	a = m.M
	c = m.StepsLeft
	v = cS
	goto ao
ap:
	bt = 0
	goto as
aq:
	base.MemoryFill(m, v+ax, int32(0), ax)
	goto ar
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c9 != 133 {
		w = g
		x = Z
		y = h
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + bD
	da = 10
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db + 2
	aB = h
	aC = bD
	goto i
j:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az + aA
	c7 = 10
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c8 + aA
	aB = h
	aC = aA
	goto i
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	az = c6
	goto j
au:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c3 != 10 {
		az = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
	c4 = 10
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(c4)
	bB = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5 + bB
	aD = bB
	bE = h
	bF = -2
	goto aw
ac:
	if at == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	bI = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bK = bJ + bI
	if bK < o {
		goto ay
	}
	aa = bK
az:
	if base.B2i32(bJ < o)&base.B2i32(0 < aa) != 0 {
		goto aA
	}
	bL = 1
	if aa <= bL {
		goto aB
	}
	bM = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	bN = 1
aD:
	m.StepsLeft = c
	return bN
ax:
	m.StepsLeft = c
	return 1
ay:
	aa = o
	goto az
aA:
	bN = bI
	goto aD
aB:
	bM = bL
	goto aC
}
func Fn1156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, K, bH, C, bI, aa, bJ, bK, bL, bM, bN, bO, ab, ac, D, bP int32
	var ad, L, bQ, ae, N, bR, af, ag, ah, E, ai, aj, l, ak, bS, bT int32
	var bU, bV, F, n, al, s, t, G, am, bW, bX, bY, bZ, b0, b1, y int32
	var o, an, ao, b2, p, b3, ap, aq, b4, b5, ar, as, b6, b7, at, au int32
	var b8, b9, av, aw, ca, cb, ax, ay, cc, cd, az, aA, ce, cf, aB, aC int32
	var cg, ch, q, aD, z, ci, cj, r, u, v, aE, aF, H, O, ck, P int32
	var aG, A, cl, cm, cn, Q, aH, co, cp, aI, cq, aJ, cr, aK, cs, ct int32
	var R, aL, cu, aM, cv, cw, cx, B, aN, aO, aP, cy, aQ, cz, cA, cB int32
	var cC, cD, cE, cF, cG, w, S, aR, I, cH, T, aS, cI, U, aT, cJ int32
	var cK, aU, aV, x, cL, aW, aX, cM, aY, cN, aZ, cO, cP, cQ, cR, a0 int32
	var cS, cT, cU, V, cV, a1, a2, cW, cX, cY, W, a3, X, cZ, a4, c0 int32
	var i, c, a5, a6, a7, c1, c2, a8, c3, c4, a9, ba, c5, c6, c7, c8 int32
	var bb, bc, bd, f, c9, da, db, dc, dd, de, be, df, dg, dh, bf, J int32
	var bg, bh, Y, di, bi, dj, j, d, bj, bk, bl, dk, dl, bm, dm, dn int32
	var bn, bo, do, dp, dq, dr, bp, bq, br, g, ds, dt, du, dv, dw, dx int32
	var bs, dy, dz, dA, bt, dB, bu, Z, dC, bv, dD, k, e, bw, bx, by int32
	var dE, dF, bz, dG, dH, bA, bB, dI, dJ, dK, dL, bC, bD, bE, h, dM int32
	var dN, dO, dP, dQ, dR, bF, dS, dT, dU int32
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bG) <= 261 {
		goto l
	}
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aa = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C+2))))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = bK & int32(int64(bM)^int64(bN<<(uint(bO)%32)))
	ac = bJ + ab<<(uint(aa)%32)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	*(*uint16)(unsafe.Add(a, uint32(bH+C&bI<<(uint(aa)%32)))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ab
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(C)
	if D == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bP-262) < uint32(C-D) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(L) < uint32(bQ) {
		goto n
	}
	ae = int32(uint32(ad) >> 2)
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = N - bR + 262
	if uint32(af) <= uint32(N) {
		goto p
	}
	ag = 0
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ah) < uint32(E) {
		goto r
	}
	ai = E
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = aj + N
	ak = L + l
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = D
	n = L
	al = ae
	s = bS
	t = bT
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + aj
	am = G + n
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bW != s {
		r = n
		u = s
		v = t
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(am-1))))
	if bX != t {
		r = n
		u = s
		v = t
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bY != bZ {
		r = n
		u = s
		v = t
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if b0 != b1 {
		r = n
		u = s
		v = t
		goto b
	}
	y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l + y
	an = 3
	ao = o + an
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	p = y + G
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+an))))
	if b2 != b3 {
		q = ao
		goto a
	}
	ap = 4
	aq = o + ap
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ap))))
	if b4 != b5 {
		q = aq
		goto a
	}
	ar = 5
	as = o + ar
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ar))))
	if b6 != b7 {
		q = as
		goto a
	}
	at = 6
	au = o + at
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+at))))
	if b8 != b9 {
		q = au
		goto a
	}
	av = 7
	aw = o + av
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+av))))
	if ca != cb {
		q = aw
		goto a
	}
	ax = 8
	ay = o + ax
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p+ax))))
	if cc != cd {
		q = ay
		goto a
	}
	az = 9
	aA = o + az
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+az))))
	if ce != cf {
		q = aA
		goto a
	}
	aB = y + 8
	aC = 10
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o+aC))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p+aC))))
	if cg == ch {
		goto v
	}
w:
	q = aB + l + 2
a:
	aD = q - (l + 258)
	z = aD + 258
	if z <= n {
		r = n
		u = s
		v = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = F
	if ai <= z {
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(z+l))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aD+l+257))))
	r = z
	u = ci
	v = cj
b:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bV+F&bU<<1))))
	if uint32(aE) <= uint32(ag) {
		H = r
		goto e
	}
	aF = al - 1
	if aF != 0 {
		F = aE
		n = r
		al = aF
		s = u
		t = v
		goto t
	}
	H = r
e:
	if uint32(H) < uint32(E) {
		goto y
	}
	O = E
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	P = O
A:
	if 3 <= uint32(P) {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cK))))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aV + x
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+cL))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aX + x
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(aX+cM))) = uint8(aW)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aY + x
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	*(*uint8)(unsafe.Add(a, uint32(aY+cN))) = uint8(aU)
	aZ = l0 + 148 + aU<<2
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cP = cO + x
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cQ - x
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a0 = cR + x
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a0
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if cS != cT {
		goto c
	}
	W = a0
f:
	a3 = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a3 <= X {
		goto C
	}
	a4 = a3
D:
	m.StepsLeft = b - 1
	Fn1171(m, l0, a4, W-X, 0)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if a5 == 16 {
		goto E
	}
	if a5 < 8 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(ba+c5))) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	bb = c8 - 8
G:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = bb
F:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(bc) < uint32(bd) {
		goto H
	}
	f = bd
I:
	if f == 0 {
		goto g
	}
	if f != 0 {
		goto J
	}
K:
	db = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = db + f
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dc + f
	dd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dd + f
	de = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = de - f
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be - f
	if be != f {
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
g:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	if dh != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
L:
	bf = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bf) <= uint32(J) {
		goto M
	}
	bg = J
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = bg
	if l1 == 4 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if dB == 0 {
		goto h
	}
	bu = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bu <= Z {
		goto P
	}
	bv = bu
Q:
	m.StepsLeft = b - 1
	Fn1171(m, l0, bv, J-Z, 0)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dD
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if bw == 16 {
		goto R
	}
	if bw < 8 {
		goto S
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bB + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bB+dI))) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	bC = dL - 8
T:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = bC
S:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(bD) < uint32(bE) {
		goto U
	}
	h = bE
V:
	if h == 0 {
		goto i
	}
	if h != 0 {
		goto W
	}
X:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dO + h
	dP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dP + h
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dQ + h
	dR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dR - h
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bF - h
	if bF != h {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dS
i:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if dU != 0 {
		goto h
	}
	m.StepsLeft = b
	return 0
d:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	P = ck
	goto A
l:
	m.StepsLeft = b - 1
	Fn1152(m, l0)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto Y
	}
	if !(262 <= uint32(K)) {
		m.StepsLeft = b
		return 0
	}
Y:
	if K == 0 {
		goto L
	}
	if uint32(K) < 3 {
		goto d
	}
	goto m
n:
	ae = ad
	goto o
p:
	ag = af
	goto q
r:
	ai = ah
	goto s
v:
	if uint32(y+2) < 250 {
		y = aB
		goto u
	}
	goto w
x:
	H = z
	goto e
y:
	O = H
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = cU + B
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = V
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = cV + V
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a2
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cW & int32(int64(cX)^int64(a2<<(uint(cY)%32)))
	if aO != aP {
		goto c
	}
	W = V
	goto f
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aG + A
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = cm - cn
	*(*uint8)(unsafe.Add(a, uint32(aG+cl))) = uint8(Q)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aH + A
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	cp = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aH+co))) = uint8(cp)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = aI + A
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	aJ = P - 3
	*(*uint8)(unsafe.Add(a, uint32(aI+cq))) = uint8(aJ)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&255)+uint32(_consts[7]))))
	aK = l0 + 1176 + cr<<2
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	ct = cs + A
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(ct)
	R = (Q - A) & 65535
	if uint32(R) < 256 {
		goto Z
	}
	aL = int32(uint32(R)>>7) + 17917840
aa:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = l0 + 2440 + cu<<2
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	cw = cv + 1
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aN = cx - B
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(cy) < uint32(B) {
		goto j
	}
	if uint32(aN) < 3 {
		goto j
	}
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B - aQ
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = cz + aQ
	S = B - 2
	aR = cA
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	I = 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w+cF+2))))
	T = int32(int64(cH)^int64(aR<<(uint(cG)%32))) & cE
	aS = cD + T<<(uint(I)%32)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(cC+w&cB<<(uint(I)%32)))) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = T
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(w)
	U = w + I
	aT = S - I
	if aT != -1 {
		w = U
		S = aT
		aR = T
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	if aO != aP {
		goto c
	}
	W = U
	goto f
Z:
	aL = R + 17917584
	goto aa
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a4 = cZ + X
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6 + a7
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(a6+c1))) = uint8(c2)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 + a7
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(a8+c3))) = uint8(c4)
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = uint16(a9)
	bb = a9
	goto G
H:
	f = bc
	goto I
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, c9, da, f)
	goto K
M:
	bg = bf
	goto N
O:
	bh = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bh <= Y {
		goto ac
	}
	bi = bh
ad:
	m.StepsLeft = b - 1
	Fn1171(m, l0, bi, J-Y, 1)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dj
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	if bj == 16 {
		goto ae
	}
	if bj < 8 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bo + 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bo+do))) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = uint16(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	bp = dr - 8
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))) = bp
af:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bq) < uint32(br) {
		goto ah
	}
	g = br
ai:
	if g == 0 {
		goto k
	}
	if g != 0 {
		goto aj
	}
ak:
	du = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = du + g
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dv + g
	dw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dw + g
	dx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dx - g
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bs - g
	if bs != g {
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dy
k:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	if dA != 0 {
		goto al
	}
	bt = 2
am:
	m.StepsLeft = b
	return bt
ac:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = di + Y
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bk + bl
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bk+dk))) = uint8(dl)
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bm + bl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(bm+dm))) = uint8(dn)
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = uint16(bn)
	bp = bn
	goto ag
ah:
	g = bq
	goto ai
aj:
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ds, dt, g)
	goto ak
al:
	bt = 3
	goto am
h:
	m.StepsLeft = b
	return 1
P:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = dC + Z
	goto Q
R:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx + by
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bx+dE))) = uint8(dF)
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz + by
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(bz+dG))) = uint8(dH)
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = uint16(bA)
	bC = bA
	goto T
U:
	h = bD
	goto V
W:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, dM, dN, h)
	goto X
}
func Fn1672(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bV, bW, bX, bY, bZ, f, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, i, aY, aZ, ap, aq, a0, a1, a2, a3, a4, ca, cb, cc, cd, ce int32
	var cf, cg, u, ch, ci, a5, a6, a7, ar, d, e, v, cj, as, a8, at int32
	var n, au, av, aw, ax, a9, ck, ba, cl, r, o, w, bb, bc, bd, be int32
	var cm, ay, cn, x, az, bf, bg, aA, bh, H, bi, aB, aC, bj, y, z int32
	var aD, aE, bk, bl, aF, aG, I, j, bm, k, bn, bo, aH, aI, bp, aJ int32
	var A, B, J, K, s, co, bq, cp, c, C, cq, cr, cs, t, aK, ct int32
	var cu, br, aL, aM, bs, aN, cv, L, N, aO, cw, bt, aP, cx, cy, O int32
	var cz, bu, aQ, P, aR, aS, cA, cB, bv, bw, bx, cC, cD, Q, R, D int32
	var S, cE, cF, by, cG, E, cH, cI, bz, cJ, cK, T, U, V, cL, cM int32
	var cN, W, cO, cP, cQ, bA, bB, bC, bD, bE, bF, bG, aT, X, cR, cS int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, Y, aU, F, bP, Z, cT, cU, bQ int32
	var cV, aV, aa, cW, cX, ab, cY, cZ, c0, bR, c1, c2, bS, bT, aW, ac int32
	var c3, aX, c4, p, c5, ad, ae, af, ag, ah, ai, aj, ak, al, c6, c7 int32
	var c8, c9, da, db, g, dc, dd, de int32
	var df, am, q, l, dg, dh, G, an, bU, ao int64
	h = 0
	bV = m.G1
	if bV == 2 {
		goto g
	}
	i = l0
	aY = h
	aZ = h
	ap = h
	aq = h
	a0 = h
	a1 = h
	a2 = h
	a3 = h
	a4 = h
	am = 0
h:
	ca = m.G1
	if ca == 2 {
		goto i
	}
	u = h
j:
	ch = m.G1
	if ch == 0 {
		goto k
	}
	ar = aZ
	d = a1
	e = a2
	v = a4
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	aJ = aY
	A = ar
	B = ap
	J = aq
	K = a0
	s = a3
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	c = aJ
	C = K
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	L = A
	N = J
	aO = C
r:
	cw = m.G1
	bt = 0
	if base.B2i32(cw == bt)|base.B2i32(u == bt) != 0 {
		goto s
	}
	O = B
t:
	cz = m.G1
	if O != 0 {
		goto u
	}
	bu = 1
v:
	if bu == 0 {
		p = O
		goto a
	}
	aQ = L
	P = O
	aR = N
	aS = aO
e:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	Q = c
	R = aQ
	D = aR
	S = aS
	G = am
x:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	E = P
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	T = Q
	U = R
	V = S
	an = G
B:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	W = E
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	bA = e
	bB = s
F:
	bC = T
	bD = U
	bE = W
	bF = D
	bG = V
	aT = bA
	X = bB
	bU = an
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	bK = i
	bL = bC
	bM = bD
	bN = bE
I:
	bO = bK
	Y = bL
	aU = bM
	F = bN
	bP = bF
	Z = aT
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto K
	}
	aV = bO
	aa = bP
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	ab = aV
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(u == 3) != 0 {
		goto O
	}
	bR = ab
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	bS = F
	bT = Z
R:
	aW = bS
	ac = bT
S:
	c3 = m.G1
	if c3 == 0 {
		goto T
	}
U:
	p = aW
a:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 48
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	df = *(*int64)(unsafe.Add(a, uint32(f)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = b0
	aY = b1
	aZ = b2
	ap = b9
	aq = b3
	a0 = b5
	a1 = b4
	a2 = b6
	a3 = b7
	a4 = b8
	am = df
	goto h
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = al
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 48
	m.StepsLeft = b
	return 0
i:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	u = cg
	goto j
k:
	ci = m.G0
	a5 = ci - 16
	m.G0 = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+104))
	ar = base.B2i32(0 < a7)
	d = a6
	e = a7
	v = a5
	goto l
m:
	if ar == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a8 = as - 1
	at = *(*int32)(unsafe.Add(a, uint32(d)+100))
	n = 0
	au = ap
	av = aq
	aw = at + 76
	ax = e + 7
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = at + n*48
	ck = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if uint32(ck) < uint32(as) {
		aB = au
		aC = av
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(cl) <= uint32(a8) {
		y = au
		z = av
		goto c
	}
	r = ba
	o = a8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if w == 0 {
		goto Z
	}
	bb = base.I32_div_u_s(o, w)
	bc = w * bb
	bd = bb << 2
	be = *(*int32)(unsafe.Add(a, uint32(bd+r)+12))
	if be != 0 {
		r = be
		o = o - bc
		goto Y
	}
	y = bd
	z = bc
c:
	aD = n + 1
	if e <= aD {
		aH = aD
		aI = z
		goto f
	}
	aE = e - n - 2
	if (e+(n^-1))&7 != 0 {
		goto aa
	}
	I = aD
ab:
	if uint32(aE) < 7 {
		aH = I
		aI = aE
		goto f
	}
	j = at + I*48
	bm = e - I
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j+364))) = k
	*(*int32)(unsafe.Add(a, uint32(j+316))) = k
	*(*int32)(unsafe.Add(a, uint32(j+268))) = k
	*(*int32)(unsafe.Add(a, uint32(j+220))) = k
	*(*int32)(unsafe.Add(a, uint32(j+172))) = k
	*(*int32)(unsafe.Add(a, uint32(j+124))) = k
	*(*int32)(unsafe.Add(a, uint32(j+76))) = k
	*(*int32)(unsafe.Add(a, uint32(j+28))) = k
	bn = j + 384
	bo = bm - 8
	if bo != 0 {
		j = bn
		bm = bo
		goto ac
	}
	aH = bn
	aI = aE
f:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	aJ = aH
	A = bp
	B = y
	J = aI
	K = base.B2i32(bp == 2)
	s = as
	goto n
W:
	p = 0
	goto a
ad:
	p = 0
	goto a
d:
	bj = n + 1
	if bj != e {
		n = bj
		au = aB
		av = aC
		aw = aw + 48
		ax = ax + 7
		goto X
	}
	goto ad
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cm) <= 4000 {
		goto ae
	}
	x = r + 12
	az = base.I32_rem_u_s(o, int32(125))
	bf = *(*int32)(unsafe.Add(a, uint32(x+az<<2)))
	if bf == 0 {
		y = x
		z = az
		goto c
	}
	bg = bf
	aA = az
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == o+1 {
		aB = x
		aC = aA
		goto d
	}
	bh = aA + 1
	if bh == 125 {
		goto ag
	}
	H = bh
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(x+H<<2)))
	if bi != 0 {
		bg = bi
		aA = H
		goto af
	}
	y = x
	z = H
	goto c
ae:
	ay = int32(uint32(o) >> 3)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ay+r)+12)))
	if int32(uint32(cn)>>(uint(o&7)%32))&1 == 0 {
		y = ay
		z = w
		goto c
	}
	aB = ay
	aC = w
	goto d
ag:
	H = 0
	goto ah
aa:
	bk = 0
	bl = bk
	aF = aw
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = bl - 1
	if aG != bk-ax&7 {
		bl = aG
		aF = aF + 48
		goto ai
	}
	I = n - aG + 1
	goto ab
o:
	if K != 0 {
		bC = aJ
		bD = A
		bE = B
		bF = J
		bG = K
		aT = e
		X = s
		bU = am
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = bq
	C = cp
	goto p
q:
	if C != 0 {
		aQ = A
		P = B
		aR = J
		aS = C
		goto e
	}
	if A != 4 {
		goto aj
	}
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	aL = -1
	aM = cs
	bs = C
	aN = 1020
al:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8222
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = 17924776
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	aQ = aL
	P = aN
	aR = aM
	aS = bs
	goto e
am:
	cv = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	L = cv
	N = aK
	aO = ct
	goto r
an:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	ct = base.B2i32(t == 0)
	if t == 0 {
		goto am
	}
	cu = base.B2i32(0 < t)
	if 0 < t {
		goto ao
	}
	br = 1020
ap:
	aL = t
	aM = aK
	bs = cu
	aN = br
	goto al
aj:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if cr == 0 {
		goto an
	}
	goto ak
ao:
	br = t
	goto ap
s:
	aP = 0
	m.StepsLeft = b - 1
	cx = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, N, aP, c, 8222, aP)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ad = i
		ae = c
		af = L
		ag = B
		ah = N
		ai = aO
		aj = e
		ak = s
		ao = am
		al = aP
		goto b
	}
	O = cx
	goto t
u:
	bu = cz
	goto v
w:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	dh = *(*int64)(unsafe.Add(a, uint32(d)+168))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bx = 16711935
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = base.I32_rotr(bw&bx, int32(8)) | base.I32_rotr(bw, int32(24))&bx
	cC = *(*int32)(unsafe.Add(a, uint32(bv)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	Q = bv
	R = v + 12
	D = cB
	S = cD
	G = (dh + 4) * dg
	goto x
y:
	m.StepsLeft = b - 1
	cF = m.T0[S].(func(*base.Module, int32, int32, int32, int64) int32)(m, Q, R, 4, G)
	a = m.M
	b = m.StepsLeft
	by = 1
	cG = m.G1
	if cG == by {
		ad = i
		ae = Q
		af = R
		ag = P
		ah = D
		ai = S
		aj = e
		ak = s
		ao = G
		al = by
		goto b
	}
	E = cF
	goto z
A:
	if E != 0 {
		p = E
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+168))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	T = bz
	U = cI
	V = cK
	an = G + 4
	goto B
C:
	m.StepsLeft = b - 1
	cM = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, T, D, U, an)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ad = i
		ae = T
		af = U
		ag = E
		ah = D
		ai = V
		aj = e
		ak = s
		ao = an
		al = 2
		goto b
	}
	W = cM
	goto D
E:
	if W != 0 {
		p = W
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bA = cP
	bB = cQ
	goto F
H:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cS + 1
	bH = 0
	bI = base.B2i32(bH < aT)
	if bI != bH {
		bJ = 0
		bK = bI
		bL = 16
		bM = bJ
		bN = bJ
		goto I
	}
	p = 0
	goto a
K:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+100))
	bQ = Y + cU
	cV = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aV = base.B2i32(uint32(cV) < uint32(X))
	aa = bQ
	goto L
M:
	if aV != 0 {
		aW = F
		ac = Z
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = cX
	goto N
O:
	m.StepsLeft = b - 1
	cZ = Fn1837(m, ab, X)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ad = ab
		ae = Y
		af = aU
		ag = F
		ah = aa
		ai = bG
		aj = Z
		ak = X
		ao = bU
		al = 3
		goto b
	}
	bR = cZ
	goto P
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bS = bR | F
	bT = c2
	goto R
T:
	aX = aU + 1
	c4 = base.B2i32(aX < ac)
	if aX < ac {
		bO = c4
		Y = Y + 48
		aU = aX
		F = aW
		bP = aa
		Z = ac
		goto J
	}
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = b
	return p
}
func Fn1695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b5, b6, b7, b8, b9, v, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, h, T, d, e, a5, a6, a7, aT, aU, E, F, cl, cm, cn int32
	var co, cp, cq, cr, f, cs, ct, a8, cu, a9, ba, cv, cw, bb, cx, cy int32
	var bc, bd, be, aV, bf, bg, bh, bi, aj, c, bj, bk, aW, cz, cA, cB int32
	var bl, cC, cD, ak, cE, cF, bm, cG, al, B, G, cH, bn, cI, cJ, am int32
	var cK, bo, U, g, cL, an, ao, cM, bp, cN, cO, H, aX, cP, ap, aq int32
	var cQ, bq, cR, cS, N, cT, cU, ar, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var as, c3, c4, c5, c6, c7, c8, c9, br, da, V, db, at, dc, dd, aY int32
	var de, bs, df, dg, dh, di, dj, dk, bt, dl, dm, dn, do, dp, dq, dr int32
	var au, w, bu, ds, av, dt, du, dv, aw, dw, bv, bw, y, z, O, ax int32
	var C, bx, by, bz, dx, dy, ay, P, az, dz, dA, dB, I, dC, aA, dD int32
	var bA, W, dE, bB, bC, aB, dF, dG, aZ, aC, dH, dI, dJ, aD, aE, dK int32
	var bD, aF, aG, dL, X, dM, bE, bF, Y, dN, dO, bG, aH, a0, dP, dQ int32
	var a1, J, dR, bH, Z, aa, dS, bI, aI, aJ, dT, Q, dU, bJ, bK, ab int32
	var bL, dV, bM, a2, aK, dW, dX, aL, aM, aN, a3, dY, aO, dZ, d0, d1 int32
	var R, ac, K, L, d2, bN, bO, bP, bQ, bR, d3, d4, d5, ad, aP, d6 int32
	var d7, d8, ae, d9, ea, eb, ec, ed, ee, ef, eg, aQ, eh, ei, ej, ek int32
	var el, em, en, bS, eo, af, ep, aR, eq, er, a4, es, bT, et, eu, ev int32
	var ew, ex, ey, bU, ez, eA, eB, eC, eD, eE, eF, bV, D, ag, ah, ai int32
	var eG, eH, eI, bW, S, aS, bX, bY, eJ, eK, bZ, eL, b0, b1, b2, b3 int32
	var b4, i, eM, j, k, l, n, o, p, q, r, s, t, u, eN, eO int32
	var eP, eQ, eR, eS, x, eT, eU, eV int32
	A = 0
	b5 = m.G1
	if b5 == 2 {
		goto i
	}
	h = l0
	T = l1
	d = l2
	e = l3
	a5 = A
	a6 = A
	a7 = A
	aT = A
	aU = A
	E = A
	F = A
j:
	cl = m.G1
	if cl == 2 {
		goto k
	}
	f = A
l:
	cs = m.G1
	if cs == 0 {
		goto m
	}
	aj = a5
	c = a6
	bj = a7
	bk = aT
	aW = aU
n:
	cz = m.G1
	if cz == 0 {
		goto o
	}
	al = aj
	B = bj
	G = bk
p:
	cH = m.G1
	bn = 0
	if base.B2i32(cH == bn)|base.B2i32(f == bn) != 0 {
		goto q
	}
	am = al
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	U = am
	g = aW
t:
	cL = m.G1
	if cL == 0 {
		goto u
	}
	an = h
	ao = U
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	cO = m.G1
	if cO == 0 {
		i = ao
		goto b
	}
	H = an
	aX = ao
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	ap = T
	aq = aX
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	N = aq
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	ar = ap
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	dr = m.G1
	if dr == 0 {
		D = H
		ag = d
		ah = e
		ai = N
		goto c
	}
	au = H
	w = ar
	bu = N
H:
	ds = m.G1
	if ds != 0 {
		goto I
	}
	av = c + 32
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	aw = av
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	y = E
	z = F
N:
	O = au
	ax = d
	C = e
	bx = aw
	by = B
	bz = G
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx == 0 {
		goto P
	}
	ay = bx
	P = by
	az = bz
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	I = ay
S:
	dC = m.G1
	if dC != 0 {
		goto T
	}
	aA = base.B2i32(I == 0)
U:
	dD = m.G1
	if dD == 0 {
		goto V
	}
	aZ = O
	aC = ax
W:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	dJ = m.G1
	if dJ == 0 {
		i = I
		goto b
	}
	aD = aZ
	aE = aC
Z:
	dK = m.G1
	if dK == 0 {
		goto aa
	}
	aF = I
	aG = aA
ab:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
	aH = aF
	a0 = aG
ad:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 7) != 0 {
		goto ae
	}
af:
	a1 = aH
	J = a0
f:
	dR = m.G1
	if dR == 0 {
		goto ag
	}
	Z = a1
	aa = P
ah:
	dS = m.G1
	if dS == 0 {
		goto ai
	}
	aI = aD
	aJ = aE
aj:
	dT = m.G1
	if dT == 0 {
		goto ak
	}
	a2 = aI
	aK = aJ
al:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
an:
	aL = a2
	aM = aK
	aN = C
	a3 = Z
g:
	dY = m.G1
	if dY == 0 {
		goto ao
	}
	aO = a3
ap:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	d1 = m.G1
	if d1 == 0 {
		i = aO
		goto b
	}
	R = aL
	ac = aM
	K = aN
	L = aO
as:
	d2 = m.G1
	if d2 == 0 {
		goto at
	}
	bR = aa
au:
	d3 = m.G1
	if d3 == 0 {
		goto av
	}
	ad = w
	aP = bR
aw:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
	ae = L
ay:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 11) != 0 {
		goto az
	}
aA:
	eF = m.G1
	if ae != 0 {
		goto aB
	}
	bV = 1
aC:
	if bV == 0 {
		i = ae
		goto b
	}
	D = R
	ag = ac
	ah = K
	ai = ae
c:
	eG = m.G1
	if eG == 0 {
		goto aD
	}
	b4 = ai
aE:
	i = b4
b:
	eM = m.G1
	if eM == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 44
	b9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = ca
	T = ck
	d = cb
	e = cc
	a5 = cd
	a6 = ce
	a7 = cf
	aT = cg
	aU = ch
	E = ci
	F = cj
	goto j
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = u
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = t
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 44
	m.StepsLeft = b
	return 0
k:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	f = cr
	goto l
m:
	ct = m.G0
	a8 = ct - 48
	m.G0 = a8
	cu = base.B2i32(uint32(d) < 2)
	if uint32(d) < 2 {
		goto aG
	}
	a9 = 2
	ba = d - a9
	cv = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cw = base.I32_div_u_s(cv, int32(5))
	bb = 1
	cx = base.I32_rem_u_s(ba, cw+bb)
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bd = base.I32_div_u_s(cy, bc)
	be = ba - cx
	if bd == be+bb {
		goto aH
	}
	aV = a9
aI:
	bf = aV
	bg = bd
	bh = bc
	bi = be + aV
aJ:
	aj = base.B2i32(bi == d)
	c = a8
	bj = bf
	bk = bg
	aW = bh
	goto n
aG:
	bf = cu
	bg = aT
	bh = aU
	bi = 0
	goto aJ
aH:
	aV = 3
	goto aI
o:
	if aj != 0 {
		D = h
		ag = d
		ah = e
		ai = aj
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, _consts[9]))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bl = base.I32_div_u_s(cA, cB)
	cC = base.B2i32(bl+1 == d)
	if bl+1 == d {
		D = h
		ag = d
		ah = e
		ai = cC
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+37)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+39)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+38)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+36)))
	if cF|(bm|(cE|cG)) != 0 {
		al = c + 47
		B = c + 40
		G = bm
		goto p
	}
	i = 101
	goto b
q:
	m.StepsLeft = b - 1
	cI = Fn1925(m, h, d, al, B)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = h
		k = T
		l = d
		n = e
		o = al
		p = B
		q = G
		r = aW
		s = E
		t = F
		u = 0
		goto a
	}
	am = cI
	goto r
s:
	if am != 0 {
		i = am
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	U = bo - 1
	g = bo
	goto t
u:
	switch U {
	case 0:
	case 1:
		H = h
		aX = U
		goto y
	default:
		au = h
		w = T
		bu = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 78222
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16837379
	an = c + 16
	ao = 11
	goto v
w:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, an)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cN = m.G1
	if cN == bp {
		j = an
		k = T
		l = d
		n = e
		o = ao
		p = B
		q = G
		r = g
		s = E
		t = F
		u = bp
		goto a
	}
	goto x
z:
	if e != 0 {
		D = H
		ag = d
		ah = e
		ai = aX
		goto c
	}
	ap = c + 32
	aq = c + 36
	goto A
B:
	bq = 1
	m.StepsLeft = b - 1
	cR = Fn1926(m, H, ap, aq, d, bq)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == bq {
		j = H
		k = ap
		l = d
		n = e
		o = aq
		p = B
		q = G
		r = g
		s = E
		t = F
		u = 2
		goto a
	}
	N = cR
	goto C
D:
	if N != 0 {
		i = N
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = cU
	goto E
F:
	cW = m.G1
	if cW == 2 {
		goto aK
	}
	as = ar
aL:
	c3 = m.G1
	if c3 == 2 {
		goto aM
	}
	br = 0
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
	aY = as
aP:
	de = m.G1
	bs = 0
	if base.B2i32(de == bs)|base.B2i32(br == bs) != 0 {
		goto aQ
	}
d:
	dq = m.G1
	if dq == 1 {
		j = H
		k = ar
		l = d
		n = e
		o = N
		p = B
		q = G
		r = g
		s = E
		t = F
		u = 3
		goto a
	}
	goto G
aK:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	as = c2
	goto aL
aR:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + bt
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aY
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bt
	goto d
aM:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	br = c9
	goto aN
aO:
	if as == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(as)+72))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(V)+28)))
	if db&32 == 0 {
		aY = V
		goto aP
	}
	at = *(*int32)(unsafe.Add(a, uint32(V)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(at)+144))
	*(*int32)(unsafe.Add(a, uint32(at)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(at)+128))
	*(*int32)(unsafe.Add(a, uint32(at)+128)) = dd - 1
	goto d
aQ:
	m.StepsLeft = b - 1
	Fn1638(m, aY)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aR
	}
	goto d
I:
	av = bu
	goto J
K:
	m.StepsLeft = b - 1
	du = Fn1890(m, au, d, av)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		j = au
		k = w
		l = d
		n = e
		o = av
		p = B
		q = G
		r = g
		s = E
		t = F
		u = 4
		goto a
	}
	aw = du
	goto L
M:
	if aw != 0 {
		i = aw
		goto b
	}
	if e != 0 {
		goto aS
	}
	bv = 2
aT:
	if e != 0 {
		goto aU
	}
	bw = w
aV:
	y = bw
	z = bv
	goto N
aS:
	bv = 0
	goto aT
aU:
	bw = 0
	goto aV
P:
	dy = *(*int32)(unsafe.Add(a, uint32(O)+48))
	ay = c + 28
	P = dy
	az = c + 36
	goto Q
R:
	m.StepsLeft = b - 1
	dA = Fn1926(m, O, ay, az, y, z)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = O
		k = w
		l = ax
		n = C
		o = ay
		p = P
		q = az
		r = g
		s = y
		t = z
		u = 5
		goto a
	}
	I = dA
	goto S
T:
	aA = az
	goto U
V:
	if aA != 0 {
		aD = O
		aE = ax
		goto Z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bA == 0 {
		i = I
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+28)))
	bB = 0
	bC = base.B2i32(dE&32 == bB)
	if bC != bB {
		aZ = bC
		aC = W
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(W)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(aB)+144))
	*(*int32)(unsafe.Add(a, uint32(aB)+144)) = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	*(*int32)(unsafe.Add(a, uint32(aB)+128)) = dG - 1
	i = I
	goto b
X:
	m.StepsLeft = b - 1
	Fn1638(m, aC)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		j = aZ
		k = w
		l = aC
		n = C
		o = I
		p = P
		q = aA
		r = g
		s = y
		t = z
		u = 6
		goto a
	}
	goto Y
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = bD
	aG = base.B2i32(bD == 0)
	goto ab
ac:
	if aG != 0 {
		a1 = aF
		J = aG
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(X)+28)))
	bE = 0
	bF = base.B2i32(dM&32 == bE)
	if bF != bE {
		aH = X
		a0 = bF
		goto ad
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	bG = dO - 1
	*(*int32)(unsafe.Add(a, uint32(Y)+128)) = bG
	a1 = bG
	J = Y
	goto f
ae:
	m.StepsLeft = b - 1
	Fn1638(m, aH)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = aD
		k = w
		l = aE
		n = C
		o = aH
		p = P
		q = a0
		r = g
		s = y
		t = z
		u = 7
		goto a
	}
	goto af
ag:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = bH
	aa = base.B2i32(uint32(bH) <= uint32(P))
	goto ah
ai:
	if aa != 0 {
		R = aD
		ac = aE
		K = C
		L = Z
		goto as
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = base.B2i32(bI == 0)
	aJ = bI
	goto aj
ak:
	if aI != 0 {
		aL = aI
		aM = aJ
		aN = C
		a3 = Z
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+28)))
	bJ = 0
	bK = base.B2i32(dU&32 == bJ)
	if bK != bJ {
		a2 = bK
		aK = Q
		goto al
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(ab)+144))
	*(*int32)(unsafe.Add(a, uint32(ab)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bL
	dV = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	bM = dV - 1
	*(*int32)(unsafe.Add(a, uint32(ab)+128)) = bM
	aL = bM
	aM = Q
	aN = bL
	a3 = ab
	goto g
am:
	m.StepsLeft = b - 1
	Fn1638(m, aK)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = a2
		k = w
		l = aK
		n = C
		o = Z
		p = aa
		q = J
		r = g
		s = y
		t = z
		u = 8
		goto a
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 78274
	*(*int32)(unsafe.Add(a, uint32(c))) = 16837379
	aO = 11
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = aL
		k = w
		l = aM
		n = aN
		o = aO
		p = aa
		q = J
		r = g
		s = y
		t = z
		u = 9
		goto a
	}
	goto ar
at:
	bN = 0
	bO = base.B2i32(K == bN)
	if bO == bN {
		goto aW
	}
	bQ = bO
aX:
	bR = bQ
	goto au
aW:
	bP = base.B2i32(uint32(w) < uint32(L))
	if uint32(w) < uint32(L) {
		O = R
		ax = ac
		C = K
		bx = L
		by = bP
		bz = J
		goto O
	}
	bQ = bP
	goto aX
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = d5
	aP = d4
	goto aw
ax:
	m.StepsLeft = b - 1
	d7 = Fn1928(m, R, ad, g, aP, L, K)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = R
		k = ad
		l = ac
		n = K
		o = L
		p = aP
		q = J
		r = g
		s = y
		t = z
		u = 10
		goto a
	}
	ae = d7
	goto ay
az:
	ea = m.G1
	if ea == 2 {
		goto aY
	}
	aQ = ad
aZ:
	eh = m.G1
	if eh == 2 {
		goto a0
	}
	bS = 0
a1:
	eo = m.G1
	if eo == 0 {
		goto a2
	}
	a4 = aQ
a3:
	es = m.G1
	bT = 0
	if base.B2i32(es == bT)|base.B2i32(bS == bT) != 0 {
		goto a4
	}
e:
	eE = m.G1
	if eE == 1 {
		j = R
		k = ad
		l = ac
		n = K
		o = ae
		p = aP
		q = J
		r = g
		s = y
		t = z
		u = 11
		goto a
	}
	goto aA
aY:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aQ = eg
	goto aZ
a5:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bU
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = a4
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + bU
	goto e
a0:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bS = en
	goto a1
a2:
	if aQ == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(af)+28)))
	if ep&32 == 0 {
		a4 = af
		goto a3
	}
	aR = *(*int32)(unsafe.Add(a, uint32(af)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(aR)+144))
	*(*int32)(unsafe.Add(a, uint32(aR)+144)) = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(aR)+128))
	*(*int32)(unsafe.Add(a, uint32(aR)+128)) = er - 1
	goto e
a4:
	m.StepsLeft = b - 1
	Fn1638(m, a4)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto a5
	}
	goto e
aB:
	bV = eF
	goto aC
aD:
	if ah != 0 {
		i = 0
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, _consts[9]))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+36))
	bW = base.I32_div_u_s(eH, eI)
	S = ag
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = S - 1
	if bW+2 == S {
		S = aS
		goto h
	}
	if 2 <= uint32(aS) {
		goto a6
	}
	b2 = 0
a7:
	if b2 == aS {
		S = aS
		goto h
	}
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+19)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = S - b3
	b4 = 0
	goto aE
a6:
	bX = 3
	bY = S - bX
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+40))
	eK = base.I32_div_u_s(eJ, int32(5))
	bZ = 1
	eL = base.I32_rem_u_s(bY, eK+bZ)
	b0 = bY - eL
	if bW == b0+bZ {
		goto a8
	}
	b1 = 2
a9:
	b2 = b0 + b1
	goto a7
a8:
	b1 = bX
	goto a9
aF:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bO, bP, bQ, bR, bS, e, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, c, h, k, aj, ak, al, aR, K, aS, L, aT, aU int32
	var am, b6, b7, b8, b9, ca, cb, cc, j, cd, ce, aV, aW, aX, cf, an int32
	var N, ao, l, n, cg, O, ch, aY, ci, cj, ap, ck, aq, cl, aZ, a0 int32
	var ar, a1, a2, a3, as, a4, cm, cn, a5, a6, at, a7, au, av, a8, B int32
	var co, cp, aw, ax, ay, a9, cq, cr, ba, az, P, aA, F, G, cs, bb int32
	var ct, Q, R, S, o, cu, bc, cv, cw, aB, T, U, i, aC, cx, V int32
	var cy, bd, cz, cA, be, cB, aD, aE, cC, aF, bf, H, cD, bg, bh, aG int32
	var bi, bj, bk, aH, bl, cE, cF, bm, bn, aI, bo, bp, bq, br, C, cG int32
	var cH, aJ, aK, aL, bs, cI, cJ, bt, bu, aM, aN, bv, cK, d, W, aO int32
	var I, cL, bw, X, Y, cM, cN, Z, cO, cP, cQ, cR, bx, by, bz, cS int32
	var bA, bB, D, cT, bC, cU, aa, aP, cV, bD, ab, ac, cW, cX, ad, cY int32
	var cZ, c0, c1, bE, bF, bG, c2, bH, ae, E, c3, bI, c4, bJ, af, ag int32
	var c5, c6, ah, c7, c8, bK, c9, p, q, r, s, t, da, bL, db, dc int32
	var u, dd, de, aQ, df, dg, ai, bM, bN, dh, di, dj, dk, J, dl, v int32
	var w, x, y, z, A, dm, dn, do, dp, dq, dr, f, ds, dt, du int32
	g = 0
	bO = m.G1
	if bO == 2 {
		goto h
	}
	c = l0
	h = l1
	k = l2
	aj = l3
	ak = l4
	al = g
	aR = g
	K = g
	aS = g
	L = g
	aT = g
	aU = g
	am = g
i:
	b6 = m.G1
	if b6 == 2 {
		goto j
	}
	j = g
k:
	cd = m.G1
	if cd == 0 {
		goto l
	}
	N = aR
	ao = aS
	l = aT
	n = aU
m:
	cg = m.G1
	if cg == 0 {
		goto n
	}
	O = al
o:
	ch = m.G1
	aY = 0
	if base.B2i32(ch == aY)|base.B2i32(j == aY) != 0 {
		goto p
	}
q:
	cj = m.G1
	if cj == 0 {
		J = O
		goto c
	}
	ap = O
r:
	ck = m.G1
	if ck != 0 {
		goto s
	}
	aq = base.B2i32(h == 0)
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	aB = ap
	T = aq
	U = K
	i = ao
	aC = L
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	V = aB
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		J = V
		goto c
	}
	be = V
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	d = be
	W = T
	aO = U
	I = aC
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	X = W
	Y = aO
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	Z = Y
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	bx = I
K:
	by = Z
	bz = bx
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
N:
	bA = X
	bB = by
	D = bz
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	aa = bA
	aP = bB
Q:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	ab = aa
	ac = aP
S:
	cW = m.G1
	if cW == 0 {
		goto T
	}
	ad = ac
U:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
W:
	c0 = m.G1
	if c0 == 0 {
		goto X
	}
	bE = D
Y:
	bF = ad
	bG = bE
Z:
	c2 = m.G1
	if c2 == 0 {
		goto aa
	}
ab:
	bH = ab
	ae = bF
	E = bG
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
	af = bH
	ag = i
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	ah = ag
ag:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 4) != 0 {
		goto ah
	}
ai:
	bK = ah
aj:
	c9 = m.G1
	if c9 == 0 {
		goto ak
	}
al:
	p = d
	q = af
	r = ae
	s = bK
	t = E
b:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 5) != 0 {
		goto am
	}
	u = q
an:
	dd = m.G1
	de = m.G1
	if de != 0 {
		goto ao
	}
	if u == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ak
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	df = n | k&8
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ai = aQ
	bM = base.B2i32(dg == aQ)
aq:
	if bM != 0 {
		goto ar
	}
	bN = 1
as:
	if bN != 0 {
		goto at
	}
au:
	dk = m.G1
	if dk == 0 {
		goto av
	}
aw:
	J = ai
c:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 52
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bT
	h = b5
	k = bU
	aj = bV
	ak = bW
	al = bY
	aR = bZ
	K = b0
	aS = b1
	L = b2
	aT = b3
	aU = b4
	am = bX
	goto i
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = A
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = n
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 52
	m.StepsLeft = b
	return 0
j:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	j = cc
	goto k
l:
	ce = m.G0
	aV = ce - 16
	m.G0 = aV
	aW = 2
	if k == 8 {
		goto ay
	}
	aX = k
az:
	cf = base.B2i32(k == 4)
	if k == 4 {
		goto aA
	}
	an = aX
aB:
	N = base.B2i32(4294967292 < uint32(an-4))
	ao = cf
	l = aV
	n = an
	goto m
ay:
	aX = aW
	goto az
aA:
	an = aW
	goto aB
n:
	if N != 0 {
		ap = al
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 195544
	*(*int32)(unsafe.Add(a, uint32(l))) = 16870143
	O = 21
	goto o
p:
	m.StepsLeft = b - 1
	Fn1577(m, 21, 16911088, l)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		v = O
		w = N
		x = K
		y = ao
		z = L
		A = 0
		goto a
	}
	goto q
s:
	aq = N
	goto t
u:
	if aq == 0 {
		goto aC
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = ap
	R = K
	S = L
	o = ct
aD:
	cu = base.B2i32(o == 0)
	if o == 0 {
		p = Q
		q = cu
		r = R
		s = o
		t = S
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = base.B2i32(bc == 0)
	if bc == 0 {
		p = Q
		q = cv
		r = R
		s = o
		t = S
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+208))
	aB = Q
	T = base.B2i32(cw == 0)
	U = R
	i = o
	aC = S
	goto v
aC:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aZ != 0 {
		goto aE
	}
	as = g
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if a4 != 0 {
		goto aG
	}
	a6 = c + 460
	at = c + 464
aH:
	a7 = 18703460
	au = *(*int32)(unsafe.Add(a, uint32(a6)))
	if au == 0 {
		P = au
		aA = at
		F = a7
		goto d
	}
	av = au
	a8 = at
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(a8)))
	co = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if as != co {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aw = cp
	ax = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay == a9 {
		goto aK
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[10]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[10]))))
	if cq != cr {
		goto f
	}
aL:
	ba = 1
	aw = aw + ba
	ax = ax + ba
	goto aJ
aE:
	a0 = aZ
	ar = h + 1
	a1 = g
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = (a1 + a0&223) * -1640531535
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if a3 != 0 {
		a0 = a3
		ar = ar + 1
		a1 = a2
		goto aM
	}
	as = a2
	goto aF
aG:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cn = base.I32_rem_u_s(as, cm)
	a5 = a4 + cn<<3
	a6 = a5
	at = a5 + 4
	goto aH
d:
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cs = base.B2i32(G == 0)
	if G == 0 {
		p = G
		q = cs
		r = P
		s = aA
		t = F
		goto b
	}
	bb = 20
	Q = G
	R = P
	S = F
	o = G + n*bb - bb
	goto aD
aN:
	P = az
	aA = B
	F = a7
	goto d
f:
	az = av - 1
	if az != 0 {
		av = az
		a8 = B
		goto aI
	}
	goto aN
aK:
	if ay != 0 {
		goto aL
	}
	P = av
	aA = B
	F = B
	goto d
w:
	if T != 0 {
		be = aB
		goto A
	}
	V = 5
	goto x
y:
	m.StepsLeft = b - 1
	Fn1656(m, c, 5, 16800796, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cz = m.G1
	if cz == bd {
		v = V
		w = T
		x = U
		y = i
		z = aC
		A = bd
		goto a
	}
	goto z
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD != 0 {
		goto aO
	}
	bf = aD
aP:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	cD = base.B2i32(n != H&247)
	if n != H&247 {
		p = bf
		q = cD
		r = U
		s = i
		t = H
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bg == 0 {
		goto aQ
	}
	bh = bg
	aG = h + 1
	bi = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = (bi + bh&223) * -1640531535
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bk != 0 {
		bh = bk
		aG = aG + 1
		bi = bj
		goto aR
	}
	aH = bj
aS:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if bl != 0 {
		goto aT
	}
	bn = c + 460
	aI = c + 464
aU:
	bo = 18703460
	bp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bp == 0 {
		aM = bo
		aN = aI
		goto e
	}
	bq = aI
	br = bp
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aH != cG {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aJ = cH
	aK = h
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL == bs {
		goto aX
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[10]))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[10]))))
	if cI != cJ {
		goto g
	}
aY:
	bt = 1
	aJ = aJ + bt
	aK = aK + bt
	goto aW
aO:
	aE = aD
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+152)) = uint8(cC)
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if aF != 0 {
		aE = aF
		goto aZ
	}
	bf = aF
	goto aP
aQ:
	aH = 0
	goto aS
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cF = base.I32_rem_u_s(aH, cE)
	bm = bl + cF<<3
	bn = bm
	aI = bm + 4
	goto aU
e:
	bv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	d = bv
	W = base.B2i32(H != cK)
	aO = aN
	I = H
	goto C
a0:
	aM = bo
	aN = C
	goto e
g:
	bu = br - 1
	if bu != 0 {
		bq = C
		br = bu
		goto aV
	}
	goto a0
aX:
	if aL != 0 {
		goto aY
	}
	aM = C
	aN = C
	goto e
D:
	if W != 0 {
		bA = W
		bB = aO
		D = I
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = bw
	Y = base.B2i32(bw == 0)
	goto E
F:
	if Y != 0 {
		by = Y
		bz = I
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = cN
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		v = d
		w = X
		x = Z
		y = i
		z = I
		A = 2
		goto a
	}
	goto I
J:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bx = cR
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto N
P:
	bC = D & 255
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	aa = base.B2i32(bC != cU)
	aP = bC
	goto Q
R:
	if aa != 0 {
		bH = aa
		ae = aP
		E = D
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = bD
	ac = base.B2i32(bD == 0)
	goto S
T:
	if ac != 0 {
		bF = ac
		bG = D
		goto Z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = cX
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		v = d
		w = ab
		x = ad
		y = i
		z = D
		A = 3
		goto a
	}
	goto W
X:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bE = c1
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto ab
ad:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	c4 = base.B2i32(bI != E&255)
	if bI != E&255 {
		p = d
		q = c4
		r = ae
		s = i
		t = E
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	af = bJ
	ag = base.B2i32(bJ == 0)
	goto ae
af:
	if ag != 0 {
		bK = ag
		goto aj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ah = c6
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		v = d
		w = af
		x = ae
		y = ah
		z = E
		A = 4
		goto a
	}
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto al
am:
	bL = 1
	m.StepsLeft = b - 1
	db = Fn1829(m, c, n, h, bL)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bL {
		v = p
		w = q
		x = r
		y = s
		z = t
		A = 5
		goto a
	}
	u = db
	goto an
ao:
	ai = p
	bM = h
	goto aq
ap:
	J = 7
	goto c
ar:
	bN = dd
	goto as
at:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(j == 6) != 0 {
		goto a1
	}
a2:
	dj = m.G1
	if dj == 0 {
		J = ai
		goto c
	}
	goto au
a1:
	m.StepsLeft = b - 1
	Fn1651(m, c, 0)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		v = ai
		w = u
		x = r
		y = s
		z = t
		A = 6
		goto a
	}
	goto a2
av:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	goto aw
ax:
	m.G0 = l + 16
	m.StepsLeft = b
	return J
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cv, cw, cx, cy, cz, e, cA, cB, cC, cD, cE, cF, cG, cH, c int32
	var aB, h, a7, G, a8, j, k, cI, cJ, cK, cL, cM, cN, cO, l, cP int32
	var cQ, a9, i, f, n, cR, cS, cT, ai, aj, ak, cU, ba, cV, cW, bb int32
	var cX, bc, aC, bd, cY, cZ, be, aD, bf, c0, c1, bg, aE, bh, c2, c3 int32
	var bi, aF, bj, c4, c5, c6, c7, al, am, U, an, c8, c9, bk, da, aG int32
	var db, dc, bl, bm, bn, bo, bp, dd, de, df, bq, O, aH, V, W, dg int32
	var dh, di, dj, dk, ao, dl, br, dm, dn, o, do, ap, bs, bt, bu, bv int32
	var X, Y, dp, bw, dq, bx, dr, by, bz, bA, ds, dt, bB, bC, aI, bD int32
	var bE, du, bF, bG, bH, bI, dv, bJ, aq, bK, bL, dw, bM, dx, bN, dy int32
	var dz, bO, ar, bP, bQ, dA, bR, dB, bS, dC, dD, aJ, as, aK, aL, dE int32
	var dF, bT, aM, dG, dH, dI, aN, dJ, P, bU, Q, bV, at, dK, dL, dM int32
	var Z, H, dN, bW, dO, dP, dQ, aO, dR, bX, aP, dS, dT, dU, J, dV int32
	var dW, dX, dY, au, aQ, dZ, d0, d1, bY, d2, aa, bZ, av, b0, b1, d3 int32
	var aR, d4, aS, aw, aT, d5, d6, d7, ax, ay, aU, aV, d8, d9, ea, b2 int32
	var eb, ec, b3, aW, ed, b4, b5, ee, b6, b7, d, ef, p, q, r, s int32
	var t, u, v, w, eg, eh, ei, ej, ek, el, g, em, en, eo int32
	var ab, ep, eq, er, es, et, I, x, y, z, A, eu, az, b8, b9, ev int64
	var ca, aX, aA, ew, aY, cb, aZ, cc, ac, K, R, ad, cd, ce, S, a0 int64
	var ex, L, a1, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, a2, a3, a4 int64
	var a5, a6, cp, ae, af, ag, ah, ey, T, cq, cr, cs, ct, cu, ez, eA int64
	var B, C, D, E, F int64
	N = 0
	ab = 0
	cv = m.G1
	if cv == 2 {
		goto d
	}
	c = l0
	aB = l1
	h = l2
	a7 = N
	G = N
	a8 = N
	j = N
	k = N
	I = ab
	x = ab
	y = ab
	z = ab
	A = ab
e:
	cI = m.G1
	if cI == 2 {
		goto f
	}
	l = N
g:
	cP = m.G1
	if cP == 0 {
		goto h
	}
	i = aB
	f = a7
	n = a8
i:
	cR = m.G1
	if cR == 0 {
		goto j
	}
	ai = i
	aj = h
	ak = f
k:
	cU = m.G1
	ba = 0
	if base.B2i32(cU == ba)|base.B2i32(l == ba) != 0 {
		goto l
	}
	bb = ai
m:
	cX = m.G1
	if cX == 0 {
		goto n
	}
	bc = bb
	aC = aj
	bd = ak
o:
	cY = m.G1
	if cY == 0 {
		goto p
	}
	be = bc
	aD = aC
	bf = bd
q:
	c0 = m.G1
	if c0 == 0 {
		goto r
	}
	bg = be
	aE = aD
	bh = bf
s:
	c2 = m.G1
	if c2 == 0 {
		goto t
	}
	bi = bg
	aF = aE
	bj = bh
u:
	c4 = m.G1
	if c4 == 0 {
		goto v
	}
	al = bi
	am = aF
	U = bj
	an = G
	az = I
w:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aG = al
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	bl = aG
	cc = az
	ac = x
	K = y
	R = A
A:
	bm = bl
	bn = am
	bo = U
	bp = an
	ad = cc
	cd = z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = m.G1
	if dd == 0 {
		goto C
	}
	bq = bm
	O = bo
	S = ad
D:
	aH = bq
	V = bn
	W = bp
	a0 = cd
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	L = a0
G:
	di = m.G1
	if di == 0 {
		goto H
	}
	ao = aH
I:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	o = ao
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	X = V
	Y = W
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	by = o
	bz = X
	bA = Y
O:
	ds = m.G1
	if ds == 0 {
		goto P
	}
	bB = bz
Q:
	bC = by
	aI = bB
	bD = O
	bE = bA
R:
	du = m.G1
	if du == 0 {
		goto S
	}
T:
	bF = bC
	bG = aI
	bH = bD
	bI = bE
U:
	dv = m.G1
	if dv == 0 {
		goto V
	}
	bJ = bF
	aq = bG
	bK = bH
	bL = bI
	cf = S
	cg = ac
	ch = K
	ci = L
	cj = R
W:
	dw = m.G1
	if dw == 0 {
		goto X
	}
	bO = bJ
	ar = aq
	bP = bK
	bQ = bL
	ck = cf
	cl = cg
	cm = ch
	cn = ci
	co = cj
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	aJ = bO
	as = ar
	aK = bP
	aL = bQ
	a2 = ck
	a3 = cl
	a4 = cm
	a5 = cn
	a6 = co
aa:
	dE = m.G1
	if dE == 0 {
		goto ab
	}
	aM = c
ac:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(l == 4) != 0 {
		goto ad
	}
	aN = aM
ae:
	dJ = m.G1
	if dJ == 0 {
		goto af
	}
	P = aN
	bU = aJ
	Q = as
	bV = aK
	at = aL
	cp = a2
	ae = a3
	af = a4
	ag = a5
	ah = a6
ag:
	dK = m.G1
	if dK == 0 {
		goto ah
	}
	Z = bU
	H = bV
	T = cp
ai:
	dN = m.G1
	if Z != 0 {
		goto aj
	}
	bW = 1
ak:
	if bW != 0 {
		goto al
	}
	aP = Z
am:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(l == 6) != 0 {
		goto an
	}
	J = aP
ao:
	dV = m.G1
	if dV == 0 {
		goto ap
	}
	au = P
	aQ = at
aq:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(l == 7) != 0 {
		goto ar
	}
	bY = au
as:
	d2 = m.G1
	if d2 == 0 {
		goto at
	}
	aa = bY
	bZ = J
	av = Q
	b0 = H
	b1 = aQ
	cq = T
	cr = ae
	cs = af
	ct = ag
	cu = ah
au:
	d3 = m.G1
	if d3 == 0 {
		goto av
	}
	aS = bZ
	aw = b0
	aT = b1
aw:
	d5 = m.G1
	if d5 == 0 {
		goto ax
	}
	ax = aS
	ay = aT
	aU = j
	aV = k
ay:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 8) != 0 {
		goto az
	}
	b2 = ay
aA:
	eb = m.G1
	if eb == 0 {
		goto aB
	}
	b3 = ax
aC:
	aW = b3
c:
	ed = m.G1
	if ed == 0 {
		goto aD
	}
	b4 = av
	b5 = aw
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
	b7 = b5
aG:
	d = b7
a:
	ef = m.G1
	if ef == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 72
	cz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ep = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eq = *(*int64)(unsafe.Add(a, uint32(e)+32))
	er = *(*int64)(unsafe.Add(a, uint32(e)+40))
	es = *(*int64)(unsafe.Add(a, uint32(e)+48))
	et = *(*int64)(unsafe.Add(a, uint32(e)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cA
	aB = cH
	h = cB
	a7 = cC
	G = cD
	a8 = cE
	j = cF
	k = cG
	I = ep
	x = eq
	y = er
	z = et
	A = es
	goto e
b:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = w
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = v
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 72
	m.StepsLeft = b
	return 0
f:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	l = cO
	goto g
h:
	cQ = m.G0
	a9 = cQ - 160
	m.G0 = a9
	i = aB - 1
	f = 12
	n = a9
	goto i
j:
	switch i {
	case 0:
		bc = i
		aC = h
		bd = f
		goto o
	default:
		d = f
		goto a
	case 3:
		be = i
		aD = h
		bf = f
		goto q
	case 4:
		bi = i
		aF = h
		bj = f
		goto u
	case 5:
		bg = i
		aE = h
		bh = f
		goto s
	case 9:
		bJ = i
		aq = h
		bK = f
		bL = G
		cf = I
		cg = x
		ch = y
		ci = z
		cj = A
		goto W
	case 11:
		aJ = i
		as = h
		aK = f
		aL = G
		a2 = I
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		goto aa
	case 12:
		bO = i
		ar = h
		bP = f
		bQ = G
		ck = I
		cl = x
		cm = y
		cn = z
		co = A
		goto Y
	case 15:
		P = c
		bU = i
		Q = h
		bV = f
		at = G
		cp = I
		ae = x
		af = y
		ag = z
		ah = A
		goto ag
	case 19:
		aa = c
		bZ = i
		av = h
		b0 = f
		b1 = G
		cq = I
		cr = x
		cs = y
		ct = z
		cu = A
		goto au
	case 39:
		b4 = h
		b5 = f
		goto aE
	case 42:
	}
	cS = *(*int32)(unsafe.Add(a, _consts[11]))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = cT
	aj = cS
	ak = 0
	goto k
l:
	m.StepsLeft = b - 1
	cV = m.T0[aj].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = c
		q = ai
		r = aj
		s = ak
		t = G
		u = j
		v = k
		B = I
		C = x
		D = y
		E = z
		F = A
		w = 0
		goto b
	}
	bb = cV
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	d = ak
	goto a
p:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cZ
	d = 0
	goto a
r:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c1
	d = 0
	goto a
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c3
	d = 0
	goto a
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if !(c5 <= 0) {
		eu = *(*int64)(unsafe.Add(a, uint32(aF)))
		c6 = *(*int32)(unsafe.Add(a, _consts[12]))
		c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
		al = c7
		am = n + 16
		U = 0
		an = c6
		az = eu
		goto w
	}
	d = 0
	goto a
x:
	m.StepsLeft = b - 1
	c9 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, al, am)
	a = m.M
	b = m.StepsLeft
	bk = 1
	da = m.G1
	if da == bk {
		p = c
		q = al
		r = am
		s = U
		t = an
		u = j
		v = k
		B = az
		C = x
		D = y
		E = z
		F = A
		w = bk
		goto b
	}
	aG = c9
	goto y
z:
	if aG != 0 {
		goto aI
	}
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	b9 = b8 + az - 1
	ev = base.I64_rem_s(b9, b8)
	ca = b9 - ev
	aX = *(*int64)(unsafe.Add(a, uint32(n)+64))
	if ca <= aX {
		d = U
		goto a
	}
	aA = int64(*(*int32)(unsafe.Add(a, uint32(n)+72)))
	ew = base.I64_rem_s(aX, aA)
	aY = ew ^ -1 + aX + aA
	cb = ca - 1
	aZ = cb + aA
	dc = base.B2i32(aZ <= aY)
	if aZ <= aY {
		d = U
		goto a
	}
	bl = dc
	cc = aY
	ac = aA
	K = cb
	R = aZ
	goto A
aI:
	d = 1802
	goto a
C:
	de = base.B2i32(ad < K)
	if ad < K {
		goto aJ
	}
	ce = K
aK:
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = de
	O = df
	S = ce
	goto D
aJ:
	ce = ad
	goto aK
F:
	m.StepsLeft = b - 1
	ex = Fn9588(m, O, S, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		p = c
		q = aH
		r = V
		s = O
		t = W
		u = j
		v = k
		B = S
		C = ac
		D = K
		E = a0
		F = R
		w = 2
		goto b
	}
	L = ex
	goto G
H:
	dj = base.B2i32(L < 0)
	if L < 0 {
		by = dj
		bz = V
		bA = W
		goto O
	}
	dk = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = dk
	goto I
J:
	br = 1
	m.StepsLeft = b - 1
	dm = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, O, 17010062, br)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == br {
		p = c
		q = ao
		r = V
		s = O
		t = W
		u = j
		v = k
		B = S
		C = ac
		D = K
		E = L
		F = R
		w = 3
		goto b
	}
	o = dm
	goto K
L:
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	bs = 0
	bt = base.B2i32(bs <= o)
	if bt == bs {
		goto aL
	}
	bv = bt
aM:
	X = ap
	Y = bv
	goto M
aL:
	bu = base.B2i32(ap == 27)
	if ap == 27 {
		aH = o
		V = ap
		W = bu
		a0 = L
		goto E
	}
	bv = bu
	goto aM
N:
	bw = base.B2i32(o < 0)
	if o < 0 {
		bC = o
		aI = X
		bD = bw
		bE = Y
		goto R
	}
	dq = base.B2i32(o != 1)
	if o != 1 {
		bF = dq
		bG = X
		bH = bw
		bI = Y
		goto U
	}
	bx = 0
	a1 = S + ac
	dr = base.B2i32(R <= a1)
	if R <= a1 {
		d = bx
		goto a
	}
	bm = dr
	bn = X
	bo = bx
	bp = Y
	ad = a1
	cd = L
	goto B
P:
	dt = *(*int32)(unsafe.Add(a, _consts[14]))
	bB = dt
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aI
	goto T
V:
	d = 778
	goto a
X:
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bM < 0 {
		goto aN
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if bM == 0 {
		goto aO
	}
	dz = bN | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(dz)
	d = 0
	goto a
aN:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = int32(uint32(dx)>>2) & 1
	d = 0
	goto a
aO:
	dy = bN & 65531
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(dy)
	d = 0
	goto a
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bR < 0 {
		goto aP
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	if bR == 0 {
		goto aQ
	}
	dD = bS | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(dD)
	d = 0
	goto a
aP:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(uint32(dB)>>4) & 1
	d = 0
	goto a
aQ:
	dC = bS & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(dC)
	d = 0
	goto a
ab:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	aM = bT
	goto ac
ad:
	m.StepsLeft = b - 1
	dH = Fn1608(m, 16819180, n)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		p = aM
		q = aJ
		r = as
		s = aK
		t = aL
		u = j
		v = k
		B = a2
		C = a3
		D = a4
		E = a5
		F = a6
		w = 4
		goto b
	}
	aN = dH
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(as))) = aN
	d = 0
	goto a
ah:
	dL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ey = int64(*(*int32)(unsafe.Add(a, uint32(dL)+8)))
	dM = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = dM
	H = 0
	T = ey
	goto ai
aj:
	bW = dN
	goto ak
al:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(l == 5) != 0 {
		goto aR
	}
	aO = Z
aS:
	dR = m.G1
	if aO != 0 {
		goto aT
	}
	bX = 1
aU:
	if bX == 0 {
		d = H
		goto a
	}
	aP = aO
	goto am
aR:
	m.StepsLeft = b - 1
	dP = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		p = P
		q = Z
		r = Q
		s = H
		t = at
		u = j
		v = k
		B = T
		C = ae
		D = af
		E = ag
		F = ah
		w = 5
		goto b
	}
	aO = dP
	goto aS
aT:
	bX = dR
	goto aU
an:
	m.StepsLeft = b - 1
	dT = Fn1588(m, T)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		p = P
		q = aP
		r = Q
		s = H
		t = at
		u = j
		v = k
		B = T
		C = ae
		D = af
		E = ag
		F = ah
		w = 6
		goto b
	}
	J = dT
	goto ao
ap:
	dW = base.B2i32(J == 0)
	if J == 0 {
		d = H
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	au = dY
	aQ = dW
	goto aq
ar:
	m.StepsLeft = b - 1
	d0 = Fn1614(m, au, J)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		p = au
		q = J
		r = Q
		s = H
		t = aQ
		u = j
		v = k
		B = T
		C = ae
		D = af
		E = ag
		F = ah
		w = 7
		goto b
	}
	bY = d0
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(Q))) = J
	d = H
	goto a
av:
	aR = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aS = aR
	aw = aR
	aT = base.B2i32(d4 == aR)
	goto aw
ax:
	if aT != 0 {
		aW = aS
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	d7 = *(*int32)(unsafe.Add(a, _consts[16]))
	ax = 1
	ay = d6
	aU = n + 16
	aV = d7
	goto ay
az:
	m.StepsLeft = b - 1
	d9 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ay, aU)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		p = aa
		q = ax
		r = av
		s = aw
		t = ay
		u = aU
		v = aV
		B = cq
		C = cr
		D = cs
		E = ct
		F = cu
		w = 8
		goto b
	}
	b2 = d9
	goto aA
aB:
	if b2 != 0 {
		aW = ax
		goto c
	}
	ez = *(*int64)(unsafe.Add(a, uint32(n)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eA = *(*int64)(unsafe.Add(a, uint32(ec)+8))
	b3 = base.B2i32(ez != eA)
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(av))) = aW
	d = aw
	goto a
aF:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6
	b7 = b6
	goto aG
aH:
	m.G0 = n + 160
	m.StepsLeft = b
	return d
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b8, b9, ca, cb, cc, j, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, b, e, J, d, K, h, bk, bl, aF, ad, L, G int32
	var aG, cq, cr, cs, ct, cu, cv, cw, q, cx, cy, bm, cz, ae, f, cA int32
	var aH, cB, bn, Q, bo, af, bp, cC, bq, aI, cD, cE, ag, p, r, g int32
	var cF, R, br, cG, bs, bt, aJ, ah, cH, bu, cI, cJ, aK, cK, aL, N int32
	var cL, bv, cM, bw, S, T, cN, bx, cO, cP, by, cQ, aM, cR, aN, cS int32
	var cT, cU, bz, U, aO, aP, cV, bA, bB, bC, bD, cW, cX, V, H, cY int32
	var cZ, I, c0, c1, W, bE, ai, c2, bF, bG, c3, bH, bI, bJ, bK, c4 int32
	var aQ, l, n, o, i, O, c5, bL, c6, c7, c8, aj, c9, da, db, X int32
	var dc, Y, dd, aR, bM, ak, aS, de, df, dg, bN, bO, dh, aT, bP, al int32
	var P, Z, di, am, dj, dk, aU, aV, dl, bQ, an, aW, dm, dn, do, ao int32
	var dp, dq, dr, bR, bS, bT, bU, bV, aX, ds, aY, bW, dt, bX, aa, bY int32
	var ap, du, dv, aq, bZ, b0, b1, dw, ab, aZ, ar, as, b2, dx, dy, b3 int32
	var dz, dA, b4, dB, at, dC, a0, dD, b5, b6, a1, dE, dF, au, a2, a3 int32
	var a4, a5, dG, dH, dI, a6, b7, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, dJ, av, aw, ax, ac, ay, az, aA, aB, aC, aD, aE, dK, bi int32
	var bj, dL, dM, t, dN, u, v, w, x, y, z, A, B, C, D, E int32
	var F, dO, dP, dQ, dR, dS, dT, k, dU, dV, dW int32
	s = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	b = l0
	e = l1
	J = l2
	d = l3
	K = l4
	h = l5
	bk = s
	bl = s
	aF = s
	ad = s
	L = s
	G = s
	aG = s
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	q = s
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	ae = bk
	f = bl
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	ag = K
	p = ae
	r = aF
	g = aG
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	aJ = ag
	ah = ad
s:
	cH = m.G1
	bu = 0
	if base.B2i32(cH == bu)|base.B2i32(q == bu) != 0 {
		goto t
	}
	aK = aJ
u:
	cK = m.G1
	if cK == 0 {
		U = aK
		aO = p
		aP = ah
		goto e
	}
	aL = aK
	N = ah
f:
	cL = m.G1
	if cL == 0 {
		goto v
	}
	S = aL
	T = p
w:
	cN = m.G1
	if S != 0 {
		goto x
	}
	bx = 1
y:
	if bx != 0 {
		goto z
	}
	aN = S
A:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
	bz = aN
C:
	U = bz
	aO = T
	aP = N
e:
	cV = m.G1
	if U != 0 {
		goto D
	}
	bA = 1
E:
	if bA == 0 {
		t = U
		goto b
	}
	bB = U
	bC = aO
	bD = aP
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	aQ = bB
	l = bC
	n = r
	o = bD
	i = L
	O = G
H:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
	aj = aQ
J:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
	X = aj
L:
	dc = m.G1
	if dc != 0 {
		goto M
	}
	Y = base.B2i32(X == 0)
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	ak = X
	aS = l
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(q == 4) != 0 {
		goto Q
	}
R:
	dg = m.G1
	if dg == 0 {
		t = ak
		goto b
	}
	bN = ak
	bO = aS
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	bP = bN
U:
	al = bP
	P = bO
	Z = Y
c:
	di = m.G1
	if di != 0 {
		goto V
	}
	am = base.B2i32(i+g <= P)
W:
	dj = m.G1
	if dj == 0 {
		goto X
	}
	an = am
	aW = P
Y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(q == 5) != 0 {
		goto Z
	}
	ao = an
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bT = ao
	bU = aW
ac:
	bV = bT
	aX = bU
ad:
	ds = m.G1
	if ds == 0 {
		goto ae
	}
	bX = bV
af:
	aa = bX
	bY = aX
	ap = Z
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	au = e
	a2 = d
	a3 = aa
	a4 = h
	a5 = bY
ai:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(q == 6) != 0 {
		goto aj
	}
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	b7 = a3
am:
	a7 = b
	a8 = au
	a9 = a2
	ba = b7
	bb = a4
	bc = a5
	bd = n
	be = o
	bf = i
	bg = ap
	bh = g
g:
	dJ = m.G1
	if dJ == 0 {
		goto an
	}
	av = a7
	aw = a8
	ax = a9
	ac = ba
	ay = bb
	az = bc
	aA = bd
	aB = be
	aC = bf
	aD = bg
	aE = bh
d:
	dK = m.G1
	if dK == 0 {
		goto ao
	}
	bi = av
	bj = ac
ap:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 7) != 0 {
		goto aq
	}
ar:
	t = bj
b:
	dN = m.G1
	if dN == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 52
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+44))
	co = *(*int32)(unsafe.Add(a, uint32(j)+48))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = cd
	e = cp
	J = ce
	d = cf
	K = cg
	h = ch
	bk = ci
	bl = cj
	aF = ck
	ad = cl
	L = cm
	G = cn
	aG = co
	goto k
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = F
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = E
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 52
	m.StepsLeft = c
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	q = cw
	goto m
n:
	cy = m.G0
	bm = cy - 32
	m.G0 = bm
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ae = cz
	f = bm
	goto o
p:
	if ae == 0 {
		goto at
	}
	bn = aG
au:
	if K == 0 {
		goto av
	}
	if d == 0 {
		Q = K
		goto h
	}
	base.MemoryCopy(m, K, J, d)
	Q = K
h:
	bo = 16711935
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.I32_rotr(h, int32(24))&bo | base.I32_rotr(h&bo, int32(8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bp = 1
	cC = af + bp
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(af<<2+b)+36)) = Q
	bq = af<<(uint(bp)%32) + b
	*(*uint16)(unsafe.Add(a, uint32(bq)+28)) = uint16(e)
	a7 = bq
	a8 = e
	a9 = d
	ba = Q
	bb = af
	bc = ae
	bd = aF
	be = ad
	bf = L
	bg = G
	bh = bn
	goto g
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+28)))
	ag = base.B2i32(cE&4 == 0)
	p = cD
	r = aI
	g = aH
	goto q
at:
	aH = d + 2
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH <= cB {
		goto aw
	}
	bn = aH
	goto au
av:
	Q = J
	goto h
r:
	if ag != 0 {
		aL = ag
		N = ad
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+24))
	br = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cG = base.B2i32(uint32(br) < uint32(R))
	if uint32(br) < uint32(R) {
		aL = cG
		N = R
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)+104))
	bt = base.B2i32(bs == 0)
	if bs == 0 {
		bB = bt
		bC = p
		bD = R
		goto F
	}
	aJ = bt
	ah = R
	goto s
t:
	m.StepsLeft = c - 1
	cI = Fn1672(m, r)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		u = b
		v = e
		w = d
		x = aJ
		y = h
		z = p
		A = r
		B = ah
		C = L
		D = G
		E = g
		F = 0
		goto a
	}
	aK = cI
	goto u
v:
	bv = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if bv != 0 {
		t = bv
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)+156))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+168))
	S = base.B2i32(uint32(cM) <= uint32(bw))
	T = bw
	goto w
x:
	bx = cN
	goto y
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(q == 1) != 0 {
		goto ax
	}
	aM = S
ay:
	cR = m.G1
	if cR == 0 {
		U = aM
		aO = T
		aP = N
		goto e
	}
	aN = aM
	goto A
ax:
	m.StepsLeft = c - 1
	cP = Fn1673(m, r)
	a = m.M
	c = m.StepsLeft
	by = 1
	cQ = m.G1
	if cQ == by {
		u = b
		v = e
		w = d
		x = S
		y = h
		z = T
		A = r
		B = N
		C = L
		D = G
		E = g
		F = by
		goto a
	}
	aM = cP
	goto ay
B:
	m.StepsLeft = c - 1
	cT = Fn1674(m, r)
	a = m.M
	c = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = b
		v = e
		w = d
		x = aN
		y = h
		z = T
		A = r
		B = N
		C = L
		D = G
		E = g
		F = 2
		goto a
	}
	bz = cT
	goto C
D:
	bA = cV
	goto E
G:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	H = cX + V
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	I = cY<<8 | cZ
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	W = c0 + c1<<1
	if uint32(I) < uint32(W) {
		goto az
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c3)+40))
	bI = base.B2i32(bH < I)
	if bH < I {
		av = b
		aw = e
		ax = d
		ac = 76009
		ay = h
		az = I
		aA = H
		aB = V
		aC = W
		aD = bI
		aE = g
		goto d
	}
	bJ = I
	bK = bI
aA:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	aQ = c4
	l = bJ
	n = H
	o = V
	i = W
	O = bK
	goto H
az:
	bE = 76006
	if I != 0 {
		av = b
		aw = e
		ax = d
		ac = bE
		ay = h
		az = I
		aA = H
		aB = V
		aC = W
		aD = G
		aE = g
		goto d
	}
	ai = 65536
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	bG = base.B2i32(bF == ai)
	if bF == ai {
		bJ = ai
		bK = bG
		goto aA
	}
	av = b
	aw = e
	ax = d
	ac = bE
	ay = h
	az = ai
	aA = H
	aB = V
	aC = W
	aD = bG
	aE = g
	goto d
I:
	if aQ == 0 {
		goto aB
	}
	c8 = base.B2i32(uint32(l) < uint32(i+2))
	if uint32(l) < uint32(i+2) {
		al = c8
		P = l
		Z = O
		goto c
	}
aC:
	aj = f + 28
	goto J
aB:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	c6 = base.B2i32(bL == 0)
	if bL == 0 {
		al = c6
		P = l
		Z = O
		goto c
	}
	c7 = base.B2i32(uint32(i+2) <= uint32(l))
	if uint32(i+2) <= uint32(l) {
		goto aC
	}
	al = c7
	P = l
	Z = O
	goto c
K:
	m.StepsLeft = c - 1
	da = Fn2020(m, b, d, aj)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = b
		v = e
		w = d
		x = aj
		y = h
		z = l
		A = n
		B = o
		C = i
		D = O
		E = g
		F = 3
		goto a
	}
	X = da
	goto L
M:
	Y = O
	goto N
O:
	if Y != 0 {
		bN = X
		bO = l
		goto S
	}
	aR = X - o
	bM = base.B2i32(i < aR)
	if i < aR {
		aa = aR
		bY = bM
		ap = Y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 76026
	*(*int32)(unsafe.Add(a, uint32(f))) = 16837379
	ak = 11
	aS = bM
	goto P
Q:
	m.StepsLeft = c - 1
	Fn1577(m, 11, 16911088, f)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		u = b
		v = e
		w = d
		x = ak
		y = h
		z = aS
		A = n
		B = o
		C = i
		D = Y
		E = g
		F = 4
		goto a
	}
	goto R
T:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aT != 0 {
		t = aT
		goto b
	}
	bP = aT
	goto U
V:
	am = al
	goto W
X:
	if am != 0 {
		bV = am
		aX = P
		goto ad
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = dk - g
	aV = 4
	dl = base.B2i32(aU < aV)
	if aU < aV {
		goto aD
	}
	bQ = aV
aE:
	an = bQ
	aW = dl
	goto Y
aD:
	bQ = aU
	goto aE
Z:
	m.StepsLeft = c - 1
	dn = Fn2021(m, b, an)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		u = b
		v = e
		w = d
		x = an
		y = h
		z = aW
		A = n
		B = o
		C = i
		D = Z
		E = g
		F = 5
		goto a
	}
	ao = dn
	goto aa
ab:
	if ao != 0 {
		t = ao
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	bR = 1
	bS = (dq | dr<<8 - bR) & 65535
	bT = bS
	bU = bS + bR
	goto ac
ae:
	aY = aX - d
	bW = 8
	dt = aY<<(uint(bW)%32) | int32(uint32(aY&65280)>>(uint(bW)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(dt)
	bX = aY
	goto af
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv - g&65535
	aq = aa + o
	bZ = d - 4
	if bZ != 0 {
		goto aF
	}
aG:
	b1 = 16711935
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_rotr(h, int32(24))&b1 | base.I32_rotr(h&b1, int32(8))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ab = dw + e<<1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if aZ <= e {
		as = aZ
		goto i
	}
	ar = (aZ - e) << 1
	if ar == 0 {
		as = ar
		goto i
	}
	base.MemoryCopy(m, ab+2, ab, ar)
	as = ar
i:
	b2 = 8
	dx = aa<<(uint(b2)%32) | int32(uint32(aa&65280)>>(uint(b2)%32))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(dx)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	b3 = 1
	dz = dy + b3
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	b4 = o + dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	at = dB + b3
	*(*uint8)(unsafe.Add(a, uint32(b4)+4)) = uint8(at)
	if at&255 != at {
		goto aH
	}
	b6 = e
	a1 = at
aI:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+17)))
	if dF == 0 {
		a7 = b
		a8 = b6
		a9 = as
		ba = a1
		bb = ab
		bc = aq
		bd = n
		be = o
		bf = i
		bg = ap
		bh = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	au = f + 28
	a2 = as
	a3 = a1
	a4 = ab
	a5 = aq
	goto ai
aF:
	b0 = 4
	base.MemoryCopy(m, aq+b0, J+b0, bZ)
	goto aG
aH:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	a0 = o + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+3)))
	b5 = dD + 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+3)) = uint8(b5)
	b6 = b5
	a1 = a0
	goto aI
aj:
	m.StepsLeft = c - 1
	Fn1937(m, b, b, J, au)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		u = b
		v = au
		w = a2
		x = a3
		y = a4
		z = a5
		A = n
		B = o
		C = i
		D = ap
		E = g
		F = 6
		goto a
	}
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if a6 != 0 {
		t = a6
		goto b
	}
	b7 = a6
	goto am
an:
	t = 0
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16837379
	bi = f + 16
	bj = 11
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn1577(m, 11, 16911088, bi)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		u = bi
		v = aw
		w = ax
		x = bj
		y = ay
		z = az
		A = aA
		B = aB
		C = aC
		D = aD
		E = aE
		F = 7
		goto a
	}
	goto ar
as:
	m.G0 = f + 32
	m.StepsLeft = c
	return t
}
func Fn2109(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, eM, eN, eO, eP, eQ, k, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var E, ci, a5, aE, a6, a7, cj, a8, a9, e0, e1, e2, e3, e4, e5, e6 int32
	var r, e7, e8, ck, e9, aF, d, fa, fb, cl, fc, cm, aG, ba, bb, fd int32
	var cn, bc, fe, ff, fg, fh, fi, N, fj, fk, fl, fm, fn, fo, F, l int32
	var bd, aH, co, cp, fp, fq, fr, fs, ft, fu, fv, be, fw, fx, cq, ah int32
	var h, fy, cr, fz, cs, fA, fB, bf, fC, ct, cu, fD, bg, fE, fF, cv int32
	var cw, bh, bi, fG, cx, fH, fI, fJ, fK, fL, fM, fN, fO, cy, cz, cA int32
	var fP, fQ, fR, fS, fT, fU, O, fV, fW, fX, fY, fZ, b, cB, cC, f0 int32
	var cD, cE, e, bj, i, G, f1, cF, f2, aI, cG, t, ai, f3, bk, f4 int32
	var aJ, aK, f5, cH, cI, bl, bm, bn, bo, P, aj, cJ, cK, f6, cL, cM int32
	var bp, f7, f8, f9, cN, cO, cP, H, ga, cQ, gb, cR, gc, cS, gd, ge int32
	var gf, gg, bq, br, ak, gh, bs, gi, bt, bu, cT, Q, gj, cU, cV, R int32
	var bv, S, cW, T, gk, gl, bw, gm, cX, cY, bx, aL, aM, aN, aO, aP int32
	var al, am, aQ, aR, g, f, n, gn, cZ, gp, c0, c1, gq, gr, gs, gt int32
	var gu, aS, gv, gw, gx, gy, I, by, U, bz, gz, gA, gB, gC, gD, gE int32
	var gF, gG, c2, gH, gI, c3, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, aT int32
	var gS, gT, gU, c4, gV, gW, gX, c5, gY, c6, gZ, c7, c8, c9, bA, g0 int32
	var aU, g1, da, db, dc, V, J, dd, de, g2, df, an, K, g3, bB, ao int32
	var ap, g4, dg, g5, dh, g6, g7, g8, g9, ha, bC, hb, hc, hd, W, bD int32
	var bE, he, hf, hg, hh, hi, hj, hk, hl, di, dj, hm, hn, dk, ho, hp int32
	var hq, hr, hs, ht, hu, hv, bF, hw, hx, hy, hz, hA, hB, dl, hC, dm int32
	var hD, dn, do, dp, dq, hE, dr, hF, aq, bG, s, hG, hH, ds, dt, ar int32
	var bH, as, hI, at, hJ, du, hK, dv, hL, hM, hN, hO, hP, bI, hQ, hR int32
	var hS, X, bJ, bK, hT, hU, hV, hW, hX, hY, hZ, h0, dw, dx, h1, h2 int32
	var dy, h3, h4, h5, h6, h7, h8, h9, ia, bL, ib, ic, id, ie, ig, ih int32
	var ii, dz, ij, dA, aV, bM, bN, ik, dB, dC, aW, Y, il, aX, im, au int32
	var in, dD, io, ip, iq, ir, is, bO, it, iu, iv, Z, bP, bQ, iw, ix int32
	var iy, iz, iA, iB, iC, iD, dE, dF, iE, iF, dG, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, bR, iO, iP, iQ, iR, iS, dH, iT, iU, dI, dJ, dK, iV int32
	var aY, dL, dM, dN, dO, aZ, a0, a1, iW, av, iX, dP, iY, dQ, iZ, i0 int32
	var i1, i2, i3, bS, i4, i5, i6, aa, bT, bU, i7, i8, i9, ja, jb, jc int32
	var jd, je, dR, dS, jf, jg, dT, jh, ji, jj, jk, jl, jm, jn, jo, bV int32
	var jp, jq, jr, js, jt, ju, dU, jv, dV, jw, dW, dX, dY, a2, jx, aw int32
	var jy, dZ, jz, bW, jA, jB, jC, jD, jE, bX, jF, jG, jH, ab, bY, bZ int32
	var jI, jJ, jK, jL, jM, jN, jO, jP, d0, d1, jQ, jR, d2, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, b0, j0, j1, j2, j3, j4, j5, d3, j6, d4, j7 int32
	var d5, d6, d7, d8, j8, j9, d9, ea, eb, ec, a3, ed, b1, ka, b2, b3 int32
	var b4, kb, b5, kc, kd, ke, kf, kg, ac, kh, ki, kj, kk, kl, km, L int32
	var o, b6, a4, ee, ef, kn, ko, kp, kq, kr, ks, kt, b7, ku, kv, eg int32
	var ax, j, kw, eh, kx, ei, ky, kz, b8, kA, ej, ek, kB, b9, kC, kD int32
	var el, em, ca, cb, kE, en, kF, kG, kH, kI, kJ, kK, kL, kM, eo, ep int32
	var eq, kN, kO, kP, kQ, kR, kS, ad, kT, kU, kV, kW, kX, u, v, w int32
	var x, y, z, A, B, C, kY, kZ, k0, k1, k2, k3, p, k4, k5, k6 int32
	var k7, cc, er, cd, k8, k9, la, es, ce, ay, et, eu, lb, ev, az, lc int64
	var ld, ew, ex, cf, aA, ey, le, ae, ez, aB, cg, eA, lf, af, eB, ch int64
	var eC, eD, lg, ag, eE, eF, eG, lh, aC, eH, eI, li, aD, eJ, lj, eK int64
	var lk, ll, lm, eL, D int64
	q = 0
	eM = m.G1
	if eM == 2 {
		goto B
	}
	E = l0
	ci = q
	a5 = q
	aE = q
	a6 = q
	a7 = q
	cj = q
	a8 = q
	a9 = q
	cc = 0
C:
	e0 = m.G1
	if e0 == 2 {
		goto D
	}
	r = q
E:
	e7 = m.G1
	if e7 == 0 {
		goto F
	}
	aF = ci
	d = cj
G:
	fa = m.G1
	if fa == 0 {
		goto H
	}
	aG = E
	ba = aF
	bb = a5
	cd = cc
I:
	fd = m.G1
	cn = 0
	if base.B2i32(fd == cn)|base.B2i32(r == cn) != 0 {
		goto J
	}
K:
	fZ = m.G1
	if fZ == 0 {
		goto c
	}
	b = aG
	cB = ba
	cC = bb
	ce = cd
L:
	f0 = m.G1
	if f0 == 0 {
		goto M
	}
	e = cB
	bj = cC
	i = a6
	G = a9
N:
	f1 = m.G1
	if f1 == 0 {
		goto O
	}
	al = e
	am = bj
	aQ = aE
	aR = i
	g = a7
	f = a8
	n = G
	az = ce
P:
	gn = m.G1
	if al != 0 {
		goto Q
	}
	cZ = 1
R:
	if cZ != 0 {
		goto S
	}
T:
	gX = m.G1
	if gX == 0 {
		goto U
	}
	c7 = al
	c8 = aR
	ex = az
V:
	c9 = c7
	bA = c8
	cf = ex
W:
	g0 = m.G1
	if g0 != 0 {
		goto X
	}
	aU = base.B2i32(g == 0)
Y:
	g1 = m.G1
	if g1 == 0 {
		goto Z
	}
	db = aU
	dc = am
	V = aQ
aa:
	J = db
	dd = dc
	de = bA
	aA = cf
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g2 = m.G1
	if g2 == 0 {
		goto ac
	}
	an = dd
	K = de
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
	ao = J
	ap = an
	ae = aA
af:
	g4 = m.G1
	if ao != 0 {
		goto ag
	}
	dg = 1
ah:
	if dg != 0 {
		goto ai
	}
aj:
	hB = m.G1
	if hB == 0 {
		goto ak
	}
	dn = ao
	do = K
al:
	dp = dn
	dq = do
am:
	hE = m.G1
	if hE == 0 {
		goto an
	}
	aq = dp
	bG = ap
	s = dq
	aB = ae
f:
	hG = m.G1
	if hG == 0 {
		goto ao
	}
	dt = bG
ap:
	ar = aq
	bH = dt
	as = s
	cg = aB
g:
	hI = m.G1
	if hI == 0 {
		goto aq
	}
	at = bH
	af = cg
ar:
	hJ = m.G1
	if at != 0 {
		goto as
	}
	du = 1
at:
	if du != 0 {
		goto au
	}
av:
	ih = m.G1
	if ih == 0 {
		goto aw
	}
	dA = at
ax:
	aV = ar
	bM = dA
	bN = as
	ch = af
h:
	ik = m.G1
	if ik != 0 {
		goto ay
	}
	dB = aV
az:
	dC = aV
	aW = dB
	Y = bN
	eC = ch
aA:
	il = m.G1
	if il == 0 {
		goto aB
	}
	aX = dC
	ag = eC
aC:
	im = m.G1
	if im == 0 {
		goto aD
	}
	au = aX
aE:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(r == 4) != 0 {
		goto aF
	}
aG:
	iS = m.G1
	if iS == 0 {
		dK = au
		goto aH
	}
	dH = au
aI:
	iT = m.G1
	if iT == 0 {
		goto aJ
	}
	dJ = dH
aK:
	dK = dJ
aH:
	iV = m.G1
	if iV == 0 {
		goto aL
	}
	dM = dK
	dN = aW
aM:
	dO = dM
	aZ = dN
	a0 = V
	a1 = Y
	eF = ag
aN:
	iW = m.G1
	if iW == 0 {
		goto aO
	}
	av = dO
	aC = eF
aP:
	iX = m.G1
	if av != 0 {
		goto aQ
	}
	dP = 1
aR:
	if dP != 0 {
		goto aS
	}
aT:
	ju = m.G1
	if ju == 0 {
		goto aU
	}
	dW = av
	dX = aZ
aV:
	dY = dW
	a2 = dX
aW:
	jx = m.G1
	if jx == 0 {
		goto aX
	}
	aw = dY
	aD = aC
aY:
	jy = m.G1
	if aw != 0 {
		goto aZ
	}
	dZ = 1
a0:
	if dZ != 0 {
		goto a1
	}
a2:
	j5 = m.G1
	if j5 == 0 {
		goto a3
	}
	d5 = aw
	d6 = a2
a4:
	d7 = d5
	d8 = d6
a5:
	j8 = m.G1
	if j8 == 0 {
		goto a6
	}
	d9 = d7
	ea = d8
	eb = a0
	ec = a1
	a3 = g
	ed = f
	b1 = n
	eK = aD
a7:
	ka = m.G1
	if ka == 0 {
		goto a8
	}
	b2 = b
	b3 = d9
	b4 = ea
a9:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(r == 7) != 0 {
		goto ba
	}
c:
	kX = m.G1
	if kX == 0 {
		goto bb
	}
bc:
	m.StepsLeft = c
	return
B:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 44
	eQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	eS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	k7 = *(*int64)(unsafe.Add(a, uint32(k)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(k)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(k)+36))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	E = eR
	ci = eS
	a5 = eT
	aE = eZ
	a6 = eU
	a7 = eV
	cj = eW
	a8 = eX
	a9 = eY
	cc = k7
	goto C
a:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = C
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = x
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 44
	m.StepsLeft = c
	return
D:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	r = e6
	goto E
F:
	e8 = m.G0
	ck = e8 - 32
	m.G0 = ck
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	aF = base.B2i32(e9 != 11)
	d = ck
	goto G
H:
	if aF != 0 {
		b = E
		cB = aF
		cC = a5
		ce = cc
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(E)+28))
	cl = fb * 24
	fc = *(*int32)(unsafe.Add(a, uint32(E)+36))
	cm = cl + fc - 8
	er = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(d))) = er
	aG = E + 48
	ba = cm
	bb = cl
	cd = er
	goto I
J:
	bc = 0
	fe = m.G1
	if fe == 2 {
		goto bd
	}
	F = 30
	l = aG
	bd = 16911215
	aH = d
	co = bc
	cp = bc
be:
	fp = m.G1
	if fp == 2 {
		goto bf
	}
	be = bc
bg:
	fw = m.G1
	if fw == 0 {
		goto bh
	}
	ah = co
	h = cp
bi:
	fy = m.G1
	if ah != 0 {
		goto bj
	}
	cr = 1
bk:
	if cr != 0 {
		goto bl
	}
	cu = ah
bm:
	fD = m.G1
	if fD == 0 {
		goto bn
	}
	bg = cu
bo:
	fE = m.G1
	if fE == 0 {
		goto bp
	}
	bh = F
	bi = bg
bq:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(be == 1) != 0 {
		goto br
	}
bs:
	fI = m.G1
	if fI == 0 {
		goto bt
	}
i:
	fL = m.G1
	if fL == 0 {
		goto bu
	}
j:
	fO = m.G1
	if fO == 0 {
		goto bv
	}
k:
	fY = m.G1
	if fY == 1 {
		u = aG
		v = ba
		w = bb
		x = aE
		y = a6
		z = a7
		A = a8
		B = a9
		D = cd
		C = 0
		goto a
	}
	goto K
bd:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 24
	fi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(N)))
	fk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	F = fj
	l = fo
	bd = fk
	aH = fl
	co = fm
	cp = fn
	goto be
l:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cA
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = h
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	goto k
bf:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	be = fv
	goto bg
bh:
	fx = m.G0
	cq = fx - 32
	m.G0 = cq
	k8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	k9 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	ah = base.B2i32(uint64(k9+base.I64_extend_i32_s(F)) < uint64(k8))
	h = cq
	goto bi
bj:
	cr = fy
	goto bk
bl:
	fz = m.G1
	cs = 0
	if base.B2i32(fz == cs)|base.B2i32(be == cs) != 0 {
		goto bw
	}
	bf = ah
bx:
	fC = m.G1
	if bf != 0 {
		goto by
	}
	ct = 1
bz:
	if ct == 0 {
		goto j
	}
	cu = bf
	goto bm
bw:
	m.StepsLeft = c - 1
	fA = Fn2129(m, l, F)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		cy = F
		cz = ah
		cA = 0
		goto l
	}
	bf = fA
	goto bx
by:
	ct = fC
	goto bz
bn:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aH
	bg = base.B2i32(F <= 0)
	goto bo
bp:
	if bg != 0 {
		goto i
	}
	la = *(*int64)(unsafe.Add(a, uint32(l)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cv
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cv)
	cw = fF + base.I32_wrap_i64(la)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cw
	bh = cw
	bi = h + 8
	goto bq
br:
	m.StepsLeft = c - 1
	Fn1592(m, bi, bd, aH)
	a = m.M
	c = m.StepsLeft
	cx = 1
	fH = m.G1
	if fH == cx {
		cy = bh
		cz = bi
		cA = cx
		goto l
	}
	goto bs
bt:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(fJ+bh))) = uint8(fK)
	goto i
bu:
	fM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	es = *(*int64)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = c - 1
	fN = Fn9743(m, fM+base.I32_wrap_i64(es))
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = es + base.I64_extend_i32_s(fN)
	goto j
bv:
	m.G0 = h + 32
	goto k
M:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e = cD
	bj = base.B2i32(uint32(cD) < uint32(cE))
	i = b + 176
	G = cE
	goto N
O:
	if bj == 0 {
		goto bA
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	cG = aI + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	ai = int32(uint32(t) >> 4)
	if 192 <= uint32(t) {
		goto bB
	}
	aJ = 1
	aK = ai
bC:
	ay = base.I64_extend_i32_u(aJ) + (base.I64_extend_i32_u(e) + base.I64_extend_i32_u(aK)&255)
	f5 = base.B2i32(uint64(ay) <= uint64(base.I64_extend_i32_u(G)))
	if uint64(ay) <= uint64(base.I64_extend_i32_u(G)) {
		cU = f5
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cI = base.B2i32(uint64(ay) <= uint64(base.I64_extend_i32_u(G-cH)))
	if uint64(ay) <= uint64(base.I64_extend_i32_u(G-cH)) {
		cU = cI
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bl = t
	bm = aJ
	bn = cI
	bo = aI
n:
	aL = bl
	aM = bm
	aN = bn
	aO = 0
	aP = e + bo
d:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+64))
	al = base.B2i32(uint64(ev+2) < uint64(lb))
	am = aL
	aQ = aM
	aR = aN
	g = aO
	f = b + 48
	n = aP
	az = ev
	goto P
o:
	T = R + cG
	if S == 0 {
		goto bD
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[17]))))
	if gl&2 == 0 {
		aL = t
		aM = R
		aN = bv
		aO = S
		aP = T
		goto d
	}
	bw = 0
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bw+T))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+uint32(_consts[17]))))
	cY = base.B2i32(cX&6 == 0)
	if cX&6 == 0 {
		aL = t
		aM = R
		aN = cY
		aO = S
		aP = T
		goto d
	}
	bx = bw + 1
	if bx != S {
		bw = bx
		goto bE
	}
	d9 = bx
	ea = t
	eb = R
	ec = cY
	a3 = S
	ed = cW
	b1 = T
	eK = eu
	goto a7
m:
	cV = aK & 255
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cV
	R = aJ
	bv = cU
	S = cV
	cW = aK
	eu = ay
	goto o
bF:
	P = d + 28
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch ai - 13 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	cN = e + 8
	if uint32(aj) <= uint32(cN) {
		goto bI
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	H = cP + e
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	if ga != 0 {
		goto bJ
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	if gb != 0 {
		goto bK
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	if gc != 0 {
		goto bL
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(H+4))))
	if gd != 0 {
		bt = 0
		bu = 0
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(H+6))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(H+5))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(H+7))))
	bq = ge<<16 | gf<<24 | gg<<8
	br = cN + cP
	ak = 9
q:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = bq | gh
	et = base.I64_extend_i32_u(ak) + (base.I64_extend_i32_u(bs) + base.I64_extend_i32_u(e))
	if uint64(et) <= uint64(base.I64_extend_i32_u(aj)) {
		bt = ak
		bu = bs
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if uint64(base.I64_extend_i32_u(aj-gi)) < uint64(et) {
		goto e
	}
	bt = ak
	bu = bs
p:
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	Q = bt
b:
	gj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	R = Q
	bv = i
	S = gj
	cW = ai
	eu = ce
	goto o
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cF+e))))
	bl = f2
	bm = aE
	bn = i
	bo = cF
	goto n
bB:
	f3 = base.B2i32(ai != 12)
	if ai != 12 {
		goto bF
	}
	bk = e + 1
	if !(uint32(G) <= uint32(bk)) {
		f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+aI))))
		aJ = 2
		aK = f4
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bl = t
	bm = f3
	bn = bk
	bo = aI
	goto n
e:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	Q = cT
	goto b
bH:
	cL = e + 4
	if uint32(aj) <= uint32(cL) {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	bp = cM + e
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+2))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+3))))
	bq = f7<<16 | f8<<24 | f9<<8
	br = cL + cM
	ak = 5
	goto q
bG:
	cJ = e + 2
	if uint32(aj) <= uint32(cJ) {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+cK+1))))
	bq = f6 << 8
	br = cK + cJ
	ak = 3
	goto q
bI:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	Q = cO
	goto b
bJ:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	Q = cQ
	goto b
bK:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	Q = cR
	goto b
bL:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	Q = cS
	goto b
bD:
	aL = t
	aM = R
	aN = bv
	aO = 0
	aP = T
	goto d
Q:
	cZ = gn
	goto R
S:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(r == 1) != 0 {
		goto bM
	}
bN:
	gW = m.G1
	if gW == 0 {
		c9 = al
		bA = aR
		cf = az
		goto W
	}
	goto T
bM:
	c0 = 2
	c1 = 0
	gq = m.G1
	if gq == c0 {
		goto bO
	}
	I = f
	by = 16979976
	U = c0
	bz = c1
bP:
	gz = m.G1
	gA = m.G1
	if gA == 2 {
		goto bQ
	}
	c2 = c1
bR:
	if base.B2i32(gz == 0)|base.B2i32(c2 == 0) != 0 {
		goto bS
	}
	c3 = bz
bT:
	gJ = m.G1
	if c3|gJ == 0 {
		goto bU
	}
r:
	c4 = 1
	gV = m.G1
	if gV == c4 {
		u = b
		v = al
		w = am
		x = aQ
		y = aR
		z = g
		A = f
		B = n
		D = az
		C = c4
		goto a
	}
	goto bN
bO:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 16
	gu = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(aS)))
	gw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	I = gv
	by = gw
	U = gx
	bz = gy
	goto bP
bV:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = I
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bz
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	goto r
bQ:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	c2 = gG
	goto bR
bS:
	m.StepsLeft = c - 1
	gH = Fn2129(m, I, U)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto bV
	}
	c3 = gH
	goto bT
bU:
	if U != 0 {
		goto bW
	}
bX:
	lc = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = lc + base.I64_extend_i32_u(U)
	goto r
bW:
	gK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, gK+gL, by, U)
	goto bX
U:
	c5 = base.I32_wrap_i64(az)
	gY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c6 = c5 + gY
	gZ = 8750
	*(*uint16)(unsafe.Add(a, uint32(c6))) = uint16(gZ)
	ld = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ew = ld + 2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	c7 = c6
	c8 = c5
	ex = ew
	goto V
X:
	aU = c9
	goto Y
Z:
	if aU != 0 {
		dO = aU
		aZ = am
		a0 = aQ
		a1 = bA
		eF = cf
		goto aN
	}
	da = am & 15
	db = 0
	dc = da
	V = base.B2i32(da == 10)
	goto aa
ac:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(J+n))))
	an = base.B2i32(df != 92)
	K = df
	goto ad
ae:
	if an != 0 {
		aq = J
		bG = an
		s = K
		aB = aA
		goto f
	}
	if V != 0 {
		aq = J
		bG = an
		s = K
		aB = aA
		goto f
	}
	bB = J + 1
	if uint32(g) <= uint32(bB) {
		ar = J
		bH = bB
		as = K
		cg = aA
		goto g
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+64))
	le = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ao = base.B2i32(uint64(ey) < uint64(le))
	ap = bB
	ae = ey
	goto af
ag:
	dg = g4
	goto ah
ai:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(r == 2) != 0 {
		goto bY
	}
bZ:
	hA = m.G1
	if hA == 0 {
		dp = ao
		dq = K
		goto am
	}
	goto aj
bY:
	dh = 0
	g6 = m.G1
	if g6 == 2 {
		goto b0
	}
	W = f
	bD = 92
	bE = dh
b1:
	he = m.G1
	hf = m.G1
	if hf == 2 {
		goto b2
	}
	di = dh
b3:
	if base.B2i32(he == 0)|base.B2i32(di == 0) != 0 {
		goto b4
	}
	dk = bE
b5:
	ho = m.G1
	if dk|ho == 0 {
		goto b6
	}
s:
	hz = m.G1
	if hz == 1 {
		u = b
		v = ao
		w = ap
		x = V
		y = K
		z = g
		A = f
		B = n
		D = ae
		C = 2
		goto a
	}
	goto bZ
b0:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 12
	ha = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(bC)))
	hc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	W = hb
	bD = hc
	bE = hd
	goto b1
b7:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = W
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bE
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	goto s
b2:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	di = hl
	goto b3
b4:
	dj = 1
	m.StepsLeft = c - 1
	hm = Fn2129(m, W, dj)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == dj {
		goto b7
	}
	dk = hm
	goto b5
b6:
	ez = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = ez + 1
	hp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*uint8)(unsafe.Add(a, uint32(hp+base.I32_wrap_i64(ez)))) = uint8(bD)
	goto s
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae + 1
	dl = base.I32_wrap_i64(ae)
	hC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dm = dl + hC
	hD = 92
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(hD)
	dn = dm
	do = dl
	goto al
an:
	dr = ap + n
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	dC = dr
	aW = ap
	Y = hF
	eC = ae
	goto aA
ao:
	hH = base.B2i32(s == 92)
	if s == 92 {
		ar = aq
		bH = hH
		as = s
		cg = aB
		goto g
	}
	ds = base.B2i32(s != 34)
	if s != 34 {
		aV = aq
		bM = ds
		bN = s
		ch = aB
		goto h
	}
	dt = ds
	goto ap
aq:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	at = base.B2i32(uint64(eA) < uint64(lf))
	af = eA
	goto ar
as:
	du = hJ
	goto at
au:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(r == 3) != 0 {
		goto b8
	}
b9:
	ig = m.G1
	if ig == 0 {
		aV = ar
		bM = at
		bN = as
		ch = af
		goto h
	}
	goto av
b8:
	dv = 0
	hL = m.G1
	if hL == 2 {
		goto ca
	}
	X = f
	bJ = 92
	bK = dv
cb:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto cc
	}
	dw = dv
cd:
	if base.B2i32(hT == 0)|base.B2i32(dw == 0) != 0 {
		goto ce
	}
	dy = bK
cf:
	h3 = m.G1
	if dy|h3 == 0 {
		goto cg
	}
t:
	ie = m.G1
	if ie == 1 {
		u = b
		v = ar
		w = at
		x = V
		y = as
		z = g
		A = f
		B = n
		D = af
		C = 3
		goto a
	}
	goto b9
ca:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	hR = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	X = hQ
	bJ = hR
	bK = hS
	goto cb
ch:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = X
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bK
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto t
cc:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dw = h0
	goto cd
ce:
	dx = 1
	m.StepsLeft = c - 1
	h1 = Fn2129(m, X, dx)
	a = m.M
	c = m.StepsLeft
	h2 = m.G1
	if h2 == dx {
		goto ch
	}
	dy = h1
	goto cf
cg:
	eB = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = eB + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*uint8)(unsafe.Add(a, uint32(h4+base.I32_wrap_i64(eB)))) = uint8(bJ)
	goto t
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af + 1
	ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dz = ii + base.I32_wrap_i64(af)
	ij = 92
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(ij)
	dA = dz
	goto ax
ay:
	dB = bM
	goto az
aB:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aX = base.B2i32(uint64(eD) < uint64(lg))
	ag = eD
	goto aC
aD:
	if aX != 0 {
		dH = aX
		goto aI
	}
	au = base.I32_extend8_s(Y)
	goto aE
aF:
	dD = 0
	io = m.G1
	if io == 2 {
		goto ci
	}
	Z = f
	bP = au
	bQ = dD
cj:
	iw = m.G1
	ix = m.G1
	if ix == 2 {
		goto ck
	}
	dE = dD
cl:
	if base.B2i32(iw == 0)|base.B2i32(dE == 0) != 0 {
		goto cm
	}
	dG = bQ
cn:
	iG = m.G1
	if dG|iG == 0 {
		goto co
	}
u:
	iR = m.G1
	if iR == 1 {
		u = b
		v = au
		w = aW
		x = V
		y = Y
		z = g
		A = f
		B = n
		D = ag
		C = 4
		goto a
	}
	goto aG
ci:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 12
	is = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(bO)))
	iu = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	Z = it
	bP = iu
	bQ = iv
	goto cj
cp:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = Z
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bQ
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 12
	goto u
ck:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	dE = iD
	goto cl
cm:
	dF = 1
	m.StepsLeft = c - 1
	iE = Fn2129(m, Z, dF)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == dF {
		goto cp
	}
	dG = iE
	goto cn
co:
	eE = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = eE + 1
	iH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*uint8)(unsafe.Add(a, uint32(iH+base.I32_wrap_i64(eE)))) = uint8(bP)
	goto u
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag + 1
	iU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dI = iU + base.I32_wrap_i64(ag)
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(Y)
	dJ = dI
	goto aK
aL:
	aY = aW + 1
	dL = base.B2i32(uint32(aY) < uint32(g))
	if uint32(aY) < uint32(g) {
		J = aY
		dd = dL
		de = Y
		aA = ag
		goto ab
	}
	dM = aY
	dN = dL
	goto aM
aO:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	lh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	av = base.B2i32(uint64(eG) < uint64(lh))
	aC = eG
	goto aP
aQ:
	dP = iX
	goto aR
aS:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(r == 5) != 0 {
		goto cq
	}
cr:
	jt = m.G1
	if jt == 0 {
		dY = av
		a2 = aZ
		goto aW
	}
	goto aT
cq:
	dQ = 0
	iZ = m.G1
	if iZ == 2 {
		goto cs
	}
	aa = f
	bT = 34
	bU = dQ
ct:
	i7 = m.G1
	i8 = m.G1
	if i8 == 2 {
		goto cu
	}
	dR = dQ
cv:
	if base.B2i32(i7 == 0)|base.B2i32(dR == 0) != 0 {
		goto cw
	}
	dT = bU
cx:
	jh = m.G1
	if dT|jh == 0 {
		goto cy
	}
v:
	js = m.G1
	if js == 1 {
		u = b
		v = av
		w = aZ
		x = a0
		y = a1
		z = g
		A = f
		B = n
		D = aC
		C = 5
		goto a
	}
	goto cr
cs:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 12
	i3 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	i5 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	aa = i4
	bT = i5
	bU = i6
	goto ct
cz:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 12
	goto v
cu:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dR = je
	goto cv
cw:
	dS = 1
	m.StepsLeft = c - 1
	jf = Fn2129(m, aa, dS)
	a = m.M
	c = m.StepsLeft
	jg = m.G1
	if jg == dS {
		goto cz
	}
	dT = jf
	goto cx
cy:
	eH = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = eH + 1
	ji = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*uint8)(unsafe.Add(a, uint32(ji+base.I32_wrap_i64(eH)))) = uint8(bT)
	goto v
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC + 1
	dU = base.I32_wrap_i64(aC)
	jv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dV = dU + jv
	jw = 34
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(jw)
	dW = dV
	dX = dU
	goto aV
aX:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	li = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aw = base.B2i32(uint64(eI) < uint64(li))
	aD = eI
	goto aY
aZ:
	dZ = jy
	goto a0
a1:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(r == 6) != 0 {
		goto cA
	}
cB:
	j4 = m.G1
	if j4 == 0 {
		d7 = aw
		d8 = a2
		goto a5
	}
	goto a2
cA:
	bW = 0
	jA = m.G1
	if jA == 2 {
		goto cC
	}
	ab = f
	bY = bW
	bZ = bW
cD:
	jI = m.G1
	jJ = m.G1
	if jJ == 2 {
		goto cE
	}
	d0 = bW
cF:
	if base.B2i32(jI == 0)|base.B2i32(d0 == 0) != 0 {
		goto cG
	}
	d2 = bZ
cH:
	jS = m.G1
	if d2|jS == 0 {
		goto cI
	}
w:
	j3 = m.G1
	if j3 == 1 {
		u = b
		v = aw
		w = a2
		x = a0
		y = a1
		z = g
		A = f
		B = n
		D = aD
		C = 6
		goto a
	}
	goto cB
cC:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 12
	jE = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(bX)))
	jG = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ab = jF
	bY = jG
	bZ = jH
	goto cD
cJ:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = 0
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ab
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 12
	goto w
cE:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	d0 = jP
	goto cF
cG:
	d1 = 1
	m.StepsLeft = c - 1
	jQ = Fn2129(m, ab, d1)
	a = m.M
	c = m.StepsLeft
	jR = m.G1
	if jR == d1 {
		goto cJ
	}
	d2 = jQ
	goto cH
cI:
	eJ = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = eJ + 1
	jT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*uint8)(unsafe.Add(a, uint32(jT+base.I32_wrap_i64(eJ)))) = uint8(bY)
	goto w
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD + 1
	d3 = base.I32_wrap_i64(aD)
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d4 = d3 + j6
	j7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(j7)
	d5 = d4
	d6 = d3
	goto a4
a6:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if j9 != 0 {
		goto c
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lj - 1
	goto c
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a3
	b2 = b + 48
	b3 = a3 + 2
	b4 = d + 16
	goto a9
ba:
	b5 = 0
	kc = m.G1
	if kc == 2 {
		goto cK
	}
	L = b3
	o = b2
	b6 = 16810844
	a4 = b4
	ee = b5
	ef = b5
cL:
	kn = m.G1
	if kn == 2 {
		goto cM
	}
	b7 = b5
cN:
	ku = m.G1
	if ku == 0 {
		goto cO
	}
	ax = ee
	j = ef
cP:
	kw = m.G1
	if ax != 0 {
		goto cQ
	}
	eh = 1
cR:
	if eh != 0 {
		goto cS
	}
	ek = ax
cT:
	kB = m.G1
	if kB == 0 {
		goto cU
	}
	b9 = ek
cV:
	kC = m.G1
	if kC == 0 {
		goto cW
	}
	ca = L
	cb = b9
cX:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(b7 == 1) != 0 {
		goto cY
	}
cZ:
	kG = m.G1
	if kG == 0 {
		goto c0
	}
x:
	kJ = m.G1
	if kJ == 0 {
		goto c1
	}
y:
	kM = m.G1
	if kM == 0 {
		goto c2
	}
z:
	kW = m.G1
	if kW == 1 {
		u = b2
		v = b3
		w = b4
		x = eb
		y = ec
		z = a3
		A = ed
		B = b1
		D = eK
		C = 7
		goto a
	}
	goto c
cK:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 24
	kg = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(ac)))
	ki = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	kl = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	km = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	L = kh
	o = km
	b6 = ki
	a4 = kj
	ee = kk
	ef = kl
	goto cL
A:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = eq
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = eo
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = j
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 24
	goto z
cM:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	b7 = kt
	goto cN
cO:
	kv = m.G0
	eg = kv - 32
	m.G0 = eg
	lk = *(*int64)(unsafe.Add(a, uint32(o)+8))
	ll = *(*int64)(unsafe.Add(a, uint32(o)+16))
	ax = base.B2i32(uint64(ll+base.I64_extend_i32_s(L)) < uint64(lk))
	j = eg
	goto cP
cQ:
	eh = kw
	goto cR
cS:
	kx = m.G1
	ei = 0
	if base.B2i32(kx == ei)|base.B2i32(b7 == ei) != 0 {
		goto c3
	}
	b8 = ax
c4:
	kA = m.G1
	if b8 != 0 {
		goto c5
	}
	ej = 1
c6:
	if ej == 0 {
		goto y
	}
	ek = b8
	goto cT
c3:
	m.StepsLeft = c - 1
	ky = Fn2129(m, o, L)
	a = m.M
	c = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		eo = L
		ep = ax
		eq = 0
		goto A
	}
	b8 = ky
	goto c4
c5:
	ej = kA
	goto c6
cU:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a4
	b9 = base.B2i32(L <= 0)
	goto cV
cW:
	if b9 != 0 {
		goto x
	}
	lm = *(*int64)(unsafe.Add(a, uint32(o)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	el = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = el
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(el)
	em = kD + base.I32_wrap_i64(lm)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = em
	ca = em
	cb = j + 8
	goto cX
cY:
	m.StepsLeft = c - 1
	Fn1592(m, cb, b6, a4)
	a = m.M
	c = m.StepsLeft
	en = 1
	kF = m.G1
	if kF == en {
		eo = ca
		ep = cb
		eq = en
		goto A
	}
	goto cZ
c0:
	kH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	kI = 0
	*(*uint8)(unsafe.Add(a, uint32(kH+ca))) = uint8(kI)
	goto x
c1:
	kK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eL = *(*int64)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = c - 1
	kL = Fn9743(m, kK+base.I32_wrap_i64(eL))
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = eL + base.I64_extend_i32_s(kL)
	goto y
c2:
	m.G0 = j + 32
	goto z
bb:
	m.G0 = d + 32
	goto bc
}
func Fn2129(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ap, b4, b5, b6, b7, b8, v, b9, ca, cb, b, aq, aP, cc, cd, ce int32
	var cf, cg, ch, ci, d, cj, aQ, o, N, ck, aR, cl, cm, aS, aT, cn int32
	var w, aU, co, cp, aV, aW, aX, cq, cr, aY, cs, ct, O, cu, cv, P int32
	var aZ, cw, x, Q, cx, cy, R, cz, cA, a0, cB, ar, cC, cD, cE, cF int32
	var cG, a1, a2, a3, cH, cI, S, cJ, cK, as, at, cL, cM, cN, cO, a4 int32
	var a5, cP, cQ, a6, T, C, cR, cS, U, cT, a7, cU, D, E, cV, a8 int32
	var cW, cX, cY, V, cZ, a9, au, c0, c1, c2, c3, W, c4, ba, bb, c5 int32
	var c6, c7, bc, X, F, c8, bd, c9, be, da, db, dc, dd, de, bf, df int32
	var dg, y, av, dh, di, dj, dk, dl, dm, dn, aw, do, dp, bg, dq, G int32
	var bh, bi, dr, bj, ds, dt, du, dv, dw, ax, dx, bk, dy, l, ay, dz int32
	var dA, dB, dC, bl, dD, bm, az, dE, bn, dF, dG, bo, bp, H, dH, bq int32
	var br, bs, bt, dI, dJ, dK, dL, dM, dN, bu, dO, dP, dQ, dR, dS, dT int32
	var Y, dU, dV, Z, bv, dW, z, aa, dX, dY, ab, dZ, d0, d1, aA, d2 int32
	var d3, d4, d5, d6, bw, bx, by, d7, d8, ac, d9, ea, aB, aC, eb, ec int32
	var ad, bz, ed, aD, bA, ee, ef, bB, bC, eg, eh, ei, p, I, ej, bD int32
	var ek, el, em, ae, en, bE, aE, eo, ep, eq, er, af, es, bF, bG, et int32
	var eu, ag, ev, ew, ah, ex, ey, ez, aF, eA, eB, eC, eD, eE, bH, bI int32
	var bJ, eF, eG, ai, eH, eI, eJ, bK, eK, eL, bL, eM, bM, bN, bO, eN int32
	var bP, bQ, eO, e, f, g, eP, eQ, eR, eS, eT, eU, A, eV, eW, eX int32
	var aG, eY, eZ, e0, bR, bS, bT, aH, bU, aI, bV, q, B, J, e1, bW int64
	var e2, bX, r, s, aJ, bY, aj, aK, ak, al, bZ, b0, n, t, h, K int64
	var L, aL, b1, am, aM, aN, b2, u, an, ao, aO, b3, i, j, k int64
	_, _, _, _, _, _ = cD, cF, d3, d5, eB, eD
	ap = 0
	aG = 0
	b4 = m.G1
	if b4 == 2 {
		goto g
	}
	b = l0
	aq = l1
	aP = ap
	bR = aG
	bS = aG
	bT = aG
h:
	cc = m.G1
	if cc == 2 {
		goto i
	}
	d = ap
j:
	cj = m.G1
	if cj == 0 {
		goto k
	}
	o = aq
	N = aP
	q = bR
	B = bS
	J = bT
l:
	ck = m.G1
	if ck == 0 {
		goto m
	}
	w = N
	aU = ap
	r = B
	s = J
n:
	co = m.G1
	if co == 0 {
		goto o
	}
p:
	cp = m.G1
	aV = 0
	if base.B2i32(cp == aV)|base.B2i32(d == aV) != 0 {
		goto q
	}
	aY = o
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	O = aY
t:
	cu = m.G1
	if cu == 0 {
		goto u
	}
	x = O
	Q = w
	aj = q
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	R = Q
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ar = R
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	a2 = ar
B:
	a3 = a2
C:
	cH = m.G1
	if cH == 0 {
		goto D
	}
	S = a3
E:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
G:
	as = x
	at = S
	aK = aj
d:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	a4 = as
	a5 = at
	ak = aK
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	a6 = a4
	b0 = ak
K:
	T = a6
	C = a5
	n = b0
	t = r
	h = s
c:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	U = T
M:
	cT = m.G1
	if cT == 0 {
		goto N
	}
	D = U
	E = C
O:
	cV = m.G1
	if D != 0 {
		goto P
	}
	a8 = 1
Q:
	if a8 != 0 {
		goto R
	}
	au = D
S:
	c0 = m.G1
	if c0 != 0 {
		goto T
	}
	K = n + 9
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	W = au
W:
	c4 = m.G1
	if W != 0 {
		goto X
	}
	ba = 1
Y:
	if ba == 0 {
		ad = W
		bz = E
		aN = n
		b2 = K
		goto Z
	}
	bb = W
	L = K
aa:
	c5 = m.G1
	if c5 == 0 {
		goto ab
	}
	X = bb
	F = E
ac:
	c8 = m.G1
	if F != 0 {
		goto ad
	}
	bd = 1
ae:
	if bd != 0 {
		goto af
	}
ag:
	dS = m.G1
	if dS == 0 {
		goto ah
	}
	Y = X
ai:
	dU = m.G1
	if dU == 0 {
		goto aj
	}
	z = Y
	aa = F
	am = n
ak:
	dX = m.G1
	if dX == 0 {
		goto al
	}
	ab = aa
am:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
	aA = ab
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	bx = aA
aq:
	by = bx
ar:
	d7 = m.G1
	if d7 == 0 {
		goto as
	}
	ac = by
at:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	aB = z
	aC = ac
	aM = am
e:
	eb = m.G1
	if eb == 0 {
		goto aw
	}
	ad = aB
	bz = aC
	aN = aM
	b2 = L
Z:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	bB = ad
	bC = bz
	u = aN
	an = b2
ay:
	eg = m.G1
	if eg == 0 {
		goto az
	}
	p = bB
	I = bC
aA:
	ej = m.G1
	if I != 0 {
		goto aB
	}
	bD = 1
aC:
	if bD != 0 {
		goto aD
	}
	aE = I
aE:
	eo = m.G1
	if eo != 0 {
		goto aF
	}
	ao = u + 9
aG:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 9) != 0 {
		goto aH
	}
	af = aE
aI:
	es = m.G1
	if af != 0 {
		goto aJ
	}
	bF = 1
aK:
	if bF == 0 {
		bL = af
		goto aL
	}
	bG = af
	aO = ao
aM:
	et = m.G1
	if et == 0 {
		goto aN
	}
	ag = bG
aO:
	ev = m.G1
	if ev == 0 {
		goto aP
	}
	ah = ag
aQ:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 10) != 0 {
		goto aR
	}
	aF = ah
aS:
	eA = m.G1
	if eA == 0 {
		goto aT
	}
	bI = aF
aU:
	bJ = bI
aV:
	eF = m.G1
	if eF == 0 {
		goto aW
	}
	ai = bJ
aX:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 11) != 0 {
		goto aY
	}
aZ:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	bL = ai
aL:
	eM = m.G1
	if eM == 0 {
		goto a1
	}
	bN = p
a2:
	bO = bN
	b3 = u
a3:
	eN = m.G1
	if eN != 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	bP = 0
a5:
	bQ = bP
a6:
	eO = m.G1
	if eO == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 36
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(v)+12))
	eZ = *(*int64)(unsafe.Add(a, uint32(v)+20))
	e0 = *(*int64)(unsafe.Add(a, uint32(v)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = b9
	aq = cb
	aP = ca
	bR = eY
	bS = eZ
	bT = e0
	goto h
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = g
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(A)+28)) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 36
	m.StepsLeft = c
	return 0
i:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	d = ci
	goto j
k:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bU = aH << 1
	aI = base.I64_extend_i32_u(aq)
	if uint64(aI) < uint64(aH) {
		goto a8
	}
	bV = aI + aH + 10
a9:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	o = aQ
	N = base.B2i32(aQ == 0)
	q = bV
	B = aI
	J = bU
	goto l
a8:
	bV = bU
	goto a9
m:
	if N != 0 {
		T = o
		C = N
		n = q
		t = B
		h = J
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aR != 0 {
		T = o
		C = aR
		n = q
		t = B
		h = J
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	aS = cm & 16
	if aS != 0 {
		T = o
		C = aS
		n = q
		t = B
		h = J
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	e1 = int64(*(*int32)(unsafe.Add(a, uint32(cn)+128)))
	bW = e1 + 1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bX = B + e2
	w = aT
	aU = base.B2i32(uint64(bX) <= uint64(bW))
	r = bX
	s = bW
	goto n
o:
	if aU != 0 {
		a4 = o
		a5 = w
		ak = q
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 18
	goto p
q:
	aW = 1
	aX = 0
	m.StepsLeft = c - 1
	cq = Fn1648(m, w, 16861637, -1, aW, aX)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == aW {
		e = o
		f = w
		i = q
		j = r
		k = s
		g = aX
		goto a
	}
	aY = cq
	goto r
s:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	O = ct
	goto t
u:
	if O != 0 {
		as = O
		at = w
		aK = q
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = cv - 8
	aJ = *(*int64)(unsafe.Add(a, uint32(P)))
	aZ = base.B2i32(uint64(aJ) < 2)
	if aZ != 0 {
		cw = *(*int32)(unsafe.Add(a, _consts[18]))
		x = P
		Q = base.B2i32(cw == 0)
		aj = aJ
		goto v
	}
	bY = aJ - 1
	*(*int64)(unsafe.Add(a, uint32(P))) = bY
	as = P
	at = aZ
	aK = bY
	goto d
w:
	if Q != 0 {
		a3 = Q
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, _consts[20]))
	R = cy
	goto x
y:
	m.StepsLeft = c - 1
	cA = m.T0[R].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	c = m.StepsLeft
	a0 = 1
	cB = m.G1
	if cB == a0 {
		e = x
		f = R
		i = aj
		j = r
		k = s
		g = a0
		goto a
	}
	ar = cA
	goto z
A:
	cD = 18703064
	cE = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = cE - ar
	cF = 18703100
	cG = *(*int32)(unsafe.Add(a, _consts[22]))
	a1 = cG - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = a1
	a2 = a1
	goto B
D:
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	S = cI
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[S].(func(*base.Module, int32))(m, x)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		e = x
		f = S
		i = aj
		j = r
		k = s
		g = 2
		goto a
	}
	goto G
H:
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(cM)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	cO = cN | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(cO)
	m.StepsLeft = c
	return 18
J:
	if uint64(ak) < uint64(s) {
		goto ba
	}
	al = s
bb:
	cQ = base.B2i32(uint64(r) < uint64(al))
	if uint64(r) < uint64(al) {
		goto bc
	}
	bZ = r + 1
bd:
	a6 = cQ
	b0 = bZ
	goto K
ba:
	al = ak
	goto bb
bc:
	bZ = al
	goto bd
L:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	U = base.B2i32(cS == 0)
	goto M
N:
	if U != 0 {
		bB = U
		bC = C
		u = n
		an = t
		goto ay
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if a7 != 0 {
		bQ = 1
		goto a6
	}
	cU = *(*int32)(unsafe.Add(a, _consts[15]))
	D = cU
	E = a7
	goto O
P:
	a8 = cV
	goto Q
R:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 3) != 0 {
		goto be
	}
	V = D
bf:
	cZ = m.G1
	if V != 0 {
		goto bg
	}
	a9 = 1
bh:
	if a9 == 0 {
		bb = V
		L = t
		goto aa
	}
	au = V
	goto S
be:
	m.StepsLeft = c - 1
	cX = Fn1587(m)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		e = D
		f = E
		i = n
		j = t
		k = h
		g = 3
		goto a
	}
	V = cX
	goto bf
bg:
	a9 = cZ
	goto bh
T:
	K = t
	goto U
V:
	m.StepsLeft = c - 1
	c2 = Fn1588(m, K)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		e = au
		f = E
		i = n
		j = K
		k = h
		g = 4
		goto a
	}
	W = c2
	goto W
X:
	ba = c4
	goto Y
ab:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	c7 = c6 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(c7)
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	X = bc
	F = base.B2i32(bc == 0)
	goto ac
ad:
	bd = c8
	goto ae
af:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 5) != 0 {
		goto bi
	}
bj:
	goto ag
bi:
	be = 0
	da = m.G1
	if da == 2 {
		goto bk
	}
	y = X
	av = be
bl:
	dh = m.G1
	if dh == 2 {
		goto bm
	}
	aw = be
bn:
	do = m.G1
	dp = m.G1
	if dp != 0 {
		goto bo
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+17)))
	G = bg
	bh = base.B2i32(dq&144 == 0)
bp:
	if bh != 0 {
		goto bq
	}
	bi = 1
br:
	if bi != 0 {
		goto bs
	}
bt:
	dv = m.G1
	if dv == 0 {
		goto bu
	}
bv:
	ax = G
bw:
	dx = m.G1
	if dx == 0 {
		goto bx
	}
	l = y
	ay = ax
by:
	dz = m.G1
	if dz == 0 {
		goto bz
	}
	az = ay
bA:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(aw == 1) != 0 {
		goto bB
	}
bC:
	dG = m.G1
	if dG == 0 {
		goto bD
	}
b:
	dR = m.G1
	if dR == 1 {
		e = X
		f = F
		i = n
		j = L
		k = h
		g = 5
		goto a
	}
	goto bj
bk:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bf)))
	dg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	y = df
	av = dg
	goto bl
f:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bt
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	goto b
bm:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aw = dn
	goto bn
bo:
	G = av
	bh = av
	goto bp
bq:
	bi = do
	goto br
bs:
	dr = m.G1
	bj = 0
	if base.B2i32(dr == bj)|base.B2i32(aw == bj) != 0 {
		goto bE
	}
bF:
	dt = m.G1
	if dt == 0 {
		goto bG
	}
	goto bt
bE:
	m.StepsLeft = c - 1
	Fn1649(m, G)
	a = m.M
	c = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		br = y
		bs = G
		bt = 0
		goto f
	}
	goto bF
bG:
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	ax = du
	goto bw
bu:
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(dw)
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 7
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+83)))
	l = bk
	ay = dy
	goto by
bz:
	if ay != 0 {
		goto b
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	if dA != 0 {
		goto b
	}
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(l)+220))
	if 0 < dC {
		goto bH
	}
bI:
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+332)) = uint16(bl)
	dD = *(*int32)(unsafe.Add(a, uint32(l)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+328)) = dD + 1
	bm = *(*int32)(unsafe.Add(a, uint32(l)+288))
	if bm == bl {
		goto b
	}
	az = bm
	goto bA
bH:
	*(*int32)(unsafe.Add(a, uint32(l)+320)) = 1
	goto bI
bB:
	m.StepsLeft = c - 1
	Fn1644(m, az, 16779079, 0)
	a = m.M
	c = m.StepsLeft
	bn = 1
	dF = m.G1
	if dF == bn {
		br = l
		bs = az
		bt = bn
		goto f
	}
	goto bC
bD:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+288))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = 7
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+164))
	if bp == 0 {
		goto b
	}
	H = bp
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 7
	dH = *(*int32)(unsafe.Add(a, uint32(H)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = dH + 1
	bq = *(*int32)(unsafe.Add(a, uint32(H)+164))
	if bq != 0 {
		H = bq
		goto bJ
	}
	goto b
ah:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	Y = dT
	goto ai
aj:
	if Y != 0 {
		aB = Y
		aC = F
		aM = n
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = dV - 8
	aL = *(*int64)(unsafe.Add(a, uint32(Z)))
	bv = base.B2i32(uint64(aL) < 2)
	if bv != 0 {
		dW = *(*int32)(unsafe.Add(a, _consts[18]))
		z = Z
		aa = base.B2i32(dW == 0)
		am = aL
		goto ak
	}
	b1 = aL - 1
	*(*int64)(unsafe.Add(a, uint32(Z))) = b1
	aB = Z
	aC = bv
	aM = b1
	goto e
al:
	if aa != 0 {
		by = aa
		goto ar
	}
	dY = *(*int32)(unsafe.Add(a, _consts[20]))
	ab = dY
	goto am
an:
	m.StepsLeft = c - 1
	d0 = m.T0[ab].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		e = z
		f = ab
		i = am
		j = L
		k = h
		g = 6
		goto a
	}
	aA = d0
	goto ao
ap:
	d3 = 18703064
	d4 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = d4 - aA
	d5 = 18703100
	d6 = *(*int32)(unsafe.Add(a, _consts[22]))
	bw = d6 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = bw
	bx = bw
	goto aq
as:
	d8 = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = d8
	goto at
au:
	m.StepsLeft = c - 1
	m.T0[ac].(func(*base.Module, int32))(m, z)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		e = z
		f = ac
		i = am
		j = L
		k = h
		g = 7
		goto a
	}
	goto av
aw:
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ec)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	m.StepsLeft = c
	return 7
ax:
	*(*int64)(unsafe.Add(a, uint32(ad))) = 1
	aD = ad + 8
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bA != 0 {
		goto bK
	}
bL:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	bO = aD
	b3 = aN
	goto a3
bK:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, aD, ee, bA)
	goto bL
az:
	eh = *(*int32)(unsafe.Add(a, _consts[15]))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = ei - 8
	I = eh
	goto aA
aB:
	bD = ej
	goto aC
aD:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 8) != 0 {
		goto bM
	}
	ae = I
bN:
	en = m.G1
	if ae != 0 {
		goto bO
	}
	bE = 1
bP:
	if bE == 0 {
		bG = ae
		aO = an
		goto aM
	}
	aE = ae
	goto aE
bM:
	m.StepsLeft = c - 1
	el = Fn1587(m)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == 1 {
		e = p
		f = I
		i = u
		j = an
		k = h
		g = 8
		goto a
	}
	ae = el
	goto bN
bO:
	bE = en
	goto bP
aF:
	ao = an
	goto aG
aH:
	m.StepsLeft = c - 1
	eq = Fn1591(m, p, ao)
	a = m.M
	c = m.StepsLeft
	er = m.G1
	if er == 1 {
		e = p
		f = aE
		i = u
		j = ao
		k = h
		g = 9
		goto a
	}
	af = eq
	goto aI
aJ:
	bF = es
	goto aK
aN:
	eu = *(*int32)(unsafe.Add(a, _consts[18]))
	ag = base.B2i32(eu == 0)
	goto aO
aP:
	if ag != 0 {
		bJ = ag
		goto aV
	}
	ew = *(*int32)(unsafe.Add(a, _consts[20]))
	ah = ew
	goto aQ
aR:
	m.StepsLeft = c - 1
	ey = m.T0[ah].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		e = p
		f = ah
		i = u
		j = aO
		k = h
		g = 10
		goto a
	}
	aF = ey
	goto aS
aT:
	eB = 18703064
	eC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eC - aF
	eD = 18703100
	eE = *(*int32)(unsafe.Add(a, _consts[22]))
	bH = eE - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = bH
	bI = bH
	goto aU
aW:
	eG = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = eG
	goto aX
aY:
	m.StepsLeft = c - 1
	m.T0[ai].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		e = p
		f = ai
		i = u
		j = aO
		k = h
		g = 11
		goto a
	}
	goto aZ
a0:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	eL = eK | bK
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(eL)
	m.StepsLeft = c
	return 7
a1:
	bM = bL + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = bM
	goto a2
a4:
	bP = bO
	goto a5
a7:
	m.StepsLeft = c
	return bQ
}
func Fn2192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bS, bT, bU, bV, bW, L, bX, bY, bZ, b0, b1, d, c, e, aY int32
	var av, b2, b3, b4, b5, b6, b7, b8, aZ, b9, a0, aw, p, ca, cb, cc int32
	var a1, ax, a2, f, cd, ce, ay, cf, cg, ch, a3, a4, ci, a5, a6, cj int32
	var ck, cl, cm, cn, x, co, cp, cq, cr, cs, ct, cu, az, a7, N, a8 int32
	var C, D, O, cv, cw, cx, cy, cz, cA, cB, aA, cC, cD, ac, aB, cE int32
	var aC, P, cF, a9, ad, ae, af, cG, ba, bb, r, k, bc, bd, cH, be int32
	var Q, s, cI, bf, cJ, bg, cK, cL, ag, cM, bh, bi, cN, bj, bk, aD int32
	var cO, E, R, S, T, cP, bl, cQ, bm, aE, aF, aG, ah, aH, cR, cS int32
	var bn, cT, cU, ai, aI, aJ, cV, cW, bo, cX, t, cY, cZ, c0, aK, c1 int32
	var aj, c2, bp, bq, c3, br, bs, c4, bt, bu, bv, bw, bx, by, c5, c6 int32
	var c7, c8, c9, da, y, db, dc, dd, bz, de, aL, df, ak, dg, dh, al int32
	var u, bA, am, an, di, U, bB, ao, aM, bC, dj, dk, ap, aN, bD, dl int32
	var dm, V, W, aq, aO, ar, dn, do, dp, X, l, z, aP, A, dq, dr int32
	var aQ, n, bE, ds, bF, bG, aR, dt, aS, bH, bI, as, aT, bJ, du, dv int32
	var at, aU, bK, dw, dx, bL, dy, dz, aV, dA, dB, dC, q, B, v, F int32
	var w, dD, dE, bM, bN, bO, bP, bQ, G, Y, Z, aa, dF, dG, H, I int32
	var J, K, dH, bR, g, h, i, j, dI, aW, au, aX, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, ab, dR, dS, dT int32
	o = 0
	bS = m.G1
	if bS == 2 {
		goto s
	}
	d = l0
	c = l1
	e = o
	aY = o
	av = o
t:
	b2 = m.G1
	if b2 == 2 {
		goto u
	}
	aZ = o
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	aw = o
	p = aY
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	ax = aw
	a2 = o
	f = av
z:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto A
	}
	switch a2 {
	case 0, 34, 37:
		G = d
		Y = c
		Z = e
		aa = f
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 29, 31, 32, 33, 35, 36:
		g = d
		h = c
		i = e
		j = f
		goto a
	case 15:
		V = d
		W = c
		aq = e
		aO = p
		ar = f
		goto h
	case 26, 27, 28:
		q = d
		B = c
		v = e
		F = p
		w = f
		goto d
	case 30:
		goto B
	default:
	}
	switch ax - 45 {
	case 0, 1:
		X = d
		l = c
		z = e
		aP = p
		A = f
		goto i
	default:
		g = d
		h = c
		i = e
		j = f
	case 15:
		al = d
		u = c
		bA = e
		am = p
		an = f
		goto j
	case 27:
		G = d
		Y = c
		Z = e
		aa = f
		goto c
	}
a:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	aW = g
	au = h
	aX = i
k:
	dJ = m.G1
	if dJ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d = bX
	c = bY
	e = b1
	aY = bZ
	av = b0
	goto t
E:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = e
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	m.StepsLeft = b
	return 0
u:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aZ = b8
	goto v
w:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	aw = base.B2i32(a0 != 2)
	p = a0
	goto x
b:
	dH = m.G1
	if dH != 0 {
		goto F
	}
	bR = 2
G:
	g = H
	h = I
	i = J
	j = bR
	goto a
y:
	if aw != 0 {
		goto H
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cb&1 != 0 {
		cc = 0
		*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(cc)
		H = d
		I = c
		J = e
		K = av
		goto b
	}
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = a1
	a2 = a1 - 142
	f = 0
	goto z
c:
	dF = m.G1
	if dF == 0 {
		goto I
	}
J:
	H = G
	I = Y
	J = Z
	K = aa
	goto b
d:
	dD = m.G1
	if dD == 0 {
		goto K
	}
	bQ = B
L:
	G = q
	Y = bQ
	Z = v
	aa = w
	goto c
i:
	dq = m.G1
	if dq == 0 {
		goto M
	}
	q = X
	B = l
	v = z
	F = aP
	w = A
	goto d
h:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	X = V
	l = W
	z = aq
	aP = aO
	A = ar
	goto i
j:
	di = m.G1
	if di == 0 {
		goto O
	}
	V = al
	W = u
	aq = bA
	aO = am
	ar = an
	goto h
A:
	a3 = ax
P:
	if a3 != 0 {
		goto Q
	}
	a4 = 1
R:
	if a4 != 0 {
		goto S
	}
	ak = d
T:
	dg = m.G1
	if dg == 0 {
		goto U
	}
	al = ak
	u = c
	bA = e
	am = p
	an = f
	goto j
B:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay&16777216 != 0 {
		goto V
	}
	if p&65534 == 4 {
		goto W
	}
	if ay&1048576 != 0 {
		g = d
		h = c
		i = e
		j = f
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = base.B2i32(ch == 0)
	goto P
V:
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(cf)
	H = d
	I = c
	J = e
	K = f
	goto b
W:
	cg = base.B2i32(p != 5)
	if p != 5 {
		g = cg
		h = c
		i = e
		j = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay | 1073741824
	m.StepsLeft = b
	return 0
Q:
	a4 = cd
	goto R
S:
	ci = m.G1
	a5 = 0
	if base.B2i32(ci == a5)|base.B2i32(aZ == a5) != 0 {
		goto X
	}
	aL = d
Y:
	df = m.G1
	if df == 0 {
		goto Z
	}
	ak = aL
	goto T
X:
	a6 = 0
	cj = m.G1
	if cj == 2 {
		goto aa
	}
	az = a6
	a7 = a6
	N = o
	a8 = o
	C = d
	D = c
	O = o
ab:
	cv = m.G1
	if cv == 2 {
		goto ac
	}
	aA = o
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	ac = a7
	aB = a8
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	ad = az
	ae = ac
	af = aB
ah:
	cG = m.G1
	if cG == 0 {
		goto ai
	}
	ba = ad
	bb = ae
aj:
	r = ba
	k = bb
	bc = N
	bd = O
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto al
	}
	Q = bc
	s = bd
am:
	cI = m.G1
	bf = 0
	if s&base.B2i32(cI == bf) == bf {
		goto an
	}
	bi = Q
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	bk = bi
aq:
	aD = bk
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	E = r
	R = k
	S = aD
	T = s
e:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	bm = R
au:
	aE = E
	aF = bm
	aG = S
	ah = af
	aH = T
l:
	cR = m.G1
	if cR == 0 {
		goto av
	}
	ai = aE
	aI = aF
	aJ = aG
aw:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aA == 1) != 0 {
		goto ax
	}
	t = ai
ay:
	cY = m.G1
	if cY == 0 {
		goto az
	}
	bp = t
aA:
	bq = bp
aB:
	c3 = m.G1
	if c3 != 0 {
		goto aC
	}
	br = 2
aD:
	bs = br
aE:
	c4 = m.G1
	if c4 == 0 {
		bz = bs
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	de = m.G1
	if de == 1 {
		goto E
	}
	aL = bz
	goto Y
aa:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 28
	cn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	az = cu
	a7 = cp
	N = cq
	a8 = cr
	C = co
	D = ct
	O = cs
	goto ab
n:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = by
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(y))) = C
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bx
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 28
	bz = 0
	goto m
ac:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aA = cB
	goto ad
ae:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+6)))
	ac = cD & 1
	aB = 0
	goto af
ag:
	if ac != 0 {
		aE = az
		aF = ac
		aG = N
		ah = aB
		aH = O
		goto l
	}
	aC = 0
	P = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cF = base.B2i32(P == aC)
	if P == aC {
		aE = P
		aF = cF
		aG = N
		ah = aC
		aH = O
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ad = P
	ae = base.B2i32(a9 <= 0)
	af = a9
	goto ah
ai:
	if ae != 0 {
		E = ad
		R = ae
		S = N
		T = O
		goto e
	}
	ba = ad + 8
	bb = af
	goto aj
al:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = be
	s = base.B2i32(be == 0)
	goto am
an:
	cJ = m.G1
	bg = 0
	if base.B2i32(cJ == bg)|base.B2i32(aA == bg) != 0 {
		goto aF
	}
	ag = Q
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	bi = ag
	goto ao
aF:
	m.StepsLeft = b - 1
	cK = Fn1763(m, C, Q)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		bt = r
		bu = k
		bv = Q
		bw = af
		bx = s
		by = 0
		goto n
	}
	ag = cK
	goto aG
aH:
	if ag != 0 {
		E = r
		R = k
		S = ag
		T = s
		goto e
	}
	bh = base.B2i32(1 < k)
	if 1 < k {
		aD = bh
		goto ar
	}
	E = r
	R = k
	S = bh
	T = s
	goto e
ap:
	bj = base.B2i32(k < 2)
	if k < 2 {
		E = r
		R = k
		S = bj
		T = s
		goto e
	}
	bk = bj
	goto aq
as:
	r = r + 16
	k = k - 1
	bc = aD
	bd = s
	goto ak
at:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(C)+20)))
	cQ = base.B2i32(bl == 0)
	if bl == 0 {
		bq = E
		goto aB
	}
	bm = cQ
	goto au
av:
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+80)))
	cU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ai = bn
	aI = cU
	aJ = cT
	goto aw
ax:
	m.StepsLeft = b - 1
	cW = Fn1815(m, ai, aI, ah, aJ, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cX = m.G1
	if cX == bo {
		bt = ai
		bu = aI
		bv = aJ
		bw = ah
		bx = aH
		by = bo
		goto n
	}
	t = cW
	goto ay
az:
	if t == 0 {
		aj = t
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cZ != 0 {
		aj = t
		goto f
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if c0&40 == 0 {
		aj = t
		goto f
	}
	aK = 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+7)))
	if c1&aK == 0 {
		bs = aK
		goto aE
	}
	aj = aK
f:
	c2 = 0
	*(*uint16)(unsafe.Add(a, uint32(C)+20)) = uint16(c2)
	bp = aj
	goto aA
aC:
	br = bq
	goto aD
Z:
	m.StepsLeft = b
	return aL
U:
	dh = 0
	*(*uint16)(unsafe.Add(a, uint32(ak)+20)) = uint16(dh)
	H = ak
	I = c
	J = e
	K = f
	goto b
O:
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if U&67110912 != 0 {
		q = al
		B = u
		v = U
		F = am
		w = an
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ao = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bB))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[23]))))
	if aM == bC {
		goto aJ
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[10]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[10]))))
	if dj == dk {
		goto o
	}
	ap = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bB))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[24]))))
	if aN == bD {
		goto aL
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[10]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[10]))))
	if dl != dm {
		q = al
		B = u
		v = U
		F = am
		w = an
		goto d
	}
aM:
	ap = ap + 1
	goto aK
o:
	ao = ao + 1
	goto aI
aJ:
	if aM != 0 {
		goto o
	}
	aW = 268435456
	au = u
	aX = U
	goto k
aL:
	if aN != 0 {
		goto aM
	}
	aW = 536870912
	au = u
	aX = U
	goto k
N:
	switch aO - 4 {
	case 0:
	case 1:
		goto aN
	default:
		g = V
		h = W
		i = aq
		j = ar
		goto a
	}
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(V)+20)) = uint16(dp)
	H = V
	I = W
	J = aq
	K = ar
	goto b
aN:
	do = 122
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(do)
	m.StepsLeft = b
	return 0
M:
	switch aP - 4 {
	case 0, 1:
	case 2:
		goto aO
	default:
		g = X
		h = l
		i = z
		j = A
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aQ == 0 {
		g = aQ
		h = l
		i = z
		j = A
		goto a
	}
	n = aQ
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bE&532480 == 0 {
		goto aQ
	}
	if bE&524288 != 0 {
		goto aR
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bF != 114 {
		aS = bF
		goto p
	}
	bG = n + 12
aS:
	aR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if aR != 0 {
		n = aR
		goto aP
	}
	g = aR
	h = l
	i = z
	j = A
	goto a
aO:
	dr = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+20)) = uint16(dr)
	H = X
	I = l
	J = z
	K = A
	goto b
p:
	if aS&255 == 60 {
		goto aT
	}
	aV = aS
aU:
	dA = base.B2i32(aV&255 != 171)
	if aV&255 != 171 {
		g = dA
		h = l
		i = z
		j = A
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(dB)
	dC = 175
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dC)
	m.StepsLeft = b
	return 0
aQ:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aS = dt
	goto p
aR:
	ds = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bG = ds + 8
	goto aS
aT:
	bH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bH&67110912 != 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(as+bI))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[23]))))
	if aT == bJ {
		goto aW
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[10]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[10]))))
	if du == dv {
		goto q
	}
	at = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(at+bI))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[24]))))
	if aU == bK {
		goto aY
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[10]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[10]))))
	if dw != dx {
		goto g
	}
aZ:
	at = at + 1
	goto aX
a0:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aV = dz
	goto aU
g:
	goto a0
a1:
	dy = 171
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bL | bH
	goto g
r:
	goto a1
q:
	as = as + 1
	goto aV
aW:
	if aT != 0 {
		goto q
	}
	bL = 268435456
	goto r
aY:
	if aU != 0 {
		goto aZ
	}
	bL = 536870912
	goto r
K:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dE&32 != 0 {
		goto a2
	}
	if F != 3 {
		G = q
		Y = B
		Z = v
		aa = w
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bP = base.B2i32(bN == bO)
	if bN == bO {
		g = q
		h = bP
		i = v
		j = w
		goto a
	}
	bQ = bP
	goto L
a2:
	bM = base.B2i32(F == 2)
	if F == 2 {
		G = q
		Y = bM
		Z = v
		aa = w
		goto c
	}
	g = q
	h = bM
	i = v
	j = w
	goto a
I:
	dG = 0
	*(*uint16)(unsafe.Add(a, uint32(G)+20)) = uint16(dG)
	goto J
F:
	bR = K
	goto G
C:
	m.StepsLeft = b
	return j
D:
	dK = 171
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aW | aX
	m.StepsLeft = b
	return 1
}
func Fn2414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dl, dm, dn, do, dp, d, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, H, q, aN, aO, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, dF, dG, dH, dI, dJ, dK, dL, ak, dM, dN, bN int32
	var bO, dO, aP, f, al, dP, dQ, I, bP, dR, bQ, dS, dT, aQ, aR, x int32
	var dU, dV, bR, bS, aS, bT, bU, bV, c, bW, am, bX, bY, dW, dX, bZ int32
	var J, an, aT, b0, ao, aU, ap, dY, b1, aV, y, h, K, dZ, b2, b3 int32
	var b4, aW, aq, aX, b5, b6, d0, d1, b7, b8, aY, b9, ca, cb, cc, L int32
	var N, t, d2, d3, aZ, cd, a0, O, r, d4, P, ce, a1, cf, d5, cg int32
	var a2, z, i, Q, d6, ch, ci, cj, a3, ar, a4, ck, cl, d7, d8, cm int32
	var cn, a5, co, cp, cq, cr, R, S, u, cs, a6, a7, s, d9, ea, ct int32
	var eb, a8, ec, ed, as, ee, T, a9, A, j, U, ef, cu, cv, cw, ba int32
	var at, bb, cx, cy, eg, eh, cz, cA, bc, cB, cC, cD, cE, V, W, v int32
	var cF, ei, cG, bd, ej, au, cH, ek, X, el, em, en, cI, eo, be, bf int32
	var n, o, av, cJ, ep, bg, cK, aw, Y, ax, Z, eq, cL, cM, ay, aa int32
	var cN, bh, er, k, w, cO, az, aA, bi, cP, cQ, bj, aB, es, cR, cS int32
	var ab, et, l, p, eu, aC, ev, aD, ew, cT, aE, ex, bk, B, cU, cV int32
	var cW, cX, bl, cY, cZ, c0, bm, c1, c2, ey, ac, bn, ez, aF, eA, aG int32
	var eB, c3, aH, eC, bo, C, c4, c5, c6, c7, bp, c8, c9, da, bq, db int32
	var dc, eD, ad, br, aI, ae, af, ag, eE, dd, eF, eG, D, eH, eI, eJ int32
	var bs, eK, de, df, dg, ah, ai, E, F, eL, eM, dh, eN, aJ, eO, aK int32
	var eP, eQ, bt, eR, eS, eT, bu, di, eU, dj, eV, eW, bv, eX, bw, bx int32
	var by, bz, bA, eY, eZ, e0, e1, e2, e3, e, e4, e5, e6 int32
	var e7, dk, aL, aM, aj, G, bB int64
	_ = ea
	g = 0
	dl = m.G1
	if dl == 2 {
		goto B
	}
	H = l0
	q = l1
	aN = l2
	aO = l3
	bC = g
	bD = g
	bE = g
	bF = g
	bG = g
	bH = g
	bI = g
	bJ = g
	bK = g
	bL = g
	bM = g
	dk = 0
C:
	dF = m.G1
	if dF == 2 {
		goto D
	}
	ak = g
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	aP = bC
	f = bF
	al = bK
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	aQ = aN
	aR = aP
	x = bH
I:
	dU = m.G1
	if dU == 0 {
		goto J
	}
	bR = bE
	bS = bI
	aS = bM
K:
	bT = aQ
	bU = aR
	bV = bD
	c = bR
	bW = bG
	am = bS
	bX = bJ
	bY = bL
	aM = dk
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto M
	}
	bg = bT
	cK = bU
	aw = bV
	Y = bW
	ax = bX
	Z = bY
N:
	eq = m.G1
	if eq == 0 {
		goto O
	}
	aI = bg
	ae = cK
	af = aw
	ag = Y
	aj = aM
P:
	eE = m.G1
	dd = 0
	if base.B2i32(eE == dd)|base.B2i32(ak == dd) != 0 {
		goto Q
	}
	D = aI
R:
	eH = m.G1
	if eH == 0 {
		goto S
	}
	df = D
	dg = af
T:
	ah = df
	ai = ae
	E = dg
	F = ag
	G = aj
n:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ak == 1) != 0 {
		goto U
	}
	aJ = ah
V:
	eO = m.G1
	if eO != 0 {
		goto W
	}
	aK = base.B2i32(aJ == 0)
X:
	eP = m.G1
	if eP == 0 {
		goto Y
	}
	bt = aJ
Z:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(ak == 2) != 0 {
		goto aa
	}
q:
	eT = m.G1
	if eT == 0 {
		goto ab
	}
ac:
	dj = f
ad:
	eV = m.G1
	if eV == 0 {
		goto ae
	}
af:
	bv = dj
r:
	eX = m.G1
	if eX == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
B:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 68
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
	e7 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = dq
	q = dE
	aN = dr
	aO = ds
	bC = dt
	bD = dv
	bE = du
	bF = dw
	bG = dx
	bH = dy
	bI = dz
	bJ = dA
	bK = dB
	bL = dC
	bM = dD
	dk = e7
	goto C
o:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bA
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bB
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aS
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 68
	m.StepsLeft = b
	return
D:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ak = dL
	goto E
F:
	dN = m.G0
	bN = dN - 48
	m.G0 = bN
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+83)))
	aP = dO
	f = bN
	al = bO
	goto G
H:
	if aP != 0 {
		bv = f
		goto r
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+242)))
	if 1 < uint32(dQ) {
		bv = f
		goto r
	}
	I = aN
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if bP != 0 {
		I = bP
		goto ai
	}
	dR = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bQ
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aL
	dS = *(*int32)(unsafe.Add(a, uint32(I)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dS
	dT = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	aQ = dR
	aR = base.B2i32(dT <= bQ)
	x = I
	goto I
J:
	if aR != 0 {
		dj = f
		goto ad
	}
	dV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bR = dV
	bS = 0
	aS = aQ + 8
	goto K
M:
	dX = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dX | bZ&98
	J = am << 4
	an = *(*int32)(unsafe.Add(a, uint32(aS+J)))
	m.StepsLeft = b - 1
	aT = Fn2311(m, an)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aT)
	b0 = 0
	if aT <= 64 {
		goto aj
	}
	a0 = x
	O = b0
	r = aT
ak:
	d4 = base.B2i32(r == 65)
	if r == 65 {
		n = d4
		o = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	ce = 0
	if base.B2i32(P == ce)&base.B2i32(a0 == x) == ce {
		goto al
	}
	if r != 66 {
		n = P
		o = O
		goto a
	}
am:
	as = x
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(as)+20))
	T = *(*int32)(unsafe.Add(a, uint32(J+ee)+8))
	a9 = 0
	if T == a9 {
		goto ao
	}
	A = T
	j = a9
	U = a9
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch ef - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto ap
	default:
	case 76:
		goto aq
	case 78, 137, 143:
		goto ar
	case 82:
		goto as
	case 86:
		V = j
		W = U
		goto f
	case 119:
		goto at
	case 121, 133, 136:
		goto au
	case 122:
		goto av
	}
	V = j
	W = 1
f:
	v = V | W
b:
	cF = v & 1
	if cF == 0 {
		goto aw
	}
	cI = cF
ax:
	eo = bZ | 2048
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(eo)
	n = cI
	o = as
a:
	av = 0
	m.StepsLeft = b - 1
	cJ = Fn2434(m, f+8, an, av, av, av)
	a = m.M
	b = m.StepsLeft
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bg = base.B2i32(cJ == av)
	cK = n
	aw = o
	Y = cJ
	ax = an
	Z = ep
	goto N
ay:
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aO)
	n = ao
	o = aU
	goto a
aj:
	ao = x
	aU = b0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	if ap == 0 {
		goto ay
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(J+dY)+8))
	aV = 0
	if b1 == aV {
		goto aA
	}
	y = b1
	h = aV
	K = aV
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	switch dZ - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto aB
	default:
	case 76:
		goto aC
	case 78, 137, 143:
		goto aD
	case 82:
		goto aE
	case 86:
		L = h
		N = K
		goto g
	case 119:
		goto aF
	case 121, 133, 136:
		goto aG
	case 122:
		goto aH
	}
	L = h
	N = 1
g:
	t = L | N
c:
	d2 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(J+d2)+8))
	m.StepsLeft = b - 1
	aZ = Fn2311(m, d3)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aZ)
	cd = t | aU
	if aZ < 65 {
		ao = ap
		aU = cd
		goto az
	}
	a0 = ap
	O = cd
	r = aZ
	goto ak
aA:
	t = 0
	goto c
aG:
	t = h | 7
	goto c
aC:
	t = h | 6
	goto c
aF:
	t = h | 4
	goto c
aE:
	t = h | 2
	goto c
aD:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cc != 0 {
		y = cc
		goto t
	}
	L = h
	N = K
	goto g
aH:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 2 <= aq {
		goto aI
	}
	aY = K
aJ:
	if aq&1 == 0 {
		L = h
		N = aY
		goto g
	}
	b9 = h | aY
	ca = 0
	cb = *(*int32)(unsafe.Add(a, uint32(aW+aq<<4-8)))
	if cb != 0 {
		y = cb
		h = b9
		K = ca
		goto t
	}
	L = b9
	N = ca
	goto g
aB:
	m.StepsLeft = b - 1
	b2 = Fn2311(m, y)
	a = m.M
	b = m.StepsLeft
	if b2 == 66 {
		goto aK
	}
	b3 = 7
aL:
	if 66 < b2 {
		goto aM
	}
	b4 = b3
aN:
	t = b4 | h
	goto c
aK:
	b3 = 6
	goto aL
aM:
	b4 = 5
	goto aN
aI:
	aX = aW + 24
	b5 = K
	b6 = 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.StepsLeft = b - 1
	d1 = Fn2433(m, d0)
	a = m.M
	b = m.StepsLeft
	b7 = d1 | b5
	b8 = b6 + 2
	if b8 < aq {
		aX = aX + 32
		b5 = b7
		b6 = b8
		goto aO
	}
	aY = b7
	goto aJ
al:
	if P != 0 {
		goto aP
	}
	a7 = P
	s = O
aQ:
	if r != 66 {
		goto u
	}
	if s&1 == 0 {
		goto u
	}
	d9 = 65
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(d9)
	n = a7
	o = s
	goto a
aP:
	a1 = P
	cf = O
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(J+d5)+8))
	a2 = 0
	if cg == a2 {
		goto aS
	}
	z = cg
	i = a2
	Q = a2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch d6 - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto aT
	default:
	case 76:
		goto aU
	case 78, 137, 143:
		goto aV
	case 82:
		goto aW
	case 86:
		R = i
		S = Q
		goto h
	case 119:
		goto aX
	case 121, 133, 136:
		goto aY
	case 122:
		goto aZ
	}
	R = i
	S = 1
h:
	u = R | S
d:
	cs = u | cf
	a6 = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	if a6 != 0 {
		a1 = a6
		cf = cs
		goto aR
	}
	a7 = a6
	s = cs
	goto aQ
aS:
	u = 0
	goto d
aY:
	u = i | 7
	goto d
aU:
	u = i | 6
	goto d
aX:
	u = i | 4
	goto d
aW:
	u = i | 2
	goto d
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cr != 0 {
		z = cr
		goto v
	}
	R = i
	S = Q
	goto h
aZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 2 <= ar {
		goto a0
	}
	a5 = Q
a1:
	if ar&1 == 0 {
		R = i
		S = a5
		goto h
	}
	co = i | a5
	cp = 0
	cq = *(*int32)(unsafe.Add(a, uint32(a3+ar<<4-8)))
	if cq != 0 {
		z = cq
		i = co
		Q = cp
		goto v
	}
	R = co
	S = cp
	goto h
aT:
	m.StepsLeft = b - 1
	ch = Fn2311(m, z)
	a = m.M
	b = m.StepsLeft
	if ch == 66 {
		goto a2
	}
	ci = 7
a3:
	if 66 < ch {
		goto a4
	}
	cj = ci
a5:
	u = cj | i
	goto d
a2:
	ci = 6
	goto a3
a4:
	cj = 5
	goto a5
a0:
	a4 = a3 + 24
	ck = Q
	cl = 1
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.StepsLeft = b - 1
	d8 = Fn2433(m, d7)
	a = m.M
	b = m.StepsLeft
	cm = d8 | ck
	cn = cl + 2
	if cn < ar {
		a4 = a4 + 32
		ck = cm
		cl = cn
		goto a6
	}
	a5 = cm
	goto a1
u:
	ea = base.B2i32(uint32(r) < 67)
	if uint32(r) < 67 {
		a8 = a7
		goto w
	}
	ct = base.B2i32(s&2 == 0)
	if s&2 == 0 {
		a8 = ct
		goto w
	}
	eb = 65
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(eb)
	n = ct
	o = s
	goto a
w:
	if uint32(r) < 67 {
		goto am
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ec != 36 {
		n = a8
		o = s
		goto a
	}
	ed = 70
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(ed)
	n = a8
	o = s
	goto a
a7:
	n = be
	o = bf
	goto a
p:
	bf = *(*int32)(unsafe.Add(a, uint32(as)+48))
	if bf != 0 {
		as = bf
		goto an
	}
	goto a7
ao:
	v = 0
	goto b
au:
	v = j | 7
	goto b
aq:
	v = j | 6
	goto b
at:
	v = j | 4
	goto b
as:
	v = j | 2
	goto b
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cE != 0 {
		A = cE
		goto s
	}
	V = j
	W = U
	goto f
av:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+20))
	at = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 2 <= at {
		goto a8
	}
	bc = U
a9:
	if at&1 == 0 {
		V = j
		W = bc
		goto f
	}
	cB = j | bc
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(ba+at<<4-8)))
	if cD != 0 {
		A = cD
		j = cB
		U = cC
		goto s
	}
	V = cB
	W = cC
	goto f
ap:
	m.StepsLeft = b - 1
	cu = Fn2311(m, A)
	a = m.M
	b = m.StepsLeft
	if cu == 66 {
		goto ba
	}
	cv = 7
bb:
	if 66 < cu {
		goto bc
	}
	cw = cv
bd:
	v = cw | j
	goto b
ba:
	cv = 6
	goto bb
bc:
	cw = 5
	goto bd
a8:
	bb = ba + 24
	cx = U
	cy = 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.StepsLeft = b - 1
	eh = Fn2433(m, eg)
	a = m.M
	b = m.StepsLeft
	cz = eh | cx
	cA = cy + 2
	if cA < at {
		bb = bb + 32
		cx = cz
		cy = cA
		goto be
	}
	bc = cz
	goto a9
aw:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if ei&32 != 0 {
		goto bf
	}
	au = T
bg:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ek = base.B2i32(cH != 168)
	if cH != 168 {
		be = ek
		goto p
	}
	X = int32(*(*int16)(unsafe.Add(a, uint32(au)+32)))
	if X < 0 {
		be = X
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(au)+44))
	em = *(*int32)(unsafe.Add(a, uint32(el)+4))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+X*12)+11)))
	if en&8 == 0 {
		be = X
		goto p
	}
	cI = X
	goto ax
bf:
	cG = T
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+5)))
	if ej&32 != 0 {
		cG = bd
		goto bh
	}
	au = bd
	goto bg
O:
	if bg == 0 {
		goto bi
	}
	bi = aw
bj:
	cP = 1
	cQ = 16922759
	bj = Z - 65
	switch bj {
	case 0:
		aB = cP
		goto i
	case 1:
		goto bk
	case 2, 5:
		l = cQ
	case 3:
		goto bl
	case 4:
		goto bm
	default:
		ah = cP
		ai = bj
		E = bi
		F = cQ
		G = aM
		goto n
	}
bn:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if l&3 == 0 {
		B = l
		goto j
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eu == 0 {
		goto bo
	}
	aC = l + 1
	if aC&3 == 0 {
		B = aC
		goto j
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if ev == 0 {
		ac = aC
		goto k
	}
	aD = l + 2
	if aD&3 == 0 {
		B = aD
		goto j
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ew == 0 {
		ac = aD
		goto k
	}
	cT = 3
	aE = l + cT
	if aE&cT == 0 {
		B = aE
		goto j
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if ex == 0 {
		ac = aE
		goto k
	}
	bk = l + 4
	if bk&3 != 0 {
		ac = bk
		goto k
	}
	B = bk
j:
	cU = B - 5
	cV = B - 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 4
	cX = cU + cW
	bl = cV + cW
	cY = *(*int32)(unsafe.Add(a, uint32(bl)))
	cZ = -2139062144
	if (16843008-cY|cY)&cZ == cZ {
		cU = cX
		cV = bl
		goto bp
	}
	c0 = cX
	bm = bl
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 1
	c2 = c0 + c1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if ey != 0 {
		c0 = c2
		bm = bm + c1
		goto bq
	}
	ac = c2
k:
	bn = ac - l
br:
	if p&3 == 0 {
		C = p
		goto l
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ez == 0 {
		goto bs
	}
	aF = p + 1
	if aF&3 == 0 {
		C = aF
		goto l
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eA == 0 {
		ad = aF
		goto m
	}
	aG = p + 2
	if aG&3 == 0 {
		C = aG
		goto l
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if eB == 0 {
		ad = aG
		goto m
	}
	c3 = 3
	aH = p + c3
	if aH&c3 == 0 {
		C = aH
		goto l
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eC == 0 {
		ad = aH
		goto m
	}
	bo = p + 4
	if bo&3 != 0 {
		ad = bo
		goto m
	}
	C = bo
l:
	c4 = C - 5
	c5 = C - 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = 4
	c7 = c4 + c6
	bp = c5 + c6
	c8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	c9 = -2139062144
	if (16843008-c8|c8)&c9 == c9 {
		c4 = c7
		c5 = bp
		goto bt
	}
	da = c7
	bq = bp
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = 1
	dc = da + db
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if eD != 0 {
		da = dc
		bq = bq + db
		goto bu
	}
	ad = dc
m:
	br = ad - p
bv:
	aI = p
	ae = br
	af = bn
	ag = l
	aj = base.I64_extend_i32_u(br) + base.I64_extend_i32_u(bn) + 2
	goto P
x:
	et = base.B2i32(ab == 0)
	if ab == 0 {
		ah = et
		ai = cR
		E = cS
		F = ab
		G = aM
		goto n
	}
	l = ab
	goto bn
bi:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cL == 0 {
		goto bw
	}
	cM = 0
	ay = 67
	aa = Y + 1
	cN = cL
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 66
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cN&255)+uint32(_consts[10]))))
	k = er | cM<<8
	if k <= 1668050785 {
		goto by
	}
	if k == 1668050786 {
		w = bh
		goto e
	}
	if k == 1952807028 {
		w = bh
		goto e
	}
y:
	if base.B2i32(k != 1718382433)&base.B2i32(k != 1919246700)&base.B2i32(k != 1685026146) != 0 {
		goto z
	}
	if ay&255 != 67 {
		goto z
	}
	w = 69
e:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cO != 0 {
		cM = k
		ay = w
		aa = aa + 1
		cN = cO
		goto bx
	}
	az = w
	aA = aa
A:
	if Z == az&255 {
		cR = az
		cS = aA
		ab = Y
		goto x
	}
	bi = aA
	goto bj
bw:
	az = 67
	aA = aw
	goto A
bz:
	switch ay&255 - 67 {
	case 0, 2:
		w = 65
		goto e
	default:
		goto y
	}
by:
	if k == 1651273570 {
		goto bz
	}
	if k != 1667785074 {
		goto y
	}
	w = bh
	goto e
z:
	if k&16777215 != 6909556 {
		w = ay
		goto e
	}
	az = 68
	aA = aa
	goto A
i:
	es = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[25])))
	cR = bj
	cS = bi
	ab = es
	goto x
bk:
	aB = 5
	goto i
bm:
	aB = 4
	goto i
bl:
	aB = 2
	goto i
bo:
	bn = 0
	goto br
bs:
	br = 0
	goto bv
Q:
	m.StepsLeft = b - 1
	eF = Fn1955(m, al, aI, aj)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bw = aI
		bx = ae
		by = af
		bz = ag
		bB = aj
		bA = 0
		goto o
	}
	D = eF
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	eJ = eI & 65019
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(eJ)
	if D == 0 {
		ah = D
		ai = ae
		E = af
		F = ag
		G = aj
		goto n
	}
	bs = af + 1
	if bs != 0 {
		goto bA
	}
bB:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	de = eK | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(de)
	df = de
	dg = bs
	goto T
bA:
	base.MemoryCopy(m, D+ae+1, ag, bs)
	goto bB
U:
	m.StepsLeft = b - 1
	eM = Fn1801(m, H, ax)
	a = m.M
	b = m.StepsLeft
	dh = 1
	eN = m.G1
	if eN == dh {
		bw = ah
		bx = ai
		by = E
		bz = F
		bB = G
		bA = dh
		goto o
	}
	aJ = eM
	goto V
W:
	aK = ai
	goto X
Y:
	if aK != 0 {
		goto q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bt = eQ
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2242(m, al, c, bt)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bw = bt
		bx = aK
		by = E
		bz = F
		bB = G
		bA = 2
		goto o
	}
	goto q
ab:
	bu = am + 1
	di = int32(*(*int16)(unsafe.Add(a, uint32(q)+34)))
	eU = base.B2i32(bu < di)
	if bu < di {
		bT = eU
		bU = aK
		bV = E
		c = c + 12
		bW = F
		am = bu
		bX = ax
		bY = Z
		aM = G
		goto L
	}
	goto ac
ae:
	eW = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+40)) = uint16(eW)
	goto af
ag:
	m.G0 = bv + 48
	goto ah
}
func Fn2573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var T, bz, bA, bB, bC, bD, h, bE, bF, bG, bH, bI, o, aA, i, aB int32
	var aC, bJ, bK, bL, bM, bN, bO, bP, z, bQ, bR, aD, aE, bS, c, A int32
	var B, bT, aF, bU, aG, U, bV, bW, bX, bY, bZ, C, b0, b1, b2, b3 int32
	var D, j, aH, aI, b4, b5, b6, b7, b8, b9, ca, V, cb, cc, E, f int32
	var cd, ce, F, cf, aJ, cg, aK, ch, ci, cj, ck, cl, aL, W, cm, cn int32
	var q, co, aM, cp, cq, aN, cr, aO, cs, ct, aP, cu, aQ, aR, X, cv int32
	var cw, cx, cy, aS, aT, aU, cz, cA, cB, cC, cD, cE, G, cF, cG, cH int32
	var H, cI, Y, cJ, aV, cK, cL, aW, b, cM, aX, r, I, cN, aY, cO int32
	var aZ, cP, cQ, cR, Z, cS, cT, k, aa, cU, cV, a0, s, cW, cX, cY int32
	var cZ, c0, g, t, c1, c2, a1, u, c3, c4, c5, c6, c7, d, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var c8, c9, J, v, ab, da, db, dc, dd, bk, bl, bm, de, ac, ad, ae int32
	var af, ag, df, dg, dh, di, dj, dk, l, dl, dm, dn int32
	var ah, do, ai, dp, bn, K, dq, bo, L, dr, n, ds, dt, p, w, N int64
	var O, P, bp, du, bq, dv, Q, x, R, br, bs, dw, bt, dx, aj int64
	var dy, y, ak, al, bu, am, an, ao, dz, dA, dB, dC, dD, ap, aq, dE float64
	var dF, dG, dH, dI, ar, as, dJ, dK, dL, dM, dN, at, bv, dO, dP, dQ float64
	var dR, dS, au, bw, dT, dU, dV, dW, dX, av, bx, dY, dZ, d0, d1, d2 float64
	var d3, d4, aw, d5, d6, by, S, ax, ay, d7, d8, d9, ea, eb, az float64
	_, _ = cZ, c6
	T = 0
	ah = 0
	bz = m.G1
	if bz == 2 {
		goto o
	}
	o = l0
	aA = l1
	i = l2
	aB = T
	aC = T
	y = float64(0)
	ai = ah
p:
	bJ = m.G1
	if bJ == 2 {
		goto q
	}
	z = T
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	c = aA
	A = aB
	B = aC
t:
	bT = m.G1
	if B != 0 {
		goto u
	}
	aF = 1
v:
	if aF != 0 {
		goto w
	}
	aV = o
x:
	cK = m.G1
	if cK == 0 {
		goto y
	}
	aW = aV
z:
	b = aW
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	r = A
	I = B
	K = ai
C:
	cN = m.G1
	if I != 0 {
		goto D
	}
	aY = 1
E:
	if aY != 0 {
		goto F
	}
	L = K
G:
	cR = m.G1
	if cR != 0 {
		goto H
	}
	Z = base.B2i32(b == 0)
I:
	cS = m.G1
	if cS == 0 {
		goto J
	}
	J = i
	v = Z
	ab = I
	aw = y
K:
	da = m.G1
	if da == 0 {
		goto L
	}
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	by = aw
O:
	S = by
d:
	dd = m.G1
	if dd == 0 {
		goto P
	}
a:
	de = m.G1
	if de == 0 {
		goto Q
	}
R:
	m.StepsLeft = e
	return
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 36
	bD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dy = *(*float64)(unsafe.Add(a, uint32(h)+16))
	do = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = bE
	aA = bI
	i = bF
	aB = bG
	aC = bH
	y = dy
	ai = do
	goto p
e:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ag
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ae
	*(*float64)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = af
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 36
	m.StepsLeft = e
	return
q:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	z = bP
	goto r
s:
	bR = m.G0
	aD = bR - 32
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(aE)+16)))
	c = aD
	A = aE
	B = base.B2i32(bS < 0)
	goto t
u:
	aF = bT
	goto v
w:
	bU = m.G1
	aG = 0
	if base.B2i32(bU == aG)|base.B2i32(z == aG) != 0 {
		goto S
	}
	Y = o
T:
	cJ = m.G1
	if cJ == 0 {
		b = Y
		goto A
	}
	aV = Y
	goto x
S:
	U = 0
	bV = m.G1
	if bV == 2 {
		goto U
	}
	D = o
	j = 40
	aH = U
	aI = U
V:
	b4 = m.G1
	if b4 == 2 {
		goto W
	}
	V = U
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	E = aH
	f = aI
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
	F = D
ab:
	cf = m.G1
	if F != 0 {
		goto ac
	}
	aJ = 1
ad:
	if aJ != 0 {
		goto ae
	}
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
h:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
	W = F
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	q = E
ak:
	co = m.G1
	if q != 0 {
		goto al
	}
	aM = 1
am:
	if aM != 0 {
		goto an
	}
	aP = q
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	aR = aP
aq:
	X = aR
ar:
	cv = m.G1
	if cv == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cI = m.G1
	if cI == 1 {
		ac = o
		ad = i
		ae = A
		af = B
		az = y
		aj = ai
		ag = 0
		goto e
	}
	Y = H
	goto T
U:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = b0
	j = b1
	aH = b3
	aI = b2
	goto V
i:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aU
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aT
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	H = 0
	goto b
W:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	V = ca
	goto X
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(0 < j)
	f = cc
	goto Z
aa:
	if E != 0 {
		W = D
		goto ai
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	F = base.B2i32(ce&144 == 0)
	goto ab
ac:
	aJ = cf
	goto ad
ae:
	cg = m.G1
	aK = 0
	if base.B2i32(cg == aK)|base.B2i32(V == aK) != 0 {
		goto at
	}
au:
	ci = m.G1
	if ci == 0 {
		goto h
	}
	goto af
at:
	m.StepsLeft = e - 1
	Fn1649(m, f)
	a = m.M
	e = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aS = F
		aT = E
		aU = 0
		goto i
	}
	goto au
ag:
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ck)
	goto h
ah:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	H = aL
	goto b
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	q = base.B2i32(j <= cn)
	goto ak
al:
	aM = co
	goto am
an:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(V == 1) != 0 {
		goto av
	}
	aO = q
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	aP = aO
	goto ao
av:
	m.StepsLeft = e - 1
	cq = Fn1645(m, f, j, 0)
	a = m.M
	e = m.StepsLeft
	aN = 1
	cr = m.G1
	if cr == aN {
		aS = W
		aT = q
		aU = aN
		goto i
	}
	aO = cq
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = ct
	goto ar
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	aR = aQ
	goto aq
as:
	cw = 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if X == 0 {
		goto ay
	}
	if j != 0 {
		goto az
	}
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = cy
	goto b
ay:
	H = 0
	goto b
az:
	base.MemoryFill(m, X, int32(0), j)
	goto aA
y:
	cL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aW = cL
	goto z
B:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	dp = int64(*(*uint16)(unsafe.Add(a, uint32(aX)+16)))
	bn = int64(1) << (uint(dp) % 64)
	r = aX
	I = base.B2i32(bn&1125899907104772 == 0)
	K = bn
	goto C
D:
	aY = cN
	goto E
F:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(z == 1) != 0 {
		goto aB
	}
aC:
	cQ = m.G1
	if cQ != 0 {
		goto aD
	}
	dq = int64(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	bo = int64(1) << (uint(dq) % 64)
aE:
	L = bo
	goto G
aB:
	m.StepsLeft = e - 1
	Fn1755(m, r, 0)
	a = m.M
	e = m.StepsLeft
	aZ = 1
	cP = m.G1
	if cP == aZ {
		ac = b
		ad = i
		ae = r
		af = I
		az = y
		aj = K
		ag = aZ
		goto e
	}
	goto aC
aD:
	bo = K
	goto aE
H:
	Z = r
	goto I
J:
	if Z != 0 {
		goto a
	}
	if L&6148914691236517205 == 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr - 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cT == 0 {
		goto aF
	}
	bu = y
aG:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if L&1347440720 != 0 {
		goto aH
	}
	J = t
	v = g
	ab = base.B2i32(t&8 == 0)
	aw = bu
	goto K
aF:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if aa&36 != 0 {
		goto aI
	}
	if aa&8 != 0 {
		goto aJ
	}
	if aa&18 == 0 {
		w = ah
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cU == 0 {
		w = ah
		goto f
	}
	cV = m.G0
	a0 = 16
	s = cV - a0
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	m.StepsLeft = e - 1
	cZ = Fn1757(m, cW, s+8, cX, cY)
	a = m.M
	e = m.StepsLeft
	dt = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + a0
	p = dt
j:
	if p != int64(-9223372036854775807-1) {
		goto aK
	}
aL:
	if !(0 <= n) {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = n & 9223372036854775807
		goto a
	}
k:
	c0 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(c0)
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(P-4503599627370496) <= 18437736874454810624 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(P)
	al = float64(0)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = al
	bu = al
	goto aG
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n - O
	goto a
l:
	if 0 <= n {
		O = N
		goto c
	}
	if 1-N < -9223372036854775807-n {
		goto k
	}
	O = N
	goto c
f:
	if n <= 0 {
		O = w
		goto c
	}
	if uint64(0-w) <= uint64(n^9223372036854775807) {
		O = w
		goto c
	}
	goto k
aK:
	if 0 < p {
		N = p
		goto l
	}
	w = p
	goto f
aI:
	ds = *(*int64)(unsafe.Add(a, uint32(k)))
	p = ds
	goto j
aJ:
	ak = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(ak, float64(-9.223372036854775e+18)) != 0 {
		goto aL
	}
	if base.F64_gt(ak, float64(9.223372036854775e+18)) != 0 {
		N = 9223372036854775807
		goto l
	}
	p = base.I64_trunc_sat_f64_s(ak)
	goto j
aM:
	bp = base.I64_rem_s(P, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(P - bp)
	al = base.F64_convert_i64_s(bp)
	goto aN
aH:
	if t&36 != 0 {
		goto aO
	}
	if t&8 != 0 {
		goto aP
	}
	bq = 0
	if t&18 == 0 {
		x = bq
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c1 == 0 {
		x = bq
		goto g
	}
	c2 = m.G0
	a1 = 16
	u = c2 - a1
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	m.StepsLeft = e - 1
	c6 = Fn1757(m, c3, u+8, c4, c5)
	a = m.M
	e = m.StepsLeft
	dv = *(*int64)(unsafe.Add(a, uint32(u)+8))
	m.G0 = u + a1
	Q = dv
m:
	if Q == int64(-9223372036854775807-1) {
		goto n
	}
	x = Q
g:
	R = 0 - x
	c7 = m.G0
	d = c7 - 32
	if uint64(R-4503599627370496) <= 18437736874454810624 {
		goto aQ
	}
	ar = base.F64_convert_i64_s(R)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ar
	as = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = as
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(as, ar)
	a8 = base.F64_gt(base.F64_abs(as), base.F64_abs(ar))
	if a8 != 0 {
		goto aR
	}
	a9 = d + 24
aS:
	dJ = *(*float64)(unsafe.Add(a, uint32(a9)))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a8 != 0 {
		goto aT
	}
	ba = d + 16
aU:
	dL = *(*float64)(unsafe.Add(a, uint32(ba)))
	dM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dK, base.F64_add(dL, base.F64_sub(dJ, dM)))
	dN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dN
aV:
	bs = x
aW:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if c8 == 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bt = dw - bs
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	d3 = *(*float64)(unsafe.Add(a, uint32(b)))
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_sub(base.F64_add(d3, d4), base.F64_convert_i64_s(bt)), float64(5.421010862427522e-20))), float64(0.5)) == 0 {
		goto a
	}
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(c9)
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4890909195324358640
	at = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = at
	bv = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(at, bv)
	bb = base.F64_gt(base.F64_abs(at), base.F64_abs(bv))
	if bb != 0 {
		goto aX
	}
	bc = c + 24
aY:
	dO = *(*float64)(unsafe.Add(a, uint32(bc)))
	dP = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bb != 0 {
		goto aZ
	}
	bd = c + 16
a0:
	dQ = *(*float64)(unsafe.Add(a, uint32(bd)))
	dR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dP, base.F64_add(dQ, base.F64_sub(dO, dR)))
	dS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4670232263827390464
	au = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = au
	bw = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(au, bw)
	be = base.F64_gt(base.F64_abs(au), base.F64_abs(bw))
	if be != 0 {
		goto a1
	}
	bf = c + 24
a2:
	dT = *(*float64)(unsafe.Add(a, uint32(bf)))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if be != 0 {
		goto a3
	}
	bg = c + 16
a4:
	dV = *(*float64)(unsafe.Add(a, uint32(bg)))
	dW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dU, base.F64_add(dV, base.F64_sub(dT, dW)))
	dX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dX
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	av = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = av
	bx = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(av, bx)
	bh = base.F64_gt(base.F64_abs(av), base.F64_abs(bx))
	if bh != 0 {
		goto a5
	}
	bi = c + 24
a6:
	dY = *(*float64)(unsafe.Add(a, uint32(bi)))
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bh != 0 {
		goto a7
	}
	bj = c + 16
a8:
	d0 = *(*float64)(unsafe.Add(a, uint32(bj)))
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dZ, base.F64_add(d0, base.F64_sub(dY, d1)))
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = d2
	bs = int64(-9223372036854775807 - 1)
	goto aW
aO:
	du = *(*int64)(unsafe.Add(a, uint32(g)))
	Q = du
	goto m
aP:
	am = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(am, float64(-9.223372036854775e+18)) != 0 {
		goto n
	}
	if base.F64_gt(am, float64(9.223372036854775e+18)) != 0 {
		x = 9223372036854775807
		goto g
	}
	Q = base.I64_trunc_sat_f64_s(am)
	goto m
aQ:
	br = base.I64_rem_s(R, int64(16384))
	an = base.F64_convert_i64_s(R - br)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = an
	ao = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ao
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(ao, an)
	a2 = base.F64_gt(base.F64_abs(ao), base.F64_abs(an))
	if a2 != 0 {
		goto a9
	}
	a3 = d + 24
ba:
	dz = *(*float64)(unsafe.Add(a, uint32(a3)))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a2 != 0 {
		goto bb
	}
	a4 = d + 16
bc:
	dB = *(*float64)(unsafe.Add(a, uint32(a4)))
	dC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dA, base.F64_add(dB, base.F64_sub(dz, dC)))
	dD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dD
	ap = base.F64_convert_i64_s(br)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ap
	aq = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(aq, ap)
	a5 = base.F64_gt(base.F64_abs(aq), base.F64_abs(ap))
	if a5 != 0 {
		goto bd
	}
	a6 = d + 24
be:
	dE = *(*float64)(unsafe.Add(a, uint32(a6)))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if a5 != 0 {
		goto bf
	}
	a7 = d + 16
bg:
	dG = *(*float64)(unsafe.Add(a, uint32(a7)))
	dH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(dF, base.F64_add(dG, base.F64_sub(dE, dH)))
	dI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = dI
	goto aV
a9:
	a3 = d + 16
	goto ba
bb:
	a4 = d + 24
	goto bc
bd:
	a6 = d + 16
	goto be
bf:
	a7 = d + 24
	goto bg
aR:
	a9 = d + 16
	goto aS
aT:
	ba = d + 24
	goto aU
aX:
	bc = c + 16
	goto aY
aZ:
	bd = c + 24
	goto a0
a1:
	bf = c + 16
	goto a2
a3:
	bg = c + 24
	goto a4
a5:
	bi = c + 16
	goto a6
a7:
	bj = c + 24
	goto a8
L:
	if ab == 0 {
		goto bh
	}
	if J&36 != 0 {
		goto bi
	}
	if J&18 == 0 {
		S = float64(0)
		goto d
	}
	goto M
bh:
	d5 = *(*float64)(unsafe.Add(a, uint32(v)))
	S = d5
	goto d
bi:
	dx = *(*int64)(unsafe.Add(a, uint32(v)))
	S = base.F64_convert_i64_s(dx)
	goto d
N:
	m.StepsLeft = e - 1
	d6 = Fn1595(m, v)
	a = m.M
	e = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		ac = b
		ad = J
		ae = v
		af = ab
		az = aw
		aj = L
		ag = 2
		goto e
	}
	by = d6
	goto O
P:
	ax = base.F64_neg(S)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ay
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(ay, ax)
	bk = base.F64_gt(base.F64_abs(ay), base.F64_abs(ax))
	if bk != 0 {
		goto bj
	}
	bl = c + 24
bk:
	d7 = *(*float64)(unsafe.Add(a, uint32(bl)))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bk != 0 {
		goto bl
	}
	bm = c + 16
bm:
	d9 = *(*float64)(unsafe.Add(a, uint32(bm)))
	ea = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(d8, base.F64_add(d9, base.F64_sub(d7, ea)))
	eb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eb
	goto a
bj:
	bl = c + 16
	goto bk
bl:
	bm = c + 24
	goto bm
Q:
	m.G0 = c + 32
	goto R
}
func Fn2702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cF, cG, cH, cI, cJ, w, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, a2, e, H, a3, I, bO, a4, a5, a6, a7, cU, cV, cW, cX, cY int32
	var cZ, c0, f, c1, c2, bP, aq, c, c3, c4, ar, c5, bQ, bR, c6, c7 int32
	var bS, c8, g, c9, d, u, da, db, X, O, P, dc, dd, J, Y, de int32
	var df, Q, dg, z, a8, bT, a9, D, R, i, as, dh, Z, bU, di, dj int32
	var bV, ba, bb, dk, bc, dl, dm, bW, aa, h, dn, bX, at, K, do, au int32
	var av, dp, bY, bZ, dq, bd, be, bf, bg, dr, b0, ds, dt, b1, aw, ax int32
	var v, du, dv, ay, az, E, dw, dx, dy, F, dz, dA, aA, b2, dB, b3 int32
	var dC, dD, dE, dF, ab, dG, b4, dH, aB, dI, dJ, dK, b5, bh, aC, dL int32
	var dM, ac, aD, ad, dN, dO, dP, aE, dQ, dR, dS, dT, dU, dV, aF, aG int32
	var aH, aI, aJ, aK, dW, dX, dY, b6, bi, ae, G, A, B, C, dZ, d0 int32
	var af, d1, t, d2, d3, aL, d4, aM, d5, b7, aN, d6, bj, S, b8, b9 int32
	var ca, cb, bk, cc, cd, ce, bl, cf, cg, d7, ag, ch, d8, aO, bm, d9 int32
	var ea, eb, aP, ec, ci, cj, ah, ai, L, ed, aQ, ee, bn, x, ef, ck int32
	var eg, aR, eh, aS, ei, cl, aT, ej, bo, T, cm, cn, co, cp, bp, cq int32
	var cr, cs, bq, ct, cu, ek, aj, cv, br, cw, ak, al, am, bs, el, em int32
	var en, an, eo, aU, aV, aW, ao, ep, eq, cx, bt, bu, bv, aX, er, cy int32
	var cz, es, et, cA, aY, U, bw, V, eu, bx, ev, aZ, W, ew, ex, a0 int32
	var ey, ez, eA, by, eB, eC, eD, eE, eF, cB, cC, cD, bz, eG, eH, a1 int32
	var eI, eJ, bA, bB, bC, ap, bD, bE, bF, eK, eL, eM, eN, j, k, l int32
	var n, o, p, q, r, s, eO, eP, eQ, eR, eS, eT, y, eU, eV, eW int32
	var eX, eY, bG, eZ, e0, bH, e1, e2, bI, e3, cE, e4, bJ int64
	var bK, bL, bM, bN float64
	_, _ = eC, eE
	N = 0
	cF = m.G1
	if cF == 2 {
		goto w
	}
	a2 = l0
	e = l1
	H = l2
	a3 = l3
	I = l4
	bO = N
	a4 = N
	a5 = N
	a6 = N
	a7 = N
x:
	cU = m.G1
	if cU == 2 {
		goto y
	}
	f = N
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	aq = a3
	c = bO
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	ar = a2
D:
	c5 = m.G1
	bQ = 0
	if base.B2i32(c5 == bQ)|base.B2i32(f == bQ) != 0 {
		goto E
	}
	bS = ar
F:
	c8 = m.G1
	if c8 == 0 {
		goto d
	}
	g = bS
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	a9 = aq
	D = a4
	R = a5
	i = a6
	as = a7
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	ba = a9
	bb = as
K:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bW = ba
M:
	aa = bW
	h = bb
i:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	at = aa
	K = I
O:
	do = m.G1
	if do == 0 {
		goto P
	}
	bf = at
	bg = D
Q:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
	b1 = R
S:
	aw = bf
	ax = bg
	v = b1
j:
	du = m.G1
	if du == 0 {
		goto T
	}
	ay = aw
	az = K
	E = ax
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	F = az
W:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto X
	}
	aA = base.B2i32(F != 25)
Y:
	if aA != 0 {
		goto Z
	}
	b2 = 1
aa:
	if b2 != 0 {
		goto ab
	}
ac:
	dE = m.G1
	if dE == 0 {
		goto ad
	}
	ab = aA
ae:
	dG = m.G1
	if dG == 0 {
		goto af
	}
ag:
	dH = m.G1
	if dH == 0 {
		goto ah
	}
	aB = ab
ai:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	b5 = F
ak:
	bh = aB
	aC = b5
al:
	dL = m.G1
	if dL == 0 {
		goto am
	}
	ac = bh
	aD = aC
	ad = E
an:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
	aE = aD
ap:
	dQ = m.G1
	if dQ == 0 {
		goto aq
	}
	aF = g
	aG = ac
	aH = aE
	aI = ad
	aJ = v
	aK = i
ar:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
	b6 = aH
at:
	bi = aF
	ae = aG
	G = b6
	A = aI
	B = aJ
	C = aK
n:
	dZ = m.G1
	if dZ == 0 {
		goto au
	}
	af = bi
av:
	d1 = m.G1
	if d1 == 0 {
		goto aw
	}
	aO = af
	bm = ae
ax:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
	aP = G
az:
	ec = m.G1
	if ec == 0 {
		goto aA
	}
	cj = aP
aB:
	ah = aO
	ai = bm
	L = cj
k:
	ed = m.G1
	if ed == 0 {
		goto aC
	}
	ak = ah
	al = e
	am = ai
	bs = L
aD:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 9) != 0 {
		goto aE
	}
	an = bs
aF:
	eo = m.G1
	if eo == 0 {
		goto aG
	}
	aU = ak
	aV = al
	aW = am
	ao = an
o:
	ep = m.G1
	if ep == 0 {
		goto aH
	}
	cx = ao
aI:
	bt = aU
	bu = aV
	bv = aW
	aX = cx
aJ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 10) != 0 {
		goto aK
	}
aL:
	et = m.G1
	if et != 0 {
		goto aM
	}
	cA = 0
aN:
	aY = bt
	U = bu
	bw = bv
	V = cA
p:
	eu = m.G1
	if eu == 0 {
		goto aO
	}
	aZ = aY
	W = bw
aP:
	ew = m.G1
	if ew == 0 {
		goto aQ
	}
	a0 = aZ
aR:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 11) != 0 {
		goto aS
	}
	by = U
aT:
	eB = m.G1
	if eB == 0 {
		goto aU
	}
	cC = a0
aV:
	cD = cC
	bz = by
aW:
	eG = m.G1
	if eG == 0 {
		goto aX
	}
	a1 = cD
aY:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
a0:
	bA = a1
	bB = bz
	bC = W
	ap = V
	bD = A
	bE = B
	bF = C
q:
	eK = m.G1
	if eK|ap == 0 {
		goto d
	}
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 13) != 0 {
		goto a1
	}
d:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
a3:
	m.StepsLeft = b
	return
w:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 40
	cJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = cK
	e = cT
	H = cL
	a3 = cM
	I = cN
	bO = cO
	a4 = cP
	a5 = cQ
	a6 = cR
	a7 = cS
	goto x
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = s
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = r
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 40
	m.StepsLeft = b
	return
y:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f = c0
	goto z
A:
	c2 = m.G0
	bP = c2 - 112
	m.G0 = bP
	aq = base.B2i32(a3 == 3)
	c = bP
	goto B
C:
	if aq != 0 {
		g = a2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = c4
	goto D
E:
	bR = 1
	m.StepsLeft = b - 1
	c6 = Fn1648(m, ar, 16970836, -1, bR, -1)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bR {
		j = ar
		k = e
		l = aq
		n = I
		o = a4
		p = a5
		q = a6
		r = a7
		s = 0
		goto a
	}
	bS = c6
	goto F
H:
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if u&36 != 0 {
		goto a4
	}
	if u&8 != 0 {
		goto a5
	}
	if u&18 == 0 {
		goto a6
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if da == 0 {
		O = u
		P = u
		goto l
	}
	m.StepsLeft = b - 1
	eY = Fn1594(m, d)
	a = m.M
	b = m.StepsLeft
	db = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bG = eY
	X = db
r:
	if bG < 0 {
		J = X
		goto c
	}
	O = X & 65535
	P = X
l:
	if O&36 != 0 {
		goto a7
	}
	if O&8 != 0 {
		goto a8
	}
	if O&18 == 0 {
		J = P
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc == 0 {
		J = P
		goto c
	}
	m.StepsLeft = b - 1
	e0 = Fn1594(m, d)
	a = m.M
	b = m.StepsLeft
	bH = e0
s:
	if 2147483646 < bH {
		goto a9
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	J = dd
c:
	if J&36 != 0 {
		goto ba
	}
	Y = J & 65535
	if Y&8 != 0 {
		goto bb
	}
	if Y&18 == 0 {
		Q = Y
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if de == 0 {
		Q = Y
		goto m
	}
	m.StepsLeft = b - 1
	e2 = Fn1594(m, d)
	a = m.M
	b = m.StepsLeft
	bI = e2
t:
	if bI < 0 {
		goto bc
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	Q = df
m:
	if Q&36 != 0 {
		goto bd
	}
	if Q&8 != 0 {
		goto be
	}
	cE = 0
	if Q&18 == 0 {
		bJ = cE
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dg == 0 {
		bJ = cE
		goto u
	}
	m.StepsLeft = b - 1
	e4 = Fn1594(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = e4
u:
	z = base.I32_wrap_i64(bJ)
b:
	a8 = 0
	base.MemoryFill(m, c+44, a8, int32(68))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a9 = a8
	D = bT
	R = 0
	i = z
	as = base.B2i32(bT == a8)
	goto I
a4:
	eX = *(*int64)(unsafe.Add(a, uint32(d)))
	bG = eX
	X = u
	goto r
a5:
	bK = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bK, float64(-9.223372036854775e+18)) != 0 {
		goto bf
	}
	if base.F64_gt(bK, float64(9.223372036854775e+18)) != 0 {
		goto bg
	}
	bG = base.I64_trunc_sat_f64_s(bK)
	X = u
	goto r
bf:
	J = u
	goto c
bg:
	O = u
	P = u
	goto l
a6:
	O = u
	P = u
	goto l
a7:
	eZ = *(*int64)(unsafe.Add(a, uint32(d)))
	bH = eZ
	goto s
a8:
	bL = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bL, float64(-9.223372036854775e+18)) != 0 {
		J = P
		goto c
	}
	if base.F64_gt(bL, float64(9.223372036854775e+18)) == 0 {
		bH = base.I64_trunc_sat_f64_s(bL)
		goto s
	}
	z = 2147483647
	goto b
a9:
	z = 2147483647
	goto b
ba:
	e1 = *(*int64)(unsafe.Add(a, uint32(d)))
	bI = e1
	goto t
bb:
	bM = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bM, float64(-9.223372036854775e+18)) != 0 {
		goto bh
	}
	if base.F64_gt(bM, float64(9.223372036854775e+18)) != 0 {
		Q = Y
		goto m
	}
	bI = base.I64_trunc_sat_f64_s(bM)
	goto t
bh:
	z = -1
	goto b
bc:
	z = -1
	goto b
bd:
	e3 = *(*int64)(unsafe.Add(a, uint32(d)))
	z = base.I32_wrap_i64(e3)
	goto b
be:
	bN = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bN, float64(-9.223372036854775e+18)) != 0 {
		goto bi
	}
	if base.F64_gt(bN, float64(9.223372036854775e+18)) != 0 {
		goto bj
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
	goto b
bi:
	z = 0
	goto b
bj:
	z = -1
	goto b
J:
	if as != 0 {
		aa = a9
		h = as
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	bU = 514
	if Z&bU != bU {
		goto bk
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	if di == 1 {
		dj = *(*int32)(unsafe.Add(a, uint32(D)+8))
		aa = dj
		h = Z
		goto i
	}
bk:
	bV = 0
	if Z&1 != 0 {
		aa = bV
		h = Z
		goto i
	}
	ba = bV
	bb = Z
	goto K
L:
	bc = 1
	m.StepsLeft = b - 1
	dl = Fn1596(m, D, bc)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bc {
		j = g
		k = e
		l = ba
		n = I
		o = D
		p = R
		q = i
		r = bb
		s = bc
		goto a
	}
	bW = dl
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	bX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	at = base.B2i32(bX == 0)
	K = bX
	goto O
P:
	if at != 0 {
		aw = at
		ax = D
		v = R
		goto j
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	av = 514
	dp = base.B2i32(au&av != av)
	if au&av != av {
		bd = dp
		goto v
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	bZ = base.B2i32(bY != 1)
	if bY != 1 {
		bd = bZ
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aw = au
	ax = bZ
	v = dq
	goto j
v:
	be = au & 1
	if be != 0 {
		aw = be
		ax = bd
		v = R
		goto j
	}
	bf = be
	bg = bd
	goto Q
R:
	b0 = 1
	m.StepsLeft = b - 1
	ds = Fn1596(m, K, b0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b0 {
		j = g
		k = e
		l = bf
		n = K
		o = bg
		p = R
		q = i
		r = h
		s = 2
		goto a
	}
	b1 = ds
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	dv = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ay = c + 60
	az = c - -64
	E = dv
	goto U
V:
	m.StepsLeft = b - 1
	dx = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, ay, az)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = g
		k = e
		l = ay
		n = az
		o = E
		p = v
		q = i
		r = h
		s = 3
		goto a
	}
	F = dx
	goto W
X:
	aA = ay
	goto Y
Z:
	b2 = dz
	goto aa
ab:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto bl
	}
bm:
	dD = m.G1
	if dD == 0 {
		goto d
	}
	goto ac
bl:
	b3 = 1
	m.StepsLeft = b - 1
	Fn1719(m, H, 17010062, -1, b3, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == b3 {
		j = g
		k = e
		l = aA
		n = F
		o = E
		p = v
		q = i
		r = h
		s = 4
		goto a
	}
	goto bm
ad:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ab = base.B2i32(dF == 0)
	goto ae
af:
	if ab != 0 {
		bA = g
		bB = e
		bC = ab
		ap = F
		bD = E
		bE = v
		bF = i
		goto q
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b4
	goto ag
ah:
	if F != 0 {
		bh = ab
		aC = F
		goto al
	}
	aB = c + 68
	goto ai
aj:
	m.StepsLeft = b - 1
	dJ = Fn2919(m, g, e, i, aB)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = g
		k = e
		l = aB
		n = F
		o = E
		p = v
		q = i
		r = h
		s = 5
		goto a
	}
	b5 = dJ
	goto ak
am:
	if aC != 0 {
		bi = g
		ae = bh
		G = aC
		A = E
		B = v
		C = i
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+88))
	ac = c + 40
	aD = c + 36
	ad = dM
	goto an
ao:
	m.StepsLeft = b - 1
	dO = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, ac, aD)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = g
		k = e
		l = ac
		n = aD
		o = ad
		p = v
		q = i
		r = h
		s = 6
		goto a
	}
	aE = dO
	goto ap
aq:
	if aE != 0 {
		bi = g
		ae = ac
		G = aE
		A = ad
		B = v
		C = i
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+92))
	aF = dV
	aG = dR
	aH = dS
	aI = dT
	aJ = dU
	aK = c + 44
	goto ar
as:
	m.StepsLeft = b - 1
	dX = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, aG, aH, aI, aJ, aK, 1205)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		j = aF
		k = e
		l = aG
		n = aH
		o = aI
		p = aJ
		q = aK
		r = h
		s = 7
		goto a
	}
	b6 = dX
	goto at
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	af = base.B2i32(d0 == 0)
	goto av
aw:
	if af != 0 {
		ah = af
		ai = ae
		L = G
		goto k
	}
	if G != 0 {
		ah = af
		ai = ae
		L = G
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d2 = base.B2i32(t == 0)
	if t == 0 {
		ah = d2
		ai = t
		L = G
		goto k
	}
	if t&3 == 0 {
		S = t
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if d3 == 0 {
		goto bn
	}
	aL = t + 1
	if aL&3 == 0 {
		S = aL
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if d4 == 0 {
		ag = aL
		goto f
	}
	aM = t + 2
	if aM&3 == 0 {
		S = aM
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if d5 == 0 {
		ag = aM
		goto f
	}
	b7 = 3
	aN = t + b7
	if aN&b7 == 0 {
		S = aN
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if d6 == 0 {
		ag = aN
		goto f
	}
	bj = t + 4
	if bj&3 != 0 {
		ag = bj
		goto f
	}
	S = bj
e:
	b8 = S - 5
	b9 = S - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 4
	cb = b8 + ca
	bk = b9 + ca
	cc = *(*int32)(unsafe.Add(a, uint32(bk)))
	cd = -2139062144
	if (16843008-cc|cc)&cd == cd {
		b8 = cb
		b9 = bk
		goto bo
	}
	ce = cb
	bl = bk
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 1
	cg = ce + cf
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if d7 != 0 {
		ce = cg
		bl = bl + cf
		goto bp
	}
	ag = cg
f:
	ch = ag - t
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d8
	aO = c + 16
	bm = t
	goto ax
bn:
	ch = 0
	goto bq
ay:
	m.StepsLeft = b - 1
	ea = Fn1608(m, 16810813, aO)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = aO
		k = e
		l = bm
		n = G
		o = A
		p = B
		q = C
		r = h
		s = 8
		goto a
	}
	aP = ea
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP
	if aP != 0 {
		goto br
	}
	ci = 7
bs:
	cj = ci
	goto aB
br:
	ci = 0
	goto bs
aC:
	if L != 0 {
		aU = ah
		aV = e
		aW = ai
		ao = L
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ee = base.B2i32(aQ == 0)
	if aQ == 0 {
		aU = ee
		aV = e
		aW = aQ
		ao = L
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	x = aQ + bn
	ef = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ck = ef - bn
	if ck < 0 {
		goto bt
	}
	br = ck
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	ak = cw
	al = bn
	am = br
	bs = x
	goto aD
bt:
	if x&3 == 0 {
		T = x
		goto g
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if eg == 0 {
		goto bv
	}
	aR = x + 1
	if aR&3 == 0 {
		T = aR
		goto g
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eh == 0 {
		aj = aR
		goto h
	}
	aS = x + 2
	if aS&3 == 0 {
		T = aS
		goto g
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ei == 0 {
		aj = aS
		goto h
	}
	cl = 3
	aT = x + cl
	if aT&cl == 0 {
		T = aT
		goto g
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if ej == 0 {
		aj = aT
		goto h
	}
	bo = x + 4
	if bo&3 != 0 {
		aj = bo
		goto h
	}
	T = bo
g:
	cm = T - 5
	cn = T - 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 4
	cp = cm + co
	bp = cn + co
	cq = *(*int32)(unsafe.Add(a, uint32(bp)))
	cr = -2139062144
	if (16843008-cq|cq)&cr == cr {
		cm = cp
		cn = bp
		goto bw
	}
	cs = cp
	bq = bp
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	cu = cs + ct
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if ek != 0 {
		cs = cu
		bq = bq + ct
		goto bx
	}
	aj = cu
h:
	cv = aj - x
by:
	br = cv
	goto bu
bv:
	cv = 0
	goto by
aE:
	m.StepsLeft = b - 1
	em = Fn1608(m, 16810813, c)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		j = ak
		k = al
		l = am
		n = bs
		o = A
		p = B
		q = C
		r = h
		s = 9
		goto a
	}
	an = em
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an
	if an != 0 {
		bt = ak
		bu = al
		bv = am
		aX = an
		goto aJ
	}
	aY = ak
	U = al
	bw = am
	V = 7
	goto p
aH:
	if ao != 0 {
		aY = aU
		U = aV
		bw = aW
		V = ao
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cx = eq
	goto aI
aK:
	cy = -1
	cz = 1
	m.StepsLeft = b - 1
	Fn1719(m, H, aX, cy, cz, cy)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == cz {
		j = bt
		k = bu
		l = bv
		n = aX
		o = A
		p = B
		q = C
		r = h
		s = 10
		goto a
	}
	goto aL
aM:
	cA = aX
	goto aN
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bx == 0 {
		bA = aY
		bB = U
		bC = bx
		ap = V
		bD = A
		bE = B
		bF = C
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, _consts[18]))
	aZ = base.B2i32(ev == 0)
	W = bx
	goto aP
aQ:
	if aZ != 0 {
		cD = aZ
		bz = U
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, _consts[20]))
	a0 = ex
	goto aR
aS:
	m.StepsLeft = b - 1
	ez = m.T0[a0].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		j = a0
		k = U
		l = W
		n = V
		o = A
		p = B
		q = C
		r = h
		s = 11
		goto a
	}
	by = ez
	goto aT
aU:
	eC = 18703064
	eD = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eD - by
	eE = 18703100
	eF = *(*int32)(unsafe.Add(a, _consts[22]))
	cB = eF - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = cB
	cC = cB
	goto aV
aX:
	eH = *(*int32)(unsafe.Add(a, _consts[19]))
	a1 = eH
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		j = a1
		k = bz
		l = W
		n = V
		o = A
		p = B
		q = C
		r = h
		s = 12
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn2921(m, H, ap)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = bA
		k = bB
		l = bC
		n = ap
		o = bD
		p = bE
		q = bF
		r = h
		s = 13
		goto a
	}
	goto d
a2:
	m.G0 = c + 112
	goto a3
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, el, em, en, eo, ep, k, eq, er, es, et, eu, ev, ew, ex, ey int32
	var e, b, f, b4, b5, b6, Q, R, b7, ez, eA, eB, eC, eD, eE, eF int32
	var y, eG, eH, b8, eI, eJ, ao, S, V, n, eK, eL, eM, aZ, a0, eN int32
	var b9, eO, eP, eQ, a1, ca, cb, cc, a2, cd, ce, ap, eR, a3, cf, aq int32
	var cg, a4, ar, as, eS, ch, eT, eU, eV, a5, a6, ci, cj, W, h, z int32
	var D, eW, eX, eY, eZ, o, p, a7, ck, cl, cm, a8, cn, X, co, at int32
	var cp, a9, cq, cr, ba, au, cs, ct, cu, cv, cw, cx, e0, cy, q, e1 int32
	var av, e2, r, e3, e4, e5, cz, cA, cB, bb, cC, e6, cD, bc, e7, e8 int32
	var e9, aw, cE, bd, cF, cG, cH, fa, fb, be, bf, bg, cI, cJ, fc, Y int32
	var fd, Z, fe, cK, ff, cL, bh, fg, g, cM, bi, cN, cO, cP, cQ, s int32
	var bj, cR, cS, cT, bk, cU, aa, cV, ax, cW, bl, cX, cY, bm, ay, cZ int32
	var c0, c1, c2, c3, fh, c4, fi, az, aA, c5, c6, i, bn, bo, fj, c7 int32
	var aB, c8, c9, t, bp, da, db, dc, bq, dd, ab, de, aC, df, br, dg int32
	var dh, bs, aD, di, dj, dk, dl, dm, dn, fk, do, u, fl, ac, aE, aF int32
	var dp, bt, dq, dr, ds, bu, bv, aG, bw, bx, fm, fn, fo, dt, du, by int32
	var bz, bA, fp, aH, fq, d, ad, ae, E, fr, fs, dv, dw, ft, fu, fv int32
	var af, A, dx, bB, dy, fw, fx, dz, fy, dA, fz, fA, dB, ag, dC, dD int32
	var bC, dE, dF, bD, fB, bE, dG, bF, aI, B, F, ah, fC, fD, dH, fE int32
	var fF, ai, aj, fG, dI, fH, fI, fJ, bG, fK, dJ, bH, fL, fM, fN, aJ int32
	var fO, fP, dK, bI, bJ, fQ, fR, aK, bK, aL, ak, aM, fS, dL, aN, al int32
	var fT, fU, aO, fV, fW, aP, fX, fY, fZ, bL, f0, f1, dM, f2, f3, dN int32
	var dO, dP, dQ, bM, f4, f5, aQ, f6, f7, dR, dS, f8, aR, bN, bO, f9 int32
	var bP, bQ, j, ga, v, bR, dT, dU, dV, bS, dW, am, dX, aS, dY, bT int32
	var dZ, d0, bU, aT, d1, d2, d3, d4, d5, d6, gb, d7, w, bV, bW, gc int32
	var gd, aU, ge, x, gf, gg, gh, d8, d9, ea, bX, eb, gi, ec, bY, gj int32
	var gk, gl, aV, ed, bZ, ee, ef, eg, gm, gn, b0, b1, b2, eh, ei, gp int32
	var an, gq, G, H, I, J, K, L, N, O, gr, gs, gt, gu, gv, gw int32
	var l, gx, gy, gz int32
	var gA, T, gB, gC, ej, b3, aW, aX, U, ek, aY, P int64
	_, _, _ = fx, f1, f2
	C = 0
	el = m.G1
	if el == 2 {
		goto t
	}
	e = l0
	b = l1
	f = l2
	b4 = C
	b5 = C
	b6 = C
	Q = C
	R = C
	b7 = C
	T = 0
u:
	ez = m.G1
	if ez == 2 {
		goto v
	}
	y = C
w:
	eG = m.G1
	if eG == 0 {
		goto x
	}
	ao = b4
	S = b5
	V = b6
	n = b7
y:
	eK = m.G1
	if eK == 0 {
		goto z
	}
	a0 = ao
A:
	eN = m.G1
	b9 = 0
	if base.B2i32(eN == b9)|base.B2i32(y == b9) != 0 {
		goto B
	}
C:
	eP = m.G1
	if eP == 0 {
		goto D
	}
	cb = a0
	cc = S
E:
	a2 = cb
	cd = cc
	ce = V
	ap = Q
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = m.G1
	if eR == 0 {
		goto G
	}
	a4 = a2
	ar = cd
	as = ce
H:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(y == 1) != 0 {
		goto I
	}
J:
	eU = m.G1
	if eU == 0 {
		goto K
	}
	ci = a4
	cj = ap
L:
	W = ci
	h = ar
	z = as
	D = cj
g:
	eW = m.G1
	if eW == 0 {
		goto M
	}
	Z = W
N:
	fe = m.G1
	if Z != 0 {
		goto O
	}
	cK = 1
P:
	if cK == 0 {
		aK = Z
		bK = h
		aL = z
		ak = D
		aM = R
		aY = T
		goto m
	}
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	bu = Z
	bv = h
	aG = z
	bw = D
	bx = R
	b3 = T
R:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(y == 2) != 0 {
		goto S
	}
T:
	fo = m.G1
	if fo == 0 {
		bV = e
		bW = f
		goto U
	}
	dt = bu
	du = bv
	by = aG
	bz = bw
	bA = bx
	aW = b3
V:
	fp = m.G1
	if fp == 0 {
		goto W
	}
	bF = dt
	aI = du
	B = by
	F = bz
	ah = bA
X:
	fC = m.G1
	if fC == 0 {
		goto Y
	}
	ai = bF
	aj = aI
	U = aW
Z:
	fG = m.G1
	if ai != 0 {
		goto aa
	}
	dI = 1
ab:
	if dI != 0 {
		goto ac
	}
	bH = ai
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(y == 4) != 0 {
		goto ae
	}
	aJ = aj
af:
	fO = m.G1
	if fO != 0 {
		goto ag
	}
	if aJ == 0 {
		aR = e
		bN = f
		bO = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(U)
	fP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dK = fP
ah:
	bI = aJ
	ek = U
	bJ = dK
ai:
	fQ = m.G1
	if fQ == 0 {
		goto aj
	}
	aK = bJ
	bK = bI
	aL = B
	ak = F
	aM = ah
	aY = ek
m:
	fS = m.G1
	if fS == 0 {
		goto ak
	}
	aN = e
	al = bK
al:
	fT = m.G1
	if fT == 0 {
		goto am
	}
	aO = aN
an:
	fV = m.G1
	if fV == 0 {
		goto ao
	}
	aP = aO
ap:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(y == 5) != 0 {
		goto aq
	}
	bL = aP
ar:
	f0 = m.G1
	if f0 == 0 {
		goto as
	}
	dO = bL
	dP = f
at:
	dQ = dO
	bM = dP
au:
	f4 = m.G1
	if f4 == 0 {
		goto av
	}
	aQ = dQ
aw:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(y == 6) != 0 {
		goto ax
	}
ay:
	dR = aQ
	dS = bM
az:
	f8 = m.G1
	if f8 == 0 {
		goto aA
	}
	aR = dR
	bN = dS
	bO = ak
n:
	f9 = m.G1
	if f9 == 0 {
		goto aB
	}
aC:
	bP = aR
	bQ = bN
	j = bO
o:
	ga = m.G1
	if ga == 0 {
		goto aD
	}
aE:
	bV = bP
	bW = bQ
U:
	gc = m.G1
	if gc == 0 {
		goto aF
	}
e:
	gq = m.G1
	if gq == 0 {
		goto aG
	}
aH:
	m.StepsLeft = c
	return
t:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 44
	ep = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	er = *(*int32)(unsafe.Add(a, uint32(k)+8))
	es = *(*int32)(unsafe.Add(a, uint32(k)+12))
	et = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ex = *(*int32)(unsafe.Add(a, uint32(k)+32))
	gA = *(*int64)(unsafe.Add(a, uint32(k)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = eq
	b = ey
	f = er
	b4 = es
	b5 = et
	b6 = eu
	Q = ev
	R = ew
	b7 = ex
	T = gA
	goto u
f:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = O
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = P
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 44
	m.StepsLeft = c
	return
v:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	y = eF
	goto w
x:
	eH = m.G0
	b8 = eH - 16
	m.G0 = b8
	eI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = base.B2i32(eJ == 0)
	S = eI
	V = 1
	n = b8
	goto y
z:
	if ao != 0 {
		W = ao
		h = S
		z = V
		D = Q
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	aZ = base.B2i32(eM <= S)
	if aZ != 0 {
		a0 = aZ
		goto A
	}
	W = aZ
	h = S
	z = 0
	D = Q
	goto g
B:
	m.StepsLeft = c - 1
	Fn2820(m, e, b)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		G = e
		H = f
		I = a0
		J = S
		K = V
		L = Q
		N = R
		P = T
		O = 0
		goto f
	}
	goto C
D:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eQ != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if ca != 0 {
		cb = a1
		cc = ca
		goto E
	}
	W = a1
	h = 4
	z = V
	D = Q
	goto g
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	cf = base.B2i32(a3 < 5)
	aq = 4
	cg = base.B2i32(aq < a3)
	if aq < a3 {
		W = cg
		h = aq
		z = cf
		D = ap
		goto g
	}
	a4 = cg
	ar = aq
	as = cf
	goto H
I:
	m.StepsLeft = c - 1
	Fn2820(m, e, b)
	a = m.M
	c = m.StepsLeft
	ch = 1
	eT = m.G1
	if eT == ch {
		G = e
		H = f
		I = a4
		J = ar
		K = as
		L = ap
		N = R
		P = T
		O = ch
		goto f
	}
	goto J
K:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eV != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a5 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 != 0 {
		a2 = a5
		cd = ar
		ce = as
		ap = a6
		goto F
	}
	ci = a5
	cj = a6
	goto L
M:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if !(h < eX) {
		fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		Z = fd & 1
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	o = h + eZ
	p = n + 8
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= a7 {
		goto aI
	}
	ck = 255
	cl = a7 & ck
	cm = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	a8 = cm & ck
	if 0 <= cm {
		goto aJ
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	X = (cn&127 | cl<<14) & 2080895
	if 0 <= cn {
		goto aK
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	at = (a8<<14 | co&127) & 2080895
	if 0 <= co {
		goto aL
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	a9 = cp | X<<14
	cq = base.I32_extend8_s(cp)
	if 0 <= cq {
		goto aM
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	ba = cr&255 | at<<14
	au = at | X<<7
	if 0 <= cr {
		goto aN
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	ct = cs&255 | a9<<14
	if 0 <= cs {
		goto aO
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cw = cv&255 | ba<<14
	cx = ct & 2080895
	if 0 <= cv {
		goto aP
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	cy = 15
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cw<<8&532709120|(e0|cx<<(uint(cy)%32))) | base.I64_extend_i32_u(int32(uint32(cq)>>3)&cy|au<<4)<<32
	q = 9
a:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(q + h)
	gB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	gC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gB + gC
	e1 = m.G0
	av = e1 - 16
	m.G0 = av
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if e2 == 0 {
		goto aQ
	}
aR:
	m.G0 = av + 16
	goto e
aI:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(a7) & 255
	q = 1
	goto a
aJ:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cl<<7&16256 | a8)
	q = 2
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(X | a8<<7&16256)
	q = 3
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(at | X<<7)
	q = 4
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(a9|at<<7) | base.I64_extend_i32_u(int32(uint32(X)>>18))<<32
	q = 5
	goto a
aN:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ba|a9<<7&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>18))<<32
	q = 6
	goto a
aO:
	cu = 7
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(ct&-266354561|ba<<(uint(cu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>11))<<32
	q = cu
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cw&-266354561|cx<<7) | base.I64_extend_i32_u(int32(uint32(au)>>4))<<32
	q = 8
	goto a
aQ:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+68))
	if e4 == 1 {
		goto aS
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	aw = e9 + r
	cE = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bd = cE & 255
	if 0 <= cE {
		goto aT
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	cG = cF & 255
	if 0 <= cF {
		goto aU
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	if 0 <= cH {
		goto aV
	}
	m.StepsLeft = c - 1
	fa = Fn2821(m, aw, av+8)
	a = m.M
	c = m.StepsLeft
	fb = *(*int32)(unsafe.Add(a, uint32(av)+8))
	be = fa
	bf = fb & 2147483647
p:
	bg = bf
	cI = be + r
aW:
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(bg) >> (uint(cJ) % 32))
	fc = bg & cJ
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(fc)
	Y = cI
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(Y)
	goto aR
aS:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if cz < cB {
		goto aX
	}
	bb = cB
aY:
	if bb <= r {
		goto aZ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cA)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+r))))
	if e6 != 0 {
		goto a0
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(cD)
	bc = r + cD
	if bb <= bc {
		goto q
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+cC))))
	if e7 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	Y = r + 2
	goto h
aX:
	bb = cz
	goto aY
aZ:
	Y = r
	goto h
a0:
	Y = r
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Y = bc
	goto h
aT:
	bg = bd
	cI = r + 1
	goto aW
aU:
	be = 2
	bf = bd<<7&16256 | cG
	goto p
aV:
	be = 3
	bf = cG<<7&16256 | bd<<14&2080768 | cH
	goto p
O:
	cK = fe
	goto P
Q:
	if z != 0 {
		dt = Z
		du = h
		by = z
		bz = D
		bA = R
		aW = T
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cL)))
	fg = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	g = bh + fg
	cM = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bi = cM & 255
	if 0 <= cM {
		az = bi
		aA = g
		goto k
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	cO = cN & 255
	if 0 <= cN {
		goto a1
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= cP {
		goto a2
	}
	s = n + 8
	bj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= bj {
		goto a3
	}
	cR = 255
	cS = bj & cR
	cT = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	bk = cT & cR
	if 0 <= cT {
		goto a4
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	aa = (cU&127 | cS<<14) & 2080895
	if 0 <= cU {
		goto a5
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	ax = (bk<<14 | cV&127) & 2080895
	if 0 <= cV {
		goto a6
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bl = cW | aa<<14
	cX = base.I32_extend8_s(cW)
	if 0 <= cX {
		goto a7
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bm = cY&255 | ax<<14
	ay = ax | aa<<7
	if 0 <= cY {
		goto a8
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	c0 = cZ&255 | bl<<14
	if 0 <= cZ {
		goto a9
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	c2 = c1&255 | bm<<14
	c3 = c0 & 2080895
	if 0 <= c1 {
		goto ba
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	c4 = 15
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c2<<8&532709120|(fh|c3<<(uint(c4)%32))) | base.I64_extend_i32_u(int32(uint32(cX)>>3)&c4|ay<<4)<<32
b:
	fi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = fi & 2147483647
	aA = g
k:
	c5 = 0
	c6 = base.B2i32(az == h)
	if c6 == c5 {
		goto bb
	}
	dp = c6
	bt = h
	dq = c5
	dr = aA
	ds = bh
bc:
	ej = base.I64_extend_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	bu = dp
	bv = bt
	aG = dq
	bw = dr
	bx = ds
	b3 = ej
	goto R
a1:
	az = cO | bi<<7&16256
	aA = g
	goto k
a2:
	cQ = cO << 7 & 16256
	az = cP | (cQ | bi<<14&2080768)
	aA = cQ
	goto k
a3:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bj) & 255
	goto b
a4:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(cS<<7&16256 | bk)
	goto b
a5:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aa | bk<<7&16256)
	goto b
a6:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(ax | aa<<7)
	goto b
a7:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bl|ax<<7) | base.I64_extend_i32_u(int32(uint32(aa)>>18))<<32
	goto b
a8:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(bm|bl<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
	goto b
a9:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c0&-266354561|bm<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ay)>>11))<<32
	goto b
ba:
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c2&-266354561|c3<<7) | base.I64_extend_i32_u(int32(uint32(ay)>>4))<<32
	goto b
bb:
	i = h + bh
	bn = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bo = bn & 255
	fj = base.B2i32(0 <= bn)
	if 0 <= bn {
		ac = 1
		aE = bo
		aF = fj
		goto l
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	aB = c7 & 255
	if 0 <= c7 {
		goto bd
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= c8 {
		goto be
	}
	t = n + 8
	bp = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= bp {
		goto bf
	}
	da = 255
	db = bp & da
	dc = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bq = dc & da
	if 0 <= dc {
		goto bg
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	ab = (dd&127 | db<<14) & 2080895
	if 0 <= dd {
		goto bh
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	aC = (bq<<14 | de&127) & 2080895
	if 0 <= de {
		goto bi
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	br = df | ab<<14
	dg = base.I32_extend8_s(df)
	if 0 <= dg {
		goto bj
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	bs = dh&255 | aC<<14
	aD = aC | ab<<7
	if 0 <= dh {
		goto bk
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	dj = di&255 | br<<14
	if 0 <= di {
		goto bl
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	dm = dl&255 | bs<<14
	dn = dj & 2080895
	if 0 <= dl {
		goto bm
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	do = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dm<<8&532709120|(fk|dn<<(uint(do)%32))) | base.I64_extend_i32_u(int32(uint32(dg)>>3)&do|aD<<4)<<32
	u = 9
c:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = u
	aE = fl & 2147483647
	aF = aB
l:
	dp = ac
	bt = ac + h
	dq = aE
	dr = aF
	ds = i
	goto bc
bd:
	ac = 2
	aE = aB | bo<<7&16256
	aF = aB
	goto l
be:
	c9 = aB << 7 & 16256
	ac = 3
	aE = c9 | bo<<14&2080768 | c8
	aF = c9
	goto l
bf:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bp) & 255
	u = 1
	goto c
bg:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(db<<7&16256 | bq)
	u = 2
	goto c
bh:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(ab | bq<<7&16256)
	u = 3
	goto c
bi:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aC | ab<<7)
	u = 4
	goto c
bj:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(br|aC<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	u = 5
	goto c
bk:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bs|br<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
	u = 6
	goto c
bl:
	dk = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dj&-266354561|bs<<(uint(dk)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aD)>>11))<<32
	u = dk
	goto c
bm:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dm&-266354561|dn<<7) | base.I64_extend_i32_u(int32(uint32(aD)>>4))<<32
	u = 8
	goto c
S:
	m.StepsLeft = c - 1
	Fn2840(m, e, b, aG)
	a = m.M
	c = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		G = e
		H = f
		I = bu
		J = bv
		K = aG
		L = bw
		N = bx
		P = b3
		O = 2
		goto f
	}
	goto T
W:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	d = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = d
	if d == 0 {
		aK = aH
		bK = d
		aL = by
		ak = bz
		aM = bA
		aY = aW
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae == 0 {
		goto bn
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fr == 1 {
		goto bo
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	af = E + (ae ^ -1)
	A = fv + af<<1
	if A <= 127 {
		goto bp
	}
	if 16384 <= uint32(A) {
		goto bq
	}
	if af != 0 {
		goto br
	}
bs:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dA = d + fy
	fz = A & 127
	*(*uint8)(unsafe.Add(a, uint32(dA)+1)) = uint8(fz)
	fA = int32(uint32(A)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(fA)
	dB = 2
bt:
	ag = E + dB - 1
i:
	dC = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
bn:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dD
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dE = 40
	dF = d + dE
	bD = dF + ad
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	fB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = fB - ad - dE
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	if ad == dD {
		bP = e
		bQ = f
		j = bD
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = base.B2i32(uint32(dG) < uint32(ad))
	aI = dG
	B = ad
	F = bD
	ah = dF
	goto X
bo:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if fs == 0 {
		ag = E
		goto i
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(E+d))) = uint8(dv)
	dw = E + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ft != dv {
		fu = 0
		*(*uint8)(unsafe.Add(a, uint32(dw+d))) = uint8(fu)
		ag = E + 2
		goto i
	}
	ag = dw
	goto i
bp:
	*(*uint8)(unsafe.Add(a, uint32(ae+d))) = uint8(A)
	ag = E
	goto i
bq:
	if uint32(A) < 268435456 {
		goto bu
	}
	dx = 5
bv:
	if uint32(A) < 2097152 {
		goto bw
	}
	bB = dx
bx:
	if af != 0 {
		goto by
	}
bz:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	fx = Fn1999(m, d+fw, base.I64_extend_i32_u(A))
	a = m.M
	c = m.StepsLeft
	dB = bB
	goto bt
bu:
	dx = 4
	goto bv
bw:
	bB = 3
	goto bx
by:
	dy = ae + d
	base.MemoryCopy(m, dy+bB, dy+1, af)
	goto bz
br:
	dz = ae + d
	base.MemoryCopy(m, dz+2, dz+1, af)
	goto bs
Y:
	if bF == 0 {
		goto bA
	}
	if aI != 0 {
		goto bB
	}
	dH = 64
bC:
	aX = base.I64_extend_i32_s(dH)
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(aX) < uint64(base.I64_extend_i32_u(B)) {
		aX = aX << 1
		goto bD
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fF = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = fF
	aj = fE
	U = aX
	goto Z
bA:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bI = fD
	ek = aW
	bJ = 0
	goto ai
bB:
	dH = aI
	goto bC
aa:
	dI = fG
	goto ab
ac:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(y == 3) != 0 {
		goto bE
	}
	bG = ai
bF:
	fK = m.G1
	if bG != 0 {
		goto bG
	}
	dJ = 1
bH:
	if dJ == 0 {
		aR = e
		bN = f
		bO = F
		goto n
	}
	bH = bG
	goto ad
bE:
	m.StepsLeft = c - 1
	fI = Fn1587(m)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		G = e
		H = f
		I = ai
		J = aj
		K = B
		L = F
		N = ah
		P = U
		O = 3
		goto f
	}
	bG = fI
	goto bF
bG:
	dJ = fK
	goto bH
ae:
	m.StepsLeft = c - 1
	fM = Fn1591(m, aj, U)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		G = e
		H = f
		I = bH
		J = aj
		K = B
		L = F
		N = ah
		P = U
		O = 4
		goto f
	}
	aJ = fM
	goto af
ag:
	dK = bH
	goto ah
aj:
	if B != 0 {
		goto bI
	}
bJ:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B + fR
	bP = e
	bQ = f
	j = F
	goto o
bI:
	base.MemoryCopy(m, bJ+bI, ah, B)
	goto bJ
ak:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = base.B2i32(dL == 0)
	al = dL
	goto al
am:
	if aN != 0 {
		dR = aN
		dS = f
		goto az
	}
	fU = *(*int32)(unsafe.Add(a, _consts[18]))
	aO = base.B2i32(fU == 0)
	goto an
ao:
	if aO != 0 {
		dQ = aO
		bM = f
		goto au
	}
	fW = *(*int32)(unsafe.Add(a, _consts[20]))
	aP = fW
	goto ap
aq:
	m.StepsLeft = c - 1
	fY = m.T0[aP].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	c = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		G = aP
		H = f
		I = aK
		J = al
		K = aL
		L = ak
		N = aM
		P = aY
		O = 5
		goto f
	}
	bL = fY
	goto ar
as:
	f1 = 18703064
	dM = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = dM - bL
	f2 = 18703100
	f3 = *(*int32)(unsafe.Add(a, _consts[22]))
	dN = f3 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = dN
	dO = dN
	dP = dM
	goto at
av:
	f5 = *(*int32)(unsafe.Add(a, _consts[19]))
	aQ = f5
	goto aw
ax:
	m.StepsLeft = c - 1
	m.T0[aQ].(func(*base.Module, int32))(m, al)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		G = aQ
		H = bM
		I = aK
		J = al
		K = aL
		L = ak
		N = aM
		P = aY
		O = 6
		goto f
	}
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(aR)+44)) = 7
	goto aC
aD:
	v = b + 88
	bR = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= bR {
		goto bK
	}
	dT = 255
	dU = bR & dT
	dV = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bS = dV & dT
	if 0 <= dV {
		goto bL
	}
	dW = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	am = (dW&127 | dU<<14) & 2080895
	if 0 <= dW {
		goto bM
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	aS = (bS<<14 | dX&127) & 2080895
	if 0 <= dX {
		goto bN
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bT = dY | am<<14
	dZ = base.I32_extend8_s(dY)
	if 0 <= dZ {
		goto bO
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	bU = d0&255 | aS<<14
	aT = aS | am<<7
	if 0 <= d0 {
		goto bP
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	d2 = d1&255 | bT<<14
	if 0 <= d1 {
		goto bQ
	}
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	d5 = d4&255 | bU<<14
	d6 = d2 & 2080895
	if 0 <= d4 {
		goto bR
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	d7 = 15
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d5<<8&532709120|(gb|d6<<(uint(d7)%32))) | base.I64_extend_i32_u(int32(uint32(dZ)>>3)&d7|aT<<4)<<32
	w = 9
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(w)
	goto aE
bK:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bR) & 255
	w = 1
	goto d
bL:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(dU<<7&16256 | bS)
	w = 2
	goto d
bM:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(am | bS<<7&16256)
	w = 3
	goto d
bN:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(aS | am<<7)
	w = 4
	goto d
bO:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bT|aS<<7) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	w = 5
	goto d
bP:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(bU|bT<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>18))<<32
	w = 6
	goto d
bQ:
	d3 = 7
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d2&-266354561|bU<<(uint(d3)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aT)>>11))<<32
	w = d3
	goto d
bR:
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(d5&-266354561|d6<<7) | base.I64_extend_i32_u(int32(uint32(aT)>>4))<<32
	w = 8
	goto d
aF:
	if bW != 0 {
		goto bS
	}
bT:
	gd = m.G0
	aU = gd - 16
	m.G0 = aU
	ge = *(*int32)(unsafe.Add(a, uint32(bV)+44))
	if ge == 0 {
		goto bU
	}
bV:
	m.G0 = aU + 16
	goto e
bS:
	*(*int32)(unsafe.Add(a, uint32(bW))) = 1
	goto bT
bU:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(bV)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+68))
	if gg == 1 {
		goto bW
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	aV = gl + x
	ed = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bZ = ed & 255
	if 0 <= ed {
		goto bX
	}
	ee = int32(*(*int8)(unsafe.Add(a, uint32(aV)+1)))
	ef = ee & 255
	if 0 <= ee {
		goto bY
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aV)+2)))
	if 0 <= eg {
		goto bZ
	}
	m.StepsLeft = c - 1
	gm = Fn2821(m, aV, aU+8)
	a = m.M
	c = m.StepsLeft
	gn = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	b0 = gm
	b1 = gn & 2147483647
r:
	b2 = b1
	eh = b0 + x
b0:
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(b2) >> (uint(ei) % 32))
	gp = b2 & ei
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gp)
	an = eh
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(an)
	goto bV
bW:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if d8 < ea {
		goto b1
	}
	bX = ea
b2:
	if bX <= x {
		goto b3
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d9)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(eb+x))))
	if gi != 0 {
		goto b4
	}
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ec)
	bY = x + ec
	if bX <= bY {
		goto s
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bY+eb))))
	if gj != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	an = x + 2
	goto j
b1:
	bX = d8
	goto b2
b3:
	an = x
	goto j
b4:
	an = x
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	an = bY
	goto j
bX:
	b2 = bZ
	eh = x + 1
	goto b0
bY:
	b0 = 2
	b1 = bZ<<7&16256 | ef
	goto r
bZ:
	b0 = 3
	b1 = ef<<7&16256 | bZ<<14&2080768 | eg
	goto r
aG:
	m.G0 = n + 16
	goto aH
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bG, bH, bI, bJ, bK, r, bL, bM, bN, bO, bP, bQ, n, c, C int32
	var aJ, l, o, bR, bS, bT, bU, bV, bW, bX, d, bY, bZ, J, b0, b1 int32
	var K, b2, aK, al, b3, aL, b4, b5, b6, am, aM, aN, an, ao, b7, aO int32
	var b8, ap, aq, b9, aP, s, t, L, ca, cb, N, cc, cd, O, ce, cf int32
	var cg, ar, ch, ci, aQ, cj, ck, aR, aS, aT, aU, as, cl, cm, P, cn int32
	var co, aV, D, cp, aW, aX, u, v, Q, cq, cr, R, cs, ct, S, cu int32
	var cv, cw, at, cx, cy, aY, cz, cA, aZ, a0, a1, a2, au, cB, cC, T int32
	var cD, cE, a3, E, cF, a4, a5, w, x, U, cG, cH, V, cI, cJ, W int32
	var cK, cL, cM, av, cN, cO, a6, cP, cQ, a7, a8, a9, ba, aw, cR, cS int32
	var X, cT, cU, bb, F, cV, bc, bd, y, p, Y, cW, cX, Z, cY, cZ int32
	var aa, c0, c1, c2, ax, c3, c4, be, c5, c6, bf, bg, bh, bi, ay, c7 int32
	var c8, ab, c9, da, az, aA, db, bj, dc, ac, dd, bk, bl, z, bm, G int32
	var bn, bo, de, df, bp, bq, A, ad, q, dg, dh, ae, di, dj, af, dk int32
	var dl, dm, aB, dn, do, dp, dq, dr, br, bs, bt, ds, dt, ag, du, dv int32
	var aC, dw, bu, ah, bv, bw, bx, by, bz, bA, ai, aD, aE, aF, dx, bB int32
	var H, aG, dy, dz, aj, dA, dB, ak, dC, dD, dE, aH, dF, dG, dH, dI int32
	var dJ, bC, bD, bE, bF, dK, dL, aI, dM, dN, e, f, g, h, i, j int32
	var k, dO, dP, dQ, dR, dS, dT, B, dU, dV, dW int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ci, cj, cy, cz, cO, cP, c4, c5, do, dq, dG, dI
	I = 0
	bG = m.G1
	if bG == 2 {
		goto d
	}
	n = l0
	c = l1
	C = l2
	aJ = I
	l = I
	o = I
e:
	bR = m.G1
	if bR == 2 {
		goto f
	}
	d = I
g:
	bY = m.G1
	if bY == 0 {
		goto h
	}
	J = aJ
i:
	b0 = m.G1
	if b0 == 0 {
		goto j
	}
	K = J
k:
	b2 = m.G1
	if K != 0 {
		goto l
	}
	aK = 1
m:
	al = 0
	b3 = m.G1
	if base.B2i32(b3 == al)|base.B2i32(d == al) != 0 {
		goto n
	}
	aL = al
o:
	if aL != 0 {
		goto p
	}
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	an = C
	ao = K
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	ap = an
	aq = ao
c:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	s = n
	t = ap
	L = aq
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	N = L
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	O = N
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	ar = O
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	aS = ar
	aT = o
E:
	aU = aS
	as = aT
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	P = aU
H:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	aV = P
	D = as
K:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	u = s
	v = t
	Q = aV
M:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	R = Q
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	S = R
Q:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
	at = S
S:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	a0 = at
	a1 = D
U:
	a2 = a0
	au = a1
V:
	cB = m.G1
	if cB == 0 {
		goto W
	}
	T = a2
X:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	a3 = T
	E = au
aa:
	cF = m.G1
	if cF == 0 {
		goto ab
	}
	w = u
	x = v
	U = a3
ac:
	cG = m.G1
	if cG == 0 {
		goto ad
	}
	V = U
ae:
	cI = m.G1
	if cI == 0 {
		goto af
	}
	W = V
ag:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
	av = W
ai:
	cN = m.G1
	if cN == 0 {
		goto aj
	}
	a8 = av
	a9 = E
ak:
	ba = a8
	aw = a9
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	X = ba
an:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
ap:
	bb = X
	F = aw
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	y = w
	p = x
	Y = bb
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	Z = Y
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	aa = Z
aw:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 8) != 0 {
		goto ax
	}
	ax = aa
ay:
	c3 = m.G1
	if c3 == 0 {
		goto az
	}
	bg = ax
	bh = F
aA:
	bi = bg
	ay = bh
aB:
	c7 = m.G1
	if c7 == 0 {
		goto aC
	}
	ab = bi
aD:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
aF:
	az = ab
	aA = ay
aG:
	db = m.G1
	if db == 0 {
		goto aH
	}
	ac = y
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
	bk = ac
	bl = az
aK:
	z = bk
	bm = p
	G = bl
	bn = l
	bo = aA
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto aM
	}
	A = bm
	ad = bn
	q = bo
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	ae = ad
aP:
	di = m.G1
	if di == 0 {
		goto aQ
	}
	af = ae
aR:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 10) != 0 {
		goto aS
	}
	aB = af
aT:
	dn = m.G1
	if dn == 0 {
		goto aU
	}
	bs = aB
aV:
	bt = bs
aW:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
	ag = bt
aY:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 11) != 0 {
		goto aZ
	}
a0:
	aC = ag
a1:
	dw = m.G1
	if dw == 0 {
		goto a2
	}
	bx = z
	by = A
	bz = G
a3:
	bA = bx
	ai = by
	aD = bz
	aE = aC
	aF = q
a4:
	dx = m.G1
	if dx == 0 {
		goto a5
	}
	H = bA
	aG = c
a6:
	dy = m.G1
	if dy == 0 {
		goto a7
	}
	aj = aG
a8:
	dA = m.G1
	if dA == 0 {
		goto a9
	}
	ak = aj
ba:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 12) != 0 {
		goto bb
	}
	aH = ai
bc:
	dF = m.G1
	if dF == 0 {
		goto bd
	}
	bD = ak
be:
	bE = bD
	bF = aH
bf:
	dK = m.G1
	if dK == 0 {
		goto bg
	}
	aI = bE
bh:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 13) != 0 {
		goto bi
	}
b:
	m.StepsLeft = b
	return
d:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = bL
	c = bQ
	C = bM
	aJ = bN
	l = bO
	o = bP
	goto e
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = k
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	m.StepsLeft = b
	return
f:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	d = bX
	goto g
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	J = bZ
	goto i
j:
	if J != 0 {
		ap = C
		aq = J
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = base.B2i32(b1 < 5)
	goto k
l:
	aK = b2
	goto m
n:
	aL = aK
	goto o
p:
	m.StepsLeft = b - 1
	Fn2858(m, n, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		e = n
		f = c
		g = C
		h = K
		i = l
		j = o
		k = 0
		goto a
	}
	goto q
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = base.B2i32(aM < 2)
	if aM < 2 {
		ap = aN
		aq = am
		goto c
	}
	an = aN
	ao = am
	goto s
t:
	m.StepsLeft = b - 1
	Fn2869(m, n, c)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b8 = m.G1
	if b8 == aO {
		e = n
		f = c
		g = an
		h = ao
		i = l
		j = o
		k = aO
		goto a
	}
	goto u
v:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = c + 36
	t = aP
	L = base.B2i32(aP == 0)
	goto w
x:
	if L != 0 {
		aV = L
		D = o
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, _consts[18]))
	N = base.B2i32(cb == 0)
	goto y
z:
	if N != 0 {
		aU = N
		as = o
		goto F
	}
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	O = cd
	goto A
B:
	m.StepsLeft = b - 1
	cf = m.T0[O].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		e = s
		f = c
		g = t
		h = O
		i = l
		j = o
		k = 2
		goto a
	}
	ar = cf
	goto C
D:
	ci = 18703064
	aQ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aQ - ar
	cj = 18703100
	ck = *(*int32)(unsafe.Add(a, _consts[22]))
	aR = ck - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aR
	aS = aR
	aT = aQ
	goto E
G:
	cm = *(*int32)(unsafe.Add(a, _consts[19]))
	P = cm
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = s
		f = c
		g = t
		h = P
		i = l
		j = as
		k = 3
		goto a
	}
	goto J
L:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = c + 12
	v = aX
	Q = base.B2i32(aX == aW)
	goto M
N:
	if Q != 0 {
		a3 = Q
		E = D
		goto aa
	}
	cr = *(*int32)(unsafe.Add(a, _consts[18]))
	R = base.B2i32(cr == 0)
	goto O
P:
	if R != 0 {
		a2 = R
		au = D
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, _consts[20]))
	S = ct
	goto Q
R:
	m.StepsLeft = b - 1
	cv = m.T0[S].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		e = u
		f = c
		g = v
		h = S
		i = l
		j = D
		k = 4
		goto a
	}
	at = cv
	goto S
T:
	cy = 18703064
	aY = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aY - at
	cz = 18703100
	cA = *(*int32)(unsafe.Add(a, _consts[22]))
	aZ = cA - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = aZ
	a0 = aZ
	a1 = aY
	goto U
W:
	cC = *(*int32)(unsafe.Add(a, _consts[19]))
	T = cC
	goto X
Y:
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		e = u
		f = c
		g = v
		h = T
		i = l
		j = au
		k = 5
		goto a
	}
	goto Z
ab:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = c + 24
	x = a5
	U = base.B2i32(a5 == a4)
	goto ac
ad:
	if U != 0 {
		bb = U
		F = E
		goto aq
	}
	cH = *(*int32)(unsafe.Add(a, _consts[18]))
	V = base.B2i32(cH == 0)
	goto ae
af:
	if V != 0 {
		ba = V
		aw = E
		goto al
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[20]))
	W = cJ
	goto ag
ah:
	m.StepsLeft = b - 1
	cL = m.T0[W].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		e = w
		f = c
		g = x
		h = W
		i = l
		j = E
		k = 6
		goto a
	}
	av = cL
	goto ai
aj:
	cO = 18703064
	a6 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = a6 - av
	cP = 18703100
	cQ = *(*int32)(unsafe.Add(a, _consts[22]))
	a7 = cQ - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = a7
	a8 = a7
	a9 = a6
	goto ak
am:
	cS = *(*int32)(unsafe.Add(a, _consts[19]))
	X = cS
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		e = w
		f = c
		g = x
		h = X
		i = l
		j = aw
		k = 7
		goto a
	}
	goto ap
ar:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	y = c + 76
	p = bd
	Y = base.B2i32(bd == bc)
	goto as
at:
	if Y != 0 {
		az = Y
		aA = F
		goto aG
	}
	cX = *(*int32)(unsafe.Add(a, _consts[18]))
	Z = base.B2i32(cX == 0)
	goto au
av:
	if Z != 0 {
		bi = Z
		ay = F
		goto aB
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[20]))
	aa = cZ
	goto aw
ax:
	m.StepsLeft = b - 1
	c1 = m.T0[aa].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		e = y
		f = c
		g = p
		h = aa
		i = l
		j = F
		k = 8
		goto a
	}
	ax = c1
	goto ay
az:
	c4 = 18703064
	be = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = be - ax
	c5 = 18703100
	c6 = *(*int32)(unsafe.Add(a, _consts[22]))
	bf = c6 - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = bf
	bg = bf
	bh = be
	goto aA
aC:
	c8 = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = c8
	goto aD
aE:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		e = y
		f = c
		g = p
		h = ab
		i = l
		j = ay
		k = 9
		goto a
	}
	goto aF
aH:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ac = base.B2i32(dc <= bj)
	goto aI
aJ:
	if ac != 0 {
		bA = ac
		ai = p
		aD = az
		aE = l
		aF = aA
		goto a4
	}
	bk = 16
	bl = 0
	goto aK
aM:
	df = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bp = df + z
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	A = bp
	ad = base.B2i32(bq == 0)
	q = bq
	goto aN
aO:
	if ad != 0 {
		aC = ad
		goto a1
	}
	dh = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = base.B2i32(dh == 0)
	goto aP
aQ:
	if ae != 0 {
		bt = ae
		goto aW
	}
	dj = *(*int32)(unsafe.Add(a, _consts[20]))
	af = dj
	goto aR
aS:
	m.StepsLeft = b - 1
	dl = m.T0[af].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		e = z
		f = c
		g = A
		h = G
		i = af
		j = q
		k = 10
		goto a
	}
	aB = dl
	goto aT
aU:
	do = 18703064
	dp = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = dp - aB
	dq = 18703100
	dr = *(*int32)(unsafe.Add(a, _consts[22]))
	br = dr - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = br
	bs = br
	goto aV
aX:
	dt = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = dt
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		e = z
		f = c
		g = A
		h = G
		i = ag
		j = q
		k = 11
		goto a
	}
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	bu = z + 32
	ah = G + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bw = base.B2i32(ah < bv)
	if ah < bv {
		z = bu
		bm = bw
		G = ah
		bn = aC
		bo = q
		goto aL
	}
	bx = bu
	by = bw
	bz = ah
	goto a3
a5:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	H = bB
	aG = base.B2i32(bB == 0)
	goto a6
a7:
	if aG != 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, _consts[18]))
	aj = base.B2i32(dz == 0)
	goto a8
a9:
	if aj != 0 {
		bE = aj
		bF = ai
		goto bf
	}
	dB = *(*int32)(unsafe.Add(a, _consts[20]))
	ak = dB
	goto ba
bb:
	m.StepsLeft = b - 1
	dD = m.T0[ak].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		e = H
		f = ak
		g = ai
		h = aD
		i = aE
		j = aF
		k = 12
		goto a
	}
	aH = dD
	goto bc
bd:
	dG = 18703064
	dH = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = dH - aH
	dI = 18703100
	dJ = *(*int32)(unsafe.Add(a, _consts[22]))
	bC = dJ - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = bC
	bD = bC
	goto be
bg:
	dL = *(*int32)(unsafe.Add(a, _consts[19]))
	aI = dL
	goto bh
bi:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		e = H
		f = aI
		g = bF
		h = aD
		i = aE
		j = aF
		k = 13
		goto a
	}
	goto b
	goto b
}
func Fn3098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, es, et, eu, ev, ew, y, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, av, aQ, cp, cq, aw, ax, cr, ay, h, d, e, f, eJ int32
	var eK, eL, eM, eN, eO, eP, g, eQ, eR, bA, aR, eS, bB, cs, eT, eU int32
	var bC, az, C, eV, ct, eW, bD, cu, eX, cv, eY, eZ, aS, e0, cw, aA int32
	var aB, e1, cx, cy, e2, e3, e4, e5, e6, ae, e7, e8, e9, fa, fb, fc int32
	var aT, bE, bF, bG, bH, cz, fd, fe, ff, fg, fh, fi, fj, cA, fk, fl int32
	var bI, fm, cB, fn, fo, cC, fp, fq, fr, fs, ft, fu, fv, af, fw, fx int32
	var fy, cD, fz, bJ, fA, c, ag, ah, fB, w, fC, fD, fE, cE, fF, cF int32
	var i, fG, aU, fH, bK, cG, aV, I, F, fI, fJ, aC, ai, fK, cH, fL int32
	var aW, fM, fN, fO, fP, fQ, aj, fR, fS, fT, fU, fV, fW, ak, aX, aY int32
	var cI, cJ, cK, fX, fY, fZ, f0, f1, f2, f3, bL, f4, f5, aZ, cL, cM int32
	var f6, f7, f8, a0, aD, bM, f9, cN, cO, ga, gb, J, gc, gd, cP, al int32
	var bN, a1, bO, ge, cQ, cR, cS, cT, gf, cU, cV, cW, cX, cY, gg, cZ int32
	var gh, gi, c0, c1, c2, c3, c4, gj, gk, gl, gm, gn, gp, am, gq, gr int32
	var gs, c5, gt, a2, gu, gv, gw, bP, gx, a3, gy, c6, a4, gz, bQ, gA int32
	var gB, gC, gD, gE, an, gF, gG, gH, gI, gJ, gK, bR, a5, a6, a7, c7 int32
	var c8, gL, gM, gN, gO, gP, gQ, gR, bS, gS, gT, bT, c9, gU, gV, gW int32
	var a8, a9, bU, gX, da, db, gY, gZ, K, g0, g1, dc, ba, bb, bV, g2 int32
	var dd, de, df, g3, dg, dh, di, dj, g4, dk, g5, g6, dl, dm, dn, do int32
	var g7, g8, g9, ha, hb, hc, ao, hd, he, hf, dp, hg, P, hh, dq, dr int32
	var ap, aq, hi, hj, hk, aE, hl, hm, hn, ho, bW, hp, ds, dt, du, dv int32
	var hq, dw, dx, dy, G, Q, H, L, bc, N, bX, hr, hs, ht, bY, dz int32
	var bZ, aF, hu, dA, hv, hw, bd, hx, hy, hz, b0, hA, hB, dB, aG, aH int32
	var aI, x, B, be, hC, bf, hD, dC, dD, bg, bh, hE, aJ, hF, hG, hH int32
	var hI, hJ, R, hK, hL, hM, hN, hO, hP, hQ, b1, aK, b2, dE, dF, bi int32
	var bj, hR, hS, hT, hU, hV, hW, hX, bk, hY, hZ, dG, bl, bm, h0, h1 int32
	var bn, h2, dH, dI, h3, h4, aL, h5, dJ, bo, h6, dK, h7, dL, h8, ar int32
	var h9, dM, ia, dN, b3, b4, ib, ic, id, b5, ie, b6, b7, b8, b9, ca int32
	var ig, ih, ii, ij, ik, il, S, im, in, io, dO, ip, dP, iq, ir, dQ int32
	var dR, cb, aM, D, is, it, dS, bp, iu, dT, iv, iw, as, ix, dU, dV int32
	var aN, aO, cc, T, cd, ce, cf, iy, dW, bq, E, iz, dX, dY, at, au int32
	var cg, iA, iB, iC, iD, br, iE, iF, bs, dZ, ch, iG, iH, bt, iI, iJ int32
	var iK, bu, ci, bv, bw, iL, aP, bx, d0, d1, iM, d2, by, d3, d4, cj int32
	var d5, d6, d7, d8, iN, ck, iO, d9, ea, eb, iP, iQ, O, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, iR, ec, ed, ee, ef, eg, cl, eh, ei int32
	var ej, ek, el, iS, em, iT, iU, iV, iW, iX, en, iY, iZ, cm, eo, i0 int32
	var i1, i2, i3, i4, i5, i6, ep, i7, i8, bz, i9, cn, co, ja, eq, jb int32
	var jc, jd, je, jf, jg, jh, ji, er, jj, jk, jl, jm, jn, j, k, l int32
	var n, o, p, q, r, s, t, u, v, jo, jp, jq, jr, js, jt, z int32
	var ju, jv, jw int32
	A = 0
	es = m.G1
	if es == 2 {
		goto o
	}
	av = l0
	aQ = l1
	cp = A
	cq = A
	aw = A
	ax = A
	cr = A
	ay = A
	h = A
	d = A
	e = A
	f = A
p:
	eJ = m.G1
	if eJ == 2 {
		goto q
	}
	g = A
r:
	eQ = m.G1
	if eQ == 0 {
		goto s
	}
	bC = cp
	az = cq
	C = cr
t:
	eV = m.G1
	if eV == 0 {
		goto u
	}
	aA = aQ
	aB = bC
v:
	e1 = m.G1
	cx = 0
	if base.B2i32(e1 == cx)|base.B2i32(g == cx) != 0 {
		goto w
	}
	bJ = av
x:
	fA = m.G1
	if fA == 0 {
		O = bJ
		U = aA
		V = aB
		W = az
		X = aw
		Y = ax
		Z = ay
		aa = h
		ab = d
		ac = e
		ad = f
		goto b
	}
	c = bJ
	ag = aA
	ah = aB
y:
	fB = m.G1
	if fB != 0 {
		goto z
	}
	w = base.B2i32(ag&1 == 0)
A:
	fC = m.G1
	if w|fC != 0 {
		goto B
	}
	i = ag >> 1
C:
	fG = m.G1
	if fG == 0 {
		goto D
	}
	aV = ag
	I = aw
	F = ay
E:
	fI = m.G1
	if fI == 0 {
		goto F
	}
	aC = aV
	ai = ah
G:
	fK = m.G1
	if ai != 0 {
		goto H
	}
	cH = 1
I:
	if cH != 0 {
		goto J
	}
	a3 = aC
K:
	gy = m.G1
	if gy == 0 {
		goto L
	}
	a4 = ai
M:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	P = a3
O:
	hh = m.G1
	if hh == 0 {
		goto P
	}
	ap = a4
	aq = I
Q:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	aE = F
S:
	hl = m.G1
	if hl == 0 {
		goto T
	}
U:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	bW = P
W:
	hp = m.G1
	if hp == 0 {
		O = c
		U = bW
		V = ap
		W = w
		X = aq
		Y = i
		Z = aE
		aa = h
		ab = d
		ac = e
		ad = f
		goto b
	}
	ds = bW
	dt = ap
	du = aq
	dv = aE
X:
	hq = m.G1
	if hq == 0 {
		goto Y
	}
	dx = ds
	dy = dt
	G = i
	Q = h
Z:
	H = dx
	L = dy
	bc = w
	N = du
	bX = dv
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = m.G1
	if hr == 0 {
		goto ab
	}
	bZ = bc
	aF = bX
ac:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	bd = bZ
ae:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(g == 8) != 0 {
		goto af
	}
	b0 = bd
ag:
	hA = m.G1
	if hA == 0 {
		goto ah
	}
	dB = H
	aG = L
	aH = b0
	aI = N
	x = G
	B = aF
	be = Q
ai:
	hC = m.G1
	if hC != 0 {
		goto aj
	}
	bf = base.B2i32(255 < uint32(x))
ak:
	hD = m.G1
	if hD == 0 {
		goto al
	}
	bg = bf
	bh = aG
am:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
	dP = be
ao:
	iq = m.G1
	if iq == 0 {
		goto ap
	}
	dQ = aI
aq:
	dR = bg
	cb = bh
	aM = dQ
	D = dP
ar:
	is = m.G1
	if is == 0 {
		goto as
	}
	bp = dR
at:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 10) != 0 {
		goto au
	}
	as = e
av:
	ix = m.G1
	if ix == 0 {
		goto aw
	}
	dV = cb
	aN = f
ax:
	aO = c
	cc = bp
	T = dV
	cd = aH
	ce = aM
	cf = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = m.G1
	if iy == 0 {
		goto ay
	}
	bq = cc
	E = cd
az:
	iz = m.G1
	if iz == 0 {
		goto aA
	}
	dY = bq
	at = ce
aB:
	au = dY
	cg = cf
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = m.G1
	if iA == 0 {
		goto aD
	}
aE:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(g == 11) != 0 {
		goto aF
	}
	br = cg
aG:
	iE = m.G1
	if iE == 0 {
		goto aH
	}
	ch = br
aI:
	iG = m.G1
	if iG == 0 {
		goto aJ
	}
	bt = aO
aK:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(g == 12) != 0 {
		goto aL
	}
aM:
	iK = m.G1
	if iK == 0 {
		goto aN
	}
	bu = bt
	ci = au
	bv = at
	bw = ch
g:
	iL = m.G1
	if iL == 0 {
		goto aO
	}
	d5 = ci
	d6 = T
	d7 = E
	d8 = bv
aP:
	iN = m.G1
	if iN == 0 {
		goto aQ
	}
aR:
	O = bu
	U = d5
	V = d6
	W = d7
	X = d8
	Y = x
	Z = B
	aa = D
	ab = bw
	ac = as
	ad = aN
b:
	iR = m.G1
	if iR == 0 {
		goto aS
	}
	ec = O
	ed = U
	ee = V
	ef = W
	eg = X
	cl = Y
	eh = Z
	ei = aa
	ej = ab
	ek = ac
	el = ad
aT:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(g == 13) != 0 {
		goto aU
	}
aV:
	jn = m.G1
	if jn == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 48
	ew = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(y)))
	ey = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(y)+36))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+44))
	eI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	av = ex
	aQ = eI
	cp = ey
	cq = ez
	aw = eA
	ax = eB
	cr = eC
	ay = eD
	h = eE
	d = eF
	e = eG
	f = eH
	goto p
a:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = v
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = u
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 48
	m.StepsLeft = b
	return 0
q:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	g = eP
	goto r
s:
	eR = m.G0
	bA = 16
	aR = eR - bA
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	eS = m.G0
	bB = eS - bA
	m.G0 = bB
	cs = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = cs
	eT = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	m.StepsLeft = b - 1
	eU = Fn8479(m, eT)
	a = m.M
	b = m.StepsLeft
	m.G0 = bB + bA
	bC = aR
	az = base.B2i32(eU != 0)
	C = aR
	goto t
u:
	if az != 0 {
		c = av
		ag = aQ
		ah = bC
		goto y
	}
	ct = 8
	eW = m.G0
	bD = eW - 16
	m.G0 = bD
	cu = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cu
	eX = *(*int32)(unsafe.Add(a, uint32(cu+ct)))
	m.StepsLeft = b - 1
	cv = Fn8496(m, eX)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto aX
	}
	aS = 0
aY:
	m.G0 = bD + 16
	if aS&1 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	e0 = Fn7835(m, aS)
	a = m.M
	b = m.StepsLeft
	cw = e0
a0:
	aA = cw
	aB = C + ct
	goto v
aX:
	eY = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+32)))
	aS = eZ
	goto aY
aZ:
	cw = aS<<8 | 14
	goto a0
w:
	cy = 0
	e2 = m.G1
	if e2 == 2 {
		goto a1
	}
	aT = av
	bE = aA
	bF = 1
	bG = aB
	bH = 1671
	cz = cy
a2:
	fd = m.G1
	if fd == 2 {
		goto a3
	}
	cA = cy
a4:
	fk = m.G1
	if fk == 0 {
		goto a5
	}
	bI = cz
a6:
	fm = m.G1
	cB = 0
	if base.B2i32(fm == cB)|base.B2i32(cA == cB) != 0 {
		goto a7
	}
	cC = aT
a8:
	fp = m.G1
	if fp == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fz = m.G1
	if fz == 1 {
		j = av
		k = aA
		l = aB
		n = az
		o = aw
		p = ax
		q = ay
		r = h
		s = d
		t = e
		u = f
		v = 0
		goto a
	}
	bJ = cD
	goto x
a1:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 24
	e6 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aT = e7
	bE = e8
	bF = e9
	bG = fa
	bH = fb
	cz = fc
	goto a2
ba:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = bI
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 24
	cD = 0
	goto h
a3:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cA = fj
	goto a4
a5:
	m.StepsLeft = b - 1
	fl = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	bI = fl
	goto a6
a7:
	m.StepsLeft = b - 1
	fn = Fn3737(m, aT, bE, bF, bG, bH, bI)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto ba
	}
	cC = fn
	goto a8
a9:
	cD = cC
	goto h
z:
	w = az
	goto A
B:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 1) != 0 {
		goto bb
	}
	cF = ax
bc:
	i = cF
	goto C
bb:
	m.StepsLeft = b - 1
	fE = Fn5792(m, ag)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fF = m.G1
	if fF == cE {
		j = c
		k = ag
		l = ah
		n = w
		o = aw
		p = ax
		q = ay
		r = h
		s = d
		t = e
		u = f
		v = cE
		goto a
	}
	cF = fE
	goto bc
D:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&8192 != 0 {
		goto bd
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bK = fH
be:
	cG = base.B2i32(i < 0)
	if i < 0 {
		O = c
		U = cG
		V = ah
		W = w
		X = aU
		Y = i
		Z = bK
		aa = h
		ab = d
		ac = e
		ad = f
		goto b
	}
	aV = cG
	I = aU
	F = bK
	goto E
bd:
	bK = int32(uint32(aU)>>15) & 127
	goto be
F:
	switch i {
	case 0:
	case 1:
		ds = aV
		dt = ah
		du = I
		dv = F
		goto X
	default:
		dB = aV
		aG = ah
		aH = w
		aI = I
		x = i
		B = F
		be = h
		goto ai
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[27]))
	aC = fJ
	ai = 0
	goto G
H:
	cH = fK
	goto I
J:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 2) != 0 {
		goto bf
	}
	a2 = aC
bg:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 3) != 0 {
		goto bh
	}
	bP = a2
bi:
	gx = m.G1
	if gx == 0 {
		O = c
		U = bP
		V = ai
		W = w
		X = I
		Y = i
		Z = F
		aa = h
		ab = d
		ac = e
		ad = f
		goto b
	}
	a3 = bP
	goto K
bf:
	aW = 0
	fM = m.G1
	if fM == 2 {
		goto bj
	}
	ak = aC
	aX = 8199
	aY = 24
	cI = aW
	cJ = aW
	cK = aW
bk:
	fX = m.G1
	if fX == 2 {
		goto bl
	}
	bL = aW
bm:
	f4 = m.G1
	if f4 == 0 {
		goto bn
	}
	a0 = cI
	aD = cJ
	bM = cK
bo:
	f9 = m.G1
	cN = 0
	if base.B2i32(f9 == cN)|base.B2i32(bL == cN) != 0 {
		goto bp
	}
	J = aY
bq:
	gc = m.G1
	gd = m.G1
	if gd != 0 {
		goto br
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if J&3 != 0 {
		bN = ak
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al&31 != 26 {
		bN = al
		goto c
	}
	if al&127002 == 53274 {
		bN = al
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al & -131078
	cR = al
	cS = cP
	cT = aD
bs:
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	cU = cR
	cV = cS
	cW = cT
	cX = base.B2i32(gf&64 == 0)
bt:
	if cX != 0 {
		goto bu
	}
	cY = 1
bv:
	if cY != 0 {
		goto bw
	}
bx:
	gi = m.G1
	if gi == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gt = m.G1
	if gt == 1 {
		j = c
		k = aC
		l = ai
		n = w
		o = I
		p = i
		q = F
		r = h
		s = d
		t = e
		u = f
		v = 2
		goto a
	}
	a2 = c5
	goto bg
bj:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 24
	fQ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(aj)))
	fS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = fR
	aX = fW
	aY = fS
	cI = fT
	cJ = fU
	cK = fV
	goto bk
j:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = c4
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = bM
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 24
	c5 = 0
	goto i
bl:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	bL = f3
	goto bm
bn:
	f5 = m.G0
	aZ = f5 - 16
	m.G0 = aZ
	cL = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cL
	cM = 12
	f6 = *(*int32)(unsafe.Add(a, uint32(cL+28)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+cM)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+328)))
	a0 = aZ
	aD = f8
	bM = aZ + cM
	goto bo
bp:
	cO = 1
	m.StepsLeft = b - 1
	ga = Fn4354(m, aD, ak, aX, cO, aY, bM)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cO {
		c0 = ak
		c1 = aX
		c2 = aY
		c3 = aD
		c4 = 0
		goto j
	}
	J = ga
	goto bq
br:
	cU = ak
	cV = aX
	cW = aD
	cX = ak
	goto bt
c:
	a1 = int32(uint32(cP-12) >> 2)
	bO = 127
	ge = base.B2i32(uint32(a1) < uint32(bO))
	if uint32(a1) < uint32(bO) {
		goto bz
	}
	cQ = bO
bA:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cQ<<19 | 1610612736
	cR = bN
	cS = a1
	cT = ge
	goto bs
bz:
	cQ = a1
	goto bA
bu:
	cY = gc
	goto bv
bw:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bL == 1) != 0 {
		goto bB
	}
bC:
	goto bx
bB:
	m.StepsLeft = b - 1
	Fn4355(m, J)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gh = m.G1
	if gh == cZ {
		c0 = cU
		c1 = cV
		c2 = J
		c3 = cW
		c4 = cZ
		goto j
	}
	goto bC
by:
	m.G0 = a0 + 16
	c5 = J
	goto i
bh:
	m.StepsLeft = b - 1
	gv = Fn8668(m, a2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		j = c
		k = a2
		l = ai
		n = w
		o = I
		p = i
		q = F
		r = h
		s = d
		t = e
		u = f
		v = 3
		goto a
	}
	bP = gv
	goto bi
L:
	c6 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c6
	a4 = c6
	goto M
N:
	bQ = 0
	gA = m.G1
	if gA == 2 {
		goto bD
	}
	bR = a4
	a5 = a3
	a6 = 7
	a7 = 24
	c7 = bQ
	c8 = bQ
bE:
	gL = m.G1
	if gL == 2 {
		goto bF
	}
	bS = bQ
bG:
	gS = m.G1
	if gS == 0 {
		goto bH
	}
	a8 = bR
	a9 = c7
	bU = c8
bI:
	gX = m.G1
	da = 0
	if base.B2i32(gX == da)|base.B2i32(bS == da) != 0 {
		goto bJ
	}
	K = a8
bK:
	g0 = m.G1
	g1 = m.G1
	if g1 != 0 {
		goto bL
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if K&3 != 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if ba&31 != 26 {
		goto d
	}
	if ba&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba & -131078
	de = ba
	df = dc
bM:
	g3 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	dg = de
	dh = df
	di = base.B2i32(g3&64 == 0)
bN:
	if di != 0 {
		goto bO
	}
	dj = 1
bP:
	if dj != 0 {
		goto bQ
	}
bR:
	g6 = m.G1
	if g6 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hg = m.G1
	if hg == 1 {
		j = c
		k = a3
		l = a4
		n = w
		o = I
		p = i
		q = F
		r = h
		s = d
		t = e
		u = f
		v = 4
		goto a
	}
	P = dp
	goto O
bD:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 24
	gE = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(an)))
	gG = *(*int32)(unsafe.Add(a, uint32(an)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(an)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(an)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bR = gF
	a5 = gK
	a6 = gG
	a7 = gH
	c7 = gI
	c8 = gJ
	goto bE
l:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = do
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = bU
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 24
	dp = 0
	goto k
bF:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bS = gR
	goto bG
bH:
	gT = m.G0
	bT = gT - 16
	m.G0 = bT
	c9 = 12
	gU = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU+c9)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV+328)))
	a8 = gW
	a9 = bT
	bU = bT + c9
	goto bI
bJ:
	db = 1
	m.StepsLeft = b - 1
	gY = Fn4354(m, a8, a5, a6, db, a7, bU)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == db {
		dl = a8
		dm = a6
		dn = a7
		do = 0
		goto l
	}
	K = gY
	goto bK
bL:
	dg = a6
	dh = a7
	di = a5
	goto bN
d:
	bb = int32(uint32(dc-12) >> 2)
	bV = 127
	g2 = base.B2i32(uint32(bb) < uint32(bV))
	if uint32(bb) < uint32(bV) {
		goto bT
	}
	dd = bV
bU:
	*(*int32)(unsafe.Add(a, uint32(K+8))) = dd<<19 | 1610612736
	de = g2
	df = bb
	goto bM
bT:
	dd = bb
	goto bU
bO:
	dj = g0
	goto bP
bQ:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(bS == 1) != 0 {
		goto bV
	}
bW:
	goto bR
bV:
	m.StepsLeft = b - 1
	Fn4355(m, K)
	a = m.M
	b = m.StepsLeft
	dk = 1
	g5 = m.G1
	if g5 == dk {
		dl = K
		dm = dg
		dn = dh
		do = dk
		goto l
	}
	goto bW
bS:
	m.G0 = a9 + 16
	dp = K
	goto k
P:
	dq = P + 20
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = P + 12
	*(*int64)(unsafe.Add(a, uint32(dr))) = 0
	ap = dq
	aq = dr
	goto Q
R:
	m.StepsLeft = b - 1
	hj = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		j = c
		k = P
		l = ap
		n = w
		o = aq
		p = i
		q = F
		r = h
		s = d
		t = e
		u = f
		v = 5
		goto a
	}
	aE = hj
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE
	goto U
V:
	m.StepsLeft = b - 1
	hn = Fn8668(m, P)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		j = c
		k = P
		l = ap
		n = w
		o = aq
		p = i
		q = aE
		r = h
		s = d
		t = e
		u = f
		v = 6
		goto a
	}
	bW = hn
	goto W
Y:
	dw = 0
	dx = dw
	dy = dw
	G = c + 12
	Q = c + 20
	goto Z
ab:
	if N&8192 == 0 {
		goto bX
	}
	if uint32(int32(uint32(N)>>15)&127) <= uint32(H) {
		O = c
		U = H
		V = L
		W = bc
		X = N
		Y = G
		Z = G
		aa = Q
		ab = d
		ac = e
		ad = f
		goto b
	}
	bY = G
bY:
	dz = *(*int32)(unsafe.Add(a, uint32(L+bY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = dz
	bZ = dz
	aF = bY
	goto ac
bX:
	hs = *(*int32)(unsafe.Add(a, uint32(G)))
	if hs <= H {
		O = c
		U = H
		V = L
		W = bc
		X = N
		Y = G
		Z = bX
		aa = Q
		ab = d
		ac = e
		ad = f
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(Q)))
	bY = ht
	goto bY
ad:
	dA = 1
	m.StepsLeft = b - 1
	hv = Fn2960(m, dA, C)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == dA {
		j = c
		k = H
		l = L
		n = bZ
		o = N
		p = G
		q = aF
		r = Q
		s = d
		t = e
		u = f
		v = 7
		goto a
	}
	bd = hv
	goto ae
af:
	m.StepsLeft = b - 1
	hy = Fn8668(m, bd)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		j = c
		k = H
		l = L
		n = bd
		o = N
		p = G
		q = aF
		r = Q
		s = d
		t = e
		u = f
		v = 8
		goto a
	}
	b0 = hy
	goto ag
ah:
	hB = *(*int32)(unsafe.Add(a, uint32(c)))
	H = H + 1
	L = L + 4
	bc = b0
	N = hB
	bX = aF
	goto aa
aj:
	bf = dB
	goto ak
al:
	if bf == 0 {
		goto bZ
	}
	if 1073741824 <= uint32(x) {
		ec = c
		ed = bf
		ee = aG
		ef = aH
		eg = aI
		cl = x
		eh = B
		ei = be
		ej = d
		ek = e
		el = f
		goto aT
	}
	bg = x << 2
	bh = C + 12
	goto am
bZ:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	dC = (x<<2 + 15) & -16
	dD = aG - dC
	m.G0 = dD
	dR = dC
	cb = aG
	aM = aI
	D = dD
	goto ar
an:
	aJ = 0
	hF = m.G1
	if hF == 2 {
		goto b0
	}
	b1 = bh
	aK = bg
	b2 = 1
	dE = aJ
	dF = aJ
	bi = aJ
	bj = aJ
b1:
	hR = m.G1
	if hR == 2 {
		goto b2
	}
	bk = aJ
b3:
	hY = m.G1
	if hY == 0 {
		goto b4
	}
	bl = dE
	bm = dF
b5:
	h0 = m.G1
	if h0 == 0 {
		goto b6
	}
	bn = b1
b7:
	h2 = m.G1
	dH = 0
	if base.B2i32(h2 == dH)|base.B2i32(bk == dH) != 0 {
		goto b8
	}
b9:
	h4 = m.G1
	if h4 == 0 {
		goto ca
	}
	aL = bn
cb:
	h5 = m.G1
	if h5 == 0 {
		goto cc
	}
	bo = bl
cd:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(bk == 1) != 0 {
		goto ce
	}
	ar = bo
cf:
	h9 = m.G1
	if h9 == 0 {
		goto cg
	}
	b3 = bi
	b4 = bj
ch:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(bk == 2) != 0 {
		goto ci
	}
	b5 = aL
cj:
	ie = m.G1
	if ie == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ip = m.G1
	if ip == 1 {
		j = c
		k = bg
		l = bh
		n = aH
		o = aI
		p = x
		q = B
		r = be
		s = d
		t = e
		u = f
		v = 9
		goto a
	}
	dP = dO
	goto ao
b0:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 28
	hJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(R)))
	hL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hO = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hP = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b1 = hK
	aK = hQ
	b2 = hL
	dE = hM
	dF = hN
	bi = hO
	bj = hP
	goto b1
e:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ca
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = b9
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 28
	dO = 0
	goto m
b2:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bk = hX
	goto b3
b4:
	hZ = m.G0
	dG = hZ - 16
	m.G0 = dG
	bl = base.B2i32(0 <= aK)
	bm = dG
	goto b5
b6:
	if bl != 0 {
		aL = b1
		goto cb
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[29]))
	bn = h1
	goto b7
b8:
	dI = 0
	m.StepsLeft = b - 1
	Fn3887(m, bn, 16963171, dI)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		b6 = bn
		b7 = bl
		b8 = bi
		b9 = bj
		ca = dI
		goto e
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	dJ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = dJ
	bo = dJ
	goto cd
ce:
	dK = 0
	m.StepsLeft = b - 1
	h7 = Fn4353(m, bo, dK, 32794, 1610612736, dK, 16)
	a = m.M
	b = m.StepsLeft
	dL = 1
	h8 = m.G1
	if h8 == dL {
		b6 = aL
		b7 = bo
		b8 = bi
		b9 = bj
		ca = dL
		goto e
	}
	ar = h7
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	dM = ar + 12
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(ia)
	dN = ar + 4
	*(*int64)(unsafe.Add(a, uint32(dN))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = ar
	b3 = dM
	b4 = dN
	goto ch
ci:
	m.StepsLeft = b - 1
	ic = Fn4485(m, aK)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		b6 = aL
		b7 = ar
		b8 = b3
		b9 = b4
		ca = 2
		goto e
	}
	b5 = ic
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(b2)
	m.G0 = bm + 16
	dO = b5
	goto m
ap:
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = ir
	goto aq
as:
	if aM&8192 != 0 {
		goto cl
	}
	it = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dS = it
cm:
	bp = dS
	goto at
cl:
	dS = int32(uint32(aM)>>15) & 127
	goto cm
au:
	dT = 0
	m.StepsLeft = b - 1
	iv = Fn2984(m, c, dT, dT, bp)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		j = c
		k = bp
		l = cb
		n = aH
		o = aM
		p = x
		q = B
		r = D
		s = d
		t = e
		u = f
		v = 10
		goto a
	}
	as = iv
	goto av
aw:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = dU
	dV = dU
	aN = x - 1
	goto ax
ay:
	dW = T + 1
	bq = base.B2i32(dW < aN)
	E = dW
	goto az
aA:
	if bq == 0 {
		goto cn
	}
	dX = D + E<<2
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	cc = dX
	T = E
	cd = E
	goto f
co:
	dY = 0
	at = D + E<<2
	goto aB
cn:
	if B <= 0 {
		bu = aO
		ci = bq
		bv = ce
		bw = cf
		goto g
	}
	goto co
aD:
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	goto aE
aF:
	m.StepsLeft = b - 1
	iC = Fn3127(m, as, x, D)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		j = aO
		k = au
		l = T
		n = E
		o = at
		p = x
		q = B
		r = D
		s = cg
		t = as
		u = aN
		v = 11
		goto a
	}
	br = iC
	goto aG
aH:
	iF = base.B2i32(br == 0)
	if br == 0 {
		ch = iF
		goto aI
	}
	bs = au + 1
	dZ = base.B2i32(B == bs)
	if B == bs {
		bu = aO
		ci = bs
		bv = at
		bw = dZ
		goto g
	}
	au = bs
	cg = dZ
	goto aC
aJ:
	iH = *(*int32)(unsafe.Add(a, _consts[30]))
	bt = iH
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3887(m, bt, 16898118, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		j = bt
		k = au
		l = T
		n = E
		o = at
		p = x
		q = B
		r = D
		s = ch
		t = as
		u = aN
		v = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	aP = D + T<<2
	bx = E
	d0 = E
	d1 = bv
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(0 < bx) {
		d5 = aP
		d6 = bx
		d7 = d0
		d8 = d1
		goto aP
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aP)))
	d2 = 1
	by = iM + d2
	*(*int32)(unsafe.Add(a, uint32(aP))) = by
	d3 = aP - 4
	d4 = bx - d2
	cj = base.B2i32(by < B)
	if cj == 0 {
		aP = d3
		bx = d4
		d0 = cj
		d1 = by
		goto cp
	}
	aO = bu
	cc = d3
	T = d4
	cd = cj
	ce = by
	cf = bw
	goto f
aQ:
	ck = C + 12
	iO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if iO == 0 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = ea
	if d9 == ea {
		goto n
	}
	eb = d9 + 4
	iP = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(eb))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, iP)
	a = m.M
	b = m.StepsLeft
n:
	iQ = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(as+4))) = iQ
	goto aR
aS:
	m.G0 = C + 16
	m.StepsLeft = b
	return O
aU:
	em = 0
	iT = m.G1
	if iT == 2 {
		goto cq
	}
	cm = cl
	eo = em
cr:
	i0 = m.G1
	if i0 == 2 {
		goto cs
	}
	ep = em
ct:
	i7 = m.G1
	if i7 == 0 {
		goto cu
	}
	cn = cm
	co = eo
cv:
	ja = m.G1
	eq = 0
	if base.B2i32(ja == eq)|base.B2i32(ep == eq) != 0 {
		goto cw
	}
cx:
	jc = m.G1
	if jc == 0 {
		goto cy
	}
cz:
	jm = m.G1
	if jm == 1 {
		j = ec
		k = ed
		l = ee
		n = ef
		o = eg
		p = cl
		q = eh
		r = ei
		s = ej
		t = ek
		u = el
		v = 13
		goto a
	}
	goto aV
cq:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 8
	iX = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(en)))
	iZ = *(*int32)(unsafe.Add(a, uint32(en)+4))
	cm = iY
	eo = iZ
	goto cr
cA:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(er))) = cn
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = co
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 8
	goto cz
cs:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	ep = i6
	goto ct
cu:
	i8 = m.G0
	bz = i8 - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz))) = cm
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 4
	i9 = *(*int32)(unsafe.Add(a, _consts[29]))
	cn = i9
	co = bz
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn3887(m, cn, 16956367, co)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		goto cA
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, s, av int32
	var aw, ax, ay, az, aA, cd, ce, cf, cg, ch, ci, cj, aB, ck, N, O int32
	var P, w, Q, aC, cl, x, R, S, cm, aD, aE, aF, aG, l, y, t int32
	var z, T, A, aH, cn, U, V, B, co, aI, aJ, aK, n, o, p, aL int32
	var W, X, aM, aN, Y, aO, aP, aQ, C, i, d, c, e, aR, Z, D int32
	var cp, aS, aT, k, aU, aV, aW, aX, q, r, aY, aa, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, ab, ac, a7, a8, a9, ba, bb, bc, bd, be, cq, ad int32
	var bf, bg, bh, ae, bi, E, u, bj, bk, bl, bm, af, ag, cr, bn, bo int32
	var cs, ct, cu, cv, cw, bp, cx, cy, ah, bq, cz, cA, cB, cC, cD, cE int32
	var cF, br, cG, cH, F, cI, ai, aj, cJ, bs, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, bt, cS, cT, cU, cV, cW, bu, ak, bv, cX, bw, bx, cY, al int32
	var am, by, an, cZ, G, H, ao, bz, f, c0, c1, c2, c3, c4, c5, c6 int32
	var j, c7, c8, c9 int32
	var I, da, db, ap, aq, v, bA, dc, bB, dd, de, bC, J, df, dg, bD int64
	var dh, di, bE, dj, ar, bF, bG, dk, bH, dl, bI, bJ, K, bK, bL, bM int64
	var dm, bN, dn, bO, bP, do, bQ, dp, bR, as, at, bS, au, bT, dq, bU int64
	var bV, dr, bW, bX, L, bY, ds, bZ, b0 int64
	g = 0
	I = 0
	b1 = m.G1
	if b1 == 2 {
		goto h
	}
	s = l4
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
	ap = I
	aq = I
i:
	cd = m.G1
	if cd == 2 {
		goto j
	}
	aB = g
k:
	ck = m.G1
	if ck == 0 {
		goto l
	}
	C = av
	i = aw
	d = ax
	c = ay
	e = az
	aR = g
	Z = aA
	D = g
m:
	cp = m.G1
	if cp == 0 {
		goto n
	}
	ag = C
o:
	cr = m.G1
	bn = 0
	if base.B2i32(cr == bn)|base.B2i32(aB == bn) != 0 {
		goto p
	}
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	bu = s
	ak = ag
	bv = Z
	at = ap
	bS = aq
s:
	cX = m.G1
	if cX|bu == 0 {
		an = ak
		L = at
		goto c
	}
	bw = ak
	bx = bv
	au = at
	bT = bS
t:
	cY = m.G1
	if cY == 0 {
		goto u
	}
	by = bw
	bX = au
v:
	an = by
	L = bX
c:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	bz = an
x:
	f = bz
a:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 44
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	da = *(*int64)(unsafe.Add(a, uint32(h)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+32))
	db = *(*int64)(unsafe.Add(a, uint32(h)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = b6
	av = cc
	aw = b7
	ax = b8
	ay = b9
	az = ca
	aA = cb
	ap = da
	aq = db
	goto i
z:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 44
	m.StepsLeft = b
	return 0
j:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aB = cj
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if P != 0 {
		goto A
	}
B:
	aG = 0
	l = aG
	y = O
	t = aG
d:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if N == 0 {
		n = l
		o = g
		p = z
		goto b
	}
	T = z + N<<2
	A = 0 - N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = T - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cn != 0 {
		goto D
	}
	aK = A + 1
	if aK != 0 {
		T = aH
		A = aK
		goto C
	}
	n = l
	o = 0
	p = z
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto E
	}
	aM = W
	aN = aL
F:
	if uint32(t) <= uint32(o) {
		goto G
	}
	Y = o
	aO = y
	aP = t
	aQ = p
H:
	C = Y
	i = aO
	d = aM
	c = aP
	e = aN
	aR = base.B2i32(1 < uint32(Y))
	Z = p
	D = aQ
	goto m
A:
	w = P
	Q = O + P<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = Q - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cl != 0 {
		goto J
	}
	aF = w - 1
	if aF != 0 {
		w = aF
		Q = aC
		goto I
	}
	goto B
J:
	x = O
	R = w
	S = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if cm != 0 {
		goto L
	}
	aD = 1
	aE = R - aD
	if aE != 0 {
		x = x + 4
		R = aE
		S = S + aD
		goto K
	}
	l = w
	y = Q
	t = 0
	goto d
L:
	l = S
	y = x
	t = R
	goto d
D:
	U = l
	V = 0 - A
	B = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if co != 0 {
		n = U
		o = V
		p = B
		goto b
	}
	aI = 1
	aJ = V - aI
	if aJ != 0 {
		U = U + aI
		V = aJ
		B = B + 4
		goto M
	}
	n = l - A
	o = 0
	p = T
	goto b
E:
	X = n << 2
	if X != 0 {
		goto N
	}
O:
	aM = W + X
	aN = aL - n
	goto F
N:
	base.MemoryFill(m, W, int32(0), X)
	goto O
G:
	Y = t
	aO = p
	aP = o
	aQ = y
	goto H
n:
	if aR == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	f = 0
	goto a
Q:
	ag = k
	goto o
P:
	if C == 0 {
		goto R
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	if k == 1 {
		goto S
	}
	if k&(k-1) == 0 {
		goto T
	}
	if c != 1 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ad = 1
	if e == ad {
		f = ad
		goto a
	}
	bf = e<<2 - 4
	if bf == 0 {
		f = ad
		goto a
	}
	base.MemoryFill(m, d+4, int32(0), bf)
	m.StepsLeft = b
	return 1
R:
	aS = 1
	if e == 0 {
		f = aS
		goto a
	}
	aT = e << 2
	if aT == 0 {
		f = aS
		goto a
	}
	base.MemoryFill(m, d, int32(0), aT)
	m.StepsLeft = b
	return 1
S:
	if 1073741824 <= uint32(c) {
		goto Q
	}
	if c == 0 {
		goto f
	}
	aU = c << 2
	if aU == 0 {
		goto f
	}
	base.MemoryCopy(m, d, i, aU)
f:
	aV = 1
	if c == e {
		f = aV
		goto a
	}
	aW = (e - c) << 2
	if aW == 0 {
		f = aV
		goto a
	}
	base.MemoryFill(m, d+c<<2, int32(0), aW)
	m.StepsLeft = b
	return 1
T:
	if c != 0 {
		goto U
	}
	ba = 0
V:
	bb = d + c<<2
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	bc = 1
	bd = e + (c ^ -1)
	if bd == 0 {
		f = bc
		goto a
	}
	be = bd << 2
	if be == 0 {
		f = bc
		goto a
	}
	base.MemoryFill(m, bb+4, int32(0), be)
	m.StepsLeft = b
	return 1
U:
	aX = c & 3
	v = base.I64_extend_i32_u(31 - base.I32_clz(k))
	if uint32(c) < 4 {
		goto W
	}
	q = d
	r = i
	aY = c & -4
	bA = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bB = dc << (uint(v) % 64)
	dd = bB | bA
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(dd)
	aa = 4
	de = int64(*(*uint32)(unsafe.Add(a, uint32(r+aa))))
	bC = de << (uint(v) % 64)
	J = 32
	df = bC | int64(uint64(bB)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aa))) = uint32(df)
	aZ = 8
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(r+aZ))))
	bD = dg << (uint(v) % 64)
	dh = bD | int64(uint64(bC)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aZ))) = uint32(dh)
	a0 = 12
	di = int64(*(*uint32)(unsafe.Add(a, uint32(r+a0))))
	bE = di << (uint(v) % 64)
	dj = bE | int64(uint64(bD)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+a0))) = uint32(dj)
	a1 = 16
	a2 = q + a1
	a3 = r + a1
	ar = int64(uint64(bE) >> (uint(J) % 64))
	a4 = aY - aa
	if a4 != 0 {
		q = a2
		r = a3
		aY = a4
		bA = ar
		goto X
	}
	if aX == 0 {
		bJ = ar
		goto Y
	}
	a5 = a2
	a6 = a3
	bF = ar
Z:
	ab = a5
	ac = a6
	a7 = aX
	bG = bF
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	bH = dk << (uint(v) % 64)
	dl = bH | bG
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(dl)
	a8 = 4
	bI = int64(uint64(bH) >> 32)
	a9 = a7 - 1
	if a9 != 0 {
		ab = ab + a8
		ac = ac + a8
		a7 = a9
		bG = bI
		goto aa
	}
	bJ = bI
Y:
	ba = base.I32_wrap_i64(bJ)
	goto V
W:
	a5 = d
	a6 = i
	bF = I
	goto Z
e:
	if e == 0 {
		ae = k
		goto g
	}
	bg = e << 2
	if bg != 0 {
		goto ab
	}
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if bh != 0 {
		ae = bh
		goto g
	}
	m.StepsLeft = b
	return 1
g:
	if c == 0 {
		goto ad
	}
	K = base.I64_extend_i32_u(ae)
	bK = 0
	bi = 0
	if c == 1 {
		bw = ae
		bx = bi
		au = bK
		bT = K
		goto t
	}
	E = i
	u = d
	bj = bi
	bL = bK
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 0
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	bN = bL + K*dm
	if bN != bM {
		goto af
	}
	bP = bM
ag:
	do = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	bQ = bP + K*do
	if bQ == 0 {
		goto ah
	}
	bk = u + 4
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(bk))))
	bR = bQ + dp
	*(*uint32)(unsafe.Add(a, uint32(bk))) = uint32(bR)
	as = int64(uint64(bR) >> 32)
ai:
	bl = 8
	bm = E + bl
	af = bj + 2
	if c&-2 != af {
		E = bm
		u = u + bl
		bj = af
		bL = as
		goto ae
	}
	bu = c & 1
	ak = bm
	bv = af
	at = as
	bS = K
	goto s
ab:
	base.MemoryFill(m, d, int32(0), bg)
	goto ac
ad:
	m.StepsLeft = b
	return 1
af:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	bO = bN + dn
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(bO)
	bP = int64(uint64(bO) >> 32)
	goto ag
ah:
	as = 0
	goto ai
p:
	bo = 0
	cs = m.G1
	if cs == 2 {
		goto aj
	}
	ah = 4
	bq = bo
ak:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	br = bo
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	ai = ah
	aj = bq
ao:
	cJ = m.G1
	bs = 0
	if base.B2i32(cJ == bs)|base.B2i32(br == bs) != 0 {
		goto ap
	}
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
as:
	cV = m.G1
	if cV == 1 {
		goto z
	}
	goto q
aj:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(bp)))
	cy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ah = cx
	bq = cy
	goto ak
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aj
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto as
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	br = cF
	goto am
an:
	cH = m.G0
	F = cH - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	cI = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = cI
	aj = F
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3887(m, ai, 16956367, aj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = bx << 2
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(i+al))))
	bU = au + bT*dq
	bV = 0
	if bU == bV {
		an = al
		L = bV
		goto c
	}
	am = al + d
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	bW = bU + dr
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(bW)
	by = am
	bX = int64(uint64(bW) >> 32)
	goto v
w:
	G = 1
	if uint32(e) <= uint32(c) {
		f = G
		goto a
	}
	if L == 0 {
		f = G
		goto a
	}
	H = d + c<<2
	ao = c + 1
	bY = L
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	bZ = bY + ds
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(bZ)
	if uint32(e) <= uint32(ao) {
		f = G
		goto a
	}
	b0 = int64(uint64(bZ) >> 32)
	if b0 != 0 {
		H = H + 4
		ao = ao + 1
		bY = b0
		goto au
	}
	bz = G
	goto x
y:
	m.StepsLeft = b
	return f
}
func Fn3292(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d5, d6, d7, d8, d9, f, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, G, o, bH, a3, H, a4, bI, p, l, bJ, a5, a6, em int32
	var en, eo, ep, eq, er, es, q, et, eu, bK, ev, an, I, J, ew, ao int32
	var ex, bL, K, ey, ez, eA, eB, eC, ap, eD, eE, eF, eG, aq, bM, bN int32
	var bO, eH, eI, eJ, eK, eL, eM, eN, bP, eO, eP, a7, bQ, bR, bS, bT int32
	var bU, eQ, ar, eR, bV, as, bW, at, eS, bX, eT, bY, bZ, b0, b1, b2 int32
	var eU, a8, a9, eV, b3, eW, eX, eY, eZ, e0, e1, e2, e3, au, e4, e5 int32
	var e6, e7, b4, e8, ba, av, e9, b5, b6, aw, d, r, s, fa, b7, b8 int32
	var fb, b9, fc, fd, ax, ay, ca, az, bb, t, cb, cc, fe, aA, cd, ff int32
	var fg, fh, bc, aB, ce, cf, cg, bd, ch, ci, fi, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, be, ct, cu, cv, cw, cx, cy, aC, bf, L, N int32
	var O, bg, fj, fk, fl, fm, fn, fo, aD, fp, fq, fr, fs, cz, cA, u int32
	var cB, ft, fu, fv, fw, fx, fy, fz, v, fA, cC, cD, P, Q, n, fB int32
	var cE, fC, cF, R, fD, fE, fF, fG, fH, w, fI, fJ, fK, fL, fM, fN int32
	var x, aE, aF, cG, cH, cI, fO, fP, fQ, fR, fS, fT, fU, bh, fV, fW int32
	var aG, cJ, cK, fX, fY, fZ, aH, S, bi, f0, cL, cM, f1, f2, i, f3 int32
	var f4, cN, y, bj, aI, bk, f5, cO, cP, cQ, cR, f6, cS, cT, cU, cV int32
	var cW, f7, cX, f8, f9, cY, cZ, c0, c1, c2, ga, gb, gc, gd, ge, gf int32
	var z, gg, gh, gi, c3, gj, j, gk, c4, bl, c5, c6, c7, bm, bn, gl int32
	var c8, gm, gn, bo, bp, A, gp, T, gq, gr, gs, gt, gu, B, gv, gw int32
	var gx, gy, gz, gA, C, aJ, aK, c9, da, db, gB, gC, gD, gE, gF, gG int32
	var gH, bq, gI, gJ, aL, dc, dd, gK, gL, gM, aM, U, br, gN, de, df int32
	var gO, gP, k, gQ, gR, dg, D, bs, aN, bt, gS, dh, di, dj, dk, gT int32
	var dl, dm, dn, do, dp, gU, dq, gV, gW, dr, ds, dt, du, dv, gX, gY int32
	var gZ, g0, g1, g2, E, g3, g4, g5, dw, g6, h, g7, dx, g8, dy, aO int32
	var aP, g9, ha, hb, dz, hc, hd, dA, he, V, W, X, Y, Z, hf, hg int32
	var hh, hi, hj, hk, aQ, hl, hm, hn, bu, dB, ho, e, hp, dC, hq, hr int32
	var dD, aR, aa, hs, bv, dE, dF, dG, dH, aS, dI, aT, ab, dJ, ht, dK int32
	var F, aU, hu, dL, dM, bw, bx, hv, hw, aV, hx, dN, aW, dO, dP, dQ int32
	var dR, dS, by, aX, aY, aZ, a0, hy, a1, hz, bz, bA, hA, hB, bB, hC int32
	var dT, dU, ac, dV, bC, dW, dX, dY, hD, dZ, hE, hF, bD, d0, bE, bF int32
	var d1, d2, hG, d3, hH, hI, hJ, hK, a2, hL, hM, bG, hN, d4, hO, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, hP, hQ, hR, hS, hT, hU, g int32
	var hV, hW, hX int32
	c = 0
	d5 = m.G1
	if d5 == 2 {
		goto q
	}
	G = l0
	o = l1
	bH = c
	a3 = c
	H = c
	a4 = c
	bI = c
	p = c
	l = c
	bJ = c
	a5 = c
	a6 = c
r:
	em = m.G1
	if em == 2 {
		goto s
	}
	q = c
t:
	et = m.G1
	if et == 0 {
		goto u
	}
	an = bH
	I = bI
	J = bJ
v:
	ew = m.G1
	if ew == 0 {
		goto w
	}
	ao = an
x:
	ex = m.G1
	bL = 0
	if base.B2i32(ex == bL)|base.B2i32(q == bL) != 0 {
		goto y
	}
z:
	b4 = ao
A:
	e8 = m.G1
	if e8 == 0 {
		goto B
	}
	b6 = b4
	aw = a3
	d = a4
	r = a5
	s = a6
C:
	fa = m.G1
	if fa == 0 {
		goto D
	}
	aC = b6
	bf = aw
	L = H
	N = I
	O = p
	bg = l
E:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
	e = bf
G:
	hp = m.G1
	if hp == 0 {
		goto H
	}
	aR = aC
	aa = bg
I:
	hs = m.G1
	if hs == 0 {
		goto J
	}
	dG = aR
	dH = L
	aS = d
K:
	dI = dG
	aT = dH
	ab = N
	dJ = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = m.G1
	if ht == 0 {
		goto M
	}
	F = dI
	aU = dJ
N:
	hu = m.G1
	if hu == 0 {
		goto O
	}
	bx = aU
P:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(q == 2) != 0 {
		goto Q
	}
R:
	aV = bx
f:
	hx = m.G1
	if hx == 0 {
		goto S
	}
	dQ = F
	dR = aT
	dS = ab
T:
	by = dQ
	aX = dR
	aY = aS
	aZ = dS
	a0 = aV
g:
	hy = m.G1
	if hy == 0 {
		goto U
	}
	a1 = by
V:
	hz = m.G1
	if hz == 0 {
		goto W
	}
	bA = a1
X:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(q == 3) != 0 {
		goto Y
	}
Z:
	bB = bA
h:
	hC = m.G1
	if hC != 0 {
		goto aa
	}
	dT = e
ab:
	dU = bB
	ac = e
	dV = aX
	bC = dT
	dW = aZ
	dX = a0
	dY = aa
ac:
	hD = m.G1
	if hD == 0 {
		goto ad
	}
	bF = dU
	d1 = dV
	d2 = dW
ae:
	hG = m.G1
	if bF != 0 {
		goto af
	}
	d3 = 1
ag:
	if d3 != 0 {
		goto ah
	}
ai:
	hJ = m.G1
	if hJ == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
q:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 48
	d9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ek = *(*int32)(unsafe.Add(a, uint32(f)+44))
	el = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = ea
	o = el
	bH = eb
	a3 = ec
	H = ed
	a4 = ee
	bI = ef
	p = eg
	l = eh
	bJ = ei
	a5 = ej
	a6 = ek
	goto r
a:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = am
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = al
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 48
	m.StepsLeft = b
	return
s:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	q = es
	goto t
u:
	eu = m.G0
	bK = eu - 16
	m.G0 = bK
	ev = *(*int32)(unsafe.Add(a, _consts[31]))
	an = ev
	I = 0
	J = bK
	goto v
w:
	if an != 0 {
		b4 = an
		goto A
	}
	ao = J + 12
	goto x
y:
	K = 0
	ey = m.G1
	if ey == 2 {
		goto al
	}
	aq = ao
	bM = K
	bN = K
	bO = K
am:
	eH = m.G1
	if eH == 2 {
		goto an
	}
	bP = K
ao:
	eO = m.G1
	if eO == 0 {
		goto ap
	}
	bV = K
	as = bM
	bW = bN
	at = bO
aq:
	eS = m.G1
	if eS == 0 {
		goto ar
	}
	a9 = bW
as:
	eV = m.G1
	b3 = 0
	if base.B2i32(eV == b3)|base.B2i32(bP == b3) != 0 {
		goto at
	}
i:
	eX = m.G1
	if eX == 0 {
		goto au
	}
j:
	e7 = m.G1
	if e7 == 1 {
		ad = ao
		ae = a3
		af = H
		ag = a4
		ah = I
		ai = p
		aj = l
		ak = a5
		al = a6
		am = 0
		goto a
	}
	goto z
al:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 16
	eC = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	eE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = eD
	bM = eG
	bN = eE
	bO = eF
	goto am
av:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	goto j
an:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bP = eN
	goto ao
ap:
	eP = m.G0
	a7 = eP - 16
	m.G0 = a7
	bQ = *(*int32)(unsafe.Add(a, _consts[32]))
	bR = *(*int32)(unsafe.Add(a, _consts[31]))
	if bR != 0 {
		ar = bR
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = bS
	bT = 0
	bU = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	if bU == bT {
		ar = bT
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	ar = eQ
k:
	eR = *(*int32)(unsafe.Add(a, uint32(bQ+44)))
	bV = base.B2i32(ar != eR)
	as = a7
	bW = ar
	at = bQ
	goto aq
ar:
	if bV == 0 {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[31]))
	if bZ != 0 {
		a8 = bZ
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		a8 = b1
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	a8 = eU
l:
	a9 = a8
	goto as
aw:
	bX = at + 48
	eT = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eT + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY
	goto i
at:
	m.StepsLeft = b - 1
	Fn8976(m, a9, at, aq)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto av
	}
	goto i
au:
	m.G0 = as + 16
	goto j
B:
	ba = 0
	av = *(*int32)(unsafe.Add(a, uint32(G+56)))
	e9 = base.B2i32(av == 6)
	if av == 6 {
		goto ax
	}
	b5 = av
ay:
	b6 = e9
	aw = av
	d = b5
	r = base.B2i32(o&3 != ba)
	s = base.B2i32(o == ba)
	goto C
ax:
	b5 = ba
	goto ay
D:
	if d != 0 {
		goto az
	}
	ct = aw
	cu = H
	cv = I
	cw = p
	cx = l
	cy = 2
aA:
	aC = cy
	bf = ct
	L = cu
	N = cv
	O = cw
	bg = cx
	goto E
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	fb = base.B2i32(b7 != b8)
	if b7 != b8 {
		dU = fb
		ac = aw
		dV = H
		bC = d
		dW = I
		dX = p
		dY = l
		goto ac
	}
	b9 = d + 12
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fc&4 != 0 {
		goto aB
	}
	ax = b9
aC:
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto aD
	}
	cp = p
	cq = l
	cr = 0
aE:
	cs = d + 8
	be = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = cs
	cu = be
	cv = ax
	cw = cp
	cx = cq
	cy = be << (uint(base.B2i32(uint32(be) <= uint32(cr))) % 32)
	goto aA
aB:
	fd = *(*int32)(unsafe.Add(a, uint32(b9)))
	ax = fd
	goto aC
aD:
	ca = ay & 3
	az = 0
	if 4 <= uint32(ay) {
		goto aF
	}
	ce = az
	cf = az
	cg = l
aG:
	bd = ax + cf<<2
	ch = ca
	ci = ce
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bd)))
	cj = base.B2i32(fi != 0)
	ck = cj + ci
	cl = ch - 1
	if cl != 0 {
		bd = bd + 4
		ch = cl
		ci = ck
		goto aH
	}
	cm = ck
	cn = cj
	co = cg
aI:
	cp = cn
	cq = co
	cr = cm << 1
	goto aE
aF:
	bb = ay & -4
	t = ax
	cb = az
	cc = az
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = 0
	cd = 4
	ff = *(*int32)(unsafe.Add(a, uint32(t+cd)))
	fg = *(*int32)(unsafe.Add(a, uint32(t+8)))
	fh = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bc = base.B2i32(fe != aA) + cb + base.B2i32(ff != aA) + base.B2i32(fg != aA) + base.B2i32(fh != aA)
	aB = cc + cd
	if bb != aB {
		t = t + 16
		cb = bc
		cc = aB
		goto aJ
	}
	if ca == 0 {
		cm = bc
		cn = aB
		co = bb
		goto aI
	}
	ce = bc
	cf = aB
	cg = bb
	goto aG
F:
	fk = m.G1
	if fk == 2 {
		goto aK
	}
	cz = c
	cA = c
	u = aC
	cB = c
aL:
	ft = m.G1
	if ft == 2 {
		goto aM
	}
	v = c
aN:
	fA = m.G1
	if fA == 0 {
		goto aO
	}
	P = cz
	Q = cA
	n = cB
aP:
	fB = m.G1
	if Q != 0 {
		goto aQ
	}
	cE = 1
aR:
	if cE != 0 {
		goto aS
	}
	bo = P
	bp = Q
	A = u
aT:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(v == 2) != 0 {
		goto aU
	}
	h = bo
aV:
	g7 = m.G1
	if g7 == 0 {
		goto aW
	}
	aO = bp
	aP = n
aX:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(v == 3) != 0 {
		goto aY
	}
aZ:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(v == 4) != 0 {
		goto a0
	}
	dA = aO
a1:
	he = m.G1
	if he == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dB = 1
	ho = m.G1
	if ho == dB {
		ad = aC
		ae = bf
		af = L
		ag = d
		ah = N
		ai = O
		aj = bg
		ak = r
		al = s
		am = dB
		goto a
	}
	e = bu
	goto G
aK:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aD)))
	fq = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cz = fs
	cA = fq
	u = fp
	cB = fr
	goto aL
b:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = Z
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = X
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = Y
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	bu = 0
	goto c
aM:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	v = fz
	goto aN
aO:
	cC = u << 2
	cD = cC + 12
	P = cD
	Q = base.B2i32(base.B2i32(uint32(cD) < 513) == 0)
	n = cC
	goto aP
aQ:
	cE = fB
	goto aR
aS:
	fC = m.G1
	cF = 0
	if base.B2i32(fC == cF)|base.B2i32(v == cF) != 0 {
		goto a3
	}
	j = P
a4:
	gk = m.G1
	if gk == 0 {
		goto a5
	}
	bm = Q
	bn = u
a6:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(v == 1) != 0 {
		goto a7
	}
a8:
	gn = m.G1
	if gn == 0 {
		bu = j
		goto c
	}
	bo = j
	bp = bm
	A = bn
	goto aT
a3:
	R = 0
	fD = m.G1
	if fD == 2 {
		goto a9
	}
	x = R
	aE = 57626
	aF = P
	cG = R
	cH = R
	cI = R
ba:
	fO = m.G1
	if fO == 2 {
		goto bb
	}
	bh = R
bc:
	fV = m.G1
	if fV == 0 {
		goto bd
	}
	aH = cG
	S = cH
	bi = cI
be:
	f0 = m.G1
	cL = 0
	if base.B2i32(f0 == cL)|base.B2i32(bh == cL) != 0 {
		goto bf
	}
	i = aF
bg:
	f3 = m.G1
	f4 = m.G1
	if f4 != 0 {
		goto bh
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if i&3 != 0 {
		bj = x
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y&31 != 26 {
		bj = y
		goto d
	}
	if y&127002 == 53274 {
		bj = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y & -131078
	cP = y
	cQ = cN
	cR = S
bi:
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	cS = cP
	cT = cQ
	cU = cR
	cV = base.B2i32(f6&64 == 0)
bj:
	if cV != 0 {
		goto bk
	}
	cW = 1
bl:
	if cW != 0 {
		goto bm
	}
bn:
	f9 = m.G1
	if f9 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gj = m.G1
	if gj == 1 {
		V = P
		W = Q
		X = u
		Y = n
		Z = 0
		goto b
	}
	j = c3
	goto a4
a9:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 24
	fH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(w)))
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(w)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = fI
	aE = fN
	aF = fJ
	cG = fK
	cH = fL
	cI = fM
	goto ba
n:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = c2
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bi
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 24
	c3 = 0
	goto m
bb:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	bh = fU
	goto bc
bd:
	fW = m.G0
	aG = fW - 16
	m.G0 = aG
	cJ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cJ
	cK = 12
	fX = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+cK)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+328)))
	aH = aG
	S = fZ
	bi = aG + cK
	goto be
bf:
	cM = 1
	m.StepsLeft = b - 1
	f1 = Fn4354(m, S, x, aE, cM, aF, bi)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cM {
		cY = x
		cZ = aE
		c0 = aF
		c1 = S
		c2 = 0
		goto n
	}
	i = f1
	goto bg
bh:
	cS = x
	cT = aE
	cU = S
	cV = x
	goto bj
d:
	aI = int32(uint32(cN-12) >> 2)
	bk = 127
	f5 = base.B2i32(uint32(aI) < uint32(bk))
	if uint32(aI) < uint32(bk) {
		goto bp
	}
	cO = bk
bq:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = cO<<19 | 1610612736
	cP = bj
	cQ = aI
	cR = f5
	goto bi
bp:
	cO = aI
	goto bq
bk:
	cW = f3
	goto bl
bm:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(bh == 1) != 0 {
		goto br
	}
bs:
	goto bn
br:
	m.StepsLeft = b - 1
	Fn4355(m, i)
	a = m.M
	b = m.StepsLeft
	cX = 1
	f8 = m.G1
	if f8 == cX {
		cY = cS
		cZ = cT
		c0 = i
		c1 = cU
		c2 = cX
		goto n
	}
	goto bs
bo:
	m.G0 = aH + 16
	c3 = i
	goto m
a5:
	c4 = j + 8
	*(*int32)(unsafe.Add(a, uint32(c4))) = u
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bl
	c5 = base.B2i32(n == bl)
	if c5 == bl {
		goto bt
	}
	c7 = c5
bu:
	bm = c4
	bn = c7
	goto a6
bt:
	c6 = j + 12
	base.MemoryFill(m, c6, int32(0), n)
	c7 = c6
	goto bu
a7:
	m.StepsLeft = b - 1
	Fn4371(m, j)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	gm = m.G1
	if gm == c8 {
		V = j
		W = bm
		X = bn
		Y = n
		Z = c8
		goto b
	}
	goto a8
aU:
	T = 0
	gq = m.G1
	if gq == 2 {
		goto bv
	}
	C = T
	aJ = 57626
	aK = 16
	c9 = T
	da = T
	db = T
bw:
	gB = m.G1
	if gB == 2 {
		goto bx
	}
	bq = T
by:
	gI = m.G1
	if gI == 0 {
		goto bz
	}
	aM = c9
	U = da
	br = db
bA:
	gN = m.G1
	de = 0
	if base.B2i32(gN == de)|base.B2i32(bq == de) != 0 {
		goto bB
	}
	k = aK
bC:
	gQ = m.G1
	gR = m.G1
	if gR != 0 {
		goto bD
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if k&3 != 0 {
		bs = C
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D&31 != 26 {
		bs = D
		goto e
	}
	if D&127002 == 53274 {
		bs = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D & -131078
	di = D
	dj = dg
	dk = U
bE:
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	dl = di
	dm = dj
	dn = dk
	do = base.B2i32(gT&64 == 0)
bF:
	if do != 0 {
		goto bG
	}
	dp = 1
bH:
	if dp != 0 {
		goto bI
	}
bJ:
	gW = m.G1
	if gW == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g6 = m.G1
	if g6 == 1 {
		V = bo
		W = bp
		X = A
		Y = n
		Z = 2
		goto b
	}
	h = dw
	goto aV
bv:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 24
	gu = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(B)))
	gw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = gv
	aJ = gA
	aK = gw
	c9 = gx
	da = gy
	db = gz
	goto bw
p:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = dv
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = du
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = br
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	dw = 0
	goto o
bx:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	bq = gH
	goto by
bz:
	gJ = m.G0
	aL = gJ - 16
	m.G0 = aL
	dc = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = dc
	dd = 12
	gK = *(*int32)(unsafe.Add(a, uint32(dc+28)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+dd)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+328)))
	aM = aL
	U = gM
	br = aL + dd
	goto bA
bB:
	df = 1
	m.StepsLeft = b - 1
	gO = Fn4354(m, U, C, aJ, df, aK, br)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == df {
		dr = C
		ds = aJ
		dt = aK
		du = U
		dv = 0
		goto p
	}
	k = gO
	goto bC
bD:
	dl = C
	dm = aJ
	dn = U
	do = C
	goto bF
e:
	aN = int32(uint32(dg-12) >> 2)
	bt = 127
	gS = base.B2i32(uint32(aN) < uint32(bt))
	if uint32(aN) < uint32(bt) {
		goto bL
	}
	dh = bt
bM:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = dh<<19 | 1610612736
	di = bs
	dj = aN
	dk = gS
	goto bE
bL:
	dh = aN
	goto bM
bG:
	dp = gQ
	goto bH
bI:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bq == 1) != 0 {
		goto bN
	}
bO:
	goto bJ
bN:
	m.StepsLeft = b - 1
	Fn4355(m, k)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gV = m.G1
	if gV == dq {
		dr = dl
		ds = dm
		dt = k
		du = dn
		dv = dq
		goto p
	}
	goto bO
bK:
	m.G0 = aM + 16
	dw = k
	goto o
aW:
	*(*int64)(unsafe.Add(a, uint32(h+4))) = 0
	dx = h + 12
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(h)))
	dy = g8 | 262144
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	aO = dy
	aP = dx
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4371(m, h)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		V = h
		W = aO
		X = A
		Y = aP
		Z = 3
		goto b
	}
	goto aZ
a0:
	dz = 4
	m.StepsLeft = b - 1
	hc = Fn4369(m, A, dz)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		V = h
		W = aO
		X = A
		Y = aP
		Z = dz
		goto b
	}
	dA = hc
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = A
	*(*int32)(unsafe.Add(a, uint32(aP))) = dA
	bu = h
	goto c
H:
	dC = e + 12
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if hq&4 != 0 {
		goto bP
	}
	dD = dC
bQ:
	aR = base.B2i32(d == 0)
	aa = dD
	goto I
bP:
	hr = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = hr
	goto bQ
J:
	if aR != 0 {
		by = aR
		aX = L
		aY = d
		aZ = N
		a0 = O
		goto g
	}
	bv = d + 4
	dE = *(*int32)(unsafe.Add(a, uint32(bv)))
	dF = base.B2i32(dE == 0)
	if dE == 0 {
		by = dF
		aX = L
		aY = bv
		aZ = N
		a0 = O
		goto g
	}
	dG = dF
	dH = 0
	aS = bv
	goto K
M:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	F = dK
	aU = base.B2i32(dK == 0)
	goto N
O:
	if aU != 0 {
		aV = aU
		goto f
	}
	dL = e + 4
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM + 1
	*(*int32)(unsafe.Add(a, uint32(aa+dM<<2))) = F
	bw = F & 3
	if bw != 0 {
		aV = bw
		goto f
	}
	bx = bw
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4361(m, e, F)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		ad = F
		ae = e
		af = aT
		ag = aS
		ah = ab
		ai = bx
		aj = aa
		ak = r
		al = s
		am = 2
		goto a
	}
	goto R
S:
	dN = ab + 4
	aW = aT + 1
	dO = *(*int32)(unsafe.Add(a, uint32(aS)))
	dP = base.B2i32(uint32(aW) < uint32(dO))
	if uint32(aW) < uint32(dO) {
		dI = dP
		aT = aW
		ab = dN
		dJ = aV
		goto L
	}
	dQ = dP
	dR = aW
	dS = dN
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(G+56))) = e
	a1 = base.B2i32(e == 0)
	goto V
W:
	if a1 != 0 {
		bB = a1
		goto h
	}
	bz = e & 3
	if bz != 0 {
		bB = bz
		goto h
	}
	bA = bz
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4361(m, G, e)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		ad = bA
		ae = e
		af = aX
		ag = aY
		ah = aZ
		ai = a0
		aj = aa
		ak = r
		al = s
		am = 3
		goto a
	}
	goto Z
aa:
	dT = aY
	goto ab
ad:
	dZ = ac + 12
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if hE&4 != 0 {
		goto bR
	}
	bD = dZ
bS:
	d0 = bC + 4
	bE = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bE + 1
	*(*int32)(unsafe.Add(a, uint32(bD+bE<<2))) = o
	bF = r | s
	d1 = bE
	d2 = bD
	goto ae
bR:
	hF = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bD = hF
	goto bS
af:
	d3 = hG
	goto ag
ah:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(q == 4) != 0 {
		goto bT
	}
bU:
	goto ai
bT:
	m.StepsLeft = b - 1
	Fn4361(m, ac, o)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		ad = bF
		ae = ac
		af = d1
		ag = bC
		ah = d2
		ai = dX
		aj = dY
		ak = r
		al = s
		am = 4
		goto a
	}
	goto bU
aj:
	hK = *(*int32)(unsafe.Add(a, _consts[31]))
	if hK == 0 {
		goto bV
	}
bW:
	m.G0 = J + 16
	goto ak
bV:
	a2 = *(*int32)(unsafe.Add(a, _consts[32]))
	hL = *(*int32)(unsafe.Add(a, uint32(a2+184)))
	hM = *(*int32)(unsafe.Add(a, uint32(a2+44)))
	if hL == hM {
	}
	bG = a2 + 48
	hN = *(*int32)(unsafe.Add(a, uint32(bG)))
	d4 = hN - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = d4
	*(*int32)(unsafe.Add(a, uint32(J+12))) = d4
	hO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hO == 0 {
		goto bX
	}
bY:
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(a2+44))) = 0
	goto bY
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, dy, dz, dA, dB, dC, t, dD, dE, dF, dG, dH, dI, dJ, bU, u int32
	var P, v, bV, bW, bX, dK, dL, dM, dN, dO, dP, dQ, d, dR, dS, bY int32
	var bZ, a8, dT, a9, b0, ba, b1, dU, ad, dV, bb, dW, dX, b2, dY, b3 int32
	var dZ, b4, bc, d0, b5, bd, d1, b6, ae, k, c, n, af, d2, d3, d4 int32
	var b7, be, d5, d6, d7, d8, d9, ag, ea, eb, ec, ed, w, ah, b8, bf int32
	var ee, ef, eg, eh, ei, ej, ek, bg, el, em, ai, en, b9, eo, ep, o int32
	var eq, bh, er, es, ca, et, eu, cb, ev, cc, cd, ce, ew, ex, ey, ez int32
	var eA, eB, aj, eC, eD, eE, bi, eF, cf, ak, eG, eH, al, am, eI, eJ int32
	var eK, eL, eM, eN, an, eO, eP, eQ, eR, ao, bj, bk, bl, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, cg, ch, e0, e1, ci, e2, e3, e4, e5, e6, e7 int32
	var e8, ap, e9, fa, fb, cj, ck, fc, Q, fd, aq, fe, cl, cm, R, S int32
	var ar, ff, fg, as, fh, cn, fi, fj, fk, fl, fm, co, fn, fo, at, cp int32
	var fp, fq, fr, fs, ft, fu, fv, cq, fw, fx, au, av, fy, cr, fz, fA int32
	var cs, fB, fC, fD, fE, fF, fG, fH, ct, fI, fJ, fK, cu, fL, bm, fM int32
	var fN, aw, ax, fO, fP, fQ, fR, fS, fT, ay, fU, fV, fW, fX, az, bn int32
	var bo, bp, fY, fZ, f0, f1, f2, f3, f4, f5, cv, cw, f6, f7, cx, f8 int32
	var f9, ga, gb, gc, gd, ge, aA, gf, gg, gh, cy, gi, cz, gj, gk, cA int32
	var A, B, x, gl, cB, bq, gm, cC, gn, gp, aB, gq, cD, gr, gs, gt int32
	var gu, gv, cE, gw, gx, aC, cF, gy, gz, gA, gB, gC, gD, gE, cG, gF int32
	var gG, aD, aE, gH, cH, gI, gJ, cI, gK, gL, gM, gN, gO, gP, gQ, cJ int32
	var gR, gS, gT, cK, gU, br, gV, gW, aF, T, gX, gY, gZ, g0, g1, g2 int32
	var aG, g3, g4, g5, g6, aH, bs, bt, bu, g7, g8, g9, ha, hb, hc, hd int32
	var he, cL, cM, hf, hg, cN, hh, hi, hj, hk, hl, hm, hn, aI, ho, hp int32
	var hq, cO, hr, bv, hs, C, p, cP, y, bw, ht, aJ, hu, cQ, cR, bx int32
	var by, hv, D, aK, E, hw, cS, hx, hy, hz, hA, hB, cT, hC, hD, aL int32
	var cU, hE, hF, hG, hH, hI, hJ, hK, cV, hL, hM, aM, aN, hN, cW, hO int32
	var hP, cX, hQ, hR, hS, hT, hU, hV, hW, cY, hX, hY, hZ, cZ, h0, bz int32
	var h1, h2, aO, U, h3, h4, h5, h6, h7, h8, aP, h9, ia, ib, ic, aQ int32
	var bA, bB, bC, id, ie, ig, ih, ii, ij, ik, il, c0, c1, im, in, c2 int32
	var io, ip, iq, ir, is, it, iu, aR, iv, iw, ix, c3, iy, bD, iz, l int32
	var F, bE, c4, iA, iB, V, iC, bF, iD, iE, c5, aS, iF, bG, c6, iG int32
	var iH, bH, c7, iI, iJ, bI, c8, iK, iL, c9, aT, iM, bJ, W, bK, iN int32
	var iO, da, db, iP, dc, dd, iQ, aU, q, r, s, iR, iS, X, aV, iT int32
	var de, iU, iV, aW, iW, aX, Y, iX, iY, iZ, bL, i0, aY, i1, i2, i3 int32
	var aZ, Z, i4, i5, i6, bM, i7, df, G, i8, dg, i9, dh, ja, aa, a0 int32
	var H, I, jb, di, jc, jd, je, jf, jg, dj, jh, ji, a1, dk, jj, jk int32
	var jl, jm, jn, jo, jp, dl, jq, jr, a2, a3, js, dm, jt, ju, dn, jv int32
	var jw, jx, jy, jz, jA, jB, do, jC, jD, jE, dp, jF, bN, jG, jH, ab int32
	var ac, jI, jJ, jK, jL, jM, jN, a4, jO, jP, jQ, jR, bO, bP, bQ, bR int32
	var jS, jT, jU, jV, jW, jX, jY, jZ, dq, dr, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, a5, j9, ka, kb, kc, kd, ke, kf, a6, kg, ds, kh, ki int32
	var bS, kj, J, K, L, N, O, kk, dt, du, dv, dw, dx, kl, km, bT int32
	var kn, ko, kp, e, f, g, h, i, j, kq, kr, ks, kt, ku, kv, z int32
	var kw, kx, ky int32
	_ = j0
	a7 = 0
	dy = m.G1
	if dy == 2 {
		goto v
	}
	bU = l0
	u = l1
	P = l2
	v = l3
	bV = l4
	bW = a7
	bX = a7
w:
	dK = m.G1
	if dK == 2 {
		goto x
	}
	d = a7
y:
	dR = m.G1
	if dR == 0 {
		goto z
	}
	ae = bU
	k = u
	c = bV
	n = bW
	af = bX
A:
	d2 = m.G1
	if d2 == 0 {
		goto B
	}
C:
	d4 = m.G1
	b7 = 0
	if base.B2i32(d4 == b7)|base.B2i32(d == b7) != 0 {
		goto D
	}
	cf = ae
E:
	ak = cf
g:
	eG = m.G1
	if eG == 0 {
		goto F
	}
	al = ak
	am = P
G:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	Q = al
I:
	fd = m.G1
	if fd == 0 {
		goto J
	}
	aq = am
K:
	fe = m.G1
	if fe == 0 {
		goto L
	}
	R = Q
	S = aq
	ar = v
M:
	ff = m.G1
	if ff == 0 {
		goto N
	}
	as = ar
O:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 2) != 0 {
		goto P
	}
	bm = S
Q:
	fM = m.G1
	if fM == 0 {
		goto R
	}
	aw = bm
	ax = as
S:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	cz = aw
U:
	gj = m.G1
	if gj == 0 {
		goto V
	}
	cA = n
W:
	A = cz
	B = ax
	x = cA
X:
	gl = m.G1
	if gl == 0 {
		goto Y
	}
	bq = R
Z:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(d == 4) != 0 {
		goto aa
	}
	aB = bq
ab:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
	br = aB
ad:
	gV = m.G1
	if gV == 0 {
		goto ae
	}
	aF = br
	T = k
af:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	bv = aF
ah:
	hs = m.G1
	if hs == 0 {
		J = bv
		K = T
		L = A
		N = B
		O = x
		goto b
	}
	C = bv
	p = T
	cP = A
	y = B
	bw = x
ai:
	ht = m.G1
	if ht != 0 {
		goto aj
	}
	aJ = base.B2i32(C == 2)
ak:
	hu = m.G1
	if hu == 0 {
		goto al
	}
	D = C
	aK = aJ
	E = bw
am:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
	bz = aK
ao:
	h1 = m.G1
	if h1 == 0 {
		goto ap
	}
	aO = p
	U = bz
aq:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(d == 8) != 0 {
		goto ar
	}
	bD = aO
as:
	iz = m.G1
	if iz == 0 {
		goto at
	}
	l = D
	F = bD
	bE = U
	c4 = E
au:
	iA = m.G1
	if iA == 0 {
		goto av
	}
	aU = l
	q = bE
	r = y
	s = c4
aw:
	iR = m.G1
	if iR == 0 {
		goto ax
	}
	X = aU
	aV = F
ay:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 9) != 0 {
		goto az
	}
	aW = aV
aA:
	iW = m.G1
	if iW == 0 {
		goto aB
	}
	aX = X
	Y = aW
aC:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
	bL = aX
aE:
	i0 = m.G1
	if i0 != 0 {
		goto aF
	}
	aY = base.B2i32(bL == 0)
aG:
	i1 = m.G1
	if i1 == 0 {
		goto aH
	}
	aZ = aY
	Z = Y
aI:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
	bM = aZ
aK:
	i7 = m.G1
	if i7 == 0 {
		J = bM
		K = Z
		L = q
		N = r
		O = s
		goto b
	}
	df = bM
	G = Z
aL:
	i8 = m.G1
	if i8 == 0 {
		goto aM
	}
	aa = df
	a0 = q
	H = r
	I = s
aN:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(d == 12) != 0 {
		goto aO
	}
	bN = a0
aP:
	jG = m.G1
	if jG == 0 {
		goto aQ
	}
	ab = G
	ac = bN
aR:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
aT:
	kd = m.G1
	if kd == 0 {
		goto aU
	}
	a6 = aa
aV:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 14) != 0 {
		goto aW
	}
	bS = a6
aX:
	kj = m.G1
	if kj == 0 {
		goto aY
	}
aZ:
	J = bS
	K = ab
	L = ac
	N = H
	O = I
b:
	kk = m.G1
	if kk == 0 {
		goto a0
	}
	dt = J
	du = K
	dv = L
	dw = N
	dx = O
a1:
	kl = m.G1
	if kl == 0 {
		goto a2
	}
	bT = dt
a3:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 15) != 0 {
		goto a4
	}
a5:
	kp = m.G1
	if kp == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 28
	dC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bU = dD
	u = dJ
	P = dE
	v = dF
	bV = dG
	bW = dH
	bX = dI
	goto w
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = j
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = af
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 28
	m.StepsLeft = b
	return 0
x:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	d = dQ
	goto y
z:
	dS = m.G0
	bY = dS - 48
	m.G0 = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bZ&2048 != 0 {
		goto a7
	}
	a8 = 0
	dT = m.G0
	a9 = dT - 16
	m.G0 = a9
	b0 = *(*int32)(unsafe.Add(a, _consts[31]))
	if b0 == a8 {
		goto a8
	}
	ad = b0
a9:
	if ad != 0 {
		goto ba
	}
bb:
	bb = ad
h:
	m.StepsLeft = b - 1
	dW = Fn4342(m, bb)
	a = m.M
	b = m.StepsLeft
	b2 = dW
bc:
	m.StepsLeft = b - 1
	Fn4436(m, b2, u)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + 16
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	b3 = dY
bd:
	if b3&8192 != 0 {
		goto be
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(u+20)))
	b4 = dZ
bf:
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
	if bc&1 != 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	d0 = Fn7835(m, bc)
	a = m.M
	b = m.StepsLeft
	b5 = d0
bh:
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	if bd&1 != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	d1 = Fn7835(m, bd)
	a = m.M
	b = m.StepsLeft
	b6 = d1
bj:
	ae = 2
	k = b4
	c = bY
	n = b5
	af = b6
	goto A
a7:
	b3 = bZ
	goto bd
bk:
	dX = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	b2 = dX
	goto bc
a8:
	ba = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ba
	if ba == 0 {
		bb = a8
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if b1 == 0 {
		bb = a8
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	ad = dU
	goto a9
ba:
	dV = *(*int32)(unsafe.Add(a, _consts[35]))
	if dV == 0 {
		goto bk
	}
	goto bb
be:
	b4 = u + 12
	goto bf
bg:
	b5 = bc<<8 | 14
	goto bh
bi:
	b6 = bd<<8 | 14
	goto bj
B:
	switch P {
	case 0:
		ak = ae
		goto g
	case 1:
		goto bl
	default:
	}
	goto C
bl:
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = d3
	goto g
D:
	be = 0
	d5 = m.G1
	if d5 == 2 {
		goto bm
	}
	w = P
	ah = v
	b8 = be
	bf = be
bn:
	ee = m.G1
	if ee == 2 {
		goto bo
	}
	bg = be
bp:
	el = m.G1
	if el == 0 {
		goto bq
	}
	ai = b8
br:
	en = m.G1
	b9 = 0
	if base.B2i32(en == b9)|base.B2i32(bg == b9) != 0 {
		goto bs
	}
	o = ai
bt:
	eq = m.G1
	if eq != 0 {
		goto bu
	}
	bh = base.B2i32(w <= 0)
bv:
	er = m.G1
	if er == 0 {
		goto bw
	}
bx:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(bg == 1) != 0 {
		goto by
	}
bz:
	eu = m.G1
	if eu == 0 {
		goto bA
	}
c:
	ev = m.G1
	if ev == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eF = m.G1
	if eF == 1 {
		e = ae
		f = k
		g = P
		h = v
		i = n
		j = 0
		goto a
	}
	cf = bi
	goto E
bm:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(ag)))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	w = ea
	ah = ed
	b8 = eb
	bf = ec
	goto bn
i:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ce
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cd
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	bi = 0
	goto d
bo:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bg = ek
	goto bp
bq:
	em = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = em
	goto br
bs:
	m.StepsLeft = b - 1
	eo = Fn2958(m, ai, w)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		cc = ai
		cd = bf
		ce = 0
		goto i
	}
	o = eo
	goto bt
bu:
	bh = bf
	goto bv
bw:
	if bh != 0 {
		goto c
	}
	if ah == 0 {
		goto c
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2962(m, o, 0, w, ah, o)
	a = m.M
	b = m.StepsLeft
	ca = 1
	et = m.G1
	if et == ca {
		cc = o
		cd = bh
		ce = ca
		goto i
	}
	goto bz
bA:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if cb&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(o+12))) = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cb&-4161537 | w<<15
	bi = o
	goto d
bB:
	bi = o
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	al = eH
	am = c + 44
	goto G
H:
	eJ = m.G1
	if eJ == 2 {
		goto bC
	}
	ao = al
	bj = 3569
	bk = 1
	bl = am
bD:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bE
	}
	cg = 0
bF:
	if base.B2i32(eS == 0)|base.B2i32(cg == 0) != 0 {
		goto bG
	}
	ci = ao
bH:
	e2 = m.G1
	if e2 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ck = 1
	fc = m.G1
	if fc == ck {
		e = al
		f = k
		g = am
		h = v
		i = n
		j = ck
		goto a
	}
	Q = cj
	goto I
bC:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	eP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = eO
	bj = eP
	bk = eQ
	bl = eR
	goto bD
bJ:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bl
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	cj = 0
	goto j
bE:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cg = eZ
	goto bF
bG:
	ch = 1
	m.StepsLeft = b - 1
	e0 = Fn8540(m, ao, bj, bk, bl, ch)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == ch {
		goto bJ
	}
	ci = e0
	goto bH
bI:
	cj = ci
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	aq = base.B2i32(Q != n)
	goto K
L:
	if aq != 0 {
		C = Q
		p = k
		cP = aq
		y = v
		bw = n
		goto ai
	}
	cl = k + 4
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	R = cl
	S = cm
	ar = base.B2i32(cm == 2)
	goto M
N:
	if ar != 0 {
		A = S
		B = ar
		x = n
		goto X
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	as = fg
	goto O
P:
	cn = 0
	fi = m.G1
	if fi == 2 {
		goto bK
	}
	at = as
	cp = cn
bL:
	fp = m.G1
	if fp == 2 {
		goto bM
	}
	cq = cn
bN:
	fw = m.G1
	if fw == 0 {
		goto bO
	}
	av = cp
bP:
	fy = m.G1
	cr = 0
	if base.B2i32(fy == cr)|base.B2i32(cq == cr) != 0 {
		goto bQ
	}
	cs = at
bR:
	fB = m.G1
	if fB == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fL = m.G1
	if fL == 1 {
		e = R
		f = k
		g = S
		h = as
		i = n
		j = 2
		goto a
	}
	bm = cu
	goto Q
bK:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	fo = *(*int32)(unsafe.Add(a, uint32(co)+4))
	at = fn
	cp = fo
	goto bL
bT:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = at
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = av
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	cu = 0
	goto k
bM:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cq = fv
	goto bN
bO:
	fx = m.G0
	au = fx - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = S
	av = au
	goto bP
bQ:
	m.StepsLeft = b - 1
	fz = Fn2960(m, 2, av)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bT
	}
	cs = fz
	goto bR
bS:
	m.G0 = av + 16
	cu = cs
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	fN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aw = fN
	ax = c + 36
	goto S
T:
	fP = m.G1
	if fP == 2 {
		goto bU
	}
	az = aw
	bn = 136
	bo = 1
	bp = ax
bV:
	fY = m.G1
	fZ = m.G1
	if fZ == 2 {
		goto bW
	}
	cv = 0
bX:
	if base.B2i32(fY == 0)|base.B2i32(cv == 0) != 0 {
		goto bY
	}
	cx = az
bZ:
	f8 = m.G1
	if f8 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gi = m.G1
	if gi == 1 {
		e = R
		f = k
		g = aw
		h = ax
		i = n
		j = 3
		goto a
	}
	cz = cy
	goto U
bU:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 16
	fT = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(ay)))
	fV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = fU
	bn = fV
	bo = fW
	bp = fX
	goto bV
b1:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bp
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 16
	cy = 0
	goto l
bW:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cv = f5
	goto bX
bY:
	cw = 1
	m.StepsLeft = b - 1
	f6 = Fn8540(m, az, bn, bo, bp, cw)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == cw {
		goto b1
	}
	cx = f6
	goto bZ
b0:
	cy = cx
	goto l
V:
	*(*int64)(unsafe.Add(a, uint32(R))) = 8589934594
	gk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cA = gk
	goto W
Y:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	bq = cB
	goto Z
aa:
	cC = 1
	m.StepsLeft = b - 1
	gn = Fn2960(m, cC, c)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == cC {
		e = bq
		f = k
		g = A
		h = B
		i = x
		j = 4
		goto a
	}
	aB = gn
	goto ab
ac:
	cD = 0
	gr = m.G1
	if gr == 2 {
		goto b2
	}
	aC = aB
	cF = cD
b3:
	gy = m.G1
	if gy == 2 {
		goto b4
	}
	cG = cD
b5:
	gF = m.G1
	if gF == 0 {
		goto b6
	}
	aE = cF
b7:
	gH = m.G1
	cH = 0
	if base.B2i32(gH == cH)|base.B2i32(cG == cH) != 0 {
		goto b8
	}
	cI = aC
b9:
	gK = m.G1
	if gK == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gU = m.G1
	if gU == 1 {
		e = aB
		f = k
		g = A
		h = B
		i = x
		j = 5
		goto a
	}
	br = cK
	goto ad
b2:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cE)))
	gx = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	aC = gw
	cF = gx
	goto b3
cb:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aC
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aE
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 8
	cK = 0
	goto m
b4:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cG = gE
	goto b5
b6:
	gG = m.G0
	aD = gG - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = x
	aE = aD
	goto b7
b8:
	m.StepsLeft = b - 1
	gI = Fn2960(m, 2, aE)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto cb
	}
	cI = gI
	goto b9
ca:
	m.G0 = aE + 16
	cK = cI
	goto m
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = br
	gW = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aF = gW
	T = c + 40
	goto af
ag:
	gY = m.G1
	if gY == 2 {
		goto cc
	}
	aH = aF
	bs = 136
	bt = 1
	bu = T
cd:
	g7 = m.G1
	g8 = m.G1
	if g8 == 2 {
		goto ce
	}
	cL = 0
cf:
	if base.B2i32(g7 == 0)|base.B2i32(cL == 0) != 0 {
		goto cg
	}
	cN = aH
ch:
	hh = m.G1
	if hh == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hr = m.G1
	if hr == 1 {
		e = aF
		f = T
		g = A
		h = B
		i = x
		j = 6
		goto a
	}
	bv = cO
	goto ah
cc:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 16
	g2 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = g3
	bs = g4
	bt = g5
	bu = g6
	goto cd
cj:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bu
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 16
	cO = 0
	goto n
ce:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	cL = he
	goto cf
cg:
	cM = 1
	m.StepsLeft = b - 1
	hf = Fn8540(m, aH, bs, bt, bu, cM)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == cM {
		goto cj
	}
	cN = hf
	goto ch
ci:
	cO = cN
	goto n
aj:
	aJ = cP
	goto ak
al:
	if aJ == 0 {
		goto ck
	}
	cR = aJ
cl:
	bx = p + 4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by == 2 {
		J = bx
		K = p
		L = cR
		N = y
		O = by
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(p+8)))
	D = bx
	aK = hv
	E = by
	goto am
ck:
	cQ = base.B2i32(C != af)
	if C != af {
		l = C
		F = p
		bE = cQ
		c4 = bw
		goto au
	}
	cR = cQ
	goto cl
an:
	cS = 0
	hx = m.G1
	if hx == 2 {
		goto cm
	}
	aL = aK
	cU = cS
cn:
	hE = m.G1
	if hE == 2 {
		goto co
	}
	cV = cS
cp:
	hL = m.G1
	if hL == 0 {
		goto cq
	}
	aN = cU
cr:
	hN = m.G1
	cW = 0
	if base.B2i32(hN == cW)|base.B2i32(cV == cW) != 0 {
		goto cs
	}
	cX = aL
ct:
	hQ = m.G1
	if hQ == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h0 = m.G1
	if h0 == 1 {
		e = D
		f = p
		g = aK
		h = y
		i = E
		j = 7
		goto a
	}
	bz = cZ
	goto ao
cm:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 8
	hB = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(cT)))
	hD = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	aL = hC
	cU = hD
	goto cn
cv:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = 0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aL
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = aN
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 8
	cZ = 0
	goto o
co:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	cV = hK
	goto cp
cq:
	hM = m.G0
	aM = hM - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	aN = aM
	goto cr
cs:
	m.StepsLeft = b - 1
	hO = Fn2960(m, 2, aN)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto cv
	}
	cX = hO
	goto ct
cu:
	m.G0 = aN + 16
	cZ = cX
	goto o
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bz
	h2 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aO = h2
	U = c + 40
	goto aq
ar:
	h4 = m.G1
	if h4 == 2 {
		goto cw
	}
	aQ = aO
	bA = 136
	bB = 1
	bC = U
cx:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto cy
	}
	c0 = 0
cz:
	if base.B2i32(id == 0)|base.B2i32(c0 == 0) != 0 {
		goto cA
	}
	c2 = aQ
cB:
	io = m.G1
	if io == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iy = m.G1
	if iy == 1 {
		e = D
		f = aO
		g = U
		h = y
		i = E
		j = 8
		goto a
	}
	bD = c3
	goto as
cw:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 16
	h8 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ia = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = h9
	bA = ia
	bB = ib
	bC = ic
	goto cx
cD:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = 0
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bC
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 16
	c3 = 0
	goto p
cy:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	c0 = il
	goto cz
cA:
	c1 = 1
	m.StepsLeft = b - 1
	im = Fn8540(m, aQ, bA, bB, bC, c1)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == c1 {
		goto cD
	}
	c2 = im
	goto cB
cC:
	c3 = c2
	goto p
at:
	*(*int64)(unsafe.Add(a, uint32(D))) = 8589934594
	J = D
	K = bD
	L = U
	N = y
	O = E
	goto b
av:
	if l&255 != 14 {
		goto cE
	}
cF:
	V = 0
	iC = m.G0
	bF = iC - 16
	if l == V {
		goto e
	}
	if l&3 != 0 {
		goto e
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l)))
	if iD&31 != 20 {
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l+16)))
	W = iE
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	bK = W + 16
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if iN&32 != 0 {
		goto cG
	}
	da = bK
cH:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	iP = base.B2i32(db == 95)
	if db == 95 {
		dt = iP
		du = F
		dv = bE
		dw = y
		dx = bK
		goto a1
	}
f:
	dc = F + 4
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aU = iQ
	q = dd
	r = base.B2i32(dd != 2)
	s = dc
	goto aw
cE:
	if l == 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)))
	if iB&31 != 20 {
		goto f
	}
	goto cF
e:
	if 44799 < uint32(l) {
		goto cI
	}
	c5 = 8
cJ:
	aS = int32(uint32(l) >> (uint(c5) % 32))
	if aS == 0 {
		bJ = V
		goto r
	}
	iF = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(iF) <= uint32(aS) {
		bJ = V
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = bG
	c6 = bG + 20
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bG+16))))
	if iG&1 == 0 {
		goto cK
	}
	bH = c6
cL:
	c7 = int32(uint32(aS) >> 9)
	iI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(iI) <= uint32(c7) {
		aT = V
		goto s
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(iJ+c7<<2)))
	if bI == 0 {
		aT = V
		goto s
	}
	c8 = bI + 20
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bI+16))))
	if iK&1 != 0 {
		goto cM
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = iL
cN:
	aT = c9 + aS&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bF + 12
	if aT == 0 {
		goto cO
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	bJ = iM
r:
	W = bJ
	goto q
cI:
	c5 = 12
	goto cJ
cK:
	iH = *(*int32)(unsafe.Add(a, uint32(c6)))
	bH = iH
	goto cL
cM:
	c9 = c8
	goto cN
cO:
	W = 0
	goto q
cG:
	iO = *(*int32)(unsafe.Add(a, uint32(bK)))
	da = iO
	goto cH
ax:
	if r != 0 {
		aX = aU
		Y = F
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	iS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iS
	X = F + 8
	aV = c + 16
	goto ay
az:
	de = 1
	m.StepsLeft = b - 1
	iU = Fn2960(m, de, aV)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == de {
		e = X
		f = aV
		g = q
		h = r
		i = s
		j = 9
		goto a
	}
	aW = iU
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	J = X
	K = aW
	L = q
	N = r
	O = s
	goto b
aD:
	m.StepsLeft = b - 1
	iY = Fn3018(m, q, aX)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		e = aX
		f = Y
		g = q
		h = r
		i = s
		j = 10
		goto a
	}
	bL = iY
	goto aE
aF:
	aY = bL
	goto aG
aH:
	if aY != 0 {
		df = aY
		G = Y
		goto aL
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = i2
	Z = i3
	goto aI
aJ:
	m.StepsLeft = b - 1
	i5 = Fn2972(m, aZ, Z)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		e = aZ
		f = Z
		g = q
		h = r
		i = s
		j = 11
		goto a
	}
	bM = i5
	goto aK
aM:
	dg = G + 8
	i9 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = G + 4
	ja = *(*int32)(unsafe.Add(a, uint32(dh)))
	aa = dh
	a0 = ja
	H = i9
	I = dg
	goto aN
aO:
	di = 0
	jc = m.G1
	if jc == 2 {
		goto cP
	}
	a1 = H
	dk = di
cQ:
	jj = m.G1
	if jj == 2 {
		goto cR
	}
	dl = di
cS:
	jq = m.G1
	if jq == 0 {
		goto cT
	}
	a3 = dk
cU:
	js = m.G1
	dm = 0
	if base.B2i32(js == dm)|base.B2i32(dl == dm) != 0 {
		goto cV
	}
	dn = a1
cW:
	jv = m.G1
	if jv == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jF = m.G1
	if jF == 1 {
		e = aa
		f = G
		g = a0
		h = H
		i = I
		j = 12
		goto a
	}
	bN = dp
	goto aP
cP:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 8
	jg = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = *(*int32)(unsafe.Add(a, uint32(dj)))
	ji = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	a1 = jh
	dk = ji
	goto cQ
cY:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = 0
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a1
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = a3
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 8
	dp = 0
	goto t
cR:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	dl = jp
	goto cS
cT:
	jr = m.G0
	a2 = jr - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a0
	a3 = a2
	goto cU
cV:
	m.StepsLeft = b - 1
	jt = Fn2960(m, 2, a3)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		goto cY
	}
	dn = jt
	goto cW
cX:
	m.G0 = a3 + 16
	dp = dn
	goto t
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bN
	jH = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ab = jH
	ac = c + 36
	goto aR
aS:
	jJ = m.G1
	if jJ == 2 {
		goto cZ
	}
	bO = ab
	bP = 136
	bQ = 1
	bR = ac
c0:
	jS = m.G1
	jT = m.G1
	if jT == 2 {
		goto c1
	}
	dq = 0
c2:
	if base.B2i32(jS == 0)|base.B2i32(dq == 0) != 0 {
		goto c3
	}
c4:
	j2 = m.G1
	if j2 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kc = m.G1
	if kc == 1 {
		e = aa
		f = ab
		g = ac
		h = H
		i = I
		j = 13
		goto a
	}
	goto aT
cZ:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 16
	jN = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(a4)))
	jP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	bO = jO
	bP = jP
	bQ = jQ
	bR = jR
	goto c0
c5:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = 0
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bR
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 16
	goto u
c1:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	dq = jZ
	goto c2
c3:
	dr = 1
	m.StepsLeft = b - 1
	j0 = Fn8540(m, bO, bP, bQ, bR, dr)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == dr {
		goto c5
	}
	goto c4
aU:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kf
	a6 = c + 32
	goto aV
aW:
	ds = 1
	m.StepsLeft = b - 1
	kh = Fn2960(m, ds, a6)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == ds {
		e = a6
		f = ab
		g = ac
		h = H
		i = I
		j = 14
		goto a
	}
	bS = kh
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(I))) = bS
	goto aZ
a0:
	m.G0 = c + 48
	m.StepsLeft = b
	return 2
a2:
	km = *(*int32)(unsafe.Add(a, _consts[30]))
	bT = km
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3887(m, bT, 16894848, 0)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		e = bT
		f = du
		g = dv
		h = dw
		i = dx
		j = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4295(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, f4, f5, f6, f7, f8, A, f9, ga, gb, gc, gd, ge, gf, t, ds int32
	var aa, ab, o, ac, dt, gg, gh, gi, gj, gk, gl, gm, d, gn, gp, du int32
	var Q, w, gq, gr, dv, dw, aP, bT, q, gs, ad, dx, bU, bV, bW, gt int32
	var dy, gu, gv, r, dz, gw, dA, gx, bX, gy, G, ae, gz, dB, gA, aQ int32
	var gB, gC, gD, gE, gF, aR, gG, gH, gI, gJ, H, dC, dD, dE, gK, gL int32
	var gM, gN, gO, gP, gQ, dF, gR, gS, bY, dG, af, gT, gU, bZ, aS, b0 int32
	var b1, gV, dH, gW, gX, aT, gY, dI, gZ, g0, b2, g1, g2, g3, g4, g5 int32
	var g6, aU, g7, g8, g9, dJ, dK, ha, b3, hb, ag, hc, aV, hd, he, hf int32
	var hg, hh, ah, hi, hj, hk, hl, hm, b4, aW, dL, b5, dM, hn, ho, hp int32
	var hq, hr, hs, ht, b6, hu, dN, b7, b8, b9, hv, dO, hw, hx, R, hy int32
	var dP, hz, hA, dQ, ca, hB, dR, hC, hD, dS, dT, dU, hE, hF, hG, hH int32
	var hI, hJ, ai, hK, hL, hM, dV, hN, cb, hO, e, aX, hP, dW, aj, hQ int32
	var hR, hS, hT, hU, ak, hV, hW, hX, hY, hZ, aY, dX, dY, dZ, d0, h0 int32
	var h1, h2, h3, h4, h5, h6, aZ, h7, h8, d1, d2, d3, cc, h9, ia, al int32
	var am, an, a0, ib, d4, a1, ic, d5, id, ie, ao, ig, d6, S, d7, ih int32
	var d8, a2, ii, ij, d9, ik, T, il, cd, im, ea, in, io, ce, ip, iq int32
	var eb, ir, cf, cg, ch, ci, is, it, iu, iv, iw, ix, ap, iy, iz, iA int32
	var ec, iB, aq, iC, iD, iE, c, iF, a3, iG, iH, iI, iJ, iK, a4, iL int32
	var iM, iN, iO, I, ed, ee, ef, iP, iQ, iR, iS, iT, iU, iV, eg, iW int32
	var iX, cj, eh, ar, iY, iZ, ck, a5, cl, cm, i0, ei, i1, i2, a6, i3 int32
	var ej, i4, i5, cn, i6, i7, i8, i9, ja, jb, a7, jc, jd, je, ek, jf int32
	var a8, jg, el, jh, ji, jj, jk, jl, co, jm, jn, jo, cp, as, cq, jp int32
	var jq, jr, js, jt, ju, jv, cr, jw, jx, a9, jy, em, en, jz, jA, ba int32
	var jB, jC, cs, jD, jE, eo, jF, ep, jG, eq, er, es, jH, jI, jJ, jK int32
	var jL, jM, ct, jN, jO, jP, et, jQ, cu, jR, eu, jS, jT, cv, jU, ev int32
	var jV, jW, jX, jY, jZ, cw, j0, j1, j2, cx, at, cy, j3, j4, j5, j6 int32
	var j7, j8, j9, cz, ka, kb, bb, kc, ew, ex, kd, ke, bc, kf, kg, cA int32
	var kh, ki, ey, kj, ez, kk, eA, eB, eC, kl, km, kn, ko, kp, kq, cB int32
	var kr, ks, kt, eD, ku, cC, kv, eE, kw, kx, cD, ky, bd, kz, kA, kB int32
	var kC, kD, be, kE, kF, kG, x, au, eF, kH, kI, kJ, kK, kL, kM, kN int32
	var av, kO, U, kP, kQ, eG, eH, eI, V, W, kR, cE, eJ, kS, eK, kT int32
	var kU, kV, eL, kW, bf, kX, eM, eN, cF, kY, kZ, eO, k0, cG, k1, X int32
	var aw, ax, k2, k3, k4, eP, eQ, eR, k5, k6, cH, k7, k8, k9, bg, bh int32
	var bi, bj, la, lb, lc, ld, le, lf, bk, lg, lh, li, cI, lj, J, lk int32
	var bl, ll, eS, lm, ln, eT, lo, bm, lp, eU, lq, lr, ls, lt, lu, bn int32
	var lv, lw, lx, ly, cJ, cK, ay, eV, lz, lA, lB, lC, lD, lE, lF, eW int32
	var lG, lH, cL, cM, lI, eX, lJ, lK, eY, lL, lM, lN, lO, lP, lQ, lR int32
	var bo, lS, lT, lU, eZ, lV, e0, lW, e1, e2, u, cN, Y, s, lX, lY int32
	var lZ, e3, l1, l2, bp, l3, e4, l4, l5, l6, l7, l8, cO, l9, ma, mb int32
	var cP, az, cQ, mc, md, me, mf, mg, mh, mi, cR, mj, mk, bq, ml, e5 int32
	var e6, mm, mn, br, mo, mp, cS, mq, mr, e7, ms, e8, mt, e9, fa, fb int32
	var mu, mv, mw, mx, my, mz, cT, mA, mB, mC, fc, mD, cU, mE, fd, mF int32
	var mG, fe, mH, mI, bs, mJ, mK, mL, B, mM, aA, mN, aB, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, bt, mX, mY, mZ, m0, m1, m2, m3, m4, ff int32
	var fg, m5, m6, fh, m7, m8, m9, na, nb, nc, fi, nd, ne, nf, ng, nh int32
	var fj, ni, fk, aC, nj, nk, fl, nl, nm, nn, no, np, bu, nq, nr, ns int32
	var nt, cV, cW, aD, fm, nu, nv, nw, nx, ny, nz, nA, fn, nB, nC, cX int32
	var cY, nD, fo, nE, nF, fp, nG, nH, nI, nJ, nK, nL, nM, bv, nN, nO int32
	var nP, fq, nQ, cZ, nR, fr, C, nS, bw, nT, fs, nU, nV, ft, nW, bx int32
	var nX, fu, nY, nZ, n0, n1, n2, by, n3, n4, n5, n6, c0, c1, aE, fv int32
	var n7, n8, n9, oa, ob, oc, od, fw, oe, of, c2, c3, og, fx, oh, oi int32
	var fy, oj, ok, ol, om, on, oo, op, bz, oq, or, os, fz, ot, c4, ou int32
	var c5, aF, ov, c6, ow, ox, oy, oz, oA, c7, oB, oC, oD, bA, bB, aG int32
	var oE, oF, oG, oH, oI, oJ, oK, D, oL, fA, c8, oM, oN, bC, oO, oP int32
	var fB, oQ, v, oR, oS, aH, oT, fC, oU, oV, oW, fD, Z, oX, oY, c9 int32
	var oZ, fE, fF, bD, o0, o1, o2, bE, o3, aI, da, o4, o5, o6, aJ, o7 int32
	var o8, db, o9, pa, pb, dc, pc, fG, fH, fI, pd, pe, pf, fJ, bF, pg int32
	var K, L, N, O, ph, pi, pj, pk, pl, pm, dd, pn, po, pp, fK, pq int32
	var bG, pr, de, ps, pt, pu, pv, pw, df, px, py, pz, dg, z, fL, pA int32
	var pB, pC, pD, pE, pF, pG, dh, pH, pI, di, fM, bH, pJ, pK, pL, fN int32
	var pM, pN, dj, pO, dk, pP, pQ, fO, pR, pS, fP, fQ, pT, pU, pV, pW int32
	var pX, pY, dl, pZ, p0, p1, p2, dm, aK, p3, fR, bI, fS, dn, do, dp int32
	var p4, fT, p5, p6, fU, fV, fW, fX, dq, fY, fZ, p7, aL, bJ, bK, bL int32
	var bM, bN, p8, p9, qa, f, g, h, i, j, k, l, qb, qc, qd, qe int32
	var qf, qg, E, qh, qi, qj int32
	var qk, p, ql, P, dr, bO, aM, f0, bP, qm, f1, bQ, y, qn, f2, aN int64
	var bR, aO, f3, bS, n int64
	_ = pQ
	F = 0
	f4 = m.G1
	if f4 == 2 {
		goto I
	}
	t = l0
	ds = F
	aa = F
	ab = F
	o = F
	ac = F
	dt = F
	p = 0
J:
	gg = m.G1
	if gg == 2 {
		goto K
	}
	d = F
L:
	gn = m.G1
	if gn == 0 {
		goto M
	}
	Q = ds
	w = dt
N:
	gq = m.G1
	if gq == 0 {
		goto O
	}
	aP = Q
	bT = ab
	q = ac
P:
	gs = m.G1
	if gs == 0 {
		goto Q
	}
	bV = aa
	bW = bT
R:
	gt = m.G1
	dy = 0
	if base.B2i32(gt == dy)|base.B2i32(d == dy) != 0 {
		goto S
	}
T:
	gv = m.G1
	if gv == 0 {
		goto U
	}
	r = bV
	dz = bW
V:
	gw = m.G1
	if gw == 0 {
		goto W
	}
	G = aP
	ae = dz
X:
	gz = m.G1
	if G != 0 {
		goto Y
	}
	dB = 1
Z:
	if dB != 0 {
		goto aa
	}
	e = t
	aX = ae
ab:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	aq = G
ad:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(d == 4) != 0 {
		goto ae
	}
	c = aX
af:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	a8 = aq
ah:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
	cu = a8
aj:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(d == 7) != 0 {
		goto ak
	}
	cv = cu
al:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
	cC = cv
an:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(d == 9) != 0 {
		goto ao
	}
	cD = cC
ap:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(d == 10) != 0 {
		goto aq
	}
	J = q
ar:
	lk = m.G1
	if lk != 0 {
		goto as
	}
	bl = base.B2i32(J&1 == 0)
at:
	ll = m.G1
	if bl|ll == 0 {
		goto au
	}
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(d == 11) != 0 {
		goto av
	}
	f1 = p
aw:
	eT = bl
	bQ = f1
ax:
	lo = m.G1
	if lo == 0 {
		goto ay
	}
	bm = eT
az:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
	e0 = bm
aB:
	lW = m.G1
	if lW == 0 {
		goto aC
	}
	e1 = e0
	e2 = J
aD:
	u = e1
	cN = r
	Y = o
	s = e2
	y = bQ
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 13) != 0 {
		goto aF
	}
	e3 = cN
aG:
	l1 = m.G1
	if l1 == 0 {
		goto aH
	}
	bp = e3
aI:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(d == 14) != 0 {
		goto aJ
	}
	cU = bp
aK:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(d == 15) != 0 {
		goto aL
	}
	fe = cU
aM:
	mH = m.G1
	if mH == 0 {
		goto aN
	}
	bs = fe
aO:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(d == 16) != 0 {
		goto aP
	}
	B = Y
aQ:
	mM = m.G1
	if mM != 0 {
		goto aR
	}
	aA = u - 2
aS:
	mN = m.G1
	if mN == 0 {
		goto aT
	}
	aB = aA
aU:
	mO = m.G1
	if mO|aB != 0 {
		goto aV
	}
	aC = B >> 1
aW:
	nj = m.G1
	if nj == 0 {
		goto aX
	}
aY:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(d == 18) != 0 {
		goto aZ
	}
	cZ = aB
a0:
	nR = m.G1
	if nR == 0 {
		dm = cZ
		aK = aC
		aO = y
		goto k
	}
	fr = cZ
	C = aC
a1:
	nS = m.G1
	if nS != 0 {
		goto a2
	}
	bw = base.B2i32(C&1 == 0)
a3:
	nT = m.G1
	if bw|nT == 0 {
		goto a4
	}
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(d == 19) != 0 {
		goto a5
	}
	f2 = y
a6:
	ft = bw
	aN = f2
a7:
	nW = m.G1
	if nW == 0 {
		goto a8
	}
	bx = ft
a9:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(d == 20) != 0 {
		goto ba
	}
	c4 = bx
bb:
	ou = m.G1
	if ou == 0 {
		dm = c4
		aK = C
		aO = aN
		goto k
	}
	c5 = c4
	aF = C
	bR = aN
bc:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(d == 21) != 0 {
		goto bd
	}
	bG = c5
be:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(d == 22) != 0 {
		goto bf
	}
bg:
	dm = bG
	aK = aF
	aO = bR
k:
	p3 = m.G1
	if p3 == 0 {
		goto bh
	}
	dn = u
	do = dm
	dp = s
bi:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(d == 23) != 0 {
		goto bj
	}
	fU = e
bk:
	fV = fU
	fW = dn
	fX = do
	dq = c
	fY = aK
	fZ = dp
	f3 = aO
bl:
	p7 = m.G1
	if p7 == 0 {
		goto bm
	}
	aL = fV
	bJ = fW
	bK = fX
	bL = dq
	bM = fY
	bN = fZ
	bS = f3
f:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(d == 24) != 0 {
		goto bn
	}
bo:
	qa = m.G1
	if qa == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 36
	f8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ga = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+24))
	qk = *(*int64)(unsafe.Add(a, uint32(A)+28))
	gf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t = f9
	ds = gf
	aa = ga
	ab = gb
	o = gd
	ac = gc
	dt = ge
	p = qk
	goto J
a:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = l
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(E)+28)) = n
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 36
	m.StepsLeft = b
	return 0
K:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	d = gm
	goto L
M:
	gp = m.G0
	du = gp + -64
	m.G0 = du
	Q = base.B2i32(t == 0)
	w = du
	goto N
O:
	if Q != 0 {
		aL = t
		bJ = Q
		bK = aa
		bL = ab
		bM = o
		bN = ac
		bS = p
		goto f
	}
	if t&3 != 0 {
		aL = t
		bJ = Q
		bK = aa
		bL = ab
		bM = o
		bN = ac
		bS = p
		goto f
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if gr&31 != 12 {
		aL = t
		bJ = Q
		bK = aa
		bL = ab
		bM = o
		bN = ac
		bS = p
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(t+16)))
	dw = dv & -2
	aP = dw
	bT = dw
	q = dv
	goto P
Q:
	ad = bT
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = base.B2i32(ad == 17959160)
	if ad == 17959160 {
		r = dx
		dz = ad
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if bU != 0 {
		ad = bU
		goto bq
	}
	bV = dx
	bW = bU
	goto R
S:
	m.StepsLeft = b - 1
	Fn3913(m, aP, 17959160)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = t
		g = aP
		h = bV
		i = bW
		j = o
		k = q
		n = p
		l = 0
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dA = t + 20
	if q&1 == 0 {
		goto br
	}
	bX = dA
bs:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bX+144))))
	G = gy
	ae = bX
	goto X
br:
	gx = *(*int32)(unsafe.Add(a, uint32(dA)))
	bX = gx
	goto bs
Y:
	dB = gz
	goto Z
aa:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 1) != 0 {
		goto bt
	}
	b3 = t
bu:
	hb = m.G1
	if hb == 0 {
		goto bv
	}
	ag = b3
bw:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(d == 2) != 0 {
		goto bx
	}
	cb = ae
by:
	hO = m.G1
	if hO == 0 {
		fV = ag
		fW = G
		fX = r
		dq = cb
		fY = o
		fZ = q
		f3 = p
		goto bl
	}
	e = ag
	aX = cb
	goto ab
bt:
	aQ = 0
	gB = m.G1
	if gB == 2 {
		goto bz
	}
	H = t
	dC = aQ
	dD = aQ
	dE = aQ
bA:
	gK = m.G1
	if gK == 2 {
		goto bB
	}
	dF = aQ
bC:
	gR = m.G1
	if gR == 0 {
		goto bD
	}
	bZ = H
	aS = dC
	b0 = dD
	b1 = dE
bE:
	gV = m.G1
	dH = 0
	if base.B2i32(gV == dH)|base.B2i32(dF == dH) != 0 {
		goto bF
	}
	aT = aS
bG:
	gY = m.G1
	if gY == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dK = 1
	ha = m.G1
	if ha == dK {
		f = t
		g = G
		h = r
		i = ae
		j = o
		k = q
		n = p
		l = dK
		goto a
	}
	b3 = dJ
	goto bu
bz:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aR)))
	gH = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	H = gG
	dC = gH
	dD = gJ
	dE = gI
	goto bA
bI:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	dJ = 0
	goto l
bB:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	dF = gQ
	goto bC
bD:
	gS = m.G0
	bY = gS - 16
	m.G0 = bY
	if H == 0 {
		goto m
	}
	if H&3 != 0 {
		goto m
	}
	af = H + 4
c:
	gT = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	gU = Fn5947(m, gT)
	a = m.M
	b = m.StepsLeft
	bZ = 0
	aS = gU
	b0 = bY + 15
	b1 = bY
	goto bE
m:
	switch H {
	case 0:
		af = 18728596
		goto c
	default:
	case 2:
		goto bJ
	case 6:
		goto bK
	}
	if H&1 != 0 {
		goto bL
	}
	dG = 18730076
bM:
	af = dG
	goto c
bK:
	af = 18728592
	goto c
bJ:
	af = 18728588
	goto c
bL:
	dG = 18728524
	goto bM
bF:
	m.StepsLeft = b - 1
	gW = Fn8321(m, aS, b0, 4561)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto bI
	}
	aT = gW
	goto bG
bH:
	if aT == 2 {
		b2 = bZ
		goto n
	}
	dI = aT + 16
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if gZ&32 == 0 {
		b2 = dI
		goto n
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(dI)))
	b2 = g0
n:
	m.G0 = b1 + 16
	dJ = b2
	goto l
bv:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = b3
	ag = w + 48
	goto bw
bx:
	aV = 0
	hd = m.G1
	if hd == 2 {
		goto bN
	}
	b4 = 16938365
	aW = ag
	dL = aV
	b5 = aV
	dM = aV
bO:
	hn = m.G1
	if hn == 2 {
		goto bP
	}
	b6 = aV
bQ:
	hu = m.G1
	if hu == 0 {
		goto bR
	}
	b8 = dL
	b9 = dM
bS:
	hv = m.G1
	dO = 0
	if base.B2i32(hv == dO)|base.B2i32(b6 == dO) != 0 {
		goto bT
	}
	R = b8
bU:
	hy = m.G1
	if hy == 0 {
		goto bV
	}
	ca = b5
bW:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(b6 == 1) != 0 {
		goto bX
	}
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hN = m.G1
	if hN == 1 {
		f = ag
		g = G
		h = r
		i = ae
		j = o
		k = q
		n = p
		l = 2
		goto a
	}
	cb = dV
	goto by
bN:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 20
	hh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	b4 = hi
	aW = hm
	dL = hj
	b5 = hk
	dM = hl
	goto bO
p:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = dU
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = b9
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 20
	dV = 0
	goto o
bP:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	b6 = ht
	goto bQ
bR:
	dN = m.G0
	b7 = dN - 16
	m.G0 = b7
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = aW
	b8 = dN
	b9 = b7
	goto bS
bT:
	m.StepsLeft = b - 1
	hw = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		dS = b8
		dT = b5
		dU = 0
		goto p
	}
	R = hw
	goto bU
bV:
	dP = R + 16
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if hz&32 != 0 {
		goto b0
	}
	dQ = dP
b1:
	ca = dQ
	goto bW
b0:
	hA = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = hA
	goto b1
bX:
	m.StepsLeft = b - 1
	Fn7335(m, R, ca, b4, aW)
	a = m.M
	b = m.StepsLeft
	dR = 1
	hC = m.G1
	if hC == dR {
		dS = R
		dT = ca
		dU = dR
		goto p
	}
	goto bY
bZ:
	m.G0 = b9 + 16
	dV = R
	goto o
ac:
	dW = 2
	aj = 0
	hQ = m.G1
	if hQ == dW {
		goto b2
	}
	aY = dW
	dX = aj
	dY = aj
	dZ = aj
	d0 = aj
b3:
	h0 = m.G1
	if h0 == 2 {
		goto b4
	}
	aZ = aj
b5:
	h7 = m.G1
	if h7 == 0 {
		goto b6
	}
	al = dX
	am = dY
	an = dZ
	a0 = d0
b7:
	ib = m.G1
	if ib == 0 {
		goto b8
	}
	a1 = aY
b9:
	ic = m.G1
	d5 = 0
	if base.B2i32(ic == d5)|base.B2i32(aZ == d5) != 0 {
		goto ca
	}
	ao = al
cb:
	ig = m.G1
	if ig == 0 {
		goto cc
	}
	S = a1
	d7 = ao
cd:
	ih = m.G1
	if ih == 0 {
		goto ce
	}
	a2 = d7
cf:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(aZ == 1) != 0 {
		goto cg
	}
	T = a2
ch:
	il = m.G1
	if il == 0 {
		goto ci
	}
	cd = am
cj:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(aZ == 2) != 0 {
		goto ck
	}
	ce = S
cl:
	ip = m.G1
	if ip == 0 {
		goto cm
	}
cn:
	eb = T
co:
	ir = m.G1
	if ir == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iB = m.G1
	if iB == 1 {
		f = e
		g = G
		h = r
		i = aX
		j = o
		k = q
		n = p
		l = 3
		goto a
	}
	aq = ec
	goto ad
b2:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 20
	hU = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(ak)))
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aY = hV
	dX = hZ
	dY = hW
	dZ = hX
	d0 = hY
	goto b3
g:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = ci
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cf
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = a0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	ec = 0
	goto q
b4:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	aZ = h6
	goto b5
b6:
	h8 = m.G0
	d1 = h8 - 16
	m.G0 = d1
	d2 = aY + 17
	d3 = 24
	if uint32(d3) < uint32(d2) {
		goto cq
	}
	cc = d3
cr:
	m.StepsLeft = b - 1
	h9 = Fn4472(m, cc)
	a = m.M
	b = m.StepsLeft
	ia = *(*int32)(unsafe.Add(a, _consts[38]))
	al = base.B2i32(h9 == 0)
	am = cc
	an = d1
	a0 = ia
	goto b7
cq:
	cc = d2
	goto cr
b8:
	if al != 0 {
		S = aY
		d7 = al
		goto cd
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = d4
	a1 = d4
	goto b9
ca:
	m.StepsLeft = b - 1
	id = Fn4356(m, a1, a0, 5, am)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		cf = a1
		cg = al
		ch = am
		ci = 0
		goto g
	}
	ao = id
	goto cb
cc:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+16))) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = d6
	eb = ao
	goto co
ce:
	d8 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = d8
	a2 = d8
	goto cf
cg:
	m.StepsLeft = b - 1
	ij = Fn4356(m, a2, a0, 8197, 24)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	ik = m.G1
	if ik == d9 {
		cf = S
		cg = a2
		ch = am
		ci = d9
		goto g
	}
	T = ij
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(T+20))) = S
	*(*int64)(unsafe.Add(a, uint32(T+12))) = 0
	cd = T + 16
	goto cj
ck:
	ea = 1
	m.StepsLeft = b - 1
	in = Fn4508(m, S, ea)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == ea {
		cf = S
		cg = T
		ch = cd
		ci = 2
		goto g
	}
	ce = in
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(iq)
	goto cn
cp:
	m.G0 = an + 16
	ec = eb
	goto q
ae:
	m.StepsLeft = b - 1
	iD = Fn7455(m, aq, 16939952, 2)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		f = e
		g = aq
		h = r
		i = aX
		j = o
		k = q
		n = p
		l = 4
		goto a
	}
	c = iD
	goto af
ag:
	a3 = 0
	iG = m.G1
	if iG == 2 {
		goto cs
	}
	I = e
	ed = a3
	ee = a3
	ef = a3
ct:
	iP = m.G1
	if iP == 2 {
		goto cu
	}
	eg = a3
cv:
	iW = m.G1
	if iW == 0 {
		goto cw
	}
	ck = I
	a5 = ed
	cl = ee
	cm = ef
cx:
	i0 = m.G1
	ei = 0
	if base.B2i32(i0 == ei)|base.B2i32(eg == ei) != 0 {
		goto cy
	}
	a6 = a5
cz:
	i3 = m.G1
	if i3 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jf = m.G1
	if jf == 1 {
		f = e
		g = aq
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 5
		goto a
	}
	a8 = ek
	goto ah
cs:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 16
	iK = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(a4)))
	iM = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	I = iL
	ed = iM
	ee = iO
	ef = iN
	goto ct
cB:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = 0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ck
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cl
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 16
	ek = 0
	goto r
cu:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	eg = iV
	goto cv
cw:
	iX = m.G0
	cj = iX - 16
	m.G0 = cj
	if I == 0 {
		goto s
	}
	if I&3 != 0 {
		goto s
	}
	ar = I + 4
d:
	iY = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	iZ = Fn5947(m, iY)
	a = m.M
	b = m.StepsLeft
	ck = 0
	a5 = iZ
	cl = cj + 15
	cm = cj
	goto cx
s:
	switch I {
	case 0:
		ar = 18728596
		goto d
	default:
	case 2:
		goto cC
	case 6:
		goto cD
	}
	if I&1 != 0 {
		goto cE
	}
	eh = 18730076
cF:
	ar = eh
	goto d
cD:
	ar = 18728592
	goto d
cC:
	ar = 18728588
	goto d
cE:
	eh = 18728524
	goto cF
cy:
	m.StepsLeft = b - 1
	i1 = Fn8321(m, a5, cl, 4561)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		goto cB
	}
	a6 = i1
	goto cz
cA:
	if a6 == 2 {
		cn = ck
		goto t
	}
	ej = a6 + 16
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if i4&32 == 0 {
		cn = ej
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	cn = i5
t:
	m.G0 = cm + 16
	ek = cn
	goto r
ai:
	el = 0
	jh = m.G1
	if jh == 2 {
		goto cG
	}
	cp = c
	as = a8
	cq = el
cH:
	jp = m.G1
	if jp == 2 {
		goto cI
	}
	cr = el
cJ:
	jw = m.G1
	if jw == 0 {
		goto cK
	}
	a9 = cp
cL:
	jy = m.G1
	em = 0
	if base.B2i32(jy == em)|base.B2i32(cr == em) != 0 {
		goto cM
	}
cN:
	jA = m.G1
	if jA == 0 {
		goto cO
	}
	ba = a9
cP:
	jB = m.G1
	if jB == 0 {
		goto cQ
	}
	cs = cq
cR:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(cr == 1) != 0 {
		goto cS
	}
	ep = ba
cT:
	jG = m.G1
	if jG == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jQ = m.G1
	if jQ == 1 {
		f = e
		g = a8
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 6
		goto a
	}
	cu = et
	goto aj
cG:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 12
	jl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(co)))
	jn = *(*int32)(unsafe.Add(a, uint32(co)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cp = jm
	as = jn
	cq = jo
	goto cH
v:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = es
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = eq
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = er
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 12
	et = 0
	goto u
cI:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	cr = jv
	goto cJ
cK:
	if as != 0 {
		ba = cp
		goto cP
	}
	jx = *(*int32)(unsafe.Add(a, _consts[29]))
	a9 = jx
	goto cL
cM:
	en = 0
	m.StepsLeft = b - 1
	Fn3887(m, a9, 16844581, en)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		eq = a9
		er = cq
		es = en
		goto v
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	jC = Fn9743(m, as)
	a = m.M
	b = m.StepsLeft
	cs = jC
	goto cR
cS:
	m.StepsLeft = b - 1
	jE = Fn7455(m, ba, as, cs)
	a = m.M
	b = m.StepsLeft
	eo = 1
	jF = m.G1
	if jF == eo {
		eq = ba
		er = cs
		es = eo
		goto v
	}
	ep = jE
	goto cT
cU:
	et = ep
	goto u
ak:
	eu = 1
	m.StepsLeft = b - 1
	jS = Fn7455(m, c, 16990496, eu)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == eu {
		f = e
		g = cu
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 7
		goto a
	}
	cv = jS
	goto al
am:
	ev = 0
	jV = m.G1
	if jV == 2 {
		goto cV
	}
	cx = c
	at = 16783896
	cy = ev
cW:
	j3 = m.G1
	if j3 == 2 {
		goto cX
	}
	cz = ev
cY:
	ka = m.G1
	if ka == 0 {
		goto cZ
	}
	bb = cx
c0:
	kc = m.G1
	ew = 0
	if base.B2i32(kc == ew)|base.B2i32(cz == ew) != 0 {
		goto c1
	}
c2:
	ke = m.G1
	if ke == 0 {
		goto c3
	}
	bc = bb
c4:
	kf = m.G1
	if kf == 0 {
		goto c5
	}
	cA = cy
c6:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(cz == 1) != 0 {
		goto c7
	}
	ez = bc
c8:
	kk = m.G1
	if kk == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ku = m.G1
	if ku == 1 {
		f = e
		g = cv
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 8
		goto a
	}
	cC = eD
	goto an
cV:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 12
	jZ = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	j1 = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	cx = j0
	at = j1
	cy = j2
	goto cW
x:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eC
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = eB
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 12
	eD = 0
	goto w
cX:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cz = j9
	goto cY
cZ:
	if at != 0 {
		bc = cx
		goto c4
	}
	kb = *(*int32)(unsafe.Add(a, _consts[29]))
	bb = kb
	goto c0
c1:
	ex = 0
	m.StepsLeft = b - 1
	Fn3887(m, bb, 16844581, ex)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		eA = bb
		eB = cy
		eC = ex
		goto x
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.StepsLeft = b - 1
	kg = Fn9743(m, at)
	a = m.M
	b = m.StepsLeft
	cA = kg
	goto c6
c7:
	m.StepsLeft = b - 1
	ki = Fn7455(m, bc, at, cA)
	a = m.M
	b = m.StepsLeft
	ey = 1
	kj = m.G1
	if kj == ey {
		eA = bc
		eB = cA
		eC = ey
		goto x
	}
	ez = ki
	goto c8
c9:
	eD = ez
	goto w
ao:
	eE = 1
	m.StepsLeft = b - 1
	kw = Fn7455(m, c, 16939944, eE)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == eE {
		f = e
		g = cC
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 9
		goto a
	}
	cD = kw
	goto ap
aq:
	bd = 0
	kz = m.G1
	if kz == 2 {
		goto da
	}
	x = e
	au = bd
	eF = bd
	P = 0
db:
	kH = m.G1
	if kH == 2 {
		goto dc
	}
	av = bd
dd:
	kO = m.G1
	if kO != 0 {
		goto de
	}
	U = base.B2i32(x == 0)
df:
	kP = m.G1
	if kP == 0 {
		goto dg
	}
	eI = bd
	V = au
	W = U
dh:
	kR = m.G1
	if kR == 0 {
		goto di
	}
dj:
	kS = m.G1
	eK = 0
	if base.B2i32(kS == eK)|base.B2i32(av == eK) != 0 {
		goto dk
	}
dl:
	kU = m.G1
	if kU == 0 {
		goto dm
	}
dn:
	kV = m.G1
	if kV == 0 {
		goto do
	}
	cF = x
	bO = P
dp:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(av == 1) != 0 {
		goto dq
	}
	cG = cF
dr:
	k1 = m.G1
	if k1 == 0 {
		goto ds
	}
	X = cG
	aw = V
	ax = W
	aM = bO
h:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(av == 2) != 0 {
		goto dt
	}
du:
	k4 = m.G1
	if k4 == 0 {
		goto dv
	}
	eP = X
	eQ = aw
	eR = ax
	f0 = aM
dw:
	k5 = m.G1
	if k5 == 0 {
		goto dx
	}
	cH = eP
dy:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(av == 3) != 0 {
		goto dz
	}
dA:
	k9 = m.G1
	if k9 == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lj = m.G1
	if lj == 1 {
		f = e
		g = cD
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 10
		goto a
	}
	J = cI
	goto ar
da:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 20
	kD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(be)))
	kF = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ql = *(*int64)(unsafe.Add(a, uint32(be)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(be)+16))
	x = kE
	au = kG
	eF = kF
	P = ql
	goto db
e:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = bj
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = bh
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 20
	cI = 0
	goto i
dc:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	av = kN
	goto dd
de:
	U = eF
	goto df
dg:
	if U != 0 {
		X = x
		aw = au
		ax = U
		aM = P
		goto h
	}
	if x&3 != 0 {
		X = x
		aw = au
		ax = U
		aM = P
		goto h
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if kQ&31 != 12 {
		X = x
		aw = au
		ax = U
		aM = P
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eH = eG & -2
	eI = eH
	V = eG
	W = eH
	goto dh
di:
	cE = eI
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE == 17959160 {
		goto dn
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cE+52)))
	if eJ != 0 {
		cE = eJ
		goto dC
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3913(m, W, 17959160)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		bg = x
		bh = V
		bi = W
		bP = P
		bj = 0
		goto e
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	eL = x + 20
	if V&1 == 0 {
		goto dD
	}
	bf = eL
dE:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(bf+144))))
	if kX == 0 {
		eP = bf
		eQ = V
		eR = W
		f0 = P
		goto dw
	}
	dr = *(*int64)(unsafe.Add(a, uint32(bf)))
	eM = base.B2i32(1073741823 < uint64(dr))
	if eM == 0 {
		goto dF
	}
	cF = eM
	bO = dr
	goto dp
dD:
	kW = *(*int32)(unsafe.Add(a, uint32(eL)))
	bf = kW
	goto dE
dF:
	eN = 1
	cI = base.I32_wrap_i64(dr)<<(uint(eN)%32) | eN
	goto i
dq:
	m.StepsLeft = b - 1
	kZ = Fn3183(m, bO)
	a = m.M
	b = m.StepsLeft
	eO = 1
	k0 = m.G1
	if k0 == eO {
		bg = cF
		bh = V
		bi = W
		bP = bO
		bj = eO
		goto e
	}
	cG = kZ
	goto dr
ds:
	cI = cG
	goto i
dt:
	m.StepsLeft = b - 1
	Fn3914(m, X, 16798528)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		bg = X
		bh = aw
		bi = ax
		bP = aM
		bj = 2
		goto e
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	k6 = *(*int32)(unsafe.Add(a, _consts[39]))
	cH = k6
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn3887(m, cH, 16798533, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		bg = cH
		bh = eQ
		bi = eR
		bP = f0
		bj = 3
		goto e
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bl = cD
	goto at
au:
	eS = J >> 1
	eT = eS
	bQ = base.I64_extend_i32_s(eS)
	goto ax
av:
	m.StepsLeft = b - 1
	qm = Fn5820(m, J)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		f = e
		g = bl
		h = r
		i = c
		j = o
		k = J
		n = p
		l = 11
		goto a
	}
	f1 = qm
	goto aw
ay:
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = bQ
	bm = w + 32
	goto az
aA:
	eU = 0
	lq = m.G1
	if lq == 2 {
		goto dG
	}
	cJ = c
	cK = 16781712
	ay = bm
	eV = eU
dH:
	lz = m.G1
	if lz == 2 {
		goto dI
	}
	eW = eU
dJ:
	lG = m.G1
	if lG == 0 {
		goto dK
	}
	cM = eV
dL:
	lI = m.G1
	eX = 0
	if base.B2i32(lI == eX)|base.B2i32(eW == eX) != 0 {
		goto dM
	}
	eY = ay
dN:
	lL = m.G1
	if lL == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lV = m.G1
	if lV == 1 {
		f = e
		g = bm
		h = r
		i = c
		j = o
		k = J
		n = bQ
		l = 12
		goto a
	}
	e0 = eZ
	goto aB
dG:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 16
	lu = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(bn)))
	lw = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	cJ = lv
	cK = lw
	ay = lx
	eV = ly
	goto dH
dP:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cJ
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cM
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 16
	eZ = 0
	goto y
dI:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	eW = lF
	goto dJ
dK:
	lH = m.G0
	cL = lH - 16
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = ay
	cM = cL
	goto dL
dM:
	m.StepsLeft = b - 1
	lJ = Fn7330(m, cJ, cK, ay)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto dP
	}
	eY = lJ
	goto dN
dO:
	m.G0 = cM + 16
	eZ = eY
	goto y
aC:
	e1 = 1
	e2 = 17959244
	goto aD
aF:
	m.StepsLeft = b - 1
	lY = Fn7455(m, c, 16990453, 2)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		f = e
		g = u
		h = cN
		i = c
		j = Y
		k = s
		n = y
		l = 13
		goto a
	}
	e3 = lY
	goto aG
aH:
	l2 = *(*int32)(unsafe.Add(a, uint32(s-4)))
	bp = l2
	goto aI
aJ:
	e4 = 0
	l4 = m.G1
	if l4 == 2 {
		goto dQ
	}
	cP = c
	az = bp
	cQ = e4
dR:
	mc = m.G1
	if mc == 2 {
		goto dS
	}
	cR = e4
dT:
	mj = m.G1
	if mj == 0 {
		goto dU
	}
	bq = cP
dV:
	ml = m.G1
	e5 = 0
	if base.B2i32(ml == e5)|base.B2i32(cR == e5) != 0 {
		goto dW
	}
dX:
	mn = m.G1
	if mn == 0 {
		goto dY
	}
	br = bq
dZ:
	mo = m.G1
	if mo == 0 {
		goto d0
	}
	cS = cQ
d1:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(cR == 1) != 0 {
		goto d2
	}
	e8 = br
d3:
	mt = m.G1
	if mt == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mD = m.G1
	if mD == 1 {
		f = e
		g = u
		h = bp
		i = c
		j = Y
		k = s
		n = y
		l = 14
		goto a
	}
	cU = fc
	goto aK
dQ:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 12
	l8 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	ma = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	cP = l9
	az = ma
	cQ = mb
	goto dR
A:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = fb
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = e9
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = fa
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 12
	fc = 0
	goto z
dS:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 4
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	cR = mi
	goto dT
dU:
	if az != 0 {
		br = cP
		goto dZ
	}
	mk = *(*int32)(unsafe.Add(a, _consts[29]))
	bq = mk
	goto dV
dW:
	e6 = 0
	m.StepsLeft = b - 1
	Fn3887(m, bq, 16844581, e6)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		e9 = bq
		fa = cQ
		fb = e6
		goto A
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	m.StepsLeft = b - 1
	mp = Fn9743(m, az)
	a = m.M
	b = m.StepsLeft
	cS = mp
	goto d1
d2:
	m.StepsLeft = b - 1
	mr = Fn7455(m, br, az, cS)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	ms = m.G1
	if ms == e7 {
		e9 = br
		fa = cS
		fb = e7
		goto A
	}
	e8 = mr
	goto d3
d4:
	fc = e8
	goto z
aL:
	fd = 1
	m.StepsLeft = b - 1
	mF = Fn7455(m, c, 16939944, fd)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == fd {
		f = e
		g = u
		h = cU
		i = c
		j = Y
		k = s
		n = y
		l = 15
		goto a
	}
	fe = mF
	goto aM
aN:
	mI = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = mI
	goto aO
aP:
	m.StepsLeft = b - 1
	mK = m.T0[bs].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		f = e
		g = u
		h = bs
		i = c
		j = Y
		k = s
		n = y
		l = 16
		goto a
	}
	B = mK
	goto aQ
aR:
	aA = bs
	goto aS
aT:
	switch aA {
	case 0:
	default:
		c5 = aA
		aF = B
		bR = y
		goto bc
	case 4:
		fr = aA
		C = B
		goto a1
	}
	aB = base.B2i32(B&1 == 0)
	goto aU
aV:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(d == 17) != 0 {
		goto d5
	}
	fk = B
d6:
	aC = fk
	goto aW
d5:
	mQ = m.G1
	if mQ == 2 {
		goto d7
	}
	bt = B
d8:
	mX = m.G1
	mY = m.G1
	if mY == 2 {
		goto d9
	}
	ff = 0
ea:
	if base.B2i32(mX == 0)|base.B2i32(ff == 0) != 0 {
		goto eb
	}
	fh = bt
ec:
	m7 = m.G1
	if m7 == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ni = m.G1
	if ni == 1 {
		f = e
		g = u
		h = aB
		i = c
		j = B
		k = s
		n = y
		l = 17
		goto a
	}
	fk = fj
	goto d6
d7:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	bt = mW
	goto d8
ee:
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = fg
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	fi = 4
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + fi
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = bt
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + fi
	fj = 0
	goto B
d9:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	ff = m4
	goto ea
eb:
	fg = 0
	m.StepsLeft = b - 1
	m5 = Fn5817(m, bt, fg)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		goto ee
	}
	fh = m5
	goto ec
ed:
	fj = fh
	goto B
aX:
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	goto aY
aZ:
	fl = 0
	nl = m.G1
	if nl == 2 {
		goto ef
	}
	cV = c
	cW = 16836012
	aD = w
	fm = fl
eg:
	nu = m.G1
	if nu == 2 {
		goto eh
	}
	fn = fl
ei:
	nB = m.G1
	if nB == 0 {
		goto ej
	}
	cY = fm
ek:
	nD = m.G1
	fo = 0
	if base.B2i32(nD == fo)|base.B2i32(fn == fo) != 0 {
		goto el
	}
	fp = aD
em:
	nG = m.G1
	if nG == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nQ = m.G1
	if nQ == 1 {
		f = e
		g = u
		h = aB
		i = c
		j = aC
		k = s
		n = y
		l = 18
		goto a
	}
	cZ = fq
	goto a0
ef:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 16
	np = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, uint32(bu)))
	nr = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	cV = nq
	cW = nr
	aD = ns
	fm = nt
	goto eg
eo:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = 0
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cV
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cY
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 16
	fq = 0
	goto C
eh:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	fn = nA
	goto ei
ej:
	nC = m.G0
	cX = nC - 16
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = aD
	cY = cX
	goto ek
el:
	m.StepsLeft = b - 1
	nE = Fn7330(m, cV, cW, aD)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		goto eo
	}
	fp = nE
	goto em
en:
	m.G0 = cY + 16
	fq = fp
	goto C
a2:
	bw = fr
	goto a3
a4:
	fs = C >> 1
	ft = fs
	aN = base.I64_extend_i32_s(fs)
	goto a7
a5:
	m.StepsLeft = b - 1
	qn = Fn5820(m, C)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		f = e
		g = u
		h = bw
		i = c
		j = C
		k = s
		n = y
		l = 19
		goto a
	}
	f2 = qn
	goto a6
a8:
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aN
	bx = w + 16
	goto a9
ba:
	fu = 0
	nY = m.G1
	if nY == 2 {
		goto ep
	}
	c0 = c
	c1 = 16781712
	aE = bx
	fv = fu
eq:
	n7 = m.G1
	if n7 == 2 {
		goto er
	}
	fw = fu
es:
	oe = m.G1
	if oe == 0 {
		goto et
	}
	c3 = fv
eu:
	og = m.G1
	fx = 0
	if base.B2i32(og == fx)|base.B2i32(fw == fx) != 0 {
		goto ev
	}
	fy = aE
ew:
	oj = m.G1
	if oj == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ot = m.G1
	if ot == 1 {
		f = e
		g = u
		h = bx
		i = c
		j = C
		k = s
		n = aN
		l = 20
		goto a
	}
	c4 = fz
	goto bb
ep:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 16
	n2 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(by)))
	n4 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	c0 = n3
	c1 = n4
	aE = n5
	fv = n6
	goto eq
ey:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = 0
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c0
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = c3
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 16
	fz = 0
	goto D
er:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 4
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	fw = od
	goto es
et:
	of = m.G0
	c2 = of - 16
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = aE
	c3 = c2
	goto eu
ev:
	m.StepsLeft = b - 1
	oh = Fn7330(m, c0, c1, aE)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		goto ey
	}
	fy = oh
	goto ew
ex:
	m.G0 = c3 + 16
	fz = fy
	goto D
bd:
	c6 = 0
	ow = m.G1
	if ow == 2 {
		goto ez
	}
	bA = aF
	bB = c6
	aG = c6
eA:
	oE = m.G1
	if oE == 2 {
		goto eB
	}
	D = c6
eC:
	oL = m.G1
	fA = 0
	if base.B2i32(oL == fA)|base.B2i32(D == fA) != 0 {
		goto eD
	}
	bC = bA
eE:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(D == 1) != 0 {
		goto eF
	}
	v = bC
eG:
	oR = m.G1
	if oR == 0 {
		goto eH
	}
	aH = bB
eI:
	oT = m.G1
	if aH != 0 {
		goto eJ
	}
	fC = 1
eK:
	if fC != 0 {
		goto eL
	}
	Z = aH
eM:
	oX = m.G1
	if oX == 0 {
		goto eN
	}
	c9 = aG
eO:
	oZ = m.G1
	if oZ|c9 == 0 {
		goto eP
	}
	bD = c9
eQ:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(D == 3) != 0 {
		goto eR
	}
	bE = Z
eS:
	o3 = m.G1
	if o3 == 0 {
		goto eT
	}
	aI = bE
	da = bD
eU:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(D == 4) != 0 {
		goto eV
	}
	aJ = da
eW:
	o7 = m.G1
	if o7 == 0 {
		goto eX
	}
	db = aI
eY:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(D == 5) != 0 {
		goto eZ
	}
	dc = db
e0:
	pc = m.G1
	if dc != 0 {
		goto e1
	}
	fG = 1
e2:
	if fG == 0 {
		bF = v
		goto j
	}
	fH = dc
	fI = aJ
e3:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(D == 6) != 0 {
		goto e4
	}
	fJ = v
e5:
	bF = fJ
j:
	pg = m.G1
	if pg == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pq = m.G1
	if pq == 1 {
		f = e
		g = u
		h = c5
		i = c
		j = aF
		k = s
		n = bR
		l = 21
		goto a
	}
	bG = fK
	goto be
ez:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 12
	oA = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(oA)))
	oB = *(*int32)(unsafe.Add(a, uint32(c7)))
	oC = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	bA = oB
	bB = oD
	aG = oC
	goto eA
b:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = O
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = K
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = N
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 12
	fK = 0
	goto E
eB:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	D = oK
	goto eC
eD:
	c8 = 0
	m.StepsLeft = b - 1
	oM = Fn8603(m, bA, 2865, c8, c8)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		K = bA
		L = bB
		N = aG
		O = c8
		goto b
	}
	bC = oM
	goto eE
eF:
	m.StepsLeft = b - 1
	oP = Fn7476(m, bC)
	a = m.M
	b = m.StepsLeft
	fB = 1
	oQ = m.G1
	if oQ == fB {
		K = bC
		L = bB
		N = aG
		O = fB
		goto b
	}
	v = oP
	goto eG
eH:
	m.StepsLeft = b - 1
	oS = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	aH = oS
	goto eI
eJ:
	fC = oT
	goto eK
eL:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(D == 2) != 0 {
		goto e7
	}
	fD = aH
e8:
	Z = fD
	goto eM
e7:
	m.StepsLeft = b - 1
	oV = Fn3511(m)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		K = v
		L = aH
		N = aG
		O = 2
		goto b
	}
	fD = oV
	goto e8
eN:
	oY = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	c9 = base.B2i32(oY != 1)
	goto eO
eP:
	m.StepsLeft = b - 1
	fE = Fn3459(m, Z)
	a = m.M
	b = m.StepsLeft
	fF = base.B2i32(fE == 0)
	if fE == 0 {
		aI = Z
		da = fF
		goto eU
	}
	bD = fF
	goto eQ
eR:
	m.StepsLeft = b - 1
	o1 = Fn7432(m, v)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		K = v
		L = Z
		N = bD
		O = 3
		goto b
	}
	bE = o1
	goto eS
eT:
	if bE == 0 {
		fH = bE
		fI = bD
		goto e3
	}
	bF = v
	goto j
eV:
	m.StepsLeft = b - 1
	o5 = Fn3464(m, v)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		K = v
		L = aI
		N = da
		O = 4
		goto b
	}
	aJ = o5
	goto eW
eX:
	o8 = base.B2i32(aI == aJ)
	if aI == aJ {
		bF = v
		goto j
	}
	db = o8
	goto eY
eZ:
	m.StepsLeft = b - 1
	pa = Fn7432(m, v)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		K = v
		L = db
		N = aJ
		O = 5
		goto b
	}
	dc = pa
	goto e0
e1:
	fG = pc
	goto e2
e4:
	m.StepsLeft = b - 1
	pe = Fn7549(m, v)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		K = v
		L = fH
		N = fI
		O = 6
		goto b
	}
	fJ = pe
	goto e5
e6:
	fK = bF
	goto E
bf:
	de = 0
	ps = m.G1
	if ps == 2 {
		goto e9
	}
	dg = c
	z = bG
	fL = de
fa:
	pA = m.G1
	if pA == 2 {
		goto fb
	}
	dh = de
fc:
	pH = m.G1
	if pH == 0 {
		goto fd
	}
	fM = de
	bH = fL
fe:
	pJ = m.G1
	if pJ == 0 {
		goto ff
	}
fg:
	pL = m.G1
	fN = 0
	if base.B2i32(pL == fN)|base.B2i32(dh == fN) != 0 {
		goto fh
	}
	dj = z
fi:
	pO = m.G1
	if pO == 0 {
		goto fj
	}
fk:
	dk = dj
fl:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(dh == 1) != 0 {
		goto fm
	}
fn:
	pS = m.G1
	if pS == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	p2 = m.G1
	if p2 == 1 {
		f = e
		g = u
		h = bG
		i = c
		j = aF
		k = s
		n = bR
		l = 22
		goto a
	}
	goto bg
e9:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 12
	pw = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(df)))
	py = *(*int32)(unsafe.Add(a, uint32(df)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dg = px
	z = py
	fL = pz
	goto fa
G:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = fQ
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dg
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = bH
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 12
	goto F
fb:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	dh = pG
	goto fc
fd:
	pI = m.G0
	di = pI - 16
	m.G0 = di
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = z
	fM = base.B2i32(z == 0)
	bH = di
	goto fe
ff:
	if fM != 0 {
		goto H
	}
	if z&3 != 0 {
		goto H
	}
	pK = *(*int32)(unsafe.Add(a, uint32(z)))
	if pK&31 == 5 {
		dk = z
		goto fl
	}
H:
	goto fg
fh:
	m.StepsLeft = b - 1
	pM = Fn5985(m, z, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		fP = z
		fQ = 0
		goto G
	}
	dj = pM
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = dj
	goto fk
fm:
	m.StepsLeft = b - 1
	pQ = Fn7523(m, dg, dk)
	a = m.M
	b = m.StepsLeft
	fO = 1
	pR = m.G1
	if pR == fO {
		fP = dk
		fQ = fO
		goto G
	}
	goto fn
fo:
	m.G0 = bH + 16
	goto F
bh:
	fR = s + 8
	bI = u + 1
	fS = base.B2i32(bI != 13)
	if bI != 13 {
		u = bI
		cN = fS
		Y = aK
		s = fR
		y = aO
		goto aE
	}
	dn = bI
	do = fS
	dp = fR
	goto bi
bj:
	fT = 1
	m.StepsLeft = b - 1
	p5 = Fn7455(m, c, 16939087, fT)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == fT {
		f = e
		g = dn
		h = do
		i = c
		j = aK
		k = dp
		n = aO
		l = 23
		goto a
	}
	fU = p5
	goto bk
bm:
	m.G0 = w - -64
	m.StepsLeft = b
	return dq
bn:
	m.StepsLeft = b - 1
	Fn3914(m, aL, 16798528)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		f = aL
		g = bJ
		h = bK
		i = bL
		j = bM
		k = bN
		n = bS
		l = 24
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cL, cM, cN, cO, cP, g, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var z, c, af, Q, C, bo, bp, aH, aI, cZ, c0, c1, c2, c3, c4, c5 int32
	var j, c6, c7, bq, ag, h, c8, br, bs, c9, da, aJ, db, aK, dc, bt int32
	var bu, R, ah, ai, dd, aL, de, df, o, dg, dh, aM, di, aN, aO, F int32
	var A, dj, dk, dl, dm, dn, do, aP, dp, dq, dr, S, T, aj, ds, dt int32
	var du, dv, dw, dx, dy, aQ, dz, dA, bv, dB, dC, bw, bx, dD, dE, aR int32
	var dF, ak, dG, dH, by, dI, bz, dJ, bA, bB, dK, dL, dM, dN, dO, dP int32
	var aS, dQ, dR, dS, aT, dT, k, dU, dV, aU, dW, dX, dY, aV, dZ, al int32
	var d0, d1, d2, aW, d3, bC, aX, d4, d5, d6, bD, d7, D, bE, d8, d9 int32
	var ea, am, eb, an, ec, bF, ao, ed, aY, G, bG, bH, bI, bJ, aZ, bK int32
	var bL, bM, a0, bN, bO, ee, U, a1, V, ap, W, X, a2, ef, aq, eg int32
	var eh, ei, ej, ek, ar, el, em, en, eo, as, bP, bQ, bR, ep, eq, er int32
	var es, et, eu, ev, bS, ew, bT, bU, a3, e, a4, ex, a5, at, a6, ey int32
	var bV, ez, eA, au, eB, eC, bW, bX, eD, eE, eF, eG, eH, eI, eJ, av int32
	var eK, eL, eM, aw, eN, Y, eO, eP, eQ, bY, bZ, H, Z, aa, I, eR int32
	var eS, eT, b0, eU, b1, b2, l, b3, eV, a7, a8, a9, ba, d, eW, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ax, ay, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, J, e5, e6, e7, e8, e9, fa, fb, ce, fc, fd, fe, ff int32
	var az, fg, cf, fh, fi, cg, fj, fk, fl, fm, fn, fo, ch, fp, fq, fr int32
	var fs, ft, ci, fu, bb, fv, cj, fw, aA, fx, fy, fz, fA, fB, fC, bc int32
	var fD, fE, fF, ck, cl, K, fG, fH, fI, fJ, fK, fL, fM, bd, fN, cm int32
	var aB, aC, fO, cn, be, fP, co, fQ, fR, fS, fT, fU, fV, fW, L, fX int32
	var fY, fZ, f0, f1, f2, f3, cp, f4, f5, f6, f7, aD, f8, cq, f9, ga int32
	var cr, gb, gc, gd, ge, gf, gg, cs, gh, gi, gj, gk, gl, ct, gm, cu int32
	var gn, gp, cv, bf, cw, cx, gq, gr, gs, gt, gu, gv, gw, gx, N, gy int32
	var gz, gA, gB, gC, gD, gE, cy, gF, gG, gH, gI, bg, gJ, cz, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, cA, gS, gT, gU, gV, gW, cB, gX, gY, cC int32
	var bh, gZ, cD, cE, g0, g1, g2, g3, g4, g5, bi, g6, g7, g8, g9, ha int32
	var f, hb, n, hc, p, q, r, s, t, u, v, hd, he, hf, hg, hh int32
	var hi, i, hj, hk, hl int32
	var cF, hm, hn, O, P, bj, bk, bl, bm, ab, ac, cG, cH, cI, w, aE int64
	var cJ, bn, E, cK, ho, ad, ae, aF, aG, x, y int64
	_ = gK
	B = 0
	cF = 0
	cL = m.G1
	if cL == 2 {
		goto q
	}
	z = l0
	c = l1
	af = l2
	Q = l3
	C = l4
	bo = B
	bp = B
	aH = B
	aI = B
	O = cF
	P = cF
r:
	cZ = m.G1
	if cZ == 2 {
		goto s
	}
	j = B
t:
	c6 = m.G1
	if c6 == 0 {
		goto u
	}
	ag = bo
	h = bp
v:
	c8 = m.G1
	br = 0
	if base.B2i32(c8 == br)|base.B2i32(j == br) != 0 {
		goto w
	}
	aJ = aH
x:
	db = m.G1
	if db != 0 {
		goto y
	}
	aK = base.B2i32(aJ == 0)
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	R = ag
	ah = aK
	ai = aI
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	o = ai
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	aO = C
	F = R
	A = ah
	ab = O
	ac = P
F:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	k = z
H:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	aU = aO
J:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
	aV = aU
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	al = base.B2i32(0 <= aV)
N:
	d0 = m.G1
	if d0 == 0 {
		goto O
	}
	aW = al
	cI = ab
	w = ac
P:
	d3 = m.G1
	if d3|aW == 0 {
		goto Q
	}
	aX = aW
	bn = cI
R:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
	bD = k
T:
	d7 = m.G1
	if d7 == 0 {
		goto U
	}
	D = bD
	bE = aX
	E = bn
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	W = c
	X = bE
	a2 = F
X:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 5) != 0 {
		goto Y
	}
	Y = a2
Z:
	eO = m.G1
	if eO == 0 {
		goto aa
	}
	bY = W
	bZ = Y
ab:
	H = D
	Z = bY
	aa = X
	I = bZ
	ad = E
	ae = w
g:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
	b0 = H
ad:
	eU = m.G1
	if eU == 0 {
		goto ae
	}
	b1 = b0
	b2 = Z
	l = aa
	b3 = I
	aF = ad
	aG = ae
af:
	eV = m.G1
	if eV == 0 {
		goto ag
	}
	a9 = b1
	ba = b2
	d = b3
ah:
	eW = m.G1
	if eW == 0 {
		goto ai
	}
	ax = a9
	ay = ba
aj:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
	bb = ax
al:
	fv = m.G1
	if fv == 0 {
		goto am
	}
	aA = d
an:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(j == 8) != 0 {
		goto ao
	}
ap:
	ha = m.G1
	if ha == 0 {
		goto aq
	}
	f = aA
a:
	hb = m.G1
	if hb == 0 {
		goto ar
	}
as:
	n = f
b:
	hc = m.G1
	if hc == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 52
	cP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	hm = *(*int64)(unsafe.Add(a, uint32(g)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+40))
	hn = *(*int64)(unsafe.Add(a, uint32(g)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = cQ
	c = cY
	af = cR
	Q = cS
	C = cT
	bo = cU
	bp = cV
	aH = cW
	aI = cX
	O = hm
	P = hn
	goto r
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = v
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = y
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 52
	m.StepsLeft = b
	return 0
s:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	j = c5
	goto t
u:
	c7 = m.G0
	bq = c7 - 288
	m.G0 = bq
	ag = 0
	h = bq
	goto v
w:
	bs = 0
	m.StepsLeft = b - 1
	c9 = Fn9593(m, z, c, bs)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		p = z
		q = c
		r = C
		s = ag
		t = aH
		u = aI
		x = O
		y = P
		v = bs
		goto c
	}
	aJ = c9
	goto x
y:
	aK = aJ
	goto z
A:
	if aK != 0 {
		n = ag
		goto b
	}
	bt = -1
	bu = *(*int32)(unsafe.Add(a, _consts[14]))
	if bu&-33 != 31 {
		n = bt
		goto b
	}
	R = bt
	ah = bu
	ai = h + 144
	goto B
C:
	aL = 1
	m.StepsLeft = b - 1
	de = Fn9614(m, z, c, ai, aL)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == aL {
		p = z
		q = c
		r = C
		s = R
		t = ah
		u = ai
		x = O
		y = P
		v = aL
		goto c
	}
	o = de
	goto D
E:
	if o < 0 {
		n = R
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if dh&61440 != 16384 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aM == 0 {
		aN = C
		bl = O
		bm = P
		goto i
	}
	if C != 0 {
		aN = C
		bl = O
		bm = P
		goto i
	}
	bj = *(*int64)(unsafe.Add(a, uint32(h)+144))
	bk = *(*int64)(unsafe.Add(a, uint32(aM+16)))
	di = base.B2i32(bj != bk)
	if bj != bk {
		n = 0
		goto b
	}
	aN = di
	bl = bj
	bm = bk
i:
	aO = aN
	F = -1
	A = aM
	ab = bl
	ac = bm
	goto F
au:
	*(*int32)(unsafe.Add(a, _consts[14])) = ah
	n = R
	goto b
G:
	dk = m.G1
	if dk == 2 {
		goto av
	}
	S = z
	T = c
	aj = 83894272
aw:
	ds = m.G1
	if ds == 2 {
		goto ax
	}
	aQ = 0
ay:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto az
	}
	bv = base.B2i32(S == -2)
aA:
	if dz|bv == 0 {
		goto aB
	}
aC:
	dC = m.G1
	bw = 0
	if base.B2i32(dC == bw)|base.B2i32(aQ == bw) != 0 {
		goto aD
	}
	aR = S
aE:
	dF = m.G1
	if dF == 0 {
		goto aF
	}
	ak = aR
aG:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aQ == 1) != 0 {
		goto aH
	}
	bz = ak
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dT = m.G1
	if dT == 1 {
		p = z
		q = c
		r = aO
		s = F
		t = A
		u = o
		x = ab
		y = ac
		v = 2
		goto c
	}
	k = aT
	goto H
av:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aP)))
	dq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	S = dp
	T = dq
	aj = dr
	goto aw
j:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bB
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aj
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	aT = 0
	goto h
ax:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aQ = dy
	goto ay
az:
	bv = 0
	goto aA
aB:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dB != 47 {
		ak = S
		goto aG
	}
	goto aC
aD:
	bx = 0
	m.StepsLeft = b - 1
	dD = Fn9621(m, T, aj, bx)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bA = S
		bB = bx
		goto j
	}
	aR = dD
	goto aE
aF:
	aT = aR
	goto h
aH:
	m.StepsLeft = b - 1
	dH = Fn9606(m, ak, T, aj)
	a = m.M
	b = m.StepsLeft
	by = 1
	dI = m.G1
	if dI == by {
		bA = ak
		bB = by
		goto j
	}
	bz = dH
	goto aI
aJ:
	aT = bz
	goto h
I:
	dV = base.B2i32(k < 0)
	if k < 0 {
		n = F
		goto b
	}
	aU = dV
	goto J
K:
	m.StepsLeft = b - 1
	dX = Fn9579(m, k, h)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		p = k
		q = c
		r = aU
		s = F
		t = A
		u = o
		x = ab
		y = ac
		v = 3
		goto c
	}
	aV = dX
	goto L
M:
	al = aV
	goto N
O:
	if al != 0 {
		cG = *(*int64)(unsafe.Add(a, uint32(h)))
		cH = *(*int64)(unsafe.Add(a, uint32(h)+144))
		aW = base.B2i32(cG != cH)
		cI = cG
		w = cH
		goto P
	}
	d1 = 18893940
	d2 = *(*int32)(unsafe.Add(a, _consts[14]))
	H = k
	Z = d1
	aa = al
	I = d2
	ad = ab
	ae = ac
	goto g
Q:
	aE = *(*int64)(unsafe.Add(a, uint32(h)+152))
	cJ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bC = base.B2i32(aE == cJ)
	if aE == cJ {
		D = k
		bE = bC
		E = aE
		goto V
	}
	aX = bC
	bn = aE
	goto R
S:
	m.StepsLeft = b - 1
	d5 = Fn9596(m, k)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		p = k
		q = c
		r = aX
		s = F
		t = A
		u = o
		x = bn
		y = w
		v = 4
		goto c
	}
	bD = d5
	goto T
U:
	n = -2
	goto b
W:
	cK = *(*int64)(unsafe.Add(a, uint32(af)))
	d9 = base.B2i32(cK != w)
	if cK != w {
		goto aK
	}
	ho = *(*int64)(unsafe.Add(a, uint32(af+8)))
	if ho == E {
		H = D
		Z = c
		aa = d9
		I = 10
		ad = E
		ae = w
		goto g
	}
aK:
	if c&3 == 0 {
		G = c
		goto d
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ea == 0 {
		goto aL
	}
	am = c + 1
	if am&3 == 0 {
		G = am
		goto d
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eb == 0 {
		U = am
		goto e
	}
	an = c + 2
	if an&3 == 0 {
		G = an
		goto d
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ec == 0 {
		U = an
		goto e
	}
	bF = 3
	ao = c + bF
	if ao&bF == 0 {
		G = ao
		goto d
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ed == 0 {
		U = ao
		goto e
	}
	aY = c + 4
	if aY&3 != 0 {
		U = aY
		goto e
	}
	G = aY
d:
	bG = G - 5
	bH = G - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 4
	bJ = bG + bI
	aZ = bH + bI
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bL = -2139062144
	if (16843008-bK|bK)&bL == bL {
		bG = bJ
		bH = aZ
		goto aM
	}
	bM = bJ
	a0 = aZ
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	bO = bM + bN
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ee != 0 {
		bM = bO
		a0 = a0 + bN
		goto aN
	}
	U = bO
e:
	a1 = U - c
aO:
	m.StepsLeft = b - 1
	V = Fn9751(m, a1+41)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto aP
	}
	ap = a1 + 1
	if ap == 0 {
		goto k
	}
	if ap == 0 {
		goto k
	}
	base.MemoryCopy(m, V+33, c, ap)
k:
	W = V + 8
	X = V
	a2 = ap
	goto X
aL:
	a1 = 0
	goto aO
aP:
	H = D
	Z = c
	aa = V
	I = 48
	ad = E
	ae = w
	goto g
Y:
	aq = 0
	eg = m.G1
	if eg == 2 {
		goto aQ
	}
	as = D
	bP = aq
	bQ = aq
	bR = aq
aR:
	ep = m.G1
	if ep == 2 {
		goto aS
	}
	bS = aq
aT:
	ew = m.G1
	if ew == 0 {
		goto aU
	}
	a3 = bP
	e = bQ
	a4 = bR
aV:
	ex = m.G1
	if ex == 0 {
		goto aW
	}
	at = a3
	a6 = a4
aX:
	ey = m.G1
	bV = 0
	if base.B2i32(ey == bV)|base.B2i32(bS == bV) != 0 {
		goto aY
	}
	au = at
aZ:
	eB = m.G1
	if eB == 0 {
		goto a0
	}
	bW = au
a1:
	bX = bW
a2:
	eD = m.G1
	if eD == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eN = m.G1
	if eN == 1 {
		p = D
		q = W
		r = X
		s = a2
		t = A
		u = o
		x = E
		y = w
		v = 5
		goto c
	}
	Y = aw
	goto Z
aQ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ar)))
	em = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = el
	bP = en
	bQ = em
	bR = eo
	goto aR
a4:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a6
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	aw = 0
	goto f
aS:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bS = ev
	goto aT
aU:
	m.StepsLeft = b - 1
	bT = Fn9751(m, 40)
	a = m.M
	b = m.StepsLeft
	bU = 0
	a3 = bU
	e = bT
	a4 = base.B2i32(bT == bU)
	goto aV
aW:
	if a4 != 0 {
		bX = a3
		goto a2
	}
	m.StepsLeft = b - 1
	a5 = Fn9751(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a5
	if a5 != 0 {
		at = a5
		a6 = e + 28
		goto aX
	}
	m.StepsLeft = b - 1
	Fn9752(m, e)
	a = m.M
	b = m.StepsLeft
	aw = 0
	goto f
aY:
	m.StepsLeft = b - 1
	ez = Fn9601(m, as, at, 4096, 0, a6)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a4
	}
	au = ez
	goto aZ
a0:
	if au == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = as
		bW = e
		goto a1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn9752(m, eC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = au
	aw = 0
	goto f
a3:
	aw = bX
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	if Y != 0 {
		b1 = D
		b2 = W
		l = X
		b3 = Y
		aF = E
		aG = w
		goto af
	}
	eP = 18893940
	eQ = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn9752(m, X)
	a = m.M
	b = m.StepsLeft
	bY = eP
	bZ = eQ
	goto ab
ac:
	m.StepsLeft = b - 1
	eS = Fn9596(m, H)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		p = H
		q = Z
		r = aa
		s = I
		t = A
		u = o
		x = ad
		y = ae
		v = 6
		goto c
	}
	b0 = eS
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[14])) = I
	n = -1
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+32))) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(l+24))) = aF
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aG
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = a8
	a9 = base.B2i32(a8 == a7)
	ba = a8
	d = a7
	goto ah
ai:
	if a9 != 0 {
		f = d
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	if b4 == 0 {
		f = d
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	if b5 == 0 {
		f = d
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	if b6 == 0 {
		f = d
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	if b7 == 0 {
		f = d
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	if b8 == 0 {
		f = d
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	if b9 == 0 {
		f = d
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	if ca == 0 {
		f = d
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	if cb == 0 {
		f = d
		goto a
	}
	cc = cb + 8
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 0 {
		f = d
		goto a
	}
	ax = cd
	ay = cc
	goto aj
ak:
	eY = m.G1
	if eY == 2 {
		goto a5
	}
	J = ax
a6:
	e5 = m.G1
	if e5 == 2 {
		goto a7
	}
	ce = 0
a8:
	fc = m.G1
	if fc == 0 {
		goto a9
	}
	az = J
ba:
	fg = m.G1
	cf = 0
	if base.B2i32(fg == cf)|base.B2i32(ce == cf) != 0 {
		goto bb
	}
	cg = az
bc:
	fj = m.G1
	if fj == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		p = ax
		q = ay
		r = l
		s = d
		t = A
		u = o
		x = aF
		y = aG
		v = 7
		goto c
	}
	bb = ci
	goto al
a5:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	J = e4
	goto a6
be:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + ch
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = az
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + ch
	ci = 0
	goto l
a7:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	ce = fb
	goto a8
a9:
	fd = *(*int32)(unsafe.Add(a, uint32(J)))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	Fn9752(m, fe)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(J)+32))
	m.StepsLeft = b - 1
	Fn9752(m, ff)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, J)
	a = m.M
	b = m.StepsLeft
	az = fd
	goto ba
bb:
	m.StepsLeft = b - 1
	fh = Fn9596(m, az)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto be
	}
	cg = fh
	goto bc
bd:
	ci = cg
	goto l
am:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cj
	if cj <= bb {
		f = d
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = fw
	goto an
ao:
	fy = m.G1
	if fy == 2 {
		goto bf
	}
	ck = 0
	cl = B
	K = l
bg:
	fG = m.G1
	if fG == 2 {
		goto bh
	}
	bd = B
bi:
	fN = m.G1
	if fN == 0 {
		goto bj
	}
	aB = ck
	aC = cl
bk:
	fO = m.G1
	if aC != 0 {
		goto bl
	}
	cn = 1
bm:
	be = 0
	fP = m.G1
	if base.B2i32(fP == be)|base.B2i32(bd == be) != 0 {
		goto bn
	}
	co = be
bo:
	if co != 0 {
		goto bp
	}
	cu = aB
bq:
	gn = m.G1
	gp = m.G1
	if gp != 0 {
		goto br
	}
	cv = *(*int32)(unsafe.Add(a, uint32(K)))
	bf = cv
	cw = base.B2i32(cv == 0)
bs:
	if cw != 0 {
		goto bt
	}
	cx = 1
bu:
	if cx != 0 {
		goto bv
	}
bw:
	gY = m.G1
	if gY == 0 {
		goto bx
	}
m:
	g9 = m.G1
	if g9 == 1 {
		p = bb
		q = ay
		r = l
		s = aA
		t = A
		u = o
		x = aF
		y = aG
		v = 8
		goto c
	}
	goto ap
bf:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 12
	fC = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(bc)))
	fE = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ck = fF
	cl = fE
	K = fD
	goto bg
n:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = cE
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = K
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aC
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	goto m
bh:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bd = fM
	goto bi
bj:
	cm = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aB = cm
	aC = base.B2i32(cm == 0)
	goto bk
bl:
	cn = fO
	goto bm
bn:
	co = cn
	goto bo
bp:
	fQ = m.G1
	if fQ == 2 {
		goto by
	}
	L = aB
bz:
	fX = m.G1
	if fX == 2 {
		goto bA
	}
	cp = 0
bB:
	f4 = m.G1
	if f4 == 0 {
		goto bC
	}
	aD = L
bD:
	f8 = m.G1
	cq = 0
	if base.B2i32(f8 == cq)|base.B2i32(cp == cq) != 0 {
		goto bE
	}
	cr = aD
bF:
	gb = m.G1
	if gb == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gm = m.G1
	if gm == 1 {
		cD = aB
		cE = 0
		goto n
	}
	cu = ct
	goto bq
by:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	L = fW
	goto bz
bH:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + cs
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = aD
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + cs
	ct = 0
	goto o
bA:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cp = f3
	goto bB
bC:
	f5 = *(*int32)(unsafe.Add(a, uint32(L)))
	f6 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	Fn9752(m, f6)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	m.StepsLeft = b - 1
	Fn9752(m, f7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, L)
	a = m.M
	b = m.StepsLeft
	aD = f5
	goto bD
bE:
	m.StepsLeft = b - 1
	f9 = Fn9596(m, aD)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bH
	}
	cr = f9
	goto bF
bG:
	ct = cr
	goto o
br:
	bf = cu
	cw = aC
	goto bs
bt:
	cx = gn
	goto bu
bv:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bd == 1) != 0 {
		goto bI
	}
bJ:
	goto bw
bI:
	gr = m.G1
	if gr == 2 {
		goto bK
	}
	N = bf
bL:
	gy = m.G1
	if gy == 2 {
		goto bM
	}
	cy = 0
bN:
	gF = m.G1
	if gF == 0 {
		goto bO
	}
	bg = N
bP:
	gJ = m.G1
	cz = 0
	if base.B2i32(gJ == cz)|base.B2i32(cy == cz) != 0 {
		goto bQ
	}
bR:
	gM = m.G1
	if gM == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cB = 1
	gX = m.G1
	if gX == cB {
		cD = bf
		cE = cB
		goto n
	}
	goto bJ
bK:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	N = gx
	goto bL
bS:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cA
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = bg
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + cA
	goto p
bM:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cy = gE
	goto bN
bO:
	gG = *(*int32)(unsafe.Add(a, uint32(N)))
	gH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m.StepsLeft = b - 1
	Fn9752(m, gH)
	a = m.M
	b = m.StepsLeft
	gI = *(*int32)(unsafe.Add(a, uint32(N)+32))
	m.StepsLeft = b - 1
	Fn9752(m, gI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9752(m, N)
	a = m.M
	b = m.StepsLeft
	bg = gG
	goto bP
bQ:
	m.StepsLeft = b - 1
	gK = Fn9596(m, bg)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto bS
	}
	goto bR
bx:
	cC = K + 4
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cC)))
	if bh == 0 {
		m.StepsLeft = b - 1
		Fn9752(m, K)
		a = m.M
		b = m.StepsLeft
		goto m
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = gZ
	m.StepsLeft = b - 1
	Fn9752(m, bh)
	a = m.M
	b = m.StepsLeft
	goto bT
aq:
	*(*int32)(unsafe.Add(a, _consts[14])) = aA
	n = -1
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	goto as
at:
	m.G0 = h + 288
	m.StepsLeft = b
	return n
}
func Fn4348(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, b4, b5, b6, b7, b8, o, b9, ca, cb, cc, cd, b, aS, aT, aU int32
	var I, ce, cf, cg, ch, ci, cj, ck, j, cl, cm, aV, cn, co, h, p int32
	var d, ak, J, aW, al, aX, K, aY, L, aZ, N, a0, a1, a2, O, P int32
	var Q, am, R, k, cp, cq, i, q, e, an, S, a3, ao, a4, T, a5 int32
	var U, a6, V, a7, a8, a9, W, X, D, cr, ap, cs, aq, ct, ba, ar int32
	var cu, as, at, Y, cv, bb, bc, cw, bd, r, s, be, au, bf, Z, bg int32
	var bh, bi, bj, av, bk, aa, cx, aw, bl, cy, ab, ax, bm, cz, E, ay int32
	var cA, cB, bn, cC, cD, cE, cF, bo, cG, bp, cH, bq, br, cI, cJ, az int32
	var aA, cK, bs, cL, cM, aB, bt, bu, cN, bv, cO, bw, bx, by, bz, aC int32
	var cP, bA, bB, bC, aD, aE, ac, cQ, bD, cR, cS, aF, cT, bE, bF, l int32
	var ad, t, cU, bG, bH, u, bI, n, bJ, ae, bK, af, aG, cV, cW, cX int32
	var cY, cZ, c0, bL, c1, f, c2, c3, c4, c5, c6, c7, c8, bM, c9, bN int32
	var da, db, bO, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, bP, dn int32
	var do, dp, ag, dq, aH, dr, ds, bQ, aI, dt, du, dv, bR, ah, aJ, dw int32
	var aK, dx, dy, dz, dA, dB, bS, dC, dD, aL, aM, dE, dF, dG, dH, dI int32
	var dJ, dK, aN, dL, bT, dM, dN, aO, dO, dP, bU, dQ, v, dR, bV, bW int32
	var dS, dT, dU, dV, dW, dX, bX, dY, dZ, d0, bY, d1, aP, d2, F, G int32
	var d3, d4, d5, w, x, y, z, d6, d7, d8, d9, ea, eb, A, ec, ed int32
	var ee int32
	var ef, g, bZ, eg, aQ, eh, aR, b0, b1, b2, ai, ei, ej, aj, ek, el int64
	var em, en, eo, H, B int64
	var b3 float64
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto r
	}
	b = l0
	aS = C
	aT = C
	aU = C
	I = C
	g = 0
s:
	ce = m.G1
	if ce == 2 {
		goto t
	}
	j = C
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	am = aS
	R = aT
	k = aU
w:
	cp = m.G1
	if cp|R == 0 {
		goto x
	}
	cH = m.G1
	bq = 0
	if base.B2i32(cH == bq)|base.B2i32(j == bq) != 0 {
		goto y
	}
z:
	cJ = m.G1
	if cJ == 0 {
		goto A
	}
	az = am
	aA = R
B:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	aB = az
	bt = aA
	bu = I
F:
	cN = m.G1
	if cN != 0 {
		goto G
	}
	bv = aB + 328
	cO = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = cO
H:
	by = bw
	bz = bu
	aC = bx
I:
	cP = m.G1
	if cP != 0 {
		goto J
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aC+16))))
	bB = bA
	bC = bA & 16384
K:
	aD = bB
	aE = bz
	ac = bC
f:
	cQ = m.G1
	if cQ == 0 {
		goto L
	}
	l = ac
	ad = aD
	t = aE
M:
	cU = m.G1
	if cU == 0 {
		goto N
	}
	af = l
	aG = ad
O:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 2) != 0 {
		goto P
	}
	aH = aG
Q:
	dr = m.G1
	if dr == 0 {
		goto R
	}
	aI = aH
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
	aj = g
U:
	dv = m.G1
	if dv == 0 {
		goto V
	}
	ah = af
	aJ = aI
W:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
	aP = aJ
Y:
	d2 = m.G1
	if d2 == 0 {
		goto Z
	}
	F = ah
	G = aP
	H = aj
b:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	m.StepsLeft = c
	return
r:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ef = *(*int64)(unsafe.Add(a, uint32(o)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = b9
	aS = ca
	aT = cd
	aU = cb
	I = cc
	g = ef
	goto s
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = z
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = b
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = B
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 28
	m.StepsLeft = c
	return
t:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	j = ck
	goto u
v:
	cm = m.G0
	aV = cm - 32
	m.G0 = aV
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(b+516))) = 65536
	co = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = co
	h = 2439
	p = 3
	d = -256
	ak = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if J != 0 {
		goto ae
	}
	aW = h
af:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = aW
	al = ak << 3
	if h != J {
		goto ag
	}
	aX = 0
ah:
	if aX == 0 {
		goto ai
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if K != 0 {
		goto aj
	}
	aY = h
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = aY
	if K == 0 {
		goto g
	}
	if h == K {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if L != 0 {
		goto al
	}
	aZ = h
am:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = aZ
	if L == 0 {
		goto h
	}
	if h == L {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if N != 0 {
		goto an
	}
	a0 = h
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = a0
	if N == 0 {
		goto i
	}
	if h == N {
		goto i
	}
	a1 = 4
	a2 = d + 32
	if a2 != 0 {
		p = p + a1
		d = a2
		ak = ak + a1
		goto ad
	}
	Q = -1
ap:
	*(*int32)(unsafe.Add(a, uint32(b+1332))) = Q
	am = Q
	R = base.B2i32(Q == -1)
	k = aV
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
	Q = O
	goto ap
g:
	O = p - 2
	P = al + 18736716
	goto c
h:
	O = p - 1
	P = al + 18736724
	goto c
i:
	O = p
	P = d + 18736988
	goto c
ae:
	aW = J
	goto af
ag:
	aX = J
	goto ah
ai:
	O = p - 3
	P = al + 18736708
	goto c
aj:
	aY = K
	goto ak
al:
	aZ = L
	goto am
an:
	a0 = N
	goto ao
x:
	cq = *(*int32)(unsafe.Add(a, _consts[45]))
	if cq == -1 {
		goto aq
	}
ar:
	ap = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+84))) = ap
	cs = 32
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(cs)
	aq = b + 168
	*(*int32)(unsafe.Add(a, uint32(b+172))) = aq
	ct = 64
	*(*uint16)(unsafe.Add(a, uint32(b+112))) = uint16(ct)
	ba = 256
	ar = b + ba
	*(*int32)(unsafe.Add(a, uint32(b+260))) = ar
	cu = 128
	*(*uint16)(unsafe.Add(a, uint32(b+200))) = uint16(cu)
	as = b + 344
	*(*int32)(unsafe.Add(a, uint32(b+348))) = as
	*(*uint16)(unsafe.Add(a, uint32(b+288))) = uint16(ba)
	at = b + 432
	*(*int32)(unsafe.Add(a, uint32(b+436))) = at
	Y = b + 376
	cv = 512
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(ap))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = at
	bb = *(*int32)(unsafe.Add(a, _consts[46]))
	if bb == 0 {
		goto as
	}
	bj = base.B2i32(b != bb)
	if bj == 0 {
		aD = bj
		aE = Y
		ac = 16384
		goto f
	}
	av = 0
	bk = *(*int32)(unsafe.Add(a, _consts[31]))
	if bk == av {
		goto at
	}
	ab = bk
	ax = Y
au:
	if ab != 0 {
		goto av
	}
aw:
	E = ab
	ay = ax
j:
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cA == 1 {
		goto ax
	}
ay:
	if E == 0 {
		goto az
	}
	bo = E + 328
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = cG
aB:
	by = E
	bz = ay
	aC = bp
	goto I
aq:
	i = 2440
	q = 3
	e = -256
	an = 0
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if S != 0 {
		goto aD
	}
	a3 = i
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))) = a3
	ao = an << 3
	if i != S {
		goto aF
	}
	a4 = 0
aG:
	if a4 == 0 {
		goto aH
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if T != 0 {
		goto aI
	}
	a5 = i
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = a5
	if T == 0 {
		goto k
	}
	if i == T {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if U != 0 {
		goto aK
	}
	a6 = i
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = a6
	if U == 0 {
		goto l
	}
	if i == U {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	if V != 0 {
		goto aM
	}
	a7 = i
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = a7
	if V == 0 {
		goto m
	}
	if i == V {
		goto m
	}
	a8 = 4
	a9 = e + 32
	if a9 != 0 {
		q = q + a8
		e = a9
		an = an + a8
		goto aC
	}
	D = -1
aO:
	*(*int32)(unsafe.Add(a, _consts[45])) = D
	cr = base.B2i32(D == -1)
	if D == -1 {
		az = D
		aA = cr
		goto B
	}
	goto ar
d:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = 0
	D = W
	goto aO
k:
	W = q - 2
	X = ao + 18736716
	goto d
l:
	W = q - 1
	X = ao + 18736724
	goto d
m:
	W = q
	X = e + 18736988
	goto d
aD:
	a3 = S
	goto aE
aF:
	a4 = S
	goto aG
aH:
	W = q - 3
	X = ao + 18736708
	goto d
aI:
	a5 = T
	goto aJ
aK:
	a6 = U
	goto aL
aM:
	a7 = V
	goto aN
as:
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bc == 0 {
		goto aP
	}
	bh = bc
	bi = Y
aQ:
	*(*int64)(unsafe.Add(a, _consts[49])) = 1125899909464064
	aD = bh
	aE = bi
	ac = 16384
	goto f
aP:
	cw = 1
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(cw)
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = bd
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(bd)
	r = -60
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = r + 65
	if uint32(s) < 9 {
		au = 1
		goto n
	}
	if uint32(s) < 17 {
		au = 2
		goto n
	}
	if 32 < uint32(s) {
		goto aS
	}
	be = 3
aT:
	au = be
n:
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[52]))) = uint8(au)
	if uint32(s) < 8 {
		Z = 1
		goto o
	}
	if uint32(s) < 16 {
		Z = 2
		goto o
	}
	if 31 < uint32(s) {
		goto aU
	}
	bf = 3
aV:
	Z = bf
o:
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[53]))) = uint8(Z)
	bg = r + 2
	if bg != 0 {
		r = bg
		goto aR
	}
	bh = Z
	bi = r + 18724450
	goto aQ
aS:
	be = 4
	goto aT
aU:
	bf = 4
	goto aV
at:
	aa = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	cx = base.B2i32(aa == 0)
	if aa == 0 {
		E = av
		ay = cx
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bl = base.B2i32(aw == 0)
	if aw == 0 {
		E = av
		ay = bl
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	ab = cy
	ax = bl
	goto au
av:
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
	cz = base.B2i32(bm == 0)
	if bm == 0 {
		aB = ab
		bt = cz
		bu = ax
		goto F
	}
	goto aw
ax:
	cB = *(*int32)(unsafe.Add(a, _consts[32]))
	bn = cB + 616
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cC != 0 {
		bo = bn
		goto aA
	}
	goto ay
az:
	cD = *(*int32)(unsafe.Add(a, _consts[32]))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+32)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+328)))
	bp = cF
	goto aB
y:
	br = 0
	m.StepsLeft = c - 1
	Fn3907(m, 16934501, br)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		w = am
		x = R
		y = I
		B = g
		z = br
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = c - 1
	Fn3907(m, 16883502, 0)
	a = m.M
	c = m.StepsLeft
	bs = 1
	cL = m.G1
	if cL == bs {
		w = az
		x = aA
		y = I
		B = g
		z = bs
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bw = bt
	bx = aB
	goto H
J:
	bB = by
	bC = aC
	goto K
L:
	bD = b + 16
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	cS = cR&49151 | ac
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(cS)
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b+1328))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+524))) = aF
	cT = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b+488))) = 2147483648500
	bE = b + 496
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(bE))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b+480))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b+812))) = cT
	m.StepsLeft = c - 1
	bF = Fn9751(m, 2004)
	a = m.M
	c = m.StepsLeft
	l = bF
	ad = bE
	t = base.B2i32(bF == aF)
	goto M
N:
	if t != 0 {
		F = l
		G = ad
		H = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	bG = b + 484
	*(*int32)(unsafe.Add(a, uint32(bG))) = l
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(l+2000))) = bH
	m.StepsLeft = c - 1
	u = Fn9751(m, 2004)
	a = m.M
	c = m.StepsLeft
	if u == bH {
		F = l
		G = u
		H = g
		goto b
	}
	bI = b + 496
	*(*int32)(unsafe.Add(a, uint32(bI))) = 2
	*(*int32)(unsafe.Add(a, uint32(bG))) = u
	*(*int32)(unsafe.Add(a, uint32(u+2000))) = l
	m.StepsLeft = c - 1
	n = Fn9751(m, 2004)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		F = n
		G = u
		H = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = 3
	bJ = b + 484
	*(*int32)(unsafe.Add(a, uint32(bJ))) = n
	*(*int32)(unsafe.Add(a, uint32(n+2000))) = u
	m.StepsLeft = c - 1
	ae = Fn9751(m, 2004)
	a = m.M
	c = m.StepsLeft
	if ae == 0 {
		F = n
		G = ae
		H = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b+496))) = 17179869188
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae
	bK = ae + 2000
	*(*int32)(unsafe.Add(a, uint32(bK))) = n
	af = n
	aG = bK
	goto O
P:
	cW = m.G1
	if cW == 2 {
		goto aW
	}
	f = k
	aQ = 0
aX:
	c2 = m.G1
	if c2 == 2 {
		goto aY
	}
	bM = 0
aZ:
	c9 = m.G1
	if c9 != 0 {
		goto a0
	}
	bN = 0
a1:
	da = m.G1
	if da == 0 {
		goto a2
	}
a3:
	db = m.G1
	bO = 0
	if base.B2i32(db == bO)|base.B2i32(bM == bO) != 0 {
		goto a4
	}
	aR = aQ
a5:
	dd = m.G1
	if dd == 0 {
		goto a6
	}
a7:
	df = m.G1
	if df == 0 {
		goto a8
	}
a9:
	dg = m.G1
	if dg == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dq = m.G1
	if dq == 1 {
		w = af
		x = aG
		y = t
		B = g
		z = 2
		goto a
	}
	aH = ag
	goto Q
aW:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	eg = *(*int64)(unsafe.Add(a, uint32(bL)+4))
	f = c1
	aQ = eg
	goto aX
bb:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = f
	*(*int64)(unsafe.Add(a, uint32(bP)+4)) = aQ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 12
	ag = 0
	goto e
aY:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bM = c8
	goto aZ
a0:
	bN = 1
	goto a1
a2:
	switch bN {
	case 0:
	case 1:
		goto a7
	default:
		goto a9
	}
	goto a3
a4:
	m.StepsLeft = c - 1
	eh = Fn9561(m)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto bb
	}
	aR = eh
	goto a5
a6:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b0
	b1 = 1000000000
	b2 = base.I64_div_u_s(aR, b1)
	*(*int64)(unsafe.Add(a, uint32(f))) = b2
	de = base.I32_div_u_s(base.I32_wrap_i64(aR-b2*b1), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(de)
	ag = 0
	goto e
a8:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	ag = 0
	goto e
ba:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	ag = -1
	goto e
R:
	if aH != 0 {
		goto bc
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ei = *(*int64)(unsafe.Add(a, uint32(k)))
	b3 = base.F64_add(base.F64_mul(base.F64_convert_i32_s(ds*1000), float64(1e-09)), base.F64_convert_i64_s(ei))
bd:
	bQ = b + 600
	*(*float64)(unsafe.Add(a, uint32(bQ))) = b3
	aI = bQ
	goto S
bc:
	b3 = float64(0)
	goto bd
T:
	m.StepsLeft = c - 1
	ej = Fn7943(m)
	a = m.M
	c = m.StepsLeft
	du = m.G1
	if du == 1 {
		w = af
		x = aI
		y = t
		B = g
		z = 3
		goto a
	}
	aj = ej
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b+588))) = 4096
	bR = b + 608
	*(*int64)(unsafe.Add(a, uint32(bR))) = aj
	ah = b + 556
	aJ = bR
	goto W
X:
	aK = 0
	dx = m.G1
	if dx == 2 {
		goto be
	}
	aL = aK
	aM = aK
bf:
	dE = m.G1
	if dE == 2 {
		goto bg
	}
	aN = aK
bh:
	dL = m.G1
	bT = 0
	if base.B2i32(dL == bT)|base.B2i32(aN == bT) != 0 {
		goto bi
	}
	aO = aM
bj:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aN == 1) != 0 {
		goto bk
	}
	v = aL
bl:
	dR = m.G1
	if dR == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d1 = m.G1
	if d1 == 1 {
		w = ah
		x = aJ
		y = t
		B = aj
		z = 4
		goto a
	}
	aP = bY
	goto Y
be:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bS)))
	dD = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aL = dC
	aM = dD
	goto bf
q:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bW
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aL
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	bY = 0
	goto p
bg:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aN = dK
	goto bh
bi:
	m.StepsLeft = c - 1
	dM = Fn4485(m, 48)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bV = aM
		bW = 0
		goto q
	}
	aO = dM
	goto bj
bk:
	m.StepsLeft = c - 1
	dP = Fn4485(m, 24)
	a = m.M
	c = m.StepsLeft
	bU = 1
	dQ = m.G1
	if dQ == bU {
		bV = aO
		bW = bU
		goto q
	}
	v = dP
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aO
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 18073952
	*(*int64)(unsafe.Add(a, uint32(v))) = 770
	bY = v
	goto p
Z:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(b+616))))
	el = int64(*(*uint32)(unsafe.Add(a, uint32(b+620))))
	em = int64(*(*uint32)(unsafe.Add(a, uint32(b+628))))
	en = *(*int64)(unsafe.Add(a, uint32(b+720)))
	eo = *(*int64)(unsafe.Add(a, uint32(b+744)))
	*(*int64)(unsafe.Add(a, uint32(b+1392))) = eo
	*(*int64)(unsafe.Add(a, uint32(b+1384))) = en
	*(*int64)(unsafe.Add(a, uint32(b+1376))) = em
	*(*int64)(unsafe.Add(a, uint32(b+1368))) = el
	*(*int64)(unsafe.Add(a, uint32(b+1360))) = ek
	m.G0 = k + 32
	m.StepsLeft = c
	return
aa:
	m.StepsLeft = c - 1
	Fn4346(m)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		w = F
		x = G
		y = t
		B = H
		z = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bl, bm, bn, bo, bp, j, bq, br, bs, bt, bu, bv, bw, bx, e int32
	var h, g, ax, x, ay, ab, ac, by, bz, bA, bB, bC, bD, bE, i, bF int32
	var bG, az, c, K, bH, bI, aA, aB, bJ, aC, aD, aE, ad, ae, af, ag int32
	var bK, aF, aG, bL, bM, ah, ai, bN, aH, aI, f, aJ, d, bO, aK, bP int32
	var bQ, bR, bS, bT, aL, A, y, B, aj, bU, C, bV, aM, bW, bX, aN int32
	var bY, aO, ak, bZ, b0, D, b1, b2, b3, b4, b5, aP, E, F, v, L int32
	var b6, b7, b8, b9, ca, cb, aQ, aR, aS, z, cc, aT, cd, ce, cf, cg int32
	var ch, aU, G, N, ci, cj, ck, cl, cm, cn, aV, H, O, co, cp, cq int32
	var aW, cr, al, cs, aX, P, ct, cu, aY, aZ, Q, a0, cv, I, cw, cx int32
	var cy, a1, cz, am, a2, a3, a4, cA, R, an, cB, S, cC, cD, cE, a5 int32
	var ao, T, ap, cF, U, cG, a6, cH, a7, cI, cJ, a8, cK, cL, a9, cM int32
	var ba, J, V, cN, cO, cP, cQ, aq, bb, bc, cR, W, bd, be, X, cS int32
	var cT, bf, Y, cU, cV, cW, bg, ar, as, cX, cY, bh, bi, bj, at, au int32
	var av, cZ, Z, aa, c0, c1, bk, aw, c2, k, l, n, o, p, q, r int32
	var s, t, c3, c4, c5, c6, c7, c8, u, c9, da, db int32
	_, _ = b8, cO
	w = 0
	bl = m.G1
	if bl == 2 {
		goto m
	}
	e = l0
	h = l1
	g = l2
	ax = w
	x = w
	ay = w
	ab = w
	ac = w
n:
	by = m.G1
	if by == 2 {
		goto o
	}
	i = w
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	c = ax
	K = ay
r:
	bH = m.G1
	if bH == 0 {
		goto s
	}
	af = x
	ag = K
t:
	bK = m.G1
	aF = 0
	if base.B2i32(bK == aF)|base.B2i32(i == aF) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	ah = af
	ai = ag
g:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	aH = h
	aI = ai
y:
	f = aH
	aJ = ah
	d = aI
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	y = aJ
	B = ab
	aj = ac
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	C = aj
D:
	bV = m.G1
	aM = 0
	if C&base.B2i32(bV == aM) == aM {
		goto E
	}
	ak = y
F:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
	F = ak
	v = B
	L = C
H:
	b6 = m.G1
	if b6 == 0 {
		goto I
	}
J:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
e:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	aQ = v
M:
	aR = F
	aS = aQ
	z = L
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	G = aR
	N = aS
P:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	O = N
R:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	aW = G
T:
	cr = m.G1
	if cr == 0 {
		goto U
	}
	aX = aW
	P = O
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	Q = aX
	a0 = P
X:
	cv = m.G1
	if cv == 0 {
		goto Y
	}
	I = a0
Z:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	a1 = Q
ab:
	cz = m.G1
	if cz == 0 {
		goto ac
	}
	a2 = a1
ad:
	a3 = a2
	a4 = I
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	R = a3
	an = a4
ag:
	cB = m.G1
	if cB == 0 {
		goto ah
	}
	S = c
ai:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 5) != 0 {
		goto aj
	}
	a5 = S
ak:
	ao = a5
	T = R
	ap = an
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	J = g
	V = ao
an:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 6) != 0 {
		goto ao
	}
ap:
	cQ = m.G1
	if cQ == 0 {
		goto aq
	}
	bb = J
	bc = V
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	bd = bc
at:
	be = bb
	X = bd
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
	Y = e
aw:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 7) != 0 {
		goto ax
	}
	bg = Y
ay:
	ar = bg
	as = X
h:
	cX = m.G1
	if cX == 0 {
		goto az
	}
	bi = ar
	bj = T
aA:
	at = bi
	au = as
	av = bj
i:
	cZ = m.G1
	if cZ == 0 {
		goto aB
	}
	Z = at
	aa = au
f:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
	aw = aa
j:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 32
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	br = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bq
	h = bx
	g = br
	ax = bs
	x = bt
	ay = bu
	ab = bv
	ac = bw
	goto n
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = t
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 32
	m.StepsLeft = b
	return 0
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	i = bE
	goto p
q:
	if g != 0 {
		goto aE
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+564)))
	az = bG
aF:
	c = az
	K = base.B2i32(h&255 == 14)
	goto r
aE:
	az = g
	goto aF
s:
	if K != 0 {
		ah = x
		ai = K
		goto g
	}
	bI = base.B2i32(h == 0)
	if h == 0 {
		ad = x
		ae = bI
		goto k
	}
	aA = h & 3
	if aA != 0 {
		ad = x
		ae = aA
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = base.B2i32(aB&31 == 20)
	if aB&31 == 20 {
		ah = x
		ai = bJ
		goto g
	}
	aC = 2
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = base.B2i32(aD&31 == 8)
	if aD&31 == 8 {
		f = h
		aJ = aE
		d = aC
		goto z
	}
	ad = aE
	ae = aC
k:
	af = ad
	ag = ae
	goto t
u:
	aG = 0
	m.StepsLeft = b - 1
	Fn3907(m, 16844617, aG)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		k = e
		l = h
		n = g
		o = c
		p = af
		q = ag
		r = ab
		s = ac
		t = aG
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aH = 2
	aI = h
	goto y
A:
	aK = *(*int32)(unsafe.Add(a, _consts[55]))
	if c&1 != 0 {
		goto aG
	}
	if c&2 != 0 {
		goto aH
	}
	if c&4 != 0 {
		goto aI
	}
	if c&8 != 0 {
		goto aJ
	}
	bT = *(*int32)(unsafe.Add(a, _consts[60]))
	if c&32 != 0 {
		goto aK
	}
	aL = 2
aL:
	A = aL
b:
	y = A
	B = aK
	aj = base.B2i32(d == aK)
	goto B
aG:
	bP = *(*int32)(unsafe.Add(a, _consts[56]))
	A = bP
	goto b
aH:
	bQ = *(*int32)(unsafe.Add(a, _consts[57]))
	A = bQ
	goto b
aI:
	bR = *(*int32)(unsafe.Add(a, _consts[58]))
	A = bR
	goto b
aJ:
	bS = *(*int32)(unsafe.Add(a, _consts[59]))
	A = bS
	goto b
aK:
	aL = bT
	goto aL
C:
	if aj != 0 {
		at = e
		au = c
		av = y
		goto i
	}
	C = base.B2i32(f == 2)
	goto D
E:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto aM
	}
	aO = y
aN:
	ak = aO
	goto F
aM:
	m.StepsLeft = b - 1
	bX = Fn4667(m, f, B, y)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bY = m.G1
	if bY == aN {
		k = e
		l = f
		n = g
		o = c
		p = y
		q = d
		r = B
		s = C
		t = aN
		goto a
	}
	aO = bX
	goto aN
G:
	if g != 0 {
		aR = ak
		aS = B
		z = C
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[68]))
	D = *(*int32)(unsafe.Add(a, uint32(e+784)))
	if D&1 != 0 {
		goto aO
	}
	if D&2 != 0 {
		goto aP
	}
	if D&4 != 0 {
		goto aQ
	}
	if D&8 != 0 {
		goto aR
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if D&32 != 0 {
		goto aS
	}
	aP = 2
aT:
	E = aP
c:
	F = E
	v = b0
	L = base.B2i32(f == 2)
	goto H
aO:
	b1 = *(*int32)(unsafe.Add(a, _consts[56]))
	E = b1
	goto c
aP:
	b2 = *(*int32)(unsafe.Add(a, _consts[57]))
	E = b2
	goto c
aQ:
	b3 = *(*int32)(unsafe.Add(a, _consts[58]))
	E = b3
	goto c
aR:
	b4 = *(*int32)(unsafe.Add(a, _consts[59]))
	E = b4
	goto c
aS:
	aP = b5
	goto aT
I:
	if L != 0 {
		goto e
	}
	if d == v {
		goto e
	}
	goto J
K:
	m.StepsLeft = b - 1
	b8 = Fn4667(m, f, v, F)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		k = e
		l = f
		n = g
		o = c
		p = F
		q = d
		r = v
		s = L
		t = 2
		goto a
	}
	goto e
L:
	cb = base.B2i32(d == v)
	if d == v {
		at = e
		au = c
		av = F
		goto i
	}
	aQ = cb
	goto M
O:
	aT = *(*int32)(unsafe.Add(a, _consts[61]))
	if aT != d {
		G = aT
		N = base.B2i32(f == 2)
		goto P
	}
	if c&256 != 0 {
		goto aU
	}
	if c&512 != 0 {
		goto aV
	}
	if c&1024 != 0 {
		goto aW
	}
	if c&2048 != 0 {
		goto aX
	}
	ch = *(*int32)(unsafe.Add(a, _consts[66]))
	if c&4096 != 0 {
		goto aY
	}
	aU = 2
aZ:
	m.StepsLeft = b
	return aU
aU:
	cd = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b
	return cd
aV:
	ce = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b
	return ce
aW:
	cf = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b
	return cf
aX:
	cg = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b
	return cg
aY:
	aU = ch
	goto aZ
Q:
	if N != 0 {
		aX = G
		P = N
		goto V
	}
	if c&256 != 0 {
		goto a0
	}
	if c&512 != 0 {
		goto a1
	}
	if c&1024 != 0 {
		goto a2
	}
	if c&2048 != 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, _consts[66]))
	if c&4096 != 0 {
		goto a4
	}
	aV = 2
a5:
	H = aV
d:
	O = H
	goto R
a0:
	cj = *(*int32)(unsafe.Add(a, _consts[62]))
	H = cj
	goto d
a1:
	ck = *(*int32)(unsafe.Add(a, _consts[63]))
	H = ck
	goto d
a2:
	cl = *(*int32)(unsafe.Add(a, _consts[64]))
	H = cl
	goto d
a3:
	cm = *(*int32)(unsafe.Add(a, _consts[65]))
	H = cm
	goto d
a4:
	aV = cn
	goto a5
S:
	m.StepsLeft = b - 1
	cp = Fn4667(m, f, G, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = e
		l = f
		n = g
		o = c
		p = G
		q = d
		r = O
		s = z
		t = 3
		goto a
	}
	aW = cp
	goto T
U:
	al = *(*int32)(unsafe.Add(a, _consts[67]))
	cs = base.B2i32(d != al)
	if d != al {
		Q = al
		a0 = cs
		goto X
	}
	aw = c
	goto j
W:
	cu = *(*int32)(unsafe.Add(a, _consts[67]))
	if d == cu {
		aw = c
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[69]))
	aZ = base.B2i32(d == aY)
	if d == aY {
		a3 = aZ
		a4 = P
		goto ae
	}
	ao = c
	T = aZ
	ap = P
	goto al
Y:
	I = c << 17 >> 31 & 6
	goto Z
aa:
	m.StepsLeft = b - 1
	cx = Fn4667(m, f, Q, I)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		k = e
		l = f
		n = g
		o = c
		p = Q
		q = d
		r = I
		s = z
		t = 4
		goto a
	}
	a1 = cx
	goto ab
ac:
	am = *(*int32)(unsafe.Add(a, _consts[69]))
	if d != am {
		R = am
		an = I
		goto ag
	}
	a2 = am
	goto ad
af:
	m.StepsLeft = b
	return c << 18 >> 31 & 6
ah:
	S = c << 18 >> 31 & 6
	goto ai
aj:
	m.StepsLeft = b - 1
	cD = Fn4667(m, f, R, S)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		k = e
		l = f
		n = g
		o = S
		p = R
		q = d
		r = an
		s = z
		t = 5
		goto a
	}
	a5 = cD
	goto ak
am:
	if g != 0 {
		bb = g
		bc = ao
		goto ar
	}
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	if U == d {
		goto a6
	}
	if f != 2 {
		goto a7
	}
	cL = *(*int32)(unsafe.Add(a, _consts[71]))
	if d == cL {
		Z = e
		aa = U
		goto f
	}
	ar = e
	as = U
	goto h
a6:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	a6 = cG & 3
	if a6 == 0 {
		goto a8
	}
	if a6 == 1 {
		goto a9
	}
	a7 = 18724524
ba:
	cI = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.StepsLeft = b
	return cI
a8:
	cH = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b
	return cH
a9:
	a7 = 18724520
	goto ba
l:
	J = ba
	V = U
	goto an
bb:
	if a8 == 1 {
		goto bc
	}
	a9 = 18724524
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cM
	goto l
a7:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	a8 = cJ & 3
	if a8 != 0 {
		goto bb
	}
	cK = *(*int32)(unsafe.Add(a, _consts[72]))
	ba = cK
	goto l
bc:
	a9 = 18724520
	goto bd
ao:
	m.StepsLeft = b - 1
	cO = Fn4667(m, f, V, J)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		k = e
		l = f
		n = J
		o = V
		p = T
		q = d
		r = ap
		s = z
		t = 6
		goto a
	}
	goto ap
aq:
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	if d != aq {
		be = J
		X = aq
		goto au
	}
	Z = e
	aa = aq
	goto f
as:
	W = *(*int32)(unsafe.Add(a, _consts[71]))
	if d == W {
		Z = e
		aa = W
		goto f
	}
	if f == 2 {
		ar = e
		as = W
		goto h
	}
	bd = W
	goto at
av:
	cT = *(*int32)(unsafe.Add(a, uint32(e+768)))
	bf = 1
	Y = cT<<(uint(bf)%32) | bf
	goto aw
ax:
	m.StepsLeft = b - 1
	cV = Fn4667(m, f, X, Y)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = Y
		l = f
		n = be
		o = X
		p = T
		q = d
		r = ap
		s = z
		t = 7
		goto a
	}
	bg = cV
	goto ay
az:
	cY = base.B2i32(d == 2)
	if d == 2 {
		goto be
	}
	bh = 10
bf:
	bi = cY
	bj = bh
	goto aA
be:
	bh = f
	goto bf
aB:
	m.StepsLeft = b
	return av
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(Z+768)))
	bk = 1
	m.StepsLeft = b
	return c1<<(uint(bk)%32) | bk
aD:
	m.StepsLeft = b
	return aw << 17 >> 31 & 6
}
func Fn4563(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bB, bC, bD, bE, bF, t, bG, bH, bI, bJ, bK, c, aG, ar, z int32
	var aH, bL, bM, bN, bO, bP, bQ, bR, d, bS, bT, aI, bU, H, u, bV int32
	var aJ, aK, as, bW, aL, bX, bY, aM, aN, at, bZ, aO, b0, A, B, b1 int32
	var aP, b2, b3, b4, b5, b6, b7, aQ, b8, p, b9, ca, cb, cc, cd, ce int32
	var cf, aR, cg, aS, ch, ci, aT, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, aU, cu, cv, cw, I, aV, cx, J, cy, cz, aW, au, aX, aY int32
	var aZ, a0, cA, av, cB, r, s, cC, cD, cE, cF, K, cG, cH, L, cI int32
	var a1, a2, aw, cJ, cK, N, cL, cM, cN, cO, O, cP, a3, cQ, cR, cS int32
	var a4, cT, ax, a5, a6, P, ay, cU, cV, cW, a7, cX, az, cY, a8, a9 int32
	var Q, k, cZ, C, R, c0, c1, ba, c2, S, bb, bc, c3, c4, c5, c6 int32
	var c7, c8, bd, c9, T, U, da, V, db, dc, dd, de, df, be, dg, bf int32
	var dh, W, X, di, Y, dj, dk, dl, dm, dn, bg, do, bh, dp, Z, aa int32
	var dq, ab, dr, ds, dt, du, dv, bi, dw, bj, dx, D, ac, dy, ad, dz int32
	var dA, dB, dC, dD, x, dE, dF, aA, ae, dG, dH, dI, af, v, dJ, dK int32
	var dL, bk, dM, ag, dN, dO, dP, bl, dQ, ah, dR, dS, dT, bm, dU, ai int32
	var dV, dW, dX, bn, dY, aj, dZ, d0, d1, ak, al, d2, d3, d4, e, f int32
	var g, h, d5, d6, d7, d8, d9, ea, w, eb, ec, ed int32
	var bo, ee, ef, E, o, eg, aB, F, eh, aC, ei, aD, bp, bq, br, am int64
	var ej, aE, bs, an, G, ek, bt, q, el, ao, bu, aF, bv, bw, bx, ap int64
	var aq, by, bz, bA, l, n, i, j int64
	_, _, _, _, _, _ = c4, dc, dk, ds, dA, d0
	y = 0
	bo = 0
	bB = m.G1
	if bB == 2 {
		goto l
	}
	c = l0
	aG = y
	ar = y
	z = y
	aH = y
	E = bo
	o = bo
m:
	bL = m.G1
	if bL == 2 {
		goto n
	}
	d = y
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	H = aG
	u = aH
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	as = H
s:
	bW = m.G1
	aL = 0
	if base.B2i32(bW == aL)|base.B2i32(d == aL) != 0 {
		goto t
	}
	aB = E
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	aN = as
w:
	at = aN
	F = aB
e:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	A = at
	B = ar
y:
	b1 = m.G1
	if B != 0 {
		goto z
	}
	aP = 1
A:
	if aP != 0 {
		goto B
	}
	aZ = B
	a0 = z
	an = F
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	r = aZ
	s = a0
E:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	K = A
I:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	L = K
	G = an
K:
	cI = m.G1
	if cI == 0 {
		goto L
	}
	aw = L
M:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	bt = G
O:
	N = aw
	q = bt
f:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	O = N
S:
	cP = m.G1
	if O != 0 {
		goto T
	}
	a3 = 1
U:
	if a3 != 0 {
		goto V
	}
W:
	cS = m.G1
	if cS == 0 {
		goto X
	}
	P = O
	ay = s
Y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	ao = o
aa:
	cW = m.G1
	if cW == 0 {
		goto ab
	}
	a8 = P
	a9 = ay
	bz = q
	bA = ao
ac:
	Q = a8
	k = a9
	l = bz
	n = bA
c:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	C = Q
	R = r
ae:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto af
	}
	if R != 0 {
		af = C
		v = R
		goto ag
	}
	ba = c + 88
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = ba
	bb = base.B2i32(c2 == 0)
ah:
	if bb != 0 {
		goto ai
	}
	bc = 1
aj:
	if bc != 0 {
		goto g
	}
ak:
	c8 = m.G1
	if c8 == 0 {
		goto al
	}
	T = C
	U = S
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	V = U
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 8) != 0 {
		goto ao
	}
ap:
	de = m.G1
	if de == 0 {
		goto aq
	}
ar:
	be = V
as:
	dg = m.G1
	if dg == 0 {
		goto at
	}
	W = T
	X = be
au:
	di = m.G1
	if di == 0 {
		goto av
	}
	Y = X
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 9) != 0 {
		goto aw
	}
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
az:
	bg = Y
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	Z = W
	aa = bg
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
	ab = aa
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 10) != 0 {
		goto aE
	}
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
aH:
	bi = ab
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	D = Z
	ac = bi
aK:
	dy = m.G1
	if dy == 0 {
		goto aL
	}
	ad = ac
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 11) != 0 {
		goto aM
	}
aN:
	dC = m.G1
	if dC == 0 {
		goto aO
	}
aP:
	x = ad
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	ae = D
aS:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 12) != 0 {
		goto aT
	}
aU:
	dI = m.G1
	if dI == 0 {
		ak = ae
		al = x
		goto d
	}
	af = ae
	v = x
ag:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 13) != 0 {
		goto aV
	}
	bk = af
aW:
	dM = m.G1
	if dM != 0 {
		goto aX
	}
	ag = c + 112
aY:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 14) != 0 {
		goto aZ
	}
	bl = ag
a0:
	dQ = m.G1
	if dQ != 0 {
		goto a1
	}
	ah = c + 200
a2:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 15) != 0 {
		goto a3
	}
	bm = ah
a4:
	dU = m.G1
	if dU != 0 {
		goto a5
	}
	ai = c + 288
a6:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 16) != 0 {
		goto a7
	}
	bn = ai
a8:
	dY = m.G1
	if dY != 0 {
		goto a9
	}
	aj = c + 376
ba:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 17) != 0 {
		goto bb
	}
bc:
	ak = aj
	al = v
d:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 18) != 0 {
		goto bd
	}
be:
	d4 = m.G1
	if d4 == 0 {
		goto bf
	}
bg:
	m.StepsLeft = b
	return
l:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 36
	bF = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ee = *(*int64)(unsafe.Add(a, uint32(t)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = *(*int64)(unsafe.Add(a, uint32(t)+12))
	c = bG
	aG = bK
	ar = bH
	z = bI
	aH = bJ
	E = ef
	o = ee
	goto m
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = h
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = j
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 36
	m.StepsLeft = b
	return
n:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d = bR
	goto o
p:
	bT = m.G0
	aI = bT - 32
	m.G0 = aI
	bU = *(*int32)(unsafe.Add(a, uint32(c+560)))
	H = base.B2i32(bU == 0)
	u = aI
	goto q
r:
	if H != 0 {
		at = H
		F = E
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+572)))
	aK = base.B2i32(aJ == 0)
	if aJ == 0 {
		at = aK
		F = E
		goto e
	}
	as = aK
	goto s
t:
	m.StepsLeft = b - 1
	eg = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		e = as
		f = ar
		g = z
		i = E
		j = o
		h = 0
		goto a
	}
	aB = eg
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(c+664))) = 0
	aM = c + 704
	*(*int64)(unsafe.Add(a, uint32(aM))) = aB
	aN = aM
	goto w
x:
	aO = c + 17
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	A = aO
	B = base.B2i32(b0&64 == 0)
	goto y
z:
	aP = b1
	goto A
B:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 1) != 0 {
		goto bh
	}
	J = B
bi:
	cy = m.G1
	if cy == 0 {
		goto bj
	}
	aX = J
	aY = z
	bs = F
bk:
	aZ = aX
	a0 = aY
	an = bs
	goto C
bh:
	b3 = m.G1
	if b3 == 2 {
		goto bl
	}
	p = u
	aC = 0
bm:
	b9 = m.G1
	if b9 == 2 {
		goto bn
	}
	aR = 0
bo:
	cg = m.G1
	if cg != 0 {
		goto bp
	}
	aS = 0
bq:
	ch = m.G1
	if ch == 0 {
		goto br
	}
bs:
	ci = m.G1
	aT = 0
	if base.B2i32(ci == aT)|base.B2i32(aR == aT) != 0 {
		goto bt
	}
	aD = aC
bu:
	ck = m.G1
	if ck == 0 {
		goto bv
	}
bw:
	cm = m.G1
	if cm == 0 {
		goto bx
	}
by:
	cn = m.G1
	if cn == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = 1
	cx = m.G1
	if cx == aV {
		e = A
		f = B
		g = z
		i = F
		j = o
		h = aV
		goto a
	}
	J = I
	goto bi
bl:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eh = *(*int64)(unsafe.Add(a, uint32(aQ)+4))
	p = b8
	aC = eh
	goto bm
bA:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = aC
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 12
	I = 0
	goto b
bn:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aR = cf
	goto bo
bp:
	aS = 1
	goto bq
br:
	switch aS {
	case 0:
	case 1:
		goto bw
	default:
		goto by
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	ei = Fn9561(m)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto bA
	}
	aD = ei
	goto bu
bv:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bp
	bq = 1000000000
	br = base.I64_div_u_s(aD, bq)
	*(*int64)(unsafe.Add(a, uint32(p))) = br
	cl = base.I32_div_u_s(base.I32_wrap_i64(aD-br*bq), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(cl)
	I = 0
	goto b
bx:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(p))) = am
	I = 0
	goto b
bz:
	*(*int32)(unsafe.Add(a, _consts[14])) = 28
	I = -1
	goto b
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ej = *(*int64)(unsafe.Add(a, uint32(u)))
	if J != 0 {
		goto bB
	}
	aE = ej
bC:
	*(*int64)(unsafe.Add(a, uint32(c+752))) = aE
	aW = cz * 1000
	if J != 0 {
		goto bD
	}
	au = aW
bE:
	*(*int32)(unsafe.Add(a, uint32(c+760))) = au
	aX = au
	aY = aW
	bs = aE
	goto bk
bB:
	aE = 0
	goto bC
bD:
	au = 0
	goto bE
D:
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = av
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	r = cB
	s = av
	goto E
F:
	m.StepsLeft = b - 1
	Fn4567(m, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		e = A
		f = r
		g = s
		i = an
		j = o
		h = 2
		goto a
	}
	goto G
H:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	K = base.B2i32(cF&1 == 0)
	goto I
J:
	if K != 0 {
		Q = K
		k = s
		l = an
		n = o
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+560)))
	L = base.B2i32(cH == 0)
	G = 0
	goto K
L:
	if L != 0 {
		N = L
		q = G
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+572)))
	a2 = base.B2i32(a1 == 0)
	if a1 == 0 {
		N = a2
		q = G
		goto f
	}
	aw = a2
	goto M
N:
	m.StepsLeft = b - 1
	ek = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		e = aw
		f = r
		g = s
		i = G
		j = o
		h = 3
		goto a
	}
	bt = ek
	goto O
P:
	m.StepsLeft = b - 1
	Fn4568(m, c)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		e = N
		f = r
		g = s
		i = q
		j = o
		h = 4
		goto a
	}
	goto Q
R:
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	O = cO
	goto S
T:
	a3 = cP
	goto U
V:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 5) != 0 {
		goto bF
	}
bG:
	goto W
bF:
	m.StepsLeft = b - 1
	Fn4569(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		e = O
		f = r
		g = s
		i = q
		j = o
		h = 5
		goto a
	}
	goto bG
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	cT = base.B2i32(a4 == 0)
	if a4 == 0 {
		Q = cT
		k = s
		l = q
		n = o
		goto c
	}
	ax = c + 572
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a6 = base.B2i32(a5 == 0)
	if a5 == 0 {
		Q = ax
		k = a6
		l = q
		n = o
		goto c
	}
	P = ax
	ay = a6
	goto Y
Z:
	m.StepsLeft = b - 1
	el = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		e = P
		f = r
		g = ay
		i = q
		j = o
		h = 6
		goto a
	}
	ao = el
	goto aa
ab:
	bu = ao - q
	if uint64(ao) < uint64(bu) {
		goto bH
	}
	aF = bu
bI:
	a7 = c + 664
	bv = *(*int64)(unsafe.Add(a, uint32(a7)))
	bw = aF + bv
	if uint64(bw) < uint64(bv) {
		goto bJ
	}
	bx = bw
bK:
	*(*int64)(unsafe.Add(a, uint32(a7))) = bx
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	az = cX + 80
	ap = *(*int64)(unsafe.Add(a, uint32(az)))
	aq = ap + aF
	cY = base.B2i32(uint64(aq) < uint64(ap))
	if uint64(aq) < uint64(ap) {
		goto bL
	}
	by = aq
bM:
	*(*int64)(unsafe.Add(a, uint32(az))) = by
	a8 = az
	a9 = cY
	bz = aq
	bA = ap
	goto ac
bH:
	aF = 0
	goto bI
bJ:
	bx = -1
	goto bK
bL:
	by = -1
	goto bM
ad:
	C = c + 24
	R = base.B2i32(r&4 == 0)
	goto ae
af:
	S = R
	bb = k
	goto ah
ai:
	bc = c0
	goto aj
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 7) != 0 {
		goto bN
	}
bO:
	c6 = m.G1
	if c6 == 0 {
		goto bP
	}
bQ:
	goto ak
bN:
	m.StepsLeft = b - 1
	c4 = Fn4564(m, c, C)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		e = C
		f = S
		g = k
		i = l
		j = n
		h = 7
		goto a
	}
	goto bO
bP:
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if c7 != 0 {
		goto g
	}
	goto bQ
al:
	bd = c + 176
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	T = bd
	U = base.B2i32(c9 == 0)
	goto am
an:
	if U != 0 {
		be = U
		goto as
	}
	V = c + 112
	goto h
ao:
	m.StepsLeft = b - 1
	dc = Fn4564(m, c, V)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		e = T
		f = V
		g = k
		i = l
		j = n
		h = 8
		goto a
	}
	goto ap
aq:
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if df != 0 {
		goto h
	}
	goto ar
at:
	bf = c + 264
	dh = *(*int32)(unsafe.Add(a, uint32(bf)))
	W = bf
	X = base.B2i32(dh == 0)
	goto au
av:
	if X != 0 {
		bg = X
		goto aA
	}
	Y = c + 200
	goto i
aw:
	m.StepsLeft = b - 1
	dk = Fn4564(m, c, Y)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		e = W
		f = Y
		g = k
		i = l
		j = n
		h = 9
		goto a
	}
	goto ax
ay:
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	if dn != 0 {
		goto i
	}
	goto az
aB:
	bh = c + 352
	dp = *(*int32)(unsafe.Add(a, uint32(bh)))
	Z = bh
	aa = base.B2i32(dp == 0)
	goto aC
aD:
	if aa != 0 {
		bi = aa
		goto aI
	}
	ab = c + 288
	goto j
aE:
	m.StepsLeft = b - 1
	ds = Fn4564(m, c, ab)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		e = Z
		f = ab
		g = k
		i = l
		j = n
		h = 10
		goto a
	}
	goto aF
aG:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dv != 0 {
		goto j
	}
	goto aH
aJ:
	bj = c + 440
	dx = *(*int32)(unsafe.Add(a, uint32(bj)))
	D = bj
	ac = base.B2i32(dx == 0)
	goto aK
aL:
	if ac != 0 {
		x = ac
		goto aQ
	}
	ad = c + 376
	goto k
aM:
	m.StepsLeft = b - 1
	dA = Fn4564(m, c, ad)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		e = D
		f = ad
		g = k
		i = l
		j = n
		h = 11
		goto a
	}
	goto aN
aO:
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if dD != 0 {
		goto k
	}
	goto aP
aR:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if dF&3 == 0 {
		ak = D
		al = x
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if aA != 0 {
		ak = aA
		al = x
		goto d
	}
	ae = aA
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4565(m, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		e = ae
		f = x
		g = k
		i = l
		j = n
		h = 12
		goto a
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	dK = Fn4564(m, c, af)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		e = af
		f = v
		g = k
		i = l
		j = n
		h = 13
		goto a
	}
	bk = dK
	goto aW
aX:
	ag = bk
	goto aY
aZ:
	m.StepsLeft = b - 1
	dO = Fn4564(m, c, ag)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		e = ag
		f = v
		g = k
		i = l
		j = n
		h = 14
		goto a
	}
	bl = dO
	goto a0
a1:
	ah = bl
	goto a2
a3:
	m.StepsLeft = b - 1
	dS = Fn4564(m, c, ah)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		e = ah
		f = v
		g = k
		i = l
		j = n
		h = 15
		goto a
	}
	bm = dS
	goto a4
a5:
	ai = bm
	goto a6
a7:
	m.StepsLeft = b - 1
	dW = Fn4564(m, c, ai)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		e = ai
		f = v
		g = k
		i = l
		j = n
		h = 16
		goto a
	}
	bn = dW
	goto a8
a9:
	aj = bn
	goto ba
bb:
	m.StepsLeft = b - 1
	d0 = Fn4564(m, c, aj)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		e = aj
		f = v
		g = k
		i = l
		j = n
		h = 17
		goto a
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4566(m, c)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		e = ak
		f = al
		g = k
		i = l
		j = n
		h = 18
		goto a
	}
	goto be
bf:
	m.G0 = u + 32
	goto bg
}
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cy, cz, cA, cB, cC, u, cD, cE, cF, cG, cH, cI, D, v, i int32
	var bg, bh, bi, cJ, cK, cL, cM, cN, cO, cP, d, cQ, cR, aj, bj, ak int32
	var cS, cT, al, bk, q, am, E, cU, bl, cV, bm, bn, cW, cX, cY, cZ int32
	var c0, N, c1, c2, c3, c4, an, O, F, bo, c5, c6, c7, c8, c9, da int32
	var db, bp, dc, dd, w, bq, br, ao, ap, P, de, bs, df, dg, bt, dh int32
	var di, dj, dk, dl, dm, dn, Q, do, dp, dq, bu, dr, aq, ds, k, dt int32
	var ar, x, du, bv, dv, bw, dw, dx, G, dy, n, as, dz, bx, at, R int32
	var au, dA, by, dB, dC, dD, dE, dF, av, dG, dH, dI, S, aw, bz, dJ int32
	var dK, dL, dM, dN, dO, dP, bA, dQ, dR, bB, y, dS, bC, bD, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, ax, d3, d4, d5, d6, d7, bE, bF int32
	var l, d8, T, d9, ea, eb, ec, bG, r, ed, ee, ef, eg, eh, ei, U int32
	var ej, ek, el, em, bH, bI, s, ay, en, eo, ep, eq, er, es, et, bJ int32
	var eu, ev, c, p, ew, H, ex, bK, ey, az, bL, aA, V, bM, aB, aC int32
	var aD, aE, bN, W, aF, aG, aH, ez, bO, aI, eA, eB, eC, eD, eE, z int32
	var eF, eG, eH, eI, eJ, eK, aJ, aK, aL, X, bP, bQ, eL, eM, eN, eO int32
	var eP, eQ, eR, bR, eS, eT, aM, bS, aN, aO, eU, bT, eV, eW, bU, eX int32
	var eY, eZ, e0, e1, e2, e3, A, e4, e5, e6, bV, e7, aP, e8, e9, fa int32
	var fb, fc, fd, fe, ff, Y, fg, fh, fi, bW, fj, j, fk, bX, fl, bY int32
	var bZ, aQ, fm, aR, fn, fo, fp, fq, fr, aS, fs, ft, fu, I, b0, b1 int32
	var fv, fw, fx, fy, fz, fA, fB, b2, fC, b3, fD, Z, aa, fE, b4, aT int32
	var fF, fG, t, fH, aU, b5, fI, b6, b7, fJ, fK, fL, fM, fN, fO, aV int32
	var fP, fQ, fR, b8, fS, b9, J, ab, ac, fT, B, K, L, fU, fV, fW int32
	var ca, aW, aX, fX, fY, ad, fZ, f0, f1, aY, ae, af, f2, aZ, f3, f4 int32
	var f5, f6, f7, cb, f8, f9, cc, cd, ga, gb, gc, gd, ge, gf, gg, ce int32
	var gh, gi, a0, cf, a1, a2, gj, cg, gk, gl, gm, gn, gp, gq, gr, gs int32
	var ch, gt, gu, gv, gw, gx, gy, ag, gz, gA, gB, ci, a3, a4, gC, gD int32
	var ah, gE, cj, gF, gG, gH, gI, gJ, ck, gK, gL, ai, a5, gM, gN, gO int32
	var gP, gQ, gR, gS, a6, gT, cl, gU, gV, a7, gW, cm, gX, gY, cn, co int32
	var gZ, g0, g1, g2, g3, g4, cp, g5, g6, g7, g8, g9, a8, a9, ba, ha int32
	var bb, hb, hc, hd, he, hf, cq, hg, hh, cr, cs, hi, hj, hk, hl, hm int32
	var hn, ho, ct, hp, hq, bc, cu, bd, be, hr, cv, hs, ht, hu, hv, hw int32
	var hx, hy, hz, cw, hA, hB, hC, hD, hE, hF, bf, hG, hH, hI, e, f int32
	var g, h, hJ, hK, hL, hM, hN, hO, C, hP, hQ, hR int32
	var hS, cx, hT int64
	o = 0
	cy = m.G1
	if cy == 2 {
		goto o
	}
	D = l0
	v = l1
	i = l2
	bg = o
	bh = o
	bi = o
p:
	cJ = m.G1
	if cJ == 2 {
		goto q
	}
	d = o
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	bk = o
	q = bg
	am = bh
	E = bi
t:
	cU = m.G1
	bl = 0
	if bk&base.B2i32(cU == bl) == bl {
		goto u
	}
	k = D
v:
	dt = m.G1
	if dt == 0 {
		goto w
	}
	x = q
x:
	du = m.G1
	if x != 0 {
		goto y
	}
	bv = 1
z:
	if bv != 0 {
		goto A
	}
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	n = k
	as = x
D:
	dz = m.G1
	if dz|as == 0 {
		goto E
	}
	R = i
	au = as
F:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
H:
	d7 = m.G1
	if d7 != 0 {
		goto I
	}
	bE = E
J:
	bF = R
	l = bE
K:
	d8 = m.G1
	if d8 != 0 {
		goto L
	}
	T = base.B2i32(v&1 == 0)
M:
	d9 = m.G1
	if T|d9 != 0 {
		goto N
	}
	r = v >> 1
O:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	j = r
Q:
	fk = m.G1
	if fk == 0 {
		goto R
	}
	aQ = n
S:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	b9 = aQ
U:
	J = b9
	ab = j
	ac = l
b:
	fT = m.G1
	if fT == 0 {
		goto V
	}
	B = J
	K = ab
	L = ac
c:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	fW = m.G1
	if fW == 0 {
		goto Y
	}
	ca = B
	aW = K
	aX = L
Z:
	fX = m.G1
	if fX == 0 {
		goto aa
	}
	ad = ca
ab:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(d == 7) != 0 {
		goto ac
	}
ad:
	f1 = m.G1
	if f1 == 0 {
		goto ae
	}
	aY = ad
	ae = aW
	af = aX
af:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 8) != 0 {
		goto ag
	}
ah:
	gx = m.G1
	if gx == 0 {
		goto ai
	}
	ag = aY
aj:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 9) != 0 {
		goto ak
	}
al:
	gB = m.G1
	if gB == 0 {
		goto am
	}
	ci = ag
	a3 = ae
	a4 = af
an:
	gC = m.G1
	if gC == 0 {
		goto ao
	}
	ah = ci
ap:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 10) != 0 {
		goto aq
	}
ar:
	g9 = m.G1
	if g9 == 0 {
		goto as
	}
	a8 = ah
	a9 = a3
	ba = a4
at:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 11) != 0 {
		goto au
	}
av:
	hE = m.G1
	if hE == 0 {
		goto aw
	}
	bf = a8
ax:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(d == 12) != 0 {
		goto ay
	}
az:
	hI = m.G1
	if hI == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	D = cD
	v = cE
	i = cF
	bg = cG
	bh = cI
	bi = cH
	goto p
a:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = h
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = am
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 24
	m.StepsLeft = b
	return 0
q:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	d = cP
	goto r
s:
	cR = m.G0
	aj = cR - 16
	m.G0 = aj
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj
	ak = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	cS = *(*int32)(unsafe.Add(a, uint32(ak+248)))
	if cS != 0 {
		goto aB
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak+244)))
	al = cT
aC:
	bk = base.B2i32(al == 2)
	q = al
	am = ak
	E = aj
	goto t
aB:
	al = 2
	goto aC
u:
	cV = m.G1
	bm = 0
	if base.B2i32(cV == bm)|base.B2i32(d == bm) != 0 {
		goto aD
	}
	aq = D
aE:
	ds = m.G1
	if ds == 0 {
		J = aq
		ab = i
		ac = q
		goto b
	}
	k = aq
	goto v
aD:
	bn = 0
	cW = m.G1
	if cW == 2 {
		goto aF
	}
	an = q
	O = D
	F = v
	bo = bn
aG:
	c5 = m.G1
	if c5 == 2 {
		goto aH
	}
	bp = bn
aI:
	dc = m.G1
	if dc == 0 {
		goto aJ
	}
	ao = an
	ap = F
	P = bo
aK:
	de = m.G1
	bs = 0
	if base.B2i32(de == bs)|base.B2i32(bp == bs) != 0 {
		goto aL
	}
	bt = ap
aM:
	dh = m.G1
	if dh == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dr = m.G1
	if dr == 1 {
		e = D
		f = i
		g = q
		h = 0
		goto a
	}
	aq = bu
	goto aE
aF:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 16
	c0 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)))
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	an = c1
	O = c2
	F = c3
	bo = c4
	goto aG
aO:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = P
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	bu = 0
	goto d
aH:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bp = db
	goto aI
aJ:
	dd = m.G0
	w = dd - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = F
	bq = 1
	br = F >> (uint(bq) % 32)
	ao = (0 - F&bq) & br
	ap = br
	P = w
	goto aK
aL:
	m.StepsLeft = b - 1
	df = Fn7987(m, O, 3955, P, ao)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aO
	}
	bt = df
	goto aM
aN:
	m.G0 = P + 16
	bu = bt
	goto d
w:
	if k == 0 {
		B = k
		K = i
		L = q
		goto c
	}
	if k&3 != 0 {
		B = k
		K = i
		L = q
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if ar&2048 != 0 {
		B = k
		K = i
		L = ar
		goto c
	}
	x = base.B2i32(ar&16415 != 16389)
	goto x
y:
	bv = du
	goto z
A:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 1) != 0 {
		goto aP
	}
aQ:
	goto B
aP:
	m.StepsLeft = b - 1
	Fn7454(m, k)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dw = m.G1
	if dw == bw {
		e = k
		f = i
		g = x
		h = bw
		goto a
	}
	goto aQ
C:
	G = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if G == 0 {
		ca = G
		aW = i
		aX = x
		goto Z
	}
	dy = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dy < 0 {
		aY = G
		ae = i
		af = x
		goto af
	}
	n = G
	as = base.B2i32(i&-9 != 2)
	goto D
E:
	bx = 0
	at = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if at == 2 {
		bF = at
		l = bx
		goto K
	}
	R = at
	au = bx
	goto F
G:
	by = 0
	dB = m.G1
	if dB == 2 {
		goto aR
	}
	S = E
	aw = R
	bz = by
aS:
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	bA = by
aU:
	dQ = m.G1
	if dQ == 0 {
		goto aV
	}
	y = bz
aW:
	dS = m.G1
	bC = 0
	if base.B2i32(dS == bC)|base.B2i32(bA == bC) != 0 {
		goto aX
	}
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
e:
	d6 = m.G1
	if d6 == 1 {
		e = n
		f = R
		g = au
		h = 2
		goto a
	}
	goto H
aR:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	dH = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(av)+8))
	S = dG
	aw = dH
	bz = dI
	goto aS
a0:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = S
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = y
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto e
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bA = dP
	goto aU
aV:
	dR = m.G0
	bB = dR - 16
	m.G0 = bB
	y = bB
	goto aW
aX:
	bD = 1
	m.StepsLeft = b - 1
	Fn8119(m, y, aw, bD)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bD {
		goto a0
	}
	goto aY
aZ:
	dV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hS = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(S))) = hS
	dW = base.I32_div_s(dV, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = base.I64_extend_i32_s(dW)
	m.G0 = y + 16
	goto e
I:
	bE = au
	goto J
L:
	T = bF
	goto M
N:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 3) != 0 {
		goto a1
	}
	bG = T
a2:
	r = bG
	goto O
a1:
	m.StepsLeft = b - 1
	eb = Fn5792(m, v)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		e = n
		f = T
		g = l
		h = 3
		goto a
	}
	bG = eb
	goto a2
P:
	ee = m.G1
	if ee == 2 {
		goto a3
	}
	bH = o
	bI = o
	s = n
	ay = am
a4:
	en = m.G1
	if en == 2 {
		goto a5
	}
	bJ = o
a6:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
	W = bH
	aF = bI
	aG = s
	aH = ay
a8:
	ez = m.G1
	bO = 0
	if base.B2i32(ez == bO)|base.B2i32(bJ == bO) != 0 {
		goto a9
	}
	aP = aF
ba:
	e8 = m.G1
	if e8 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fj = m.G1
	if fj == 1 {
		e = n
		f = r
		g = l
		h = 4
		goto a
	}
	j = bW
	goto Q
a3:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(U)))
	ek = *(*int32)(unsafe.Add(a, uint32(U)+4))
	el = *(*int32)(unsafe.Add(a, uint32(U)+8))
	em = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bH = el
	bI = em
	s = ek
	ay = ej
	goto a4
bc:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aF
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 16
	bW = 0
	goto f
a5:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bJ = et
	goto a6
a7:
	ev = m.G0
	c = ev - 12352
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(s+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	ew = *(*int32)(unsafe.Add(a, uint32(ay+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ew
	H = s + 132
	ex = *(*int32)(unsafe.Add(a, _consts[32]))
	cx = *(*int64)(unsafe.Add(a, uint32(ex+192)))
	bK = s + 152
	hT = *(*int64)(unsafe.Add(a, uint32(bK)))
	if cx == hT {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(bK))) = cx
	*(*int32)(unsafe.Add(a, uint32(s+136))) = H
	az = H
be:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	bL = 4
	aA = c + bL
	*(*int32)(unsafe.Add(a, uint32(az+bL))) = aA
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	V = 0
	if r&1 == V {
		aB = V
		goto g
	}
	bM = 0
	if p < bM {
		aB = bM
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = 1
	aB = c + 8252
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aB
	if r&2 == 0 {
		aC = V
		goto h
	}
	if p < 0 {
		aC = V
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = 1
	aC = c + 4152
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aC
	aD = 0
	if r&512 == aD {
		aE = aD
		goto i
	}
	if p < 0 {
		aE = aD
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	aE = c + 52
i:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aE
	bN = c + 24
	W = c
	aF = p
	aG = bN
	aH = bN
	goto a8
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(H)))
	az = ey
	goto be
a9:
	aI = 0
	eA = m.G1
	if eA == 2 {
		goto bf
	}
	aJ = 4337
	aK = aH
	aL = 4338
	X = aG
	bP = aI
	bQ = aI
bg:
	eL = m.G1
	if eL == 2 {
		goto bh
	}
	bR = aI
bi:
	eS = m.G1
	if eS == 0 {
		goto bj
	}
	aN = bP
	aO = bQ
bk:
	eU = m.G1
	bT = 0
	if base.B2i32(eU == bT)|base.B2i32(bR == bT) != 0 {
		goto bl
	}
	bU = X
bm:
	eX = m.G1
	if eX == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e7 = m.G1
	if e7 == 1 {
		goto bc
	}
	aP = bV
	goto ba
bf:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 24
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(z)))
	eG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aJ = eF
	aK = eG
	aL = eH
	X = eI
	bP = eK
	bQ = eJ
	goto bg
bo:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aN
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 24
	bV = 0
	goto j
bh:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bR = eR
	goto bi
bj:
	eT = m.G0
	aM = eT - 16
	m.G0 = aM
	bS = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bS
	aN = bS
	aO = aM
	goto bk
bl:
	m.StepsLeft = b - 1
	eV = Fn4043(m, aN, aJ, aK, aL, X)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bo
	}
	bU = eV
	goto bm
bn:
	m.G0 = aO + 16
	bV = bU
	goto j
bb:
	if aP == -1 {
		goto bp
	}
bq:
	m.G0 = W + 12352
	bW = aP
	goto f
bp:
	e9 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	*(*int32)(unsafe.Add(a, _consts[14])) = e9
	goto bq
R:
	if j < 0 {
		ci = n
		a3 = j
		a4 = l
		goto an
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	fl = base.B2i32(bX < 0)
	if bX < 0 {
		a8 = fl
		a9 = j
		ba = l
		goto at
	}
	if j == 0 {
		goto br
	}
	bY = base.B2i32(1073741823 < uint32(j))
	if bY == 0 {
		goto bs
	}
	aQ = bY
	goto S
br:
	J = 0
	ab = j
	ac = l
	goto b
bs:
	bZ = 1
	J = j<<(uint(bZ)%32) | bZ
	ab = j
	ac = l
	goto b
T:
	aR = 0
	fn = m.G1
	if fn == 2 {
		goto bt
	}
	I = j
	b0 = aR
	b1 = aR
bu:
	fv = m.G1
	if fv == 2 {
		goto bv
	}
	b2 = aR
bw:
	fC = m.G1
	if fC == 0 {
		goto bx
	}
	Z = b0
	aa = b1
by:
	fE = m.G1
	b4 = 0
	if base.B2i32(fE == b4)|base.B2i32(b2 == b4) != 0 {
		goto bz
	}
	t = Z
bA:
	fH = m.G1
	if fH == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fS = m.G1
	if fS == 1 {
		e = aQ
		f = j
		g = l
		h = 5
		goto a
	}
	b9 = b8
	goto U
bt:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 12
	fr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(aS)))
	ft = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	I = fs
	b0 = ft
	b1 = fu
	goto bu
bC:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = I
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aa
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 12
	b8 = 0
	goto k
bv:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	b2 = fB
	goto bw
bx:
	b3 = I >> 31
	fD = *(*int32)(unsafe.Add(a, _consts[78]))
	Z = fD
	aa = b3 ^ I - b3
	goto by
bz:
	aT = 1
	m.StepsLeft = b - 1
	fF = Fn3147(m, Z, aT, aT)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == aT {
		goto bC
	}
	t = fF
	goto bA
bB:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if aU&16384 != 0 {
		goto bD
	}
	fI = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aa
	b6 = aU
	b7 = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = b7
	if I < 0 {
		goto bF
	}
bG:
	b8 = t
	goto k
bD:
	b5 = aU&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = b5
	b6 = b5
	b7 = aa
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(t))) = b6 & -8193
	goto bG
V:
	m.G0 = E + 16
	m.StepsLeft = b
	return J
W:
	m.StepsLeft = b - 1
	Fn3997(m, B)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		e = B
		f = K
		g = L
		h = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fY = *(*int32)(unsafe.Add(a, _consts[79]))
	ad = fY
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3887(m, ad, 16847544, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		e = ad
		f = aW
		g = aX
		h = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aZ = 0
	f3 = m.G1
	if f3 == 2 {
		goto bH
	}
	cc = aZ
	cd = aZ
bI:
	ga = m.G1
	if ga == 2 {
		goto bJ
	}
	ce = aZ
bK:
	gh = m.G1
	if gh == 0 {
		goto bL
	}
	a1 = cc
	a2 = cd
bM:
	gj = m.G1
	cg = 0
	if base.B2i32(gj == cg)|base.B2i32(ce == cg) != 0 {
		goto bN
	}
bO:
	gl = m.G1
	if gl == 0 {
		goto bP
	}
l:
	gw = m.G1
	if gw == 1 {
		e = aY
		f = ae
		g = af
		h = 8
		goto a
	}
	goto ah
bH:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = f9
	cd = f8
	goto bI
bQ:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = a2
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = a1
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 8
	goto l
bJ:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	ce = gg
	goto bK
bL:
	gi = m.G0
	a0 = gi - 16
	m.G0 = a0
	cf = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = cf
	a1 = cf
	a2 = a0
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn7977(m, a1)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		goto bQ
	}
	goto bO
bP:
	m.G0 = a2 + 16
	goto l
ai:
	gy = *(*int32)(unsafe.Add(a, _consts[79]))
	ag = gy
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3887(m, ag, 17960544, 0)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		e = ag
		f = ae
		g = af
		h = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gD = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = gD
	goto ap
aq:
	cj = 0
	gF = m.G1
	if gF == 2 {
		goto bR
	}
	ai = ah
	a5 = cj
bS:
	gM = m.G1
	if gM == 2 {
		goto bT
	}
	a6 = cj
bU:
	gT = m.G1
	cl = 0
	if base.B2i32(gT == cl)|base.B2i32(a6 == cl) != 0 {
		goto bV
	}
	a7 = ai
bW:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(a6 == 1) != 0 {
		goto bX
	}
bY:
	gY = m.G1
	if gY == 0 {
		goto bZ
	}
b0:
	g8 = m.G1
	if g8 == 1 {
		e = ah
		f = a3
		g = a4
		h = 10
		goto a
	}
	goto ar
bR:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 8
	gJ = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(ck)))
	gL = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	ai = gK
	a5 = gL
	goto bS
m:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = co
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cn
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = a5
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 8
	goto b0
bT:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	a6 = gS
	goto bU
bV:
	m.StepsLeft = b - 1
	gU = Fn3986(m, ai, a5)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		cn = ai
		co = 0
		goto m
	}
	a7 = gU
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn4016(m, a7)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gX = m.G1
	if gX == cm {
		cn = a7
		co = cm
		goto m
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bb = 0
	hb = m.G1
	if hb == 2 {
		goto b1
	}
	cr = bb
	cs = bb
b2:
	hi = m.G1
	if hi == 2 {
		goto b3
	}
	ct = bb
b4:
	hp = m.G1
	if hp == 0 {
		goto b5
	}
	bd = cr
	be = cs
b6:
	hr = m.G1
	cv = 0
	if base.B2i32(hr == cv)|base.B2i32(ct == cv) != 0 {
		goto b7
	}
b8:
	ht = m.G1
	if ht == 0 {
		goto b9
	}
n:
	hD = m.G1
	if hD == 1 {
		e = a8
		f = a9
		g = ba
		h = 11
		goto a
	}
	goto av
b1:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 8
	hf = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(cq)))
	hh = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	cr = hh
	cs = hg
	goto b2
ca:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = be
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bd
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 8
	goto n
b3:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	ct = ho
	goto b4
b5:
	hq = m.G0
	bc = hq - 16
	m.G0 = bc
	cu = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cu
	bd = cu
	be = bc
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn7977(m, bd)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto ca
	}
	goto b8
b9:
	m.G0 = be + 16
	goto n
aw:
	hF = *(*int32)(unsafe.Add(a, _consts[79]))
	bf = hF
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3887(m, bf, 17960544, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		e = bf
		f = a9
		g = ba
		h = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bU, bV, bW, bX, bY, f, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, c, j, ad, k, X, C, a4, a5, ae, a6 int32
	var af, a7, Y, O, P, ce, cf, cg, ch, ci, cj, ck, h, cl, cm, a8 int32
	var a9, cn, ag, ah, F, i, co, ba, bb, cp, cq, cr, at, cs, ct, cu int32
	var au, ai, av, cv, cw, bc, cx, d, cy, aw, cz, bd, be, bf, ax, ay int32
	var cA, cB, az, bg, cC, cD, bh, aj, aA, G, I, aB, cE, cF, cG, e int32
	var cH, cI, bi, bj, bk, aC, cJ, bl, J, aD, aE, cK, bm, cL, cM, cN int32
	var cO, cP, aF, cQ, cR, cS, aG, aH, aI, cT, cU, cV, cW, cX, cY, cZ int32
	var bn, c0, ak, c1, bo, c2, c3, bp, c4, c5, c6, c7, c8, c9, da, aJ int32
	var db, dc, dd, bq, de, l, df, br, aK, dg, bs, dh, di, dj, dk, dl int32
	var aL, dm, dn, do, al, aM, bt, dp, dq, dr, ds, dt, du, dv, bu, dw int32
	var dx, aN, dy, bv, bw, dz, dA, bx, dB, dC, dD, dE, dF, dG, dH, aO int32
	var dI, dJ, dK, by, dL, am, dM, bz, dN, dO, an, ao, dP, dQ, dR, K int32
	var dS, dT, dU, bA, dV, T, bB, dW, bC, dX, aP, dY, dZ, ap, L, N int32
	var d0, d1, d2, Q, d3, d4, bD, d5, d6, aQ, d7, aR, bE, aS, aT, bF int32
	var aU, bG, d8, aV, bH, aW, R, U, V, d9, ea, eb, D, ec, aX, aY int32
	var ed, aZ, bI, ee, bJ, bK, ef, eg, a0, eh, ei, Z, bL, aa, ab, ej int32
	var bM, ek, a1, el, a2, S, a3, em, en, eo, ep, eq, er, es, et, aq int32
	var eu, ev, ew, ex, ey, ez, eA, eB, bN, bO, eC, eD, bP, eE, eF, eG int32
	var eH, eI, eJ, bQ, eK, eL, eM, eN, eO, bR, eP, H, eQ, eR, eS, W int32
	var ac, eT, eU, eV, ar, as, eW, eX, eY, eZ, e0, e1, e2, e3, e4, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, e5, e6 int32
	var e7, e8, e9, fa, g, fb, fc, fd int32
	var bS, bT int64
	_ = e2
	E = 0
	bU = m.G1
	if bU == 2 {
		goto j
	}
	c = l0
	j = l1
	ad = l2
	k = l3
	X = l4
	C = l5
	a4 = E
	a5 = E
	ae = E
	a6 = E
	af = E
	a7 = E
	Y = E
	O = E
	P = E
k:
	ce = m.G1
	if ce == 2 {
		goto l
	}
	h = E
m:
	cl = m.G1
	if cl == 0 {
		goto n
	}
	ag = a4
	ah = a5
	F = a6
	i = a7
o:
	co = m.G1
	ba = 0
	if base.B2i32(co == ba)|base.B2i32(h == ba) != 0 {
		goto p
	}
q:
	cq = m.G1
	if cq == 0 {
		goto r
	}
	at = ad
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	ai = at
	av = ah
u:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	d = X
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	aj = ai
	aA = ag
	G = av
	I = ae
	aB = af
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	e = aj
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	J = aA
	aD = aB
	aE = Y
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	l = aD
E:
	df = m.G1
	if df == 0 {
		goto F
	}
	aK = aE
G:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	am = O
I:
	dM = m.G1
	if dM == 0 {
		goto J
	}
	an = aK
	ao = P
K:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	K = am
M:
	dS = m.G1
	if dS == 0 {
		goto N
	}
	ap = I
	L = an
	N = ao
O:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
	Q = ap
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	aW = j
	R = k
	U = J
	V = G
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 7) != 0 {
		goto T
	}
	D = aW
U:
	ec = m.G1
	if ec == 0 {
		goto V
	}
	Z = e
	bL = d
	aa = C
	ab = i
W:
	ej = m.G1
	if ej == 0 {
		goto X
	}
	S = Z
	a3 = bL
Y:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 8) != 0 {
		goto Z
	}
	H = a3
aa:
	eQ = m.G1
	if eQ == 0 {
		goto ab
	}
ac:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 9) != 0 {
		goto ad
	}
ae:
	W = S
	ac = H
b:
	eT = m.G1
	if eT == 0 {
		goto af
	}
	ar = c
	as = ac
ag:
	eW = m.G1
	if eW == 0 {
		goto ah
	}
ai:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 10) != 0 {
		goto aj
	}
c:
	e0 = m.G1
	if e0 == 0 {
		goto ak
	}
al:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(h == 11) != 0 {
		goto am
	}
d:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
j:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 60
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bZ
	j = cd
	ad = b0
	k = b1
	X = b2
	C = b3
	a4 = b4
	a5 = b5
	ae = b6
	a6 = b7
	af = b8
	a7 = b9
	Y = ca
	O = cc
	P = cb
	goto k
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = B
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = z
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 60
	m.StepsLeft = b
	return
l:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	h = ck
	goto m
n:
	cm = m.G0
	a8 = cm - 32
	m.G0 = a8
	a9 = j + 12
	cn = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = a9
	ah = 0
	F = a8
	i = cn
	goto o
p:
	bb = 0
	m.StepsLeft = b - 1
	Fn5449(m, c, j, ad, k, X, bb)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		n = c
		o = j
		p = ad
		q = k
		r = X
		s = C
		t = ag
		u = ah
		v = ae
		w = af
		x = i
		y = Y
		z = O
		A = P
		B = bb
		goto a
	}
	goto q
r:
	cr = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = base.B2i32(cr == 0)
	goto s
t:
	if at != 0 {
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ct&16 != 0 {
		goto ap
	}
	au = ah
aq:
	ai = au + 44
	av = au
	goto u
ap:
	cu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = cu
	goto aq
v:
	m.StepsLeft = b - 1
	cw = Fn5309(m, ai, 36)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cx = m.G1
	if cx == bc {
		n = c
		o = j
		p = ai
		q = k
		r = X
		s = C
		t = ag
		u = av
		v = ae
		w = af
		x = i
		y = Y
		z = O
		A = P
		B = bc
		goto a
	}
	d = cw
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	aw = c + 8
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	bd = cz + 68
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	bS = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bS
	ax = 16
	*(*int64)(unsafe.Add(a, uint32(d+ax))) = bS
	*(*int32)(unsafe.Add(a, uint32(d+12))) = be
	ay = d + 32
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cB = cA & 192
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(cB)
	az = 0
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cC = base.B2i32(bg&ax == az)
	if bg&ax == az {
		goto ar
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	bh = cD
as:
	aj = bh + 44
	aA = cC
	G = ay
	I = aw
	aB = bf
	goto y
ar:
	bh = az
	goto as
z:
	m.StepsLeft = b - 1
	cF = Fn5309(m, aj, 36)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = c
		o = j
		p = aj
		q = k
		r = d
		s = C
		t = aA
		u = G
		v = I
		w = aB
		x = i
		y = Y
		z = O
		A = P
		B = 2
		goto a
	}
	e = cF
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	bi = cI + 68
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk
	bT = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bT
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bj
	aC = e + 32
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bl = cJ & 192
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bl)
	J = aC
	aD = bl
	aE = bk
	goto C
D:
	bm = 0
	cL = m.G1
	if cL == 2 {
		goto at
	}
	aG = 4
	aH = bm
	aI = 16
au:
	cT = m.G1
	if cT == 2 {
		goto av
	}
	bn = bm
aw:
	c0 = m.G1
	if c0 == 0 {
		goto ax
	}
	ak = aG
ay:
	c1 = m.G1
	bo = 0
	if base.B2i32(c1 == bo)|base.B2i32(bn == bo) != 0 {
		goto az
	}
	bp = ak
aA:
	c4 = m.G1
	if c4 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	de = m.G1
	if de == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = aD
		x = i
		y = aE
		z = O
		A = P
		B = 3
		goto a
	}
	l = bq
	goto E
at:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	cR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = cQ
	aH = cR
	aI = cS
	goto au
aC:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aI
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bq = 0
	goto e
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bn = cZ
	goto aw
ax:
	ak = aG<<12 | 0 | 26
	goto ay
az:
	m.StepsLeft = b - 1
	c2 = Fn4357(m, aH, ak, aI)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aC
	}
	bp = c2
	goto aA
aB:
	bq = bp
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	br = l + 8
	*(*int32)(unsafe.Add(a, uint32(br))) = 3039
	aK = br
	goto G
H:
	bs = 0
	dh = m.G1
	if dh == 2 {
		goto aD
	}
	al = 16983932
	aM = 17
	bt = bs
aE:
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	bu = bs
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	aN = bt
aI:
	dy = m.G1
	bv = 0
	if base.B2i32(dy == bv)|base.B2i32(bu == bv) != 0 {
		goto aJ
	}
	bx = al
aK:
	dB = m.G1
	if dB == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dL = m.G1
	if dL == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = l
		x = i
		y = aK
		z = O
		A = P
		B = 4
		goto a
	}
	am = by
	goto I
aD:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aL)))
	dn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	al = dm
	aM = dn
	bt = do
	goto aE
aM:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bw
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = al
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	by = 0
	goto f
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bu = dv
	goto aG
aH:
	dx = *(*int32)(unsafe.Add(a, _consts[38]))
	aN = dx
	goto aI
aJ:
	bw = 0
	m.StepsLeft = b - 1
	dz = Fn7442(m, aN, al, aM, bw)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto aM
	}
	bx = dz
	goto aK
aL:
	by = bx
	goto f
J:
	bz = c + 4
	dN = *(*int32)(unsafe.Add(a, uint32(bz)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+32)))
	an = bz
	ao = dO
	goto K
L:
	m.StepsLeft = b - 1
	dQ = Fn7526(m, am, ao)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = I
		w = l
		x = i
		y = an
		z = am
		A = ao
		B = 5
		goto a
	}
	K = dQ
	goto M
N:
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+28)))
	bA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bA+84))))
	if dV&64 != 0 {
		aP = 2
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if T == 0 {
		goto h
	}
	if T&3 != 0 {
		goto h
	}
	if bB&31 == 5 {
		aP = T
		goto g
	}
h:
	if bB&8192 != 0 {
		goto aN
	}
	dW = *(*int32)(unsafe.Add(a, uint32(T+20)))
	bC = dW
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	aP = dX
g:
	dY = *(*int32)(unsafe.Add(a, uint32(I)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+100)))
	ap = dZ
	L = dU
	N = aP
	goto O
aN:
	bC = T + 12
	goto aO
P:
	m.StepsLeft = b - 1
	d1 = Fn5556(m, l, K, L, N, 0, c, 4, ap)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		n = c
		o = j
		p = e
		q = k
		r = d
		s = C
		t = J
		u = G
		v = ap
		w = l
		x = i
		y = L
		z = K
		A = N
		B = 6
		goto a
	}
	Q = d1
	goto Q
R:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bD = 249
	d5 = d4&bD | 2
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aQ = 4
	d7 = d6&bD | aQ
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d7)
	aR = 8
	*(*int32)(unsafe.Add(a, uint32(d+aR))) = i
	bE = i + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(d+aQ))) = aS
	*(*int32)(unsafe.Add(a, uint32(aS+aR))) = d
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	aT = j + 12
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = e
	if bF == i {
		goto aP
	}
	aU = bF
aQ:
	*(*int32)(unsafe.Add(a, uint32(e+aR))) = aU
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = e
	if C != 0 {
		goto d
	}
	bG = k + 4
	d8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(F+16))) = d8 | aV
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e | aV
	bH = d | aV
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(F))) = 3
	aW = bH
	R = bG
	U = aS
	V = aT
	goto S
aP:
	aU = d
	goto aQ
T:
	m.StepsLeft = b - 1
	ea = Fn2960(m, 5, F)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		n = c
		o = aW
		p = e
		q = R
		r = d
		s = C
		t = U
		u = V
		v = Q
		w = l
		x = i
		y = L
		z = K
		A = N
		B = 7
		goto a
	}
	D = ea
	goto U
V:
	aX = 28
	aY = d + aX
	ed = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ed + aZ
	bI = d + 32
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	bJ = ee | 8
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bJ)
	bK = e + aX
	ef = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ef + aZ
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	a0 = eg + aX
	eh = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = eh + aZ
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Z = ei & 16
	bL = a0
	aa = bJ
	ab = aY
	goto W
X:
	if Z == 0 {
		goto aR
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	el = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	if el != 2 {
		W = Z
		ac = a1
		goto b
	}
	a2 = a1
aS:
	S = a2 + 4
	a3 = a2
	goto Y
aR:
	bM = 0
	ek = *(*int32)(unsafe.Add(a, 4))
	if ek == 2 {
		a2 = bM
		goto aS
	}
	W = Z
	ac = bM
	goto b
Z:
	en = m.G1
	if en == 2 {
		goto aT
	}
	aq = 3
aU:
	eu = m.G1
	ev = m.G1
	if ev == 2 {
		goto aV
	}
	bN = 0
aW:
	if base.B2i32(eu == 0)|base.B2i32(bN == 0) != 0 {
		goto aX
	}
	bP = aq
aY:
	eE = m.G1
	if eE == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eP = m.G1
	if eP == 1 {
		n = c
		o = D
		p = S
		q = R
		r = a3
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 8
		goto a
	}
	H = bR
	goto aa
aT:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aq = et
	goto aU
a0:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bO
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bQ
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aq
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + bQ
	bR = 0
	goto i
aV:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bN = eB
	goto aW
aX:
	bO = 0
	m.StepsLeft = b - 1
	eC = Fn2958(m, bO, aq)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto a0
	}
	bP = eC
	goto aY
aZ:
	bR = bP
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	if H == 0 {
		W = S
		ac = H
		goto b
	}
	if H&3 != 0 {
		W = S
		ac = H
		goto b
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4361(m, c, H)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		n = c
		o = D
		p = S
		q = R
		r = H
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 9
		goto a
	}
	goto ae
af:
	eU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+4)))
	ar = base.B2i32(D == 0)
	as = eV
	goto ag
ah:
	if ar != 0 {
		goto c
	}
	if D&3 != 0 {
		goto c
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if eX&8 != 0 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8322(m, D)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		n = ar
		o = D
		p = W
		q = R
		r = as
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 10
		goto a
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 0
	goto al
am:
	m.StepsLeft = b - 1
	e2 = Fn2972(m, as, D)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		n = ar
		o = D
		p = W
		q = R
		r = as
		s = aa
		t = U
		u = V
		v = Q
		w = l
		x = ab
		y = L
		z = K
		A = N
		B = 11
		goto a
	}
	goto d
an:
	m.G0 = F + 32
	goto ao
}
func Fn5479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dI, dJ, dK, dL, dM, i, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, d, e, C, b8, b9, ca, ai, T, cb, G, H, dY, dZ, d0 int32
	var d1, d2, d3, d4, j, d5, cc, cd, ce, cf, A, U, I, cg, ch, d6 int32
	var N, aj, d7, bb, d8, ci, cj, ak, bc, bd, al, ck, cl, cm, d9, cn int32
	var co, be, cp, cq, cr, cs, ct, cu, bf, bg, bh, bi, bj, bk, bl, ea int32
	var am, V, W, X, f, an, Y, eb, ec, Z, ed, cv, bm, ee, ef, eg int32
	var eh, ei, ao, ej, ek, el, em, ap, O, cw, cx, en, eo, ep, eq, er int32
	var es, et, bn, eu, ev, cy, aq, ar, ew, cz, ex, ey, D, ez, cA, cB int32
	var eA, eB, cC, bo, bp, eC, eD, cD, eE, eF, eG, eH, cE, cF, cG, cH int32
	var eI, eJ, eK, eL, eM, eN, as, eO, eP, eQ, cI, eR, bq, eS, br, bs int32
	var eT, at, eU, eV, eW, eX, eY, au, eZ, e0, e1, e2, g, cJ, bt, aa int32
	var e3, e4, e5, e6, e7, e8, e9, av, fa, aw, fb, fc, cK, ax, ay, fd int32
	var cL, fe, ff, B, fg, az, fh, fi, cM, aA, aB, fj, fk, cN, fl, cO int32
	var fm, fn, cP, cQ, cR, cS, cT, fo, cU, cV, cW, cX, fp, fq, bu, fr int32
	var fs, ft, bv, bw, bx, by, bz, fu, fv, fw, fx, fy, fz, aC, fA, fB int32
	var fC, cY, cZ, fD, c0, c1, c, fE, aD, fF, c2, l, c3, c4, ab, c5 int32
	var E, n, fG, ac, aE, c6, J, aF, ad, bA, bB, c7, c8, c9, bC, bD int32
	var bE, da, db, dc, dd, de, bF, df, dg, fH, dh, di, bG, P, bH, ae int32
	var Q, dj, F, R, aG, aH, dk, dl, dm, bI, bJ, aI, dn, do, dp, dq int32
	var dr, ds, bK, dt, fI, du, dv, dw, bL, bM, bN, bO, bP, bQ, aJ, K int32
	var L, S, fJ, fK, fL, af, fM, fN, fO, ag, fP, fQ, fR, fS, aK, dx int32
	var dy, dz, aL, dA, aM, aN, aO, aP, aQ, fT, bR, fU, dB, aR, aS, fV int32
	var aT, fW, dC, fX, bS, bT, fY, fZ, ah, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, aU, f8, f9, ga, gb, gc, gd, ge, gf, dD, gg, gh, gi, gj, gk int32
	var gl, gm, dE, gn, gp, gq, gr, gs, dF, gt, dG, dH, gu, bU, aV, aW int32
	var aX, aY, aZ, a0, a1, gv, gw, a2, gx, gy, gz, bV, a3, a4, a5, a6 int32
	var a7, a8, a9, gA, gB, ba, gC, gD, gE, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, gF, gG, b7, gH, gI, gJ, o, p, q, r, s, t int32
	var u, v, w, x, y, z, gK, gL, gM, gN, gO, gP, k, gQ, gR, gS int32
	_, _ = eD, fQ
	h = 0
	dI = m.G1
	if dI == 2 {
		goto q
	}
	d = l0
	e = l1
	C = l2
	b8 = h
	b9 = h
	ca = h
	ai = h
	T = h
	cb = h
	G = h
	H = h
r:
	dY = m.G1
	if dY == 2 {
		goto s
	}
	j = h
t:
	d5 = m.G1
	if d5 == 0 {
		goto u
	}
	A = b8
	U = b9
	I = ca
	cg = h
	ch = h
v:
	d6 = m.G1
	if d6 == 0 {
		goto w
	}
	am = C
	V = A
	W = U
	X = I
	f = ai
	an = T
	Y = cb
x:
	eb = m.G1
	if eb == 0 {
		goto y
	}
	Z = am
z:
	ed = m.G1
	cv = 0
	if base.B2i32(ed == cv)|base.B2i32(j == cv) != 0 {
		goto A
	}
	bq = an
B:
	eS = m.G1
	if eS == 0 {
		c1 = Z
		c = bq
		goto C
	}
	br = Z
	bs = bq
D:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	c0 = bs
F:
	c1 = br
	c = c0
C:
	fE = m.G1
	if fE != 0 {
		goto G
	}
	aD = base.B2i32(f <= 0)
H:
	fF = m.G1
	if fF == 0 {
		goto I
	}
	c2 = G
	l = H
J:
	c3 = aD
	c4 = V
	ab = W
	c5 = X
	E = Y
	n = c2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = m.G1
	if fG == 0 {
		goto L
	}
	bQ = c3
	aJ = c4
	K = ab
	L = c5
	S = E
M:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
	af = bQ
O:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
	ag = aJ
Q:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
S:
	fS = m.G1
	if fS == 0 {
		goto T
	}
	dy = af
	dz = n
U:
	aL = dy
	dA = ag
	aM = K
	aN = L
	aO = S
	aP = dz
	aQ = l
V:
	fT = m.G1
	if fT == 0 {
		goto W
	}
	aR = d
	aS = dA
X:
	fV = m.G1
	if fV == 0 {
		goto Y
	}
	aT = aR
Z:
	fW = m.G1
	if fW == 0 {
		goto aa
	}
	bT = aT
ab:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
ad:
	ah = bT
b:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(j == 6) != 0 {
		goto ae
	}
	dG = ah
af:
	dH = dG
ag:
	gu = m.G1
	if gu == 0 {
		goto ah
	}
	bU = dH
	aV = aL
	aW = aS
	aX = aM
	aY = aN
	aZ = aO
	a0 = aP
	a1 = aQ
d:
	gv = m.G1
	if gv == 0 {
		goto ai
	}
	a2 = bU
aj:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
al:
	gz = m.G1
	if gz == 0 {
		goto am
	}
	bV = a2
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
e:
	gA = m.G1
	if gA == 0 {
		goto an
	}
	ba = bV
ao:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(j == 8) != 0 {
		goto ap
	}
aq:
	gE = m.G1
	if gE == 0 {
		goto ar
	}
	bW = ba
	bX = e
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = f
	b3 = c
	b4 = a7
	b5 = a8
	b6 = a9
f:
	gF = m.G1
	if gF == 0 {
		goto as
	}
	b7 = bW
at:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(j == 9) != 0 {
		goto au
	}
av:
	gJ = m.G1
	if gJ == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 44
	dM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dN
	e = dX
	C = dO
	b8 = dP
	b9 = dQ
	ca = dR
	ai = dS
	T = dT
	cb = dU
	G = dV
	H = dW
	goto r
a:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = z
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = y
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 44
	m.StepsLeft = b
	return 0
s:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	j = d4
	goto t
u:
	cc = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = cd + C
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	A = cf
	U = cf & 1
	I = cc
	cg = cd
	ch = ce
	goto v
w:
	if U == 0 {
		goto ax
	}
	bb = C + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(d8) < uint32(bb) {
		bW = d
		bX = e
		bY = C
		bZ = A
		b0 = U
		b1 = I
		b2 = ai
		b3 = T
		b4 = bb
		b5 = G
		b6 = H
		goto f
	}
	bg = A
	bh = U
	bi = I
	bj = int32(uint32(A) >> 1)
	bk = T
	bl = bb
g:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = base.B2i32(ea&64 == 0)
	V = bg
	W = bh
	X = bi
	f = bj
	an = bk
	Y = bl
	goto x
ay:
	ci = N - 1
	cj = 3
	ak = ci & cj
	bc = base.B2i32(uint32(cj) <= uint32(N-2))
	if bc == 0 {
		goto az
	}
	bd = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = bd + 4
	if ci&-4 != al {
		bd = al
		goto aA
	}
	ck = *(*int32)(unsafe.Add(a, uint32(al+ch-3)))
	cl = 16711935
	cm = base.I32_rotr(ck&cl, int32(8)) | base.I32_rotr(ck, int32(24))&cl
	d9 = base.B2i32(ak == 0)
	if ak == 0 {
		bg = al
		bh = d9
		bi = ak
		bj = cm
		bk = bc
		bl = aj
		goto g
	}
	cn = cm
	co = bd + 5
aB:
	be = cg + (co + C)
	cp = ak
	cq = cn
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cs = cr | cq<<8
	ct = 1
	cu = be + ct
	bf = cp - ct
	if bf != 0 {
		be = cu
		cp = bf
		cq = cs
		goto aC
	}
	bg = cu
	bh = cr
	bi = bf
	bj = cs
	bk = bc
	bl = aj
	goto g
ax:
	if A != 0 {
		goto aD
	}
	N = 9
aE:
	aj = N + C
	d7 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(aj) <= uint32(d7) {
		goto ay
	}
	bW = d
	bX = e
	bY = C
	bZ = A
	b0 = N
	b1 = I
	b2 = ai
	b3 = T
	b4 = aj
	b5 = G
	b6 = H
	goto f
aD:
	N = base.I32_ctz(A) + 1
	goto aE
az:
	cn = int32(uint32(A) >> (uint(N) % 32))
	co = 1
	goto aB
y:
	if am != 0 {
		br = am
		bs = an
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = ec
	goto z
A:
	bm = 0
	ee = m.G1
	if ee == 2 {
		goto aF
	}
	ap = Z
	O = f
	cw = bm
	cx = bm
aG:
	en = m.G1
	if en == 2 {
		goto aH
	}
	bn = bm
aI:
	eu = m.G1
	if eu == 0 {
		goto aJ
	}
	aq = cw
	ar = cx
aK:
	ew = m.G1
	cz = 0
	if base.B2i32(ew == cz)|base.B2i32(bn == cz) != 0 {
		goto aL
	}
	D = ap
aM:
	ez = m.G1
	if ez == 0 {
		goto aN
	}
	cB = aq
aO:
	eA = m.G1
	if eA == 0 {
		goto aP
	}
	bo = cB
	bp = ar
aQ:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(bn == 1) != 0 {
		goto aR
	}
aS:
	eF = m.G1
	if eF == 0 {
		goto aT
	}
h:
	eH = m.G1
	if eH == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eR = m.G1
	if eR == 1 {
		o = d
		p = e
		q = Z
		r = V
		s = W
		t = X
		u = f
		v = an
		w = Y
		x = G
		y = H
		z = 0
		goto a
	}
	bq = cI
	goto B
aF:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ao)))
	ek = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	el = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = ej
	O = em
	cw = ek
	cx = el
	goto aG
j:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cH
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cE
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cG
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	cI = 0
	goto i
aH:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bn = et
	goto aI
aJ:
	ev = base.B2i32(uint32(O) < 5)
	if uint32(O) < 5 {
		goto aV
	}
	cy = 40
aW:
	aq = cy
	ar = ev
	goto aK
aV:
	cy = O<<3 + 20
	goto aW
aL:
	m.StepsLeft = b - 1
	ex = Fn4357(m, ap, 8, aq)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		cE = ap
		cF = aq
		cG = ar
		cH = 0
		goto j
	}
	D = ex
	goto aM
aN:
	cA = D + 12
	*(*int64)(unsafe.Add(a, uint32(cA))) = 2
	cB = cA
	goto aO
aP:
	if ar != 0 {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	if eB&16777216 != 0 {
		goto aX
	}
	cC = 17959920
aY:
	bo = cC
	bp = D + 16
	goto aQ
aX:
	cC = 17959808
	goto aY
aR:
	m.StepsLeft = b - 1
	eD = Fn7340(m, bp, bo, O)
	a = m.M
	b = m.StepsLeft
	cD = 1
	eE = m.G1
	if eE == cD {
		cE = D
		cF = bo
		cG = bp
		cH = cD
		goto j
	}
	goto aS
aT:
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = eG | 32768
	goto h
aU:
	cI = D
	goto i
E:
	at = 0
	eU = m.G1
	if eU == 2 {
		goto aZ
	}
	g = f
	cJ = at
	bt = at
	aa = at
a0:
	e3 = m.G1
	if e3 == 2 {
		goto a1
	}
	av = at
a2:
	fa = m.G1
	if fa != 0 {
		goto a3
	}
	aw = base.B2i32(g < 0)
a4:
	fb = m.G1
	if fb == 0 {
		goto a5
	}
	ax = aw
	ay = bt
a6:
	fd = m.G1
	cL = 0
	if base.B2i32(fd == cL)|base.B2i32(av == cL) != 0 {
		goto a7
	}
	B = ax
a8:
	fg = m.G1
	if fg == 0 {
		goto a9
	}
	az = ay
ba:
	fh = m.G1
	if fh == 0 {
		goto bb
	}
	aA = az
	aB = aa
bc:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(av == 1) != 0 {
		goto bd
	}
	cO = g
be:
	fm = m.G1
	if fm == 0 {
		goto bf
	}
	cQ = cO
bg:
	cR = cQ
	cS = aA
	cT = aB
bh:
	fo = m.G1
	if fo == 0 {
		goto bi
	}
	cU = cR
	cV = B
	cW = cS
	cX = cT
bj:
	fp = m.G1
	if fp == 0 {
		goto bk
	}
	bu = cU
bl:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(av == 2) != 0 {
		goto bm
	}
bn:
	ft = m.G1
	if ft == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cZ = 1
	fD = m.G1
	if fD == cZ {
		o = d
		p = e
		q = br
		r = V
		s = W
		t = X
		u = f
		v = bs
		w = Y
		x = G
		y = H
		z = cZ
		goto a
	}
	c0 = cY
	goto F
aZ:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(au)))
	e0 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g = eZ
	cJ = e2
	bt = e0
	aa = e1
	goto a0
c:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bz
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = by
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	cY = 0
	goto k
a1:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	av = e9
	goto a2
a3:
	aw = cJ
	goto a4
a5:
	if aw != 0 {
		cU = g
		cV = aw
		cW = bt
		cX = aa
		goto bj
	}
	fc = *(*int32)(unsafe.Add(a, _consts[80]))
	if 4 < uint32(g) {
		goto l
	}
	if uint32(g) <= 2 {
		goto l
	}
	cK = g<<3 + 20
bp:
	ax = fc
	ay = cK
	goto a6
l:
	cK = 40
	goto bp
a7:
	m.StepsLeft = b - 1
	fe = Fn4357(m, ax, 8, ay)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bv = g
		bw = ax
		bx = ay
		by = aa
		bz = 0
		goto c
	}
	B = fe
	goto a8
a9:
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 2
	az = base.B2i32(uint32(g) < 5)
	goto ba
bb:
	if az != 0 {
		cR = g
		cS = az
		cT = aa
		goto bh
	}
	fi = *(*int32)(unsafe.Add(a, uint32(B)))
	if fi&16777216 != 0 {
		goto bq
	}
	cM = 17959920
br:
	aA = B + 16
	aB = cM
	goto bc
bq:
	cM = 17959808
	goto br
bd:
	m.StepsLeft = b - 1
	fk = Fn7340(m, aA, aB, g)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fl = m.G1
	if fl == cN {
		bv = g
		bw = B
		bx = aA
		by = aB
		bz = cN
		goto c
	}
	cO = fk
	goto be
bf:
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = fn | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	cQ = cP
	goto bg
bi:
	cY = B
	goto k
bk:
	fq = *(*int32)(unsafe.Add(a, _consts[29]))
	bu = fq
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn3887(m, bu, 16963210, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		bv = bu
		bw = cV
		bx = cW
		by = cX
		bz = 2
		goto c
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aD = c1
	goto H
I:
	if aD != 0 {
		aL = aD
		dA = V
		aM = W
		aN = X
		aO = Y
		aP = G
		aQ = H
		goto V
	}
	c2 = 0
	l = d - -64
	goto J
L:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	c6 = aE + E
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if J&1 == 0 {
		goto bs
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	c7 = E + 1
	if uint32(bB) < uint32(c7) {
		bV = d
		a3 = bB
		a4 = J
		a5 = ab
		a6 = ac
		a7 = E
		a8 = n
		a9 = l
		goto e
	}
	P = bB
	bH = ab
	ae = int32(uint32(J) >> 1)
	Q = c7
m:
	dj = Q + aE
	F = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if F&1 == 0 {
		goto bt
	}
	aH = Q + 1
	dk = base.B2i32(uint32(P) < uint32(aH))
	if uint32(P) < uint32(aH) {
		bU = d
		aV = dk
		aW = F
		aX = bH
		aY = ae
		aZ = aH
		a0 = n
		a1 = l
		goto d
	}
	bM = dk
	bN = F
	bO = int32(uint32(F) >> 1)
	bP = aH
n:
	bQ = bM
	aJ = bN
	K = bO
	L = ae
	S = bP
	goto M
bu:
	c8 = ad - 1
	c9 = 3
	bC = c8 & c9
	if uint32(ad-2) < uint32(c9) {
		goto bv
	}
	bD = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bD + 4
	if c8&-4 != bE {
		bD = bE
		goto bw
	}
	da = *(*int32)(unsafe.Add(a, uint32(bE+c6-3)))
	db = 16711935
	dc = base.I32_rotr(da&db, int32(8)) | base.I32_rotr(da, int32(24))&db
	if bC == 0 {
		P = aF
		bH = bC
		ae = dc
		Q = bA
		goto m
	}
	dd = dc
	de = bD + 5
bx:
	bF = aE + (de + E)
	df = bC
	dg = dd
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	dh = fH | dg<<8
	di = 1
	bG = df - di
	if bG != 0 {
		bF = bF + di
		df = bG
		dg = dh
		goto by
	}
	P = aF
	bH = bG
	ae = dh
	Q = bA
	goto m
bs:
	aF = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if J != 0 {
		goto bz
	}
	ad = 9
bA:
	bA = E + ad
	if uint32(bA) <= uint32(aF) {
		goto bu
	}
	bV = d
	a3 = aF
	a4 = J
	a5 = ab
	a6 = ac
	a7 = E
	a8 = n
	a9 = l
	goto e
bz:
	ad = base.I32_ctz(J) + 1
	goto bA
bv:
	dd = int32(uint32(J) >> (uint(ad) % 32))
	de = 1
	goto bx
bB:
	dl = R - 1
	dm = 3
	bI = dl & dm
	if uint32(R-2) < uint32(dm) {
		goto bC
	}
	bJ = 0
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = bJ + 4
	if dl&-4 != aI {
		bJ = aI
		goto bD
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI+dj-3)))
	do = 16711935
	dp = base.I32_rotr(dn&do, int32(8)) | base.I32_rotr(dn, int32(24))&do
	if bI == 0 {
		bM = bI
		bN = aI
		bO = dp
		bP = aG
		goto n
	}
	dq = dp
	dr = bJ + 5
bE:
	ds = bI
	bK = aE + (dr + Q)
	dt = dq
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	du = fI | dt<<8
	dv = 1
	dw = bK + dv
	bL = ds - dv
	if bL != 0 {
		ds = bL
		bK = dw
		dt = du
		goto bF
	}
	bM = bL
	bN = dw
	bO = du
	bP = aG
	goto n
bt:
	if F != 0 {
		goto bG
	}
	R = 9
bH:
	aG = Q + R
	if uint32(aG) <= uint32(P) {
		goto bB
	}
	bU = d
	aV = P
	aW = F
	aX = R
	aY = ae
	aZ = aG
	a0 = n
	a1 = l
	goto d
bG:
	R = base.I32_ctz(F) + 1
	goto bH
bC:
	dq = int32(uint32(F) >> (uint(R) % 32))
	dr = 1
	goto bE
N:
	m.StepsLeft = b - 1
	fK = Fn5326(m, d, L)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		o = d
		p = e
		q = bQ
		r = aJ
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 2
		goto a
	}
	af = fK
	goto O
P:
	m.StepsLeft = b - 1
	fN = Fn5326(m, d, K)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		o = d
		p = e
		q = af
		r = aJ
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 3
		goto a
	}
	ag = fN
	goto Q
R:
	m.StepsLeft = b - 1
	fQ = Fn4667(m, c, af, ag)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		o = d
		p = e
		q = af
		r = ag
		s = K
		t = L
		u = f
		v = c
		w = S
		x = n
		y = l
		z = 4
		goto a
	}
	goto S
T:
	aK = n + 1
	dx = base.B2i32(aK != f)
	if aK != f {
		c3 = dx
		c4 = ag
		ab = K
		c5 = L
		E = S
		n = aK
		goto K
	}
	dy = dx
	dz = aK
	goto U
W:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if bR < 0 {
		goto bI
	}
	dB = bR
bJ:
	aR = base.B2i32(dB&64 == 0)
	aS = bR
	goto X
bI:
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
o:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dB = fU
	goto bJ
Y:
	if aR != 0 {
		dH = aR
		goto ag
	}
	aT = base.B2i32(c == 0)
	goto Z
aa:
	if aT != 0 {
		ah = aT
		goto b
	}
	dC = c & 3
	if dC != 0 {
		ah = dC
		goto b
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bS = fX & 8
	if bS != 0 {
		ah = bS
		goto b
	}
	bT = bS
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn8322(m, c)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		o = bT
		p = e
		q = aL
		r = aS
		s = aM
		t = aN
		u = f
		v = c
		w = aO
		x = aP
		y = aQ
		z = 5
		goto a
	}
	goto ad
ae:
	f1 = m.G1
	if f1 == 2 {
		goto bK
	}
	aU = c
bL:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto bM
	}
	dD = 0
bN:
	if base.B2i32(f8 == 0)|base.B2i32(dD == 0) != 0 {
		goto bO
	}
bP:
	gh = m.G1
	if gh == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gt = m.G1
	if gt == 1 {
		o = ah
		p = e
		q = aL
		r = aS
		s = aM
		t = aN
		u = f
		v = c
		w = aO
		x = aP
		y = aQ
		z = 6
		goto a
	}
	dG = dF
	goto af
bK:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aU = f7
	goto bL
bR:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + dE
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = aU
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + dE
	dF = 0
	goto p
bM:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	dD = gf
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn6521(m, aU)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bR
	}
	goto bP
bQ:
	dF = aU
	goto p
ah:
	m.StepsLeft = b
	return c
ai:
	gw = *(*int32)(unsafe.Add(a, _consts[30]))
	a2 = gw
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3887(m, a2, 16887619, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		o = a2
		p = e
		q = aV
		r = aW
		s = aX
		t = aY
		u = f
		v = c
		w = aZ
		x = a0
		y = a1
		z = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	gB = *(*int32)(unsafe.Add(a, _consts[30]))
	ba = gB
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3887(m, ba, 16887619, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		o = ba
		p = e
		q = a3
		r = a4
		s = a5
		t = a6
		u = f
		v = c
		w = a7
		x = a8
		y = a9
		z = 8
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gG = *(*int32)(unsafe.Add(a, _consts[30]))
	b7 = gG
	goto at
au:
	m.StepsLeft = b - 1
	Fn3887(m, b7, 16887619, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		o = b7
		p = bX
		q = bY
		r = bZ
		s = b0
		t = b1
		u = b2
		v = b3
		w = b4
		x = b5
		y = b6
		z = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, gN, gO, gP, gQ, gR, E, gS, gT, gU, gV, gW, gX, gY, gZ, ak int32
	var x, dO, dP, al, am, an, p, g0, g1, g2, g3, g4, g5, g6, d, g7 int32
	var g8, dQ, g9, ao, c, ha, dR, hb, dS, hc, hd, b2, he, A, hf, aP int32
	var hg, b3, dT, hh, dU, b4, dV, hi, dW, dX, aQ, b5, aR, ap, hj, b6 int32
	var hk, hl, hm, hn, ho, dY, hp, hq, T, dZ, hr, hs, ht, hu, hv, hw int32
	var hx, b7, hy, d0, aS, d1, hz, aT, hA, d2, hB, hC, b8, hD, aq, d3 int32
	var hE, hF, b9, hG, hH, d4, hI, d5, hJ, d6, d7, d8, hK, hL, hM, hN int32
	var hO, hP, d9, hQ, hR, hS, ca, ea, hT, cb, hU, cc, eb, ec, aU, cd int32
	var ce, cf, cg, hV, ed, hW, hX, ar, o, K, ch, ci, hY, cj, hZ, ee int32
	var ck, cl, h0, ef, h1, cm, cn, co, cp, s, B, L, h2, cq, h3, h4 int32
	var h5, h6, h7, cr, h8, h9, ia, C, eg, eh, ib, ic, id, ie, ig, ih int32
	var ii, as, ij, ik, ei, aV, U, il, im, in, at, io, ej, ip, ek, iq int32
	var ir, cs, is, au, it, el, iu, em, iv, ct, iw, aW, ix, iy, iz, en int32
	var iA, iB, eo, aX, ep, iC, iD, iE, eq, iF, aY, aZ, a0, iG, iH, iI int32
	var iJ, iK, iL, cu, iM, iN, iO, er, iP, cv, iQ, cw, iR, a1, av, iS int32
	var iT, iU, cx, iV, a2, iW, iX, iY, iZ, a3, i0, i1, i2, y, i3, es int32
	var i4, a4, n, i5, aw, i6, i7, i8, i9, ja, V, jb, jc, jd, je, jf int32
	var jg, a5, a6, cy, cz, cA, cB, jh, ji, jj, jk, jl, jm, jn, cC, jo int32
	var et, jp, jq, a7, jr, js, eu, cD, ev, ew, ex, F, ax, a8, cE, ey int32
	var ez, jt, eA, ju, jv, jw, eB, cF, jx, eC, eD, eE, eF, eG, eH, eI int32
	var jy, jz, jA, jB, jC, jD, W, jE, jF, jG, eJ, jH, a9, jI, jJ, jK int32
	var jL, X, jM, Y, jN, jO, jP, jQ, jR, ay, jS, jT, jU, jV, jW, D int32
	var cG, cH, az, eK, jX, jY, jZ, j0, j1, j2, j3, cI, j4, Z, j5, j6 int32
	var eL, eM, eN, ba, bb, j7, cJ, eO, j8, eP, j9, ka, kb, eQ, kc, eR int32
	var eS, eT, bc, bd, kd, eU, ke, kf, eV, eW, eX, kg, kh, ki, kj, kk int32
	var kl, aA, km, kn, ko, eY, kp, eZ, kq, kr, be, ks, cK, kt, ku, kv int32
	var kw, kx, bf, ky, kz, kA, kB, bg, aB, e0, cL, kC, kD, kE, kF, kG int32
	var kH, kI, cM, kJ, kK, e1, q, kL, e2, kM, kN, cN, kO, e3, cO, e4 int32
	var kP, kQ, e5, cP, bh, kR, kS, e6, kT, e7, kU, e8, e9, fa, fb, kV int32
	var kW, kX, kY, kZ, k0, bi, k1, k2, k3, fc, k4, r, k5, fd, k6, aC int32
	var N, k7, k8, G, k9, bj, la, lb, lc, ld, le, bk, lf, lg, lh, li int32
	var t, fe, aa, ff, lj, lk, ll, lm, ln, lo, lp, cQ, lq, ab, O, lr int32
	var ls, fg, fh, cR, aD, aE, lt, bl, cS, cT, lu, fi, lv, lw, fj, lx int32
	var fk, cU, ly, fl, fm, cV, bm, cW, cX, lz, aF, bn, bo, bp, lA, fn int32
	var lB, lC, fo, fp, fq, fr, fs, lD, lE, lF, lG, lH, lI, bq, lJ, lK int32
	var lL, ft, lM, cY, lN, br, lO, bs, lP, lQ, fu, bt, aG, lR, lS, lT int32
	var bu, lU, lV, lW, fv, aH, aI, aJ, lX, bv, lY, lZ, l3, l4, l5, bw int32
	var l6, l7, l8, l9, u, fw, ac, fx, ma, mb, mc, md, me, mf, mg, cZ int32
	var mh, ad, P, mi, mj, fy, fz, c0, aK, aL, mk, bx, c1, c2, ml, fA int32
	var mm, mn, fB, mo, fC, c3, mp, fD, fE, c4, by, c5, c6, mq, aM, bz int32
	var bA, bB, mr, fF, ms, mt, fG, fH, fI, fJ, fK, mu, mv, mw, mx, my int32
	var mz, bC, mA, mB, mC, fL, mD, z, mE, fM, fN, fO, mF, fP, ae, af int32
	var ag, mG, bD, mH, mI, mJ, mK, mL, bE, mM, mN, mO, mP, bF, c7, fQ int32
	var c8, mQ, mR, mS, mT, mU, mV, mW, c9, mX, mY, fR, bG, mZ, fS, m0 int32
	var m1, bH, m2, da, m3, db, m4, m5, dc, dd, de, m6, m7, fT, m8, m9 int32
	var na, fU, fV, fW, fX, nb, nc, nd, ne, nf, ng, bI, nh, ni, nj, fY int32
	var nk, fZ, nl, f0, f1, df, nm, f2, nn, no, np, nq, nr, dg, ns, nt int32
	var nu, bJ, Q, f3, nv, nw, nx, ny, nz, nA, nB, bK, nC, nD, dh, v int32
	var nE, f4, di, nF, f5, nG, nH, bL, nI, nJ, nK, bM, nL, nM, f6, nN int32
	var dj, nO, bN, dk, nP, nQ, nR, f7, nS, dl, dm, dn, nT, nU, nV, nW int32
	var nX, nY, do, nZ, n0, n1, f8, n2, R, n3, n4, H, n5, f9, ga, n6 int32
	var n7, n8, n9, oa, bO, ob, oc, od, oe, bP, bQ, bR, dp, of, og, oh int32
	var oi, oj, ok, ol, dq, om, gb, on, oo, dr, gc, op, ds, oq, or, gd int32
	var os, ge, ot, gf, gg, gh, ou, ov, ow, ox, oy, oz, bS, oA, oB, oC int32
	var gi, oD, ah, oE, ai, oF, gj, dt, oG, oH, bT, oI, du, oJ, oK, oL int32
	var oM, oN, dv, oO, oP, oQ, I, gk, dw, oR, oS, oT, oU, oV, oW, oX int32
	var aN, oY, oZ, bU, o0, gl, o1, o2, w, o3, gm, o4, o5, gn, aO, o6 int32
	var o7, gp, o8, o9, bV, pa, pb, pc, pd, pe, pf, pg, ph, bW, bX, bY int32
	var bZ, pi, pj, pk, pl, pm, pn, dx, po, pp, pq, gq, pr, dy, ps, pt int32
	var b0, pu, pv, pw, px, py, dz, pz, pA, pB, aj, gr, gs, pC, pD, pE int32
	var pF, pG, pH, pI, gt, pJ, pK, pL, gu, pM, dA, dB, gv, pN, pO, dC int32
	var pP, gw, gx, pQ, pR, pS, pT, pU, pV, pW, pX, pY, dD, pZ, p0, p1 int32
	var p2, p3, dE, gy, gz, gA, gB, gC, gD, p4, b1, dF, dG, dH, dI, dJ int32
	var dK, p5, gE, p6, p7, gF, gG, dL, gH, dM, gI, gJ, p8, p9, qa, qb int32
	var qc, qd, qe, qf, qg, dN, qh, qi, qj, qk, ql, qm, qn, qo, gK, qp int32
	var qq, qr, qs, qt, qu, qv, gL, qw, qx, qy, qz, qA, qB, qC, e, f int32
	var g, h, i, j, k, l, qD, qE, qF, qG, qH, qI, J, qJ, qK, qL int32
	var gM int64
	_, _, _ = m7, pf, pQ
	S = 0
	gN = m.G1
	if gN == 2 {
		goto M
	}
	ak = l0
	x = l1
	dO = l2
	dP = S
	al = S
	am = S
	an = S
	p = S
N:
	g0 = m.G1
	if g0 == 2 {
		goto O
	}
	d = S
P:
	g7 = m.G1
	if g7 == 0 {
		goto Q
	}
	ao = dO
	c = dP
R:
	ha = m.G1
	if ao != 0 {
		goto S
	}
	dR = 1
T:
	if dR != 0 {
		goto U
	}
	A = ak
V:
	hf = m.G1
	if hf != 0 {
		goto W
	}
	aP = base.B2i32(A <= 0)
X:
	hg = m.G1
	if hg == 0 {
		goto Y
	}
	aQ = aP
	b5 = al
	aR = am
	ap = an
Z:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
	cb = b5
ab:
	hU = m.G1
	if hU == 0 {
		goto ac
	}
	eb = A
	ec = aQ
ad:
	aU = eb
	cd = ec
	ce = cb
	cf = aR
	cg = ap
ae:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 2) != 0 {
		goto af
	}
ag:
	hX = m.G1
	if hX == 0 {
		goto ah
	}
	ar = aU
	o = cd
	K = ce
	ch = cf
	ci = cg
m:
	hY = m.G1
	if hY == 0 {
		goto ai
	}
	cp = ar
	s = K
	B = ch
	L = ci
aj:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
	cv = cp
al:
	iQ = m.G1
	if iQ == 0 {
		goto am
	}
	a1 = cv
	av = x
an:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(d == 4) != 0 {
		goto ao
	}
	cx = a1
ap:
	iV = m.G1
	if iV == 0 {
		goto aq
	}
	a2 = cx
ar:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 5) != 0 {
		goto as
	}
at:
	iY = m.G1
	if iY == 0 {
		goto au
	}
	a3 = a2
av:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
	y = av
ax:
	i3 = m.G1
	if i3 == 0 {
		goto ay
	}
	a4 = a3
	n = L
az:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
	a9 = a4
aB:
	jI = m.G1
	if jI == 0 {
		goto aC
	}
aD:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 8) != 0 {
		goto aE
	}
	X = a9
aF:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
	eZ = o
aH:
	kq = m.G1
	if kq == 0 {
		goto aI
	}
	be = eZ
aJ:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
	r = X
aL:
	k5 = m.G1
	if k5 == 0 {
		goto aM
	}
	aC = be
	N = B
aN:
	k7 = m.G1
	if k7 == 0 {
		goto aO
	}
	G = p
aP:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(d == 11) != 0 {
		goto aQ
	}
	cY = aC
aR:
	lN = m.G1
	if lN == 0 {
		goto aS
	}
	bt = cY
	aG = s
aT:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(d == 12) != 0 {
		goto aU
	}
	bu = bt
aV:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(d == 13) != 0 {
		goto aW
	}
	fv = bu
aX:
	aH = fv
	aI = aG
	aJ = G
e:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	z = aH
aZ:
	mE = m.G1
	if mE == 0 {
		goto a0
	}
	ae = aI
	af = N
	ag = aJ
a1:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	fZ = y
a3:
	nl = m.G1
	if nl == 0 {
		goto a4
	}
	df = fZ
a5:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(d == 16) != 0 {
		goto a6
	}
	R = ae
a7:
	n3 = m.G1
	if n3 == 0 {
		goto a8
	}
	H = df
a9:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(d == 17) != 0 {
		goto ba
	}
	ah = af
bb:
	oE = m.G1
	if oE != 0 {
		goto bc
	}
	ai = c + 12
bd:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(d == 18) != 0 {
		goto be
	}
	bT = r
bf:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(d == 19) != 0 {
		goto bg
	}
	dy = bT
bh:
	ps = m.G1
	if ps == 0 {
		goto bi
	}
bj:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(d == 20) != 0 {
		goto bk
	}
bl:
	p3 = m.G1
	if p3 == 0 {
		goto bm
	}
bn:
	dE = dy
	gy = H
	gz = z
	gA = R
	gB = ah
	gC = n
	gD = ai
bo:
	p4 = m.G1
	if p4 == 0 {
		goto bp
	}
	b1 = dE
	dF = gy
	dG = gz
	dH = gA
	dI = gB
	dJ = gC
	dK = gD
bq:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(d == 21) != 0 {
		goto br
	}
bs:
	p7 = m.G1
	if p7 == 0 {
		goto bt
	}
	gF = b1
	gG = dF
	dL = dG
	gH = dH
	dM = dI
	gI = dJ
	gJ = dK
bu:
	p8 = m.G1
	if p8 == 0 {
		goto bv
	}
bw:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(d == 22) != 0 {
		goto bx
	}
by:
	qC = m.G1
	if qC == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 32
	gR = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(E)))
	gT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(E)+24))
	gY = *(*int32)(unsafe.Add(a, uint32(E)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ak = gS
	x = gZ
	dO = gT
	dP = gU
	al = gV
	am = gW
	an = gX
	p = gY
	goto N
a:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = l
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = k
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 32
	m.StepsLeft = b
	return 0
O:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	d = g6
	goto P
Q:
	g8 = m.G0
	dQ = g8 - 32
	m.G0 = dQ
	g9 = *(*int32)(unsafe.Add(a, _consts[81]))
	ao = base.B2i32(g9 != 1)
	c = dQ
	goto R
S:
	dR = ha
	goto T
U:
	hb = m.G1
	dS = 0
	if base.B2i32(hb == dS)|base.B2i32(d == dS) != 0 {
		goto bA
	}
	b2 = ak
bB:
	he = m.G1
	if he == 0 {
		dE = b2
		gy = x
		gz = ao
		gA = al
		gB = am
		gC = an
		gD = p
		goto bo
	}
	A = b2
	goto V
bA:
	m.StepsLeft = b - 1
	hc = Fn5598(m, ak, x, c)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		e = ak
		f = x
		g = ao
		h = al
		i = am
		j = an
		k = p
		l = 0
		goto a
	}
	b2 = hc
	goto bB
W:
	aP = ao
	goto X
Y:
	if aP != 0 {
		aU = A
		cd = aP
		ce = al
		cf = am
		cg = an
		goto ae
	}
	b3 = 2
	dT = *(*int32)(unsafe.Add(a, uint32(A<<(uint(b3)%32)+x-4)))
	hh = m.G0
	dU = 16
	b4 = hh - dU
	m.G0 = b4
	dV = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = dV
	hi = *(*int32)(unsafe.Add(a, uint32(dV+8)))
	m.StepsLeft = b - 1
	dW = Fn8478(m, hi)
	a = m.M
	b = m.StepsLeft
	m.G0 = b4 + dU
	dX = base.B2i32(dW == 0)
	if dW == 0 {
		ar = A
		o = A
		K = b3
		ch = dX
		ci = dT
		goto m
	}
	aQ = A
	b5 = b3
	aR = dX
	ap = dT
	goto Z
aa:
	b6 = 0
	hk = m.G1
	if hk == 2 {
		goto bC
	}
	T = ap
	dZ = b6
bD:
	hr = m.G1
	if hr == 2 {
		goto bE
	}
	b7 = b6
bF:
	hy = m.G1
	if hy == 0 {
		goto bG
	}
	aS = dZ
	d1 = b6
bH:
	hz = m.G1
	if hz == 0 {
		goto bI
	}
	aT = aS
bJ:
	hA = m.G1
	d2 = 0
	if base.B2i32(hA == d2)|base.B2i32(b7 == d2) != 0 {
		goto bK
	}
	b8 = T
bL:
	hD = m.G1
	if hD == 0 {
		goto bM
	}
	aq = b8
	d3 = aT
bN:
	hE = m.G1
	if hE == 0 {
		goto bO
	}
	b9 = d3
bP:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(b7 == 1) != 0 {
		goto bQ
	}
	d5 = aq
bR:
	hJ = m.G1
	if hJ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ea = 1
	hT = m.G1
	if hT == ea {
		e = A
		f = x
		g = aQ
		h = b5
		i = aR
		j = ap
		k = p
		l = ea
		goto a
	}
	cb = ca
	goto ab
bC:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(dY)))
	hq = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	T = hp
	dZ = hq
	goto bD
n:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = d8
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = d6
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = d7
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 8
	ca = 0
	goto f
bE:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	b7 = hx
	goto bF
bG:
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = d0
	d1 = d0 & 32768
	goto bH
bI:
	if d1 != 0 {
		aq = T
		d3 = aS
		goto bN
	}
	aT = int32(uint32(aS)>>16) & 15
	goto bJ
bK:
	m.StepsLeft = b - 1
	hB = Fn4637(m, T, aT)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		d6 = T
		d7 = aT
		d8 = 0
		goto n
	}
	b8 = hB
	goto bL
bM:
	ca = b8
	goto f
bO:
	hF = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	b9 = hF
	goto bP
bQ:
	m.StepsLeft = b - 1
	hH = Fn4637(m, aq, b9)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	hI = m.G1
	if hI == d4 {
		d6 = aq
		d7 = b9
		d8 = d4
		goto n
	}
	d5 = hH
	goto bR
bS:
	ca = d5
	goto f
ac:
	cc = aQ - 1
	if cc != 0 {
		ar = A
		o = cc
		K = cb
		ch = aR
		ci = ap
		goto m
	}
	eb = 0
	ec = cc
	goto ad
af:
	ed = 1
	m.StepsLeft = b - 1
	Fn8492(m, aU, ed, -1)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == ed {
		e = aU
		f = x
		g = cd
		h = ce
		i = cf
		j = cg
		k = p
		l = 2
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cj
	hZ = base.B2i32(uint32(o) <= 1)
	if uint32(o) <= 1 {
		cm = ar
		cn = K
		co = hZ
		goto o
	}
	ee = 2
	if K == ee {
		goto bT
	}
	ck = 1
bU:
	cl = base.B2i32(uint32(ck) < uint32(o))
	if uint32(ck) < uint32(o) {
		b1 = ar
		dF = x
		dG = o
		dH = K
		dI = cl
		dJ = cj
		dK = p
		goto bq
	}
	h0 = base.B2i32(o != 2)
	if o != 2 {
		cm = h0
		cn = K
		co = cl
		goto o
	}
	ef = x + 4
	h1 = *(*int32)(unsafe.Add(a, uint32(ef)))
	cm = ef
	cn = h1
	co = cl
o:
	cp = cm
	s = cn
	B = co
	L = cj
	goto aj
bT:
	ck = ee
	goto bU
ak:
	cq = 0
	h3 = m.G1
	if h3 == 2 {
		goto bV
	}
	C = L
	eg = cq
	eh = cq
bW:
	ib = m.G1
	if ib == 2 {
		goto bX
	}
	as = cq
bY:
	ij = m.G1
	if ij == 0 {
		goto bZ
	}
	aV = eg
	U = eh
b0:
	il = m.G1
	if il == 0 {
		goto b1
	}
	at = aV
b2:
	io = m.G1
	if at != 0 {
		goto b3
	}
	ej = 1
b4:
	if ej != 0 {
		goto b5
	}
	au = at
b6:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(as == 1) != 0 {
		goto b7
	}
	ct = C
b8:
	iw = m.G1
	if iw == 0 {
		goto b9
	}
	aW = ct
ca:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(as == 2) != 0 {
		goto cb
	}
	en = aW
cc:
	iA = m.G1
	if iA == 0 {
		goto cd
	}
	eo = en
ce:
	aX = eo
	ep = au
cf:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(as == 3) != 0 {
		goto cg
	}
	eq = aX
ch:
	iF = m.G1
	if iF == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iP = m.G1
	if iP == 1 {
		e = cp
		f = x
		g = o
		h = s
		i = B
		j = L
		k = p
		l = 3
		goto a
	}
	cv = er
	goto al
bV:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 12
	h7 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	h9 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	C = h8
	eg = ia
	eh = h9
	goto bW
b:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = a0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aY
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = U
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 12
	er = 0
	goto p
bX:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	as = ii
	goto bY
bZ:
	ik = m.G0
	ei = ik - 16
	m.G0 = ei
	aV = base.B2i32(C == 0)
	U = ei
	goto b0
b1:
	if aV != 0 {
		goto q
	}
	if C&3 != 0 {
		goto q
	}
	im = *(*int32)(unsafe.Add(a, uint32(C)))
	if im&31 == 5 {
		aX = C
		ep = aV
		goto cf
	}
q:
	in = *(*int32)(unsafe.Add(a, _consts[82]))
	at = in
	goto b2
b3:
	ej = io
	goto b4
b5:
	ip = m.G1
	ek = 0
	if base.B2i32(ip == ek)|base.B2i32(as == ek) != 0 {
		goto cj
	}
	cs = at
ck:
	is = m.G1
	if is == 0 {
		goto cl
	}
cm:
	au = cs
	goto b6
cj:
	m.StepsLeft = b - 1
	iq = Fn7829(m, 16855526, 7)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		aY = C
		aZ = at
		a0 = 0
		goto b
	}
	cs = iq
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[82])) = cs
	goto cm
b7:
	el = 0
	m.StepsLeft = b - 1
	iu = Fn8654(m, C, au, el, el, C)
	a = m.M
	b = m.StepsLeft
	em = 1
	iv = m.G1
	if iv == em {
		aY = C
		aZ = au
		a0 = em
		goto b
	}
	ct = iu
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ct
	aW = U + 12
	goto ca
cb:
	m.StepsLeft = b - 1
	iy = Fn7496(m, aW)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		aY = aW
		aZ = au
		a0 = 2
		goto b
	}
	en = iy
	goto cc
cd:
	iB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eo = iB
	goto ce
cg:
	m.StepsLeft = b - 1
	iD = Fn4177(m, aX)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		aY = aX
		aZ = ep
		a0 = 3
		goto b
	}
	eq = iD
	goto ch
ci:
	m.G0 = U + 16
	er = eq
	goto p
am:
	cw = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	iR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = iR
	av = cw
	goto an
ao:
	m.StepsLeft = b - 1
	iT = Fn7416(m, a1)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		e = a1
		f = av
		g = o
		h = s
		i = B
		j = L
		k = p
		l = 4
		goto a
	}
	cx = iT
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cx
	a2 = c + 12
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5557(m, a2, s)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		e = a2
		f = av
		g = o
		h = s
		i = B
		j = L
		k = p
		l = 5
		goto a
	}
	goto at
au:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = iZ
	goto av
aw:
	m.StepsLeft = b - 1
	i1 = Fn4961(m, a3, 16831444)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		e = a3
		f = av
		g = o
		h = s
		i = B
		j = L
		k = p
		l = 6
		goto a
	}
	y = i1
	goto ax
ay:
	es = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = es
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = i4
	n = es
	goto az
aA:
	aw = 0
	i6 = m.G1
	if i6 == 2 {
		goto cn
	}
	a5 = n
	a6 = a4
	cy = aw
	cz = aw
	cA = aw
	cB = aw
co:
	jh = m.G1
	if jh == 2 {
		goto cp
	}
	cC = aw
cq:
	jo = m.G1
	et = 0
	if base.B2i32(jo == et)|base.B2i32(cC == et) != 0 {
		goto cr
	}
	a7 = cz
cs:
	jr = m.G1
	js = m.G1
	if js != 0 {
		goto ct
	}
	eu = a5 + 8
	cD = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = 28
	ew = cD - ev
	ex = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	F = cD
	ax = ex
	a8 = ew
	cE = eu
	ey = base.B2i32(uint32(ex+ev) < uint32(ew))
cu:
	if ey != 0 {
		goto cv
	}
	ez = 1
cw:
	if ez != 0 {
		goto cx
	}
cy:
	jw = m.G1
	if jw == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jH = m.G1
	if jH == 1 {
		e = a4
		f = y
		g = o
		h = s
		i = B
		j = n
		k = p
		l = 7
		goto a
	}
	a9 = eJ
	goto aB
cn:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 24
	ja = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(V)))
	jc = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	je = *(*int32)(unsafe.Add(a, uint32(V)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(V)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a5 = jb
	a6 = jg
	cy = jc
	cz = jd
	cA = je
	cB = jf
	goto co
s:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = eI
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = eD
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = eH
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 24
	eJ = 0
	goto r
cp:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	cC = jn
	goto cq
cr:
	m.StepsLeft = b - 1
	jp = Fn5541(m, a6)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		eD = a5
		eE = a6
		eF = cy
		eG = cz
		eH = cB
		eI = 0
		goto s
	}
	a7 = jp
	goto cs
ct:
	F = a5
	ax = a6
	a8 = cy
	cE = cB
	ey = cA
	goto cu
cv:
	ez = jr
	goto cw
cx:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(cC == 1) != 0 {
		goto cA
	}
cB:
	jv = m.G1
	if jv == 0 {
		goto cC
	}
	goto cy
cA:
	m.StepsLeft = b - 1
	Fn8490(m)
	a = m.M
	b = m.StepsLeft
	eA = 1
	ju = m.G1
	if ju == eA {
		eD = F
		eE = ax
		eF = a8
		eG = a7
		eH = cE
		eI = eA
		goto s
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	eB = 8
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(F-eB))) = gM
	cF = 12
	jx = *(*int32)(unsafe.Add(a, uint32(F+cF)))
	eC = ax + eB
	*(*int32)(unsafe.Add(a, uint32(eC))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(ax))) = gM
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	*(*int32)(unsafe.Add(a, uint32(F-cF))) = eC
	*(*int32)(unsafe.Add(a, uint32(F-20))) = a7
	*(*int32)(unsafe.Add(a, uint32(F-24))) = ax + cF
	*(*int32)(unsafe.Add(a, uint32(cE))) = a8
	*(*int32)(unsafe.Add(a, uint32(F-16))) = jx
	eJ = a7
	goto r
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	goto aD
aE:
	m.StepsLeft = b - 1
	jK = Fn7125(m)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		e = a9
		f = y
		g = o
		h = s
		i = B
		j = n
		k = p
		l = 8
		goto a
	}
	X = jK
	goto aF
aG:
	Y = 0
	jN = m.G1
	if jN == 2 {
		goto cD
	}
	D = X
	cG = Y
	cH = Y
	az = Y
	eK = Y
cE:
	jX = m.G1
	if jX == 2 {
		goto cF
	}
	cI = Y
cG:
	j4 = m.G1
	if j4 != 0 {
		goto cH
	}
	Z = base.B2i32(D == 0)
cI:
	j5 = m.G1
	if j5 == 0 {
		goto cJ
	}
	eN = Y
	ba = az
	bb = Z
cK:
	j7 = m.G1
	if j7 == 0 {
		goto cL
	}
cM:
	j8 = m.G1
	eP = 0
	if base.B2i32(j8 == eP)|base.B2i32(cI == eP) != 0 {
		goto cN
	}
cO:
	ka = m.G1
	if ka == 0 {
		goto cP
	}
cQ:
	kb = m.G1
	if kb == 0 {
		goto cR
	}
	bc = ba
	bd = bb
g:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(cI == 1) != 0 {
		goto cS
	}
cT:
	kf = m.G1
	if kf == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kp = m.G1
	if kp == 1 {
		e = X
		f = y
		g = o
		h = s
		i = B
		j = n
		k = p
		l = 9
		goto a
	}
	eZ = eY
	goto aH
cD:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 20
	jR = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(ay)))
	jT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	D = jS
	cG = jT
	cH = jU
	az = jW
	eK = jV
	goto cE
u:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = eX
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = D
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = eV
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 20
	eY = 0
	goto t
cF:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	cI = j3
	goto cG
cH:
	Z = eK
	goto cI
cJ:
	if Z != 0 {
		bc = az
		bd = Z
		goto g
	}
	if D&3 != 0 {
		bc = az
		bd = Z
		goto g
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if j6&31 != 12 {
		bc = az
		bd = Z
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eM = eL & -2
	eN = eM
	ba = eL
	bb = eM
	goto cK
cL:
	cJ = eN
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == 18072140 {
		goto cQ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cJ+52)))
	if eO != 0 {
		cJ = eO
		goto cV
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn3913(m, bb, 18072140)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		eV = ba
		eW = bb
		eX = 0
		goto u
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	eQ = D + 20
	if ba&1 != 0 {
		goto cW
	}
	kc = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = kc
cX:
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS+236))) = cG
	if cH != 0 {
		goto cY
	}
	eT = 2
cZ:
	*(*int32)(unsafe.Add(a, uint32(eS+260))) = eT
	eY = D
	goto t
cW:
	eR = eQ
	goto cX
cY:
	eT = 0
	goto cZ
cS:
	m.StepsLeft = b - 1
	Fn3914(m, D, 16827742)
	a = m.M
	b = m.StepsLeft
	eU = 1
	ke = m.G1
	if ke == eU {
		eV = bc
		eW = bd
		eX = eU
		goto u
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	kr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	be = kr
	goto aJ
aK:
	cK = 0
	kt = m.G1
	if kt == 2 {
		goto c0
	}
	bg = X
	aB = be
	e0 = cK
	cL = cK
c1:
	kC = m.G1
	if kC == 2 {
		goto c2
	}
	cM = cK
c3:
	kJ = m.G1
	if kJ == 0 {
		goto c4
	}
	q = e0
c5:
	kL = m.G1
	e2 = 0
	if base.B2i32(kL == e2)|base.B2i32(cM == e2) != 0 {
		goto c6
	}
	cN = cL
c7:
	kO = m.G1
	if kO == 0 {
		goto c8
	}
	cP = bg
	bh = aB
c9:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(cM == 1) != 0 {
		goto da
	}
	e7 = bh
db:
	kU = m.G1
	if kU == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k4 = m.G1
	if k4 == 1 {
		e = X
		f = y
		g = be
		h = s
		i = B
		j = n
		k = p
		l = 10
		goto a
	}
	r = fc
	goto aL
c0:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 16
	kx = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(bf)))
	kz = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = ky
	aB = kB
	e0 = kz
	cL = kA
	goto c1
w:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = fb
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e8
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = fa
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 16
	fc = 0
	goto v
c2:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	cM = kI
	goto c3
c4:
	kK = m.G0
	e1 = kK - 96
	m.G0 = e1
	q = e1
	goto c5
c6:
	m.StepsLeft = b - 1
	kM = Fn7092(m, aB)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		e8 = bg
		e9 = aB
		fa = cL
		fb = 0
		goto w
	}
	cN = kM
	goto c7
c8:
	e3 = q + 4
	cO = 0
	base.MemoryFill(m, e3, cO, int32(72))
	*(*int64)(unsafe.Add(a, uint32(q)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 30
	e4 = -1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = e4
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = e4
	kP = *(*int32)(unsafe.Add(a, _consts[32]))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP+540)))
	*(*uint16)(unsafe.Add(a, uint32(q)+72)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = kQ
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = cN
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = bg
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = e3
	e5 = q + 76
	cP = e5
	bh = e5
	goto c9
da:
	m.StepsLeft = b - 1
	kS = Fn4044(m, 3920, cP, 3921, bh)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	kT = m.G1
	if kT == e6 {
		e8 = cP
		e9 = bh
		fa = cN
		fb = e6
		goto w
	}
	e7 = kS
	goto db
dc:
	m.G0 = q + 96
	fc = e7
	goto v
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	fd = 2
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	aC = base.B2i32(k6&fd == 0)
	N = fd
	goto aN
aO:
	if aC != 0 {
		aH = aC
		aI = s
		aJ = p
		goto e
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = k8
	goto aP
aQ:
	bj = 0
	la = m.G1
	if la == 2 {
		goto dd
	}
	t = r
	fe = bj
	aa = bj
	ff = bj
de:
	lj = m.G1
	if lj == 2 {
		goto df
	}
	cQ = bj
dg:
	lq = m.G1
	if lq == 0 {
		goto dh
	}
	ab = fe
	O = ff
di:
	lr = m.G1
	if lr == 0 {
		goto dj
	}
	cR = ab
	aD = aa
	aE = O
dk:
	lt = m.G1
	if lt == 0 {
		goto dl
	}
	cT = cR
dm:
	lu = m.G1
	fi = 0
	if base.B2i32(lu == fi)|base.B2i32(cQ == fi) != 0 {
		goto dn
	}
do:
	lw = m.G1
	if lw == 0 {
		goto dp
	}
	fj = cT
dq:
	lx = m.G1
	if lx == 0 {
		goto dr
	}
	fl = t
	fm = fj
ds:
	cV = fl
	bm = fm
	cW = aD
	cX = aE
x:
	lz = m.G1
	if lz == 0 {
		goto dt
	}
	aF = cV
	bn = bm
	bo = cW
	bp = cX
h:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(cQ == 1) != 0 {
		goto du
	}
dv:
	lC = m.G1
	if lC == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lM = m.G1
	if lM == 1 {
		e = r
		f = y
		g = aC
		h = s
		i = N
		j = n
		k = G
		l = 11
		goto a
	}
	cY = ft
	goto aR
dd:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 16
	le = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(bk)))
	lg = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	li = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	t = lf
	fe = lg
	aa = li
	ff = lh
	goto de
z:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = fs
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = fo
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = fq
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 16
	ft = 0
	goto y
df:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	cQ = lp
	goto dg
dh:
	ab = 0
	O = base.B2i32(t == 2)
	goto di
dj:
	if O != 0 {
		cV = t
		bm = ab
		cW = aa
		cX = O
		goto x
	}
	if t == 0 {
		aF = t
		bn = ab
		bo = aa
		bp = O
		goto h
	}
	if t&3 != 0 {
		aF = t
		bn = ab
		bo = aa
		bp = O
		goto h
	}
	ls = *(*int32)(unsafe.Add(a, uint32(t)))
	if ls&31 != 12 {
		aF = t
		bn = ab
		bo = aa
		bp = O
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t+16)))
	fh = fg & -2
	cR = fh
	aD = fg
	aE = fh
	goto dk
dl:
	bl = cR
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == 18072204 {
		fj = bl
		goto dq
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bl+52)))
	if cS != 0 {
		bl = cS
		goto dx
	}
	cT = cS
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn3913(m, aE, 18072204)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		fo = t
		fp = cT
		fq = aD
		fr = aE
		fs = 0
		goto z
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	fk = t + 20
	cU = aD & 1
	if cU != 0 {
		cV = cU
		bm = fk
		cW = aD
		cX = aE
		goto x
	}
	ly = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = cU
	fm = ly
	goto ds
dt:
	ft = bm
	goto y
du:
	m.StepsLeft = b - 1
	Fn3914(m, aF, 16913965)
	a = m.M
	b = m.StepsLeft
	fn = 1
	lB = m.G1
	if lB == fn {
		fo = aF
		fp = bn
		fq = bo
		fr = bp
		fs = fn
		goto z
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	br = *(*int32)(unsafe.Add(a, uint32(cY+16)))
	lO = *(*int32)(unsafe.Add(a, _consts[32]))
	bs = *(*int32)(unsafe.Add(a, uint32(lO+560)))
	if br < 0 {
		aH = br
		aI = bs
		aJ = G
		goto e
	}
	if bs&-3 == 0 {
		aH = br
		aI = bs
		aJ = G
		goto e
	}
	lP = *(*int32)(unsafe.Add(a, _consts[32]))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+572)))
	if lQ&8 != 0 {
		goto dy
	}
	fu = br
dz:
	bt = fu
	aG = bs
	goto aT
dy:
	fu = 0
	goto dz
aU:
	m.StepsLeft = b - 1
	lS = Fn8083(m, bt)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		e = r
		f = y
		g = bt
		h = aG
		i = N
		j = n
		k = G
		l = 12
		goto a
	}
	bu = lS
	goto aV
aW:
	m.StepsLeft = b - 1
	lV = Fn4667(m, aG, G, bu)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		e = r
		f = y
		g = bu
		h = aG
		i = N
		j = n
		k = G
		l = 13
		goto a
	}
	fv = lV
	goto aX
aY:
	bv = 0
	lY = m.G1
	if lY == 2 {
		goto dA
	}
	u = r
	fw = bv
	ac = bv
	fx = bv
dB:
	ma = m.G1
	if ma == 2 {
		goto dC
	}
	cZ = bv
dD:
	mh = m.G1
	if mh == 0 {
		goto dE
	}
	ad = fw
	P = fx
dF:
	mi = m.G1
	if mi == 0 {
		goto dG
	}
	c0 = ad
	aK = ac
	aL = P
dH:
	mk = m.G1
	if mk == 0 {
		goto dI
	}
	c2 = c0
dJ:
	ml = m.G1
	fA = 0
	if base.B2i32(ml == fA)|base.B2i32(cZ == fA) != 0 {
		goto dK
	}
dL:
	mn = m.G1
	if mn == 0 {
		goto dM
	}
	fB = c2
dN:
	mo = m.G1
	if mo == 0 {
		goto dO
	}
	fD = u
	fE = fB
dP:
	c4 = fD
	by = fE
	c5 = aK
	c6 = aL
A:
	mq = m.G1
	if mq == 0 {
		goto dQ
	}
	aM = c4
	bz = by
	bA = c5
	bB = c6
i:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(cZ == 1) != 0 {
		goto dR
	}
dS:
	mt = m.G1
	if mt == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mD = m.G1
	if mD == 1 {
		e = r
		f = y
		g = aH
		h = aI
		i = N
		j = n
		k = aJ
		l = 14
		goto a
	}
	z = fL
	goto aZ
dA:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 16
	l5 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	l7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	u = l6
	fw = l7
	ac = l9
	fx = l8
	goto dB
C:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = fK
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = fG
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = fI
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 16
	fL = 0
	goto B
dC:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cZ = mg
	goto dD
dE:
	ad = 0
	P = base.B2i32(u == 2)
	goto dF
dG:
	if P != 0 {
		c4 = u
		by = ad
		c5 = ac
		c6 = P
		goto A
	}
	if u == 0 {
		aM = u
		bz = ad
		bA = ac
		bB = P
		goto i
	}
	if u&3 != 0 {
		aM = u
		bz = ad
		bA = ac
		bB = P
		goto i
	}
	mj = *(*int32)(unsafe.Add(a, uint32(u)))
	if mj&31 != 12 {
		aM = u
		bz = ad
		bA = ac
		bB = P
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u+16)))
	fz = fy & -2
	c0 = fz
	aK = fy
	aL = fz
	goto dH
dI:
	bx = c0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == 18072204 {
		fB = bx
		goto dN
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bx+52)))
	if c1 != 0 {
		bx = c1
		goto dU
	}
	c2 = c1
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn3913(m, aL, 18072204)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		fG = u
		fH = c2
		fI = aK
		fJ = aL
		fK = 0
		goto C
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	fC = u + 20
	c3 = aK & 1
	if c3 != 0 {
		c4 = c3
		by = fC
		c5 = aK
		c6 = aL
		goto A
	}
	mp = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = c3
	fE = mp
	goto dP
dQ:
	fL = by
	goto B
dR:
	m.StepsLeft = b - 1
	Fn3914(m, aM, 16913965)
	a = m.M
	b = m.StepsLeft
	fF = 1
	ms = m.G1
	if ms == fF {
		fG = aM
		fH = bz
		fI = bA
		fJ = bB
		fK = fF
		goto C
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	fM = z + 8
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fN == 0 {
		goto dV
	}
	fP = N
dW:
	ae = fM
	af = fP
	ag = fN
	goto a1
dV:
	fO = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fO
	mF = *(*int32)(unsafe.Add(a, uint32(fO+76)))
	fP = mF
	goto dW
a2:
	bD = 0
	mH = m.G1
	if mH == 2 {
		goto dX
	}
	bF = y
	c7 = bD
	fQ = bD
	c8 = bD
dY:
	mQ = m.G1
	if mQ == 2 {
		goto dZ
	}
	c9 = bD
d0:
	mX = m.G1
	if mX == 0 {
		goto d1
	}
	bG = fQ
d2:
	mZ = m.G1
	fS = 0
	if base.B2i32(mZ == fS)|base.B2i32(c9 == fS) != 0 {
		goto d3
	}
	bH = bF
d4:
	m2 = m.G1
	if m2 != 0 {
		goto d5
	}
	da = base.B2i32(bH == 0)
d6:
	m3 = m.G1
	if m3 == 0 {
		goto d7
	}
	dc = bH
	dd = da
	de = c8
d8:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(c9 == 1) != 0 {
		goto d9
	}
ea:
	m9 = m.G1
	if m9 == 0 {
		goto eb
	}
j:
	na = m.G1
	if na == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	nk = m.G1
	if nk == 1 {
		e = r
		f = y
		g = z
		h = ae
		i = af
		j = n
		k = ag
		l = 15
		goto a
	}
	fZ = fY
	goto a3
dX:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 16
	mL = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(bE)))
	mN = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = mM
	c7 = mP
	fQ = mN
	c8 = mO
	goto dY
E:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = fX
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fU
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = fW
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 16
	fY = 0
	goto D
dZ:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	c9 = mW
	goto d0
d1:
	mY = m.G0
	fR = mY - 16
	m.G0 = fR
	bG = fR
	goto d2
d3:
	m.StepsLeft = b - 1
	m0 = Fn4949(m, bF)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		fU = bF
		fV = c7
		fW = c8
		fX = 0
		goto E
	}
	bH = m0
	goto d4
d5:
	da = c7
	goto d6
d7:
	if da != 0 {
		goto j
	}
	db = bH + 16
	m4 = *(*int32)(unsafe.Add(a, uint32(db)))
	if m4 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6424(m)
	a = m.M
	b = m.StepsLeft
	m5 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = db
	dd = m5
	de = bG + 12
	goto d8
d9:
	m.StepsLeft = b - 1
	m7 = Fn6427(m, dd, de)
	a = m.M
	b = m.StepsLeft
	fT = 1
	m8 = m.G1
	if m8 == fT {
		fU = dc
		fV = dd
		fW = de
		fX = fT
		goto E
	}
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	goto j
ec:
	m.G0 = bG + 16
	fY = 2
	goto D
a4:
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	f1 = base.B2i32(f0 == 0)
	if f0 == 0 {
		gF = r
		gG = f1
		dL = z
		gH = ae
		dM = af
		gI = n
		gJ = ag
		goto bu
	}
	df = f1
	goto a5
a6:
	f2 = 0
	nn = m.G1
	if nn == 2 {
		goto ed
	}
	bJ = 16938219
	Q = 6
	f3 = f2
ee:
	nv = m.G1
	if nv == 2 {
		goto ef
	}
	bK = f2
eg:
	nC = m.G1
	if nC == 0 {
		goto eh
	}
	v = f3
ei:
	nE = m.G1
	if nE == 0 {
		goto ej
	}
	di = bJ
ek:
	nF = m.G1
	f5 = 0
	if base.B2i32(nF == f5)|base.B2i32(bK == f5) != 0 {
		goto el
	}
em:
	nH = m.G1
	if nH == 0 {
		goto en
	}
	bL = di
F:
	nI = m.G1
	if nI == 0 {
		goto eo
	}
	bM = bL
ep:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(bK == 1) != 0 {
		goto eq
	}
	dj = bM
er:
	nO = m.G1
	if nO == 0 {
		goto es
	}
	bN = dj
	dk = Q
et:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(bK == 2) != 0 {
		goto eu
	}
	f7 = bN
ev:
	nS = m.G1
	if nS == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	n2 = m.G1
	if n2 == 1 {
		e = r
		f = df
		g = z
		h = ae
		i = af
		j = n
		k = ag
		l = 16
		goto a
	}
	R = f8
	goto a7
ed:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 12
	nr = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(nr)))
	ns = *(*int32)(unsafe.Add(a, uint32(dg)))
	nt = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	bJ = ns
	Q = nu
	f3 = nt
	goto ee
k:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = dn
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dl
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = v
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 12
	f8 = 0
	goto G
ef:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	bK = nB
	goto eg
eh:
	nD = m.G0
	dh = nD - 32
	m.G0 = dh
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = 1610612736
	v = dh
	goto ei
ej:
	if bJ != 0 {
		bL = bJ
		goto F
	}
	f4 = 17010062
	if Q == 0 {
		bL = f4
		goto F
	}
	di = f4
	goto ek
el:
	m.StepsLeft = b - 1
	Fn3911(m, 16906943, 755, 16819858, 16948791)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		dl = di
		dm = Q
		dn = 0
		goto k
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	nJ = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = nJ
	nK = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(nK)
	bM = v + 4
	goto ep
eq:
	m.StepsLeft = b - 1
	nM = Fn7419(m, bM)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	nN = m.G1
	if nN == f6 {
		dl = bM
		dm = Q
		dn = f6
		goto k
	}
	dj = nM
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dj
	bN = v + 4
	dk = v + 30
	goto et
eu:
	m.StepsLeft = b - 1
	nQ = Fn7403(m, 18730032, bN, dk)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		dl = bN
		dm = dk
		dn = 2
		goto k
	}
	f7 = nQ
	goto ev
ew:
	m.G0 = v + 32
	f8 = f7
	goto G
a8:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = n4
	goto a9
ba:
	f9 = 0
	ga = 2
	n6 = m.G1
	if n6 == ga {
		goto ex
	}
	bP = H
	bQ = 1
	bR = ga
	dp = f9
ey:
	of = m.G1
	if of == 2 {
		goto ez
	}
	dq = f9
eA:
	om = m.G1
	gb = 0
	if base.B2i32(om == gb)|base.B2i32(dq == gb) != 0 {
		goto eB
	}
	dr = dp
eC:
	if bQ != 0 {
		goto eD
	}
	gc = 1
eE:
	op = m.G1
	if op != 0 {
		goto eF
	}
	ds = gc
eG:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(dq == 1) != 0 {
		goto eH
	}
	ge = bR
eI:
	ot = m.G1
	if ot == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oD = m.G1
	if oD == 1 {
		e = r
		f = H
		g = z
		h = R
		i = af
		j = n
		k = ag
		l = 17
		goto a
	}
	ah = gi
	goto bb
ex:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 16
	oa = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(oa)))
	ob = *(*int32)(unsafe.Add(a, uint32(bO)))
	oc = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	od = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	oe = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = oe
	bQ = oc
	bR = ob
	dp = od
	goto ey
I:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = gh
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = gg
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 16
	gi = 0
	goto H
ez:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	dq = ol
	goto eA
eB:
	m.StepsLeft = b - 1
	on = Fn3464(m, bP)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		gf = bQ
		gg = dp
		gh = 0
		goto I
	}
	dr = on
	goto eC
eD:
	gc = 2
	goto eE
eF:
	ds = bQ
	goto eG
eH:
	m.StepsLeft = b - 1
	or = Fn4201(m, bR, bP, dr, ds)
	a = m.M
	b = m.StepsLeft
	gd = 1
	os = m.G1
	if os == gd {
		gf = ds
		gg = dr
		gh = gd
		goto I
	}
	ge = or
	goto eI
eJ:
	gi = ge
	goto H
bc:
	ai = ag
	goto bd
be:
	gj = 1
	dt = 0
	m.StepsLeft = b - 1
	oG = Fn5547(m, r, R, H, ah, gj, dt, dt, dt, ai, 2)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == gj {
		e = r
		f = H
		g = z
		h = R
		i = ah
		j = n
		k = ai
		l = 18
		goto a
	}
	bT = oG
	goto bf
bg:
	du = 0
	oJ = m.G1
	if oJ == 2 {
		goto eK
	}
	I = bT
	gk = du
	dw = du
eL:
	oR = m.G1
	if oR == 2 {
		goto eM
	}
	aN = du
eN:
	oY = m.G1
	if oY == 0 {
		goto eO
	}
	bU = gk
eP:
	o0 = m.G1
	gl = 0
	if base.B2i32(o0 == gl)|base.B2i32(aN == gl) != 0 {
		goto eQ
	}
	w = bU
eR:
	o3 = m.G1
	if o3 == 0 {
		goto eS
	}
	aO = dw
eT:
	o6 = m.G1
	if o6 == 0 {
		goto eU
	}
eV:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(aN == 1) != 0 {
		goto eW
	}
l:
	o9 = m.G1
	if o9 != 0 {
		goto eX
	}
	bV = base.B2i32(w == 0)
eY:
	pa = m.G1
	if pa == 0 {
		goto eZ
	}
e0:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(aN == 2) != 0 {
		goto e1
	}
c:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(aN == 3) != 0 {
		goto e2
	}
e3:
	ph = m.G1
	if ph == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	pr = m.G1
	if pr == 1 {
		e = bT
		f = H
		g = z
		h = R
		i = ah
		j = n
		k = ai
		l = 19
		goto a
	}
	dy = gq
	goto bh
eK:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 12
	oN = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(oN)))
	oO = *(*int32)(unsafe.Add(a, uint32(dv)))
	oP = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	I = oO
	gk = oQ
	dw = oP
	goto eL
d:
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = bZ
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm + 4
	pn = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bW
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = bY
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 12
	gq = 0
	goto J
eM:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 4
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	aN = oX
	goto eN
eO:
	oZ = *(*int32)(unsafe.Add(a, _consts[83]))
	bU = oZ
	goto eP
eQ:
	m.StepsLeft = b - 1
	o1 = Fn4367(m, bU, 4, 17966980)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		bW = I
		bX = bU
		bY = dw
		bZ = 0
		goto d
	}
	w = o1
	goto eR
eS:
	gm = w + 20
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if o4&1 != 0 {
		goto e5
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = o5
e6:
	*(*int32)(unsafe.Add(a, uint32(gn))) = I
	aO = base.B2i32(I == 0)
	goto eT
e5:
	gn = gm
	goto e6
eU:
	if aO != 0 {
		goto l
	}
	if I&3 != 0 {
		goto l
	}
	goto eV
eW:
	m.StepsLeft = b - 1
	Fn4361(m, w, I)
	a = m.M
	b = m.StepsLeft
	gp = 1
	o8 = m.G1
	if o8 == gp {
		bW = I
		bX = w
		bY = aO
		bZ = gp
		goto d
	}
	goto l
eX:
	bV = I
	goto eY
eZ:
	if bV != 0 {
		goto c
	}
	if w&3 != 0 {
		goto c
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if pb&8 != 0 {
		goto c
	}
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn8322(m, w)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		bW = bV
		bX = w
		bY = aO
		bZ = 2
		goto d
	}
	goto c
e2:
	m.StepsLeft = b - 1
	pf = Fn6522(m, w)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		bW = bV
		bX = w
		bY = aO
		bZ = 3
		goto d
	}
	goto e3
e4:
	gq = w
	goto J
bi:
	m.StepsLeft = b - 1
	Fn5764(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 20
	goto bj
bk:
	b0 = 0
	pu = m.G1
	if pu == 2 {
		goto e7
	}
	aj = n
	gr = b0
	gs = b0
e8:
	pC = m.G1
	if pC == 2 {
		goto e9
	}
	gt = b0
fa:
	pJ = m.G1
	if pJ == 0 {
		goto fb
	}
	dA = gr
	dB = gs
	gv = b0
fc:
	pN = m.G1
	if pN == 0 {
		goto fd
	}
	dC = aj
fe:
	pP = m.G1
	gw = 0
	if base.B2i32(pP == gw)|base.B2i32(gt == gw) != 0 {
		goto ff
	}
K:
	pS = m.G1
	if pS == 0 {
		goto fg
	}
L:
	p2 = m.G1
	if p2 == 1 {
		e = dy
		f = H
		g = z
		h = R
		i = ah
		j = n
		k = ai
		l = 20
		goto a
	}
	goto bl
e7:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 12
	py = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(py)))
	pz = *(*int32)(unsafe.Add(a, uint32(dz)))
	pA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	aj = pz
	gr = pB
	gs = pA
	goto e8
fh:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = gx
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dA
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 12
	goto L
e9:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	gt = pI
	goto fa
fb:
	pK = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	pL = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	gu = aj + 8
	pM = *(*int32)(unsafe.Add(a, uint32(gu)))
	dA = pM
	dB = gu
	gv = base.B2i32(pK&(pL^-1) == 0)
	goto fc
fd:
	if gv != 0 {
		goto K
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	dC = pO
	goto fe
ff:
	gx = 0
	m.StepsLeft = b - 1
	pQ = Fn7903(m, dC, gx)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		goto fh
	}
	goto K
fg:
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA + 28
	goto L
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 8
	goto bn
bp:
	m.G0 = c + 32
	m.StepsLeft = b
	return dE
br:
	gE = 1
	m.StepsLeft = b - 1
	Fn8492(m, b1, gE, 2)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == gE {
		e = b1
		f = dF
		g = dG
		h = dH
		i = dI
		j = dJ
		k = dK
		l = 21
		goto a
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.StepsLeft = b - 1
	Fn5764(m, dL)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	qa = m.G1
	if qa == 2 {
		goto fi
	}
	dN = dM
fj:
	qh = m.G1
	qi = m.G1
	if qi == 2 {
		goto fk
	}
	gK = 0
fl:
	if base.B2i32(qh == 0)|base.B2i32(gK == 0) != 0 {
		goto fm
	}
fn:
	qq = m.G1
	if qq == 0 {
		goto fo
	}
fp:
	qB = m.G1
	if qB == 1 {
		e = gF
		f = gG
		g = dL
		h = gH
		i = dM
		j = gI
		k = gJ
		l = 22
		goto a
	}
	goto by
fi:
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd - 4
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	dN = qg
	goto fj
fq:
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = 0
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	gL = 4
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + gL
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = dN
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + gL
	goto fp
fk:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	gK = qo
	goto fl
fm:
	m.StepsLeft = b - 1
	Fn4028(m, dN, 6, 10)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		goto fq
	}
	goto fn
fo:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cd, ce, aQ, ah, s, cf, g, D, cg, ai, e, aR, E, ch, F float64
	var ci, aj, d, aS, cj, aT, aU, c, aV, x, aW, aX, aY, ck, aZ, cl float64
	var a0, a1, a2, ak, a3, G, cm, cn, co, a4, a5, a6, cp, cq, y, al float64
	var cr, cs, ct, cu, cv, am, a7, an, a8, z, a9, ba, bb, bc, bd, p float64
	var be, bf, bg, bh, bi, f, j, bj, h, bk, bl, bm, H, k, bn, i float64
	var bo, bp, bq, I, ao, br, bs, bt, q, bu, J, ap, cw, aq, bv, bw float64
	var t, u float64
	var cx, cy, cz, cA, cB, K, cC, cD, ar, as, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, r, cM, bx, cN, cO, L, cP, cQ, cR, N, cS, by, cT, cU int32
	var bz, cV, A, cW, cX, O, cY, cZ, c0, c1, c2, P, c3, c4, c5, bA int32
	var bB, bC, c6, c7, c8, c9, da, db, dc, at, dd, de, au, bD, df, Q int32
	var R, av, dg, bE, dh, di, l, dj, aw, dk, dl, dm, bF, dn, do, bG int32
	var bH, bI, dp, dq, dr, ds, dt, du, S, dv, dw, dx, bJ, dy, ax, dz int32
	var bK, dA, T, dB, bL, dC, dD, bM, ay, dE, U, dF, dG, dH, dI, dJ int32
	var V, dK, dL, dM, bN, bO, bP, dN, dO, dP, dQ, dR, dS, dT, az, dU int32
	var dV, aA, bQ, dW, W, X, aB, dX, bR, dY, dZ, n, d0, aC, d1, d2 int32
	var d3, bS, d4, d5, bT, bU, bV, d6, d7, d8, d9, ea, eb, Y, ec, ed int32
	var ee, bW, ef, aD, eg, Z, eh, aE, aa, bX, B, bY, bZ, b0, b1, aF int32
	var ei, ab, ej, ek, el, em, en, ac, eo, ep, eq, b2, b3, b4, er, es int32
	var et, eu, ev, ew, ex, aG, ey, ez, aH, b5, eA, ad, ae, aI, eB, b6 int32
	var eC, eD, o, eE, aJ, eF, eG, eH, b7, eI, eJ, b8, b9, ca, eK, eL int32
	var eM, eN, eO, eP, af, eQ, eR, eS, cb, eT, aK, eU, cc, eV, eW, aL int32
	var eX, eY, eZ, v, w, e0, e1, e2, e3, e4, e5, ag, e6, e7, e8 int32
	var aM, aN, aO, e9, aP int64
	C = float64(0)
	cx = m.G1
	if cx == 2 {
		goto q
	}
	ar = l0
	as = l1
	aQ = C
	ah = C
r:
	cE = m.G1
	if cE != 0 {
		goto s
	}
	s = math.Float64frombits(uint64(0x7ff0000000000000))
t:
	cF = m.G1
	if cF == 2 {
		goto u
	}
	r = 0
v:
	cM = m.G1
	bx = 0
	if base.B2i32(cM == bx)|base.B2i32(r == bx) != 0 {
		goto w
	}
	g = ah
x:
	cO = m.G1
	if cO != 0 {
		goto y
	}
	L = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
z:
	cP = m.G1
	if cP == 0 {
		goto A
	}
	N = L
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	bz = N
F:
	cV = m.G1
	if cV != 0 {
		goto G
	}
	A = base.F64_ne(g, float64(0))
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	D = g
J:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(r == 2) != 0 {
		goto K
	}
	ax = A
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	bK = ax
	e = D
N:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	T = bK
	E = s
P:
	dB = m.G1
	if dB == 0 {
		goto Q
	}
	ay = T
	F = e
R:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(r == 3) != 0 {
		goto S
	}
	aD = ay
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	Z = aD
	d = F
g:
	eh = m.G1
	if eh == 0 {
		goto V
	}
	bu = E
W:
	aF = Z
	J = bu
	ap = d
X:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(r == 4) != 0 {
		goto Y
	}
	aK = aF
Z:
	eU = m.G1
	if eU == 0 {
		goto aa
	}
	cc = aK
	bv = J
	bw = ap
ab:
	eV = m.G1
	if eV == 0 {
		goto ac
	}
	aL = cc
ad:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(r == 5) != 0 {
		goto ae
	}
af:
	eZ = m.G1
	if eZ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 24
	cB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	cd = *(*float64)(unsafe.Add(a, uint32(K)+8))
	ce = *(*float64)(unsafe.Add(a, uint32(K)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ar = cC
	as = cD
	aQ = ce
	ah = cd
	goto r
a:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = w
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = as
	*(*float64)(unsafe.Add(a, uint32(ag)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(ag)+16)) = t
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 24
	m.StepsLeft = b
	return 0
s:
	s = aQ
	goto t
u:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	r = cL
	goto v
w:
	m.StepsLeft = b - 1
	cf = Fn6008(m, as)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		v = ar
		t = s
		u = ah
		w = 0
		goto a
	}
	g = cf
	goto x
y:
	L = ar
	goto z
A:
	if L != 0 {
		bz = L
		goto F
	}
	cQ = base.B2i32(0 <= base.I64_reinterpret_f64(g))
	if 0 <= base.I64_reinterpret_f64(g) {
		aF = cQ
		J = s
		ap = g
		goto X
	}
	cR = *(*int32)(unsafe.Add(a, _consts[96]))
	N = cR
	goto B
C:
	m.StepsLeft = b - 1
	Fn3887(m, N, 16908565, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	cT = m.G1
	if cT == by {
		v = N
		t = s
		u = g
		w = by
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	A = bz
	goto H
I:
	if A != 0 {
		bK = A
		e = g
		goto N
	}
	D = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), g)
	goto J
K:
	O = 0
	cY = m.G1
	if cY == 2 {
		goto ah
	}
	ai = D
	bA = O
	bB = O
	bC = O
ai:
	c6 = m.G1
	if c6 == 2 {
		goto aj
	}
	at = O
ak:
	dd = m.G1
	if dd == 0 {
		goto al
	}
	Q = bA
	R = bB
	av = bC
am:
	dg = m.G1
	bE = 0
	if base.B2i32(dg == bE)|base.B2i32(at == bE) != 0 {
		goto an
	}
	l = Q
ao:
	dj = m.G1
	if dj == 0 {
		goto ap
	}
	aw = R
aq:
	dk = m.G1
	if dk == 0 {
		goto ar
	}
as:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(at == 1) != 0 {
		goto at
	}
d:
	do = m.G1
	if do == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dy = m.G1
	if dy == 1 {
		v = A
		t = s
		u = D
		w = 2
		goto a
	}
	ax = bJ
	goto L
ah:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c2)))
	cg = *(*float64)(unsafe.Add(a, uint32(P)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ai = cg
	bA = c5
	bB = c3
	bC = c4
	goto ai
j:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bI
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*float64)(unsafe.Add(a, uint32(S))) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = av
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	bJ = 0
	goto i
aj:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	at = dc
	goto ak
al:
	de = m.G0
	au = de - 16
	m.G0 = au
	bD = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bD
	df = *(*int32)(unsafe.Add(a, _consts[97]))
	Q = bD
	R = df
	av = au
	goto am
an:
	m.StepsLeft = b - 1
	dh = Fn4356(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		bG = Q
		bH = R
		bI = 0
		goto j
	}
	l = dh
	goto ao
ap:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = ai
	aw = base.B2i32(l == 0)
	goto aq
ar:
	if aw != 0 {
		goto d
	}
	if l&3 != 0 {
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if dl&8 != 0 {
		goto d
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn8322(m, l)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dn = m.G1
	if dn == bF {
		bG = l
		bH = aw
		bI = bF
		goto j
	}
	goto d
au:
	m.G0 = av + 16
	bJ = l
	goto i
M:
	m.StepsLeft = b
	return ax
O:
	aR = base.F64_floor(e)
	T = base.F64_ne(aR, e)
	E = aR
	goto P
Q:
	if T != 0 {
		Z = T
		d = e
		goto g
	}
	bL = base.F64_lt(e, float64(0))
	if bL != 0 {
		cc = bL
		bv = E
		bw = e
		goto ab
	}
	dC = base.B2i32(base.F64_ge(e, float64(1)) == 0)
	if base.F64_ge(e, float64(1)) == 0 {
		Z = dC
		d = e
		goto g
	}
	dD = base.B2i32(base.F64_le(e, float64(23)) == 0)
	if base.F64_le(e, float64(23)) == 0 {
		Z = dD
		d = e
		goto g
	}
	bM = base.I32_trunc_sat_f64_s(e) << 3
	ch = *(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[98])))
	ay = bM + 17967528
	F = ch
	goto R
S:
	U = 0
	dF = m.G1
	if dF == 2 {
		goto av
	}
	aj = F
	bN = U
	bO = U
	bP = U
aw:
	dN = m.G1
	if dN == 2 {
		goto ax
	}
	az = U
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	W = bN
	X = bO
	aB = bP
aA:
	dX = m.G1
	bR = 0
	if base.B2i32(dX == bR)|base.B2i32(az == bR) != 0 {
		goto aB
	}
	n = W
aC:
	d0 = m.G1
	if d0 == 0 {
		goto aD
	}
	aC = X
aE:
	d1 = m.G1
	if d1 == 0 {
		goto aF
	}
aG:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(az == 1) != 0 {
		goto aH
	}
e:
	d5 = m.G1
	if d5 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ef = m.G1
	if ef == 1 {
		v = ay
		t = E
		u = F
		w = 3
		goto a
	}
	aD = bW
	goto T
av:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 20
	dJ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ci = *(*float64)(unsafe.Add(a, uint32(V)))
	dK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(V)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aj = ci
	bN = dM
	bO = dK
	bP = dL
	goto aw
l:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bV
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = aj
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	bW = 0
	goto k
ax:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	az = dT
	goto ay
az:
	dV = m.G0
	aA = dV - 16
	m.G0 = aA
	bQ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bQ
	dW = *(*int32)(unsafe.Add(a, _consts[97]))
	W = bQ
	X = dW
	aB = aA
	goto aA
aB:
	m.StepsLeft = b - 1
	dY = Fn4356(m, W, X, 4, 20)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bT = W
		bU = X
		bV = 0
		goto l
	}
	n = dY
	goto aC
aD:
	*(*float64)(unsafe.Add(a, uint32(n+12))) = aj
	aC = base.B2i32(n == 0)
	goto aE
aF:
	if aC != 0 {
		goto e
	}
	if n&3 != 0 {
		goto e
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if d2&8 != 0 {
		goto e
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn8322(m, n)
	a = m.M
	b = m.StepsLeft
	bS = 1
	d4 = m.G1
	if d4 == bS {
		bT = n
		bU = aC
		bV = bS
		goto l
	}
	goto e
aI:
	m.G0 = aB + 16
	bW = n
	goto k
U:
	m.StepsLeft = b
	return aD
V:
	aM = base.I64_reinterpret_f64(d)
	aE = base.I32_wrap_i64(int64(uint64(aM)>>32)) & 2147483647
	if 2146435072 <= uint32(aE) {
		q = base.F64_add(d, math.Float64frombits(uint64(0x7ff0000000000000)))
		goto b
	}
	if uint32(aE) <= 1016070143 {
		q = base.F64_div(float64(1), d)
		goto b
	}
	aS = base.F64_floor(d)
	if base.F64_ne(d, aS) != 0 {
		goto m
	}
	if aM < 0 {
		q = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	if base.F64_le(d, float64(23)) == 0 {
		goto m
	}
	cj = *(*float64)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(d)<<3)+uint32(_consts[99])))
	q = cj
b:
	bu = q
	goto W
m:
	if 1080492032 <= uint32(aE) {
		goto aJ
	}
	c = base.F64_abs(d)
	aV = float64(5.52468004077673)
	x = base.F64_add(c, aV)
	aW = float64(-5.52468004077673)
	if base.F64_lt(c, float64(8)) == 0 {
		goto aK
	}
	a1 = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(c, float64(66)), c), float64(1925)), c), float64(32670)), c), float64(357423)), c), float64(2.637558e+06)), c), float64(1.3339535e+07)), c), float64(4.599573e+07)), c), float64(1.05258076e+08)), c), float64(1.50917976e+08)), c), float64(1.2054384e+08)), c), float64(3.99168e+07)), c), float64(0))
	a2 = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(c, float64(2.5066282746310002)), float64(210.82427775157936)), c), float64(8071.672002365816)), c), float64(186056.26539522348)), c), float64(2.8763706289353725e+06)), c), float64(3.1426415585400194e+07)), c), float64(2.4887455786205417e+08)), c), float64(1.4397204073117216e+09)), c), float64(6.039542586352028e+09)), c), float64(1.792103442603721e+10)), c), float64(3.571195923735567e+10)), c), float64(4.29198036426491e+10)), c), float64(2.353137688041076e+10))
aL:
	if base.F64_gt(c, aV) != 0 {
		goto aM
	}
	ak = base.F64_sub(base.F64_add(x, aW), c)
aN:
	a3 = base.F64_add(c, float64(-0.5))
	G = base.F64_neg(x)
	aN = base.I64_reinterpret_f64(G)
	B = base.I32_wrap_i64(int64(uint64(aN)>>52)) & 2047
	if uint32(B-969) < 63 {
		goto aO
	}
	if uint32(B) < 969 {
		goto aP
	}
	if uint32(B) < 1033 {
		bY = 0
		goto n
	}
	if aN == -4503599627370496 {
		goto aQ
	}
	if B == 2047 {
		goto aR
	}
	if aN < 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	cn = Fn9678(m, 0)
	a = m.M
	b = m.StepsLeft
	p = cn
c:
	be = base.F64_mul(p, base.F64_div(a2, a1))
	if base.F64_lt(d, float64(0)) != 0 {
		goto aT
	}
	ao = be
	br = ak
	bs = a3
aU:
	m.StepsLeft = b - 1
	bt = Fn9692(m, x, base.F64_mul(bs, float64(0.5)))
	a = m.M
	b = m.StepsLeft
	q = base.F64_mul(bt, base.F64_mul(bt, base.F64_add(ao, base.F64_div(base.F64_mul(base.F64_mul(br, float64(6.02468004077673)), ao), x))))
	goto b
aJ:
	aT = float64(0.5)
	if base.F64_eq(base.F64_floor(base.F64_mul(d, aT)), base.F64_mul(aS, aT)) != 0 {
		goto aV
	}
	aU = math.Float64frombits(uint64(0x8000000000000000))
aW:
	if aM < 0 {
		q = aU
		goto b
	}
	q = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
aV:
	aU = float64(0)
	goto aW
aK:
	aX = C
	aY = C
	aa = -104
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[84])))
	aZ = base.F64_add(base.F64_div(aX, c), ck)
	cl = *(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[85])))
	a0 = base.F64_add(base.F64_div(aY, c), cl)
	bX = aa + 8
	if bX != 0 {
		aX = aZ
		aY = a0
		aa = bX
		goto aX
	}
	a1 = aZ
	a2 = a0
	goto aL
aM:
	ak = base.F64_add(base.F64_sub(x, c), aW)
	goto aN
n:
	co = *(*float64)(unsafe.Add(a, _consts[86]))
	a4 = *(*float64)(unsafe.Add(a, _consts[87]))
	a5 = base.F64_add(base.F64_mul(G, co), a4)
	a6 = base.F64_sub(a5, a4)
	cp = *(*float64)(unsafe.Add(a, _consts[88]))
	cq = *(*float64)(unsafe.Add(a, _consts[89]))
	y = base.F64_add(base.F64_mul(a6, cp), base.F64_add(base.F64_mul(a6, cq), G))
	al = base.F64_mul(y, y)
	cr = *(*float64)(unsafe.Add(a, _consts[90]))
	cs = *(*float64)(unsafe.Add(a, _consts[91]))
	ct = *(*float64)(unsafe.Add(a, _consts[92]))
	cu = *(*float64)(unsafe.Add(a, _consts[93]))
	aO = base.I64_reinterpret_f64(a5)
	bZ = base.I32_wrap_i64(aO) << 4 & 2032
	cv = *(*float64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94])))
	am = base.F64_add(base.F64_mul(base.F64_mul(al, al), base.F64_add(base.F64_mul(y, cr), cs)), base.F64_add(base.F64_mul(al, base.F64_add(base.F64_mul(y, ct), cu)), base.F64_add(cv, y)))
	e9 = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[95])))
	aP = e9 + aO<<45
	if bY == 0 {
		goto aY
	}
	bd = base.F64_reinterpret_i64(aP)
	p = base.F64_add(base.F64_mul(bd, am), bd)
	goto c
aO:
	bY = B
	goto n
aP:
	p = float64(1)
	goto c
aQ:
	p = float64(0)
	goto c
aR:
	p = base.F64_add(G, float64(1))
	goto c
aS:
	m.StepsLeft = b - 1
	cm = Fn9677(m, 0)
	a = m.M
	b = m.StepsLeft
	p = cm
	goto c
aY:
	if aO&2147483648 == 0 {
		goto aZ
	}
	an = base.F64_reinterpret_i64(aP + 4602678819172646912)
	a8 = base.F64_mul(an, am)
	z = base.F64_add(a8, an)
	if base.F64_lt(z, float64(1)) != 0 {
		goto a0
	}
	bb = z
a1:
	bc = base.F64_mul(bb, float64(2.2250738585072014e-308))
a2:
	p = bc
	goto c
aZ:
	a7 = base.F64_reinterpret_i64(aP - 4544132024016830464)
	bc = base.F64_mul(base.F64_add(base.F64_mul(a7, am), a7), float64(5.486124068793689e+303))
	goto a2
a0:
	a9 = float64(1)
	ba = base.F64_add(z, a9)
	bb = base.F64_add(base.F64_add(ba, base.F64_add(base.F64_add(a8, base.F64_sub(an, z)), base.F64_add(z, base.F64_sub(a9, ba)))), float64(-1))
	goto a1
aT:
	bf = float64(0.5)
	bg = base.F64_mul(c, bf)
	bh = base.F64_sub(bg, base.F64_floor(bg))
	bi = base.F64_add(bh, bh)
	b0 = 1
	b1 = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_mul(bi, float64(4)))+b0, int32(2))
	f = base.F64_mul(base.F64_sub(bi, base.F64_mul(base.F64_convert_i32_s(b1), bf)), float64(3.141592653589793))
	switch b1 - b0 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	}
	j = base.F64_mul(f, f)
	I = base.F64_add(base.F64_mul(base.F64_mul(f, j), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(base.F64_mul(j, base.F64_mul(j, j)), base.F64_add(base.F64_mul(j, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), f)
h:
	ao = base.F64_div(float64(-3.141592653589793), base.F64_mul(be, base.F64_mul(c, I)))
	br = base.F64_neg(ak)
	bs = base.F64_neg(a3)
	goto aU
a5:
	bn = float64(1)
	i = base.F64_mul(f, f)
	bo = base.F64_mul(i, float64(0.5))
	bp = base.F64_sub(bn, bo)
	bq = base.F64_mul(i, i)
	I = base.F64_neg(base.F64_add(bp, base.F64_add(base.F64_sub(base.F64_sub(bn, bp), bo), base.F64_sub(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(bq, bq), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(f, float64(0))))))
	goto h
a4:
	H = base.F64_neg(f)
	k = base.F64_mul(H, H)
	I = base.F64_add(base.F64_mul(base.F64_mul(H, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(base.F64_mul(k, base.F64_mul(k, k)), base.F64_add(base.F64_mul(k, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), H)
	goto h
a3:
	bj = float64(1)
	h = base.F64_mul(f, f)
	bk = base.F64_mul(h, float64(0.5))
	bl = base.F64_sub(bj, bk)
	bm = base.F64_mul(h, h)
	I = base.F64_add(bl, base.F64_add(base.F64_sub(base.F64_sub(bj, bl), bk), base.F64_sub(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(bm, bm), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(f, float64(0)))))
	goto h
Y:
	ab = 0
	ej = m.G1
	if ej == 2 {
		goto a6
	}
	aq = J
	b2 = ab
	b3 = ab
	b4 = ab
a7:
	er = m.G1
	if er == 2 {
		goto a8
	}
	aG = ab
a9:
	ey = m.G1
	if ey == 0 {
		goto ba
	}
	ad = b2
	ae = b3
	aI = b4
bb:
	eB = m.G1
	b6 = 0
	if base.B2i32(eB == b6)|base.B2i32(aG == b6) != 0 {
		goto bc
	}
	o = ad
bd:
	eE = m.G1
	if eE == 0 {
		goto be
	}
	aJ = ae
bf:
	eF = m.G1
	if eF == 0 {
		goto bg
	}
bh:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(aG == 1) != 0 {
		goto bi
	}
f:
	eJ = m.G1
	if eJ == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eT = m.G1
	if eT == 1 {
		v = aF
		t = J
		u = ap
		w = 4
		goto a
	}
	aK = cb
	goto Z
a6:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 20
	en = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(en)))
	cw = *(*float64)(unsafe.Add(a, uint32(ac)))
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aq = cw
	b2 = eq
	b3 = eo
	b4 = ep
	goto a7
p:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = ca
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*float64)(unsafe.Add(a, uint32(af))) = aq
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aI
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 20
	cb = 0
	goto o
a8:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aG = ex
	goto a9
ba:
	ez = m.G0
	aH = ez - 16
	m.G0 = aH
	b5 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = b5
	eA = *(*int32)(unsafe.Add(a, _consts[97]))
	ad = b5
	ae = eA
	aI = aH
	goto bb
bc:
	m.StepsLeft = b - 1
	eC = Fn4356(m, ad, ae, 4, 20)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		b8 = ad
		b9 = ae
		ca = 0
		goto p
	}
	o = eC
	goto bd
be:
	*(*float64)(unsafe.Add(a, uint32(o+12))) = aq
	aJ = base.B2i32(o == 0)
	goto bf
bg:
	if aJ != 0 {
		goto f
	}
	if o&3 != 0 {
		goto f
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if eG&8 != 0 {
		goto f
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn8322(m, o)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eI = m.G1
	if eI == b7 {
		b8 = o
		b9 = aJ
		ca = b7
		goto p
	}
	goto f
bj:
	m.G0 = aI + 16
	cb = o
	goto o
aa:
	m.StepsLeft = b
	return aK
ac:
	eW = *(*int32)(unsafe.Add(a, _consts[96]))
	aL = eW
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3887(m, aL, 16908565, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		v = aL
		t = bv
		u = bw
		w = 5
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, da, db, dc, dd, de, L, df, dg, dh, di, dj, dk, d, z, w int32
	var bO, bP, bQ, dl, dm, dn, do, dp, dq, dr, e, ds, bR, a1, A, p int32
	var dt, al, du, bS, bT, bU, a2, dv, bV, dw, dx, a3, dy, Y, dz, bW int32
	var dA, bX, dB, N, dC, dD, dE, dF, bY, Z, dG, am, dH, an, dI, dJ int32
	var dK, O, dL, P, ao, dM, dN, bZ, ap, b0, B, x, a4, a5, a6, dO int32
	var b1, b2, dP, b3, dQ, a7, a8, aq, dR, ar, b4, b5, b6, as, a9, ba int32
	var bb, bc, bd, dS, be, dT, dU, dV, dW, dX, bf, dY, dZ, d0, aa, b7 int32
	var b8, d1, d2, d3, d4, d5, d6, d7, b9, d8, ca, d9, at, au, ea, cb int32
	var bg, eb, ec, C, ed, bh, cc, ee, cd, ce, ef, eg, eh, ei, ej, ek int32
	var bi, el, em, en, cf, eo, bj, ep, f, c, q, av, bk, ab, eq, er int32
	var cg, ch, ci, es, bl, bm, bn, Q, ac, et, cj, aw, eu, ck, cl, cm int32
	var bo, ev, ew, ex, ey, ez, eA, cn, eB, eC, ax, bp, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, co, eL, eM, cp, eN, eO, eP, eQ, eR, eS, eT, cq int32
	var eU, eV, eW, cr, eX, bq, eY, ad, eZ, e0, e1, cs, D, e2, e3, e4 int32
	var R, e5, br, e6, e7, e8, e9, fa, ay, fb, fc, fd, fe, S, E, ct int32
	var cu, ff, fg, fh, fi, fj, fk, fl, ae, fm, fn, cv, r, az, fo, cw int32
	var fp, cx, fq, fr, bs, fs, t, ft, af, fu, fv, fw, fx, cy, fy, bt int32
	var fz, ag, fA, aA, aB, fB, fC, fD, fE, fF, aC, fG, cz, fH, fI, cA int32
	var bu, fJ, aD, aE, aF, aG, fK, fL, fM, fN, fO, fP, aH, fQ, fR, fS int32
	var cB, fT, o, fU, fV, fW, F, fX, T, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, bv, f6, f7, f8, U, cC, ah, f9, ga, gb, gc, gd, ge, gf, aI int32
	var gg, cD, gh, aJ, cE, gi, cF, gj, gk, bw, gl, u, gm, aK, gn, gp int32
	var gq, gr, gs, gt, gu, gv, cG, gw, gx, aL, bx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, cH, gG, gH, cI, gI, gJ, gK, gL, gM, gN, gO, cJ, gP int32
	var gQ, gR, cK, cL, gS, by, gT, V, gU, gV, gW, cM, y, gX, cN, cO int32
	var gY, gZ, cP, g0, bz, bA, bB, bC, g1, g2, g3, g4, g5, g6, bD, g7 int32
	var g8, g9, bE, ha, aM, hb, aN, hc, hd, he, hf, hg, hh, hi, hj, G int32
	var hk, hl, hm, hn, ho, hp, hq, cQ, hr, cR, hs, bF, ht, cS, cT, hu int32
	var hv, hw, hx, hy, hz, hA, cU, hB, hC, hD, hE, hF, bG, hG, aO, hH int32
	var aP, hI, hJ, hK, hL, hM, hN, hO, hP, H, hQ, hR, hS, hT, hU, hV int32
	var hW, cV, hX, cW, hY, bH, hZ, cX, cY, h0, h1, h2, h3, h4, h5, h6 int32
	var cZ, h7, h8, h9, ia, ib, bI, ic, bJ, id, aQ, ie, bK, ig, ih, ii int32
	var ij, ik, aR, il, im, in, io, W, I, c0, c1, ip, iq, ir, is, it int32
	var iu, iv, ai, iw, ix, c2, s, aS, iy, c3, iz, c4, iA, iB, bL, iC int32
	var v, iD, aj, iE, iF, iG, iH, c5, iI, bM, iJ, ak, iK, aT, aU, iL int32
	var iM, iN, iO, iP, aV, iQ, c6, iR, iS, c7, bN, iT, aW, aX, aY, aZ int32
	var iU, iV, iW, iX, iY, iZ, a0, i0, i1, i2, c8, i3, c9, J, i4, g int32
	var h, i, j, k, l, n, i5, i6, i7, i8, i9, ja, X, jb, jc, jd int32
	K = 0
	da = m.G1
	if da == 2 {
		goto E
	}
	d = l0
	z = l1
	w = l2
	bO = K
	bP = K
	bQ = K
F:
	dl = m.G1
	if dl == 2 {
		goto G
	}
	e = K
H:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	a1 = bO
	A = bP
	p = bQ
J:
	dt = m.G1
	if dt == 0 {
		goto K
	}
	al = a1
L:
	du = m.G1
	if du == 0 {
		goto M
	}
	a2 = al
N:
	dv = m.G1
	bV = 0
	if base.B2i32(dv == bV)|base.B2i32(e == bV) != 0 {
		goto O
	}
	a3 = a2
P:
	dy = m.G1
	if dy == 0 {
		Z = a3
		goto e
	}
	Y = a3
f:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	N = Y
R:
	dC = m.G1
	if base.B2i32(dC == 0)&(N&1) != 0 {
		goto S
	}
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	bY = N
U:
	Z = bY
e:
	dG = m.G1
	if dG == 0 {
		goto V
	}
	am = Z
W:
	dH = m.G1
	if dH == 0 {
		goto X
	}
	an = z
Y:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	O = an
aa:
	dL = m.G1
	if dL == 0 {
		goto ab
	}
	P = am
	ao = A
ac:
	dM = m.G1
	if dM == 0 {
		goto ad
	}
	as = d
	a9 = O
	ba = w
	bb = P
	bc = ao
	bd = p
ae:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
	bj = as
ag:
	ep = m.G1
	if ep == 0 {
		goto ah
	}
	f = bj
	c = a9
	q = ba
	av = bb
	bk = bc
	ab = bd
r:
	eq = m.G1
	if eq == 0 {
		goto ai
	}
	bn = av
	Q = bk
	ac = ab
aj:
	et = m.G1
	if et == 0 {
		goto ak
	}
	aw = bn
al:
	eu = m.G1
	if eu == 0 {
		goto am
	}
	bo = aw
an:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 5) != 0 {
		goto ao
	}
	bq = bo
ap:
	eY = m.G1
	if eY == 0 {
		D = bq
		goto s
	}
	ad = bq
g:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 6) != 0 {
		goto aq
	}
	cs = ad
ar:
	D = cs
s:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	R = ac
at:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
	o = Q
av:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
	F = D
ax:
	fX = m.G1
	if fX != 0 {
		goto ay
	}
	T = base.B2i32(1 < F)
az:
	fY = m.G1
	if fY == 0 {
		goto aA
	}
aB:
	fZ = m.G1
	if fZ == 0 {
		goto aC
	}
aD:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 10) != 0 {
		goto aE
	}
	aM = f
aF:
	hb = m.G1
	if hb == 0 {
		goto aG
	}
	aN = aM
aH:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
	aO = aN
aJ:
	hH = m.G1
	if hH == 0 {
		goto aK
	}
	aP = aO
aL:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(e == 12) != 0 {
		goto aM
	}
	bJ = aP
aN:
	id = m.G1
	if id|bJ == 0 {
		J = o
		goto b
	}
	aQ = bJ
h:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 13) != 0 {
		goto aO
	}
	c9 = o
aP:
	J = c9
b:
	i4 = m.G1
	if i4 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 24
	de = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	di = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d = df
	z = dk
	w = dg
	bO = dh
	bP = di
	bQ = dj
	goto F
a:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = n
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = l
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 24
	m.StepsLeft = b
	return 0
G:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	e = dr
	goto H
I:
	bR = 1
	a1 = 4
	A = bR
	p = d & bR
	goto J
K:
	if p != 0 {
		Z = a1
		goto e
	}
	al = base.B2i32(d == 0)
	goto L
M:
	if al != 0 {
		Y = al
		goto f
	}
	bS = d & 2
	if bS != 0 {
		Y = bS
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = base.B2i32(bT&31 != 10)
	if bT&31 != 10 {
		Y = bU
		goto f
	}
	a2 = bU
	goto N
O:
	m.StepsLeft = b - 1
	dw = Fn3236(m, d)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = d
		h = z
		i = w
		j = a2
		k = A
		l = p
		n = 0
		goto a
	}
	a3 = dw
	goto P
Q:
	bW = 0
	m.StepsLeft = b - 1
	dA = Fn8516(m, d, 3121, bW, bW)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dB = m.G1
	if dB == bX {
		g = d
		h = z
		i = w
		j = Y
		k = A
		l = p
		n = bX
		goto a
	}
	N = dA
	goto R
S:
	Z = N >> 1
	goto e
T:
	m.StepsLeft = b - 1
	dE = Fn5792(m, N)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		g = d
		h = z
		i = w
		j = N
		k = A
		l = p
		n = 2
		goto a
	}
	bY = dE
	goto U
V:
	am = base.F64_lt(base.F64_convert_i32_s(Z), base.F64_add(base.F64_mul(base.F64_convert_i32_s(z), float64(-0.415241)), float64(-0.125)))
	goto W
X:
	if am != 0 {
		J = A
		goto b
	}
	an = 0 - z
	goto Y
Z:
	m.StepsLeft = b - 1
	dJ = Fn5800(m, 10, an)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = d
		h = an
		i = w
		j = am
		k = A
		l = p
		n = 3
		goto a
	}
	O = dJ
	goto aa
ab:
	P = O & 1
	ao = base.B2i32(p == 0)
	goto ac
ad:
	if ao != 0 {
		f = d
		c = O
		q = w
		av = P
		bk = ao
		ab = p
		goto r
	}
	dN = base.B2i32(P == 0)
	if P == 0 {
		f = d
		c = O
		q = w
		av = P
		bk = dN
		ab = p
		goto r
	}
	bZ = 1
	ap = d >> (uint(bZ) % 32)
	b0 = d >> 31
	B = ap ^ b0 - b0
	x = O >> (uint(bZ) % 32)
	a4 = base.I32_div_s(x, int32(2))
	switch w {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	b3 = a4 + B - 1
	dQ = base.I32_rem_s(b3, x)
	a7 = B
	a8 = p
	aq = b3 - dQ
t:
	dR = base.B2i32(ap < 0)
	if ap < 0 {
		goto aT
	}
	ar = aq
aU:
	b4 = 0
	b5 = base.B2i32(ar+1073741824 < b4)
	if b5 == b4 {
		goto aV
	}
	as = ar
	a9 = b5
	ba = dR
	bb = a7
	bc = ap
	bd = a8
	goto ae
aR:
	b2 = a4 + B
	dP = base.I32_rem_s(b2, x)
	a7 = B
	a8 = p
	aq = b2 - dP
	goto t
aS:
	a5 = base.I32_div_s(a4+B, x)
	a6 = x * a5
	dO = base.B2i32((a6-B)<<1 == x)
	if (a6-B)<<1 == x {
		goto aW
	}
	b1 = a5
aX:
	a7 = dO
	a8 = a6
	aq = b1 * x
	goto t
aW:
	b1 = a5 & -2
	goto aX
aT:
	ar = 0 - aq
	goto aU
aV:
	b6 = 1
	m.StepsLeft = b
	return ar<<(uint(b6)%32) | b6
af:
	be = 0
	dT = m.G1
	if dT == 2 {
		goto aY
	}
	aa = as
	b7 = be
	b8 = be
aZ:
	d1 = m.G1
	if d1 == 2 {
		goto a0
	}
	b9 = be
a1:
	d8 = m.G1
	if d8 == 0 {
		goto a2
	}
	at = b7
	au = b8
a3:
	ea = m.G1
	cb = 0
	if base.B2i32(ea == cb)|base.B2i32(b9 == cb) != 0 {
		goto a4
	}
	C = at
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eo = m.G1
	if eo == 1 {
		g = as
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = 4
		goto a
	}
	bj = cf
	goto ag
aY:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 12
	dX = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(bf)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	aa = dY
	b7 = dZ
	b8 = d0
	goto aZ
a7:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aa
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = au
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	cf = 0
	goto u
a0:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	b9 = d7
	goto a1
a2:
	ca = aa >> 31
	d9 = *(*int32)(unsafe.Add(a, _consts[78]))
	at = d9
	au = ca ^ aa - ca
	goto a3
a4:
	bg = 1
	m.StepsLeft = b - 1
	eb = Fn3147(m, at, bg, bg)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bg {
		goto a7
	}
	C = eb
	goto a5
a6:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if bh&16384 != 0 {
		goto a8
	}
	ee = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = au
	cd = bh
	ce = 1
a9:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = ce
	if aa < 0 {
		goto ba
	}
bb:
	cf = C
	goto u
a8:
	cc = bh&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	cd = cc
	ce = au
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(C))) = cd & -8193
	goto bb
ah:
	m.StepsLeft = b
	return bj
ai:
	er = base.B2i32(c == 0)
	if c == 0 {
		bl = er
		bm = ab
		goto v
	}
	cg = c & 3
	if cg != 0 {
		bl = cg
		bm = ab
		goto v
	}
	ch = 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	es = base.B2i32(ci&31 == 4)
	if ci&31 == 4 {
		J = ch
		goto b
	}
	bl = ch
	bm = es
v:
	bn = base.B2i32(av == 0)
	Q = bl
	ac = bm
	goto aj
ak:
	if bn != 0 {
		aw = base.B2i32(c == 0)
		goto al
	}
	cj = 1
	D = c>>(uint(cj)%32) | cj
	goto s
am:
	if aw != 0 {
		ad = aw
		goto g
	}
	ck = c & 2
	if ck != 0 {
		ad = ck
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = base.B2i32(cl&31 != 10)
	if cl&31 != 10 {
		ad = cm
		goto g
	}
	bo = cm
	goto an
ao:
	ew = m.G1
	if ew == 2 {
		goto bc
	}
	ax = c
	bp = 5
bd:
	eD = m.G1
	eE = m.G1
	if eE == 2 {
		goto be
	}
	co = 0
bf:
	if base.B2i32(eD == 0)|base.B2i32(co == 0) != 0 {
		goto bg
	}
	cp = ax
bh:
	eN = m.G1
	if eN == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eX = m.G1
	if eX == 1 {
		g = f
		h = c
		i = q
		j = bo
		k = Q
		l = ac
		n = 5
		goto a
	}
	bq = cr
	goto ap
bc:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(cn)))
	eC = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ax = eB
	bp = eC
	goto bd
bj:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ax
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bp
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 8
	cr = 0
	goto w
be:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	co = eK
	goto bf
bg:
	m.StepsLeft = b - 1
	eL = Fn3214(m, ax, bp, 3697)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto bj
	}
	cp = eL
	goto bh
bi:
	cr = cp
	goto w
aq:
	m.StepsLeft = b - 1
	e0 = Fn5834(m, c, 5)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		g = f
		h = c
		i = q
		j = ad
		k = Q
		l = ac
		n = 6
		goto a
	}
	cs = e0
	goto ar
as:
	m.StepsLeft = b - 1
	e3 = Fn5807(m, f, c)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		g = f
		h = c
		i = q
		j = D
		k = Q
		l = ac
		n = 7
		goto a
	}
	R = e3
	goto at
au:
	br = 0
	e6 = m.G1
	if e6 == 2 {
		goto bk
	}
	S = f
	E = R
	ct = br
	cu = br
bl:
	ff = m.G1
	if ff == 2 {
		goto bm
	}
	ae = br
bn:
	fm = m.G1
	if fm == 0 {
		goto bo
	}
	r = ct
	az = cu
bp:
	fo = m.G1
	if az != 0 {
		goto bq
	}
	cw = 1
br:
	if cw != 0 {
		goto bs
	}
	t = S
bt:
	ft = m.G1
	if ft != 0 {
		goto bu
	}
	af = base.B2i32(t == 0)
bv:
	fu = m.G1
	if fu == 0 {
		goto bw
	}
bx:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(ae == 1) != 0 {
		goto by
	}
	bt = t
bz:
	fz = m.G1
	if fz == 0 {
		bu = bt
		goto x
	}
	ag = bt
i:
	fA = m.G1
	if fA == 0 {
		goto bA
	}
	aA = ag
	aB = E
bB:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(ae == 2) != 0 {
		goto bC
	}
bD:
	fD = m.G1
	if fD == 0 {
		goto bE
	}
	aC = aA
bF:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(ae == 3) != 0 {
		goto bG
	}
	cA = aC
bH:
	bu = cA
x:
	fJ = m.G1
	if fJ == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fT = m.G1
	if fT == 1 {
		g = f
		h = c
		i = q
		j = D
		k = Q
		l = R
		n = 8
		goto a
	}
	o = cB
	goto av
bk:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 16
	fa = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(ay)))
	fc = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	S = fb
	E = fe
	ct = fc
	cu = fd
	goto bl
c:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = aG
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aF
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	cB = 0
	goto y
bm:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	ae = fl
	goto bn
bo:
	fn = m.G0
	cv = fn - 16
	m.G0 = cv
	r = cv
	az = base.B2i32(S&1 == 0)
	goto bp
bq:
	cw = fo
	goto br
bs:
	fp = m.G1
	cx = 0
	if base.B2i32(fp == cx)|base.B2i32(ae == cx) != 0 {
		goto bJ
	}
	bs = S
bK:
	fs = m.G1
	if fs == 0 {
		bu = bs
		goto x
	}
	t = bs
	goto bt
bJ:
	m.StepsLeft = b - 1
	fq = Fn5810(m, S, E)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		aD = S
		aE = E
		aF = az
		aG = 0
		goto c
	}
	bs = fq
	goto bK
bu:
	af = az
	goto bv
bw:
	if af != 0 {
		ag = t
		goto i
	}
	if t&2 != 0 {
		ag = t
		goto i
	}
	fv = *(*int32)(unsafe.Add(a, uint32(t)))
	if fv&31 != 10 {
		ag = t
		goto i
	}
	goto bx
by:
	m.StepsLeft = b - 1
	fx = Fn3209(m, t, E)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fy = m.G1
	if fy == cy {
		aD = t
		aE = E
		aF = af
		aG = cy
		goto c
	}
	bt = fx
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	aA = r + 12
	aB = r + 8
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5774(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		aD = aA
		aE = aB
		aF = af
		aG = 2
		goto c
	}
	goto bD
bE:
	fE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = fF
	goto bF
bG:
	cz = 1
	m.StepsLeft = b - 1
	fH = Fn8516(m, aC, 45, cz, r)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == cz {
		aD = aC
		aE = aB
		aF = af
		aG = 3
		goto c
	}
	cA = fH
	goto bH
bI:
	m.G0 = r + 16
	cB = bu
	goto y
aw:
	m.StepsLeft = b - 1
	fV = Fn5845(m, R, D)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		g = f
		h = c
		i = q
		j = D
		k = o
		l = R
		n = 9
		goto a
	}
	F = fV
	goto ax
ay:
	T = R
	goto az
aA:
	if T != 0 {
		aQ = f
		goto h
	}
	if F != 1 {
		J = o
		goto b
	}
	goto aB
aC:
	switch q {
	case 0:
		aN = f
		goto aH
	case 1:
	default:
		aP = f
		goto aL
	}
	goto aD
aE:
	f1 = m.G1
	if f1 == 2 {
		goto bL
	}
	U = o
	cC = K
	ah = c
bM:
	f9 = m.G1
	if f9 == 2 {
		goto bN
	}
	aI = K
bO:
	gg = m.G1
	cD = 1
	gh = m.G1
	if gh != 0 {
		goto bP
	}
	aJ = base.B2i32(U&cD == 0)
bQ:
	if aJ != 0 {
		goto bR
	}
	cE = cD
bS:
	if cE != 0 {
		goto bT
	}
	u = U
bU:
	gm = m.G1
	if gm != 0 {
		goto bV
	}
	aK = base.B2i32(u == 0)
bW:
	gn = m.G1
	if gn == 0 {
		goto bX
	}
bY:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(aI == 1) != 0 {
		goto bZ
	}
	by = u
b0:
	gT = m.G1
	if gT == 0 {
		y = by
		goto z
	}
	V = by
j:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(aI == 2) != 0 {
		goto b1
	}
	cM = V
b2:
	y = cM
z:
	gX = m.G1
	if gX == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ha = m.G1
	if ha == 1 {
		g = f
		h = c
		i = q
		j = F
		k = o
		l = T
		n = 10
		goto a
	}
	aM = bE
	goto aF
bL:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 12
	f5 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	U = f6
	cC = f7
	ah = f8
	goto bM
l:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = bC
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bB
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 12
	bE = 0
	goto k
bN:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	aI = gf
	goto bO
bP:
	aJ = cC
	goto bQ
bR:
	cE = gg
	goto bS
bT:
	gi = m.G1
	cF = 0
	if base.B2i32(gi == cF)|base.B2i32(aI == cF) != 0 {
		goto b4
	}
	bw = U
b5:
	gl = m.G1
	if gl == 0 {
		y = bw
		goto z
	}
	u = bw
	goto bU
b4:
	m.StepsLeft = b - 1
	gj = Fn5803(m, U, ah, 3697)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		bA = U
		bB = aJ
		bC = 0
		goto l
	}
	bw = gj
	goto b5
bV:
	aK = aJ
	goto bW
bX:
	if aK != 0 {
		V = u
		goto j
	}
	if u&2 != 0 {
		V = u
		goto j
	}
	gp = *(*int32)(unsafe.Add(a, uint32(u)))
	if gp&31 != 10 {
		V = u
		goto j
	}
	goto bY
bZ:
	gr = m.G1
	if gr == 2 {
		goto b6
	}
	aL = u
	bx = ah
b7:
	gy = m.G1
	gz = m.G1
	if gz == 2 {
		goto b8
	}
	cH = 0
b9:
	if base.B2i32(gy == 0)|base.B2i32(cH == 0) != 0 {
		goto ca
	}
	cI = aL
cb:
	gI = m.G1
	if gI == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cL = 1
	gS = m.G1
	if gS == cL {
		bA = u
		bB = aK
		bC = cL
		goto l
	}
	by = cK
	goto b0
b6:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cG)))
	gx = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aL = gw
	bx = gx
	goto b7
cd:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aL
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = bx
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	cK = 0
	goto A
b8:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cH = gF
	goto b9
ca:
	m.StepsLeft = b - 1
	gG = Fn3214(m, aL, bx, 3697)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto cd
	}
	cI = gG
	goto cb
cc:
	cK = cI
	goto A
b1:
	m.StepsLeft = b - 1
	gV = Fn5834(m, V, ah)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bA = V
		bB = aK
		bC = 2
		goto l
	}
	cM = gV
	goto b2
b3:
	if y&1 != 0 {
		bE = y << 30 >> 31 & 6
		goto k
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if cO&16384 == cN {
		goto ce
	}
	if cO&16744448 == 0 {
		goto cf
	}
	cP = y + 12
cg:
	g0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	bz = (cN - g0&1) & 6
B:
	bE = bz
	goto k
ch:
	gZ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cP = gZ
	goto cg
ce:
	gY = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if gY != 0 {
		goto ch
	}
	bz = 0
	goto B
cf:
	bz = 0
	goto B
aG:
	if aM != 0 {
		aQ = aM
		goto h
	}
	J = o
	goto b
aI:
	hd = m.G1
	if hd == 2 {
		goto ci
	}
	G = aN
cj:
	hk = m.G1
	if hk == 2 {
		goto ck
	}
	cQ = 0
cl:
	hr = m.G1
	if hr == 0 {
		goto cm
	}
	bF = G
cn:
	ht = m.G1
	cS = 0
	if base.B2i32(ht == cS)|base.B2i32(cQ == cS) != 0 {
		goto co
	}
cp:
	hv = m.G1
	if hv == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hG = m.G1
	if hG == 1 {
		g = aN
		h = c
		i = q
		j = F
		k = o
		l = T
		n = 11
		goto a
	}
	aO = bG
	goto aJ
ci:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	G = hj
	goto cj
cr:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = cT
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	cU = 4
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + cU
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = bF
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + cU
	bG = 0
	goto m
ck:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	cQ = hq
	goto cl
cm:
	if G&1 != 0 {
		goto cs
	}
	if G == 0 {
		goto n
	}
	if G&2 != 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if cR&31 != 10 {
		goto n
	}
	bG = int32(uint32(cR&8192) >> 13)
	goto m
cs:
	bG = base.B2i32(1 < G)
	goto m
n:
	hs = *(*int32)(unsafe.Add(a, _consts[39]))
	bF = hs
	goto cn
co:
	cT = 0
	m.StepsLeft = b - 1
	Fn3887(m, bF, 16829144, cT)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto cr
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if aO != 0 {
		aQ = aO
		goto h
	}
	J = o
	goto b
aM:
	hJ = m.G1
	if hJ == 2 {
		goto ct
	}
	H = aP
cu:
	hQ = m.G1
	if hQ == 2 {
		goto cv
	}
	cV = 0
cw:
	hX = m.G1
	if hX == 0 {
		goto cx
	}
	bH = H
cy:
	hZ = m.G1
	cX = 0
	if base.B2i32(hZ == cX)|base.B2i32(cV == cX) != 0 {
		goto cz
	}
cA:
	h1 = m.G1
	if h1 == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ic = m.G1
	if ic == 1 {
		g = aP
		h = c
		i = q
		j = F
		k = o
		l = T
		n = 12
		goto a
	}
	bJ = bI
	goto aN
ct:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	H = hP
	goto cu
cC:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = cY
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	cZ = 4
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + cZ
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bH
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + cZ
	bI = 0
	goto o
cv:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	cV = hW
	goto cw
cx:
	if H&1 != 0 {
		goto cD
	}
	if H == 0 {
		goto p
	}
	if H&2 != 0 {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if cW&31 != 10 {
		goto p
	}
	bI = base.B2i32(cW&8192 == 0)
	goto o
cD:
	bI = int32(uint32(H) >> 31)
	goto o
p:
	hY = *(*int32)(unsafe.Add(a, _consts[39]))
	bH = hY
	goto cy
cz:
	cY = 0
	m.StepsLeft = b - 1
	Fn3887(m, bH, 16829144, cY)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		goto cC
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bK = 0
	ig = m.G1
	if ig == 2 {
		goto cE
	}
	W = o
	I = c
	c0 = bK
	c1 = bK
cF:
	ip = m.G1
	if ip == 2 {
		goto cG
	}
	ai = bK
cH:
	iw = m.G1
	if iw == 0 {
		goto cI
	}
	s = c0
	aS = c1
cJ:
	iy = m.G1
	if aS != 0 {
		goto cK
	}
	c3 = 1
cL:
	if c3 != 0 {
		goto cM
	}
	v = W
cN:
	iD = m.G1
	if iD != 0 {
		goto cO
	}
	aj = base.B2i32(v == 0)
cP:
	iE = m.G1
	if iE == 0 {
		goto cQ
	}
cR:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(ai == 1) != 0 {
		goto cS
	}
	bM = v
cT:
	iJ = m.G1
	if iJ == 0 {
		bN = bM
		goto C
	}
	ak = bM
q:
	iK = m.G1
	if iK == 0 {
		goto cU
	}
	aT = ak
	aU = I
cV:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(ai == 2) != 0 {
		goto cW
	}
cX:
	iN = m.G1
	if iN == 0 {
		goto cY
	}
	aV = aT
cZ:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(ai == 3) != 0 {
		goto c0
	}
	c7 = aV
c1:
	bN = c7
C:
	iT = m.G1
	if iT == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	i3 = m.G1
	if i3 == 1 {
		g = aQ
		h = c
		i = q
		j = F
		k = o
		l = T
		n = 13
		goto a
	}
	c9 = c8
	goto aP
cE:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 16
	ik = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	im = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	in = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	io = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	W = il
	I = io
	c0 = im
	c1 = in
	goto cF
d:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = aZ
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aY
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	c8 = 0
	goto D
cG:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	ai = iv
	goto cH
cI:
	ix = m.G0
	c2 = ix - 16
	m.G0 = c2
	s = c2
	aS = base.B2i32(W&1 == 0)
	goto cJ
cK:
	c3 = iy
	goto cL
cM:
	iz = m.G1
	c4 = 0
	if base.B2i32(iz == c4)|base.B2i32(ai == c4) != 0 {
		goto c3
	}
	bL = W
c4:
	iC = m.G1
	if iC == 0 {
		bN = bL
		goto C
	}
	v = bL
	goto cN
c3:
	m.StepsLeft = b - 1
	iA = Fn5809(m, W, I)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		aW = W
		aX = I
		aY = aS
		aZ = 0
		goto d
	}
	bL = iA
	goto c4
cO:
	aj = aS
	goto cP
cQ:
	if aj != 0 {
		ak = v
		goto q
	}
	if v&2 != 0 {
		ak = v
		goto q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(v)))
	if iF&31 != 10 {
		ak = v
		goto q
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	iH = Fn3204(m, v, I)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	iI = m.G1
	if iI == c5 {
		aW = v
		aX = I
		aY = aj
		aZ = c5
		goto d
	}
	bM = iH
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = I
	aT = s + 12
	aU = s + 8
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn5774(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		aW = aT
		aX = aU
		aY = aj
		aZ = 2
		goto d
	}
	goto cX
cY:
	iO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aV = iP
	goto cZ
c0:
	c6 = 1
	m.StepsLeft = b - 1
	iR = Fn8516(m, aV, 43, c6, s)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == c6 {
		aW = aV
		aX = aU
		aY = aj
		aZ = 3
		goto d
	}
	c7 = iR
	goto c1
c2:
	m.G0 = s + 16
	c8 = bN
	goto D
aQ:
	m.StepsLeft = b
	return J
}
func Fn6228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, fI, fJ, fK, fL, fM, Y, fN, fO, fP, fQ, fR, fS, fT, bJ, aK int32
	var do, bK, bL, dp, bM, fU, fV, fW, fX, fY, fZ, f0, bN, f1, f2, dq int32
	var aL, bO, f3, dr, d, j, ds, dt, f, e, c, du, f4, f5, dv, k int32
	var F, g, f6, dw, aM, dx, aN, aj, aO, f7, dy, f8, f9, aP, ga, gb int32
	var p, dz, dA, gc, dB, ar, as, gd, dC, ge, gf, dD, gg, aQ, gh, dE int32
	var dF, gi, aR, dG, gj, dH, dI, bP, dJ, gk, dK, dL, bQ, aS, bR, gl int32
	var dM, aT, dN, Z, aU, gm, gn, aV, gp, aW, gq, L, gr, gs, gt, gu int32
	var gv, G, gw, gx, gy, gz, gA, gB, gC, gD, gE, l, at, bS, aX, bT int32
	var dO, dP, dQ, bU, gF, gG, gH, gI, gJ, gK, gL, bV, gM, gN, dR, gO int32
	var gP, gQ, dS, dT, gR, gS, aY, aZ, bW, bX, gT, dU, gU, gV, dV, gW int32
	var dW, gX, gY, dX, gZ, g0, g1, a0, bY, bZ, b0, g2, g3, dY, g4, dZ int32
	var g5, d0, d1, d2, d3, d4, g6, g7, g8, g9, ha, hb, H, hc, hd, he int32
	var hf, hg, ak, hh, hi, a1, hj, hk, hl, aa, hm, b1, b2, b3, d5, d6 int32
	var d7, d8, b4, au, b5, hn, d9, b6, ea, b7, b8, ab, ho, a2, eb, ec int32
	var ed, N, ee, a3, ac, hp, ef, hq, hr, a4, hs, ht, hu, O, hv, b9 int32
	var ca, cb, cc, cd, ce, hw, av, eg, eh, a5, ad, hx, ei, a6, a7, hy int32
	var ej, ek, el, a8, cf, hz, P, hA, hB, hC, hD, hE, I, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, n, aw, cg, a9, ch, em, en, eo, ci, hO int32
	var hP, hQ, hR, hS, hT, hU, cj, hV, hW, ep, hX, hY, hZ, eq, er, h0 int32
	var h1, ba, bb, ck, cl, h2, es, h3, h4, et, h5, eu, h6, h7, ev, h8 int32
	var h9, ia, bc, cm, cn, co, ib, ic, ew, id, ex, ie, ey, ez, eA, eB int32
	var eC, ig, ih, ii, ij, ik, il, J, im, in, io, ip, iq, ax, eD, ir int32
	var eE, is, eF, eG, al, eH, bd, ae, it, iu, be, iv, iw, ix, am, iy int32
	var an, cp, cq, eI, eJ, cr, cs, ct, cu, iz, bf, eK, eL, bg, bh, iA int32
	var eM, iB, bi, cv, iC, eN, cw, cx, bj, iD, iE, bk, iF, iG, iH, bl int32
	var iI, cy, cz, cA, eO, eP, eQ, cB, cC, cD, iJ, iK, cE, cF, cG, cH int32
	var cI, iL, iM, ay, eR, cJ, Q, af, iN, bm, cK, eS, eT, az, bn, cL int32
	var iO, iP, iQ, ag, iR, eU, eV, iS, bo, eW, cM, eX, eY, iT, ao, cN int32
	var eZ, cO, cP, e0, e1, e2, cQ, bp, cR, bq, e3, iU, cS, iV, iW, aA int32
	var br, aB, e4, iX, cT, e5, iY, e6, e7, e8, iZ, bs, e9, i0, fa, cU int32
	var i1, aC, bt, ap, cV, cW, cX, i2, i3, aD, bu, aE, fb, i4, cY, fc int32
	var i5, fd, fe, i6, bv, ff, i7, fg, cZ, c0, i8, c1, i9, fh, fi, c2 int32
	var fj, fk, c3, bw, ja, fl, fm, jb, fn, c4, jc, fo, jd, c5, c6, je int32
	var aF, c7, c8, jf, c9, da, bx, db, dc, dd, de, df, jg, fp, R, K int32
	var S, T, U, V, W, X, jh, fq, q, r, s, t, u, v, o, w int32
	var ji, by, fr, fs, ft, dg, fu, bz, fv, jj, jk, jl, dh, bA, bB, jm int32
	var bC, jn, jo, jp, jq, jr, aG, js, jt, ju, jv, jw, bD, bE, bF, aH int32
	var fw, jx, jy, jz, jA, jB, jC, jD, di, jE, jF, fx, jG, jH, aq, fy int32
	var jI, jJ, fz, fA, jK, jL, dj, jM, jN, jO, dk, dl, dm, jP, dn, jQ int32
	var jR, jS, fB, fC, fD, fE, fF, jT, jU, jV, jW, jX, jY, aI, jZ, j0 int32
	var j1, j2, j3, bG, bH, aJ, bI, fG, j4, fH, h, i, j5, x, y, z int32
	var A, B, C, D, E, j6, j7, j8, j9, ka, kb, ah, kc, kd, ke int32
	_ = jQ
	ai = 0
	fI = m.G1
	if fI == 2 {
		goto z
	}
	bJ = l0
	aK = l1
	do = ai
	bK = ai
	bL = ai
	dp = ai
	bM = ai
A:
	fU = m.G1
	if fU == 2 {
		goto B
	}
	bN = ai
C:
	f1 = m.G1
	if f1 == 0 {
		goto D
	}
	aL = do
	bO = dp
E:
	f3 = m.G1
	if f3 == 0 {
		goto F
	}
	dr = bL
G:
	d = bJ
	j = aK
	ds = aL
	dt = bK
	f = dr
	e = bN
	c = bO
	du = bM
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = m.G1
	if f4 == 0 {
		goto I
	}
	k = ds
	F = dt
	g = du
J:
	f6 = m.G1
	if f6 == 0 {
		goto K
	}
	aN = j
	aj = k
	aO = F
L:
	f7 = m.G1
	dy = 0
	if base.B2i32(f7 == dy)|base.B2i32(e == dy) != 0 {
		goto M
	}
	aP = aN
N:
	ga = m.G1
	if ga == 0 {
		goto O
	}
	p = aP
	dz = aj
	dA = aO
P:
	gc = m.G1
	if gc == 0 {
		goto Q
	}
	ar = dz
	as = dA
R:
	gd = m.G1
	if as != 0 {
		goto S
	}
	dC = 1
T:
	if dC != 0 {
		goto U
	}
	dF = ar
V:
	gi = m.G1
	if gi == 0 {
		goto W
	}
	dH = dF
	dI = as
X:
	bP = dH
	dJ = dI
Y:
	gk = m.G1
	if gk == 0 {
		goto Z
	}
	bQ = bP
	aS = dJ
	bR = f
aa:
	gl = m.G1
	if aS != 0 {
		goto ab
	}
	dM = 1
ac:
	if dM != 0 {
		goto ad
	}
	d8 = bQ
	b4 = aS
	au = bR
	b5 = g
ae:
	hn = m.G1
	if hn == 0 {
		goto af
	}
	b6 = p
	ea = d8
	b7 = b4
	b8 = au
	ab = b5
ag:
	ho = m.G1
	if ho == 0 {
		goto ah
	}
	ec = b6
	ed = ea
ai:
	N = ec
	ee = ed
	a3 = b7
	ac = b8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = m.G1
	if hp == 0 {
		goto ak
	}
	a4 = ee
al:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(e == 4) != 0 {
		goto am
	}
	O = a4
an:
	hv = m.G1
	if hv == 0 {
		goto ao
	}
	cc = N
	cd = a3
	ce = ac
ap:
	hw = m.G1
	if hw == 0 {
		q = d
		r = cc
		s = O
		t = cd
		u = ce
		v = e
		o = c
		w = ab
		goto c
	}
	av = cc
	eg = O
	eh = cd
	a5 = ce
	ad = ab
aq:
	hx = m.G1
	if hx == 0 {
		goto ar
	}
	a6 = eg
	a7 = eh
as:
	hy = m.G1
	if hy == 0 {
		goto at
	}
	a8 = a6
	cf = a7
au:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 5) != 0 {
		goto av
	}
aw:
	iq = m.G1
	if iq == 0 {
		h = a8
		i = c
		goto a
	}
	ax = a8
	eD = cf
ax:
	ir = m.G1
	if ir == 0 {
		goto ay
	}
	eF = av
	eG = eD
az:
	al = eF
	eH = ax
	bd = eG
	ae = a5
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = m.G1
	if it == 0 {
		goto aB
	}
	be = eH
aC:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(e == 6) != 0 {
		goto aD
	}
	am = be
aE:
	iy = m.G1
	if iy == 0 {
		goto aF
	}
	cr = al
	cs = am
	ct = bd
	cu = ae
aG:
	iz = m.G1
	if iz == 0 {
		R = d
		K = cr
		S = cs
		T = ct
		U = cu
		V = e
		W = c
		X = ad
		goto d
	}
	bf = cr
	eK = cs
	eL = ct
	bg = cu
	bh = ad
aH:
	iA = m.G1
	if iA == 0 {
		goto aI
	}
	bi = eK
	cv = eL
aJ:
	iC = m.G1
	if bi != 0 {
		goto aK
	}
	eN = 1
aL:
	if eN != 0 {
		goto aM
	}
	cB = bf
	cC = bi
	cD = cv
aN:
	iJ = m.G1
	if iJ == 0 {
		goto aO
	}
	cE = cB
	cF = cC
	cG = cD
	cH = bg
	cI = bh
aP:
	iL = m.G1
	if iL == 0 {
		goto aQ
	}
	ay = cE
	eR = cF
	cJ = cG
	Q = cH
	af = cI
aR:
	iN = m.G1
	if iN == 0 {
		goto aS
	}
	az = ay
	bn = eR
	cL = cJ
aT:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 8) != 0 {
		goto aU
	}
	ag = bn
aV:
	iR = m.G1
	if iR == 0 {
		goto aW
	}
	bo = az
	eW = ag
	cM = cL
	eX = Q
	eY = af
aX:
	iT = m.G1
	if iT == 0 {
		goto aY
	}
	c9 = d
	da = bo
	bx = eW
	db = cM
	dc = eX
	dd = e
	de = c
	df = eY
j:
	jg = m.G1
	if jg != 0 {
		goto aZ
	}
	fp = bx
a0:
	R = c9
	K = fp
	S = bx
	T = db
	U = dc
	V = dd
	W = de
	X = df
d:
	jh = m.G1
	if K != 0 {
		goto a1
	}
	fq = 1
a2:
	if fq == 0 {
		d = R
		j = K
		ds = S
		dt = T
		f = U
		e = V
		c = W
		du = X
		goto H
	}
	q = R
	r = K
	s = S
	t = T
	u = U
	v = V
	o = W
	w = X
c:
	ji = m.G1
	if ji == 0 {
		goto a3
	}
	by = q
	fr = r
	fs = s
	ft = t
	dg = u
	fu = v
	bz = o
	fv = w
a4:
	jj = m.G1
	if jj == 0 {
		goto a5
	}
	dh = by
	bA = fr
	bB = fs
a6:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(fu == 9) != 0 {
		goto a7
	}
a8:
	j3 = m.G1
	if j3 == 0 {
		h = bB
		i = bz
		goto a
	}
	bG = bA
	bH = bB
	aJ = dg
	bI = bz
g:
	if aJ != 0 {
		goto a9
	}
	fG = bG
ba:
	j4 = m.G1
	if j4 != 0 {
		goto bb
	}
	fH = fG
bc:
	h = fH
	i = bI
a:
	j5 = m.G1
	if j5 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 28
	fM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bJ = fN
	aK = fT
	do = fO
	bK = fP
	bL = fQ
	dp = fR
	bM = fS
	goto A
b:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = E
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = D
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 28
	m.StepsLeft = b
	return 0
B:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bN = f0
	goto C
D:
	f2 = m.G0
	dq = f2 - 16
	m.G0 = dq
	aL = base.B2i32(aK == 0)
	bO = dq
	goto E
F:
	if aL != 0 {
		by = bJ
		fr = aK
		fs = aL
		ft = bK
		dg = bL
		fu = bN
		bz = bO
		fv = bM
		goto a4
	}
	dr = 0
	goto G
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)))
	dv = int32(uint32(f5)>>8) & 127
	k = 0
	F = dv
	g = dv - 1
	goto J
K:
	switch g {
	case 0:
		bf = j
		eK = k
		eL = F
		bg = f
		bh = g
		goto aH
	case 1, 2:
		ay = j
		eR = k
		cJ = F
		Q = f
		af = g
		goto aR
	case 3, 4:
		b6 = j
		ea = k
		b7 = F
		b8 = f
		ab = g
		goto ag
	case 5:
		av = j
		eg = k
		eh = F
		a5 = f
		ad = g
		goto aq
	default:
		h = k
		i = c
		goto a
	case 13, 14, 15, 16, 45:
		bG = j
		bH = k
		aJ = f
		bI = c
		goto g
	case 17:
		cE = j
		cF = k
		cG = F
		cH = f
		cI = g
		goto aP
	case 18:
		p = j
		dz = k
		dA = F
		goto P
	case 20:
	case 23, 24, 25:
		bo = j
		eW = k
		cM = F
		eX = f
		eY = g
		goto aX
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+24)))
	dx = base.B2i32(aM == 0)
	if aM == 0 {
		c9 = d
		da = aM
		bx = dw
		db = dx
		dc = f
		dd = e
		de = c
		df = g
		goto j
	}
	aN = aM
	aj = dw
	aO = dx
	goto L
M:
	m.StepsLeft = b - 1
	f8 = Fn6228(m, d, aN)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		x = d
		y = aN
		z = aj
		A = aO
		B = f
		C = c
		D = g
		E = 0
		goto b
	}
	aP = f8
	goto N
O:
	gb = base.B2i32(aP == 0)
	if aP == 0 {
		c9 = d
		da = gb
		bx = aj
		db = aO
		dc = f
		dd = e
		de = c
		df = g
		goto j
	}
	bG = aj
	bH = aj
	aJ = f
	bI = c
	goto g
Q:
	dB = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ar = dB
	as = base.B2i32(dB == 0)
	goto R
S:
	dC = gd
	goto T
U:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 1) != 0 {
		goto be
	}
	aQ = ar
bf:
	gh = m.G1
	if aQ != 0 {
		goto bg
	}
	dE = 1
bh:
	if dE == 0 {
		bP = aQ
		dJ = as
		goto Y
	}
	dF = aQ
	goto V
be:
	m.StepsLeft = b - 1
	gf = Fn6228(m, d, ar)
	a = m.M
	b = m.StepsLeft
	dD = 1
	gg = m.G1
	if gg == dD {
		x = d
		y = p
		z = ar
		A = as
		B = f
		C = c
		D = g
		E = dD
		goto b
	}
	aQ = gf
	goto bf
bg:
	dE = gh
	goto bh
W:
	aR = 0
	dG = *(*int32)(unsafe.Add(a, uint32(p+32)))
	gj = base.B2i32(dG == aR)
	if dG == aR {
		h = aR
		i = c
		goto a
	}
	dH = aR
	dI = gj
	goto X
Z:
	if f != 0 {
		goto bi
	}
	dK = bP
bj:
	dL = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bQ = dL
	aS = base.B2i32(dL == 0)
	bR = dK
	goto aa
bi:
	dK = f
	goto bj
ab:
	dM = gl
	goto ac
ad:
	aT = bQ
	dN = aS
	Z = bR
	aU = g
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto bl
	}
	aV = dN
bm:
	gp = m.G1
	if gp == 0 {
		goto bn
	}
	aW = aT
bo:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 2) != 0 {
		goto bp
	}
bq:
	hg = m.G1
	if hg == 0 {
		h = aW
		i = c
		goto a
	}
	ak = aW
br:
	hh = m.G1
	if hh == 0 {
		goto bs
	}
	a1 = aV
bt:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 3) != 0 {
		goto bu
	}
	aa = a1
bv:
	hm = m.G1
	if hm == 0 {
		goto bw
	}
	d5 = ak
	d6 = Z
	d7 = aU
bx:
	d8 = d5
	b4 = aa
	au = d6
	b5 = d7
	goto ae
bl:
	gn = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = base.B2i32(gn&32512 == 5120)
	goto bm
bn:
	if aV != 0 {
		ak = aT
		goto br
	}
	aW = 0
	goto bo
bp:
	L = 0
	gr = m.G1
	if gr == 2 {
		goto by
	}
	l = d
	at = L
	bS = 16883803
	aX = L
	bT = L
	dO = L
	dP = L
	dQ = L
	bU = L
bz:
	gF = m.G1
	if gF == 2 {
		goto bA
	}
	bV = L
bB:
	gM = m.G1
	if gM == 0 {
		goto bC
	}
	aY = at
	aZ = dO
	bW = dP
	bX = dQ
bD:
	gT = m.G1
	dU = 0
	if base.B2i32(gT == dU)|base.B2i32(bV == dU) != 0 {
		goto bE
	}
	dV = aY
bF:
	gW = m.G1
	if gW == 0 {
		goto bG
	}
	a0 = l
	bY = dV
	bZ = bT
	b0 = bU
bH:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(bV == 1) != 0 {
		goto bI
	}
	dZ = a0
bJ:
	g5 = m.G1
	if g5 == 0 {
		goto bK
	}
k:
	hf = m.G1
	if hf == 1 {
		x = d
		y = p
		z = aW
		A = aV
		B = Z
		C = c
		D = aU
		E = 2
		goto b
	}
	goto bq
by:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 36
	gv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(G)))
	gx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(G)+28))
	gD = *(*int32)(unsafe.Add(a, uint32(G)+32))
	gE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = gw
	at = gE
	bS = gx
	aX = gy
	bT = gz
	dO = gA
	dP = gB
	dQ = gC
	bU = gD
	goto bz
l:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = d4
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = d2
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = bX
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = d3
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 36
	goto k
bA:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bV = gL
	goto bB
bC:
	gN = m.G0
	dR = gN - 16
	m.G0 = dR
	if at != 0 {
		goto bL
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l+40)))
	gQ = *(*int32)(unsafe.Add(a, uint32(l+36)))
	dS = gP - gQ
	dT = l + 144
bM:
	gR = *(*int32)(unsafe.Add(a, uint32(dT)))
	gS = *(*int32)(unsafe.Add(a, uint32(l+180)))
	aY = gS
	aZ = dR
	bW = dS
	bX = gR
	goto bD
bL:
	gO = *(*int32)(unsafe.Add(a, uint32(at+12)))
	dS = gO
	dT = at + 8
	goto bM
bE:
	m.StepsLeft = b - 1
	gU = Fn4924(m, aY)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		d0 = l
		d1 = aY
		d2 = bT
		d3 = bU
		d4 = 0
		goto l
	}
	dV = gU
	goto bF
bG:
	dW = l + 240
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	gY = gX | 4096
	*(*uint16)(unsafe.Add(a, uint32(dW))) = uint16(gY)
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aX
	dX = l + 260
	gZ = *(*int32)(unsafe.Add(a, uint32(dX)))
	g0 = *(*int32)(unsafe.Add(a, uint32(l+152)))
	g1 = *(*int32)(unsafe.Add(a, uint32(l+156)))
	a0 = g1
	bY = dX
	bZ = gZ
	b0 = g0
	goto bH
bI:
	m.StepsLeft = b - 1
	g3 = Fn3886(m, bZ, b0, bX, bW, a0, bS, aX)
	a = m.M
	b = m.StepsLeft
	dY = 1
	g4 = m.G1
	if g4 == dY {
		d0 = a0
		d1 = bY
		d2 = bZ
		d3 = b0
		d4 = dY
		goto l
	}
	dZ = g3
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dZ
	m.G0 = aZ + 16
	goto k
bs:
	hi = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	a1 = hi
	goto bt
bu:
	m.StepsLeft = b - 1
	hk = Fn6228(m, d, a1)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		x = d
		y = p
		z = ak
		A = a1
		B = Z
		C = c
		D = aU
		E = 3
		goto b
	}
	aa = hk
	goto bv
bw:
	b1 = base.B2i32(aa == 0)
	if aa == 0 {
		q = d
		r = p
		s = ak
		t = aa
		u = Z
		v = e
		o = c
		w = b1
		goto c
	}
	if Z != 0 {
		goto bN
	}
	b2 = aa
bO:
	b3 = *(*int32)(unsafe.Add(a, uint32(ak+36)))
	if b3 != 0 {
		aT = b3
		dN = aa
		Z = b2
		aU = b1
		goto bk
	}
	d5 = b3
	d6 = b2
	d7 = b1
	goto bx
bN:
	b2 = Z
	goto bO
af:
	d9 = *(*int32)(unsafe.Add(a, uint32(p+32)))
	if d9 != 0 {
		R = d
		K = d9
		S = au
		T = b4
		U = au
		V = e
		W = c
		X = b5
		goto d
	}
	h = au
	i = c
	goto a
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(b6+28)))
	eb = base.B2i32(a2 == 0)
	if a2 == 0 {
		q = d
		r = a2
		s = eb
		t = b7
		u = b8
		v = e
		o = c
		w = ab
		goto c
	}
	ec = a2
	ed = eb
	goto ai
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	hq = base.B2i32(ef&32512 != 1792)
	if ef&32512 != 1792 {
		R = d
		K = N
		S = hq
		T = a3
		U = ac
		V = e
		W = c
		X = ab
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a4 = hr
	goto al
am:
	m.StepsLeft = b - 1
	ht = Fn6228(m, d, a4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		x = d
		y = N
		z = a4
		A = a3
		B = ac
		C = c
		D = ab
		E = 4
		goto b
	}
	O = ht
	goto an
ao:
	b9 = base.B2i32(O == 0)
	if O == 0 {
		q = d
		r = N
		s = O
		t = b9
		u = ac
		v = e
		o = c
		w = ab
		goto c
	}
	if ac != 0 {
		goto bP
	}
	ca = O
bQ:
	cb = *(*int32)(unsafe.Add(a, uint32(N+32)))
	if cb != 0 {
		N = cb
		ee = O
		a3 = b9
		ac = ca
		goto aj
	}
	cc = cb
	cd = b9
	ce = ca
	goto ap
bP:
	ca = ac
	goto bQ
ar:
	ei = *(*int32)(unsafe.Add(a, uint32(av+28)))
	a6 = ei
	a7 = base.B2i32(ei == 0)
	goto as
at:
	if a7 == 0 {
		goto bR
	}
	el = a7
bS:
	a8 = 0
	cf = el
	goto au
bR:
	ej = *(*int32)(unsafe.Add(a, uint32(a6)))
	ek = base.B2i32(ej&32512 == 2048)
	if ej&32512 == 2048 {
		ax = a6
		eD = ek
		goto ax
	}
	el = ek
	goto bS
av:
	P = 0
	hA = m.G1
	if hA == 2 {
		goto bT
	}
	n = d
	aw = P
	cg = 16883803
	a9 = P
	ch = P
	em = P
	en = P
	eo = P
	ci = P
bU:
	hO = m.G1
	if hO == 2 {
		goto bV
	}
	cj = P
bW:
	hV = m.G1
	if hV == 0 {
		goto bX
	}
	ba = aw
	bb = em
	ck = en
	cl = eo
bY:
	h2 = m.G1
	es = 0
	if base.B2i32(h2 == es)|base.B2i32(cj == es) != 0 {
		goto bZ
	}
	et = ba
b0:
	h5 = m.G1
	if h5 == 0 {
		goto b1
	}
	bc = n
	cm = et
	cn = ch
	co = ci
b2:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(cj == 1) != 0 {
		goto b3
	}
	ex = bc
b4:
	ie = m.G1
	if ie == 0 {
		goto b5
	}
m:
	ip = m.G1
	if ip == 1 {
		x = d
		y = av
		z = a8
		A = cf
		B = a5
		C = c
		D = ad
		E = 5
		goto b
	}
	goto aw
bT:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 36
	hE = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(I)))
	hG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(I)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(I)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(I)+28))
	hM = *(*int32)(unsafe.Add(a, uint32(I)+32))
	hN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = hF
	aw = hN
	cg = hG
	a9 = hH
	ch = hI
	em = hJ
	en = hK
	eo = hL
	ci = hM
	goto bU
n:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = eC
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ey
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = eB
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 36
	goto m
bV:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	cj = hU
	goto bW
bX:
	hW = m.G0
	ep = hW - 16
	m.G0 = ep
	if aw != 0 {
		goto b6
	}
	hY = *(*int32)(unsafe.Add(a, uint32(n+40)))
	hZ = *(*int32)(unsafe.Add(a, uint32(n+36)))
	eq = hY - hZ
	er = n + 144
b7:
	h0 = *(*int32)(unsafe.Add(a, uint32(er)))
	h1 = *(*int32)(unsafe.Add(a, uint32(n+180)))
	ba = h1
	bb = ep
	ck = eq
	cl = h0
	goto bY
b6:
	hX = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	eq = hX
	er = aw + 8
	goto b7
bZ:
	m.StepsLeft = b - 1
	h3 = Fn4924(m, ba)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		ey = n
		ez = ba
		eA = ch
		eB = ci
		eC = 0
		goto n
	}
	et = h3
	goto b0
b1:
	eu = n + 240
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(eu))))
	h7 = h6 | 4096
	*(*uint16)(unsafe.Add(a, uint32(eu))) = uint16(h7)
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	ev = n + 260
	h8 = *(*int32)(unsafe.Add(a, uint32(ev)))
	h9 = *(*int32)(unsafe.Add(a, uint32(n+152)))
	ia = *(*int32)(unsafe.Add(a, uint32(n+156)))
	bc = ia
	cm = ev
	cn = h8
	co = h9
	goto b2
b3:
	m.StepsLeft = b - 1
	ic = Fn3886(m, cn, co, cl, ck, bc, cg, a9)
	a = m.M
	b = m.StepsLeft
	ew = 1
	id = m.G1
	if id == ew {
		ey = bc
		ez = cm
		eA = cn
		eB = co
		eC = ew
		goto n
	}
	ex = ic
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(cm))) = ex
	m.G0 = bb + 16
	goto m
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	is = base.B2i32(eE == 0)
	if eE == 0 {
		bG = av
		bH = ax
		aJ = a5
		bI = c
		goto g
	}
	eF = ax
	eG = is
	goto az
aB:
	iu = *(*int32)(unsafe.Add(a, uint32(al+28)))
	be = iu
	goto aC
aD:
	m.StepsLeft = b - 1
	iw = Fn6228(m, d, be)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		x = d
		y = al
		z = be
		A = bd
		B = ae
		C = c
		D = ad
		E = 6
		goto b
	}
	am = iw
	goto aE
aF:
	if am == 0 {
		q = d
		r = al
		s = am
		t = bd
		u = ae
		v = e
		o = c
		w = ad
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(al+32)))
	cp = base.B2i32(an == 0)
	if an == 0 {
		q = d
		r = an
		s = am
		t = cp
		u = ae
		v = e
		o = c
		w = ad
		goto c
	}
	if ae != 0 {
		goto b8
	}
	cq = am
b9:
	eI = *(*int32)(unsafe.Add(a, uint32(an)))
	eJ = base.B2i32(eI&32512 == 2048)
	if eI&32512 == 2048 {
		al = an
		eH = eJ
		bd = cp
		ae = cq
		goto aA
	}
	cr = an
	cs = eJ
	ct = cp
	cu = cq
	goto aG
b8:
	cq = ae
	goto b9
aI:
	eM = bf + 32
	iB = *(*int32)(unsafe.Add(a, uint32(eM)))
	bi = base.B2i32(iB == 0)
	cv = eM
	goto aJ
aK:
	eN = iC
	goto aL
aM:
	cw = bf
	cx = bi
	bj = cv
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = m.G1
	if iD == 0 {
		goto cb
	}
	bk = cw
cc:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 7) != 0 {
		goto cd
	}
	bl = cx
ce:
	iI = m.G1
	if iI == 0 {
		goto cf
	}
	eO = bk
	eP = bl
	eQ = bj
cg:
	cB = eO
	cC = eP
	cD = eQ
	goto aN
cb:
	iE = *(*int32)(unsafe.Add(a, uint32(cw+24)))
	bk = iE
	goto cc
cd:
	m.StepsLeft = b - 1
	iG = Fn6228(m, d, bk)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		x = d
		y = bk
		z = cx
		A = bj
		B = bg
		C = c
		D = bh
		E = 7
		goto b
	}
	bl = iG
	goto ce
cf:
	if bl != 0 {
		h = bl
		i = c
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bj)))
	cz = cy + 32
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA != 0 {
		cw = cy
		cx = cA
		bj = cz
		goto ca
	}
	eO = cy
	eP = cA
	eQ = cz
	goto cg
aO:
	iK = *(*int32)(unsafe.Add(a, uint32(cB+24)))
	R = d
	K = iK
	S = cC
	T = cD
	U = bg
	V = e
	W = c
	X = bh
	goto d
aQ:
	iM = *(*int32)(unsafe.Add(a, uint32(cE+24)))
	R = d
	K = iM
	S = cF
	T = cG
	U = cH
	V = e
	W = c
	X = cI
	goto d
aS:
	bm = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bm == 0 {
		q = d
		r = ay
		s = bm
		t = cJ
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	cK = ay + 32
	eS = *(*int32)(unsafe.Add(a, uint32(cK)))
	eT = base.B2i32(eS == 0)
	if eS == 0 {
		q = d
		r = cK
		s = bm
		t = eT
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	az = cK
	bn = bm
	cL = eT
	goto aT
aU:
	m.StepsLeft = b - 1
	iP = Fn6228(m, d, bn)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		x = d
		y = az
		z = bn
		A = cL
		B = Q
		C = c
		D = af
		E = 8
		goto b
	}
	ag = iP
	goto aV
aW:
	eU = base.B2i32(ag == 0)
	if ag == 0 {
		q = d
		r = az
		s = ag
		t = eU
		u = Q
		v = e
		o = c
		w = af
		goto c
	}
	if Q != 0 {
		goto ch
	}
	eV = ag
ci:
	iS = *(*int32)(unsafe.Add(a, uint32(az)))
	R = d
	K = iS
	S = ag
	T = eU
	U = eV
	V = e
	W = c
	X = af
	goto d
ch:
	eV = Q
	goto ci
aY:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	switch cM - 25 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
		h = ao
		i = c
		goto a
	}
o:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c8 == 0 {
		h = ao
		i = c
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = jf | -2147483648
	h = ao
	i = c
	goto a
ck:
	ap = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	cV = c + 12
	cW = *(*int32)(unsafe.Add(a, uint32(d+128)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+4)))
	if 2 <= uint32(cX) {
		goto cl
	}
	fh = cX
cm:
	fi = 0
	if fh != 1 {
		aF = fi
		goto e
	}
	if uint32(ap) < 3904 {
		goto p
	}
	if ap&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(ap)>>4)-253) {
		aF = fi
		goto e
	}
p:
	c2 = 0
	fj = *(*int32)(unsafe.Add(a, uint32(d+236)))
	if fj == c2 {
		c5 = c2
		goto q
	}
	fk = fj
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 4
	bw = *(*int32)(unsafe.Add(a, uint32(fk+c3)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bw+84))))
	fl = ja & 31
	if base.B2i32(uint32(c3) <= uint32(fl-c3))&base.B2i32(fl != 2) != 0 {
		c5 = c2
		goto q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	if fm == 0 {
		goto r
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	fn = fm
	c4 = jb
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c4)))
	if ap != jc {
		goto cp
	}
	c5 = 1
q:
	c7 = c5
s:
	if c7 == 0 {
		h = ao
		i = c
		goto a
	}
	goto o
cj:
	cN = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	eZ = c + 12
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(d+128)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cP+8)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	if e2 == cO {
		goto cq
	}
	cQ = e0
	bp = e1
	cR = e2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	if 2 <= uint32(bq) {
		goto cs
	}
	if bq != 1 {
		aA = cQ
		br = bp
		aB = cR
		goto h
	}
	iV = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	iW = Fn5322(m, cN, iV)
	a = m.M
	b = m.StepsLeft
	bt = iW
i:
	if bt != 0 {
		goto o
	}
	h = ao
	i = c
	goto a
h:
	if uint32(aA) < 2 {
		goto t
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if e4 <= 0 {
		goto t
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aA)))
	cT = iX
	e5 = e4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cN == iY {
		goto cu
	}
	e6 = e5 - 1
	if e6 != 0 {
		cT = cT + 4
		e5 = e6
		goto ct
	}
t:
	e7 = 0
	if uint32(aB) < 2 {
		aC = e7
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if e8 <= 0 {
		aC = e7
		goto f
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	bs = 0
	e9 = e8
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bs+iZ)))
	if i0 == cN {
		goto cw
	}
	fa = e9 - 1
	if fa != 0 {
		bs = bs + 4
		e9 = fa
		goto cv
	}
	bt = 0
	goto i
cq:
	aA = e0
	br = e1
	aB = cO
	goto h
cs:
	e3 = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	if bp != 0 {
		goto cx
	}
	cS = 0
cy:
	if bq != 0 {
		cQ = e3
		bp = cS
		cR = bq
		goto cr
	}
	aA = e3
	br = cS
	aB = cO
	goto h
cx:
	iU = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	cS = iU
	goto cy
cu:
	bt = 1
	goto i
f:
	bt = aC
	goto i
cw:
	cU = 1
	if eZ == 0 {
		aC = cU
		goto f
	}
	if br == 0 {
		aC = cU
		goto f
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = i1 + bs
	aC = cU
	goto f
e:
	c7 = aF
	goto s
cz:
	c6 = 1
	if cV == 0 {
		aF = c6
		goto e
	}
	if aD == 0 {
		aF = c6
		goto e
	}
	je = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = je + bv
	aF = c6
	goto e
cl:
	i2 = *(*int32)(unsafe.Add(a, uint32(cW+8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	aD = i2
	bu = cX
	aE = i3
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aE) < 2 {
		goto u
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if fb <= 0 {
		goto u
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	cY = i4
	fc = fb
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ap == i5 {
		goto cC
	}
	fd = fc - 1
	if fd != 0 {
		cY = cY + 4
		fc = fd
		goto cB
	}
u:
	fe = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	if 0 < fe {
		goto cD
	}
cE:
	cZ = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	c0 = 0
	if cV == c0 {
		c1 = c0
		goto v
	}
	if aD == 0 {
		c1 = c0
		goto v
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	c1 = i8
v:
	i9 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if 1 < uint32(cZ) {
		aD = c1
		bu = cZ
		aE = i9
		goto cA
	}
	fh = cZ
	goto cm
cC:
	c7 = 1
	goto s
cD:
	i6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = 0
	ff = fe
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bv+i6)))
	if i7 == ap {
		goto cz
	}
	fg = ff - 1
	if fg != 0 {
		bv = bv + 4
		ff = fg
		goto cF
	}
	goto cE
r:
	jd = *(*int32)(unsafe.Add(a, uint32(bw+104)))
	fk = jd
	goto cn
cp:
	fo = fn - 1
	if fo != 0 {
		fn = fo
		c4 = c4 + 4
		goto co
	}
	goto r
aZ:
	fp = da
	goto a0
a1:
	fq = jh
	goto a2
a3:
	h = 0
	i = o
	goto a
a5:
	jk = *(*int32)(unsafe.Add(a, uint32(by+148)))
	jl = *(*int32)(unsafe.Add(a, uint32(by+144)))
	dh = jl
	bA = jk
	bB = 0
	goto a6
a7:
	bC = 0
	jn = m.G1
	if jn == 2 {
		goto cG
	}
	bD = bA
	bE = dh
	bF = 16841954
	aH = bC
	fw = bC
cH:
	jx = m.G1
	if jx == 2 {
		goto cI
	}
	di = bC
cJ:
	jE = m.G1
	if jE == 0 {
		goto cK
	}
	aq = fw
	fy = bC
cL:
	jI = m.G1
	if jI == 0 {
		goto cM
	}
cN:
	jJ = m.G1
	fz = 0
	if base.B2i32(jJ == fz)|base.B2i32(di == fz) != 0 {
		goto cO
	}
	dj = aH
cP:
	jM = m.G1
	if jM == 0 {
		goto cQ
	}
	dk = bD
	dl = bE
	dm = bF
cR:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(di == 1) != 0 {
		goto cS
	}
w:
	jS = m.G1
	if jS == 0 {
		goto cT
	}
x:
	j2 = m.G1
	if j2 == 1 {
		x = dh
		y = bA
		z = bB
		A = ft
		B = dg
		C = bz
		D = fv
		E = 9
		goto b
	}
	goto a8
cG:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 20
	jr = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(aG)))
	jt = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	bD = js
	bE = jt
	bF = ju
	aH = jv
	fw = jw
	goto cH
y:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = fF
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fB
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = fD
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = aq
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 20
	goto x
cI:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	di = jD
	goto cJ
cK:
	jF = m.G0
	fx = jF - 16
	m.G0 = fx
	m.StepsLeft = b - 1
	jG = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	aq = fx
	fy = base.B2i32(jH&-3 == 0)
	goto cL
cM:
	if fy != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aH
	goto cN
cO:
	fA = 0
	m.StepsLeft = b - 1
	jK = Fn3894(m, fA, bD, bE, bF, aH)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		fB = bD
		fC = bE
		fD = bF
		fE = aH
		fF = fA
		goto y
	}
	dj = jK
	goto cP
cQ:
	jN = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dj
	jO = *(*int32)(unsafe.Add(a, _consts[101]))
	dk = jO
	dl = aq + 12
	dm = jN
	goto cR
cS:
	dn = 1
	m.StepsLeft = b - 1
	jQ = Fn8603(m, dm, dk, dn, dl)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == dn {
		fB = dk
		fC = dl
		fD = dm
		fE = dj
		fF = dn
		goto y
	}
	goto w
cT:
	m.G0 = aq + 16
	goto x
a9:
	fG = aJ
	goto ba
bb:
	fH = bH
	goto bc
bd:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, b, G, an, A, W, bi, bj, H, l, i, bk, k, ci int32
	var cj, ck, cl, cm, cn, co, n, cp, bl, aK, aL, I, X, Y, aM, cq int32
	var cr, cs, ct, cu, cv, B, ao, J, K, L, cw, bm, aN, cx, cy, cz int32
	var cA, cB, aO, cC, cD, cE, ap, aP, bn, cF, cG, cH, cI, cJ, cK, cL int32
	var bo, cM, cN, N, cO, bp, cP, cQ, aQ, cR, cS, cT, cU, cV, cW, cX int32
	var aR, cY, cZ, c0, bq, c1, Z, c2, c3, aq, c4, c5, br, c6, f, c7 int32
	var aS, aT, c8, bs, bt, bu, bv, aU, bw, aa, c9, da, db, dc, dd, de int32
	var C, ar, O, ab, P, df, aV, dg, dh, di, dj, dk, aW, dl, dm, dn int32
	var as, aX, bx, do, dp, dq, dr, ds, dt, du, by, dv, dw, Q, dx, bz int32
	var dy, dz, aY, dA, dB, dC, dD, dE, dF, dG, aZ, dH, dI, dJ, bA, dK int32
	var ac, dL, dM, at, dN, dO, dP, g, dQ, a0, a1, dR, bB, bC, bD, ad int32
	var ae, bE, bF, bG, dS, dT, dU, dV, dW, dX, D, au, R, E, S, dY int32
	var a2, dZ, d0, d1, d2, d3, a3, d4, d5, d6, av, a4, bH, d7, d8, d9 int32
	var ea, eb, ec, ed, bI, ee, ef, T, eg, bJ, eh, ei, a5, ej, ek, el int32
	var em, en, eo, ep, a6, eq, er, es, bK, et, af, eu, ev, aw, ew, ex int32
	var ey, d, ez, a7, a8, eA, bL, ag, bM, ah, ai, bN, aj, bO, bP, eB int32
	var eC, eD, eE, eF, eG, ax, F, U, ak, al, eH, a9, eI, eJ, eK, eL int32
	var eM, ba, eN, eO, eP, ay, bb, bQ, eQ, eR, eS, eT, eU, eV, eW, bR int32
	var eX, eY, V, eZ, bS, e0, e1, bc, e2, e3, e4, e5, e6, e7, e8, bd int32
	var e9, fa, fb, bT, fc, az, fd, fe, aA, ff, fg, fh, e, fi, bU, be int32
	var bf, fj, bV, bW, aB, am, aC, aD, aE, aF, aG, aH, aI, aJ, fk, fl int32
	var fm, bg, fn, fo, bh, fp, fq, fr, fs, o, p, q, r, s, t, u int32
	var v, w, x, y, ft, fu, fv, fw, fx, fy, j, fz, fA, fB int32
	var bX, bY, bZ, b0 int64
	_ = fq
	z = 0
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	b = l0
	G = l1
	an = l2
	A = l3
	W = l4
	bi = z
	bj = z
	H = z
	l = z
	i = z
	bk = z
	k = z
m:
	ci = m.G1
	if ci == 2 {
		goto n
	}
	n = z
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	I = an
	X = bi
	Y = bj
	aM = bk
q:
	cq = m.G1
	if cq == 0 {
		goto r
	}
	B = G
	ao = I
	J = W
	K = X
	L = Y
s:
	cw = m.G1
	bm = 0
	if base.B2i32(cw == bm)|base.B2i32(n == bm) != 0 {
		goto t
	}
	Z = H
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	aq = ao
w:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	f = aq
y:
	c7 = m.G1
	if c7 == 0 {
		goto z
	}
	bt = B
	bu = f
	bv = J
	aU = K
	bw = L
	aa = Z
A:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	C = bt
	ar = bu
	O = A
	ab = bv
	P = bw
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ac = aU
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	at = ar
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	g = at
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	bC = C
	bD = g
	ad = O
	ae = ab
	bE = ac
	bF = P
	bG = aa
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	D = bC
	au = bD
	R = bE
	E = bF
	S = bG
M:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
	af = l
O:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	aw = au
Q:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(n == 5) != 0 {
		goto R
	}
	d = aw
S:
	ez = m.G1
	if ez == 0 {
		goto T
	}
	ag = D
	bM = d
	ah = ad
	ai = ae
	bN = R
	aj = E
	bO = S
	bP = af
U:
	eB = m.G1
	if eB == 0 {
		goto V
	}
	ax = bM
	F = bN
	U = bO
	ak = bP
	al = k
W:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(n == 6) != 0 {
		goto X
	}
	az = i
Y:
	fd = m.G1
	if fd == 0 {
		goto Z
	}
	aA = ax
aa:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 7) != 0 {
		goto ab
	}
	e = aA
ac:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	bV = ag
	bW = ah
ae:
	aB = bV
	am = e
	aC = bW
	aD = ai
	aE = F
	aF = aj
	aG = U
	aH = ak
	aI = az
	aJ = al
b:
	fk = m.G1
	if fk == 0 {
		goto af
	}
	bg = aB
ag:
	fn = m.G1
	if fn == 0 {
		goto ah
	}
	bh = bg
ai:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(n == 8) != 0 {
		goto aj
	}
c:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 48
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
	cf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = b6
	G = ch
	an = b7
	A = b8
	W = b9
	bi = ca
	bj = cb
	H = cc
	l = cd
	i = cg
	bk = ce
	k = cf
	goto m
a:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = y
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = w
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 48
	m.StepsLeft = c
	return 0
n:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	n = co
	goto o
p:
	bl = an & 1
	if bl != 0 {
		goto al
	}
	aK = G
am:
	if 2 <= uint32(an) {
		goto an
	}
	aL = aK
ao:
	I = aL - 314
	X = aK
	Y = bl
	aM = aL
	goto q
al:
	aK = 316
	goto am
an:
	aL = 317
	goto ao
r:
	switch I - 1 {
	case 0:
		bt = G
		bu = I
		bv = W
		aU = X
		bw = Y
		aa = H
		goto A
	case 1:
		bC = G
		bD = I
		ad = A
		ae = W
		bE = X
		bF = Y
		bG = H
		goto K
	case 2:
		ag = G
		bM = I
		ah = A
		ai = W
		bN = X
		aj = Y
		bO = H
		bP = l
		goto U
	default:
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+48)))
	cs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ct = *(*int32)(unsafe.Add(a, uint32(b+36)))
	cu = *(*int32)(unsafe.Add(a, uint32(b+124)))
	cv = *(*int32)(unsafe.Add(a, uint32(b+144)))
	B = cv
	ao = cu
	J = ct
	K = cs
	L = cr
	goto s
t:
	aN = 0
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	ap = ao
	aP = aN
	bn = aN
aq:
	cF = m.G1
	if cF == 2 {
		goto ar
	}
	bo = aN
as:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	N = bn
au:
	cO = m.G1
	bp = 0
	if base.B2i32(cO == bp)|base.B2i32(bo == bp) != 0 {
		goto av
	}
	aQ = aP
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c1 = m.G1
	if c1 == 1 {
		o = B
		p = ao
		q = A
		r = J
		s = K
		t = L
		u = H
		v = l
		w = i
		x = k
		y = 0
		goto a
	}
	Z = bq
	goto u
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ap = cC
	aP = cE
	bn = cD
	goto aq
ay:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ap
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aP
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	bq = 0
	goto d
ar:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	bo = cL
	goto as
at:
	m.StepsLeft = c - 1
	cN = Fn9743(m, ap)
	a = m.M
	c = m.StepsLeft
	N = cN + 1
	goto au
av:
	m.StepsLeft = c - 1
	cP = Fn4485(m, N)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ay
	}
	aQ = cP
	goto aw
ax:
	if N == 0 {
		goto e
	}
	if N == 0 {
		goto e
	}
	base.MemoryCopy(m, aQ, ap, N)
e:
	bq = aQ
	goto d
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aq = c3
	goto w
x:
	m.StepsLeft = c - 1
	c5 = Fn5759(m, aq, 59, 36)
	a = m.M
	c = m.StepsLeft
	br = 1
	c6 = m.G1
	if c6 == br {
		o = B
		p = aq
		q = A
		r = J
		s = K
		t = L
		u = Z
		v = l
		w = i
		x = k
		y = br
		goto a
	}
	f = c5
	goto y
z:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bX
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bX
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 15104
	*(*int32)(unsafe.Add(a, uint32(f+16))) = K - J
	*(*int32)(unsafe.Add(a, uint32(f+12))) = B
	*(*int32)(unsafe.Add(a, uint32(f+8))) = L - J
	*(*int32)(unsafe.Add(a, uint32(f+4))) = B
	*(*int32)(unsafe.Add(a, uint32(f+32))) = A
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+24))) = Z
	aS = b + 208
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aT
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c8&32767 | B<<15
	bs = aT + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bs
	aB = bs
	am = f
	aC = aS
	aD = aT
	aE = K
	aF = L
	aG = Z
	aH = l
	aI = i
	aJ = k
	goto b
B:
	da = *(*int32)(unsafe.Add(a, uint32(b+48)))
	db = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dc = *(*int32)(unsafe.Add(a, uint32(b+36)))
	dd = *(*int32)(unsafe.Add(a, uint32(b+124)))
	de = *(*int32)(unsafe.Add(a, uint32(b+144)))
	C = de
	ar = dd
	O = dc
	ab = da
	P = db
	goto C
D:
	aV = 0
	dg = m.G1
	if dg == 2 {
		goto az
	}
	as = ar
	aX = aV
	bx = aV
aA:
	do = m.G1
	if do == 2 {
		goto aB
	}
	by = aV
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	Q = bx
aE:
	dx = m.G1
	bz = 0
	if base.B2i32(dx == bz)|base.B2i32(by == bz) != 0 {
		goto aF
	}
	aY = aX
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dK = m.G1
	if dK == 1 {
		o = C
		p = ar
		q = O
		r = ab
		s = aU
		t = P
		u = aa
		v = l
		w = i
		x = k
		y = 2
		goto a
	}
	ac = bA
	goto E
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aW)))
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	as = dl
	aX = dn
	bx = dm
	goto aA
aI:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = as
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aX
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	bA = 0
	goto f
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	by = du
	goto aC
aD:
	m.StepsLeft = c - 1
	dw = Fn9743(m, as)
	a = m.M
	c = m.StepsLeft
	Q = dw + 1
	goto aE
aF:
	m.StepsLeft = c - 1
	dy = Fn4485(m, Q)
	a = m.M
	c = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aI
	}
	aY = dy
	goto aG
aH:
	if Q == 0 {
		goto g
	}
	if Q == 0 {
		goto g
	}
	base.MemoryCopy(m, aY, as, Q)
g:
	bA = aY
	goto f
F:
	dM = *(*int32)(unsafe.Add(a, uint32(b+204)))
	at = dM
	goto G
H:
	m.StepsLeft = c - 1
	dO = Fn5759(m, at, 60, 32)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = C
		p = at
		q = O
		r = ab
		s = ac
		t = P
		u = aa
		v = l
		w = i
		x = k
		y = 3
		goto a
	}
	g = dO
	goto I
J:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = bY
	*(*int64)(unsafe.Add(a, uint32(g+12))) = bY
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 15360
	*(*int32)(unsafe.Add(a, uint32(g+16))) = P - O
	*(*int32)(unsafe.Add(a, uint32(g+12))) = C
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ab - O
	*(*int32)(unsafe.Add(a, uint32(g+4))) = C
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = ac
	a0 = b + 208
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = a1
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dR&32767 | C<<15
	bB = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = bB
	aB = bB
	am = g
	aC = a0
	aD = a1
	aE = ac
	aF = P
	aG = aa
	aH = l
	aI = i
	aJ = k
	goto b
L:
	dT = *(*int32)(unsafe.Add(a, uint32(b+48)))
	dU = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	dW = *(*int32)(unsafe.Add(a, uint32(b+124)))
	dX = *(*int32)(unsafe.Add(a, uint32(b+144)))
	D = dX
	au = dW
	R = dT
	E = dV
	S = dU
	goto M
N:
	a2 = 0
	dZ = m.G1
	if dZ == 2 {
		goto aJ
	}
	av = au
	a4 = a2
	bH = a2
aK:
	d7 = m.G1
	if d7 == 2 {
		goto aL
	}
	bI = a2
aM:
	ee = m.G1
	if ee == 0 {
		goto aN
	}
	T = bH
aO:
	eg = m.G1
	bJ = 0
	if base.B2i32(eg == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aP
	}
	a5 = a4
aQ:
	ej = m.G1
	if ej == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	et = m.G1
	if et == 1 {
		o = D
		p = au
		q = ad
		r = ae
		s = R
		t = E
		u = S
		v = l
		w = i
		x = k
		y = 4
		goto a
	}
	af = bK
	goto O
aJ:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	av = d4
	a4 = d6
	bH = d5
	goto aK
aS:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = av
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a4
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bK = 0
	goto h
aL:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bI = ed
	goto aM
aN:
	m.StepsLeft = c - 1
	ef = Fn9743(m, av)
	a = m.M
	c = m.StepsLeft
	T = ef + 1
	goto aO
aP:
	m.StepsLeft = c - 1
	eh = Fn4485(m, T)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aS
	}
	a5 = eh
	goto aQ
aR:
	if T == 0 {
		goto i
	}
	if T == 0 {
		goto i
	}
	base.MemoryCopy(m, a5, av, T)
i:
	bK = a5
	goto h
P:
	ev = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aw = ev
	goto Q
R:
	m.StepsLeft = c - 1
	ex = Fn5759(m, aw, 61, 40)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		o = D
		p = aw
		q = ad
		r = ae
		s = R
		t = E
		u = S
		v = af
		w = i
		x = k
		y = 5
		goto a
	}
	d = ex
	goto S
T:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bZ
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bZ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 15616
	*(*int32)(unsafe.Add(a, uint32(d+16))) = S - E
	*(*int32)(unsafe.Add(a, uint32(d+12))) = D
	*(*int32)(unsafe.Add(a, uint32(d+8))) = R - E
	*(*int32)(unsafe.Add(a, uint32(d+4))) = D
	*(*int32)(unsafe.Add(a, uint32(d+36))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+32))) = ad
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = af
	a7 = b + 208
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = a8
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eA&32767 | D<<15
	bL = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = bL
	aB = bL
	am = d
	aC = a7
	aD = a8
	aE = R
	aF = E
	aG = S
	aH = af
	aI = i
	aJ = k
	goto b
V:
	eC = *(*int32)(unsafe.Add(a, uint32(b+48)))
	eD = *(*int32)(unsafe.Add(a, uint32(b+144)))
	eE = *(*int32)(unsafe.Add(a, uint32(b+40)))
	eF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	eG = *(*int32)(unsafe.Add(a, uint32(b+124)))
	ax = eG
	F = eD
	U = eF
	ak = eC
	al = eE
	goto W
X:
	a9 = 0
	eI = m.G1
	if eI == 2 {
		goto aT
	}
	ay = ax
	bb = a9
	bQ = a9
aU:
	eQ = m.G1
	if eQ == 2 {
		goto aV
	}
	bR = a9
aW:
	eX = m.G1
	if eX == 0 {
		goto aX
	}
	V = bQ
aY:
	eZ = m.G1
	bS = 0
	if base.B2i32(eZ == bS)|base.B2i32(bR == bS) != 0 {
		goto aZ
	}
	bc = bb
a0:
	e2 = m.G1
	if e2 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fc = m.G1
	if fc == 1 {
		o = ag
		p = ax
		q = ah
		r = ai
		s = F
		t = aj
		u = U
		v = ak
		w = i
		x = al
		y = 6
		goto a
	}
	az = bT
	goto Y
aT:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 12
	eM = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ba)))
	eO = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ay = eN
	bb = eP
	bQ = eO
	goto aU
a2:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ay
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bb
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 12
	bT = 0
	goto j
aV:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bR = eW
	goto aW
aX:
	m.StepsLeft = c - 1
	eY = Fn9743(m, ay)
	a = m.M
	c = m.StepsLeft
	V = eY + 1
	goto aY
aZ:
	m.StepsLeft = c - 1
	e0 = Fn4485(m, V)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a2
	}
	bc = e0
	goto a0
a1:
	if V == 0 {
		goto k
	}
	if V == 0 {
		goto k
	}
	base.MemoryCopy(m, bc, ay, V)
k:
	bT = bc
	goto j
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(b+204)))
	aA = fe
	goto aa
ab:
	m.StepsLeft = c - 1
	fg = Fn5759(m, aA, 62, 44)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		o = ag
		p = aA
		q = ah
		r = ai
		s = F
		t = aj
		u = U
		v = ak
		w = az
		x = al
		y = 7
		goto a
	}
	e = fg
	goto ac
ad:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b0
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 15872
	*(*int32)(unsafe.Add(a, uint32(e+16))) = al - U
	*(*int32)(unsafe.Add(a, uint32(e+12))) = F
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ak - U
	*(*int32)(unsafe.Add(a, uint32(e+4))) = F
	if aj != 0 {
		goto a3
	}
	bU = base.B2i32(ag == 315)
a4:
	*(*int32)(unsafe.Add(a, uint32(e+40))) = bU
	*(*int32)(unsafe.Add(a, uint32(e+36))) = ai
	*(*int32)(unsafe.Add(a, uint32(e+32))) = ah
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = az
	be = b + 208
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bf
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fj&32767 | F<<15
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + 1
	bV = be
	bW = bf
	goto ae
a3:
	bU = 2
	goto a4
af:
	fl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = am
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	bg = base.B2i32(fm&1 == 0)
	goto ag
ah:
	if bg != 0 {
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	bh = fo
	goto ai
aj:
	m.StepsLeft = c - 1
	fq = Fn6100(m, b, bh, 2, 9347)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		o = bh
		p = am
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		w = aI
		x = aJ
		y = 8
		goto a
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = 2
	m.StepsLeft = c
	return aM
}
func Fn7418(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, cg, ch, ci, cj, ck, j, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, b, c, bi, aJ, O, aK, ap, i, h, g, cv, cw, cx, cy, cz int32
	var cA, cB, n, cC, aq, cD, bj, bk, ar, ad, ae, cE, bl, cF, bm, aL int32
	var cG, cH, cI, cJ, cK, cL, cM, o, cN, cO, cP, cQ, cR, cS, cT, as int32
	var cU, bn, aM, bo, cV, cW, bp, cX, cY, bq, cZ, c0, c1, aN, c2, c3 int32
	var c4, c5, c6, br, c7, c8, c9, da, db, dc, dd, af, de, aO, bs, bt int32
	var bu, bv, bw, bx, P, aP, aQ, K, df, dg, e, aR, ag, dh, by, bz int32
	var at, au, di, bA, dj, dk, bB, dl, bC, av, dm, bD, bE, dn, do, aS int32
	var bF, dp, bG, bH, aT, f, dq, dr, aU, bI, bJ, aw, L, x, ds, ax int32
	var bK, dt, ah, bL, du, dv, bM, ay, dw, ai, az, dx, dy, dz, aA, aj int32
	var dA, aV, aB, bN, dB, aW, bO, dC, dD, bP, bQ, bR, aX, aY, dE, dF int32
	var ak, aZ, dG, aC, Q, al, R, dH, am, dI, dJ, dK, S, dL, bS, y int32
	var aD, dM, bT, bU, bV, dN, bW, a0, T, U, N, V, dO, dP, bX, bY int32
	var aE, bZ, b0, dQ, dR, dS, b1, aF, dT, b2, b3, dU, dV, a1, dW, b4 int32
	var a2, dX, an, dY, dZ, d0, aG, d1, a3, aH, a4, a5, a6, a7, d2, W int32
	var X, Y, Z, aa, ab, ac, d3, d4, ao, d5, b5, p, q, r, s, t int32
	var u, v, w, d6, a8, a9, ba, bb, bc, bd, be, bf, bg, d7, d8, aI int32
	var d9, ea, eb, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, ec, ed, bh int32
	var ee, ef, eg, z, A, B, C, D, E, F, G, H, I, J, eh, ei int32
	var ej, ek, el, em, k, en, eo, ep int32
	l = 0
	cg = m.G1
	if cg == 2 {
		goto o
	}
	b = l0
	c = l1
	bi = l
	aJ = l
	O = l
	aK = l
	ap = l
	i = l
	h = l
	g = l
p:
	cv = m.G1
	if cv == 2 {
		goto q
	}
	n = l
r:
	cC = m.G1
	if cC != 0 {
		goto s
	}
	aq = base.B2i32(c < 0)
t:
	cD = m.G1
	if cD == 0 {
		goto u
	}
	ar = aq
	ad = aJ
	ae = aK
v:
	cE = m.G1
	if ad != 0 {
		goto w
	}
	bl = 1
x:
	if bl == 0 {
		P = ar
		aP = ad
		aQ = O
		K = ae
		goto h
	}
	cF = m.G1
	bm = 0
	if base.B2i32(cF == bm)|base.B2i32(n == bm) != 0 {
		goto y
	}
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	bu = ar
	bv = ad
	bw = O
	bx = ae
B:
	P = bu
	aP = bv
	aQ = bw
	K = bx
h:
	df = m.G1
	if df == 0 {
		goto C
	}
	e = aP
	aR = aQ
	ag = ap
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	at = P
	au = aR
F:
	di = m.G1
	if at != 0 {
		goto G
	}
	bA = 1
H:
	if bA != 0 {
		goto I
	}
	av = au
J:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	bG = at
	bH = av
L:
	aT = bG
	f = bH
M:
	dq = m.G1
	if dq == 0 {
		goto N
	}
	L = aT
	x = ag
O:
	ds = m.G1
	if ds == 0 {
		goto P
	}
	ai = L
	az = K
Q:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(n == 2) != 0 {
		goto R
	}
S:
	dz = m.G1
	if dz == 0 {
		W = ai
		X = e
		Y = az
		Z = x
		aa = i
		ab = h
		ac = g
		goto e
	}
	aA = ai
	aj = az
T:
	dA = m.G1
	if dA == 0 {
		goto U
	}
	aC = aA
	Q = aj
	al = x
	R = i
V:
	dH = m.G1
	if dH == 0 {
		goto W
	}
	am = aC
X:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(n == 3) != 0 {
		goto Y
	}
Z:
	dK = m.G1
	if dK == 0 {
		W = am
		X = e
		Y = Q
		Z = al
		aa = R
		ab = h
		ac = g
		goto e
	}
	S = am
aa:
	dL = m.G1
	if dL == 0 {
		goto ab
	}
	y = Q
	aD = al
ac:
	dM = m.G1
	if dM == 0 {
		goto ad
	}
	a0 = e
	T = aD
	U = R
	N = h
	V = g
ae:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto af
	}
	if V != 0 {
		a2 = a0
		goto ag
	}
	bX = 127
	bY = int32(uint32(N)>>22) & bX
	aE = bY
	bZ = base.B2i32(bY != bX)
ah:
	if bZ != 0 {
		goto ai
	}
	b0 = 1
aj:
	if b0 != 0 {
		goto ak
	}
	aF = aE
al:
	dT = m.G1
	if dT == 0 {
		goto am
	}
	b4 = aF
an:
	a2 = b4
ag:
	dX = m.G1
	if dX != 0 {
		goto ao
	}
	an = a2 + y
ap:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(n == 5) != 0 {
		goto aq
	}
	aG = S
ar:
	d1 = m.G1
	if d1 == 0 {
		goto as
	}
	a3 = aG
	aH = an
	a4 = T
	a5 = U
	a6 = N
	a7 = V
at:
	d2 = m.G1
	if base.B2i32(d2 == 0)&base.B2i32(c == aH) != 0 {
		p = c
		q = a3
		r = aH
		s = y
		t = a4
		u = a5
		v = a6
		w = a7
		goto a
	}
	W = a3
	X = aH
	Y = y
	Z = a4
	aa = a5
	ab = a6
	ac = a7
e:
	d3 = m.G1
	if d3 == 0 {
		goto au
	}
	b5 = c
av:
	p = b5
	q = W
	r = X
	s = Y
	t = Z
	u = aa
	v = ab
	w = ac
a:
	d6 = m.G1
	if d6 == 0 {
		goto aw
	}
	a8 = p
	a9 = q
	ba = r
	bb = f
	bc = s
	bd = t
	be = u
	bf = v
	bg = w
ax:
	d7 = m.G1
	if d7 == 0 {
		goto ay
	}
	aI = b
az:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 6) != 0 {
		goto aA
	}
aB:
	eb = m.G1
	if eb == 0 {
		goto aC
	}
	b6 = aI
	b7 = a8
	b8 = a9
	b9 = ba
	ca = bb
	cb = bc
	cc = bd
	cd = be
	ce = bf
	cf = bg
aD:
	ec = m.G1
	if ec == 0 {
		goto aE
	}
	bh = b6
aF:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(n == 7) != 0 {
		goto aG
	}
aH:
	eg = m.G1
	if eg == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 40
	ck = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = cl
	c = cu
	bi = cm
	aJ = cn
	O = co
	aK = cp
	ap = cq
	i = cr
	h = cs
	g = ct
	goto p
b:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = J
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = I
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 40
	m.StepsLeft = d
	return 0
q:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	n = cB
	goto r
s:
	aq = bi
	goto t
u:
	if aq != 0 {
		a8 = c
		a9 = aq
		ba = aJ
		bb = O
		bc = aK
		bd = ap
		be = i
		bf = h
		bg = g
		goto ax
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = bk
	ad = base.B2i32(bk&1074288640 == bj)
	ae = bj
	goto v
w:
	bl = cE
	goto x
y:
	aL = 0
	cG = m.G1
	if cG == 2 {
		goto aJ
	}
	o = b
aK:
	cN = m.G1
	if cN == 2 {
		goto aL
	}
	as = aL
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
	aM = aL
	bo = aL
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
aQ:
	cW = m.G1
	bp = 0
	if base.B2i32(cW == bp)|base.B2i32(as == bp) != 0 {
		goto aR
	}
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(as == 1) != 0 {
		goto aS
	}
aT:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(as == 2) != 0 {
		goto aU
	}
f:
	dc = m.G1
	if dc == 1 {
		z = b
		A = c
		B = ar
		C = ad
		D = O
		E = ae
		F = ap
		G = i
		H = h
		I = g
		J = 0
		goto b
	}
	goto z
aJ:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	o = cM
	goto aK
g:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aN
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + br
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = o
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + br
	goto f
aL:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	as = cT
	goto aM
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn&542720 == 0 {
		goto f
	}
	aM = bn
	bo = base.B2i32(o == 0)
	goto aO
aP:
	if bo != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	if aM&16415 != 16389 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM & -16411
	goto aQ
aR:
	m.StepsLeft = d - 1
	Fn3999(m, o)
	a = m.M
	d = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aN = 0
		goto g
	}
	goto c
aS:
	m.StepsLeft = d - 1
	Fn7486(m, o)
	a = m.M
	d = m.StepsLeft
	bq = 1
	cZ = m.G1
	if cZ == bq {
		aN = bq
		goto g
	}
	goto aT
aU:
	m.StepsLeft = d - 1
	Fn7487(m, o)
	a = m.M
	d = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aN = 2
		goto g
	}
	goto f
A:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	de = base.B2i32(af&8192 == 0)
	if af&8192 == 0 {
		P = af
		aP = de
		aQ = O
		K = ae
		goto h
	}
	aO = 0
	bs = base.B2i32(b != aO) & base.B2i32(af&1073745920 != aO)
	bt = base.B2i32(b&3 == aO)
	bu = af
	bv = bs
	bw = bt
	bx = bs & bt
	goto B
C:
	dg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e = dg
	aR = 1
	ag = base.B2i32(uint32(P&532676608) < 12582912)
	goto D
E:
	if ag != 0 {
		aT = P
		f = aR
		goto M
	}
	by = 127
	bz = int32(uint32(P)>>22) & by
	at = base.B2i32(bz != by)
	au = bz
	goto F
G:
	bA = di
	goto H
I:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(n == 1) != 0 {
		goto aV
	}
	bC = au
aW:
	av = bC
	goto J
aV:
	m.StepsLeft = d - 1
	dk = Fn3462(m, b)
	a = m.M
	d = m.StepsLeft
	bB = 1
	dl = m.G1
	if dl == bB {
		z = b
		A = c
		B = at
		C = e
		D = au
		E = K
		F = ag
		G = i
		H = h
		I = g
		J = bB
		goto b
	}
	bC = dk
	goto aW
K:
	bD = 0
	if av < bD {
		aS = bD
		goto i
	}
	bE = av & 16777215
	dn = *(*int32)(unsafe.Add(a, _consts[102]))
	if dn <= bE {
		aS = 0
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(bE<<4)+uint32(_consts[103])))
	aS = do
i:
	bF = aS + 12
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = bF
	bH = dp
	goto L
N:
	if f^2147483647 < c {
		b6 = b
		b7 = c
		b8 = aT
		b9 = e
		ca = f
		cb = K
		cc = ag
		cd = i
		ce = h
		cf = g
		goto aD
	}
	if c < e {
		goto aX
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 1 {
		aw = aU
		goto j
	}
	if c <= e {
		aw = aU
		goto j
	}
	bI = aU
aY:
	bJ = bI & -3145729
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	aw = bJ
j:
	L = aw
	x = aw & 8192
	goto O
aX:
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	bI = dr
	goto aY
P:
	if x != 0 {
		aA = L
		aj = K
		goto T
	}
	if c == e {
		p = c
		q = L
		r = e
		s = K
		t = x
		u = i
		v = h
		w = g
		goto a
	}
	ax = c + f
	if b == 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	if L&31 != 26 {
		goto d
	}
	if L&118810 == 53274 {
		goto d
	}
	if L&131072 != 0 {
		goto aZ
	}
	bK = 1610612736
a0:
	ah = bK
a1:
	bL = 66584576
	if ah&bL != bL {
		goto a2
	}
	du = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du+16))))
	bM = dv
a3:
	if ax <= bM-16 {
		goto a4
	}
	ai = c - e
	az = ax
	goto Q
d:
	dt = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ah = dt
	goto a1
aZ:
	bK = 1879048193
	goto a0
a2:
	bM = int32(uint32(ah)>>17)&508 + 12
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	ay = b + c + 16
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(dw)
	if f < 2 {
		p = ay
		q = ah
		r = e
		s = ax
		t = x
		u = i
		v = h
		w = g
		goto a
	}
	if f == 0 {
		p = ay
		q = ah
		r = e
		s = ax
		t = x
		u = i
		v = h
		w = g
		goto a
	}
	base.MemoryFill(m, ay, int32(0), f)
	m.StepsLeft = d
	return b
R:
	m.StepsLeft = d - 1
	Fn7411(m, b, e, ai, f)
	a = m.M
	d = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		z = b
		A = c
		B = ai
		C = e
		D = f
		E = az
		F = x
		G = i
		H = h
		I = g
		J = 2
		goto b
	}
	goto S
U:
	aV = 0
	aB = base.B2i32(b&3 == aV) & base.B2i32(b != aV)
	if aB == aV {
		goto k
	}
	if aA&31 != 26 {
		goto k
	}
	if aA&131072 != 0 {
		goto a5
	}
	bN = 1610612736
a6:
	aW = bN
a7:
	bO = 66584576
	if aW&bO != bO {
		goto a8
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC+16))))
	bP = dD
a9:
	bQ = c + f
	bR = base.B2i32(bP-16 < bQ)
	if bR == 0 {
		goto ba
	}
	aC = bQ
	Q = base.B2i32(aj == 0)
	al = aB
	R = bR
	goto V
k:
	dB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aW = dB
	goto a7
a5:
	bN = 1879048193
	goto a6
a8:
	bP = int32(uint32(aW)>>17)&508 + 12
	goto a9
ba:
	aX = b + 16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	dE = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aB != 0 {
		goto bb
	}
bc:
	if e < c {
		goto bd
	}
	ak = c
be:
	if ak <= 0 {
		goto l
	}
	if ak == 0 {
		goto l
	}
	base.MemoryCopy(m, aX, aY, ak)
l:
	aZ = c + aX
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(dG)
	if f < 2 {
		goto m
	}
	if f == 0 {
		goto m
	}
	base.MemoryFill(m, aZ, int32(0), f)
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	if aj != 0 {
		p = c
		q = aZ
		r = ak
		s = aj
		t = aB
		u = aY
		v = dE
		w = g
		goto a
	}
	m.StepsLeft = d - 1
	Fn4506(m, aY)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d
	return b
bb:
	dF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dF & -1073754113
	goto bc
bd:
	ak = e
	goto be
W:
	if Q != 0 {
		S = aC
		goto aa
	}
	if c == e {
		p = c
		q = aC
		r = e
		s = Q
		t = al
		u = R
		v = h
		w = g
		goto a
	}
	am = c - e
	goto X
Y:
	m.StepsLeft = d - 1
	Fn7411(m, b, e, am, f)
	a = m.M
	d = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		z = b
		A = c
		B = am
		C = e
		D = f
		E = Q
		F = al
		G = R
		H = h
		I = g
		J = 3
		goto b
	}
	goto Z
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	y = bS
	aD = base.B2i32(bS < c)
	goto ac
ad:
	if aD == 0 {
		goto bf
	}
bg:
	bV = b + 16
	dN = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = 1
	T = bV
	U = dN
	N = bW
	V = base.B2i32(uint32(bW&532676608) < 12582912)
	goto ae
bf:
	bT = 1024
	if uint32(bT) <= uint32(c) {
		goto bh
	}
	bU = c
bi:
	if y-c <= bU {
		a3 = S
		aH = e
		a4 = aD
		a5 = R
		a6 = h
		a7 = g
		goto at
	}
	goto bg
bh:
	bU = bT
	goto bi
af:
	aE = a0
	bZ = N
	goto ah
ai:
	b0 = dO
	goto aj
ak:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(n == 4) != 0 {
		goto bj
	}
	b1 = aE
bk:
	aF = b1
	goto al
bj:
	m.StepsLeft = d - 1
	dR = Fn3462(m, b)
	a = m.M
	d = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		z = b
		A = c
		B = S
		C = aE
		D = f
		E = y
		F = T
		G = U
		H = N
		I = V
		J = 4
		goto b
	}
	b1 = dR
	goto bk
am:
	b2 = 0
	if aF < b2 {
		a1 = b2
		goto n
	}
	b3 = aF & 16777215
	dU = *(*int32)(unsafe.Add(a, _consts[102]))
	if dU <= b3 {
		a1 = 0
		goto n
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b3<<4)+uint32(_consts[103])))
	a1 = dV
n:
	dW = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	b4 = dW
	goto an
ao:
	an = a2
	goto ap
aq:
	m.StepsLeft = d - 1
	dZ = Fn4501(m, U, S, an)
	a = m.M
	d = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		z = b
		A = c
		B = S
		C = an
		D = f
		E = y
		F = T
		G = U
		H = N
		I = V
		J = 5
		goto b
	}
	aG = dZ
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(T))) = aG
	W = aG
	X = an
	Y = y
	Z = T
	aa = U
	ab = N
	ac = V
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	d4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ao = d4 + c
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(d5)
	if f < 2 {
		p = ao
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		goto a
	}
	if f == 0 {
		p = ao
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = ac
		goto a
	}
	base.MemoryFill(m, ao, int32(0), f)
	b5 = ao
	goto av
aw:
	m.StepsLeft = d
	return b
ay:
	d8 = *(*int32)(unsafe.Add(a, _consts[29]))
	aI = d8
	goto az
aA:
	m.StepsLeft = d - 1
	Fn3887(m, aI, 16963247, 0)
	a = m.M
	d = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		z = aI
		A = a8
		B = a9
		C = ba
		D = bb
		E = bc
		F = bd
		G = be
		H = bf
		I = bg
		J = 6
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ed = *(*int32)(unsafe.Add(a, _consts[29]))
	bh = ed
	goto aF
aG:
	m.StepsLeft = d - 1
	Fn3887(m, bh, 16861543, 0)
	a = m.M
	d = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		z = bh
		A = b7
		B = b8
		C = b9
		D = ca
		E = cb
		F = cc
		G = cd
		H = ce
		I = cf
		J = 7
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, fB, fC, fD, fE, fF, Y, fG, fH, fI, fJ, fK, ai, aj, u, c9 int32
	var da, fL, fM, fN, fO, fP, fQ, fR, d, fS, fT, db, aR, F, fU, aS int32
	var v, fV, ak, fW, al, am, fX, fY, dc, fZ, f0, dd, w, f1, de, aT int32
	var f2, f3, f4, f5, f6, f7, df, f8, f9, aU, bI, ga, gb, gc, gd, ge int32
	var gf, gg, gh, dg, gi, gj, dh, gk, gl, gm, gn, gp, gq, gr, di, gs int32
	var gt, gu, dj, dk, gv, aV, gw, dl, gx, gy, gz, gA, gB, bJ, gC, gD int32
	var gE, aW, bK, dm, gF, gG, gH, gI, gJ, gK, gL, dn, gM, gN, bL, gO int32
	var do, gP, gQ, dp, gR, gS, gT, gU, gV, gW, gX, bM, gY, gZ, g0, dq int32
	var g1, dr, an, Z, c, g2, ao, g3, g4, g5, g6, g7, ap, g8, g9, ha int32
	var hb, hc, x, aq, ar, ds, dt, hd, he, hf, hg, hh, hi, hj, aX, hk int32
	var hl, du, aa, as, hm, hn, dv, dw, bN, at, au, ho, aY, bO, bP, hp int32
	var dx, hq, hr, dy, hs, dz, ht, aZ, hu, av, aw, ax, hv, dA, hw, hx int32
	var dB, dC, dD, hy, hz, hA, bQ, hB, hC, hD, bR, bS, bT, bU, hE, hF int32
	var hG, hH, hI, hJ, ay, hK, hL, hM, dE, hN, k, hO, a0, hP, dF, dG int32
	var bV, hQ, dH, hR, hS, hT, hU, hV, bW, hW, dI, hX, hY, hZ, h0, h1 int32
	var h2, h3, dJ, h4, dK, h5, a1, h6, dL, dM, h7, h8, y, h9, dN, dO int32
	var dP, ia, dQ, ib, ic, id, ie, ig, ih, ii, bX, ij, ik, il, bY, im int32
	var bZ, in, dR, io, dS, Q, ip, a2, iq, b0, b1, b2, dT, dU, dV, b3 int32
	var ir, b4, is, it, iu, iv, iw, a3, ix, iy, iz, iA, p, G, dW, dX int32
	var iB, iC, iD, iE, iF, iG, iH, az, iI, iJ, b5, a4, a5, iK, dY, dZ int32
	var d0, b6, iL, d1, iM, iN, b7, iO, r, a6, iP, aA, iQ, iR, a7, iS int32
	var b8, iT, iU, b9, iV, R, iW, iX, iY, ca, iZ, i0, i1, d2, cb, i2 int32
	var a8, a9, ba, bb, i3, i4, i5, i6, i7, i8, bc, i9, ja, jb, d3, jc int32
	var d4, d5, q, jd, cc, je, jf, d6, jg, jh, l, d7, d8, ji, d9, ea int32
	var eb, n, cd, jj, ce, jk, jl, jm, jn, jo, cf, jp, jq, jr, bd, ab int32
	var ec, js, jt, ju, jv, jw, jx, jy, ed, jz, jA, ee, ac, jB, ef, jC int32
	var jD, H, jE, eg, eh, jF, jG, cg, ei, be, ch, aB, ci, ej, ek, jH int32
	var cj, jI, el, ck, jJ, jK, jL, jM, jN, jO, cl, jP, jQ, jR, em, jS int32
	var bf, jT, jU, bg, jV, aC, jW, jX, jY, jZ, j0, z, j1, j2, j3, j4 int32
	var j5, j6, j7, j8, j9, aD, cm, cn, co, cp, cq, en, cr, cs, ka, kb int32
	var kc, kd, ke, kf, kg, ct, kh, ki, cu, I, kj, eo, kk, kl, cv, km int32
	var ep, eq, S, er, cw, cx, cy, kn, ko, cz, cA, cB, bh, cC, cD, kp int32
	var kq, es, kr, et, ks, eu, ev, ew, ex, kt, ku, kv, kw, kx, ky, A int32
	var kz, kA, kB, ey, kC, ad, kD, ez, kE, eA, s, B, kF, aE, J, kG int32
	var bi, kH, eB, eC, cE, kI, eD, kJ, kK, kL, kM, kN, cF, kO, eE, kP int32
	var kQ, kR, kS, kT, kU, kV, eF, kW, eG, kX, bj, kY, eH, eI, kZ, k0 int32
	var C, k1, eJ, eK, eL, k2, eM, k3, k4, k5, k6, k7, k8, k9, cG, la int32
	var lb, lc, cH, ld, cI, le, eN, lf, eO, aF, lg, bk, lh, li, lj, lk int32
	var ll, bl, lm, ln, lo, lp, o, ae, eP, bm, lq, lr, ls, lt, lu, lv int32
	var lw, bn, lx, ly, eQ, cJ, aG, lz, aH, cK, cL, aI, bo, eR, eS, eT int32
	var af, lA, lB, lC, eU, lD, lE, cM, lF, aJ, lG, lH, cN, lI, lJ, eV int32
	var bp, aK, lK, eW, eX, lL, lM, lN, cO, cP, cQ, lO, lP, lQ, lR, lS int32
	var lT, bq, lU, lV, lW, eY, lX, K, lY, lZ, l3, l4, l5, l6, eZ, l7 int32
	var l8, br, cR, l9, ma, mb, mc, md, me, mf, mg, e0, mh, mi, e1, mj int32
	var mk, ml, mm, mn, mo, mp, e2, mq, mr, ms, e3, mt, bs, mu, bt, mv int32
	var e4, cS, e5, cT, e6, bu, bv, mw, cU, mx, my, mz, mA, mB, cV, mC int32
	var mD, mE, aL, e7, e8, mF, mG, mH, mI, mJ, mK, mL, e9, mM, fa, mN int32
	var bw, bx, mO, fb, cW, mP, mQ, T, mR, cX, fc, mS, fd, fe, mT, mU int32
	var mV, mW, mX, mY, cY, mZ, m0, m1, ff, m2, cZ, m3, U, fg, m4, by int32
	var m5, fh, fi, fj, bz, m6, m7, m8, c0, m9, ag, aM, na, nb, fk, nc int32
	var nd, fl, V, aN, ne, nf, bA, ng, fm, nh, ni, c1, nj, bB, c2, c3 int32
	var c4, nk, fn, nl, nm, fo, fp, fq, fr, nn, no, c5, np, nq, nr, e int32
	var f, g, h, i, ns, nt, nu, nv, nw, nx, ah, ny, nz, nA int32
	var nB, L, fs, bC, bD, aO, nC, nD, W, ft, fu, N, c6, t, aP, bE int64
	var fv, bF, fw, D, fx, O, bG, aQ, nE, nF, X, fy, fz, P, c7, E int64
	var c8, fA, j int64
	bH = 0
	fB = m.G1
	if fB == 2 {
		goto J
	}
	ai = l0
	aj = l1
	u = l2
	c9 = bH
	da = bH
	L = 0
K:
	fL = m.G1
	if fL == 2 {
		goto L
	}
	d = bH
M:
	fS = m.G1
	if fS == 0 {
		goto N
	}
	aR = c9
	F = da
O:
	fU = m.G1
	if fU == 0 {
		goto P
	}
	aS = ai
	v = aR
Q:
	fV = m.G1
	if fV == 0 {
		goto R
	}
	al = aS
	am = aj
S:
	fX = m.G1
	if fX|am == 0 {
		w = al >> 1
		goto T
	}
	fY = m.G1
	dc = 0
	if base.B2i32(fY == dc)|base.B2i32(d == dc) != 0 {
		goto U
	}
	dd = al
V:
	w = dd
T:
	f1 = m.G1
	if f1 == 0 {
		goto W
	}
	aT = am
X:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 1) != 0 {
		goto Y
	}
	aV = w
Z:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(d == 2) != 0 {
		goto aa
	}
	dr = v
ab:
	an = aV
	Z = aT
	c = dr
f:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	k = u
ad:
	hO = m.G1
	if hO == 0 {
		goto ae
	}
	a0 = an
	bC = L
af:
	hP = m.G1
	if hP == 0 {
		goto ag
	}
	bV = a0
	aO = bC
ah:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(d == 4) != 0 {
		goto ai
	}
	bZ = bV
aj:
	in = m.G1
	if in == 0 {
		Q = bZ
		t = aO
		goto r
	}
	dR = bZ
	c6 = aO
ak:
	io = m.G1
	if io != 0 {
		goto al
	}
	dS = base.I32_wrap_i64(c6)
am:
	Q = dS
	t = c6
r:
	ip = m.G1
	if ip != 0 {
		goto an
	}
	a2 = base.B2i32(Q&1 == 0)
ao:
	iq = m.G1
	if iq == 0 {
		goto ap
	}
	b3 = a2
aq:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 5) != 0 {
		goto ar
	}
	d4 = Q
as:
	d5 = b3
	q = d4
at:
	jd = m.G1
	if jd != 0 {
		goto au
	}
	cc = base.B2i32(q == 0)
av:
	je = m.G1
	if je == 0 {
		goto aw
	}
	n = q
	cd = cc
ax:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(d == 6) != 0 {
		goto ay
	}
	bf = cd
az:
	jT = m.G1
	if jT == 0 {
		goto aA
	}
	bg = bf
	aP = t
aB:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
	ad = bg
aD:
	kD = m.G1
	if kD == 0 {
		goto aE
	}
	s = n
	B = ad
	D = aP
b:
	kF = m.G1
	if kF != 0 {
		goto aF
	}
	fx = base.I64_extend_i32_u(s)
aG:
	aE = s
	J = B
	O = fx
c:
	kG = m.G1
	if kG != 0 {
		goto aH
	}
	bi = base.B2i32(O&1 == 0)
aI:
	kH = m.G1
	if kH == 0 {
		goto aJ
	}
	cE = bi
	aQ = O
aK:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(d == 8) != 0 {
		goto aL
	}
	cI = cE
aM:
	le = m.G1
	if le == 0 {
		aF = cI
		E = aQ
		goto s
	}
	eN = cI
	c7 = aQ
aN:
	lf = m.G1
	if lf != 0 {
		goto aO
	}
	eO = base.I32_wrap_i64(c7)
aP:
	aF = eO
	E = c7
s:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(d == 9) != 0 {
		goto aQ
	}
	K = aF
aR:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(d == 10) != 0 {
		goto aS
	}
	bs = J
aT:
	mu = m.G1
	if mu == 0 {
		goto aU
	}
	bt = bs
aV:
	mv = m.G1
	if mv == 0 {
		goto aW
	}
	bu = K
	bv = bt
aX:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 11) != 0 {
		goto aY
	}
	cZ = bu
aZ:
	m3 = m.G1
	if m3 == 0 {
		V = cZ
		aN = bv
		goto d
	}
	U = cZ
	fg = bv
a0:
	m4 = m.G1
	if m4 != 0 {
		goto a1
	}
	by = base.B2i32(c == 0)
a2:
	m5 = m.G1
	if m5 == 0 {
		goto a3
	}
	bz = by
a4:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(d == 12) != 0 {
		goto a5
	}
	c0 = U
a6:
	m9 = m.G1
	if m9 == 0 {
		V = c0
		aN = bz
		goto d
	}
	ag = c0
	aM = bz
g:
	na = m.G1
	if na == 0 {
		goto a7
	}
a8:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(d == 13) != 0 {
		goto a9
	}
	fl = ag
ba:
	V = fl
	aN = aM
d:
	ne = m.G1
	if ne == 0 {
		goto bb
	}
	bA = aN
bc:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(d == 14) != 0 {
		goto bd
	}
	c1 = V
be:
	nj = m.G1
	if nj == 0 {
		goto bf
	}
	bB = c1
	c2 = bA
	c3 = k
	c4 = c
	c8 = E
bg:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(d == 15) != 0 {
		goto bh
	}
bi:
	nm = m.G1
	if nm == 0 {
		goto bj
	}
	fo = bB
	fp = c2
	fq = c3
	fr = c4
	fA = c8
bk:
	nn = m.G1
	if nn == 0 {
		goto bl
	}
	c5 = fo
bm:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(d == 16) != 0 {
		goto bn
	}
bo:
	nr = m.G1
	if nr == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 28
	fF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(Y)))
	fH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nB = *(*int64)(unsafe.Add(a, uint32(Y)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ai = fG
	aj = fK
	u = fH
	c9 = fI
	da = fJ
	L = nB
	goto K
a:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = i
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ah)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = F
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 28
	m.StepsLeft = b
	return 0
L:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	d = fR
	goto M
N:
	fT = m.G0
	db = fT - 16
	m.G0 = db
	aR = base.B2i32(2 <= uint32(ai))
	F = db
	goto O
P:
	if aR != 0 {
		bB = ai
		c2 = aj
		c3 = u
		c4 = aR
		c8 = L
		goto bg
	}
	aS = base.B2i32(ai == 0)
	v = 3
	goto Q
R:
	if aS != 0 {
		an = aS
		Z = aj
		c = v
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	fW = base.B2i32(ak == 2)
	if ak == 2 {
		an = ak
		Z = fW
		c = v
		goto f
	}
	al = ak
	am = base.B2i32(ak&1 == 0)
	goto S
U:
	m.StepsLeft = b - 1
	fZ = Fn5792(m, al)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		e = al
		f = am
		g = u
		h = v
		j = L
		i = 0
		goto a
	}
	dd = fZ
	goto V
W:
	if w < 0 {
		fo = w
		fp = am
		fq = u
		fr = v
		fA = L
		goto bk
	}
	de = base.B2i32(w == 0)
	if w == 0 {
		an = w
		Z = de
		c = v
		goto f
	}
	aT = de
	goto X
Y:
	f3 = m.G1
	if f3 == 2 {
		goto bq
	}
	aU = 10
	bI = w
br:
	ga = m.G1
	gb = m.G1
	if gb == 2 {
		goto bs
	}
	dg = 0
bt:
	if base.B2i32(ga == 0)|base.B2i32(dg == 0) != 0 {
		goto bu
	}
	dh = aU
bv:
	gk = m.G1
	if gk == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dk = 1
	gv = m.G1
	if gv == dk {
		e = w
		f = aT
		g = u
		h = v
		j = L
		i = dk
		goto a
	}
	aV = dj
	goto Z
bq:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(df)))
	f9 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	aU = f8
	bI = f9
	goto br
bx:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aU
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = bI
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 8
	dj = 0
	goto t
bs:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	dg = gh
	goto bt
bu:
	m.StepsLeft = b - 1
	gi = Fn5800(m, aU, bI)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto bx
	}
	dh = gi
	goto bv
bw:
	dj = dh
	goto t
aa:
	dl = 0
	gx = m.G1
	if gx == 2 {
		goto by
	}
	aW = 3
	bK = aV
	dm = dl
bz:
	gF = m.G1
	if gF == 2 {
		goto bA
	}
	dn = dl
bB:
	gM = m.G1
	if gM == 0 {
		goto bC
	}
	bL = dm
bD:
	gO = m.G1
	do = 0
	if base.B2i32(gO == do)|base.B2i32(dn == do) != 0 {
		goto bE
	}
	dp = aW
bF:
	gR = m.G1
	if gR == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	g1 = m.G1
	if g1 == 1 {
		e = aV
		f = aT
		g = u
		h = v
		j = L
		i = 2
		goto a
	}
	dr = dq
	goto ab
by:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 12
	gB = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gD = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aW = gC
	bK = gD
	dm = gE
	goto bz
bH:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aW
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bL
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 12
	dq = 0
	goto u
bA:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	dn = gL
	goto bB
bC:
	gN = *(*int32)(unsafe.Add(a, _consts[104]))
	bL = gN
	goto bD
bE:
	m.StepsLeft = b - 1
	gP = Fn6761(m, bL, aW, bK)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto bH
	}
	dp = gP
	goto bF
bG:
	dq = dp
	goto u
ac:
	ao = 0
	g3 = m.G1
	if g3 == 2 {
		goto bI
	}
	x = u
	aq = ao
	ar = ao
	ds = ao
	dt = ao
bJ:
	hd = m.G1
	if hd == 2 {
		goto bK
	}
	aX = ao
bL:
	hk = m.G1
	if hk == 0 {
		goto bM
	}
	aa = ds
	as = dt
bN:
	hm = m.G1
	if hm == 0 {
		goto bO
	}
	bN = aq
	at = ar
	au = aa
bP:
	ho = m.G1
	if ho == 0 {
		goto bQ
	}
	bP = bN
bR:
	hp = m.G1
	dx = 0
	if base.B2i32(hp == dx)|base.B2i32(aX == dx) != 0 {
		goto bS
	}
bT:
	hr = m.G1
	if hr == 0 {
		goto bU
	}
	dy = bP
bV:
	hs = m.G1
	if hs == 0 {
		goto bW
	}
	av = dy
	aw = at
	ax = au
h:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(aX == 1) != 0 {
		goto bX
	}
bY:
	hx = m.G1
	if hx == 0 {
		goto bZ
	}
	dB = av
	dC = aw
	dD = ax
b0:
	hy = m.G1
	if hy == 0 {
		goto b1
	}
	bQ = dB
b2:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(aX == 2) != 0 {
		goto b3
	}
b4:
	hD = m.G1
	if hD == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hN = m.G1
	if hN == 1 {
		e = an
		f = Z
		g = u
		h = c
		j = L
		i = 3
		goto a
	}
	k = dE
	goto ad
bI:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 20
	g7 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	x = g8
	aq = g9
	ar = hc
	ds = ha
	dt = hb
	goto bJ
i:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = bU
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = bS
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 20
	dE = 0
	goto v
bK:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	aX = hj
	goto bL
bM:
	hl = m.G0
	du = hl - 16
	m.G0 = du
	aa = base.B2i32(x == 0)
	as = du
	goto bN
bO:
	if aa != 0 {
		av = aq
		aw = ar
		ax = aa
		goto h
	}
	if x&3 != 0 {
		av = aq
		aw = ar
		ax = aa
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, uint32(x)))
	if hn&31 != 12 {
		av = aq
		aw = ar
		ax = aa
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dw = dv & -2
	bN = dw
	at = dv
	au = dw
	goto bP
bQ:
	aY = bN
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 18076992 {
		dy = aY
		goto bV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aY+52)))
	if bO != 0 {
		aY = bO
		goto b6
	}
	bP = bO
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3913(m, au, 18076992)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		bR = bP
		bS = at
		bT = au
		bU = 0
		goto i
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	dz = x + 20
	if at&1 == 0 {
		goto b7
	}
	aZ = dz
b8:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+28))))
	if hu&14336 == 6144 {
		dB = aZ
		dC = at
		dD = au
		goto b0
	}
	m.G0 = as + 16
	dE = aZ
	goto v
b7:
	ht = *(*int32)(unsafe.Add(a, uint32(dz)))
	aZ = ht
	goto b8
bX:
	m.StepsLeft = b - 1
	Fn3914(m, x, 16875815)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hw = m.G1
	if hw == dA {
		bR = av
		bS = aw
		bT = ax
		bU = dA
		goto i
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	hz = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	hA = Fn5948(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as))) = hA
	bQ = hz
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3887(m, bQ, 16992442, as)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		bR = bQ
		bS = dC
		bT = dD
		bU = 2
		goto i
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fs = *(*int64)(unsafe.Add(a, uint32(k)))
	a0 = base.B2i32(fs&1 == 0)
	bC = fs
	goto af
ag:
	if a0 != 0 {
		dR = a0
		c6 = bC
		goto ak
	}
	bD = bC >> 1
	dF = base.B2i32(2147483647 < uint64(bD+1073741824))
	if dF != 0 {
		bV = dF
		aO = bD
		goto ah
	}
	dG = 1
	Q = base.I32_wrap_i64(bD)<<(uint(dG)%32) | dG
	t = bD
	goto r
ai:
	dH = 0
	hR = m.G1
	if hR == 2 {
		goto b9
	}
	W = aO
	dI = dH
	ft = 0
ca:
	hX = m.G1
	if hX == 2 {
		goto cb
	}
	dJ = dH
cc:
	h4 = m.G1
	if h4 == 0 {
		goto cd
	}
	a1 = dI
	N = ft
ce:
	h6 = m.G1
	dL = 0
	if base.B2i32(h6 == dL)|base.B2i32(dJ == dL) != 0 {
		goto cf
	}
	y = a1
cg:
	h9 = m.G1
	if h9 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	im = m.G1
	if im == 1 {
		e = bV
		f = Z
		g = k
		h = c
		j = aO
		i = 4
		goto a
	}
	bZ = bY
	goto aj
b9:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 20
	hV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(hV)))
	nC = *(*int64)(unsafe.Add(a, uint32(bW)))
	nD = *(*int64)(unsafe.Add(a, uint32(bW)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	W = nC
	dI = hW
	ft = nD
	goto ca
ci:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = W
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(bX)+12)) = N
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 20
	bY = 0
	goto j
cb:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	dJ = h3
	goto cc
cd:
	if !(uint64(W+1073741824) <= 2147483647) {
		fu = W >> 63
		h5 = *(*int32)(unsafe.Add(a, _consts[78]))
		a1 = h5
		N = fu ^ W - fu
		goto ce
	}
	dK = 1
	bY = base.I32_wrap_i64(W)<<(uint(dK)%32) | dK
	goto j
cf:
	dM = 1
	m.StepsLeft = b - 1
	h7 = Fn3147(m, a1, 2, dM)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == dM {
		goto ci
	}
	y = h7
	goto cg
ch:
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if dN&16384 != 0 {
		goto cj
	}
	ia = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int64)(unsafe.Add(a, uint32(ia))) = N
	if 4294967296 <= uint64(N) {
		goto ck
	}
	dQ = base.B2i32(base.I32_wrap_i64(N) != 0)
cl:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = dQ
cm:
	if W < 0 {
		goto cn
	}
co:
	bY = y
	goto j
cj:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = N
	if base.I32_wrap_i64(N) != 0 {
		goto cp
	}
	dO = 0
cq:
	if 4294967296 <= uint64(N) {
		goto cr
	}
	dP = dO
cs:
	*(*int32)(unsafe.Add(a, uint32(y))) = dN&-16744449 | dP
	goto cm
cp:
	dO = 32768
	goto cq
cr:
	dP = 65536
	goto cs
ck:
	dQ = 2
	goto cl
cn:
	ib = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ib & -8193
	goto co
al:
	dS = dR
	goto am
an:
	a2 = Z
	goto ao
ap:
	if a2 != 0 {
		dV = a2
		goto w
	}
	b0 = Q >> 1
	b1 = 1000000000
	b2 = base.I32_div_s(b0, b1)
	dT = base.B2i32(b2*b1 != b0)
	if b2*b1 != b0 {
		dV = dT
		goto w
	}
	dU = 1
	d5 = dT
	q = b2<<(uint(dU)%32) | dU
	goto at
w:
	b3 = dV
	goto aq
ar:
	b4 = 0
	is = m.G1
	if is == 2 {
		goto ct
	}
	p = Q
	G = 2000000001
	dW = b4
	dX = b4
cu:
	iB = m.G1
	if iB == 2 {
		goto cv
	}
	az = b4
cw:
	iI = m.G1
	if iI == 0 {
		goto cx
	}
	a4 = dW
	a5 = dX
cy:
	iK = m.G1
	if iK == 0 {
		goto cz
	}
	b6 = a4
cA:
	iL = m.G1
	d1 = 0
	if base.B2i32(iL == d1)|base.B2i32(az == d1) != 0 {
		goto cB
	}
	b7 = G
cC:
	iO = m.G1
	if iO == 0 {
		cb = b7
		goto x
	}
	r = b7
	a6 = b6
k:
	iP = m.G1
	if iP != 0 {
		goto cD
	}
	aA = base.B2i32(r == 0)
cE:
	iQ = m.G1
	if iQ == 0 {
		goto cF
	}
	a7 = r
cG:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(az == 1) != 0 {
		goto cH
	}
	b9 = a7
cI:
	iV = m.G1
	if iV == 0 {
		cb = b9
		goto x
	}
	R = b9
l:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(az == 2) != 0 {
		goto cJ
	}
	ca = p
cK:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(az == 3) != 0 {
		goto cL
	}
	d2 = R
cM:
	cb = d2
x:
	i2 = m.G1
	if i2 == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jc = m.G1
	if jc == 1 {
		e = Q
		f = b3
		g = k
		h = c
		j = t
		i = 5
		goto a
	}
	d4 = d3
	goto as
ct:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 16
	iw = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(a3)))
	iy = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p = ix
	G = iA
	dW = iy
	dX = iz
	goto cu
e:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = bb
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = a5
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 16
	d3 = 0
	goto y
cv:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	az = iH
	goto cw
cx:
	iJ = m.G0
	b5 = iJ - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = G
	a4 = base.B2i32(p == 0)
	a5 = b5
	goto cy
cz:
	if a4 != 0 {
		r = G
		a6 = a4
		goto k
	}
	dY = p & 3
	if dY != 0 {
		r = G
		a6 = dY
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	d0 = base.B2i32(dZ&31 != 14)
	if dZ&31 != 14 {
		r = G
		a6 = d0
		goto k
	}
	b6 = d0
	goto cA
cB:
	m.StepsLeft = b - 1
	iM = Fn3399(m, p, G)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		a8 = p
		a9 = G
		ba = b6
		bb = 0
		goto e
	}
	b7 = iM
	goto cC
cD:
	aA = a6
	goto cE
cF:
	if aA != 0 {
		R = r
		goto l
	}
	if r&3 != 0 {
		R = r
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(r)))
	if iR&31 != 4 {
		R = r
		goto l
	}
	a7 = a5 + 12
	goto cG
cH:
	b8 = 1
	m.StepsLeft = b - 1
	iT = Fn8603(m, p, 3729, b8, a7)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == b8 {
		a8 = p
		a9 = a7
		ba = aA
		bb = b8
		goto e
	}
	b9 = iT
	goto cI
cJ:
	m.StepsLeft = b - 1
	iX = Fn5983(m, p, 15, 16850819, 16831423)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		a8 = p
		a9 = R
		ba = aA
		bb = 2
		goto e
	}
	ca = iX
	goto cK
cL:
	m.StepsLeft = b - 1
	i0 = Fn6770(m, ca, R)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		a8 = ca
		a9 = R
		ba = aA
		bb = 3
		goto e
	}
	d2 = i0
	goto cM
cN:
	m.G0 = a5 + 16
	d3 = cb
	goto y
au:
	cc = d5
	goto av
aw:
	if cc != 0 {
		l = q
		goto m
	}
	if q&3 != 0 {
		l = q
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(q)))
	if jf&31 != 15 {
		l = q
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	jg = base.B2i32(d6 != 3)
	if d6 != 3 {
		s = q
		B = jg
		D = t
		goto b
	}
	jh = *(*int32)(unsafe.Add(a, uint32(q+12)))
	l = jh
m:
	d7 = 0
	d8 = base.B2i32(l&1 == d7)
	if d8 == d7 {
		goto cO
	}
	ji = base.B2i32(l == 0)
	if l == 0 {
		s = l
		B = ji
		D = t
		goto b
	}
	d9 = l & 2
	if d9 != 0 {
		s = l
		B = d9
		D = t
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	eb = base.B2i32(ea&31 != 10)
	if ea&31 != 10 {
		s = l
		B = eb
		D = t
		goto b
	}
	n = l
	cd = eb
	goto ax
cO:
	aE = l
	J = d8
	O = base.I64_extend_i32_s(l)
	goto c
ay:
	ce = 0
	jk = m.G1
	if jk == 2 {
		goto cP
	}
	bd = n
	ab = ce
	ec = ce
cQ:
	js = m.G1
	if js == 2 {
		goto cR
	}
	ed = ce
cS:
	jz = m.G1
	if jz == 0 {
		goto cT
	}
	ac = ec
cU:
	jB = m.G1
	ef = 0
	if base.B2i32(jB == ef)|base.B2i32(ed == ef) != 0 {
		goto cV
	}
	H = bd
cW:
	jE = m.G1
	if jE == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jS = m.G1
	if jS == 1 {
		e = n
		f = cd
		g = k
		h = c
		j = t
		i = 6
		goto a
	}
	bf = em
	goto az
cP:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 12
	jo = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(cf)))
	jq = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	bd = jp
	ab = jr
	ec = jq
	goto cQ
cY:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = 0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = bd
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = ac
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 12
	em = 0
	goto z
cR:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	ed = jy
	goto cS
cT:
	jA = m.G0
	ee = jA - 16
	m.G0 = ee
	ac = ee
	goto cU
cV:
	m.StepsLeft = b - 1
	jC = Fn5989(m, bd)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cY
	}
	H = jC
	goto cW
cX:
	if H&1 != 0 {
		goto cZ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if eh&16384 == 0 {
		goto c0
	}
	cg = H + 12
	ei = int32(uint32(eh)>>15) & 511
c1:
	be = cg
	ch = ei<<2 + cg
c2:
	aB = ch
	ci = be - ch
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aB) <= uint32(be) {
		goto c4
	}
	ej = 4
	ek = aB - ej
	jH = *(*int32)(unsafe.Add(a, uint32(ek)))
	if jH == 0 {
		aB = ek
		ci = ci + ej
		goto c3
	}
c4:
	if aB == be {
		goto c5
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	el = base.I32_clz(jI)
	if ab != 0 {
		goto c6
	}
c7:
	ck = 0 - (ci + int32(uint32(el)>>3))
A:
	m.G0 = ac + 16
	em = ck
	goto z
cZ:
	eg = H >> 31
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = H>>1 ^ eg - eg
	be = ac + 12
	ch = ac + 16
	goto c2
c0:
	jF = *(*int32)(unsafe.Add(a, uint32(H+16)))
	jG = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cg = jF
	ei = jG
	goto c1
c5:
	cj = 0
	if ab == cj {
		ck = cj
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ck = cj
	goto A
c6:
	*(*int32)(unsafe.Add(a, uint32(ab))) = el & 7
	goto c7
aA:
	jU = base.B2i32(8 < uint32(bf))
	if 8 < uint32(bf) {
		s = n
		B = jU
		D = t
		goto b
	}
	bg = F + 8
	aP = 1
	goto aB
aC:
	aC = 0
	jW = m.G1
	if jW == 2 {
		goto c8
	}
	aD = n
	cm = bg
	cn = 1
	co = 8
	cp = aC
	cq = 64
	en = aC
	cr = aC
	cs = aC
c9:
	ka = m.G1
	if ka == 2 {
		goto da
	}
	ct = aC
db:
	kh = m.G1
	if kh == 0 {
		goto dc
	}
	I = en
dd:
	kj = m.G1
	eo = 0
	if base.B2i32(kj == eo)|base.B2i32(ct == eo) != 0 {
		goto de
	}
	cv = aD
df:
	km = m.G1
	if km == 0 {
		goto dg
	}
	bh = cv
	cC = cr
	cD = cs
dh:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(ct == 1) != 0 {
		goto di
	}
	et = bh
dj:
	ks = m.G1
	if ks == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kC = m.G1
	if kC == 1 {
		e = n
		f = bg
		g = k
		h = c
		j = aP
		i = 7
		goto a
	}
	ad = ey
	goto aD
c8:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 36
	j0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(z)))
	j2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	j5 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	j6 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	j7 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	j8 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	j9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aD = j1
	cm = j9
	cn = j2
	co = j3
	cp = j4
	cq = j5
	en = j6
	cr = j7
	cs = j8
	goto c9
C:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = ex
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(A))) = eu
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cq
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = ev
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = ew
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 36
	ey = 0
	goto B
da:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	ct = kg
	goto db
dc:
	ki = m.G0
	cu = ki - 16
	m.G0 = cu
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = aD
	I = cu
	goto dd
de:
	m.StepsLeft = b - 1
	kk = Fn5989(m, aD)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		eu = aD
		ev = cr
		ew = cs
		ex = 0
		goto C
	}
	cv = kk
	goto df
dg:
	ep = I + 12
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(ep))) = cv
	eq = 1
	S = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if S&eq != 0 {
		goto dl
	}
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if cx&8192 != 0 {
		goto dm
	}
	cy = -1
dn:
	if cx&16384 == 0 {
		goto do
	}
	cz = int32(uint32(cx)>>15) & 511
	cA = cy
	cB = S + 12
D:
	bh = cB
	cC = cz
	cD = cA
	goto dh
dl:
	er = 1
	cw = S >> 31
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = S>>(uint(er)%32) ^ cw - cw
	cz = eq
	cA = cw | er
	cB = I + 8
	goto D
dm:
	cy = 1
	goto dn
do:
	kn = *(*int32)(unsafe.Add(a, uint32(S+12)))
	ko = *(*int32)(unsafe.Add(a, uint32(S+16)))
	cz = kn
	cA = cy
	cB = ko
	goto D
di:
	m.StepsLeft = b - 1
	kq = Fn3167(m, cD, bh, cC, cm, cn, co, cp, cq)
	a = m.M
	b = m.StepsLeft
	es = 1
	kr = m.G1
	if kr == es {
		eu = bh
		ev = cC
		ew = cD
		ex = es
		goto C
	}
	et = kq
	goto dj
dk:
	m.G0 = I + 16
	ey = et
	goto B
aE:
	switch ad + 1 {
	case 0:
		goto dp
	case 1:
		aE = n
		J = ad
		O = aP
		goto c
	default:
	}
	kE = base.B2i32(ad != 1)
	if ad != 1 {
		s = n
		B = kE
		D = aP
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(F)+8))
	eA = base.B2i32(4611686018427387903 < uint64(bF))
	if 4611686018427387903 < uint64(bF) {
		s = n
		B = eA
		D = bF
		goto b
	}
	fw = 1
	aE = n
	J = eA
	O = bF<<(uint(fw)%64) | fw
	goto c
dp:
	bE = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ez = base.B2i32(4611686018427387904 < uint64(bE))
	if 4611686018427387904 < uint64(bE) {
		s = n
		B = ez
		D = bE
		goto b
	}
	fv = 1
	aE = n
	J = ez
	O = fv - bE<<(uint(fv)%64)
	goto c
aF:
	fx = D
	goto aG
aH:
	bi = aE
	goto aI
aJ:
	if bi != 0 {
		eN = bi
		c7 = O
		goto aN
	}
	bG = O >> 1
	eB = base.B2i32(2147483647 < uint64(bG+1073741824))
	if eB != 0 {
		cE = eB
		aQ = bG
		goto aK
	}
	eC = 1
	aF = base.I32_wrap_i64(bG)<<(uint(eC)%32) | eC
	E = bG
	goto s
aL:
	eD = 0
	kJ = m.G1
	if kJ == 2 {
		goto dq
	}
	X = aQ
	eE = eD
	fy = 0
dr:
	kP = m.G1
	if kP == 2 {
		goto ds
	}
	eF = eD
dt:
	kW = m.G1
	if kW == 0 {
		goto du
	}
	bj = eE
	P = fy
dv:
	kY = m.G1
	eH = 0
	if base.B2i32(kY == eH)|base.B2i32(eF == eH) != 0 {
		goto dw
	}
	C = bj
dx:
	k1 = m.G1
	if k1 == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ld = m.G1
	if ld == 1 {
		e = cE
		f = J
		g = k
		h = c
		j = aQ
		i = 8
		goto a
	}
	cI = cH
	goto aM
dq:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 20
	kN = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(kN)))
	nE = *(*int64)(unsafe.Add(a, uint32(cF)))
	nF = *(*int64)(unsafe.Add(a, uint32(cF)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	X = nE
	eE = kO
	fy = nF
	goto dr
dz:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = 0
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = X
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(cG)+12)) = P
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 20
	cH = 0
	goto n
ds:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	eF = kV
	goto dt
du:
	if !(uint64(X+1073741824) <= 2147483647) {
		fz = X >> 63
		kX = *(*int32)(unsafe.Add(a, _consts[78]))
		bj = kX
		P = fz ^ X - fz
		goto dv
	}
	eG = 1
	cH = base.I32_wrap_i64(X)<<(uint(eG)%32) | eG
	goto n
dw:
	eI = 1
	m.StepsLeft = b - 1
	kZ = Fn3147(m, bj, 2, eI)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == eI {
		goto dz
	}
	C = kZ
	goto dx
dy:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if eJ&16384 != 0 {
		goto dA
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int64)(unsafe.Add(a, uint32(k2))) = P
	if 4294967296 <= uint64(P) {
		goto dB
	}
	eM = base.B2i32(base.I32_wrap_i64(P) != 0)
dC:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = eM
dD:
	if X < 0 {
		goto dE
	}
dF:
	cH = C
	goto n
dA:
	*(*int64)(unsafe.Add(a, uint32(C+12))) = P
	if base.I32_wrap_i64(P) != 0 {
		goto dG
	}
	eK = 0
dH:
	if 4294967296 <= uint64(P) {
		goto dI
	}
	eL = eK
dJ:
	*(*int32)(unsafe.Add(a, uint32(C))) = eJ&-16744449 | eL
	goto dD
dG:
	eK = 32768
	goto dH
dI:
	eL = 65536
	goto dJ
dB:
	eM = 2
	goto dC
dE:
	k3 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k3 & -8193
	goto dF
aO:
	eO = eN
	goto aP
aQ:
	bk = 0
	lh = m.G1
	if lh == 2 {
		goto dK
	}
	o = aF
	ae = c
	eP = bk
	bm = bk
dL:
	lq = m.G1
	if lq == 2 {
		goto dM
	}
	bn = bk
dN:
	lx = m.G1
	if lx == 0 {
		goto dO
	}
	cJ = bk
	aG = eP
dP:
	lz = m.G1
	if lz == 0 {
		goto dQ
	}
	eT = cJ
	af = bm
dR:
	lA = m.G1
	if lA == 0 {
		goto dS
	}
dT:
	lC = m.G1
	eU = 0
	if base.B2i32(lC == eU)|base.B2i32(bn == eU) != 0 {
		goto dU
	}
	cM = af
dV:
	lF = m.G1
	if lF == 0 {
		bp = o
		aK = cM
		goto o
	}
	aJ = cM
p:
	lG = m.G1
	if lG == 0 {
		goto dW
	}
dX:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(bn == 1) != 0 {
		goto dY
	}
	eV = aJ
dZ:
	bp = o
	aK = eV
o:
	lK = m.G1
	if lK == 0 {
		goto d0
	}
	eW = bp
	eX = aK
d1:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(bn == 2) != 0 {
		goto d2
	}
d3:
	lN = m.G1
	if lN == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lX = m.G1
	if lX == 1 {
		e = aF
		f = J
		g = k
		h = c
		j = E
		i = 9
		goto a
	}
	K = eY
	goto aR
dK:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 16
	ll = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ln = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	o = lm
	ae = ln
	eP = lp
	bm = lo
	goto dL
q:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = cQ
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cO
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = aG
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 16
	eY = 0
	goto E
dM:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	bn = lw
	goto dN
dO:
	ly = m.G0
	eQ = ly - 16
	m.G0 = eQ
	cJ = base.B2i32(ae&1 == 0)
	aG = eQ
	goto dP
dQ:
	if cJ != 0 {
		eS = bm
		goto F
	}
	aH = ae >> 1
	if aH == 0 {
		eW = o
		eX = bm
		goto d1
	}
	cK = 1
	if o&cK == 0 {
		eS = cK
		goto F
	}
	cL = o >> 1
	if base.B2i32(cL == -1073741824)&base.B2i32(aH == -1) != 0 {
		bp = cL
		aK = cK
		goto o
	}
	aI = base.I32_rem_s(cL, aH)
	if 0 < aH {
		goto d5
	}
	if aI <= 0 {
		bo = aI
		goto G
	}
d6:
	bo = aI + aH
G:
	eR = 1
	bp = bo
	aK = bo<<(uint(eR)%32) | eR
	goto o
F:
	eT = base.B2i32(o == 0)
	af = eS
	goto dR
d5:
	if aI < 0 {
		goto d6
	}
	bo = aI
	goto G
dS:
	if eT != 0 {
		aJ = af
		goto p
	}
	if o&3 != 0 {
		aJ = af
		goto p
	}
	lB = *(*int32)(unsafe.Add(a, uint32(o)))
	if lB&31 != 10 {
		aJ = af
		goto p
	}
	goto dT
dU:
	m.StepsLeft = b - 1
	lD = Fn3217(m, o, ae)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		cO = o
		cP = af
		cQ = 0
		goto q
	}
	cM = lD
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(aG))) = ae
	goto dX
dY:
	cN = 1
	m.StepsLeft = b - 1
	lI = Fn8516(m, o, 37, cN, aG)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == cN {
		cO = o
		cP = aJ
		cQ = cN
		goto q
	}
	eV = lI
	goto dZ
d0:
	m.G0 = aG + 16
	eY = aK
	goto E
d2:
	m.StepsLeft = b - 1
	Fn5767(m)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		cO = eW
		cP = eX
		cQ = 2
		goto q
	}
	goto d3
d4:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	lZ = m.G1
	if lZ == 2 {
		goto d7
	}
	br = K
	cR = 1
d8:
	l9 = m.G1
	ma = m.G1
	if ma == 2 {
		goto d9
	}
	e0 = 0
ea:
	if base.B2i32(l9 == 0)|base.B2i32(e0 == 0) != 0 {
		goto eb
	}
	e1 = br
ec:
	mj = m.G1
	if mj == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mt = m.G1
	if mt == 1 {
		e = K
		f = J
		g = k
		h = c
		j = E
		i = 10
		goto a
	}
	bs = e3
	goto aT
d7:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 8
	l6 = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	l8 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	br = l7
	cR = l8
	goto d8
ee:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = 0
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = br
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = cR
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 8
	e3 = 0
	goto H
d9:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	e0 = mg
	goto ea
eb:
	m.StepsLeft = b - 1
	mh = Fn3018(m, br, cR)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto ee
	}
	e1 = mh
	goto ec
ed:
	e3 = e1
	goto H
aU:
	if bs != 0 {
		V = K
		aN = bs
		goto d
	}
	bt = base.B2i32(K&c&1 == 0)
	goto aV
aW:
	if bt != 0 {
		U = K
		fg = bt
		goto a0
	}
	e4 = 1
	cS = c>>(uint(e4)%32) - K>>(uint(e4)%32)
	e5 = 0
	cT = base.B2i32(cS+1073741824 < e5)
	if cT != e5 {
		bu = cS
		bv = cT
		goto aX
	}
	e6 = 1
	V = cS<<(uint(e6)%32) | e6
	aN = cT
	goto d
aY:
	cU = 0
	mx = m.G1
	if mx == 2 {
		goto ef
	}
	aL = bu
	e7 = cU
	e8 = cU
eg:
	mF = m.G1
	if mF == 2 {
		goto eh
	}
	e9 = cU
ei:
	mM = m.G1
	if mM == 0 {
		goto ej
	}
	bw = e7
	bx = e8
ek:
	mO = m.G1
	fb = 0
	if base.B2i32(mO == fb)|base.B2i32(e9 == fb) != 0 {
		goto el
	}
	T = bw
em:
	mR = m.G1
	if mR == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m2 = m.G1
	if m2 == 1 {
		e = bu
		f = bv
		g = k
		h = c
		j = E
		i = 11
		goto a
	}
	cZ = ff
	goto aZ
ef:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 12
	mB = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(cV)))
	mD = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	aL = mC
	e7 = mD
	e8 = mE
	goto eg
eo:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = 0
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aL
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = bx
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	ff = 0
	goto I
eh:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	e9 = mL
	goto ei
ej:
	fa = aL >> 31
	mN = *(*int32)(unsafe.Add(a, _consts[78]))
	bw = mN
	bx = fa ^ aL - fa
	goto ek
el:
	cW = 1
	m.StepsLeft = b - 1
	mP = Fn3147(m, bw, cW, cW)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == cW {
		goto eo
	}
	T = mP
	goto em
en:
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	if cX&16384 != 0 {
		goto ep
	}
	mS = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = bx
	fd = cX
	fe = 1
eq:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = fe
	if aL < 0 {
		goto er
	}
es:
	ff = T
	goto I
ep:
	fc = cX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	fd = fc
	fe = bx
	goto eq
er:
	*(*int32)(unsafe.Add(a, uint32(T))) = fd & -8193
	goto es
a1:
	by = fg
	goto a2
a3:
	if by != 0 {
		ag = U
		aM = by
		goto g
	}
	fh = c & 3
	if fh != 0 {
		ag = U
		aM = fh
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	fj = base.B2i32(fi&31 != 10)
	if fi&31 != 10 {
		ag = U
		aM = fj
		goto g
	}
	bz = fj
	goto a4
a5:
	m.StepsLeft = b - 1
	m7 = Fn3209(m, c, U)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		e = U
		f = bz
		g = k
		h = c
		j = E
		i = 12
		goto a
	}
	c0 = m7
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	goto a8
a9:
	fk = 1
	m.StepsLeft = b - 1
	nc = Fn8516(m, c, 45, fk, F)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == fk {
		e = ag
		f = aM
		g = k
		h = c
		j = E
		i = 13
		goto a
	}
	fl = nc
	goto ba
bb:
	nf = *(*int32)(unsafe.Add(a, _consts[105]))
	bA = nf
	goto bc
bd:
	fm = 1
	m.StepsLeft = b - 1
	nh = Fn8188(m, bA, k, V, fm)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == fm {
		e = V
		f = bA
		g = k
		h = c
		j = E
		i = 14
		goto a
	}
	c1 = nh
	goto be
bf:
	m.G0 = F + 16
	m.StepsLeft = b
	return c1
bh:
	fn = 1
	m.StepsLeft = b - 1
	Fn8492(m, bB, 0, fn)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == fn {
		e = bB
		f = c2
		g = c3
		h = c4
		j = c8
		i = 15
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	no = *(*int32)(unsafe.Add(a, _consts[29]))
	c5 = no
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3887(m, c5, 16844493, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		e = c5
		f = fp
		g = fq
		h = fr
		j = fA
		i = 16
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8322(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dy, dz, dA, dB, dC, v, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var c, bL, bM, ag, bN, bO, bP, g, ah, dM, dN, dO, dP, dQ, dR, dS int32
	var h, dT, dU, bQ, aN, E, dV, bR, aO, bS, L, ai, aj, ak, dW, al int32
	var dX, bT, N, dY, dZ, d0, d1, d2, am, d3, d4, d5, d6, an, bU, bV int32
	var bW, d7, d8, d9, ea, eb, ec, ed, bX, ee, ef, aP, bY, bZ, b0, b1 int32
	var b2, eg, ao, eh, b3, ap, b4, aq, ei, b5, ej, b6, b7, b8, b9, ca int32
	var ek, aQ, aR, el, cb, em, en, eo, ep, eq, er, es, et, ar, eu, ev int32
	var ew, ex, aS, ey, ez, F, cc, aT, O, as, eA, cd, ce, aU, cf, aV int32
	var t, aW, aX, aY, i, eB, eC, cg, aZ, ch, ci, P, u, d, e, eD int32
	var eE, a0, eF, eG, eH, eI, eJ, cj, eK, eL, ck, cl, eM, eN, eO, eP int32
	var eQ, eR, eS, cm, eT, eU, cn, eV, at, au, eW, eX, co, av, eY, cp int32
	var eZ, e0, cq, a1, e1, e2, e3, e4, e5, e6, e7, cr, e8, e9, fa, cs int32
	var ct, fb, y, fc, fd, cu, a2, a3, a4, fe, ff, fg, cv, a5, aw, fh int32
	var cw, G, C, fi, cx, fj, fk, fl, fm, H, fn, fo, fp, fq, fr, I int32
	var fs, ft, fu, fv, fw, fx, a6, ax, a7, cy, cz, cA, fy, fz, fA, fB int32
	var fC, fD, fE, cB, fF, fG, a8, fH, fI, cC, cD, ay, a9, ba, bb, bc int32
	var fJ, cE, cF, fK, fL, cG, fM, fN, fO, fP, fQ, fR, fS, J, fT, fU int32
	var fV, cH, fW, f, fX, fY, fZ, f0, az, f1, f2, bd, f3, f4, f5, f6 int32
	var f7, cI, f8, f9, cJ, cK, ga, gb, gc, gd, ge, gf, gg, cL, gh, gi int32
	var cM, gj, aA, aB, gk, gl, cN, aC, gm, cO, gn, gp, cP, be, gq, gr int32
	var gs, gt, gu, gv, gw, cQ, gx, gy, gz, cR, gA, z, gB, gC, cS, bf int32
	var bg, bh, gD, gE, gF, cT, bi, A, gG, cU, gH, Q, w, gI, gJ, gK int32
	var gL, cV, cW, bj, gM, bk, cX, bl, cY, gN, aD, gO, bm, gP, gQ, cZ int32
	var R, gR, gS, gT, c0, c1, c2, c3, gU, c4, c5, bn, bo, gV, S, gW int32
	var gX, gY, gZ, g0, T, g1, g2, g3, g4, g5, bp, U, c6, c7, c8, g6 int32
	var g7, g8, g9, ha, hb, hc, aE, hd, he, c9, hf, D, bq, hg, V, hh int32
	var br, da, hi, bs, bt, aF, db, hj, aG, W, hk, dc, hl, hm, bu, hn int32
	var aH, dd, ho, aI, hp, hq, de, hr, df, dg, hs, ht, hu, hv, hw, hx int32
	var bv, bw, bx, hy, hz, hA, hB, hC, hD, X, hE, hF, hG, hH, dh, Y int32
	var aJ, Z, hI, K, by, hJ, di, aK, bz, bA, bB, bC, bD, hK, dj, aL int32
	var dk, bE, dl, dm, hL, hM, aa, ab, ac, ad, ae, af, hN, hO, aM, hP int32
	var hQ, bF, hR, dn, hS, bG, hT, do, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var dp, h2, h3, h4, h5, h6, h7, h8, dq, h9, dr, ds, bH, bI, B, bJ int32
	var ia, ib, ic, id, dt, du, bK, ie, dv, ig, ih, dw, ii, ij, ik, il int32
	var im, dx, in, io, ip, iq, ir, is, it, j, k, l, n, o, p, q int32
	var r, iu, iv, iw, ix, iy, iz, x, iA, iB, iC int32
	var iD int64
	_, _ = hq, hv
	s = 0
	dy = m.G1
	if dy == 2 {
		goto B
	}
	c = l0
	bL = s
	bM = s
	ag = s
	bN = s
	bO = s
	bP = s
	g = s
	ah = s
C:
	dM = m.G1
	if dM == 2 {
		goto D
	}
	h = s
E:
	dT = m.G1
	if dT == 0 {
		goto F
	}
	aN = bM
	E = bO
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	L = bL
	ai = aN
	aj = bN
	ak = bP
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	al = L
K:
	dX = m.G1
	bT = 0
	if base.B2i32(dX == bT)|base.B2i32(h == bT) != 0 {
		goto L
	}
M:
	aS = al
l:
	ey = m.G1
	if ey == 0 {
		goto N
	}
	t = aS
	aW = ai
	aX = ag
	aY = aj
	i = ak
O:
	eB = m.G1
	if eB == 0 {
		goto P
	}
	P = aW
	u = aX
	d = aY
	e = ah
Q:
	eD = m.G1
	if eD|P == 0 {
		a5 = P
		aw = c + 16
		goto m
	}
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 1) != 0 {
		goto R
	}
	y = t
S:
	fc = m.G1
	if fc == 0 {
		goto T
	}
	a4 = P
U:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(h == 2) != 0 {
		goto V
	}
	cv = y
W:
	a5 = a4
	aw = cv
m:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	G = aw
	C = a5
Y:
	fi = m.G1
	if C != 0 {
		goto Z
	}
	cx = 1
aa:
	if cx != 0 {
		goto ab
	}
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	f = G
ae:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
ag:
	fZ = m.G1
	if fZ == 0 {
		goto ah
	}
	az = C
ai:
	f1 = m.G1
	if f1|az == 0 {
		bi = u
		A = c + 16
		goto n
	}
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(h == 6) != 0 {
		goto aj
	}
	z = az
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	bh = u
am:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(h == 7) != 0 {
		goto an
	}
	cT = z
ao:
	bi = bh
	A = cT
n:
	gG = m.G1
	if gG == 0 {
		goto ap
	}
	Q = bi
	w = g
aq:
	gI = m.G1
	if gI == 0 {
		goto ar
	}
as:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
f:
	gL = m.G1
	if gL == 0 {
		goto au
	}
	bo = f
av:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 9) != 0 {
		goto aw
	}
ax:
	dh = bo
	Y = A
	aJ = Q
	Z = w
ay:
	hI = m.G1
	if hI == 0 {
		goto az
	}
	aK = dh
	bz = Y
	bA = aJ
	bB = d
	bC = Z
	bD = e
aA:
	hK = m.G1
	if hK == 0 {
		goto aB
	}
	dj = aK
	aL = bz
	dk = bA
	bE = bB
	dl = bC
	dm = bD
aC:
	hL = m.G1
	if hL == 0 {
		goto aD
	}
aE:
	aa = dj
	ab = aL
	ac = dk
	ad = bE
	ae = dl
	af = dm
d:
	hN = m.G1
	if hN == 0 {
		goto aF
	}
	do = aa
aG:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(h == 10) != 0 {
		goto aH
	}
b:
	it = m.G1
	if it == 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b
	return
B:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 36
	dC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	dE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = dD
	bL = dL
	bM = dE
	ag = dF
	bN = dG
	bO = dH
	bP = dI
	g = dJ
	ah = dK
	goto C
a:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = r
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 36
	m.StepsLeft = b
	return
D:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	h = dS
	goto E
F:
	dU = m.G0
	bQ = dU - 16
	m.G0 = bQ
	aN = base.B2i32(c == 0)
	E = bQ
	goto G
H:
	if aN != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aO
	bS = *(*int32)(unsafe.Add(a, _consts[31]))
	L = base.B2i32(bR&256 == aO)
	ai = int32(uint32(bR) >> 8)
	aj = base.B2i32(bS == aO)
	ak = bS
	goto I
J:
	if L != 0 {
		aS = L
		goto l
	}
	if ak != 0 {
		aS = L
		goto l
	}
	al = E + 12
	goto K
L:
	N = 0
	dY = m.G1
	if dY == 2 {
		goto aK
	}
	an = al
	bU = N
	bV = N
	bW = N
aL:
	d7 = m.G1
	if d7 == 2 {
		goto aM
	}
	bX = N
aN:
	ee = m.G1
	if ee == 0 {
		goto aO
	}
	b3 = N
	ap = bU
	b4 = bV
	aq = bW
aP:
	ei = m.G1
	if ei == 0 {
		goto aQ
	}
	aR = b4
aR:
	el = m.G1
	cb = 0
	if base.B2i32(el == cb)|base.B2i32(bX == cb) != 0 {
		goto aS
	}
o:
	en = m.G1
	if en == 0 {
		goto aT
	}
p:
	ex = m.G1
	if ex == 1 {
		j = al
		k = ai
		l = ag
		n = aj
		o = ak
		p = g
		q = ah
		r = 0
		goto a
	}
	goto M
aK:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 16
	d2 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(am)))
	d4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = d3
	bU = d6
	bV = d4
	bW = d5
	goto aL
aU:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ap
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	goto p
aM:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bX = ed
	goto aN
aO:
	ef = m.G0
	aP = ef - 16
	m.G0 = aP
	bY = *(*int32)(unsafe.Add(a, _consts[32]))
	bZ = *(*int32)(unsafe.Add(a, _consts[31]))
	if bZ != 0 {
		ao = bZ
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		ao = b1
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	ao = eg
q:
	eh = *(*int32)(unsafe.Add(a, uint32(bY+44)))
	b3 = base.B2i32(ao != eh)
	ap = aP
	b4 = ao
	aq = bY
	goto aP
aQ:
	if b3 == 0 {
		goto aV
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[31]))
	if b7 != 0 {
		aQ = b7
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = b8
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, uint32(b8+28)))
	if ca == b9 {
		aQ = b9
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	aQ = ek
r:
	aR = aQ
	goto aR
aV:
	b5 = aq + 48
	ej = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = ej + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	*(*int32)(unsafe.Add(a, uint32(an))) = b6
	goto o
aS:
	m.StepsLeft = b - 1
	Fn8976(m, aR, aq, an)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto aU
	}
	goto o
aT:
	m.G0 = ap + 16
	goto p
N:
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ez
	cc = ag
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = F | 2048
	if F != aT {
		goto aX
	}
	cd = cc
	ce = aT
aY:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 == 5 {
		goto aZ
	}
	aV = aU
a0:
	t = aV
	aW = base.B2i32(aV&31 != 26)
	aX = cd
	aY = ce
	i = ai & aj
	goto O
aX:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == O {
		goto a1
	}
	as = O
a2:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	eA = base.B2i32(F != O)
	if F != O {
		F = O
		cc = as
		goto aW
	}
	cd = as
	ce = eA
	goto aY
a1:
	as = aT
	goto a2
aZ:
	cf = aU & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	aV = cf
	goto a0
P:
	if aW == 0 {
		goto a3
	}
a4:
	cg = c + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = aZ | 134217728
	ci = base.B2i32(t&30 != 2)
	if t&30 != 2 {
		dj = t
		aL = cg
		dk = ci
		bE = ch
		dl = g
		dm = aZ
		goto aC
	}
	P = base.B2i32(t&16384 == 0)
	u = ci
	d = ch
	e = aZ
	goto Q
a3:
	eC = base.B2i32(t&127002 != 53274)
	if t&127002 != 53274 {
		aK = t
		bz = eC
		bA = aX
		bB = aY
		bC = g
		bD = ah
		goto aA
	}
	goto a4
R:
	a0 = 0
	eF = m.G1
	if eF == 2 {
		goto a5
	}
	ck = a0
	cl = a0
a6:
	eM = m.G1
	if eM == 2 {
		goto a7
	}
	cm = a0
a8:
	eT = m.G1
	if eT == 0 {
		goto a9
	}
	at = ck
	au = cl
ba:
	eW = m.G1
	if eW == 0 {
		goto bb
	}
	av = at
bc:
	eY = m.G1
	cp = 0
	if base.B2i32(eY == cp)|base.B2i32(cm == cp) != 0 {
		goto bd
	}
	cq = av
be:
	a1 = cq
s:
	e1 = m.G1
	if e1 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ct = 1
	fb = m.G1
	if fb == ct {
		j = t
		k = P
		l = u
		n = d
		o = i
		p = g
		q = e
		r = ct
		goto a
	}
	y = cs
	goto S
a5:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 8
	eJ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	eL = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = eK
	cl = eL
	goto a6
bg:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = av
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = au
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	cs = 0
	goto t
a7:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cm = eS
	goto a8
a9:
	eU = m.G0
	cn = eU - 16
	m.G0 = cn
	eV = *(*int32)(unsafe.Add(a, _consts[106]))
	at = eV
	au = cn
	goto ba
bb:
	if at == 0 {
		goto bh
	}
	eX = *(*int32)(unsafe.Add(a, _consts[107]))
	if eX == 0 {
		a1 = at
		goto s
	}
	co = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = co
	av = co
	goto bc
bh:
	a1 = 18712896
	goto s
bd:
	m.StepsLeft = b - 1
	eZ = Fn8755(m, av)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bg
	}
	cq = eZ
	goto be
bf:
	m.G0 = au + 16
	cs = a1
	goto t
T:
	fd = base.B2i32(y == 0)
	if y == 0 {
		a3 = fd
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if cu != 0 {
		a3 = cu
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if a2 != 0 {
		a3 = a2
		goto g
	}
	a5 = a2
	aw = c + 16
	goto m
g:
	a4 = a3
	goto U
V:
	m.StepsLeft = b - 1
	ff = Fn3287(m, c, y)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = y
		k = a4
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 2
		goto a
	}
	cv = ff
	goto W
X:
	cw = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	G = cw
	C = base.B2i32(cw == 0)
	goto Y
Z:
	cx = fi
	goto aa
ab:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(h == 3) != 0 {
		goto bi
	}
bj:
	fl = m.G1
	if fl == 0 {
		dh = G
		Y = C
		aJ = u
		Z = g
		goto ay
	}
	goto ac
bi:
	m.StepsLeft = b - 1
	Fn8322(m, G)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		j = G
		k = C
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 3
		goto a
	}
	goto bj
ad:
	H = 0
	fn = m.G1
	if fn == 2 {
		goto bk
	}
	a6 = c
	ax = H
	a7 = H
	cy = H
	cz = H
	cA = H
bl:
	fy = m.G1
	if fy == 2 {
		goto bm
	}
	cB = H
bn:
	fF = m.G1
	if fF == 0 {
		goto bo
	}
	ay = ax
	a9 = a7
	ba = cy
	bb = cz
	bc = cA
bp:
	fJ = m.G1
	cE = 0
	if base.B2i32(fJ == cE)|base.B2i32(cB == cE) != 0 {
		goto bq
	}
	cG = ay
br:
	fM = m.G1
	if fM == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fW = m.G1
	if fW == 1 {
		j = G
		k = C
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 4
		goto a
	}
	f = cH
	goto ae
bk:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 24
	fr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(I)+20))
	a6 = fs
	ax = ft
	a7 = fu
	cy = fx
	cz = fv
	cA = fw
	goto bl
bt:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ba
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 24
	cH = 0
	goto u
bm:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cB = fE
	goto bn
bo:
	fG = m.G0
	a8 = fG - 16
	m.G0 = a8
	fH = *(*int32)(unsafe.Add(a, _consts[108]))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH+ax&524287*20+17))))
	cC = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cC
	if a7 != 0 {
		goto bu
	}
	cD = 53274
bv:
	ay = ax & -1610612737
	a9 = cD
	ba = cC
	bb = a8
	bc = fI<<2 + 12
	goto bp
bu:
	cD = 53530
	goto bv
bq:
	cF = 1
	m.StepsLeft = b - 1
	fK = Fn4353(m, ba, a6, a9, ay, cF, bc)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == cF {
		goto bt
	}
	cG = fK
	goto br
bs:
	m.G0 = bb + 16
	cH = cG
	goto u
af:
	m.StepsLeft = b - 1
	Fn8322(m, f)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = f
		k = C
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 5
		goto a
	}
	goto ag
ah:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	az = base.B2i32(f0&64 == 0)
	goto ai
aj:
	bd = 0
	f3 = m.G1
	if f3 == 2 {
		goto bw
	}
	cJ = bd
	cK = bd
bx:
	ga = m.G1
	if ga == 2 {
		goto by
	}
	cL = bd
bz:
	gh = m.G1
	if gh == 0 {
		goto bA
	}
	aA = cJ
	aB = cK
bB:
	gk = m.G1
	if gk == 0 {
		goto bC
	}
	aC = aA
bD:
	gm = m.G1
	cO = 0
	if base.B2i32(gm == cO)|base.B2i32(cL == cO) != 0 {
		goto bE
	}
	cP = aC
bF:
	be = cP
v:
	gq = m.G1
	if gq == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gA = m.G1
	if gA == 1 {
		j = f
		k = az
		l = u
		n = d
		o = i
		p = g
		q = e
		r = 6
		goto a
	}
	z = cR
	goto ak
bw:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = f8
	cK = f9
	goto bx
bH:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aC
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = aB
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	cR = 0
	goto w
by:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cL = gg
	goto bz
bA:
	gi = m.G0
	cM = gi - 16
	m.G0 = cM
	gj = *(*int32)(unsafe.Add(a, _consts[106]))
	aA = gj
	aB = cM
	goto bB
bC:
	if aA == 0 {
		goto bI
	}
	gl = *(*int32)(unsafe.Add(a, _consts[107]))
	if gl == 0 {
		be = aA
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cN
	aC = cN
	goto bD
bI:
	be = 18712896
	goto v
bE:
	m.StepsLeft = b - 1
	gn = Fn8755(m, aC)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto bH
	}
	cP = gn
	goto bF
bG:
	m.G0 = aB + 16
	cR = be
	goto w
al:
	gC = base.B2i32(z == 0)
	if z == 0 {
		bg = gC
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if cS != 0 {
		bg = cS
		goto h
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if bf != 0 {
		bg = bf
		goto h
	}
	bi = bf
	A = c + 16
	goto n
h:
	bh = bg
	goto am
an:
	m.StepsLeft = b - 1
	gE = Fn3287(m, c, z)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		j = f
		k = z
		l = bh
		n = d
		o = i
		p = g
		q = e
		r = 7
		goto a
	}
	cT = gE
	goto ao
ap:
	cU = A + 8
	gH = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = f
	Q = base.B2i32(f == 0)
	w = gH
	goto aq
ar:
	if Q != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn4361(m, c, f)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		j = f
		k = A
		l = Q
		n = d
		o = i
		p = w
		q = e
		r = 8
		goto a
	}
	goto f
au:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cV
	if w == cV {
		bn = f
		goto x
	}
	cW = base.B2i32(f == w)
	if f == w {
		bn = cW
		goto x
	}
	bj = 0
	gM = m.G0
	bk = gM - 16
	m.G0 = bk
	cX = *(*int32)(unsafe.Add(a, _consts[31]))
	if cX == bj {
		goto bJ
	}
	aD = cX
bK:
	if aD != 0 {
		goto bL
	}
bM:
	bm = aD
y:
	m.StepsLeft = b - 1
	gP = Fn4342(m, bm)
	a = m.M
	b = m.StepsLeft
	cZ = gP
bN:
	R = *(*int32)(unsafe.Add(a, uint32(w&-65536)))
	gR = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if gR != 0 {
		goto bO
	}
bP:
	iD = *(*int64)(unsafe.Add(a, uint32(R+8)))
	gT = *(*int32)(unsafe.Add(a, uint32(R+4)))
	c0 = base.I32_wrap_i64(int64(uint64(iD*base.I64_extend_i32_u(w-gT)) >> 48))
	c1 = int32(1) << (uint(c0) % 32)
	c2 = R + int32(uint32(c0)>>3)&8188 + 1596
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c1&c3 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3 & int32(int64(c1)^int64(int32(-1)))
	gU = *(*int32)(unsafe.Add(a, uint32(R+36)))
	c4 = gU + 512
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5 - 1
i:
	m.G0 = bk + 16
	bn = cW
x:
	bo = bn
	goto av
bQ:
	gQ = *(*int32)(unsafe.Add(a, uint32(aD+328)))
	cZ = gQ
	goto bN
bJ:
	bl = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bl
	if bl == 0 {
		bm = bj
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bl+28)))
	if cY == 0 {
		bm = bj
		goto y
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	aD = gN
	goto bK
bL:
	gO = *(*int32)(unsafe.Add(a, _consts[35]))
	if gO == 0 {
		goto bQ
	}
	goto bM
bO:
	gS = *(*int32)(unsafe.Add(a, uint32(R+36)))
	if gS != cZ {
		goto i
	}
	goto bP
aw:
	S = 0
	gW = m.G1
	if gW == 2 {
		goto bR
	}
	bp = c
	U = A
	c6 = S
	c7 = S
	c8 = S
bS:
	g6 = m.G1
	if g6 == 2 {
		goto bT
	}
	aE = S
bU:
	hd = m.G1
	if hd == 0 {
		goto bV
	}
	D = c6
	bq = c7
bW:
	hg = m.G1
	if hg == 0 {
		goto bX
	}
	bt = bq
	aF = c8
	db = S
bY:
	hj = m.G1
	if hj == 0 {
		goto bZ
	}
	aG = bt
	W = aF
b0:
	hk = m.G1
	dc = 0
	if base.B2i32(hk == dc)|base.B2i32(aE == dc) != 0 {
		goto b1
	}
	bu = aG
b2:
	hn = m.G1
	if hn == 0 {
		df = bu
		dg = W
		goto b3
	}
	aH = bu
	dd = W
b4:
	ho = m.G1
	if ho != 0 {
		goto b5
	}
	aI = D + 15
b6:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(aE == 1) != 0 {
		goto b7
	}
b8:
	df = aH
	dg = aI
b3:
	hs = m.G1
	if hs == 0 {
		goto b9
	}
ca:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(aE == 2) != 0 {
		goto cb
	}
e:
	hx = m.G1
	if hx == 0 {
		goto cc
	}
z:
	hH = m.G1
	if hH == 1 {
		j = bo
		k = A
		l = Q
		n = d
		o = i
		p = w
		q = e
		r = 9
		goto a
	}
	goto ax
bR:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 20
	g0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(T)))
	g2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bp = g1
	U = g2
	c6 = g5
	c7 = g3
	c8 = g4
	goto bS
j:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = bx
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = D
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 20
	goto z
bT:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	aE = hc
	goto bU
bV:
	he = m.G0
	c9 = he - 16
	m.G0 = c9
	hf = *(*int32)(unsafe.Add(a, uint32(U+12)))
	D = c9
	bq = hf
	goto bW
bX:
	if bq != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V == 0 {
		goto e
	}
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(hh)
	if V&3 != 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if br&31 != 26 {
		goto k
	}
	if br&127002 == 53274 {
		goto k
	}
	if br&131072 != 0 {
		goto cd
	}
	da = 1610612736
ce:
	bs = da
cf:
	bt = bs
	aF = V
	db = base.B2i32(bs&67108864 == 0)
	goto bY
k:
	hi = *(*int32)(unsafe.Add(a, uint32(V+8)))
	bs = hi
	goto cf
cd:
	da = 1879048193
	goto ce
bZ:
	if db != 0 {
		aH = bt
		dd = aF
		goto b4
	}
	aG = aF + 12
	W = D + 15
	goto b0
b1:
	m.StepsLeft = b - 1
	hl = Fn7370(m, aG, 4583, W)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bv = aG
		bw = W
		bx = 0
		goto j
	}
	bu = hl
	goto b2
b5:
	aI = dd
	goto b6
b7:
	m.StepsLeft = b - 1
	hq = Fn7302(m, aH, 4584, aI)
	a = m.M
	b = m.StepsLeft
	de = 1
	hr = m.G1
	if hr == de {
		bv = aH
		bw = aI
		bx = de
		goto j
	}
	goto b8
b9:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(D)+15)))
	if ht != 1 {
		goto e
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	hv = Fn8361(m, bp, U)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		bv = df
		bw = dg
		bx = 2
		goto j
	}
	goto e
cc:
	m.G0 = D + 16
	goto z
az:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&31 != 26 {
		goto A
	}
	if K&127002 == 53274 {
		goto A
	}
	if e&268435456 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K & -131078
	aa = K
	ab = Y
	ac = aJ
	ad = d
	ae = Z
	af = e
	goto d
A:
	by = c + 8
	hJ = *(*int32)(unsafe.Add(a, uint32(by)))
	di = hJ & 1677197312
	*(*int32)(unsafe.Add(a, uint32(by))) = di | d&-1677197313
	aa = by
	ab = Y
	ac = di
	ad = d
	ae = Z
	af = e
	goto d
cg:
	*(*int32)(unsafe.Add(a, uint32(c))) = K | 131072
	aa = K
	ab = Y
	ac = aJ
	ad = d
	ae = Z
	af = e
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aa = aK
	ab = bz
	ac = bA
	ad = bB
	ae = bC
	af = bD
	goto d
aD:
	hM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bE&-1677197313 | hM&1677197312
	goto aE
aF:
	hO = *(*int32)(unsafe.Add(a, _consts[31]))
	if base.B2i32(hO == 0)&i != 0 {
		goto ch
	}
ci:
	bG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bG == 0 {
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hT&8223 != 8194 {
		goto b
	}
	do = bG
	goto aG
ch:
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	hP = *(*int32)(unsafe.Add(a, uint32(aM+184)))
	hQ = *(*int32)(unsafe.Add(a, uint32(aM+44)))
	if hP == hQ {
	}
	bF = aM + 48
	hR = *(*int32)(unsafe.Add(a, uint32(bF)))
	dn = hR - 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dn
	*(*int32)(unsafe.Add(a, uint32(E+12))) = dn
	hS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hS == 0 {
		goto cj
	}
ck:
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(aM+44))) = 0
	goto ck
aH:
	hV = m.G1
	if hV == 2 {
		goto cl
	}
	dp = 0
cm:
	h2 = m.G1
	if h2 == 2 {
		goto cn
	}
	dq = s
co:
	h9 = m.G1
	if h9 == 0 {
		goto cp
	}
	ds = dp
cq:
	bI = c
	bJ = ds
	bH = bI
	B = bJ
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	ib = m.G1
	if ib != 0 {
		goto cs
	}
	ic = *(*int32)(unsafe.Add(a, uint32(B)))
	if ic&10240 != 8192 {
		goto c
	}
	id = *(*int32)(unsafe.Add(a, uint32(B+68)))
	if id != bH {
		goto c
	}
	dt = B & 3
ct:
	if dt != 0 {
		goto cu
	}
	du = 1
cv:
	bK = 0
	ie = m.G1
	if base.B2i32(ie == bK)|base.B2i32(dq == bK) != 0 {
		goto cw
	}
	dv = bK
cx:
	if dv != 0 {
		goto cy
	}
cz:
	ih = m.G1
	if ih == 0 {
		goto cA
	}
c:
	is = m.G1
	if is == 1 {
		j = do
		k = ab
		l = ac
		n = ad
		o = i
		p = ae
		q = af
		r = 10
		goto a
	}
	goto b
cl:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	dp = h1
	goto cm
cB:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + dx
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = B
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + dx
	goto c
cn:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dq = h8
	goto co
cp:
	dr = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if dr == 0 {
		goto c
	}
	ds = dr
	goto cq
cs:
	dt = bH
	goto ct
cu:
	du = ia
	goto cv
cw:
	dv = du
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn8322(m, B)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cB
	}
	goto cz
cA:
	dw = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dw != 0 {
		bI = B
		bJ = dw
		bH = bI
		B = bJ
		goto cr
	}
	goto c
aI:
	m.G0 = E + 16
	goto aJ
}
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ch, ci, cj, ck, cl, l, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var d, f, ad, c, h, bc, bd, be, aE, cv, cw, cx, cy, cz, cA, cB int32
	var i, cC, cD, aF, B, g, ae, cE, bf, cF, cG, e, cH, af, cI, F int32
	var cJ, cK, cL, aG, ag, j, cM, cN, aH, cO, cP, cQ, cR, cS, aI, cT int32
	var cU, cV, aJ, bg, bh, cW, cX, cY, cZ, c0, c1, c2, bi, c3, c4, aK int32
	var c5, ah, aL, ai, c6, bj, c7, c8, aM, c9, da, bk, db, dc, dd, de int32
	var df, dg, aN, dh, di, dj, bl, bm, dk, G, dl, bn, bo, bp, dm, dn int32
	var aj, do, aO, aP, aQ, dp, dq, dr, ds, dt, du, dv, dw, ak, dx, dy int32
	var dz, dA, dB, dC, dD, bq, dE, dF, al, dG, br, dH, dI, bs, dJ, dK int32
	var dL, dM, dN, dO, bt, dP, dQ, dR, dS, dT, aR, dU, k, dV, dW, H int32
	var dX, bu, dY, dZ, d0, d1, d2, bv, d3, d4, aS, aT, d5, d6, d7, d8 int32
	var d9, ea, eb, aU, ec, ed, I, ee, bw, ef, eg, aV, eh, bx, ei, ej int32
	var by, ek, bz, bA, el, bB, bC, em, en, eo, ep, eq, er, bD, es, et int32
	var eu, bE, ev, aW, ew, ex, aX, bF, J, am, an, ey, bG, ez, eA, eB int32
	var eC, aY, ao, eD, aZ, ap, eE, bH, aq, bI, bJ, eF, eG, bK, Q, R int32
	var S, a0, eH, eI, eJ, eK, bL, ar, eL, a1, eM, eN, eO, eP, eQ, eR int32
	var K, eS, eT, eU, eV, eW, eX, bM, y, T, z, U, V, eY, eZ, e0 int32
	var e1, e2, e3, e4, W, e5, e6, bN, bO, e7, bP, bQ, bR, bS, e8, a2 int32
	var e9, bT, A, fa, fb, bU, bV, fc, fd, L, fe, ff, as, N, fg, fh int32
	var bW, fi, X, fj, at, bX, bY, bZ, fk, a3, a4, au, a5, fl, fm, b0 int32
	var b1, b2, b3, b4, fn, b5, b6, a6, b7, b8, fo, fp, a7, fq, fr, fs int32
	var av, aw, ax, ay, az, aA, ft, fu, fv, fw, fx, fy, O, fz, fA, fB int32
	var fC, n, C, D, E, fD, a8, fE, aB, aC, aD, fF, fG, fH, a9, fI int32
	var b9, ca, cb, Y, Z, aa, ab, P, ac, fJ, cc, cd, ce, cf, ba, cg int32
	var fK, fL, bb, fM, fN, fO, o, p, q, r, s, t, u, v, fP, fQ int32
	var fR, fS, fT, fU, w, fV, fW, fX int32
	_ = ex
	x = 0
	ch = m.G1
	if ch == 2 {
		goto l
	}
	d = l0
	f = l1
	ad = l2
	c = l3
	h = l4
	bc = x
	bd = x
	be = x
	aE = x
m:
	cv = m.G1
	if cv == 2 {
		goto n
	}
	i = x
o:
	cC = m.G1
	if cC == 0 {
		goto p
	}
	B = bc
	g = bd
	ae = be
q:
	cE = m.G1
	bf = 0
	if base.B2i32(cE == bf)|base.B2i32(i == bf) != 0 {
		goto r
	}
	e = ae
s:
	cH = m.G1
	if cH != 0 {
		goto t
	}
	af = base.B2i32(e == 0)
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	ag = B
	j = af
w:
	cM = m.G1
	if cM|h == 0 {
		goto x
	}
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	G = ag
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	aP = h
	aQ = G
B:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	k = aQ
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	H = aP
F:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	aW = c
H:
	ew = m.G1
	if ew == 0 {
		goto I
	}
	J = f
	am = aW
	an = H
J:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	eA = m.G1
	if eA == 0 {
		goto M
	}
	Q = J
	R = am
	S = an
	a0 = k
N:
	eH = m.G1
	if eH|R == 0 {
		ar = Q >> 1
		goto O
	}
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(i == 5) != 0 {
		goto P
	}
	bL = a0
Q:
	ar = bL
O:
	eL = m.G1
	if eL != 0 {
		goto R
	}
	a1 = 1
S:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 6) != 0 {
		goto T
	}
U:
	n = a1
	C = R
	D = S
	E = ar
b:
	fD = m.G1
	if fD == 0 {
		goto V
	}
	aB = C
	aC = D
	aD = E
W:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(i == 7) != 0 {
		goto X
	}
	a9 = n
Y:
	fI = m.G1
	if fI == 0 {
		goto Z
	}
	ca = d
	cb = aD
aa:
	Y = ca
	Z = a9
	aa = aB
	ab = aC
	P = cb
	ac = j
c:
	fJ = m.G1
	if fJ == 0 {
		goto ab
	}
	cc = Y
	cd = Z
	ce = aa
	cf = ab
	ba = P
	cg = ac
ac:
	fK = m.G1
	if fK == 0 {
		goto ad
	}
	bb = cc
ae:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 8) != 0 {
		goto af
	}
ag:
	fO = m.G1
	if fO == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 36
	cl = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = cm
	f = cu
	ad = cn
	c = co
	h = cp
	bc = cq
	bd = cr
	be = cs
	aE = ct
	goto m
a:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = v
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 36
	m.StepsLeft = b
	return 0
n:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	i = cB
	goto o
p:
	cD = m.G0
	aF = cD - 48
	m.G0 = aF
	B = -1
	g = aF
	ae = aF + 40
	goto q
r:
	m.StepsLeft = b - 1
	cF = Fn8509(m, f, 157, ae)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		o = d
		p = f
		q = c
		r = h
		s = B
		t = ae
		u = aE
		v = 0
		goto a
	}
	e = cF
	goto s
t:
	af = aE
	goto u
v:
	if af != 0 {
		Y = d
		Z = f
		aa = c
		ab = h
		P = B
		ac = af
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if F == 0 {
		Y = d
		Z = f
		aa = c
		ab = h
		P = B
		ac = F
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cJ&15 == 7 {
		Y = d
		Z = f
		aa = c
		ab = h
		P = B
		ac = F
		goto c
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cK&16 != 0 {
		Y = d
		Z = f
		aa = c
		ab = h
		P = B
		ac = F
		goto c
	}
	if c&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	cL = Fn7835(m, c)
	a = m.M
	b = m.StepsLeft
	aG = cL
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aG
	ag = aG
	j = F
	goto w
ai:
	aG = c<<8 | 14
	goto aj
x:
	n = 1
	C = c
	D = h
	E = ag
	goto b
y:
	aH = 0
	cO = m.G1
	if cO == 2 {
		goto ak
	}
	aJ = e
	bg = aH
	bh = aH
al:
	cW = m.G1
	if cW == 2 {
		goto am
	}
	bi = aH
an:
	c3 = m.G1
	if c3 == 0 {
		goto ao
	}
	ah = aJ
	aL = bg
	ai = bh
ap:
	c6 = m.G1
	bj = 0
	if base.B2i32(c6 == bj)|base.B2i32(bi == bj) != 0 {
		goto aq
	}
	aM = ah
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bm = 1
	dk = m.G1
	if dk == bm {
		o = d
		p = f
		q = c
		r = h
		s = ag
		t = e
		u = j
		v = bm
		goto a
	}
	G = bl
	goto z
ak:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aI)))
	cU = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = cT
	bg = cV
	bh = cU
	goto al
at:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ah
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aL
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	bl = 0
	goto f
am:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bi = c2
	goto an
ao:
	c4 = m.G0
	aK = c4 - 16
	m.G0 = aK
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	ah = c5
	aL = aK + 12
	ai = aK
	goto ap
aq:
	m.StepsLeft = b - 1
	c7 = Fn6317(m, ah, aL)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto at
	}
	aM = c7
	goto ar
as:
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.G0 = ai + 16
	if aM != da {
		goto au
	}
	bk = 0
av:
	bl = bk ^ aM
	goto f
au:
	bk = -1
	goto av
A:
	if 3 <= G {
		cc = d
		cd = f
		ce = c
		cf = h
		ba = G
		cg = j
		goto ac
	}
	bn = base.B2i32(G == 1)
	if bn == 0 {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, _consts[31]))
	if bo == 0 {
		goto ax
	}
	aj = bo
ay:
	do = *(*int32)(unsafe.Add(a, uint32(aj+312)))
	aO = base.B2i32(do != 2)
	if aO == 0 {
		goto az
	}
	aP = aO
	aQ = aj
	goto B
aw:
	n = 2
	C = c
	D = bn
	E = G
	goto b
ax:
	bp = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bp
	dm = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	aj = dn
	goto ay
az:
	n = 1
	C = c
	D = aO
	E = aj
	goto b
C:
	dq = m.G1
	if dq == 2 {
		goto aA
	}
	ak = e
aB:
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	bq = 0
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
	al = ak
aF:
	dG = m.G1
	br = 0
	if base.B2i32(dG == br)|base.B2i32(bq == br) != 0 {
		goto aG
	}
	bs = al
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dU = m.G1
	if dU == 1 {
		o = d
		p = f
		q = c
		r = aP
		s = aQ
		t = e
		u = j
		v = 2
		goto a
	}
	k = aR
	goto D
aA:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ak = dw
	goto aB
aJ:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bt
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = al
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bt
	aR = 0
	goto e
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bq = dD
	goto aD
aE:
	if ak != 0 {
		dF = *(*int32)(unsafe.Add(a, uint32(ak+8)))
		al = dF
		goto aF
	}
	aR = 2
	goto e
aG:
	m.StepsLeft = b - 1
	dH = Fn6342(m, al)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aJ
	}
	bs = dH
	goto aH
aI:
	aR = bs
	goto e
E:
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	H = dW
	goto F
G:
	bu = 0
	dY = m.G1
	if dY == 2 {
		goto aK
	}
	aS = c
	aT = bu
aL:
	d5 = m.G1
	if d5 == 2 {
		goto aM
	}
	aU = bu
aN:
	ec = m.G1
	if ec == 0 {
		goto aO
	}
	I = aS
aP:
	ee = m.G1
	bw = 0
	if base.B2i32(ee == bw)|base.B2i32(aU == bw) != 0 {
		goto aQ
	}
	aV = aT
aR:
	eh = m.G1
	if aV != 0 {
		goto aS
	}
	bx = 1
aT:
	if bx != 0 {
		goto aU
	}
	bA = I
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ev = m.G1
	if ev == 1 {
		o = d
		p = f
		q = c
		r = H
		s = k
		t = e
		u = j
		v = 3
		goto a
	}
	aW = bE
	goto H
aK:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 8
	d2 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aS = d3
	aT = d4
	goto aL
h:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bC
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = I
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bE = 0
	goto g
aM:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aU = eb
	goto aN
aO:
	m.StepsLeft = b - 1
	ed = Fn7820(m, aS)
	a = m.M
	b = m.StepsLeft
	I = ed
	goto aP
aQ:
	m.StepsLeft = b - 1
	ef = Fn7562(m, I)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bB = aT
		bC = 0
		goto h
	}
	aV = ef
	goto aR
aS:
	bx = eh
	goto aT
aU:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aU == 1) != 0 {
		goto aX
	}
	bz = I
aY:
	bA = bz
	goto aV
aX:
	m.StepsLeft = b - 1
	ej = Fn7549(m, I)
	a = m.M
	b = m.StepsLeft
	by = 1
	ek = m.G1
	if ek == by {
		bB = aV
		bC = by
		goto h
	}
	bz = ej
	goto aY
aW:
	bE = bA
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aW
	ex = base.B2i32(H&8223 == 8194)
	if H&8223 == 8194 {
		goto aZ
	}
	aX = 35
a0:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aX
	if H&8223 == 8194 {
		goto a1
	}
	bF = f
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bF
	J = 1
	am = g + 16
	an = aX
	goto J
aZ:
	aX = 46
	goto a0
a1:
	bF = ad
	goto a2
K:
	bG = 1
	m.StepsLeft = b - 1
	Fn3898(m, bG, 16826693, am)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bG {
		o = d
		p = J
		q = am
		r = an
		s = k
		t = e
		u = j
		v = 4
		goto a
	}
	goto L
M:
	eB = base.B2i32(k == 2)
	if k == 2 {
		n = J
		C = eB
		D = an
		E = k
		goto b
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if eC&32 == 0 {
		goto a3
	}
	aZ = k + 12
	ap = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eE = base.B2i32(ap == 2)
	if ap == 2 {
		n = J
		C = aZ
		D = eE
		E = ap
		goto b
	}
	bH = aZ
	aq = ap
a4:
	bI = aq + 16
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if eF&32 != 0 {
		goto a5
	}
	bK = bI
a6:
	Q = bJ
	R = base.B2i32(bJ&1 == 0)
	S = bK
	a0 = aq
	goto N
a3:
	aY = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ao = *(*int32)(unsafe.Add(a, uint32(aY)))
	eD = base.B2i32(ao != 2)
	if ao != 2 {
		bH = aY
		aq = ao
		goto a4
	}
	n = J
	C = aY
	D = eD
	E = ao
	goto b
a5:
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = eG
	goto a6
P:
	m.StepsLeft = b - 1
	eJ = Fn5792(m, Q)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		o = d
		p = Q
		q = R
		r = S
		s = a0
		t = e
		u = j
		v = 5
		goto a
	}
	bL = eJ
	goto Q
R:
	a1 = Q
	goto S
T:
	eN = m.G1
	if eN == 2 {
		goto a7
	}
	bM = x
	y = x
	T = S
	z = 1
	U = 16873473
	V = ar
a8:
	eY = m.G1
	if eY == 2 {
		goto a9
	}
	W = x
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
	bT = 0
	A = bM
bc:
	fa = m.G1
	if fa == 0 {
		goto bd
	}
be:
	fb = m.G1
	bU = 0
	if base.B2i32(fb == bU)|base.B2i32(W == bU) != 0 {
		goto bf
	}
	L = U
bg:
	fe = m.G1
	if fe == 0 {
		goto bh
	}
	as = T
	N = V
bi:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(W == 1) != 0 {
		goto bj
	}
	X = as
bk:
	fj = m.G1
	if fj == 0 {
		goto bl
	}
	au = y
	a5 = z
bm:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(W == 2) != 0 {
		goto bn
	}
bo:
	b0 = au
	b1 = X
	b2 = a5
	b3 = L
	b4 = N
bp:
	fn = m.G1
	if fn == 0 {
		goto bq
	}
	b5 = b0
	b6 = b1
	a6 = b2
	b7 = b3
	b8 = b4
br:
	fo = m.G1
	if fo == 0 {
		goto bs
	}
	a7 = a6
bt:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(W == 3) != 0 {
		goto bu
	}
bv:
	fs = m.G1
	if fs == 0 {
		goto bw
	}
i:
	fC = m.G1
	if fC == 1 {
		o = d
		p = a1
		q = R
		r = S
		s = ar
		t = e
		u = j
		v = 6
		goto a
	}
	goto U
a7:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 24
	eR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	eT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bM = eX
	y = eW
	T = eT
	z = eS
	U = eV
	V = eU
	goto a8
d:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aA
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 24
	goto i
a9:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	W = e4
	goto ba
bb:
	e6 = m.G0
	bN = 16
	bO = e6 - bN
	m.G0 = bO
	e7 = m.G0
	bP = *(*int32)(unsafe.Add(a, _consts[31]))
	if bP != 0 {
		a2 = bP
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(e7-bN)+12)) = bQ
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+28)))
	if bS == bR {
		a2 = bR
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	a2 = e8
j:
	e9 = *(*int32)(unsafe.Add(a, uint32(a2+312)))
	bT = base.B2i32(e9 == 2)
	A = bO
	goto bc
bd:
	if bT != 0 {
		b0 = y
		b1 = T
		b2 = z
		b3 = U
		b4 = V
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	goto be
bf:
	bV = 0
	m.StepsLeft = b - 1
	fc = Fn3894(m, bV, T, V, U, y)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		av = y
		aw = T
		ax = z
		ay = U
		az = V
		aA = bV
		goto d
	}
	L = fc
	goto bg
bh:
	ff = *(*int32)(unsafe.Add(a, _consts[110]))
	as = ff
	N = A + 12
	goto bi
bj:
	m.StepsLeft = b - 1
	fh = Fn7354(m, as, z, N)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fi = m.G1
	if fi == bW {
		av = y
		aw = as
		ax = z
		ay = L
		az = N
		aA = bW
		goto d
	}
	X = fh
	goto bk
bl:
	if X == 0 {
		b5 = y
		b6 = X
		a6 = z
		b7 = L
		b8 = N
		goto br
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if at == 0 {
		a3 = z
		a4 = 2
		goto k
	}
	bX = 0
	bY = base.B2i32(at&1 == bX)
	if bY == bX {
		goto bx
	}
	m.StepsLeft = b - 1
	fk = Fn7835(m, at)
	a = m.M
	b = m.StepsLeft
	a3 = bY
	a4 = fk
k:
	au = a4
	a5 = a3
	goto bm
bx:
	bZ = at << 8
	a3 = bZ
	a4 = bZ | 14
	goto k
bn:
	m.StepsLeft = b - 1
	Fn3896(m, L, au)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		av = au
		aw = X
		ax = a5
		ay = L
		az = N
		aA = 2
		goto d
	}
	goto bo
bq:
	m.G0 = A + 16
	goto i
bs:
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	fp = *(*int32)(unsafe.Add(a, _consts[29]))
	a7 = fp
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3887(m, a7, 16904449, A)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		av = b5
		aw = b6
		ax = a7
		ay = b7
		az = b8
		aA = 3
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	a8 = d + 80
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	aB = fE
	aC = g + 32
	aD = a8
	goto W
X:
	m.StepsLeft = b - 1
	fG = Fn8534(m, d, ad, 157, n, aC, e, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		o = d
		p = n
		q = aB
		r = aC
		s = aD
		t = e
		u = j
		v = 7
		goto a
	}
	a9 = fG
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aB
	b9 = a9 & -3
	ca = b9
	cb = base.B2i32(b9 != 0)
	goto aa
ab:
	m.G0 = g + 48
	m.StepsLeft = b
	return P
ad:
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	fL = *(*int32)(unsafe.Add(a, _consts[29]))
	bb = fL
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3887(m, bb, 16966467, g)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = bb
		p = cd
		q = ce
		r = cf
		s = ba
		t = e
		u = cg
		v = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ej, ek, el, em, en, d, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, H, bn, aO, aP, aQ, cs, ct, cu, cv, aR int32
	var cw, cx, cy, cz, cA, eD, eE, eF, eG, eH, eI, eJ, l, eK, eL, cB int32
	var bo, bp, cC, cD, cE, cF, aS, I, ax, Y, J, bq, K, s, eM, eN int32
	var cG, eO, br, cH, aT, n, eP, bs, aU, aV, aW, bt, cI, cJ, cK, cL int32
	var cM, cN, cO, c, aX, L, aY, N, o, p, eQ, bu, cP, ay, aZ, eR int32
	var cQ, eS, cR, eT, eU, bv, bw, t, a0, a1, O, eV, cS, eW, cT, a2 int32
	var eX, eY, eZ, e0, e1, bx, e2, e3, e4, P, cU, cV, e5, e6, e7, e8 int32
	var e9, fa, fb, by, fc, cW, cX, fd, fe, bz, ff, bA, az, cY, fg, fh int32
	var fi, a3, fj, cZ, bB, fk, c0, fl, fm, fn, bC, fo, fp, c1, fq, a4 int32
	var fr, fs, ft, c2, fu, c3, c4, fv, c5, c6, fw, fx, fy, fz, fA, fB int32
	var bD, fC, fD, fE, c7, fF, c8, fG, fH, c9, Z, aA, fI, da, bE, bF int32
	var a5, fJ, aa, ab, ac, ad, ae, fK, fL, db, fM, aB, fN, bG, fO, fP int32
	var fQ, fR, fS, af, fT, fU, fV, fW, fX, fY, bH, aC, aD, bI, bJ, dc int32
	var fZ, f0, f1, f2, f3, f4, f5, bK, f6, a6, f7, f8, a7, f9, dd, de int32
	var ga, gb, a8, gc, gd, bL, bM, bN, ge, gf, df, gg, dg, gh, dh, di int32
	var dj, dk, dl, gi, gj, gk, gl, gm, gn, ag, gp, gq, gr, dm, gs, bO int32
	var gt, a9, bP, bQ, dn, do, dp, bR, gu, bS, gv, bT, bU, bV, ah, gw int32
	var dq, dr, gx, bW, ds, gy, dt, du, bX, gz, dv, dw, dx, dy, dz, dA int32
	var Q, bY, aE, aF, aG, ba, R, S, u, gA, dB, gB, gC, aH, v, dC int32
	var dD, bb, aI, ai, dE, dF, dG, dH, dI, dJ, bZ, b0, b1, b2, b3, aj int32
	var b4, b5, b6, gD, gE, b7, bc, gF, dK, gG, dL, gH, b8, gI, dM, T int32
	var aJ, gJ, dN, gK, gL, bd, gM, dO, gN, gO, q, be, dP, ak, al, U int32
	var am, i, V, e, h, j, gP, b9, gQ, gR, f, gS, aK, gT, ca, bf int32
	var bg, gU, cb, gV, gW, gX, gY, gZ, dQ, g0, g1, an, dR, g2, g3, g4 int32
	var g5, g6, g7, g8, cc, g9, dS, bh, dT, ha, bi, hb, dU, hc, hd, cd int32
	var he, aL, dV, hf, hg, ce, hh, hi, dW, hj, dX, hk, dY, dZ, d0, hl int32
	var hm, hn, ho, hp, hq, d1, hr, hs, ht, cf, hu, W, hv, bj, hw, hx int32
	var hy, hz, hA, r, cg, hB, hC, aM, w, aN, d2, hD, ch, d3, bk, X int32
	var ci, bl, cj, ck, hE, hF, hG, d4, d5, cl, d6, d7, d8, d9, ea, eb int32
	var ec, hH, ao, ap, aq, ar, as, at, au, av, aw, hI, ed, ee, hJ, hK int32
	var hL, hM, hN, cm, hO, hP, hQ, bm, cn, co, hR, hS, hT, hU, hV, hW int32
	var hX, cp, hY, ef, hZ, h0, cq, h1, eg, h2, h3, eh, ei, h4, h5, h6 int32
	var h7, h8, h9, cr, ia, ib, ic, id, ie, x, y, z, A, B, C, D int32
	var E, F, G, ig, ih, ii, ij, ik, il, g, im, in, io int32
	var ip int64
	k = 0
	ej = m.G1
	if ej == 2 {
		goto v
	}
	H = l0
	bn = l1
	aO = l2
	aP = l3
	aQ = l4
	cs = k
	ct = k
	cu = k
	cv = k
	aR = k
	cw = k
	cx = k
	cy = k
	cz = k
	cA = k
w:
	eD = m.G1
	if eD == 2 {
		goto x
	}
	l = k
y:
	eK = m.G1
	if eK == 0 {
		goto z
	}
	aS = cs
	I = ct
	ax = cu
	Y = cv
	J = cw
	bq = cx
	K = cy
	s = cA
A:
	eM = m.G1
	if eM == 0 {
		goto B
	}
	cK = aS
	cL = I
	cM = aR
	cN = bq
	cO = cz
C:
	c = cK
	aX = cL
	L = ax
	aY = Y
	N = cM
	o = cN
	p = cO
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = m.G1
	if eQ == 0 {
		goto D
	}
	ay = aX
	aZ = aY
E:
	eR = m.G1
	if eR == 0 {
		goto F
	}
	t = ay
	a0 = L
	a1 = aZ
	O = N
G:
	eV = m.G1
	if a1 != 0 {
		goto H
	}
	cS = 1
I:
	if cS != 0 {
		goto J
	}
	Z = a0
	aA = o
K:
	fI = m.G1
	if fI == 0 {
		goto L
	}
	aa = t
	ab = Z
	ac = a1
	ad = O
	ae = aA
k:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
	aB = H
N:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
	bO = c
P:
	gt = m.G1
	if gt == 0 {
		d5 = aB
		cl = bO
		d6 = aa
		d7 = ab
		d8 = ac
		d9 = ad
		ea = ae
		eb = p
		ec = s
		goto Q
	}
	a9 = aB
	bP = bO
	bQ = aa
	dn = ab
	do = ac
	dp = ad
	bR = ae
R:
	gu = m.G1
	if gu == 0 {
		goto S
	}
	dv = bP
	dw = bQ
	dx = dn
	dy = do
	dz = dp
	dA = s
T:
	Q = a9
	bY = dv
	aE = dw
	aF = dx
	aG = dy
	ba = dz
	R = bR
	S = p
	u = dA
l:
	gA = m.G1
	if gA == 0 {
		goto U
	}
	dF = bY
	dG = aE
	dH = aF
	dI = aG
	dJ = ba
V:
	bZ = Q
	b0 = dF
	b1 = dG
	b2 = dH
	b3 = dI
	aj = dJ
	b4 = R
	b5 = S
	b6 = u
m:
	gD = m.G1
	if gD == 0 {
		goto W
	}
	dP = b2
X:
	ak = bZ
	al = b0
	U = b1
	am = dP
	i = b3
	V = aj
	e = b4
	h = b5
	j = b6
e:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(l == 3) != 0 {
		goto Y
	}
	f = am
Z:
	gS = m.G1
	if gS != 0 {
		goto aa
	}
	aK = base.B2i32(e == 0)
ab:
	gT = m.G1
	if gT == 0 {
		goto ac
	}
	bf = aK
	bg = al
ad:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(l == 4) != 0 {
		goto ae
	}
	W = bg
af:
	hv = m.G1
	if hv == 0 {
		goto ag
	}
	bj = bf
ah:
	hw = m.G1
	if hw == 0 {
		goto ai
	}
aj:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
f:
	hz = m.G1
	if hz == 0 {
		goto al
	}
am:
	r = bj
	cg = W
n:
	hB = m.G1
	if hB == 0 {
		goto an
	}
	bl = cg
	cj = U
	ck = V
ao:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(l == 6) != 0 {
		goto ap
	}
	d4 = bl
aq:
	d5 = r
	cl = d4
	d6 = cj
	d7 = f
	d8 = i
	d9 = ck
	ea = e
	eb = h
	ec = j
Q:
	hH = m.G1
	if hH == 0 {
		goto ar
	}
	ao = d5
	ap = cl
	aq = d6
	ar = d7
	as = d8
	at = d9
	au = ea
	av = eb
	aw = ec
c:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(l == 7) != 0 {
		goto as
	}
at:
	ie = m.G1
	if ie == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 60
	en = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	er = *(*int32)(unsafe.Add(a, uint32(d)+16))
	es = *(*int32)(unsafe.Add(a, uint32(d)+20))
	et = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = eo
	bn = eC
	aO = ep
	aP = eq
	aQ = er
	cs = es
	ct = et
	cu = eu
	cv = ev
	aR = ew
	cw = ex
	cx = ey
	cy = ez
	cz = eA
	cA = eB
	goto w
a:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = G
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = F
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 60
	m.StepsLeft = b
	return 0
x:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	l = eJ
	goto y
z:
	eL = m.G0
	cB = 16
	bo = eL - cB
	m.G0 = bo
	bp = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	cC = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+cB)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = cE & 2147418113
	aS = base.B2i32(cF == 858980353)
	I = cF
	ax = cE
	Y = cD
	J = bo
	bq = 0
	K = bp
	s = cC
	goto A
B:
	if aS != 0 {
		aU = aS
		aV = I
		aW = aR
		goto g
	}
	eN = base.B2i32(I == 1145307137)
	if I == 1145307137 {
		aU = eN
		aV = I
		aW = aR
		goto g
	}
	if ax&2 == 0 {
		goto av
	}
	aT = Y
	n = I
aw:
	eP = base.B2i32(n == 1145307137)
	if n == 1145307137 {
		aU = aT
		aV = n
		aW = eP
		goto g
	}
	bs = base.B2i32(n != 858980353)
	if n != 858980353 {
		goto ax
	}
	aU = aT
	aV = n
	aW = bs
g:
	Q = H
	bY = aU
	aE = aV
	aF = ax
	aG = Y
	ba = aW
	R = bq
	S = 0
	u = s
	goto l
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(aT-4)))
	if bt == 0 {
		goto ay
	}
	cJ = 0
	cK = bt
	cL = n
	cM = bs
	cN = cJ
	cO = cJ
	goto C
av:
	cG = Y
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cG-4)))
	br = eO & -4
	cH = *(*int32)(unsafe.Add(a, uint32(br)))
	if cH&2 == 0 {
		cG = br
		goto az
	}
	aT = br
	n = cH & 2147418113
	goto aw
ay:
	cI = 0
	Q = H
	bY = bt
	aE = n
	aF = ax
	aG = Y
	ba = bs
	R = cI
	S = cI
	u = s
	goto l
D:
	bu = c & 3
	cP = bu - 1
	switch cP {
	case 0, 2:
		a9 = H
		bP = c
		bQ = bu
		dn = L
		do = cP
		dp = N
		bR = o
		goto R
	default:
	}
	ay = bu
	aZ = base.B2i32(c&255 == 14)
	goto E
F:
	if aZ != 0 {
		aa = ay
		ab = L
		ac = aZ
		ad = N
		ae = o
		goto k
	}
	if c == 0 {
		goto o
	}
	if ay != 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	eS = base.B2i32(cQ&31 == 20)
	if cQ&31 == 20 {
		aa = ay
		ab = L
		ac = eS
		ad = N
		ae = o
		goto k
	}
o:
	cR = c + 20
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if eT&1 == 0 {
		goto aA
	}
	bv = cR
aB:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	t = bv
	a0 = bw
	a1 = base.B2i32(bw&2048 == 0)
	O = int32(uint32(bw) >> 9)
	goto G
aA:
	eU = *(*int32)(unsafe.Add(a, uint32(cR)))
	bv = eU
	goto aB
H:
	cS = eV
	goto I
J:
	eW = m.G1
	cT = 0
	if base.B2i32(eW == cT)|base.B2i32(l == cT) != 0 {
		goto aC
	}
	c8 = o
aD:
	fG = m.G1
	if fG != 0 {
		goto aE
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	c9 = fH
aF:
	Z = c9
	aA = c8
	goto K
aC:
	a2 = 0
	eX = m.G1
	if eX == 2 {
		goto aG
	}
	P = c
	cU = a2
	cV = a2
aH:
	e5 = m.G1
	if e5 == 2 {
		goto aI
	}
	by = a2
aJ:
	fc = m.G1
	if fc == 0 {
		goto aK
	}
	bA = cU
	az = cV
	cY = a2
aL:
	fg = m.G1
	if fg == 0 {
		goto aM
	}
	a3 = bA
aN:
	fj = m.G1
	if a3 != 0 {
		goto aO
	}
	cZ = 1
aP:
	bB = 0
	fk = m.G1
	if base.B2i32(fk == bB)|base.B2i32(by == bB) != 0 {
		goto aQ
	}
	c0 = bB
aR:
	if c0 != 0 {
		goto aS
	}
aT:
	fm = m.G1
	if fm == 0 {
		goto aU
	}
	bC = az
aV:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(by == 1) != 0 {
		goto aW
	}
	a4 = P
aX:
	fr = m.G1
	if fr == 0 {
		goto aY
	}
	c3 = a3
aZ:
	c4 = c3
a0:
	fv = m.G1
	if fv == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fF = m.G1
	if fF == 1 {
		x = H
		y = c
		z = t
		A = a0
		B = a1
		C = O
		D = o
		E = p
		F = s
		G = 0
		goto a
	}
	c8 = c7
	goto aD
aG:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 12
	e1 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	P = e2
	cU = e4
	cV = e3
	goto aH
q:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = c6
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = P
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = a3
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 12
	c7 = 0
	goto p
aI:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	by = fb
	goto aJ
aK:
	cW = P + 20
	cX = 0
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if fd&1 == cX {
		goto a2
	}
	bz = cW
a3:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	bA = cX
	az = bz
	cY = base.B2i32(ff&8 == 0)
	goto aL
a2:
	fe = *(*int32)(unsafe.Add(a, uint32(cW)))
	bz = fe
	goto a3
aM:
	if cY != 0 {
		c4 = bA
		goto a0
	}
	fh = *(*int32)(unsafe.Add(a, uint32(az+12)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+2)))
	a3 = fi & 64
	goto aN
aO:
	cZ = fj
	goto aP
aQ:
	c0 = cZ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn6298(m, P, az)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		c5 = az
		c6 = 0
		goto q
	}
	goto aT
aU:
	fn = *(*int32)(unsafe.Add(a, _consts[111]))
	bC = fn
	goto aV
aW:
	m.StepsLeft = b - 1
	fp = Fn8378(m, P, bC)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fq = m.G1
	if fq == c1 {
		c5 = bC
		c6 = c1
		goto q
	}
	a4 = fp
	goto aX
aY:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if fs&32 != 0 {
		goto a4
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	c2 = ft
a5:
	fu = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	c3 = fu
	goto aZ
a4:
	c2 = a4 + 12
	goto a5
a1:
	c7 = c4
	goto p
aE:
	c9 = a0
	goto aF
L:
	da = 1
	bE = O & da
	bF = t + 4
	a5 = Z & 255
	switch a5 - da {
	case 0:
		goto a6
	case 1, 2:
		goto a7
	default:
	}
	c = bF | 1
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
a7:
	fJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	c = fJ
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
a6:
	c = bF | 3
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
M:
	m.StepsLeft = b - 1
	fL = Fn7822(m, c)
	a = m.M
	b = m.StepsLeft
	db = 1
	fM = m.G1
	if fM == db {
		x = H
		y = c
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = p
		F = s
		G = db
		goto a
	}
	aB = fL
	goto N
O:
	bG = 0
	fO = m.G1
	if fO == 2 {
		goto a8
	}
	bH = aB
	aC = aO
	aD = aP
	bI = aQ
	bJ = bG
	dc = bG
a9:
	fZ = m.G1
	if fZ == 2 {
		goto ba
	}
	bK = bG
bb:
	f6 = m.G1
	if f6 != 0 {
		goto bc
	}
	a6 = base.B2i32(0 < aC)
bd:
	f7 = m.G1
	if f7 == 0 {
		goto be
	}
	a7 = bH
bf:
	f9 = m.G1
	dd = 0
	if base.B2i32(f9 == dd)|base.B2i32(bK == dd) != 0 {
		goto bg
	}
bh:
	gb = m.G1
	if gb == 0 {
		goto bi
	}
	a8 = a7
bj:
	gc = m.G1
	if gc == 0 {
		goto bk
	}
	bL = aC
	bM = aD
	bN = a6
bl:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(bK == 1) != 0 {
		goto bm
	}
	dg = a8
bn:
	gh = m.G1
	if gh == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gs = m.G1
	if gs == 1 {
		x = aB
		y = c
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = p
		F = s
		G = 2
		goto a
	}
	bO = dm
	goto P
a8:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 24
	fS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(af)))
	fU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bH = fT
	aC = fU
	aD = fV
	bI = fW
	bJ = fX
	dc = fY
	goto a9
s:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = dl
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = dk
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 24
	dm = 0
	goto r
ba:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bK = f5
	goto bb
bc:
	a6 = dc
	goto bd
be:
	if a6 != 0 {
		a8 = bH
		goto bj
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[29]))
	a7 = f8
	goto bf
bg:
	de = 0
	m.StepsLeft = b - 1
	Fn3887(m, a7, 16844563, de)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		dh = a7
		di = aC
		dj = aD
		dk = a6
		dl = de
		goto s
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	gd = *(*int32)(unsafe.Add(a, uint32(aD)))
	bL = aC - 1
	bM = aD + 4
	bN = gd
	goto bl
bm:
	m.StepsLeft = b - 1
	gf = Fn8665(m, bN, a8, bL, bM, bJ, bI)
	a = m.M
	b = m.StepsLeft
	df = 1
	gg = m.G1
	if gg == df {
		dh = a8
		di = bL
		dj = bM
		dk = bN
		dl = df
		goto s
	}
	dg = gf
	goto bn
bo:
	dm = dg
	goto r
S:
	bS = bP & -4
	ip = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ip
	gv = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	bU = bQ | J
	bV = *(*int32)(unsafe.Add(a, uint32(K+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dq = gw & 2
	if dq == 0 {
		goto bp
	}
	dt = ah
	du = dq
bq:
	bX = dt - 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	if bT != 0 {
		bZ = a9
		b0 = bX
		b1 = bU
		b2 = du
		b3 = ah
		aj = bT
		b4 = bR
		b5 = p
		b6 = bV
		goto m
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	dv = bX
	dw = bU
	dx = gz
	dy = ah
	dz = bT
	dA = bV
	goto T
bp:
	dr = ah
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int32)(unsafe.Add(a, uint32(dr-4)))
	bW = gx & -4
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	gy = base.B2i32(ds&2 == 0)
	if ds&2 == 0 {
		dr = bW
		goto br
	}
	dt = bW
	du = gy
	goto bq
U:
	dB = aF & 128
	if dB == 0 {
		goto bs
	}
	gB = *(*int32)(unsafe.Add(a, uint32(K)))
	gC = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aH = gB + gC<<2
	v = u + 44
	dC = aE
	dD = ba
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 0
	if uint32(aH) <= uint32(v-16) {
		ak = Q
		al = v
		U = dC
		am = bb
		i = aH
		V = dD
		e = R
		h = S
		j = u
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ai&128 != 0 {
		goto bu
	}
	if v == 16 {
		ak = Q
		al = v
		U = ai
		am = bb
		i = aH
		V = aI
		e = R
		h = S
		j = u
		goto e
	}
	dF = v
	dG = ai
	dH = bb
	dI = aH
	dJ = aI
	goto V
bs:
	bZ = Q
	b0 = dB
	b1 = aE
	b2 = aF
	b3 = aG
	aj = aG
	b4 = R
	b5 = S
	b6 = u
	goto m
bu:
	dE = v + 28
	if ai&2048 != 0 {
		v = dE
		dC = ai
		dD = aI
		goto bt
	}
	ak = Q
	al = dE
	U = ai
	am = bb
	i = aH
	V = aI
	e = R
	h = S
	j = u
	goto e
W:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if gE&2 == 0 {
		goto bv
	}
	dM = aj
bw:
	T = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(dM-8)))
	if aJ == T {
		q = T
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	switch int32(uint32(gJ)>>12)&31 - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
		q = T
	case 5:
		goto bz
	}
b:
	be = q
h:
	dP = be
	goto X
bv:
	b7 = aj
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b7-8)))
	if bc == 0 {
		goto i
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bc)))
	switch int32(uint32(gF)>>12)&31 - 1 {
	case 0:
		q = bc
		goto b
	default:
	case 5:
		goto bB
	}
i:
	gH = *(*int32)(unsafe.Add(a, uint32(b7-4)))
	b8 = gH & -4
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if gI&2 == 0 {
		b7 = b8
		goto bA
	}
	dM = b8
	goto bw
bB:
	dK = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if gG&15 != 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	if dL != 0 {
		q = dL
		goto b
	}
	goto i
by:
	bd = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if bd == 0 {
		q = T
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bd)))
	switch int32(uint32(gM)>>12)&31 - 1 {
	case 0:
		goto bC
	default:
		q = T
		goto b
	case 5:
		goto bD
	}
bx:
	be = aJ
	goto h
bz:
	dN = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if gK&15 != 0 {
		q = T
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	be = gL
	goto h
bC:
	q = bd
	goto b
bD:
	dO = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if gN&15 != 0 {
		q = T
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	be = gO
	goto h
Y:
	b9 = 1
	m.StepsLeft = b - 1
	gQ = Fn8481(m, ak, b9, 0, am, b9, bn)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == b9 {
		x = ak
		y = al
		z = U
		A = am
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 3
		goto a
	}
	f = gQ
	goto Z
aa:
	aK = ak
	goto ab
ac:
	if aK != 0 {
		r = aK
		cg = al
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ca == 2 {
		r = aK
		cg = ca
		goto n
	}
	bf = f + 4
	bg = ca
	goto ad
ae:
	cb = 0
	gV = m.G1
	if gV == 2 {
		goto bE
	}
	an = bg
	dR = cb
bF:
	g2 = m.G1
	if g2 == 2 {
		goto bG
	}
	cc = cb
bH:
	g9 = m.G1
	if g9 == 0 {
		goto bI
	}
	bh = dR
	dT = cb
bJ:
	ha = m.G1
	if ha == 0 {
		goto bK
	}
	bi = bh
bL:
	hb = m.G1
	dU = 0
	if base.B2i32(hb == dU)|base.B2i32(cc == dU) != 0 {
		goto bM
	}
	cd = an
bN:
	he = m.G1
	if he == 0 {
		goto bO
	}
	aL = cd
	dV = bi
bP:
	hf = m.G1
	if hf == 0 {
		goto bQ
	}
	ce = dV
bR:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(cc == 1) != 0 {
		goto bS
	}
	dX = aL
bT:
	hk = m.G1
	if hk == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hu = m.G1
	if hu == 1 {
		x = bf
		y = bg
		z = U
		A = f
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 4
		goto a
	}
	W = cf
	goto af
bE:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	an = g0
	dR = g1
	goto bF
t:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = d0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = dY
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	cf = 0
	goto j
bG:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	cc = g8
	goto bH
bI:
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	bh = dS
	dT = dS & 32768
	goto bJ
bK:
	if dT != 0 {
		aL = an
		dV = bh
		goto bP
	}
	bi = int32(uint32(bh)>>16) & 15
	goto bL
bM:
	m.StepsLeft = b - 1
	hc = Fn4637(m, an, bi)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		dY = an
		dZ = bi
		d0 = 0
		goto t
	}
	cd = hc
	goto bN
bO:
	cf = cd
	goto j
bQ:
	hg = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	ce = hg
	goto bR
bS:
	m.StepsLeft = b - 1
	hi = Fn4637(m, aL, ce)
	a = m.M
	b = m.StepsLeft
	dW = 1
	hj = m.G1
	if hj == dW {
		dY = aL
		dZ = ce
		d0 = dW
		goto t
	}
	dX = hi
	goto bT
bU:
	cf = dX
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bf))) = W
	bj = base.B2i32(W == 0)
	goto ah
ai:
	if bj != 0 {
		goto f
	}
	if W&3 != 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4361(m, f, W)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		x = bj
		y = W
		z = U
		A = f
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 5
		goto a
	}
	goto f
al:
	hA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hA | 8388608
	goto am
an:
	hC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(hC+16)))
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = w & 2147418113
	if aN == 858980353 {
		ao = r
		ap = aM
		aq = aN
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if aN == 1145307137 {
		ao = r
		ap = aM
		aq = aN
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if w&2 == 0 {
		goto bV
	}
	bk = aM
	X = aN
bW:
	if X == 858980353 {
		ao = r
		ap = bk
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if X == 1145307137 {
		ao = r
		ap = bk
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bk-4)))
	if ci == 0 {
		ao = r
		ap = ci
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	bl = ci
	cj = X
	ck = w
	goto ao
bV:
	d2 = aM
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d2-4)))
	ch = hD & -4
	d3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if d3&2 == 0 {
		d2 = ch
		goto bX
	}
	bk = ch
	X = d3 & 2147418113
	goto bW
ap:
	m.StepsLeft = b - 1
	hF = Fn8667(m, K, bl, aO, aP, aQ, f, h, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		x = r
		y = bl
		z = cj
		A = f
		B = i
		C = ck
		D = e
		E = h
		F = j
		G = 6
		goto a
	}
	d4 = hF
	goto aq
ar:
	m.G0 = J + 16
	m.StepsLeft = b
	return cl
as:
	ed = 2
	ee = 0
	hJ = m.G1
	if hJ == ed {
		goto bY
	}
	bm = 16844658
	cn = ed
	co = ee
bZ:
	hR = m.G1
	if hR == 2 {
		goto b0
	}
	cp = ee
b1:
	hY = m.G1
	ef = 0
	if base.B2i32(hY == ef)|base.B2i32(cp == ef) != 0 {
		goto b2
	}
	cq = bm
b3:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(cp == 1) != 0 {
		goto b4
	}
b5:
	h3 = m.G1
	if h3 == 0 {
		goto b6
	}
b7:
	id = m.G1
	if id == 1 {
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = 7
		goto a
	}
	goto at
bY:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 12
	hN = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(cm)))
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bm = hO
	cn = hP
	co = hQ
	goto bZ
u:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = ei
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = eh
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = co
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 12
	goto b7
b0:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	cp = hX
	goto b1
b2:
	m.StepsLeft = b - 1
	hZ = Fn8744(m, bm, cn, co)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		eh = bm
		ei = 0
		goto u
	}
	cq = hZ
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4016(m, cq)
	a = m.M
	b = m.StepsLeft
	eg = 1
	h2 = m.G1
	if h2 == eg {
		eh = cq
		ei = eg
		goto u
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dK, dL, dM, dN, dO, i, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, f, q, aL, bL, bM, bN, bO, bP, ac, aM, aN, d0, d1, d2 int32
	var d3, d4, d5, d6, n, d7, d8, bQ, bR, d9, bS, c, E, d, ad, aO int32
	var ea, bT, bU, eb, bV, bW, bX, aP, ae, ec, bY, ed, ee, ef, eg, eh int32
	var af, ei, ej, ek, el, g, bZ, Q, aQ, em, en, eo, ep, eq, er, es int32
	var aR, et, eu, ev, aS, ew, ag, ex, b0, ey, ez, eA, b1, aT, eB, b2 int32
	var eC, H, eD, eE, eF, eG, eH, ah, eI, eJ, eK, eL, b3, b4, b5, b6 int32
	var eM, eN, eO, eP, eQ, eR, eS, b7, eT, I, R, eU, b8, F, ai, aj int32
	var aU, eV, eW, eX, b9, ca, cb, cc, eY, eZ, aV, aW, aX, cd, ce, cf int32
	var e0, e1, cg, ak, aY, aZ, a0, ch, e2, e3, ci, e4, e5, e6, e7, e8 int32
	var e9, fa, al, fb, fc, fd, cj, fe, ck, cl, ff, fg, fh, fi, fj, fk int32
	var am, fl, fm, fn, fo, fp, o, a1, fq, fr, fs, cm, ft, cn, fu, co int32
	var cp, a2, a3, an, k, p, fv, cq, fw, cr, fx, cs, ct, fy, cu, ao int32
	var a4, cv, cw, cx, a5, fz, fA, cy, fB, a6, a7, S, ap, J, aq, fC int32
	var fD, cz, fE, r, fF, fG, fH, fI, fJ, fK, fL, cA, fM, fN, e, cB int32
	var fO, fP, a8, fQ, fR, fS, fT, fU, fV, fW, fX, cC, fY, cD, fZ, a9 int32
	var f0, cE, f1, f2, f3, f4, f5, f6, f7, cF, f8, f9, ga, cG, gb, s int32
	var gc, T, gd, ge, U, gf, V, gg, gh, gi, gj, gk, ar, gl, gm, gn int32
	var gp, as, cH, cI, cJ, gq, gr, gs, gt, gu, gv, gw, cK, gx, gy, cL int32
	var cM, cN, cO, gz, cP, cQ, cR, gA, gB, gC, ba, cS, bb, bc, bd, cT int32
	var cU, be, gD, cV, gE, gF, gG, gH, gI, gJ, gK, gL, at, gM, gN, gO int32
	var cW, gP, bf, gQ, au, bg, gR, gS, gT, av, aw, gU, gV, gW, gX, gY int32
	var cX, cY, cZ, K, bh, W, X, gZ, g0, bi, g1, c0, bj, bk, c1, g2 int32
	var Y, g3, g4, ax, g5, bl, c2, g6, c3, c4, g7, l, Z, ay, g8, g9 int32
	var L, ha, hb, hc, hd, he, az, hf, hg, hh, hi, c5, c6, c7, c8, hj int32
	var hk, hl, hm, hn, ho, hp, c9, hq, N, aa, hr, da, G, aA, aB, bm int32
	var hs, ht, hu, db, dc, dd, de, hv, hw, bn, bo, bp, df, dg, dh, hx int32
	var hy, di, aC, bq, br, bs, dj, hz, hA, dk, hB, hC, hD, hE, hF, hG int32
	var hH, aD, hI, hJ, hK, hL, hM, hN, hO, dl, dm, hP, bt, dn, do, dp int32
	var dq, dr, bu, ds, dt, du, hQ, bv, bw, aE, aF, bx, by, hR, dv, aG int32
	var hS, hT, hU, hV, aH, hW, aI, hX, bz, hY, dw, bA, bB, dx, hZ, ab int32
	var h0, h1, aJ, h2, h3, h4, dy, bC, h5, aK, h6, h7, h8, h9, ia, bD int32
	var ib, ic, id, O, dz, dA, ie, ig, ih, ii, ij, ik, il, dB, im, in int32
	var io, dC, ip, bE, bF, dD, iq, ir, bG, is, dE, dF, it, iu, iv, iw int32
	var ix, iy, iz, iA, iB, bH, iC, iD, iE, iF, bI, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, bJ, iO, iP, iQ, iR, iS, iT, iU, dG, iV, dH, iW, bK int32
	var iX, dI, iY, iZ, i0, i1, i2, i3, i4, dJ, i5, i6, i7, i8, i9, ja int32
	var jb, P, jc, t, u, v, w, x, y, z, A, B, C, D, jd, je int32
	var jf, jg, jh, ji, j, jj, jk, jl int32
	_ = it
	h = 0
	dK = m.G1
	if dK == 2 {
		goto r
	}
	f = l0
	q = l1
	aL = l2
	bL = h
	bM = h
	bN = h
	bO = h
	bP = h
	ac = h
	aM = h
	aN = h
s:
	d0 = m.G1
	if d0 == 2 {
		goto t
	}
	n = h
u:
	d7 = m.G1
	if d7 == 0 {
		goto v
	}
	c = bL
	E = bM
	d = bN
	ad = bO
	aO = bP
w:
	ea = m.G1
	if ea == 0 {
		goto x
	}
	aP = aL
	ae = aO
y:
	ec = m.G1
	bY = 0
	if base.B2i32(ec == bY)|base.B2i32(n == bY) != 0 {
		goto z
	}
A:
	fp = m.G1
	if fp == 0 {
		goto B
	}
	o = aP
	a1 = ae
C:
	fq = m.G1
	if fq == 0 {
		goto D
	}
	a2 = E
	a3 = ad
	an = a1
	k = aM
	p = aN
E:
	fv = m.G1
	if fv == 0 {
		goto F
	}
	a7 = q
	S = a2
	ap = a3
	J = an
	aq = ac
G:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	r = a7
I:
	fF = m.G1
	if fF == 0 {
		goto J
	}
K:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
	s = aq
M:
	gc = m.G1
	if gc != 0 {
		goto N
	}
	T = base.B2i32(s == 0)
O:
	gd = m.G1
	if gd == 0 {
		goto P
	}
	U = S
Q:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(n == 3) != 0 {
		goto R
	}
	bf = T
S:
	gQ = m.G1
	if gQ == 0 {
		K = r
		bh = U
		W = bf
		X = J
		goto T
	}
	au = U
	bg = bf
U:
	gR = m.G1
	if gR == 0 {
		goto V
	}
	av = r
	aw = J
W:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(n == 4) != 0 {
		goto X
	}
Y:
	gW = m.G1
	if gW == 0 {
		goto Z
	}
	cX = av
	cY = bg
	cZ = aw
aa:
	K = cX
	bh = au
	W = cY
	X = cZ
T:
	gZ = m.G1
	if gZ == 0 {
		goto ab
	}
	l = f
	Z = K
	ay = bh
ac:
	g8 = m.G1
	if g8 == 0 {
		goto ad
	}
ae:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(n == 5) != 0 {
		goto af
	}
h:
	hM = m.G1
	if hM == 0 {
		goto ag
	}
	do = l
	dp = ay
ah:
	dq = do
	dr = Z
	bu = dp
	ds = W
	dt = X
	du = s
ai:
	hQ = m.G1
	if hQ == 0 {
		goto aj
	}
	bv = dq
	bw = dr
	aE = bu
	aF = ds
	bx = dt
	by = du
ak:
	hR = m.G1
	if hR == 0 {
		goto al
	}
	aG = bv
am:
	hS = m.G1
	if hS == 0 {
		goto an
	}
	bC = c
ao:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(n == 6) != 0 {
		goto ap
	}
aq:
	bI = bC
ar:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(n == 7) != 0 {
		goto as
	}
at:
	jb = m.G1
	if jb == 0 {
		goto au
	}
	P = bI
b:
	jc = m.G1
	if jc == 0 {
		goto av
	}
aw:
	m.StepsLeft = b
	return
r:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 44
	dO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = dP
	q = dZ
	aL = dQ
	bL = dR
	bM = dS
	bN = dT
	bO = dU
	bP = dV
	ac = dW
	aM = dX
	aN = dY
	goto s
a:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = D
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = C
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 44
	m.StepsLeft = b
	return
t:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	n = d6
	goto u
v:
	d8 = m.G0
	bQ = d8 - 48
	m.G0 = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bR+72)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	c = bQ
	E = d9
	d = bR
	ad = base.B2i32(bS&532676608 == 0)
	aO = bS
	goto w
x:
	if ad != 0 {
		o = aL
		a1 = aO
		goto C
	}
	bT = 0
	bU = base.B2i32(E == bT)
	if bU == bT {
		goto ax
	}
	bW = bU
ay:
	bX = d + 72
	*(*int32)(unsafe.Add(a, uint32(bX))) = f
	aP = bW
	ae = bX
	goto y
ax:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	bV = eb & 8128
	if bV != 0 {
		P = c
		goto b
	}
	bW = bV
	goto ay
z:
	ed = m.G1
	if ed == 2 {
		goto az
	}
	g = q
	bZ = h
	Q = f
	aQ = d
aA:
	em = m.G1
	if em == 2 {
		goto aB
	}
	aR = h
aC:
	et = m.G1
	if et == 0 {
		goto aD
	}
	ag = bZ
aE:
	ex = m.G1
	b0 = 0
	if base.B2i32(ex == b0)|base.B2i32(aR == b0) != 0 {
		goto aF
	}
aG:
	ez = m.G1
	if ez == 0 {
		goto aH
	}
	b2 = Q
aI:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aR == 1) != 0 {
		goto aJ
	}
c:
	fo = m.G1
	if fo == 1 {
		t = f
		u = q
		v = aP
		w = c
		x = E
		y = ad
		z = ae
		A = ac
		B = aM
		C = aN
		D = 0
		goto a
	}
	goto A
az:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(af)))
	ej = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(af)+8))
	el = *(*int32)(unsafe.Add(a, uint32(af)+12))
	g = ej
	bZ = el
	Q = ek
	aQ = ei
	goto aA
m:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = cl
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ag
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 16
	goto c
aB:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aR = es
	goto aC
aD:
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	ev = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if eu&ev == 0 {
		goto c
	}
	aS = g + 8
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew + 1
	ag = aS
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn8991(m, aQ, g, Q)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		ck = Q
		cl = 0
		goto m
	}
	goto aG
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(ag)))
	b1 = 1
	aT = eA - b1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if eB != b1 {
		goto c
	}
	if aT != 0 {
		goto c
	}
	b2 = aT
	goto aI
aJ:
	H = 0
	eD = m.G1
	if eD == 2 {
		goto aK
	}
	b3 = H
	b4 = H
	b5 = H
	b6 = H
aL:
	eM = m.G1
	if eM == 2 {
		goto aM
	}
	b7 = H
aN:
	eT = m.G1
	if eT != 0 {
		goto aO
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(g+16))) = uint8(I)
	R = g + 4
	eU = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = I
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b8 != 0 {
		goto aP
	}
	ce = I
	cf = I
aQ:
	e0 = *(*int32)(unsafe.Add(a, uint32(R)))
	e1 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cg = 1
	ak = e0
	aY = ce
	aZ = cf
	a0 = eU
	ch = base.B2i32(uint32(cg) < uint32(e1-cg))
aR:
	e2 = m.G1
	if ch|e2 == 0 {
		goto aS
	}
	e3 = m.G1
	ci = 0
	if base.B2i32(e3 == ci)|base.B2i32(b7 == ci) != 0 {
		goto aT
	}
d:
	cj = 1
	fe = m.G1
	if fe == cj {
		ck = b2
		cl = cj
		goto m
	}
	goto c
aK:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ah)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b3 = eI
	b4 = eK
	b5 = eL
	b6 = eJ
	goto aL
aU:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	goto d
aM:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	b7 = eS
	goto aN
aO:
	ak = b3
	aY = b4
	aZ = b5
	a0 = b6
	ch = H
	goto aR
aP:
	F = b8
	ai = I
	aj = I
	aU = g
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if eV&2 != 0 {
		goto aW
	}
	eY = *(*int32)(unsafe.Add(a, uint32(F+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = eY | eZ
	aV = ai
	aW = aj
	aX = F + 16
aX:
	cd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cd != 0 {
		F = cd
		ai = aV
		aj = aW
		aU = aX
		goto aV
	}
	ce = aV
	cf = aW
	goto aQ
aW:
	eW = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if 2 <= uint32(eX-1) {
		goto aY
	}
	cb = ai
	cc = aj
aZ:
	m.StepsLeft = b - 1
	Fn4506(m, F)
	a = m.M
	b = m.StepsLeft
	aV = cb
	aW = cc
	aX = aU
	goto aX
aY:
	b9 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	ca = 0
	cb = ai - base.B2i32(b9&20351 != ca)
	cc = aj - base.B2i32(b9&96 != ca)
	goto aZ
aS:
	if ak != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4506(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
aT:
	m.StepsLeft = b - 1
	Fn8986(m, a0, ak, aY, aZ)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto aU
	}
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	P = c
	goto b
D:
	if E != 0 {
		P = c
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fs = *(*int32)(unsafe.Add(a, _consts[112]))
	if fr == fs {
		P = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+72))) = f
	cm = d + 76
	ft = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 2
	cn = d + 52
	fu = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(d+56)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	cp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a2 = co
	a3 = cp
	an = base.B2i32(a1&cp == 0)
	k = fu
	p = ft
	goto E
F:
	if an != 0 {
		dq = f
		dr = q
		bu = a2
		ds = a3
		dt = an
		du = ac
		goto ai
	}
	cq = q + 8
	fw = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fw + cr
	fx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cs = fx + 84
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ct&cr != 0 {
		goto a0
	}
	cu = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cu
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	cv = 12
	cw = *(*int32)(unsafe.Add(a, uint32(ao+cv)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cx+16)))
	fz = *(*int32)(unsafe.Add(a, uint32(a5+44)))
	fA = *(*int32)(unsafe.Add(a, uint32(cx+cv)))
	cy = base.B2i32(fz != fA)
	if cy == a4 {
		goto a2
	}
	a6 = a4
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	a7 = a6
	S = ao
	ap = cy
	J = cw
	aq = a5
	goto G
a0:
	fy = ct & 254
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(fy)
	cu = 1
	goto a1
a2:
	fB = *(*int32)(unsafe.Add(a, uint32(a5+48)))
	a6 = fB
	goto a3
H:
	m.StepsLeft = b - 1
	fD = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fE = m.G1
	if fE == cz {
		t = f
		u = a7
		v = o
		w = c
		x = S
		y = ap
		z = J
		A = aq
		B = k
		C = p
		D = cz
		goto a
	}
	r = fD
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	goto K
L:
	fH = m.G1
	if fH == 2 {
		goto a4
	}
	e = r
	cB = 0
a5:
	fO = m.G0
	fP = m.G1
	if fP != 0 {
		goto a6
	}
	a8 = fO
a7:
	fQ = m.G1
	fR = m.G1
	if fR == 2 {
		goto a8
	}
	cC = 0
a9:
	if base.B2i32(fQ == 0)|base.B2i32(cC == 0) != 0 {
		goto ba
	}
	cE = e
bb:
	f1 = m.G1
	if f1 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gb = m.G1
	if gb == 1 {
		t = f
		u = r
		v = o
		w = c
		x = S
		y = ap
		z = J
		A = aq
		B = k
		C = p
		D = 2
		goto a
	}
	s = cG
	goto M
bd:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = e
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = a8
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 8
	cG = 0
	goto n
a4:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 8
	fL = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(cA)))
	fN = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	e = fM
	cB = fN
	goto a5
a6:
	a8 = cB
	goto a7
a8:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cC = fX
	goto a9
ba:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	switch fY {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	case 3:
		goto bg
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f0 = m.G1
	if f0 == 1 {
		goto bd
	}
	cE = a9
	goto bb
be:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 24584
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[117])) = e
	m.StepsLeft = b - 1
	Fn9765(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = -1
	goto i
bg:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = 2
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	a9 = fZ
	goto i
bf:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = 2
	cD = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = cD
	a9 = cD
	goto i
bc:
	m.G0 = a8
	cG = cE
	goto n
N:
	T = ap
	goto O
P:
	if T != 0 {
		au = S
		bg = T
		goto U
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = ge
	goto Q
R:
	V = 0
	gg = m.G1
	if gg == 2 {
		goto bh
	}
	as = U
	cH = V
	cI = V
	cJ = V
bi:
	gq = m.G1
	if gq == 2 {
		goto bj
	}
	cK = V
bk:
	gx = m.G1
	gy = m.G1
	if gy != 0 {
		goto bl
	}
	cL = 12
	cM = *(*int32)(unsafe.Add(a, uint32(as+cL)))
	cN = 16
	cO = cM + cN
	gz = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(as+28)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+cN)))
	gA = *(*int32)(unsafe.Add(a, uint32(cR+44)))
	gB = *(*int32)(unsafe.Add(a, uint32(cQ+cL)))
	if gA == gB {
		goto bm
	}
	ba = cP
bn:
	cS = *(*int32)(unsafe.Add(a, uint32(cM+20)))
	bb = gz
	bc = cS
	bd = ba
	cT = base.B2i32(ba == cS)
bo:
	if cT != 0 {
		goto bp
	}
	cU = 1
bq:
	be = 0
	gD = m.G1
	if base.B2i32(gD == be)|base.B2i32(cK == be) != 0 {
		goto br
	}
	cV = be
bs:
	if cV != 0 {
		goto bt
	}
bu:
	gF = m.G1
	if gF == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gP = m.G1
	if gP == 1 {
		t = f
		u = r
		v = o
		w = c
		x = U
		y = T
		z = J
		A = s
		B = k
		C = p
		D = 3
		goto a
	}
	bf = cW
	goto S
bh:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 16
	gk = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(ar)))
	gm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = gl
	cH = gp
	cI = gm
	cJ = gn
	goto bi
bw:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bb
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	cW = 0
	goto o
bj:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cK = gw
	goto bk
bl:
	bb = cH
	bc = cI
	bd = cJ
	cT = V
	goto bo
bm:
	gC = *(*int32)(unsafe.Add(a, uint32(cR+48)))
	ba = gC
	goto bn
bp:
	cU = gx
	goto bq
br:
	cV = cU
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn8982(m, bc, bd)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bw
	}
	goto bu
bv:
	cW = bb
	goto o
V:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = c + 8
	gS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	av = gT
	aw = gS
	goto W
X:
	m.StepsLeft = b - 1
	Fn8991(m, av, aw, f)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		t = f
		u = av
		v = o
		w = c
		x = au
		y = bg
		z = aw
		A = s
		B = k
		C = p
		D = 4
		goto a
	}
	goto Y
Z:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cX = gY
	cY = 0
	cZ = gX
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(bh+12))) = X
	g0 = m.G0
	bi = g0 - 16
	m.G0 = bi
	if K == 0 {
		goto j
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[32]))
	if g1 != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn9752(m, K)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = bi + 16
	bl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c2 = bl + 8
	g6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = 1
	c4 = g6 - c3
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	l = bl
	Z = base.B2i32(g7 != c3)
	ay = c4
	goto ac
bx:
	c0 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c0 == 0 {
		goto by
	}
	Y = c0
bz:
	if Y == 0 {
		ax = Y
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[35]))
	if g3 != 0 {
		ax = Y
		goto e
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	m.StepsLeft = b - 1
	Fn4431(m, g4, K)
	a = m.M
	b = m.StepsLeft
	goto j
e:
	m.StepsLeft = b - 1
	g5 = Fn4342(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, g5, K)
	a = m.M
	b = m.StepsLeft
	goto j
by:
	bj = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bj
	bk = 0
	if bj == bk {
		ax = bk
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if c1 == 0 {
		ax = bk
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	Y = g2
	goto bz
ad:
	if Z != 0 {
		goto h
	}
	if ay != 0 {
		goto h
	}
	goto ae
af:
	L = 0
	ha = m.G1
	if ha == 2 {
		goto bA
	}
	c5 = L
	c6 = L
	c7 = L
	c8 = L
bB:
	hj = m.G1
	if hj == 2 {
		goto bC
	}
	c9 = L
bD:
	hq = m.G1
	if hq != 0 {
		goto bE
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l+16))) = uint8(N)
	aa = l + 4
	hr = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = N
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if da != 0 {
		goto bF
	}
	dg = N
	dh = N
bG:
	hx = *(*int32)(unsafe.Add(a, uint32(aa)))
	hy = *(*int32)(unsafe.Add(a, uint32(l+12)))
	di = 1
	aC = hx
	bq = dg
	br = dh
	bs = hr
	dj = base.B2i32(uint32(di) < uint32(hy-di))
bH:
	hz = m.G1
	if dj|hz == 0 {
		goto bI
	}
	hA = m.G1
	dk = 0
	if base.B2i32(hA == dk)|base.B2i32(c9 == dk) != 0 {
		goto bJ
	}
f:
	hL = m.G1
	if hL == 1 {
		t = l
		u = Z
		v = o
		w = c
		x = ay
		y = W
		z = X
		A = s
		B = k
		C = p
		D = 5
		goto a
	}
	goto h
bA:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 16
	he = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(az)))
	hg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(az)+8))
	c5 = hf
	c6 = hh
	c7 = hi
	c8 = hg
	goto bB
bK:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bs
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 16
	goto f
bC:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	c9 = hp
	goto bD
bE:
	aC = c5
	bq = c6
	br = c7
	bs = c8
	dj = L
	goto bH
bF:
	G = da
	aA = N
	aB = N
	bm = l
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if hs&2 != 0 {
		goto bM
	}
	hv = *(*int32)(unsafe.Add(a, uint32(G+4)))
	hw = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = hv | hw
	bn = aA
	bo = aB
	bp = G + 16
bN:
	df = *(*int32)(unsafe.Add(a, uint32(bp)))
	if df != 0 {
		G = df
		aA = bn
		aB = bo
		bm = bp
		goto bL
	}
	dg = bn
	dh = bo
	goto bG
bM:
	ht = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if 2 <= uint32(hu-1) {
		goto bO
	}
	dd = aA
	de = aB
bP:
	m.StepsLeft = b - 1
	Fn4506(m, G)
	a = m.M
	b = m.StepsLeft
	bn = dd
	bo = de
	bp = bm
	goto bN
bO:
	db = *(*int32)(unsafe.Add(a, uint32(G+4)))
	dc = 0
	dd = aA - base.B2i32(db&20351 != dc)
	de = aB - base.B2i32(db&96 != dc)
	goto bP
bI:
	if aC != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4506(m, l)
	a = m.M
	b = m.StepsLeft
	goto f
bJ:
	m.StepsLeft = b - 1
	Fn8986(m, bs, aC, bq, br)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		goto bK
	}
	goto f
ag:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if s != 0 {
		goto k
	}
	if hN == 0 {
		goto k
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dl = hO + 84
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if dm&1 != 0 {
		goto k
	}
	hP = dm | 1
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(hP)
k:
	bt = d + 52
	dn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if W != 0 {
		bv = bt
		bw = Z
		aE = dn
		aF = W
		bx = X
		by = s
		goto ak
	}
	do = bt
	dp = dn
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(d+72))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+76))) = p
	*(*int32)(unsafe.Add(a, uint32(d+56))) = bu
	*(*int32)(unsafe.Add(a, uint32(d+52))) = k
	P = c
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(d+56))) = aE
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(d+72))) = dv
	*(*int32)(unsafe.Add(a, uint32(bv))) = k
	aG = base.B2i32(o == dv)
	goto am
an:
	if aG != 0 {
		bI = c
		goto ar
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+16)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	if hV&32 != 0 {
		goto bQ
	}
	dy = c
bR:
	bC = dy
	goto ao
bQ:
	aH = d + 12
	hW = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(hW+8)))
	hX = m.G0
	bz = hX - 16
	m.G0 = bz
	if aI == 0 {
		goto l
	}
	hY = *(*int32)(unsafe.Add(a, _consts[32]))
	if hY != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn9752(m, aI)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = bz + 16
	h3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+12)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = h4
	dy = aH
	goto bR
bS:
	dw = *(*int32)(unsafe.Add(a, _consts[31]))
	if dw == 0 {
		goto bT
	}
	ab = dw
bU:
	if ab == 0 {
		aJ = ab
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if h0 != 0 {
		aJ = ab
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	m.StepsLeft = b - 1
	Fn4431(m, h1, aI)
	a = m.M
	b = m.StepsLeft
	goto l
g:
	m.StepsLeft = b - 1
	h2 = Fn4342(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, h2, aI)
	a = m.M
	b = m.StepsLeft
	goto l
bT:
	bA = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bA
	bB = 0
	if bA == bB {
		aJ = bB
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	if dx == 0 {
		aJ = bB
		goto g
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dx+12)))
	ab = hZ
	goto bU
ap:
	aK = 0
	h6 = m.G1
	if h6 == 2 {
		goto bV
	}
	O = d
	dz = aK
	dA = aK
bW:
	ie = m.G1
	if ie == 2 {
		goto bX
	}
	dB = aK
bY:
	im = m.G1
	if im == 0 {
		goto bZ
	}
	bE = dz
	bF = dA
	dD = aK
b0:
	iq = m.G1
	if iq == 0 {
		goto b1
	}
	bG = O
b2:
	is = m.G1
	dE = 0
	if base.B2i32(is == dE)|base.B2i32(dB == dE) != 0 {
		goto b3
	}
p:
	iv = m.G1
	if iv == 0 {
		goto b4
	}
q:
	iF = m.G1
	if iF == 1 {
		t = aG
		u = bw
		v = o
		w = bC
		x = aE
		y = aF
		z = bx
		A = by
		B = k
		C = p
		D = 6
		goto a
	}
	goto aq
bV:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 12
	ia = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(bD)))
	ic = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	id = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	O = ib
	dz = id
	dA = ic
	goto bW
b5:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = dF
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bE
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	goto q
bX:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dB = il
	goto bY
bZ:
	in = *(*int32)(unsafe.Add(a, uint32(O+16)))
	io = *(*int32)(unsafe.Add(a, uint32(O+20)))
	dC = O + 8
	ip = *(*int32)(unsafe.Add(a, uint32(dC)))
	bE = ip
	bF = dC
	dD = base.B2i32(in&(io^-1) == 0)
	goto b0
b1:
	if dD != 0 {
		goto p
	}
	ir = *(*int32)(unsafe.Add(a, uint32(O+28)))
	bG = ir
	goto b2
b3:
	dF = 0
	m.StepsLeft = b - 1
	it = Fn7903(m, bG, dF)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto b5
	}
	goto p
b4:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 28
	goto q
as:
	iH = m.G1
	if iH == 2 {
		goto b6
	}
	bJ = d
b7:
	iO = m.G1
	if iO == 2 {
		goto b8
	}
	dG = 0
b9:
	iV = m.G1
	if iV == 0 {
		goto ca
	}
	bK = bJ
cb:
	iX = m.G1
	dI = 0
	if base.B2i32(iX == dI)|base.B2i32(dG == dI) != 0 {
		goto cc
	}
cd:
	iZ = m.G1
	if iZ == 0 {
		goto ce
	}
cf:
	ja = m.G1
	if ja == 1 {
		t = aG
		u = bw
		v = o
		w = bI
		x = aE
		y = aF
		z = bx
		A = by
		B = k
		C = p
		D = 7
		goto a
	}
	goto at
b6:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	bJ = iN
	goto b7
cg:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = 0
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dJ = 4
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + dJ
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = bK
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + dJ
	goto cf
b8:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	dG = iU
	goto b9
ca:
	dH = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	*(*int32)(unsafe.Add(a, uint32(dH+16))) = aF
	iW = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	bK = iW
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn9548(m, bK)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		goto cg
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.G0 = P + 48
	goto aw
}
func Fn9217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, z, A, B, C, D, c, E, F, G, H, I, J, K, d, h int32
	var i, q, r, s, t, L, N, O, P, Q, R, S, u, T, U, v int32
	var w, x, j, k, b, l, V, n, W, X, o, p, Y, y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, e, ai, aj, ak int32
	var al int64
	g = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	d = l0
	h = l1
	i = l2
	q = g
	r = g
	s = g
	t = g
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	u = g
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	j = q
	k = r
	b = s
	l = t
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	o = k
	p = l
i:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(u == y) != 0 {
		goto j
	}
a:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	m.StepsLeft = f
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 28
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = E
	h = F
	i = G
	q = K
	r = H
	s = I
	t = J
	goto c
m:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 28
	m.StepsLeft = f
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	u = S
	goto e
f:
	U = m.G0
	v = U - 16
	m.G0 = v
	w = d + 456
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	j = w
	k = base.B2i32(x == 0)
	b = v
	l = x
	goto g
h:
	if k != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+336)))
	if l == n {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	o = d + 4
	p = d + 276
	goto i
j:
	m.StepsLeft = f - 1
	Fn9118(m, o, p, h, i, 187, b)
	a = m.M
	f = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto m
	}
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d+336)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	m.G0 = b + 16
	goto l
}
