package p55

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p45"
	"math"
	"unsafe"
)

func Fn271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ba, bb, bc, bd, be, e, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, h, N, ax, D, E, F, O, G, H, I, J, bq, br, bs int32
	var bt, bu, bv, bw, l, bx, by, bz, bA, P, bB, bC, bD, ay, bE, bF int32
	var az, Q, bG, aA, bH, bI, R, bJ, S, bK, bL, bM, bN, bO, p, bP int32
	var bQ, bR, bS, bT, bU, T, ae, af, ag, ah, aB, bV, bW, bX, bY, bZ int32
	var b0, b1, aC, b2, b3, ai, b4, aD, b5, b6, aE, b7, b8, b9, ca, cb int32
	var cc, cd, q, ce, cf, cg, aF, aG, ch, aj, ci, aH, ak, cj, aI, ck int32
	var aJ, cl, U, i, V, cm, cn, co, c, cp, aK, aL, aM, n, r, aN int32
	var aO, al, g, o, K, cq, W, cr, cs, ct, aP, aQ, cu, X, Y, Z int32
	var cv, cw, cx, am, cy, aa, cz, aR, aS, cA, an, ao, cB, aT, cC, ab int32
	var aU, aV, aW, aX, cD, aY, aZ, j, k, ap, cE, a0, cF, cG, L, cH int32
	var cI, cJ, a1, ac, cK, aq, ar, cL, cM, as, cN, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, at, au, av, aw, cO, ad, cP, s, t, u, v, w, x int32
	var y, z, A, B, C, cQ, cR, cS, cT, cU, cV, f, cW, cX, cY int32
	d = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	h = l0
	N = d
	ax = d
	D = d
	E = d
	F = d
	O = d
	G = d
	H = d
	I = d
	J = d
h:
	bq = m.G1
	if bq == 2 {
		goto i
	}
	l = d
j:
	bx = m.G1
	if bx == 0 {
		goto k
	}
	P = ax
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	Q = P
n:
	bG = m.G1
	aA = 0
	if base.B2i32(bG == aA)|base.B2i32(l == aA) != 0 {
		goto o
	}
	R = Q
p:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	aj = E
r:
	ci = m.G1
	if ci == 0 {
		ad = aj
		goto b
	}
	aH = R
	ak = aj
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	U = N
	i = aH
	V = O
u:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	c = ak
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	aL = V
	aM = G
	n = H
	r = I
y:
	aN = U
	aO = D
	al = F
	g = aL
	o = aM
	K = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if cq == 0 {
		goto A
	}
	X = aN
	Y = aO
	Z = al
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	am = X
D:
	cy = m.G1
	if cy != 0 {
		goto E
	}
	aa = base.B2i32(am&-3 == 0)
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	j = aa
	k = Y
	ap = Z
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
	L = K
J:
	cH = m.G1
	if cH == 0 {
		goto K
	}
	ac = ap
L:
	cK = m.G1
	if cK == 0 {
		goto M
	}
	ar = ac
N:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
P:
	as = ar
d:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	a8 = j
	a9 = as
R:
	at = a8
	au = k
	av = a9
	aw = L
e:
	cO = m.G1
	if cO == 0 {
		goto S
	}
	ad = c
b:
	cP = m.G1
	if cP == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 44
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = bf
	N = bo
	ax = bp
	D = bh
	E = bj
	F = bg
	O = bi
	G = bk
	H = bl
	I = bm
	J = bn
	goto h
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = C
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 44
	m.StepsLeft = b
	return 0
i:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	l = bw
	goto j
k:
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	bA = Fn4896(m, bz)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(bA != 0)
	goto l
m:
	if P != 0 {
		aH = P
		ak = E
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	ay = Fn4907(m, bD)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto U
	}
	az = 0
V:
	Q = az
	goto n
U:
	bE = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	az = bF
	goto V
o:
	m.StepsLeft = b - 1
	bH = Fn4347(m, Q)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		s = N
		t = Q
		u = D
		v = E
		w = F
		x = O
		y = G
		z = H
		A = I
		B = J
		C = 0
		goto a
	}
	R = bH
	goto p
q:
	S = 0
	bK = m.G1
	if bK == 2 {
		goto W
	}
	T = h
	ae = R
	af = S
	ag = S
	ah = 98
	aB = S
X:
	bV = m.G1
	if bV == 2 {
		goto Y
	}
	aC = S
Z:
	b2 = m.G1
	if b2 == 0 {
		goto aa
	}
	ai = aB
ab:
	b4 = m.G1
	aD = 0
	if base.B2i32(b4 == aD)|base.B2i32(aC == aD) != 0 {
		goto ac
	}
	aE = T
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	ch = m.G1
	if ch == aG {
		s = N
		t = R
		u = D
		v = E
		w = F
		x = O
		y = G
		z = H
		A = I
		B = J
		C = aG
		goto a
	}
	aj = aF
	goto r
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	T = bP
	ae = bQ
	af = bR
	ag = bS
	ah = bT
	aB = bU
	goto X
af:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ai
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
	aF = 0
	goto f
Y:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aC = b1
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	ai = b3
	goto ab
ac:
	m.StepsLeft = b - 1
	b5 = Fn869(m, T, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto af
	}
	aE = b5
	goto ad
ae:
	aF = aE
	goto f
t:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&8192 != 0 {
		goto ag
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = ck
ah:
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	U = cl
	i = h + 8
	V = aJ
	goto u
ag:
	aJ = int32(uint32(aI)>>15) & 127
	goto ah
v:
	m.StepsLeft = b - 1
	cn = Fn169(m, U, V)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		s = U
		t = i
		u = D
		v = ak
		w = F
		x = V
		y = G
		z = H
		A = I
		B = J
		C = 2
		goto a
	}
	c = cn
	goto w
x:
	aK = 0
	aL = aK
	aM = aK
	n = c + 8
	r = h + 16
	goto y
A:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W&8192 == 0 {
		goto ai
	}
	ct = base.B2i32(int32(uint32(W)>>15)&127 <= g)
	if int32(uint32(W)>>15)&127 <= g {
		ad = c
		goto b
	}
	aP = i
	aQ = ct
aj:
	cu = *(*int32)(unsafe.Add(a, uint32(aP+o)))
	X = cu
	Y = W
	Z = aQ
	goto B
ai:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if cr <= g {
		ad = c
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = cs
	aQ = al
	goto aj
C:
	m.StepsLeft = b - 1
	cw = Fn5057(m, X)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		s = X
		t = i
		u = Y
		v = c
		w = Z
		x = g
		y = o
		z = n
		A = r
		B = K
		C = 3
		goto a
	}
	am = cw
	goto D
E:
	aa = am
	goto F
G:
	if aa != 0 {
		at = aa
		au = Y
		av = Z
		aw = K
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = aR & 8192
	if aS != 0 {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	an = cA
al:
	ao = 2
	if an == 0 {
		ab = ao
		goto c
	}
	if g < 0 {
		ab = ao
		goto c
	}
	if an <= g {
		ab = ao
		goto c
	}
	if aS != 0 {
		goto am
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = cB
an:
	cC = *(*int32)(unsafe.Add(a, uint32(aT+o)))
	ab = cC
c:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = 0
	aW = base.B2i32(aU&8192 == aV)
	if aW == aV {
		goto ao
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = aW
	aZ = cD
ap:
	j = ab
	k = aZ
	ap = aY
	goto H
ak:
	an = int32(uint32(aR)>>15) & 127
	goto al
am:
	aT = i
	goto an
ao:
	aX = int32(uint32(aU) >> 15)
	aY = aX
	aZ = aX & 127
	goto ap
I:
	a0 = 1
	m.StepsLeft = b - 1
	cF = Fn184(m, c, a0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == a0 {
		s = j
		t = i
		u = k
		v = c
		w = ap
		x = g
		y = o
		z = n
		A = r
		B = K
		C = 4
		goto a
	}
	L = cF
	goto J
K:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI&32 != 0 {
		goto aq
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a1 = cJ
ar:
	*(*int32)(unsafe.Add(a, uint32(a1+k<<2))) = j
	ac = base.B2i32(j == 0)
	goto L
aq:
	a1 = n
	goto ar
M:
	if ac != 0 {
		as = ac
		goto d
	}
	aq = j & 3
	if aq != 0 {
		as = aq
		goto d
	}
	ar = aq
	goto N
O:
	m.StepsLeft = b - 1
	Fn1499(m, L, j)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		s = j
		t = i
		u = k
		v = c
		w = ar
		x = g
		y = o
		z = n
		A = r
		B = L
		C = 5
		goto a
	}
	goto P
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = 0
	a4 = base.B2i32(a2&8192 == a3)
	if a4 != a3 {
		a7 = k + 1
		*(*int32)(unsafe.Add(a, uint32(n))) = a7
		a8 = a7
		a9 = a4
		goto R
	}
	a5 = a2 & -4161537
	a6 = a5 | (k<<15 + 32768)
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	at = a6
	au = k
	av = a5
	aw = L
	goto e
S:
	aN = at
	aO = au
	al = av
	g = g + 1
	o = o + 4
	K = aw
	goto z
T:
	m.StepsLeft = b
	return ad
}
func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bs, bt, bu, bv, bw, d, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, k, l, c, aK, aL, aM, q, r, aN, s, bH, bI, bJ, bK, bL int32
	var bM, bN, t, bO, bP, aO, X, bQ, aP, C, Y, n, u, bR, D, bS int32
	var bT, bU, Z, bV, E, aa, ab, bW, aQ, ac, bX, aR, v, bY, bZ, b0 int32
	var b1, b2, w, b3, b4, b5, b6, b7, F, x, aS, aT, aU, b8, b9, ca int32
	var cb, cc, cd, ce, ad, cf, cg, aV, ch, ci, g, ae, cj, ck, cl, G int32
	var af, cm, aW, aX, cn, co, ag, cp, cq, cr, ah, ai, aj, cs, ak, ct int32
	var cu, cv, aY, aZ, a0, a1, cw, cx, cy, cz, cA, cB, y, cC, cD, cE int32
	var cF, cG, al, a2, a3, a4, z, H, A, a5, h, o, a6, cH, a7, cI int32
	var cJ, a8, cK, a9, am, B, cL, an, cM, cN, ao, cO, ap, I, aq, ar int32
	var as, at, au, av, cP, ba, cQ, cR, bb, aw, ax, ay, bc, bd, be, cS int32
	var az, cT, aA, bf, J, bg, bh, aB, K, bi, i, p, bj, cU, aC, cV int32
	var cW, bk, cX, L, aD, cY, cZ, c0, bl, c1, aE, aF, aG, c2, c3, bm int32
	var aH, aI, bn, c4, bo, c5, bp, aJ, bq, N, c6, br, j, c7, O, P int32
	var Q, R, S, T, U, V, W, c8, c9, da, db, dc, dd, e, de, df int32
	var dg int32
	_ = ct
	f = 0
	bs = m.G1
	if bs == 2 {
		goto g
	}
	k = l0
	l = l1
	c = l2
	aK = f
	aL = f
	aM = f
	q = f
	r = f
	aN = f
	s = f
h:
	bH = m.G1
	if bH == 2 {
		goto i
	}
	t = f
j:
	bO = m.G1
	if bO == 0 {
		goto k
	}
	C = aK
	Y = aL
	n = aM
	u = aN
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	E = k
	aa = C
	ab = Y
n:
	bW = m.G1
	if E != 0 {
		goto o
	}
	aQ = 1
p:
	ac = 0
	bX = m.G1
	if base.B2i32(bX == ac)|base.B2i32(t == ac) != 0 {
		goto q
	}
	aR = ac
r:
	if aR != 0 {
		goto s
	}
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	a2 = E
	a3 = ab
	a4 = n
	z = r
	H = s
v:
	A = a2
	a5 = aa
	h = a3
	o = a4
	a6 = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto x
	}
	am = a5
	B = a6
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	ao = am
A:
	cO = m.G1
	if cO == 0 {
		goto B
	}
	I = A
	aq = ao
	ar = h
	as = o
	at = B
	au = z
	av = H
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	bb = I
	aw = aq
	ax = ar
	ay = as
	bc = at
	bd = au
	be = av
G:
	cS = m.G1
	if cS != 0 {
		goto H
	}
	az = base.B2i32(aw == 0)
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	bf = az
	J = l
	bg = ax
	bh = ay
	aB = bd
K:
	K = bf
	bi = aw
	i = bg
	p = bh
	bj = bc
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if cU == 0 {
		goto M
	}
	L = bi
	aD = bj
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(t == 3) != 0 {
		goto O
	}
	bl = L
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	aF = i
	aG = p
R:
	c2 = m.G1
	if c2 == 0 {
		goto S
	}
	N = aF
c:
	c6 = m.G1
	if c6 != 0 {
		goto T
	}
	br = 0
U:
	j = br
a:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 40
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bx
	l = bG
	c = by
	aK = bz
	aL = bA
	aM = bB
	q = bC
	r = bD
	aN = bE
	s = bF
	goto h
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = W
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 40
	m.StepsLeft = b
	return 0
i:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	t = bN
	goto j
k:
	bP = m.G0
	aO = bP - 16
	m.G0 = aO
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&8192 != 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aP = bQ
X:
	C = base.B2i32(2 <= uint32(k))
	Y = X
	n = aP
	u = aO
	goto l
W:
	aP = int32(uint32(X)>>15) & 127
	goto X
m:
	if C != 0 {
		I = k
		aq = C
		ar = Y
		as = n
		at = q
		au = r
		av = s
		goto C
	}
	D = 0
	if n == D {
		j = D
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	m.StepsLeft = b - 1
	bU = Fn4896(m, bT)
	a = m.M
	b = m.StepsLeft
	Z = base.B2i32(bU != 0)
	bV = base.B2i32(k == 0)
	if k == 0 {
		bb = bV
		aw = Z
		ax = D
		ay = n
		bc = q
		bd = r
		be = s
		goto G
	}
	E = base.B2i32(Z == 0)
	aa = Z
	ab = D
	goto n
o:
	aQ = bW
	goto p
q:
	aR = aQ
	goto r
s:
	v = 0
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	F = 16857708
	x = v
	aS = v
	aT = v
	aU = v
Z:
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	ad = v
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	g = aS
	ae = aT
ad:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	G = ae
	af = aU
af:
	cm = m.G1
	aW = 0
	if base.B2i32(cm == aW)|base.B2i32(ad == aW) != 0 {
		goto ag
	}
	ag = x
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	ah = F
	ai = ag
	aj = G
aj:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ad == 1) != 0 {
		goto ak
	}
d:
	cv = m.G1
	if cv == 0 {
		goto al
	}
e:
	cF = m.G1
	if cF == 1 {
		O = E
		P = l
		Q = aa
		R = ab
		S = n
		T = q
		U = r
		V = s
		W = 0
		goto b
	}
	goto t
Y:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	F = b3
	x = b7
	aS = b4
	aT = b5
	aU = b6
	goto Z
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a1
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = af
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	goto e
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ad = ce
	goto ab
ac:
	cg = m.G0
	aV = cg - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	ch = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	g = aV
	ae = base.B2i32(ci == 2)
	goto ad
ae:
	if ae != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	m.StepsLeft = b - 1
	ck = Fn5106(m, g+8)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = ck
	af = cl
	goto af
ag:
	aX = 0
	m.StepsLeft = b - 1
	cn = Fn1023(m, aX, G, af, F, x)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aY = F
		aZ = x
		a0 = G
		a1 = aX
		goto f
	}
	ag = cn
	goto ah
ai:
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	cr = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = cq
	ai = cr
	aj = g + 12
	goto aj
ak:
	ak = 1
	m.StepsLeft = b - 1
	ct = Fn5004(m, ah, ai, ak, aj)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == ak {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		goto f
	}
	goto d
al:
	m.G0 = g + 16
	goto e
u:
	al = 0
	a2 = al
	a3 = al
	a4 = al
	z = c + 8
	H = c + 16
	goto v
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&8192 == 0 {
		goto am
	}
	if uint32(int32(uint32(a7)>>15)&127) <= uint32(o) {
		j = h
		goto a
	}
	a8 = z
an:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(A+a8)))
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	am = a9
	B = cK
	goto y
am:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if cI <= o {
		j = h
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = cJ
	goto an
z:
	an = 1
	m.StepsLeft = b - 1
	cM = Fn5050(m, B, 141, an, u)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == an {
		O = A
		P = l
		Q = am
		R = h
		S = o
		T = B
		U = z
		V = H
		W = an
		goto b
	}
	ao = cM
	goto A
B:
	if ao&-3 == 0 {
		goto ao
	}
	if h != 0 {
		N = h
		goto c
	}
	ap = 6
ap:
	A = A + 4
	a5 = ap
	h = ap
	o = o + 1
	a6 = B
	goto w
ao:
	ap = h
	goto ap
D:
	ba = 1
	m.StepsLeft = b - 1
	Fn4903(m, I, 0, ba)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == ba {
		O = I
		P = l
		Q = aq
		R = ar
		S = as
		T = at
		U = au
		V = av
		W = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	az = bb
	goto I
J:
	if az != 0 {
		aF = ax
		aG = ay
		goto R
	}
	aA = 0
	bf = aA
	J = c + 8
	bg = aA
	bh = aA
	aB = c + 16
	goto K
M:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&8192 == 0 {
		goto aq
	}
	if uint32(int32(uint32(aC)>>15)&127) <= uint32(p) {
		j = i
		goto a
	}
	bk = J
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(K+bk)))
	L = cX
	aD = aC
	goto N
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if cV <= p {
		j = i
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aB)))
	bk = cW
	goto ar
O:
	m.StepsLeft = b - 1
	cZ = Fn5057(m, L)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		O = K
		P = J
		Q = L
		R = i
		S = p
		T = aD
		U = aB
		V = be
		W = 3
		goto b
	}
	bl = cZ
	goto P
Q:
	if bl&-3 == 0 {
		goto as
	}
	if i != 0 {
		N = i
		goto c
	}
	aE = 6
at:
	K = K + 4
	bi = aE
	i = aE
	p = p + 1
	bj = aD
	goto L
as:
	aE = i
	goto at
S:
	if aG <= 0 {
		j = aF
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = 0
	aH = bm
	aI = bm
	bn = aG
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c3&8192 != 0 {
		goto av
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bo = c4
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(bo+aH)))
	if c5&-3 == 0 {
		goto ax
	}
	bp = 6
	if aI != 0 {
		N = bp
		goto c
	}
	aJ = bp
ay:
	bq = bn - 1
	if bq != 0 {
		aH = aH + 4
		aI = aJ
		bn = bq
		goto au
	}
	j = aJ
	goto a
av:
	bo = c + 8
	goto aw
ax:
	aJ = aI
	goto ay
T:
	br = N
	goto U
V:
	m.G0 = u + 16
	m.StepsLeft = b
	return j
}
func Fn386(m *base.Module, l0 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a5, a6, a7, a8, a9, h, ba, bb, bc, bd, Y, n, x, o, be int32
	var bf, bg, bh, bi, bj, bk, i, bl, y, bm, G, bn, Z, bo, z, bp int32
	var aa, ab, bq, br, ac, bs, ad, ae, af, ag, ah, c, ai, bt, bu, bv int32
	var A, f, bw, aj, bx, by, bz, bA, bB, p, bC, bD, bE, bF, bG, H int32
	var I, J, K, ak, bH, bI, bJ, bK, bL, bM, bN, al, bO, L, am, bP int32
	var an, ao, N, O, bQ, ap, B, aq, bR, bS, ar, bT, bU, bV, bW, bX int32
	var bY, bZ, q, b0, b1, b2, as, at, b3, d, b4, b5, au, av, C, aw int32
	var b6, ax, b7, b8, b9, P, ca, Q, cb, cc, cd, ce, cf, R, ay, az int32
	var S, aA, aB, aC, aD, aE, T, j, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, cg, ch, aQ, U, V, ci, cj, ck, r, s, t, u, v int32
	var cl, cm, cn, co, cp, cq, k, cr, cs, ct int32
	var cu, cv, e, aR, aS, D, E, W, aT, X, aU, g, aV, aW, aX, aY float64
	var aZ, F, a0, a1, a2, a3, a4, w float64
	l = 0
	a5 = m.G1
	if a5 == 2 {
		goto d
	}
	e = l0
	Y = l
	n = l
	x = l
	o = l
	aR = float64(0)
e:
	be = m.G1
	if be == 2 {
		goto f
	}
	i = l
g:
	bl = m.G1
	if bl == 0 {
		goto h
	}
	y = Y
	D = aR
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	G = y
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	z = G
m:
	bp = m.G1
	aa = 0
	if base.B2i32(bp == aa)|base.B2i32(i == aa) != 0 {
		goto n
	}
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	ac = z
	W = D
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ag = ac
	ah = n
	aU = W
s:
	c = ag
	ai = ah
	g = aU
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	A = ai
	f = x
v:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	d = o
x:
	b4 = m.G1
	if b4 != 0 {
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_ge(e, float64(0)) != 0 {
		goto z
	}
	au = 0
A:
	av = b5&-8193 | au
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	C = av
	aw = base.B2i32(3 < uint32(c))
B:
	b6 = m.G1
	if aw|b6 == 0 {
		goto C
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	P = C
E:
	ca = m.G1
	if ca == 0 {
		goto F
	}
G:
	Q = P
H:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	cd = m.G1
	if cd == 0 {
		goto K
	}
	aM = c
	aN = Q
	aO = f
	aP = d
	a4 = g
L:
	cg = m.G1
	if cg == 0 {
		goto M
	}
	U = aM
	V = aN
N:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 32
	a9 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a9)))
	cu = *(*float64)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(h)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = cu
	Y = ba
	n = bd
	x = bb
	o = bc
	aR = cv
	goto e
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*float64)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 32
	m.StepsLeft = b
	return 0
f:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	i = bk
	goto g
h:
	aS = base.F64_abs(e)
	y = base.F64_eq(aS, math.Float64frombits(uint64(0x7ff0000000000000)))
	D = aS
	goto i
j:
	if y != 0 {
		aM = y
		aN = n
		aO = x
		aP = o
		a4 = D
		goto L
	}
	G = base.F64_ne(e, e)
	goto k
l:
	if G != 0 {
		bo = *(*int32)(unsafe.Add(a, _consts[4]))
		z = bo
		goto m
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto R
	}
	E = e
S:
	Z = base.F64_ge(E, float64(1))
	if Z != 0 {
		ac = Z
		W = E
		goto q
	}
	c = 0
	ai = n
	g = E
	goto t
R:
	E = base.F64_neg(e)
	goto S
n:
	ab = 0
	m.StepsLeft = b - 1
	Fn1016(m, z, 16873158, ab)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		r = z
		s = n
		t = x
		u = o
		w = D
		v = ab
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = 0
	aT = W
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad + 1
	X = base.F64_mul(aT, float64(2.3283064365386963e-10))
	af = base.F64_ge(X, float64(1))
	if af != 0 {
		ad = ae
		aT = X
		goto T
	}
	ag = ae
	ah = af
	aU = X
	goto s
u:
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	A = bv
	f = bu
	goto v
w:
	aj = 0
	bx = m.G1
	if bx == 2 {
		goto U
	}
	H = A
	I = f
	J = 10
	K = 20
	ak = aj
V:
	bH = m.G1
	if bH == 2 {
		goto W
	}
	al = aj
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	N = H
	O = ak
Z:
	bQ = m.G1
	ap = 0
	if base.B2i32(bQ == ap)|base.B2i32(al == ap) != 0 {
		goto aa
	}
	ar = N
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = 1
	b3 = m.G1
	if b3 == at {
		r = c
		s = A
		t = f
		u = o
		w = g
		v = at
		goto a
	}
	d = as
	goto x
U:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = bC
	I = bD
	J = bE
	K = bF
	ak = bG
	goto V
ad:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = B
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = O
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	as = 0
	goto b
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	al = bN
	goto X
Y:
	L = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if L != 0 {
		goto ae
	}
	an = L
	ao = 0
af:
	N = an
	O = ao
	goto Z
ae:
	am = L + 12
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bP
	goto af
aa:
	B = 0
	aq = 1
	m.StepsLeft = b - 1
	bR = Fn1438(m, O, I, J, B, B, B, aq, K)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aq {
		goto ad
	}
	ar = bR
	goto ab
ac:
	as = ar
	goto b
y:
	C = A
	aw = f
	goto B
z:
	au = 8192
	goto A
C:
	ax = C&-245761 | c<<15 | 16384
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	Q = ax
	goto H
D:
	m.StepsLeft = b - 1
	b8 = Fn1544(m, c, 4)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		r = c
		s = C
		t = f
		u = d
		w = g
		v = 2
		goto a
	}
	P = b8
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = P
	goto G
I:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = c
		s = Q
		t = f
		u = d
		w = g
		v = 3
		goto a
	}
	goto J
K:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ce&64 != 0 {
		goto ag
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	R = cf
ah:
	if c == 0 {
		goto c
	}
	ay = c & 3
	if ay == 0 {
		goto ai
	}
	az = c
	S = R + c<<2 - 4
	aA = ay
	aV = g
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = base.F64_mul(aV, float64(4.294967296e+09))
	aB = base.I32_trunc_sat_f64_u(aW)
	*(*int32)(unsafe.Add(a, uint32(S))) = aB
	aX = base.F64_sub(aW, base.F64_convert_i32_u(aB))
	aC = 1
	aD = az - aC
	aE = aA - aC
	if aE != 0 {
		az = aD
		S = S - 4
		aA = aE
		aV = aX
		goto aj
	}
	T = aD
	aY = aX
ak:
	if uint32(c) < 4 {
		goto c
	}
	j = R + T<<2 - 16
	aF = T
	aZ = aY
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = float64(4.294967296e+09)
	a0 = base.F64_mul(aZ, F)
	aG = base.I32_trunc_sat_f64_u(a0)
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aG
	a1 = base.F64_mul(base.F64_sub(a0, base.F64_convert_i32_u(aG)), F)
	aH = base.I32_trunc_sat_f64_u(a1)
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aH
	aI = 4
	a2 = base.F64_mul(base.F64_sub(a1, base.F64_convert_i32_u(aH)), F)
	aJ = base.I32_trunc_sat_f64_u(a2)
	*(*int32)(unsafe.Add(a, uint32(j+aI))) = aJ
	a3 = base.F64_mul(base.F64_sub(a2, base.F64_convert_i32_u(aJ)), F)
	aK = base.I32_trunc_sat_f64_u(a3)
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	aL = aF - aI
	if aL != 0 {
		j = j - 16
		aF = aL
		aZ = base.F64_sub(a3, base.F64_convert_i32_u(aK))
		goto al
	}
c:
	m.StepsLeft = b
	return d
ag:
	R = d + 8
	goto ah
ai:
	T = c
	aY = g
	goto ak
M:
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	if base.F64_lt(e, float64(0)) != 0 {
		goto am
	}
	aQ = 16777625
an:
	U = ch
	V = aQ
	goto N
am:
	aQ = 16777624
	goto an
O:
	m.StepsLeft = b - 1
	Fn1016(m, U, V, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = U
		s = V
		t = aO
		u = aP
		w = a4
		v = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, be, e, n int32
	var r, as, at, au, av, bf, bg, bh, bi, bj, bk, bl, u, bm, bn, aw int32
	var ax, J, s, c, bo, v, w, ay, K, bp, az, L, aA, aB, N, aC int32
	var x, O, aD, aE, P, Q, R, S, T, U, bq, aF, V, br, bs, bt int32
	var bu, bv, W, bw, bx, by, d, aG, aH, bz, bA, bB, bC, bD, bE, bF int32
	var X, bG, bH, bI, aI, bJ, Y, Z, bK, aJ, bL, bM, f, bN, bO, bP int32
	var bQ, aK, bR, bS, aL, aM, bT, bU, bV, bW, bX, bY, aa, bZ, b0, b1 int32
	var y, b2, ab, b3, aN, aO, k, aP, ac, ad, ae, b4, b5, af, ag, g int32
	var o, aQ, b6, aR, z, h, b7, aS, A, aT, p, aU, aV, aW, aX, B int32
	var t, C, D, b8, aY, b9, E, ah, ca, aZ, cb, cc, F, G, cd, ce int32
	var cf, a0, H, ai, cg, a1, aj, ak, I, ch, ci, cj, a2, i, ck, al int32
	var am, an, ao, ap, aq, ar, cl, cm, cn, co, cp, cq, l, cr, cs, ct int32
	var cu int64
	q = 0
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	e = l0
	n = l1
	r = l2
	as = q
	at = q
	au = q
	av = q
m:
	bf = m.G1
	if bf == 2 {
		goto n
	}
	u = q
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	J = as
	s = at
	c = au
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	S = J
	T = s
	U = av
s:
	bq = m.G1
	aF = 0
	if base.B2i32(bq == aF)|base.B2i32(u == aF) != 0 {
		goto t
	}
	ab = S
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	B = r
	t = ab
	C = T
	D = U
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	E = e
	ah = t
y:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	F = E
	G = ah
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	H = F
	ai = G
h:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	aj = n
	ak = B
	I = ai
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(u == 2) != 0 {
		goto G
	}
	a2 = I
H:
	i = a2
a:
	ck = m.G1
	if ck == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+24))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = a8
	n = be
	r = a9
	as = ba
	at = bb
	au = bc
	av = bd
	goto m
c:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aq
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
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
	u = bl
	goto o
p:
	bn = m.G0
	aw = bn - 16
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	J = ax & 16384
	s = ax
	c = aw
	goto q
r:
	if J == 0 {
		goto J
	}
	w = 1
	ay = s & 229376
	if ay == 0 {
		i = w
		goto a
	}
	K = e + 8
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if bp != 0 {
		P = w
		Q = s
		R = K
		goto d
	}
	if ay == 32768 {
		i = w
		goto a
	}
	az = int32(uint32(s)>>15) & 7
	if az == 0 {
		i = w
		goto a
	}
	N = az
	aC = K
K:
	x = aC + N<<2 - 4
	O = N
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if aD != 0 {
		P = x
		Q = O
		R = aD
		goto d
	}
	aE = O - 1
	if aE != 0 {
		x = x - 4
		O = aE
		goto L
	}
	i = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	S = P
	T = Q
	U = R
	goto s
M:
	L = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if aA != 0 {
		P = aA
		Q = v
		R = L
		goto d
	}
	aB = 1
	if v == aB {
		i = aB
		goto a
	}
	N = v
	aC = L
	goto K
J:
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if v != 0 {
		goto M
	}
	i = 1
	goto a
t:
	V = 0
	br = m.G1
	if br == 2 {
		goto N
	}
	d = r
	aG = V
	aH = V
O:
	bz = m.G1
	if bz == 2 {
		goto P
	}
	X = V
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	Y = aG
	Z = aH
S:
	bK = m.G1
	aJ = 0
	if base.B2i32(bK == aJ)|base.B2i32(X == aJ) != 0 {
		goto T
	}
	f = Y
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
W:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(X == 1) != 0 {
		goto X
	}
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b2 = m.G1
	if b2 == 1 {
		al = e
		am = n
		an = r
		ao = S
		ap = T
		aq = U
		ar = 0
		goto c
	}
	ab = y
	goto u
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	bx = *(*int32)(unsafe.Add(a, uint32(W)+8))
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d = bw
	aG = by
	aH = bx
	goto O
i:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aM
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	y = 0
	goto b
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	X = bF
	goto Q
R:
	if d&1 != 0 {
		goto aa
	}
	if d == 0 {
		goto e
	}
	if d&2 != 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH&31 != 10 {
		goto e
	}
	y = d
	goto b
aa:
	y = d
	goto b
e:
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = bI + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	Y = aI
	Z = bJ
	goto S
T:
	m.StepsLeft = b - 1
	bL = Fn2843(m, d, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aL = Y
		aM = 0
		goto i
	}
	f = bL
	goto U
V:
	if f&1 == 0 {
		goto ab
	}
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bP+8))) = Z
	y = f
	goto b
f:
	goto W
ab:
	if f == 0 {
		goto f
	}
	if f&2 != 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if bO&31 != 10 {
		goto f
	}
	goto ac
X:
	m.StepsLeft = b - 1
	Fn2844(m, d, 16811085, 16784433, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bR = m.G1
	if bR == aK {
		aL = f
		aM = aK
		goto i
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aN = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN))) = ab
	aO = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k&aO != 0 {
		goto ad
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad&8192 != 0 {
		goto ae
	}
	ae = -1
af:
	if ad&16384 == 0 {
		goto ag
	}
	af = int32(uint32(ad)>>15) & 7
	ag = ae
	g = k + 8
j:
	o = af << 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < uint32(g+o) {
		goto ai
	}
aj:
	aR = 0
	if o == aR {
		goto ak
	}
	if o != 0 {
		goto al
	}
	z = 0
am:
	h = o
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+g-1))))
	if b7 != 0 {
		goto ao
	}
	aS = h - 1
	if aS != 0 {
		h = aS
		goto an
	}
	A = 0
k:
	aT = 8 - A
	if aT == 0 {
		p = z
		goto g
	}
	base.MemoryFill(m, A+c, int32(0), aT)
	p = z
g:
	aU = 31
	aV = p >> (uint(aU) % 32)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(uint32(p) >> (uint(aU) % 32))
	B = aX
	t = base.B2i32(1 < uint32(aV^p-aV)) | base.B2i32(7 < uint32(aW))
	C = aW
	D = base.B2i32(aX == n)
	goto w
ad:
	aP = 1
	ac = k >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k>>(uint(aP)%32) ^ ac - ac
	af = aO
	ag = ac | aP
	g = c + 8
	goto j
ae:
	ae = 1
	goto af
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	af = b4
	ag = ae
	g = b5
	goto j
ai:
	aQ = o - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(g+aQ)))
	if b6 == 0 {
		o = aQ
		goto ah
	}
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	p = aR
	goto g
al:
	z = ag
	goto am
ap:
	cu = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cu
	p = z << 1
	goto g
ao:
	if 8 < uint32(h) {
		goto ap
	}
	if h == 0 {
		A = h
		goto k
	}
	base.MemoryCopy(m, c, g, h)
	A = h
	goto k
x:
	if D != 0 {
		F = e
		G = t
		goto C
	}
	aY = base.B2i32(t == 0)
	if t == 0 {
		H = e
		ai = aY
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	E = b9
	ah = aY
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16833027, 0)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cb = m.G1
	if cb == aZ {
		al = E
		am = n
		an = B
		ao = ah
		ap = C
		aq = D
		ar = aZ
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ce = base.B2i32(G == 0)
	if G == 0 {
		H = F
		ai = ce
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if cf&32 != 0 {
		goto aq
	}
	a0 = -1
ar:
	i = a0
	goto a
aq:
	a0 = 1
	goto ar
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = n ^ B
	ak = C<<27 | int32(uint32(a1)>>5)
	I = a1 & 31
	goto F
G:
	m.StepsLeft = b - 1
	ci = Fn415(m, H, aj, ak, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		al = H
		am = aj
		an = ak
		ao = I
		ap = C
		aq = D
		ar = 2
		goto c
	}
	a2 = ci
	goto H
I:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
}
func Fn462(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bx, by, bz, bA, bB, v, bC, bD, bE, bF, bG, c, n, ab, aD int32
	var aE, bH, bI, bJ, bK, bL, bM, bN, d, bO, aF, aG, ac, l, bP, aH int32
	var ad, bQ, bR, bS, bT, bU, ae, bV, bW, bX, w, aI, aJ, bY, bZ, b0 int32
	var b1, b2, b3, b4, aK, b5, b6, b7, af, ag, b8, aL, b9, ca, aM, cb int32
	var cc, cd, ce, cf, cg, ch, ah, ci, cj, ck, aN, cl, r, cm, cn, F int32
	var co, cp, cq, cr, cs, ct, aO, cu, cv, G, ai, cw, cx, cy, cz, cA int32
	var cB, cC, cD, aP, aj, aQ, cE, cF, aR, cG, cH, cI, cJ, cK, cL, cM int32
	var aS, cN, cO, cP, aT, aU, cQ, ak, cR, H, cS, cT, I, cU, cV, cW int32
	var cX, cY, cZ, aV, c0, c1, J, al, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var aW, am, aX, da, db, aY, dc, dd, de, df, dg, dh, di, aZ, dj, dk int32
	var dl, a0, dm, e, dn, do, a1, a2, dp, a3, s, dq, dr, a4, x, a5 int32
	var K, L, ds, dt, du, f, a6, q, dv, a7, an, dw, dx, dy, o, dz int32
	var dA, dB, ao, dC, dD, dE, dF, y, dG, a8, dH, dI, dJ, dK, dL, N int32
	var dM, dN, dO, dP, O, t, P, a9, dQ, dR, dS, dT, dU, dV, dW, Q int32
	var dX, dY, ba, z, dZ, bb, d0, d1, d2, d3, d4, bc, bd, d5, d6, be int32
	var d7, ap, d8, aq, d9, bf, ea, eb, ec, ar, as, ed, ee, ef, eg, eh int32
	var ei, R, ej, ek, el, em, en, eo, S, ep, bg, at, au, eq, er, es int32
	var u, et, bh, bi, bj, T, eu, U, ev, bk, ew, ex, bl, bm, bn, av int32
	var bo, ey, A, V, p, W, ez, eA, bp, B, bq, C, br, bs, aw, X int32
	var ax, Y, eB, eC, eD, ay, bt, az, aA, eE, eF, Z, aa, eG, eH, eI int32
	var aB, bu, bv, bw, eJ, eK, aC, eL, eM, eN, g, h, i, j, k, eO int32
	var eP, eQ, eR, eS, eT, D, eU, eV, eW int32
	_ = ea
	E = 0
	bx = m.G1
	if bx == 2 {
		goto j
	}
	c = l0
	n = l1
	ab = E
	aD = E
	aE = E
k:
	bH = m.G1
	if bH == 2 {
		goto l
	}
	d = E
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	ac = aD
	l = aE
o:
	bP = m.G1
	aH = 0
	if base.B2i32(bP == aH)|base.B2i32(d == aH) != 0 {
		goto p
	}
	r = ac
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	F = ab
s:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	ak = F
u:
	cR = m.G1
	if cR != 0 {
		goto v
	}
	H = base.B2i32(ak == 0)
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	I = H
y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	e = I
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	K = n
	L = r
C:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	du = m.G1
	if du == 0 {
		bm = c
		bn = K
		av = e
		bo = L
		goto F
	}
	f = K
	a6 = e
	q = L
G:
	dv = m.G1
	if dv == 0 {
		goto H
	}
	an = a6
I:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	o = an
K:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	ao = c
M:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
O:
	dE = m.G1
	if dE == 0 {
		goto P
	}
	y = ao
Q:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	S = q
U:
	ep = m.G1
	if S != 0 {
		goto V
	}
	bg = 1
W:
	if bg != 0 {
		goto X
	}
	bj = y
	T = S
Y:
	eu = m.G1
	if eu == 0 {
		goto Z
	}
	U = bj
aa:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 9) != 0 {
		goto ab
	}
	bl = U
ac:
	bm = bl
	bn = f
	av = o
	bo = T
F:
	ey = m.G1
	if ey == 0 {
		goto ad
	}
	A = bm
	V = bn
	p = av
	W = bo
c:
	ez = m.G1
	if ez == 0 {
		goto ae
	}
	X = A
	ax = V
	Y = W
af:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 10) != 0 {
		goto ag
	}
ah:
	eD = m.G1
	if eD == 0 {
		goto ai
	}
	ay = X
	bt = ax
	az = p
	aA = Y
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	Z = ay
	aa = bt
al:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 11) != 0 {
		goto am
	}
an:
	eI = m.G1
	if eI == 0 {
		goto ao
	}
	aB = Z
	bu = aa
	bv = az
	bw = aA
ap:
	eJ = m.G1
	if eJ == 0 {
		goto aq
	}
	aC = aB
ar:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(d == 12) != 0 {
		goto as
	}
at:
	eN = m.G1
	if eN == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bC
	n = bG
	ab = bD
	aD = bE
	aE = bF
	goto k
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = k
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	m.StepsLeft = b
	return 0
l:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	d = bN
	goto m
n:
	aF = m.G0
	aG = aF + -64
	m.G0 = aG
	ac = aF
	l = aG
	goto o
p:
	ad = 0
	bQ = m.G1
	if bQ == 2 {
		goto av
	}
	w = c
	aI = ad
	aJ = ad
aw:
	bY = m.G1
	if bY == 2 {
		goto ax
	}
	aK = ad
ay:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
	af = aI
	ag = aJ
aA:
	b8 = m.G1
	aL = 0
	if base.B2i32(b8 == aL)|base.B2i32(aK == aL) != 0 {
		goto aB
	}
	aM = w
aC:
	cb = m.G1
	if cb == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cl = m.G1
	if cl == 1 {
		g = c
		h = n
		i = ab
		j = ac
		k = 0
		goto a
	}
	r = aN
	goto q
av:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(ae)))
	bW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	w = bV
	aI = bX
	aJ = bW
	goto aw
aE:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = w
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = af
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aN = 0
	goto e
ax:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aK = b4
	goto ay
az:
	m.StepsLeft = b - 1
	b6 = Fn6046(m, w)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[7]))
	af = b6
	ag = b7
	goto aA
aB:
	m.StepsLeft = b - 1
	b9 = Fn4341(m, w, af, ag)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto aE
	}
	aM = b9
	goto aC
aD:
	aN = aM
	goto e
r:
	cn = *(*int32)(unsafe.Add(a, _consts[8]))
	F = cn
	goto s
t:
	cp = m.G1
	if cp == 2 {
		goto aF
	}
	G = F
	ai = r
aG:
	cw = m.G1
	cx = m.G1
	if cx == 2 {
		goto aH
	}
	aP = 0
aI:
	if base.B2i32(cw == 0)|base.B2i32(aP == 0) != 0 {
		goto aJ
	}
	aR = G
aK:
	cG = m.G1
	if cG == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aU = 1
	cQ = m.G1
	if cQ == aU {
		g = c
		h = n
		i = F
		j = r
		k = aU
		goto a
	}
	ak = aT
	goto u
aF:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aO)))
	cv = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	G = cu
	ai = cv
	goto aG
aM:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aj
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = G
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ai
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	aT = 0
	goto f
aH:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aP = cD
	goto aI
aJ:
	aj = 0
	aQ = 1
	m.StepsLeft = b - 1
	cE = Fn4851(m, G, ai, aj, aQ, aj)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aQ {
		goto aM
	}
	aR = cE
	goto aK
aL:
	aT = aR
	goto f
v:
	H = ak
	goto w
x:
	if H != 0 {
		f = n
		a6 = H
		q = r
		goto G
	}
	cT = *(*int32)(unsafe.Add(a, _consts[8]))
	I = cT
	goto y
z:
	cV = m.G1
	if cV == 2 {
		goto aN
	}
	J = I
	al = r
aO:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto aP
	}
	aW = 0
aQ:
	if base.B2i32(c2 == 0)|base.B2i32(aW == 0) != 0 {
		goto aR
	}
	aY = J
aS:
	dc = m.G1
	if dc == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		g = c
		h = n
		i = I
		j = r
		k = 2
		goto a
	}
	e = a0
	goto A
aN:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	J = c0
	al = c1
	goto aO
aU:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = am
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = J
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	a0 = 0
	goto g
aP:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aW = c9
	goto aQ
aR:
	am = 0
	aX = 1
	m.StepsLeft = b - 1
	da = Fn4841(m, J, al, am, aX, am)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aX {
		goto aU
	}
	aY = da
	goto aS
aT:
	a0 = aY
	goto g
B:
	do = base.B2i32(e == 0)
	if e == 0 {
		A = c
		V = n
		p = e
		W = do
		goto c
	}
	a1 = e & 3
	if a1 != 0 {
		A = c
		V = n
		p = e
		W = a1
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	dp = base.B2i32(a2&31 != 2)
	if a2&31 != 2 {
		A = c
		V = n
		p = e
		W = dp
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a3 != 0 {
		goto aV
	}
aW:
	x = 0
aX:
	a5 = base.B2i32(x != n)
	if x != n {
		ay = c
		bt = a5
		az = e
		aA = x
		goto aj
	}
	K = a5
	L = x
	goto C
aV:
	s = a3
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s&3 == 0 {
		goto aZ
	}
a0:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if dr&31 != 28 {
		x = s
		goto aX
	}
a1:
	a4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if a4 != 0 {
		s = a4
		goto aY
	}
	goto aW
aZ:
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	if dq&8223 == 8194 {
		goto a1
	}
	goto a0
D:
	m.StepsLeft = b - 1
	Fn5141(m, e)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = K
		i = e
		j = L
		k = 3
		goto a
	}
	goto E
H:
	a7 = base.B2i32(f == 0)
	if f == 0 {
		aB = c
		bu = f
		bv = a7
		bw = q
		goto ap
	}
	an = a7
	goto I
J:
	m.StepsLeft = b - 1
	dx = Fn445(m, f)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		g = c
		h = f
		i = an
		j = q
		k = 4
		goto a
	}
	o = dx
	goto K
L:
	m.StepsLeft = b - 1
	dA = Fn459(m, o, q)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = c
		h = f
		i = o
		j = q
		k = 5
		goto a
	}
	ao = dA
	goto M
N:
	m.StepsLeft = b - 1
	Fn5141(m, o)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = ao
		h = f
		i = o
		j = q
		k = 6
		goto a
	}
	goto O
P:
	dF = *(*int32)(unsafe.Add(a, _consts[8]))
	y = dF
	goto Q
R:
	a8 = 0
	dH = m.G1
	if dH == 2 {
		goto a2
	}
	O = y
	t = q
	P = o
	a9 = a8
a3:
	dQ = m.G1
	if dQ == 2 {
		goto a4
	}
	Q = a8
a5:
	dX = m.G1
	if dX == 0 {
		goto a6
	}
	z = a9
a7:
	dZ = m.G1
	bb = 0
	if base.B2i32(dZ == bb)|base.B2i32(Q == bb) != 0 {
		goto a8
	}
a9:
	d1 = m.G1
	d2 = m.G1
	if d2 != 0 {
		goto ba
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[9]))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+172))))
	bc = base.B2i32(d4&1 == 0)
bb:
	if bc != 0 {
		goto bc
	}
	bd = 1
bd:
	if bd != 0 {
		goto be
	}
bf:
	ec = m.G1
	if ec == 0 {
		goto bg
	}
h:
	em = m.G1
	if em == 1 {
		g = y
		h = f
		i = o
		j = q
		k = 7
		goto a
	}
	goto S
a2:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 16
	dL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	dN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = dM
	t = dP
	P = dN
	a9 = dO
	goto a3
d:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = as
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = z
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	goto h
a4:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	Q = dW
	goto a5
a6:
	dY = m.G0
	ba = dY - 16
	m.G0 = ba
	z = ba
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4829(m, O, t, P)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		ar = t
		as = 0
		goto d
	}
	goto a9
ba:
	bc = P
	goto bb
bc:
	bd = d1
	goto bd
be:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(Q == 1) != 0 {
		goto bh
	}
	ap = t
bi:
	d8 = m.G1
	if d8 == 0 {
		goto bj
	}
	aq = ap
bk:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(Q == 2) != 0 {
		goto bl
	}
bm:
	goto bf
bh:
	m.StepsLeft = b - 1
	d6 = Fn4347(m, t)
	a = m.M
	b = m.StepsLeft
	be = 1
	d7 = m.G1
	if d7 == be {
		ar = t
		as = be
		goto d
	}
	ap = d6
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ap
	aq = z + 12
	goto bk
bl:
	bf = 1
	m.StepsLeft = b - 1
	ea = Fn5004(m, O, 2865, bf, aq)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bf {
		ar = aq
		as = 2
		goto d
	}
	goto bm
bg:
	m.G0 = z + 16
	goto h
T:
	eo = *(*int32)(unsafe.Add(a, _consts[10]))
	S = eo
	goto U
V:
	bg = ep
	goto W
X:
	at = y
	au = S
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 8) != 0 {
		goto bo
	}
	u = au
bp:
	et = m.G1
	if et == 0 {
		goto bq
	}
	bi = at
br:
	bj = bi
	T = u
	goto Y
bo:
	m.StepsLeft = b - 1
	er = Fn4342(m, 16856690, 9)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = at
		h = f
		i = o
		j = au
		k = 8
		goto a
	}
	u = er
	goto bp
bq:
	*(*int32)(unsafe.Add(a, _consts[10])) = u
	bh = base.B2i32(u == 0)
	if u == 0 {
		at = bh
		au = u
		goto bn
	}
	bi = bh
	goto br
Z:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o
	U = l + 16
	goto aa
ab:
	bk = 1
	m.StepsLeft = b - 1
	ew = Fn5050(m, f, T, bk, U)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bk {
		g = U
		h = f
		i = o
		j = T
		k = 9
		goto a
	}
	bl = ew
	goto ac
ad:
	m.G0 = l - -64
	m.StepsLeft = b
	return av
ae:
	eA = *(*int32)(unsafe.Add(a, _consts[11]))
	if p == 0 {
		goto i
	}
	if p&3 != 0 {
		goto i
	}
	B = p + 4
b:
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if bq != 0 {
		goto bs
	}
bt:
	aw = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = A
	X = l + 32
	ax = aw
	Y = eA
	goto af
i:
	switch p {
	case 0:
		B = 17863916
		goto b
	default:
	case 2:
		goto bv
	case 6:
		goto bw
	}
	if p&1 != 0 {
		goto bx
	}
	bp = 17865128
by:
	B = bp
	goto b
bw:
	B = 17863912
	goto b
bv:
	B = 17863908
	goto b
bx:
	bp = 17863836
	goto by
bs:
	C = bq
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.B2i32(C&3 == 0)&base.B2i32(br&8223 == 8194) != 0 {
		goto bA
	}
	if br&31 != 28 {
		aw = C
		goto bu
	}
bA:
	bs = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if bs != 0 {
		C = bs
		goto bz
	}
	goto bt
ag:
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16908533, X)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		g = X
		h = ax
		i = p
		j = Y
		k = 10
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = ay
	eF = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = eF
	aa = l + 48
	goto al
am:
	m.StepsLeft = b - 1
	Fn1016(m, Z, 16800707, aa)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		g = Z
		h = aa
		i = az
		j = aA
		k = 11
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	eK = *(*int32)(unsafe.Add(a, _consts[12]))
	aC = eK
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1016(m, aC, 16909647, l)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		g = aC
		h = bu
		i = bv
		j = bw
		k = 12
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn540(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, bk, bl, bm, bn, bo, p, bp, bq, br, bs, bt, b, d, az, aA int32
	var aB, bu, bv, bw, bx, by, bz, bA, f, bB, bC, aC, g, q, bD, bE int32
	var aD, aE, bF, bG, E, bH, aF, aG, bI, bJ, bK, bL, bM, Y, bN, bO int32
	var bP, r, Z, aH, bQ, bR, bS, bT, bU, bV, bW, aI, bX, s, bY, aJ int32
	var aK, bZ, b0, F, b1, aL, b2, b3, G, b4, b5, b6, b7, b8, b9, aa int32
	var ca, cb, cc, ab, cd, H, ce, cf, aM, aN, ac, cg, aO, aP, ch, I int32
	var aQ, ad, ae, ci, cj, aR, ck, af, cl, k, t, cm, J, cn, aS, aT int32
	var ag, l, co, cp, K, cq, aU, cr, cs, ct, cu, cv, ah, cw, cx, cy int32
	var u, ai, aV, cz, cA, cB, cC, cD, cE, cF, aW, cG, v, cH, aX, aY int32
	var cI, cJ, L, cK, aZ, cL, cM, N, cN, cO, cP, cQ, cR, cS, aj, cT int32
	var cU, cV, ak, cW, O, cX, cY, a0, P, cZ, c0, c1, Q, c2, a1, c3 int32
	var c4, c5, c6, c7, al, c8, c9, da, w, am, a2, db, dc, dd, de, df int32
	var dg, dh, a3, di, x, dj, a4, a5, dk, dl, R, dm, a6, dn, do, S int32
	var dp, dq, dr, ds, dt, du, an, dv, dw, dx, ao, dy, T, dz, dA, dB int32
	var a7, dC, a8, ap, dD, dE, dF, aq, dG, ar, dH, dI, dJ, as, dK, U int32
	var dL, n, at, dM, a9, ba, y, o, dN, dO, V, dP, bb, dQ, dR, dS int32
	var dT, dU, au, dV, dW, dX, z, av, bc, dY, dZ, d0, d1, d2, d3, d4 int32
	var bd, d5, A, d6, be, bf, d7, d8, W, d9, bg, ea, eb, X, ec, ed int32
	var ee, ef, eg, eh, aw, ei, ej, ek, ax, el, B, em, en, bh, ay, eo int32
	var bi, ep, eq, bj, e, er, h, i, j, es, et, eu, ev, ew, ex, C int32
	var ey, ez, eA int32
	D = 0
	bk = m.G1
	if bk == 2 {
		goto q
	}
	b = l0
	d = l1
	az = D
	aA = D
	aB = D
r:
	bu = m.G1
	if bu == 2 {
		goto s
	}
	f = D
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	g = az
	q = aB
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	E = aA
x:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(f == aF) != 0 {
		goto y
	}
	H = E
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	ad = g
	ae = H
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	af = ad
D:
	cl = m.G1
	if cl == 0 {
		e = af
		goto a
	}
	k = af
	t = ae
c:
	cm = m.G1
	if cm != 0 {
		goto E
	}
	J = base.B2i32(b == 0)
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	ag = k
	l = J
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	K = ag
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	O = K
L:
	cX = m.G1
	if cX == 0 {
		goto M
	}
	a0 = O
N:
	P = a0
O:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	Q = P
Q:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	T = Q
S:
	dz = m.G1
	if dz == 0 {
		goto T
	}
	a7 = T
U:
	dC = m.G1
	if dC == 0 {
		goto V
	}
	ap = a7
W:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	aq = ap
Y:
	dG = m.G1
	if dG == 0 {
		e = aq
		goto a
	}
	ar = aq
Z:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	as = ar
ab:
	dK = m.G1
	if dK == 0 {
		e = as
		goto a
	}
	U = as
n:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
	n = U
	at = l
o:
	dM = m.G1
	if dM == 0 {
		goto ad
	}
	ba = at
ae:
	y = n
	o = ba
d:
	dN = m.G1
	if dN == 0 {
		goto af
	}
	V = y
ag:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	B = V
ai:
	em = m.G1
	if em == 0 {
		goto aj
	}
	ay = B
ak:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	bj = ay
am:
	e = bj
a:
	er = m.G1
	if er == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = bp
	d = bt
	az = bq
	aA = br
	aB = bs
	goto r
b:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = j
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(C))) = b
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = q
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	m.StepsLeft = c
	return 0
s:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	f = bA
	goto t
u:
	bC = m.G0
	aC = bC - 16
	m.G0 = aC
	g = b & 1
	q = aC
	goto v
w:
	if g == 0 {
		goto ao
	}
ap:
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
	E = bG
	goto x
ao:
	bE = base.B2i32(b == 0)
	if b == 0 {
		k = g
		t = bE
		goto c
	}
	aD = b & 2
	if aD != 0 {
		k = g
		t = aD
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = base.B2i32(aE&31 != 10)
	if aE&31 != 10 {
		k = g
		t = bF
		goto c
	}
	goto ap
y:
	aG = 0
	bI = m.G1
	if bI == 2 {
		goto aq
	}
	r = E
	Z = 42
	aH = aG
ar:
	bQ = m.G1
	if bQ == 2 {
		goto as
	}
	aI = aG
at:
	bX = m.G1
	if bX == 0 {
		goto au
	}
	s = aH
av:
	bY = m.G1
	aJ = 0
	if base.B2i32(bY == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aw
	}
	F = r
ax:
	b1 = m.G1
	if b1 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		h = g
		i = E
		j = 0
		goto b
	}
	H = ab
	goto z
aq:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	r = bN
	Z = bO
	aH = bP
	goto ar
az:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aK
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = s
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	ab = 0
	goto e
as:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aI = bW
	goto at
au:
	if r != 0 {
		s = 0
		goto av
	}
	ab = 1
	goto e
aw:
	aK = 0
	m.StepsLeft = c - 1
	bZ = Fn4915(m, r, Z, aK)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto az
	}
	F = bZ
	goto ax
ay:
	if F == 0 {
		G = s
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if aL == 0 {
		G = s
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if b2&15 == 7 {
		G = s
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(uint32(b3)>>18) & 1
f:
	ab = G
	goto e
A:
	cf = base.B2i32(H == 0)
	if H == 0 {
		k = g
		t = cf
		goto c
	}
	aM = 1
	if d == aM {
		e = aM
		goto a
	}
	aN = b - 1
	switch aN {
	case 0:
		goto aA
	default:
		I = aN
	case 2:
		e = d
		goto a
	}
g:
	aQ = base.B2i32(d != 3)
	if aQ == 0 {
		goto aB
	}
	ad = aQ
	ae = I
	goto B
aA:
	ac = 1
	if d&ac != 0 {
		e = ac
		goto a
	}
	cg = base.B2i32(d == 0)
	if d == 0 {
		I = cg
		goto g
	}
	aO = d & 2
	if aO != 0 {
		I = aO
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = base.B2i32(aP&31 == 10)
	if aP&31 == 10 {
		e = ac
		goto a
	}
	I = ch
	goto g
aB:
	e = b
	goto a
C:
	m.StepsLeft = c - 1
	cj = Fn2669(m, b, d)
	a = m.M
	c = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		h = ad
		i = ae
		j = aR
		goto b
	}
	af = cj
	goto D
E:
	J = t
	goto F
G:
	if J != 0 {
		n = k
		at = J
		goto o
	}
	aS = b & 3
	if aS != 0 {
		n = k
		at = aS
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = aT
	l = base.B2i32(aT&31 != 4)
	goto H
I:
	if l != 0 {
		P = ag
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, _consts[13]))
	K = cp
	goto J
K:
	aU = 0
	cr = m.G1
	if cr == 2 {
		goto aC
	}
	u = K
	ai = 42
	aV = aU
aD:
	cz = m.G1
	if cz == 2 {
		goto aE
	}
	aW = aU
aF:
	cG = m.G1
	if cG == 0 {
		goto aG
	}
	v = aV
aH:
	cH = m.G1
	aX = 0
	if base.B2i32(cH == aX)|base.B2i32(aW == aX) != 0 {
		goto aI
	}
	L = u
aJ:
	cK = m.G1
	if cK == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		h = K
		i = l
		j = 2
		goto b
	}
	O = ak
	goto L
aC:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	u = cw
	ai = cx
	aV = cy
	goto aD
aL:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aY
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = u
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = v
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	ak = 0
	goto h
aE:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aW = cF
	goto aF
aG:
	if u != 0 {
		v = 0
		goto aH
	}
	ak = 1
	goto h
aI:
	aY = 0
	m.StepsLeft = c - 1
	cI = Fn4915(m, u, ai, aY)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aL
	}
	L = cI
	goto aJ
aK:
	if L == 0 {
		N = v
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aZ == 0 {
		N = v
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cL&15 == 7 {
		N = v
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(L)))
	N = int32(uint32(cM)>>18) & 1
i:
	ak = N
	goto h
M:
	if O != 0 {
		a7 = O
		goto U
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = cY
	goto N
P:
	c0 = base.B2i32(P&31 != 15)
	if P&31 != 15 {
		U = c0
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = c1
	goto Q
R:
	a1 = 0
	c3 = m.G1
	if c3 == 2 {
		goto aM
	}
	w = Q
	am = 42
	a2 = a1
aN:
	db = m.G1
	if db == 2 {
		goto aO
	}
	a3 = a1
aP:
	di = m.G1
	if di == 0 {
		goto aQ
	}
	x = a2
aR:
	dj = m.G1
	a4 = 0
	if base.B2i32(dj == a4)|base.B2i32(a3 == a4) != 0 {
		goto aS
	}
	R = w
aT:
	dm = m.G1
	if dm == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dy = m.G1
	if dy == 1 {
		h = Q
		i = l
		j = 3
		goto b
	}
	T = ao
	goto S
aM:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	da = *(*int32)(unsafe.Add(a, uint32(al)+8))
	w = c8
	am = c9
	a2 = da
	goto aN
aV:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a5
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = x
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	ao = 0
	goto j
aO:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a3 = dh
	goto aP
aQ:
	if w != 0 {
		x = 0
		goto aR
	}
	ao = 1
	goto j
aS:
	a5 = 0
	m.StepsLeft = c - 1
	dk = Fn4915(m, w, am, a5)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aV
	}
	R = dk
	goto aT
aU:
	if R == 0 {
		S = x
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if a6 == 0 {
		S = x
		goto k
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if dn&15 == 7 {
		S = x
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	S = int32(uint32(do)>>18) & 1
k:
	ao = S
	goto j
T:
	dA = base.B2i32(T == 0)
	if T == 0 {
		U = dA
		goto n
	}
	dB = base.B2i32(d != 3)
	if d != 3 {
		ar = dB
		goto Z
	}
	e = b
	goto a
V:
	a8 = base.B2i32(d != 3)
	if a8 != 0 {
		ap = a8
		goto W
	}
	e = b
	goto a
X:
	m.StepsLeft = c - 1
	dE = Fn2648(m, b, d)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		h = ap
		i = l
		j = 4
		goto b
	}
	aq = dE
	goto Y
aa:
	m.StepsLeft = c - 1
	dI = Fn3320(m, b, d)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = ar
		i = l
		j = 5
		goto b
	}
	as = dI
	goto ab
ac:
	y = U
	o = b + 4
	goto d
ad:
	switch b {
	case 0:
		y = n
		o = 17863916
		goto d
	default:
	case 2:
		goto aW
	case 6:
		goto aX
	}
	if n != 0 {
		goto aY
	}
	a9 = 17865128
aZ:
	ba = a9
	goto ae
aX:
	y = n
	o = 17863912
	goto d
aW:
	y = n
	o = 17863908
	goto d
aY:
	a9 = 17863836
	goto aZ
af:
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	V = dO
	goto ag
ah:
	bb = 0
	dQ = m.G1
	if dQ == 2 {
		goto a0
	}
	z = V
	av = 42
	bc = bb
a1:
	dY = m.G1
	if dY == 2 {
		goto a2
	}
	bd = bb
a3:
	d5 = m.G1
	if d5 == 0 {
		goto a4
	}
	A = bc
a5:
	d6 = m.G1
	be = 0
	if base.B2i32(d6 == be)|base.B2i32(bd == be) != 0 {
		goto a6
	}
	W = z
a7:
	d9 = m.G1
	if d9 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	el = m.G1
	if el == 1 {
		h = V
		i = o
		j = 6
		goto b
	}
	B = ax
	goto ai
a0:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(au)))
	dW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(au)+8))
	z = dV
	av = dW
	bc = dX
	goto a1
a9:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bf
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = A
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	ax = 0
	goto l
a2:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bd = d4
	goto a3
a4:
	if z != 0 {
		A = 0
		goto a5
	}
	ax = 1
	goto l
a6:
	bf = 0
	m.StepsLeft = c - 1
	d7 = Fn4915(m, z, av, bf)
	a = m.M
	c = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto a9
	}
	W = d7
	goto a7
a8:
	if W == 0 {
		X = A
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if bg == 0 {
		X = A
		goto m
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ea&15 == 7 {
		X = A
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(W)))
	X = int32(uint32(eb)>>18) & 1
m:
	ax = X
	goto l
aj:
	if d != 3 {
		bh = B
		goto p
	}
	en = base.B2i32(B == 0)
	if B == 0 {
		bh = en
		goto p
	}
	e = b
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	ay = bh
	goto ak
al:
	bi = 1
	m.StepsLeft = c - 1
	ep = Fn5050(m, b, 42, bi, q)
	a = m.M
	c = m.StepsLeft
	eq = m.G1
	if eq == bi {
		h = ay
		i = o
		j = 7
		goto b
	}
	bj = ep
	goto am
an:
	m.G0 = q + 16
	m.StepsLeft = c
	return e
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, H, p, c, q, r, ak, al, am, I, J, s, an, g, K, t int32
	var ao, ap, aq, L, ar, N, O, P, d, u, v, as, at, au, Q, R int32
	var w, av, h, S, e, aw, ax, T, ay, x, U, y, az, V, aA, W int32
	var X, aB, z, Y, Z, f, A, B, aC, aD, aE, aa, ab, C, aF, i int32
	var ac, D, aG, aH, aI, ad, aJ, ae, af, ag, E, j, F, aK, aL, aM int32
	var ah, ai, G, aN, k, aO, aj, aP, l, n int32
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p != 46 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = 46
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + L
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = ar + L
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((P-58)&255) < 246 {
		l = N
		goto a
	}
	d = P
	u = O
	v = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((d-58)&255) <= 245 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(d)
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = au
	R = 0
o:
	w = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = av
	u = w
	v = R
	goto m
b:
	m.StepsLeft = b
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - 1
	n = o
	goto b
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = aP
	goto a
d:
	if e&223 != 69 {
		D = e
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(e)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax + T
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = ay + T
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch y - 43 {
	case 0, 2:
		goto p
	default:
		z = y
		Y = U
		Z = x
	}
q:
	if uint32((z-58)&255) < 246 {
		l = Z
		goto a
	}
	f = z
	A = Y
	B = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((f-58)&255) <= 245 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(f)
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = aE
	ab = 0
t:
	C = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	f = aF
	A = C
	B = ab
	goto r
k:
	if uint32((p-58)&255) < 246 {
		n = o
		goto b
	}
	c = p
	q = H
	r = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((c-58)&255) <= 245 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c)
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = am
	J = 0
w:
	s = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	c = an
	q = s
	r = J
	goto u
f:
	if t&255 != 46 {
		e = t
		goto d
	}
	goto l
g:
	g = q - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K == 95 {
		g = g - 1
		goto x
	}
	t = K
	goto f
y:
	if r == 0 {
		t = c
		goto f
	}
	goto g
v:
	if c&255 != 95 {
		goto y
	}
	if r == 0 {
		I = q
		J = 1
		goto w
	}
	if l1 == 0 {
		goto g
	}
	n = o
	goto b
h:
	h = u - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 95 {
		h = h - 1
		goto z
	}
	e = S
	goto d
A:
	if l1 != 0 {
		goto c
	}
	goto h
B:
	if v == 0 {
		e = d
		goto d
	}
	goto h
n:
	if d&255 != 95 {
		goto B
	}
	if v != 0 {
		goto A
	}
	Q = u
	R = 1
	goto o
e:
	if D&255 != 47 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = 47
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + ad
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = aJ + ad
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((ag-58)&255) < 246 {
		l = ae
		goto a
	}
	E = af
	j = ag
	F = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((j-58)&255) <= 245 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(j)
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = aM
	ai = 0
F:
	G = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	E = G
	j = aN
	F = ai
	goto D
p:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = az + V
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = aA + V
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	z = aB
	Y = X
	Z = W
	goto q
i:
	i = A - 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 95 {
		i = i - 1
		goto G
	}
	D = ac
	goto e
H:
	if B == 0 {
		D = f
		goto e
	}
	goto i
s:
	if f&255 != 95 {
		goto H
	}
	if B == 0 {
		aa = A
		ab = 1
		goto t
	}
	if l1 == 0 {
		goto i
	}
	goto c
C:
	m.StepsLeft = b
	return 1
j:
	k = E - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = 1
	if aO == 95 {
		k = k - aj
		goto I
	}
	n = aj
	goto b
J:
	if l1 != 0 {
		goto c
	}
	goto j
K:
	if F != 0 {
		goto j
	}
	m.StepsLeft = b
	return 1
E:
	if j&255 != 95 {
		goto K
	}
	if F != 0 {
		goto J
	}
	ah = E
	ai = 1
	goto F
}
func Fn615(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bn, bo, bp, bq, br, u, bs, bt, bu, bv, bw, c, aA, aB, ac int32
	var B, bx, by, bz, bA, bB, bC, bD, f, bE, bF, aC, bG, C, d, bH int32
	var D, bI, aD, o, bJ, bK, bL, bM, bN, p, bO, bP, bQ, bR, bS, bT int32
	var ad, aE, aF, aG, aH, aI, bU, bV, bW, bX, bY, bZ, b0, aJ, b1, aK int32
	var aL, b2, b3, v, aM, w, x, b4, b5, aN, aO, b6, b7, ae, aP, b8 int32
	var af, ag, ah, b9, ca, aQ, cb, aR, ai, aj, cc, aS, cd, ce, cf, cg int32
	var ch, ci, cj, ck, aT, cl, aU, cm, cn, co, cp, cq, cr, q, cs, ct int32
	var cu, cv, aV, cw, cx, aW, E, e, cy, aX, y, F, cz, r, cA, cB int32
	var aY, cC, G, cD, cE, aZ, a0, a1, H, I, cF, cG, J, cH, K, cI int32
	var a2, L, cJ, ak, s, a3, a4, a5, a6, al, a7, a8, a9, am, ba, bb int32
	var cK, z, bc, an, N, O, P, cL, cM, cN, g, cO, ao, cP, cQ, bd int32
	var cR, be, cS, cT, bf, Q, R, cU, cV, cW, cX, bg, cY, cZ, bh, ap int32
	var c0, bi, c1, S, T, U, c2, c3, V, c4, c5, c6, bj, aq, ar, as int32
	var c7, c8, W, X, c9, da, db, at, au, Y, av, aw, dc, dd, Z, aa int32
	var de, df, dg, ax, bk, ab, bl, bm, dh, di, ay, az, dj, dk, dl, h int32
	var i, j, k, l, n, dm, dn, do, dp, dq, dr, A, ds, dt, du int32
	_ = cd
	t = 0
	bn = m.G1
	if bn == 2 {
		goto j
	}
	c = l0
	aA = t
	aB = t
	ac = t
	B = t
k:
	bx = m.G1
	if bx == 2 {
		goto l
	}
	f = t
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	C = aA
	d = aB
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	D = C
q:
	bI = m.G1
	aD = 0
	if base.B2i32(bI == aD)|base.B2i32(f == aD) != 0 {
		goto r
	}
s:
	aV = D
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	E = aV
	e = ac
v:
	cy = m.G1
	if cy == 0 {
		goto w
	}
	y = E
	F = B
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	r = F
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	G = y
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	a1 = G
D:
	H = a1
	I = r
f:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	O = H
	P = I
F:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	g = O
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	Q = e
	R = P
J:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	S = g
	T = Q
	U = R
g:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	V = c
O:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	c6 = m.G1
	if c6 == 0 {
		goto R
	}
	bj = V
	aq = S
	ar = T
	as = U
S:
	c7 = m.G1
	if c7 == 0 {
		goto T
	}
	W = bj
	X = d
U:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	at = W
	au = aq
	Y = X
	av = ar
	aw = as
Y:
	dc = m.G1
	if dc == 0 {
		goto Z
	}
	Z = at
	aa = Y
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
ac:
	dg = m.G1
	if dg == 0 {
		goto ad
	}
	ax = Z
	bk = au
	ab = aa
	bl = av
	bm = aw
ae:
	dh = m.G1
	if dh == 0 {
		goto af
	}
	ay = ax
	az = ab
ag:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
ai:
	dl = m.G1
	if dl == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bs
	aA = bw
	aB = bt
	ac = bu
	B = bv
	goto k
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = n
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 20
	m.StepsLeft = b
	return 0
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	f = bD
	goto m
n:
	bF = m.G0
	aC = bF + -64
	m.G0 = aC
	bG = *(*int32)(unsafe.Add(a, _consts[15]))
	C = bG
	d = aC
	goto o
p:
	if C != 0 {
		aV = C
		goto t
	}
	D = d + 56
	goto q
r:
	o = 0
	bJ = m.G1
	if bJ == 2 {
		goto ak
	}
	ad = D
	aE = o
	aF = o
	aG = o
	aH = o
	aI = o
al:
	bU = m.G1
	if bU == 2 {
		goto am
	}
	aJ = o
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	v = aE
	aM = aF
	w = aH
	x = aI
ap:
	b4 = m.G1
	if b4 == 0 {
		goto aq
	}
	af = v
	ag = aM
	ah = x
ar:
	b9 = m.G1
	if b9 == 0 {
		goto as
	}
	ai = ag
	aj = aG
at:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(aJ == aS) != 0 {
		goto au
	}
av:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
h:
	cj = m.G1
	if cj == 0 {
		goto ax
	}
b:
	ck = m.G1
	if ck == 0 {
		goto ay
	}
i:
	cv = m.G1
	if cv == 1 {
		h = c
		i = D
		j = d
		k = ac
		l = B
		n = 0
		goto a
	}
	goto s
ak:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ad = bO
	aE = bP
	aF = bQ
	aG = bT
	aH = bR
	aI = bS
	goto al
az:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aj
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	goto i
am:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aJ = b0
	goto an
ao:
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	aL = aK + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	v = b3
	aM = aL
	w = aK
	x = b2
	goto ap
aq:
	if v == 0 {
		goto aA
	}
	if v != x {
		ae = v
		goto e
	}
	goto b
e:
	aP = w + 45
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	af = ae
	ag = base.B2i32(b8 != 1)
	ah = aP
	goto ar
aB:
	aO = aN + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if x == b6 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	ae = b7
	goto e
aA:
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	if aN != 0 {
		goto aB
	}
	if x != 0 {
		ae = 0
		goto e
	}
	goto b
as:
	if ag != 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = ca + 28
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(cb+24)))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[18]))) = 0
	ai = aR + 88
	aj = aQ
	goto at
au:
	m.StepsLeft = b - 1
	cd = Fn5860(m, ai)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto az
	}
	goto av
aw:
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+24)))
	m.StepsLeft = b - 1
	Fn4418(m, ch+80)
	a = m.M
	b = m.StepsLeft
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ci != 0 {
		goto aC
	}
	goto h
ax:
	*(*int32)(unsafe.Add(a, uint32(w+32))) = af
	goto b
ay:
	aT = w + 36
	cl = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cl + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU
	goto i
u:
	cx = *(*int32)(unsafe.Add(a, _consts[16]))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aW
	E = base.B2i32(c == aW)
	e = cx
	goto v
w:
	if E != 0 {
		S = E
		T = e
		U = B
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	y = aX
	F = base.B2i32(aX == 0)
	goto x
y:
	if F != 0 {
		H = y
		I = F
		goto f
	}
	r = d + 60
	goto z
A:
	m.StepsLeft = b - 1
	cB = Fn3944(m, y, c, r)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cC = m.G1
	if cC == aY {
		h = c
		i = y
		j = d
		k = e
		l = r
		n = aY
		goto a
	}
	G = cB
	goto B
C:
	cE = base.B2i32(G == 0)
	if G == 0 {
		H = cE
		I = r
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	a0 = base.B2i32(0 <= aZ)
	if 0 <= aZ {
		ax = c
		bk = a0
		ab = d
		bl = e
		bm = r
		goto ae
	}
	a1 = a0
	goto D
E:
	if c&3 == 0 {
		s = c
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cG == 0 {
		goto aD
	}
	J = c + 1
	if J&3 == 0 {
		s = J
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cH == 0 {
		z = J
		goto d
	}
	K = c + 2
	if K&3 == 0 {
		s = K
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cI == 0 {
		z = K
		goto d
	}
	a2 = 3
	L = c + a2
	if L&a2 == 0 {
		s = L
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cJ == 0 {
		z = L
		goto d
	}
	ak = c + 4
	if ak&3 != 0 {
		z = ak
		goto d
	}
	s = ak
c:
	a3 = s - 5
	a4 = s - 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 4
	a6 = a3 + a5
	al = a4 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = al
		goto aE
	}
	a9 = a6
	am = al
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 1
	bb = a9 + ba
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cK != 0 {
		a9 = bb
		am = am + ba
		goto aF
	}
	z = bb
d:
	bc = z - c
aG:
	if 64 <= uint32(bc) {
		S = H
		T = e
		U = I
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[20]))
	N = an + 1
	if 257 <= N {
		bj = c
		aq = an
		ar = e
		as = N
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = N
	O = an
	P = N
	goto F
aD:
	bc = 0
	goto aG
G:
	m.StepsLeft = b - 1
	cM = Fn612(m, O, c, e)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = c
		i = O
		j = d
		k = e
		l = P
		n = 2
		goto a
	}
	g = cM
	goto H
I:
	if g < 0 {
		at = c
		au = g
		Y = d
		av = e
		aw = P
		goto Y
	}
	ao = g * 12
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[21]))) = e
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if cP&1 != 0 {
		goto aH
	}
aI:
	be = g & 16777215
	cS = *(*int32)(unsafe.Add(a, _consts[20]))
	if be < cS {
		goto aJ
	}
	bf = 0
aK:
	Q = bf
	R = ao + 17854056
	goto J
aH:
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[22])))
	bd = cQ + 68
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cR | 16777216
	goto aI
aJ:
	cT = *(*int32)(unsafe.Add(a, uint32(be*12)+uint32(_consts[22])))
	bf = cT
	goto aK
K:
	m.StepsLeft = b - 1
	Fn613(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		h = c
		i = g
		j = d
		k = Q
		l = R
		n = 3
		goto a
	}
	goto L
M:
	cX = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bg = cX + 68
	cY = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cY | 16777216
	cZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if cZ == 0 {
		goto aL
	}
aM:
	m.G0 = d - -64
	m.StepsLeft = b
	return g
aL:
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = bh + 36
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi
	*(*int32)(unsafe.Add(a, uint32(d+56))) = bi
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c1 == 0 {
		goto aN
	}
aO:
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(bh+32))) = 0
	goto aO
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	c3 = *(*int32)(unsafe.Add(a, _consts[12]))
	V = c3
	goto O
P:
	m.StepsLeft = b - 1
	Fn1016(m, V, 16802914, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		h = V
		i = S
		j = d
		k = T
		l = U
		n = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 256
	c8 = *(*int32)(unsafe.Add(a, _consts[17]))
	W = c8
	X = d + 16
	goto U
V:
	m.StepsLeft = b - 1
	Fn1016(m, W, 16906432, X)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		h = W
		i = aq
		j = X
		k = ar
		l = as
		n = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = at
	dd = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = dd
	aa = Y + 32
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1016(m, Z, 16802914, aa)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		h = Z
		i = au
		j = aa
		k = av
		l = aw
		n = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = ax
	di = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = di
	az = ab + 48
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, ay, 16858497, az)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		h = ay
		i = bk
		j = az
		k = bl
		l = bm
		n = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b6, b7, b8, b9, ca, f, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, g, j, r, h, aW, aX, aY, aZ, a0, a1, cl, cm, cn, co, cp int32
	var cq, cr, w, cs, a2, ag, ah, ct, a3, ai, aj, a4, cu, a5, cv, z int32
	var x, a6, cw, ak, al, cx, cy, A, B, am, a7, u, C, d, an, e int32
	var D, cz, cA, a8, a9, cB, cC, cD, ba, bb, ao, E, ap, cE, bc, cF int32
	var cG, aq, cH, s, k, l, cI, cJ, cK, cL, cM, bd, be, bf, bg, y int32
	var F, v, cN, cO, G, cP, cQ, cR, cS, cT, H, cU, cV, cW, cX, n int32
	var bh, bi, ar, cY, cZ, c0, c1, c2, c3, c4, as, c5, bj, I, at, c6 int32
	var bk, bl, J, au, c7, bm, av, c8, bn, c9, da, aw, db, bo, dc, dd int32
	var de, df, bp, K, ax, ay, dg, dh, bq, di, az, dj, dk, br, dl, bs int32
	var bt, bu, bv, dm, dn, do, dp, dq, dr, L, ds, dt, du, bw, bx, dv int32
	var aA, dw, aB, dx, N, dy, dz, dA, dB, dC, O, dD, dE, dF, dG, o int32
	var by, bz, aC, dH, dI, dJ, dK, dL, dM, dN, aD, dO, bA, P, aE, dP int32
	var bB, bC, Q, aF, dQ, bD, aG, dR, bE, dS, dT, aH, dU, bF, dV, dW int32
	var dX, dY, bG, R, aI, aJ, dZ, d0, bH, d1, aK, d2, d3, bI, d4, bJ int32
	var bK, bL, bM, d5, d6, d7, d8, d9, ea, S, eb, ec, ed, bN, ee, t int32
	var ef, eg, T, eh, ei, ej, ek, el, U, em, en, eo, ep, p, bO, bP int32
	var aL, eq, er, es, et, eu, ev, ew, aM, ex, bQ, V, aN, ey, bR, bS int32
	var W, aO, ez, bT, aP, eA, bU, eB, eC, aQ, eD, bV, eE, eF, eG, eH int32
	var bW, X, aR, aS, eI, eJ, bX, eK, aT, eL, eM, bY, eN, bZ, b0, b1 int32
	var b2, eO, eP, eQ, eR, eS, eT, Y, eU, eV, eW, b3, eX, aU, eY, aV int32
	var eZ, b4, Z, e0, b5, c, e1, aa, ab, ac, ad, ae, af, e2, e3, e4 int32
	var e5, e6, e7, i, e8, e9, fa int32
	q = 0
	b6 = m.G1
	if b6 == 2 {
		goto o
	}
	g = l0
	j = l1
	r = l2
	h = l3
	aW = q
	aX = q
	aY = q
	aZ = q
	a0 = q
	a1 = q
p:
	cl = m.G1
	if cl == 2 {
		goto q
	}
	w = q
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	ag = aW
	ah = aY
t:
	ct = m.G1
	if ct == 0 {
		goto u
	}
	a7 = q
	u = ag
	C = aX
	d = ah
	an = aZ
	e = a0
	D = a1
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	ao = g
	E = u
	ap = an
x:
	cE = m.G1
	bc = 0
	if base.B2i32(cE == bc)|base.B2i32(w == bc) != 0 {
		goto y
	}
	aq = ao
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	s = aq
	k = E
	l = ap
b:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	y = r
	F = h
	v = k
C:
	cN = m.G1
	if cN == 0 {
		goto D
	}
E:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(w == 1) != 0 {
		goto F
	}
	aA = F
G:
	dw = m.G1
	if dw == 0 {
		aV = aA
		goto f
	}
	aB = aA
H:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(w == 2) != 0 {
		goto I
	}
	t = aB
J:
	ef = m.G1
	if C&base.B2i32(ef == 0) != 0 {
		aV = t
		goto f
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(w == 3) != 0 {
		goto K
	}
	aU = y
L:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	aV = t
f:
	eZ = m.G1
	if eZ == 0 {
		goto N
	}
	b4 = v
O:
	Z = b4
d:
	e0 = m.G1
	if e0 != 0 {
		goto P
	}
	b5 = 0
Q:
	c = b5
a:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 40
	ca = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+36))
	g = cb
	j = cc
	r = cd
	h = ce
	aW = cf
	aX = ck
	aY = cg
	aZ = ch
	a0 = ci
	a1 = cj
	goto p
c:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = af
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = C
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 40
	m.StepsLeft = b
	return 0
q:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	w = cr
	goto r
s:
	a2 = 0
	ag = a2
	ah = base.B2i32(r|h < a2)
	goto t
u:
	if ah != 0 {
		c = ag
		goto a
	}
	a3 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	if r == h {
		goto S
	}
	if r < 0 {
		z = a3
		goto g
	}
	a5 = r & 16777215
	if ai <= a5 {
		z = a3
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a5*12)+uint32(_consts[22])))
	z = cv
g:
	x = 0
	if h < x {
		ak = x
		goto h
	}
	a6 = h & 16777215
	if ai <= a6 {
		ak = 0
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6*12)+uint32(_consts[22])))
	ak = cw
h:
	al = 1
	if j == 0 {
		A = al
		B = x
		goto e
	}
	if j&3 != 0 {
		A = al
		B = x
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if cx&31 != 5 {
		A = al
		B = x
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cy == 0 {
		goto T
	}
	A = 0
	B = 1
e:
	am = 0
	a7 = base.B2i32(g == am)
	u = am
	C = A
	d = z
	an = am
	e = ak
	D = B
	goto v
S:
	aj = 0
	if h < aj {
		c = aj
		goto a
	}
	a4 = h & 16777215
	if ai <= a4 {
		c = aj
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a4*12)+uint32(_consts[22])))
	m.StepsLeft = b
	return cu
T:
	m.StepsLeft = b
	return z
w:
	if a7 != 0 {
		s = g
		k = u
		l = an
		goto b
	}
	if g&3 != 0 {
		s = g
		k = u
		l = 0
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = base.B2i32(cA&31 == 5)
	if D&a8 == 0 {
		s = g
		k = u
		l = a8
		goto b
	}
	a9 = 1
	cB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if cB != 0 {
		s = g
		k = u
		l = a9
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cC != 1 {
		goto U
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	ba = 0
	bb = base.B2i32(cD&1 == ba)
	if bb == ba {
		goto V
	}
	ao = bb
	E = d
	ap = a9
	goto x
U:
	m.StepsLeft = b
	return e
V:
	m.StepsLeft = b
	return e
y:
	m.StepsLeft = b - 1
	cF = Fn3995(m, j)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aa = ao
		ab = r
		ac = h
		ad = E
		ae = ap
		af = 0
		goto c
	}
	aq = cF
	goto z
A:
	if aq != 0 {
		c = E
		goto a
	}
	m.StepsLeft = b
	return e
B:
	cJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if cJ != 1 {
		c = k
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if cK&1 != 0 {
		c = k
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cL != 1 {
		c = k
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if cM&1 != 0 {
		c = k
		goto a
	}
	bd = base.B2i32(D == 0)
	if bd&base.B2i32(h == 2) != 0 {
		goto W
	}
	be = l ^ 1
	bf = 0
	bg = base.B2i32(be&base.B2i32(r == 2) == bf)
	if bg == bf {
		goto X
	}
	y = bg
	F = be
	v = bd
	goto C
W:
	m.StepsLeft = b
	return d
X:
	m.StepsLeft = b
	return e
D:
	if l != 0 {
		aB = F
		goto H
	}
	if C != 0 {
		Z = v
		goto d
	}
	goto E
F:
	G = 0
	cP = m.G1
	if cP == 2 {
		goto Y
	}
	n = j
	bh = G
	bi = G
	ar = G
Z:
	cY = m.G1
	if cY == 2 {
		goto aa
	}
	as = G
ab:
	c5 = m.G1
	if c5 == 0 {
		goto ac
	}
	I = bh
	at = bi
ad:
	c6 = m.G1
	if c6 == 0 {
		goto ae
	}
	J = I
	au = at
af:
	c7 = m.G1
	if J != 0 {
		goto ag
	}
	bm = 1
ah:
	av = 0
	c8 = m.G1
	if base.B2i32(c8 == av)|base.B2i32(as == av) != 0 {
		goto ai
	}
	bn = av
aj:
	if bn != 0 {
		goto ak
	}
	aw = au
al:
	db = m.G1
	if db == 0 {
		goto am
	}
	K = J
	ax = aw
	ay = ar
an:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(as == 1) != 0 {
		goto ao
	}
	az = K
ap:
	dj = m.G1
	if dj == 0 {
		goto aq
	}
ar:
	br = az
as:
	dl = m.G1
	if dl == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = 1
	dv = m.G1
	if dv == bx {
		aa = s
		ab = y
		ac = F
		ad = v
		ae = l
		af = bx
		goto c
	}
	aA = bw
	goto G
Y:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 16
	cT = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	cV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	n = cU
	bh = cX
	bi = cV
	ar = cW
	goto Z
j:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bv
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bu
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	bw = 0
	goto i
aa:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	as = c4
	goto ab
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	I = bj & 3145728
	at = bj
	goto ad
ae:
	if I != 0 {
		br = I
		goto as
	}
	bk = 127
	bl = int32(uint32(at)>>22) & bk
	J = base.B2i32(bl != bk)
	au = bl
	goto af
ag:
	bm = c7
	goto ah
ai:
	bn = bm
	goto aj
ak:
	m.StepsLeft = b - 1
	c9 = Fn604(m, n)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bs = J
		bt = au
		bu = ar
		bv = 0
		goto j
	}
	aw = c9
	goto al
am:
	bo = n + 12
	m.StepsLeft = b - 1
	dc = Fn611(m, aw)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(n+8)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if de&32 != 0 {
		goto au
	}
	bp = bo
av:
	K = bp
	ax = dc
	ay = dd
	goto an
au:
	df = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = df
	goto av
ao:
	m.StepsLeft = b - 1
	dh = Fn3992(m, K, ay, ax)
	a = m.M
	b = m.StepsLeft
	bq = 1
	di = m.G1
	if di == bq {
		bs = K
		bt = ax
		bu = ay
		bv = bq
		goto j
	}
	az = dh
	goto ap
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = az | dk&-3145729
	goto ar
at:
	bw = br
	goto i
I:
	N = 0
	dy = m.G1
	if dy == 2 {
		goto aw
	}
	o = s
	by = N
	bz = N
	aC = N
ax:
	dH = m.G1
	if dH == 2 {
		goto ay
	}
	aD = N
az:
	dO = m.G1
	if dO == 0 {
		goto aA
	}
	P = by
	aE = bz
aB:
	dP = m.G1
	if dP == 0 {
		goto aC
	}
	Q = P
	aF = aE
aD:
	dQ = m.G1
	if Q != 0 {
		goto aE
	}
	bD = 1
aF:
	aG = 0
	dR = m.G1
	if base.B2i32(dR == aG)|base.B2i32(aD == aG) != 0 {
		goto aG
	}
	bE = aG
aH:
	if bE != 0 {
		goto aI
	}
	aH = aF
aJ:
	dU = m.G1
	if dU == 0 {
		goto aK
	}
	R = Q
	aI = aH
	aJ = aC
aL:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aD == 1) != 0 {
		goto aM
	}
	aK = R
aN:
	d2 = m.G1
	if d2 == 0 {
		goto aO
	}
aP:
	bI = aK
aQ:
	d4 = m.G1
	if d4 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ee = m.G1
	if ee == 1 {
		aa = s
		ab = y
		ac = aB
		ad = v
		ae = l
		af = 2
		goto c
	}
	t = bN
	goto J
aw:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(O)))
	dE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	o = dD
	by = dG
	bz = dE
	aC = dF
	goto ax
l:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bM
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bL
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	bN = 0
	goto k
ay:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aD = dN
	goto az
aA:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	P = bA & 3145728
	aE = bA
	goto aB
aC:
	if P != 0 {
		bI = P
		goto aQ
	}
	bB = 127
	bC = int32(uint32(aE)>>22) & bB
	Q = base.B2i32(bC != bB)
	aF = bC
	goto aD
aE:
	bD = dQ
	goto aF
aG:
	bE = bD
	goto aH
aI:
	m.StepsLeft = b - 1
	dS = Fn604(m, o)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bJ = Q
		bK = aF
		bL = aC
		bM = 0
		goto l
	}
	aH = dS
	goto aJ
aK:
	bF = o + 12
	m.StepsLeft = b - 1
	dV = Fn611(m, aH)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(o+8)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dX&32 != 0 {
		goto aS
	}
	bG = bF
aT:
	R = bG
	aI = dV
	aJ = dW
	goto aL
aS:
	dY = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dY
	goto aT
aM:
	m.StepsLeft = b - 1
	d0 = Fn3992(m, R, aJ, aI)
	a = m.M
	b = m.StepsLeft
	bH = 1
	d1 = m.G1
	if d1 == bH {
		bJ = R
		bK = aI
		bL = aJ
		bM = bH
		goto l
	}
	aK = d0
	goto aN
aO:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aK | d3&-3145729
	goto aP
aR:
	bN = bI
	goto k
K:
	T = 0
	eh = m.G1
	if eh == 2 {
		goto aU
	}
	p = j
	bO = T
	bP = T
	aL = T
aV:
	eq = m.G1
	if eq == 2 {
		goto aW
	}
	aM = T
aX:
	ex = m.G1
	if ex == 0 {
		goto aY
	}
	V = bO
	aN = bP
aZ:
	ey = m.G1
	if ey == 0 {
		goto a0
	}
	W = V
	aO = aN
a1:
	ez = m.G1
	if W != 0 {
		goto a2
	}
	bT = 1
a3:
	aP = 0
	eA = m.G1
	if base.B2i32(eA == aP)|base.B2i32(aM == aP) != 0 {
		goto a4
	}
	bU = aP
a5:
	if bU != 0 {
		goto a6
	}
	aQ = aO
a7:
	eD = m.G1
	if eD == 0 {
		goto a8
	}
	X = W
	aR = aQ
	aS = aL
a9:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aM == 1) != 0 {
		goto ba
	}
	aT = X
bb:
	eL = m.G1
	if eL == 0 {
		goto bc
	}
bd:
	bY = aT
be:
	eN = m.G1
	if eN == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eX = m.G1
	if eX == 1 {
		aa = s
		ab = y
		ac = t
		ad = v
		ae = l
		af = 3
		goto c
	}
	aU = b3
	goto L
aU:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	en = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(U)+4))
	p = em
	bO = ep
	bP = en
	aL = eo
	goto aV
n:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = b2
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = b1
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	b3 = 0
	goto m
aW:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aM = ew
	goto aX
aY:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	V = bQ & 3145728
	aN = bQ
	goto aZ
a0:
	if V != 0 {
		bY = V
		goto be
	}
	bR = 127
	bS = int32(uint32(aN)>>22) & bR
	W = base.B2i32(bS != bR)
	aO = bS
	goto a1
a2:
	bT = ez
	goto a3
a4:
	bU = bT
	goto a5
a6:
	m.StepsLeft = b - 1
	eB = Fn604(m, p)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		bZ = W
		b0 = aO
		b1 = aL
		b2 = 0
		goto n
	}
	aQ = eB
	goto a7
a8:
	bV = p + 12
	m.StepsLeft = b - 1
	eE = Fn611(m, aQ)
	a = m.M
	b = m.StepsLeft
	eF = *(*int32)(unsafe.Add(a, uint32(p+8)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if eG&32 != 0 {
		goto bg
	}
	bW = bV
bh:
	X = bW
	aR = eE
	aS = eF
	goto a9
bg:
	eH = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = eH
	goto bh
ba:
	m.StepsLeft = b - 1
	eJ = Fn3992(m, X, aS, aR)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eK = m.G1
	if eK == bX {
		bZ = X
		b0 = aR
		b1 = aS
		b2 = bX
		goto n
	}
	aT = eJ
	goto bb
bc:
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aT | eM&-3145729
	goto bd
bf:
	b3 = bY
	goto m
M:
	if aU != t {
		goto bi
	}
	if t == 1048576 {
		c = d
		goto a
	}
	Z = d
	goto d
bi:
	if t == 1048576 {
		c = e
		goto a
	}
	if aU != 1048576 {
		Z = d
		goto d
	}
	c = d
	goto a
N:
	if aV == 1048576 {
		c = e
		goto a
	}
	b4 = e
	goto O
P:
	b5 = Z
	goto Q
R:
	m.StepsLeft = b
	return c
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aL, aM, aN, aO, aP, p, aQ, aR, aS, aT, aU, aV, af, e, v int32
	var w, ag, R, aW, aX, aY, aZ, a0, a1, a2, f, a3, a4, ah, B, g int32
	var a5, a6, a7, ai, aj, a8, a9, ba, bb, bc, S, bd, be, bf, C, T int32
	var ak, bg, bh, bi, bj, bk, bl, bm, al, bn, bo, U, bp, am, bq, br int32
	var an, bs, bt, bu, bv, bw, bx, by, V, bz, bA, bB, ao, bC, ap, c int32
	var bD, aq, ar, D, q, E, bE, as, W, bF, at, bG, bH, au, bI, av int32
	var d, r, bJ, aw, ax, ay, h, X, bK, bL, bM, F, bN, bO, G, x int32
	var bP, bQ, bR, bS, bT, bU, H, bV, bW, bX, bY, I, Y, Z, aa, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, az, aA, b7, b8, aB, b9, ca, cb, cc int32
	var cd, ce, cf, J, cg, ch, ci, aC, cj, i, ck, aD, ab, cl, cm, cn int32
	var y, z, s, A, co, K, L, cp, aE, cq, cr, cs, ct, cu, N, cv int32
	var cw, cx, cy, aF, O, ac, ad, cz, cA, cB, cC, cD, cE, cF, aG, cG int32
	var cH, cI, cJ, aH, ae, cK, aI, cL, cM, aJ, cN, cO, cP, cQ, cR, cS int32
	var cT, P, cU, cV, cW, aK, cX, t, cY, cZ, c0, c1, j, k, l, n int32
	var o, c2, c3, c4, c5, c6, c7, u, c8, c9, da int32
	Q = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	af = l0
	e = l1
	v = l2
	w = l3
	ag = l4
	R = Q
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	f = Q
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	B = af
	g = ag
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
o:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(f == ai) != 0 {
		goto p
	}
	ap = B
q:
	c = ap
d:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	D = v
	q = w
	E = R
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	W = D
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	bH = m.G1
	if bH == 0 {
		goto a
	}
	au = W
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	d = au
	r = E
z:
	bJ = m.G1
	if bJ == 0 {
		goto A
	}
	h = q
	X = r
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	F = c
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	G = d
	x = X
F:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	i = F
H:
	ck = m.G1
	if ck == 0 {
		goto I
	}
	ab = G
J:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	cn = m.G1
	if cn == 0 {
		goto a
	}
	y = i
	z = ab
	s = h
	A = x
c:
	co = m.G1
	if co == 0 {
		goto M
	}
	K = y
	L = z
N:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	t = K
P:
	cY = m.G1
	if cY == 0 {
		goto Q
	}
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
a:
	c1 = m.G1
	if c1 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	af = aQ
	e = aV
	v = aR
	w = aS
	ag = aT
	R = aU
	goto i
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = o
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 24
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
	f = a2
	goto k
l:
	a4 = m.G0
	ah = a4 - 16
	m.G0 = ah
	B = 2
	g = ah
	goto m
n:
	switch v {
	case 0:
		c = B
		goto d
	case 1:
		goto U
	default:
	}
	goto o
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	c = a6
	goto d
p:
	aj = 0
	a8 = m.G1
	if a8 == 2 {
		goto V
	}
	C = v
	T = w
	ak = aj
W:
	bg = m.G1
	if bg == 2 {
		goto X
	}
	al = aj
Y:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
	U = ak
aa:
	bp = m.G1
	am = 0
	if base.B2i32(bp == am)|base.B2i32(al == am) != 0 {
		goto ab
	}
	an = C
ac:
	bs = m.G1
	if bs == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		j = B
		k = v
		l = w
		n = R
		o = 0
		goto b
	}
	ap = ao
	goto q
V:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	be = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(S)+8))
	C = bd
	T = be
	ak = bf
	goto W
ae:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	ao = 0
	goto e
X:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	al = bm
	goto Y
Z:
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	U = bo
	goto aa
ab:
	m.StepsLeft = b - 1
	bq = Fn172(m, U, C, T)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ae
	}
	an = bq
	goto ac
ad:
	ao = an
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	aq = e + 8
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	D = aq
	q = ar
	E = base.B2i32(ar != 10)
	goto s
t:
	if E != 0 {
		au = D
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	if c == 0 {
		goto a
	}
	as = c & 3
	if as != 0 {
		goto a
	}
	W = as
	goto u
v:
	m.StepsLeft = b - 1
	Fn1499(m, e, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bG = m.G1
	if bG == at {
		j = c
		k = W
		l = q
		n = E
		o = at
		goto b
	}
	goto w
y:
	av = *(*int32)(unsafe.Add(a, uint32(e+16)))
	d = av
	r = base.B2i32(av&255 == 14)
	goto z
A:
	if r == 0 {
		goto af
	}
	ay = r
ag:
	h = e + 8
	X = ay
	goto B
af:
	if d == 0 {
		y = c
		z = d
		s = q
		A = r
		goto c
	}
	if d&3 != 0 {
		y = c
		z = d
		s = q
		A = r
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = base.B2i32(aw&31 != 20)
	if aw&31 != 20 {
		y = c
		z = d
		s = q
		A = ax
		goto c
	}
	ay = ax
	goto ag
C:
	m.StepsLeft = b - 1
	bL = Fn4335(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		j = c
		k = d
		l = h
		n = X
		o = 2
		goto b
	}
	F = bL
	goto D
E:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	G = bO
	x = g + 12
	goto F
G:
	bQ = m.G1
	if bQ == 2 {
		goto ah
	}
	I = G
	Y = F
	Z = x
	aa = 1
ai:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto aj
	}
	az = 0
ak:
	if base.B2i32(bZ == 0)|base.B2i32(az == 0) != 0 {
		goto al
	}
	aB = I
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		j = F
		k = G
		l = h
		n = x
		o = 3
		goto b
	}
	i = aC
	goto H
ah:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	bW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bV
	Y = bW
	Z = bY
	aa = bX
	goto ai
ao:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aA
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Z
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aC = 0
	goto f
aj:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	az = b6
	goto ak
al:
	aA = 0
	m.StepsLeft = b - 1
	b7 = Fn4948(m, I, Y, aa, Z, aA)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ao
	}
	aB = b7
	goto am
an:
	aC = aB
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i == 0 {
		goto a
	}
	aD = i & 3
	if aD != 0 {
		goto a
	}
	ab = aD
	goto J
K:
	m.StepsLeft = b - 1
	Fn1499(m, e, i)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		j = i
		k = ab
		l = h
		n = x
		o = 4
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	K = g + 4
	L = e + 8
	goto N
O:
	aE = 2
	cq = m.G1
	if cq == aE {
		goto ap
	}
	aF = Q
	O = aE
	ac = K
	ad = s
aq:
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	aG = 0
as:
	cG = m.G1
	if cG == 0 {
		goto at
	}
	ae = aF
au:
	cK = m.G1
	aI = 0
	if base.B2i32(cK == aI)|base.B2i32(aG == aI) != 0 {
		goto av
	}
	aJ = O
aw:
	cN = m.G1
	if cN == 0 {
		aK = aJ
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		j = K
		k = L
		l = s
		n = A
		o = 5
		goto b
	}
	t = aK
	goto P
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	cw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aF = cy
	O = cv
	ac = cw
	ad = cx
	goto aq
ax:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ae
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	aK = 0
	goto g
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aG = cF
	goto as
at:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	m.StepsLeft = b - 1
	cJ = Fn4895(m, cI)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		goto ay
	}
	aH = 1
az:
	ae = aH
	goto au
ay:
	aH = 4
	goto az
av:
	m.StepsLeft = b - 1
	cL = Fn5055(m, O, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ax
	}
	aJ = cL
	goto aw
Q:
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	if t == 0 {
		goto a
	}
	if t&3 != 0 {
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn1499(m, e, t)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		j = t
		k = L
		l = s
		n = A
		o = 6
		goto b
	}
	goto a
T:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn891(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bk, bl, bm, bn, bo, z, bp, bq, br, bs, bt, bu, q, am, D int32
	var an, d, e, bv, bw, bx, by, bz, bA, bB, f, bC, aN, bD, bE, c int32
	var bF, P, bG, ao, bH, E, r, bI, aO, bJ, bK, aP, bL, s, bM, bN int32
	var aQ, bO, bP, ap, Q, bQ, aq, bR, bS, bT, bU, bV, R, bW, bX, bY int32
	var bZ, S, ar, as, at, b0, b1, b2, b3, b4, b5, b6, b7, aR, aS, b8 int32
	var b9, aT, ca, cb, cc, cd, ce, cf, cg, T, ch, ci, cj, aU, ck, aV int32
	var cl, aW, t, u, aX, v, g, aY, cm, A, au, aZ, a0, cn, a1, a2 int32
	var a3, co, w, av, cp, cq, cr, aw, cs, ct, a4, U, V, F, cu, cv int32
	var cw, ax, cx, G, W, a5, x, a6, a7, cy, a8, cz, h, X, B, cA int32
	var a9, cB, cC, cD, ay, cE, ba, cF, bb, bc, cG, cH, az, aA, bd, cI int32
	var cJ, Y, H, Z, I, J, cK, cL, cM, cN, cO, cP, K, cQ, cR, cS int32
	var cT, cU, aa, aB, aC, aD, aE, cV, cW, cX, cY, cZ, c0, c1, c2, be int32
	var c3, c4, bf, c5, c6, c7, c8, c9, da, db, L, dc, dd, de, bg, df int32
	var N, dg, bh, dh, bi, bj, ab, ac, O, ad, ae, af, di, aF, ag, ah int32
	var ai, aj, ak, dj, dk, al, dl, dm, dn, aG, aH, aI, aJ, aK, aL, do int32
	var dp, aM, dq, dr, ds, i, j, k, l, n, o, p, dt, du, dv, dw int32
	var dx, dy, C, dz, dA, dB int32
	y = 0
	bk = m.G1
	if bk == 2 {
		goto h
	}
	q = l0
	am = y
	D = y
	an = y
	d = y
	e = y
i:
	bv = m.G1
	if bv == 2 {
		goto j
	}
	f = y
k:
	bC = m.G1
	aN = 0
	if base.B2i32(bC == aN)|base.B2i32(f == aN) != 0 {
		goto l
	}
	c = an
m:
	bF = m.G1
	if bF != 0 {
		goto n
	}
	P = base.B2i32(c == 0)
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	E = P
	r = D
q:
	bI = m.G1
	if r != 0 {
		goto r
	}
	aO = 1
s:
	if aO != 0 {
		goto t
	}
	G = q
	W = E
	a5 = r
	x = c
	a6 = d
	a7 = e
u:
	cy = m.G1
	if cy == 0 {
		goto v
	}
	h = a5
	X = a6
	B = a7
w:
	cA = m.G1
	if B != 0 {
		goto x
	}
	a9 = 1
y:
	if a9 != 0 {
		goto z
	}
	ba = G
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	Y = ba
	H = W
	Z = h
	I = x
	J = X
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 6) != 0 {
		goto D
	}
	N = Z
E:
	dg = m.G1
	if dg == 0 {
		goto F
	}
	bi = Y
	bj = N
G:
	ab = bi
	ac = H
	O = bj
	ad = I
	ae = J
	af = B
b:
	di = m.G1
	if di == 0 {
		goto H
	}
	aF = ab
	ag = ac
	ah = O
	ai = ad
	aj = ae
	ak = af
c:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	al = aF
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 7) != 0 {
		goto K
	}
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	aG = al
	aH = ag
	aI = ah
	aJ = ai
	aK = aj
	aL = ak
d:
	do = m.G1
	if do == 0 {
		goto N
	}
	aM = aG
O:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 8) != 0 {
		goto P
	}
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	br = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	q = bp
	am = bq
	D = bu
	an = br
	d = bs
	e = bt
	goto i
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = p
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	m.StepsLeft = b
	return 0
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = bB
	goto k
l:
	m.StepsLeft = b - 1
	bD = Fn1043(m, q, 17109288)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = q
		j = am
		k = D
		l = an
		n = d
		o = e
		p = 0
		goto a
	}
	c = bD
	goto m
n:
	P = am
	goto o
p:
	if P != 0 {
		aF = q
		ag = P
		ah = D
		ai = c
		aj = d
		ak = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == 10 {
		aF = q
		ag = ao
		ah = D
		ai = c
		aj = d
		ak = e
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+36)))
	E = ao
	r = base.B2i32(bH == 0)
	goto q
r:
	aO = bI
	goto s
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 1) != 0 {
		goto S
	}
	s = E
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
	ap = q
	Q = s
V:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto W
	}
	aV = r
X:
	cl = m.G1
	if cl == 0 {
		goto Y
	}
	aW = c
	t = e
Z:
	u = ap
	aX = Q
	v = aV
	g = aW
	aY = d
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto ab
	}
	w = aX
	av = aY
ac:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
	aw = av
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	U = u
	V = g
	F = aw
ag:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
	ax = v
ai:
	cx = m.G1
	if cx == 0 {
		u = U
		aX = w
		v = ax
		g = V
		aY = F
		goto aa
	}
	G = U
	W = w
	a5 = ax
	x = V
	a6 = F
	a7 = t
	goto u
S:
	m.StepsLeft = b - 1
	bK = Fn1043(m, E, 17109368)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bL = m.G1
	if bL == aP {
		i = q
		j = E
		k = r
		l = c
		n = d
		o = e
		p = aP
		goto a
	}
	s = bK
	goto T
U:
	bN = base.B2i32(s == 0)
	if s == 0 {
		aG = bN
		aH = s
		aI = r
		aJ = c
		aK = d
		aL = e
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = base.B2i32(aQ == 10)
	if aQ == 10 {
		aG = bO
		aH = s
		aI = r
		aJ = c
		aK = d
		aL = e
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ap = 0
	Q = bP
	goto V
W:
	aq = 0
	bR = m.G1
	if bR == 2 {
		goto aj
	}
	S = Q
	ar = 3025
	as = aq
	at = aq
ak:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto al
	}
	aR = aq
am:
	if base.B2i32(b0 == 0)|base.B2i32(aR == 0) != 0 {
		goto an
	}
	aT = S
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		i = ap
		j = Q
		k = r
		l = c
		n = d
		o = e
		p = 2
		goto a
	}
	aV = aU
	goto X
aj:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bW
	ar = bX
	as = bY
	at = bZ
	goto ak
aq:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aS
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	aU = 0
	goto e
al:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aR = b7
	goto am
an:
	aS = 0
	m.StepsLeft = b - 1
	b8 = Fn4928(m, S, ar, as, at, 10, aS)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	aT = b8
	goto ao
ap:
	aU = aT
	goto e
Y:
	aW = 0
	t = c + 36
	goto Z
ab:
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au&8192 == 0 {
		goto ar
	}
	a1 = base.B2i32(uint32(int32(uint32(au)>>15)&127) <= uint32(g))
	if uint32(int32(uint32(au)>>15)&127) <= uint32(g) {
		ab = u
		ac = A
		O = v
		ad = g
		ae = a1
		af = t
		goto b
	}
	a2 = a1
	a3 = A + 8
as:
	co = *(*int32)(unsafe.Add(a, uint32(a3+u)))
	w = co
	av = a2
	goto ac
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(A+8)))
	a0 = base.B2i32(aZ <= g)
	if aZ <= g {
		ab = u
		ac = A
		O = v
		ad = g
		ae = a0
		af = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(A+16)))
	a2 = a0
	a3 = cn
	goto as
ad:
	m.StepsLeft = b - 1
	cq = Fn1043(m, w, 17109404)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		i = u
		j = w
		k = v
		l = g
		n = av
		o = t
		p = 3
		goto a
	}
	aw = cq
	goto ae
af:
	ct = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	if a4 != 0 {
		U = u + 4
		V = g + 1
		F = a4
		goto ag
	}
	m.StepsLeft = b
	return 2
ah:
	m.StepsLeft = b - 1
	cv = m.T0[F].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = U
		j = w
		k = v
		l = V
		n = F
		o = t
		p = 4
		goto a
	}
	ax = cv
	goto ai
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(x+40)))
	cz = *(*int32)(unsafe.Add(a, uint32(x+8)))
	h = cz
	X = a8
	B = base.B2i32(a8 == 0)
	goto w
x:
	a9 = cA
	goto y
z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
	ay = G
au:
	cE = m.G1
	if cE == 0 {
		goto av
	}
	ba = ay
	goto A
at:
	m.StepsLeft = b - 1
	cC = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, h, G)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = G
		j = W
		k = h
		l = x
		n = X
		o = B
		p = 5
		goto a
	}
	ay = cC
	goto au
av:
	m.StepsLeft = b
	return ay
B:
	if h == 0 {
		goto aw
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc&8192 != 0 {
		goto ax
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cH = *(*int32)(unsafe.Add(a, uint32(h+16)))
	az = cG
	aA = cH
f:
	bd = x + 32
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	cJ = *(*int32)(unsafe.Add(a, uint32(x+44)))
	Y = aA
	H = az
	Z = cI
	I = cJ
	J = bd
	goto C
aw:
	bb = 0
	az = bb
	aA = bb
	goto f
ax:
	az = int32(uint32(bc)>>15) & 127
	aA = h + 8
	goto f
D:
	cL = m.G1
	if cL == 2 {
		goto ay
	}
	aa = Z
	aB = 3457
	aC = H
	aD = Y
	aE = I
az:
	cV = m.G1
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	be = 0
aB:
	if base.B2i32(cV == 0)|base.B2i32(be == 0) != 0 {
		goto aC
	}
	bf = aa
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	df = m.G1
	if df == 1 {
		i = Y
		j = H
		k = Z
		l = I
		n = J
		o = B
		p = 6
		goto a
	}
	N = bg
	goto E
ay:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aa = cQ
	aB = cR
	aC = cS
	aD = cT
	aE = cU
	goto az
aF:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aE
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	bg = 0
	goto g
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	be = c2
	goto aB
aC:
	m.StepsLeft = b - 1
	c3 = Fn4928(m, aa, aB, aC, aD, 10, aE)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aF
	}
	bf = c3
	goto aD
aE:
	bg = bf
	goto g
F:
	bh = base.B2i32(N != 10)
	if N != 10 {
		ab = bh
		ac = H
		O = N
		ad = I
		ae = J
		af = B
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	bi = bh
	bj = dh
	goto G
H:
	m.StepsLeft = b
	return O
I:
	dk = *(*int32)(unsafe.Add(a, _consts[12]))
	al = dk
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, al, 16807157, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = al
		j = ag
		k = ah
		l = ai
		n = aj
		o = ak
		p = 7
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dp = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = dp
	goto O
P:
	m.StepsLeft = b - 1
	Fn1016(m, aM, 16807101, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = aM
		j = aH
		k = aI
		l = aJ
		n = aK
		o = aL
		p = 8
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, e, J, p, as, K, L, q, n, h, i, j, a6, a7, a8 int32
	var a9, ba, bb, bc, o, bd, be, bf, bg, N, bh, bi, bj, at, bk, bl int32
	var au, O, bm, av, bn, bo, P, bp, aw, bq, br, bs, Q, R, bt, bu int32
	var ax, bv, aa, bw, g, ab, ac, E, bx, by, bz, k, bA, S, bB, F int32
	var ay, ad, r, s, ae, bC, az, bD, bE, bF, bG, bH, bI, bJ, aA, bK int32
	var bL, bM, bN, bO, bP, bQ, aB, bR, bS, T, bT, aC, aD, bU, bV, aE int32
	var bW, bX, bY, bZ, b0, b1, aF, b2, b3, b4, b5, b6, aG, b7, G, b8 int32
	var aH, H, U, aI, l, I, b9, aJ, ca, cb, aK, cc, V, cd, ce, cf int32
	var cg, ch, ci, W, cj, ck, cl, cm, af, X, ag, ah, cn, co, cp, cq int32
	var cr, cs, ct, aL, cu, cv, cw, aM, aN, cx, cy, aO, cz, cA, cB, cC int32
	var cD, cE, cF, Y, cG, cH, cI, aP, cJ, ai, cK, aj, ak, al, am, an int32
	var ao, ap, aq, cL, cM, ar, cN, cO, cP, Z, cQ, t, u, v, w, x int32
	var y, z, A, B, C, D, cR, cS, cT, cU, cV, cW, d, cX, cY, cZ int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	e = l0
	J = l1
	p = l2
	as = f
	K = f
	L = f
	q = f
	n = f
	h = f
	i = f
	j = f
g:
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	o = f
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	N = as
k:
	bh = m.G1
	if bh == 0 {
		goto l
	}
	O = N
m:
	bm = m.G1
	av = 0
	if base.B2i32(bm == av)|base.B2i32(o == av) != 0 {
		goto n
	}
	P = O
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	Q = K
	R = L
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	aa = p
s:
	bw = m.G1
	if bw == 0 {
		Z = aa
		goto b
	}
	g = aa
	ab = P
	ac = Q
	E = R
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
	k = ac
v:
	bA = m.G1
	if bA != 0 {
		goto w
	}
	S = base.B2i32(k == 0)
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	ad = S
	r = E
	s = q
	ae = n
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
	G = i
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	aH = k
	H = h
	U = j
D:
	aI = ad
	l = aH
	I = ae
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	V = aI
G:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 4) != 0 {
		goto H
	}
	ai = V
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	aj = ai
	ak = l
	al = r
	am = s
	an = I
	ao = H
	ap = G
	aq = U
c:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	ar = e
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 5) != 0 {
		goto M
	}
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	Z = g
b:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 44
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
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aV
	J = a5
	p = aW
	as = aX
	K = aY
	L = aZ
	q = a0
	n = a1
	h = a2
	i = a4
	j = a3
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = D
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = b
	return 0
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	o = bc
	goto i
j:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bg = Fn4896(m, bf)
	a = m.M
	b = m.StepsLeft
	N = base.B2i32(bg != 0)
	goto k
l:
	if N != 0 {
		g = p
		ab = N
		ac = K
		E = L
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	at = Fn4907(m, bj)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto Q
	}
	au = 0
R:
	O = au
	goto m
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(at+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	au = bl
	goto R
n:
	m.StepsLeft = b - 1
	bn = Fn4347(m, O)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		t = e
		u = p
		v = O
		w = K
		x = L
		y = q
		z = n
		A = h
		B = i
		C = j
		D = 0
		goto a
	}
	P = bn
	goto o
p:
	if 0 < e {
		goto S
	}
	aw = 597
T:
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	bs = Fn4895(m, br)
	a = m.M
	b = m.StepsLeft
	Q = bs
	R = aw
	goto q
S:
	aw = 596
	goto T
r:
	m.StepsLeft = b - 1
	bu = Fn869(m, p, P, e, J, R, Q)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bv = m.G1
	if bv == ax {
		t = e
		u = p
		v = P
		w = Q
		x = R
		y = q
		z = n
		A = h
		B = i
		C = j
		D = ax
		goto a
	}
	aa = bu
	goto s
u:
	m.StepsLeft = b - 1
	by = Fn1043(m, g, 17109744)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		t = e
		u = g
		v = ab
		w = ac
		x = E
		y = q
		z = n
		A = h
		B = i
		C = j
		D = 2
		goto a
	}
	k = by
	goto v
w:
	S = ab
	goto x
y:
	if S != 0 {
		aj = S
		ak = k
		al = E
		am = q
		an = n
		ao = h
		ap = i
		aq = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = base.B2i32(F == 10)
	if F == 10 {
		aj = ay
		ak = k
		al = E
		am = F
		an = n
		ao = h
		ap = i
		aq = j
		goto c
	}
	ad = ay
	r = F + 8
	s = F
	ae = 0
	goto z
A:
	az = 0
	bD = m.G1
	if bD == 2 {
		goto U
	}
	aA = az
V:
	bK = m.G1
	if bK == 2 {
		goto W
	}
	aB = az
X:
	bR = m.G1
	if bR == 0 {
		goto Y
	}
	T = aA
Z:
	bT = m.G1
	aC = 0
	if base.B2i32(bT == aC)|base.B2i32(aB == aC) != 0 {
		goto aa
	}
	aE = T
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b7 = m.G1
	if b7 == 1 {
		t = e
		u = g
		v = ad
		w = k
		x = r
		y = s
		z = ae
		A = h
		B = i
		C = j
		D = 3
		goto a
	}
	G = aG
	goto B
U:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aA = bJ
	goto V
ad:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aD
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aF
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = T
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aF
	aG = 0
	goto d
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aB = bQ
	goto X
Y:
	bS = *(*int32)(unsafe.Add(a, _consts[23]))
	T = bS
	goto Z
aa:
	aD = 0
	m.StepsLeft = b - 1
	bU = Fn2943(m, T, aD)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ad
	}
	aE = bU
	goto ab
ac:
	aG = aE
	goto d
C:
	aH = 0
	H = k + 4
	U = s + 16
	goto D
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aJ&8192 == 0 {
		goto ae
	}
	if uint32(int32(uint32(aJ)>>15)&127) <= uint32(l) {
		Z = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	aK = r
af:
	cc = *(*int32)(unsafe.Add(a, uint32(aK+I)))
	V = cc
	goto G
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if ca <= l {
		Z = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = cb
	goto af
H:
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	af = J
	X = V
	ag = e
	ah = 3073
ah:
	cn = m.G1
	if cn == 2 {
		goto ai
	}
	aL = 0
aj:
	cu = m.G1
	if base.B2i32(cu == 0)&base.B2i32(G != 2) != 0 {
		goto ak
	}
al:
	cw = m.G1
	aM = 0
	if base.B2i32(cw == aM)|base.B2i32(aL == aM) != 0 {
		goto am
	}
	aO = X
an:
	cz = m.G1
	if cz == 0 {
		aP = aO
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		t = e
		u = g
		v = V
		w = l
		x = r
		y = s
		z = I
		A = H
		B = G
		C = U
		D = 4
		goto a
	}
	ai = aP
	goto I
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	ck = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(W)+12))
	af = cm
	X = cj
	ag = cl
	ah = ck
	goto ah
ao:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aN
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = af
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aP = 0
	goto e
ai:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aL = ct
	goto aj
ak:
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cv - -64))) = G
	goto al
am:
	aN = 0
	m.StepsLeft = b - 1
	cx = Fn4948(m, X, ah, ag, af, aN)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto ao
	}
	aO = cx
	goto an
J:
	aI = ai
	l = l + 1
	I = I + 4
	goto E
K:
	cM = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = cM
	goto L
M:
	m.StepsLeft = b - 1
	Fn1016(m, ar, 16820419, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		t = ar
		u = g
		v = aj
		w = ak
		x = al
		y = am
		z = an
		A = ao
		B = ap
		C = aq
		D = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b
	return Z
}
func Fn1035(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bO, bP, bQ, bR, bS, aD, bT, bU, ac, H, bV, bW, bX, bY, bZ int32
	var b0, b1, aE, b2, b3, aF, b4, aG, b5, b6, b7, b8, b9, v, ca, cb int32
	var cc, cd, ce, cf, w, aH, aI, aJ, aK, f, cg, ch, ci, cj, ck, cl int32
	var cm, h, cn, co, r, ad, cp, I, aL, ae, cq, cr, aM, aN, D, cs int32
	var ct, aO, aP, cu, cv, af, aQ, cw, cx, J, aR, cy, aS, aT, K, L int32
	var i, g, cz, aU, cA, cB, c, cC, cD, N, aV, cE, ag, cF, cG, aW int32
	var cH, j, cI, ah, cJ, cK, cL, cM, cN, x, cO, cP, cQ, cR, cS, cT int32
	var s, O, ai, aj, aX, aY, cU, cV, cW, cX, cY, cZ, c0, aZ, c1, c2 int32
	var a0, P, e, c3, a1, a2, c4, a3, ak, al, am, c5, a4, c6, c7, an int32
	var c8, c9, da, ao, db, dc, dd, de, df, dg, dh, y, di, dj, dk, a5 int32
	var dl, a6, dm, Q, dn, a7, do, dp, dq, dr, ds, ap, dt, du, dv, E int32
	var aq, a8, dw, dx, dy, dz, dA, dB, dC, a9, dD, dE, R, dF, ba, bb int32
	var dG, dH, bc, dI, bd, dJ, dK, dL, dM, dN, dO, ar, dP, dQ, dR, be int32
	var dS, bf, dT, dU, S, dV, as, dW, dX, dY, dZ, d0, z, d1, d2, d3 int32
	var d4, d5, d6, t, T, at, U, bg, bh, d7, d8, d9, ea, eb, ec, ed int32
	var bi, ee, ef, bj, V, d, eg, bk, bl, eh, bm, au, av, aw, ei, bn int32
	var ej, ek, ax, el, em, en, ay, eo, ep, eq, er, es, et, eu, A, ev int32
	var ew, ex, bo, ey, bp, ez, W, eA, bq, eB, eC, eD, eE, eF, az, eG int32
	var eH, eI, F, aA, br, eJ, eK, eL, eM, eN, eO, eP, bs, eQ, eR, X int32
	var eS, bt, bu, eT, eU, bv, eV, bw, eW, eX, eY, eZ, e0, e1, aB, e2 int32
	var e3, e4, bx, e5, aC, e6, e7, e8, by, e9, fa, Y, fb, bz, bA, bB int32
	var B, Z, bC, fc, fd, fe, aa, G, ff, fg, fh, bD, ab, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, fi, fj, fk, fl, fm, fn, fo, k, l, n int32
	var o, p, q, fp, fq, fr, fs, ft, fu, C, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, bN, fG, fH, fI int32
	_ = fm
	u = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	ac = l0
	H = l1
l:
	bV = m.G1
	if bV == 2 {
		goto m
	}
	aE = u
n:
	b2 = m.G1
	if b2 == 0 {
		goto o
	}
p:
	b4 = m.G1
	aG = 0
	if base.B2i32(b4 == aG)|base.B2i32(aE == aG) != 0 {
		goto q
	}
r:
	fz = m.G1
	if fz == 0 {
		goto s
	}
	m.StepsLeft = b
	return
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ac = bT
	H = bU
	goto l
t:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ac
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = H
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 8
	m.StepsLeft = b
	return
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aE = b1
	goto n
o:
	b3 = m.G0
	aF = b3 - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = H
	goto p
q:
	b5 = m.G1
	if b5 == 2 {
		goto u
	}
	w = ac
	aH = u
	aI = u
	aJ = u
	aK = u
	f = H
v:
	cg = m.G1
	if cg == 2 {
		goto w
	}
	h = u
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
	K = aH
	L = aI
	i = aJ
	g = aK
z:
	cz = m.G1
	aU = 0
	if base.B2i32(cz == aU)|base.B2i32(h == aU) != 0 {
		goto A
	}
	c = K
B:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto C
	}
	N = base.B2i32(c == 0)
D:
	if N != 0 {
		goto E
	}
	aV = 1
F:
	if aV == 0 {
		goto b
	}
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	aW = N
H:
	cH = m.G1
	if cH != 0 {
		goto I
	}
	j = i + 16
J:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	a6 = w
L:
	dm = m.G1
	if dm != 0 {
		goto M
	}
	Q = i + 16
N:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	bf = Q
P:
	dT = m.G1
	if dT == 0 {
		goto Q
	}
	S = bf
R:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	bp = S
T:
	ez = m.G1
	if ez != 0 {
		goto U
	}
	W = i + 16
V:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	aC = W
X:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
	by = aC
Z:
	e9 = m.G1
	if e9 == 0 {
		goto aa
	}
	Y = by
ab:
	fb = m.G1
	if fb == 0 {
		goto ac
	}
	bz = j
	bA = g
ad:
	bB = Y
	B = bz
	Z = bA
	bC = f
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = m.G1
	if fc == 0 {
		goto af
	}
	aa = bB
	G = bC
ag:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	fh = m.G1
	if fh == 0 {
		goto aj
	}
	bG = aa
	bH = B
	bI = Z
ak:
	bJ = bG
	bK = bH
	bL = bI
	bM = G
al:
	fi = m.G1
	if fi == 0 {
		goto am
	}
an:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
b:
	fo = m.G1
	if fo == 0 {
		goto ap
	}
d:
	fy = m.G1
	if fy == 1 {
		goto t
	}
	goto r
u:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 24
	b9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = ca
	aH = cd
	aI = cb
	aJ = cc
	aK = ce
	f = cf
	goto v
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = q
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 24
	goto d
w:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	h = cm
	goto x
y:
	co = m.G0
	r = co - 272
	m.G0 = r
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	if cp == ad {
		goto aq
	}
	I = r + 12
	aL = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	cr = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aM = cq + cr<<2
	aN = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if uint32(aN) < uint32(aM) {
		goto ar
	}
as:
	if I == 0 {
		J = aL
		goto c
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	aR = aP
at:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aS = cy
	aT = aR
au:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	K = r + 8
	L = aS
	i = r
	g = aT
	goto z
aq:
	aS = ad
	aT = 0
	goto au
c:
	aR = J
	goto at
av:
	if I != 0 {
		goto aw
	}
ax:
	cv = *(*int32)(unsafe.Add(a, uint32(D+8)))
	m.StepsLeft = b - 1
	af = Fn2448(m, cv)
	a = m.M
	b = m.StepsLeft
	if af == 2 {
		J = aL
		goto c
	}
	aQ = af + 12
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if cw&32 == 0 {
		J = aQ
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = cx
	goto c
ar:
	D = aN
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D+16)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ct&128 == 0 {
		goto av
	}
	aO = D + 28
	if uint32(aO) < uint32(aM) {
		D = aO
		goto ay
	}
	goto as
aw:
	m.StepsLeft = b - 1
	cu = Fn5306(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	goto ax
A:
	m.StepsLeft = b - 1
	cA = Fn1034(m, g, L, K)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		k = w
		l = K
		n = L
		o = g
		p = f
		q = 0
		goto a
	}
	c = cA
	goto B
C:
	N = L
	goto D
E:
	aV = cC
	goto F
G:
	ag = 1
	m.StepsLeft = b - 1
	cF = Fn6017(m, 16915778, 6, ag, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == ag {
		k = w
		l = c
		n = N
		o = g
		p = f
		q = ag
		goto a
	}
	aW = cF
	goto H
I:
	j = aW
	goto J
K:
	ah = 0
	cJ = m.G1
	if cJ == 2 {
		goto az
	}
	s = j
	O = 256
	ai = w
	aj = f
	aX = ah
	aY = ah
aA:
	cU = m.G1
	if cU == 2 {
		goto aB
	}
	aZ = ah
aC:
	c1 = m.G1
	if c1 == 0 {
		goto aD
	}
	P = aX
	e = aY
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	al = O
	am = P
aG:
	c5 = m.G1
	a4 = 0
	if base.B2i32(c5 == a4)|base.B2i32(aZ == a4) != 0 {
		goto aH
	}
	an = am
aI:
	c8 = m.G1
	if c8 == 0 {
		goto aJ
	}
aK:
	ao = an
e:
	db = m.G1
	if db == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		k = w
		l = c
		n = j
		o = g
		p = f
		q = 2
		goto a
	}
	a6 = a5
	goto L
az:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+20))
	s = cO
	O = cP
	ai = cQ
	aj = cR
	aX = cT
	aY = cS
	goto aA
aM:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(y))) = s
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	a5 = 0
	goto f
aB:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aZ = c0
	goto aC
aD:
	c2 = m.G0
	a0 = c2 - 32
	m.G0 = a0
	P = base.B2i32(s == 0)
	e = a0
	goto aE
aF:
	if P == 0 {
		goto aN
	}
	a2 = P
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	c4 = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 2337
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a3
	if s != 0 {
		goto aP
	}
	ak = a3
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	al = e + 4
	am = a2
	goto aG
aN:
	a1 = -1
	if O <= 0 {
		ao = a1
		goto e
	}
	a2 = a1
	goto aO
aP:
	ak = O - 1
	goto aQ
aH:
	m.StepsLeft = b - 1
	c6 = Fn3926(m, al, ai, aj)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aM
	}
	an = c6
	goto aI
aJ:
	if s == 0 {
		ao = an
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(da)
	goto aK
aL:
	m.G0 = e + 32
	a5 = ao
	goto f
M:
	Q = a6
	goto N
O:
	a7 = 0
	do = m.G1
	if do == 2 {
		goto aR
	}
	E = Q
	aq = c
	a8 = a7
aS:
	dw = m.G1
	if dw == 2 {
		goto aT
	}
	a9 = a7
aU:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
	R = a8
aW:
	dF = m.G1
	ba = 0
	if base.B2i32(dF == ba)|base.B2i32(a9 == ba) != 0 {
		goto aX
	}
	bc = E
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dS = m.G1
	if dS == 1 {
		k = Q
		l = c
		n = j
		o = g
		p = f
		q = 3
		goto a
	}
	bf = be
	goto P
aR:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	E = dt
	aq = du
	a8 = dv
	goto aS
a0:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = E
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = R
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	be = 0
	goto g
aT:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a9 = dC
	goto aU
aV:
	m.StepsLeft = b - 1
	dE = Fn6046(m, E)
	a = m.M
	b = m.StepsLeft
	R = dE
	goto aW
aX:
	bb = 1
	m.StepsLeft = b - 1
	dG = Fn6017(m, E, bb, R, aq)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bb {
		goto a0
	}
	bc = dG
	goto aY
aZ:
	if bc != R {
		goto a1
	}
	bd = 0
a2:
	be = bd
	goto g
a1:
	bd = -1
	goto a2
Q:
	dU = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(i))) = dU
	S = i + 16
	goto R
S:
	as = 0
	dW = m.G1
	if dW == 2 {
		goto a3
	}
	t = S
	T = 256
	at = 16938125
	U = i
	bg = as
	bh = as
a4:
	d7 = m.G1
	if d7 == 2 {
		goto a5
	}
	bi = as
a6:
	ee = m.G1
	if ee == 0 {
		goto a7
	}
	V = bg
	d = bh
a8:
	eg = m.G1
	if eg == 0 {
		goto a9
	}
	av = T
	aw = V
ba:
	ei = m.G1
	bn = 0
	if base.B2i32(ei == bn)|base.B2i32(bi == bn) != 0 {
		goto bb
	}
	ax = aw
bc:
	el = m.G1
	if el == 0 {
		goto bd
	}
be:
	ay = ax
h:
	eo = m.G1
	if eo == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ey = m.G1
	if ey == 1 {
		k = S
		l = c
		n = j
		o = g
		p = f
		q = 4
		goto a
	}
	bp = bo
	goto T
a3:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 24
	d0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	t = d1
	T = d2
	at = d3
	U = d4
	bg = d6
	bh = d5
	goto a4
bg:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aw
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	bo = 0
	goto i
a5:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bi = ed
	goto a6
a7:
	ef = m.G0
	bj = ef - 32
	m.G0 = bj
	V = base.B2i32(t == 0)
	d = bj
	goto a8
a9:
	if V == 0 {
		goto bh
	}
	bl = V
bi:
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	eh = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 2337
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bm
	if t != 0 {
		goto bj
	}
	au = bm
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	av = d + 4
	aw = bl
	goto ba
bh:
	bk = -1
	if T <= 0 {
		ay = bk
		goto h
	}
	bl = bk
	goto bi
bj:
	au = T - 1
	goto bk
bb:
	m.StepsLeft = b - 1
	ej = Fn3926(m, av, at, U)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto bg
	}
	ax = ej
	goto bc
bd:
	if t == 0 {
		ay = ax
		goto h
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(en)
	goto be
bf:
	m.G0 = d + 32
	bo = ay
	goto i
U:
	W = bp
	goto V
W:
	bq = 0
	eB = m.G1
	if eB == 2 {
		goto bl
	}
	F = W
	aA = c
	br = bq
bm:
	eJ = m.G1
	if eJ == 2 {
		goto bn
	}
	bs = bq
bo:
	eQ = m.G1
	if eQ == 0 {
		goto bp
	}
	X = br
bq:
	eS = m.G1
	bt = 0
	if base.B2i32(eS == bt)|base.B2i32(bs == bt) != 0 {
		goto br
	}
	bv = F
bs:
	eV = m.G1
	if eV == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e5 = m.G1
	if e5 == 1 {
		k = W
		l = c
		n = j
		o = g
		p = f
		q = 5
		goto a
	}
	aC = bx
	goto X
bl:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 12
	eF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(az)))
	eH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	F = eG
	aA = eH
	br = eI
	goto bm
bu:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = X
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	bx = 0
	goto j
bn:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bs = eP
	goto bo
bp:
	m.StepsLeft = b - 1
	eR = Fn6046(m, F)
	a = m.M
	b = m.StepsLeft
	X = eR
	goto bq
br:
	bu = 1
	m.StepsLeft = b - 1
	eT = Fn6017(m, F, bu, X, aA)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == bu {
		goto bu
	}
	bv = eT
	goto bs
bt:
	if bv != X {
		goto bv
	}
	bw = 0
bw:
	bx = bw
	goto j
bv:
	bw = -1
	goto bw
Y:
	m.StepsLeft = b - 1
	e7 = Fn5338(m, 0, c)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		k = aC
		l = c
		n = j
		o = g
		p = f
		q = 6
		goto a
	}
	by = e7
	goto Z
aa:
	fa = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = base.B2i32(fa <= 0)
	goto ab
ac:
	if Y != 0 {
		bJ = Y
		bK = j
		bL = g
		bM = f
		goto al
	}
	bz = 17857440
	bA = 0
	goto ad
af:
	fd = *(*int32)(unsafe.Add(a, uint32(B)))
	fe = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aa = fe
	G = fd
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, c, aa)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		k = aa
		l = c
		n = B
		o = Z
		p = G
		q = 7
		goto a
	}
	goto ai
aj:
	bD = B + 8
	ab = Z + 1
	bE = *(*int32)(unsafe.Add(a, _consts[25]))
	bF = base.B2i32(ab < bE)
	if ab < bE {
		bB = bF
		B = bD
		Z = ab
		bC = G
		goto ae
	}
	bG = bF
	bH = bD
	bI = ab
	goto ak
am:
	fj = *(*int32)(unsafe.Add(a, _consts[26]))
	if c == fj {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, _consts[27]))
	if c == fk {
		goto b
	}
	goto an
ao:
	m.StepsLeft = b - 1
	fm = Fn6007(m, c)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		k = bJ
		l = c
		n = bK
		o = bL
		p = bM
		q = 8
		goto a
	}
	goto b
ap:
	m.G0 = i + 272
	goto d
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, d, g, A, h, l, B, i, ak, al, am, an, ao, a5 int32
	var a6, a7, a8, a9, ba, bb, j, bc, bd, Y, c, Z, be, bf, ap, K int32
	var bg, bh, aq, w, L, C, aa, x, bi, bj, bk, bl, bm, bn, ar, as int32
	var v, k, at, au, bo, av, D, bp, bq, br, bs, bt, N, bu, bv, bw int32
	var bx, E, y, aw, ax, by, bz, bA, bB, bC, bD, bE, O, bF, bG, ay int32
	var az, aA, aB, F, ab, aC, bH, aD, bI, bJ, bK, P, bL, aE, aF, bM int32
	var bN, aG, bO, Q, R, bP, bQ, aH, bR, ac, bS, bT, ad, ae, bU, aI int32
	var bV, bW, bX, af, ag, ah, ai, bY, bZ, b0, b1, b2, b3, S, b4, b5 int32
	var b6, b7, b8, b9, ca, aJ, cb, aK, aL, cc, z, cd, ce, cf, cg, T int32
	var ch, aM, ci, cj, ck, U, V, cl, cm, cn, G, H, aN, W, co, cp int32
	var I, J, cq, cr, cs, ct, X, cu, cv, cw, aj, cx, cy, cz, n, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, f, cG, cH, cI int32
	var cJ, cK, cL, cM int64
	_ = bV
	u = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	d = l0
	g = l1
	A = l2
	h = l3
	l = l4
	B = l5
	i = l6
	ak = u
	al = u
	am = u
	an = u
	ao = u
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	j = u
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	c = ak
	Z = al
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	w = A
	L = Z
	C = am
	aa = an
	x = ao
o:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto p
	}
	if L != 0 {
		G = d
		H = l
		aN = L
		W = aa
		goto q
	}
	if C == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1831951131
	cJ = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cJ
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bk)
	bl = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bm)
	cK = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cM
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(bn)
	ar = 42
	as = c
s:
	v = as
	k = ar
	at = base.B2i32(h != 2)
t:
	if at != 0 {
		goto u
	}
	au = 1
v:
	if au != 0 {
		goto w
	}
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aK = v
z:
	aL = aK
A:
	cc = m.G1
	if cc != 0 {
		goto B
	}
	z = c + 56
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	T = d
G:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	cj = m.G1
	if cj == 0 {
		goto J
	}
	U = T
	V = l
K:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
M:
	cn = m.G1
	if cn == 0 {
		goto b
	}
	G = U
	H = V
	aN = z
	W = k
q:
	co = m.G1
	if co == 0 {
		goto N
	}
	I = i
	J = aN
O:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	X = g
S:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
U:
	cw = m.G1
	if cw != 0 {
		goto V
	}
	aj = c + 56
W:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 7) != 0 {
		goto X
	}
b:
	cz = m.G1
	if cz == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 48
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aT
	g = a4
	A = aU
	h = aV
	l = aW
	B = aX
	i = aY
	ak = aZ
	al = a0
	am = a1
	an = a2
	ao = a3
	goto i
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = x
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 48
	m.StepsLeft = b
	return
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	j = bb
	goto k
l:
	bd = m.G0
	Y = bd + -64
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = 0
	c = Y
	Z = base.B2i32(d == 2)
	goto m
n:
	if Z != 0 {
		goto b
	}
	bf = base.B2i32(A == 10)
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	K = d + 4
c:
	bg = *(*int32)(unsafe.Add(a, _consts[36]))
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bh
	if A == 10 {
		goto aa
	}
	aq = A
ab:
	w = aq
	L = base.B2i32(i == 0)
	C = B & -3
	aa = bf
	x = bg
	goto o
e:
	switch d {
	case 0:
		K = 17863916
		goto c
	default:
	case 6:
		goto ac
	}
	if d&1 != 0 {
		goto ad
	}
	ap = 17865128
ae:
	K = ap
	goto c
ac:
	K = 17863912
	goto c
ad:
	ap = 17863836
	goto ae
aa:
	aq = 2
	goto ab
p:
	v = L
	k = aa
	at = u
	goto t
r:
	ar = 35
	as = 17110352
	goto s
u:
	au = bi
	goto v
w:
	bo = m.G1
	av = 0
	if base.B2i32(bo == av)|base.B2i32(j == av) != 0 {
		goto af
	}
ag:
	b8 = m.G1
	if b8 == 0 {
		aL = v
		goto A
	}
	goto x
af:
	D = 0
	bp = m.G1
	if bp == 2 {
		goto ah
	}
	E = v
	y = k
	aw = D
	ax = D
ai:
	by = m.G1
	if by == 2 {
		goto aj
	}
	O = D
ak:
	bF = m.G1
	if bF == 0 {
		goto al
	}
	aB = D
	F = aw
	ab = ax
	aC = D
am:
	bH = m.G1
	if bH == 0 {
		goto an
	}
	P = ab
ao:
	bL = m.G1
	aE = 0
	if base.B2i32(bL == aE)|base.B2i32(O == aE) != 0 {
		goto ap
	}
	aG = E
aq:
	bO = m.G1
	if bO == 0 {
		goto f
	}
	Q = aG
	R = P
ar:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(O == 1) != 0 {
		goto as
	}
	ac = Q
at:
	bS = m.G1
	if bS == 0 {
		goto au
	}
	ad = ac
	ae = y
av:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(O == 2) != 0 {
		goto aw
	}
f:
	bX = m.G1
	if bX == 0 {
		goto ax
	}
g:
	b7 = m.G1
	if b7 == 1 {
		n = d
		o = g
		p = l
		q = i
		r = v
		s = k
		t = 0
		goto a
	}
	goto ag
ah:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	bv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	E = bu
	y = bv
	aw = bx
	ax = bw
	goto ai
d:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ai
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(S))) = af
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = F
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	goto g
aj:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	O = bE
	goto ak
al:
	bG = m.G0
	ay = bG - 16
	m.G0 = ay
	m.StepsLeft = b - 1
	az = Fn3145(m)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, _consts[37]))
	aB = base.B2i32(az == aA)
	F = ay
	ab = az
	aC = aA
	goto am
an:
	if aB == 0 {
		goto ay
	}
az:
	bK = *(*int32)(unsafe.Add(a, _consts[27]))
	P = bK
	goto ao
ay:
	aD = 8
	bI = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+aD)))
	if 0 <= bJ {
		Q = E
		R = ab
		goto ar
	}
	goto az
ap:
	aF = 1
	m.StepsLeft = b - 1
	bM = Fn6017(m, E, aF, y, P)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aF {
		af = E
		ag = y
		ah = P
		ai = 0
		goto d
	}
	aG = bM
	goto aq
as:
	m.StepsLeft = b - 1
	bQ = Fn3997(m, Q, y)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bR = m.G1
	if bR == aH {
		af = Q
		ag = y
		ah = R
		ai = aH
		goto d
	}
	ac = bQ
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ac
	bT = *(*int32)(unsafe.Add(a, _consts[38]))
	ad = bT
	ae = F + 12
	goto av
aw:
	aI = 1
	m.StepsLeft = b - 1
	bV = Fn5004(m, R, ad, aI, ae)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == aI {
		af = ad
		ag = ae
		ah = R
		ai = 2
		goto d
	}
	goto f
ax:
	m.G0 = F + 16
	goto g
y:
	m.StepsLeft = b - 1
	ca = Fn4020(m, h, v, k)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cb = m.G1
	if cb == aJ {
		n = d
		o = g
		p = l
		q = i
		r = v
		s = k
		t = aJ
		goto a
	}
	aK = ca
	goto z
B:
	z = aL
	goto C
D:
	m.StepsLeft = b - 1
	Fn1130(m, d, h, l, B, i, x, z)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = d
		o = g
		p = l
		q = i
		r = z
		s = k
		t = 2
		goto a
	}
	goto E
F:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T = cg
	goto G
H:
	aM = 1
	m.StepsLeft = b - 1
	Fn1131(m, T, w, h, aM, x)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aM {
		n = T
		o = g
		p = l
		q = i
		r = z
		s = k
		t = 3
		goto a
	}
	goto I
J:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = base.B2i32(C != 0)
	V = ck
	goto K
L:
	m.StepsLeft = b - 1
	Fn1132(m, V, w, g, h, U)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		n = U
		o = g
		p = V
		q = i
		r = z
		s = k
		t = 4
		goto a
	}
	goto M
N:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = base.B2i32(C != 0)
	J = cp
	goto O
P:
	m.StepsLeft = b - 1
	Fn1132(m, J, w, g, h, I)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = G
		o = g
		p = H
		q = I
		r = J
		s = W
		t = 5
		goto a
	}
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+60))
	X = ct
	goto S
T:
	m.StepsLeft = b - 1
	Fn1131(m, X, w, h, 0, x)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		n = G
		o = X
		p = H
		q = I
		r = J
		s = W
		t = 6
		goto a
	}
	goto U
V:
	aj = X
	goto W
X:
	m.StepsLeft = b - 1
	Fn1130(m, G, h, H, B, 0, x, aj)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = G
		o = aj
		p = H
		q = I
		r = J
		s = W
		t = 7
		goto a
	}
	goto b
Y:
	m.G0 = c - -64
	goto Z
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a4, a5, a6, a7, a8, c, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, i, d, j, aq, y, ar, W, as, K, z, bj, bk, bl, bm, bn int32
	var bo, bp, f, bq, at, au, br, X, L, v, bs, av, Y, Z, bt, aw int32
	var bu, bv, A, bw, ax, ay, aa, g, bx, by, N, bz, az, ab, ac, bA int32
	var bB, aA, bC, B, bD, aB, aC, aD, k, bE, aE, E, F, bF, aF, aG int32
	var O, C, aH, G, aI, bG, aJ, D, P, bH, aK, ad, ae, af, bI, bJ int32
	var bK, w, bL, H, bM, bN, Q, bO, bP, bQ, R, bR, aL, ag, aM, S int32
	var bS, aN, aO, aP, I, aQ, x, aR, bT, bU, T, U, bV, aS, bW, bX int32
	var ah, bY, bZ, J, b0, aT, b1, b2, ai, b3, aU, aj, aV, aW, b4, aX int32
	var ak, al, am, an, ao, b5, b6, V, b7, b8, b9, ap, aY, aZ, a0, a1 int32
	var a2, ca, a3, cb, cc, l, n, o, p, q, r, s, t, u, cd, ce int32
	var cf, cg, ch, ci, e, cj, ck, cl int32
	h = 0
	a4 = m.G1
	if a4 == 2 {
		goto d
	}
	i = l0
	d = l1
	j = l2
	aq = h
	y = h
	ar = h
	W = h
	as = h
	K = h
	z = h
e:
	bj = m.G1
	if bj == 2 {
		goto f
	}
	f = h
g:
	bq = m.G1
	if bq == 0 {
		goto h
	}
	X = aq
	L = ar
	v = as
i:
	bs = m.G1
	if L != 0 {
		goto j
	}
	av = 1
k:
	if av != 0 {
		goto l
	}
	aa = X
	g = L
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	N = W
o:
	bz = m.G1
	if N != 0 {
		goto p
	}
	az = 1
q:
	if az != 0 {
		goto r
	}
	aD = aa
	k = N
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	E = aD
	F = K
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	aF = E
	aG = F
w:
	O = i
	C = aF
	aH = y
	G = aG
	aI = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = m.G1
	if bG == 0 {
		goto y
	}
	D = aH
	P = aI
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	af = P
B:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
	w = af
F:
	bL = m.G1
	if bL != 0 {
		goto G
	}
	H = base.B2i32(w&32768 == 0)
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	Q = O
J:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	R = Q
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	aM = C
	S = G
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	aO = d
	aP = aM
R:
	I = R
	aQ = aO
	x = aP
	aR = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = m.G1
	if bT == 0 {
		goto T
	}
	T = aQ
	U = aR
U:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	ah = T
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	J = U
Y:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	ai = ah
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	aV = I
	aW = x
ac:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	aX = aV
	ak = ai
	al = aW
	am = J
	an = S
	ao = w
ae:
	b5 = m.G1
	if b5 == 0 {
		goto af
	}
	V = aX
ag:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	b9 = m.G1
	if b9 == 0 {
		goto aj
	}
	ap = V
	aY = ak
	aZ = al
	a0 = am
	a1 = an
	a2 = ao
ak:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 40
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
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = a9
	d = bi
	j = ba
	aq = bb
	y = bc
	ar = be
	W = bf
	as = bd
	K = bg
	z = bh
	goto e
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = u
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 40
	m.StepsLeft = b
	return 0
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto g
h:
	at = m.G0
	au = at - 32
	m.G0 = au
	br = *(*int32)(unsafe.Add(a, _consts[39]))
	X = at
	L = br
	v = au
	goto i
j:
	av = bs
	goto k
l:
	Y = X
	Z = L
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	aw = 0
	if base.B2i32(bt == aw)|base.B2i32(f == aw) != 0 {
		goto ap
	}
	A = Z
aq:
	bw = m.G1
	if bw == 0 {
		goto ar
	}
	ay = Y
as:
	aa = ay
	g = A
	goto m
ap:
	m.StepsLeft = b - 1
	bu = Fn4342(m, 16798008, 15)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		l = i
		n = d
		o = Y
		p = y
		q = Z
		r = W
		s = K
		t = z
		u = 0
		goto a
	}
	A = bu
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[39])) = A
	ax = base.B2i32(A == 0)
	if A == 0 {
		Y = ax
		Z = A
		goto ao
	}
	ay = ax
	goto as
n:
	by = *(*int32)(unsafe.Add(a, _consts[40]))
	N = by
	goto o
p:
	az = bz
	goto q
r:
	ab = aa
	ac = N
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto au
	}
	B = ac
av:
	bD = m.G1
	if bD == 0 {
		goto aw
	}
	aC = ab
ax:
	aD = aC
	k = B
	goto s
au:
	m.StepsLeft = b - 1
	bB = Fn4342(m, 16860540, 8)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bC = m.G1
	if bC == aA {
		l = i
		n = d
		o = ab
		p = y
		q = g
		r = ac
		s = K
		t = z
		u = aA
		goto a
	}
	B = bB
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[40])) = B
	aB = base.B2i32(B == 0)
	if B == 0 {
		ab = aB
		ac = B
		goto at
	}
	aC = aB
	goto ax
t:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	E = aE
	F = base.B2i32(aE&31 != 3)
	goto u
v:
	if F != 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	if E&32768 != 0 {
		aX = i
		ak = d
		al = E
		am = y
		an = F
		ao = z
		goto ae
	}
b:
	if i <= 0 {
		ap = i
		aY = d
		aZ = E
		a0 = y
		a1 = F
		a2 = z
		goto ak
	}
	aF = d
	aG = i
	goto w
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aJ
	P = base.B2i32(aJ == 0)
	goto z
A:
	if P != 0 {
		ae = P
		goto c
	}
	aK = D & 3
	if aK != 0 {
		ae = aK
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if ad&31 == 3 {
		w = ad
		goto F
	}
	ae = ad
c:
	af = ae
	goto B
C:
	m.StepsLeft = b - 1
	Fn1019(m, D, 3)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		l = O
		n = d
		o = C
		p = D
		q = g
		r = k
		s = G
		t = af
		u = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = D
	goto H
I:
	if H != 0 {
		R = O
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = bN
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, Q, 16787158, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		l = Q
		n = d
		o = C
		p = H
		q = g
		r = k
		s = G
		t = w
		u = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aL = C + 4
	ag = G - 1
	if ag != 0 {
		O = R
		C = aL
		aH = H
		G = ag
		aI = w
		goto x
	}
	aM = aL
	S = ag
	goto P
Q:
	aN = R<<2 + d
	aO = aN
	aP = aN - 4
	goto R
T:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	T = v + 16
	U = bU
	goto U
V:
	aS = 1
	m.StepsLeft = b - 1
	bW = Fn5050(m, U, g, aS, T)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aS {
		l = I
		n = T
		o = x
		p = U
		q = g
		r = k
		s = S
		t = w
		u = 4
		goto a
	}
	ah = bW
	goto W
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	J = bZ
	goto Y
Z:
	aT = 1
	m.StepsLeft = b - 1
	b1 = Fn5050(m, J, k, aT, v)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aT {
		l = I
		n = ah
		o = x
		p = J
		q = g
		r = k
		s = S
		t = w
		u = 5
		goto a
	}
	ai = b1
	goto aa
ab:
	aU = x - 4
	aj = I - 1
	if aj != 0 {
		I = aj
		aQ = ai
		x = aU
		aR = J
		goto S
	}
	aV = aj
	aW = aU
	goto ac
ad:
	m.G0 = v + 32
	m.StepsLeft = b
	return j
af:
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	V = b6
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, V, 16856287, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		l = V
		n = ak
		o = al
		p = am
		q = g
		r = k
		s = an
		t = ao
		u = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	a3 = 1
	m.StepsLeft = b - 1
	Fn4903(m, ap, a3, -1)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == a3 {
		l = ap
		n = aY
		o = aZ
		p = a0
		q = g
		r = k
		s = a1
		t = a2
		u = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bc, bd, be, bf, bg, c, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, j, d, f, ay, y, az, aa, K, aA, z, br, bs, bt, bu, bv int32
	var bw, bx, g, by, bz, aB, aC, A, L, v, bA, bB, N, ab, O, P int32
	var bC, ac, F, Q, bD, aD, ad, ae, bE, aE, bF, bG, B, bH, aF, aG int32
	var af, h, bI, bJ, R, bK, aH, ag, ah, bL, bM, aI, bN, C, bO, aJ int32
	var aK, ai, k, bP, aL, aM, S, D, aN, G, aO, bQ, aP, E, T, bR int32
	var aQ, aj, ak, al, bS, bT, bU, w, bV, H, bW, bX, U, bY, bZ, b0 int32
	var V, b1, aR, am, aS, W, b2, aT, aU, aV, I, aW, x, aX, b3, b4 int32
	var X, Y, b5, aY, b6, b7, an, b8, b9, J, ca, aZ, cb, cc, ao, cd int32
	var a0, ap, a1, a2, ce, a3, aq, ar, as, at, au, av, aw, cf, cg, Z int32
	var ch, ci, cj, ax, a4, a5, a6, a7, a8, a9, ba, ck, bb, cl, cm, l int32
	var n, o, p, q, r, s, t, u, cn, co, cp, cq, cr, cs, e, ct int32
	var cu, cv int32
	i = 0
	bc = m.G1
	if bc == 2 {
		goto d
	}
	j = l0
	d = l1
	f = l2
	ay = i
	y = i
	az = i
	aa = i
	K = i
	aA = i
	z = i
e:
	br = m.G1
	if br == 2 {
		goto f
	}
	g = i
g:
	by = m.G1
	if by == 0 {
		goto h
	}
	A = ay
	L = az
	v = aA
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	ac = A
	F = L
	Q = aa
k:
	bD = m.G1
	if Q != 0 {
		goto l
	}
	aD = 1
m:
	if aD != 0 {
		goto n
	}
	af = ac
	h = Q
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	R = K
q:
	bK = m.G1
	if R != 0 {
		goto r
	}
	aH = 1
s:
	if aH != 0 {
		goto t
	}
	ai = af
	k = R
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	aL = ai
	aM = F
w:
	S = j
	D = aL
	aN = y
	G = aM
	aO = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	E = aN
	T = aO
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	al = T
B:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	w = al
F:
	bV = m.G1
	if bV != 0 {
		goto G
	}
	H = base.B2i32(w&32768 == 0)
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	U = S
J:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	b0 = m.G1
	if b0 == 0 {
		goto M
	}
	V = U
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	aS = D
	W = G
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
	aU = d
	aV = aS
R:
	I = V
	aW = aU
	x = aV
	aX = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto T
	}
	X = aW
	Y = aX
U:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	an = X
W:
	b8 = m.G1
	if b8 == 0 {
		goto X
	}
	J = Y
Y:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	ao = an
aa:
	cd = m.G1
	if cd == 0 {
		goto ab
	}
	a1 = I
	a2 = x
ac:
	ce = m.G1
	if ce == 0 {
		goto ad
	}
	a3 = a1
	aq = ao
	ar = a2
	as = J
	at = W
	au = h
	av = k
	aw = w
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	Z = a3
ag:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
	ax = Z
	a4 = aq
	a5 = ar
	a6 = as
	a7 = at
	a8 = au
	a9 = av
	ba = aw
ak:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 40
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = bh
	d = bq
	f = bi
	ay = bj
	y = bk
	az = bl
	aa = bn
	K = bo
	aA = bm
	z = bp
	goto e
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = u
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = b
	return 0
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto g
h:
	bz = m.G0
	aB = bz - 32
	m.G0 = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aC
	L = base.B2i32(aC&31 != 3)
	v = aB
	goto i
j:
	if L != 0 {
		O = A
		P = L
		goto b
	}
	bB = base.B2i32(f == 0)
	if f == 0 {
		O = A
		P = bB
		goto b
	}
	N = f & 3
	if N != 0 {
		O = A
		P = N
		goto b
	}
	ab = A & 32768
	if ab != 0 {
		a3 = j
		aq = d
		ar = ab
		as = y
		at = N
		au = aa
		av = K
		aw = z
		goto ae
	}
	O = ab
	P = N
b:
	bC = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = O
	F = P
	Q = bC
	goto k
l:
	aD = bD
	goto m
n:
	ad = ac
	ae = Q
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	aE = 0
	if base.B2i32(bE == aE)|base.B2i32(g == aE) != 0 {
		goto ap
	}
	B = ae
aq:
	bH = m.G1
	if bH == 0 {
		goto ar
	}
	aG = ad
as:
	af = aG
	h = B
	goto o
ap:
	m.StepsLeft = b - 1
	bF = Fn4342(m, 16798024, 16)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		l = j
		n = d
		o = ad
		p = y
		q = F
		r = ae
		s = K
		t = z
		u = 0
		goto a
	}
	B = bF
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[41])) = B
	aF = base.B2i32(B == 0)
	if B == 0 {
		ad = aF
		ae = B
		goto ao
	}
	aG = aF
	goto as
p:
	bJ = *(*int32)(unsafe.Add(a, _consts[42]))
	R = bJ
	goto q
r:
	aH = bK
	goto s
t:
	ag = af
	ah = R
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 1) != 0 {
		goto au
	}
	C = ah
av:
	bO = m.G1
	if bO == 0 {
		goto aw
	}
	aK = ag
ax:
	ai = aK
	k = C
	goto u
au:
	m.StepsLeft = b - 1
	bM = Fn4342(m, 16860569, 9)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bN = m.G1
	if bN == aI {
		l = j
		n = d
		o = ag
		p = y
		q = F
		r = h
		s = ah
		t = z
		u = aI
		goto a
	}
	C = bM
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[42])) = C
	aJ = base.B2i32(C == 0)
	if C == 0 {
		ag = aJ
		ah = C
		goto at
	}
	aK = aJ
	goto ax
v:
	if j <= 0 {
		ax = j
		a4 = d
		a5 = ai
		a6 = y
		a7 = F
		a8 = h
		a9 = k
		ba = z
		goto ak
	}
	aL = d
	aM = j
	goto w
y:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aP
	T = base.B2i32(aP == 0)
	goto z
A:
	if T != 0 {
		ak = T
		goto c
	}
	aQ = E & 3
	if aQ != 0 {
		ak = aQ
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj&31 == 3 {
		w = aj
		goto F
	}
	ak = aj
c:
	al = ak
	goto B
C:
	m.StepsLeft = b - 1
	Fn1019(m, E, 3)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = S
		n = d
		o = D
		p = E
		q = G
		r = h
		s = k
		t = al
		u = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = E
	goto H
I:
	if H != 0 {
		V = S
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, _consts[11]))
	U = bX
	goto J
K:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16787184, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		l = U
		n = d
		o = D
		p = H
		q = G
		r = h
		s = k
		t = w
		u = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aR = D + 4
	am = G - 1
	if am != 0 {
		S = V
		D = aR
		aN = H
		G = am
		aO = w
		goto x
	}
	aS = aR
	W = am
	goto P
Q:
	aT = V<<2 + d
	aU = aT
	aV = aT - 4
	goto R
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = f
	X = v + 16
	Y = b4
	goto U
V:
	aY = 1
	m.StepsLeft = b - 1
	b6 = Fn5050(m, Y, h, aY, X)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == aY {
		l = I
		n = X
		o = x
		p = Y
		q = W
		r = h
		s = k
		t = w
		u = 4
		goto a
	}
	an = b6
	goto W
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	J = b9
	goto Y
Z:
	aZ = 1
	m.StepsLeft = b - 1
	cb = Fn5050(m, J, k, aZ, v)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aZ {
		l = I
		n = an
		o = x
		p = J
		q = W
		r = h
		s = k
		t = w
		u = 5
		goto a
	}
	ao = cb
	goto aa
ab:
	a0 = x - 4
	ap = I - 1
	if ap != 0 {
		I = ap
		aW = ao
		x = a0
		aX = J
		goto S
	}
	a1 = ap
	a2 = a0
	goto ac
ad:
	m.G0 = v + 32
	m.StepsLeft = b
	return f
af:
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = cg
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, Z, 16856323, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = Z
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bb = 1
	m.StepsLeft = b - 1
	Fn4903(m, ax, bb, -1)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == bb {
		l = ax
		n = a4
		o = a5
		p = a6
		q = a7
		r = a8
		s = a9
		t = ba
		u = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1245(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, a8, a9, ba, bb, bc int32
	var bd, ae, be, bf, bg, bh, bi, n, bj, bk, bl, bm, af, f, ag, o int32
	var bn, bo, bp, bq, br, bs, bt, p, bu, bv, ah, q, g, bw, h, bx int32
	var ai, aj, by, bz, I, bA, ak, r, bB, bC, s, t, bD, al, bE, bF int32
	var bG, bH, bI, i, bJ, bK, bL, bM, bN, u, v, w, J, am, bO, bP int32
	var bQ, bR, bS, bT, bU, K, bV, bW, L, x, y, bX, z, bY, an, ao int32
	var bZ, b0, N, b1, O, b2, b3, ap, b4, aq, ar, b5, as, at, b6, b7 int32
	var b8, b9, ca, cb, j, cc, cd, ce, au, av, cf, aw, ax, A, ay, cg int32
	var az, P, Q, ch, ci, B, cj, ck, cl, cm, cn, co, aA, cp, cq, C int32
	var R, cr, cs, ct, cu, cv, cw, cx, cy, aB, cz, cA, cB, cC, cD, S int32
	var cE, cF, cG, D, aC, c, cH, cI, cJ, cK, cL, cM, cN, aD, cO, cP int32
	var E, cQ, F, cR, aE, G, cS, T, e, aF, aG, aH, aI, U, aJ, aK int32
	var aL, V, aM, aN, cT, k, aO, W, cU, aP, cV, cW, aQ, cX, cY, cZ int32
	var c0, c1, c2, c3, X, c4, c5, c6, aR, c7, Y, c8, aS, c9, da, db int32
	var dc, dd, de, aT, df, dg, dh, Z, di, aU, aV, dj, aa, ab, ac, ad int32
	var dk, dl, dm, dn, do, dp, H, dq, dr, ds, aW, dt, aX, du, dv, dw int32
	var dx, dy, dz, aY, dA, dB, dC, dD, dE int32
	d = 0
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	l = l0
j:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	ae = 0
l:
	if base.B2i32(a6 == 0)|base.B2i32(ae == 0) != 0 {
		goto m
	}
	aX = l
n:
	du = m.G1
	if du == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto j
p:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + aY
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = l
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + aY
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
	ae = bd
	goto l
m:
	be = m.G1
	if be == 2 {
		goto q
	}
	af = d
	f = l
	ag = d
	o = d
r:
	bn = m.G1
	if bn == 2 {
		goto s
	}
	p = d
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	q = af
	g = ag
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	h = q
x:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(p == ai) != 0 {
		goto y
	}
	I = f
z:
	bA = m.G1
	if bA == 0 {
		ax = h
		A = I
		ay = o
		goto A
	}
	ak = h
	r = I
B:
	bB = m.G1
	if bB == 0 {
		goto C
	}
	s = ak
	t = o
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(p == 1) != 0 {
		goto E
	}
	aw = r
F:
	ax = s
	A = aw
	ay = t
A:
	cg = m.G1
	if cg == 0 {
		goto G
	}
	P = ax
	Q = ay
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	B = P
J:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
	aU = B
L:
	aV = aU
M:
	dj = m.G1
	if dj == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		goto p
	}
	aX = aW
	goto n
q:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = bm
	f = bj
	ag = bk
	o = bl
	goto r
c:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ad
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	aW = 0
	goto e
s:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	p = bt
	goto t
u:
	bv = m.G0
	ah = bv - 16
	m.G0 = ah
	q = 0
	g = ah
	goto v
w:
	if q != 0 {
		ak = q
		r = f
		goto B
	}
	h = g + 12
	goto x
y:
	aj = 1
	m.StepsLeft = b - 1
	by = Fn5921(m, f, h, 17882164, 17882168, aj)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == aj {
		aa = h
		ab = f
		ac = o
		ad = 0
		goto c
	}
	I = by
	goto z
C:
	bC = *(*int32)(unsafe.Add(a, _consts[43]))
	s = g + 12
	t = bC
	goto D
E:
	al = 0
	bE = m.G1
	if bE == 2 {
		goto O
	}
	u = r
	v = s
	w = 17882164
	J = t
	am = al
P:
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	K = al
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	x = J
	y = am
T:
	bX = m.G1
	if bX == 0 {
		goto U
	}
	z = x
V:
	bY = m.G1
	an = 0
	if base.B2i32(bY == an)|base.B2i32(K == an) != 0 {
		goto W
	}
	N = z
X:
	b1 = m.G1
	if b1 == 0 {
		ar = N
		goto Y
	}
	O = N
Z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(K == 1) != 0 {
		goto aa
	}
	aq = O
ab:
	ar = aq
Y:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 1
	cf = m.G1
	if cf == av {
		aa = s
		ab = r
		ac = t
		ad = av
		goto c
	}
	aw = au
	goto F
O:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = bJ
	v = bN
	w = bK
	J = bL
	am = bM
	goto P
g:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = at
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	au = 0
	goto f
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	K = bU
	goto R
S:
	bW = m.G0
	L = bW - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	x = 0
	y = L
	goto T
U:
	if x != 0 {
		O = x
		goto Z
	}
	z = y + 12
	goto V
W:
	ao = 0
	m.StepsLeft = b - 1
	bZ = Fn5921(m, u, v, w, z, ao)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		as = z
		at = ao
		goto g
	}
	N = bZ
	goto X
aa:
	m.StepsLeft = b - 1
	b3 = Fn5937(m, u, v, w)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b4 = m.G1
	if b4 == ap {
		as = O
		at = ap
		goto g
	}
	aq = b3
	goto ab
ac:
	m.G0 = y + 16
	au = ar
	goto f
G:
	az = -1
	P = az
	Q = base.B2i32(A != az)
	goto H
I:
	if Q != 0 {
		ci = *(*int32)(unsafe.Add(a, _consts[45]))
		B = ci
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 44
	aV = P
	goto M
K:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	C = B
	R = A
ae:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto af
	}
	aB = 0
ag:
	if base.B2i32(cr == 0)|base.B2i32(aB == 0) != 0 {
		goto ah
	}
	Y = C
ai:
	c8 = m.G1
	if c8 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	di = m.G1
	if di == 1 {
		aa = B
		ab = A
		ac = Q
		ad = 2
		goto c
	}
	aU = Z
	goto L
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	cq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	C = cq
	R = cp
	goto ae
ak:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = R
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = C
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	Z = 0
	goto d
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aB = cy
	goto ag
ah:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	D = R
	aC = d
	c = C
am:
	cH = m.G1
	if cH == 2 {
		goto an
	}
	aD = d
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	W = aC
aq:
	cU = m.G1
	aP = 0
	if base.B2i32(cU == aP)|base.B2i32(aD == aP) != 0 {
		goto ar
	}
	aQ = D
as:
	cX = m.G1
	if cX == 0 {
		aR = aQ & 65535
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		goto ak
	}
	Y = aR
	goto ai
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	cF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(S)+8))
	D = cE
	aC = cG
	c = cF
	goto am
at:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = D
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	aR = 0
	goto h
an:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aD = cN
	goto ao
ap:
	if c&3 == 0 {
		e = c
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cP == 0 {
		goto au
	}
	E = c + 1
	if E&3 == 0 {
		e = E
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cQ == 0 {
		k = E
		goto b
	}
	F = c + 2
	if F&3 == 0 {
		e = F
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cR == 0 {
		k = F
		goto b
	}
	aE = 3
	G = c + aE
	if G&aE == 0 {
		e = G
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cS == 0 {
		k = G
		goto b
	}
	T = c + 4
	if T&3 != 0 {
		k = T
		goto b
	}
	e = T
a:
	aF = e - 5
	aG = e - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 4
	aI = aF + aH
	U = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = U
		goto av
	}
	aL = aI
	V = U
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cT != 0 {
		aL = aN
		V = V + aM
		goto aw
	}
	k = aN
b:
	aO = k - c
ax:
	W = aO
	goto aq
au:
	aO = 0
	goto ax
ar:
	m.StepsLeft = b - 1
	cV = m.Wasi_snapshot_preview1.Path_remove_directory(m, D, c, W)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto at
	}
	aQ = cV
	goto as
aj:
	aS = 0
	if Y == aS {
		Z = aS
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = Y
	Z = -1
	goto d
N:
	m.G0 = g + 16
	aW = aV
	goto e
o:
	m.StepsLeft = b
	return aX
}
func Fn1472(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bQ, bR, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, b2, c int32
	var aX, aY, u, k, l, n, p, b3, b4, b5, b6, b7, b8, b9, q, ca int32
	var aZ, d, v, cb, Z, cc, w, h, x, a0, y, cd, a1, ce, cf, cg int32
	var a2, a3, ch, aa, a4, ci, a5, a6, a7, cj, ck, cl, a8, cm, ab, ac int32
	var z, a9, cn, ba, au, o, e, av, A, r, s, co, t, bb, cp, ad int32
	var bc, aw, ax, ay, cq, cr, ae, af, B, C, cs, bd, ct, cu, i, cv int32
	var cw, be, ag, ah, bf, bg, cx, bh, cy, cz, bi, cA, cB, az, cC, bj int32
	var bk, bl, D, E, F, G, H, I, J, K, cD, ai, L, aj, ak, al int32
	var am, an, ao, cE, aA, cF, cG, cH, cI, cJ, aB, cK, cL, cM, ap, bm int32
	var bn, cN, cO, cP, cQ, cR, cS, cT, aC, cU, cV, aD, N, aE, cW, bo int32
	var cX, cY, aF, cZ, c0, aG, c1, c2, bp, c3, c4, bq, br, c5, c6, c7 int32
	var c8, c9, da, aH, db, dc, dd, bs, de, df, dg, dh, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, di, aQ, dj, dk, dl, dm, dn, bt, do, dp, bu, bv int32
	var dq, dr, ds, dt, du, dv, dw, bw, dx, dy, aR, dz, aS, aT, dA, bx int32
	var dB, dC, dD, dE, dF, dG, dH, dI, by, dJ, dK, dL, dM, dN, bz, bA int32
	var bB, bC, bD, bE, bF, bG, dO, bH, dP, dQ, dR, dS, dT, dU, dV, bI int32
	var dW, dX, dY, dZ, d0, d1, d2, O, d3, d4, aq, d5, d6, P, d7, bJ int32
	var d8, bK, bL, d9, ea, aU, eb, bM, ec, ed, ar, ee, aV, ef, eg, aW int32
	var eh, bN, ei, ej, bO, ek, el, em, as, at, en, eo, ep, eq, er, bP int32
	var es, et, eu, ev, ew, ex, ey, Q, R, S, T, U, V, W, X, Y int32
	var ez, eA, eB, eC, eD, eE, j, eF, eG, eH int32
	_, _ = c2, ef
	f = 0
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	c = l0
	aX = f
	aY = f
	u = f
	k = f
	l = f
	n = f
	p = f
j:
	b3 = m.G1
	if b3 == 2 {
		goto k
	}
	q = f
l:
	ca = m.G1
	if ca == 0 {
		goto m
	}
	d = aX
	v = aY
n:
	cb = m.G1
	if cb == 0 {
		goto o
	}
	au = d
	o = v
	e = u
	av = k
	A = l
	r = n
	s = p
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	ae = au
	af = av
	B = A
	C = r
r:
	cs = m.G1
	bd = 0
	if base.B2i32(cs == bd)|base.B2i32(q == bd) != 0 {
		goto s
	}
	i = ae
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	be = af
v:
	ag = i
	ah = be
	bf = B
	bg = C
w:
	cx = m.G1
	if cx == 0 {
		goto x
	}
	bk = c
	bl = ag
y:
	D = bk
	E = bl
	F = o
	G = e
	H = ah
	I = bf
	J = bg
	K = s
b:
	cD = m.G1
	if cD == 0 {
		goto z
	}
	ai = D
	L = E
	aj = F
	ak = G
	al = H
	am = I
	an = J
	ao = K
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
E:
	dh = m.G1
	if dh == 0 {
		goto F
	}
	aI = ai
	aJ = L
	aK = aj
	aL = ak
	aM = al
	aN = am
	aO = an
	aP = ao
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(q == 3) != 0 {
		goto H
	}
I:
	dN = m.G1
	if dN == 0 {
		goto J
	}
	bz = aI
	bA = aJ
	bB = aK
	bC = aL
	bD = aM
	bE = aN
	bF = aO
	bG = aP
K:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(q == 4) != 0 {
		goto L
	}
M:
	ey = m.G1
	if ey == 0 {
		goto N
	}
	m.StepsLeft = b
	return
i:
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
	c = bV
	aX = b2
	aY = bW
	u = bX
	k = bY
	l = bZ
	n = b0
	p = b1
	goto j
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = Y
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = X
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 32
	m.StepsLeft = b
	return
k:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	q = b9
	goto l
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	d = aZ
	v = base.B2i32(aZ == 0)
	goto n
o:
	if v != 0 {
		D = c
		E = d
		F = v
		G = u
		H = k
		I = l
		J = n
		K = p
		goto b
	}
	if d&3 != 0 {
		D = c
		E = d
		F = v
		G = u
		H = k
		I = l
		J = n
		K = p
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	cc = *(*int32)(unsafe.Add(a, uint32(Z+556)))
	if cc != 0 {
		D = c
		E = d
		F = Z
		G = u
		H = k
		I = l
		J = n
		K = p
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w&31 == 0 {
		ai = c
		L = d
		aj = Z
		ak = w
		al = k
		am = l
		an = n
		ao = p
		goto A
	}
	h = *(*int32)(unsafe.Add(a, uint32(Z+552)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(h+12))))
	if w&32 != 0 {
		goto O
	}
	a0 = 0
P:
	if a0 != 0 {
		D = c
		E = d
		F = h
		G = w
		H = k
		I = l
		J = n
		K = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+604)))
	if y == 0 {
		goto Q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	a1 = d & 65535
	ce = base.I32_div_u_s(a1, int32(640))
	cf = *(*int32)(unsafe.Add(a, uint32(cd+ce<<2+44)))
	cg = base.I32_div_u_s(a1, int32(20))
	if int32(uint32(cf)>>(uint(cg)%32))&1 != 0 {
		goto e
	}
	if w&32 == 0 {
		goto e
	}
	ab = h
	ac = y
	z = x
d:
	a9 = 12
	cn = z | 8
	*(*uint16)(unsafe.Add(a, uint32(ab+a9))) = uint16(cn)
	ba = *(*int32)(unsafe.Add(a, uint32(h+1160)))
	au = base.B2i32(ba == 0)
	o = h
	e = ba
	av = ac
	A = a9
	r = 1
	s = z
	goto p
O:
	a0 = x & 1024
	goto P
Q:
	ab = h
	ac = y
	z = x
	goto d
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(y&-65536)))
	a3 = y & 65535
	ch = base.I32_div_u_s(a3, int32(640))
	aa = a2 + ch<<2 + 1692
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ci = base.I32_div_u_s(a3, int32(20))
	a5 = int32(1) << (uint(ci) % 32)
	if a4&a5 != 0 {
		ab = h
		ac = aa
		z = x
		goto d
	}
	a6 = 12
	a7 = a2 + a6
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	ck = cj | 2
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(aa))) = int32(int64(a5) | int64(a4))
	cl = *(*int32)(unsafe.Add(a, _consts[9]))
	a8 = *(*int32)(unsafe.Add(a, uint32(cl+552)))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(a8+a6))))
	ab = a8
	ac = aa
	z = cm
	goto d
q:
	if au != 0 {
		aw = av
		ax = A
		ay = r
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bb) < uint32(t) {
		goto R
	}
	cp = base.B2i32(t == 0)
	if t == 0 {
		aw = cp
		ax = A
		ay = r
		goto f
	}
	ad = t<<3 + 8
	bc = base.B2i32(ad < 0)
	if ad < 0 {
		aI = c
		aJ = t
		aK = o
		aL = e
		aM = bc
		aN = ad
		aO = r
		aP = s
		goto G
	}
	aw = bc
	ax = ad
	ay = t << 1
f:
	cq = *(*int32)(unsafe.Add(a, _consts[9]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+552)))
	ae = cr
	af = aw
	B = ax
	C = ay
	goto r
R:
	ag = e
	ah = bb
	bf = A
	bg = r
	goto w
s:
	m.StepsLeft = b - 1
	ct = Fn1473(m, ae, e, B)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		Q = c
		R = ae
		S = o
		T = e
		U = af
		V = B
		W = C
		X = s
		Y = 0
		goto a
	}
	i = ct
	goto t
u:
	if i == 0 {
		bz = c
		bA = i
		bB = o
		bC = e
		bD = af
		bE = B
		bF = C
		bG = s
		goto K
	}
	if e == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = C
	*(*int32)(unsafe.Add(a, uint32(o+1160))) = i
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	be = cw
	goto v
S:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto T
x:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	bh = 8
	*(*int32)(unsafe.Add(a, uint32(ah<<2+ag+bh))) = c
	if s&bh == 0 {
		goto U
	}
V:
	az = o + 592
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	bj = cC + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bj
	bk = bj
	bl = az
	goto y
U:
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+552)))
	bi = cz + 12
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	cB = cA & 65527
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(cB)
	goto V
z:
	m.StepsLeft = b
	return
B:
	aA = 0
	cF = m.G1
	if cF == 2 {
		goto W
	}
	ap = L
	bm = aA
	bn = aA
X:
	cN = m.G1
	if cN == 2 {
		goto Y
	}
	aC = aA
Z:
	cU = m.G1
	if cU == 0 {
		goto aa
	}
	N = bm
	aE = bn
ab:
	cW = m.G1
	bo = 0
	if base.B2i32(cW == bo)|base.B2i32(aC == bo) != 0 {
		goto ac
	}
	aF = ap
ad:
	cZ = m.G1
	if cZ == 0 {
		goto ae
	}
	aG = aF
af:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(aC == 1) != 0 {
		goto ag
	}
ah:
	c4 = m.G1
	if c4 == 0 {
		goto ai
	}
g:
	bs = 1
	de = m.G1
	if de == bs {
		Q = ai
		R = L
		S = aj
		T = ak
		U = al
		V = am
		W = an
		X = ao
		Y = bs
		goto a
	}
	goto C
W:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aB)))
	cL = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ap = cK
	bm = cM
	bn = cL
	goto X
h:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = br
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	goto g
Y:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aC = cT
	goto Z
aa:
	cV = m.G0
	aD = cV - 272
	m.G0 = aD
	N = aD
	aE = aD + 16
	goto ab
ac:
	m.StepsLeft = b - 1
	cX = Fn1541(m, aE, 256, ap)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bq = ap
		br = 0
		goto h
	}
	aF = cX
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	c0 = *(*int32)(unsafe.Add(a, _consts[27]))
	aG = c0
	goto af
ag:
	m.StepsLeft = b - 1
	c2 = Fn6012(m, aG, 16926325, N)
	a = m.M
	b = m.StepsLeft
	bp = 1
	c3 = m.G1
	if c3 == bp {
		bq = aG
		br = bp
		goto h
	}
	goto ah
ai:
	m.G0 = N + 272
	goto g
D:
	m.StepsLeft = b - 1
	Fn1035(m, 16790845, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		Q = ai
		R = L
		S = aj
		T = ak
		U = al
		V = am
		W = an
		X = ao
		Y = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aQ = 0
	dj = m.G1
	if dj == 2 {
		goto aj
	}
	bu = aQ
	bv = aQ
ak:
	dq = m.G1
	if dq == 2 {
		goto al
	}
	bw = aQ
am:
	dx = m.G1
	if dx == 0 {
		goto an
	}
	aS = bu
	aT = bv
ao:
	dA = m.G1
	bx = 0
	if base.B2i32(dA == bx)|base.B2i32(bw == bx) != 0 {
		goto ap
	}
aq:
	dC = m.G1
	if dC == 0 {
		goto ar
	}
as:
	dM = m.G1
	if dM == 1 {
		Q = aI
		R = aJ
		S = aK
		T = aL
		U = aM
		V = aN
		W = aO
		X = aP
		Y = 3
		goto a
	}
	goto I
aj:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bt)))
	dp = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = dp
	bv = do
	goto ak
at:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aT
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aS
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	goto as
al:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bw = dw
	goto am
an:
	dy = m.G0
	aR = dy - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR))) = 16834106
	dz = *(*int32)(unsafe.Add(a, _consts[46]))
	aS = dz
	aT = aR
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1433(m, aS, 16804314, aT)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bH = 0
	dP = m.G1
	if dP == 2 {
		goto au
	}
	bI = bH
av:
	dW = m.G1
	if dW == 2 {
		goto aw
	}
	O = bH
ax:
	d3 = m.G1
	if d3 == 0 {
		goto ay
	}
	aq = bI
az:
	d5 = m.G1
	if d5 == 0 {
		goto aA
	}
	P = aq
aB:
	d7 = m.G1
	if P != 0 {
		goto aC
	}
	bJ = 1
aD:
	if bJ != 0 {
		goto aE
	}
	bM = P
aF:
	ec = m.G1
	if ec == 0 {
		goto aG
	}
	ar = bM
aH:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(O == 1) != 0 {
		goto aI
	}
aJ:
	aW = ar
aK:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(O == 2) != 0 {
		goto aL
	}
aM:
	ej = m.G1
	if ej == 0 {
		goto aN
	}
	bO = aW
aO:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(O == 3) != 0 {
		goto aP
	}
aQ:
	em = m.G1
	if em == 0 {
		goto aR
	}
aS:
	ex = m.G1
	if ex == 1 {
		Q = bz
		R = bA
		S = bB
		T = bC
		U = bD
		V = bE
		W = bF
		X = bG
		Y = 4
		goto a
	}
	goto M
au:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bI = dV
	goto av
c:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = at
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bP
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = as
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bP
	goto aS
aw:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	O = d2
	goto ax
ay:
	m.StepsLeft = b - 1
	d4 = Fn4426(m)
	a = m.M
	b = m.StepsLeft
	aq = d4
	goto az
aA:
	if aq != 0 {
		bO = aq
		goto aO
	}
	m.StepsLeft = b - 1
	d6 = Fn4532(m)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(d6 == 0)
	goto aB
aC:
	bJ = d7
	goto aD
aE:
	d8 = m.G1
	bK = 0
	if base.B2i32(d8 == bK)|base.B2i32(O == bK) != 0 {
		goto aT
	}
	aU = P
aU:
	eb = m.G1
	if eb == 0 {
		aW = aU
		goto aK
	}
	bM = aU
	goto aF
aT:
	bL = 0
	m.StepsLeft = b - 1
	d9 = Fn4425(m, 930, bL)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		as = P
		at = bL
		goto c
	}
	aU = d9
	goto aU
aG:
	ed = *(*int32)(unsafe.Add(a, _consts[27]))
	ar = ed
	goto aH
aI:
	aV = 1
	m.StepsLeft = b - 1
	ef = Fn6017(m, 16924180, 34, aV, ar)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == aV {
		as = ar
		at = aV
		goto c
	}
	goto aJ
aL:
	bN = 1
	m.StepsLeft = b - 1
	Fn5942(m, bN)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == bN {
		as = aW
		at = 2
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		as = bO
		at = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, cH, cI, cJ, cK, cL, t, cM, cN, cO, cP, cQ, cR, g, V, c int32
	var by, aU, bz, cS, cT, cU, cV, cW, cX, cY, j, cZ, c0, W, X, k int32
	var c1, bA, aV, c2, c3, c4, c5, c6, D, c7, c8, c9, da, db, E, aW int32
	var bB, bC, Y, dc, dd, de, df, dg, dh, di, Z, dj, dk, bD, F, aa int32
	var dl, G, dm, bE, bF, dn, do, aX, dp, ab, bG, dq, dr, ac, ad, ds int32
	var dt, bH, du, bI, ae, bJ, bK, dv, bL, aY, aZ, dw, dx, af, dy, dz int32
	var dA, bM, bN, dB, a0, a1, a2, a3, dC, dD, dE, dF, dG, dH, H, dI int32
	var dJ, dK, bO, dL, ag, dM, ah, dN, bP, bQ, l, dO, a4, dP, a5, dQ int32
	var ai, dR, dS, dT, dU, dV, a6, dW, dX, dY, a7, bR, aj, dZ, d0, d1 int32
	var d2, d3, d4, d5, bS, d6, d7, ak, al, d8, bT, d9, ea, bU, eb, bV int32
	var ec, ed, ee, ef, eg, eh, a8, ei, ej, ek, bW, bX, el, bY, em, am int32
	var an, en, a9, eo, ep, eq, er, es, I, et, eu, ev, ew, ex, J, ba int32
	var bZ, b0, ao, ey, ez, eA, eB, eC, eD, eE, ap, eF, eG, b1, K, aq int32
	var eH, L, eI, b2, b3, eJ, eK, bb, eL, ar, b4, eM, eN, as, at, eO int32
	var eP, b5, eQ, b6, au, b7, b8, eR, b9, bc, bd, eS, eT, av, eU, eV int32
	var eW, ca, cb, eX, be, bf, bg, bh, eY, eZ, e0, e1, e2, e3, N, e4 int32
	var e5, e6, cc, e7, aw, e8, d, bi, e9, O, fa, bj, ax, fb, ay, fc int32
	var fd, fe, ff, fg, az, fh, fi, fj, fk, h, bk, cd, bl, fl, fm, fn int32
	var fo, fp, fq, fr, P, fs, ft, ce, e, fu, cf, cg, ch, fv, fw, u int32
	var fx, aA, fy, ci, aB, Q, fz, aC, fA, fB, cj, fC, aD, fD, ck, cl int32
	var fE, bm, bn, fF, fG, fH, fI, fJ, fK, cm, bo, fL, fM, fN, bp, fO int32
	var fP, fQ, aE, aF, aG, aH, fR, fS, fT, fU, fV, fW, aI, fX, fY, fZ int32
	var f0, f1, R, f2, cn, v, w, f3, co, f4, f5, x, f6, f7, cp, cq int32
	var f8, aJ, f9, ga, gb, gc, gd, aK, ge, gf, gg, gh, i, bq, cr, br int32
	var gi, gj, gk, gl, gm, gn, gp, S, gq, gr, cs, f, gs, ct, cu, cv int32
	var gt, gu, y, gv, aL, gw, cw, aM, T, gx, aN, gy, gz, cx, gA, aO int32
	var gB, cy, cz, gC, bs, bt, gD, gE, gF, gG, gH, gI, cA, bu, gJ, gK int32
	var gL, bv, gM, gN, gO, aP, aQ, aR, aS, gP, gQ, gR, gS, gT, gU, aT int32
	var gV, gW, gX, gY, gZ, cB, bw, g0, z, A, n, B, g1, cC, cD, bx int32
	var cE, g2, cF, g3, cG, g4, g5, g6, g7, o, p, q, r, s, g8, g9 int32
	var ha, hb, hc, hd, C, he, hf, hg int32
	U = 0
	cH = m.G1
	if cH == 2 {
		goto l
	}
	g = l0
	V = l1
	c = l2
	by = U
	aU = U
	bz = U
m:
	cS = m.G1
	if cS == 2 {
		goto n
	}
	j = U
o:
	cZ = m.G1
	if cZ == 0 {
		goto p
	}
	X = by
	k = bz
q:
	c1 = m.G1
	bA = 0
	if base.B2i32(c1 == bA)|base.B2i32(j == bA) != 0 {
		goto r
	}
	ag = X
s:
	dM = m.G1
	if dM != 0 {
		goto t
	}
	ah = base.B2i32(ag != -1)
u:
	dN = m.G1
	if dN == 0 {
		goto v
	}
	bP = ah
w:
	bQ = ag
	l = bP
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto y
	}
	a5 = bQ
z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	bY = a5
B:
	em = m.G1
	if em == 0 {
		goto C
	}
	am = bY
	an = l
D:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aw = am
F:
	e8 = m.G1
	if base.B2i32(e8 == 0)&base.B2i32(aw == -1) != 0 {
		bQ = aw
		l = an
		goto x
	}
	d = aw
	bi = an
G:
	e9 = m.G1
	if e9 == 0 {
		goto H
	}
	O = g
I:
	fa = m.G1
	if fa|O == 0 {
		goto J
	}
	ax = bi
K:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
M:
	f1 = m.G1
	if f1 == 0 {
		z = O
		A = c
		n = d
		B = ax
		goto b
	}
	R = ax
N:
	f2 = m.G1
	if f2 == 0 {
		goto O
	}
	v = O
	w = R
P:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	x = c
R:
	f6 = m.G1
	f7 = m.G1
	if f7 != 0 {
		goto S
	}
	if x == -1 {
		cC = v
		cD = x
		bx = d
		cE = w
		goto T
	}
	cp = x & 1
U:
	if cp != 0 {
		goto V
	}
	cq = 1
W:
	if cq != 0 {
		goto X
	}
	bw = w
Y:
	g0 = m.G1
	if g0 == 0 {
		goto Z
	}
aa:
	z = v
	A = x
	n = d
	B = bw
b:
	g1 = m.G1
	if g1 == 0 {
		goto ab
	}
	cC = z
	cD = A
	bx = n
	cE = B
T:
	g2 = m.G1
	if g2 == 0 {
		goto ac
	}
ad:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(j == 6) != 0 {
		goto ae
	}
af:
	g7 = m.G1
	if g7 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = cM
	V = cR
	c = cN
	by = cO
	aU = cP
	bz = cQ
	goto m
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = s
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	m.StepsLeft = b
	return 0
n:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	j = cY
	goto o
p:
	c0 = m.G0
	W = c0 - 48
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = c
	X = W + 32
	k = W
	goto q
r:
	aV = 0
	c2 = m.G1
	if c2 == 2 {
		goto ah
	}
	E = g
	aW = V
	bB = X
	bC = aV
	Y = aV
ai:
	dc = m.G1
	if dc == 2 {
		goto aj
	}
	Z = aV
ak:
	dj = m.G1
	if dj == 0 {
		goto al
	}
	F = bB
	aa = bC
am:
	dl = m.G1
	if dl == 0 {
		goto an
	}
	G = aa
ao:
	dm = m.G1
	bE = 0
	if base.B2i32(dm == bE)|base.B2i32(Z == bE) != 0 {
		goto ap
	}
	aX = E
aq:
	dp = m.G1
	if dp == 0 {
		ae = aX
		bJ = G
		bK = Y
		goto ar
	}
	ab = aX
	bG = G
as:
	dq = m.G1
	if dq == 0 {
		goto at
	}
	ac = bG
	ad = Y
au:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(Z == 1) != 0 {
		goto av
	}
	bI = ab
aw:
	ae = bI
	bJ = ac
	bK = ad
ar:
	dv = m.G1
	if dv == 0 {
		goto ax
	}
	aY = bJ
	aZ = bK
ay:
	dw = m.G1
	if dw == 0 {
		goto az
	}
	af = aY
aA:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(Z == 2) != 0 {
		goto aB
	}
	bM = af
aC:
	bN = bM
aD:
	dB = m.G1
	if dB == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dL = m.G1
	if dL == 1 {
		o = g
		p = c
		q = X
		r = aU
		s = 0
		goto a
	}
	ag = bO
	goto s
ah:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 20
	c6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	da = *(*int32)(unsafe.Add(a, uint32(D)+16))
	db = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = c7
	aW = db
	bB = c8
	bC = c9
	Y = da
	goto ai
e:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = a3
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a2
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	bO = 0
	goto g
aj:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	Z = di
	goto ak
al:
	dk = m.G0
	bD = dk - 16
	m.G0 = bD
	F = bD
	aa = 0
	goto am
an:
	if aa != 0 {
		ab = E
		bG = aa
		goto as
	}
	G = F + 12
	goto ao
ap:
	bF = 1
	m.StepsLeft = b - 1
	dn = Fn5921(m, E, G, 17882164, 17882168, bF)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == bF {
		a0 = E
		a1 = G
		a2 = Y
		a3 = 0
		goto e
	}
	aX = dn
	goto aq
at:
	dr = *(*int32)(unsafe.Add(a, _consts[43]))
	ac = F + 12
	ad = dr
	goto au
av:
	m.StepsLeft = b - 1
	dt = Fn5936(m, ab, ac, 17882164, ad)
	a = m.M
	b = m.StepsLeft
	bH = 1
	du = m.G1
	if du == bH {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = bH
		goto e
	}
	bI = dt
	goto aw
ax:
	bL = -1
	aY = bL
	aZ = base.B2i32(ae != bL)
	goto ay
az:
	if aZ != 0 {
		dx = *(*int32)(unsafe.Add(a, _consts[45]))
		af = dx
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 44
	bN = aY
	goto aD
aB:
	m.StepsLeft = b - 1
	dz = Fn5915(m, ae, af, aW)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		a0 = ae
		a1 = af
		a2 = aZ
		a3 = 2
		goto e
	}
	bM = dz
	goto aC
aE:
	m.G0 = F + 16
	bO = bN
	goto g
t:
	ah = aU
	goto u
v:
	if ah != 0 {
		d = ag
		bi = ah
		goto G
	}
	bP = 0
	goto w
y:
	a4 = -1
	dP = *(*int32)(unsafe.Add(a, _consts[44]))
	if dP != 6 {
		z = g
		A = c
		n = a4
		B = l
		goto b
	}
	if 9999 < uint32(l) {
		z = g
		A = c
		n = a4
		B = l
		goto b
	}
	a5 = a4
	goto z
A:
	ai = 0
	dR = m.G1
	if dR == 2 {
		goto aF
	}
	a7 = ai
	bR = ai
	aj = ai
aG:
	dZ = m.G1
	if dZ == 2 {
		goto aH
	}
	bS = ai
aI:
	d6 = m.G1
	if d6 == 0 {
		goto aJ
	}
	al = bR
aK:
	d8 = m.G1
	bT = 0
	if base.B2i32(d8 == bT)|base.B2i32(bS == bT) != 0 {
		goto aL
	}
	bU = a7
aM:
	eb = m.G1
	if eb == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = 1
	el = m.G1
	if el == bX {
		o = g
		p = c
		q = a5
		r = l
		s = bX
		goto a
	}
	bY = bW
	goto B
aF:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(a6)))
	dX = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	a7 = dY
	bR = dX
	aj = dW
	goto aG
aO:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aj
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a7
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	bW = 0
	goto h
aH:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bS = d5
	goto aI
aJ:
	d7 = m.G0
	ak = d7 - 16
	m.G0 = ak
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = base.I64_extend_i32_u(aj)
	al = ak
	goto aK
aL:
	m.StepsLeft = b - 1
	d9 = Fn5896(m, al)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto aO
	}
	bU = d9
	goto aM
aN:
	m.G0 = al + 16
	if bU != 0 {
		goto aP
	}
	bV = 0
aQ:
	bW = bV
	goto h
aP:
	bV = aj
	goto aQ
C:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	am = k + 16
	an = l + 1
	goto D
E:
	a9 = 0
	eo = m.G1
	if eo == 2 {
		goto aR
	}
	J = g
	ba = V
	bZ = am
	b0 = a9
	ao = a9
aS:
	ey = m.G1
	if ey == 2 {
		goto aT
	}
	ap = a9
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
	K = bZ
	aq = b0
aW:
	eH = m.G1
	if eH == 0 {
		goto aX
	}
	L = aq
aY:
	eI = m.G1
	b2 = 0
	if base.B2i32(eI == b2)|base.B2i32(ap == b2) != 0 {
		goto aZ
	}
	bb = J
a0:
	eL = m.G1
	if eL == 0 {
		au = bb
		b7 = L
		b8 = ao
		goto a1
	}
	ar = bb
	b4 = L
a2:
	eM = m.G1
	if eM == 0 {
		goto a3
	}
	as = b4
	at = ao
a4:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(ap == 1) != 0 {
		goto a5
	}
	b6 = ar
a6:
	au = b6
	b7 = as
	b8 = at
a1:
	eR = m.G1
	if eR == 0 {
		goto a7
	}
	bc = b7
	bd = b8
a8:
	eS = m.G1
	if eS == 0 {
		goto a9
	}
	av = bc
ba:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(ap == 2) != 0 {
		goto bb
	}
	ca = av
bc:
	cb = ca
bd:
	eX = m.G1
	if eX == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e7 = m.G1
	if e7 == 1 {
		o = g
		p = c
		q = am
		r = an
		s = 2
		goto a
	}
	aw = cc
	goto F
aR:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 20
	es = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(I)))
	eu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = et
	ba = ex
	bZ = eu
	b0 = ev
	ao = ew
	goto aS
f:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bh
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bg
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 20
	cc = 0
	goto i
aT:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ap = eE
	goto aU
aV:
	eG = m.G0
	b1 = eG - 16
	m.G0 = b1
	K = b1
	aq = 0
	goto aW
aX:
	if aq != 0 {
		ar = J
		b4 = aq
		goto a2
	}
	L = K + 12
	goto aY
aZ:
	b3 = 1
	m.StepsLeft = b - 1
	eJ = Fn5921(m, J, L, 17882164, 17882168, b3)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == b3 {
		be = J
		bf = L
		bg = ao
		bh = 0
		goto f
	}
	bb = eJ
	goto a0
a3:
	eN = *(*int32)(unsafe.Add(a, _consts[43]))
	as = K + 12
	at = eN
	goto a4
a5:
	m.StepsLeft = b - 1
	eP = Fn5936(m, ar, as, 17882164, at)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eQ = m.G1
	if eQ == b5 {
		be = ar
		bf = as
		bg = at
		bh = b5
		goto f
	}
	b6 = eP
	goto a6
a7:
	b9 = -1
	bc = b9
	bd = base.B2i32(au != b9)
	goto a8
a9:
	if bd != 0 {
		eT = *(*int32)(unsafe.Add(a, _consts[45]))
		av = eT
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 44
	cb = bc
	goto bd
bb:
	m.StepsLeft = b - 1
	eV = Fn5915(m, au, av, ba)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		be = au
		bf = av
		bg = bd
		bh = 2
		goto f
	}
	ca = eV
	goto bc
be:
	m.G0 = K + 16
	cc = cb
	goto i
H:
	if d < 0 {
		z = g
		A = c
		n = d
		B = bi
		goto b
	}
	O = base.B2i32(uint32(d) < 3)
	goto I
J:
	bj = *(*int32)(unsafe.Add(a, _consts[47]))
	if bj != 0 {
		R = bj
		goto N
	}
	ax = bj
	goto K
L:
	ay = 0
	fc = m.G1
	if fc == 2 {
		goto bf
	}
	h = d
	bk = ay
	cd = ay
	bl = ay
bg:
	fl = m.G1
	if fl == 2 {
		goto bh
	}
	P = ay
bi:
	fs = m.G1
	if fs == 0 {
		goto bj
	}
	e = cd
bk:
	fu = m.G1
	cf = 0
	if base.B2i32(fu == cf)|base.B2i32(P == cf) != 0 {
		goto bl
	}
	u = bk
bm:
	fx = m.G1
	if fx != 0 {
		goto bn
	}
	aA = base.B2i32(u == -1)
bo:
	fy = m.G1
	if fy == 0 {
		goto bp
	}
	aB = u
	Q = aA
bq:
	fz = m.G1
	if fz == 0 {
		goto br
	}
	aC = aB
bs:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(P == 1) != 0 {
		goto bt
	}
	aD = aC
bu:
	fD = m.G1
	if aD != 0 {
		goto bv
	}
	ck = 1
bw:
	if ck == 0 {
		cm = aD
		bo = Q
		goto bx
	}
	cl = aD
by:
	fE = m.G1
	if fE == 0 {
		goto bz
	}
	bm = cl
	bn = Q
bA:
	fF = m.G1
	if fF == 0 {
		goto bB
	}
bC:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(P == 2) != 0 {
		goto bD
	}
bE:
	fK = m.G1
	if fK == 0 {
		goto bF
	}
	cm = bm
	bo = bn
bx:
	fL = m.G1
	if fL == 0 {
		goto bG
	}
	bp = h
bH:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(P == 3) != 0 {
		goto bI
	}
bJ:
	fQ = m.G1
	if fQ == 0 {
		goto bK
	}
j:
	f0 = m.G1
	if f0 == 1 {
		o = O
		p = c
		q = d
		r = ax
		s = 3
		goto a
	}
	goto M
bf:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(az)))
	fi = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(az)+4))
	h = fh
	bk = fk
	cd = fi
	bl = fj
	goto bg
c:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = aH
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = aG
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	goto j
bh:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	P = fr
	goto bi
bj:
	ft = m.G0
	ce = ft - 48
	m.G0 = ce
	e = ce
	goto bk
bl:
	cg = 1
	ch = 0
	m.StepsLeft = b - 1
	fv = Fn5888(m, h, cg, ch)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == cg {
		aE = h
		aF = bk
		aG = bl
		aH = ch
		goto c
	}
	u = fv
	goto bm
bn:
	aA = bl
	goto bo
bp:
	if aA != 0 {
		bm = u
		bn = aA
		goto bA
	}
	ci = u&-2 | base.B2i32(2 < h)
	aB = base.B2i32(ci == u)
	Q = ci
	goto bq
br:
	if aB != 0 {
		cl = aB
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Q
	aC = e + 32
	goto bs
bt:
	m.StepsLeft = b - 1
	fB = Fn5888(m, h, 2, aC)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fC = m.G1
	if fC == cj {
		aE = h
		aF = aC
		aG = Q
		aH = cj
		goto c
	}
	aD = fB
	goto bu
bv:
	ck = fD
	goto bw
bz:
	m.G0 = e + 48
	goto j
bB:
	fG = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	fH = Fn5940(m, fG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1035(m, 16803669, e)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		aE = h
		aF = bm
		aG = bn
		aH = 2
		goto c
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	fM = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	fN = Fn5940(m, fM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fN
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	bp = e + 16
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1035(m, 16803609, bp)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aE = bp
		aF = cm
		aG = bo
		aH = 3
		goto c
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cn = base.B2i32(0 < R)
	if 0 < R {
		z = cn
		A = c
		n = d
		B = R
		goto b
	}
	v = cn
	w = 1
	goto P
Q:
	co = 1
	m.StepsLeft = b - 1
	f4 = Fn5888(m, d, co, 0)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == co {
		o = v
		p = c
		q = d
		r = w
		s = 4
		goto a
	}
	x = f4
	goto R
S:
	cp = v
	goto U
V:
	cq = f6
	goto W
X:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(j == 5) != 0 {
		goto bL
	}
bM:
	gZ = m.G1
	if gZ != 0 {
		goto bN
	}
	cB = 0
bO:
	bw = cB
	goto Y
bL:
	aJ = 0
	f9 = m.G1
	if f9 == 2 {
		goto bP
	}
	i = d
	bq = aJ
	cr = aJ
	br = aJ
bQ:
	gi = m.G1
	if gi == 2 {
		goto bR
	}
	S = aJ
bS:
	gq = m.G1
	if gq == 0 {
		goto bT
	}
	f = cr
bU:
	gs = m.G1
	ct = 0
	if base.B2i32(gs == ct)|base.B2i32(S == ct) != 0 {
		goto bV
	}
	y = bq
bW:
	gv = m.G1
	if gv != 0 {
		goto bX
	}
	aL = base.B2i32(y == -1)
bY:
	gw = m.G1
	if gw == 0 {
		goto bZ
	}
	aM = y
	T = aL
b0:
	gx = m.G1
	if gx == 0 {
		goto b1
	}
	aN = aM
b2:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(S == 1) != 0 {
		goto b3
	}
	aO = aN
b4:
	gB = m.G1
	if aO != 0 {
		goto b5
	}
	cy = 1
b6:
	if cy == 0 {
		cA = aO
		bu = T
		goto b7
	}
	cz = aO
b8:
	gC = m.G1
	if gC == 0 {
		goto b9
	}
	bs = cz
	bt = T
ca:
	gD = m.G1
	if gD == 0 {
		goto cb
	}
cc:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(S == 2) != 0 {
		goto cd
	}
ce:
	gI = m.G1
	if gI == 0 {
		goto cf
	}
	cA = bs
	bu = bt
b7:
	gJ = m.G1
	if gJ == 0 {
		goto cg
	}
	bv = i
ch:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(S == 3) != 0 {
		goto ci
	}
cj:
	gO = m.G1
	if gO == 0 {
		goto ck
	}
k:
	gY = m.G1
	if gY == 1 {
		o = v
		p = x
		q = d
		r = w
		s = 5
		goto a
	}
	goto bM
bP:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 16
	gd = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(aK)))
	gf = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	i = ge
	bq = gh
	cr = gf
	br = gg
	goto bQ
d:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aS
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aP
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aR
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 16
	goto k
bR:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	S = gp
	goto bS
bT:
	gr = m.G0
	cs = gr - 48
	m.G0 = cs
	f = cs
	goto bU
bV:
	cu = 1
	cv = 0
	m.StepsLeft = b - 1
	gt = Fn5888(m, i, cu, cv)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cu {
		aP = i
		aQ = bq
		aR = br
		aS = cv
		goto d
	}
	y = gt
	goto bW
bX:
	aL = br
	goto bY
bZ:
	if aL != 0 {
		bs = y
		bt = aL
		goto ca
	}
	cw = y&-2 | base.B2i32(2 < i)
	aM = base.B2i32(cw == y)
	T = cw
	goto b0
b1:
	if aM != 0 {
		cz = aM
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = T
	aN = f + 32
	goto b2
b3:
	m.StepsLeft = b - 1
	gz = Fn5888(m, i, 2, aN)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gA = m.G1
	if gA == cx {
		aP = i
		aQ = aN
		aR = T
		aS = cx
		goto d
	}
	aO = gz
	goto b4
b5:
	cy = gB
	goto b6
b9:
	m.G0 = f + 48
	goto k
cb:
	gE = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	gF = Fn5940(m, gE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gF
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn1035(m, 16803669, f)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		aP = i
		aQ = bs
		aR = bt
		aS = 2
		goto d
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	gK = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	gL = Fn5940(m, gK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = gL
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	bv = f + 16
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn1035(m, 16803609, bv)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		aP = bv
		aQ = cA
		aR = bu
		aS = 3
		goto d
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	cB = w
	goto bO
Z:
	*(*int32)(unsafe.Add(a, _consts[47])) = bw
	goto aa
ab:
	m.G0 = k + 48
	m.StepsLeft = b
	return n
ac:
	cF = *(*int32)(unsafe.Add(a, _consts[44]))
	g3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if g3 != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 17882212
cl:
	if uint32(cF) <= 76 {
		goto cm
	}
	cG = 0
cn:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[49]))))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g4 + 17809408
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	goto ad
cm:
	cG = cF
	goto cn
ae:
	m.StepsLeft = b - 1
	Fn1035(m, 16803725, k)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		o = cC
		p = cD
		q = bx
		r = cE
		s = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1905(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, b9, ca, cb, cc, cd, u, ce, cf, cg, ch, ci, cj, ck, c, aU int32
	var ag, aV, H, I, J, cl, cm, cn, co, cp, cq, cr, e, cs, ct, aW int32
	var cu, K, d, cv, cw, cx, aX, ah, L, N, cy, aY, aZ, cz, cA, ai int32
	var cB, a0, a1, cC, cD, O, aj, cE, s, f, g, a2, a3, cF, cG, cH int32
	var P, A, cI, cJ, a4, cK, Q, cL, cM, cN, R, h, cO, cP, cQ, S int32
	var cR, cS, a5, a6, T, cT, U, cU, cV, cW, cX, cY, cZ, c0, a7, c1 int32
	var c2, c3, c4, c5, c6, c7, a8, c8, a9, ba, bb, bc, c9, bd, be, V int32
	var W, da, db, dc, bf, dd, de, bg, df, dg, bh, bi, dh, di, dj, dk int32
	var dl, dm, dn, bj, do, dp, dq, dr, ds, dt, du, dv, X, dw, dx, dy int32
	var B, bk, dz, dA, bl, ak, w, dB, Y, dC, dD, dE, dF, dG, C, dH int32
	var dI, dJ, dK, dL, al, Z, bm, am, bn, dM, dN, dO, dP, dQ, dR, dS int32
	var an, dT, bo, ao, ap, aq, dU, bp, dV, dW, x, dX, bq, dY, dZ, br int32
	var ar, d0, bs, d1, d2, bt, bu, bv, d3, d4, d5, d6, d7, d8, D, d9 int32
	var ea, eb, bw, ec, y, ed, bx, E, F, ee, by, ef, as, eg, eh, ei int32
	var ej, ek, at, el, em, en, au, r, bz, eo, ep, eq, er, es, et, eu int32
	var av, ev, ew, aw, bA, aa, ex, ey, ez, bB, eA, eB, ax, eC, ab, eD int32
	var eE, bC, eF, bD, eG, bE, bF, eH, eI, eJ, eK, eL, eM, ay, eN, eO int32
	var eP, bG, eQ, bH, az, eR, eS, eT, eU, eV, eW, aA, eX, eY, eZ, ac int32
	var aB, aC, e0, e1, e2, e3, e4, e5, e6, aD, e7, bI, e8, e9, aE, fa int32
	var bJ, fb, fc, bK, bL, fd, fe, ff, fg, fh, fi, aF, fj, fk, fl, fm int32
	var fn, z, G, aG, aH, aI, fo, fp, aJ, bM, bN, bO, bP, bQ, bR, bS int32
	var aK, aL, bT, bU, bV, fq, aM, aN, aO, aP, aQ, aR, aS, fr, ad, fs int32
	var ft, fu, fv, fw, fx, fy, bW, fz, fA, fB, fC, fD, fE, fF, bX, fG int32
	var bY, bZ, b0, b1, fH, b2, b3, ae, af, fI, fJ, fK, b4, fL, fM, b5 int32
	var fN, fO, b6, b7, fP, fQ, fR, fS, fT, fU, fV, b8, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, aT, f4, f5, f6, i, j, k, l, n, o, p, q int32
	var f7, f8, f9, ga, gb, gc, v, gd, ge, gf int32
	_, _ = dh, fP
	t = 0
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	c = l0
	aU = t
	ag = t
	aV = t
	H = t
	I = t
	J = t
k:
	cl = m.G1
	if cl == 2 {
		goto l
	}
	e = t
m:
	cs = m.G1
	if cs == 0 {
		goto n
	}
	K = aU
	d = aV
o:
	cv = m.G1
	if cv == 0 {
		goto p
	}
	L = K
	N = ag
q:
	cy = m.G1
	aY = 0
	if base.B2i32(cy == aY)|base.B2i32(e == aY) != 0 {
		goto r
	}
	ai = L
s:
	cB = m.G1
	if cB == 0 {
		goto t
	}
u:
	a0 = ai
	a1 = N
v:
	cC = m.G1
	if cC == 0 {
		goto w
	}
	O = a0
	aj = a1
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	s = aj
	f = I
	g = J
z:
	a2 = O
	a3 = H
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto B
	}
	P = a2
	A = a3
C:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	Q = P
E:
	cL = m.G1
	if cL == 0 {
		goto F
	}
	R = Q
	h = A
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	S = R
I:
	cR = m.G1
	if cR == 0 {
		goto J
	}
	T = S
K:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	X = c
O:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	dy = m.G1
	if dy == 0 {
		goto R
	}
	B = X
	bk = T
S:
	dz = m.G1
	if dz == 0 {
		goto T
	}
	ak = bk
	w = s
U:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	y = ak
W:
	ed = m.G1
	if ed == 0 {
		goto X
	}
	E = B
	F = d
Y:
	ee = m.G1
	if F != 0 {
		goto Z
	}
	by = 1
aa:
	if by != 0 {
		goto ab
	}
	az = E
ac:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	fn = m.G1
	if fn == 0 {
		goto af
	}
	z = az
	G = y
	aG = w
	aH = F
	aI = h
ag:
	fo = m.G1
	if fo == 0 {
		goto ah
	}
	bO = z
	bP = G
	bQ = aG
ai:
	bR = bO
	bS = bP
	aK = bQ
	aL = aH
	bT = aI
	bU = f
	bV = g
aj:
	fq = m.G1
	if fq == 0 {
		goto ak
	}
	aM = bR
	aN = bS
	aO = aK
	aP = aL
	aQ = bT
	aR = bU
	aS = bV
al:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
an:
	f2 = m.G1
	if f2 == 0 {
		goto ao
	}
	aT = aM
ap:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
ar:
	f6 = m.G1
	if f6 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 28
	cd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = ce
	aU = ck
	ag = cf
	aV = cg
	H = ch
	I = ci
	J = cj
	goto k
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = q
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 28
	m.StepsLeft = b
	return 0
l:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	e = cr
	goto m
n:
	ct = m.G0
	aW = ct - 16
	m.G0 = aW
	cu = *(*int32)(unsafe.Add(a, uint32(c+48)))
	K = cu
	d = aW
	goto o
p:
	if K != 0 {
		a0 = K
		a1 = ag
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if cw == 0 {
		goto at
	}
	ah = 131072
au:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = ah
	L = ah
	N = c + 48
	goto q
at:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	if cx&16 != 0 {
		goto av
	}
	aX = 8192
aw:
	ah = aX
	goto au
av:
	aX = 131072
	goto aw
r:
	aZ = 1
	m.StepsLeft = b - 1
	cz = Fn1544(m, L, aZ)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aZ {
		i = c
		j = L
		k = N
		l = d
		n = H
		o = I
		p = J
		q = 0
		goto a
	}
	ai = cz
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(N))) = ai
	goto u
w:
	cD = *(*int32)(unsafe.Add(a, uint32(c+56)))
	O = cD
	aj = 0
	goto x
y:
	if O != 0 {
		bR = c
		bS = O
		aK = aj
		aL = d
		bT = H
		bU = I
		bV = J
		goto aj
	}
	s = c + 60
	f = c + 48
	g = c + 8
	goto z
B:
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	P = cH
	A = cG
	goto C
D:
	m.StepsLeft = b - 1
	cJ = Fn1906(m, c, P, A)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cK = m.G1
	if cK == a4 {
		i = c
		j = P
		k = s
		l = d
		n = A
		o = f
		p = g
		q = a4
		goto a
	}
	Q = cJ
	goto E
F:
	if 0 <= Q {
		z = c
		G = Q
		aG = s
		aH = d
		aI = A
		goto ag
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = *(*int32)(unsafe.Add(a, _consts[44]))
	R = cN
	h = cM
	goto G
H:
	m.StepsLeft = b - 1
	cP = Fn1897(m, R, h)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = c
		j = R
		k = s
		l = d
		n = h
		o = f
		p = g
		q = 2
		goto a
	}
	S = cP
	goto I
J:
	cS = base.B2i32(S == 0)
	if S == 0 {
		B = c
		bk = cS
		goto S
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = base.B2i32(0 <= a5)
	if 0 <= a5 {
		a2 = a6
		a3 = h
		goto A
	}
	T = a6
	goto K
L:
	U = 0
	cU = m.G1
	if cU == 2 {
		goto ax
	}
	a7 = U
ay:
	c1 = m.G1
	if c1 == 2 {
		goto az
	}
	a8 = U
aA:
	c8 = m.G1
	if c8 == 0 {
		goto aB
	}
	be = U
	V = a7
	W = U
aC:
	da = m.G1
	if da == 0 {
		goto aD
	}
aE:
	dg = m.G1
	bh = 0
	if base.B2i32(dg == bh)|base.B2i32(a8 == bh) != 0 {
		goto aF
	}
b:
	dt = m.G1
	if dt == 1 {
		i = c
		j = T
		k = s
		l = d
		n = h
		o = f
		p = g
		q = 3
		goto a
	}
	goto M
ax:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a7 = c0
	goto ay
aG:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bj
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = V
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bj
	goto b
az:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a8 = c7
	goto aA
aB:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+72)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc&8192 != 0 {
		goto aH
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	bd = c9
aI:
	be = bd
	V = ba
	W = a9
	goto aC
aH:
	bd = int32(uint32(bc)>>15) & 127
	goto aI
aD:
	if be == 0 {
		goto aJ
	}
	bf = V + 52
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	de = dd & 191
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(de)
	bg = W + 16
	df = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = df | 2
aK:
	goto aE
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(W+16)))
	dc = *(*int32)(unsafe.Add(a, uint32(W+20)))
	if db&(dc^-1) != 0 {
		goto aK
	}
	goto b
aF:
	bi = 1
	m.StepsLeft = b - 1
	dh = Fn4380(m, V, bi)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == bi {
		goto aG
	}
	goto b
N:
	dv = *(*int32)(unsafe.Add(a, _consts[50]))
	X = dv
	goto O
P:
	m.StepsLeft = b - 1
	Fn1016(m, X, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = X
		j = T
		k = s
		l = d
		n = h
		o = f
		p = g
		q = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dA = *(*int32)(unsafe.Add(a, _consts[44]))
	bl = *(*int32)(unsafe.Add(a, uint32(B+8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	ak = bl
	w = dA
	goto U
V:
	Y = 0
	dC = m.G1
	if dC == 2 {
		goto aL
	}
	al = 16915747
	Z = d
	bm = Y
	am = Y
	bn = Y
aM:
	dM = m.G1
	if dM == 2 {
		goto aN
	}
	an = Y
aO:
	dT = m.G1
	if dT == 0 {
		goto aP
	}
	ap = bm
	aq = bn
aQ:
	dU = m.G1
	bp = 0
	if base.B2i32(dU == bp)|base.B2i32(an == bp) != 0 {
		goto aR
	}
	x = ap
aS:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
	ar = am
aU:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(an == 1) != 0 {
		goto aV
	}
aW:
	d2 = m.G1
	if d2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ec = m.G1
	if ec == 1 {
		i = B
		j = ak
		k = w
		l = d
		n = h
		o = f
		p = g
		q = 5
		goto a
	}
	y = bw
	goto W
aL:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 20
	dG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	dI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	al = dH
	Z = dL
	bm = dI
	am = dJ
	bn = dK
	goto aM
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bv
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aq
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	bw = 0
	goto d
aN:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	an = dS
	goto aO
aP:
	bo = m.G0
	ao = bo - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = Z
	ap = bo
	aq = ao
	goto aQ
aR:
	m.StepsLeft = b - 1
	dV = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bt = ap
		bu = am
		bv = 0
		goto e
	}
	x = dV
	goto aS
aT:
	bq = x + 12
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if dY&32 != 0 {
		goto aY
	}
	br = bq
aZ:
	ar = br
	goto aU
aY:
	dZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = dZ
	goto aZ
aV:
	m.StepsLeft = b - 1
	Fn3923(m, x, ar, al, Z)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d1 = m.G1
	if d1 == bs {
		bt = x
		bu = ar
		bv = bs
		goto e
	}
	goto aW
aX:
	m.G0 = aq + 16
	bw = x
	goto d
X:
	bx = *(*int32)(unsafe.Add(a, uint32(B+24)))
	E = bx
	F = base.B2i32(bx == 2)
	goto Y
Z:
	by = ee
	goto aa
ab:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 6) != 0 {
		goto a0
	}
	bH = E
a1:
	az = bH
	goto ac
a0:
	as = 0
	eg = m.G1
	if eg == 2 {
		goto a2
	}
	au = y
	r = E
	bz = as
a3:
	eo = m.G1
	if eo == 2 {
		goto a4
	}
	av = as
a5:
	ev = m.G1
	if ev == 0 {
		goto a6
	}
	bA = as
	aa = bz
a7:
	ex = m.G1
	if ex == 0 {
		goto a8
	}
a9:
	ez = m.G1
	bB = 0
	if base.B2i32(ez == bB)|base.B2i32(av == bB) != 0 {
		goto ba
	}
	ax = r
bb:
	eC = m.G1
	if eC == 0 {
		goto bc
	}
bd:
	ab = ax
be:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(av == 1) != 0 {
		goto bf
	}
	bD = ab
bg:
	eG = m.G1
	if eG == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		i = E
		j = y
		k = w
		l = F
		n = h
		o = f
		p = g
		q = 6
		goto a
	}
	bH = bG
	goto a1
a2:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(at)))
	em = *(*int32)(unsafe.Add(a, uint32(at)+4))
	en = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = el
	r = em
	bz = en
	goto a3
g:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bF
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aa
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	bG = 0
	goto f
a4:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	av = eu
	goto a5
a6:
	ew = m.G0
	aw = ew - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = r
	bA = base.B2i32(r == 0)
	aa = aw
	goto a7
a8:
	if bA != 0 {
		goto h
	}
	if r&3 != 0 {
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(r)))
	if ey&31 == 5 {
		ab = r
		goto be
	}
h:
	goto a9
ba:
	m.StepsLeft = b - 1
	eA = Fn2845(m, r, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bE = r
		bF = 0
		goto g
	}
	ax = eA
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ax
	goto bd
bf:
	m.StepsLeft = b - 1
	eE = Fn4079(m, au, ab)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eF = m.G1
	if eF == bC {
		bE = ab
		bF = bC
		goto g
	}
	bD = eE
	goto bg
bh:
	m.G0 = aa + 16
	bG = bD
	goto f
ad:
	eS = m.G1
	if eS == 2 {
		goto bi
	}
	ac = 16833233
	aB = w
	aC = y
bj:
	e0 = m.G1
	if e0 == 2 {
		goto bk
	}
	aD = 0
bl:
	e7 = m.G1
	bI = 0
	if base.B2i32(e7 == bI)|base.B2i32(aD == bI) != 0 {
		goto bm
	}
	aE = ac
bn:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aD == 1) != 0 {
		goto bo
	}
bp:
	fc = m.G1
	if fc == 0 {
		goto bq
	}
br:
	fm = m.G1
	if fm == 1 {
		i = az
		j = y
		k = w
		l = F
		n = h
		o = f
		p = g
		q = 7
		goto a
	}
	goto ae
bi:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aA)))
	eY = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ac = eX
	aB = eY
	aC = eZ
	goto bj
i:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bL
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bK
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto br
bk:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aD = e6
	goto bl
bm:
	m.StepsLeft = b - 1
	e8 = Fn1115(m, ac, aB, aC)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		bK = ac
		bL = 0
		goto i
	}
	aE = e8
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1138(m, aE)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	fb = m.G1
	if fb == bJ {
		bK = aE
		bL = bJ
		goto i
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if G == 0 {
		goto bs
	}
	fp = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if fp < 0 {
		aM = z
		aN = G
		aO = aG
		aP = aH
		aQ = aI
		aR = f
		aS = g
		goto al
	}
	aJ = G
	bM = 0
bt:
	*(*int32)(unsafe.Add(a, uint32(z+56))) = aJ
	bN = z + 52
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = bN
	bP = aJ
	bQ = bM
	goto ai
bs:
	aJ = 0
	bM = -1
	goto bt
ak:
	m.G0 = aL + 16
	m.StepsLeft = b
	return aK
am:
	ad = 0
	fs = m.G1
	if fs == 2 {
		goto bu
	}
	bW = ad
bv:
	fz = m.G1
	if fz == 2 {
		goto bw
	}
	bX = ad
bx:
	fG = m.G1
	if fG == 0 {
		goto by
	}
	b3 = ad
	ae = bW
	af = ad
bz:
	fI = m.G1
	if fI == 0 {
		goto bA
	}
bB:
	fO = m.G1
	b6 = 0
	if base.B2i32(fO == b6)|base.B2i32(bX == b6) != 0 {
		goto bC
	}
c:
	f1 = m.G1
	if f1 == 1 {
		i = aM
		j = aN
		k = aO
		l = aP
		n = aQ
		o = aR
		p = aS
		q = 8
		goto a
	}
	goto an
bu:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bW = fy
	goto bv
bD:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	b8 = 4
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + b8
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = ae
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + b8
	goto c
bw:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	bX = fF
	goto bx
by:
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+72)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b1&8192 != 0 {
		goto bE
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	b2 = fH
bF:
	b3 = b2
	ae = bZ
	af = bY
	goto bz
bE:
	b2 = int32(uint32(b1)>>15) & 127
	goto bF
bA:
	if b3 == 0 {
		goto bG
	}
	b4 = ae + 52
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	fM = fL & 191
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(fM)
	b5 = af + 16
	fN = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = fN | 2
bH:
	goto bB
bG:
	fJ = *(*int32)(unsafe.Add(a, uint32(af+16)))
	fK = *(*int32)(unsafe.Add(a, uint32(af+20)))
	if fJ&(fK^-1) != 0 {
		goto bH
	}
	goto c
bC:
	b7 = 1
	m.StepsLeft = b - 1
	fP = Fn4380(m, ae, b7)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == b7 {
		goto bD
	}
	goto c
ao:
	f3 = *(*int32)(unsafe.Add(a, _consts[50]))
	aT = f3
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1016(m, aT, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		i = aT
		j = aN
		k = aO
		l = aP
		n = aQ
		o = aR
		p = aS
		q = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bg, bh, bi, bj, bk, q, bl, bm, bn, bo, bp, n, C, D, ay int32
	var az, bq, br, bs, bt, bu, bv, bw, f, bx, by, E, e, ad, bz, aA int32
	var F, bA, bB, bC, bD, bE, ae, bF, bG, bH, r, aB, aC, bI, bJ, bK int32
	var bL, bM, bN, bO, s, bP, bQ, aD, aE, k, aF, t, bR, bS, bT, aG int32
	var bU, bV, af, bW, G, bX, u, bY, bZ, aH, b0, H, b1, aI, b2, I int32
	var b3, b4, b5, aJ, b6, ag, b7, b8, b9, J, K, L, ca, cb, cc, cd int32
	var ce, cf, ah, cg, ch, ci, cj, ck, aK, ai, cl, N, cm, cn, aL, co int32
	var c, cp, cq, aM, aN, aO, aP, cr, O, cs, P, aQ, aj, v, ct, cu int32
	var cv, ak, cw, aR, cx, aS, cy, o, aT, cz, l, aU, cA, Q, R, aV int32
	var w, al, cB, aW, cC, cD, cE, cF, cG, cH, cI, aX, cJ, cK, cL, cM int32
	var cN, cO, cP, aY, cQ, aZ, cR, am, cS, a0, S, a1, cT, cU, cV, cW int32
	var cX, cY, a2, cZ, c0, c1, c2, c3, c4, a3, c5, T, c6, a4, c7, c8 int32
	var d, c9, da, db, U, a5, an, x, dc, dd, de, ao, df, a6, dg, a7 int32
	var dh, p, a8, di, a9, ba, V, W, y, dj, ap, aq, X, dk, dl, dm int32
	var dn, bb, ar, Y, do, Z, dp, dq, dr, z, A, aa, ds, dt, du, dv int32
	var dw, dx, as, dy, dz, dA, ab, at, au, dB, dC, dD, dE, dF, dG, dH int32
	var av, dI, bc, dJ, dK, aw, dL, bd, dM, dN, be, bf, dO, dP, dQ, dR int32
	var dS, dT, ax, dU, dV, dW, dX, dY, g, h, i, j, dZ, d0, d1, d2 int32
	var d3, d4, B, d5, d6, d7 int32
	_, _ = cy, dh
	ac = 0
	bg = m.G1
	if bg == 2 {
		goto j
	}
	n = l0
	C = l1
	D = l2
	ay = ac
	az = ac
k:
	bq = m.G1
	if bq == 2 {
		goto l
	}
	f = ac
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	e = ay
	ad = az
o:
	bz = m.G1
	aA = 0
	if base.B2i32(bz == aA)|base.B2i32(f == aA) != 0 {
		goto p
	}
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
s:
	aK = C
	ai = D
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl != 0 {
		goto u
	}
	N = e + 20
v:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	c = ai
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	aO = N
z:
	aP = aO
A:
	cr = m.G1
	if cr != 0 {
		goto B
	}
	O = base.B2i32(c < 0)
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	aj = n
	v = O
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	ak = aj
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	l = ak
	aU = v
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	w = aU
	al = c
K:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	a3 = al
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 != 0 {
		goto O
	}
	T = e + 20
P:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	d = T
R:
	c9 = m.G1
	if c9 == 0 {
		goto S
	}
f:
	db = m.G1
	if db == 0 {
		goto T
	}
	an = l
	x = w
U:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	ao = an
W:
	df = m.G1
	if df == 0 {
		goto X
	}
	a9 = ao
	ba = x
Y:
	V = a9
	W = ba
	y = d
c:
	dj = m.G1
	if dj == 0 {
		goto Z
	}
	ap = V
	aq = W
	X = y
aa:
	dk = m.G1
	if dk == 0 {
		goto ab
	}
ac:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
ae:
	dn = m.G1
	if dn == 0 {
		goto af
	}
	bb = ap
	ar = aq
	Y = X
ag:
	do = m.G1
	if do == 0 {
		goto ah
	}
	Z = bb
ai:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
ak:
	dr = m.G1
	if dr == 0 {
		goto al
	}
	z = Z
	A = ar
	aa = Y
d:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
an:
	dY = m.G1
	if dY == 0 {
		goto ao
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
	n = bl
	C = bp
	D = bm
	ay = bn
	az = bo
	goto k
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = j
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ad
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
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
	E = by - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	e = E
	ad = E + 20
	goto o
p:
	F = 0
	bA = m.G1
	if bA == 2 {
		goto ap
	}
	r = ad
	aB = F
	aC = F
aq:
	bI = m.G1
	if bI == 2 {
		goto ar
	}
	s = F
as:
	bP = m.G1
	if bP == 0 {
		goto at
	}
	k = aB
	aF = F
	t = aC
au:
	bR = m.G1
	if bR == 0 {
		goto av
	}
aw:
	bT = m.G1
	aG = 0
	if base.B2i32(bT == aG)|base.B2i32(s == aG) != 0 {
		goto ax
	}
	af = k
ay:
	bW = m.G1
	if bW == 0 {
		goto az
	}
aA:
	G = af
aB:
	bX = m.G1
	if bX != 0 {
		goto aC
	}
	u = t + 12
aD:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(s == 1) != 0 {
		goto aE
	}
	H = G
aF:
	b1 = m.G1
	if b1 == 0 {
		goto aG
	}
	I = H
aH:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(s == 2) != 0 {
		goto aI
	}
aJ:
	b5 = m.G1
	if b5 == 0 {
		goto aK
	}
	aJ = I
aL:
	b6 = m.G1
	if b6 == 0 {
		goto aM
	}
	ag = aJ
aN:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 3) != 0 {
		goto aO
	}
aP:
	b9 = m.G1
	if b9 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cj = m.G1
	if cj == 1 {
		g = n
		h = C
		i = D
		j = 0
		goto a
	}
	goto q
ap:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	r = bF
	aB = bG
	aC = bH
	goto aq
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = L
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = J
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = t
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto g
ar:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	s = bO
	goto as
at:
	bQ = m.G0
	aD = bQ - 16
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	k = aE
	aF = base.B2i32(aE == 0)
	t = aD
	goto au
av:
	if aF != 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS&31 == 5 {
		G = k
		goto aB
	}
h:
	goto aw
ax:
	m.StepsLeft = b - 1
	bU = Fn2845(m, k, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		J = r
		K = k
		L = 0
		goto b
	}
	af = bU
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	goto aA
aC:
	u = r
	goto aD
aE:
	m.StepsLeft = b - 1
	bZ = Fn4059(m, G, u)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b0 = m.G1
	if b0 == aH {
		J = u
		K = G
		L = aH
		goto b
	}
	H = bZ
	goto aF
aG:
	if H != 0 {
		aJ = H
		goto aL
	}
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if b2 != 0 {
		ag = aI
		goto aN
	}
	I = aI
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1016(m, I, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		J = u
		K = I
		L = 2
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.G0 = t + 16
	goto g
aO:
	m.StepsLeft = b - 1
	Fn1016(m, ag, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		J = u
		K = ag
		L = 3
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	goto s
u:
	N = aK
	goto v
w:
	m.StepsLeft = b - 1
	cn = Fn4419(m, 1219, N, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	aL = 1
	co = m.G1
	if co == aL {
		g = n
		h = N
		i = ai
		j = aL
		goto a
	}
	c = cn
	goto x
y:
	cq = base.B2i32(0 <= c)
	if 0 <= c {
		aP = cq
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, _consts[44]))
	aN = base.B2i32(aM == 27)
	if aM == 27 {
		aK = aN
		ai = c
		goto t
	}
	aO = aN
	goto z
B:
	O = aP
	goto C
D:
	if O != 0 {
		l = n
		aU = O
		goto I
	}
	P = *(*int32)(unsafe.Add(a, _consts[51]))
	aQ = base.B2i32(uint32(c) <= uint32(P))
	if uint32(c) <= uint32(P) {
		V = aQ
		W = P
		y = c
		goto c
	}
	aj = aQ
	v = P
	goto E
F:
	m.StepsLeft = b - 1
	cu = Fn5888(m, c, 3, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		g = aj
		h = v
		i = c
		j = 2
		goto a
	}
	ak = cu
	goto G
H:
	if ak == -1 {
		goto aR
	}
aS:
	aS = v
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = 17841772
	o = *(*int32)(unsafe.Add(a, _consts[51]))
	if aS == o {
		goto aU
	}
	aT = o
aV:
	*(*int32)(unsafe.Add(a, _consts[51])) = aT
	cz = base.B2i32(uint32(o) < uint32(c))
	if uint32(o) < uint32(c) {
		aS = o
		goto aT
	}
	V = cz
	W = o
	y = c
	goto c
aR:
	aR = *(*int32)(unsafe.Add(a, _consts[44]))
	cx = base.B2i32(aR == 8)
	if aR == 8 {
		ap = cx
		aq = v
		X = c
		goto aa
	}
	goto aS
aU:
	aT = c
	goto aV
J:
	Q = *(*int32)(unsafe.Add(a, _consts[44]))
	R = Q - 33
	if 15 < uint32(R) {
		z = l
		A = Q
		aa = R
		goto d
	}
	aV = base.B2i32(int32(1)<<(uint(R)%32)&33025 == 0)
	if int32(1)<<(uint(R)%32)&33025 == 0 {
		z = l
		A = Q
		aa = aV
		goto d
	}
	w = Q
	al = aV
	goto K
L:
	aW = 0
	cC = m.G1
	if cC == 2 {
		goto aW
	}
	aX = aW
aX:
	cJ = m.G1
	if cJ == 2 {
		goto aY
	}
	aY = aW
aZ:
	cQ = m.G1
	if cQ == 0 {
		goto a0
	}
	am = aX
a1:
	cS = m.G1
	a0 = 0
	if base.B2i32(cS == a0)|base.B2i32(aY == a0) != 0 {
		goto a2
	}
e:
	c4 = m.G1
	if c4 == 1 {
		g = l
		h = w
		i = al
		j = 3
		goto a
	}
	goto M
aW:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aX = cI
	goto aX
a3:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a1
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + a2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = am
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + a2
	goto e
aY:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aY = cP
	goto aZ
a0:
	aZ = *(*int32)(unsafe.Add(a, _consts[9]))
	if aZ == 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aZ+552)))
	am = cR
	goto a1
a2:
	S = 1
	a1 = 0
	m.StepsLeft = b - 1
	Fn1521(m, am, S, S, S, a1)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == S {
		goto a3
	}
	goto e
O:
	T = a3
	goto P
Q:
	a4 = 4
	m.StepsLeft = b - 1
	c7 = Fn4419(m, 1219, T, -1, 0, a4)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = l
		h = w
		i = T
		j = a4
		goto a
	}
	d = c7
	goto R
S:
	if 0 <= d {
		goto f
	}
	da = *(*int32)(unsafe.Add(a, _consts[44]))
	if da == 27 {
		a3 = d
		goto N
	}
	goto f
T:
	if d < 0 {
		z = l
		A = w
		aa = d
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[51]))
	a5 = base.B2i32(uint32(d) <= uint32(U))
	if uint32(d) <= uint32(U) {
		V = a5
		W = U
		y = d
		goto c
	}
	an = a5
	x = U
	goto U
V:
	m.StepsLeft = b - 1
	dd = Fn5888(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = an
		h = x
		i = d
		j = 5
		goto a
	}
	ao = dd
	goto W
X:
	if ao == -1 {
		goto a4
	}
a5:
	a7 = x
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = 17841772
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	if a7 == p {
		goto a7
	}
	a8 = p
a8:
	*(*int32)(unsafe.Add(a, _consts[51])) = a8
	di = base.B2i32(uint32(p) < uint32(d))
	if uint32(p) < uint32(d) {
		a7 = p
		goto a6
	}
	a9 = di
	ba = p
	goto Y
a4:
	a6 = *(*int32)(unsafe.Add(a, _consts[44]))
	dg = base.B2i32(a6 == 8)
	if a6 == 8 {
		bb = dg
		ar = x
		Y = d
		goto ag
	}
	goto a5
a7:
	a8 = d
	goto a8
Z:
	m.G0 = e + 32
	m.StepsLeft = b
	return y
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1035(m, 16894177, e)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = ap
		h = aq
		i = X
		j = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	Z = e + 16
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1035(m, 16894177, Z)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		g = Z
		h = ar
		i = Y
		j = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dt = m.G1
	if dt == 2 {
		goto a9
	}
	ab = 16821619
	at = A
	au = z
ba:
	dB = m.G1
	if dB == 2 {
		goto bb
	}
	av = 0
bc:
	dI = m.G1
	bc = 0
	if base.B2i32(dI == bc)|base.B2i32(av == bc) != 0 {
		goto bd
	}
	aw = ab
be:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(av == 1) != 0 {
		goto bf
	}
bg:
	dN = m.G1
	if dN == 0 {
		goto bh
	}
bi:
	dX = m.G1
	if dX == 1 {
		g = z
		h = A
		i = aa
		j = 8
		goto a
	}
	goto an
a9:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	dz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ab = dy
	at = dz
	au = dA
	goto ba
i:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bf
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = be
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = au
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	goto bi
bb:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	av = dH
	goto bc
bd:
	m.StepsLeft = b - 1
	dJ = Fn1115(m, ab, at, au)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		be = ab
		bf = 0
		goto i
	}
	aw = dJ
	goto be
bf:
	m.StepsLeft = b - 1
	Fn1138(m, aw)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dM = m.G1
	if dM == bd {
		be = aw
		bf = bd
		goto i
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2001(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ci, cj, ck, cl, cm, A, cn, co, cp, cq, cr, q, a9, r, o int32
	var aq, cs, ct, cu, cv, cw, cx, cy, d, cz, cA, cB, cC, K, cD, cE int32
	var cF, ba, cG, cH, bb, L, cI, bc, cJ, cK, N, cL, B, cM, cN, cO int32
	var cP, cQ, s, cR, cS, cT, cU, cV, cW, O, ar, as, at, au, bd, cX int32
	var cY, cZ, c0, c1, c2, c3, be, c4, c5, av, c6, bf, c7, c8, bg, c9 int32
	var da, db, dc, dd, de, df, t, dg, dh, di, bh, bi, dj, aw, dk, c int32
	var bj, dl, C, dm, D, P, ax, Q, u, v, dn, bk, ay, do, E, dp int32
	var dq, dr, ds, dt, F, du, dv, dw, dx, dy, k, bl, bm, az, aA, dz int32
	var dA, dB, dC, dD, dE, dF, R, dG, bn, S, T, dH, bo, dI, bp, dJ int32
	var dK, l, dL, U, aB, V, W, dM, bq, br, X, Y, dN, bs, dO, dP int32
	var bt, dQ, bu, aC, dR, dS, bv, dT, bw, bx, aD, aE, dU, dV, dW, dX int32
	var by, p, dY, aF, aG, aH, aI, aJ, dZ, d0, d1, d2, d3, d4, G, d5 int32
	var d6, d7, d8, aK, d9, H, bz, bA, e, aL, ea, eb, ec, bB, ed, aM int32
	var Z, ee, aN, aO, aP, aQ, ef, aR, eg, eh, ei, ej, ek, bC, el, em int32
	var bD, bE, en, eo, ep, eq, er, es, et, bF, eu, ev, aa, ew, aS, bG int32
	var ex, ey, aT, aU, I, ez, bH, eA, eB, aV, eC, bI, eD, eE, bJ, ab int32
	var eF, eG, eH, eI, eJ, eK, eL, bK, eM, eN, eO, aW, eP, bL, aX, n int32
	var eQ, bM, bN, bO, bP, aY, eR, eS, eT, ac, eU, eV, bQ, ad, eW, eX int32
	var eY, aZ, eZ, e0, e1, ae, e2, bR, e3, w, x, y, e4, e5, e6, a0 int32
	var a1, a2, e7, e8, af, e9, fa, fb, a3, ag, ah, ai, fc, aj, fd, fe int32
	var ff, fg, fh, fi, fj, bS, fk, fl, fm, fn, fo, fp, fq, bT, fr, bU int32
	var bV, bW, bX, fs, bY, bZ, ak, al, ft, fu, fv, b0, fw, fx, b1, fy int32
	var fz, b2, b3, fA, fB, fC, fD, fE, fF, fG, b4, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, am, fP, fQ, fR, a4, a5, a6, a7, fS, an, fT, fU, fV int32
	var fW, fX, fY, fZ, b5, f0, f1, f2, f3, f4, f5, f6, b6, f7, b7, b8 int32
	var b9, ca, f8, cb, cc, ao, ap, f9, ga, gb, cd, gc, gd, ce, ge, gf int32
	var cf, cg, gg, gh, gi, gj, gk, gl, gm, ch, gn, gp, gq, gr, gs, gt int32
	var gu, gv, a8, gw, gx, gy, f, g, h, i, j, gz, gA, gB, gC, gD int32
	var gE, J, gF, gG, gH int32
	_, _ = fA, gg
	z = 0
	ci = m.G1
	if ci == 2 {
		goto m
	}
	q = l0
	a9 = z
	r = z
	o = z
	aq = z
n:
	cs = m.G1
	if cs == 2 {
		goto o
	}
	d = z
p:
	cz = m.G1
	if cz == 0 {
		goto q
	}
	K = a9
r:
	cD = m.G1
	if cD == 0 {
		goto s
	}
	L = K
t:
	cI = m.G1
	bc = 0
	if base.B2i32(cI == bc)|base.B2i32(d == bc) != 0 {
		goto u
	}
	N = L
v:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	aw = q
x:
	dk = m.G1
	if dk == 0 {
		goto y
	}
	c = aw
	bj = N
z:
	dl = m.G1
	if dl != 0 {
		goto A
	}
	C = base.B2i32(c == 0)
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
	Q = C
	u = r
	v = o
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	ay = Q
F:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
H:
	aK = ay
i:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	e = aK
	aL = u
J:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
L:
	ec = m.G1
	if ec == 0 {
		goto M
	}
	aM = aL
	Z = v
N:
	ee = m.G1
	if ee == 0 {
		goto O
	}
	aP = aM
	aQ = Z
P:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	bL = aQ
R:
	aX = aP
	n = bL
j:
	eQ = m.G1
	if eQ == 0 {
		goto S
	}
	aY = aX
T:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	ac = aY
V:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto W
	}
	bQ = base.B2i32(ac == 2)
X:
	if base.B2i32(eU == 0)&bQ == 0 {
		goto Y
	}
	bR = ac
Z:
	e3 = m.G1
	if e3 == 0 {
		goto aa
	}
	w = e
	x = bR
	y = n
c:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
ac:
	e6 = m.G1
	if e6 == 0 {
		goto ad
	}
	a0 = w
	a1 = x
	a2 = y
ae:
	e7 = m.G1
	if e7 == 0 {
		goto af
	}
	af = c
ag:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(d == 9) != 0 {
		goto ah
	}
ai:
	fb = m.G1
	if fb == 0 {
		goto aj
	}
	a3 = af
	ag = a0
	ah = a1
	ai = a2
ak:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 10) != 0 {
		goto al
	}
am:
	fN = m.G1
	if fN == 0 {
		goto an
	}
	am = a3
ao:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 11) != 0 {
		goto ap
	}
aq:
	fR = m.G1
	if fR == 0 {
		goto ar
	}
	a4 = am
	a5 = ag
	a6 = ah
	a7 = ai
as:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 12) != 0 {
		goto at
	}
au:
	gu = m.G1
	if gu == 0 {
		goto av
	}
	a8 = a4
aw:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(d == 13) != 0 {
		goto ax
	}
ay:
	gy = m.G1
	if gy == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(A)))
	co = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	q = cn
	a9 = co
	r = cr
	o = cp
	aq = cq
	goto n
a:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = j
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aq
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 20
	m.StepsLeft = b
	return 0
o:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	d = cy
	goto p
q:
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	m.StepsLeft = b - 1
	cC = Fn4896(m, cB)
	a = m.M
	b = m.StepsLeft
	K = base.B2i32(cC != 0)
	goto r
s:
	if K != 0 {
		c = q
		bj = K
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+8)))
	m.StepsLeft = b - 1
	ba = Fn4907(m, cF)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto aA
	}
	bb = 0
aB:
	L = bb
	goto t
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+20)))
	bb = cH
	goto aB
u:
	m.StepsLeft = b - 1
	cJ = Fn4347(m, L)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		f = q
		g = L
		h = r
		i = o
		j = 0
		goto a
	}
	N = cJ
	goto v
w:
	B = 0
	cM = m.G1
	if cM == 2 {
		goto aC
	}
	O = q
	ar = N
	as = B
	at = B
	au = B
	bd = B
aD:
	cX = m.G1
	if cX == 2 {
		goto aE
	}
	be = B
aF:
	c4 = m.G1
	if c4 == 0 {
		goto aG
	}
	av = bd
aH:
	c6 = m.G1
	bf = 0
	if base.B2i32(c6 == bf)|base.B2i32(be == bf) != 0 {
		goto aI
	}
	bg = O
aJ:
	c9 = m.G1
	if c9 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = 1
	dj = m.G1
	if dj == bi {
		f = q
		g = N
		h = r
		i = o
		j = bi
		goto a
	}
	aw = bh
	goto x
aC:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 24
	cQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	O = cR
	ar = cS
	as = cT
	at = cU
	au = cV
	bd = cW
	goto aD
aL:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = av
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	bh = 0
	goto k
aE:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	be = c3
	goto aF
aG:
	m.StepsLeft = b - 1
	c5 = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	av = c5
	goto aH
aI:
	m.StepsLeft = b - 1
	c7 = Fn869(m, O, ar, as, at, au, av)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aL
	}
	bg = c7
	goto aJ
aK:
	bh = bg
	goto k
y:
	m.StepsLeft = b
	return aw
A:
	C = bj
	goto B
C:
	if C != 0 {
		w = C
		x = r
		y = o
		goto c
	}
	if c&3 != 0 {
		w = C
		x = r
		y = o
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	P = D & 31
	if P == 27 {
		w = P
		x = D
		y = o
		goto c
	}
	ax = D & 2048
	if ax != 0 {
		w = P
		x = D
		y = ax
		goto c
	}
	Q = base.B2i32(P != 5)
	u = D
	v = ax
	goto D
E:
	if Q != 0 {
		aK = Q
		goto i
	}
	bk = base.B2i32(u&49152 == 0)
	if u&49152 == 0 {
		aK = bk
		goto i
	}
	ay = bk
	goto F
G:
	E = 0
	dp = m.G1
	if dp == 2 {
		goto aM
	}
	k = c
	bl = E
	bm = E
	az = E
	aA = E
aN:
	dz = m.G1
	if dz == 2 {
		goto aO
	}
	R = E
aP:
	dG = m.G1
	if dG == 0 {
		goto aQ
	}
	S = bl
	T = bm
aR:
	dH = m.G1
	if T != 0 {
		goto aS
	}
	bo = 1
aT:
	if bo == 0 {
		p = S
		goto b
	}
	dI = m.G1
	bp = 0
	if base.B2i32(dI == bp)|base.B2i32(R == bp) != 0 {
		goto aU
	}
aV:
	dK = m.G1
	if dK == 0 {
		goto aW
	}
	U = S
	aB = T
	V = az
	W = aA
aX:
	dM = m.G1
	if dM == 0 {
		goto aY
	}
	X = U
	Y = aB
aZ:
	dN = m.G1
	if Y != 0 {
		goto a0
	}
	bs = 1
a1:
	if bs != 0 {
		goto a2
	}
	aC = X
a3:
	dR = m.G1
	if dR == 0 {
		goto a4
	}
	bw = aC
	bx = Y
a5:
	aD = bw
	aE = bx
a6:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(R == 2) != 0 {
		goto a7
	}
a8:
	dW = m.G1
	if dW == 0 {
		goto a9
	}
	by = aD
ba:
	p = by
b:
	dY = m.G1
	if dY == 0 {
		goto bb
	}
l:
	d8 = m.G1
	if d8 == 1 {
		f = c
		g = ay
		h = u
		i = v
		j = 2
		goto a
	}
	goto H
aM:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = du
	bl = dy
	bm = dv
	az = dx
	aA = dw
	goto aN
d:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aJ
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aH
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto l
aO:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	R = dF
	goto aP
aQ:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	S = bn
	T = base.B2i32(bn&1074321408 == 0)
	goto aR
aS:
	bo = dH
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3983(m, k)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		aF = S
		aG = T
		aH = az
		aI = aA
		aJ = 0
		goto d
	}
	goto aV
aW:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l&8192 == 0 {
		p = l
		goto b
	}
	if l&1073745920 == 0 {
		p = l
		goto b
	}
	if k == 0 {
		p = l
		goto b
	}
	if k&3 != 0 {
		p = l
		goto b
	}
	if l&31 == 27 {
		p = l
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k+8)))
	U = l
	aB = 1
	V = base.B2i32(uint32(l&532676608) < 12582912)
	W = dL
	goto aX
aY:
	if V != 0 {
		aD = U
		aE = aB
		goto a6
	}
	bq = 127
	br = int32(uint32(U)>>22) & bq
	X = br
	Y = base.B2i32(br != bq)
	goto aZ
a0:
	bs = dN
	goto a1
a2:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(R == 1) != 0 {
		goto bc
	}
	bu = X
bd:
	aC = bu
	goto a3
bc:
	m.StepsLeft = b - 1
	dP = Fn604(m, k)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dQ = m.G1
	if dQ == bt {
		aF = X
		aG = Y
		aH = V
		aI = W
		aJ = bt
		goto d
	}
	bu = dP
	goto bd
a4:
	m.StepsLeft = b - 1
	dS = Fn611(m, aC)
	a = m.M
	b = m.StepsLeft
	bv = dS + 12
	dT = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = dT
	goto a5
a7:
	m.StepsLeft = b - 1
	Fn3975(m, k, W, 0, aE)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aF = aD
		aG = aE
		aH = V
		aI = W
		aJ = 2
		goto d
	}
	goto a8
a9:
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	by = dX
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(k))) = p & -3145729
	goto l
I:
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if H == 0 {
		a0 = H
		a1 = u
		a2 = v
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H+8)))
	bA = base.B2i32(bz < 0)
	if bz < 0 {
		a3 = c
		ag = H
		ah = bA
		ai = v
		goto ak
	}
	e = H
	aL = bA
	goto J
K:
	m.StepsLeft = b - 1
	Fn1886(m, e)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = c
		g = e
		h = aL
		i = v
		j = 3
		goto a
	}
	goto L
M:
	bB = e + 72
	ed = *(*int32)(unsafe.Add(a, uint32(bB)))
	aM = bB
	Z = ed
	goto N
O:
	if Z != 0 {
		aX = aM
		n = Z
		goto j
	}
	aN = e + 68
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 0 {
		aX = aN
		n = aO
		goto j
	}
	aP = aN
	aQ = aO
	goto P
Q:
	aR = 0
	eg = m.G1
	if eg == 2 {
		goto be
	}
	bD = aR
	bE = aR
bf:
	en = m.G1
	if en == 2 {
		goto bg
	}
	bF = aR
bh:
	eu = m.G1
	if eu == 0 {
		goto bi
	}
	aa = bE
bj:
	ew = m.G1
	if ew == 0 {
		goto bk
	}
	aU = bD
	I = aa
bl:
	ez = m.G1
	bH = 0
	if base.B2i32(ez == bH)|base.B2i32(bF == bH) != 0 {
		goto bm
	}
	aV = aU
bn:
	eC = m.G1
	if eC == 0 {
		goto bo
	}
	bJ = I
bp:
	ab = bJ
e:
	eF = m.G1
	if eF == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eP = m.G1
	if eP == 1 {
		f = c
		g = e
		h = aP
		i = aQ
		j = 4
		goto a
	}
	bL = aW
	goto R
be:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bC)))
	em = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = em
	bE = el
	goto bf
br:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = I
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aU
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	aW = 0
	goto f
bg:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bF = et
	goto bh
bi:
	ev = *(*int32)(unsafe.Add(a, _consts[52]))
	aa = ev
	goto bj
bk:
	if aa != 0 {
		ab = aa
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[53]))
	if !(0 <= aS) {
		aU = aS
		I = 0
		goto bl
	}
	bG = aS & 16777215
	ex = *(*int32)(unsafe.Add(a, _consts[20]))
	if bG < ex {
		goto bs
	}
	aT = 0
bt:
	*(*int32)(unsafe.Add(a, _consts[52])) = aT
	aW = aT
	goto f
bs:
	ey = *(*int32)(unsafe.Add(a, uint32(bG*12)+uint32(_consts[22])))
	aT = ey
	goto bt
bm:
	m.StepsLeft = b - 1
	eA = Fn642(m)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto br
	}
	aV = eA
	goto bn
bo:
	if aV < 0 {
		ab = I
		goto e
	}
	bI = aV & 16777215
	eD = *(*int32)(unsafe.Add(a, _consts[20]))
	if eD <= bI {
		ab = I
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bI*12)+uint32(_consts[22])))
	bJ = eE
	goto bp
bq:
	aW = ab
	goto f
S:
	bM = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if bM == 0 {
		goto bu
	}
	bP = bM
bv:
	aY = bP
	goto T
bu:
	bN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bO = base.B2i32(bN < 0)
	if bN < 0 {
		a4 = c
		a5 = e
		a6 = bO
		a7 = n
		goto as
	}
	bP = bO
	goto bv
U:
	m.StepsLeft = b - 1
	eS = Fn2123(m, e, n)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		f = c
		g = e
		h = aY
		i = n
		j = 5
		goto a
	}
	ac = eS
	goto V
W:
	bQ = aq
	goto X
Y:
	ad = ac
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 6) != 0 {
		goto bx
	}
	aZ = ad
by:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 7) != 0 {
		goto bz
	}
	ae = aZ
bA:
	e2 = m.G1
	if base.B2i32(e2 == 0)&base.B2i32(ae != 2) != 0 {
		ad = ae
		goto bw
	}
	bR = ae
	goto Z
bx:
	m.StepsLeft = b - 1
	eX = Fn5057(m, ad)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		f = c
		g = e
		h = ad
		i = n
		j = 6
		goto a
	}
	aZ = eX
	goto by
bz:
	m.StepsLeft = b - 1
	e0 = Fn2123(m, e, n)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		f = c
		g = e
		h = aZ
		i = n
		j = 7
		goto a
	}
	ae = e0
	goto bA
aa:
	m.StepsLeft = b
	return c
ab:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		f = c
		g = w
		h = x
		i = y
		j = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	e8 = *(*int32)(unsafe.Add(a, _consts[50]))
	af = e8
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, af, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		f = af
		g = a0
		h = a1
		i = a2
		j = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aj = 0
	fd = m.G1
	if fd == 2 {
		goto bB
	}
	bS = aj
bC:
	fk = m.G1
	if fk == 2 {
		goto bD
	}
	bT = aj
bE:
	fr = m.G1
	if fr == 0 {
		goto bF
	}
	bZ = aj
	ak = bS
	al = aj
bG:
	ft = m.G1
	if ft == 0 {
		goto bH
	}
bI:
	fz = m.G1
	b2 = 0
	if base.B2i32(fz == b2)|base.B2i32(bT == b2) != 0 {
		goto bJ
	}
g:
	fM = m.G1
	if fM == 1 {
		f = a3
		g = ag
		h = ah
		i = ai
		j = 10
		goto a
	}
	goto am
bB:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bS = fj
	goto bC
bK:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + b4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = ak
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + b4
	goto g
bD:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bT = fq
	goto bE
bF:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+72)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX&8192 != 0 {
		goto bL
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	bY = fs
bM:
	bZ = bY
	ak = bV
	al = bU
	goto bG
bL:
	bY = int32(uint32(bX)>>15) & 127
	goto bM
bH:
	if bZ == 0 {
		goto bN
	}
	b0 = ak + 52
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	fx = fw & 191
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(fx)
	b1 = al + 16
	fy = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = fy | 2
bO:
	goto bI
bN:
	fu = *(*int32)(unsafe.Add(a, uint32(al+16)))
	fv = *(*int32)(unsafe.Add(a, uint32(al+20)))
	if fu&(fv^-1) != 0 {
		goto bO
	}
	goto g
bJ:
	b3 = 1
	m.StepsLeft = b - 1
	fA = Fn4380(m, ak, b3)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == b3 {
		goto bK
	}
	goto g
an:
	fO = *(*int32)(unsafe.Add(a, _consts[50]))
	am = fO
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1016(m, am, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		f = am
		g = ag
		h = ah
		i = ai
		j = 11
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	an = 0
	fT = m.G1
	if fT == 2 {
		goto bP
	}
	b5 = an
bQ:
	f0 = m.G1
	if f0 == 2 {
		goto bR
	}
	b6 = an
bS:
	f7 = m.G1
	if f7 == 0 {
		goto bT
	}
	cc = an
	ao = b5
	ap = an
bU:
	f9 = m.G1
	if f9 == 0 {
		goto bV
	}
bW:
	gf = m.G1
	cf = 0
	if base.B2i32(gf == cf)|base.B2i32(b6 == cf) != 0 {
		goto bX
	}
h:
	gt = m.G1
	if gt == 1 {
		f = a4
		g = a5
		h = a6
		i = a7
		j = 12
		goto a
	}
	goto au
bP:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	b5 = fZ
	goto bQ
bY:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + ch
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = ao
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + ch
	goto h
bR:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	b6 = f6
	goto bS
bT:
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+72)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca&8192 != 0 {
		goto bZ
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	cb = f8
b0:
	cc = cb
	ao = b8
	ap = b7
	goto bU
bZ:
	cb = int32(uint32(ca)>>15) & 127
	goto b0
bV:
	if cc == 0 {
		goto b1
	}
	cd = ao + 52
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	gd = gc & 191
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(gd)
	ce = ap + 16
	ge = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ge | 2
b2:
	goto bW
b1:
	ga = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	gb = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	if ga&(gb^-1) != 0 {
		goto b2
	}
	goto h
bX:
	cg = 1
	m.StepsLeft = b - 1
	gg = Fn4380(m, ao, cg)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == cg {
		goto bY
	}
	goto h
av:
	gv = *(*int32)(unsafe.Add(a, _consts[50]))
	a8 = gv
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1016(m, a8, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		f = a8
		g = a5
		h = a6
		i = a7
		j = 13
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c3, c4, c5, c6, c7, G, c8, c9, da, db, dc, A, t, by, aD int32
	var w, dd, de, df, dg, dh, di, dj, e, dk, ab, dl, bz, bA, bB, aE int32
	var aF, dm, bC, aG, dn, do, dp, dq, dr, aH, ds, dt, du, q, bD, aI int32
	var dv, dw, dx, dy, dz, dA, dB, aJ, dC, dD, bE, bF, dE, aK, aL, dF int32
	var bG, aM, dG, dH, x, dI, aN, dJ, dK, dL, dM, bH, dN, bI, bJ, dO int32
	var bK, bL, bM, dP, dQ, dR, dS, dT, dU, aO, dV, dW, dX, aP, dY, bN int32
	var c, bO, dZ, bP, ac, B, d0, ad, r, H, ae, aQ, I, J, s, u int32
	var d1, bQ, aR, d2, K, d3, d4, d5, d6, d7, L, d8, d9, ea, eb, ec int32
	var f, bR, bS, aS, aT, ed, ee, ef, eg, eh, ei, ej, af, ek, bT, ag int32
	var ah, el, bU, em, bV, en, eo, n, ep, ai, aU, aj, ak, eq, bW, bX int32
	var al, am, er, bY, es, et, bZ, eu, b0, aV, ev, ew, b1, ex, b2, b3 int32
	var aW, aX, ey, ez, eA, eB, b4, y, eC, aY, aZ, a0, a1, a2, eD, eE int32
	var eF, eG, eH, eI, N, eJ, eK, eL, b5, eM, an, eN, O, b6, b7, o int32
	var a3, eO, b8, eP, eQ, eR, eS, eT, eU, eV, p, eW, eX, eY, eZ, e0 int32
	var e1, e2, C, e3, a4, e4, e5, e6, e7, e8, b9, ca, a5, e9, cb, cc int32
	var fa, fb, fc, fd, ao, fe, cd, ff, fg, a6, fh, fi, fj, fk, ap, fl int32
	var fm, fn, ce, fo, fp, a7, fq, fr, fs, P, Q, ft, fu, fv, fw, fx int32
	var cf, fy, fz, fA, fB, fC, fD, fE, fF, R, fG, cg, fH, S, fI, fJ int32
	var fK, fL, fM, T, fN, fO, fP, fQ, fR, aq, U, ch, ci, cj, fS, fT int32
	var fU, fV, fW, fX, fY, a8, fZ, f0, ck, f1, f2, v, a9, f3, f4, f5 int32
	var ar, ba, f6, cl, cm, f7, f8, bb, f9, ga, gb, bc, bd, be, gc, bf int32
	var gd, ge, gf, cn, co, cp, cq, gg, gh, gi, gj, gk, gl, V, gm, gn int32
	var gp, gq, gr, cr, gs, gt, gu, gv, gw, gx, gy, W, gz, gA, gB, gC int32
	var gD, gE, gF, cs, gG, gH, gI, ct, cu, bg, gJ, cv, bh, gK, gL, cw int32
	var gM, gN, gO, gP, gQ, gR, cx, gS, gT, gU, gV, gW, cy, gX, d, gY int32
	var cz, gZ, g0, g1, cA, as, X, g2, g3, g4, Y, g5, g6, cB, cC, g7 int32
	var cD, cE, g8, g9, cF, cG, cH, bi, bj, bk, ha, hb, at, hc, hd, he int32
	var z, D, E, F, hf, hg, hh, cI, bl, bm, bn, hi, hj, au, hk, hl int32
	var hm, bo, av, aw, ax, hn, ay, ho, hp, hq, hr, hs, ht, hu, cJ, hv int32
	var hw, hx, hy, hz, hA, hB, cK, hC, cL, cM, cN, cO, hD, cP, cQ, az int32
	var aA, hE, hF, hG, cR, hH, hI, cS, hJ, hK, cT, cU, hL, hM, hN, hO int32
	var hP, hQ, hR, cV, hS, hT, hU, hV, hW, hX, hY, hZ, aB, h0, h1, h2 int32
	var bp, cW, cX, cY, h3, h4, h5, bq, br, h6, h7, h8, h9, ia, ib, bs int32
	var ic, id, ie, aC, bt, bu, ig, ih, ii, ij, ik, il, im, bv, in, cZ int32
	var io, ip, bw, iq, c0, ir, is, c1, c2, it, iu, iv, iw, ix, iy, bx int32
	var iz, iA, iB, iC, iD, g, h, i, j, k, l, iE, iF, iG, iH, iI int32
	var iJ, Z, iK, iL, iM int32
	_, _ = gd, hL
	aa = 0
	c3 = m.G1
	if c3 == 2 {
		goto v
	}
	A = l0
	t = l1
	by = aa
	aD = aa
	w = aa
w:
	dd = m.G1
	if dd == 2 {
		goto x
	}
	e = aa
y:
	dk = m.G1
	if dk != 0 {
		goto z
	}
	ab = base.B2i32(t == 0)
A:
	dl = m.G1
	if dl == 0 {
		goto B
	}
	aF = ab
C:
	dm = m.G1
	bC = 0
	if base.B2i32(dm == bC)|base.B2i32(e == bC) != 0 {
		goto D
	}
	bN = t
E:
	c = bN
	bO = aF
F:
	dZ = m.G1
	if dZ == 0 {
		goto G
	}
	ac = bO
	B = aD
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	I = A
	J = ac
	s = B
	u = w
J:
	d1 = m.G1
	if d1 == 0 {
		goto K
	}
	aR = J
L:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
N:
	an = aR
k:
	eN = m.G1
	if eN == 0 {
		goto O
	}
	o = I
	a3 = an
P:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
R:
	fE = m.G1
	if fE == 0 {
		goto S
	}
	R = a3
T:
	fG = m.G1
	if R != 0 {
		goto U
	}
	cg = 1
V:
	if cg != 0 {
		goto W
	}
X:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	d = R
Z:
	gY = m.G1
	if gY == 0 {
		goto aa
	}
	as = s
	X = u
ab:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	Y = as
ad:
	g5 = m.G1
	if g5 == 0 {
		goto ae
	}
	cH = o
	bi = d
	bj = Y
	bk = X
af:
	ha = m.G1
	if ha == 0 {
		goto ag
	}
	at = cH
ah:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	he = m.G1
	if he == 0 {
		goto ak
	}
	z = at
	D = bi
	E = bj
	F = bk
e:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
am:
	hh = m.G1
	if hh == 0 {
		goto an
	}
	cI = z
	bl = D
	bm = E
	bn = F
ao:
	hi = m.G1
	if hi == 0 {
		goto ap
	}
	au = cI
aq:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	hm = m.G1
	if hm == 0 {
		goto at
	}
	bo = au
	av = bl
	aw = bm
	ax = bn
au:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	hY = m.G1
	if hY == 0 {
		goto ax
	}
	aB = bo
ay:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
aA:
	h2 = m.G1
	if h2 == 0 {
		goto aB
	}
	bp = aB
	cW = av
	cX = aw
	cY = ax
aC:
	h3 = m.G1
	if h3 == 0 {
		goto aD
	}
	bq = bp
	br = c
aE:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	iD = m.G1
	if iD == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 20
	c7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	da = *(*int32)(unsafe.Add(a, uint32(G)+12))
	db = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	A = c8
	t = dc
	by = c9
	aD = da
	w = db
	goto w
a:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = l
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = k
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 20
	m.StepsLeft = b
	return 0
x:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	e = dj
	goto y
z:
	ab = by
	goto A
B:
	if ab != 0 {
		aE = ab
		goto l
	}
	bz = t & 3
	if bz != 0 {
		aE = bz
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	bB = base.B2i32(bA&31 == 5)
	if bA&31 == 5 {
		c = t
		bO = bB
		goto F
	}
	aE = bB
l:
	aF = aE
	goto C
D:
	aG = 0
	dn = m.G1
	if dn == 2 {
		goto aI
	}
	q = t
	bD = aG
	aI = aG
aJ:
	dv = m.G1
	if dv == 2 {
		goto aK
	}
	aJ = aG
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	aL = bD
aN:
	dF = m.G1
	bG = 0
	if base.B2i32(dF == bG)|base.B2i32(aJ == bG) != 0 {
		goto aO
	}
	x = aL
aP:
	dI = m.G1
	if dI != 0 {
		goto aQ
	}
	aN = base.B2i32(x == 0)
aR:
	dJ = m.G1
	if dJ == 0 {
		goto aS
	}
aT:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aJ == 1) != 0 {
		goto aU
	}
	bI = x
aV:
	bJ = bI
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dY = m.G1
	if dY == 1 {
		g = A
		h = t
		i = aF
		j = aD
		k = w
		l = 0
		goto a
	}
	bN = aP
	goto E
aI:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aH)))
	dt = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	du = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	q = ds
	bD = du
	aI = dt
	goto aJ
m:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bM
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = q
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bL
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	aP = 0
	goto f
aK:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aJ = dB
	goto aL
aM:
	dD = base.B2i32(q == 0)
	if q == 0 {
		aK = dD
		goto g
	}
	bE = q & 3
	if bE != 0 {
		aK = bE
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	dE = base.B2i32(bF&31 != 5)
	if bF&31 != 5 {
		aK = dE
		goto g
	}
	aP = q
	goto f
g:
	aL = aK
	goto aN
aO:
	aM = 0
	m.StepsLeft = b - 1
	dG = Fn5050(m, q, 3361, aM, aM)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bK = aL
		bL = aI
		bM = aM
		goto m
	}
	x = dG
	goto aP
aQ:
	aN = aI
	goto aR
aS:
	if aN != 0 {
		goto n
	}
	if x&3 != 0 {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if dK&31 == 5 {
		bJ = x
		goto aW
	}
n:
	goto aT
aU:
	m.StepsLeft = b - 1
	dM = Fn2822(m, q)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dN = m.G1
	if dN == bH {
		bK = x
		bL = aN
		bM = bH
		goto m
	}
	bI = dM
	goto aV
aX:
	aP = bJ
	goto f
G:
	bP = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ac = bP
	B = base.B2i32(bP == 0)
	goto H
I:
	if B != 0 {
		cH = A
		bi = ac
		bj = B
		bk = w
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac - -64)))
	if ad != 0 {
		goto aY
	}
	r = A
aZ:
	if r == 0 {
		z = r
		D = ad
		E = B
		F = w
		goto e
	}
	if r&3 != 0 {
		z = r
		D = ad
		E = B
		F = w
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = H & 31
	if ae == 27 {
		z = r
		D = H
		E = ae
		F = w
		goto e
	}
	aQ = H & 2048
	if aQ != 0 {
		z = r
		D = H
		E = ae
		F = aQ
		goto e
	}
	I = r
	J = H
	s = base.B2i32(ae != 5)
	u = aQ
	goto J
aY:
	r = ad
	goto aZ
K:
	if s != 0 {
		an = J
		goto k
	}
	bQ = base.B2i32(J&49152 == 0)
	if J&49152 == 0 {
		an = bQ
		goto k
	}
	aR = bQ
	goto L
M:
	K = 0
	d3 = m.G1
	if d3 == 2 {
		goto a0
	}
	f = I
	bR = K
	bS = K
	aS = K
	aT = K
a1:
	ed = m.G1
	if ed == 2 {
		goto a2
	}
	af = K
a3:
	ek = m.G1
	if ek == 0 {
		goto a4
	}
	ag = bR
	ah = bS
a5:
	el = m.G1
	if ah != 0 {
		goto a6
	}
	bU = 1
a7:
	if bU == 0 {
		y = ag
		goto b
	}
	em = m.G1
	bV = 0
	if base.B2i32(em == bV)|base.B2i32(af == bV) != 0 {
		goto a8
	}
a9:
	eo = m.G1
	if eo == 0 {
		goto ba
	}
	ai = ag
	aU = ah
	aj = aS
	ak = aT
bb:
	eq = m.G1
	if eq == 0 {
		goto bc
	}
	al = ai
	am = aU
bd:
	er = m.G1
	if am != 0 {
		goto be
	}
	bY = 1
bf:
	if bY != 0 {
		goto bg
	}
	aV = al
bh:
	ev = m.G1
	if ev == 0 {
		goto bi
	}
	b2 = aV
	b3 = am
bj:
	aW = b2
	aX = b3
bk:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(af == 2) != 0 {
		goto bl
	}
bm:
	eA = m.G1
	if eA == 0 {
		goto bn
	}
	b4 = aW
bo:
	y = b4
b:
	eC = m.G1
	if eC == 0 {
		goto bp
	}
o:
	b5 = 1
	eM = m.G1
	if eM == b5 {
		g = I
		h = c
		i = aR
		j = s
		k = u
		l = b5
		goto a
	}
	goto N
a0:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 20
	d7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	d9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = d8
	bR = ec
	bS = d9
	aS = eb
	aT = ea
	goto a1
h:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = a2
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	goto o
a2:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	af = ej
	goto a3
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = bT
	ah = base.B2i32(bT&1074321408 == 0)
	goto a5
a6:
	bU = el
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3983(m, f)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		aY = ag
		aZ = ah
		a0 = aS
		a1 = aT
		a2 = 0
		goto h
	}
	goto a9
ba:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n&8192 == 0 {
		y = n
		goto b
	}
	if n&1073745920 == 0 {
		y = n
		goto b
	}
	if f == 0 {
		y = n
		goto b
	}
	if f&3 != 0 {
		y = n
		goto b
	}
	if n&31 == 27 {
		y = n
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ai = n
	aU = 1
	aj = base.B2i32(uint32(n&532676608) < 12582912)
	ak = ep
	goto bb
bc:
	if aj != 0 {
		aW = ai
		aX = aU
		goto bk
	}
	bW = 127
	bX = int32(uint32(ai)>>22) & bW
	al = bX
	am = base.B2i32(bX != bW)
	goto bd
be:
	bY = er
	goto bf
bg:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(af == 1) != 0 {
		goto bq
	}
	b0 = al
br:
	aV = b0
	goto bh
bq:
	m.StepsLeft = b - 1
	et = Fn604(m, f)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eu = m.G1
	if eu == bZ {
		aY = al
		aZ = am
		a0 = aj
		a1 = ak
		a2 = bZ
		goto h
	}
	b0 = et
	goto br
bi:
	m.StepsLeft = b - 1
	ew = Fn611(m, aV)
	a = m.M
	b = m.StepsLeft
	b1 = ew + 12
	ex = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b1
	b3 = ex
	goto bj
bl:
	m.StepsLeft = b - 1
	Fn3975(m, f, ak, 0, aX)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aY = aW
		aZ = aX
		a0 = aj
		a1 = ak
		a2 = 2
		goto h
	}
	goto bm
bn:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	b4 = eB
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(f))) = y & -3145729
	goto o
O:
	O = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if O == 0 {
		cI = O
		bl = an
		bm = s
		bn = u
		goto ao
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	b7 = base.B2i32(b6 < 0)
	if b6 < 0 {
		bo = O
		av = b7
		aw = s
		ax = u
		goto au
	}
	o = O
	a3 = b7
	goto P
Q:
	b8 = 0
	eP = m.G1
	if eP == 2 {
		goto bs
	}
	p = o
bt:
	eW = m.G1
	if eW == 2 {
		goto bu
	}
	C = b8
bv:
	e3 = m.G1
	if e3 != 0 {
		goto bw
	}
	a4 = base.B2i32(p == 0)
bx:
	e4 = m.G1
	e5 = m.G1
	if e5 != 0 {
		goto by
	}
	if a4 != 0 {
		goto bz
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if e6 < 0 {
		a6 = p
		goto bA
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	if e7&2 == 0 {
		ce = p
		goto bB
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(p+56)))
	b9 = base.B2i32(e8 == 0)
bC:
	if b9 != 0 {
		goto bD
	}
	ca = 1
bE:
	a5 = 0
	e9 = m.G1
	if base.B2i32(e9 == a5)|base.B2i32(C == a5) != 0 {
		goto bF
	}
	cb = a5
bG:
	if cb != 0 {
		goto bH
	}
bI:
	fb = m.G1
	if fb == 0 {
		goto p
	}
bz:
	fc = m.G1
	if fc == 0 {
		goto bJ
	}
	ao = p
bK:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(C == 1) != 0 {
		goto bL
	}
bM:
	fg = m.G1
	if fg == 0 {
		goto bN
	}
	a6 = ao
bA:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(C == 2) != 0 {
		goto bO
	}
bP:
	fj = m.G1
	if fj == 0 {
		goto bQ
	}
	ap = a6
bR:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(C == 3) != 0 {
		goto bS
	}
bT:
	fn = m.G1
	if fn == 0 {
		goto bU
	}
	ce = ap
bB:
	fo = m.G1
	if fo == 0 {
		goto bV
	}
	a7 = ce
bW:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(C == 4) != 0 {
		goto bX
	}
bY:
	fs = m.G1
	if fs == 0 {
		goto bZ
	}
p:
	fD = m.G1
	if fD == 1 {
		g = o
		h = c
		i = a3
		j = s
		k = u
		l = 2
		goto a
	}
	goto R
bs:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	p = eV
	goto bt
c:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = Q
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + cf
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = P
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cf
	goto p
bu:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	C = e2
	goto bv
bw:
	a4 = b8
	goto bx
by:
	b9 = a4
	goto bC
bD:
	ca = e4
	goto bE
bF:
	cb = ca
	goto bG
bH:
	cc = 1
	m.StepsLeft = b - 1
	Fn1893(m, p, cc)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == cc {
		P = p
		Q = 0
		goto c
	}
	goto bI
bJ:
	fd = *(*int32)(unsafe.Add(a, _consts[50]))
	ao = fd
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1016(m, ao, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	cd = 1
	ff = m.G1
	if ff == cd {
		P = ao
		Q = cd
		goto c
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	Fn4414(m)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		P = a6
		Q = 2
		goto c
	}
	goto bP
bQ:
	fk = *(*int32)(unsafe.Add(a, _consts[50]))
	ap = fk
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn1016(m, ap, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		P = ap
		Q = 3
		goto c
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	fp = *(*int32)(unsafe.Add(a, _consts[50]))
	a7 = fp
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn1016(m, a7, 16830356, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		P = a7
		Q = 4
		goto c
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	fF = *(*int32)(unsafe.Add(a, uint32(o+40)))
	R = base.B2i32(fF == 0)
	goto T
U:
	cg = fG
	goto V
W:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 3) != 0 {
		goto b0
	}
b1:
	goto X
b0:
	S = 0
	fI = m.G1
	if fI == 2 {
		goto b2
	}
	aq = 16872974
	U = S
	ch = S
	ci = S
	cj = S
b3:
	fS = m.G1
	if fS == 2 {
		goto b4
	}
	a8 = S
b5:
	fZ = m.G1
	if fZ == 0 {
		goto b6
	}
	v = ch
	a9 = ci
b7:
	f3 = m.G1
	if f3 == 0 {
		goto b8
	}
	ar = a9
	ba = cj
b9:
	f6 = m.G1
	cl = 0
	if base.B2i32(f6 == cl)|base.B2i32(a8 == cl) != 0 {
		goto ca
	}
	bb = U
cb:
	f9 = m.G1
	if f9 == 0 {
		goto cc
	}
	bc = aq
	bd = bb
	be = ar
cd:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(a8 == 1) != 0 {
		goto ce
	}
q:
	gf = m.G1
	if gf == 0 {
		goto cf
	}
r:
	gq = m.G1
	if gq == 1 {
		g = o
		h = c
		i = R
		j = s
		k = u
		l = 3
		goto a
	}
	goto b1
b2:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 20
	fM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(T)))
	fO = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(T)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aq = fN
	U = fR
	ch = fO
	ci = fP
	cj = fQ
	goto b3
s:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = cq
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ba
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 20
	goto r
b4:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	a8 = fY
	goto b5
b6:
	f0 = m.G0
	ck = f0 - 16
	m.G0 = ck
	m.StepsLeft = b - 1
	f1 = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	v = ck
	a9 = base.B2i32(f2 == 2)
	goto b7
b8:
	if a9 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = U
	m.StepsLeft = b - 1
	f4 = Fn5106(m, v+8)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ar = f4
	ba = f5
	goto b9
ca:
	cm = 0
	m.StepsLeft = b - 1
	f7 = Fn1023(m, cm, ar, ba, aq, U)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		cn = aq
		co = U
		cp = ar
		cq = cm
		goto s
	}
	bb = f7
	goto cb
cc:
	ga = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bb
	gb = *(*int32)(unsafe.Add(a, _consts[3]))
	bc = ga
	bd = gb
	be = v + 12
	goto cd
ce:
	bf = 1
	m.StepsLeft = b - 1
	gd = Fn5004(m, bc, bd, bf, be)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == bf {
		cn = bc
		co = bd
		cp = be
		cq = bf
		goto s
	}
	goto q
cf:
	m.G0 = v + 16
	goto r
Y:
	cr = 0
	gs = m.G1
	if gs == 2 {
		goto cg
	}
	W = c
ch:
	gz = m.G1
	if gz == 2 {
		goto ci
	}
	cs = cr
cj:
	gG = m.G1
	gH = m.G1
	if gH != 0 {
		goto ck
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	ct = gI & 8
cl:
	if ct != 0 {
		goto cm
	}
	cu = 1
cn:
	bg = 0
	gJ = m.G1
	if base.B2i32(gJ == bg)|base.B2i32(cs == bg) != 0 {
		goto co
	}
	cv = bg
cp:
	if cv != 0 {
		goto cq
	}
	cw = W
cr:
	gM = m.G1
	if gM == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gX = m.G1
	if gX == 1 {
		g = o
		h = c
		i = R
		j = s
		k = u
		l = 4
		goto a
	}
	d = cy
	goto Z
cg:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	W = gy
	goto ch
ct:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bh
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cx = 4
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cx
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = W
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + cx
	cy = 0
	goto t
ci:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cs = gF
	goto cj
ck:
	ct = cr
	goto cl
cm:
	cu = gG
	goto cn
co:
	cv = cu
	goto cp
cq:
	bh = 0
	m.StepsLeft = b - 1
	gK = Fn3985(m, bh, W, bh)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto ct
	}
	cw = gK
	goto cr
cs:
	cy = cw
	goto t
aa:
	cz = d + 12
	gZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g0&32 != 0 {
		goto cu
	}
	cA = cz
cv:
	as = cA
	X = gZ
	goto ab
cu:
	g1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = g1
	goto cv
ac:
	m.StepsLeft = b - 1
	g3 = Fn2124(m, o, as, X)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		g = o
		h = c
		i = d
		j = as
		k = X
		l = 5
		goto a
	}
	Y = g3
	goto ad
ae:
	if Y < 0 {
		bp = o
		cW = d
		cX = Y
		cY = X
		goto aC
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if g6 != 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if cB&8192 == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&530432 != 4096 {
		goto d
	}
	if cB&262144 != 0 {
		goto d
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g7 != d {
		goto d
	}
	cD = cC & -530433
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	cE = 16
	g8 = *(*int32)(unsafe.Add(a, uint32(d+cE)))
	*(*int32)(unsafe.Add(a, uint32(c+cE))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g9&1073741824 | cD
	if d == 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if cF&31 == 27 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -1073754113
i:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
d:
	cG = 1
	m.StepsLeft = b
	return Y<<(uint(cG)%32) | cG
ag:
	hb = *(*int32)(unsafe.Add(a, _consts[50]))
	at = hb
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1016(m, at, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		g = at
		h = c
		i = bi
		j = bj
		k = bk
		l = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn1119(m, z)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		g = z
		h = c
		i = D
		j = E
		k = F
		l = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	hj = *(*int32)(unsafe.Add(a, _consts[50]))
	au = hj
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1016(m, au, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		g = au
		h = c
		i = bl
		j = bm
		k = bn
		l = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ay = 0
	ho = m.G1
	if ho == 2 {
		goto cw
	}
	cJ = ay
cx:
	hv = m.G1
	if hv == 2 {
		goto cy
	}
	cK = ay
cz:
	hC = m.G1
	if hC == 0 {
		goto cA
	}
	cQ = ay
	az = cJ
	aA = ay
cB:
	hE = m.G1
	if hE == 0 {
		goto cC
	}
cD:
	hK = m.G1
	cT = 0
	if base.B2i32(hK == cT)|base.B2i32(cK == cT) != 0 {
		goto cE
	}
j:
	hX = m.G1
	if hX == 1 {
		g = bo
		h = c
		i = av
		j = aw
		k = ax
		l = 9
		goto a
	}
	goto aw
cw:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	cJ = hu
	goto cx
cF:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	cV = 4
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + cV
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = az
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + cV
	goto j
cy:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	cK = hB
	goto cz
cA:
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+28)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+72)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO&8192 != 0 {
		goto cG
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	cP = hD
cH:
	cQ = cP
	az = cM
	aA = cL
	goto cB
cG:
	cP = int32(uint32(cO)>>15) & 127
	goto cH
cC:
	if cQ == 0 {
		goto cI
	}
	cR = az + 52
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	hI = hH & 191
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(hI)
	cS = aA + 16
	hJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = hJ | 2
cJ:
	goto cD
cI:
	hF = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	hG = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	if hF&(hG^-1) != 0 {
		goto cJ
	}
	goto j
cE:
	cU = 1
	m.StepsLeft = b - 1
	hL = Fn4380(m, az, cU)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == cU {
		goto cF
	}
	goto j
ax:
	hZ = *(*int32)(unsafe.Add(a, _consts[50]))
	aB = hZ
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1016(m, aB, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		g = aB
		h = c
		i = av
		j = aw
		k = ax
		l = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	h4 = *(*int32)(unsafe.Add(a, _consts[44]))
	h5 = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	bq = h5
	br = h4
	goto aE
aF:
	h7 = m.G1
	if h7 == 2 {
		goto cK
	}
	aC = 16835978
	bt = br
	bu = bq
cL:
	ig = m.G1
	if ig == 2 {
		goto cM
	}
	bv = 0
cN:
	in = m.G1
	cZ = 0
	if base.B2i32(in == cZ)|base.B2i32(bv == cZ) != 0 {
		goto cO
	}
	bw = aC
cP:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bv == 1) != 0 {
		goto cQ
	}
cR:
	is = m.G1
	if is == 0 {
		goto cS
	}
cT:
	iC = m.G1
	if iC == 1 {
		g = bq
		h = br
		i = cW
		j = cX
		k = cY
		l = 11
		goto a
	}
	goto aG
cK:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 12
	ib = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(bs)))
	id = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	aC = ic
	bt = id
	bu = ie
	goto cL
u:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = c2
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c1
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bu
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	goto cT
cM:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	bv = im
	goto cN
cO:
	m.StepsLeft = b - 1
	io = Fn1115(m, aC, bt, bu)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		c1 = aC
		c2 = 0
		goto u
	}
	bw = io
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn1138(m, bw)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	ir = m.G1
	if ir == c0 {
		c1 = bw
		c2 = c0
		goto u
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bF, bG, bH, bI, bJ, i, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var w, e, B, aY, aZ, X, Y, H, C, bT, bU, bV, bW, bX, bY, bZ int32
	var f, b0, b1, a0, b2, I, c, b3, aA, a1, b4, b5, aB, D, J, K int32
	var b6, a2, b7, b8, Z, b9, a3, aC, aD, aE, aF, ca, cb, aa, cc, a4 int32
	var cd, ce, j, aG, ab, aH, d, cf, a5, cg, L, aI, ch, aJ, N, a6 int32
	var ci, O, k, ac, x, E, l, cj, a7, ck, a8, cl, cm, cn, co, cp int32
	var a9, cq, cr, g, ba, cs, ct, cu, cv, cw, cx, cy, bb, cz, cA, aK int32
	var cB, bc, aL, cC, cD, y, cE, bd, cF, be, ad, cG, cH, cI, cJ, cK int32
	var cL, bf, cM, cN, cO, P, cP, A, cQ, bg, ae, cR, cS, cT, aM, cU int32
	var af, ag, cV, cW, aN, cX, cY, cZ, c0, c1, aO, c2, c3, c4, h, bh int32
	var bi, c5, c6, c7, c8, c9, da, db, Q, dc, dd, bj, aP, F, de, bk int32
	var df, dg, ah, dh, bl, aQ, di, bm, dj, dk, R, dl, S, dm, bn, dn int32
	var bo, do, aR, dp, ai, dq, dr, ds, bp, dt, du, bq, aS, aT, dv, dw int32
	var dx, br, dy, aj, ak, al, dz, dA, dB, dC, dD, dE, aU, dF, dG, dH int32
	var bs, dI, aV, dJ, bt, am, an, ao, T, U, dK, dL, dM, bu, aW, G int32
	var ap, dN, bv, bw, aX, dO, dP, dQ, bx, V, dR, dS, dT, dU, aq, ar int32
	var as, at, dV, dW, dX, by, bz, bA, bB, bC, bD, dY, W, au, av, aw int32
	var ax, ay, az, dZ, bE, d0, d1, n, o, p, q, r, s, t, u, d2 int32
	var d3, d4, d5, d6, d7, v, d8, d9, ea int32
	z = 0
	bF = m.G1
	if bF == 2 {
		goto l
	}
	w = l0
	e = l1
	B = l2
	aY = z
	aZ = z
	X = z
	Y = z
	H = z
	C = z
m:
	bT = m.G1
	if bT == 2 {
		goto n
	}
	f = z
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	I = aY
	c = aZ
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	D = I
	J = X
	K = Y
s:
	b6 = m.G1
	a2 = 0
	if base.B2i32(b6 == a2)|base.B2i32(f == a2) != 0 {
		goto t
	}
	Z = H
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	aC = D
	aD = J
	aE = K
	aF = Z
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	aa = w
y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	j = aa
	aG = aC
	ab = aD
	aH = aE
	d = aF
g:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	O = j
	k = e
	ac = aG
	x = ab
	E = aH
	l = C
D:
	cj = m.G1
	if O != 0 {
		goto E
	}
	a7 = 1
F:
	if a7 == 0 {
		af = O
		ag = ac
		goto h
	}
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	A = O
H:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	ae = ac
J:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	aM = A
L:
	cU = m.G1
	if cU == 0 {
		bz = aM
		bA = k
		bB = ae
		bC = x
		bD = E
		goto M
	}
	af = aM
	ag = ae
h:
	cV = m.G1
	if cV == 0 {
		goto N
	}
O:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	aV = af
Q:
	dJ = m.G1
	if dJ == 0 {
		goto R
	}
	am = aV
	an = k
	ao = ag
	T = x
	U = E
S:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	dM = m.G1
	if dM == 0 {
		goto V
	}
	aW = am
	G = an
	ap = ao
W:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	aX = aW
Y:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
	bx = aX
aa:
	V = bx
i:
	dR = m.G1
	if dR == 0 {
		goto ab
	}
	aq = G
	ar = ap
	as = T
	at = U
ac:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
	by = V
ae:
	bz = by
	bA = aq
	bB = ar
	bC = as
	bD = at
M:
	dY = m.G1
	if dY == 0 {
		goto af
	}
	W = bz
	au = bA
	av = bB
	aw = bC
	ax = bD
	ay = d
	az = l
d:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
ah:
	d1 = m.G1
	if d1 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = bK
	e = bS
	B = bL
	aY = bM
	aZ = bN
	X = bO
	Y = bP
	H = bQ
	C = bR
	goto m
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = u
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 36
	m.StepsLeft = b
	return 0
n:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	f = bZ
	goto o
p:
	b1 = m.G0
	a0 = b1 - 48
	m.G0 = a0
	b2 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	I = b2
	c = a0
	goto q
r:
	if I != 0 {
		aC = I
		aD = X
		aE = Y
		aF = H
		goto w
	}
	if w <= 0 {
		W = w
		au = e
		av = I
		aw = X
		ax = Y
		ay = H
		az = C
		goto d
	}
	aA = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(w<<(uint(aA)%32)+e-4)))
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	m.StepsLeft = b - 1
	aB = Fn4895(m, b5)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		D = a1
		J = aA
		K = aB
		goto s
	}
	j = w
	aG = a1
	ab = aA
	aH = aB
	d = 2
	goto g
t:
	m.StepsLeft = b - 1
	b7 = Fn1634(m, D)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		n = w
		o = e
		p = D
		q = J
		r = K
		s = H
		t = C
		u = 0
		goto a
	}
	Z = b7
	goto u
v:
	a3 = w - 1
	if a3 != 0 {
		j = a3
		aG = D
		ab = J
		aH = K
		d = Z
		goto g
	}
	W = 0
	au = e
	av = D
	aw = J
	ax = K
	ay = Z
	az = C
	goto d
x:
	cb = *(*int32)(unsafe.Add(a, _consts[54]))
	aa = cb
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16844443, 0)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cd = m.G1
	if cd == a4 {
		n = aa
		o = e
		p = aC
		q = aD
		r = aE
		s = aF
		t = C
		u = a4
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a5 = 2
	if uint32(a5) <= uint32(j) {
		goto aj
	}
	L = 1
	aI = ab
ak:
	if uint32(j) <= uint32(L) {
		aJ = a5
		N = L
		goto al
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L<<2+e)))
	aJ = ch
	N = L + 1
al:
	a6 = base.B2i32(N != j)
	if N != j {
		W = j
		au = e
		av = a6
		aw = aI
		ax = N
		ay = d
		az = aJ
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	O = base.B2i32(2 < uint32(j))
	k = ci
	ac = a6
	x = aI
	E = N
	l = aJ
	goto D
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(e+4)))
	L = 2
	aI = cg
	goto ak
E:
	a7 = cj
	goto F
G:
	a8 = 0
	cl = m.G1
	if cl == 2 {
		goto am
	}
	g = k
	ba = a8
an:
	cs = m.G1
	if cs == 2 {
		goto ao
	}
	bb = a8
ap:
	cz = m.G1
	if cz == 0 {
		goto aq
	}
	aK = ba
ar:
	cB = m.G1
	bc = 0
	if base.B2i32(cB == bc)|base.B2i32(bb == bc) != 0 {
		goto as
	}
	y = g
at:
	cE = m.G1
	if cE == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cP = m.G1
	if cP == 1 {
		n = O
		o = k
		p = ac
		q = x
		r = E
		s = d
		t = l
		u = 2
		goto a
	}
	A = P
	goto H
am:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(a9)))
	cr = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	g = cq
	ba = cr
	goto an
av:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aL
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = g
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aK
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	P = 0
	goto b
ao:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	bb = cy
	goto ap
aq:
	if g&1 != 0 {
		goto aw
	}
	if g == 0 {
		goto e
	}
	if g&2 != 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA&31 != 10 {
		goto e
	}
	P = g
	goto b
aw:
	P = g
	goto b
e:
	aK = 2
	goto ar
as:
	aL = 0
	m.StepsLeft = b - 1
	cC = Fn5042(m, g, 3233, aL, aL)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto av
	}
	y = cC
	goto at
au:
	if y == 10 {
		ad = aK
		goto f
	}
	if y&1 != 0 {
		goto ax
	}
	bd = 2
	if y == 0 {
		ad = bd
		goto f
	}
	if y&2 != 0 {
		ad = bd
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if cF&31 != 10 {
		goto ay
	}
	be = y
az:
	ad = be
f:
	P = ad
	goto b
ax:
	P = y
	goto b
ay:
	be = 2
	goto az
I:
	bg = base.B2i32(A == 2)
	if A == 2 {
		af = A
		ag = bg
		goto h
	}
	ae = bg
	goto J
K:
	m.StepsLeft = b - 1
	cS = Fn2106(m, B, A, x, d)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		n = A
		o = k
		p = ae
		q = x
		r = E
		s = d
		t = l
		u = 3
		goto a
	}
	aM = cS
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	goto O
P:
	aN = 0
	cX = m.G1
	if cX == 2 {
		goto aA
	}
	h = k
	bh = aN
	bi = aN
aB:
	c5 = m.G1
	if c5 == 2 {
		goto aC
	}
	Q = aN
aD:
	dc = m.G1
	if dc == 0 {
		goto aE
	}
	aP = bh
	F = bi
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	ah = aP
aH:
	dh = m.G1
	if ah != 0 {
		goto aI
	}
	bl = 1
aJ:
	if bl != 0 {
		goto aK
	}
	S = ah
aL:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(Q == 1) != 0 {
		goto aM
	}
	aR = h
aN:
	dp = m.G1
	if dp == 0 {
		goto aO
	}
	ai = aR
aP:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(Q == 2) != 0 {
		goto aQ
	}
	bp = ai
aR:
	dt = m.G1
	if dt == 0 {
		goto aS
	}
	bq = bp
aT:
	aS = bq
	aT = S
aU:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(Q == 3) != 0 {
		goto aV
	}
	br = aT
aW:
	dy = m.G1
	if dy == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dI = m.G1
	if dI == 1 {
		n = af
		o = k
		p = ag
		q = x
		r = E
		s = d
		t = l
		u = 4
		goto a
	}
	aV = bs
	goto Q
aA:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	h = c2
	bh = c4
	bi = c3
	goto aB
c:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = al
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aj
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = F
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	bs = 0
	goto j
aC:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	Q = db
	goto aD
aE:
	dd = m.G0
	bj = dd - 16
	m.G0 = bj
	aP = base.B2i32(h == 0)
	F = bj
	goto aF
aG:
	if aP != 0 {
		goto k
	}
	if h&3 != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	df = base.B2i32(bk&31 == 5)
	if bk&31 == 5 {
		aS = h
		aT = df
		goto aU
	}
k:
	dg = *(*int32)(unsafe.Add(a, _consts[55]))
	ah = dg
	goto aH
aI:
	bl = dh
	goto aJ
aK:
	aQ = ah
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	bm = 0
	if base.B2i32(di == bm)|base.B2i32(Q == bm) != 0 {
		goto aZ
	}
	R = aQ
a0:
	dl = m.G1
	if dl == 0 {
		goto a1
	}
a2:
	S = R
	goto aL
aZ:
	m.StepsLeft = b - 1
	dj = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		aj = h
		ak = aQ
		al = 0
		goto c
	}
	R = dj
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[55])) = R
	if R == 0 {
		aQ = R
		goto aY
	}
	goto a2
aM:
	bn = 0
	m.StepsLeft = b - 1
	dn = Fn5043(m, h, S, bn, bn, h)
	a = m.M
	b = m.StepsLeft
	bo = 1
	do = m.G1
	if do == bo {
		aj = h
		ak = S
		al = bo
		goto c
	}
	aR = dn
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aR
	ai = F + 12
	goto aP
aQ:
	m.StepsLeft = b - 1
	dr = Fn4050(m, ai)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		aj = ai
		ak = S
		al = 2
		goto c
	}
	bp = dr
	goto aR
aS:
	du = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bq = du
	goto aT
aV:
	m.StepsLeft = b - 1
	dw = Fn1278(m, aS)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aj = aS
		ak = aT
		al = 3
		goto c
	}
	br = dw
	goto aW
aX:
	m.G0 = F + 16
	bs = br
	goto j
R:
	bt = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = aV
	am = c + 40
	an = c + 36
	ao = c + 16
	T = c + 20
	U = c + 12
	goto S
T:
	m.StepsLeft = b - 1
	Fn1932(m, am, an, d, ao, U, T)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		n = am
		o = an
		p = ao
		q = T
		r = U
		s = d
		t = l
		u = 5
		goto a
	}
	goto U
V:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = 438
	G = bu
	ap = base.B2i32(bu == 2)
	goto W
X:
	if ap != 0 {
		V = aW
		goto i
	}
	bv = 0
	bw = base.B2i32(G&1 == bv)
	if bw != bv {
		aX = bw
		goto Y
	}
	V = G >> 1
	goto i
Z:
	m.StepsLeft = b - 1
	dP = Fn2680(m, G)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		n = aX
		o = G
		p = ap
		q = T
		r = U
		s = d
		t = l
		u = 6
		goto a
	}
	bx = dP
	goto aa
ab:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aq = dU
	ar = dS
	as = c + 20
	at = dT
	goto ac
ad:
	m.StepsLeft = b - 1
	dW = Fn1936(m, B, aq, ar, at, as, V)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		n = V
		o = aq
		p = ar
		q = as
		r = at
		s = d
		t = l
		u = 7
		goto a
	}
	by = dW
	goto ae
af:
	m.G0 = c + 48
	m.StepsLeft = b
	return B
ag:
	bE = 1
	m.StepsLeft = b - 1
	Fn4903(m, W, bE, 3)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == bE {
		n = W
		o = au
		p = av
		q = aw
		r = ax
		s = ay
		t = az
		u = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cw, cx, cy, cz, cA, f, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, D, g, L, bK, aI, bL, aJ, h, w, i, cL, cM, cN, cO, cP int32
	var cQ, cR, d, cS, cT, bM, af, x, cU, ag, j, C, cV, bN, cW, cX int32
	var c, cY, ah, cZ, bO, c0, aK, y, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var E, c9, da, db, dc, dd, de, df, bP, dg, bQ, dh, aL, di, bR, bS int32
	var dj, dk, dl, dm, dn, do, dp, bT, dq, dr, ds, dt, du, aM, bU, dv int32
	var ai, dw, aj, dx, dy, dz, dA, bV, N, dB, bW, bX, bY, e, dC, ak int32
	var O, P, aN, bZ, b0, z, G, Q, H, al, R, I, dD, dE, S, dF int32
	var am, dG, dH, dI, dJ, dK, J, dL, dM, dN, dO, dP, dQ, A, an, aO int32
	var b1, ao, aP, dR, dS, dT, dU, dV, dW, dX, aQ, dY, ap, dZ, b2, aq int32
	var d0, b3, d1, b4, aR, aS, aT, aU, d2, b5, d3, d4, F, d5, b6, T int32
	var ar, d6, d7, d8, U, aV, d9, ea, b7, eb, as, ec, aW, aX, ed, b8 int32
	var b9, ca, at, cb, ee, aY, ef, aZ, cc, cd, ce, cf, cg, eg, eh, ei int32
	var ej, ek, el, K, em, en, eo, au, ep, av, eq, V, W, er, es, ch int32
	var ci, aw, ax, et, X, eu, ev, ew, ex, ey, Y, ez, eA, eB, eC, eD int32
	var Z, cj, ck, cl, cm, eE, eF, eG, eH, eI, eJ, eK, ay, eL, cn, eM int32
	var eN, eO, aa, ab, az, aA, eP, co, eQ, cp, eR, eS, a0, eT, ac, eU int32
	var eV, cq, eW, ad, eX, aB, a1, eY, cr, eZ, e0, a2, e1, e2, a3, a4 int32
	var a5, a6, e3, e4, e5, e6, e7, e8, ae, e9, fa, fb, a7, fc, aC, fd int32
	var fe, aD, ff, cs, fg, fh, ct, a8, a9, aE, ba, bb, fi, aF, bc, bd int32
	var be, bf, bg, bh, bi, bj, fj, fk, fl, cu, bk, bl, bm, bn, bo, bp int32
	var bq, br, fm, fn, aG, fo, fp, fq, cv, bs, bt, bu, bv, bw, bx, by int32
	var bz, fr, fs, aH, ft, fu, fv, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var fw, fx, bJ, fy, fz, fA, k, l, n, o, p, q, r, s, t, u int32
	var fB, fC, fD, fE, fF, fG, v, fH, fI, fJ int32
	B = 0
	cw = m.G1
	if cw == 2 {
		goto m
	}
	D = l0
	g = l1
	L = l2
	bK = B
	aI = B
	bL = B
	aJ = B
	h = B
	w = B
	i = B
n:
	cL = m.G1
	if cL == 2 {
		goto o
	}
	d = B
p:
	cS = m.G1
	if cS == 0 {
		goto q
	}
	af = bK
	x = bL
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	ag = af
	j = aI
	C = aJ
t:
	cV = m.G1
	bN = 0
	if base.B2i32(cV == bN)|base.B2i32(d == bN) != 0 {
		goto u
	}
	c = L
v:
	cY = m.G1
	if cY != 0 {
		goto w
	}
	ah = base.B2i32(D != 3)
x:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
	aK = ah
	y = ag
z:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	ai = aK
B:
	dw = m.G1
	if dw == 0 {
		goto C
	}
	aj = ai
D:
	dx = m.G1
	if dx|aj != 0 {
		goto E
	}
	N = y >> 1
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	bX = aj
H:
	bY = bX
	e = N
I:
	dC = m.G1
	if dC == 0 {
		goto J
	}
	z = bY
	G = g
	Q = j
	H = C
	al = h
	R = w
	I = i
K:
	dD = m.G1
	if dD == 0 {
		goto L
	}
	S = al
M:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	av = R
O:
	eq = m.G1
	if eq|av == 0 {
		a8 = z
		a9 = c
		aE = Q
		ba = S
		bb = av
		goto h
	}
	V = S
	W = av
P:
	er = m.G1
	if er == 0 {
		goto Q
	}
	aw = z
	ax = Q
R:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	aC = aw
T:
	fd = m.G1
	if fd == 0 {
		goto U
	}
	aD = c
V:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	ct = ax
X:
	a8 = aC
	a9 = aD
	aE = ct
	ba = V
	bb = W
h:
	fi = m.G1
	if fi == 0 {
		goto Y
	}
	aF = a8
	bc = G
	bd = a9
	be = e
	bf = aE
	bg = H
	bh = ba
	bi = bb
	bj = I
Z:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	fl = m.G1
	if fl == 0 {
		goto ac
	}
	cu = aF
	bk = bc
	bl = bd
	bm = be
	bn = bf
	bo = bg
	bp = bh
	bq = bi
	br = bj
ad:
	fm = m.G1
	if fm == 0 {
		goto ae
	}
	aG = cu
af:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 7) != 0 {
		goto ag
	}
ah:
	fq = m.G1
	if fq == 0 {
		goto ai
	}
	cv = aG
	bs = bk
	bt = bl
	bu = bm
	bv = bn
	bw = bo
	bx = bp
	by = bq
	bz = br
aj:
	fr = m.G1
	if fr == 0 {
		goto ak
	}
	aH = cv
al:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	fv = m.G1
	if fv == 0 {
		goto ao
	}
	bA = aH
	bB = bs
	bC = bt
	bD = bu
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bz
i:
	fw = m.G1
	if fw == 0 {
		goto ap
	}
	bJ = bA
aq:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
as:
	fA = m.G1
	if fA == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 40
	cA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = cB
	g = cK
	L = cC
	bK = cD
	aI = cE
	bL = cF
	aJ = cG
	h = cH
	w = cI
	i = cJ
	goto n
a:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = u
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 40
	m.StepsLeft = b
	return 0
o:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	d = cR
	goto p
q:
	cT = m.G0
	bM = cT - 16
	m.G0 = bM
	af = base.B2i32(4 <= uint32(D))
	x = bM
	goto r
s:
	if af != 0 {
		aF = D
		bc = g
		bd = L
		be = af
		bf = aI
		bg = aJ
		bh = h
		bi = w
		bj = i
		goto Z
	}
	ag = 16
	j = x + 12
	C = x + 8
	goto t
u:
	m.StepsLeft = b - 1
	cW = Fn2238(m, L, D, g, j, C)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = D
		l = g
		n = L
		o = ag
		p = j
		q = C
		r = h
		s = w
		t = i
		u = 0
		goto a
	}
	c = cW
	goto v
w:
	ah = D
	goto x
y:
	if ah != 0 {
		bY = ah
		e = ag
		goto I
	}
	bO = g + 8
	c0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	aK = bO
	y = c0
	goto z
A:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	E = y
av:
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	bP = 0
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	aL = E
az:
	di = m.G1
	bR = 0
	if base.B2i32(di == bR)|base.B2i32(bP == bR) != 0 {
		goto aA
	}
aB:
	dk = m.G1
	if dk == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = 1
	dv = m.G1
	if dv == bU {
		k = aK
		l = g
		n = c
		o = y
		p = j
		q = C
		r = h
		s = w
		t = i
		u = bU
		goto a
	}
	ai = aM
	goto B
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	E = c8
	goto av
aD:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bS
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bT
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aL
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bT
	aM = 0
	goto c
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bP = df
	goto ax
ay:
	if E&1 != 0 {
		goto aE
	}
	if E == 0 {
		goto d
	}
	if E&2 != 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if bQ&31 != 10 {
		goto d
	}
	aM = base.B2i32(bQ&8192 == 0)
	goto c
aE:
	aM = int32(uint32(E) >> 31)
	goto c
d:
	dh = *(*int32)(unsafe.Add(a, _consts[11]))
	aL = dh
	goto az
aA:
	bS = 0
	m.StepsLeft = b - 1
	Fn1016(m, aL, 16811042, bS)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aD
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if ai != 0 {
		cu = ai
		bk = g
		bl = c
		bm = y
		bn = j
		bo = C
		bp = h
		bq = w
		br = i
		goto ad
	}
	aj = base.B2i32(y&1 == 0)
	goto D
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 2) != 0 {
		goto aF
	}
	bV = y
aG:
	N = bV
	goto F
aF:
	m.StepsLeft = b - 1
	dz = Fn2680(m, y)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = aj
		l = g
		n = c
		o = y
		p = j
		q = C
		r = h
		s = w
		t = i
		u = 2
		goto a
	}
	bV = dz
	goto aG
G:
	bW = base.B2i32(N == 0)
	if N == 0 {
		cv = bW
		bs = g
		bt = c
		bu = N
		bv = j
		bw = C
		bx = h
		by = w
		bz = i
		goto aj
	}
	bX = bW
	goto H
J:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = ak + O
	if uint32(P) < uint32(O) {
		bA = ak
		bB = O
		bC = c
		bD = e
		bE = j
		bF = P
		bG = h
		bH = w
		bI = i
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(aN) < uint32(P) {
		bA = ak
		bB = O
		bC = c
		bD = e
		bE = j
		bF = P
		bG = h
		bH = aN
		bI = i
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b0 = 2
	z = ak
	G = O
	Q = b0
	H = P
	al = base.B2i32(bZ == b0)
	R = aN
	I = bZ
	goto K
L:
	if al != 0 {
		V = al
		W = R
		goto P
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	S = dE
	goto M
N:
	am = 0
	dG = m.G1
	if dG == 2 {
		goto aH
	}
	A = I
	an = S
	aO = R
	b1 = am
	ao = am
	aP = am
aI:
	dR = m.G1
	if dR == 2 {
		goto aJ
	}
	aQ = am
aK:
	dY = m.G1
	if dY != 0 {
		goto aL
	}
	ap = base.B2i32(A == 0)
aM:
	dZ = m.G1
	if dZ == 0 {
		goto aN
	}
	aT = ap
	aU = ao
aO:
	d2 = m.G1
	b5 = 0
	if base.B2i32(d2 == b5)|base.B2i32(aQ == b5) != 0 {
		goto aP
	}
	F = A
aQ:
	d5 = m.G1
	if d5 == 0 {
		goto aR
	}
	T = aT
	ar = aU
aS:
	d6 = m.G1
	if d6 == 0 {
		goto aT
	}
	U = ar
	aV = aP
aU:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aQ == 1) != 0 {
		goto aV
	}
	as = T
aW:
	ec = m.G1
	if ec == 0 {
		goto aX
	}
	aW = as
	aX = U
j:
	ed = m.G1
	if ed != 0 {
		goto aY
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b8 == 0 {
		goto aZ
	}
	b9 = b8
	ca = F + 4
a0:
	at = b9
	cb = ca
a1:
	ee = m.G1
	if ee == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ep = m.G1
	if ep == 1 {
		k = z
		l = G
		n = c
		o = e
		p = Q
		q = H
		r = S
		s = R
		t = I
		u = 3
		goto a
	}
	av = au
	goto O
aH:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 24
	dK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	dM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(J)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	A = dL
	an = dQ
	aO = dM
	b1 = dN
	ao = dO
	aP = dP
	goto aI
k:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = cg
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cc
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cf
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	au = 0
	goto b
aJ:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aQ = dX
	goto aK
aL:
	ap = b1
	goto aM
aN:
	if ap != 0 {
		aR = ap
		aS = ao
		goto e
	}
	b2 = A & 3
	if b2 != 0 {
		aR = b2
		aS = ao
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	d0 = base.B2i32(aq&31 != 5)
	if aq&31 != 5 {
		aR = d0
		aS = aq
		goto e
	}
	b3 = A + 12
	if aq&8192 != 0 {
		goto a3
	}
	b4 = b3
a4:
	at = b4
	cb = A + 8
	goto a1
e:
	aT = aR
	aU = aS
	goto aO
a3:
	d1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = d1
	goto a4
aP:
	m.StepsLeft = b - 1
	d3 = Fn1043(m, A, 17112008)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		cc = A
		cd = aT
		ce = aU
		cf = aP
		cg = 0
		goto k
	}
	F = d3
	goto aQ
aR:
	b6 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	T = b6
	ar = base.B2i32(b6 == 2)
	goto aS
aT:
	if ar != 0 {
		aW = T
		aX = ar
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	U = d8
	aV = d7
	goto aU
aV:
	m.StepsLeft = b - 1
	ea = Fn2181(m, T, U, aV)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eb = m.G1
	if eb == b7 {
		cc = F
		cd = T
		ce = U
		cf = aV
		cg = b7
		goto k
	}
	as = ea
	goto aW
aX:
	if as != 0 {
		aW = as
		aX = U
		goto j
	}
	au = 0
	goto b
aY:
	b9 = aW
	ca = aX
	goto a0
aZ:
	au = 0
	goto b
a2:
	aY = 0
	if at == aY {
		aZ = aY
		goto l
	}
	if uint32(an) < uint32(at) {
		aZ = aY
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(cb)))
	aZ = base.B2i32(uint32(an+aO) <= uint32(at+ef))
l:
	au = aZ
	goto b
Q:
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if es == 0 {
		a8 = z
		a9 = c
		aE = Q
		ba = V
		bb = W
		goto h
	}
	ch = base.I32_div_u_s(z, e)
	ci = (e*3 + 13) * (base.B2i32(e*ch != z) + ch)
	aw = ci + (z - base.B2i32(z != 0))
	ax = ci
	goto R
S:
	X = 0
	eu = m.G1
	if eu == 2 {
		goto a5
	}
	Z = aw
	cj = X
	ck = X
	cl = X
	cm = X
a6:
	eE = m.G1
	if eE == 2 {
		goto a7
	}
	ay = X
a8:
	eL = m.G1
	if eL == 0 {
		goto a9
	}
	aa = cj
	ab = ck
	az = cl
	aA = cm
ba:
	eP = m.G1
	if aa != 0 {
		goto bb
	}
	co = 1
bc:
	if co != 0 {
		goto bd
	}
	ac = Z
be:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(ay == 1) != 0 {
		goto bf
	}
	ad = aa
bg:
	eX = m.G1
	if eX == 0 {
		goto bh
	}
	aB = ac
	a1 = ab
bi:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(ay == 2) != 0 {
		goto bj
	}
	a2 = aB
bk:
	e1 = m.G1
	if e1 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fc = m.G1
	if fc == 1 {
		k = aw
		l = G
		n = c
		o = e
		p = ax
		q = H
		r = V
		s = W
		t = I
		u = 4
		goto a
	}
	aC = a7
	goto T
a5:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 20
	ey = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(Y)))
	eA = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = ez
	cj = eD
	ck = eA
	cl = eB
	cm = eC
	goto a6
g:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = a6
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aA
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	a7 = 0
	goto f
a7:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ay = eK
	goto a8
a9:
	cn = Z + 13
	m.StepsLeft = b - 1
	eM = Fn1448(m, cn)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	eO = *(*int32)(unsafe.Add(a, _consts[56]))
	aa = base.B2i32(eM == 0)
	ab = cn
	az = eN
	aA = eO
	goto ba
bb:
	co = eP
	goto bc
bd:
	eQ = m.G1
	cp = 0
	if base.B2i32(eQ == cp)|base.B2i32(ay == cp) != 0 {
		goto bm
	}
	a0 = Z
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	ac = a0
	goto be
bm:
	m.StepsLeft = b - 1
	eR = Fn1440(m, az, aA, 5, ab)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		a3 = Z
		a4 = aa
		a5 = ab
		a6 = 0
		goto g
	}
	a0 = eR
	goto bn
bo:
	a7 = a0
	goto f
bf:
	m.StepsLeft = b - 1
	eV = Fn1440(m, az, aA, 8197, 20)
	a = m.M
	b = m.StepsLeft
	cq = 1
	eW = m.G1
	if eW == cq {
		a3 = ac
		a4 = aa
		a5 = ab
		a6 = cq
		goto g
	}
	ad = eV
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = ac
	aB = ac + 1
	a1 = ad + 12
	goto bi
bj:
	cr = 1
	m.StepsLeft = b - 1
	eZ = Fn1544(m, aB, cr)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == cr {
		a3 = aB
		a4 = ad
		a5 = a1
		a6 = 2
		goto g
	}
	a2 = eZ
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(e2)
	a7 = ad
	goto f
U:
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = fe
	goto V
W:
	cs = 1
	m.StepsLeft = b - 1
	fg = Fn2185(m, aC, e, aD, H, G, cs)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == cs {
		k = aC
		l = G
		n = aD
		o = e
		p = ax
		q = H
		r = V
		s = W
		t = I
		u = 5
		goto a
	}
	ct = fg
	goto X
Y:
	m.G0 = x + 16
	m.StepsLeft = b
	return aE
aa:
	m.StepsLeft = b - 1
	Fn4903(m, aF, 0, 3)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		k = aF
		l = bc
		n = bd
		o = be
		p = bf
		q = bg
		r = bh
		s = bi
		t = bj
		u = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fn = *(*int32)(unsafe.Add(a, _consts[12]))
	aG = fn
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1016(m, aG, 16914597, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		k = aG
		l = bk
		n = bl
		o = bm
		p = bn
		q = bo
		r = bp
		s = bq
		t = br
		u = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	fs = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = fs
	goto al
am:
	m.StepsLeft = b - 1
	Fn1016(m, aH, 16913640, x)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		k = aH
		l = bs
		n = bt
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	fx = *(*int32)(unsafe.Add(a, _consts[12]))
	bJ = fx
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1016(m, bJ, 16914371, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = bJ
		l = bB
		n = bC
		o = bD
		p = bE
		q = bF
		r = bG
		s = bH
		t = bI
		u = 9
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2300(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a3, a4, a5, a6, a7, q, a8, a9, ba, bb, bc, c, an, x, r int32
	var ao, bd, be, bf, bg, bh, bi, bj, i, bk, bl, ap, bm, L, s, bn int32
	var N, aq, ar, bo, y, bp, as, z, bq, br, bs, bt, bu, A, bv, bw int32
	var bx, by, B, O, at, au, bz, bA, bB, bC, bD, bE, bF, av, bG, bH int32
	var bI, P, Q, bJ, aw, bK, bL, ax, bM, bN, bO, bP, bQ, bR, bS, C int32
	var bT, bU, bV, ay, bW, g, bX, az, bY, bZ, aA, R, d, S, aB, b0 int32
	var f, T, aC, aD, aE, U, aF, V, aG, W, aH, X, aI, Y, aJ, Z int32
	var aa, aK, b1, aL, b2, D, E, b3, aM, ab, b4, b5, aN, b6, t, b7 int32
	var u, b8, b9, aO, ca, cb, ac, cc, F, ad, ae, cd, af, ce, cf, cg int32
	var ch, ci, ag, cj, ck, cl, G, aP, aQ, cm, cn, co, cp, cq, cr, cs int32
	var ah, ct, cu, cv, H, ai, cw, aR, cx, cy, e, cz, cA, cB, aS, cC int32
	var cD, aT, cE, aU, aV, aW, cF, cG, cH, cI, cJ, cK, aj, cL, cM, cN int32
	var aX, cO, aY, ak, j, I, cP, cQ, J, cR, cS, K, cT, aZ, al, cU int32
	var cV, cW, v, cX, am, cY, a0, cZ, c0, a1, a2, c1, k, l, n, o int32
	var p, c2, c3, c4, c5, c6, c7, w, c8, c9, da int32
	h = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	an = h
	x = h
	r = h
	ao = h
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	i = h
i:
	bk = m.G1
	if bk == 0 {
		goto j
	}
	L = an
	s = ao
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	y = L
m:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(i == as) != 0 {
		goto n
	}
	g = r
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	D = y
	E = x
q:
	b3 = m.G1
	if D != 0 {
		goto r
	}
	aM = 1
s:
	if aM != 0 {
		goto t
	}
	u = D
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ac = E
y:
	cc = m.G1
	if cc == 0 {
		ak = u
		j = ac
		I = g
		goto b
	}
	F = u
	ad = ac
	ae = g
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	aY = ad
B:
	ak = F
	j = aY
	I = ae
b:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	J = c
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	K = ak
F:
	cT = m.G1
	if K != 0 {
		goto G
	}
	aZ = 1
H:
	if aZ != 0 {
		goto I
	}
	am = K
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	a1 = j
L:
	a2 = a1
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = a8
	an = a9
	x = bc
	r = bb
	ao = ba
	goto g
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = bj
	goto i
j:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	bm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	L = bm
	s = ap
	goto k
l:
	if L != 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(c)))
		y = bo << 3
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 1073741823 < uint32(N) {
		F = N
		ad = x
		ae = r
		goto z
	}
	aq = 1
	ar = N << (uint(aq) % 32)
	ak = ar
	j = ar | aq
	I = r
	goto b
n:
	z = 0
	bq = m.G1
	if bq == 2 {
		goto O
	}
	B = z
	O = y
	at = z
	au = z
P:
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	av = z
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	P = at
	Q = au
T:
	bJ = m.G1
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(av == aw) != 0 {
		goto U
	}
	ax = B
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		k = c
		l = y
		n = x
		o = r
		p = 0
		goto a
	}
	g = ay
	goto o
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bv
	O = bw
	at = by
	au = bx
	goto P
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	ay = 0
	goto c
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = bF
	goto R
S:
	bH = *(*int32)(unsafe.Add(a, _consts[16]))
	bI = *(*int32)(unsafe.Add(a, _consts[56]))
	P = bI
	Q = bH
	goto T
U:
	m.StepsLeft = b - 1
	bK = Fn3998(m, P, B, O, Q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto X
	}
	ax = bK
	goto V
W:
	ay = ax
	goto c
p:
	az = g + 12
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bY&32 != 0 {
		goto Y
	}
	aA = az
Z:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 0 {
		goto aa
	}
	aL = R
ab:
	b2 = *(*int32)(unsafe.Add(a, _consts[57]))
	D = b2
	E = aL
	goto q
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bZ
	goto Z
aa:
	d = aA + R<<3 - 8
	S = h
	aB = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = *(*int32)(unsafe.Add(a, uint32(S+b0)))
	T = f & 15
	if uint32(T) < 10 {
		goto ad
	}
	aC = T + 87
ae:
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(aC)
	aD = int32(uint32(f) >> 28)
	if uint32(f) < 2684354560 {
		goto af
	}
	aE = aD + 87
ag:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aE)
	U = int32(uint32(f)>>4) & 15
	if uint32(U) < 10 {
		goto ah
	}
	aF = U + 87
ai:
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(aF)
	V = int32(uint32(f)>>8) & 15
	if uint32(V) < 10 {
		goto aj
	}
	aG = V + 87
ak:
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(aG)
	W = int32(uint32(f)>>12) & 15
	if uint32(W) < 10 {
		goto al
	}
	aH = W + 87
am:
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(aH)
	X = int32(uint32(f)>>16) & 15
	if uint32(X) < 10 {
		goto an
	}
	aI = X + 87
ao:
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(aI)
	Y = int32(uint32(f)>>20) & 15
	if uint32(Y) < 10 {
		goto ap
	}
	aJ = Y + 87
aq:
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(aJ)
	Z = int32(uint32(f)>>24) & 15
	if uint32(Z) < 10 {
		goto ar
	}
	aa = Z + 87
as:
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(aa)
	aK = aB + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aK) < uint32(b1) {
		d = d - 8
		S = S + 4
		aB = aK
		goto ac
	}
	aL = aa
	goto ab
ad:
	aC = T | 48
	goto ae
af:
	aE = aD | 48
	goto ag
ah:
	aF = U | 48
	goto ai
aj:
	aG = V | 48
	goto ak
al:
	aH = W | 48
	goto am
an:
	aI = X | 48
	goto ao
ap:
	aJ = Y | 48
	goto aq
ar:
	aa = Z | 48
	goto as
r:
	aM = b3
	goto s
t:
	ab = D
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 1) != 0 {
		goto au
	}
	t = ab
av:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
ax:
	u = t
	goto u
au:
	m.StepsLeft = b - 1
	b5 = Fn4342(m, 16828271, 4)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b6 = m.G1
	if b6 == aN {
		k = c
		l = ab
		n = E
		o = g
		p = aN
		goto a
	}
	t = b5
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[57])) = t
	if t == 0 {
		ab = t
		goto at
	}
	goto ax
v:
	*(*int32)(unsafe.Add(a, uint32(s))) = 33
	goto w
x:
	aO = 1
	m.StepsLeft = b - 1
	ca = Fn5050(m, g, u, aO, s)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aO {
		k = c
		l = u
		n = E
		o = g
		p = 2
		goto a
	}
	ac = ca
	goto y
A:
	af = 0
	ce = m.G1
	if ce == 2 {
		goto ay
	}
	G = F
	aP = af
	aQ = af
az:
	cm = m.G1
	if cm == 2 {
		goto aA
	}
	ah = af
aB:
	ct = m.G1
	if ct == 0 {
		goto aC
	}
	H = aP
	ai = aQ
aD:
	cw = m.G1
	aR = 0
	if base.B2i32(cw == aR)|base.B2i32(ah == aR) != 0 {
		goto aE
	}
	e = H
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
aH:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ah == 1) != 0 {
		goto aI
	}
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		k = c
		l = F
		n = ad
		o = ae
		p = 3
		goto a
	}
	aY = aX
	goto B
ay:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	G = cj
	aP = cl
	aQ = ck
	goto az
e:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aW
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aX = 0
	goto d
aA:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ah = cs
	goto aB
aC:
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	H = cv
	ai = cu
	goto aD
aE:
	m.StepsLeft = b - 1
	cx = Fn1440(m, H, ai, 10, 20)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aV = H
		aW = 0
		goto e
	}
	e = cx
	goto aF
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cA&-253953 | 57344
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cC = m.G1
	if cC == aS {
		aV = e
		aW = aS
		goto e
	}
	goto aJ
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&16384 != 0 {
		goto aL
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = G
	aU = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aU
	aX = e
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT&-229377 | 32768
	aU = G
	goto aM
C:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	J = base.B2i32(cQ != 1)
	goto D
E:
	if J != 0 {
		a2 = j
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, _consts[58]))
	K = cS
	goto F
G:
	aZ = cT
	goto H
I:
	al = K
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 4) != 0 {
		goto aO
	}
	v = al
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
aR:
	am = v
	goto J
aO:
	m.StepsLeft = b - 1
	cV = Fn4342(m, 16884223, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = J
		l = al
		n = j
		o = I
		p = 4
		goto a
	}
	v = cV
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[58])) = v
	if v == 0 {
		al = v
		goto aN
	}
	goto aR
K:
	a0 = 0
	m.StepsLeft = b - 1
	cZ = Fn5050(m, j, am, a0, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = J
		l = am
		n = j
		o = I
		p = 5
		goto a
	}
	a1 = cZ
	goto L
N:
	m.G0 = s + 16
	m.StepsLeft = b
	return a2
}
func Fn2318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, n, e int32
	var Q, R, S, T, U, aO, aP, aQ, aR, aS, aT, aU, V, aV, W, X int32
	var aW, aX, Y, w, x, r, s, y, aY, Z, o, t, aZ, z, u, A int32
	var c, j, a0, B, C, a1, D, p, a2, E, a3, aa, a4, ab, a5, a6 int32
	var a7, ac, ad, a8, f, k, ae, a9, af, ag, ba, bb, bc, bd, be, ah int32
	var bf, bg, F, ai, bh, bi, bj, bk, bl, bm, bn, aj, bo, bp, v, bq int32
	var G, H, br, ak, bs, bt, bu, bv, bw, bx, by, bz, al, bA, bB, bC int32
	var bD, bE, am, an, ao, I, bF, ap, J, K, bG, g, bH, aq, ar, bI int32
	var bJ, as, L, N, bK, bL, O, at, bM, au, av, aw, P, bN, ax, ay int32
	var az, q, aA, aB, l, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX int32
	i = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	n = l0
	e = l1
	Q = i
	R = i
	S = i
	T = i
	U = i
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	V = i
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	w = Q
	x = R
	r = S
	s = T
	y = U
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	o = w
	t = x
m:
	aZ = m.G1
	if aZ|t == 0 {
		goto n
	}
	a9 = m.G1
	af = 0
	if base.B2i32(a9 == af)|base.B2i32(V == af) != 0 {
		goto o
	}
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	am = o
	an = t
	ao = r
	I = s
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	ap = an
t:
	J = ap
	K = I
d:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	aB = K
v:
	l = aB
a:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aH
	e = aN
	Q = aI
	R = aJ
	S = aK
	T = aL
	U = aM
	goto g
x:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 28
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
	V = aU
	goto i
j:
	W = m.G0
	X = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if aW&4 != 0 {
		goto y
	}
	Y = X
z:
	w = Y
	x = base.B2i32(e == 0)
	r = W
	s = X
	y = W
	goto k
y:
	aX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Y = aX
	goto z
l:
	if x != 0 {
		l = s
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w+56)))
	o = Z
	t = base.B2i32(1073741824 <= uint32(Z))
	goto m
n:
	z = o << 2
	u = r - (z+15)&-16
	m.G0 = u
	if z != 0 {
		goto A
	}
B:
	A = e
	c = e
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch a0 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		l = j
		goto a
	default:
		f = c
		k = j
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ae != 0 {
		A = f
		c = ae
		goto C
	}
	J = f
	K = k
	goto d
A:
	base.MemoryFill(m, u, int32(0), z)
	goto B
D:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if a6&8 != 0 {
		l = j
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(u+a7<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a8 = base.B2i32(ac < ad)
	if ac < ad {
		am = A
		an = a8
		ao = c
		I = j
		goto r
	}
	f = A
	k = j
	goto b
E:
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if B == 69 {
		goto F
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[59]))))
	if C == 0 {
		f = c
		k = C
		goto b
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[60]))))
	D = a1 + 17116704
	p = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a2 == 79 {
		goto H
	}
	E = p + 4
	if C<<2 != E {
		D = D + 1
		p = E
		goto G
	}
	f = c
	k = E
	goto b
F:
	J = c
	K = j
	goto d
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aa = *(*int32)(unsafe.Add(a, uint32(p+a3)))
	if aa == 0 {
		f = c
		k = p
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ab = u + a4<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
	f = c
	k = p
	goto b
o:
	ag = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	F = 4
	ai = ag
J:
	bh = m.G1
	if bh == 2 {
		goto K
	}
	aj = ag
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	G = F
	H = ai
N:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(aj == ak) != 0 {
		goto O
	}
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
R:
	bD = m.G1
	if bD == 1 {
		goto x
	}
	goto p
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	F = bf
	ai = bg
	goto J
S:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = H
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	goto R
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aj = bn
	goto L
M:
	bp = m.G0
	v = bp - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	G = bq
	H = v
	goto N
O:
	m.StepsLeft = b - 1
	Fn1016(m, G, 16898163, H)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if e == ao {
		l = I
		goto a
	}
	ap = am
	goto t
u:
	g = e
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if bH != 2 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[59]))))
	if ar == 0 {
		goto e
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[60]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	as = bJ + 168
	L = bI + 17116704
	N = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch bK - 67 {
	case 0:
		goto V
	default:
	case 12:
		goto W
	}
c:
	ax = N + 4
	if ax != ar<<2 {
		L = L + 1
		N = ax
		goto U
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	az = 4
	q = *(*int32)(unsafe.Add(a, uint32(g+az)))
	*(*int32)(unsafe.Add(a, uint32(ay+az))) = q
	if q != 0 {
		goto X
	}
Y:
	aA = 1
	if g == J {
		l = aA
		goto a
	}
	if q != 0 {
		g = q
		goto T
	}
	aB = aA
	goto v
V:
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bN - 1
	goto c
W:
	bL = *(*int32)(unsafe.Add(a, uint32(g+24)))
	O = *(*int32)(unsafe.Add(a, uint32(N+bL)))
	at = O + 28
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bM - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(O+8)))
	aw = 4
	P = *(*int32)(unsafe.Add(a, uint32(O+aw)))
	*(*int32)(unsafe.Add(a, uint32(av+aw))) = P
	if P == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P+8))) = av
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ay
	goto Y
w:
	m.G0 = y
	m.StepsLeft = b
	return l
}
func Fn2323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, d, j, k, f, l, al, am, an, n, o, bc, bd, be, bf, bg int32
	var bh, bi, i, bj, bk, p, W, ao, A, b, q, bl, bm, ap, bn, J int32
	var D, bo, aq, bp, ar, bq, br, bs, bt, bu, bv, bw, X, bx, by, bz int32
	var bA, bB, bC, bD, as, bE, bF, Y, at, K, bG, au, bH, bI, av, bJ int32
	var bK, bL, bM, bN, bO, aw, bP, bQ, bR, bS, bT, Z, bU, aa, bV, ax int32
	var ab, L, bW, ay, bX, az, bY, E, bZ, aA, aB, aC, aD, b0, N, O int32
	var P, Q, b1, aE, b2, b3, ac, b4, aF, aG, aH, b5, b6, B, C, F int32
	var aI, aJ, b7, G, H, I, b8, b9, ca, ad, cb, cc, R, cd, S, T int32
	var ce, cf, cg, aK, aL, ch, aM, aN, aO, aP, ci, cj, ae, U, af, ag int32
	var ah, ai, aj, ck, cl, cm, cn, V, aQ, aR, ak, aS, aT, aU, co, cp int32
	var cq, aV, cr, aW, h, cs, r, s, t, u, v, w, x, y, ct, cu int32
	var cv, cw, cx, cy, g, cz, cA, cB int32
	z = 0
	aX = m.G1
	if aX == 2 {
		goto d
	}
	d = l0
	j = l1
	k = l2
	f = l3
	l = l4
	al = z
	am = z
	an = z
	n = z
	o = z
e:
	bc = m.G1
	if bc == 2 {
		goto f
	}
	i = z
g:
	bj = m.G1
	if bj == 0 {
		goto h
	}
	A = al
	b = am
	q = an
i:
	bl = m.G1
	if bl == 0 {
		goto j
	}
	J = k
	D = A
k:
	bo = m.G1
	if D != 0 {
		goto l
	}
	aq = 1
m:
	if aq != 0 {
		goto n
	}
	ab = J
	L = D
o:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	E = L
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	aC = ab
	aD = E
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	N = aC
	O = aD
	P = q
	Q = n
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	ac = d
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	B = ac
	C = N
	F = O
	aI = P
	aJ = Q
y:
	b7 = m.G1
	if b7 == 0 {
		goto z
	}
	G = aI
	H = aJ
	I = o
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	ad = f
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	R = ad
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	S = C
	T = R
G:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	cg = m.G1
	if cg == 0 {
		goto J
	}
	aK = S
	aL = T
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	ae = B
	U = aK
	af = aL
	ag = F
	ah = G
	ai = H
	aj = I
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
O:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 5) != 0 {
		goto P
	}
Q:
	cn = m.G1
	if cn == 0 {
		goto R
	}
	V = ae
	aQ = U
	aR = af
	ak = ag
	aS = ah
	aT = ai
	aU = aj
S:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 6) != 0 {
		goto T
	}
	aV = V
U:
	cr = m.G1
	if cr != 0 {
		goto V
	}
	aW = base.B2i32(aV != 0)
W:
	h = aW
a:
	cs = m.G1
	if cs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 40
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a2
	j = bb
	k = a3
	f = a4
	l = a5
	al = a7
	am = a6
	an = a8
	n = a9
	o = ba
	goto e
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = y
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 40
	m.StepsLeft = c
	return 0
f:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	i = bi
	goto g
h:
	bk = m.G0
	p = bk - 48
	m.G0 = p
	W = 0
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	ao = p + 16
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ao
	A = W
	b = p
	q = ao
	goto i
j:
	switch k {
	case 0:
	case 1:
		aC = k
		aD = A
		goto s
	case 2, 3:
		B = d
		C = k
		F = A
		aI = q
		aJ = n
		goto y
	default:
		ae = d
		U = k
		af = f
		ag = A
		ah = q
		ai = n
		aj = o
		goto M
	}
	if l != 0 {
		V = d
		aQ = k
		aR = f
		ak = A
		aS = q
		aT = n
		aU = o
		goto S
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ap = bm + 52
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	J = ap
	D = bn
	goto k
l:
	aq = bo
	goto m
n:
	bp = m.G1
	ar = 0
	if base.B2i32(bp == ar)|base.B2i32(i == ar) != 0 {
		goto Y
	}
	aa = J
Z:
	bV = m.G1
	if bV != 0 {
		goto aa
	}
	ax = aa >> 1
ab:
	ab = aa
	L = ax
	goto o
Y:
	bq = m.G1
	if bq == 2 {
		goto ac
	}
	X = d
ad:
	bx = m.G1
	if bx == 2 {
		goto ae
	}
	as = 0
af:
	bE = m.G1
	if bE == 0 {
		goto ag
	}
	K = X
ah:
	bG = m.G1
	au = 0
	if base.B2i32(bG == au)|base.B2i32(as == au) != 0 {
		goto ai
	}
	av = K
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
		r = d
		s = J
		t = f
		u = D
		v = q
		w = n
		x = o
		y = 0
		goto b
	}
	aa = Z
	goto Z
ac:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	X = bw
	goto ad
al:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aw
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = K
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aw
	Z = 0
	goto c
ae:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	as = bD
	goto af
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(X+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(bF - -64)))
	if !(0 <= Y+1073741824) {
		K = Y
		goto ah
	}
	at = 1
	Z = Y<<(uint(at)%32) | at
	goto c
ai:
	m.StepsLeft = c - 1
	bH = Fn360(m, K)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto al
	}
	av = bH
	goto aj
ak:
	Z = av
	goto c
aa:
	ax = D
	goto ab
p:
	ay = 0
	m.StepsLeft = c - 1
	bX = Fn2244(m, d, L, -1, 17, ay, ay)
	a = m.M
	c = m.StepsLeft
	az = 1
	bY = m.G1
	if bY == az {
		r = d
		s = ab
		t = f
		u = L
		v = q
		w = n
		x = o
		y = az
		goto b
	}
	E = bX
	goto q
r:
	aA = j + 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aB
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = E
	h = 1
	goto a
t:
	N = b + 16
	O = 0
	P = b + 40
	Q = b + 44
	goto u
v:
	aE = 1
	m.StepsLeft = c - 1
	b2 = Fn2347(m, d, N, aE, f, l, 0, P, Q)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == aE {
		r = d
		s = N
		t = f
		u = O
		v = P
		w = Q
		x = o
		y = 2
		goto b
	}
	ac = b2
	goto w
x:
	if ac == 0 {
		h = O
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aF != 0 {
		aG = j + 12
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		*(*int32)(unsafe.Add(a, uint32(aH+4))) = aF
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(aG))) = b5
		b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b6+8))) = aH
		h = 1
		goto a
	}
	h = 1
	goto a
z:
	G = b + 16
	H = b + 40
	I = b + 44
	goto A
B:
	m.StepsLeft = c - 1
	b9 = Fn2347(m, B, G, C, f, l, 0, H, I)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		r = B
		s = C
		t = f
		u = F
		v = G
		w = H
		x = I
		y = 3
		goto b
	}
	ad = b9
	goto C
D:
	if ad == 0 {
		h = F
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = cc
	goto E
F:
	if R != 0 {
		aK = C
		aL = R
		goto K
	}
	S = base.B2i32(C == 2)
	T = b + 16
	goto G
H:
	m.StepsLeft = c - 1
	Fn2348(m, B, j, T, l, S)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		r = B
		s = S
		t = T
		u = F
		v = G
		w = H
		x = I
		y = 4
		goto b
	}
	goto I
J:
	h = 1
	goto a
L:
	aM = 1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aN == 0 {
		h = aM
		goto a
	}
	aO = j + 12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = aN
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cj+8))) = aP
	h = aM
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	goto O
P:
	m.StepsLeft = c - 1
	Fn1035(m, 16862497, b)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		r = ae
		s = U
		t = af
		u = ag
		v = ah
		w = ai
		x = aj
		y = 5
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = c - 1
	cp = Fn2254(m, V, j, l, 0)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		r = V
		s = aQ
		t = aR
		u = ak
		v = aS
		w = aT
		x = aU
		y = 6
		goto b
	}
	aV = cp
	goto U
V:
	aW = ak
	goto W
X:
	m.G0 = b + 48
	m.StepsLeft = c
	return h
}
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, g, A, B, k, o, T, U, V, W, X, Y, aU, aV, aW int32
	var aX, aY, aZ, a0, C, a1, a2, l, Z, a3, a4, D, E, aa, ab, n int32
	var F, r, e, s, t, a5, G, ac, H, u, v, a6, ad, ae, a7, a8 int32
	var h, a9, I, af, ag, w, x, ba, J, i, ah, y, ai, bb, aj, ak int32
	var K, bc, bd, al, am, an, L, ao, N, j, O, be, bf, ap, bg, aq int32
	var bh, p, P, bi, z, Q, bj, ar, bk, as, R, bl, S, bm, bn, bo int32
	var bp, at, au, av, aw, ax, bq, q, ay, az, aA, aB, aC, aD, br, bs int32
	var bt, bu, bv, bw, d, bx, by, bz int32
	f = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	g = l0
	A = l1
	B = l2
	k = l3
	o = l4
	T = f
	U = f
	V = f
	W = f
	X = f
	Y = f
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	C = f
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	n = T
	F = U
	r = V
	e = W
	s = X
	t = Y
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	u = n
	v = F
k:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(C == ad) != 0 {
		goto l
	}
	h = v
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	af = r
o:
	ag = u
	w = h
	x = af
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	L = k
	ao = ag
	N = w
	j = x
	O = s
r:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(C == 1) != 0 {
		goto s
	}
	aq = g
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 44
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
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aJ
	A = aT
	B = aK
	k = aL
	o = aM
	T = aN
	U = aO
	V = aP
	W = aQ
	X = aR
	Y = aS
	goto e
c:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aD
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 44
	m.StepsLeft = b
	return 0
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
	l = a2 - 16
	m.G0 = l
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l
	if a3&4 != 0 {
		goto v
	}
	D = Z
w:
	E = *(*int32)(unsafe.Add(a, uint32(D+32)))
	aa = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(E+8)))
	n = ab
	F = base.B2i32(uint32(ab) < uint32(aa+36))
	r = aa
	e = l
	s = D
	t = E
	goto i
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	D = a4
	goto w
j:
	if F == 0 {
		goto x
	}
	if uint32(n) <= 35 {
		goto y
	}
	H = n
z:
	u = H
	v = H + 12
	goto k
x:
	ag = n
	w = t
	x = r
	goto p
y:
	G = n
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = G << 1
	if uint32(G) < 18 {
		G = ac
		goto A
	}
	H = ac
	goto z
l:
	ae = 1
	m.StepsLeft = b - 1
	a7 = Fn1544(m, v, ae)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == ae {
		ay = k
		az = u
		aA = v
		aB = r
		aC = s
		aD = 0
		goto c
	}
	h = a7
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(s+32))) = h
	*(*int32)(unsafe.Add(a, uint32(h+8))) = u
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	af = I
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = x + 36
	J = 0
	i = w + x
	*(*int32)(unsafe.Add(a, uint32(i+16))) = J
	ah = 12
	y = i + ah
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	bb = *(*int32)(unsafe.Add(a, uint32(g+ah)))
	aj = bb + 56
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + ai
	*(*int32)(unsafe.Add(a, uint32(i+40))) = J
	*(*int64)(unsafe.Add(a, uint32(i+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(i+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+24))) = ak
	K = i + 44
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bd = bc & 240
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bd)
	if k != 0 {
		goto B
	}
	al = y
C:
	if o != 0 {
		goto D
	}
	am = y
E:
	if k != 0 {
		goto F
	}
	an = o
G:
	L = an
	ao = K
	N = al
	j = y
	O = J
	goto r
B:
	al = k
	goto C
D:
	am = o
	goto E
F:
	an = am
	goto G
s:
	m.StepsLeft = b - 1
	bf = Fn2338(m, g, e, B, N, L)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bg = m.G1
	if bg == ap {
		ay = L
		az = ao
		aA = N
		aB = j
		aC = O
		aD = ap
		goto c
	}
	aq = bf
	goto t
u:
	if aq == 0 {
		q = O
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p == 0 {
		goto b
	}
	P = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	z = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if bi&-2 == 2 {
		goto I
	}
	if z != 0 {
		P = z
		goto H
	}
b:
	bp = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if bp == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(at+4))) = j
	*(*int32)(unsafe.Add(a, uint32(j+8))) = at
	au = 1
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av == 0 {
		q = au
		goto a
	}
	aw = A + 12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = av
	*(*int32)(unsafe.Add(a, uint32(aw))) = j
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bq+8))) = ax
	q = au
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
I:
	if z != 0 {
		goto K
	}
L:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if bk&-2 != 2 {
		goto M
	}
	S = p
N:
	bm = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if bm != 71 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S+24)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if j != bo {
		goto b
	}
	q = 1
	goto a
K:
	Q = z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bj&-2 == 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if ar != 0 {
		Q = ar
		goto O
	}
	goto L
M:
	as = p
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(as+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if bl&-2 != 2 {
		as = R
		goto P
	}
	S = R
	goto N
J:
	q = 2
	goto a
}
func Fn2383(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, S, l, ad, ae, af, ag, ah, ai, T, U, V, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, i, aj, c, W, ak, al, am, r, s int32
	var j, X, a4, an, ao, a5, a6, y, z, Y, A, e, B, C, a7, ap int32
	var a8, a9, aq, ba, Z, bb, ar, t, u, v, p, as, at, au, w, bc int32
	var bd, be, bf, bg, av, bh, D, n, o, bi, bj, aw, bk, aa, bl, ab int32
	var bm, ax, bn, E, bo, bp, bq, ay, f, az, br, aA, aB, aC, x, k int32
	var ac, bs, bt, bu, F, G, H, bv, bw, bx, aD, by, aE, bz, I, J int32
	var K, L, N, O, P, Q, R, bA, bB, bC, bD, bE, bF, g, bG, bH int32
	var bI int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	S = l0
	l = l1
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	T = h
	U = h
	V = h
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	q = h
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	y = S
	z = ad
	Y = ae
	A = af
	e = ag
	B = ah
	C = ai
j:
	a7 = m.G1
	ap = 0
	if base.B2i32(a7 == ap)|base.B2i32(q == ap) != 0 {
		goto k
	}
	aq = y
l:
	ba = m.G1
	if ba != 0 {
		goto m
	}
	Z = base.B2i32(B <= 0)
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	ar = Z
	t = T
	u = U
	v = V
p:
	p = ar
	as = z
	at = Y
	au = A
	w = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto r
	}
	D = as
	n = at
	o = au
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	aa = D
u:
	bl = m.G1
	if bl != 0 {
		goto v
	}
	ab = base.B2i32(aa == 0)
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	E = ab
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	ay = o
A:
	f = E
	az = ay
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	F = f
	G = n
	H = az
D:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aD = F
F:
	by = m.G1
	if by == 0 {
		goto G
	}
d:
	bz = m.G1
	if bz == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aK
	l = aU
	ad = aL
	ae = aM
	af = aN
	ag = aO
	ah = aP
	ai = aQ
	T = aR
	U = aS
	V = aT
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = R
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = Q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 44
	m.StepsLeft = b
	return
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = a1
	goto h
i:
	a3 = m.G0
	i = a3 - 32
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj&8192 != 0 {
		goto J
	}
	c = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 128 <= uint32(c) {
		goto K
	}
	W = c
L:
	r = W
	s = W
	j = 0
b:
	X = 1
	a4 = (r<<(uint(X)%32) | X) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(i-j+19))) = uint8(a4)
	an = j ^ -1
	ao = S + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = a6
	z = j + X
	Y = an
	A = an + i + 20
	e = i
	B = s
	C = ao
	goto j
K:
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(c)
	ak = int32(uint32(c) >> 8)
	if uint32(c) < 16384 {
		r = ak
		s = c
		j = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ak)
	al = int32(uint32(c) >> 16)
	if uint32(c) < 2097152 {
		r = al
		s = c
		j = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(al)
	am = int32(uint32(c) >> 24)
	if uint32(c) < 268435456 {
		r = am
		s = c
		j = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(am)
	r = 0
	s = c
	j = 4
	goto b
J:
	W = int32(uint32(aj)>>15) & 127
	goto L
k:
	m.StepsLeft = b - 1
	a8 = Fn4020(m, y, A, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		I = y
		J = z
		K = Y
		L = A
		N = B
		O = T
		P = U
		Q = V
		R = 0
		goto a
	}
	aq = a8
	goto l
m:
	Z = aq
	goto n
o:
	if Z != 0 {
		goto d
	}
	ar = 0
	t = l + 8
	u = e + 32
	v = l + 16
	goto p
r:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bf&32 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	av = bg
N:
	bh = *(*int32)(unsafe.Add(a, uint32(av+p)))
	D = e + 20
	n = be
	o = bh
	goto s
M:
	av = t
	goto N
t:
	m.StepsLeft = b - 1
	bj = Fn3944(m, n, o, D)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bk = m.G1
	if bk == aw {
		I = p
		J = D
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = aw
		goto a
	}
	aa = bj
	goto u
v:
	ab = aa
	goto w
x:
	if ab == 0 {
		goto O
	}
P:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	E = bn
	goto y
O:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= ax {
		f = ax
		az = o
		goto B
	}
	goto P
z:
	m.StepsLeft = b - 1
	bp = Fn3947(m, n, o, E)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		I = p
		J = E
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = 2
		goto a
	}
	ay = bp
	goto A
C:
	if uint32(f) < 128 {
		x = f
		k = 0
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(f)
	aA = int32(uint32(f) >> 8)
	if uint32(f) < 16384 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+30)) = uint8(aA)
	aB = int32(uint32(f) >> 16)
	if uint32(f) < 2097152 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aB)
	aC = int32(uint32(f) >> 24)
	if uint32(f) < 268435456 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aC)
	x = 0
	k = 4
c:
	ac = 1
	bs = (x<<(uint(ac)%32) | ac) << (uint(k) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e-k+31))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	G = k + ac
	H = u + (k ^ -1)
	goto D
Q:
	x = aA
	k = 1
	goto c
R:
	x = aB
	k = 2
	goto c
S:
	x = aC
	k = 3
	goto c
E:
	m.StepsLeft = b - 1
	bw = Fn4020(m, F, H, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		I = p
		J = F
		K = G
		L = H
		N = w
		O = t
		P = u
		Q = v
		R = 3
		goto a
	}
	aD = bw
	goto F
G:
	aE = w - 1
	if aE != 0 {
		p = p + 4
		as = aD
		at = G
		au = H
		w = aE
		goto q
	}
	goto d
H:
	m.G0 = e + 32
	goto I
}
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aN, aO, aP, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, g, f, h, C, p, q, r, D, aj, ak, i, a3, a4, a5 int32
	var a6, a7, a8, a9, E, ba, bb, F, s, al, bc, bd, R, be, am, bf int32
	var S, an, j, bg, ao, bh, ap, t, bi, aq, bj, T, bk, ar, u, bl int32
	var as, bm, v, U, V, at, w, bn, au, bo, W, G, av, aw, x, H int32
	var y, z, ax, c, k, A, bp, bq, ay, az, B, br, aA, bs, X, aB int32
	var Y, l, bt, aC, aD, bu, bv, bw, I, J, Z, bx, K, aa, by, aE int32
	var bz, aF, aG, bA, n, L, N, bB, bC, aH, bD, O, bE, aI, aJ, aK int32
	var bF, bG, ab, P, ac, bH, Q, bI, bJ, bK, aL, ad, ae, bL, aM, bM int32
	var af, ag, ah, ai, bN, bO, bP, bQ, bR, bS, e, bT, bU, bV int32
	o = 0
	aN = m.G1
	if aN == 2 {
		goto r
	}
	g = l0
	f = l1
	h = l2
	C = l3
	p = l4
	q = l5
	r = l6
	D = l7
	aj = o
	ak = o
	i = o
s:
	a3 = m.G1
	if a3 == 2 {
		goto t
	}
	E = o
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	ax = o
	c = aj
	k = ak
	A = i
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	l = k
y:
	bt = m.G1
	aC = 0
	if base.B2i32(bt == aC)|base.B2i32(E == aC) != 0 {
		goto z
	}
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	L = f
	N = A
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(E == 1) != 0 {
		goto D
	}
	O = L
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	ab = O
	P = l
	ac = N
f:
	bH = m.G1
	if bH != 0 {
		goto G
	}
	Q = c + 28
H:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(E == 2) != 0 {
		goto I
	}
	aL = Q
J:
	ad = aL
	ae = P
g:
	bL = m.G1
	if bL == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 44
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aS
	f = a2
	h = aT
	C = aU
	p = aV
	q = aW
	r = aX
	D = aY
	aj = aZ
	ak = a0
	i = a1
	goto s
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ai
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ah
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 44
	m.StepsLeft = b
	return 0
t:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	E = a9
	goto u
v:
	bb = m.G0
	F = bb - 32
	m.G0 = F
	s = 1
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = s
	if g == 0 {
		y = s
		z = i
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if uint32(al) < 2 {
		y = s
		z = i
		goto b
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if bc&96 != 32 {
		y = s
		z = i
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+24)))
	R = *(*int32)(unsafe.Add(a, uint32(bd+al<<2-4)))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if be != 90 {
		y = s
		z = i
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if am != 0 {
		goto L
	}
	aw = i
M:
	x = 0
	H = aw
d:
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = x
	y = x
	z = H
b:
	ax = base.B2i32(f == 0)
	c = F
	k = y
	A = z
	goto w
L:
	bf = *(*int32)(unsafe.Add(a, uint32(R+24)))
	S = bf
	an = am
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch bg - 8 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		G = j
	}
e:
	av = an - 1
	if av != 0 {
		S = S + 4
		an = av
		goto N
	}
	aw = G
	goto M
P:
	U = *(*int32)(unsafe.Add(a, uint32(j+16)))
	V = base.B2i32(U == 0)
	if U == 0 {
		G = V
		goto e
	}
	at = 0
	w = U
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	switch bn - 10 {
	case 0, 20, 32, 41, 44, 52, 58, 69, 72, 82, 86, 98, 101, 113, 115, 123, 131, 133, 134:
		W = at
		goto i
	default:
	case 27:
		goto Q
	case 59:
		goto R
	}
	W = 1
i:
	if W == 0 {
		G = V
		goto e
	}
	x = 1
	H = V
	goto d
O:
	ao = 1
	bh = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ap = 0
	t = bh
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	switch bi - 10 {
	case 0, 20, 32, 41, 44, 52, 58, 69, 72, 82, 86, 98, 101, 113, 115, 123, 131, 133, 134:
		T = ap
		goto k
	default:
	case 27:
		goto S
	case 59:
		goto T
	}
	T = 1
k:
	if T != 0 {
		x = ao
		H = j
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ar = 0
	u = bk
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	switch bl - 10 {
	case 0, 20, 32, 41, 44, 52, 58, 69, 72, 82, 86, 98, 101, 113, 115, 123, 131, 133, 134:
		v = ar
		goto m
	default:
	case 27:
		goto U
	case 59:
		goto V
	}
	v = 1
m:
	if v != 0 {
		x = ao
		H = v
		goto d
	}
	G = v
	goto e
T:
	bj = *(*int32)(unsafe.Add(a, uint32(t+16)))
	t = bj
	goto j
S:
	aq = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if aq != 0 {
		t = aq
		goto j
	}
	T = ap
	goto k
V:
	bm = *(*int32)(unsafe.Add(a, uint32(u+16)))
	u = bm
	goto l
U:
	as = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if as != 0 {
		u = as
		goto l
	}
	v = ar
	goto m
R:
	bo = *(*int32)(unsafe.Add(a, uint32(w+16)))
	w = bo
	goto h
Q:
	au = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if au != 0 {
		w = au
		goto h
	}
	W = at
	goto i
x:
	if ax != 0 {
		ab = f
		P = k
		ac = A
		goto f
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bq != 12 {
		ab = f
		P = k
		ac = A
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ay == 0 {
		Y = k
		goto n
	}
	az = 0
	B = ay
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	switch br - 10 {
	case 0, 20, 32, 41, 44, 52, 58, 69, 72, 82, 86, 98, 101, 113, 115, 123, 131, 133, 134:
		X = az
		goto p
	default:
	case 27:
		goto W
	case 59:
		goto X
	}
	X = 1
p:
	if X == 0 {
		Y = k
		goto n
	}
	aB = 3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	Y = aB
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	l = Y
	goto y
X:
	bs = *(*int32)(unsafe.Add(a, uint32(B+16)))
	B = bs
	goto o
W:
	aA = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if aA != 0 {
		B = aA
		goto o
	}
	X = az
	goto p
z:
	aD = 0
	m.StepsLeft = b - 1
	Fn2271(m, p, f, c, aD, r)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		af = f
		ag = l
		ah = A
		ai = aD
		goto c
	}
	goto A
B:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bw | 2
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J == 0 {
		n = I
		goto a
	}
	Z = J
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	K = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if bx&-2 == 2 {
		goto Z
	}
	if K != 0 {
		Z = K
		goto Y
	}
	n = I
a:
	L = c + 28
	N = n
	goto C
Z:
	if K != 0 {
		goto aa
	}
ab:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if bz != 2 {
		n = I
		goto a
	}
	aF = 0
	aG = J + 12
	bA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bA != 3 {
		n = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 5
	n = aF
	goto a
aa:
	aa = K
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(aa)))
	if by&-2 == 2 {
		n = I
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aE != 0 {
		aa = aE
		goto ac
	}
	goto ab
D:
	m.StepsLeft = b - 1
	bC = Fn2428(m, g, h, N, C, L, p, q, r, D)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bD = m.G1
	if bD == aH {
		af = L
		ag = l
		ah = N
		ai = aH
		goto c
	}
	O = bC
	goto E
F:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aI == 0 {
		ad = O
		ae = l
		goto g
	}
	aJ = q + 12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = aI
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+8))) = aK
	ad = O
	ae = l
	goto g
G:
	Q = ab
	goto H
I:
	m.StepsLeft = b - 1
	bJ = Fn2428(m, g, h, 0, C, Q, p, q, r, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		af = Q
		ag = P
		ah = ac
		ai = 2
		goto c
	}
	aL = bJ
	goto J
K:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM&1 == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ae == bM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM | 4096
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return ad
}
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aE, aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, k, h, c, z, G, A, S, ac, ad, ae, af, T, aV int32
	var aW, aX, aY, aZ, a0, a1, l, a2, a3, ag, ah, a4, a5, w, C, j int32
	var D, a6, ai, a7, a8, a9, ba, bb, bc, bd, aj, be, ak, H, bf, bg int32
	var I, U, J, K, bh, L, V, bi, al, bj, bk, bl, bm, bn, bo, bp int32
	var W, bq, d, br, am, bs, X, e, bt, an, bu, ao, bv, n, bw, Y int32
	var ap, f, bx, by, bz, N, bA, O, bB, aq, bC, bD, B, bE, ar, P int32
	var bF, as, bG, bH, x, bI, at, E, bJ, bK, bL, Z, aa, bM, Q, bN int32
	var au, bO, bP, F, bQ, ab, av, aw, ax, ay, az, bR, bS, aA, bT, bU int32
	var R, bV, aB, aC, aD, bW, o, p, q, r, s, t, u, v, bX, bY int32
	var bZ, b0, b1, b2, i, b3, b4, b5 int32
	_ = bh
	y = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	k = l0
	h = l1
	c = l2
	z = l3
	G = l4
	A = l5
	S = l6
	ac = y
	ad = y
	ae = y
	af = y
	T = y
d:
	aV = m.G1
	if aV == 2 {
		goto e
	}
	l = y
f:
	a2 = m.G1
	if a2 == 0 {
		goto g
	}
	w = ac
	C = ad
	j = ae
	D = af
h:
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(l == ai) != 0 {
		goto i
	}
	d = D
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	X = C
	e = T
l:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	n = w
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	f = X
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 2) != 0 {
		goto q
	}
r:
	bz = m.G1
	if bz != 0 {
		goto s
	}
	N = base.B2i32(A == 0)
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	O = N
v:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto w
	}
	B = n
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	P = O
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 4) != 0 {
		goto A
	}
	x = B
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	E = P
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 5) != 0 {
		goto E
	}
F:
	bL = m.G1
	if bL == 0 {
		aw = h
		ax = c
		ay = E
		az = x
		goto G
	}
	Z = E
	aa = x
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	Q = h
J:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 6) != 0 {
		goto K
	}
	F = c
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	av = Q
N:
	aw = av
	ax = F
	ay = Z
	az = aa
G:
	bR = m.G1
	if bR == 0 {
		goto O
	}
P:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 7) != 0 {
		goto Q
	}
	R = k
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 48
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = aJ
	h = aU
	c = aK
	z = aL
	G = aM
	A = aN
	S = aO
	ac = aQ
	ad = aP
	ae = aR
	af = aS
	T = aT
	goto d
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = v
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 48
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto f
g:
	a3 = m.G0
	ag = a3 + -64
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h+44)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ah+364)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = ah + 332
	C = a4
	j = ag
	D = a5
	goto h
i:
	a7 = m.G1
	if a7 == 2 {
		goto U
	}
	aj = 0
V:
	be = m.G1
	if be == 0 {
		goto W
	}
X:
	bi = m.G1
	al = 0
	if base.B2i32(bi == al)|base.B2i32(aj == al) != 0 {
		goto Y
	}
Z:
	bk = m.G1
	if bk == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bq = m.G1
	if bq == 1 {
		o = h
		p = c
		q = A
		r = w
		s = C
		t = D
		u = T
		v = 0
		goto a
	}
	d = W
	goto j
ab:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	W = 0
	goto b
U:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aj = bd
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(uint32(ak) <= uint32(D)) {
		goto X
	}
	H = D - ak
	bf = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(w+12)))
	I = 0
	U = bf - 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(uint32(U-I)>>1) + I
	K = *(*int32)(unsafe.Add(a, uint32(bg+J<<2)))
	if K == H {
		goto ad
	}
	bh = base.B2i32(uint32(K) < uint32(H))
	if uint32(K) < uint32(H) {
		goto ae
	}
	L = I
af:
	if uint32(K) < uint32(H) {
		goto ag
	}
	V = J - 1
ah:
	if uint32(L) <= uint32(V) {
		I = L
		U = V
		goto ac
	}
	W = L + C - 1
	goto b
ad:
	W = C + J
	goto b
ae:
	L = J + 1
	goto af
ag:
	V = U
	goto ah
Y:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ab
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = c + 4
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	X = am
	e = bs
	goto l
m:
	an = 0
	m.StepsLeft = b - 1
	bu = Fn2244(m, k, d, e, 40, an, an)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bv = m.G1
	if bv == ao {
		o = h
		p = c
		q = A
		r = w
		s = X
		t = d
		u = e
		v = ao
		goto a
	}
	n = bu
	goto n
o:
	Y = z + 12
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = n
	f = Y
	goto p
q:
	m.StepsLeft = b - 1
	Fn2271(m, k, c, z, 0, h)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		o = h
		p = c
		q = A
		r = n
		s = f
		t = d
		u = e
		v = 2
		goto a
	}
	goto r
s:
	N = A
	goto t
u:
	if N != 0 {
		Z = N
		aa = n
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 5
	O = j + 32
	goto v
w:
	aq = 1
	m.StepsLeft = b - 1
	bC = Fn2247(m, k, d, e, 41, aq, O)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aq {
		o = h
		p = c
		q = O
		r = n
		s = f
		t = d
		u = e
		v = 3
		goto a
	}
	B = bC
	goto x
y:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 5
	P = j + 16
	goto z
A:
	as = 1
	m.StepsLeft = b - 1
	bG = Fn2247(m, k, d, e, 49, as, P)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == as {
		o = h
		p = c
		q = P
		r = B
		s = f
		t = d
		u = e
		v = 4
		goto a
	}
	x = bG
	goto B
C:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = at
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(at+4))) = x
	E = S + 3
	goto D
E:
	m.StepsLeft = b - 1
	Fn2422(m, k, h, c, z, E)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		o = h
		p = c
		q = E
		r = x
		s = f
		t = d
		u = e
		v = 5
		goto a
	}
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 5
	Q = j + 48
	goto J
K:
	au = 1
	m.StepsLeft = b - 1
	bO = Fn2247(m, k, d, e, 49, au, Q)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == au {
		o = Q
		p = c
		q = Z
		r = aa
		s = f
		t = d
		u = e
		v = 6
		goto a
	}
	F = bO
	goto L
M:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = F
	av = ab
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	goto P
Q:
	aA = 1
	m.StepsLeft = b - 1
	bT = Fn2247(m, k, d, e, 73, aA, j)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aA {
		o = aw
		p = ax
		q = ay
		r = az
		s = f
		t = d
		u = e
		v = 7
		goto a
	}
	R = bT
	goto R
S:
	aB = z + 12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = R
	aD = G + 28
	bW = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bW + 1
	m.G0 = j - -64
	goto T
}
func Fn2665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cL, cM, cN, cO, cP, C, cQ, cR, cS, cT, cU, cV, t, X, a6 int32
	var ar, as, at, cW, cX, cY, cZ, c0, c1, c2, q, c3, Y, c4, a7, a8 int32
	var a9, au, c5, ba, av, c6, c7, c8, c9, da, aw, db, dc, dd, L, bb int32
	var bc, de, df, dg, dh, di, dj, dk, ax, dl, dm, dn, Z, ay, do, bd int32
	var dp, dq, f, dr, ds, dt, be, du, dv, bf, bg, az, bh, dw, bi, bj int32
	var bk, bl, dx, dy, dz, dA, dB, dC, aA, dD, dE, dF, bm, dG, aB, dH int32
	var N, aa, dI, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var n, bA, D, ab, c, bB, dJ, aC, dK, O, P, bC, bD, aD, r, d int32
	var e, bE, bF, bG, bH, bI, E, bJ, bK, bL, bM, bN, bO, F, G, H int32
	var I, aE, ac, ad, k, dL, aF, dM, dN, dO, dP, dQ, aG, dR, dS, dT int32
	var Q, bP, bQ, dU, dV, dW, dX, dY, dZ, d0, aH, d1, d2, d3, ae, aI int32
	var d4, bR, d5, d6, g, d7, d8, d9, bS, ea, eb, bT, bU, aJ, bV, ec int32
	var bW, bX, bY, bZ, ed, ee, ef, eg, eh, ei, aK, ej, ek, el, b0, b1 int32
	var em, R, en, af, eo, ep, aL, eq, er, es, et, eu, aM, ev, ew, ex int32
	var S, b2, b3, ey, ez, eA, eB, eC, eD, eE, aN, eF, eG, eH, ag, aO int32
	var eI, b4, eJ, eK, h, eL, eM, eN, b5, eO, eP, b6, b7, aP, b8, eQ int32
	var b9, ca, cb, cc, eR, eS, eT, eU, eV, eW, aQ, eX, eY, eZ, cd, e0 int32
	var ce, cf, ah, e1, T, e2, e3, e4, l, e5, e6, ai, cg, aj, ak, e7 int32
	var aR, e8, e9, fa, fb, fc, aS, fd, fe, ff, U, ch, ci, fg, fh, fi int32
	var fj, fk, fl, fm, aT, fn, fo, fp, al, aU, fq, cj, fr, fs, i, ft int32
	var fu, fv, ck, fw, fx, cl, cm, aV, cn, fy, co, cp, cq, cr, fz, fA int32
	var fB, fC, fD, fE, aW, fF, fG, fH, cs, fI, am, fJ, fK, fL, aX, fM int32
	var s, u, o, p, fN, ct, aY, cu, an, fO, ao, cv, cw, cx, aZ, ap int32
	var fP, a0, fQ, fR, fS, fT, fU, a1, fV, fW, fX, V, cy, cz, fY, fZ int32
	var f0, f1, f2, f3, f4, a2, f5, f6, f7, aq, a3, f8, cA, f9, ga, j int32
	var gb, gc, gd, cB, ge, gf, cC, cD, a4, cE, gg, cF, cG, cH, cI, gh int32
	var gi, gj, gk, gl, gm, a5, gn, gp, gq, cJ, gr, cK, gs, W, gt, v int32
	var w, x, y, z, A, B, gu, gv, gw, gx, gy, gz, J, gA, gB, gC int32
	K = 0
	cL = m.G1
	if cL == 2 {
		goto p
	}
	t = l0
	X = l1
	a6 = K
	ar = K
	as = K
	at = K
q:
	cW = m.G1
	if cW == 2 {
		goto r
	}
	q = K
s:
	c3 = m.G1
	if c3 != 0 {
		goto t
	}
	Y = 3
u:
	c4 = m.G1
	if c4 == 0 {
		goto v
	}
	au = X
w:
	c5 = m.G1
	ba = 0
	if base.B2i32(c5 == ba)|base.B2i32(q == ba) != 0 {
		goto x
	}
	aB = t
y:
	dH = m.G1
	if dH == 0 {
		goto z
	}
	N = aB
	aa = au
A:
	dI = m.G1
	if dI == 0 {
		goto B
	}
	bv = N
	bw = aa
	bx = Y
	by = ar
	bz = as
	n = at
C:
	bA = bv
	D = bw
	ab = bx
	c = by
	bB = bz
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ != 0 {
		goto E
	}
	aC = base.B2i32(D&1 == 0)
F:
	dK = m.G1
	if dK == 0 {
		goto G
	}
	aE = aC
	ac = D
	ad = ab
	k = bB
H:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	R = ad
J:
	en = m.G1
	if en != 0 {
		goto K
	}
	af = base.B2i32(k+1073741824 < 0)
L:
	eo = m.G1
	if af|eo != 0 {
		goto M
	}
	cf = 1
	ah = k<<(uint(cf)%32) | cf
N:
	e1 = m.G1
	if e1 != 0 {
		goto O
	}
	T = 0
P:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(q == 3) != 0 {
		goto Q
	}
	l = R
R:
	e5 = m.G1
	if e5 == 0 {
		goto S
	}
	aj = ah
	ak = T
T:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(q == 4) != 0 {
		goto U
	}
	am = aj
V:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(q == 5) != 0 {
		goto W
	}
	aX = l
X:
	fM = m.G1
	if fM == 0 {
		W = aX
		goto d
	}
	s = am
	u = ak
	o = aX
	p = k
b:
	fN = m.G1
	if fN == 0 {
		goto Y
	}
	cu = u
	an = c
Z:
	fO = m.G1
	if fO == 0 {
		goto aa
	}
	aZ = s
	ap = o
ab:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(q == 6) != 0 {
		goto ac
	}
	cK = aZ
ad:
	gs = m.G1
	if gs == 0 {
		goto ae
	}
	W = ap
d:
	gt = m.G1
	if gt == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	cR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	t = cQ
	X = cV
	a6 = cR
	ar = cS
	as = cT
	at = cU
	goto q
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = B
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = A
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 24
	m.StepsLeft = b
	return 0
r:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	q = c2
	goto s
t:
	Y = a6
	goto u
v:
	switch X {
	case 0:
		W = Y
		goto d
	case 1:
	default:
		N = t
		aa = X
		goto A
	}
	a7 = 0
	a8 = base.B2i32(t+1073741824 < a7)
	if a8 != a7 {
		au = a8
		goto w
	}
	a9 = 1
	m.StepsLeft = b
	return t<<(uint(a9)%32) | a9
x:
	av = 0
	c6 = m.G1
	if c6 == 2 {
		goto ag
	}
	L = t
	bb = av
	bc = av
ah:
	de = m.G1
	if de == 2 {
		goto ai
	}
	ax = av
aj:
	dl = m.G1
	if dl == 0 {
		goto ak
	}
	Z = bb
	ay = bc
al:
	do = m.G1
	bd = 0
	if base.B2i32(do == bd)|base.B2i32(ax == bd) != 0 {
		goto am
	}
	f = Z
an:
	dr = m.G1
	if dr == 0 {
		goto ao
	}
ap:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ax == 1) != 0 {
		goto aq
	}
ar:
	dv = m.G1
	if dv == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dG = m.G1
	if dG == 1 {
		v = t
		w = au
		x = Y
		y = ar
		z = as
		A = at
		B = 0
		goto a
	}
	aB = bm
	goto y
ag:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	dc = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	L = db
	bb = dd
	bc = dc
	goto ah
f:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bl
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = L
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	bm = 0
	goto e
ai:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ax = dk
	goto aj
ak:
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = dn
	ay = dm
	goto al
am:
	m.StepsLeft = b - 1
	dp = Fn1440(m, Z, ay, 10, 20)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bk = Z
		bl = 0
		goto f
	}
	f = dp
	goto an
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ds&-253953 | 57344
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	be = 1
	du = m.G1
	if du == be {
		bk = f
		bl = be
		goto f
	}
	goto ar
as:
	bf = L >> 31
	bg = bf ^ L - bf
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az&16384 != 0 {
		goto at
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bg
	bi = az
	bj = 1
au:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bj
	if L < 0 {
		goto av
	}
aw:
	bm = f
	goto e
at:
	bh = az&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	bi = bh
	bj = bg
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(f))) = bi & -8193
	goto aw
z:
	m.StepsLeft = b
	return aB
B:
	bn = N >> 31
	bo = bn ^ N - bn
	bp = 1
	bq = aa & bp
	if bq != 0 {
		goto ax
	}
	br = bp
ay:
	bs = 0
	bt = base.B2i32(bs <= N)
	bu = base.B2i32(bq == bs)
	bv = bt
	bw = aa & -2
	bx = bo
	by = br
	bz = bu
	n = bt | bu
	goto C
ax:
	br = bo
	goto ay
E:
	aC = bA
	goto F
G:
	if aC == 0 {
		goto az
	}
	O = D
	P = ab
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = base.B2i32(uint32(P+32768) <= 65535)
	if bC == 0 {
		goto aB
	}
	bD = P * P
	aD = int32(uint32(O) >> 1)
	if O&2 == 0 {
		O = aD
		P = bD
		goto aA
	}
	r = aD
	d = bD
	e = aD
aC:
	bE = d + 1
	switch bE {
	case 0:
		goto aD
	case 1:
		s = bE
		u = r
		o = d
		p = e
		goto b
	default:
	}
	if 0 < d {
		goto aE
	}
	bI = 0
	E = bI - d
	if bI < c {
		goto aF
	}
	bL = base.I32_div_u_s(int32(1073741823), E)
	bM = base.B2i32(c < 0-bL)
	if c < 0-bL {
		F = bM
		G = E
		H = d
		I = e
		goto c
	}
	s = bM
	u = E
	o = d
	p = e
	goto b
c:
	aE = F
	ac = G
	ad = H
	k = I
	goto H
az:
	r = D
	d = ab
	e = D
	goto aC
aB:
	F = bC
	G = O
	H = P
	I = O
	goto c
aD:
	bF = base.B2i32(-1073741823 <= c)
	if -1073741823 <= c {
		s = bF
		u = r
		o = d
		p = e
		goto b
	}
	F = bF
	G = r
	H = -1
	I = e
	goto c
aG:
	bN = base.I32_div_u_s(int32(1073741824), d)
	bO = base.B2i32(0-bN <= c)
	if 0-bN <= c {
		s = bO
		u = r
		o = d
		p = e
		goto b
	}
	F = bO
	G = r
	H = d
	I = e
	goto c
aE:
	if c <= 0 {
		goto aG
	}
	bG = base.I32_div_u_s(int32(1073741823), d)
	bH = base.B2i32(uint32(c) <= uint32(bG))
	if uint32(c) <= uint32(bG) {
		s = bH
		u = r
		o = d
		p = e
		goto b
	}
	F = bH
	G = r
	H = d
	I = e
	goto c
aF:
	bJ = base.I32_div_u_s(int32(1073741824), E)
	bK = base.B2i32(uint32(c) <= uint32(bJ))
	if uint32(c) <= uint32(bJ) {
		s = bK
		u = E
		o = d
		p = e
		goto b
	}
	F = bK
	G = E
	H = d
	I = e
	goto c
I:
	aF = 0
	dM = m.G1
	if dM == 2 {
		goto aH
	}
	Q = ad
	bP = aF
	bQ = aF
aI:
	dU = m.G1
	if dU == 2 {
		goto aJ
	}
	aH = aF
aK:
	d1 = m.G1
	if d1 == 0 {
		goto aL
	}
	ae = bP
	aI = bQ
aM:
	d4 = m.G1
	bR = 0
	if base.B2i32(d4 == bR)|base.B2i32(aH == bR) != 0 {
		goto aN
	}
	g = ae
aO:
	d7 = m.G1
	if d7 == 0 {
		goto aP
	}
aQ:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aH == 1) != 0 {
		goto aR
	}
aS:
	eb = m.G1
	if eb == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = 1
	em = m.G1
	if em == b1 {
		v = aE
		w = ac
		x = ad
		y = c
		z = k
		A = n
		B = b1
		goto a
	}
	R = b0
	goto J
aH:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aG)))
	dS = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Q = dR
	bP = dT
	bQ = dS
	goto aI
h:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bZ
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aI
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	b0 = 0
	goto g
aJ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aH = d0
	goto aK
aL:
	d2 = *(*int32)(unsafe.Add(a, _consts[5]))
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = d3
	aI = d2
	goto aM
aN:
	m.StepsLeft = b - 1
	d5 = Fn1440(m, ae, aI, 10, 20)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bY = ae
		bZ = 0
		goto h
	}
	g = d5
	goto aO
aP:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d8&-253953 | 57344
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4765(m, g)
	a = m.M
	b = m.StepsLeft
	bS = 1
	ea = m.G1
	if ea == bS {
		bY = g
		bZ = bS
		goto h
	}
	goto aS
aT:
	bT = Q >> 31
	bU = bT ^ Q - bT
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ&16384 != 0 {
		goto aU
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bU
	bW = aJ
	bX = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bX
	if Q < 0 {
		goto aW
	}
aX:
	b0 = g
	goto g
aU:
	bV = aJ&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	bW = bV
	bX = bU
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(g))) = bW & -8193
	goto aX
K:
	af = aE
	goto L
M:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(q == 2) != 0 {
		goto aY
	}
	ce = af
aZ:
	ah = ce
	goto N
aY:
	aL = 0
	eq = m.G1
	if eq == 2 {
		goto a0
	}
	S = k
	b2 = aL
	b3 = aL
a1:
	ey = m.G1
	if ey == 2 {
		goto a2
	}
	aN = aL
a3:
	eF = m.G1
	if eF == 0 {
		goto a4
	}
	ag = b2
	aO = b3
a5:
	eI = m.G1
	b4 = 0
	if base.B2i32(eI == b4)|base.B2i32(aN == b4) != 0 {
		goto a6
	}
	h = ag
a7:
	eL = m.G1
	if eL == 0 {
		goto a8
	}
a9:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aN == 1) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		v = af
		w = ac
		x = R
		y = c
		z = k
		A = n
		B = 2
		goto a
	}
	ce = cd
	goto aZ
a0:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	ew = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	S = ev
	b2 = ex
	b3 = ew
	goto a1
j:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cc
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = S
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aO
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	cd = 0
	goto i
a2:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	aN = eE
	goto a3
a4:
	eG = *(*int32)(unsafe.Add(a, _consts[5]))
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = eH
	aO = eG
	goto a5
a6:
	m.StepsLeft = b - 1
	eJ = Fn1440(m, ag, aO, 10, 20)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cb = ag
		cc = 0
		goto j
	}
	h = eJ
	goto a7
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = eM&-253953 | 57344
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4765(m, h)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eO = m.G1
	if eO == b5 {
		cb = h
		cc = b5
		goto j
	}
	goto bb
bc:
	b6 = S >> 31
	b7 = b6 ^ S - b6
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP&16384 != 0 {
		goto bd
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = b7
	b9 = aP
	ca = 1
be:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ca
	if S < 0 {
		goto bf
	}
bg:
	cd = h
	goto i
bd:
	b8 = aP&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	b9 = b8
	ca = b7
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(h))) = b9 & -8193
	goto bg
O:
	T = ac
	goto P
Q:
	m.StepsLeft = b - 1
	e3 = Fn416(m, R, ah)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		v = ah
		w = T
		x = R
		y = c
		z = k
		A = n
		B = 3
		goto a
	}
	l = e3
	goto R
S:
	if l == 0 {
		ai = T
		goto k
	}
	if l&3 != 0 {
		ai = T
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = base.B2i32(e6&31 == 4)
k:
	if ai != 0 {
		W = l
		goto d
	}
	if c == 1 {
		W = l
		goto d
	}
	if n != 0 {
		goto bh
	}
	cg = 0 - c
bi:
	aj = cg
	ak = ai
	goto T
bh:
	cg = c
	goto bi
U:
	aR = 0
	e8 = m.G1
	if e8 == 2 {
		goto bj
	}
	U = aj
	ch = aR
	ci = aR
bk:
	fg = m.G1
	if fg == 2 {
		goto bl
	}
	aT = aR
bm:
	fn = m.G1
	if fn == 0 {
		goto bn
	}
	al = ch
	aU = ci
bo:
	fq = m.G1
	cj = 0
	if base.B2i32(fq == cj)|base.B2i32(aT == cj) != 0 {
		goto bp
	}
	i = al
bq:
	ft = m.G1
	if ft == 0 {
		goto br
	}
bs:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aT == 1) != 0 {
		goto bt
	}
bu:
	fx = m.G1
	if fx == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fI = m.G1
	if fI == 1 {
		v = aj
		w = ak
		x = l
		y = c
		z = k
		A = n
		B = 4
		goto a
	}
	am = cs
	goto V
bj:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aS)))
	fe = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	U = fd
	ch = ff
	ci = fe
	goto bk
m:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = cr
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aU
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	cs = 0
	goto l
bl:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aT = fm
	goto bm
bn:
	fo = *(*int32)(unsafe.Add(a, _consts[5]))
	fp = *(*int32)(unsafe.Add(a, _consts[0]))
	al = fp
	aU = fo
	goto bo
bp:
	m.StepsLeft = b - 1
	fr = Fn1440(m, al, aU, 10, 20)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		cq = al
		cr = 0
		goto m
	}
	i = fr
	goto bq
br:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fu&-253953 | 57344
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4765(m, i)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fw = m.G1
	if fw == ck {
		cq = i
		cr = ck
		goto m
	}
	goto bu
bv:
	cl = U >> 31
	cm = cl ^ U - cl
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV&16384 != 0 {
		goto bw
	}
	fy = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cm
	co = aV
	cp = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = cp
	if U < 0 {
		goto by
	}
bz:
	cs = i
	goto l
bw:
	cn = aV&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	co = cn
	cp = cm
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(i))) = co & -8193
	goto bz
W:
	m.StepsLeft = b - 1
	fK = Fn403(m, am, l)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		v = am
		w = ak
		x = l
		y = c
		z = k
		A = n
		B = 5
		goto a
	}
	aX = fK
	goto X
Y:
	ct = o * c
	aY = p - 1
	if aY != 0 {
		bA = s
		D = aY
		ab = o
		c = ct
		bB = p
		goto D
	}
	cu = aY
	an = ct
	goto Z
aa:
	if n != 0 {
		goto bA
	}
	ao = 0 - an
bB:
	cv = 0
	cw = base.B2i32(ao+1073741824 < cv)
	if cw == cv {
		goto bC
	}
	aZ = cw
	ap = ao
	goto ab
bA:
	ao = an
	goto bB
bC:
	cx = 1
	m.StepsLeft = b
	return ao<<(uint(cx)%32) | cx
ac:
	a0 = 0
	fQ = m.G1
	if fQ == 2 {
		goto bD
	}
	V = ap
	cy = a0
	cz = a0
bE:
	fY = m.G1
	if fY == 2 {
		goto bF
	}
	a2 = a0
bG:
	f5 = m.G1
	if f5 == 0 {
		goto bH
	}
	aq = cy
	a3 = cz
bI:
	f8 = m.G1
	cA = 0
	if base.B2i32(f8 == cA)|base.B2i32(a2 == cA) != 0 {
		goto bJ
	}
	j = aq
bK:
	gb = m.G1
	if gb == 0 {
		goto bL
	}
bM:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a2 == 1) != 0 {
		goto bN
	}
bO:
	gf = m.G1
	if gf == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gr = m.G1
	if gr == 1 {
		v = aZ
		w = cu
		x = ap
		y = an
		z = p
		A = n
		B = 6
		goto a
	}
	cK = cJ
	goto ad
bD:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 12
	fU = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(a1)))
	fW = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	V = fV
	cy = fX
	cz = fW
	goto bE
o:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = cI
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a3
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 12
	cJ = 0
	goto n
bF:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	a2 = f4
	goto bG
bH:
	f6 = *(*int32)(unsafe.Add(a, _consts[5]))
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = f7
	a3 = f6
	goto bI
bJ:
	m.StepsLeft = b - 1
	f9 = Fn1440(m, aq, a3, 10, 20)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		cH = aq
		cI = 0
		goto o
	}
	j = f9
	goto bK
bL:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = gc&-253953 | 57344
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	cB = 1
	ge = m.G1
	if ge == cB {
		cH = j
		cI = cB
		goto o
	}
	goto bO
bP:
	cC = V >> 31
	cD = cC ^ V - cC
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4&16384 != 0 {
		goto bQ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = cD
	cF = a4
	cG = 1
bR:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = cG
	if V < 0 {
		goto bS
	}
bT:
	cJ = j
	goto n
bQ:
	cE = a4&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	cF = cE
	cG = cD
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(j))) = cF & -8193
	goto bT
ae:
	m.StepsLeft = b
	return cK
af:
	m.StepsLeft = b
	return W
}
func Fn2690(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aV, aW, aX, aY, aZ, y, a0, a1, a2, a3, h, c, ah, ai, a4 int32
	var a5, a6, a7, a8, a9, ba, k, bb, bc, aj, P, i, bd, be, ak, al int32
	var bf, Q, R, bg, am, bh, bi, bj, bk, bl, an, bm, bn, D, E, bo int32
	var bp, bq, br, bs, bt, bu, S, bv, ao, bw, bx, T, by, bz, ap, bA int32
	var aq, bB, ar, as, bC, bD, bE, bF, bG, bH, at, bI, bJ, bK, au, bL int32
	var r, bM, bN, bO, av, bP, U, bQ, bR, bS, aw, e, d, u, bT, F int32
	var bU, ax, ay, az, z, bV, bW, v, bX, G, bY, V, bZ, b0, b1, b2 int32
	var b3, W, b4, b5, b6, A, aA, aB, b7, b8, b9, ca, cb, cc, cd, X int32
	var ce, cf, cg, H, Y, ch, aC, ci, cj, j, ck, cl, cm, aD, cn, co int32
	var aE, aF, Z, aG, cp, aH, aI, aJ, aK, cq, cr, cs, ct, cu, cv, aa int32
	var cw, cx, cy, aL, cz, I, cA, cB, cC, ab, cD, aM, B, s, cE, J int32
	var w, cF, cG, cH, cI, cJ, K, cK, aN, cL, cM, L, cN, cO, cP, x int32
	var ac, aO, cQ, cR, cS, cT, cU, l, n, o, p, cV, cW, cX, cY, cZ int32
	var c0, C, c1, c2, c3 int32
	var c4, f, aP, aQ, c5, ad, aR, aS, ae, t, c6, af, aT, N, ag, c7 float64
	var aU, g, q float64
	O = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	h = l0
	c = l1
	ah = O
	ai = O
	f = float64(0)
j:
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	k = O
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	P = ah
	i = ai
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	R = P
p:
	bg = m.G1
	am = 0
	if base.B2i32(bg == am)|base.B2i32(k == am) != 0 {
		goto q
	}
	r = R
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
t:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	U = h
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	aw = c
x:
	e = U
	d = aw
	u = r
c:
	bT = m.G1
	if bT != 0 {
		goto y
	}
	F = base.B2i32(e&1 == 0)
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	z = F
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	v = z
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	G = e
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	I = G
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
	ad = f
J:
	cC = m.G1
	if cC == 0 {
		g = ad
		goto a
	}
	ab = I
	aR = ad
K:
	cD = m.G1
	if cD == 0 {
		goto L
	}
	B = ab
	s = v
	t = aR
d:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	J = B
	w = d
N:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 5) != 0 {
		goto O
	}
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	K = J
R:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 6) != 0 {
		goto S
	}
	L = K
T:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 7) != 0 {
		goto U
	}
	af = t
V:
	cP = m.G1
	if cP == 0 {
		g = af
		goto a
	}
	x = L
	ac = w
	aO = s
	aT = af
W:
	cQ = m.G1
	if cQ == 0 {
		goto X
	}
	ag = aT
Y:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 8) != 0 {
		goto Z
	}
	aU = ag
aa:
	g = aU
a:
	cU = m.G1
	if cU == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c4 = *(*float64)(unsafe.Add(a, uint32(y)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = a0
	c = a3
	ah = a1
	ai = a2
	f = c4
	goto j
b:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = p
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = i
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 24
	m.StepsLeft = b
	return float64(0)
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto l
m:
	bc = m.G0
	aj = bc - 16
	m.G0 = aj
	P = c & 1
	i = aj
	goto n
o:
	if P == 0 {
		goto ac
	}
ad:
	Q = base.B2i32(c != 1)
	if Q == 0 {
		goto ae
	}
	R = Q
	goto p
ac:
	be = base.B2i32(c == 0)
	if c == 0 {
		e = h
		d = c
		u = be
		goto c
	}
	ak = c & 2
	if ak != 0 {
		e = h
		d = c
		u = ak
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = base.B2i32(al&31 != 10)
	if al&31 != 10 {
		e = h
		d = c
		u = bf
		goto c
	}
	goto ad
ae:
	e = h
	d = 1
	u = Q
	goto c
q:
	bh = m.G1
	if bh == 2 {
		goto af
	}
	D = h
	E = c
ag:
	bo = m.G1
	if bo == 2 {
		goto ah
	}
	S = 0
ai:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(S == ao) != 0 {
		goto aj
	}
	T = E
ak:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(S == 1) != 0 {
		goto al
	}
	aq = D
am:
	bB = m.G1
	if bB == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = m.G1
	if bL == 1 {
		l = h
		n = c
		o = R
		q = f
		p = 0
		goto b
	}
	r = au
	goto r
af:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	bn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	D = bm
	E = bn
	goto ag
f:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = as
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	au = 0
	goto e
ah:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	S = bu
	goto ai
aj:
	m.StepsLeft = b - 1
	bw = Fn3341(m, E)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ar = E
		as = 0
		goto f
	}
	T = bw
	goto ak
al:
	m.StepsLeft = b - 1
	bz = Fn3313(m, D, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bA = m.G1
	if bA == ap {
		ar = T
		as = ap
		goto f
	}
	aq = bz
	goto am
an:
	au = aq
	goto e
s:
	switch r - 1 {
	case 0, 2:
		e = h
		d = c
		u = r
		goto c
	default:
	}
	goto t
u:
	m.StepsLeft = b - 1
	bO = Fn2691(m, h, r)
	a = m.M
	b = m.StepsLeft
	av = 1
	bP = m.G1
	if bP == av {
		l = h
		n = c
		o = r
		q = f
		p = av
		goto b
	}
	U = bO
	goto v
w:
	m.StepsLeft = b - 1
	bR = Fn2691(m, c, r)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		l = U
		n = c
		o = r
		q = f
		p = 2
		goto b
	}
	aw = bR
	goto x
y:
	F = u
	goto z
A:
	if F != 0 {
		x = e
		ac = d
		aO = F
		aT = f
		goto W
	}
	if d&1 == 0 {
		z = base.B2i32(d == 0)
		goto B
	}
	ax = 1
	ay = d >> (uint(ax) % 32)
	aP = base.F64_convert_i32_s(ay)
	az = e >> (uint(ax) % 32)
	aQ = base.F64_convert_i32_s(az)
	if ay != 0 {
		goto ao
	}
	if az == 0 {
		goto ap
	}
	g = base.F64_mul(base.F64_mul(base.F64_copysign(float64(1), aP), aQ), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
ao:
	g = base.F64_div(aQ, aP)
	goto a
ap:
	g = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
C:
	if z != 0 {
		B = e
		s = z
		t = f
		goto d
	}
	if d&2 != 0 {
		B = e
		s = z
		t = f
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	v = bW&31 - 4
	goto D
E:
	switch v {
	case 0:
		ab = e
		aR = f
		goto K
	default:
		B = e
		s = v
		t = f
		goto d
	case 6:
	}
	G = e >> 1
	goto F
G:
	V = 0
	bZ = m.G1
	if bZ == 2 {
		goto aq
	}
	A = G
	aA = V
	aB = V
ar:
	b7 = m.G1
	if b7 == 2 {
		goto as
	}
	X = V
at:
	ce = m.G1
	if ce == 0 {
		goto au
	}
	H = aA
	Y = aB
av:
	ch = m.G1
	aC = 0
	if base.B2i32(ch == aC)|base.B2i32(X == aC) != 0 {
		goto aw
	}
	j = H
ax:
	ck = m.G1
	if ck == 0 {
		goto ay
	}
az:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(X == 1) != 0 {
		goto aA
	}
aB:
	co = m.G1
	if co == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cz = m.G1
	if cz == 1 {
		l = G
		n = d
		o = v
		q = f
		p = 3
		goto b
	}
	I = aL
	goto H
aq:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	A = b4
	aA = b6
	aB = b5
	goto ar
h:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aK
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	aL = 0
	goto g
as:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	X = cd
	goto at
au:
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	H = cg
	Y = cf
	goto av
aw:
	m.StepsLeft = b - 1
	ci = Fn1440(m, H, Y, 10, 20)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aJ = H
		aK = 0
		goto h
	}
	j = ci
	goto ax
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cl&-253953 | 57344
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cn = m.G1
	if cn == aD {
		aJ = j
		aK = aD
		goto h
	}
	goto aB
aC:
	aE = A >> 31
	aF = aE ^ A - aE
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Z&16384 != 0 {
		goto aD
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aF
	aH = Z
	aI = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aI
	if A < 0 {
		goto aF
	}
aG:
	aL = j
	goto g
aD:
	aG = Z&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = aG
	aI = aF
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(j))) = aH & -8193
	goto aG
I:
	m.StepsLeft = b - 1
	c5 = Fn412(m, I, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		l = I
		n = d
		o = v
		q = f
		p = 4
		goto b
	}
	ad = c5
	goto J
L:
	aM = ab >> 1
	aS = base.F64_convert_i32_s(aM)
	ae = *(*float64)(unsafe.Add(a, uint32(d+8)))
	if base.F64_ne(ae, float64(0)) != 0 {
		goto aH
	}
	if aM == 0 {
		goto aI
	}
	g = base.F64_mul(base.F64_mul(base.F64_copysign(float64(1), ae), aS), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
aH:
	g = base.F64_div(aS, ae)
	goto a
aI:
	g = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	J = i + 12
	w = i + 8
	goto N
O:
	m.StepsLeft = b - 1
	Fn2639(m, J, w)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		l = J
		n = w
		o = s
		q = t
		p = 5
		goto b
	}
	goto P
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = cJ
	goto R
S:
	aN = 1
	m.StepsLeft = b - 1
	cL = Fn5050(m, K, 3601, aN, i)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aN {
		l = K
		n = w
		o = s
		q = t
		p = 6
		goto b
	}
	L = cL
	goto T
U:
	m.StepsLeft = b - 1
	c6 = Fn2869(m, L)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		l = L
		n = w
		o = s
		q = t
		p = 7
		goto b
	}
	af = c6
	goto V
X:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	if x == 0 {
		g = N
		goto a
	}
	if x&2 != 0 {
		g = N
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if cR&31 != 10 {
		g = N
		goto a
	}
	ag = N
	goto Y
Z:
	m.StepsLeft = b - 1
	c7 = Fn412(m, x, ac)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = x
		n = ac
		o = aO
		q = ag
		p = 8
		goto b
	}
	aU = c7
	goto aa
ab:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
}
func Fn2757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, cW, cX, t, q, cY, cZ, ai, c0, u, a9, ba, bb, bc, bd, be float64
	var r, bf, d, aj, e, bg, bh, bi, y, G, H, I, J, K, bj, L float64
	var bk, bl, bm, N, ak, bn, bo, bp, bq, f, s, c1, al, br, bs, bt float64
	var bu, j, k float64
	var am, c2, c3, c4, c5, c6, z, c7, c8, c9, v, g, bv, da, db, dc int32
	var dd, de, df, dg, i, dh, di, bw, an, c, dj, bx, by, dk, dl, bz int32
	var O, A, dm, bA, dn, do, dp, dq, B, dr, ao, ds, dt, ap, du, aq int32
	var P, dv, dw, dx, dy, dz, dA, bB, dB, Q, dC, dD, dE, dF, dG, dH int32
	var dI, ar, dJ, bC, dK, dL, dM, bD, bE, dN, bF, dO, dP, dQ, bG, dR int32
	var dS, dT, dU, dV, dW, bH, dX, dY, dZ, d0, as, bI, d1, at, bJ, R int32
	var au, d2, bK, bL, av, bM, bN, bO, bP, aw, S, bQ, bR, bS, ax, T int32
	var bT, bU, ay, bV, bW, U, az, bX, bY, aA, bZ, b0, aB, b1, b2, b3 int32
	var aC, d3, V, d4, d5, b4, b5, b6, aD, d6, aE, d7, d8, d9, ea, eb int32
	var aF, ec, ed, aG, aH, ee, ef, eg, eh, ei, ej, ek, aI, el, b7, em int32
	var en, h, eo, aJ, ep, W, eq, er, aK, X, Y, aL, es, b8, Z, b9 int32
	var ca, aM, et, cb, eu, ev, cc, cd, ce, ew, ex, ey, ez, eA, eB, aN int32
	var eC, eD, eE, w, eF, cf, cg, aO, eG, eH, eI, aa, ab, eJ, ch, eK int32
	var eL, eM, eN, eO, C, eP, eQ, eR, eS, eT, aP, aQ, aR, aS, ci, eU int32
	var eV, eW, eX, eY, eZ, e0, cj, e1, aT, ck, e2, cl, cm, aU, aV, e3 int32
	var cn, ac, co, e4, e5, cp, e6, e7, e8, e9, fa, fb, fc, D, fd, fe int32
	var ff, cq, fg, l, fh, cr, aW, fi, fj, fk, fl, ad, fm, cs, fn, fo int32
	var fp, fq, fr, ct, fs, ft, ae, cu, fu, fv, fw, fx, fy, fz, fA, cv int32
	var fB, fC, af, ag, fD, cw, fE, fF, cx, fG, fH, fI, fJ, fK, fL, fM int32
	var cy, fN, fO, fP, cz, fQ, cA, cB, aX, fR, cC, cD, fS, cE, fT, fU int32
	var fV, fW, fX, fY, fZ, cF, f0, f1, f2, f3, f4, f5, f6, cG, f7, f8 int32
	var aY, f9, cH, cI, ga, gb, gc, gd, ge, gf, gg, cJ, gh, gi, gj, gk int32
	var gl, gm, gn, n, o, p, gp, gq, gr, gs, gt, gu, E, gv, gw, gx int32
	var F, aZ, x, cK, cL, cM, cN, a0, cO, cP, cQ, a1, a2, a3, cR, cS int64
	var a4, a5, ah, a6, cT, a7, cU, cV int64
	a8 = float64(0)
	am = 0
	c2 = m.G1
	if c2 == 2 {
		goto r
	}
	v = l0
	g = l1
	t = a8
	q = a8
	bv = am
s:
	da = m.G1
	if da == 2 {
		goto t
	}
	i = am
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	an = am
	c = bv
w:
	dj = m.G1
	if dj == 0 {
		goto x
	}
	by = an
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	O = v
	A = g
A:
	dm = m.G1
	bA = 0
	if base.B2i32(dm == bA)|base.B2i32(i == bA) != 0 {
		goto B
	}
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	B = O
E:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	ap = A
G:
	du = m.G1
	if du == 0 {
		cB = B
		aX = ap
		br = t
		bs = q
		goto H
	}
	aq = B
	P = ap
I:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	be = t
K:
	as = aq
	bI = P
	r = be
L:
	d1 = m.G1
	if d1 == 0 {
		goto M
	}
	bJ = bI
	bf = q
N:
	R = as
	au = bJ
	d = r
	aj = bf
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	b1 = R
	b2 = au
	bp = d
	bq = aj
Q:
	b3 = b1
	aC = b2
	f = bp
	s = bq
R:
	d3 = m.G1
	if d3 != 0 {
		goto S
	}
	V = base.B2i32(base.F64_lt(f, float64(1.073741824e+09)) == 0)
T:
	d4 = m.G1
	if d4 == 0 {
		goto U
	}
	aD = V
V:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	cf = aC
X:
	cg = aD
	aO = cf
Y:
	eG = m.G1
	if eG == 0 {
		goto Z
	}
	aa = cg
	ab = aO
aa:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 4) != 0 {
		goto ab
	}
	l = ab
ac:
	fh = m.G1
	if fh == 0 {
		goto ad
	}
	aW = aa
ae:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
ag:
	fk = m.G1
	if fk == 0 {
		goto ah
	}
	ad = aW
ai:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 6) != 0 {
		goto aj
	}
	cA = l
ak:
	cB = ad
	aX = cA
	br = f
	bs = s
H:
	fR = m.G1
	if fR == 0 {
		goto al
	}
	cC = cB
	cD = aX
	bt = br
	bu = bs
am:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(i == 7) != 0 {
		goto an
	}
ao:
	gn = m.G1
	if gn == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 28
	c6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	cW = *(*float64)(unsafe.Add(a, uint32(z)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cX = *(*float64)(unsafe.Add(a, uint32(z)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = c7
	g = c9
	t = cW
	q = cX
	bv = c8
	goto s
a:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = p
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(E)+20)) = k
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 28
	m.StepsLeft = b
	return 0
t:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	i = dg
	goto u
v:
	di = m.G0
	bw = di - 16
	m.G0 = bw
	an = base.B2i32(g&1 == 0)
	c = bw
	goto w
x:
	if an != 0 {
		by = base.B2i32(g == 0)
		goto y
	}
	bx = g >> 1
	R = v
	au = bx
	d = base.F64_convert_i32_s(bx)
	aj = q
	goto O
z:
	if by != 0 {
		goto e
	}
	if g&2 != 0 {
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	switch dl&31 - 4 {
	case 0:
		goto aq
	default:
	case 6:
		aq = v
		P = g
		goto I
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	O = c + 12
	A = c + 8
	goto A
aq:
	bz = g + 8
	cY = *(*float64)(unsafe.Add(a, uint32(bz)))
	as = v
	bI = bz
	r = cY
	goto L
B:
	m.StepsLeft = b - 1
	Fn2639(m, O, A)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		n = O
		o = A
		j = t
		k = q
		p = 0
		goto a
	}
	goto C
D:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = dq
	goto E
F:
	ao = 1
	m.StepsLeft = b - 1
	ds = Fn5050(m, B, 3585, ao, c)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == ao {
		n = B
		o = A
		j = t
		k = q
		p = ao
		goto a
	}
	ap = ds
	goto G
J:
	dw = m.G1
	if dw == 2 {
		goto ar
	}
	Q = P
	ai = float64(0)
as:
	dC = m.G1
	if dC == 2 {
		goto at
	}
	ar = 0
au:
	dJ = m.G1
	bC = 0
	if base.B2i32(dJ == bC)|base.B2i32(ar == bC) != 0 {
		goto av
	}
	u = ai
aw:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto ax
	}
	bD = base.F64_ne(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000)))
ay:
	if bD != 0 {
		goto az
	}
	bE = 1
aA:
	if bE != 0 {
		goto aB
	}
	bb = u
aC:
	dQ = m.G1
	if dQ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		n = aq
		o = P
		j = t
		k = q
		p = 2
		goto a
	}
	be = bd
	goto K
ar:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	cZ = *(*float64)(unsafe.Add(a, uint32(bB)+4))
	Q = dB
	ai = cZ
	goto as
g:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bG
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = Q
	*(*float64)(unsafe.Add(a, uint32(bH)+4)) = bc
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bd = float64(0)
	goto f
at:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	ar = dI
	goto au
av:
	m.StepsLeft = b - 1
	c0 = Fn388(m, Q)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bc = ai
		bG = 0
		goto g
	}
	u = c0
	goto aw
ax:
	bD = Q
	goto ay
az:
	bE = dL
	goto aA
aB:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ar == 1) != 0 {
		goto aE
	}
aF:
	dP = m.G1
	if dP != 0 {
		goto aG
	}
	if base.F64_lt(u, float64(0)) != 0 {
		goto aH
	}
	a9 = math.Float64frombits(uint64(0x7ff0000000000000))
aI:
	ba = a9
aJ:
	bb = ba
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn1029(m, 16846603, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dO = m.G1
	if dO == bF {
		bc = u
		bG = bF
		goto g
	}
	goto aF
aG:
	ba = u
	goto aJ
aH:
	a9 = math.Float64frombits(uint64(0xfff0000000000000))
	goto aI
aD:
	bd = bb
	goto f
M:
	at = base.F64_ne(r, r)
	if at != 0 {
		b3 = as
		aC = at
		f = r
		s = r
		goto R
	}
	bJ = at
	bf = r
	goto N
P:
	if base.F64_eq(d, float64(0)) != 0 {
		cC = R
		cD = au
		bt = d
		bu = aj
		goto am
	}
	e = *(*float64)(unsafe.Add(a, uint32(R+8)))
	if base.F64_ne(e, float64(0)) != 0 {
		goto aK
	}
	az = 1
	G = e
aL:
	bX = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bX != 0 {
		aA = bX
		H = G
		goto h
	}
	bY = base.B2i32(az == 0)
	if az == 0 {
		b0 = bY
		N = G
		ak = e
		goto aM
	}
	aA = bY
	H = G
h:
	I = base.F64_div(base.F64_sub(e, H), d)
	cV = base.I64_reinterpret_f64(I)
	bZ = base.I32_wrap_i64(int64(uint64(cV)>>52)) & 2047
	if uint32(bZ) <= 1074 {
		goto aN
	}
	bl = I
aO:
	bm = bl
aP:
	b0 = aA
	N = H
	ak = bm
aM:
	aB = base.F64_lt(base.F64_mul(d, N), float64(0))
	if aB != 0 {
		goto aQ
	}
	bn = N
aR:
	if aB != 0 {
		goto aS
	}
	bo = ak
aT:
	b1 = b0
	b2 = aB
	bp = bo
	bq = bn
	goto Q
aK:
	bg = base.F64_abs(e)
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aU
	}
aV:
	F = base.I64_reinterpret_f64(d)
	aZ = F << 1
	if aZ == 0 {
		goto i
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	x = base.I64_reinterpret_f64(e)
	bL = 2047
	av = base.I32_wrap_i64(int64(uint64(x)>>52)) & bL
	if av != bL {
		goto aW
	}
i:
	bh = base.F64_mul(e, d)
	y = base.F64_div(bh, bh)
c:
	az = base.F64_ne(bg, math.Float64frombits(uint64(0x7ff0000000000000)))
	G = y
	goto aL
aU:
	bK = base.F64_ne(bg, math.Float64frombits(uint64(0x7ff0000000000000)))
	if bK != 0 {
		aA = bK
		H = e
		goto h
	}
	goto aV
aW:
	cK = x << 1
	if uint64(cK) <= uint64(aZ) {
		goto aX
	}
	bM = base.I32_wrap_i64(int64(uint64(F)>>52)) & 2047
	if av == 0 {
		goto aY
	}
	S = av
	a0 = x&4503599627370495 | 4503599627370496
aZ:
	if bM == 0 {
		goto a0
	}
	T = bM
	a1 = F&4503599627370495 | 4503599627370496
a1:
	if T < S {
		goto a2
	}
	a4 = a0
	ay = S
a3:
	a5 = a4 - a1
	if a5 < 0 {
		ah = a4
		goto j
	}
	if a5 != 0 {
		ah = a5
		goto j
	}
	y = base.F64_mul(e, float64(0))
	goto c
aX:
	if aZ == cK {
		goto a4
	}
	bi = e
a5:
	y = bi
	goto c
a4:
	bi = base.F64_mul(e, float64(0))
	goto a5
aY:
	bN = 0
	cL = x << 12
	if 0 <= cL {
		goto a6
	}
	aw = bN
a7:
	S = aw
	a0 = x << (uint(base.I64_extend_i32_u(1-aw)) % 64)
	goto aZ
a6:
	cM = cL
	bO = bN
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = bO - 1
	cN = cM << 1
	if 0 <= cN {
		cM = cN
		bO = bP
		goto a8
	}
	aw = bP
	goto a7
a0:
	bQ = 0
	cO = F << 12
	if 0 <= cO {
		goto a9
	}
	ax = bQ
ba:
	T = ax
	a1 = F << (uint(base.I64_extend_i32_u(1-ax)) % 64)
	goto a1
a9:
	cP = cO
	bR = bQ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = bR - 1
	cQ = cP << 1
	if 0 <= cQ {
		cP = cQ
		bR = bS
		goto bb
	}
	ax = bS
	goto ba
a2:
	a2 = a0
	bT = S
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = a2 - a1
	if a3 < 0 {
		cR = a2
		goto k
	}
	if a3 != 0 {
		cR = a3
		goto k
	}
	y = base.F64_mul(e, float64(0))
	goto c
bd:
	a4 = cS
	ay = T
	goto a3
k:
	cS = cR << 1
	bU = bT - 1
	if T < bU {
		a2 = cS
		bT = bU
		goto bc
	}
	goto bd
j:
	if uint64(ah) <= 4503599627370495 {
		goto be
	}
	a7 = ah
	U = ay
bf:
	if 0 < U {
		goto bg
	}
	cU = int64(uint64(a7) >> (uint(base.I64_extend_i32_u(1-U)) % 64))
bh:
	y = base.F64_reinterpret_i64(cU | x&int64(-9223372036854775807-1))
	goto c
be:
	a6 = ah
	bV = ay
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = bV - 1
	cT = a6 << 1
	if uint64(a6) < 2251799813685248 {
		a6 = cT
		bV = bW
		goto bi
	}
	a7 = cT
	U = bW
	goto bf
bg:
	cU = a7 - 4503599627370496 | base.I64_extend_i32_u(U)<<52
	goto bh
aN:
	if uint32(bZ) <= 1021 {
		goto bj
	}
	J = base.F64_abs(I)
	K = base.F64_sub(base.F64_add(base.F64_add(J, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), J)
	if base.F64_gt(K, float64(0.5)) != 0 {
		goto bk
	}
	bj = base.F64_add(J, K)
	if base.F64_le(K, float64(-0.5)) == 0 {
		L = bj
		goto l
	}
	L = base.F64_add(bj, float64(1))
l:
	if cV < 0 {
		goto bl
	}
	bk = L
bm:
	bl = bk
	goto aO
bj:
	bm = base.F64_mul(I, float64(0))
	goto aP
bk:
	L = base.F64_add(base.F64_add(J, K), float64(-1))
	goto l
bl:
	bk = base.F64_neg(L)
	goto bm
aQ:
	bn = base.F64_add(d, N)
	goto aR
aS:
	bo = base.F64_add(ak, float64(-1))
	goto aT
S:
	V = b3
	goto T
U:
	if V != 0 {
		b6 = V
		goto m
	}
	d5 = base.B2i32(base.F64_ge(f, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(f, float64(-1.073741824e+09)) == 0 {
		b6 = d5
		goto m
	}
	b4 = 1
	b5 = base.I32_trunc_sat_f64_s(f) << (uint(b4) % 32)
	cg = b5
	aO = b5 | b4
	goto Y
m:
	aD = b6
	goto V
W:
	aE = 0
	d7 = m.G1
	if d7 == 2 {
		goto bn
	}
	al = f
	aG = aE
	aH = aE
bo:
	ee = m.G1
	if ee == 2 {
		goto bp
	}
	aI = aE
bq:
	el = m.G1
	b7 = 0
	if base.B2i32(el == b7)|base.B2i32(aI == b7) != 0 {
		goto br
	}
	h = aG
bs:
	eo = m.G1
	if eo != 0 {
		goto bt
	}
	aJ = base.B2i32(h == 0)
bu:
	ep = m.G1
	if ep == 0 {
		goto bv
	}
	aM = aJ
bw:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aI == 1) != 0 {
		goto bx
	}
d:
	ev = m.G1
	if ev == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eF = m.G1
	if eF == 1 {
		n = aD
		o = aC
		j = f
		k = s
		p = 3
		goto a
	}
	cf = w
	goto X
bn:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eb)))
	c1 = *(*float64)(unsafe.Add(a, uint32(aF)))
	ec = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	al = c1
	aG = ed
	aH = ec
	goto bo
n:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ce
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*float64)(unsafe.Add(a, uint32(aN))) = al
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cd
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	w = 0
	goto b
bp:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aI = ek
	goto bq
br:
	m.StepsLeft = b - 1
	em = Fn386(m, al)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		cc = aG
		cd = aH
		ce = 0
		goto n
	}
	h = em
	goto bs
bt:
	aJ = aH
	goto bu
bv:
	if aJ != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W&31 != 10 {
		goto d
	}
	if W&16384 != 0 {
		goto bz
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	er = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aK = eq
	X = er
bA:
	if X == 0 {
		goto bB
	}
	Y = X
	aL = aK + X<<2 - 4
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if es != 0 {
		goto bD
	}
	b8 = Y - 1
	if b8 != 0 {
		Y = b8
		aL = aL - 4
		goto bC
	}
	w = 1
	goto b
bz:
	aK = h + 8
	X = int32(uint32(W)>>15) & 7
	goto bA
bB:
	w = 1
	goto b
bD:
	if Y != 1 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aK)))
	if W&8192 != 0 {
		goto bE
	}
	if !(1073741824 < uint32(Z)) {
		ca = 1
		w = ca - Z<<(uint(ca)%32)
		goto b
	}
o:
	aM = Y
	goto bw
bE:
	if 1073741823 < uint32(Z) {
		goto o
	}
	b9 = 1
	w = Z<<(uint(b9)%32) | b9
	goto b
bx:
	m.StepsLeft = b - 1
	Fn352(m, h, aM)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eu = m.G1
	if eu == cb {
		cc = h
		cd = aM
		ce = cb
		goto n
	}
	goto d
by:
	w = h
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	eH = *(*int32)(unsafe.Add(a, _consts[13]))
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = eI
	ab = eH
	goto aa
ab:
	ch = 0
	eK = m.G1
	if eK == 2 {
		goto bF
	}
	aP = aa
	aQ = ab
	aR = 4
	aS = 16
	ci = ch
bG:
	eU = m.G1
	if eU == 2 {
		goto bH
	}
	cj = ch
bI:
	e1 = m.G1
	if e1 == 0 {
		goto bJ
	}
	aU = aP
	aV = ci
bK:
	e3 = m.G1
	cn = 0
	if base.B2i32(e3 == cn)|base.B2i32(cj == cn) != 0 {
		goto bL
	}
	cp = aU
bM:
	e6 = m.G1
	if e6 == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fg = m.G1
	if fg == 1 {
		n = aa
		o = ab
		j = f
		k = s
		p = 4
		goto a
	}
	l = cq
	goto ac
bF:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 20
	eO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(C)))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aP = eP
	aQ = eQ
	aR = eR
	aS = eS
	ci = eT
	goto bG
bO:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ac
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aV
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	cq = 0
	goto p
bH:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cj = e0
	goto bI
bJ:
	aT = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if aT != 0 {
		goto bP
	}
	cl = aT
	cm = 0
bQ:
	aU = cl
	aV = cm
	goto bK
bP:
	ck = aT + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = ck
	cm = e2
	goto bQ
bL:
	ac = 0
	co = 1
	m.StepsLeft = b - 1
	e4 = Fn1438(m, aV, aQ, aR, ac, ac, ac, co, aS)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == co {
		goto bO
	}
	cp = e4
	goto bM
bN:
	cq = cp
	goto p
ad:
	cr = l + 8
	*(*float64)(unsafe.Add(a, uint32(cr))) = s
	aW = cr
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4765(m, l)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		n = aW
		o = l
		j = f
		k = s
		p = 5
		goto a
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	fl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = fl
	goto ai
aj:
	cs = 0
	fn = m.G1
	if fn == 2 {
		goto bR
	}
	ae = l
	cu = cs
bS:
	fu = m.G1
	if fu == 2 {
		goto bT
	}
	cv = cs
bU:
	fB = m.G1
	if fB == 0 {
		goto bV
	}
	ag = cu
bW:
	fD = m.G1
	cw = 0
	if base.B2i32(fD == cw)|base.B2i32(cv == cw) != 0 {
		goto bX
	}
	cx = ae
bY:
	fG = m.G1
	if fG == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fQ = m.G1
	if fQ == 1 {
		n = ad
		o = l
		j = f
		k = s
		p = 6
		goto a
	}
	cA = cz
	goto ak
bR:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(ct)))
	ft = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	ae = fs
	cu = ft
	goto bS
b0:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = ae
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ag
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 8
	cz = 0
	goto q
bT:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cv = fA
	goto bU
bV:
	fC = m.G0
	af = fC - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	ag = af
	goto bW
bX:
	m.StepsLeft = b - 1
	fE = Fn171(m, 2, ag)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto b0
	}
	cx = fE
	goto bY
bZ:
	m.G0 = ag + 16
	cz = cx
	goto q
al:
	m.G0 = c + 16
	m.StepsLeft = b
	return aX
an:
	cE = 0
	fT = m.G1
	if fT == 2 {
		goto b1
	}
	cF = cE
b2:
	f0 = m.G1
	if f0 == 2 {
		goto b3
	}
	cG = cE
b4:
	f7 = m.G1
	if f7 == 0 {
		goto b5
	}
	aY = cF
b6:
	f9 = m.G1
	cH = 0
	if base.B2i32(f9 == cH)|base.B2i32(cG == cH) != 0 {
		goto b7
	}
b8:
	gb = m.G1
	if gb == 0 {
		goto b9
	}
ca:
	gm = m.G1
	if gm == 1 {
		n = cC
		o = cD
		j = bt
		k = bu
		p = 7
		goto a
	}
	goto ao
b1:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cF = fZ
	goto b2
cb:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = cI
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cJ = 4
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + cJ
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = aY
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + cJ
	goto ca
b3:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cG = f6
	goto b4
b5:
	f8 = *(*int32)(unsafe.Add(a, _consts[61]))
	aY = f8
	goto b6
b7:
	cI = 0
	m.StepsLeft = b - 1
	Fn1016(m, aY, 16891770, cI)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto cb
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2993(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, aG, aH, d, b int32
	var N, O, u, P, v, aI, aJ, aK, aL, aM, aN, aO, w, aP, Q, aQ int32
	var aR, R, x, S, T, y, e, aS, U, l, z, V, n, W, aT, A int32
	var B, aU, X, aV, aW, Y, aX, Z, aY, aZ, C, aa, a0, a1, D, E int32
	var ab, a2, f, F, ac, a3, g, a4, a5, o, a6, a7, p, G, H, q int32
	var r, s, I, a8, a9, ba, bb, bc, bd, ad, be, bf, J, K, bg, bh int32
	var bi, bj, bk, bl, bm, ae, bn, af, bo, bp, t, L, bq, ag, br, bs int32
	var ah, bt, bu, bv, bw, bx, by, bz, ai, bA, bB, bC, aj, ak, bD, al int32
	var bE, am, bF, bG, bH, bI, an, ao, k, bJ, ap, aq, ar, as, at, au int32
	var av, bK, bL, bM, bN, bO, bP, i, bQ, bR, bS int32
	j = 0
	aw = m.G1
	if aw == 2 {
		goto k
	}
	d = l0
	b = l1
	N = j
	O = j
	u = j
	P = j
	v = j
l:
	aI = m.G1
	if aI == 2 {
		goto m
	}
	w = j
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	y = N
	e = P
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	A = y
	B = O
r:
	aU = m.G1
	X = 0
	if base.B2i32(aU == X)|base.B2i32(w == X) != 0 {
		goto s
	}
	Y = A
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	G = d
	H = b
	q = Y
	r = B
	s = u
	I = v
v:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(w == 1) != 0 {
		goto w
	}
	al = s
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	ao = e
z:
	k = ao
a:
	bJ = m.G1
	if bJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aB
	b = aH
	N = aC
	O = aD
	u = aE
	P = aF
	v = aG
	goto l
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = av
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = au
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 28
	m.StepsLeft = c
	return 0
m:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	w = aO
	goto n
o:
	Q = 0
	if b == Q {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ&31 != 12 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(aR-1) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if R == 0 {
		goto b
	}
	x = R
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if x == 17120260 {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+24)))
	if S != 0 {
		x = S
		goto B
	}
b:
	T = 0
D:
	y = base.B2i32(T == 0)
	e = Q
	goto p
C:
	T = 1
	goto D
q:
	if y != 0 {
		k = e
		goto a
	}
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	l = d + 4
c:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
		goto i
	}
	if b&3 != 0 {
		goto i
	}
	n = b + 4
d:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = base.B2i32(z != W)
	if z != W {
		k = e
		goto a
	}
	A = aT
	B = z
	goto r
h:
	switch d {
	case 0:
		l = 17863916
		goto c
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	if d&1 != 0 {
		goto G
	}
	U = 17865128
H:
	l = U
	goto c
F:
	l = 17863912
	goto c
E:
	l = 17863908
	goto c
G:
	U = 17863836
	goto H
i:
	switch b {
	case 0:
		n = 17863916
		goto d
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if b&1 != 0 {
		goto K
	}
	V = 17865128
L:
	n = V
	goto d
J:
	n = 17863912
	goto d
I:
	n = 17863908
	goto d
K:
	V = 17863836
	goto L
s:
	m.StepsLeft = c - 1
	aV = Fn1043(m, d, 17120260)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		ap = d
		aq = b
		ar = A
		as = B
		at = u
		au = v
		av = 0
		goto g
	}
	Y = aV
	goto t
u:
	Z = d + 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if aY&2 == 0 {
		goto M
	}
	C = Z
N:
	aa = b + 16
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if a0&2 == 0 {
		goto O
	}
	D = aa
P:
	E = *(*int32)(unsafe.Add(a, uint32(C+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ab == 0 {
		goto Q
	}
	f = ab
R:
	F = *(*int32)(unsafe.Add(a, uint32(D+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ac == 0 {
		goto S
	}
	g = ac
T:
	if f == 0 {
		o = f
		goto e
	}
	if f&3 != 0 {
		o = f
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4&31 != 28 {
		o = f
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	o = a5
e:
	if g == 0 {
		p = g
		goto f
	}
	if g&3 != 0 {
		p = g
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6&31 != 28 {
		p = g
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	p = a7
f:
	G = p
	H = o
	q = C
	r = D
	s = E
	I = F
	goto v
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	C = aZ
	goto N
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	D = a1
	goto P
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	f = a2
	goto R
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	g = a3
	goto T
w:
	a9 = m.G1
	if a9 == 2 {
		goto U
	}
	J = s
	K = I
V:
	bg = m.G1
	if bg == 2 {
		goto W
	}
	ae = 0
X:
	bn = m.G1
	if bn == 0 {
		goto Y
	}
	t = J
	L = K
Z:
	bq = m.G1
	ag = 0
	if base.B2i32(bq == ag)|base.B2i32(ae == ag) != 0 {
		goto aa
	}
	ah = t
ab:
	bt = m.G1
	if bt == 0 {
		aj = ah
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ak = 1
	bD = m.G1
	if bD == ak {
		ap = G
		aq = H
		ar = q
		as = r
		at = s
		au = I
		av = ak
		goto g
	}
	al = aj
	goto x
U:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	J = be
	K = bf
	goto V
ac:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = L
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	aj = 0
	goto j
W:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ae = bm
	goto X
Y:
	af = 8
	bo = *(*int32)(unsafe.Add(a, uint32(K+af)))
	bp = *(*int32)(unsafe.Add(a, uint32(J+af)))
	t = bp
	L = bo
	goto Z
aa:
	m.StepsLeft = c - 1
	br = Fn4982(m, t, L)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ac
	}
	ah = br
	goto ab
y:
	if al == 0 {
		k = e
		goto a
	}
	if G != H {
		k = e
		goto a
	}
	am = 4
	bF = *(*int32)(unsafe.Add(a, uint32(q+am)))
	bG = *(*int32)(unsafe.Add(a, uint32(r+am)))
	if bF != bG {
		k = e
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if bH == bI {
		goto ad
	}
	an = 0
ae:
	ao = an
	goto z
ad:
	an = 6
	goto ae
A:
	m.StepsLeft = c
	return k
}
func Fn3204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aR, aS, aT, aU, aV, K, aW, aX, aY, c, L, ab, aZ, a0, a1 int32
	var a2, a3, a4, a5, N, a6, n, ac, a7, ad, ae, a8, z, A, a9, af int32
	var O, ba, ag, bb, bc, bd, be, bf, o, bg, bh, bi, bj, bk, g, ah int32
	var ai, e, P, bl, bm, bn, bo, bp, bq, br, h, bs, bt, aj, bu, B int32
	var d, bv, C, bw, ak, i, bx, by, bz, bA, bB, j, bC, bD, bE, bF int32
	var bG, bH, Q, al, am, an, ao, ap, bI, bJ, bK, bL, bM, bN, bO, aq int32
	var bP, ar, as, bQ, bR, p, at, q, r, bS, bT, au, av, bU, bV, R int32
	var aw, bW, S, T, U, bX, bY, ax, bZ, ay, V, W, b0, az, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, aA, b9, aB, ca, cb, cc, cd, ce, cf, k int32
	var cg, ch, ci, cj, aC, ck, cl, s, l, cm, cn, aD, co, X, cp, D int32
	var cq, cr, cs, E, F, ct, cu, cv, aE, cw, cx, G, H, cy, cz, cA int32
	var cB, cC, aF, Y, cD, aG, cE, aH, aI, aJ, cF, cG, cH, t, u, v int32
	var w, cI, cJ, cK, cL, cM, cN, x, cO, cP, cQ, cR, cS, I, cT, aK int32
	var y, J, Z, cU, aL, cV, cW, cX, aM, aN, cY, cZ, aO, aP, aQ, c0 int32
	var c1, c2, c3, c4, c5, aa, c6, c7, c8 int32
	var c9 int64
	_, _ = b1, cz
	f = 0
	aR = m.G1
	if aR == 2 {
		goto j
	}
	c = l0
	L = l1
	ab = f
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	N = f
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	z = L
	A = ab
o:
	a9 = m.G1
	if A != 0 {
		goto p
	}
	af = 1
q:
	O = 0
	ba = m.G1
	if base.B2i32(ba == O)|base.B2i32(N == O) != 0 {
		goto r
	}
	ag = O
s:
	if ag != 0 {
		goto t
	}
u:
	cS = m.G1
	if cS != 0 {
		goto v
	}
	I = base.B2i32(c == 0)
w:
	cT = m.G1
	if cT == 0 {
		goto x
	}
	Z = I
y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(N == 1) != 0 {
		goto z
	}
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	aM = Z
C:
	aN = aM
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	aX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c = aW
	L = aX
	ab = aY
	goto k
f:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aQ
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aP
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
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
	N = a5
	goto m
n:
	n = *(*int32)(unsafe.Add(a, uint32(L+16)))
	ac = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	*(*int32)(unsafe.Add(a, uint32(n+ac))) = a7
	ad = 12
	c9 = *(*int64)(unsafe.Add(a, uint32(c+ad)))
	*(*int64)(unsafe.Add(a, uint32(n+ad))) = c9
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae&-8192 | a8&8191
	z = n
	A = base.B2i32(ae&1024 == 0)
	goto o
p:
	af = a9
	goto q
r:
	ag = af
	goto s
t:
	bb = m.G1
	if bb == 2 {
		goto F
	}
	g = c
	ah = f
	ai = f
	e = z
	P = f
G:
	bl = m.G1
	if bl == 2 {
		goto H
	}
	h = f
I:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	B = ah
	d = ai
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	C = B
M:
	bw = m.G1
	ak = 0
	if base.B2i32(bw == ak)|base.B2i32(h == ak) != 0 {
		goto N
	}
O:
	aC = C
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
	s = aC
	l = P
R:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	X = g
T:
	cp = m.G1
	if cp != 0 {
		goto U
	}
	D = base.B2i32(X == 0)
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	E = D
	F = s
X:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
	aE = E
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
	G = aE
	H = F
ab:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	aI = G
	aJ = H
af:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 4) != 0 {
		goto ag
	}
ah:
	cH = m.G1
	if cH == 0 {
		goto ai
	}
g:
	cR = m.G1
	if cR == 1 {
		aP = A
		aQ = 0
		goto f
	}
	goto u
F:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = bk
	ah = bh
	ai = bi
	e = bg
	P = bj
	goto G
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = w
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	goto g
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto I
J:
	bt = m.G0
	aj = bt - 16
	m.G0 = aj
	bu = *(*int32)(unsafe.Add(a, _consts[15]))
	B = bu
	d = aj
	goto K
L:
	if B != 0 {
		aC = B
		goto P
	}
	C = d + 12
	goto M
N:
	i = 0
	bx = m.G1
	if bx == 2 {
		goto aj
	}
	Q = C
	al = i
	am = i
	an = i
	ao = i
	ap = i
ak:
	bI = m.G1
	if bI == 2 {
		goto al
	}
	aq = i
am:
	bP = m.G1
	if bP == 0 {
		goto an
	}
	p = al
	at = am
	q = ao
	r = ap
ao:
	bS = m.G1
	if bS == 0 {
		goto ap
	}
	S = p
	T = at
	U = r
aq:
	bX = m.G1
	if bX == 0 {
		goto ar
	}
	V = T
	W = an
as:
	b0 = m.G1
	az = 0
	if base.B2i32(b0 == az)|base.B2i32(aq == az) != 0 {
		goto at
	}
au:
	b3 = m.G1
	if b3 == 0 {
		goto av
	}
h:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
b:
	b8 = m.G1
	if b8 == 0 {
		goto ax
	}
i:
	cj = m.G1
	if cj == 1 {
		t = g
		u = C
		v = P
		w = 0
		goto a
	}
	goto O
aj:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Q = bC
	al = bD
	am = bE
	an = bH
	ao = bF
	ap = bG
	goto ak
ay:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	goto i
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aq = bO
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	as = ar + 32
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = *(*int32)(unsafe.Add(a, _consts[15]))
	p = bR
	at = as
	q = ar
	r = bQ
	goto ao
ap:
	if p == 0 {
		goto az
	}
	if p != r {
		R = p
		goto c
	}
	goto b
c:
	aw = q + 45
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	S = R
	T = base.B2i32(bW != 1)
	U = aw
	goto aq
aA:
	av = au + 12
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	if r == bU {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	R = bV
	goto c
az:
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(bT+28)))
	if au != 0 {
		goto aA
	}
	if r != 0 {
		R = 0
		goto c
	}
	goto b
ar:
	if T != 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bY + 28
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ+24)))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[18]))) = 0
	V = ay + 88
	W = ax
	goto as
at:
	m.StepsLeft = b - 1
	b1 = Fn5860(m, V)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ay
	}
	goto au
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+24)))
	m.StepsLeft = b - 1
	Fn4418(m, b5+80)
	a = m.M
	b = m.StepsLeft
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if b6 != 0 {
		goto aB
	}
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(q+32))) = S
	goto b
ax:
	aA = q + 36
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	cl = *(*int32)(unsafe.Add(a, _consts[62]))
	s = cl
	l = d + 8
	goto R
S:
	m.StepsLeft = b - 1
	cn = Fn3944(m, s, g, l)
	a = m.M
	b = m.StepsLeft
	aD = 1
	co = m.G1
	if co == aD {
		t = g
		u = s
		v = l
		w = aD
		goto a
	}
	X = cn
	goto T
U:
	D = X
	goto V
W:
	if D != 0 {
		aI = D
		aJ = s
		goto af
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cs = *(*int32)(unsafe.Add(a, _consts[62]))
	E = cs
	F = cr
	goto X
Y:
	m.StepsLeft = b - 1
	cu = Fn3947(m, E, e, F)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		t = E
		u = F
		v = l
		w = 2
		goto a
	}
	aE = cu
	goto Z
aa:
	cx = *(*int32)(unsafe.Add(a, _consts[62]))
	G = cx
	H = d + 4
	goto ab
ac:
	m.StepsLeft = b - 1
	cz = Fn3954(m, G, H, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		t = G
		u = H
		v = l
		w = 3
		goto a
	}
	goto ad
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	if cC == 0 {
		goto aC
	}
aD:
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&31 == 27 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH | 1024
d:
	m.G0 = d + 16
	goto g
aC:
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = aF + 36
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	aG = cD - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aG
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cE == 0 {
		goto aE
	}
aF:
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(aF+32))) = 0
	goto aF
ag:
	m.StepsLeft = b - 1
	Fn1035(m, 16846216, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		t = aI
		u = aJ
		v = l
		w = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	I = A
	goto w
x:
	if I != 0 {
		J = I
		goto e
	}
	aK = c & 3
	if aK != 0 {
		J = aK
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 == 27 {
		J = y
		goto e
	}
	if y&2048 == 0 {
		aN = y
		goto D
	}
	J = y
e:
	Z = J
	goto y
z:
	m.StepsLeft = b - 1
	Fn4765(m, z)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cV = m.G1
	if cV == aL {
		aP = Z
		aQ = aL
		goto f
	}
	goto A
B:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = cX
	goto C
E:
	cZ = *(*int32)(unsafe.Add(a, _consts[63]))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aO
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c))) = aN & 8191
	m.StepsLeft = b
	return aO
}
func Fn3316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bW, bX, bY, bZ, b0, w, b1, b2, b3, b4, b5, d, g, bb, K int32
	var L, b6, b7, b8, b9, ca, cb, cc, j, cd, N, ce, bc, cf, bd, O int32
	var cg, be, ch, ci, P, B, C, D, cj, bf, ck, cl, ab, cm, aK, cn int32
	var co, cp, cq, cr, ac, cs, ct, cu, cv, E, x, bg, bh, cw, cx, cy int32
	var cz, cA, cB, cC, Q, cD, cE, bi, h, ad, cF, bj, cG, bk, cH, cI int32
	var aL, cJ, k, cK, R, cL, cM, cN, cO, bl, cP, aM, cQ, S, cR, ae int32
	var af, cS, cT, cU, cV, cW, ag, cX, bm, cY, cZ, bn, aN, c0, ah, ai int32
	var aj, ak, c1, c2, c3, c4, c5, c6, al, c7, c8, c9, bo, bp, da, am int32
	var db, dc, an, dd, de, df, aO, dg, l, i, bq, ao, y, dh, di, T int32
	var dj, br, e, aP, dk, dl, bs, bt, dm, n, bu, dn, bv, bw, bx, F int32
	var G, U, V, do, dp, dq, dr, W, ds, dt, du, ap, X, aq, dv, dw int32
	var by, aQ, aR, dx, bz, aS, dy, aT, dz, dA, dB, dC, dD, aU, dE, dF int32
	var bA, bB, dG, dH, dI, dJ, dK, dL, dM, aV, dN, dO, dP, ar, aW, dQ int32
	var bC, dR, dS, Y, dT, dU, bD, dV, dW, bE, bF, dX, dY, dZ, d0, d1 int32
	var d2, aX, d3, d4, d5, bG, d6, aY, d7, H, bH, bI, bJ, d8, bK, d9 int32
	var bL, ea, eb, ec, as, at, au, av, ed, ee, ef, aZ, eg, I, Z, aw int32
	var ax, ay, eh, bM, ei, ej, ek, el, em, az, en, eo, ep, eq, a0, a1 int32
	var a2, bN, er, es, et, eu, ev, ew, ex, a3, ey, ez, J, aA, aB, z int32
	var eA, bO, eB, eC, eD, eE, a4, eF, a5, eG, eH, bP, eI, bQ, bR, eJ int32
	var eK, eL, eM, eN, eO, aC, eP, eQ, eR, bS, eS, bT, eT, o, p, q int32
	var r, s, t, eU, eV, eW, eX, eY, eZ, A, e0, e1, e2 int32
	var bU, e3, e4, f, c, e5, aD, e6, aE, aF, aG, e7, bV, a6, a7, e8 float64
	var aH, e9, a8, a9, ba, aI, aJ, u, v float64
	aa = 0
	bU = float64(0)
	bW = m.G1
	if bW == 2 {
		goto o
	}
	d = l0
	g = l1
	bb = aa
	K = aa
	L = aa
	f = bU
	c = bU
p:
	b6 = m.G1
	if b6 == 2 {
		goto q
	}
	j = aa
r:
	cd = m.G1
	if cd != 0 {
		goto s
	}
	N = g & 1
t:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	P = d
	B = N
	C = K
	D = L
v:
	cj = m.G1
	bf = 0
	if base.B2i32(cj == bf)|base.B2i32(j == bf) != 0 {
		goto w
	}
	ab = g
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	am = ab
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	an = P
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	aO = an
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	l = aO
	i = am
	bq = B
	ao = C
	y = D
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	T = bq
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	e = T
	aP = ao
J:
	dk = m.G1
	if dk == 0 {
		goto K
	}
	U = aP
	V = y
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	aD = f
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	W = l
P:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	aE = c
R:
	du = m.G1
	if du == 0 {
		by = W
		aQ = U
		aR = V
		a6 = aE
		a7 = base.F64_div(aD, aE)
		goto S
	}
	ap = W
	X = U
	aq = V
	aF = aD
	aG = aE
g:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
	bV = aF
U:
	by = ap
	aQ = X
	aR = aq
	a6 = aG
	a7 = bV
S:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	aS = by
	aH = a7
W:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	aY = aS
Y:
	d7 = m.G1
	if d7 == 0 {
		goto Z
	}
	H = aY
	bH = e
	bI = aQ
	bJ = aR
	a9 = aH
	ba = a6
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	as = i
	at = bH
	au = bI
	av = bJ
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	aZ = H
ae:
	eg = m.G1
	if eg == 0 {
		goto af
	}
	I = aZ
	Z = as
	aw = at
	ax = au
	ay = av
	aI = a9
	aJ = ba
e:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 8) != 0 {
		goto ag
	}
	bT = I
ah:
	eT = m.G1
	if eT == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e3 = *(*float64)(unsafe.Add(a, uint32(w)+20))
	e4 = *(*float64)(unsafe.Add(a, uint32(w)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = b1
	g = b5
	bb = b2
	K = b3
	L = b4
	f = e3
	c = e4
	goto p
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(A)+20)) = u
	*(*float64)(unsafe.Add(a, uint32(A)+28)) = v
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	m.StepsLeft = b
	return 0
q:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	j = cc
	goto r
s:
	N = bb
	goto t
u:
	if N == 0 {
		goto aj
	}
ak:
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	O = d + 4
c:
	cg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	be = d + 12
	ch = *(*int32)(unsafe.Add(a, uint32(be)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	P = be
	B = ci
	C = cg
	D = ch
	goto v
aj:
	if g == 0 {
		I = d
		Z = g
		aw = N
		ax = K
		ay = L
		aI = f
		aJ = c
		goto e
	}
	if g&2 != 0 {
		I = d
		Z = g
		aw = N
		ax = K
		ay = L
		aI = f
		aJ = c
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = base.B2i32(bc&31 != 10)
	if bc&31 != 10 {
		l = d
		i = g
		bq = cf
		ao = K
		y = L
		goto F
	}
	goto ak
h:
	switch d {
	case 0:
		O = 17863916
		goto c
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	bd = 17865128
ao:
	O = bd
	goto c
am:
	O = 17863912
	goto c
al:
	O = 17863908
	goto c
an:
	bd = 17863836
	goto ao
w:
	m.StepsLeft = b - 1
	ck = Fn2669(m, g, D)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = P
		p = g
		q = B
		r = C
		s = D
		u = f
		v = c
		t = 0
		goto a
	}
	ab = ck
	goto x
y:
	aK = 0
	cn = m.G1
	if cn == 2 {
		goto ap
	}
	E = C
	x = ab
	bg = aK
	bh = aK
aq:
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	Q = aK
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	h = bg
	ad = bh
au:
	cF = m.G1
	if ad != 0 {
		goto av
	}
	bj = 1
aw:
	if bj != 0 {
		goto ax
	}
	k = E
ay:
	cK = m.G1
	if cK != 0 {
		goto az
	}
	R = base.B2i32(k == 0)
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
aC:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto aD
	}
	aM = k
aE:
	cQ = m.G1
	if cQ == 0 {
		aN = aM
		goto i
	}
	S = aM
f:
	cR = m.G1
	if cR == 0 {
		goto aF
	}
	ae = S
	af = x
aG:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Q == 2) != 0 {
		goto aH
	}
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
	ag = ae
aK:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(Q == 3) != 0 {
		goto aL
	}
	bn = ag
aM:
	aN = bn
i:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = 1
	da = m.G1
	if da == bp {
		o = P
		p = ab
		q = B
		r = C
		s = D
		u = f
		v = c
		t = bp
		goto a
	}
	am = bo
	goto z
ap:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	E = cs
	x = cv
	bg = ct
	bh = cu
	goto aq
d:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ak
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bo = 0
	goto j
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	Q = cC
	goto as
at:
	cE = m.G0
	bi = cE - 16
	m.G0 = bi
	h = bi
	ad = base.B2i32(E&1 == 0)
	goto au
av:
	bj = cF
	goto aw
ax:
	cG = m.G1
	bk = 0
	if base.B2i32(cG == bk)|base.B2i32(Q == bk) != 0 {
		goto aO
	}
	aL = E
aP:
	cJ = m.G1
	if cJ == 0 {
		aN = aL
		goto i
	}
	k = aL
	goto ay
aO:
	m.StepsLeft = b - 1
	cH = Fn2674(m, E, x)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ah = E
		ai = x
		aj = ad
		ak = 0
		goto d
	}
	aL = cH
	goto aP
az:
	R = ad
	goto aA
aB:
	if R != 0 {
		S = k
		goto f
	}
	if k&2 != 0 {
		S = k
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if cM&31 != 10 {
		S = k
		goto f
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	cO = Fn397(m, k, x)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cP = m.G1
	if cP == bl {
		ah = k
		ai = x
		aj = R
		ak = bl
		goto d
	}
	aM = cO
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	ae = h + 12
	af = h + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2639(m, ae, af)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ah = ae
		ai = af
		aj = R
		ak = 2
		goto d
	}
	goto aI
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = cW
	goto aK
aL:
	bm = 1
	m.StepsLeft = b - 1
	cY = Fn5050(m, ag, 43, bm, h)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bm {
		ah = ag
		ai = af
		aj = R
		ak = 3
		goto d
	}
	bn = cY
	goto aM
aN:
	m.G0 = h + 16
	bo = aN
	goto j
A:
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	an = dc
	goto B
C:
	m.StepsLeft = b - 1
	de = Fn3317(m, B, am, an)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		o = an
		p = am
		q = B
		r = C
		s = D
		u = f
		v = c
		t = 2
		goto a
	}
	aO = de
	goto D
E:
	m.StepsLeft = b
	return aO
G:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	T = di&31 - 4
	goto H
I:
	switch T {
	case 0:
	default:
		I = l
		Z = i
		aw = T
		ax = ao
		ay = y
		aI = f
		aJ = c
		goto e
	case 11:
		H = l
		bH = T
		bI = ao
		bJ = y
		a9 = f
		ba = c
		goto aa
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+8)))
	e = br
	aP = br & 1
	goto J
K:
	if aP == 0 {
		goto aQ
	}
aR:
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bu = n & 1
	if bu != 0 {
		ap = l
		X = n
		aq = bu
		aF = f
		aG = c
		goto g
	}
	dn = base.B2i32(n == 0)
	if n == 0 {
		F = n
		G = dn
		goto b
	}
	bv = n & 2
	if bv != 0 {
		F = n
		G = bv
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = base.B2i32(bw&31 == 10)
	if bw&31 == 10 {
		ap = l
		X = n
		aq = bx
		aF = f
		aG = c
		goto g
	}
	F = n
	G = bx
b:
	U = F
	V = G
	goto L
aQ:
	dl = base.B2i32(e == 0)
	if e == 0 {
		F = dl
		G = y
		goto b
	}
	bs = e & 2
	if bs != 0 {
		F = bs
		G = y
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = base.B2i32(bt&31 != 10)
	if bt&31 != 10 {
		F = dm
		G = y
		goto b
	}
	goto aR
M:
	m.StepsLeft = b - 1
	e5 = Fn2869(m, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = l
		p = i
		q = e
		r = U
		s = V
		u = f
		v = c
		t = 3
		goto a
	}
	aD = e5
	goto N
O:
	dr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	W = dr
	goto P
Q:
	m.StepsLeft = b - 1
	e6 = Fn2869(m, W)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		o = W
		p = i
		q = e
		r = U
		s = V
		u = aD
		v = c
		t = 4
		goto a
	}
	aE = e6
	goto R
T:
	m.StepsLeft = b - 1
	e7 = Fn2690(m, e, X)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = ap
		p = i
		q = e
		r = X
		s = aq
		u = aF
		v = aG
		t = 5
		goto a
	}
	bV = e7
	goto U
V:
	bz = i + 8
	e8 = *(*float64)(unsafe.Add(a, uint32(bz)))
	aS = bz
	aH = base.F64_add(a7, e8)
	goto W
X:
	aT = 0
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	a8 = aH
	bA = aT
	bB = aT
aT:
	dG = m.G1
	if dG == 2 {
		goto aU
	}
	aV = aT
aV:
	dN = m.G1
	if dN == 0 {
		goto aW
	}
	ar = bA
	aW = bB
aX:
	dQ = m.G1
	bC = 0
	if base.B2i32(dQ == bC)|base.B2i32(aV == bC) != 0 {
		goto aY
	}
	Y = ar
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
a1:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aV == 1) != 0 {
		goto a2
	}
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d6 = m.G1
	if d6 == 1 {
		o = aS
		p = i
		q = e
		r = aQ
		s = aR
		u = aH
		v = a6
		t = 6
		goto a
	}
	aY = bG
	goto Y
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 16
	dD = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dD)))
	e9 = *(*float64)(unsafe.Add(a, uint32(aU)))
	dE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	a8 = e9
	bA = dF
	bB = dE
	goto aT
l:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bF
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*float64)(unsafe.Add(a, uint32(aX))) = a8
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aW
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bG = 0
	goto k
aU:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aV = dM
	goto aV
aW:
	dO = *(*int32)(unsafe.Add(a, _consts[13]))
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = dP
	aW = dO
	goto aX
aY:
	m.StepsLeft = b - 1
	dR = Fn1440(m, ar, aW, 4, 16)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bE = ar
		bF = 0
		goto l
	}
	Y = dR
	goto aZ
a0:
	*(*float64)(unsafe.Add(a, uint32(Y+8))) = a8
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4765(m, Y)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dV = m.G1
	if dV == bD {
		bE = Y
		bF = bD
		goto l
	}
	goto a3
a4:
	bG = Y
	goto k
Z:
	m.StepsLeft = b
	return aY
ab:
	bK = 8
	d9 = *(*int32)(unsafe.Add(a, uint32(H+bK)))
	bL = 12
	ea = *(*int32)(unsafe.Add(a, uint32(H+bL)))
	eb = *(*int32)(unsafe.Add(a, uint32(i+bK)))
	ec = *(*int32)(unsafe.Add(a, uint32(i+bL)))
	as = ec
	at = d9
	au = ea
	av = eb
	goto ac
ad:
	m.StepsLeft = b - 1
	ee = Fn3318(m, H, at, au, av, as, 43)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		o = H
		p = as
		q = at
		r = au
		s = av
		u = a9
		v = ba
		t = 7
		goto a
	}
	aZ = ee
	goto ae
af:
	m.StepsLeft = b
	return aZ
ag:
	bM = 0
	ei = m.G1
	if ei == 2 {
		goto a5
	}
	a0 = I
	a1 = Z
	a2 = 43
	bN = bM
a6:
	er = m.G1
	if er == 2 {
		goto a7
	}
	a3 = bM
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	aA = a0
	aB = a1
	z = bN
ba:
	eA = m.G1
	bO = 0
	if base.B2i32(eA == bO)|base.B2i32(a3 == bO) != 0 {
		goto bb
	}
bc:
	eC = m.G1
	if eC == 0 {
		goto bd
	}
	a4 = aA
be:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(a3 == 1) != 0 {
		goto bf
	}
	bP = aB
bg:
	eI = m.G1
	if eI == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eS = m.G1
	if eS == 1 {
		o = I
		p = Z
		q = aw
		r = ax
		s = ay
		u = aI
		v = aJ
		t = 8
		goto a
	}
	bT = bS
	goto ah
a5:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	eo = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(az)+12))
	a0 = en
	a1 = eo
	a2 = ep
	bN = eq
	goto a6
n:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bR
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = z
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	bS = 0
	goto m
a7:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a3 = ex
	goto a8
a9:
	ez = m.G0
	J = ez - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a0
	aA = J + 12
	aB = J + 8
	z = J
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2639(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bQ = aA
		bR = 0
		goto n
	}
	goto bc
bd:
	eD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a4 = eE
	goto be
bf:
	a5 = 1
	m.StepsLeft = b - 1
	eG = Fn5050(m, a4, a2, a5, z)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == a5 {
		bQ = a4
		bR = a5
		goto n
	}
	bP = eG
	goto bg
bh:
	m.G0 = z + 16
	bS = bP
	goto m
ai:
	m.StepsLeft = b
	return bT
}
func Fn3319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bW, bX, bY, bZ, b0, w, b1, b2, b3, b4, b5, d, g, bb, K int32
	var L, b6, b7, b8, b9, ca, cb, cc, j, cd, N, ce, bc, cf, bd, O int32
	var cg, be, ch, ci, P, B, C, D, cj, bf, ck, cl, ab, cm, aK, cn int32
	var co, cp, cq, cr, ac, cs, ct, cu, cv, E, x, bg, bh, cw, cx, cy int32
	var cz, cA, cB, cC, Q, cD, cE, bi, h, ad, cF, bj, cG, bk, cH, cI int32
	var aL, cJ, k, cK, R, cL, cM, cN, cO, bl, cP, aM, cQ, S, cR, ae int32
	var af, cS, cT, cU, cV, cW, ag, cX, bm, cY, cZ, bn, aN, c0, ah, ai int32
	var aj, ak, c1, c2, c3, c4, c5, c6, al, c7, c8, c9, bo, bp, da, am int32
	var db, dc, an, dd, de, df, aO, dg, l, i, bq, ao, y, dh, di, T int32
	var dj, br, e, aP, dk, dl, bs, bt, dm, n, bu, dn, bv, bw, bx, F int32
	var G, U, V, do, dp, dq, dr, W, ds, dt, du, ap, X, aq, dv, dw int32
	var by, aQ, aR, dx, bz, aS, dy, aT, dz, dA, dB, dC, dD, aU, dE, dF int32
	var bA, bB, dG, dH, dI, dJ, dK, dL, dM, aV, dN, dO, dP, ar, aW, dQ int32
	var bC, dR, dS, Y, dT, dU, bD, dV, dW, bE, bF, dX, dY, dZ, d0, d1 int32
	var d2, aX, d3, d4, d5, bG, d6, aY, d7, H, bH, bI, bJ, d8, bK, d9 int32
	var bL, ea, eb, ec, as, at, au, av, ed, ee, ef, aZ, eg, I, Z, aw int32
	var ax, ay, eh, bM, ei, ej, ek, el, em, az, en, eo, ep, eq, a0, a1 int32
	var a2, bN, er, es, et, eu, ev, ew, ex, a3, ey, ez, J, aA, aB, z int32
	var eA, bO, eB, eC, eD, eE, a4, eF, a5, eG, eH, bP, eI, bQ, bR, eJ int32
	var eK, eL, eM, eN, eO, aC, eP, eQ, eR, bS, eS, bT, eT, o, p, q int32
	var r, s, t, eU, eV, eW, eX, eY, eZ, A, e0, e1, e2 int32
	var bU, e3, e4, f, c, e5, aD, e6, aE, aF, aG, e7, bV, a6, a7, e8 float64
	var aH, e9, a8, a9, ba, aI, aJ, u, v float64
	aa = 0
	bU = float64(0)
	bW = m.G1
	if bW == 2 {
		goto o
	}
	d = l0
	g = l1
	bb = aa
	K = aa
	L = aa
	f = bU
	c = bU
p:
	b6 = m.G1
	if b6 == 2 {
		goto q
	}
	j = aa
r:
	cd = m.G1
	if cd != 0 {
		goto s
	}
	N = g & 1
t:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	P = d
	B = N
	C = K
	D = L
v:
	cj = m.G1
	bf = 0
	if base.B2i32(cj == bf)|base.B2i32(j == bf) != 0 {
		goto w
	}
	ab = g
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	am = ab
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	an = P
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	aO = an
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	l = aO
	i = am
	bq = B
	ao = C
	y = D
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	T = bq
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	e = T
	aP = ao
J:
	dk = m.G1
	if dk == 0 {
		goto K
	}
	U = aP
	V = y
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	aD = f
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	W = l
P:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	aE = c
R:
	du = m.G1
	if du == 0 {
		by = W
		aQ = U
		aR = V
		a6 = aE
		a7 = base.F64_div(aD, aE)
		goto S
	}
	ap = W
	X = U
	aq = V
	aF = aD
	aG = aE
g:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
	bV = aF
U:
	by = ap
	aQ = X
	aR = aq
	a6 = aG
	a7 = bV
S:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	aS = by
	aH = a7
W:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	aY = aS
Y:
	d7 = m.G1
	if d7 == 0 {
		goto Z
	}
	H = aY
	bH = e
	bI = aQ
	bJ = aR
	a9 = aH
	ba = a6
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	as = i
	at = bH
	au = bI
	av = bJ
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	aZ = H
ae:
	eg = m.G1
	if eg == 0 {
		goto af
	}
	I = aZ
	Z = as
	aw = at
	ax = au
	ay = av
	aI = a9
	aJ = ba
e:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 8) != 0 {
		goto ag
	}
	bT = I
ah:
	eT = m.G1
	if eT == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e3 = *(*float64)(unsafe.Add(a, uint32(w)+20))
	e4 = *(*float64)(unsafe.Add(a, uint32(w)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = b1
	g = b5
	bb = b2
	K = b3
	L = b4
	f = e3
	c = e4
	goto p
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(A)+20)) = u
	*(*float64)(unsafe.Add(a, uint32(A)+28)) = v
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	m.StepsLeft = b
	return 0
q:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	j = cc
	goto r
s:
	N = bb
	goto t
u:
	if N == 0 {
		goto aj
	}
ak:
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	O = d + 4
c:
	cg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	be = d + 12
	ch = *(*int32)(unsafe.Add(a, uint32(be)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	P = be
	B = ci
	C = cg
	D = ch
	goto v
aj:
	if g == 0 {
		I = d
		Z = g
		aw = N
		ax = K
		ay = L
		aI = f
		aJ = c
		goto e
	}
	if g&2 != 0 {
		I = d
		Z = g
		aw = N
		ax = K
		ay = L
		aI = f
		aJ = c
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = base.B2i32(bc&31 != 10)
	if bc&31 != 10 {
		l = d
		i = g
		bq = cf
		ao = K
		y = L
		goto F
	}
	goto ak
h:
	switch d {
	case 0:
		O = 17863916
		goto c
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	bd = 17865128
ao:
	O = bd
	goto c
am:
	O = 17863912
	goto c
al:
	O = 17863908
	goto c
an:
	bd = 17863836
	goto ao
w:
	m.StepsLeft = b - 1
	ck = Fn2669(m, g, D)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = P
		p = g
		q = B
		r = C
		s = D
		u = f
		v = c
		t = 0
		goto a
	}
	ab = ck
	goto x
y:
	aK = 0
	cn = m.G1
	if cn == 2 {
		goto ap
	}
	E = C
	x = ab
	bg = aK
	bh = aK
aq:
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	Q = aK
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	h = bg
	ad = bh
au:
	cF = m.G1
	if ad != 0 {
		goto av
	}
	bj = 1
aw:
	if bj != 0 {
		goto ax
	}
	k = E
ay:
	cK = m.G1
	if cK != 0 {
		goto az
	}
	R = base.B2i32(k == 0)
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
aC:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto aD
	}
	aM = k
aE:
	cQ = m.G1
	if cQ == 0 {
		aN = aM
		goto i
	}
	S = aM
f:
	cR = m.G1
	if cR == 0 {
		goto aF
	}
	ae = S
	af = x
aG:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Q == 2) != 0 {
		goto aH
	}
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
	ag = ae
aK:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(Q == 3) != 0 {
		goto aL
	}
	bn = ag
aM:
	aN = bn
i:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = 1
	da = m.G1
	if da == bp {
		o = P
		p = ab
		q = B
		r = C
		s = D
		u = f
		v = c
		t = bp
		goto a
	}
	am = bo
	goto z
ap:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	E = cs
	x = cv
	bg = ct
	bh = cu
	goto aq
d:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ak
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bo = 0
	goto j
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	Q = cC
	goto as
at:
	cE = m.G0
	bi = cE - 16
	m.G0 = bi
	h = bi
	ad = base.B2i32(E&1 == 0)
	goto au
av:
	bj = cF
	goto aw
ax:
	cG = m.G1
	bk = 0
	if base.B2i32(cG == bk)|base.B2i32(Q == bk) != 0 {
		goto aO
	}
	aL = E
aP:
	cJ = m.G1
	if cJ == 0 {
		aN = aL
		goto i
	}
	k = aL
	goto ay
aO:
	m.StepsLeft = b - 1
	cH = Fn2675(m, E, x)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ah = E
		ai = x
		aj = ad
		ak = 0
		goto d
	}
	aL = cH
	goto aP
az:
	R = ad
	goto aA
aB:
	if R != 0 {
		S = k
		goto f
	}
	if k&2 != 0 {
		S = k
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if cM&31 != 10 {
		S = k
		goto f
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	cO = Fn402(m, k, x)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cP = m.G1
	if cP == bl {
		ah = k
		ai = x
		aj = R
		ak = bl
		goto d
	}
	aM = cO
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	ae = h + 12
	af = h + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2639(m, ae, af)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ah = ae
		ai = af
		aj = R
		ak = 2
		goto d
	}
	goto aI
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = cW
	goto aK
aL:
	bm = 1
	m.StepsLeft = b - 1
	cY = Fn5050(m, ag, 45, bm, h)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bm {
		ah = ag
		ai = af
		aj = R
		ak = 3
		goto d
	}
	bn = cY
	goto aM
aN:
	m.G0 = h + 16
	bo = aN
	goto j
A:
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	an = dc
	goto B
C:
	m.StepsLeft = b - 1
	de = Fn3317(m, B, am, an)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		o = an
		p = am
		q = B
		r = C
		s = D
		u = f
		v = c
		t = 2
		goto a
	}
	aO = de
	goto D
E:
	m.StepsLeft = b
	return aO
G:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	T = di&31 - 4
	goto H
I:
	switch T {
	case 0:
	default:
		I = l
		Z = i
		aw = T
		ax = ao
		ay = y
		aI = f
		aJ = c
		goto e
	case 11:
		H = l
		bH = T
		bI = ao
		bJ = y
		a9 = f
		ba = c
		goto aa
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+8)))
	e = br
	aP = br & 1
	goto J
K:
	if aP == 0 {
		goto aQ
	}
aR:
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bu = n & 1
	if bu != 0 {
		ap = l
		X = n
		aq = bu
		aF = f
		aG = c
		goto g
	}
	dn = base.B2i32(n == 0)
	if n == 0 {
		F = n
		G = dn
		goto b
	}
	bv = n & 2
	if bv != 0 {
		F = n
		G = bv
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = base.B2i32(bw&31 == 10)
	if bw&31 == 10 {
		ap = l
		X = n
		aq = bx
		aF = f
		aG = c
		goto g
	}
	F = n
	G = bx
b:
	U = F
	V = G
	goto L
aQ:
	dl = base.B2i32(e == 0)
	if e == 0 {
		F = dl
		G = y
		goto b
	}
	bs = e & 2
	if bs != 0 {
		F = bs
		G = y
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = base.B2i32(bt&31 != 10)
	if bt&31 != 10 {
		F = dm
		G = y
		goto b
	}
	goto aR
M:
	m.StepsLeft = b - 1
	e5 = Fn2869(m, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = l
		p = i
		q = e
		r = U
		s = V
		u = f
		v = c
		t = 3
		goto a
	}
	aD = e5
	goto N
O:
	dr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	W = dr
	goto P
Q:
	m.StepsLeft = b - 1
	e6 = Fn2869(m, W)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		o = W
		p = i
		q = e
		r = U
		s = V
		u = aD
		v = c
		t = 4
		goto a
	}
	aE = e6
	goto R
T:
	m.StepsLeft = b - 1
	e7 = Fn2690(m, e, X)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = ap
		p = i
		q = e
		r = X
		s = aq
		u = aF
		v = aG
		t = 5
		goto a
	}
	bV = e7
	goto U
V:
	bz = i + 8
	e8 = *(*float64)(unsafe.Add(a, uint32(bz)))
	aS = bz
	aH = base.F64_sub(a7, e8)
	goto W
X:
	aT = 0
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	a8 = aH
	bA = aT
	bB = aT
aT:
	dG = m.G1
	if dG == 2 {
		goto aU
	}
	aV = aT
aV:
	dN = m.G1
	if dN == 0 {
		goto aW
	}
	ar = bA
	aW = bB
aX:
	dQ = m.G1
	bC = 0
	if base.B2i32(dQ == bC)|base.B2i32(aV == bC) != 0 {
		goto aY
	}
	Y = ar
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
a1:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aV == 1) != 0 {
		goto a2
	}
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d6 = m.G1
	if d6 == 1 {
		o = aS
		p = i
		q = e
		r = aQ
		s = aR
		u = aH
		v = a6
		t = 6
		goto a
	}
	aY = bG
	goto Y
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 16
	dD = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dD)))
	e9 = *(*float64)(unsafe.Add(a, uint32(aU)))
	dE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	a8 = e9
	bA = dF
	bB = dE
	goto aT
l:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bF
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*float64)(unsafe.Add(a, uint32(aX))) = a8
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aW
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bG = 0
	goto k
aU:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aV = dM
	goto aV
aW:
	dO = *(*int32)(unsafe.Add(a, _consts[13]))
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = dP
	aW = dO
	goto aX
aY:
	m.StepsLeft = b - 1
	dR = Fn1440(m, ar, aW, 4, 16)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bE = ar
		bF = 0
		goto l
	}
	Y = dR
	goto aZ
a0:
	*(*float64)(unsafe.Add(a, uint32(Y+8))) = a8
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4765(m, Y)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dV = m.G1
	if dV == bD {
		bE = Y
		bF = bD
		goto l
	}
	goto a3
a4:
	bG = Y
	goto k
Z:
	m.StepsLeft = b
	return aY
ab:
	bK = 8
	d9 = *(*int32)(unsafe.Add(a, uint32(H+bK)))
	bL = 12
	ea = *(*int32)(unsafe.Add(a, uint32(H+bL)))
	eb = *(*int32)(unsafe.Add(a, uint32(i+bK)))
	ec = *(*int32)(unsafe.Add(a, uint32(i+bL)))
	as = ec
	at = d9
	au = ea
	av = eb
	goto ac
ad:
	m.StepsLeft = b - 1
	ee = Fn3318(m, H, at, au, av, as, 45)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		o = H
		p = as
		q = at
		r = au
		s = av
		u = a9
		v = ba
		t = 7
		goto a
	}
	aZ = ee
	goto ae
af:
	m.StepsLeft = b
	return aZ
ag:
	bM = 0
	ei = m.G1
	if ei == 2 {
		goto a5
	}
	a0 = I
	a1 = Z
	a2 = 45
	bN = bM
a6:
	er = m.G1
	if er == 2 {
		goto a7
	}
	a3 = bM
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	aA = a0
	aB = a1
	z = bN
ba:
	eA = m.G1
	bO = 0
	if base.B2i32(eA == bO)|base.B2i32(a3 == bO) != 0 {
		goto bb
	}
bc:
	eC = m.G1
	if eC == 0 {
		goto bd
	}
	a4 = aA
be:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(a3 == 1) != 0 {
		goto bf
	}
	bP = aB
bg:
	eI = m.G1
	if eI == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eS = m.G1
	if eS == 1 {
		o = I
		p = Z
		q = aw
		r = ax
		s = ay
		u = aI
		v = aJ
		t = 8
		goto a
	}
	bT = bS
	goto ah
a5:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	eo = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(az)+12))
	a0 = en
	a1 = eo
	a2 = ep
	bN = eq
	goto a6
n:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bR
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = z
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	bS = 0
	goto m
a7:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a3 = ex
	goto a8
a9:
	ez = m.G0
	J = ez - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a0
	aA = J + 12
	aB = J + 8
	z = J
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2639(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bQ = aA
		bR = 0
		goto n
	}
	goto bc
bd:
	eD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a4 = eE
	goto be
bf:
	a5 = 1
	m.StepsLeft = b - 1
	eG = Fn5050(m, a4, a2, a5, z)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == a5 {
		bQ = a4
		bR = a5
		goto n
	}
	bP = eG
	goto bg
bh:
	m.G0 = z + 16
	bS = bP
	goto m
ai:
	m.StepsLeft = b
	return bT
}
func Fn3324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, cp, cq, cr, cs, ct, G, cu, cv, cw, cx, cy, e, c, bk, v int32
	var g, cz, cA, cB, cC, cD, cE, cF, h, cG, aG, cH, cI, bl, bm, cJ int32
	var cK, cL, cM, ah, ai, cN, bn, cO, cP, aH, cQ, w, bo, x, cR, cS int32
	var y, cT, cU, aI, cV, cW, cX, cY, cZ, H, c0, c1, c2, k, bp, bq int32
	var c3, c4, c5, c6, c7, c8, c9, z, da, br, aJ, l, db, dc, bs, bt int32
	var dd, i, de, A, I, df, bu, dg, dh, di, J, dj, bv, dk, dl, dm int32
	var dn, do, aK, dp, K, L, dq, dr, ds, dt, du, bw, dv, N, O, P int32
	var dw, dx, dy, dz, dA, dB, Q, dC, dD, dE, aL, bx, dF, aj, dG, dH int32
	var dI, dJ, dK, dL, aM, dM, dN, aN, aO, dO, dP, dQ, dR, dS, dT, dU int32
	var aP, dV, by, dW, dX, aQ, ak, dY, bz, dZ, d0, R, d1, d2, bA, d3 int32
	var d4, bB, bC, d5, d6, d7, d8, d9, ea, aR, eb, ec, ed, bD, ee, aS int32
	var ef, d, eg, bE, bF, aT, f, eh, al, ei, bG, ej, aU, bH, ek, bI int32
	var bJ, aV, aW, el, am, em, en, eo, ep, eq, S, er, es, et, eu, ev int32
	var T, U, bK, bL, bM, ew, ex, ey, ez, eA, eB, eC, aX, eD, eE, bN int32
	var an, ao, V, eF, bO, eG, bP, eH, eI, W, eJ, aY, eK, eL, aZ, eM int32
	var eN, bQ, a0, eO, bR, bS, bT, eP, bU, bV, bW, eQ, eR, eS, eT, eU int32
	var eV, X, eW, eX, eY, bX, eZ, ap, e0, bY, bZ, b0, e1, b1, a1, e2 int32
	var b2, b3, b4, b5, e3, b6, B, e4, e5, e6, e7, aq, ar, as, e8, e9 int32
	var fa, a2, fb, C, D, Y, Z, fc, b7, fd, fe, ff, fg, fh, at, fi int32
	var fj, fk, fl, a3, a4, a5, b8, fm, fn, fo, fp, fq, fr, fs, a6, ft int32
	var fu, E, au, av, t, fv, b9, fw, fx, fy, fz, a7, fA, a8, fB, fC int32
	var ca, fD, cb, cc, fE, fF, fG, fH, fI, fJ, aw, fK, fL, fM, cd, fN int32
	var a9, fO, ax, ay, az, aA, fP, ce, fQ, fR, fS, fT, fU, fV, fW, cf int32
	var fX, fY, fZ, f0, f1, f2, f3, cg, f4, f5, ba, f6, ch, ci, f7, f8 int32
	var f9, ga, gb, gc, gd, cj, ge, gf, gg, gh, gi, gj, gk, j, u, aa int32
	var ab, gl, ck, gm, cl, gn, gp, gq, bb, bc, bd, be, gr, gs, gt, cm int32
	var gu, n, o, p, q, r, s, gv, gw, gx, gy, gz, gA, ac, gB, gC int32
	var gD int32
	var cn, gE, gF, ad, F, gG, aB, gH, aC, aD, aE, aF, gI, bf, ae, af float64
	var gJ, co, bg, bh, bi, bj float64
	ag = 0
	cp = m.G1
	if cp == 2 {
		goto s
	}
	e = l0
	c = l1
	bk = ag
	v = ag
	g = ag
t:
	cz = m.G1
	if cz == 2 {
		goto u
	}
	h = ag
v:
	cG = m.G1
	if cG != 0 {
		goto w
	}
	aG = c & 1
x:
	cH = m.G1
	if cH == 0 {
		goto y
	}
	ah = aG
	ai = v
z:
	cN = m.G1
	bn = 0
	if base.B2i32(cN == bn)|base.B2i32(h == bn) != 0 {
		goto A
	}
	aH = e
B:
	cQ = m.G1
	if cQ == 0 {
		goto C
	}
	w = aH
	bo = ah
	x = ai
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	y = bo
F:
	cT = m.G1
	if cT == 0 {
		goto G
	}
H:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	aj = w
J:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	aS = aj
L:
	ef = m.G1
	if ef == 0 {
		goto M
	}
	d = aS
N:
	eg = m.G1
	if eg == 0 {
		goto O
	}
	aT = y
	f = x
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	al = aT
R:
	ei = m.G1
	if ei == 0 {
		goto S
	}
	aW = al
T:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	ap = aW
V:
	e0 = m.G1
	if e0 == 0 {
		goto W
	}
	bZ = ap
X:
	b0 = bZ
Y:
	e1 = m.G1
	if e1 == 0 {
		goto Z
	}
	a1 = b0
h:
	e2 = m.G1
	if e2 == 0 {
		goto aa
	}
	b3 = a1
ab:
	b4 = b3
ac:
	if f != 0 {
		goto ad
	}
	b5 = 17865128
ae:
	e3 = m.G1
	if e3 != 0 {
		goto af
	}
	b6 = b5
ag:
	B = b6
d:
	e4 = m.G1
	if e4 == 0 {
		goto ah
	}
	aq = d
	ar = c
	as = B
ai:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	a2 = aq
ak:
	fb = m.G1
	if fb == 0 {
		goto al
	}
	C = a2
	D = ar
	Y = as
	Z = f
f:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(h == 5) != 0 {
		goto am
	}
	a9 = C
an:
	fO = m.G1
	if fO == 0 {
		goto ao
	}
	ax = a9
	ay = D
	az = Y
	aA = Z
i:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 6) != 0 {
		goto ap
	}
aq:
	gk = m.G1
	if gk == 0 {
		goto ar
	}
	j = ax
	u = ay
	aa = az
	ab = aA
e:
	gl = m.G1
	if gl == 0 {
		goto as
	}
	bb = u
	bc = aa
	bd = ab
	be = g
at:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 7) != 0 {
		goto au
	}
	cm = j
av:
	gu = m.G1
	if gu == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = cu
	c = cy
	bk = cv
	v = cw
	g = cx
	goto t
a:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = s
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = r
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	m.StepsLeft = b
	return 0
u:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	h = cF
	goto v
w:
	aG = bk
	goto x
y:
	if aG == 0 {
		goto ax
	}
ay:
	cK = base.B2i32(c == 1)
	if c == 1 {
		ax = e
		ay = c
		az = cK
		aA = v
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = cM
	ai = cL
	goto z
ax:
	cI = base.B2i32(c == 0)
	if c == 0 {
		C = e
		D = c
		Y = cI
		Z = v
		goto f
	}
	bl = c & 2
	if bl != 0 {
		C = e
		D = c
		Y = bl
		Z = v
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = base.B2i32(bm&31 != 10)
	if bm&31 != 10 {
		w = e
		bo = cJ
		x = v
		goto D
	}
	goto ay
A:
	m.StepsLeft = b - 1
	cO = Fn3321(m, e, ah, ai, c, 3, 47)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		n = e
		o = c
		p = ah
		q = ai
		r = g
		s = 0
		goto a
	}
	aH = cO
	goto B
C:
	m.StepsLeft = b
	return aH
E:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	y = cS&31 - 4
	goto F
G:
	switch y {
	case 0:
	default:
		C = w
		D = c
		Y = y
		Z = x
		goto f
	case 11:
		d = w
		goto N
	}
	goto H
I:
	aI = 0
	cn = float64(0)
	cV = m.G1
	if cV == 2 {
		goto az
	}
	k = w
	bp = aI
	bq = aI
	ad = cn
	F = cn
aA:
	c3 = m.G1
	if c3 == 2 {
		goto aB
	}
	z = aI
aC:
	da = m.G1
	if da == 0 {
		goto aD
	}
	aJ = bp
	l = bq
aE:
	db = m.G1
	if db == 0 {
		goto aF
	}
	I = aJ
aG:
	df = m.G1
	bu = 0
	if base.B2i32(df == bu)|base.B2i32(z == bu) != 0 {
		goto aH
	}
	aB = ad
aI:
	dh = m.G1
	if dh == 0 {
		goto aJ
	}
	J = k
aK:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(z == 1) != 0 {
		goto aL
	}
	aC = F
aM:
	dl = m.G1
	if dl != 0 {
		goto aN
	}
	aD = base.F64_div(aB, aC)
aO:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(z == 2) != 0 {
		goto aP
	}
	aK = J
aQ:
	dp = m.G1
	if dp == 0 {
		goto aR
	}
	K = aK
	L = I
	aE = aD
	aF = aC
j:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(z == 3) != 0 {
		goto aS
	}
	bf = aE
aT:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(z == 4) != 0 {
		goto aU
	}
	bw = K
aV:
	dv = m.G1
	if dv == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = 1
	dF = m.G1
	if dF == bx {
		n = w
		o = c
		p = y
		q = x
		r = g
		s = bx
		goto a
	}
	aj = aL
	goto J
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gE = *(*float64)(unsafe.Add(a, uint32(H)+20))
	gF = *(*float64)(unsafe.Add(a, uint32(H)+8))
	k = c0
	bp = c1
	bq = c2
	ad = gF
	F = gE
	goto aA
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = P
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(Q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(Q)+20)) = af
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	aL = 0
	goto g
aB:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	z = c9
	goto aC
aD:
	br = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aJ = br & 1
	l = br
	goto aE
aF:
	if aJ == 0 {
		goto aX
	}
aY:
	i = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if i&1 != 0 {
		K = k
		L = i
		aE = ad
		aF = F
		goto j
	}
	if i == 0 {
		A = i
		goto c
	}
	if i&2 != 0 {
		A = i
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if de&31 == 10 {
		K = k
		L = i
		aE = ad
		aF = F
		goto j
	}
	A = i
c:
	I = A
	goto aG
aX:
	dc = base.B2i32(l == 0)
	if l == 0 {
		A = dc
		goto c
	}
	bs = l & 2
	if bs != 0 {
		A = bs
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	dd = base.B2i32(bt&31 != 10)
	if bt&31 != 10 {
		A = dd
		goto c
	}
	goto aY
aH:
	m.StepsLeft = b - 1
	gG = Fn2869(m, l)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		N = k
		O = I
		ae = ad
		af = F
		P = 0
		goto b
	}
	aB = gG
	goto aI
aJ:
	di = *(*int32)(unsafe.Add(a, uint32(k+12)))
	J = di
	goto aK
aL:
	m.StepsLeft = b - 1
	gH = Fn2869(m, J)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dk = m.G1
	if dk == bv {
		N = J
		O = I
		ae = aB
		af = F
		P = bv
		goto b
	}
	aC = gH
	goto aM
aN:
	aD = aB
	goto aO
aP:
	m.StepsLeft = b - 1
	dn = Fn2644(m, aD)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		N = J
		O = I
		ae = aD
		af = aC
		P = 2
		goto b
	}
	aK = dn
	goto aQ
aR:
	aL = aK
	goto g
aS:
	m.StepsLeft = b - 1
	gI = Fn2690(m, l, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		N = K
		O = L
		ae = aE
		af = aF
		P = 3
		goto b
	}
	bf = gI
	goto aT
aU:
	m.StepsLeft = b - 1
	dt = Fn2644(m, bf)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		N = K
		O = L
		ae = bf
		af = aF
		P = 4
		goto b
	}
	bw = dt
	goto aV
aW:
	aL = bw
	goto g
K:
	dH = m.G1
	if dH == 2 {
		goto aZ
	}
	aN = aj
	aO = c
	co = float64(0)
a0:
	dO = m.G1
	if dO == 2 {
		goto a1
	}
	aP = 0
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
	aQ = aN
	ak = aO
	bj = co
a4:
	dY = m.G1
	bz = 0
	if base.B2i32(dY == bz)|base.B2i32(aP == bz) != 0 {
		goto a5
	}
	R = ak
a6:
	d1 = m.G1
	if d1 == 0 {
		goto a7
	}
a8:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aP == 1) != 0 {
		goto a9
	}
ba:
	d4 = m.G1
	if d4 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ee = m.G1
	if ee == 1 {
		n = aj
		o = c
		p = y
		q = x
		r = g
		s = 2
		goto a
	}
	aS = bD
	goto L
aZ:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 16
	dL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	gJ = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = dM
	aO = dN
	co = gJ
	goto a0
l:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bC
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bB
	*(*float64)(unsafe.Add(a, uint32(aR)+8)) = bj
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	bD = 0
	goto k
a1:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aP = dU
	goto a2
a3:
	by = 8
	bg = *(*float64)(unsafe.Add(a, uint32(aN+by)))
	bh = *(*float64)(unsafe.Add(a, uint32(aO+by)))
	if base.F64_ne(bh, float64(0)) != 0 {
		goto bc
	}
	if base.F64_eq(bg, float64(0)) != 0 {
		bi = math.Float64frombits(uint64(0x7ff8000000000000))
		goto m
	}
	bi = base.F64_mul(base.F64_mul(bg, base.F64_copysign(float64(1), bh)), math.Float64frombits(uint64(0x7ff0000000000000)))
m:
	dW = *(*int32)(unsafe.Add(a, _consts[13]))
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = dX
	ak = dW
	bj = bi
	goto a4
bc:
	bi = base.F64_div(bg, bh)
	goto m
a5:
	m.StepsLeft = b - 1
	dZ = Fn1440(m, aQ, ak, 4, 16)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bB = ak
		bC = 0
		goto l
	}
	R = dZ
	goto a6
a7:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = bj
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4765(m, R)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d3 = m.G1
	if d3 == bA {
		bB = R
		bC = bA
		goto l
	}
	goto ba
bb:
	bD = R
	goto k
M:
	m.StepsLeft = b
	return aS
O:
	bE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bF = base.B2i32(bE == 1)
	if bE == 1 {
		ax = d
		ay = c
		az = bF
		aA = x
		goto i
	}
	aT = bF
	f = d & 1
	goto P
Q:
	if f != 0 {
		a1 = aT
		goto h
	}
	al = base.B2i32(d == 0)
	goto R
S:
	if al != 0 {
		aV = al
		goto n
	}
	bG = d & 2
	if bG != 0 {
		aV = bG
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = ej&31 - 10
	switch aU {
	case 0:
		a1 = aU
		goto h
	default:
		aV = aU
	case 5:
		goto bd
	}
n:
	aW = aV
	goto T
bd:
	bH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ek = base.B2i32(bH != 3)
	if bH != 3 {
		j = d
		u = c
		aa = ek
		ab = f
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bJ = base.B2i32(bI == 3)
	if bI == 3 {
		b0 = bJ
		goto Y
	}
	j = d
	u = c
	aa = bJ
	ab = f
	goto e
U:
	am = 0
	em = m.G1
	if em == 2 {
		goto be
	}
	T = d
	U = 3
	bK = am
	bL = am
	bM = am
bf:
	ew = m.G1
	if ew == 2 {
		goto bg
	}
	aX = am
bh:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	an = bK
	ao = bL
	V = bM
bj:
	eF = m.G1
	if ao != 0 {
		goto bk
	}
	bO = 1
bl:
	if bO != 0 {
		goto bm
	}
	bT = an
bn:
	eP = m.G1
	if eP == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eZ = m.G1
	if eZ == 1 {
		n = d
		o = c
		p = aW
		q = f
		r = g
		s = 3
		goto a
	}
	ap = bX
	goto V
be:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 20
	eq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	es = *(*int32)(unsafe.Add(a, uint32(S)+8))
	et = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = er
	U = ev
	bK = es
	bL = et
	bM = eu
	goto bf
p:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bW
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = V
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	bX = 0
	goto o
bg:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aX = eC
	goto bh
bi:
	eE = m.G0
	bN = eE - 16
	m.G0 = bN
	an = 6
	ao = base.B2i32(T == U)
	V = bN
	goto bj
bk:
	bO = eF
	goto bl
bm:
	eG = m.G1
	bP = 0
	if base.B2i32(eG == bP)|base.B2i32(aX == bP) != 0 {
		goto bp
	}
	W = an
bq:
	eJ = m.G1
	if eJ != 0 {
		goto br
	}
	aY = base.B2i32(W != 10)
bs:
	eK = m.G1
	if eK == 0 {
		goto bt
	}
bu:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aX == 1) != 0 {
		goto bv
	}
	bQ = W
bw:
	a0 = bQ
bx:
	eO = m.G1
	if eO != 0 {
		goto by
	}
	if a0&-3 != 0 {
		goto bz
	}
	bR = 0
bA:
	bS = bR
bB:
	bT = bS
	goto bn
bp:
	m.StepsLeft = b - 1
	eH = Fn4917(m, T, U)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bU = an
		bV = ao
		bW = 0
		goto p
	}
	W = eH
	goto bq
br:
	aY = ao
	goto bs
bt:
	if aY != 0 {
		a0 = W
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	goto bu
bv:
	aZ = 1
	m.StepsLeft = b - 1
	eM = Fn5050(m, T, 140, aZ, V)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == aZ {
		bU = W
		bV = aY
		bW = aZ
		goto p
	}
	bQ = eM
	goto bw
by:
	bS = a0
	goto bB
bz:
	bR = 6
	goto bA
bo:
	m.G0 = V + 16
	bX = bT
	goto o
W:
	bY = base.B2i32(ap == 0)
	if ap == 0 {
		j = d
		u = c
		aa = bY
		ab = f
		goto e
	}
	bZ = bY
	goto X
Z:
	if d == 0 {
		goto bC
	}
	if d&2 == 0 {
		B = d + 4
		goto d
	}
bC:
	b1 = 17863916
	switch d {
	case 0:
		B = b1
		goto d
	default:
		b4 = b1
		goto ac
	case 2:
		goto bD
	case 6:
	}
	B = 17863912
	goto d
bD:
	B = 17863908
	goto d
aa:
	b2 = base.B2i32(d != 3)
	if d != 3 {
		j = d
		u = c
		aa = b2
		ab = f
		goto e
	}
	b3 = b2
	goto ab
ad:
	b5 = 17863836
	goto ae
af:
	b6 = b4
	goto ag
ah:
	e5 = *(*int32)(unsafe.Add(a, uint32(B)))
	e6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = e5
	ar = e7
	as = e6
	goto ai
aj:
	m.StepsLeft = b - 1
	e9 = Fn3317(m, aq, as, ar)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		n = aq
		o = ar
		p = as
		q = f
		r = g
		s = 4
		goto a
	}
	a2 = e9
	goto ak
al:
	m.StepsLeft = b
	return a2
am:
	b7 = 0
	fd = m.G1
	if fd == 2 {
		goto bE
	}
	a3 = C
	a4 = D
	a5 = 47
	b8 = b7
bF:
	fm = m.G1
	if fm == 2 {
		goto bG
	}
	a6 = b7
bH:
	ft = m.G1
	if ft == 0 {
		goto bI
	}
	au = a3
	av = a4
	t = b8
bJ:
	fv = m.G1
	b9 = 0
	if base.B2i32(fv == b9)|base.B2i32(a6 == b9) != 0 {
		goto bK
	}
bL:
	fx = m.G1
	if fx == 0 {
		goto bM
	}
	a7 = au
bN:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(a6 == 1) != 0 {
		goto bO
	}
	ca = av
bP:
	fD = m.G1
	if fD == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fN = m.G1
	if fN == 1 {
		n = C
		o = D
		p = Y
		q = Z
		r = g
		s = 5
		goto a
	}
	a9 = cd
	goto an
bE:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 16
	fh = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(at)))
	fj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a3 = fi
	a4 = fj
	a5 = fk
	b8 = fl
	goto bF
r:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = cc
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = t
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 16
	cd = 0
	goto q
bG:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	a6 = fs
	goto bH
bI:
	fu = m.G0
	E = fu - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a3
	au = E + 12
	av = E + 8
	t = E
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn2639(m, au, av)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		cb = au
		cc = 0
		goto r
	}
	goto bL
bM:
	fy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a7 = fz
	goto bN
bO:
	a8 = 1
	m.StepsLeft = b - 1
	fB = Fn5050(m, a7, a5, a8, t)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == a8 {
		cb = a7
		cc = a8
		goto r
	}
	ca = fB
	goto bP
bQ:
	m.G0 = t + 16
	cd = ca
	goto q
ao:
	m.StepsLeft = b
	return a9
ap:
	ce = 0
	fQ = m.G1
	if fQ == 2 {
		goto bR
	}
	cf = ce
bS:
	fX = m.G1
	if fX == 2 {
		goto bT
	}
	cg = ce
bU:
	f4 = m.G1
	if f4 == 0 {
		goto bV
	}
	ba = cf
bW:
	f6 = m.G1
	ch = 0
	if base.B2i32(f6 == ch)|base.B2i32(cg == ch) != 0 {
		goto bX
	}
bY:
	f8 = m.G1
	if f8 == 0 {
		goto bZ
	}
b0:
	gj = m.G1
	if gj == 1 {
		n = ax
		o = ay
		p = az
		q = aA
		r = g
		s = 6
		goto a
	}
	goto aq
bR:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cf = fW
	goto bS
b1:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = ci
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + cj
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ba
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + cj
	goto b0
bT:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cg = f3
	goto bU
bV:
	f5 = *(*int32)(unsafe.Add(a, _consts[61]))
	ba = f5
	goto bW
bX:
	ci = 0
	m.StepsLeft = b - 1
	Fn1016(m, ba, 16891770, ci)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto b1
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ck = 8
	gm = *(*int32)(unsafe.Add(a, uint32(j+ck)))
	cl = 12
	gn = *(*int32)(unsafe.Add(a, uint32(j+cl)))
	gp = *(*int32)(unsafe.Add(a, uint32(u+ck)))
	gq = *(*int32)(unsafe.Add(a, uint32(u+cl)))
	bb = gq
	bc = gm
	bd = gn
	be = gp
	goto at
au:
	m.StepsLeft = b - 1
	gs = Fn3321(m, j, bc, bd, be, bb, 47)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		n = j
		o = bb
		p = bc
		q = bd
		r = be
		s = 7
		goto a
	}
	cm = gs
	goto av
aw:
	m.StepsLeft = b
	return cm
}
func Fn3483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bR, bS, bT, bU, bV, c, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, O, aB, t, aC, aD, P, aE, a9 int32
	var Q, ba, bb, R, S, T, U, V, W, cd, ce, cf, cg, ch, ci, cj int32
	var g, ck, cl, cm, bc, cn, co, u, v, X, f, w, ad, cp, bd, be int32
	var cq, cr, cs, ct, cu, ae, cv, cw, cx, cy, af, aF, aG, bf, cz, cA int32
	var cB, cC, cD, cE, cF, bg, cG, cH, aH, cI, bh, cJ, cK, bi, cL, cM int32
	var cN, cO, cP, cQ, cR, ag, cS, cT, cU, bj, cV, Y, cW, cX, ah, bk int32
	var cY, cZ, bl, c0, bm, h, c1, ai, c2, bn, bo, i, bp, j, k, l int32
	var n, o, aI, bq, br, bs, bt, p, c3, bu, bv, bw, x, bx, aj, q int32
	var ak, c4, al, c5, by, c6, y, am, c7, bz, bA, an, c8, bB, aJ, c9 int32
	var Z, da, db, dc, dd, ao, ap, aa, de, df, dg, dh, di, dj, aK, dk int32
	var dl, dm, aq, aL, ar, dn, do, dp, dq, dr, ds, dt, aM, du, bC, dv int32
	var dw, as, dx, bD, dy, dz, bE, bF, dA, dB, dC, dD, dE, dF, aN, dG int32
	var dH, dI, bG, dJ, at, dK, aO, bH, ab, r, s, dL, bI, au, bJ, aP int32
	var aQ, aR, dM, bK, aS, aT, aU, aV, dN, dO, av, dP, dQ, dR, ac, aw int32
	var ax, aW, ay, dS, dT, dU, dV, az, aA, bL, bM, bN, bO, bP, bQ, dW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, dX, dY, dZ, d0 int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, d1, d2 int32
	var d3, d4, d5, d6, d, d7, d8, d9 int32
	_, _ = dT, dY
	e = 0
	bR = m.G1
	if bR == 2 {
		goto h
	}
	O = l0
	aB = l1
	t = l2
	aC = l3
	aD = l4
	P = l5
	aE = e
	a9 = e
	Q = e
	ba = e
	bb = e
	R = e
	S = e
	T = e
	U = e
	V = e
	W = e
i:
	cd = m.G1
	if cd == 2 {
		goto j
	}
	g = e
k:
	ck = m.G1
	if ck == 0 {
		goto l
	}
	u = aB
	v = aD
	X = P
	f = a9
	w = ba
	ad = bb
m:
	cp = m.G1
	bd = 0
	if base.B2i32(cp == bd)|base.B2i32(g == bd) != 0 {
		goto n
	}
	Y = aE
o:
	cW = m.G1
	cX = m.G1
	if cX != 0 {
		goto p
	}
	ah = base.B2i32(w <= 0)
q:
	if ah != 0 {
		goto r
	}
	bk = 1
s:
	if bk != 0 {
		goto t
	}
	h = Y
u:
	c1 = m.G1
	if c1 != 0 {
		goto v
	}
	ai = base.B2i32(t <= 0)
w:
	c2 = m.G1
	if c2 == 0 {
		goto x
	}
	bo = ai
	i = w
	bp = R
	j = S
	k = T
	l = U
	n = V
	o = W
y:
	aI = bo
	bq = u
	br = v
	bs = X
	bt = Q
	p = bp
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	bv = bq
	bw = bs
B:
	x = aI
	bx = bv
	aj = br
	q = bw
	ak = bt
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = m.G1
	if c4 != 0 {
		goto D
	}
	al = base.B2i32(f == 2)
E:
	c5 = m.G1
	if c5 == 0 {
		goto F
	}
	ao = al
	ap = aj
	aa = ak
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	at = ao
I:
	dK = m.G1
	if dK == 0 {
		goto J
	}
	bH = ap
K:
	ab = at
	r = bH
	s = aa
b:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	aP = x
	aQ = ab
	aR = q
M:
	dM = m.G1
	if dM == 0 {
		goto N
	}
	bK = aP
	aS = aQ
	aT = r
	aU = aR
	aV = s
O:
	dN = m.G1
	if dN == 0 {
		goto P
	}
	av = bK
Q:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
S:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	ac = av
	aw = aS
	ax = aT
	aW = aU
	ay = aV
U:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	dV = m.G1
	if dV == 0 {
		goto X
	}
	bN = ac
	bO = aw
	bP = aW
	bQ = p
Y:
	dW = m.G1
	if dW == 0 {
		goto c
	}
	aX = bN
	aY = bO
	aZ = ax
	a0 = bP
	a1 = ay
	a2 = i
	a3 = bQ
	a4 = j
	a5 = k
	a6 = l
	a7 = n
	a8 = o
d:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
c:
	d0 = m.G1
	if d0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 68
	bV = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = bW
	aB = cc
	t = bX
	aC = bY
	aD = bZ
	P = b0
	aE = b2
	a9 = b1
	Q = b3
	ba = b4
	bb = b5
	R = b6
	S = b7
	T = b8
	U = b9
	V = ca
	W = cb
	goto i
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = N
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = L
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 68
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
	g = cj
	goto k
l:
	cl = *(*int32)(unsafe.Add(a, uint32(P+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(P+12)))
	bc = P + 8
	cn = *(*int32)(unsafe.Add(a, uint32(bc)))
	co = *(*int32)(unsafe.Add(a, uint32(aD+60)))
	u = aB - O
	v = co
	X = bc
	f = cm
	w = cl
	ad = cn
	goto m
n:
	be = 0
	cq = m.G1
	if cq == 2 {
		goto ab
	}
	af = O
	aF = u
	aG = v
	bf = be
ac:
	cz = m.G1
	if cz == 2 {
		goto ad
	}
	bg = be
ae:
	cG = m.G1
	if cG == 0 {
		goto af
	}
	aH = bf
ag:
	cI = m.G1
	bh = 0
	if base.B2i32(cI == bh)|base.B2i32(bg == bh) != 0 {
		goto ah
	}
	bi = af
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = m.G1
	if cV == 1 {
		z = O
		A = u
		B = v
		C = X
		D = aE
		E = Q
		F = w
		G = R
		H = S
		I = T
		J = U
		K = V
		L = W
		N = 0
		goto a
	}
	Y = bj
	goto o
ab:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	cw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = cv
	aF = cw
	aG = cx
	bf = cy
	goto ac
ak:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aH
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	bj = 0
	goto e
ad:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	bg = cF
	goto ae
af:
	cH = *(*int32)(unsafe.Add(a, _consts[56]))
	aH = cH
	goto ag
ah:
	m.StepsLeft = b - 1
	cJ = Fn3998(m, aH, af, aF, aG)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto ak
	}
	bi = cJ
	goto ai
aj:
	bj = bi
	goto e
p:
	ah = O
	goto q
r:
	bk = cW
	goto s
t:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 1) != 0 {
		goto al
	}
	bm = Y
am:
	h = bm
	goto u
al:
	m.StepsLeft = b - 1
	cZ = Fn4345(m, Y)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c0 = m.G1
	if c0 == bl {
		z = ah
		A = u
		B = v
		C = X
		D = Y
		E = Q
		F = w
		G = R
		H = S
		I = T
		J = U
		K = V
		L = W
		N = bl
		goto a
	}
	bm = cZ
	goto am
v:
	ai = ah
	goto w
x:
	if ai != 0 {
		aX = ai
		aY = u
		aZ = v
		a0 = X
		a1 = Q
		a2 = w
		a3 = R
		a4 = S
		a5 = T
		a6 = U
		a7 = V
		a8 = W
		goto d
	}
	bn = 1
	bo = 0
	i = f + 12
	bp = bn
	j = t - bn
	k = f + 20
	l = f + 24
	n = f + 28
	o = f + 8
	goto y
A:
	bu = aI << 2
	bv = bu
	bw = aC + bu
	goto B
D:
	al = bx
	goto E
F:
	if al != 0 {
		ab = al
		r = aj
		s = ak
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	c6 = base.B2i32(by == 0)
	if by == 0 {
		bK = x
		aS = c6
		aT = aj
		aU = q
		aV = ak
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	c7 = base.B2i32(am <= y)
	if am <= y {
		ab = y
		r = am
		s = c7
		goto b
	}
	bz = 0
	bA = base.B2i32(bz <= y)
	if bA == bz {
		goto an
	}
	bB = y
ao:
	aJ = bB << 2
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ+c9)))
	da = base.B2i32(Z == -1)
	if Z == -1 {
		ab = Z
		r = aJ
		s = da
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+aJ)))
	ao = Z
	ap = dd - Z
	aa = db
	goto G
an:
	an = y + am
	c8 = base.B2i32(an <= 0)
	if an <= 0 {
		ab = an
		r = c8
		s = bA
		goto b
	}
	bB = an
	goto ao
H:
	df = m.G1
	if df == 2 {
		goto ap
	}
	aq = aa
	aL = ao
	ar = ap
aq:
	dn = m.G1
	if dn == 2 {
		goto ar
	}
	aM = 0
as:
	du = m.G1
	bC = 0
	if base.B2i32(du == bC)|base.B2i32(aM == bC) != 0 {
		goto at
	}
	as = ar
au:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aM == 1) != 0 {
		goto av
	}
aw:
	dz = m.G1
	if dz == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		z = x
		A = ao
		B = ap
		C = q
		D = h
		E = aa
		F = i
		G = p
		H = j
		I = k
		J = l
		K = n
		L = o
		N = 2
		goto a
	}
	at = bG
	goto I
ap:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aK)))
	dl = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aq = dk
	aL = dl
	ar = dm
	goto aq
g:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bF
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aq
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bE
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bG = 0
	goto f
ar:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aM = dt
	goto as
at:
	m.StepsLeft = b - 1
	dv = Fn4066(m, aq, aL, ar)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bE = ar
		bF = 0
		goto g
	}
	as = dv
	goto au
av:
	m.StepsLeft = b - 1
	Fn4052(m, as, aq)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dy = m.G1
	if dy == bD {
		bE = as
		bF = bD
		goto g
	}
	goto aw
ax:
	bG = as
	goto f
J:
	aO = at & -3
	if aO != 0 {
		ac = x
		aw = at
		ax = aO
		aW = q
		ay = aa
		goto U
	}
	bH = aO
	goto K
L:
	bI = q + 4
	au = x + 1
	bJ = base.B2i32(t != au)
	if t != au {
		x = au
		bx = bJ
		aj = r
		q = bI
		ak = s
		goto C
	}
	aP = au
	aQ = bJ
	aR = bI
	goto M
N:
	if p == 0 {
		goto c
	}
	aX = aP
	aY = aQ
	aZ = r
	a0 = aR
	a1 = s
	a2 = i
	a3 = p
	a4 = j
	a5 = k
	a6 = l
	a7 = n
	a8 = o
	goto d
P:
	dO = *(*int32)(unsafe.Add(a, _consts[11]))
	av = dO
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1016(m, av, 16865441, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		z = av
		A = aS
		B = aT
		C = aU
		D = h
		E = aV
		F = i
		G = p
		H = j
		I = k
		J = l
		K = n
		L = o
		N = 3
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	dT = Fn1661(m, ad, h, aw)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		z = ac
		A = aw
		B = ax
		C = aW
		D = h
		E = ay
		F = i
		G = p
		H = j
		I = k
		J = l
		K = n
		L = o
		N = 4
		goto a
	}
	goto W
X:
	az = base.B2i32(ac == j)
	aA = 0
	bL = ac + 1
	bM = base.B2i32(az == aA)
	if az == aA {
		aI = bL
		bq = bM
		br = ax
		bs = az
		bt = ay
		p = aA
		goto z
	}
	bN = bL
	bO = bM
	bP = az
	bQ = aA
	goto Y
Z:
	m.StepsLeft = b - 1
	dY = Fn1661(m, ad, h, 2)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		z = aX
		A = aY
		B = aZ
		C = a0
		D = h
		E = a1
		F = a2
		G = a3
		H = a4
		I = a5
		J = a6
		K = a7
		L = a8
		N = 5
		goto a
	}
	goto c
aa:
	m.StepsLeft = b
	return 0
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, b, f, t, N, O, P, Q, R, S, T, U int32
	var V, W, X, a1, a2, a3, a4, a5, a6, a7, Y, a8, a9, u, ba, Z int32
	var aa, bb, v, w, ab, bc, ac, ad, bd, x, ae, be, af, ag, ah, o int32
	var y, z, A, B, C, ai, D, aj, h, ak, al, bf, bg, bh, am, bi int32
	var E, an, bj, p, q, n, l, j, bk, ao, bl, ap, bm, bn, aq, ar int32
	var i, bo, as, r, bp, bq, F, br, at, au, av, G, H, I, J, bs int32
	var s, K, bt, aw, k, bu, bv, bw, bx, ax, L, ay, az, aA, aB, by int32
	var aC, bz, aD, bA, aE, bB, bC, aF, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, e, bM, bN, bO int32
	var aG, aH int64
	g = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	b = l0
	f = l1
	t = l2
	N = g
	O = g
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
	V = g
	W = g
	X = g
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	Y = g
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	u = O
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	v = N
	w = u
	ab = Q
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	x = w
	ae = ab
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	ah = P
	o = S
	y = T
	z = U
	A = V
	B = W
	C = X
q:
	ai = t
	D = v
	aj = x
	h = ah
	ak = ae
	al = R
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = m.G1
	if bf == 0 {
		goto s
	}
	p = ai
	q = D
	n = aj
	l = ak
	j = al
t:
	bk = m.G1
	if bk|l == 0 {
		goto u
	}
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(Y == ap) != 0 {
		goto v
	}
	aq = n
w:
	ar = q
	i = aq
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	at = ar
	au = l
	av = j
z:
	G = at
	H = i
	I = au
	J = av
b:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	aw = h
B:
	k = aw
a:
	bu = m.G1
	if bu == 0 {
		goto C
	}
c:
	bD = m.G1
	if bD == 0 {
		goto D
	}
d:
	bE = m.G1
	if bE == 0 {
		goto E
	}
F:
	m.StepsLeft = c
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 56
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aN
	f = a0
	t = aO
	N = aP
	O = aQ
	P = aR
	Q = aS
	R = aT
	S = aU
	T = aV
	U = aW
	V = aX
	W = aY
	X = aZ
	goto g
G:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = C
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 56
	m.StepsLeft = c
	return
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = a7
	goto i
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	u = base.B2i32(a9 == 0)
	goto k
l:
	if u == 0 {
		goto H
	}
I:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	goto d
J:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	v = Z
	w = base.B2i32(aa != bb)
	ab = aa
	goto m
H:
	Z = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if Z != 0 {
		goto J
	}
	goto I
n:
	if w != 0 {
		goto c
	}
	ac = 4
	ad = *(*int32)(unsafe.Add(a, uint32(b+ac)))
	bd = *(*int32)(unsafe.Add(a, uint32(f+ac)))
	if ad != bd {
		goto c
	}
	x = base.B2i32(0 < v)
	ae = ad
	goto o
p:
	if x != 0 {
		af = 29
		ag = 28
		ah = 0
		o = b + ag
		y = t + 8
		z = b + af
		A = f + af
		B = f + ag
		C = f + 24
		goto q
	}
	k = 0
	goto a
s:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if bg <= h {
		k = h
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	am = h + o
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bh != bi {
		k = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(E+12)))
	p = am
	q = E
	n = an
	l = base.B2i32(an != bj)
	j = D + o
	goto t
u:
	ao = 0
	if uint32(p) < uint32(j) {
		ar = ao
		i = n
		goto x
	}
	G = ao
	H = n
	I = l
	J = j
	goto b
v:
	m.StepsLeft = c - 1
	bm = Fn3529(m, p, j, q)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto G
	}
	aq = bm
	goto w
y:
	if i < 2 {
		goto K
	}
	as = h + z
	r = 0
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+A+r))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r+as))))
	if bp != bq {
		k = h
		goto a
	}
	F = r + 1
	br = base.B2i32(i-1 != F)
	if i-1 != F {
		r = F
		goto L
	}
	at = i
	au = br
	av = as
	goto z
K:
	G = i
	H = i
	I = l
	J = j
	goto b
A:
	s = G + h
	K = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bt = base.B2i32(s < K)
	if s < K {
		ai = bt
		D = K
		aj = H
		h = s
		ak = I
		al = J
		goto r
	}
	aw = s
	goto B
C:
	bv = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bv == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if k < bw {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bx <= k {
		goto M
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
M:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	ax = 20
	L = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	ay = b + ax
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 0 <= az {
		goto N
	}
	aA = L
O:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
P:
	aB = 8
	by = *(*int32)(unsafe.Add(a, uint32(f+aB)))
	aC = b + aB
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = by & bz
	aD = 12
	bA = *(*int32)(unsafe.Add(a, uint32(f+aD)))
	aE = b + aD
	bB = *(*int32)(unsafe.Add(a, uint32(aE)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bC != 0 {
		goto Q
	}
	aF = 0
R:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	m.StepsLeft = c
	return
N:
	if L < 0 {
		goto P
	}
	aA = az | L
	goto O
Q:
	aF = bA & bB
	goto R
D:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	goto d
E:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(bF)
	goto F
}
func Fn3551(m *base.Module, l0 int32) int32 {
	var a int32
	if 0 <= l0 {
		goto a
	}
	switch l0 + 403 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 180:
		goto f
	case 181:
		goto g
	case 182:
		goto h
	case 183:
		goto i
	case 184:
		goto j
	case 185:
		goto k
	case 186:
		goto l
	case 187:
		goto m
	case 188:
		goto n
	case 189:
		goto o
	case 191:
		goto p
	case 192:
		goto q
	case 193:
		goto r
	case 194:
		goto s
	case 195:
		goto t
	case 196:
		goto u
	case 197:
		goto v
	case 198:
		goto w
	case 199:
		goto x
	case 200:
		goto y
	case 201:
		goto z
	case 202:
		goto A
	case 203:
		goto B
	case 279:
		goto C
	case 280:
		goto D
	case 281:
		goto E
	case 282:
		goto F
	case 284:
		goto G
	case 285:
		goto H
	case 286:
		goto I
	case 287:
		goto J
	case 288:
		goto K
	case 289:
		goto L
	case 290:
		goto M
	case 291:
		goto N
	case 292:
		goto O
	case 293:
		goto P
	case 294:
		goto Q
	case 295:
		goto R
	case 297:
		goto S
	case 298:
		goto T
	case 299:
		goto U
	case 300:
		goto V
	case 301:
		goto W
	case 302:
		goto X
	case 303:
		goto Y
	case 373:
		goto Z
	case 381:
		goto aa
	case 382:
		goto ab
	case 387:
		goto ac
	case 388:
		goto ad
	case 389:
		goto ae
	case 390:
		goto af
	case 391:
		goto ag
	case 392:
		goto ah
	case 397:
		goto ai
	case 398:
		goto aj
	case 401:
		goto ak
	case 402:
		a = 16829677
		goto al
	}
	a = 16848141
al:
	return a
a:
	return 0
b:
	return 16795987
c:
	return 16818524
d:
	return 16835303
e:
	return 16835198
r:
	return 16860106
f:
	return 16777277
g:
	return 16777868
h:
	return 16819812
i:
	return 16823874
j:
	return 16886199
k:
	return 16851393
l:
	return 16851424
m:
	return 16886143
n:
	return 16886175
o:
	return 16777459
p:
	return 16835278
q:
	return 16793022
s:
	return 16904171
t:
	return 16842547
u:
	return 16811612
v:
	return 16831101
w:
	return 16860144
x:
	return 16846881
y:
	return 16793979
z:
	return 16846662
A:
	return 16846630
B:
	return 16811597
C:
	return 16816058
D:
	return 16777242
E:
	return 16853689
F:
	return 16840817
G:
	return 16816607
H:
	return 16812973
I:
	return 16797227
J:
	return 16797199
K:
	return 16806197
L:
	return 16855316
M:
	return 16859881
N:
	return 16793836
O:
	return 16847341
P:
	return 16847376
Q:
	return 16780467
R:
	return 16780495
S:
	return 16823279
T:
	return 16865321
U:
	return 16841119
V:
	return 16793876
W:
	return 16793819
X:
	return 16789611
Y:
	return 16852242
Z:
	return 16785386
aa:
	return 16832251
ab:
	return 16789251
ac:
	return 16808609
ad:
	return 16808586
ae:
	return 16903083
af:
	return 16903109
ag:
	return 16903044
ah:
	return 16903016
ai:
	return 16903062
aj:
	return 16777987
ak:
	return 16818050
}
func Fn3589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, A, j, Q, x, f, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, a3, a4, a5, a6, a7, a8, a9, i, ba int32
	var ao, R, S, T, bb, ap, aq, k, B, U, V, W, ar, X, u, g int32
	var l, y, bc, bd, Y, be, bf, bg, C, bh, as, bi, bj, at, bk, bl int32
	var au, e, z, bm, bn, D, bo, av, bp, bq, aw, br, ax, v, bs, bt int32
	var E, bu, bv, bw, Z, bx, by, F, G, bz, bA, bB, w, bC, bD, H int32
	var bE, bF, bG, aa, ay, bH, az, ab, bI, bJ, I, J, n, bK, bL, bM int32
	var K, bN, bO, L, bP, bQ, bR, ac, aA, bS, aB, aC, bT, aD, aE, aF int32
	var bU, aG, aH, N, O, P, bV, o, p, q, r, s, t, bW, bX, bY int32
	var bZ, b0, b1, d, b2, b3, b4 int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	A = l0
	j = l1
	Q = l2
	x = l3
	f = l4
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
d:
	a3 = m.G1
	if a3 == 2 {
		goto e
	}
	i = h
f:
	ba = m.G1
	if ba == 0 {
		goto g
	}
	R = ag
	S = ah
	T = ai
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	ap = R
	aq = T
	k = aj
	B = al
	U = am
	V = an
j:
	W = ad
	ar = ae
	X = af
	u = ap
	g = S
	l = aq
	y = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto l
	}
	Y = ar
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	C = Y
o:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(i == as) != 0 {
		goto p
	}
	at = C
q:
	bk = m.G1
	if bk != 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	au = bl
s:
	e = at
	z = au
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	D = W
v:
	bo = m.G1
	if D != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
	v = z
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	E = D
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	Z = E
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	F = Z
	G = y
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	w = G
H:
	bC = m.G1
	if bC == 0 {
		goto I
	}
	H = F
J:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aa = H
L:
	if aa != 0 {
		goto M
	}
	ay = -87
N:
	bH = m.G1
	if bH != 0 {
		goto O
	}
	az = ay
P:
	ab = az
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	I = ab
	J = v
	n = g
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	K = I
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = J
W:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 6) != 0 {
		goto X
	}
	ac = L
Y:
	if ac != 0 {
		goto Z
	}
	aA = -87
aa:
	bS = m.G1
	if bS != 0 {
		goto ab
	}
	aB = aA
ac:
	aC = aB
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	aG = u
	aH = l
af:
	N = aG
	O = n
	P = aH
b:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + -64
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aN
	j = a2
	Q = aO
	x = aP
	f = aQ
	ad = aR
	ae = aS
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
	am = a0
	an = a1
	goto d
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - -64
	m.StepsLeft = b
	return 0
e:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto f
g:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	R = base.B2i32(uint32(ao) < uint32(j))
	S = ao
	T = 0
	goto h
i:
	if R != 0 {
		ap = x
		aq = 0
		k = f + 48
		B = f + 8
		U = f + 12
		V = f + 20
		goto j
	}
	N = x
	O = S
	P = T
	goto b
l:
	if u != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(B)))
		Y = base.B2i32(bd != 1)
		goto m
	}
	N = -1
	O = g
	P = l
	goto b
n:
	if Y != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(V)))
		C = bg
		goto o
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = bf
	z = 1
	goto t
p:
	m.StepsLeft = b - 1
	bi = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = W
		p = C
		q = X
		r = g
		s = y
		t = 0
		goto a
	}
	at = bi
	goto q
r:
	au = X
	goto s
u:
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	D = base.B2i32(z == bn)
	goto v
w:
	av = bo
	goto x
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto ah
	}
	ax = z
ai:
	v = ax
	goto z
ah:
	m.StepsLeft = b - 1
	bq = Fn3529(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	aw = 1
	br = m.G1
	if br == aw {
		o = D
		p = e
		q = z
		r = g
		s = y
		t = aw
		goto a
	}
	ax = bq
	goto ai
A:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bt
	goto B
C:
	m.StepsLeft = b - 1
	bv = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, e, 11, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = E
		p = e
		q = v
		r = g
		s = y
		t = 2
		goto a
	}
	Z = bv
	goto D
E:
	if Z == 0 {
		N = u
		O = g
		P = l
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	F = -48
	G = by
	goto F
G:
	m.StepsLeft = b - 1
	bA = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = F
		p = e
		q = v
		r = g
		s = G
		t = 3
		goto a
	}
	w = bA
	goto H
I:
	if w != 0 {
		ab = F
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	H = bD
	goto J
K:
	m.StepsLeft = b - 1
	bF = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = H
		p = e
		q = v
		r = g
		s = w
		t = 4
		goto a
	}
	aa = bF
	goto L
M:
	ay = -55
	goto N
O:
	az = aa
	goto P
R:
	if !(uint32(int32(uint32(ab+e^2147483632)>>4)) < uint32(l)) {
		bJ = *(*int32)(unsafe.Add(a, uint32(k)))
		I = bJ
		J = -48
		n = v + g
		goto S
	}
	m.StepsLeft = b
	return -1
T:
	m.StepsLeft = b - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = I
		p = e
		q = J
		r = n
		s = w
		t = 5
		goto a
	}
	K = bL
	goto U
V:
	if K != 0 {
		aC = J
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	L = bO
	goto W
X:
	m.StepsLeft = b - 1
	bQ = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = K
		p = e
		q = L
		r = n
		s = w
		t = 6
		goto a
	}
	ac = bQ
	goto Y
Z:
	aA = -55
	goto aa
ab:
	aB = ac
	goto ac
ae:
	aD = u - 1
	aE = l << 4
	aF = e + aC + aE
	bU = base.B2i32(uint32(n) < uint32(j))
	if uint32(n) < uint32(j) {
		W = K
		ar = bU
		X = aE
		u = aD
		g = n
		l = aF
		y = w
		goto k
	}
	aG = aD
	aH = aF
	goto af
ag:
	if !(x-Q < N) {
		*(*int32)(unsafe.Add(a, uint32(A))) = O
		m.StepsLeft = b
		return P
	}
	m.StepsLeft = b
	return -2
}
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bZ, b0, b1, b2, b3, s, b4, b5, b6, b7, b8, b9, aM, ah, ai int32
	var aN, aO, aP, ca, cb, cc, cd, ce, cf, cg, aQ, ch, ci, aR, aS, e int32
	var aj, z, aT, aU, aV, cj, ck, aW, c, f, aX, cl, A, aY, aZ, B int32
	var cm, C, a0, a1, D, cn, a2, E, a3, a4, F, co, a5, g, h, p int32
	var cp, N, ak, cq, a6, a7, a8, a9, al, am, O, t, u, P, ba, cr int32
	var bb, bc, an, bd, d, be, q, bf, cs, G, bg, bh, H, ct, I, bi int32
	var bj, J, cu, bk, K, bl, bm, L, cv, bn, i, j, r, cw, Q, ao int32
	var cx, bo, bp, bq, br, ap, aq, R, v, w, S, bs, cy, bt, bu, ar int32
	var n, as, cz, at, bv, T, au, U, bw, bx, by, av, aw, bz, ax, V int32
	var ay, cA, bA, bB, az, bC, bD, W, X, aA, bE, bF, bG, bH, aB, bI int32
	var Y, aC, Z, bJ, bK, bL, aD, aE, bM, aF, aa, aG, cB, bN, bO, aH int32
	var bP, bQ, ab, ac, aI, bR, bS, bT, bU, k, l, o, aJ, ad, ae, af int32
	var ag, cC, bV, cD, cE, aK, cF, bW, aL, cG, cH, cI, cJ, cK, cL, cM int32
	var x, cN, cO, cP, bX, bY int32
	y = 0
	bZ = m.G1
	if bZ == 2 {
		goto s
	}
	aM = l0
	ah = l1
	ai = l2
	aN = y
	aO = y
	aP = y
t:
	ca = m.G1
	if ca == 2 {
		goto u
	}
	aQ = y
v:
	ch = m.G1
	ci = m.G1
	if ci != 0 {
		goto w
	}
	aR = base.B2i32(ah <= 0)
x:
	if aR != 0 {
		goto y
	}
	aS = 1
z:
	if aS == 0 {
		aL = ai
		goto h
	}
	e = aM
	aj = ah
	z = ai
	aT = aN
	aU = aO
	aV = aP
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto B
	}
	aJ = e
	ad = aj
	ae = aT
	af = aU
	ag = aV
C:
	cC = m.G1
	bV = 0
	if base.B2i32(cC == bV)|base.B2i32(aQ == bV) != 0 {
		goto D
	}
	aK = z
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
G:
	aL = aK
h:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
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
	aM = b4
	ah = b9
	ai = b5
	aN = b6
	aO = b7
	aP = b8
	goto t
I:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ag
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
u:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aQ = cg
	goto v
w:
	aR = y
	goto x
y:
	aS = ch
	goto z
B:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ck != 43 {
		aL = z
		goto h
	}
	aW = 1
	c = e + aW
	f = aj - aW
	if f != 0 {
		goto J
	}
	d = 0
K:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch be - 43 {
	case 0, 2:
		goto L
	default:
	}
	q = 1
	if d <= 0 {
		goto M
	}
	bf = 0
	if c&3 == bf {
		goto i
	}
	if d == 0 {
		goto i
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cs == 45 {
		goto N
	}
	G = d - 1
	bg = 0
	bh = base.B2i32(G != bg)
	H = e + 2
	if H&3 == bg {
		i = H
		j = G
		r = bh
		goto b
	}
	if G == 0 {
		i = H
		j = G
		r = bh
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ct == 45 {
		v = H
		w = G
		goto d
	}
	I = d - 2
	bi = 0
	bj = base.B2i32(I != bi)
	bY = 3
	J = e + bY
	if J&bY == bi {
		i = J
		j = I
		r = bj
		goto b
	}
	if I == 0 {
		i = J
		j = I
		r = bj
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cu == 45 {
		v = J
		w = I
		goto d
	}
	bk = 3
	K = d - bk
	bl = 0
	bm = base.B2i32(K != bl)
	L = e + 4
	if L&bk == bl {
		i = L
		j = K
		r = bm
		goto b
	}
	if K == 0 {
		i = L
		j = K
		r = bm
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cv == 45 {
		v = L
		w = K
		goto d
	}
	bn = d - 4
	i = e + 5
	j = bn
	r = base.B2i32(bn != 0)
b:
	if r == 0 {
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cw == 45 {
		aq = i
		R = j
		goto k
	}
	if uint32(j) < 4 {
		aq = i
		R = j
		goto k
	}
	Q = i
	ao = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = cx ^ 757935405
	bp = -2139062144
	if (16843008-bo|bo)&bp != bp {
		v = Q
		w = ao
		goto d
	}
	bq = 4
	br = Q + bq
	ap = ao - bq
	if 3 < uint32(ap) {
		Q = br
		ao = ap
		goto O
	}
	aq = br
	R = ap
k:
	if R == 0 {
		goto j
	}
	v = aq
	w = R
d:
	S = v
	bs = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 45 == cy {
		goto Q
	}
	bt = 1
	bu = bs - bt
	if bu != 0 {
		S = S + bt
		bs = bu
		goto P
	}
j:
	ar = 0
R:
	if ar != 0 {
		goto S
	}
	n = d
T:
	as = n + c
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cz != 45 {
		goto U
	}
	if 4 < n {
		goto f
	}
	if n == 0 {
		goto V
	}
	at = 16828450
	bv = 119
	T = c
	au = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if uint32(U-91) < 4294967270 {
		goto X
	}
	bw = U | 32
Y:
	if base.I32_extend8_s(bv) == bw {
		goto Z
	}
	bB = at
	az = U
	bC = T
	bD = au
aa:
	if base.B2i32(az != 95)&base.B2i32(az&255 != 45) != 0 {
		goto f
	}
	W = bB
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	aA = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 4294967269 < uint32(aA&-33-91) {
		W = X
		goto l
	}
	if 4294967285 < uint32(aA-58) {
		W = X
		goto l
	}
	bE = aA & 255
	if base.B2i32(bE != 95)&base.B2i32(bE != 45) != 0 {
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bF == 0 {
		goto m
	}
	bG = 1
	bH = bD - bG
	if bH != 0 {
		at = X
		bv = bF
		T = bC + bG
		au = bH
		goto W
	}
m:
	k = d - n
	l = as
	o = q
a:
	aJ = k + l
	ad = k
	ae = l
	af = f
	ag = o
	goto C
J:
	aX = 0
	if c&3 == aX {
		goto n
	}
	if f == 0 {
		goto n
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cl == 43 {
		goto ab
	}
	A = f - 1
	aY = 0
	aZ = base.B2i32(A != aY)
	B = e + 2
	if B&3 == aY {
		g = B
		h = A
		p = aZ
		goto c
	}
	if A == 0 {
		g = B
		h = A
		p = aZ
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cm == 43 {
		t = B
		u = A
		goto e
	}
	C = f - 2
	a0 = 0
	a1 = base.B2i32(C != a0)
	bX = 3
	D = e + bX
	if D&bX == a0 {
		g = D
		h = C
		p = a1
		goto c
	}
	if C == 0 {
		g = D
		h = C
		p = a1
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cn == 43 {
		t = D
		u = C
		goto e
	}
	a2 = 3
	E = f - a2
	a3 = 0
	a4 = base.B2i32(E != a3)
	F = e + 4
	if F&a2 == a3 {
		g = F
		h = E
		p = a4
		goto c
	}
	if E == 0 {
		g = F
		h = E
		p = a4
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if co == 43 {
		t = F
		u = E
		goto e
	}
	a5 = f - 4
	g = e + 5
	h = a5
	p = base.B2i32(a5 != 0)
c:
	if p == 0 {
		goto o
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cp == 43 {
		am = g
		O = h
		goto p
	}
	if uint32(h) < 4 {
		am = g
		O = h
		goto p
	}
	N = g
	ak = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	a6 = cq ^ 724249387
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		t = N
		u = ak
		goto e
	}
	a8 = 4
	a9 = N + a8
	al = ak - a8
	if 3 < uint32(al) {
		N = a9
		ak = al
		goto ac
	}
	am = a9
	O = al
p:
	if O == 0 {
		goto o
	}
	t = am
	u = O
e:
	P = t
	ba = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 43 == cr {
		goto ae
	}
	bb = 1
	bc = ba - bb
	if bc != 0 {
		P = P + bb
		ba = bc
		goto ad
	}
o:
	an = 0
af:
	if an != 0 {
		goto ag
	}
	bd = f
ah:
	d = bd
	goto K
n:
	g = c
	h = f
	p = base.B2i32(f != aX)
	goto c
ab:
	t = c
	u = f
	goto e
ae:
	an = P
	goto af
ag:
	bd = an - c
	goto ah
L:
	k = d - 1
	l = e + 2
	o = base.B2i32(be == 43)
	goto a
M:
	k = d
	l = c
	o = q
	goto a
i:
	i = c
	j = d
	r = base.B2i32(d != bf)
	goto b
N:
	v = c
	w = d
	goto d
Q:
	ar = S
	goto R
S:
	n = ar - c
	goto T
U:
	k = d
	l = c
	o = q
	goto a
f:
	if 7 < n {
		goto ai
	}
	if n == 0 {
		goto aj
	}
	aB = 16782322
	bI = 119
	Y = c
	aC = n
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if uint32(Z-91) < 4294967270 {
		goto al
	}
	bJ = Z | 32
am:
	if base.I32_extend8_s(bI) == bJ {
		goto an
	}
	bO = aB
	aH = Z
	bP = Y
	bQ = aC
ao:
	if aH == 95 {
		goto q
	}
	if aH&255 == 45 {
		goto q
	}
	k = d
	l = c
	o = q
	goto a
V:
	k = d
	l = c
	o = q
	goto a
X:
	bw = U
	goto Y
Z:
	bx = at
	by = T
	av = au
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 1 {
		goto m
	}
	aw = 1
	bz = av - aw
	ax = by + aw
	V = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	ay = bx + aw
	cA = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if uint32(V-91) < 4294967270 {
		goto aq
	}
	bA = V | 32
ar:
	if cA == bA {
		bx = ay
		by = ax
		av = bz
		goto ap
	}
	bB = ay
	az = V
	bC = ax
	bD = bz
	goto aa
aq:
	bA = V
	goto ar
ai:
	k = d
	l = c
	o = q
	goto a
aj:
	k = d
	l = c
	o = q
	goto a
as:
	k = d - n
	l = as
	o = 0
	goto a
g:
	goto as
al:
	bJ = Z
	goto am
an:
	bK = aB
	bL = Y
	aD = aC
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 1 {
		goto g
	}
	aE = 1
	bM = aD - aE
	aF = bL + aE
	aa = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	aG = bK + aE
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if uint32(aa-91) < 4294967270 {
		goto au
	}
	bN = aa | 32
av:
	if cB == bN {
		bK = aG
		bL = aF
		aD = bM
		goto at
	}
	bO = aG
	aH = aa
	bP = aF
	bQ = bM
	goto ao
au:
	bN = aa
	goto av
q:
	ab = bO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if 4294967269 < uint32(aI&-33-91) {
		ab = ac
		goto r
	}
	if 4294967285 < uint32(aI-58) {
		ab = ac
		goto r
	}
	bR = aI & 255
	if bR == 95 {
		goto aw
	}
	if bR != 45 {
		k = d
		l = c
		o = q
		goto a
	}
aw:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bS == 0 {
		goto g
	}
	bT = 1
	bU = bQ - bT
	if bU != 0 {
		aB = ac
		bI = bS
		Y = bP + bT
		aC = bU
		goto ak
	}
	goto g
D:
	m.StepsLeft = b - 1
	cD = Fn3645(m, ae, ad, z, ag)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto I
	}
	aK = cD
	goto E
F:
	bW = af - ad
	if 0 < bW {
		e = aJ
		aj = bW
		z = aK
		aT = ae
		aU = af
		aV = ag
		goto A
	}
	goto G
H:
	m.StepsLeft = b
	return aL
}
func Fn4053(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, bA, bB, bC, bD, bE, w, bF, bG, bH, bI, bJ, bK, b, d, aO int32
	var aP, C, aQ, bL, bM, bN, bO, bP, bQ, bR, i, bS, aR, X, ap, D int32
	var bT, aS, aT, Y, aq, bU, aU, ar, bV, aV, bW, bX, Z, bY, as, aW int32
	var bZ, b0, at, b1, aX, aY, g, b2, E, b3, au, aZ, aa, F, j, b4 int32
	var a0, b5, av, b6, b7, b8, b9, ca, cb, cc, k, cd, ce, cf, cg, ch int32
	var ci, cj, ab, ck, aw, a1, a2, cl, cm, a3, cn, co, a4, cp, cq, cr int32
	var ax, cs, ct, cu, cv, cw, a5, cx, cy, cz, cA, cB, a6, cC, cD, e int32
	var cE, cF, cG, a7, a8, ac, ad, cH, cI, cJ, f, n, cK, a9, ba, h int32
	var ae, G, l, cL, cM, bb, bc, H, ay, cN, bd, cO, cP, I, cQ, x int32
	var J, cR, az, af, K, be, bf, aA, cS, bg, cT, ag, ah, cU, aB, cV int32
	var cW, cX, cY, cZ, L, c0, c1, c2, c3, aC, y, z, bh, c4, c5, c6 int32
	var c7, c8, c9, da, N, db, dc, bi, o, bj, dd, bk, bl, de, df, ai int32
	var dg, bm, dh, di, O, dj, dk, dl, P, aj, dm, dn, bn, do, Q, dp int32
	var aD, aE, aF, dq, dr, ds, bo, bp, bq, dt, du, dv, ak, al, am, an int32
	var dw, dx, dy, dz, dA, dB, R, dC, dD, dE, br, dF, aG, dG, S, T int32
	var U, V, W, dH, dI, aH, aI, aJ, aK, aL, dJ, dK, ao, dL, dM, dN int32
	var bs, bt, bu, bv, bw, bx, dO, dP, aM, dQ, dR, dS, p, q, r, s int32
	var t, u, v, dT, dU, dV, dW, dX, dY, A, dZ, d0, d1 int32
	var d2, by, bz, aN int64
	B = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	b = l0
	d = l1
	aO = B
	aP = B
	C = B
	aQ = B
m:
	bL = m.G1
	if bL == 2 {
		goto n
	}
	i = B
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	X = aO
	ap = aP
	D = aQ
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	Y = X
	aq = ap
s:
	bU = m.G1
	if Y != 0 {
		goto t
	}
	aU = 1
u:
	ar = 0
	bV = m.G1
	if base.B2i32(bV == ar)|base.B2i32(i == ar) != 0 {
		goto v
	}
	aV = ar
w:
	if aV != 0 {
		goto x
	}
	Z = aq
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	aX = Z
A:
	aY = Y
	g = aX
B:
	b2 = m.G1
	if b2 != 0 {
		goto C
	}
	E = base.B2i32(d < 0)
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	aa = E
	F = C
	j = D
F:
	b4 = m.G1
	if F != 0 {
		goto G
	}
	a0 = 1
H:
	if a0 == 0 {
		f = aa
		n = F
		goto b
	}
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	ac = aa
	ad = F
L:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
N:
	cJ = m.G1
	if cJ == 0 {
		S = d
		T = ac
		U = g
		V = ad
		W = j
		goto d
	}
	f = ac
	n = ad
b:
	cK = m.G1
	if cK == 0 {
		goto O
	}
	h = d
	ae = g
	G = n
	l = j
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
	H = f
	ay = ae
R:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	I = G
T:
	cQ = m.G1
	if cQ == 0 {
		goto U
	}
	be = H
	bf = ay
	aA = I
V:
	cS = m.G1
	if cS == 0 {
		goto W
	}
	ag = be
	ah = bf
X:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
	aG = h
Z:
	dG = m.G1
	if dG == 0 {
		goto aa
	}
ab:
	S = aG
	T = ag
	U = ah
	V = aA
	W = l
d:
	dH = m.G1
	if dH == 0 {
		goto ac
	}
	aH = S
	aI = T
	aJ = U
	aK = V
	aL = W
ad:
	dJ = m.G1
	if dJ == 0 {
		goto ae
	}
	ao = b
af:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 5) != 0 {
		goto ag
	}
ah:
	dN = m.G1
	if dN == 0 {
		goto ai
	}
	bs = ao
	bt = aH
	bu = aI
	bv = aJ
	bw = aK
	bx = aL
aj:
	dO = m.G1
	if dO == 0 {
		goto ak
	}
	aM = bs
al:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
an:
	dS = m.G1
	if dS == 0 {
		goto ao
	}
	m.StepsLeft = c
	return
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = bF
	d = bK
	aO = bG
	aP = bH
	C = bI
	aQ = bJ
	goto m
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = v
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = u
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	m.StepsLeft = c
	return
n:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	i = bR
	goto o
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	X = aR
	ap = 1
	D = base.B2i32(uint32(aR&532676608) < 12582912)
	goto q
r:
	if D != 0 {
		aY = X
		g = ap
		goto B
	}
	aS = 127
	aT = int32(uint32(X)>>22) & aS
	Y = base.B2i32(aT != aS)
	aq = aT
	goto s
t:
	aU = bU
	goto u
v:
	aV = aU
	goto w
x:
	m.StepsLeft = c - 1
	bW = Fn604(m, b)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		p = b
		q = d
		r = Y
		s = aq
		t = C
		u = D
		v = 0
		goto a
	}
	Z = bW
	goto y
z:
	as = 0
	if Z < as {
		at = as
		goto i
	}
	aW = Z & 16777215
	bZ = *(*int32)(unsafe.Add(a, _consts[20]))
	if bZ <= aW {
		at = as
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aW*12)+uint32(_consts[22])))
	at = b0
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(at+12)))
	aX = b1
	goto A
C:
	E = aY
	goto D
E:
	if E != 0 {
		aH = d
		aI = E
		aJ = g
		aK = C
		aL = D
		goto ad
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if au^2147483647 <= d {
		bs = b
		bt = d
		bu = E
		bv = g
		bw = C
		bx = au
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = aZ
	F = base.B2i32(aZ&1074321408 == 0)
	j = au
	goto F
G:
	a0 = b4
	goto H
I:
	av = 0
	b6 = m.G1
	if b6 == 2 {
		goto ap
	}
	k = b
aq:
	cd = m.G1
	if cd == 2 {
		goto ar
	}
	ab = av
as:
	ck = m.G1
	if ck == 0 {
		goto at
	}
	a1 = av
	a2 = av
au:
	cl = m.G1
	if cl == 0 {
		goto av
	}
aw:
	cm = m.G1
	a3 = 0
	if base.B2i32(cm == a3)|base.B2i32(ab == a3) != 0 {
		goto ax
	}
c:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(ab == 1) != 0 {
		goto ay
	}
az:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(ab == 2) != 0 {
		goto aA
	}
g:
	a6 = 1
	cC = m.G1
	if cC == a6 {
		p = b
		q = d
		r = aa
		s = g
		t = F
		u = j
		v = a6
		goto a
	}
	goto J
ap:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	k = cc
	goto aq
h:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ax
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + a5
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = k
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + a5
	goto g
ar:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ab = cj
	goto as
at:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw&575488 == 0 {
		goto g
	}
	a1 = aw
	a2 = base.B2i32(aw&49152 == 0)
	goto au
av:
	if a2 != 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	if k&3 != 0 {
		goto c
	}
	if a1&31 != 5 {
		goto c
	}
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn4072(m, k)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ax = 0
		goto h
	}
	goto c
ay:
	m.StepsLeft = c - 1
	Fn4057(m, k)
	a = m.M
	c = m.StepsLeft
	a4 = 1
	cp = m.G1
	if cp == a4 {
		ax = a4
		goto h
	}
	goto az
aA:
	m.StepsLeft = c - 1
	Fn4073(m, k)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ax = 2
		goto h
	}
	goto g
K:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = base.B2i32(e&8192 == 0)
	if e&8192 == 0 {
		f = e
		n = cE
		goto b
	}
	cF = base.B2i32(e&1073745920 == 0)
	if e&1073745920 == 0 {
		f = e
		n = cF
		goto b
	}
	cG = base.B2i32(b == 0)
	if b == 0 {
		f = e
		n = cG
		goto b
	}
	a7 = b & 3
	if a7 != 0 {
		f = e
		n = a7
		goto b
	}
	a8 = base.B2i32(e&31 == 27)
	if e&31 == 27 {
		f = e
		n = a8
		goto b
	}
	ac = e
	ad = a8
	goto L
M:
	m.StepsLeft = c - 1
	Fn3975(m, b, j, d, g)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = b
		q = d
		r = ac
		s = g
		t = ad
		u = j
		v = 2
		goto a
	}
	goto N
O:
	a9 = base.B2i32(d == 0)
	if d == 0 {
		S = d
		T = f
		U = g
		V = a9
		W = j
		goto d
	}
	ba = d + j
	h = ba + g
	ae = f & 8192
	G = a9
	l = ba
	goto P
Q:
	if ae != 0 {
		be = f
		bf = ae
		aA = G
		goto V
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	bc = base.B2i32(h <= bb-12)
	if h <= bb-12 {
		S = h
		T = f
		U = bc
		V = G
		W = l
		goto d
	}
	H = b + 12
	ay = bc
	goto R
S:
	bd = 1
	m.StepsLeft = c - 1
	cO = Fn1544(m, h, bd)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == bd {
		p = b
		q = h
		r = H
		s = ay
		t = G
		u = l
		v = 3
		goto a
	}
	I = cO
	goto T
U:
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&8192 != 0 {
		goto aB
	}
	az = H
aC:
	if x == 0 {
		goto j
	}
	if x == 0 {
		goto j
	}
	base.MemoryCopy(m, I, az, x)
j:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = I
	if b == 0 {
		K = x
		goto e
	}
	if b&3 != 0 {
		K = x
		goto e
	}
	if J&31 == 27 {
		K = x
		goto e
	}
	af = J | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if J&31 == 27 {
		K = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af & -397313
	K = af
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	S = K
	T = az
	U = J
	V = I
	W = l
	goto d
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(H)))
	az = cR
	goto aC
W:
	bg = b + 12
	cT = *(*int32)(unsafe.Add(a, uint32(bg)))
	ag = cT
	ah = bg
	goto X
Y:
	aB = 0
	cV = m.G1
	if cV == 2 {
		goto aD
	}
	aC = ag
	y = h
	z = 1
	bh = aB
	by = 0
aE:
	c4 = m.G1
	if c4 == 2 {
		goto aF
	}
	N = aB
aG:
	db = m.G1
	if db == 0 {
		goto aH
	}
	o = bh
	bj = aB
	aN = by
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
	ai = aC
aK:
	dg = m.G1
	bm = 0
	if base.B2i32(dg == bm)|base.B2i32(N == bm) != 0 {
		goto aL
	}
aM:
	di = m.G1
	if di == 0 {
		goto aN
	}
	O = ai
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	P = y
	aj = z
aQ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(N == 1) != 0 {
		goto aR
	}
	Q = aj
aS:
	dp = m.G1
	if dp == 0 {
		goto aT
	}
	aD = O
	aE = P
	aF = Q
aU:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(N == 2) != 0 {
		goto aV
	}
aW:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
	bo = aD
	bp = aE
	bq = aF
aY:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(N == 3) != 0 {
		goto aZ
	}
a0:
	dv = m.G1
	if dv == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = m.G1
	if dF == 1 {
		p = b
		q = h
		r = ag
		s = ah
		t = aA
		u = l
		v = 4
		goto a
	}
	aG = br
	goto Z
aD:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 24
	cZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d2 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aC = c0
	y = c3
	z = c1
	bh = c2
	by = d2
	goto aE
f:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = an
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ak
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = aN
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 24
	br = 0
	goto k
aF:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	N = da
	goto aG
aH:
	dc = m.G0
	bi = dc - 16
	m.G0 = bi
	bz = base.I64_extend_i32_u(y) * base.I64_extend_i32_u(z)
	o = bi
	bj = base.B2i32(int64(uint64(bz)>>32) == 0)
	aN = bz
	goto aI
aJ:
	if bj != 0 {
		O = aC
		goto aO
	}
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	if bl != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	ai = bk
	goto aK
a2:
	de = *(*int32)(unsafe.Add(a, uint32(bl+552)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de+12))))
	if df&32 != 0 {
		aD = bk
		aE = y
		aF = z
		goto aU
	}
	goto a3
aL:
	m.StepsLeft = c - 1
	Fn1433(m, ai, 16781206, o)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		ak = ai
		al = y
		am = z
		an = 0
		goto f
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	dk = *(*int32)(unsafe.Add(a, _consts[9]))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+552)))
	P = dl
	aj = base.I32_wrap_i64(aN)
	goto aQ
aR:
	m.StepsLeft = c - 1
	dn = Fn1473(m, P, O, aj)
	a = m.M
	c = m.StepsLeft
	bn = 1
	do = m.G1
	if do == bn {
		ak = O
		al = P
		am = aj
		an = bn
		goto f
	}
	Q = dn
	goto aS
aT:
	if Q == 0 {
		bo = O
		bp = P
		bq = Q
		goto aY
	}
	m.G0 = o + 16
	br = Q
	goto k
aV:
	m.StepsLeft = c - 1
	Fn1434(m)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		ak = aD
		al = aE
		am = aF
		an = 2
		goto f
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = c - 1
	Fn1431(m)
	a = m.M
	c = m.StepsLeft
	du = m.G1
	if du == 1 {
		ak = bo
		al = bp
		am = bq
		an = 3
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG
	goto ab
ac:
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dI & -3145729
	m.StepsLeft = c
	return
ae:
	dK = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = dK
	goto af
ag:
	m.StepsLeft = c - 1
	Fn1016(m, ao, 16834132, 0)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		p = ao
		q = aH
		r = aI
		s = aJ
		t = aK
		u = aL
		v = 5
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dP = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = dP
	goto al
am:
	m.StepsLeft = c - 1
	Fn1016(m, aM, 16833108, 0)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		p = aM
		q = bt
		r = bu
		s = bv
		t = bw
		u = bx
		v = 6
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, bi, bj, f, p int32
	var c, al, am, an, ao, bk, bl, bm, bn, bo, bp, bq, l, br, bs, S int32
	var ap, C, T, D, i, bt, aq, ar, U, E, bu, as, V, bv, at, bw int32
	var bx, F, by, W, au, bz, bA, X, av, bB, aw, ax, ay, h, bC, az int32
	var G, Y, bD, aA, bE, bF, aB, bG, bH, H, I, J, bI, bJ, aC, bK int32
	var Z, bL, e, n, aD, bM, bN, bO, K, L, bP, aE, bQ, bR, bS, bT int32
	var bU, x, bV, bW, bX, bY, bZ, aa, ab, ac, ad, aF, b0, b1, b2, b3 int32
	var b4, b5, b6, aG, b7, ae, aH, b8, aI, aJ, af, ag, b9, aK, N, aL int32
	var ca, cb, aM, cc, cd, ce, cf, cg, ch, ci, y, cj, ck, cl, aN, cm int32
	var d, cn, co, cp, aO, aP, cq, z, aQ, cr, cs, aR, aS, aT, ct, A int32
	var cu, cv, cw, g, cx, cy, cz, aU, aV, O, aW, aX, cA, cB, cC, aY int32
	var ah, cD, ai, cE, cF, cG, cH, cI, aZ, cJ, cK, j, P, cL, cM, cN int32
	var cO, cP, cQ, cR, B, cS, aj, cT, ak, a0, a1, a2, cU, cV, a3, cW int32
	var cX, cY, a4, cZ, c0, c1, c2, c3, c4, c5, Q, c6, c7, c8, c9, da int32
	var db, a5, dc, dd, de, df, dg, dh, a6, di, a7, dj, R, dk, q, r int32
	var s, t, u, v, dl, dm, dn, do, dp, dq, o, dr, ds, dt int32
	_ = cY
	w = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	f = l0
	p = l1
	c = l2
	al = w
	am = w
	an = w
	ao = w
m:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	l = w
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	C = al
	T = am
	D = an
	i = ao
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	U = C
	E = T
s:
	bu = m.G1
	if E != 0 {
		goto t
	}
	as = 1
u:
	V = 0
	bv = m.G1
	if base.B2i32(bv == V)|base.B2i32(l == V) != 0 {
		goto v
	}
	at = V
w:
	if at != 0 {
		goto x
	}
	F = U
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	aw = F
	ax = E
A:
	ay = aw
	h = ax
B:
	bC = m.G1
	if bC == 0 {
		goto C
	}
	G = ay
	Y = D
D:
	bD = m.G1
	if bD == 0 {
		goto E
	}
	H = f
	I = p
	J = G
F:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
	Z = J
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	e = H
	n = I
	aD = Z
J:
	bM = m.G1
	if bM == 0 {
		goto K
	}
	K = aD
	L = Y
L:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	d = K
N:
	cn = m.G1
	if cn == 0 {
		goto O
	}
	A = L
P:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	g = d
R:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto S
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = 127
	aV = int32(uint32(cz)>>22) & aU
	O = aV
	aW = base.B2i32(aV != aU)
T:
	if aW != 0 {
		goto U
	}
	aX = 1
V:
	if aX != 0 {
		goto W
	}
	ah = O
X:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
Z:
	dg = m.G1
	if dg == 0 {
		goto aa
	}
ab:
	R = g
d:
	dk = m.G1
	if dk == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 28
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	p = bj
	c = be
	al = bf
	am = bh
	an = bg
	ao = bi
	goto m
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = v
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = i
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 28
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
	l = bq
	goto o
p:
	bs = m.G0
	S = bs - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ap
	T = 1
	D = base.B2i32(uint32(ap&532676608) < 12582912)
	i = S
	goto q
r:
	if D != 0 {
		ay = C
		h = T
		goto B
	}
	aq = 127
	ar = int32(uint32(C)>>22) & aq
	U = ar
	E = base.B2i32(ar != aq)
	goto s
t:
	as = bu
	goto u
v:
	at = as
	goto w
x:
	m.StepsLeft = b - 1
	bw = Fn604(m, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = f
		r = p
		s = U
		t = E
		u = D
		v = 0
		goto a
	}
	F = bw
	goto y
z:
	W = 0
	if F < W {
		X = W
		goto g
	}
	au = F & 16777215
	bz = *(*int32)(unsafe.Add(a, _consts[20]))
	if bz <= au {
		X = W
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(au*12)+uint32(_consts[22])))
	X = bA
g:
	av = X + 12
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = av
	ax = bB
	goto A
C:
	az = *(*int32)(unsafe.Add(a, uint32(f+8)))
	G = base.B2i32(az == p+c)
	Y = az
	goto D
E:
	if G != 0 {
		e = f
		n = p
		aD = G
		goto J
	}
	aA = f + 12
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bE&32 != 0 {
		goto ad
	}
	aB = aA
ae:
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	bH = *(*int32)(unsafe.Add(a, _consts[56]))
	H = bH
	I = aB + p
	J = bG
	goto F
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bF
	goto ae
G:
	m.StepsLeft = b - 1
	bJ = Fn3998(m, H, I, c, J)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bK = m.G1
	if bK == aC {
		q = H
		r = I
		s = J
		t = h
		u = Y
		v = aC
		goto a
	}
	Z = bJ
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	R = Z
	goto d
K:
	bN = *(*int32)(unsafe.Add(a, _consts[56]))
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bO
	L = bN
	goto L
M:
	aE = 0
	bQ = m.G1
	if bQ == 2 {
		goto af
	}
	aa = K
	ab = L
	ac = 8197
	ad = 20
	aF = aE
ag:
	b0 = m.G1
	if b0 == 2 {
		goto ah
	}
	aG = aE
ai:
	b7 = m.G1
	if b7 == 0 {
		goto aj
	}
	af = aa
	ag = aF
ak:
	b9 = m.G1
	aK = 0
	if base.B2i32(b9 == aK)|base.B2i32(aG == aK) != 0 {
		goto al
	}
	aM = af
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cm = m.G1
	if cm == 1 {
		q = e
		r = n
		s = K
		t = h
		u = L
		v = 2
		goto a
	}
	d = aN
	goto N
af:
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
	aa = bV
	ab = bW
	ac = bX
	ad = bY
	aF = bZ
	goto ag
ao:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = N
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ag
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	aN = 0
	goto h
ah:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aG = b6
	goto ai
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if ae != 0 {
		goto ap
	}
	aI = ae
	aJ = 0
aq:
	af = aI
	ag = aJ
	goto ak
ap:
	aH = ae + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = aH
	aJ = b8
	goto aq
al:
	N = 0
	aL = 1
	m.StepsLeft = b - 1
	ca = Fn1438(m, ag, ab, ac, N, N, N, aL, ad)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aL {
		goto ao
	}
	aM = ca
	goto am
an:
	aN = aM
	goto h
O:
	co = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	aO = base.B2i32(cp-12 < c+h)
	if aO != 0 {
		A = aO
		goto P
	}
	if d == 0 {
		z = e
		goto e
	}
	if d&3 != 0 {
		z = e
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP&31 == 27 {
		z = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP & -1073754113
	cq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	z = cq
e:
	aQ = z + 12
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if cr&32 != 0 {
		goto ar
	}
	aR = aQ
as:
	aS = d + 12
	if c == 0 {
		goto i
	}
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, aS, n+aR, c)
i:
	aT = aS + c
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(ct)
	if h < 2 {
		goto j
	}
	if h == 0 {
		goto j
	}
	base.MemoryFill(m, aT, int32(0), h)
j:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 12
	R = d
	goto d
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cs
	goto as
Q:
	m.StepsLeft = b - 1
	cv = Fn3982(m, d, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		q = e
		r = n
		s = d
		t = h
		u = A
		v = 3
		goto a
	}
	g = cv
	goto R
S:
	O = h
	aW = A
	goto T
U:
	aX = cx
	goto V
W:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 4) != 0 {
		goto at
	}
	aY = O
au:
	ah = aY
	goto X
at:
	m.StepsLeft = b - 1
	cB = Fn604(m, e)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		q = e
		r = n
		s = g
		t = O
		u = A
		v = 4
		goto a
	}
	aY = cB
	goto au
Y:
	ai = 0
	cE = m.G1
	if cE == 2 {
		goto av
	}
	j = g
	P = ah
aw:
	cL = m.G1
	if cL == 2 {
		goto ax
	}
	B = ai
ay:
	cS = m.G1
	if cS != 0 {
		goto az
	}
	aj = base.B2i32(j == 0)
aA:
	cT = m.G1
	if cT == 0 {
		goto aB
	}
	a1 = aj
	a2 = ai
aC:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
aE:
	cV = m.G1
	a3 = 0
	if base.B2i32(cV == a3)|base.B2i32(B == a3) != 0 {
		goto aF
	}
f:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(B == 1) != 0 {
		goto aG
	}
aH:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(B == 2) != 0 {
		goto aI
	}
aJ:
	c2 = m.G1
	if c2 == 0 {
		goto k
	}
b:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(B == 3) != 0 {
		goto aK
	}
aL:
	c5 = m.G1
	if c5 == 0 {
		goto aM
	}
k:
	df = m.G1
	if df == 1 {
		q = e
		r = n
		s = g
		t = ah
		u = A
		v = 5
		goto a
	}
	goto Z
av:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	j = cJ
	P = cK
	goto aw
c:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = Q
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = j
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = P
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	goto k
ax:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	B = cR
	goto ay
az:
	aj = ai
	goto aA
aB:
	if aj != 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = ak & 31
	if a0 == 27 {
		goto b
	}
	if ak&2048 != 0 {
		goto b
	}
	a1 = ak
	a2 = base.B2i32(a0 != 5)
	goto aC
aD:
	if a2 != 0 {
		goto f
	}
	if a1&49152 == 0 {
		goto f
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4019(m, j)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		Q = 0
		goto c
	}
	goto f
aG:
	m.StepsLeft = b - 1
	cY = Fn620(m, P)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cZ = m.G1
	if cZ == a4 {
		Q = a4
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn625(m, j, P)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		Q = 2
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1119(m, j)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		Q = 3
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dh & -3145729
	a6 = g + 12
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = di + n
	a7 = g + 8
	dj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if dj <= c {
		R = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c
	goto ab
ac:
	m.G0 = i + 16
	m.StepsLeft = b
	return R
}
func Fn4203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bE, bF, bG, bH, bI, C, bJ, bK, bL, bM, h, V, e, aE, bN int32
	var bO, bP, bQ, bR, bS, bT, n, bU, aF, W, g, bV, aG, bW, aH, X int32
	var bX, aI, Y, bY, bZ, b0, b1, b2, b3, b4, o, b5, b6, b7, b8, b9 int32
	var ca, cb, D, cc, aJ, aK, Z, aL, cd, ce, aM, aN, cf, aO, cg, ch int32
	var ci, aP, cj, ck, cl, cm, aa, cn, co, cp, cq, cr, aQ, cs, ct, cu int32
	var cv, cw, cx, k, cy, cz, cA, cB, cC, cD, cE, cF, r, cG, cH, cI int32
	var cJ, cK, cL, cM, aR, cN, aS, cO, ab, cP, aT, aU, cQ, cR, cS, cT int32
	var cU, cV, cW, aV, cX, cY, cZ, c0, c1, aW, c2, c3, ac, c4, c5, c6 int32
	var c7, c8, c9, da, l, db, dc, dd, de, df, dg, dh, ad, di, ae, dj int32
	var af, aX, aY, aZ, dk, dl, a0, dm, dn, do, a1, dp, dq, a2, dr, ds int32
	var dt, du, dv, a3, dw, dx, dy, dz, dA, dB, a4, dC, ag, dD, dE, s int32
	var dF, dG, dH, E, dI, dJ, dK, dL, dM, dN, dO, t, dP, dQ, dR, dS int32
	var dT, F, a5, d, a6, a7, dU, dV, dW, dX, dY, dZ, d0, G, d1, a8 int32
	var d2, u, H, ah, d3, a9, d4, d5, p, d6, d7, I, ba, d8, v, d9 int32
	var ea, eb, ec, ed, w, ee, ef, eg, eh, ei, c, bb, bc, ai, aj, ej int32
	var ek, el, em, en, eo, ep, J, eq, bd, K, L, er, be, es, bf, et int32
	var eu, f, ev, N, ak, O, P, ew, bg, bh, Q, R, ex, bi, ey, ez int32
	var bj, eA, bk, al, eB, eC, bl, eD, bm, bn, am, an, eE, eF, eG, eH int32
	var bo, i, eI, bp, ao, ap, aq, ar, as, eJ, eK, eL, eM, eN, eO, x int32
	var eP, eQ, eR, bq, eS, eT, br, at, eU, bs, au, q, S, eV, eW, eX int32
	var bt, bu, T, bv, bw, eY, eZ, e0, bx, av, e1, aw, by, e2, e3, ax int32
	var ay, e4, e5, bz, bA, bB, e6, az, aA, aB, aC, e7, e8, e9, fa, fb int32
	var fc, y, fd, fe, ff, bC, fg, bD, aD, fh, z, A, B, fi, fj, fk int32
	var fl, fm, fn, U, fo, fp, fq int32
	j = 0
	bE = m.G1
	if bE == 2 {
		goto r
	}
	h = l0
	V = l1
	e = l2
	aE = j
s:
	bN = m.G1
	if bN == 2 {
		goto t
	}
	n = j
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	W = j
	g = aE
w:
	bV = m.G1
	if bV == 0 {
		goto x
	}
	aG = W
y:
	bW = m.G1
	if bW == 0 {
		goto z
	}
	X = g
A:
	bX = m.G1
	aI = 0
	if base.B2i32(bX == aI)|base.B2i32(n == aI) != 0 {
		goto B
	}
C:
	k = X
d:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
E:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
G:
	a4 = k
H:
	dC = m.G1
	if dC != 0 {
		goto I
	}
	ag = base.B2i32(1 < h)
J:
	dD = m.G1
	if dD == 0 {
		goto K
	}
	s = ag
L:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	E = h
N:
	dI = m.G1
	if base.B2i32(dI == 0)&base.B2i32(E == 2) != 0 {
		aD = s
		goto l
	}
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(n == 4) != 0 {
		goto O
	}
	bD = s
P:
	aD = bD
l:
	fh = m.G1
	if fh == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	bK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = bJ
	V = bK
	e = bL
	aE = bM
	goto s
b:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = B
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = A
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 16
	m.StepsLeft = b
	return 0
t:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	n = bT
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	W = base.B2i32(aF&575488 == 0)
	g = aF
	goto w
x:
	if W != 0 {
		a4 = g
		goto H
	}
	aG = base.B2i32(g&49152 == 0)
	goto y
z:
	if aG != 0 {
		k = g
		goto d
	}
	if e == 0 {
		k = g
		goto d
	}
	if e&3 != 0 {
		k = g
		goto d
	}
	aH = base.B2i32(g&31 != 5)
	if g&31 != 5 {
		k = aH
		goto d
	}
	X = aH
	goto A
B:
	Y = 0
	bY = m.G1
	if bY == 2 {
		goto R
	}
	o = e
S:
	b5 = m.G1
	if b5 == 2 {
		goto T
	}
	D = Y
U:
	cc = m.G1
	if cc == 0 {
		goto V
	}
	Z = Y
	aL = Y
W:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto X
	}
	if aL != 0 {
		goto Y
	}
	aM = base.B2i32(Z != 32768)
Z:
	if aM != 0 {
		goto aa
	}
	aN = 1
ab:
	if aN != 0 {
		goto ac
	}
ad:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(D == 1) != 0 {
		goto ae
	}
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
Y:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(D == 2) != 0 {
		goto ah
	}
g:
	cx = m.G1
	if cx == 1 {
		z = h
		A = X
		B = 0
		goto b
	}
	goto C
R:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	o = b4
	goto S
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aa
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aQ
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = o
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aQ
	goto g
T:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	D = cb
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ & -49153
	aK = aJ & 49152
	Z = aK
	aL = base.B2i32(aK == 16384)
	goto W
X:
	aM = Z
	goto Z
aa:
	aN = cd
	goto ab
ac:
	cf = m.G1
	aO = 0
	if base.B2i32(cf == aO)|base.B2i32(D == aO) != 0 {
		goto ai
	}
aj:
	ch = m.G1
	if ch == 0 {
		goto g
	}
	goto ad
ai:
	m.StepsLeft = b - 1
	Fn1122(m, o)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aa = 0
		goto h
	}
	goto aj
ae:
	m.StepsLeft = b - 1
	Fn1035(m, 16795906, 0)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cj = m.G1
	if cj == aP {
		aa = aP
		goto h
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn1121(m, o)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aa = 2
		goto h
	}
	goto g
D:
	cz = m.G1
	if cz == 2 {
		goto ak
	}
	r = e
al:
	cG = m.G1
	if cG == 2 {
		goto am
	}
	aR = 0
an:
	cN = m.G1
	if cN == 0 {
		goto ao
	}
	ab = r
ap:
	cP = m.G1
	aT = 0
	if base.B2i32(cP == aT)|base.B2i32(aR == aT) != 0 {
		goto aq
	}
ar:
	cR = m.G1
	if cR == 0 {
		goto as
	}
c:
	aW = 1
	c2 = m.G1
	if c2 == aW {
		z = h
		A = k
		B = aW
		goto b
	}
	goto E
ak:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	r = cF
	goto al
at:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aU
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aV
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ab
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aV
	goto c
am:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aR = cM
	goto an
ao:
	if r == 0 {
		goto c
	}
	if r&3 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if aS&31 == 27 {
		goto c
	}
	if aS&524288 == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, _consts[54]))
	ab = cO
	goto ap
aq:
	aU = 0
	m.StepsLeft = b - 1
	Fn1016(m, ab, 16859702, aU)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto at
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ac = 0
	c4 = m.G1
	if c4 == 2 {
		goto au
	}
	l = e
av:
	db = m.G1
	if db == 2 {
		goto aw
	}
	ad = ac
ax:
	di = m.G1
	if di != 0 {
		goto ay
	}
	ae = base.B2i32(l == 0)
az:
	dj = m.G1
	if dj == 0 {
		goto aA
	}
	aY = ae
	aZ = ac
aB:
	dk = m.G1
	if dk == 0 {
		goto aC
	}
aD:
	dl = m.G1
	a0 = 0
	if base.B2i32(dl == a0)|base.B2i32(ad == a0) != 0 {
		goto aE
	}
i:
	dn = m.G1
	if dn == 0 {
		goto m
	}
e:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(ad == 1) != 0 {
		goto aF
	}
aG:
	dq = m.G1
	if dq == 0 {
		goto aH
	}
m:
	dB = m.G1
	if dB == 1 {
		z = h
		A = k
		B = 2
		goto b
	}
	goto G
au:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	l = da
	goto av
n:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = a2
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + a3
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = l
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + a3
	goto m
aw:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	ad = dh
	goto ax
ay:
	ae = ac
	goto az
aA:
	if ae != 0 {
		goto e
	}
	if l&3 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = af & 31
	if aX == 27 {
		goto e
	}
	if af&2048 != 0 {
		goto e
	}
	aY = af
	aZ = base.B2i32(aX != 5)
	goto aB
aC:
	if aZ != 0 {
		goto i
	}
	if aY&49152 == 0 {
		goto i
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4019(m, l)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		a2 = 0
		goto n
	}
	goto i
aF:
	m.StepsLeft = b - 1
	Fn1119(m, l)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dp = m.G1
	if dp == a1 {
		a2 = a1
		goto n
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ag = a4
	goto J
K:
	if ag == 0 {
		goto aI
	}
aJ:
	s = 2
	goto L
aI:
	dE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if dE == 0 {
		aD = 2
		goto l
	}
	goto aJ
M:
	m.StepsLeft = b - 1
	dG = Fn4272(m, h, V)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		z = h
		A = s
		B = 3
		goto b
	}
	E = dG
	goto N
O:
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	F = E
	a5 = j
	d = e
	a6 = j
	a7 = j
aL:
	dU = m.G1
	if dU == 2 {
		goto aM
	}
	G = j
aN:
	d1 = m.G1
	if d1 == 0 {
		goto aO
	}
	u = a5
	H = a6
	ah = a7
aP:
	d3 = m.G1
	a9 = 0
	if base.B2i32(d3 == a9)|base.B2i32(G == a9) != 0 {
		goto aQ
	}
	p = F
aR:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto aS
	}
	I = base.B2i32(H <= p)
aT:
	if I != 0 {
		goto aU
	}
	ba = 1
aV:
	if ba != 0 {
		goto aW
	}
	bB = u
aX:
	e6 = m.G1
	if e6 == 0 {
		bC = bB
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fg = m.G1
	if fg == 1 {
		z = E
		A = s
		B = 4
		goto b
	}
	bD = bC
	goto P
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(t)))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	F = dT
	a5 = dQ
	d = dP
	a6 = dR
	a7 = dS
	goto aL
j:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aC
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ah
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	bC = 0
	goto o
aM:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	G = d0
	goto aN
aO:
	a8 = d + 8
	d2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	u = 2
	H = d2
	ah = a8
	goto aP
aQ:
	m.StepsLeft = b - 1
	d4 = Fn4111(m, d, F)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		az = F
		aA = u
		aB = H
		aC = 0
		goto j
	}
	p = d4
	goto aR
aS:
	I = H
	goto aT
aU:
	ba = d6
	goto aV
aW:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(G == 1) != 0 {
		goto aY
	}
aZ:
	eT = m.G1
	if eT == 0 {
		goto a0
	}
	au = p
	q = u
	S = I
a1:
	eV = m.G1
	eW = m.G1
	if eW != 0 {
		goto a2
	}
	if au == 0 {
		goto a3
	}
	bt = 127
	bu = int32(uint32(S)>>22) & bt
	T = bu
	bv = base.B2i32(bu != bt)
a4:
	if bv != 0 {
		goto a5
	}
	bw = 1
a6:
	if bw != 0 {
		goto a7
	}
	av = T
a8:
	e1 = m.G1
	if e1 == 0 {
		goto a9
	}
f:
	e5 = m.G1
	if e5 != 0 {
		goto ba
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if bz&3145728 != 1048576 {
		goto bb
	}
bc:
	bA = d
bd:
	bB = bA
	goto aX
aY:
	v = 0
	d9 = m.G1
	if d9 == 2 {
		goto be
	}
	c = d
	bb = v
	bc = v
	ai = v
	aj = v
bf:
	ej = m.G1
	if ej == 2 {
		goto bg
	}
	J = v
bh:
	eq = m.G1
	if eq == 0 {
		goto bi
	}
	K = bb
	L = bc
bj:
	er = m.G1
	if L != 0 {
		goto bk
	}
	be = 1
bl:
	if be == 0 {
		i = K
		goto a
	}
	es = m.G1
	bf = 0
	if base.B2i32(es == bf)|base.B2i32(J == bf) != 0 {
		goto bm
	}
bn:
	eu = m.G1
	if eu == 0 {
		goto bo
	}
	N = K
	ak = L
	O = ai
	P = aj
bp:
	ew = m.G1
	if ew == 0 {
		goto bq
	}
	Q = N
	R = ak
br:
	ex = m.G1
	if R != 0 {
		goto bs
	}
	bi = 1
bt:
	if bi != 0 {
		goto bu
	}
	al = Q
bv:
	eB = m.G1
	if eB == 0 {
		goto bw
	}
	bm = al
	bn = R
bx:
	am = bm
	an = bn
by:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(J == 2) != 0 {
		goto bz
	}
bA:
	eG = m.G1
	if eG == 0 {
		goto bB
	}
	bo = am
bC:
	i = bo
a:
	eI = m.G1
	bp = 3145728
	if base.B2i32(eI == 0)&base.B2i32(i&bp == bp) != 0 {
		goto bD
	}
p:
	bq = 1
	eS = m.G1
	if eS == bq {
		az = p
		aA = u
		aB = I
		aC = bq
		goto j
	}
	goto aZ
be:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	ef = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ee
	bb = ei
	bc = ef
	ai = eh
	aj = eg
	goto bf
k:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = as
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aq
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	goto p
bg:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	J = ep
	goto bh
bi:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bd
	L = base.B2i32(bd&1074321408 == 0)
	goto bj
bk:
	be = er
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn3983(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		ao = K
		ap = L
		aq = ai
		ar = aj
		as = 0
		goto k
	}
	goto bn
bo:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&8192 == 0 {
		i = f
		goto a
	}
	if f&1073745920 == 0 {
		i = f
		goto a
	}
	if c == 0 {
		i = f
		goto a
	}
	if c&3 != 0 {
		i = f
		goto a
	}
	if f&31 == 27 {
		i = f
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+8)))
	N = f
	ak = 1
	O = base.B2i32(uint32(f&532676608) < 12582912)
	P = ev
	goto bp
bq:
	if O != 0 {
		am = N
		an = ak
		goto by
	}
	bg = 127
	bh = int32(uint32(N)>>22) & bg
	Q = bh
	R = base.B2i32(bh != bg)
	goto br
bs:
	bi = ex
	goto bt
bu:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(J == 1) != 0 {
		goto bE
	}
	bk = Q
bF:
	al = bk
	goto bv
bE:
	m.StepsLeft = b - 1
	ez = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	bj = 1
	eA = m.G1
	if eA == bj {
		ao = Q
		ap = R
		aq = O
		ar = P
		as = bj
		goto k
	}
	bk = ez
	goto bF
bw:
	m.StepsLeft = b - 1
	eC = Fn611(m, al)
	a = m.M
	b = m.StepsLeft
	bl = eC + 12
	eD = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = bl
	bn = eD
	goto bx
bz:
	m.StepsLeft = b - 1
	Fn3975(m, c, P, 0, an)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ao = am
		ap = an
		aq = O
		ar = P
		as = 2
		goto k
	}
	goto bA
bB:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = eH
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(c))) = i & -3145729
	goto p
a0:
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	br = d + 12
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at&8192 != 0 {
		goto bG
	}
	bs = br
bH:
	au = base.B2i32(12582911 < uint32(at&532676608))
	q = bs + p
	S = at
	goto a1
bG:
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = eU
	goto bH
a2:
	T = au
	bv = S
	goto a4
a3:
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(eX)
	goto f
a5:
	bw = eV
	goto a6
a7:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(G == 2) != 0 {
		goto bI
	}
	bx = T
bJ:
	av = bx
	goto a8
bI:
	m.StepsLeft = b - 1
	eZ = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		az = T
		aA = q
		aB = S
		aC = 2
		goto j
	}
	bx = eZ
	goto bJ
a9:
	aw = 0
	if av < aw {
		ax = aw
		goto q
	}
	by = av & 16777215
	e2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e2 <= by {
		ax = aw
		goto q
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(by*12)+uint32(_consts[22])))
	ax = e3
q:
	ay = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(e4)
	if ay < 2 {
		goto f
	}
	if ay == 0 {
		goto f
	}
	base.MemoryFill(m, q, int32(0), ay)
	goto f
ba:
	bA = q
	goto bd
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = bz & -3145729
	goto bc
Q:
	m.StepsLeft = b
	return aD
}
func Fn4264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bj, bk, bl, bm, bn, o, bo, bp, bq, br, bs, bt, bu, bv, g int32
	var p, as, G, H, I, at, J, bw, bx, by, bz, bA, bB, bC, c, bD int32
	var au, av, aa, q, bE, aw, bF, bG, ab, bH, K, bI, ax, bJ, v, A int32
	var ay, az, w, aA, bK, bL, bM, aB, bN, aC, B, x, bO, aD, bP, bQ int32
	var aE, bR, ac, bS, L, bT, bU, bV, aF, aG, bW, N, aH, aI, aJ, aK int32
	var bX, aL, aM, aN, ad, ae, bY, aO, d, O, P, bZ, aP, C, aQ, D int32
	var aR, aS, aT, Q, b0, aU, b1, b2, af, b3, b4, aV, t, aW, R, b5 int32
	var aX, b6, ag, b7, aY, aZ, e, S, T, U, b8, a0, b9, ca, cb, a1 int32
	var V, cc, ah, a2, cd, ce, ai, aj, y, cf, a3, a4, u, ak, cg, W int32
	var ch, ci, cj, z, a5, ck, X, cl, cm, al, cn, co, cp, cq, cr, am int32
	var cs, ct, cu, Y, a6, a7, cv, cw, cx, cy, cz, cA, cB, an, cC, cD int32
	var cE, Z, ao, cF, a8, cG, cH, f, cI, cJ, cK, a9, cL, cM, ba, cN int32
	var bb, bc, bd, cO, cP, cQ, cR, cS, cT, ap, cU, cV, cW, be, cX, bf int32
	var E, cY, cZ, F, bg, c0, c1, c2, bh, c3, aq, c4, c5, c6, c7, c8 int32
	var ar, c9, da, db, bi, h, i, j, k, l, n, dc, dd, de, df, dg int32
	var dh, r, di, dj, dk int32
	_ = c5
	s = 0
	bj = m.G1
	if bj == 2 {
		goto i
	}
	g = l0
	p = l1
	as = s
	G = s
	H = s
	I = s
	at = s
	J = s
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	c = s
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	aa = as
	q = at
n:
	bE = m.G1
	aw = 0
	if base.B2i32(bE == aw)|base.B2i32(c == aw) != 0 {
		goto o
	}
	ab = aa
p:
	bH = m.G1
	if bH != 0 {
		goto q
	}
	K = base.B2i32(ab == 0)
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	v = K
	A = H
	ay = I
t:
	az = G
	w = ay
	aA = J
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto v
	}
	B = az
	x = aA
w:
	bO = m.G1
	if x != 0 {
		goto x
	}
	aD = 1
y:
	if aD != 0 {
		goto z
	}
	L = B
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(c == 2) != 0 {
		goto B
	}
	aF = L
C:
	aG = aF
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	aJ = aG
	aK = w
F:
	bX = m.G1
	if bX == 0 {
		goto c
	}
	aL = v
	aM = aJ
	aN = A
	ad = aK
	ae = x
G:
	bY = m.G1
	if bY == 0 {
		goto H
	}
	d = aL
	O = aM
	P = aN
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	Q = O
K:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(c == 3) != 0 {
		goto L
	}
	af = d
M:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
	aV = P
O:
	t = af
	aW = Q
	R = aV
P:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	e = aW
	S = R
	T = ad
	U = ae
R:
	b8 = m.G1
	if U != 0 {
		goto S
	}
	a0 = 1
T:
	if a0 != 0 {
		goto U
	}
	V = S
V:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	aj = t
	y = V
X:
	cf = m.G1
	if aj != 0 {
		goto Y
	}
	a3 = 1
Z:
	if a3 != 0 {
		goto aa
	}
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
c:
	db = m.G1
	if db == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	br = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = bo
	p = bv
	as = bp
	G = bq
	H = br
	I = bs
	at = bt
	J = bu
	goto j
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = n
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 32
	m.StepsLeft = b
	return 0
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	c = bC
	goto l
m:
	au = m.G0
	av = au - 16
	m.G0 = av
	aa = au
	q = av
	goto n
o:
	m.StepsLeft = b - 1
	bF = Fn4046(m, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = aa
		i = G
		j = H
		k = I
		l = J
		n = 0
		goto a
	}
	ab = bF
	goto p
q:
	K = ab
	goto r
s:
	if K != 0 {
		aL = K
		aM = G
		aN = H
		ad = I
		ae = J
		goto G
	}
	ax = g + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bJ <= 0 {
		goto c
	}
	v = g + 12
	A = ax
	ay = 0
	goto t
v:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bL&32 != 0 {
		goto ae
	}
	aB = v
af:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aB+w))))
	aC = 1
	B = bN<<(uint(aC)%32) | aC
	x = base.B2i32(p == 0)
	goto w
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = bM
	goto af
x:
	aD = bO
	goto y
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(c == 1) != 0 {
		goto ag
	}
	ac = B
ah:
	bS = m.G1
	if bS == 0 {
		aG = ac
		goto D
	}
	L = ac
	goto A
ag:
	m.StepsLeft = b - 1
	bQ = Fn183(m, p, B)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bR = m.G1
	if bR == aE {
		h = v
		i = B
		j = A
		k = w
		l = x
		n = aE
		goto a
	}
	ac = bQ
	goto ah
B:
	m.StepsLeft = b - 1
	bU = Fn5057(m, L)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = v
		i = L
		j = A
		k = w
		l = x
		n = 2
		goto a
	}
	aF = bU
	goto C
E:
	N = w + 1
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	aI = base.B2i32(N < aH)
	if N < aH {
		az = aI
		w = N
		aA = x
		goto u
	}
	aJ = aI
	aK = N
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	d = g
	O = base.B2i32(aO&51200 == 2048)
	P = aO
	goto I
J:
	if O != 0 {
		t = d
		aW = O
		R = P
		goto P
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	C = d + 4
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aQ != 0 {
		goto ai
	}
aj:
	aT = 0
ak:
	Q = aT
	goto K
d:
	switch d {
	case 0:
		C = 17863916
		goto b
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	aP = 17865128
ao:
	C = aP
	goto b
am:
	C = 17863912
	goto b
al:
	C = 17863908
	goto b
an:
	aP = 17863836
	goto ao
ai:
	D = aQ
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.B2i32(D&3 == 0)&base.B2i32(aR&8223 == 8194) != 0 {
		goto aq
	}
	if aR&31 != 28 {
		aT = D
		goto ak
	}
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aS != 0 {
		D = aS
		goto ap
	}
	goto aj
L:
	aU = 1
	m.StepsLeft = b - 1
	b1 = Fn3985(m, Q, d, aU)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aU {
		h = d
		i = Q
		j = P
		k = ad
		l = ae
		n = 3
		goto a
	}
	af = b1
	goto M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	aV = b4
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	aX = t + 12
	if R&8192 != 0 {
		goto ar
	}
	ag = aX
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	aY = 127
	aZ = int32(uint32(R)>>22) & aY
	e = ag + b7
	S = aZ
	T = ag
	U = base.B2i32(aZ != aY)
	goto R
ar:
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	ag = b6
	goto as
S:
	a0 = b8
	goto T
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(c == 4) != 0 {
		goto at
	}
	a1 = S
au:
	V = a1
	goto V
at:
	m.StepsLeft = b - 1
	ca = Fn604(m, t)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		h = t
		i = e
		j = S
		k = T
		l = U
		n = 4
		goto a
	}
	a1 = ca
	goto au
W:
	ah = 0
	if V < ah {
		ai = ah
		goto e
	}
	a2 = V & 16777215
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	if cd <= a2 {
		ai = ah
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(a2*12)+uint32(_consts[22])))
	ai = ce
e:
	aj = base.B2i32(uint32(e) <= uint32(T))
	y = ai
	goto X
Y:
	a3 = cf
	goto Z
aa:
	a4 = aj
	u = T
	ak = U
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg != 0 {
		goto aw
	}
	W = q + 8
ax:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 5) != 0 {
		goto ay
	}
	z = W
az:
	a5 = 1
	ck = m.G1
	if ck != 0 {
		goto aA
	}
	X = base.B2i32(1073741823 < uint32(z))
aB:
	cl = m.G1
	if X|cl == 0 {
		E = z<<(uint(a5)%32) | a5
		goto aC
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 6) != 0 {
		goto aD
	}
	bf = z
aE:
	E = bf
aC:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto aF
	}
	F = base.B2i32(p == 0)
aG:
	if F != 0 {
		goto aH
	}
	bg = 1
aI:
	if bg != 0 {
		goto aJ
	}
	aq = E
aK:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 8) != 0 {
		goto aL
	}
f:
	c7 = m.G1
	if c7 == 0 {
		goto aM
	}
aN:
	goto ab
aw:
	W = a4
	goto ax
ay:
	m.StepsLeft = b - 1
	ci = Fn639(m, u, e, W, y)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = W
		i = e
		j = y
		k = u
		l = ak
		n = 5
		goto a
	}
	z = ci
	goto az
aA:
	X = ak
	goto aB
aD:
	al = 0
	cn = m.G1
	if cn == 2 {
		goto aO
	}
	Y = z
	a6 = al
	a7 = al
aP:
	cv = m.G1
	if cv == 2 {
		goto aQ
	}
	an = al
aR:
	cC = m.G1
	if cC == 0 {
		goto aS
	}
	Z = a6
	ao = a7
aT:
	cF = m.G1
	a8 = 0
	if base.B2i32(cF == a8)|base.B2i32(an == a8) != 0 {
		goto aU
	}
	f = Z
aV:
	cI = m.G1
	if cI == 0 {
		goto aW
	}
aX:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(an == 1) != 0 {
		goto aY
	}
aZ:
	cM = m.G1
	if cM == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		h = z
		i = e
		j = y
		k = u
		l = X
		n = 6
		goto a
	}
	bf = be
	goto aE
aO:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	ct = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Y = cs
	a6 = cu
	a7 = ct
	goto aP
h:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bd
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = Y
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	be = 0
	goto g
aQ:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	an = cB
	goto aR
aS:
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = cE
	ao = cD
	goto aT
aU:
	m.StepsLeft = b - 1
	cG = Fn1440(m, Z, ao, 10, 20)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		bc = Z
		bd = 0
		goto h
	}
	f = cG
	goto aV
aW:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ&-253953 | 57344
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cL = m.G1
	if cL == a9 {
		bc = f
		bd = a9
		goto h
	}
	goto aZ
a0:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba&16384 != 0 {
		goto a1
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = Y
	bb = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bb
	be = f
	goto g
a1:
	*(*int32)(unsafe.Add(a, uint32(f))) = ba&-229377 | 32768
	bb = Y
	goto a2
aF:
	F = X
	goto aG
aH:
	bg = cY
	goto aI
aJ:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 7) != 0 {
		goto a3
	}
	bh = E
a4:
	c3 = m.G1
	if c3 == 0 {
		goto f
	}
	aq = bh
	goto aK
a3:
	m.StepsLeft = b - 1
	c1 = Fn183(m, p, E)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		h = E
		i = e
		j = y
		k = u
		l = F
		n = 7
		goto a
	}
	bh = c1
	goto a4
aL:
	m.StepsLeft = b - 1
	c5 = Fn5057(m, aq)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		h = aq
		i = e
		j = y
		k = u
		l = F
		n = 8
		goto a
	}
	goto f
aM:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = u + c8
	c9 = base.B2i32(uint32(ar) < uint32(e))
	if uint32(ar) < uint32(e) {
		a4 = c9
		u = ar
		ak = F
		goto av
	}
	goto aN
ac:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 12
	goto c
ad:
	m.G0 = q + 16
	if p != 0 {
		goto a5
	}
	bi = g
a6:
	m.StepsLeft = b
	return bi
a5:
	bi = p
	goto a6
}
func Fn4274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aZ, a0, a1, a2, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, d int32
	var e, f, c, as, aa, at, B, bc, bd, be, bf, bg, bh, bi, g, bj int32
	var bk, au, bl, J, s, bm, av, K, L, bn, aw, ax, N, ab, bo, ay int32
	var ac, bp, az, bq, br, O, bs, aA, ad, aB, bt, bu, ae, bv, bw, bx int32
	var aC, P, Q, R, by, bz, aD, bA, af, bB, bC, aE, aF, S, ag, t int32
	var bD, aG, u, T, bE, aH, C, bF, bG, bH, U, bI, v, bJ, bK, bL int32
	var D, bM, bN, aI, aJ, ah, E, bO, V, i, bP, bQ, bR, w, bS, x int32
	var bT, bU, bV, F, bW, aK, bX, aL, aM, ai, bY, aj, y, aN, aO, bZ int32
	var b0, aP, aQ, aR, z, G, H, I, b1, aS, ak, al, W, am, b2, aT int32
	var X, an, ao, ap, b3, b4, b5, Y, Z, b6, b7, b8, aU, aV, aq, aW int32
	var aX, aY, b9, ca, cb, ar, cc, cd, ce, j, k, l, n, o, p, q int32
	var cf, cg, ch, ci, cj, ck, r, cl, cm, cn int32
	A = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	d = l0
	e = l1
	f = l2
	c = l3
	as = A
	aa = A
	at = A
	B = A
g:
	bc = m.G1
	if bc == 2 {
		goto h
	}
	g = A
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	J = as
	s = at
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	K = J
	L = aa
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	N = K
	ab = L
o:
	bo = m.G1
	if N != 0 {
		goto p
	}
	ay = 1
q:
	ac = 0
	bp = m.G1
	if base.B2i32(bp == ac)|base.B2i32(g == ac) != 0 {
		goto r
	}
	az = ac
s:
	if az != 0 {
		goto t
	}
	O = ab
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	P = N
	Q = O
	R = B
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	af = P
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	aF = Q
A:
	S = af
	ag = aF
	t = R
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	u = S
	T = ag
D:
	bE = m.G1
	if bE == 0 {
		goto E
	}
	C = T
F:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	U = d
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	v = U
J:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	D = C
L:
	bM = m.G1
	if bM == 0 {
		goto M
	}
	aI = u
N:
	aJ = v
	ah = aI
	E = D
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto P
	}
	V = aJ
	i = ah
Q:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	w = E
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	x = V
U:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	F = w
W:
	bW = m.G1
	if F != 0 {
		goto X
	}
	aK = 1
Y:
	if aK == 0 {
		aJ = x
		ah = i
		E = F
		goto O
	}
	bX = m.G1
	if bX == 0 {
		z = x
		G = c
		H = i
		I = F
		goto b
	}
	aL = x
	aM = i
	ai = F
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	aP = aL
	aQ = c
	aR = aM
ab:
	z = aP
	G = aQ
	H = aR
	I = ai
b:
	b1 = m.G1
	if b1 != 0 {
		goto ac
	}
	aS = f - z
ad:
	ak = z
	al = G
	W = aS
	am = I
c:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	aT = ak
	X = al
	an = W
	ao = am
	ap = t
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	Y = aT
	Z = e
ah:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	aU = Y
	aV = Z
	aq = X
	aW = an
	aX = ao
	aY = ap
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	ar = aU
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 7) != 0 {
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
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = a4
	e = bb
	f = a5
	c = a6
	as = a7
	aa = a8
	at = a9
	B = ba
	goto g
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 32
	m.StepsLeft = b
	return 0
h:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto i
j:
	bk = m.G0
	au = bk - 32
	m.G0 = au
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	J = bl & 1
	s = au
	goto k
l:
	if J != 0 {
		aT = d
		X = c
		an = J
		ao = aa
		ap = B
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	K = av & 3145728
	L = av
	goto m
n:
	if K != 0 {
		S = K
		ag = L
		t = B
		goto B
	}
	aw = 127
	ax = int32(uint32(L)>>22) & aw
	N = base.B2i32(ax != aw)
	ab = ax
	goto o
p:
	ay = bo
	goto q
r:
	az = ay
	goto s
t:
	m.StepsLeft = b - 1
	bq = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		j = d
		k = e
		l = c
		n = N
		o = ab
		p = B
		q = 0
		goto a
	}
	O = bq
	goto u
v:
	aA = d + 12
	ad = 0
	if O < ad {
		ae = ad
		goto d
	}
	aB = O & 16777215
	bt = *(*int32)(unsafe.Add(a, _consts[20]))
	if bt <= aB {
		ae = ad
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB*12)+uint32(_consts[22])))
	ae = bu
d:
	bv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bw&32 != 0 {
		goto ar
	}
	aC = aA
as:
	P = aC
	Q = ae
	R = bv
	goto w
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = bx
	goto as
x:
	m.StepsLeft = b - 1
	bz = Fn3992(m, P, R, Q)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bA = m.G1
	if bA == aD {
		j = d
		k = e
		l = c
		n = P
		o = Q
		p = R
		q = aD
		goto a
	}
	af = bz
	goto y
z:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = bC&-3145729 | af
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = aE
	goto A
C:
	if S == 3145728 {
		aU = d
		aV = e
		aq = c
		aW = S
		aX = ag
		aY = t
		goto al
	}
	aG = 0
	u = aG
	T = base.B2i32(e == aG)
	goto D
E:
	if T != 0 {
		ak = d
		al = c
		W = u
		am = T
		goto c
	}
	aH = base.B2i32(uint32(f) <= uint32(e))
	if uint32(f) <= uint32(e) {
		ak = d
		al = c
		W = u
		am = aH
		goto c
	}
	C = aH
	goto F
G:
	m.StepsLeft = b - 1
	bG = Fn4046(m, d)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		j = d
		k = e
		l = c
		n = u
		o = C
		p = t
		q = 2
		goto a
	}
	U = bG
	goto H
I:
	if U != 0 {
		aL = U
		aM = u
		ai = C
		goto Z
	}
	v = f
	goto J
K:
	m.StepsLeft = b - 1
	bK = Fn3532(m, c, e, v, v)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = v
		k = e
		l = c
		n = u
		o = C
		p = t
		q = 3
		goto a
	}
	D = bK
	goto L
M:
	bN = base.B2i32(D == 0)
	if D == 0 {
		z = v
		G = c
		H = bN
		I = D
		goto b
	}
	aI = v
	goto N
P:
	V = ah
	i = E
	goto Q
R:
	m.StepsLeft = b - 1
	bQ = Fn639(m, E, f, 0, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = V
		k = e
		l = c
		n = i
		o = E
		p = t
		q = 4
		goto a
	}
	w = bQ
	goto S
T:
	if uint32(w-9) < 5 {
		goto e
	}
	if w == 32 {
		goto e
	}
	if w != 0 {
		z = V
		G = c
		H = i
		I = w
		goto b
	}
e:
	x = i
	goto U
V:
	m.StepsLeft = b - 1
	bU = Fn3532(m, c, e, x, f)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = x
		k = e
		l = c
		n = i
		o = w
		p = t
		q = 5
		goto a
	}
	F = bU
	goto W
X:
	aK = bW
	goto Y
aa:
	aj = f
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = aj - 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aN != 0 {
		goto au
	}
av:
	b0 = base.B2i32(uint32(e) < uint32(y))
	if uint32(e) < uint32(y) {
		aj = y
		goto at
	}
	aP = e
	aQ = b0
	aR = y
	goto ab
au:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[64]))))
	bZ = base.B2i32(aO == 0)
	if aO == 0 {
		z = aj
		G = bZ
		H = y
		I = ai
		goto b
	}
	goto av
ac:
	aS = H
	goto ad
ae:
	m.G0 = s + 32
	m.StepsLeft = b
	return W
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[65]))
	Y = b5
	Z = s + 16
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16802348, Z)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = Y
		k = Z
		l = X
		n = an
		o = ao
		p = ap
		q = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ca = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	cb = *(*int32)(unsafe.Add(a, _consts[65]))
	ar = cb
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1016(m, ar, 16801387, s)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = ar
		k = aV
		l = aq
		n = aW
		o = aX
		p = aY
		q = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c9, da, db, dc, dd, u, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, t, A, F, G, aW, H, I, J, K, L, N, dp, dq, dr int32
	var ds, dt, du, dv, d, dw, b4, dx, dy, c, dz, b5, dA, dB, dC, dD int32
	var dE, dF, dG, P, dH, dI, dJ, dK, dL, dM, dN, aX, dO, b6, dP, b7 int32
	var dQ, b8, dR, dS, dT, dU, aY, dV, b9, dW, dX, ca, cb, dY, dZ, d0 int32
	var d1, d2, cc, d3, d4, d5, d6, d7, cd, d8, d9, ea, eb, ec, ed, ee int32
	var ai, ef, eg, eh, ei, aj, T, aZ, a0, ej, ek, el, em, en, eo, ep int32
	var ak, eq, ce, er, es, al, et, eu, cf, ev, a1, ew, cg, ex, a2, a3 int32
	var a4, ey, ez, eA, eB, eC, eD, am, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, an, eO, eP, eQ, eR, ao, U, a5, a6, eS, eT, eU, eV, eW int32
	var eX, eY, ap, eZ, ch, e0, e1, aq, e2, e3, ci, e4, a7, e5, cj, e6 int32
	var a8, a9, ba, e7, e8, e9, fa, fb, fc, ar, fd, fe, ff, fg, fh, ck int32
	var fi, fj, fk, fl, fm, as, fn, fo, fp, fq, at, V, bb, bc, fr, fs int32
	var ft, fu, fv, fw, fx, au, fy, cl, fz, fA, av, fB, fC, cm, fD, bd int32
	var fE, cn, fF, be, bf, bg, fG, fH, fI, fJ, fK, fL, aw, fM, fN, fO int32
	var fP, fQ, co, fR, fS, fT, fU, fV, ax, fW, fX, fY, fZ, ay, W, bh int32
	var bi, f0, f1, f2, f3, f4, f5, f6, az, f7, cp, f8, f9, aA, ga, gb int32
	var cq, gc, bj, gd, cr, ge, bk, bl, bm, gf, gg, gh, gi, gj, gk, aB int32
	var gl, gm, gn, gp, gq, cs, gr, gs, gt, gu, gv, aC, gw, gx, gy, gz int32
	var aD, X, bn, bo, gA, gB, gC, gD, gE, gF, gG, aE, gH, ct, gI, gJ int32
	var aF, gK, gL, cu, gM, bp, gN, cv, gO, bq, br, bs, gP, gQ, gR, gS int32
	var gT, gU, aG, gV, gW, gX, gY, gZ, cw, cx, cy, g0, bt, bu, cz, v int32
	var g1, cA, cB, cC, B, C, q, cD, cE, w, bv, bw, g2, g3, g4, cF int32
	var cG, g5, Q, bx, g6, g7, g8, D, g9, aH, E, ha, cH, hb, by, hc int32
	var hd, he, hf, hg, bz, hh, hi, hj, Y, cI, cJ, hk, hl, hm, hn, ho int32
	var hp, hq, bA, hr, hs, ht, aI, bB, hu, cK, hv, hw, x, hx, hy, hz int32
	var cL, hA, hB, cM, cN, bC, cO, hC, cP, cQ, cR, cS, hD, hE, hF, hG int32
	var hH, hI, bD, hJ, hK, hL, cT, hM, bE, hN, cU, O, hO, hP, hQ, Z int32
	var hR, cV, hS, hT, hU, hV, hW, aa, hX, hY, hZ, h0, h1, r, R, bF int32
	var cW, bG, h2, h3, h4, h5, h6, h7, h8, aJ, h9, ia, ab, aK, ac, ib int32
	var cX, cY, ic, id, cZ, ie, ig, ih, aL, ii, c0, ij, ik, c1, il, bH int32
	var im, bI, in, io, aM, aN, bJ, bK, bL, ip, bM, iq, ir, is, bN, bO int32
	var bP, bQ, it, iu, iv, iw, ix, iy, ad, iz, iA, iB, iC, iD, iE, iF int32
	var aO, iG, iH, iI, aP, iJ, iK, iL, aQ, iM, c2, iN, iO, iP, iQ, iR int32
	var ae, iS, iT, iU, iV, iW, s, S, bR, c3, bS, iX, iY, iZ, i0, i1 int32
	var i2, i3, aR, i4, i5, af, aS, ag, i6, c4, c5, i7, i8, c6, i9, ja int32
	var jb, aT, jc, c7, jd, je, c8, jf, bT, jg, bU, jh, ji, aU, aV, bV int32
	var bW, bX, jj, bY, jk, jl, jm, bZ, b0, b1, b2, jn, jo, jp, jq, jr int32
	var js, ah, jt, ju, jv, jw, jx, b3, jy, jz, e, f, g, h, i, j int32
	var k, l, n, o, p, jA, jB, jC, jD, jE, jF, y, jG, jH, jI int32
	_, _ = iq, jk
	z = 0
	c9 = m.G1
	if c9 == 2 {
		goto x
	}
	t = l0
	A = l1
	F = z
	G = z
	aW = z
	H = z
	I = z
	J = z
	K = z
	L = z
	N = z
y:
	dp = m.G1
	if dp == 2 {
		goto z
	}
	d = z
A:
	dw = m.G1
	b4 = 0
	if base.B2i32(dw == b4)|base.B2i32(d == b4) != 0 {
		goto B
	}
	c = aW
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
G:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
O:
	gZ = m.G1
	if gZ == 0 {
		goto P
	}
	bu = A
	cz = G
	v = J
Q:
	g1 = m.G1
	if g1 == 0 {
		goto R
	}
	cB = bu
	cC = H
	B = K
	C = L
S:
	q = cB
	cD = F
	cE = cz
	w = cC
	bv = I
	bw = N
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = m.G1
	if g2 == 0 {
		goto U
	}
	Q = cD
	bx = cE
V:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
	D = bv
X:
	g9 = m.G1
	if g9 == 0 {
		goto Y
	}
	aH = bx
	E = bw
Z:
	ha = m.G1
	cH = 0
	if E&base.B2i32(ha == cH) == cH {
		goto aa
	}
	O = aH
ab:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 9) != 0 {
		goto ac
	}
	Z = Q
ad:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 10) != 0 {
		goto ae
	}
af:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 11) != 0 {
		goto ag
	}
	aO = Z
ah:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 12) != 0 {
		goto ai
	}
	aP = aO
aj:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(d == 13) != 0 {
		goto ak
	}
	aQ = aP
al:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(d == 14) != 0 {
		goto am
	}
an:
	jx = m.G1
	if jx == 0 {
		goto ao
	}
l:
	jz = m.G1
	if jz == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 44
	dd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	df = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+16))
	di = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+40))
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	t = de
	A = do
	F = dg
	G = df
	aW = dh
	H = di
	I = dm
	J = dj
	K = dk
	L = dl
	N = dn
	goto y
a:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = p
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = o
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 44
	m.StepsLeft = b
	return 0
z:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	d = dv
	goto A
B:
	m.StepsLeft = b - 1
	dx = Fn4292(m, t, A)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		e = A
		f = F
		g = G
		h = aW
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = 0
		goto a
	}
	c = dx
	goto C
D:
	b5 = 0
	dA = m.G1
	if dA == 2 {
		goto aq
	}
	P = t
ar:
	dH = m.G1
	if dH == 2 {
		goto as
	}
	aX = b5
at:
	dO = m.G1
	if dO != 0 {
		goto au
	}
	b6 = base.B2i32(P == 0)
av:
	dP = m.G1
	if dP == 0 {
		goto aw
	}
ax:
	dQ = m.G1
	b8 = 0
	if base.B2i32(dQ == b8)|base.B2i32(aX == b8) != 0 {
		goto ay
	}
az:
	dS = m.G1
	if dS == 0 {
		goto aA
	}
aB:
	dT = m.G1
	if dT == 0 {
		goto aC
	}
	aY = P
aD:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aX == 1) != 0 {
		goto aE
	}
aF:
	dX = m.G1
	if dX == 0 {
		goto aG
	}
m:
	cd = 1
	d8 = m.G1
	if d8 == cd {
		e = A
		f = F
		g = G
		h = c
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = cd
		goto a
	}
	goto E
aq:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	P = dG
	goto ar
n:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = cb
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + cc
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = ca
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + cc
	goto m
as:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aX = dN
	goto at
au:
	b6 = b5
	goto av
aw:
	if b6 != 0 {
		goto b
	}
	if P&3 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b7&31 != 2 {
		goto b
	}
	if b7&8192 != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P - -64))) = 2498
	goto m
b:
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1019(m, P, 2)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ca = P
		cb = 0
		goto n
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	dU = *(*int32)(unsafe.Add(a, _consts[11]))
	aY = dU
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1016(m, aY, 16794282, 0)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dW = m.G1
	if dW == b9 {
		ca = aY
		cb = b9
		goto n
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ea = m.G1
	if ea == 2 {
		goto aH
	}
	aj = t
	T = 16780964
	aZ = 1836
	a0 = -1
aI:
	ej = m.G1
	if ej == 2 {
		goto aJ
	}
	ak = 0
aK:
	eq = m.G1
	ce = 0
	if base.B2i32(eq == ce)|base.B2i32(ak == ce) != 0 {
		goto aL
	}
	al = aj
aM:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(ak == 1) != 0 {
		goto aN
	}
	a1 = T
aO:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ak == 2) != 0 {
		goto aP
	}
o:
	eH = m.G1
	if eH == 1 {
		e = A
		f = F
		g = G
		h = c
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = 2
		goto a
	}
	goto G
aH:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ai)))
	eg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ef
	T = eg
	aZ = eh
	a0 = ei
	goto aI
c:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = a4
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	goto o
aJ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	ak = ep
	goto aK
aL:
	m.StepsLeft = b - 1
	er = Fn498(m, aj)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		a2 = aj
		a3 = T
		a4 = 0
		goto c
	}
	al = er
	goto aM
aN:
	m.StepsLeft = b - 1
	eu = Fn4343(m, T)
	a = m.M
	b = m.StepsLeft
	cf = 1
	ev = m.G1
	if ev == cf {
		a2 = al
		a3 = T
		a4 = cf
		goto c
	}
	a1 = eu
	goto aO
aP:
	cg = 1
	m.StepsLeft = b - 1
	Fn4972(m, al, a1, aZ, a0, cg)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == cg {
		a2 = al
		a3 = a1
		a4 = 2
		goto c
	}
	goto o
H:
	eJ = m.G1
	if eJ == 2 {
		goto aQ
	}
	ao = t
	U = 16868006
	a5 = 1836
	a6 = -1
aR:
	eS = m.G1
	if eS == 2 {
		goto aS
	}
	ap = 0
aT:
	eZ = m.G1
	ch = 0
	if base.B2i32(eZ == ch)|base.B2i32(ap == ch) != 0 {
		goto aU
	}
	aq = ao
aV:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(ap == 1) != 0 {
		goto aW
	}
	a7 = U
aX:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(ap == 2) != 0 {
		goto aY
	}
p:
	fg = m.G1
	if fg == 1 {
		e = A
		f = F
		g = G
		h = c
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = 3
		goto a
	}
	goto I
aQ:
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
	U = eP
	a5 = eQ
	a6 = eR
	goto aR
d:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ba
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a8
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a6
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	goto p
aS:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	ap = eY
	goto aT
aU:
	m.StepsLeft = b - 1
	e0 = Fn498(m, ao)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		a8 = ao
		a9 = U
		ba = 0
		goto d
	}
	aq = e0
	goto aV
aW:
	m.StepsLeft = b - 1
	e3 = Fn4343(m, U)
	a = m.M
	b = m.StepsLeft
	ci = 1
	e4 = m.G1
	if e4 == ci {
		a8 = aq
		a9 = U
		ba = ci
		goto d
	}
	a7 = e3
	goto aX
aY:
	cj = 1
	m.StepsLeft = b - 1
	Fn4972(m, aq, a7, a5, a6, cj)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == cj {
		a8 = aq
		a9 = a7
		ba = 2
		goto d
	}
	goto p
J:
	ck = 0
	fi = m.G1
	if fi == 2 {
		goto aZ
	}
	at = t
	V = 16795758
	bb = 2499
	bc = ck
a0:
	fr = m.G1
	if fr == 2 {
		goto a1
	}
	au = ck
a2:
	fy = m.G1
	cl = 0
	if base.B2i32(fy == cl)|base.B2i32(au == cl) != 0 {
		goto a3
	}
	av = at
a4:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(au == 1) != 0 {
		goto a5
	}
	bd = V
a6:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(au == 2) != 0 {
		goto a7
	}
q:
	fP = m.G1
	if fP == 1 {
		e = A
		f = F
		g = G
		h = c
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = 4
		goto a
	}
	goto K
aZ:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 16
	fm = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(as)))
	fo = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = fn
	V = fo
	bb = fp
	bc = fq
	goto a0
e:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bg
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = be
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bc
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 16
	goto q
a1:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	au = fx
	goto a2
a3:
	m.StepsLeft = b - 1
	fz = Fn498(m, at)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		be = at
		bf = V
		bg = 0
		goto e
	}
	av = fz
	goto a4
a5:
	m.StepsLeft = b - 1
	fC = Fn4343(m, V)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fD = m.G1
	if fD == cm {
		be = av
		bf = V
		bg = cm
		goto e
	}
	bd = fC
	goto a6
a7:
	cn = 1
	m.StepsLeft = b - 1
	Fn4972(m, av, bd, bb, bc, cn)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == cn {
		be = av
		bf = bd
		bg = 2
		goto e
	}
	goto q
L:
	co = 0
	fR = m.G1
	if fR == 2 {
		goto a8
	}
	ay = t
	W = 16790166
	bh = 2500
	bi = co
a9:
	f0 = m.G1
	if f0 == 2 {
		goto ba
	}
	az = co
bb:
	f7 = m.G1
	cp = 0
	if base.B2i32(f7 == cp)|base.B2i32(az == cp) != 0 {
		goto bc
	}
	aA = ay
bd:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(az == 1) != 0 {
		goto be
	}
	bj = W
bf:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(az == 2) != 0 {
		goto bg
	}
r:
	gp = m.G1
	if gp == 1 {
		e = A
		f = F
		g = G
		h = c
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = 5
		goto a
	}
	goto M
a8:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(ax)))
	fX = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = fW
	W = fX
	bh = fY
	bi = fZ
	goto a9
f:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = bm
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bk
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bi
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	goto r
ba:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	az = f6
	goto bb
bc:
	m.StepsLeft = b - 1
	f8 = Fn498(m, ay)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		bk = ay
		bl = W
		bm = 0
		goto f
	}
	aA = f8
	goto bd
be:
	m.StepsLeft = b - 1
	gb = Fn4343(m, W)
	a = m.M
	b = m.StepsLeft
	cq = 1
	gc = m.G1
	if gc == cq {
		bk = aA
		bl = W
		bm = cq
		goto f
	}
	bj = gb
	goto bf
bg:
	cr = 1
	m.StepsLeft = b - 1
	Fn4972(m, aA, bj, bh, bi, cr)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cr {
		bk = aA
		bl = bj
		bm = 2
		goto f
	}
	goto r
N:
	cs = 0
	gr = m.G1
	if gr == 2 {
		goto bh
	}
	aD = t
	X = 16884493
	bn = 2501
	bo = cs
bi:
	gA = m.G1
	if gA == 2 {
		goto bj
	}
	aE = cs
bk:
	gH = m.G1
	ct = 0
	if base.B2i32(gH == ct)|base.B2i32(aE == ct) != 0 {
		goto bl
	}
	aF = aD
bm:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(aE == 1) != 0 {
		goto bn
	}
	bp = X
bo:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(aE == 2) != 0 {
		goto bp
	}
s:
	gY = m.G1
	if gY == 1 {
		e = A
		f = F
		g = G
		h = c
		i = H
		j = I
		k = J
		l = K
		n = L
		o = N
		p = 6
		goto a
	}
	goto O
bh:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 16
	gv = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(aC)))
	gx = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = gw
	X = gx
	bn = gy
	bo = gz
	goto bi
g:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = bs
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bq
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bo
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 16
	goto s
bj:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	aE = gG
	goto bk
bl:
	m.StepsLeft = b - 1
	gI = Fn498(m, aD)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		bq = aD
		br = X
		bs = 0
		goto g
	}
	aF = gI
	goto bm
bn:
	m.StepsLeft = b - 1
	gL = Fn4343(m, X)
	a = m.M
	b = m.StepsLeft
	cu = 1
	gM = m.G1
	if gM == cu {
		bq = aF
		br = X
		bs = cu
		goto g
	}
	bp = gL
	goto bo
bp:
	cv = 1
	m.StepsLeft = b - 1
	Fn4972(m, aF, bp, bn, bo, cv)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == cv {
		bq = aF
		br = bp
		bs = 2
		goto g
	}
	goto s
P:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = 0
	cy = base.B2i32(cw&8192 == cx)
	if cy == cx {
		goto bq
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bt = g0
br:
	bu = base.B2i32(bt <= 0)
	cz = cy
	v = bt
	goto Q
bq:
	bt = int32(uint32(cw)>>15) & 127
	goto br
R:
	if bu != 0 {
		goto l
	}
	cA = 0
	cB = cA
	cC = cA
	B = c + 8
	C = c + 16
	goto S
U:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if g3&32 != 0 {
		goto bs
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(C)))
	cF = g4
bt:
	cG = cF + w
	g5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	Q = g5
	bx = cG
	goto V
bs:
	cF = B
	goto bt
W:
	m.StepsLeft = b - 1
	g7 = Fn4335(m, Q)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		e = q
		f = Q
		g = bx
		h = c
		i = w
		j = bv
		k = v
		l = B
		n = C
		o = bw
		p = 7
		goto a
	}
	D = g7
	goto X
Y:
	aH = q
	E = base.B2i32(0 <= q+1073741824)
	goto Z
aa:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(d == 8) != 0 {
		goto bu
	}
	bE = aH
bv:
	hN = m.G1
	if hN != 0 {
		goto bw
	}
	cU = bE >> 1
bx:
	O = cU
	goto ab
bu:
	by = 0
	hc = m.G1
	if hc == 2 {
		goto by
	}
	Y = q
	cI = by
	cJ = by
bz:
	hk = m.G1
	if hk == 2 {
		goto bA
	}
	bA = by
bB:
	hr = m.G1
	if hr == 0 {
		goto bC
	}
	aI = cI
	bB = cJ
bD:
	hu = m.G1
	cK = 0
	if base.B2i32(hu == cK)|base.B2i32(bA == cK) != 0 {
		goto bE
	}
	x = aI
bF:
	hx = m.G1
	if hx == 0 {
		goto bG
	}
bH:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(bA == 1) != 0 {
		goto bI
	}
bJ:
	hB = m.G1
	if hB == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hM = m.G1
	if hM == 1 {
		e = q
		f = Q
		g = aH
		h = c
		i = w
		j = D
		k = v
		l = B
		n = C
		o = E
		p = 8
		goto a
	}
	bE = cT
	goto bv
by:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 12
	hg = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bz)))
	hi = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Y = hh
	cI = hj
	cJ = hi
	goto bz
u:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = cS
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = Y
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bB
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 12
	cT = 0
	goto t
bA:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	bA = hq
	goto bB
bC:
	hs = *(*int32)(unsafe.Add(a, _consts[5]))
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = ht
	bB = hs
	goto bD
bE:
	m.StepsLeft = b - 1
	hv = Fn1440(m, aI, bB, 10, 20)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		cR = aI
		cS = 0
		goto u
	}
	x = hv
	goto bF
bG:
	hy = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = hy&-253953 | 57344
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4765(m, x)
	a = m.M
	b = m.StepsLeft
	cL = 1
	hA = m.G1
	if hA == cL {
		cR = x
		cS = cL
		goto u
	}
	goto bJ
bK:
	cM = Y >> 31
	cN = cM ^ Y - cM
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if bC&16384 != 0 {
		goto bL
	}
	hC = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cN
	cP = bC
	cQ = 1
bM:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = cQ
	if Y < 0 {
		goto bN
	}
bO:
	cT = x
	goto t
bL:
	cO = bC&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	cP = cO
	cQ = cN
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(x))) = cP & -8193
	goto bO
bw:
	cU = bE
	goto bx
ac:
	m.StepsLeft = b - 1
	hP = Fn4335(m, Q)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		e = q
		f = Q
		g = O
		h = c
		i = w
		j = D
		k = v
		l = B
		n = C
		o = E
		p = 9
		goto a
	}
	Z = hP
	goto ad
ae:
	cV = 0
	hS = m.G1
	if hS == 2 {
		goto bP
	}
	r = t
	R = Z
	bF = 3
	cW = cV
	bG = 1
bQ:
	h2 = m.G1
	if h2 == 2 {
		goto bR
	}
	aJ = cV
bS:
	h9 = m.G1
	if h9 == 0 {
		goto bT
	}
	aK = bF
	ac = cW
bU:
	ib = m.G1
	cX = 0
	if base.B2i32(ib == cX)|base.B2i32(aJ == cX) != 0 {
		goto bV
	}
	cZ = aK
bW:
	ie = m.G1
	if ie == 0 {
		goto bX
	}
	aL = cZ
bY:
	ii = m.G1
	if aL != 0 {
		goto bZ
	}
	c0 = 1
b0:
	if c0 != 0 {
		goto b1
	}
b2:
	is = m.G1
	if is == 0 {
		goto b3
	}
v:
	iC = m.G1
	if iC == 1 {
		e = q
		f = Z
		g = O
		h = c
		i = w
		j = D
		k = v
		l = B
		n = C
		o = E
		p = 10
		goto a
	}
	goto af
bP:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 20
	hW = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(aa)))
	hY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	r = hX
	R = hY
	bF = hZ
	cW = h1
	bG = h0
	goto bQ
h:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = bQ
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ac
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	goto v
bR:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	aJ = h8
	goto bS
bT:
	ia = m.G0
	ab = ia - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bF
	aK = ab + 4
	ac = ab
	goto bU
bV:
	cY = 0
	m.StepsLeft = b - 1
	ic = Fn4973(m, r, R, r, bG, 9, cY, R, aK)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		bN = r
		bO = R
		bP = aK
		bQ = cY
		goto h
	}
	cZ = ic
	goto bW
bX:
	ig = *(*int32)(unsafe.Add(a, _consts[9]))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ig+172))))
	aL = base.B2i32(ih&1 == 0)
	goto bY
bZ:
	c0 = ii
	goto b0
b1:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(aJ == 1) != 0 {
		goto b4
	}
	bH = R
b5:
	im = m.G1
	if im == 0 {
		goto b6
	}
	bJ = r
	bK = bH
	bL = aL
b7:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aJ == 2) != 0 {
		goto b8
	}
b9:
	goto b2
b4:
	m.StepsLeft = b - 1
	ik = Fn4347(m, R)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	il = m.G1
	if il == c1 {
		bN = r
		bO = R
		bP = aL
		bQ = c1
		goto h
	}
	bH = ik
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bH
	bI = 2913
	if r == 0 {
		aM = r
		aN = bI
		goto i
	}
	if r&3 != 0 {
		aM = r
		aN = bI
		goto i
	}
	in = *(*int32)(unsafe.Add(a, uint32(r)))
	if in&8223 != 8194 {
		aM = r
		aN = bI
		goto i
	}
	io = *(*int32)(unsafe.Add(a, uint32(r - -64)))
	aM = io
	aN = 2929
i:
	bJ = aM
	bK = aN
	bL = ac + 12
	goto b7
b8:
	bM = 1
	m.StepsLeft = b - 1
	iq = Fn4948(m, bJ, bK, bM, bL, bM)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == bM {
		bN = bJ
		bO = bK
		bP = bL
		bQ = 2
		goto h
	}
	goto b9
b3:
	m.G0 = ac + 16
	goto v
ag:
	m.StepsLeft = b - 1
	iE = Fn4331(m, D)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		e = q
		f = Z
		g = O
		h = c
		i = w
		j = D
		k = v
		l = B
		n = C
		o = E
		p = 11
		goto a
	}
	aO = iE
	goto ah
ai:
	m.StepsLeft = b - 1
	iH = Fn4347(m, aO)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		e = q
		f = aO
		g = O
		h = c
		i = w
		j = D
		k = v
		l = B
		n = C
		o = E
		p = 12
		goto a
	}
	aP = iH
	goto aj
ak:
	m.StepsLeft = b - 1
	iK = Fn4335(m, aP)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		e = q
		f = aP
		g = O
		h = c
		i = w
		j = D
		k = v
		l = B
		n = C
		o = E
		p = 13
		goto a
	}
	aQ = iK
	goto al
am:
	c2 = 0
	iN = m.G1
	if iN == 2 {
		goto ca
	}
	s = t
	S = aQ
	bR = 4
	c3 = c2
	bS = 1
cb:
	iX = m.G1
	if iX == 2 {
		goto cc
	}
	aR = c2
cd:
	i4 = m.G1
	if i4 == 0 {
		goto ce
	}
	aS = bR
	ag = c3
cf:
	i6 = m.G1
	c4 = 0
	if base.B2i32(i6 == c4)|base.B2i32(aR == c4) != 0 {
		goto cg
	}
	c6 = aS
ch:
	i9 = m.G1
	if i9 == 0 {
		goto ci
	}
	aT = c6
cj:
	jc = m.G1
	if aT != 0 {
		goto ck
	}
	c7 = 1
cl:
	if c7 != 0 {
		goto cm
	}
cn:
	jm = m.G1
	if jm == 0 {
		goto co
	}
w:
	jw = m.G1
	if jw == 1 {
		e = q
		f = aQ
		g = O
		h = c
		i = w
		j = D
		k = v
		l = B
		n = C
		o = E
		p = 14
		goto a
	}
	goto an
ca:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 20
	iR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(ae)))
	iT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	s = iS
	S = iT
	bR = iU
	c3 = iW
	bS = iV
	goto cb
j:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = b2
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bZ
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = ag
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 20
	goto w
cc:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	aR = i3
	goto cd
ce:
	i5 = m.G0
	af = i5 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bR
	aS = af + 4
	ag = af
	goto cf
cg:
	c5 = 0
	m.StepsLeft = b - 1
	i7 = Fn4973(m, s, S, s, bS, 9, c5, S, aS)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		bZ = s
		b0 = S
		b1 = aS
		b2 = c5
		goto j
	}
	c6 = i7
	goto ch
ci:
	ja = *(*int32)(unsafe.Add(a, _consts[9]))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ja+172))))
	aT = base.B2i32(jb&1 == 0)
	goto cj
ck:
	c7 = jc
	goto cl
cm:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(aR == 1) != 0 {
		goto cp
	}
	bT = S
cq:
	jg = m.G1
	if jg == 0 {
		goto cr
	}
	bV = s
	bW = bT
	bX = aT
cs:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(aR == 2) != 0 {
		goto ct
	}
cu:
	goto cn
cp:
	m.StepsLeft = b - 1
	je = Fn4347(m, S)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	jf = m.G1
	if jf == c8 {
		bZ = s
		b0 = S
		b1 = aT
		b2 = c8
		goto j
	}
	bT = je
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bT
	bU = 2913
	if s == 0 {
		aU = s
		aV = bU
		goto k
	}
	if s&3 != 0 {
		aU = s
		aV = bU
		goto k
	}
	jh = *(*int32)(unsafe.Add(a, uint32(s)))
	if jh&8223 != 8194 {
		aU = s
		aV = bU
		goto k
	}
	ji = *(*int32)(unsafe.Add(a, uint32(s - -64)))
	aU = ji
	aV = 2929
k:
	bV = aU
	bW = aV
	bX = ag + 12
	goto cs
ct:
	bY = 1
	m.StepsLeft = b - 1
	jk = Fn4948(m, bV, bW, bY, bX, bY)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == bY {
		bZ = bV
		b0 = bW
		b1 = bX
		b2 = 2
		goto j
	}
	goto cu
co:
	m.G0 = ag + 16
	goto w
ao:
	b3 = q + 1
	jy = base.B2i32(v != b3)
	if v != b3 {
		q = b3
		cD = aQ
		cE = jy
		w = w + 4
		bv = D
		bw = E
		goto T
	}
	goto l
ap:
	m.StepsLeft = b
	return t
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bt, bu, bv, bw, bx, O, by, bz, bA, bB, i, P, c, aJ, bC int32
	var bD, bE, bF, bG, bH, bI, n, bJ, bK, aK, aL, r, bL, aM, bM, bN int32
	var bO, Q, bP, aN, bQ, bR, j, bS, aO, bT, am, bU, bV, aP, bW, s int32
	var bX, bY, bZ, b0, b1, b2, b3, t, b4, b5, b6, b7, b8, aQ, aR, e int32
	var g, R, b9, ca, cb, cc, cd, ce, cf, o, cg, ch, aS, p, u, ci int32
	var v, aT, aU, w, cj, aV, an, ck, aW, x, cl, cm, cn, co, cp, y int32
	var cq, cr, cs, ct, cu, d, aX, aY, ao, ap, cv, cw, cx, cy, cz, cA int32
	var cB, S, cC, aZ, T, U, cD, a0, cE, a1, cF, cG, f, cH, V, aq int32
	var W, X, cI, a2, a3, Y, Z, cJ, a4, cK, cL, a5, cM, a6, ar, cN int32
	var cO, a7, cP, a8, a9, as, at, cQ, cR, cS, cT, ba, l, cU, au, av int32
	var aw, ax, ay, cV, cW, cX, cY, cZ, c0, z, c1, c2, c3, c4, aa, c5 int32
	var c6, bb, c7, q, c8, ab, c9, A, da, db, dc, az, dd, de, bc, df int32
	var B, C, dg, dh, di, D, E, F, dj, dk, dl, dm, dn, do, G, dp int32
	var dq, dr, bd, ds, be, dt, bf, H, bg, I, bh, bi, bj, ac, ad, du int32
	var bk, bl, dv, dw, dx, dy, dz, ae, dA, dB, dC, dD, aA, aB, h, aC int32
	var dE, dF, dG, dH, dI, dJ, dK, af, dL, bm, dM, dN, dO, bn, dP, dQ int32
	var dR, dS, bo, dT, ag, dU, dV, dW, aD, aE, dX, dY, dZ, d0, d1, d2 int32
	var ah, d3, d4, d5, bp, d6, aF, d7, aG, bq, aH, d8, br, ai, aI, aj int32
	var d9, bs, ea, eb, ak, ec, J, K, L, N, ed, ee, ef, eg, eh, ei int32
	var al, ej, ek, el int32
	k = 0
	bt = m.G1
	if bt == 2 {
		goto p
	}
	i = l0
	P = l1
	c = l2
	aJ = k
q:
	bC = m.G1
	if bC == 2 {
		goto r
	}
	n = k
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	aL = k
	r = aJ
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	Q = P
w:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(n == aN) != 0 {
		goto x
	}
	j = Q
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	am = i
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	s = am
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
E:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	be = s
G:
	dt = m.G1
	if dt == 0 {
		goto H
	}
	ac = be
	ad = j
I:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	aF = c
K:
	d7 = m.G1
	if d7 == 0 {
		ak = aF
		goto f
	}
	aG = ac
	bq = ad
	aH = aF
L:
	d8 = m.G1
	br = 0
	if base.B2i32(d8 == br)&base.B2i32(br <= aG) != 0 {
		ak = aH
		goto f
	}
	ai = aG
	aI = bq
	aj = aH
i:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 4) != 0 {
		goto M
	}
N:
	eb = m.G1
	if eb == 0 {
		goto O
	}
	ak = aj
f:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i = by
	P = bz
	c = bA
	aJ = bB
	goto q
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = N
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(al))) = J
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = r
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	m.StepsLeft = b
	return 0
r:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	n = bI
	goto s
t:
	bK = m.G0
	aK = bK - 16
	m.G0 = aK
	aL = base.B2i32(i <= 0)
	r = aK
	goto u
v:
	if aL != 0 {
		aG = i
		bq = P
		aH = c
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i<<2+P-4)))
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	m.StepsLeft = b - 1
	bO = Fn4895(m, bN)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		ai = i
		aI = aM
		aj = c
		goto i
	}
	Q = aM
	goto w
x:
	m.StepsLeft = b - 1
	bQ = Fn1634(m, Q)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		J = i
		K = Q
		L = c
		N = 0
		goto b
	}
	j = bQ
	goto y
z:
	aO = i - 1
	if aO != 0 {
		ai = aO
		aI = j
		aj = c
		goto i
	}
	bT = base.B2i32(j == 2)
	if j == 2 {
		ak = c
		goto f
	}
	am = bT
	goto A
B:
	m.StepsLeft = b - 1
	bV = Fn4312(m, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bW = m.G1
	if bW == aP {
		J = am
		K = j
		L = c
		N = aP
		goto b
	}
	s = bV
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	goto E
F:
	bZ = m.G1
	if bZ == 2 {
		goto Q
	}
	aQ = k
	aR = k
	e = s
	g = j
	R = k
R:
	b9 = m.G1
	if b9 == 2 {
		goto S
	}
	o = k
T:
	cg = m.G1
	if cg == 0 {
		goto U
	}
	p = aQ
	u = aR
V:
	ci = m.G1
	if ci == 0 {
		goto W
	}
	aU = 0
	w = u
X:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	an = w
Z:
	ck = m.G1
	aW = 0
	if base.B2i32(ck == aW)|base.B2i32(o == aW) != 0 {
		goto aa
	}
ab:
	aa = an
j:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 1) != 0 {
		goto ac
	}
	q = aa
ad:
	c8 = m.G1
	if c8 != 0 {
		goto ae
	}
	ab = base.B2i32(R == 0)
af:
	c9 = m.G1
	if c9 == 0 {
		goto ag
	}
	A = ab
ah:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 2) != 0 {
		goto ai
	}
aj:
	dc = m.G1
	if dc == 0 {
		bc = A
		goto ak
	}
	az = A
al:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(o == 3) != 0 {
		goto am
	}
an:
	bc = az
ak:
	df = m.G1
	if df == 0 {
		goto ao
	}
	B = q
	C = bc
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(o == 4) != 0 {
		goto ap
	}
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ds = m.G1
	if ds == 1 {
		J = s
		K = j
		L = c
		N = 2
		goto b
	}
	be = bd
	goto G
Q:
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
	aQ = b8
	aR = b7
	e = b4
	g = b5
	R = b6
	goto R
c:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = F
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 20
	bd = 0
	goto k
S:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	o = cf
	goto T
U:
	ch = m.G0
	aS = ch - 16
	m.G0 = aS
	p = aS
	u = base.B2i32(e == 0)
	goto V
W:
	if u != 0 {
		B = u
		C = g
		goto d
	}
	if e&3 != 0 {
		B = u
		C = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = v & 31
	if aT == 27 {
		B = v
		C = g
		goto d
	}
	if v&2048 != 0 {
		B = v
		C = g
		goto d
	}
	aU = base.B2i32(aT != 5)
	w = v
	goto X
Y:
	if aU != 0 {
		aa = w
		goto j
	}
	aV = base.B2i32(w&49152 == 0)
	if w&49152 == 0 {
		aa = aV
		goto j
	}
	an = aV
	goto Z
aa:
	x = 0
	cl = m.G1
	if cl == 2 {
		goto as
	}
	d = e
	aX = x
	aY = x
	ao = x
	ap = x
at:
	cv = m.G1
	if cv == 2 {
		goto au
	}
	S = x
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	T = aX
	U = aY
ax:
	cD = m.G1
	if U != 0 {
		goto ay
	}
	a0 = 1
az:
	if a0 == 0 {
		l = T
		goto a
	}
	cE = m.G1
	a1 = 0
	if base.B2i32(cE == a1)|base.B2i32(S == a1) != 0 {
		goto aA
	}
aB:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
	V = T
	aq = U
	W = ao
	X = ap
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
	Y = V
	Z = aq
aF:
	cJ = m.G1
	if Z != 0 {
		goto aG
	}
	a4 = 1
aH:
	if a4 != 0 {
		goto aI
	}
	ar = Y
aJ:
	cN = m.G1
	if cN == 0 {
		goto aK
	}
	a8 = ar
	a9 = Z
aL:
	as = a8
	at = a9
aM:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(S == 2) != 0 {
		goto aN
	}
aO:
	cS = m.G1
	if cS == 0 {
		goto aP
	}
	ba = as
aQ:
	l = ba
a:
	cU = m.G1
	if cU == 0 {
		goto aR
	}
l:
	c4 = m.G1
	if c4 == 1 {
		D = an
		E = g
		F = 0
		goto c
	}
	goto ab
as:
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
	d = cq
	aX = cu
	aY = cr
	ao = ct
	ap = cs
	goto at
g:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ay
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aw
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	goto l
au:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	S = cB
	goto av
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aZ
	U = base.B2i32(aZ&1074321408 == 0)
	goto ax
ay:
	a0 = cD
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3983(m, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		au = T
		av = U
		aw = ao
		ax = ap
		ay = 0
		goto g
	}
	goto aB
aC:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&8192 == 0 {
		l = f
		goto a
	}
	if f&1073745920 == 0 {
		l = f
		goto a
	}
	if d == 0 {
		l = f
		goto a
	}
	if d&3 != 0 {
		l = f
		goto a
	}
	if f&31 == 27 {
		l = f
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = f
	aq = 1
	W = base.B2i32(uint32(f&532676608) < 12582912)
	X = cH
	goto aD
aE:
	if W != 0 {
		as = V
		at = aq
		goto aM
	}
	a2 = 127
	a3 = int32(uint32(V)>>22) & a2
	Y = a3
	Z = base.B2i32(a3 != a2)
	goto aF
aG:
	a4 = cJ
	goto aH
aI:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(S == 1) != 0 {
		goto aS
	}
	a6 = Y
aT:
	ar = a6
	goto aJ
aS:
	m.StepsLeft = b - 1
	cL = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cM = m.G1
	if cM == a5 {
		au = Y
		av = Z
		aw = W
		ax = X
		ay = a5
		goto g
	}
	a6 = cL
	goto aT
aK:
	m.StepsLeft = b - 1
	cO = Fn611(m, ar)
	a = m.M
	b = m.StepsLeft
	a7 = cO + 12
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cP
	goto aL
aN:
	m.StepsLeft = b - 1
	Fn3975(m, d, X, 0, at)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		au = as
		av = at
		aw = W
		ax = X
		ay = 2
		goto g
	}
	goto aO
aP:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = cT
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = l & -3145729
	goto l
ac:
	m.StepsLeft = b - 1
	c6 = Fn2845(m, g, 8, 16829482, 3297)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c7 = m.G1
	if c7 == bb {
		D = aa
		E = g
		F = bb
		goto c
	}
	q = c6
	goto ad
ae:
	ab = g
	goto af
ag:
	if ab != 0 {
		az = ab
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	A = p + 4
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1626(m, q, 1022, A)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		D = q
		E = A
		F = 2
		goto c
	}
	goto aj
am:
	m.StepsLeft = b - 1
	Fn1626(m, q, 1023, e)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		D = q
		E = az
		F = 3
		goto c
	}
	goto an
ao:
	m.G0 = p + 16
	bd = e
	goto k
ap:
	m.StepsLeft = b - 1
	Fn1119(m, e)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		D = B
		E = C
		F = 4
		goto c
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if c == 0 {
		goto m
	}
	if c&3 != 0 {
		goto m
	}
	H = c + 4
e:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if bg != 0 {
		goto aU
	}
aV:
	bj = 0
aW:
	ac = r + 12
	ad = bj
	goto I
m:
	switch c {
	case 0:
		H = 17863916
		goto e
	default:
	case 2:
		goto aX
	case 6:
		goto aY
	}
	if c&1 != 0 {
		goto aZ
	}
	bf = 17865128
a0:
	H = bf
	goto e
aY:
	H = 17863912
	goto e
aX:
	H = 17863908
	goto e
aZ:
	bf = 17863836
	goto a0
aU:
	I = bg
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(I&3 == 0)&base.B2i32(bh&8223 == 8194) != 0 {
		goto a2
	}
	if bh&31 != 28 {
		bj = I
		goto aW
	}
a2:
	bi = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if bi != 0 {
		I = bi
		goto a1
	}
	goto aV
J:
	bk = 1
	bl = 0
	dv = m.G1
	if dv == 2 {
		goto a3
	}
	aA = bk
	aB = ac
	h = ad
	aC = bk
a4:
	dE = m.G1
	if dE == 2 {
		goto a5
	}
	af = bl
a6:
	dL = m.G1
	if dL != 0 {
		goto a7
	}
	bm = base.B2i32(h == 0)
a8:
	dM = m.G1
	if dM == 0 {
		goto a9
	}
ba:
	dO = m.G1
	bn = 0
	if base.B2i32(dO == bn)|base.B2i32(af == bn) != 0 {
		goto bb
	}
bc:
	dQ = m.G1
	if dQ == 0 {
		goto bd
	}
be:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(af == 1) != 0 {
		goto bf
	}
	ag = h
bg:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(af == 2) != 0 {
		goto bh
	}
bi:
	dW = m.G1
	if dW == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d6 = m.G1
	if d6 == 1 {
		J = ac
		K = ad
		L = c
		N = 3
		goto b
	}
	aF = bp
	goto K
a3:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aA = dA
	aB = dB
	h = dC
	aC = dD
	goto a4
h:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aE
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aC
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bp = 0
	goto n
a5:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	af = dK
	goto a6
a7:
	bm = bl
	goto a8
a9:
	if bm != 0 {
		goto o
	}
	if h&3 != 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if dN&31 == 2 {
		goto be
	}
o:
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1019(m, h, 2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aD = h
		aE = 0
		goto h
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	dS = Fn2815(m, h)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dT = m.G1
	if dT == bo {
		aD = h
		aE = bo
		goto h
	}
	ag = dS
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1166(m, ag, aA, aB, aC)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aD = ag
		aE = 2
		goto h
	}
	goto bi
bj:
	bp = ag
	goto n
M:
	bs = 0
	m.StepsLeft = b - 1
	Fn4903(m, ai, bs, bs)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		J = ai
		K = aI
		L = aj
		N = 4
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = r + 16
	m.StepsLeft = b
	return ak
}
func Fn4331(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, dR, dS, dT, dU, dV, ag, dW, dX, dY, dZ, c, b7, b8, bm, d0 int32
	var d1, d2, d3, d4, d5, d6, e, d7, d8, b9, ah, d, d9, ca, cb, bn int32
	var ai, ea, cc, eb, ec, ed, ee, ef, eg, eh, x, ei, ej, ek, el, em int32
	var en, eo, cd, ep, ce, aj, eq, cf, cg, er, es, ch, et, eu, ev, ew int32
	var ex, ey, ci, ez, eA, eB, eC, eD, cj, eE, bo, eF, ak, eG, ck, eH int32
	var eI, eJ, eK, eL, al, eM, eN, eO, eP, y, am, an, cl, eQ, eR, eS int32
	var eT, eU, eV, eW, z, eX, eY, bp, A, eZ, cm, e0, e1, ao, e2, e3 int32
	var e4, cn, e5, bq, e6, e7, ap, aq, e8, co, e9, fa, br, fb, fc, fd int32
	var ar, as, at, fe, ff, fg, fh, fi, fj, au, fk, fl, fm, cp, fn, fo int32
	var cq, cr, fp, cs, av, f, fq, aw, fr, B, fs, ft, fu, fv, fw, C int32
	var fx, fy, fz, fA, fB, D, bs, ct, cu, cv, fC, fD, fE, fF, fG, fH int32
	var fI, cw, fJ, fK, cx, fL, bt, E, bu, fM, bv, fN, cy, fO, fP, fQ int32
	var cz, bw, cA, fR, cB, cC, cD, cE, cF, ax, fS, fT, fU, fV, fW, fX int32
	var fY, F, fZ, f0, f1, cG, f2, G, f3, ay, f4, cH, cI, f5, f6, f7 int32
	var f8, f9, az, ga, gb, gc, gd, aA, aB, aC, cJ, ge, gf, gg, gh, gi int32
	var gj, gk, aD, gl, gm, bx, H, gn, cK, gp, gq, by, gr, gs, aE, aF int32
	var gt, gu, cL, gv, bz, gw, gx, gy, bA, bB, bC, gz, gA, gB, gC, gD int32
	var gE, aG, gF, gG, gH, gI, gJ, n, cM, gK, aH, gL, I, gM, gN, gO int32
	var gP, gQ, J, gR, gS, gT, gU, gV, K, bD, cN, cO, cP, gW, gX, gY int32
	var gZ, g0, g1, g2, cQ, g3, g4, cR, g5, bE, L, bF, g6, bG, g7, cS int32
	var g8, g9, ha, cT, bH, cU, hb, cV, cW, cX, cY, cZ, aI, hc, hd, he int32
	var hf, hg, hh, hi, N, hj, hk, hl, c0, hm, q, hn, ho, c1, hp, hq int32
	var hr, hs, ht, c2, hu, hv, O, c3, hw, hx, hy, hz, hA, hB, hC, c4 int32
	var hD, hE, bI, hF, c5, hG, hH, c6, hI, hJ, hK, hL, hM, hN, hO, c7 int32
	var hP, hQ, hR, c8, hS, l, hT, c9, hU, hV, da, hW, hX, aJ, hY, aK int32
	var hZ, r, h0, h1, h2, h3, h4, s, h5, h6, h7, h8, h9, ia, bJ, db int32
	var dc, dd, de, df, ib, ic, id, ie, ig, ih, ii, dg, ij, dh, di, ik int32
	var il, P, dj, Q, R, im, in, dk, dl, io, ip, bK, dm, iq, bL, bM int32
	var bN, ir, is, dn, it, do, bO, bP, iu, dp, iv, iw, ix, iy, iz, iA int32
	var iB, iC, dq, iD, dr, iE, iF, iG, iH, iI, iJ, t, iK, iL, iM, iN int32
	var bQ, iO, S, iP, iQ, iR, iS, iT, T, iU, iV, iW, iX, iY, aL, ds int32
	var dt, du, dv, iZ, i0, i1, i2, i3, i4, i5, U, i6, i7, bR, i8, aM int32
	var aN, u, aO, i9, dw, ja, jb, bS, jc, bT, jd, k, je, jf, dx, jg int32
	var jh, o, aP, V, ji, dy, jj, jk, jl, W, jm, jn, jo, bU, jp, bV int32
	var jq, jr, js, dz, v, jt, aQ, aR, aS, aT, aU, ju, jv, jw, jx, jy int32
	var jz, X, jA, jB, jC, dA, jD, p, jE, jF, dB, bW, jG, dC, jH, w int32
	var jI, dD, jJ, jK, jL, bX, jM, aV, jN, dE, jO, jP, dF, aW, Y, aX int32
	var jQ, aY, bY, bZ, jR, aZ, jS, dG, jT, jU, jV, jW, jX, a0, jY, jZ int32
	var j0, j1, Z, a1, a2, dH, j2, j3, j4, j5, j6, j7, j8, aa, j9, ka int32
	var b0, ab, kb, dI, kc, kd, a3, ke, kf, kg, dJ, kh, b1, ki, kj, a4 int32
	var a5, kk, dK, kl, km, b2, kn, ko, kp, a6, a7, a8, kq, kr, ks, kt int32
	var ku, kv, a9, kw, kx, ky, kz, kA, ba, dL, b3, kB, kC, dM, kD, kE int32
	var kF, kG, kH, bb, kI, kJ, kK, kL, ac, bc, bd, dN, kM, kN, kO, kP int32
	var kQ, kR, kS, ad, kT, kU, b4, ae, kV, dO, kW, kX, be, kY, kZ, k0 int32
	var dP, k1, b5, k2, k3, bf, bg, k4, dQ, k5, k6, b6, k7, k8, k9, bh int32
	var bi, bj, la, lb, lc, ld, le, lf, bk, lg, lh, li, lj, lk, g, h int32
	var i, j, ll, lm, ln, lo, lp, lq, bl, lr, ls, lt int32
	_ = iv
	af = 0
	dR = m.G1
	if dR == 2 {
		goto v
	}
	c = l0
	b7 = af
	b8 = af
	bm = af
w:
	d0 = m.G1
	if d0 == 2 {
		goto x
	}
	e = af
y:
	d7 = m.G1
	if d7 == 0 {
		goto z
	}
	ah = b7
	d = b8
A:
	d9 = m.G1
	if d9 == 0 {
		goto B
	}
	bn = ah
	ai = bm
C:
	ea = m.G1
	cc = 0
	if base.B2i32(ea == cc)|base.B2i32(e == cc) != 0 {
		goto D
	}
	bo = bn
E:
	eF = m.G1
	if eF == 0 {
		goto F
	}
	ak = bo
G:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
I:
	fo = m.G1
	if fo == 0 {
		goto J
	}
	cq = ak
	cr = ai
K:
	fp = m.G1
	if fp == 0 {
		goto L
	}
	av = cq
	f = cr
M:
	fq = m.G1
	if fq == 0 {
		goto N
	}
	aw = av
O:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	G = aw
Q:
	f3 = m.G1
	if f3 == 0 {
		goto R
	}
	ay = c
S:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
U:
	gJ = m.G1
	if gJ == 0 {
		goto V
	}
	n = ay
	cM = G
W:
	gK = m.G1
	if gK != 0 {
		goto X
	}
	aH = int32(uint32(n) >> 4)
Y:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
	q = aH
aa:
	hn = m.G1
	if hn|q == 0 {
		ba = n
		dL = q
		b3 = f
		goto ab
	}
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	l = q
ad:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	da = n
af:
	hW = m.G1
	if hW == 0 {
		goto ag
	}
	aJ = da
ah:
	hY = m.G1
	if hY == 0 {
		goto ai
	}
	aK = aJ
aj:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
al:
	bQ = aK
am:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	p = bQ
ao:
	jE = m.G1
	if jE == 0 {
		goto ap
	}
	w = f
aq:
	jI = m.G1
	if w != 0 {
		goto ar
	}
	dD = 1
as:
	if dD != 0 {
		goto at
	}
	aV = l
au:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
	dF = aV
aw:
	aW = p
	Y = dF
	aX = w
h:
	jQ = m.G1
	if jQ == 0 {
		goto ax
	}
	aY = aW
	bY = Y
	bZ = aX
ay:
	jR = m.G1
	if jR == 0 {
		goto az
	}
	aZ = bY
aA:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	kA = m.G1
	if kA == 0 {
		goto aD
	}
	ba = aY
	dL = aZ
	b3 = bZ
ab:
	kB = m.G1
	if kB == 0 {
		goto aE
	}
aF:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(e == 12) != 0 {
		goto aG
	}
aH:
	lk = m.G1
	if lk == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	dX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c = dW
	b7 = dZ
	b8 = dX
	bm = dY
	goto w
a:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = j
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = g
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = i
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 16
	m.StepsLeft = b
	return 0
x:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	e = d6
	goto y
z:
	d8 = m.G0
	b9 = d8 + -64
	m.G0 = b9
	ah = base.B2i32(170 < uint32(c))
	d = b9
	goto A
B:
	if ah != 0 {
		cq = ah
		cr = bm
		goto K
	}
	ca = 146
	cb = base.B2i32(uint32((c+111)&255) < 2)
	if uint32((c+111)&255) < 2 {
		aW = c
		Y = ca
		aX = cb
		goto h
	}
	bn = ca
	ai = cb
	goto C
D:
	eb = m.G1
	if eb == 2 {
		goto aJ
	}
	x = c
aK:
	ei = m.G1
	if ei == 2 {
		goto aL
	}
	cd = 0
aM:
	ep = m.G1
	if ep == 0 {
		goto aN
	}
	aj = x
aO:
	eq = m.G1
	cf = 0
	if base.B2i32(eq == cf)|base.B2i32(cd == cf) != 0 {
		goto aP
	}
	ch = aj
aQ:
	et = m.G1
	if et == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eE = m.G1
	if eE == 1 {
		g = c
		h = bn
		i = ai
		j = 0
		goto a
	}
	bo = cj
	goto E
aJ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	x = eh
	goto aK
aS:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = cg
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + ci
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aj
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + ci
	cj = 0
	goto m
aL:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	cd = eo
	goto aM
aN:
	if 170 < uint32(x) {
		goto aT
	}
	ce = x
aU:
	aj = ce
	goto aO
aT:
	ce = int32(uint32(x) >> 4)
	goto aU
aP:
	cg = 0
	m.StepsLeft = b - 1
	er = Fn4333(m, aj, cg)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto aS
	}
	ch = er
	goto aQ
aR:
	cj = ch
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bo
	ak = d + 48
	goto G
H:
	ck = 0
	eH = m.G1
	if eH == 2 {
		goto aV
	}
	y = c
	am = 16788883
	an = ak
	cl = ck
aW:
	eQ = m.G1
	if eQ == 2 {
		goto aX
	}
	z = ck
aY:
	eX = m.G1
	if eX == 0 {
		goto aZ
	}
	A = cl
a0:
	eZ = m.G1
	cm = 0
	if base.B2i32(eZ == cm)|base.B2i32(z == cm) != 0 {
		goto a1
	}
	ao = am
a2:
	e2 = m.G1
	if e2 == 0 {
		goto a3
	}
a4:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(z == 1) != 0 {
		goto a5
	}
	bq = y
a6:
	e6 = m.G1
	if e6 == 0 {
		goto a7
	}
	ap = bq
	aq = ao
a8:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(z == 2) != 0 {
		goto a9
	}
	br = ap
ba:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(z == 3) != 0 {
		goto bb
	}
bc:
	fd = m.G1
	if fd == 0 {
		goto bd
	}
be:
	cp = 1
	fn = m.G1
	if fn == cp {
		g = c
		h = ak
		i = ai
		j = cp
		goto a
	}
	goto I
aV:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(al)))
	eN = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(al)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	y = eM
	am = eP
	an = eN
	cl = eO
	goto aW
c:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = at
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = A
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	goto be
aX:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	z = eW
	goto aY
aZ:
	eY = m.G0
	bp = eY - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = an
	A = bp
	goto a0
a1:
	m.StepsLeft = b - 1
	e0 = Fn3931(m, am, an)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		ar = y
		as = am
		at = 0
		goto c
	}
	ao = e0
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ao
	goto a4
a5:
	m.StepsLeft = b - 1
	e4 = Fn4347(m, y)
	a = m.M
	b = m.StepsLeft
	cn = 1
	e5 = m.G1
	if e5 == cn {
		ar = y
		as = ao
		at = cn
		goto c
	}
	bq = e4
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bq
	e7 = *(*int32)(unsafe.Add(a, _consts[68]))
	ap = A + 8
	aq = e7
	goto a8
a9:
	co = 2
	m.StepsLeft = b - 1
	e9 = Fn2836(m, co, ap, aq)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		ar = ap
		as = aq
		at = co
		goto c
	}
	br = e9
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1138(m, br)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		ar = br
		as = aq
		at = 3
		goto c
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = c & 14
	av = int32(1) << (uint(cs) % 32) & 21573
	f = cs
	goto M
N:
	if av != 0 {
		n = c
		cM = av
		goto W
	}
	if f != 8 {
		aw = int32(uint32(c) >> 4)
		goto O
	}
	aW = c
	Y = c
	aX = f
	goto h
P:
	B = 0
	fs = m.G1
	if fs == 2 {
		goto bf
	}
	D = aw
	bs = B
	ct = B
	cu = B
	cv = B
bg:
	fC = m.G1
	if fC == 2 {
		goto bh
	}
	cw = B
bi:
	fJ = m.G1
	if fJ == 0 {
		goto bj
	}
	bt = ct
	E = cu
	bu = cv
bk:
	fM = m.G1
	if fM == 0 {
		goto bl
	}
	bv = bt
bm:
	fN = m.G1
	cy = 0
	if base.B2i32(fN == cy)|base.B2i32(cw == cy) != 0 {
		goto bn
	}
n:
	fP = m.G1
	if fP == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f2 = m.G1
	if f2 == 1 {
		g = c
		h = aw
		i = f
		j = 2
		goto a
	}
	G = cG
	goto Q
bf:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 20
	fw = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	fy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = fx
	bs = fy
	ct = fz
	cu = fB
	cv = fA
	goto bg
bp:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = E
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	cG = 0
	goto o
bh:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cw = fI
	goto bi
bj:
	fK = m.G0
	cx = fK - 16
	m.G0 = cx
	fL = *(*int32)(unsafe.Add(a, _consts[15]))
	bt = fL
	E = cx
	bu = 0
	goto bk
bl:
	if bt != 0 {
		goto n
	}
	bv = E + 12
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5339(m, bv)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto bp
	}
	goto n
bo:
	fQ = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(fQ) <= uint32(D-1) {
		ax = bu
		goto i
	}
	cz = int32(uint32(D) >> 9)
	bw = *(*int32)(unsafe.Add(a, _consts[67]))
	cA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cA&8192 != 0 {
		goto bq
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	cB = fR
br:
	cC = 0
	if uint32(cB) <= uint32(cz) {
		ax = cC
		goto i
	}
	m.StepsLeft = b - 1
	cD = Fn193(m, bw, cz)
	a = m.M
	b = m.StepsLeft
	if cD == 2 {
		ax = cC
		goto i
	}
	m.StepsLeft = b - 1
	cE = Fn193(m, cD, bs|D<<1&1022)
	a = m.M
	b = m.StepsLeft
	if cE == 2 {
		goto bs
	}
	cF = cE
bt:
	ax = cF
i:
	fS = *(*int32)(unsafe.Add(a, _consts[15]))
	if fS == 0 {
		goto bu
	}
bv:
	m.G0 = E + 16
	cG = ax
	goto o
bq:
	cB = int32(uint32(cA)>>15) & 127
	goto br
bs:
	cF = 0
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5342(m, E+12)
	a = m.M
	b = m.StepsLeft
	goto bv
R:
	if G != 0 {
		aY = c
		bY = G
		bZ = f
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	ay = d + 16
	goto S
T:
	cH = 2
	cI = 0
	f5 = m.G1
	if f5 == cH {
		goto bw
	}
	aA = cH
	aB = 16788744
	aC = ay
	cJ = cI
bx:
	ge = m.G1
	if ge == 2 {
		goto by
	}
	aD = cI
bz:
	gl = m.G1
	if gl == 0 {
		goto bA
	}
	H = cJ
bB:
	gn = m.G1
	cK = 0
	if base.B2i32(gn == cK)|base.B2i32(aD == cK) != 0 {
		goto bC
	}
	by = aB
bD:
	gr = m.G1
	if gr == 0 {
		goto bE
	}
	aE = aA
	aF = by
bF:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aD == 1) != 0 {
		goto bG
	}
	bz = aE
bH:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(aD == 2) != 0 {
		goto bI
	}
bJ:
	gy = m.G1
	if gy == 0 {
		goto bK
	}
bL:
	gI = m.G1
	if gI == 1 {
		g = ay
		h = G
		i = f
		j = 3
		goto a
	}
	goto U
bw:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(az)))
	gb = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(az)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = ga
	aB = gd
	aC = gb
	cJ = gc
	goto bx
j:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bC
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bA
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = H
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 16
	goto bL
by:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	aD = gk
	goto bz
bA:
	gm = m.G0
	bx = gm - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aC
	H = bx
	goto bB
bC:
	m.StepsLeft = b - 1
	gp = Fn3931(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bA = aA
		bB = aB
		bC = 0
		goto j
	}
	by = gp
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aA
	gs = *(*int32)(unsafe.Add(a, _consts[68]))
	aE = H + 8
	aF = gs
	goto bF
bG:
	m.StepsLeft = b - 1
	gu = Fn2836(m, 2, aE, aF)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gv = m.G1
	if gv == cL {
		bA = aE
		bB = aF
		bC = cL
		goto j
	}
	bz = gu
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1138(m, bz)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		bA = bz
		bB = aF
		bC = 2
		goto j
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aH = cM
	goto Y
Z:
	I = 0
	gM = m.G1
	if gM == 2 {
		goto bM
	}
	K = aH
	bD = I
	cN = I
	cO = I
	cP = I
bN:
	gW = m.G1
	if gW == 2 {
		goto bO
	}
	cQ = I
bP:
	g3 = m.G1
	if g3 == 0 {
		goto bQ
	}
	bE = cN
	L = cO
	bF = cP
bR:
	g6 = m.G1
	if g6 == 0 {
		goto bS
	}
	bG = bE
bT:
	g7 = m.G1
	cS = 0
	if base.B2i32(g7 == cS)|base.B2i32(cQ == cS) != 0 {
		goto bU
	}
p:
	g9 = m.G1
	if g9 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		g = n
		h = aH
		i = f
		j = 4
		goto a
	}
	q = c0
	goto aa
bM:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 20
	gQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(J)))
	gS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = gR
	bD = gS
	cN = gT
	cO = gV
	cP = gU
	goto bN
bW:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 20
	c0 = 0
	goto q
bO:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cQ = g2
	goto bP
bQ:
	g4 = m.G0
	cR = g4 - 16
	m.G0 = cR
	g5 = *(*int32)(unsafe.Add(a, _consts[15]))
	bE = g5
	L = cR
	bF = 0
	goto bR
bS:
	if bE != 0 {
		goto p
	}
	bG = L + 12
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn5339(m, bG)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bW
	}
	goto p
bV:
	ha = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(ha) <= uint32(K-1) {
		aI = bF
		goto k
	}
	cT = int32(uint32(K) >> 9)
	bH = *(*int32)(unsafe.Add(a, _consts[67]))
	cU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if cU&8192 != 0 {
		goto bX
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	cV = hb
bY:
	cW = 0
	if uint32(cV) <= uint32(cT) {
		aI = cW
		goto k
	}
	m.StepsLeft = b - 1
	cX = Fn193(m, bH, cT)
	a = m.M
	b = m.StepsLeft
	if cX == 2 {
		aI = cW
		goto k
	}
	m.StepsLeft = b - 1
	cY = Fn193(m, cX, bD|K<<1&1022)
	a = m.M
	b = m.StepsLeft
	if cY == 2 {
		goto bZ
	}
	cZ = cY
b0:
	aI = cZ
k:
	hc = *(*int32)(unsafe.Add(a, _consts[15]))
	if hc == 0 {
		goto b1
	}
b2:
	m.G0 = L + 16
	c0 = aI
	goto q
bX:
	cV = int32(uint32(cU)>>15) & 127
	goto bY
bZ:
	cZ = 0
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn5342(m, L+12)
	a = m.M
	b = m.StepsLeft
	goto b2
ac:
	c1 = 0
	hp = m.G1
	if hp == 2 {
		goto b3
	}
	O = q
	c3 = c1
b4:
	hw = m.G1
	if hw == 2 {
		goto b5
	}
	c4 = c1
b6:
	hD = m.G1
	if hD == 0 {
		goto b7
	}
	bI = c3
b8:
	hF = m.G1
	c5 = 0
	if base.B2i32(hF == c5)|base.B2i32(c4 == c5) != 0 {
		goto b9
	}
	c6 = O
ca:
	hI = m.G1
	if hI == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hS = m.G1
	if hS == 1 {
		g = n
		h = q
		i = f
		j = 5
		goto a
	}
	l = c8
	goto ad
b3:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 8
	ht = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(c2)))
	hv = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	O = hu
	c3 = hv
	goto b4
cc:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = O
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bI
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	c8 = 0
	goto r
b5:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	c4 = hC
	goto b6
b7:
	m.StepsLeft = b - 1
	hE = Fn2806(m, O)
	a = m.M
	b = m.StepsLeft
	bI = hE
	goto b8
b9:
	m.StepsLeft = b - 1
	hG = Fn4012(m, bI, O)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cc
	}
	c6 = hG
	goto ca
cb:
	c8 = c6
	goto r
ae:
	c9 = 1
	m.StepsLeft = b - 1
	hU = Fn4020(m, l, 16887428, c9)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == c9 {
		g = n
		h = l
		i = f
		j = 6
		goto a
	}
	da = hU
	goto af
ag:
	hX = *(*int32)(unsafe.Add(a, _consts[15]))
	aJ = hX
	goto ah
ai:
	if aJ != 0 {
		bQ = aJ
		goto am
	}
	aK = d + 60
	goto aj
ak:
	r = 0
	h0 = m.G1
	if h0 == 2 {
		goto cd
	}
	bJ = aK
	db = r
	dc = r
	dd = r
	de = r
	df = r
ce:
	ib = m.G1
	if ib == 2 {
		goto cf
	}
	dg = r
cg:
	ij = m.G1
	if ij == 0 {
		goto ch
	}
	P = db
	dj = dc
	Q = de
	R = df
ci:
	im = m.G1
	if im == 0 {
		goto cj
	}
	bL = P
	bM = dj
	bN = R
ck:
	ir = m.G1
	if ir == 0 {
		goto cl
	}
	bO = bM
	bP = dd
cm:
	iu = m.G1
	dp = 0
	if base.B2i32(iu == dp)|base.B2i32(dg == dp) != 0 {
		goto cn
	}
co:
	ix = m.G1
	if ix == 0 {
		goto cp
	}
s:
	iB = m.G1
	if iB == 0 {
		goto cq
	}
d:
	iC = m.G1
	if iC == 0 {
		goto cr
	}
t:
	iN = m.G1
	if iN == 1 {
		g = aK
		h = l
		i = f
		j = 7
		goto a
	}
	goto al
cd:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 24
	h4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(s)))
	h6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ia = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bJ = h5
	db = h6
	dc = h7
	dd = ia
	de = h8
	df = h9
	goto ce
cs:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bP
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 24
	goto t
cf:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	dg = ii
	goto cg
ch:
	dh = *(*int32)(unsafe.Add(a, _consts[9]))
	di = dh + 32
	ik = *(*int32)(unsafe.Add(a, uint32(di)))
	il = *(*int32)(unsafe.Add(a, _consts[15]))
	P = il
	dj = di
	Q = dh
	R = ik
	goto ci
cj:
	if P == 0 {
		goto ct
	}
	if P != R {
		bK = P
		goto l
	}
	goto d
l:
	dm = Q + 45
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	bL = bK
	bM = base.B2i32(iq != 1)
	bN = dm
	goto ck
cu:
	dl = dk + 12
	io = *(*int32)(unsafe.Add(a, uint32(dl)))
	if R == io {
		goto d
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dl)))
	bK = ip
	goto l
ct:
	in = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = *(*int32)(unsafe.Add(a, uint32(in+28)))
	if dk != 0 {
		goto cu
	}
	if R != 0 {
		bK = 0
		goto l
	}
	goto d
cl:
	if bM != 0 {
		goto s
	}
	is = *(*int32)(unsafe.Add(a, _consts[0]))
	dn = is + 28
	it = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(it+24)))
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[18]))) = 0
	bO = do + 88
	bP = dn
	goto cm
cn:
	m.StepsLeft = b - 1
	iv = Fn5860(m, bO)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto cs
	}
	goto co
cp:
	iy = *(*int32)(unsafe.Add(a, uint32(bP)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy+24)))
	m.StepsLeft = b - 1
	Fn4418(m, iz+80)
	a = m.M
	b = m.StepsLeft
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if iA != 0 {
		goto cv
	}
	goto s
cq:
	*(*int32)(unsafe.Add(a, uint32(Q+32))) = bL
	goto d
cr:
	dq = Q + 36
	iD = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = iD + 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr
	goto t
an:
	S = 0
	iP = m.G1
	if iP == 2 {
		goto cw
	}
	aL = l
	ds = S
	dt = S
	du = S
	dv = S
cx:
	iZ = m.G1
	if iZ == 2 {
		goto cy
	}
	U = S
cz:
	i6 = m.G1
	if i6 == 0 {
		goto cA
	}
	aM = ds
	aN = dt
	u = du
	aO = dv
cB:
	i9 = m.G1
	dw = 0
	if base.B2i32(i9 == dw)|base.B2i32(U == dw) != 0 {
		goto cC
	}
	bS = aL
cD:
	jc = m.G1
	if jc != 0 {
		goto cE
	}
	bT = base.B2i32(bS == 0)
cF:
	jd = m.G1
	if jd == 0 {
		goto cG
	}
	o = bT
	aP = aM
	V = aN
cH:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(U == 1) != 0 {
		goto cI
	}
cJ:
	jk = m.G1
	if jk == 0 {
		goto cK
	}
	W = aP
cL:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(U == 2) != 0 {
		goto cM
	}
	bU = u
cN:
	jp = m.G1
	if jp != 0 {
		goto cO
	}
	bV = V & 14
cP:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(U == 3) != 0 {
		goto cQ
	}
	dz = W
cR:
	v = dz
b:
	jt = m.G1
	if jt == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jD = m.G1
	if jD == 1 {
		g = bQ
		h = l
		i = f
		j = 8
		goto a
	}
	p = dA
	goto ao
cw:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 20
	iT = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(T)))
	iV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aL = iU
	ds = iY
	dt = iV
	du = iX
	dv = iW
	goto cx
e:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = aU
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aT
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 20
	dA = 0
	goto u
cy:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	U = i5
	goto cz
cA:
	i7 = m.G0
	bR = i7 - 16
	m.G0 = bR
	i8 = *(*int32)(unsafe.Add(a, _consts[69]))
	aM = 0
	aN = i8
	u = bR + 12
	aO = bR
	goto cB
cC:
	m.StepsLeft = b - 1
	ja = Fn3944(m, aN, aL, u)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		aQ = aL
		aR = aM
		aS = aN
		aT = u
		aU = 0
		goto e
	}
	bS = ja
	goto cD
cE:
	bT = bS
	goto cF
cG:
	if bT != 0 {
		v = aM
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if k == 0 {
		v = k
		goto b
	}
	if k&3 != 0 {
		v = k
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(k)))
	if je&31 != 20 {
		v = k
		goto b
	}
	m.StepsLeft = b - 1
	jf = Fn1456(m, k)
	a = m.M
	b = m.StepsLeft
	if jf == 0 {
		v = k
		goto b
	}
	dx = k + 12
	jg = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	jh = *(*int32)(unsafe.Add(a, uint32(k+16)))
	o = jg
	aP = k
	V = jh
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4337(m, o, aP)
	a = m.M
	b = m.StepsLeft
	dy = 1
	jj = m.G1
	if jj == dy {
		aQ = o
		aR = aP
		aS = V
		aT = u
		aU = dy
		goto e
	}
	goto cJ
cK:
	jl = *(*int32)(unsafe.Add(a, _consts[70]))
	W = jl
	goto cL
cM:
	m.StepsLeft = b - 1
	jn = Fn606(m, o)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		aQ = o
		aR = W
		aS = V
		aT = u
		aU = 2
		goto e
	}
	bU = jn
	goto cN
cO:
	bV = V
	goto cP
cQ:
	m.StepsLeft = b - 1
	jr = Fn4338(m, W, o, bU, bV)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		aQ = o
		aR = W
		aS = bV
		aT = bU
		aU = 3
		goto e
	}
	dz = jr
	goto cR
cS:
	m.G0 = aO + 16
	dA = v
	goto u
ap:
	jF = *(*int32)(unsafe.Add(a, _consts[15]))
	if jF == 0 {
		goto cT
	}
cU:
	w = base.B2i32(p == 0)
	goto aq
cT:
	dB = *(*int32)(unsafe.Add(a, _consts[9]))
	bW = dB + 36
	jG = *(*int32)(unsafe.Add(a, uint32(bW)))
	dC = jG - 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = dC
	*(*int32)(unsafe.Add(a, uint32(d+60))) = dC
	jH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if jH == 0 {
		goto cV
	}
cW:
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(dB+32))) = 0
	goto cW
ar:
	dD = jI
	goto as
at:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(e == 9) != 0 {
		goto cX
	}
	bX = l
cY:
	jM = m.G1
	if jM == 0 {
		aW = p
		Y = bX
		aX = w
		goto h
	}
	aV = bX
	goto au
cX:
	m.StepsLeft = b - 1
	jK = Fn4335(m, p)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		g = p
		h = l
		i = w
		j = 9
		goto a
	}
	bX = jK
	goto cY
av:
	dE = 1
	m.StepsLeft = b - 1
	jO = Fn4336(m, aV, dE)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == dE {
		g = p
		h = aV
		i = w
		j = 10
		goto a
	}
	dF = jO
	goto aw
ax:
	m.G0 = d - -64
	m.StepsLeft = b
	return Y
az:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bY
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 4
	aZ = d + 32
	goto aA
aB:
	dG = 0
	jT = m.G1
	if jT == 2 {
		goto cZ
	}
	Z = aY
	a1 = 16788839
	a2 = aZ
	dH = dG
c0:
	j2 = m.G1
	if j2 == 2 {
		goto c1
	}
	aa = dG
c2:
	j9 = m.G1
	if j9 == 0 {
		goto c3
	}
	ab = dH
c4:
	kb = m.G1
	dI = 0
	if base.B2i32(kb == dI)|base.B2i32(aa == dI) != 0 {
		goto c5
	}
	a3 = a1
c6:
	ke = m.G1
	if ke == 0 {
		goto c7
	}
c8:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(aa == 1) != 0 {
		goto c9
	}
	b1 = Z
da:
	ki = m.G1
	if ki == 0 {
		goto db
	}
	a4 = b1
	a5 = a3
dc:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(aa == 2) != 0 {
		goto dd
	}
	b2 = a4
de:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(aa == 3) != 0 {
		goto df
	}
dg:
	kp = m.G1
	if kp == 0 {
		goto dh
	}
di:
	kz = m.G1
	if kz == 1 {
		g = aY
		h = aZ
		i = bZ
		j = 11
		goto a
	}
	goto aC
cZ:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 16
	jX = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(a0)))
	jZ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Z = jY
	a1 = j1
	a2 = jZ
	dH = j0
	goto c0
f:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = a8
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ab
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 16
	goto di
c1:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	aa = j8
	goto c2
c3:
	ka = m.G0
	b0 = ka - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = a2
	ab = b0
	goto c4
c5:
	m.StepsLeft = b - 1
	kc = Fn3931(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		a6 = Z
		a7 = a1
		a8 = 0
		goto f
	}
	a3 = kc
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a3
	goto c8
c9:
	m.StepsLeft = b - 1
	kg = Fn4347(m, Z)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	kh = m.G1
	if kh == dJ {
		a6 = Z
		a7 = a3
		a8 = dJ
		goto f
	}
	b1 = kg
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = b1
	kj = *(*int32)(unsafe.Add(a, _consts[68]))
	a4 = ab + 8
	a5 = kj
	goto dc
dd:
	dK = 2
	m.StepsLeft = b - 1
	kl = Fn2836(m, dK, a4, a5)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		a6 = a4
		a7 = a5
		a8 = dK
		goto f
	}
	b2 = kl
	goto de
df:
	m.StepsLeft = b - 1
	Fn1138(m, b2)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		a6 = b2
		a7 = a5
		a8 = 3
		goto f
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b3<<3 + 17208352
	goto aF
aG:
	dM = 0
	kD = m.G1
	if kD == 2 {
		goto dj
	}
	ac = ba
	bc = 16788797
	bd = d
	dN = dM
dk:
	kM = m.G1
	if kM == 2 {
		goto dl
	}
	ad = dM
dm:
	kT = m.G1
	if kT == 0 {
		goto dn
	}
	ae = dN
do:
	kV = m.G1
	dO = 0
	if base.B2i32(kV == dO)|base.B2i32(ad == dO) != 0 {
		goto dp
	}
	be = bc
dq:
	kY = m.G1
	if kY == 0 {
		goto dr
	}
ds:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(ad == 1) != 0 {
		goto dt
	}
	b5 = ac
du:
	k2 = m.G1
	if k2 == 0 {
		goto dv
	}
	bf = b5
	bg = be
dw:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(ad == 2) != 0 {
		goto dx
	}
	b6 = bf
dy:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(ad == 3) != 0 {
		goto dz
	}
dA:
	k9 = m.G1
	if k9 == 0 {
		goto dB
	}
dC:
	lj = m.G1
	if lj == 1 {
		g = ba
		h = dL
		i = b3
		j = 12
		goto a
	}
	goto aH
dj:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 16
	kH = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(bb)))
	kJ = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ac = kI
	bc = kL
	bd = kJ
	dN = kK
	goto dk
g:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = bj
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ae
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 16
	goto dC
dl:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	ad = kS
	goto dm
dn:
	kU = m.G0
	b4 = kU - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = bd
	ae = b4
	goto do
dp:
	m.StepsLeft = b - 1
	kW = Fn3931(m, bc, bd)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		bh = ac
		bi = bc
		bj = 0
		goto g
	}
	be = kW
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = be
	goto ds
dt:
	m.StepsLeft = b - 1
	k0 = Fn4347(m, ac)
	a = m.M
	b = m.StepsLeft
	dP = 1
	k1 = m.G1
	if k1 == dP {
		bh = ac
		bi = be
		bj = dP
		goto g
	}
	b5 = k0
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b5
	k3 = *(*int32)(unsafe.Add(a, _consts[68]))
	bf = ae + 8
	bg = k3
	goto dw
dx:
	dQ = 2
	m.StepsLeft = b - 1
	k5 = Fn2836(m, dQ, bf, bg)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		bh = bf
		bi = bg
		bj = dQ
		goto g
	}
	b6 = k5
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn1138(m, b6)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		bh = b6
		bi = bg
		bj = 3
		goto g
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a2, a3, a4, a5, a6, c, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, f, g, ao, I, J, K, ap, aq, ar, as, L, N, bj int32
	var bk, bl, bm, bn, bo, bp, i, bq, at, au, av, O, aw, br, A, P int32
	var Q, R, S, bs, B, C, ax, D, ay, T, bt, az, bu, bv, U, aA int32
	var bw, aB, V, bx, aC, aD, W, X, E, Y, by, aE, aF, bz, bA, aG int32
	var Z, aa, ab, ac, bB, j, h, k, l, ad, F, n, bC, bD, G, bE int32
	var aH, ae, bF, p, H, bG, aI, bH, bI, bJ, bK, aJ, bL, bM, af, bN int32
	var aK, ag, ah, bO, bP, bQ, aL, aM, aN, bR, aO, aP, aQ, aR, bS, aS int32
	var q, ai, o, bT, aT, bU, bV, aj, aU, bW, bX, ak, bY, aV, aW, aX int32
	var al, am, bZ, aY, b0, b1, an, b2, aZ, a0, r, b3, b4, b5, a1, b6 int32
	var b7, s, t, u, v, w, x, y, z, b8, b9, ca, cb, cc, cd, d int32
	var ce, cf, cg int32
	e = 0
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	f = l0
	g = l1
	ao = e
	I = e
	J = e
	K = e
	ap = e
	aq = e
	ar = e
	as = e
	L = e
	N = e
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	i = e
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	A = ao
	P = ap
	Q = aq
	R = ar
	S = as
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	W = A
	X = I
	E = J
	Y = K
l:
	by = m.G1
	aE = 0
	if base.B2i32(by == aE)|base.B2i32(i == aE) != 0 {
		goto m
	}
	aG = W
n:
	Z = aG
	aa = X
	ab = E
	ac = Y
c:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	j = aa
	h = ab
	k = L
	l = N
p:
	ad = g
	F = Z
	n = ac
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto q
	}
	G = ad
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	p = G
	H = F
t:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	aJ = p
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	ag = aJ
	ah = H
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	aL = ag
B:
	aM = aL
	aN = ah
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	q = aM
	ai = aN
	o = n
E:
	bT = m.G1
	if bT == 0 {
		goto F
	}
	al = q
	am = ai
G:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	an = al
I:
	b2 = m.G1
	if b2 != 0 {
		goto J
	}
	aZ = base.B2i32(an != 0)
K:
	a0 = an
	r = aZ
L:
	b3 = m.G1
	if b3 == 0 {
		goto M
	}
b:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 48
	a6 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = a7
	g = bi
	ao = a8
	I = a9
	J = ba
	K = bb
	ap = bc
	aq = bd
	ar = be
	as = bf
	L = bg
	N = bh
	goto f
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = z
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = y
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 48
	m.StepsLeft = b
	return
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = bp
	goto h
i:
	at = 1
	au = g & at
	av = au + at
	O = f + 52
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	br = av | aw&252
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(br)
	A = base.B2i32(7 < uint32(g))
	P = O
	Q = aw
	R = au
	S = av
	goto j
k:
	if A != 0 {
		Z = A
		aa = I
		ab = J
		ac = K
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f+24)))
	C = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ax = *(*int32)(unsafe.Add(a, uint32(C+72)))
	D = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = 0
	T = base.B2i32(D&8192 == ay)
	if T == ay {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	az = bt
Q:
	if az == 0 {
		goto R
	}
	aA = C + 52
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = bw & 191
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	V = B + 16
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bx | 2
	aC = V
	aD = aB
S:
	W = aC
	X = aD
	E = C
	Y = T
	goto l
P:
	az = int32(uint32(D)>>15) & 127
	goto Q
R:
	bu = *(*int32)(unsafe.Add(a, uint32(B+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(B+20)))
	U = bu & (bv ^ -1)
	if U != 0 {
		aC = U
		aD = D
		goto S
	}
	Z = U
	aa = D
	ab = C
	ac = T
	goto c
m:
	aF = 1
	m.StepsLeft = b - 1
	bz = Fn4380(m, E, aF)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == aF {
		s = g
		t = W
		u = X
		v = E
		w = Y
		x = L
		y = N
		z = 0
		goto a
	}
	aG = bz
	goto n
o:
	j = g & 4
	h = f + 12
	k = g & 2
	l = f + 24
	goto p
q:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if S != bD&3 {
		goto b
	}
	G = base.B2i32(R == 0)
	goto r
s:
	if G != 0 {
		ag = G
		ah = F
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = aH + 136
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bF + 1
	p = aH
	H = ae
	goto t
u:
	m.StepsLeft = b - 1
	Fn4390(m, p)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bH = m.G1
	if bH == aI {
		s = p
		t = H
		u = j
		v = h
		w = n
		x = k
		y = l
		z = aI
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	bJ = Fn5896(m, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		s = p
		t = H
		u = j
		v = h
		w = n
		x = k
		y = l
		z = 2
		goto a
	}
	aJ = bJ
	goto x
y:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bM + 136
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	aK = bN - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = aK
	aM = af
	aN = aK
	goto C
A:
	m.StepsLeft = b - 1
	bP = Fn5896(m, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		s = ag
		t = ah
		u = j
		v = h
		w = n
		x = k
		y = l
		z = 3
		goto a
	}
	aL = bP
	goto B
D:
	if j != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+72)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR&8192 != 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	aS = bS
U:
	q = aO
	ai = aS
	o = aP
	goto E
T:
	aS = int32(uint32(aR)>>15) & 127
	goto U
F:
	if ai == 0 {
		goto V
	}
	aU = o + 52
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bX = bW & 191
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bX)
	ak = q + 16
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = bY | 2
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV
	aW = ak
	aX = aV
W:
	al = aW
	am = aX
	goto G
V:
	aT = 0
	bU = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bV = *(*int32)(unsafe.Add(a, uint32(q+20)))
	aj = bU & (bV ^ -1)
	if aj != 0 {
		aW = aj
		aX = aT
		goto W
	}
	a0 = aj
	r = aT
	goto L
H:
	aY = 1
	m.StepsLeft = b - 1
	b0 = Fn4380(m, o, aY)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aY {
		s = al
		t = am
		u = j
		v = h
		w = o
		x = k
		y = l
		z = 4
		goto a
	}
	an = b0
	goto I
J:
	aZ = am
	goto K
M:
	if k != 0 {
		ad = a0
		F = r
		n = o
		goto d
	}
	b4 = base.B2i32(r == 0)
	if r == 0 {
		ad = b4
		F = r
		n = o
		goto d
	}
	goto b
N:
	a1 = f + 52
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	b7 = b6&252 | Q&3
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(b7)
	goto O
}
func Fn4425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ce, cf, cg, ch, ci, f, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var v, w, aV, aW, O, P, ar, Q, R, cs, ct, cu, cv, cw, cx, cy int32
	var g, cz, aX, C, c, cA, as, aY, cB, cC, at, aZ, a0, cD, a1, S int32
	var au, av, e, j, k, cE, a2, aw, cF, cG, cH, cI, cJ, D, cK, cL int32
	var cM, cN, cO, x, a3, a4, a5, a6, cP, cQ, cR, cS, cT, cU, cV, ax int32
	var cW, cX, a7, a8, a9, cY, ay, T, az, E, cZ, c0, c1, U, V, c2 int32
	var W, c3, ba, c4, bb, c5, bc, c6, aA, aB, c7, c8, c9, bd, be, aC int32
	var bf, da, bg, bh, db, bi, dc, dd, bj, bk, bl, de, df, dg, dh, di int32
	var dj, F, dk, dl, dm, dn, do, aD, aE, bm, dp, bn, bo, bp, bq, X int32
	var aF, aG, dq, dr, br, ds, y, dt, du, bs, aH, dv, dw, bt, bu, bv int32
	var z, aI, G, H, dx, Y, dy, dz, Z, dA, dB, dC, bw, dD, dE, bx int32
	var by, A, dF, bz, aJ, aK, bA, bB, bC, aL, dG, aM, dH, dI, dJ, aa int32
	var aN, dK, bD, dL, dM, dN, dO, dP, ab, dQ, dR, dS, dT, B, bE, bF int32
	var bG, dU, dV, dW, dX, dY, dZ, d0, aO, d1, d2, bH, bI, I, J, K int32
	var d3, d4, d5, d6, ac, L, d7, ad, d8, bJ, d9, bK, ea, aP, eb, ae int32
	var ec, aQ, ed, bL, bM, af, ag, ee, bN, ef, bO, bP, eg, bQ, eh, ei int32
	var bR, bS, bT, ej, ek, el, em, en, eo, ah, ep, eq, er, es, et, bU int32
	var aR, ai, aS, aj, eu, ev, ew, ex, ey, ez, bV, eA, eB, d, bW, eC int32
	var eD, aT, eE, eF, eG, eH, eI, eJ, eK, eL, bX, eM, bY, eN, aU, eO int32
	var bZ, eP, eQ, eR, eS, eT, eU, eV, b0, eW, eX, eY, b1, eZ, b2, e0 int32
	var e1, e2, b3, ak, al, am, an, ao, ap, aq, e3, e4, N, e5, b4, e6 int32
	var e7, e8, b5, e9, fa, b6, b7, b8, b9, ca, cb, cc, cd, fb, fc, fd int32
	var l, n, o, p, q, r, s, t, u, fe, ff, fg, fh, fi, fj, h int32
	var fk, fl, fm int32
	_ = e6
	i = 0
	ce = m.G1
	if ce == 2 {
		goto i
	}
	v = l0
	w = l1
	aV = i
	aW = i
	O = i
	P = i
	ar = i
	Q = i
	R = i
j:
	cs = m.G1
	if cs == 2 {
		goto k
	}
	g = i
l:
	cz = m.G1
	if cz == 0 {
		goto m
	}
	C = aV
	c = aW
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	S = C
	au = O
	av = P
	e = ar
	j = Q
	k = R
p:
	cE = m.G1
	a2 = 0
	if base.B2i32(cE == a2)|base.B2i32(g == a2) != 0 {
		goto q
	}
r:
	do = m.G1
	if do == 0 {
		goto s
	}
	X = S
	aF = au
	aG = av
t:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	y = aF
v:
	dt = m.G1
	if dt == 0 {
		goto w
	}
	bt = v
	bu = w
	bv = X
	z = aG
x:
	aI = bt
	G = bu
	H = bv
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx != 0 {
		goto z
	}
	Y = base.B2i32((G^-1)&aI == 0)
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	Z = Y
C:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	bw = Z
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	bx = H
G:
	by = bw
	A = bx
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	bC = by
	aL = G
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	aa = bC
	aN = A
L:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	et = m.G1
	if et == 0 {
		goto O
	}
	ai = aa
	aS = aL
	aj = aN
P:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	b2 = ai
R:
	e0 = m.G1
	if e0 == 0 {
		goto S
	}
	b3 = b2
	ak = aS
	al = aj
	am = y
	an = z
	ao = e
	ap = j
	aq = k
T:
	e3 = m.G1
	if e3 == 0 {
		goto U
	}
	N = b3
V:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	fa = m.G1
	if fa == 0 {
		goto aa
	}
	b6 = N
	b7 = ak
	b8 = al
	b9 = am
	ca = an
	cb = ao
	cc = ap
	cd = aq
ab:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	fd = m.G1
	if fd == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 36
	ci = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	co = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = cj
	w = cr
	aV = ck
	aW = cl
	O = cm
	P = cn
	ar = co
	Q = cp
	R = cq
	goto j
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = u
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 36
	m.StepsLeft = b
	return 0
k:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	g = cy
	goto l
m:
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	C = base.B2i32(aX == 0)
	c = aX
	goto n
o:
	if C != 0 {
		b3 = v
		ak = w
		al = C
		am = O
		an = P
		ao = ar
		ap = Q
		aq = R
		goto T
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if as == 0 {
		b6 = v
		b7 = w
		b8 = C
		b9 = O
		ca = P
		cb = as
		cc = Q
		cd = R
		goto ab
	}
	aY = c + 84
	cB = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(c+88)))
	at = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a0 = aZ + 140
	cD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if at != cD {
		goto af
	}
ag:
	a1 = c + 60
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	S = aZ
	au = a1
	av = at
	e = as
	j = cB
	k = cC
	goto p
af:
	*(*int32)(unsafe.Add(a, uint32(a0))) = at
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	goto ag
q:
	aw = 0
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	x = S
	a3 = 16864413
	a4 = aw
	a5 = aw
	a6 = 1526
ai:
	cP = m.G1
	if cP == 2 {
		goto aj
	}
	ax = aw
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	ay = a3
	T = a4
	az = a5
	E = a6
am:
	cZ = m.G1
	if cZ == 0 {
		goto an
	}
	U = ay
	V = T
ao:
	c2 = m.G1
	if c2 == 0 {
		goto ap
	}
	W = V
aq:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(ax == ba) != 0 {
		goto ar
	}
as:
	bb = W
at:
	c5 = m.G1
	if c5 == 0 {
		goto au
	}
	bd = U
	be = bb
av:
	aC = bd
	bf = be
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
	bg = aC
	bh = bf
ay:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(ax == 1) != 0 {
		goto az
	}
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
d:
	dn = m.G1
	if dn == 1 {
		l = v
		n = w
		o = S
		p = au
		q = av
		r = e
		s = j
		t = k
		u = 0
		goto a
	}
	goto r
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	x = cK
	a3 = cL
	a4 = cN
	a5 = cO
	a6 = cM
	goto ai
e:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bl
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = x
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = az
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	goto d
aj:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ax = cV
	goto ak
al:
	cX = m.G0
	a7 = cX - 16
	m.G0 = a7
	a8 = x + 132
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	cY = *(*int32)(unsafe.Add(a, uint32(x+128)))
	ay = a9
	T = base.B2i32(a9 != cY)
	az = a8
	E = a7
	goto am
an:
	if T != 0 {
		aC = ay
		bf = T
		goto aw
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[15]))
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	U = c1
	V = c0
	goto ao
ap:
	if V != 0 {
		bb = V
		goto at
	}
	W = E + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5339(m, W)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bj = U
		bk = W
		bl = 0
		goto e
	}
	goto as
au:
	bc = U + 16
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	aA = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = aA
	aB = x + 160
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c7 == 3 {
		bg = aB
		bh = aA
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	c8 = *(*int32)(unsafe.Add(a, _consts[15]))
	if c8 == 0 {
		goto aC
	}
aD:
	c9 = *(*int32)(unsafe.Add(a, uint32(x+132)))
	bd = c9
	be = aA
	goto av
aC:
	m.StepsLeft = b - 1
	Fn5342(m, E+12)
	a = m.M
	b = m.StepsLeft
	goto aD
ax:
	*(*int32)(unsafe.Add(a, uint32(az))) = aC - 1
	m.G0 = E + 16
	goto d
az:
	m.StepsLeft = b - 1
	Fn1035(m, 16846216, 0)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dc = m.G1
	if dc == bi {
		bj = bg
		bk = bh
		bl = bi
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aD = c + 52
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bm = base.B2i32(aE&3 != 1)
	if bm == 0 {
		goto aE
	}
	bp = aE
	bq = bm
aF:
	X = aD
	aF = bp
	aG = bq
	goto t
aE:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bn = dp & 3
	bo = bn | aE&252
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bo)
	bp = bo
	bq = bn
	goto aF
u:
	m.StepsLeft = b - 1
	dr = m.T0[v].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	br = 1
	ds = m.G1
	if ds == br {
		l = v
		n = w
		o = X
		p = aF
		q = aG
		r = e
		s = j
		t = k
		u = br
		goto a
	}
	y = dr
	goto v
w:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(e))) = du & 3
	bs = c + 24
	aH = *(*int32)(unsafe.Add(a, uint32(bs)))
	dv = *(*int32)(unsafe.Add(a, uint32(aH+20)))
	dw = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	bt = dw
	bu = dv
	bv = aH
	z = bs
	goto x
z:
	Y = aI
	goto A
B:
	if Y != 0 {
		by = Y
		A = H
		goto H
	}
	dz = *(*int32)(unsafe.Add(a, uint32(H+28)))
	Z = dz
	goto C
D:
	m.StepsLeft = b - 1
	dB = Fn4380(m, Z, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		l = Z
		n = G
		o = H
		p = y
		q = z
		r = e
		s = j
		t = k
		u = 2
		goto a
	}
	bw = dB
	goto E
F:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = dE
	goto G
I:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(A+68))))
	if bz == 0 {
		goto aG
	}
	bA = bz
	bB = G
aH:
	bC = bA
	aL = bB
	goto J
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(A+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if aJ&(aK^-1) != 0 {
		aI = aJ
		G = aK
		H = A
		goto y
	}
	bA = aJ
	bB = aK
	goto aH
K:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = k
	*(*int32)(unsafe.Add(a, uint32(c+84))) = j
	*(*int32)(unsafe.Add(a, uint32(c+60))) = e
	aM = c + 52
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dI = dH&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = dJ
	aN = aM
	goto L
M:
	bD = 0
	dL = m.G1
	if dL == 2 {
		goto aI
	}
	B = aa
	bE = bD
	bF = 16864413
	bG = 1504
aJ:
	dU = m.G1
	if dU == 2 {
		goto aK
	}
	aO = bD
aL:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	I = bE
	J = bF
	K = bG
aN:
	d3 = m.G1
	if d3 == 0 {
		goto aO
	}
	ac = I
	L = J
aP:
	d7 = m.G1
	if d7 == 0 {
		goto aQ
	}
	ad = ac
aR:
	d8 = m.G1
	bJ = 0
	if base.B2i32(d8 == bJ)|base.B2i32(aO == bJ) != 0 {
		goto aS
	}
aT:
	bK = ad
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	bL = bK
	bM = L
aW:
	af = bL
	ag = bM
b:
	ee = m.G1
	if ee == 0 {
		goto aX
	}
	bO = af
	bP = ag
aY:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aO == 1) != 0 {
		goto aZ
	}
a0:
	ei = m.G1
	if ei == 0 {
		goto a1
	}
f:
	es = m.G1
	if es == 1 {
		l = aa
		n = aL
		o = aN
		p = y
		q = z
		r = e
		s = j
		t = k
		u = 3
		goto a
	}
	goto N
aI:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	B = dQ
	bE = dT
	bF = dR
	bG = dS
	goto aJ
g:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bT
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bR
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	goto f
aK:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aO = d0
	goto aL
aM:
	d2 = m.G0
	bH = d2 - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(B+128)))
	I = base.B2i32(bI == 0)
	J = bI
	K = bH
	goto aN
aO:
	if I != 0 {
		af = I
		ag = J
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if d4+1 != J {
		af = I
		ag = J
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[9]))
	d6 = *(*int32)(unsafe.Add(a, _consts[15]))
	ac = d6
	L = d5
	goto aP
aQ:
	if ac != 0 {
		bK = ac
		goto aU
	}
	ad = K + 12
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5339(m, ad)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bR = ad
		bS = L
		bT = 0
		goto g
	}
	goto aT
aV:
	aP = B + 160
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eb == 3 {
		bO = aP
		bP = L
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 2
	ae = L + 16
	ec = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQ = ec + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ
	ed = *(*int32)(unsafe.Add(a, _consts[15]))
	if ed != 0 {
		af = aQ
		ag = ae
		goto b
	}
	m.StepsLeft = b - 1
	Fn5342(m, K+12)
	a = m.M
	b = m.StepsLeft
	bL = aQ
	bM = ae
	goto aW
aX:
	bN = B + 132
	ef = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ef + 1
	m.G0 = K + 16
	goto f
aZ:
	m.StepsLeft = b - 1
	Fn1035(m, 16846216, 0)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eh = m.G1
	if eh == bQ {
		bR = bO
		bS = bP
		bT = bQ
		goto g
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bU = c + 24
	aR = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[18]))) = 0
	ai = aR + 88
	aS = aR
	aj = bU
	goto P
Q:
	ev = m.G1
	if ev == 2 {
		goto a2
	}
	d = ai
	bW = 0
a3:
	eC = m.G0
	eD = m.G1
	if eD != 0 {
		goto a4
	}
	aT = eC
a5:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto a6
	}
	bX = 0
a7:
	if base.B2i32(eE == 0)|base.B2i32(bX == 0) != 0 {
		goto a8
	}
	bZ = d
a9:
	eP = m.G1
	if eP == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eZ = m.G1
	if eZ == 1 {
		l = ai
		n = aS
		o = aj
		p = y
		q = z
		r = e
		s = j
		t = k
		u = 4
		goto a
	}
	b2 = b1
	goto R
bb:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = d
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aT
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	b1 = 0
	goto h
a2:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(bV)))
	eB = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	d = eA
	bW = eB
	goto a3
a4:
	aT = bW
	goto a5
a6:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bX = eL
	goto a7
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	switch eM {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	case 3:
		goto be
	}
	m.StepsLeft = b - 1
	Fn5941(m, 16912567, 16864219, 108, 16825460)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eO = m.G1
	if eO == 1 {
		goto bb
	}
	bZ = aU
	goto a9
bc:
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
	aU = -1
	goto c
be:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	aU = eN
	goto c
bd:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = 2
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = bY
	aU = bY
	goto c
ba:
	m.G0 = aT
	b1 = bZ
	goto h
S:
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e2 = m.G0
	*(*int32)(unsafe.Add(a, uint32(e1+80))) = e2 - 4
	m.StepsLeft = b
	return y
U:
	e4 = *(*int32)(unsafe.Add(a, _consts[27]))
	N = e4
	goto V
W:
	b4 = 1
	m.StepsLeft = b - 1
	e6 = Fn6017(m, 16931538, 61, b4, N)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == b4 {
		l = N
		n = ak
		o = al
		p = am
		q = an
		r = ao
		s = ap
		t = aq
		u = 5
		goto a
	}
	goto X
Y:
	b5 = 1
	m.StepsLeft = b - 1
	Fn5942(m, b5)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == b5 {
		l = N
		n = ak
		o = al
		p = am
		q = an
		r = ao
		s = ap
		t = aq
		u = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn1035(m, 16896187, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		r = cb
		s = cc
		t = cd
		u = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cm, cn, co, cp, cq, e, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var p, c, a9, ba, S, av, bb, T, U, cA, cB, cC, cD, cE, cF, cG int32
	var q, cH, cI, bc, bd, cJ, cK, cL, cM, V, W, f, cN, X, cO, be int32
	var r, cP, cQ, cR, cS, cT, s, cU, cV, cW, cX, cY, cZ, aw, bf, bg int32
	var bh, bi, bj, c0, c1, c2, c3, c4, c5, c6, bk, c7, bl, bm, c8, c9 int32
	var w, bn, x, y, da, db, bo, bp, dc, dd, ax, bq, de, ay, az, aA int32
	var df, dg, br, dh, bs, aB, aC, di, bt, dj, dk, dl, dm, dn, do, dp int32
	var dq, bu, dr, bv, ds, dt, du, dv, dw, dx, t, dy, dz, dA, dB, bw int32
	var dC, aD, bx, Y, aE, n, dD, by, bz, z, bA, aF, aG, dE, dF, dG int32
	var g, h, Z, dH, aH, aI, bB, bC, bD, aJ, dI, dJ, dK, k, aa, aK int32
	var u, dL, dM, bE, dN, bF, dO, bG, dP, dQ, dR, bH, dS, ab, bI, dT int32
	var ac, aL, ad, dU, dV, aM, ae, af, ag, dW, bJ, bK, bL, bM, aN, aO int32
	var aP, dX, bN, dY, dZ, bO, d0, aQ, ah, A, d1, ai, d2, d3, d4, d5 int32
	var d6, aR, d7, d8, d9, bP, bQ, bR, ea, eb, ec, ed, ee, ef, eg, bS int32
	var eh, bT, bU, ei, ej, aj, aS, aT, ek, el, em, B, ak, en, bV, bW int32
	var eo, ep, aU, eq, bX, er, C, bY, aV, es, et, eu, bZ, b0, ev, ew int32
	var ex, ey, ez, eA, eB, aW, eC, eD, eE, b1, eF, aX, eG, b2, aY, al int32
	var eH, eI, aZ, eJ, a0, eK, eL, eM, eN, eO, am, eP, eQ, eR, eS, o int32
	var d, l, b3, eT, eU, eV, eW, eX, eY, eZ, D, e0, b4, b5, E, e1 int32
	var a1, F, e2, b6, b7, e3, e4, G, e5, e6, H, I, e7, b8, e8, b9 int32
	var e9, an, fa, ao, fb, ca, fc, fd, a2, fe, cb, cc, a3, cd, ff, ce int32
	var cf, cg, ch, fg, fh, a4, fi, fj, fk, ap, aq, ar, as, at, fl, fm int32
	var fn, fo, fp, fq, au, fr, fs, ft, a5, fu, v, fv, ci, fw, fx, a6 int32
	var a7, cj, fy, fz, ck, a8, fA, cl, fB, J, K, L, N, O, P, Q int32
	var R, fC, fD, fE, fF, fG, fH, i, fI, fJ, fK int32
	_ = dj
	j = 0
	cm = m.G1
	if cm == 2 {
		goto k
	}
	p = l0
	c = l1
	a9 = j
	ba = j
	S = j
	av = j
	bb = j
	T = j
	U = j
l:
	cA = m.G1
	if cA == 2 {
		goto m
	}
	q = j
n:
	cH = m.G1
	if cH == 0 {
		goto o
	}
	V = a9
	W = ba
	f = bb
p:
	cN = m.G1
	if cN == 0 {
		goto q
	}
	X = W
r:
	cO = m.G1
	be = 0
	if base.B2i32(cO == be)|base.B2i32(q == be) != 0 {
		goto s
	}
t:
	bw = X
u:
	dC = m.G1
	if dC == 0 {
		goto v
	}
	Y = V
	aE = bw
	n = av
w:
	dD = m.G1
	if Y != 0 {
		goto x
	}
	by = 1
y:
	if by != 0 {
		goto z
	}
	bL = Y
	bM = aE
	aN = S
	aO = T
	aP = U
A:
	dX = m.G1
	if dX == 0 {
		goto B
	}
	aQ = p
	ah = bL
	A = bM
C:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
	aX = aQ
E:
	eG = m.G1
	if eG == 0 {
		goto F
	}
	aY = aX
	al = ah
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	aZ = aY
I:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(q == 4) != 0 {
		goto J
	}
	v = al
K:
	fv = m.G1
	if fv == 0 {
		goto L
	}
M:
	cj = v
N:
	fy = m.G1
	if fy == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 36
	cq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = cr
	c = cz
	a9 = cs
	ba = ct
	S = cu
	av = cv
	bb = cw
	T = cx
	U = cy
	goto l
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = R
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = Q
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 36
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
	q = cG
	goto n
o:
	cI = m.G0
	bc = 16
	bd = cI - bc
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+bc)))
	V = cM
	W = cJ
	f = bd
	goto p
q:
	if W != 0 {
		bw = W
		goto u
	}
	X = f + 8
	goto r
s:
	r = 0
	cP = m.G1
	if cP == 2 {
		goto P
	}
	aw = X
	bf = r
	bg = r
	bh = r
	bi = r
	bj = r
Q:
	c0 = m.G1
	if c0 == 2 {
		goto R
	}
	bk = r
S:
	c7 = m.G1
	if c7 == 0 {
		goto T
	}
	w = bf
	bn = bg
	x = bi
	y = bj
U:
	da = m.G1
	if da == 0 {
		goto V
	}
	ay = w
	az = bn
	aA = y
W:
	df = m.G1
	if df == 0 {
		goto X
	}
	aB = az
	aC = bh
Y:
	di = m.G1
	bt = 0
	if base.B2i32(di == bt)|base.B2i32(bk == bt) != 0 {
		goto Z
	}
aa:
	dl = m.G1
	if dl == 0 {
		goto ab
	}
f:
	dp = m.G1
	if dp == 0 {
		goto ac
	}
b:
	dq = m.G1
	if dq == 0 {
		goto ad
	}
g:
	dB = m.G1
	if dB == 1 {
		J = p
		K = V
		L = X
		N = S
		O = av
		P = T
		Q = U
		R = 0
		goto a
	}
	goto t
P:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aw = cU
	bf = cV
	bg = cW
	bh = cZ
	bi = cX
	bj = cY
	goto Q
ae:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aC
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 24
	goto g
R:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bk = c6
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	bm = bl + 32
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c9 = *(*int32)(unsafe.Add(a, _consts[15]))
	w = c9
	bn = bm
	x = bl
	y = c8
	goto U
V:
	if w == 0 {
		goto af
	}
	if w != y {
		ax = w
		goto d
	}
	goto b
d:
	bq = x + 45
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	ay = ax
	az = base.B2i32(de != 1)
	aA = bq
	goto W
ag:
	bp = bo + 12
	dc = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == dc {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	ax = dd
	goto d
af:
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, uint32(db+28)))
	if bo != 0 {
		goto ag
	}
	if y != 0 {
		ax = 0
		goto d
	}
	goto b
X:
	if az != 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	br = dg + 28
	dh = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(dh+24)))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[18]))) = 0
	aB = bs + 88
	aC = br
	goto Y
Z:
	m.StepsLeft = b - 1
	dj = Fn5860(m, aB)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto ae
	}
	goto aa
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+24)))
	m.StepsLeft = b - 1
	Fn4418(m, dn+80)
	a = m.M
	b = m.StepsLeft
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if do != 0 {
		goto ah
	}
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(x+32))) = ay
	goto b
ad:
	bu = x + 36
	dr = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dr + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv
	goto g
v:
	aD = V + 160
	bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	Y = base.B2i32(bx == aD)
	aE = bx
	n = aD
	goto w
x:
	by = dD
	goto y
z:
	bz = Y
	z = aE
	bA = S
	aF = T
	aG = U
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto aj
	}
	g = bz
	h = z
	Z = bA
ak:
	dH = m.G1
	if dH == 0 {
		goto al
	}
	k = g
	aa = Z
	aK = aF
	u = aG
am:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 1) != 0 {
		goto an
	}
	bF = aa
ao:
	dO = m.G1
	if dO == 0 {
		goto ap
	}
	ac = k
	aL = bF
	ad = aK
aq:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
as:
	aM = ac
	ae = aL
	af = ad
	ag = u
h:
	dW = m.G1
	if dW == 0 {
		goto at
	}
	bK = aM
au:
	bL = bK
	bM = h
	aN = ae
	aO = af
	aP = ag
	goto A
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(z)))
	dG = *(*int32)(unsafe.Add(a, uint32(z+12)))
	g = z
	h = dF
	Z = base.B2i32(dG != p)
	goto ak
al:
	if Z != 0 {
		aM = g
		ae = Z
		af = aF
		ag = aG
		goto h
	}
	aH = 4
	aI = g + aH
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = h
	*(*int32)(unsafe.Add(a, uint32(h+aH))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	*(*int32)(unsafe.Add(a, uint32(aI))) = c
	bD = 16
	*(*int32)(unsafe.Add(a, uint32(g+bD))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(bC+aH))) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	dI = *(*int32)(unsafe.Add(a, uint32(aJ+72)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ+bD)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+200)))
	k = aJ
	aa = dK
	aK = aI
	u = dI
	goto am
an:
	m.StepsLeft = b - 1
	dM = Fn183(m, u, aa)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dN = m.G1
	if dN == bE {
		J = p
		K = k
		L = h
		N = aa
		O = n
		P = aK
		Q = u
		R = bE
		goto a
	}
	bF = dM
	goto ao
ap:
	bG = k + 52
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	dQ = dP & 191
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bH = dR + 16
	dS = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dS | 2
	ab = *(*int32)(unsafe.Add(a, uint32(k+84)))
	bI = base.B2i32(ab == 0)
	if ab == 0 {
		aM = k
		ae = bI
		af = ab
		ag = u
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(k+88)))
	ac = dT
	aL = bI
	ad = ab
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		J = p
		K = ac
		L = h
		N = aL
		O = n
		P = ad
		Q = u
		R = 2
		goto a
	}
	goto as
at:
	bJ = base.B2i32(h != n)
	if h != n {
		bz = bJ
		z = h
		bA = ae
		aF = af
		aG = ag
		goto ai
	}
	bK = bJ
	goto au
B:
	bN = 8
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(dZ+bN)))
	*(*int32)(unsafe.Add(a, uint32(c+bN))) = bO
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = bO
	ah = c + 12
	A = d0
	goto C
D:
	ai = 0
	d2 = m.G1
	if d2 == 2 {
		goto av
	}
	bP = ai
	bQ = ai
	bR = ai
aw:
	ea = m.G1
	if ea == 2 {
		goto ax
	}
	bS = ai
ay:
	eh = m.G1
	if eh == 0 {
		goto az
	}
	aj = bP
	aS = bQ
	aT = bR
aA:
	ek = m.G1
	if ek == 0 {
		goto aB
	}
	B = aj
	ak = aS
aC:
	en = m.G1
	bV = 0
	if base.B2i32(en == bV)|base.B2i32(bS == bV) != 0 {
		goto aD
	}
	aU = ak
aE:
	eq = m.G1
	if eq == 0 {
		goto aF
	}
	bZ = B
aG:
	b0 = bZ
aH:
	ev = m.G1
	if ev == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eF = m.G1
	if eF == 1 {
		J = aQ
		K = ah
		L = A
		N = aN
		O = n
		P = aO
		Q = aP
		R = 3
		goto a
	}
	aX = b1
	goto E
av:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bP = d7
	bQ = d9
	bR = d8
	goto aw
aJ:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bW
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = B
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	b1 = 0
	goto i
ax:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bS = eg
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = bT + 24
	ei = *(*int32)(unsafe.Add(a, uint32(bU)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+12)))
	aj = ej
	aS = bT
	aT = bU
	goto aA
aB:
	if aj != 0 {
		b0 = aj
		goto aH
	}
	el = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	em = *(*int32)(unsafe.Add(a, _consts[77]))
	B = el
	ak = em
	goto aC
aD:
	bW = 0
	m.StepsLeft = b - 1
	eo = Fn1445(m, ak, bW, 17109224)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aJ
	}
	aU = eo
	goto aE
aF:
	bX = 24
	er = *(*int32)(unsafe.Add(a, uint32(B+bX)))
	C = *(*int32)(unsafe.Add(a, uint32(er+bX)))
	*(*int32)(unsafe.Add(a, uint32(B+132))) = C
	*(*int32)(unsafe.Add(a, uint32(aU+16))) = C
	bY = 12
	*(*int32)(unsafe.Add(a, uint32(C+bY))) = aU
	aV = 0
	m.StepsLeft = b - 1
	Fn5857(m, C+12488, aV, aV, aV)
	a = m.M
	b = m.StepsLeft
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[78]))) = uint8(es)
	et = *(*int32)(unsafe.Add(a, uint32(aT)))
	eu = *(*int32)(unsafe.Add(a, uint32(et+bY)))
	bZ = eu
	goto aG
aI:
	b1 = b0
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX
	b2 = 2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b2
	aY = base.B2i32(c == A)
	al = b2
	goto G
H:
	if aY != 0 {
		cj = al
		goto N
	}
	eI = *(*int32)(unsafe.Add(a, _consts[79]))
	aZ = eI
	goto I
J:
	a0 = 0
	eK = m.G1
	if eK == 2 {
		goto aK
	}
	o = aZ
	d = 20
	l = 17208608
	b3 = a0
aL:
	eT = m.G1
	if eT == 2 {
		goto aM
	}
	D = a0
aN:
	e0 = m.G1
	if e0 == 0 {
		goto aO
	}
	b5 = a0
	E = b3
aP:
	e1 = m.G1
	if e1 == 0 {
		goto aQ
	}
	F = E
aR:
	e2 = m.G1
	b6 = 0
	if base.B2i32(e2 == b6)|base.B2i32(D == b6) != 0 {
		goto aS
	}
	G = l
aT:
	e5 = m.G1
	if e5 == 0 {
		goto aU
	}
	H = G
	I = F
j:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(D == 1) != 0 {
		goto aV
	}
	an = H
aW:
	fa = m.G1
	if fa != 0 {
		goto aX
	}
	ao = an + 16
aY:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(D == 2) != 0 {
		goto aZ
	}
	a2 = d
a0:
	fe = m.G1
	if fe == 0 {
		goto a1
	}
a2:
	cb = ao
	cc = a2
	a3 = an
	cd = I
a3:
	ff = m.G1
	if ff == 0 {
		goto a4
	}
	ce = cb
	cf = cc
	cg = a3
	ch = cd
a5:
	fg = m.G1
	if fg == 0 {
		goto a6
	}
	a4 = ce
a7:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(D == 3) != 0 {
		goto a8
	}
a9:
	fk = m.G1
	if fk == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fu = m.G1
	if fu == 1 {
		J = aZ
		K = al
		L = A
		N = aN
		O = n
		P = aO
		Q = aP
		R = 4
		goto a
	}
	v = a5
	goto K
aK:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(am)))
	eQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(am)+12))
	o = eP
	d = eQ
	l = eR
	b3 = eS
	goto aL
c:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = at
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ap
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	a5 = 0
	goto e
aM:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	D = eZ
	goto aN
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(l+32)))
	b5 = base.B2i32(b4&2 == 0)
	E = b4
	goto aP
aQ:
	if b5 != 0 {
		H = l
		I = E
		goto j
	}
	if E&1 == 0 {
		ce = o
		cf = d
		cg = l
		ch = E
		goto a5
	}
	a1 = d + 16
	if 320 < uint32(a1) {
		H = l
		I = a1
		goto j
	}
	F = a1
	goto aR
aS:
	b7 = 0
	m.StepsLeft = b - 1
	e3 = Fn1446(m, o, 2, b7, l, F)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		ap = o
		aq = d
		ar = l
		as = F
		at = b7
		goto c
	}
	G = e3
	goto aT
aU:
	e6 = base.B2i32(d == 0)
	if d == 0 {
		cb = e6
		cc = d
		a3 = G
		cd = F
		goto a3
	}
	base.MemoryFill(m, G+16, int32(0), d)
	a5 = G
	goto e
aV:
	b8 = 0
	m.StepsLeft = b - 1
	e8 = Fn1446(m, o, b8, b8, H, 20)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	e9 = m.G1
	if e9 == b9 {
		ap = o
		aq = d
		ar = H
		as = I
		at = b9
		goto c
	}
	an = e8
	goto aW
aX:
	ao = o
	goto aY
aZ:
	ca = 1
	m.StepsLeft = b - 1
	fc = Fn1441(m, ca, d)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == ca {
		ap = ao
		aq = d
		ar = an
		as = I
		at = 2
		goto c
	}
	a2 = fc
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2
	goto a2
a4:
	a5 = a3
	goto e
a6:
	fh = *(*int32)(unsafe.Add(a, _consts[11]))
	a4 = fh
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1016(m, a4, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		ap = a4
		aq = cf
		ar = cg
		as = ch
		at = 3
		goto c
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ci = v + 16
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if fw&2 == 0 {
		goto bb
	}
	a6 = ci
bc:
	a7 = a6 + 12
	*(*int32)(unsafe.Add(a, uint32(a6+16))) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = a7
	goto M
bb:
	fx = *(*int32)(unsafe.Add(a, uint32(ci)))
	a6 = fx
	goto bc
O:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = cj
	fz = *(*int32)(unsafe.Add(a, _consts[15]))
	if fz == 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return base.B2i32(c != A)
bd:
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	a8 = ck + 36
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	cl = fA - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cl
	*(*int32)(unsafe.Add(a, uint32(f+8))) = cl
	fB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fB == 0 {
		goto bf
	}
bg:
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(ck+32))) = 0
	goto bg
}
func Fn4718(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ca, cb, cc, cd, ce, x, cf, cg, ch, ci, cj, ck, N, B, al int32
	var o, p, n, cl, cm, cn, co, cp, cq, cr, e, cs, aS, ct, cu, c int32
	var cv, cw, C, aT, cx, aU, cy, cz, cA, cB, cC, aV, cD, cE, O, aW int32
	var cF, cG, cH, cI, cJ, cK, cL, aX, cM, cN, am, cO, aY, cP, cQ, aZ int32
	var cR, cS, cT, cU, cV, cW, cX, a0, cY, cZ, c0, a1, a2, c1, d, c2 int32
	var c3, t, c4, c5, c6, c7, c8, c9, da, db, a3, a4, an, ao, dc, ap int32
	var dd, de, df, dg, dh, aq, di, dj, dk, D, a5, a6, dl, dm, dn, do int32
	var dp, dq, dr, ar, ds, dt, du, P, as, dv, a7, dw, dx, r, dy, dz int32
	var dA, a8, dB, dC, a9, ba, at, bb, dD, bc, bd, be, bf, dE, dF, dG int32
	var dH, dI, dJ, au, dK, dL, dM, bg, dN, bh, s, q, dO, dP, dQ, bi int32
	var dR, dS, bj, E, F, dT, bk, dU, Q, dV, dW, dX, dY, dZ, R, d0 int32
	var d1, d2, d3, S, av, aw, ax, d4, d5, d6, d7, d8, d9, ea, ay, eb int32
	var ec, T, ed, bl, bm, ee, ef, G, eg, eh, ei, ej, az, aA, aB, ek int32
	var el, bn, em, bo, en, bp, bq, br, bs, bt, eo, ep, eq, er, es, et int32
	var U, eu, ev, ew, bu, ex, V, ey, bv, ez, bw, eA, bx, H, I, eB int32
	var by, eC, W, eD, eE, eF, eG, eH, X, eI, eJ, eK, eL, Y, aC, aD int32
	var aE, eM, eN, eO, eP, eQ, eR, eS, aF, eT, eU, Z, eV, bz, bA, eW int32
	var eX, J, eY, eZ, e0, e1, aG, aH, aI, e2, e3, bB, e4, bC, e5, bD int32
	var bE, bF, bG, bH, e6, e7, e8, e9, fa, fb, aa, fc, fd, fe, bI, ff int32
	var ab, fg, fh, bJ, fi, bK, bL, y, K, ac, fj, bM, fk, u, v, fl int32
	var aJ, fm, fn, fo, fp, fq, ad, fr, fs, ft, fu, ae, aK, bN, bO, fv int32
	var fw, fx, fy, fz, fA, fB, bP, fC, fD, fE, aL, aM, fF, bQ, fG, fH int32
	var bR, fI, fJ, fK, fL, fM, fN, fO, af, fP, fQ, fR, bS, fS, z, fT int32
	var fU, fV, fW, fX, fY, ag, L, fZ, aN, f0, f1, f2, f3, f4, ah, f5 int32
	var f6, f7, f8, ai, aO, bT, bU, f9, ga, gb, gc, gd, ge, gf, bV, gg int32
	var gh, gi, aP, aQ, gj, bW, gk, gl, bX, gm, gn, gp, gq, gr, gs, gt int32
	var aj, gu, gv, gw, bY, gx, ak, gy, gz, bZ, b0, b1, b2, b3, gA, b4 int32
	var b5, b6, b7, b8, b9, gB, gC, aR, gD, gE, gF, f, g, h, i, j int32
	var k, l, gG, gH, gI, gJ, gK, gL, A, gM, gN, gO int32
	w = 0
	ca = m.G1
	if ca == 2 {
		goto l
	}
	N = l0
	B = w
	al = w
	o = w
	p = w
	n = w
m:
	cl = m.G1
	if cl == 2 {
		goto n
	}
	e = w
o:
	cs = m.G1
	aS = 0
	if base.B2i32(cs == aS)|base.B2i32(e == aS) != 0 {
		goto p
	}
	c = al
q:
	cv = m.G1
	cw = m.G1
	if cw != 0 {
		goto r
	}
	C = base.B2i32(c == 0)
s:
	if C != 0 {
		goto t
	}
	aT = 1
u:
	if aT != 0 {
		goto v
	}
	b4 = C
	b5 = B
	b6 = c
	b7 = o
	b8 = p
	b9 = n
w:
	gB = m.G1
	if gB == 0 {
		goto x
	}
	aR = b4
y:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(e == 13) != 0 {
		goto z
	}
A:
	gF = m.G1
	if gF == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+4))
	N = cf
	B = ck
	al = cg
	o = ch
	p = ci
	n = cj
	goto m
a:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = l
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 24
	m.StepsLeft = b
	return 0
n:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	e = cr
	goto o
p:
	m.StepsLeft = b - 1
	ct = Fn1043(m, N, 17211280)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		f = N
		g = B
		h = al
		i = o
		j = p
		k = n
		l = 0
		goto a
	}
	c = ct
	goto q
r:
	C = N
	goto s
t:
	aT = cv
	goto u
v:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	d = C
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	t = B
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	ao = o
H:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	bh = t
J:
	s = ao
	q = bh
b:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	dS = m.G1
	if dS == 0 {
		goto O
	}
	E = q
	F = s
P:
	dT = m.G1
	if F != 0 {
		goto Q
	}
	bk = 1
R:
	if bk != 0 {
		goto S
	}
	bw = E
T:
	eA = m.G1
	if eA == 0 {
		goto U
	}
	H = bw
	I = F
V:
	eB = m.G1
	if I != 0 {
		goto W
	}
	by = 1
X:
	if by != 0 {
		goto Y
	}
	bJ = H
Z:
	fi = m.G1
	if fi == 0 {
		goto aa
	}
	y = bJ
	K = I
	ac = p
ab:
	fj = m.G1
	if fj == 0 {
		goto ac
	}
	u = ac
	v = n
ad:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
	z = K
af:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 10) != 0 {
		goto ag
	}
ah:
	fV = m.G1
	if fV == 0 {
		goto ai
	}
	ag = y
	L = c
aj:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 11) != 0 {
		goto ak
	}
	ak = ag
al:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 12) != 0 {
		goto am
	}
an:
	bZ = ak
	b0 = L
	b1 = z
	b2 = u
	b3 = v
ao:
	gA = m.G1
	if gA == 0 {
		goto ap
	}
	b4 = d
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	goto w
C:
	aU = 0
	cy = m.G1
	if cy == 2 {
		goto aq
	}
	O = 5
	aW = aU
ar:
	cF = m.G1
	if cF == 2 {
		goto as
	}
	aX = aU
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	am = aW
av:
	cO = m.G1
	aY = 0
	if base.B2i32(cO == aY)|base.B2i32(aX == aY) != 0 {
		goto aw
	}
	aZ = O
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		f = C
		g = B
		h = c
		i = o
		j = p
		k = n
		l = a2
		goto a
	}
	d = a1
	goto D
aq:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	O = cD
	aW = cE
	goto ar
az:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = am
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	a1 = 0
	goto c
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aX = cL
	goto at
au:
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	am = cN
	goto av
aw:
	m.StepsLeft = b - 1
	cP = Fn169(m, am, O)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto az
	}
	aZ = cP
	goto ax
ay:
	a1 = aZ
	goto c
E:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	t = c3
	goto F
G:
	switch t {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	default:
	}
	a3 = 1
	a4 = 0
	an = base.B2i32(t+1073741824 < a4)
	if an == a4 {
		s = an
		q = t<<(uint(a3)%32) | a3
		goto b
	}
	ao = an
	goto H
aF:
	db = *(*int32)(unsafe.Add(a, _consts[80]))
	s = o
	q = db
	goto b
aE:
	da = *(*int32)(unsafe.Add(a, _consts[81]))
	s = o
	q = da
	goto b
aD:
	c9 = *(*int32)(unsafe.Add(a, _consts[82]))
	s = o
	q = c9
	goto b
aC:
	c8 = *(*int32)(unsafe.Add(a, _consts[83]))
	s = o
	q = c8
	goto b
aB:
	c7 = *(*int32)(unsafe.Add(a, _consts[84]))
	s = o
	q = c7
	goto b
aG:
	c6 = *(*int32)(unsafe.Add(a, _consts[85]))
	s = o
	q = c6
	goto b
aA:
	c5 = *(*int32)(unsafe.Add(a, _consts[86]))
	s = o
	q = c5
	goto b
I:
	ap = 0
	dd = m.G1
	if dd == 2 {
		goto aH
	}
	D = t
	a5 = ap
	a6 = ap
aI:
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	ar = ap
aK:
	ds = m.G1
	if ds == 0 {
		goto aL
	}
	P = a5
	as = a6
aM:
	dv = m.G1
	a7 = 0
	if base.B2i32(dv == a7)|base.B2i32(ar == a7) != 0 {
		goto aN
	}
	r = P
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
aQ:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ar == 1) != 0 {
		goto aR
	}
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		f = d
		g = t
		h = c
		i = ao
		j = p
		k = n
		l = 2
		goto a
	}
	bh = bg
	goto J
aH:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(aq)))
	dj = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	D = di
	a5 = dk
	a6 = dj
	goto aI
e:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bf
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = D
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	bg = 0
	goto d
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ar = dr
	goto aK
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	P = du
	as = dt
	goto aM
aN:
	m.StepsLeft = b - 1
	dw = Fn1440(m, P, as, 10, 20)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		be = P
		bf = 0
		goto e
	}
	r = dw
	goto aO
aP:
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = dz&-253953 | 57344
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4765(m, r)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dB = m.G1
	if dB == a8 {
		be = r
		bf = a8
		goto e
	}
	goto aS
aT:
	a9 = D >> 31
	ba = a9 ^ D - a9
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if at&16384 != 0 {
		goto aU
	}
	dD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ba
	bc = at
	bd = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bd
	if D < 0 {
		goto aW
	}
aX:
	bg = r
	goto d
aU:
	bb = at&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	bc = bb
	bd = ba
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(r))) = bc & -8193
	goto aX
K:
	m.StepsLeft = b - 1
	Fn181(m, d, 0, q)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = d
		g = q
		h = c
		i = s
		j = p
		k = n
		l = 3
		goto a
	}
	goto L
M:
	bi = 4
	m.StepsLeft = b - 1
	Fn181(m, d, bi, 2)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		f = d
		g = q
		h = c
		i = s
		j = p
		k = n
		l = bi
		goto a
	}
	goto N
O:
	bj = *(*int32)(unsafe.Add(a, uint32(c+76)))
	E = bj
	F = base.B2i32(bj == 0)
	goto P
Q:
	bk = dT
	goto R
S:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 5) != 0 {
		goto aY
	}
	V = E
aZ:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 6) != 0 {
		goto a0
	}
a1:
	bw = V
	goto T
aY:
	Q = 0
	dV = m.G1
	if dV == 2 {
		goto a2
	}
	S = E
	av = Q
	aw = Q
	ax = Q
a3:
	d4 = m.G1
	if d4 == 2 {
		goto a4
	}
	ay = Q
a5:
	eb = m.G1
	if eb == 0 {
		goto a6
	}
	T = S
a7:
	ed = m.G1
	bl = 0
	if base.B2i32(ed == bl)|base.B2i32(ay == bl) != 0 {
		goto a8
	}
a9:
	ef = m.G1
	if ef == 0 {
		goto ba
	}
	G = T
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
	az = av
	aA = aw
	aB = ax
bd:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(ay == 1) != 0 {
		goto be
	}
	bo = G
bf:
	en = m.G1
	if en == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ex = m.G1
	if ex == 1 {
		f = d
		g = E
		h = c
		i = F
		j = p
		k = n
		l = 5
		goto a
	}
	V = bu
	goto aZ
a2:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = d0
	av = d3
	aw = d1
	ax = d2
	goto a3
g:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bt
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bq
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	bu = 0
	goto f
a4:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ay = ea
	goto a5
a6:
	if S != 0 {
		G = S
		goto bb
	}
	ec = *(*int32)(unsafe.Add(a, _consts[12]))
	T = ec
	goto a7
a8:
	bm = 0
	m.StepsLeft = b - 1
	Fn1016(m, T, 16820794, bm)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bp = T
		bq = av
		br = aw
		bs = ax
		bt = bm
		goto g
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eh = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	ei = Fn6046(m, G)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, _consts[16]))
	az = ei
	aA = ej
	aB = eh
	goto bd
be:
	m.StepsLeft = b - 1
	el = Fn3998(m, aB, G, az, aA)
	a = m.M
	b = m.StepsLeft
	bn = 1
	em = m.G1
	if em == bn {
		bp = G
		bq = az
		br = aA
		bs = aB
		bt = bn
		goto g
	}
	bo = el
	goto bf
bg:
	bu = bo
	goto f
a0:
	bv = 1
	m.StepsLeft = b - 1
	Fn181(m, d, bv, V)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bv {
		f = d
		g = V
		h = c
		i = F
		j = p
		k = n
		l = 6
		goto a
	}
	goto a1
U:
	bx = *(*int32)(unsafe.Add(a, uint32(c+80)))
	H = bx
	I = base.B2i32(bx == 0)
	goto V
W:
	by = eB
	goto X
Y:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto bh
	}
	ab = H
bi:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 8) != 0 {
		goto bj
	}
bk:
	bJ = ab
	goto Z
bh:
	W = 0
	eD = m.G1
	if eD == 2 {
		goto bl
	}
	Y = H
	aC = W
	aD = W
	aE = W
bm:
	eM = m.G1
	if eM == 2 {
		goto bn
	}
	aF = W
bo:
	eT = m.G1
	if eT == 0 {
		goto bp
	}
	Z = Y
bq:
	eV = m.G1
	bz = 0
	if base.B2i32(eV == bz)|base.B2i32(aF == bz) != 0 {
		goto br
	}
bs:
	eX = m.G1
	if eX == 0 {
		goto bt
	}
	J = Z
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	aG = aC
	aH = aD
	aI = aE
bw:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aF == 1) != 0 {
		goto bx
	}
	bC = J
by:
	e5 = m.G1
	if e5 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ff = m.G1
	if ff == 1 {
		f = d
		g = H
		h = c
		i = I
		j = p
		k = n
		l = 7
		goto a
	}
	ab = bI
	goto bi
bl:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	eJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = eI
	aC = eL
	aD = eJ
	aE = eK
	goto bm
i:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bH
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bE
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	bI = 0
	goto h
bn:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aF = eS
	goto bo
bp:
	if Y != 0 {
		J = Y
		goto bu
	}
	eU = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = eU
	goto bq
br:
	bA = 0
	m.StepsLeft = b - 1
	Fn1016(m, Z, 16820794, bA)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bD = Z
		bE = aC
		bF = aD
		bG = aE
		bH = bA
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	eZ = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	e0 = Fn6046(m, J)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, _consts[16]))
	aG = e0
	aH = e1
	aI = eZ
	goto bw
bx:
	m.StepsLeft = b - 1
	e3 = Fn3998(m, aI, J, aG, aH)
	a = m.M
	b = m.StepsLeft
	bB = 1
	e4 = m.G1
	if e4 == bB {
		bD = J
		bE = aG
		bF = aH
		bG = aI
		bH = bB
		goto i
	}
	bC = e3
	goto by
bz:
	bI = bC
	goto h
bj:
	m.StepsLeft = b - 1
	Fn181(m, d, 2, ab)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = d
		g = ab
		h = c
		i = I
		j = p
		k = n
		l = 8
		goto a
	}
	goto bk
aa:
	bK = c + 84
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	y = bK
	K = bL
	ac = base.B2i32(bL == 0)
	goto ab
ac:
	if ac != 0 {
		bZ = y
		b0 = c
		b1 = K
		b2 = ac
		b3 = n
		goto ao
	}
	bM = c + 88
	fk = *(*int32)(unsafe.Add(a, uint32(bM)))
	u = bM
	v = fk
	goto ad
ae:
	aJ = 0
	fm = m.G1
	if fm == 2 {
		goto bA
	}
	ae = K
	aK = v
	bN = aJ
	bO = aJ
bB:
	fv = m.G1
	if fv == 2 {
		goto bC
	}
	bP = aJ
bD:
	fC = m.G1
	if fC == 0 {
		goto bE
	}
	aL = bN
	aM = bO
bF:
	fF = m.G1
	bQ = 0
	if base.B2i32(fF == bQ)|base.B2i32(bP == bQ) != 0 {
		goto bG
	}
	bR = ae
bH:
	fI = m.G1
	if fI == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fS = m.G1
	if fS == 1 {
		f = d
		g = y
		h = c
		i = K
		j = u
		k = v
		l = 9
		goto a
	}
	z = bS
	goto af
bA:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	fs = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fr
	aK = fs
	bN = fu
	bO = ft
	goto bB
bJ:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aL
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 16
	bS = 0
	goto j
bC:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	bP = fB
	goto bD
bE:
	fD = *(*int32)(unsafe.Add(a, _consts[16]))
	fE = *(*int32)(unsafe.Add(a, _consts[56]))
	aL = fE
	aM = fD
	goto bF
bG:
	m.StepsLeft = b - 1
	fG = Fn3998(m, aL, ae, aK, aM)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bJ
	}
	bR = fG
	goto bH
bI:
	bS = bR
	goto j
ag:
	m.StepsLeft = b - 1
	Fn181(m, d, 3, z)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		f = d
		g = y
		h = c
		i = z
		j = u
		k = v
		l = 10
		goto a
	}
	goto ah
ai:
	fW = *(*int32)(unsafe.Add(a, uint32(c+92)))
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	fY = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = fX + fY
	L = fW
	goto aj
ak:
	aN = 0
	f0 = m.G1
	if f0 == 2 {
		goto bK
	}
	ai = ag
	aO = L
	bT = aN
	bU = aN
bL:
	f9 = m.G1
	if f9 == 2 {
		goto bM
	}
	bV = aN
bN:
	gg = m.G1
	if gg == 0 {
		goto bO
	}
	aP = bT
	aQ = bU
bP:
	gj = m.G1
	bW = 0
	if base.B2i32(gj == bW)|base.B2i32(bV == bW) != 0 {
		goto bQ
	}
	bX = ai
bR:
	gm = m.G1
	if gm == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gx = m.G1
	if gx == 1 {
		f = d
		g = ag
		h = L
		i = z
		j = u
		k = v
		l = 11
		goto a
	}
	ak = bY
	goto al
bK:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 16
	f4 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = f5
	aO = f6
	bT = f8
	bU = f7
	goto bL
bT:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 16
	bY = 0
	goto k
bM:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bV = gf
	goto bN
bO:
	gh = *(*int32)(unsafe.Add(a, _consts[16]))
	gi = *(*int32)(unsafe.Add(a, _consts[56]))
	aP = gi
	aQ = gh
	goto bP
bQ:
	m.StepsLeft = b - 1
	gk = Fn3998(m, aP, ai, aO, aQ)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bT
	}
	bX = gk
	goto bR
bS:
	bY = bX
	goto k
am:
	m.StepsLeft = b - 1
	Fn181(m, d, 4, ak)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		f = d
		g = ak
		h = L
		i = z
		j = u
		k = v
		l = 12
		goto a
	}
	goto an
ap:
	m.StepsLeft = b
	return d
x:
	gC = *(*int32)(unsafe.Add(a, _consts[11]))
	aR = gC
	goto y
z:
	m.StepsLeft = b - 1
	Fn1016(m, aR, 16808850, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		f = aR
		g = b5
		h = b6
		i = b7
		j = b8
		k = b9
		l = 13
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4979(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aD, aE, aF, aG, aH, t, aI, aJ, aK, aL, c, X, n, Y, aM int32
	var aN, aO, aP, aQ, aR, aS, d, aT, Z, aU, e, k, aV, aa, u, p int32
	var aW, B, C, aX, ab, aY, v, aZ, D, ac, w, E, a0, ad, a1, a2 int32
	var F, G, ae, a3, H, af, x, I, a4, a5, a6, l, ag, ah, a7, ai int32
	var y, q, a8, J, K, a9, ba, L, bb, aj, r, o, bc, bd, be, bf int32
	var ak, bg, N, bh, O, bi, bj, bk, bl, bm, al, bn, bo, f, am, bp int32
	var bq, br, bs, bt, bu, bv, an, bw, bx, ao, by, ap, P, bz, bA, aq int32
	var bB, ar, bC, bD, as, bE, bF, at, bG, bH, bI, bJ, au, av, bK, aw int32
	var ax, bL, ay, az, bM, bN, bO, bP, bQ, bR, bS, bT, aA, bU, bV, bW int32
	var bX, bY, Q, R, S, bZ, T, z, b0, b1, b2, U, aB, aC, b3, V int32
	var W, b4, b5, g, h, i, j, b6, b7, b8, b9, ca, cb, A, cc, cd int32
	var ce int32
	s = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	c = l0
	X = s
	n = s
	Y = s
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	d = s
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	e = X
	k = Y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	u = n
	p = k
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	C = u
p:
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(d == ab) != 0 {
		goto q
	}
r:
	v = C
e:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	w = e
	E = p
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
v:
	a2 = m.G1
	if a2 == 0 {
		goto w
	}
	F = w
	G = v
	ae = E
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	x = F
	I = ae
z:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	l = x
	ag = G
	ah = I
D:
	a7 = m.G1
	if a7 == 0 {
		goto E
	}
	y = ag
	q = ah
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	K = y
H:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	L = K
f:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	r = L
	o = q
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
d:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	N = l
Q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
S:
	bY = m.G1
	if bY == 0 {
		goto T
	}
	Q = N
	R = r
	S = o
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	z = Q
W:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	U = z
	aB = R
	aC = S
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	W = U
ac:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
a:
	m.StepsLeft = b
	return
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c = aI
	X = aJ
	n = aL
	Y = aK
	goto h
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = j
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	m.StepsLeft = b
	return
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d = aS
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	e = Z
	k = aU & 15
	goto l
m:
	switch k {
	case 0:
	default:
		goto a
	case 2, 3:
		F = e
		G = n
		ae = k
		goto x
	case 4:
		l = e
		ag = n
		ah = k
		goto D
	case 6:
		U = e
		aB = n
		aC = k
		goto aa
	case 11:
		Q = e
		R = n
		S = k
		goto U
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+8)))
	u = base.B2i32(aa == 0)
	p = aa
	goto n
o:
	if u != 0 {
		v = u
		goto e
	}
	B = p & 3
	if B != 0 {
		v = B
		goto e
	}
	C = B
	goto p
q:
	m.StepsLeft = b - 1
	Fn1499(m, c, p)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		g = e
		h = C
		i = p
		j = 0
		goto b
	}
	goto r
s:
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if D == 0 {
		goto a
	}
	ac = D & 3
	if ac != 0 {
		goto a
	}
	w = D
	E = ac
	goto t
u:
	m.StepsLeft = b - 1
	Fn1499(m, c, w)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a1 = m.G1
	if a1 == ad {
		g = w
		h = v
		i = E
		j = ad
		goto b
	}
	goto v
w:
	m.StepsLeft = b
	return
y:
	H = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if H == 0 {
		goto a
	}
	af = H & 3
	if af != 0 {
		goto a
	}
	x = H
	I = af
	goto z
A:
	m.StepsLeft = b - 1
	Fn1499(m, c, x)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = x
		h = G
		i = I
		j = 2
		goto b
	}
	goto B
C:
	m.StepsLeft = b
	return
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l+8)))
	y = base.B2i32(ai == 0)
	q = ai
	goto F
G:
	if y != 0 {
		L = y
		goto f
	}
	J = q & 3
	if J != 0 {
		L = J
		goto f
	}
	K = J
	goto H
I:
	m.StepsLeft = b - 1
	Fn1499(m, c, q)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = l
		h = K
		i = q
		j = 3
		goto b
	}
	goto J
K:
	aj = *(*int32)(unsafe.Add(a, uint32(l+16)))
	r = base.B2i32(aj == 0)
	o = aj
	goto L
M:
	if r != 0 {
		goto d
	}
	if o&3 != 0 {
		goto d
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn1499(m, c, o)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		g = l
		h = r
		i = o
		j = 4
		goto b
	}
	goto d
P:
	ak = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bg = base.B2i32(ak == 0)
	if ak == 0 {
		goto a
	}
	N = bg
	goto Q
R:
	O = 0
	bi = m.G1
	if bi == 2 {
		goto ae
	}
	f = c
	am = O
af:
	bp = m.G1
	if bp == 2 {
		goto ag
	}
	an = O
ah:
	bw = m.G1
	if bw == 0 {
		goto ai
	}
	ap = O
	P = am
aj:
	bz = m.G1
	if bz == 0 {
		goto ak
	}
al:
	bF = m.G1
	at = 0
	if base.B2i32(bF == at)|base.B2i32(an == at) != 0 {
		goto am
	}
an:
	bH = m.G1
	if bH == 0 {
		goto c
	}
ao:
	bI = m.G1
	if bI == 0 {
		goto ap
	}
c:
	bX = m.G1
	if bX == 1 {
		g = N
		h = r
		i = o
		j = 5
		goto b
	}
	goto S
ae:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	bo = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = bn
	am = bo
	goto af
aq:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = f
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto c
ag:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	an = bv
	goto ah
ai:
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = *(*int32)(unsafe.Add(a, uint32(bx+552)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ao+13))))
	ap = base.B2i32(by&8 == 0)
	P = ao
	goto aj
ak:
	if ap != 0 {
		goto ao
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	aq = f & 65535
	bB = base.I32_div_u_s(aq, int32(640))
	ar = bA + bB<<2
	bC = *(*int32)(unsafe.Add(a, uint32(ar+456)))
	bD = base.I32_div_u_s(aq, int32(20))
	as = int32(1) << (uint(bD) % 32)
	if bC&as == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar+1280)))
	if bE&as != 0 {
		goto c
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn1503(m, P, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto aq
	}
	goto an
ap:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bJ&32 == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	av = f & 65535
	bK = base.I32_div_u_s(av, int32(640))
	aw = au + bK<<2 + 1692
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	bL = base.I32_div_u_s(av, int32(20))
	ay = int32(1) << (uint(bL) % 32)
	if ax&ay != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = int32(int64(ay) | int64(ax))
	az = au + 12
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bN = bM | 2
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bN)
	goto c
T:
	m.StepsLeft = b
	return
V:
	T = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if T == 0 {
		goto a
	}
	if T&3 != 0 {
		goto a
	}
	z = T
	goto W
X:
	m.StepsLeft = b - 1
	Fn1499(m, c, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = z
		h = R
		i = S
		j = 6
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b
	return
ab:
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V == 0 {
		goto a
	}
	if V&3 != 0 {
		goto a
	}
	W = V
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1499(m, c, W)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		g = W
		h = aB
		i = aC
		j = 7
		goto b
	}
	goto a
	goto a
}
func Fn5003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cg, ch, ci, cj, ck, B, cl, cm, cn, co, d, c, a2, a3, cp int32
	var cq, cr, cs, ct, cu, cv, j, cw, cx, a4, t, i, cy, a5, cz, a6 int32
	var cA, cB, u, cC, cD, a7, W, X, cE, a8, cF, cG, cH, cI, cJ, a9 int32
	var cK, cL, v, ba, cM, cN, cO, cP, cQ, cR, cS, bb, cT, bc, C, Y int32
	var cU, bd, be, cV, cW, D, cX, bf, cY, cZ, Z, c0, c1, c2, c3, c4 int32
	var c5, bg, c6, c7, c8, bh, bi, c9, E, da, db, F, dc, dd, de, df int32
	var dg, w, dh, di, dj, dk, dl, G, x, bj, bk, bl, dm, dn, do, dp int32
	var dq, dr, ds, aa, dt, du, bm, dv, dw, p, ab, dx, dy, dz, H, ac int32
	var dA, bn, bo, dB, dC, ad, dD, dE, dF, ae, af, ag, dG, ah, dH, dI int32
	var dJ, bp, bq, br, bs, dK, dL, dM, dN, dO, dP, y, dQ, dR, dS, dT int32
	var I, dU, ai, bt, bu, aj, bv, J, ak, bw, bx, al, by, bz, am, bA int32
	var bB, an, bC, bD, dV, ao, ap, aq, ar, bE, as, at, bF, bG, dW, au int32
	var av, aw, bH, bI, ax, bJ, K, ay, bK, bL, az, bM, bN, aA, bO, bP int32
	var aB, bQ, bR, dX, aC, aD, aE, z, bS, aF, q, dY, aG, aH, bT, bU int32
	var bV, aI, dZ, bW, bX, d0, d1, aJ, d2, d3, d4, aK, d5, bY, d6, d7 int32
	var aL, aM, L, N, O, d8, aN, d9, ea, bZ, eb, b0, aO, aP, ec, ed int32
	var P, ee, ef, eg, e, f, g, eh, ei, ej, ek, el, em, en, eo, A int32
	var ep, eq, er, es, et, eu, ev, b1, ew, b2, Q, ex, b3, b4, ey, ez int32
	var b5, eA, eB, eC, eD, eE, eF, b6, eG, eH, eI, eJ, eK, b7, eL, aQ int32
	var eM, b8, eN, eO, eP, eQ, eR, aR, eS, eT, eU, h, aS, b9, eV, eW int32
	var eX, eY, eZ, e0, e1, R, e2, S, e3, ca, aT, aU, e4, cb, cc, aV int32
	var e5, cd, e6, e7, T, e8, r, s, e9, fa, ce, fb, cf, aW, aX, fc int32
	var fd, fe, aY, aZ, a0, ff, fg, fh, fi, fj, fk, a1, fl, fm, fn, fo int32
	var fp, k, l, n, o, fq, fr, fs, ft, fu, fv, U, fw, fx, fy int32
	_ = dH
	V = 0
	cg = m.G1
	if cg == 2 {
		goto q
	}
	d = l0
	c = l1
	a2 = V
	a3 = V
r:
	cp = m.G1
	if cp == 2 {
		goto s
	}
	j = V
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	t = a2
	i = a3
v:
	cy = m.G1
	if t != 0 {
		goto w
	}
	a5 = 1
x:
	if a5 != 0 {
		goto y
	}
	b0 = d
	aO = c
	aP = t
z:
	ec = m.G1
	if ec == 0 {
		goto A
	}
	P = b0
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 6) != 0 {
		goto C
	}
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	e = P
	f = aO
	g = aP
a:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 7) != 0 {
		goto F
	}
	aQ = f
G:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 8) != 0 {
		goto H
	}
I:
	fp = m.G1
	if fp == 0 {
		goto J
	}
	m.StepsLeft = b
	return
q:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	cm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	co = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = cl
	c = co
	a2 = cm
	a3 = cn
	goto r
b:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = o
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = i
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 16
	m.StepsLeft = b
	return
s:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	j = cv
	goto t
u:
	cx = m.G0
	a4 = cx - 16
	m.G0 = a4
	t = base.B2i32(d == 2)
	i = a4
	goto v
w:
	a5 = cy
	goto x
y:
	cz = m.G1
	a6 = 0
	if base.B2i32(cz == a6)|base.B2i32(j == a6) != 0 {
		goto K
	}
L:
	cB = m.G1
	if cB != 0 {
		goto M
	}
	u = c - 2833
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	X = u
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 1) != 0 {
		goto Q
	}
	E = X
R:
	da = m.G1
	if da == 0 {
		goto S
	}
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
V:
	I = E
e:
	dU = m.G1
	if dU == 0 {
		goto W
	}
	aI = I
X:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(j == 3) != 0 {
		goto Y
	}
	aJ = aI
Z:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(j == 4) != 0 {
		goto aa
	}
	aK = c
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	L = d
	N = aK
	O = aJ
ad:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 5) != 0 {
		goto ae
	}
	bZ = L
af:
	eb = m.G1
	if eb == 0 {
		goto ag
	}
	b0 = bZ
	aO = N
	aP = O
	goto z
K:
	m.StepsLeft = b - 1
	Fn1147(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = d
		l = c
		n = t
		o = 0
		goto b
	}
	goto L
M:
	u = t
	goto N
O:
	switch u {
	case 0, 16:
		W = u
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		I = u
		goto e
	default:
	}
	cD = base.B2i32(c == 3169)
	if c == 3169 {
		W = cD
		goto f
	}
	a7 = base.B2i32(c != 3137)
	if c != 3137 {
		I = a7
		goto e
	}
	W = a7
f:
	X = W
	goto P
Q:
	a8 = 0
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	v = c
	ba = a8
ai:
	cM = m.G1
	if cM == 2 {
		goto aj
	}
	bb = a8
ak:
	cT = m.G1
	if cT == 0 {
		goto al
	}
	C = v
	Y = ba
am:
	cU = m.G1
	bd = 0
	if base.B2i32(cU == bd)|base.B2i32(bb == bd) != 0 {
		goto an
	}
	D = C
ao:
	cX = m.G1
	if cX == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	c9 = m.G1
	if c9 == bi {
		k = d
		l = c
		n = X
		o = bi
		goto b
	}
	E = bh
	goto R
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(a9)))
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	v = cK
	ba = cL
	goto ai
aq:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = be
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = C
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = Y
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	bh = 0
	goto g
aj:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bb = cS
	goto ak
al:
	if 170 < uint32(v) {
		goto ar
	}
	bc = v
as:
	C = bc
	Y = 0
	goto am
ar:
	bc = int32(uint32(v) >> 4)
	goto as
an:
	be = 0
	m.StepsLeft = b - 1
	cV = Fn4333(m, C, be)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aq
	}
	D = cV
	goto ao
ap:
	if D == 0 {
		Z = Y
		goto h
	}
	bf = D + 12
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if cY&32 == 0 {
		Z = bf
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	Z = cZ
h:
	bh = Z
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	goto T
U:
	F = 0
	dc = m.G1
	if dc == 2 {
		goto at
	}
	G = 16796735
	x = i
	bj = F
	bk = F
	bl = F
au:
	dm = m.G1
	if dm == 2 {
		goto av
	}
	aa = F
aw:
	dt = m.G1
	if dt == 0 {
		goto ax
	}
	p = bj
	ab = bk
ay:
	dx = m.G1
	if dx == 0 {
		goto az
	}
	H = ab
	ac = bl
aA:
	dA = m.G1
	bn = 0
	if base.B2i32(dA == bn)|base.B2i32(aa == bn) != 0 {
		goto aB
	}
	ad = x
aC:
	dD = m.G1
	if dD == 0 {
		goto aD
	}
	ae = G
	af = ad
	ag = H
aE:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aa == 1) != 0 {
		goto aF
	}
i:
	dJ = m.G1
	if dJ == 0 {
		goto aG
	}
j:
	dT = m.G1
	if dT == 1 {
		k = d
		l = c
		n = E
		o = 2
		goto b
	}
	goto V
at:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 20
	dg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(w)))
	di = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	G = dh
	x = dl
	bj = di
	bk = dj
	bl = dk
	goto au
k:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bs
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ac
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	goto j
av:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aa = ds
	goto aw
ax:
	du = m.G0
	bm = du - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	dv = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	p = bm
	ab = base.B2i32(dw == 2)
	goto ay
az:
	if ab != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	m.StepsLeft = b - 1
	dy = Fn5106(m, p+8)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	H = dy
	ac = dz
	goto aA
aB:
	bo = 0
	m.StepsLeft = b - 1
	dB = Fn1023(m, bo, H, ac, G, x)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bp = G
		bq = x
		br = H
		bs = bo
		goto k
	}
	ad = dB
	goto aC
aD:
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ad
	dF = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = dE
	af = dF
	ag = p + 12
	goto aE
aF:
	ah = 1
	m.StepsLeft = b - 1
	dH = Fn5004(m, ae, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == ah {
		bp = ae
		bq = af
		br = ag
		bs = ah
		goto k
	}
	goto i
aG:
	m.G0 = p + 16
	goto j
W:
	if d == 0 {
		e = d
		f = c
		g = I
		goto a
	}
	ai = d
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 12
	bu = *(*int32)(unsafe.Add(a, uint32(ai+bt)))
	aj = 0
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv <= aj {
		ao = aj
		goto l
	}
	if 170 < uint32(c) {
		goto aI
	}
	J = c
aJ:
	ak = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	bw = 1
	bx = bv - bw
	al = J & bx
	by = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)))
	if J != int32(uint32(by)>>(uint(bw)%32)) {
		goto aK
	}
	bD = al
aL:
	dV = *(*int32)(unsafe.Add(a, uint32(ak+bD<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(i+bt))) = dV
	ao = 1
l:
	if ao != 0 {
		goto aM
	}
aN:
	aq = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if aq != 0 {
		ai = aq
		goto aH
	}
	e = d
	f = c
	g = aq
	goto a
aO:
	ar = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bE&15 != 11 {
		q = ar
		goto m
	}
	as = ar
	at = ap
	bF = bE
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF&15 != 11 {
		q = as
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if bG == 0 {
		goto aQ
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	if aF == 0 {
		e = d
		f = c
		g = aF
		goto a
	}
	q = aF
m:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch dY&15 - 7 {
	case 0:
		e = d
		f = c
		g = q
		goto a
	default:
		bV = q
	case 4:
		goto aR
	}
aS:
	aI = bV
	goto X
aI:
	J = int32(uint32(c) >> 4)
	goto aJ
aK:
	bz = al
	am = 1
	bA = by
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA&1 == 0 {
		ao = aj
		goto l
	}
	bB = 1
	an = (bz + am) & bx
	bC = *(*int32)(unsafe.Add(a, uint32(ak+an<<3)))
	if J != int32(uint32(bC)>>(uint(bB)%32)) {
		bz = an
		am = am + bB
		bA = bC
		goto aT
	}
	bD = an
	goto aL
aM:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ap != 0 {
		goto aO
	}
	goto aN
aQ:
	dW = *(*int32)(unsafe.Add(a, uint32(at+16)))
	au = *(*int32)(unsafe.Add(a, uint32(dW+8)))
	if au == 0 {
		e = d
		f = c
		g = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(at+12)))
	aw = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 12
	bI = *(*int32)(unsafe.Add(a, uint32(aw+bH)))
	ax = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ <= ax {
		aC = ax
		goto n
	}
	if 170 < uint32(av) {
		goto aV
	}
	K = av
aW:
	ay = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	bK = 1
	bL = bJ - bK
	az = K & bL
	bM = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)))
	if K != int32(uint32(bM)>>(uint(bK)%32)) {
		goto aX
	}
	bR = az
aY:
	dX = *(*int32)(unsafe.Add(a, uint32(ay+bR<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(i+bH))) = dX
	aC = 1
n:
	if aC != 0 {
		goto aZ
	}
a0:
	aE = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if aE != 0 {
		aw = aE
		goto aU
	}
	e = d
	f = c
	g = aE
	goto a
a1:
	z = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if z == 0 {
		e = d
		f = c
		g = z
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bS&15 != 7 {
		as = z
		at = aD
		bF = bS
		goto aP
	}
	e = d
	f = c
	g = z
	goto a
aV:
	K = int32(uint32(av) >> 4)
	goto aW
aX:
	bN = az
	aA = 1
	bO = bM
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO&1 == 0 {
		aC = ax
		goto n
	}
	bP = 1
	aB = (bN + aA) & bL
	bQ = *(*int32)(unsafe.Add(a, uint32(ay+aB<<3)))
	if K != int32(uint32(bQ)>>(uint(bP)%32)) {
		bN = aB
		aA = aA + bP
		bO = bQ
		goto a2
	}
	bR = aB
	goto aY
aZ:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aD != 0 {
		goto a1
	}
	goto a0
aR:
	aG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aG == 0 {
		e = d
		f = c
		g = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if aH == 0 {
		e = d
		f = c
		g = aH
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bU = base.B2i32(bT&15 == 7)
	if bT&15 == 7 {
		e = d
		f = c
		g = bU
		goto a
	}
	bV = bU
	goto aS
Y:
	bW = 1
	bX = 0
	m.StepsLeft = b - 1
	d0 = Fn4973(m, d, c, d, bW, 7, bX, c, bX)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == bW {
		k = d
		l = c
		n = aI
		o = 3
		goto b
	}
	aJ = d0
	goto Z
aa:
	m.StepsLeft = b - 1
	d3 = Fn4347(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		k = d
		l = c
		n = aJ
		o = 4
		goto b
	}
	aK = d3
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aK
	bY = 2977
	if d&3 != 0 {
		aL = d
		aM = bY
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6&8223 != 8194 {
		aL = d
		aM = bY
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	aL = d7
	aM = 2993
o:
	L = aL
	N = i + 12
	O = aM
	goto ad
ae:
	aN = 1
	m.StepsLeft = b - 1
	d9 = Fn4948(m, L, O, aN, N, aN)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == aN {
		k = L
		l = N
		n = O
		o = 5
		goto b
	}
	bZ = d9
	goto af
ag:
	m.G0 = i + 16
	m.StepsLeft = b
	return
A:
	ed = *(*int32)(unsafe.Add(a, _consts[11]))
	P = ed
	goto B
C:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16853362, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		k = P
		l = aO
		n = aP
		o = 6
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ei = m.G1
	if ei == 2 {
		goto a3
	}
	A = f
a4:
	ep = m.G1
	if ep == 2 {
		goto a5
	}
	b1 = 0
a6:
	ew = m.G1
	if ew == 0 {
		goto a7
	}
	Q = A
a8:
	ex = m.G1
	b3 = 0
	if base.B2i32(ex == b3)|base.B2i32(b1 == b3) != 0 {
		goto a9
	}
	b5 = Q
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eL = m.G1
	if eL == 1 {
		k = e
		l = f
		n = g
		o = 7
		goto b
	}
	aQ = b7
	goto G
a3:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	A = eo
	goto a4
bc:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = b4
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + b6
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = Q
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + b6
	b7 = 0
	goto p
a5:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b1 = ev
	goto a6
a7:
	if 170 < uint32(A) {
		goto bd
	}
	b2 = A
be:
	Q = b2
	goto a8
bd:
	b2 = int32(uint32(A) >> 4)
	goto be
a9:
	b4 = 0
	m.StepsLeft = b - 1
	ey = Fn4333(m, Q, b4)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bc
	}
	b5 = ey
	goto ba
bb:
	b7 = b5
	goto p
H:
	b8 = 0
	eN = m.G1
	if eN == 2 {
		goto bf
	}
	h = e
	aS = aQ
	b9 = b8
bg:
	eV = m.G1
	if eV == 2 {
		goto bh
	}
	R = b8
bi:
	e2 = m.G1
	if e2 != 0 {
		goto bj
	}
	S = base.B2i32(h == 0)
bk:
	e3 = m.G1
	if e3 == 0 {
		goto bl
	}
	aV = S
bm:
	e5 = m.G1
	cd = 0
	if base.B2i32(e5 == cd)|base.B2i32(R == cd) != 0 {
		goto bn
	}
	T = aV
bo:
	e8 = m.G1
	if base.B2i32(e8 == 0)&base.B2i32(T != 10) != 0 {
		aW = h
		aX = T
		goto bp
	}
	r = h
	s = T
c:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(R == 1) != 0 {
		goto bq
	}
	cf = s
br:
	aW = r
	aX = cf
bp:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(R == 2) != 0 {
		goto bs
	}
bt:
	fe = m.G1
	if fe == 0 {
		goto bu
	}
bv:
	fo = m.G1
	if fo == 1 {
		k = e
		l = aQ
		n = g
		o = 8
		goto b
	}
	goto I
bf:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aR)))
	eT = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	h = eS
	aS = eU
	b9 = eT
	goto bg
d:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = a0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aZ
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	goto bv
bh:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	R = e1
	goto bi
bj:
	S = b9
	goto bk
bl:
	if S != 0 {
		r = h
		s = S
		goto c
	}
	ca = h & 3
	if ca != 0 {
		r = h
		s = ca
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT&8223 == 8194 {
		goto bw
	}
	cc = base.B2i32(aT&31 != 3)
	if aT&31 != 3 {
		r = h
		s = cc
		goto c
	}
	aV = cc
	goto bm
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e4&30 == 2 {
		goto bx
	}
	cb = h
by:
	r = cb
	s = aU
	goto c
bx:
	cb = aU
	goto by
bn:
	m.StepsLeft = b - 1
	e6 = Fn3987(m, 16910088, 41)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		aY = h
		aZ = aV
		a0 = 0
		goto d
	}
	T = e6
	goto bo
bq:
	m.StepsLeft = b - 1
	fa = Fn3987(m, 16909900, 40)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fb = m.G1
	if fb == ce {
		aY = r
		aZ = s
		a0 = ce
		goto d
	}
	cf = fa
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1137(m, aX, aW, aS)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		aY = aW
		aZ = aX
		a0 = 2
		goto d
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bn, bo, bp, bq, br, d, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, s, i, g, t, au, U, V, av, W, aw, bC, bD, bE, bF, bG int32
	var bH, bI, y, bJ, bK, X, C, z, o, bL, ax, bM, bN, ay, Y, az int32
	var p, A, j, c, e, bO, aA, bP, D, k, u, bQ, aB, bR, bS, bT int32
	var bU, bV, bW, bX, E, bY, bZ, b0, b1, b2, b3, b4, b5, aC, aD, b6 int32
	var b7, aE, b8, b9, ca, cb, cc, cd, aF, ce, cf, cg, ch, ci, aG, cj int32
	var h, ck, F, cl, cm, aH, cn, Z, co, cp, cq, aa, cr, cs, aI, ab int32
	var q, B, r, v, ct, ac, ad, aJ, ae, l, G, w, aK, aL, H, aM int32
	var x, I, cu, af, cv, aN, cw, aO, cx, ag, ah, aP, aQ, aR, aS, ai int32
	var aj, aT, cy, aU, aV, aW, aX, ak, aY, aZ, a0, a1, a2, al, a3, a4 int32
	var a5, a6, a7, a8, am, an, ao, ap, aq, ar, as, J, cz, a9, ba, bb int32
	var bc, bd, be, bf, bg, cA, bh, cB, cC, cD, cE, cF, cG, cH, bi, cI int32
	var cJ, cK, cL, cM, cN, cO, bj, cP, cQ, at, cR, bk, bl, cS, cT, cU int32
	var cV, cW, cX, cY, bm, cZ, c0, c1, c2, c3, c4, c5, K, L, N, O int32
	var P, Q, R, S, T, c6, c7, c8, c9, da, db, f, dc, dd, de int32
	n = 0
	bn = m.G1
	if bn == 2 {
		goto e
	}
	s = l0
	i = l1
	g = l2
	t = l3
	au = n
	U = n
	V = n
	av = n
	W = n
	aw = n
f:
	bC = m.G1
	if bC == 2 {
		goto g
	}
	y = n
h:
	bJ = m.G1
	if bJ == 0 {
		goto i
	}
	C = au
	z = av
	o = aw
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	p = g
	A = C
	j = U
	c = V
	e = W
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	D = s
	k = t
	u = A
n:
	bQ = m.G1
	aB = 0
	if base.B2i32(bQ == aB)|base.B2i32(y == aB) != 0 {
		goto o
	}
	h = p
p:
	ck = m.G1
	if ck != 0 {
		goto q
	}
	F = u - c<<2
r:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(y == 1) != 0 {
		goto s
	}
	Z = F
t:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(y == 2) != 0 {
		goto u
	}
	aa = Z
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	q = aa
	B = h
	r = k
	v = u
b:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	a3 = B
	a4 = r
	a5 = v
	a6 = j
	a7 = c
	a8 = o
y:
	am = q
	an = a3
	ao = a4
	ap = a5
	aq = a6
	ar = a7
	as = e
	J = a8
c:
	cz = m.G1
	if cz == 0 {
		goto z
	}
	a9 = am
	ba = an
	bb = ao
	bc = ap
	bd = aq
	be = ar
	bf = as
	bg = J
A:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(y == 3) != 0 {
		goto B
	}
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 40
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
	bA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = bs
	i = bB
	g = bt
	t = bu
	au = bv
	U = bw
	V = bx
	av = by
	W = bz
	aw = bA
	goto f
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = T
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = S
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 40
	m.StepsLeft = b
	return 0
g:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	y = bI
	goto h
i:
	bK = m.G0
	X = bK - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = g
	C = base.B2i32(g == 2)
	z = X
	o = 0
	goto j
k:
	if C != 0 {
		am = s
		an = g
		ao = t
		ap = C
		aq = U
		ar = V
		as = W
		J = o
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax&8192 != 0 {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ay = bM
	Y = bN
F:
	az = *(*int32)(unsafe.Add(a, uint32(i+16)))
	p = Y + az
	A = base.B2i32(-2 < t)
	j = Y
	c = az
	e = ay
	goto l
E:
	ay = g + 8
	Y = int32(uint32(ax)>>15) & 127
	goto F
m:
	if A != 0 {
		q = s
		B = p
		r = t
		v = A
		goto b
	}
	if p < 129 {
		q = s
		B = p
		r = t
		v = A
		goto b
	}
	aA = s + 4
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	D = p + 1
	k = aA
	u = bP
	goto n
o:
	bR = m.G1
	if bR == 2 {
		goto G
	}
	E = D
H:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto I
	}
	aC = 0
J:
	if base.B2i32(bY == 0)|base.B2i32(aC == 0) != 0 {
		goto K
	}
	aE = E
L:
	b8 = m.G1
	if b8 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = m.G1
	if cj == 1 {
		K = D
		L = p
		N = k
		O = u
		P = j
		Q = c
		R = e
		S = o
		T = 0
		goto a
	}
	h = aG
	goto p
G:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	E = bX
	goto H
N:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aD
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aF
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = E
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aF
	aG = 0
	goto d
I:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aC = b5
	goto J
K:
	aD = 0
	m.StepsLeft = b - 1
	b6 = Fn169(m, aD, E)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto N
	}
	aE = b6
	goto L
M:
	aG = aE
	goto d
q:
	F = D
	goto r
s:
	m.StepsLeft = b - 1
	cm = Fn185(m, h, F, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cn = m.G1
	if cn == aH {
		K = F
		L = h
		N = k
		O = u
		P = j
		Q = c
		R = e
		S = o
		T = aH
		goto a
	}
	Z = cm
	goto t
u:
	m.StepsLeft = b - 1
	cp = Fn185(m, h, e, j)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		K = Z
		L = h
		N = k
		O = u
		P = j
		Q = c
		R = e
		S = o
		T = 2
		goto a
	}
	aa = cp
	goto v
w:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = 1
	ab = cs + (aI-c)<<2
	*(*int32)(unsafe.Add(a, uint32(ab-4))) = h
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	*(*int32)(unsafe.Add(a, uint32(i+24))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	am = aa
	an = h
	ao = k
	ap = ab
	aq = j
	ar = c
	as = e
	J = o
	goto c
x:
	ac = base.B2i32(r < B) & base.B2i32(0 <= r)
	if ac != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 0
	ae = r
	l = j
	G = c
P:
	w = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(q) <= uint32(w+l<<2+28) {
		a9 = q
		ba = w
		bb = ae
		bc = v
		bd = l
		be = G
		bf = e
		bg = ac
		goto A
	}
	if l <= 0 {
		goto Q
	}
	aK = l & 3
	aL = 0
	if 4 <= uint32(l) {
		goto R
	}
	aQ = w
	aR = aL
	aS = v
S:
	ai = aQ
	aj = e + aR<<2
	aT = aK
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	aU = 4
	aV = aj + aU
	aW = ai + aU
	aX = aT - 1
	if aX != 0 {
		ai = aW
		aj = aV
		aT = aX
		goto T
	}
	ak = aW
	aY = aV
	aZ = aS
U:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = ak
	a0 = ak
	a1 = aY
	a2 = aZ
	al = l
V:
	*(*int32)(unsafe.Add(a, uint32(i+16))) = al + G
	a3 = a0
	a4 = a1
	a5 = a2
	a6 = al
	a7 = G
	a8 = ac
	goto y
O:
	ad = r - c
	aJ = ad ^ -1 + B
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aJ
	ae = ad
	l = ad + 1
	G = aJ
	goto P
Q:
	a0 = w
	a1 = ae
	a2 = v
	al = 0
	goto V
R:
	H = 0
	aM = aL
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + H
	I = H + e
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cu
	af = 4
	cv = *(*int32)(unsafe.Add(a, uint32(I+af)))
	*(*int32)(unsafe.Add(a, uint32(x+af))) = cv
	aN = 8
	cw = *(*int32)(unsafe.Add(a, uint32(I+aN)))
	*(*int32)(unsafe.Add(a, uint32(x+aN))) = cw
	aO = 12
	cx = *(*int32)(unsafe.Add(a, uint32(I+aO)))
	*(*int32)(unsafe.Add(a, uint32(x+aO))) = cx
	ag = H + 16
	ah = aM + af
	if l&2147483644 != ah {
		H = ag
		aM = ah
		goto W
	}
	aP = w + ag
	if aK == 0 {
		ak = aP
		aY = ag
		aZ = x
		goto U
	}
	aQ = aP
	aR = ah
	aS = x
	goto S
z:
	m.G0 = z + 16
	m.StepsLeft = b
	return J
B:
	bh = 0
	cB = m.G1
	if cB == 2 {
		goto X
	}
	bi = bh
Y:
	cI = m.G1
	if cI == 2 {
		goto Z
	}
	bj = bh
aa:
	cP = m.G1
	if cP == 0 {
		goto ab
	}
	at = bi
ac:
	cR = m.G1
	bk = 0
	if base.B2i32(cR == bk)|base.B2i32(bj == bk) != 0 {
		goto ad
	}
ae:
	cT = m.G1
	if cT == 0 {
		goto af
	}
ag:
	c4 = m.G1
	if c4 == 1 {
		K = a9
		L = ba
		N = bb
		O = bc
		P = bd
		Q = be
		R = bf
		S = bg
		T = 3
		goto a
	}
	goto C
X:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bi = cH
	goto Y
ah:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + bm
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + bm
	goto ag
Z:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	bj = cO
	goto aa
ab:
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	at = cQ
	goto ac
ad:
	bl = 1
	m.StepsLeft = b - 1
	Fn4899(m, at, bl)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == bl {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, o, i, f, al, am, an, ao, E, F, ap, bo, bp, bq, br, bs int32
	var bt, bu, q, bv, aq, bw, bx, ar, as, g, r, s, t, G, by, at int32
	var bz, bA, u, au, av, j, bB, bC, aw, ax, ay, bD, bE, H, I, bF int32
	var v, p, w, x, y, bG, az, bH, bI, k, J, bJ, K, aA, aB, bK int32
	var bL, L, z, h, aC, A, N, B, aD, bM, aE, bN, bO, bP, O, P int32
	var Q, aF, aG, l, aH, R, aI, aJ, S, aK, aL, aM, n, T, aN, aO int32
	var U, V, W, X, Y, bQ, aP, bR, bS, bT, bU, bV, aQ, bW, bX, Z int32
	var aR, bY, bZ, b0, b1, b2, b3, b4, aS, b5, b6, C, b7, aa, ab, b8 int32
	var aT, b9, ca, cb, cc, cd, ce, cf, cg, aU, ch, ci, cj, aV, ck, cl int32
	var aW, aX, aY, aZ, a0, a1, a2, cm, a3, cn, co, cp, cq, cr, cs, ct int32
	var a4, cu, cv, cw, cx, cy, cz, cA, a5, cB, cC, ac, cD, a6, a7, cE int32
	var cF, cG, cH, cI, cJ, cK, a8, cL, cM, cN, cO, cP, cQ, cR, ad, ae int32
	var af, ag, ah, ai, aj, ak, cS, cT, cU, cV, cW, cX, d, cY, cZ, c0 int32
	var D int64
	e = 0
	a9 = m.G1
	if a9 == 2 {
		goto d
	}
	o = l0
	i = l1
	f = l2
	al = e
	am = e
	an = e
	ao = e
	E = e
	F = e
	ap = e
e:
	bo = m.G1
	if bo == 2 {
		goto f
	}
	q = e
g:
	bv = m.G1
	if bv == 0 {
		goto h
	}
	g = al
	r = am
	s = an
	t = ao
	G = ap
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	v = r
	p = s
	w = t
	x = E
	y = F
k:
	bG = m.G1
	az = 0
	if base.B2i32(bG == az)|base.B2i32(q == az) != 0 {
		goto l
	}
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	U = v
	V = p
	W = w
	X = x
	Y = y
o:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	aW = i
	aX = g
	aY = U
	aZ = V
	a0 = W
	a1 = X
	a2 = Y
s:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	cR = m.G1
	if cR == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = be
	i = bn
	f = bf
	al = bg
	am = bh
	an = bi
	ao = bj
	E = bk
	F = bl
	ap = bm
	goto e
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ak
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 40
	m.StepsLeft = b
	return 0
f:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	q = bu
	goto g
h:
	aq = m.G0
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ar = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	r = aq
	s = base.B2i32(1073741824 <= uint32(as))
	t = ar
	G = aq
	goto i
j:
	if s != 0 {
		U = r
		V = s
		W = t
		X = E
		Y = F
		goto o
	}
	at = 4
	bz = *(*int32)(unsafe.Add(a, uint32(i+at)))
	bA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	u = 2
	au = bz - bA<<(uint(u)%32)
	av = *(*int32)(unsafe.Add(a, uint32(f+at)))
	j = 8
	bB = *(*int32)(unsafe.Add(a, uint32(av+j)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(bC+j)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+j)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+48)))
	bD = *(*int32)(unsafe.Add(a, uint32(ay+j)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = g << (uint(u) % 32)
	I = r - (H+15)&-16
	m.G0 = I
	if g == 0 {
		goto b
	}
	if H == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	base.MemoryCopy(m, I, bF<<2+au, H)
b:
	v = I
	p = aw
	w = t + j
	x = au + bD<<(uint(u)%32) - bE<<(uint(u)%32)
	y = av
	goto k
l:
	m.StepsLeft = b - 1
	Fn5205(m, o, p, v, g, w, x)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ad = i
		ae = g
		af = v
		ag = p
		ah = w
		ai = x
		aj = y
		ak = 0
		goto a
	}
	goto m
n:
	k = 8
	J = *(*int32)(unsafe.Add(a, uint32(y+k)))
	bJ = *(*int32)(unsafe.Add(a, uint32(J+k)))
	K = *(*int32)(unsafe.Add(a, uint32(bJ+k)))
	aA = 4
	aB = i + aA
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	bL = *(*int32)(unsafe.Add(a, uint32(f+16)))
	L = 2
	z = bK - bL<<(uint(L)%32)
	*(*int32)(unsafe.Add(a, uint32(aB))) = z - aA
	h = *(*int32)(unsafe.Add(a, uint32(o+k)))
	aC = 28
	A = h - aC
	N = *(*int32)(unsafe.Add(a, uint32(p+k)))
	B = *(*int32)(unsafe.Add(a, uint32(N+148)))
	aD = *(*int32)(unsafe.Add(a, uint32(K+k)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	if uint32(A) <= uint32(B<<(uint(L)%32)+z+bM<<(uint(L)%32)+aC) {
		aW = B
		aX = z
		aY = h
		aZ = N
		a0 = K
		a1 = J
		a2 = A
		goto s
	}
	aE = 8
	bN = *(*int32)(unsafe.Add(a, uint32(f+aE)))
	bO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bP = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	O = *(*int32)(unsafe.Add(a, uint32(N+16)))
	P = z + O<<2
	Q = B - O
	if Q <= 0 {
		n = P
		goto c
	}
	aF = Q & 7
	if uint32(O-B) <= 4294967288 {
		goto w
	}
	aJ = P
x:
	S = aJ
	aK = aF
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	aL = S + 4
	aM = aK - 1
	if aM != 0 {
		S = aL
		aK = aM
		goto y
	}
	n = aL
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	T = 8
	aN = n + T
	*(*int32)(unsafe.Add(a, uint32(aN))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bN
	*(*int64)(unsafe.Add(a, uint32(h-T))) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	aO = 12
	*(*int32)(unsafe.Add(a, uint32(h-aO))) = aN
	*(*int32)(unsafe.Add(a, uint32(h-20))) = K
	*(*int32)(unsafe.Add(a, uint32(h-24))) = n + aO
	*(*int32)(unsafe.Add(a, uint32(h-16))) = bO
	*(*int32)(unsafe.Add(a, uint32(o+T))) = A
	m.G0 = G
	m.StepsLeft = b
	return 10
w:
	aG = Q & 2147483640
	l = P
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = D
	*(*int64)(unsafe.Add(a, uint32(l+24))) = D
	*(*int64)(unsafe.Add(a, uint32(l+16))) = D
	aH = 8
	*(*int64)(unsafe.Add(a, uint32(l+aH))) = D
	R = l + 32
	aI = aG - aH
	if aI != 0 {
		aG = aI
		l = R
		goto z
	}
	if aF == 0 {
		n = R
		goto c
	}
	aJ = R
	goto x
p:
	aP = 0
	bR = m.G1
	if bR == 2 {
		goto A
	}
	Z = 4
	aR = aP
B:
	bY = m.G1
	if bY == 2 {
		goto C
	}
	aS = aP
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	aa = Z
	ab = aR
F:
	b8 = m.G1
	aT = 0
	if base.B2i32(b8 == aT)|base.B2i32(aS == aT) != 0 {
		goto G
	}
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
J:
	aV = 1
	ck = m.G1
	if ck == aV {
		ad = i
		ae = g
		af = U
		ag = V
		ah = W
		ai = X
		aj = Y
		ak = aV
		goto a
	}
	goto q
A:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Z = bW
	aR = bX
	goto B
K:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aa
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ab
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	goto J
C:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aS = b4
	goto D
E:
	b6 = m.G0
	C = b6 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	b7 = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = b7
	ab = C
	goto F
G:
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16898163, ab)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a3 = 0
	cn = m.G1
	if cn == 2 {
		goto L
	}
	a4 = a3
M:
	cu = m.G1
	if cu == 2 {
		goto N
	}
	a5 = a3
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	ac = a4
Q:
	cD = m.G1
	a6 = 0
	if base.B2i32(cD == a6)|base.B2i32(a5 == a6) != 0 {
		goto R
	}
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
U:
	cQ = m.G1
	if cQ == 1 {
		ad = aW
		ae = aX
		af = aY
		ag = aZ
		ah = a0
		ai = a1
		aj = a2
		ak = 2
		goto a
	}
	goto u
L:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a4 = ct
	goto M
V:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + a8
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ac
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + a8
	goto U
N:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	a5 = cA
	goto O
P:
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = cC
	goto Q
R:
	a7 = 1
	m.StepsLeft = b - 1
	Fn4899(m, ac, a7)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == a7 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aZ, a0, a1, a2, a3, a4, a5, k, a6, N, O, c, P, Q, a7 int32
	var f, R, S, T, U, j, e, a8, V, r, s, a9, ba, W, X, Y int32
	var bb, Z, aa, ab, ac, ad, bc, t, u, ae, v, af, l, n, bd, be int32
	var bf, bg, w, x, ag, ah, y, ai, aj, bh, ak, al, am, o, an, ao int32
	var z, ap, aq, bi, ar, as, p, A, at, bj, au, av, B, C, aw, bk int32
	var bl, ax, D, ay, az, bm, bn, aA, E, aB, F, aC, aD, G, aE, aF int32
	var q, bo, aG, H, bp, aH, aI, bq, br, bs, bt, bu, bv, bw, aJ, bx int32
	var by, bz, bA, bB, bC, bD, aK, bE, bF, g, I, bG, aL, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, aM, bP, bQ, bR, bS, bT, bU, bV, bW, aN, bX int32
	var bY, bZ, b0, b1, b2, b3, aO, b4, b5, b6, b7, b8, b9, ca, aP, cb int32
	var cc, h, J, cd, aQ, ce, cf, cg, ch, ci, cj, ck, cl, aR, cm, cn int32
	var co, cp, cq, aS, cr, cs, ct, aT, cu, cv, cw, cx, cy, cz, cA, aU int32
	var cB, cC, cD, cE, cF, cG, cH, aV, cI, cJ, i, K, cK, aW, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, aX, cT, cU, cV, cW, cX, cY, cZ, L, c0 int32
	var c1, c2, c3, c4 int32
	var aY, c5 int64
	_, _, _ = bH, ce, cL
	d = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	k = d
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	c = d
	P = d
	Q = d
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
m:
	bp = m.G1
	aH = 0
	if base.B2i32(bp == aH)|base.B2i32(k == aH) != 0 {
		goto n
	}
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	cZ = m.G1
	if cZ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = L
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	m.StepsLeft = b
	return 0
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = O
	P = base.B2i32(uint32(int32(uint32(O)>>2)*3) <= uint32(N))
	Q = N
	goto k
l:
	if P == 0 {
		goto y
	}
	if c&(c-1) != 0 {
		goto m
	}
	if c < 0 {
		H = d
		goto c
	}
	f = c << 1
	R = 16
	S = 0
	if f == S {
		j = S
		goto d
	}
	aY = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(R)
	T = base.I32_wrap_i64(aY)
	if uint32(f|R) < 65536 {
		j = T
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(aY)>>32)) != 0 {
		goto z
	}
	U = T
A:
	j = U
d:
	m.StepsLeft = b - 1
	e = Fn6052(m, j)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if a8&3 == 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), j)
b:
	if e == 0 {
		H = d
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto B
	}
C:
	aa = 4
	ab = c<<(uint(aa)%32) + e
	ac = l0 + aa
	ad = Q << 3
	if ad != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn6053(m, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	t = f
F:
	u = t - 1
	if u&t != 0 {
		goto q
	}
	if l2 == 0 {
		goto G
	}
	ae = l2 & 3
	if uint32(l2) < 4 {
		goto H
	}
	v = 0
	af = 5381
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 33
	n = l1 + v
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	w = be + (bf+((af*l+bd)*l+bg)*l)*l
	x = v + 4
	if l2&-4 != x {
		v = x
		af = w
		goto I
	}
	if ae == 0 {
		o = w
		goto e
	}
	ag = x
	ah = w
J:
	y = l1 + ag
	ai = ah
	aj = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ak = bh + ai*33
	al = 1
	am = aj - al
	if am != 0 {
		y = y + al
		ai = ak
		aj = am
		goto K
	}
	o = ak
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = o & u
	z = an + ao<<3
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = ap & 1073741823
	if aq != 0 {
		goto L
	}
	G = z
M:
	aE = l0 + 8
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	if 1073741824 <= uint32(q) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = q | l3<<30
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = bo + aF<<3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aG))) = l1
	H = q
c:
	m.StepsLeft = b
	return H
y:
	t = c
	goto F
z:
	U = -1
	goto A
B:
	r = d
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = V + r<<3
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9&1073741823 != 0 {
		goto O
	}
P:
	Z = r + 1
	if Z != c {
		r = Z
		goto N
	}
	goto C
O:
	ba = *(*int32)(unsafe.Add(a, uint32(s+4)))
	W = ba
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W & (f - 1)
	Y = e + X<<3
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bb&1073741823 != 0 {
		W = X + 1
		goto Q
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = c5
	goto P
D:
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	base.MemoryCopy(m, ab, bc, ad)
	goto E
G:
	o = 5381
	goto e
H:
	ag = 0
	ah = 5381
	goto J
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = aq
	as = ao
	p = z
	A = ap
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = bi + ar<<3
	bj = *(*int32)(unsafe.Add(a, uint32(at-4)))
	if bj != l2 {
		goto f
	}
	au = at - 8
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if l2 != 0 {
		goto S
	}
T:
	az = 0
U:
	if az != 0 {
		goto f
	}
	if l3 == 1 {
		goto V
	}
	if A&-1073741824 != 1073741824 {
		E = A
		goto g
	}
	m.StepsLeft = b - 1
	Fn6053(m, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au))) = l1
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = bn & 1073741823
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	E = aA
g:
	m.StepsLeft = b
	return E & 1073741823
W:
	G = F
	goto M
f:
	aB = u & (as + 1)
	F = an + aB<<3
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	aD = aC & 1073741823
	if aD != 0 {
		ar = aD
		as = aB
		p = F
		A = aC
		goto R
	}
	goto W
S:
	B = av
	C = l1
	aw = l2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ax = bk - bl
	if ax != 0 {
		az = ax
		goto U
	}
	D = 1
	ay = aw - D
	if ay != 0 {
		B = B + D
		C = C + D
		aw = ay
		goto X
	}
	goto T
V:
	m.StepsLeft = b - 1
	Fn6053(m, l1)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	E = bm
	goto g
n:
	aI = 0
	bq = m.G1
	if bq == 2 {
		goto Y
	}
	aJ = aI
Z:
	bx = m.G1
	if bx == 2 {
		goto aa
	}
	aK = aI
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	I = aJ
ad:
	bG = m.G1
	aL = 0
	if base.B2i32(bG == aL)|base.B2i32(aK == aL) != 0 {
		goto ae
	}
af:
	bJ = m.G1
	if bJ == 0 {
		goto ag
	}
ah:
	bU = m.G1
	if bU == 1 {
		L = 0
		goto a
	}
	goto o
Y:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aJ = bw
	goto Z
ai:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aM
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aM
	goto ah
aa:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aK = bD
	goto ab
ac:
	bF = m.G0
	g = bF - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 126
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16833830
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16864252
	*(*int32)(unsafe.Add(a, uint32(g))) = 16897391
	I = g
	goto ad
ae:
	m.StepsLeft = b - 1
	bH = Fn6012(m, 17843864, 16936608, I)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aN = 0
	bX = m.G1
	if bX == 2 {
		goto aj
	}
	aO = aN
ak:
	b4 = m.G1
	if b4 == 2 {
		goto al
	}
	aP = aN
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	J = aO
ao:
	cd = m.G1
	aQ = 0
	if base.B2i32(cd == aQ)|base.B2i32(aP == aQ) != 0 {
		goto ap
	}
aq:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
as:
	aS = 1
	cr = m.G1
	if cr == aS {
		L = aS
		goto a
	}
	goto s
aj:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aO = b3
	goto ak
at:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aR
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = J
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aR
	goto as
al:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aP = ca
	goto am
an:
	cc = m.G0
	h = cc - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 238
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16783717
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16864252
	*(*int32)(unsafe.Add(a, uint32(h))) = 16897391
	J = h
	goto ao
ap:
	m.StepsLeft = b - 1
	ce = Fn6012(m, 17843864, 16936608, J)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aT = 0
	cu = m.G1
	if cu == 2 {
		goto au
	}
	aU = aT
av:
	cB = m.G1
	if cB == 2 {
		goto aw
	}
	aV = aT
ax:
	cI = m.G1
	if cI == 0 {
		goto ay
	}
	K = aU
az:
	cK = m.G1
	aW = 0
	if base.B2i32(cK == aW)|base.B2i32(aV == aW) != 0 {
		goto aA
	}
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
aD:
	cY = m.G1
	if cY == 1 {
		L = 2
		goto a
	}
	goto w
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aU = cA
	goto av
aE:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + aX
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = K
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aX
	goto aD
aw:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aV = cH
	goto ax
ay:
	cJ = m.G0
	i = cJ - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 279
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16783717
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16864252
	*(*int32)(unsafe.Add(a, uint32(i))) = 16908143
	K = i
	goto az
aA:
	m.StepsLeft = b - 1
	cL = Fn6012(m, 17843864, 16936608, K)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a1, a2, a3, a4, a5, f, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var e, g, i, j, d, an, Q, s, ao, bf, bg, bh, bi, bj, bk, bl int32
	var p, bm, ap, aq, R, q, bn, ar, bo, bp, l, bq, t, br, bs, bt int32
	var u, v, w, bu, S, bv, bw, bx, by, bz, bA, bB, T, bC, as, k int32
	var at, bD, bE, bF, bG, au, bH, bI, bJ, av, bK, bL, aw, bM, bN, bO int32
	var bP, bQ, ax, ay, bR, az, aA, aB, aC, bS, bT, U, r, bU, x, c int32
	var y, bV, V, bW, bX, aD, bY, W, aE, X, bZ, aF, aG, b0, b1, aH int32
	var b2, b3, n, b4, aI, Y, aJ, b5, b6, aK, Z, b7, b8, b9, aL, aa int32
	var ca, cb, cc, aM, z, A, B, C, ab, ac, cd, ce, cf, cg, ch, ci int32
	var ad, cj, ck, cl, D, ae, af, cm, cn, co, cp, cq, cr, cs, ct, aN int32
	var aO, cu, cv, aP, cw, cx, cy, cz, cA, cB, cC, ag, cD, cE, cF, aQ int32
	var cG, ah, cH, aR, aS, aT, aU, aV, aW, cI, cJ, ai, cK, aX, cL, cM int32
	var cN, cO, cP, E, cQ, cR, cS, cT, aj, ak, F, aY, cU, cV, cW, cX int32
	var cY, cZ, c0, aZ, c1, c2, al, am, c3, a0, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, G, dd, de, df, dg, dh, H, I, J, K, L, N, O int32
	var P, di, dj, dk, dl, dm, dn, h, do, dp, dq int32
	var dr, ds int64
	_ = c4
	o = 0
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	e = l0
	g = l1
	i = l2
	j = l3
	d = l4
	an = o
	Q = o
	s = o
	ao = o
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	p = o
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	R = an
	q = ao
m:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(p == ar) != 0 {
		goto n
	}
	l = Q
o:
	bq = m.G1
	if bq != 0 {
		goto p
	}
	t = base.B2i32(l == 0)
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	u = t
	v = l
	w = s
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	az = u
u:
	aA = az
	aB = v
	aC = w
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	x = aA
	c = aB
	y = aC
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	z = e
	A = g
	B = i
	C = d
	ab = x
	ac = y
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
	ah = z
B:
	cH = m.G1
	if cH == 0 {
		goto C
	}
	aR = ah
	aS = A
	aT = B
	aU = C
	aV = ab
	aW = ac
D:
	cI = m.G1
	if cI == 0 {
		goto E
	}
	ai = aR
F:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(p == 3) != 0 {
		goto G
	}
H:
	dh = m.G1
	if dh == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 36
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = a6
	g = be
	i = a7
	j = a8
	d = a9
	an = ba
	Q = bb
	s = bc
	ao = bd
	goto i
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = P
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = q
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 36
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
	p = bl
	goto k
l:
	ap = m.G0
	aq = ap - 16
	m.G0 = aq
	R = ap
	q = aq
	goto m
n:
	m.StepsLeft = b - 1
	bo = Fn5663(m, e, g)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		H = e
		I = g
		J = i
		K = d
		L = R
		N = Q
		O = s
		P = 0
		goto a
	}
	l = bo
	goto o
p:
	t = R
	goto q
r:
	if t != 0 {
		aA = t
		aB = l
		aC = s
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(l+12)))
	u = e + 264
	v = bt
	w = bs
	goto s
t:
	S = 0
	bv = m.G1
	if bv == 2 {
		goto J
	}
	T = S
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	k = S
	at = S
M:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	bG = m.G1
	au = 0
	if base.B2i32(bG == au)|base.B2i32(T == au) != 0 {
		goto O
	}
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(T == 1) != 0 {
		goto R
	}
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = 1
	bR = m.G1
	if bR == ay {
		H = e
		I = g
		J = i
		K = d
		L = u
		N = v
		O = w
		P = ay
		goto a
	}
	az = ax
	goto u
e:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aw
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	ax = 0
	goto d
J:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	T = bB
	goto K
L:
	m.StepsLeft = b - 1
	as = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	k = as
	at = base.B2i32(as == 0)
	goto M
N:
	if at == 0 {
		goto U
	}
V:
	ax = base.B2i32(k != 0)
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(k)+21)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bF
	m.StepsLeft = b - 1
	Fn5589(m, u, k)
	a = m.M
	b = m.StepsLeft
	goto V
O:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aw = 0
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
	av = 1
	bK = m.G1
	if bK == av {
		aw = av
		goto e
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	U = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(64)))
	m.StepsLeft = b - 1
	r = Fn6052(m, U)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(r-4))))
	if bU&3 == 0 {
		goto c
	}
	if U == 0 {
		goto c
	}
	base.MemoryFill(m, r, int32(0), U)
c:
	x = bT
	c = r
	y = base.B2i32(r == 0)
	goto x
y:
	if y != 0 {
		aR = e
		aS = g
		aT = i
		aU = d
		aV = x
		aW = y
		goto D
	}
	if x == 133 {
		goto W
	}
	V = 0
X:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(V)
	bW = 19
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = bX + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	bY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bY
	W = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if W != 0 {
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if b0 != 0 {
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aH != 0 {
		goto aa
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	n = b3
b:
	if n != 0 {
		goto ab
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aI = b4
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(c+16))) = g
	Y = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ != 164 {
		goto ad
	}
	aK = Y
	Z = Y
ae:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aK
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7 != 164 {
		goto af
	}
	aL = Y
	aa = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aL
	dr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = dr
	*(*int32)(unsafe.Add(a, uint32(c+60))) = W
	ca = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ca
	ds = *(*int64)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(c+52))) = ds
	if aJ == 20 {
		goto ah
	}
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+4)))
	z = e + 316
	A = c + 28
	B = cc - aM
	C = aM
	ab = aa
	ac = Z
	goto z
W:
	V = 32
	goto X
Y:
	aE = 12
	X = *(*int32)(unsafe.Add(a, uint32(W+aE)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d+aE)))
	if bZ == 0 {
		n = X
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if uint32(X) < uint32(aF) {
		goto aj
	}
	aG = X
ak:
	n = aG
	goto b
aj:
	aG = aF
	goto ak
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	n = b1
	goto b
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	n = b2
	goto b
ab:
	aI = n
	goto ac
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aK = b6
	Z = b5
	goto ae
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aL = b9
	aa = b8
	goto ag
ah:
	cb = V | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cb)
	goto ai
A:
	ce = m.G1
	if ce == 2 {
		goto al
	}
	D = z
	ae = C
	af = B
am:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto an
	}
	aN = 0
ao:
	if base.B2i32(cm == 0)|base.B2i32(aN == 0) != 0 {
		goto ap
	}
	aP = D
aq:
	cw = m.G1
	if cw == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		H = z
		I = A
		J = B
		K = C
		L = ab
		N = c
		O = ac
		P = 2
		goto a
	}
	ah = aQ
	goto B
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	D = cj
	ae = ck
	af = cl
	goto am
as:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aO
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = D
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	aQ = 0
	goto f
an:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aN = ct
	goto ao
ap:
	aO = 0
	m.StepsLeft = b - 1
	cu = Fn5569(m, D, ae, af, aO)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto as
	}
	aP = cu
	goto aq
ar:
	aQ = aP
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	m.G0 = q + 16
	m.StepsLeft = b
	return c
E:
	*(*int32)(unsafe.Add(a, uint32(q))) = 64
	cJ = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = cJ
	goto F
G:
	aX = 0
	cL = m.G1
	if cL == 2 {
		goto at
	}
	aj = ai
	ak = 16925499
	F = q
	aY = aX
au:
	cU = m.G1
	if cU == 2 {
		goto av
	}
	aZ = aX
aw:
	c1 = m.G1
	if c1 == 0 {
		goto ax
	}
	am = aY
ay:
	c3 = m.G1
	a0 = 0
	if base.B2i32(c3 == a0)|base.B2i32(aZ == a0) != 0 {
		goto az
	}
aA:
	c6 = m.G1
	if c6 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = m.G1
	if dg == 1 {
		H = ai
		I = aS
		J = aT
		K = aU
		L = aV
		N = c
		O = aW
		P = 3
		goto a
	}
	goto H
at:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aj = cQ
	ak = cR
	F = cS
	aY = cT
	goto au
aC:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	goto g
av:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aZ = c0
	goto aw
ax:
	c2 = m.G0
	al = c2 - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = F
	am = al
	goto ay
az:
	m.StepsLeft = b - 1
	c4 = Fn5876(m, aj, ak, F)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aC
	}
	goto aA
aB:
	m.G0 = am + 16
	goto g
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5796(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a3, a4, a5, a6, a7, q, a8, a9, ba, bb, bc, c, an, x, r int32
	var ao, bd, be, bf, bg, bh, bi, bj, i, bk, bl, ap, bm, L, s, bn int32
	var N, aq, ar, bo, y, bp, as, z, bq, br, bs, bt, bu, A, bv, bw int32
	var bx, by, B, O, at, au, bz, bA, bB, bC, bD, bE, bF, av, bG, bH int32
	var bI, P, Q, bJ, aw, bK, bL, ax, bM, bN, bO, bP, bQ, bR, bS, C int32
	var bT, bU, bV, ay, bW, g, bX, az, bY, bZ, aA, R, d, S, aB, b0 int32
	var f, T, aC, aD, aE, U, aF, V, aG, W, aH, X, aI, Y, aJ, Z int32
	var aa, aK, b1, aL, b2, D, E, b3, aM, ab, b4, b5, aN, b6, t, b7 int32
	var u, b8, b9, aO, ca, cb, ac, cc, F, ad, ae, cd, af, ce, cf, cg int32
	var ch, ci, ag, cj, ck, cl, G, aP, aQ, cm, cn, co, cp, cq, cr, cs int32
	var ah, ct, cu, cv, H, ai, cw, aR, cx, cy, e, cz, cA, cB, aS, cC int32
	var cD, aT, cE, aU, aV, aW, cF, cG, cH, cI, cJ, cK, aj, cL, cM, cN int32
	var aX, cO, aY, ak, j, I, cP, cQ, J, cR, cS, K, cT, aZ, al, cU int32
	var cV, cW, v, cX, am, cY, a0, cZ, c0, a1, a2, c1, k, l, n, o int32
	var p, c2, c3, c4, c5, c6, c7, w, c8, c9, da int32
	h = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	an = h
	x = h
	r = h
	ao = h
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	i = h
i:
	bk = m.G1
	if bk == 0 {
		goto j
	}
	L = an
	s = ao
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	y = L
m:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(i == as) != 0 {
		goto n
	}
	g = r
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	D = y
	E = x
q:
	b3 = m.G1
	if D != 0 {
		goto r
	}
	aM = 1
s:
	if aM != 0 {
		goto t
	}
	u = D
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ac = E
y:
	cc = m.G1
	if cc == 0 {
		ak = u
		j = ac
		I = g
		goto b
	}
	F = u
	ad = ac
	ae = g
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	aY = ad
B:
	ak = F
	j = aY
	I = ae
b:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	J = c
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	K = ak
F:
	cT = m.G1
	if K != 0 {
		goto G
	}
	aZ = 1
H:
	if aZ != 0 {
		goto I
	}
	am = K
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	a1 = j
L:
	a2 = a1
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = a8
	an = a9
	x = bc
	r = bb
	ao = ba
	goto g
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = bj
	goto i
j:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	bm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	L = bm
	s = ap
	goto k
l:
	if L != 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(c)))
		y = bo << 3
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 1073741823 < uint32(N) {
		F = N
		ad = x
		ae = r
		goto z
	}
	aq = 1
	ar = N << (uint(aq) % 32)
	ak = ar
	j = ar | aq
	I = r
	goto b
n:
	z = 0
	bq = m.G1
	if bq == 2 {
		goto O
	}
	B = z
	O = y
	at = z
	au = z
P:
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	av = z
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	P = at
	Q = au
T:
	bJ = m.G1
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(av == aw) != 0 {
		goto U
	}
	ax = B
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		k = c
		l = y
		n = x
		o = r
		p = 0
		goto a
	}
	g = ay
	goto o
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bv
	O = bw
	at = by
	au = bx
	goto P
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	ay = 0
	goto c
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = bF
	goto R
S:
	bH = *(*int32)(unsafe.Add(a, _consts[16]))
	bI = *(*int32)(unsafe.Add(a, _consts[56]))
	P = bI
	Q = bH
	goto T
U:
	m.StepsLeft = b - 1
	bK = Fn3998(m, P, B, O, Q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto X
	}
	ax = bK
	goto V
W:
	ay = ax
	goto c
p:
	az = g + 12
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bY&32 != 0 {
		goto Y
	}
	aA = az
Z:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 0 {
		goto aa
	}
	aL = R
ab:
	b2 = *(*int32)(unsafe.Add(a, _consts[89]))
	D = b2
	E = aL
	goto q
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bZ
	goto Z
aa:
	d = aA + R<<3 - 8
	S = h
	aB = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = *(*int32)(unsafe.Add(a, uint32(S+b0)))
	T = f & 15
	if uint32(T) < 10 {
		goto ad
	}
	aC = T + 87
ae:
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(aC)
	aD = int32(uint32(f) >> 28)
	if uint32(f) < 2684354560 {
		goto af
	}
	aE = aD + 87
ag:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aE)
	U = int32(uint32(f)>>4) & 15
	if uint32(U) < 10 {
		goto ah
	}
	aF = U + 87
ai:
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(aF)
	V = int32(uint32(f)>>8) & 15
	if uint32(V) < 10 {
		goto aj
	}
	aG = V + 87
ak:
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(aG)
	W = int32(uint32(f)>>12) & 15
	if uint32(W) < 10 {
		goto al
	}
	aH = W + 87
am:
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(aH)
	X = int32(uint32(f)>>16) & 15
	if uint32(X) < 10 {
		goto an
	}
	aI = X + 87
ao:
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(aI)
	Y = int32(uint32(f)>>20) & 15
	if uint32(Y) < 10 {
		goto ap
	}
	aJ = Y + 87
aq:
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(aJ)
	Z = int32(uint32(f)>>24) & 15
	if uint32(Z) < 10 {
		goto ar
	}
	aa = Z + 87
as:
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(aa)
	aK = aB + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aK) < uint32(b1) {
		d = d - 8
		S = S + 4
		aB = aK
		goto ac
	}
	aL = aa
	goto ab
ad:
	aC = T | 48
	goto ae
af:
	aE = aD | 48
	goto ag
ah:
	aF = U | 48
	goto ai
aj:
	aG = V | 48
	goto ak
al:
	aH = W | 48
	goto am
an:
	aI = X | 48
	goto ao
ap:
	aJ = Y | 48
	goto aq
ar:
	aa = Z | 48
	goto as
r:
	aM = b3
	goto s
t:
	ab = D
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 1) != 0 {
		goto au
	}
	t = ab
av:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
ax:
	u = t
	goto u
au:
	m.StepsLeft = b - 1
	b5 = Fn4342(m, 16828271, 4)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b6 = m.G1
	if b6 == aN {
		k = c
		l = ab
		n = E
		o = g
		p = aN
		goto a
	}
	t = b5
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[89])) = t
	if t == 0 {
		ab = t
		goto at
	}
	goto ax
v:
	*(*int32)(unsafe.Add(a, uint32(s))) = 33
	goto w
x:
	aO = 1
	m.StepsLeft = b - 1
	ca = Fn5050(m, g, u, aO, s)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aO {
		k = c
		l = u
		n = E
		o = g
		p = 2
		goto a
	}
	ac = ca
	goto y
A:
	af = 0
	ce = m.G1
	if ce == 2 {
		goto ay
	}
	G = F
	aP = af
	aQ = af
az:
	cm = m.G1
	if cm == 2 {
		goto aA
	}
	ah = af
aB:
	ct = m.G1
	if ct == 0 {
		goto aC
	}
	H = aP
	ai = aQ
aD:
	cw = m.G1
	aR = 0
	if base.B2i32(cw == aR)|base.B2i32(ah == aR) != 0 {
		goto aE
	}
	e = H
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
aH:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ah == 1) != 0 {
		goto aI
	}
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		k = c
		l = F
		n = ad
		o = ae
		p = 3
		goto a
	}
	aY = aX
	goto B
ay:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	G = cj
	aP = cl
	aQ = ck
	goto az
e:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aW
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aX = 0
	goto d
aA:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ah = cs
	goto aB
aC:
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	H = cv
	ai = cu
	goto aD
aE:
	m.StepsLeft = b - 1
	cx = Fn1440(m, H, ai, 10, 20)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aV = H
		aW = 0
		goto e
	}
	e = cx
	goto aF
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cA&-253953 | 57344
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cC = m.G1
	if cC == aS {
		aV = e
		aW = aS
		goto e
	}
	goto aJ
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&16384 != 0 {
		goto aL
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = G
	aU = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aU
	aX = e
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT&-229377 | 32768
	aU = G
	goto aM
C:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	J = base.B2i32(cQ != 1)
	goto D
E:
	if J != 0 {
		a2 = j
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, _consts[90]))
	K = cS
	goto F
G:
	aZ = cT
	goto H
I:
	al = K
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 4) != 0 {
		goto aO
	}
	v = al
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
aR:
	am = v
	goto J
aO:
	m.StepsLeft = b - 1
	cV = Fn4342(m, 16884223, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = J
		l = al
		n = j
		o = I
		p = 4
		goto a
	}
	v = cV
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[90])) = v
	if v == 0 {
		al = v
		goto aN
	}
	goto aR
K:
	a0 = 0
	m.StepsLeft = b - 1
	cZ = Fn5050(m, j, am, a0, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = J
		l = am
		n = j
		o = I
		p = 5
		goto a
	}
	a1 = cZ
	goto L
N:
	m.G0 = s + 16
	m.StepsLeft = b
	return a2
}
func Fn5797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bP, bQ, bR, bS, bT, g, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, c, R, S, aF, aG, aH, T, al, am, G, H, b5, b6, b7 int32
	var b8, b9, ca, cb, h, cc, cd, aI, ce, aJ, A, B, x, cf, aK, aL int32
	var cg, ch, ci, cj, ck, U, cl, cm, cn, co, V, an, ao, aM, cp, cq int32
	var cr, cs, ct, cu, cv, aN, cw, cx, ap, cy, aO, cz, cA, aP, cB, cC int32
	var cD, cE, cF, cG, cH, W, cI, cJ, cK, aQ, cL, d, cM, aR, cN, X int32
	var e, cO, aS, cP, cQ, cR, cS, cT, aT, cU, cV, Y, aU, cW, cX, cY int32
	var cZ, c0, c1, c2, aV, c3, c4, aq, c5, aW, c6, c7, aX, c8, c9, da int32
	var db, dc, dd, de, aY, df, dg, dh, aZ, a0, di, f, dj, dk, Z, dl int32
	var a1, a2, a3, I, C, a4, J, a5, dm, dn, a6, K, D, a7, do, dp int32
	var ar, dq, dr, ds, dt, du, as, dv, dw, dx, aa, a8, a9, dy, dz, dA int32
	var dB, dC, dD, dE, at, dF, dG, dH, ab, au, dI, ba, dJ, dK, k, dL int32
	var dM, dN, bb, dO, dP, bc, dQ, bd, be, bf, dR, dS, dT, dU, dV, dW int32
	var av, dX, dY, dZ, bg, d0, bh, ac, d1, d2, d3, bi, d4, bj, ad, bk int32
	var bl, bm, bn, bo, bp, L, ae, y, z, d5, d6, N, bq, d7, d8, d9 int32
	var aw, ea, eb, ec, br, bs, ed, ee, ef, af, E, eg, bt, ax, ay, eh int32
	var ei, ej, F, ek, bu, bv, O, bw, el, bx, ag, P, em, by, bz, en int32
	var az, eo, ep, eq, er, es, aA, et, eu, ev, Q, bA, bB, ew, ex, ey int32
	var ez, eA, eB, eC, aB, eD, eE, eF, ah, aC, eG, bC, eH, eI, i, eJ int32
	var eK, eL, bD, eM, eN, bE, bF, aD, bG, eO, bH, bI, bJ, bK, eP, eQ int32
	var eR, eS, eT, eU, aE, eV, eW, eX, bL, eY, bM, ai, aj, eZ, e0, e1 int32
	var e2, ak, e3, e4, bN, bO, e5, e6, e7, e8, l, n, o, p, q, r int32
	var s, t, u, v, e9, fa, fb, fc, fd, fe, j, ff, fg, fh int32
	_ = e6
	w = 0
	bP = m.G1
	if bP == 2 {
		goto h
	}
	c = l0
	R = l1
	S = l2
	aF = w
	aG = w
	aH = w
	T = w
	al = w
	am = w
	G = w
	H = w
i:
	b5 = m.G1
	if b5 == 2 {
		goto j
	}
	h = w
k:
	cc = m.G1
	if cc == 0 {
		goto l
	}
	A = aF
	B = aG
	x = aH
m:
	cf = m.G1
	aK = 0
	if base.B2i32(cf == aK)|base.B2i32(h == aK) != 0 {
		goto n
	}
	d = al
o:
	cM = m.G1
	if cM == 0 {
		goto p
	}
	X = R
	e = am
q:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	f = T
s:
	dj = m.G1
	if dj == 0 {
		goto t
	}
	Z = X
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	a2 = Z
	a3 = B
	I = H
w:
	C = a2
	a4 = A
	J = a3
	a5 = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if dm == 0 {
		goto y
	}
	K = a4
	D = a5
z:
	a7 = 1
	do = m.G1
	if do|D == 0 {
		ac = K<<(uint(a7)%32) | a7
		goto A
	}
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	bh = K
C:
	ac = bh
A:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	bi = ac
E:
	d4 = m.G1
	if d4 == 0 {
		goto F
	}
	bm = C
	bn = bi
	bo = J
G:
	bp = bm
	L = bn
	ae = bo
	y = D
	z = I
H:
	d5 = m.G1
	d6 = m.G1
	if d6 != 0 {
		goto I
	}
	N = base.B2i32(S == 0)
J:
	if N != 0 {
		goto K
	}
	bq = 1
L:
	if bq != 0 {
		goto M
	}
	bs = N
N:
	ed = m.G1
	if ed == 0 {
		goto O
	}
	af = bs
	E = ae
P:
	eg = m.G1
	if af != 0 {
		goto Q
	}
	bt = 1
R:
	if bt != 0 {
		goto S
	}
	O = af
	bw = L
T:
	el = m.G1
	if el == 0 {
		goto U
	}
	ag = c
	P = bw
V:
	em = m.G1
	if em|ag == 0 {
		goto W
	}
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
	bM = P
Y:
	ai = ag
	aj = bM
Z:
	eZ = m.G1
	if eZ == 0 {
		goto aa
	}
ab:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 8) != 0 {
		goto ac
	}
	ak = O
ad:
	e3 = m.G1
	e4 = m.G1
	if e4 != 0 {
		goto ae
	}
	bN = base.B2i32(S == 0)
af:
	if bN != 0 {
		goto ag
	}
	bO = 1
ah:
	if bO != 0 {
		goto ai
	}
aj:
	e8 = m.G1
	if e8 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 44
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bU
	R = b4
	S = bV
	aF = bW
	aG = bX
	aH = bY
	T = bZ
	al = b0
	am = b1
	G = b3
	H = b2
	goto i
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = v
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = t
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 44
	m.StepsLeft = b
	return 0
j:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	h = cb
	goto k
l:
	cd = m.G0
	aI = cd - 16
	m.G0 = aI
	ce = *(*int32)(unsafe.Add(a, uint32(c+184)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c+180)))
	A = ce - aJ
	B = aJ
	x = aI
	goto m
n:
	aL = 0
	cg = m.G1
	if cg == 2 {
		goto al
	}
	V = B
	an = A
	ao = R
	aM = aL
am:
	cp = m.G1
	if cp == 2 {
		goto an
	}
	aN = aL
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	ap = aM
aq:
	cy = m.G1
	aO = 0
	if base.B2i32(cy == aO)|base.B2i32(aN == aO) != 0 {
		goto ar
	}
	aP = V
as:
	cB = m.G1
	if cB == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cL = m.G1
	if cL == 1 {
		l = c
		n = R
		o = A
		p = B
		q = T
		r = al
		s = am
		t = G
		u = H
		v = 0
		goto a
	}
	d = aQ
	goto o
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	cm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	co = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = cl
	an = cm
	ao = cn
	aM = co
	goto am
au:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ap
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aQ = 0
	goto b
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aN = cv
	goto ao
ap:
	cx = *(*int32)(unsafe.Add(a, _consts[56]))
	ap = cx
	goto aq
ar:
	m.StepsLeft = b - 1
	cz = Fn3998(m, ap, V, an, ao)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto au
	}
	aP = cz
	goto as
at:
	aQ = aP
	goto b
p:
	aR = c + 336
	cN = *(*int32)(unsafe.Add(a, uint32(aR)))
	X = cN
	e = aR
	goto q
r:
	aS = 0
	cP = m.G1
	if cP == 2 {
		goto av
	}
	Y = X
	aU = aS
aw:
	cW = m.G1
	if cW == 2 {
		goto ax
	}
	aV = aS
ay:
	c3 = m.G1
	if c3 == 0 {
		goto az
	}
	aq = aU
aA:
	c5 = m.G1
	aW = 0
	if base.B2i32(c5 == aW)|base.B2i32(aV == aW) != 0 {
		goto aB
	}
	aX = Y
aC:
	c8 = m.G1
	if c8 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = 1
	di = m.G1
	if di == a0 {
		l = c
		n = X
		o = A
		p = B
		q = T
		r = d
		s = e
		t = G
		u = H
		v = a0
		goto a
	}
	f = aZ
	goto s
av:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aT)))
	cV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Y = cU
	aU = cV
	goto aw
aE:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = Y
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aq
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	aZ = 0
	goto c
ax:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aV = c2
	goto ay
az:
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = c4
	goto aA
aB:
	m.StepsLeft = b - 1
	c6 = Fn169(m, aq, Y)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aE
	}
	aX = c6
	goto aC
aD:
	aZ = aX
	goto c
t:
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = base.B2i32(dk == 0)
	goto u
v:
	if Z != 0 {
		bp = Z
		L = A
		ae = B
		y = G
		z = H
		goto H
	}
	a1 = 0
	a2 = a1
	a3 = a1
	I = c + 344
	goto w
y:
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = *(*int32)(unsafe.Add(a, uint32(dn+C)))
	K = a6
	D = base.B2i32(1073741823 < uint32(a6))
	goto z
B:
	ar = 0
	dq = m.G1
	if dq == 2 {
		goto aF
	}
	aa = K
	a8 = ar
	a9 = ar
aG:
	dy = m.G1
	if dy == 2 {
		goto aH
	}
	at = ar
aI:
	dF = m.G1
	if dF == 0 {
		goto aJ
	}
	ab = a8
	au = a9
aK:
	dI = m.G1
	ba = 0
	if base.B2i32(dI == ba)|base.B2i32(at == ba) != 0 {
		goto aL
	}
	k = ab
aM:
	dL = m.G1
	if dL == 0 {
		goto aN
	}
aO:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
aQ:
	dP = m.G1
	if dP == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d0 = m.G1
	if d0 == 1 {
		l = c
		n = C
		o = K
		p = J
		q = f
		r = d
		s = e
		t = D
		u = I
		v = 2
		goto a
	}
	bh = bg
	goto C
aF:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(as)))
	dw = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aa = dv
	a8 = dx
	a9 = dw
	goto aG
e:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bf
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aa
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bg = 0
	goto d
aH:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	at = dE
	goto aI
aJ:
	dG = *(*int32)(unsafe.Add(a, _consts[5]))
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = dH
	au = dG
	goto aK
aL:
	m.StepsLeft = b - 1
	dJ = Fn1440(m, ab, au, 10, 20)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		be = ab
		bf = 0
		goto e
	}
	k = dJ
	goto aM
aN:
	dM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = dM&-253953 | 57344
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4765(m, k)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dO = m.G1
	if dO == bb {
		be = k
		bf = bb
		goto e
	}
	goto aQ
aR:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if bc&16384 != 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aa
	bd = 1
aT:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bd
	bg = k
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(k))) = bc&-229377 | 32768
	bd = aa
	goto aT
D:
	m.StepsLeft = b - 1
	d2 = Fn183(m, f, ac)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		l = c
		n = C
		o = ac
		p = J
		q = f
		r = d
		s = e
		t = D
		u = I
		v = 3
		goto a
	}
	bi = d2
	goto E
F:
	bj = C + 4
	ad = J + 1
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = base.B2i32(uint32(ad) < uint32(bk))
	if uint32(ad) < uint32(bk) {
		C = bj
		a4 = bl
		J = ad
		a5 = D
		goto x
	}
	bm = bj
	bn = bl
	bo = ad
	goto G
I:
	N = bp
	goto J
K:
	bq = d5
	goto L
M:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 4) != 0 {
		goto aU
	}
	aw = N
aV:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 5) != 0 {
		goto aW
	}
	br = aw
aX:
	bs = br
	goto N
aU:
	m.StepsLeft = b - 1
	d8 = Fn2812(m, d)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		l = c
		n = N
		o = L
		p = ae
		q = f
		r = d
		s = e
		t = y
		u = z
		v = 4
		goto a
	}
	aw = d8
	goto aV
aW:
	m.StepsLeft = b - 1
	eb = Fn2812(m, f)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		l = c
		n = aw
		o = L
		p = ae
		q = f
		r = d
		s = e
		t = y
		u = z
		v = 5
		goto a
	}
	br = eb
	goto aX
O:
	ee = *(*int32)(unsafe.Add(a, _consts[91]))
	ef = *(*int32)(unsafe.Add(a, _consts[92]))
	af = ef
	E = ee
	goto P
Q:
	bt = eg
	goto R
S:
	ax = af
	ay = L
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 6) != 0 {
		goto aZ
	}
	F = ax
a0:
	ek = m.G1
	if ek == 0 {
		goto a1
	}
	bv = ay
a2:
	O = F
	bw = bv
	goto T
aZ:
	m.StepsLeft = b - 1
	ei = Fn4342(m, 16808430, 3)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		l = c
		n = ax
		o = ay
		p = E
		q = f
		r = d
		s = e
		t = y
		u = z
		v = 6
		goto a
	}
	F = ei
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[92])) = F
	bu = base.B2i32(F == 0)
	if F == 0 {
		ax = F
		ay = bu
		goto aY
	}
	bv = bu
	goto a2
U:
	bx = *(*int32)(unsafe.Add(a, uint32(c+364)))
	ag = base.B2i32(bx+1073741824 < 0)
	P = bx
	goto V
W:
	by = 1
	bz = P << (uint(by) % 32)
	ai = bz
	aj = bz | by
	goto Z
X:
	az = 0
	eo = m.G1
	if eo == 2 {
		goto a3
	}
	Q = P
	bA = az
	bB = az
a4:
	ew = m.G1
	if ew == 2 {
		goto a5
	}
	aB = az
a6:
	eD = m.G1
	if eD == 0 {
		goto a7
	}
	ah = bA
	aC = bB
a8:
	eG = m.G1
	bC = 0
	if base.B2i32(eG == bC)|base.B2i32(aB == bC) != 0 {
		goto a9
	}
	i = ah
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
bc:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aB == 1) != 0 {
		goto bd
	}
be:
	eN = m.G1
	if eN == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eY = m.G1
	if eY == 1 {
		l = ag
		n = O
		o = P
		p = E
		q = f
		r = d
		s = e
		t = y
		u = z
		v = 7
		goto a
	}
	bM = bL
	goto Y
a3:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(aA)))
	eu = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Q = et
	bA = ev
	bB = eu
	goto a4
g:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bK
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 12
	bL = 0
	goto f
a5:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aB = eC
	goto a6
a7:
	eE = *(*int32)(unsafe.Add(a, _consts[5]))
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = eF
	aC = eE
	goto a8
a9:
	m.StepsLeft = b - 1
	eH = Fn1440(m, ah, aC, 10, 20)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bJ = ah
		bK = 0
		goto g
	}
	i = eH
	goto ba
bb:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = eK&-253953 | 57344
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4765(m, i)
	a = m.M
	b = m.StepsLeft
	bD = 1
	eM = m.G1
	if eM == bD {
		bJ = i
		bK = bD
		goto g
	}
	goto be
bf:
	bE = Q >> 31
	bF = bE ^ Q - bE
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD&16384 != 0 {
		goto bg
	}
	eO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bF
	bH = aD
	bI = 1
bh:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bI
	if Q < 0 {
		goto bi
	}
bj:
	bL = i
	goto f
bg:
	bG = aD&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	bH = bG
	bI = bF
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(i))) = bH & -8193
	goto bj
aa:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	goto ab
ac:
	m.StepsLeft = b - 1
	e1 = Fn5050(m, E, O, 3, x)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		l = ai
		n = O
		o = aj
		p = E
		q = f
		r = d
		s = e
		t = y
		u = z
		v = 8
		goto a
	}
	ak = e1
	goto ad
ae:
	bN = ai
	goto af
ag:
	bO = e3
	goto ah
ai:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(h == 9) != 0 {
		goto bk
	}
bl:
	goto aj
bk:
	m.StepsLeft = b - 1
	e6 = Fn2812(m, ak)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		l = ai
		n = ak
		o = aj
		p = E
		q = f
		r = d
		s = e
		t = y
		u = z
		v = 9
		goto a
	}
	goto bl
ak:
	m.G0 = x + 16
	m.StepsLeft = b
	return ak
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	g := m.StepsLeft
	a := m.M
	var w, h, b, x, as, y, at, z, au, A, B, av, C, aw, D, E int32
	var ax, F, ay, G, H, az, I, aA, J, K, aB, L, aC, N, O, aD int32
	var P, aE, Q, R, aF, S, aG, T, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, n, o, U, V, W, d, p int32
	var q, r, X, s, t, Y, Z, aa, ab, ac, aY, ad, ae, i, af, j int32
	var aZ, ag, ah, a0, u, a1, ai, a2, a3, k, a4, a5, a6, a7, v, aj int32
	var ak, e, f, al, l, a8, a9, am, c, ba, bb, an, bc, bd, ao, be int32
	var bf, bg, bh, ap, bi, bj, aq, bk, bl, ar, bm, bn int32
	if l0|l1 == 0 {
		w = 0
		n = w
		o = w
	} else {
		h = 2
		b = 60
		x = l0 << (uint(h) % 32) & b
		as = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
		y = int32(uint32(l1)>>(uint(h)%32)) & b
		at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[94])))
		z = int32(uint32(l0)>>(uint(h)%32)) & b
		au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
		A = 6
		B = int32(uint32(l1)>>(uint(A)%32)) & b
		av = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
		C = int32(uint32(l0)>>(uint(A)%32)) & b
		aw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
		D = 10
		E = int32(uint32(l1)>>(uint(D)%32)) & b
		ax = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
		F = int32(uint32(l0)>>(uint(D)%32)) & b
		ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
		G = 14
		H = int32(uint32(l1)>>(uint(G)%32)) & b
		az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[100])))
		I = int32(uint32(l0)>>(uint(G)%32)) & b
		aA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
		J = 18
		K = int32(uint32(l1)>>(uint(J)%32)) & b
		aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
		L = int32(uint32(l0)>>(uint(J)%32)) & b
		aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[103])))
		N = 22
		O = int32(uint32(l1)>>(uint(N)%32)) & b
		aD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104])))
		P = int32(uint32(l0)>>(uint(N)%32)) & b
		aE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[105])))
		Q = 26
		R = int32(uint32(l0)>>(uint(Q)%32)) & b
		aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
		S = int32(uint32(l1)>>(uint(Q)%32)) & b
		aG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[107])))
		T = l1 << (uint(h) % 32) & b
		aH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[108])))
		aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[109])))
		aJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[110])))
		aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
		aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112])))
		aM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
		aN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
		aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
		aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
		aQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
		aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[118])))
		aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
		aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
		aU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[121])))
		aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
		aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
		aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
		n = as | (at | (au | (av | (aw | (ax | (ay | (az | (aA | (aB | (aC | (aD | (aE | (aF | aG))))))))))))) | aH
		o = aI | (aJ | (aK | (aL | (aM | (aN | (aO | (aP | (aQ | (aR | (aS | (aT | (aU | (aV | (aW | aX))))))))))))))
	}
	if l4 != 0 {
		U = n
		V = o
		W = l4
		for {
			g--
			if g < 0 {
				g = base.StepsOut(m, g)
			}
			p = U
			r = 0
			s = V
			d = p
			q = r
			X = s
			for {
				g--
				if g < 0 {
					g = base.StepsOut(m, g)
				}
				t = 63
				Y = 4032
				Z = 16515072
				aa = 258048
				ab = int32(uint32(d)>>15)&t | (int32(uint32(d)>>13)&Y | (base.I32_rotl(d, int32(23))&Z | int32(uint32(d)>>11)&aa))
				ac = l6 + q
				aY = *(*int32)(unsafe.Add(a, uint32(ac)))
				ad = d<<1&62 | (d<<3&Y | (d<<7&Z | (d<<5&aa | int32(uint32(d)>>31))))
				ae = (ab ^ ad) & l5
				i = ab ^ aY ^ ae
				af = 10
				j = 252
				aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(af)%32))&j)+uint32(_consts[125])))
				ag = 16
				ah = 65532
				a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(ag)%32))&ah)+uint32(_consts[126])))
				u = 4
				a1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(u)%32))&j)+uint32(_consts[127])))
				ai = 2
				a2 = *(*int32)(unsafe.Add(a, uint32(i&t<<(uint(ai)%32))+uint32(_consts[128])))
				a3 = *(*int32)(unsafe.Add(a, uint32(ac - -64)))
				k = ad ^ a3 ^ ae
				a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(ag)%32))&ah)+uint32(_consts[129])))
				a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(af)%32))&j)+uint32(_consts[130])))
				a6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(u)%32))&j)+uint32(_consts[131])))
				a7 = *(*int32)(unsafe.Add(a, uint32(k&t<<(uint(ai)%32))+uint32(_consts[132])))
				v = aZ | a0 | a1 | a2 | a4 | a5 | a6 | a7 ^ X
				aj = q + u
				if aj != 64 {
					p = v
					r = aj
					s = d
					d = p
					q = r
					X = s
					continue
				}
				break
				break
			}
			ak = W - 1
			if ak != 0 {
				U = d
				V = v
				W = ak
				continue
			}
			break
			break
		}
		e = d
		f = v
	} else {
		e = n
		f = o
	}
	al = 15
	l = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(e&al<<(uint(l)%32))+uint32(_consts[133])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f&al<<(uint(l)%32))+uint32(_consts[134])))
	am = 6
	c = 60
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(am)%32))&c)+uint32(_consts[135])))
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(am)%32))&c)+uint32(_consts[136])))
	an = 14
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(an)%32))&c)+uint32(_consts[137])))
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(an)%32))&c)+uint32(_consts[138])))
	ao = 22
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ao)%32))&c)+uint32(_consts[139])))
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ao)%32))&c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8 | (a9 | (ba | (bb | (bc | (bd | (be | bf))))))
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(l)%32))&c)+uint32(_consts[133])))
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(l)%32))&c)+uint32(_consts[134])))
	ap = 10
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ap)%32))&c)+uint32(_consts[135])))
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ap)%32))&c)+uint32(_consts[136])))
	aq = 18
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(aq)%32))&c)+uint32(_consts[137])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(aq)%32))&c)+uint32(_consts[138])))
	ar = 26
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ar)%32))&c)+uint32(_consts[139])))
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ar)%32))&c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bg | (bh | (bi | (bj | (bk | (bl | (bm | bn))))))
	m.StepsLeft = g
	return
}
