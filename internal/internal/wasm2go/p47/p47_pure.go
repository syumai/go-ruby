package p47

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p37"
	"unsafe"
)

func Fn189(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ck, cl, cm, cn, co, g, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, d, aV, aW, aX, k, F, aY, ah, G, i, ai, cA, cB, cC int32
	var cD, cE, cF, cG, r, cH, s, cI, cJ, cK, cL, cM, R, aZ, cN, cO int32
	var a0, cP, S, aj, e, l, cQ, a1, ak, cR, cS, cT, cU, cV, H, cW int32
	var cX, cY, cZ, c0, al, am, an, ao, a2, c1, c2, c3, c4, c5, c6, c7 int32
	var a3, c8, ap, a4, c9, a5, a6, aq, ar, da, a7, T, a8, db, dc, a9 int32
	var dd, de, df, dg, dh, di, dj, I, dk, dl, dm, ba, dn, c, do, bb int32
	var bc, bd, as, be, at, dp, U, j, n, dq, V, dr, ds, bf, dt, o int32
	var du, dv, dw, bg, W, p, dx, bh, dy, au, dz, dA, dB, dC, dD, bi int32
	var dE, dF, q, bj, dG, dH, dI, dJ, dK, dL, dM, bk, dN, dO, bl, dP int32
	var bm, av, dQ, dR, bn, dS, bo, dT, dU, bp, dV, dW, bq, dX, dY, dZ int32
	var d0, br, bs, d1, bt, bu, d2, bv, bw, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, bx, eb, ec, ed, ee, ef, eg, eh, J, X, ei, ej, by, ek, bz int32
	var bA, bB, bC, bD, K, L, Y, bE, el, aw, t, Z, em, ax, ay, en int32
	var eo, aa, ep, bF, bG, bH, az, bI, bJ, bK, ab, N, O, P, Q, eq int32
	var bL, bM, bN, bO, bP, bQ, bR, er, es, bS, bT, bU, aA, aB, ac, aC int32
	var aD, et, aE, bV, bW, ad, eu, bX, bY, ae, aF, bZ, b0, aG, b1, aH int32
	var aI, u, b2, b3, aJ, aK, aL, b4, b5, ev, aM, b6, aN, aO, aP, aQ int32
	var ew, b7, ex, ey, ez, b8, aR, b9, ca, cb, cc, cd, eA, ce, eB, eC int32
	var eD, eE, eF, cf, eG, eH, aS, cg, eI, eJ, eK, eL, eM, eN, eO, ch int32
	var eP, eQ, af, eR, aT, aU, eS, ci, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var cj, e1, e2, e3, e4, e5, v, w, x, y, z, A, B, C, D, E int32
	var e6, e7, e8, e9, fa, fb, h, fc, fd, fe int32
	var ag int64
	f = 0
	ck = m.G1
	if ck == 2 {
		goto i
	}
	d = l0
	aV = f
	aW = f
	aX = f
	k = f
	F = f
	aY = f
	ah = f
	G = f
	i = f
	ai = f
j:
	cA = m.G1
	if cA == 2 {
		goto k
	}
	r = f
l:
	cH = m.G1
	if cH == 0 {
		goto m
	}
	S = aV
	aj = aW
	e = aX
	l = aY
n:
	cQ = m.G1
	a1 = 0
	if base.B2i32(cQ == a1)|base.B2i32(r == a1) != 0 {
		goto o
	}
	c = aj
p:
	do = m.G1
	if do == 0 {
		goto q
	}
	U = S
	j = ah
	n = ai
r:
	dq = m.G1
	if dq == 0 {
		goto s
	}
	V = U
t:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	o = G
v:
	du = m.G1
	if du == 0 {
		goto w
	}
	W = V
	p = F
x:
	dx = m.G1
	if W != 0 {
		goto y
	}
	bh = 1
z:
	if bh != 0 {
		goto A
	}
B:
	ei = m.G1
	if ei == 0 {
		goto C
	}
	bA = W
	bB = k
	bC = j
D:
	bD = bA
	K = bB
	L = p
	Y = bC
	bE = i
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto F
	}
	t = bD
	Z = bE
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	ay = Z
I:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	aa = ay
e:
	ep = m.G1
	if ep == 0 {
		goto L
	}
	bI = K
	bJ = L
	bK = Y
M:
	ab = t
	N = bI
	O = bJ
	P = bK
	Q = aa
c:
	eq = m.G1
	if eq == 0 {
		goto N
	}
	bM = ab
	bN = N
	bO = O
	bP = P
	bQ = o
	bR = Q
O:
	er = m.G1
	if er != 0 {
		goto P
	}
	es = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bS = es
	bT = c
Q:
	bU = bN
	aA = bO
	aB = bP
	ac = bS
	aC = bR
	aD = bT
R:
	et = m.G1
	if et == 0 {
		goto S
	}
	aN = aD
	aO = e
	aP = bU
	aQ = aA
T:
	ew = m.G1
	b7 = 0
	if n&base.B2i32(ew == b7) == b7 {
		goto U
	}
V:
	ez = m.G1
	if ez == 0 {
		goto W
	}
	b8 = aN
	aR = aO
	b9 = aP
	ca = aQ
	cb = aB
	cc = ac
	cd = aC
X:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(r == 5) != 0 {
		goto Y
	}
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 44
	co = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = cp
	aV = cq
	aW = cz
	aX = cr
	k = cs
	F = ct
	aY = cu
	ah = cv
	G = cy
	i = cw
	ai = cx
	goto j
b:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = E
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = D
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 44
	m.StepsLeft = b
	return 0
k:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	r = cG
	goto l
m:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&4096 != 0 {
		goto ab
	}
	if s&16777216 != 0 {
		goto ac
	}
	if d == 0 {
		goto ad
	}
	if d&3 != 0 {
		goto ae
	}
	if s&31 == 27 {
		goto af
	}
	if s&2048 != 0 {
		goto ag
	}
	if s&8192 != 0 {
		goto ah
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	R = s
	aZ = cM
ai:
	cN = base.B2i32(R&8192 == 0)
	if R&8192 == 0 {
		goto aj
	}
	a0 = int32(uint32(R)>>15) & 127
ak:
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	S = cP
	aj = cN
	e = a0
	l = aZ
	goto n
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b
	return cI
ac:
	m.StepsLeft = b
	return d
ad:
	m.StepsLeft = b
	return d
ae:
	m.StepsLeft = b
	return d
af:
	m.StepsLeft = b
	return d
ag:
	m.StepsLeft = b
	return d
ah:
	cJ = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	R = cL
	aZ = int32(uint32(cK-8) >> 2)
	goto ai
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a0 = cO
	goto ak
o:
	ak = 0
	cR = m.G1
	if cR == 2 {
		goto al
	}
	al = S
	am = ak
	an = 7
	ao = 20
	a2 = ak
am:
	c1 = m.G1
	if c1 == 2 {
		goto an
	}
	a3 = ak
ao:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
	aq = al
	ar = a2
aq:
	da = m.G1
	a7 = 0
	if base.B2i32(da == a7)|base.B2i32(a3 == a7) != 0 {
		goto ar
	}
	a9 = aq
as:
	dd = m.G1
	if dd == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		v = S
		w = aj
		x = e
		y = k
		z = F
		A = ah
		B = G
		C = i
		D = ai
		E = 0
		goto b
	}
	c = ba
	goto p
al:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	cX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	al = cW
	am = cX
	an = cY
	ao = cZ
	a2 = c0
	goto am
au:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = T
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aq
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ar
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ba = 0
	goto f
an:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a3 = c7
	goto ao
ap:
	ap = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if ap != 0 {
		goto av
	}
	a5 = ap
	a6 = 0
aw:
	aq = a5
	ar = a6
	goto aq
av:
	a4 = ap + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = a4
	a6 = c9
	goto aw
ar:
	T = 0
	a8 = 1
	m.StepsLeft = b - 1
	db = Fn1438(m, ar, am, an, T, T, T, a8, ao)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == a8 {
		goto au
	}
	a9 = db
	goto as
at:
	ba = a9
	goto f
q:
	bb = 0
	bc = base.B2i32(c&3 != bb)
	bd = bc | base.B2i32(c == bb)
	if bd != 0 {
		at = bc
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	be = base.B2i32(as&31 == 27)
	if as&31 == 27 {
		at = be
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as | 16777216
	at = be
g:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	U = base.B2i32(dp&32 == 0)
	j = at
	n = bd
	goto r
s:
	if U != 0 {
		bM = U
		bN = k
		bO = F
		bP = j
		bQ = G
		bR = i
		goto O
	}
	V = c + 16
	goto t
u:
	m.StepsLeft = b - 1
	ds = Fn1544(m, l, 4)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dt = m.G1
	if dt == bf {
		v = V
		w = c
		x = e
		y = k
		z = F
		A = j
		B = G
		C = i
		D = n
		E = bf
		goto b
	}
	o = ds
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dv&32 != 0 {
		goto ax
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bg = dw
ay:
	W = base.B2i32(e < 33)
	p = bg
	goto x
ax:
	bg = d + 8
	goto ay
y:
	bh = dx
	goto z
A:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(r == 2) != 0 {
		goto az
	}
aA:
	ef = m.G1
	if ef == 0 {
		goto aB
	}
	goto B
az:
	au = 0
	dz = m.G1
	if dz == 2 {
		goto aC
	}
	q = c
	bj = au
aD:
	dG = m.G1
	if dG == 2 {
		goto aE
	}
	bk = au
aF:
	dN = m.G1
	if dN == 0 {
		goto aG
	}
	bm = au
	av = bj
aH:
	dQ = m.G1
	if dQ == 0 {
		goto aI
	}
aJ:
	dW = m.G1
	bq = 0
	if base.B2i32(dW == bq)|base.B2i32(bk == bq) != 0 {
		goto aK
	}
aL:
	dY = m.G1
	if dY == 0 {
		goto a
	}
aM:
	dZ = m.G1
	if dZ == 0 {
		goto aN
	}
a:
	ee = m.G1
	if ee == 1 {
		v = W
		w = c
		x = e
		y = k
		z = p
		A = j
		B = o
		C = i
		D = n
		E = 2
		goto b
	}
	goto aA
aC:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	dF = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	q = dE
	bj = dF
	goto aD
aO:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = q
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = av
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	goto a
aE:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bk = dM
	goto aF
aG:
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*int32)(unsafe.Add(a, uint32(dO+552)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bl+13))))
	bm = base.B2i32(dP&8 == 0)
	av = bl
	goto aH
aI:
	if bm != 0 {
		goto aM
	}
	dR = *(*int32)(unsafe.Add(a, uint32(q&-65536)))
	bn = q & 65535
	dS = base.I32_div_u_s(bn, int32(640))
	bo = dR + dS<<2
	dT = *(*int32)(unsafe.Add(a, uint32(bo+456)))
	dU = base.I32_div_u_s(bn, int32(20))
	bp = int32(1) << (uint(dU) % 32)
	if dT&bp == 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bo+1280)))
	if dV&bp != 0 {
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1503(m, av, q)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aO
	}
	goto aL
aN:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if d0&32 == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(q&-65536)))
	bs = q & 65535
	d1 = base.I32_div_u_s(bs, int32(640))
	bt = br + d1<<2 + 1692
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	d2 = base.I32_div_u_s(bs, int32(20))
	bv = int32(1) << (uint(d2) % 32)
	if bu&bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = int32(int64(bv) | int64(bu))
	bw = br + 12
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	d4 = d3 | 2
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(d4)
	goto a
aB:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eg&32 != 0 {
		goto aP
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = eh
aQ:
	if 1073741824 <= uint32(e) {
		b8 = J
		aR = e
		b9 = k
		ca = p
		cb = j
		cc = o
		cd = i
		goto X
	}
	X = e << 2
	if X == 0 {
		ab = J
		N = X
		O = p
		P = j
		Q = i
		goto c
	}
	base.MemoryCopy(m, J, p, X)
	ab = J
	N = X
	O = p
	P = j
	Q = i
	goto c
aP:
	J = c + 8
	goto aQ
C:
	ej = base.B2i32(e <= 0)
	if e <= 0 {
		ab = ej
		N = k
		O = p
		P = j
		Q = i
		goto c
	}
	by = c + 8
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ek&32 != 0 {
		goto aR
	}
	bz = o
aS:
	bA = by
	bB = bz
	bC = e
	goto D
aR:
	bz = by
	goto aS
F:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	t = aw
	Z = base.B2i32(aw == 0)
	goto G
H:
	if Z != 0 {
		aa = Z
		goto e
	}
	ax = t & 3
	if ax != 0 {
		aa = ax
		goto e
	}
	ay = ax
	goto I
J:
	m.StepsLeft = b - 1
	Fn1499(m, c, t)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		v = t
		w = c
		x = e
		y = K
		z = L
		A = Y
		B = o
		C = ay
		D = n
		E = 3
		goto b
	}
	goto K
L:
	bF = 4
	bG = K + bF
	bH = L + bF
	az = Y - 1
	if az != 0 {
		bD = t
		K = bG
		L = bH
		Y = az
		bE = aa
		goto E
	}
	bI = bG
	bJ = bH
	bK = az
	goto M
N:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if bL&31 != 27 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = e
	bU = N
	aA = O
	aB = P
	ac = o
	aC = Q
	aD = d
	goto R
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = bL & -4169729
	goto aU
P:
	bS = bQ
	bT = bM
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(aD+16))) = ac
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&8192 != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	bW = aE
aW:
	ad = l - e
	if bW&8192 != 0 {
		goto aX
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bX = eu
aY:
	if ad == 0 {
		aK = ad
		aL = aA
		goto h
	}
	bY = e<<2 + bX
	ae = ad & 7
	if ae != 0 {
		goto aZ
	}
	b1 = bY
	aH = ad
	aI = ae
a0:
	if 4294967288 < uint32(e-l) {
		aK = aH
		aL = aI
		goto h
	}
	u = b1
	b2 = aH
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 8589934594
	*(*int64)(unsafe.Add(a, uint32(u))) = ag
	*(*int64)(unsafe.Add(a, uint32(u+24))) = ag
	*(*int64)(unsafe.Add(a, uint32(u+16))) = ag
	b3 = 8
	*(*int64)(unsafe.Add(a, uint32(u+b3))) = ag
	aJ = b2 - b3
	if aJ != 0 {
		u = u + 32
		b2 = aJ
		goto a1
	}
	aK = aJ
	aL = aI
h:
	if n != 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&31 == 27 {
		goto d
	}
	if b4&2048 != 0 {
		goto d
	}
	b5 = c + 12
	ev = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ev + 1
d:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = base.B2i32(aM&31 == 27)
	if b6 == 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
	aN = aM
	aO = b6
	aP = aK
	aQ = aL
	goto T
aV:
	bV = aE&-4161537 | l<<15
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	bW = bV
	goto aW
aX:
	bX = c + 8
	goto aY
aZ:
	aF = bY
	bZ = ae
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	b0 = aF + 4
	aG = bZ - 1
	if aG != 0 {
		aF = b0
		bZ = aG
		goto a4
	}
	b1 = b0
	aH = l - e - ae
	aI = aG
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(d))) = aM | 4096
	goto a3
U:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(r == 4) != 0 {
		goto a5
	}
a6:
	goto V
a5:
	m.StepsLeft = b - 1
	Fn1499(m, d, c)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		v = aN
		w = c
		x = aO
		y = aP
		z = aQ
		A = aB
		B = ac
		C = aC
		D = n
		E = 4
		goto b
	}
	goto a6
W:
	m.StepsLeft = b
	return c
Y:
	ce = 0
	eB = m.G1
	if eB == 2 {
		goto a7
	}
	aS = 4
	cg = ce
a8:
	eI = m.G1
	if eI == 2 {
		goto a9
	}
	ch = ce
ba:
	eP = m.G1
	if eP == 0 {
		goto bb
	}
	aT = aS
	aU = cg
bc:
	eS = m.G1
	ci = 0
	if base.B2i32(eS == ci)|base.B2i32(ch == ci) != 0 {
		goto bd
	}
be:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
bg:
	e4 = m.G1
	if e4 == 1 {
		v = b8
		w = c
		x = aR
		y = b9
		z = ca
		A = cb
		B = cc
		C = cd
		D = n
		E = 5
		goto b
	}
	goto Z
a7:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 8
	eF = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)))
	eH = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aS = eG
	cg = eH
	goto a8
bh:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aT
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aU
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 8
	goto bg
a9:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	ch = eO
	goto ba
bb:
	eQ = m.G0
	af = eQ - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af))) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aR
	eR = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = eR
	aU = af
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn1016(m, aT, 16898163, aU)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bP, bQ, bR, bS, bT, v, bU, bV, bW, bX, bY, bZ, b0, o, e int32
	var l, a7, E, a8, K, b1, b2, b3, b4, b5, b6, b7, d, b8, b9, a9 int32
	var F, c, ca, L, ai, aO, N, w, aj, cb, ba, aP, cc, bb, O, cd int32
	var ce, cf, cg, ch, P, ci, cj, ck, cl, cm, n, bc, bd, aQ, aR, cn int32
	var co, cp, cq, cr, cs, ct, ak, cu, be, al, am, cv, bf, cw, bg, cx int32
	var cy, p, cz, an, aS, ao, ap, cA, bh, bi, aq, ar, cB, bj, cC, cD int32
	var bk, cE, bl, aT, cF, cG, bm, cH, bn, bo, aU, aV, cI, cJ, cK, cL int32
	var bp, x, cM, aW, aX, aY, aZ, a0, cN, cO, cP, cQ, cR, cS, Q, cT int32
	var cU, cV, cW, a1, cX, bq, as, R, G, cY, at, cZ, c0, c1, br, c2 int32
	var bs, r, c3, bt, S, au, c4, c5, c6, c7, bu, y, c8, c9, s, da int32
	var db, dc, T, dd, av, de, df, bv, dg, dh, bw, z, di, bx, dj, dk int32
	var by, bz, U, V, dl, dm, dn, bA, q, aw, ax, t, do, ay, dp, dq int32
	var W, X, dr, ds, dt, bB, bC, du, bD, dv, bE, az, Y, H, dw, bF int32
	var dx, dy, a2, dz, aA, dA, dB, dC, dD, u, A, B, dE, dF, dG, aB int32
	var dH, aC, dI, aD, dJ, bG, dK, dL, bH, C, dM, bI, dN, dO, bJ, bK int32
	var Z, aa, dP, dQ, dR, bL, I, bM, aE, aF, dS, bN, ab, aG, dT, dU int32
	var dV, dW, bO, aH, dX, dY, aI, dZ, d0, ac, aJ, aK, aL, aM, d1, aN int32
	var a3, a4, a5, a6, d2, d3, d4, ad, ae, af, ag, ah, d5, d6, d7, f int32
	var g, h, i, j, k, d8, d9, ea, eb, ec, ed, D, ee, ef, eg int32
	J = 0
	bP = m.G1
	if bP == 2 {
		goto h
	}
	o = l0
	e = l1
	l = l2
	a7 = J
	E = J
	a8 = J
	K = J
i:
	b1 = m.G1
	if b1 == 2 {
		goto j
	}
	d = J
k:
	b8 = m.G1
	if b8 == 0 {
		goto l
	}
	F = a7
	c = a8
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	N = F
	w = E
	aj = K
o:
	cb = m.G1
	if cb == 0 {
		goto p
	}
	aP = N
q:
	cc = m.G1
	bb = 0
	if base.B2i32(cc == bb)|base.B2i32(d == bb) != 0 {
		goto r
	}
s:
	a1 = aP
f:
	cX = m.G1
	if cX == 0 {
		goto t
	}
	as = o
	R = a1
	G = aj
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	at = as
w:
	cZ = m.G1
	if cZ|at != 0 {
		goto x
	}
	r = G >> 1
y:
	c3 = m.G1
	if c3 == 0 {
		goto z
	}
	S = at
	au = G
A:
	c4 = m.G1
	if c4|au == 0 {
		y = S >> 1
		goto B
	}
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	bu = au
D:
	y = bu
B:
	c8 = m.G1
	if c8 == 0 {
		goto E
	}
	s = S
F:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	T = e
H:
	dd = m.G1
	if dd != 0 {
		goto I
	}
	av = base.B2i32(T != 2)
J:
	de = m.G1
	if de == 0 {
		goto K
	}
L:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	bw = T
N:
	z = bw
O:
	di = m.G1
	if di == 0 {
		goto P
	}
	U = z
	V = av
Q:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
S:
	dn = m.G1
	if dn == 0 {
		goto T
	}
	bA = s
	q = U
	aw = r
	ax = V
	t = y
U:
	do = m.G1
	if do != 0 {
		goto V
	}
	ay = base.B2i32(aw == 0)
W:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	W = ay
	X = aw
Y:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
aa:
	dt = m.G1
	if dt == 0 {
		ac = W
		aJ = q
		aK = X
		aL = ax
		aM = t
		goto d
	}
	bB = W
	bC = X
ab:
	du = m.G1
	if du == 0 {
		goto ac
	}
	az = bB
	Y = bC
	H = ax
ad:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	a2 = az
af:
	dz = m.G1
	if dz != 0 {
		goto ag
	}
	aA = base.B2i32(a2 == 0)
ah:
	dA = m.G1
	if dA == 0 {
		goto ai
	}
	u = aA
	A = Y
	B = t
aj:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	aB = q
al:
	dH = m.G1
	if dH != 0 {
		goto am
	}
	aC = base.B2i32(aB != 2)
an:
	dI = m.G1
	if dI == 0 {
		goto ao
	}
	aD = aB
ap:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 9) != 0 {
		goto aq
	}
	bH = aD
ar:
	C = bH
as:
	dM = m.G1
	if dM == 0 {
		goto at
	}
	Z = C
	aa = aC
au:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
aw:
	dR = m.G1
	if dR == 0 {
		goto ax
	}
	bL = u
	I = Z
	bM = A
	aE = aa
	aF = B
ay:
	dS = m.G1
	if dS == 0 {
		goto az
	}
	ab = bL
	aG = bM
aA:
	dT = m.G1
	if dT|aG == 0 {
		aH = ab >> 1
		goto aB
	}
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
	bO = aG
aD:
	aH = bO
aB:
	dX = m.G1
	if dX == 0 {
		goto aE
	}
	aI = ab
aF:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 12) != 0 {
		goto aG
	}
aH:
	ac = aI
	aJ = I
	aK = aH
	aL = aE
	aM = aF
d:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	aN = ac
	a3 = aJ
	a4 = aK
	a5 = aL
	a6 = aM
aJ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 13) != 0 {
		goto aK
	}
aL:
	d4 = m.G1
	if d4 == 0 {
		goto aM
	}
	ad = aN
	ae = a3
	af = a4
	ag = a5
	ah = a6
c:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 14) != 0 {
		goto aN
	}
aO:
	d7 = m.G1
	if d7 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	o = bU
	e = b0
	l = bV
	a7 = bW
	E = bX
	a8 = bY
	K = bZ
	goto i
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = k
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = j
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 28
	m.StepsLeft = b
	return 0
j:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d = b7
	goto k
l:
	b9 = m.G0
	a9 = b9 - 48
	m.G0 = a9
	F = base.B2i32(uint32(o-4) <= 4294967293)
	c = a9
	goto m
n:
	if F != 0 {
		aN = o
		a3 = e
		a4 = F
		a5 = E
		a6 = K
		goto aJ
	}
	if l == 0 {
		ad = o
		ae = e
		af = F
		ag = E
		ah = K
		goto c
	}
	if l&3 != 0 {
		ad = o
		ae = e
		af = F
		ag = E
		ah = K
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = L & 31
	if ai == 27 {
		ad = o
		ae = e
		af = L
		ag = E
		ah = ai
		goto c
	}
	aO = L & 2048
	if aO != 0 {
		ad = o
		ae = e
		af = L
		ag = aO
		ah = ai
		goto c
	}
	N = L
	w = aO
	aj = base.B2i32(ai != 5)
	goto o
p:
	if aj != 0 {
		a1 = N
		goto f
	}
	ba = base.B2i32(N&49152 == 0)
	if N&49152 == 0 {
		a1 = ba
		goto f
	}
	aP = ba
	goto q
r:
	O = 0
	cd = m.G1
	if cd == 2 {
		goto aQ
	}
	n = l
	bc = O
	bd = O
	aQ = O
	aR = O
aR:
	cn = m.G1
	if cn == 2 {
		goto aS
	}
	ak = O
aT:
	cu = m.G1
	if cu == 0 {
		goto aU
	}
	al = bc
	am = bd
aV:
	cv = m.G1
	if am != 0 {
		goto aW
	}
	bf = 1
aX:
	if bf == 0 {
		x = al
		goto b
	}
	cw = m.G1
	bg = 0
	if base.B2i32(cw == bg)|base.B2i32(ak == bg) != 0 {
		goto aY
	}
aZ:
	cy = m.G1
	if cy == 0 {
		goto a0
	}
	an = al
	aS = am
	ao = aQ
	ap = aR
a1:
	cA = m.G1
	if cA == 0 {
		goto a2
	}
	aq = an
	ar = aS
a3:
	cB = m.G1
	if ar != 0 {
		goto a4
	}
	bj = 1
a5:
	if bj != 0 {
		goto a6
	}
	aT = aq
a7:
	cF = m.G1
	if cF == 0 {
		goto a8
	}
	bn = aT
	bo = ar
a9:
	aU = bn
	aV = bo
ba:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ak == 2) != 0 {
		goto bb
	}
bc:
	cK = m.G1
	if cK == 0 {
		goto bd
	}
	bp = aU
be:
	x = bp
b:
	cM = m.G1
	if cM == 0 {
		goto bf
	}
g:
	cW = m.G1
	if cW == 1 {
		f = o
		g = e
		h = aP
		i = w
		j = aj
		k = 0
		goto a
	}
	goto s
aQ:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = ci
	bc = cm
	bd = cj
	aQ = cl
	aR = ck
	goto aR
e:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = a0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aY
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	goto g
aS:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ak = ct
	goto aT
aU:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	al = be
	am = base.B2i32(be&1074321408 == 0)
	goto aV
aW:
	bf = cv
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3983(m, n)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aW = al
		aX = am
		aY = aQ
		aZ = aR
		a0 = 0
		goto e
	}
	goto aZ
a0:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p&8192 == 0 {
		x = p
		goto b
	}
	if p&1073745920 == 0 {
		x = p
		goto b
	}
	if n == 0 {
		x = p
		goto b
	}
	if n&3 != 0 {
		x = p
		goto b
	}
	if p&31 == 27 {
		x = p
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	an = p
	aS = 1
	ao = base.B2i32(uint32(p&532676608) < 12582912)
	ap = cz
	goto a1
a2:
	if ao != 0 {
		aU = an
		aV = aS
		goto ba
	}
	bh = 127
	bi = int32(uint32(an)>>22) & bh
	aq = bi
	ar = base.B2i32(bi != bh)
	goto a3
a4:
	bj = cB
	goto a5
a6:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ak == 1) != 0 {
		goto bg
	}
	bl = aq
bh:
	aT = bl
	goto a7
bg:
	m.StepsLeft = b - 1
	cD = Fn604(m, n)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cE = m.G1
	if cE == bk {
		aW = aq
		aX = ar
		aY = ao
		aZ = ap
		a0 = bk
		goto e
	}
	bl = cD
	goto bh
a8:
	m.StepsLeft = b - 1
	cG = Fn611(m, aT)
	a = m.M
	b = m.StepsLeft
	bm = cG + 12
	cH = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = bm
	bo = cH
	goto a9
bb:
	m.StepsLeft = b - 1
	Fn3975(m, n, ap, 0, aV)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aW = aU
		aX = aV
		aY = ao
		aZ = ap
		a0 = 2
		goto e
	}
	goto bc
bd:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = cL
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(n))) = x & -3145729
	goto g
t:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	as = base.B2i32(o != 3)
	R = bq & 1
	G = bq
	goto u
v:
	if as != 0 {
		bA = as
		q = e
		aw = R
		ax = w
		t = G
		goto U
	}
	at = base.B2i32(R == 0)
	goto w
x:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 1) != 0 {
		goto bi
	}
	bs = R
bj:
	r = bs
	goto y
bi:
	m.StepsLeft = b - 1
	c1 = Fn2657(m, G)
	a = m.M
	b = m.StepsLeft
	br = 1
	c2 = m.G1
	if c2 == br {
		f = at
		g = e
		h = R
		i = w
		j = G
		k = br
		goto a
	}
	bs = c1
	goto bj
z:
	bt = *(*int32)(unsafe.Add(a, uint32(e+4)))
	S = bt
	au = base.B2i32(bt&1 == 0)
	goto A
C:
	m.StepsLeft = b - 1
	c6 = Fn2657(m, S)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		f = S
		g = e
		h = r
		i = w
		j = au
		k = 2
		goto a
	}
	bu = c6
	goto D
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = c9
	goto F
G:
	m.StepsLeft = b - 1
	db = Fn2847(m, s, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		f = s
		g = e
		h = r
		i = w
		j = y
		k = 3
		goto a
	}
	T = db
	goto H
I:
	av = w
	goto J
K:
	if av != 0 {
		z = T
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto L
M:
	bv = 1
	m.StepsLeft = b - 1
	dg = Fn171(m, bv, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == bv {
		f = s
		g = T
		h = r
		i = av
		j = y
		k = 4
		goto a
	}
	bw = dg
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if bx&8192 != 0 {
		goto bk
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z+8)))
	dk = *(*int32)(unsafe.Add(a, uint32(z+16)))
	by = dj
	bz = dk
bl:
	U = bz
	V = by
	goto Q
bk:
	by = int32(uint32(bx)>>15) & 127
	bz = z + 8
	goto bl
R:
	m.StepsLeft = b - 1
	Fn227(m, l, r, y, U, V)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		f = s
		g = U
		h = r
		i = V
		j = y
		k = 5
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 44
	ac = s
	aJ = U
	aK = r
	aL = V
	aM = y
	goto d
V:
	ay = bA
	goto W
X:
	if ay != 0 {
		bB = ay
		bC = aw
		goto ab
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q+4)))
	W = dq
	X = t >> 1
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn181(m, l, X, W)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = W
		g = q
		h = X
		i = ax
		j = t
		k = 6
		goto a
	}
	goto aa
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if bD&8192 != 0 {
		goto bm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bE = dv
bn:
	az = bE
	Y = c + 36
	H = c + 32
	goto ad
bm:
	bE = int32(uint32(bD)>>15) & 127
	goto bn
ae:
	bF = 1
	m.StepsLeft = b - 1
	dx = Fn3267(m, t, Y, H, az, bF)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bF {
		f = az
		g = q
		h = Y
		i = H
		j = t
		k = 7
		goto a
	}
	a2 = dx
	goto af
ag:
	aA = a2
	goto ah
ai:
	if aA != 0 {
		bL = aA
		I = q
		bM = Y
		aE = H
		aF = t
		goto ay
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	u = dD
	A = dB
	B = dC
	goto aj
ak:
	m.StepsLeft = b - 1
	dF = Fn2847(m, u, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		f = u
		g = q
		h = A
		i = H
		j = B
		k = 8
		goto a
	}
	aB = dF
	goto al
am:
	aC = H
	goto an
ao:
	if aC != 0 {
		C = aB
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	aD = c + 16
	goto ap
aq:
	bG = 1
	m.StepsLeft = b - 1
	dK = Fn171(m, bG, aD)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bG {
		f = u
		g = aD
		h = A
		i = aC
		j = B
		k = 9
		goto a
	}
	bH = dK
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if bI&8192 != 0 {
		goto bo
	}
	dN = *(*int32)(unsafe.Add(a, uint32(C+8)))
	dO = *(*int32)(unsafe.Add(a, uint32(C+16)))
	bJ = dN
	bK = dO
bp:
	Z = bK
	aa = bJ
	goto au
bo:
	bJ = int32(uint32(bI)>>15) & 127
	bK = C + 8
	goto bp
av:
	m.StepsLeft = b - 1
	Fn227(m, l, B, A, Z, aa)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		f = u
		g = Z
		h = A
		i = aa
		j = B
		k = 10
		goto a
	}
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 44
	ac = u
	aJ = Z
	aK = A
	aL = aa
	aM = B
	goto d
az:
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	ab = bN
	aG = base.B2i32(bN&1 == 0)
	goto aA
aC:
	m.StepsLeft = b - 1
	dV = Fn2657(m, ab)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		f = ab
		g = I
		h = aG
		i = aE
		j = aF
		k = 11
		goto a
	}
	bO = dV
	goto aD
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aI = dY
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn181(m, l, aH, aI)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		f = aI
		g = I
		h = aH
		i = aE
		j = aF
		k = 12
		goto a
	}
	goto aH
aI:
	m.G0 = c + 48
	m.StepsLeft = b
	return ac
aK:
	m.StepsLeft = b - 1
	Fn4903(m, aN, 2, 3)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		f = aN
		g = a3
		h = a4
		i = a5
		j = a6
		k = 13
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn1119(m, l)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		f = ad
		g = ae
		h = af
		i = ag
		j = ah
		k = 14
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d8, d9, ea, eb, ec, e, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, c, z, f, ch, ci, bm, cj, bn, bo, A, B, eo, ep, eq int32
	var er, es, et, eu, d, ev, bp, ew, ck, bq, br, ax, ex, cl, cm, ay int32
	var S, bs, cn, az, bt, ey, ez, aA, eA, co, eB, eC, Y, eD, cp, aB int32
	var cq, cr, eE, bu, aC, cs, bv, ct, cu, cv, cw, cx, cy, bw, bx, by int32
	var bz, F, G, eF, aD, eG, eH, eI, N, Z, T, H, eJ, cz, eK, cA int32
	var eL, eM, eN, eO, eP, aa, eQ, eR, eS, eT, eU, bA, bB, bC, bD, cB int32
	var eV, eW, eX, eY, eZ, e0, e1, cC, e2, bE, cD, e3, cE, cF, bF, bG int32
	var e4, cG, aE, cH, e5, e6, cI, e7, e8, e9, fa, fb, fc, fd, ab, fe int32
	var ff, fg, cJ, cK, fh, bH, fi, aF, fj, cL, fk, fl, fm, fn, fo, ac int32
	var fp, fq, fr, fs, ft, bI, bJ, bK, bL, cM, fu, fv, fw, fx, fy, fz int32
	var fA, cN, fB, bM, cO, fC, cP, cQ, bN, bO, fD, cR, aG, cS, fE, fF int32
	var cT, fG, fH, fI, fJ, fK, fL, fM, ad, fN, fO, fP, cU, fQ, U, fR int32
	var cV, bP, fS, fT, fU, bQ, fV, cW, cX, aH, I, aI, fW, fX, fY, fZ int32
	var cY, aJ, ae, cZ, f0, f1, af, f2, f3, f4, c0, bR, c1, c2, f5, C int32
	var O, P, c3, c4, c5, bS, f6, c6, c7, c8, f7, c9, da, bT, aK, bU int32
	var f8, aL, f9, ga, gb, gc, gd, aM, ge, gf, gg, gh, ag, db, dc, dd int32
	var gi, gj, gk, gl, gm, gn, gp, bV, gq, gr, de, gs, aN, aO, bW, gt int32
	var df, gu, gv, Q, gw, bX, gx, bY, gy, gz, dg, gA, gB, gC, gD, dh int32
	var di, dj, gE, gF, gG, gH, gI, gJ, aP, gK, gL, gM, dk, gN, w, gO int32
	var dl, dm, dn, do, dp, dq, ah, dr, D, ai, J, ds, aj, V, gP, dt int32
	var bZ, W, gQ, du, gR, gS, dv, dw, dx, aQ, b0, b1, gT, dy, dz, dA int32
	var dB, dC, dD, dE, X, dF, gU, b2, dG, ak, dH, dI, E, R, dJ, g int32
	var K, dK, gV, al, dL, gW, gX, dM, b3, b4, aR, dN, dO, dP, gY, h int32
	var b5, gZ, dQ, g0, g1, g2, g3, g4, am, g5, g6, g7, g8, g9, L, aS int32
	var aT, aU, dR, ha, hb, hc, hd, he, hf, hg, aV, hh, hi, an, hj, dS int32
	var hk, dT, hl, hm, ao, hn, ho, hp, dU, hq, dV, b6, hr, b7, hs, ht int32
	var hu, dW, dX, hv, b8, b9, ca, hw, hx, hy, hz, hA, hB, ap, hC, hD int32
	var hE, dY, hF, aW, hG, hH, cb, cc, hI, hJ, aq, hK, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, hL, hM, hN, cd, hO, a5, a6, ar, as, a7, a8, a9 int32
	var ba, hP, hQ, at, hR, dZ, hS, hT, hU, hV, hW, bb, hX, hY, hZ, h0 int32
	var x, bc, ce, d0, h1, h2, h3, h4, h5, h6, h7, au, h8, h9, bd, ia int32
	var be, av, ib, bf, ic, d1, id, ie, aw, ig, ih, ii, d2, ij, d3, cf int32
	var ik, il, im, cg, in, bg, io, ip, iq, d4, d5, ir, bh, bi, bj, is int32
	var it, iu, iv, iw, ix, bk, iy, iz, iA, d6, iB, d7, iC, bl, iD, i int32
	var j, k, l, n, o, p, q, r, s, t, u, iE, iF, iG, iH, iI int32
	var iJ, v, iK, iL, iM int32
	_ = gz
	y = 0
	d8 = m.G1
	if d8 == 2 {
		goto p
	}
	c = l0
	z = l1
	f = l2
	ch = y
	ci = y
	bm = y
	cj = y
	bn = y
	bo = y
	A = y
	B = y
q:
	eo = m.G1
	if eo == 2 {
		goto r
	}
	d = y
s:
	ev = m.G1
	if ev == 0 {
		goto t
	}
	bq = ch
	br = ci
	ax = cj
u:
	ex = m.G1
	if ex == 0 {
		goto v
	}
	cl = br
	cm = bn
w:
	ay = bq
	S = cl
	bs = bm
	cn = ax
	az = cm
	bt = bo
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey == 0 {
		goto y
	}
	aA = cn
z:
	eA = m.G1
	co = 0
	if base.B2i32(eA == co)|base.B2i32(d == co) != 0 {
		goto A
	}
	Y = bs
B:
	eD = m.G1
	if eD == 0 {
		goto C
	}
	ct = ay
	cu = S
	cv = Y
	cw = aA
	cx = az
	cy = bt
D:
	bw = ct
	bx = cu
	by = cv
	bz = cw
	F = cx
	G = cy
E:
	eF = m.G1
	if eF != 0 {
		goto F
	}
	aD = base.B2i32(16 < bw)
G:
	eG = m.G1
	if eG == 0 {
		goto H
	}
	N = aD
	Z = bx
	T = by
	H = bz
I:
	eJ = m.G1
	if H != 0 {
		goto J
	}
	cz = 1
K:
	if cz != 0 {
		goto L
	}
	aF = Z
M:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	U = aF
O:
	fR = m.G1
	if fR == 0 {
		goto P
	}
	bP = N
Q:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	bQ = T
S:
	fV = m.G1
	if fV == 0 {
		goto T
	}
	cX = bP
U:
	aH = cX
	I = U
	aI = bQ
V:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 4) != 0 {
		goto W
	}
X:
	fY = m.G1
	if fY == 0 {
		goto Y
	}
	cY = f
Z:
	aJ = c
	ae = z
	cZ = cY
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G1
	if f0 == 0 {
		goto ab
	}
	af = cZ
ac:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
ae:
	f4 = m.G1
	if f4 == 0 {
		goto af
	}
	c1 = aJ
	c2 = ae
ag:
	f5 = m.G1
	if f5 == 0 {
		bl = I
		goto c
	}
	C = c1
	O = c2
	P = af
	c3 = aH
	c4 = I
	c5 = aI
	bS = H
ah:
	f6 = m.G1
	if f6 == 0 {
		goto ai
	}
	bT = c3
	aK = c4
	bU = c5
aj:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(d == 6) != 0 {
		goto ak
	}
	w = G
al:
	gO = m.G1
	if gO == 0 {
		goto am
	}
	dn = bT
	do = aK
	dp = bS
	dq = B
an:
	ah = P
	dr = dn
	D = do
	ai = bU
	J = dp
	ds = F
	aj = A
	V = dq
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = m.G1
	if gP == 0 {
		goto ap
	}
	bZ = dr
	W = ds
aq:
	gQ = m.G1
	if gQ == 0 {
		goto ar
	}
	aQ = ah
	b0 = bZ
	b1 = W
as:
	gT = m.G1
	if gT == 0 {
		goto at
	}
	dy = aj
au:
	dz = aQ
	dA = b0
	dB = D
	dC = ai
	dD = J
	dE = b1
	X = dy
	dF = V
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = m.G1
	if gU == 0 {
		goto aw
	}
	ak = dz
	dH = dB
	dI = dC
	E = dD
	R = dF
ax:
	dJ = dA
	g = dH
	K = dI
	dK = dE
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = m.G1
	if gV == 0 {
		goto az
	}
	h = dJ
	b5 = dK
aA:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 7) != 0 {
		goto aB
	}
	aW = b5
aC:
	hG = m.G1
	if hG == 0 {
		goto aD
	}
	cc = aW
aE:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 8) != 0 {
		goto aF
	}
aG:
	aq = cc
d:
	hK = m.G1
	if hK == 0 {
		goto aH
	}
	aX = ak
	aY = h
	aZ = g
	a0 = K
	a1 = E
	a2 = aq
	a3 = X
	a4 = R
f:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 9) != 0 {
		goto aI
	}
	cd = aZ
aJ:
	hO = m.G1
	if hO == 0 {
		bl = cd
		goto c
	}
	a5 = aX
	a6 = aY
	ar = cd
	as = a0
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
g:
	hP = m.G1
	if hP == 0 {
		goto aK
	}
	at = a6
aL:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 10) != 0 {
		goto aM
	}
	d7 = at
aN:
	iC = m.G1
	if iC == 0 {
		goto aO
	}
	bl = ar
c:
	iD = m.G1
	if iD == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 44
	ec = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+32))
	el = *(*int32)(unsafe.Add(a, uint32(e)+36))
	em = *(*int32)(unsafe.Add(a, uint32(e)+40))
	en = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ed
	z = en
	f = ee
	ch = ef
	ci = eg
	bm = ei
	cj = eh
	bn = ej
	bo = ek
	A = el
	B = em
	goto q
a:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = u
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = t
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 44
	m.StepsLeft = b
	return 0
r:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	d = eu
	goto s
t:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp&8192 != 0 {
		goto aQ
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ck = ew
aR:
	bq = ck
	br = bp
	ax = base.B2i32(c <= 0)
	goto u
aQ:
	ck = int32(uint32(bp)>>15) & 127
	goto aR
v:
	if ax != 0 {
		bw = bq
		bx = br
		by = bm
		bz = ax
		F = bn
		G = bo
		goto E
	}
	cl = z
	cm = c
	goto w
y:
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	aA = ez
	goto z
A:
	m.StepsLeft = b - 1
	eB = Fn2845(m, aA, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		i = c
		j = z
		k = f
		l = ay
		n = S
		o = bs
		p = aA
		q = az
		r = bt
		s = A
		t = B
		u = 0
		goto a
	}
	Y = eB
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(S))) = Y
	cp = S + 4
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aB&8192 != 0 {
		goto aS
	}
	cr = Y + 8
	eE = *(*int32)(unsafe.Add(a, uint32(cr)))
	bu = cr
	aC = eE
aT:
	cs = aC + ay
	bv = az - 1
	if bv != 0 {
		ay = cs
		S = cp
		bs = aC
		cn = bu
		az = bv
		bt = aB
		goto x
	}
	ct = cs
	cu = cp
	cv = aC
	cw = bu
	cx = bv
	cy = aB
	goto D
aS:
	cq = int32(uint32(aB) >> 15)
	bu = cq
	aC = cq & 127
	goto aT
F:
	aD = bw
	goto G
H:
	if aD != 0 {
		C = c
		O = z
		P = f
		c3 = aD
		c4 = bx
		c5 = by
		bS = bz
		goto ah
	}
	eH = *(*int32)(unsafe.Add(a, _consts[3]))
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	N = eI
	Z = eH
	T = 1
	H = 0
	goto I
J:
	cz = eJ
	goto K
L:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 1) != 0 {
		goto aU
	}
	bH = Z
aV:
	fi = m.G1
	if fi == 0 {
		aH = N
		I = bH
		aI = T
		goto V
	}
	aF = bH
	goto M
aU:
	cA = 0
	eL = m.G1
	if eL == 2 {
		goto aW
	}
	bA = N
	bB = Z
	bC = 8199
	bD = 8
	cB = cA
aX:
	eV = m.G1
	if eV == 2 {
		goto aY
	}
	cC = cA
aZ:
	e2 = m.G1
	if e2 == 0 {
		goto a0
	}
	bF = bA
	bG = cB
a1:
	e4 = m.G1
	cG = 0
	if base.B2i32(e4 == cG)|base.B2i32(cC == cG) != 0 {
		goto a2
	}
	cI = bF
a3:
	e7 = m.G1
	if e7 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cK = 1
	fh = m.G1
	if fh == cK {
		i = c
		j = z
		k = f
		l = N
		n = Z
		o = T
		p = H
		q = F
		r = G
		s = A
		t = B
		u = cK
		goto a
	}
	bH = cJ
	goto aV
aW:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 20
	eP = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	eR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bA = eQ
	bB = eR
	bC = eS
	bD = eT
	cB = eU
	goto aX
a5:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = aE
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bG
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	cJ = 0
	goto h
aY:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	cC = e1
	goto aZ
a0:
	bE = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	if bE != 0 {
		goto a6
	}
	cE = bE
	cF = 0
a7:
	bF = cE
	bG = cF
	goto a1
a6:
	cD = bE + 12
	e3 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = cD
	cF = e3
	goto a7
a2:
	aE = 0
	cH = 1
	m.StepsLeft = b - 1
	e5 = Fn1438(m, bG, bB, bC, aE, aE, aE, cH, bD)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == cH {
		goto a5
	}
	cI = e5
	goto a3
a4:
	cJ = cI
	goto h
N:
	cL = 0
	fk = m.G1
	if fk == 2 {
		goto a8
	}
	bI = N
	bJ = aF
	bK = 7
	bL = 20
	cM = cL
a9:
	fu = m.G1
	if fu == 2 {
		goto ba
	}
	cN = cL
bb:
	fB = m.G1
	if fB == 0 {
		goto bc
	}
	bN = bI
	bO = cM
bd:
	fD = m.G1
	cR = 0
	if base.B2i32(fD == cR)|base.B2i32(cN == cR) != 0 {
		goto be
	}
	cT = bN
bf:
	fG = m.G1
	if fG == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fQ = m.G1
	if fQ == 1 {
		i = c
		j = z
		k = f
		l = N
		n = aF
		o = T
		p = H
		q = F
		r = G
		s = A
		t = B
		u = 2
		goto a
	}
	U = cU
	goto O
a8:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 20
	fo = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(ac)))
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bI = fp
	bJ = fq
	bK = fr
	bL = fs
	cM = ft
	goto a9
bh:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aG
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bO
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 20
	cU = 0
	goto i
ba:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cN = fA
	goto bb
bc:
	bM = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if bM != 0 {
		goto bi
	}
	cP = bM
	cQ = 0
bj:
	bN = cP
	bO = cQ
	goto bd
bi:
	cO = bM + 12
	fC = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = cO
	cQ = fC
	goto bj
be:
	aG = 0
	cS = 1
	m.StepsLeft = b - 1
	fE = Fn1438(m, bO, bJ, bK, aG, aG, aG, cS, bL)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == cS {
		goto bh
	}
	cT = fE
	goto bf
bg:
	cU = cT
	goto i
P:
	cV = U + 12
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	bP = cV
	goto Q
R:
	m.StepsLeft = b - 1
	fT = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		i = c
		j = z
		k = f
		l = bP
		n = U
		o = T
		p = H
		q = F
		r = G
		s = A
		t = B
		u = 3
		goto a
	}
	bQ = fT
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = 0
	cW = U + 16
	*(*int32)(unsafe.Add(a, uint32(cW))) = bQ
	cX = cW
	goto U
W:
	m.StepsLeft = b - 1
	Fn316(m, I, f)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		i = c
		j = z
		k = f
		l = aH
		n = I
		o = aI
		p = H
		q = F
		r = G
		s = A
		t = B
		u = 4
		goto a
	}
	goto X
Y:
	fZ = base.B2i32(c <= 0)
	if c <= 0 {
		bl = I
		goto c
	}
	cY = fZ
	goto Z
ab:
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = f1
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn316(m, I, af)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = aJ
		j = ae
		k = af
		l = aH
		n = I
		o = aI
		p = H
		q = F
		r = G
		s = A
		t = B
		u = 5
		goto a
	}
	goto ae
af:
	c0 = ae + 4
	bR = aJ - 1
	if bR != 0 {
		aJ = bR
		ae = c0
		cZ = af
		goto aa
	}
	c1 = bR
	c2 = c0
	goto ag
ai:
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if c6&8192 != 0 {
		goto bk
	}
	c8 = P + 8
	f7 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = c8
	da = f7
bl:
	bT = c9
	aK = da
	bU = 0
	goto aj
bk:
	c7 = int32(uint32(c6) >> 15)
	c9 = c7
	da = c7 & 127
	goto bl
ak:
	aL = 0
	f9 = m.G1
	if f9 == 2 {
		goto bm
	}
	ag = aK
	db = aL
	dc = aL
	dd = aL
bn:
	gi = m.G1
	if gi == 2 {
		goto bo
	}
	bV = aL
bp:
	gq = m.G1
	if gq == 0 {
		goto bq
	}
	aN = db
	aO = dc
	bW = dd
br:
	gt = m.G1
	df = 0
	if base.B2i32(gt == df)|base.B2i32(bV == df) != 0 {
		goto bs
	}
	Q = aN
bt:
	gw = m.G1
	if gw == 0 {
		goto bu
	}
	bX = aO
bv:
	gx = m.G1
	if gx == 0 {
		goto bw
	}
	bY = bX
bx:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(bV == 1) != 0 {
		goto by
	}
bz:
	gB = m.G1
	if gB == 0 {
		goto bA
	}
j:
	gD = m.G1
	if gD == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gN = m.G1
	if gN == 1 {
		i = C
		j = O
		k = P
		l = bT
		n = aK
		o = bU
		p = bS
		q = F
		r = G
		s = A
		t = B
		u = 6
		goto a
	}
	w = dk
	goto al
bm:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 16
	gd = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	gf = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ag = ge
	db = gh
	dc = gf
	dd = gg
	goto bn
l:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = dj
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ag
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bW
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 16
	dk = 0
	goto k
bo:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	bV = gp
	goto bp
bq:
	gr = *(*int32)(unsafe.Add(a, _consts[4]))
	if 4 < uint32(ag) {
		goto bC
	}
	de = 48
bD:
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = gs
	aO = gr
	bW = de
	goto br
bC:
	de = 44
	goto bD
bs:
	m.StepsLeft = b - 1
	gu = Fn1440(m, aN, aO, 8, bW)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		dh = aN
		di = aO
		dj = 0
		goto l
	}
	Q = gu
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 2
	bX = base.B2i32(uint32(ag) < 5)
	goto bv
bw:
	if bX != 0 {
		goto j
	}
	bY = Q + 12
	goto bx
by:
	m.StepsLeft = b - 1
	gz = Fn3934(m, bY, 17111240, ag)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gA = m.G1
	if gA == dg {
		dh = Q
		di = bY
		dj = dg
		goto l
	}
	goto bz
bA:
	gC = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = gC | 32768
	goto j
bB:
	dk = Q
	goto k
am:
	dl = w + 4
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = dl
	do = dm
	dp = P + 8
	dq = P + 16
	goto an
ap:
	dt = *(*int32)(unsafe.Add(a, uint32(ah)))
	bZ = dt & 8192
	W = dt
	goto aq
ar:
	if bZ == 0 {
		goto bE
	}
	dv = base.B2i32(uint32(D) < uint32(int32(uint32(W)>>15)&127))
	if uint32(D) < uint32(int32(uint32(W)>>15)&127) {
		a5 = ah
		a6 = J
		ar = D
		as = ai
		a7 = J
		a8 = dv
		a9 = aj
		ba = V
		goto g
	}
	dw = J
	dx = dv
bF:
	aQ = base.B2i32(C <= 0)
	b0 = dw
	b1 = dx
	goto as
bE:
	du = *(*int32)(unsafe.Add(a, uint32(J)))
	gR = base.B2i32(du <= D)
	if du <= D {
		dw = gR
		dx = W
		goto bF
	}
	gS = *(*int32)(unsafe.Add(a, uint32(V)))
	a5 = ah
	a6 = gS
	ar = D
	as = ai
	a7 = J
	a8 = W
	a9 = aj
	ba = V
	goto g
at:
	if aQ != 0 {
		aX = aQ
		aY = b0
		aZ = D
		a0 = ai
		a1 = J
		a2 = b1
		a3 = aj
		a4 = V
		goto f
	}
	dy = 0
	goto au
aw:
	b2 = *(*int32)(unsafe.Add(a, uint32(X<<2+O)))
	dG = 0
	ak = b2
	dH = dG
	dI = dG
	E = b2 + 8
	R = b2 + 16
	goto ax
az:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al&8192 == 0 {
		goto bG
	}
	dM = base.B2i32(uint32(g) < uint32(int32(uint32(al)>>15)&127))
	if uint32(g) < uint32(int32(uint32(al)>>15)&127) {
		dO = E
		dP = dM
		goto m
	}
	b3 = E
	b4 = dM
bH:
	aR = X + 1
	dN = base.B2i32(aR != C)
	if aR != C {
		dz = dN
		dA = b3
		dB = g
		dC = K
		dD = E
		dE = b4
		X = aR
		dF = R
		goto av
	}
	aX = dN
	aY = b3
	aZ = g
	a0 = K
	a1 = E
	a2 = b4
	a3 = aR
	a4 = R
	goto f
m:
	gY = *(*int32)(unsafe.Add(a, uint32(dO+K)))
	h = gY
	b5 = dP
	goto aA
bG:
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	gW = base.B2i32(dL <= g)
	if dL <= g {
		b3 = gW
		b4 = al
		goto bH
	}
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	dO = gX
	dP = al
	goto m
aB:
	dQ = 0
	g0 = m.G1
	if g0 == 2 {
		goto bI
	}
	L = w
	aS = h
	aT = 205
	aU = h
	dR = dQ
bJ:
	ha = m.G1
	if ha == 2 {
		goto bK
	}
	aV = dQ
bL:
	hh = m.G1
	if hh == 0 {
		goto bM
	}
	an = dR
bN:
	hj = m.G1
	if an != 0 {
		goto bO
	}
	dS = 1
bP:
	if dS != 0 {
		goto bQ
	}
	b6 = an
bR:
	hr = m.G1
	if hr != 0 {
		goto bS
	}
	b7 = L + 12
bT:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(aV == 2) != 0 {
		goto bU
	}
	dW = b6
bV:
	dX = dW
bW:
	hv = m.G1
	if hv == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hF = m.G1
	if hF == 1 {
		i = C
		j = O
		k = ak
		l = h
		n = g
		o = K
		p = E
		q = b5
		r = w
		s = X
		t = R
		u = 7
		goto a
	}
	aW = dY
	goto aC
bI:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 20
	g4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(am)))
	g6 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	L = g5
	aS = g9
	aT = g6
	aU = g7
	dR = g8
	goto bJ
e:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = ca
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b8
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = b9
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 20
	dY = 0
	goto n
bK:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	aV = hg
	goto bL
bM:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	an = hi & 128
	goto bN
bO:
	dS = hj
	goto bP
bQ:
	hk = m.G1
	dT = 0
	if base.B2i32(hk == dT)|base.B2i32(aV == dT) != 0 {
		goto bY
	}
	ao = an
bZ:
	hn = m.G1
	if base.B2i32(hn == 0)&base.B2i32(ao != -1) != 0 {
		dX = ao
		goto bW
	}
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(aV == 1) != 0 {
		goto b0
	}
	dV = ao
b1:
	b6 = dV
	goto bR
bY:
	m.StepsLeft = b - 1
	hl = Fn1640(m, L, aS, aT, aU)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		b8 = L
		b9 = an
		ca = 0
		goto e
	}
	ao = hl
	goto bZ
b0:
	m.StepsLeft = b - 1
	hp = Fn1638(m, L)
	a = m.M
	b = m.StepsLeft
	dU = 1
	hq = m.G1
	if hq == dU {
		b8 = L
		b9 = ao
		ca = dU
		goto e
	}
	dV = hp
	goto b1
bS:
	b7 = L
	goto bT
bU:
	m.StepsLeft = b - 1
	ht = Fn3956(m, b7, aS, aT, aU)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		b8 = b7
		b9 = b6
		ca = 2
		goto e
	}
	dW = ht
	goto bV
bX:
	dY = dX
	goto n
aD:
	if aW != 0 {
		aq = aW
		goto d
	}
	hH = base.B2i32(h == 0)
	if h == 0 {
		aq = hH
		goto d
	}
	cb = h & 3
	if cb != 0 {
		aq = cb
		goto d
	}
	cc = cb
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1499(m, w, h)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		i = C
		j = O
		k = ak
		l = h
		n = g
		o = K
		p = E
		q = cc
		r = w
		s = X
		t = R
		u = 8
		goto a
	}
	goto aG
aH:
	dJ = h
	g = g + 1
	K = K + 4
	dK = aq
	goto ay
aI:
	m.StepsLeft = b - 1
	hM = Fn1673(m, w)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		i = C
		j = O
		k = aX
		l = aY
		n = aZ
		o = a0
		p = a1
		q = a2
		r = w
		s = a3
		t = a4
		u = 9
		goto a
	}
	cd = hM
	goto aJ
aK:
	hQ = *(*int32)(unsafe.Add(a, uint32(a6+as)))
	at = hQ
	goto aL
aM:
	dZ = 0
	hS = m.G1
	if hS == 2 {
		goto b2
	}
	x = w
	bc = at
	ce = at
	d0 = dZ
b3:
	h1 = m.G1
	if h1 == 2 {
		goto b4
	}
	au = dZ
b5:
	h8 = m.G1
	if h8 == 0 {
		goto b6
	}
	be = ce
	av = d0
b7:
	ib = m.G1
	if ib == 0 {
		goto b8
	}
	bf = be
b9:
	ic = m.G1
	d1 = 0
	if base.B2i32(ic == d1)|base.B2i32(au == d1) != 0 {
		goto ca
	}
	aw = bf
cb:
	ig = m.G1
	if base.B2i32(ig == 0)&base.B2i32(aw != -1) != 0 {
		d5 = aw
		goto cc
	}
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(au == 1) != 0 {
		goto cd
	}
	d3 = aw
ce:
	cf = d3
cf:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(au == 2) != 0 {
		goto cg
	}
	cg = x
ch:
	in = m.G1
	if in != 0 {
		goto ci
	}
	bg = av + 8
cj:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(au == 3) != 0 {
		goto ck
	}
	d4 = bg
cl:
	d5 = d4
cc:
	ir = m.G1
	if ir == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iB = m.G1
	if iB == 1 {
		i = C
		j = O
		k = a5
		l = at
		n = ar
		o = as
		p = a7
		q = a8
		r = w
		s = a9
		t = ba
		u = 10
		goto a
	}
	d7 = d6
	goto aN
b2:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(bb)))
	hY = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	x = hX
	bc = h0
	ce = hY
	d0 = hZ
	goto b3
b:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = bj
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = av
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 16
	d6 = 0
	goto o
b4:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	au = h7
	goto b5
b6:
	h9 = m.G0
	bd = h9 - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = x
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	be = ia & 128
	av = bd
	goto b7
b8:
	if be != 0 {
		cf = be
		goto cf
	}
	bf = av + 8
	goto b9
ca:
	m.StepsLeft = b - 1
	id = Fn1640(m, x, bc, 1026, bf)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		bh = x
		bi = bf
		bj = 0
		goto b
	}
	aw = id
	goto cb
cd:
	m.StepsLeft = b - 1
	ii = Fn1638(m, x)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	ij = m.G1
	if ij == d2 {
		bh = x
		bi = aw
		bj = d2
		goto b
	}
	d3 = ii
	goto ce
cg:
	m.StepsLeft = b - 1
	il = Fn1638(m, x)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		bh = x
		bi = cf
		bj = 2
		goto b
	}
	cg = il
	goto ch
ci:
	bg = cf
	goto cj
ck:
	m.StepsLeft = b - 1
	ip = Fn3956(m, cg, bc, 1026, bg)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		bh = cg
		bi = bg
		bj = 3
		goto b
	}
	d4 = ip
	goto cl
cm:
	m.G0 = av + 16
	d6 = d5
	goto o
aO:
	ah = a5
	dr = d7
	D = ar + 1
	ai = as + 4
	J = a7
	ds = a8
	aj = a9
	V = ba
	goto ao
aP:
	m.StepsLeft = b
	return bl
}
func Fn290(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, eA, eB, eC, eD, eE, E, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var c, cS, J, aL, aM, l, n, P, o, eO, eP, eQ, eR, eS, eT, eU int32
	var i, eV, Q, eW, ar, as, aN, R, aO, eX, cT, bT, eY, cU, at, eZ int32
	var e0, e1, e2, e3, au, e4, e5, e6, e7, e8, g, cV, cW, bU, bV, e9 int32
	var fa, fb, fc, fd, fe, ff, aP, fg, cX, aQ, aR, fh, cY, fi, cZ, fj int32
	var fk, p, fl, aS, bW, aT, aU, fm, c0, c1, aV, aW, fn, c2, fo, fp int32
	var c3, fq, c4, bX, fr, fs, c5, ft, c6, c7, bY, bZ, fu, fv, fw, fx int32
	var c8, S, fy, b0, b1, b2, b3, b4, fz, fA, fB, fC, fD, fE, av, fF int32
	var fG, fH, fI, fJ, fK, c9, b5, aw, fL, fM, b6, aX, b7, e, fN, fO int32
	var fP, fQ, da, db, aY, ax, b8, aZ, fR, dc, dd, fS, de, df, b9, a0 int32
	var ca, fT, a1, fU, fV, fW, fX, fY, a2, fZ, f0, f1, f2, ay, dg, dh int32
	var di, f3, f4, f5, f6, f7, f8, f9, cb, ga, gb, dj, gc, a3, a4, cc int32
	var gd, dk, ge, gf, T, gg, cd, gh, ce, gi, gj, dl, gk, gl, gm, gn int32
	var dm, dn, do, gp, gq, gr, gs, gt, gu, a5, gv, gw, gx, dp, dq, gy int32
	var K, gz, dr, ds, dt, du, F, U, dv, dw, q, L, gA, a6, dx, gB int32
	var gC, dy, dz, gD, cf, V, gE, gF, gG, a7, gH, dA, gI, gJ, gK, gL int32
	var gM, a8, gN, gO, gP, gQ, r, a9, cg, dB, gR, gS, gT, gU, gV, gW int32
	var gX, az, gY, gZ, ba, g0, bb, aA, g1, bc, g2, dC, g3, g4, aB, g5 int32
	var g6, g7, dD, g8, dE, ch, g9, ha, hb, ci, hc, bd, hd, he, hf, dF int32
	var dG, hg, be, bf, bg, hh, hi, hj, hk, hl, hm, bh, hn, ho, hp, dH int32
	var hq, cj, hr, dI, bi, dJ, ck, cl, cm, cn, hs, dK, dL, ht, dM, dN int32
	var co, bj, cp, hu, bk, hv, hw, hx, hy, hz, bl, hA, hB, hC, hD, aC int32
	var dO, dP, dQ, hE, hF, hG, hH, hI, hJ, hK, cq, hL, hM, dR, hN, bm int32
	var bn, cr, hO, dS, hP, hQ, W, hR, cs, hS, ct, hT, hU, dT, hV, hW int32
	var hX, hY, dU, dV, dW, hZ, h0, h1, h2, h3, h4, bo, h5, h6, h7, dX int32
	var h8, X, h9, dY, dZ, d0, d1, N, al, d2, d3, G, Y, ia, bp, d4 int32
	var ib, ic, d5, d6, id, cu, am, ie, d7, ig, ih, ii, ij, ik, bq, il int32
	var im, in, io, s, br, cv, d8, ip, iq, ir, is, it, iu, iv, aD, iw int32
	var ix, bs, iy, bt, aE, iz, bu, iA, d9, iB, iC, aF, iD, iE, iF, ea int32
	var iG, eb, cw, iH, iI, iJ, cx, iK, bv, iL, iM, iN, ec, ed, iO, bw int32
	var bx, by, iP, iQ, iR, iS, iT, iU, bz, iV, iW, iX, ee, iY, cy, iZ int32
	var O, d, aG, an, f, j, k, i0, i1, ef, eg, i2, ao, aH, Z, ap int32
	var bA, i3, i4, aI, i5, i6, i7, i8, i9, aJ, ja, jb, jc, jd, je, h int32
	var eh, ei, cz, cA, jf, jg, jh, ji, jj, jk, jl, bB, jm, ej, bC, bD int32
	var jn, ek, jo, el, jp, jq, t, jr, bE, cB, bF, bG, js, em, en, bH int32
	var bI, jt, eo, ju, jv, ep, jw, eq, cC, jx, jy, er, jz, es, et, cD int32
	var cE, jA, jB, jC, jD, eu, aa, jE, cF, cG, cH, cI, cJ, jF, jG, jH int32
	var jI, jJ, jK, aK, jL, jM, jN, jO, jP, jQ, ev, aq, jR, ew, ab, bJ int32
	var bK, ex, jS, ey, jT, ac, H, cK, bL, bM, bN, bO, bP, bQ, bR, jU int32
	var jV, jW, jX, jY, ez, cL, cM, cN, cO, cP, cQ, bS, cR, jZ, ad, ae int32
	var af, ag, ah, ai, aj, ak, j0, j1, j2, u, v, w, x, y, z, A int32
	var B, C, j3, j4, j5, j6, j7, j8, I, j9, ka, kb int32
	_, _ = gj, hU
	D = 0
	eA = m.G1
	if eA == 2 {
		goto y
	}
	c = l0
	cS = D
	J = D
	aL = D
	aM = D
	l = D
	n = D
	P = D
	o = D
z:
	eO = m.G1
	if eO == 2 {
		goto A
	}
	i = D
B:
	eV = m.G1
	if eV != 0 {
		goto C
	}
	Q = base.B2i32(c == 0)
D:
	eW = m.G1
	if eW == 0 {
		goto E
	}
	aN = Q
	R = aL
	aO = aM
F:
	eX = m.G1
	if eX == 0 {
		goto G
	}
	bT = aN
H:
	eY = m.G1
	cU = 0
	if base.B2i32(eY == cU)|base.B2i32(i == cU) != 0 {
		goto I
	}
J:
	fJ = m.G1
	if fJ == 0 {
		goto K
	}
	c9 = R
L:
	b5 = bT
	aw = c9
l:
	fL = m.G1
	if fL == 0 {
		goto M
	}
	aX = b5
	b7 = aw
	e = P
N:
	fN = m.G1
	if fN == 0 {
		goto O
	}
	aY = aX
	ax = J
	b8 = b7
	aZ = aO
P:
	fR = m.G1
	if fR == 0 {
		goto Q
	}
	b9 = aY
	a0 = b8
	ca = aZ
R:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(i == 1) != 0 {
		goto S
	}
	K = l
T:
	gz = m.G1
	if gz == 0 {
		goto U
	}
	dt = b9
	du = a0
	F = n
	U = o
V:
	dv = dt
	dw = ax
	q = du
	L = ca
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = m.G1
	if gA == 0 {
		goto X
	}
	cf = dv
	V = dw
Y:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(i == 2) != 0 {
		goto Z
	}
	a7 = cf
aa:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(i == 3) != 0 {
		goto ab
	}
	cj = a7
ac:
	hr = m.G1
	if hr == 0 {
		goto ad
	}
	dI = cj
	bi = V
	dJ = q
	ck = L
	cl = K
	cm = F
	cn = U
ae:
	hs = m.G1
	if hs == 0 {
		goto af
	}
	co = dI
	bj = dJ
	cp = ck
ag:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(i == 4) != 0 {
		goto ah
	}
	X = cl
ai:
	h9 = m.G1
	if h9 == 0 {
		goto aj
	}
	d0 = co
	d1 = bj
	N = cm
	al = cn
ak:
	d2 = d0
	d3 = bi
	G = d1
	Y = cp
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia == 0 {
		goto am
	}
	cu = d2
	am = d3
an:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(i == 5) != 0 {
		goto ao
	}
	cy = cu
ap:
	iZ = m.G1
	if iZ == 0 {
		goto aq
	}
	O = cy
	d = am
	aG = G
	an = Y
	f = X
	j = N
	k = al
e:
	i0 = m.G1
	if i0 == 0 {
		goto ar
	}
	Z = O
	ap = aG
	bA = an
as:
	i3 = m.G1
	if i3 == 0 {
		goto at
	}
au:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(i == 6) != 0 {
		goto av
	}
aw:
	jP = m.G1
	if jP == 0 {
		goto ax
	}
	ev = d
ay:
	aq = ev
m:
	jR = m.G1
	if jR == 0 {
		goto az
	}
	bP = Z
	bQ = aq
	bR = bA
aA:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(i == 7) != 0 {
		goto aB
	}
aC:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(i == 8) != 0 {
		goto aD
	}
aE:
	jY = m.G1
	if jY != 0 {
		goto aF
	}
	ez = c
aG:
	cL = bP
	cM = bQ
	cN = ap
	cO = bR
	cP = f
	cQ = j
	bS = ez
	cR = k
n:
	jZ = m.G1
	if jZ == 0 {
		goto aH
	}
	ad = cL
	ae = cM
	af = cN
	ag = cO
	ah = cP
	ai = cQ
	aj = bS
	ak = cR
b:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(i == 9) != 0 {
		goto aI
	}
aJ:
	j2 = m.G1
	if j2 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 36
	eE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(E)))
	eG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(E)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(E)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(E)+32))
	eN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = eF
	cS = eN
	J = eG
	aL = eH
	aM = eI
	l = eJ
	n = eK
	P = eL
	o = eM
	goto z
a:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = C
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = B
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 36
	m.StepsLeft = b
	return 0
A:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	i = eU
	goto B
C:
	Q = cS
	goto D
E:
	if Q != 0 {
		ad = Q
		ae = J
		af = aL
		ag = aM
		ah = l
		ai = n
		aj = P
		ak = o
		goto b
	}
	if c&3 != 0 {
		ad = Q
		ae = J
		af = aL
		ag = aM
		ah = l
		ai = n
		aj = P
		ak = o
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = ar & 31
	if as == 27 {
		ad = Q
		ae = J
		af = ar
		ag = as
		ah = l
		ai = n
		aj = P
		ak = o
		goto b
	}
	if ar&2048 != 0 {
		ad = Q
		ae = J
		af = ar
		ag = as
		ah = l
		ai = n
		aj = P
		ak = o
		goto b
	}
	aN = base.B2i32(as != 5)
	R = ar
	aO = as
	goto F
G:
	if aN != 0 {
		b5 = aN
		aw = R
		goto l
	}
	cT = base.B2i32(R&49152 == 0)
	if R&49152 == 0 {
		b5 = cT
		aw = R
		goto l
	}
	bT = cT
	goto H
I:
	at = 0
	eZ = m.G1
	if eZ == 2 {
		goto aL
	}
	g = c
	cV = at
	cW = at
	bU = at
	bV = at
aM:
	e9 = m.G1
	if e9 == 2 {
		goto aN
	}
	aP = at
aO:
	fg = m.G1
	if fg == 0 {
		goto aP
	}
	aQ = cV
	aR = cW
aQ:
	fh = m.G1
	if aR != 0 {
		goto aR
	}
	cY = 1
aS:
	if cY == 0 {
		S = aQ
		goto c
	}
	fi = m.G1
	cZ = 0
	if base.B2i32(fi == cZ)|base.B2i32(aP == cZ) != 0 {
		goto aT
	}
aU:
	fk = m.G1
	if fk == 0 {
		goto aV
	}
	aS = aQ
	bW = aR
	aT = bU
	aU = bV
aW:
	fm = m.G1
	if fm == 0 {
		goto aX
	}
	aV = aS
	aW = bW
aY:
	fn = m.G1
	if aW != 0 {
		goto aZ
	}
	c2 = 1
a0:
	if c2 != 0 {
		goto a1
	}
	bX = aV
a2:
	fr = m.G1
	if fr == 0 {
		goto a3
	}
	c6 = bX
	c7 = aW
a4:
	bY = c6
	bZ = c7
a5:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aP == 2) != 0 {
		goto a6
	}
a7:
	fw = m.G1
	if fw == 0 {
		goto a8
	}
	c8 = bY
a9:
	S = c8
c:
	fy = m.G1
	if fy == 0 {
		goto ba
	}
o:
	fI = m.G1
	if fI == 1 {
		u = bT
		v = J
		w = R
		x = aO
		y = l
		z = n
		A = P
		B = o
		C = 0
		goto a
	}
	goto J
aL:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 20
	e3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(au)))
	e5 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g = e4
	cV = e8
	cW = e5
	bU = e7
	bV = e6
	goto aM
i:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b4
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(av))) = g
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = b2
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	goto o
aN:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	aP = ff
	goto aO
aP:
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = cX
	aR = base.B2i32(cX&1074321408 == 0)
	goto aQ
aR:
	cY = fh
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3983(m, g)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		b0 = aQ
		b1 = aR
		b2 = bU
		b3 = bV
		b4 = 0
		goto i
	}
	goto aU
aV:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p&8192 == 0 {
		S = p
		goto c
	}
	if p&1073745920 == 0 {
		S = p
		goto c
	}
	if g == 0 {
		S = p
		goto c
	}
	if g&3 != 0 {
		S = p
		goto c
	}
	if p&31 == 27 {
		S = p
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aS = p
	bW = 1
	aT = base.B2i32(uint32(p&532676608) < 12582912)
	aU = fl
	goto aW
aX:
	if aT != 0 {
		bY = aS
		bZ = bW
		goto a5
	}
	c0 = 127
	c1 = int32(uint32(aS)>>22) & c0
	aV = c1
	aW = base.B2i32(c1 != c0)
	goto aY
aZ:
	c2 = fn
	goto a0
a1:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aP == 1) != 0 {
		goto bb
	}
	c4 = aV
bc:
	bX = c4
	goto a2
bb:
	m.StepsLeft = b - 1
	fp = Fn604(m, g)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	fq = m.G1
	if fq == c3 {
		b0 = aV
		b1 = aW
		b2 = aT
		b3 = aU
		b4 = c3
		goto i
	}
	c4 = fp
	goto bc
a3:
	m.StepsLeft = b - 1
	fs = Fn611(m, bX)
	a = m.M
	b = m.StepsLeft
	c5 = fs + 12
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = c5
	c7 = ft
	goto a4
a6:
	m.StepsLeft = b - 1
	Fn3975(m, g, aU, 0, bZ)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		b0 = bY
		b1 = bZ
		b2 = aT
		b3 = aU
		b4 = 2
		goto i
	}
	goto a7
a8:
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	c8 = fx
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(g))) = S & -3145729
	goto o
K:
	fK = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = fK
	goto L
M:
	if aw&8192 != 0 {
		goto bd
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b6 = fM
be:
	aX = base.B2i32(b6 < 2)
	b7 = b6
	e = 2
	goto N
bd:
	b6 = int32(uint32(aw)>>15) & 127
	goto be
O:
	if aX != 0 {
		cL = aX
		cM = J
		cN = b7
		cO = aO
		cP = l
		cQ = n
		bS = e
		cR = o
		goto n
	}
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+8)))
	m.StepsLeft = b - 1
	fQ = Fn4896(m, fP)
	a = m.M
	b = m.StepsLeft
	da = base.B2i32(fQ != 0)
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = base.B2i32(da == 0)
	ax = db
	b8 = da
	aZ = db & 8192
	goto P
Q:
	if aY != 0 {
		dI = aY
		bi = ax
		dJ = b8
		ck = aZ
		cl = l
		cm = n
		cn = o
		goto ae
	}
	if aZ != 0 {
		goto bf
	}
	dd = c + 8
	fS = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = dd
	df = fS
bg:
	b9 = de
	a0 = df
	ca = 0
	goto R
bf:
	dc = int32(uint32(ax) >> 15)
	de = dc
	df = dc & 127
	goto bg
S:
	a1 = 0
	fU = m.G1
	if fU == 2 {
		goto bh
	}
	ay = a0
	dg = a1
	dh = a1
	di = a1
bi:
	f3 = m.G1
	if f3 == 2 {
		goto bj
	}
	cb = a1
bk:
	ga = m.G1
	if ga == 0 {
		goto bl
	}
	a3 = dg
	a4 = dh
	cc = di
bm:
	gd = m.G1
	dk = 0
	if base.B2i32(gd == dk)|base.B2i32(cb == dk) != 0 {
		goto bn
	}
	T = a3
bo:
	gg = m.G1
	if gg == 0 {
		goto bp
	}
	cd = a4
bq:
	gh = m.G1
	if gh == 0 {
		goto br
	}
	ce = cd
bs:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(cb == 1) != 0 {
		goto bt
	}
bu:
	gl = m.G1
	if gl == 0 {
		goto bv
	}
p:
	gn = m.G1
	if gn == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dq = 1
	gy = m.G1
	if gy == dq {
		u = b9
		v = ax
		w = a0
		x = ca
		y = l
		z = n
		A = e
		B = o
		C = dq
		goto a
	}
	K = dp
	goto T
bh:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 16
	fY = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ay = fZ
	dg = f2
	dh = f0
	di = f1
	goto bi
r:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = do
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ay
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cc
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	dp = 0
	goto q
bj:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	cb = f9
	goto bk
bl:
	gb = *(*int32)(unsafe.Add(a, _consts[4]))
	if 4 < uint32(ay) {
		goto bx
	}
	dj = 48
by:
	gc = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = gc
	a4 = gb
	cc = dj
	goto bm
bx:
	dj = 44
	goto by
bn:
	m.StepsLeft = b - 1
	ge = Fn1440(m, a3, a4, 8, cc)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		dm = a3
		dn = a4
		do = 0
		goto r
	}
	T = ge
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 2
	cd = base.B2i32(uint32(ay) < 5)
	goto bq
br:
	if cd != 0 {
		goto p
	}
	ce = T + 12
	goto bs
bt:
	m.StepsLeft = b - 1
	gj = Fn3934(m, ce, 17111240, ay)
	a = m.M
	b = m.StepsLeft
	dl = 1
	gk = m.G1
	if gk == dl {
		dm = T
		dn = ce
		do = dl
		goto r
	}
	goto bu
bv:
	gm = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = gm | 32768
	goto p
bw:
	dp = T
	goto q
U:
	dr = K + 4
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	dt = dr
	du = ds
	F = c + 8
	U = c + 16
	goto V
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&8192 == 0 {
		goto bz
	}
	if uint32(int32(uint32(a6)>>15)&127) <= uint32(q) {
		O = F
		d = a6
		aG = q
		an = L
		f = K
		j = F
		k = U
		goto e
	}
	dy = F
bA:
	dz = dy + L
	gD = *(*int32)(unsafe.Add(a, uint32(dz)))
	cf = dz
	V = gD
	goto Y
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(F)))
	gB = base.B2i32(dx <= q)
	if dx <= q {
		O = gB
		d = a6
		aG = q
		an = L
		f = K
		j = F
		k = U
		goto e
	}
	gC = *(*int32)(unsafe.Add(a, uint32(U)))
	dy = gC
	goto bA
Z:
	m.StepsLeft = b - 1
	gF = Fn5057(m, V)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		u = cf
		v = V
		w = q
		x = L
		y = K
		z = F
		A = e
		B = U
		C = 2
		goto a
	}
	a7 = gF
	goto aa
ab:
	dA = 0
	gI = m.G1
	if gI == 2 {
		goto bB
	}
	r = K
	a9 = a7
	cg = V
	dB = dA
bC:
	gR = m.G1
	if gR == 2 {
		goto bD
	}
	az = dA
bE:
	gY = m.G1
	if gY == 0 {
		goto bF
	}
	bb = cg
	aA = dB
bG:
	g1 = m.G1
	if g1 == 0 {
		goto bH
	}
	bc = bb
bI:
	g2 = m.G1
	dC = 0
	if base.B2i32(g2 == dC)|base.B2i32(az == dC) != 0 {
		goto bJ
	}
	aB = bc
bK:
	g5 = m.G1
	if base.B2i32(g5 == 0)&base.B2i32(aB != -1) != 0 {
		dG = aB
		goto bL
	}
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(az == 1) != 0 {
		goto bM
	}
	dE = aB
bN:
	ch = dE
bO:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(az == 2) != 0 {
		goto bP
	}
	ci = r
bQ:
	hc = m.G1
	if hc != 0 {
		goto bR
	}
	bd = aA + 8
bS:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(az == 3) != 0 {
		goto bT
	}
	dF = bd
bU:
	dG = dF
bL:
	hg = m.G1
	if hg == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hq = m.G1
	if hq == 1 {
		u = a7
		v = V
		w = q
		x = L
		y = K
		z = F
		A = e
		B = U
		C = 3
		goto a
	}
	cj = dH
	goto ac
bB:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 16
	gM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(a8)))
	gO = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	r = gN
	a9 = gQ
	cg = gO
	dB = gP
	goto bC
f:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = bg
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = aA
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 16
	dH = 0
	goto s
bD:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	az = gX
	goto bE
bF:
	gZ = m.G0
	ba = gZ - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = r
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bb = g0 & 128
	aA = ba
	goto bG
bH:
	if bb != 0 {
		ch = bb
		goto bO
	}
	bc = aA + 8
	goto bI
bJ:
	m.StepsLeft = b - 1
	g3 = Fn1640(m, r, a9, 1026, bc)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		be = r
		bf = bc
		bg = 0
		goto f
	}
	aB = g3
	goto bK
bM:
	m.StepsLeft = b - 1
	g7 = Fn1638(m, r)
	a = m.M
	b = m.StepsLeft
	dD = 1
	g8 = m.G1
	if g8 == dD {
		be = r
		bf = aB
		bg = dD
		goto f
	}
	dE = g7
	goto bN
bP:
	m.StepsLeft = b - 1
	ha = Fn1638(m, r)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		be = r
		bf = ch
		bg = 2
		goto f
	}
	ci = ha
	goto bQ
bR:
	bd = ch
	goto bS
bT:
	m.StepsLeft = b - 1
	he = Fn3956(m, ci, a9, 1026, bd)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		be = ci
		bf = bd
		bg = 3
		goto f
	}
	dF = he
	goto bU
bV:
	m.G0 = aA + 16
	dH = dG
	goto s
ad:
	dv = cj
	dw = V
	q = q + 1
	L = L + 4
	goto W
af:
	if ck != 0 {
		goto bW
	}
	dL = c + 8
	ht = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = dL
	dN = ht
bX:
	co = dM
	bj = dN
	cp = 0
	goto ag
bW:
	dK = int32(uint32(bi) >> 15)
	dM = dK
	dN = dK & 127
	goto bX
ah:
	bk = 0
	hv = m.G1
	if hv == 2 {
		goto bY
	}
	aC = bj
	dO = bk
	dP = bk
	dQ = bk
bZ:
	hE = m.G1
	if hE == 2 {
		goto b0
	}
	cq = bk
b1:
	hL = m.G1
	if hL == 0 {
		goto b2
	}
	bm = dO
	bn = dP
	cr = dQ
b3:
	hO = m.G1
	dS = 0
	if base.B2i32(hO == dS)|base.B2i32(cq == dS) != 0 {
		goto b4
	}
	W = bm
b5:
	hR = m.G1
	if hR == 0 {
		goto b6
	}
	cs = bn
b7:
	hS = m.G1
	if hS == 0 {
		goto b8
	}
	ct = cs
b9:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(cq == 1) != 0 {
		goto ca
	}
cb:
	hW = m.G1
	if hW == 0 {
		goto cc
	}
t:
	hY = m.G1
	if hY == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h8 = m.G1
	if h8 == 1 {
		u = co
		v = bi
		w = bj
		x = cp
		y = cl
		z = cm
		A = e
		B = cn
		C = 4
		goto a
	}
	X = dX
	goto ai
bY:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 16
	hz = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bl)))
	hB = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aC = hA
	dO = hD
	dP = hB
	dQ = hC
	goto bZ
v:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = dW
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aC
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cr
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 16
	dX = 0
	goto u
b0:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	cq = hK
	goto b1
b2:
	hM = *(*int32)(unsafe.Add(a, _consts[4]))
	if 4 < uint32(aC) {
		goto ce
	}
	dR = 48
cf:
	hN = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = hN
	bn = hM
	cr = dR
	goto b3
ce:
	dR = 44
	goto cf
b4:
	m.StepsLeft = b - 1
	hP = Fn1440(m, bm, bn, 8, cr)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		dU = bm
		dV = bn
		dW = 0
		goto v
	}
	W = hP
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(W+8))) = 2
	cs = base.B2i32(uint32(aC) < 5)
	goto b7
b8:
	if cs != 0 {
		goto t
	}
	ct = W + 12
	goto b9
ca:
	m.StepsLeft = b - 1
	hU = Fn3934(m, ct, 17111240, aC)
	a = m.M
	b = m.StepsLeft
	dT = 1
	hV = m.G1
	if hV == dT {
		dU = W
		dV = ct
		dW = dT
		goto v
	}
	goto cb
cc:
	hX = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = hX | 32768
	goto t
cd:
	dX = W
	goto u
aj:
	dY = X + 4
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	d0 = dY
	d1 = dZ
	N = c + 8
	al = c + 16
	goto ak
am:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&8192 == 0 {
		goto cg
	}
	if uint32(int32(uint32(bp)>>15)&127) <= uint32(G) {
		O = N
		d = bp
		aG = G
		an = Y
		f = X
		j = N
		k = al
		goto e
	}
	d5 = N
ch:
	d6 = d5 + Y
	id = *(*int32)(unsafe.Add(a, uint32(d6)))
	cu = d6
	am = id
	goto an
cg:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	ib = base.B2i32(d4 <= G)
	if d4 <= G {
		O = ib
		d = bp
		aG = G
		an = Y
		f = X
		j = N
		k = al
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(al)))
	d5 = ic
	goto ch
ao:
	d7 = 0
	ig = m.G1
	if ig == 2 {
		goto ci
	}
	s = X
	br = am
	cv = am
	d8 = d7
cj:
	ip = m.G1
	if ip == 2 {
		goto ck
	}
	aD = d7
cl:
	iw = m.G1
	if iw == 0 {
		goto cm
	}
	bt = cv
	aE = d8
cn:
	iz = m.G1
	if iz == 0 {
		goto co
	}
	bu = bt
cp:
	iA = m.G1
	d9 = 0
	if base.B2i32(iA == d9)|base.B2i32(aD == d9) != 0 {
		goto cq
	}
	aF = bu
cr:
	iD = m.G1
	if base.B2i32(iD == 0)&base.B2i32(aF != -1) != 0 {
		ed = aF
		goto cs
	}
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(aD == 1) != 0 {
		goto ct
	}
	eb = aF
cu:
	cw = eb
cv:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(aD == 2) != 0 {
		goto cw
	}
	cx = s
cx:
	iK = m.G1
	if iK != 0 {
		goto cy
	}
	bv = aE + 8
cz:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(aD == 3) != 0 {
		goto cA
	}
	ec = bv
cB:
	ed = ec
cs:
	iO = m.G1
	if iO == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iY = m.G1
	if iY == 1 {
		u = cu
		v = am
		w = G
		x = Y
		y = X
		z = N
		A = e
		B = al
		C = 5
		goto a
	}
	cy = ee
	goto ap
ci:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 16
	ik = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(bq)))
	im = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	in = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	io = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	s = il
	br = io
	cv = im
	d8 = in
	goto cj
g:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = by
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bw
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = aE
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 16
	ee = 0
	goto w
ck:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	aD = iv
	goto cl
cm:
	ix = m.G0
	bs = ix - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = s
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bt = iy & 128
	aE = bs
	goto cn
co:
	if bt != 0 {
		cw = bt
		goto cv
	}
	bu = aE + 8
	goto cp
cq:
	m.StepsLeft = b - 1
	iB = Fn1640(m, s, br, 1026, bu)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		bw = s
		bx = bu
		by = 0
		goto g
	}
	aF = iB
	goto cr
ct:
	m.StepsLeft = b - 1
	iF = Fn1638(m, s)
	a = m.M
	b = m.StepsLeft
	ea = 1
	iG = m.G1
	if iG == ea {
		bw = s
		bx = aF
		by = ea
		goto g
	}
	eb = iF
	goto cu
cw:
	m.StepsLeft = b - 1
	iI = Fn1638(m, s)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		bw = s
		bx = cw
		by = 2
		goto g
	}
	cx = iI
	goto cx
cy:
	bv = cw
	goto cz
cA:
	m.StepsLeft = b - 1
	iM = Fn3956(m, cx, br, 1026, bv)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		bw = cx
		bx = bv
		by = 3
		goto g
	}
	ec = iM
	goto cB
cC:
	m.G0 = aE + 16
	ee = ed
	goto w
aq:
	d2 = cy
	d3 = am
	G = G + 1
	Y = Y + 4
	goto al
ar:
	if d&8192 != 0 {
		goto cD
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ef = i1
cE:
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if eg&32768 == 0 {
		goto cF
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ao = i2
cG:
	if ef == ao {
		cL = O
		cM = d
		cN = ao
		cO = an
		cP = f
		cQ = j
		bS = e
		cR = k
		goto n
	}
	aH = d & 31
	if aH == 27 {
		ad = O
		ae = d
		af = ao
		ag = aH
		ah = f
		ai = j
		aj = e
		ak = k
		goto b
	}
	if d&2048 != 0 {
		ad = O
		ae = d
		af = ao
		ag = aH
		ah = f
		ai = j
		aj = e
		ak = k
		goto b
	}
	Z = base.B2i32(aH != 5)
	ap = ao
	bA = aH
	goto as
cD:
	ef = int32(uint32(d)>>15) & 127
	goto cE
cF:
	ao = int32(uint32(eg)>>16) & 15
	goto cG
at:
	if Z != 0 {
		aq = d
		goto m
	}
	if d&49152 == 0 {
		aq = d
		goto m
	}
	goto au
av:
	aI = 0
	i5 = m.G1
	if i5 == 2 {
		goto cH
	}
	h = c
	eh = aI
	ei = aI
	cz = aI
	cA = aI
cI:
	jf = m.G1
	if jf == 2 {
		goto cJ
	}
	bB = aI
cK:
	jm = m.G1
	if jm == 0 {
		goto cL
	}
	bC = eh
	bD = ei
cM:
	jn = m.G1
	if bD != 0 {
		goto cN
	}
	ek = 1
cO:
	if ek == 0 {
		aa = bC
		goto d
	}
	jo = m.G1
	el = 0
	if base.B2i32(jo == el)|base.B2i32(bB == el) != 0 {
		goto cP
	}
cQ:
	jq = m.G1
	if jq == 0 {
		goto cR
	}
	bE = bC
	cB = bD
	bF = cz
	bG = cA
cS:
	js = m.G1
	if js == 0 {
		goto cT
	}
	bH = bE
	bI = cB
cU:
	jt = m.G1
	if bI != 0 {
		goto cV
	}
	eo = 1
cW:
	if eo != 0 {
		goto cX
	}
	cC = bH
cY:
	jx = m.G1
	if jx == 0 {
		goto cZ
	}
	es = cC
	et = bI
c0:
	cD = es
	cE = et
c1:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(bB == 2) != 0 {
		goto c2
	}
c3:
	jC = m.G1
	if jC == 0 {
		goto c4
	}
	eu = cD
c5:
	aa = eu
d:
	jE = m.G1
	if jE == 0 {
		goto c6
	}
x:
	jO = m.G1
	if jO == 1 {
		u = Z
		v = d
		w = ap
		x = bA
		y = f
		z = j
		A = e
		B = k
		C = 6
		goto a
	}
	goto aw
cH:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 20
	i9 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jb = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	je = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	h = ja
	eh = je
	ei = jb
	cz = jd
	cA = jc
	goto cI
j:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = cJ
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = h
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = cH
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 20
	goto x
cJ:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	bB = jl
	goto cK
cL:
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	bC = ej
	bD = base.B2i32(ej&1074321408 == 0)
	goto cM
cN:
	ek = jn
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn3983(m, h)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		cF = bC
		cG = bD
		cH = cz
		cI = cA
		cJ = 0
		goto j
	}
	goto cQ
cR:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t&8192 == 0 {
		aa = t
		goto d
	}
	if t&1073745920 == 0 {
		aa = t
		goto d
	}
	if h == 0 {
		aa = t
		goto d
	}
	if h&3 != 0 {
		aa = t
		goto d
	}
	if t&31 == 27 {
		aa = t
		goto d
	}
	jr = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bE = t
	cB = 1
	bF = base.B2i32(uint32(t&532676608) < 12582912)
	bG = jr
	goto cS
cT:
	if bF != 0 {
		cD = bE
		cE = cB
		goto c1
	}
	em = 127
	en = int32(uint32(bE)>>22) & em
	bH = en
	bI = base.B2i32(en != em)
	goto cU
cV:
	eo = jt
	goto cW
cX:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bB == 1) != 0 {
		goto c7
	}
	eq = bH
c8:
	cC = eq
	goto cY
c7:
	m.StepsLeft = b - 1
	jv = Fn604(m, h)
	a = m.M
	b = m.StepsLeft
	ep = 1
	jw = m.G1
	if jw == ep {
		cF = bH
		cG = bI
		cH = bF
		cI = bG
		cJ = ep
		goto j
	}
	eq = jv
	goto c8
cZ:
	m.StepsLeft = b - 1
	jy = Fn611(m, cC)
	a = m.M
	b = m.StepsLeft
	er = jy + 12
	jz = *(*int32)(unsafe.Add(a, uint32(er)))
	es = er
	et = jz
	goto c0
c2:
	m.StepsLeft = b - 1
	Fn3975(m, h, bG, 0, cE)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		cF = cD
		cG = cE
		cH = bF
		cI = bG
		cJ = 2
		goto j
	}
	goto c3
c4:
	jD = *(*int32)(unsafe.Add(a, uint32(h)))
	eu = jD
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(h))) = aa & -3145729
	goto x
ax:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ev = jQ
	goto ay
az:
	if aq&8192 != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	ab = aq
da:
	if ab&4096 == 0 {
		bM = Z
		bN = ab
		bO = bA
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bJ == 0 {
		ac = Z
		H = ab
		goto h
	}
	if bJ&3 != 0 {
		ac = Z
		H = ab
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK&31 == 27 {
		ac = bK
		H = ab
		goto h
	}
	if bK&2048 != 0 {
		ac = bK
		H = ab
		goto h
	}
	ex = bJ + 12
	jS = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = jS - 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	jT = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = ey
	H = jT
h:
	cK = base.B2i32(H&31 == 27)
	if H&31 == 27 {
		bM = ac
		bN = H
		bO = cK
		goto k
	}
	bL = H & -4097
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if H&31 == 27 {
		bM = ac
		bN = bL
		bO = cK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL | 8192
	bM = ac
	bN = bL
	bO = cK
k:
	bP = bM
	bQ = bN
	bR = bO
	goto aA
c9:
	ew = aq & -4161537
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	ab = ew
	goto da
aB:
	m.StepsLeft = b - 1
	Fn182(m, c, ap)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		u = bP
		v = bQ
		w = ap
		x = bR
		y = f
		z = j
		A = e
		B = k
		C = 7
		goto a
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1626(m, f, 211, c)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		u = bP
		v = bQ
		w = ap
		x = bR
		y = f
		z = j
		A = e
		B = k
		C = 8
		goto a
	}
	goto aE
aF:
	ez = e
	goto aG
aH:
	m.StepsLeft = b
	return bS
aI:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		u = ad
		v = ae
		w = af
		x = ag
		y = ah
		z = ai
		A = aj
		B = ak
		C = 9
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn398(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, k, l int32
	var aQ, aR, aS, aT, aU, bR, bS, bT, bU, bV, bW, bX, n, bY, bZ, ae int32
	var af, aV, b0, b1, aW, aX, aY, aZ, g, a0, K, e, o, b2, a1, b3 int32
	var b4, L, N, b5, a2, a3, b6, b7, b8, b9, ca, B, cb, cc, cd, ce int32
	var cf, ag, ah, ai, aj, a4, cg, ch, ci, cj, ck, cl, cm, a5, cn, ak int32
	var a6, co, a7, a8, al, am, cp, a9, O, ba, cq, cr, bb, cs, ct, cu int32
	var cv, cw, cx, cy, C, cz, cA, cB, bc, cC, b, cD, cE, bd, P, Q int32
	var cF, be, bf, cG, cH, bg, cI, an, cJ, bh, bi, ao, ap, cK, cL, cM int32
	var bj, cN, bk, R, D, E, cO, cP, bl, F, cQ, cR, S, T, aq, G int32
	var cS, bm, cT, h, cU, bn, cV, bo, ar, as, at, au, U, av, cW, cX int32
	var cY, H, aw, r, p, cZ, V, c0, bp, W, ax, X, ay, bq, az, c1 int32
	var br, bs, bt, aA, bu, bv, bw, aB, aC, aD, aE, aF, aG, aH, c2, c3 int32
	var c4, c5, aI, aJ, aK, c6, I, c7, c8, Y, Z, aa, ab, c9, bx, s int32
	var by, bz, aL, bA, bB, aM, bC, da, db, d, dc, t, u, v, w, x int32
	var y, z, dd, de, df, dg, dh, di, i, dj, dk, dl int32
	var dm, J, dn, j, ac, aN, do, bD, bE, ad, aO, aP, A int64
	q = 0
	bF = m.G1
	if bF == 2 {
		goto h
	}
	k = l0
	l = l1
	aQ = q
	aR = q
	aS = q
	aT = q
	aU = q
	J = 0
i:
	bR = m.G1
	if bR == 2 {
		goto j
	}
	n = q
k:
	bY = m.G1
	if bY == 0 {
		goto l
	}
	g = k
	a0 = aQ
	K = aR
	e = aS
	o = aT
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	L = a0
	N = aU
o:
	b5 = m.G1
	a2 = 0
	if base.B2i32(b5 == a2)|base.B2i32(n == a2) != 0 {
		goto p
	}
	b = L
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	P = K
	Q = N
s:
	cF = m.G1
	if cF|Q == 0 {
		goto t
	}
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	an = P
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	bi = Q
x:
	ao = an
	ap = bi
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	R = l
	D = ao
	E = ap
	j = J
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	at = g
	au = R
	U = D
	av = e
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
G:
	cY = m.G1
	if cY == 0 {
		d = b
		goto a
	}
	H = at
	aw = au
	r = U
	p = av
e:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	V = aw
	ac = j
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
	aF = H
	aG = V
	aH = r
	aO = ac
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(n == 4) != 0 {
		goto L
	}
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
O:
	aI = aF
	aJ = aG
	aK = aH
	aP = aO
f:
	c6 = m.G1
	if c6 == 0 {
		goto P
	}
	bA = aI
	bB = aJ
	aM = aK
	bC = p
Q:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(n == 5) != 0 {
		goto R
	}
S:
	d = b
a:
	dc = m.G1
	if dc == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dm = *(*int64)(unsafe.Add(a, uint32(f)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = bK
	l = bQ
	aQ = bL
	aR = bM
	aS = bN
	aT = bO
	aU = bP
	J = dm
	goto i
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = z
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 36
	m.StepsLeft = c
	return 0
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	n = bX
	goto k
l:
	bZ = m.G0
	ae = bZ - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = k
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af&16384 == 0 {
		goto U
	}
	aW = int32(uint32(af) >> 15)
	aX = aW
	aY = aW & 7
	aZ = k + 8
V:
	g = aZ
	a0 = aX
	K = af
	e = aY
	o = ae
	goto m
U:
	aV = k + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aX = aV
	aY = b0
	aZ = b1
	goto V
n:
	if e != 0 {
		b3 = *(*int32)(unsafe.Add(a, _consts[5]))
		b4 = *(*int32)(unsafe.Add(a, _consts[0]))
		L = b4
		N = b3
		goto o
	}
	a1 = 1
	d = a1 - l<<(uint(a1)%32)
	goto a
p:
	a3 = 0
	b6 = m.G1
	if b6 == 2 {
		goto W
	}
	ag = L
	ah = N
	ai = 10
	aj = 20
	a4 = a3
X:
	cg = m.G1
	if cg == 2 {
		goto Y
	}
	a5 = a3
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	al = ag
	am = a4
ab:
	cp = m.G1
	a9 = 0
	if base.B2i32(cp == a9)|base.B2i32(a5 == a9) != 0 {
		goto ac
	}
	bb = al
ad:
	cs = m.G1
	if cs == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cC = m.G1
	if cC == 1 {
		t = g
		u = l
		v = L
		w = K
		x = e
		y = N
		A = J
		z = 0
		goto b
	}
	b = bc
	goto q
W:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	cc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ag = cb
	ah = cc
	ai = cd
	aj = ce
	a4 = cf
	goto X
af:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = O
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(C))) = al
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = am
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	bc = 0
	goto g
Y:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a5 = cm
	goto Z
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	if ak != 0 {
		goto ag
	}
	a7 = ak
	a8 = 0
ah:
	al = a7
	am = a8
	goto ab
ag:
	a6 = ak + 12
	co = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = a6
	a8 = co
	goto ah
ac:
	O = 0
	ba = 1
	m.StepsLeft = c - 1
	cq = Fn1438(m, am, ah, ai, O, O, O, ba, aj)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == ba {
		goto af
	}
	bb = cq
	goto ad
ae:
	bc = bb
	goto g
r:
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = K&8192 | cE&-8193
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	P = bd
	Q = base.B2i32(3 < uint32(e))
	goto s
t:
	be = e << 15
	bf = be | P&-245761 | 16384
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	ao = bf
	ap = be
	goto y
u:
	m.StepsLeft = c - 1
	cH = Fn1544(m, e, 4)
	a = m.M
	c = m.StepsLeft
	bg = 1
	cI = m.G1
	if cI == bg {
		t = g
		u = l
		v = b
		w = P
		x = e
		y = Q
		A = J
		z = bg
		goto b
	}
	an = cH
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	bh = b + 12
	*(*int32)(unsafe.Add(a, uint32(bh))) = an
	bi = bh
	goto x
z:
	m.StepsLeft = c - 1
	Fn4765(m, b)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		t = g
		u = l
		v = b
		w = ao
		x = e
		y = ap
		A = J
		z = 2
		goto b
	}
	goto A
B:
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if bj&16384 != 0 {
		goto ai
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bk = cN
aj:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	R = base.B2i32(e != 1)
	D = bk
	E = bj
	j = dn - base.I64_extend_i32_u(l)
	goto C
ai:
	bk = b + 8
	goto aj
D:
	if R != 0 {
		H = g
		aw = R
		r = D
		p = e
		goto e
	}
	cP = base.B2i32(0 <= j)
	if 0 <= j {
		H = g
		aw = cP
		r = D
		p = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E ^ 8192
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bl - base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	if b == bl {
		d = b
		goto a
	}
	if b&3 != 0 {
		d = b
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F&31 != 10 {
		d = b
		goto a
	}
	if F&16384 != 0 {
		goto ak
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	S = cQ
	T = cR
al:
	if T == 0 {
		goto am
	}
	aq = S + T<<2 - 4
	G = T
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cS != 0 {
		goto ao
	}
	bm = G - 1
	if bm != 0 {
		aq = aq - 4
		G = bm
		goto an
	}
	d = 1
	goto a
ak:
	S = b + 8
	T = int32(uint32(F)>>15) & 7
	goto al
am:
	d = 1
	goto a
ao:
	cT = base.B2i32(G != 1)
	if G != 1 {
		ar = cT
		as = F
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	if F&8192 != 0 {
		goto ap
	}
	cV = base.B2i32(1073741824 < uint32(h))
	if 1073741824 < uint32(h) {
		ar = h
		as = cV
		goto c
	}
	bo = 1
	d = bo - h<<(uint(bo)%32)
	goto a
c:
	at = ar
	au = as
	U = G
	av = S
	goto E
ap:
	cU = base.B2i32(1073741823 < uint32(h))
	if 1073741823 < uint32(h) {
		ar = h
		as = cU
		goto c
	}
	bn = 1
	d = h<<(uint(bn)%32) | bn
	goto a
F:
	m.StepsLeft = c - 1
	Fn352(m, b, U)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		t = at
		u = au
		v = b
		w = U
		x = av
		y = E
		A = j
		z = 3
		goto b
	}
	goto G
H:
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(j)
	V = base.B2i32(p < 2)
	ac = j >> 32
	goto I
J:
	if V == 0 {
		goto aq
	}
	aC = H
	aD = V
	aE = r
	ad = ac
ar:
	if 0 <= ad {
		aI = aC
		aJ = aD
		aK = aE
		aP = ad
		goto f
	}
	aF = aC
	aG = aD
	aH = aE
	aO = ad
	goto K
aq:
	bp = 4
	W = H + bp
	ax = 1
	X = r + bp
	aN = ac
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aN == 0 {
		goto at
	}
	do = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	bD = do - 1
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(bD)
	bu = 4
	bv = W + bu
	bw = X + bu
	bE = bD >> 32
	aB = ax + 1
	if p != aB {
		W = bv
		ax = aB
		X = bw
		aN = bE
		goto as
	}
	aC = bv
	aD = aB
	aE = bw
	ad = bE
	goto ar
at:
	ay = W
	bq = ax
	az = X
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = c1
	br = 4
	bs = ay + br
	bt = az + br
	aA = bq + 1
	if aA < p {
		ay = bs
		bq = aA
		az = bt
		goto au
	}
	aI = bs
	aJ = aA
	aK = bt
	aP = aN
	goto f
L:
	m.StepsLeft = c - 1
	Fn357(m, b)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		t = aF
		u = aG
		v = b
		w = aH
		x = p
		y = E
		A = aO
		z = 4
		goto b
	}
	goto M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5 ^ 8192
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 12
	if b == 0 {
		d = b
		goto a
	}
	if b&3 != 0 {
		d = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I&31 != 10 {
		d = b
		goto a
	}
	if I&16384 != 0 {
		goto av
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Y = c7
	Z = c8
aw:
	if Z == 0 {
		goto ax
	}
	aa = Y + Z<<2 - 4
	ab = Z
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if c9 != 0 {
		goto az
	}
	bx = ab - 1
	if bx != 0 {
		aa = aa - 4
		ab = bx
		goto ay
	}
	d = 1
	goto a
av:
	Y = b + 8
	Z = int32(uint32(I)>>15) & 7
	goto aw
ax:
	d = 1
	goto a
az:
	if ab != 1 {
		aL = aa
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	if I&8192 != 0 {
		goto aA
	}
	if 1073741824 < uint32(s) {
		aL = s
		goto d
	}
	bz = 1
	d = bz - s<<(uint(bz)%32)
	goto a
d:
	bA = aL
	bB = I
	aM = ab
	bC = Y
	goto Q
aA:
	if 1073741823 < uint32(s) {
		aL = s
		goto d
	}
	by = 1
	d = s<<(uint(by)%32) | by
	goto a
R:
	m.StepsLeft = c - 1
	Fn352(m, b, aM)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		t = bA
		u = bB
		v = b
		w = aM
		x = bC
		y = E
		A = aP
		z = 5
		goto b
	}
	goto S
T:
	m.G0 = o + 16
	m.StepsLeft = c
	return d
}
func Fn448(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b9, ca, cb, cc, cd, v, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, A, e, a2, a3, a4, ao, ap, K, aq, T, co, cp, cq, cr, cs int32
	var ct, cu, g, cv, cw, a5, cx, d, y, cy, cz, cA, cB, U, cC, a6 int32
	var ar, a7, cD, cE, cF, cG, cH, N, cI, cJ, cK, cL, cM, as, at, au int32
	var av, a8, cN, cO, cP, cQ, cR, cS, cT, a9, cU, aw, ba, cV, bb, bc int32
	var ax, ay, cW, bd, V, be, cX, cY, bf, cZ, c0, c1, c2, c3, c4, c5 int32
	var O, c6, c7, c8, bg, c9, b, da, bh, az, bi, bj, W, f, B, db int32
	var aA, bk, bl, dc, bm, dd, bn, de, df, aB, bo, bp, dg, bq, X, Y int32
	var Z, dh, di, dj, aa, ab, F, dk, dl, dm, u, dn, br, do, aC, dp int32
	var aD, aE, aF, dq, dr, P, z, h, i, ds, dt, ac, du, dv, dw, aG int32
	var dx, dy, dz, dA, dB, dC, bs, dD, dE, aH, aI, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, bt, dN, dO, dP, dQ, dR, dS, dT, bu, dU, dV, dW, dX int32
	var dY, bv, dZ, Q, C, d0, bw, d1, ad, d2, d3, d4, d5, d6, aJ, d7 int32
	var d8, d9, G, aK, aL, ea, eb, ec, ed, ee, ef, eg, aM, eh, bx, ei int32
	var ej, H, ek, aN, el, aO, by, bz, bA, bB, bC, bD, bE, ae, bF, em int32
	var en, bG, eo, bH, ep, eq, bI, bJ, bK, bL, er, es, et, eu, ev, ew int32
	var aP, ex, ey, ez, bM, eA, af, eB, eC, ag, ah, eD, eE, bN, R, eF int32
	var ai, eG, bO, eH, eI, aQ, aR, eJ, eK, L, eL, aj, eM, ak, eN, eO int32
	var eP, eQ, eR, aS, eS, eT, eU, I, aT, aU, eV, eW, eX, eY, eZ, e0 int32
	var e1, aV, e2, bP, e3, e4, J, e5, aW, e6, aX, bQ, bR, bS, bT, bU int32
	var bV, bW, al, bX, e7, e8, bY, e9, bZ, fa, fb, b0, b1, b2, b3, fc int32
	var fd, fe, ff, fg, fh, aY, fi, fj, fk, b4, fl, aZ, fm, fn, am, an int32
	var fo, fp, fq, a0, fr, S, fs, a1, ft, fu, fv, fw, b5, fx, b6, D int32
	var fy, j, k, l, n, o, p, q, r, s, t, fz, fA, fB, fC, fD int32
	var fE, w, fF, fG, fH int32
	var E, b7, b8 int64
	x = 0
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	A = l0
	e = l1
	a2 = x
	a3 = x
	a4 = x
	ao = x
	ap = x
	K = x
	aq = x
	T = x
p:
	co = m.G1
	if co == 2 {
		goto q
	}
	g = x
r:
	cv = m.G1
	if cv == 0 {
		goto s
	}
	d = a3
	y = a4
t:
	cy = m.G1
	if cy == 0 {
		goto u
	}
	U = a2
v:
	cC = m.G1
	a6 = 0
	if base.B2i32(cC == a6)|base.B2i32(g == a6) != 0 {
		goto w
	}
	b = U
x:
	da = m.G1
	if da == 0 {
		goto y
	}
	W = ao
	f = ap
	B = aq
z:
	db = m.G1
	if db|W == 0 {
		goto A
	}
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	df = m.G1
	if df == 0 {
		goto D
	}
	X = A
	Y = W
	Z = T
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	dj = m.G1
	if dj == 0 {
		goto H
	}
	aa = X
	ab = Y
	F = Z
f:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	u = aa
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	aE = ab
	aF = K
L:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	P = u
	z = aE
	h = aF
	i = F
c:
	ds = m.G1
	if ds == 0 {
		goto O
	}
	ac = P
P:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	aG = ac
R:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
T:
	dY = m.G1
	if dY == 0 {
		goto U
	}
	Q = aG
	C = B
V:
	d0 = m.G1
	if Q != 0 {
		goto W
	}
	bw = 1
X:
	if bw != 0 {
		goto Y
	}
	bN = Q
	R = z
Z:
	eF = m.G1
	if eF != 0 {
		goto aa
	}
	ai = f | base.B2i32(e == 10)
ab:
	eG = m.G1
	if eG == 0 {
		goto ac
	}
	aR = ai
ad:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 9) != 0 {
		goto ae
	}
af:
	L = aR
d:
	eL = m.G1
	if eL != 0 {
		goto ag
	}
	aj = b + 12
ah:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 10) != 0 {
		goto ai
	}
	aZ = L
aj:
	fm = m.G1
	if fm == 0 {
		goto ak
	}
	am = aZ
	an = aj
al:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 11) != 0 {
		goto am
	}
an:
	fq = m.G1
	if fq != 0 {
		goto ao
	}
	a0 = base.B2i32(h == 0)
ap:
	fr = m.G1
	if fr == 0 {
		goto aq
	}
	a1 = d
ar:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 12) != 0 {
		goto as
	}
at:
	fv = m.G1
	if fv == 0 {
		goto au
	}
e:
	fw = m.G1
	if f != 0 {
		goto av
	}
	b5 = 1
aw:
	if b5 == 0 {
		D = b
		goto b
	}
au:
	fx = m.G1
	if fx == 0 {
		goto ax
	}
ay:
	D = b
b:
	fy = m.G1
	if fy == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 40
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	A = ce
	e = cn
	a2 = cf
	a3 = cg
	a4 = ch
	ao = ci
	ap = cj
	K = ck
	aq = cl
	T = cm
	goto p
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = t
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = s
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 40
	m.StepsLeft = c
	return 0
q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	g = cu
	goto r
s:
	cw = m.G0
	a5 = cw - 16
	m.G0 = a5
	cx = *(*int32)(unsafe.Add(a, uint32(A+4)))
	d = cx
	y = a5
	goto t
u:
	if d == 0 {
		goto aA
	}
	if d&3 != 0 {
		goto aB
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if cz&8223 != 8194 {
		goto aC
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if A != cA {
		goto aD
	}
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	U = cB
	goto v
aA:
	D = d
	goto b
aB:
	D = d
	goto b
aC:
	D = d
	goto b
aD:
	D = d
	goto b
w:
	ar = 0
	a7 = 2
	cD = m.G1
	if cD == a7 {
		goto aE
	}
	as = U
	at = ar
	au = a7
	av = 80
	a8 = ar
aF:
	cN = m.G1
	if cN == 2 {
		goto aG
	}
	a9 = ar
aH:
	cU = m.G1
	if cU == 0 {
		goto aI
	}
	ax = as
	ay = a8
aJ:
	cW = m.G1
	bd = 0
	if base.B2i32(cW == bd)|base.B2i32(a9 == bd) != 0 {
		goto aK
	}
	bf = ax
aL:
	cZ = m.G1
	if cZ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c9 = m.G1
	if c9 == 1 {
		j = A
		k = e
		l = U
		n = d
		o = ao
		p = ap
		q = K
		r = aq
		s = T
		t = 0
		goto a
	}
	b = bg
	goto x
aE:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(N)+16))
	as = cI
	at = cJ
	au = cK
	av = cL
	a8 = cM
	goto aF
aN:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = V
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ay
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 20
	bg = 0
	goto g
aG:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a9 = cT
	goto aH
aI:
	aw = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if aw != 0 {
		goto aO
	}
	bb = aw
	bc = 0
aP:
	ax = bb
	ay = bc
	goto aJ
aO:
	ba = aw + 12
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = ba
	bc = cV
	goto aP
aK:
	V = 0
	be = 1
	m.StepsLeft = c - 1
	cX = Fn1438(m, ay, at, au, V, V, V, be, av)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == be {
		goto aN
	}
	bf = cX
	goto aL
aM:
	bg = bf
	goto g
y:
	bh = b + 56
	E = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = E
	*(*int64)(unsafe.Add(a, uint32(b+72))) = E
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = E
	*(*int64)(unsafe.Add(a, uint32(b+48))) = E
	*(*int64)(unsafe.Add(a, uint32(b+40))) = E
	*(*int64)(unsafe.Add(a, uint32(b+32))) = E
	*(*int64)(unsafe.Add(a, uint32(b+24))) = E
	*(*int64)(unsafe.Add(a, uint32(b+16))) = E
	*(*int32)(unsafe.Add(a, uint32(bh))) = b
	az = 0
	bi = base.B2i32(b == az)
	bj = bi | base.B2i32(b&3 != az)
	W = base.B2i32(bj == az)
	f = bj
	B = bi
	goto z
A:
	aA = b + 60
	*(*int64)(unsafe.Add(a, uint32(aA))) = 2
	bk = b - -64
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	dc = base.B2i32(bl&31 != 2)
	if bl&31 != 2 {
		aa = dc
		ab = aA
		F = bk
		goto f
	}
	bm = b + 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = b
	P = bm
	z = aA
	h = 1
	i = bk
	goto c
B:
	m.StepsLeft = c - 1
	Fn1499(m, b, b)
	a = m.M
	c = m.StepsLeft
	bn = 1
	de = m.G1
	if de == bn {
		j = A
		k = e
		l = b
		n = d
		o = W
		p = f
		q = K
		r = B
		s = T
		t = bn
		goto a
	}
	goto C
D:
	aB = b + 60
	*(*int64)(unsafe.Add(a, uint32(aB))) = 2
	bo = b - -64
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	dg = base.B2i32(bp&31 != 2)
	if bp&31 != 2 {
		aa = dg
		ab = aB
		F = bo
		goto f
	}
	bq = b + 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = b
	X = bq
	Y = aB
	Z = bo
	goto E
F:
	m.StepsLeft = c - 1
	Fn1499(m, b, b)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		j = X
		k = e
		l = b
		n = d
		o = Y
		p = f
		q = K
		r = B
		s = Z
		t = 2
		goto a
	}
	goto G
H:
	P = X
	z = Y
	h = 1
	i = Z
	goto c
I:
	m.StepsLeft = c - 1
	dl = Fn448(m, d, 10)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		j = aa
		k = e
		l = b
		n = d
		o = ab
		p = f
		q = K
		r = B
		s = F
		t = 3
		goto a
	}
	u = dl
	goto J
K:
	br = 4
	do = *(*int32)(unsafe.Add(a, uint32(d+br)))
	*(*int32)(unsafe.Add(a, uint32(b+br))) = u
	aC = base.B2i32(u != do)
	dp = base.B2i32(u == 0)
	if u == 0 {
		P = u
		z = dp
		h = aC
		i = F
		goto c
	}
	aD = u & 3
	if aD != 0 {
		P = u
		z = aD
		h = aC
		i = F
		goto c
	}
	aE = aD
	aF = aC
	goto L
M:
	m.StepsLeft = c - 1
	Fn1499(m, b, u)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = u
		k = e
		l = b
		n = d
		o = aE
		p = f
		q = aF
		r = B
		s = F
		t = 4
		goto a
	}
	goto N
O:
	dt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ac = dt
	goto P
Q:
	m.StepsLeft = c - 1
	dv = Fn443(m, b, ac)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		j = ac
		k = e
		l = b
		n = d
		o = z
		p = f
		q = h
		r = B
		s = i
		t = 5
		goto a
	}
	aG = dv
	goto R
S:
	dy = m.G1
	if dy == 2 {
		goto aQ
	}
	aH = b
	aI = d
aR:
	dF = m.G1
	dG = m.G1
	if dG == 2 {
		goto aS
	}
	bt = 0
aT:
	if base.B2i32(dF == 0)|base.B2i32(bt == 0) != 0 {
		goto aU
	}
h:
	dX = m.G1
	if dX == 1 {
		j = aG
		k = e
		l = b
		n = d
		o = z
		p = f
		q = h
		r = B
		s = i
		t = 6
		goto a
	}
	goto T
aQ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(bs)))
	dE = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aH = dD
	aI = dE
	goto aR
aV:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aH
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aI
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	goto h
aS:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bt = dM
	goto aT
aU:
	m.StepsLeft = c - 1
	Fn4771(m, aI, 2801, aH)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aV
	}
	goto h
U:
	bv = d + 20
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	Q = base.B2i32(dZ == 0)
	C = bv
	goto V
W:
	bw = d0
	goto X
Y:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 7) != 0 {
		goto aW
	}
	af = Q
aX:
	eB = m.G1
	if eB == 0 {
		goto aY
	}
	ag = af
	ah = z
aZ:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 8) != 0 {
		goto a0
	}
a1:
	bN = ag
	R = ah
	goto Z
aW:
	ad = 0
	d2 = m.G1
	if d2 == 2 {
		goto a2
	}
	G = ad
	aK = ad
	aL = ad
a3:
	ea = m.G1
	if ea == 2 {
		goto a4
	}
	aM = ad
a5:
	eh = m.G1
	bx = 0
	if base.B2i32(eh == bx)|base.B2i32(aM == bx) != 0 {
		goto a6
	}
	H = aL
a7:
	ek = m.G1
	if ek == 0 {
		goto a8
	}
	aN = aK
a9:
	el = m.G1
	if el == 0 {
		goto ba
	}
	ae = G
	bF = aN
bb:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aM == 1) != 0 {
		goto bc
	}
	bH = ae
bd:
	ep = m.G1
	if ep == 0 {
		goto be
	}
i:
	eq = m.G1
	if eq == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eA = m.G1
	if eA == 1 {
		j = Q
		k = e
		l = b
		n = d
		o = z
		p = f
		q = h
		r = C
		s = i
		t = 7
		goto a
	}
	af = bM
	goto aX
a2:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	G = d7
	aK = d8
	aL = d9
	goto a3
k:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bL
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bI
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bK
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 12
	bM = 0
	goto j
a4:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aM = eg
	goto a5
a6:
	m.StepsLeft = c - 1
	ei = Fn1509(m, 16)
	a = m.M
	c = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		bI = G
		bJ = aK
		bK = aL
		bL = 0
		goto k
	}
	H = ei
	goto a7
a8:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(H))) = b7
	aN = base.B2i32(G <= 0)
	goto a9
ba:
	if aN != 0 {
		goto i
	}
	aO = 2
	by = int32(uint32(G) >> 3)
	bz = by | int32(uint32(int32(uint32(G)>>(uint(aO)%32))|G|by)>>(uint(aO)%32))
	bA = 4
	bB = bz | int32(uint32(bz)>>(uint(bA)%32))
	bC = bB | int32(uint32(bB)>>8)
	bD = int32(uint32(bC) >> 16)
	bE = (bC|bD)<<(uint(aO)%32) + bA
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	ae = bE
	bF = bD
	goto bb
bc:
	m.StepsLeft = c - 1
	en = Fn1441(m, ae, 8)
	a = m.M
	c = m.StepsLeft
	bG = 1
	eo = m.G1
	if eo == bG {
		bI = ae
		bJ = bF
		bK = H
		bL = bG
		goto k
	}
	bH = en
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bH
	goto i
bf:
	bM = H
	goto j
aY:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b+20))) = af
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = af
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = y + 8
	ah = eC
	goto aZ
a0:
	m.StepsLeft = c - 1
	Fn4375(m, ah, 242, ag)
	a = m.M
	c = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		j = ag
		k = e
		l = b
		n = d
		o = ah
		p = f
		q = h
		r = C
		s = i
		t = 8
		goto a
	}
	goto a1
aa:
	ai = bN
	goto ab
ac:
	if ai != 0 {
		L = ai
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	eH = base.B2i32(bO&8223 != 8194)
	if bO&8223 != 8194 {
		L = eH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	eI = base.B2i32(e == 0)
	if e == 0 {
		L = eI
		goto d
	}
	aQ = e & 3
	if aQ != 0 {
		L = aQ
		goto d
	}
	aR = aQ
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn1499(m, b, e)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		j = aR
		k = e
		l = b
		n = d
		o = R
		p = f
		q = h
		r = C
		s = i
		t = 9
		goto a
	}
	goto af
ag:
	aj = e
	goto ah
ai:
	ak = 0
	eN = m.G1
	if eN == 2 {
		goto bg
	}
	I = ak
	aT = ak
	aU = ak
bh:
	eV = m.G1
	if eV == 2 {
		goto bi
	}
	aV = ak
bj:
	e2 = m.G1
	bP = 0
	if base.B2i32(e2 == bP)|base.B2i32(aV == bP) != 0 {
		goto bk
	}
	J = aU
bl:
	e5 = m.G1
	if e5 == 0 {
		goto bm
	}
	aW = aT
bn:
	e6 = m.G1
	if e6 == 0 {
		goto bo
	}
	al = I
	bX = aW
bp:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aV == 1) != 0 {
		goto bq
	}
	bZ = al
br:
	fa = m.G1
	if fa == 0 {
		goto bs
	}
l:
	fb = m.G1
	if fb == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fl = m.G1
	if fl == 1 {
		j = L
		k = aj
		l = b
		n = d
		o = R
		p = f
		q = h
		r = C
		s = i
		t = 10
		goto a
	}
	aZ = b4
	goto aj
bg:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	I = eS
	aT = eT
	aU = eU
	goto bh
n:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = b3
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = b0
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b2
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 12
	b4 = 0
	goto m
bi:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aV = e1
	goto bj
bk:
	m.StepsLeft = c - 1
	e3 = Fn1509(m, 16)
	a = m.M
	c = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		b0 = I
		b1 = aT
		b2 = aU
		b3 = 0
		goto n
	}
	J = e3
	goto bl
bm:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(J))) = b8
	aW = base.B2i32(I <= 0)
	goto bn
bo:
	if aW != 0 {
		goto l
	}
	aX = 2
	bQ = int32(uint32(I) >> 3)
	bR = bQ | int32(uint32(int32(uint32(I)>>(uint(aX)%32))|I|bQ)>>(uint(aX)%32))
	bS = 4
	bT = bR | int32(uint32(bR)>>(uint(bS)%32))
	bU = bT | int32(uint32(bT)>>8)
	bV = int32(uint32(bU) >> 16)
	bW = (bU|bV)<<(uint(aX)%32) + bS
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	al = bW
	bX = bV
	goto bp
bq:
	m.StepsLeft = c - 1
	e8 = Fn1441(m, al, 8)
	a = m.M
	c = m.StepsLeft
	bY = 1
	e9 = m.G1
	if e9 == bY {
		b0 = al
		b1 = bX
		b2 = J
		b3 = bY
		goto n
	}
	bZ = e8
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bZ
	goto l
bt:
	b4 = J
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	fn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	am = y + 8
	an = fn
	goto al
am:
	m.StepsLeft = c - 1
	Fn4375(m, an, 241, am)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		j = am
		k = an
		l = b
		n = d
		o = R
		p = f
		q = h
		r = C
		s = i
		t = 11
		goto a
	}
	goto an
ao:
	a0 = am
	goto ap
aq:
	if a0 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if S == 0 {
		goto e
	}
	if S&3 != 0 {
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(S)))
	if fs&8223 != 8194 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(S - -64))) = b
	if f != 0 {
		D = b
		goto b
	}
	a1 = S
	goto ar
as:
	m.StepsLeft = c - 1
	Fn1499(m, a1, b)
	a = m.M
	c = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		j = a0
		k = an
		l = b
		n = a1
		o = R
		p = f
		q = h
		r = C
		s = i
		t = 12
		goto a
	}
	goto at
av:
	b5 = fw
	goto aw
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6&31 == 27 {
		D = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b6 | 8192
	goto ay
az:
	m.G0 = y + 16
	m.StepsLeft = c
	return D
}
func Fn458(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b4, b5, b6, b7, b8, A, b9, ca, cb, cc, cd, ce, d, a0, a1 int32
	var aq, ar, as, cf, cg, ch, ci, cj, ck, cl, e, cm, cn, co, aa, ab int32
	var cp, a2, a3, a4, cq, cr, cs, ct, cu, I, cv, cw, cx, cy, cz, at int32
	var au, av, aw, a5, cA, cB, cC, cD, cE, cF, cG, a6, cH, ax, a7, cI int32
	var a8, a9, ay, az, cJ, ba, ac, bb, cK, cL, bc, cM, cN, cO, cP, cQ int32
	var cR, cS, J, cT, cU, cV, bd, cW, b, cX, be, bf, bg, aA, bh, t int32
	var ad, K, n, cY, bi, cZ, bj, c0, c1, o, c2, ae, aB, bk, bl, bm int32
	var bn, L, bo, aC, bp, bq, aD, br, bs, bt, aE, N, c3, bu, aF, c4 int32
	var c5, c6, O, c7, af, c8, c9, da, db, dc, aG, dd, de, df, u, aH int32
	var aI, dg, dh, di, dj, dk, dl, dm, aJ, dn, bv, do, dp, v, dq, aK int32
	var dr, aL, bw, bx, by, bz, bA, bB, bC, ag, bD, ds, dt, bE, du, bF int32
	var dv, dw, bG, bH, bI, bJ, dx, dy, dz, dA, dB, dC, aM, dD, dE, dF int32
	var bK, dG, p, dH, dI, aN, bL, bM, bN, ah, aO, dJ, dK, aP, aQ, dL int32
	var dM, ai, dN, aR, dO, aS, r, dP, dQ, dR, dS, bO, aj, dT, dU, dV int32
	var bP, bQ, dW, bR, ak, dX, bS, aT, w, dY, bT, x, P, dZ, B, d0 int32
	var Q, aU, d1, d2, d3, bU, q, R, d4, d5, aV, aW, d6, d7, S, T int32
	var y, d8, bV, bW, C, al, D, d9, am, ea, E, bX, U, V, W, F int32
	var G, eb, X, Y, aX, an, ec, ed, ee, aY, ef, bY, bZ, b0, eg, eh int32
	var b1, ao, Z, ap, ei, ej, ek, b2, el, em, aZ, en, eo, ep, f, g int32
	var h, i, j, k, l, eq, er, es, et, eu, ev, H, ew, ex, ey int32
	var s, b3 int64
	z = 0
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	d = l0
	a0 = z
	a1 = z
	aq = z
	ar = z
	as = z
p:
	cf = m.G1
	if cf == 2 {
		goto q
	}
	e = z
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	aa = a0
	ab = a1
t:
	cp = m.G1
	a2 = 0
	if base.B2i32(cp == a2)|base.B2i32(e == a2) != 0 {
		goto u
	}
	b = ab
v:
	cX = m.G1
	if cX == 0 {
		goto w
	}
	t = aa
	ad = aq
	K = ar
	n = as
x:
	cY = m.G1
	if cY|K == 0 {
		goto y
	}
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	c1 = m.G1
	if c1 == 0 {
		goto B
	}
	bs = ad
	bt = K
C:
	aE = bs
	N = bt
h:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	aF = aE
E:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	c6 = m.G1
	if c6 != 0 {
		goto H
	}
	O = b + 12
I:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	p = N
K:
	dH = m.G1
	if dH == 0 {
		goto L
	}
M:
	dI = m.G1
	if dI == 0 {
		goto N
	}
	ah = t
	aO = O
O:
	dJ = m.G1
	if dJ == 0 {
		goto P
	}
	aQ = ah
Q:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	ai = aQ
e:
	dN = m.G1
	if dN == 0 {
		goto T
	}
	aS = ai
	r = aO
U:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	dR = m.G1
	if dR == 0 {
		goto X
	}
	aj = aS
Y:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	dV = m.G1
	if dV == 0 {
		S = aj
		T = r
		y = n
		goto b
	}
	bP = aj
	bQ = r
ab:
	dW = m.G1
	if dW == 0 {
		goto ac
	}
	aT = bP
	w = bQ
i:
	dY = m.G1
	if dY == 0 {
		goto ad
	}
	x = aT
	P = n
ae:
	dZ = m.G1
	if dZ == 0 {
		goto af
	}
	aU = P
ag:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
	bU = x
ai:
	q = bU
	R = aU
aj:
	d4 = m.G1
	if d4 == 0 {
		goto ak
	}
	aW = w
al:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
an:
	S = q
	T = aW
	y = R
b:
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
	C = d
	al = S
	D = T
ap:
	d9 = m.G1
	if d9 == 0 {
		goto aq
	}
	Y = C
	aX = al
	an = D
ar:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 9) != 0 {
		goto as
	}
	aY = aX
at:
	ef = m.G1
	if ef == 0 {
		ao = Y
		Z = aY
		ap = an
		goto j
	}
	bY = Y
	bZ = aY
	b0 = an
au:
	eg = m.G1
	if eg == 0 {
		goto av
	}
	b1 = bZ
aw:
	ao = bY
	Z = b1
	ap = b0
j:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	b2 = ao
ay:
	el = m.G1
	if el == 0 {
		goto az
	}
	aZ = b2
aA:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	ep = m.G1
	if ep == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = b9
	a0 = ce
	a1 = ca
	aq = cb
	ar = cc
	as = cd
	goto p
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = l
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 24
	m.StepsLeft = c
	return 0
q:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	e = cl
	goto r
s:
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = co
	ab = cn
	goto t
u:
	a3 = 2
	a4 = 0
	cq = m.G1
	if cq == a3 {
		goto aE
	}
	at = aa
	au = ab
	av = a3
	aw = 80
	a5 = a4
aF:
	cA = m.G1
	if cA == 2 {
		goto aG
	}
	a6 = a4
aH:
	cH = m.G1
	if cH == 0 {
		goto aI
	}
	ay = at
	az = a5
aJ:
	cJ = m.G1
	ba = 0
	if base.B2i32(cJ == ba)|base.B2i32(a6 == ba) != 0 {
		goto aK
	}
	bc = ay
aL:
	cM = m.G1
	if cM == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cW = m.G1
	if cW == 1 {
		f = d
		g = aa
		h = ab
		i = aq
		j = ar
		k = as
		l = 0
		goto a
	}
	b = bd
	goto v
aE:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	at = cv
	au = cw
	av = cx
	aw = cy
	a5 = cz
	goto aF
aN:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ac
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = az
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	bd = 0
	goto k
aG:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	a6 = cG
	goto aH
aI:
	ax = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if ax != 0 {
		goto aO
	}
	a8 = ax
	a9 = 0
aP:
	ay = a8
	az = a9
	goto aJ
aO:
	a7 = ax + 12
	cI = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cI
	goto aP
aK:
	ac = 0
	bb = 1
	m.StepsLeft = c - 1
	cK = Fn1438(m, az, au, av, ac, ac, ac, bb, aw)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == bb {
		goto aN
	}
	bc = cK
	goto aL
aM:
	bd = bc
	goto k
w:
	be = b + 56
	s = 0
	*(*int64)(unsafe.Add(a, uint32(be))) = s
	*(*int64)(unsafe.Add(a, uint32(b+72))) = s
	bf = b - -64
	*(*int64)(unsafe.Add(a, uint32(bf))) = s
	bg = b + 48
	*(*int64)(unsafe.Add(a, uint32(bg))) = s
	*(*int64)(unsafe.Add(a, uint32(b+40))) = s
	*(*int64)(unsafe.Add(a, uint32(b+32))) = s
	*(*int64)(unsafe.Add(a, uint32(b+24))) = s
	*(*int64)(unsafe.Add(a, uint32(b+16))) = s
	*(*int32)(unsafe.Add(a, uint32(be))) = b
	aA = 0
	bh = base.B2i32(b == aA) | base.B2i32(b&3 != aA)
	t = bh
	ad = bg
	K = base.B2i32(bh == aA)
	n = bf
	goto x
y:
	bi = b + 60
	*(*int64)(unsafe.Add(a, uint32(bi))) = 2
	aE = bi
	N = K
	goto h
z:
	m.StepsLeft = c - 1
	Fn1499(m, b, b)
	a = m.M
	c = m.StepsLeft
	bj = 1
	c0 = m.G1
	if c0 == bj {
		f = d
		g = t
		h = b
		i = ad
		j = K
		k = n
		l = bj
		goto a
	}
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(b+60))) = 2
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	c2 = base.B2i32(o == 0)
	if o == 0 {
		aE = o
		N = c2
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aB != 0 {
		goto aQ
	}
aR:
	if ae != 0 {
		goto aS
	}
	bl = ae
aT:
	if o == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	if bm != 0 {
		goto aU
	}
	m.StepsLeft = c - 1
	Fn6053(m, o)
	a = m.M
	c = m.StepsLeft
f:
	bs = o
	bt = bl
	goto C
aQ:
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = ae
	goto aR
aS:
	bk = ae + 8
	*(*int32)(unsafe.Add(a, uint32(bk))) = aB
	bl = bk
	goto aT
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(bm+552)))
	m.StepsLeft = c - 1
	L = Fn6057(m, o)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6053(m, o)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto f
	}
	bo = bn + 4
	aC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(aC) < uint32(L) {
		goto aV
	}
	bp = L
aW:
	*(*int32)(unsafe.Add(a, uint32(bo))) = aC - bp
	bq = bn + 632
	aD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(aD) < uint32(L) {
		goto aX
	}
	br = L
aY:
	*(*int32)(unsafe.Add(a, uint32(bq))) = aD - br
	goto f
aV:
	bp = aC
	goto aW
aX:
	br = aD
	goto aY
D:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 10
	bu = b + 48
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	aF = bu
	goto E
F:
	m.StepsLeft = c - 1
	Fn444(m, b)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = d
		g = t
		h = b
		i = aF
		j = N
		k = n
		l = 2
		goto a
	}
	goto G
H:
	O = aF
	goto I
J:
	af = 0
	c8 = m.G1
	if c8 == 2 {
		goto aZ
	}
	u = af
	aH = af
	aI = af
a0:
	dg = m.G1
	if dg == 2 {
		goto a1
	}
	aJ = af
a2:
	dn = m.G1
	bv = 0
	if base.B2i32(dn == bv)|base.B2i32(aJ == bv) != 0 {
		goto a3
	}
	v = aI
a4:
	dq = m.G1
	if dq == 0 {
		goto a5
	}
	aK = aH
a6:
	dr = m.G1
	if dr == 0 {
		goto a7
	}
	ag = u
	bD = aK
a8:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(aJ == 1) != 0 {
		goto a9
	}
	bF = ag
ba:
	dv = m.G1
	if dv == 0 {
		goto bb
	}
l:
	dw = m.G1
	if dw == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dG = m.G1
	if dG == 1 {
		f = d
		g = t
		h = b
		i = O
		j = N
		k = n
		l = 3
		goto a
	}
	p = bK
	goto K
aZ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(aG)))
	de = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	u = dd
	aH = de
	aI = df
	goto a0
n:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bJ
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bG
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bI
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	bK = 0
	goto m
a1:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aJ = dm
	goto a2
a3:
	m.StepsLeft = c - 1
	do = Fn1509(m, 16)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		bG = u
		bH = aH
		bI = aI
		bJ = 0
		goto n
	}
	v = do
	goto a4
a5:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(v))) = b3
	aK = base.B2i32(u <= 0)
	goto a6
a7:
	if aK != 0 {
		goto l
	}
	aL = 2
	bw = int32(uint32(u) >> 3)
	bx = bw | int32(uint32(int32(uint32(u)>>(uint(aL)%32))|u|bw)>>(uint(aL)%32))
	by = 4
	bz = bx | int32(uint32(bx)>>(uint(by)%32))
	bA = bz | int32(uint32(bz)>>8)
	bB = int32(uint32(bA) >> 16)
	bC = (bA|bB)<<(uint(aL)%32) + by
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	ag = bC
	bD = bB
	goto a8
a9:
	m.StepsLeft = c - 1
	dt = Fn1441(m, ag, 8)
	a = m.M
	c = m.StepsLeft
	bE = 1
	du = m.G1
	if du == bE {
		bG = ag
		bH = bD
		bI = v
		bJ = bE
		goto n
	}
	bF = dt
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bF
	goto l
bc:
	bK = v
	goto m
L:
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	goto M
N:
	if t != 0 {
		bP = t
		bQ = O
		goto ab
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = base.B2i32(aN&31 == 27)
	if bL == 0 {
		goto bd
	}
	bN = aN
be:
	ah = base.B2i32(bN&8223 != 8194)
	aO = bL
	goto O
bd:
	bM = aN | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	bN = bM
	goto be
P:
	if ah != 0 {
		ai = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	dK = base.B2i32(d == 0)
	if d == 0 {
		ai = dK
		goto e
	}
	aP = d & 3
	if aP != 0 {
		ai = aP
		goto e
	}
	aQ = aP
	goto Q
R:
	m.StepsLeft = c - 1
	Fn1499(m, b, d)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		f = d
		g = aQ
		h = b
		i = aO
		j = p
		k = n
		l = 4
		goto a
	}
	goto S
T:
	aR = d + 4
	dO = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = b
	aS = aR
	r = dO
	goto U
V:
	m.StepsLeft = c - 1
	Fn1499(m, d, b)
	a = m.M
	c = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		f = d
		g = aS
		h = b
		i = r
		j = p
		k = n
		l = 5
		goto a
	}
	goto W
X:
	dS = base.B2i32(d != r)
	if d != r {
		aT = dS
		w = r
		goto i
	}
	bO = b + 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = b
	aj = bO
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn1499(m, b, b)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		f = d
		g = aj
		h = b
		i = r
		j = p
		k = n
		l = 6
		goto a
	}
	goto aa
ac:
	bR = d + 4
	ak = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = b
	dX = base.B2i32(d != ak)
	if d != ak {
		aT = dX
		w = ak
		goto i
	}
	bS = b + 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = b
	S = bS
	T = ak
	y = n
	goto b
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = bT
	P = base.B2i32(bT == 0)
	goto ae
af:
	if P != 0 {
		Q = P
		goto c
	}
	if x&3 != 0 {
		Q = P
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if B&31 == 27 {
		Q = B
		goto c
	}
	if B&8192 == 0 {
		Q = B
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x - -64)))
	if d0 == w {
		q = x
		R = B
		goto aj
	}
	Q = B
c:
	aU = Q
	goto ag
ah:
	m.StepsLeft = c - 1
	d2 = Fn458(m, w)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		f = d
		g = x
		h = b
		i = w
		j = p
		k = aU
		l = 7
		goto a
	}
	bU = d2
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = q
	d5 = base.B2i32(q == 0)
	if q == 0 {
		S = q
		T = d5
		y = R
		goto b
	}
	aV = q & 3
	if aV != 0 {
		S = q
		T = aV
		y = R
		goto b
	}
	aW = aV
	goto al
am:
	m.StepsLeft = c - 1
	Fn1499(m, b, q)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = d
		g = q
		h = b
		i = aW
		j = p
		k = R
		l = 8
		goto a
	}
	goto an
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bW = base.B2i32(bV == 0)
	C = bV
	al = bW
	D = bW
	goto ap
aq:
	if D != 0 {
		U = C
		V = al
		goto g
	}
	if C&3 != 0 {
		U = C
		V = al
		goto g
	}
	am = C
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	if ea&31 != 28 {
		W = am
		goto bg
	}
	E = *(*int32)(unsafe.Add(a, uint32(am+8)))
	bX = base.B2i32(E == 0)
	if E == 0 {
		U = E
		V = bX
		goto g
	}
	if E&3 == 0 {
		am = E
		goto bf
	}
	U = E
	V = bX
g:
	if V != 0 {
		bY = U
		bZ = V
		b0 = D
		goto au
	}
	W = U
bg:
	F = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if F == 0 {
		X = D
		goto d
	}
	if F&3 != 0 {
		X = D
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G&31 == 27 {
		X = G
		goto d
	}
	if G&8192 == 0 {
		X = G
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(F - -64)))
	if eb == W {
		ao = W
		Z = F
		ap = G
		goto j
	}
	X = G
d:
	Y = W
	aX = F
	an = X
	goto ar
as:
	m.StepsLeft = c - 1
	ed = Fn458(m, Y)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		f = Y
		g = aX
		h = b
		i = an
		j = p
		k = y
		l = 9
		goto a
	}
	aY = ed
	goto at
av:
	eh = *(*int32)(unsafe.Add(a, _consts[6]))
	b1 = eh
	goto aw
ax:
	m.StepsLeft = c - 1
	ej = Fn443(m, b, Z)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		f = ao
		g = Z
		h = b
		i = ap
		j = p
		k = y
		l = 10
		goto a
	}
	b2 = ej
	goto ay
az:
	em = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aZ = em
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn444(m, aZ)
	a = m.M
	c = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = aZ
		g = Z
		h = b
		i = ap
		j = p
		k = y
		l = 11
		goto a
	}
	goto aC
aD:
	m.StepsLeft = c
	return b
}
func Fn538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bK, bL, bM, bN, bO, D, bP, bQ, bR, bS, bT, bU, bV, bW, p int32
	var y, a5, R, a6, S, T, U, bX, bY, bZ, b0, b1, b2, b3, c, b4 int32
	var b5, a7, ah, I, b6, a8, a9, b7, aG, b8, aH, b9, ca, cb, ai, aj int32
	var V, z, A, B, cc, ba, cd, ce, bb, W, cf, cg, ch, v, K, w int32
	var ci, bc, cj, ck, bd, cl, aI, cm, L, cn, co, ak, be, cp, cq, cr int32
	var aJ, cs, N, ct, cu, al, cv, bf, cw, cx, cy, aK, cz, am, cA, cB int32
	var cC, an, X, cD, cE, cF, ao, cG, cH, cI, aL, cJ, d, n, ap, E int32
	var q, r, s, cK, cL, aq, cM, cN, cO, aM, cP, cQ, Y, bg, cR, aN int32
	var cS, cT, cU, cV, cW, bh, cX, cY, x, bi, cZ, c0, c1, c2, c3, c4 int32
	var c5, aO, c6, bj, F, aP, c7, bk, c8, c9, da, u, bl, aQ, db, dc int32
	var bm, dd, de, bn, ar, aR, df, bo, bp, dg, dh, aS, di, O, as, dj int32
	var dk, at, dl, bq, dm, br, dn, bs, do, bt, au, dp, bu, bv, bw, dq int32
	var dr, ds, dt, du, dv, bx, dw, dx, dy, P, dz, av, dA, by, Z, dB int32
	var dC, aw, t, dD, dE, dF, o, dG, dH, aa, dI, dJ, dK, ab, dL, bz int32
	var dM, dN, dO, aT, dP, ac, dQ, dR, ax, bA, dS, dT, dU, aU, dV, ad int32
	var dW, dX, ay, dY, bB, dZ, d0, d1, aV, d2, az, d3, d4, d5, ae, af int32
	var d6, d7, d8, aA, d9, ea, eb, aW, ec, aB, ag, aX, aY, ed, bC, ee int32
	var ef, eg, eh, ei, aC, ej, ek, el, em, aZ, a0, a1, bD, en, eo, ep int32
	var eq, er, es, et, a2, eu, ev, Q, aD, aE, J, ew, bE, ex, ey, ez int32
	var eA, a3, eB, a4, eC, eD, bF, eE, bG, bH, eF, eG, eH, eI, eJ, eK int32
	var aF, eL, eM, eN, bI, eO, bJ, C, eP, e, f, g, h, i, j, k int32
	var l, eQ, eR, eS, eT, eU, eV, G, eW, eX, eY int32
	var eZ float64
	H = 0
	bK = m.G1
	if bK == 2 {
		goto q
	}
	p = l0
	y = l1
	a5 = H
	R = H
	a6 = H
	S = H
	T = H
	U = H
r:
	bX = m.G1
	if bX == 2 {
		goto s
	}
	c = H
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	ah = a5
	I = a6
v:
	b6 = m.G1
	if b6 == 0 {
		goto w
	}
	ai = y
	aj = ah
	V = R
	z = S
	A = T
	B = U
x:
	cc = m.G1
	ba = 0
	if base.B2i32(cc == ba)|base.B2i32(c == ba) != 0 {
		goto y
	}
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	v = p
	K = ai
	w = aj
B:
	ci = m.G1
	if K != 0 {
		goto C
	}
	bc = 1
D:
	if bc != 0 {
		goto E
	}
	L = K
F:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto G
	}
	ak = base.B2i32(L&3 == 0)
H:
	if ak != 0 {
		goto I
	}
	be = 1
J:
	if be != 0 {
		goto K
	}
	N = L
L:
	ct = m.G1
	if ct == 0 {
		goto M
	}
	al = ak
N:
	cv = m.G1
	if al != 0 {
		goto O
	}
	bf = 1
P:
	if bf != 0 {
		goto Q
	}
	am = N
R:
	cA = m.G1
	if cA == 0 {
		goto S
	}
	an = am
	X = al
T:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 4) != 0 {
		goto U
	}
	ao = an
V:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(c == 5) != 0 {
		goto W
	}
	aL = ao
X:
	cJ = m.G1
	if cJ == 0 {
		C = aL
		goto b
	}
	d = v
	n = aL
	ap = w
	E = X
	q = z
	r = A
	s = B
f:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	aq = ap
Z:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(c == 6) != 0 {
		goto aa
	}
	aM = aq
ab:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto ac
	}
	Y = base.B2i32(aM == 0)
ad:
	if Y != 0 {
		goto ae
	}
	bg = 1
af:
	if bg == 0 {
		aB = d
		ag = n
		aX = Y
		aY = E
		goto j
	}
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 7) != 0 {
		goto ag
	}
	av = Y
ah:
	dA = m.G1
	if dA == 0 {
		goto ai
	}
	aw = av
	t = E
aj:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(c == 8) != 0 {
		goto ak
	}
	o = aw
al:
	dG = m.G1
	if dG == 0 {
		goto am
	}
	aa = d
an:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(c == 9) != 0 {
		goto ao
	}
	ab = n
ap:
	dL = m.G1
	if o != 0 {
		goto aq
	}
	bz = 1
ar:
	if bz != 0 {
		goto as
	}
	ac = ab
at:
	dQ = m.G1
	dR = m.G1
	if dR != 0 {
		goto au
	}
	ax = base.B2i32(o&3 == 0)
av:
	if ax != 0 {
		goto aw
	}
	bA = 1
ax:
	if bA != 0 {
		goto ay
	}
	ad = ac
az:
	dW = m.G1
	if dW == 0 {
		goto aA
	}
	ay = ax
aB:
	dY = m.G1
	if ay != 0 {
		goto aC
	}
	bB = 1
aD:
	if bB != 0 {
		goto aE
	}
	az = ad
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
	ae = ay
	af = o
aH:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 13) != 0 {
		goto aI
	}
	aA = az
aJ:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(c == 14) != 0 {
		goto aK
	}
	aW = aA
aL:
	ec = m.G1
	if ec == 0 {
		C = aW
		goto b
	}
	aB = ae
	ag = aW
	aX = af
	aY = t
j:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(c == 15) != 0 {
		goto aM
	}
	bJ = ag
aN:
	C = bJ
b:
	eP = m.G1
	if eP == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	p = bP
	y = bW
	a5 = bQ
	R = bR
	a6 = bS
	S = bT
	T = bU
	U = bV
	goto r
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = l
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = k
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 32
	m.StepsLeft = b
	return 0
s:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	c = b3
	goto t
u:
	b5 = m.G0
	a7 = b5 - 16
	m.G0 = a7
	ah = base.B2i32(y == 0)
	I = a7
	goto v
w:
	if ah != 0 {
		d = p
		n = y
		ap = ah
		E = R
		q = S
		r = T
		s = U
		goto f
	}
	a8 = y & 3
	if a8 != 0 {
		d = p
		n = y
		ap = a8
		E = R
		q = S
		r = T
		s = U
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	b7 = base.B2i32(a9&31 != 14)
	if a9&31 != 14 {
		d = p
		n = y
		ap = b7
		E = R
		q = S
		r = T
		s = U
		goto f
	}
	aG = 8
	b8 = *(*int32)(unsafe.Add(a, uint32(p+aG)))
	aH = 12
	b9 = *(*int32)(unsafe.Add(a, uint32(p+aH)))
	ca = *(*int32)(unsafe.Add(a, uint32(y+aG)))
	cb = *(*int32)(unsafe.Add(a, uint32(y+aH)))
	ai = cb
	aj = b8
	V = b9
	z = ca
	A = I + aH
	B = I + aG
	goto x
y:
	m.StepsLeft = b - 1
	Fn539(m, aj, V, z, ai, A, B)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		e = p
		f = ai
		g = aj
		h = V
		i = z
		j = A
		k = B
		l = 0
		goto a
	}
	goto z
A:
	if p == 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	W = p + 4
d:
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	cg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = cf
	K = ch
	w = cg
	goto B
k:
	switch p {
	case 0:
		W = 17863916
		goto d
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if p&1 != 0 {
		goto aR
	}
	bb = 17865128
aS:
	W = bb
	goto d
aQ:
	W = 17863912
	goto d
aP:
	W = 17863908
	goto d
aR:
	bb = 17863836
	goto aS
C:
	bc = ci
	goto D
E:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(c == 1) != 0 {
		goto aT
	}
	aI = K
aU:
	cm = m.G1
	if cm == 0 {
		C = aI
		goto b
	}
	L = aI
	goto F
aT:
	m.StepsLeft = b - 1
	ck = Fn527(m, v, K, w)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cl = m.G1
	if cl == bd {
		e = v
		f = K
		g = w
		h = V
		i = z
		j = A
		k = B
		l = bd
		goto a
	}
	aI = ck
	goto aU
G:
	ak = V
	goto H
I:
	be = cn
	goto J
K:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(c == 2) != 0 {
		goto aV
	}
	aJ = L
aW:
	cs = m.G1
	if cs == 0 {
		C = aJ
		goto b
	}
	N = aJ
	goto L
aV:
	m.StepsLeft = b - 1
	cq = Fn527(m, v, L, w)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		e = v
		f = L
		g = w
		h = ak
		i = z
		j = A
		k = B
		l = 2
		goto a
	}
	aJ = cq
	goto aW
M:
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	al = base.B2i32(cu&31 == 14)
	goto N
O:
	bf = cv
	goto P
Q:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 3) != 0 {
		goto aX
	}
	aK = N
aY:
	cz = m.G1
	if cz == 0 {
		C = aK
		goto b
	}
	am = aK
	goto R
aX:
	m.StepsLeft = b - 1
	cx = Fn527(m, v, N, w)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		e = v
		f = N
		g = w
		h = al
		i = z
		j = A
		k = B
		l = 3
		goto a
	}
	aK = cx
	goto aY
S:
	cB = *(*int32)(unsafe.Add(a, uint32(am+8)))
	cC = *(*int32)(unsafe.Add(a, uint32(am+12)))
	an = cC
	X = cB
	goto T
U:
	m.StepsLeft = b - 1
	cE = Fn533(m, an, w)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		e = v
		f = an
		g = w
		h = X
		i = z
		j = A
		k = B
		l = 4
		goto a
	}
	ao = cE
	goto V
W:
	m.StepsLeft = b - 1
	cH = Fn527(m, v, X, ao)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		e = v
		f = ao
		g = w
		h = X
		i = z
		j = A
		k = B
		l = 5
		goto a
	}
	aL = cH
	goto X
Y:
	cL = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = cL
	goto Z
aa:
	m.StepsLeft = b - 1
	cN = Fn2825(m, n, aq)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		e = d
		f = n
		g = aq
		h = E
		i = q
		j = r
		k = s
		l = 6
		goto a
	}
	aM = cN
	goto ab
ac:
	Y = aM
	goto ad
ae:
	bg = cP
	goto af
ag:
	aN = 0
	cS = m.G1
	if cS == 2 {
		goto aZ
	}
	x = n
	bi = aN
a0:
	cZ = m.G1
	if cZ == 2 {
		goto a1
	}
	aO = aN
a2:
	c6 = m.G1
	if c6 == 0 {
		goto a3
	}
	F = bi
	aP = aN
a4:
	c7 = m.G1
	if c7 == 0 {
		goto a5
	}
	bk = aP
a6:
	c8 = m.G1
	if c8 == 0 {
		goto a7
	}
	ar = x
	aR = F
a8:
	df = m.G1
	bo = 0
	if base.B2i32(df == bo)|base.B2i32(aO == bo) != 0 {
		goto a9
	}
	aS = ar
ba:
	di = m.G1
	if di == 0 {
		goto bb
	}
	O = aS
	as = aR
g:
	dj = m.G1
	if dj == 0 {
		goto bc
	}
	at = as
bd:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(aO == 1) != 0 {
		goto be
	}
	bs = O
bf:
	do = m.G1
	if do != 0 {
		goto bg
	}
	bt = base.B2i32(bs != 0)
bh:
	au = bt
h:
	dp = m.G1
	if dp == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = m.G1
	if dz == 1 {
		e = d
		f = n
		g = Y
		h = E
		i = q
		j = r
		k = s
		l = 7
		goto a
	}
	av = P
	goto ah
aZ:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bh)))
	cY = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	x = cX
	bi = cY
	goto a0
l:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bw
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bv
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	P = 0
	goto c
a1:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aO = c5
	goto a2
a3:
	bj = 1
	F = bj
	aP = x & bj
	goto a4
a5:
	if aP != 0 {
		au = F
		goto h
	}
	bk = base.B2i32(x == 0)
	goto a6
a7:
	if bk != 0 {
		O = x
		as = F
		goto g
	}
	if x&2 != 0 {
		O = x
		as = F
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c9&31 == 10 {
		au = F
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	switch da&31 - 4 {
	case 0, 11:
		au = F
		goto h
	default:
		O = x
		as = F
		goto g
	case 10:
	}
	u = *(*int32)(unsafe.Add(a, uint32(x+12)))
	bl = 0
	aQ = base.B2i32(u == bl) | base.B2i32(u&3 != bl)
	if aQ != 0 {
		goto bj
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if db&31 == 4 {
		eZ = *(*float64)(unsafe.Add(a, uint32(u+8)))
		P = base.F64_eq(eZ, float64(0))
		goto c
	}
bj:
	if u&1 == 0 {
		goto bk
	}
bl:
	P = base.B2i32(u == 1)
	goto c
i:
	if aQ != 0 {
		bn = aQ
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	dd = base.B2i32(bm&31 != 15)
	if bm&31 != 15 {
		bn = dd
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(u+8)))
	P = base.B2i32(de == 1)
	goto c
bk:
	if u == 0 {
		goto i
	}
	if u&2 != 0 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	if dc&31 != 10 {
		goto i
	}
	goto bl
m:
	ar = u
	aR = bn
	goto a8
a9:
	bp = 1
	m.StepsLeft = b - 1
	dg = Fn2800(m, ar, bp)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == bp {
		bu = ar
		bv = aR
		bw = 0
		goto l
	}
	aS = dg
	goto ba
bb:
	P = base.B2i32(aS != 0)
	goto c
bc:
	dk = *(*int32)(unsafe.Add(a, _consts[8]))
	at = dk
	goto bd
be:
	bq = 0
	m.StepsLeft = b - 1
	dm = Fn5050(m, O, at, bq, bq)
	a = m.M
	b = m.StepsLeft
	br = 1
	dn = m.G1
	if dn == br {
		bu = O
		bv = at
		bw = br
		goto l
	}
	bs = dm
	goto bf
bg:
	bt = at
	goto bh
bi:
	P = au
	goto c
ai:
	if av == 0 {
		aB = d
		ag = n
		aX = av
		aY = E
		goto j
	}
	if d == 0 {
		goto n
	}
	if d&3 != 0 {
		goto n
	}
	Z = d + 4
e:
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	dC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aw = dC
	t = dB
	goto aj
n:
	switch d {
	case 0:
		Z = 17863916
		goto e
	default:
	case 2:
		goto bm
	case 6:
		goto bn
	}
	if d&1 != 0 {
		goto bo
	}
	by = 17865128
bp:
	Z = by
	goto e
bn:
	Z = 17863912
	goto e
bm:
	Z = 17863908
	goto e
bo:
	by = 17863836
	goto bp
ak:
	m.StepsLeft = b - 1
	dE = Fn540(m, aw, n)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		e = d
		f = n
		g = aw
		h = t
		i = q
		j = r
		k = s
		l = 8
		goto a
	}
	o = dE
	goto al
am:
	dH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aa = dH
	goto an
ao:
	m.StepsLeft = b - 1
	dJ = Fn540(m, aa, n)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		e = aa
		f = n
		g = o
		h = t
		i = q
		j = r
		k = s
		l = 9
		goto a
	}
	ab = dJ
	goto ap
aq:
	bz = dL
	goto ar
as:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(c == 10) != 0 {
		goto bq
	}
	aT = ab
br:
	dP = m.G1
	if dP == 0 {
		C = aT
		goto b
	}
	ac = aT
	goto at
bq:
	m.StepsLeft = b - 1
	dN = Fn527(m, t, o, ab)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		e = aa
		f = ab
		g = o
		h = t
		i = q
		j = r
		k = s
		l = 10
		goto a
	}
	aT = dN
	goto br
au:
	ax = aa
	goto av
aw:
	bA = dQ
	goto ax
ay:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(c == 11) != 0 {
		goto bs
	}
	aU = ac
bt:
	dV = m.G1
	if dV == 0 {
		C = aU
		goto b
	}
	ad = aU
	goto az
bs:
	m.StepsLeft = b - 1
	dT = Fn527(m, t, o, ac)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		e = ax
		f = ac
		g = o
		h = t
		i = q
		j = r
		k = s
		l = 11
		goto a
	}
	aU = dT
	goto bt
aA:
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = base.B2i32(dX&31 == 14)
	goto aB
aC:
	bB = dY
	goto aD
aE:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(c == 12) != 0 {
		goto bu
	}
	aV = ad
bv:
	d2 = m.G1
	if d2 == 0 {
		C = aV
		goto b
	}
	az = aV
	goto aF
bu:
	m.StepsLeft = b - 1
	d0 = Fn527(m, t, o, ad)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		e = ay
		f = ad
		g = o
		h = t
		i = q
		j = r
		k = s
		l = 12
		goto a
	}
	aV = d0
	goto bv
aG:
	d4 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	d5 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ae = d4
	af = d5
	goto aH
aI:
	m.StepsLeft = b - 1
	d7 = Fn533(m, af, az)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		e = ae
		f = az
		g = af
		h = t
		i = q
		j = r
		k = s
		l = 13
		goto a
	}
	aA = d7
	goto aJ
aK:
	m.StepsLeft = b - 1
	ea = Fn527(m, t, ae, aA)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		e = ae
		f = aA
		g = af
		h = t
		i = q
		j = r
		k = s
		l = 14
		goto a
	}
	aW = ea
	goto aL
aM:
	bC = 0
	ee = m.G1
	if ee == 2 {
		goto bw
	}
	aZ = aB
	a0 = ag
	a1 = 42
	bD = bC
bx:
	en = m.G1
	if en == 2 {
		goto by
	}
	a2 = bC
bz:
	eu = m.G1
	if eu == 0 {
		goto bA
	}
	aD = aZ
	aE = a0
	J = bD
bB:
	ew = m.G1
	bE = 0
	if base.B2i32(ew == bE)|base.B2i32(a2 == bE) != 0 {
		goto bC
	}
bD:
	ey = m.G1
	if ey == 0 {
		goto bE
	}
	a3 = aD
bF:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(a2 == 1) != 0 {
		goto bG
	}
	bF = aE
bH:
	eE = m.G1
	if eE == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eO = m.G1
	if eO == 1 {
		e = aB
		f = ag
		g = aX
		h = aY
		i = q
		j = r
		k = s
		l = 15
		goto a
	}
	bJ = bI
	goto aN
bw:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	ek = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	em = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aZ = ej
	a0 = ek
	a1 = el
	bD = em
	goto bx
p:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bH
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bG
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = J
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	bI = 0
	goto o
by:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	a2 = et
	goto bz
bA:
	ev = m.G0
	Q = ev - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aZ
	aD = Q + 12
	aE = Q + 8
	J = Q
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2639(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bG = aD
		bH = 0
		goto p
	}
	goto bD
bE:
	ez = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	a3 = eA
	goto bF
bG:
	a4 = 1
	m.StepsLeft = b - 1
	eC = Fn5050(m, a3, a1, a4, J)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == a4 {
		bG = a3
		bH = a4
		goto p
	}
	bF = eC
	goto bH
bI:
	m.G0 = J + 16
	bI = bF
	goto o
aO:
	m.G0 = I + 16
	m.StepsLeft = b
	return C
}
func Fn604(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bF, bG, bH, bI, bJ, J, bK, bL, bM, bN, e, ac, aK, ad, bO int32
	var bP, bQ, bR, bS, bT, bU, d, bV, ae, bW, bX, aL, bY, af, ag, bZ int32
	var aM, b0, b1, b2, b3, b4, b5, b6, n, b7, b8, b9, ca, cb, cc, cd int32
	var aN, ce, cf, cg, aO, K, ch, aP, aQ, ci, cj, aR, ck, cl, cm, cn int32
	var co, cp, aS, cq, cr, cs, ct, cu, ah, cv, aT, o, aU, aV, cw, aW int32
	var B, C, v, cx, aX, aY, cy, L, w, cz, aZ, ai, aj, cA, cB, a0 int32
	var cC, x, cD, a1, a2, N, O, cE, cF, cG, cH, cI, cJ, a3, cK, cL int32
	var P, ak, cM, cN, cO, cP, cQ, cR, cS, cT, a4, cU, cV, a5, cW, cX int32
	var cY, cZ, c0, c1, c2, a6, c3, c4, c5, a7, c6, s, c7, a8, a9, al int32
	var c8, c9, da, am, db, p, ba, k, an, dc, dd, Q, de, bb, ao, ap int32
	var df, dg, dh, y, di, bc, bd, R, aq, dj, ar, dk, dl, dm, dn, do int32
	var S, dp, dq, dr, ds, T, as, at, au, dt, du, dv, dw, dx, dy, dz int32
	var dA, be, bf, dB, dC, bg, dD, dE, dF, dG, dH, dI, dJ, U, dK, dL int32
	var dM, bh, dN, V, dO, z, dP, dQ, W, dR, bi, av, dS, dT, dU, D int32
	var dV, X, dW, aw, dX, dY, dZ, d0, d1, Y, d2, d3, d4, d5, Z, ax int32
	var ay, az, d6, d7, d8, d9, ea, eb, ec, ed, bj, bk, ee, ef, bl, eg int32
	var eh, ei, ej, ek, el, em, aa, en, eo, ep, bm, eq, bn, l, er, es int32
	var aA, et, bo, eu, aB, aC, ev, ew, ex, ey, ez, eA, bp, eB, eC, q int32
	var bq, eD, eE, eF, eG, eH, eI, eJ, br, eK, bs, E, eL, eM, aD, eN int32
	var eO, F, eP, G, eQ, eR, bt, eS, aE, aF, eT, bu, eU, eV, bv, r int32
	var eW, eX, eY, eZ, e0, e1, e2, bw, e3, e4, e5, bx, e6, aG, e7, t int32
	var by, bz, bA, e8, H, e9, fa, bB, I, fb, A, fc, fd, aH, fe, aI int32
	var bC, aJ, bD, ff, fg, fh, bE, c, fi, f, g, h, i, j, fj, fk int32
	var fl, fm, fn, fo, ab, fp, fq, fr int32
	u = 0
	bF = m.G1
	if bF == 2 {
		goto j
	}
	e = l0
	ac = u
	aK = u
	ad = u
k:
	bO = m.G1
	if bO == 2 {
		goto l
	}
	d = u
m:
	bV = m.G1
	if bV != 0 {
		goto n
	}
	ae = base.B2i32(e == 0)
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	af = ac
	ag = ae
q:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(d == aM) != 0 {
		goto r
	}
	aT = e
s:
	o = aT
	aU = af
	aV = ag
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	B = aU
	C = aV
	v = ad
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	L = B
	w = C
x:
	cz = m.G1
	if L != 0 {
		goto y
	}
	aZ = 1
z:
	if aZ != 0 {
		goto A
	}
	N = L
	O = v
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	s = N
D:
	c7 = m.G1
	if c7 == 0 {
		goto E
	}
	al = o
F:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	am = al
H:
	db = m.G1
	if db == 0 {
		goto I
	}
	p = am
	ba = s
	k = w
	an = O
J:
	dc = m.G1
	if dc == 0 {
		goto K
	}
	Q = ba
L:
	de = m.G1
	if Q != 0 {
		goto M
	}
	bb = 1
N:
	if bb != 0 {
		goto O
	}
	R = Q
	aq = an
P:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	V = R
R:
	dO = m.G1
	if dO != 0 {
		goto S
	}
	z = base.B2i32(V != 2)
T:
	dP = m.G1
	if dP == 0 {
		goto U
	}
	W = V
V:
	dR = m.G1
	if W != 0 {
		goto W
	}
	bi = 1
X:
	if bi != 0 {
		goto Y
	}
	X = W
Z:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 7) != 0 {
		goto aa
	}
	bn = X
ab:
	l = bn
ac:
	er = m.G1
	if er == 0 {
		goto ad
	}
	aB = p
	aC = k
ae:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 8) != 0 {
		goto af
	}
	aG = aB
ag:
	e7 = m.G1
	if e7 == 0 {
		goto ah
	}
	t = aG
	by = l
	bz = aC
	bA = z
ai:
	e8 = m.G1
	if e8 == 0 {
		goto aj
	}
	aI = t
	bC = by
	aJ = bz
	bD = bA
ak:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 9) != 0 {
		goto al
	}
	bE = aJ
am:
	c = bE
a:
	fi = m.G1
	if fi == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = bK
	ac = bN
	aK = bL
	ad = bM
	goto k
b:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = j
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = i
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	m.StepsLeft = b
	return 0
l:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	d = bU
	goto m
n:
	ae = aK
	goto o
p:
	if ae == 0 {
		goto ao
	}
ap:
	aL = -1
	bY = base.B2i32(e&255 != 14)
	if e&255 != 14 {
		c = aL
		goto a
	}
	af = bY
	ag = aL
	goto q
ao:
	bX = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		o = e
		aU = ac
		aV = bX
		goto t
	}
	goto ap
r:
	b0 = m.G1
	if b0 == 2 {
		goto aq
	}
	n = e
ar:
	b7 = m.G1
	if b7 == 2 {
		goto as
	}
	aN = 0
at:
	ce = m.G1
	if ce == 0 {
		goto au
	}
	K = n
av:
	ch = m.G1
	aP = 0
	if base.B2i32(ch == aP)|base.B2i32(aN == aP) != 0 {
		goto aw
	}
	aR = K
ax:
	ck = m.G1
	if ck == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cv = m.G1
	if cv == 1 {
		f = e
		g = af
		h = ag
		i = ad
		j = 0
		goto b
	}
	aT = ah
	goto s
aq:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	n = b6
	goto ar
az:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aQ
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aS
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = K
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aS
	ah = 0
	goto d
as:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aN = cd
	goto at
au:
	if n == 0 {
		goto e
	}
	if n&3 != 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if cf&31 == 20 {
		cg = *(*int32)(unsafe.Add(a, uint32(n+12)))
		ah = cg
		goto d
	}
e:
	if 43775 < uint32(n) {
		goto aA
	}
	aO = 8
aB:
	K = int32(uint32(n) >> (uint(aO) % 32))
	goto av
aA:
	aO = 12
	goto aB
aw:
	aQ = 0
	m.StepsLeft = b - 1
	ci = Fn4333(m, K, aQ)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto az
	}
	aR = ci
	goto ax
ay:
	ah = aR
	goto d
u:
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aW
	C = -1
	v = aW&31 - 5
	goto v
w:
	switch v {
	case 0, 1, 15:
	default:
		c = C
		goto a
	case 6:
		p = o
		ba = B
		k = C
		an = v
		goto J
	case 7:
		t = o
		by = B
		bz = C
		bA = v
		goto ai
	}
	aX = 127
	aY = int32(uint32(B)>>22) & aX
	if aY != aX {
		c = aY
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	L = cy
	w = 0
	goto x
y:
	aZ = cz
	goto z
A:
	ai = L
	aj = v
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 1) != 0 {
		goto aD
	}
	x = ai
aE:
	cD = m.G1
	if cD == 0 {
		goto aF
	}
	a2 = aj
aG:
	N = x
	O = a2
	goto B
aD:
	m.StepsLeft = b - 1
	cB = Fn4342(m, 16832606, 8)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cC = m.G1
	if cC == a0 {
		f = o
		g = ai
		h = w
		i = aj
		j = a0
		goto b
	}
	x = cB
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[9])) = x
	a1 = base.B2i32(x == 0)
	if x == 0 {
		ai = x
		aj = a1
		goto aC
	}
	a2 = a1
	goto aG
C:
	cF = m.G1
	if cF == 2 {
		goto aH
	}
	P = o
	ak = N
aI:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto aJ
	}
	a4 = 0
aK:
	if base.B2i32(cM == 0)|base.B2i32(a4 == 0) != 0 {
		goto aL
	}
	a5 = P
aM:
	cW = m.G1
	if cW == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c6 = m.G1
	if c6 == 1 {
		f = o
		g = N
		h = w
		i = O
		j = 2
		goto b
	}
	s = a7
	goto D
aH:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(a3)))
	cL = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	P = cK
	ak = cL
	goto aI
aO:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = P
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ak
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 8
	a7 = 0
	goto f
aJ:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a4 = cT
	goto aK
aL:
	m.StepsLeft = b - 1
	cU = Fn4807(m, P, ak, 2)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aO
	}
	a5 = cU
	goto aM
aN:
	a7 = a5
	goto f
E:
	if s == 2 {
		c = w
		goto a
	}
	a8 = 0
	a9 = base.B2i32(s&1 == a8)
	if a9 != a8 {
		al = a9
		goto F
	}
	m.StepsLeft = b
	return s >> 1
G:
	m.StepsLeft = b - 1
	c9 = Fn2657(m, s)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		f = al
		g = s
		h = w
		i = O
		j = 3
		goto b
	}
	am = c9
	goto H
I:
	m.StepsLeft = b
	return am
K:
	dd = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = dd
	goto L
M:
	bb = de
	goto N
O:
	ao = Q
	ap = an
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 4) != 0 {
		goto aQ
	}
	y = ao
aR:
	di = m.G1
	if di == 0 {
		goto aS
	}
	bd = ap
aT:
	R = y
	aq = bd
	goto P
aQ:
	m.StepsLeft = b - 1
	dg = Fn4342(m, 16831976, 17)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = p
		g = ao
		h = k
		i = ap
		j = 4
		goto b
	}
	y = dg
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[10])) = y
	bc = base.B2i32(y == 0)
	if y == 0 {
		ao = y
		ap = bc
		goto aP
	}
	bd = bc
	goto aT
Q:
	ar = 0
	dk = m.G1
	if dk == 2 {
		goto aU
	}
	T = p
	as = R
	at = ar
	au = ar
aV:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aW
	}
	be = ar
aX:
	if base.B2i32(dt == 0)|base.B2i32(be == 0) != 0 {
		goto aY
	}
	bg = T
aZ:
	dD = m.G1
	if dD == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dN = m.G1
	if dN == 1 {
		f = p
		g = R
		h = k
		i = aq
		j = 5
		goto b
	}
	V = bh
	goto R
aU:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(S)))
	dq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = dp
	as = dq
	at = dr
	au = ds
	goto aV
a1:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = au
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	bh = 0
	goto g
aW:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	be = dA
	goto aX
aY:
	bf = 1
	m.StepsLeft = b - 1
	dB = Fn4948(m, T, as, at, au, bf)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bf {
		goto a1
	}
	bg = dB
	goto aZ
a0:
	bh = bg
	goto g
S:
	z = aq
	goto T
U:
	if z != 0 {
		l = V
		goto ac
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[11]))
	W = dQ
	goto V
W:
	bi = dR
	goto X
Y:
	av = W
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 6) != 0 {
		goto a3
	}
	D = av
a4:
	dV = m.G1
	if dV == 0 {
		goto a5
	}
a6:
	X = D
	goto Z
a3:
	m.StepsLeft = b - 1
	dT = Fn4342(m, 16831958, 17)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		f = p
		g = av
		h = k
		i = z
		j = 6
		goto b
	}
	D = dT
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[11])) = D
	if D == 0 {
		av = D
		goto a2
	}
	goto a6
aa:
	aw = 0
	dX = m.G1
	if dX == 2 {
		goto a7
	}
	Z = p
	ax = X
	ay = aw
	az = aw
a8:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto a9
	}
	bj = aw
ba:
	if base.B2i32(d6 == 0)|base.B2i32(bj == 0) != 0 {
		goto bb
	}
	bl = Z
bc:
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
		f = p
		g = X
		h = k
		i = z
		j = 7
		goto b
	}
	bn = bm
	goto ab
a7:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 16
	d1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = d2
	ax = d3
	ay = d4
	az = d5
	goto a8
be:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = az
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bm = 0
	goto h
a9:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bj = ed
	goto ba
bb:
	bk = 1
	m.StepsLeft = b - 1
	ee = Fn4948(m, Z, ax, ay, az, bk)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == bk {
		goto be
	}
	bl = ee
	goto bc
bd:
	bm = bl
	goto h
ad:
	if l == 0 {
		c = k
		goto a
	}
	if l&3 != 0 {
		c = k
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	if es&31 != 12 {
		c = k
		goto a
	}
	aA = -1
	et = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if 2 < uint32(et-1) {
		c = aA
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l+8)))
	eu = base.B2i32(bo != 17109184)
	if bo != 17109184 {
		c = aA
		goto a
	}
	aB = eu
	aC = aA
	goto ae
af:
	ew = m.G1
	if ew == 2 {
		goto bf
	}
	q = l
	bq = u
bg:
	eD = m.G1
	if eD == 2 {
		goto bh
	}
	br = u
bi:
	eK = m.G1
	if eK == 0 {
		goto bj
	}
	bs = 0
	E = bq
bk:
	eL = m.G1
	if eL == 0 {
		goto bl
	}
	aE = q
	aF = E
bm:
	eT = m.G1
	bu = 0
	if base.B2i32(eT == bu)|base.B2i32(br == bu) != 0 {
		goto bn
	}
	bv = aF
bo:
	r = bv
c:
	eW = m.G1
	if eW == 0 {
		bx = r
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e6 = m.G1
	if e6 == 1 {
		f = aB
		g = l
		h = aC
		i = z
		j = 8
		goto b
	}
	aG = bx
	goto ag
bf:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(bp)))
	eC = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	q = eB
	bq = eC
	goto bg
bp:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aF
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	bx = 0
	goto i
bh:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	br = eJ
	goto bi
bj:
	bs = base.B2i32(q == 0)
	E = -1
	goto bk
bl:
	if bs != 0 {
		r = E
		goto c
	}
	if q&3 != 0 {
		r = E
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(q)))
	if eM&31 != 12 {
		r = E
		goto c
	}
	aD = -1
	eN = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if 2 < uint32(eN-1) {
		r = aD
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if eO != 17109184 {
		r = aD
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if F != 0 {
		goto bq
	}
	G = 0
br:
	eQ = *(*int32)(unsafe.Add(a, _consts[12]))
	if G < eQ {
		goto bs
	}
	bt = 0
bt:
	if bt != F {
		r = aD
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if eS != 0 {
		r = G
		goto c
	}
	aE = F
	aF = G
	goto bm
bq:
	eP = *(*int32)(unsafe.Add(a, uint32(F+68)))
	G = eP & 16777215
	goto br
bs:
	eR = *(*int32)(unsafe.Add(a, uint32(G*12)+uint32(_consts[13])))
	bt = eR
	goto bt
bn:
	m.StepsLeft = b - 1
	eU = Fn603(m, aE)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bp
	}
	bv = eU
	goto bo
ah:
	m.StepsLeft = b
	return aG
aj:
	H = -1
	e9 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if 2 < uint32(e9-1) {
		c = H
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if fa != 17109184 {
		c = H
		goto a
	}
	if t == 0 {
		c = H
		goto a
	}
	if t&3 != 0 {
		c = H
		goto a
	}
	bB = 0
	I = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if I != 0 {
		goto bu
	}
	A = bB
bv:
	fc = *(*int32)(unsafe.Add(a, _consts[12]))
	if A < fc {
		goto bw
	}
	aH = bB
bx:
	if I != aH {
		c = H
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if fe != 0 {
		c = A
		goto a
	}
	aI = I
	bC = A
	aJ = A
	bD = aH
	goto ak
bu:
	fb = *(*int32)(unsafe.Add(a, uint32(I+68)))
	A = fb & 16777215
	goto bv
bw:
	fd = *(*int32)(unsafe.Add(a, uint32(A*12)+uint32(_consts[13])))
	aH = fd
	goto bx
al:
	m.StepsLeft = b - 1
	fg = Fn603(m, aI)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = aI
		g = bC
		h = aJ
		i = bD
		j = 9
		goto b
	}
	bE = fg
	goto am
an:
	m.StepsLeft = b
	return c
}
func Fn692(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bS, bT, bU, bV, bW, s, bX, bY, bZ, b0, b1, K, aY, t, aZ int32
	var j, b2, b3, b4, b5, b6, b7, b8, k, b9, ca, a0, cb, cc, cd, L int32
	var u, ce, cf, cg, a1, ch, ci, a2, N, cj, a3, ck, cl, O, cm, P int32
	var cn, co, cp, cq, cr, l, cs, ct, cu, cv, cw, cx, Q, af, ag, ah int32
	var ai, a4, cy, cz, cA, cB, cC, cD, cE, a5, cF, cG, aj, cH, a6, cI int32
	var cJ, a7, cK, cL, cM, cN, cO, cP, cQ, n, cR, cS, cT, a8, a9, cU int32
	var ak, cV, al, cW, R, cX, cY, cZ, c0, c1, am, c2, c3, c4, ba, bb int32
	var bc, c5, c6, c7, c8, c9, da, db, S, dc, dd, de, df, v, w, T int32
	var dg, bd, dh, be, di, dj, an, dk, U, dl, dm, bf, dn, o, do, bg int32
	var ao, dp, dq, dr, bh, ds, ap, aq, ar, dt, du, dv, dw, dx, dy, as int32
	var dz, dA, dB, at, dC, x, dD, V, dE, dF, dG, dH, dI, dJ, au, dK int32
	var dL, dM, bi, bj, W, dN, dO, dP, dQ, dR, dS, dT, av, dU, dV, bk int32
	var bl, dW, dX, aw, dY, bm, dZ, ax, d0, bn, bo, d, c, bp, d1, bq int32
	var d2, br, bs, bt, bu, X, ay, d3, bv, d4, d5, az, d6, bw, d7, d8 int32
	var aA, d9, bx, ea, eb, by, bz, bA, ec, ed, ee, ef, eg, eh, aB, ei int32
	var ej, ek, bB, el, aC, em, en, aD, eo, ep, eq, er, es, et, f, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, aE, aF, bC, y, aG, aH, z, Y int32
	var aI, eD, eE, eF, eG, eH, eI, eJ, Z, eK, eL, bD, g, eM, eN, aa int32
	var eO, bE, bF, eP, eQ, aJ, eR, ab, eS, aK, eT, eU, eV, eW, eX, p int32
	var eY, eZ, e0, e1, e2, e3, A, B, C, D, bG, bH, e4, e5, e6, e7 int32
	var e8, e9, fa, ac, fb, fc, bI, E, i, fd, bJ, fe, ff, ad, fg, bK int32
	var fh, fi, q, fj, bL, aL, fk, fl, ae, fm, bM, fn, fo, bN, bO, fp int32
	var fq, aM, aN, fr, fs, ft, aO, aP, aQ, aR, fu, fv, fw, fx, fy, fz int32
	var r, fA, fB, fC, bP, bQ, fD, aS, fE, fF, aT, fG, fH, fI, fJ, aU int32
	var aV, aW, aX, fK, fL, fM, fN, fO, fP, h, fQ, fR, fS, fT, bR, fU int32
	var F, G, H, I, fV, fW, fX, fY, fZ, f0, J, f1, f2, f3 int32
	var f4, f5 int64
	_ = fH
	e = 0
	bS = m.G1
	if bS == 2 {
		goto m
	}
	K = l0
	aY = e
	t = e
	aZ = e
	j = e
n:
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	k = e
p:
	b9 = m.G1
	if b9 == 0 {
		goto q
	}
	L = aY
	u = aZ
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	N = L
t:
	cj = m.G1
	a3 = 0
	if base.B2i32(cj == a3)|base.B2i32(k == a3) != 0 {
		goto u
	}
	O = N
v:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	ak = O
x:
	cV = m.G1
	if cV == 0 {
		bR = ak
		goto y
	}
	al = ak
z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	x = al
B:
	dD = m.G1
	if dD != 0 {
		goto C
	}
	V = u + 12
D:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aC = V
F:
	em = m.G1
	if em == 0 {
		goto G
	}
	aD = j
H:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
J:
	bR = x
y:
	fU = m.G1
	if fU == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = bX
	aY = b1
	t = bY
	aZ = bZ
	j = b0
	goto n
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = I
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return 0
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	k = b8
	goto p
q:
	ca = m.G0
	a0 = ca - 16
	m.G0 = a0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	cd = Fn4896(m, cc)
	a = m.M
	b = m.StepsLeft
	L = base.B2i32(cd != 0)
	u = a0
	goto r
s:
	if L != 0 {
		al = L
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	m.StepsLeft = b - 1
	a1 = Fn4907(m, cg)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto L
	}
	a2 = 0
M:
	N = a2
	goto t
L:
	ch = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+20)))
	a2 = ci
	goto M
u:
	m.StepsLeft = b - 1
	ck = Fn4347(m, N)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		F = N
		G = t
		H = j
		I = 0
		goto a
	}
	O = ck
	goto v
w:
	P = 0
	cn = m.G1
	if cn == 2 {
		goto N
	}
	Q = K
	af = O
	ag = P
	ah = P
	ai = 398
	a4 = P
O:
	cy = m.G1
	if cy == 2 {
		goto P
	}
	a5 = P
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	aj = a4
S:
	cH = m.G1
	a6 = 0
	if base.B2i32(cH == a6)|base.B2i32(a5 == a6) != 0 {
		goto T
	}
	a7 = Q
U:
	cK = m.G1
	if cK == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = 1
	cU = m.G1
	if cU == a9 {
		F = O
		G = t
		H = j
		I = a9
		goto a
	}
	ak = a8
	goto x
N:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 24
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = cs
	af = ct
	ag = cu
	ah = cv
	ai = cw
	a4 = cx
	goto O
W:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 24
	a8 = 0
	goto g
P:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	a5 = cE
	goto Q
R:
	m.StepsLeft = b - 1
	cG = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	aj = cG
	goto S
T:
	m.StepsLeft = b - 1
	cI = Fn869(m, Q, af, ag, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto W
	}
	a7 = cI
	goto U
V:
	a8 = a7
	goto g
A:
	R = 0
	cX = m.G1
	if cX == 2 {
		goto X
	}
	ba = R
	bb = R
	bc = R
Y:
	c5 = m.G1
	if c5 == 2 {
		goto Z
	}
	S = R
aa:
	dc = m.G1
	if dc == 0 {
		goto ab
	}
	v = ba
	w = bb
	T = bc
ac:
	dg = m.G1
	if w != 0 {
		goto ad
	}
	bd = 1
ae:
	if bd != 0 {
		goto af
	}
	U = v
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(S == 1) != 0 {
		goto ah
	}
	o = U
ai:
	do = m.G1
	if do == 0 {
		goto aj
	}
	ao = w
ak:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(S == 2) != 0 {
		goto al
	}
	bh = ao
am:
	ds = m.G1
	if ds == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dC = m.G1
	if dC == 1 {
		F = al
		G = t
		H = j
		I = 2
		goto a
	}
	x = at
	goto B
X:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ba = c2
	bb = c4
	bc = c3
	goto Y
c:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ar
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = T
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	at = 0
	goto b
Z:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	S = db
	goto aa
ab:
	dd = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	de = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	v = dd
	w = base.B2i32(de == 0)
	T = df
	goto ac
ad:
	bd = dg
	goto ae
af:
	dh = m.G1
	be = 0
	if base.B2i32(dh == be)|base.B2i32(S == be) != 0 {
		goto ao
	}
	an = v
ap:
	dk = m.G1
	if dk == 0 {
		goto aq
	}
	U = an
	goto ag
ao:
	m.StepsLeft = b - 1
	di = Fn1440(m, T, v, 8199, 8)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ap = v
		aq = w
		ar = 0
		goto c
	}
	an = di
	goto ap
aq:
	at = an
	goto b
ah:
	m.StepsLeft = b - 1
	dm = Fn1440(m, T, U, 7, 20)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dn = m.G1
	if dn == bf {
		ap = U
		aq = w
		ar = bf
		goto c
	}
	o = dm
	goto ai
aj:
	bg = o + 12
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	ao = bg
	goto ak
al:
	m.StepsLeft = b - 1
	dq = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		ap = o
		aq = ao
		ar = 2
		goto c
	}
	bh = dq
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+16))) = bh
	at = o
	goto b
C:
	V = t
	goto D
E:
	dF = m.G1
	if dF == 2 {
		goto ar
	}
	bi = 0
	bj = e
	W = V
as:
	dN = m.G1
	if dN == 2 {
		goto at
	}
	av = e
au:
	dU = m.G1
	if dU == 0 {
		goto av
	}
	d = bi
	c = bj
	bp = e
aw:
	d1 = m.G1
	if d1 == 0 {
		goto ax
	}
	ay = d
ay:
	d3 = m.G1
	bv = 0
	if base.B2i32(d3 == bv)|base.B2i32(av == bv) != 0 {
		goto az
	}
	az = ay
aA:
	d6 = m.G1
	if d6 == 0 {
		goto aB
	}
	bw = az
aC:
	d7 = m.G1
	if d7 == 0 {
		goto aD
	}
	aA = W
aE:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(av == 1) != 0 {
		goto aF
	}
aG:
	eb = m.G1
	if eb == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	el = m.G1
	if el == 1 {
		F = x
		G = V
		H = j
		I = 3
		goto a
	}
	aC = bB
	goto F
ar:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	dL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bi = dM
	bj = dL
	W = dK
	goto as
i:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bA
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = c
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	bB = 0
	goto h
at:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	av = dT
	goto au
av:
	dV = m.G0
	bk = 16
	bl = dV - bk
	m.G0 = bl
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(dX+bk)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dY&2 == 0 {
		goto aI
	}
	bn = aw
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(bn-4)))
	d = bo
	c = bl
	bp = base.B2i32(bo == 0)
	goto aw
aI:
	bm = aw
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bm-4)))
	ax = dZ & -4
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if d0&2 == 0 {
		bm = ax
		goto aK
	}
	bn = ax
	goto aJ
ax:
	if bp != 0 {
		bw = d
		goto aC
	}
	bq = d & 3
	switch bq - 1 {
	case 0:
		goto aL
	default:
	case 2:
		goto aM
	}
	if d&255 != 14 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	X = d
d:
	ay = X
	goto ay
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	X = d
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	bt = d & -4
	f5 = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(c))) = f5
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	X = bu
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	br = d & -4
	f4 = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(c))) = f4
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	X = bs
	goto d
aN:
	if bq != 0 {
		goto j
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d2&31 != 20 {
		goto j
	}
	goto aO
az:
	m.StepsLeft = b - 1
	d4 = Fn2949(m, c, W)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		by = ay
		bz = W
		bA = 0
		goto i
	}
	az = d4
	goto aA
aB:
	m.G0 = c + 16
	bB = az
	goto h
aD:
	d8 = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = d8
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1016(m, aA, 16820854, 0)
	a = m.M
	b = m.StepsLeft
	bx = 1
	ea = m.G1
	if ea == bx {
		by = bw
		bz = aA
		bA = bx
		goto i
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	en = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aD = en
	goto H
I:
	ep = m.G1
	if ep == 2 {
		goto aP
	}
	aE = aC
	aF = K
	bC = 0
	y = 3073
	aG = aD
	aH = x
	z = e
	Y = 411
	aI = e
aQ:
	eD = m.G1
	if eD == 2 {
		goto aR
	}
	Z = e
aS:
	eK = m.G1
	if eK == 0 {
		goto aT
	}
	g = bC
aU:
	eM = m.G1
	if eM == 0 {
		goto aV
	}
	aa = aF
aW:
	eO = m.G1
	bE = 0
	if base.B2i32(eO == bE)|base.B2i32(Z == bE) != 0 {
		goto aX
	}
aY:
	eQ = m.G1
	if eQ == 0 {
		goto aZ
	}
	aJ = aa
a0:
	eR = m.G1
	if eR == 0 {
		goto a1
	}
	ab = aJ
a2:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(Z == 1) != 0 {
		goto a3
	}
	aS = y
a4:
	fE = m.G1
	if fE == 0 {
		goto a5
	}
	aT = z
a6:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(Z == 2) != 0 {
		goto a7
	}
a8:
	fJ = m.G1
	if fJ == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 36
	et = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = eB
	aF = eu
	bC = eA
	y = eC
	aG = ey
	aH = ez
	z = ev
	Y = ex
	aI = ew
	goto aQ
k:
	fT = m.G1
	if fT == 1 {
		F = x
		G = aC
		H = aD
		I = 4
		goto a
	}
	goto J
e:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = aX
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = g
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 36
	goto k
aR:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	Z = eJ
	goto aS
aT:
	eL = m.G0
	bD = eL - 32
	m.G0 = bD
	g = bD
	goto aU
aV:
	if Y != 0 {
		aJ = aF
		goto a0
	}
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = eN
	goto aW
aX:
	bF = 0
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16817768, bF)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aU = aa
		aV = y
		aW = z
		aX = bF
		goto e
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	ab = g + 12
	goto a2
a3:
	aK = 0
	eT = m.G1
	if eT == 2 {
		goto ba
	}
	A = Y
	B = aH
	C = aE
	D = aG
	bG = aK
	bH = aK
bb:
	e4 = m.G1
	if e4 == 2 {
		goto bc
	}
	ac = aK
bd:
	fb = m.G1
	if fb == 0 {
		goto be
	}
	E = bG
	i = bH
bf:
	fd = m.G1
	if fd == 0 {
		goto bg
	}
	ad = E
bh:
	fg = m.G1
	bK = 0
	if base.B2i32(fg == bK)|base.B2i32(ac == bK) != 0 {
		goto bi
	}
	q = ad
bj:
	fj = m.G1
	if fj == 0 {
		goto bk
	}
	aL = q
bl:
	fk = m.G1
	if fk == 0 {
		goto bm
	}
	ae = A
bn:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(ac == 1) != 0 {
		goto bo
	}
bp:
	fo = m.G1
	if fo == 0 {
		goto bq
	}
	bN = ae
	bO = aL
br:
	fp = m.G1
	if fp == 0 {
		goto bs
	}
	aM = bN
	aN = B
bt:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(ac == 2) != 0 {
		goto bu
	}
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bQ = 1
	fD = m.G1
	if fD == bQ {
		aU = ab
		aV = y
		aW = z
		aX = bQ
		goto e
	}
	aS = bP
	goto a4
ba:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 24
	eX = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = eY
	B = e3
	C = eZ
	D = e0
	bG = e1
	bH = e2
	goto bb
f:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = aR
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 24
	bP = 0
	goto l
bc:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	ac = fa
	goto bd
be:
	fc = m.G0
	bI = fc - 32
	m.G0 = bI
	E = base.B2i32(uint32(C-65536) <= 4294901758)
	i = bI
	goto bf
bg:
	if E != 0 {
		aL = E
		goto bl
	}
	if uint32(D-65536) <= 4294901758 {
		bN = A
		bO = E
		goto br
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	fe = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	m.StepsLeft = b - 1
	ff = Fn5121(m, bJ, fe)
	a = m.M
	b = m.StepsLeft
	ad = ff
	goto bh
bi:
	m.StepsLeft = b - 1
	fh = Fn1861(m, 4, ad)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		aO = A
		aP = B
		aQ = ad
		aR = 0
		goto f
	}
	q = fh
	goto bj
bk:
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(q+bL))) = C&65535 | D<<(uint(bL)%32)
	*(*int32)(unsafe.Add(a, uint32(q+12))) = B
	*(*int32)(unsafe.Add(a, uint32(q+8))) = A
	m.G0 = i + 32
	bP = q
	goto l
bm:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	fl = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = fl
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16863135, i)
	a = m.M
	b = m.StepsLeft
	bM = 1
	fn = m.G1
	if fn == bM {
		aO = ae
		aP = B
		aQ = aL
		aR = bM
		goto f
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	fq = *(*int32)(unsafe.Add(a, _consts[14]))
	aM = fq
	aN = i + 16
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1016(m, aM, 16863094, aN)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		aO = aM
		aP = aN
		aQ = bO
		aR = 2
		goto f
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	fF = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = fF
	goto a6
a7:
	m.StepsLeft = b - 1
	fH = Fn5061(m, 2859, ab, aS, aT)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		aU = ab
		aV = aS
		aW = aT
		aX = 2
		goto e
	}
	goto a8
a9:
	m.G0 = g + 32
	goto k
K:
	m.G0 = u + 16
	m.StepsLeft = b
	return bR
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, eh, ei, ej, ek, el, J, em, en, eo, ep, eq, er, es, S, ay int32
	var r, cC, cD, az, bJ, et, eu, ev, ew, ex, ey, ez, e, eA, eB, cE int32
	var c, aA, eC, eD, B, eE, eF, eG, aB, cF, cG, eH, cH, eI, bK, bL int32
	var bM, eJ, cI, eK, cJ, cK, cL, eL, eM, bN, bO, bP, bQ, eN, L, ab int32
	var cM, cN, eO, aC, f, g, eP, eQ, cO, eR, bR, eS, aD, eT, cP, cQ int32
	var s, eU, cR, cS, eV, C, eW, cT, cU, aE, aF, aG, eX, eY, eZ, bS int32
	var e0, t, d, q, e1, aH, e2, cV, cW, e3, e4, aI, e5, cX, e6, e7 int32
	var e8, e9, fa, bT, fb, fc, fd, ac, bU, cY, fe, ff, fg, fh, fi, fj int32
	var fk, cZ, fl, ad, fm, c0, c1, fn, fo, aJ, fp, c2, fq, fr, aK, fs int32
	var ft, fu, fv, fw, fx, bV, fy, fz, fA, bW, fB, aL, fC, fD, ae, fE int32
	var fF, fG, af, fH, aM, fI, aN, fJ, fK, fL, fM, fN, T, fO, fP, fQ int32
	var fR, fS, fT, bX, aO, bY, ag, bZ, c3, fU, fV, fW, fX, fY, fZ, f0 int32
	var b0, f1, f2, N, b1, aP, b2, aQ, f3, c4, b3, f4, c5, c6, f5, f6 int32
	var b4, f7, f8, b5, b6, f9, ga, c7, gb, c8, gc, c9, da, db, dc, gd int32
	var ge, gf, gg, gh, gi, U, gj, gk, gl, dd, gm, de, df, gn, gp, ah int32
	var gq, gr, b7, gs, gt, gu, gv, gw, b8, gx, gy, dg, dh, gz, gA, gB int32
	var gC, gD, gE, gF, b9, gG, gH, gI, aR, ca, gJ, di, gK, gL, ai, gM int32
	var gN, dj, gO, gP, dk, dl, gQ, gR, gS, gT, gU, gV, cb, gW, gX, gY int32
	var dm, gZ, cc, g0, dn, g1, do, g2, aj, aS, aT, g3, dp, aU, g4, g5 int32
	var g6, g7, g8, g9, dq, ha, hb, aV, cd, hc, hd, he, hf, hg, hh, hi int32
	var hj, dr, hk, hl, ds, hm, hn, ho, hp, hq, hr, hs, dt, ht, hu, hv int32
	var du, hw, ce, hx, ak, dv, hy, cf, hz, cg, aW, hA, hB, hC, ch, hD int32
	var dw, aX, dx, dy, hE, dz, hF, dA, dB, dC, u, D, aY, v, hG, hH int32
	var hI, aZ, hJ, hK, ci, hL, cj, hM, hN, hO, hP, hQ, a0, hR, hS, hT int32
	var hU, V, O, dD, dE, hV, hW, hX, hY, hZ, h0, h1, al, h2, h3, dF int32
	var w, a1, h4, dG, h5, dH, h6, h7, ck, h8, E, h9, am, ia, ib, ic int32
	var id, dI, ie, cl, ig, an, ih, a2, a3, ii, ij, ik, il, im, a4, in int32
	var dJ, io, ip, dK, cm, iq, a5, a6, a7, a8, ir, is, it, iu, iv, iw int32
	var a9, ix, iy, iz, dL, iA, ba, iB, cn, iC, iD, iE, iF, iG, bb, iH int32
	var iI, iJ, iK, W, P, dM, dN, iL, iM, iN, iO, iP, iQ, iR, ao, iS int32
	var iT, dO, x, bc, iU, dP, iV, dQ, iW, iX, co, iY, F, iZ, ap, i0 int32
	var i1, i2, i3, dR, i4, cp, i5, aq, i6, bd, be, i7, i8, i9, ja, jb int32
	var bf, jc, dS, jd, je, dT, cq, jf, bg, bh, bi, bj, jg, jh, ji, jj int32
	var jk, jl, bk, jm, jn, jo, dU, jp, X, jq, cr, jr, js, jt, ju, jv int32
	var bl, jw, jx, jy, jz, Y, Q, dV, dW, jA, jB, jC, jD, jE, jF, jG int32
	var ar, jH, jI, dX, y, bm, jJ, dY, jK, dZ, jL, jM, cs, jN, G, jO int32
	var as, jP, jQ, jR, jS, d0, jT, ct, jU, at, jV, bn, bo, jW, jX, jY int32
	var jZ, j0, bp, j1, d1, j2, j3, d2, cu, j4, bq, br, bs, bt, j5, j6 int32
	var j7, j8, j9, ka, bu, kb, kc, kd, d3, ke, bv, kf, kg, kh, bw, ki int32
	var kj, kk, cv, kl, cw, km, kn, ko, kp, kq, bx, kr, ks, kt, ku, Z int32
	var R, d4, d5, kv, kw, kx, ky, kz, kA, kB, au, kC, kD, d6, z, by int32
	var kE, d7, kF, d8, kG, kH, cx, kI, H, kJ, av, kK, kL, kM, kN, d9 int32
	var kO, cy, kP, aw, kQ, bz, bA, kR, kS, kT, kU, kV, bB, kW, ea, kX int32
	var kY, eb, cz, kZ, bC, bD, bE, bF, k0, k1, k2, k3, k4, k5, bG, k6 int32
	var k7, k8, ec, k9, ed, ax, la, h, i, j, k, l, n, o, lb, lc int32
	var ld, le, lf, lg, K, lh, li, lj int32
	var lk, cA, ee, A, ll, lm, bH, ln, cB, bI, ef, I, p float64
	var eg int64
	aa = 0
	eh = m.G1
	if eh == 2 {
		goto D
	}
	S = l0
	ay = l1
	r = l2
	cC = aa
	cD = aa
	az = aa
	bJ = aa
	cA = float64(0)
E:
	et = m.G1
	if et == 2 {
		goto F
	}
	e = aa
G:
	eA = m.G1
	if eA == 0 {
		goto H
	}
	c = cC
	aA = cD
I:
	eC = m.G1
	if eC|aA == 0 {
		goto J
	}
	eK = m.G1
	cJ = 0
	if base.B2i32(eK == cJ)|base.B2i32(e == cJ) != 0 {
		goto K
	}
L:
	eM = m.G1
	if eM == 0 {
		goto M
	}
	bN = S
	bO = ay
	bP = aA
	bQ = az
o:
	eN = m.G1
	if eN == 0 {
		goto N
	}
O:
	L = bN
	ab = bO
	cM = bP
	cN = bQ
	A = cA
P:
	eO = m.G1
	if eO == 0 {
		goto Q
	}
	aC = cM
	f = cN
	g = bJ
R:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 1) != 0 {
		goto S
	}
	bR = aC
T:
	eS = m.G1
	if eS != 0 {
		goto U
	}
	aD = base.B2i32(bR&-3 == 0)
V:
	eT = m.G1
	if eT == 0 {
		goto W
	}
	aE = ab
	aF = r
	aG = aD
X:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
	bS = aE
Z:
	e0 = m.G1
	if e0 == 0 {
		u = L
		D = bS
		aY = aF
		v = aG
		I = A
		goto p
	}
	t = bS
	d = aF
	q = aG
b:
	e1 = m.G1
	if e1 != 0 {
		goto aa
	}
	aH = base.B2i32(d == 0)
ab:
	e2 = m.G1
	if e2 == 0 {
		goto ac
	}
	aI = aH
ad:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 3) != 0 {
		goto ae
	}
	aL = aI
af:
	fC = m.G1
	if fC == 0 {
		goto ag
	}
	ae = aL
ah:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 4) != 0 {
		goto ai
	}
aj:
	fG = m.G1
	if fG == 0 {
		df = ae
		goto ak
	}
	af = ae
c:
	fH = m.G1
	if fH != 0 {
		goto al
	}
	aM = c + 24
am:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 5) != 0 {
		goto an
	}
	de = aM
ao:
	df = de
ak:
	gn = m.G1
	if gn == 0 {
		goto ap
	}
	ah = df
aq:
	gq = m.G1
	if gq == 0 {
		goto ar
	}
	bH = A
as:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(e == 6) != 0 {
		goto at
	}
	cc = ah
au:
	g0 = m.G1
	if g0 == 0 {
		ax = cc
		goto d
	}
	dn = cc
	bI = bH
av:
	g1 = m.G1
	if g1 == 0 {
		goto aw
	}
	aj = dn
	aS = t
	aT = d
ax:
	g3 = m.G1
	if g3 == 0 {
		goto ay
	}
	aU = aS
az:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(e == 7) != 0 {
		goto aA
	}
	ce = aj
aB:
	hx = m.G1
	if hx == 0 {
		goto aC
	}
aD:
	ak = ce
	dv = aU
aE:
	hy = m.G1
	if hy == 0 {
		goto aF
	}
	cg = dv
	aW = aT
aG:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 8) != 0 {
		goto aH
	}
	ch = ak
aI:
	hD = m.G1
	if hD == 0 {
		ax = ch
		goto d
	}
	dw = ch
	aX = cg
	dx = aW
	dy = q
	ef = bI
aJ:
	hE = m.G1
	if hE == 0 {
		goto aK
	}
	dB = aX
	dC = dx
aL:
	u = dw
	D = dB
	aY = dC
	v = dy
	I = ef
p:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 9) != 0 {
		goto aM
	}
	aZ = aY
aN:
	hJ = m.G1
	if hJ == 0 {
		goto aO
	}
	ci = aZ
aP:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(e == 10) != 0 {
		goto aQ
	}
	ba = ci
aR:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 11) != 0 {
		goto aS
	}
	X = ba
aT:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 12) != 0 {
		goto aU
	}
	bv = D
aV:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 13) != 0 {
		goto aW
	}
	bw = bv
aX:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(e == 14) != 0 {
		goto aY
	}
	cv = bw
aZ:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(e == 15) != 0 {
		goto a0
	}
	ed = u
a1:
	ax = ed
d:
	la = m.G1
	if la == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 36
	el = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(J)))
	en = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(J)+16))
	lk = *(*float64)(unsafe.Add(a, uint32(J)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(J)+28))
	er = *(*int32)(unsafe.Add(a, uint32(J)+32))
	es = *(*int32)(unsafe.Add(a, uint32(J)+4))
	S = em
	ay = es
	r = en
	cC = eo
	cD = ep
	az = eq
	bJ = er
	cA = lk
	goto E
a:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = o
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(K)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = n
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 36
	m.StepsLeft = b
	return 0
F:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	e = ez
	goto G
H:
	eB = m.G0
	cE = eB + -64
	m.G0 = cE
	c = cE
	aA = base.B2i32(2 <= uint32(S))
	goto I
J:
	if S != 0 {
		goto a3
	}
	B = 1
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+8)))
	m.StepsLeft = b - 1
	eG = Fn4896(m, eF)
	a = m.M
	b = m.StepsLeft
	aB = base.B2i32(eG != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 10
	cF = 0
	cG = base.B2i32(B == cF)
	if cG == cF {
		goto a5
	}
	cH = cG
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	bN = B
	bO = aB
	bP = cH
	bQ = az
	goto o
a3:
	eD = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = eD
	goto a4
a7:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	bK = eI & 31
	bL = 4
	bM = base.B2i32(bK == bL)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bM
	eJ = base.B2i32(bK != bL)
	if bK != bL {
		bN = B
		bO = aB
		bP = eJ
		bQ = bM
		goto o
	}
	cI = B + 8
	ee = *(*float64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ee
	L = B
	ab = aB
	cM = cI
	cN = bM
	A = ee
	goto P
a5:
	eH = base.B2i32(B&3 == 0)
	if B&3 == 0 {
		goto a7
	}
	cH = eH
	goto a6
K:
	cK = 0
	cL = 1
	m.StepsLeft = b - 1
	Fn4903(m, S, cK, cL)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == cL {
		h = S
		i = ay
		j = r
		k = aA
		l = az
		n = bJ
		p = cA
		o = cK
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eg
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eg
	goto O
Q:
	aC = c + 20
	f = c + 16
	g = c + 12
	goto R
S:
	m.StepsLeft = b - 1
	eQ = Fn3265(m, r, aC, f, g)
	a = m.M
	b = m.StepsLeft
	cO = 1
	eR = m.G1
	if eR == cO {
		h = L
		i = ab
		j = r
		k = aC
		l = f
		n = g
		p = A
		o = cO
		goto a
	}
	bR = eQ
	goto T
U:
	aD = bR
	goto V
W:
	if aD != 0 {
		t = ab
		d = r
		q = aD
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cQ = cP | ab
	if cQ != 0 {
		t = cQ
		d = r
		q = cP
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s&1 == 0 {
		goto a8
	}
a9:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C&1 != 0 {
		dw = L
		aX = C
		dx = r
		dy = s
		ef = A
		goto aJ
	}
	if C == 0 {
		t = C
		d = r
		q = s
		goto b
	}
	if C&2 != 0 {
		t = C
		d = r
		q = s
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if eW&31 != 10 {
		t = C
		d = r
		q = s
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cU = base.B2i32(cT == 0)
	if cT == 0 {
		u = L
		D = C
		aY = cU
		v = s
		I = A
		goto p
	}
	aE = C
	aF = cU
	aG = s
	goto X
a8:
	eU = base.B2i32(s == 0)
	if s == 0 {
		t = eU
		d = r
		q = s
		goto b
	}
	cR = s & 2
	if cR != 0 {
		t = cR
		d = r
		q = s
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	eV = base.B2i32(cS&31 != 10)
	if cS&31 != 10 {
		t = eV
		d = r
		q = s
		goto b
	}
	goto a9
Y:
	m.StepsLeft = b - 1
	eY = Fn402(m, aE, 3)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = L
		i = aE
		j = aF
		k = aG
		l = f
		n = g
		p = A
		o = 2
		goto a
	}
	bS = eY
	goto Z
aa:
	aH = L
	goto ab
ac:
	if aH != 0 {
		af = aH
		goto c
	}
	cV = d & 3
	if cV != 0 {
		af = cV
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	e3 = base.B2i32(cW&31 != 8)
	if cW&31 != 8 {
		af = e3
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aI = e4
	goto ad
ae:
	cX = 0
	e6 = m.G1
	if e6 == 2 {
		goto ba
	}
	ac = aI
	bU = 3073
	cY = cX
bb:
	fe = m.G1
	if fe == 2 {
		goto bc
	}
	cZ = cX
bd:
	fl = m.G1
	if fl == 0 {
		goto be
	}
	ad = cY
bf:
	fm = m.G1
	c0 = 0
	if base.B2i32(fm == c0)|base.B2i32(cZ == c0) != 0 {
		goto bg
	}
	aJ = ac
bh:
	fp = m.G1
	if fp == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fB = m.G1
	if fB == 1 {
		h = aI
		i = t
		j = d
		k = q
		l = f
		n = g
		p = A
		o = 3
		goto a
	}
	aL = bW
	goto af
ba:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 12
	fa = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(bT)))
	fc = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ac = fb
	bU = fc
	cY = fd
	goto bb
bj:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = c1
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ac
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = ad
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	bW = 0
	goto i
bc:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cZ = fk
	goto bd
be:
	if ac != 0 {
		ad = 0
		goto bf
	}
	bW = 1
	goto i
bg:
	c1 = 0
	m.StepsLeft = b - 1
	fn = Fn4915(m, ac, bU, c1)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bj
	}
	aJ = fn
	goto bh
bi:
	if aJ == 0 {
		aK = ad
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if c2 == 0 {
		aK = ad
		goto j
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if fq&15 == 7 {
		aK = ad
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = int32(uint32(fr)>>18) & 1
j:
	bW = aK
	goto i
ag:
	fD = base.B2i32(aL == 0)
	if aL == 0 {
		af = fD
		goto c
	}
	ae = c + 24
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1626(m, d, 460, ae)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = ae
		i = t
		j = d
		k = q
		l = f
		n = g
		p = A
		o = 4
		goto a
	}
	goto aj
al:
	aM = af
	goto am
an:
	aN = 0
	fJ = m.G1
	if fJ == 2 {
		goto bk
	}
	bX = d
	aO = 3073
	bY = aN
	ag = 461
	bZ = aM
	c3 = aN
bl:
	fU = m.G1
	if fU == 2 {
		goto bm
	}
	b0 = aN
bn:
	f1 = m.G1
	if f1 == 0 {
		goto bo
	}
	aP = bX
	b2 = bY
	aQ = c3
bp:
	f3 = m.G1
	if aP != 0 {
		goto bq
	}
	c4 = 1
br:
	b3 = 0
	f4 = m.G1
	if base.B2i32(f4 == b3)|base.B2i32(b0 == b3) != 0 {
		goto bs
	}
	c5 = b3
bt:
	if c5 != 0 {
		goto bu
	}
	b4 = b2
bv:
	f7 = m.G1
	if f7 == 0 {
		goto bw
	}
	b5 = aP
	b6 = aO
bx:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(b0 == 1) != 0 {
		goto by
	}
	c8 = ag
bz:
	gc = m.G1
	if gc == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gm = m.G1
	if gm == 1 {
		h = aM
		i = t
		j = d
		k = q
		l = f
		n = g
		p = A
		o = 5
		goto a
	}
	de = dd
	goto ao
bk:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 24
	fN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(T)))
	fP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(T)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(T)+20))
	bX = fO
	aO = fP
	bY = fQ
	ag = fR
	bZ = fS
	c3 = fT
	goto bl
r:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = dc
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c9
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = aQ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 24
	dd = 0
	goto q
bm:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	b0 = f0
	goto bn
bo:
	f2 = m.G0
	N = f2 - 32
	m.G0 = N
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = b1
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bX
	aP = base.B2i32(ag == b1)
	b2 = b1
	aQ = N
	goto bp
bq:
	c4 = f3
	goto br
bs:
	c5 = c4
	goto bt
bu:
	c6 = 0
	m.StepsLeft = b - 1
	f5 = Fn2940(m, ag, bZ, c6, -1)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		c9 = aP
		da = aO
		db = b2
		dc = c6
		goto r
	}
	b4 = f5
	goto bv
bw:
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = aQ + 12
	b6 = f8
	goto bx
by:
	m.StepsLeft = b - 1
	ga = Fn5061(m, 2859, b5, b4, b6)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	gb = m.G1
	if gb == c7 {
		c9 = b5
		da = b6
		db = b4
		dc = c7
		goto r
	}
	c8 = ga
	goto bz
bA:
	m.G0 = aQ + 32
	dd = c8
	goto q
ap:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ah = base.B2i32(gp == 0)
	goto aq
ar:
	if ah != 0 {
		dn = ah
		bI = A
		goto av
	}
	ll = *(*float64)(unsafe.Add(a, uint32(c)+40))
	lm = *(*float64)(unsafe.Add(a, uint32(c)+48))
	bH = base.F64_add(ll, lm)
	goto as
at:
	b7 = 0
	gs = m.G1
	if gs == 2 {
		goto bB
	}
	cB = bH
	dg = b7
	dh = b7
bC:
	gz = m.G1
	if gz == 2 {
		goto bD
	}
	b9 = b7
bE:
	gG = m.G1
	if gG == 0 {
		goto bF
	}
	aR = dg
	ca = dh
bG:
	gJ = m.G1
	di = 0
	if base.B2i32(gJ == di)|base.B2i32(b9 == di) != 0 {
		goto bH
	}
	ai = aR
bI:
	gM = m.G1
	if gM == 0 {
		goto bJ
	}
bK:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(b9 == 1) != 0 {
		goto bL
	}
bM:
	gP = m.G1
	if gP == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gZ = m.G1
	if gZ == 1 {
		h = ah
		i = t
		j = d
		k = q
		l = f
		n = g
		p = bH
		o = 6
		goto a
	}
	cc = dm
	goto au
bB:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 16
	gw = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gw)))
	ln = *(*float64)(unsafe.Add(a, uint32(b8)))
	gx = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	cB = ln
	dg = gy
	dh = gx
	goto bC
t:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = dl
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*float64)(unsafe.Add(a, uint32(cb))) = cB
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = ca
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 16
	dm = 0
	goto s
bD:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	b9 = gF
	goto bE
bF:
	gH = *(*int32)(unsafe.Add(a, _consts[15]))
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = gI
	ca = gH
	goto bG
bH:
	m.StepsLeft = b - 1
	gK = Fn1440(m, aR, ca, 4, 16)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		dk = aR
		dl = 0
		goto t
	}
	ai = gK
	goto bI
bJ:
	*(*float64)(unsafe.Add(a, uint32(ai+8))) = cB
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4765(m, ai)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gO = m.G1
	if gO == dj {
		dk = ai
		dl = dj
		goto t
	}
	goto bM
bN:
	dm = ai
	goto s
aw:
	do = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = g2
	aS = base.B2i32(do == 0)
	aT = do
	goto ax
ay:
	if aS != 0 {
		ak = aj
		dv = aS
		goto aE
	}
	dp = 1
	aU = aT<<(uint(dp)%32) | dp
	goto az
aA:
	g5 = m.G1
	if g5 == 2 {
		goto bO
	}
	aV = aU
	cd = aj
bP:
	hc = m.G1
	hd = m.G1
	if hd == 2 {
		goto bQ
	}
	dr = 0
bR:
	if base.B2i32(hc == 0)|base.B2i32(dr == 0) != 0 {
		goto bS
	}
	ds = aV
bT:
	hm = m.G1
	if hm == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hw = m.G1
	if hw == 1 {
		h = aj
		i = aU
		j = aT
		k = q
		l = f
		n = g
		p = bI
		o = 7
		goto a
	}
	ce = du
	goto aB
bO:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 8
	g9 = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(dq)))
	hb = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	aV = ha
	cd = hb
	goto bP
bV:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aV
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = cd
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	du = 0
	goto u
bQ:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	dr = hj
	goto bR
bS:
	m.StepsLeft = b - 1
	hk = Fn2674(m, aV, cd)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto bV
	}
	ds = hk
	goto bT
bU:
	du = ds
	goto u
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ce
	goto aD
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hz = base.B2i32(cf == 10)
	if cf == 10 {
		ax = ak
		goto d
	}
	cg = hz
	aW = cf
	goto aG
aH:
	m.StepsLeft = b - 1
	hB = Fn3316(m, aW, ak)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		h = ak
		i = cg
		j = aW
		k = q
		l = f
		n = g
		p = bI
		o = 8
		goto a
	}
	ch = hB
	goto aI
aK:
	dz = aX - 2
	hF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hF != 0 {
		goto bW
	}
	dA = aX
bX:
	dB = dA
	dC = dz
	goto aL
bW:
	dA = dz
	goto bX
aM:
	m.StepsLeft = b - 1
	hH = Fn2704(m, D, v)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		h = u
		i = D
		j = aY
		k = v
		l = f
		n = g
		p = I
		o = 9
		goto a
	}
	aZ = hH
	goto aN
aO:
	hK = base.B2i32(aZ == 0)
	if aZ == 0 {
		ax = u
		goto d
	}
	ci = hK
	goto aP
aQ:
	cj = 0
	hM = m.G1
	if hM == 2 {
		goto bY
	}
	V = D
	O = v
	dD = cj
	dE = cj
bZ:
	hV = m.G1
	if hV == 2 {
		goto b0
	}
	al = cj
b1:
	h2 = m.G1
	if h2 == 0 {
		goto b2
	}
	w = dD
	a1 = dE
b3:
	h4 = m.G1
	if a1 != 0 {
		goto b4
	}
	dG = 1
b5:
	if dG != 0 {
		goto b6
	}
	E = V
b7:
	h9 = m.G1
	if h9 != 0 {
		goto b8
	}
	am = base.B2i32(E == 0)
b9:
	ia = m.G1
	if ia == 0 {
		goto ca
	}
cb:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(al == 1) != 0 {
		goto cc
	}
	cl = E
cd:
	ig = m.G1
	if ig == 0 {
		cm = cl
		goto v
	}
	an = cl
k:
	ih = m.G1
	if ih == 0 {
		goto ce
	}
	a2 = an
	a3 = O
cf:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(al == 2) != 0 {
		goto cg
	}
ch:
	ik = m.G1
	if ik == 0 {
		goto ci
	}
	a4 = a2
cj:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(al == 3) != 0 {
		goto ck
	}
	dK = a4
cl:
	cm = dK
v:
	iq = m.G1
	if iq == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iA = m.G1
	if iA == 1 {
		h = u
		i = D
		j = ci
		k = v
		l = f
		n = g
		p = I
		o = 10
		goto a
	}
	ba = dL
	goto aR
bY:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 16
	hQ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(a0)))
	hS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	V = hR
	O = hU
	dD = hS
	dE = hT
	goto bZ
e:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = a8
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a5
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	dL = 0
	goto w
b0:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	al = h1
	goto b1
b2:
	h3 = m.G0
	dF = h3 - 16
	m.G0 = dF
	w = dF
	a1 = base.B2i32(V&1 == 0)
	goto b3
b4:
	dG = h4
	goto b5
b6:
	h5 = m.G1
	dH = 0
	if base.B2i32(h5 == dH)|base.B2i32(al == dH) != 0 {
		goto cn
	}
	ck = V
co:
	h8 = m.G1
	if h8 == 0 {
		cm = ck
		goto v
	}
	E = ck
	goto b7
cn:
	m.StepsLeft = b - 1
	h6 = Fn2675(m, V, O)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		a5 = V
		a6 = O
		a7 = a1
		a8 = 0
		goto e
	}
	ck = h6
	goto co
b8:
	am = a1
	goto b9
ca:
	if am != 0 {
		an = E
		goto k
	}
	if E&2 != 0 {
		an = E
		goto k
	}
	ib = *(*int32)(unsafe.Add(a, uint32(E)))
	if ib&31 != 10 {
		an = E
		goto k
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	id = Fn402(m, E, O)
	a = m.M
	b = m.StepsLeft
	dI = 1
	ie = m.G1
	if ie == dI {
		a5 = E
		a6 = O
		a7 = am
		a8 = dI
		goto e
	}
	cl = id
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	a2 = w + 12
	a3 = w + 8
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn2639(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		a5 = a2
		a6 = a3
		a7 = am
		a8 = 2
		goto e
	}
	goto ch
ci:
	il = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = il
	im = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a4 = im
	goto cj
ck:
	dJ = 1
	m.StepsLeft = b - 1
	io = Fn5050(m, a4, 45, dJ, w)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == dJ {
		a5 = a4
		a6 = a3
		a7 = am
		a8 = 3
		goto e
	}
	dK = io
	goto cl
cm:
	m.G0 = w + 16
	dL = cm
	goto w
aS:
	cn = 0
	iC = m.G1
	if iC == 2 {
		goto cp
	}
	W = ba
	P = 3
	dM = cn
	dN = cn
cq:
	iL = m.G1
	if iL == 2 {
		goto cr
	}
	ao = cn
cs:
	iS = m.G1
	if iS == 0 {
		goto ct
	}
	x = dM
	bc = dN
cu:
	iU = m.G1
	if bc != 0 {
		goto cv
	}
	dP = 1
cw:
	if dP != 0 {
		goto cx
	}
	F = W
cy:
	iZ = m.G1
	if iZ != 0 {
		goto cz
	}
	ap = base.B2i32(F == 0)
cA:
	i0 = m.G1
	if i0 == 0 {
		goto cB
	}
cC:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(ao == 1) != 0 {
		goto cD
	}
	cp = F
cE:
	i5 = m.G1
	if i5 == 0 {
		cq = cp
		goto x
	}
	aq = cp
l:
	i6 = m.G1
	if i6 == 0 {
		goto cF
	}
	bd = aq
	be = P
cG:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(ao == 2) != 0 {
		goto cH
	}
cI:
	i9 = m.G1
	if i9 == 0 {
		goto cJ
	}
	bf = bd
cK:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(ao == 3) != 0 {
		goto cL
	}
	dT = bf
cM:
	cq = dT
x:
	jf = m.G1
	if jf == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jp = m.G1
	if jp == 1 {
		h = u
		i = D
		j = ba
		k = v
		l = f
		n = g
		p = I
		o = 11
		goto a
	}
	X = dU
	goto aT
cp:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 16
	iG = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(bb)))
	iI = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	W = iH
	P = iK
	dM = iI
	dN = iJ
	goto cq
f:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bj
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bi
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 16
	dU = 0
	goto y
cr:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ao = iR
	goto cs
ct:
	iT = m.G0
	dO = iT - 16
	m.G0 = dO
	x = dO
	bc = base.B2i32(W&1 == 0)
	goto cu
cv:
	dP = iU
	goto cw
cx:
	iV = m.G1
	dQ = 0
	if base.B2i32(iV == dQ)|base.B2i32(ao == dQ) != 0 {
		goto cO
	}
	co = W
cP:
	iY = m.G1
	if iY == 0 {
		cq = co
		goto x
	}
	F = co
	goto cy
cO:
	m.StepsLeft = b - 1
	iW = Fn2674(m, W, P)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		bg = W
		bh = P
		bi = bc
		bj = 0
		goto f
	}
	co = iW
	goto cP
cz:
	ap = bc
	goto cA
cB:
	if ap != 0 {
		aq = F
		goto l
	}
	if F&2 != 0 {
		aq = F
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if i1&31 != 10 {
		aq = F
		goto l
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	i3 = Fn397(m, F, P)
	a = m.M
	b = m.StepsLeft
	dR = 1
	i4 = m.G1
	if i4 == dR {
		bg = F
		bh = P
		bi = ap
		bj = dR
		goto f
	}
	cp = i3
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = P
	bd = x + 12
	be = x + 8
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn2639(m, bd, be)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		bg = bd
		bh = be
		bi = ap
		bj = 2
		goto f
	}
	goto cI
cJ:
	ja = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bf = jb
	goto cK
cL:
	dS = 1
	m.StepsLeft = b - 1
	jd = Fn5050(m, bf, 43, dS, x)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == dS {
		bg = bf
		bh = be
		bi = ap
		bj = 3
		goto f
	}
	dT = jd
	goto cM
cN:
	m.G0 = x + 16
	dU = cq
	goto y
aU:
	cr = 0
	jr = m.G1
	if jr == 2 {
		goto cQ
	}
	Y = D
	Q = v
	dV = cr
	dW = cr
cR:
	jA = m.G1
	if jA == 2 {
		goto cS
	}
	ar = cr
cT:
	jH = m.G1
	if jH == 0 {
		goto cU
	}
	y = dV
	bm = dW
cV:
	jJ = m.G1
	if bm != 0 {
		goto cW
	}
	dY = 1
cX:
	if dY != 0 {
		goto cY
	}
	G = Y
cZ:
	jO = m.G1
	if jO != 0 {
		goto c0
	}
	as = base.B2i32(G == 0)
c1:
	jP = m.G1
	if jP == 0 {
		goto c2
	}
c3:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(ar == 1) != 0 {
		goto c4
	}
	ct = G
c5:
	jU = m.G1
	if jU == 0 {
		cu = ct
		goto z
	}
	at = ct
m:
	jV = m.G1
	if jV == 0 {
		goto c6
	}
	bn = at
	bo = Q
c7:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(ar == 2) != 0 {
		goto c8
	}
c9:
	jY = m.G1
	if jY == 0 {
		goto da
	}
	bp = bn
db:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(ar == 3) != 0 {
		goto dc
	}
	d2 = bp
dd:
	cu = d2
z:
	j4 = m.G1
	if j4 == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ke = m.G1
	if ke == 1 {
		h = u
		i = D
		j = X
		k = v
		l = f
		n = g
		p = I
		o = 12
		goto a
	}
	bv = d3
	goto aV
cQ:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 16
	jv = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bl)))
	jx = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Y = jw
	Q = jz
	dV = jx
	dW = jy
	goto cR
g:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = bt
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bq
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = bs
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	d3 = 0
	goto A
cS:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	ar = jG
	goto cT
cU:
	jI = m.G0
	dX = jI - 16
	m.G0 = dX
	y = dX
	bm = base.B2i32(Y&1 == 0)
	goto cV
cW:
	dY = jJ
	goto cX
cY:
	jK = m.G1
	dZ = 0
	if base.B2i32(jK == dZ)|base.B2i32(ar == dZ) != 0 {
		goto df
	}
	cs = Y
dg:
	jN = m.G1
	if jN == 0 {
		cu = cs
		goto z
	}
	G = cs
	goto cZ
df:
	m.StepsLeft = b - 1
	jL = Fn2674(m, Y, Q)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		bq = Y
		br = Q
		bs = bm
		bt = 0
		goto g
	}
	cs = jL
	goto dg
c0:
	as = bm
	goto c1
c2:
	if as != 0 {
		at = G
		goto m
	}
	if G&2 != 0 {
		at = G
		goto m
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if jQ&31 != 10 {
		at = G
		goto m
	}
	goto c3
c4:
	m.StepsLeft = b - 1
	jS = Fn397(m, G, Q)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	jT = m.G1
	if jT == d0 {
		bq = G
		br = Q
		bs = as
		bt = d0
		goto g
	}
	ct = jS
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	bn = y + 12
	bo = y + 8
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn2639(m, bn, bo)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		bq = bn
		br = bo
		bs = as
		bt = 2
		goto g
	}
	goto c9
da:
	jZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bp = j0
	goto db
dc:
	d1 = 1
	m.StepsLeft = b - 1
	j2 = Fn5050(m, bp, 43, d1, y)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == d1 {
		bq = bp
		br = bo
		bs = as
		bt = 3
		goto g
	}
	d2 = j2
	goto dd
de:
	m.G0 = y + 16
	d3 = cu
	goto A
aW:
	m.StepsLeft = b - 1
	kg = Fn2669(m, X, bv)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		h = u
		i = bv
		j = X
		k = v
		l = f
		n = g
		p = I
		o = 13
		goto a
	}
	bw = kg
	goto aX
aY:
	m.StepsLeft = b - 1
	kj = Fn2691(m, bw, 5)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		h = u
		i = bw
		j = X
		k = v
		l = f
		n = g
		p = I
		o = 14
		goto a
	}
	cv = kj
	goto aZ
a0:
	cw = 0
	km = m.G1
	if km == 2 {
		goto dh
	}
	Z = u
	R = cv
	d4 = cw
	d5 = cw
di:
	kv = m.G1
	if kv == 2 {
		goto dj
	}
	au = cw
dk:
	kC = m.G1
	if kC == 0 {
		goto dl
	}
	z = d4
	by = d5
dm:
	kE = m.G1
	if by != 0 {
		goto dn
	}
	d7 = 1
do:
	if d7 != 0 {
		goto dp
	}
	H = Z
dq:
	kJ = m.G1
	if kJ != 0 {
		goto dr
	}
	av = base.B2i32(H == 0)
ds:
	kK = m.G1
	if kK == 0 {
		goto dt
	}
du:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(au == 1) != 0 {
		goto dv
	}
	cy = H
dw:
	kP = m.G1
	if kP == 0 {
		cz = cy
		goto B
	}
	aw = cy
n:
	kQ = m.G1
	if kQ == 0 {
		goto dx
	}
	bz = aw
	bA = R
dy:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(au == 2) != 0 {
		goto dz
	}
dA:
	kT = m.G1
	if kT == 0 {
		goto dB
	}
	bB = bz
dC:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(au == 3) != 0 {
		goto dD
	}
	eb = bB
dE:
	cz = eb
B:
	kZ = m.G1
	if kZ == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k9 = m.G1
	if k9 == 1 {
		h = u
		i = cv
		j = X
		k = v
		l = f
		n = g
		p = I
		o = 15
		goto a
	}
	ed = ec
	goto a1
dh:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 16
	kq = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(bx)))
	ks = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Z = kr
	R = ku
	d4 = ks
	d5 = kt
	goto di
h:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = bF
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bE
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 16
	ec = 0
	goto C
dj:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	au = kB
	goto dk
dl:
	kD = m.G0
	d6 = kD - 16
	m.G0 = d6
	z = d6
	by = base.B2i32(Z&1 == 0)
	goto dm
dn:
	d7 = kE
	goto do
dp:
	kF = m.G1
	d8 = 0
	if base.B2i32(kF == d8)|base.B2i32(au == d8) != 0 {
		goto dG
	}
	cx = Z
dH:
	kI = m.G1
	if kI == 0 {
		cz = cx
		goto B
	}
	H = cx
	goto dq
dG:
	m.StepsLeft = b - 1
	kG = Fn2674(m, Z, R)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		bC = Z
		bD = R
		bE = by
		bF = 0
		goto h
	}
	cx = kG
	goto dH
dr:
	av = by
	goto ds
dt:
	if av != 0 {
		aw = H
		goto n
	}
	if H&2 != 0 {
		aw = H
		goto n
	}
	kL = *(*int32)(unsafe.Add(a, uint32(H)))
	if kL&31 != 10 {
		aw = H
		goto n
	}
	goto du
dv:
	m.StepsLeft = b - 1
	kN = Fn397(m, H, R)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	kO = m.G1
	if kO == d9 {
		bC = H
		bD = R
		bE = av
		bF = d9
		goto h
	}
	cy = kN
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = R
	bz = z + 12
	bA = z + 8
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn2639(m, bz, bA)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		bC = bz
		bD = bA
		bE = av
		bF = 2
		goto h
	}
	goto dA
dB:
	kU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bB = kV
	goto dC
dD:
	ea = 1
	m.StepsLeft = b - 1
	kX = Fn5050(m, bB, 43, ea, z)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == ea {
		bC = bB
		bD = bA
		bE = av
		bF = 3
		goto h
	}
	eb = kX
	goto dE
dF:
	m.G0 = z + 16
	ec = cz
	goto C
a2:
	m.G0 = c - -64
	m.StepsLeft = b
	return ax
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c1, c2, c3, c4, c5, x, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, D, aa, K, br, E, bs, s, q, e, c, dg, dh, di, dj, dk int32
	var dl, dm, d, dn, do, bt, ab, y, dp, bu, dq, dr, bv, bw, ac, t int32
	var ds, bx, dt, du, f, dv, by, dw, dx, F, dy, dz, dA, dB, dC, dD int32
	var bz, dE, dF, ad, aP, dG, dH, dI, dJ, dK, dL, dM, dN, bA, dO, dP int32
	var bB, dQ, dR, dS, dT, dU, dV, dW, bC, dX, dY, dZ, bD, bE, d0, G int32
	var d1, d2, aQ, d3, d4, d5, d6, d7, ae, d8, d9, ea, eb, L, af, bF int32
	var bG, ec, ed, ee, ef, eg, eh, ei, aR, ej, ek, bH, O, H, el, em int32
	var bI, en, eo, bJ, ag, ep, bK, eq, er, aS, aT, es, bL, et, eu, bM int32
	var bN, bO, bP, ev, ew, ex, ey, ez, eA, ah, eB, eC, eD, bQ, eE, bR int32
	var eF, aU, eG, ai, eH, eI, eJ, eK, eL, eM, eN, bS, eO, eP, eQ, eR int32
	var eS, eT, eU, bT, eV, eW, bU, aV, bV, bW, eX, bX, eY, eZ, e0, e1 int32
	var aj, e2, bY, e3, e4, bZ, b0, e5, e6, e7, e8, e9, fa, b1, fb, fc int32
	var fd, fe, ff, b2, fg, aW, b3, fh, b4, b5, z, fi, fj, P, fk, b6 int32
	var fl, fm, fn, ak, fo, fp, fq, aX, fr, al, fs, ft, fu, fv, fw, fx int32
	var b7, fy, fz, am, aY, fA, fB, fC, fD, fE, fF, fG, fH, b8, fI, fJ int32
	var b9, fK, fL, fM, fN, fO, fP, fQ, ca, fR, fS, fT, cb, fU, Q, fV int32
	var cc, fW, an, R, fX, fY, fZ, N, f0, f1, cd, ao, f2, f3, f4, ap int32
	var aZ, f5, f6, f7, S, ce, a0, a1, a2, f8, cf, cg, a3, aq, ar, a4 int32
	var ch, f9, as, ga, at, gb, gc, gd, ge, gf, gg, gh, ci, gi, gj, gk int32
	var gl, gm, gn, gp, cj, gq, gr, ck, a5, cl, cm, gs, cn, gt, gu, gv int32
	var gw, au, gx, co, gy, gz, cp, cq, gA, gB, gC, gD, gE, gF, cr, gG int32
	var gH, gI, gJ, gK, cs, gL, av, ct, gM, a6, gN, a7, gO, gP, gQ, gR int32
	var gS, cu, gT, gU, cv, cw, gV, gW, gX, gY, gZ, g0, g1, cx, g2, g3 int32
	var g4, aw, a8, g5, cy, g6, g7, a9, g8, g9, ha, hb, hc, hd, he, cz int32
	var hf, hg, hh, cA, hi, cB, ax, r, I, u, v, hj, hk, ay, hl, hm int32
	var hn, az, ho, ba, hp, hq, hr, hs, ht, bb, hu, hv, hw, aA, bc, cC int32
	var hx, hy, hz, hA, hB, hC, hD, cD, hE, hF, bd, hG, cE, cF, hH, hI int32
	var cG, hJ, hK, hL, hM, hN, hO, hP, be, hQ, hR, hS, cH, hT, B, hU int32
	var hV, hW, J, hX, hY, T, U, hZ, cI, h0, bf, h1, h2, h3, h4, h5 int32
	var aB, h6, h7, h8, h9, aC, bg, bh, bi, ia, ib, ic, id, ie, ig, ih int32
	var ii, cJ, cK, ij, ik, cL, il, im, in, io, ip, iq, ir, aD, is, it int32
	var iu, cM, iv, bj, iw, aE, ix, aF, iy, cN, iz, iA, iB, iC, iD, V int32
	var iE, iF, iG, iH, iI, aG, bk, bl, bm, bn, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, cO, iR, iS, cP, iT, iU, iV, iW, iX, iY, iZ, W, i0, i1 int32
	var i2, cQ, i3, cR, w, cS, i4, bo, X, i5, i6, cT, cU, i7, bp, bq int32
	var i8, i9, ja, jb, jc, jd, je, jf, aH, jg, jh, ji, jj, jk, jl, jm int32
	var jn, cV, jo, jp, cW, jq, jr, js, jt, ju, jv, cX, jw, jx, jy, jz int32
	var jA, cY, jB, cZ, Y, jC, jD, jE, Z, aI, aJ, aK, aL, aM, aN, aO int32
	var jF, c0, jG, jH, g, h, i, j, k, l, n, o, p, jI, jJ, jK int32
	var jL, jM, jN, A, jO, jP, jQ int32
	C = 0
	c1 = m.G1
	if c1 == 2 {
		goto r
	}
	D = l0
	aa = l1
	K = l2
	br = C
	E = C
	bs = C
	s = C
	q = C
	e = C
	c = C
s:
	dg = m.G1
	if dg == 2 {
		goto t
	}
	d = C
u:
	dn = m.G1
	if dn == 0 {
		goto v
	}
	ab = br
	y = bs
w:
	dp = m.G1
	if dp == 0 {
		goto x
	}
	ac = aa
	t = ab
y:
	ds = m.G1
	bx = 0
	if base.B2i32(ds == bx)|base.B2i32(d == bx) != 0 {
		goto z
	}
	f = ac
A:
	dv = m.G1
	if dv == 0 {
		goto B
	}
	F = D
C:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
	G = E
E:
	d1 = m.G1
	if d1 == 0 {
		goto F
	}
G:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	bR = F
I:
	eF = m.G1
	if eF == 0 {
		goto J
	}
	aU = bR
K:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	aW = aU
M:
	if aW != 0 {
		goto N
	}
	b3 = 0
O:
	fh = m.G1
	if fh != 0 {
		goto P
	}
	b4 = b3
Q:
	b5 = aW
	z = b4
R:
	fi = m.G1
	if fi == 0 {
		goto S
	}
	P = b5
T:
	fk = m.G1
	if P != 0 {
		goto U
	}
	b6 = 1
V:
	if b6 != 0 {
		goto W
	}
	al = P
X:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
	Q = al
Z:
	fV = m.G1
	if fV == 0 {
		goto aa
	}
	an = Q
	R = s
ab:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 7) != 0 {
		goto ac
	}
	N = an
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	ap = N
	aZ = t
af:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 8) != 0 {
		goto ag
	}
ah:
	f7 = m.G1
	if f7 == 0 {
		goto ai
	}
	S = ap
	ce = f
	a0 = aZ
	a1 = z
	a2 = R
aj:
	f8 = m.G1
	if f8 == 0 {
		goto ak
	}
	cg = ce
al:
	a3 = S
	aq = cg
	ar = a0
	a4 = a1
	ch = a2
am:
	f9 = m.G1
	if f9 != 0 {
		goto an
	}
	as = 0
ao:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
	av = a3
aq:
	if av != 0 {
		goto ar
	}
	ct = 0
as:
	gM = m.G1
	if gM != 0 {
		goto at
	}
	a6 = ct
au:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	cB = aq
aw:
	ax = av
	r = cB
	I = ar
	u = a6
	v = as
b:
	hj = m.G1
	if hj == 0 {
		goto ax
	}
	ay = ax
ay:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(d == 11) != 0 {
		goto az
	}
	az = ay
aA:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(d == 12) != 0 {
		goto aB
	}
	B = q
aC:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(d == 13) != 0 {
		goto aD
	}
	J = e
aE:
	hX = m.G1
	if hX == 0 {
		goto aF
	}
	T = az
	U = I
aG:
	hZ = m.G1
	if U != 0 {
		goto aH
	}
	cI = 1
aI:
	if cI != 0 {
		goto aJ
	}
	aE = T
aK:
	ix = m.G1
	if ix != 0 {
		goto aL
	}
	aF = y + 12
aM:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 15) != 0 {
		goto aN
	}
	cR = aE
aO:
	w = cR
	cS = aF
aP:
	i4 = m.G1
	if i4 == 0 {
		goto aQ
	}
	bo = cS
	X = c
aR:
	i5 = m.G1
	if i5 == 0 {
		goto aS
	}
	bq = bo
aT:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 16) != 0 {
		goto aU
	}
	cZ = bq
aV:
	Y = cZ
e:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(d == 17) != 0 {
		goto aW
	}
aX:
	jE = m.G1
	if jE == 0 {
		goto aY
	}
	Z = w
	aI = r
	aJ = Y
	aK = u
	aL = v
	aM = B
	aN = J
	aO = X
c:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(d == 18) != 0 {
		goto aZ
	}
a0:
	jH = m.G1
	if jH == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 40
	c5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	da = *(*int32)(unsafe.Add(a, uint32(x)+20))
	db = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+32))
	de = *(*int32)(unsafe.Add(a, uint32(x)+36))
	df = *(*int32)(unsafe.Add(a, uint32(x)+4))
	D = c6
	aa = df
	K = c7
	br = c8
	E = da
	bs = c9
	s = db
	q = dc
	e = dd
	c = de
	goto s
a:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = p
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = o
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 40
	m.StepsLeft = b
	return 0
t:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	d = dm
	goto u
v:
	do = m.G0
	bt = do - 16
	m.G0 = bt
	ab = base.B2i32(D <= 0)
	y = bt
	goto w
x:
	if ab != 0 {
		S = D
		ce = aa
		a0 = ab
		a1 = E
		a2 = s
		goto aj
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D<<2+aa-4)))
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+8)))
	m.StepsLeft = b - 1
	bv = Fn4895(m, dr)
	a = m.M
	b = m.StepsLeft
	bw = base.B2i32(bv == 0)
	if bv == 0 {
		Z = D
		aI = bu
		aJ = bw
		aK = E
		aL = s
		aM = q
		aN = e
		aO = c
		goto c
	}
	ac = bu
	t = bw
	goto y
z:
	m.StepsLeft = b - 1
	dt = Fn1634(m, ac)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = D
		h = ac
		i = t
		j = E
		k = s
		l = q
		n = e
		o = c
		p = 0
		goto a
	}
	f = dt
	goto A
B:
	by = D - 1
	if by != 0 {
		Z = by
		aI = f
		aJ = t
		aK = E
		aL = s
		aM = q
		aN = e
		aO = c
		goto c
	}
	dw = base.B2i32(f == 2)
	if f == 2 {
		a3 = dw
		aq = f
		ar = t
		a4 = E
		ch = s
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, _consts[16]))
	F = dx
	goto C
D:
	dz = m.G1
	if dz == 2 {
		goto a2
	}
	ad = f
	aP = F
a3:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto a4
	}
	bA = 0
a5:
	if base.B2i32(dG == 0)|base.B2i32(bA == 0) != 0 {
		goto a6
	}
	bB = ad
a7:
	dQ = m.G1
	if dQ == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = 1
	d0 = m.G1
	if d0 == bE {
		g = F
		h = f
		i = t
		j = E
		k = s
		l = q
		n = e
		o = c
		p = bE
		goto a
	}
	G = bD
	goto E
a2:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bz)))
	dF = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ad = dE
	aP = dF
	goto a3
a9:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ad
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aP
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	bD = 0
	goto f
a4:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bA = dN
	goto a5
a6:
	m.StepsLeft = b - 1
	dO = Fn1648(m, ad, aP, 2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a9
	}
	bB = dO
	goto a7
a8:
	bD = bB
	goto f
F:
	switch G {
	case 0, 6:
		b5 = F
		z = G
		goto R
	default:
	case 2:
		aU = F
		goto K
	}
	goto G
H:
	aQ = 0
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	L = G
	af = 16788574
	bF = aQ
	bG = aQ
bb:
	ec = m.G1
	if ec == 2 {
		goto bc
	}
	aR = aQ
bd:
	ej = m.G1
	if ej == 0 {
		goto be
	}
	O = bF
	H = bG
bf:
	el = m.G1
	if el == 0 {
		goto bg
	}
	em = m.G1
	bI = 0
	if base.B2i32(em == bI)|base.B2i32(aR == bI) != 0 {
		goto bh
	}
bi:
	eo = m.G1
	if eo != 0 {
		goto bj
	}
	bJ = base.B2i32(L != 2)
bk:
	ag = bJ
g:
	ep = m.G1
	if ep == 0 {
		goto bl
	}
	bK = ag
bm:
	eq = m.G1
	if eq == 0 {
		goto bn
	}
	aS = L
	aT = af
bo:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aR == 1) != 0 {
		goto bp
	}
bq:
	eu = m.G1
	if eu == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eE = m.G1
	if eE == 1 {
		g = F
		h = f
		i = t
		j = G
		k = s
		l = q
		n = e
		o = c
		p = 2
		goto a
	}
	bR = bQ
	goto I
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	L = d8
	af = d9
	bF = eb
	bG = ea
	goto bb
i:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bP
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bM
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bO
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bQ = 0
	goto h
bc:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aR = ei
	goto bd
be:
	ek = m.G0
	bH = ek - 32
	m.G0 = bH
	O = 1
	H = bH
	goto bf
bg:
	switch L {
	case 0:
		goto bs
	default:
	case 6:
		ag = O
		goto g
	}
	bK = O
	goto bm
bs:
	ag = 0
	goto g
bh:
	m.StepsLeft = b - 1
	Fn1029(m, 17119344, H)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bM = L
		bN = af
		bO = O
		bP = 0
		goto i
	}
	goto bi
bj:
	bJ = O
	goto bk
bl:
	m.G0 = H + 32
	bQ = ag
	goto h
bn:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = L
	er = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = er
	aT = H + 16
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn1016(m, aS, 17119344, aT)
	a = m.M
	b = m.StepsLeft
	bL = 1
	et = m.G1
	if et == bL {
		bM = aS
		bN = aT
		bO = bK
		bP = bL
		goto i
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ai = 0
	eH = m.G1
	if eH == 2 {
		goto bt
	}
	bS = ai
bu:
	eO = m.G1
	if eO == 2 {
		goto bv
	}
	bT = ai
bw:
	eV = m.G1
	if eV == 0 {
		goto bx
	}
	aV = bS
	bV = ai
	bW = ai
by:
	eX = m.G1
	if eX == 0 {
		goto bz
	}
	aj = aV
bA:
	e2 = m.G1
	bY = 0
	if base.B2i32(e2 == bY)|base.B2i32(bT == bY) != 0 {
		goto bB
	}
	bZ = aj
bC:
	b0 = bZ
bD:
	e5 = m.G1
	if e5 == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fg = m.G1
	if fg == 1 {
		g = aU
		h = f
		i = t
		j = G
		k = s
		l = q
		n = e
		o = c
		p = 3
		goto a
	}
	aW = b2
	goto M
bt:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bS = eN
	goto bu
bF:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + b1
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = aj
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + b1
	b2 = 0
	goto j
bv:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bT = eU
	goto bw
bx:
	m.StepsLeft = b - 1
	eW = Fn3145(m)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, _consts[17]))
	aV = 0
	bV = bU
	bW = base.B2i32(eW == bU)
	goto by
bz:
	if bW == 0 {
		goto bG
	}
bH:
	e0 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	e1 = Fn6009(m, e0)
	a = m.M
	b = m.StepsLeft
	aj = e1
	goto bA
bG:
	bX = 8
	eY = *(*int32)(unsafe.Add(a, uint32(bV+bX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+bX)))
	if 0 <= eZ {
		b0 = aV
		goto bD
	}
	goto bH
bB:
	m.StepsLeft = b - 1
	e3 = Fn5925(m, aj)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bF
	}
	bZ = e3
	goto bC
bE:
	b2 = b0
	goto j
N:
	b3 = 6
	goto O
P:
	b4 = G
	goto Q
S:
	fj = *(*int32)(unsafe.Add(a, _consts[19]))
	P = fj
	goto T
U:
	b6 = fk
	goto V
W:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 4) != 0 {
		goto bI
	}
	ak = P
bJ:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 5) != 0 {
		goto bK
	}
	aX = ak
bL:
	fr = m.G1
	if fr == 0 {
		goto bM
	}
bN:
	al = aX
	goto X
bI:
	m.StepsLeft = b - 1
	fm = Fn4342(m, 16811254, 5)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = P
		h = f
		i = t
		j = z
		k = s
		l = q
		n = e
		o = c
		p = 4
		goto a
	}
	ak = fm
	goto bJ
bK:
	m.StepsLeft = b - 1
	fp = Fn4347(m, ak)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		g = ak
		h = f
		i = t
		j = z
		k = s
		l = q
		n = e
		o = c
		p = 5
		goto a
	}
	aX = fp
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[19])) = aX
	goto bN
Y:
	ft = m.G1
	if ft == 2 {
		goto bO
	}
	am = f
	aY = al
bP:
	fA = m.G1
	fB = m.G1
	if fB == 2 {
		goto bQ
	}
	b8 = 0
bR:
	if base.B2i32(fA == 0)|base.B2i32(b8 == 0) != 0 {
		goto bS
	}
	b9 = am
bT:
	fK = m.G1
	if fK == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fU = m.G1
	if fU == 1 {
		g = al
		h = f
		i = t
		j = z
		k = s
		l = q
		n = e
		o = c
		p = 6
		goto a
	}
	Q = cb
	goto Z
bO:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 8
	fx = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(b7)))
	fz = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	am = fy
	aY = fz
	goto bP
bV:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = am
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = aY
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	cb = 0
	goto k
bQ:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	b8 = fH
	goto bR
bS:
	m.StepsLeft = b - 1
	fI = Fn1648(m, am, aY, 2)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bV
	}
	b9 = fI
	goto bT
bU:
	cb = b9
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	cc = 0
	fW = base.B2i32(Q == 2)
	if Q == 2 {
		ax = fW
		r = f
		I = t
		u = z
		v = cc
		goto b
	}
	an = y + 8
	R = cc
	goto ab
ac:
	m.StepsLeft = b - 1
	fY = Fn4359(m, an)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		g = an
		h = f
		i = t
		j = z
		k = R
		l = q
		n = e
		o = c
		p = 7
		goto a
	}
	N = fY
	goto ad
ae:
	f1 = *(*int32)(unsafe.Add(a, _consts[20]))
	cd = base.B2i32(f1 != N)
	if cd == 0 {
		goto bW
	}
	ao = *(*int32)(unsafe.Add(a, _consts[21]))
	f2 = base.B2i32(ao == N)
	if ao == N {
		ax = f2
		r = f
		I = ao
		u = z
		v = R
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = f3
	f4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ap = f4
	aZ = ao
	goto af
bW:
	ax = N
	r = f
	I = cd
	u = z
	v = 6
	goto b
ag:
	m.StepsLeft = b - 1
	Fn1016(m, ap, 16921215, y)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		g = ap
		h = f
		i = aZ
		j = z
		k = R
		l = q
		n = e
		o = c
		p = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cf = base.B2i32(S < 0)
	if S < 0 {
		Z = S
		aI = cf
		aJ = a0
		aK = a1
		aL = a2
		aM = q
		aN = e
		aO = c
		goto c
	}
	cg = cf
	goto al
an:
	as = ch
	goto ao
ap:
	at = 0
	gb = m.G1
	if gb == 2 {
		goto bX
	}
	ci = at
bY:
	gi = m.G1
	if gi == 2 {
		goto bZ
	}
	cj = at
b0:
	gq = m.G1
	if gq == 0 {
		goto b1
	}
	a5 = ci
	cl = at
	cm = at
b2:
	gs = m.G1
	if gs == 0 {
		goto b3
	}
	au = a5
b4:
	gx = m.G1
	co = 0
	if base.B2i32(gx == co)|base.B2i32(cj == co) != 0 {
		goto b5
	}
	cp = au
b6:
	cq = cp
b7:
	gA = m.G1
	if gA == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gL = m.G1
	if gL == 1 {
		g = a3
		h = aq
		i = ar
		j = a4
		k = as
		l = q
		n = e
		o = c
		p = 9
		goto a
	}
	av = cs
	goto aq
bX:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	ci = gh
	goto bY
b9:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = 0
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + cr
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = au
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + cr
	cs = 0
	goto l
bZ:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cj = gp
	goto b0
b1:
	m.StepsLeft = b - 1
	gr = Fn3145(m)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, _consts[17]))
	a5 = 0
	cl = ck
	cm = base.B2i32(gr == ck)
	goto b2
b3:
	if cm == 0 {
		goto ca
	}
cb:
	gv = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	gw = Fn6009(m, gv)
	a = m.M
	b = m.StepsLeft
	au = gw
	goto b4
ca:
	cn = 8
	gt = *(*int32)(unsafe.Add(a, uint32(cl+cn)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+cn)))
	if 0 <= gu {
		cq = a5
		goto b7
	}
	goto cb
b5:
	m.StepsLeft = b - 1
	gy = Fn5925(m, au)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		goto b9
	}
	cp = gy
	goto b6
b8:
	cs = cq
	goto l
ar:
	ct = 6
	goto as
at:
	a6 = a4
	goto au
av:
	a7 = 0
	gO = m.G1
	if gO == 2 {
		goto cc
	}
	cv = a7
	cw = a7
cd:
	gV = m.G1
	if gV == 2 {
		goto ce
	}
	cx = a7
cf:
	g2 = m.G1
	if g2 == 0 {
		goto cg
	}
	aw = cv
	a8 = cw
ch:
	g5 = m.G1
	cy = 0
	if base.B2i32(g5 == cy)|base.B2i32(cx == cy) != 0 {
		goto ci
	}
	a9 = aw
cj:
	g8 = m.G1
	if g8 == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hi = m.G1
	if hi == 1 {
		g = av
		h = aq
		i = ar
		j = a6
		k = as
		l = q
		n = e
		o = c
		p = 10
		goto a
	}
	cB = cA
	goto aw
cc:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 8
	gS = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(cu)))
	gU = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = gT
	cw = gU
	goto cd
cl:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aw
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = a8
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 8
	cA = 0
	goto m
ce:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cx = g1
	goto cf
cg:
	g3 = *(*int32)(unsafe.Add(a, _consts[4]))
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = g4
	a8 = g3
	goto ch
ci:
	m.StepsLeft = b - 1
	g6 = Fn1440(m, aw, a8, 8, 48)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		goto cl
	}
	a9 = g6
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = 2
	cA = a9
	goto m
ax:
	hk = *(*int32)(unsafe.Add(a, _consts[16]))
	ay = hk
	goto ay
az:
	m.StepsLeft = b - 1
	hm = Fn1661(m, r, ay, u)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		g = ay
		h = r
		i = I
		j = u
		k = v
		l = q
		n = e
		o = c
		p = 11
		goto a
	}
	az = hm
	goto aA
aB:
	ba = 0
	hp = m.G1
	if hp == 2 {
		goto cm
	}
	aA = 16938476
	bc = ba
	cC = ba
cn:
	hx = m.G1
	if hx == 2 {
		goto co
	}
	cD = ba
cp:
	hE = m.G1
	if hE == 0 {
		goto cq
	}
	bd = cC
cr:
	hG = m.G1
	cE = 0
	if base.B2i32(hG == cE)|base.B2i32(cD == cE) != 0 {
		goto cs
	}
	cG = aA
ct:
	hJ = m.G1
	if hJ == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hT = m.G1
	if hT == 1 {
		g = az
		h = r
		i = I
		j = u
		k = v
		l = q
		n = e
		o = c
		p = 12
		goto a
	}
	B = cH
	goto aC
cm:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 12
	ht = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(bb)))
	hv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	aA = hu
	bc = hv
	cC = hw
	goto cn
cv:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = cF
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aA
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 12
	cH = 0
	goto n
co:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	cD = hD
	goto cp
cq:
	hF = *(*int32)(unsafe.Add(a, _consts[22]))
	bd = hF
	goto cr
cs:
	cF = 0
	m.StepsLeft = b - 1
	hH = Fn4007(m, bd, aA, bc, cF)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		goto cv
	}
	cG = hH
	goto ct
cu:
	cH = cG
	goto n
aD:
	m.StepsLeft = b - 1
	hV = Fn1046(m, K)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		g = az
		h = r
		i = I
		j = u
		k = v
		l = B
		n = e
		o = c
		p = 13
		goto a
	}
	J = hV
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	hY = *(*int32)(unsafe.Add(a, _consts[23]))
	T = hY
	U = base.B2i32(r != 2)
	goto aG
aH:
	cI = hZ
	goto aI
aJ:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(d == 14) != 0 {
		goto cw
	}
	bj = T
cx:
	iw = m.G1
	if iw == 0 {
		w = bj
		cS = U
		goto aP
	}
	aE = bj
	goto aK
cw:
	bf = 0
	h1 = m.G1
	if h1 == 2 {
		goto cy
	}
	aC = K
	bg = T
	bh = bf
	bi = bf
cz:
	ia = m.G1
	ib = m.G1
	if ib == 2 {
		goto cA
	}
	cJ = bf
cB:
	if base.B2i32(ia == 0)|base.B2i32(cJ == 0) != 0 {
		goto cC
	}
	cL = aC
cD:
	il = m.G1
	if il == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iv = m.G1
	if iv == 1 {
		g = T
		h = r
		i = U
		j = u
		k = v
		l = B
		n = J
		o = c
		p = 14
		goto a
	}
	bj = cM
	goto cx
cy:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 16
	h5 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	h7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = h6
	bg = h7
	bh = h8
	bi = h9
	goto cz
cF:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = cK
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bi
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 16
	cM = 0
	goto o
cA:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	cJ = ii
	goto cB
cC:
	cK = 0
	m.StepsLeft = b - 1
	ij = Fn4928(m, aC, bg, bh, bi, 10, cK)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cF
	}
	cL = ij
	goto cD
cE:
	cM = cL
	goto o
aL:
	aF = U
	goto aM
aN:
	cN = 1
	iz = m.G1
	if iz == 2 {
		goto cG
	}
	aG = K
	bk = aE
	bl = cN
	bm = aF
	bn = cN
cH:
	iJ = m.G1
	iK = m.G1
	if iK == 2 {
		goto cI
	}
	cO = 0
cJ:
	if base.B2i32(iJ == 0)|base.B2i32(cO == 0) != 0 {
		goto cK
	}
	cP = aG
cL:
	iT = m.G1
	if iT == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i3 = m.G1
	if i3 == 1 {
		g = aE
		h = r
		i = aF
		j = u
		k = v
		l = B
		n = J
		o = c
		p = 15
		goto a
	}
	cR = cQ
	goto aO
cG:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 20
	iD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(V)))
	iF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aG = iE
	bk = iF
	bl = iG
	bm = iH
	bn = iI
	goto cH
cN:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bn
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 20
	cQ = 0
	goto p
cI:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	cO = iQ
	goto cJ
cK:
	m.StepsLeft = b - 1
	iR = Fn4928(m, aG, bk, bl, bm, 10, bn)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto cN
	}
	cP = iR
	goto cL
cM:
	cQ = cP
	goto p
aQ:
	bo = 2
	X = base.B2i32(w == 10)
	goto aR
aS:
	if X != 0 {
		Y = bo
		goto e
	}
	i6 = base.B2i32(w == 0)
	if w == 0 {
		bp = i6
		goto d
	}
	cT = w & 3
	if cT != 0 {
		bp = cT
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	i7 = base.B2i32(cU&31 != 5)
	if cU&31 != 5 {
		bp = i7
		goto d
	}
	Y = w
	goto e
d:
	bq = bp
	goto aT
aU:
	i9 = m.G1
	if i9 == 2 {
		goto cO
	}
	aH = w
cP:
	jg = m.G1
	jh = m.G1
	if jh == 2 {
		goto cQ
	}
	cV = 0
cR:
	if base.B2i32(jg == 0)|base.B2i32(cV == 0) != 0 {
		goto cS
	}
	cW = aH
cT:
	jq = m.G1
	if jq == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jB = m.G1
	if jB == 1 {
		g = w
		h = r
		i = bq
		j = u
		k = v
		l = B
		n = J
		o = X
		p = 16
		goto a
	}
	cZ = cY
	goto aV
cO:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	aH = jf
	goto cP
cV:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = 0
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + cX
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = aH
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + cX
	cY = 0
	goto q
cQ:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	cV = jn
	goto cR
cS:
	m.StepsLeft = b - 1
	jo = Fn2847(m, aH, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		goto cV
	}
	cW = jo
	goto cT
cU:
	cY = cW
	goto q
aW:
	m.StepsLeft = b - 1
	Fn1129(m, K, Y, J, B, r, u, v)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		g = w
		h = r
		i = Y
		j = u
		k = v
		l = B
		n = J
		o = X
		p = 17
		goto a
	}
	goto aX
aY:
	m.G0 = y + 16
	m.StepsLeft = b
	return B
aZ:
	c0 = 0
	m.StepsLeft = b - 1
	Fn4903(m, Z, c0, c0)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		g = Z
		h = aI
		i = aJ
		j = aK
		k = aL
		l = aM
		n = aN
		o = aO
		p = 18
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cV, cW, cX, cY, cZ, z, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c, A, i, bM, bN, bO, ad, ae, af, c9, da, db, dc, dd, de, df int32
	var f, dg, dh, bP, bQ, Q, bR, R, bS, bT, a9, di, ba, G, g, dj int32
	var bU, dk, H, bV, dl, L, S, bW, dm, ag, I, T, ah, dn, bX, bY int32
	var do, dp, N, ai, bZ, dq, bb, bc, U, b0, dr, V, aj, ak, al, am int32
	var an, ds, b1, dt, du, dv, dw, dx, b2, dy, dz, ao, bd, dA, dB, dC int32
	var dD, dE, dF, dG, dH, b3, be, b4, dI, dJ, b5, dK, dL, dM, dN, dO int32
	var dP, dQ, b6, dR, dS, dT, b7, dU, bf, dV, W, ap, aq, ar, as, at int32
	var au, dW, bg, dX, dY, X, av, aw, ax, ay, az, aA, dZ, b8, d0, d1 int32
	var bh, bi, bj, aB, bk, bl, aC, d2, b9, ca, cb, bm, u, e, aD, v int32
	var w, d3, d4, d5, Y, aE, d6, d7, d8, d9, cc, C, ea, y, eb, ec int32
	var ed, aF, ee, ef, eg, cd, ce, eh, J, ei, bn, aG, bo, ej, ek, O int32
	var P, x, d, s, h, t, el, bp, Z, em, aH, en, eo, ep, eq, cf int32
	var aI, er, es, cg, et, ch, aa, eu, bq, ev, ew, ex, ey, ez, ci, eA int32
	var eB, br, cj, eC, aJ, eD, eE, eF, eG, eH, eI, eJ, eK, ck, eL, eM int32
	var bs, eN, cl, eO, eP, bt, eQ, eR, eS, eT, eU, eV, cm, eW, eX, eY int32
	var cn, eZ, aK, e0, bu, e1, e2, e3, e4, e5, aL, e6, e7, e8, e9, bv int32
	var aM, bw, co, fa, fb, fc, fd, fe, ff, fg, bx, fh, fi, aN, fj, fk int32
	var aO, fl, cp, cq, fm, fn, ab, fo, fp, fq, by, bz, fr, fs, cr, ft int32
	var cs, fu, ct, cu, cv, cw, fv, fw, fx, fy, fz, fA, aP, fB, fC, fD int32
	var cx, fE, D, fF, aQ, fG, aR, fH, bA, fI, fJ, fK, fL, fM, cy, fN int32
	var fO, aS, cz, fP, fQ, fR, fS, fT, fU, fV, cA, fW, cB, K, cC, fX int32
	var fY, fZ, cD, f0, f1, bB, f2, cE, f3, f4, f5, f6, f7, f8, f9, cF int32
	var ga, gb, gc, cG, gd, ac, ge, aT, gf, aU, gg, gh, gi, bC, gj, gk int32
	var gl, gm, aV, aW, gn, aX, gp, gq, gr, gs, gt, gu, cH, gv, gw, aY int32
	var bD, gx, gy, gz, gA, gB, gC, gD, gE, cI, cJ, gF, gG, cK, gH, gI int32
	var gJ, gK, gL, gM, gN, cL, gO, gP, gQ, cM, gR, cN, gS, gT, aZ, gU int32
	var bE, gV, gW, gX, gY, gZ, bF, g0, g1, g2, E, bG, a0, g3, g4, g5 int32
	var g6, g7, g8, g9, a1, ha, bH, hb, bI, cO, cP, cQ, hc, hd, cR, he int32
	var hf, cS, hg, hh, hi, hj, hk, bJ, hl, hm, hn, ho, hp, hq, bK, hr int32
	var hs, ht, cT, hu, cU, hv, a2, a3, a4, a5, a6, a7, a8, hw, hx, bL int32
	var hy, hz, hA, j, k, l, n, o, p, q, r, hB, hC, hD, hE, hF int32
	var hG, B, hH, hI, hJ int32
	_, _ = gh, gl
	F = 0
	cV = m.G1
	if cV == 2 {
		goto u
	}
	c = l0
	A = l1
	i = l2
	bM = F
	bN = F
	bO = F
	ad = F
	ae = F
	af = F
v:
	c9 = m.G1
	if c9 == 2 {
		goto w
	}
	f = F
x:
	dg = m.G1
	if dg == 0 {
		goto y
	}
	ba = bM
	G = bN
	g = bO
z:
	dj = m.G1
	if dj == 0 {
		goto A
	}
	V = c
	aj = A
	ak = ba
	al = ad
	am = ae
	an = af
B:
	ds = m.G1
	b1 = 0
	if base.B2i32(ds == b1)|base.B2i32(f == b1) != 0 {
		goto C
	}
	bf = G
D:
	dV = m.G1
	if dV == 0 {
		O = V
		P = aj
		x = ak
		d = bf
		s = al
		h = am
		t = an
		goto b
	}
	W = V
	ap = aj
	aq = ak
	ar = bf
	as = al
	at = am
	au = an
h:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	dY = m.G1
	if dY == 0 {
		goto G
	}
	X = W
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
i:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	d1 = m.G1
	if d1 == 0 {
		goto J
	}
	bh = X
	bi = av
	bj = aw
	aB = ax
	bk = ay
	bl = az
	aC = aA
j:
	d2 = m.G1
	if d2 == 0 {
		goto K
	}
	b9 = bj
	ca = aB
L:
	cb = bh
	bm = bi
	u = b9
	e = ca
	aD = bk
	v = bl
	w = aC
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
	Y = cb
	aE = bm
O:
	d6 = m.G1
	if d6|aE != 0 {
		goto P
	}
	C = e >> 1
Q:
	ea = m.G1
	if ea != 0 {
		goto R
	}
	y = g + 24
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	aF = Y
U:
	ee = m.G1
	if ee == 0 {
		goto V
	}
	aG = aF
	bo = C
W:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	O = aG
	P = bo
	x = u
	d = e
	s = y
	h = v
	t = w
b:
	el = m.G1
	if el == 0 {
		goto Z
	}
	bp = O
	Z = P
aa:
	em = m.G1
	if em == 0 {
		goto ab
	}
	aH = bp
ac:
	en = m.G1
	if en|aH != 0 {
		goto ad
	}
	aI = d >> 1
ae:
	er = m.G1
	if er == 0 {
		goto af
	}
	ch = aI
ag:
	aa = ch
ah:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
	aK = Z
aj:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	D = aa
al:
	fF = m.G1
	if fF != 0 {
		goto am
	}
	aQ = base.B2i32(x == 2)
an:
	fG = m.G1
	if fG == 0 {
		goto ao
	}
	aR = aQ
ap:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
	ac = aR
ar:
	ge = m.G1
	if ge != 0 {
		goto as
	}
	aT = base.B2i32(h == 2)
at:
	gf = m.G1
	if gf == 0 {
		goto au
	}
	aU = aT
av:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	bC = aU
ay:
	gj = m.G1
	if gj == 0 {
		goto az
	}
aA:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 11) != 0 {
		goto aB
	}
aC:
	aV = ac
	aW = bC
aD:
	gn = m.G1
	if gn == 0 {
		goto aE
	}
	aX = D
aF:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 12) != 0 {
		goto aG
	}
	cN = aX
aH:
	gS = m.G1
	if gS == 0 {
		goto aI
	}
	aZ = cN
aJ:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	cU = aZ
aL:
	hv = m.G1
	if hv == 0 {
		goto aM
	}
	a2 = cU
	a3 = aV
	a4 = aW
	a5 = d
	a6 = s
	a7 = h
	a8 = t
e:
	hw = m.G1
	if hw == 0 {
		goto aN
	}
	bL = a2
aO:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 14) != 0 {
		goto aP
	}
aQ:
	hA = m.G1
	if hA == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 36
	cZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = c0
	A = c8
	i = c1
	bM = c2
	bN = c3
	bO = c4
	ad = c5
	ae = c6
	af = c7
	goto v
a:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = r
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 36
	m.StepsLeft = b
	return 0
w:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	f = df
	goto x
y:
	dh = m.G0
	bP = dh - 32
	m.G0 = bP
	if i == 0 {
		goto k
	}
	if i&3 != 0 {
		goto k
	}
	Q = i + 4
c:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bR != 0 {
		goto aS
	}
aT:
	a9 = 0
aU:
	di = *(*int32)(unsafe.Add(a, _consts[24]))
	ba = base.B2i32(a9 != di)
	G = a9
	g = bP
	goto z
k:
	switch i {
	case 0:
		Q = 17863916
		goto c
	default:
	case 2:
		goto aV
	case 6:
		goto aW
	}
	if i&1 != 0 {
		goto aX
	}
	bQ = 17865128
aY:
	Q = bQ
	goto c
aW:
	Q = 17863912
	goto c
aV:
	Q = 17863908
	goto c
aX:
	bQ = 17863836
	goto aY
aS:
	R = bR
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.B2i32(R&3 == 0)&base.B2i32(bS&8223 == 8194) != 0 {
		goto a0
	}
	if bS&31 != 28 {
		a9 = R
		goto aU
	}
a0:
	bT = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if bT != 0 {
		R = bT
		goto aZ
	}
	goto aT
A:
	if ba == 0 {
		goto a1
	}
	do = base.B2i32(c < 0)
	if c < 0 {
		X = c
		av = A
		aw = do
		ax = G
		ay = ad
		az = ae
		aA = af
		goto i
	}
	if c == 0 {
		goto a2
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	N = 1
	ai = dp
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	if uint32(c) <= uint32(N) {
		goto a4
	}
	bZ = N << 2
	dq = *(*int32)(unsafe.Add(a, uint32(bZ+A)))
	bb = bZ
	bc = dq
	U = N + 1
a5:
	b0 = base.B2i32(c != U)
	if c != U {
		X = c
		av = b0
		aw = ai
		ax = G
		ay = bb
		az = bc
		aA = U
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, _consts[25]))
	V = dr
	aj = b0
	ak = ai
	al = bb
	am = bc
	an = U
	goto B
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	bU = 1
	dk = base.B2i32(c <= 0)
	if c <= 0 {
		W = c
		ap = A
		aq = bU
		ar = dk
		as = ad
		at = ae
		au = af
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = H
	bV = 2
	if c != 1 {
		goto a6
	}
	L = bU
	S = bV
a7:
	if uint32(c) <= uint32(L) {
		goto a8
	}
	bW = L << 2
	dm = *(*int32)(unsafe.Add(a, uint32(bW+A)))
	ag = bW
	I = L + 1
	T = dm
a9:
	ah = base.B2i32(c != I)
	if c != I {
		W = c
		ap = ah
		aq = ag
		ar = H
		as = I
		at = T
		au = S
		goto h
	}
	dn = base.B2i32(c != 1)
	if c != 1 {
		bh = dn
		bi = ah
		bj = ag
		aB = H
		bk = I
		bl = T
		aC = S
		goto j
	}
	bX = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		bh = bX
		bi = ah
		bj = ag
		aB = H
		bk = I
		bl = T
		aC = S
		goto j
	}
	bY = 2
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bY
	cb = bX
	bm = ah
	u = bY
	e = H
	aD = I
	v = T
	w = S
	goto M
a6:
	dl = *(*int32)(unsafe.Add(a, uint32(A+4)))
	L = 2
	S = dl
	goto a7
a8:
	ag = L
	I = L
	T = bV
	goto a9
a2:
	N = 0
	ai = 2
	goto a3
a4:
	bb = N
	bc = 2
	U = N
	goto a5
C:
	dt = m.G1
	if dt == 2 {
		goto ba
	}
	ao = G
	bd = V
bb:
	dA = m.G1
	dB = m.G1
	if dB == 2 {
		goto bc
	}
	b3 = 0
bd:
	if base.B2i32(dA == 0)|base.B2i32(b3 == 0) != 0 {
		goto be
	}
	b5 = ao
bf:
	dK = m.G1
	if dK == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dU = m.G1
	if dU == 1 {
		j = V
		k = aj
		l = ak
		n = G
		o = al
		p = am
		q = an
		r = 0
		goto a
	}
	bf = b7
	goto D
ba:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(b2)))
	dz = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ao = dy
	bd = dz
	goto bb
bh:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = be
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ao
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = bd
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	b7 = 0
	goto l
bc:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	b3 = dH
	goto bd
be:
	be = 0
	b4 = 1
	m.StepsLeft = b - 1
	dI = Fn4841(m, ao, bd, be, b4, be)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == b4 {
		goto bh
	}
	b5 = dI
	goto bf
bg:
	b7 = b5
	goto l
E:
	bg = 1
	m.StepsLeft = b - 1
	Fn4903(m, W, bg, 3)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bg {
		j = W
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = bg
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b8 = 2
	m.StepsLeft = b - 1
	Fn4903(m, X, 0, b8)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = X
		k = av
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = b8
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b9 = aB
	ca = aC
	goto L
N:
	d4 = base.B2i32(e == 2)
	if e == 2 {
		O = d4
		P = bm
		x = u
		d = e
		s = aD
		h = v
		t = w
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[26]))
	Y = d5
	aE = base.B2i32(e&1 == 0)
	goto O
P:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto bi
	}
	cc = aE
bj:
	C = cc
	goto Q
bi:
	m.StepsLeft = b - 1
	d8 = Fn2657(m, e)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		j = Y
		k = aE
		l = u
		n = e
		o = aD
		p = v
		q = w
		r = 3
		goto a
	}
	cc = d8
	goto bj
R:
	y = aD
	goto S
T:
	m.StepsLeft = b - 1
	ec = Fn3944(m, Y, C, y)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = Y
		k = C
		l = u
		n = e
		o = y
		p = v
		q = w
		r = 4
		goto a
	}
	aF = ec
	goto U
V:
	ef = base.B2i32(aF == 0)
	if aF == 0 {
		O = ef
		P = C
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	eg = base.B2i32(i == 0)
	if i == 0 {
		a2 = eg
		a3 = C
		a4 = u
		a5 = e
		a6 = y
		a7 = v
		a8 = w
		goto e
	}
	cd = i & 3
	if cd != 0 {
		a2 = cd
		a3 = C
		a4 = u
		a5 = e
		a6 = y
		a7 = v
		a8 = w
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	eh = base.B2i32(ce&31 != 1)
	if ce&31 != 1 {
		a2 = eh
		a3 = C
		a4 = u
		a5 = e
		a6 = y
		a7 = v
		a8 = w
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = J
	ei = base.B2i32(J == 0)
	if J == 0 {
		O = J
		P = ei
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	bn = J & 3
	if bn != 0 {
		O = J
		P = bn
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	aG = J
	bo = bn
	goto W
X:
	m.StepsLeft = b - 1
	Fn1499(m, i, aG)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		j = aG
		k = bo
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
	bp = 16807505
	Z = base.B2i32(d == 2)
	goto aa
ab:
	if Z != 0 {
		aa = bp
		goto ah
	}
	aH = base.B2i32(d&1 == 0)
	goto ac
ad:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 6) != 0 {
		goto bk
	}
	cf = aH
bl:
	aI = cf
	goto ae
bk:
	m.StepsLeft = b - 1
	ep = Fn2657(m, d)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = aH
		k = Z
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 6
		goto a
	}
	cf = ep
	goto bl
af:
	es = *(*int32)(unsafe.Add(a, _consts[27]))
	if es != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 17882212
bm:
	if uint32(aI) <= 76 {
		goto bn
	}
	cg = 0
bo:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[28]))))
	ch = et + 17809408
	goto ag
bn:
	cg = aI
	goto bo
ai:
	bq = 0
	ev = m.G1
	if ev == 2 {
		goto bp
	}
	br = bq
	cj = bq
bq:
	eC = m.G1
	if eC != 0 {
		goto br
	}
	aJ = 0
bs:
	eD = m.G1
	eE = m.G1
	if eE == 2 {
		goto bt
	}
	ck = bq
bu:
	if base.B2i32(eD == 0)|base.B2i32(ck == 0) != 0 {
		goto bv
	}
	bs = br
bw:
	eN = m.G1
	if eN == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eZ = m.G1
	if eZ == 1 {
		j = aa
		k = Z
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 7
		goto a
	}
	aK = cn
	goto aj
by:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = br
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = aJ
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	cn = 0
	goto m
bp:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(ci)))
	eB = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	br = eA
	cj = eB
	goto bq
br:
	aJ = cj
	goto bs
bt:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ck = eK
	goto bu
bv:
	m.StepsLeft = b - 1
	eL = Fn642(m)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto by
	}
	bs = eL
	goto bw
bx:
	if bs < 0 {
		bt = aJ
		goto n
	}
	cl = bs & 16777215
	eO = *(*int32)(unsafe.Add(a, _consts[12]))
	if eO <= cl {
		bt = aJ
		goto n
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cl*12)+uint32(_consts[13])))
	bt = eP
n:
	cn = bt
	goto m
ak:
	bu = 0
	e1 = m.G1
	if e1 == 2 {
		goto bz
	}
	bv = aa
	aM = aK
	bw = bu
	co = bu
bA:
	fa = m.G1
	if fa == 2 {
		goto bB
	}
	bx = bu
bC:
	fh = m.G1
	if fh == 0 {
		goto bD
	}
	aN = co
bE:
	fj = m.G1
	if fj == 0 {
		goto bF
	}
	aO = bv
bG:
	fl = m.G1
	cp = 0
	if base.B2i32(fl == cp)|base.B2i32(bx == cp) != 0 {
		goto bH
	}
bI:
	fn = m.G1
	if fn == 0 {
		goto bJ
	}
	ab = aO
bK:
	fo = m.G1
	if fo == 0 {
		goto bL
	}
	by = bw
	bz = aN
bM:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bx == 1) != 0 {
		goto bN
	}
	cs = ab
bO:
	fu = m.G1
	if fu == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fE = m.G1
	if fE == 1 {
		j = aa
		k = aK
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 8
		goto a
	}
	D = cx
	goto al
bz:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 16
	e5 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bv = e6
	aM = e7
	bw = e9
	co = e8
	goto bA
p:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cw
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ct
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cu
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 16
	cx = 0
	goto o
bB:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bx = fg
	goto bC
bD:
	fi = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aN = base.B2i32(fi == 1)
	goto bE
bF:
	if aN != 0 {
		ab = bv
		goto bK
	}
	fk = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = fk
	goto bG
bH:
	cq = 0
	m.StepsLeft = b - 1
	Fn1016(m, aO, 16820950, cq)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		ct = aO
		cu = bw
		cv = aN
		cw = cq
		goto p
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fp = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	fq = Fn6046(m, ab)
	a = m.M
	b = m.StepsLeft
	by = fq
	bz = fp
	goto bM
bN:
	m.StepsLeft = b - 1
	fs = Fn3998(m, bz, ab, by, aM)
	a = m.M
	b = m.StepsLeft
	cr = 1
	ft = m.G1
	if ft == cr {
		ct = ab
		cu = by
		cv = bz
		cw = cr
		goto p
	}
	cs = fs
	goto bO
bP:
	cx = cs
	goto o
am:
	aQ = aK
	goto an
ao:
	if aQ != 0 {
		aV = aQ
		aW = x
		goto aD
	}
	aR = g + 28
	goto ap
aq:
	bA = 0
	fI = m.G1
	if fI == 2 {
		goto bQ
	}
	aS = aR
	cz = bA
bR:
	fP = m.G1
	if fP == 2 {
		goto bS
	}
	cA = bA
bT:
	fW = m.G1
	if fW == 0 {
		goto bU
	}
	K = cz
	cC = bA
bV:
	fX = m.G1
	if fX == 0 {
		goto bW
	}
bX:
	fZ = m.G1
	cD = 0
	if base.B2i32(fZ == cD)|base.B2i32(cA == cD) != 0 {
		goto bY
	}
	bB = K
bZ:
	f2 = m.G1
	if f2 == 0 {
		goto b0
	}
b1:
	cE = bB
b2:
	f3 = m.G1
	if f3 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gd = m.G1
	if gd == 1 {
		j = D
		k = aR
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 9
		goto a
	}
	ac = cG
	goto ar
bQ:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(cy)))
	fO = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aS = fN
	cz = fO
	goto bR
b4:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aS
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = K
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	cG = 0
	goto q
bS:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cA = fV
	goto bT
bU:
	cB = *(*int32)(unsafe.Add(a, uint32(aS)))
	K = cB
	cC = base.B2i32(cB == 0)
	goto bV
bW:
	if cC != 0 {
		goto r
	}
	if K&3 != 0 {
		goto r
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if fY&31 == 5 {
		cE = K
		goto b2
	}
r:
	goto bX
bY:
	m.StepsLeft = b - 1
	f0 = Fn2845(m, K, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto b4
	}
	bB = f0
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bB
	goto b1
b3:
	cG = cE
	goto q
as:
	aT = x
	goto at
au:
	if aT != 0 {
		bC = aT
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	aU = g + 16
	goto av
aw:
	m.StepsLeft = b - 1
	gh = Fn3921(m, D, 16922506, aU)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		j = D
		k = ac
		l = aU
		n = d
		o = s
		p = h
		q = t
		r = 10
		goto a
	}
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	goto aA
aB:
	m.StepsLeft = b - 1
	gl = Fn3921(m, D, 16923451, g)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		j = D
		k = ac
		l = bC
		n = d
		o = s
		p = h
		q = t
		r = 11
		goto a
	}
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	aX = g + 28
	goto aF
aG:
	gq = m.G1
	if gq == 2 {
		goto b5
	}
	aY = 1
	bD = aX
b6:
	gx = m.G1
	gy = m.G1
	if gy == 2 {
		goto b7
	}
	cI = 0
b8:
	if base.B2i32(gx == 0)|base.B2i32(cI == 0) != 0 {
		goto b9
	}
	cK = aY
ca:
	gH = m.G1
	if gH == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gR = m.G1
	if gR == 1 {
		j = aX
		k = aV
		l = aW
		n = d
		o = s
		p = h
		q = t
		r = 12
		goto a
	}
	cN = cM
	goto aH
b5:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 8
	gu = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(cH)))
	gw = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	aY = gv
	bD = gw
	goto b6
cc:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cJ
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aY
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bD
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	cM = 0
	goto s
b7:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cI = gE
	goto b8
b9:
	cJ = 0
	m.StepsLeft = b - 1
	gF = Fn5036(m, aY, bD, cJ)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto cc
	}
	cK = gF
	goto ca
cb:
	cM = cK
	goto s
aI:
	gT = *(*int32)(unsafe.Add(a, _consts[29]))
	aZ = gT
	goto aJ
aK:
	bE = 0
	gV = m.G1
	if gV == 2 {
		goto cd
	}
	E = i
	bG = aZ
	a0 = d
ce:
	g3 = m.G1
	if g3 == 2 {
		goto cf
	}
	a1 = bE
cg:
	ha = m.G1
	if ha != 0 {
		goto ch
	}
	bH = base.B2i32(E == 0)
ci:
	hb = m.G1
	if hb == 0 {
		goto cj
	}
	cP = bH
	cQ = bE
ck:
	hc = m.G1
	if hc == 0 {
		goto cl
	}
cm:
	hd = m.G1
	cR = 0
	if base.B2i32(hd == cR)|base.B2i32(a1 == cR) != 0 {
		goto cn
	}
f:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(a1 == 1) != 0 {
		goto co
	}
cp:
	hh = m.G1
	if hh == 0 {
		goto cq
	}
d:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(a1 == 2) != 0 {
		goto cr
	}
cs:
	hk = m.G1
	if hk == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hu = m.G1
	if hu == 1 {
		j = aZ
		k = aV
		l = aW
		n = d
		o = s
		p = h
		q = t
		r = 13
		goto a
	}
	cU = cT
	goto aL
cd:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 12
	gZ = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	E = g0
	bG = g1
	a0 = g2
	goto ce
g:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = bJ
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = E
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = a0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	cT = 0
	goto t
cf:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	a1 = g9
	goto cg
ch:
	bH = bE
	goto ci
cj:
	if bH != 0 {
		goto d
	}
	if E&3 != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	cO = bI & 31
	if cO == 27 {
		goto d
	}
	if bI&2048 != 0 {
		goto d
	}
	cP = bI
	cQ = base.B2i32(cO != 5)
	goto ck
cl:
	if cQ != 0 {
		goto f
	}
	if cP&49152 == 0 {
		goto f
	}
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn4019(m, E)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		bJ = 0
		goto g
	}
	goto f
co:
	m.StepsLeft = b - 1
	Fn4817(m, E, bG, a0)
	a = m.M
	b = m.StepsLeft
	cS = 1
	hg = m.G1
	if hg == cS {
		bJ = cS
		goto g
	}
	goto cp
cq:
	cT = a0
	goto t
cr:
	m.StepsLeft = b - 1
	Fn1119(m, E)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		bJ = 2
		goto g
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.G0 = g + 32
	m.StepsLeft = b
	return i
aN:
	hx = *(*int32)(unsafe.Add(a, _consts[30]))
	bL = hx
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1016(m, bL, 16840871, 0)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		j = bL
		k = a3
		l = a4
		n = a5
		o = a6
		p = a7
		q = a8
		r = 14
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, dj, dk, dl, dm, dn, D, do, dp, dq, dr, ds, bD, f, bE, R int32
	var h, dt, du, dv, dw, dx, dy, dz, g, dA, dB, bF, d, aG, dC, bG int32
	var dD, dE, S, dF, bH, aH, aI, dG, bI, dH, dI, x, dJ, bJ, bK, E int32
	var T, dK, aJ, dL, dM, dN, dO, dP, F, dQ, dR, dS, dT, dU, U, aK int32
	var aL, aM, aN, dV, dW, dX, dY, dZ, d0, d1, d2, bL, bM, d3, d4, bN int32
	var d5, d6, d7, d8, d9, ea, eb, G, ec, ed, ee, bO, bP, ef, aO, eg int32
	var V, eh, aP, ei, ej, ek, el, em, bQ, en, eo, W, bR, ep, eq, er int32
	var es, et, eu, ev, bS, ew, bT, s, bU, ex, ey, ez, bV, eA, eB, aQ int32
	var eC, bW, eD, eE, eF, eG, eH, eI, eJ, bX, eK, eL, eM, bY, eN, bZ int32
	var eO, eP, b0, X, Y, Z, eQ, eR, eS, aR, eT, aa, eU, ab, eV, eW int32
	var eX, eY, eZ, aS, e0, e1, e2, H, b1, b2, e3, e4, e5, e6, e7, e8 int32
	var e9, I, fa, fb, b3, b4, t, b5, J, fc, fd, fe, b6, ff, fg, aT int32
	var fh, ac, fi, K, fj, fk, b7, fl, ad, fm, b8, fn, ae, fo, fp, fq int32
	var aU, fr, aV, fs, ft, fu, af, ag, ah, fv, fw, fx, fy, fz, fA, aW int32
	var fB, fC, fD, b9, fE, u, fF, ca, fG, ai, L, fH, cb, fI, fJ, fK int32
	var fL, fM, cc, fN, fO, aj, cd, fP, ak, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, ce, fY, fZ, aX, f0, cf, f1, f2, aY, f3, f4, f5, f6, f7, f8 int32
	var cg, f9, ga, gb, ch, gc, al, gd, ge, gf, gg, gh, gi, i, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, ci, cj, aZ, a0, a1, c, ck, y, am int32
	var gt, gu, gv, gw, gx, gy, gz, a2, gA, gB, gC, an, gD, ao, gE, cl int32
	var ap, gF, a3, z, cm, cn, co, cp, a4, cq, cr, cs, a5, ct, cu, gG int32
	var N, cv, a6, cw, aq, a7, r, gH, cx, cy, j, a8, ar, as, cz, gI int32
	var gJ, at, gK, A, cA, gL, au, a9, gM, gN, cB, gO, gP, ba, gQ, cC int32
	var bb, bc, bd, cD, O, gR, cE, cF, cG, be, B, bf, bg, gS, gT, cH int32
	var bh, cI, gU, cJ, cK, bi, bj, bk, bl, bm, P, gV, cL, bn, cM, cN int32
	var cO, cP, C, v, bo, cQ, gW, bp, cR, cS, av, gX, gY, cT, gZ, bq int32
	var g0, cU, g1, w, g2, br, cV, aw, cW, cX, cY, cZ, c0, c1, c2, g3 int32
	var g4, g5, g6, g7, g8, k, g9, ha, hb, c3, hc, ax, hd, c4, ay, az int32
	var he, c5, hf, aA, hg, hh, hi, hj, hk, bs, hl, hm, hn, aB, bt, c6 int32
	var ho, hp, hq, hr, hs, ht, hu, c7, hv, hw, bu, hx, c8, c9, hy, hz int32
	var da, hA, hB, hC, hD, hE, hF, hG, bv, hH, hI, hJ, db, hK, bw, hL int32
	var aC, hM, hN, bx, by, hO, hP, hQ, hR, hS, hT, bz, hU, hV, hW, aD int32
	var bA, aE, hX, hY, hZ, h0, h1, h2, h3, bB, h4, dc, h5, h6, aF, h7 int32
	var dd, h8, h9, de, df, ia, ib, ic, id, ie, ig, bC, ih, ii, ij, dg int32
	var ik, dh, di, il, l, n, o, p, q, im, in, io, ip, iq, ir, Q int32
	var is, it, iu int32
	e = 0
	dj = m.G1
	if dj == 2 {
		goto u
	}
	bD = l0
	f = l1
	bE = e
	R = e
	h = e
v:
	dt = m.G1
	if dt == 2 {
		goto w
	}
	g = e
x:
	dA = m.G1
	if dA == 0 {
		goto y
	}
	d = bD
	aG = bE
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	S = aG
B:
	dF = m.G1
	if S != 0 {
		goto C
	}
	bH = 1
D:
	if bH != 0 {
		goto E
	}
	E = S
	T = R
F:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	aO = f
H:
	eg = m.G1
	if eg == 0 {
		goto I
	}
	V = aO
J:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	bZ = V
L:
	eO = m.G1
	if eO == 0 {
		goto M
	}
	b0 = bZ
N:
	X = b0
	Y = E
	Z = T
O:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
	aR = X
Q:
	eT = m.G1
	if eT == 0 {
		goto R
	}
	aa = aR
S:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	u = Y
U:
	fF = m.G1
	if fF == 0 {
		goto V
	}
	ai = aa
	L = Z
W:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	al = ai
Y:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	ax = al
aa:
	hd = m.G1
	if hd == 0 {
		goto ab
	}
	ay = L
	az = h
ac:
	he = m.G1
	if az != 0 {
		goto ad
	}
	c5 = 1
ae:
	if c5 != 0 {
		goto af
	}
	aC = u
ag:
	hM = m.G1
	if hM == 0 {
		goto ah
	}
	bx = ax
	by = az
ai:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
	dh = aC
ak:
	di = dh
al:
	il = m.G1
	if il == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 20
	dn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bD = do
	f = ds
	bE = dp
	R = dq
	h = dr
	goto v
a:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = q
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = p
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 20
	m.StepsLeft = b
	return 0
w:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	g = dz
	goto x
y:
	dB = m.G0
	bF = dB - 16
	m.G0 = bF
	d = bF
	aG = base.B2i32(f == 0)
	goto z
A:
	if aG != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	dD = base.B2i32(bG&31 == 5)
	if bG&31 == 5 {
		X = f
		Y = dD
		Z = R
		goto O
	}
f:
	dE = *(*int32)(unsafe.Add(a, _consts[31]))
	S = dE
	goto B
C:
	bH = dF
	goto D
E:
	aH = S
	aI = R
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	bI = 0
	if base.B2i32(dG == bI)|base.B2i32(g == bI) != 0 {
		goto ao
	}
	x = aH
ap:
	dJ = m.G1
	if dJ == 0 {
		goto aq
	}
	bK = aI
ar:
	E = x
	T = bK
	goto F
ao:
	m.StepsLeft = b - 1
	dH = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		l = f
		n = aH
		o = aI
		p = h
		q = 0
		goto a
	}
	x = dH
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[31])) = x
	bJ = base.B2i32(x == 0)
	if x == 0 {
		aH = x
		aI = bJ
		goto an
	}
	bK = bJ
	goto ar
G:
	aJ = 0
	dL = m.G1
	if dL == 2 {
		goto as
	}
	U = f
	aK = E
	aL = aJ
	aM = aJ
	aN = f
at:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto au
	}
	bL = aJ
av:
	if base.B2i32(dV == 0)|base.B2i32(bL == 0) != 0 {
		goto aw
	}
	bN = U
ax:
	d5 = m.G1
	if d5 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bP = 1
	ef = m.G1
	if ef == bP {
		l = f
		n = E
		o = T
		p = h
		q = bP
		goto a
	}
	aO = bO
	goto H
as:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 20
	dP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+16))
	U = dQ
	aK = dR
	aL = dS
	aM = dT
	aN = dU
	goto at
az:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bM
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(G))) = U
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aN
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	bO = 0
	goto g
au:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bL = d2
	goto av
aw:
	bM = 0
	m.StepsLeft = b - 1
	d3 = Fn4928(m, U, aK, aL, aM, aN, bM)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto az
	}
	bN = d3
	goto ax
ay:
	bO = bN
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	V = d + 12
	goto J
K:
	aP = 0
	ei = m.G1
	if ei == 2 {
		goto aA
	}
	W = V
	bR = aP
aB:
	ep = m.G1
	if ep == 2 {
		goto aC
	}
	bS = aP
aD:
	ew = m.G1
	if ew == 0 {
		goto aE
	}
	s = bR
	bU = aP
aF:
	ex = m.G1
	if ex == 0 {
		goto aG
	}
aH:
	ez = m.G1
	bV = 0
	if base.B2i32(ez == bV)|base.B2i32(bS == bV) != 0 {
		goto aI
	}
	aQ = s
aJ:
	eC = m.G1
	if eC == 0 {
		goto aK
	}
aL:
	bW = aQ
aM:
	eD = m.G1
	if eD == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eN = m.G1
	if eN == 1 {
		l = V
		n = E
		o = T
		p = h
		q = 2
		goto a
	}
	bZ = bY
	goto L
aA:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 8
	em = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eo = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	W = en
	bR = eo
	goto aB
aO:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = W
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = s
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 8
	bY = 0
	goto h
aC:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bS = ev
	goto aD
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	s = bT
	bU = base.B2i32(bT == 0)
	goto aF
aG:
	if bU != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	if ey&31 == 5 {
		bW = s
		goto aM
	}
i:
	goto aH
aI:
	m.StepsLeft = b - 1
	eA = Fn2845(m, s, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto aO
	}
	aQ = eA
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	goto aL
aN:
	bY = bW
	goto h
M:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = eP
	goto N
P:
	m.StepsLeft = b - 1
	eR = Fn1278(m, X)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		l = X
		n = Y
		o = Z
		p = h
		q = 3
		goto a
	}
	aR = eR
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	aa = d + 8
	goto S
T:
	ab = 0
	eV = m.G1
	if eV == 2 {
		goto aP
	}
	H = aa
	b1 = ab
	b2 = ab
aQ:
	e3 = m.G1
	if e3 == 2 {
		goto aR
	}
	I = ab
aS:
	fa = m.G1
	if fa == 0 {
		goto aT
	}
	t = b1
	b5 = ab
	J = b2
aU:
	fc = m.G1
	if fc == 0 {
		goto aV
	}
aW:
	fe = m.G1
	b6 = 0
	if base.B2i32(fe == b6)|base.B2i32(I == b6) != 0 {
		goto aX
	}
	aT = t
aY:
	fh = m.G1
	if fh == 0 {
		goto aZ
	}
a0:
	ac = aT
a1:
	fi = m.G1
	if fi != 0 {
		goto a2
	}
	K = J + 12
a3:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(I == 1) != 0 {
		goto a4
	}
	ad = ac
a5:
	fm = m.G1
	if fm == 0 {
		goto a6
	}
	ae = ad
a7:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(I == 2) != 0 {
		goto a8
	}
a9:
	fq = m.G1
	if fq == 0 {
		goto ba
	}
	aU = ae
bb:
	fr = m.G1
	if fr == 0 {
		goto bc
	}
	aV = aU
bd:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(I == 3) != 0 {
		goto be
	}
bf:
	fu = m.G1
	if fu == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fE = m.G1
	if fE == 1 {
		l = aa
		n = Y
		o = Z
		p = h
		q = 4
		goto a
	}
	u = b9
	goto U
aP:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 12
	eZ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	H = e0
	b1 = e1
	b2 = e2
	goto aQ
b:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = ah
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = af
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = J
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 12
	b9 = 0
	goto j
aR:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	I = e9
	goto aS
aT:
	fb = m.G0
	b3 = fb - 16
	m.G0 = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	t = b4
	b5 = base.B2i32(b4 == 0)
	J = b3
	goto aU
aV:
	if b5 != 0 {
		goto k
	}
	if t&3 != 0 {
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(t)))
	if fd&31 == 5 {
		ac = t
		goto a1
	}
k:
	goto aW
aX:
	m.StepsLeft = b - 1
	ff = Fn2845(m, t, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		af = H
		ag = t
		ah = 0
		goto b
	}
	aT = ff
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(H))) = aT
	goto a0
a2:
	K = H
	goto a3
a4:
	m.StepsLeft = b - 1
	fk = Fn4059(m, ac, K)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	fl = m.G1
	if fl == b7 {
		af = K
		ag = ac
		ah = b7
		goto b
	}
	ad = fk
	goto a5
a6:
	if ad != 0 {
		aU = ad
		goto bb
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	fn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if fn != 0 {
		aV = b8
		goto bd
	}
	ae = b8
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		af = K
		ag = ae
		ah = 2
		goto b
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.G0 = J + 16
	b9 = aU
	goto j
be:
	m.StepsLeft = b - 1
	Fn1016(m, aV, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		af = K
		ag = aV
		ah = 3
		goto b
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fG
	ai = ca
	L = d + 4
	goto W
X:
	cb = 0
	fI = m.G1
	if fI == 2 {
		goto bh
	}
	aj = ai
	cd = cb
bi:
	fP = m.G1
	if fP != 0 {
		goto bj
	}
	ak = 0
bk:
	fQ = m.G1
	fR = m.G1
	if fR == 2 {
		goto bl
	}
	ce = cb
bm:
	if base.B2i32(fQ == 0)|base.B2i32(ce == 0) != 0 {
		goto bn
	}
	aX = aj
bo:
	f0 = m.G1
	if f0 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gc = m.G1
	if gc == 1 {
		l = ai
		n = u
		o = L
		p = h
		q = 5
		goto a
	}
	al = ch
	goto Y
bq:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aj
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ak
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	ch = 0
	goto l
bh:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(cc)))
	fO = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aj = fN
	cd = fO
	goto bi
bj:
	ak = cd
	goto bk
bl:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	ce = fX
	goto bm
bn:
	m.StepsLeft = b - 1
	fY = Fn604(m, aj)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bq
	}
	aX = fY
	goto bo
bp:
	if aX < 0 {
		aY = ak
		goto m
	}
	cf = aX & 16777215
	f1 = *(*int32)(unsafe.Add(a, _consts[12]))
	if f1 <= cf {
		aY = ak
		goto m
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cf*12)+uint32(_consts[13])))
	aY = f2
m:
	ch = aY
	goto l
Z:
	ge = m.G1
	if ge == 2 {
		goto br
	}
	ci = 0
	cj = e
	aZ = e
	a0 = e
	a1 = e
	c = u
	ck = e
	y = L
	am = al
bs:
	gt = m.G1
	if gt == 2 {
		goto bt
	}
	a2 = e
bu:
	gA = m.G1
	if gA == 0 {
		goto bv
	}
	aq = ci
	a7 = cj
	r = ck
bw:
	gH = m.G1
	if gH == 0 {
		goto bx
	}
	cx = aq
	cy = aZ
by:
	j = cx
	a8 = a7
	ar = cy
	as = a0
	cz = a1
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = m.G1
	if gI == 0 {
		goto bA
	}
	at = cz
bB:
	gK = m.G1
	if gK|at == 0 {
		goto bC
	}
	gN = m.G1
	cB = 0
	if base.B2i32(gN == cB)|base.B2i32(a2 == cB) != 0 {
		goto bD
	}
	ba = at
bE:
	gQ = m.G1
	if gQ != 0 {
		goto bF
	}
	cC = j + ba
bG:
	bb = a8
	bc = ar
	bd = as
	cD = ba
	O = cC
bH:
	gR = m.G1
	if gR == 0 {
		goto bI
	}
	cF = cD
bJ:
	cG = O
	be = bb
	B = bc
	bf = bd
	bg = cF
bK:
	gS = m.G1
	if gS == 0 {
		goto bL
	}
	cJ = cG
	cK = c
bM:
	bi = cJ
	bj = be
	bk = B
	bl = bf
	bm = bg
	P = cK
n:
	gV = m.G1
	if gV == 0 {
		goto bN
	}
	cN = bi
	cO = bj
	cP = bl
bO:
	C = cN
	v = cO
	bo = cP
	cQ = bm
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = m.G1
	if gW == 0 {
		goto bQ
	}
	cS = bo
	av = cQ
bR:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(a2 == 1) != 0 {
		goto bS
	}
	bq = C
bT:
	g0 = m.G1
	if g0 == 0 {
		goto bU
	}
	w = bq
o:
	g2 = m.G1
	if g2 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hc = m.G1
	if hc == 1 {
		l = al
		n = u
		o = L
		p = h
		q = 6
		goto a
	}
	ax = c3
	goto aa
br:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 36
	gi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(i)))
	gk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gr = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ci = gm
	cj = gn
	aZ = gs
	a0 = gp
	a1 = gq
	c = gj
	ck = gr
	y = gk
	am = gl
	goto bs
q:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = c2
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = c0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = cY
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 36
	c3 = 0
	goto p
bt:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	a2 = gz
	goto bu
bv:
	if y != 0 {
		goto bW
	}
	if c&3 == 0 {
		z = c
		goto c
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gC == 0 {
		goto bX
	}
	an = c + 1
	if an&3 == 0 {
		z = an
		goto c
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if gD == 0 {
		N = an
		goto d
	}
	ao = c + 2
	if ao&3 == 0 {
		z = ao
		goto c
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if gE == 0 {
		N = ao
		goto d
	}
	cl = 3
	ap = c + cl
	if ap&cl == 0 {
		z = ap
		goto c
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gF == 0 {
		N = ap
		goto d
	}
	a3 = c + 4
	if a3&3 != 0 {
		N = a3
		goto d
	}
	z = a3
c:
	cm = z - 5
	cn = z - 4
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 4
	cp = cm + co
	a4 = cn + co
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	cr = -2139062144
	if (16843008-cq|cq)&cr == cr {
		cm = cp
		cn = a4
		goto bY
	}
	cs = cp
	a5 = a4
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	cu = cs + ct
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if gG != 0 {
		cs = cu
		a5 = a5 + ct
		goto bZ
	}
	N = cu
d:
	cv = N - c
b0:
	a6 = cv
b1:
	cw = a6 + c
	aq = base.B2i32(uint32(cw) <= uint32(c))
	a7 = a6
	r = cw
	goto bw
bW:
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = gB
	goto b1
bX:
	cv = 0
	goto b0
bx:
	if aq != 0 {
		bi = aq
		bj = a7
		bk = aZ
		bl = a0
		bm = a1
		P = c
		goto n
	}
	cx = c
	cy = 0
	goto by
bA:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	at = base.B2i32(gJ != 47)
	goto bB
bC:
	A = j + 1
	cA = as
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = base.B2i32(uint32(r) <= uint32(A))
	if uint32(r) <= uint32(A) {
		cG = j
		be = A
		B = ar
		bf = cA
		bg = gL
		goto bK
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a9 = A + 1
	gM = base.B2i32(au == 47)
	if au == 47 {
		A = a9
		cA = au
		goto b2
	}
	bb = a9
	bc = j
	bd = au
	cD = gM
	O = a9 - 1
	goto bH
bD:
	m.StepsLeft = b - 1
	gO = Fn636(m, j, r, am)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		cW = j
		cX = a8
		cY = ar
		cZ = as
		c0 = at
		c1 = c
		c2 = 0
		goto q
	}
	ba = gO
	goto bE
bF:
	cC = j
	goto bG
bI:
	cE = base.B2i32(uint32(O) < uint32(r))
	if uint32(O) < uint32(r) {
		j = O
		a8 = bb
		ar = bc
		as = bd
		cz = cE
		goto bz
	}
	cF = cE
	goto bJ
bL:
	gT = base.B2i32(B == 0)
	if B == 0 {
		bi = gT
		bj = be
		bk = B
		bl = bf
		bm = bg
		P = c
		goto n
	}
	cH = B
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cH + 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	gU = base.B2i32(cI == 47)
	if cI == 47 {
		cH = bh
		goto b3
	}
	cJ = gU
	cK = bh
	goto bM
bN:
	cL = P - 1
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = cL + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cM == 46 {
		cL = bn
		goto b4
	}
	cN = 0
	cO = bn
	cP = cM
	goto bO
bQ:
	bp = bo & 255
	switch bp - 46 {
	case 0:
		cR = v
		goto b5
	case 1:
		w = C
		goto o
	default:
	}
	if bp == 0 {
		w = C
		goto o
	}
	cR = C
b5:
	cS = bp
	av = cR
	goto bR
bS:
	m.StepsLeft = b - 1
	gY = Fn636(m, v, r, am)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gZ = m.G1
	if gZ == cT {
		cW = C
		cX = v
		cY = bk
		cZ = cS
		c0 = av
		c1 = P
		c2 = cT
		goto q
	}
	bq = gY
	goto bT
bU:
	cU = bq + v
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	C = av
	v = cU
	bo = g1
	cQ = av
	goto bP
bV:
	if y != 0 {
		goto b6
	}
b7:
	c3 = w
	goto p
b6:
	br = 0
	if w == br {
		aw = br
		goto e
	}
	if w == P {
		aw = br
		goto e
	}
	cV = 1
	if v == w+cV {
		aw = cV
		goto e
	}
	aw = v - w
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	goto b7
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = c4
	az = base.B2i32(0 < c4)
	goto ac
ad:
	c5 = he
	goto ae
af:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(g == 7) != 0 {
		goto b8
	}
	bw = u
b9:
	hL = m.G1
	if hL == 0 {
		di = bw
		goto al
	}
	aC = bw
	goto ag
b8:
	aA = 0
	hg = m.G1
	if hg == 2 {
		goto ca
	}
	aB = aA
	bt = aA
	c6 = aA
cb:
	ho = m.G1
	if ho == 2 {
		goto cc
	}
	c7 = aA
cd:
	hv = m.G1
	if hv == 0 {
		goto ce
	}
	bu = c6
cf:
	hx = m.G1
	c8 = 0
	if base.B2i32(hx == c8)|base.B2i32(c7 == c8) != 0 {
		goto cg
	}
	da = aB
ch:
	hA = m.G1
	if hA == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hK = m.G1
	if hK == 1 {
		l = ax
		n = u
		o = ay
		p = az
		q = 7
		goto a
	}
	bw = db
	goto b9
ca:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 12
	hk = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(bs)))
	hm = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	aB = hl
	bt = hm
	c6 = hn
	goto cb
cj:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = c9
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aB
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 12
	db = 0
	goto r
cc:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	c7 = hu
	goto cd
ce:
	hw = *(*int32)(unsafe.Add(a, _consts[22]))
	bu = hw
	goto cf
cg:
	c9 = 0
	m.StepsLeft = b - 1
	hy = Fn4007(m, bu, aB, bt, c9)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto cj
	}
	da = hy
	goto ch
ci:
	db = da
	goto r
ah:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = ax - aC
	by = hN
	goto ai
aj:
	hP = m.G1
	if hP == 2 {
		goto ck
	}
	aD = by
	bA = bx
	aE = ay
cl:
	hX = m.G1
	if hX == 2 {
		goto cm
	}
	bB = 0
cn:
	h4 = m.G1
	dc = 0
	if base.B2i32(h4 == dc)|base.B2i32(bB == dc) != 0 {
		goto co
	}
	aF = aE
cp:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(bB == 1) != 0 {
		goto cq
	}
cr:
	h9 = m.G1
	if h9 == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ik = m.G1
	if ik == 1 {
		l = bx
		n = aC
		o = ay
		p = by
		q = 8
		goto a
	}
	dh = dg
	goto ak
ck:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 12
	hT = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(bz)))
	hV = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	aD = hU
	bA = hV
	aE = hW
	goto cl
t:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = df
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aD
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = de
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 12
	dg = 0
	goto s
cm:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	bB = h3
	goto cn
co:
	m.StepsLeft = b - 1
	h5 = Fn4066(m, aD, bA, aE)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		de = aE
		df = 0
		goto t
	}
	aF = h5
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn4052(m, aF, aD)
	a = m.M
	b = m.StepsLeft
	dd = 1
	h8 = m.G1
	if h8 == dd {
		de = aF
		df = dd
		goto t
	}
	goto cr
cs:
	dg = aF
	goto s
am:
	m.G0 = d + 16
	m.StepsLeft = b
	return di
}
func Fn1386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ew, ex, ey, ez, eA, y, eB, eC, eD, eE, eF, eG, eH, E, z int32
	var cC, cD, u, o, p, eI, eJ, eK, eL, eM, eN, eO, d, eP, cE, cF int32
	var bf, v, eQ, cG, eR, eS, bg, eT, eU, N, eV, cH, eW, aq, eX, eY int32
	var eZ, e0, e1, ar, e2, e3, e4, e5, F, cI, cJ, cK, e6, e7, e8, e9 int32
	var fa, fb, fc, cL, fd, fe, bh, cM, U, ff, fg, bi, as, bj, bk, fh int32
	var cN, fi, fj, at, fk, cO, fl, fm, bl, fn, fo, fp, fq, fr, fs, au int32
	var ft, fu, fv, cP, cQ, fw, bm, fx, av, fy, aw, fz, fA, fB, fC, fD int32
	var V, fE, fF, fG, fH, fI, bn, ax, cR, bo, cS, fJ, fK, fL, fM, fN int32
	var fO, fP, bp, fQ, cT, bq, br, bs, fR, cU, fS, fT, O, fU, cV, fV int32
	var fW, cW, bt, fX, cX, fY, fZ, cY, cZ, c0, f0, f1, f2, f3, f4, f5 int32
	var W, f6, f7, f8, c1, f9, bu, ga, e, bv, gb, c2, X, gc, gd, ge int32
	var gf, gg, Y, gh, gi, gj, gk, gl, Z, c3, c4, c5, c6, gm, gn, gp int32
	var gq, gr, gs, gt, ay, gu, c7, gv, gw, gx, aa, ab, az, aA, gy, c8 int32
	var gz, c9, gA, gB, bw, gC, ac, gD, gE, da, gF, ad, gG, aB, bx, gH int32
	var db, gI, gJ, by, gK, gL, bz, bA, bB, bC, gM, gN, gO, gP, gQ, gR int32
	var ae, gS, gT, gU, bD, gV, aC, gW, gX, gY, c, gZ, aD, g0, g1, g2 int32
	var g3, g4, aE, g5, g6, g7, g8, G, dc, dd, de, g9, ha, hb, hc, hd int32
	var he, hf, df, hg, hh, bE, dg, af, hi, hj, bF, aF, bG, bH, hk, dh int32
	var hl, hm, aG, hn, di, ho, hp, bI, hq, hr, hs, ht, hu, hv, aH, hw int32
	var hx, hy, dj, hz, aI, hA, dk, hB, hC, hD, hE, hF, bJ, hG, hH, hI int32
	var bK, ag, bL, hJ, hK, hL, hM, hN, hO, hP, bM, hQ, hR, aJ, hS, dl int32
	var dm, hT, hU, aK, hV, hW, bN, hX, hY, dn, hZ, do, h0, dp, dq, dr int32
	var h1, h2, h3, h4, h5, h6, bO, h7, h8, h9, ds, ia, bP, ib, dt, ic int32
	var id, bQ, ie, du, ig, ih, ii, ij, ik, bR, il, im, in, bS, ah, bT int32
	var io, ip, iq, ir, is, it, iu, bU, iv, iw, aL, ix, dv, dw, iy, iz int32
	var aM, iA, iB, bV, iC, iD, dx, iE, dy, iF, dz, dA, dB, iG, iH, iI int32
	var iJ, iK, iL, bW, iM, iN, iO, dC, iP, bX, iQ, dD, iR, iS, bY, iT int32
	var dE, iU, iV, iW, iX, iY, bZ, iZ, i0, aN, b0, i1, i2, i3, i4, i5 int32
	var i6, i7, aO, i8, dF, i9, ja, ai, jb, jc, aP, jd, dG, dH, b1, je int32
	var jf, dI, jg, b2, jh, dJ, ji, jj, b3, jk, jl, jm, b4, b5, b6, jn int32
	var jo, jp, jq, jr, js, b7, jt, ju, jv, b8, jw, H, jx, aQ, jy, dK int32
	var jz, jA, dL, jB, aR, jC, jD, jE, dM, jF, dN, dO, b9, q, P, r int32
	var jG, jH, jI, dP, jJ, jK, aS, jL, dQ, jM, jN, jO, jP, jQ, ca, jR int32
	var jS, jT, cb, aj, cc, jU, jV, jW, jX, jY, jZ, j0, cd, j1, j2, aT int32
	var j3, dR, dS, j4, j5, aU, j6, j7, ce, j8, j9, dT, ka, dU, kb, dV int32
	var dW, dX, kc, kd, ke, kf, kg, kh, cf, ki, kj, kk, dY, kl, cg, km int32
	var dZ, kn, ko, d0, kp, kq, aV, kr, ks, kt, A, ku, ak, kv, Q, kw int32
	var kx, ky, kz, d1, aW, kA, kB, kC, kD, ch, kE, R, d2, kF, S, kG int32
	var d3, kH, kI, d4, kJ, aX, kK, kL, kM, ci, kN, aY, aZ, kO, cj, kP int32
	var kQ, kR, kS, kT, ck, kU, kV, kW, a0, a1, al, kX, kY, kZ, k0, k1 int32
	var k2, k3, B, k4, d5, cl, k5, k6, a2, k7, k8, d6, k9, s, la, lb int32
	var am, lc, d7, ld, le, lf, d8, T, lg, lh, cm, li, d9, ea, a3, lj int32
	var lk, ll, a4, lm, an, cn, ln, lo, lp, ao, lq, lr, co, ls, lt, lu int32
	var cp, lv, eb, ec, ed, lw, lx, ly, ee, a5, lz, I, J, K, L, lA int32
	var lB, lC, lD, lE, lF, cq, lG, lH, lI, ef, lJ, a6, lK, cr, lL, lM int32
	var lN, lO, lP, cs, lQ, lR, lS, ct, x, eg, lT, lU, lV, lW, lX, lY int32
	var lZ, cu, l1, l2, cv, eh, a7, l3, l4, l5, ei, l6, l7, cw, l8, cx int32
	var l9, ma, ej, mb, mc, ek, el, md, me, mf, mg, mh, mi, cy, mj, mk int32
	var ml, mm, cz, a8, mn, em, a9, en, eo, ep, eq, mo, er, mp, mq, es int32
	var mr, f, g, h, i, j, k, l, ms, mt, mu, mv, mw, mx, C, my int32
	var mz, mA int32
	var mB, t, mC, ba, cA, bb, et, cB, mD, eu, bc, w, mE, ev, ap, bd int64
	var be, n int64
	_, _ = ma, mp
	D = 0
	ew = m.G1
	if ew == 2 {
		goto C
	}
	E = l0
	z = D
	cC = D
	cD = D
	u = D
	o = D
	p = D
	t = 0
D:
	eI = m.G1
	if eI == 2 {
		goto E
	}
	d = D
F:
	eP = m.G1
	if eP == 0 {
		goto G
	}
	bf = cC
	v = cD
H:
	eQ = m.G1
	cG = 0
	if base.B2i32(eQ == cG)|base.B2i32(d == cG) != 0 {
		goto I
	}
	bg = bf
J:
	eT = m.G1
	if eT == 0 {
		goto K
	}
	N = bg
L:
	eV = m.G1
	if N != 0 {
		goto M
	}
	cH = 1
N:
	if cH != 0 {
		goto O
	}
	e = E
	bv = N
P:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	aC = bv
R:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	c = aC
T:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aI = z
V:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
	bP = aI
X:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
	bQ = bP
Z:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 8) != 0 {
		goto aa
	}
	bX = bQ
ab:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 9) != 0 {
		goto ac
	}
	bY = bX
ad:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 10) != 0 {
		goto ae
	}
	H = u
af:
	jx = m.G1
	if jx != 0 {
		goto ag
	}
	aQ = base.B2i32(H&1 == 0)
ah:
	jy = m.G1
	if aQ|jy == 0 {
		goto ai
	}
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(d == 11) != 0 {
		goto aj
	}
	eu = t
ak:
	dL = aQ
	bc = eu
al:
	jB = m.G1
	if jB == 0 {
		goto am
	}
	aR = dL
an:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(d == 12) != 0 {
		goto ao
	}
	dM = aR
ap:
	jF = m.G1
	if jF == 0 {
		goto aq
	}
	dN = H
	dO = p
ar:
	b9 = dM
	q = dN
	P = o
	r = dO
	w = bc
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(d == 13) != 0 {
		goto at
	}
	dP = b9
au:
	jJ = m.G1
	if jJ == 0 {
		goto av
	}
	aS = dP
aw:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(d == 14) != 0 {
		goto ax
	}
	cg = aS
ay:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(d == 15) != 0 {
		goto az
	}
	d0 = cg
aA:
	kp = m.G1
	if kp == 0 {
		goto aB
	}
	aV = d0
aC:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(d == 16) != 0 {
		goto aD
	}
	A = aV
aE:
	ku = m.G1
	if ku != 0 {
		goto aF
	}
	ak = r - 2
aG:
	kv = m.G1
	if kv == 0 {
		goto aH
	}
	Q = ak
aI:
	kw = m.G1
	if kw|Q != 0 {
		goto aJ
	}
	aW = A >> 1
aK:
	kA = m.G1
	if kA == 0 {
		goto aL
	}
aM:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(d == 18) != 0 {
		goto aN
	}
	ch = aW
aO:
	kE = m.G1
	if kE == 0 {
		cz = ch
		a8 = Q
		be = w
		goto j
	}
	R = ch
	d2 = Q
aP:
	kF = m.G1
	if kF != 0 {
		goto aQ
	}
	S = base.B2i32(R&1 == 0)
aR:
	kG = m.G1
	if S|kG == 0 {
		goto aS
	}
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 19) != 0 {
		goto aT
	}
	ev = w
aU:
	d4 = R
	ap = ev
aV:
	kJ = m.G1
	if kJ == 0 {
		goto aW
	}
	aX = d4
aX:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(d == 20) != 0 {
		goto aY
	}
	ci = aX
aZ:
	kN = m.G1
	if kN == 0 {
		cz = ci
		a8 = S
		be = ap
		goto j
	}
	aY = ci
	aZ = S
	bd = ap
a0:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(d == 21) != 0 {
		goto a1
	}
	a6 = aY
a2:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(d == 22) != 0 {
		goto a3
	}
a4:
	cz = a6
	a8 = aZ
	be = bd
j:
	mn = m.G1
	if mn == 0 {
		goto a5
	}
	eo = cz
	ep = q
	eq = r
a6:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(d == 23) != 0 {
		goto a7
	}
a8:
	es = c
a9:
	mr = m.G1
	if mr == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 36
	eA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(y)))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(y)+20))
	mB = *(*int64)(unsafe.Add(a, uint32(y)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	E = eB
	z = eH
	cC = eC
	cD = eD
	u = eE
	o = eF
	p = eG
	t = mB
	goto D
a:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = l
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = k
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 36
	m.StepsLeft = b
	return 0
E:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	d = eO
	goto F
G:
	cE = m.G0
	cF = cE + -64
	m.G0 = cF
	bf = cE
	v = cF
	goto H
I:
	m.StepsLeft = b - 1
	eR = Fn1043(m, E, 17110680)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		f = E
		g = z
		h = bf
		i = u
		j = o
		k = p
		n = t
		l = 0
		goto a
	}
	bg = eR
	goto J
K:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bg+144))))
	N = eU
	goto L
M:
	cH = eV
	goto N
O:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 1) != 0 {
		goto bb
	}
	bm = E
bc:
	fx = m.G1
	if fx == 0 {
		goto bd
	}
	av = bm
be:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 2) != 0 {
		goto bf
	}
	bu = N
bg:
	ga = m.G1
	if ga == 0 {
		es = bu
		goto a9
	}
	e = av
	bv = bu
	goto P
bb:
	aq = 0
	eX = m.G1
	if eX == 2 {
		goto bh
	}
	F = E
	cI = aq
	cJ = aq
	cK = aq
bi:
	e6 = m.G1
	if e6 == 2 {
		goto bj
	}
	cL = aq
bk:
	fd = m.G1
	if fd == 0 {
		goto bl
	}
	bi = F
	as = cI
	bj = cJ
	bk = cK
bm:
	fh = m.G1
	cN = 0
	if base.B2i32(fh == cN)|base.B2i32(cL == cN) != 0 {
		goto bn
	}
	at = as
bo:
	fk = m.G1
	if fk == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cQ = 1
	fw = m.G1
	if fw == cQ {
		f = E
		g = z
		h = N
		i = u
		j = o
		k = p
		n = t
		l = cQ
		goto a
	}
	bm = cP
	goto bc
bh:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 16
	e1 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	F = e2
	cI = e3
	cJ = e5
	cK = e4
	goto bi
bq:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bi
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bj
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	cP = 0
	goto k
bj:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cL = fc
	goto bk
bl:
	fe = m.G0
	bh = fe - 16
	m.G0 = bh
	if F == 0 {
		goto l
	}
	if F&3 != 0 {
		goto l
	}
	U = F + 4
c:
	ff = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	fg = Fn2805(m, ff)
	a = m.M
	b = m.StepsLeft
	bi = 0
	as = fg
	bj = bh + 15
	bk = bh
	goto bm
l:
	switch F {
	case 0:
		U = 17863916
		goto c
	default:
	case 2:
		goto br
	case 6:
		goto bs
	}
	if F&1 != 0 {
		goto bt
	}
	cM = 17865128
bu:
	U = cM
	goto c
bs:
	U = 17863912
	goto c
br:
	U = 17863908
	goto c
bt:
	cM = 17863836
	goto bu
bn:
	m.StepsLeft = b - 1
	fi = Fn4764(m, as, bj, 2766)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bq
	}
	at = fi
	goto bo
bp:
	if at == 2 {
		bl = bi
		goto m
	}
	cO = at + 12
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if fl&32 == 0 {
		bl = cO
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cO)))
	bl = fm
m:
	m.G0 = bk + 16
	cP = bl
	goto k
bd:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bm
	av = v + 48
	goto be
bf:
	aw = 0
	fz = m.G1
	if fz == 2 {
		goto bv
	}
	bn = 16886250
	ax = av
	cR = aw
	bo = aw
	cS = aw
bw:
	fJ = m.G1
	if fJ == 2 {
		goto bx
	}
	bp = aw
by:
	fQ = m.G1
	if fQ == 0 {
		goto bz
	}
	br = cR
	bs = cS
bA:
	fR = m.G1
	cU = 0
	if base.B2i32(fR == cU)|base.B2i32(bp == cU) != 0 {
		goto bB
	}
	O = br
bC:
	fU = m.G1
	if fU == 0 {
		goto bD
	}
	bt = bo
bE:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(bp == 1) != 0 {
		goto bF
	}
bG:
	fZ = m.G1
	if fZ == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f9 = m.G1
	if f9 == 1 {
		f = av
		g = z
		h = N
		i = u
		j = o
		k = p
		n = t
		l = 2
		goto a
	}
	bu = c1
	goto bg
bv:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 20
	fD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(V)))
	fF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bn = fE
	ax = fI
	cR = fF
	bo = fG
	cS = fH
	goto bw
o:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = c0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bn
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bs
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 20
	c1 = 0
	goto n
bx:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bp = fP
	goto by
bz:
	cT = m.G0
	bq = cT - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ax
	br = cT
	bs = bq
	goto bA
bB:
	m.StepsLeft = b - 1
	fS = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cY = br
		cZ = bo
		c0 = 0
		goto o
	}
	O = fS
	goto bC
bD:
	cV = O + 12
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if fV&32 != 0 {
		goto bI
	}
	cW = cV
bJ:
	bt = cW
	goto bE
bI:
	fW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = fW
	goto bJ
bF:
	m.StepsLeft = b - 1
	Fn3923(m, O, bt, bn, ax)
	a = m.M
	b = m.StepsLeft
	cX = 1
	fY = m.G1
	if fY == cX {
		cY = O
		cZ = bt
		c0 = cX
		goto o
	}
	goto bG
bH:
	m.G0 = bs + 16
	c1 = O
	goto n
Q:
	c2 = 2
	X = 0
	gc = m.G1
	if gc == c2 {
		goto bK
	}
	Z = c2
	c3 = X
	c4 = X
	c5 = X
	c6 = X
bL:
	gm = m.G1
	if gm == 2 {
		goto bM
	}
	ay = X
bN:
	gu = m.G1
	if gu == 0 {
		goto bO
	}
	aa = c3
	ab = c4
	az = c5
	aA = c6
bP:
	gy = m.G1
	if aa != 0 {
		goto bQ
	}
	c8 = 1
bR:
	if c8 != 0 {
		goto bS
	}
	ac = Z
bT:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(ay == 1) != 0 {
		goto bU
	}
	ad = aa
bV:
	gG = m.G1
	if gG == 0 {
		goto bW
	}
	aB = ac
	bx = ab
bX:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(ay == 2) != 0 {
		goto bY
	}
	by = aB
bZ:
	gK = m.G1
	if gK == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gV = m.G1
	if gV == 1 {
		f = e
		g = z
		h = bv
		i = u
		j = o
		k = p
		n = t
		l = 3
		goto a
	}
	aC = bD
	goto R
bK:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 20
	gg = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(Y)))
	gi = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = gh
	c3 = gl
	c4 = gi
	c5 = gj
	c6 = gk
	goto bL
f:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = bC
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bz
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aA
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 20
	bD = 0
	goto e
bM:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	ay = gt
	goto bN
bO:
	c7 = Z + 13
	m.StepsLeft = b - 1
	gv = Fn1448(m, c7)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	gx = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = base.B2i32(gv == 0)
	ab = c7
	az = gw
	aA = gx
	goto bP
bQ:
	c8 = gy
	goto bR
bS:
	gz = m.G1
	c9 = 0
	if base.B2i32(gz == c9)|base.B2i32(ay == c9) != 0 {
		goto b1
	}
	bw = Z
b2:
	gC = m.G1
	if gC == 0 {
		goto b3
	}
	ac = bw
	goto bT
b1:
	m.StepsLeft = b - 1
	gA = Fn1440(m, az, aA, 5, ab)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		bz = Z
		bA = aa
		bB = ab
		bC = 0
		goto f
	}
	bw = gA
	goto b2
b3:
	bD = bw
	goto e
bU:
	m.StepsLeft = b - 1
	gE = Fn1440(m, az, aA, 8197, 20)
	a = m.M
	b = m.StepsLeft
	da = 1
	gF = m.G1
	if gF == da {
		bz = ac
		bA = aa
		bB = ab
		bC = da
		goto f
	}
	ad = gE
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = ac
	aB = ac + 1
	bx = ad + 12
	goto bX
bY:
	db = 1
	m.StepsLeft = b - 1
	gI = Fn1544(m, aB, db)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == db {
		bz = aB
		bA = ad
		bB = bx
		bC = 2
		goto f
	}
	by = gI
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(gL)
	bD = ad
	goto e
S:
	m.StepsLeft = b - 1
	gX = Fn4020(m, aC, 16887436, 2)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		f = e
		g = z
		h = aC
		i = u
		j = o
		k = p
		n = t
		l = 4
		goto a
	}
	c = gX
	goto T
U:
	aD = 0
	g0 = m.G1
	if g0 == 2 {
		goto b4
	}
	G = e
	dc = aD
	dd = aD
	de = aD
b5:
	g9 = m.G1
	if g9 == 2 {
		goto b6
	}
	df = aD
b7:
	hg = m.G1
	if hg == 0 {
		goto b8
	}
	bF = G
	aF = dc
	bG = dd
	bH = de
b9:
	hk = m.G1
	dh = 0
	if base.B2i32(hk == dh)|base.B2i32(df == dh) != 0 {
		goto ca
	}
	aG = aF
cb:
	hn = m.G1
	if hn == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hz = m.G1
	if hz == 1 {
		f = e
		g = z
		h = c
		i = u
		j = o
		k = p
		n = t
		l = 5
		goto a
	}
	aI = dj
	goto V
b4:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 16
	g4 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = g5
	dc = g6
	dd = g8
	de = g7
	goto b5
cd:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bF
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bG
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	dj = 0
	goto p
b6:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	df = hf
	goto b7
b8:
	hh = m.G0
	bE = hh - 16
	m.G0 = bE
	if G == 0 {
		goto q
	}
	if G&3 != 0 {
		goto q
	}
	af = G + 4
d:
	hi = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	hj = Fn2805(m, hi)
	a = m.M
	b = m.StepsLeft
	bF = 0
	aF = hj
	bG = bE + 15
	bH = bE
	goto b9
q:
	switch G {
	case 0:
		af = 17863916
		goto d
	default:
	case 2:
		goto ce
	case 6:
		goto cf
	}
	if G&1 != 0 {
		goto cg
	}
	dg = 17865128
ch:
	af = dg
	goto d
cf:
	af = 17863912
	goto d
ce:
	af = 17863908
	goto d
cg:
	dg = 17863836
	goto ch
ca:
	m.StepsLeft = b - 1
	hl = Fn4764(m, aF, bG, 2766)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		goto cd
	}
	aG = hl
	goto cb
cc:
	if aG == 2 {
		bI = bF
		goto r
	}
	di = aG + 12
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if ho&32 == 0 {
		bI = di
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(di)))
	bI = hp
r:
	m.G0 = bH + 16
	dj = bI
	goto p
W:
	dk = 0
	hB = m.G1
	if hB == 2 {
		goto ci
	}
	bK = c
	ag = aI
	bL = dk
cj:
	hJ = m.G1
	if hJ == 2 {
		goto ck
	}
	bM = dk
cl:
	hQ = m.G1
	if hQ == 0 {
		goto cm
	}
	aJ = bK
cn:
	hS = m.G1
	dl = 0
	if base.B2i32(hS == dl)|base.B2i32(bM == dl) != 0 {
		goto co
	}
cp:
	hU = m.G1
	if hU == 0 {
		goto cq
	}
	aK = aJ
cr:
	hV = m.G1
	if hV == 0 {
		goto cs
	}
	bN = bL
ct:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(bM == 1) != 0 {
		goto cu
	}
	do = aK
cv:
	h0 = m.G1
	if h0 == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ia = m.G1
	if ia == 1 {
		f = e
		g = aI
		h = c
		i = u
		j = o
		k = p
		n = t
		l = 6
		goto a
	}
	bP = ds
	goto X
ci:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hH = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	bK = hG
	ag = hH
	bL = hI
	goto cj
t:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = dr
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dp
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dq
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 12
	ds = 0
	goto s
ck:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	bM = hP
	goto cl
cm:
	if ag != 0 {
		aK = bK
		goto cr
	}
	hR = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = hR
	goto cn
co:
	dm = 0
	m.StepsLeft = b - 1
	Fn1016(m, aJ, 16820794, dm)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		dp = aJ
		dq = bL
		dr = dm
		goto t
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	hW = Fn6046(m, ag)
	a = m.M
	b = m.StepsLeft
	bN = hW
	goto ct
cu:
	m.StepsLeft = b - 1
	hY = Fn4020(m, aK, ag, bN)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hZ = m.G1
	if hZ == dn {
		dp = aK
		dq = bN
		dr = dn
		goto t
	}
	do = hY
	goto cv
cw:
	ds = do
	goto s
Y:
	dt = 1
	m.StepsLeft = b - 1
	ic = Fn4020(m, c, 16920939, dt)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == dt {
		f = e
		g = bP
		h = c
		i = u
		j = o
		k = p
		n = t
		l = 7
		goto a
	}
	bQ = ic
	goto Z
aa:
	du = 0
	ig = m.G1
	if ig == 2 {
		goto cx
	}
	bS = c
	ah = 16781016
	bT = du
cy:
	io = m.G1
	if io == 2 {
		goto cz
	}
	bU = du
cA:
	iv = m.G1
	if iv == 0 {
		goto cB
	}
	aL = bS
cC:
	ix = m.G1
	dv = 0
	if base.B2i32(ix == dv)|base.B2i32(bU == dv) != 0 {
		goto cD
	}
cE:
	iz = m.G1
	if iz == 0 {
		goto cF
	}
	aM = aL
cG:
	iA = m.G1
	if iA == 0 {
		goto cH
	}
	bV = bT
cI:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(bU == 1) != 0 {
		goto cJ
	}
	dy = aM
cK:
	iF = m.G1
	if iF == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iP = m.G1
	if iP == 1 {
		f = e
		g = bQ
		h = c
		i = u
		j = o
		k = p
		n = t
		l = 8
		goto a
	}
	bX = dC
	goto ab
cx:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(bR)))
	im = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	in = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bS = il
	ah = im
	bT = in
	goto cy
v:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dB
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dz
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dA
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 12
	dC = 0
	goto u
cz:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bU = iu
	goto cA
cB:
	if ah != 0 {
		aM = bS
		goto cG
	}
	iw = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = iw
	goto cC
cD:
	dw = 0
	m.StepsLeft = b - 1
	Fn1016(m, aL, 16820794, dw)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		dz = aL
		dA = bT
		dB = dw
		goto v
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	iB = Fn6046(m, ah)
	a = m.M
	b = m.StepsLeft
	bV = iB
	goto cI
cJ:
	m.StepsLeft = b - 1
	iD = Fn4020(m, aM, ah, bV)
	a = m.M
	b = m.StepsLeft
	dx = 1
	iE = m.G1
	if iE == dx {
		dz = aM
		dA = bV
		dB = dx
		goto v
	}
	dy = iD
	goto cK
cL:
	dC = dy
	goto u
ac:
	dD = 1
	m.StepsLeft = b - 1
	iR = Fn4020(m, c, 16887428, dD)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == dD {
		f = e
		g = bX
		h = c
		i = u
		j = o
		k = p
		n = t
		l = 9
		goto a
	}
	bY = iR
	goto ad
ae:
	dE = 0
	iU = m.G1
	if iU == 2 {
		goto cM
	}
	aN = e
	b0 = dE
	ba = 0
cN:
	i1 = m.G1
	if i1 == 2 {
		goto cO
	}
	aO = dE
cP:
	i8 = m.G1
	dF = 0
	if base.B2i32(i8 == dF)|base.B2i32(aO == dF) != 0 {
		goto cQ
	}
	ai = aN
cR:
	jb = m.G1
	if jb == 0 {
		goto cS
	}
	aP = b0
cT:
	jd = m.G1
	if jd == 0 {
		goto cU
	}
	b1 = ai
	bb = ba
cV:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(aO == 1) != 0 {
		goto cW
	}
	b2 = b1
cX:
	jh = m.G1
	if jh == 0 {
		goto cY
	}
	dJ = b2
	et = bb
cZ:
	ji = m.G1
	if ji == 0 {
		goto c0
	}
	b3 = dJ
c1:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(aO == 2) != 0 {
		goto c2
	}
c3:
	jm = m.G1
	if jm == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jw = m.G1
	if jw == 1 {
		f = e
		g = bY
		h = c
		i = u
		j = o
		k = p
		n = t
		l = 10
		goto a
	}
	H = b8
	goto af
cM:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 16
	iY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	mC = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	aN = iZ
	b0 = i0
	ba = mC
	goto cN
h:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = b6
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b4
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = cB
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 16
	b8 = 0
	goto g
cO:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	aO = i7
	goto cP
cQ:
	m.StepsLeft = b - 1
	i9 = Fn1043(m, aN, 17110680)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		b4 = aN
		b5 = b0
		cB = ba
		b6 = 0
		goto h
	}
	ai = i9
	goto cR
cS:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ai+144))))
	aP = base.B2i32(jc == 0)
	goto cT
cU:
	if aP != 0 {
		dJ = ai
		et = ba
		goto cZ
	}
	cA = *(*int64)(unsafe.Add(a, uint32(ai)))
	dG = base.B2i32(1073741823 < uint64(cA))
	if dG != 0 {
		b1 = dG
		bb = cA
		goto cV
	}
	dH = 1
	b8 = base.I32_wrap_i64(cA)<<(uint(dH)%32) | dH
	goto g
cW:
	m.StepsLeft = b - 1
	jf = Fn378(m, bb)
	a = m.M
	b = m.StepsLeft
	dI = 1
	jg = m.G1
	if jg == dI {
		b4 = b1
		b5 = aP
		cB = bb
		b6 = dI
		goto h
	}
	b2 = jf
	goto cX
cY:
	b8 = b2
	goto g
c0:
	jj = *(*int32)(unsafe.Add(a, _consts[30]))
	b3 = jj
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn1016(m, b3, 16791118, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		b4 = b3
		b5 = aP
		cB = et
		b6 = 2
		goto h
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aQ = bY
	goto ah
ai:
	dK = H >> 1
	dL = dK
	bc = base.I64_extend_i32_s(dK)
	goto al
aj:
	m.StepsLeft = b - 1
	mD = Fn2682(m, H)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		f = e
		g = aQ
		h = c
		i = H
		j = o
		k = p
		n = t
		l = 11
		goto a
	}
	eu = mD
	goto ak
am:
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = bc
	aR = v + 32
	goto an
ao:
	m.StepsLeft = b - 1
	jD = Fn3921(m, c, 16779439, aR)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		f = e
		g = aR
		h = c
		i = H
		j = o
		k = p
		n = bc
		l = 12
		goto a
	}
	dM = jD
	goto ap
aq:
	dN = 17110732
	dO = 1
	goto ar
at:
	m.StepsLeft = b - 1
	jH = Fn4020(m, c, 16920913, 2)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		f = e
		g = b9
		h = c
		i = q
		j = P
		k = r
		n = w
		l = 13
		goto a
	}
	dP = jH
	goto au
av:
	jK = *(*int32)(unsafe.Add(a, uint32(q-4)))
	aS = jK
	goto aw
ax:
	dQ = 0
	jM = m.G1
	if jM == 2 {
		goto c5
	}
	cb = c
	aj = aS
	cc = dQ
c6:
	jU = m.G1
	if jU == 2 {
		goto c7
	}
	cd = dQ
c8:
	j1 = m.G1
	if j1 == 0 {
		goto c9
	}
	aT = cb
da:
	j3 = m.G1
	dR = 0
	if base.B2i32(j3 == dR)|base.B2i32(cd == dR) != 0 {
		goto db
	}
dc:
	j5 = m.G1
	if j5 == 0 {
		goto dd
	}
	aU = aT
de:
	j6 = m.G1
	if j6 == 0 {
		goto df
	}
	ce = cc
dg:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(cd == 1) != 0 {
		goto dh
	}
	dU = aU
di:
	kb = m.G1
	if kb == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kl = m.G1
	if kl == 1 {
		f = e
		g = aS
		h = c
		i = q
		j = P
		k = r
		n = w
		l = 14
		goto a
	}
	cg = dY
	goto ay
c5:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 12
	jQ = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(ca)))
	jS = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	cb = jR
	aj = jS
	cc = jT
	goto c6
x:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = dX
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dV
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dW
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 12
	dY = 0
	goto w
c7:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	cd = j0
	goto c8
c9:
	if aj != 0 {
		aU = cb
		goto de
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = j2
	goto da
db:
	dS = 0
	m.StepsLeft = b - 1
	Fn1016(m, aT, 16820794, dS)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		dV = aT
		dW = cc
		dX = dS
		goto x
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.StepsLeft = b - 1
	j7 = Fn6046(m, aj)
	a = m.M
	b = m.StepsLeft
	ce = j7
	goto dg
dh:
	m.StepsLeft = b - 1
	j9 = Fn4020(m, aU, aj, ce)
	a = m.M
	b = m.StepsLeft
	dT = 1
	ka = m.G1
	if ka == dT {
		dV = aU
		dW = ce
		dX = dT
		goto x
	}
	dU = j9
	goto di
dj:
	dY = dU
	goto w
az:
	dZ = 1
	m.StepsLeft = b - 1
	kn = Fn4020(m, c, 16887428, dZ)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == dZ {
		f = e
		g = cg
		h = c
		i = q
		j = P
		k = r
		n = w
		l = 15
		goto a
	}
	d0 = kn
	goto aA
aB:
	kq = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = kq
	goto aC
aD:
	m.StepsLeft = b - 1
	ks = m.T0[aV].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		f = e
		g = aV
		h = c
		i = q
		j = P
		k = r
		n = w
		l = 16
		goto a
	}
	A = ks
	goto aE
aF:
	ak = P
	goto aG
aH:
	switch ak {
	case 0:
	default:
		aY = A
		aZ = ak
		bd = w
		goto a0
	case 4:
		R = A
		d2 = ak
		goto aP
	}
	Q = base.B2i32(A&1 == 0)
	goto aI
aJ:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(d == 17) != 0 {
		goto dk
	}
	d1 = A
dl:
	aW = d1
	goto aK
dk:
	m.StepsLeft = b - 1
	ky = Fn2680(m, A)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		f = e
		g = A
		h = c
		i = q
		j = Q
		k = r
		n = w
		l = 17
		goto a
	}
	d1 = ky
	goto dl
aL:
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	goto aM
aN:
	m.StepsLeft = b - 1
	kC = Fn3921(m, c, 16815418, v)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		f = e
		g = aW
		h = c
		i = q
		j = Q
		k = r
		n = w
		l = 18
		goto a
	}
	ch = kC
	goto aO
aQ:
	S = d2
	goto aR
aS:
	d3 = R >> 1
	d4 = d3
	ap = base.I64_extend_i32_s(d3)
	goto aV
aT:
	m.StepsLeft = b - 1
	mE = Fn2682(m, R)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		f = e
		g = R
		h = c
		i = q
		j = S
		k = r
		n = w
		l = 19
		goto a
	}
	ev = mE
	goto aU
aW:
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ap
	aX = v + 16
	goto aX
aY:
	m.StepsLeft = b - 1
	kL = Fn3921(m, c, 16779439, aX)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		f = e
		g = aX
		h = c
		i = q
		j = S
		k = r
		n = ap
		l = 20
		goto a
	}
	ci = kL
	goto aZ
a1:
	cj = 0
	kP = m.G1
	if kP == 2 {
		goto dm
	}
	a0 = aY
	a1 = cj
	al = cj
dn:
	kX = m.G1
	if kX == 2 {
		goto do
	}
	B = cj
dp:
	k4 = m.G1
	d5 = 0
	if base.B2i32(k4 == d5)|base.B2i32(B == d5) != 0 {
		goto dq
	}
	a2 = a0
dr:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(B == 1) != 0 {
		goto ds
	}
	s = a2
dt:
	la = m.G1
	if la == 0 {
		goto du
	}
	am = a1
dv:
	lc = m.G1
	if am != 0 {
		goto dw
	}
	d7 = 1
dx:
	if d7 != 0 {
		goto dy
	}
	T = am
dz:
	lg = m.G1
	if lg == 0 {
		goto dA
	}
	cm = al
dB:
	li = m.G1
	if li|cm == 0 {
		goto dC
	}
	a3 = cm
dD:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(B == 3) != 0 {
		goto dE
	}
	a4 = T
dF:
	lm = m.G1
	if lm == 0 {
		goto dG
	}
	an = a4
	cn = a3
dH:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(B == 4) != 0 {
		goto dI
	}
	ao = cn
dJ:
	lq = m.G1
	if lq == 0 {
		goto dK
	}
	co = an
dL:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(B == 5) != 0 {
		goto dM
	}
	cp = co
dN:
	lv = m.G1
	if cp != 0 {
		goto dO
	}
	eb = 1
dP:
	if eb == 0 {
		a5 = s
		goto i
	}
	ec = cp
	ed = ao
dQ:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(B == 6) != 0 {
		goto dR
	}
	ee = s
dS:
	a5 = ee
i:
	lz = m.G1
	if lz == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lJ = m.G1
	if lJ == 1 {
		f = e
		g = aY
		h = c
		i = q
		j = aZ
		k = r
		n = bd
		l = 21
		goto a
	}
	a6 = ef
	goto a2
dm:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 12
	kT = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(ck)))
	kV = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	a0 = kU
	a1 = kW
	al = kV
	goto dn
b:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = L
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = I
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = K
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 12
	ef = 0
	goto y
do:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	B = k3
	goto dp
dq:
	cl = 0
	m.StepsLeft = b - 1
	k5 = Fn5004(m, a0, 2801, cl, cl)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		I = a0
		J = a1
		K = al
		L = cl
		goto b
	}
	a2 = k5
	goto dr
ds:
	m.StepsLeft = b - 1
	k8 = Fn4036(m, a2)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	k9 = m.G1
	if k9 == d6 {
		I = a2
		J = a1
		K = al
		L = d6
		goto b
	}
	s = k8
	goto dt
du:
	m.StepsLeft = b - 1
	lb = Fn650(m)
	a = m.M
	b = m.StepsLeft
	am = lb
	goto dv
dw:
	d7 = lc
	goto dx
dy:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(B == 2) != 0 {
		goto dU
	}
	d8 = am
dV:
	T = d8
	goto dz
dU:
	m.StepsLeft = b - 1
	le = Fn646(m)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		I = s
		J = am
		K = al
		L = 2
		goto b
	}
	d8 = le
	goto dV
dA:
	lh = *(*int32)(unsafe.Add(a, uint32(T+12)))
	cm = base.B2i32(lh != 1)
	goto dB
dC:
	m.StepsLeft = b - 1
	d9 = Fn601(m, T)
	a = m.M
	b = m.StepsLeft
	ea = base.B2i32(d9 == 0)
	if d9 == 0 {
		an = T
		cn = ea
		goto dH
	}
	a3 = ea
	goto dD
dE:
	m.StepsLeft = b - 1
	lk = Fn3995(m, s)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		I = s
		J = T
		K = a3
		L = 3
		goto b
	}
	a4 = lk
	goto dF
dG:
	if a4 == 0 {
		ec = a4
		ed = a3
		goto dQ
	}
	a5 = s
	goto i
dI:
	m.StepsLeft = b - 1
	lo = Fn606(m, s)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		I = s
		J = an
		K = cn
		L = 4
		goto b
	}
	ao = lo
	goto dJ
dK:
	lr = base.B2i32(an == ao)
	if an == ao {
		a5 = s
		goto i
	}
	co = lr
	goto dL
dM:
	m.StepsLeft = b - 1
	lt = Fn3995(m, s)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		I = s
		J = co
		K = ao
		L = 5
		goto b
	}
	cp = lt
	goto dN
dO:
	eb = lv
	goto dP
dR:
	m.StepsLeft = b - 1
	lx = Fn4104(m, s)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		I = s
		J = ec
		K = ed
		L = 6
		goto b
	}
	ee = lx
	goto dS
dT:
	ef = a5
	goto y
a3:
	cr = 0
	lL = m.G1
	if lL == 2 {
		goto dW
	}
	ct = c
	x = a6
	eg = cr
dX:
	lT = m.G1
	if lT == 2 {
		goto dY
	}
	cu = cr
dZ:
	l1 = m.G1
	if l1 == 0 {
		goto d0
	}
	eh = cr
	a7 = eg
d1:
	l3 = m.G1
	if l3 == 0 {
		goto d2
	}
d3:
	l5 = m.G1
	ei = 0
	if base.B2i32(l5 == ei)|base.B2i32(cu == ei) != 0 {
		goto d4
	}
	cw = x
d5:
	l8 = m.G1
	if l8 == 0 {
		goto d6
	}
d7:
	cx = cw
d8:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(cu == 1) != 0 {
		goto d9
	}
ea:
	mc = m.G1
	if mc == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mm = m.G1
	if mm == 1 {
		f = e
		g = a6
		h = c
		i = q
		j = aZ
		k = r
		n = bd
		l = 22
		goto a
	}
	goto a4
dW:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 12
	lP = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	lR = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ct = lQ
	x = lR
	eg = lS
	goto dX
A:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = el
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = ct
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = a7
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 12
	goto z
dY:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 4
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	cu = lZ
	goto dZ
d0:
	l2 = m.G0
	cv = l2 - 16
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = x
	eh = base.B2i32(x == 0)
	a7 = cv
	goto d1
d2:
	if eh != 0 {
		goto B
	}
	if x&3 != 0 {
		goto B
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if l4&31 == 5 {
		cx = x
		goto d8
	}
B:
	goto d3
d4:
	m.StepsLeft = b - 1
	l6 = Fn2845(m, x, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		ek = x
		el = 0
		goto A
	}
	cw = l6
	goto d5
d6:
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cw
	goto d7
d9:
	m.StepsLeft = b - 1
	ma = Fn4079(m, ct, cx)
	a = m.M
	b = m.StepsLeft
	ej = 1
	mb = m.G1
	if mb == ej {
		ek = cx
		el = ej
		goto A
	}
	goto ea
eb:
	m.G0 = a7 + 16
	goto z
a5:
	em = q + 8
	a9 = r + 1
	en = base.B2i32(a9 != 13)
	if a9 != 13 {
		b9 = en
		q = em
		P = a8
		r = a9
		w = be
		goto as
	}
	eo = en
	ep = em
	eq = a9
	goto a6
a7:
	er = 1
	m.StepsLeft = b - 1
	mp = Fn4020(m, c, 16886834, er)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == er {
		f = e
		g = eo
		h = c
		i = ep
		j = a8
		k = eq
		n = be
		l = 23
		goto a
	}
	goto a8
ba:
	m.G0 = v - -64
	m.StepsLeft = b
	return es
}
func Fn1512(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, db, dc, dd, de, df, e, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, c, a2, b0, b1, a3, a4, b2 int32
	var w, a5, a6, x, y, z, A, B, C, D, E, dy, dz, dA, dB, dC int32
	var dD, dE, aC, dF, b3, dG, b4, ag, ah, g, dH, I, J, b5, aD, a7 int32
	var a8, a9, b6, b7, b8, ba, b9, bb, bc, dI, aE, ca, aF, bd, be, bf int32
	var cb, cc, cd, bg, ce, bh, bi, dJ, aG, cf, aH, bj, bk, bl, cg, ch int32
	var ci, bm, cj, bn, bo, dK, aI, ck, aJ, bp, bq, br, cl, cm, cn, bs int32
	var co, cp, bt, dL, ai, cq, aK, bu, bv, bw, cr, cs, bx, ct, by, cu int32
	var cv, cw, cx, cy, cz, cA, aj, ak, K, al, am, an, cB, bz, cC, ao int32
	var ap, cD, bA, F, aq, bB, ar, as, dM, cE, cF, L, N, G, dN, aL int32
	var at, bC, bD, cG, dO, cH, cI, cJ, cK, j, l, cL, h, k, bE, i int32
	var aM, aN, aO, dP, dQ, aP, dR, cM, au, aQ, dS, cN, cO, dT, dU, av int32
	var aw, ax, ay, dV, cP, dW, dX, aR, dY, cQ, cR, cS, aS, aT, aU, dZ int32
	var cT, az, aV, d0, d1, aA, d2, d3, cU, d4, aW, d5, cV, cW, cX, d6 int32
	var cY, bF, d7, cZ, c0, c1, c2, aB, aX, aY, aZ, a0, d8, bG, c3, c4 int32
	var c5, c6, c7, H, n, o, p, q, r, s, t, u, v, d9, a1, c8 int32
	var c9, da, ea, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, eb, ec, ed, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ee, ef, eg, eh, ei int32
	var ej, f, ek, el, em int32
	d = 0
	db = m.G1
	if db == 2 {
		goto d
	}
	c = l0
	a2 = d
	b0 = d
	b1 = d
	a3 = d
	a4 = d
	b2 = d
	w = d
	a5 = d
	a6 = d
	x = d
	y = d
	z = d
	A = d
	B = d
	C = d
	D = d
	E = d
e:
	dy = m.G1
	if dy == 2 {
		goto f
	}
	aC = d
g:
	dF = m.G1
	if dF == 0 {
		goto h
	}
	ag = b0
	ah = b1
	g = b2
i:
	dH = m.G1
	if dH == 0 {
		goto j
	}
	cv = a2
	cw = ag
	cx = ah
	cy = a3
	cz = a4
	cA = w
	aj = a5
	ak = a6
	K = x
	al = z
	am = A
	an = B
k:
	cB = c
	bz = cv
	cC = cw
	ao = cx
	ap = cy
	cD = cz
	bA = g
	F = cA
	aq = y
	bB = C
	ar = D
	as = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto m
	}
	L = cB
	N = cC
	G = cD
n:
	dN = m.G1
	if dN == 0 {
		goto o
	}
	cH = L
	cI = bz
	cJ = N
	cK = ap
	j = bA
	l = bB
p:
	cL = cH
	h = cI
	k = cJ
	bE = ao
	i = cK
	aM = aq
	aN = ar
	aO = as
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto r
	}
	aP = cL
s:
	dR = m.G1
	if dR == 0 {
		goto t
	}
	au = aP
	aQ = bE
u:
	dS = m.G1
	if dS == 0 {
		goto v
	}
	av = aQ
	aw = aM
	ax = aN
	ay = aO
w:
	dV = m.G1
	cP = 0
	if base.B2i32(dV == cP)|base.B2i32(aC == cP) != 0 {
		goto x
	}
	aR = au
y:
	dY = m.G1
	if aR != 0 {
		goto z
	}
	cQ = 1
A:
	if cQ == 0 {
		H = aR
		n = h
		o = k
		p = av
		q = i
		r = j
		s = aw
		t = l
		u = ax
		v = ay
		goto a
	}
	cR = aR
	cS = av
	aS = aw
	aT = ax
	aU = ay
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	az = cR
	aV = cS
D:
	d0 = m.G1
	if d0 == 0 {
		goto E
	}
	aA = aV
F:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aC == 1) != 0 {
		goto G
	}
	aW = az
H:
	d5 = m.G1
	if aW != 0 {
		goto I
	}
	cV = 1
J:
	if cV == 0 {
		H = aW
		n = h
		o = k
		p = aA
		q = i
		r = j
		s = aS
		t = l
		u = aT
		v = aU
		goto a
	}
	cW = aW
	cX = aA
K:
	d6 = m.G1
	if d6 == 0 {
		goto L
	}
	c0 = h
	c1 = cX
M:
	c2 = cW
	aB = c0
	aX = c1
	aY = aS
	aZ = aT
	a0 = aU
N:
	d8 = m.G1
	if d8 == 0 {
		goto O
	}
	c5 = c2
	c6 = k
	c7 = i
P:
	H = c5
	n = aB
	o = c6
	p = aX
	q = c7
	r = j
	s = aY
	t = l
	u = aZ
	v = a0
a:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	c9 = H
	da = F
R:
	ea = m.G1
	if ea == 0 {
		goto S
	}
	O = c9
	P = n
	Q = o
	R = p
	S = q
	T = G
	U = r
	V = da
	W = aj
	X = ak
	Y = K
	Z = s
	aa = al
	ab = am
	ac = an
	ad = t
	ae = u
	af = v
b:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aC == 2) != 0 {
		goto T
	}
U:
	ed = m.G1
	if ed == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 72
	df = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	di = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	do = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+56))
	du = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+64))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+68))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = dg
	a2 = dh
	b0 = dx
	b1 = di
	a3 = dj
	a4 = dk
	b2 = dl
	w = dm
	a5 = dn
	a6 = do
	x = dp
	y = dr
	z = dq
	A = ds
	B = dt
	C = du
	D = dv
	E = dw
	goto e
c:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bZ
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bQ
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bS
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bU
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bV
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bW
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bX
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bY
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 72
	m.StepsLeft = b
	return 0
f:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aC = dE
	goto g
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	dG = *(*int32)(unsafe.Add(a, uint32(b3+96)))
	m.StepsLeft = b - 1
	b4 = Fn6052(m, dG<<2)
	a = m.M
	b = m.StepsLeft
	ag = base.B2i32(b4 == 0)
	ah = b4
	g = b3
	goto i
j:
	if ag != 0 {
		O = c
		P = a2
		Q = ag
		R = ah
		S = a3
		T = a4
		U = g
		V = w
		W = a5
		X = a6
		Y = x
		Z = y
		aa = z
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		goto b
	}
	I = c + 40
	J = c + 20
	b5 = 0
	aD = g + 72
	a7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a7 != aD {
		goto W
	}
	b9 = a7
	bb = ag
	bc = b5
X:
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	dI = *(*int32)(unsafe.Add(a, uint32(g+168)))
	m.StepsLeft = b - 1
	aE = Fn6052(m, dI<<2)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		O = c
		P = b9
		Q = bb
		R = aE
		S = bc
		T = aD
		U = g
		V = w
		W = I
		X = J
		Y = x
		Z = y
		aa = z
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		goto b
	}
	ca = 0
	aF = g + 144
	bd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bd != aF {
		goto Y
	}
	ce = bd
	bh = bb
	bi = ca
Z:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aE
	dJ = *(*int32)(unsafe.Add(a, uint32(g+240)))
	m.StepsLeft = b - 1
	aG = Fn6052(m, dJ<<2)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		O = c
		P = ce
		Q = bh
		R = aG
		S = bi
		T = aF
		U = g
		V = w
		W = I
		X = J
		Y = x
		Z = y
		aa = z
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		goto b
	}
	cf = 0
	aH = g + 216
	bj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bj != aH {
		goto aa
	}
	cj = bj
	bn = bh
	bo = cf
ab:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bo
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aG
	dK = *(*int32)(unsafe.Add(a, uint32(g+312)))
	m.StepsLeft = b - 1
	aI = Fn6052(m, dK<<2)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		O = c
		P = cj
		Q = bn
		R = aI
		S = bo
		T = aH
		U = g
		V = w
		W = I
		X = J
		Y = x
		Z = y
		aa = z
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		goto b
	}
	ck = 0
	aJ = g + 288
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bp != aJ {
		goto ac
	}
	co = bp
	cp = bn
	bt = ck
ad:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = bt
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aI
	dL = *(*int32)(unsafe.Add(a, uint32(g+384)))
	m.StepsLeft = b - 1
	ai = Fn6052(m, dL<<2)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		O = c
		P = co
		Q = cp
		R = ai
		S = bt
		T = aJ
		U = g
		V = w
		W = I
		X = J
		Y = x
		Z = y
		aa = z
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		goto b
	}
	cq = 0
	aK = g + 360
	bu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bu != aK {
		goto ae
	}
	ct = bu
	by = cq
af:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = by
	cu = c + 36
	*(*int32)(unsafe.Add(a, uint32(cu))) = ai
	cv = ct
	cw = cu
	cx = ai
	cy = by
	cz = aK
	cA = 0
	aj = I
	ak = J
	K = c + 16
	al = c + 12
	am = g + 32
	an = c + 8
	goto k
W:
	a8 = a7
	a9 = ah
	b6 = b5
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 - 36
	b7 = a9 + 4
	b8 = b6 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(a8)))
	if aD != ba {
		a8 = ba
		a9 = b7
		b6 = b8
		goto ag
	}
	b9 = ba
	bb = b7
	bc = b8
	goto X
Y:
	be = bd
	bf = aE
	cb = ca
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = be - 36
	cc = bf + 4
	cd = cb + 1
	bg = *(*int32)(unsafe.Add(a, uint32(be)))
	if aF != bg {
		be = bg
		bf = cc
		cb = cd
		goto ah
	}
	ce = bg
	bh = cc
	bi = cd
	goto Z
aa:
	bk = bj
	bl = aG
	cg = cf
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk - 36
	ch = bl + 4
	ci = cg + 1
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if aH != bm {
		bk = bm
		bl = ch
		cg = ci
		goto ai
	}
	cj = bm
	bn = ch
	bo = ci
	goto ab
ac:
	bq = bp
	br = aI
	cl = ck
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = bq - 36
	cm = br + 4
	cn = cl + 1
	bs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if aJ != bs {
		bq = bs
		br = cm
		cl = cn
		goto aj
	}
	co = bs
	cp = cm
	bt = cn
	goto ad
ae:
	bv = bu
	bw = ai
	cr = cq
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv - 36
	cs = cr + 1
	bx = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aK != bx {
		bv = bx
		bw = bw + 4
		cr = cs
		goto ak
	}
	ct = bx
	by = cs
	goto af
m:
	cE = F << 2
	cF = *(*int32)(unsafe.Add(a, uint32(aj+cE)))
	L = base.B2i32(cF == 0)
	N = cE
	G = cF
	goto n
o:
	if L != 0 {
		H = L
		n = bz
		o = N
		p = ao
		q = ap
		r = bA
		s = aq
		t = bB
		u = ar
		v = as
		goto a
	}
	aL = am + F*72
	at = aL + 40
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	if bC == at {
		H = L
		n = bC
		o = N
		p = ao
		q = ap
		r = at
		s = aq
		t = aL
		u = ar
		v = as
		goto a
	}
	bD = bC - 36
	if bD == 0 {
		H = L
		n = bD
		o = N
		p = ao
		q = ap
		r = at
		s = aq
		t = aL
		u = ar
		v = as
		goto a
	}
	cG = N + ak
	dO = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = cG
	cI = bD
	cJ = dO
	cK = 1
	j = at
	l = aL
	goto p
r:
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = base.B2i32(h != dQ)
	goto s
t:
	if aP != 0 {
		c2 = aP
		aB = h
		aX = bE
		aY = aM
		aZ = aN
		a0 = aO
		goto N
	}
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	au = cM
	aQ = base.B2i32(cM == 0)
	goto u
v:
	if aQ != 0 {
		cR = au
		cS = aQ
		aS = aM
		aT = aN
		aU = aO
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	dU = *(*int32)(unsafe.Add(a, uint32(K)))
	av = cN
	aw = dU
	ax = cO
	ay = cN + cO*dT
	goto w
x:
	m.StepsLeft = b - 1
	dW = m.T0[au].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, ay, ax, aw)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bH = au
		bI = h
		bJ = k
		bK = av
		bL = i
		bM = G
		bN = j
		bO = F
		bP = aj
		bQ = ak
		bR = K
		bS = aw
		bT = al
		bU = am
		bV = an
		bW = l
		bX = ax
		bY = ay
		bZ = 0
		goto c
	}
	aR = dW
	goto y
z:
	cQ = dY
	goto A
C:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	az = cT
	aV = base.B2i32(cT == 0)
	goto D
E:
	if aV != 0 {
		cW = az
		cX = aV
		goto K
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = d1
	goto F
G:
	m.StepsLeft = b - 1
	d3 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, h, aA)
	a = m.M
	b = m.StepsLeft
	cU = 1
	d4 = m.G1
	if d4 == cU {
		bH = az
		bI = h
		bJ = k
		bK = aA
		bL = i
		bM = G
		bN = j
		bO = F
		bP = aj
		bQ = ak
		bR = K
		bS = aS
		bT = al
		bU = am
		bV = an
		bW = l
		bX = aT
		bY = aU
		bZ = cU
		goto c
	}
	aW = d3
	goto H
I:
	cV = d5
	goto J
L:
	cY = 36
	bF = *(*int32)(unsafe.Add(a, uint32(h+cY)))
	d7 = base.B2i32(bF == j)
	if bF == j {
		goto al
	}
	cZ = bF - cY
am:
	c0 = cZ
	c1 = d7
	goto M
al:
	cZ = 0
	goto am
O:
	bG = base.B2i32(uint32(G) <= uint32(i))
	if uint32(G) <= uint32(i) {
		H = bG
		n = aB
		o = k
		p = aX
		q = i
		r = j
		s = aY
		t = l
		u = aZ
		v = a0
		goto a
	}
	c3 = k + 4
	c4 = i + 1
	if aB != 0 {
		cL = bG
		h = aB
		k = c3
		bE = aX
		i = c4
		aM = aY
		aN = aZ
		aO = a0
		goto q
	}
	c5 = bG
	c6 = c3
	c7 = c4
	goto P
Q:
	a1 = F + 1
	c8 = base.B2i32(a1 != 5)
	if a1 != 5 {
		cB = c8
		bz = n
		cC = o
		ao = p
		ap = q
		cD = G
		bA = r
		F = a1
		aq = s
		bB = t
		ar = u
		as = v
		goto l
	}
	c9 = c8
	da = a1
	goto R
S:
	m.StepsLeft = b
	return 2
T:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bH = O
		bI = P
		bJ = Q
		bK = R
		bL = S
		bM = T
		bN = U
		bO = V
		bP = W
		bQ = X
		bR = Y
		bS = Z
		bT = aa
		bU = ab
		bV = ac
		bW = ad
		bX = ae
		bY = af
		bZ = 2
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1591(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, fc, fd, fe, ff, fg, p, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, i, c5, ap, ag, aq, c6, bt, ah, aT, ar, aU, as, ft int32
	var fu, fv, fw, fx, fy, fz, B, fA, fB, bu, at, C, bv, c7, c8, c9 int32
	var F, ai, bw, fC, fD, au, da, db, fE, fF, g, fG, dc, aV, v, e int32
	var fH, H, bx, fI, fJ, av, dd, de, df, dg, dh, I, aw, by, ax, di int32
	var dj, dk, dl, q, dm, dn, fK, fL, fM, fN, bz, bA, c, j, ay, fO int32
	var fP, fQ, do, fR, dp, dq, fS, fT, aW, az, J, bB, fU, fV, aA, dr int32
	var ds, dt, du, dv, K, aB, bC, aC, dw, dx, r, dy, dz, fW, fX, fY int32
	var fZ, bD, bE, D, bF, dA, dB, dC, f0, bG, dD, dE, aj, bH, dF, dG int32
	var dH, f1, bI, L, f2, dI, dJ, dK, z, bJ, bK, bL, dL, bM, aX, dM int32
	var f3, h, dN, aY, w, f, f4, N, bN, f5, f6, aD, dO, dP, dQ, dR int32
	var dS, O, aE, bO, aF, dT, dU, dV, dW, s, dX, dY, f7, f8, f9, ga int32
	var bP, bQ, d, k, aG, gb, gc, gd, dZ, ge, d0, d1, gf, gg, aZ, aH int32
	var P, bR, gh, gi, aI, d2, d3, d4, d5, d6, Q, aJ, bS, aK, d7, d8 int32
	var t, d9, ea, gj, gk, gl, gm, bT, bU, E, bV, eb, ec, ed, gn, bW int32
	var ee, ef, ak, bX, eg, eh, ei, gp, bY, R, gq, ej, ek, el, bZ, em int32
	var al, n, gr, aL, b0, b1, am, gs, en, gt, eo, l, A, x, y, S int32
	var an, gu, ep, a0, a1, a2, gv, b2, a3, b3, aM, eq, ao, aN, gw, a4 int32
	var er, b4, b5, b6, b7, b8, gx, gy, a5, a6, a7, a8, aO, aP, gz, es int32
	var gA, gB, G, gC, gD, et, aQ, a9, ba, eu, b9, ca, gE, cb, ev, ew int32
	var ex, ey, ez, cc, gF, eA, eB, gG, eC, gH, eD, gI, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, gJ, eE, gK, gL, cd, ce, cf, cg, bl, ch int32
	var ci, cj, ck, cl, gM, gN, gO, gP, cm, cn, bm, co, bn, cp, cq, cr int32
	var cs, ct, gQ, gR, gS, gT, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, gU, cH, gV, gW, gX, gY, gZ, eF, g0, g1, eG, eH, g2 int32
	var g3, g4, g5, g6, g7, g8, eI, g9, ha, cI, hb, cJ, cK, hc, eJ, hd int32
	var he, hf, hg, hh, hi, hj, hk, eK, hl, hm, hn, ho, hp, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, hq, eL, hr, hs, ht, hu int32
	var hv, hw, hx, eM, hy, hz, hA, hB, hC, hD, hE, aR, hF, hG, bo, hH int32
	var hI, aS, hJ, eN, hK, eO, eP, hL, hM, cY, hN, eQ, hO, hP, bp, hQ int32
	var cZ, hR, hS, c0, hT, eR, hU, hV, eS, hW, hX, hY, bq, br, hZ, h0 int32
	var h1, h2, h3, eT, h4, h5, h6, h7, h8, h9, ia, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, c1, e2, e3, e4, e5, ib, e6, ic, id, ie, ig, ih, e7 int32
	var ii, ij, c2, e8, ik, il, im, in, io, ip, iq, e9, ir, is, bs, it int32
	var c3, c4, iu, fa, iv, iw, ix, iy, iz, iA, iB, iC, fb, iD, iE, iF int32
	var iG, iH, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, iI int32
	var iJ, iK, iL, iM, iN, u, iO, iP, iQ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = fI, fL, fP, fS, fU, fX, f5, f8, gc, gf, gh, gk, hR
	o = 0
	fc = m.G1
	if fc == 2 {
		goto w
	}
	i = l0
	c5 = o
	ap = o
	ag = o
	aq = o
	c6 = o
	bt = o
	ah = o
	aT = o
	ar = o
	aU = o
	as = o
x:
	ft = m.G1
	if ft == 2 {
		goto y
	}
	B = o
z:
	fA = m.G1
	if fA == 0 {
		goto A
	}
	al = c5
	n = c6
B:
	gr = m.G1
	if gr == 0 {
		goto C
	}
	eo = al
	l = aq
	A = bt
	x = aT
	y = ar
	S = aU
	an = as
D:
	gu = m.G1
	if gu == 0 {
		goto E
	}
	a5 = eo
	a6 = ap
	a7 = ag
	a8 = ah
	aO = S
	aP = an
F:
	gz = m.G1
	es = 0
	if base.B2i32(gz == es)|base.B2i32(B == es) != 0 {
		goto G
	}
	G = a6
H:
	gC = m.G1
	if gC == 0 {
		goto I
	}
	et = a7
J:
	aQ = a5
	a9 = G
	ba = et
	eu = a8
	b9 = aO
	ca = aP
K:
	gE = m.G1
	if gE == 0 {
		goto L
	}
	bb = aQ
	bc = a9
	bd = ba
	be = l
	bf = A
	bg = eu
	bh = x
	bi = y
	bj = b9
	bk = ca
p:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(B == 1) != 0 {
		goto M
	}
N:
	gL = m.G1
	if gL == 0 {
		goto O
	}
	cd = bb
	ce = bc
	cf = bd
	cg = be
	bl = bf
	ch = bg
	ci = bh
	cj = bi
	ck = bj
	cl = bk
P:
	gM = m.G1
	if gM == 0 {
		goto Q
	}
R:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(B == 2) != 0 {
		goto S
	}
T:
	gP = m.G1
	if gP == 0 {
		goto U
	}
	cm = cd
	cn = ce
	bm = cf
	co = cg
	bn = bl
	cp = ch
	cq = ci
	cr = cj
	cs = ck
	ct = cl
V:
	gQ = m.G1
	if gQ == 0 {
		goto W
	}
X:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(B == 3) != 0 {
		goto Y
	}
Z:
	gT = m.G1
	if gT == 0 {
		goto aa
	}
	cu = i
	cv = cm
	cw = cn
	cx = bm
	cy = co
	cz = n
	cA = bn
	cB = B
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	cG = ct
ab:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(cB == 4) != 0 {
		goto ac
	}
ad:
	hp = m.G1
	if hp == 0 {
		goto ae
	}
	cL = cu
	cM = cv
	cN = cw
	cO = cx
	cP = cy
	cQ = cz
	cR = cA
	cS = cB
	cT = cC
	cU = cD
	cV = cE
	cW = cF
	cX = cG
af:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(cS == 5) != 0 {
		goto ag
	}
ah:
	ia = m.G1
	if ia == 0 {
		goto ai
	}
	eU = cL
	eV = cM
	eW = cN
	eX = cO
	eY = cP
	eZ = cQ
	e0 = cR
	e1 = cS
	c1 = cT
	e2 = cU
	e3 = cV
	e4 = cW
	e5 = cX
aj:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(e1 == 6) != 0 {
		goto ak
	}
al:
	iH = m.G1
	if iH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 48
	fg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(p)))
	fi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(p)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+44))
	fs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = fh
	c5 = fi
	ap = fs
	ag = fj
	aq = fk
	c6 = fl
	bt = fm
	ah = fn
	aT = fo
	ar = fp
	aU = fq
	as = fr
	goto x
d:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = af
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = ae
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 48
	m.StepsLeft = b
	return 0
y:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	B = fz
	goto z
A:
	fB = m.G0
	bu = fB - 16
	m.G0 = bu
	m.StepsLeft = b - 1
	at = Fn6052(m, 131100)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto an
	}
	bZ = 0
ao:
	if bZ == 0 {
		em = 48
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bu+12))) = bZ
	em = 0
ap:
	al = em
	n = bu
	goto B
an:
	C = at - 8
	if at&65535 == 0 {
		goto aq
	}
	bv = at - 4
	c7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c8 = (at+65535)&-65536 - 8
	if uint32(c8-C) <= 15 {
		goto ar
	}
	c9 = 0
as:
	F = c8 + c9
	ai = F - C
	bw = c7&-8 - ai
	if c7&3 == 0 {
		goto at
	}
	fD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	au = 1
	da = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bw | fD&au | da
	db = F + bw
	fE = *(*int32)(unsafe.Add(a, uint32(db)+4))
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = fE | au
	fF = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ai | fF&au | da
	g = C + ai
	fG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fG | au
	dc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if dc&au != 0 {
		c = C
		j = ai
		goto a
	}
	if dc&2 == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	v = aV + ai
	e = C - aV
	fH = *(*int32)(unsafe.Add(a, _consts[32]))
	if e != fH {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = 3
	if dk&dl != dl {
		c = e
		j = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dk & -2
	*(*int32)(unsafe.Add(a, _consts[33])) = v
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v | 1
e:
	z = F
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bJ&3 == 0 {
		goto b
	}
	bK = bJ & -8
	if uint32(bK) <= 65568 {
		goto b
	}
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bJ&bL | 65554
	dL = 65552
	bM = z + dL
	aX = bK - dL
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = aX | 3
	dM = bK + z
	f3 = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = f3 | bL
	h = bM + aX
	dN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	if dN&bL != 0 {
		d = bM
		k = aX
		goto c
	}
	if dN&2 == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	w = aY + aX
	f = bM - aY
	f4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if f != f4 {
		goto av
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = 3
	if dV&dW != dW {
		d = f
		k = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dV & -2
	*(*int32)(unsafe.Add(a, _consts[33])) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w | 1
b:
	bZ = z + 8
	goto ao
aq:
	z = C
	goto q
ar:
	c9 = 65536
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bw
	fC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(F))) = fC + ai
	z = F
	goto q
i:
	goto e
a:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ay&2 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ay & -2
	*(*int32)(unsafe.Add(a, uint32(c+j))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j | 1
	D = j
ax:
	if uint32(D) <= 255 {
		goto ay
	}
	if uint32(D) <= 16777215 {
		goto az
	}
	aj = 31
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bH = aj << 2
	dF = *(*int32)(unsafe.Add(a, _consts[36]))
	dG = int32(1) << (uint(aj) % 32)
	if dF&dG == 0 {
		goto aB
	}
	if aj != 31 {
		goto aC
	}
	dH = 0
aD:
	f1 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	bI = D << (uint(dH) % 32)
	L = f1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if f2&-8 == D {
		goto aF
	}
	dI = L + int32(uint32(bI)>>29)&4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	if dJ != 0 {
		bI = bI << 1
		L = dJ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dI+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto e
k:
	if av == 0 {
		c = e
		j = v
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dn = dm << 2
	fK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[37])))
	if fK == e {
		goto aG
	}
	fN = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if e == fN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = q
aI:
	if q == 0 {
		c = e
		j = v
		goto a
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = av
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bz != 0 {
		goto aK
	}
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bA == 0 {
		c = e
		j = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = q
	c = e
	j = v
	goto a
aM:
	q = 0
	goto k
aN:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = H
	c = e
	j = v
	goto a
au:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aV) <= 255 {
		goto aO
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != H {
		goto aP
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if de != 0 {
		goto aQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if df == 0 {
		goto aM
	}
	dg = df
	dh = e + 16
aR:
	aw = dg
	ax = dh
	I = aw
	by = ax
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if di != 0 {
		aw = di
		ax = I + 20
		I = aw
		by = ax
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if dj != 0 {
		aw = dj
		ax = I + 16
		I = aw
		by = ax
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	q = I
	goto k
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != bx {
		goto aN
	}
	fI = 17884440
	fJ = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = fJ & base.I32_rotl(int32(-2), int32(uint32(aV)>>3))
	c = e
	j = v
	goto a
aP:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dd
	q = H
	goto k
aQ:
	dg = de
	dh = e + 20
	goto aR
aG:
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[37]))) = q
	if q != 0 {
		goto aJ
	}
	fL = 17884444
	fM = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = fM & base.I32_rotl(int32(-2), dm)
	c = e
	j = v
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = q
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = q
	goto aL
f:
	*(*int32)(unsafe.Add(a, uint32(c+az))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az | 1
	if c != dq {
		D = az
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = az
	goto e
l:
	if aA == 0 {
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dz = dy << 2
	fW = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[37])))
	if fW == g {
		goto aS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if g == fZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = r
aU:
	if r == 0 {
		goto f
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aA
	bD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bD != 0 {
		goto aW
	}
aX:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bE == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+24)) = r
	goto f
aY:
	r = 0
	goto l
aw:
	fO = *(*int32)(unsafe.Add(a, _consts[39]))
	if fO == g {
		goto aZ
	}
	dq = *(*int32)(unsafe.Add(a, _consts[32]))
	if dq == g {
		goto a0
	}
	az = ay&-8 + j
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(ay) <= 255 {
		goto a1
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if J != g {
		goto a2
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ds != 0 {
		goto a3
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dt == 0 {
		goto aY
	}
	du = dt
	dv = g + 16
a4:
	aB = du
	aC = dv
	K = aB
	bC = aC
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if dw != 0 {
		aB = dw
		aC = K + 20
		K = aB
		bC = aC
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if dx != 0 {
		aB = dx
		aC = K + 16
		K = aB
		bC = aC
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	r = K
	goto l
aZ:
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	fP = 17884452
	fQ = *(*int32)(unsafe.Add(a, _consts[40]))
	do = fQ + j
	*(*int32)(unsafe.Add(a, _consts[40])) = do
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = do | 1
	fR = *(*int32)(unsafe.Add(a, _consts[32]))
	if c != fR {
		goto i
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = dp
	*(*int32)(unsafe.Add(a, _consts[32])) = dp
	goto e
a0:
	*(*int32)(unsafe.Add(a, _consts[32])) = c
	fS = 17884448
	fT = *(*int32)(unsafe.Add(a, _consts[33]))
	aW = fT + j
	*(*int32)(unsafe.Add(a, _consts[33])) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW | 1
	*(*int32)(unsafe.Add(a, uint32(c+aW))) = aW
	goto e
a1:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bB != J {
		*(*int32)(unsafe.Add(a, uint32(J)+8)) = bB
		*(*int32)(unsafe.Add(a, uint32(bB)+12)) = J
		goto f
	}
	fU = 17884440
	fV = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = fV & base.I32_rotl(int32(-2), int32(uint32(ay)>>3))
	goto f
a2:
	dr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dr
	r = J
	goto l
a3:
	du = ds
	dv = g + 20
	goto a4
aS:
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[37]))) = r
	if r != 0 {
		goto aV
	}
	fX = 17884444
	fY = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = fY & base.I32_rotl(int32(-2), dy)
	goto f
aT:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = r
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+24)) = r
	goto aX
ay:
	bF = D & 248
	dA = bF + 17884480
	dB = *(*int32)(unsafe.Add(a, _consts[38]))
	dC = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if dB&dC == 0 {
		goto a5
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[41])))
	bG = f0
a6:
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[41]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bG
	goto e
a5:
	*(*int32)(unsafe.Add(a, _consts[38])) = int32(int64(dC) | int64(dB))
	bG = dA
	goto a6
az:
	dD = base.I32_clz(int32(uint32(D) >> 8))
	dE = 1
	aj = int32(uint32(D)>>(uint(38-dD)%32))&dE | dD<<(uint(dE)%32) ^ 62
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[37]))) = c
	*(*int32)(unsafe.Add(a, _consts[36])) = int32(int64(dG) | int64(dF))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bH + 17884744
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto e
aC:
	dH = 25 - int32(uint32(aj)>>1)
	goto aD
aF:
	dK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dK
	goto i
j:
	goto b
c:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aG&2 == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aG & -2
	*(*int32)(unsafe.Add(a, uint32(d+k))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k | 1
	E = k
a8:
	if uint32(E) <= 255 {
		goto a9
	}
	if uint32(E) <= 16777215 {
		goto ba
	}
	ak = 31
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bX = ak << 2
	eg = *(*int32)(unsafe.Add(a, _consts[36]))
	eh = int32(1) << (uint(ak) % 32)
	if eg&eh == 0 {
		goto bc
	}
	if ak != 31 {
		goto bd
	}
	ei = 0
be:
	gp = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37])))
	bY = E << (uint(ei) % 32)
	R = gp
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if gq&-8 == E {
		goto bg
	}
	ej = R + int32(uint32(bY)>>29)&4
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	if ek != 0 {
		bY = bY << 1
		R = ek
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ej+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto b
m:
	if aD == 0 {
		d = f
		k = w
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dY = dX << 2
	f7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[37])))
	if f7 == f {
		goto bh
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if f == ga {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = s
bj:
	if s == 0 {
		d = f
		k = w
		goto c
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aD
	bP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bP != 0 {
		goto bl
	}
bm:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bQ == 0 {
		d = f
		k = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+24)) = s
	d = f
	k = w
	goto c
bn:
	s = 0
	goto m
bo:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = N
	d = f
	k = w
	goto c
av:
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aY) <= 255 {
		goto bp
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != N {
		goto bq
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dP != 0 {
		goto br
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dQ == 0 {
		goto bn
	}
	dR = dQ
	dS = f + 16
bs:
	aE = dR
	aF = dS
	O = aE
	bO = aF
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if dT != 0 {
		aE = dT
		aF = O + 20
		O = aE
		bO = aF
		goto t
	}
	dU = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if dU != 0 {
		aE = dU
		aF = O + 16
		O = aE
		bO = aF
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	s = O
	goto m
bp:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if N != bN {
		goto bo
	}
	f5 = 17884440
	f6 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = f6 & base.I32_rotl(int32(-2), int32(uint32(aY)>>3))
	d = f
	k = w
	goto c
bq:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dO
	s = N
	goto m
br:
	dR = dP
	dS = f + 20
	goto bs
bh:
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[37]))) = s
	if s != 0 {
		goto bk
	}
	f8 = 17884444
	f9 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = f9 & base.I32_rotl(int32(-2), dX)
	d = f
	k = w
	goto c
bi:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = s
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+24)) = s
	goto bm
g:
	*(*int32)(unsafe.Add(a, uint32(d+aH))) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH | 1
	if d != d1 {
		E = aH
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = aH
	goto b
n:
	if aI == 0 {
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ea = d9 << 2
	gj = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[37])))
	if gj == h {
		goto bt
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if h == gm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = t
bv:
	if t == 0 {
		goto g
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aI
	bT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bT != 0 {
		goto bx
	}
by:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bU == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+24)) = t
	goto g
bz:
	t = 0
	goto n
a7:
	gb = *(*int32)(unsafe.Add(a, _consts[39]))
	if gb == h {
		goto bA
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[32]))
	if d1 == h {
		goto bB
	}
	aH = aG&-8 + k
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aG) <= 255 {
		goto bC
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if P != h {
		goto bD
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if d3 != 0 {
		goto bE
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d4 == 0 {
		goto bz
	}
	d5 = d4
	d6 = h + 16
bF:
	aJ = d5
	aK = d6
	Q = aJ
	bS = aK
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if d7 != 0 {
		aJ = d7
		aK = Q + 20
		Q = aJ
		bS = aK
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if d8 != 0 {
		aJ = d8
		aK = Q + 16
		Q = aJ
		bS = aK
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	t = Q
	goto n
bA:
	*(*int32)(unsafe.Add(a, _consts[39])) = d
	gc = 17884452
	gd = *(*int32)(unsafe.Add(a, _consts[40]))
	dZ = gd + k
	*(*int32)(unsafe.Add(a, _consts[40])) = dZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dZ | 1
	ge = *(*int32)(unsafe.Add(a, _consts[32]))
	if d != ge {
		goto j
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = d0
	*(*int32)(unsafe.Add(a, _consts[32])) = d0
	goto b
bB:
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	gf = 17884448
	gg = *(*int32)(unsafe.Add(a, _consts[33]))
	aZ = gg + k
	*(*int32)(unsafe.Add(a, _consts[33])) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ | 1
	*(*int32)(unsafe.Add(a, uint32(d+aZ))) = aZ
	goto b
bC:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bR != P {
		*(*int32)(unsafe.Add(a, uint32(P)+8)) = bR
		*(*int32)(unsafe.Add(a, uint32(bR)+12)) = P
		goto g
	}
	gh = 17884440
	gi = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = gi & base.I32_rotl(int32(-2), int32(uint32(aG)>>3))
	goto g
bD:
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = d2
	t = P
	goto n
bE:
	d5 = d3
	d6 = h + 20
	goto bF
bt:
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[37]))) = t
	if t != 0 {
		goto bw
	}
	gk = 17884444
	gl = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = gl & base.I32_rotl(int32(-2), d9)
	goto g
bu:
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = t
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+24)) = t
	goto by
a9:
	bV = E & 248
	eb = bV + 17884480
	ec = *(*int32)(unsafe.Add(a, _consts[38]))
	ed = int32(1) << (uint(int32(uint32(E)>>3)) % 32)
	if ec&ed == 0 {
		goto bG
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[41])))
	bW = gn
bH:
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[41]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bW
	goto b
bG:
	*(*int32)(unsafe.Add(a, _consts[38])) = int32(int64(ed) | int64(ec))
	bW = eb
	goto bH
ba:
	ee = base.I32_clz(int32(uint32(E) >> 8))
	ef = 1
	ak = int32(uint32(E)>>(uint(38-ee)%32))&ef | ee<<(uint(ef)%32) ^ 62
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37]))) = d
	*(*int32)(unsafe.Add(a, _consts[36])) = int32(int64(eh) | int64(eg))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bX + 17884744
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto b
bd:
	ei = 25 - int32(uint32(ak)>>1)
	goto be
bg:
	el = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = el
	goto j
C:
	if al != 0 {
		bb = al
		bc = ap
		bd = ag
		be = aq
		bf = bt
		bg = ah
		bh = aT
		bi = ar
		bj = aU
		bk = as
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aL == 0 {
		bb = al
		bc = ap
		bd = ag
		be = aq
		bf = aL
		bg = ah
		bh = aT
		bi = ar
		bj = aU
		bk = as
		goto p
	}
	b0 = 1
	b1 = base.I32_wrap_i64(base.I64_extend_i32_u(b0) * base.I64_extend_i32_u(int32(3340)))
	m.StepsLeft = b - 1
	am = Fn6052(m, b1)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto o
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(am-4))))
	if gs&3 == 0 {
		goto o
	}
	if b1 == 0 {
		goto o
	}
	base.MemoryFill(m, am, int32(0), b1)
o:
	if am == 0 {
		cd = al
		ce = ap
		cf = ag
		cg = aq
		bl = aL
		ch = ah
		ci = am
		cj = ar
		ck = b0
		cl = as
		goto P
	}
	en = i + 432
	gt = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = en
	l = gt
	A = aL
	x = am
	y = aL + 4
	S = b0
	an = 12
	goto D
E:
	if l == 0 {
		goto bI
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if ep == 0 {
		goto bJ
	}
	a0 = ep
	a1 = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(uint32(a0+a1) >> 1)
	gv = *(*int32)(unsafe.Add(a, uint32(l+8+a2<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(gv+28)))
	if uint32(b2) < uint32(y) {
		goto bL
	}
	if uint32(b2) <= uint32(y) {
		cm = a0
		cn = a1
		bm = a2
		co = l
		bn = A
		cp = b2
		cq = x
		cr = y
		cs = S
		ct = an
		goto V
	}
	a3 = a2
	b3 = a1
bM:
	if uint32(b3) < uint32(a3) {
		a0 = a3
		a1 = b3
		goto bK
	}
	aM = a3
bN:
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aN = base.B2i32(uint32(ao) <= uint32(eq))
	if aN == 0 {
		goto bO
	}
	gw = base.B2i32(ao == 0)
	if ao == 0 {
		b4 = aM
		b5 = gw
		b6 = aN
		b7 = S
		b8 = an
		goto v
	}
	a4 = ao<<3 + 8
	er = base.B2i32(a4 < 0)
	if a4 < 0 {
		cu = i
		cv = aM
		cw = ao
		cx = er
		cy = l
		cz = n
		cA = A
		cB = B
		cC = aN
		cD = x
		cE = y
		cF = S
		cG = a4
		goto ab
	}
	b4 = aM
	b5 = er
	b6 = aN
	b7 = ao << 1
	b8 = a4
v:
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+552)))
	a5 = b4
	a6 = gy
	a7 = b5
	a8 = b6
	aO = b7
	aP = b8
	goto F
bI:
	b4 = 0
	b5 = ag
	b6 = ah
	b7 = S
	b8 = an
	goto v
bJ:
	aM = 0
	goto bN
bL:
	a3 = a0
	b3 = a2 + 1
	goto bM
bO:
	aQ = aM
	a9 = l
	ba = eq
	eu = aN
	b9 = S
	ca = an
	goto K
G:
	m.StepsLeft = b - 1
	gA = Fn1473(m, a6, l, aP)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		T = i
		U = a5
		V = a6
		W = a7
		X = l
		Y = n
		Z = A
		aa = a8
		ab = x
		ac = y
		ad = aO
		ae = aP
		af = 0
		goto d
	}
	G = gA
	goto H
I:
	if G == 0 {
		cL = i
		cM = a5
		cN = G
		cO = a7
		cP = l
		cQ = n
		cR = A
		cS = B
		cT = a8
		cU = x
		cV = y
		cW = aO
		cX = aP
		goto af
	}
	if l == 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(G+4))) = aO
	*(*int32)(unsafe.Add(a, uint32(i+432))) = G
	gD = *(*int32)(unsafe.Add(a, uint32(G)))
	et = gD
	goto J
bP:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto bQ
L:
	cb = ba - aQ
	if 1073741824 <= uint32(cb) {
		eU = i
		eV = aQ
		eW = a9
		eX = ba
		eY = l
		eZ = n
		e0 = A
		e1 = B
		c1 = cb
		e2 = x
		e3 = y
		e4 = b9
		e5 = ca
		goto aj
	}
	ev = 2
	ew = aQ << (uint(ev) % 32)
	ex = cb << (uint(ev) % 32)
	if ex != 0 {
		goto bR
	}
bS:
	ez = A + 65536
	cc = *(*int32)(unsafe.Add(a, uint32(i+432)))
	gF = *(*int32)(unsafe.Add(a, uint32(cc)))
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gF + eA
	*(*int32)(unsafe.Add(a, uint32(cc+ew+8))) = x
	eB = i + 444
	gG = *(*int32)(unsafe.Add(a, uint32(eB)))
	if uint32(y) <= uint32(gG-eA) {
		goto bT
	}
bU:
	eC = i + 448
	gH = *(*int32)(unsafe.Add(a, uint32(eC)))
	if uint32(gH) < uint32(ez) {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(x+24))) = A
	eD = i + 436
	gI = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = gI + 1
	m.G0 = n + 16
	m.StepsLeft = b
	return x
bR:
	ey = a9 + ew
	base.MemoryCopy(m, ey+12, ey+8, ex)
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(eB))) = y
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(eC))) = ez
	goto bW
M:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	eE = 1
	gK = m.G1
	if gK == eE {
		T = i
		U = bb
		V = bc
		W = bd
		X = be
		Y = n
		Z = bf
		aa = bg
		ab = bh
		ac = bi
		ad = bj
		ae = bk
		af = eE
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn6053(m, bl)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		T = i
		U = cd
		V = ce
		W = cf
		X = cg
		Y = n
		Z = bl
		aa = ch
		ab = ci
		ac = cj
		ad = ck
		ae = cl
		af = 2
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1035(m, 16781392, n)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		T = i
		U = cm
		V = cn
		W = bm
		X = co
		Y = n
		Z = bn
		aa = cp
		ab = cq
		ac = cr
		ad = cs
		ae = ct
		af = 3
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cH = 0
	gV = m.G1
	if gV == 2 {
		goto bX
	}
	eG = cH
	eH = cH
bY:
	g2 = m.G1
	if g2 == 2 {
		goto bZ
	}
	eI = cH
b0:
	g9 = m.G1
	if g9 == 0 {
		goto b1
	}
	cJ = eG
	cK = eH
b2:
	hc = m.G1
	eJ = 0
	if base.B2i32(hc == eJ)|base.B2i32(eI == eJ) != 0 {
		goto b3
	}
b4:
	he = m.G1
	if he == 0 {
		goto b5
	}
b6:
	ho = m.G1
	if ho == 1 {
		T = cu
		U = cv
		V = cw
		W = cx
		X = cy
		Y = cz
		Z = cA
		aa = cC
		ab = cD
		ac = cE
		ad = cF
		ae = cG
		af = 4
		goto d
	}
	goto ad
bX:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	g1 = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eG = g1
	eH = g0
	goto bY
b7:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cK
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = cJ
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 8
	goto b6
bZ:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	eI = g8
	goto b0
b1:
	ha = m.G0
	cI = ha - 16
	m.G0 = cI
	*(*int32)(unsafe.Add(a, uint32(cI))) = 16834106
	hb = *(*int32)(unsafe.Add(a, _consts[42]))
	cJ = hb
	cK = cI
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1433(m, cJ, 16804314, cK)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto b7
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	eL = 0
	hr = m.G1
	if hr == 2 {
		goto b8
	}
	eM = eL
b9:
	hy = m.G1
	if hy == 2 {
		goto ca
	}
	aR = eL
cb:
	hF = m.G1
	if hF == 0 {
		goto cc
	}
	bo = eM
cd:
	hH = m.G1
	if hH == 0 {
		goto ce
	}
	aS = bo
cf:
	hJ = m.G1
	if aS != 0 {
		goto cg
	}
	eN = 1
ch:
	if eN != 0 {
		goto ci
	}
	eQ = aS
cj:
	hO = m.G1
	if hO == 0 {
		goto ck
	}
	bp = eQ
cl:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(aR == 1) != 0 {
		goto cm
	}
cn:
	c0 = bp
co:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(aR == 2) != 0 {
		goto cp
	}
cq:
	hV = m.G1
	if hV == 0 {
		goto cr
	}
	eS = c0
cs:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(aR == 3) != 0 {
		goto ct
	}
cu:
	hY = m.G1
	if hY == 0 {
		goto cv
	}
cw:
	h9 = m.G1
	if h9 == 1 {
		T = cL
		U = cM
		V = cN
		W = cO
		X = cP
		Y = cQ
		Z = cR
		aa = cT
		ab = cU
		ac = cV
		ad = cW
		ae = cX
		af = 5
		goto d
	}
	goto ah
b8:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	eM = hx
	goto b9
h:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = br
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	eT = 4
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + eT
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = bq
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + eT
	goto cw
ca:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	aR = hE
	goto cb
cc:
	m.StepsLeft = b - 1
	hG = Fn4426(m)
	a = m.M
	b = m.StepsLeft
	bo = hG
	goto cd
ce:
	if bo != 0 {
		eS = bo
		goto cs
	}
	m.StepsLeft = b - 1
	hI = Fn4532(m)
	a = m.M
	b = m.StepsLeft
	aS = base.B2i32(hI == 0)
	goto cf
cg:
	eN = hJ
	goto ch
ci:
	hK = m.G1
	eO = 0
	if base.B2i32(hK == eO)|base.B2i32(aR == eO) != 0 {
		goto cx
	}
	cY = aS
cy:
	hN = m.G1
	if hN == 0 {
		c0 = cY
		goto co
	}
	eQ = cY
	goto cj
cx:
	eP = 0
	m.StepsLeft = b - 1
	hL = Fn4425(m, 930, eP)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		bq = aS
		br = eP
		goto h
	}
	cY = hL
	goto cy
ck:
	hP = *(*int32)(unsafe.Add(a, _consts[18]))
	bp = hP
	goto cl
cm:
	cZ = 1
	m.StepsLeft = b - 1
	hR = Fn6017(m, 16924180, 34, cZ, bp)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == cZ {
		bq = bp
		br = cZ
		goto h
	}
	goto cn
cp:
	eR = 1
	m.StepsLeft = b - 1
	Fn5942(m, eR)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == eR {
		bq = c0
		br = 2
		goto h
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		bq = eS
		br = 3
		goto h
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	e6 = 0
	ic = m.G1
	if ic == 2 {
		goto cz
	}
	c2 = 4
	e8 = e6
cA:
	ik = m.G1
	if ik == 2 {
		goto cB
	}
	e9 = e6
cC:
	ir = m.G1
	if ir == 0 {
		goto cD
	}
	c3 = c2
	c4 = e8
cE:
	iu = m.G1
	fa = 0
	if base.B2i32(iu == fa)|base.B2i32(e9 == fa) != 0 {
		goto cF
	}
cG:
	iw = m.G1
	if iw == 0 {
		goto cH
	}
cI:
	iG = m.G1
	if iG == 1 {
		T = eU
		U = eV
		V = eW
		W = eX
		X = eY
		Y = eZ
		Z = e0
		aa = c1
		ab = e2
		ac = e3
		ad = e4
		ae = e5
		af = 6
		goto d
	}
	goto al
cz:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 8
	ih = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(e7)))
	ij = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	c2 = ii
	e8 = ij
	goto cA
cJ:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = c3
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = c4
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 8
	goto cI
cB:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	e9 = iq
	goto cC
cD:
	is = m.G0
	bs = is - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = c1
	it = *(*int32)(unsafe.Add(a, _consts[2]))
	c3 = it
	c4 = bs
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn1016(m, c3, 16898163, c4)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto cJ
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cs, ct, cu, cv, cw, i, cx, cy, cz, cA, cB, cC, cD, cE, c int32
	var d, a1, a2, E, F, a3, S, cF, cG, cH, cI, cJ, cK, cL, o, cM int32
	var a4, cN, T, U, r, cO, a5, a6, cP, a7, a8, a9, ba, bb, am, cQ int32
	var cR, cS, an, cT, V, ao, j, cU, bc, cV, cW, bd, cX, cY, ap, cZ int32
	var be, bf, bg, bh, p, bi, g, bj, bk, s, c0, c1, bl, c2, q, G int32
	var aq, c3, c4, c5, k, c6, bm, c7, c8, bn, H, W, c9, ar, as, da int32
	var db, at, dc, t, dd, au, X, av, de, df, I, J, K, dg, bo, bp int32
	var bq, aw, br, bs, bt, dh, ax, bu, Y, ay, az, aA, aB, di, bv, Z int32
	var aa, dj, dk, dl, dm, dn, do, L, dp, dq, dr, ds, dt, bw, f, aC int32
	var h, ab, du, dv, dw, dx, dy, dz, dA, ac, dB, bx, dC, aD, dD, by int32
	var dE, dF, ad, dG, bz, bA, dH, dI, dJ, dK, dL, bB, dM, dN, u, bC int32
	var dO, dP, dQ, dR, dS, dT, dU, ae, dV, af, dW, dX, dY, N, dZ, bD int32
	var d0, d1, O, d2, aE, aF, d3, bE, d4, d5, bF, bG, d6, d7, d8, aG int32
	var aH, aI, d9, ea, eb, ec, ed, ee, bH, ef, eg, eh, bI, ei, bJ, aJ int32
	var ej, ek, ag, ah, el, bK, em, en, eo, ep, eq, bL, er, es, v, bM int32
	var et, eu, ev, ew, ex, ey, ez, ai, eA, aj, eB, eC, eD, P, eE, bN int32
	var eF, eG, Q, eH, aK, aL, eI, bO, eJ, eK, bP, bQ, eL, eM, eN, aM int32
	var aN, aO, eO, eP, eQ, eR, eS, eT, bR, eU, eV, eW, bS, bT, eX, ak int32
	var eY, aP, bU, bV, eZ, bW, e0, aQ, e1, bX, aR, e2, bY, e3, e4, e5 int32
	var e6, e7, bZ, e8, e9, aS, b0, fa, fb, fc, fd, fe, ff, fg, b1, fh int32
	var fi, al, fj, aT, aU, fk, b2, fl, fm, fn, fo, fp, fq, fr, fs, b3 int32
	var ft, fu, fv, fw, fx, aV, aW, aX, aY, fy, fz, fA, fB, fC, fD, R int32
	var fE, fF, fG, fH, b4, b5, b6, b7, b8, b9, ca, fI, aZ, fJ, fK, fL int32
	var fM, fN, cb, fO, fP, l, cc, fQ, fR, fS, fT, fU, fV, fW, cd, fX int32
	var fY, ce, fZ, cf, a0, f0, f1, cg, f2, ch, f3, f4, ci, f5, f6, cj int32
	var f7, f8, f9, ga, ck, cl, gb, cm, cn, gc, co, cp, gd, ge, gf, gg int32
	var gh, gi, gj, gk, cq, gl, gm, gn, gp, gq, w, x, y, z, A, B int32
	var C, D, gr, gs, gt, gu, gv, gw, n, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, gG, gH, cr int64
	e = 0
	cs = m.G1
	if cs == 2 {
		goto m
	}
	c = l0
	d = l1
	a1 = e
	a2 = e
	E = e
	F = e
	a3 = e
	S = e
n:
	cF = m.G1
	if cF == 2 {
		goto o
	}
	o = e
p:
	cM = m.G1
	if cM == 0 {
		goto q
	}
	T = a1
	U = a2
	r = a3
r:
	cO = m.G1
	if cO == 0 {
		goto s
	}
	V = T
	ao = U
	j = S
t:
	cU = m.G1
	bc = 0
	if base.B2i32(cU == bc)|base.B2i32(o == bc) != 0 {
		goto u
	}
	bd = V
v:
	cX = m.G1
	if cX == 0 {
		goto w
	}
	be = d
	bf = bd
	bg = ao
	bh = r
x:
	p = be
	bi = bf
	g = bg
	bj = E
	bk = F
	s = bh
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	q = bi
	G = bj
	aq = bk
A:
	c3 = m.G1
	if c3 == 0 {
		goto B
	}
	k = aq
C:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(o == 1) != 0 {
		goto D
	}
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	H = q
	W = G
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	as = W
I:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 2) != 0 {
		goto J
	}
K:
	at = as
i:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	X = H
	av = at
M:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(o == 3) != 0 {
		goto N
	}
O:
	I = X
	J = av
	K = k
c:
	dg = m.G1
	if dg == 0 {
		goto P
	}
	br = p
	bs = g
	bt = s
Q:
	dh = m.G1
	if dh == 0 {
		goto d
	}
	ax = br
	bu = I
	Y = bs
	ay = J
	az = K
	aA = bt
	aB = j
R:
	di = m.G1
	if di == 0 {
		goto S
	}
	Z = ax
	aa = bu
T:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(o == 4) != 0 {
		goto U
	}
V:
	b4 = Z
	b5 = aa
	b6 = Y
	b7 = ay
	b8 = az
	b9 = aA
	ca = aB
W:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(o == 5) != 0 {
		goto X
	}
d:
	gq = m.G1
	if gq == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 32
	cw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cx
	d = cE
	a1 = cy
	a2 = cz
	E = cA
	F = cB
	a3 = cC
	S = cD
	goto n
b:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = D
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = C
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 32
	m.StepsLeft = b
	return 0
o:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	o = cL
	goto p
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	T = a4
	U = cN
	r = a4 & 32768
	goto r
s:
	if r != 0 {
		ax = d
		bu = T
		Y = U
		ay = E
		az = F
		aA = r
		aB = S
		goto R
	}
	a5 = U & 32768
	if a5 != 0 {
		V = int32(uint32(T)>>16) & 15
		ao = a5
		j = c + 12
		goto t
	}
	a6 = 44
	cP = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	*(*int32)(unsafe.Add(a, uint32(c+a6))) = cP
	a7 = 36
	gA = *(*int64)(unsafe.Add(a, uint32(d+a7)))
	*(*int64)(unsafe.Add(a, uint32(c+a7))) = gA
	a8 = 28
	gB = *(*int64)(unsafe.Add(a, uint32(d+a8)))
	*(*int64)(unsafe.Add(a, uint32(c+a8))) = gB
	a9 = 20
	gC = *(*int64)(unsafe.Add(a, uint32(d+a9)))
	*(*int64)(unsafe.Add(a, uint32(c+a9))) = gC
	ba = 12
	bb = c + ba
	am = d + ba
	gD = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = gD
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	an = cR&-15728641 | cS&15728640
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT&983040 | an&-983041
	b4 = d
	b5 = am
	b6 = an
	b7 = E
	b8 = F
	b9 = r
	ca = S
	goto W
u:
	m.StepsLeft = b - 1
	cV = Fn3934(m, j, 17111240, V)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		w = d
		x = V
		y = ao
		z = E
		A = F
		B = r
		C = j
		D = 0
		goto b
	}
	bd = cV
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = int32(uint32(cY)>>20) & 15
	cZ = base.B2i32(ap == 0)
	if ap == 0 {
		goto d
	}
	be = d + 12
	bf = cZ
	bg = d + 20
	bh = ap
	goto x
z:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bl = g - 4
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	q = c2
	G = bl
	aq = base.B2i32(c1 != 255)
	goto A
B:
	if aq == 0 {
		goto Z
	}
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	k = c5
	goto C
Z:
	c4 = base.B2i32(q == 10)
	if q == 10 {
		I = q
		J = G
		K = c4
		goto c
	}
	goto aa
D:
	m.StepsLeft = b - 1
	Fn3951(m, j, q, k)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c7 = m.G1
	if c7 == bm {
		w = p
		x = q
		y = g
		z = G
		A = k
		B = s
		C = j
		D = bm
		goto b
	}
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	H = bn
	W = base.B2i32(bn == 0)
	goto G
H:
	if W != 0 {
		at = W
		goto i
	}
	ar = H & 3
	if ar != 0 {
		at = ar
		goto i
	}
	as = ar
	goto I
J:
	m.StepsLeft = b - 1
	Fn1499(m, c, H)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		w = p
		x = H
		y = g
		z = as
		A = k
		B = s
		C = j
		D = 2
		goto b
	}
	goto K
L:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	dd = base.B2i32(t == 0)
	if t == 0 {
		I = t
		J = dd
		K = k
		goto c
	}
	au = t & 3
	if au != 0 {
		I = t
		J = au
		K = k
		goto c
	}
	X = t
	av = au
	goto M
N:
	m.StepsLeft = b - 1
	Fn1499(m, c, X)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		w = p
		x = X
		y = g
		z = av
		A = k
		B = s
		C = j
		D = 3
		goto b
	}
	goto O
P:
	bo = 1
	bp = p + bo
	bq = g + 8
	aw = s - bo
	if aw != 0 {
		p = bp
		bi = I
		g = bq
		bj = J
		bk = K
		s = aw
		goto y
	}
	br = bp
	bs = bq
	bt = aw
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y | 32768
	bv = 12
	Z = ax + bv
	aa = c + bv
	goto T
U:
	dk = m.G1
	if dk == 2 {
		goto ab
	}
	bw = e
	f = Z
	aC = e
	h = aa
	ab = e
ac:
	du = m.G1
	if du == 2 {
		goto ad
	}
	ac = e
ae:
	dB = m.G1
	if dB == 0 {
		goto af
	}
	aD = bw
ag:
	dD = m.G1
	if dD == 0 {
		goto ah
	}
	ad = aD
ai:
	dG = m.G1
	bz = 0
	if base.B2i32(dG == bz)|base.B2i32(ac == bz) != 0 {
		goto aj
	}
	bJ = ad
ak:
	aJ = bJ
al:
	ej = m.G1
	if ej == 0 {
		goto am
	}
	ag = aJ
	ah = aC
an:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(ac == 1) != 0 {
		goto ao
	}
	ak = ah
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
	bX = ag
	aR = ab
ar:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(ac == 2) != 0 {
		goto as
	}
at:
	fx = m.G1
	if fx == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	dq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bw = dq
	f = dt
	aC = dr
	h = dp
	ab = ds
	goto ac
j:
	fH = m.G1
	if fH == 1 {
		w = Z
		x = aa
		y = Y
		z = ay
		A = az
		B = aA
		C = aB
		D = 4
		goto b
	}
	goto V
e:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aY
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aX
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 20
	goto j
ad:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ac = dA
	goto ae
af:
	gE = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h))) = gG
	bx = f + 16
	gH = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gH
	dC = *(*int32)(unsafe.Add(a, uint32(bx)))
	aD = dC
	goto ag
ah:
	by = 0
	if aD == by {
		aJ = by
		goto al
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<3)+uint32(_consts[43])))
	ad = dF << 2
	goto ai
aj:
	bA = 0
	dH = m.G1
	if dH == 2 {
		goto av
	}
	u = ad
	bC = bA
aw:
	dO = m.G1
	if dO == 2 {
		goto ax
	}
	ae = bA
ay:
	dV = m.G1
	if dV != 0 {
		goto az
	}
	af = base.B2i32(u < 0)
aA:
	dW = m.G1
	if dW == 0 {
		goto aB
	}
	N = af
aC:
	dZ = m.G1
	bD = 0
	if base.B2i32(dZ == bD)|base.B2i32(ae == bD) != 0 {
		goto aD
	}
	O = u
aE:
	d2 = m.G1
	if d2 == 0 {
		goto aF
	}
	aE = O
	aF = N
aG:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ae == 1) != 0 {
		goto aH
	}
aI:
	d5 = m.G1
	if d5 == 0 {
		goto aJ
	}
	bF = aE
	bG = aF
aK:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ae == 2) != 0 {
		goto aL
	}
aM:
	d8 = m.G1
	if d8 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ei = m.G1
	if ei == 1 {
		aV = ad
		aW = aC
		aX = ab
		aY = 0
		goto e
	}
	bJ = bI
	goto ak
av:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bB)))
	dN = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	u = dM
	bC = dN
	goto aw
f:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = aI
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aG
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aH
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	bI = 0
	goto k
ax:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	ae = dU
	goto ay
az:
	af = bC
	goto aA
aB:
	if af != 0 {
		aE = u
		aF = af
		goto aG
	}
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+552)))
	N = dY
	goto aC
aD:
	m.StepsLeft = b - 1
	d0 = Fn1430(m, N, u)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aG = u
		aH = N
		aI = 0
		goto f
	}
	O = d0
	goto aE
aF:
	if O == 0 {
		bF = O
		bG = N
		goto aK
	}
	bI = O
	goto k
aH:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d4 = m.G1
	if d4 == bE {
		aG = aE
		aH = aF
		aI = bE
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		aG = bF
		aH = bG
		aI = 2
		goto f
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aJ
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ag = h + 28
	ah = int32(12) << (uint(ek) % 32)
	goto an
ao:
	bK = 0
	em = m.G1
	if em == 2 {
		goto aO
	}
	v = ah
	bM = bK
aP:
	et = m.G1
	if et == 2 {
		goto aQ
	}
	ai = bK
aR:
	eA = m.G1
	if eA != 0 {
		goto aS
	}
	aj = base.B2i32(v < 0)
aT:
	eB = m.G1
	if eB == 0 {
		goto aU
	}
	P = aj
aV:
	eE = m.G1
	bN = 0
	if base.B2i32(eE == bN)|base.B2i32(ai == bN) != 0 {
		goto aW
	}
	Q = v
aX:
	eH = m.G1
	if eH == 0 {
		goto aY
	}
	aK = Q
	aL = P
aZ:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ai == 1) != 0 {
		goto a0
	}
a1:
	eK = m.G1
	if eK == 0 {
		goto a2
	}
	bP = aK
	bQ = aL
a3:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ai == 2) != 0 {
		goto a4
	}
a5:
	eN = m.G1
	if eN == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bT = 1
	eX = m.G1
	if eX == bT {
		aV = ag
		aW = ah
		aX = ab
		aY = bT
		goto e
	}
	ak = bS
	goto ap
aO:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 8
	eq = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bL)))
	es = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	v = er
	bM = es
	goto aP
g:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aO
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aN
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 8
	bS = 0
	goto l
aQ:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ai = ez
	goto aR
aS:
	aj = bM
	goto aT
aU:
	if aj != 0 {
		aK = v
		aL = aj
		goto aZ
	}
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+552)))
	P = eD
	goto aV
aW:
	m.StepsLeft = b - 1
	eF = Fn1430(m, P, v)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aM = v
		aN = P
		aO = 0
		goto g
	}
	Q = eF
	goto aX
aY:
	if Q == 0 {
		bP = Q
		bQ = P
		goto a3
	}
	bS = Q
	goto l
a0:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	bO = 1
	eJ = m.G1
	if eJ == bO {
		aM = aK
		aN = aL
		aO = bO
		goto g
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aM = bP
		aN = bQ
		aO = 2
		goto g
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ak
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bU = int32(1) << (uint(aP) % 32)
	cr = base.I64_extend_i32_u(bU) * 12
	if int64(uint64(cr)>>32) != 0 {
		bX = aP
		aR = bU
		goto ar
	}
	bV = base.I32_wrap_i64(cr)
	if bV != 0 {
		goto a7
	}
a8:
	bW = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bW == 0 {
		goto h
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aP<<3)+uint32(_consts[43])))
	aQ = e0 << 2
	if aQ == 0 {
		goto h
	}
	if aQ == 0 {
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	base.MemoryCopy(m, e1, bW, aQ)
h:
	goto j
a7:
	eZ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	base.MemoryCopy(m, ak, eZ, bV)
	goto a8
as:
	bY = 0
	e3 = m.G1
	if e3 == 2 {
		goto a9
	}
	aS = 12
	b0 = bY
ba:
	fa = m.G1
	if fa == 2 {
		goto bb
	}
	b1 = bY
bc:
	fh = m.G1
	if fh == 0 {
		goto bd
	}
	aT = aS
	aU = b0
be:
	fk = m.G1
	b2 = 0
	if base.B2i32(fk == b2)|base.B2i32(b1 == b2) != 0 {
		goto bf
	}
bg:
	fm = m.G1
	if fm == 0 {
		goto bh
	}
bi:
	fw = m.G1
	if fw == 1 {
		aV = bX
		aW = ak
		aX = aR
		aY = 2
		goto e
	}
	goto at
a9:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aS = e8
	b0 = e9
	goto ba
bj:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aT
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aU
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	goto bi
bb:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	b1 = fg
	goto bc
bd:
	fi = m.G0
	al = fi - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al))) = aS
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aR
	fj = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = fj
	aU = al
	goto be
bf:
	m.StepsLeft = b - 1
	Fn1016(m, aT, 16898163, aU)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bj
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aZ = 0
	fJ = m.G1
	if fJ == 2 {
		goto bk
	}
	l = c
	cc = aZ
bl:
	fQ = m.G1
	if fQ == 2 {
		goto bm
	}
	cd = aZ
bn:
	fX = m.G1
	if fX == 0 {
		goto bo
	}
	cf = aZ
	a0 = cc
bp:
	f0 = m.G1
	if f0 == 0 {
		goto bq
	}
br:
	f6 = m.G1
	cj = 0
	if base.B2i32(f6 == cj)|base.B2i32(cd == cj) != 0 {
		goto bs
	}
bt:
	f8 = m.G1
	if f8 == 0 {
		goto a
	}
bu:
	f9 = m.G1
	if f9 == 0 {
		goto bv
	}
a:
	gp = m.G1
	if gp == 1 {
		w = b4
		x = b5
		y = b6
		z = b7
		A = b8
		B = b9
		C = ca
		D = 5
		goto b
	}
	goto d
bk:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 8
	fN = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(cb)))
	fP = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	l = fO
	cc = fP
	goto bl
bw:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = l
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 8
	goto a
bm:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cd = fW
	goto bn
bo:
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = *(*int32)(unsafe.Add(a, uint32(fY+552)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ce+13))))
	cf = base.B2i32(fZ&8 == 0)
	a0 = ce
	goto bp
bq:
	if cf != 0 {
		goto bu
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	cg = l & 65535
	f2 = base.I32_div_u_s(cg, int32(640))
	ch = f1 + f2<<2
	f3 = *(*int32)(unsafe.Add(a, uint32(ch+456)))
	f4 = base.I32_div_u_s(cg, int32(20))
	ci = int32(1) << (uint(f4) % 32)
	if f3&ci == 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ch+1280)))
	if f5&ci != 0 {
		goto a
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1503(m, a0, l)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto bw
	}
	goto bt
bv:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ga&32 == 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	cl = l & 65535
	gb = base.I32_div_u_s(cl, int32(640))
	cm = ck + gb<<2 + 1692
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	gc = base.I32_div_u_s(cl, int32(20))
	co = int32(1) << (uint(gc) % 32)
	if cn&co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = int32(int64(co) | int64(cn))
	cp = ck + 12
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	ge = gd | 2
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(ge)
	goto a
Y:
	m.StepsLeft = b
	return c
}
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b6, b7, b8, b9, ca, e, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, b, g, l, n, a3, Q, v, a4, a5, aJ, aK, aL int32
	var w, co, cp, cq, cr, cs, ct, cu, q, cv, a6, R, a7, aM, x, d int32
	var cw, a8, cx, cy, o, cz, a9, aN, y, S, cA, T, U, z, cB, V int32
	var cC, ba, A, bb, B, C, D, bc, E, cD, cE, W, cF, cG, X, cH int32
	var cI, cJ, cK, cL, cM, bd, cN, cO, Y, aO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, be, cX, cY, bf, cZ, c0, c1, c2, c3, c4, c5, bg, c6, c7 int32
	var c8, bh, bi, c9, Z, da, bj, bk, db, bl, aP, aQ, aR, aS, bm, dc int32
	var G, bn, aa, dd, bo, bp, de, bq, br, bs, bt, p, H, h, I, i int32
	var F, j, r, df, J, ab, dg, dh, di, s, dj, t, dk, bu, bv, bw int32
	var bx, aT, K, by, bz, u, L, ac, bA, dl, bB, dm, bC, aU, bD, N int32
	var ad, aV, dn, do, dp, dq, bE, aW, bF, bG, dr, ae, bH, aX, aY, bI int32
	var aZ, bJ, ds, bK, dt, a0, bL, a1, bM, af, ag, ah, ai, bN, bO, bP int32
	var bQ, bR, aj, ak, al, am, O, an, ao, ap, P, aq, ar, as, at, au int32
	var du, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, dv int32
	var dw, a2, dx, dy, dz, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, dA, dB, dC, dD, dE, dF, f, dG, dH, dI int32
	var dJ int64
	k = 0
	b6 = m.G1
	if b6 == 2 {
		goto h
	}
	b = l0
	g = l1
	l = l2
	n = l3
	a3 = k
	Q = k
	v = k
	a4 = k
	a5 = k
	aJ = k
	aK = k
	aL = k
	w = k
i:
	co = m.G1
	if co == 2 {
		goto j
	}
	q = k
k:
	cv = m.G1
	if cv == 0 {
		goto l
	}
	aM = a3
	x = a4
	d = a5
m:
	cw = m.G1
	a8 = 0
	if base.B2i32(cw == a8)|base.B2i32(q == a8) != 0 {
		goto n
	}
	o = aL
o:
	cz = m.G1
	if cz == 0 {
		goto p
	}
	aN = aM
	y = aJ
	S = aK
q:
	cA = m.G1
	if cA == 0 {
		goto r
	}
	T = aN
	U = Q
	z = S
s:
	cB = m.G1
	if cB == 0 {
		goto t
	}
	ba = T
	A = v
	bb = x
	B = y
	C = w
u:
	D = ba
	bc = U
	E = bb
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cD = m.G1
	if cD == 0 {
		goto w
	}
	W = bc
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	X = W
z:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	Z = X
B:
	da = m.G1
	if Z != 0 {
		goto C
	}
	bj = 1
D:
	if bj == 0 {
		G = D
		bn = Z
		aa = E
		goto E
	}
	bk = Z
F:
	db = m.G1
	if db == 0 {
		goto G
	}
	aR = D
	aS = bk
	bm = E
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	G = aR
	bn = aS
	aa = bm
E:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	bq = g
	br = bn
	bs = aa
	bt = z
K:
	p = bq
	H = G
	h = br
	I = A
	i = bs
	F = B
	j = bt
	r = C
a:
	df = m.G1
	if df == 0 {
		goto L
	}
	J = H
	ab = I
M:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
	s = F
O:
	dj = m.G1
	if dj == 0 {
		goto P
	}
	bN = b
	bO = J
	bP = h
	bQ = ab
	bR = s
Q:
	aj = bN
	ak = p
	al = l
	am = n
	O = bO
	an = bP
	ao = bQ
	ap = i
	P = d
	aq = bR
	ar = j
	as = o
	at = q
	au = r
d:
	du = m.G1
	if du == 0 {
		goto R
	}
	bS = aj
	bT = ak
	bU = al
	bV = am
	bW = O
	bX = an
	bY = ao
	bZ = ap
	b0 = P
	b1 = aq
	b2 = ar
	b3 = as
	b4 = at
	b5 = au
S:
	dv = m.G1
	if dv == 0 {
		goto T
	}
	a2 = bS
U:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(b4 == 3) != 0 {
		goto V
	}
W:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 52
	ca = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = cb
	g = cn
	l = cc
	n = cd
	a3 = ce
	Q = cf
	v = ci
	a4 = cg
	a5 = ch
	aJ = cj
	aK = ck
	aL = cl
	w = cm
	goto i
b:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aI
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aH
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 52
	m.StepsLeft = c
	return 0
j:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	q = cu
	goto k
l:
	a6 = m.G0
	R = a6 - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = g
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a7
	aM = a6
	x = a7
	d = R
	goto m
n:
	m.StepsLeft = c - 1
	cx = Fn1616(m, g, 1005)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		av = b
		aw = g
		ax = l
		ay = n
		az = aM
		aA = Q
		aB = v
		aC = x
		aD = d
		aE = aJ
		aF = aK
		aG = aL
		aH = w
		aI = 0
		goto b
	}
	o = cx
	goto o
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = -1
	y = a9
	S = a9 & 32768
	goto q
r:
	if S != 0 {
		aj = b
		ak = g
		al = l
		am = n
		O = aN
		an = Q
		ao = v
		ap = x
		P = d
		aq = y
		ar = S
		as = o
		at = q
		au = w
		goto d
	}
	T = base.B2i32(y&983040 == 0)
	U = 1
	z = 4
	goto s
t:
	if T != 0 {
		p = g
		H = T
		h = U
		I = v
		i = x
		F = y
		j = z
		r = w
		goto a
	}
	V = int32(uint32(y)>>20) & 15
	cC = base.B2i32(V == 0)
	if V == 0 {
		p = g
		H = cC
		h = U
		I = v
		i = x
		F = V
		j = z
		r = w
		goto a
	}
	ba = 0
	A = b + 12
	bb = b + 16
	B = V
	C = o & 255
	goto u
w:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(D+A))))
	W = base.B2i32(C != cE)
	goto x
y:
	if W != 0 {
		bk = W
		goto F
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	X = cG
	goto z
A:
	cI = m.G1
	if cI == 2 {
		goto Y
	}
	Y = g
	aO = X
Z:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto aa
	}
	be = 0
ab:
	if base.B2i32(cP == 0)|base.B2i32(be == 0) != 0 {
		goto ac
	}
	bf = Y
ad:
	cZ = m.G1
	if cZ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	c9 = m.G1
	if c9 == bi {
		av = b
		aw = g
		ax = l
		ay = n
		az = D
		aA = X
		aB = A
		aC = E
		aD = d
		aE = B
		aF = z
		aG = o
		aH = C
		aI = bi
		goto b
	}
	Z = bh
	goto B
Y:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	Y = cN
	aO = cO
	goto Z
af:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aO
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	bh = 0
	goto f
aa:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	be = cW
	goto ab
ac:
	m.StepsLeft = c - 1
	cX = Fn1612(m, Y, aO)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto af
	}
	bf = cX
	goto ad
ae:
	bh = base.B2i32(bf == 0)
	goto f
C:
	bj = da
	goto D
G:
	bl = E + 8
	aP = 1
	aQ = D + aP
	if B != aQ {
		D = aQ
		bc = aP
		E = bl
		goto v
	}
	aR = aQ
	aS = aP
	bm = bl
	goto H
I:
	p = g
	H = aR
	h = aS
	I = A
	i = 0
	F = B
	j = z
	r = C
	goto a
J:
	bo = 4
	if G != bo {
		bp = *(*int32)(unsafe.Add(a, uint32(aa)))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
		de = *(*int32)(unsafe.Add(a, uint32(aa+4)))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = de
		bq = bp
		br = 0
		bs = 1
		bt = G
		goto K
	}
	p = g
	H = G
	h = 1
	I = A
	i = 0
	F = B
	j = bo
	r = C
	goto a
L:
	J = d + 12
	ab = d + 8
	goto M
N:
	m.StepsLeft = c - 1
	dh = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, ab, n, i)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		av = b
		aw = p
		ax = l
		ay = n
		az = J
		aA = h
		aB = ab
		aC = i
		aD = d
		aE = F
		aF = j
		aG = o
		aH = r
		aI = 2
		goto b
	}
	s = dh
	goto O
P:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t&32768 != 0 {
		bS = b
		bT = p
		bU = l
		bV = n
		bW = J
		bX = h
		bY = t
		bZ = i
		b0 = d
		b1 = s
		b2 = j
		b3 = o
		b4 = q
		b5 = r
		goto S
	}
	switch s {
	case 0:
		goto ag
	default:
		aj = b
		ak = p
		al = l
		am = n
		O = i
		an = h
		ao = t
		ap = i
		P = d
		aq = s
		ar = j
		as = o
		at = q
		au = r
		goto d
	case 2:
		goto ah
	}
c:
	bN = af
	bO = i
	bP = ag
	bQ = ah
	bR = ai
	goto Q
ah:
	if h != 0 {
		af = b
		ag = h
		ah = t
		ai = s
		goto c
	}
	bK = b + 12
	*(*int32)(unsafe.Add(a, uint32(bK+j<<3+4))) = 10
	dt = 255
	*(*uint8)(unsafe.Add(a, uint32(bK+j))) = uint8(dt)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	bL = 16
	a1 = int32(uint32(a0)>>(uint(bL)%32))&15 - 1
	if a1 != 0 {
		goto ai
	}
	bM = a0 & -16711681
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	af = b
	ag = a1
	ah = t
	ai = s
	goto c
ag:
	if h != 0 {
		goto ak
	}
	bI = j<<3 + b
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != aZ {
		goto al
	}
am:
	bJ = bI + 20
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ds
	af = bJ
	ag = aZ
	ah = t
	ai = s
	goto c
ak:
	if t&786432 != 0 {
		aj = b
		ak = p
		al = l
		am = n
		O = -1
		an = h
		ao = t
		ap = i
		P = d
		aq = s
		ar = j
		as = o
		at = q
		au = r
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bv = int32(uint32(t)>>20) & 15
	if 4 <= uint32(bv) {
		goto an
	}
	ae = bv
ao:
	bH = b + 12
	*(*uint8)(unsafe.Add(a, uint32(bH+ae))) = uint8(o)
	aX = bH + ae<<3
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = dk
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = bu
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae<<20 - -1048576 | aY&-16711681 | (aY&983040 + 65536)
	af = b
	ag = aY
	ah = aX
	ai = bu
	goto c
an:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = 15
	aT = int32(uint32(bw)>>16) & bx
	K = int32(uint32(bw)>>20) & bx
	if aT != K {
		goto ap
	}
aq:
	ae = aT
	goto ao
ap:
	if K == 0 {
		goto e
	}
	by = b + 16
	bz = b + 12
	u = 0
	L = 0
	ac = 1
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = L + bz
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dl != 255 {
		aW = u
		goto g
	}
	bB = by + L<<3
	dm = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dm != 10 {
		aW = u
		goto g
	}
	bC = L + 1
	if uint32(bC) < uint32(u) {
		goto as
	}
	aU = bC
at:
	if uint32(K) <= uint32(aU) {
		goto e
	}
	if uint32(ac) < uint32(u) {
		goto au
	}
	bD = ac
av:
	N = by + bD<<3
	ad = aU
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = ad + bz
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if dn == 255 {
		goto ax
	}
ay:
	dJ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = dJ
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(N))) = 10
	dq = 255
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(dq)
	aW = ad + 1
g:
	bF = 1
	bG = L + bF
	if bG != K {
		u = aW
		L = bG
		ac = ac + bF
		goto ar
	}
e:
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr&-15728641 | aT<<20
	goto aq
as:
	aU = u
	goto at
au:
	bD = u
	goto av
az:
	bE = ad + 1
	if uint32(bE) < uint32(K) {
		N = N + 8
		ad = bE
		goto aw
	}
	goto e
ax:
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if do == 10 {
		goto az
	}
	goto ay
al:
	*(*int32)(unsafe.Add(a, uint32(bI+16))) = aZ
	goto am
ai:
	bM = a1<<(uint(bL)%32) | a0&-983041
	goto aj
R:
	m.G0 = P + 16
	m.StepsLeft = c
	return O
T:
	dw = *(*int32)(unsafe.Add(a, _consts[44]))
	a2 = dw
	goto U
V:
	m.StepsLeft = c - 1
	Fn1016(m, a2, 16818388, 0)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		av = a2
		aw = bT
		ax = bU
		ay = bV
		az = bW
		aA = bX
		aB = bY
		aC = bZ
		aD = b0
		aE = b1
		aF = b2
		aG = b3
		aH = b5
		aI = 3
		goto b
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cA, cB, cC, cD, cE, h, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, y, j, N, O, bg, bh, bi, bj, bk, bl, cP, cQ, cR, cS, cT int32
	var cU, cV, c, cW, bm, bn, bo, k, q, W, z, A, l, cX, cY, B int32
	var X, cZ, r, c0, bp, c1, bq, c2, c3, aA, c4, aB, c5, c6, Y, c7 int32
	var br, c8, c9, da, db, dc, Z, dd, de, df, dg, aC, aD, aE, bs, dh int32
	var di, dj, dk, dl, dm, dn, bt, do, dp, C, aF, aa, ab, dq, bu, bv int32
	var dr, ds, ac, dt, bw, du, bx, dv, dw, dx, dy, dz, dA, ad, dB, dC int32
	var dD, by, bz, dE, aG, dF, aH, aI, dG, dH, ae, dI, dJ, dK, bA, s int32
	var aJ, dL, dM, D, dN, dO, af, dP, bB, dQ, dR, dS, dT, dU, bC, dV int32
	var dW, P, aK, dX, dY, dZ, d0, d1, d2, d3, aL, d4, bD, d5, d6, aM int32
	var d7, d8, d9, aN, ea, eb, bE, ec, bF, ed, ee, ef, bG, bH, eg, eh int32
	var ei, ej, ek, el, bI, em, en, eo, bJ, ep, ag, eq, er, es, t, u int32
	var et, bK, eu, ev, ew, ex, ey, ez, eA, eB, ah, eC, eD, eE, eF, eG int32
	var eH, eI, aO, eJ, bL, eK, eL, aP, eM, aQ, eN, eO, bM, bN, eP, eQ int32
	var eR, eS, eT, bO, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, aR, e4 int32
	var ai, bP, e5, aS, bQ, bR, bS, aj, E, n, e6, ak, e7, e8, al, e9 int32
	var fa, fb, F, fc, bT, aT, am, fd, fe, ff, aU, fg, bU, bV, fh, fi int32
	var fj, Q, an, fk, bW, fl, fm, fn, fo, fp, bX, fq, fr, ao, bY, fs int32
	var aV, ft, fu, fv, fw, fx, fy, fz, fA, bZ, fB, fC, aW, fD, fE, fF int32
	var b0, fG, fH, fI, fJ, fK, fL, b1, fM, fN, fO, b2, fP, G, fQ, v int32
	var fR, ap, fS, fT, fU, aX, fV, aY, fW, aZ, b3, b4, aq, ar, fX, H int32
	var fY, fZ, f0, f1, f2, I, f3, f4, f5, f6, f7, f8, as, at, au, av int32
	var J, b5, f9, ga, gb, gc, gd, ge, gf, a0, gg, gh, b6, w, b7, gi int32
	var b8, a1, gj, b9, gk, gl, a2, gm, a3, gn, gp, ca, gq, cb, a4, gr int32
	var cc, cd, gs, gt, gu, gv, gw, gx, K, gy, gz, gA, ce, gB, cf, L int32
	var a5, aw, gC, cg, ch, a6, ci, x, gD, gE, o, gF, gG, ax, gH, cj int32
	var gI, gJ, gK, gL, gM, ck, gN, gO, R, a7, gP, gQ, gR, gS, gT, gU int32
	var gV, a8, gW, cl, gX, gY, a9, gZ, g0, g1, ba, g2, g3, cm, g4, cn int32
	var g5, g6, g7, co, cp, g8, g9, ha, hb, hc, hd, cq, he, hf, hg, cr int32
	var hh, ay, hi, hj, hk, S, hl, cs, hm, hn, ho, bb, hp, T, hq, hr int32
	var hs, ht, hu, hv, hw, hx, az, hy, hz, hA, hB, hC, hD, hE, bc, hF int32
	var ct, hG, hH, bd, hI, be, hJ, hK, cu, cv, hL, hM, hN, hO, hP, cw int32
	var hQ, hR, hS, hT, hU, hV, hW, bf, hX, hY, cx, hZ, cy, h0, U, h1 int32
	var d, e, f, g, h2, h3, h4, h5, h6, h7, i, h8, h9, ia int32
	var ib, V, cz, ic int64
	_, _ = eN, hJ
	p = 0
	cA = m.G1
	if cA == 2 {
		goto t
	}
	y = l0
	j = l1
	N = l2
	O = l3
	V = l4
	bg = p
	bh = p
	bi = p
	bj = p
	bk = p
	bl = p
u:
	cP = m.G1
	if cP == 2 {
		goto v
	}
	c = p
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
	bo = bg
	k = bi
	q = bj
	W = bl
y:
	z = bo
	A = bh
	l = bk
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = m.G1
	if cX == 0 {
		goto z
	}
	B = z
	X = A
A:
	cZ = m.G1
	if cZ == 0 {
		goto B
	}
	r = X
C:
	c0 = m.G1
	if r != 0 {
		goto D
	}
	bp = 1
E:
	if bp != 0 {
		goto F
	}
	aB = B
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	Y = aB
I:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(c == 1) != 0 {
		goto J
	}
	aG = Y
K:
	dF = m.G1
	if dF == 0 {
		s = aG
		aJ = r
		goto e
	}
	aH = aG
	aI = r
L:
	dG = m.G1
	if dG == 0 {
		goto M
	}
	ae = aH
N:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(c == 2) != 0 {
		goto O
	}
	bA = ae
P:
	s = bA
	aJ = aI
e:
	dL = m.G1
	if dL == 0 {
		goto Q
	}
	D = aJ
R:
	dN = m.G1
	if dN == 0 {
		goto S
	}
	af = s
T:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(c == 3) != 0 {
		goto U
	}
	ag = af
V:
	eq = m.G1
	if eq == 0 {
		goto W
	}
	t = ag
	u = D
X:
	et = m.G1
	if u != 0 {
		goto Y
	}
	bK = 1
Z:
	if bK != 0 {
		goto aa
	}
ab:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(c == 5) != 0 {
		goto ac
	}
	aR = t
ad:
	e4 = m.G1
	if e4 == 0 {
		z = aR
		A = u
		goto b
	}
	ai = aR
	bP = u
ae:
	e5 = m.G1
	if e5 == 0 {
		goto af
	}
	bR = bP
	bS = l
ag:
	aj = ai
	E = bR
	n = bS
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = m.G1
	if e6 != 0 {
		goto ah
	}
	ak = base.B2i32(y == 0)
ai:
	e7 = m.G1
	if e7 == 0 {
		goto aj
	}
	al = ak
ak:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	F = al
am:
	fc = m.G1
	if fc == 0 {
		goto an
	}
	am = E
ao:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 7) != 0 {
		goto ap
	}
	aU = F
aq:
	fg = m.G1
	if fg == 0 {
		L = aU
		a5 = am
		aw = n
		goto f
	}
	bU = aU
	bV = am
ar:
	fh = m.G1
	if fh == 0 {
		goto as
	}
	Q = bU
	an = bV
at:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
	G = an
av:
	fQ = m.G1
	if fQ != 0 {
		goto aw
	}
	v = base.B2i32(G == 2)
ax:
	fR = m.G1
	if fR == 0 {
		goto ay
	}
	ap = Q
az:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(c == 9) != 0 {
		goto aA
	}
	aX = ap
aB:
	fV = m.G1
	if fV == 0 {
		z = aX
		A = G
		l = v
		goto b
	}
	aY = aX
aC:
	fW = m.G1
	if fW == 0 {
		goto aD
	}
	aq = aY
	ar = G
aE:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 10) != 0 {
		goto aF
	}
	cf = aq
aG:
	L = cf
	a5 = ar
	aw = v
f:
	gC = m.G1
	if gC == 0 {
		goto aH
	}
	ch = a5
aI:
	a6 = L
	ci = ch
	x = aw
aJ:
	gD = m.G1
	if gD == 0 {
		goto aK
	}
	o = ci
aL:
	gF = m.G1
	if gF == 0 {
		goto aM
	}
	ax = a6
aN:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(c == 11) != 0 {
		goto aO
	}
	ay = ax
aP:
	hi = m.G1
	if hi == 0 {
		goto aQ
	}
	S = ay
aR:
	hl = m.G1
	if y != 0 {
		goto aS
	}
	cs = 1
aT:
	if cs != 0 {
		goto aU
	}
	T = S
aV:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(c == 13) != 0 {
		goto aW
	}
aX:
	hW = m.G1
	if hW == 0 {
		aj = T
		E = o
		n = x
		goto d
	}
	bf = T
aY:
	hX = m.G1
	if hX == 0 {
		goto aZ
	}
	cx = bf
a0:
	hZ = m.G1
	if hZ == 0 {
		goto a1
	}
a2:
	U = cx
c:
	h1 = m.G1
	if h1 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 48
	cE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ib = *(*int64)(unsafe.Add(a, uint32(h)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = cF
	j = cO
	N = cG
	O = cH
	V = ib
	bg = cI
	bh = cJ
	bi = cK
	bj = cL
	bk = cM
	bl = cN
	goto u
a:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = g
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = W
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 48
	m.StepsLeft = b
	return 0
v:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	c = cV
	goto w
x:
	bm = m.G0
	bn = bm - 4112
	m.G0 = bn
	bo = bm
	k = bn
	q = j + 56
	W = j + 24
	goto y
z:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	B = cY
	X = base.B2i32(0 <= V)
	goto A
B:
	if X != 0 {
		aH = B
		aI = X
		goto L
	}
	r = base.B2i32(y == 0)
	goto C
D:
	bp = c0
	goto E
F:
	c1 = m.G1
	bq = 0
	if base.B2i32(c1 == bq)|base.B2i32(c == bq) != 0 {
		goto a4
	}
	aA = B
a5:
	c4 = m.G1
	if c4 == 0 {
		s = aA
		aJ = r
		goto e
	}
	aB = aA
	goto G
a4:
	m.StepsLeft = b - 1
	c2 = Fn1906(m, B, N, O)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		d = B
		e = r
		f = l
		g = 0
		goto a
	}
	aA = c2
	goto a5
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	Y = c6
	goto I
J:
	br = 0
	c8 = m.G1
	if c8 == 2 {
		goto a6
	}
	aC = Y
	aD = N
	aE = O
	bs = br
a7:
	dh = m.G1
	if dh == 2 {
		goto a8
	}
	bt = br
a9:
	do = m.G1
	if do == 0 {
		goto ba
	}
	aF = aD
	aa = aE
	ab = bs
bb:
	dq = m.G1
	bu = 0
	if base.B2i32(dq == bu)|base.B2i32(bt == bu) != 0 {
		goto bc
	}
	ac = aa
bd:
	dt = m.G1
	if dt == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = 1
	dE = m.G1
	if dE == bz {
		d = Y
		e = r
		f = l
		g = bz
		goto a
	}
	aG = by
	goto K
a6:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(Z)))
	de = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	df = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aC = dd
	aD = de
	aE = df
	bs = dg
	goto a7
bf:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	by = 0
	goto g
a8:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bt = dn
	goto a9
ba:
	dp = m.G0
	C = dp - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aD
	aF = C + 8
	aa = C + 4
	ab = C
	goto bb
bc:
	bv = 1
	m.StepsLeft = b - 1
	dr = Fn5909(m, aC, aF, bv, aa)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == bv {
		goto bf
	}
	ac = dr
	goto bd
be:
	if ac != 0 {
		goto bg
	}
	du = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bx = du
bh:
	m.G0 = ab + 16
	by = bx
	goto g
bg:
	if ac == 76 {
		goto bi
	}
	bw = ac
bj:
	*(*int32)(unsafe.Add(a, _consts[45])) = bw
	bx = -1
	goto bh
bi:
	bw = 8
	goto bj
M:
	dH = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	ae = dH
	goto N
O:
	m.StepsLeft = b - 1
	dJ = Fn5900(m, ae, N, O, V)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		d = ae
		e = aI
		f = l
		g = 2
		goto a
	}
	bA = dJ
	goto P
Q:
	if s == 0 {
		goto bk
	}
	if 0 <= s {
		U = s
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, _consts[45]))
	D = base.B2i32(dM != 27)
	goto R
bk:
	U = 0
	goto c
S:
	if D != 0 {
		ai = s
		bP = D
		goto ae
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	af = dO
	goto T
U:
	bB = 0
	dQ = m.G1
	if dQ == 2 {
		goto bl
	}
	P = af
	aK = bB
bm:
	dX = m.G1
	if dX == 2 {
		goto bn
	}
	aL = bB
bo:
	d4 = m.G1
	bD = 0
	if base.B2i32(d4 == bD)|base.B2i32(aL == bD) != 0 {
		goto bp
	}
	aM = aK
bq:
	d7 = m.G1
	if d7 == 0 {
		goto br
	}
	aN = aM
bs:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aL == 1) != 0 {
		goto bt
	}
	bF = P
bu:
	ed = m.G1
	if ed == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ep = m.G1
	if ep == 1 {
		d = af
		e = D
		f = l
		g = 3
		goto a
	}
	ag = bJ
	goto V
bl:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bC)))
	dW = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	P = dV
	aK = dW
	goto bm
i:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bH
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = P
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bG
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	bJ = 0
	goto h
bn:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aL = d3
	goto bo
bp:
	m.StepsLeft = b - 1
	d5 = Fn1043(m, P, 17212264)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bG = aK
		bH = 0
		goto i
	}
	aM = d5
	goto bq
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+16)))
	aN = d9
	goto bs
bt:
	m.StepsLeft = b - 1
	eb = Fn1043(m, P, 17212264)
	a = m.M
	b = m.StepsLeft
	bE = 1
	ec = m.G1
	if ec == bE {
		bG = aN
		bH = bE
		goto i
	}
	bF = eb
	goto bu
bv:
	ee = *(*int32)(unsafe.Add(a, uint32(bF+24)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+20)))
	bJ = aN & (ef ^ -1) & 10
	goto h
W:
	er = base.B2i32(ag == 0)
	if ag == 0 {
		z = er
		A = D
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	t = es
	u = base.B2i32(y == 0)
	goto X
Y:
	bK = et
	goto Z
aa:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(c == 4) != 0 {
		goto bw
	}
bx:
	e0 = m.G1
	if e0 == 0 {
		z = t
		A = u
		goto b
	}
	goto ab
bw:
	ev = m.G1
	if ev == 2 {
		goto by
	}
	ah = t
bz:
	eC = m.G1
	if eC == 2 {
		goto bA
	}
	aO = 0
bB:
	eJ = m.G1
	bL = 0
	if base.B2i32(eJ == bL)|base.B2i32(aO == bL) != 0 {
		goto bC
	}
	aP = ah
bD:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(aO == 1) != 0 {
		goto bE
	}
j:
	eZ = m.G1
	if eZ == 1 {
		d = t
		e = u
		f = l
		g = 4
		goto a
	}
	goto bx
by:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	ah = eB
	goto bz
k:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bN
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + bO
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bM
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + bO
	goto j
bA:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aO = eI
	goto bB
bC:
	m.StepsLeft = b - 1
	eK = Fn1043(m, ah, 17212264)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		bM = ah
		bN = 0
		goto k
	}
	aP = eK
	goto bD
bE:
	aQ = 1
	m.StepsLeft = b - 1
	eN = Fn4380(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == aQ {
		bM = aP
		bN = aQ
		goto k
	}
	goto j
ac:
	m.StepsLeft = b - 1
	e2 = Fn4425(m, 1411, t)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		d = t
		e = u
		f = l
		g = 5
		goto a
	}
	aR = e2
	goto ad
af:
	aS = *(*int32)(unsafe.Add(a, _consts[45]))
	bQ = base.B2i32(aS == 6)
	if bQ != 0 {
		bR = aS
		bS = bQ
		goto ag
	}
	if aS != 52 {
		cx = ai
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j+52))) = 16860990
	U = ai
	goto c
ah:
	ak = aj
	goto ai
aj:
	if ak != 0 {
		bU = ak
		bV = E
		goto ar
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(j)))
	al = e8
	goto ak
al:
	m.StepsLeft = b - 1
	fa = Fn1894(m, al, 3, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		d = al
		e = E
		f = n
		g = 6
		goto a
	}
	F = fa
	goto am
an:
	bT = 0
	aT = base.B2i32(F&1 == bT)
	if aT != bT {
		am = aT
		goto ao
	}
	L = F >> 1
	a5 = aT
	aw = n
	goto f
ap:
	m.StepsLeft = b - 1
	fe = Fn2657(m, F)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		d = F
		e = am
		f = n
		g = 7
		goto a
	}
	aU = fe
	goto aq
as:
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	fj = *(*int32)(unsafe.Add(a, uint32(W)))
	Q = fj
	an = fi
	goto at
au:
	bW = 0
	fl = m.G1
	if fl == 2 {
		goto bF
	}
	ao = an
	bY = bW
bG:
	fs = m.G1
	if fs != 0 {
		goto bH
	}
	aV = 2
bI:
	ft = m.G1
	fu = m.G1
	if fu == 2 {
		goto bJ
	}
	bZ = bW
bK:
	if base.B2i32(ft == 0)|base.B2i32(bZ == 0) != 0 {
		goto bL
	}
	aW = ao
bM:
	fD = m.G1
	if fD == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fP = m.G1
	if fP == 1 {
		d = Q
		e = an
		f = n
		g = 8
		goto a
	}
	G = b2
	goto av
bO:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ao
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aV
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 8
	b2 = 0
	goto l
bF:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(bX)))
	fr = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ao = fq
	bY = fr
	goto bG
bH:
	aV = bY
	goto bI
bJ:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bZ = fA
	goto bK
bL:
	m.StepsLeft = b - 1
	fB = Fn1043(m, ao, 17212264)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto bO
	}
	aW = fB
	goto bM
bN:
	fE = *(*int32)(unsafe.Add(a, uint32(aW+140)))
	if fE != 0 {
		goto bP
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aW+136)))
	b0 = fF
bQ:
	b2 = b0
	goto l
bP:
	b0 = aV
	goto bQ
aw:
	v = n
	goto ax
ay:
	if v != 0 {
		aY = Q
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	ap = k + 12
	goto az
aA:
	m.StepsLeft = b - 1
	fT = Fn4425(m, 1409, ap)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		d = ap
		e = G
		f = v
		g = 9
		goto a
	}
	aX = fT
	goto aB
aD:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	b3 = base.B2i32(aZ != -1)
	if b3 != 0 {
		b4 = 1
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = b4
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = aZ
		aq = aZ + b4
		ar = k + 12
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 8
	a6 = -1
	ci = b3
	x = v
	goto aJ
aF:
	H = 0
	fY = m.G1
	if fY == 2 {
		goto bR
	}
	as = aq
	at = ar
	au = H
	av = H
	J = H
	b5 = H
bS:
	f9 = m.G1
	if f9 == 2 {
		goto bT
	}
	a0 = H
bU:
	gg = m.G1
	if gg == 0 {
		goto bV
	}
	w = b5
	b7 = H
bW:
	gi = m.G1
	if gi == 0 {
		goto bX
	}
	a1 = J
bY:
	gj = m.G1
	b9 = 0
	if base.B2i32(gj == b9)|base.B2i32(a0 == b9) != 0 {
		goto bZ
	}
	a2 = a1
b0:
	gm = m.G1
	if gm == 0 {
		a4 = a2
		goto m
	}
	a3 = a2
b1:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(a0 == 1) != 0 {
		goto b2
	}
	cb = a3
b3:
	a4 = cb
m:
	gr = m.G1
	if gr == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gB = m.G1
	if gB == 1 {
		d = aq
		e = ar
		f = v
		g = 10
		goto a
	}
	cf = ce
	goto aG
bR:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 24
	f2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(I)))
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	as = f3
	at = f4
	au = f5
	av = f6
	J = f7
	b5 = f8
	goto bS
o:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cd
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(K))) = as
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = w
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 24
	ce = 0
	goto n
bT:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	a0 = gf
	goto bU
bV:
	gh = m.G0
	b6 = gh - 16
	m.G0 = b6
	w = b6
	b7 = base.B2i32(J == 0)
	goto bW
bX:
	if b7 != 0 {
		a3 = J
		goto b1
	}
	cz = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if !(1000000 <= uint64(cz)) {
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
		ic = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(w))) = ic
		b8 = base.I32_wrap_i64(cz) * 1000
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = b8
		a1 = b8
		goto bY
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
	a4 = -1
	goto m
bZ:
	m.StepsLeft = b - 1
	gk = Fn5891(m, as, at, au, av, w)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		cc = a1
		cd = 0
		goto o
	}
	a2 = gk
	goto b0
b2:
	m.StepsLeft = b - 1
	gp = Fn5891(m, as, at, au, av, 0)
	a = m.M
	b = m.StepsLeft
	ca = 1
	gq = m.G1
	if gq == ca {
		cc = a3
		cd = ca
		goto o
	}
	cb = gp
	goto b3
b4:
	m.G0 = w + 16
	ce = a4
	goto n
aH:
	cg = base.B2i32(0 <= L)
	if 0 <= L {
		z = L
		A = cg
		l = aw
		goto b
	}
	ch = cg
	goto aI
aK:
	gE = *(*int32)(unsafe.Add(a, _consts[45]))
	o = base.B2i32(gE != 27)
	goto aL
aM:
	if o != 0 {
		bf = a6
		goto aY
	}
	gG = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = gG
	goto aN
aO:
	cj = 0
	gI = m.G1
	if gI == 2 {
		goto b5
	}
	R = ax
	a7 = cj
b6:
	gP = m.G1
	if gP == 2 {
		goto b7
	}
	a8 = cj
b8:
	gW = m.G1
	cl = 0
	if base.B2i32(gW == cl)|base.B2i32(a8 == cl) != 0 {
		goto b9
	}
	a9 = a7
ca:
	gZ = m.G1
	if gZ == 0 {
		goto cb
	}
	ba = a9
cc:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(a8 == 1) != 0 {
		goto cd
	}
	cn = R
ce:
	g5 = m.G1
	if g5 == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		d = ax
		e = o
		f = x
		g = 11
		goto a
	}
	ay = cr
	goto aP
b5:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 8
	gM = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(ck)))
	gO = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	R = gN
	a7 = gO
	goto b6
q:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = cp
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = R
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 8
	cr = 0
	goto p
b7:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	a8 = gV
	goto b8
b9:
	m.StepsLeft = b - 1
	gX = Fn1043(m, R, 17212264)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		co = a7
		cp = 0
		goto q
	}
	a9 = gX
	goto ca
cb:
	g0 = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+16)))
	ba = g1
	goto cc
cd:
	m.StepsLeft = b - 1
	g3 = Fn1043(m, R, 17212264)
	a = m.M
	b = m.StepsLeft
	cm = 1
	g4 = m.G1
	if g4 == cm {
		co = ba
		cp = cm
		goto q
	}
	cn = g3
	goto ce
cf:
	g6 = *(*int32)(unsafe.Add(a, uint32(cn+24)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+20)))
	cr = ba & (g7 ^ -1) & 10
	goto p
aQ:
	hj = base.B2i32(ay == 0)
	if ay == 0 {
		aj = hj
		E = o
		n = x
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	S = hk
	goto aR
aS:
	cs = hl
	goto aT
aU:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(c == 12) != 0 {
		goto cg
	}
	bb = S
ch:
	hp = m.G1
	if hp == 0 {
		aj = bb
		E = o
		n = x
		goto d
	}
	T = bb
	goto aV
cg:
	m.StepsLeft = b - 1
	hn = Fn4425(m, 1411, S)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		d = S
		e = o
		f = x
		g = 12
		goto a
	}
	bb = hn
	goto ch
aW:
	hr = m.G1
	if hr == 2 {
		goto ci
	}
	az = T
cj:
	hy = m.G1
	if hy == 2 {
		goto ck
	}
	bc = 0
cl:
	hF = m.G1
	ct = 0
	if base.B2i32(hF == ct)|base.B2i32(bc == ct) != 0 {
		goto cm
	}
	bd = az
cn:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(bc == 1) != 0 {
		goto co
	}
r:
	hV = m.G1
	if hV == 1 {
		d = T
		e = o
		f = x
		g = 13
		goto a
	}
	goto aX
ci:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	az = hx
	goto cj
s:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cv
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	cw = 4
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + cw
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = cu
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + cw
	goto r
ck:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	bc = hE
	goto cl
cm:
	m.StepsLeft = b - 1
	hG = Fn1043(m, az, 17212264)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		cu = az
		cv = 0
		goto s
	}
	bd = hG
	goto cn
co:
	be = 1
	m.StepsLeft = b - 1
	hJ = Fn4380(m, bd, be)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == be {
		cu = bd
		cv = be
		goto s
	}
	goto r
aZ:
	*(*int32)(unsafe.Add(a, uint32(j+48))) = 16790216
	hY = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(j+36))) = hY
	U = bf
	goto c
a1:
	if V < 0 {
		goto cp
	}
	cy = 16860990
cq:
	*(*int32)(unsafe.Add(a, uint32(j+48))) = cy
	h0 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(j+36))) = h0
	goto a2
cp:
	cy = 16861486
	goto cq
a3:
	m.G0 = k + 4112
	m.StepsLeft = b
	return U
}
func Fn2183(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cu, cv, cw, cx, cy, q, cz, cA, cB, cC, cD, cE, k, P, a3 int32
	var aw, a4, ax, cF, cG, cH, cI, cJ, cK, cL, e, cM, a5, a6, Q, y int32
	var cN, a7, cO, cP, d, cQ, a8, a9, cR, cS, cT, cU, cV, ay, cW, cX int32
	var cY, R, az, ba, cZ, c0, c1, c2, c3, c4, c5, bb, c6, c7, aA, c8 int32
	var bc, bd, c9, da, be, db, dc, dd, de, df, dg, dh, aB, di, dj, dk int32
	var bf, bg, dl, c, dm, bh, r, dn, S, s, do, T, dp, dq, dr, ds int32
	var dt, U, du, dv, dw, dx, aC, bi, bj, bk, dy, dz, dA, dB, dC, dD int32
	var dE, aD, dF, dG, aE, dH, V, W, aF, X, dI, bl, dJ, dK, Y, dL int32
	var dM, bm, bn, dN, dO, bo, dP, bp, bq, dQ, br, bs, dR, dS, dT, dU int32
	var dV, dW, Z, dX, dY, dZ, bt, d0, aa, d1, aG, d2, d3, d4, d5, d6 int32
	var aH, d7, d8, d9, aI, l, bu, ea, eb, ec, ed, ee, ef, eg, aJ, eh int32
	var ei, aK, bv, ab, ej, ek, el, bw, em, en, aL, eo, ac, ep, eq, bx int32
	var er, by, es, bz, bA, et, eu, ev, ew, ex, ey, aM, ez, eA, eB, bB int32
	var eC, aN, eD, eE, eF, eG, bC, eH, eI, z, eJ, bD, eK, bE, eL, eM int32
	var bF, bG, eN, eO, bH, bI, ad, ae, bJ, bK, eP, eQ, eR, bL, eS, eT int32
	var bM, A, eU, eV, af, bN, eW, eX, eY, bO, eZ, e0, bP, B, e1, e2 int32
	var ag, bQ, e3, e4, e5, bR, e6, e7, bS, C, e8, e9, ah, bT, fa, fb int32
	var fc, bU, fd, fe, bV, D, ff, fg, ai, bW, fh, fi, fj, bX, fk, fl int32
	var bY, E, fm, fn, aj, bZ, fo, fp, fq, b0, fr, fs, b1, F, ft, fu int32
	var G, b2, fv, fw, fx, b3, fy, fz, b4, aO, fA, fB, H, b5, fC, fD int32
	var fE, b6, b7, fF, b8, fG, I, J, fH, b9, fI, fJ, fK, aP, fL, aQ int32
	var fM, fN, ak, t, u, fO, al, fP, fQ, fR, fS, fT, v, fU, fV, fW int32
	var fX, fY, fZ, n, am, aR, ca, an, aS, f0, f1, f2, f3, f4, f5, f6 int32
	var aT, f7, ao, f8, cb, ap, f9, cc, ga, cd, aU, aV, aW, aX, gb, ce int32
	var gc, gd, o, ge, cf, K, aq, gf, gg, gh, L, aY, gi, gj, cg, gk int32
	var ar, gl, aZ, a0, gm, ch, ci, cj, as, ck, gn, a1, gp, a2, cl, cm int32
	var cn, co, cp, gq, gr, gs, gt, gu, gv, w, gw, gx, gy, at, gz, N int32
	var gA, cq, gB, gC, gD, cr, O, au, av, gE, cs, gF, gG, ct, gH, f int32
	var g, h, i, j, gI, gJ, gK, gL, gM, gN, x, gO, gP, gQ int32
	var gR int64
	p = 0
	cu = m.G1
	if cu == 2 {
		goto p
	}
	k = l0
	P = p
	a3 = p
	aw = p
	a4 = p
	ax = p
q:
	cF = m.G1
	if cF == 2 {
		goto r
	}
	e = p
s:
	cM = m.G1
	if cM == 0 {
		goto t
	}
	Q = a3
	y = a4
u:
	cN = m.G1
	a7 = 0
	if base.B2i32(cN == a7)|base.B2i32(e == a7) != 0 {
		goto v
	}
	d = aw
w:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	c = Q
y:
	dm = m.G1
	if dm == 0 {
		goto z
	}
	S = k
	s = P
A:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	aa = S
C:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	aN = aa
E:
	eD = m.G1
	if eD == 0 {
		goto F
	}
G:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	bC = aN
I:
	eH = m.G1
	if eH == 0 {
		goto J
	}
	z = bC
K:
	eJ = m.G1
	if z != 0 {
		goto L
	}
	bD = 1
M:
	if bD != 0 {
		goto N
	}
	bG = z
O:
	eN = m.G1
	eO = m.G1
	if eO != 0 {
		goto P
	}
	bH = d + 8
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ad = bI
	ae = bH
	bJ = base.B2i32(bI&1 == 0)
Q:
	if bJ != 0 {
		goto R
	}
	bK = 1
S:
	if bK != 0 {
		goto T
	}
	A = ad
U:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto V
	}
	af = base.B2i32(A&2 == 0)
W:
	if af != 0 {
		goto X
	}
	bN = 1
Y:
	if bN != 0 {
		goto Z
	}
	B = A
aa:
	e1 = m.G1
	e2 = m.G1
	if e2 != 0 {
		goto ab
	}
	ag = base.B2i32(B&4 == 0)
ac:
	if ag != 0 {
		goto ad
	}
	bQ = 1
ae:
	if bQ != 0 {
		goto af
	}
	C = B
ag:
	e8 = m.G1
	e9 = m.G1
	if e9 != 0 {
		goto ah
	}
	ah = base.B2i32(C&256 == 0)
ai:
	if ah != 0 {
		goto aj
	}
	bT = 1
ak:
	if bT != 0 {
		goto al
	}
	D = C
am:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto an
	}
	ai = base.B2i32(D&8 == 0)
ao:
	if ai != 0 {
		goto ap
	}
	bW = 1
aq:
	if bW != 0 {
		goto ar
	}
	E = D
as:
	fm = m.G1
	fn = m.G1
	if fn != 0 {
		goto at
	}
	aj = base.B2i32(E&32 == 0)
au:
	if aj != 0 {
		goto av
	}
	bZ = 1
aw:
	if bZ != 0 {
		goto ax
	}
	F = E
ay:
	ft = m.G1
	fu = m.G1
	if fu != 0 {
		goto az
	}
	G = base.B2i32(F&64 == 0)
aA:
	if G != 0 {
		goto aB
	}
	b2 = 1
aC:
	if b2 != 0 {
		goto aD
	}
	aO = F
aE:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto aF
	}
	H = base.B2i32(aO&128 == 0)
aG:
	if H != 0 {
		goto aH
	}
	b5 = 1
aI:
	if b5 != 0 {
		goto aJ
	}
	b7 = H
aK:
	fF = m.G1
	if fF == 0 {
		goto aL
	}
	I = b7
	J = G
aM:
	fH = m.G1
	if J != 0 {
		goto aN
	}
	b9 = 1
aO:
	if b9 == 0 {
		O = I
		au = J
		av = d
		goto d
	}
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 14) != 0 {
		goto aP
	}
	aP = J
aQ:
	fL = m.G1
	if fL == 0 {
		goto aR
	}
	ak = I
	t = aP
	u = d
aS:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(e == 15) != 0 {
		goto aT
	}
	N = ak
aU:
	gA = m.G1
	if N != 0 {
		goto aV
	}
	cq = 1
aW:
	if cq == 0 {
		O = N
		au = t
		av = u
		goto d
	}
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 16) != 0 {
		goto aX
	}
	cr = N
aY:
	O = cr
	au = t
	av = u
d:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 17) != 0 {
		goto aZ
	}
	ct = O
a0:
	gH = m.G1
	if gH == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = cz
	P = cE
	a3 = cA
	aw = cB
	a4 = cC
	ax = cD
	goto q
a:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = j
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ax
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 24
	m.StepsLeft = b
	return 0
r:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	e = cL
	goto s
t:
	a5 = m.G0
	a6 = a5 - 16
	m.G0 = a6
	Q = a5
	y = a6
	goto u
v:
	m.StepsLeft = b - 1
	cO = Fn1043(m, k, 17112008)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = k
		g = P
		h = Q
		i = aw
		j = 0
		goto a
	}
	d = cO
	goto w
x:
	a8 = 2
	a9 = 0
	cR = m.G1
	if cR == a8 {
		goto a2
	}
	R = 16887436
	az = a8
	ba = a9
a3:
	cZ = m.G1
	if cZ == 2 {
		goto a4
	}
	bb = a9
a5:
	c6 = m.G1
	if c6 == 0 {
		goto a6
	}
	aA = ba
a7:
	c8 = m.G1
	bc = 0
	if base.B2i32(c8 == bc)|base.B2i32(bb == bc) != 0 {
		goto a8
	}
	be = R
a9:
	db = m.G1
	if db == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = 1
	dl = m.G1
	if dl == bg {
		f = k
		g = P
		h = Q
		i = d
		j = bg
		goto a
	}
	c = bf
	goto y
a2:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ay)))
	cX = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	R = cW
	az = cX
	ba = cY
	goto a3
bb:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bd
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	bf = 0
	goto f
a4:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bb = c5
	goto a5
a6:
	c7 = *(*int32)(unsafe.Add(a, _consts[22]))
	aA = c7
	goto a7
a8:
	bd = 0
	m.StepsLeft = b - 1
	c9 = Fn4007(m, aA, R, az, bd)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto bb
	}
	be = c9
	goto a9
ba:
	bf = be
	goto f
z:
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	r = k + 4
b:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	S = dn
	s = r
	goto A
g:
	switch k {
	case 0:
		r = 17863916
		goto b
	default:
	case 2:
		goto bc
	case 6:
		goto bd
	}
	if k&1 != 0 {
		goto be
	}
	bh = 17865128
bf:
	r = bh
	goto b
bd:
	r = 17863912
	goto b
bc:
	r = 17863908
	goto b
be:
	bh = 17863836
	goto bf
B:
	T = 0
	dp = m.G1
	if dp == 2 {
		goto bg
	}
	aC = S
	bi = T
	bj = T
	bk = T
bh:
	dy = m.G1
	if dy == 2 {
		goto bi
	}
	aD = T
bj:
	dF = m.G1
	if dF == 0 {
		goto bk
	}
	V = aC
	W = bi
	aF = bj
	X = bk
bl:
	dI = m.G1
	bl = 0
	if base.B2i32(dI == bl)|base.B2i32(aD == bl) != 0 {
		goto bm
	}
	Y = V
bn:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto bo
	}
	bm = base.B2i32(Y == 2)
bp:
	if bm != 0 {
		goto bq
	}
	bn = 1
br:
	if bn != 0 {
		goto bs
	}
	bq = W
bt:
	dQ = m.G1
	if dQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		f = S
		g = s
		h = c
		i = d
		j = 2
		goto a
	}
	aa = bt
	goto C
bg:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	dv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aC = du
	bi = dx
	bj = dv
	bk = dw
	goto bh
i:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bs
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = br
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bt = 0
	goto h
bi:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aD = dE
	goto bj
bk:
	dG = m.G0
	aE = dG - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	dH = Fn2805(m, aC)
	a = m.M
	b = m.StepsLeft
	V = dH
	W = 2
	aF = aE
	X = aE + 15
	goto bl
bm:
	m.StepsLeft = b - 1
	dJ = Fn4764(m, V, X, 2766)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		br = V
		bs = 0
		goto i
	}
	Y = dJ
	goto bn
bo:
	bm = X
	goto bp
bq:
	bn = dL
	goto br
bs:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aD == 1) != 0 {
		goto bv
	}
	bp = W
bw:
	bq = bp
	goto bt
bv:
	m.StepsLeft = b - 1
	dO = Fn4014(m, Y)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dP = m.G1
	if dP == bo {
		br = Y
		bs = bo
		goto i
	}
	bp = dO
	goto bw
bu:
	m.G0 = aF + 16
	bt = bq
	goto h
D:
	aG = 0
	d2 = m.G1
	if d2 == 2 {
		goto bx
	}
	aI = c
	l = aa
	bu = aG
by:
	ea = m.G1
	if ea == 2 {
		goto bz
	}
	aJ = aG
bA:
	eh = m.G1
	if eh == 0 {
		goto bB
	}
	bv = aG
	ab = bu
bC:
	ej = m.G1
	if ej == 0 {
		goto bD
	}
bE:
	el = m.G1
	bw = 0
	if base.B2i32(el == bw)|base.B2i32(aJ == bw) != 0 {
		goto bF
	}
	aL = l
bG:
	eo = m.G1
	if eo == 0 {
		goto bH
	}
bI:
	ac = aL
bJ:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aJ == 1) != 0 {
		goto bK
	}
	by = ac
bL:
	es = m.G1
	if es == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		f = aa
		g = s
		h = c
		i = d
		j = 3
		goto a
	}
	aN = bB
	goto E
bx:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = d7
	l = d8
	bu = d9
	goto by
k:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bA
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aI
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ab
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	bB = 0
	goto j
bz:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aJ = eg
	goto bA
bB:
	ei = m.G0
	aK = ei - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = l
	bv = base.B2i32(l == 0)
	ab = aK
	goto bC
bD:
	if bv != 0 {
		goto l
	}
	if l&3 != 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)))
	if ek&31 == 5 {
		ac = l
		goto bJ
	}
l:
	goto bE
bF:
	m.StepsLeft = b - 1
	em = Fn2845(m, l, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bz = l
		bA = 0
		goto k
	}
	aL = em
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	goto bI
bK:
	m.StepsLeft = b - 1
	eq = Fn4079(m, aI, ac)
	a = m.M
	b = m.StepsLeft
	bx = 1
	er = m.G1
	if er == bx {
		bz = ac
		bA = bx
		goto k
	}
	by = eq
	goto bL
bM:
	m.G0 = ab + 16
	bB = by
	goto j
F:
	gR = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(y))) = gR
	goto G
H:
	m.StepsLeft = b - 1
	eF = Fn3921(m, c, 16852471, y)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		f = aN
		g = s
		h = c
		i = d
		j = 4
		goto a
	}
	bC = eF
	goto I
J:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	z = eI
	goto K
L:
	bD = eJ
	goto M
N:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 5) != 0 {
		goto bN
	}
	bF = z
bO:
	bG = bF
	goto O
bN:
	bE = 5
	m.StepsLeft = b - 1
	eL = Fn4020(m, c, 16874298, bE)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = z
		g = s
		h = c
		i = d
		j = bE
		goto a
	}
	bF = eL
	goto bO
P:
	ad = bG
	ae = s
	bJ = ax
	goto Q
R:
	bK = eN
	goto S
T:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 6) != 0 {
		goto bP
	}
	bL = ad
bQ:
	eS = m.G1
	if eS != 0 {
		goto bR
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ae)))
	bM = eT
bS:
	A = bM
	goto U
bP:
	m.StepsLeft = b - 1
	eQ = Fn4020(m, c, 16874960, 9)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = ad
		g = ae
		h = c
		i = d
		j = 6
		goto a
	}
	bL = eQ
	goto bQ
bR:
	bM = bL
	goto bS
V:
	af = ae
	goto W
X:
	bN = eU
	goto Y
Z:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 7) != 0 {
		goto bT
	}
	bO = A
bU:
	eZ = m.G1
	if eZ != 0 {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bP = e0
bW:
	B = bP
	goto aa
bT:
	m.StepsLeft = b - 1
	eX = Fn4020(m, c, 16874970, 9)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		f = A
		g = af
		h = c
		i = d
		j = 7
		goto a
	}
	bO = eX
	goto bU
bV:
	bP = bO
	goto bW
ab:
	ag = af
	goto ac
ad:
	bQ = e1
	goto ae
af:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 8) != 0 {
		goto bX
	}
	bR = B
bY:
	e6 = m.G1
	if e6 != 0 {
		goto bZ
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bS = e7
b0:
	C = bS
	goto ag
bX:
	m.StepsLeft = b - 1
	e4 = Fn4020(m, c, 16883049, 7)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		f = B
		g = ag
		h = c
		i = d
		j = 8
		goto a
	}
	bR = e4
	goto bY
bZ:
	bS = bR
	goto b0
ah:
	ah = ag
	goto ai
aj:
	bT = e8
	goto ak
al:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 9) != 0 {
		goto b1
	}
	bU = C
b2:
	fd = m.G1
	if fd != 0 {
		goto b3
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bV = fe
b4:
	D = bV
	goto am
b1:
	m.StepsLeft = b - 1
	fb = Fn4020(m, c, 16877884, 5)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		f = C
		g = ah
		h = c
		i = d
		j = 9
		goto a
	}
	bU = fb
	goto b2
b3:
	bV = bU
	goto b4
an:
	ai = ah
	goto ao
ap:
	bW = ff
	goto aq
ar:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 10) != 0 {
		goto b5
	}
	bX = D
b6:
	fk = m.G1
	if fk != 0 {
		goto b7
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bY = fl
b8:
	E = bY
	goto as
b5:
	m.StepsLeft = b - 1
	fi = Fn4020(m, c, 16883015, 7)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = D
		g = ai
		h = c
		i = d
		j = 10
		goto a
	}
	bX = fi
	goto b6
b7:
	bY = bX
	goto b8
at:
	aj = ai
	goto au
av:
	bZ = fm
	goto aw
ax:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 11) != 0 {
		goto b9
	}
	b0 = E
ca:
	fr = m.G1
	if fr != 0 {
		goto cb
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b1 = fs
cc:
	F = b1
	goto ay
b9:
	m.StepsLeft = b - 1
	fp = Fn4020(m, c, 16883155, 7)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		f = E
		g = aj
		h = c
		i = d
		j = 11
		goto a
	}
	b0 = fp
	goto ca
cb:
	b1 = b0
	goto cc
az:
	G = aj
	goto aA
aB:
	b2 = ft
	goto aC
aD:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 12) != 0 {
		goto cd
	}
	b3 = F
ce:
	fy = m.G1
	if fy != 0 {
		goto cf
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b4 = fz
cg:
	aO = b4
	goto aE
cd:
	m.StepsLeft = b - 1
	fw = Fn4020(m, c, 16877185, 8)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = F
		g = G
		h = c
		i = d
		j = 12
		goto a
	}
	b3 = fw
	goto ce
cf:
	b4 = b3
	goto cg
aF:
	H = aO
	goto aG
aH:
	b5 = fA
	goto aI
aJ:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 13) != 0 {
		goto ch
	}
	b6 = H
ci:
	b7 = b6
	goto aK
ch:
	m.StepsLeft = b - 1
	fD = Fn4020(m, c, 16868501, 9)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = H
		g = G
		h = c
		i = d
		j = 13
		goto a
	}
	b6 = fD
	goto ci
aL:
	b8 = d + 12
	fG = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b8
	J = base.B2i32(fG == 2)
	goto aM
aN:
	b9 = fH
	goto aO
aP:
	m.StepsLeft = b - 1
	fJ = Fn4020(m, c, 16882137, 6)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		f = I
		g = J
		h = c
		i = d
		j = 14
		goto a
	}
	aP = fJ
	goto aQ
aR:
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aQ == 2 {
		O = aQ
		au = aP
		av = d
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	fN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ak = aQ
	t = fM
	u = fN
	goto aS
aT:
	al = 0
	fP = m.G1
	if fP == 2 {
		goto cj
	}
	n = ak
	am = t
	aR = u
	ca = al
	an = al
	aS = al
ck:
	f0 = m.G1
	if f0 == 2 {
		goto cl
	}
	aT = al
cm:
	f7 = m.G1
	if f7 != 0 {
		goto cn
	}
	ao = base.B2i32(n == 0)
co:
	f8 = m.G1
	if f8 == 0 {
		goto cp
	}
	aW = ao
	aX = an
cq:
	gb = m.G1
	ce = 0
	if base.B2i32(gb == ce)|base.B2i32(aT == ce) != 0 {
		goto cr
	}
	o = n
cs:
	ge = m.G1
	if ge == 0 {
		goto ct
	}
	K = aW
	aq = aX
cu:
	gf = m.G1
	if gf == 0 {
		goto cv
	}
	L = aq
	aY = aS
cw:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(aT == 1) != 0 {
		goto cx
	}
	ar = K
cy:
	gl = m.G1
	if gl == 0 {
		goto cz
	}
	aZ = ar
	a0 = L
m:
	gm = m.G1
	if gm != 0 {
		goto cA
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if ch == 0 {
		goto cB
	}
	ci = ch
	cj = o + 4
cC:
	as = ci
	ck = cj
cD:
	gn = m.G1
	if gn == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gz = m.G1
	if gz == 1 {
		f = ak
		g = t
		h = c
		i = u
		j = 15
		goto a
	}
	N = at
	goto aU
cj:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 24
	fT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(v)))
	fV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n = fU
	am = fZ
	aR = fV
	ca = fW
	an = fX
	aS = fY
	goto ck
n:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cp
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = co
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 24
	at = 0
	goto c
cl:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	aT = f6
	goto cm
cn:
	ao = ca
	goto co
cp:
	if ao != 0 {
		aU = ao
		aV = an
		goto e
	}
	cb = n & 3
	if cb != 0 {
		aU = cb
		aV = an
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	f9 = base.B2i32(ap&31 != 5)
	if ap&31 != 5 {
		aU = f9
		aV = ap
		goto e
	}
	cc = n + 12
	if ap&8192 != 0 {
		goto cF
	}
	cd = cc
cG:
	as = cd
	ck = n + 8
	goto cD
e:
	aW = aU
	aX = aV
	goto cq
cF:
	ga = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = ga
	goto cG
cr:
	m.StepsLeft = b - 1
	gc = Fn1043(m, n, 17112008)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		cl = n
		cm = aW
		cn = aX
		co = aS
		cp = 0
		goto n
	}
	o = gc
	goto cs
ct:
	cf = *(*int32)(unsafe.Add(a, uint32(o+12)))
	K = cf
	aq = base.B2i32(cf == 2)
	goto cu
cv:
	if aq != 0 {
		aZ = K
		a0 = aq
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	gh = *(*int32)(unsafe.Add(a, uint32(o)))
	L = gh
	aY = gg
	goto cw
cx:
	m.StepsLeft = b - 1
	gj = Fn2181(m, K, L, aY)
	a = m.M
	b = m.StepsLeft
	cg = 1
	gk = m.G1
	if gk == cg {
		cl = o
		cm = K
		cn = L
		co = aY
		cp = cg
		goto n
	}
	ar = gj
	goto cy
cz:
	if ar != 0 {
		aZ = ar
		a0 = L
		goto m
	}
	at = 0
	goto c
cA:
	ci = aZ
	cj = a0
	goto cC
cB:
	at = 0
	goto c
cE:
	a1 = 0
	if as == a1 {
		a2 = a1
		goto o
	}
	if uint32(am) < uint32(as) {
		a2 = a1
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ck)))
	a2 = base.B2i32(uint32(am+aR) <= uint32(as+gp))
o:
	at = a2
	goto c
aV:
	cq = gA
	goto aW
aX:
	m.StepsLeft = b - 1
	gC = Fn4020(m, c, 16882825, 8)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		f = N
		g = t
		h = c
		i = u
		j = 16
		goto a
	}
	cr = gC
	goto aY
aZ:
	cs = 1
	m.StepsLeft = b - 1
	gF = Fn4020(m, c, 16886834, cs)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == cs {
		f = O
		g = au
		h = c
		i = av
		j = 17
		goto a
	}
	ct = gF
	goto a0
a1:
	m.G0 = y + 16
	m.StepsLeft = b
	return ct
}
func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, b4, b5, b6, b7, b8, v, b9, ca, cb, cc, cd, ce, cf, cg, d int32
	var f, c, s, q, bd, be, bf, ch, ci, cj, ck, cl, cm, cn, e, co int32
	var cp, bg, bh, cq, g, h, F, bi, cr, cs, bj, ct, bk, bl, bm, aG int32
	var cu, bn, cv, cw, T, cx, cy, bo, cz, ae, cA, bp, cB, cC, cD, cE int32
	var cF, af, cG, cH, cI, cJ, aH, aI, ag, bq, cK, cL, cM, cN, cO, cP int32
	var cQ, aJ, cR, cS, ah, cT, br, cU, cV, ai, bs, cW, aK, cX, bt, cY int32
	var cZ, bu, bv, bw, c0, c1, c2, c3, c4, c5, aj, c6, c7, c8, bx, c9 int32
	var w, da, db, dc, ak, G, al, am, dd, by, de, df, N, dg, bz, bA int32
	var aL, bB, aM, aN, aO, dh, di, dj, x, H, an, I, y, aP, dk, dl int32
	var bC, dm, ao, U, dn, bD, do, dp, dq, dr, ds, dt, du, dv, aQ, dw int32
	var dx, dy, dz, dA, dB, dC, bE, dD, dE, aR, bF, ap, dF, bG, dG, dH int32
	var bH, dI, dJ, dK, dL, dM, dN, bI, dO, dP, dQ, dR, dS, aS, dT, aT int32
	var dU, bJ, bK, aq, dV, V, dW, bL, dX, dY, J, dZ, bM, bN, t, z int32
	var u, A, B, C, d0, d1, d2, ar, d3, K, O, D, P, L, Q, d4 int32
	var d5, d6, d7, as, d8, d9, W, at, X, au, av, aw, ea, eb, ec, ax int32
	var ed, ee, aU, aV, ay, aW, aX, aY, ef, eg, R, Y, aZ, Z, a0, aa int32
	var eh, ei, bO, ej, az, ab, ek, bP, el, em, en, eo, ep, eq, er, es int32
	var a1, et, eu, ev, ew, ex, ey, ez, bQ, eA, eB, a2, bR, aA, eC, bS int32
	var eD, eE, bT, eF, eG, eH, eI, eJ, eK, bU, eL, eM, eN, eO, eP, a3 int32
	var eQ, a4, eR, bV, a5, aB, eS, bW, eT, eU, ac, eV, bX, a6, bY, bZ int32
	var b0, aC, ad, a7, aD, a8, a9, eW, eX, eY, ba, aE, bb, bc, eZ, b1 int32
	var e0, e1, aF, e2, b2, b3, r, e3, i, j, k, l, n, o, p, e4 int32
	var e5, e6, e7, e8, e9, E, fa, fb, fc int32
	S = 0
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	d = l0
	f = l1
	c = l2
	s = l3
	q = l4
	bd = S
	be = S
	bf = S
l:
	ch = m.G1
	if ch == 2 {
		goto m
	}
	e = S
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	g = bd
	h = be
	F = bf
	bi = S
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	aG = s
r:
	cu = m.G1
	bn = 0
	if base.B2i32(cu == bn)|base.B2i32(e == bn) != 0 {
		goto s
	}
	T = aG
t:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	ae = g
v:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	w = ae
x:
	da = m.G1
	if da == 0 {
		goto y
	}
	ak = c
	G = T
	al = q
	am = h
z:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	N = ak
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	aM = f
	aN = al
	aO = am
D:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	dj = m.G1
	if dj == 0 {
		r = G
		goto b
	}
	x = aM
	H = N
	an = G
	I = aN
	y = w
	aP = aO
G:
	dk = m.G1
	if dk == 0 {
		goto H
	}
	ao = an
	U = aP
I:
	dn = m.G1
	if U != 0 {
		goto J
	}
	bD = 1
K:
	if bD != 0 {
		goto L
	}
	bK = ao
	aq = U
M:
	dV = m.G1
	if dV != 0 {
		goto N
	}
	V = 0
O:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	J = aq
Q:
	dZ = m.G1
	if dZ == 0 {
		goto R
	}
	t = x
	z = H
	u = V
	A = I
	B = y
	C = J
c:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
	ar = C
T:
	d3 = m.G1
	if d3 == 0 {
		goto U
	}
	K = t
	O = z
	D = u
	P = A
	L = B
	Q = ar
f:
	d4 = m.G1
	if d4|L == 0 {
		aU = K
		aV = O
		ay = D
		aW = P
		aX = L
		aY = Q
		goto V
	}
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
	as = L
X:
	d8 = m.G1
	if d8 == 0 {
		goto Y
	}
	W = K
	at = O
	X = D
	au = P
	av = as
	aw = Q
Z:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(e == 9) != 0 {
		goto aa
	}
	ax = av
ab:
	ed = m.G1
	if ed == 0 {
		goto ac
	}
	aU = W
	aV = at
	ay = X
	aW = au
	aX = ax
	aY = aw
V:
	ef = m.G1
	if ef == 0 {
		goto ad
	}
	R = aU
	Y = aV
	aZ = ay
	Z = aW
	a0 = aX
	aa = aY
g:
	eh = m.G1
	if eh == 0 {
		goto ae
	}
	az = aZ
	ab = a0
af:
	ek = m.G1
	if ab != 0 {
		goto ag
	}
	bP = 1
ah:
	if bP != 0 {
		goto ai
	}
	a5 = az
	aB = ab
aj:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 11) != 0 {
		goto ak
	}
	ac = aB
al:
	eV = m.G1
	if eV == 0 {
		goto am
	}
	bZ = a5
	b0 = aa
an:
	aC = R
	ad = Y
	a7 = bZ
	aD = Z
	a8 = ac
	a9 = b0
h:
	eW = m.G1
	if eW == 0 {
		goto ao
	}
	aE = ad
	bb = a7
	bc = a8
ap:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 12) != 0 {
		goto aq
	}
	aF = aE
ar:
	e2 = m.G1
	if e2 == 0 {
		goto as
	}
at:
	r = bb
b:
	e3 = m.G1
	if e3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 32
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = b9
	f = cg
	c = ca
	s = cb
	q = cc
	bd = cd
	be = ce
	bf = cf
	goto l
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = p
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = F
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 32
	m.StepsLeft = b
	return 0
m:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	e = cn
	goto n
o:
	cp = m.G0
	bg = cp - 32
	m.G0 = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c+24)))
	cq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	g = cq
	h = bh
	F = bg
	bi = base.B2i32(bh == 0)
	goto p
q:
	if bi != 0 {
		x = f
		H = c
		an = s
		I = q
		y = g
		aP = h
		goto G
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = int32(uint32(cs)>>8) & 127
	switch bj - 95 {
	case 0, 14:
		goto av
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		t = f
		z = c
		u = s
		A = q
		B = g
		C = h
		goto c
	default:
	}
	if bj != 59 {
		t = f
		z = c
		u = s
		A = q
		B = g
		C = h
		goto c
	}
av:
	if g == 0 {
		t = f
		z = c
		u = s
		A = q
		B = g
		C = h
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = int32(uint32(ct)>>8) & 127
	switch bk - 95 {
	case 0, 14:
		goto aw
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		t = f
		z = c
		u = s
		A = q
		B = g
		C = h
		goto c
	default:
	}
	if bk != 59 {
		t = f
		z = c
		u = s
		A = q
		B = g
		C = h
		goto c
	}
aw:
	bl = 0
	bm = base.B2i32(s == bl)
	if bm != bl {
		aG = bm
		goto r
	}
	r = 1
	goto b
s:
	m.StepsLeft = b - 1
	cv = Fn2358(m, h)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = f
		j = c
		k = aG
		l = q
		n = g
		o = h
		p = 0
		goto a
	}
	T = cv
	goto t
u:
	m.StepsLeft = b - 1
	cy = Fn2358(m, g)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cz = m.G1
	if cz == bo {
		i = f
		j = c
		k = T
		l = q
		n = g
		o = h
		p = bo
		goto a
	}
	ae = cy
	goto v
w:
	bp = 0
	cB = m.G1
	if cB == 2 {
		goto ax
	}
	aH = T
	aI = ae
	ag = q
	bq = bp
ay:
	cK = m.G1
	if cK == 2 {
		goto az
	}
	aJ = bp
aA:
	cR = m.G1
	if cR == 0 {
		goto aB
	}
	ah = bq
aC:
	cT = m.G1
	br = 0
	if base.B2i32(cT == br)|base.B2i32(aJ == br) != 0 {
		goto aD
	}
	ai = ah
aE:
	if ag != 0 {
		goto aF
	}
	bs = 0
aG:
	cW = m.G1
	if cW != 0 {
		goto aH
	}
	aK = bs
aI:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(aJ == 1) != 0 {
		goto aJ
	}
aK:
	cZ = m.G1
	if cZ == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c9 = m.G1
	if c9 == 1 {
		i = f
		j = c
		k = T
		l = q
		n = ae
		o = h
		p = 2
		goto a
	}
	w = bx
	goto x
ax:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	cH = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aH = cG
	aI = cJ
	ag = cH
	bq = cI
	goto ay
j:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bw
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bv
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	bx = 0
	goto i
az:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aJ = cQ
	goto aA
aB:
	cS = *(*int32)(unsafe.Add(a, _consts[46]))
	ah = cS
	goto aC
aD:
	m.StepsLeft = b - 1
	cU = Fn2818(m, ah)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		bu = ag
		bv = ah
		bw = 0
		goto j
	}
	ai = cU
	goto aE
aF:
	bs = 6
	goto aG
aH:
	aK = ag
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3264(m, ai, aH, aI, aK)
	a = m.M
	b = m.StepsLeft
	bt = 1
	cY = m.G1
	if cY == bt {
		bu = aK
		bv = ai
		bw = bt
		goto j
	}
	goto aK
aL:
	bx = ai
	goto i
y:
	db = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = w
	ak = dc >> 15
	G = 1
	al = F + 16
	am = db
	goto z
A:
	by = 1
	m.StepsLeft = b - 1
	de = Fn2247(m, d, ak, am, 19, by, al)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == by {
		i = f
		j = ak
		k = G
		l = al
		n = w
		o = am
		p = 3
		goto a
	}
	N = de
	goto B
C:
	bz = N + 8
	bA = f + 12
	aL = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aL
	*(*int32)(unsafe.Add(a, uint32(bA))) = N
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = N
	if w == 0 {
		r = G
		goto b
	}
	bB = w & 3
	if bB != 0 {
		r = G
		goto b
	}
	aM = bB
	aN = bz
	aO = aL
	goto D
E:
	m.StepsLeft = b - 1
	Fn1499(m, d, w)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = aM
		j = N
		k = G
		l = aN
		n = w
		o = aO
		p = 4
		goto a
	}
	goto F
H:
	if an != 0 {
		K = x
		O = H
		D = an
		P = I
		L = y
		Q = aP
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bC = dl + 52
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	ao = bC
	U = dm
	goto I
J:
	bD = dn
	goto K
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 5) != 0 {
		goto aM
	}
	aT = ao
aN:
	dU = m.G1
	if dU != 0 {
		goto aO
	}
	bJ = aT >> 1
aP:
	bK = aT
	aq = bJ
	goto M
aM:
	dp = m.G1
	if dp == 2 {
		goto aQ
	}
	aQ = d
aR:
	dw = m.G1
	if dw == 2 {
		goto aS
	}
	bE = 0
aT:
	dD = m.G1
	if dD == 0 {
		goto aU
	}
	ap = aQ
aV:
	dF = m.G1
	bG = 0
	if base.B2i32(dF == bG)|base.B2i32(bE == bG) != 0 {
		goto aW
	}
	bH = ap
aX:
	dI = m.G1
	if dI == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dT = m.G1
	if dT == 1 {
		i = x
		j = H
		k = ao
		l = I
		n = y
		o = U
		p = 5
		goto a
	}
	aT = aS
	goto aN
aQ:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aQ = dv
	goto aR
aZ:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + bI
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ap
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + bI
	aS = 0
	goto d
aS:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bE = dC
	goto aT
aU:
	dE = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(dE - -64)))
	if !(0 <= aR+1073741824) {
		ap = aR
		goto aV
	}
	bF = 1
	aS = aR<<(uint(bF)%32) | bF
	goto d
aW:
	m.StepsLeft = b - 1
	dG = Fn360(m, ap)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aZ
	}
	bH = dG
	goto aX
aY:
	aS = bH
	goto d
aO:
	bJ = U
	goto aP
N:
	V = bK
	goto O
P:
	bL = 0
	m.StepsLeft = b - 1
	dX = Fn2244(m, d, aq, -1, 17, bL, bL)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		i = x
		j = H
		k = V
		l = I
		n = y
		o = aq
		p = 6
		goto a
	}
	J = dX
	goto Q
R:
	bM = x + 12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = bN
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	*(*int32)(unsafe.Add(a, uint32(bN+4))) = J
	if y != 0 {
		W = x
		at = H
		X = V
		au = I
		av = y
		aw = J
		goto Z
	}
	R = x
	Y = H
	aZ = V
	Z = I
	a0 = y
	aa = J
	goto g
S:
	m.StepsLeft = b - 1
	d1 = Fn2254(m, d, t, C, u)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		i = t
		j = z
		k = u
		l = A
		n = B
		o = C
		p = 7
		goto a
	}
	ar = d1
	goto T
U:
	if ar != 0 {
		K = t
		O = z
		D = u
		P = A
		L = B
		Q = ar
		goto f
	}
	r = 0
	goto b
W:
	m.StepsLeft = b - 1
	d6 = Fn2254(m, d, K, L, D)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		i = K
		j = O
		k = D
		l = P
		n = L
		o = Q
		p = 8
		goto a
	}
	as = d6
	goto X
Y:
	if as == 0 {
		goto a0
	}
	d9 = base.B2i32(D == 0)
	if D == 0 {
		aC = K
		ad = O
		a7 = d9
		aD = P
		a8 = as
		a9 = Q
		goto h
	}
	r = 1
	goto b
a0:
	r = 0
	goto b
aa:
	m.StepsLeft = b - 1
	eb = Fn2254(m, d, W, av, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		i = W
		j = at
		k = X
		l = au
		n = av
		o = aw
		p = 9
		goto a
	}
	ax = eb
	goto ab
ac:
	ee = base.B2i32(ax == 0)
	if ax == 0 {
		r = X
		goto b
	}
	aC = W
	ad = at
	a7 = X
	aD = au
	a8 = ee
	a9 = aw
	goto h
ad:
	eg = base.B2i32(ay == 0)
	if ay == 0 {
		R = aU
		Y = aV
		aZ = eg
		Z = aW
		a0 = aX
		aa = aY
		goto g
	}
	r = 1
	goto b
ae:
	ei = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bO = ei + 52
	ej = *(*int32)(unsafe.Add(a, uint32(bO)))
	az = bO
	ab = ej
	goto af
ag:
	bP = ek
	goto ah
ai:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 10) != 0 {
		goto a1
	}
	a4 = az
a2:
	eR = m.G1
	if eR != 0 {
		goto a3
	}
	bV = a4 >> 1
a4:
	a5 = a4
	aB = bV
	goto aj
a1:
	em = m.G1
	if em == 2 {
		goto a5
	}
	a1 = d
a6:
	et = m.G1
	if et == 2 {
		goto a7
	}
	bQ = 0
a8:
	eA = m.G1
	if eA == 0 {
		goto a9
	}
	aA = a1
ba:
	eC = m.G1
	bS = 0
	if base.B2i32(eC == bS)|base.B2i32(bQ == bS) != 0 {
		goto bb
	}
	bT = aA
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eQ = m.G1
	if eQ == 1 {
		i = R
		j = Y
		k = az
		l = Z
		n = ab
		o = aa
		p = 10
		goto a
	}
	a4 = a3
	goto a2
a5:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	a1 = es
	goto a6
be:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + bU
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aA
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + bU
	a3 = 0
	goto e
a7:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bQ = ez
	goto a8
a9:
	eB = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(eB - -64)))
	if !(0 <= a2+1073741824) {
		aA = a2
		goto ba
	}
	bR = 1
	a3 = a2<<(uint(bR)%32) | bR
	goto e
bb:
	m.StepsLeft = b - 1
	eD = Fn360(m, aA)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto be
	}
	bT = eD
	goto bc
bd:
	a3 = bT
	goto e
a3:
	bV = ab
	goto a4
ak:
	bW = 0
	m.StepsLeft = b - 1
	eT = Fn2244(m, d, aB, -1, 17, bW, bW)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = R
		j = Y
		k = a5
		l = Z
		n = aB
		o = aa
		p = 11
		goto a
	}
	ac = eT
	goto al
am:
	bX = R + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = a6
	*(*int32)(unsafe.Add(a, uint32(bX))) = ac
	bY = a6 + 4
	*(*int32)(unsafe.Add(a, uint32(bY))) = ac
	bZ = bY
	b0 = a6
	goto an
ao:
	eX = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	eY = *(*int32)(unsafe.Add(a, uint32(ad)))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aD<<(uint(ba)%32) | ba
	aE = eY >> 15
	bb = ba
	bc = eX
	goto ap
aq:
	b1 = 1
	m.StepsLeft = b - 1
	e0 = Fn2247(m, d, aE, bc, 38, b1, F)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == b1 {
		i = aC
		j = aE
		k = bb
		l = aD
		n = bc
		o = a9
		p = 12
		goto a
	}
	aF = e0
	goto ar
as:
	b2 = aC + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(b2))) = aF
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = aF
	goto at
au:
	m.G0 = F + 32
	m.StepsLeft = b
	return r
}
func Fn2516(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b0, b1, b2, b3, b4, aL, b5, b6, l, W, b7, b8, b9, ca, cb int32
	var cc, cd, X, ce, aM, cf, cg, ch, ci, cj, aN, ck, cl, aO, Y, cm int32
	var cn, co, cp, cq, cr, cs, aP, ct, cu, aQ, aR, cv, Z, aS, cw, t int32
	var cx, aa, u, cy, aT, cz, aU, cA, ab, cB, aV, g, n, cC, aW, cD int32
	var cE, v, cF, aX, cG, cH, d, w, x, cI, aY, cJ, aZ, a0, cK, cL int32
	var cM, a1, cN, cO, cP, cQ, cR, cS, cT, cU, a2, cV, cW, cX, cY, cZ int32
	var a3, a4, c0, c1, a5, ac, ad, c2, a6, c3, c4, c5, c6, c7, y, c8 int32
	var c9, da, db, e, a7, a8, a9, dc, dd, de, df, dg, dh, di, z, dj int32
	var ba, bb, bc, o, h, dk, dl, bd, ae, dm, be, bf, dn, do, dp, dq int32
	var dr, af, ds, dt, du, p, A, bg, dv, dw, dx, dy, dz, dA, dB, B int32
	var dC, dD, ag, C, dE, bh, dF, dG, D, dH, dI, E, dJ, dK, bi, dL int32
	var ah, dM, bj, dN, dO, ai, aj, ak, al, dP, dQ, dR, dS, dT, dU, am int32
	var dV, dW, dX, dY, dZ, bk, d0, bl, F, bm, q, bn, bo, G, bp, d1 int32
	var an, ao, bq, br, ap, H, bs, aq, I, i, d2, d3, bt, d4, ar, J int32
	var d5, d6, d7, d8, d9, ea, bu, eb, ec, bv, bw, ed, ee, ef, eg, eh int32
	var ei, ej, bx, ek, el, as, K, j, by, em, en, f, eo, L, ep, N int32
	var eq, bz, O, er, at, k, bA, bB, bC, bD, au, bE, bF, bG, av, bH int32
	var bI, es, r, aw, ax, P, ay, et, bJ, bK, eu, ev, ew, ex, ey, az int32
	var ez, eA, eB, s, Q, bL, eC, eD, eE, eF, eG, eH, eI, R, eJ, eK int32
	var aA, S, eL, bM, eM, eN, T, eO, eP, U, eQ, eR, bN, eS, aB, eT int32
	var bO, eU, eV, aC, aD, aE, aF, eW, eX, eY, eZ, e0, e1, aG, e2, e3 int32
	var e4, e5, e6, bP, e7, e8, e9, fa, fb, fc, fd, bQ, fe, ff, fg, bR int32
	var bS, fh, aH, fi, fj, fk, aI, aJ, aK, fl, fm, fn, fo, fp, fq, V int32
	var fr, fs, ft, bT, bU, fu, bV, fv, bW, bX, bY, fw, fx, fy, fz, fA int32
	var fB, bZ, fC, fD, fE int32
	_, _, _ = dl, d1, en
	c = 0
	b0 = m.G1
	if b0 == 2 {
		goto o
	}
	l = l0
	W = c
p:
	b7 = m.G1
	if b7 == 2 {
		goto q
	}
	X = c
r:
	ce = m.G1
	aM = 0
	if base.B2i32(ce == aM)|base.B2i32(X == aM) != 0 {
		goto s
	}
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	ac = l
	ad = W
v:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(X == 1) != 0 {
		goto w
	}
	bV = ac
x:
	fv = m.G1
	if fv == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	l = b5
	W = b6
	goto p
i:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bY
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 8
	m.StepsLeft = b
	return 0
q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	X = cd
	goto r
s:
	cf = m.G1
	if cf == 2 {
		goto z
	}
	aO = c
	Y = 1
A:
	cm = m.G1
	if cm == 2 {
		goto B
	}
	aP = c
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	x = aO
E:
	cI = m.G1
	if x != 0 {
		goto F
	}
	aY = 1
G:
	if aY != 0 {
		goto H
	}
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
j:
	cY = m.G1
	if cY == 1 {
		bW = l
		bX = W
		bY = 0
		goto i
	}
	goto t
z:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	cl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = cl
	Y = ck
	goto A
K:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Y
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = x
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	goto j
B:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aP = cs
	goto C
D:
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cu+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cv&128 != 0 {
		goto L
	}
	t = aR
M:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cx&2 == 0 {
		goto N
	}
	aV = t
O:
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(aV-8)))
	if n == g {
		d = g
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	switch int32(uint32(cC)>>12)&15 - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
		d = g
	case 5:
		goto R
	}
a:
	w = d
d:
	x = w
	goto E
L:
	Z = aQ + 44
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cw&128 != 0 {
		Z = Z + 28
		goto S
	}
	t = aS
	goto M
N:
	aa = t
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	if u == 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	switch int32(uint32(cy)>>12)&15 - 1 {
	case 0:
		d = u
		goto a
	default:
	case 5:
		goto U
	}
e:
	cA = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	ab = cA & -4
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cB&2 == 0 {
		aa = ab
		goto T
	}
	aV = ab
	goto O
U:
	aT = *(*int32)(unsafe.Add(a, uint32(u+8)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cz&15 != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	if aU != 0 {
		d = aU
		goto a
	}
	goto e
Q:
	v = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if v == 0 {
		d = g
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	switch int32(uint32(cF)>>12)&15 - 1 {
	case 0:
		goto V
	default:
		d = g
		goto a
	case 5:
		goto W
	}
P:
	w = n
	goto d
R:
	aW = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cD&15 != 0 {
		d = g
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	w = cE
	goto d
V:
	d = v
	goto a
W:
	aX = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cG&15 != 0 {
		d = g
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	w = cH
	goto d
F:
	aY = cI
	goto G
H:
	cJ = m.G1
	aZ = 0
	if base.B2i32(cJ == aZ)|base.B2i32(aP == aZ) != 0 {
		goto X
	}
Y:
	cL = m.G1
	if cL == 0 {
		goto Z
	}
	goto I
X:
	a0 = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, a0)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto K
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a1 = x + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cO = Y&7 | cN&240
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(cO)
	goto j
u:
	a3 = l + 12
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	c0 = base.B2i32(a4&32 == 0)
	if a4&32 == 0 {
		goto aa
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = c1
ab:
	ac = c0
	ad = a5
	goto v
aa:
	a5 = a3
	goto ab
w:
	a6 = 0
	c3 = m.G1
	if c3 == 2 {
		goto ac
	}
	e = ad
	a7 = a6
	a8 = a6
	a9 = c
ad:
	dc = m.G1
	if dc == 2 {
		goto ae
	}
	z = c
af:
	dj = m.G1
	if dj == 0 {
		goto ag
	}
	bc = a7
	o = a8
	h = a9
ah:
	dk = m.G1
	if dk == 0 {
		goto ai
	}
	ae = bc
aj:
	dm = m.G1
	be = 0
	if base.B2i32(dm == be)|base.B2i32(z == be) != 0 {
		goto ak
	}
al:
	dZ = m.G1
	if dZ == 0 {
		goto am
	}
	bk = ae
an:
	d0 = m.G1
	if d0 == 0 {
		goto ao
	}
	ar = e
	J = bk
ap:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(z == 1) != 0 {
		goto aq
	}
	aH = ar
ar:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(z == 2) != 0 {
		goto as
	}
at:
	fk = m.G1
	if fk == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bU = 1
	fu = m.G1
	if fu == bU {
		bW = ac
		bX = ad
		bY = bU
		goto i
	}
	bV = bT
	goto x
ac:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	da = *(*int32)(unsafe.Add(a, uint32(y)+12))
	db = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = c8
	a7 = db
	a8 = c9
	a9 = da
	goto ad
f:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = aK
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aI
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = h
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	bT = 0
	goto k
ae:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	z = di
	goto af
ag:
	ba = m.G0
	bb = ba - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, _consts[47])) = 16856600
	bc = ba
	o = 0
	h = bb
	goto ah
ai:
	if o == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 16856623
	bk = 0
	goto an
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	ae = bd
	goto aj
av:
	dl = 17881848
	bd = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	goto aw
ak:
	bf = 0
	dn = m.G1
	if dn == 2 {
		goto ax
	}
	p = 16804152
	A = h
	bg = bf
ay:
	dv = m.G1
	if dv == 2 {
		goto az
	}
	B = bf
aA:
	dC = m.G1
	if dC == 0 {
		goto aB
	}
	C = bg
aC:
	dE = m.G1
	bh = 0
	if base.B2i32(dE == bh)|base.B2i32(B == bh) != 0 {
		goto aD
	}
	D = A
aE:
	dH = m.G1
	if dH == 0 {
		goto aF
	}
	E = C
aG:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(B == 1) != 0 {
		goto aH
	}
	ah = p
aI:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(B == 2) != 0 {
		goto aJ
	}
aK:
	dO = m.G1
	if dO == 0 {
		goto aL
	}
aM:
	dY = m.G1
	if dY == 1 {
		aI = e
		aJ = ae
		aK = 0
		goto f
	}
	goto al
ax:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(af)))
	dt = *(*int32)(unsafe.Add(a, uint32(af)+8))
	du = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p = ds
	A = du
	bg = dt
	goto ay
g:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = al
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ak
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	goto aM
az:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	B = dB
	goto aA
aB:
	dD = m.G0
	ag = dD - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = A
	C = ag
	goto aC
aD:
	m.StepsLeft = b - 1
	dF = Fn643(m)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ai = p
		aj = A
		ak = C
		al = 0
		goto g
	}
	D = dF
	goto aE
aF:
	dI = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = dI
	goto aG
aH:
	m.StepsLeft = b - 1
	dK = Fn3928(m, D, p, E)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dL = m.G1
	if dL == bi {
		ai = p
		aj = D
		ak = E
		al = bi
		goto g
	}
	ah = dK
	goto aI
aJ:
	bj = 2
	m.StepsLeft = b - 1
	Fn1105(m, bj, ah)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ai = ah
		aj = D
		ak = E
		al = bj
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bl == 0 {
		goto aN
	}
	F = 0
	bm = e
	q = e + 1
	bn = bl
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto aP
	}
	bo = q - 1
aQ:
	G = bn & 255
	if G != 46 {
		goto aR
	}
	bp = bo
aS:
	d1 = base.B2i32(G == 47)
	if G == 47 {
		goto aT
	}
	an = bp
aU:
	if G == 47 {
		goto aV
	}
	ao = bm
aW:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	br = q + 1
	if bq != 0 {
		F = an
		bm = ao
		q = br
		bn = bq
		goto aO
	}
	ap = an
	H = ao
	bs = br - 1
aX:
	if ap != 0 {
		goto aY
	}
	aq = bs
aZ:
	I = aq - H
	i = h - (I+21)&-16
	m.G0 = i
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(d2)
	d3 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(i))) = d3
	if H == aq {
		goto l
	}
	if I == 0 {
		goto l
	}
	base.MemoryCopy(m, i+5, H, I)
l:
	bt = I + i + 5
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(d4)
	ar = bt
	J = i
	goto ap
aN:
	ap = 0
	H = e
	bs = e
	goto aX
aP:
	bo = F
	goto aQ
aR:
	bp = F
	goto aS
aT:
	an = 0
	goto aU
aV:
	ao = q
	goto aW
aY:
	aq = ap
	goto aZ
aq:
	d6 = m.G1
	if d6 == 2 {
		goto a0
	}
	bv = o
	bw = c
a1:
	ed = m.G1
	if ed == 2 {
		goto a2
	}
	bx = c
a3:
	ek = m.G1
	if ek == 0 {
		goto a4
	}
	K = bv
	j = bw
	by = c
a5:
	em = m.G1
	if em == 0 {
		goto a6
	}
	ay = K
a7:
	et = m.G1
	bJ = 0
	if base.B2i32(et == bJ)|base.B2i32(bx == bJ) != 0 {
		goto a8
	}
a9:
	e6 = m.G1
	if e6 == 0 {
		goto ba
	}
	bP = ay
bb:
	e7 = m.G1
	if e7 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bS = 1
	fh = m.G1
	if fh == bS {
		aI = ar
		aJ = J
		aK = bS
		goto f
	}
	aH = bR
	goto ar
a0:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bu)))
	ec = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = eb
	bw = ec
	goto a1
bd:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ay
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = j
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	bR = 0
	goto m
a2:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bx = ej
	goto a3
a4:
	el = m.G0
	as = el - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, _consts[47])) = 16856623
	K = 0
	j = as
	by = as
	goto a5
a6:
	if K != 0 {
		bP = K
		goto bb
	}
	en = 17881848
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	if f&3 == 0 {
		k = f
		goto b
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eo == 0 {
		goto be
	}
	L = f + 1
	if L&3 == 0 {
		k = L
		goto b
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ep == 0 {
		r = L
		goto c
	}
	N = f + 2
	if N&3 == 0 {
		k = N
		goto b
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if eq == 0 {
		r = N
		goto c
	}
	bz = 3
	O = f + bz
	if O&bz == 0 {
		k = O
		goto b
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if er == 0 {
		r = O
		goto c
	}
	at = f + 4
	if at&3 != 0 {
		r = at
		goto c
	}
	k = at
b:
	bA = k - 5
	bB = k - 4
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 4
	bD = bA + bC
	au = bB + bC
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	bF = -2139062144
	if (16843008-bE|bE)&bF == bF {
		bA = bD
		bB = au
		goto bf
	}
	bG = bD
	av = au
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 1
	bI = bG + bH
	es = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if es != 0 {
		bG = bI
		av = av + bH
		goto bg
	}
	r = bI
c:
	aw = r - f
bh:
	ax = by - (aw+16)&-16
	m.G0 = ax
	P = aw + 1
	if P == 0 {
		goto n
	}
	if P == 0 {
		goto n
	}
	base.MemoryCopy(m, ax, f, P)
n:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	ay = P
	goto a7
be:
	aw = 0
	goto bh
a8:
	bK = 0
	eu = m.G1
	if eu == 2 {
		goto bi
	}
	s = 16804152
	Q = j
	bL = bK
bj:
	eC = m.G1
	if eC == 2 {
		goto bk
	}
	R = bK
bl:
	eJ = m.G1
	if eJ == 0 {
		goto bm
	}
	S = bL
bn:
	eL = m.G1
	bM = 0
	if base.B2i32(eL == bM)|base.B2i32(R == bM) != 0 {
		goto bo
	}
	T = Q
bp:
	eO = m.G1
	if eO == 0 {
		goto bq
	}
	U = S
br:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(R == 1) != 0 {
		goto bs
	}
	aB = s
bt:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(R == 2) != 0 {
		goto bu
	}
bv:
	eV = m.G1
	if eV == 0 {
		goto bw
	}
bx:
	e5 = m.G1
	if e5 == 1 {
		goto bd
	}
	goto a9
bi:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 12
	ey = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(az)))
	eA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(az)+4))
	s = ez
	Q = eB
	bL = eA
	goto bj
h:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aF
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aE
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	goto bx
bk:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	R = eI
	goto bl
bm:
	eK = m.G0
	aA = eK - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = Q
	S = aA
	goto bn
bo:
	m.StepsLeft = b - 1
	eM = Fn643(m)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aC = s
		aD = Q
		aE = S
		aF = 0
		goto h
	}
	T = eM
	goto bp
bq:
	eP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = eP
	goto br
bs:
	m.StepsLeft = b - 1
	eR = Fn3928(m, T, s, U)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eS = m.G1
	if eS == bN {
		aC = s
		aD = T
		aE = U
		aF = bN
		goto h
	}
	aB = eR
	goto bt
bu:
	bO = 2
	m.StepsLeft = b - 1
	Fn1105(m, bO, aB)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aC = aB
		aD = T
		aE = U
		aF = bO
		goto h
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.G0 = j + 16
	bR = bP
	goto m
as:
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		aI = aH
		aJ = J
		aK = 2
		goto f
	}
	goto at
au:
	m.G0 = h + 16
	bT = o
	goto k
y:
	m.StepsLeft = b
	return bV
}
func Fn2517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a7, a8, a9, ba, bb, U, bc, bd, be, V, W, X, bf, bg, bh int32
	var bi, bj, bk, bl, Y, bm, bn, l, K, bo, au, bp, av, bq, br, bs int32
	var bt, bu, n, bv, bw, bx, by, bz, aw, c, Z, ax, o, bA, bB, bC int32
	var bD, bE, bF, bG, h, bH, ay, az, aa, e, bI, aA, bJ, bK, i, bL int32
	var L, bM, aB, ab, bN, bO, aC, bP, p, bQ, aD, bR, bS, N, q, bT int32
	var bU, bV, O, bW, bX, aE, ac, ad, ae, bY, bZ, P, b0, b1, b2, af int32
	var aF, aG, aH, b3, b4, ag, ah, b5, b6, b7, r, s, t, u, v, b8 int32
	var b9, ca, cb, cc, cd, w, ce, cf, cg, aI, ch, aJ, ci, ai, cj, x int32
	var ck, cl, cm, cn, co, y, cp, cq, cr, cs, ct, aK, d, aj, aL, z int32
	var cu, cv, cw, cx, cy, cz, cA, j, cB, aM, aN, ak, f, cC, aO, cD int32
	var cE, k, cF, cG, A, aP, cH, cI, aQ, cJ, B, cK, aR, cL, cM, Q int32
	var C, cN, cO, cP, R, cQ, cR, aS, al, am, an, cS, cT, S, cU, cV int32
	var cW, ao, aT, aU, aV, cX, cY, ap, aq, cZ, c0, c1, D, E, F, G int32
	var H, c2, c3, c4, c5, c6, c7, I, c8, c9, da, aW, aX, db, aY, dc int32
	var dd, T, aZ, a0, J, a1, ar, a2, a3, as, a4, a5, a6, de, df, dg int32
	var dh, di, dj, at, dk, dl, dm int32
	g = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	V = l0
	W = l1
	X = l3
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	Y = g
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	l = W
	K = X
m:
	bo = m.G1
	if l != 0 {
		goto n
	}
	au = 1
o:
	if au != 0 {
		goto p
	}
	ai = l
q:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(Y == 1) != 0 {
		goto r
	}
	aY = ai
s:
	dc = m.G1
	if dc == 0 {
		goto t
	}
d:
	dd = m.G1
	if dd == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	bd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	be = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = bc
	W = bd
	X = be
	goto i
e:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = a6
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(at))) = V
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = K
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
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
	Y = bl
	goto k
l:
	if X != 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(W)))
		l = base.B2i32(l2 == 0)
		K = bn
		goto m
	}
	m.StepsLeft = b
	return 1
n:
	au = bo
	goto o
p:
	bp = m.G1
	av = 0
	if base.B2i32(bp == av)|base.B2i32(Y == av) != 0 {
		goto v
	}
	aJ = l
w:
	ci = m.G1
	if ci == 0 {
		goto d
	}
	ai = aJ
	goto q
v:
	bq = m.G1
	if bq == 2 {
		goto x
	}
	aw = g
	c = K
	Z = g
	ax = g
	o = g
y:
	bA = m.G1
	if bA == 2 {
		goto z
	}
	h = g
A:
	bH = m.G1
	if bH == 0 {
		goto B
	}
	aa = aw
	e = ax
C:
	bI = m.G1
	aA = 0
	if base.B2i32(bI == aA)|base.B2i32(h == aA) != 0 {
		goto D
	}
	i = aa
E:
	bL = m.G1
	if bL != 0 {
		goto F
	}
	L = base.B2i32(i == 0)
G:
	bM = m.G1
	if bM == 0 {
		goto H
	}
	ab = L
I:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 1) != 0 {
		goto J
	}
	p = ab
K:
	bQ = m.G1
	if bQ == 0 {
		goto L
	}
	N = i
	q = o
M:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	O = N
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	ac = O
	ad = p
	ae = q
Q:
	bY = m.G1
	if bY == 0 {
		goto R
	}
	P = c
S:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
U:
	b2 = m.G1
	if b2 == 0 {
		goto V
	}
	af = ac
	aF = P
	aG = ad
	aH = ae
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	ag = af
	ah = aF
Y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G1
	if ch == 1 {
		a5 = l
		a6 = 0
		goto e
	}
	aJ = aI
	goto w
x:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = bz
	c = bv
	Z = bx
	ax = bw
	o = by
	goto y
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = v
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aI = 0
	goto f
z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	h = bG
	goto A
B:
	ay = m.G0
	az = ay - 32
	m.G0 = az
	aa = ay
	e = az
	goto C
D:
	m.StepsLeft = b - 1
	bJ = Fn1043(m, c, 17208720)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		r = aa
		s = c
		t = Z
		u = o
		v = 0
		goto a
	}
	i = bJ
	goto E
F:
	L = Z
	goto G
H:
	if L != 0 {
		ac = i
		ad = L
		ae = o
		goto Q
	}
	aB = c + 16
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	ab = aB
	goto I
J:
	m.StepsLeft = b - 1
	bO = Fn1043(m, i, 17208608)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bP = m.G1
	if bP == aC {
		r = i
		s = c
		t = ab
		u = o
		v = aC
		goto a
	}
	p = bO
	goto K
L:
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(aD+24)))
	N = bS
	q = bR
	goto M
N:
	m.StepsLeft = b - 1
	bU = Fn4393(m, p, q, N)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		r = N
		s = c
		t = p
		u = q
		v = 2
		goto a
	}
	O = bU
	goto O
P:
	if O != 0 {
		af = O
		aF = c
		aG = p
		aH = q
		goto W
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = e + 32
	if 4096 <= uint32(bX) {
		goto ac
	}
	aE = 0
ad:
	aI = aE
	goto f
ac:
	aE = 6
	goto ad
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	bZ = *(*int32)(unsafe.Add(a, _consts[50]))
	P = bZ
	goto S
T:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16814691, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		r = ac
		s = P
		t = ad
		u = ae
		v = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	b4 = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = e + 16
	ah = b4
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1016(m, ah, 16804314, ag)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		r = ag
		s = ah
		t = aG
		u = aH
		v = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	x = 0
	ck = m.G1
	if ck == 2 {
		goto ae
	}
	aK = x
	d = K
	aj = x
	aL = x
	z = x
af:
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	j = x
ah:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	ak = aK
	f = aL
aj:
	cC = m.G1
	aO = 0
	if base.B2i32(cC == aO)|base.B2i32(j == aO) != 0 {
		goto ak
	}
	k = ak
al:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto am
	}
	A = base.B2i32(k == 0)
an:
	if A != 0 {
		goto ao
	}
	aP = 1
ap:
	if aP != 0 {
		goto aq
	}
	al = k
	am = A
	an = z
ar:
	cS = m.G1
	if cS == 0 {
		goto as
	}
	S = d
at:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 3) != 0 {
		goto au
	}
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	ao = al
	aT = S
	aU = am
	aV = an
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
	ap = ao
	aq = aT
az:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 4) != 0 {
		goto aA
	}
aB:
	c1 = m.G1
	if c1 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = 1
	db = m.G1
	if db == aX {
		a5 = ai
		a6 = aX
		goto e
	}
	aY = aW
	goto s
ae:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aK = ct
	d = cp
	aj = cr
	aL = cq
	z = cs
	goto af
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = H
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = G
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	aW = 0
	goto g
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	j = cA
	goto ah
ai:
	aM = m.G0
	aN = aM - 32
	m.G0 = aN
	ak = aM
	f = aN
	goto aj
ak:
	m.StepsLeft = b - 1
	cD = Fn1043(m, d, 17208720)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		D = ak
		E = d
		F = aj
		G = z
		H = 0
		goto b
	}
	k = cD
	goto al
am:
	A = aj
	goto an
ao:
	aP = cF
	goto ap
aq:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 1) != 0 {
		goto aD
	}
	B = A
aE:
	cK = m.G1
	if cK == 0 {
		goto aF
	}
	Q = k
	C = z
aG:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 2) != 0 {
		goto aH
	}
	R = Q
aI:
	cQ = m.G1
	if cQ == 0 {
		goto aJ
	}
	al = R
	am = B
	an = C
	goto ar
aD:
	m.StepsLeft = b - 1
	cI = Fn1043(m, k, 17208608)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cJ = m.G1
	if cJ == aQ {
		D = k
		E = d
		F = A
		G = z
		H = aQ
		goto b
	}
	B = cI
	goto aE
aF:
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	cM = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	Q = cM
	C = cL
	goto aG
aH:
	m.StepsLeft = b - 1
	cO = Fn4393(m, B, C, Q)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		D = Q
		E = d
		F = B
		G = C
		H = 2
		goto b
	}
	R = cO
	goto aI
aJ:
	if R != 0 {
		ao = R
		aT = d
		aU = B
		aV = C
		goto ax
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.G0 = f + 32
	if 4096 <= uint32(cR) {
		goto aK
	}
	aS = 0
aL:
	aW = aS
	goto g
aK:
	aS = 6
	goto aL
as:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	cT = *(*int32)(unsafe.Add(a, _consts[50]))
	S = cT
	goto at
au:
	m.StepsLeft = b - 1
	Fn1016(m, S, 16814691, f)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		D = al
		E = S
		F = am
		G = an
		H = 3
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ao
	cY = *(*int32)(unsafe.Add(a, _consts[50]))
	ap = f + 16
	aq = cY
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16804314, ap)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		D = ap
		E = aq
		F = aU
		G = aV
		H = 4
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aY == 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
u:
	T = *(*int32)(unsafe.Add(a, uint32(V)))
	if T == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if aZ != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn6053(m, T)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b
	return 2
aM:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+552)))
	m.StepsLeft = b - 1
	J = Fn6057(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, T)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto c
	}
	a1 = a0 + 4
	ar = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(ar) < uint32(J) {
		goto aN
	}
	a2 = J
aO:
	*(*int32)(unsafe.Add(a, uint32(a1))) = ar - a2
	a3 = a0 + 632
	as = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(as) < uint32(J) {
		goto aP
	}
	a4 = J
aQ:
	*(*int32)(unsafe.Add(a, uint32(a3))) = as - a4
	goto c
aN:
	a2 = ar
	goto aO
aP:
	a4 = as
	goto aQ
}
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cy, cz, cA, cB, cC, w, cD, cE, cF, cG, cH, cI, cJ, cK, ab int32
	var ac, P, bA, bB, d, h, e, cL, cM, cN, cO, cP, cQ, cR, g, cS int32
	var cT, bC, ad, f, cU, Q, bD, cV, ae, af, aK, aL, cW, bE, cX, cY int32
	var x, y, s, ag, cZ, bF, bG, aM, c0, aN, c1, c2, c3, c4, c5, aO int32
	var c6, c7, c8, ah, F, bH, c9, da, db, dc, dd, de, df, bI, dg, dh int32
	var bJ, G, di, bK, dj, dk, z, dl, bL, bM, dm, dn, aP, bN, ai, aQ int32
	var R, aR, bO, bP, do, aS, dp, bQ, aT, dq, dr, ds, dt, du, dv, aU int32
	var dw, dx, dy, bR, bS, dz, aj, dA, bT, aV, dB, bU, dC, dD, dE, dF int32
	var dG, bV, dH, dI, S, aW, dJ, dK, dL, dM, dN, dO, dP, aX, dQ, bW int32
	var dR, dS, T, dT, dU, bX, dV, aY, dW, bY, dX, dY, bZ, b0, b1, dZ int32
	var d0, d1, d2, d3, d4, b2, d5, d6, d7, b3, d8, b4, U, A, c, t int32
	var d9, ak, ea, aZ, b5, b6, eb, ec, a0, al, ed, am, ee, ef, eg, b7 int32
	var eh, ei, V, ej, a1, ek, el, em, en, eo, an, ep, eq, er, es, ao int32
	var a2, b8, b9, et, eu, ev, ew, ex, ey, ez, ca, eA, eB, eC, a3, a4 int32
	var eD, cb, eE, eF, cc, eG, eH, eI, eJ, eK, eL, eM, ap, eN, eO, eP int32
	var cd, eQ, a5, eR, aq, a6, eS, ce, eT, eU, cf, W, eV, eW, ar, eX int32
	var eY, eZ, as, e0, e1, cg, B, at, e2, e3, e4, r, e5, X, e6, e7 int32
	var e8, au, av, e9, fa, fb, u, ch, fc, ci, a7, fd, a8, fe, ff, fg int32
	var fh, fi, aw, fj, fk, fl, fm, ax, a9, ba, cj, fn, fo, fp, fq, fr int32
	var fs, ft, ck, fu, fv, bb, fw, cl, fx, fy, cm, fz, fA, fB, fC, fD int32
	var fE, fF, ay, fG, fH, fI, cn, fJ, v, fK, bc, fL, fM, fN, co, Y int32
	var az, D, fO, fP, fQ, cp, fR, fS, fT, bd, fU, aA, H, fV, fW, fX int32
	var Z, fY, fZ, f0, aB, aC, f1, f2, f3, cq, be, bf, bg, bh, bi, f4 int32
	var aD, f5, bj, f6, f7, f8, f9, ga, aE, gb, gc, gd, ge, aF, bk, cr int32
	var cs, gf, gg, gh, gi, gj, gk, gl, ct, gm, gn, gp, bl, bm, gq, cu int32
	var gr, gs, cv, gt, gu, gv, gw, gx, gy, gz, aG, gA, gB, gC, cw, gD int32
	var cx, bn, aH, bo, bp, bq, br, gE, aa, I, J, K, L, N, O, gF int32
	var gG, aI, gH, gI, gJ, bs, bt, aJ, bu, bv, bw, bx, gK, gL, by, bz int32
	var gM, gN, gO, i, j, k, l, n, o, p, q, gP, gQ, gR, gS, gT int32
	var gU, C, gV, gW, gX int32
	E = 0
	cy = m.G1
	if cy == 2 {
		goto n
	}
	ab = l0
	ac = l1
	P = l2
	bA = E
	bB = E
	d = E
	h = E
	e = E
o:
	cL = m.G1
	if cL == 2 {
		goto p
	}
	g = E
q:
	cS = m.G1
	if cS == 0 {
		goto r
	}
	ad = bA
	f = bB
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	ae = ab
	af = ac
	aK = P
	aL = ad
u:
	cW = m.G1
	bE = 0
	if base.B2i32(cW == bE)|base.B2i32(g == bE) != 0 {
		goto v
	}
w:
	cY = m.G1
	if cY == 0 {
		goto x
	}
	x = ae
	y = af
	s = aK
	ag = aL
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	aM = ag
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	aj = aM
C:
	dA = m.G1
	if dA == 0 {
		goto D
	}
	aV = aj
E:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	b4 = s
G:
	U = x
	A = y
	c = b4
	t = aV
H:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	ak = U
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	am = ak
L:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	eg = m.G1
	if eg == 0 {
		goto O
	}
	b7 = am
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	V = b7
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	a5 = A
T:
	eR = m.G1
	if eR == 0 {
		bn = V
		aH = a5
		bo = t
		bp = d
		bq = h
		br = e
		goto c
	}
	aq = V
	a6 = a5
U:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	cf = aq
	W = a6
Y:
	eV = m.G1
	if eV == 0 {
		goto Z
	}
	ar = cf
aa:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	as = ar
ac:
	e0 = m.G1
	if e0 == 0 {
		goto ad
	}
	cg = as
ae:
	B = cg
	at = W
d:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
	r = h
ag:
	e5 = m.G1
	if e5 != 0 {
		goto ah
	}
	X = r + 401
ai:
	e6 = m.G1
	if e6 == 0 {
		goto aj
	}
	au = B
	av = X
ak:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	fb = m.G1
	if fb == 0 {
		goto an
	}
	u = au
	ch = av
ao:
	fc = m.G1
	if fc == 0 {
		goto ap
	}
	a7 = ch
aq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
	v = a7
as:
	fK = m.G1
	if fK == 0 {
		goto at
	}
	Y = t
	az = d
	D = e
au:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
	cp = az
aw:
	fR = m.G1
	if fR == 0 {
		goto ax
	}
	aA = Y
	H = cp
ay:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 11) != 0 {
		goto az
	}
	Z = aA
aA:
	fY = m.G1
	if fY == 0 {
		goto aB
	}
	aB = u
	aC = v
aC:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 12) != 0 {
		goto aD
	}
aE:
	f3 = m.G1
	if f3 == 0 {
		goto aF
	}
	cq = aB
	be = aC
	bf = Z
	bg = H
	bh = r
	bi = D
aG:
	f4 = m.G1
	if f4 != 0 {
		goto aH
	}
	aD = f + 79
aI:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 13) != 0 {
		goto aJ
	}
	cx = be
aK:
	bn = aD
	aH = cx
	bo = bf
	bp = bg
	bq = bh
	br = bi
c:
	gE = m.G1
	if gE == 0 {
		goto aL
	}
	aa = bn
	I = aH
	J = c
	K = bo
	L = bp
	N = bq
	O = br
b:
	gF = m.G1
	if gF == 0 {
		goto aM
	}
	aI = aa
aN:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 14) != 0 {
		goto aO
	}
aP:
	gJ = m.G1
	if gJ == 0 {
		goto aQ
	}
	bs = aI
	bt = I
	aJ = J
	bu = K
	bv = L
	bw = N
	bx = O
e:
	gK = m.G1
	if gK == 0 {
		goto aR
	}
	by = bs
	bz = bt
aS:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 15) != 0 {
		goto aT
	}
aU:
	gO = m.G1
	if gO == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	cE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = cD
	ac = cK
	P = cE
	bA = cG
	bB = cF
	d = cH
	h = cI
	e = cJ
	goto o
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = q
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 32
	m.StepsLeft = b
	return 0
p:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	g = cR
	goto q
r:
	cT = m.G0
	bC = cT - 80
	m.G0 = bC
	ad = base.B2i32(P&1 == 0)
	f = bC
	goto s
t:
	if ad != 0 {
		x = ab
		y = ac
		s = P
		ag = ad
		goto y
	}
	Q = P >> 1
	bD = base.B2i32(0 <= Q)
	if 0 <= Q {
		U = ab
		A = ac
		c = Q
		t = bD
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Q
	cV = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = cV
	af = f - -64
	aK = Q
	aL = bD
	goto u
v:
	m.StepsLeft = b - 1
	Fn1016(m, ae, 16846998, af)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = ae
		j = af
		k = aK
		l = aL
		n = d
		o = h
		p = e
		q = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if s == 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	if s&2 != 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = base.B2i32(bF&8223 != 8202)
	if bF&8223 != 8202 {
		aa = x
		I = y
		J = s
		K = bG
		L = d
		N = h
		O = e
		goto b
	}
	aM = bG
	goto A
B:
	aN = 0
	c1 = m.G1
	if c1 == 2 {
		goto aW
	}
	ah = s
	F = aN
	bH = aN
aX:
	c9 = m.G1
	if c9 == 2 {
		goto aY
	}
	bI = aN
aZ:
	dg = m.G1
	if dg == 0 {
		goto a0
	}
	G = bH
a1:
	di = m.G1
	bK = 0
	if base.B2i32(di == bK)|base.B2i32(bI == bK) != 0 {
		goto a2
	}
	z = ah
a3:
	dl = m.G1
	if dl == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = 1
	dz = m.G1
	if dz == bS {
		i = x
		j = y
		k = s
		l = aM
		n = d
		o = h
		p = e
		q = bS
		goto a
	}
	aj = bR
	goto C
aW:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ah = c6
	F = c8
	bH = c7
	goto aX
a5:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bR = 0
	goto f
aY:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bI = df
	goto aZ
a0:
	dh = m.G0
	bJ = dh - 16
	m.G0 = bJ
	G = bJ
	goto a1
a2:
	m.StepsLeft = b - 1
	dj = Fn2849(m, ah)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto a5
	}
	z = dj
	goto a3
a4:
	if z&1 != 0 {
		goto a6
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if bM&16384 == 0 {
		goto a7
	}
	aP = z + 8
	bN = int32(uint32(bM)>>15) & 7
a8:
	ai = aP
	aQ = bN<<2 + aP
a9:
	R = aQ
	aR = ai - aQ
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(ai) {
		goto bb
	}
	bO = 4
	bP = R - bO
	do = *(*int32)(unsafe.Add(a, uint32(bP)))
	if do == 0 {
		R = bP
		aR = aR + bO
		goto ba
	}
bb:
	if R == ai {
		goto bc
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R-4)))
	bQ = base.I32_clz(dp)
	if F != 0 {
		goto bd
	}
be:
	aT = 0 - (aR + int32(uint32(bQ)>>3))
g:
	m.G0 = G + 16
	bR = aT
	goto f
a6:
	bL = z >> 31
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = z>>1 ^ bL - bL
	ai = G + 12
	aQ = G + 16
	goto a9
a7:
	dm = *(*int32)(unsafe.Add(a, uint32(z+12)))
	dn = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aP = dm
	bN = dn
	goto a8
bc:
	aS = 0
	if F == aS {
		aT = aS
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aT = aS
	goto g
bd:
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ & 7
	goto be
D:
	bT = base.B2i32(4 < uint32(aj))
	if 4 < uint32(aj) {
		aa = x
		I = y
		J = s
		K = bT
		L = d
		N = h
		O = e
		goto b
	}
	aV = bT
	goto E
F:
	bU = 0
	dC = m.G1
	if dC == 2 {
		goto bf
	}
	S = s
	aW = bU
bg:
	dJ = m.G1
	if dJ == 2 {
		goto bh
	}
	aX = bU
bi:
	dQ = m.G1
	bW = 0
	if base.B2i32(dQ == bW)|base.B2i32(aX == bW) != 0 {
		goto bj
	}
	T = aW
bk:
	dT = m.G1
	if dT == 0 {
		goto bl
	}
	aY = S
bm:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
bo:
	dY = m.G1
	if dY == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d8 = m.G1
	if d8 == 1 {
		i = x
		j = y
		k = s
		l = aV
		n = d
		o = h
		p = e
		q = 2
		goto a
	}
	b4 = b3
	goto G
bf:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	dI = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	S = dH
	aW = dI
	goto bg
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = b1
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	b3 = 0
	goto h
bh:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aX = dP
	goto bi
bj:
	m.StepsLeft = b - 1
	dR = Fn383(m, S, 16830227)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bZ = S
		b0 = aW
		b1 = 0
		goto i
	}
	T = dR
	goto bk
bl:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dU&32 != 0 {
		goto bq
	}
	if 2147483648 < uint32(T) {
		goto br
	}
	bX = 0 - T
bs:
	b3 = bX
	goto h
br:
	dV = *(*int32)(unsafe.Add(a, _consts[14]))
	aY = dV
	goto bm
bq:
	bX = T
	goto bs
bn:
	m.StepsLeft = b - 1
	Fn1016(m, aY, 16830204, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	dX = m.G1
	if dX == bY {
		bZ = aY
		b0 = T
		b1 = bY
		goto i
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch U {
	case 0:
	case 1:
		cf = U
		W = A
		goto Y
	default:
		aq = U
		a6 = A
		goto U
	}
	ak = base.B2i32(uint32(c) < 256)
	goto J
K:
	if ak != 0 {
		b7 = ak
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aZ != 0 {
		al = aZ
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b5 < 0 {
		al = aZ
		goto j
	}
	b6 = b5 & 16777215
	eb = *(*int32)(unsafe.Add(a, _consts[12]))
	if b6 < eb {
		goto bt
	}
	a0 = 0
bu:
	*(*int32)(unsafe.Add(a, _consts[51])) = a0
	al = a0
j:
	if al != 0 {
		B = al
		at = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	ed = *(*int32)(unsafe.Add(a, _consts[14]))
	am = ed
	goto L
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(b6*12)+uint32(_consts[13])))
	a0 = ec
	goto bu
M:
	m.StepsLeft = b - 1
	Fn1016(m, am, 16846952, f)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = am
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(c)
	ei = base.B2i32(127 < uint32(c))
	if 127 < uint32(c) {
		cq = ei
		be = A
		bf = t
		bg = d
		bh = h
		bi = e
		goto aG
	}
	V = f + 79
	goto R
S:
	a1 = 0
	ek = m.G1
	if ek == 2 {
		goto bv
	}
	ao = V
	a2 = 1
	b8 = a1
	b9 = a1
bw:
	et = m.G1
	if et == 2 {
		goto bx
	}
	ca = a1
by:
	eA = m.G1
	if eA == 0 {
		goto bz
	}
	a3 = b8
	a4 = b9
bA:
	eD = m.G1
	cb = 0
	if base.B2i32(eD == cb)|base.B2i32(ca == cb) != 0 {
		goto bB
	}
	cc = ao
bC:
	eG = m.G1
	if eG == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		i = V
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 4
		goto a
	}
	a5 = cd
	goto T
bv:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	eq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	er = *(*int32)(unsafe.Add(a, uint32(an)+8))
	es = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = ep
	a2 = eq
	b8 = es
	b9 = er
	goto bw
bE:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	cd = 0
	goto k
bx:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ca = ez
	goto by
bz:
	eB = *(*int32)(unsafe.Add(a, _consts[53]))
	eC = *(*int32)(unsafe.Add(a, _consts[22]))
	a3 = eC
	a4 = eB
	goto bA
bB:
	m.StepsLeft = b - 1
	eE = Fn3998(m, a3, ao, a2, a4)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bE
	}
	cc = eE
	goto bC
bD:
	cd = cc
	goto k
V:
	ce = 1
	m.StepsLeft = b - 1
	Fn4903(m, aq, 0, ce)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == ce {
		i = aq
		j = a6
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	ar = eW
	goto aa
ab:
	m.StepsLeft = b - 1
	eY = Fn608(m, ar)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		i = ar
		j = W
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 6
		goto a
	}
	as = eY
	goto ac
ad:
	if as != 0 {
		B = as
		at = W
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[54]))
	cg = e1
	goto ae
af:
	m.StepsLeft = b - 1
	e3 = Fn640(m, c, B)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		i = B
		j = at
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 7
		goto a
	}
	r = e3
	goto ag
ah:
	X = at
	goto ai
aj:
	switch X {
	case 0:
		bs = B
		bt = X
		aJ = c
		bu = t
		bv = d
		bw = r
		bx = e
		goto e
	case 1:
	default:
		u = B
		ch = X
		goto ao
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e7
	e8 = *(*int32)(unsafe.Add(a, _consts[14]))
	au = e8
	av = f + 32
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1016(m, au, 16801415, av)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		i = au
		j = av
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ci = base.B2i32(r == 0)
	if r == 0 {
		bs = u
		bt = ci
		aJ = c
		bu = t
		bv = d
		bw = r
		bx = e
		goto e
	}
	a7 = ci
	goto aq
ar:
	a8 = 0
	fe = m.G1
	if fe == 2 {
		goto bF
	}
	ax = a8
	a9 = r
	ba = u
	cj = a8
bG:
	fn = m.G1
	if fn == 2 {
		goto bH
	}
	ck = a8
bI:
	fu = m.G1
	if fu == 0 {
		goto bJ
	}
	bb = cj
bK:
	fw = m.G1
	cl = 0
	if base.B2i32(fw == cl)|base.B2i32(ck == cl) != 0 {
		goto bL
	}
	cm = ax
bM:
	fz = m.G1
	if fz == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fJ = m.G1
	if fJ == 1 {
		i = u
		j = a7
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 9
		goto a
	}
	v = cn
	goto as
bF:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(aw)))
	fk = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = fj
	a9 = fk
	ba = fl
	cj = fm
	goto bG
bO:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bb
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cn = 0
	goto l
bH:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	ck = ft
	goto bI
bJ:
	fv = *(*int32)(unsafe.Add(a, _consts[22]))
	bb = fv
	goto bK
bL:
	m.StepsLeft = b - 1
	fx = Fn3998(m, bb, ax, a9, ba)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bO
	}
	cm = fx
	goto bM
bN:
	cn = cm
	goto l
at:
	bc = v + 12
	fL = *(*int32)(unsafe.Add(a, uint32(u+28)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fM&32 != 0 {
		goto bP
	}
	co = bc
bQ:
	Y = bc
	az = co
	D = fL
	goto au
bP:
	fN = *(*int32)(unsafe.Add(a, uint32(bc)))
	co = fN
	goto bQ
av:
	m.StepsLeft = b - 1
	fP = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, az, u)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		i = u
		j = v
		k = c
		l = Y
		n = az
		o = r
		p = D
		q = 10
		goto a
	}
	cp = fP
	goto aw
ax:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fS&32 != 0 {
		goto bR
	}
	bd = Y
bS:
	fU = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aA = bd
	H = fU + bd
	goto ay
bR:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)))
	bd = fT
	goto bS
az:
	m.StepsLeft = b - 1
	fW = Fn637(m, aA, H, u)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		i = u
		j = v
		k = c
		l = aA
		n = H
		o = r
		p = D
		q = 11
		goto a
	}
	Z = fW
	goto aA
aB:
	if Z == r {
		bn = u
		aH = v
		bo = Z
		bp = H
		bq = r
		br = D
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, _consts[14]))
	aB = f0
	aC = f + 16
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1016(m, aB, 16801415, aC)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		i = aB
		j = aC
		k = c
		l = Z
		n = H
		o = r
		p = D
		q = 12
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aD = cq
	goto aI
aJ:
	bj = 0
	f6 = m.G1
	if f6 == 2 {
		goto bT
	}
	aF = aD
	bk = 1
	cr = bj
	cs = bj
bU:
	gf = m.G1
	if gf == 2 {
		goto bV
	}
	ct = bj
bW:
	gm = m.G1
	if gm == 0 {
		goto bX
	}
	bl = cr
	bm = cs
bY:
	gq = m.G1
	cu = 0
	if base.B2i32(gq == cu)|base.B2i32(ct == cu) != 0 {
		goto bZ
	}
	cv = aF
b0:
	gt = m.G1
	if gt == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gD = m.G1
	if gD == 1 {
		i = aD
		j = be
		k = c
		l = bf
		n = bg
		o = bh
		p = bi
		q = 13
		goto a
	}
	cx = cw
	goto aK
bT:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aE)))
	gc = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = gb
	bk = gc
	cr = ge
	cs = gd
	goto bU
b2:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bl
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 16
	cw = 0
	goto m
bV:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ct = gl
	goto bW
bX:
	gn = *(*int32)(unsafe.Add(a, _consts[54]))
	gp = *(*int32)(unsafe.Add(a, _consts[22]))
	bl = gp
	bm = gn
	goto bY
bZ:
	m.StepsLeft = b - 1
	gr = Fn3998(m, bl, aF, bk, bm)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto b2
	}
	cv = gr
	goto b0
b1:
	cw = cv
	goto m
aL:
	m.G0 = f + 80
	m.StepsLeft = b
	return aH
aM:
	gG = *(*int32)(unsafe.Add(a, _consts[14]))
	aI = gG
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1016(m, aI, 16846973, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = aI
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = 14
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	gL = *(*int32)(unsafe.Add(a, _consts[14]))
	by = gL
	bz = f + 48
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1016(m, by, 16846952, bz)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = by
		j = bz
		k = aJ
		l = bu
		n = bv
		o = bw
		p = bx
		q = 15
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cn, co, cp, cq, cr, l, cs, ct, cu, cv, cw, R, j, aT, aU int32
	var aV, cx, cy, cz, cA, cB, cC, cD, v, cE, S, T, c, U, cF, V int32
	var aW, W, X, w, Y, cG, cH, x, k, aX, aY, aZ, a0, a1, Z, aa int32
	var ab, a2, cI, y, a3, ac, a4, ad, ae, af, ag, a5, cJ, z, a6, a7 int32
	var a8, ah, ai, A, cK, n, B, a9, ba, bb, aj, bc, C, ak, cL, cM int32
	var al, o, bd, be, bf, bg, bh, cN, p, D, E, cO, bi, cP, bj, cQ int32
	var cR, cS, cT, cU, g, cV, cW, cX, cY, cZ, c0, c1, bk, bl, h, bm int32
	var am, an, ao, c2, c3, c4, c5, c6, c7, c8, ap, c9, da, bn, bo, aq int32
	var e, F, db, dc, G, q, dd, bp, bq, de, df, dg, dh, di, ar, dj int32
	var dk, dl, H, as, at, dm, dn, do, dp, dq, dr, ds, au, dt, br, du int32
	var dv, av, dw, dx, bs, dy, bt, dz, bu, bv, dA, dB, dC, dD, dE, dF int32
	var aw, dG, dH, dI, bw, dJ, f, dK, bx, by, ax, ay, dL, dM, az, dN int32
	var bz, dO, dP, dQ, dR, dS, I, dT, dU, dV, dW, aA, aB, aC, bA, dX int32
	var dY, dZ, d0, d1, d2, d3, bB, d4, d5, r, aD, aE, d6, bC, aF, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, J, eg, eh, ei, bD, ej, ek, el int32
	var em, en, eo, bE, ep, bF, aG, eq, bG, bH, bI, bJ, bK, er, es, et int32
	var eu, ev, ew, i, ex, ey, ez, bL, eA, K, eB, bM, bN, eC, L, bO int32
	var aH, eD, s, N, O, t, eE, eF, bP, eG, aI, eH, eI, bQ, eJ, eK int32
	var eL, eM, eN, bR, eO, eP, aJ, aK, eQ, eR, eS, eT, eU, eV, eW, bS int32
	var eX, eY, bT, bU, P, aL, bV, bW, eZ, bX, bY, e0, e1, e2, bZ, e3 int32
	var b0, e4, e5, e6, e7, e8, e9, b1, fa, fb, fc, b2, fd, b3, b4, b5 int32
	var b6, fe, b7, ff, b8, b9, ca, cb, cc, fg, fh, cd, aM, ce, fi, cf int32
	var fj, cg, ch, ci, cj, fk, fl, ck, aN, fm, cl, fn, cm, Q, fo, aO int32
	var aP, aQ, aR, aS, fp, fq, fr, fs, ft, fu, u, fv, fw, fx int32
	_, _ = d7, e0
	d = 0
	cn = m.G1
	if cn == 2 {
		goto l
	}
	R = l0
	j = l1
	aT = d
	aU = d
	aV = d
m:
	cx = m.G1
	if cx == 2 {
		goto n
	}
	v = d
o:
	cE = m.G1
	if cE == 0 {
		goto p
	}
	T = R
	c = aT
	U = aV
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	W = T
	X = d
	w = aU
	Y = U
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	Z = W
	aa = X
	ab = w
	a2 = d
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	ad = Z
	ae = aa
	af = ab
	ag = Y
	a5 = a2
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	ah = ad
	ai = ae
	A = ag
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	aj = ah
	bc = ai
	C = af
	ak = A
A:
	cL = m.G1
	if cL == 0 {
		goto B
	}
	p = aj
	D = C
	E = ak
C:
	cO = m.G1
	if p != 0 {
		goto D
	}
	bi = 1
E:
	if bi != 0 {
		goto F
	}
	bN = p
G:
	eC = m.G1
	if eC == 0 {
		goto H
	}
	s = bN
	N = j
	O = D
	t = E
I:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(v == 1) != 0 {
		goto J
	}
	aI = N
K:
	eH = m.G1
	if eH|aI == 0 {
		Q = s
		goto a
	}
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(v == 2) != 0 {
		goto L
	}
	b3 = s
M:
	b4 = b3
	b5 = O
	b6 = t
N:
	fe = m.G1
	if fe == 0 {
		goto O
	}
	b8 = b4
	b9 = b5
P:
	ca = b8
	cb = b9
	cc = b6
Q:
	fg = m.G1
	if fg == 0 {
		goto R
	}
	cd = ca
S:
	aM = cd
	ce = cc
T:
	fi = m.G1
	if fi == 0 {
		goto U
	}
	cg = aM
	ch = ce
V:
	ci = cg
	cj = ch
W:
	fk = m.G1
	if fk == 0 {
		goto X
	}
	ck = ci
Y:
	aN = ck
Z:
	fm = m.G1
	if fm == 0 {
		goto aa
	}
ab:
	cl = aN
ac:
	fn = m.G1
	if fn == 0 {
		goto ad
	}
	cm = cl
ae:
	Q = cm
a:
	fo = m.G1
	if fo == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	R = cs
	j = ct
	aT = cu
	aU = cw
	aV = cv
	goto m
b:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aS
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aQ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 20
	m.StepsLeft = b
	return 0
n:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	v = cD
	goto o
p:
	if j != 0 {
		m.StepsLeft = b - 1
		S = Fn6052(m, 400)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(R))) = S
		T = -5
		c = S
		U = base.B2i32(S == 0)
		goto q
	}
	m.StepsLeft = b
	return 0
r:
	if U != 0 {
		Q = T
		goto a
	}
	base.MemoryCopy(m, c, j, int32(400))
	V = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c+100)))
	W = V
	X = base.B2i32(aW == V)
	w = aW
	Y = V
	goto s
t:
	if X == 0 {
		goto ag
	}
	aZ = W
	a0 = d
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+364)))
	Z = aZ
	aa = base.B2i32(a1 == 0)
	ab = a1
	a2 = a0
	goto u
ag:
	cH = *(*int32)(unsafe.Add(a, uint32(c+104)))
	x = cH - w
	m.StepsLeft = b - 1
	k = Fn6052(m, x)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		cl = k
		goto ac
	}
	aX = 0
	aY = base.B2i32(x == aX)
	if aY == aX {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c+104))) = k + x
	*(*int32)(unsafe.Add(a, uint32(c+100))) = k
	aZ = k
	a0 = aY
	goto ah
ai:
	base.MemoryCopy(m, k, w, x)
	goto aj
v:
	if aa == 0 {
		goto ak
	}
	a3 = Y
al:
	ac = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c+368)))
	ad = ac
	ae = a4
	af = ac
	ag = a3
	a5 = base.B2i32(a4 == ac)
	goto w
ak:
	m.StepsLeft = b - 1
	y = Fn6052(m, 1024)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		base.MemoryCopy(m, y, ab, int32(1024))
		*(*int32)(unsafe.Add(a, uint32(c+364))) = y
		a3 = y
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c+364))) = 0
	aN = Z
	goto Z
x:
	if a5 == 0 {
		goto am
	}
	a7 = ad
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = a7
	ai = a8
	A = base.B2i32(a8 == 0)
	goto y
am:
	m.StepsLeft = b - 1
	z = Fn6052(m, 1024)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		base.MemoryCopy(m, z, ae, int32(1024))
		*(*int32)(unsafe.Add(a, uint32(c+368))) = z
		a7 = z
		goto an
	}
	a6 = c + 368
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	ci = a6
	cj = ag
	goto W
z:
	if A == 0 {
		goto ao
	}
	a9 = af
	ba = A
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(c+56)))
	aj = base.B2i32(bb == 0)
	bc = bb
	C = a9
	ak = ba
	goto A
ao:
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	B = Fn6052(m, n)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto aq
	}
	if n != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	a9 = B
	ba = n
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aM = ah
	ce = n
	goto T
ar:
	base.MemoryCopy(m, B, ai, n)
	goto as
B:
	if aj == 0 {
		goto at
	}
	bg = C
	bh = ak
au:
	cN = *(*int32)(unsafe.Add(a, uint32(c+68)))
	p = base.B2i32(cN == 0)
	D = bg
	E = bh
	goto C
at:
	cM = *(*int32)(unsafe.Add(a, uint32(c+48)))
	al = cM << 3
	m.StepsLeft = b - 1
	o = Fn6052(m, al)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto av
	}
	be = 0
	bf = base.B2i32(al == be)
	if bf == be {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = o
	bg = bf
	bh = o
	goto au
av:
	bd = c + 56
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	ca = bd
	cb = C
	cc = o
	goto Q
aw:
	base.MemoryCopy(m, o, bc, al)
	goto ax
D:
	bi = cO
	goto E
F:
	cP = m.G1
	bj = 0
	if base.B2i32(cP == bj)|base.B2i32(v == bj) != 0 {
		goto ay
	}
	K = p
az:
	eB = m.G1
	if K != 0 {
		goto aA
	}
	bM = 1
aB:
	if bM == 0 {
		b4 = K
		b5 = D
		b6 = E
		goto N
	}
	bN = K
	goto G
ay:
	cQ = m.G1
	if cQ == 2 {
		goto aC
	}
	bk = 0
	bl = d
	h = j
	bm = d
	am = d
	an = d
	ao = c
aD:
	c2 = m.G1
	if c2 == 2 {
		goto aE
	}
	ap = d
aF:
	c9 = m.G1
	if c9 == 0 {
		goto aG
	}
	aq = bk
	e = bl
	F = bm
aH:
	db = m.G1
	if db == 0 {
		goto aI
	}
	G = aq
	q = F
aJ:
	dd = m.G1
	bp = 0
	if base.B2i32(dd == bp)|base.B2i32(ap == bp) != 0 {
		goto aK
	}
	f = G
aL:
	dK = m.G1
	if dK == 0 {
		goto aM
	}
	ax = am
	ay = an
aN:
	dL = m.G1
	if dL == 0 {
		goto aO
	}
	az = h
aP:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ap == 1) != 0 {
		goto aQ
	}
aR:
	ek = m.G1
	if ek == 0 {
		goto aS
	}
d:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
aU:
	bE = q
aV:
	ep = m.G1
	if ep != 0 {
		goto aW
	}
	bF = 0
aX:
	aG = bF
e:
	eq = m.G1
	if eq == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eA = m.G1
	if eA == 1 {
		aO = p
		aP = j
		aQ = D
		aR = E
		aS = 0
		goto b
	}
	K = bL
	goto az
aC:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 28
	cU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = c1
	bl = cW
	h = c0
	bm = cX
	am = cY
	an = cZ
	ao = cV
	goto aD
g:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bK
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bJ
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 28
	bL = 0
	goto f
aE:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	ap = c8
	goto aF
aG:
	da = m.G0
	bn = da - 32
	m.G0 = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h+68)))
	aq = bo
	e = bn
	F = base.B2i32(bo == 0)
	goto aH
aI:
	if F != 0 {
		bE = F
		goto aV
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	G = dc
	q = -5
	goto aJ
aK:
	bq = 0
	de = m.G1
	if de == 2 {
		goto aZ
	}
	H = 17124016
	as = G
	at = bq
a0:
	dm = m.G1
	if dm == 2 {
		goto a1
	}
	au = bq
a2:
	dt = m.G1
	br = 0
	if base.B2i32(dt == br)|base.B2i32(au == br) != 0 {
		goto a3
	}
	av = at
a4:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(au == 1) != 0 {
		goto a5
	}
	bt = H
a6:
	dz = m.G1
	if dz == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dJ = m.G1
	if dJ == 1 {
		bG = G
		bH = h
		bI = am
		bJ = an
		bK = 0
		goto g
	}
	f = bw
	goto aL
aZ:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 12
	di = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(ar)))
	dk = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	H = dj
	as = dl
	at = dk
	goto a0
i:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bv
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = H
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bu
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bw = 0
	goto h
a1:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	au = ds
	goto a2
a3:
	m.StepsLeft = b - 1
	du = Fn1509(m, 32)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bu = at
		bv = 0
		goto i
	}
	av = du
	goto a4
a5:
	m.StepsLeft = b - 1
	dx = Fn3934(m, av, H, as)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dy = m.G1
	if dy == bs {
		bu = av
		bv = bs
		goto i
	}
	bt = dx
	goto a6
a7:
	bw = bt
	goto h
aM:
	if f == 0 {
		aG = q
		goto e
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(h+68)))
	ax = base.B2i32(by == bx)
	ay = by
	goto aN
aO:
	if ax != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2274
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	dM = *(*int32)(unsafe.Add(a, uint32(h+60)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dM
	az = e + 12
	goto aP
aQ:
	bz = 0
	dO = m.G1
	if dO == 2 {
		goto a8
	}
	aA = ay
	aB = 2275
	aC = az
	bA = bz
a9:
	dX = m.G1
	if dX == 2 {
		goto ba
	}
	bB = bz
bb:
	d4 = m.G1
	if d4 == 0 {
		goto bc
	}
	aD = aB
	aE = bA
bd:
	d6 = m.G1
	bC = 0
	if base.B2i32(d6 == bC)|base.B2i32(bB == bC) != 0 {
		goto be
	}
bf:
	d9 = m.G1
	if d9 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bD = 1
	ej = m.G1
	if ej == bD {
		bG = f
		bH = az
		bI = ax
		bJ = ay
		bK = bD
		goto g
	}
	goto aR
a8:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 16
	dS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	dU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aA = dT
	aB = dU
	aC = dV
	bA = dW
	goto a9
bh:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aF
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aA
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aE
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	goto j
ba:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bB = d3
	goto bb
bc:
	d5 = m.G0
	r = d5 - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aB
	aD = r + 8
	aE = r
	goto bd
be:
	aF = 0
	m.StepsLeft = b - 1
	d7 = Fn3958(m, aA, 2338, aF, aD, aF)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto bh
	}
	goto bf
bg:
	m.G0 = aE + 16
	goto j
aS:
	el = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if el == 0 {
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	Fn1451(m, em)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(f+28)))
	m.StepsLeft = b - 1
	Fn1451(m, en)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, f)
	a = m.M
	b = m.StepsLeft
	aG = q
	goto e
aT:
	*(*int32)(unsafe.Add(a, uint32(ao+68))) = f
	goto aU
aW:
	bF = bE
	goto aX
aY:
	m.G0 = e + 32
	bL = aG
	goto f
aA:
	bM = eB
	goto aB
H:
	L = 0
	bO = c + 392
	aH = *(*int32)(unsafe.Add(a, uint32(bO)))
	eD = base.B2i32(aH == L)
	if aH == L {
		Q = L
		goto a
	}
	s = L
	N = bO
	O = eD
	t = aH
	goto I
J:
	m.StepsLeft = b - 1
	eF = Fn3491(m, N, t)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eG = m.G1
	if eG == bP {
		aO = s
		aP = N
		aQ = O
		aR = t
		aS = bP
		goto b
	}
	aI = eF
	goto K
L:
	bQ = 0
	eJ = m.G1
	if eJ == 2 {
		goto bi
	}
	aJ = c
	aK = bQ
bj:
	eQ = m.G1
	if eQ == 2 {
		goto bk
	}
	bS = bQ
bl:
	eX = m.G1
	eY = m.G1
	if eY != 0 {
		goto bm
	}
	bT = aJ + 68
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	P = bT
	aL = bU
	bV = base.B2i32(bU == 0)
bn:
	if bV != 0 {
		goto bo
	}
	bW = 1
bp:
	if bW == 0 {
		goto c
	}
	eZ = m.G1
	bX = 0
	if base.B2i32(eZ == bX)|base.B2i32(bS == bX) != 0 {
		goto bq
	}
br:
	e2 = m.G1
	if e2 == 0 {
		goto bs
	}
c:
	e3 = m.G1
	if e3 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fd = m.G1
	if fd == 1 {
		aO = s
		aP = aI
		aQ = O
		aR = t
		aS = 2
		goto b
	}
	b3 = b2
	goto M
bi:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 8
	eN = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bR)))
	eP = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aJ = eO
	aK = eP
	goto bj
bu:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bY
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = P
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aL
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	b2 = 0
	goto k
bk:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bS = eW
	goto bl
bm:
	P = aJ
	aL = aK
	bV = aK
	goto bn
bo:
	bW = eX
	goto bp
bq:
	bY = 0
	m.StepsLeft = b - 1
	e0 = Fn3959(m, aL, 2273, bY)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bu
	}
	goto br
bs:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bZ == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3942(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto c
bt:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = b0
	b2 = b0
	goto k
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn6053(m, b7)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = b7
	b9 = ff
	goto P
R:
	m.StepsLeft = b - 1
	Fn6053(m, cb)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(c+368)))
	cd = fh
	goto S
U:
	m.StepsLeft = b - 1
	Fn6053(m, aM)
	a = m.M
	b = m.StepsLeft
	cf = c + 364
	fj = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = cf
	ch = fj
	goto V
X:
	m.StepsLeft = b - 1
	Fn6053(m, cj)
	a = m.M
	b = m.StepsLeft
	fl = *(*int32)(unsafe.Add(a, uint32(c+100)))
	ck = fl
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn6053(m, aN)
	a = m.M
	b = m.StepsLeft
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn6053(m, c)
	a = m.M
	b = m.StepsLeft
	cm = -5
	goto ae
af:
	m.StepsLeft = b
	return Q
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cn, co, cp, cq, cr, h, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, l, e, d, n, a4, a5, a6, a7, r, o, cC, cD, cE, cF, cG int32
	var cH, cI, p, cJ, cK, a8, a9, cL, i, f, q, g, cM, E, ba, bb int32
	var aA, aB, cN, cO, R, S, cP, bc, cQ, cR, T, cS, U, V, aC, bd int32
	var be, W, aD, X, aE, bf, bg, bh, bi, bj, cT, Y, F, bk, bl, aF int32
	var cU, cV, Z, aa, cW, cX, bm, cY, ab, cZ, bn, aG, bo, G, aH, ac int32
	var c0, H, c1, c2, ad, ae, af, c3, c4, c5, D, c6, aI, c7, aJ, bp int32
	var bq, br, bs, c8, bt, bu, aK, bv, bw, c9, bx, da, ag, by, bz, bA int32
	var bB, bC, db, bD, bE, bF, bG, bH, bI, bJ, bK, ah, ai, aj, bL, I int32
	var bM, J, bN, dc, aL, bO, dd, ak, K, L, de, bP, df, dg, dh, bQ int32
	var di, dj, dk, bR, bS, aM, aN, N, dl, aO, al, bT, bU, bV, bW, dm int32
	var C, am, bX, bY, an, aP, aQ, aR, dn, bZ, do, dp, ao, ap, dq, dr int32
	var ds, aq, dt, b0, aS, b1, b2, du, b3, b4, ar, as, b5, at, au, aT int32
	var aU, aV, dv, dw, b6, dx, av, aW, dy, dz, dA, aX, dB, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, dC, j, O, cf, cg, P, aY, aZ, a0, dD, ch int32
	var aw, Q, dE, ci, dF, dG, dH, ax, dI, dJ, dK, ay, dL, dM, cj, ck int32
	var dN, cl, a1, dO, dP, a2, dQ, dR, dS, a3, dT, az, dU, cm, c, dV int32
	var s, t, u, v, w, x, y, z, A, dW, dX, dY, dZ, d0, d1, k int32
	var d2, d3, d4 int32
	B = 0
	cn = m.G1
	if cn == 2 {
		goto d
	}
	l = l0
	e = l1
	d = l2
	n = l3
	a4 = B
	a5 = B
	a6 = B
	a7 = B
	r = B
	o = B
e:
	cC = m.G1
	if cC == 2 {
		goto f
	}
	p = B
g:
	cJ = m.G1
	if cJ == 0 {
		goto h
	}
	i = a4
	f = a5
	q = a6
	g = a7
i:
	cM = m.G1
	if cM == 0 {
		goto j
	}
k:
	E = l
	ba = n
	bb = i
	aA = q
	aB = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto m
	}
	R = ba
	S = bb
n:
	cP = m.G1
	bc = 0
	if base.B2i32(cP == bc)|base.B2i32(p == bc) != 0 {
		goto o
	}
	T = S
p:
	cS = m.G1
	if cS == 0 {
		goto q
	}
	bf = E
	bg = R
	bh = T
	bi = aA
	bj = aB
r:
	cT = m.G1
	if cT == 0 {
		goto s
	}
	Y = bf
	F = bg
	bk = bh
	bl = bi
	aF = bj
t:
	cU = m.G1
	if cU == 0 {
		goto u
	}
	Z = bk
	aa = bl
v:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	ab = Z
x:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
	bn = aa
z:
	aG = Y
	bo = ab
	G = bn
	aH = aF
	ac = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	ad = aG
	ae = bo
	af = aH
C:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
	D = ae
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	bq = G
	br = af
	bs = ac
G:
	c8 = m.G1
	if c8 == 0 {
		c = D
		goto a
	}
	bt = ad
	bu = D
	aK = bq
	bv = br
	bw = bs
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	ag = bt
	by = F
	bz = bu
	bA = aK
	bB = bv
	bC = bw
J:
	db = m.G1
	if db == 0 {
		goto K
	}
	bH = ag
	bI = by
	bJ = bz
	bK = f
	ah = bA
	ai = bB
L:
	aj = bH
	bL = e
	I = bI
	bM = bJ
	J = bK
	bN = bC
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto N
	}
	ak = bL
	K = bM
	L = bN
O:
	de = m.G1
	if L != 0 {
		goto P
	}
	bP = 1
Q:
	if bP != 0 {
		goto R
	}
	aM = aj
	aN = ak
	N = J
S:
	dl = m.G1
	if dl == 0 {
		goto T
	}
	bU = aM
	bV = aN
	bW = I
U:
	dm = m.G1
	if dm == 0 {
		goto V
	}
	C = bU
	am = bV
	bX = bW
	bY = K
	an = N
	aP = ah
	aQ = ai
	aR = L
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	ao = bX
	ap = bY
Y:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(p == 4) != 0 {
		goto Z
	}
	aq = ap
aa:
	dt = m.G1
	if dt == 0 {
		goto ab
	}
	ar = C
	as = am
	b5 = ao
	at = aq
	au = an
	aT = aP
	aU = aQ
	aV = aR
ac:
	dv = m.G1
	if dv == 0 {
		goto ad
	}
	av = ar
	aW = b5
ae:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(p == 5) != 0 {
		goto af
	}
	aX = at
ag:
	dB = m.G1
	if dB == 0 {
		c = aX
		goto a
	}
	b7 = av
	b8 = as
	b9 = aW
	ca = aX
	cb = au
	cc = aT
	cd = aU
	ce = aV
ah:
	dC = m.G1
	if dC == 0 {
		goto ai
	}
	j = b7
	O = b8
	cf = b9
	cg = ca
	P = cb
	aY = cc
	aZ = cd
	a0 = ce
aj:
	dD = m.G1
	if dD == 0 {
		goto ak
	}
	aw = cf
	Q = cg
al:
	dE = m.G1
	if dE == 0 {
		goto am
	}
	ax = aw
an:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(p == 6) != 0 {
		goto ao
	}
	ay = Q
ap:
	dL = m.G1
	if dL == 0 {
		goto aq
	}
	cl = ax
	a1 = ay
ar:
	dO = m.G1
	if dO == 0 {
		goto as
	}
	a2 = j
at:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(p == 7) != 0 {
		goto au
	}
	a3 = a1
av:
	dT = m.G1
	if dT == 0 {
		c = a3
		goto a
	}
	az = a3
c:
	dU = m.G1
	if dU != 0 {
		goto aw
	}
	cm = -1
ax:
	c = cm
a:
	dV = m.G1
	if dV == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 40
	cr = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = cs
	e = cB
	d = ct
	n = cu
	a4 = cv
	a5 = cw
	a6 = cx
	a7 = cy
	r = cz
	o = cA
	goto e
b:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = A
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d1)))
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
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 40
	m.StepsLeft = b
	return 0
f:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	p = cI
	goto g
h:
	cK = m.G0
	a8 = cK - 16
	m.G0 = a8
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	i = a9
	f = n + 1
	q = cL
	g = a8
	goto i
j:
	switch q {
	case 0:
		ag = l
		by = n
		bz = i
		bA = q
		bB = r
		bC = o
		goto J
	case 1, 2, 3:
		b7 = l
		b8 = e
		b9 = n
		ca = i
		cb = f
		cc = q
		cd = r
		ce = o
		goto ah
	default:
		az = i
		goto c
	case 5:
		C = l
		am = e
		bX = n
		bY = i
		an = f
		aP = q
		aQ = r
		aR = o
		goto W
	case 6:
		j = l
		O = e
		cf = n
		cg = i
		P = f
		aY = q
		aZ = r
		a0 = o
		goto aj
	case 7:
		c = i
		goto a
	case 8:
	case 9:
		Y = l
		F = n
		bk = i
		bl = q
		aF = r
		goto t
	case 10:
		ar = l
		as = e
		b5 = n
		at = i
		au = f
		aT = q
		aU = r
		aV = o
		goto ac
	}
	goto k
m:
	cO = *(*int32)(unsafe.Add(a, uint32(E+4)))
	R = cO
	S = g + 12
	goto n
o:
	m.StepsLeft = b - 1
	cQ = Fn3520(m, R, e, S, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		s = E
		t = e
		u = R
		v = S
		w = f
		x = aA
		y = aB
		z = o
		A = 0
		goto b
	}
	T = cQ
	goto p
q:
	if T != 0 {
		c = T
		goto a
	}
	U = -1
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aC == U {
		goto az
	}
	bd = V + aC
aA:
	be = base.B2i32(V == -1)
	if V == -1 {
		goto aB
	}
	W = bd
aC:
	aD = aC ^ -1
	if uint32(aD) < uint32(V) {
		goto aD
	}
	X = W
aE:
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	aE = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if aE != 0 {
		E = aE
		ba = X
		bb = aD
		aA = W
		aB = be
		goto l
	}
	bf = aE
	bg = X
	bh = aD
	bi = W
	bj = be
	goto r
az:
	bd = U
	goto aA
aB:
	W = U
	goto aC
aD:
	X = U
	goto aE
s:
	c = 0
	goto a
u:
	cV = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = cV
	aa = g + 12
	goto v
w:
	m.StepsLeft = b - 1
	cX = Fn3520(m, Z, e, aa, f)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cY = m.G1
	if cY == bm {
		s = Y
		t = e
		u = F
		v = Z
		w = f
		x = aa
		y = aF
		z = o
		A = bm
		goto b
	}
	ab = cX
	goto x
y:
	if ab != 0 {
		c = ab
		goto a
	}
	bn = 0
	goto z
B:
	H = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	c1 = base.B2i32(H == 0)
	if H == 0 {
		bt = H
		bu = c1
		aK = G
		bv = aH
		bw = ac
		goto H
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	ad = H
	ae = c2
	af = g + 8
	goto C
D:
	m.StepsLeft = b - 1
	c4 = Fn3520(m, ae, e, af, f)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		s = ad
		t = e
		u = F
		v = ae
		w = f
		x = G
		y = af
		z = ac
		A = 2
		goto b
	}
	D = c4
	goto E
F:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aI != c7 {
		goto aF
	}
	aJ = G
aG:
	bp = base.B2i32(D == 0)
	if D == 0 {
		aG = ad
		bo = D
		G = aJ
		aH = bp
		ac = aI
		goto A
	}
	bq = aJ
	br = bp
	bs = aI
	goto G
aF:
	aJ = 1
	goto aG
I:
	if aK == 0 {
		da = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(d))) = da
		c = 0
		goto a
	}
	if F != 0 {
		goto aH
	}
	bx = -2
aI:
	c = bx
	goto a
aH:
	bx = -1
	goto aI
K:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	bF = ag + 8
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(bG) <= uint32(bE) {
		c = bD
		goto a
	}
	bH = 0
	bI = bE
	bJ = bD
	bK = bG
	ah = e + 60
	ai = bF
	goto L
N:
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	bO = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	ak = bO
	K = aL
	L = base.B2i32(bO == dd)
	goto O
P:
	bP = de
	goto Q
R:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(p == 3) != 0 {
		goto aJ
	}
	bQ = ak
aK:
	di = m.G1
	if di != 0 {
		goto aL
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ai)))
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = dj
	bS = dk
aM:
	aM = bS
	aN = bQ
	N = bR
	goto S
aJ:
	m.StepsLeft = b - 1
	dg = Fn3529(m, I, J, K)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		s = aj
		t = ak
		u = I
		v = K
		w = J
		x = ah
		y = ai
		z = L
		A = 3
		goto b
	}
	bQ = dg
	goto aK
aL:
	bR = J
	bS = aj
	goto aM
T:
	aO = aM + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	al = aN + I
	bT = base.B2i32(uint32(al) < uint32(N))
	if uint32(al) < uint32(N) {
		aj = aO
		bL = bT
		I = al
		bM = K
		J = N
		bN = L
		goto M
	}
	bU = aO
	bV = bT
	bW = al
	goto U
V:
	c = 0
	goto a
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(C+16)))
	do = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if bZ != do {
		az = bZ
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(C+8)))
	ao = dp
	ap = g + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	dr = Fn3520(m, ao, am, ap, an)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		s = C
		t = am
		u = ao
		v = ap
		w = an
		x = aP
		y = aQ
		z = aR
		A = 4
		goto b
	}
	aq = dr
	goto aa
ab:
	if aq != 0 {
		c = aq
		goto a
	}
	b0 = 0
	aS = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if aS != 0 {
		goto aN
	}
	b4 = b0
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	c = b0
	goto a
aN:
	b1 = -1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	du = base.I32_div_u_s(b1, aS)
	if uint32(du) <= uint32(b2) {
		goto aP
	}
	b3 = b2 * aS
aQ:
	b4 = b3
	goto aO
aP:
	b3 = b1
	goto aQ
ad:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ar+4))))
	b6 = dw & 128
	if b6 != 0 {
		az = at
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar+20)))
	av = dx
	aW = b6
	goto ae
af:
	m.StepsLeft = b - 1
	dz = Fn3520(m, av, as, d, au)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		s = av
		t = as
		u = aW
		v = at
		w = au
		x = aT
		y = aU
		z = aV
		A = 5
		goto b
	}
	aX = dz
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = 0
	goto a
ak:
	ch = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if base.I32_popcnt(ch) == 1 {
		aw = base.I32_ctz(ch)
		Q = 0
		goto al
	}
	c = 0
	goto a
am:
	switch aw {
	case 0:
	case 1, 2, 3:
		cl = aw
		a1 = Q
		goto ar
	default:
		c = Q
		goto a
	}
	ci = 4
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(j+ci))))
	if dF&ci == 0 {
		dH = *(*int32)(unsafe.Add(a, uint32(j+24)))
		ax = dH
		goto an
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j+36)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	c = 0
	goto a
ao:
	m.StepsLeft = b - 1
	dJ = Fn3520(m, ax, O, d, P)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		s = j
		t = O
		u = ax
		v = Q
		w = P
		x = aY
		y = aZ
		z = a0
		A = 6
		goto b
	}
	ay = dJ
	goto ap
aq:
	if ay != 0 {
		c = ay
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j+36))) = dM
	cj = 4
	ck = j + cj
	dN = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = dN | cj
	c = 0
	goto a
as:
	dP = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a2 = dP
	goto at
au:
	m.StepsLeft = b - 1
	dR = Fn3520(m, a2, O, d, P)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		s = a2
		t = O
		u = cl
		v = a1
		w = P
		x = aY
		y = aZ
		z = a0
		A = 7
		goto b
	}
	a3 = dR
	goto av
aw:
	cm = az
	goto ax
ay:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
}
func Fn3616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, cI, cJ, cK, cL, cM, h, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, ae, as, g, e, c, f, l, bo, bp, d, cX, cY, cZ, c0, c1 int32
	var c2, c3, q, c4, bq, at, C, c5, br, c6, bs, au, aP, c7, bt, bu int32
	var c8, c9, aQ, da, af, r, db, av, dc, bv, bw, W, dd, de, bx, aw int32
	var df, aR, dg, dh, aS, di, ag, dj, s, by, n, ax, bz, bA, aT, bB int32
	var aU, dk, dl, aV, ay, bC, bD, dm, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var D, bM, X, ah, dn, do, dp, bN, ai, E, t, dq, bO, dr, bP, ds int32
	var dt, az, du, bQ, bR, dv, aW, bS, bT, bU, aX, aY, aZ, a0, a1, dw int32
	var aA, aj, a2, i, a3, bV, dx, bW, aB, aC, j, aD, bX, bY, a4, bZ int32
	var Y, dy, b0, b1, a5, b2, b3, a6, b4, b5, dz, b6, b7, b8, aE, a7 int32
	var F, aF, a8, a9, G, dA, b9, ca, cb, u, Z, aa, cc, dB, dC, cd int32
	var dD, ak, o, H, dE, ce, dF, cf, dG, dH, aG, dI, cg, ba, dJ, bb int32
	var ch, ci, cj, bc, ck, cl, cm, cn, aH, aI, aJ, aK, aL, aM, dK, co int32
	var dL, dM, aN, dN, cp, al, am, an, I, J, ao, ab, K, dO, cq, cr int32
	var L, bd, ap, dP, dQ, dR, ac, ad, dS, cs, dT, dU, aq, dV, ct, be int32
	var cu, cv, dW, v, w, x, y, z, p, A, B, dX, aO, bf, bg, bh int32
	var bi, bj, bk, bl, dY, cw, dZ, cx, cy, cz, bm, cA, cB, cC, cD, bn int32
	var cE, cF, d0, cG, d1, d2, cH, d3, N, O, P, Q, R, S, T, U int32
	var V, d4, d5, d6, d7, d8, d9, k, ea, eb, ec int32
	ar = 0
	cI = m.G1
	if cI == 2 {
		goto g
	}
	ae = l0
	as = l1
	g = l2
	e = l3
	c = l4
	f = l5
	l = l6
	bo = ar
	bp = ar
	d = ar
h:
	cX = m.G1
	if cX == 2 {
		goto i
	}
	q = ar
j:
	c4 = m.G1
	if c4 == 0 {
		goto k
	}
	at = bo
	C = bp
l:
	c5 = m.G1
	if c5 == 0 {
		goto m
	}
	au = ae
	aP = as
n:
	c7 = m.G1
	bt = 0
	if base.B2i32(c7 == bt)|base.B2i32(q == bt) != 0 {
		goto o
	}
	aQ = au
p:
	da = m.G1
	if da == 0 {
		goto q
	}
	af = aQ
	r = aP
r:
	db = m.G1
	if db != 0 {
		goto s
	}
	av = base.B2i32(e == 0)
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	W = av
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	aw = af
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	aS = aw
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ag = aS
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	bF = ag
	bG = r
	bH = g
	bI = W
	bJ = C
D:
	bK = bF
	bL = bG
	D = bH
	bM = e
	X = bI
	ah = bJ
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto F
	}
	ai = bK
	E = bL
	t = bM
G:
	dq = m.G1
	if ai != 0 {
		goto H
	}
	bO = 1
I:
	if bO != 0 {
		goto J
	}
	bR = X
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aY = ai
	aZ = D
	a0 = bR
	a1 = ah
M:
	dw = m.G1
	if dw == 0 {
		bm = aY
		cA = E
		cB = aZ
		cC = t
		cD = c
		bn = a0
		cE = a1
		cF = d
		goto N
	}
	aA = aY
	aj = E
	a2 = aZ
	i = t
	a3 = a0
	bV = a1
O:
	dx = m.G1
	if dx == 0 {
		goto P
	}
	aE = aA
	a7 = aj
	F = a2
	aF = i
	a8 = c
	a9 = a3
	G = bV
Q:
	dA = m.G1
	if dA == 0 {
		goto R
	}
	b9 = aF
S:
	ca = aE
	cb = a7
	u = b9
	Z = a8
	aa = a9
	cc = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto U
	}
	ak = ca
	o = cb
	H = cc
V:
	dE = m.G1
	ce = 0
	if H&base.B2i32(dE == ce) == ce {
		goto W
	}
	ba = aa
X:
	dJ = m.G1
	if dJ == 0 {
		goto Y
	}
	ck = ak
	cl = u
	cm = Z
	cn = ba
Z:
	aH = ck
	aI = o
	aJ = cl
	aK = cm
	aL = cn
	aM = H
aa:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(q == 4) != 0 {
		goto ab
	}
	aN = aL
ac:
	dN = m.G1
	if aN != 0 {
		goto ad
	}
	cp = 1
ae:
	if cp == 0 {
		v = aH
		w = aI
		x = F
		y = aJ
		z = aK
		p = aN
		A = G
		B = aM
		goto a
	}
	al = aH
	am = aI
	an = F
	I = aJ
	J = aK
	ao = aN
	ab = G
	K = aM
c:
	dO = m.G1
	if dO|ab == 0 {
		goto af
	}
	cq = al
	cr = am
	L = an
	bd = ao
	ap = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto ah
	}
	ac = cq
	ad = cr
ai:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(q == 5) != 0 {
		goto aj
	}
	aq = bd
ak:
	dV = m.G1
	if dV == 0 {
		goto al
	}
	cu = L
	cv = ap
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	v = ac
	w = ad
	x = cu
	y = I
	z = J
	p = aq
	A = cv
	B = K
a:
	dX = m.G1
	if dX == 0 {
		goto ao
	}
	aO = v
	bf = w
	bg = x
	bh = y
	bi = z
	bj = p
	bk = A
	bl = B
d:
	dY = m.G1
	if dY == 0 {
		goto ap
	}
	cy = aO
	cz = bj
aq:
	bm = cy
	cA = bf
	cB = bg
	cC = bh
	cD = bi
	bn = cz
	cE = bk
	cF = bl
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(q == 6) != 0 {
		goto ar
	}
	cH = bm
as:
	d3 = m.G1
	if d3 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 40
	cM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = cN
	as = cW
	g = cO
	e = cP
	c = cQ
	f = cR
	l = cS
	bo = cT
	bp = cU
	d = cV
	goto h
b:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = V
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = U
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	m.StepsLeft = b
	return 0
i:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto j
k:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	at = bq
	C = as | e
	goto l
m:
	if C != 0 {
		af = ae
		r = as
		goto r
	}
	br = base.B2i32(g|c == 0)
	if g|c == 0 {
		v = ae
		w = br
		x = g
		y = e
		z = c
		p = at
		A = C
		B = d
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if c6 <= 1 {
		goto au
	}
	bs = 0
av:
	au = bs
	aP = br
	goto n
au:
	bs = 128
	goto av
o:
	bu = 1
	m.StepsLeft = b - 1
	c8 = Fn3604(m, f, l, au, -1, bu)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == bu {
		N = au
		O = aP
		P = g
		Q = e
		R = c
		S = at
		T = C
		U = d
		V = 0
		goto b
	}
	aQ = c8
	goto p
q:
	m.StepsLeft = b
	return aQ
s:
	av = at
	goto t
u:
	if r != 0 {
		goto aw
	}
	bv = 1
ax:
	if bv == 0 {
		aA = af
		aj = r
		a2 = g
		i = e
		a3 = av
		bV = C
		goto O
	}
	if e != 0 {
		goto ay
	}
	bw = c
az:
	W = base.B2i32(bw == 0)
	goto v
aw:
	bv = av
	goto ax
ay:
	bw = g
	goto az
w:
	if W != 0 {
		ag = af
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if de <= 1 {
		goto aA
	}
	bx = 0
aB:
	aw = bx
	goto x
aA:
	bx = 128
	goto aB
y:
	aR = 1
	m.StepsLeft = b - 1
	dg = Fn3604(m, f, l, aw, -1, aR)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == aR {
		N = aw
		O = r
		P = g
		Q = e
		R = c
		S = W
		T = C
		U = d
		V = aR
		goto b
	}
	aS = dg
	goto z
A:
	m.StepsLeft = b
	return aS
C:
	if e != 0 {
		goto aC
	}
	s = r
aD:
	if e != 0 {
		goto aE
	}
	by = g
aF:
	if by == 0 {
		goto aG
	}
	if s == 0 {
		aO = ag
		bf = r
		bg = g
		bh = e
		bi = c
		bj = W
		bk = s
		bl = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(aV)))
	bC = base.B2i32(ay <= 0)
	if ay <= 0 {
		aO = ag
		bf = bC
		bg = aV
		bh = e
		bi = c
		bj = W
		bk = ay
		bl = d
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	dm = base.B2i32(1 < bD)
	if 1 < bD {
		goto aH
	}
	bE = 128
aI:
	bF = dm
	bG = bC
	bH = aV + 8
	bI = bE
	bJ = ay
	goto D
aC:
	s = e
	goto aD
aE:
	by = c
	goto aF
aG:
	m.StepsLeft = b - 1
	n = Fn6052(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto aJ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ax == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	bz = Fn6052(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto e
	}
	aT = -5
aL:
	if aT != 0 {
		v = ax
		w = r
		x = n
		y = e
		z = c
		p = aT
		A = s
		B = d
		goto a
	}
	bB = 4
	aU = *(*int32)(unsafe.Add(a, uint32(s+bB)))
	*(*int32)(unsafe.Add(a, uint32(n+bB))) = aU
	if aU != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b
	return 0
aJ:
	m.StepsLeft = b
	return -5
e:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bA
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ax
	aT = bA
	goto aL
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto e
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, dk, dl, aU)
	goto aN
aH:
	bE = 0
	goto aI
F:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = *(*int32)(unsafe.Add(a, uint32(D-4)))
	bN = dp - 1
	ai = base.B2i32(uint32(bN) < uint32(X))
	E = bN
	t = do
	goto G
H:
	bO = dq
	goto I
J:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto aO
	}
	az = X
aP:
	du = m.G1
	if az != 0 {
		goto aQ
	}
	bQ = 1
aR:
	if bQ == 0 {
		v = ai
		w = E
		x = D
		y = t
		z = c
		p = az
		A = ah
		B = d
		goto a
	}
	bR = az
	goto K
aO:
	bP = 1
	m.StepsLeft = b - 1
	ds = Fn3604(m, f, l, X, E, bP)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bP {
		N = ai
		O = E
		P = D
		Q = t
		R = c
		S = X
		T = ah
		U = d
		V = 2
		goto b
	}
	az = ds
	goto aP
aQ:
	bQ = du
	goto aR
L:
	aW = base.B2i32(t != -1)
	if aW == 0 {
		goto aS
	}
	bS = D + 8
	bT = 1
	bU = t + bT
	aX = ah - bT
	if aX != 0 {
		bK = aW
		bL = E
		D = bS
		bM = t
		X = bU
		ah = aX
		goto E
	}
	aY = aW
	aZ = bS
	a0 = bU
	a1 = aX
	goto M
aS:
	m.StepsLeft = b
	return 0
P:
	if a2 == 0 {
		goto aT
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = a5 + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if c != 0 {
		al = aA
		am = aj
		an = b2
		I = a5
		J = c
		ao = a3
		ab = b3
		K = d
		goto c
	}
	a6 = aj
	b4 = b2
	b5 = b3
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if dz <= 1 {
		goto aV
	}
	b6 = 0
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aE = base.B2i32(b8 <= 0)
	a7 = a6
	F = b4
	aF = b7
	a8 = b8
	a9 = b6
	G = b5
	goto Q
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	aB = bW + 4
	aC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if c != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	j = Fn6052(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j == 0 {
		goto aY
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aD == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	bX = Fn6052(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto f
	}
	a4 = -5
a0:
	if a4 != 0 {
		v = aD
		w = j
		x = aB
		y = i
		z = c
		p = a4
		A = aC
		B = d
		goto a
	}
	bZ = 4
	Y = *(*int32)(unsafe.Add(a, uint32(i+bZ)))
	*(*int32)(unsafe.Add(a, uint32(j+bZ))) = Y
	dy = base.B2i32(Y == 0)
	if Y == 0 {
		al = dy
		am = j
		an = aB
		I = i
		J = c
		ao = Y
		ab = aC
		K = d
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, b0, b1, Y)
	al = b0
	am = b1
	an = aB
	I = i
	J = c
	ao = Y
	ab = aC
	K = d
	goto c
aX:
	a6 = i
	b4 = aB
	b5 = aC
	goto aU
aY:
	m.StepsLeft = b
	return -5
f:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bY
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aD
	a4 = bY
	goto a0
aZ:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto f
aV:
	b6 = 128
	goto aW
R:
	if aE != 0 {
		aH = aE
		aI = a7
		aJ = aF
		aK = a8
		aL = a9
		aM = d
		goto aa
	}
	b9 = aF + 8
	goto S
U:
	dC = *(*int32)(unsafe.Add(a, uint32(u-4)))
	cd = dC - 1
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = cd
	o = dD
	H = base.B2i32(uint32(cd) < uint32(aa))
	goto V
W:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(q == 3) != 0 {
		goto a1
	}
	aG = aa
a2:
	dI = m.G1
	if aG != 0 {
		goto a3
	}
	cg = 1
a4:
	if cg == 0 {
		v = ak
		w = o
		x = F
		y = u
		z = Z
		p = aG
		A = G
		B = H
		goto a
	}
	ba = aG
	goto X
a1:
	cf = 1
	m.StepsLeft = b - 1
	dG = Fn3604(m, f, l, aa, ak, cf)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == cf {
		N = ak
		O = o
		P = F
		Q = u
		R = Z
		S = aa
		T = G
		U = H
		V = 3
		goto b
	}
	aG = dG
	goto a2
a3:
	cg = dI
	goto a4
Y:
	bb = base.B2i32(o == -1)
	if o == -1 {
		al = bb
		am = o
		an = F
		I = u
		J = Z
		ao = ba
		ab = G
		K = H
		goto c
	}
	ch = u + 8
	ci = 1
	cj = o + ci
	bc = Z - ci
	if bc != 0 {
		ca = bb
		cb = o
		u = ch
		Z = bc
		aa = cj
		cc = H
		goto T
	}
	ck = bb
	cl = ch
	cm = bc
	cn = cj
	goto Z
ab:
	co = 1
	m.StepsLeft = b - 1
	dL = Fn3604(m, f, l, aL, -1, co)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == co {
		N = aH
		O = aI
		P = F
		Q = aJ
		R = aK
		S = aL
		T = G
		U = aM
		V = 4
		goto b
	}
	aN = dL
	goto ac
ad:
	cp = dN
	goto ae
af:
	m.StepsLeft = b
	return 0
ah:
	dQ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = dR
	ad = dQ
	goto ai
aj:
	cs = 1
	m.StepsLeft = b - 1
	dT = Fn3604(m, f, l, ac, ad, cs)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == cs {
		N = ac
		O = ad
		P = L
		Q = I
		R = J
		S = bd
		T = ap
		U = K
		V = 5
		goto b
	}
	aq = dT
	goto ak
al:
	if aq != 0 {
		v = ac
		w = ad
		x = L
		y = I
		z = J
		p = aq
		A = ap
		B = K
		goto a
	}
	ct = L + 8
	be = ap - 1
	if be != 0 {
		cq = ac
		cr = ad
		L = ct
		bd = aq
		ap = be
		goto ag
	}
	cu = ct
	cv = be
	goto am
an:
	m.StepsLeft = b
	return 0
ao:
	m.StepsLeft = b
	return p
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	dZ = base.B2i32(1 < cw)
	if 1 < cw {
		goto a5
	}
	cx = 128
a6:
	cy = dZ
	cz = cx
	goto aq
a5:
	cx = 0
	goto a6
ar:
	cG = 1
	m.StepsLeft = b - 1
	d1 = Fn3604(m, f, l, bn, -1, cG)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == cG {
		N = bm
		O = cA
		P = cB
		Q = cC
		R = cD
		S = bn
		T = cE
		U = cF
		V = 6
		goto b
	}
	cH = d1
	goto as
at:
	m.StepsLeft = b
	return cH
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, be, h, E int32
	var f, l, X, n, o, bf, bg, bh, bi, bj, bk, bl, j, bm, bn, F int32
	var bo, ak, bp, bq, g, br, al, am, an, ao, ap, aq, bs, bt, b, bu int32
	var bv, p, bw, ar, as, bx, at, au, by, av, bz, G, H, Y, I, bA int32
	var bB, aw, bC, d, bD, Z, ax, ay, az, aA, aB, aC, aD, bE, aE, bF int32
	var bG, J, aF, aG, aa, bH, aH, bI, K, L, bJ, bK, bL, N, bM, aI int32
	var A, aJ, aK, ab, aL, bN, aM, bO, bP, O, y, B, bQ, bR, bS, e int32
	var bT, aN, aO, aP, aQ, ac, aR, bU, bV, aS, ad, ae, bW, bX, bY, P int32
	var bZ, aT, b0, C, Q, aU, R, aV, b1, af, ag, b2, S, T, b3, b4 int32
	var b5, U, b6, aW, V, z, ah, ai, aj, b7, b8, W, b9, ca, cb, i int32
	var cc, aX, aY, cd, ce, q, r, s, t, u, v, w, cf, cg, ch, ci int32
	var cj, ck, x, cl, cm, cn int32
	var aZ, co, cp, a0, cq, cr, cs, ct, a1, cu, cv, cw, cx, a2, cy, cz int64
	D = 0
	a3 = m.G1
	if a3 == 2 {
		goto c
	}
	h = l0
	E = l1
	f = l2
	l = l3
	X = D
	n = D
	o = D
d:
	bf = m.G1
	if bf == 2 {
		goto e
	}
	j = D
f:
	bm = m.G1
	if bm == 0 {
		goto g
	}
	F = E
h:
	bo = m.G1
	ak = 0
	if base.B2i32(bo == ak)|base.B2i32(j == ak) != 0 {
		goto i
	}
	g = F
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	b = g
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	p = X
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	G = l
	H = p
	Y = n
	I = o
p:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = G
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	J = d
	aF = H
	aG = Y
	aa = I
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	K = aF
	L = aG
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	N = f
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	A = N
	aJ = J
	aK = K
	ab = L
	aL = aa
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	O = aJ
	y = aK
	B = aL
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = O
D:
	bT = m.G1
	if bT == 0 {
		goto E
	}
	ad = y
	ae = ab
F:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	P = A
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	C = P
	Q = e
	aU = ad
	R = ae
	aV = B
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	S = aU
	T = aV
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	U = C
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	V = U
	z = Q
	ah = S
	ai = R
	aj = T
b:
	b7 = m.G1
	if b7 == 0 {
		goto P
	}
	W = ah
Q:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = W
S:
	cc = m.G1
	if cc == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+24))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = a8
	E = be
	f = a9
	l = ba
	X = bb
	n = bc
	o = bd
	goto d
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = v
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 28
	m.StepsLeft = c
	return 0
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	j = bl
	goto f
g:
	if E != 0 {
		b = E
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h+172)))
	F = bn
	goto h
i:
	m.StepsLeft = c - 1
	bp = Fn2626(m, F, 43, 36)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		q = F
		r = f
		s = l
		t = X
		u = n
		v = o
		w = 0
		goto a
	}
	g = bp
	goto j
k:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	al = 12
	co = *(*int64)(unsafe.Add(a, uint32(f+al)))
	*(*int64)(unsafe.Add(a, uint32(g+al))) = co
	am = 4
	an = f + am
	cp = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g+am))) = cp
	ao = h + 176
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + aq
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ap
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bs&32767 | bt<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aq
	m.StepsLeft = c
	return g
m:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(uint32(bv)>>8)&127 - 43
	goto n
o:
	switch p {
	case 0:
	default:
		V = f
		z = l
		ah = p
		ai = n
		aj = o
		goto b
	case 33:
		C = f
		Q = l
		aU = p
		R = n
		aV = o
		goto J
	case 34:
		A = f
		aJ = l
		aK = p
		ab = n
		aL = o
		goto z
	case 36:
		J = l
		aF = p
		aG = n
		aa = o
		goto t
	}
	ar = b + 32
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto U
	}
	at = b
V:
	au = b + 28
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	av = by + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	bz = *(*int32)(unsafe.Add(a, uint32(h+172)))
	G = bz
	H = at
	Y = av
	I = ar
	goto p
U:
	bx = *(*int32)(unsafe.Add(a, uint32(as+28)))
	at = bx
	goto V
q:
	m.StepsLeft = c - 1
	bB = Fn2626(m, G, 43, 36)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bC = m.G1
	if bC == aw {
		q = b
		r = f
		s = G
		t = H
		u = Y
		v = I
		w = aw
		goto a
	}
	d = bB
	goto r
s:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = a0
	*(*int64)(unsafe.Add(a, uint32(d+12))) = a0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	Z = 12
	ax = f + Z
	cq = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(d+Z))) = cq
	ay = 4
	az = f + ay
	cr = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(d+ay))) = cr
	aA = h + 176
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + aC
	aD = 32
	*(*int32)(unsafe.Add(a, uint32(d+aD))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aE = 28
	*(*int32)(unsafe.Add(a, uint32(d+aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(H+aD))) = d
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bF&32767 | bE<<15
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bG+aE))) = d
	cs = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = cs
	m.StepsLeft = c
	return b
u:
	aH = b + 24
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	K = aH
	L = bI
	goto v
w:
	m.StepsLeft = c - 1
	bK = Fn3725(m, h, L, f, J)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = b
		r = f
		s = J
		t = K
		u = L
		v = aa
		w = 2
		goto a
	}
	N = bK
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aI = 12
	ct = *(*int64)(unsafe.Add(a, uint32(N+aI)))
	*(*int64)(unsafe.Add(a, uint32(b+aI))) = ct
	m.StepsLeft = c
	return b
A:
	aM = b + 28
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	bP = *(*int32)(unsafe.Add(a, uint32(h+172)))
	O = bP
	y = bO
	B = aM
	goto B
C:
	m.StepsLeft = c - 1
	bR = Fn2626(m, O, 43, 36)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = b
		r = A
		s = O
		t = y
		u = ab
		v = B
		w = 3
		goto a
	}
	e = bR
	goto D
E:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+12))) = a1
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	aN = 12
	cu = *(*int64)(unsafe.Add(a, uint32(y+aN)))
	*(*int64)(unsafe.Add(a, uint32(e+aN))) = cu
	aO = 4
	aP = y + aO
	cv = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(e+aO))) = cv
	aQ = h + 176
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ac + aR
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ac
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bU&32767 | bV<<15
	aS = e + 28
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	ad = aS
	ae = ac
	goto F
G:
	m.StepsLeft = c - 1
	bX = Fn3711(m, h, e, A)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = b
		r = A
		s = e
		t = ad
		u = ae
		v = B
		w = 4
		goto a
	}
	P = bX
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	aT = 12
	cw = *(*int64)(unsafe.Add(a, uint32(P+aT)))
	*(*int64)(unsafe.Add(a, uint32(b+aT))) = cw
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	af = b + 28
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b2&32512 != 11008 {
		V = C
		z = Q
		ah = af
		ai = R
		aj = ag
		goto b
	}
	S = af
	T = ag
	goto L
M:
	m.StepsLeft = c - 1
	b4 = Fn3711(m, h, T, C)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		q = b
		r = C
		s = Q
		t = S
		u = R
		v = T
		w = 5
		goto a
	}
	U = b4
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	aW = 12
	cx = *(*int64)(unsafe.Add(a, uint32(U+aW)))
	*(*int64)(unsafe.Add(a, uint32(b+aW))) = cx
	m.StepsLeft = c
	return b
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	W = b8
	goto Q
R:
	m.StepsLeft = c - 1
	ca = Fn2626(m, W, 77, 32)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		q = b
		r = V
		s = z
		t = W
		u = ai
		v = aj
		w = 6
		goto a
	}
	i = ca
	goto S
T:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = a2
	*(*int64)(unsafe.Add(a, uint32(i+12))) = a2
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	cy = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = cz
	*(*int32)(unsafe.Add(a, uint32(i+28))) = V
	*(*int32)(unsafe.Add(a, uint32(i+24))) = b
	aX = h + 176
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY + 1
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cd&32767 | ce<<15
	m.StepsLeft = c
	return i
}
func Fn3819(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, b2, b3, b4, b5, b6, o, b7, b8, b9, ca, cb, cc, e, l, aS int32
	var aT, x, aU, cd, ce, cf, cg, ch, ci, cj, f, ck, cl, aV, cm, J int32
	var c, K, cn, p, ae, af, y, z, aW, aX, aY, aZ, ag, ah, a0, ai int32
	var a1, a2, a3, aj, ak, co, a4, cp, cq, A, cr, a5, a6, a7, al, cs int32
	var L, am, ct, an, a8, cu, cv, d, cw, cx, cy, ao, N, a9, ba, bb int32
	var O, ap, bc, cz, cA, bd, aq, be, cB, cC, ar, bf, P, cD, cE, Q int32
	var q, B, cF, R, cG, S, cH, cI, cJ, cK, cL, C, cM, cN, cO, cP int32
	var cQ, as, T, bg, at, bh, cR, cS, cT, cU, cV, cW, cX, au, cY, bi int32
	var av, aw, ax, cZ, bj, c0, c1, r, c2, bk, c3, c4, bl, ay, c5, bm int32
	var c6, c7, bn, bo, bp, c8, c9, da, db, dc, dd, D, de, df, dg, bq int32
	var br, dh, az, di, bs, aA, dj, dk, dl, dm, dn, do, dp, dq, bt, dr int32
	var ds, dt, du, dv, dw, dx, aB, dy, dz, U, dA, bu, E, dB, dC, V int32
	var dD, dE, bv, dF, bw, dG, bx, by, dH, dI, dJ, dK, dL, bz, dM, dN int32
	var dO, dP, dQ, bA, dR, s, dS, bB, bC, bD, t, F, aC, dT, W, dU int32
	var dV, dW, dX, dY, G, dZ, d0, d1, d2, d3, aD, X, bE, aE, bF, d4 int32
	var d5, d6, d7, d8, d9, ea, aF, eb, bG, aG, aH, aI, ec, bH, ed, ee int32
	var u, ef, bI, eg, eh, bJ, aJ, ei, bK, ej, ek, bL, bM, bN, el, em int32
	var en, eo, ep, eq, H, er, es, et, bO, eu, I, ev, bP, ew, ex, ey int32
	var ez, eA, aK, eB, eC, eD, aL, aM, bQ, eE, eF, eG, eH, eI, eJ, eK int32
	var bR, eL, eM, Y, Z, aN, eN, bS, bT, eO, eP, bU, eQ, eR, eS, eT int32
	var eU, eV, eW, aO, eX, eY, eZ, bV, e0, bW, e1, aa, e2, e3, e4, v int32
	var e5, aP, e6, bX, e7, e8, ab, ac, ad, e9, fa, fb, aQ, bY, bZ, fc int32
	var fd, fe, ff, fg, fh, fi, fj, aR, fk, fl, fm, fn, fo, fp, fq, fr int32
	var b0, fs, ft, fu, fv, fw, fx, fy, b1, fz, fA, fB, fC, fD, fE, fF int32
	var g, h, i, j, k, fG, fH, fI, fJ, fK, fL, w, fM, fN, fO int32
	n = 0
	b2 = m.G1
	if b2 == 2 {
		goto m
	}
	e = l0
	l = l1
	aS = n
	aT = n
	x = n
	aU = n
n:
	cd = m.G1
	if cd == 2 {
		goto o
	}
	f = n
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	J = aS
	c = aT
	K = aU
r:
	cn = m.G1
	if cn == 0 {
		goto s
	}
	aj = J
	ak = K
t:
	co = m.G1
	a4 = 0
	if base.B2i32(co == a4)|base.B2i32(f == a4) != 0 {
		goto u
	}
	A = aj
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	a6 = ak
x:
	a7 = A
	al = a6
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	L = a7
	am = al
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	Q = l
	q = L
	B = am
d:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	R = Q
D:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	az = R
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	aA = az
H:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	s = aA
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	t = q
	F = x
	aC = B
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	I = aC
N:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	bW = s
P:
	e1 = m.G1
	if e1 != 0 {
		goto Q
	}
	aa = c + 36
R:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	v = aa
T:
	e5 = m.G1
	if e5 == 0 {
		goto U
	}
	ab = t
	ac = F
	ad = I
V:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
	bZ = ab
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	fF = m.G1
	if fF == 0 {
		goto ac
	}
	m.StepsLeft = b
	return
m:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = b7
	l = cc
	aS = b8
	aT = b9
	x = ca
	aU = cb
	goto n
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = k
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
	m.StepsLeft = b
	return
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
	cl = m.G0
	aV = cl - 48
	m.G0 = aV
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = 16825376
	c = aV
	K = cm - 69
	goto r
s:
	switch K {
	case 0, 32:
		p = J
		goto b
	case 1, 33:
		goto ad
	default:
		a2 = J
		a3 = K
	case 4, 36:
		goto ae
	case 7, 39:
		goto af
	}
ag:
	aj = a2
	ak = a3
	goto t
b:
	ae = l
	af = p
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if z != 0 {
		goto ai
	}
	aW = 0
aj:
	if aW == 0 {
		goto ak
	}
	aZ = 1
	if uint32((y-65)&255) < 26 {
		goto al
	}
	ag = y
am:
	if uint32((z-65)&255) < 26 {
		goto an
	}
	ah = z
ao:
	if ag == ah&255 {
		ae = ae + aZ
		af = af + aZ
		goto ah
	}
	if base.I32_extend8_s(ah) < base.I32_extend8_s(ag) {
		goto ap
	}
	a0 = -1
aq:
	ai = a0
ar:
	a1 = base.B2i32(ai == 0)
	if ai == 0 {
		a7 = p
		al = a1
		goto y
	}
	a2 = p
	a3 = a1
	goto ag
af:
	p = 16846375
	goto b
ad:
	p = 16822849
	goto b
ae:
	p = 16825503
	goto b
ai:
	aW = y
	goto aj
ak:
	if z&255 != 0 {
		goto as
	}
	aX = 0
at:
	if y != 0 {
		goto au
	}
	aY = aX
av:
	ai = aY
	goto ar
as:
	aX = -1
	goto at
au:
	aY = 1
	goto av
al:
	ag = y | 32
	goto am
an:
	ah = z | 32
	goto ao
ap:
	a0 = 1
	goto aq
u:
	m.StepsLeft = b - 1
	cp = Fn605(m, l)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		g = l
		h = aj
		i = x
		j = ak
		k = 0
		goto a
	}
	A = cp
	goto v
w:
	a5 = base.B2i32(0 <= A)
	if 0 <= A {
		L = A
		am = a5
		goto A
	}
	a6 = a5
	goto x
z:
	Q = l
	q = 16802888
	B = al
	goto d
B:
	an = 0
	if L < an {
		d = an
		goto e
	}
	a8 = L & 16777215
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	if cu <= a8 {
		d = an
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a8*12)+uint32(_consts[13])))
	d = cv
e:
	cw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cw == 1 {
		goto aw
	}
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Q = cy
	q = 16844538
	B = am
	goto d
ay:
	*(*int32)(unsafe.Add(a, uint32(e+128))) = d
	ao = *(*int32)(unsafe.Add(a, uint32(e+216)))
	if ao == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if N <= 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ba = 0
	if N != 1 {
		goto az
	}
	bf = ba
aA:
	P = *(*int32)(unsafe.Add(a, uint32(a9+bf<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if d == cD {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if cE != 1 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = d
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
aw:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if cx&1 == 0 {
		goto ay
	}
	goto ax
az:
	bb = ba
	O = a9
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	bc = ap + 4
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if d != cz {
		goto aE
	}
aF:
	bd = 4
	aq = *(*int32)(unsafe.Add(a, uint32(O+bd)))
	be = aq + bd
	cB = *(*int32)(unsafe.Add(a, uint32(be)))
	if d != cB {
		goto aG
	}
aH:
	ar = bb + 2
	if N&2147483646 != ar {
		bb = ar
		O = O + 8
		goto aD
	}
	if N&1 == 0 {
		goto c
	}
	bf = ar
	goto aA
aE:
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cA != 1 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(bc))) = d
	goto aF
aI:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto aJ
aG:
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cC != 1 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(be))) = d
	goto aH
aK:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto aL
aB:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto aC
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	R = c + 16
	goto D
E:
	S = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	as = q
	T = R
	bg = S
	at = S
	bh = S
aN:
	cR = m.G1
	if cR == 2 {
		goto aO
	}
	au = S
aP:
	cY = m.G1
	if cY == 0 {
		goto aQ
	}
	aw = bg
	ax = bh
aR:
	cZ = m.G1
	bj = 0
	if base.B2i32(cZ == bj)|base.B2i32(au == bj) != 0 {
		goto aS
	}
	r = aw
aT:
	c2 = m.G1
	if c2 == 0 {
		goto aU
	}
	ay = at
aV:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(au == 1) != 0 {
		goto aW
	}
aX:
	c7 = m.G1
	if c7 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = 1
	dh = m.G1
	if dh == br {
		g = R
		h = q
		i = x
		j = B
		k = br
		goto a
	}
	az = bq
	goto F
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	as = cM
	T = cQ
	bg = cN
	at = cO
	bh = cP
	goto aN
g:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bp
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = as
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ax
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	bq = 0
	goto f
aO:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	au = cX
	goto aP
aQ:
	bi = m.G0
	av = bi - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = T
	aw = bi
	ax = av
	goto aR
aS:
	m.StepsLeft = b - 1
	c0 = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bn = aw
		bo = at
		bp = 0
		goto g
	}
	r = c0
	goto aT
aU:
	bk = r + 12
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if c3&32 != 0 {
		goto aZ
	}
	bl = bk
a0:
	ay = bl
	goto aV
aZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = c4
	goto a0
aW:
	m.StepsLeft = b - 1
	Fn3923(m, r, ay, as, T)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c6 = m.G1
	if c6 == bm {
		bn = r
		bo = ay
		bp = bm
		goto g
	}
	goto aX
aY:
	m.G0 = ax + 16
	bq = r
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bs
	aA = bs
	goto H
I:
	dk = m.G1
	if dk == 2 {
		goto a1
	}
	bt = 0
a2:
	dr = m.G1
	if dr == 2 {
		goto a3
	}
	aB = n
a4:
	dy = m.G1
	if dy == 0 {
		goto a5
	}
	U = bt
a6:
	dA = m.G1
	bu = 0
	if base.B2i32(dA == bu)|base.B2i32(aB == bu) != 0 {
		goto a7
	}
	V = U
a8:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aB == 1) != 0 {
		goto a9
	}
	bw = V
ba:
	dG = m.G1
	if dG == 0 {
		bA = bw
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dR = m.G1
	if dR == 1 {
		g = aA
		h = q
		i = x
		j = B
		k = 2
		goto a
	}
	s = bA
	goto J
a1:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bt = dq
	goto a2
i:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = by
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + bz
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bx
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + bz
	bA = 0
	goto h
a3:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aB = dx
	goto a4
a5:
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	U = dz
	goto a6
a7:
	E = 0
	m.StepsLeft = b - 1
	dB = Fn5313(m, U, E, -1, E, E, E)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bx = U
		by = E
		goto i
	}
	V = dB
	goto a8
a9:
	m.StepsLeft = b - 1
	dE = Fn5314(m, V)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dF = m.G1
	if dF == bv {
		bx = V
		by = bv
		goto i
	}
	bw = dE
	goto ba
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	bB = e + 116
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(e+124)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bC
	t = bB
	F = bC
	aC = bD
	goto L
M:
	W = 0
	dU = m.G1
	if dU == 2 {
		goto bb
	}
	aD = 16861882
	X = c
	bE = W
	aE = W
	bF = W
bc:
	d4 = m.G1
	if d4 == 2 {
		goto bd
	}
	aF = W
be:
	eb = m.G1
	if eb == 0 {
		goto bf
	}
	aH = bE
	aI = bF
bg:
	ec = m.G1
	bH = 0
	if base.B2i32(ec == bH)|base.B2i32(aF == bH) != 0 {
		goto bh
	}
	u = aH
bi:
	ef = m.G1
	if ef == 0 {
		goto bj
	}
	aJ = aE
bk:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aF == 1) != 0 {
		goto bl
	}
bm:
	ek = m.G1
	if ek == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eu = m.G1
	if eu == 1 {
		g = s
		h = t
		i = F
		j = aC
		k = 3
		goto a
	}
	I = bO
	goto N
bb:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aD = dZ
	X = d3
	bE = d0
	aE = d1
	bF = d2
	goto bc
k:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bN
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aD
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aI
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 20
	bO = 0
	goto j
bd:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aF = ea
	goto be
bf:
	bG = m.G0
	aG = bG - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = X
	aH = bG
	aI = aG
	goto bg
bh:
	m.StepsLeft = b - 1
	ed = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bL = aH
		bM = aE
		bN = 0
		goto k
	}
	u = ed
	goto bi
bj:
	bI = u + 12
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if eg&32 != 0 {
		goto bo
	}
	bJ = bI
bp:
	aJ = bJ
	goto bk
bo:
	eh = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = eh
	goto bp
bl:
	m.StepsLeft = b - 1
	Fn3923(m, u, aJ, aD, X)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ej = m.G1
	if ej == bK {
		bL = u
		bM = aJ
		bN = bK
		goto k
	}
	goto bm
bn:
	m.G0 = aI + 16
	bO = u
	goto j
O:
	bP = 0
	ew = m.G1
	if ew == 2 {
		goto bq
	}
	aL = s
	aM = I
	bQ = bP
br:
	eE = m.G1
	if eE == 2 {
		goto bs
	}
	bR = bP
bt:
	eL = m.G1
	if eL == 0 {
		goto bu
	}
	Z = aM
	aN = bQ
bv:
	eN = m.G1
	bS = 0
	if base.B2i32(eN == bS)|base.B2i32(bR == bS) != 0 {
		goto bw
	}
	bU = Z
bx:
	eQ = m.G1
	if eQ == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e0 = m.G1
	if e0 == 1 {
		g = s
		h = t
		i = F
		j = I
		k = 4
		goto a
	}
	bW = bV
	goto P
bq:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	eC = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = eB
	aM = eC
	bQ = eD
	goto br
bz:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	bV = 0
	goto l
bs:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bR = eK
	goto bt
bu:
	eM = m.G0
	Y = eM - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aM
	Z = Y + 12
	aN = Y
	goto bv
bw:
	bT = 1
	m.StepsLeft = b - 1
	eO = Fn190(m, bT, Z, aL)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == bT {
		goto bz
	}
	bU = eO
	goto bx
by:
	m.G0 = aN + 16
	bV = bU
	goto l
Q:
	aa = bW
	goto R
S:
	m.StepsLeft = b - 1
	e3 = Fn1151(m, 3, aa)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		g = aa
		h = t
		i = F
		j = I
		k = 5
		goto a
	}
	v = e3
	goto T
U:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	e6 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	bX = *(*int32)(unsafe.Add(a, uint32(e+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e6 - bX
	e7 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e7 - bX
	e8 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ab = aP
	ac = e8
	ad = c + 20
	goto V
W:
	m.StepsLeft = b - 1
	Fn3778(m, v, v, ad, ab, ac)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		g = v
		h = ab
		i = ac
		j = ad
		k = 6
		goto a
	}
	goto X
Y:
	aQ = e + 172
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.StepsLeft = b - 1
	Fn2629(m, bY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1451(m, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	bZ = aQ
	goto Z
aa:
	fd = m.G1
	if fd == 2 {
		goto bA
	}
	aR = v
bB:
	fk = m.G1
	fl = m.G1
	if fl == 2 {
		goto bC
	}
	b0 = 0
bD:
	if base.B2i32(fk == 0)|base.B2i32(b0 == 0) != 0 {
		goto bE
	}
bF:
	ft = m.G1
	if ft == 0 {
		goto bG
	}
bH:
	fE = m.G1
	if fE == 1 {
		g = v
		h = bZ
		i = ac
		j = ad
		k = 7
		goto a
	}
	goto ab
bA:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	aR = fj
	goto bB
bI:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + b1
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aR
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + b1
	goto bH
bC:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	b0 = fr
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn1149(m, aR, 6, 10)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bI
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bE, bF, bG, bH, bI, Y, bJ, bK, bL, D, Z, aa, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, aS, bU, bV, bW, bX, bY, c, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aT, aU, e int32
	var ab, q, ac, ad, ae, k, af, ag, ah, aV, ai, aj, ak, al, cg, ch int32
	var ci, cj, ck, cl, cm, E, cn, aW, co, cp, cq, F, G, am, cr, aX int32
	var cs, ct, r, cu, cv, aY, aZ, s, H, I, J, K, L, t, u, N int32
	var v, w, x, y, cw, cx, cy, O, g, cz, an, a0, a1, cA, a2, cB int32
	var a3, a4, a5, l, n, p, o, h, a6, ao, cC, cD, P, cE, Q, cF int32
	var cG, cH, R, S, cI, cJ, a7, cK, z, cL, a8, ap, a9, ba, bb, bc int32
	var aq, cM, bd, T, be, bf, bg, bh, cN, U, V, W, A, cO, bi, B int32
	var bj, ar, as, cP, bk, at, bl, au, av, aw, ax, ay, cQ, cR, cS, j int32
	var cT, bm, cU, cV, X, cW, bn, cX, cY, bo, bp, cZ, bq, br, c0, bs int32
	var bt, c1, bu, i, c2, bv, az, c3, c4, bw, c5, c6, bx, aA, by, bz int32
	var bA, aB, aC, c7, bB, c8, c9, bC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, da, db, dc, dd, de, df, d, dg, dh, di int32
	var C, dj, bD, dk, dl, dm, dn, do, dp, dq, aR, dr, ds, dt int32
	f = 0
	bE = m.G1
	if bE == 2 {
		goto h
	}
	D = l0
	Z = l1
	aa = l2
i:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto j
	}
	aS = 0
k:
	if base.B2i32(bM == 0)|base.B2i32(aS == 0) != 0 {
		goto l
	}
	bD = D
m:
	dk = m.G1
	if dk == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	D = bJ
	Z = bK
	aa = bL
	goto i
o:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = D
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aa
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	m.StepsLeft = b
	return 0
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aS = bT
	goto k
l:
	bU = m.G1
	if bU == 2 {
		goto p
	}
	aT = f
	aU = f
	e = D
	ab = f
	q = Z
	ac = f
	ad = f
	ae = f
	k = aa
	af = f
	ag = f
	ah = f
	aV = f
	ai = f
	aj = f
	ak = f
	al = f
q:
	cg = m.G1
	if cg == 2 {
		goto r
	}
	E = f
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	F = aT
	G = aU
	am = aV
u:
	cr = m.G1
	aX = 0
	if base.B2i32(cr == aX)|base.B2i32(E == aX) != 0 {
		goto v
	}
	r = F
w:
	cu = m.G1
	if cu == 0 {
		goto x
	}
	aZ = G
	s = ad
	H = ag
	I = ah
	J = ai
	K = aj
y:
	L = r
	t = aZ
	u = ab
	N = ac
	v = ae
	w = af
	x = ak
	y = al
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto z
	}
	O = L
	g = N
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	a3 = O
	a4 = t
	a5 = u
	l = w
	n = x
	p = y
C:
	o = a3
	h = a4
	a6 = a5
	ao = v
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto E
	}
	P = a6
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	R = P
	S = ao
H:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(E == 1) != 0 {
		goto I
	}
	z = R
J:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	ba = z
	bb = S
L:
	bc = ba
	aq = bb
M:
	cM = m.G1
	if cM == 0 {
		goto N
	}
	bf = o
	bg = h
	bh = bc
O:
	cN = m.G1
	if cN == 0 {
		goto d
	}
	U = bf
	V = bg
	W = bh
	A = aq
f:
	cO = m.G1
	if A != 0 {
		goto P
	}
	bi = 1
Q:
	if bi == 0 {
		L = U
		t = V
		u = W
		N = g
		v = A
		w = l
		x = n
		y = p
		goto c
	}
	B = U
	bj = V
	ar = W
	as = A
R:
	cP = m.G1
	if cP == 0 {
		goto S
	}
	at = B
	bl = bj
	au = ar
	av = as
	aw = l
	ax = n
	ay = p
T:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(E == 2) != 0 {
		goto U
	}
	j = at
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
X:
	cU = m.G1
	if cU == 0 {
		goto Y
	}
Z:
	cV = m.G1
	if cV == 0 {
		goto aa
	}
	bu = j
ab:
	i = bu
b:
	c2 = m.G1
	if c2 == 0 {
		goto ac
	}
d:
	c8 = m.G1
	if c8 == 0 {
		goto ad
	}
g:
	c9 = m.G1
	if c9 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dj = m.G1
	if dj == 1 {
		goto o
	}
	bD = C
	goto m
p:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 68
	bY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = cf
	aU = b1
	e = bZ
	ab = b2
	q = ce
	ac = b3
	ad = b4
	ae = b5
	k = b0
	af = cd
	ag = b9
	ah = ca
	aV = b6
	ai = b7
	aj = b8
	ak = cb
	al = cc
	goto q
e:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aQ
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aJ
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 68
	C = 0
	goto a
r:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto s
t:
	aW = e + 8
	co = *(*int32)(unsafe.Add(a, uint32(aW)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	F = cq
	G = cp
	am = aW
	goto u
v:
	m.StepsLeft = b - 1
	cs = m.T0[G].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aD = F
		aE = G
		aF = ab
		aG = ac
		aH = ad
		aI = ae
		aJ = af
		aK = ag
		aL = ah
		aM = ai
		aN = aj
		aO = ak
		aP = al
		aQ = 0
		goto e
	}
	r = cs
	goto w
x:
	cv = base.B2i32(r == -1)
	if r == -1 {
		goto af
	}
	aY = r
ag:
	aZ = cv
	s = aY
	H = e + 20
	I = e + 28
	J = e + 16
	K = e + 24
	goto y
af:
	aY = 0
	goto ag
z:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	O = cy
	g = cx
	goto A
B:
	if O != 0 {
		at = O
		bl = t
		au = u
		av = v
		aw = w
		ax = x
		ay = y
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(a0) <= uint32(an) {
		goto d
	}
	a1 = an * 12
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	a2 = e + 4
	cB = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = an
	a4 = a1 + cA
	a5 = a1
	l = cB
	n = a0
	p = a2
	goto C
E:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	P = base.B2i32(s != cD)
	goto F
G:
	if P != 0 {
		bc = P
		aq = ao
		goto M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cF = base.B2i32(g == Q)
	if g == Q {
		B = o
		bj = h
		ar = Q
		as = cF
		goto R
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	R = Q
	S = cH
	goto H
I:
	m.StepsLeft = b - 1
	cJ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, R)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cK = m.G1
	if cK == a7 {
		aD = o
		aE = h
		aF = R
		aG = g
		aH = s
		aI = S
		aJ = l
		aK = H
		aL = I
		aM = J
		aN = K
		aO = n
		aP = p
		aQ = a7
		goto e
	}
	z = cJ
	goto J
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = base.B2i32(l != a8)
	if l != a8 {
		U = o
		V = h
		W = z
		A = ap
		goto f
	}
	a9 = base.B2i32(z == 0)
	if z == 0 {
		U = o
		V = h
		W = a9
		A = ap
		goto f
	}
	ba = a9
	bb = ap
	goto L
N:
	bd = h + 12
	T = o + 1
	be = base.B2i32(n != T)
	if n != T {
		o = T
		h = bd
		a6 = be
		ao = aq
		goto D
	}
	bf = T
	bg = bd
	bh = be
	goto O
P:
	bi = cO
	goto Q
S:
	bk = B + 2
	switch bk {
	case 0:
		L = B
		t = bk
		u = ar
		N = g
		v = as
		w = l
		x = n
		y = p
		goto c
	case 1:
		goto d
	default:
		i = B
		goto b
	}
U:
	m.StepsLeft = b - 1
	cR = Fn3955(m, e, s, g)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aD = at
		aE = bl
		aF = au
		aG = g
		aH = s
		aI = av
		aJ = aw
		aK = H
		aL = I
		aM = J
		aN = K
		aO = ax
		aP = ay
		aQ = 2
		goto e
	}
	j = cR
	goto V
W:
	bm = j + 2
	switch bm {
	case 0:
		L = j
		t = bm
		u = au
		N = g
		v = av
		w = aw
		x = ax
		y = ay
		goto c
	case 1:
	default:
		goto Z
	}
	goto X
Y:
	if k != 0 {
		goto g
	}
	C = 0
	goto a
aa:
	X = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	switch cW {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	bs = 2
	bt = j<<(uint(bs)%32) + X
	c1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	bu = c1 - bs
	goto ab
aj:
	bq = 2
	br = j<<(uint(bq)%32) + X
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	i = c0 - bq
	goto b
ai:
	bo = 1
	bp = j<<(uint(bo)%32) + X
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(bo)
	i = cZ - 2
	goto b
ah:
	bn = j + X
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(cY)
	i = cX - 2
	goto b
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(e+28)))
	az = bv + i*12
	c3 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if k != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(az))) = -1
	bw = e + 12
	c5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c5 - 1
	c6 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if c6 == i {
		goto am
	}
an:
	C = 1
	goto a
ak:
	c4 = *(*int32)(unsafe.Add(a, uint32(az+8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	goto al
am:
	bx = i + 1
	aA = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if uint32(bx) < uint32(aA) {
		goto ao
	}
	by = bx
ap:
	bz = 12
	bA = i
	aB = bv + i*bz + bz
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = bA + 1
	if uint32(aA) <= uint32(aC) {
		goto ar
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c7 == -1 {
		bA = aC
		aB = aB + 12
		goto aq
	}
	bB = aC
as:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bB
	goto an
ao:
	by = aA
	goto ap
ar:
	bB = by
	goto as
ad:
	if k != 0 {
		goto g
	}
	C = 0
	goto a
ae:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	C = bC
	goto a
n:
	m.StepsLeft = b
	return bD
}
func Fn3990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var d, c, k, e, D, N, aw, ax, h, bm, bn, bo, bp, bq, br, bs int32
	var ac, bt, ay, ad, l, bu, bv, az, f, ae, O, bw, bx, by, P, aA int32
	var Q, bz, aB, aC, af, ag, bA, bB, bC, bD, E, bE, bF, aD, F, R int32
	var ah, bG, ai, p, aE, bH, aF, bI, aG, bJ, S, T, G, bK, U, aj int32
	var ak, n, q, aH, bL, aI, bM, al, bN, i, r, s, aJ, H, t, I int32
	var V, u, bO, aK, bP, bQ, J, bR, aL, v, am, w, aM, bS, aN, bT int32
	var aO, bU, W, A, bV, aP, aQ, an, X, aR, bW, aS, bX, aT, aU, x int32
	var o, ao, aV, bY, B, Y, Z, K, aa, bZ, ab, ap, aq, ar, as, b0 int32
	var aW, C, at, b1, b2, aX, b3, L, b4, aY, au, aZ, y, b5, a0, b6 int32
	var a1, av, b7, a2, a3, a4, a5, a6, a7, b8, b9, ca, cb, cc, cd, j int32
	var ce, cf, cg int32
	z = 0
	a8 = m.G1
	if a8 == 2 {
		goto u
	}
	d = l0
	c = l1
	k = l2
	e = l3
	D = z
	N = z
	aw = z
	ax = z
	h = z
v:
	bm = m.G1
	if bm == 2 {
		goto w
	}
	ac = z
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	ad = aw
	l = ax
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	E = ad
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	F = D
	R = N
	ah = E
D:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	aJ = R
	H = ah
	t = l
	I = h
F:
	V = F
	u = aJ
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	aK = 0
	if base.B2i32(bO == aK)|base.B2i32(ac == aK) != 0 {
		goto G
	}
	J = V
H:
	bR = m.G1
	if bR == 0 {
		goto I
	}
	ao = J
	aV = u
J:
	bY = m.G1
	if bY == 0 {
		y = ao
		goto b
	}
	B = ao
	Y = aV
	Z = H
	K = t
	aa = I
d:
	bZ = m.G1
	if bZ == 0 {
		goto K
	}
	ab = B
	ap = Y
	aq = Z
	ar = K
	as = aa
g:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	aW = ab
M:
	C = aW
	at = ar
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(ac == 1) != 0 {
		goto O
	}
	L = at
P:
	b4 = m.G1
	if b4 == 0 {
		goto Q
	}
	aZ = C
R:
	y = aZ
b:
	b5 = m.G1
	if b5 == 0 {
		goto S
	}
T:
	a0 = y
U:
	b6 = m.G1
	if b6 != 0 {
		goto V
	}
	a1 = c - d
W:
	av = a1
h:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bd
	c = bl
	k = be
	e = bf
	D = bg
	N = bh
	aw = bi
	ax = bj
	h = bk
	goto v
i:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = a7
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = a6
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 36
	m.StepsLeft = b
	return 0
w:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ac = bs
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = base.B2i32(ay == 3145728)
	l = ay
	goto z
A:
	if ad != 0 {
		a0 = D
		goto U
	}
	if k == 0 {
		goto Y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+68)))
	az = bv & 16777215
Z:
	if az == 0 {
		goto aa
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k+12)))
	E = base.B2i32(bD != 1)
	goto B
Y:
	az = 0
	goto Z
aa:
	f = c - d
	if l == 2097152 {
		av = f
		goto h
	}
	if f < 4 {
		ag = d
		goto e
	}
	ae = d & 3
	if ae == 0 {
		P = d
		goto j
	}
	O = d - ae + 4
	switch ae - 2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(O-3))))
	if 0 <= bw {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return f
e:
	switch c - ag - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1048576
	m.StepsLeft = b
	return f
j:
	aA = c - 3
	if uint32(aA) <= uint32(P) {
		ag = P
		goto e
	}
	Q = P
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = bz & -2139062144
	if aB != 0 {
		goto ae
	}
	af = Q + 4
	if uint32(af) < uint32(aA) {
		Q = af
		goto ad
	}
	ag = af
	goto e
l:
	by = int32(*(*int8)(unsafe.Add(a, uint32(O-1))))
	if 0 <= by {
		P = O
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return f
k:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(O-2))))
	if 0 <= bx {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return f
ae:
	if int32(uint32(base.I32_ctz(aB))>>3)+Q != 0 {
		goto af
	}
	aC = 1048576
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	m.StepsLeft = b
	return f
af:
	aC = 2097152
	goto ag
m:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(c-1))))
	if 0 <= bC {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return f
n:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(c-2))))
	if 0 <= bB {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return f
ab:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(c-3))))
	if 0 <= bA {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return f
C:
	if E != 0 {
		ab = D
		ap = N
		aq = E
		ar = l
		as = h
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	if bF&1 != 0 {
		ab = D
		ap = N
		aq = E
		ar = l
		as = h
		goto g
	}
	aD = c - d
	F = aD
	R = base.B2i32(aD < 4)
	ah = d
	goto D
E:
	if R != 0 {
		ak = R
		n = ah
		q = h
		goto o
	}
	ai = d & 3
	if ai != 0 {
		goto ah
	}
	S = d
ai:
	T = c - 3
	if uint32(T) <= uint32(S) {
		ak = T
		n = S
		q = h
		goto o
	}
	G = S
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	U = bK & -2139062144
	if U != 0 {
		goto ak
	}
	aj = G + 4
	if uint32(aj) < uint32(T) {
		G = aj
		goto aj
	}
	ak = T
	n = aj
	q = U
o:
	switch c - n - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto al
	default:
		B = F
		Y = ak
		Z = n
		K = l
		aa = q
		goto d
	}
a:
	if i == 0 {
		B = F
		Y = i
		Z = r
		K = l
		aa = s
		goto d
	}
	aJ = i
	H = c - 1
	t = c - 3
	I = c - 2
	goto F
ah:
	p = d - ai + 4
	switch ai - 2 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	aE = p - 3
	bH = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if bH < 0 {
		i = aE
		r = p
		s = h
		goto a
	}
am:
	aF = p - 2
	bI = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if bI < 0 {
		i = aF
		r = p
		s = h
		goto a
	}
an:
	aG = p - 1
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if bJ < 0 {
		i = aG
		r = p
		s = h
		goto a
	}
	S = p
	goto ai
ak:
	i = G + int32(uint32(base.I32_ctz(U))>>3)
	r = G
	s = U
	goto a
p:
	al = c - 1
	bN = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if 0 <= bN {
		B = F
		Y = al
		Z = n
		K = l
		aa = q
		goto d
	}
	i = al
	r = n
	s = q
	goto a
q:
	aI = c - 2
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if bM < 0 {
		i = aI
		r = n
		s = q
		goto a
	}
	goto p
al:
	aH = c - 3
	bL = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if bL < 0 {
		i = aH
		r = n
		s = q
		goto a
	}
	goto q
G:
	m.StepsLeft = b - 1
	bP = Fn637(m, u, c, k)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		a2 = V
		a3 = u
		a4 = H
		a5 = t
		a6 = I
		a7 = 0
		goto i
	}
	J = bP
	goto H
I:
	if J <= 0 {
		goto ao
	}
	v = J + u
	if v == c {
		y = v
		goto b
	}
	if c-v < 4 {
		X = v
		goto r
	}
	am = v & 3
	if am != 0 {
		goto ap
	}
	W = v
aq:
	if uint32(t) <= uint32(W) {
		X = W
		goto r
	}
	A = W
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = bV & -2139062144
	if aP != 0 {
		goto as
	}
	an = A + 4
	if uint32(an) < uint32(t) {
		A = an
		goto ar
	}
	X = an
r:
	switch c - X - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto at
	default:
		y = X
		goto b
	}
ao:
	if J == -1 {
		goto au
	}
	aL = 0
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	m.StepsLeft = b
	return u - d
au:
	aL = 3145728
	goto av
c:
	if o != 0 {
		V = x
		u = o
		goto f
	}
	ao = x
	aV = o
	goto J
ap:
	w = v - am + 4
	switch am - 2 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	aM = w - 3
	bS = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if bS < 0 {
		x = w
		o = aM
		goto c
	}
aw:
	aN = w - 2
	bT = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if bT < 0 {
		x = w
		o = aN
		goto c
	}
ax:
	aO = w - 1
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if bU < 0 {
		x = w
		o = aO
		goto c
	}
	W = w
	goto aq
as:
	aQ = A + int32(uint32(base.I32_ctz(aP))>>3)
	if aQ != 0 {
		V = A
		u = aQ
		goto f
	}
	y = A
	goto b
s:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aU = base.B2i32(0 <= aT)
	if 0 <= aT {
		y = aU
		goto b
	}
	x = aU
	o = H
	goto c
t:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	bX = base.B2i32(aS < 0)
	if aS < 0 {
		x = bX
		o = I
		goto c
	}
	goto s
at:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	bW = base.B2i32(aR < 0)
	if aR < 0 {
		x = bW
		o = t
		goto c
	}
	goto t
K:
	if K == 2097152 {
		av = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1048576
	m.StepsLeft = b
	return B
L:
	if uint32(c) <= uint32(d) {
		y = ab
		goto b
	}
	aW = d
	goto M
O:
	m.StepsLeft = b - 1
	b2 = Fn637(m, C, c, k)
	a = m.M
	b = m.StepsLeft
	aX = 1
	b3 = m.G1
	if b3 == aX {
		a2 = C
		a3 = ap
		a4 = aq
		a5 = at
		a6 = as
		a7 = aX
		goto i
	}
	L = b2
	goto P
Q:
	if L <= 0 {
		goto ay
	}
	au = C + L
	if uint32(au) < uint32(c) {
		C = au
		at = L
		goto N
	}
	aZ = au
	goto R
ay:
	if L == -1 {
		goto az
	}
	aY = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	m.StepsLeft = b
	return C - d
az:
	aY = 3145728
	goto aA
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	goto T
V:
	a1 = a0
	goto W
X:
	m.StepsLeft = b
	return av
}
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, cr, cs, ct, cu, cv, k, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, c, i, f, l, Y, N, bs, aJ, Z, bt, bu, aa, cI int32
	var cJ, cK, cL, cM, cN, cO, j, cP, cQ, bv, cR, bw, bx, at, aK, af int32
	var cS, by, aL, cT, bz, cU, cV, d, cW, cX, cY, bA, e, ai, cZ, bB int32
	var aM, bC, c0, c1, aN, au, av, c2, c3, bD, c4, aO, c5, n, bE, c6 int32
	var aP, bF, c7, c8, aw, aQ, bG, c9, da, aR, db, o, h, g, dc, dd int32
	var de, df, aS, ag, dg, dh, di, aT, dj, aU, dk, dl, dm, dn, do, bH int32
	var dp, dq, R, ax, dr, ds, dt, du, dv, dw, dx, aj, dy, aV, dz, aW int32
	var bI, bJ, bK, dA, dB, bL, dC, dD, dE, bM, dF, dG, dH, dI, dJ, dK int32
	var dL, ay, dM, dN, dO, dP, dQ, dR, bN, dS, dT, dU, dV, dW, dX, bO int32
	var dY, dZ, ak, al, d0, d1, d2, O, P, S, d3, bP, d4, d5, d6, bQ int32
	var T, d7, bR, ah, d8, bS, aX, bT, az, aA, aY, d9, bU, ea, eb, ec int32
	var bV, aB, ed, bW, aZ, bX, ee, ef, a0, eg, eh, ei, bY, aC, aD, aE int32
	var ej, ek, el, a1, em, en, bZ, b0, G, H, p, q, E, I, J, K int32
	var eo, a2, b1, ep, eq, a3, a4, b2, er, es, a5, b3, b4, b5, a6, a7 int32
	var a8, a9, am, an, ba, et, eu, ev, ew, bb, ex, ey, bc, aF, bd, be int32
	var ez, eA, eB, F, U, L, Q, ab, r, ac, ad, V, ae, eC, b6, b7 int32
	var b8, b9, ao, ap, aq, ar, eD, eE, eF, eG, bf, eH, eI, eJ, eK, eL int32
	var ca, eM, eN, W, aG, eO, eP, eQ, eR, eS, eT, eU, as, eV, bg, eW int32
	var bh, cb, cc, cd, eX, eY, ce, eZ, e0, e1, cf, e2, e3, e4, e5, e6 int32
	var e7, e8, aH, e9, fa, fb, fc, fd, fe, cg, ff, fg, fh, fi, fj, fk int32
	var aI, bi, bj, bk, bl, bm, bn, bo, bp, bq, fl, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, fm, fn, br, fo, fp, fq, s, t, u, v, w int32
	var x, y, z, A, B, C, fr, fs, ft, fu, fv, fw, D, fx, fy, fz int32
	_, _, _ = dE, eE, e1
	X = 0
	cr = m.G1
	if cr == 2 {
		goto v
	}
	c = l0
	i = l1
	f = l2
	l = l3
	Y = l4
	N = l5
	bs = X
	aJ = X
	Z = X
	bt = X
	bu = X
	aa = X
w:
	cI = m.G1
	if cI == 2 {
		goto x
	}
	j = X
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	at = bs
	aK = bt
	af = bu
A:
	cS = m.G1
	if at != 0 {
		goto B
	}
	by = 1
C:
	aL = 0
	cT = m.G1
	if base.B2i32(cT == aL)|base.B2i32(j == aL) != 0 {
		goto D
	}
	bz = aL
E:
	if bz != 0 {
		goto F
	}
	d = aK
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	e = at
	ai = aJ
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	au = Y
	av = ai
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
	aO = au
M:
	c5 = m.G1
	if c5 == 0 {
		G = i
		H = f
		p = aO
		q = N
		E = e
		I = av
		J = Z
		K = aa
		goto b
	}
	n = aO
	bE = av
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	o = bE
	h = Z
	g = aa
P:
	dc = m.G1
	if dc == 0 {
		goto Q
	}
	ag = N
R:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(j == 2) != 0 {
		goto S
	}
	aT = i
T:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(j == 3) != 0 {
		goto U
	}
V:
	dW = m.G1
	if dW == 0 {
		goto W
	}
	ak = aT
	al = f
X:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(j == 4) != 0 {
		goto Y
	}
Z:
	d2 = m.G1
	if d2 == 0 {
		aI = c
		bi = ak
		bj = al
		bk = n
		bl = ag
		bm = e
		bn = o
		bo = h
		bp = d
		bq = g
		goto l
	}
	O = ak
	P = al
	S = ag
aa:
	d3 = m.G1
	if n != 0 {
		goto ab
	}
	bP = 1
ac:
	if bP != 0 {
		goto ad
	}
	T = n
ae:
	d7 = m.G1
	if d7 == 0 {
		goto af
	}
	az = e
	aA = o
	aY = h
ag:
	d9 = m.G1
	if az != 0 {
		goto ah
	}
	bU = 1
ai:
	if bU != 0 {
		goto aj
	}
	aB = aA
ak:
	ed = m.G1
	if ed == 0 {
		goto al
	}
	aC = az
	aD = aB
	aE = aY
am:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(j == 7) != 0 {
		goto an
	}
	a1 = aC
ao:
	em = m.G1
	if em == 0 {
		goto ap
	}
	b0 = aD
aq:
	G = O
	H = P
	p = T
	q = S
	E = a1
	I = b0
	J = aE
	K = g
b:
	eo = m.G1
	if eo == 0 {
		goto ar
	}
	b3 = I
	b4 = J
as:
	b5 = G
	a6 = H
	a7 = p
	a8 = q
	a9 = E
	am = b3
	an = b4
	ba = K
at:
	et = m.G1
	if et == 0 {
		goto au
	}
	aF = c
	bd = b5
	be = d
av:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 8) != 0 {
		goto aw
	}
ax:
	eB = m.G1
	if eB == 0 {
		goto ay
	}
	F = aF
	U = bd
	L = a6
	Q = a7
	ab = a8
	r = a9
	ac = am
	ad = an
	V = be
	ae = ba
g:
	eC = m.G1
	if eC == 0 {
		goto az
	}
	aq = Q
	ar = V
aA:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 9) != 0 {
		goto aB
	}
aC:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(j == 10) != 0 {
		goto aD
	}
aE:
	fj = m.G1
	if fj == 0 {
		goto aF
	}
aG:
	aI = F
	bi = U
	bj = L
	bk = aq
	bl = ab
	bm = r
	bn = ac
	bo = ad
	bp = ar
	bq = ae
l:
	fl = m.G1
	if fl == 0 {
		goto aH
	}
	ch = aI
	ci = bi
	cj = bj
	ck = bk
	cl = bl
	cm = bm
	cn = bn
	co = bo
	cp = bp
	cq = bq
aI:
	fm = m.G1
	if fm == 0 {
		goto aJ
	}
	br = ch
aK:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 11) != 0 {
		goto aL
	}
aM:
	fq = m.G1
	if fq == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 48
	cv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+44))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = cw
	i = cH
	f = cx
	l = cy
	Y = cz
	N = cA
	bs = cB
	aJ = cC
	Z = cD
	bt = cE
	bu = cF
	aa = cG
	goto w
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = C
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = B
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 48
	m.StepsLeft = b
	return 0
x:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	j = cO
	goto y
z:
	cQ = m.G0
	bv = cQ - 16
	m.G0 = bv
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = 127
	bx = int32(uint32(cR)>>22) & bw
	at = base.B2i32(bx != bw)
	aK = bx
	af = bv
	goto A
B:
	by = cS
	goto C
D:
	bz = by
	goto E
F:
	m.StepsLeft = b - 1
	cU = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		s = c
		t = i
		u = f
		v = Y
		w = N
		x = at
		y = aJ
		z = Z
		A = aK
		B = aa
		C = 0
		goto a
	}
	d = cU
	goto G
H:
	cX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if cX != 0 {
		goto aO
	}
	bA = 1048576
aP:
	e = bA
	ai = base.B2i32(l != d)
	goto I
aO:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = cY & 3145728
	goto aP
J:
	if ai != 0 {
		n = Y
		bE = ai
		goto N
	}
	if Y != 0 {
		G = i
		H = f
		p = Y
		q = N
		E = e
		I = ai
		J = Z
		K = aa
		goto b
	}
	bB = base.B2i32(e == 0)
	if e == 0 {
		G = i
		H = f
		p = Y
		q = N
		E = e
		I = bB
		J = Z
		K = aa
		goto b
	}
	aM = 0
	if l < aM {
		aN = aM
		goto m
	}
	bC = l & 16777215
	c0 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c0 <= bC {
		aN = aM
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bC*12)+uint32(_consts[13])))
	aN = c1
m:
	au = aN
	av = bB
	goto K
L:
	m.StepsLeft = b - 1
	c3 = Fn3992(m, i, f, au)
	a = m.M
	b = m.StepsLeft
	bD = 1
	c4 = m.G1
	if c4 == bD {
		s = c
		t = i
		u = f
		v = au
		w = N
		x = e
		y = av
		z = Z
		A = d
		B = aa
		C = bD
		goto a
	}
	aO = c3
	goto M
O:
	aP = 0
	if d < aP {
		aw = aP
		goto n
	}
	bF = d & 16777215
	c7 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c7 <= bF {
		aw = aP
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bF*12)+uint32(_consts[13])))
	aw = c8
n:
	aQ = 0
	if l < aQ {
		aR = aQ
		goto o
	}
	bG = l & 16777215
	c9 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c9 <= bG {
		aR = aQ
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(bG*12)+uint32(_consts[13])))
	aR = da
o:
	db = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	o = aw
	h = aR
	g = base.B2i32(db != 1)
	goto P
Q:
	if g != 0 {
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o+71))))
	if dd&1 != 0 {
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if de != 1 {
		goto h
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h+71))))
	if df&1 == 0 {
		O = i
		P = f
		S = N
		goto aa
	}
h:
	if f == 0 {
		aI = c
		bi = i
		bj = f
		bk = n
		bl = N
		bm = e
		bn = o
		bo = h
		bp = d
		bq = g
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aS != 0 {
		b5 = i
		a6 = f
		a7 = n
		a8 = aS
		a9 = e
		am = o
		an = h
		ba = g
		goto at
	}
	ag = aS
	goto R
S:
	m.StepsLeft = b - 1
	dh = Fn4020(m, c, i, f)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		s = c
		t = i
		u = f
		v = n
		w = ag
		x = e
		y = o
		z = h
		A = d
		B = g
		C = 2
		goto a
	}
	aT = dh
	goto T
U:
	aU = 0
	dk = m.G1
	if dk == 2 {
		goto aQ
	}
	R = c
	ax = l
aR:
	dr = m.G1
	if dr == 2 {
		goto aS
	}
	aj = aU
aT:
	dy = m.G1
	if dy != 0 {
		goto aU
	}
	aV = base.B2i32(R == 0)
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
	bJ = aV
	bK = aU
aX:
	dA = m.G1
	if dA == 0 {
		goto aY
	}
aZ:
	dB = m.G1
	bL = 0
	if base.B2i32(dB == bL)|base.B2i32(aj == bL) != 0 {
		goto a0
	}
i:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aj == 1) != 0 {
		goto a1
	}
a2:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aj == 2) != 0 {
		goto a3
	}
a4:
	dI = m.G1
	if dI == 0 {
		goto p
	}
c:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(aj == 3) != 0 {
		goto a5
	}
a6:
	dL = m.G1
	if dL == 0 {
		goto a7
	}
p:
	dV = m.G1
	if dV == 1 {
		s = c
		t = aT
		u = f
		v = n
		w = ag
		x = e
		y = o
		z = h
		A = d
		B = g
		C = 3
		goto a
	}
	goto V
aQ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	dq = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	R = dp
	ax = dq
	goto aR
d:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ay
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = R
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = ax
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	goto p
aS:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aj = dx
	goto aT
aU:
	aV = aU
	goto aV
aW:
	if aV != 0 {
		goto c
	}
	if R&3 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	bI = aW & 31
	if bI == 27 {
		goto c
	}
	if aW&2048 != 0 {
		goto c
	}
	bJ = aW
	bK = base.B2i32(bI != 5)
	goto aX
aY:
	if bK != 0 {
		goto i
	}
	if bJ&49152 == 0 {
		goto i
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4019(m, R)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		ay = 0
		goto d
	}
	goto i
a1:
	m.StepsLeft = b - 1
	dE = Fn620(m, ax)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dF = m.G1
	if dF == bM {
		ay = bM
		goto d
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn625(m, R, ax)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		ay = 2
		goto d
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1119(m, R)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		ay = 3
		goto d
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n | dX&-3145729
	bO = 12
	dY = *(*int32)(unsafe.Add(a, uint32(h+bO)))
	dZ = *(*int32)(unsafe.Add(a, uint32(o+bO)))
	ak = dZ
	al = dY
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4056(m, c, ak, al)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		s = c
		t = ak
		u = al
		v = n
		w = ag
		x = e
		y = o
		z = h
		A = d
		B = g
		C = 4
		goto a
	}
	goto Z
ab:
	bP = d3
	goto ac
ad:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 5) != 0 {
		goto a8
	}
	bQ = n
a9:
	T = bQ
	goto ae
a8:
	m.StepsLeft = b - 1
	d5 = Fn3992(m, O, P, h)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		s = c
		t = O
		u = P
		v = n
		w = S
		x = e
		y = o
		z = h
		A = d
		B = g
		C = 5
		goto a
	}
	bQ = d5
	goto a9
af:
	if e != 0 {
		G = O
		H = P
		p = T
		q = S
		E = e
		I = o
		J = h
		K = g
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = int32(uint32(bR)>>22) & 127
	d8 = base.B2i32(ah == 0)
	if ah == 0 {
		aX = d8
		goto q
	}
	bS = base.B2i32(T != 1048576)
	if T != 1048576 {
		aX = bS
		goto q
	}
	G = O
	H = P
	p = 1048576
	q = S
	E = 0
	I = ah
	J = bS
	K = g
	goto b
q:
	bT = bR & 3145728
	if bT != 0 {
		G = O
		H = P
		p = T
		q = S
		E = bT
		I = ah
		J = aX
		K = g
		goto b
	}
	az = base.B2i32(ah != 127)
	aA = ah
	aY = aX
	goto ag
ah:
	bU = d9
	goto ai
aj:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(j == 6) != 0 {
		goto ba
	}
	bV = aA
bb:
	aB = bV
	goto ak
ba:
	m.StepsLeft = b - 1
	eb = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		s = c
		t = O
		u = P
		v = T
		w = S
		x = az
		y = aA
		z = aY
		A = d
		B = g
		C = 6
		goto a
	}
	bV = eb
	goto bb
al:
	bW = c + 12
	aZ = 0
	if aB < aZ {
		a0 = aZ
		goto r
	}
	bX = aB & 16777215
	ee = *(*int32)(unsafe.Add(a, _consts[12]))
	if ee <= bX {
		a0 = aZ
		goto r
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bX*12)+uint32(_consts[13])))
	a0 = ef
r:
	eg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eh&32 != 0 {
		goto bc
	}
	bY = bW
bd:
	aC = bY
	aD = a0
	aE = eg
	goto am
bc:
	ei = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = ei
	goto bd
an:
	m.StepsLeft = b - 1
	ek = Fn3992(m, aC, aE, aD)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		s = c
		t = O
		u = P
		v = T
		w = S
		x = aC
		y = aD
		z = aE
		A = d
		B = g
		C = 7
		goto a
	}
	a1 = ek
	goto ao
ap:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = en&-3145729 | a1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	b0 = bZ
	goto aq
ar:
	if q != 0 {
		goto be
	}
bf:
	if l == d {
		F = c
		U = G
		L = H
		Q = p
		ab = q
		r = E
		ac = I
		ad = J
		V = d
		ae = K
		goto g
	}
	if E == 1048576 {
		F = c
		U = G
		L = H
		Q = p
		ab = q
		r = E
		ac = I
		ad = J
		V = d
		ae = K
		goto g
	}
	if p == 1048576 {
		F = c
		U = G
		L = H
		Q = p
		ab = q
		r = E
		ac = I
		ad = J
		V = d
		ae = K
		goto g
	}
	a2 = 0
	if d < a2 {
		a3 = a2
		goto s
	}
	b1 = d & 16777215
	ep = *(*int32)(unsafe.Add(a, _consts[12]))
	if ep <= b1 {
		a3 = a2
		goto s
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b1*12)+uint32(_consts[13])))
	a3 = eq
s:
	a4 = 0
	if l < a4 {
		a5 = a4
		goto t
	}
	b2 = l & 16777215
	er = *(*int32)(unsafe.Add(a, _consts[12]))
	if er <= b2 {
		a5 = a4
		goto t
	}
	es = *(*int32)(unsafe.Add(a, uint32(b2*12)+uint32(_consts[13])))
	a5 = es
t:
	b3 = a3
	b4 = a5
	goto as
be:
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto bf
au:
	eu = *(*int32)(unsafe.Add(a, _consts[55]))
	ev = *(*int32)(unsafe.Add(a, _consts[54]))
	if ev == am {
		goto bg
	}
	ew = *(*int32)(unsafe.Add(a, uint32(am+4)))
	bb = ew
bh:
	ex = *(*int32)(unsafe.Add(a, _consts[54]))
	if ex == an {
		goto bi
	}
	ey = *(*int32)(unsafe.Add(a, uint32(an+4)))
	bc = ey
bj:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(af))) = bb
	aF = eu
	bd = bc
	be = bb
	goto av
bg:
	bb = 16907015
	goto bh
bi:
	bc = 16907015
	goto bj
aw:
	m.StepsLeft = b - 1
	Fn1016(m, aF, 16801837, af)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		s = aF
		t = bd
		u = a6
		v = a7
		w = a8
		x = a9
		y = am
		z = an
		A = be
		B = ba
		C = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if r == 0 {
		goto bk
	}
	if r != 2097152 {
		goto bl
	}
	if (Q^int32(uint32(Q)>>1))&1048576 != 0 {
		goto bm
	}
	b7 = Q
bn:
	ao = b7
	ap = V
j:
	if L < 0 {
		ch = F
		ci = U
		cj = L
		ck = ao
		cl = ab
		cm = r
		cn = ac
		co = ad
		cp = ap
		cq = ae
		goto aI
	}
	aq = ao
	ar = ap
	goto aA
bk:
	ao = r
	ap = V
	goto j
bo:
	b8 = 0
	if L <= b8 {
		goto bp
	}
	b9 = b8
bq:
	ao = b9
	ap = V
	goto j
bl:
	if r != 1048576 {
		goto bo
	}
	if Q == 1048576 {
		goto br
	}
	b6 = l
bs:
	ao = Q
	ap = b6
	goto j
br:
	b6 = V
	goto bs
bm:
	b7 = 2097152
	goto bn
bp:
	b9 = r
	goto bq
aB:
	m.StepsLeft = b - 1
	eE = Fn4018(m, F, U, L, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		s = F
		t = U
		u = L
		v = aq
		w = ab
		x = r
		y = ac
		z = ad
		A = ar
		B = ae
		C = 9
		goto a
	}
	goto aC
aD:
	bf = 0
	eH = m.G1
	if eH == 2 {
		goto bt
	}
	W = F
	aG = ar
bu:
	eO = m.G1
	if eO == 2 {
		goto bv
	}
	as = bf
bw:
	eV = m.G1
	if eV != 0 {
		goto bx
	}
	bg = base.B2i32(W == 0)
by:
	eW = m.G1
	if eW == 0 {
		goto bz
	}
	cc = bg
	cd = bf
bA:
	eX = m.G1
	if eX == 0 {
		goto bB
	}
bC:
	eY = m.G1
	ce = 0
	if base.B2i32(eY == ce)|base.B2i32(as == ce) != 0 {
		goto bD
	}
k:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(as == 1) != 0 {
		goto bE
	}
bF:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(as == 2) != 0 {
		goto bG
	}
bH:
	e5 = m.G1
	if e5 == 0 {
		goto u
	}
e:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(as == 3) != 0 {
		goto bI
	}
bJ:
	e8 = m.G1
	if e8 == 0 {
		goto bK
	}
u:
	fi = m.G1
	if fi == 1 {
		s = F
		t = U
		u = L
		v = aq
		w = ab
		x = r
		y = ac
		z = ad
		A = ar
		B = ae
		C = 10
		goto a
	}
	goto aE
bt:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ca)))
	eN = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	W = eM
	aG = eN
	goto bu
f:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = aH
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = W
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = aG
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	goto u
bv:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	as = eU
	goto bw
bx:
	bg = bf
	goto by
bz:
	if bg != 0 {
		goto e
	}
	if W&3 != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	cb = bh & 31
	if cb == 27 {
		goto e
	}
	if bh&2048 != 0 {
		goto e
	}
	cc = bh
	cd = base.B2i32(cb != 5)
	goto bA
bB:
	if cd != 0 {
		goto k
	}
	if cc&49152 == 0 {
		goto k
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4019(m, W)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		aH = 0
		goto f
	}
	goto k
bE:
	m.StepsLeft = b - 1
	e1 = Fn620(m, aG)
	a = m.M
	b = m.StepsLeft
	cf = 1
	e2 = m.G1
	if e2 == cf {
		aH = cf
		goto f
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn625(m, W, aG)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aH = 2
		goto f
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1119(m, W)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		aH = 3
		goto f
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	fk = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aq | fk&-3145729
	goto aG
aH:
	m.G0 = af + 16
	m.StepsLeft = b
	return aI
aJ:
	fn = *(*int32)(unsafe.Add(a, _consts[2]))
	br = fn
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1016(m, br, 16903506, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		s = br
		t = ci
		u = cj
		v = ck
		w = cl
		x = cm
		y = cn
		z = co
		A = cp
		B = cq
		C = 11
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bJ, bK, bL, bM, bN, v, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, b, Q, Z, a0, A, J, ay, B, a1, g, h, bZ, b0, b1 int32
	var b2, b3, b4, b5, i, b6, b7, a2, aa, U, b8, b9, a3, ca, cb, a4 int32
	var e, cc, a5, ab, d, cd, a6, az, ce, aA, cf, cg, ch, ci, cj, aB int32
	var ck, cl, cm, x, a7, a8, cn, co, cp, cq, cr, cs, ct, aC, cu, cv int32
	var cw, a9, cx, aD, aE, cy, ba, cz, cA, C, cB, cC, cD, cE, bb, cF int32
	var cG, bc, bd, cH, cI, cJ, cK, cL, cM, aF, cN, cO, cP, ac, be, cQ int32
	var ad, cR, cS, cT, R, bf, cU, ae, cV, cW, cX, cY, bg, f, cZ, bh int32
	var af, V, S, c0, bi, c1, aG, c2, c3, c4, c5, c6, c7, c8, D, c9 int32
	var da, db, dc, dd, de, df, ag, dg, aH, bj, bk, dh, di, bl, dj, dk int32
	var bm, dl, dm, dn, aI, do, dp, dq, dr, ds, bn, dt, du, dv, dw, dx int32
	var dy, dz, j, dA, dB, dC, bo, dD, dE, ah, aJ, W, X, dF, bp, bq int32
	var ai, aj, dG, br, dH, dI, dJ, bs, ak, dK, aK, bt, dL, dM, aL, bu int32
	var dN, bv, bw, aM, al, dO, dP, dQ, dR, bx, E, K, F, G, dS, by int32
	var bz, am, an, ao, dT, bA, dU, dV, dW, bB, ap, dX, bC, bD, aN, bE int32
	var dY, dZ, aO, aq, bF, bG, L, ar, y, H, N, O, d0, as, d1, d2 int32
	var d3, aP, d4, bH, P, aQ, d5, I, d6, d7, d8, T, d9, ea, eb, at int32
	var ec, ed, ee, ef, au, eg, eh, bI, ei, Y, av, aR, aS, aT, aw, aU int32
	var aV, ej, ek, ax, el, em, en, aW, aX, aY, aZ, eo, ep, k, l, n int32
	var o, p, q, r, s, t, u, eq, er, es, et, eu, ev, w, ew, ex int32
	var ey int32
	z = 0
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	b = l0
	Q = l1
	Z = l2
	a0 = z
	A = z
	J = z
	ay = z
	B = z
	a1 = z
	g = z
	h = z
p:
	bZ = m.G1
	if bZ == 2 {
		goto q
	}
	i = z
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	aa = a0
	U = a1
t:
	b8 = m.G1
	if b8|aa != 0 {
		goto u
	}
	e = Q >> 1
v:
	cc = m.G1
	if cc == 0 {
		goto w
	}
	ab = aa
	d = ay
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	az = ab
z:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	ad = az
B:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	R = ad
D:
	bf = 1
	cU = m.G1
	if cU != 0 {
		goto E
	}
	ae = base.B2i32(R&bf == 0)
F:
	cV = m.G1
	if ae|cV == 0 {
		f = R >> (uint(bf) % 32)
		goto G
	}
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
	bg = B
I:
	f = bg
G:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	af = R
	V = A
	S = ae
K:
	c0 = m.G1
	if V != 0 {
		goto L
	}
	bi = 1
M:
	if bi == 0 {
		E = af
		K = V
		F = g
		G = h
		goto c
	}
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	ah = af
	aJ = V
	W = g
	X = h
Q:
	dF = m.G1
	if dF == 0 {
		goto R
	}
	ai = ah
	aj = aJ
S:
	dG = m.G1
	if aj != 0 {
		goto T
	}
	br = 1
U:
	if br != 0 {
		goto V
	}
	ak = ai
W:
	dK = m.G1
	if dK == 0 {
		goto X
	}
	bv = ak
	bw = aj
Y:
	aM = bv
	al = bw
Z:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	bx = aM
ad:
	E = bx
	K = al
	F = W
	G = X
c:
	dS = m.G1
	if dS == 0 {
		goto ae
	}
	am = E
	an = K
	ao = S
af:
	dT = m.G1
	if an != 0 {
		goto ag
	}
	bA = 1
ah:
	if bA != 0 {
		goto ai
	}
	ap = am
aj:
	dX = m.G1
	if dX == 0 {
		goto ak
	}
	L = e
	ar = ap
	y = an
	H = ao
	N = F
	O = G
al:
	d0 = m.G1
	if d0 == 0 {
		goto am
	}
	as = ar
an:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
	aP = L
ap:
	d4 = m.G1
	if d4 == 0 {
		goto aq
	}
	P = aP
	aQ = as
ar:
	d5 = m.G1
	if d5 != 0 {
		goto as
	}
	I = H + d
at:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
	T = aQ
av:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 10) != 0 {
		goto aw
	}
	at = H
ax:
	ec = m.G1
	if ec == 0 {
		goto ay
	}
az:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 11) != 0 {
		goto aA
	}
	au = P
aB:
	eg = m.G1
	if eg == 0 {
		goto aC
	}
	Y = au
	av = T
	aR = y
	aS = at
	aT = I
	aw = f
	aU = N
	aV = O
j:
	ej = m.G1
	if ej == 0 {
		goto aD
	}
	ax = b
aE:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 12) != 0 {
		goto aF
	}
aG:
	en = m.G1
	if en == 0 {
		goto aH
	}
	aW = ax
	aX = Y
	aY = av
	aZ = aw
k:
	eo = m.G1
	if eo == 0 {
		goto aI
	}
b:
	ep = m.G1
	if ep == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 44
	bN = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+40))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = bO
	Q = bY
	Z = bP
	a0 = bQ
	A = bR
	J = bS
	ay = bT
	B = bU
	a1 = bV
	g = bW
	h = bX
	goto p
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = u
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = t
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 44
	m.StepsLeft = c
	return 0
q:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	i = b5
	goto r
s:
	b7 = m.G0
	a2 = b7 - 16
	m.G0 = a2
	aa = base.B2i32(Q&1 == 0)
	U = a2
	goto t
u:
	b9 = m.G1
	a3 = 0
	if base.B2i32(b9 == a3)|base.B2i32(i == a3) != 0 {
		goto aK
	}
	a4 = Q
aL:
	e = a4
	goto v
aK:
	m.StepsLeft = c - 1
	ca = Fn2657(m, Q)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		k = b
		l = Q
		n = aa
		o = A
		p = J
		q = ay
		r = B
		s = g
		t = h
		u = 0
		goto a
	}
	a4 = ca
	goto aL
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ab = base.B2i32(e < 0-a5)
	d = a5
	goto x
y:
	if ab != 0 {
		Y = e
		av = ab
		aR = A
		aS = J
		aT = d
		aw = B
		aU = g
		aV = h
		goto j
	}
	a6 = base.B2i32(d <= e)
	if d <= e {
		Y = e
		av = a6
		aR = A
		aS = J
		aT = d
		aw = B
		aU = g
		aV = h
		goto j
	}
	az = a6
	goto z
A:
	aA = 0
	cf = m.G1
	if cf == 2 {
		goto aM
	}
	x = Z
	a7 = aA
	a8 = aA
aN:
	cn = m.G1
	if cn == 2 {
		goto aO
	}
	aC = aA
aP:
	cu = m.G1
	if cu == 0 {
		goto aQ
	}
	aD = a7
	aE = a8
aR:
	cy = m.G1
	ba = 0
	if base.B2i32(cy == ba)|base.B2i32(aC == ba) != 0 {
		goto aS
	}
	C = aD
aT:
	cB = m.G1
	if cB == 0 {
		goto aU
	}
aV:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(aC == 1) != 0 {
		goto aW
	}
aX:
	cG = m.G1
	if cG == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = 1
	cQ = m.G1
	if cQ == be {
		k = b
		l = e
		n = az
		o = A
		p = J
		q = d
		r = B
		s = g
		t = h
		u = be
		goto a
	}
	ad = ac
	goto B
aM:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aB)))
	cl = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	x = ck
	a7 = cm
	a8 = cl
	goto aN
l:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = bd
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = x
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	ac = 0
	goto e
aO:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aC = ct
	goto aP
aQ:
	if x&1 != 0 {
		goto aZ
	}
	if x == 0 {
		goto f
	}
	if x&2 != 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if cv&31 != 10 {
		goto f
	}
	ac = x
	goto e
aZ:
	ac = x
	goto e
f:
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = cw + 8
	cx = *(*int32)(unsafe.Add(a, uint32(a9)))
	aD = a9
	aE = cx
	goto aR
aS:
	m.StepsLeft = c - 1
	cz = Fn2843(m, x, 16811085, 3233, -1)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		bc = aD
		bd = 0
		goto l
	}
	C = cz
	goto aT
aU:
	if C&1 == 0 {
		goto a0
	}
a1:
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cD+8))) = aE
	ac = C
	goto e
g:
	goto aV
a0:
	if C == 0 {
		goto g
	}
	if C&2 != 0 {
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	if cC&31 != 10 {
		goto g
	}
	goto a1
aW:
	m.StepsLeft = c - 1
	Fn2844(m, x, 16811085, 16784433, C)
	a = m.M
	c = m.StepsLeft
	bb = 1
	cF = m.G1
	if cF == bb {
		bc = C
		bd = bb
		goto l
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = c - 1
	cS = Fn2708(m, ad, 511)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		k = b
		l = e
		n = ad
		o = A
		p = J
		q = d
		r = B
		s = g
		t = h
		u = 2
		goto a
	}
	R = cS
	goto D
E:
	ae = J
	goto F
H:
	m.StepsLeft = c - 1
	cX = Fn2657(m, R)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = b
		l = e
		n = R
		o = A
		p = ae
		q = d
		r = B
		s = g
		t = h
		u = 3
		goto a
	}
	bg = cX
	goto I
J:
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	af = bh
	V = base.B2i32(bh&1074321408 == 0)
	S = e >> 31
	goto K
L:
	bi = c0
	goto M
N:
	aG = 0
	c2 = m.G1
	if c2 == 2 {
		goto a2
	}
	D = b
a3:
	c9 = m.G1
	if c9 == 2 {
		goto a4
	}
	ag = aG
a5:
	dg = m.G1
	if dg == 0 {
		goto a6
	}
	bj = aG
	bk = aG
a7:
	dh = m.G1
	if dh == 0 {
		goto a8
	}
a9:
	di = m.G1
	bl = 0
	if base.B2i32(di == bl)|base.B2i32(ag == bl) != 0 {
		goto ba
	}
d:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ag == 1) != 0 {
		goto bb
	}
bc:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(ag == 2) != 0 {
		goto bd
	}
h:
	dy = m.G1
	if dy == 1 {
		k = b
		l = e
		n = af
		o = V
		p = S
		q = d
		r = f
		s = g
		t = h
		u = 4
		goto a
	}
	goto O
a2:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	D = c8
	goto a3
i:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aI
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bn
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = D
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + bn
	goto h
a4:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ag = df
	goto a5
a6:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH&575488 == 0 {
		goto h
	}
	bj = aH
	bk = base.B2i32(aH&49152 == 0)
	goto a7
a8:
	if bk != 0 {
		goto d
	}
	if D == 0 {
		goto d
	}
	if D&3 != 0 {
		goto d
	}
	if bj&31 != 5 {
		goto d
	}
	goto a9
ba:
	m.StepsLeft = c - 1
	Fn4072(m, D)
	a = m.M
	c = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aI = 0
		goto i
	}
	goto d
bb:
	m.StepsLeft = c - 1
	Fn4057(m, D)
	a = m.M
	c = m.StepsLeft
	bm = 1
	dl = m.G1
	if dl == bm {
		aI = bm
		goto i
	}
	goto bc
bd:
	m.StepsLeft = c - 1
	Fn4073(m, D)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		aI = 2
		goto i
	}
	goto h
P:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	dA = base.B2i32(j&8192 == 0)
	if j&8192 == 0 {
		E = j
		K = dA
		F = g
		G = h
		goto c
	}
	dB = base.B2i32(j&1073745920 == 0)
	if j&1073745920 == 0 {
		E = j
		K = dB
		F = g
		G = h
		goto c
	}
	dC = base.B2i32(b == 0)
	if b == 0 {
		E = j
		K = dC
		F = g
		G = h
		goto c
	}
	bo = b & 3
	if bo != 0 {
		E = j
		K = bo
		F = g
		G = h
		goto c
	}
	dD = base.B2i32(j&31 == 27)
	if j&31 == 27 {
		E = j
		K = dD
		F = g
		G = h
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ah = j
	aJ = 1
	W = dE
	X = base.B2i32(uint32(j&532676608) < 12582912)
	goto Q
R:
	if X != 0 {
		aM = ah
		al = aJ
		goto Z
	}
	bp = 127
	bq = int32(uint32(ah)>>22) & bp
	ai = bq
	aj = base.B2i32(bq != bp)
	goto S
T:
	br = dG
	goto U
V:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(i == 5) != 0 {
		goto be
	}
	bs = ai
bf:
	ak = bs
	goto W
be:
	m.StepsLeft = c - 1
	dI = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		k = b
		l = e
		n = ai
		o = aj
		p = S
		q = d
		r = f
		s = W
		t = X
		u = 5
		goto a
	}
	bs = dI
	goto bf
X:
	aK = 0
	if ak < aK {
		aL = aK
		goto m
	}
	bt = ak & 16777215
	dL = *(*int32)(unsafe.Add(a, _consts[12]))
	if dL <= bt {
		aL = aK
		goto m
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bt*12)+uint32(_consts[13])))
	aL = dM
m:
	bu = aL + 12
	dN = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = bu
	bw = dN
	goto Y
aa:
	m.StepsLeft = c - 1
	Fn3975(m, b, W, 0, al)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		k = b
		l = e
		n = aM
		o = al
		p = S
		q = d
		r = f
		s = W
		t = X
		u = 6
		goto a
	}
	goto ab
ac:
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = dR
	goto ad
ae:
	by = 127
	bz = int32(uint32(E)>>22) & by
	am = bz
	an = base.B2i32(bz != by)
	ao = S & d
	goto af
ag:
	bA = dT
	goto ah
ai:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(i == 7) != 0 {
		goto bg
	}
	bB = am
bh:
	ap = bB
	goto aj
bg:
	m.StepsLeft = c - 1
	dV = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		k = b
		l = e
		n = am
		o = an
		p = ao
		q = d
		r = f
		s = F
		t = G
		u = 7
		goto a
	}
	bB = dV
	goto bh
ak:
	bC = e + ao
	bD = b + 12
	aN = 0
	if ap < aN {
		aO = aN
		goto n
	}
	bE = ap & 16777215
	dY = *(*int32)(unsafe.Add(a, _consts[12]))
	if dY <= bE {
		aO = aN
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bE*12)+uint32(_consts[13])))
	aO = dZ
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq&8192 != 0 {
		bF = aq & 3145728
		bG = *(*int32)(unsafe.Add(a, uint32(bD)))
		L = bG + bC
		ar = aq
		y = aO
		H = bG
		N = bF
		O = base.B2i32(bF == 2097152)
		goto al
	}
	aW = b
	aX = bC + bD
	aY = aq
	aZ = f
	goto k
am:
	if O != 0 {
		P = L
		aQ = ar
		goto ar
	}
	if N != 1048576 {
		aW = b
		aX = L
		aY = ar
		aZ = f
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(f)
	if f&128 == 0 {
		goto b
	}
	as = H + d
	goto an
ao:
	m.StepsLeft = c - 1
	d2 = Fn637(m, L, as, y)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		k = b
		l = L
		n = as
		o = y
		p = H
		q = d
		r = f
		s = N
		t = O
		u = 8
		goto a
	}
	aP = d2
	goto ap
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(aP <= 0) {
		*(*int32)(unsafe.Add(a, uint32(b))) = bH&-3145729 | 2097152
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bH | 3145728
	goto b
as:
	I = d
	goto at
au:
	m.StepsLeft = c - 1
	d7 = Fn3536(m, y, H, P, I)
	a = m.M
	c = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = b
		l = P
		n = aQ
		o = y
		p = H
		q = I
		r = f
		s = N
		t = O
		u = 9
		goto a
	}
	T = d7
	goto av
aw:
	m.StepsLeft = c - 1
	ea = Fn637(m, T, I, y)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		k = b
		l = P
		n = T
		o = y
		p = H
		q = I
		r = f
		s = N
		t = O
		u = 10
		goto a
	}
	at = ea
	goto ax
ay:
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(f)
	goto az
aA:
	m.StepsLeft = c - 1
	ee = Fn637(m, T, I, y)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		k = b
		l = P
		n = T
		o = y
		p = at
		q = I
		r = f
		s = N
		t = O
		u = 11
		goto a
	}
	au = ee
	goto aB
aC:
	if au <= 0 {
		goto bi
	}
	if f&128 != 0 {
		goto bj
	}
	bI = 0
bk:
	if bI != 0 {
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ei & -3145729
	goto b
bi:
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eh | 3145728
	goto b
bj:
	bI = base.B2i32(au == at)
	goto bk
aD:
	*(*int32)(unsafe.Add(a, uint32(U))) = Y
	ek = *(*int32)(unsafe.Add(a, _consts[56]))
	ax = ek
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn1016(m, ax, 16830992, U)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == 1 {
		k = ax
		l = Y
		n = av
		o = aR
		p = aS
		q = aT
		r = aw
		s = aU
		t = aV
		u = 12
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY & -3145729
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(aZ)
	goto b
aJ:
	m.G0 = U + 16
	m.StepsLeft = c
	return Z
}
func Fn4140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bo, bp, bq, br, bs, s, bt, bu, bv, bw, bx, by, bz, bA, I int32
	var p, q, aL, y, n, aM, o, bB, bC, bD, bE, bF, bG, bH, e, bI int32
	var bJ, aN, J, z, bK, aO, r, ah, bL, aP, aQ, bM, bN, bO, K, L int32
	var bP, aR, bQ, bR, ai, N, bS, aj, bT, bU, bV, aS, bW, aT, O, bX int32
	var aU, P, ak, bY, bZ, b0, b1, aV, al, b2, b3, am, b4, b5, aW, ax int32
	var ay, b6, b7, an, az, aA, b8, b9, ca, aX, aY, aB, cb, cc, aZ, c int32
	var d, aC, cd, ce, a0, aD, a1, a2, a3, t, A, cf, cg, a4, ch, ci int32
	var cj, a5, ck, cl, u, cm, a6, aE, cn, co, cp, ao, cq, a7, a8, cr int32
	var aF, a9, ba, ap, Q, aq, R, cs, bb, ct, cu, cv, bc, ar, cw, aG int32
	var bd, cx, cy, aH, cz, as, at, cA, cB, cC, be, F, S, T, U, cD int32
	var cE, cF, V, cG, cH, cI, B, aI, aJ, au, v, cJ, W, w, cK, cL int32
	var cM, C, cN, cO, cP, av, cQ, cR, cS, cT, X, Y, cU, cV, cW, D int32
	var G, Z, aa, ab, cX, cY, bf, cZ, c0, c1, bg, aw, c2, bh, c3, H int32
	var ac, ad, ae, af, ag, c4, bi, bj, bk, bl, bm, bn, c5, c6, aK, c7 int32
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
	aL = E
	y = E
	n = E
	aM = E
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
	J = aL
	z = aM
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
	aR = 0
	if base.B2i32(bP == aR)|base.B2i32(e == aR) != 0 {
		goto r
	}
s:
	bR = m.G1
	if bR == 0 {
		aW = r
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
	aV = P
C:
	al = aV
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
	aW = O
	ax = al
	ay = am
t:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	an = aW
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
	aX = an
	aY = az
	aB = aA
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	c = aX
	d = p
	aC = aY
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
	bb = 1
af:
	if bb != 0 {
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
	aI = F
	aJ = S
	au = T
	v = U
d:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	W = aI
	w = aJ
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
	aK = bi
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
	aL = bv
	y = bw
	n = bx
	aM = by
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
	aN = bJ - 16
	m.G0 = aN
	J = I - 2
	z = aN
	goto m
n:
	switch J {
	case 0:
		aX = I
		aY = J
		aB = y
		goto M
	case 1:
	default:
		an = I
		az = J
		aA = y
		goto I
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	r = aO
	ah = base.B2i32(aO == 0)
	goto o
p:
	if ah != 0 {
		ai = ah
		N = y
		goto c
	}
	aP = r & 3
	if aP != 0 {
		ai = aP
		N = y
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = base.B2i32(aQ&31 != 6)
	if aQ&31 != 6 {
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
	Fn4254(m, q, r, K, L)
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
	aT = r
aP:
	O = aT
	goto x
aO:
	m.StepsLeft = b - 1
	bV = Fn2657(m, r)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bW = m.G1
	if bW == aS {
		f = r
		g = p
		h = aj
		i = N
		j = n
		k = o
		l = aS
		goto a
	}
	aT = bV
	goto aP
y:
	aU = *(*int32)(unsafe.Add(a, uint32(p+4)))
	P = aU
	ak = base.B2i32(aU&1 == 0)
	goto z
B:
	m.StepsLeft = b - 1
	b0 = Fn2657(m, P)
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
	aV = b0
	goto C
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	am = b3
	goto E
F:
	m.StepsLeft = b - 1
	Fn4096(m, q, O, al, am)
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
	Fn4903(m, an, 2, 3)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	c = cc
	d = aZ
	aC = base.B2i32(aZ == 0)
	goto O
P:
	if aC != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = aB
	a3 = ce & 31
aQ:
	t = a3 - 5
	A = a2
	goto Q
f:
	a0 = base.I32_rotl(d, int32(31))
	aD = base.B2i32(5 < uint32(a0))
	if aD == 0 {
		goto aR
	}
aS:
	a2 = aD
	a3 = d&1 | 20
	goto aQ
aR:
	a1 = int32(1) << (uint(a0) % 32) & 43
	if a1 != 0 {
		B = d
		aI = a1
		aJ = aD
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
		aI = t
		aJ = A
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
	a4 = 1
	m.StepsLeft = b - 1
	Fn4254(m, q, d, a4, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == a4 {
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
	a5 = 0
	m.StepsLeft = b - 1
	ck = Fn4103(m, q, d, a5, a5)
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
	a6 = base.B2i32(u < 0)
	if u < 0 {
		bi = c
		bj = d
		bk = u
		bl = a6
		bm = n
		bn = o
		goto aI
	}
	aE = a6
	goto Z
aa:
	m.StepsLeft = b - 1
	co = Fn4046(m, q)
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
	a7 = q + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a8&8192 != 0 {
		goto aT
	}
	aF = a7
aU:
	a9 = 127
	ba = int32(uint32(a8)>>22) & a9
	ap = ba
	Q = aF
	aq = base.B2i32(ba != a9)
	R = u + aF
	goto ad
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(a7)))
	aF = cr
	goto aU
ae:
	bb = cs
	goto af
ag:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 8) != 0 {
		goto aV
	}
	bc = ap
aW:
	ar = bc
	goto ah
aV:
	m.StepsLeft = b - 1
	cu = Fn604(m, q)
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
	bc = cu
	goto aW
ai:
	aG = 0
	if ar < aG {
		aH = aG
		goto g
	}
	bd = ar & 16777215
	cx = *(*int32)(unsafe.Add(a, _consts[12]))
	if cx <= bd {
		aH = aG
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bd*12)+uint32(_consts[13])))
	aH = cy
g:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	as = aH
	at = cz & 3145728
	goto aj
ak:
	m.StepsLeft = b - 1
	cB = Fn4044(m, Q, R, as, at)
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
	cE = Fn4045(m, d, 0)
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
	Fn4096(m, q, F, V, c)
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
	cL = Fn4045(m, q, 0)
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
	cO = Fn3267(m, B, W, w, C, 2)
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
	Fn4096(m, q, X, Y, c)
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
	c0 = Fn2657(m, D)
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
	Fn4096(m, q, aw, bh, c)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[56]))
	aK = c6
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1016(m, aK, 16860326, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = aK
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
func Fn4275(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, c, X, bf, U, Y, A, bg, B, aJ, C, D, E, cB int32
	var cC, cD, cE, cF, cG, cH, e, cI, bh, aK, aL, G, cJ, bi, bj, cK int32
	var cL, cM, cN, cO, bk, cP, cQ, Z, bl, cR, aa, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, bm, c0, c1, aM, c2, bn, c3, c4, aN, c5, c6, c7, c8 int32
	var c9, da, bo, db, dc, dd, bp, de, x, df, bq, H, ab, dg, br, ac int32
	var bs, aO, aP, aQ, aR, dh, di, bt, dj, ad, dk, dl, bu, y, aS, K int32
	var dm, ae, dn, bv, bw, af, ag, do, bx, dp, dq, dr, by, ah, ds, bz int32
	var aT, bA, dt, du, aU, dv, dw, dx, bB, ai, aj, ak, dy, dz, dA, aV int32
	var dB, dC, bC, bD, L, N, V, dD, al, dE, bE, dF, dG, bF, dH, O int32
	var dI, bG, dJ, dK, dL, dM, dN, bH, dO, dP, am, bI, dQ, an, dR, dS int32
	var dT, dU, dV, dW, dX, dY, bJ, dZ, d0, aW, d1, bK, d2, d3, aX, d4 int32
	var d5, d6, d7, d8, d9, bL, ea, eb, ec, bM, ed, P, ee, bN, ef, bO int32
	var bP, bQ, W, Q, R, eg, eh, ao, ei, ej, ek, bR, f, bS, bT, I int32
	var el, bU, bV, aY, g, j, em, bW, bX, aZ, a0, en, eo, a1, a2, ep int32
	var bY, a3, a4, bZ, eq, er, b0, a5, b1, b2, ap, aq, z, F, S, J int32
	var es, b3, b4, ar, as, et, b5, eu, ev, ew, b6, at, ex, a6, b7, ey int32
	var ez, a7, eA, eB, b8, eC, au, av, aw, eD, eE, eF, a8, eG, eH, a9 int32
	var ax, ay, eI, ba, eJ, b9, az, aA, eK, ca, cb, aB, aC, eL, cc, eM int32
	var eN, eO, cd, aD, eP, bb, ce, eQ, eR, bc, eS, eT, cf, eU, aE, aF int32
	var aG, eV, eW, eX, bd, eY, eZ, be, cg, ch, e0, aH, aI, e1, e2, e3 int32
	var ci, e4, e5, cj, T, e6, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e7, e8, e9, fa, fb, fc, h, fd, fe, ff int32
	i = 0
	ck = m.G1
	if ck == 2 {
		goto l
	}
	c = l0
	X = l1
	bf = i
	U = i
	Y = i
	A = i
	bg = i
	B = i
	aJ = i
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
	aL = bf
	G = bg
q:
	cJ = m.G1
	bi = 0
	if base.B2i32(cJ == bi)|base.B2i32(e == bi) != 0 {
		goto r
	}
	x = aJ
s:
	df = m.G1
	if df == 0 {
		goto t
	}
	H = X
	ab = aL
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aQ = ab
	aR = U
w:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	ad = H
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	bu = aR
A:
	y = ad
	aS = aQ
	K = bu
B:
	dm = m.G1
	if dm != 0 {
		goto C
	}
	ae = K & 3145728
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	af = aS
	ag = ae
F:
	do = m.G1
	if af != 0 {
		goto G
	}
	bx = 1
H:
	if bx != 0 {
		goto I
	}
	ah = ag
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	ai = af
	aj = K
	ak = ah
L:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	aV = ak
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	bD = ai
P:
	L = bD
	N = aj
	V = aV
Q:
	dD = m.G1
	if dD != 0 {
		goto R
	}
	al = base.B2i32(V != 3145728)
S:
	dE = m.G1
	if dE == 0 {
		goto T
	}
	O = al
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
	bQ = L
Y:
	W = O
	Q = bQ
	R = P
c:
	eg = m.G1
	if eg == 0 {
		goto Z
	}
	ao = W
aa:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bR = x
ac:
	f = ao
	bS = Q
	bT = R
	I = bR
ad:
	el = m.G1
	if el == 0 {
		goto ae
	}
	aY = bS
	g = bT
	j = V
af:
	em = m.G1
	if em == 0 {
		goto ag
	}
	ap = aY
	aq = A
	z = B
	F = C
	S = D
	J = E
ah:
	es = m.G1
	if es == 0 {
		goto ai
	}
	ar = ap
	as = aq
aj:
	et = m.G1
	if as != 0 {
		goto ak
	}
	b5 = 1
al:
	if b5 != 0 {
		goto am
	}
	at = ar
an:
	ex = m.G1
	if ex == 0 {
		goto ao
	}
	au = at
	av = as
	aw = S
ap:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	a8 = au
ar:
	eG = m.G1
	if eG == 0 {
		goto as
	}
at:
	a9 = a8
	ax = av
	ay = aw
au:
	eI = m.G1
	if eI != 0 {
		goto av
	}
	ba = base.B2i32(a9 != 3145728)
aw:
	eJ = m.G1
	if eJ == 0 {
		goto ax
	}
	az = ba
	aA = a9
ay:
	eK = m.G1
	if eK == 0 {
		goto az
	}
	aB = az
	aC = aA
aA:
	eL = m.G1
	if aC != 0 {
		goto aB
	}
	cc = 1
aC:
	if cc != 0 {
		goto aD
	}
	aD = aB
aE:
	eP = m.G1
	if eP == 0 {
		goto aF
	}
	aE = aD
	aF = aC
	aG = F
aG:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	bd = aE
aI:
	eY = m.G1
	if eY == 0 {
		goto aJ
	}
aK:
	be = bd
	cg = aF
	ch = aG
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	aH = c
	aI = be
aN:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
	ci = aH
aP:
	e4 = m.G1
	if base.B2i32(e4 == 0)&base.B2i32(ci != aI) != 0 {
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
	bf = cq
	U = cr
	Y = cs
	A = ct
	bg = cu
	B = cv
	aJ = cw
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
	bh = m.G0
	aK = bh - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = X
	aL = bh
	G = aK
	goto q
r:
	bj = 0
	cK = m.G1
	if cK == 2 {
		goto aU
	}
	Z = c
	bl = bj
aV:
	cR = m.G1
	if cR != 0 {
		goto aW
	}
	aa = 0
aX:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aY
	}
	bm = bj
aZ:
	if base.B2i32(cS == 0)|base.B2i32(bm == 0) != 0 {
		goto a0
	}
	aM = Z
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
		n = aL
		o = U
		p = Y
		q = A
		r = B
		s = aJ
		t = C
		u = D
		v = E
		w = 0
		goto a
	}
	x = bp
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
	bo = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Z
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aa
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bp = 0
	goto d
aU:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	Z = cP
	bl = cQ
	goto aV
aW:
	aa = bl
	goto aX
aY:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bm = cZ
	goto aZ
a0:
	m.StepsLeft = b - 1
	c0 = Fn604(m, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a3
	}
	aM = c0
	goto a1
a2:
	if aM < 0 {
		aN = aa
		goto e
	}
	bn = aM & 16777215
	c3 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c3 <= bn {
		aN = aa
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bn*12)+uint32(_consts[13])))
	aN = c4
e:
	bp = aN
	goto d
t:
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bq
	ab = base.B2i32(bq == 0)
	goto u
v:
	if ab != 0 {
		aO = ab
		aP = U
		goto f
	}
	br = H & 3
	if br != 0 {
		aO = br
		aP = U
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	bs = base.B2i32(ac&31 == 5)
	if ac&31 == 5 {
		y = H
		aS = bs
		K = ac
		goto B
	}
	aO = bs
	aP = ac
f:
	aQ = aO
	aR = aP
	goto w
x:
	m.StepsLeft = b - 1
	di = Fn2845(m, H, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dj = m.G1
	if dj == bt {
		k = c
		l = H
		n = aQ
		o = aR
		p = Y
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = bt
		goto a
	}
	ad = di
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bu = dl
	goto A
C:
	ae = Y
	goto D
E:
	if ae != 0 {
		L = aS
		N = K
		V = ae
		goto Q
	}
	bv = 127
	bw = int32(uint32(K)>>22) & bv
	af = base.B2i32(bw != bv)
	ag = bw
	goto F
G:
	bx = do
	goto H
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 2) != 0 {
		goto a4
	}
	by = ag
a5:
	ah = by
	goto J
a4:
	m.StepsLeft = b - 1
	dq = Fn604(m, y)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		k = c
		l = y
		n = af
		o = K
		p = ag
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 2
		goto a
	}
	by = dq
	goto a5
K:
	bz = y + 12
	aT = 0
	if ah < aT {
		aU = aT
		goto g
	}
	bA = ah & 16777215
	dt = *(*int32)(unsafe.Add(a, _consts[12]))
	if dt <= bA {
		aU = aT
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(bA*12)+uint32(_consts[13])))
	aU = du
g:
	dv = *(*int32)(unsafe.Add(a, uint32(y+8)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if dw&32 != 0 {
		goto a6
	}
	bB = bz
a7:
	ai = dv
	aj = bB
	ak = aU
	goto L
a6:
	dx = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = dx
	goto a7
M:
	m.StepsLeft = b - 1
	dz = Fn3992(m, aj, ai, ak)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = c
		l = y
		n = ai
		o = aj
		p = ak
		q = A
		r = B
		s = x
		t = C
		u = D
		v = E
		w = 3
		goto a
	}
	aV = dz
	goto N
O:
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	bC = aV | dC&-3145729
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	bD = bC
	goto P
R:
	al = y
	goto S
T:
	if al != 0 {
		W = al
		Q = L
		R = N
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x+12)))
	dF = base.B2i32(bE != 1)
	if bE != 1 {
		W = dF
		Q = L
		R = N
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(x+71))))
	bF = dG & 1
	if bF != 0 {
		W = bF
		Q = L
		R = N
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	O = dH
	goto U
V:
	bG = 0
	dJ = m.G1
	if dJ == 2 {
		goto a8
	}
	am = O
	bI = bG
a9:
	dQ = m.G1
	if dQ != 0 {
		goto ba
	}
	an = 0
bb:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto bc
	}
	bJ = bG
bd:
	if base.B2i32(dR == 0)|base.B2i32(bJ == 0) != 0 {
		goto be
	}
	aW = am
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
	P = bM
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
	bL = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = an
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	bM = 0
	goto h
a8:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bH)))
	dP = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	am = dO
	bI = dP
	goto a9
ba:
	an = bI
	goto bb
bc:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bJ = dY
	goto bd
be:
	m.StepsLeft = b - 1
	dZ = Fn604(m, am)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto bh
	}
	aW = dZ
	goto bf
bg:
	if aW < 0 {
		aX = an
		goto i
	}
	bK = aW & 16777215
	d2 = *(*int32)(unsafe.Add(a, _consts[12]))
	if d2 <= bK {
		aX = an
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bK*12)+uint32(_consts[13])))
	aX = d3
i:
	bM = aX
	goto h
X:
	bN = *(*int32)(unsafe.Add(a, uint32(P+12)))
	ef = base.B2i32(bN != 1)
	if bN != 1 {
		W = O
		Q = ef
		R = P
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(P+71))))
	bP = base.B2i32(bO&1 == 0)
	if bO&1 == 0 {
		f = O
		bS = bP
		bT = P
		I = x
		goto ad
	}
	bQ = bP
	goto Y
Z:
	eh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ao = eh
	goto aa
ab:
	m.StepsLeft = b - 1
	ej = Fn631(m, c, ao)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = c
		l = ao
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
	bR = ej
	goto ac
ae:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aY = base.B2i32(bV <= bU)
	g = bU
	j = bV
	goto af
ag:
	if aY != 0 {
		T = g
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bW < j {
		T = g
		goto b
	}
	bX = 12
	aZ = c + bX
	a0 = f + bX
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if en&32 != 0 {
		goto bi
	}
	a1 = aZ
bj:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2&8192 != 0 {
		goto bk
	}
	bY = a0
bl:
	if j != 0 {
		goto bm
	}
bn:
	b2 = 0
bo:
	if b2 != 0 {
		T = g
		goto b
	}
	ap = a2 & 3145728
	aq = a2
	z = a1
	F = aZ
	S = a0
	J = bW
	goto ah
bi:
	eo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = eo
	goto bj
bk:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)))
	bY = ep
	goto bl
bm:
	a3 = a1
	a4 = bY
	bZ = j
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	b0 = eq - er
	if b0 != 0 {
		b2 = b0
		goto bo
	}
	a5 = 1
	b1 = bZ - a5
	if b1 != 0 {
		a3 = a3 + a5
		a4 = a4 + a5
		bZ = b1
		goto bp
	}
	goto bn
ai:
	if ap != 0 {
		a9 = ap
		ax = aq
		ay = S
		goto au
	}
	b3 = 127
	b4 = int32(uint32(aq)>>22) & b3
	ar = b4
	as = base.B2i32(b4 != b3)
	goto aj
ak:
	b5 = et
	goto al
am:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 6) != 0 {
		goto bq
	}
	b6 = ar
br:
	at = b6
	goto an
bq:
	m.StepsLeft = b - 1
	ev = Fn604(m, f)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		k = c
		l = f
		n = ar
		o = g
		p = j
		q = as
		r = z
		s = I
		t = F
		u = S
		v = J
		w = 6
		goto a
	}
	b6 = ev
	goto br
ao:
	a6 = 0
	if at < a6 {
		a7 = a6
		goto j
	}
	b7 = at & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[12]))
	if ey <= b7 {
		a7 = a6
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b7*12)+uint32(_consts[13])))
	a7 = ez
j:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eA&32 != 0 {
		goto bs
	}
	b8 = S
bt:
	eC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	au = a7
	av = eC
	aw = b8
	goto ap
bs:
	eB = *(*int32)(unsafe.Add(a, uint32(S)))
	b8 = eB
	goto bt
aq:
	m.StepsLeft = b - 1
	eE = Fn3992(m, aw, av, au)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		k = c
		l = f
		n = au
		o = g
		p = j
		q = av
		r = z
		s = I
		t = F
		u = aw
		v = J
		w = 7
		goto a
	}
	a8 = eE
	goto ar
as:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eH&-3145729 | a8
	goto at
av:
	ba = f
	goto aw
ax:
	if ba != 0 {
		goto aQ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	az = b9 & 3145728
	aA = b9
	goto ay
az:
	if az != 0 {
		be = az
		cg = aA
		ch = F
		goto aL
	}
	ca = 127
	cb = int32(uint32(aA)>>22) & ca
	aB = cb
	aC = base.B2i32(cb != ca)
	goto aA
aB:
	cc = eL
	goto aC
aD:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 8) != 0 {
		goto bu
	}
	cd = aB
bv:
	aD = cd
	goto aE
bu:
	m.StepsLeft = b - 1
	eN = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		k = c
		l = aB
		n = aC
		o = g
		p = j
		q = ax
		r = z
		s = I
		t = F
		u = ay
		v = J
		w = 8
		goto a
	}
	cd = eN
	goto bv
aF:
	bb = 0
	if aD < bb {
		bc = bb
		goto k
	}
	ce = aD & 16777215
	eQ = *(*int32)(unsafe.Add(a, _consts[12]))
	if eQ <= ce {
		bc = bb
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ce*12)+uint32(_consts[13])))
	bc = eR
k:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eS&32 != 0 {
		goto bw
	}
	cf = F
bx:
	eU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aE = bc
	aF = eU
	aG = cf
	goto aG
bw:
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	cf = eT
	goto bx
aH:
	m.StepsLeft = b - 1
	eW = Fn3992(m, aG, aF, aE)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		k = c
		l = aE
		n = aF
		o = g
		p = j
		q = ax
		r = z
		s = I
		t = aG
		u = ay
		v = J
		w = 9
		goto a
	}
	bd = eW
	goto aI
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ&-3145729 | bd
	goto aK
aM:
	if be != 3145728 {
		T = g
		goto b
	}
	aH = z + J
	aI = j + z
	goto aN
aO:
	m.StepsLeft = b - 1
	e2 = Fn3531(m, I, z, aI, aH)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		k = aH
		l = aI
		n = cg
		o = g
		p = j
		q = ax
		r = z
		s = I
		t = ch
		u = ay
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
func Fn4288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ct, cu, cv, cw, cx, l, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, c, H, bs, aK, bt, bu, bv, an, h, i, cI, cJ, cK, cL, cM int32
	var cN, cO, n, cP, bw, bx, by, U, bz, V, bA, bB, bC, cQ, aL, g int32
	var e, r, cR, bD, cS, cT, cU, cV, cW, bE, cX, cY, ao, aM, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, bF, c7, c8, bG, c9, da, db, dc, dd, de int32
	var df, bH, dg, dh, di, bI, dj, ap, dk, aq, dl, bJ, ar, W, E, dm int32
	var bK, dn, do, dp, dq, dr, ds, dt, X, du, dv, dw, dx, dy, dz, dA int32
	var bL, dB, dC, bM, dD, dE, dF, as, dG, bN, bO, dH, dI, aN, dJ, bP int32
	var dK, dL, dM, dN, dO, dP, dQ, bQ, dR, dS, dT, dU, dV, at, bR, dW int32
	var j, dX, dY, bS, bT, aO, dZ, d0, d1, d2, d3, d4, bU, d5, d6, au int32
	var aP, d7, d8, d9, ea, eb, ec, ed, ee, bV, ef, eg, bW, eh, ei, ej int32
	var ek, el, em, en, bX, eo, ep, eq, bY, er, k, es, bZ, av, et, eu int32
	var b0, aw, aQ, aR, aS, aT, ev, aU, ew, ex, ey, ez, eA, aV, eB, eC int32
	var eD, D, aW, ax, eE, eF, eG, eH, eI, eJ, eK, ay, eL, aX, eM, aY int32
	var b1, b2, b3, eN, eO, b4, eP, eQ, b5, eR, eS, eT, eU, eV, aZ, eW int32
	var eX, eY, eZ, e0, e1, a0, e2, e3, e4, b6, e5, b7, I, d, s, e6 int32
	var az, e7, b8, Y, e8, b9, e9, a1, ca, aA, J, f, o, t, fa, fb int32
	var a2, cb, cc, fc, Z, cd, a3, aB, aC, fd, ce, fe, cf, a4, ff, aa int32
	var cg, fg, fh, a5, ch, fi, a6, ci, cj, a7, K, F, fj, fk, fl, a8 int32
	var fm, fn, a9, ck, cl, cm, L, ba, bb, bc, cn, bd, co, be, bf, aD int32
	var cp, bg, bh, fo, fp, cq, fq, bi, bj, aE, fr, fs, ft, aF, ab, ac int32
	var ad, ae, af, fu, fv, aG, fw, fx, fy, aH, ag, ah, ai, aj, ak, al int32
	var fz, fA, aI, fB, fC, fD, N, O, P, Q, R, S, T, G, fE, am int32
	var bk, bl, aJ, bm, bn, bo, bp, fF, fG, cr, fH, cs, bq, br, fI, fJ int32
	var fK, u, v, w, x, y, z, A, B, C, fL, fM, fN, fO, fP, fQ int32
	var p, fR, fS, fT int32
	q = 0
	ct = m.G1
	if ct == 2 {
		goto q
	}
	c = l0
	H = l1
	bs = q
	aK = q
	bt = q
	bu = q
	bv = q
	an = q
	h = q
	i = q
r:
	cI = m.G1
	if cI == 2 {
		goto s
	}
	n = q
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	aL = bs
	g = bt
	e = bu
	r = bv
v:
	cR = m.G1
	bD = 0
	if base.B2i32(cR == bD)|base.B2i32(n == bD) != 0 {
		goto w
	}
	ap = aK
x:
	dk = m.G1
	if dk != 0 {
		goto y
	}
	aq = base.B2i32(ap != 2)
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	bJ = aq
B:
	ar = bJ
	W = ap
	E = an
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
	j = ar
E:
	dX = m.G1
	if dX == 0 {
		goto F
	}
	aO = W
G:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	k = aO
I:
	es = m.G1
	if es == 0 {
		goto J
	}
	av = E
K:
	et = m.G1
	if et == 0 {
		goto L
	}
	aS = j
	aT = av
M:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(n == 3) != 0 {
		goto N
	}
	b7 = aS
O:
	I = b7
	d = k
	s = aT
b:
	e6 = m.G1
	if e6 != 0 {
		goto P
	}
	az = base.B2i32(d == 0)
Q:
	e7 = m.G1
	if e7 == 0 {
		goto R
	}
	aA = az
	J = g
	f = e
	o = s
	t = h
S:
	fa = m.G1
	if fa == 0 {
		goto T
	}
	a7 = aA
	K = J
	F = o
U:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(n == 4) != 0 {
		goto V
	}
	a8 = c
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	aD = a8
	cp = a7
	bg = K
	bh = F
Y:
	fo = m.G1
	if fo == 0 {
		goto Z
	}
	bj = aD
	aE = cp
aa:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(n == 5) != 0 {
		goto ab
	}
ac:
	ft = m.G1
	if ft == 0 {
		goto ad
	}
	aF = bj
	ab = aE
	ac = bg
	ad = f
	ae = bh
	af = t
g:
	fu = m.G1
	if fu == 0 {
		goto ae
	}
	aG = aF
af:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
ah:
	fy = m.G1
	if fy == 0 {
		goto ai
	}
	aH = aG
	ag = ab
	ah = d
	ai = ac
	aj = ad
	ak = ae
	al = af
h:
	fz = m.G1
	if fz == 0 {
		goto aj
	}
	aI = aH
ak:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 7) != 0 {
		goto al
	}
am:
	fD = m.G1
	if fD == 0 {
		goto an
	}
	N = aI
	O = ag
	P = ah
	Q = ai
	R = aj
	S = ak
	T = al
	G = i
c:
	fE = m.G1
	if fE == 0 {
		goto ao
	}
	am = N
	bk = O
	bl = P
	aJ = Q
	bm = R
	bn = S
	bo = T
	bp = G
k:
	fF = m.G1
	if fF == 0 {
		goto ap
	}
	bq = am
	br = bk
aq:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(n == 8) != 0 {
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
q:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 40
	cx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = cy
	H = cH
	bs = cz
	aK = cB
	bt = cA
	bu = cC
	bv = cD
	an = cE
	h = cF
	i = cG
	goto r
a:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = C
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = B
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 40
	m.StepsLeft = b
	return 0
s:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	n = cO
	goto t
u:
	bw = m.G0
	bx = bw - 32
	m.G0 = bx
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	U = c + 4
d:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if bz != 0 {
		goto au
	}
av:
	bC = 0
aw:
	cQ = *(*int32)(unsafe.Add(a, _consts[57]))
	aL = bw
	g = cQ
	e = bC
	r = bx
	goto v
l:
	switch c {
	case 0:
		U = 17863916
		goto d
	default:
	case 2:
		goto ax
	case 6:
		goto ay
	}
	if c&1 != 0 {
		goto az
	}
	by = 17865128
aA:
	U = by
	goto d
ay:
	U = 17863912
	goto d
ax:
	U = 17863908
	goto d
az:
	by = 17863836
	goto aA
au:
	V = bz
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if base.B2i32(V&3 == 0)&base.B2i32(bA&8223 == 8194) != 0 {
		goto aC
	}
	if bA&31 != 28 {
		bC = V
		goto aw
	}
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if bB != 0 {
		V = bB
		goto aB
	}
	goto av
w:
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	ao = e
	aM = g
aE:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	bF = 0
aG:
	if base.B2i32(cZ == 0)|base.B2i32(bF == 0) != 0 {
		goto aH
	}
	bG = ao
aI:
	c9 = m.G1
	if c9 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dj = m.G1
	if dj == 1 {
		u = c
		v = aL
		w = aK
		x = g
		y = e
		z = an
		A = h
		B = i
		C = 0
		goto a
	}
	ap = bI
	goto x
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bE)))
	cY = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ao = cX
	aM = cY
	goto aE
aK:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ao
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aM
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	bI = 0
	goto m
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bF = c6
	goto aG
aH:
	m.StepsLeft = b - 1
	c7 = Fn4807(m, ao, aM, 2)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aK
	}
	bG = c7
	goto aI
aJ:
	bI = bG
	goto m
y:
	aq = aL
	goto z
A:
	if aq != 0 {
		I = aq
		d = ap
		s = an
		goto b
	}
	bJ = e
	goto B
D:
	bK = 0
	dn = m.G1
	if dn == 2 {
		goto aL
	}
	X = ar
aM:
	du = m.G1
	if du == 2 {
		goto aN
	}
	bL = bK
aO:
	dB = m.G1
	if dB == 0 {
		goto aP
	}
	bM = bK
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	as = X
aS:
	dG = m.G1
	bN = 0
	if base.B2i32(dG == bN)|base.B2i32(bL == bN) != 0 {
		goto aT
	}
aU:
	dI = m.G1
	if dI == 0 {
		goto aV
	}
	aN = as
aW:
	dJ = m.G1
	if dJ == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = 1
	dW = m.G1
	if dW == bR {
		u = c
		v = ar
		w = W
		x = g
		y = e
		z = E
		A = h
		B = i
		C = bR
		goto a
	}
	j = at
	goto E
aL:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	X = dt
	goto aM
aY:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bO
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + bQ
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = as
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bQ
	at = 0
	goto e
aN:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bL = dA
	goto aO
aP:
	dC = *(*int32)(unsafe.Add(a, uint32(X+8)))
	bM = dC
	goto aQ
aR:
	if bM != 0 {
		aN = X
		goto aW
	}
	dE = *(*int32)(unsafe.Add(a, _consts[58]))
	if X != dE {
		dF = *(*int32)(unsafe.Add(a, _consts[30]))
		as = dF
		goto aS
	}
	at = 2
	goto e
aT:
	bO = 0
	m.StepsLeft = b - 1
	Fn1016(m, as, 16794382, bO)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aY
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bP = *(*int32)(unsafe.Add(a, uint32(aN+36)))
	if bP != 0 {
		dK = *(*int32)(unsafe.Add(a, uint32(aN+40)))
		dL = *(*int32)(unsafe.Add(a, uint32(dK+bP<<2-4)))
		at = dL
		goto e
	}
	at = 2
	goto e
F:
	if j&-3 == 0 {
		aH = c
		ag = j
		ah = W
		ai = g
		aj = e
		ak = E
		al = h
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, _consts[59]))
	if dY == j {
		aH = c
		ag = j
		ah = W
		ai = g
		aj = e
		ak = E
		al = h
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, _consts[60]))
	bT = base.B2i32(bS == j)
	if bS == j {
		aH = c
		ag = j
		ah = bT
		ai = g
		aj = e
		ak = E
		al = h
		goto h
	}
	aO = bT
	goto G
H:
	d0 = m.G1
	if d0 == 2 {
		goto aZ
	}
	au = j
	aP = g
a0:
	d7 = m.G1
	d8 = m.G1
	if d8 == 2 {
		goto a1
	}
	bV = 0
a2:
	if base.B2i32(d7 == 0)|base.B2i32(bV == 0) != 0 {
		goto a3
	}
	bW = au
a4:
	eh = m.G1
	if eh == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	er = m.G1
	if er == 1 {
		u = c
		v = j
		w = aO
		x = g
		y = e
		z = E
		A = h
		B = i
		C = 2
		goto a
	}
	k = bY
	goto I
aZ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	au = d5
	aP = d6
	goto a0
a6:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = au
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = aP
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 8
	bY = 0
	goto n
a1:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bV = ee
	goto a2
a3:
	m.StepsLeft = b - 1
	ef = Fn4807(m, au, aP, 2)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto a6
	}
	bW = ef
	goto a4
a5:
	bY = bW
	goto n
J:
	bZ = base.B2i32(k == 2)
	if k == 2 {
		ar = j
		W = k
		E = bZ
		goto C
	}
	av = bZ
	goto K
L:
	eu = base.B2i32(e == 0)
	if e == 0 {
		I = eu
		d = k
		s = av
		goto b
	}
	b0 = e & 3
	if b0 != 0 {
		I = b0
		d = k
		s = av
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = base.B2i32(aw&31 == 27)
	if aw&31 == 27 {
		I = aw
		d = k
		s = aQ
		goto b
	}
	aR = aw & 2048
	if aR != 0 {
		I = aR
		d = k
		s = aQ
		goto b
	}
	aS = aR
	aT = aQ
	goto M
N:
	aU = 0
	ew = m.G1
	if ew == 2 {
		goto a7
	}
	D = e
	aW = g
	ax = k
a8:
	eE = m.G1
	if eE == 2 {
		goto a9
	}
	ay = aU
ba:
	eL = m.G1
	if eL != 0 {
		goto bb
	}
	aX = base.B2i32(D == 0)
bc:
	eM = m.G1
	if eM == 0 {
		goto bd
	}
	b2 = aX
	b3 = aU
be:
	eN = m.G1
	if eN == 0 {
		goto bf
	}
bg:
	eO = m.G1
	b4 = 0
	if base.B2i32(eO == b4)|base.B2i32(ay == b4) != 0 {
		goto bh
	}
i:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ay == 1) != 0 {
		goto bi
	}
bj:
	eS = m.G1
	if eS == 0 {
		goto bk
	}
f:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(ay == 2) != 0 {
		goto bl
	}
bm:
	eV = m.G1
	if eV == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e5 = m.G1
	if e5 == 1 {
		u = c
		v = aS
		w = k
		x = g
		y = e
		z = aT
		A = h
		B = i
		C = 3
		goto a
	}
	b7 = b6
	goto O
a7:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aV)))
	eC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	D = eB
	aW = eC
	ax = eD
	goto a8
j:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aZ
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = D
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ax
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	b6 = 0
	goto o
a9:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ay = eK
	goto ba
bb:
	aX = aU
	goto bc
bd:
	if aX != 0 {
		goto f
	}
	if D&3 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	b1 = aY & 31
	if b1 == 27 {
		goto f
	}
	if aY&2048 != 0 {
		goto f
	}
	b2 = aY
	b3 = base.B2i32(b1 != 5)
	goto be
bf:
	if b3 != 0 {
		goto i
	}
	if b2&49152 == 0 {
		goto i
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4019(m, D)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aZ = 0
		goto j
	}
	goto i
bi:
	m.StepsLeft = b - 1
	Fn4817(m, D, aW, ax)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eR = m.G1
	if eR == b5 {
		aZ = b5
		goto j
	}
	goto bj
bk:
	b6 = ax
	goto o
bl:
	m.StepsLeft = b - 1
	Fn1119(m, D)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aZ = 2
		goto j
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	az = I
	goto Q
R:
	if az != 0 {
		aF = c
		ab = az
		ac = g
		ad = e
		ae = s
		af = h
		goto g
	}
	b8 = d & 3
	if b8 != 0 {
		aF = c
		ab = b8
		ac = g
		ad = e
		ae = s
		af = h
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	e8 = base.B2i32(Y&31 != 7)
	if Y&31 != 7 {
		aF = c
		ab = Y
		ac = e8
		ad = e
		ae = s
		af = h
		goto g
	}
	b9 = Y & 8192
	if b9 != 0 {
		goto bo
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a1 = e9
bp:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = ca & 1040384
	J = ca
	f = a1
	o = b9
	t = base.B2i32(10 < a1)
	goto S
bo:
	a1 = int32(uint32(Y)>>15) & 127
	goto bp
T:
	if t == 0 {
		goto bq
	}
	if aA != 0 {
		goto br
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aa = ff
bs:
	cg = f - 1
	if o == 0 {
		goto bt
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cg<<2+d+8)))
	a6 = fi >> 1
	ci = base.B2i32(a6 != aa)
	if a6 != aa {
		am = c
		bk = ci
		bl = d
		aJ = a6
		bm = f
		bn = o
		bo = t
		bp = i
		goto k
	}
	cj = ci
bu:
	a7 = cj
	K = f - 3
	F = d + 8
	goto U
bq:
	if aA != 0 {
		goto bv
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a2 = fb
bw:
	cb = base.B2i32(a2 != f)
	if a2 != f {
		aD = c
		cp = cb
		bg = J
		bh = o
		goto Y
	}
	cc = -1
	fc = base.B2i32(f <= 0)
	if f <= 0 {
		N = fc
		O = cb
		P = d
		Q = J
		R = f
		S = o
		T = t
		G = cc
		goto c
	}
	Z = d + 8
	cd = 0
	a3 = d + 16
	aB = cd
	aC = cd
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto by
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	ce = fd
bz:
	fe = *(*int32)(unsafe.Add(a, uint32(ce+aB)))
	if H == fe {
		goto bA
	}
	cf = aB + 4
	a4 = aC + 1
	if f != a4 {
		aB = cf
		aC = a4
		goto bx
	}
	N = Z
	O = cf
	P = Z
	Q = a4
	R = f
	S = o
	T = a3
	G = cc
	goto c
bv:
	a2 = int32(uint32(J)>>13) & 127
	goto bw
by:
	ce = Z
	goto bz
bA:
	N = Z
	O = aB
	P = Z
	Q = aC
	R = f
	S = o
	T = a3
	G = aC
	goto c
br:
	aa = int32(uint32(J)>>13) & 127
	goto bs
bt:
	fg = *(*int32)(unsafe.Add(a, uint32(d+16)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+cg<<2)))
	a5 = fh >> 1
	ch = base.B2i32(a5 == aa)
	if a5 == aa {
		cj = ch
		goto bu
	}
	am = c
	bk = ch
	bl = d
	aJ = a5
	bm = f
	bn = o
	bo = t
	bp = i
	goto k
V:
	m.StepsLeft = b - 1
	fk = Fn4335(m, H)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		u = c
		v = a7
		w = d
		x = K
		y = f
		z = F
		A = t
		B = i
		C = 4
		goto a
	}
	a8 = fk
	goto W
X:
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = fn & 8192
	ck = d + 16
	cl = int32(uint32(a8) >> 3)
	cm = t
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = cl & K
	if a9 == 0 {
		goto bC
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F+L<<2)))
	if bc != H {
		be = bc
		bf = cm
		goto p
	}
	cn = bc
	bd = F
bD:
	co = *(*int32)(unsafe.Add(a, uint32(bd+L<<2+4)))
	N = co
	O = L
	P = cn
	Q = K
	R = a9
	S = F
	T = bd
	G = co >> 1
	goto c
p:
	if be&-3 != 0 {
		goto bE
	}
	N = ck
	O = L
	P = be
	Q = K
	R = a9
	S = F
	T = bf
	G = -1
	goto c
bC:
	ba = *(*int32)(unsafe.Add(a, uint32(ck)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+L<<2)))
	if bb == H {
		cn = bb
		bd = ba
		goto bD
	}
	be = bb
	bf = ba
	goto p
bE:
	cl = L*5 + 2
	cm = bf
	goto bB
Z:
	fp = *(*int32)(unsafe.Add(a, _consts[30]))
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cq&1040384 != 0 {
		goto bF
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	bi = fq
bG:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	bj = bi
	aE = fp
	goto aa
bF:
	bi = int32(uint32(cq)>>13) & 127
	goto bG
ab:
	m.StepsLeft = b - 1
	Fn1016(m, aE, 16902284, r)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		u = bj
		v = aE
		w = d
		x = bg
		y = f
		z = bh
		A = t
		B = i
		C = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fv = *(*int32)(unsafe.Add(a, _consts[30]))
	aG = fv
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1016(m, aG, 16789962, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		u = aG
		v = ab
		w = d
		x = ac
		y = ad
		z = ae
		A = af
		B = i
		C = 6
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fA = *(*int32)(unsafe.Add(a, _consts[30]))
	aI = fA
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1016(m, aI, 16789941, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		u = aI
		v = ag
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = i
		C = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.G0 = r + 32
	m.StepsLeft = b
	return G
ap:
	fG = *(*int32)(unsafe.Add(a, _consts[30]))
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	if cr&1040384 != 0 {
		goto bH
	}
	fH = *(*int32)(unsafe.Add(a, uint32(am+8)))
	cs = fH
bI:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aJ
	bq = r + 16
	br = fG
	goto aq
bH:
	cs = int32(uint32(cr)>>13) & 127
	goto bI
ar:
	m.StepsLeft = b - 1
	Fn1016(m, br, 16902329, bq)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		u = bq
		v = br
		w = bl
		x = aJ
		y = bm
		z = bn
		A = bo
		B = bp
		C = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, b4, b5, b6, b7, b8, C, b9, ca, cb, cc, cd, ce, I, W, X int32
	var bb, bc, e, cf, cg, ch, ci, cj, ck, cl, f, cm, cn, bd, ag, c int32
	var co, J, ah, be, cp, ai, aG, aH, aI, cq, bf, bg, cr, cs, g, r int32
	var v, bh, ct, aj, cu, bi, cv, s, cw, ak, aJ, bj, K, bk, L, bl int32
	var al, Y, bm, cx, am, an, aK, cy, bn, cz, cA, N, ao, Z, cB, cC int32
	var cD, ap, bo, cE, aq, aL, aM, cF, cG, cH, h, t, d, ar, cI, as int32
	var cJ, cK, cL, cM, cN, cO, at, cP, cQ, cR, cS, au, aN, aO, aP, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, bp, bq, c1, c2, br, c3, c4, c5, c6 int32
	var c7, c8, c9, av, da, db, dc, bs, dd, O, de, df, P, bt, dg, dh int32
	var di, dj, dk, dl, dm, dn, aw, do, dp, dq, dr, ds, dt, du, dv, bu int32
	var dw, dx, bv, dy, dz, dA, dB, dC, dD, bw, dE, dF, dG, dH, dI, bx int32
	var dJ, i, dK, by, dL, dM, bz, aQ, bA, dN, aa, bB, bC, dO, dP, bD int32
	var aR, bE, dQ, aS, ab, w, x, dR, bF, dS, dT, aT, dU, ax, dV, bG int32
	var dW, dX, ac, dY, y, ay, az, dZ, d0, bH, ad, bI, ae, bJ, bK, aU int32
	var bL, aA, aV, d1, d2, d3, aW, aB, aX, aY, d4, d5, d6, bM, D, E int32
	var Q, R, S, d7, bN, bO, bP, bQ, bR, d8, bS, aZ, a0, a1, a2, d9 int32
	var ea, aC, eb, ec, ed, bT, bU, bV, bW, bX, ee, ef, a3, eg, eh, ei int32
	var j, k, l, n, o, p, ej, ek, el, em, en, eo, F, ep, eq, er int32
	var es, a4, aD, a5, G, H, bY, bZ, a6, a7, a8, et, z, u, eu, b0 int64
	var A, aE, a9, T, b1, ba, b2, q int64
	var B, b3, U, aF, V float64
	af = 0
	b4 = m.G1
	if b4 == 2 {
		goto m
	}
	I = l0
	W = l1
	X = l2
	bb = af
	bc = af
	e = af
	a4 = 0
n:
	cf = m.G1
	if cf == 2 {
		goto o
	}
	f = af
p:
	cm = m.G1
	if cm == 0 {
		goto q
	}
	ag = bb
	c = bc
r:
	co = m.G1
	if co == 0 {
		goto s
	}
	ai = I
	aG = W
	aH = X
	aI = ag
	a5 = a4
t:
	cq = m.G1
	bf = 0
	if base.B2i32(cq == bf)|base.B2i32(f == bf) != 0 {
		goto u
	}
v:
	cs = m.G1
	if cs == 0 {
		goto w
	}
	g = ai
	r = aG
	v = aH
	bh = aI
	G = a5
x:
	ct = m.G1
	if ct != 0 {
		goto y
	}
	aj = base.B2i32(r == 0)
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	s = aj
B:
	cw = m.G1
	if cw == 0 {
		goto C
	}
	am = g
	an = r
	aK = v
	a7 = G
D:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	N = am
	ao = an
	Z = aK
	a8 = a7
H:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	z = a8
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aq = N
	aL = ao
	aM = Z
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	cH = m.G1
	if cH == 0 {
		goto O
	}
	h = aq
	t = aL
	d = aM
	ar = s
	u = z
d:
	cI = m.G1
	if cI == 0 {
		goto P
	}
	as = ar
Q:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	O = as
S:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto T
	}
	P = base.B2i32(O == 10)
U:
	if P != 0 {
		goto V
	}
	bt = 1
W:
	if bt == 0 {
		y = t
		ay = O
		az = P
		aE = u
		goto g
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	i = O
Y:
	dK = m.G1
	if dK == 0 {
		goto Z
	}
	ab = t
	w = i
	x = P
aa:
	dR = m.G1
	if dR|x == 0 {
		goto ab
	}
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	b0 = u
ad:
	aT = ab
	A = b0
ae:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	ax = aT
ag:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	ac = ax
ai:
	dY = m.G1
	if dY == 0 {
		goto aj
	}
	y = ac
	ay = w
	az = x
	aE = A
g:
	dZ = m.G1
	if dZ == 0 {
		goto ak
	}
	aA = h
	aV = y
al:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
an:
	d3 = m.G1
	if d3 == 0 {
		goto ao
	}
	aW = aA
	aB = aV
	aX = ay
	aY = az
	a9 = aE
ap:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
	bM = aB
ar:
	D = aW
	E = bM
	Q = d
	R = aX
	S = aY
	T = a9
b:
	d7 = m.G1
	if d7 == 0 {
		goto as
	}
at:
	bN = D
	bO = E
	bP = Q
	bQ = R
	bR = S
	b1 = T
au:
	d8 = m.G1
	if d8 == 0 {
		goto av
	}
	bS = bN
	aZ = bO
	a0 = bP
	a1 = bQ
	a2 = bR
	ba = b1
aw:
	d9 = m.G1
	if d9 == 0 {
		goto ax
	}
	aC = bS
ay:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	ed = m.G1
	if ed == 0 {
		goto aB
	}
	bT = aC
	bU = aZ
	bV = a0
	bW = a1
	bX = a2
	b2 = ba
aC:
	ee = m.G1
	if ee == 0 {
		goto aD
	}
	a3 = bT
aE:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 11) != 0 {
		goto aF
	}
aG:
	ei = m.G1
	if ei == 0 {
		goto aH
	}
	m.StepsLeft = b
	return
m:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 32
	b8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	es = *(*int64)(unsafe.Add(a, uint32(C)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+4))
	I = b9
	W = ce
	X = ca
	bb = cb
	bc = cc
	e = cd
	a4 = es
	goto n
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = p
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = o
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 32
	m.StepsLeft = b
	return
o:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	f = cl
	goto p
q:
	cn = m.G0
	bd = cn + -64
	m.G0 = bd
	ag = base.B2i32(W&1 == 0)
	c = bd
	goto r
s:
	if ag != 0 {
		g = I
		r = W
		v = X
		bh = ag
		G = a4
		goto x
	}
	J = W >> 1
	aD = base.I64_extend_i32_s(J)
	*(*int64)(unsafe.Add(a, uint32(I))) = aD
	ah = 0
	if X == ah {
		D = I
		E = ah
		Q = X
		R = J
		S = e
		T = aD
		goto b
	}
	be = base.B2i32(0 <= J)
	if 0 <= J {
		D = I
		E = ah
		Q = be
		R = J
		S = e
		T = aD
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = cp
	aG = ah
	aH = be
	aI = J
	a5 = aD
	goto t
u:
	bg = 0
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16834566, bg)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		j = ai
		k = aG
		l = aH
		n = aI
		o = e
		q = a5
		p = bg
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aj = bh
	goto z
A:
	if aj != 0 {
		h = g
		t = r
		d = v
		ar = aj
		u = G
		goto d
	}
	bi = r & 2
	if bi != 0 {
		h = g
		t = r
		d = v
		ar = bi
		u = G
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	s = cv&31 - 4
	goto B
C:
	switch s {
	case 0:
	default:
		h = g
		t = r
		d = v
		ar = s
		u = G
		goto d
	case 6:
		N = g
		ao = r
		Z = v
		a8 = G
		goto H
	}
	B = *(*float64)(unsafe.Add(a, uint32(r+8)))
	if base.B2i32(v != 0)&base.F64_lt(B, float64(0)) != 0 {
		bS = g
		aZ = r
		a0 = v
		a1 = s
		a2 = e
		ba = G
		goto aw
	}
	ak = c + 48
	H = base.I64_reinterpret_f64(B)
	aJ = base.I32_wrap_i64(int64(uint64(H)>>52)) & 2047
	bj = aJ - 1023
	if 1075 <= uint32(aJ) {
		goto aI
	}
	if uint32(aJ) <= 1022 {
		goto aJ
	}
	bY = base.I64_extend_i32_u(bj)
	if H<<(uint(bY)%64)&4503599627370495 == 0 {
		goto aK
	}
	bZ = int64(-4503599627370496) >> (uint(bY) % 64) & H
	*(*int64)(unsafe.Add(a, uint32(ak))) = bZ
	b3 = base.F64_sub(B, base.F64_reinterpret_i64(bZ))
aL:
	U = b3
e:
	aF = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_ge(U, float64(0)) != 0 {
		goto aM
	}
	L = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(U, float64(-1e+09)), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	bl = base.B2i32(L <= 0)
	if L <= 0 {
		al = L
		Y = bl
		V = aF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1000000000 - L
	al = L
	Y = bl
	V = base.F64_add(aF, float64(-1))
f:
	a6 = base.I64_trunc_sat_f64_s(V)
	*(*int64)(unsafe.Add(a, uint32(g))) = a6
	bm = base.F64_eq(V, base.F64_trunc(V))
	if bm != 0 {
		bN = bm
		bO = al
		bP = Y
		bQ = s
		bR = e
		b1 = a6
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = B
	cx = *(*int32)(unsafe.Add(a, _consts[14]))
	am = cx
	an = c + 32
	aK = Y
	a7 = a6
	goto D
aI:
	*(*float64)(unsafe.Add(a, uint32(ak))) = B
	if base.B2i32(bj == 1024)&base.B2i32(H&4503599627370495 != 0) != 0 {
		b3 = B
		goto aL
	}
	U = base.F64_reinterpret_i64(H & int64(-9223372036854775807-1))
	goto e
aJ:
	*(*int64)(unsafe.Add(a, uint32(ak))) = H & int64(-9223372036854775807-1)
	U = B
	goto e
aK:
	*(*float64)(unsafe.Add(a, uint32(ak))) = B
	U = base.F64_reinterpret_i64(H & int64(-9223372036854775807-1))
	goto e
aM:
	K = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(U, float64(1e+09)), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	bk = base.B2i32(K < 1000000000)
	if K < 1000000000 {
		al = K
		Y = bk
		V = aF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K - 1000000000
	al = K
	Y = bk
	V = base.F64_add(aF, float64(1))
	goto f
E:
	m.StepsLeft = b - 1
	Fn1016(m, am, 16847446, an)
	a = m.M
	b = m.StepsLeft
	bn = 1
	cz = m.G1
	if cz == bn {
		j = am
		k = an
		l = aK
		n = s
		o = e
		q = a7
		p = bn
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	et = Fn2681(m, ao)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		j = N
		k = ao
		l = Z
		n = s
		o = e
		q = a8
		p = 2
		goto a
	}
	z = et
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(N))) = z
	ap = 0
	if Z == ap {
		D = N
		E = ap
		Q = Z
		R = s
		S = e
		T = z
		goto b
	}
	bo = base.B2i32(0 <= z)
	if 0 <= z {
		D = N
		E = ap
		Q = bo
		R = s
		S = e
		T = z
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = cE
	aL = ap
	aM = bo
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16834566, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		j = aq
		k = aL
		l = aM
		n = s
		o = e
		q = z
		p = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 3
	as = c + 60
	goto Q
R:
	cK = m.G1
	if cK == 2 {
		goto aN
	}
	au = t
	aN = 3585
	aO = 1
	aP = as
aO:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto aP
	}
	bp = 0
aQ:
	if base.B2i32(cT == 0)|base.B2i32(bp == 0) != 0 {
		goto aR
	}
	br = au
aS:
	c3 = m.G1
	if c3 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dd = m.G1
	if dd == 1 {
		j = h
		k = t
		l = d
		n = as
		o = e
		q = u
		p = 4
		goto a
	}
	O = bs
	goto S
aN:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(at)))
	cQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(at)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = cP
	aN = cQ
	aO = cR
	aP = cS
	goto aO
aU:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bq
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = aP
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	bs = 0
	goto h
aP:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bp = c0
	goto aQ
aR:
	bq = 0
	m.StepsLeft = b - 1
	c1 = Fn4928(m, au, aN, aO, aP, 10, bq)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aU
	}
	br = c1
	goto aS
aT:
	bs = br
	goto h
T:
	P = e
	goto U
V:
	bt = de
	goto W
X:
	dh = m.G1
	if dh == 2 {
		goto aV
	}
	aw = O
aW:
	do = m.G1
	dp = m.G1
	if dp == 2 {
		goto aX
	}
	bu = 0
aY:
	if base.B2i32(do == 0)|base.B2i32(bu == 0) != 0 {
		goto aZ
	}
	bv = aw
a0:
	dy = m.G1
	if dy == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dJ = m.G1
	if dJ == 1 {
		j = h
		k = t
		l = d
		n = O
		o = P
		q = u
		p = 5
		goto a
	}
	i = bx
	goto Y
aV:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aw = dn
	goto aW
a2:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + bw
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aw
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bw
	bx = 0
	goto i
aX:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bu = dv
	goto aY
aZ:
	m.StepsLeft = b - 1
	dw = Fn2847(m, aw, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto a2
	}
	bv = dw
	goto a0
a1:
	bx = bv
	goto i
Z:
	if i == 2 {
		y = t
		ay = i
		az = P
		aE = u
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if by&8192 != 0 {
		goto a3
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bz = dL
	aQ = dM
a4:
	bA = 2
	if aQ == 0 {
		aa = bA
		goto j
	}
	if aQ <= 0 {
		aa = bA
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bz+0)))
	aa = dN
j:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa
	bB = 1
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if bC&8192 != 0 {
		goto a5
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bD = dO
	aR = dP
a6:
	bE = 2
	if aR == 0 {
		aS = bE
		goto k
	}
	if aR <= bB {
		aS = bE
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	aS = dQ
k:
	ab = aa
	w = aS
	x = base.B2i32(aa&bB == 0)
	goto aa
a3:
	bz = i + 8
	aQ = int32(uint32(by)>>15) & 127
	goto a4
a5:
	bD = i + 8
	aR = int32(uint32(bC)>>15) & 127
	goto a6
ab:
	bF = ab >> 1
	aT = bF
	A = base.I64_extend_i32_s(bF)
	goto ae
ac:
	m.StepsLeft = b - 1
	eu = Fn2681(m, ab)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = h
		k = ab
		l = d
		n = w
		o = x
		q = u
		p = 6
		goto a
	}
	b0 = eu
	goto ad
af:
	*(*int64)(unsafe.Add(a, uint32(h))) = A
	if base.B2i32(d != 0)&base.B2i32(A < 0) != 0 {
		bT = h
		bU = aT
		bV = d
		bW = w
		bX = x
		b2 = A
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2000000001
	ax = c + 16
	goto ag
ah:
	bG = 1
	m.StepsLeft = b - 1
	dW = Fn5050(m, w, 42, bG, ax)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bG {
		j = h
		k = ax
		l = d
		n = w
		o = x
		q = A
		p = 7
		goto a
	}
	ac = dW
	goto ai
aj:
	if ac&1 == 0 {
		aW = h
		aB = ac
		aX = w
		aY = x
		a9 = A
		goto ap
	}
	D = h
	E = ac >> 1
	Q = d
	R = w
	S = x
	T = A
	goto b
ak:
	d0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if y == 0 {
		goto l
	}
	if y&3 != 0 {
		goto l
	}
	ad = y + 4
c:
	bI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bI != 0 {
		goto a7
	}
a8:
	aU = 0
a9:
	if d != 0 {
		goto ba
	}
	bL = 16842273
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	aA = d0
	aV = aU
	goto al
l:
	switch y {
	case 0:
		ad = 17863916
		goto c
	default:
	case 2:
		goto bc
	case 6:
		goto bd
	}
	if y&1 != 0 {
		goto be
	}
	bH = 17865128
bf:
	ad = bH
	goto c
bd:
	ad = 17863912
	goto c
bc:
	ad = 17863908
	goto c
be:
	bH = 17863836
	goto bf
a7:
	ae = bI
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(ae&3 == 0)&base.B2i32(bJ&8223 == 8194) != 0 {
		goto bh
	}
	if bJ&31 != 28 {
		aU = ae
		goto a9
	}
bh:
	bK = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if bK != 0 {
		ae = bK
		goto bg
	}
	goto a8
ba:
	bL = 16824703
	goto bb
am:
	m.StepsLeft = b - 1
	Fn1016(m, aA, 16801185, c)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		j = aA
		k = aV
		l = d
		n = ay
		o = az
		q = aE
		p = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	d5 = Fn2657(m, aB)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		j = aW
		k = aB
		l = d
		n = aX
		o = aY
		q = a9
		p = 9
		goto a
	}
	bM = d5
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = E
	goto at
av:
	m.G0 = c - -64
	m.StepsLeft = b
	return
ax:
	ea = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = ea
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1016(m, aC, 16834566, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = aC
		k = aZ
		l = a0
		n = a1
		o = a2
		q = ba
		p = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ef = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = ef
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1016(m, a3, 16834566, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = a3
		k = bU
		l = bV
		n = bW
		o = bX
		q = b2
		p = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cS, cT, cU, cV, cW, w, cX, cY, cZ, c0, c1, c2, c3, c4, c int32
	var ad, bs, aI, bt, v, r, s, c5, c6, c7, c8, c9, da, db, g, dc int32
	var bu, aJ, aK, t, dd, bv, de, df, d, dg, bw, ae, x, dh, af, di int32
	var N, dj, dk, dl, bx, dm, aL, dn, aM, do, dp, dq, aN, dr, aO, ds int32
	var dt, du, by, ag, dv, dw, ah, dx, bz, ai, y, dy, bA, dz, bB, bC int32
	var aP, dA, dB, dC, aj, dD, bD, ak, dE, bE, aQ, bF, O, F, G, dF int32
	var dG, dH, dI, aR, dJ, aS, dK, dL, dM, aT, dN, aU, dO, dP, dQ, bG int32
	var Q, H, u, dR, al, dS, aV, dT, dU, dV, dW, dX, bH, dY, dZ, am int32
	var bI, d0, d1, d2, d3, d4, d5, d6, bJ, d7, bK, I, bL, d8, d9, ea int32
	var bM, eb, ec, aW, ed, bN, ee, ef, eg, eh, ei, ej, ek, bO, el, em int32
	var en, bP, eo, bQ, ep, eq, P, er, bR, es, et, eu, ev, ew, bS, ex int32
	var ey, an, bT, ez, ao, eA, eB, eC, eD, eE, eF, eG, eH, bU, eI, eJ int32
	var aX, eK, bV, eL, eM, aY, eN, eO, eP, eQ, eR, eS, bW, eT, eU, eV int32
	var bX, eW, J, eX, eY, eZ, e0, ap, e1, bY, e2, e3, e4, e5, e6, e7 int32
	var e8, R, e9, fa, fb, fc, fd, fe, ff, bZ, fg, fh, fi, b0, b1, aZ int32
	var fj, b2, a0, fk, fl, b3, fm, fn, fo, fp, fq, fr, b4, fs, ft, fu int32
	var fv, fw, b5, fx, e, fy, b6, fz, fA, b7, fB, fC, K, B, z, fD int32
	var b8, fE, fF, fG, fH, fI, b9, fJ, fK, aq, ca, fL, ar, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, cb, fU, fV, a1, fW, cc, fX, fY, a2, fZ, f0 int32
	var f1, f2, f3, f4, cd, f5, f6, f7, ce, f8, C, f9, cf, ga, S, gb int32
	var gc, gd, ge, gf, T, gg, gh, gi, gj, gk, as, U, cg, ch, ci, gl int32
	var gm, gn, gp, gq, gr, gs, a3, gt, gu, cj, gv, gw, D, a4, gx, gy int32
	var gz, at, a5, gA, ck, cl, gB, gC, a6, gD, gE, gF, a7, a8, a9, gG int32
	var ba, gH, gI, gJ, cm, cn, co, cp, gK, gL, gM, gN, gO, gP, V, gQ int32
	var gR, gS, gT, gU, au, gV, gW, gX, gY, gZ, av, g0, g1, g2, g3, bb int32
	var bc, cq, aw, g4, g5, g6, g7, g8, g9, ha, cr, hb, hc, hd, bd, be int32
	var he, cs, hf, hg, ct, hh, hi, hj, hk, hl, hm, hn, ax, ho, hp, hq int32
	var cu, hr, bf, hs, W, ht, hu, ay, X, hv, hw, hx, Y, hy, Z, hz int32
	var cv, cw, hA, cx, cy, hB, hC, cz, cA, cB, cC, bg, cD, hD, L, cE int32
	var bh, bi, bj, bk, bl, hE, hF, cF, aa, cG, ab, cH, cI, bm, bn, az int32
	var hG, hH, hI, bo, aA, aB, aC, aD, aE, aF, hJ, hK, aG, hL, hM, hN int32
	var cJ, cK, cL, cM, cN, cO, cP, hO, hP, hQ, bp, bq, hR, hS, hT, h int32
	var i, j, k, l, n, o, p, hU, hV, hW, hX, hY, hZ, A, h0, h1 int32
	var h2 int32
	var h3, f, h4, ac, cQ, br, aH, cR, q int64
	_ = gH
	E = 0
	cS = m.G1
	if cS == 2 {
		goto u
	}
	c = l0
	ad = l1
	bs = E
	aI = E
	bt = E
	v = E
	r = E
	s = E
	f = 0
v:
	c5 = m.G1
	if c5 == 2 {
		goto w
	}
	g = E
x:
	dc = m.G1
	if dc == 0 {
		goto y
	}
	aK = bs
	t = bt
z:
	dd = m.G1
	bv = 0
	if base.B2i32(dd == bv)|base.B2i32(g == bv) != 0 {
		goto A
	}
	d = ad
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	ae = aK
	x = aI
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	af = ae
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	N = af
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
J:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	aL = N
L:
	dn = m.G1
	if dn == 0 {
		ag = aL
		goto e
	}
	aM = aL
M:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	aN = aM
O:
	dr = m.G1
	if dr == 0 {
		ag = aN
		goto e
	}
	aO = aN
P:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	by = aO
R:
	ag = by
e:
	dv = m.G1
	if dv == 0 {
		goto S
	}
	ah = ag
T:
	dx = m.G1
	if dx == 0 {
		goto U
	}
	ai = ah
	y = x
V:
	dy = m.G1
	if dy == 0 {
		goto W
	}
	aP = ai
X:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	aj = aP
Z:
	dD = m.G1
	if aj != 0 {
		goto aa
	}
	bD = 1
ab:
	if bD == 0 {
		Q = aj
		H = y
		u = v
		goto c
	}
	ak = aj
f:
	dE = m.G1
	if dE == 0 {
		goto ac
	}
	O = ak
	F = y
	G = v
ad:
	dF = m.G1
	if dF == 0 {
		goto ae
	}
af:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	aR = O
ah:
	dJ = m.G1
	if dJ == 0 {
		Q = aR
		H = F
		u = G
		goto c
	}
	aS = aR
ai:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	aT = aS
ak:
	dN = m.G1
	if dN == 0 {
		Q = aT
		H = F
		u = G
		goto c
	}
	aU = aT
al:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	bG = aU
an:
	Q = bG
	H = F
	u = G
c:
	dR = m.G1
	if dR != 0 {
		goto ao
	}
	al = t + 28
ap:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
	bQ = al
ar:
	ep = m.G1
	if ep == 0 {
		goto as
	}
	P = bQ
at:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(g == 9) != 0 {
		goto au
	}
	J = H
av:
	eX = m.G1
	if eX == 0 {
		goto aw
	}
	ap = P
ax:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 10) != 0 {
		goto ay
	}
	e = J
az:
	fy = m.G1
	if fy == 0 {
		goto aA
	}
	K = ap
	B = r
	z = s
aB:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 11) != 0 {
		goto aC
	}
	C = u
aD:
	f9 = m.G1
	if z != 0 {
		goto aE
	}
	cf = 1
aF:
	if cf != 0 {
		goto aG
	}
	W = d
aH:
	ht = m.G1
	if ht == 0 {
		goto aI
	}
	ay = W
	X = K
	ac = f
aJ:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(g == 14) != 0 {
		goto aK
	}
	Y = ay
aL:
	hy = m.G1
	if hy == 0 {
		goto aM
	}
	cB = c
aN:
	cC = cB
	bg = Y
	cD = X
	cQ = ac
aO:
	hD = m.G1
	if hD == 0 {
		goto aP
	}
	L = cC
	cE = bg
	bh = cD
	bi = e
	bj = C
	bk = B
	bl = z
	br = cQ
aQ:
	hE = m.G1
	if hE == 0 {
		goto aR
	}
	bn = L
	az = cE
aS:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(g == 15) != 0 {
		goto aT
	}
aU:
	hI = m.G1
	if hI == 0 {
		goto aV
	}
	bo = bn
	aA = az
	aB = bh
	aC = bi
	aD = bj
	aE = bk
	aF = bl
	aH = br
h:
	hJ = m.G1
	if hJ == 0 {
		goto aW
	}
	aG = bo
aX:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(g == 16) != 0 {
		goto aY
	}
aZ:
	hN = m.G1
	if hN == 0 {
		goto a0
	}
	cJ = aG
	cK = aA
	cL = aB
	cM = aC
	cN = aD
	cO = aE
	cP = aF
	cR = aH
a1:
	hO = m.G1
	if hO == 0 {
		goto a2
	}
	bp = cJ
	bq = cK
a3:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(g == 17) != 0 {
		goto a4
	}
a5:
	hT = m.G1
	if hT == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 40
	cW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	h3 = *(*int64)(unsafe.Add(a, uint32(w)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = cX
	ad = c4
	bs = cY
	aI = cZ
	bt = c0
	v = c1
	r = c2
	s = c3
	f = h3
	goto v
a:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = p
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = q
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 40
	m.StepsLeft = b
	return 0
w:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	g = db
	goto x
y:
	bu = m.G0
	aJ = bu - 32
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = ad
	aK = bu
	t = aJ
	goto z
A:
	m.StepsLeft = b - 1
	de = Fn1043(m, c, 17209152)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		h = c
		i = ad
		j = aK
		k = aI
		l = v
		n = r
		o = s
		q = f
		p = 0
		goto a
	}
	d = de
	goto B
C:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	ae = base.B2i32(bw&14336 == 6144)
	x = bw
	goto D
E:
	if ae != 0 {
		L = c
		cE = d
		bh = ae
		bi = x
		bj = v
		bk = r
		bl = s
		br = f
		goto aQ
	}
	af = x & 16384
	goto F
G:
	if af != 0 {
		ag = af
		goto e
	}
	N = int32(uint32(x)>>11)&7 - 1
	goto H
I:
	switch N {
	case 0:
	case 1:
		aM = N
		goto M
	default:
		aO = N
		goto P
	}
	goto J
K:
	m.StepsLeft = b - 1
	dl = Fn4560(m, c)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dm = m.G1
	if dm == bx {
		h = c
		i = d
		j = N
		k = x
		l = v
		n = r
		o = s
		q = f
		p = bx
		goto a
	}
	aL = dl
	goto L
N:
	m.StepsLeft = b - 1
	dp = Fn4578(m, c)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		h = c
		i = d
		j = aM
		k = x
		l = v
		n = r
		o = s
		q = f
		p = 2
		goto a
	}
	aN = dp
	goto O
Q:
	m.StepsLeft = b - 1
	dt = Fn4579(m, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = c
		i = d
		j = aO
		k = x
		l = v
		n = r
		o = s
		q = f
		p = 3
		goto a
	}
	by = dt
	goto R
S:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	ah = dw & 511
	goto T
U:
	if ah != 0 {
		Q = ah
		H = x
		u = v
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ai = base.B2i32(bz == 2)
	y = bz
	goto V
W:
	if ai != 0 {
		ak = ai
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, _consts[61]))
	dz = base.B2i32(y == bA)
	if y == bA {
		ak = dz
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, _consts[62]))
	bC = base.B2i32(y == bB)
	if y == bB {
		ak = bC
		goto f
	}
	aP = bC
	goto X
Y:
	m.StepsLeft = b - 1
	dB = Fn4639(m, y, c)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		h = c
		i = d
		j = aP
		k = y
		l = v
		n = r
		o = s
		q = f
		p = 4
		goto a
	}
	aj = dB
	goto Z
aa:
	bD = dD
	goto ab
ac:
	bE = d + 28
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	bF = aQ & 49151
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(bF)
	O = int32(uint32(aQ)>>11)&7 - 1
	F = aQ
	G = bF
	goto ad
ae:
	switch O {
	case 0:
	case 1:
		aS = O
		goto ai
	default:
		aU = O
		goto al
	}
	goto af
ag:
	m.StepsLeft = b - 1
	dH = Fn4560(m, c)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = c
		i = d
		j = O
		k = F
		l = G
		n = r
		o = s
		q = f
		p = 5
		goto a
	}
	aR = dH
	goto ah
aj:
	m.StepsLeft = b - 1
	dL = Fn4578(m, c)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		h = c
		i = d
		j = aS
		k = F
		l = G
		n = r
		o = s
		q = f
		p = 6
		goto a
	}
	aT = dL
	goto ak
am:
	m.StepsLeft = b - 1
	dP = Fn4579(m, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = c
		i = d
		j = aU
		k = F
		l = G
		n = r
		o = s
		q = f
		p = 7
		goto a
	}
	bG = dP
	goto an
ao:
	al = Q
	goto ap
aq:
	aV = 0
	dT = m.G1
	if dT == 2 {
		goto a7
	}
	am = al
	bI = aV
a8:
	d0 = m.G1
	if d0 == 2 {
		goto a9
	}
	bJ = aV
ba:
	d7 = m.G1
	if d7 == 0 {
		goto bb
	}
	I = bI
	bL = aV
bc:
	d8 = m.G1
	if d8 == 0 {
		goto bd
	}
be:
	ea = m.G1
	bM = 0
	if base.B2i32(ea == bM)|base.B2i32(bJ == bM) != 0 {
		goto bf
	}
	aW = I
bg:
	ed = m.G1
	if ed == 0 {
		goto bh
	}
bi:
	bN = aW
bj:
	ee = m.G1
	if ee == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		h = c
		i = d
		j = al
		k = H
		l = u
		n = r
		o = s
		q = f
		p = 8
		goto a
	}
	bQ = bP
	goto ar
a7:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 8
	dX = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(bH)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	am = dY
	bI = dZ
	goto a8
bl:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = am
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = I
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	bP = 0
	goto i
a9:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bJ = d6
	goto ba
bb:
	bK = *(*int32)(unsafe.Add(a, uint32(am)))
	I = bK
	bL = base.B2i32(bK == 0)
	goto bc
bd:
	if bL != 0 {
		goto j
	}
	if I&3 != 0 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d9&31 == 5 {
		bN = I
		goto bj
	}
j:
	goto be
bf:
	m.StepsLeft = b - 1
	eb = Fn2845(m, I, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bl
	}
	aW = eb
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(am))) = aW
	goto bi
bk:
	bP = bN
	goto i
as:
	eq = *(*int32)(unsafe.Add(a, uint32(t)+28))
	P = eq
	goto at
au:
	bR = 0
	es = m.G1
	if es == 2 {
		goto bm
	}
	an = P
	bT = bR
bn:
	ez = m.G1
	if ez != 0 {
		goto bo
	}
	ao = 0
bp:
	eA = m.G1
	eB = m.G1
	if eB == 2 {
		goto bq
	}
	bU = bR
br:
	if base.B2i32(eA == 0)|base.B2i32(bU == 0) != 0 {
		goto bs
	}
	aX = an
bt:
	eK = m.G1
	if eK == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eW = m.G1
	if eW == 1 {
		h = c
		i = d
		j = P
		k = H
		l = u
		n = r
		o = s
		q = f
		p = 9
		goto a
	}
	J = bX
	goto av
bv:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = an
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ao
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 8
	bX = 0
	goto k
bm:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 8
	ew = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bS)))
	ey = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	an = ex
	bT = ey
	goto bn
bo:
	ao = bT
	goto bp
bq:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bU = eH
	goto br
bs:
	m.StepsLeft = b - 1
	eI = Fn604(m, an)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bv
	}
	aX = eI
	goto bt
bu:
	if aX < 0 {
		aY = ao
		goto l
	}
	bV = aX & 16777215
	eL = *(*int32)(unsafe.Add(a, _consts[12]))
	if eL <= bV {
		aY = ao
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bV*12)+uint32(_consts[13])))
	aY = eM
l:
	bX = aY
	goto k
aw:
	eY = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if eY != 1 {
		bo = c
		aA = d
		aB = P
		aC = J
		aD = u
		aE = r
		aF = s
		aH = f
		goto h
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(J+71))))
	if eZ&1 != 0 {
		bo = c
		aA = d
		aB = P
		aC = J
		aD = u
		aE = r
		aF = s
		aH = f
		goto h
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ap = e0
	goto ax
ay:
	bY = 0
	e2 = m.G1
	if e2 == 2 {
		goto bw
	}
	R = ap
bx:
	e9 = m.G1
	if e9 == 2 {
		goto by
	}
	bZ = bY
bz:
	fg = m.G1
	fh = m.G1
	if fh != 0 {
		goto bA
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	b0 = fi & 8
bB:
	if b0 != 0 {
		goto bC
	}
	b1 = 1
bD:
	aZ = 0
	fj = m.G1
	if base.B2i32(fj == aZ)|base.B2i32(bZ == aZ) != 0 {
		goto bE
	}
	b2 = aZ
bF:
	if b2 != 0 {
		goto bG
	}
	b3 = R
bH:
	fm = m.G1
	if fm == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fx = m.G1
	if fx == 1 {
		h = c
		i = d
		j = ap
		k = J
		l = u
		n = r
		o = s
		q = f
		p = 10
		goto a
	}
	e = b5
	goto az
bw:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	R = e8
	goto bx
bJ:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = a0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + b4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = R
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + b4
	b5 = 0
	goto m
by:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bZ = ff
	goto bz
bA:
	b0 = bY
	goto bB
bC:
	b1 = fg
	goto bD
bE:
	b2 = b1
	goto bF
bG:
	a0 = 0
	m.StepsLeft = b - 1
	fk = Fn3985(m, a0, R, a0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bJ
	}
	b3 = fk
	goto bH
bI:
	b5 = b3
	goto m
aA:
	b6 = e + 12
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fz&32 != 0 {
		goto bK
	}
	b7 = b6
bL:
	fB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fC = *(*int32)(unsafe.Add(a, uint32(t)+28))
	K = fC
	B = b7
	z = fB
	goto aB
bK:
	fA = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = fA
	goto bL
aC:
	b8 = 0
	fE = m.G1
	if fE == 2 {
		goto bM
	}
	aq = K
	ca = b8
bN:
	fL = m.G1
	if fL != 0 {
		goto bO
	}
	ar = 0
bP:
	fM = m.G1
	fN = m.G1
	if fN == 2 {
		goto bQ
	}
	cb = b8
bR:
	if base.B2i32(fM == 0)|base.B2i32(cb == 0) != 0 {
		goto bS
	}
	a1 = aq
bT:
	fW = m.G1
	if fW == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f8 = m.G1
	if f8 == 1 {
		h = c
		i = d
		j = K
		k = e
		l = u
		n = B
		o = z
		q = f
		p = 11
		goto a
	}
	C = ce
	goto aD
bV:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aq
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ar
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 8
	ce = 0
	goto n
bM:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 8
	fI = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	fK = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	aq = fJ
	ca = fK
	goto bN
bO:
	ar = ca
	goto bP
bQ:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cb = fT
	goto bR
bS:
	m.StepsLeft = b - 1
	fU = Fn604(m, aq)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bV
	}
	a1 = fU
	goto bT
bU:
	if a1 < 0 {
		a2 = ar
		goto o
	}
	cc = a1 & 16777215
	fX = *(*int32)(unsafe.Add(a, _consts[12]))
	if fX <= cc {
		a2 = ar
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cc*12)+uint32(_consts[13])))
	a2 = fY
o:
	ce = a2
	goto n
aE:
	cf = f9
	goto aF
aG:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(g == 12) != 0 {
		goto bW
	}
bX:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(g == 13) != 0 {
		goto bY
	}
	bf = d
bZ:
	hs = m.G1
	if hs == 0 {
		cC = c
		bg = bf
		cD = K
		cQ = f
		goto aO
	}
	W = bf
	goto aH
bW:
	S = 0
	gb = m.G1
	if gb == 2 {
		goto b0
	}
	as = 16830612
	U = S
	cg = S
	ch = S
	ci = S
b1:
	gl = m.G1
	if gl == 2 {
		goto b2
	}
	a3 = S
b3:
	gt = m.G1
	if gt == 0 {
		goto b4
	}
	D = cg
	a4 = ch
b5:
	gx = m.G1
	if gx == 0 {
		goto b6
	}
	at = a4
	a5 = ci
b7:
	gA = m.G1
	ck = 0
	if base.B2i32(gA == ck)|base.B2i32(a3 == ck) != 0 {
		goto b8
	}
	a6 = U
b9:
	gD = m.G1
	if gD == 0 {
		goto ca
	}
	a7 = as
	a8 = a6
	a9 = at
cb:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(a3 == 1) != 0 {
		goto cc
	}
p:
	gJ = m.G1
	if gJ == 0 {
		goto cd
	}
q:
	gT = m.G1
	if gT == 1 {
		h = c
		i = d
		j = K
		k = e
		l = C
		n = B
		o = z
		q = f
		p = 12
		goto a
	}
	goto bX
b0:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 20
	gf = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(T)))
	gh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	as = gg
	U = gk
	cg = gh
	ch = gi
	ci = gj
	goto b1
r:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cp
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a5
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 20
	goto q
b2:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	a3 = gs
	goto b3
b4:
	gu = m.G0
	cj = gu - 16
	m.G0 = cj
	m.StepsLeft = b - 1
	gv = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	D = cj
	a4 = base.B2i32(gw&-3 == 0)
	goto b5
b6:
	if a4 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = U
	m.StepsLeft = b - 1
	gy = Fn5106(m, D+8)
	a = m.M
	b = m.StepsLeft
	gz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	at = gy
	a5 = gz
	goto b7
b8:
	cl = 0
	m.StepsLeft = b - 1
	gB = Fn1023(m, cl, at, a5, as, U)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cm = as
		cn = U
		co = at
		cp = cl
		goto r
	}
	a6 = gB
	goto b9
ca:
	gE = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a6
	gF = *(*int32)(unsafe.Add(a, _consts[64]))
	a7 = gE
	a8 = gF
	a9 = D + 12
	goto cb
cc:
	ba = 1
	m.StepsLeft = b - 1
	gH = Fn5004(m, a7, a8, ba, a9)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == ba {
		cm = a7
		cn = a8
		co = a9
		cp = ba
		goto r
	}
	goto p
cd:
	m.G0 = D + 16
	goto q
bY:
	au = 0
	gV = m.G1
	if gV == 2 {
		goto ce
	}
	bb = au
	bc = C
	cq = au
	aw = au
cf:
	g4 = m.G1
	if g4 == 2 {
		goto cg
	}
	cr = au
ch:
	hb = m.G1
	if hb == 0 {
		goto ci
	}
	bd = bc
	be = cq
cj:
	he = m.G1
	cs = 0
	if base.B2i32(he == cs)|base.B2i32(cr == cs) != 0 {
		goto ck
	}
	ct = aw
cl:
	hh = m.G1
	if hh == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hr = m.G1
	if hr == 1 {
		h = c
		i = d
		j = K
		k = e
		l = C
		n = B
		o = z
		q = f
		p = 13
		goto a
	}
	bf = cu
	goto bZ
ce:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 16
	gZ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(av)))
	g1 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bb = g1
	bc = g2
	cq = g3
	aw = g0
	goto cf
cn:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = be
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 16
	cu = 0
	goto s
cg:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cr = ha
	goto ch
ci:
	hc = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	hd = Fn600(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = hd
	be = hc
	goto cj
ck:
	m.StepsLeft = b - 1
	hf = Fn4007(m, be, aw, bb, bd)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto cn
	}
	ct = hf
	goto cl
cm:
	cu = ct
	goto s
aI:
	h4 = *(*int64)(unsafe.Add(a, uint32(W)))
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(W+28))))
	ay = base.B2i32(hu&14336 == 2048)
	X = W + 8
	ac = h4
	goto aJ
aK:
	m.StepsLeft = b - 1
	hw = Fn4644(m, B, z, C, c, X, ac, ay)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		h = c
		i = ay
		j = X
		k = e
		l = C
		n = B
		o = z
		q = ac
		p = 14
		goto a
	}
	Y = hw
	goto aL
aM:
	Z = *(*int32)(unsafe.Add(a, uint32(t)+28))
	hz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if hz != 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv&8192 == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cw&530432 != 4096 {
		goto b
	}
	if cv&262144 != 0 {
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if hA != e {
		goto b
	}
	cx = cw & -530433
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	cy = 16
	hB = *(*int32)(unsafe.Add(a, uint32(e+cy)))
	*(*int32)(unsafe.Add(a, uint32(Z+cy))) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC&1073741824 | cx
	if e == 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz&31 == 27 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz & -1073754113
g:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
b:
	cA = base.B2i32(Y == 0)
	if Y == 0 {
		cJ = cA
		cK = Y
		cL = X
		cM = e
		cN = C
		cO = B
		cP = z
		cR = ac
		goto a1
	}
	cB = cA
	goto aN
aP:
	m.G0 = t + 32
	m.StepsLeft = b
	return bg
aR:
	hF = *(*int32)(unsafe.Add(a, _consts[30]))
	if L == 0 {
		goto t
	}
	if L&3 != 0 {
		goto t
	}
	aa = L + 4
d:
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cG != 0 {
		goto co
	}
cp:
	bm = 0
cq:
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	bn = bm
	az = hF
	goto aS
t:
	switch L {
	case 0:
		aa = 17863916
		goto d
	default:
	case 2:
		goto cr
	case 6:
		goto cs
	}
	if L&1 != 0 {
		goto ct
	}
	cF = 17865128
cu:
	aa = cF
	goto d
cs:
	aa = 17863912
	goto d
cr:
	aa = 17863908
	goto d
ct:
	cF = 17863836
	goto cu
co:
	ab = cG
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(ab&3 == 0)&base.B2i32(cH&8223 == 8194) != 0 {
		goto cw
	}
	if cH&31 != 28 {
		bm = ab
		goto cq
	}
cw:
	cI = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if cI != 0 {
		ab = cI
		goto cv
	}
	goto cp
aT:
	m.StepsLeft = b - 1
	Fn1016(m, az, 16922462, t)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		h = bn
		i = az
		j = bh
		k = bi
		l = bj
		n = bk
		o = bl
		q = br
		p = 15
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	hK = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = hK
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1016(m, aG, 16832496, 0)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		h = aG
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		q = aH
		p = 16
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	hP = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hP
	hQ = *(*int32)(unsafe.Add(a, _consts[2]))
	bp = t + 16
	bq = hQ
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1016(m, bq, 16922696, bp)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		h = bp
		i = bq
		j = cL
		k = cM
		l = cN
		n = cO
		o = cP
		q = cR
		p = 17
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4634(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, b7, b8, b9, ca, cb, E, cc, cd, ce, cf, c, a8, a9, ba, cg int32
	var ch, ci, cj, ck, cl, cm, f, cn, co, bb, bc, y, d, P, cp, bd int32
	var ad, cq, be, bf, cr, cs, Q, ct, cu, bg, cv, ae, cw, bh, bi, af int32
	var ag, cx, cy, cz, R, e, cA, cB, cC, cD, cE, bj, bk, S, cF, cG int32
	var cH, cI, cJ, cK, cL, az, cM, F, cN, cO, cP, cQ, cR, cS, cT, bl int32
	var T, bm, cU, cV, cW, cX, bn, aA, cY, cZ, bo, ah, bp, bq, aB, ai int32
	var c0, c1, c2, c3, c4, br, q, aC, c5, c6, bs, c7, c8, n, bt, bu int32
	var c9, bv, bw, bx, o, aD, da, aE, db, dc, dd, de, df, aF, dg, dh int32
	var di, aj, G, by, dj, dk, dl, dm, dn, do, dp, bz, dq, dr, bA, H int32
	var ds, bB, dt, du, z, dv, bC, bD, dw, dx, aG, bE, ak, aH, U, aI int32
	var bF, bG, dy, aJ, dz, bH, aK, dA, dB, dC, dD, dE, dF, aL, dG, dH int32
	var dI, bI, dJ, al, dK, dL, am, dM, V, dN, dO, dP, dQ, dR, t, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, W, aM, aN, aO, aP, aQ, bJ, aR int32
	var aS, d1, d2, d3, d4, d5, d6, d7, aT, d8, d9, aU, A, ea, bK, eb int32
	var ec, aV, ed, bL, bM, B, bN, aW, aX, aY, ee, ef, aZ, a0, a1, an int32
	var a2, a3, eg, eh, bO, ei, bP, ej, bQ, bR, bS, bT, ek, el, em, en int32
	var eo, ep, u, eq, er, es, bU, et, I, eu, bV, ev, bW, r, v, ew int32
	var J, K, ex, ey, ao, ap, aq, ez, bX, a4, bY, eA, eB, a5, eC, eD int32
	var eE, g, h, i, j, eF, eG, eH, eI, eJ, eK, L, eL, eM, eN int32
	var bZ, eO, eP, C, w, eQ, a6, X, eR, p, eS, ar, eT, as, eU, Y int64
	var eV, b0, at, eW, Z, eX, a7, au, N, eY, av, eZ, s, e0, O, aa int64
	var aw, b1, ax, b2, x, b3, D, e1, b4, ab, ay, b5, b6, k, l int64
	ac = 0
	bZ = 0
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	c = l0
	a8 = ac
	a9 = ac
	ba = ac
	C = bZ
	w = bZ
m:
	cg = m.G1
	if cg == 2 {
		goto n
	}
	f = ac
o:
	cn = m.G1
	if cn == 0 {
		goto p
	}
	y = a8
	d = a9
	P = ba
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	ad = P
s:
	cq = m.G1
	be = 0
	if base.B2i32(cq == be)|base.B2i32(f == be) != 0 {
		goto t
	}
	Q = ad
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	ae = y
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	bi = ae
y:
	af = bi
	ag = Q
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	a6 = C
B:
	cz = m.G1
	if cz == 0 {
		ao = c
		ap = af
		aq = ag
		ab = a6
		ay = w
		goto d
	}
	R = af
	e = ag
	X = a6
f:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	p = X
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	S = R
	ar = w
H:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	as = ar
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 6) != 0 {
		goto K
	}
	Y = as
L:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 7) != 0 {
		goto M
	}
	az = S
N:
	cM = m.G1
	if cM != 0 {
		goto O
	}
	F = base.B2i32(0 <= az)
P:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	at = Y
R:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 8) != 0 {
		goto S
	}
	Z = at
T:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 9) != 0 {
		goto U
	}
	a7 = p
V:
	cS = m.G1
	if cS == 0 {
		ao = c
		ap = F
		aq = e
		ab = a7
		ay = Z
		goto d
	}
	au = a7
	N = Z
W:
	cT = m.G1
	if cT != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	T = bl
	bm = base.B2i32(bl&1 == 0)
Y:
	cU = m.G1
	if bm|cU == 0 {
		goto Z
	}
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 10) != 0 {
		goto aa
	}
	bn = T
ab:
	aA = bn
ac:
	cY = m.G1
	if cY == 0 {
		goto ad
	}
	ai = aA
	av = au
ae:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
	s = av
ag:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 12) != 0 {
		goto ah
	}
	O = N
ai:
	c4 = m.G1
	if c4 == 0 {
		goto aj
	}
	q = c
	aC = ai
ak:
	c5 = m.G1
	if c5 == 0 {
		goto al
	}
	o = q
	aD = aC
am:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 13) != 0 {
		goto an
	}
	al = aD
ao:
	dK = m.G1
	if dK == 0 {
		goto ap
	}
	am = al
	aa = s
aq:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 14) != 0 {
		goto ar
	}
	I = am
as:
	eu = m.G1
	if eu == 0 {
		goto at
	}
	r = o
	v = I
	x = aa
b:
	ew = m.G1
	if ew != 0 {
		goto au
	}
	b3 = base.I64_extend_i32_u(r)
av:
	J = r
	K = v
	D = b3
c:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 15) != 0 {
		goto aw
	}
	b4 = D
ax:
	ao = J
	ap = K
	aq = e
	ab = b4
	ay = O
d:
	ez = m.G1
	if ez == 0 {
		goto ay
	}
	bX = ao
	a4 = ap
	bY = aq
	b5 = ab
	b6 = ay
az:
	eA = m.G1
	if eA == 0 {
		goto aA
	}
	a5 = bX
aB:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 16) != 0 {
		goto aC
	}
aD:
	eE = m.G1
	if eE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 32
	cb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	cd = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eO = *(*int64)(unsafe.Add(a, uint32(E)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eP = *(*int64)(unsafe.Add(a, uint32(E)+8))
	c = cc
	a8 = cf
	a9 = cd
	ba = ce
	C = eP
	w = eO
	goto m
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = j
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(L)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = i
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 32
	m.StepsLeft = b
	return 0
n:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	f = cm
	goto o
p:
	co = m.G0
	bb = co - 96
	m.G0 = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	y = bc
	d = bb
	P = base.B2i32(bc&1 == 0)
	goto q
r:
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
		ad = d + 16
		goto s
	}
	bd = base.B2i32(y < 3945)
	if y < 3945 {
		af = bd
		ag = P
		goto z
	}
	R = bd
	e = P
	X = C
	goto f
t:
	bf = 1
	m.StepsLeft = b - 1
	cr = Fn5050(m, 3945, 135, bf, ad)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == bf {
		g = c
		h = y
		i = ad
		k = C
		l = w
		j = 0
		goto a
	}
	Q = cr
	goto u
v:
	m.StepsLeft = b - 1
	cu = Fn355(m, Q, 3945, y)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cv = m.G1
	if cv == bg {
		g = c
		h = y
		i = Q
		k = C
		l = w
		j = bg
		goto a
	}
	ae = cu
	goto w
x:
	bh = base.B2i32(ae <= 0)
	if ae <= 0 {
		R = bh
		e = Q
		X = C
		goto f
	}
	bi = bh
	goto y
A:
	m.StepsLeft = b - 1
	eQ = Fn4664(m, c)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = c
		h = af
		i = ag
		k = C
		l = w
		j = 2
		goto a
	}
	a6 = eQ
	goto B
C:
	m.StepsLeft = b - 1
	Fn4662(m)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = c
		h = R
		i = e
		k = X
		l = w
		j = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	eR = Fn4664(m, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = c
		h = R
		i = e
		k = X
		l = w
		j = 4
		goto a
	}
	p = eR
	goto F
G:
	bj = *(*int32)(unsafe.Add(a, _consts[65]))
	bk = base.B2i32(bj == 0)
	if bj == 0 {
		ao = c
		ap = bk
		aq = e
		ab = p
		ay = w
		goto d
	}
	eS = *(*int64)(unsafe.Add(a, _consts[66]))
	S = bk
	ar = eS
	goto H
I:
	m.StepsLeft = b - 1
	eT = Fn4556(m, ar)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = c
		h = S
		i = e
		k = p
		l = ar
		j = 5
		goto a
	}
	as = eT
	goto J
K:
	m.StepsLeft = b - 1
	eU = Fn4557(m, as, 2000000001)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		g = c
		h = S
		i = e
		k = p
		l = as
		j = 6
		goto a
	}
	Y = eU
	goto L
M:
	m.StepsLeft = b - 1
	cK = Fn4637(m, Y, p)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = c
		h = S
		i = e
		k = p
		l = Y
		j = 7
		goto a
	}
	az = cK
	goto N
O:
	F = az
	goto P
Q:
	if F != 0 {
		au = p
		N = Y
		goto W
	}
	eV = int64(*(*int32)(unsafe.Add(a, _consts[65])))
	b0 = 1
	at = eV<<(uint(b0)%64) | b0
	goto R
S:
	m.StepsLeft = b - 1
	eW = Fn4557(m, at, 2000000001)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = c
		h = F
		i = e
		k = p
		l = at
		j = 8
		goto a
	}
	Z = eW
	goto T
U:
	m.StepsLeft = b - 1
	eX = Fn4558(m, p, Z)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = c
		h = F
		i = e
		k = p
		l = Z
		j = 9
		goto a
	}
	a7 = eX
	goto V
X:
	T = F
	bm = e
	goto Y
Z:
	aA = T >> 1
	goto ac
aa:
	m.StepsLeft = b - 1
	cW = Fn2657(m, T)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = c
		h = T
		i = e
		k = au
		l = N
		j = 10
		goto a
	}
	bn = cW
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aA - 1900
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	bo = 63
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cZ & bo
	ah = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bp = 31
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = int32(uint32(ah)>>13) & bp
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = int32(uint32(ah)>>18) & bp
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = int32(uint32(ah)>>23) & bo
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = int32(uint32(ah)>>9)&15 - bq
	m.StepsLeft = b - 1
	aB = Fn4670(m, d+40, bq, d+32)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		bX = c
		a4 = aB
		bY = e
		b5 = au
		b6 = N
		goto az
	}
	eY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	ai = aB
	av = eY
	goto ae
af:
	m.StepsLeft = b - 1
	eZ = Fn4556(m, av)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		g = c
		h = ai
		i = e
		k = av
		l = N
		j = 11
		goto a
	}
	s = eZ
	goto ag
ah:
	m.StepsLeft = b - 1
	e0 = Fn4557(m, s, 2000000001)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = c
		h = ai
		i = e
		k = s
		l = N
		j = 12
		goto a
	}
	O = e0
	goto ai
aj:
	br = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = br
	aC = base.B2i32(br == 0)
	goto ak
al:
	if aC != 0 {
		n = q
		goto e
	}
	if q&3 != 0 {
		n = q
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c6&31 != 15 {
		n = q
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q+12)))
	c7 = base.B2i32(bs != 3)
	if bs != 3 {
		r = q
		v = c7
		x = s
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	n = c8
e:
	bt = 0
	bu = base.B2i32(n&1 == bt)
	if bu == bt {
		goto aF
	}
	c9 = base.B2i32(n == 0)
	if n == 0 {
		r = n
		v = c9
		x = s
		goto b
	}
	bv = n & 2
	if bv != 0 {
		r = n
		v = bv
		x = s
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = base.B2i32(bw&31 != 10)
	if bw&31 != 10 {
		r = n
		v = bx
		x = s
		goto b
	}
	o = n
	aD = bx
	goto am
aF:
	J = n
	K = bu
	D = base.I64_extend_i32_s(n)
	goto c
an:
	aE = 0
	db = m.G1
	if db == 2 {
		goto aG
	}
	aj = o
	G = aE
	by = aE
aH:
	dj = m.G1
	if dj == 2 {
		goto aI
	}
	bz = aE
aJ:
	dq = m.G1
	if dq == 0 {
		goto aK
	}
	H = by
aL:
	ds = m.G1
	bB = 0
	if base.B2i32(ds == bB)|base.B2i32(bz == bB) != 0 {
		goto aM
	}
	z = aj
aN:
	dv = m.G1
	if dv == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dJ = m.G1
	if dJ == 1 {
		g = o
		h = aD
		i = e
		k = s
		l = O
		j = 13
		goto a
	}
	al = bI
	goto ao
aG:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(aF)))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aj = dg
	G = di
	by = dh
	goto aH
aP:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aj
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = H
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bI = 0
	goto g
aI:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bz = dp
	goto aJ
aK:
	dr = m.G0
	bA = dr - 16
	m.G0 = bA
	H = bA
	goto aL
aM:
	m.StepsLeft = b - 1
	dt = Fn2849(m, aj)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aP
	}
	z = dt
	goto aN
aO:
	if z&1 != 0 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if bD&16384 == 0 {
		goto aR
	}
	aG = z + 8
	bE = int32(uint32(bD)>>15) & 7
aS:
	ak = aG
	aH = bE<<2 + aG
aT:
	U = aH
	aI = ak - aH
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= uint32(ak) {
		goto aV
	}
	bF = 4
	bG = U - bF
	dy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dy == 0 {
		U = bG
		aI = aI + bF
		goto aU
	}
aV:
	if U == ak {
		goto aW
	}
	dz = *(*int32)(unsafe.Add(a, uint32(U-4)))
	bH = base.I32_clz(dz)
	if G != 0 {
		goto aX
	}
aY:
	aK = 0 - (aI + int32(uint32(bH)>>3))
h:
	m.G0 = H + 16
	bI = aK
	goto g
aQ:
	bC = z >> 31
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = z>>1 ^ bC - bC
	ak = H + 12
	aH = H + 16
	goto aT
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(z+12)))
	dx = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aG = dw
	bE = dx
	goto aS
aW:
	aJ = 0
	if G == aJ {
		aK = aJ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	aK = aJ
	goto h
aX:
	*(*int32)(unsafe.Add(a, uint32(G))) = bH & 7
	goto aY
ap:
	dL = base.B2i32(8 < uint32(al))
	if 8 < uint32(al) {
		r = o
		v = dL
		x = s
		goto b
	}
	am = d + 88
	aa = 1
	goto aq
ar:
	V = 0
	dN = m.G1
	if dN == 2 {
		goto aZ
	}
	W = o
	aM = am
	aN = 1
	aO = 8
	aP = V
	aQ = 64
	bJ = V
	aR = V
	aS = V
a0:
	d1 = m.G1
	if d1 == 2 {
		goto a1
	}
	aT = V
a2:
	d8 = m.G1
	if d8 == 0 {
		goto a3
	}
	A = bJ
a4:
	ea = m.G1
	bK = 0
	if base.B2i32(ea == bK)|base.B2i32(aT == bK) != 0 {
		goto a5
	}
	aV = W
a6:
	ed = m.G1
	if ed == 0 {
		goto a7
	}
	an = aV
	a2 = aR
	a3 = aS
a8:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aT == 1) != 0 {
		goto a9
	}
	bP = an
ba:
	ej = m.G1
	if ej == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	et = m.G1
	if et == 1 {
		g = o
		h = am
		i = e
		k = aa
		l = O
		j = 14
		goto a
	}
	I = bU
	goto as
aZ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 36
	dR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(t)))
	dT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	W = dS
	aM = d0
	aN = dT
	aO = dU
	aP = dV
	aQ = dW
	bJ = dX
	aR = dY
	aS = dZ
	goto a0
j:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bT
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bR
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bS
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 36
	bU = 0
	goto i
a1:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aT = d7
	goto a2
a3:
	d9 = m.G0
	aU = d9 - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = W
	A = aU
	goto a4
a5:
	m.StepsLeft = b - 1
	eb = Fn2849(m, W)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bQ = W
		bR = aR
		bS = aS
		bT = 0
		goto j
	}
	aV = eb
	goto a6
a7:
	bL = A + 12
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bL))) = aV
	bM = 1
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B&bM != 0 {
		goto bc
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if aX&8192 != 0 {
		goto bd
	}
	aY = -1
be:
	if aX&16384 == 0 {
		goto bf
	}
	aZ = int32(uint32(aX)>>15) & 7
	a0 = aY
	a1 = B + 8
k:
	an = a1
	a2 = aZ
	a3 = a0
	goto a8
bc:
	bN = 1
	aW = B >> 31
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B>>(uint(bN)%32) ^ aW - aW
	aZ = bM
	a0 = aW | bN
	a1 = A + 8
	goto k
bd:
	aY = 1
	goto be
bf:
	ee = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ef = *(*int32)(unsafe.Add(a, uint32(B+12)))
	aZ = ee
	a0 = aY
	a1 = ef
	goto k
a9:
	m.StepsLeft = b - 1
	eh = Fn362(m, a3, an, a2, aM, aN, aO, aP, aQ)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ei = m.G1
	if ei == bO {
		bQ = an
		bR = a2
		bS = a3
		bT = bO
		goto j
	}
	bP = eh
	goto ba
bb:
	m.G0 = A + 16
	bU = bP
	goto i
at:
	switch I + 1 {
	case 0:
		goto bg
	case 1:
		J = o
		K = I
		D = aa
		goto c
	default:
	}
	ev = base.B2i32(I != 1)
	if I != 1 {
		r = o
		v = ev
		x = aa
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(d)+88))
	bW = base.B2i32(4611686018427387903 < uint64(ax))
	if 4611686018427387903 < uint64(ax) {
		r = o
		v = bW
		x = ax
		goto b
	}
	b2 = 1
	J = o
	K = bW
	D = ax<<(uint(b2)%64) | b2
	goto c
bg:
	aw = *(*int64)(unsafe.Add(a, uint32(d)+88))
	bV = base.B2i32(4611686018427387904 < uint64(aw))
	if 4611686018427387904 < uint64(aw) {
		r = o
		v = bV
		x = aw
		goto b
	}
	b1 = 1
	J = o
	K = bV
	D = b1 - aw<<(uint(b1)%64)
	goto c
au:
	b3 = x
	goto av
aw:
	m.StepsLeft = b - 1
	e1 = Fn4558(m, O, D)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		g = J
		h = K
		i = e
		k = D
		l = O
		j = 15
		goto a
	}
	b4 = e1
	goto ax
ay:
	m.G0 = d + 96
	m.StepsLeft = b
	return ab
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	eB = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = eB
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1016(m, a5, 16804314, d)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = a5
		h = a4
		i = bY
		k = b5
		l = b6
		j = 16
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cR, cS, cT, cU, cV, B, cW, cX, cY, cZ, c0, c1, u, f, bt int32
	var bu, bv, aC, c2, c3, c4, c5, c6, c7, c8, J, c9, da, bw, db, c int32
	var C, dc, dd, Z, de, aa, df, bx, D, dg, dh, di, dj, dk, E, dl int32
	var dm, dn, do, dp, dq, aD, by, bz, bA, bB, bC, dr, ds, dt, du, dv int32
	var dw, dx, bD, dy, bE, bF, dz, dA, K, bG, L, N, dB, dC, bH, bI int32
	var dD, dE, aE, bJ, dF, aF, aG, aH, dG, dH, bK, dI, bL, aI, aJ, dJ int32
	var bM, dK, dL, dM, dN, dO, dP, dQ, dR, bN, dS, bO, dT, dU, dV, dW int32
	var dX, dY, F, dZ, d0, d1, d2, bP, d3, aK, bQ, ab, aL, bR, bS, aM int32
	var bT, bU, aN, bV, bW, aO, bX, bY, d4, aP, d5, bZ, aQ, d6, b0, d7 int32
	var O, aR, d8, d9, P, Q, R, ea, eb, b1, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, i, el, em, en, eo, ep, eq, er, es, v, w, b2, b3 int32
	var S, aS, ac, T, et, eu, ev, ew, ex, ey, ez, g, eA, eB, b4, eC int32
	var d, x, eD, b5, b6, eE, eF, eG, eH, eI, aT, eJ, eK, eL, ad, aU int32
	var b7, eM, eN, eO, eP, eQ, eR, eS, b8, eT, eU, aV, eV, b9, ca, eW int32
	var eX, cb, eY, eZ, e0, e1, e2, e3, e4, aW, e5, e6, e7, cc, e8, h int32
	var e9, ae, fa, fb, fc, fd, fe, aX, ff, fg, fh, cd, ce, cf, fi, fj int32
	var fk, fl, fm, fn, fo, af, fp, fq, fr, fs, U, V, ag, ft, cg, fu int32
	var ch, fv, fw, aY, fx, ah, fy, fz, ci, fA, G, fB, cj, aZ, fC, fD int32
	var fE, ck, fF, a0, a1, a2, fG, fH, fI, fJ, fK, fL, a3, fM, fN, fO int32
	var a4, cl, fP, j, fQ, cm, cn, fR, fS, fT, fU, fV, a5, fW, fX, fY int32
	var ai, a6, co, fZ, f0, f1, f2, f3, f4, f5, cp, f6, f7, a7, f8, cq int32
	var a8, f9, ga, cr, gb, gc, gd, ge, gf, gg, gh, a9, gi, gj, gk, cs int32
	var gl, y, gm, gn, z, gp, gq, gr, ba, gs, gt, gu, gv, aj, W, X int32
	var gw, gx, gy, gz, gA, ak, gB, gC, gD, ct, gE, gF, Y, al, gG, cu int32
	var gH, am, gI, an, bb, ao, bc, gJ, gK, gL, bd, gM, gN, cv, be, cw int32
	var cx, gO, gP, gQ, gR, gS, gT, gU, gV, bf, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, cy, g4, g5, g6, g7, g8, g9, ha, cz, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, k, l, n, o, p, q, r, s, hk, hl, hm, hn int32
	var ho, hp, t, hq, hr, hs, cA, cB, ht, bg, hu, H, hv, hw, ap, aq int32
	var hx, hy, hz, hA, hB, hC, bh, hD, hE, hF, ar, bi, bj, hG, hH, hI int32
	var hJ, hK, hL, hM, bk, hN, cC, cD, hO, hP, as, hQ, hR, cE, hS, cF int32
	var hT, cG, cH, hU, hV, hW, hX, hY, hZ, bl, h0, h1, h2, cI, h3, at int32
	var h4, h5, h6, bm, bn, h7, h8, h9, ia, ib, ic, bo, id, ie, ig, au int32
	var bp, bq, ih, ii, ij, ik, il, im, in, br, io, cJ, cK, ip, iq, av int32
	var ir, is, cL, it, cM, iu, cN, cO, iv, iw, ix, iy, iz, iA, bs, iB int32
	var iC, iD, cP, iE, cQ, iF, A, iG, aw, ax, ay, az, aA, aB, iH, iI int32
	var iJ, iK, iL, iM, I, iN, iO, iP int32
	_ = dK
	e = 0
	cR = m.G1
	if cR == 2 {
		goto t
	}
	u = l0
	f = l1
	bt = e
	bu = e
	bv = e
	aC = e
u:
	c2 = m.G1
	if c2 == 2 {
		goto v
	}
	J = e
w:
	c9 = m.G1
	if c9 == 0 {
		goto x
	}
	c = bt
	C = bu
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	Z = bv
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	aa = Z
C:
	df = m.G1
	bx = 0
	if base.B2i32(df == bx)|base.B2i32(J == bx) != 0 {
		goto D
	}
E:
	bP = aa
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	P = C
	Q = bP
	R = aC
H:
	ea = m.G1
	if ea == 0 {
		goto I
	}
J:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(J == 1) != 0 {
		goto K
	}
	bg = P
L:
	hu = m.G1
	if hu == 0 {
		A = bg
		goto b
	}
	H = bg
i:
	hv = m.G1
	if hv == 0 {
		goto M
	}
	ap = u
	aq = f
N:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(J == 2) != 0 {
		goto O
	}
	at = ap
P:
	h4 = m.G1
	if h4 == 0 {
		goto Q
	}
	bm = at
	bn = aq
R:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(J == 3) != 0 {
		goto S
	}
	cQ = H
T:
	iF = m.G1
	if iF == 0 {
		goto U
	}
V:
	A = cQ
b:
	iG = m.G1
	if iG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 24
	cV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	u = cW
	f = c1
	bt = cX
	bu = cY
	bv = cZ
	aC = c0
	goto u
c:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = aB
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aA
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 24
	m.StepsLeft = b
	return 0
v:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	J = c8
	goto w
x:
	da = m.G0
	bw = da - 32
	m.G0 = bw
	db = *(*int32)(unsafe.Add(a, uint32(u+20)))
	c = bw
	C = db
	goto y
z:
	if C != 0 {
		dd = *(*int32)(unsafe.Add(a, _consts[67]))
		Z = dd
		goto A
	}
	A = 0
	goto b
B:
	if Z != 0 {
		bP = Z
		goto F
	}
	aa = c + 28
	goto C
D:
	D = 0
	dg = m.G1
	if dg == 2 {
		goto X
	}
	aD = aa
	by = D
	bz = D
	bA = D
	bB = D
	bC = D
Y:
	dr = m.G1
	if dr == 2 {
		goto Z
	}
	bD = D
aa:
	dy = m.G1
	if dy == 0 {
		goto ab
	}
	K = by
	bG = bz
	L = bB
	N = bC
ac:
	dB = m.G1
	if dB == 0 {
		goto ad
	}
	aF = K
	aG = bG
	aH = N
ae:
	dG = m.G1
	if dG == 0 {
		goto af
	}
	aI = aG
	aJ = bA
ag:
	dJ = m.G1
	bM = 0
	if base.B2i32(dJ == bM)|base.B2i32(bD == bM) != 0 {
		goto ah
	}
ai:
	dM = m.G1
	if dM == 0 {
		goto aj
	}
j:
	dQ = m.G1
	if dQ == 0 {
		goto ak
	}
d:
	dR = m.G1
	if dR == 0 {
		goto al
	}
k:
	d2 = m.G1
	if d2 == 1 {
		aw = u
		ax = f
		ay = C
		az = aa
		aA = aC
		aB = 0
		goto c
	}
	goto E
X:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 24
	dk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	do = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aD = dl
	by = dm
	bz = dn
	bA = dq
	bB = do
	bC = dp
	goto Y
am:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aJ
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	goto k
Z:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bD = dx
	goto aa
ab:
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = bE + 32
	dz = *(*int32)(unsafe.Add(a, uint32(bF)))
	dA = *(*int32)(unsafe.Add(a, _consts[67]))
	K = dA
	bG = bF
	L = bE
	N = dz
	goto ac
ad:
	if K == 0 {
		goto an
	}
	if K != N {
		aE = K
		goto e
	}
	goto d
e:
	bJ = L + 45
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	aF = aE
	aG = base.B2i32(dF != 1)
	aH = bJ
	goto ae
ao:
	bI = bH + 12
	dD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if N == dD {
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bI)))
	aE = dE
	goto e
an:
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*int32)(unsafe.Add(a, uint32(dC+28)))
	if bH != 0 {
		goto ao
	}
	if N != 0 {
		aE = 0
		goto e
	}
	goto d
af:
	if aG != 0 {
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = dH + 28
	dI = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(dI+24)))
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[68]))) = 0
	aI = bL + 88
	aJ = bK
	goto ag
ah:
	m.StepsLeft = b - 1
	dK = Fn5860(m, aI)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto am
	}
	goto ai
aj:
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+24)))
	m.StepsLeft = b - 1
	Fn4418(m, dO+80)
	a = m.M
	b = m.StepsLeft
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if dP != 0 {
		goto ap
	}
	goto j
ak:
	*(*int32)(unsafe.Add(a, uint32(L+32))) = aF
	goto d
al:
	bN = L + 36
	dS = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dS + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO
	goto k
G:
	aK = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if bQ <= aK {
		aP = aK
		goto l
	}
	if 170 < uint32(f) {
		goto aq
	}
	ab = f
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(C+12)))
	bR = 1
	bS = bQ - bR
	aM = ab & bS
	bT = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)))
	if ab != int32(uint32(bT)>>(uint(bR)%32)) {
		goto as
	}
	bY = aM
at:
	d4 = *(*int32)(unsafe.Add(a, uint32(aL+bY<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = d4
	aP = 1
l:
	d5 = *(*int32)(unsafe.Add(a, _consts[67]))
	if d5 == 0 {
		goto au
	}
av:
	O = 0
	if aP == O {
		A = O
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR == 0 {
		A = O
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	if d8 != 10 {
		A = O
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[67]))
	P = O
	Q = aR
	R = d9
	goto H
aq:
	ab = int32(uint32(f) >> 4)
	goto ar
as:
	bU = aM
	aN = 1
	bV = bT
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV&1 == 0 {
		aP = aK
		goto l
	}
	bW = 1
	aO = (bU + aN) & bS
	bX = *(*int32)(unsafe.Add(a, uint32(aL+aO<<3)))
	if ab != int32(uint32(bX)>>(uint(bW)%32)) {
		bU = aO
		aN = aN + bW
		bV = bX
		goto aw
	}
	bY = aO
	goto at
au:
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = bZ + 36
	d6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b0 = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b0
	d7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d7 == 0 {
		goto ax
	}
ay:
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(bZ+32))) = 0
	goto ay
I:
	if R != 0 {
		H = P
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*int32)(unsafe.Add(a, uint32(eb+28)))
	ec = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	ed = *(*int32)(unsafe.Add(a, uint32(b1+16)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+20)))
	if ec == ee {
		H = P
		goto i
	}
	goto J
K:
	eg = m.G1
	if eg == 2 {
		goto az
	}
	v = u
	w = f
	b2 = e
	b3 = e
	S = e
	aS = e
	ac = e
	T = e
aA:
	et = m.G1
	if et == 2 {
		goto aB
	}
	g = e
aC:
	eA = m.G1
	if eA == 0 {
		goto aD
	}
	d = b2
	x = b3
aE:
	eD = m.G1
	b5 = 0
	if base.B2i32(eD == b5)|base.B2i32(g == b5) != 0 {
		goto aF
	}
	h = aS
aG:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 1) != 0 {
		goto aH
	}
	j = ac
aI:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 2) != 0 {
		goto aJ
	}
	y = T
aK:
	gm = m.G1
	if gm == 0 {
		goto aL
	}
	z = S
aM:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(g == 3) != 0 {
		goto aN
	}
	ba = x
aO:
	gs = m.G1
	if gs == 0 {
		goto aP
	}
	aj = v
	W = w
	X = ba
aQ:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(g == 4) != 0 {
		goto aR
	}
aS:
	gy = m.G1
	if gy == 0 {
		goto aT
	}
	ak = aj
aU:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(g == 5) != 0 {
		goto aV
	}
	ct = ak
aW:
	gE = m.G1
	if gE == 0 {
		goto aX
	}
	bb = ct
	ao = W
	bc = X
aY:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(g == 6) != 0 {
		goto aZ
	}
	bd = bb
a0:
	gM = m.G1
	gN = m.G1
	if gN != 0 {
		goto a1
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = cv
	cw = base.B2i32(cv == 10)
a2:
	if cw != 0 {
		goto a3
	}
	cx = 1
a4:
	if cx != 0 {
		goto a5
	}
a6:
	hi = m.G1
	if hi == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cB = 1
	ht = m.G1
	if ht == cB {
		aw = u
		ax = f
		ay = P
		az = Q
		aA = R
		aB = cB
		goto c
	}
	bg = cA
	goto L
az:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 32
	ek = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	em = *(*int32)(unsafe.Add(a, uint32(i)+8))
	en = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	er = *(*int32)(unsafe.Add(a, uint32(i)+28))
	es = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = el
	w = es
	b2 = em
	b3 = en
	S = eo
	aS = ep
	ac = eq
	T = er
	goto aA
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = s
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 32
	cA = 0
	goto m
aB:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	g = ez
	goto aC
aD:
	eB = m.G0
	b4 = eB - 32
	m.G0 = b4
	eC = *(*int32)(unsafe.Add(a, _consts[69]))
	d = b4
	x = eC
	goto aE
aF:
	b6 = 0
	eE = m.G1
	if eE == 2 {
		goto a8
	}
	ad = 16824529
	aU = 14
	b7 = b6
a9:
	eM = m.G1
	if eM == 2 {
		goto ba
	}
	b8 = b6
bb:
	eT = m.G1
	if eT == 0 {
		goto bc
	}
	aV = b7
bd:
	eV = m.G1
	b9 = 0
	if base.B2i32(eV == b9)|base.B2i32(b8 == b9) != 0 {
		goto be
	}
	cb = ad
bf:
	eY = m.G1
	if eY == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e8 = m.G1
	if e8 == 1 {
		k = v
		l = w
		n = x
		o = S
		p = aS
		q = ac
		r = T
		s = 0
		goto a
	}
	h = cc
	goto aG
a8:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 12
	eI = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	eK = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ad = eJ
	aU = eK
	b7 = eL
	goto a9
bh:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ca
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ad
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	cc = 0
	goto n
ba:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	b8 = eS
	goto bb
bc:
	eU = *(*int32)(unsafe.Add(a, _consts[22]))
	aV = eU
	goto bd
be:
	ca = 0
	m.StepsLeft = b - 1
	eW = Fn4007(m, aV, ad, aU, ca)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bh
	}
	cb = eW
	goto bf
bg:
	cc = cb
	goto n
aH:
	ae = 0
	fa = m.G1
	if fa == 2 {
		goto bi
	}
	cd = ae
	ce = ae
	cf = ae
bj:
	fi = m.G1
	if fi == 2 {
		goto bk
	}
	af = ae
bl:
	fp = m.G1
	if fp == 0 {
		goto bm
	}
	U = cd
	V = ce
	ag = cf
bn:
	ft = m.G1
	if V != 0 {
		goto bo
	}
	cg = 1
bp:
	if cg != 0 {
		goto bq
	}
	ah = U
br:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(af == 1) != 0 {
		goto bs
	}
	G = ah
bt:
	fB = m.G1
	if fB == 0 {
		goto bu
	}
	aZ = V
bv:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(af == 2) != 0 {
		goto bw
	}
	ck = aZ
bx:
	fF = m.G1
	if fF == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cl = 1
	fP = m.G1
	if fP == cl {
		k = v
		l = w
		n = x
		o = S
		p = h
		q = ac
		r = T
		s = cl
		goto a
	}
	j = a4
	goto aI
bi:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 12
	fe = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aX)))
	fg = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cd = ff
	ce = fh
	cf = fg
	goto bj
g:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = a2
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ag
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 12
	a4 = 0
	goto f
bk:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	af = fo
	goto bl
bm:
	fq = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	fr = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	fs = *(*int32)(unsafe.Add(a, _consts[0]))
	U = fq
	V = base.B2i32(fr == 0)
	ag = fs
	goto bn
bo:
	cg = ft
	goto bp
bq:
	fu = m.G1
	ch = 0
	if base.B2i32(fu == ch)|base.B2i32(af == ch) != 0 {
		goto bz
	}
	aY = U
bA:
	fx = m.G1
	if fx == 0 {
		goto bB
	}
	ah = aY
	goto br
bz:
	m.StepsLeft = b - 1
	fv = Fn1440(m, ag, U, 8199, 8)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		a0 = U
		a1 = V
		a2 = 0
		goto g
	}
	aY = fv
	goto bA
bB:
	a4 = aY
	goto f
bs:
	m.StepsLeft = b - 1
	fz = Fn1440(m, ag, ah, 7, 20)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fA = m.G1
	if fA == ci {
		a0 = ah
		a1 = V
		a2 = ci
		goto g
	}
	G = fz
	goto bt
bu:
	cj = G + 12
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	aZ = cj
	goto bv
bw:
	m.StepsLeft = b - 1
	fD = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		a0 = G
		a1 = aZ
		a2 = 2
		goto g
	}
	ck = fD
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(G+16))) = ck
	a4 = G
	goto f
aJ:
	cm = 2
	cn = 0
	fR = m.G1
	if fR == cm {
		goto bC
	}
	ai = 2028
	a6 = cm
	co = cn
bD:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	cp = cn
bF:
	f6 = m.G1
	if f6 == 0 {
		goto bG
	}
	a7 = co
bH:
	f8 = m.G1
	cq = 0
	if base.B2i32(f8 == cq)|base.B2i32(cp == cq) != 0 {
		goto bI
	}
	cr = ai
bJ:
	gb = m.G1
	if gb == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gl = m.G1
	if gl == 1 {
		k = v
		l = w
		n = x
		o = S
		p = h
		q = j
		r = T
		s = 2
		goto a
	}
	y = cs
	goto aK
bC:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(a5)))
	fX = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ai = fW
	a6 = fX
	co = fY
	goto bD
bL:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = a8
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ai
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a7
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 12
	cs = 0
	goto o
bE:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cp = f5
	goto bF
bG:
	f7 = *(*int32)(unsafe.Add(a, _consts[70]))
	a7 = f7
	goto bH
bI:
	a8 = 0
	m.StepsLeft = b - 1
	f9 = Fn5062(m, a7, 3089, a8, a8, ai, a6)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bL
	}
	cr = f9
	goto bJ
bK:
	cs = cr
	goto o
aL:
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	z = gn
	goto aM
aN:
	m.StepsLeft = b - 1
	gq = Fn3161(m, z, x, 2, h, j, y)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		k = v
		l = w
		n = x
		o = z
		p = h
		q = j
		r = y
		s = 3
		goto a
	}
	ba = gq
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 42949672970
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	gt = *(*int32)(unsafe.Add(a, _consts[0]))
	gu = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*int32)(unsafe.Add(a, uint32(gu+20)))
	aj = gv
	W = gt
	X = d + 8
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4537(m, aj, 2035, X)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		k = aj
		l = W
		n = X
		o = z
		p = h
		q = j
		r = y
		s = 4
		goto a
	}
	goto aS
aT:
	gz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+16)))
	ak = gA
	goto aU
aV:
	m.StepsLeft = b - 1
	gC = Fn3163(m, W, ak)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = ak
		l = W
		n = X
		o = z
		p = h
		q = j
		r = y
		s = 5
		goto a
	}
	ct = gC
	goto aW
aX:
	gF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(gF+16)))
	al = Y + 28
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gG != 0 {
		an = al
		goto h
	}
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cu)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(Y+96))))
	if gH&cu == 0 {
		an = al
		goto h
	}
	am = Y + 100
	gI = *(*int32)(unsafe.Add(a, uint32(am)))
	if gI != 0 {
		an = am
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 4
	an = am
h:
	bb = Y + 24
	ao = Y
	bc = an
	goto aY
aZ:
	m.StepsLeft = b - 1
	gK = Fn3126(m, ao)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		k = bb
		l = ao
		n = bc
		o = z
		p = h
		q = j
		r = y
		s = 6
		goto a
	}
	bd = gK
	goto a0
a1:
	be = ao
	cw = bd
	goto a2
a3:
	cx = gM
	goto a4
a5:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(g == 7) != 0 {
		goto bM
	}
bN:
	hh = m.G1
	if hh == 0 {
		goto bO
	}
	goto a6
bM:
	gP = m.G1
	if gP == 2 {
		goto bP
	}
	bf = be
bQ:
	gW = m.G1
	gX = m.G1
	if gX == 2 {
		goto bR
	}
	cy = 0
bS:
	if base.B2i32(gW == 0)|base.B2i32(cy == 0) != 0 {
		goto bT
	}
bU:
	g5 = m.G1
	if g5 == 0 {
		goto bV
	}
bW:
	hg = m.G1
	if hg == 1 {
		k = bd
		l = be
		n = bc
		o = z
		p = h
		q = j
		r = y
		s = 7
		goto a
	}
	goto bN
bP:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	bf = gV
	goto bQ
bX:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cz = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + cz
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = bf
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + cz
	goto bW
bR:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cy = g3
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1149(m, bf, 6, 10)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bX
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	hj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 32
	cA = hj
	goto m
M:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	hw = *(*int32)(unsafe.Add(a, _consts[71]))
	ap = hw
	aq = c + 4
	goto N
O:
	hy = m.G1
	if hy == 2 {
		goto bY
	}
	ar = ap
	bi = 2791
	bj = aq
bZ:
	hG = m.G1
	if hG == 2 {
		goto b0
	}
	bk = 0
b1:
	hN = m.G1
	cC = 0
	if base.B2i32(hN == cC)|base.B2i32(bk == cC) != 0 {
		goto b2
	}
	as = ar
b3:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bk == 1) != 0 {
		goto b4
	}
	cF = as
b5:
	hT = m.G1
	if hT == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h3 = m.G1
	if h3 == 1 {
		aw = ap
		ax = aq
		ay = H
		az = Q
		aA = R
		aB = 2
		goto c
	}
	at = cI
	goto P
bY:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 12
	hC = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(bh)))
	hE = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ar = hD
	bi = hE
	bj = hF
	goto bZ
q:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = cH
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cG
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bj
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	cI = 0
	goto p
b0:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	bk = hM
	goto b1
b2:
	cD = 1
	m.StepsLeft = b - 1
	hO = Fn4387(m, ar, cD)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == cD {
		cG = ar
		cH = 0
		goto q
	}
	as = hO
	goto b3
b4:
	m.StepsLeft = b - 1
	hR = Fn1161(m, bi, bj, 2542, as)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hS = m.G1
	if hS == cE {
		cG = as
		cH = cE
		goto q
	}
	cF = hR
	goto b5
b6:
	cI = cF
	goto p
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	if at == 0 {
		A = H
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h5 & 511
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = h6
	bn = c + 4
	goto R
S:
	h8 = m.G1
	if h8 == 2 {
		goto b7
	}
	au = bm
	bp = 2792
	bq = bn
b8:
	ih = m.G1
	if ih == 2 {
		goto b9
	}
	br = 0
ca:
	io = m.G1
	cJ = 0
	if base.B2i32(io == cJ)|base.B2i32(br == cJ) != 0 {
		goto cb
	}
	av = au
cc:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(br == 1) != 0 {
		goto cd
	}
	cM = av
ce:
	iu = m.G1
	if iu == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iE = m.G1
	if iE == 1 {
		aw = bm
		ax = bn
		ay = H
		az = Q
		aA = R
		aB = 3
		goto c
	}
	cQ = cP
	goto T
b7:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bo)))
	ie = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	au = id
	bp = ie
	bq = ig
	goto b8
s:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = cO
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cN
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 12
	cP = 0
	goto r
b9:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	br = in
	goto ca
cb:
	cK = 1
	m.StepsLeft = b - 1
	ip = Fn4387(m, au, cK)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == cK {
		cN = au
		cO = 0
		goto s
	}
	av = ip
	goto cc
cd:
	m.StepsLeft = b - 1
	is = Fn1161(m, bp, bq, 2542, av)
	a = m.M
	b = m.StepsLeft
	cL = 1
	it = m.G1
	if it == cL {
		cN = av
		cO = cL
		goto s
	}
	cM = is
	goto ce
cf:
	cP = cM
	goto r
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	goto V
W:
	m.G0 = c + 32
	m.StepsLeft = b
	return A
}
func Fn4931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bS, bT, bU, bV, bW, c, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, o, e, B, p, q, r, i int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, cf, cg, ch, ci, cj int32
	var ck, cl, s, cm, aS, V, k, j, cn, co, cp, W, aT, X, cq, cr int32
	var cs, aU, aV, aW, Y, aX, ct, Z, aY, aZ, a0, C, g, t, u, aa int32
	var h, ab, ac, ad, ae, af, cu, a1, D, cv, a2, a3, cw, cx, ag, cy int32
	var a4, cz, ah, ai, cA, E, a5, a6, a7, cB, aj, a8, cC, a9, ba, bb int32
	var cD, bc, bd, be, bf, bg, F, bh, G, bi, v, cE, bj, cF, ak, bk int32
	var bl, H, bm, cG, bn, cH, cI, bo, I, cJ, bp, al, am, cK, cL, cM int32
	var cN, an, bq, J, w, x, cO, l, n, y, cP, ao, ap, br, bs, cQ int32
	var aq, cR, bt, z, A, bu, bv, ar, cS, as, at, au, av, aw, ax, cT int32
	var bw, cU, cV, cW, cX, cY, cZ, c0, bx, c1, c2, c3, c4, c5, c6, c7 int32
	var by, c8, c9, ay, da, bz, bA, db, dc, dd, de, df, dg, dh, bB, di int32
	var dj, dk, dl, dm, bC, dn, do, K, az, aA, dp, bD, dq, dr, ds, dt int32
	var du, bE, dv, dw, aB, bF, dx, dy, dz, dA, dB, dC, dD, bG, dE, dF int32
	var L, dG, aC, aD, dH, bH, dI, dJ, dK, dL, dM, dN, dO, dP, bI, dQ int32
	var dR, dS, dT, dU, bJ, bK, bL, dV, bM, dW, dX, dY, dZ, d0, bN, d1 int32
	var d2, aE, bO, d3, d4, d5, d6, d7, d8, d9, bP, ea, eb, N, ec, aF int32
	var aG, ed, bQ, ee, ef, eg, eh, ei, ej, ek, el, bR, em, en, eo, ep int32
	var eq, O, P, Q, R, S, T, U, er, es, et, eu, ev, ew, d, ex int32
	var ey, ez int32
	f = 0
	bS = m.G1
	if bS == 2 {
		goto f
	}
	o = l0
	e = l1
	B = l2
	p = l3
	q = l4
	r = l5
	i = l6
	aH = f
	aI = f
	aJ = f
	aK = f
	aL = f
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
	aR = f
g:
	cf = m.G1
	if cf == 2 {
		goto h
	}
	s = f
i:
	cm = m.G1
	if cm == 0 {
		goto j
	}
	C = aH
	g = aI
	t = aJ
	u = aK
	aa = aL
	h = aM
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
k:
	cu = m.G1
	if cu == 0 {
		goto l
	}
	D = q
m:
	cv = m.G1
	a2 = 0
	if base.B2i32(cv == a2)|base.B2i32(s == a2) != 0 {
		goto n
	}
	ag = u
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	ah = D
	ai = ag
c:
	cA = m.G1
	if cA == 0 {
		goto q
	}
	bc = p
	bd = ah
	be = C
	bf = t
	bg = ai
r:
	F = bc
	bh = bd
	G = be
	bi = bf
	v = bg
s:
	cE = m.G1
	if cE == 0 {
		goto t
	}
	an = o
	bq = F
	J = bh
	w = G
	x = bi
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	av = an
	aw = bq
	ax = J
w:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
y:
	do = m.G1
	if do == 0 {
		goto z
	}
	K = av
	az = aw
	aA = ax
A:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	bJ = K
	bK = az
	bL = aA
E:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
G:
	eq = m.G1
	if eq == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 72
	bW = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = bX
	e = ce
	B = bY
	p = bZ
	q = b0
	r = b1
	i = b2
	aH = b3
	aI = b4
	aJ = b5
	aK = b6
	aL = b7
	aM = b8
	aN = b9
	aO = ca
	aP = cb
	aQ = cc
	aR = cd
	goto g
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = U
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = af
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 72
	m.StepsLeft = b
	return 0
h:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	s = cl
	goto i
j:
	aS = 4
	V = *(*int32)(unsafe.Add(a, uint32(e+aS)))
	k = *(*int32)(unsafe.Add(a, uint32(V-aS)))
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	if j&1 != 0 {
		goto I
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	co = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(j+16)))
	W = co
	aT = cn
	X = cp
J:
	if k&1 != 0 {
		goto K
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cs = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aU = cr
	aV = cq
	aW = cs
L:
	if W&1 != 0 {
		goto M
	}
	aY = 0
	aZ = V
	a0 = X
N:
	C = j
	g = aY
	t = base.B2i32(p == 0)
	u = aZ
	aa = k
	h = aW
	ab = a0
	ac = W
	ad = aT
	ae = aU
	af = aV
	goto k
I:
	W = int32(uint32(j)>>4) & 8191
	aT = int32(uint32(j) >> 17)
	X = int32(uint32(j)>>1) & 7
	goto J
K:
	aU = int32(uint32(k)>>4) & 8191
	aV = 0
	aW = int32(uint32(k)>>1) & 7
	goto L
M:
	Y = *(*int32)(unsafe.Add(a, uint32(V-8)))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aX&8192 != 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	Z = ct
P:
	aY = Y
	aZ = Z
	a0 = X + Z - 1
	goto N
O:
	Z = int32(uint32(aX)>>15) & 127
	goto P
l:
	if t != 0 {
		ah = q
		ai = u
		goto c
	}
	a1 = base.B2i32(q == 0)
	if q == 0 {
		ah = a1
		ai = u
		goto c
	}
	D = a1
	goto m
n:
	a3 = 1
	m.StepsLeft = b - 1
	cw = Fn4933(m, e, C, p, a3)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == a3 {
		O = o
		P = p
		Q = D
		R = C
		S = t
		T = u
		U = 0
		goto a
	}
	ag = cw
	goto o
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cz = *(*int32)(unsafe.Add(a, uint32(a4)))
	F = cz
	bh = D
	G = a4
	bi = t
	v = ag
	goto s
q:
	E = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = a5 & 2
	if a6 == 0 {
		goto Q
	}
	a9 = E
	ba = a6
R:
	bb = a9 - 4
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = a5
	bd = bb
	be = E
	bf = ba
	bg = cD
	goto r
Q:
	a7 = E
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a7-4)))
	aj = cB & -4
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cC = base.B2i32(a8&2 == 0)
	if a8&2 == 0 {
		a7 = aj
		goto S
	}
	a9 = aj
	ba = cC
	goto R
t:
	if F&2 == 0 {
		goto T
	}
	bl = F
	H = G
U:
	if bl&4 != 0 {
		goto V
	}
	bn = 0
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	cI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bo = cH + cI<<2
	if uint32(bo) <= uint32(e) {
		al = bn
		goto d
	}
	I = e
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if cJ == H {
		goto X
	}
	bp = I + 28
	if uint32(bp) < uint32(bo) {
		I = bp
		goto W
	}
	al = bn
d:
	am = al + 8
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+8)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+148)))
	an = g & -3
	bq = am
	J = cK
	w = H
	x = cN
	goto u
T:
	bj = G
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	ak = cF & -4
	bk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bk&2 == 0 {
		bj = ak
		goto Z
	}
	bl = bk
	H = ak
	goto U
V:
	bm = 4
	cG = *(*int32)(unsafe.Add(a, uint32(H+bm)))
	am = cG + bm
	goto Y
X:
	al = I
	goto d
v:
	if an != 0 {
		goto aa
	}
	z = J - 4
ab:
	A = z + h<<2
	bu = base.B2i32(uint32(e) <= uint32(A+28))
	if uint32(e) <= uint32(A+28) {
		as = bu
		at = z
		au = A
		goto b
	}
	if 1073741824 <= uint32(h) {
		bJ = bu
		bK = z
		bL = A
		goto E
	}
	if h == 0 {
		goto e
	}
	bv = h << 2
	if bv == 0 {
		goto e
	}
	base.MemoryCopy(m, z, w+(-2-(x+h))<<2, bv)
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(i))) = 110618
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h + ab
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(e+ar))) = A
	*(*int32)(unsafe.Add(a, uint32(r+8))) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae&-21 | ac&8196
	cS = *(*int32)(unsafe.Add(a, uint32(B+ar)))
	*(*int32)(unsafe.Add(a, uint32(r+ar))) = cS
	m.StepsLeft = b
	return v
b:
	av = as
	aw = at
	ax = au
	goto w
aa:
	l = J - 8
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n&8192 == 0 {
		goto ac
	}
	ao = int32(uint32(n)>>15) & 127
	if uint32(e) <= uint32(ao<<2+l+28) {
		as = ao
		at = n
		au = l
		goto b
	}
	ap = ao
	br = g + 8
ad:
	if ap != 0 {
		goto ae
	}
	aq = n
af:
	if aq&8192 != 0 {
		bt = int32(uint32(aq)>>15) & 127
		goto ag
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bt = cR
ag:
	z = l + bt<<2
	goto ab
ac:
	y = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if uint32(e) <= uint32(y<<2+l+28) {
		as = y
		at = n
		au = l
		goto b
	}
	if 1073741824 <= uint32(y) {
		K = y
		az = n
		aA = l
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ap = y
	br = cP
	goto ad
ae:
	bs = ap << 2
	if bs != 0 {
		goto ah
	}
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = cQ
	goto af
ah:
	base.MemoryCopy(m, l, br, bs)
	goto ai
x:
	bw = 0
	cU = m.G1
	if cU == 2 {
		goto aj
	}
	bx = bw
ak:
	c1 = m.G1
	if c1 == 2 {
		goto al
	}
	by = bw
am:
	c8 = m.G1
	if c8 == 0 {
		goto an
	}
	ay = bx
ao:
	da = m.G1
	bz = 0
	if base.B2i32(da == bz)|base.B2i32(by == bz) != 0 {
		goto ap
	}
aq:
	dc = m.G1
	if dc == 0 {
		goto ar
	}
as:
	bC = 1
	dn = m.G1
	if dn == bC {
		O = av
		P = aw
		Q = ax
		R = w
		S = x
		T = v
		U = bC
		goto a
	}
	goto y
aj:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bx = c0
	goto ak
at:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bB
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ay
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bB
	goto as
al:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	by = c7
	goto am
an:
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = c9
	goto ao
ap:
	bA = 1
	m.StepsLeft = b - 1
	Fn4899(m, ay, bA)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == bA {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bD = 0
	dq = m.G1
	if dq == 2 {
		goto au
	}
	aB = 4
	bF = bD
av:
	dx = m.G1
	if dx == 2 {
		goto aw
	}
	bG = bD
ax:
	dE = m.G1
	if dE == 0 {
		goto ay
	}
	aC = aB
	aD = bF
az:
	dH = m.G1
	bH = 0
	if base.B2i32(dH == bH)|base.B2i32(bG == bH) != 0 {
		goto aA
	}
aB:
	dJ = m.G1
	if dJ == 0 {
		goto aC
	}
aD:
	dT = m.G1
	if dT == 1 {
		O = K
		P = az
		Q = aA
		R = w
		S = x
		T = v
		U = 2
		goto a
	}
	goto C
au:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bE)))
	dw = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	aB = dv
	bF = dw
	goto av
aE:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aC
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aD
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	goto aD
aw:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bG = dD
	goto ax
ay:
	dF = m.G0
	L = dF - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K
	dG = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = dG
	aD = L
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1016(m, aC, 16898163, aD)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bM = 0
	dW = m.G1
	if dW == 2 {
		goto aF
	}
	aE = 4
	bO = bM
aG:
	d3 = m.G1
	if d3 == 2 {
		goto aH
	}
	bP = bM
aI:
	ea = m.G1
	if ea == 0 {
		goto aJ
	}
	aF = aE
	aG = bO
aK:
	ed = m.G1
	bQ = 0
	if base.B2i32(ed == bQ)|base.B2i32(bP == bQ) != 0 {
		goto aL
	}
aM:
	ef = m.G1
	if ef == 0 {
		goto aN
	}
aO:
	ep = m.G1
	if ep == 1 {
		O = bJ
		P = bK
		Q = bL
		R = w
		S = x
		T = v
		U = 3
		goto a
	}
	goto G
aF:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aE = d1
	bO = d2
	goto aG
aP:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aF
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aG
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	goto aO
aH:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bP = d9
	goto aI
aJ:
	eb = m.G0
	N = eb - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = ec
	aG = N
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1016(m, aF, 16898163, aG)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5144(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a7, a8, a9, ba, bb, w, bc, bd, be, bf, bg, bh, bi, c, az int32
	var am, aA, E, F, an, bj, bk, bl, bm, bn, bo, bp, d, bq, aB, K int32
	var x, br, aC, aD, bs, bt, B, L, N, bu, aE, bv, bw, ao, O, aF int32
	var aG, aH, r, o, aI, aJ, C, G, bx, by, bz, P, n, bA, aK, bB int32
	var bC, bD, Q, bE, bF, bG, bH, R, bI, bJ, bK, aL, S, T, bL, aM int32
	var bM, aN, bN, y, z, bO, bP, U, bQ, bR, bS, bT, aO, V, bU, bV int32
	var bW, H, bX, bY, bZ, b0, W, b1, b2, X, ap, Y, Z, b3, aa, aP int32
	var aQ, aR, aq, s, q, t, u, v, b4, b5, ab, b6, aS, b7, aT, aU int32
	var ar, b8, b9, ca, cb, cc, cd, as, ce, cf, cg, aV, aW, D, ch, ci int32
	var cj, ck, cl, cm, cn, at, co, I, J, cp, au, av, ac, ad, aX, cq int32
	var ae, cr, aY, cs, aZ, ct, aw, cu, a0, cv, a1, a2, a3, cw, cx, cy int32
	var cz, cA, cB, ax, cC, cD, cE, cF, af, cG, cH, ag, cI, cJ, cK, cL int32
	var ah, cM, cN, cO, cP, a4, ai, a5, a6, cQ, cR, cS, cT, aj, cU, cV int32
	var cW, cX, ak, cY, cZ, c0, c1, al, c2, c3, c4, c5, ay, c6, c7, e int32
	var f, g, h, i, j, k, l, c8, c9, da, db, dc, dd, A, de, df int32
	var dg int32
	_ = cp
	p = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	c = l0
	az = p
	am = p
	aA = p
	E = p
	F = p
	an = p
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	d = p
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	K = az
	x = aA
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	B = K
	L = am
	N = an
o:
	bu = m.G1
	aE = 0
	if base.B2i32(bu == aE)|base.B2i32(d == aE) != 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	aG = L
	aH = x
	r = N
s:
	o = B
	aI = aG
	aJ = aH
	C = E
	G = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto u
	}
	P = aI
	n = aJ
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	Q = P
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	R = Q
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	S = R
	T = G
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	y = C
	z = T
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	U = S
L:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
N:
	bS = m.G1
	if bS == 0 {
		goto O
	}
	aO = U
P:
	V = aO
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	H = V
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	W = n
W:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
Y:
	X = H
	ap = W
	Y = y
	Z = z
c:
	b3 = m.G1
	if b3 == 0 {
		goto Z
	}
	aQ = o
	aR = ap
aa:
	aq = aQ
	s = X
	q = aR
	t = Y
	u = Z
	v = r
d:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	ab = aq
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	ar = ab
ae:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 7) != 0 {
		goto af
	}
ag:
	af = ar
b:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	ag = af
ai:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
ak:
	cK = m.G1
	if cK == 0 {
		goto al
	}
	ah = ag
am:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 9) != 0 {
		goto an
	}
ao:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto ap
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ai = a4
	a5 = base.B2i32(a4 == 0)
aq:
	if a5 != 0 {
		goto ar
	}
	a6 = 1
as:
	if a6 != 0 {
		goto at
	}
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
	aj = ai
aw:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	ak = aj
aA:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 12) != 0 {
		goto aB
	}
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	al = ak
aE:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 13) != 0 {
		goto aF
	}
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	ay = c
aI:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 14) != 0 {
		goto aJ
	}
e:
	m.StepsLeft = b
	return
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 28
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	be = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+24))
	c = bc
	az = bd
	am = be
	aA = bf
	E = bi
	F = bg
	an = bh
	goto i
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = l
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = i
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 28
	m.StepsLeft = b
	return
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	d = bp
	goto k
l:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	K = base.B2i32(aB == 0)
	x = aB
	goto m
n:
	if K != 0 {
		aq = K
		s = am
		q = x
		t = E
		u = F
		v = an
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aD = 4
	bs = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+aD)))
	B = aC
	L = bt
	N = (bs - x) >> 2
	goto o
p:
	m.StepsLeft = b - 1
	Fn1480(m, N, x)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		e = c
		f = B
		g = L
		h = x
		i = E
		j = F
		k = N
		l = 0
		goto a
	}
	goto q
r:
	ao = L << 2
	O = x + ao
	aF = base.B2i32(O == B)
	if O == B {
		aq = B
		s = ao
		q = aF
		t = E
		u = F
		v = O
		goto d
	}
	aG = ao
	aH = aF
	r = O
	goto s
u:
	by = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(o+12)))
	P = bz
	n = by
	goto v
w:
	m.StepsLeft = b - 1
	Fn1466(m, P)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bB = m.G1
	if bB == aK {
		e = c
		f = o
		g = P
		h = n
		i = C
		j = G
		k = r
		l = aK
		goto a
	}
	goto x
y:
	bD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	Q = bD
	goto z
A:
	m.StepsLeft = b - 1
	Fn1466(m, Q)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		e = c
		f = o
		g = Q
		h = n
		i = C
		j = G
		k = r
		l = 2
		goto a
	}
	goto B
C:
	bH = *(*int32)(unsafe.Add(a, uint32(o+20)))
	R = bH
	goto D
E:
	m.StepsLeft = b - 1
	Fn1466(m, R)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		e = c
		f = o
		g = R
		h = n
		i = C
		j = G
		k = r
		l = 3
		goto a
	}
	goto F
G:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	S = aL
	T = aL & 2
	goto H
I:
	if T != 0 {
		X = S
		ap = n
		Y = C
		Z = T
		goto c
	}
	aM = 4
	bM = *(*int32)(unsafe.Add(a, uint32(n-aM)))
	aN = bM & -4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	y = base.B2i32(bN&aM == 0)
	z = aN
	goto J
K:
	if y != 0 {
		V = S
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z+4)))
	U = bP
	goto L
M:
	m.StepsLeft = b - 1
	Fn1466(m, U)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		e = c
		f = o
		g = U
		h = n
		i = y
		j = z
		k = r
		l = 4
		goto a
	}
	goto N
O:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = bT
	goto P
R:
	bV = base.B2i32(V&4 == 0)
	if V&4 == 0 {
		X = bV
		ap = n
		Y = y
		Z = z
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+4)))
	H = bW
	goto S
T:
	m.StepsLeft = b - 1
	Fn1466(m, H)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		e = c
		f = o
		g = H
		h = n
		i = y
		j = z
		k = r
		l = 5
		goto a
	}
	goto U
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(n-8)))
	W = b0
	goto W
X:
	m.StepsLeft = b - 1
	Fn1469(m, W)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		e = c
		f = o
		g = H
		h = W
		i = y
		j = z
		k = r
		l = 6
		goto a
	}
	goto Y
Z:
	aa = o + 28
	aP = base.B2i32(r != aa)
	if r != aa {
		o = aa
		aI = X
		aJ = aP
		C = Y
		G = Z
		goto t
	}
	aQ = aa
	aR = aP
	goto aa
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(c+76)))
	ab = base.B2i32(b5 == 0)
	goto ac
ad:
	if ab != 0 {
		af = ab
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+80)))
	b7 = base.B2i32(aS == 0)
	if aS == 0 {
		af = b7
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = base.B2i32(aT == c)
	if aT == c {
		af = aU
		goto b
	}
	ar = aU
	goto ae
af:
	b9 = m.G1
	if b9 == 2 {
		goto aK
	}
	aV = p
	aW = p
	D = c
aL:
	ch = m.G1
	if ch == 2 {
		goto aM
	}
	at = p
aN:
	co = m.G1
	if co == 0 {
		goto aO
	}
	ac = aV
	ad = aW
	aX = p
aP:
	cq = m.G1
	if cq == 0 {
		goto aQ
	}
	ae = ad
aR:
	cr = m.G1
	aY = 0
	if base.B2i32(cr == aY)|base.B2i32(at == aY) != 0 {
		goto aS
	}
aT:
	aZ = ae
aU:
	ct = m.G1
	if ct != 0 {
		goto aV
	}
	aw = D + 88
aW:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(at == 1) != 0 {
		goto aX
	}
f:
	cF = m.G1
	if cF == 1 {
		e = c
		f = ar
		g = s
		h = q
		i = t
		j = u
		k = v
		l = 7
		goto a
	}
	goto ag
aK:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(as)))
	cf = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aV = cg
	aW = cf
	D = ce
	goto aL
g:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a3
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ac
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	goto f
aM:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	at = cn
	goto aN
aO:
	I = *(*int32)(unsafe.Add(a, uint32(D+80)))
	J = *(*int32)(unsafe.Add(a, uint32(D+76)))
	cp = base.B2i32(uint32(I) < uint32(J))
	if uint32(I) < uint32(J) {
		goto aY
	}
	au = I
aZ:
	if uint32(I) < uint32(J) {
		goto a0
	}
	av = J
a1:
	ac = av
	ad = base.B2i32(uint32(au) <= uint32(av))
	aX = au
	goto aP
aY:
	au = J
	goto aZ
a0:
	av = I
	goto a1
aQ:
	if ad != 0 {
		aZ = ad
		goto aU
	}
	ae = (aX - ac) >> 2
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1479(m, ac, ae, 944)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		a1 = ae
		a2 = D
		a3 = 0
		goto g
	}
	goto aT
aV:
	aw = D
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1479(m, aw, 1542, 944)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cv = m.G1
	if cv == a0 {
		a1 = aZ
		a2 = aw
		a3 = a0
		goto g
	}
	goto f
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ag = cH
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1469(m, ag)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		e = c
		f = ag
		g = s
		h = q
		i = t
		j = u
		k = v
		l = 8
		goto a
	}
	goto ak
al:
	cL = *(*int32)(unsafe.Add(a, uint32(c+52)))
	ah = cL
	goto am
an:
	m.StepsLeft = b - 1
	Fn1469(m, ah)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		e = c
		f = ah
		g = s
		h = q
		i = t
		j = u
		k = v
		l = 9
		goto a
	}
	goto ao
ap:
	ai = ah
	a5 = q
	goto aq
ar:
	a6 = cO
	goto as
at:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 10) != 0 {
		goto a2
	}
a3:
	goto au
a2:
	m.StepsLeft = b - 1
	Fn4376(m, ai, 2884, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		e = c
		f = ai
		g = s
		h = q
		i = t
		j = u
		k = v
		l = 10
		goto a
	}
	goto a3
av:
	cT = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aj = cT
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1469(m, aj)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		e = c
		f = aj
		g = s
		h = q
		i = t
		j = u
		k = v
		l = 11
		goto a
	}
	goto ay
az:
	cX = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ak = cX
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1469(m, ak)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		e = c
		f = ak
		g = s
		h = q
		i = t
		j = u
		k = v
		l = 12
		goto a
	}
	goto aC
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(c+72)))
	al = c1
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1469(m, al)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		e = c
		f = al
		g = s
		h = q
		i = t
		j = u
		k = v
		l = 13
		goto a
	}
	goto aG
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	ay = c5
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1466(m, ay)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		e = ay
		f = al
		g = s
		h = q
		i = t
		j = u
		k = v
		l = 14
		goto a
	}
	goto e
	goto e
}
func Fn5240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, bQ, bR, bS, bT, bU, e, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, c, j, q, k, ae, F, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, af, a0, a1, cc, cd, ce, cf, cg, ch, ci int32
	var l, cj, ck, a2, cl, a3, ag, cm, ah, cn, co, a4, a5, cp, a6, cq int32
	var cr, a7, cs, L, b, N, h, ai, n, aj, G, H, ak, al, ct, cu int32
	var cv, am, a8, cw, O, P, an, ao, cx, a9, ba, cy, bb, bc, bd, be int32
	var cz, bf, ap, bg, bh, bi, o, r, i, p, Q, cA, bj, R, S, bk int32
	var bl, T, bm, aq, bn, cB, cC, U, s, ar, I, cD, cE, bo, cF, t int32
	var cG, cH, as, V, at, cI, bp, cJ, bq, cK, W, X, J, au, cL, cM int32
	var Y, cN, cO, cP, br, bs, cQ, cR, bt, bu, cS, Z, aa, cT, bv, cU int32
	var bw, cV, av, bx, ab, aw, ax, ac, ay, cW, cX, by, bz, bA, bB, bC int32
	var cY, az, aA, aB, aC, aD, aE, aF, aG, aH, cZ, bD, c0, c1, c2, c3 int32
	var c4, c5, c6, bE, c7, c8, c9, da, db, dc, dd, bF, de, df, aI, dg int32
	var bG, bH, dh, di, dj, dk, dl, dm, dn, bI, do, dp, dq, dr, ds, dt int32
	var du, aJ, aK, K, ad, aL, aM, aN, aO, aP, dv, dw, dx, bJ, aQ, bK int32
	var bL, bM, aR, bN, bO, bP, dy, dz, dA, dB, u, v, w, x, y, z int32
	var A, B, C, D, E, dC, dD, dE, dF, dG, dH, f, dI, dJ, dK int32
	g = 0
	bQ = m.G1
	if bQ == 2 {
		goto b
	}
	c = l0
	j = l1
	q = l2
	k = l3
	ae = l4
	F = l5
	aS = g
	aT = g
	aU = g
	aV = g
	aW = g
	aX = g
	aY = g
	aZ = g
	af = g
	a0 = g
	a1 = g
c:
	cc = m.G1
	if cc == 2 {
		goto d
	}
	l = g
e:
	cj = m.G1
	if cj == 0 {
		goto f
	}
	L = q
	b = aS
	N = aT
	h = aU
	ai = aV
	n = aW
	aj = aX
	G = aY
	H = aZ
	ak = a0
	al = a1
g:
	ct = m.G1
	if ct == 0 {
		goto h
	}
	O = L
	P = N
	an = ai
	ao = aj
i:
	cx = m.G1
	a9 = 0
	if base.B2i32(cx == a9)|base.B2i32(l == a9) != 0 {
		goto j
	}
k:
	bb = O
	bc = P
	bd = an
	be = ao
l:
	cz = m.G1
	if cz == 0 {
		goto m
	}
	o = bb
	r = bc
	i = bd
	p = be
	Q = af
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	U = o
	s = F
	ar = r
	I = Q
p:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	t = U
r:
	cG = m.G1
	if cG == 0 {
		goto s
	}
	W = j
	X = k
	J = ar
	au = h
t:
	cL = m.G1
	if cL == 0 {
		goto u
	}
	Y = W
v:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	br = Y
x:
	bs = br
y:
	cQ = m.G1
	if cQ == 0 {
		goto z
	}
	Z = bs
	aa = au
A:
	cT = m.G1
	if cT == 0 {
		goto B
	}
	ab = c
	aw = Z
	ax = X
	ac = aa
	ay = i
C:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	by = ab
	bz = aw
	bA = ax
	bB = ac
	bC = ay
F:
	cY = m.G1
	if cY == 0 {
		goto G
	}
	az = by
	aA = bz
	aB = t
	aC = bA
	aD = s
	aE = J
	aF = bB
	aG = bC
	aH = I
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
J:
	du = m.G1
	if du == 0 {
		goto K
	}
	aJ = az
	aK = aA
	K = aB
	ad = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
L:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 5) != 0 {
		goto M
	}
N:
	dx = m.G1
	if dx == 0 {
		goto O
	}
	bJ = aJ
	aQ = aK
	bK = K
	bL = ad
	bM = aL
	aR = aM
	bN = aN
	bO = aO
	bP = aP
P:
	dy = m.G1
	if dy == 0 {
		goto Q
	}
R:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 6) != 0 {
		goto S
	}
T:
	dB = m.G1
	if dB == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 68
	bU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bV
	j = cb
	q = bW
	k = bX
	ae = bY
	F = bZ
	aS = b0
	aT = b1
	aU = b2
	aV = b3
	aW = b4
	aX = b5
	aY = b6
	aZ = b7
	af = b8
	a0 = b9
	a1 = ca
	goto c
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = E
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = al
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 68
	m.StepsLeft = d
	return 0
d:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	l = ci
	goto e
f:
	ck = m.G0
	a2 = ck + -64
	m.G0 = a2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q+20))))
	if cl == 1 {
		goto V
	}
	a3 = 1431634051
W:
	ag = 8
	cm = *(*int32)(unsafe.Add(a, uint32(q+ag)))
	ah = 12
	cn = *(*int32)(unsafe.Add(a, uint32(q+ah)))
	co = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(co+ag)))
	a5 = a4 + ag
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cr+ah)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a7+ah))))
	L = a7
	b = a2
	N = base.B2i32(cs&32 == 0)
	h = cp
	ai = a5
	n = cq
	aj = a6
	G = a4
	H = cn
	ak = a3
	al = cm
	goto g
V:
	a3 = 1431635075
	goto W
h:
	if N != 0 {
		bb = L
		bc = N
		bd = ai
		be = aj
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if n&1 != 0 {
		goto X
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n+8)))
	am = cv
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	cw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	O = L + 8
	P = b + 20
	an = am
	ao = a8
	goto i
X:
	am = int32(uint32(n) >> 17)
	goto Y
j:
	ba = 0
	m.StepsLeft = d - 1
	Fn5351(m, P, O, ba)
	a = m.M
	d = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		u = c
		v = j
		w = O
		x = k
		y = F
		z = P
		A = h
		B = an
		C = ao
		D = af
		E = ba
		goto a
	}
	goto k
m:
	bf = c + 8
	ap = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = 28
	bh = ap - bg
	bi = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	o = ap
	r = bi
	i = bh
	p = bf
	Q = base.B2i32(uint32(bh) <= uint32(bi+bg))
	goto n
o:
	if Q != 0 {
		az = c
		aA = j
		aB = o
		aC = k
		aD = F
		aE = r
		aF = h
		aG = i
		aH = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	bj = 8
	R = r + bj
	*(*int32)(unsafe.Add(a, uint32(R))) = ak
	*(*int32)(unsafe.Add(a, uint32(r+4))) = al
	*(*int64)(unsafe.Add(a, uint32(o-bj))) = 0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	bk = 12
	*(*int32)(unsafe.Add(a, uint32(o-bk))) = R
	*(*int32)(unsafe.Add(a, uint32(o-20))) = S
	*(*int32)(unsafe.Add(a, uint32(o-24))) = r + bk
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(o-bl))) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	T = *(*int32)(unsafe.Add(a, uint32(h+bl)))
	bm = base.B2i32(T < S)
	if bm == S {
		goto Z
	}
	bn = bm
aa:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = F
	cB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	U = cC
	s = cB
	ar = bn
	I = R
	goto p
Z:
	aq = base.B2i32(uint32(T) < uint32(k)) | base.B2i32(k < T)
	if aq != 0 {
		aJ = c
		aK = j
		K = T
		ad = k
		aL = F
		aM = aq
		aN = h
		aO = i
		aP = R
		goto L
	}
	bn = aq
	goto aa
q:
	m.StepsLeft = d - 1
	cE = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, k, ae, U)
	a = m.M
	d = m.StepsLeft
	bo = 1
	cF = m.G1
	if cF == bo {
		u = c
		v = j
		w = U
		x = k
		y = s
		z = ar
		A = h
		B = i
		C = p
		D = I
		E = bo
		goto a
	}
	t = cE
	goto r
s:
	cH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	as = cH + 28
	if j != as {
		goto ab
	}
	bp = h
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = cJ ^ -1
	cK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = base.B2i32(bq&cK == 0)
	X = bq
	J = as
	au = bp
	goto t
ab:
	V = c + 68
	at = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if at&2 == 0 {
		bJ = c
		aQ = j
		bK = t
		bL = at
		bM = s
		aR = as
		bN = V
		bO = i
		bP = I
		goto P
	}
	cI = at & 253
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cI)
	bp = V
	goto ac
u:
	if W != 0 {
		bs = W
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Y = cM
	goto v
w:
	m.StepsLeft = d - 1
	cO = Fn4380(m, Y, 0)
	a = m.M
	d = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		u = c
		v = Y
		w = t
		x = X
		y = s
		z = J
		A = au
		B = i
		C = p
		D = I
		E = 2
		goto a
	}
	br = cO
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = J
	cR = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bt = 12
	bu = *(*int32)(unsafe.Add(a, uint32(cR+bt)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bu+bt))))
	Z = base.B2i32(cS&64 == 0)
	aa = bu
	goto A
B:
	if Z != 0 {
		by = c
		bz = Z
		bA = X
		bB = aa
		bC = i
		goto F
	}
	bv = 8
	cU = *(*int32)(unsafe.Add(a, uint32(G+bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(cU+20)))
	if n&1 != 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n+8)))
	av = cV
ae:
	bx = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ab = b + 20
	aw = bx
	ax = bw
	ac = aa + bv
	ay = av
	goto C
ad:
	av = int32(uint32(n) >> 17)
	goto ae
D:
	m.StepsLeft = d - 1
	Fn5351(m, ab, ac, 0)
	a = m.M
	d = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		u = ab
		v = aw
		w = t
		x = ax
		y = s
		z = J
		A = ac
		B = ay
		C = p
		D = I
		E = 3
		goto a
	}
	goto E
G:
	m.G0 = b - -64
	m.StepsLeft = d
	return t
I:
	bD = 0
	c0 = m.G1
	if c0 == 2 {
		goto af
	}
	bE = bD
ag:
	c7 = m.G1
	if c7 == 2 {
		goto ah
	}
	bF = bD
ai:
	de = m.G1
	if de == 0 {
		goto aj
	}
	aI = bE
ak:
	dg = m.G1
	bG = 0
	if base.B2i32(dg == bG)|base.B2i32(bF == bG) != 0 {
		goto al
	}
am:
	di = m.G1
	if di == 0 {
		goto an
	}
ao:
	dt = m.G1
	if dt == 1 {
		u = az
		v = aA
		w = aB
		x = aC
		y = aD
		z = aE
		A = aF
		B = aG
		C = p
		D = aH
		E = 4
		goto a
	}
	goto J
af:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bE = c6
	goto ag
ap:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bI
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aI
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bI
	goto ao
ah:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bF = dd
	goto ai
aj:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = df
	goto ak
al:
	bH = 1
	m.StepsLeft = d - 1
	Fn4899(m, aI, bH)
	a = m.M
	d = m.StepsLeft
	dh = m.G1
	if dh == bH {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = d - 1
	Fn4903(m, ad, K, K)
	a = m.M
	d = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		u = aJ
		v = aK
		w = K
		x = ad
		y = aL
		z = aM
		A = aN
		B = aO
		C = p
		D = aP
		E = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	goto R
S:
	m.StepsLeft = d - 1
	Fn1035(m, 16901828, b)
	a = m.M
	d = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		u = bJ
		v = aQ
		w = bK
		x = bL
		y = bM
		z = aR
		A = bN
		B = bO
		C = p
		D = bP
		E = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+208)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+184)))
	if uint32(e) <= uint32(d) {
		b = c
	} else {
		if l1 == 0 {
			b = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			if f&48 == 0 {
				b = c
			} else {
				g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))))
				b = h&1 ^ 1
			}
		}
	}
	return b
}
func Fn5663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cT, cU, cV, cW, cX, v, cY, cZ, c0, c1, c2, c3, c4, bu, az int32
	var bv, bw, bx, by, bz, c5, c6, c7, c8, c9, da, db, bA, dc, Z, dd int32
	var bB, c, f, bC, bD, d, e, k, l, de, df, g, h, dg, bE, bF int32
	var dh, bG, di, w, N, aA, u, dj, O, dk, bH, dl, bI, dm, dn, aa int32
	var do, bJ, bK, dp, bL, ab, R, dq, bM, dr, ds, bN, dt, ac, du, bO int32
	var aB, dv, dw, P, ad, x, dx, S, bP, aC, ae, dy, dz, dA, T, dB int32
	var bQ, bR, aD, af, U, dC, bS, V, bT, dD, dE, ag, dF, dG, dH, ah int32
	var dI, dJ, ai, bU, bV, dK, bW, aE, aj, Q, dL, bX, aF, aG, aH, aI int32
	var aJ, aK, dM, dN, ak, bY, aL, aM, aN, aO, dO, bZ, dP, dQ, al, b0 int32
	var b1, W, am, an, dR, ao, b2, b3, dS, ap, aq, aP, dT, dU, dV, y int32
	var dW, dX, b4, dY, ar, b5, b6, X, as, at, dZ, au, b7, b8, d0, av int32
	var aw, aQ, d1, d2, d3, z, d4, d5, b9, d6, aR, aS, aT, aU, aV, aW int32
	var d7, d8, aX, aY, aZ, a0, a1, a2, d9, ea, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, eb, ec, bb, ax, ca, cb, cc, bc, bd, be, ed, cd, ce, bf int32
	var cf, bg, cg, ch, ee, ef, eg, eh, ei, ej, ek, bh, ci, cj, ck, cl int32
	var cm, bi, bj, cn, el, A, B, ay, bk, bl, em, bm, en, eo, ep, eq int32
	var er, es, et, bn, eu, co, cp, cq, ev, cr, cs, bo, bp, ew, ct, cu int32
	var cv, bq, cw, cx, cy, cz, br, cA, cB, cC, bs, cD, cE, cF, ex, cG int32
	var ey, ez, eA, cH, eB, eC, cI, eD, eE, eF, eG, eH, eI, eJ, cJ, bt int32
	var cK, cL, cM, cN, cO, cP, eK, eL, cQ, n, i, j, o, p, q, r int32
	var s, eM, cR, t, eN, cS, Y, eO, C, D, E, F, G, H, I, J int32
	var eP, eQ, eR, eS, eT, eU, K, eV, eW, eX int32
	L = 0
	cT = m.G1
	if cT == 2 {
		goto j
	}
	bu = l0
	az = l1
	bv = L
	bw = L
	bx = L
	by = L
	bz = L
k:
	c5 = m.G1
	if c5 == 2 {
		goto l
	}
	bA = L
m:
	dc = m.G1
	if dc != 0 {
		goto n
	}
	Z = base.B2i32(az == 0)
o:
	dd = m.G1
	if dd == 0 {
		goto p
	}
	bB = bx
q:
	c = bu
	f = az
	bC = Z
	bD = bw
	d = bB
	e = bA
	k = by
	l = bz
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto s
	}
	g = bC
	h = bD
t:
	dg = m.G1
	if dg == 0 {
		goto u
	}
	w = g
	N = h
	aA = k
	u = l
v:
	dj = m.G1
	if dj == 0 {
		goto w
	}
	O = aA
x:
	dk = m.G1
	if O != 0 {
		goto y
	}
	bH = 1
z:
	if bH != 0 {
		goto A
	}
	bK = w
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	ab = f
	R = bK
D:
	dq = m.G1
	if R != 0 {
		goto E
	}
	bM = 1
F:
	if bM != 0 {
		goto G
	}
	aB = R
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	P = ab
	ad = aB
	x = O
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	aC = ad
	ae = N
L:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	T = aC
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	aD = T
	af = ae
	U = d
P:
	dC = m.G1
	if af != 0 {
		goto Q
	}
	bS = 1
R:
	if bS == 0 {
		aE = aD
		aj = af
		Q = U
		goto f
	}
	V = aD
	bT = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = m.G1
	if dD == 0 {
		goto T
	}
	ag = bT
U:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	ah = ag
W:
	dI = m.G1
	if dI == 0 {
		goto X
	}
	bV = ah
Y:
	dK = m.G1
	if dK != 0 {
		goto Z
	}
	bW = 0
aa:
	aE = V
	aj = bV
	Q = bW
f:
	dL = m.G1
	if dL == 0 {
		goto ab
	}
	aF = P
	aG = aE
	aH = aj
	aI = Q
	aJ = x
	aK = u
ac:
	dM = m.G1
	if dM == 0 {
		goto ad
	}
	ak = aF
	bY = aG
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	al = ak
	b0 = bY
	b1 = aL
	W = aM
	am = aN
	an = aO
ag:
	dR = m.G1
	if dR == 0 {
		goto ah
	}
	ap = al
	aq = b0
	aP = b1
ai:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 4) != 0 {
		goto aj
	}
	y = aq
ak:
	dW = m.G1
	if dW == 0 {
		goto al
	}
	ar = ap
	b5 = y
	b6 = aP
	X = W
	as = am
	at = an
am:
	dZ = m.G1
	if dZ == 0 {
		goto an
	}
	av = ar
	aw = b5
	aQ = b6
ao:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
	z = aw
aq:
	d4 = m.G1
	if d4 == 0 {
		goto ar
	}
	aR = av
	aS = z
	aT = aQ
	aU = X
	aV = as
	aW = at
as:
	d7 = m.G1
	if d7 == 0 {
		goto at
	}
	aX = aR
	aY = aS
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
au:
	d9 = m.G1
	if d9 == 0 {
		goto av
	}
	a3 = c
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	a8 = e
	a9 = a1
	ba = a2
aw:
	eb = m.G1
	if eb == 0 {
		goto ax
	}
	bb = a3
	ax = a4
	ca = a5
	cb = a6
	cc = a7
	bc = a8
	bd = a9
	be = ba
ay:
	ed = m.G1
	if ed == 0 {
		goto az
	}
	A = bb
	B = ax
	ay = ca
	bk = cb
	bl = cc
aA:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(bc == 6) != 0 {
		goto aB
	}
aC:
	eJ = m.G1
	if eJ == 0 {
		t = ay
		goto a
	}
	cJ = A
	bt = B
	cK = ay
	cL = bk
	cM = bl
	cN = bc
	cO = bd
	cP = be
aD:
	eK = m.G1
	if eK == 0 {
		goto aE
	}
	cQ = bt
aF:
	n = cJ
	i = cQ
	j = cK
	o = cL
	p = cM
	q = cN
	r = cO
	s = cP
b:
	eM = m.G1
	if i != 0 {
		goto aG
	}
	cR = 1
aH:
	if cR == 0 {
		c = n
		f = i
		bC = j
		bD = o
		d = p
		e = q
		k = r
		l = s
		goto r
	}
	t = j
a:
	eN = m.G1
	if eN != 0 {
		goto aI
	}
	cS = 0
aJ:
	Y = cS
e:
	eO = m.G1
	if eO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 28
	cX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = cY
	az = c4
	bv = cZ
	bw = c0
	bx = c1
	by = c2
	bz = c3
	goto k
c:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = J
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(K))) = C
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = I
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 28
	m.StepsLeft = b
	return 0
l:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bA = db
	goto m
n:
	Z = bv
	goto o
p:
	if Z != 0 {
		t = Z
		goto a
	}
	bB = 0
	goto q
s:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	g = 0
	h = df - 4
	goto t
u:
	switch h {
	case 0:
		aX = f
		aY = g
		aZ = h
		a0 = d
		a1 = k
		a2 = l
		goto au
	default:
		Y = g
		goto e
	case 7:
	case 13, 97, 103, 120, 127, 128:
		goto aL
	case 43:
		aR = f
		aS = g
		aT = h
		aU = d
		aV = k
		aW = l
		goto as
	case 46:
		cJ = c
		bt = f
		cK = g
		cL = h
		cM = d
		cN = e
		cO = k
		cP = l
		goto aD
	case 63:
		al = f
		b0 = g
		b1 = h
		W = d
		am = k
		an = l
		goto ag
	case 94:
		bb = c
		ax = f
		ca = g
		cb = h
		cc = d
		bc = e
		bd = k
		be = l
		goto ay
	case 110:
		a3 = c
		a4 = f
		a5 = g
		a6 = h
		a7 = d
		a8 = e
		a9 = k
		ba = l
		goto aw
	case 112:
		aF = f
		aG = g
		aH = h
		aI = d
		aJ = k
		aK = l
		goto ac
	case 136:
		ak = f
		bY = g
		aL = h
		aM = d
		aN = k
		aO = l
		goto ae
	case 142:
		ar = f
		b5 = g
		b6 = h
		X = d
		as = k
		at = l
		goto am
	}
	bF = f + 36
	dh = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = f + 28
	di = *(*int32)(unsafe.Add(a, uint32(bG)))
	w = di
	N = bF
	aA = bG
	u = base.B2i32(dh == 0)
	goto v
aL:
	if d != 0 {
		goto aM
	}
	bE = f
aN:
	m.StepsLeft = b
	return bE
aM:
	bE = d
	goto aN
w:
	if u != 0 {
		P = f
		ad = w
		x = aA
		goto J
	}
	O = base.B2i32(w == 0)
	goto x
y:
	bH = dk
	goto z
A:
	dl = m.G1
	bI = 0
	if base.B2i32(dl == bI)|base.B2i32(e == bI) != 0 {
		goto aO
	}
	aa = w
aP:
	do = m.G1
	if aa != 0 {
		goto aQ
	}
	bJ = 1
aR:
	if bJ == 0 {
		Y = aa
		goto e
	}
	bK = aa
	goto B
aO:
	m.StepsLeft = b - 1
	dm = Fn5663(m, c, w)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		C = c
		D = f
		E = w
		F = N
		G = d
		H = O
		I = u
		J = 0
		goto c
	}
	aa = dm
	goto aP
aQ:
	bJ = do
	goto aR
C:
	bL = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ab = bL
	R = base.B2i32(bL == 0)
	goto D
E:
	bM = dq
	goto F
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 1) != 0 {
		goto aS
	}
	ac = R
aT:
	du = m.G1
	if ac != 0 {
		goto aU
	}
	bO = 1
aV:
	if bO == 0 {
		Y = ac
		goto e
	}
	aB = ac
	goto H
aS:
	m.StepsLeft = b - 1
	ds = Fn5663(m, c, ab)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dt = m.G1
	if dt == bN {
		C = c
		D = ab
		E = R
		F = N
		G = d
		H = O
		I = u
		J = bN
		goto c
	}
	ac = ds
	goto aT
aU:
	bO = du
	goto aV
I:
	dw = *(*int32)(unsafe.Add(a, uint32(N)))
	n = c
	i = dw
	j = aB
	o = N
	p = d
	q = e
	r = O
	s = u
	goto b
K:
	S = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if ad == 0 {
		goto aW
	}
	bP = base.B2i32(S == 0)
	if S == 0 {
		t = bP
		goto a
	}
	aC = bP
	ae = S
	goto L
aW:
	n = c
	i = S
	j = ad
	o = S
	p = d
	q = e
	r = x
	s = u
	goto b
M:
	m.StepsLeft = b - 1
	dz = Fn5663(m, c, ae)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		C = c
		D = P
		E = aC
		F = ae
		G = d
		H = x
		I = u
		J = 2
		goto c
	}
	T = dz
	goto N
O:
	if T == 0 {
		t = T
		goto a
	}
	if d != 0 {
		goto aX
	}
	bQ = T
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = bR
	af = base.B2i32(bR == 0)
	U = bQ
	goto P
aX:
	bQ = d
	goto aY
Q:
	bS = dC
	goto R
T:
	dE = *(*int32)(unsafe.Add(a, uint32(V+56)))
	ag = dE
	goto U
V:
	m.StepsLeft = b - 1
	dG = Fn5663(m, c, ag)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		C = c
		D = P
		E = V
		F = ag
		G = U
		H = x
		I = u
		J = 3
		goto c
	}
	ah = dG
	goto W
X:
	dJ = base.B2i32(ah == 0)
	if ah == 0 {
		bV = dJ
		goto Y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(V+60)))
	bU = base.B2i32(ai == 0)
	if ai == 0 {
		aE = ai
		aj = bU
		Q = U
		goto f
	}
	V = ai
	bT = bU
	goto S
Z:
	bW = U
	goto aa
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if bX != 0 {
		n = c
		i = bX
		j = Q
		o = aj
		p = Q
		q = e
		r = x
		s = u
		goto b
	}
	Y = Q
	goto e
ad:
	dN = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	n = c
	i = dN
	j = aG
	o = aH
	p = aI
	q = e
	r = aJ
	s = aK
	goto b
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	dP = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bZ+dP<<2-4)))
	n = c
	i = dQ
	j = bZ
	o = aL
	p = aM
	q = e
	r = aN
	s = aO
	goto b
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(al+36)))
	if ao == 0 {
		t = ao
		goto a
	}
	b2 = al + 40
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dS = base.B2i32(b3 == 0)
	if b3 == 0 {
		t = ao
		goto a
	}
	ap = b2
	aq = ao
	aP = dS
	goto ai
aj:
	m.StepsLeft = b - 1
	dU = Fn5663(m, c, aq)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		C = c
		D = ap
		E = aq
		F = aP
		G = W
		H = am
		I = an
		J = 4
		goto c
	}
	y = dU
	goto ak
al:
	dX = base.B2i32(y == 0)
	if y == 0 {
		t = y
		goto a
	}
	if W != 0 {
		goto aZ
	}
	b4 = y
a0:
	dY = *(*int32)(unsafe.Add(a, uint32(ap)))
	n = c
	i = dY
	j = y
	o = dX
	p = b4
	q = e
	r = am
	s = an
	goto b
aZ:
	b4 = W
	goto a0
an:
	au = *(*int32)(unsafe.Add(a, uint32(ar+36)))
	if au == 0 {
		t = au
		goto a
	}
	b7 = ar + 40
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	d0 = base.B2i32(b8 == 0)
	if b8 == 0 {
		t = au
		goto a
	}
	av = b7
	aw = au
	aQ = d0
	goto ao
ap:
	m.StepsLeft = b - 1
	d2 = Fn5663(m, c, aw)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		C = c
		D = av
		E = aw
		F = aQ
		G = X
		H = as
		I = at
		J = 5
		goto c
	}
	z = d2
	goto aq
ar:
	d5 = base.B2i32(z == 0)
	if z == 0 {
		t = z
		goto a
	}
	if X != 0 {
		goto a1
	}
	b9 = z
a2:
	d6 = *(*int32)(unsafe.Add(a, uint32(av)))
	n = c
	i = d6
	j = z
	o = d5
	p = b9
	q = e
	r = as
	s = at
	goto b
a1:
	b9 = X
	goto a2
at:
	d8 = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	n = c
	i = d8
	j = aS
	o = aT
	p = aU
	q = e
	r = aV
	s = aW
	goto b
av:
	ea = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	n = c
	i = ea
	j = aY
	o = aZ
	p = a0
	q = e
	r = a1
	s = a2
	goto b
ax:
	ec = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	n = a3
	i = ec
	j = a5
	o = a6
	p = a7
	q = a8
	r = a9
	s = ba
	goto b
az:
	cd = bb + 276
	ce = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	bf = ce + 1
	cf = 7
	bg = bf & cf
	if uint32(cf) <= uint32(ce) {
		goto a3
	}
	cj = cd
a4:
	ck = cj
	cl = bg
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ck)))
	bi = cl - 1
	if bi != 0 {
		ck = cm
		cl = bi
		goto a5
	}
	bj = cm
	cn = bi
a6:
	el = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	A = bj + 4
	B = el
	ay = bj
	bk = bf
	bl = cn
	goto aA
a3:
	cg = bf & -8
	ch = cd
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ch)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bh = *(*int32)(unsafe.Add(a, uint32(ek)))
	ci = cg - 8
	if ci != 0 {
		cg = ci
		ch = bh
		goto a7
	}
	if bg == 0 {
		bj = bh
		cn = bg
		goto a6
	}
	cj = bh
	goto a4
aB:
	bm = 0
	en = m.G1
	if en == 2 {
		goto a8
	}
	bn = bm
a9:
	eu = m.G1
	if eu == 0 {
		goto ba
	}
	cp = bm
	cq = bm
bb:
	ev = m.G1
	if ev == 0 {
		goto bc
	}
bd:
	ex = m.G1
	cG = 0
	if base.B2i32(ex == cG)|base.B2i32(bn == cG) != 0 {
		goto be
	}
bf:
	ez = m.G1
	if ez == 0 {
		goto bg
	}
d:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(bn == 1) != 0 {
		goto bh
	}
bi:
	eC = m.G1
	if eC == 0 {
		goto bj
	}
g:
	eI = m.G1
	if eI == 1 {
		C = A
		D = B
		E = ay
		F = bk
		G = bl
		H = bd
		I = be
		J = 6
		goto c
	}
	goto aC
h:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = cI
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	goto g
a8:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bn = et
	goto a9
ba:
	co = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cp = co
	cq = base.B2i32(8 < uint32(co))
	goto bb
bc:
	if cq == 0 {
		goto bk
	}
	cu = cp - 1
	cv = *(*int32)(unsafe.Add(a, uint32(A+8)))
	bq = 16
	cw = 73244475
	cx = (B ^ int32(uint32(B)>>(uint(bq)%32))) * cw
	cy = (int32(uint32(cx)>>(uint(bq)%32)) ^ cx) * cw
	cz = int32(uint32(cy)>>(uint(bq)%32)) ^ cy
	br = cz
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = br & cu
	cB = *(*int32)(unsafe.Add(a, uint32(cA*24+cv)))
	if cB == 0 {
		goto d
	}
	if B == cB {
		bs = cA
		cD = cv
		goto i
	}
	cC = br + 1
	if cu&(cz^cC) != 0 {
		br = cC
		goto bl
	}
	goto d
i:
	if bs == -1 {
		goto d
	}
	cE = cD + bs*24 + 16
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF != -1 {
		goto bm
	}
	goto bd
bk:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if cr == 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(A+8)))
	bo = cs
	bp = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ew == B {
		bs = bp
		cD = cs
		goto i
	}
	ct = bp + 1
	if cr != ct {
		bo = bo + 24
		bp = ct
		goto bn
	}
	goto d
bm:
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF + 1
	goto g
be:
	m.StepsLeft = b - 1
	Fn5941(m, 16868825, 16864238, 906, 16861400)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		cI = 0
		goto h
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn5941(m, 16868805, 16864238, 903, 16861400)
	a = m.M
	b = m.StepsLeft
	cH = 1
	eB = m.G1
	if eB == cH {
		cI = cH
		goto h
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	eL = *(*int32)(unsafe.Add(a, uint32(bt+24)))
	cQ = eL
	goto aF
aG:
	cR = eM
	goto aH
aI:
	cS = t
	goto aJ
aK:
	m.StepsLeft = b
	return Y
}
func Fn5710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, co, cp, cq, cr, cs, t, ct, cu, cv, cw, cx, cy, cz, f, J int32
	var aX, aY, aZ, F, j, cA, cB, cC, cD, cE, cF, cG, h, cH, cI, a0 int32
	var a1, cJ, i, c, G, cK, a2, V, u, v, cL, a3, W, cM, cN, cO int32
	var cP, cQ, a4, cR, cS, X, a5, cT, cU, cV, cW, cX, cY, cZ, a6, c0 int32
	var c1, Y, d, c2, a7, a8, c3, a9, ba, c4, bb, bc, c5, c6, bd, be int32
	var c7, c8, c9, da, bf, db, dc, bg, bh, dd, de, df, dg, ay, az, dh int32
	var bi, di, dj, dk, dl, dm, dn, do, dp, dq, bj, dr, ds, dt, bk, du int32
	var w, dv, aA, aB, bl, dw, aC, bm, dx, bn, bo, bp, bq, aD, K, Z int32
	var dy, br, dz, dA, dB, aa, ab, dC, bs, dD, dE, dF, dG, dH, aE, dI int32
	var dJ, dK, L, N, ac, dL, dM, dN, dO, dP, dQ, dR, bt, dS, dT, bu int32
	var dU, bv, dV, dW, dX, dY, dZ, d0, d1, d2, d3, aF, d4, d5, d6, d7 int32
	var d8, bw, d9, ea, g, aG, aH, aI, ad, eb, ec, ed, bx, ae, x, y int32
	var z, ee, af, ef, eg, eh, ei, ej, by, ek, el, ag, bz, em, en, eo int32
	var ep, eq, er, es, bA, et, eu, ah, e, ev, bB, bC, ew, bD, bE, ex int32
	var bF, bG, ey, ez, bH, bI, eA, eB, eC, eD, bJ, eE, eF, bK, bL, eG int32
	var eH, eI, eJ, aJ, aK, eK, bM, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var bN, eU, eV, eW, bO, eX, H, eY, eZ, e0, ai, aj, I, e1, bP, e2 int32
	var e3, e4, e5, e6, aL, e7, e8, e9, O, P, ak, fa, fb, fc, fd, fe int32
	var ff, fg, bQ, fh, fi, bR, fj, bS, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, aM, ft, fu, fv, fw, fx, bT, fy, bU, bV, bW, fz, aN, bX, fA int32
	var bY, bZ, Q, b0, fB, fC, A, al, b1, am, an, fD, R, b2, ao, fE int32
	var fF, fG, ap, fH, fI, fJ, aO, fK, B, b3, b4, b5, b6, fL, b7, fM int32
	var b8, fN, aq, ar, as, at, au, fO, aP, fP, fQ, fR, fS, fT, fU, fV int32
	var aQ, fW, b9, C, ca, fX, fY, fZ, f0, cb, f1, f2, f3, cc, f4, f5 int32
	var cd, f6, f7, f8, f9, ga, gb, gc, gd, ge, av, aR, gf, aS, gg, gh int32
	var gi, gj, gk, S, gl, gm, gn, gp, gq, aT, aU, aV, ce, cf, gr, gs int32
	var gt, gu, gv, gw, gx, cg, gy, gz, ch, ci, gA, T, s, gB, gC, aw int32
	var gD, cj, gE, gF, ck, gG, aW, gH, gI, gJ, cl, gK, gL, gM, gN, gO int32
	var gP, U, gQ, gR, gS, cm, gT, cn, ax, gU, k, l, n, o, p, q int32
	var r, gV, gW, gX, gY, gZ, g0, D, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, g9 int64
	_, _ = di, eL
	E = 0
	co = m.G1
	if co == 2 {
		goto k
	}
	f = l0
	J = l1
	aX = E
	aY = E
	aZ = E
	F = E
	j = E
l:
	cA = m.G1
	if cA == 2 {
		goto m
	}
	h = E
n:
	cH = m.G1
	if cH == 0 {
		goto o
	}
	i = aX
	c = aY
	G = aZ
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	u = J
	v = G
r:
	cL = m.G1
	a3 = 0
	if base.B2i32(cL == a3)|base.B2i32(h == a3) != 0 {
		goto s
	}
	w = u
t:
	dv = m.G1
	if dv == 0 {
		goto u
	}
	aD = i
	K = v
	Z = F
v:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	dA = m.G1
	if dA == 0 {
		goto y
	}
	aa = f
	ab = aD
z:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	d8 = m.G1
	if d8 == 0 {
		goto C
	}
	g = aa
	aG = w
	aH = ab
	aI = K
	ad = Z
D:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	ed = m.G1
	if ed == 0 {
		goto G
	}
	x = aG
	y = aH
	z = aI
H:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	H = x
J:
	eY = m.G1
	if eY == 0 {
		goto K
	}
	ai = y
	aj = z
	I = ad
L:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
N:
	fx = m.G1
	if fx == 0 {
		goto O
	}
	A = g
	al = H
	b1 = ai
	am = aj
	an = I
P:
	fD = m.G1
	if fD == 0 {
		goto Q
	}
	ao = b1
R:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
T:
	fG = m.G1
	if fG != 0 {
		goto U
	}
	ap = (al + 1) & 65535
V:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
	aO = ap
X:
	fK = m.G1
	if fK == 0 {
		ax = aO
		goto c
	}
	B = A
	b3 = aO
	b4 = ao
	b5 = am
	b6 = an
Y:
	fL = m.G1
	if fL == 0 {
		goto Z
	}
	aq = b3
	ar = b4
	as = b5
	at = b6
	au = j
aa:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 8) != 0 {
		goto ab
	}
ac:
	gc = m.G1
	if gc == 0 {
		goto ad
	}
	av = aq
	aR = ar
ae:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(h == 9) != 0 {
		goto af
	}
	cn = av
ag:
	ax = cn
c:
	gU = m.G1
	if gU == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 28
	cs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = ct
	J = cz
	aX = cu
	aY = cv
	aZ = cw
	F = cx
	j = cy
	goto l
a:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = r
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = q
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 28
	m.StepsLeft = b
	return 0
m:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	h = cG
	goto n
o:
	cI = m.G0
	a0 = cI + -64
	m.G0 = a0
	a1 = f + 200
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	i = a1
	c = a0
	G = cJ - 5
	goto p
q:
	switch G {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 35, 60, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 82, 83, 84, 85, 86, 87, 89, 90, 91, 92, 93, 94, 95, 97, 99, 101, 102, 103, 104, 113:
		g = f
		aG = J
		aH = i
		aI = G
		ad = F
		goto D
	default:
		B = f
		b3 = J
		b4 = i
		b5 = G
		b6 = F
		goto Y
	case 12, 17, 19, 20, 21, 25, 26, 28, 45, 46, 48, 54, 55, 56, 108, 109, 110, 111, 114, 120, 127, 131, 136, 138, 140, 146, 147, 151, 152, 153, 154, 155:
	case 145:
		A = f
		al = J
		b1 = i
		am = G
		an = F
		goto P
	}
	a2 = 164
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a2
	V = *(*int32)(unsafe.Add(a, uint32(f+180)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	u = c + 40
	v = c + 52
	goto r
s:
	W = 0
	cM = m.G1
	if cM == 2 {
		goto ai
	}
	X = f
	a5 = W
aj:
	cT = m.G1
	if cT == 2 {
		goto ak
	}
	a6 = W
al:
	c0 = m.G1
	if c0 == 0 {
		goto am
	}
	ay = X
	az = a5
an:
	dh = m.G1
	bi = 0
	if base.B2i32(dh == bi)|base.B2i32(a6 == bi) != 0 {
		goto ao
	}
ap:
	dk = m.G1
	if dk == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	du = m.G1
	if du == 1 {
		k = f
		l = u
		n = i
		o = v
		p = F
		q = j
		r = 0
		goto a
	}
	w = bk
	goto t
ai:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(a4)))
	cS = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	X = cR
	a5 = cS
	goto aj
ar:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ay
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = az
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bk = 0
	goto d
ak:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a6 = cZ
	goto al
am:
	c1 = m.G0
	Y = c1 - 16
	m.G0 = Y
	m.StepsLeft = b - 1
	d = Fn6054(m, 1, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(Y))) = 52
		dg = *(*int32)(unsafe.Add(a, _consts[18]))
		ay = dg
		az = Y
		goto an
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	a7 = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	c3 = base.B2i32(a8 == 164)
	if a8 == 164 {
		goto as
	}
	a9 = v
at:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	c4 = base.B2i32(ba == 164)
	if ba == 164 {
		goto au
	}
	bb = u
av:
	bc = 0
	if c4 == bc {
		goto aw
	}
	bd = W
	be = W
ax:
	c7 = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	da = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bf = 0
	if c3 == bf {
		goto ay
	}
	bg = bc
	bh = bf
az:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	dd = 143
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dd)
	de = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(de)
	g4 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g4
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = df
	m.G0 = Y + 16
	bk = d
	goto d
as:
	a9 = i
	goto at
au:
	bb = i
	goto av
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bd = c6
	be = c5
	goto ax
ay:
	db = *(*int32)(unsafe.Add(a, uint32(v+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bg = dc
	bh = db
	goto az
ao:
	m.StepsLeft = b - 1
	di = Fn6012(m, ay, 16925499, az)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto ar
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aA = *(*int32)(unsafe.Add(a, uint32(f+208)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = base.B2i32(aB == 151)
	if bl == 0 {
		goto aA
	}
aB:
	aC = aA - 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dx = base.B2i32(bm == 64)
	if bm == 64 {
		goto aC
	}
	bn = aA
aD:
	bo = aC
	bp = bn
	bq = dx
aE:
	aD = bo
	K = bp
	Z = bq
	goto v
aA:
	dw = base.B2i32(aB != 24)
	if aB != 24 {
		bo = dw
		bp = aA
		bq = bl
		goto aE
	}
	goto aB
aC:
	bn = aC
	goto aD
w:
	m.StepsLeft = b - 1
	Fn5627(m, f)
	a = m.M
	b = m.StepsLeft
	br = 1
	dz = m.G1
	if dz == br {
		k = f
		l = w
		n = aD
		o = K
		p = Z
		q = j
		r = br
		goto a
	}
	goto x
y:
	dB = *(*int32)(unsafe.Add(a, uint32(f+192)))
	aa = dB
	ab = w + 40
	goto z
A:
	bs = 0
	dD = m.G1
	if dD == 2 {
		goto aF
	}
	L = ab
	N = aa
	ac = K
aG:
	dL = m.G1
	if dL == 2 {
		goto aH
	}
	bt = bs
aI:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto aJ
	}
	bu = base.B2i32(uint32(N) <= uint32(ac))
aK:
	if base.B2i32(dS == 0)&bu == 0 {
		goto aL
	}
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
e:
	d7 = m.G1
	if d7 == 1 {
		k = aa
		l = w
		n = ab
		o = K
		p = Z
		q = j
		r = 2
		goto a
	}
	goto B
aF:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	L = dI
	N = dJ
	ac = dK
	goto aG
aO:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = L
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ac
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	goto e
aH:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bt = dR
	goto aI
aJ:
	bu = bs
	goto aK
aL:
	dU = m.G1
	bv = 0
	if base.B2i32(dU == bv)|base.B2i32(bt == bv) != 0 {
		goto aP
	}
aQ:
	dW = m.G1
	if dW == 0 {
		goto aR
	}
	goto aM
aP:
	m.StepsLeft = b - 1
	Fn5941(m, 16854282, 16864318, 19, 16788098)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aO
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ac - N
	goto e
C:
	bw = w + 2
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	ea = d9 | 16
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(ea)
	ax = w
	goto c
E:
	m.StepsLeft = b - 1
	Fn5627(m, g)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		k = g
		l = aG
		n = aH
		o = aI
		p = ad
		q = j
		r = 3
		goto a
	}
	goto F
G:
	bx = 164
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	ae = *(*int32)(unsafe.Add(a, uint32(g+180)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	x = c + 52
	y = g + 188
	z = c + 40
	goto H
I:
	af = 0
	ef = m.G1
	if ef == 2 {
		goto aS
	}
	ag = g
	bz = af
aT:
	em = m.G1
	if em == 2 {
		goto aU
	}
	bA = af
aV:
	et = m.G1
	if et == 0 {
		goto aW
	}
	aJ = ag
	aK = bz
aX:
	eK = m.G1
	bM = 0
	if base.B2i32(eK == bM)|base.B2i32(bA == bM) != 0 {
		goto aY
	}
aZ:
	eN = m.G1
	if eN == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eX = m.G1
	if eX == 1 {
		k = g
		l = x
		n = y
		o = z
		p = ad
		q = j
		r = 4
		goto a
	}
	H = bO
	goto J
aS:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(by)))
	el = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ag = ek
	bz = el
	goto aT
a1:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aK
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 8
	bO = 0
	goto f
aU:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bA = es
	goto aV
aW:
	eu = m.G0
	ah = eu - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	e = Fn6054(m, 1, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(ah))) = 52
		eJ = *(*int32)(unsafe.Add(a, _consts[18]))
		aJ = eJ
		aK = ah
		goto aX
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	bB = ev + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	ew = base.B2i32(bC == 164)
	if bC == 164 {
		goto a2
	}
	bD = z
a3:
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	ex = base.B2i32(bE == 164)
	if bE == 164 {
		goto a4
	}
	bF = x
a5:
	bG = 0
	if ex == bG {
		goto a6
	}
	bH = af
	bI = af
a7:
	eA = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	eB = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(y+8)))
	eD = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bJ = 0
	if ew == bJ {
		goto a8
	}
	bK = bG
	bL = bJ
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = eC
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eD
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bB
	eG = 143
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(eG)
	eH = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(eH)
	g5 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g5
	eI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = eI
	m.G0 = ah + 16
	bO = e
	goto f
a2:
	bD = y
	goto a3
a4:
	bF = y
	goto a5
a6:
	ey = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(x+8)))
	bH = ez
	bI = ey
	goto a7
a8:
	eE = *(*int32)(unsafe.Add(a, uint32(z+8)))
	eF = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bK = eF
	bL = eE
	goto a9
aY:
	m.StepsLeft = b - 1
	eL = Fn6012(m, aJ, 16925499, aK)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto a1
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eZ = *(*int32)(unsafe.Add(a, uint32(g+196)))
	e0 = *(*int32)(unsafe.Add(a, uint32(g+192)))
	ai = e0
	aj = eZ
	I = H + 40
	goto L
M:
	bP = 0
	e2 = m.G1
	if e2 == 2 {
		goto ba
	}
	O = I
	P = ai
	ak = aj
bb:
	fa = m.G1
	if fa == 2 {
		goto bc
	}
	bQ = bP
bd:
	fh = m.G1
	fi = m.G1
	if fi != 0 {
		goto be
	}
	bR = base.B2i32(uint32(P) <= uint32(ak))
bf:
	if base.B2i32(fh == 0)&bR == 0 {
		goto bg
	}
bh:
	fm = m.G1
	if fm == 0 {
		goto bi
	}
g:
	fw = m.G1
	if fw == 1 {
		k = g
		l = H
		n = ai
		o = aj
		p = I
		q = j
		r = 5
		goto a
	}
	goto N
ba:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 12
	e6 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	O = e7
	P = e8
	ak = e9
	goto bb
bj:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = O
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ak
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 12
	goto g
bc:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bQ = fg
	goto bd
be:
	bR = bP
	goto bf
bg:
	fj = m.G1
	bS = 0
	if base.B2i32(fj == bS)|base.B2i32(bQ == bS) != 0 {
		goto bk
	}
bl:
	fl = m.G1
	if fl == 0 {
		goto bm
	}
	goto bh
bk:
	m.StepsLeft = b - 1
	Fn5941(m, 16854282, 16864318, 19, 16788098)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bj
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak - P
	goto g
O:
	bT = *(*int32)(unsafe.Add(a, uint32(g+368)))
	if bT != 0 {
		goto bn
	}
	bV = 16
	bW = *(*int32)(unsafe.Add(a, uint32(I+4)))
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if bW == 0 {
		Q = bV
		goto b
	}
	aN = fz
	bX = bW
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if 0 <= fA {
		goto bp
	}
	Q = 0
b:
	b0 = H + 2
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	fC = Q | fB
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(fC)
	ax = H
	goto c
bn:
	if bT == 17232336 {
		goto bq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(g+288)))
	if fy == 17232360 {
		goto br
	}
	bU = 0
bs:
	Q = bU
	goto b
bq:
	Q = 4
	goto b
br:
	bU = 8
	goto bs
bp:
	bY = 1
	bZ = bX - bY
	if bZ != 0 {
		aN = aN + bY
		bX = bZ
		goto bo
	}
	Q = bV
	goto b
Q:
	R = *(*int32)(unsafe.Add(a, uint32(A+28)))
	g6 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(c))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g9
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b2
	ao = b2
	goto R
S:
	m.StepsLeft = b - 1
	Fn5627(m, A)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		k = A
		l = al
		n = ao
		o = am
		p = an
		q = j
		r = 6
		goto a
	}
	goto T
U:
	ap = al
	goto V
W:
	m.StepsLeft = b - 1
	fI = Fn5675(m, A, c, 0, ap)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		k = A
		l = ap
		n = ao
		o = am
		p = an
		q = j
		r = 7
		goto a
	}
	aO = fI
	goto X
Z:
	b7 = B + 204
	fM = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = B + 208
	fN = *(*int32)(unsafe.Add(a, uint32(b8)))
	aq = b8
	ar = b7
	as = B + 264
	at = fM
	au = fN
	goto aa
ab:
	aP = 0
	fP = m.G1
	if fP == 2 {
		goto bt
	}
	aQ = aP
bu:
	fW = m.G1
	if fW == 0 {
		goto bv
	}
	C = aP
	ca = aP
bw:
	fX = m.G1
	if fX == 0 {
		goto bx
	}
	f0 = m.G1
	cb = 0
	if base.B2i32(f0 == cb)|base.B2i32(aQ == cb) != 0 {
		goto by
	}
bz:
	f2 = m.G1
	if f2 == 0 {
		goto bA
	}
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aQ == 1) != 0 {
		goto bB
	}
bC:
	f5 = m.G1
	if f5 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gb = m.G1
	if gb == 1 {
		k = B
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = 8
		goto a
	}
	goto ac
i:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = cd
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	goto h
bt:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aQ = fV
	goto bu
bv:
	m.StepsLeft = b - 1
	b9 = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	C = b9
	ca = base.B2i32(b9 == 0)
	goto bw
bx:
	if ca == 0 {
		goto bE
	}
bF:
	goto h
bE:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 275
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = at
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(C)+21)) = uint8(fY)
	fZ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fZ
	m.StepsLeft = b - 1
	Fn5589(m, as, C)
	a = m.M
	b = m.StepsLeft
	goto bF
by:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		cd = 0
		goto i
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	cc = 1
	f4 = m.G1
	if f4 == cc {
		cd = cc
		goto i
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gd = *(*int32)(unsafe.Add(a, uint32(ar)))
	ge = *(*int32)(unsafe.Add(a, uint32(aq)))
	av = ge
	aR = gd
	goto ae
af:
	aS = 0
	gg = m.G1
	if gg == 2 {
		goto bG
	}
	aT = B
	aU = aR
	aV = av
	ce = aS
	cf = aS
bH:
	gr = m.G1
	if gr == 2 {
		goto bI
	}
	cg = aS
bJ:
	gy = m.G1
	if gy == 0 {
		goto bK
	}
	T = ce
	s = cf
bL:
	gB = m.G1
	if gB == 0 {
		goto bM
	}
	aw = aT
bN:
	gD = m.G1
	cj = 0
	if base.B2i32(gD == cj)|base.B2i32(cg == cj) != 0 {
		goto bO
	}
	ck = aw
bP:
	gG = m.G1
	if gG == 0 {
		goto bQ
	}
	aW = ck
bR:
	gH = m.G1
	if gH == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gT = m.G1
	if gT == 1 {
		k = B
		l = av
		n = aR
		o = as
		p = at
		q = au
		r = 9
		goto a
	}
	cn = cm
	goto ag
bG:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 20
	gk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(S)))
	gm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aT = gl
	aU = gm
	aV = gn
	ce = gq
	cf = gp
	goto bH
bT:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = T
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 20
	cm = 0
	goto j
bI:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cg = gx
	goto bJ
bK:
	gz = m.G0
	ch = 16
	ci = gz - ch
	m.G0 = ci
	m.StepsLeft = b - 1
	gA = Fn6054(m, 1, ch)
	a = m.M
	b = m.StepsLeft
	T = ci
	s = gA
	goto bL
bM:
	if s != 0 {
		aW = aT
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 16
	gC = *(*int32)(unsafe.Add(a, _consts[18]))
	aw = gC
	goto bN
bO:
	m.StepsLeft = b - 1
	gE = Fn6012(m, aw, 16925499, T)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto bT
	}
	ck = gE
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aU
	gI = 103
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	cl = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(aW))) = cl
	m.G0 = T + 16
	cm = s
	goto j
ah:
	m.G0 = c - -64
	m.StepsLeft = b
	return ax
}
