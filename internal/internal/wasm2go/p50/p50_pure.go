package p50

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p40"
	"math"
	"unsafe"
)

func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bv, bw, bx, by, bz, l, bA, bB, bC, bD, bE, bF, bG, u, g int32
	var v, aJ, aK, aL, aM, bH, bI, bJ, bK, bL, bM, bN, i, bO, bP, aN int32
	var ag, bQ, aO, e, j, I, k, bR, ah, bS, J, ai, bT, aP, bU, bV int32
	var aj, ak, bW, aQ, c, d, bX, K, L, bY, aR, al, bZ, A, b0, b1 int32
	var b2, b3, b4, B, b5, b6, b7, b8, b9, f, aS, aT, am, an, ca, cb int32
	var cc, cd, ce, cf, cg, N, ch, aU, O, P, ci, aV, cj, aW, ck, cl int32
	var h, cm, Q, ao, R, S, cn, aX, aY, T, U, co, aZ, cp, cq, a0 int32
	var cr, a1, ap, cs, ct, a2, cu, a3, a4, aq, ar, cv, cw, cx, cy, a5 int32
	var n, cz, as, at, au, av, aw, cA, cB, cC, cD, cE, cF, C, cG, cH int32
	var cI, a6, cJ, V, cK, cL, cM, W, cN, cO, cP, cQ, cR, ax, ay, X int32
	var D, cS, cT, cU, cV, cW, az, a7, a8, Y, a9, cX, ba, Z, aA, cY int32
	var cZ, c0, c1, bb, bc, E, c2, bd, aa, c3, be, bf, bg, bh, aB, bi int32
	var bj, bk, bl, bm, bn, bo, bp, w, bq, br, c4, x, bs, ab, c5, bt int32
	var ac, aC, c6, aD, aE, c7, c8, aF, c9, bu, aG, aH, aI, da, db, ad int32
	var ae, dc, dd, de, y, F, G, H, df, dg, dh, o, p, q, r, s int32
	var di, dj, dk, dl, dm, dn, t, do, dp, dq int32
	var af int64
	z = 0
	bv = m.G1
	if bv == 2 {
		goto l
	}
	u = l0
	g = l1
	v = l2
	aJ = z
	aK = z
	aL = z
	aM = z
m:
	bH = m.G1
	if bH == 2 {
		goto n
	}
	i = z
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	e = aJ
	j = aK
	I = aL
	k = aM
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	J = u
	ai = I
s:
	bT = m.G1
	aP = 0
	if base.B2i32(bT == aP)|base.B2i32(i == aP) != 0 {
		goto t
	}
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	aj = J
	ak = ai
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	aQ = ak
y:
	c = aj
	d = aQ
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	L = g
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	al = L
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
F:
	V = al
e:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
H:
	cM = m.G1
	if cM == 0 {
		goto I
	}
	X = V
	D = e
J:
	cS = m.G1
	if cS == 0 {
		goto K
	}
	Z = X
	aA = D
L:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 3) != 0 {
		goto M
	}
N:
	c0 = m.G1
	if c0 == 0 {
		goto O
	}
	bb = aA
P:
	bc = Z
	E = bb
Q:
	c2 = m.G1
	if c2 == 0 {
		goto R
	}
	ac = bc
	aC = E
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	aE = ac
U:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
W:
	aF = aE
f:
	c9 = m.G1
	if c9 == 0 {
		goto X
	}
	bu = c
	aG = aF
	aH = aC
	aI = d
Y:
	da = m.G1
	if da == 0 {
		goto Z
	}
	ad = bu
	ae = aG
aa:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
ac:
	de = m.G1
	if de == 0 {
		goto ad
	}
	y = ad
	F = ae
	G = aH
	H = aI
c:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	m.StepsLeft = b
	return
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+24))
	u = bA
	g = bB
	v = bC
	aJ = bD
	aK = bG
	aL = bE
	aM = bF
	goto m
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = s
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = j
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 28
	m.StepsLeft = b
	return
n:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	i = bN
	goto o
p:
	bP = m.G0
	aN = bP - 32
	m.G0 = aN
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if ag&8192 != 0 {
		goto ah
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u+8)))
	aO = bQ
ai:
	e = ag
	j = aO
	I = base.B2i32(0 <= g)
	k = aN
	goto q
ah:
	aO = int32(uint32(ag)>>15) & 127
	goto ai
r:
	if I != 0 {
		aj = u
		ak = I
		goto w
	}
	ah = g + j
	if 0 <= ah {
		c = u
		d = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0 - j
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	J = bS
	ai = ah
	goto s
t:
	m.StepsLeft = b - 1
	Fn1016(m, J, 16855032, k)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = J
		p = g
		q = e
		r = ai
		s = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 536870911 <= uint32(g) {
		bu = aj
		aG = g
		aH = e
		aI = ak
		goto Y
	}
	aQ = g
	goto y
A:
	if c == 0 {
		y = c
		F = g
		G = e
		H = d
		goto c
	}
	if c&3 != 0 {
		y = c
		F = g
		G = e
		H = d
		goto c
	}
	K = e & 31
	if K == 27 {
		y = c
		F = K
		G = e
		H = d
		goto c
	}
	if e&2048 != 0 {
		y = c
		F = K
		G = e
		H = d
		goto c
	}
	L = base.B2i32(K != 5)
	goto B
C:
	if L != 0 {
		V = L
		goto e
	}
	aR = base.B2i32(e&49152 == 0)
	if e&49152 == 0 {
		V = aR
		goto e
	}
	al = aR
	goto D
E:
	A = 0
	b0 = m.G1
	if b0 == 2 {
		goto aj
	}
	f = c
	aS = A
	aT = A
	am = A
	an = A
ak:
	ca = m.G1
	if ca == 2 {
		goto al
	}
	N = A
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
	O = aS
	P = aT
ao:
	ci = m.G1
	if P != 0 {
		goto ap
	}
	aV = 1
aq:
	if aV == 0 {
		n = O
		goto b
	}
	cj = m.G1
	aW = 0
	if base.B2i32(cj == aW)|base.B2i32(N == aW) != 0 {
		goto ar
	}
as:
	cl = m.G1
	if cl == 0 {
		goto at
	}
	Q = O
	ao = P
	R = am
	S = an
au:
	cn = m.G1
	if cn == 0 {
		goto av
	}
	T = Q
	U = ao
aw:
	co = m.G1
	if U != 0 {
		goto ax
	}
	aZ = 1
ay:
	if aZ != 0 {
		goto az
	}
	ap = T
aA:
	cs = m.G1
	if cs == 0 {
		goto aB
	}
	a3 = ap
	a4 = U
aC:
	aq = a3
	ar = a4
aD:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(N == 2) != 0 {
		goto aE
	}
aF:
	cx = m.G1
	if cx == 0 {
		goto aG
	}
	a5 = aq
aH:
	n = a5
b:
	cz = m.G1
	if cz == 0 {
		goto aI
	}
g:
	a6 = 1
	cJ = m.G1
	if cJ == a6 {
		o = c
		p = al
		q = e
		r = d
		s = a6
		goto a
	}
	goto F
aj:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = b5
	aS = b9
	aT = b6
	am = b8
	an = b7
	goto ak
d:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aw
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = au
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 20
	goto g
al:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	N = cg
	goto am
an:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	O = aU
	P = base.B2i32(aU&1074321408 == 0)
	goto ao
ap:
	aV = ci
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3983(m, f)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		as = O
		at = P
		au = am
		av = an
		aw = 0
		goto d
	}
	goto as
at:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h&8192 == 0 {
		n = h
		goto b
	}
	if h&1073745920 == 0 {
		n = h
		goto b
	}
	if f == 0 {
		n = h
		goto b
	}
	if f&3 != 0 {
		n = h
		goto b
	}
	if h&31 == 27 {
		n = h
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Q = h
	ao = 1
	R = base.B2i32(uint32(h&532676608) < 12582912)
	S = cm
	goto au
av:
	if R != 0 {
		aq = Q
		ar = ao
		goto aD
	}
	aX = 127
	aY = int32(uint32(Q)>>22) & aX
	T = aY
	U = base.B2i32(aY != aX)
	goto aw
ax:
	aZ = co
	goto ay
az:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(N == 1) != 0 {
		goto aJ
	}
	a1 = T
aK:
	ap = a1
	goto aA
aJ:
	m.StepsLeft = b - 1
	cq = Fn604(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cr = m.G1
	if cr == a0 {
		as = T
		at = U
		au = R
		av = S
		aw = a0
		goto d
	}
	a1 = cq
	goto aK
aB:
	m.StepsLeft = b - 1
	ct = Fn611(m, ap)
	a = m.M
	b = m.StepsLeft
	a2 = ct + 12
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = a2
	a4 = cu
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn3975(m, f, S, 0, ar)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		as = aq
		at = ar
		au = R
		av = S
		aw = 2
		goto d
	}
	goto aF
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = cy
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(f))) = n & -3145729
	goto g
G:
	m.StepsLeft = b - 1
	Fn164(m, c)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		o = c
		p = V
		q = e
		r = d
		s = 2
		goto a
	}
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&8192 != 0 {
		goto aL
	}
	if W&16777216 != 0 {
		goto aM
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ax = cR
	ay = W
h:
	X = base.B2i32(d < ax)
	D = ay
	goto J
aL:
	cN = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(cN))))
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = int32(uint32(cO-8) >> 2)
	ay = cP
	goto h
aM:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ax = cQ
	ay = W
	goto h
K:
	if X != 0 {
		bc = X
		E = D
		goto Q
	}
	if D&8192 != 0 {
		goto aN
	}
	if D&16777216 != 0 {
		goto aO
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	az = cW
i:
	a7 = base.I32_div_s(az, int32(2))
	a8 = 16
	if a8 < a7 {
		goto aP
	}
	Y = a8
aQ:
	a9 = 536870911 - d
	cX = base.I32_div_s(a9, int32(2))
	if Y < a9 {
		goto aR
	}
	ba = cX
aS:
	Z = d + ba
	aA = Y
	goto L
aN:
	cT = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	az = int32(uint32(cU-8) >> 2)
	goto i
aO:
	cV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = cV
	goto i
aP:
	Y = a7
	goto aQ
aR:
	ba = Y
	goto aS
M:
	m.StepsLeft = b - 1
	Fn182(m, c, Z)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		o = c
		p = Z
		q = aA
		r = d
		s = 3
		goto a
	}
	goto N
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = c1
	goto P
R:
	if d <= j {
		x = E
		goto j
	}
	bd = d - j
	aa = bd + 1
	if E&8192 != 0 {
		goto aT
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	be = c3
aU:
	if aa == 0 {
		x = E
		goto j
	}
	bf = be + j<<2
	bg = aa & 7
	if bg != 0 {
		goto aV
	}
	bn = aa
	bo = bf
aW:
	if 7 <= uint32(bd) {
		goto aX
	}
aY:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	x = c4
j:
	if d < j {
		ab = x
		goto k
	}
	if x&8192 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d + 1
	ab = x
k:
	if ab&8192 != 0 {
		goto a0
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bt = c5
a1:
	*(*int32)(unsafe.Add(a, uint32(bt+d<<2))) = v
	ac = base.B2i32(v == 0)
	aC = ab
	goto S
aT:
	be = c + 8
	goto aU
aV:
	bh = aa
	aB = bf
	bi = bg
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 2
	bj = aB + 4
	bk = 1
	bl = bh - bk
	bm = bi - bk
	if bm != 0 {
		bh = bl
		aB = bj
		bi = bm
		goto a2
	}
	bn = bl
	bo = bj
	goto aW
aX:
	bp = bn
	w = bo
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 8589934594
	*(*int64)(unsafe.Add(a, uint32(w))) = af
	*(*int64)(unsafe.Add(a, uint32(w+24))) = af
	*(*int64)(unsafe.Add(a, uint32(w+16))) = af
	bq = 8
	*(*int64)(unsafe.Add(a, uint32(w+bq))) = af
	br = bp - bq
	if br != 0 {
		bp = br
		w = w + 32
		goto a3
	}
	goto aY
aZ:
	bs = d<<15 + 32768 | x&-4161537
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	ab = bs
	goto k
a0:
	bt = c + 8
	goto a1
T:
	if ac != 0 {
		aF = ac
		goto f
	}
	aD = v & 3
	if aD != 0 {
		aF = aD
		goto f
	}
	aE = aD
	goto U
V:
	m.StepsLeft = b - 1
	Fn1499(m, c, v)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		o = c
		p = aE
		q = aC
		r = d
		s = 4
		goto a
	}
	goto W
X:
	m.G0 = k + 32
	m.StepsLeft = b
	return
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aG
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = db
	ae = k + 16
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1016(m, ad, 16833171, ae)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		o = ad
		p = ae
		q = aH
		r = aI
		s = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn1119(m, y)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		o = y
		p = F
		q = G
		r = H
		s = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b4, b5, b6, b7, b8, j, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, o, k, c, bh, ae, bi, J, d, e, f, cj, ck, cl, cm, cn int32
	var co, cp, p, cq, cr, bj, K, g, cs, L, af, aG, N, F, G, ct int32
	var bk, aH, cu, bl, O, cv, cw, cx, cy, cz, P, cA, cB, cC, cD, cE int32
	var h, bm, bn, aI, aJ, cF, cG, cH, cI, cJ, cK, cL, ag, cM, bo, ah int32
	var ai, cN, bp, cO, bq, cP, cQ, l, cR, aj, aK, ak, al, cS, br, bs int32
	var am, an, cT, bt, cU, cV, bu, cW, bv, aL, cX, cY, bw, cZ, bx, by int32
	var aM, aN, c0, c1, c2, c3, bz, D, c4, aO, aP, aQ, aR, aS, c5, c6 int32
	var c7, c8, c9, da, Q, db, dc, dd, de, aT, df, R, dg, dh, ao, di int32
	var dj, bA, dk, r, dl, bB, bC, dm, aU, ap, S, T, dn, bD, bE, bF int32
	var do, bG, dp, dq, bH, aq, ar, aV, aW, dr, ds, aX, aY, aZ, a0, dt int32
	var E, as, bI, at, au, du, bJ, a1, dv, dw, dx, i, dy, s, U, H int32
	var bK, a2, a3, a4, dz, dA, av, dB, dC, dD, t, dE, bL, bM, dF, a5 int32
	var I, aw, V, dG, bN, dH, bO, dI, dJ, bP, ax, ay, a6, dK, dL, bQ int32
	var az, aA, dM, bR, bS, bT, a7, bU, bV, bW, dN, bX, bY, dO, a8, aB int32
	var aC, aD, dP, bZ, dQ, b0, dR, b1, aE, aF, dS, dT, b2, b3, dU, a9 int32
	var ba, bb, bc, bd, be, bf, bg, dV, W, X, Y, Z, aa, ab, ac, ad int32
	var dW, dX, dY, u, v, w, x, y, z, A, B, C, dZ, d0, d1, d2 int32
	var d3, d4, n, d5, d6, d7 int32
	q = 0
	b4 = m.G1
	if b4 == 2 {
		goto h
	}
	o = l0
	k = l1
	c = l2
	bh = q
	ae = q
	bi = q
	J = q
	d = q
	e = q
	f = q
i:
	cj = m.G1
	if cj == 2 {
		goto j
	}
	p = q
k:
	cq = m.G1
	if cq == 0 {
		goto l
	}
	K = bh
	g = bi
m:
	cs = m.G1
	if cs == 0 {
		goto n
	}
	N = K
	F = ae
	G = J
o:
	ct = m.G1
	if ct == 0 {
		goto p
	}
	aH = N
q:
	cu = m.G1
	bl = 0
	if base.B2i32(cu == bl)|base.B2i32(p == bl) != 0 {
		goto r
	}
s:
	aT = aH
e:
	df = m.G1
	if df != 0 {
		goto t
	}
	R = base.B2i32(o != 1)
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	ao = o
w:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	r = k
y:
	dl = m.G1
	if dl == 0 {
		goto z
	}
	ap = ao
	S = R
	T = F
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	aq = ap
	ar = r
	aV = T
	aW = G
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
E:
	aX = aq
	aY = ar
	aZ = aV
	a0 = aW
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	E = aX
	as = aY
	bI = S
	at = aZ
	au = a0
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	a1 = bI
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
	i = au
L:
	dy = m.G1
	if dy != 0 {
		goto M
	}
	s = i + 8
N:
	U = E
	H = as
	bK = a1
	a2 = at
	a3 = e
	a4 = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = m.G1
	if dz == 0 {
		goto P
	}
	av = bK
Q:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(p == 4) != 0 {
		goto R
	}
	t = av
S:
	dE = m.G1
	if dE == 0 {
		goto T
	}
	I = a2
	aw = a3
	V = a4
U:
	dG = m.G1
	if dG == 0 {
		goto V
	}
	ax = t
	ay = aw
	a6 = V
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(p == 5) != 0 {
		goto X
	}
Y:
	bQ = ax
	az = ay
	aA = a6
Z:
	dM = m.G1
	if dM == 0 {
		goto aa
	}
	bU = U
	bV = H
	bW = bQ
ab:
	dN = m.G1
	if dN == 0 {
		goto ac
	}
	aB = bU
	aC = bV
	aD = bW
ad:
	dP = m.G1
	if dP == 0 {
		goto ae
	}
	aE = I
	aF = s
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(p == 6) != 0 {
		goto ag
	}
ah:
	b2 = aE
	b3 = aF
ai:
	dU = m.G1
	if dU == 0 {
		goto aj
	}
ak:
	a9 = aB
	ba = aC
	bb = aD
	bc = b2
	bd = i
	be = b3
	bf = az
	bg = aA
f:
	dV = m.G1
	if dV == 0 {
		goto al
	}
	W = a9
	X = ba
	Y = bb
	Z = bc
	aa = bd
	ab = be
	ac = bf
	ad = bg
c:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(p == 7) != 0 {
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
h:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 40
	b8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = b9
	k = ci
	c = ca
	bh = cb
	ae = cc
	bi = cd
	J = ce
	d = cf
	e = cg
	f = ch
	goto i
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = C
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = B
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 40
	m.StepsLeft = b
	return 0
j:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	p = cp
	goto k
l:
	cr = m.G0
	bj = cr - 16
	m.G0 = bj
	K = base.B2i32(c == 0)
	g = bj
	goto m
n:
	if K != 0 {
		W = o
		X = k
		Y = K
		Z = ae
		aa = J
		ab = d
		ac = e
		ad = f
		goto c
	}
	if c&3 != 0 {
		W = o
		X = k
		Y = K
		Z = ae
		aa = J
		ab = d
		ac = e
		ad = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	af = L & 31
	if af == 27 {
		W = o
		X = k
		Y = L
		Z = af
		aa = J
		ab = d
		ac = e
		ad = f
		goto c
	}
	aG = L & 2048
	if aG != 0 {
		W = o
		X = k
		Y = L
		Z = af
		aa = aG
		ab = d
		ac = e
		ad = f
		goto c
	}
	N = L
	F = base.B2i32(af != 5)
	G = aG
	goto o
p:
	if F != 0 {
		aT = N
		goto e
	}
	bk = base.B2i32(N&49152 == 0)
	if N&49152 == 0 {
		aT = bk
		goto e
	}
	aH = bk
	goto q
r:
	O = 0
	cv = m.G1
	if cv == 2 {
		goto ap
	}
	h = c
	bm = O
	bn = O
	aI = O
	aJ = O
aq:
	cF = m.G1
	if cF == 2 {
		goto ar
	}
	ag = O
as:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	ah = bm
	ai = bn
au:
	cN = m.G1
	if ai != 0 {
		goto av
	}
	bp = 1
aw:
	if bp == 0 {
		D = ah
		goto b
	}
	cO = m.G1
	bq = 0
	if base.B2i32(cO == bq)|base.B2i32(ag == bq) != 0 {
		goto ax
	}
ay:
	cQ = m.G1
	if cQ == 0 {
		goto az
	}
	aj = ah
	aK = ai
	ak = aI
	al = aJ
aA:
	cS = m.G1
	if cS == 0 {
		goto aB
	}
	am = aj
	an = aK
aC:
	cT = m.G1
	if an != 0 {
		goto aD
	}
	bt = 1
aE:
	if bt != 0 {
		goto aF
	}
	aL = am
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	bx = aL
	by = an
aI:
	aM = bx
	aN = by
aJ:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ag == 2) != 0 {
		goto aK
	}
aL:
	c2 = m.G1
	if c2 == 0 {
		goto aM
	}
	bz = aM
aN:
	D = bz
b:
	c4 = m.G1
	if c4 == 0 {
		goto aO
	}
g:
	de = m.G1
	if de == 1 {
		u = o
		v = k
		w = aH
		x = F
		y = G
		z = d
		A = e
		B = f
		C = 0
		goto a
	}
	goto s
ap:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	h = cA
	bm = cE
	bn = cB
	aI = cD
	aJ = cC
	goto aq
d:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aS
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aQ
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	goto g
ar:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ag = cL
	goto as
at:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = bo
	ai = base.B2i32(bo&1074321408 == 0)
	goto au
av:
	bp = cN
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3983(m, h)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aO = ah
		aP = ai
		aQ = aI
		aR = aJ
		aS = 0
		goto d
	}
	goto ay
az:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l&8192 == 0 {
		D = l
		goto b
	}
	if l&1073745920 == 0 {
		D = l
		goto b
	}
	if h == 0 {
		D = l
		goto b
	}
	if h&3 != 0 {
		D = l
		goto b
	}
	if l&31 == 27 {
		D = l
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aj = l
	aK = 1
	ak = base.B2i32(uint32(l&532676608) < 12582912)
	al = cR
	goto aA
aB:
	if ak != 0 {
		aM = aj
		aN = aK
		goto aJ
	}
	br = 127
	bs = int32(uint32(aj)>>22) & br
	am = bs
	an = base.B2i32(bs != br)
	goto aC
aD:
	bt = cT
	goto aE
aF:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ag == 1) != 0 {
		goto aP
	}
	bv = am
aQ:
	aL = bv
	goto aG
aP:
	m.StepsLeft = b - 1
	cV = Fn604(m, h)
	a = m.M
	b = m.StepsLeft
	bu = 1
	cW = m.G1
	if cW == bu {
		aO = am
		aP = an
		aQ = ak
		aR = al
		aS = bu
		goto d
	}
	bv = cV
	goto aQ
aH:
	m.StepsLeft = b - 1
	cY = Fn611(m, aL)
	a = m.M
	b = m.StepsLeft
	bw = cY + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bw
	by = cZ
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn3975(m, h, al, 0, aN)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aO = aM
		aP = aN
		aQ = ak
		aR = al
		aS = 2
		goto d
	}
	goto aL
aM:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = c3
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(h))) = D & -3145729
	goto g
t:
	R = aT
	goto u
v:
	if R != 0 {
		E = o
		as = k
		bI = R
		at = F
		au = G
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = dh
	goto w
x:
	m.StepsLeft = b - 1
	dj = Fn2845(m, ao, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dk = m.G1
	if dk == bA {
		u = ao
		v = k
		w = R
		x = F
		y = G
		z = d
		A = e
		B = f
		C = bA
		goto a
	}
	r = dj
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	bC = bB & 8192
	if bC != 0 {
		goto aR
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aU = dm
aS:
	ap = base.B2i32(aU <= 0)
	S = aU
	T = bC
	goto A
aR:
	aU = int32(uint32(bB)>>15) & 127
	goto aS
B:
	if ap != 0 {
		aX = ap
		aY = r
		aZ = T
		a0 = G
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = 0
	bF = base.B2i32(bD&8192 == bE)
	if bF == bE {
		goto aT
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bG = do
aU:
	dp = base.B2i32(T == 0)
	if T == 0 {
		goto aV
	}
	bH = r + 8
aW:
	aq = bG
	ar = bH
	aV = dp
	aW = bF
	goto C
aT:
	bG = int32(uint32(bD)>>15) & 127
	goto aU
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bH = dq
	goto aW
D:
	m.StepsLeft = b - 1
	Fn227(m, c, aq, 0, ar, S)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		u = aq
		v = ar
		w = S
		x = aV
		y = aW
		z = d
		A = e
		B = f
		C = 2
		goto a
	}
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	a9 = aX
	ba = aY
	bb = S
	bc = aZ
	bd = a0
	be = d
	bf = e
	bg = f
	goto f
I:
	bJ = base.B2i32(E < 2)
	if E < 2 {
		a9 = E
		ba = as
		bb = bJ
		bc = at
		bd = au
		be = d
		bf = e
		bg = f
		goto f
	}
	a1 = bJ
	goto J
K:
	m.StepsLeft = b - 1
	dw = Fn169(m, 0, E)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		u = E
		v = as
		w = a1
		x = at
		y = au
		z = d
		A = e
		B = f
		C = 3
		goto a
	}
	i = dw
	goto L
M:
	s = d
	goto N
P:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	av = dA
	goto Q
R:
	m.StepsLeft = b - 1
	dC = Fn2845(m, av, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		u = U
		v = H
		w = av
		x = a2
		y = i
		z = s
		A = a3
		B = a4
		C = 4
		goto a
	}
	t = dC
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	bM = bL & 8192
	if bM != 0 {
		goto aX
	}
	dF = *(*int32)(unsafe.Add(a, uint32(t+8)))
	a5 = dF
aY:
	I = a5
	aw = base.B2i32(a5 <= 0)
	V = bM
	goto U
aX:
	a5 = int32(uint32(bL)>>15) & 127
	goto aY
V:
	if aw != 0 {
		bQ = t
		az = aw
		aA = V
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN&8192 != 0 {
		goto aZ
	}
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = dH
a0:
	dI = base.B2i32(V == 0)
	if V == 0 {
		goto a1
	}
	bP = t + 8
a2:
	ax = bP
	ay = bO
	a6 = dI
	goto W
aZ:
	bO = int32(uint32(bN)>>15) & 127
	goto a0
a1:
	dJ = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bP = dJ
	goto a2
X:
	m.StepsLeft = b - 1
	Fn227(m, i, ay, 0, ax, I)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		u = U
		v = H
		w = ax
		x = I
		y = i
		z = s
		A = ay
		B = a6
		C = 5
		goto a
	}
	goto Y
aa:
	bR = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = H + 4
	a7 = U - 1
	if a7 != 0 {
		U = a7
		H = bT
		bK = bS
		a2 = I
		a3 = az
		a4 = aA
		goto O
	}
	bU = a7
	bV = bT
	bW = bS
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	bY = bX & 8192
	if bY != 0 {
		goto a3
	}
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = dO
a4:
	aB = base.B2i32(a8 <= 0)
	aC = a8
	aD = bY
	goto ad
a3:
	a8 = int32(uint32(bX)>>15) & 127
	goto a4
ae:
	if aB != 0 {
		b2 = I
		b3 = s
		goto ai
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ&8192 != 0 {
		goto a5
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b0 = dQ
a6:
	if aD != 0 {
		goto a7
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i+16)))
	b1 = dR
a8:
	aE = b0
	aF = b1
	goto af
a5:
	b0 = int32(uint32(bZ)>>15) & 127
	goto a6
a7:
	b1 = s
	goto a8
ag:
	m.StepsLeft = b - 1
	Fn227(m, c, aE, 0, aF, aC)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		u = aB
		v = aC
		w = aD
		x = aE
		y = i
		z = aF
		A = az
		B = aA
		C = 6
		goto a
	}
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	goto ak
al:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
am:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cz, cA, cB, cC, cD, e, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, c, aa, a0, a1, a2, a3, a4, a5, a6, a7, u, cP, cQ, cR int32
	var cS, cT, cU, cV, p, cW, bv, cX, cY, d, cZ, a8, bw, c0, a9, bx int32
	var ba, q, ab, ac, bb, c1, bc, by, c2, ad, c3, ae, af, ag, r, ah int32
	var c4, bz, bA, bB, s, bC, v, ai, bD, bE, aj, bF, j, bG, c5, c6 int32
	var c7, bH, bI, c8, bJ, bK, bL, bM, w, i, bN, ak, bO, c9, x, bP int32
	var da, db, bQ, bR, bS, dc, bT, bU, dd, al, am, an, ao, de, df, bV int32
	var dg, ap, dh, bW, bd, di, be, bf, aq, ar, y, z, as, A, B, dj int32
	var dk, at, dl, au, dm, av, bX, dn, bY, bZ, k, bg, aw, bh, C, do int32
	var ax, dp, dq, dr, ds, dt, ay, du, dv, dw, dx, D, b0, b1, b2, dy int32
	var dz, dA, dB, dC, dD, dE, bi, dF, dG, b3, dH, az, aA, bj, dI, b4 int32
	var dJ, dK, l, dL, bk, dM, bl, dN, dO, b5, dP, dQ, dR, dS, b6, b7 int32
	var b8, dT, dU, dV, dW, dX, dY, aB, dZ, d0, d1, b9, d2, t, d3, ca int32
	var cb, cc, aC, n, cd, aD, E, ce, o, d4, cf, bm, F, d5, cg, d6 int32
	var d7, ch, ci, cj, ck, cl, G, aE, H, cm, aF, cn, d8, bn, d9, ea int32
	var co, eb, aG, aH, aI, aJ, ec, ed, ee, aK, ef, cp, bo, eg, aL, aM int32
	var I, aN, aO, aP, eh, ei, J, ej, cq, ek, el, em, en, eo, aQ, ep int32
	var eq, er, es, h, aR, bp, cr, et, eu, ev, ew, ex, ey, ez, K, eA int32
	var eB, aS, eC, aT, L, eD, aU, eE, cs, eF, eG, N, eH, eI, eJ, ct int32
	var eK, cu, bq, eL, eM, eN, br, eO, aV, eP, eQ, eR, cv, cw, eS, aW int32
	var aX, aY, eT, eU, eV, eW, eX, eY, aZ, eZ, e0, e1, cx, e2, bs, e3 int32
	var bt, e4, cy, bu, e5, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, e6, e7, e8, e9, fa, fb, f, fc, fd, fe int32
	_ = dO
	g = 0
	cz = m.G1
	if cz == 2 {
		goto n
	}
	c = l0
	aa = l1
	a0 = g
	a1 = g
	a2 = g
	a3 = g
	a4 = g
	a5 = g
	a6 = g
	a7 = g
	u = g
o:
	cP = m.G1
	if cP == 2 {
		goto p
	}
	p = g
q:
	cW = m.G1
	bv = 0
	if base.B2i32(cW == bv)|base.B2i32(p == bv) != 0 {
		goto r
	}
	d = a3
s:
	cZ = m.G1
	if cZ == 0 {
		goto t
	}
	ba = aa
	q = a0
	ab = a1
	ac = a2
	bb = a4
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
	ae = ba
	af = bb
	ag = a5
	r = a6
	ah = a7
w:
	c4 = m.G1
	if c4 == 0 {
		goto x
	}
	bB = ae
	s = ac
	bC = ag
	v = ah
	ai = u
y:
	bD = bB
	bE = q
	aj = ab
	bF = af
	j = bC
	bG = r
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 == 0 {
		goto A
	}
	bK = bD
	bL = bE
	bM = aj
	w = bF
B:
	i = bK
	bN = bL
	ak = bM
	bO = bG
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	al = i
	am = bN
	an = ak
	ao = bO
E:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(p == 1) != 0 {
		goto F
	}
	ap = am
G:
	dh = m.G1
	if dh == 0 {
		goto H
	}
	bd = ap
I:
	di = m.G1
	if di == 0 {
		bt = bd
		goto c
	}
	be = al
	bf = bd
	aq = an
	ar = s
	y = w
	z = j
	as = ao
	A = v
	B = ai
d:
	dj = m.G1
	if dj == 0 {
		goto J
	}
	k = c
	bg = be
	aw = bf
	bh = aq
	C = ar
K:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(p == 2) != 0 {
		goto L
	}
	t = as
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
	cb = bg
	cc = y
	aC = z
O:
	n = cb
	cd = aw
	aD = bh
	E = C
	ce = d
	o = cc
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = m.G1
	if d4 == 0 {
		goto Q
	}
	bm = cd
	F = ce
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	cj = n
	ck = bm
	cl = aD
	G = E
	aE = o
T:
	H = cj
	cm = ck
	aF = cl
	cn = F
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = m.G1
	if d8 == 0 {
		goto V
	}
	aG = H
	aH = cm
	aI = aF
	aJ = cn
W:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(p == 3) != 0 {
		goto X
	}
	aK = aH
Y:
	ef = m.G1
	if ef == 0 {
		goto Z
	}
	bo = aK
aa:
	eg = m.G1
	if eg == 0 {
		bt = bo
		goto c
	}
	aL = aG
	aM = bo
	I = aI
	aN = G
	aO = aJ
	aP = aE
e:
	eh = m.G1
	if eh == 0 {
		goto ab
	}
	J = aM
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(p == 4) != 0 {
		goto ad
	}
	bs = J
ae:
	e3 = m.G1
	if e3 == 0 {
		goto af
	}
	bt = bs
c:
	e4 = m.G1
	if e4 != 0 {
		goto ag
	}
	cy = 6
ah:
	bu = cy
f:
	e5 = m.G1
	if e5 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 44
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cE
	aa = cO
	a0 = cF
	a1 = cG
	a2 = cH
	a3 = cI
	a4 = cJ
	a5 = cK
	a6 = cL
	a7 = cM
	u = cN
	goto o
a:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = Z
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Y
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 44
	m.StepsLeft = b
	return 0
p:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	p = cV
	goto q
r:
	m.StepsLeft = b - 1
	cX = Fn2845(m, aa, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		O = c
		P = aa
		Q = a0
		R = a1
		S = a2
		T = a3
		U = a4
		V = a5
		W = a6
		X = a7
		Y = u
		Z = 0
		goto a
	}
	d = cX
	goto s
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = a8 & 8192
	if bw != 0 {
		goto aj
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a9 = c0
ak:
	bx = 0
	ba = a9
	q = bx
	ab = a8
	ac = bw
	bb = base.B2i32(a9 == bx)
	goto u
aj:
	a9 = int32(uint32(a8)>>15) & 127
	goto ak
v:
	if bb != 0 {
		bu = q
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	by = bc & 8192
	if by != 0 {
		goto al
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ad = c2
am:
	c3 = base.B2i32(ad == 0)
	if ad == 0 {
		bu = q
		goto f
	}
	ae = base.B2i32(16 < ba)
	af = bc
	ag = by
	r = ad
	ah = c3
	goto w
al:
	ad = int32(uint32(bc)>>15) & 127
	goto am
x:
	if ae != 0 {
		be = ae
		bf = q
		aq = ab
		ar = ac
		y = af
		z = ag
		as = r
		A = ah
		B = u
		goto d
	}
	bz = base.B2i32(16 < r)
	if 16 < r {
		be = bz
		bf = q
		aq = ab
		ar = ac
		y = af
		z = ag
		as = r
		A = ah
		B = u
		goto d
	}
	bA = 8
	bB = bz
	s = d + bA
	bC = 0
	v = c + bA
	ai = c + 16
	goto y
A:
	if aj&8192 == 0 {
		goto an
	}
	if j < int32(uint32(aj)>>15)&127 {
		bH = v
		goto g
	}
	m.StepsLeft = b
	return 0
g:
	bI = j << 2
	c8 = *(*int32)(unsafe.Add(a, uint32(bH+bI)))
	bJ = 0
	bK = bJ
	bL = bI
	bM = bJ
	w = c8
	goto B
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bH = c7
	goto g
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if j < c6 {
		goto ao
	}
	m.StepsLeft = b
	return 0
D:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&8192 == 0 {
		goto ap
	}
	bQ = base.B2i32(uint32(i) < uint32(int32(uint32(x)>>15)&127))
	if uint32(i) < uint32(int32(uint32(x)>>15)&127) {
		bT = s
		bU = bQ
		goto h
	}
	bR = s
	bS = bQ
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = i
	bE = bR
	aj = dc
	bF = w
	j = j + 1
	bG = bS
	goto z
h:
	dd = *(*int32)(unsafe.Add(a, uint32(bT+ak)))
	al = i + 1
	am = dd
	an = ak + 4
	ao = bU
	goto E
ap:
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	da = base.B2i32(bP <= i)
	if bP <= i {
		bR = da
		bS = x
		goto aq
	}
	db = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bT = db
	bU = x
	goto h
F:
	m.StepsLeft = b - 1
	df = Fn2801(m, w, am)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dg = m.G1
	if dg == bV {
		O = c
		P = al
		Q = am
		R = an
		S = s
		T = d
		U = w
		V = j
		W = ao
		X = v
		Y = ai
		Z = bV
		goto a
	}
	ap = df
	goto G
H:
	bW = base.B2i32(ap == 0)
	if ap == 0 {
		i = al
		bN = bW
		ak = an
		bO = ao
		goto C
	}
	bd = bW
	goto I
J:
	if ar != 0 {
		goto ar
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	at = dk
as:
	if z != 0 {
		goto at
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = dl
au:
	dm = base.B2i32(au < at)
	if au < at {
		goto av
	}
	av = c
aw:
	bX = *(*int32)(unsafe.Add(a, uint32(av)))
	if bX&8192 != 0 {
		goto ax
	}
	dn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	bY = dn
ay:
	if au < at {
		goto az
	}
	bZ = d
aA:
	k = bZ
	bg = dm
	aw = bY
	bh = 0
	C = av
	goto K
ar:
	at = int32(uint32(aq)>>15) & 127
	goto as
at:
	au = int32(uint32(y)>>15) & 127
	goto au
av:
	av = d
	goto aw
ax:
	bY = int32(uint32(bX)>>15) & 127
	goto ay
az:
	bZ = c
	goto aA
L:
	ax = 0
	dp = m.G1
	if dp == 2 {
		goto aB
	}
	D = aw
	b0 = ax
	b1 = ax
	b2 = ax
aC:
	dy = m.G1
	if dy == 2 {
		goto aD
	}
	bi = ax
aE:
	dF = m.G1
	if dF == 0 {
		goto aF
	}
	az = b0
	aA = b1
	bj = b2
aG:
	dI = m.G1
	b4 = 0
	if base.B2i32(dI == b4)|base.B2i32(bi == b4) != 0 {
		goto aH
	}
	l = az
aI:
	dL = m.G1
	if dL == 0 {
		goto aJ
	}
	bk = aA
aK:
	dM = m.G1
	if dM == 0 {
		goto aL
	}
	bl = bk
aM:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(bi == 1) != 0 {
		goto aN
	}
aO:
	dQ = m.G1
	if dQ == 0 {
		goto aP
	}
i:
	dS = m.G1
	if dS == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d2 = m.G1
	if d2 == 1 {
		O = k
		P = bg
		Q = aw
		R = bh
		S = C
		T = d
		U = y
		V = z
		W = as
		X = A
		Y = B
		Z = 2
		goto a
	}
	t = b9
	goto M
aB:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ay)))
	dv = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	D = du
	b0 = dx
	b1 = dv
	b2 = dw
	goto aC
k:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = b8
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = D
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bj
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	b9 = 0
	goto j
aD:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bi = dE
	goto aE
aF:
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	if 4 < uint32(D) {
		goto aR
	}
	b3 = 48
aS:
	dH = *(*int32)(unsafe.Add(a, _consts[2]))
	az = dH
	aA = dG
	bj = b3
	goto aG
aR:
	b3 = 44
	goto aS
aH:
	m.StepsLeft = b - 1
	dJ = Fn1440(m, az, aA, 8, bj)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		b6 = az
		b7 = aA
		b8 = 0
		goto k
	}
	l = dJ
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 2
	bk = base.B2i32(uint32(D) < 5)
	goto aK
aL:
	if bk != 0 {
		goto i
	}
	bl = l + 12
	goto aM
aN:
	m.StepsLeft = b - 1
	dO = Fn3934(m, bl, 17111240, D)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	dP = m.G1
	if dP == b5 {
		b6 = l
		b7 = bl
		b8 = b5
		goto k
	}
	goto aO
aP:
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dR | 32768
	goto i
aQ:
	b9 = l
	goto j
N:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(t+4))) = ca
	cb = ca
	cc = C + 8
	aC = C + 16
	goto O
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	bm = cf & 8192
	F = cf
	goto R
S:
	if bm == 0 {
		goto aT
	}
	if uint32(n) < uint32(int32(uint32(F)>>15)&127) {
		aL = n
		aM = o
		I = aD
		aN = E
		aO = F
		aP = o
		goto e
	}
	ch = o
aU:
	ci = 0
	cj = ci
	ck = ch
	cl = ci
	G = k + 8
	aE = k + 16
	goto T
aT:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	d6 = base.B2i32(cg <= n)
	if cg <= n {
		ch = d6
		goto aU
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aL = n
	aM = d7
	I = aD
	aN = E
	aO = F
	aP = o
	goto e
V:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if bn&8192 == 0 {
		goto aV
	}
	if uint32(H) < uint32(int32(uint32(bn)>>15)&127) {
		co = G
		goto l
	}
	m.StepsLeft = b
	return 0
l:
	eb = *(*int32)(unsafe.Add(a, uint32(co+aF)))
	aG = H + 1
	aH = eb
	aI = aF + 4
	aJ = bn
	goto W
aW:
	ea = *(*int32)(unsafe.Add(a, uint32(aE)))
	co = ea
	goto l
aV:
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < d9 {
		goto aW
	}
	m.StepsLeft = b
	return 0
X:
	m.StepsLeft = b - 1
	ed = Fn1646(m, t, aH, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		O = k
		P = aG
		Q = aH
		R = aI
		S = G
		T = aJ
		U = aE
		V = aC
		W = t
		X = A
		Y = B
		Z = 3
		goto a
	}
	aK = ed
	goto Y
Z:
	cp = base.B2i32(aK == 0)
	if aK == 0 {
		H = aG
		cm = cp
		aF = aI
		cn = aJ
		goto U
	}
	bo = cp
	goto aa
ab:
	ei = *(*int32)(unsafe.Add(a, uint32(aM+I)))
	J = ei
	goto ac
ad:
	cq = 0
	ek = m.G1
	if ek == 2 {
		goto aX
	}
	h = t
	aR = J
	bp = J
	cr = cq
aY:
	et = m.G1
	if et == 2 {
		goto aZ
	}
	K = cq
a0:
	eA = m.G1
	if eA == 0 {
		goto a1
	}
	aT = bp
	L = cr
a2:
	eD = m.G1
	if eD == 0 {
		goto a3
	}
	aU = aT
a4:
	eE = m.G1
	cs = 0
	if base.B2i32(eE == cs)|base.B2i32(K == cs) != 0 {
		goto a5
	}
	N = aU
a6:
	eH = m.G1
	if base.B2i32(eH == 0)&base.B2i32(N != -1) != 0 {
		cw = N
		goto a7
	}
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(K == 1) != 0 {
		goto a8
	}
	cu = N
a9:
	bq = cu
ba:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(K == 2) != 0 {
		goto bb
	}
	br = h
bc:
	eO = m.G1
	if eO != 0 {
		goto bd
	}
	aV = L + 8
be:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(K == 3) != 0 {
		goto bf
	}
	cv = aV
bg:
	cw = cv
a7:
	eS = m.G1
	if eS == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e2 = m.G1
	if e2 == 1 {
		O = k
		P = aL
		Q = J
		R = I
		S = aN
		T = aO
		U = aP
		V = aC
		W = t
		X = A
		Y = B
		Z = 4
		goto a
	}
	bs = cx
	goto ae
aX:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eq = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	es = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	h = ep
	aR = es
	bp = eq
	cr = er
	goto aY
b:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aY
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = L
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	cx = 0
	goto m
aZ:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	K = ez
	goto a0
a1:
	eB = m.G0
	aS = eB - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = h
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aT = eC & 128
	L = aS
	goto a2
a3:
	if aT != 0 {
		bq = aT
		goto ba
	}
	aU = L + 8
	goto a4
a5:
	m.StepsLeft = b - 1
	eF = Fn1640(m, h, aR, 1026, aU)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aW = h
		aX = aU
		aY = 0
		goto b
	}
	N = eF
	goto a6
a8:
	m.StepsLeft = b - 1
	eJ = Fn1638(m, h)
	a = m.M
	b = m.StepsLeft
	ct = 1
	eK = m.G1
	if eK == ct {
		aW = h
		aX = N
		aY = ct
		goto b
	}
	cu = eJ
	goto a9
bb:
	m.StepsLeft = b - 1
	eM = Fn1638(m, h)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aW = h
		aX = bq
		aY = 2
		goto b
	}
	br = eM
	goto bc
bd:
	aV = bq
	goto be
bf:
	m.StepsLeft = b - 1
	eQ = Fn3956(m, br, aR, 1026, aV)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		aW = br
		aX = aV
		aY = 3
		goto b
	}
	cv = eQ
	goto bg
bh:
	m.G0 = L + 16
	cx = cw
	goto m
af:
	n = aL + 1
	cd = bs
	aD = I + 4
	E = aN
	ce = aO
	o = aP
	goto P
ag:
	cy = bt
	goto ah
ai:
	m.StepsLeft = b
	return bu
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, cV, cW, cX, cY, cZ, w, c0, c1, c2, c3, c4, f, c, aw, bD int32
	var bE, c5, c6, c7, c8, c9, da, db, d, dc, dd, bF, V, E, de, df int32
	var dg, W, X, dh, bG, bH, di, dj, dk, dl, dm, F, dn, do, dp, dq int32
	var dr, ax, ay, az, aA, bI, ds, dt, du, dv, dw, dx, dy, bJ, dz, aB int32
	var bK, dA, bL, bM, aC, aD, dB, bN, Y, bO, dC, dD, bP, dE, dF, dG int32
	var dH, dI, dJ, dK, G, dL, dM, dN, bQ, dO, e, dP, dQ, bR, aE, dR int32
	var bS, dS, dT, bT, bU, bV, aF, bW, dU, bX, aG, t, bY, dV, g, dW int32
	var dX, u, dY, bZ, dZ, d0, d1, d2, H, b0, d3, I, d4, d5, d6, d7 int32
	var d8, J, d9, ea, eb, ec, ed, Z, K, b1, b2, b3, ee, ef, eg, eh int32
	var ei, ej, ek, aH, el, em, b4, en, eo, s, aI, ep, eq, er, aa, aJ int32
	var es, b5, b6, et, eu, aK, ev, ew, ex, aL, aM, aN, ey, aO, ez, eA int32
	var eB, b7, b8, b9, ca, eC, eD, eE, eF, eG, eH, L, eI, eJ, eK, eL int32
	var eM, cb, cc, aP, eN, aQ, eO, eP, eQ, eR, eS, aR, eT, eU, cd, ce int32
	var eV, eW, eX, eY, eZ, e0, e1, aS, e2, e3, e4, ab, aT, e5, cf, e6 int32
	var e7, N, e8, e9, cg, fa, fb, ch, ci, fc, fd, fe, ff, fg, fh, aU int32
	var fi, fj, fk, cj, fl, ac, fm, fn, fo, fp, fq, fr, aV, fs, ft, aW int32
	var aX, fu, fv, fw, fx, fy, fz, fA, aY, fB, ck, fC, fD, aZ, ad, fE int32
	var cl, fF, fG, O, fH, fI, cm, fJ, fK, cn, co, fL, fM, fN, fO, fP int32
	var fQ, a0, fR, fS, fT, cp, fU, a1, fV, P, fW, a2, ae, fX, fY, fZ int32
	var a3, f0, cq, a4, f1, a5, f2, f3, f4, f5, f6, a6, f7, f8, a7, a8 int32
	var f9, ga, gb, gc, gd, ge, gf, a9, gg, cr, gh, gi, q, gj, ba, gk int32
	var af, gl, gm, bb, ag, ah, bc, gn, cs, ai, ct, cu, bd, gp, cv, gq int32
	var gr, cw, cx, cy, gs, gt, gu, gv, gw, gx, be, gy, gz, gA, x, gB int32
	var bf, gC, y, z, gD, cz, gE, gF, gG, gH, gI, aj, gJ, gK, gL, gM int32
	var bg, bh, bi, cA, gN, gO, gP, gQ, gR, gS, gT, bj, gU, gV, A, ak int32
	var al, v, gW, cB, gX, gY, gZ, g0, bk, g1, bl, g2, g3, cC, g4, cD int32
	var cE, g5, g6, g7, g8, g9, ha, am, hb, hc, hd, cF, he, bm, hf, bn int32
	var bo, hg, cG, hh, hi, hj, hk, hl, hm, hn, cH, ho, hp, hq, hr, hs int32
	var ht, hu, cI, hv, hw, bp, hx, cJ, cK, hy, hz, hA, hB, hC, hD, hE int32
	var cL, hF, hG, hH, hI, hJ, hK, hL, Q, R, bq, an, hM, ao, hN, hO int32
	var hP, r, S, hQ, hR, br, ap, aq, ar, hS, cM, B, cN, cO, bs, as int32
	var cP, bt, cQ, hT, hU, o, hV, h, i, j, k, l, hW, hX, hY, hZ int32
	var h0, h1, C, h2, h3, h4 int32
	var h5, p, h6, D, cR, cS, T, h7, bu, h8, cT, bv, bw, bx, by, cU float64
	var bz, bA, h9, at, ia, bB, U, bC, au, n float64
	_ = ez
	av = 0
	cV = m.G1
	if cV == 2 {
		goto u
	}
	f = l0
	c = l1
	aw = l2
	bD = av
	bE = av
	p = float64(0)
v:
	c5 = m.G1
	if c5 == 2 {
		goto w
	}
	d = av
x:
	dc = m.G1
	if dc == 0 {
		goto y
	}
	V = bD
	E = bE
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	W = aw
	X = V
B:
	dh = m.G1
	bG = 0
	if base.B2i32(dh == bG)|base.B2i32(d == bG) != 0 {
		goto C
	}
	e = W
D:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	aE = X
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	dT = m.G1
	if dT == 0 {
		goto I
	}
	t = e
	bY = aE
J:
	dV = m.G1
	if dV != 0 {
		goto K
	}
	g = base.B2i32(c == 0)
L:
	dW = m.G1
	if dW == 0 {
		goto M
	}
	u = t
N:
	dY = m.G1
	if u != 0 {
		goto O
	}
	bZ = 1
P:
	if bZ != 0 {
		goto Q
	}
	P = f
	cU = p
R:
	fW = m.G1
	if fW == 0 {
		goto S
	}
	ae = u
	bA = cU
T:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
	a3 = P
V:
	f0 = m.G1
	if f0 == 0 {
		goto W
	}
	a4 = a3
	at = bA
X:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
	bf = a4
Z:
	gC = m.G1
	if gC == 0 {
		o = bf
		goto b
	}
	y = bf
	z = ae
	U = at
e:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 8) != 0 {
		goto aa
	}
	bm = y
ab:
	hf = m.G1
	if hf == 0 {
		o = bm
		goto b
	}
	bn = bm
	bo = z
	bC = U
ac:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(d == 9) != 0 {
		goto ad
	}
ae:
	hL = m.G1
	if hL == 0 {
		goto af
	}
	Q = bn
	R = c
	bq = bo
	an = g
	au = bC
g:
	hM = m.G1
	if hM != 0 {
		goto ag
	}
	ao = E + 12
ah:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 10) != 0 {
		goto ai
	}
aj:
	hP = m.G1
	if hP == 0 {
		goto ak
	}
	as = Q
	cP = R
	bt = ao
	cQ = an
al:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(d == 11) != 0 {
		goto am
	}
an:
	o = as
b:
	hV = m.G1
	if hV == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h5 = *(*float64)(unsafe.Add(a, uint32(w)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = c0
	c = c4
	aw = c1
	bD = c2
	bE = c3
	p = h5
	goto v
a:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = l
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*float64)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = E
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 28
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
	d = db
	goto x
y:
	dd = m.G0
	bF = dd - 16
	m.G0 = bF
	V = base.B2i32(c&1 == 0)
	E = bF
	goto z
A:
	if V != 0 {
		t = aw
		bY = V
		goto J
	}
	df = *(*int32)(unsafe.Add(a, _consts[3]))
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	W = dg
	X = df
	goto B
C:
	bH = 0
	di = m.G1
	if di == 2 {
		goto ap
	}
	ax = W
	ay = X
	az = 10
	aA = 20
	bI = bH
aq:
	ds = m.G1
	if ds == 2 {
		goto ar
	}
	bJ = bH
as:
	dz = m.G1
	if dz == 0 {
		goto at
	}
	aC = ax
	aD = bI
au:
	dB = m.G1
	bN = 0
	if base.B2i32(dB == bN)|base.B2i32(bJ == bN) != 0 {
		goto av
	}
	bP = aC
aw:
	dE = m.G1
	if dE == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dO = m.G1
	if dO == 1 {
		h = f
		i = c
		j = W
		k = X
		n = p
		l = 0
		goto a
	}
	e = bQ
	goto D
ap:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	do = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ax = dn
	ay = do
	az = dp
	aA = dq
	bI = dr
	goto aq
ay:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = Y
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aD
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	bQ = 0
	goto h
ar:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bJ = dy
	goto as
at:
	aB = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if aB != 0 {
		goto az
	}
	bL = aB
	bM = 0
aA:
	aC = bL
	aD = bM
	goto au
az:
	bK = aB + 12
	dA = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = bK
	bM = dA
	goto aA
av:
	Y = 0
	bO = 1
	m.StepsLeft = b - 1
	dC = Fn1438(m, aD, ay, az, Y, Y, Y, bO, aA)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == bO {
		goto ay
	}
	bP = dC
	goto aw
ax:
	bQ = bP
	goto h
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = dQ&-253953 | 57344
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	aE = bR
	goto F
G:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dS = m.G1
	if dS == bS {
		h = f
		i = c
		j = e
		k = aE
		n = p
		l = bS
		goto a
	}
	goto H
I:
	bT = c >> 1
	bU = c >> 31
	bV = bT ^ bU - bU
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF&16384 != 0 {
		goto aB
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bV
	bX = 1
	aG = aF
aC:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bX
	if bT < 0 {
		goto aD
	}
aE:
	Q = f
	R = e
	bq = e
	an = aG
	au = p
	goto g
aB:
	bW = aF&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	bX = bV
	aG = bW
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = aG & -8193
	goto aE
K:
	g = bY
	goto L
M:
	if g != 0 {
		y = f
		z = t
		U = p
		goto e
	}
	if c&2 != 0 {
		y = f
		z = t
		U = p
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dX&31 - 4 {
	case 0:
	default:
		y = f
		z = t
		U = p
		goto e
	case 6:
		Q = f
		R = c
		bq = t
		an = g
		au = p
		goto g
	}
	u = base.B2i32(t != 47)
	goto N
O:
	bZ = dY
	goto P
Q:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 2) != 0 {
		goto aF
	}
	D = p
aG:
	d1 = m.G1
	d2 = m.G1
	if d2 != 0 {
		goto aH
	}
	H = base.F64_ne(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000)))
aI:
	if H != 0 {
		goto aJ
	}
	b0 = 1
aK:
	if b0 != 0 {
		goto aL
	}
	aP = H
	T = D
aM:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 4) != 0 {
		goto aN
	}
	ac = aP
aO:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 5) != 0 {
		goto aP
	}
	a1 = ac
aQ:
	fV = m.G1
	if fV == 0 {
		o = a1
		goto b
	}
	P = a1
	cU = T
	goto R
aF:
	m.StepsLeft = b - 1
	h6 = Fn388(m, f)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		h = f
		i = c
		j = u
		k = g
		n = p
		l = 2
		goto a
	}
	D = h6
	goto aG
aH:
	H = f
	goto aI
aJ:
	b0 = d1
	goto aK
aL:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 3) != 0 {
		goto aR
	}
aS:
	eM = m.G1
	if eM != 0 {
		goto aT
	}
	cb = base.F64_lt(D, float64(0))
	if cb != 0 {
		goto aU
	}
	cR = math.Float64frombits(uint64(0x7ff0000000000000))
aV:
	cc = cb
	cS = cR
aW:
	aP = cc
	T = cS
	goto aM
aR:
	I = 0
	d4 = m.G1
	if d4 == 2 {
		goto aX
	}
	Z = 16846603
	K = I
	b1 = I
	b2 = I
	b3 = I
aY:
	ee = m.G1
	if ee == 2 {
		goto aZ
	}
	aH = I
a0:
	el = m.G1
	if el == 0 {
		goto a1
	}
	s = b1
	aI = b2
a2:
	ep = m.G1
	if ep == 0 {
		goto a3
	}
	aa = aI
	aJ = b3
a4:
	es = m.G1
	b5 = 0
	if base.B2i32(es == b5)|base.B2i32(aH == b5) != 0 {
		goto a5
	}
	aK = K
a6:
	ev = m.G1
	if ev == 0 {
		goto a7
	}
	aL = Z
	aM = aK
	aN = aa
a8:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aH == 1) != 0 {
		goto a9
	}
i:
	eB = m.G1
	if eB == 0 {
		goto ba
	}
j:
	eL = m.G1
	if eL == 1 {
		h = H
		i = c
		j = u
		k = g
		n = D
		l = 3
		goto a
	}
	goto aS
aX:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Z = d9
	K = ed
	b1 = ea
	b2 = eb
	b3 = ec
	goto aY
k:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = ca
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(L))) = b7
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aJ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 20
	goto j
aZ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aH = ek
	goto a0
a1:
	em = m.G0
	b4 = em - 16
	m.G0 = b4
	m.StepsLeft = b - 1
	en = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	s = b4
	aI = base.B2i32(eo&-3 == 0)
	goto a2
a3:
	if aI != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	m.StepsLeft = b - 1
	eq = Fn5106(m, s+8)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aa = eq
	aJ = er
	goto a4
a5:
	b6 = 0
	m.StepsLeft = b - 1
	et = Fn1023(m, b6, aa, aJ, Z, K)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		b7 = Z
		b8 = K
		b9 = aa
		ca = b6
		goto k
	}
	aK = et
	goto a6
a7:
	ew = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aK
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = ew
	aM = ex
	aN = s + 12
	goto a8
a9:
	aO = 1
	m.StepsLeft = b - 1
	ez = Fn5004(m, aL, aM, aO, aN)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == aO {
		b7 = aL
		b8 = aM
		b9 = aN
		ca = aO
		goto k
	}
	goto i
ba:
	m.G0 = s + 16
	goto j
aT:
	cc = H
	cS = D
	goto aW
aU:
	cR = math.Float64frombits(uint64(0xfff0000000000000))
	goto aV
aN:
	aQ = 0
	eO = m.G1
	if eO == 2 {
		goto bb
	}
	bu = T
	cd = aQ
	ce = aQ
bc:
	eV = m.G1
	if eV == 2 {
		goto bd
	}
	aS = aQ
be:
	e2 = m.G1
	if e2 == 0 {
		goto bf
	}
	ab = cd
	aT = ce
bg:
	e5 = m.G1
	cf = 0
	if base.B2i32(e5 == cf)|base.B2i32(aS == cf) != 0 {
		goto bh
	}
	N = ab
bi:
	e8 = m.G1
	if e8 == 0 {
		goto bj
	}
bk:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(aS == 1) != 0 {
		goto bl
	}
bm:
	fb = m.G1
	if fb == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fl = m.G1
	if fl == 1 {
		h = aP
		i = c
		j = u
		k = g
		n = T
		l = 4
		goto a
	}
	ac = cj
	goto aO
bb:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eS)))
	h7 = *(*float64)(unsafe.Add(a, uint32(aR)))
	eT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	bu = h7
	cd = eU
	ce = eT
	goto bc
m:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ci
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*float64)(unsafe.Add(a, uint32(aU))) = bu
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aT
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	cj = 0
	goto l
bd:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aS = e1
	goto be
bf:
	e3 = *(*int32)(unsafe.Add(a, _consts[6]))
	e4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = e4
	aT = e3
	goto bg
bh:
	m.StepsLeft = b - 1
	e6 = Fn1440(m, ab, aT, 4, 16)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		ch = ab
		ci = 0
		goto m
	}
	N = e6
	goto bi
bj:
	*(*float64)(unsafe.Add(a, uint32(N+8))) = bu
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4765(m, N)
	a = m.M
	b = m.StepsLeft
	cg = 1
	fa = m.G1
	if fa == cg {
		ch = N
		ci = cg
		goto m
	}
	goto bm
bn:
	cj = N
	goto l
aP:
	fn = m.G1
	if fn == 2 {
		goto bo
	}
	aW = ac
	aX = c
	cT = float64(0)
bp:
	fu = m.G1
	if fu == 2 {
		goto bq
	}
	aY = 0
br:
	fB = m.G1
	if fB == 0 {
		goto bs
	}
	aZ = aW
	ad = aX
	by = cT
bt:
	fE = m.G1
	cl = 0
	if base.B2i32(fE == cl)|base.B2i32(aY == cl) != 0 {
		goto bu
	}
	O = ad
bv:
	fH = m.G1
	if fH == 0 {
		goto bw
	}
bx:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(aY == 1) != 0 {
		goto by
	}
bz:
	fK = m.G1
	if fK == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fU = m.G1
	if fU == 1 {
		h = ac
		i = c
		j = u
		k = g
		n = T
		l = 5
		goto a
	}
	a1 = cp
	goto aQ
bo:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(aV)))
	h8 = *(*float64)(unsafe.Add(a, uint32(aV)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = fs
	aX = ft
	cT = h8
	goto bp
o:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = co
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cn
	*(*float64)(unsafe.Add(a, uint32(a0)+8)) = by
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	cp = 0
	goto n
bq:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aY = fA
	goto br
bs:
	ck = 8
	bv = *(*float64)(unsafe.Add(a, uint32(aW+ck)))
	bw = *(*float64)(unsafe.Add(a, uint32(aX+ck)))
	if base.F64_ne(bw, float64(0)) != 0 {
		goto bB
	}
	if base.F64_eq(bv, float64(0)) != 0 {
		bx = math.Float64frombits(uint64(0x7ff8000000000000))
		goto p
	}
	bx = base.F64_mul(base.F64_mul(bv, base.F64_copysign(float64(1), bw)), math.Float64frombits(uint64(0x7ff0000000000000)))
p:
	fC = *(*int32)(unsafe.Add(a, _consts[6]))
	fD = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = fD
	ad = fC
	by = bx
	goto bt
bB:
	bx = base.F64_div(bv, bw)
	goto p
bu:
	m.StepsLeft = b - 1
	fF = Fn1440(m, aZ, ad, 4, 16)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cn = ad
		co = 0
		goto o
	}
	O = fF
	goto bv
bw:
	*(*float64)(unsafe.Add(a, uint32(O+8))) = by
	goto bx
by:
	m.StepsLeft = b - 1
	Fn4765(m, O)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fJ = m.G1
	if fJ == cm {
		cn = O
		co = cm
		goto o
	}
	goto bz
bA:
	cp = O
	goto n
S:
	bz = *(*float64)(unsafe.Add(a, uint32(c+8)))
	a2 = base.F64_eq(bz, float64(0))
	if a2 != 0 {
		bn = P
		bo = a2
		bC = bz
		goto ac
	}
	ae = a2
	bA = bz
	goto T
U:
	m.StepsLeft = b - 1
	fY = Fn407(m, P, c, 47)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		h = P
		i = c
		j = ae
		k = g
		n = bA
		l = 6
		goto a
	}
	a3 = fY
	goto V
W:
	cq = a3 + 8
	h9 = *(*float64)(unsafe.Add(a, uint32(cq)))
	a4 = cq
	at = h9
	goto X
Y:
	a5 = 0
	f2 = m.G1
	if f2 == 2 {
		goto bC
	}
	bB = at
	a7 = a5
	a8 = a5
bD:
	f9 = m.G1
	if f9 == 2 {
		goto bE
	}
	a9 = a5
bF:
	gg = m.G1
	cr = 0
	if base.B2i32(gg == cr)|base.B2i32(a9 == cr) != 0 {
		goto bG
	}
	q = a7
bH:
	gj = m.G1
	if gj != 0 {
		goto bI
	}
	ba = base.B2i32(q == 0)
bJ:
	gk = m.G1
	if gk == 0 {
		goto bK
	}
	bd = ba
bL:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(a9 == 1) != 0 {
		goto bM
	}
d:
	gr = m.G1
	if gr == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gB = m.G1
	if gB == 1 {
		h = a4
		i = c
		j = ae
		k = g
		n = at
		l = 7
		goto a
	}
	bf = x
	goto Z
bC:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 16
	f6 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(f6)))
	ia = *(*float64)(unsafe.Add(a, uint32(a6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	bB = ia
	a7 = f8
	a8 = f7
	goto bD
q:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cy
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*float64)(unsafe.Add(a, uint32(be))) = bB
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cx
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 16
	x = 0
	goto c
bE:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	a9 = gf
	goto bF
bG:
	m.StepsLeft = b - 1
	gh = Fn386(m, bB)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		cw = a7
		cx = a8
		cy = 0
		goto q
	}
	q = gh
	goto bH
bI:
	ba = a8
	goto bJ
bK:
	if ba != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af&31 != 10 {
		goto d
	}
	if af&16384 != 0 {
		goto bO
	}
	gl = *(*int32)(unsafe.Add(a, uint32(q+12)))
	gm = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bb = gl
	ag = gm
bP:
	if ag == 0 {
		goto bQ
	}
	ah = ag
	bc = bb + ag<<2 - 4
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bc)))
	if gn != 0 {
		goto bS
	}
	cs = ah - 1
	if cs != 0 {
		ah = cs
		bc = bc - 4
		goto bR
	}
	x = 1
	goto c
bO:
	bb = q + 8
	ag = int32(uint32(af)>>15) & 7
	goto bP
bQ:
	x = 1
	goto c
bS:
	if ah != 1 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bb)))
	if af&8192 != 0 {
		goto bT
	}
	if !(1073741824 < uint32(ai)) {
		cu = 1
		x = cu - ai<<(uint(cu)%32)
		goto c
	}
r:
	bd = ah
	goto bL
bT:
	if 1073741823 < uint32(ai) {
		goto r
	}
	ct = 1
	x = ai<<(uint(ct)%32) | ct
	goto c
bM:
	m.StepsLeft = b - 1
	Fn352(m, q, bd)
	a = m.M
	b = m.StepsLeft
	cv = 1
	gq = m.G1
	if gq == cv {
		cw = q
		cx = bd
		cy = cv
		goto q
	}
	goto d
bN:
	x = q
	goto c
aa:
	cz = 0
	gE = m.G1
	if gE == 2 {
		goto bU
	}
	bg = y
	bh = c
	bi = z
	cA = cz
bV:
	gN = m.G1
	if gN == 2 {
		goto bW
	}
	bj = cz
bX:
	gU = m.G1
	if gU == 0 {
		goto bY
	}
	ak = bg
	al = bh
	v = cA
bZ:
	gW = m.G1
	cB = 0
	if base.B2i32(gW == cB)|base.B2i32(bj == cB) != 0 {
		goto b0
	}
b1:
	gY = m.G1
	if gY == 0 {
		goto b2
	}
	bk = ak
b3:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bj == 1) != 0 {
		goto b4
	}
	cC = al
b5:
	g4 = m.G1
	if g4 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	he = m.G1
	if he == 1 {
		h = y
		i = c
		j = z
		k = g
		n = U
		l = 8
		goto a
	}
	bm = cF
	goto ab
bU:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 16
	gI = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	gK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bg = gJ
	bh = gK
	bi = gL
	cA = gM
	goto bV
t:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = cE
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = v
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 16
	cF = 0
	goto s
bW:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bj = gT
	goto bX
bY:
	gV = m.G0
	A = gV - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bg
	ak = A + 12
	al = A + 8
	v = A
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2639(m, ak, al)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		cD = ak
		cE = 0
		goto t
	}
	goto b1
b2:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bk = g0
	goto b3
b4:
	bl = 1
	m.StepsLeft = b - 1
	g2 = Fn5050(m, bk, bi, bl, v)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == bl {
		cD = bk
		cE = bl
		goto t
	}
	cC = g2
	goto b5
b6:
	m.G0 = v + 16
	cF = cC
	goto s
ad:
	cG = 0
	hh = m.G1
	if hh == 2 {
		goto b7
	}
	cH = cG
b8:
	ho = m.G1
	if ho == 2 {
		goto b9
	}
	cI = cG
ca:
	hv = m.G1
	if hv == 0 {
		goto cb
	}
	bp = cH
cc:
	hx = m.G1
	cJ = 0
	if base.B2i32(hx == cJ)|base.B2i32(cI == cJ) != 0 {
		goto cd
	}
ce:
	hz = m.G1
	if hz == 0 {
		goto cf
	}
cg:
	hK = m.G1
	if hK == 1 {
		h = bn
		i = c
		j = bo
		k = g
		n = bC
		l = 9
		goto a
	}
	goto ae
b7:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	cH = hn
	goto b8
ch:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = cK
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	cL = 4
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + cL
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = bp
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + cL
	goto cg
b9:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	cI = hu
	goto ca
cb:
	hw = *(*int32)(unsafe.Add(a, _consts[7]))
	bp = hw
	goto cc
cd:
	cK = 0
	m.StepsLeft = b - 1
	Fn1016(m, bp, 16891770, cK)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto ch
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ao = bq
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn408(m, Q, R, ao, 0)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		h = Q
		i = R
		j = ao
		k = an
		n = au
		l = 10
		goto a
	}
	goto aj
ak:
	r = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if r == 0 {
		o = r
		goto b
	}
	if r&3 != 0 {
		o = r
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if S&31 != 10 {
		o = r
		goto b
	}
	if S&16384 != 0 {
		goto ci
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	hR = *(*int32)(unsafe.Add(a, uint32(r+8)))
	br = hQ
	ap = hR
cj:
	if ap == 0 {
		goto ck
	}
	aq = br + ap<<2 - 4
	ar = ap
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if hS != 0 {
		goto cm
	}
	cM = ar - 1
	if cM != 0 {
		aq = aq - 4
		ar = cM
		goto cl
	}
	o = 1
	goto b
ci:
	br = r + 8
	ap = int32(uint32(S)>>15) & 7
	goto cj
ck:
	o = 1
	goto b
cm:
	if ar != 1 {
		bs = aq
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(br)))
	if S&8192 != 0 {
		goto cn
	}
	if 1073741824 < uint32(B) {
		bs = B
		goto f
	}
	cO = 1
	o = cO - B<<(uint(cO)%32)
	goto b
f:
	as = r
	cP = bs
	bt = ar
	cQ = S
	goto al
cn:
	if 1073741823 < uint32(B) {
		bs = B
		goto f
	}
	cN = 1
	o = B<<(uint(cN)%32) | cN
	goto b
am:
	m.StepsLeft = b - 1
	Fn352(m, as, bt)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		h = as
		i = cP
		j = bt
		k = cQ
		n = au
		l = 11
		goto a
	}
	goto an
ao:
	m.G0 = E + 16
	m.StepsLeft = b
	return o
}
func Fn679(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bJ, bK, bL, bM, bN, d, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, g, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, b6, b7, b8, b9, ca int32
	var cb, cc, Q, cd, ce, aB, aC, cf, R, j, q, cg, B, ch, ci, cj int32
	var ck, aD, aE, cl, S, aF, aG, aH, aI, aJ, f, k, aK, aL, o, T int32
	var U, aM, aN, V, aO, W, l, p, aP, aQ, aR, cm, aS, cn, aT, aU int32
	var C, aV, X, aW, aX, D, h, aY, s, Y, Z, co, aZ, a0, a1, t int32
	var a2, r, a3, v, E, cp, cq, F, n, cr, a4, cs, ct, G, cu, cv int32
	var aa, a5, a6, a7, a8, a9, ba, bb, bc, w, ab, ac, H, I, bd, be int32
	var bf, bg, bh, bi, bj, bk, ad, i, ae, J, u, cw, cx, af, K, bl int32
	var L, x, cy, N, cz, O, y, z, A, ag, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, cA, P, cB, cC, bw, cD, ah, ai, bx, aj, cE, cF int32
	var by, cG, cH, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, cI, cJ, cK int32
	var cL, cM, cN, e, cO, cP, cQ int32
	_ = cF
	c = 0
	bJ = m.G1
	if bJ == 2 {
		goto d
	}
	g = l0
	ak = c
	al = c
	am = c
	an = c
	ao = c
	ap = c
	aq = c
	ar = c
	as = c
	at = c
	au = c
	av = c
	aw = c
	ax = c
	ay = c
	az = c
	aA = c
e:
	b6 = m.G1
	if b6 == 2 {
		goto f
	}
	Q = c
g:
	cd = m.G1
	if cd == 0 {
		goto h
	}
	R = ak
	j = aq
	q = ay
i:
	cg = m.G1
	if cg == 0 {
		goto j
	}
	aI = R
	aJ = al
	f = an
	k = ar
	aK = as
	aL = at
	o = au
	T = az
	U = aA
k:
	aM = aI
	aN = aJ
	V = am
	aO = ao
	W = ap
	l = aK
	p = aL
	aP = av
	aQ = aw
	aR = ax
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto m
	}
	D = aM
	h = aN
	aY = aO
	s = aP
	Y = aQ
	Z = aR
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	aZ = D
	a0 = aY
	a1 = Y
p:
	t = aZ
	a2 = V
	r = a0
	a3 = W
	v = a1
	E = Z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp == 0 {
		goto r
	}
	F = a2
	n = a3
s:
	cr = m.G1
	a4 = 0
	if base.B2i32(cr == a4)|base.B2i32(Q == a4) != 0 {
		goto t
	}
	G = F
u:
	cu = m.G1
	if cu == 0 {
		goto v
	}
	be = t
	bf = G
	bg = r
	bh = n
	bi = v
	bj = E
w:
	bk = be
	ad = bf
	i = bg
	ae = bh
	J = bi
	u = bj
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	br = bk
	bs = h
	bt = ad
	bu = ae
	bv = s
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	ai = g
	bx = br
	aj = bs
B:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(Q == 1) != 0 {
		goto C
	}
b:
	cH = m.G1
	if cH == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
d:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 72
	bN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bO
	ak = b5
	al = bP
	am = bQ
	an = bR
	ao = bS
	ap = bT
	aq = bU
	ar = bV
	as = bW
	at = bX
	au = bY
	av = bZ
	aw = b0
	ax = b1
	ay = b2
	az = b3
	aA = b4
	goto e
c:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bI
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bG
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = U
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 72
	m.StepsLeft = b
	return
f:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	Q = cc
	goto g
h:
	ce = m.G0
	aB = ce - 16
	m.G0 = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = *(*int32)(unsafe.Add(a, uint32(g+8)))
	R = base.B2i32(cf <= aC)
	j = aB
	q = aC
	goto i
j:
	if R != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+552)))
	m.StepsLeft = b - 1
	Fn1501(m, ci, B)
	a = m.M
	b = m.StepsLeft
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if cj&32 != 0 {
		goto F
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aD = ck
G:
	aE = g + 24
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	S = cl & 2
	if S != 0 {
		goto H
	}
	aF = 4
I:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aH = 1
	aI = aG
	aJ = S
	f = aF
	k = int32(uint32(S) >> (uint(aH) % 32))
	aK = aG - aH
	aL = 0
	o = aD
	T = aE
	U = g + 20
	goto k
F:
	aD = B + 8
	goto G
H:
	aF = 8
	goto I
m:
	aS = 2
	cn = base.I32_div_s(l-p, aS)
	aT = o + (p+cn)<<(uint(k)%32)<<(uint(aS)%32)
	aU = 0
	C = base.B2i32(f == aU)
	if C == aU {
		goto J
	}
K:
	aV = l << (uint(k) % 32) << 2
	X = o + aV
	if C == 0 {
		goto L
	}
M:
	if C == 0 {
		goto N
	}
O:
	aW = 1
	aX = l - aW
	D = base.B2i32(p <= aX)
	h = C
	aY = aV
	s = X
	Y = aW
	Z = aX
	goto n
J:
	base.MemoryCopy(m, j+8, aT, f)
	goto K
L:
	base.MemoryCopy(m, aT, X, f)
	goto M
N:
	base.MemoryCopy(m, X, j+8, f)
	goto O
o:
	if D != 0 {
		aZ = p
		a0 = p
		a1 = 1
		goto p
	}
	bk = D
	ad = V
	i = p
	ae = W
	J = Y
	u = Z
	goto x
r:
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	F = cq
	n = o + t<<(uint(k)%32)<<2
	goto s
t:
	m.StepsLeft = b - 1
	cs = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, n, s, g)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		bz = g
		bA = t
		bB = h
		bC = F
		bD = r
		bE = n
		bF = s
		bG = v
		bH = E
		bI = 0
		goto c
	}
	G = cs
	goto u
v:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cv&1 != 0 {
		goto P
	}
	aa = G
Q:
	if aa == 0 {
		goto R
	}
	if aa < 0 {
		goto S
	}
	bb = r
	bc = n
T:
	w = t + 1
	ab = bb
	ac = bc
	H = v
U:
	I = l - H
	bd = base.B2i32(w <= I)
	if w <= I {
		t = w
		a2 = bd
		r = ab
		a3 = ac
		v = H
		E = I
		goto q
	}
	be = w
	bf = bd
	bg = ab
	bh = ac
	bi = H
	bj = I
	goto w
P:
	aa = 0 - G
	goto Q
R:
	if h == 0 {
		goto V
	}
W:
	a5 = o + E<<(uint(k)%32)<<2
	if h == 0 {
		goto X
	}
Y:
	if h == 0 {
		goto Z
	}
	a7 = n
aa:
	w = t
	ab = r
	ac = a7
	H = v + 1
	goto U
V:
	base.MemoryCopy(m, j+8, n, f)
	goto W
X:
	base.MemoryCopy(m, n, a5, f)
	goto Y
Z:
	a6 = j + 8
	base.MemoryCopy(m, a5, a6, f)
	a7 = a6
	goto aa
S:
	if h == 0 {
		goto ab
	}
ac:
	a8 = o + r<<(uint(k)%32)<<2
	if h == 0 {
		goto ad
	}
ae:
	if h == 0 {
		goto af
	}
	ba = n
ag:
	bb = r + 1
	bc = ba
	goto T
ab:
	base.MemoryCopy(m, j+8, n, f)
	goto ac
ad:
	base.MemoryCopy(m, n, a8, f)
	goto ae
af:
	a9 = j + 8
	base.MemoryCopy(m, a8, a9, f)
	ba = a9
	goto ag
y:
	if l <= u {
		O = ad
		y = ae
		z = s
		goto a
	}
	cx = base.B2i32(l <= i)
	if l <= i {
		O = i
		y = cx
		z = s
		goto a
	}
	af = l
	K = i
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = o + K<<(uint(k)%32)<<2
	if h == 0 {
		goto ai
	}
aj:
	L = o + af<<(uint(k)%32)<<2
	if h == 0 {
		goto ak
	}
al:
	if h == 0 {
		goto am
	}
an:
	x = af - 1
	cy = base.B2i32(x <= u)
	if x <= u {
		O = K
		y = cy
		z = L
		goto a
	}
	N = K + 1
	cz = base.B2i32(N < x)
	if N < x {
		af = x
		K = N
		goto ah
	}
	O = N
	y = cz
	z = L
a:
	A = i + J
	ag = base.B2i32(q < i)
	if ag == 0 {
		goto ao
	}
	bn = O
ap:
	bo = i - 1
	if q < i {
		goto aq
	}
	bp = l
ar:
	if q < i {
		goto as
	}
	bq = A
at:
	aM = A
	aN = ag
	V = bn
	aO = bo
	W = y
	l = bp
	p = bq
	aP = z
	aQ = J
	aR = u
	goto l
ai:
	base.MemoryCopy(m, j+8, bl, f)
	goto aj
ak:
	base.MemoryCopy(m, bl, L, f)
	goto al
am:
	base.MemoryCopy(m, L, j+8, f)
	goto an
au:
	br = A
	bs = ag
	bt = bm
	bu = y
	bv = z
	goto z
ao:
	bm = base.B2i32(q <= A)
	if q <= A {
		goto au
	}
	bn = bm
	goto ap
aq:
	bp = bo
	goto ar
as:
	bq = p
	goto at
A:
	P = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if cB&32 != 0 {
		goto av
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P+16)))
	bw = cC
aw:
	cD = *(*int32)(unsafe.Add(a, uint32(bw+i<<(uint(k)%32)<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = cD
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ah
	ai = ah << (uint(k) % 32)
	bx = ah
	aj = P
	goto B
av:
	bw = P + 8
	goto aw
C:
	m.StepsLeft = b - 1
	cF = Fn202(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	by = 1
	cG = m.G1
	if cG == by {
		bz = ai
		bA = bx
		bB = aj
		bC = bt
		bD = i
		bE = bu
		bF = bv
		bG = J
		bH = u
		bI = by
		goto c
	}
	goto b
D:
	m.G0 = j + 16
	goto E
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, bS, bT, bU, bV, bW, w, bX, bY, bZ, b0, b1, b2, b3, d, e int32
	var n, as, f, a9, ba, b4, b5, b6, b7, b8, b9, ca, o, cb, bb, at int32
	var c, cc, F, cd, ce, bc, O, cf, bd, cg, G, ch, x, ci, cj, be int32
	var ck, cl, au, P, cm, bf, cn, co, av, cp, bg, k, cq, cr, bh, bi int32
	var cs, ct, aw, Q, cu, ax, cv, cw, cx, cy, cz, R, cA, cB, cC, cD int32
	var H, S, ay, az, cE, cF, cG, cH, cI, cJ, cK, T, cL, bj, cM, cN int32
	var y, cO, U, cP, bk, bl, aA, cQ, cR, bm, cS, aB, cT, aC, cU, cV int32
	var cW, aD, aE, aF, aG, cX, cY, cZ, c0, c1, c2, V, c3, c4, c5, aH int32
	var bn, c6, aI, c7, g, h, c8, c9, da, db, dc, dd, W, de, df, dg int32
	var dh, X, aJ, aK, aL, di, dj, dk, dl, dm, dn, do, dp, bo, bp, dq int32
	var dr, bq, ds, dt, du, dv, dw, dx, dy, Y, dz, dA, dB, br, dC, Z int32
	var dD, dE, aa, dF, dG, dH, bs, I, B, dI, bt, bu, aM, C, D, dJ int32
	var aN, dK, ab, dL, dM, aO, dN, aP, ac, E, dO, bv, dP, J, dQ, q int32
	var bw, dR, l, dS, bx, dT, dU, aQ, ad, ae, dV, dW, dX, aR, dY, by int32
	var bz, dZ, p, d0, bA, bB, d1, d2, aS, af, ag, d3, aT, d4, d5, d6 int32
	var d7, d8, ah, d9, ea, eb, ec, K, ai, aU, aV, ed, ee, ef, eg, eh int32
	var ei, ej, aj, ek, bC, el, em, z, en, ak, eo, bD, bE, aW, ep, eq int32
	var bF, er, aX, es, aY, et, eu, ev, aZ, a0, a1, a2, ew, ex, ey, ez int32
	var eA, eB, al, eC, eD, eE, a3, eF, a4, eG, j, i, eH, L, eI, eJ int32
	var eK, eL, eM, eN, am, eO, eP, eQ, eR, an, a5, a6, a7, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, bG, bH, e0, e1, bI, e2, e3, e4, e5, e6, e7 int32
	var e8, ao, e9, fa, fb, bJ, fc, ap, fd, fe, aq, ff, fg, fh, bK, N int32
	var a8, fi, fj, bL, bM, bN, fk, bO, bP, bQ, bR, fl, r, s, t, u int32
	var v, fm, fn, fo, fp, fq, fr, A, fs, ft, fu int32
	ar = 0
	bS = m.G1
	if bS == 2 {
		goto p
	}
	d = l0
	e = l1
	n = l2
	as = l3
	f = l4
	a9 = ar
	ba = ar
q:
	b4 = m.G1
	if b4 == 2 {
		goto r
	}
	o = ar
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	at = a9
	c = ba
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	F = at
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	O = F
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	G = O
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	P = G
C:
	cm = m.G1
	bf = 0
	if base.B2i32(cm == bf)|base.B2i32(o == bf) != 0 {
		goto D
	}
	av = c
E:
	cp = m.G1
	if cp == 0 {
		I = P
		B = av
		goto d
	}
	bg = P
	k = av
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	Q = bg
H:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	aI = k
J:
	c7 = m.G1
	if c7 == 0 {
		I = Q
		B = aI
		goto d
	}
	g = Q
	h = aI
a:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	Z = h
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	aa = g
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
	bs = Z
P:
	I = aa
	B = bs
d:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
	bu = d
R:
	aM = bu
	C = I
	D = B
k:
	dJ = m.G1
	if dJ != 0 {
		goto S
	}
	aN = base.B2i32(e&1 == 0)
T:
	dK = m.G1
	if dK == 0 {
		goto U
	}
	ac = aN
	E = n
V:
	dO = m.G1
	if dO == 0 {
		goto W
	}
	J = ac
X:
	dQ = m.G1
	if dQ == 0 {
		goto Y
	}
	ad = J
	ae = E
Z:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 4) != 0 {
		goto aa
	}
	aR = ad
ab:
	dY = m.G1
	if dY == 0 {
		N = aR
		a8 = ae
		goto l
	}
	by = aR
	bz = ae
ac:
	dZ = m.G1
	if dZ == 0 {
		goto ad
	}
	af = by
	ag = bz
ae:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
	a4 = af
ag:
	eG = m.G1
	if eG == 0 {
		N = a4
		a8 = ag
		goto l
	}
	j = a4
	i = ag
b:
	eH = m.G1
	if eH != 0 {
		goto ah
	}
	L = f + 4
ai:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(o == 6) != 0 {
		goto aj
	}
	ap = i
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	aq = L
am:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(o == 7) != 0 {
		goto an
	}
	bK = aq
ao:
	N = bK
	a8 = ap
l:
	fi = m.G1
	if fi == 0 {
		goto ap
	}
	bL = N
aq:
	bM = bL
	bN = a8
ar:
	fk = m.G1
	if fk != 0 {
		goto as
	}
	bO = e
	bP = 4
at:
	bQ = bO
	bR = bP
au:
	fl = m.G1
	if fl == 0 {
		goto av
	}
e:
	m.StepsLeft = b
	return
p:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bX
	e = b3
	n = bY
	as = bZ
	f = b0
	a9 = b1
	ba = b2
	goto q
c:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = v
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 28
	m.StepsLeft = b
	return
r:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	o = ca
	goto s
t:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	at = base.B2i32(bb != 10)
	c = bb
	goto u
v:
	if at != 0 {
		F = base.B2i32(d&c&1 == 0)
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = e
	bQ = n
	bR = 8
	goto au
x:
	if F != 0 {
		goto m
	}
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if ce&1 != 0 {
		goto m
	}
	if c < d {
		aM = d
		C = F
		D = c
		goto k
	}
	if d < c {
		goto aw
	}
	bc = 0
ax:
	I = F
	B = bc
	goto d
m:
	O = base.B2i32(d == 0)
	goto y
aw:
	bc = -1
	goto ax
z:
	if O != 0 {
		g = O
		h = c
		goto a
	}
	bd = d & 3
	if bd != 0 {
		g = bd
		h = c
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	G = cg&31 - 4
	goto A
B:
	switch G {
	case 0:
		bg = G
		k = c
		goto F
	case 1:
	default:
		g = G
		h = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[10]))
	if x != ci {
		g = x
		h = c
		goto a
	}
	if c == 0 {
		g = x
		h = c
		goto a
	}
	if c&3 != 0 {
		g = x
		h = c
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj&31 != 5 {
		g = x
		h = c
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ck = base.B2i32(be != x)
	if be != x {
		g = ck
		h = c
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	au = cl & 4
	if au != 0 {
		g = au
		h = c
		goto a
	}
	P = au
	goto C
D:
	m.StepsLeft = b - 1
	cn = Fn4086(m, d, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = d
		s = n
		t = P
		u = c
		v = 0
		goto c
	}
	av = cn
	goto E
G:
	cr = base.B2i32(k == 0)
	if k == 0 {
		g = cr
		h = k
		goto a
	}
	bh = k & 3
	if bh != 0 {
		g = bh
		h = k
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = base.B2i32(bi&31 != 4)
	if bi&31 != 4 {
		g = cs
		h = k
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aw = ct & 2
	if aw != 0 {
		g = aw
		h = k
		goto a
	}
	Q = aw
	goto H
I:
	ax = 0
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	H = d
	S = k
	ay = ax
	az = ax
az:
	cE = m.G1
	if cE == 2 {
		goto aA
	}
	T = ax
aB:
	cL = m.G1
	bj = 0
	if base.B2i32(cL == bj)|base.B2i32(T == bj) != 0 {
		goto aC
	}
	y = ay
aD:
	cO = m.G1
	if cO != 0 {
		goto aE
	}
	U = base.B2i32(y == 2)
aF:
	cP = m.G1
	if cP == 0 {
		goto aG
	}
	aA = H
aH:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
	aB = aA
aJ:
	cT = m.G1
	if cT == 0 {
		goto aK
	}
	aC = aB
aL:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(T == 2) != 0 {
		goto aM
	}
aN:
	cW = m.G1
	if cW == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = 1
	c6 = m.G1
	if c6 == bn {
		r = d
		s = n
		t = Q
		u = k
		v = bn
		goto c
	}
	aI = aH
	goto J
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	H = cA
	S = cD
	ay = cB
	az = cC
	goto az
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aG
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aH = 0
	goto f
aA:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	T = cK
	goto aB
aC:
	m.StepsLeft = b - 1
	cM = Fn2656(m, H, S)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aD = H
		aE = ay
		aF = az
		aG = 0
		goto g
	}
	y = cM
	goto aD
aE:
	U = az
	goto aF
aG:
	if U != 0 {
		aC = H
		goto aL
	}
	bk = 0
	bl = base.B2i32(y&1 == bk)
	if bl != bk {
		aA = bl
		goto aH
	}
	aH = y >> 1
	goto f
aI:
	m.StepsLeft = b - 1
	cR = Fn2657(m, y)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cS = m.G1
	if cS == bm {
		aD = aA
		aE = y
		aF = U
		aG = bm
		goto g
	}
	aB = cR
	goto aJ
aK:
	aH = aB
	goto f
aM:
	m.StepsLeft = b - 1
	Fn515(m, aC, S)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aD = aC
		aE = y
		aF = U
		aG = 2
		goto g
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c9 = m.G1
	if c9 == 2 {
		goto aP
	}
	X = d
	aJ = 135
	aK = 1
	aL = f
aQ:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aR
	}
	bo = 0
aS:
	if base.B2i32(di == 0)|base.B2i32(bo == 0) != 0 {
		goto aT
	}
	bq = X
aU:
	ds = m.G1
	if ds == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dC = m.G1
	if dC == 1 {
		r = d
		s = n
		t = g
		u = h
		v = 2
		goto c
	}
	Z = br
	goto L
aP:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	df = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = de
	aJ = df
	aK = dg
	aL = dh
	goto aQ
aW:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	br = 0
	goto n
aR:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bo = dp
	goto aS
aT:
	bp = 1
	m.StepsLeft = b - 1
	dq = Fn4948(m, X, aJ, aK, aL, bp)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bp {
		goto aW
	}
	bq = dq
	goto aU
aV:
	br = bq
	goto n
M:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = dE
	goto N
O:
	m.StepsLeft = b - 1
	dG = Fn355(m, Z, d, aa)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		r = d
		s = n
		t = aa
		u = Z
		v = 3
		goto c
	}
	bs = dG
	goto P
Q:
	if 0 <= B {
		aM = d
		C = I
		D = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	bt = f + 8
	*(*int32)(unsafe.Add(a, uint32(bt))) = n
	bu = bt
	goto R
S:
	aN = aM
	goto T
U:
	if aN != 0 {
		aP = n
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dL = base.B2i32(ab&1 == 0)
	if ab&1 == 0 {
		aP = dL
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aO = dM & 1
	if aO != 0 {
		aP = aO
		goto h
	}
	dN = base.B2i32(ab < e)
	if ab < e {
		bM = dN
		bN = aO
		goto ar
	}
	goto e
h:
	ac = base.B2i32(e == 0)
	E = aP
	goto V
W:
	if ac != 0 {
		j = ac
		i = E
		goto b
	}
	bv = e & 3
	if bv != 0 {
		j = bv
		i = E
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	J = dP&31 - 4
	goto X
Y:
	switch J {
	case 0:
		by = J
		bz = E
		goto ac
	case 1:
	default:
		j = J
		i = E
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	dR = base.B2i32(q != bw)
	if q != bw {
		j = dR
		i = q
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l == 0 {
		j = l
		i = q
		goto b
	}
	if l&3 != 0 {
		j = l
		i = q
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if dS&31 != 5 {
		j = l
		i = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dT = base.B2i32(bx != q)
	if bx != q {
		j = l
		i = dT
		goto b
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aQ = dU & 4
	if aQ != 0 {
		j = l
		i = aQ
		goto b
	}
	ad = l
	ae = aQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dW = Fn4086(m, e, ad)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		r = ad
		s = ae
		t = C
		u = D
		v = 4
		goto c
	}
	aR = dW
	goto ab
ad:
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	d0 = base.B2i32(p == 0)
	if p == 0 {
		j = p
		i = d0
		goto b
	}
	bA = p & 3
	if bA != 0 {
		j = p
		i = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	d1 = base.B2i32(bB&31 != 4)
	if bB&31 != 4 {
		j = p
		i = d1
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aS = d2 & 2
	if aS != 0 {
		j = p
		i = aS
		goto b
	}
	af = p
	ag = aS
	goto ae
af:
	aT = 0
	d4 = m.G1
	if d4 == 2 {
		goto aX
	}
	K = e
	ai = af
	aU = aT
	aV = aT
aY:
	ed = m.G1
	if ed == 2 {
		goto aZ
	}
	aj = aT
a0:
	ek = m.G1
	bC = 0
	if base.B2i32(ek == bC)|base.B2i32(aj == bC) != 0 {
		goto a1
	}
	z = aU
a2:
	en = m.G1
	if en != 0 {
		goto a3
	}
	ak = base.B2i32(z == 2)
a4:
	eo = m.G1
	if eo == 0 {
		goto a5
	}
	aW = K
a6:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aj == 1) != 0 {
		goto a7
	}
	aX = aW
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
	aY = aX
ba:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aj == 2) != 0 {
		goto bb
	}
bc:
	ev = m.G1
	if ev == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eF = m.G1
	if eF == 1 {
		r = af
		s = ag
		t = C
		u = D
		v = 5
		goto c
	}
	a4 = a3
	goto ag
aX:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ea = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	K = d9
	ai = ec
	aU = ea
	aV = eb
	goto aY
j:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a2
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a1
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	a3 = 0
	goto i
aZ:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aj = ej
	goto a0
a1:
	m.StepsLeft = b - 1
	el = Fn2656(m, K, ai)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		aZ = K
		a0 = aU
		a1 = aV
		a2 = 0
		goto j
	}
	z = el
	goto a2
a3:
	ak = aV
	goto a4
a5:
	if ak != 0 {
		aY = K
		goto ba
	}
	bD = 0
	bE = base.B2i32(z&1 == bD)
	if bE != bD {
		aW = bE
		goto a6
	}
	a3 = z >> 1
	goto i
a7:
	m.StepsLeft = b - 1
	eq = Fn2657(m, z)
	a = m.M
	b = m.StepsLeft
	bF = 1
	er = m.G1
	if er == bF {
		aZ = aW
		a0 = z
		a1 = ak
		a2 = bF
		goto j
	}
	aX = eq
	goto a8
a9:
	a3 = aX
	goto i
bb:
	m.StepsLeft = b - 1
	Fn515(m, aY, ai)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aZ = aY
		a0 = z
		a1 = ak
		a2 = 2
		goto j
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	L = j
	goto ai
aj:
	eJ = m.G1
	if eJ == 2 {
		goto be
	}
	an = e
	a5 = 135
	a6 = 1
	a7 = L
bf:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bg
	}
	bG = 0
bh:
	if base.B2i32(eS == 0)|base.B2i32(bG == 0) != 0 {
		goto bi
	}
	bI = an
bj:
	e2 = m.G1
	if e2 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fc = m.G1
	if fc == 1 {
		r = L
		s = i
		t = C
		u = D
		v = 6
		goto c
	}
	ap = bJ
	goto ak
be:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(am)))
	eP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = eO
	a5 = eP
	a6 = eQ
	a7 = eR
	goto bf
bl:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a7
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bJ = 0
	goto o
bg:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bG = eZ
	goto bh
bi:
	bH = 1
	m.StepsLeft = b - 1
	e0 = Fn4948(m, an, a5, a6, a7, bH)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == bH {
		goto bl
	}
	bI = e0
	goto bj
bk:
	bJ = bI
	goto o
al:
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = fe
	goto am
an:
	m.StepsLeft = b - 1
	fg = Fn355(m, ap, e, aq)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		r = aq
		s = ap
		t = C
		u = D
		v = 7
		goto c
	}
	bK = fg
	goto ao
ap:
	fj = base.B2i32(N <= 0)
	if N <= 0 {
		goto e
	}
	bL = fj
	goto aq
as:
	bO = bN
	bP = bM
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(bR+f))) = bQ
	*(*int32)(unsafe.Add(a, uint32(f+12))) = as
	goto e
}
func Fn833(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bS, bT, bU, bV, bW, e, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, u, A, W, aR, aS, B, X, aT, Y, Z, C, b8, b9, ca int32
	var cb, cc, cd, ce, D, cf, cg, aU, ch, E, c, h, ci, aV, aW, o int32
	var i, aX, aY, aa, cj, ck, v, ab, cl, aZ, cm, cn, j, co, cp, a0 int32
	var F, ac, ad, ae, cq, af, ag, ah, cr, a1, ai, a2, a3, a4, a5, cs int32
	var a6, aj, a7, G, ak, al, ct, cu, a8, cv, a9, cw, ba, am, H, cx int32
	var bb, cy, cz, k, p, bc, bd, q, w, cA, be, cB, I, an, cC, bf int32
	var cD, cE, cF, cG, cH, bg, cI, cJ, r, bh, cK, cL, cM, cN, cO, cP int32
	var cQ, J, cR, K, cS, cT, cU, x, cV, bi, cW, cX, y, cY, ao, ap int32
	var cZ, bj, c0, c1, bk, bl, c2, c3, c4, aq, ar, as, c5, c6, c7, c8 int32
	var c9, da, bm, db, dc, dd, bn, de, l, df, dg, at, bo, bp, s, au int32
	var dh, L, di, bq, br, N, bs, bt, bu, dj, O, dk, av, bv, bw, aw int32
	var ax, dl, P, dm, ay, dn, do, t, az, n, Q, bx, aA, by, g, bz int32
	var bA, aB, bB, bC, bD, dp, R, dq, aC, bE, bF, aD, bG, bH, bI, dr int32
	var S, ds, bJ, bK, dt, T, du, aE, dv, aF, aG, aH, z, U, V, dw int32
	var dx, bL, bM, bN, bO, bP, bQ, dy, bR, dz, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, dA, dB, dC, dD, dE, dF, f, dG, dH, dI int32
	d = 0
	bS = m.G1
	if bS == 2 {
		goto g
	}
	u = l0
	A = l1
	W = d
	aR = d
	aS = d
	B = d
	X = d
	aT = d
	Y = d
	Z = d
	C = d
h:
	b8 = m.G1
	if b8 == 2 {
		goto i
	}
	D = d
j:
	cf = m.G1
	if cf == 0 {
		goto k
	}
	E = aR
	c = aS
	h = aT
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	aW = E
	o = Y
n:
	i = A
	aX = W
	aY = aW
	aa = Z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto p
	}
	v = aX
	ab = aY
q:
	cl = m.G1
	aZ = 0
	if base.B2i32(cl == aZ)|base.B2i32(D == aZ) != 0 {
		goto r
	}
	j = aa
s:
	co = m.G1
	if co == 0 {
		goto t
	}
	ac = i
	ad = v
	ae = ab
u:
	cq = m.G1
	if cq == 0 {
		aj = ac
		a7 = ad
		G = ae
		ak = o
		al = j
		goto v
	}
	af = ac
	ag = ad
	ah = ae
w:
	cr = m.G1
	if j != 0 {
		goto x
	}
	a1 = 1
y:
	if a1 == 0 {
		k = u
		p = af
		bc = ag
		bd = ah
		q = o
		w = j
		goto z
	}
	ai = af
	a2 = ag
	a3 = ah
	a4 = o
	a5 = j
A:
	cs = m.G1
	if cs != 0 {
		goto B
	}
	a6 = ai
C:
	aj = ai
	a7 = a2
	G = a6
	ak = a4
	al = a5
v:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	am = u
	H = a7
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 1) != 0 {
		goto F
	}
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	k = am
	p = aj
	bc = H
	bd = G
	q = ak
	w = al
z:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	I = B
	an = C
J:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(D == 2) != 0 {
		goto K
	}
	l = X
L:
	df = m.G1
	if df == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
g:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 44
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = bX
	A = b7
	W = bY
	aR = bZ
	aS = b0
	B = b1
	X = b3
	aT = b2
	Y = b4
	Z = b5
	C = b6
	goto h
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aQ
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aP
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 44
	m.StepsLeft = b
	return
i:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	D = ce
	goto j
k:
	cg = m.G0
	aU = cg - 32
	m.G0 = aU
	ch = *(*int32)(unsafe.Add(a, uint32(u+8)))
	E = base.B2i32(uint32(A) < 2)
	c = aU
	h = ch
	goto l
m:
	if E != 0 {
		ai = A
		a2 = W
		a3 = E
		a4 = Y
		a5 = Z
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, _consts[11]))
	aW = aV
	o = h + aV
	goto n
p:
	ck = 17882132
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	v = i * o
	ab = ck
	goto q
r:
	m.StepsLeft = b - 1
	cm = Fn5864(m, v, 3, 131106, -1, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aI = u
		aJ = i
		aK = v
		aL = ab
		aM = B
		aN = o
		aO = aa
		aP = C
		aQ = 0
		goto a
	}
	j = cm
	goto s
t:
	cp = base.B2i32(j != -1)
	if j != -1 {
		af = i
		ag = v
		ah = cp
		goto w
	}
	a0 = base.B2i32(3 < uint32(i))
	F = int32(uint32(i) >> 1)
	if 3 < uint32(i) {
		i = F
		aX = a0
		aY = F
		aa = j
		goto o
	}
	ac = F
	ad = a0
	ae = F
	goto u
x:
	a1 = cr
	goto y
B:
	a6 = a3
	goto C
D:
	cu = *(*int32)(unsafe.Add(a, _consts[13]))
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	cv = *(*int32)(unsafe.Add(a, _consts[14]))
	if cv != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 17882212
O:
	if uint32(a8) <= 76 {
		goto P
	}
	a9 = 0
Q:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[15]))))
	ba = cw + 17809408
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	am = ba
	H = cu
	goto E
P:
	a9 = a8
	goto Q
F:
	m.StepsLeft = b - 1
	Fn1016(m, H, 16803813, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cy = m.G1
	if cy == bb {
		aI = am
		aJ = aj
		aK = H
		aL = G
		aM = B
		aN = ak
		aO = al
		aP = C
		aQ = bb
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	be = k + 4
	cB = *(*int32)(unsafe.Add(a, uint32(be)))
	I = cB
	an = be
	goto J
K:
	bf = 0
	cD = m.G1
	if cD == 2 {
		goto R
	}
	r = 24
	bh = bf
S:
	cK = m.G1
	if cK == 2 {
		goto T
	}
	J = bf
U:
	cR = m.G1
	if cR != 0 {
		goto V
	}
	K = base.B2i32(r < 0)
W:
	cS = m.G1
	if cS == 0 {
		goto X
	}
	x = K
Y:
	cV = m.G1
	bi = 0
	if base.B2i32(cV == bi)|base.B2i32(J == bi) != 0 {
		goto Z
	}
	y = r
aa:
	cY = m.G1
	if cY == 0 {
		goto ab
	}
	ao = y
	ap = x
ac:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(J == 1) != 0 {
		goto ad
	}
ae:
	c1 = m.G1
	if c1 == 0 {
		goto af
	}
	bk = ao
	bl = ap
ag:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(J == 2) != 0 {
		goto ah
	}
ai:
	c4 = m.G1
	if c4 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	de = m.G1
	if de == 1 {
		aI = k
		aJ = p
		aK = bc
		aL = bd
		aM = I
		aN = q
		aO = w
		aP = an
		aQ = 2
		goto a
	}
	l = bn
	goto L
R:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	r = cI
	bh = cJ
	goto S
b:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = as
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aq
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ar
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bn = 0
	goto c
T:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	J = cQ
	goto U
V:
	K = bh
	goto W
X:
	if K != 0 {
		ao = r
		ap = K
		goto ac
	}
	cT = *(*int32)(unsafe.Add(a, _consts[8]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+552)))
	x = cU
	goto Y
Z:
	m.StepsLeft = b - 1
	cW = Fn1430(m, x, r)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aq = r
		ar = x
		as = 0
		goto b
	}
	y = cW
	goto aa
ab:
	if y == 0 {
		bk = y
		bl = x
		goto ag
	}
	bn = y
	goto c
ad:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	bj = 1
	c0 = m.G1
	if c0 == bj {
		aq = ao
		ar = ap
		as = bj
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aq = bk
		ar = bl
		as = 2
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	if p != 0 {
		goto ak
	}
	bQ = I
al:
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dy
	*(*int32)(unsafe.Add(a, uint32(an))) = bQ
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	bR = k + 12
	dz = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = p + dz
	m.G0 = c + 32
	goto N
ak:
	dg = *(*int32)(unsafe.Add(a, _consts[16]))
	at = dg
	bo = I
	bp = p
	s = w + 12
	au = d
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		goto an
	}
	N = at
ao:
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	bt = 0
	if N <= bt {
		goto ap
	}
	bu = bt
aq:
	t = N
	az = N
	n = bu
	Q = bs
d:
	bx = 0
	if az <= bx {
		goto ar
	}
	aA = bx
as:
	by = aA + n
	g = by + s
	bz = g - 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = h
	bA = 12
	*(*int32)(unsafe.Add(a, uint32(g-bA))) = n + s - bA
	aB = w + q*au + n + aA
	if t != 0 {
		goto at
	}
	dp = m.G0
	R = dp - 16
	m.G0 = R
	m.StepsLeft = b - 1
	Fn4418(m, R+12)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(c+28) < uint32(dq) {
		goto au
	}
	aC = -1
av:
	*(*int32)(unsafe.Add(a, _consts[16])) = aC
	m.G0 = R + 16
	bE = *(*int32)(unsafe.Add(a, _consts[11]))
	bF = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	aD = g - 8
	bG = 0
	if aC <= bG {
		goto aw
	}
	bH = bG
ax:
	*(*int32)(unsafe.Add(a, uint32(aD))) = s + (n + bH) - 12
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	if bI != 0 {
		aF = bI
		goto e
	}
	dr = m.G0
	S = dr - 16
	m.G0 = S
	m.StepsLeft = b - 1
	Fn4418(m, S+12)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if uint32(c+28) < uint32(ds) {
		goto ay
	}
	bJ = -1
az:
	*(*int32)(unsafe.Add(a, _consts[16])) = bJ
	m.G0 = S + 16
	bK = *(*int32)(unsafe.Add(a, _consts[16]))
	if bK != 0 {
		aF = bK
		goto e
	}
	dt = m.G0
	T = dt - 16
	m.G0 = T
	m.StepsLeft = b - 1
	Fn4418(m, T+12)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if uint32(c+28) < uint32(du) {
		goto aA
	}
	aE = -1
aB:
	*(*int32)(unsafe.Add(a, _consts[16])) = aE
	m.G0 = T + 16
	dv = *(*int32)(unsafe.Add(a, _consts[16]))
	aG = aE
	aH = dv
	z = bE
	U = aD
	V = g
f:
	dw = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = dw - z
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	bL = 0
	if bL < aG {
		goto aC
	}
	bM = bL - z
aD:
	*(*int32)(unsafe.Add(a, uint32(U))) = dx + bM
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bo
	*(*int32)(unsafe.Add(a, uint32(g+4))) = k
	bN = q + s
	bO = 1
	bP = bp - bO
	if bP != 0 {
		at = aH
		bo = aB
		bp = bP
		s = bN
		au = au + bO
		goto am
	}
	bQ = bN + (by - q) - 12
	goto al
aE:
	dj = m.G0
	O = dj - 16
	m.G0 = O
	m.StepsLeft = b - 1
	Fn4418(m, O+12)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(c+24) < uint32(dk) {
		goto aF
	}
	av = -1
aG:
	*(*int32)(unsafe.Add(a, _consts[16])) = av
	m.G0 = O + 16
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	bw = 0
	if av <= bw {
		goto aH
	}
	aw = bw
aI:
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
	if ax != 0 {
		goto aJ
	}
	dl = m.G0
	P = dl - 16
	m.G0 = P
	m.StepsLeft = b - 1
	Fn4418(m, P+12)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if uint32(c+28) < uint32(dm) {
		goto aK
	}
	ay = -1
aL:
	*(*int32)(unsafe.Add(a, _consts[16])) = ay
	m.G0 = P + 16
	dn = *(*int32)(unsafe.Add(a, _consts[11]))
	do = *(*int32)(unsafe.Add(a, _consts[16]))
	t = do
	az = ay
	n = aw
	Q = dn
	goto d
an:
	dh = m.G0
	L = dh - 16
	m.G0 = L
	m.StepsLeft = b - 1
	Fn4418(m, L+12)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(c+24) < uint32(di) {
		goto aM
	}
	bq = -1
aN:
	*(*int32)(unsafe.Add(a, _consts[16])) = bq
	m.G0 = L + 16
	br = *(*int32)(unsafe.Add(a, _consts[16]))
	if br == 0 {
		goto aE
	}
	N = br
	goto ao
aM:
	bq = 1
	goto aN
ap:
	bu = bs
	goto aq
aF:
	av = 1
	goto aG
aH:
	aw = bv
	goto aI
aJ:
	t = ax
	az = ax
	n = aw
	Q = bv
	goto d
aK:
	ay = 1
	goto aL
ar:
	aA = h - Q
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	bB = 0
	if t <= bB {
		goto aO
	}
	bC = bB
aP:
	bD = 12
	*(*int32)(unsafe.Add(a, uint32(g-8))) = s + (bC + n) - bD
	aG = t
	aH = t
	z = Q
	U = aB + 4
	V = aB + bD
	goto f
aO:
	bC = h
	goto aP
au:
	aC = 1
	goto av
aw:
	bH = bF
	goto ax
e:
	aG = aF
	aH = aF
	z = bE
	U = aD
	V = g
	goto f
ay:
	bJ = 1
	goto az
aA:
	aE = 1
	goto aB
aC:
	bM = z
	goto aD
}
func Fn945(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cs, ct, cu, cv, cw, E, cx, cy, cz, cA, cB, cC, F, az, be int32
	var K, l, bf, cD, cE, cF, cG, cH, cI, cJ, d, cK, bg, bh, aA, o int32
	var cL, bi, cM, cN, n, cO, cP, ab, cQ, cR, cS, cT, cU, cV, bj, cW int32
	var cX, ac, aB, cY, cZ, c0, c1, c2, c3, c4, c5, bk, c6, c7, bl, c8 int32
	var c9, da, db, dc, dd, de, bm, df, dg, dh, bn, bo, di, ad, dj, dk int32
	var dl, bp, p, ae, dm, dn, do, aC, dp, aD, bq, aE, aF, aG, dq, af int32
	var dr, ds, dt, du, dv, L, dw, dx, dy, dz, dA, aH, ag, br, aI, bs int32
	var dB, dC, dD, dE, dF, dG, dH, aJ, dI, bt, aK, aL, aM, dJ, bu, dK int32
	var dL, G, dM, bv, dN, dO, bw, aN, dP, bx, dQ, dR, by, bz, bA, dS int32
	var dT, dU, dV, dW, dX, N, dY, dZ, d0, bB, d1, c, d2, d3, ah, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, O, ec, ed, ee, ef, eg, eh, ei, bC int32
	var ej, bD, ai, ek, bE, bF, el, em, bG, en, eo, ep, eq, er, es, bH int32
	var et, eu, ev, ew, ex, bI, ey, aj, ez, eA, eB, bJ, eC, eD, ak, eE int32
	var eF, eG, eH, eI, eJ, bK, eK, eL, al, aO, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, bL, eU, eV, bM, eW, eX, eY, eZ, e0, e1, e2, bN, e3, e4 int32
	var e5, bO, e6, am, e7, e8, aP, an, u, e9, bP, fa, fb, aQ, P, bQ int32
	var v, q, aR, fc, bR, fd, fe, bS, ff, fg, w, fh, bT, bU, fi, bV int32
	var Q, fj, fk, fl, fm, R, bW, bX, bY, bZ, b0, S, s, T, x, H int32
	var b1, fn, fo, ao, fp, aS, fq, fr, fs, ft, fu, aT, fv, fw, fx, ap int32
	var aq, U, fy, fz, fA, fB, fC, fD, fE, t, fF, b2, aU, fG, fH, ar int32
	var fI, fJ, b3, fK, k, fL, fM, V, fN, b4, fO, fP, fQ, b5, I, fR int32
	var fS, aV, fT, b6, b7, as, fU, fV, fW, at, fX, W, aW, fY, fZ, f0 int32
	var X, f1, f2, aX, f3, f4, f5, aY, f6, b8, b9, ca, f7, f8, f9, cb int32
	var au, ga, y, z, A, B, gb, gc, gd, ge, gf, gg, aZ, gh, gi, gj int32
	var cc, gk, av, gl, a0, gm, gn, gp, gq, gr, a1, gs, gt, gu, a2, r int32
	var cd, gv, gw, gx, gy, gz, gA, gB, a3, gC, gD, a4, ce, aw, gE, gF int32
	var gG, cf, gH, gI, a5, gJ, ax, gK, gL, cg, gM, ch, gN, ci, cj, gO int32
	var gP, gQ, gR, gS, gT, a6, gU, gV, gW, ck, gX, a7, gY, gZ, g0, a8 int32
	var g1, cl, a9, cm, cn, co, Y, C, Z, g2, g3, ay, cp, g4, g5, g6 int32
	var g7, aa, g8, g9, ha, cq, hb, hc, ba, bb, bc, bd, hd, cr, he, hf int32
	var hg, e, f, g, h, i, j, hh, hi, hj, hk, hl, hm, J, hn, ho int32
	var hp int32
	_, _ = hb, he
	D = 0
	cs = m.G1
	if cs == 2 {
		goto o
	}
	F = l0
	az = D
	be = D
	K = D
	l = D
	bf = D
p:
	cD = m.G1
	if cD == 2 {
		goto q
	}
	d = D
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	aA = be
	o = bf
t:
	cL = m.G1
	bi = 0
	if base.B2i32(cL == bi)|base.B2i32(d == bi) != 0 {
		goto u
	}
	n = aA
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	ab = az
x:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ad = F
z:
	dj = m.G1
	if dj == 0 {
		goto A
	}
	p = ad
	ae = ab
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aC = K
D:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	aF = ae
	aG = aC
F:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	c = aG
H:
	d2 = m.G1
	if d2 == 0 {
		goto I
	}
	ah = aF
J:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
	aj = ah
L:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	bJ = aj
N:
	eC = m.G1
	if eC == 0 {
		goto O
	}
	ak = bJ
P:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
	am = ak
R:
	e7 = m.G1
	if e7 == 0 {
		goto S
	}
	an = p
	u = am
T:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
	v = an
	q = u
	aR = n
V:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 7) != 0 {
		goto W
	}
	bS = aR
X:
	ff = m.G1
	if ff == 0 {
		goto Y
	}
	w = bS
Z:
	fh = m.G1
	if fh == 0 {
		goto aa
	}
	Q = l
ab:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 8) != 0 {
		goto ac
	}
ad:
	fl = m.G1
	if fl == 0 {
		goto ae
	}
	bY = q
	bZ = w
	b0 = Q
af:
	S = bY
	s = bZ
	T = b0
c:
	x = v
	H = S
	b1 = T
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto ah
	}
	ao = b1
ai:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 9) != 0 {
		goto aj
	}
	av = ao
ak:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 10) != 0 {
		goto al
	}
	a7 = av
am:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 11) != 0 {
		goto an
	}
	a8 = a7
ao:
	g1 = m.G1
	if g1 == 0 {
		goto ap
	}
	cm = x
	cn = H
aq:
	co = cm
	Y = cn
	C = s
	Z = a8
ar:
	g2 = m.G1
	g3 = m.G1
	if g3 != 0 {
		goto as
	}
	ay = base.B2i32(C == 2)
at:
	if ay != 0 {
		goto au
	}
	cp = 1
av:
	if cp != 0 {
		goto aw
	}
ax:
	g6 = m.G1
	if g6 == 0 {
		goto ay
	}
	aa = ay
az:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(d == 13) != 0 {
		goto aA
	}
aB:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 14) != 0 {
		goto aC
	}
aD:
	ba = aa
	bb = Y
	bc = C
	bd = Z
e:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(d == 15) != 0 {
		goto aE
	}
aF:
	hg = m.G1
	if hg == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = cx
	az = cC
	be = cy
	K = cz
	l = cA
	bf = cB
	goto p
a:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = j
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = o
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 24
	m.StepsLeft = b
	return 0
q:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	d = cJ
	goto r
s:
	bg = m.G0
	bh = bg - 16
	m.G0 = bh
	aA = bg
	o = bh
	goto t
u:
	m.StepsLeft = b - 1
	cM = Fn1043(m, F, 17109288)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		e = F
		f = az
		g = aA
		h = K
		i = l
		j = 0
		goto a
	}
	n = cM
	goto v
w:
	cP = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = cP
	goto x
y:
	cR = m.G1
	if cR == 2 {
		goto aH
	}
	ac = F
	aB = ab
aI:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto aJ
	}
	bk = 0
aK:
	if base.B2i32(cY == 0)|base.B2i32(bk == 0) != 0 {
		goto aL
	}
	bl = ac
aM:
	c8 = m.G1
	if c8 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = 1
	di = m.G1
	if di == bo {
		e = F
		f = ab
		g = n
		h = K
		i = l
		j = bo
		goto a
	}
	ad = bn
	goto z
aH:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bj)))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ac = cW
	aB = cX
	goto aI
aO:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = aB
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bn = 0
	goto f
aJ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bk = c5
	goto aK
aL:
	m.StepsLeft = b - 1
	c6 = Fn4807(m, ac, aB, 2)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aO
	}
	bl = c6
	goto aM
aN:
	bn = bl
	goto f
A:
	dk = *(*int32)(unsafe.Add(a, _consts[18]))
	if ad == 2 {
		goto aP
	}
	bp = ad
aQ:
	p = bp
	ae = dk
	goto B
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = dl
	goto aQ
C:
	m.StepsLeft = b - 1
	dn = Fn2825(m, p, ae)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		e = p
		f = ae
		g = n
		h = K
		i = l
		j = 2
		goto a
	}
	aC = dn
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	aD = aC & -3
	if aD != 0 {
		goto aR
	}
	bq = 16938476
aS:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bq
	if aD != 0 {
		goto aT
	}
	aE = 16938476
aU:
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	aF = aE
	aG = aD
	goto F
aR:
	bq = 16909086
	goto aS
aT:
	aE = 16909121
	goto aU
G:
	af = 0
	dr = m.G1
	if dr == 2 {
		goto aV
	}
	aH = 16893690
	ag = o
	br = af
	aI = af
	bs = af
aW:
	dB = m.G1
	if dB == 2 {
		goto aX
	}
	aJ = af
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	aL = br
	aM = bs
a0:
	dJ = m.G1
	bu = 0
	if base.B2i32(dJ == bu)|base.B2i32(aJ == bu) != 0 {
		goto a1
	}
	G = aL
a2:
	dM = m.G1
	if dM == 0 {
		goto a3
	}
	aN = aI
a4:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aJ == 1) != 0 {
		goto a5
	}
a6:
	dR = m.G1
	if dR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d1 = m.G1
	if d1 == 1 {
		e = p
		f = aF
		g = n
		h = aG
		i = l
		j = 3
		goto a
	}
	c = bB
	goto H
aV:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 20
	dv = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	dx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = dw
	ag = dA
	br = dx
	aI = dy
	bs = dz
	goto aW
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bA
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aM
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	bB = 0
	goto g
aX:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aJ = dH
	goto aY
aZ:
	bt = m.G0
	aK = bt - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ag
	aL = bt
	aM = aK
	goto a0
a1:
	m.StepsLeft = b - 1
	dK = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		by = aL
		bz = aI
		bA = 0
		goto h
	}
	G = dK
	goto a2
a3:
	bv = G + 12
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if dN&32 != 0 {
		goto a8
	}
	bw = bv
a9:
	aN = bw
	goto a4
a8:
	dO = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = dO
	goto a9
a5:
	m.StepsLeft = b - 1
	Fn3923(m, G, aN, aH, ag)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dQ = m.G1
	if dQ == bx {
		by = G
		bz = aN
		bA = bx
		goto h
	}
	goto a6
a7:
	m.G0 = aM + 16
	bB = G
	goto g
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ah = d3
	goto J
K:
	d5 = m.G1
	if d5 == 2 {
		goto ba
	}
	O = ah
bb:
	ec = m.G1
	if ec == 2 {
		goto bc
	}
	bC = 0
bd:
	ej = m.G1
	if ej == 0 {
		goto be
	}
	ai = O
bf:
	ek = m.G1
	bE = 0
	if base.B2i32(ek == bE)|base.B2i32(bC == bE) != 0 {
		goto bg
	}
	bG = ai
bh:
	en = m.G1
	if en == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ey = m.G1
	if ey == 1 {
		e = p
		f = ah
		g = n
		h = c
		i = l
		j = 4
		goto a
	}
	aj = bI
	goto L
ba:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	O = eb
	goto bb
bj:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bF
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + bH
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ai
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + bH
	bI = 0
	goto i
bc:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bC = ei
	goto bd
be:
	if 170 < uint32(O) {
		goto bk
	}
	bD = O
bl:
	ai = bD
	goto bf
bk:
	bD = int32(uint32(O) >> 4)
	goto bl
bg:
	bF = 0
	m.StepsLeft = b - 1
	el = Fn4333(m, ai, bF)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto bj
	}
	bG = el
	goto bh
bi:
	bI = bG
	goto i
M:
	m.StepsLeft = b - 1
	eA = Fn4079(m, c, aj)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		e = p
		f = aj
		g = n
		h = c
		i = l
		j = 5
		goto a
	}
	bJ = eA
	goto N
O:
	eD = *(*int32)(unsafe.Add(a, _consts[19]))
	ak = eD
	goto P
Q:
	eF = m.G1
	if eF == 2 {
		goto bm
	}
	al = p
	aO = ak
bn:
	eM = m.G1
	eN = m.G1
	if eN == 2 {
		goto bo
	}
	bL = 0
bp:
	if base.B2i32(eM == 0)|base.B2i32(bL == 0) != 0 {
		goto bq
	}
	bM = al
br:
	eW = m.G1
	if eW == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e6 = m.G1
	if e6 == 1 {
		e = p
		f = ak
		g = n
		h = c
		i = l
		j = 6
		goto a
	}
	am = bO
	goto R
bm:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 8
	eJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	al = eK
	aO = eL
	goto bn
bt:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = al
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aO
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	bO = 0
	goto j
bo:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bL = eT
	goto bp
bq:
	m.StepsLeft = b - 1
	eU = Fn4807(m, al, aO, 2)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bt
	}
	bM = eU
	goto br
bs:
	bO = bM
	goto j
S:
	if am == 2 {
		goto bu
	}
	aP = am
bv:
	an = base.B2i32(aP == 0)
	u = aP
	goto T
bu:
	e8 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aP = e8
	goto bv
U:
	if an != 0 {
		ba = an
		bb = u
		bc = n
		bd = l
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP&8192 != 0 {
		goto bw
	}
	fa = *(*int32)(unsafe.Add(a, uint32(u+16)))
	fb = *(*int32)(unsafe.Add(a, uint32(u+8)))
	aQ = fa
	P = fb
bx:
	bQ = base.B2i32(P <= 0)
	if P <= 0 {
		ba = aQ
		bb = P
		bc = bQ
		bd = l
		goto e
	}
	v = aQ
	q = P
	aR = bQ
	goto V
bw:
	aQ = u + 8
	P = int32(uint32(bP)>>15) & 127
	goto bx
W:
	bR = 1
	m.StepsLeft = b - 1
	fd = Fn4020(m, c, 16909121, bR)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == bR {
		e = v
		f = q
		g = aR
		h = c
		i = l
		j = 7
		goto a
	}
	bS = fd
	goto X
Y:
	fg = *(*int32)(unsafe.Add(a, uint32(q<<2+v-4)))
	w = fg
	goto Z
aa:
	if w == 0 {
		goto by
	}
	bT = 0
	bU = base.B2i32(w&3 == bT)
	if bU == bT {
		goto bz
	}
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	bV = base.B2i32(fi&31 == 8)
	if bV == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	Q = o + 12
	goto ab
by:
	S = q
	s = 2
	T = l
	goto c
bz:
	S = q
	s = 2
	T = bU
	goto c
bA:
	S = q
	s = 2
	T = bV
	goto c
ac:
	m.StepsLeft = b - 1
	Fn1626(m, w, 601, Q)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		e = v
		f = q
		g = w
		h = c
		i = Q
		j = 8
		goto a
	}
	goto ad
ae:
	fm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fm == 0 {
		goto bB
	}
	R = q - 1
	bW = *(*int32)(unsafe.Add(a, uint32(R<<2+v)))
	bX = base.B2i32(R == 0)
	if R == 0 {
		co = v
		Y = R
		C = bW
		Z = bX
		goto ar
	}
	bY = R
	bZ = bW
	b0 = bX
	goto af
bB:
	S = q
	s = 2
	T = Q
	goto c
ah:
	fo = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = fo
	goto ai
aj:
	aS = 0
	fq = m.G1
	if fq == 2 {
		goto bC
	}
	ap = ao
	aq = aS
	U = aS
bD:
	fy = m.G1
	if fy == 2 {
		goto bE
	}
	t = aS
bF:
	fF = m.G1
	b2 = 0
	if base.B2i32(fF == b2)|base.B2i32(t == b2) != 0 {
		goto bG
	}
	ar = ap
bH:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(t == 1) != 0 {
		goto bI
	}
	k = ar
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
	V = aq
bL:
	fN = m.G1
	if V != 0 {
		goto bM
	}
	b4 = 1
bN:
	if b4 != 0 {
		goto bO
	}
	I = V
bP:
	fR = m.G1
	if fR == 0 {
		goto bQ
	}
	aV = U
bR:
	fT = m.G1
	if fT|aV == 0 {
		goto bS
	}
	as = aV
bT:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(t == 3) != 0 {
		goto bU
	}
	at = I
bV:
	fX = m.G1
	if fX == 0 {
		goto bW
	}
	W = at
	aW = as
bX:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(t == 4) != 0 {
		goto bY
	}
	X = aW
bZ:
	f1 = m.G1
	if f1 == 0 {
		goto b0
	}
	aX = W
b1:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(t == 5) != 0 {
		goto b2
	}
	aY = aX
b3:
	f6 = m.G1
	if aY != 0 {
		goto b4
	}
	b8 = 1
b5:
	if b8 == 0 {
		au = k
		goto d
	}
	b9 = aY
	ca = X
b6:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(t == 6) != 0 {
		goto b7
	}
	cb = k
b8:
	au = cb
d:
	ga = m.G1
	if ga == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gk = m.G1
	if gk == 1 {
		e = x
		f = H
		g = s
		h = c
		i = ao
		j = 9
		goto a
	}
	av = cc
	goto ak
bC:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 12
	fu = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(aT)))
	fw = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ap = fv
	aq = fx
	U = fw
	goto bD
b:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = B
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = y
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = A
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	cc = 0
	goto k
bE:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	t = fE
	goto bF
bG:
	aU = 0
	m.StepsLeft = b - 1
	fG = Fn5004(m, ap, 2801, aU, aU)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		y = ap
		z = aq
		A = U
		B = aU
		goto b
	}
	ar = fG
	goto bH
bI:
	m.StepsLeft = b - 1
	fJ = Fn4036(m, ar)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	fK = m.G1
	if fK == b3 {
		y = ar
		z = aq
		A = U
		B = b3
		goto b
	}
	k = fJ
	goto bJ
bK:
	m.StepsLeft = b - 1
	fM = Fn650(m)
	a = m.M
	b = m.StepsLeft
	V = fM
	goto bL
bM:
	b4 = fN
	goto bN
bO:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(t == 2) != 0 {
		goto ca
	}
	b5 = V
cb:
	I = b5
	goto bP
ca:
	m.StepsLeft = b - 1
	fP = Fn646(m)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		y = k
		z = V
		A = U
		B = 2
		goto b
	}
	b5 = fP
	goto cb
bQ:
	fS = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aV = base.B2i32(fS != 1)
	goto bR
bS:
	m.StepsLeft = b - 1
	b6 = Fn601(m, I)
	a = m.M
	b = m.StepsLeft
	b7 = base.B2i32(b6 == 0)
	if b6 == 0 {
		W = I
		aW = b7
		goto bX
	}
	as = b7
	goto bT
bU:
	m.StepsLeft = b - 1
	fV = Fn3995(m, k)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		y = k
		z = I
		A = as
		B = 3
		goto b
	}
	at = fV
	goto bV
bW:
	if at == 0 {
		b9 = at
		ca = as
		goto b6
	}
	au = k
	goto d
bY:
	m.StepsLeft = b - 1
	fZ = Fn606(m, k)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		y = k
		z = W
		A = aW
		B = 4
		goto b
	}
	X = fZ
	goto bZ
b0:
	f2 = base.B2i32(W == X)
	if W == X {
		au = k
		goto d
	}
	aX = f2
	goto b1
b2:
	m.StepsLeft = b - 1
	f4 = Fn3995(m, k)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		y = k
		z = aX
		A = X
		B = 5
		goto b
	}
	aY = f4
	goto b3
b4:
	b8 = f6
	goto b5
b7:
	m.StepsLeft = b - 1
	f8 = Fn4104(m, k)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		y = k
		z = b9
		A = ca
		B = 6
		goto b
	}
	cb = f8
	goto b8
b9:
	cc = au
	goto k
al:
	a0 = 0
	gm = m.G1
	if gm == 2 {
		goto cc
	}
	a2 = c
	r = av
	cd = a0
cd:
	gv = m.G1
	if gv == 2 {
		goto ce
	}
	a3 = a0
cf:
	gC = m.G1
	if gC == 0 {
		goto cg
	}
	ce = a0
	aw = cd
ch:
	gE = m.G1
	if gE == 0 {
		goto ci
	}
cj:
	gG = m.G1
	cf = 0
	if base.B2i32(gG == cf)|base.B2i32(a3 == cf) != 0 {
		goto ck
	}
	a5 = r
cl:
	gJ = m.G1
	if gJ == 0 {
		goto cm
	}
cn:
	ax = a5
co:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(a3 == 1) != 0 {
		goto cp
	}
	ch = ax
cq:
	gN = m.G1
	if gN == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gX = m.G1
	if gX == 1 {
		e = x
		f = H
		g = s
		h = c
		i = av
		j = 10
		goto a
	}
	a7 = ck
	goto am
cc:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 12
	gr = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(a1)))
	gt = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = gs
	r = gt
	cd = gu
	goto cd
m:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = cj
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aw
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 12
	ck = 0
	goto l
ce:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	a3 = gB
	goto cf
cg:
	gD = m.G0
	a4 = gD - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = r
	ce = base.B2i32(r == 0)
	aw = a4
	goto ch
ci:
	if ce != 0 {
		goto n
	}
	if r&3 != 0 {
		goto n
	}
	gF = *(*int32)(unsafe.Add(a, uint32(r)))
	if gF&31 == 5 {
		ax = r
		goto co
	}
n:
	goto cj
ck:
	m.StepsLeft = b - 1
	gH = Fn2845(m, r, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		ci = r
		cj = 0
		goto m
	}
	a5 = gH
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a5
	goto cn
cp:
	m.StepsLeft = b - 1
	gL = Fn4079(m, a2, ax)
	a = m.M
	b = m.StepsLeft
	cg = 1
	gM = m.G1
	if gM == cg {
		ci = ax
		cj = cg
		goto m
	}
	ch = gL
	goto cq
cr:
	m.G0 = aw + 16
	ck = ch
	goto l
an:
	m.StepsLeft = b - 1
	gZ = Fn4020(m, c, 16920913, 2)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		e = x
		f = H
		g = s
		h = c
		i = a7
		j = 11
		goto a
	}
	a8 = gZ
	goto ao
ap:
	cl = x + 4
	a9 = H - 1
	if a9 != 0 {
		x = cl
		H = a9
		b1 = a8
		goto ag
	}
	cm = cl
	cn = a9
	goto aq
as:
	ay = co
	goto at
au:
	cp = g2
	goto av
aw:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(d == 12) != 0 {
		goto cs
	}
ct:
	goto ax
cs:
	m.StepsLeft = b - 1
	Fn1626(m, C, 602, c)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		e = ay
		f = Y
		g = C
		h = c
		i = Z
		j = 12
		goto a
	}
	goto ct
ay:
	g7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aa = g7 - 2
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4015(m, c, aa)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		e = aa
		f = Y
		g = C
		h = c
		i = Z
		j = 13
		goto a
	}
	goto aB
aC:
	cq = 1
	m.StepsLeft = b - 1
	hb = Fn4020(m, c, 16909086, cq)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == cq {
		e = aa
		f = Y
		g = C
		h = c
		i = Z
		j = 14
		goto a
	}
	goto aD
aE:
	cr = 1
	m.StepsLeft = b - 1
	he = Fn4020(m, c, 16909086, cr)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == cr {
		e = ba
		f = bb
		g = bc
		h = c
		i = bd
		j = 15
		goto a
	}
	goto aF
aG:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
}
func Fn979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, cm, cn, co, cp, cq, C, cr, cs, ct, cu, cv, cw, j, k, J int32
	var n, bb, bc, cx, cy, cz, cA, cB, cC, cD, c, cE, cF, bd, cG, X int32
	var D, cH, be, cI, cJ, cK, cL, cM, bf, cN, cO, Y, ax, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, bg, cX, cY, bh, cZ, c0, c1, c2, c3, c4, c5 int32
	var bi, c6, c7, c8, bj, c9, l, da, ay, bk, bl, bm, Z, db, dc, dd int32
	var de, df, dg, dh, di, r, dj, dk, dl, dm, dn, do, dp, bn, dq, dr int32
	var ds, bo, aa, dt, bp, bq, du, dv, br, dw, dx, dy, dz, dA, dB, bs int32
	var dC, dD, dE, dF, dG, az, bt, dH, aA, dI, ab, aB, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, K, dR, dS, dT, dU, dV, dW, dX, bu, dY, bv, ac int32
	var dZ, bw, bx, d0, d1, by, d2, d3, d4, d5, d6, d7, bz, d8, d9, ea int32
	var eb, ec, bA, ed, bB, aC, L, ee, bC, ef, eg, aD, eh, ei, ej, bD int32
	var bE, ad, ek, el, ae, em, en, eo, ep, eq, er, bF, es, et, af, aE int32
	var eu, ev, ew, ex, ey, ez, eA, eB, bG, eC, eD, bH, eE, eF, eG, eH int32
	var eI, eJ, eK, bI, eL, eM, eN, bJ, eO, N, eP, eQ, aF, ag, aG, u int32
	var eR, ah, eS, eT, aH, O, bK, v, aI, o, aJ, eU, bL, eV, eW, bM int32
	var eX, bN, eY, aK, s, eZ, bO, bP, ai, e0, aL, aj, e1, e2, e3, bQ int32
	var P, bR, bS, bT, bU, bV, E, F, p, w, bW, G, e4, e5, ak, e6 int32
	var aM, e7, e8, e9, fa, fb, aN, fc, fd, fe, al, am, Q, ff, fg, fh int32
	var fi, fj, fk, fl, t, fm, bX, aO, fn, fo, an, fp, fq, bY, fr, i int32
	var fs, ft, R, fu, bZ, fv, fw, fx, b0, H, fy, fz, aP, fA, b1, b2 int32
	var ao, fB, fC, fD, ap, fE, S, aQ, fF, fG, fH, T, fI, fJ, aR, fK int32
	var fL, fM, aS, fN, b3, b4, b5, fO, fP, fQ, b6, aq, fR, x, y, z int32
	var A, fS, fT, fU, fV, fW, fX, aT, fY, fZ, f0, b7, f1, ar, f2, aU int32
	var f3, f4, f5, f6, f7, aV, f8, f9, ga, aW, q, b8, gb, gc, gd, ge int32
	var gf, gg, gh, aX, gi, gj, aY, b9, as, gk, gl, gm, ca, gn, gp, aZ int32
	var gq, at, gr, gs, cb, gt, cc, gu, cd, ce, gv, gw, gx, gy, gz, gA int32
	var a0, gB, gC, gD, cf, gE, a1, gF, gG, gH, a2, gI, cg, a3, ch, ci int32
	var cj, U, V, B, gJ, gK, au, ck, gL, gM, gN, gO, W, gP, gQ, gR int32
	var cl, gS, gT, a4, a5, a6, a7, gU, a8, a9, ba, av, gV, gW, gX, d int32
	var e, f, g, h, gY, gZ, g0, g1, g2, g3, I, g4, g5, g6 int32
	_ = gS
	aw = 0
	cm = m.G1
	if cm == 2 {
		goto p
	}
	j = l0
	k = l1
	J = l2
	n = l3
	bb = aw
	bc = aw
q:
	cx = m.G1
	if cx == 2 {
		goto r
	}
	c = aw
s:
	cE = m.G1
	if cE == 0 {
		goto t
	}
	X = bb
	D = bc
u:
	cH = m.G1
	be = 0
	if base.B2i32(cH == be)|base.B2i32(c == be) != 0 {
		goto v
	}
	l = X
w:
	da = m.G1
	if da == 0 {
		goto x
	}
	Z = J
y:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
	aA = l
A:
	dI = m.G1
	if dI == 0 {
		aC = Z
		L = aA
		goto B
	}
	ab = Z
	aB = aA
C:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(c == 2) != 0 {
		goto D
	}
	bB = aB
E:
	aC = ab
	L = bB
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(c == 3) != 0 {
		goto F
	}
	aD = aC
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(c == 4) != 0 {
		goto H
	}
	bD = aD
I:
	bE = bD
	ad = L
J:
	ek = m.G1
	if ek == 0 {
		goto K
	}
	ae = bE
L:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(c == 5) != 0 {
		goto M
	}
	N = j
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	ag = N
	aG = ae
	u = n
P:
	eR = m.G1
	if eR == 0 {
		goto Q
	}
	v = ag
	aI = aG
	o = u
	aJ = ad
R:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(c == 6) != 0 {
		goto S
	}
	bM = aI
T:
	eX = m.G1
	if eX == 0 {
		goto U
	}
	aK = bM
	s = aJ
V:
	eZ = m.G1
	if eZ == 0 {
		goto W
	}
	aj = aK
X:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(c == 7) != 0 {
		goto Y
	}
Z:
	e3 = m.G1
	if e3 == 0 {
		goto aa
	}
	bT = aj
	bU = o
	bV = s
ab:
	E = bT
	F = bU
	p = bV
c:
	w = v
	bW = E
	G = F
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = m.G1
	if e4 == 0 {
		goto ad
	}
	ak = bW
ae:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(c == 8) != 0 {
		goto af
	}
	ar = ak
ag:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(c == 9) != 0 {
		goto ah
	}
	a1 = ar
ai:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(c == 10) != 0 {
		goto aj
	}
	a2 = a1
ak:
	gI = m.G1
	if gI == 0 {
		goto al
	}
	ch = w
	ci = G
am:
	cj = ch
	U = a2
	V = ci
	B = p
an:
	gJ = m.G1
	gK = m.G1
	if gK != 0 {
		goto ao
	}
	au = base.B2i32(B == 2)
ap:
	if au != 0 {
		goto aq
	}
	ck = 1
ar:
	if ck != 0 {
		goto as
	}
at:
	gN = m.G1
	if gN == 0 {
		goto au
	}
	W = au
av:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(c == 12) != 0 {
		goto aw
	}
ax:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(c == 13) != 0 {
		goto ay
	}
az:
	a4 = W
	a5 = U
	a6 = V
	a7 = B
f:
	gU = m.G1
	if gU == 0 {
		goto aA
	}
	a8 = a4
	a9 = a5
	ba = a6
	av = a7
g:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 14) != 0 {
		goto aB
	}
aC:
	gX = m.G1
	if gX == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = cr
	k = cw
	J = cs
	n = ct
	bb = cu
	bc = cv
	goto q
a:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = h
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = D
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 24
	m.StepsLeft = b
	return 0
r:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	c = cD
	goto s
t:
	cF = m.G0
	bd = cF - 16
	m.G0 = bd
	cG = *(*int32)(unsafe.Add(a, _consts[20]))
	X = cG
	D = bd
	goto u
v:
	cI = m.G1
	if cI == 2 {
		goto aE
	}
	Y = j
	ax = X
aF:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto aG
	}
	bg = 0
aH:
	if base.B2i32(cP == 0)|base.B2i32(bg == 0) != 0 {
		goto aI
	}
	bh = Y
aJ:
	cZ = m.G1
	if cZ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c9 = m.G1
	if c9 == 1 {
		d = j
		e = J
		f = n
		g = X
		h = 0
		goto a
	}
	l = bj
	goto w
aE:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bf)))
	cO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Y = cN
	ax = cO
	goto aF
aL:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = Y
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ax
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	bj = 0
	goto h
aG:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bg = cW
	goto aH
aI:
	m.StepsLeft = b - 1
	cX = Fn4807(m, Y, ax, 2)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aL
	}
	bh = cX
	goto aJ
aK:
	bj = bh
	goto h
x:
	switch l {
	case 0:
		bE = J
		ad = l
		goto J
	default:
	case 2:
		ab = J
		aB = l
		goto C
	}
	ay = base.B2i32(l&255 == 14)
	if ay == 0 {
		goto aM
	}
	bm = ay
aN:
	Z = bm
	goto y
aM:
	if l&3 != 0 {
		a8 = j
		a9 = ay
		ba = n
		av = l
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = base.B2i32(bk&31 != 20)
	if bk&31 != 20 {
		a8 = j
		a9 = bl
		ba = n
		av = l
		goto g
	}
	bm = bl
	goto aN
z:
	dc = m.G1
	if dc == 2 {
		goto aO
	}
	r = l
aP:
	dj = m.G1
	if dj == 2 {
		goto aQ
	}
	bn = 0
aR:
	dq = m.G1
	if dq == 0 {
		goto aS
	}
	aa = r
aT:
	dt = m.G1
	bp = 0
	if base.B2i32(dt == bp)|base.B2i32(bn == bp) != 0 {
		goto aU
	}
	br = aa
aV:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bt = 1
	dH = m.G1
	if dH == bt {
		d = j
		e = Z
		f = n
		g = l
		h = bt
		goto a
	}
	aA = az
	goto A
aO:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	r = di
	goto aP
aX:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bq
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bs
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aa
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bs
	az = 0
	goto d
aQ:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bn = dp
	goto aR
aS:
	if r == 0 {
		goto i
	}
	if r&3 != 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if dr&31 == 20 {
		ds = *(*int32)(unsafe.Add(a, uint32(r+12)))
		az = ds
		goto d
	}
i:
	if 43775 < uint32(r) {
		goto aY
	}
	bo = 8
aZ:
	aa = int32(uint32(r) >> (uint(bo) % 32))
	goto aT
aY:
	bo = 12
	goto aZ
aU:
	bq = 0
	m.StepsLeft = b - 1
	du = Fn4333(m, aa, bq)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aX
	}
	br = du
	goto aV
aW:
	az = br
	goto d
D:
	dK = m.G1
	if dK == 2 {
		goto a0
	}
	K = ab
a1:
	dR = m.G1
	if dR == 2 {
		goto a2
	}
	bu = 0
a3:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	ac = K
a5:
	dZ = m.G1
	bw = 0
	if base.B2i32(dZ == bw)|base.B2i32(bu == bw) != 0 {
		goto a6
	}
	by = ac
a7:
	d2 = m.G1
	if d2 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ed = m.G1
	if ed == 1 {
		d = j
		e = ab
		f = n
		g = aB
		h = 2
		goto a
	}
	bB = bA
	goto E
a0:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	K = dQ
	goto a1
a9:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bx
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bz
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ac
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bz
	bA = 0
	goto j
a2:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bu = dX
	goto a3
a4:
	if 170 < uint32(K) {
		goto ba
	}
	bv = K
bb:
	ac = bv
	goto a5
ba:
	bv = int32(uint32(K) >> 4)
	goto bb
a6:
	bx = 0
	m.StepsLeft = b - 1
	d0 = Fn4333(m, ac, bx)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto a9
	}
	by = d0
	goto a7
a8:
	bA = by
	goto j
F:
	bC = 1
	m.StepsLeft = b - 1
	ef = Fn4020(m, k, 16889225, bC)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bC {
		d = j
		e = aC
		f = n
		g = L
		h = 3
		goto a
	}
	aD = ef
	goto G
H:
	m.StepsLeft = b - 1
	ei = Fn4079(m, k, L)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		d = j
		e = aD
		f = n
		g = L
		h = 4
		goto a
	}
	bD = ei
	goto I
K:
	el = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = el
	goto L
M:
	en = m.G1
	if en == 2 {
		goto bc
	}
	af = j
	aE = ae
bd:
	eu = m.G1
	ev = m.G1
	if ev == 2 {
		goto be
	}
	bG = 0
bf:
	if base.B2i32(eu == 0)|base.B2i32(bG == 0) != 0 {
		goto bg
	}
	bH = af
bh:
	eE = m.G1
	if eE == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eO = m.G1
	if eO == 1 {
		d = j
		e = ae
		f = n
		g = ad
		h = 5
		goto a
	}
	N = bJ
	goto N
bc:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bF)))
	et = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	af = es
	aE = et
	goto bd
bj:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = af
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aE
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bJ = 0
	goto k
be:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bG = eB
	goto bf
bg:
	m.StepsLeft = b - 1
	eC = Fn4807(m, af, aE, 2)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bj
	}
	bH = eC
	goto bh
bi:
	bJ = bH
	goto k
O:
	eQ = base.B2i32(N == 2)
	if N == 2 {
		goto bk
	}
	aF = N
bl:
	ag = base.B2i32(aF == 0)
	aG = eQ
	u = aF
	goto P
bk:
	aF = n
	goto bl
Q:
	if ag != 0 {
		a4 = ag
		a5 = aG
		a6 = u
		a7 = ad
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah&8192 != 0 {
		goto bm
	}
	eS = *(*int32)(unsafe.Add(a, uint32(u+16)))
	eT = *(*int32)(unsafe.Add(a, uint32(u+8)))
	aH = eS
	O = eT
bn:
	bK = base.B2i32(O <= 0)
	if O <= 0 {
		a4 = aH
		a5 = bK
		a6 = O
		a7 = ah
		goto f
	}
	v = aH
	aI = bK
	o = O
	aJ = ah
	goto R
bm:
	aH = u + 8
	O = int32(uint32(ah)>>15) & 127
	goto bn
S:
	bL = 1
	m.StepsLeft = b - 1
	eV = Fn4020(m, k, 16909121, bL)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == bL {
		d = v
		e = aI
		f = o
		g = aJ
		h = 6
		goto a
	}
	bM = eV
	goto T
U:
	bN = o<<2 + v - 4
	eY = *(*int32)(unsafe.Add(a, uint32(bN)))
	aK = bN
	s = eY
	goto V
W:
	if s == 0 {
		goto bo
	}
	bO = 0
	bP = base.B2i32(s&3 == bO)
	if bP == bO {
		goto bp
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai&31 != 8 {
		goto bq
	}
	if ai&32768 != 0 {
		goto br
	}
	aL = int32(uint32(ai)>>16) & 15
bs:
	if aL == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1
	aj = D + 12
	goto X
bo:
	E = aK
	F = o
	p = 2
	goto c
bp:
	E = bP
	F = o
	p = 2
	goto c
bq:
	E = ai
	F = o
	p = 2
	goto c
br:
	e0 = *(*int32)(unsafe.Add(a, uint32(s+24)))
	aL = e0
	goto bs
bt:
	E = aL
	F = o
	p = 2
	goto c
Y:
	m.StepsLeft = b - 1
	Fn1626(m, s, 601, aj)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		d = v
		e = aj
		f = o
		g = s
		h = 7
		goto a
	}
	goto Z
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bQ == 0 {
		goto bu
	}
	P = o - 1
	bR = *(*int32)(unsafe.Add(a, uint32(P<<2+v)))
	bS = base.B2i32(P == 0)
	if P == 0 {
		cj = v
		U = bS
		V = P
		B = bR
		goto an
	}
	bT = bS
	bU = P
	bV = bR
	goto ab
bu:
	E = bQ
	F = o
	p = 2
	goto c
ad:
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = e5
	goto ae
af:
	aM = 0
	e7 = m.G1
	if e7 == 2 {
		goto bv
	}
	al = ak
	am = aM
	Q = aM
bw:
	ff = m.G1
	if ff == 2 {
		goto bx
	}
	t = aM
by:
	fm = m.G1
	bX = 0
	if base.B2i32(fm == bX)|base.B2i32(t == bX) != 0 {
		goto bz
	}
	an = al
bA:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(t == 1) != 0 {
		goto bB
	}
	i = an
bC:
	fs = m.G1
	if fs == 0 {
		goto bD
	}
	R = am
bE:
	fu = m.G1
	if R != 0 {
		goto bF
	}
	bZ = 1
bG:
	if bZ != 0 {
		goto bH
	}
	H = R
bI:
	fy = m.G1
	if fy == 0 {
		goto bJ
	}
	aP = Q
bK:
	fA = m.G1
	if fA|aP == 0 {
		goto bL
	}
	ao = aP
bM:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(t == 3) != 0 {
		goto bN
	}
	ap = H
bO:
	fE = m.G1
	if fE == 0 {
		goto bP
	}
	S = ap
	aQ = ao
bQ:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(t == 4) != 0 {
		goto bR
	}
	T = aQ
bS:
	fI = m.G1
	if fI == 0 {
		goto bT
	}
	aR = S
bU:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(t == 5) != 0 {
		goto bV
	}
	aS = aR
bW:
	fN = m.G1
	if aS != 0 {
		goto bX
	}
	b3 = 1
bY:
	if b3 == 0 {
		aq = i
		goto e
	}
	b4 = aS
	b5 = T
bZ:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(t == 6) != 0 {
		goto b0
	}
	b6 = i
b1:
	aq = b6
e:
	fR = m.G1
	if fR == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f1 = m.G1
	if f1 == 1 {
		d = w
		e = ak
		f = G
		g = p
		h = 8
		goto a
	}
	ar = b7
	goto ag
bv:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aN)))
	fd = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	al = fc
	am = fe
	Q = fd
	goto bw
b:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = A
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = x
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = z
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	b7 = 0
	goto l
bx:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	t = fl
	goto by
bz:
	aO = 0
	m.StepsLeft = b - 1
	fn = Fn5004(m, al, 2801, aO, aO)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		x = al
		y = am
		z = Q
		A = aO
		goto b
	}
	an = fn
	goto bA
bB:
	m.StepsLeft = b - 1
	fq = Fn4036(m, an)
	a = m.M
	b = m.StepsLeft
	bY = 1
	fr = m.G1
	if fr == bY {
		x = an
		y = am
		z = Q
		A = bY
		goto b
	}
	i = fq
	goto bC
bD:
	m.StepsLeft = b - 1
	ft = Fn650(m)
	a = m.M
	b = m.StepsLeft
	R = ft
	goto bE
bF:
	bZ = fu
	goto bG
bH:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(t == 2) != 0 {
		goto b3
	}
	b0 = R
b4:
	H = b0
	goto bI
b3:
	m.StepsLeft = b - 1
	fw = Fn646(m)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		x = i
		y = R
		z = Q
		A = 2
		goto b
	}
	b0 = fw
	goto b4
bJ:
	fz = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aP = base.B2i32(fz != 1)
	goto bK
bL:
	m.StepsLeft = b - 1
	b1 = Fn601(m, H)
	a = m.M
	b = m.StepsLeft
	b2 = base.B2i32(b1 == 0)
	if b1 == 0 {
		S = H
		aQ = b2
		goto bQ
	}
	ao = b2
	goto bM
bN:
	m.StepsLeft = b - 1
	fC = Fn3995(m, i)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		x = i
		y = H
		z = ao
		A = 3
		goto b
	}
	ap = fC
	goto bO
bP:
	if ap == 0 {
		b4 = ap
		b5 = ao
		goto bZ
	}
	aq = i
	goto e
bR:
	m.StepsLeft = b - 1
	fG = Fn606(m, i)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		x = i
		y = S
		z = aQ
		A = 4
		goto b
	}
	T = fG
	goto bS
bT:
	fJ = base.B2i32(S == T)
	if S == T {
		aq = i
		goto e
	}
	aR = fJ
	goto bU
bV:
	m.StepsLeft = b - 1
	fL = Fn3995(m, i)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		x = i
		y = aR
		z = T
		A = 5
		goto b
	}
	aS = fL
	goto bW
bX:
	b3 = fN
	goto bY
b0:
	m.StepsLeft = b - 1
	fP = Fn4104(m, i)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		x = i
		y = b4
		z = b5
		A = 6
		goto b
	}
	b6 = fP
	goto b1
b2:
	b7 = aq
	goto l
ah:
	aU = 0
	f3 = m.G1
	if f3 == 2 {
		goto b5
	}
	aW = k
	q = ar
	b8 = aU
b6:
	gb = m.G1
	if gb == 2 {
		goto b7
	}
	aX = aU
b8:
	gi = m.G1
	if gi == 0 {
		goto b9
	}
	b9 = aU
	as = b8
ca:
	gk = m.G1
	if gk == 0 {
		goto cb
	}
cc:
	gm = m.G1
	ca = 0
	if base.B2i32(gm == ca)|base.B2i32(aX == ca) != 0 {
		goto cd
	}
	aZ = q
ce:
	gq = m.G1
	if gq == 0 {
		goto cf
	}
cg:
	at = aZ
ch:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aX == 1) != 0 {
		goto ci
	}
	cc = at
cj:
	gu = m.G1
	if gu == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gE = m.G1
	if gE == 1 {
		d = w
		e = ar
		f = G
		g = p
		h = 9
		goto a
	}
	a1 = cf
	goto ai
b5:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 12
	f7 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = f8
	q = f9
	b8 = ga
	goto b6
n:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = ce
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = as
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	cf = 0
	goto m
b7:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aX = gh
	goto b8
b9:
	gj = m.G0
	aY = gj - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = q
	b9 = base.B2i32(q == 0)
	as = aY
	goto ca
cb:
	if b9 != 0 {
		goto o
	}
	if q&3 != 0 {
		goto o
	}
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if gl&31 == 5 {
		at = q
		goto ch
	}
o:
	goto cc
cd:
	m.StepsLeft = b - 1
	gn = Fn2845(m, q, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		cd = q
		ce = 0
		goto n
	}
	aZ = gn
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aZ
	goto cg
ci:
	m.StepsLeft = b - 1
	gs = Fn4079(m, aW, at)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gt = m.G1
	if gt == cb {
		cd = at
		ce = cb
		goto n
	}
	cc = gs
	goto cj
ck:
	m.G0 = as + 16
	cf = cc
	goto m
aj:
	m.StepsLeft = b - 1
	gG = Fn4020(m, k, 16920913, 2)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		d = w
		e = a1
		f = G
		g = p
		h = 10
		goto a
	}
	a2 = gG
	goto ak
al:
	cg = w + 4
	a3 = G - 1
	if a3 != 0 {
		w = cg
		bW = a2
		G = a3
		goto ac
	}
	ch = cg
	ci = a3
	goto am
ao:
	au = cj
	goto ap
aq:
	ck = gJ
	goto ar
as:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 11) != 0 {
		goto cl
	}
cm:
	goto at
cl:
	m.StepsLeft = b - 1
	Fn1626(m, B, 602, k)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		d = au
		e = U
		f = V
		g = B
		h = 11
		goto a
	}
	goto cm
au:
	gO = *(*int32)(unsafe.Add(a, uint32(k+8)))
	W = gO - 2
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4015(m, k, W)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		d = W
		e = U
		f = V
		g = B
		h = 12
		goto a
	}
	goto ax
ay:
	cl = 1
	m.StepsLeft = b - 1
	gS = Fn4020(m, k, 16909086, cl)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == cl {
		d = W
		e = U
		f = V
		g = B
		h = 13
		goto a
	}
	goto az
aA:
	m.G0 = D + 16
	m.StepsLeft = b
	return k
aB:
	m.StepsLeft = b - 1
	Fn1019(m, av, 20)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		d = a8
		e = a9
		f = ba
		g = av
		h = 14
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, cB, cC, cD, cE, cF, e, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, ae, d, bk, Q, aE, aF, aG, bl, af, ag, aH, cR, cS, cT int32
	var cU, cV, cW, cX, g, cY, bm, bn, aI, o, cZ, bo, c0, c1, aJ, c2 int32
	var aK, bp, bq, c3, ah, ai, c4, c5, aL, aM, aN, c6, aj, ak, h, i int32
	var p, j, c7, aO, br, c8, c9, da, db, dc, E, dd, de, df, dg, dh int32
	var di, al, aP, aQ, bs, am, bt, dj, dk, dl, dm, dn, do, dp, bu, dq int32
	var dr, aR, ds, bv, dt, aS, aT, an, R, du, bw, bx, dv, dw, by, dx int32
	var dy, dz, dA, dB, dC, dD, F, dE, dF, dG, bz, bA, dH, c, dI, bB int32
	var bC, aU, ao, k, l, dJ, bD, bE, bF, aV, dK, ap, G, dL, bG, dM int32
	var dN, dO, dP, dQ, aW, dR, dS, dT, aq, aX, bH, dU, dV, dW, dX, dY int32
	var dZ, d0, bI, d1, d2, aY, d3, bJ, bK, d4, d5, bL, d6, d7, d8, d9 int32
	var ea, eb, ec, aZ, ed, ee, ef, bM, eg, a0, eh, ei, S, bN, ej, bO int32
	var ek, el, em, en, eo, a1, ep, eq, er, ar, a2, bP, es, et, eu, ev int32
	var ew, ex, ey, bQ, ez, eA, a3, eB, bR, bS, eC, eD, bT, eE, eF, eG int32
	var eH, eI, eJ, eK, a4, eL, eM, eN, bU, eO, as, eP, eQ, a5, eR, T int32
	var U, at, eS, au, eT, eU, eV, eW, eX, H, eY, eZ, e0, e1, e2, e3 int32
	var a6, av, a7, V, a8, bV, e4, e5, e6, e7, e8, e9, fa, a9, fb, fc int32
	var C, ba, aw, bb, ax, fd, bW, bc, fe, bX, bY, ff, fg, bd, fh, fi int32
	var be, bf, fj, fk, bZ, fl, b0, fm, b1, b2, b3, b4, fn, fo, fp, fq int32
	var fr, fs, I, ft, fu, fv, b5, fw, b6, fx, fy, ay, J, K, W, fz int32
	var fA, fB, fC, fD, fE, fF, fG, az, fH, fI, fJ, fK, fL, fM, fN, fO int32
	var b7, fP, fQ, b8, fR, fS, fT, fU, fV, fW, b9, fX, fY, fZ, f0, f1 int32
	var ca, f2, L, f3, f4, f5, cb, cc, bg, N, q, cd, ce, f6, cf, cg int32
	var ch, ci, cj, D, ck, X, O, cl, f7, Y, Z, f8, f9, cm, ga, aa int32
	var aA, aB, gb, cn, gc, gd, co, ge, bh, ab, aC, gf, cp, gg, gh, aD int32
	var gi, gj, bi, cq, gk, cr, cs, ct, cu, cv, ac, P, cw, cx, cy, cz int32
	var gl, bj, gm, gn, gp, gq, cA, gr, ad, gs, r, s, t, u, v, w int32
	var x, y, z, A, B, gt, gu, gv, gw, gx, gy, f, gz, gA, gB int32
	n = 0
	cB = m.G1
	if cB == 2 {
		goto o
	}
	ae = l0
	d = l1
	bk = l2
	Q = l3
	aE = n
	aF = n
	aG = n
	bl = n
	af = n
	ag = n
	aH = n
p:
	cR = m.G1
	if cR == 2 {
		goto q
	}
	g = n
r:
	cY = m.G1
	if cY == 0 {
		goto s
	}
	aI = bk
	o = bl
t:
	cZ = m.G1
	bo = 0
	if base.B2i32(cZ == bo)|base.B2i32(g == bo) != 0 {
		goto u
	}
	aJ = aI
v:
	c2 = m.G1
	if c2 == 0 {
		goto w
	}
	aj = ae
	ak = aJ
	h = aE
	i = aF
	p = aG
	j = aH
x:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	c = ak
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	aU = aj
	ao = Q
	k = af
	l = ag
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	ap = aU
	G = ao
D:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	a0 = ap
F:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto G
	}
	S = base.B2i32(a0 == 0)
H:
	if S != 0 {
		goto I
	}
	bN = 1
J:
	if bN == 0 {
		ay = S
		J = d
		K = c
		W = G
		goto d
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	as = S
L:
	eP = m.G1
	if eP == 0 {
		goto M
	}
	T = as
	U = d
	at = G
N:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	b6 = c
P:
	fx = m.G1
	if fx == 0 {
		goto Q
	}
	ay = T
	J = U
	K = b6
	W = at
d:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	L = h
S:
	f3 = m.G1
	if f3 == 0 {
		goto T
	}
	cb = ay
	cc = K
U:
	bg = cb
	N = J
	q = cc
	cd = W
	ce = L
V:
	f6 = m.G1
	if f6 == 0 {
		goto W
	}
	ch = bg
	ci = cd
	cj = ce
	D = p
X:
	ck = ch
	X = ci
	O = cj
	cl = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = m.G1
	if f7 == 0 {
		goto Z
	}
	aa = ck
	aA = X
	aB = cl
aa:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	co = aA
ac:
	ge = m.G1
	if ge == 0 {
		goto ad
	}
	bh = aa
	ab = co
	aC = aB
e:
	gf = m.G1
	if gf == 0 {
		goto ae
	}
	cr = bh
	cs = q
	ct = aC
	cu = D
af:
	cv = cr
	ac = N
	P = cs
	cw = ab
	cx = O
	cy = ct
	cz = cu
ag:
	gl = m.G1
	if gl == 0 {
		goto ah
	}
	bj = cv
ai:
	gm = m.G1
	if gm == 0 {
		goto aj
	}
ak:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
c:
	gq = m.G1
	if gq == 0 {
		goto am
	}
an:
	ad = ac
b:
	gs = m.G1
	if gs == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 44
	cF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = cG
	d = cQ
	bk = cH
	Q = cI
	aE = cJ
	aF = cK
	aG = cL
	bl = cM
	af = cN
	ag = cO
	aH = cP
	goto p
a:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = B
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = A
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 44
	m.StepsLeft = b
	return 0
q:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	g = cX
	goto r
s:
	bm = m.G0
	bn = bm - 16
	m.G0 = bn
	aI = bm
	o = bn
	goto t
u:
	m.StepsLeft = b - 1
	c0 = Fn1043(m, ae, 17109404)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		r = ae
		s = d
		t = aI
		u = Q
		v = aE
		w = aF
		x = aG
		y = af
		z = ag
		A = aH
		B = 0
		goto a
	}
	aJ = c0
	goto v
w:
	aK = d + 12
	bp = d + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	c3 = base.B2i32(bq&2 == 0)
	if bq&2 == 0 {
		aL = aK
		aM = c3
		aN = 1
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aK)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai&8192 != 0 {
		goto ap
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	aL = c4
	aM = ai
	aN = c5
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aj = aL
	ak = c6
	h = aN
	i = bp
	p = aM
	j = aK
	goto x
ap:
	aL = ah + 8
	aM = ai
	aN = int32(uint32(ai)>>15) & 127
	goto f
y:
	aO = 0
	br = 2
	c8 = m.G1
	if c8 == br {
		goto aq
	}
	al = ak
	aP = h
	aQ = aj
	bs = aO
	am = br
	bt = aO
ar:
	dj = m.G1
	if dj == 2 {
		goto as
	}
	bu = aO
at:
	dq = m.G1
	if dq == 0 {
		goto au
	}
	aS = al
	aT = bs
	an = am
	R = bt
av:
	du = m.G1
	bw = 0
	if base.B2i32(du == bw)|base.B2i32(bu == bw) != 0 {
		goto aw
	}
	by = an
ax:
	dx = m.G1
	if dx == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = 1
	dH = m.G1
	if dH == bA {
		r = aj
		s = d
		t = ak
		u = Q
		v = h
		w = i
		x = p
		y = af
		z = ag
		A = j
		B = bA
		goto a
	}
	c = bz
	goto z
aq:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 24
	dc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	de = *(*int32)(unsafe.Add(a, uint32(E)+4))
	df = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	di = *(*int32)(unsafe.Add(a, uint32(E)+20))
	al = dd
	aP = de
	aQ = df
	bs = di
	am = dg
	bt = dh
	goto ar
az:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bx
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aT
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	bz = 0
	goto g
as:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bu = dp
	goto at
au:
	dr = m.G0
	aR = dr - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = al
	ds = *(*int32)(unsafe.Add(a, _consts[2]))
	if am != 2 {
		goto aA
	}
	bv = 0
aB:
	dt = *(*int32)(unsafe.Add(a, uint32(al+16)))
	aS = dt
	aT = ds
	an = bv
	R = aR
	goto av
aA:
	bv = am
	goto aB
aw:
	bx = 0
	m.StepsLeft = b - 1
	dv = Fn5116(m, aT, aS, aP, aQ, bx, an)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto az
	}
	by = dv
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	m.G0 = R + 16
	bz = by
	goto g
A:
	bB = 1
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = bC
	ao = base.B2i32(c == 0)
	k = Q + bB
	l = bC & bB
	goto B
C:
	if ao != 0 {
		aV = ao
		goto h
	}
	bD = c & 3
	if bD != 0 {
		aV = bD
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = base.B2i32(bE&31 == 7)
	if bE&31 == 7 {
		bg = aU
		N = d
		q = c
		cd = bF
		ce = h
		goto V
	}
	aV = bF
h:
	dK = *(*int32)(unsafe.Add(a, _consts[21]))
	ap = dK
	G = aV
	goto D
E:
	bG = 0
	dM = m.G1
	if dM == 2 {
		goto aC
	}
	aq = c
	aX = ap
	bH = bG
aD:
	dU = m.G1
	if dU == 2 {
		goto aE
	}
	bI = bG
aF:
	d1 = m.G1
	if d1 == 0 {
		goto aG
	}
	aY = bH
aH:
	d3 = m.G1
	bJ = 0
	if base.B2i32(d3 == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aI
	}
	bL = aq
aJ:
	d6 = m.G1
	if d6 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		r = ap
		s = d
		t = c
		u = G
		v = h
		w = i
		x = p
		y = k
		z = l
		A = j
		B = 2
		goto a
	}
	a0 = bM
	goto F
aC:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aW)))
	dS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aq = dR
	aX = dS
	bH = dT
	goto aD
aL:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bK
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aq
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aY
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	bM = 0
	goto i
aE:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bI = d0
	goto aF
aG:
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = d2
	goto aH
aI:
	bK = 0
	m.StepsLeft = b - 1
	d4 = Fn4926(m, aY, aq, aX, bK)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aL
	}
	bL = d4
	goto aJ
aK:
	bM = bL
	goto i
G:
	S = a0
	goto H
I:
	bN = eh
	goto J
K:
	bO = 0
	ek = m.G1
	if ek == 2 {
		goto aM
	}
	ar = c
	a2 = 3073
	bP = bO
aN:
	es = m.G1
	if es == 2 {
		goto aO
	}
	bQ = bO
aP:
	ez = m.G1
	if ez == 0 {
		goto aQ
	}
	a3 = bP
aR:
	eB = m.G1
	bR = 0
	if base.B2i32(eB == bR)|base.B2i32(bQ == bR) != 0 {
		goto aS
	}
	bT = ar
aT:
	eE = m.G1
	if eE == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eO = m.G1
	if eO == 1 {
		r = S
		s = d
		t = c
		u = G
		v = h
		w = i
		x = p
		y = k
		z = l
		A = j
		B = 3
		goto a
	}
	as = bU
	goto L
aM:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(a1)))
	eq = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	er = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ar = ep
	a2 = eq
	bP = er
	goto aN
aV:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bS
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ar
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	bU = 0
	goto j
aO:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bQ = ey
	goto aP
aQ:
	eA = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = eA
	goto aR
aS:
	bS = 0
	m.StepsLeft = b - 1
	eC = Fn4926(m, a3, ar, a2, bS)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto aV
	}
	bT = eC
	goto aT
aU:
	bU = bT
	goto j
M:
	eQ = base.B2i32(as == 0)
	if as == 0 {
		ay = eQ
		J = d
		K = c
		W = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	a5 = d + 16
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = eR & -2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	T = a5
	U = 0
	at = o + 8
	goto N
O:
	au = 0
	eT = m.G1
	if eT == 2 {
		goto aW
	}
	a6 = c
	av = 3073
	a7 = au
	V = 608
	a8 = at
	bV = au
aX:
	e4 = m.G1
	if e4 == 2 {
		goto aY
	}
	a9 = au
aZ:
	fb = m.G1
	if fb == 0 {
		goto a0
	}
	aw = a6
	bb = a7
	ax = bV
a1:
	fd = m.G1
	if aw != 0 {
		goto a2
	}
	bW = 1
a3:
	bc = 0
	fe = m.G1
	if base.B2i32(fe == bc)|base.B2i32(a9 == bc) != 0 {
		goto a4
	}
	bX = bc
a5:
	if bX != 0 {
		goto a6
	}
	bd = bb
a7:
	fh = m.G1
	if fh == 0 {
		goto a8
	}
	be = aw
	bf = av
a9:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(a9 == 1) != 0 {
		goto ba
	}
	b0 = V
bb:
	fm = m.G1
	if fm == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fw = m.G1
	if fw == 1 {
		r = T
		s = U
		t = c
		u = at
		v = h
		w = i
		x = p
		y = k
		z = l
		A = j
		B = 4
		goto a
	}
	b6 = b5
	goto P
aW:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 24
	eX = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	a6 = eY
	av = eZ
	a7 = e0
	V = e1
	a8 = e2
	bV = e3
	goto aX
l:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = b4
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ax
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 24
	b5 = 0
	goto k
aY:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	a9 = fa
	goto aZ
a0:
	fc = m.G0
	C = fc - 32
	m.G0 = C
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = ba
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = a6
	aw = base.B2i32(V == ba)
	bb = ba
	ax = C
	goto a1
a2:
	bW = fd
	goto a3
a4:
	bX = bW
	goto a5
a6:
	bY = 0
	m.StepsLeft = b - 1
	ff = Fn2940(m, V, a8, bY, -1)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		b1 = aw
		b2 = av
		b3 = bb
		b4 = bY
		goto l
	}
	bd = ff
	goto a7
a8:
	fi = *(*int32)(unsafe.Add(a, _consts[2]))
	be = ax + 12
	bf = fi
	goto a9
ba:
	m.StepsLeft = b - 1
	fk = Fn5061(m, 2859, be, bd, bf)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fl = m.G1
	if fl == bZ {
		b1 = be
		b2 = bf
		b3 = bd
		b4 = bZ
		goto l
	}
	b0 = fk
	goto bb
bc:
	m.G0 = ax + 32
	b5 = b0
	goto k
Q:
	if l == 0 {
		ad = U
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = fy | 1
	ad = U
	goto b
R:
	fA = m.G1
	if fA == 2 {
		goto bd
	}
	az = K
be:
	fH = m.G1
	fI = m.G1
	if fI == 2 {
		goto bf
	}
	b7 = 0
bg:
	if base.B2i32(fH == 0)|base.B2i32(b7 == 0) != 0 {
		goto bh
	}
	b8 = az
bi:
	fR = m.G1
	if fR == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f2 = m.G1
	if f2 == 1 {
		r = ay
		s = J
		t = K
		u = W
		v = h
		w = i
		x = p
		y = k
		z = l
		A = j
		B = 5
		goto a
	}
	L = ca
	goto S
bd:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	az = fG
	goto be
bk:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + b9
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = az
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + b9
	ca = 0
	goto m
bf:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	b7 = fO
	goto bg
bh:
	m.StepsLeft = b - 1
	fP = Fn2847(m, az, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bk
	}
	b8 = fP
	goto bi
bj:
	ca = b8
	goto m
T:
	f4 = base.B2i32(L == 2)
	if L == 2 {
		cv = f4
		ac = J
		P = K
		cw = W
		cx = L
		cy = i
		cz = p
		goto ag
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cb = f5
	cc = L
	goto U
W:
	cf = bg & -2
	*(*int32)(unsafe.Add(a, uint32(N+16))) = cf
	cg = 0
	ch = cf
	ci = cg
	cj = cg
	D = q + 8
	goto X
Z:
	Y = X + 1
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z&8192 == 0 {
		goto bl
	}
	if uint32(int32(uint32(Z)>>15)&127) <= uint32(Y) {
		bh = Y
		ab = X
		aC = Z
		goto e
	}
	cm = D
bm:
	ga = *(*int32)(unsafe.Add(a, uint32(cm+O)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ga
	aa = Y
	aA = o + 4
	aB = Z
	goto aa
bl:
	f8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if f8 <= Y {
		bh = Y
		ab = X
		aC = Z
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	cm = f9
	goto bm
ab:
	cn = 1
	m.StepsLeft = b - 1
	gc = Fn986(m, N, k, cn, aA)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == cn {
		r = aa
		s = N
		t = q
		u = aA
		v = O
		w = aB
		x = D
		y = k
		z = l
		A = j
		B = 6
		goto a
	}
	co = gc
	goto ac
ad:
	ck = aa
	X = aa
	O = O + 4
	cl = aB
	goto Y
ae:
	if l != 0 {
		goto bn
	}
	aD = aC
bo:
	if aD&8192 == 0 {
		goto bp
	}
	if uint32(ab) < uint32(int32(uint32(aD)>>15)&127) {
		bi = D
		goto n
	}
	ad = 0
	goto b
bn:
	cp = N + 16
	gg = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = gg | 1
	gh = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = gh
	goto bo
n:
	cq = O + bi
	gk = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = cq
	cs = gk
	ct = aD
	cu = bi
	goto af
bq:
	gj = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bi = gj
	goto n
bp:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if ab < gi {
		goto bq
	}
	ad = 0
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	bj = base.B2i32(P == 0)
	goto ai
aj:
	if bj != 0 {
		goto c
	}
	if P&3 != 0 {
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1499(m, ac, P)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		r = bj
		s = ac
		t = P
		u = cw
		v = cx
		w = cy
		x = cz
		y = k
		z = l
		A = j
		B = 7
		goto a
	}
	goto c
am:
	cA = ac + 16
	gr = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = gr & -3
	goto an
ao:
	m.G0 = o + 16
	m.StepsLeft = b
	return ad
}
func Fn1121(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, b5, b6, b7, b8, b9, v, ca, cb, cc, cd, ce, n, J, aO, aP int32
	var p, cf, cg, ch, ci, cj, ck, cl, d, cm, cn, aQ, aR, aS, co, aT int32
	var cp, ag, cq, w, e, cr, cs, K, aU, ah, ct, cu, aV, aW, x, cv int32
	var cw, aX, cx, cy, cz, aY, ai, s, L, cA, aZ, cB, a0, N, cC, cD int32
	var cE, cF, cG, aj, cH, cI, cJ, O, ak, a1, cK, cL, cM, cN, cO, cP int32
	var cQ, a2, cR, cS, al, cT, a3, a4, cU, cV, a5, cW, cX, cY, cZ, c0 int32
	var c1, c2, am, c3, c4, c5, a6, c6, an, c7, P, c8, a7, c9, da, db int32
	var dc, dd, a8, de, df, y, a9, dg, dh, di, dj, dk, dl, dm, ba, dn int32
	var do, ao, dp, bb, dq, dr, bc, ds, dt, du, dv, dw, dx, dy, bd, dz int32
	var dA, dB, be, bf, dC, t, dD, bg, Q, z, dE, R, dF, dG, dH, bh int32
	var ap, dI, dJ, dK, bi, aq, c, k, dL, dM, dN, bj, dO, dP, bk, bl int32
	var dQ, bm, S, ar, dR, dS, dT, dU, dV, dW, bn, dX, dY, T, as, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, bo, d7, d8, bp, d9, ea, eb, ec, ed int32
	var ee, ef, bq, eg, eh, ei, br, ej, l, ek, U, el, bs, em, en, bt int32
	var at, bu, eo, A, ep, bv, eq, er, bw, au, bx, es, V, B, C, et int32
	var eu, ev, ew, by, av, ex, W, ey, aw, ez, eA, eB, eC, eD, bz, eE int32
	var eF, X, bA, eG, eH, eI, eJ, eK, eL, eM, bB, eN, bC, q, bD, eO int32
	var eP, eQ, bE, eR, eS, ax, eT, bF, eU, eV, eW, eX, eY, eZ, e0, bG int32
	var e1, e2, e3, bH, e4, D, e5, bI, bJ, Y, E, e6, e7, e8, ay, e9 int32
	var F, az, fa, bK, fb, fc, aA, fd, aB, fe, ff, fg, fh, fi, aC, fj int32
	var fk, fl, aD, o, bL, fm, fn, fo, fp, fq, fr, fs, aE, ft, fu, aF int32
	var bM, Z, fv, fw, fx, bN, fy, fz, aG, fA, aa, fB, fC, bO, fD, bP int32
	var fE, bQ, bR, fF, fG, fH, fI, fJ, fK, aH, fL, fM, fN, bS, fO, bT int32
	var fP, bU, ab, G, fQ, ac, fR, fS, fT, bV, aI, fU, fV, fW, bW, bX int32
	var bY, fX, fY, ad, r, fZ, bZ, f0, f1, ae, f2, f3, f4, H, f5, f6 int32
	var f7, f8, b0, af, f9, ga, aJ, aK, aL, aM, gb, b1, b2, b3, b4, gc int32
	var gd, aN, ge, gf, gg, f, g, h, i, j, gh, gi, gj, gk, gl, gm int32
	var I, gn, gp, gq int32
	u = 0
	b5 = m.G1
	if b5 == 2 {
		goto p
	}
	n = l0
	J = u
	aO = u
	aP = u
	p = u
q:
	cf = m.G1
	if cf == 2 {
		goto r
	}
	d = u
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	w = aO
	e = aP
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	s = J
	L = w
w:
	cA = m.G1
	if s != 0 {
		goto x
	}
	aZ = 1
y:
	if aZ != 0 {
		goto z
	}
	P = L
A:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	t = P
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	Q = s
	z = p
E:
	dE = m.G1
	if dE == 0 {
		goto F
	}
	R = Q
G:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	bh = R
I:
	ap = bh
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	bi = ap
L:
	aq = bi
	c = t
	k = z
M:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	bj = aq
O:
	dO = m.G1
	if dO == 0 {
		goto P
	}
	S = n
	ar = bj
Q:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
	l = S
S:
	ek = m.G1
	if ek != 0 {
		goto T
	}
	U = base.B2i32(l == 2)
U:
	el = m.G1
	if el == 0 {
		goto V
	}
	B = l
	C = U
W:
	et = m.G1
	if et|C == 0 {
		av = B >> 1
		goto X
	}
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
	by = B
Z:
	av = by
X:
	ex = m.G1
	if ex == 0 {
		goto aa
	}
	W = av
ab:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 7) != 0 {
		goto ac
	}
	D = W
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	bJ = C
af:
	Y = D
	E = bJ
b:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 8) != 0 {
		goto ag
	}
	ay = Y
ah:
	e9 = m.G1
	if e9 == 0 {
		bX = ay
		bY = E
		goto ai
	}
	F = ay
	az = E
aj:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 9) != 0 {
		goto ak
	}
	aA = az
al:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
	bT = F
an:
	fP = m.G1
	if fP == 0 {
		goto ao
	}
	ab = bT
	G = aA
ap:
	fQ = m.G1
	if fQ == 0 {
		goto aq
	}
	ac = ab
ar:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 11) != 0 {
		goto as
	}
	bV = ac
at:
	aI = bV
au:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 12) != 0 {
		goto av
	}
	bW = aI
aw:
	bX = bW
	bY = G
ai:
	fX = m.G1
	if fX == 0 {
		goto ax
	}
	ad = bX
	r = bY
ay:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(d == 13) != 0 {
		goto az
	}
	ae = ad
aA:
	f2 = m.G1
	if f2 == 0 {
		goto aB
	}
	H = ae
aC:
	f5 = m.G1
	if f5|H != 0 {
		goto aD
	}
	af = 2
aE:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 15) != 0 {
		goto aF
	}
aG:
	aJ = af
	aK = r
	aL = c
	aM = k
c:
	gb = m.G1
	if gb == 0 {
		goto aH
	}
	b1 = aJ
	b2 = aK
	b3 = aL
	b4 = aM
aI:
	gc = m.G1
	if gc == 0 {
		goto aJ
	}
	aN = b1
aK:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(d == 16) != 0 {
		goto aL
	}
aM:
	gg = m.G1
	if gg == 0 {
		goto aN
	}
	m.StepsLeft = b
	return
p:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n = ca
	J = ce
	aO = cc
	aP = cb
	p = cd
	goto q
a:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = j
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 20
	m.StepsLeft = b
	return
r:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	d = cl
	goto s
t:
	cn = m.G0
	aQ = cn - 48
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[22]))
	if aR != 0 {
		ag = aR
		goto d
	}
	aS = 0
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = *(*int32)(unsafe.Add(a, uint32(co+28)))
	if aT == aS {
		ag = aS
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	ag = cp
d:
	cq = *(*int32)(unsafe.Add(a, uint32(ag+196)))
	w = base.B2i32(cq == 2)
	e = aQ
	goto u
v:
	if w != 0 {
		aJ = n
		aK = J
		aL = w
		aM = p
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if cs&2 != 0 {
		aJ = n
		aK = J
		aL = w
		aM = p
		goto c
	}
	K = e + 40
	aU = 2
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	cu = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	aV = ct + cu<<(uint(aU)%32)
	aW = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if uint32(aW) < uint32(aV) {
		goto aO
	}
aP:
	if K == 0 {
		aY = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	ai = 2
aQ:
	s = base.B2i32(ai != 2)
	L = ai
	goto w
e:
	ai = aY
	goto aQ
aR:
	if K != 0 {
		goto aS
	}
aT:
	cy = *(*int32)(unsafe.Add(a, uint32(x+8)))
	m.StepsLeft = b - 1
	cz = Fn2448(m, cy)
	a = m.M
	b = m.StepsLeft
	aY = cz
	goto e
aO:
	x = aW
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x+16)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if cw&128 == 0 {
		goto aR
	}
	aX = x + 28
	if uint32(aX) < uint32(aV) {
		x = aX
		goto aU
	}
	goto aP
aS:
	m.StepsLeft = b - 1
	cx = Fn5306(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	goto aT
x:
	aZ = cA
	goto y
z:
	cB = m.G1
	a0 = 0
	if base.B2i32(cB == a0)|base.B2i32(d == a0) != 0 {
		goto aV
	}
	an = L
aW:
	c7 = m.G1
	if c7 == 0 {
		aq = s
		c = an
		k = p
		goto M
	}
	P = an
	goto A
aV:
	N = 0
	cC = m.G1
	if cC == 2 {
		goto aX
	}
	O = N
	ak = N
	a1 = N
aY:
	cK = m.G1
	if cK == 2 {
		goto aZ
	}
	a2 = N
a0:
	cR = m.G1
	if cR == 0 {
		goto a1
	}
	al = a1
a2:
	cT = m.G1
	a3 = 0
	if base.B2i32(cT == a3)|base.B2i32(a2 == a3) != 0 {
		goto a3
	}
	a5 = O
a4:
	cW = m.G1
	if cW == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c6 = m.G1
	if c6 == 1 {
		f = n
		g = s
		h = L
		i = p
		j = 0
		goto a
	}
	an = a6
	goto aW
aX:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aj)))
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	O = cH
	ak = cI
	a1 = cJ
	goto aY
a6:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a4
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(am))) = O
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	a6 = 0
	goto f
aZ:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a2 = cQ
	goto a0
a1:
	cS = *(*int32)(unsafe.Add(a, _consts[10]))
	al = cS
	goto a2
a3:
	a4 = 0
	m.StepsLeft = b - 1
	cU = Fn4007(m, al, O, ak, a4)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto a6
	}
	a5 = cU
	goto a4
a5:
	a6 = a5
	goto f
B:
	a7 = 0
	c9 = m.G1
	if c9 == 2 {
		goto a7
	}
	y = P
	a9 = a7
a8:
	dg = m.G1
	if dg == 2 {
		goto a9
	}
	ba = a7
ba:
	dn = m.G1
	if dn == 0 {
		goto bb
	}
	ao = a9
bc:
	dp = m.G1
	bb = 0
	if base.B2i32(dp == bb)|base.B2i32(ba == bb) != 0 {
		goto bd
	}
	bc = y
be:
	ds = m.G1
	if ds == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = 1
	dC = m.G1
	if dC == bf {
		f = n
		g = s
		h = P
		i = p
		j = bf
		goto a
	}
	t = be
	goto C
a7:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a8)))
	df = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	y = de
	a9 = df
	goto a8
bg:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = y
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ao
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	be = 0
	goto g
a9:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ba = dm
	goto ba
bb:
	m.StepsLeft = b - 1
	do = Fn2806(m, y)
	a = m.M
	b = m.StepsLeft
	ao = do
	goto bc
bd:
	m.StepsLeft = b - 1
	dq = Fn4012(m, ao, y)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto bg
	}
	bc = dq
	goto be
bf:
	be = bc
	goto g
D:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Q = bg
	z = base.B2i32(bg == 0)
	goto E
F:
	if z != 0 {
		ap = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Q
	R = e + 32
	goto G
H:
	m.StepsLeft = b - 1
	dG = Fn3921(m, t, 16861886, R)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = n
		g = R
		h = t
		i = z
		j = 2
		goto a
	}
	bh = dG
	goto I
K:
	m.StepsLeft = b - 1
	dJ = Fn4020(m, t, 16920840, 2)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = n
		g = ap
		h = t
		i = z
		j = 3
		goto a
	}
	bi = dJ
	goto L
N:
	m.StepsLeft = b - 1
	dM = Fn4020(m, c, 16839898, 52)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		f = n
		g = aq
		h = c
		i = k
		j = 4
		goto a
	}
	bj = dM
	goto O
P:
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = 12288
	bl = base.B2i32(dP&bk != bk)
	if bl == 0 {
		goto bh
	}
	bm = n
bi:
	S = bm
	ar = bl
	goto Q
bh:
	dQ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	bm = dQ
	goto bi
R:
	dS = m.G1
	if dS == 2 {
		goto bj
	}
	T = S
	as = 170
bk:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto bl
	}
	bo = 0
bm:
	if base.B2i32(dZ == 0)|base.B2i32(bo == 0) != 0 {
		goto bn
	}
	bp = T
bo:
	d9 = m.G1
	if d9 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ej = m.G1
	if ej == 1 {
		f = S
		g = ar
		h = c
		i = k
		j = 5
		goto a
	}
	l = br
	goto S
bj:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bn)))
	dY = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	T = dX
	as = dY
	goto bk
bq:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = T
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = as
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	br = 0
	goto h
bl:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bo = d6
	goto bm
bn:
	m.StepsLeft = b - 1
	d7 = Fn4807(m, T, as, 2)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto bq
	}
	bp = d7
	goto bo
bp:
	br = bp
	goto h
T:
	U = ar
	goto U
V:
	if U != 0 {
		Y = l
		E = U
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if bs&8192 != 0 {
		goto br
	}
	em = *(*int32)(unsafe.Add(a, uint32(l+16)))
	en = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bt = em
	at = en
bs:
	bu = 2
	if at == 0 {
		A = bu
		goto i
	}
	if at <= 0 {
		A = bu
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bt+0)))
	A = eo
i:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = A
	ep = base.B2i32(A == 2)
	if A == 2 {
		Y = l
		E = ep
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if bv&8192 != 0 {
		goto bt
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l+16)))
	er = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bw = eq
	au = er
bu:
	bx = 2
	if au == 0 {
		V = bx
		goto j
	}
	if au <= 1 {
		V = bx
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	V = es
j:
	B = V
	C = base.B2i32(V&1 == 0)
	goto W
br:
	bt = l + 8
	at = int32(uint32(bs)>>15) & 127
	goto bs
bt:
	bw = l + 8
	au = int32(uint32(bv)>>15) & 127
	goto bu
Y:
	m.StepsLeft = b - 1
	ev = Fn2657(m, B)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = B
		g = C
		h = c
		i = k
		j = 6
		goto a
	}
	by = ev
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = av
	W = e + 44
	goto ab
ac:
	aw = 0
	ez = m.G1
	if ez == 2 {
		goto bv
	}
	X = W
	bA = aw
bw:
	eG = m.G1
	if eG == 2 {
		goto bx
	}
	bB = aw
by:
	eN = m.G1
	if eN == 0 {
		goto bz
	}
	q = bA
	bD = aw
bA:
	eO = m.G1
	if eO == 0 {
		goto bB
	}
bC:
	eQ = m.G1
	bE = 0
	if base.B2i32(eQ == bE)|base.B2i32(bB == bE) != 0 {
		goto bD
	}
	ax = q
bE:
	eT = m.G1
	if eT == 0 {
		goto bF
	}
bG:
	bF = ax
bH:
	eU = m.G1
	if eU == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e4 = m.G1
	if e4 == 1 {
		f = W
		g = C
		h = c
		i = k
		j = 7
		goto a
	}
	D = bH
	goto ad
bv:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bz)))
	eF = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	X = eE
	bA = eF
	goto bw
bJ:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = X
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = q
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 8
	bH = 0
	goto k
bx:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bB = eM
	goto by
bz:
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	q = bC
	bD = base.B2i32(bC == 0)
	goto bA
bB:
	if bD != 0 {
		goto l
	}
	if q&3 != 0 {
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if eP&31 == 5 {
		bF = q
		goto bH
	}
l:
	goto bC
bD:
	m.StepsLeft = b - 1
	eR = Fn2845(m, q, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bJ
	}
	ax = eR
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	goto bG
bI:
	bH = bF
	goto k
ae:
	bI = base.B2i32(D != 2)
	if D != 2 {
		F = D
		az = bI
		goto aj
	}
	bJ = bI
	goto af
ag:
	m.StepsLeft = b - 1
	e7 = Fn4020(m, c, 16936197, 63)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		f = Y
		g = E
		h = c
		i = k
		j = 8
		goto a
	}
	ay = e7
	goto ah
ak:
	bK = 1
	m.StepsLeft = b - 1
	fb = Fn4020(m, c, 16938471, bK)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == bK {
		f = F
		g = az
		h = c
		i = k
		j = 9
		goto a
	}
	aA = fb
	goto al
am:
	aB = 0
	fe = m.G1
	if fe == 2 {
		goto bK
	}
	aD = c
	o = F
	bL = aB
bL:
	fm = m.G1
	if fm == 2 {
		goto bM
	}
	aE = aB
bN:
	ft = m.G1
	if ft == 0 {
		goto bO
	}
	bM = aB
	Z = bL
bP:
	fv = m.G1
	if fv == 0 {
		goto bQ
	}
bR:
	fx = m.G1
	bN = 0
	if base.B2i32(fx == bN)|base.B2i32(aE == bN) != 0 {
		goto bS
	}
	aG = o
bT:
	fA = m.G1
	if fA == 0 {
		goto bU
	}
bV:
	aa = aG
bW:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(aE == 1) != 0 {
		goto bX
	}
	bP = aa
bY:
	fE = m.G1
	if fE == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fO = m.G1
	if fO == 1 {
		f = F
		g = aA
		h = c
		i = k
		j = 10
		goto a
	}
	bT = bS
	goto an
bK:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(aC)))
	fk = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = fj
	o = fk
	bL = fl
	goto bL
n:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bR
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = Z
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 12
	bS = 0
	goto m
bM:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	aE = fs
	goto bN
bO:
	fu = m.G0
	aF = fu - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = o
	bM = base.B2i32(o == 0)
	Z = aF
	goto bP
bQ:
	if bM != 0 {
		goto o
	}
	if o&3 != 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(o)))
	if fw&31 == 5 {
		aa = o
		goto bW
	}
o:
	goto bR
bS:
	m.StepsLeft = b - 1
	fy = Fn2845(m, o, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bQ = o
		bR = 0
		goto n
	}
	aG = fy
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aG
	goto bV
bX:
	m.StepsLeft = b - 1
	fC = Fn4079(m, aD, aa)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fD = m.G1
	if fD == bO {
		bQ = aa
		bR = bO
		goto n
	}
	bP = fC
	goto bY
bZ:
	m.G0 = Z + 16
	bS = bP
	goto m
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ab = bU
	G = base.B2i32(bU == 0)
	goto ap
aq:
	if G != 0 {
		aI = ab
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	ac = e + 16
	goto ar
as:
	m.StepsLeft = b - 1
	fS = Fn3921(m, c, 16861886, ac)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		f = ac
		g = G
		h = c
		i = k
		j = 11
		goto a
	}
	bV = fS
	goto at
av:
	m.StepsLeft = b - 1
	fV = Fn4020(m, c, 16929003, 36)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		f = aI
		g = G
		h = c
		i = k
		j = 12
		goto a
	}
	bW = fV
	goto aw
ax:
	fY = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = fY
	r = e + 44
	goto ay
az:
	bZ = 1
	m.StepsLeft = b - 1
	f0 = Fn3944(m, ad, bZ, r)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == bZ {
		f = ad
		g = r
		h = c
		i = k
		j = 13
		goto a
	}
	ae = f0
	goto aA
aB:
	f3 = base.B2i32(ae == 0)
	if ae == 0 {
		b1 = f3
		b2 = r
		b3 = c
		b4 = k
		goto aI
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	H = f4
	goto aC
aD:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 14) != 0 {
		goto b0
	}
	b0 = H
b1:
	af = b0
	goto aE
b0:
	m.StepsLeft = b - 1
	f7 = Fn4347(m, H)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		f = H
		g = r
		h = c
		i = k
		j = 14
		goto a
	}
	b0 = f7
	goto b1
aF:
	m.StepsLeft = b - 1
	Fn1025(m, c, af)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		f = af
		g = r
		h = c
		i = k
		j = 15
		goto a
	}
	goto aG
aH:
	m.G0 = e + 48
	m.StepsLeft = b
	return
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	gd = *(*int32)(unsafe.Add(a, _consts[25]))
	aN = gd
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1016(m, aN, 16862535, e)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		f = aN
		g = b2
		h = b3
		i = b4
		j = 16
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cG, cH, cI, cJ, cK, v, cL, cM, cN, cO, cP, cQ, cR, a9, F int32
	var w, x, ba, s, t, cS, cT, cU, cV, cW, cX, cY, f, cZ, c0, ao int32
	var c, G, c1, bb, c2, bc, C, c3, c4, c5, c6, c7, S, c8, c9, da int32
	var db, bd, be, bf, bg, dc, dd, de, df, dg, dh, di, bh, dj, dk, ap int32
	var T, bi, aq, ar, H, as, bj, dl, U, dm, bk, dn, do, at, dp, bl int32
	var bm, bn, bo, bp, au, dq, dr, ds, bq, dt, du, dv, dw, dx, dy, V int32
	var dz, dA, dB, br, dC, av, dD, aw, dE, dF, bs, dG, bt, q, dH, ax int32
	var dI, dJ, dK, dL, dM, ay, dN, dO, dP, p, bu, bv, dQ, dR, dS, dT int32
	var dU, dV, dW, I, dX, dY, bw, az, D, dZ, bx, d0, d1, W, d2, by int32
	var aA, d3, bz, d4, d5, J, d6, K, d7, bA, d8, bB, d9, aB, ea, X int32
	var eb, ec, ed, bC, ee, ef, bD, aC, aD, eg, eh, ei, bE, ej, Y, Z int32
	var aa, ek, el, em, en, eo, ep, aE, eq, er, es, bF, et, aF, eu, aG int32
	var ev, ab, aH, ew, bG, ex, ey, ez, eA, eB, bH, eC, eD, y, bI, eE int32
	var eF, eG, eH, eI, eJ, eK, bJ, eL, eM, aI, eN, eO, aJ, eP, bK, bL int32
	var eQ, eR, bM, bN, eS, eT, eU, eV, eW, eX, eY, bO, eZ, e0, e1, bP int32
	var e2, e, e3, bQ, ac, e4, bR, e5, e6, e7, e8, e9, bS, fa, fb, z int32
	var bT, fc, fd, fe, ff, fg, fh, fi, bU, fj, fk, aK, fl, fm, aL, fn int32
	var bV, bW, fo, fp, bX, bY, fq, fr, fs, ft, fu, fv, fw, bZ, fx, fy int32
	var fz, b0, fA, ad, fB, fC, fD, fE, d, fF, b1, L, r, fG, b2, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, E, fP, fQ, fR, fS, fT, fU, fV, b3 int32
	var fW, fX, fY, fZ, ae, f0, b4, f1, f2, b5, f3, f4, f5, f6, f7, f8 int32
	var b6, f9, ga, gb, gc, gd, b7, ge, af, gf, aM, b8, b9, ca, gg, cb int32
	var cc, gh, gi, cd, gj, o, N, gk, ce, gl, gm, gn, aN, gp, aO, gq int32
	var gr, gs, cf, O, gt, gu, gv, u, gw, aP, gx, gy, gz, gA, gB, gC int32
	var gD, cg, gE, gF, gG, gH, gI, gJ, gK, ch, gL, ci, cj, P, ck, gM int32
	var gN, cl, gO, gP, cm, aQ, gQ, gR, gS, gT, gU, gV, cn, gW, gX, gY int32
	var gZ, g0, co, g1, aR, g2, A, g3, g4, g5, cp, cq, g6, g7, g8, ag int32
	var g9, ah, ha, hb, hc, ai, hd, cr, he, hf, cs, Q, hg, aS, aT, aU int32
	var hh, aj, hi, hj, hk, hl, aV, aW, aX, aY, hm, hn, ak, ho, hp, hq int32
	var hr, hs, ht, ct, hu, hv, al, aZ, hw, hx, hy, hz, hA, hB, hC, a0 int32
	var hD, cu, hE, hF, a1, hG, cv, hH, hI, cw, cx, hJ, hK, hL, hM, hN int32
	var hO, cy, hP, hQ, hR, hS, hT, am, cz, cA, a2, cB, hU, hV, hW, hX int32
	var hY, hZ, h0, a3, h1, h2, h3, an, a4, a5, h4, h5, h6, h7, h8, h9 int32
	var ia, a6, ib, cC, ic, id, a7, ie, cD, ig, ih, cE, cF, ii, ij, ik int32
	var il, im, in, a8, io, ip, iq, ir, is, g, h, i, j, k, l, n int32
	var it, iu, iv, iw, ix, iy, B, iz, iA, iB int32
	R = 0
	cG = m.G1
	if cG == 2 {
		goto o
	}
	a9 = l0
	F = l1
	w = l2
	x = l3
	ba = R
	s = R
	t = R
p:
	cS = m.G1
	if cS == 2 {
		goto q
	}
	f = R
r:
	cZ = m.G1
	if cZ == 0 {
		goto s
	}
	c = a9
	G = ba
t:
	c1 = m.G1
	if G != 0 {
		goto u
	}
	bb = 1
v:
	if bb != 0 {
		goto w
	}
	aw = G
x:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	bt = aw
z:
	q = bt
A:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aF = w
C:
	eu = m.G1
	if eu == 0 {
		goto D
	}
	ab = aF
	aH = x
E:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	e = aH
G:
	e3 = m.G1
	if e3 == 0 {
		goto H
	}
	ac = ab
I:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	ad = ac
K:
	fB = m.G1
	if fB == 0 {
		goto L
	}
M:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	d = ad
O:
	fF = m.G1
	if fF == 0 {
		goto P
	}
	L = s
	r = t
Q:
	fG = m.G1
	if r != 0 {
		goto R
	}
	b2 = 1
S:
	if b2 != 0 {
		goto T
	}
	ca = L
U:
	gg = m.G1
	if gg == 0 {
		goto V
	}
	o = q
	N = ca
W:
	gk = m.G1
	if N != 0 {
		goto X
	}
	ce = 1
Y:
	if ce != 0 {
		goto Z
	}
	aO = N
aa:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	cf = aO
ac:
	O = cf
ad:
	gt = m.G1
	if gt == 0 {
		goto ae
	}
af:
	gu = m.G1
	if gu == 0 {
		goto ag
	}
	u = O
ah:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(f == 9) != 0 {
		goto ai
	}
	aR = r
aj:
	g2 = m.G1
	if g2 != 0 {
		goto ak
	}
	A = base.B2i32(aR == 0)
al:
	g3 = m.G1
	g4 = m.G1
	if g4 != 0 {
		goto am
	}
	if A != 0 {
		cr = o
		goto an
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[26]))
	cp = base.B2i32(g5 == 0)
ao:
	if cp != 0 {
		goto ap
	}
	cq = 1
aq:
	if cq != 0 {
		goto ar
	}
	ah = o
as:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 11) != 0 {
		goto at
	}
	ai = ah
au:
	hd = m.G1
	if hd == 0 {
		goto av
	}
	cr = ai
an:
	he = m.G1
	if he == 0 {
		goto aw
	}
	cs = cr
ax:
	Q = cs
d:
	hg = m.G1
	if hg|Q == 0 {
		am = c
		cz = d
		cA = Q
		a2 = u
		cB = A
		goto ay
	}
	aS = Q
	aT = u
	aU = A
az:
	hh = m.G1
	if hh == 0 {
		goto aA
	}
	aj = d
aB:
	hi = m.G1
	if hi == 0 {
		goto aC
	}
aD:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 12) != 0 {
		goto aE
	}
c:
	hl = m.G1
	if hl == 0 {
		goto aF
	}
	aV = aj
	aW = aS
	aX = aT
	aY = aU
aG:
	hm = m.G1
	if hm == 0 {
		goto aH
	}
	ak = c
aI:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 13) != 0 {
		goto aJ
	}
aK:
	hT = m.G1
	if hT == 0 {
		goto aL
	}
	am = ak
	cz = aV
	cA = aW
	a2 = aX
	cB = aY
ay:
	hU = m.G1
	if hU == 0 {
		goto aM
	}
aN:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 14) != 0 {
		goto aO
	}
aP:
	is = m.G1
	if is == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 28
	cK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a9 = cL
	F = cR
	w = cM
	x = cN
	ba = cO
	s = cP
	t = cQ
	goto p
a:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = n
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 28
	m.StepsLeft = b
	return 0
q:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	f = cY
	goto r
s:
	c0 = m.G0
	ao = c0 - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = w
	c = ao
	G = base.B2i32(x != 2)
	goto t
u:
	bb = c1
	goto v
w:
	c2 = m.G1
	bc = 0
	if base.B2i32(c2 == bc)|base.B2i32(f == bc) != 0 {
		goto aR
	}
	av = G
aS:
	dD = m.G1
	if dD == 0 {
		q = av
		goto A
	}
	aw = av
	goto x
aR:
	C = 0
	c3 = m.G1
	if c3 == 2 {
		goto aT
	}
	bd = C
	be = C
	bf = C
	bg = C
aU:
	dc = m.G1
	if dc == 2 {
		goto aV
	}
	bh = C
aW:
	dj = m.G1
	if dj == 0 {
		goto aX
	}
	aq = bd
	ar = be
	H = bf
	as = bg
	bj = C
aY:
	dl = m.G1
	if dl == 0 {
		goto aZ
	}
	U = aq
a0:
	dm = m.G1
	bk = 0
	if base.B2i32(dm == bk)|base.B2i32(bh == bk) != 0 {
		goto a1
	}
	at = U
a2:
	dp = m.G1
	if dp == 0 {
		goto a3
	}
	bp = at
a4:
	au = bp
a5:
	dq = m.G1
	if dq == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dC = m.G1
	if dC == 1 {
		g = c
		h = w
		i = x
		j = G
		k = s
		l = t
		n = 0
		goto a
	}
	av = br
	goto aS
aT:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	da = *(*int32)(unsafe.Add(a, uint32(S)+8))
	db = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bd = c8
	be = db
	bf = c9
	bg = da
	goto aU
a7:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ar
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	br = 0
	goto e
aV:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bh = di
	goto aW
aX:
	dk = m.G0
	ap = dk - 16
	m.G0 = ap
	T = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = T
	bi = *(*int32)(unsafe.Add(a, _consts[27]))
	aq = T
	ar = bi
	H = ap
	as = T
	bj = base.B2i32(bi == T)
	goto aY
aZ:
	if bj != 0 {
		au = aq
		goto a5
	}
	U = H + 12
	goto a0
a1:
	m.StepsLeft = b - 1
	dn = Fn3944(m, ar, 16822849, U)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto a7
	}
	at = dn
	goto a2
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bm = 0
	if bm < bl {
		goto a8
	}
	bn = bm
a9:
	if at != 0 {
		goto ba
	}
	bo = 0
bb:
	bp = bo
	goto a4
a8:
	bn = bl
	goto a9
ba:
	bo = bn & 16777215
	goto bb
a6:
	dr = *(*int32)(unsafe.Add(a, _consts[28]))
	if au < dr {
		goto bc
	}
	bq = as
bd:
	m.G0 = H + 16
	br = bq
	goto e
bc:
	ds = *(*int32)(unsafe.Add(a, uint32(au*12)+uint32(_consts[29])))
	bq = ds
	goto bd
y:
	m.StepsLeft = b - 1
	dF = Fn608(m, x)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dG = m.G1
	if dG == bs {
		g = c
		h = w
		i = x
		j = aw
		k = s
		l = t
		n = bs
		goto a
	}
	bt = dF
	goto z
B:
	ax = 0
	dI = m.G1
	if dI == 2 {
		goto be
	}
	p = w
	bu = ax
	bv = ax
bf:
	dQ = m.G1
	if dQ == 2 {
		goto bg
	}
	I = ax
bh:
	dX = m.G1
	if dX == 0 {
		goto bi
	}
	az = bu
	D = bv
bj:
	dZ = m.G1
	if dZ == 0 {
		goto bk
	}
	W = az
bl:
	d2 = m.G1
	if W != 0 {
		goto bm
	}
	by = 1
bn:
	if by != 0 {
		goto bo
	}
	K = W
bp:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(I == 1) != 0 {
		goto bq
	}
	aB = p
br:
	ea = m.G1
	if ea == 0 {
		goto bs
	}
	X = aB
bt:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(I == 2) != 0 {
		goto bu
	}
	bC = X
bv:
	ee = m.G1
	if ee == 0 {
		goto bw
	}
	bD = bC
bx:
	aC = bD
	aD = K
by:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(I == 3) != 0 {
		goto bz
	}
	bE = aD
bA:
	ej = m.G1
	if ej == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	et = m.G1
	if et == 1 {
		g = c
		h = w
		i = x
		j = q
		k = s
		l = t
		n = 2
		goto a
	}
	aF = bF
	goto C
be:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(ay)))
	dO = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	p = dN
	bu = dP
	bv = dO
	goto bf
b:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aa
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = D
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bF = 0
	goto f
bg:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	I = dW
	goto bh
bi:
	dY = m.G0
	bw = dY - 16
	m.G0 = bw
	az = base.B2i32(p == 0)
	D = bw
	goto bj
bk:
	if az != 0 {
		goto g
	}
	if p&3 != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	d0 = base.B2i32(bx&31 == 5)
	if bx&31 == 5 {
		aC = p
		aD = d0
		goto by
	}
g:
	d1 = *(*int32)(unsafe.Add(a, _consts[30]))
	W = d1
	goto bl
bm:
	by = d2
	goto bn
bo:
	aA = W
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = m.G1
	bz = 0
	if base.B2i32(d3 == bz)|base.B2i32(I == bz) != 0 {
		goto bD
	}
	J = aA
bE:
	d6 = m.G1
	if d6 == 0 {
		goto bF
	}
bG:
	K = J
	goto bp
bD:
	m.StepsLeft = b - 1
	d4 = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		Y = p
		Z = aA
		aa = 0
		goto b
	}
	J = d4
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[30])) = J
	if J == 0 {
		aA = J
		goto bC
	}
	goto bG
bq:
	bA = 0
	m.StepsLeft = b - 1
	d8 = Fn5043(m, p, K, bA, bA, p)
	a = m.M
	b = m.StepsLeft
	bB = 1
	d9 = m.G1
	if d9 == bB {
		Y = p
		Z = K
		aa = bB
		goto b
	}
	aB = d8
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aB
	X = D + 12
	goto bt
bu:
	m.StepsLeft = b - 1
	ec = Fn4050(m, X)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		Y = X
		Z = K
		aa = 2
		goto b
	}
	bC = ec
	goto bv
bw:
	ef = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bD = ef
	goto bx
bz:
	m.StepsLeft = b - 1
	eh = Fn1278(m, aC)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		Y = aC
		Z = aD
		aa = 3
		goto b
	}
	bE = eh
	goto bA
bB:
	m.G0 = D + 16
	bF = bE
	goto f
D:
	aG = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = ev
	aH = aG
	goto E
F:
	bG = 0
	ex = m.G1
	if ex == 2 {
		goto bH
	}
	y = ab
	bI = bG
bI:
	eE = m.G1
	if eE == 2 {
		goto bJ
	}
	bJ = bG
bK:
	eL = m.G1
	if eL == 0 {
		goto bL
	}
	aI = bI
bM:
	eN = m.G1
	if eN == 0 {
		goto bN
	}
	aJ = aI
bO:
	eP = m.G1
	bK = 0
	if base.B2i32(eP == bK)|base.B2i32(bJ == bK) != 0 {
		goto bP
	}
	bM = y
bQ:
	bN = bM
bR:
	eS = m.G1
	if eS == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e2 = m.G1
	if e2 == 1 {
		g = c
		h = ab
		i = aH
		j = q
		k = s
		l = t
		n = 3
		goto a
	}
	e = bP
	goto G
bH:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bH)))
	eD = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	y = eC
	bI = eD
	goto bI
bT:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = y
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aJ
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 8
	bP = 0
	goto h
bJ:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bJ = eK
	goto bK
bL:
	eM = *(*int32)(unsafe.Add(a, uint32(y)))
	aI = base.B2i32(eM&51200 == 2048)
	goto bM
bN:
	if aI != 0 {
		bN = y
		goto bR
	}
	m.StepsLeft = b - 1
	eO = Fn2806(m, y)
	a = m.M
	b = m.StepsLeft
	aJ = eO
	goto bO
bP:
	bL = 1
	m.StepsLeft = b - 1
	eQ = Fn3985(m, aJ, y, bL)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == bL {
		goto bT
	}
	bM = eQ
	goto bQ
bS:
	bP = bN
	goto h
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	ac = bQ
	goto I
J:
	bR = 0
	e5 = m.G1
	if e5 == 2 {
		goto bU
	}
	z = ac
	bT = bR
bV:
	fc = m.G1
	if fc == 2 {
		goto bW
	}
	bU = bR
bX:
	fj = m.G1
	if fj == 0 {
		goto bY
	}
	aK = bT
bZ:
	fl = m.G1
	if fl == 0 {
		goto b0
	}
	aL = aK
b1:
	fn = m.G1
	bV = 0
	if base.B2i32(fn == bV)|base.B2i32(bU == bV) != 0 {
		goto b2
	}
	bX = z
b3:
	bY = bX
b4:
	fq = m.G1
	if fq == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fA = m.G1
	if fA == 1 {
		g = c
		h = ac
		i = e
		j = q
		k = s
		l = t
		n = 4
		goto a
	}
	ad = b0
	goto K
bU:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 8
	e9 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	fb = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	z = fa
	bT = fb
	goto bV
b6:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = z
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aL
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 8
	b0 = 0
	goto i
bW:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bU = fi
	goto bX
bY:
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = base.B2i32(fk&51200 == 2048)
	goto bZ
b0:
	if aK != 0 {
		bY = z
		goto b4
	}
	m.StepsLeft = b - 1
	fm = Fn2806(m, z)
	a = m.M
	b = m.StepsLeft
	aL = fm
	goto b1
b2:
	bW = 1
	m.StepsLeft = b - 1
	fo = Fn3985(m, aL, z, bW)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == bW {
		goto b6
	}
	bX = fo
	goto b3
b5:
	b0 = bY
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	goto M
N:
	m.StepsLeft = b - 1
	fD = Fn1043(m, F, 17110624)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		g = c
		h = ad
		i = e
		j = q
		k = s
		l = t
		n = 5
		goto a
	}
	d = fD
	goto O
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	L = b1
	r = base.B2i32(b1 == 0)
	goto Q
R:
	b2 = fG
	goto S
T:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 6) != 0 {
		goto b7
	}
	af = L
b8:
	gf = m.G1
	if gf == 0 {
		goto b9
	}
	b9 = af
ca:
	ca = b9
	goto U
b7:
	fI = m.G1
	if fI == 2 {
		goto cb
	}
	E = L
cc:
	fP = m.G1
	if fP == 2 {
		goto cd
	}
	b3 = 0
ce:
	fW = m.G1
	if fW == 0 {
		goto cf
	}
	ae = E
cg:
	f0 = m.G1
	b4 = 0
	if base.B2i32(f0 == b4)|base.B2i32(b3 == b4) != 0 {
		goto ch
	}
	b5 = ae
ci:
	f3 = m.G1
	if f3 == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ge = m.G1
	if ge == 1 {
		g = c
		h = d
		i = e
		j = q
		k = L
		l = r
		n = 6
		goto a
	}
	af = b7
	goto b8
cb:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	E = fO
	goto cc
ck:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + b6
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = ae
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + b6
	b7 = 0
	goto j
cd:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	b3 = fV
	goto ce
cf:
	fX = *(*int32)(unsafe.Add(a, uint32(E)))
	fY = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = b - 1
	Fn6053(m, fY)
	a = m.M
	b = m.StepsLeft
	fZ = *(*int32)(unsafe.Add(a, uint32(E)+32))
	m.StepsLeft = b - 1
	Fn6053(m, fZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, E)
	a = m.M
	b = m.StepsLeft
	ae = fX
	goto cg
ch:
	m.StepsLeft = b - 1
	f1 = Fn5905(m, ae)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto ck
	}
	b5 = f1
	goto ci
cj:
	b7 = b5
	goto j
b9:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	b8 = base.B2i32(af < aM)
	if af < aM {
		aV = d
		aW = q
		aX = b8
		aY = r
		goto aG
	}
	b9 = b8
	goto ca
V:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 2
	*(*int32)(unsafe.Add(a, uint32(d+8))) = q
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = cb + 12
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+1)))
	if gh&32 != 0 {
		goto cl
	}
	cd = cc
cm:
	gj = *(*int32)(unsafe.Add(a, _consts[26]))
	o = cd
	N = base.B2i32(gj == 0)
	goto W
cl:
	gi = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = gi
	goto cm
X:
	ce = gk
	goto Y
Z:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(f == 7) != 0 {
		goto cn
	}
	aN = N
co:
	gp = m.G1
	if gp == 0 {
		O = aN
		goto ad
	}
	aO = aN
	goto aa
cn:
	m.StepsLeft = b - 1
	gm = Fn4419(m, 791, o, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		g = c
		h = d
		i = e
		j = o
		k = N
		l = r
		n = 7
		goto a
	}
	aN = gm
	goto co
ab:
	m.StepsLeft = b - 1
	gr = Fn5932(m, o)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		g = c
		h = d
		i = e
		j = o
		k = aO
		l = r
		n = 8
		goto a
	}
	cf = gr
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	goto af
ag:
	if O != 0 {
		aS = o
		aT = O
		aU = r
		goto az
	}
	gv = *(*int32)(unsafe.Add(a, _consts[12]))
	u = gv
	goto ah
ai:
	aP = 0
	gx = m.G1
	if gx == 2 {
		goto cp
	}
	cg = aP
cq:
	gE = m.G1
	if gE == 2 {
		goto cr
	}
	ch = aP
cs:
	gL = m.G1
	if gL == 0 {
		goto ct
	}
	cj = u
	P = cg
	ck = aP
cu:
	gM = m.G1
	if gM == 0 {
		goto cv
	}
cw:
	gN = m.G1
	cl = 0
	if base.B2i32(gN == cl)|base.B2i32(ch == cl) != 0 {
		goto cx
	}
cy:
	gP = m.G1
	if gP != 0 {
		goto cz
	}
	cm = 1
cA:
	aQ = cm
k:
	gQ = m.G1
	if gQ == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g1 = m.G1
	if g1 == 1 {
		g = c
		h = d
		i = e
		j = o
		k = u
		l = r
		n = 9
		goto a
	}
	aR = co
	goto aj
cp:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	cg = gD
	goto cq
cC:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cn = 4
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cn
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = P
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cn
	co = 0
	goto l
cr:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	ch = gK
	goto cs
ct:
	ci = u - 33
	cj = ci
	P = 0
	ck = base.B2i32(15 < uint32(ci))
	goto cu
cv:
	if ck != 0 {
		aQ = P
		goto k
	}
	if int32(1)<<(uint(cj)%32)&33025 == 0 {
		aQ = P
		goto k
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn1529(m)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		goto cC
	}
	goto cy
cz:
	cm = P
	goto cA
cB:
	co = aQ
	goto l
ak:
	A = aR
	goto al
am:
	cp = A
	goto ao
ap:
	cq = g3
	goto aq
ar:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 10) != 0 {
		goto cD
	}
	ag = o
cE:
	g9 = m.G1
	if g9 == 0 {
		goto cF
	}
	ah = ag
	goto as
cD:
	m.StepsLeft = b - 1
	g7 = Fn4419(m, 791, o, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = c
		h = d
		i = e
		j = o
		k = u
		l = A
		n = 10
		goto a
	}
	ag = g7
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	Q = ag
	goto d
at:
	m.StepsLeft = b - 1
	hb = Fn5932(m, ah)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		g = c
		h = d
		i = e
		j = ah
		k = u
		l = A
		n = 11
		goto a
	}
	ai = hb
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	Q = ai
	goto d
aw:
	hf = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = hf
	goto ax
aA:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	aj = base.B2i32(e == 0)
	goto aB
aC:
	if aj != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1499(m, F, e)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		g = c
		h = aj
		i = e
		j = aS
		k = aT
		l = aU
		n = 12
		goto a
	}
	goto c
aF:
	m.G0 = c + 16
	m.StepsLeft = b
	return F
aH:
	hn = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = hn
	goto aI
aJ:
	hp = m.G1
	if hp == 2 {
		goto cG
	}
	al = ak
	aZ = 16808517
cH:
	hw = m.G1
	if hw == 2 {
		goto cI
	}
	a0 = 0
cJ:
	hD = m.G1
	cu = 0
	if base.B2i32(hD == cu)|base.B2i32(a0 == cu) != 0 {
		goto cK
	}
	a1 = al
cL:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(a0 == 1) != 0 {
		goto cM
	}
cN:
	hI = m.G1
	if hI == 0 {
		goto cO
	}
cP:
	hS = m.G1
	if hS == 1 {
		g = ak
		h = aV
		i = e
		j = aW
		k = aX
		l = aY
		n = 13
		goto a
	}
	goto aK
cG:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 8
	ht = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(ct)))
	hv = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	al = hu
	aZ = hv
	goto cH
m:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = cx
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cw
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = aZ
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	goto cP
cI:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	a0 = hC
	goto cJ
cK:
	m.StepsLeft = b - 1
	hE = Fn1108(m, al, aZ)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		cw = al
		cx = 0
		goto m
	}
	a1 = hE
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn1138(m, a1)
	a = m.M
	b = m.StepsLeft
	cv = 1
	hH = m.G1
	if hH == cv {
		cw = a1
		cx = cv
		goto m
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = am + 12
	goto aN
aO:
	hW = m.G1
	if hW == 2 {
		goto cQ
	}
	an = 16834364
	a4 = a2
	a5 = e
cR:
	h4 = m.G1
	if h4 == 2 {
		goto cS
	}
	a6 = 0
cT:
	ib = m.G1
	cC = 0
	if base.B2i32(ib == cC)|base.B2i32(a6 == cC) != 0 {
		goto cU
	}
	a7 = an
cV:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(a6 == 1) != 0 {
		goto cW
	}
cX:
	ih = m.G1
	if ih == 0 {
		goto cY
	}
cZ:
	ir = m.G1
	if ir == 1 {
		g = am
		h = cz
		i = e
		j = cA
		k = a2
		l = cB
		n = 14
		goto a
	}
	goto aP
cQ:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 12
	h0 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	h2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	an = h1
	a4 = h2
	a5 = h3
	goto cR
n:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = cF
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cE
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a5
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 12
	goto cZ
cS:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	a6 = ia
	goto cT
cU:
	m.StepsLeft = b - 1
	ic = Fn1115(m, an, a4, a5)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		cE = an
		cF = 0
		goto n
	}
	a7 = ic
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn1138(m, a7)
	a = m.M
	b = m.StepsLeft
	cD = 1
	ig = m.G1
	if ig == cD {
		cE = a7
		cF = cD
		goto n
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bI, bJ, bK, bL, bM, s, bN, bO, bP, bQ, bR, bS, bT, bU, p int32
	var d, Q, aR, aS, as, at, au, bV, bW, bX, bY, bZ, b0, b1, f, b2 int32
	var b3, aT, R, c, b4, aU, b5, b6, b7, b8, S, D, E, T, b9, aV int32
	var ca, aW, cb, cc, U, cd, av, q, V, ce, aX, W, X, aY, aZ, a0 int32
	var a1, F, Y, Z, aa, ab, cf, aw, cg, ch, G, ax, a2, ac, e, ci int32
	var cj, ck, cl, H, cm, cn, co, a3, cp, cq, a4, ad, cr, cs, ct, ae int32
	var cu, ay, cv, cw, cx, cy, cz, B, cA, cB, cC, cD, cE, cF, af, az int32
	var aA, aB, aC, a5, cG, cH, cI, cJ, cK, cL, cM, a6, cN, cO, aD, cP int32
	var a7, cQ, cR, a8, cS, cT, cU, cV, cW, cX, cY, C, cZ, c0, c1, a9 int32
	var c2, aE, c3, r, c4, ba, bb, I, t, ag, c5, aF, J, c6, c7, c8 int32
	var c9, da, db, dc, dd, ah, de, df, dg, dh, di, dj, dk, dl, bc, dm int32
	var dn, bd, do, dp, dq, dr, ds, dt, be, du, dv, dw, dx, dy, bf, dz int32
	var ai, dA, bg, dB, bh, aG, dC, aH, aj, bi, dD, ak, aI, aJ, dE, aK int32
	var dF, dG, dH, dI, dJ, bj, dK, dL, al, bk, dM, dN, dO, dP, dQ, dR int32
	var dS, bl, dT, bm, z, bn, dU, dV, dW, bo, dX, dY, aL, dZ, bp, d0 int32
	var d1, d2, d3, d4, d5, d6, bq, d7, d8, d9, br, ea, bs, eb, ec, bt int32
	var aM, u, o, ed, bu, bv, aN, ee, ef, eg, aO, eh, K, am, an, ei int32
	var bw, L, v, w, ej, ao, ek, el, em, bx, by, x, ap, N, en, eo int32
	var O, ep, bz, eq, er, es, aP, et, bA, eu, aq, ev, ew, ex, bB, ey int32
	var bC, bD, bE, bF, bG, P, ez, ar, eA, eB, eC, eD, eE, bH, aQ, eF int32
	var g, h, i, j, k, l, n, eG, eH, eI, eJ, eK, eL, y, eM, eN int32
	var eO int32
	A = 0
	bI = m.G1
	if bI == 2 {
		goto l
	}
	p = l0
	d = l1
	Q = l2
	aR = A
	aS = A
	as = A
	at = A
	au = A
m:
	bV = m.G1
	if bV == 2 {
		goto n
	}
	f = A
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	R = aR
	c = aS
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	S = R
	D = as
	E = at
	T = au
s:
	b9 = m.G1
	if E != 0 {
		goto t
	}
	aV = 1
u:
	if aV == 0 {
		q = S
		V = T
		goto d
	}
	ca = m.G1
	aW = 0
	if base.B2i32(ca == aW)|base.B2i32(f == aW) != 0 {
		goto v
	}
	U = T
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	q = S
	V = U
d:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	aZ = p
	a0 = D
	a1 = E
z:
	F = aZ
	Y = q
	Z = a0
	aa = a1
	ab = V
e:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
B:
	ch = m.G1
	if ch == 0 {
		goto C
	}
	G = F
	ax = Y
	a2 = Z
	ac = aa
	e = ab
D:
	ci = m.G1
	if ci == 0 {
		goto E
	}
	H = a2
F:
	cm = m.G1
	if cm == 0 {
		goto G
	}
	ad = ax
H:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	ae = ad
J:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	aE = ae
L:
	c3 = m.G1
	if c3 == 0 {
		aQ = aE
		goto f
	}
	r = aE
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	I = G
	t = H
	ag = ac
O:
	c5 = m.G1
	if c5 == 0 {
		goto P
	}
	J = ag
Q:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	ai = I
S:
	dA = m.G1
	if dA == 0 {
		goto T
	}
	bh = ai
	aG = J
U:
	dC = m.G1
	if dC == 0 {
		goto V
	}
	ak = bh
	aI = t
	aJ = aG
W:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	bs = ak
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	bt = aI
aa:
	aM = bs
	u = bt
	o = aJ
g:
	ed = m.G1
	if ed == 0 {
		goto ab
	}
	aN = aM
ac:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	aO = aN
ae:
	eh = m.G1
	if eh == 0 {
		L = aO
		v = u
		w = o
		goto b
	}
	K = aO
	am = u
	an = o
c:
	ei = m.G1
	if ei == 0 {
		goto af
	}
	bw = K
ag:
	L = bw
	v = am
	w = an
b:
	ej = m.G1
	if ej == 0 {
		goto ah
	}
	ao = L
ai:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
ak:
	em = m.G1
	if em == 0 {
		goto al
	}
	x = ao
	ap = d
	N = r
am:
	en = m.G1
	if en == 0 {
		goto an
	}
	O = ap
ao:
	ep = m.G1
	if O != 0 {
		goto ap
	}
	bz = 1
aq:
	if bz != 0 {
		goto ar
	}
	bA = O
as:
	eu = m.G1
	if eu != 0 {
		goto at
	}
	aq = c + 28
au:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 9) != 0 {
		goto av
	}
	bB = aq
aw:
	ey = m.G1
	if ey == 0 {
		goto ax
	}
	bE = bB
	bF = N
ay:
	bG = bE
	P = bF
az:
	ez = m.G1
	if ez == 0 {
		goto aA
	}
	ar = bG
aB:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
aD:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
	bH = P
aF:
	aQ = bH
f:
	eF = m.G1
	if eF == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 32
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p = bN
	d = bU
	Q = bO
	aR = bP
	aS = bQ
	as = bR
	at = bS
	au = bT
	goto m
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = n
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = l
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 32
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
	f = b1
	goto o
p:
	b3 = m.G0
	aT = b3 - 32
	m.G0 = aT
	R = base.B2i32(p <= 0)
	c = aT
	goto q
r:
	if R != 0 {
		F = p
		Y = R
		Z = as
		aa = at
		ab = au
		goto e
	}
	aU = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(p<<(uint(aU)%32)+d-4)))
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	m.StepsLeft = b - 1
	b8 = Fn4895(m, b7)
	a = m.M
	b = m.StepsLeft
	S = p
	D = b5
	E = base.B2i32(b8 == 0)
	T = aU
	goto s
t:
	aV = b9
	goto u
v:
	m.StepsLeft = b - 1
	cb = Fn1634(m, D)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = p
		h = d
		i = S
		j = D
		k = E
		l = T
		n = 0
		goto a
	}
	U = cb
	goto w
x:
	av = p - 1
	if av != 0 {
		q = av
		V = U
		goto d
	}
	F = 0
	Y = av
	Z = D
	aa = E
	ab = U
	goto e
y:
	aX = 1
	if uint32(aX) < uint32(q) {
		goto aH
	}
	W = aX
aI:
	X = base.B2i32(uint32(W) < uint32(q))
	aY = base.B2i32(W+X == q)
	if W+X == q {
		G = p
		ax = q
		a2 = aY
		ac = X
		e = V
		goto D
	}
	aZ = q
	a0 = aY
	a1 = X
	goto z
aH:
	W = 2
	goto aI
A:
	aw = 1
	m.StepsLeft = b - 1
	Fn4903(m, F, aw, 3)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aw {
		g = F
		h = d
		i = Y
		j = Z
		k = aa
		l = ab
		n = aw
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cj = *(*int32)(unsafe.Add(a, _consts[2]))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	m.StepsLeft = b - 1
	cl = Fn4896(m, ck)
	a = m.M
	b = m.StepsLeft
	H = base.B2i32(cl != 0)
	goto F
G:
	if H != 0 {
		r = ax
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, _consts[2]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	m.StepsLeft = b - 1
	a3 = Fn4907(m, co)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto aJ
	}
	a4 = 0
aK:
	ad = a4
	goto H
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	a4 = cq
	goto aK
I:
	m.StepsLeft = b - 1
	cs = Fn4347(m, ad)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = G
		h = d
		i = ad
		j = H
		k = ac
		l = e
		n = 2
		goto a
	}
	ae = cs
	goto J
K:
	ay = 0
	cv = m.G1
	if cv == 2 {
		goto aL
	}
	af = Q
	az = ae
	aA = G
	aB = d
	aC = ay
	a5 = ay
aM:
	cG = m.G1
	if cG == 2 {
		goto aN
	}
	a6 = ay
aO:
	cN = m.G1
	if cN == 0 {
		goto aP
	}
	aD = a5
aQ:
	cP = m.G1
	a7 = 0
	if base.B2i32(cP == a7)|base.B2i32(a6 == a7) != 0 {
		goto aR
	}
	a8 = af
aS:
	cS = m.G1
	if cS == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c2 = m.G1
	if c2 == 1 {
		g = G
		h = d
		i = ae
		j = H
		k = ac
		l = e
		n = 3
		goto a
	}
	aE = a9
	goto L
aL:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(B)+20))
	af = cA
	az = cB
	aA = cC
	aB = cD
	aC = cE
	a5 = cF
	goto aM
aU:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aD
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	a9 = 0
	goto h
aN:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a6 = cM
	goto aO
aP:
	m.StepsLeft = b - 1
	cO = Fn1156(m)
	a = m.M
	b = m.StepsLeft
	aD = cO
	goto aQ
aR:
	m.StepsLeft = b - 1
	cQ = Fn869(m, af, az, aA, aB, aC, aD)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aU
	}
	a8 = cQ
	goto aS
aT:
	a9 = a8
	goto h
N:
	ba = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	bb = 2
	I = bb
	t = ba
	ag = base.B2i32(r != bb)
	goto O
P:
	if ag != 0 {
		bh = I
		aG = ag
		goto U
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aF == 2 {
		K = I
		am = t
		an = aF
		goto c
	}
	J = aF
	goto Q
R:
	c7 = m.G1
	if c7 == 2 {
		goto aV
	}
	ah = J
aW:
	de = m.G1
	df = m.G1
	if df == 2 {
		goto aX
	}
	bc = 0
aY:
	if base.B2i32(de == 0)|base.B2i32(bc == 0) != 0 {
		goto aZ
	}
	bd = ah
a0:
	do = m.G1
	if do == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dz = m.G1
	if dz == 1 {
		g = I
		h = d
		i = r
		j = t
		k = J
		l = e
		n = 4
		goto a
	}
	ai = bf
	goto S
aV:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ah = dd
	goto aW
a2:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + be
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = ah
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + be
	bf = 0
	goto i
aX:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bc = dl
	goto aY
aZ:
	m.StepsLeft = b - 1
	dm = Fn2847(m, ah, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto a2
	}
	bd = dm
	goto a0
a1:
	bf = bd
	goto i
T:
	if ai != 2 {
		K = ai
		am = t
		an = J
		goto c
	}
	bg = d + 4
	dB = *(*int32)(unsafe.Add(a, uint32(bg)))
	aM = bg
	u = t
	o = dB
	goto g
V:
	if uint32(r) < 3 {
		K = t
		am = t
		an = aG
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	aj = 2
	bi = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dD = base.B2i32(aH == aj)
	if aH == aj {
		aM = dD
		u = aj
		o = bi
		goto g
	}
	ak = c + 16
	aI = aj
	aJ = bi
	goto W
X:
	aK = 0
	dF = m.G1
	if dF == 2 {
		goto a3
	}
	al = ak
	bk = aK
a4:
	dM = m.G1
	if dM == 2 {
		goto a5
	}
	bl = aK
a6:
	dT = m.G1
	if dT == 0 {
		goto a7
	}
	z = bk
	bn = aK
a8:
	dU = m.G1
	if dU == 0 {
		goto a9
	}
ba:
	dW = m.G1
	bo = 0
	if base.B2i32(dW == bo)|base.B2i32(bl == bo) != 0 {
		goto bb
	}
	aL = z
bc:
	dZ = m.G1
	if dZ == 0 {
		goto bd
	}
be:
	bp = aL
bf:
	d0 = m.G1
	if d0 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		g = ak
		h = d
		i = r
		j = aI
		k = aJ
		l = e
		n = 5
		goto a
	}
	bs = br
	goto Y
a3:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bj)))
	dL = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	al = dK
	bk = dL
	goto a4
bh:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = al
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = z
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	br = 0
	goto j
a5:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bl = dS
	goto a6
a7:
	bm = *(*int32)(unsafe.Add(a, uint32(al)))
	z = bm
	bn = base.B2i32(bm == 0)
	goto a8
a9:
	if bn != 0 {
		goto k
	}
	if z&3 != 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if dV&31 == 5 {
		bp = z
		goto bf
	}
k:
	goto ba
bb:
	m.StepsLeft = b - 1
	dX = Fn2845(m, z, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto bh
	}
	aL = dX
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(al))) = aL
	goto be
bg:
	br = bp
	goto j
Z:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = ec
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	if o == 2 {
		L = -1
		v = u
		w = o
		goto b
	}
	bu = 0
	bv = base.B2i32(o&1 == bu)
	if bv != bu {
		aN = bv
		goto ac
	}
	L = o >> 1
	v = u
	w = o
	goto b
ad:
	m.StepsLeft = b - 1
	ef = Fn2657(m, o)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = aN
		h = d
		i = r
		j = u
		k = o
		l = e
		n = 6
		goto a
	}
	aO = ef
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	bw = -1
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	ao = c + 16
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2108(m, Q, r, d, e, ao)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = ao
		h = d
		i = r
		j = v
		k = w
		l = e
		n = 7
		goto a
	}
	goto ak
al:
	bx = 2
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if by == bx {
		aQ = bx
		goto f
	}
	x = by
	ap = base.B2i32(e == 2)
	N = 0
	goto am
an:
	if ap != 0 {
		bG = ap
		P = N
		goto az
	}
	eo = *(*int32)(unsafe.Add(a, _consts[32]))
	O = eo
	goto ao
ap:
	bz = ep
	goto aq
ar:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 8) != 0 {
		goto bi
	}
	aP = O
bj:
	et = m.G1
	if et == 0 {
		goto bk
	}
bl:
	bA = aP
	goto as
bi:
	m.StepsLeft = b - 1
	er = Fn4342(m, 16813682, 5)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = x
		h = O
		i = N
		j = v
		k = w
		l = e
		n = 8
		goto a
	}
	aP = er
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[32])) = aP
	goto bl
at:
	aq = bA
	goto au
av:
	m.StepsLeft = b - 1
	ew = Fn513(m, e, 17860660, -2, aq)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = x
		h = aq
		i = N
		j = v
		k = w
		l = e
		n = 9
		goto a
	}
	bB = ew
	goto aw
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = base.B2i32(bC != 10)
	bE = bD
	bF = bD & base.B2i32(bC&-3 != 0)
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(P)
	ar = c + 4
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2109(m, ar, x)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = x
		h = ar
		i = P
		j = v
		k = w
		l = e
		n = 10
		goto a
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	eD = Fn1161(m, 1381, c, 1382, x)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = x
		h = ar
		i = P
		j = v
		k = w
		l = e
		n = 11
		goto a
	}
	bH = eD
	goto aF
aG:
	m.G0 = c + 32
	m.StepsLeft = b
	return aQ
}
func Fn2026(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, di, dj, dk, dl, dm, V, dn, do, dp, dq, c, bP, bQ, u, dr int32
	var ds, dt, du, dv, dw, dx, d, dy, bR, W, X, dz, bS, j, Y, dA int32
	var dB, bT, C, Z, D, E, dC, bU, aU, dD, bV, F, dE, dF, dG, dH int32
	var dI, G, dJ, dK, dL, dM, dN, k, bW, bX, aV, aW, dO, dP, dQ, dR int32
	var dS, dT, dU, aa, dV, bY, ab, ac, dW, bZ, dX, b0, dY, dZ, o, d0 int32
	var ad, aX, ae, af, d1, b1, b2, ag, ah, d2, b3, d3, d4, b4, d5, b5 int32
	var aY, d6, d7, b6, d8, b7, b8, aZ, a0, d9, ea, eb, ec, b9, q, ed int32
	var a1, a2, a3, a4, a5, ee, ef, eg, eh, ei, ej, H, ek, el, em, en int32
	var a6, eo, v, ep, ai, eq, I, aj, ak, er, a7, es, et, r, eu, ca int32
	var cb, a8, J, l, ev, ew, cc, K, al, L, N, ex, cd, a9, ey, O int32
	var ez, eA, eB, eC, eD, P, eE, eF, eG, eH, eI, n, ce, cf, ba, bb int32
	var eJ, eK, eL, eM, eN, eO, eP, am, eQ, cg, an, ao, eR, ch, eS, ci int32
	var eT, eU, p, eV, ap, bc, aq, ar, eW, cj, ck, as, at, eX, cl, eY int32
	var eZ, cm, e0, cn, bd, e1, e2, co, e3, cp, cq, be, bf, e4, e5, e6 int32
	var e7, cr, s, e8, bg, bh, bi, bj, bk, e9, fa, fb, fc, fd, fe, Q int32
	var ff, fg, fh, fi, bl, fj, w, fk, au, cs, av, aw, bm, fl, ct, fm int32
	var fn, x, fo, cu, cv, cw, cx, cy, cz, bn, cA, cB, fp, cC, bo, bp int32
	var bq, fq, fr, ax, fs, ft, fu, R, y, S, T, fv, fw, fx, cD, br int32
	var bs, bt, fy, fz, ay, fA, fB, fC, bu, az, aA, aB, fD, aC, fE, fF int32
	var fG, fH, fI, fJ, fK, cE, fL, fM, fN, fO, fP, fQ, fR, cF, fS, cG int32
	var cH, cI, cJ, fT, cK, cL, aD, aE, fU, fV, fW, cM, fX, fY, cN, fZ int32
	var f0, cO, cP, f1, f2, f3, f4, f5, f6, f7, cQ, f8, f9, ga, gb, gc int32
	var gd, ge, gf, aF, gg, gh, gi, cR, cS, aG, bv, gj, gk, gl, aH, aI int32
	var gm, gn, gp, gq, gr, gs, bw, gt, gu, gv, aJ, bx, by, gw, gx, gy int32
	var gz, gA, gB, gC, bz, gD, cT, gE, gF, bA, gG, cU, gH, gI, cV, cW int32
	var gJ, gK, gL, gM, gN, gO, bB, gP, gQ, gR, gS, gT, t, z, A, B int32
	var gU, gV, gW, cX, bC, bD, bE, gX, gY, aK, gZ, g0, g1, bF, aL, aM int32
	var aN, g2, aO, g3, g4, g5, g6, g7, g8, g9, cY, ha, hb, hc, hd, he int32
	var hf, hg, cZ, hh, c0, c1, c2, c3, hi, c4, c5, aP, aQ, hj, hk, hl int32
	var c6, hm, hn, c7, ho, hp, c8, c9, hq, hr, hs, ht, hu, hv, hw, da int32
	var hx, hy, hz, hA, hB, hC, hD, hE, aR, hF, hG, hH, bG, db, dc, dd int32
	var hI, hJ, hK, bH, bI, hL, hM, hN, hO, hP, hQ, bJ, hR, hS, hT, aS int32
	var bK, bL, hU, hV, hW, hX, hY, hZ, h0, bM, h1, de, h2, h3, bN, h4 int32
	var df, h5, h6, dg, dh, h7, h8, h9, ia, ib, ic, bO, id, ie, ig, ih int32
	var ii, e, f, g, h, i, ij, ik, il, im, in, io, aT, ip, iq, ir int32
	_, _ = f1, hq
	U = 0
	di = m.G1
	if di == 2 {
		goto q
	}
	c = l0
	bP = U
	bQ = U
	u = U
r:
	dr = m.G1
	if dr == 2 {
		goto s
	}
	d = U
t:
	dy = m.G1
	if dy == 0 {
		goto u
	}
	W = bP
	X = bQ
v:
	dz = m.G1
	if dz == 0 {
		goto w
	}
	j = W
	Y = X
x:
	dA = m.G1
	if dA == 0 {
		goto y
	}
	D = Y
	E = u
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	aU = D
B:
	dD = m.G1
	bV = 0
	if base.B2i32(dD == bV)|base.B2i32(d == bV) != 0 {
		goto C
	}
D:
	a6 = aU
j:
	eo = m.G1
	if eo == 0 {
		goto E
	}
	I = j
	aj = a6
	ak = E
F:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
	r = ak
H:
	eu = m.G1
	if eu == 0 {
		goto I
	}
	cb = aj
J:
	a8 = I
	J = cb
	l = r
k:
	ev = m.G1
	if ev == 0 {
		goto K
	}
	L = a8
	N = J
L:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	a9 = L
N:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
P:
	bl = a9
l:
	fj = m.G1
	if fj == 0 {
		goto Q
	}
	av = c
	aw = bl
	bm = N
R:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	x = aw
T:
	fo = m.G1
	if fo == 0 {
		goto U
	}
	cw = av
	cx = x
	cy = bm
V:
	cz = cw
	bn = cx
	cA = cy
	cB = l
W:
	fp = m.G1
	if fp == 0 {
		goto X
	}
	cC = cz
	bo = bn
	bp = cA
	bq = cB
Y:
	fq = m.G1
	if fq == 0 {
		goto Z
	}
	ax = cC
aa:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
ac:
	fu = m.G1
	if fu == 0 {
		goto ad
	}
	R = ax
	y = bo
	S = bp
	T = bq
e:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
af:
	fx = m.G1
	if fx == 0 {
		goto ag
	}
	cD = R
	br = y
	bs = S
	bt = T
ah:
	fy = m.G1
	if fy == 0 {
		goto ai
	}
	ay = cD
aj:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(d == 6) != 0 {
		goto ak
	}
al:
	fC = m.G1
	if fC == 0 {
		goto am
	}
	bu = ay
	az = br
	aA = bs
	aB = bt
an:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
ap:
	ge = m.G1
	if ge == 0 {
		goto aq
	}
	aF = bu
ar:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
at:
	gi = m.G1
	if gi == 0 {
		goto au
	}
	cR = aF
	cS = az
	aG = aA
	bv = aB
av:
	gj = m.G1
	if gj == 0 {
		goto aw
	}
	aH = cR
	aI = cS
ax:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
az:
	gT = m.G1
	if gT == 0 {
		goto aA
	}
	t = aH
	z = aI
	A = aG
	B = bv
d:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
aC:
	gW = m.G1
	if gW == 0 {
		goto aD
	}
	cX = t
	bC = z
	bD = A
	bE = B
aE:
	gX = m.G1
	if gX == 0 {
		goto aF
	}
	aK = cX
aG:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
aI:
	g1 = m.G1
	if g1 == 0 {
		goto aJ
	}
	bF = aK
	aL = bC
	aM = bD
	aN = bE
aK:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
aM:
	hD = m.G1
	if hD == 0 {
		goto aN
	}
	aR = bF
aO:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(d == 13) != 0 {
		goto aP
	}
aQ:
	hH = m.G1
	if hH == 0 {
		goto aR
	}
	bG = aR
	db = aL
	dc = aM
	dd = aN
aS:
	hI = m.G1
	if hI == 0 {
		goto aT
	}
	bH = bG
	bI = db
aU:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 14) != 0 {
		goto aV
	}
aW:
	ii = m.G1
	if ii == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	do = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c = dn
	bP = dq
	bQ = do
	u = dp
	goto r
a:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = i
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = e
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = h
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 16
	m.StepsLeft = b
	return 0
s:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	d = dx
	goto t
u:
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	W = bR
	X = base.B2i32(bR == 0)
	goto v
w:
	if X != 0 {
		cC = c
		bo = W
		bp = X
		bq = u
		goto Y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W - -64)))
	j = bS
	Y = base.B2i32(bS == 0)
	goto x
y:
	if Y != 0 {
		a8 = j
		J = Y
		l = u
		goto k
	}
	dB = base.B2i32(c == j)
	if c == j {
		a8 = j
		J = dB
		l = u
		goto k
	}
	bT = j & 3
	if bT != 0 {
		R = c
		y = j
		S = bT
		T = u
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = C & 31
	if Z == 27 {
		R = c
		y = j
		S = C
		T = Z
		goto e
	}
	if C&2048 != 0 {
		R = c
		y = j
		S = C
		T = Z
		goto e
	}
	D = C
	E = base.B2i32(Z != 5)
	goto z
A:
	if E != 0 {
		a6 = D
		goto j
	}
	bU = base.B2i32(D&49152 == 0)
	if D&49152 == 0 {
		a6 = bU
		goto j
	}
	aU = bU
	goto B
C:
	F = 0
	dE = m.G1
	if dE == 2 {
		goto aY
	}
	k = j
	bW = F
	bX = F
	aV = F
	aW = F
aZ:
	dO = m.G1
	if dO == 2 {
		goto a0
	}
	aa = F
a1:
	dV = m.G1
	if dV == 0 {
		goto a2
	}
	ab = bW
	ac = bX
a3:
	dW = m.G1
	if ac != 0 {
		goto a4
	}
	bZ = 1
a5:
	if bZ == 0 {
		q = ab
		goto b
	}
	dX = m.G1
	b0 = 0
	if base.B2i32(dX == b0)|base.B2i32(aa == b0) != 0 {
		goto a6
	}
a7:
	dZ = m.G1
	if dZ == 0 {
		goto a8
	}
	ad = ab
	aX = ac
	ae = aV
	af = aW
a9:
	d1 = m.G1
	if d1 == 0 {
		goto ba
	}
	ag = ad
	ah = aX
bb:
	d2 = m.G1
	if ah != 0 {
		goto bc
	}
	b3 = 1
bd:
	if b3 != 0 {
		goto be
	}
	aY = ag
bf:
	d6 = m.G1
	if d6 == 0 {
		goto bg
	}
	b7 = aY
	b8 = ah
bh:
	aZ = b7
	a0 = b8
bi:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aa == 2) != 0 {
		goto bj
	}
bk:
	eb = m.G1
	if eb == 0 {
		goto bl
	}
	b9 = aZ
bm:
	q = b9
b:
	ed = m.G1
	if ed == 0 {
		goto bn
	}
m:
	en = m.G1
	if en == 1 {
		e = c
		f = j
		g = aU
		h = E
		i = 0
		goto a
	}
	goto D
aY:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 20
	dI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	dK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k = dJ
	bW = dN
	bX = dK
	aV = dM
	aW = dL
	goto aZ
f:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = a5
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a3
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 20
	goto m
a0:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aa = dU
	goto a1
a2:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = bY
	ac = base.B2i32(bY&1074321408 == 0)
	goto a3
a4:
	bZ = dW
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3983(m, k)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		a1 = ab
		a2 = ac
		a3 = aV
		a4 = aW
		a5 = 0
		goto f
	}
	goto a7
a8:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o&8192 == 0 {
		q = o
		goto b
	}
	if o&1073745920 == 0 {
		q = o
		goto b
	}
	if k == 0 {
		q = o
		goto b
	}
	if k&3 != 0 {
		q = o
		goto b
	}
	if o&31 == 27 {
		q = o
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ad = o
	aX = 1
	ae = base.B2i32(uint32(o&532676608) < 12582912)
	af = d0
	goto a9
ba:
	if ae != 0 {
		aZ = ad
		a0 = aX
		goto bi
	}
	b1 = 127
	b2 = int32(uint32(ad)>>22) & b1
	ag = b2
	ah = base.B2i32(b2 != b1)
	goto bb
bc:
	b3 = d2
	goto bd
be:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aa == 1) != 0 {
		goto bo
	}
	b5 = ag
bp:
	aY = b5
	goto bf
bo:
	m.StepsLeft = b - 1
	d4 = Fn604(m, k)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	d5 = m.G1
	if d5 == b4 {
		a1 = ag
		a2 = ah
		a3 = ae
		a4 = af
		a5 = b4
		goto f
	}
	b5 = d4
	goto bp
bg:
	m.StepsLeft = b - 1
	d7 = Fn611(m, aY)
	a = m.M
	b = m.StepsLeft
	b6 = d7 + 12
	d8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = b6
	b8 = d8
	goto bh
bj:
	m.StepsLeft = b - 1
	Fn3975(m, k, af, 0, a0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		a1 = aZ
		a2 = a0
		a3 = ae
		a4 = af
		a5 = 2
		goto f
	}
	goto bk
bl:
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	b9 = ec
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(k))) = q & -3145729
	goto m
E:
	v = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ep = base.B2i32(v == 0)
	if v == 0 {
		cD = c
		br = ep
		bs = v
		bt = E
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v+8)))
	eq = base.B2i32(ai < 0)
	if ai < 0 {
		bu = c
		az = eq
		aA = v
		aB = ai
		goto an
	}
	I = 0
	aj = v
	ak = ai
	goto F
G:
	a7 = 1
	m.StepsLeft = b - 1
	es = Fn5888(m, ak, a7, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == a7 {
		e = c
		f = I
		g = aj
		h = ak
		i = a7
		goto a
	}
	r = es
	goto H
I:
	if r == -1 {
		cR = c
		cS = I
		aG = aj
		bv = r
		goto av
	}
	ca = base.B2i32(r&1 == 0)
	if r&1 == 0 {
		cz = c
		bn = I
		cA = ca
		cB = r
		goto W
	}
	cb = ca
	goto J
K:
	ew = base.B2i32(c == 0)
	if c == 0 {
		t = c
		z = ew
		A = J
		B = l
		goto d
	}
	cc = c & 3
	if cc != 0 {
		t = c
		z = cc
		A = J
		B = l
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	al = K & 31
	if al == 27 {
		t = c
		z = K
		A = al
		B = l
		goto d
	}
	if K&2048 != 0 {
		t = c
		z = K
		A = al
		B = l
		goto d
	}
	L = K
	N = base.B2i32(al != 5)
	goto L
M:
	if N != 0 {
		bl = L
		goto l
	}
	cd = base.B2i32(L&49152 == 0)
	if L&49152 == 0 {
		bl = cd
		goto l
	}
	a9 = cd
	goto N
O:
	O = 0
	ez = m.G1
	if ez == 2 {
		goto bq
	}
	n = c
	ce = O
	cf = O
	ba = O
	bb = O
br:
	eJ = m.G1
	if eJ == 2 {
		goto bs
	}
	am = O
bt:
	eQ = m.G1
	if eQ == 0 {
		goto bu
	}
	an = ce
	ao = cf
bv:
	eR = m.G1
	if ao != 0 {
		goto bw
	}
	ch = 1
bx:
	if ch == 0 {
		s = an
		goto c
	}
	eS = m.G1
	ci = 0
	if base.B2i32(eS == ci)|base.B2i32(am == ci) != 0 {
		goto by
	}
bz:
	eU = m.G1
	if eU == 0 {
		goto bA
	}
	ap = an
	bc = ao
	aq = ba
	ar = bb
bB:
	eW = m.G1
	if eW == 0 {
		goto bC
	}
	as = ap
	at = bc
bD:
	eX = m.G1
	if at != 0 {
		goto bE
	}
	cl = 1
bF:
	if cl != 0 {
		goto bG
	}
	bd = as
bH:
	e1 = m.G1
	if e1 == 0 {
		goto bI
	}
	cp = bd
	cq = at
bJ:
	be = cp
	bf = cq
bK:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(am == 2) != 0 {
		goto bL
	}
bM:
	e6 = m.G1
	if e6 == 0 {
		goto bN
	}
	cr = be
bO:
	s = cr
c:
	e8 = m.G1
	if e8 == 0 {
		goto bP
	}
n:
	fi = m.G1
	if fi == 1 {
		e = c
		f = a9
		g = N
		h = l
		i = 2
		goto a
	}
	goto P
bq:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 20
	eD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(P)))
	eF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = eE
	ce = eI
	cf = eF
	ba = eH
	bb = eG
	goto br
g:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bk
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bi
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 20
	goto n
bs:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	am = eP
	goto bt
bu:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	an = cg
	ao = base.B2i32(cg&1074321408 == 0)
	goto bv
bw:
	ch = eR
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3983(m, n)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bg = an
		bh = ao
		bi = ba
		bj = bb
		bk = 0
		goto g
	}
	goto bz
bA:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p&8192 == 0 {
		s = p
		goto c
	}
	if p&1073745920 == 0 {
		s = p
		goto c
	}
	if n == 0 {
		s = p
		goto c
	}
	if n&3 != 0 {
		s = p
		goto c
	}
	if p&31 == 27 {
		s = p
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ap = p
	bc = 1
	aq = base.B2i32(uint32(p&532676608) < 12582912)
	ar = eV
	goto bB
bC:
	if aq != 0 {
		be = ap
		bf = bc
		goto bK
	}
	cj = 127
	ck = int32(uint32(ap)>>22) & cj
	as = ck
	at = base.B2i32(ck != cj)
	goto bD
bE:
	cl = eX
	goto bF
bG:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(am == 1) != 0 {
		goto bQ
	}
	cn = as
bR:
	bd = cn
	goto bH
bQ:
	m.StepsLeft = b - 1
	eZ = Fn604(m, n)
	a = m.M
	b = m.StepsLeft
	cm = 1
	e0 = m.G1
	if e0 == cm {
		bg = as
		bh = at
		bi = aq
		bj = ar
		bk = cm
		goto g
	}
	cn = eZ
	goto bR
bI:
	m.StepsLeft = b - 1
	e2 = Fn611(m, bd)
	a = m.M
	b = m.StepsLeft
	co = e2 + 12
	e3 = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = co
	cq = e3
	goto bJ
bL:
	m.StepsLeft = b - 1
	Fn3975(m, n, ar, 0, bf)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		bg = be
		bh = bf
		bi = aq
		bj = ar
		bk = 2
		goto g
	}
	goto bM
bN:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	cr = e7
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(n))) = s & -3145729
	goto n
Q:
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fk = base.B2i32(w == 0)
	if w == 0 {
		cX = w
		bC = fk
		bD = N
		bE = l
		goto aE
	}
	au = *(*int32)(unsafe.Add(a, uint32(w+8)))
	cs = base.B2i32(au < 0)
	if au < 0 {
		bF = w
		aL = au
		aM = cs
		aN = l
		goto aK
	}
	av = w
	aw = au
	bm = cs
	goto R
S:
	ct = 1
	m.StepsLeft = b - 1
	fm = Fn5888(m, aw, ct, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == ct {
		e = av
		f = aw
		g = bm
		h = l
		i = 3
		goto a
	}
	x = fm
	goto T
U:
	cu = base.B2i32(x == -1)
	if x == -1 {
		bG = av
		db = x
		dc = cu
		dd = l
		goto aS
	}
	cv = 0 - x&1
	cw = cv
	cx = cv & 6
	cy = cu
	goto V
X:
	m.StepsLeft = b
	return bn
Z:
	fr = *(*int32)(unsafe.Add(a, _consts[33]))
	ax = fr
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1016(m, ax, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = ax
		f = bo
		g = bp
		h = bq
		i = 4
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn1119(m, y)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		e = R
		f = y
		g = S
		h = T
		i = 5
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fz = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = fz
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, ay, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = ay
		f = br
		g = bs
		h = bt
		i = 6
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aC = 0
	fE = m.G1
	if fE == 2 {
		goto bS
	}
	cE = aC
bT:
	fL = m.G1
	if fL == 2 {
		goto bU
	}
	cF = aC
bV:
	fS = m.G1
	if fS == 0 {
		goto bW
	}
	cL = aC
	aD = cE
	aE = aC
bX:
	fU = m.G1
	if fU == 0 {
		goto bY
	}
bZ:
	f0 = m.G1
	cO = 0
	if base.B2i32(f0 == cO)|base.B2i32(cF == cO) != 0 {
		goto b0
	}
h:
	gd = m.G1
	if gd == 1 {
		e = bu
		f = az
		g = aA
		h = aB
		i = 7
		goto a
	}
	goto ap
bS:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cE = fK
	goto bT
b1:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + cQ
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = aD
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + cQ
	goto h
bU:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cF = fR
	goto bV
bW:
	cG = *(*int32)(unsafe.Add(a, _consts[2]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+28)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+72)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ&8192 != 0 {
		goto b2
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cI+8)))
	cK = fT
b3:
	cL = cK
	aD = cH
	aE = cG
	goto bX
b2:
	cK = int32(uint32(cJ)>>15) & 127
	goto b3
bY:
	if cL == 0 {
		goto b4
	}
	cM = aD + 52
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	fY = fX & 191
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(fY)
	cN = aE + 16
	fZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = fZ | 2
b5:
	goto bZ
b4:
	fV = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	fW = *(*int32)(unsafe.Add(a, uint32(aE+20)))
	if fV&(fW^-1) != 0 {
		goto b5
	}
	goto h
b0:
	cP = 1
	m.StepsLeft = b - 1
	f1 = Fn4380(m, aD, cP)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cP {
		goto b1
	}
	goto h
aq:
	gf = *(*int32)(unsafe.Add(a, _consts[33]))
	aF = gf
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1016(m, aF, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		e = aF
		f = az
		g = aA
		h = aB
		i = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gk = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	gl = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = gl
	aI = gk
	goto ax
ay:
	gn = m.G1
	if gn == 2 {
		goto b6
	}
	aJ = 16814270
	bx = aH
	by = aI
b7:
	gw = m.G1
	if gw == 2 {
		goto b8
	}
	bz = 0
b9:
	gD = m.G1
	cT = 0
	if base.B2i32(gD == cT)|base.B2i32(bz == cT) != 0 {
		goto ca
	}
	bA = aJ
cb:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bz == 1) != 0 {
		goto cc
	}
cd:
	gI = m.G1
	if gI == 0 {
		goto ce
	}
cf:
	gS = m.G1
	if gS == 1 {
		e = aH
		f = aI
		g = aG
		h = bv
		i = 9
		goto a
	}
	goto az
b6:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 12
	gs = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(bw)))
	gu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aJ = gt
	bx = gu
	by = gv
	goto b7
o:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cW
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cV
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = by
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 12
	goto cf
b8:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	bz = gC
	goto b9
ca:
	m.StepsLeft = b - 1
	gE = Fn1115(m, aJ, bx, by)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cV = aJ
		cW = 0
		goto o
	}
	bA = gE
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn1138(m, bA)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gH = m.G1
	if gH == cU {
		cV = bA
		cW = cU
		goto o
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn1119(m, t)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = t
		f = z
		g = A
		h = B
		i = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	gY = *(*int32)(unsafe.Add(a, _consts[33]))
	aK = gY
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1016(m, aK, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		e = aK
		f = bC
		g = bD
		h = bE
		i = 11
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	aO = 0
	g3 = m.G1
	if g3 == 2 {
		goto cg
	}
	cY = aO
ch:
	ha = m.G1
	if ha == 2 {
		goto ci
	}
	cZ = aO
cj:
	hh = m.G1
	if hh == 0 {
		goto ck
	}
	c5 = aO
	aP = cY
	aQ = aO
cl:
	hj = m.G1
	if hj == 0 {
		goto cm
	}
cn:
	hp = m.G1
	c8 = 0
	if base.B2i32(hp == c8)|base.B2i32(cZ == c8) != 0 {
		goto co
	}
i:
	hC = m.G1
	if hC == 1 {
		e = bF
		f = aL
		g = aM
		h = aN
		i = 12
		goto a
	}
	goto aM
cg:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cY = g9
	goto ch
cp:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + da
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = aP
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + da
	goto i
ci:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cZ = hg
	goto cj
ck:
	c0 = *(*int32)(unsafe.Add(a, _consts[2]))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+28)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+72)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3&8192 != 0 {
		goto cq
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	c4 = hi
cr:
	c5 = c4
	aP = c1
	aQ = c0
	goto cl
cq:
	c4 = int32(uint32(c3)>>15) & 127
	goto cr
cm:
	if c5 == 0 {
		goto cs
	}
	c6 = aP + 52
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	hn = hm & 191
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(hn)
	c7 = aQ + 16
	ho = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ho | 2
ct:
	goto cn
cs:
	hk = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	hl = *(*int32)(unsafe.Add(a, uint32(aQ+20)))
	if hk&(hl^-1) != 0 {
		goto ct
	}
	goto i
co:
	c9 = 1
	m.StepsLeft = b - 1
	hq = Fn4380(m, aP, c9)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == c9 {
		goto cp
	}
	goto i
aN:
	hE = *(*int32)(unsafe.Add(a, _consts[33]))
	aR = hE
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1016(m, aR, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		e = aR
		f = aL
		g = aM
		h = aN
		i = 13
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	hJ = *(*int32)(unsafe.Add(a, _consts[12]))
	hK = *(*int32)(unsafe.Add(a, uint32(bG+24)))
	bH = hK
	bI = hJ
	goto aU
aV:
	hM = m.G1
	if hM == 2 {
		goto cu
	}
	aS = 16814270
	bK = bI
	bL = bH
cv:
	hU = m.G1
	if hU == 2 {
		goto cw
	}
	bM = 0
cx:
	h1 = m.G1
	de = 0
	if base.B2i32(h1 == de)|base.B2i32(bM == de) != 0 {
		goto cy
	}
	bN = aS
cz:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(bM == 1) != 0 {
		goto cA
	}
cB:
	h6 = m.G1
	if h6 == 0 {
		goto cC
	}
cD:
	ih = m.G1
	if ih == 1 {
		e = bH
		f = bI
		g = dc
		h = dd
		i = 14
		goto a
	}
	goto aW
cu:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 12
	hQ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hS = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aS = hR
	bK = hS
	bL = hT
	goto cv
p:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = dh
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dg
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bL
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 12
	goto cD
cw:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bM = h0
	goto cx
cy:
	m.StepsLeft = b - 1
	h2 = Fn1115(m, aS, bK, bL)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		dg = aS
		dh = 0
		goto p
	}
	bN = h2
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn1138(m, bN)
	a = m.M
	b = m.StepsLeft
	df = 1
	h5 = m.G1
	if h5 == df {
		dg = bN
		dh = df
		goto p
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, c6, c7, c8, c9, da, E, db, dc, dd, de, df, w, A, d, bH int32
	var aR, dg, dh, di, dj, dk, dl, dm, e, dn, ac, do, dp, t, ad, dq int32
	var bI, bJ, q, bK, dr, ds, bL, dt, bM, bN, bO, aS, ae, aT, aU, du int32
	var bP, dv, dw, bQ, F, v, c, dx, af, dy, bR, dz, bS, dA, bT, dB int32
	var dC, bU, S, G, dD, bV, T, H, r, dE, bW, aV, dF, U, dG, dH int32
	var dI, dJ, dK, V, dL, dM, dN, dO, dP, p, bX, bY, aW, aX, dQ, dR int32
	var dS, dT, dU, dV, dW, ag, dX, bZ, ah, ai, dY, b0, dZ, b1, d0, d1 int32
	var u, d2, aj, aY, ak, al, d3, b2, b3, am, an, d4, b4, d5, d6, b5 int32
	var d7, b6, aZ, d8, d9, b7, ea, b8, b9, a0, a1, eb, ec, ed, ee, ca int32
	var B, ef, a2, a3, a4, a5, a6, eg, eh, ei, ej, ek, el, W, em, en int32
	var eo, ep, a7, eq, s, er, cb, es, ao, cc, cd, ce, a8, cf, ap, I int32
	var x, et, cg, ch, a9, eu, X, ev, ew, ex, ey, ez, Y, eA, eB, eC int32
	var eD, eE, aq, Z, ci, cj, ck, eF, eG, eH, eI, eJ, eK, eL, ba, eM int32
	var eN, cl, eO, eP, y, bb, eQ, eR, eS, ar, bc, eT, cm, cn, eU, eV int32
	var bd, eW, eX, eY, be, bf, bg, eZ, bh, e0, e1, e2, co, cp, cq, cr int32
	var e3, e4, e5, e6, e7, e8, aa, e9, fa, fb, fc, bi, fd, fe, as, ff int32
	var fg, fh, cs, ct, cu, bj, fi, bk, fj, fk, fl, fm, fn, bl, fo, fp int32
	var cv, cw, fq, fr, fs, ft, fu, fv, fw, bm, fx, cx, fy, fz, at, bn int32
	var fA, cy, fB, fC, g, fD, fE, fF, cz, fG, fH, cA, cB, cC, fI, cD int32
	var fJ, cE, cF, fK, fL, fM, fN, fO, fP, bo, fQ, fR, fS, bp, fT, bq int32
	var fU, ab, au, av, aw, ax, fV, cG, fW, fX, J, K, C, L, N, fY int32
	var fZ, f0, cH, br, bs, bt, bu, f1, f2, ay, f3, f4, f5, bv, az, aA int32
	var aB, aC, f6, aD, f7, f8, f9, ga, gb, gc, gd, cI, ge, gf, gg, gh int32
	var gi, gj, gk, cJ, gl, cK, cL, cM, cN, gm, cO, cP, aE, aF, gn, gp int32
	var gq, cQ, gr, gs, cR, gt, gu, cS, cT, gv, gw, gx, gy, gz, gA, gB int32
	var cU, gC, gD, gE, gF, gG, gH, gI, gJ, aG, gK, gL, gM, bw, aH, aI int32
	var aJ, aK, gN, gO, aL, gP, gQ, gR, cV, cW, bx, cX, cY, gS, gT, gU int32
	var by, bz, gV, gW, gX, gY, gZ, g0, bA, g1, g2, g3, aM, bB, bC, g4 int32
	var g5, g6, g7, g8, g9, ha, bD, hb, cZ, hc, hd, bE, he, c0, hf, hg int32
	var c1, c2, hh, hi, hj, hk, hl, hm, bF, hn, ho, hp, hq, hr, h, i int32
	var j, k, l, n, hs, ht, hu, hv, hw, hx, O, hy, hz, hA int32
	var hB, P, hC, c3, f, hD, z, hE, D, c4, Q, aN, R, bG, aO, aP int64
	var c5, o int64
	_, _ = e0, gv
	aQ = 0
	c6 = m.G1
	if c6 == 2 {
		goto r
	}
	w = l0
	A = l1
	d = l2
	bH = aQ
	aR = aQ
	P = 0
s:
	dg = m.G1
	if dg == 2 {
		goto t
	}
	e = aQ
u:
	dn = m.G1
	if dn != 0 {
		goto v
	}
	ac = base.B2i32(w <= 0)
w:
	do = m.G1
	if do == 0 {
		goto x
	}
	t = ac
	ad = aR
y:
	dq = m.G1
	if dq == 0 {
		goto z
	}
	ae = w
	aT = A
	aU = ad
A:
	du = m.G1
	bP = 0
	if base.B2i32(du == bP)|base.B2i32(e == bP) != 0 {
		goto B
	}
	bQ = aU
C:
	F = ae
	v = aT
	c = bQ
c:
	dx = m.G1
	if dx != 0 {
		goto D
	}
	af = base.B2i32(t&1 == 0)
E:
	dy = m.G1
	if af|dy == 0 {
		goto F
	}
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	c3 = P
H:
	bT = af
	f = c3
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	T = bT
	H = v
	r = t
K:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	aV = T
M:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	a7 = aV
h:
	eq = m.G1
	if eq == 0 {
		goto P
	}
	ap = a7
	I = H
	x = d
Q:
	et = m.G1
	if et == 0 {
		goto R
	}
	a9 = ap
S:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
U:
	bi = a9
i:
	fd = m.G1
	if fd == 0 {
		goto V
	}
	as = bi
W:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	z = f
Y:
	fh = m.G1
	if fh == 0 {
		goto Z
	}
	bj = as
aa:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bq = bj
ac:
	fU = m.G1
	if fU == 0 {
		goto ad
	}
	ab = bq
	au = I
	av = x
	aw = r
	ax = c
	aN = z
j:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
af:
	fX = m.G1
	if fX == 0 {
		goto ag
	}
	J = ab
	K = au
	C = av
	L = aw
	N = ax
	R = aN
d:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
ai:
	f0 = m.G1
	if f0 == 0 {
		goto aj
	}
	cH = J
	br = K
	bs = C
	bt = L
	bu = N
	bG = R
ak:
	f1 = m.G1
	if f1 == 0 {
		goto al
	}
	ay = cH
am:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	f5 = m.G1
	if f5 == 0 {
		goto ap
	}
	bv = ay
	az = br
	aA = bs
	aB = bt
	aC = bu
	aO = bG
aq:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
as:
	gI = m.G1
	if gI == 0 {
		goto at
	}
	aG = bv
au:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
aw:
	gM = m.G1
	if gM == 0 {
		goto ax
	}
	bw = aG
	aH = az
	aI = aA
	aJ = aB
	aK = aC
	aP = aO
k:
	gN = m.G1
	if gN == 0 {
		goto ay
	}
	aL = bw
az:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	gR = m.G1
	if gR == 0 {
		goto aC
	}
	cV = aL
	cW = aH
	bx = aI
	cX = aJ
	cY = aK
	c5 = aP
aD:
	gS = m.G1
	if gS == 0 {
		goto aE
	}
	by = cV
	bz = cW
aF:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(e == 12) != 0 {
		goto aG
	}
aH:
	hr = m.G1
	if hr == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 28
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	hB = *(*int64)(unsafe.Add(a, uint32(E)+20))
	df = *(*int32)(unsafe.Add(a, uint32(E)+4))
	w = db
	A = df
	d = dc
	bH = de
	aR = dd
	P = hB
	goto s
a:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = n
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(O)+20)) = o
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 28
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
	e = dm
	goto u
v:
	ac = bH
	goto w
x:
	if ac != 0 {
		ab = w
		au = A
		av = d
		aw = ac
		ax = aR
		aN = P
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	t = dp
	ad = base.B2i32(w != 1)
	goto y
z:
	bI = 0
	if ad == bI {
		F = w
		v = A
		c = bI
		goto c
	}
	if w != 2 {
		ab = w
		au = A
		av = d
		aw = t
		ax = ad
		aN = P
		goto j
	}
	bJ = 0
	q = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bK = *(*int32)(unsafe.Add(a, _consts[34]))
	dr = base.B2i32(q == bK)
	if q == bK {
		F = q
		v = dr
		c = bJ
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, _consts[35]))
	bL = base.B2i32(ds != q)
	if bL == 0 {
		F = q
		v = bL
		c = 1
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, _consts[36]))
	bM = base.B2i32(dt != q)
	if bM == 0 {
		F = q
		v = bM
		c = 2
		goto c
	}
	bN = 1
	bO = 0
	aS = base.B2i32(q&bN == bO)
	if aS == bO {
		F = q
		v = aS
		c = q >> (uint(bN) % 32)
		goto c
	}
	ae = q
	aT = aS
	aU = bJ
	goto A
B:
	m.StepsLeft = b - 1
	dv = Fn2657(m, ae)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		h = ae
		i = aT
		j = d
		k = t
		l = aU
		o = P
		n = 0
		goto a
	}
	bQ = dv
	goto C
D:
	af = F
	goto E
F:
	bR = t >> 1
	bT = bR
	f = base.I64_extend_i32_s(bR)
	goto I
G:
	m.StepsLeft = b - 1
	hC = Fn2681(m, t)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dA = m.G1
	if dA == bS {
		h = af
		i = v
		j = d
		k = t
		l = c
		o = P
		n = bS
		goto a
	}
	c3 = hC
	goto H
J:
	dC = base.B2i32(d == 0)
	if d == 0 {
		J = dC
		K = v
		C = d
		L = t
		N = c
		R = f
		goto d
	}
	bU = d & 3
	if bU != 0 {
		J = bU
		K = v
		C = d
		L = t
		N = c
		R = f
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	G = S & 31
	dD = base.B2i32(G == 27)
	if G == 27 {
		J = S
		K = dD
		C = d
		L = G
		N = c
		R = f
		goto d
	}
	bV = S & 2048
	if bV != 0 {
		J = S
		K = bV
		C = d
		L = G
		N = c
		R = f
		goto d
	}
	T = S
	H = base.B2i32(G != 5)
	r = G
	goto K
L:
	if H != 0 {
		a7 = T
		goto h
	}
	bW = base.B2i32(T&49152 == 0)
	if T&49152 == 0 {
		a7 = bW
		goto h
	}
	aV = bW
	goto M
N:
	U = 0
	dG = m.G1
	if dG == 2 {
		goto aJ
	}
	p = d
	bX = U
	bY = U
	aW = U
	aX = U
aK:
	dQ = m.G1
	if dQ == 2 {
		goto aL
	}
	ag = U
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
	ah = bX
	ai = bY
aO:
	dY = m.G1
	if ai != 0 {
		goto aP
	}
	b0 = 1
aQ:
	if b0 == 0 {
		B = ah
		goto b
	}
	dZ = m.G1
	b1 = 0
	if base.B2i32(dZ == b1)|base.B2i32(ag == b1) != 0 {
		goto aR
	}
aS:
	d1 = m.G1
	if d1 == 0 {
		goto aT
	}
	aj = ah
	aY = ai
	ak = aW
	al = aX
aU:
	d3 = m.G1
	if d3 == 0 {
		goto aV
	}
	am = aj
	an = aY
aW:
	d4 = m.G1
	if an != 0 {
		goto aX
	}
	b4 = 1
aY:
	if b4 != 0 {
		goto aZ
	}
	aZ = am
a0:
	d8 = m.G1
	if d8 == 0 {
		goto a1
	}
	b8 = aZ
	b9 = an
a2:
	a0 = b8
	a1 = b9
a3:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(ag == 2) != 0 {
		goto a4
	}
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	ca = a0
a7:
	B = ca
b:
	ef = m.G1
	if ef == 0 {
		goto a8
	}
l:
	ep = m.G1
	if ep == 1 {
		h = aV
		i = H
		j = d
		k = r
		l = c
		o = f
		n = 2
		goto a
	}
	goto O
aJ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(V)))
	dM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(V)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = dL
	bX = dP
	bY = dM
	aW = dO
	aX = dN
	goto aK
e:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a6
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(W))) = p
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a4
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	goto l
aL:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	ag = dW
	goto aM
aN:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = bZ
	ai = base.B2i32(bZ&1074321408 == 0)
	goto aO
aP:
	b0 = dY
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3983(m, p)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a2 = ah
		a3 = ai
		a4 = aW
		a5 = aX
		a6 = 0
		goto e
	}
	goto aS
aT:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u&8192 == 0 {
		B = u
		goto b
	}
	if u&1073745920 == 0 {
		B = u
		goto b
	}
	if p == 0 {
		B = u
		goto b
	}
	if p&3 != 0 {
		B = u
		goto b
	}
	if u&31 == 27 {
		B = u
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	aj = u
	aY = 1
	ak = base.B2i32(uint32(u&532676608) < 12582912)
	al = d2
	goto aU
aV:
	if ak != 0 {
		a0 = aj
		a1 = aY
		goto a3
	}
	b2 = 127
	b3 = int32(uint32(aj)>>22) & b2
	am = b3
	an = base.B2i32(b3 != b2)
	goto aW
aX:
	b4 = d4
	goto aY
aZ:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(ag == 1) != 0 {
		goto a9
	}
	b6 = am
ba:
	aZ = b6
	goto a0
a9:
	m.StepsLeft = b - 1
	d6 = Fn604(m, p)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d7 = m.G1
	if d7 == b5 {
		a2 = am
		a3 = an
		a4 = ak
		a5 = al
		a6 = b5
		goto e
	}
	b6 = d6
	goto ba
a1:
	m.StepsLeft = b - 1
	d9 = Fn611(m, aZ)
	a = m.M
	b = m.StepsLeft
	b7 = d9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = b7
	b9 = ea
	goto a2
a4:
	m.StepsLeft = b - 1
	Fn3975(m, p, al, 0, a1)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		a2 = a0
		a3 = a1
		a4 = ak
		a5 = al
		a6 = 2
		goto e
	}
	goto a5
a6:
	ee = *(*int32)(unsafe.Add(a, uint32(p)))
	ca = ee
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(p))) = B & -3145729
	goto l
P:
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	er = base.B2i32(s == 0)
	if s == 0 {
		cH = er
		br = H
		bs = s
		bt = r
		bu = c
		bG = f
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s+8)))
	es = base.B2i32(cb < 0)
	if cb < 0 {
		bv = es
		az = H
		aA = s
		aB = r
		aC = c
		aO = f
		goto aq
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cc = 0
	cd = base.B2i32(ao&1 == cc)
	if cd == cc {
		goto bb
	}
	cf = cd
bc:
	ap = base.B2i32(ao&2 == 0)
	I = cf
	x = s
	goto Q
bb:
	ce = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if ce != 0 {
		bw = ao
		aH = ce
		aI = s
		aJ = r
		aK = c
		aP = f
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s+96)))
	if a8 != 0 {
		bw = ao
		aH = a8
		aI = s
		aJ = r
		aK = c
		aP = f
		goto k
	}
	cf = a8
	goto bc
R:
	if ap != 0 {
		bi = ap
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x+40)))
	ch = base.B2i32(cg == 0)
	if cg == 0 {
		bi = ch
		goto i
	}
	a9 = ch
	goto S
T:
	X = 0
	ev = m.G1
	if ev == 2 {
		goto bd
	}
	aq = 16872950
	Z = X
	ci = X
	cj = X
	ck = X
be:
	eF = m.G1
	if eF == 2 {
		goto bf
	}
	ba = X
bg:
	eM = m.G1
	if eM == 0 {
		goto bh
	}
	y = ci
	bb = cj
bi:
	eQ = m.G1
	if eQ == 0 {
		goto bj
	}
	ar = bb
	bc = ck
bk:
	eT = m.G1
	cm = 0
	if base.B2i32(eT == cm)|base.B2i32(ba == cm) != 0 {
		goto bl
	}
	bd = Z
bm:
	eW = m.G1
	if eW == 0 {
		goto bn
	}
	be = aq
	bf = bd
	bg = ar
bo:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(ba == 1) != 0 {
		goto bp
	}
m:
	e2 = m.G1
	if e2 == 0 {
		goto bq
	}
n:
	fc = m.G1
	if fc == 1 {
		h = a9
		i = I
		j = x
		k = r
		l = c
		o = f
		n = 3
		goto a
	}
	goto U
bd:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 20
	ez = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	eB = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aq = eA
	Z = eE
	ci = eB
	cj = eC
	ck = eD
	goto be
o:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = cr
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bc
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	goto n
bf:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ba = eL
	goto bg
bh:
	eN = m.G0
	cl = eN - 16
	m.G0 = cl
	m.StepsLeft = b - 1
	eO = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	y = cl
	bb = base.B2i32(eP == 2)
	goto bi
bj:
	if bb != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Z
	m.StepsLeft = b - 1
	eR = Fn5106(m, y+8)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ar = eR
	bc = eS
	goto bk
bl:
	cn = 0
	m.StepsLeft = b - 1
	eU = Fn1023(m, cn, ar, bc, aq, Z)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		co = aq
		cp = Z
		cq = ar
		cr = cn
		goto o
	}
	bd = eU
	goto bm
bn:
	eX = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bd
	eY = *(*int32)(unsafe.Add(a, _consts[5]))
	be = eX
	bf = eY
	bg = y + 12
	goto bo
bp:
	bh = 1
	m.StepsLeft = b - 1
	e0 = Fn5004(m, be, bf, bh, bg)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == bh {
		co = be
		cp = bf
		cq = bg
		cr = bh
		goto o
	}
	goto m
bq:
	m.G0 = y + 16
	goto n
V:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(x+8)))
	as = fe
	goto W
X:
	m.StepsLeft = b - 1
	hD = Fn5899(m, as, f, c)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		h = as
		i = I
		j = x
		k = r
		l = c
		o = f
		n = 4
		goto a
	}
	z = hD
	goto Y
Z:
	if z < 0 {
		goto br
	}
bs:
	ct = base.B2i32(2147483647 < uint64(z+1073741824))
	if ct == 0 {
		goto bt
	}
	bj = ct
	goto aa
br:
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	if cs != 0 {
		cV = cs
		cW = I
		bx = x
		cX = r
		cY = c
		c5 = z
		goto aD
	}
	goto bs
bt:
	cu = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(z)<<(uint(cu)%32) | cu
ab:
	bk = 0
	fj = m.G1
	if fj == 2 {
		goto bu
	}
	D = z
	cv = bk
	cw = bk
bv:
	fq = m.G1
	if fq == 2 {
		goto bw
	}
	bm = bk
bx:
	fx = m.G1
	if fx == 0 {
		goto by
	}
	at = cv
	bn = cw
bz:
	fA = m.G1
	cy = 0
	if base.B2i32(fA == cy)|base.B2i32(bm == cy) != 0 {
		goto bA
	}
	g = at
bB:
	fD = m.G1
	if fD == 0 {
		goto bC
	}
bD:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(bm == 1) != 0 {
		goto bE
	}
bF:
	fH = m.G1
	if fH == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fT = m.G1
	if fT == 1 {
		h = bj
		i = I
		j = x
		k = r
		l = c
		o = z
		n = 5
		goto a
	}
	bq = bp
	goto ac
bu:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 16
	fn = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fn)))
	hE = *(*int64)(unsafe.Add(a, uint32(bl)))
	fo = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	D = hE
	cv = fp
	cw = fo
	goto bv
p:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = cF
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = D
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bn
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	bp = 0
	goto f
bw:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bm = fw
	goto bx
by:
	if !(uint64(D+1073741824) <= 2147483647) {
		fy = *(*int32)(unsafe.Add(a, _consts[3]))
		fz = *(*int32)(unsafe.Add(a, _consts[2]))
		at = fz
		bn = fy
		goto bz
	}
	cx = 1
	bp = base.I32_wrap_i64(D)<<(uint(cx)%32) | cx
	goto f
bA:
	m.StepsLeft = b - 1
	fB = Fn1440(m, at, bn, 10, 20)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		cE = at
		cF = 0
		goto p
	}
	g = fB
	goto bB
bC:
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fE&-253953 | 90112
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4765(m, g)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fG = m.G1
	if fG == cz {
		cE = g
		cF = cz
		goto p
	}
	goto bF
bG:
	c4 = D >> 63
	Q = c4 ^ D - c4
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA&16384 != 0 {
		goto bH
	}
	fI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int64)(unsafe.Add(a, uint32(fI))) = Q
	if 4294967296 <= uint64(Q) {
		goto bI
	}
	cD = base.B2i32(base.I32_wrap_i64(Q) != 0)
bJ:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = cD
bK:
	if D < 0 {
		goto bL
	}
bM:
	bp = g
	goto f
bH:
	*(*int64)(unsafe.Add(a, uint32(g+8))) = Q
	if base.I32_wrap_i64(Q) != 0 {
		goto bN
	}
	cB = 0
bO:
	if 4294967296 <= uint64(Q) {
		goto bP
	}
	cC = cB
bQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = cA&-229377 | cC
	goto bK
bN:
	cB = 32768
	goto bO
bP:
	cC = 65536
	goto bQ
bI:
	cD = 2
	goto bJ
bL:
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fJ & -8193
	goto bM
ad:
	m.StepsLeft = b
	return bq
ae:
	cG = 1
	m.StepsLeft = b - 1
	Fn4903(m, ab, cG, 2)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == cG {
		h = ab
		i = au
		j = av
		k = aw
		l = ax
		o = aN
		n = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn1119(m, C)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		h = J
		i = K
		j = C
		k = L
		l = N
		o = R
		n = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	f2 = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = f2
	goto am
an:
	m.StepsLeft = b - 1
	Fn1016(m, ay, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		h = ay
		i = br
		j = bs
		k = bt
		l = bu
		o = bG
		n = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aD = 0
	f7 = m.G1
	if f7 == 2 {
		goto bR
	}
	cI = aD
bS:
	ge = m.G1
	if ge == 2 {
		goto bT
	}
	cJ = aD
bU:
	gl = m.G1
	if gl == 0 {
		goto bV
	}
	cP = aD
	aE = cI
	aF = aD
bW:
	gn = m.G1
	if gn == 0 {
		goto bX
	}
bY:
	gu = m.G1
	cS = 0
	if base.B2i32(gu == cS)|base.B2i32(cJ == cS) != 0 {
		goto bZ
	}
g:
	gH = m.G1
	if gH == 1 {
		h = bv
		i = az
		j = aA
		k = aB
		l = aC
		o = aO
		n = 9
		goto a
	}
	goto as
bR:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cI = gd
	goto bS
b0:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cU = 4
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + cU
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = aE
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + cU
	goto g
bT:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cJ = gk
	goto bU
bV:
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+72)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN&8192 != 0 {
		goto b1
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	cO = gm
b2:
	cP = cO
	aE = cL
	aF = cK
	goto bW
b1:
	cO = int32(uint32(cN)>>15) & 127
	goto b2
bX:
	if cP == 0 {
		goto b3
	}
	cQ = aE + 52
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	gs = gr & 191
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(gs)
	cR = aF + 16
	gt = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = gt | 2
b4:
	goto bY
b3:
	gp = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	gq = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	if gp&(gq^-1) != 0 {
		goto b4
	}
	goto g
bZ:
	cT = 1
	m.StepsLeft = b - 1
	gv = Fn4380(m, aE, cT)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == cT {
		goto b0
	}
	goto g
at:
	gJ = *(*int32)(unsafe.Add(a, _consts[33]))
	aG = gJ
	goto au
av:
	m.StepsLeft = b - 1
	Fn1016(m, aG, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		h = aG
		i = az
		j = aA
		k = aB
		l = aC
		o = aO
		n = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	gO = *(*int32)(unsafe.Add(a, _consts[33]))
	aL = gO
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1016(m, aL, 16872950, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		h = aL
		i = aH
		j = aI
		k = aJ
		l = aK
		o = aP
		n = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	gT = *(*int32)(unsafe.Add(a, uint32(bx+24)))
	gU = *(*int32)(unsafe.Add(a, _consts[12]))
	by = gU
	bz = gT
	goto aF
aG:
	gW = m.G1
	if gW == 2 {
		goto b5
	}
	aM = 16826177
	bB = by
	bC = bz
b6:
	g4 = m.G1
	if g4 == 2 {
		goto b7
	}
	bD = 0
b8:
	hb = m.G1
	cZ = 0
	if base.B2i32(hb == cZ)|base.B2i32(bD == cZ) != 0 {
		goto b9
	}
	bE = aM
ca:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(bD == 1) != 0 {
		goto cb
	}
cc:
	hg = m.G1
	if hg == 0 {
		goto cd
	}
ce:
	hq = m.G1
	if hq == 1 {
		h = by
		i = bz
		j = bx
		k = cX
		l = cY
		o = c5
		n = 12
		goto a
	}
	goto aH
b5:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 12
	g0 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aM = g1
	bB = g2
	bC = g3
	goto b6
q:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = c2
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c1
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 12
	goto ce
b7:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	bD = ha
	goto b8
b9:
	m.StepsLeft = b - 1
	hc = Fn1115(m, aM, bB, bC)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		c1 = aM
		c2 = 0
		goto q
	}
	bE = hc
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1138(m, bE)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	hf = m.G1
	if hf == c0 {
		c1 = bE
		c2 = c0
		goto q
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, dr, ds, dt, du, dv, A, dw, dx, dy, dz, dA, dB, dC, B, J int32
	var c, b2, b3, a0, b4, dD, dE, dF, dG, dH, dI, dJ, h, dK, dL, b5 int32
	var aj, ak, C, dM, dN, a1, R, b6, b7, S, al, d, a2, T, dO, dP int32
	var b8, dQ, dR, b9, e, dS, a3, dT, a4, am, ca, a5, U, a6, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, an, d2, d3, d4, d5, d6, d7, d8, d9, cb int32
	var ea, eb, cc, ec, ed, ee, ef, eg, eh, cd, ei, ej, ek, el, em, ce int32
	var cf, en, i, eo, ep, V, cg, eq, er, es, a7, et, ch, eu, ao, ev int32
	var ew, ci, x, a8, a9, ex, W, ey, ez, eA, eB, eC, X, eD, eE, eF int32
	var eG, eH, r, cj, ck, ba, bb, eI, eJ, eK, eL, eM, eN, eO, ap, eP int32
	var cl, aq, ar, eQ, cm, eR, cn, eS, eT, t, eU, as, bc, at, au, eV int32
	var co, cp, av, aw, eW, cq, eX, eY, cr, eZ, cs, bd, e0, e1, ct, e2 int32
	var cu, cv, be, bf, e3, e4, e5, e6, cw, D, e7, bg, bh, bi, bj, bk int32
	var e8, e9, fa, fb, fc, fd, Y, fe, ff, fg, fh, fi, cx, y, bl, fj int32
	var Z, fk, fl, fm, fn, cy, fo, fp, cz, ax, cA, cB, cC, bm, bn, ay int32
	var fq, cD, fr, fs, bo, cE, ft, cF, cG, f, E, g, F, fu, aa, az int32
	var ab, z, fv, cH, bp, fw, ac, fx, fy, fz, fA, fB, ad, fC, fD, fE int32
	var fF, fG, s, cI, cJ, bq, br, fH, fI, fJ, fK, fL, fM, fN, aA, fO int32
	var cK, aB, aC, fP, cL, fQ, cM, fR, fS, u, fT, aD, bs, aE, aF, fU int32
	var cN, cO, aG, aH, fV, cP, fW, fX, cQ, fY, cR, bt, fZ, f0, cS, f1 int32
	var cT, cU, bu, bv, f2, f3, f4, f5, cV, G, f6, bw, bx, by, bz, bA int32
	var f7, f8, f9, ga, gb, gc, ae, gd, ge, gf, gg, aI, gh, af, aJ, aK int32
	var ag, ah, gi, gj, gk, aL, gl, gm, gn, gp, gq, gr, bB, gs, gt, gu int32
	var v, w, bC, gv, gw, gx, gy, gz, gA, gB, aM, cW, gC, cX, gD, gE int32
	var cY, bD, cZ, gF, c0, gG, bE, c1, c2, gH, aN, c3, c4, bF, bG, gI int32
	var c5, gJ, gK, bH, gL, c6, c7, aO, gM, gN, gO, aP, aQ, gP, c8, gQ int32
	var gR, c9, da, db, gS, gT, bI, gU, gV, gW, bJ, bK, bL, bM, gX, gY int32
	var gZ, g0, g1, g2, bN, g3, g4, g5, bO, g6, bP, g7, ai, aR, aS, aT int32
	var aU, aV, g8, dc, g9, ha, K, L, H, N, O, P, hb, hc, hd, dd int32
	var bQ, bR, bS, bT, bU, he, hf, aW, hg, hh, hi, bV, bW, bX, bY, bZ int32
	var b0, hj, aX, hk, hl, hm, hn, ho, hp, hq, de, hr, hs, ht, hu, hv int32
	var hw, hx, df, hy, dg, dh, di, dj, hz, dk, dl, aY, aZ, hA, hB, hC int32
	var dm, hD, hE, dn, hF, hG, do, dp, hH, hI, hJ, hK, hL, hM, hN, dq int32
	var hO, hP, hQ, hR, hS, hT, hU, hV, b1, hW, hX, hY, j, k, l, n int32
	var o, p, q, hZ, h0, h1, h2, h3, h4, I, h5, h6, h7 int32
	_, _ = fl, hH
	Q = 0
	dr = m.G1
	if dr == 2 {
		goto r
	}
	B = l0
	J = l1
	c = l2
	b2 = Q
	b3 = Q
	a0 = Q
	b4 = Q
s:
	dD = m.G1
	if dD == 2 {
		goto t
	}
	h = Q
u:
	dK = m.G1
	if dK == 0 {
		goto v
	}
	aj = b2
	ak = b3
	C = b4
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	S = B
	al = J
	d = aj
	a2 = ak
	T = a0
y:
	dO = m.G1
	if dO|al == 0 {
		e = S >> 1
		goto z
	}
	dP = m.G1
	b8 = 0
	if base.B2i32(dP == b8)|base.B2i32(h == b8) != 0 {
		goto A
	}
	b9 = al
B:
	e = b9
z:
	dS = m.G1
	if dS != 0 {
		goto C
	}
	a3 = d & -3
D:
	dT = m.G1
	if dT == 0 {
		goto E
	}
	a5 = a3
	U = a2
	a6 = T
F:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	i = a5
H:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto I
	}
	V = base.B2i32(i != 2)
J:
	if V != 0 {
		goto K
	}
	cg = 1
L:
	if cg != 0 {
		goto M
	}
	ch = U
N:
	eu = m.G1
	if eu == 0 {
		goto O
	}
	x = d
	a8 = ch
	a9 = V
P:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
R:
	fi = m.G1
	if fi == 0 {
		goto S
	}
	y = a8
	bl = a9
T:
	fj = m.G1
	if fj == 0 {
		goto U
	}
	Z = bl
V:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	fn = m.G1
	if fn == 0 {
		goto Y
	}
	cB = x
	cC = y
Z:
	bm = cB
	bn = cC
	ay = Z
l:
	fq = m.G1
	if fq == 0 {
		goto aa
	}
	cF = bm
	cG = bn
ab:
	f = i
	E = cF
	g = cG
	F = ay
d:
	fu = m.G1
	if fu == 0 {
		goto ac
	}
	ab = E
	z = F
ad:
	fv = m.G1
	if fv == 0 {
		goto ae
	}
	bp = ab
af:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
ah:
	aI = bp
m:
	gh = m.G1
	if gh == 0 {
		goto ai
	}
	aK = e
	ag = c
	ah = aI
aj:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
	aL = aK
al:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 7) != 0 {
		goto am
	}
	bP = ag
an:
	g7 = m.G1
	if g7 == 0 {
		goto ao
	}
	ai = f
	aR = aL
	aS = bP
	aT = ah
	aU = g
	aV = z
n:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
aq:
	ha = m.G1
	if ha == 0 {
		goto ar
	}
	K = ai
	L = aR
	H = aS
	N = aT
	O = aU
	P = aV
e:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(h == 9) != 0 {
		goto as
	}
at:
	hd = m.G1
	if hd == 0 {
		goto au
	}
	dd = K
	bQ = L
	bR = H
	bS = N
	bT = O
	bU = P
av:
	he = m.G1
	if he == 0 {
		goto aw
	}
	aW = dd
ax:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(h == 10) != 0 {
		goto ay
	}
az:
	hi = m.G1
	if hi == 0 {
		goto aA
	}
	bV = aW
	bW = bQ
	bX = bR
	bY = bS
	bZ = bT
	b0 = bU
aB:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 11) != 0 {
		goto aC
	}
aD:
	hU = m.G1
	if hU == 0 {
		goto aE
	}
	b1 = bV
aF:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(h == 12) != 0 {
		goto aG
	}
aH:
	hY = m.G1
	if hY == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 28
	dv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = dw
	J = dC
	c = dx
	b2 = dy
	b3 = dz
	a0 = dA
	b4 = dB
	goto s
a:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = q
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = C
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 28
	m.StepsLeft = b
	return 0
t:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	h = dJ
	goto u
v:
	dL = m.G0
	b5 = dL - 16
	m.G0 = b5
	aj = base.B2i32(B <= 0)
	ak = 1
	C = b5
	goto w
x:
	if aj != 0 {
		ai = B
		aR = J
		aS = c
		aT = aj
		aU = ak
		aV = a0
		goto n
	}
	if B != 1 {
		goto aJ
	}
	a1 = 2
	R = ak
aK:
	b6 = base.B2i32(R == 0)
	if R == 0 {
		ai = B
		aR = J
		aS = c
		aT = a1
		aU = R
		aV = b6
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	S = b7
	al = base.B2i32(b7&1 == 0)
	d = a1
	a2 = R
	T = b6
	goto y
aJ:
	dN = *(*int32)(unsafe.Add(a, uint32(J+4)))
	a1 = dN
	R = base.B2i32(B == 2)
	goto aK
A:
	m.StepsLeft = b - 1
	dQ = Fn2657(m, S)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		j = S
		k = al
		l = c
		n = d
		o = a2
		p = T
		q = 0
		goto a
	}
	b9 = dQ
	goto B
C:
	a3 = S
	goto D
E:
	if a3 == 0 {
		goto aL
	}
	a4 = 1
	if d&a4 != 0 {
		goto aM
	}
	am = 6
	ca = base.B2i32(d == am)
	if d == am {
		f = am
		E = d
		g = a4
		F = ca
		goto d
	}
	a5 = am
	U = a4
	a6 = ca
	goto F
aL:
	f = d
	E = d
	g = 0
	F = T
	goto d
aM:
	f = d
	E = d
	g = d >> 1
	F = T
	goto d
G:
	dV = m.G1
	if dV == 2 {
		goto aN
	}
	an = d
aO:
	d2 = m.G1
	d3 = m.G1
	if d3 == 2 {
		goto aP
	}
	cb = 0
aQ:
	if base.B2i32(d2 == 0)|base.B2i32(cb == 0) != 0 {
		goto aR
	}
	cc = an
aS:
	ec = m.G1
	if ec == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cf = 1
	en = m.G1
	if en == cf {
		j = a5
		k = e
		l = c
		n = d
		o = U
		p = a6
		q = cf
		goto a
	}
	i = ce
	goto H
aN:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	an = d1
	goto aO
aU:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + cd
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = an
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + cd
	ce = 0
	goto o
aP:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	cb = d9
	goto aQ
aR:
	m.StepsLeft = b - 1
	ea = Fn2847(m, an, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aU
	}
	cc = ea
	goto aS
aT:
	ce = cc
	goto o
I:
	V = a6
	goto J
K:
	cg = eo
	goto L
M:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(h == 2) != 0 {
		goto aV
	}
	a7 = U
aW:
	et = m.G1
	if et == 0 {
		goto aX
	}
	ch = a7
	goto N
aV:
	m.StepsLeft = b - 1
	er = Fn2657(m, d)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		j = i
		k = e
		l = c
		n = d
		o = U
		p = V
		q = 2
		goto a
	}
	a7 = er
	goto aW
aX:
	f = d
	E = d
	g = a7
	F = V
	goto d
O:
	ao = e - 1
	ev = base.B2i32(3 < uint32(ao))
	if 3 < uint32(ao) {
		goto aY
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[37])))
	ci = ew
aZ:
	x = ci
	a8 = ao
	a9 = ev
	goto P
aY:
	ci = 256
	goto aZ
Q:
	W = 0
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	r = i
	cj = W
	ck = W
	ba = W
	bb = W
a1:
	eI = m.G1
	if eI == 2 {
		goto a2
	}
	ap = W
a3:
	eP = m.G1
	if eP == 0 {
		goto a4
	}
	aq = cj
	ar = ck
a5:
	eQ = m.G1
	if ar != 0 {
		goto a6
	}
	cm = 1
a7:
	if cm == 0 {
		D = aq
		goto b
	}
	eR = m.G1
	cn = 0
	if base.B2i32(eR == cn)|base.B2i32(ap == cn) != 0 {
		goto a8
	}
a9:
	eT = m.G1
	if eT == 0 {
		goto ba
	}
	as = aq
	bc = ar
	at = ba
	au = bb
bb:
	eV = m.G1
	if eV == 0 {
		goto bc
	}
	av = as
	aw = bc
bd:
	eW = m.G1
	if aw != 0 {
		goto be
	}
	cq = 1
bf:
	if cq != 0 {
		goto bg
	}
	bd = av
bh:
	e0 = m.G1
	if e0 == 0 {
		goto bi
	}
	cu = bd
	cv = aw
bj:
	be = cu
	bf = cv
bk:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(ap == 2) != 0 {
		goto bl
	}
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	cw = be
bo:
	D = cw
b:
	e7 = m.G1
	if e7 == 0 {
		goto bp
	}
p:
	fh = m.G1
	if fh == 1 {
		j = i
		k = e
		l = c
		n = x
		o = a8
		p = a9
		q = 3
		goto a
	}
	goto R
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 20
	eC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(X)))
	eE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(X)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	r = eD
	cj = eH
	ck = eE
	ba = eG
	bb = eF
	goto a1
f:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bk
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bi
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	goto p
a2:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	ap = eO
	goto a3
a4:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = cl
	ar = base.B2i32(cl&1074321408 == 0)
	goto a5
a6:
	cm = eQ
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3983(m, r)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bg = aq
		bh = ar
		bi = ba
		bj = bb
		bk = 0
		goto f
	}
	goto a9
ba:
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t&8192 == 0 {
		D = t
		goto b
	}
	if t&1073745920 == 0 {
		D = t
		goto b
	}
	if r == 0 {
		D = t
		goto b
	}
	if r&3 != 0 {
		D = t
		goto b
	}
	if t&31 == 27 {
		D = t
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(r+8)))
	as = t
	bc = 1
	at = base.B2i32(uint32(t&532676608) < 12582912)
	au = eU
	goto bb
bc:
	if at != 0 {
		be = as
		bf = bc
		goto bk
	}
	co = 127
	cp = int32(uint32(as)>>22) & co
	av = cp
	aw = base.B2i32(cp != co)
	goto bd
be:
	cq = eW
	goto bf
bg:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ap == 1) != 0 {
		goto bq
	}
	cs = av
br:
	bd = cs
	goto bh
bq:
	m.StepsLeft = b - 1
	eY = Fn604(m, r)
	a = m.M
	b = m.StepsLeft
	cr = 1
	eZ = m.G1
	if eZ == cr {
		bg = av
		bh = aw
		bi = at
		bj = au
		bk = cr
		goto f
	}
	cs = eY
	goto br
bi:
	m.StepsLeft = b - 1
	e1 = Fn611(m, bd)
	a = m.M
	b = m.StepsLeft
	ct = e1 + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = ct
	cv = e2
	goto bj
bl:
	m.StepsLeft = b - 1
	Fn3975(m, r, au, 0, bf)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bg = be
		bh = bf
		bi = at
		bj = au
		bk = 2
		goto f
	}
	goto bm
bn:
	e6 = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = e6
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(r))) = D & -3145729
	goto p
S:
	cx = *(*int32)(unsafe.Add(a, uint32(i+8)))
	y = cx
	bl = base.B2i32(cx <= x)
	goto T
U:
	if bl != 0 {
		Z = x + 1
		goto V
	}
	bm = x
	bn = y
	ay = y
	goto l
W:
	m.StepsLeft = b - 1
	fl = Fn3980(m, i, Z)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		j = i
		k = e
		l = c
		n = x
		o = y
		p = Z
		q = 4
		goto a
	}
	goto X
Y:
	cy = i + 12
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if fo&32 != 0 {
		goto bs
	}
	cz = cy
bt:
	ax = x - y
	if ax == 0 {
		bm = ax
		bn = y
		ay = Z
		goto l
	}
	cA = cz + y
	base.MemoryFill(m, cA, int32(0), ax)
	cB = ax
	cC = cA
	goto Z
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fp
	goto bt
aa:
	cD = i + 12
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if fr&32 != 0 {
		goto bu
	}
	bo = cD
bv:
	cE = bo + ay - 1
	ft = 17
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(ft)
	cF = cE
	cG = bo
	goto ab
bu:
	fs = *(*int32)(unsafe.Add(a, uint32(cD)))
	bo = fs
	goto bv
ac:
	if c == 0 {
		K = f
		L = e
		H = c
		N = E
		O = g
		P = F
		goto e
	}
	if c&3 != 0 {
		K = f
		L = e
		H = c
		N = E
		O = g
		P = F
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	az = aa & 31
	if az == 27 {
		K = f
		L = e
		H = c
		N = aa
		O = g
		P = az
		goto e
	}
	if aa&2048 != 0 {
		K = f
		L = e
		H = c
		N = aa
		O = g
		P = az
		goto e
	}
	ab = aa
	z = base.B2i32(az != 5)
	goto ad
ae:
	if z != 0 {
		aI = ab
		goto m
	}
	cH = base.B2i32(ab&49152 == 0)
	if ab&49152 == 0 {
		aI = cH
		goto m
	}
	bp = cH
	goto af
ag:
	ac = 0
	fx = m.G1
	if fx == 2 {
		goto bw
	}
	s = c
	cI = ac
	cJ = ac
	bq = ac
	br = ac
bx:
	fH = m.G1
	if fH == 2 {
		goto by
	}
	aA = ac
bz:
	fO = m.G1
	if fO == 0 {
		goto bA
	}
	aB = cI
	aC = cJ
bB:
	fP = m.G1
	if aC != 0 {
		goto bC
	}
	cL = 1
bD:
	if cL == 0 {
		G = aB
		goto c
	}
	fQ = m.G1
	cM = 0
	if base.B2i32(fQ == cM)|base.B2i32(aA == cM) != 0 {
		goto bE
	}
bF:
	fS = m.G1
	if fS == 0 {
		goto bG
	}
	aD = aB
	bs = aC
	aE = bq
	aF = br
bH:
	fU = m.G1
	if fU == 0 {
		goto bI
	}
	aG = aD
	aH = bs
bJ:
	fV = m.G1
	if aH != 0 {
		goto bK
	}
	cP = 1
bL:
	if cP != 0 {
		goto bM
	}
	bt = aG
bN:
	fZ = m.G1
	if fZ == 0 {
		goto bO
	}
	cT = bt
	cU = aH
bP:
	bu = cT
	bv = cU
bQ:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aA == 2) != 0 {
		goto bR
	}
bS:
	f4 = m.G1
	if f4 == 0 {
		goto bT
	}
	cV = bu
bU:
	G = cV
c:
	f6 = m.G1
	if f6 == 0 {
		goto bV
	}
q:
	gg = m.G1
	if gg == 1 {
		j = f
		k = e
		l = c
		n = bp
		o = g
		p = z
		q = 5
		goto a
	}
	goto ah
bw:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 20
	fB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(ad)))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	s = fC
	cI = fG
	cJ = fD
	bq = fF
	br = fE
	goto bx
g:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = bA
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = by
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 20
	goto q
by:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aA = fN
	goto bz
bA:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = cK
	aC = base.B2i32(cK&1074321408 == 0)
	goto bB
bC:
	cL = fP
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3983(m, s)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		bw = aB
		bx = aC
		by = bq
		bz = br
		bA = 0
		goto g
	}
	goto bF
bG:
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u&8192 == 0 {
		G = u
		goto c
	}
	if u&1073745920 == 0 {
		G = u
		goto c
	}
	if s == 0 {
		G = u
		goto c
	}
	if s&3 != 0 {
		G = u
		goto c
	}
	if u&31 == 27 {
		G = u
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(s+8)))
	aD = u
	bs = 1
	aE = base.B2i32(uint32(u&532676608) < 12582912)
	aF = fT
	goto bH
bI:
	if aE != 0 {
		bu = aD
		bv = bs
		goto bQ
	}
	cN = 127
	cO = int32(uint32(aD)>>22) & cN
	aG = cO
	aH = base.B2i32(cO != cN)
	goto bJ
bK:
	cP = fV
	goto bL
bM:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(aA == 1) != 0 {
		goto bW
	}
	cR = aG
bX:
	bt = cR
	goto bN
bW:
	m.StepsLeft = b - 1
	fX = Fn604(m, s)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fY = m.G1
	if fY == cQ {
		bw = aG
		bx = aH
		by = aE
		bz = aF
		bA = cQ
		goto g
	}
	cR = fX
	goto bX
bO:
	m.StepsLeft = b - 1
	f0 = Fn611(m, bt)
	a = m.M
	b = m.StepsLeft
	cS = f0 + 12
	f1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = cS
	cU = f1
	goto bP
bR:
	m.StepsLeft = b - 1
	Fn3975(m, s, aF, 0, bv)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		bw = bu
		bx = bv
		by = aE
		bz = aF
		bA = 2
		goto g
	}
	goto bS
bT:
	f5 = *(*int32)(unsafe.Add(a, uint32(s)))
	cV = f5
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(s))) = G & -3145729
	goto q
ai:
	af = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if af == 0 {
		dd = f
		bQ = e
		bR = af
		bS = aI
		bT = g
		bU = z
		goto av
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if aJ < 0 {
		bV = f
		bW = e
		bX = af
		bY = aJ
		bZ = g
		b0 = z
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aJ
	aK = C + 4
	ag = af
	ah = aJ
	goto aj
ak:
	m.StepsLeft = b - 1
	gj = Fn4423(m, 1399, aK, ah, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		j = f
		k = aK
		l = ag
		n = ah
		o = g
		p = z
		q = 6
		goto a
	}
	aL = gj
	goto al
am:
	gm = m.G1
	if gm == 2 {
		goto bY
	}
	v = aL
	w = f
	bC = ag
bZ:
	gv = m.G1
	if gv == 2 {
		goto b0
	}
	aM = 0
b1:
	cW = 0
	gC = m.G1
	if gC != 0 {
		goto b2
	}
	cX = base.B2i32(v < cW)
b3:
	gD = m.G1
	if gD == 0 {
		goto b4
	}
	bF = w
	bG = bC
b5:
	gI = m.G1
	c5 = 0
	if base.B2i32(gI == c5)|base.B2i32(aM == c5) != 0 {
		goto b6
	}
	bH = v
b7:
	gL = m.G1
	if gL == 0 {
		goto b8
	}
	c6 = bH
	c7 = bF
	aO = bG
b9:
	gM = m.G1
	if gM == 0 {
		goto ca
	}
	aP = c6
	aQ = c7
cb:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(aM == 1) != 0 {
		goto cc
	}
cd:
	gR = m.G1
	if gR == 0 {
		goto ce
	}
	c9 = aP
	da = aQ
	db = aO
cf:
	gS = m.G1
	if gS == 0 {
		goto cg
	}
	bI = c9
ch:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(aM == 2) != 0 {
		goto ci
	}
cj:
	gW = m.G1
	if gW == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g6 = m.G1
	if g6 == 1 {
		j = f
		k = aL
		l = ag
		n = ah
		o = g
		p = z
		q = 7
		goto a
	}
	bP = bO
	goto an
bY:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 12
	gr = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(bB)))
	gt = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	v = gs
	w = gt
	bC = gu
	goto bZ
i:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = bM
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bL
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 12
	bO = 0
	goto h
b0:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	aM = gB
	goto b1
b2:
	cX = cW
	goto b3
b4:
	if cX != 0 {
		c6 = v
		c7 = w
		aO = bC
		goto b9
	}
	gE = base.B2i32(w == 0)
	if w == 0 {
		aN = gE
		goto j
	}
	cY = w & 3
	if cY != 0 {
		aN = cY
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if bD&31 != 5 {
		aN = bD
		goto j
	}
	cZ = w + 12
	if bD&8192 != 0 {
		goto cl
	}
	c0 = cZ
cm:
	gG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bE = c0 + gG - 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	c2 = base.B2i32(c1 != 17)
	if c1 != 17 {
		c9 = v
		da = bE
		db = c2
		goto cf
	}
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(gH)
	aN = c2
j:
	c3 = base.B2i32(1073741823 < uint32(v))
	if c3 == 0 {
		goto cn
	}
	bF = c3
	bG = aN
	goto b5
cl:
	gF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = gF
	goto cm
cn:
	c4 = 1
	bO = v<<(uint(c4)%32) | c4
	goto h
b6:
	m.StepsLeft = b - 1
	gJ = Fn360(m, v)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		bJ = v
		bK = bF
		bL = bG
		bM = 0
		goto i
	}
	bH = gJ
	goto b7
b8:
	bO = bH
	goto h
ca:
	gN = *(*int32)(unsafe.Add(a, uint32(aO+24)))
	gO = *(*int32)(unsafe.Add(a, _consts[12]))
	aP = gO
	aQ = gN
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn1114(m, 16829846, aP, aQ)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	gQ = m.G1
	if gQ == c8 {
		bJ = aP
		bK = aQ
		bL = aO
		bM = c8
		goto i
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	gT = *(*int32)(unsafe.Add(a, _consts[25]))
	bI = gT
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn1016(m, bI, 16831133, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		bJ = bI
		bK = da
		bL = db
		bM = 2
		goto i
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.G0 = C + 16
	m.StepsLeft = b
	return bP
ap:
	dc = 1
	m.StepsLeft = b - 1
	Fn4903(m, ai, dc, 2)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == dc {
		j = ai
		k = aR
		l = aS
		n = aT
		o = aU
		p = aV
		q = 8
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn1119(m, H)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		j = K
		k = L
		l = H
		n = N
		o = O
		p = P
		q = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	hf = *(*int32)(unsafe.Add(a, _consts[33]))
	aW = hf
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1016(m, aW, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		j = aW
		k = bQ
		l = bR
		n = bS
		o = bT
		p = bU
		q = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aX = 0
	hk = m.G1
	if hk == 2 {
		goto co
	}
	de = aX
cp:
	hr = m.G1
	if hr == 2 {
		goto cq
	}
	df = aX
cr:
	hy = m.G1
	if hy == 0 {
		goto cs
	}
	dl = aX
	aY = de
	aZ = aX
ct:
	hA = m.G1
	if hA == 0 {
		goto cu
	}
cv:
	hG = m.G1
	do = 0
	if base.B2i32(hG == do)|base.B2i32(df == do) != 0 {
		goto cw
	}
k:
	hT = m.G1
	if hT == 1 {
		j = bV
		k = bW
		l = bX
		n = bY
		o = bZ
		p = b0
		q = 11
		goto a
	}
	goto aD
co:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	de = hq
	goto cp
cx:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dq = 4
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + dq
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = aY
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + dq
	goto k
cq:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	df = hx
	goto cr
cs:
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+28)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+72)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj&8192 != 0 {
		goto cy
	}
	hz = *(*int32)(unsafe.Add(a, uint32(di+8)))
	dk = hz
cz:
	dl = dk
	aY = dh
	aZ = dg
	goto ct
cy:
	dk = int32(uint32(dj)>>15) & 127
	goto cz
cu:
	if dl == 0 {
		goto cA
	}
	dm = aY + 52
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	hE = hD & 191
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(hE)
	dn = aZ + 16
	hF = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = hF | 2
cB:
	goto cv
cA:
	hB = *(*int32)(unsafe.Add(a, uint32(aZ+16)))
	hC = *(*int32)(unsafe.Add(a, uint32(aZ+20)))
	if hB&(hC^-1) != 0 {
		goto cB
	}
	goto k
cw:
	dp = 1
	m.StepsLeft = b - 1
	hH = Fn4380(m, aY, dp)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == dp {
		goto cx
	}
	goto k
aE:
	hV = *(*int32)(unsafe.Add(a, _consts[33]))
	b1 = hV
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1016(m, b1, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		j = b1
		k = bW
		l = bX
		n = bY
		o = bZ
		p = b0
		q = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2132(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cE, cF, cG, cH, cI, n, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, G, bz, ae, bA, af, bB, ag, ah, ai, bC, bD, cU, cV, cW int32
	var cX, cY, cZ, c0, k, c1, c2, c3, bE, bF, c4, aj, a6, c, d, i int32
	var c5, ak, a7, c6, e, bG, j, bH, al, f, K, a8, g, c7, bI, bJ int32
	var a9, h, c8, bK, c9, da, H, db, dc, am, dd, de, df, an, o, L int32
	var dg, dh, bL, di, ao, dj, dk, ap, dl, bM, ba, bb, dm, dn, do, E int32
	var dp, dq, dr, ds, dt, aq, N, du, dv, dw, ar, dx, bN, bO, bP, as int32
	var at, dy, au, dz, dA, dB, dC, dD, dE, dF, bQ, dG, dH, dI, dJ, dK int32
	var dL, dM, bR, dN, bS, bT, bU, bV, dO, bW, bX, av, aw, dP, dQ, dR int32
	var bY, dS, dT, bZ, dU, dV, b0, b1, dW, dX, dY, dZ, d0, d1, d2, b2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, ax, eb, ec, ed, ay, R, az, aA int32
	var ee, b3, aB, b4, b5, b6, b7, S, T, aC, O, U, V, W, X, ef int32
	var aD, bc, bd, b8, b9, be, bf, bg, eg, bh, aE, eh, ca, C, I, D int32
	var J, Y, P, Q, ei, F, ej, ek, el, em, bi, bj, bk, cb, cc, bl int32
	var Z, aa, en, eo, ep, aF, eq, er, aG, aH, ab, aI, aJ, aK, aL, es int32
	var cd, ac, aM, ad, aN, aO, aP, aQ, aR, et, bm, aS, aT, aU, aV, aW int32
	var aX, aY, eu, aZ, ev, ew, ex, ey, ez, eA, eB, ce, eC, eD, eE, eF int32
	var eG, eH, eI, cf, eJ, cg, ch, ci, cj, eK, ck, cl, a0, a1, eL, eM int32
	var eN, cm, eO, eP, cn, eQ, eR, co, cp, eS, eT, eU, eV, eW, eX, eY int32
	var cq, eZ, e0, e1, e2, e3, e4, e5, e6, a2, e7, e8, e9, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, fa, a3, fb, fc, fd, fe, ff, fg int32
	var fh, cr, fi, fj, fk, fl, fm, fn, fo, cs, fp, ct, cu, cv, cw, fq int32
	var cx, cy, a4, a5, fr, fs, ft, cz, fu, fv, cA, fw, fx, cB, cC, fy int32
	var fz, fA, fB, fC, fD, fE, cD, fF, fG, fH, fI, fJ, fK, fL, fM, by int32
	var fN, fO, fP, p, q, r, s, t, u, v, w, x, y, z, A, fQ int32
	var fR, fS, fT, fU, fV, B, fW, fX, fY int32
	_, _, _ = dW, eS, fy
	l = 0
	cE = m.G1
	if cE == 2 {
		goto i
	}
	G = l0
	bz = l
	ae = l
	bA = l
	af = l
	bB = l
	ag = l
	ah = l
	ai = l
	bC = l
	bD = l
j:
	cU = m.G1
	if cU == 2 {
		goto k
	}
	k = l
l:
	c1 = m.G1
	if c1 == 0 {
		goto m
	}
	aj = bz
	a6 = bA
	c = bB
	d = bC
	i = bD
n:
	c5 = m.G1
	if c5 == 0 {
		goto o
	}
	ak = aj
	a7 = a6
p:
	c6 = m.G1
	if c6 == 0 {
		goto q
	}
	e = af
	bG = ai
r:
	j = G
	bH = ak
	al = ae
	f = a7
	K = ag
	a8 = ah
	g = bG
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 == 0 {
		goto t
	}
	a9 = bH
	h = a8
u:
	c8 = m.G1
	bK = 0
	if base.B2i32(c8 == bK)|base.B2i32(k == bK) != 0 {
		goto v
	}
	H = a9
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	am = al
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	an = H
	o = am
	L = K
A:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	ao = an
C:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	ap = ao
E:
	dl = m.G1
	if ap != 0 {
		goto F
	}
	bM = 1
G:
	if bM != 0 {
		goto H
	}
	as = ap
	at = L
I:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
K:
	d9 = m.G1
	if d9 == 0 {
		goto L
	}
	ax = j
M:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(k == 5) != 0 {
		goto N
	}
O:
	ed = m.G1
	if ed == 0 {
		goto P
	}
	ay = ax
	R = as
	az = o
	aA = at
h:
	ee = m.G1
	if ee == 0 {
		goto Q
	}
	b5 = R
	b6 = f
	b7 = g
R:
	S = ay
	T = b5
	aC = az
	O = b6
	U = e
	V = aA
	W = h
	X = b7
b:
	ef = m.G1
	if ef == 0 {
		goto S
	}
	aD = S
	bc = T
	bd = aC
	b8 = O
	b9 = U
	be = V
	bf = W
	bg = X
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	bh = b8
	aE = b9
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	ca = bd
	C = aE
	I = be
	D = bf
	J = bg
X:
	Y = bc
	P = ca
	Q = bh
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto Z
	}
	bl = Y
	Z = P
	aa = Q
aa:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(k == 6) != 0 {
		goto ab
	}
	aF = bl
ac:
	eq = m.G1
	if eq == 0 {
		goto ad
	}
	aG = aF
	aH = Z
	ab = aa
	aI = C
	aJ = I
	aK = D
	aL = J
c:
	es = m.G1
	if es != 0 {
		goto ae
	}
	cd = d - ab
af:
	ac = aD
	aM = aG
	ad = cd
	aN = ab
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
d:
	et = m.G1
	if et == 0 {
		goto ag
	}
	bm = ac
	aS = aM
	aT = ad
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
ah:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(k == 7) != 0 {
		goto ai
	}
aj:
	e5 = m.G1
	if e5 == 0 {
		goto ak
	}
	a2 = bm
al:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(k == 8) != 0 {
		goto am
	}
an:
	e9 = m.G1
	if e9 == 0 {
		goto ao
	}
	bn = a2
	bo = aS
	bp = aT
	bq = aU
	br = aV
	bs = c
	bt = aW
	bu = aX
	bv = aY
	bw = d
	bx = i
ap:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 9) != 0 {
		goto aq
	}
ar:
	fL = m.G1
	if fL == 0 {
		goto as
	}
	by = bn
at:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(k == 10) != 0 {
		goto au
	}
av:
	fP = m.G1
	if fP == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 44
	cI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	G = cJ
	bz = cT
	ae = cK
	bA = cL
	af = cM
	bB = cN
	ag = cO
	ah = cP
	ai = cR
	bC = cQ
	bD = cS
	goto j
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = A
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = z
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 44
	m.StepsLeft = b
	return 0
k:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	k = c0
	goto l
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	c3 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bF = bE + 56
	c4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	aj = c4
	a6 = bF
	c = bE
	d = c3
	i = c2
	goto n
o:
	if aj != 0 {
		aD = G
		bc = aj
		bd = ae
		b8 = a6
		b9 = af
		be = ag
		bf = ah
		bg = ai
		goto T
	}
	ak = base.B2i32(d <= 0)
	a7 = d
	goto p
q:
	if ak != 0 {
		S = G
		T = ak
		aC = ae
		O = a7
		U = af
		V = ag
		W = ah
		X = ai
		goto b
	}
	e = c + 8
	bG = 0
	goto r
t:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = base.B2i32(bI < 0)
	if bI < 0 {
		bm = j
		aS = bJ
		aT = al
		aU = f
		aV = e
		aW = K
		aX = a8
		aY = g
		goto ah
	}
	a9 = bJ
	h = g + i
	goto u
v:
	m.StepsLeft = b - 1
	c9 = Fn1906(m, c, h, f)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		p = j
		q = a9
		r = al
		s = f
		t = e
		u = c
		v = K
		w = h
		x = g
		y = d
		z = i
		A = 0
		goto a
	}
	H = c9
	goto w
x:
	dc = base.B2i32(H == 0)
	if H == 0 {
		S = j
		T = H
		aC = dc
		O = f
		U = e
		V = K
		W = h
		X = g
		goto b
	}
	am = base.B2i32(0 <= H)
	goto y
z:
	if am != 0 {
		ay = j
		R = H
		az = am
		aA = K
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	df = *(*int32)(unsafe.Add(a, _consts[12]))
	an = df
	o = -1
	L = de
	goto A
B:
	m.StepsLeft = b - 1
	dh = Fn1897(m, an, L)
	a = m.M
	b = m.StepsLeft
	bL = 1
	di = m.G1
	if di == bL {
		p = j
		q = an
		r = o
		s = f
		t = e
		u = c
		v = L
		w = h
		x = g
		y = d
		z = i
		A = bL
		goto a
	}
	ao = dh
	goto C
D:
	if ao == 0 {
		ac = j
		aM = ao
		ad = o
		aN = f
		aO = e
		aP = L
		aQ = h
		aR = g
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = base.B2i32(dk < 0)
	goto E
F:
	bM = dl
	goto G
H:
	ba = ap
	bb = L
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 2) != 0 {
		goto ay
	}
	E = ba
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
	aq = E
	N = bb
aB:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(k == 3) != 0 {
		goto aC
	}
	ar = aq
aD:
	dx = m.G1
	if dx == 0 {
		goto aE
	}
	bP = ar
aF:
	as = bP
	at = N
	goto I
ay:
	m.StepsLeft = b - 1
	dn = Fn1906(m, c, h, f)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		p = j
		q = ba
		r = o
		s = f
		t = e
		u = c
		v = bb
		w = h
		x = g
		y = d
		z = i
		A = 2
		goto a
	}
	E = dn
	goto az
aA:
	dq = base.B2i32(E == 0)
	if E == 0 {
		S = j
		T = E
		aC = o
		O = f
		U = e
		V = dq
		W = h
		X = g
		goto b
	}
	dr = base.B2i32(0 <= E)
	if 0 <= E {
		ay = j
		R = E
		az = o
		aA = dr
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = dt
	N = ds
	goto aB
aC:
	m.StepsLeft = b - 1
	dv = Fn1897(m, aq, N)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		p = j
		q = aq
		r = o
		s = f
		t = e
		u = c
		v = N
		w = h
		x = g
		y = d
		z = i
		A = 3
		goto a
	}
	ar = dv
	goto aD
aE:
	if ar == 0 {
		ac = j
		aM = ar
		ad = o
		aN = f
		aO = e
		aP = N
		aQ = h
		aR = g
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = base.B2i32(0 <= bN)
	if 0 <= bN {
		ba = bO
		bb = N
		goto ax
	}
	bP = bO
	goto aF
J:
	au = 0
	dz = m.G1
	if dz == 2 {
		goto aG
	}
	bQ = au
aH:
	dG = m.G1
	if dG == 2 {
		goto aI
	}
	bR = au
aJ:
	dN = m.G1
	if dN == 0 {
		goto aK
	}
	bX = au
	av = bQ
	aw = au
aL:
	dP = m.G1
	if dP == 0 {
		goto aM
	}
aN:
	dV = m.G1
	b0 = 0
	if base.B2i32(dV == b0)|base.B2i32(bR == b0) != 0 {
		goto aO
	}
e:
	d8 = m.G1
	if d8 == 1 {
		p = j
		q = as
		r = o
		s = f
		t = e
		u = c
		v = at
		w = h
		x = g
		y = d
		z = i
		A = 4
		goto a
	}
	goto K
aG:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bQ = dF
	goto aH
aP:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	b2 = 4
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + b2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = av
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + b2
	goto e
aI:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bR = dM
	goto aJ
aK:
	bS = *(*int32)(unsafe.Add(a, _consts[2]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+72)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV&8192 != 0 {
		goto aQ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	bW = dO
aR:
	bX = bW
	av = bT
	aw = bS
	goto aL
aQ:
	bW = int32(uint32(bV)>>15) & 127
	goto aR
aM:
	if bX == 0 {
		goto aS
	}
	bY = av + 52
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	dT = dS & 191
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(dT)
	bZ = aw + 16
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dU | 2
aT:
	goto aN
aS:
	dQ = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	dR = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	if dQ&(dR^-1) != 0 {
		goto aT
	}
	goto e
aO:
	b1 = 1
	m.StepsLeft = b - 1
	dW = Fn4380(m, av, b1)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == b1 {
		goto aP
	}
	goto e
L:
	ea = *(*int32)(unsafe.Add(a, _consts[33]))
	ax = ea
	goto M
N:
	m.StepsLeft = b - 1
	Fn1016(m, ax, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		p = ax
		q = as
		r = o
		s = f
		t = e
		u = c
		v = at
		w = h
		x = g
		y = d
		z = i
		A = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b3 = R + g
	aB = f - R
	b4 = base.B2i32(0 < aB)
	if 0 < aB {
		j = ay
		bH = b4
		al = az
		f = aB
		K = aA
		a8 = h
		g = b3
		goto s
	}
	b5 = b4
	b6 = aB
	b7 = b3
	goto R
S:
	ac = S
	aM = T
	ad = d - O
	aN = O
	aO = U
	aP = V
	aQ = W
	aR = X
	goto d
U:
	bh = d
	aE = base.B2i32(d <= 0)
	goto V
W:
	if aE != 0 {
		aG = bc
		aH = bd
		ab = bh
		aI = aE
		aJ = be
		aK = bf
		aL = bg
		goto c
	}
	ca = 0
	C = c + 56
	I = c + 48
	D = c + 52
	J = c + 8
	goto X
Z:
	if 0 < Y {
		goto aU
	}
	bj = P
	bk = Q
aV:
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	cc = base.B2i32(cb < 0)
	if cb < 0 {
		bn = aD
		bo = cc
		bp = bj
		bq = bk
		br = C
		bs = c
		bt = I
		bu = D
		bv = J
		bw = d
		bx = i
		goto ap
	}
	bl = cc
	Z = bj
	aa = bk
	goto aa
aU:
	if Y < Q {
		goto aW
	}
	F = Q
aX:
	if F != 0 {
		goto aY
	}
aZ:
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = el + F
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = em - F
	bi = Q - F
	if bi <= 0 {
		aG = F
		aH = P
		ab = bi
		aI = C
		aJ = I
		aK = D
		aL = J
		goto c
	}
	bj = F + P
	bk = bi
	goto aV
aW:
	F = Y
	goto aX
aY:
	ej = *(*int32)(unsafe.Add(a, uint32(I)))
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, P+i, ej+ek, F)
	goto aZ
ab:
	m.StepsLeft = b - 1
	eo = Fn1905(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		p = aD
		q = bl
		r = Z
		s = aa
		t = C
		u = c
		v = I
		w = D
		x = J
		y = d
		z = i
		A = 6
		goto a
	}
	aF = eo
	goto ac
ad:
	if aF < 0 {
		aG = aF
		aH = Z
		ab = aa
		aI = C
		aJ = I
		aK = D
		aL = J
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = er
	P = Z
	Q = aa
	goto Y
ae:
	cd = aH
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = ad
	m.StepsLeft = b
	return 10
ai:
	aZ = 0
	ev = m.G1
	if ev == 2 {
		goto a0
	}
	ce = aZ
a1:
	eC = m.G1
	if eC == 2 {
		goto a2
	}
	cf = aZ
a3:
	eJ = m.G1
	if eJ == 0 {
		goto a4
	}
	cl = aZ
	a0 = ce
	a1 = aZ
a5:
	eL = m.G1
	if eL == 0 {
		goto a6
	}
a7:
	eR = m.G1
	co = 0
	if base.B2i32(eR == co)|base.B2i32(cf == co) != 0 {
		goto a8
	}
f:
	e4 = m.G1
	if e4 == 1 {
		p = bm
		q = aS
		r = aT
		s = aU
		t = aV
		u = c
		v = aW
		w = aX
		x = aY
		y = d
		z = i
		A = 7
		goto a
	}
	goto aj
a0:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	ce = eB
	goto a1
a9:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cq = 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + cq
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = a0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + cq
	goto f
a2:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	cf = eI
	goto a3
a4:
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+72)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj&8192 != 0 {
		goto ba
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	ck = eK
bb:
	cl = ck
	a0 = ch
	a1 = cg
	goto a5
ba:
	ck = int32(uint32(cj)>>15) & 127
	goto bb
a6:
	if cl == 0 {
		goto bc
	}
	cm = a0 + 52
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	eP = eO & 191
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(eP)
	cn = a1 + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = eQ | 2
bd:
	goto a7
bc:
	eM = *(*int32)(unsafe.Add(a, uint32(a1+16)))
	eN = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	if eM&(eN^-1) != 0 {
		goto bd
	}
	goto f
a8:
	cp = 1
	m.StepsLeft = b - 1
	eS = Fn4380(m, a0, cp)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == cp {
		goto a9
	}
	goto f
ak:
	e6 = *(*int32)(unsafe.Add(a, _consts[33]))
	a2 = e6
	goto al
am:
	m.StepsLeft = b - 1
	Fn1016(m, a2, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		p = a2
		q = aS
		r = aT
		s = aU
		t = aV
		u = c
		v = aW
		w = aX
		x = aY
		y = d
		z = i
		A = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	a3 = 0
	fb = m.G1
	if fb == 2 {
		goto be
	}
	cr = a3
bf:
	fi = m.G1
	if fi == 2 {
		goto bg
	}
	cs = a3
bh:
	fp = m.G1
	if fp == 0 {
		goto bi
	}
	cy = a3
	a4 = cr
	a5 = a3
bj:
	fr = m.G1
	if fr == 0 {
		goto bk
	}
bl:
	fx = m.G1
	cB = 0
	if base.B2i32(fx == cB)|base.B2i32(cs == cB) != 0 {
		goto bm
	}
g:
	fK = m.G1
	if fK == 1 {
		p = bn
		q = bo
		r = bp
		s = bq
		t = br
		u = bs
		v = bt
		w = bu
		x = bv
		y = bw
		z = bx
		A = 9
		goto a
	}
	goto ar
be:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cr = fh
	goto bf
bn:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cD = 4
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + cD
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = a4
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + cD
	goto g
bg:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	cs = fo
	goto bh
bi:
	ct = *(*int32)(unsafe.Add(a, _consts[2]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+72)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if cw&8192 != 0 {
		goto bo
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	cx = fq
bp:
	cy = cx
	a4 = cu
	a5 = ct
	goto bj
bo:
	cx = int32(uint32(cw)>>15) & 127
	goto bp
bk:
	if cy == 0 {
		goto bq
	}
	cz = a4 + 52
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	fv = fu & 191
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(fv)
	cA = a5 + 16
	fw = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = fw | 2
br:
	goto bl
bq:
	fs = *(*int32)(unsafe.Add(a, uint32(a5+16)))
	ft = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	if fs&(ft^-1) != 0 {
		goto br
	}
	goto g
bm:
	cC = 1
	m.StepsLeft = b - 1
	fy = Fn4380(m, a4, cC)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == cC {
		goto bn
	}
	goto g
as:
	fM = *(*int32)(unsafe.Add(a, _consts[33]))
	by = fM
	goto at
au:
	m.StepsLeft = b - 1
	Fn1016(m, by, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		p = by
		q = bo
		r = bp
		s = bq
		t = br
		u = bs
		v = bt
		w = bu
		x = bv
		y = bw
		z = bx
		A = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2161(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cU, cV, cW, cX, cY, h, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, G, bw, U, aP, aQ, bx, ai, aj, ak, aR, aS, al, db int32
	var dc, dd, de, df, dg, dh, k, di, by, bz, aT, I, dj, bA, V, dk int32
	var dl, dm, dn, do, W, dp, dq, dr, ds, dt, X, bB, bC, bD, bE, du int32
	var dv, dw, dx, dy, dz, dA, am, dB, bF, dC, dD, dE, Y, Z, an, ao int32
	var dF, bG, dG, bH, dH, dI, aU, dJ, aa, dK, dL, bI, dM, ab, dN, ap int32
	var aV, dO, bJ, dP, dQ, aW, dR, dS, aX, aY, aZ, a0, dT, dU, dV, dW int32
	var dX, dY, ac, dZ, d0, d1, a1, d2, c, d3, bK, d4, bL, d5, aq, P int32
	var l, n, d6, d7, ar, d8, bM, d9, ea, eb, ec, ed, a2, ee, ef, eg int32
	var as, a3, bN, eh, ei, ej, ek, el, em, en, bO, eo, ep, a4, eq, bP int32
	var bQ, er, es, bR, et, eu, ev, ew, ex, ey, ez, a5, eA, eB, eC, bS int32
	var bT, eD, a6, eE, bU, bV, bW, bX, bY, bZ, f, eF, o, p, q, K int32
	var at, Q, r, eG, ad, eH, eI, eJ, eK, eL, au, eM, eN, eO, eP, J int32
	var b0, b1, b2, eQ, eR, eS, eT, eU, eV, eW, a7, eX, ae, eY, av, b3 int32
	var a8, a9, eZ, b4, b5, ba, aw, e0, b6, bb, e1, b7, e2, e3, bc, e4 int32
	var e5, e6, b8, b9, bd, e7, ca, e8, cb, cc, cd, e9, fa, fb, fc, fd int32
	var fe, ax, ff, fg, fh, fi, fj, ay, fk, af, fl, ce, fm, fn, fo, be int32
	var fp, cf, fq, fr, cg, ch, g, ci, az, fs, ft, aA, fu, fv, cj, ck int32
	var aB, bf, fw, fx, fy, L, fz, cl, fA, cm, bg, ag, fB, fC, fD, cn int32
	var fE, co, fF, fG, cp, aC, R, fH, cq, fI, fJ, H, cr, cs, fK, aD int32
	var fL, fM, fN, aE, fO, fP, ct, bh, bi, bj, fQ, fR, fS, S, aF, N int32
	var fT, fU, fV, fW, fX, fY, aG, fZ, f0, f1, f2, aH, bk, bl, bm, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, cu, cv, gb, gc, cw, gd, ge, gf, gg int32
	var gh, gi, gj, aI, gk, gl, gm, cx, gn, T, gp, gq, cy, gr, gs, gt int32
	var cz, ah, gu, cA, gv, bn, cB, aJ, aK, aL, aM, gw, cC, cD, cE, cF int32
	var gx, cG, gy, gz, gA, gB, gC, gD, gE, cH, gF, gG, gH, gI, gJ, gK int32
	var gL, cI, gM, gN, bo, gO, cJ, cK, gP, gQ, gR, gS, gT, gU, gV, cL int32
	var gW, gX, gY, gZ, g0, g1, g2, s, t, u, v, w, x, y, z, A int32
	var B, C, D, g3, g4, g5, g6, g7, g8, i, g9, ha, hb int32
	var cM, hc, hd, bp, bq, he, hf, br, bs, e, d, hg, bt, cN, bu, cO int64
	var cP, O, cQ, hh, bv, cR, aN, aO, cS, cT, E, F int64
	j = 0
	cM = 0
	cU = m.G1
	if cU == 2 {
		goto k
	}
	G = l0
	bw = j
	U = j
	aP = j
	aQ = j
	bx = j
	ai = j
	aj = j
	ak = j
	aR = j
	aS = j
	al = j
	bp = cM
	bq = cM
l:
	db = m.G1
	if db == 2 {
		goto m
	}
	k = j
n:
	di = m.G1
	if di == 0 {
		goto o
	}
	aT = bw
	I = bx
p:
	dj = m.G1
	bA = 0
	if base.B2i32(dj == bA)|base.B2i32(k == bA) != 0 {
		goto q
	}
	c = aP
r:
	d3 = m.G1
	if d3 == 0 {
		goto s
	}
	aq = aT
	P = aQ
	l = aR
	n = aS
	br = bp
	bs = bq
t:
	d6 = m.G1
	if d6 == 0 {
		goto u
	}
	ar = aq
v:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	a6 = U
x:
	eE = m.G1
	if eE == 0 {
		goto y
	}
	bW = ar
	bX = P
z:
	bY = bW
	bZ = a6
	f = bX
A:
	eF = m.G1
	if eF == 0 {
		goto B
	}
	o = ai
	p = aj
	q = al
C:
	K = G
	at = bY
	Q = bZ
	r = ak
	e = br
	d = bs
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	fj = m.G1
	if fj == 0 {
		goto F
	}
	ay = at
G:
	fk = m.G1
	if fk == 0 {
		goto H
	}
	af = ay
I:
	fl = m.G1
	if af != 0 {
		goto J
	}
	ce = 1
K:
	if ce != 0 {
		goto L
	}
	cf = K
M:
	fq = m.G1
	if fq != 0 {
		goto N
	}
	bt = 16384
	fr = base.B2i32(d < bt)
	if d < bt {
		goto O
	}
	cN = bt
P:
	cg = fr
	ch = base.I32_wrap_i64(cN)
Q:
	g = cf
	ci = cg
	az = ch
R:
	fs = m.G1
	if fs == 0 {
		goto S
	}
	aA = ci
T:
	fu = m.G1
	if fu == 0 {
		goto U
	}
	aB = aA
	bf = az
V:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(k == 4) != 0 {
		goto W
	}
	L = bf
X:
	fz = m.G1
	if fz == 0 {
		goto Y
	}
	bg = aB
	ag = L
Z:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(k == 5) != 0 {
		goto aa
	}
	cn = bg
ab:
	fE = m.G1
	if fE == 0 {
		goto ac
	}
	aC = cn
	R = r
ad:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(k == 6) != 0 {
		goto ae
	}
	H = ag
af:
	cr = 0
	if cr < H {
		goto ag
	}
	cs = cr
ah:
	fK = m.G1
	if fK != 0 {
		goto ai
	}
	aD = cs
aj:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(k == 7) != 0 {
		goto ak
	}
	aE = aD
al:
	fO = m.G1
	if fO == 0 {
		goto am
	}
	ct = aE
	cP = e
an:
	bh = ct
	bi = H
	bj = R
	O = cP
g:
	fQ = m.G1
	if fQ == 0 {
		goto ao
	}
	S = bh
	aF = bi
	N = bj
ap:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(k == 8) != 0 {
		goto aq
	}
	T = aF
ar:
	gp = m.G1
	gq = m.G1
	if gq != 0 {
		goto as
	}
	cy = base.B2i32(T&1 == 0)
at:
	if gp|cy != 0 {
		goto au
	}
	ah = T >> 1
av:
	gu = m.G1
	if gu == 0 {
		goto aw
	}
	cB = S
	cR = d
ax:
	aJ = g
	aK = cB
	aL = ah
	aM = N
	aN = O
	aO = cR
c:
	gw = m.G1
	if gw == 0 {
		goto ay
	}
	cC = aJ
	cD = aK
	cE = aL
	cF = aM
	cS = aN
	cT = aO
az:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(k == 10) != 0 {
		goto aA
	}
aB:
	g2 = m.G1
	if g2 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + -64
	cY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	hc = *(*int64)(unsafe.Add(a, uint32(h)+24))
	hd = *(*int64)(unsafe.Add(a, uint32(h)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = cZ
	bw = c0
	U = da
	aP = c1
	aQ = c2
	bx = c3
	ai = c4
	aj = c5
	ak = c6
	aR = c7
	aS = c8
	al = c9
	bp = hc
	bq = hd
	goto l
a:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = D
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = C
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - -64
	m.StepsLeft = b
	return 0
m:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	k = dh
	goto n
o:
	by = m.G0
	bz = by - 16
	m.G0 = bz
	aT = by
	I = bz
	goto p
q:
	V = 0
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	X = 16384
	bB = V
	bC = V
	bD = V
	bE = V
aE:
	du = m.G1
	if du == 2 {
		goto aF
	}
	am = V
aG:
	dB = m.G1
	if dB == 0 {
		goto aH
	}
	Y = bB
	Z = bC
	an = bD
	ao = bE
aI:
	dF = m.G1
	if Y != 0 {
		goto aJ
	}
	bG = 1
aK:
	if bG != 0 {
		goto aL
	}
	aa = X
aM:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(am == 1) != 0 {
		goto aN
	}
	ab = Y
aO:
	dN = m.G1
	if dN == 0 {
		goto aP
	}
	ap = aa
	aV = Z
aQ:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(am == 2) != 0 {
		goto aR
	}
	aW = ap
aS:
	dR = m.G1
	if dR == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d2 = m.G1
	if d2 == 1 {
		s = G
		t = aT
		u = U
		v = aP
		w = aQ
		x = ai
		y = aj
		z = ak
		A = aR
		B = aS
		C = al
		E = bp
		F = bq
		D = 0
		goto a
	}
	c = a1
	goto r
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	dq = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(W)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = dp
	bB = dt
	bC = dq
	bD = dr
	bE = ds
	goto aE
e:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = a0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = ao
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 20
	a1 = 0
	goto d
aF:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	am = dA
	goto aG
aH:
	bF = X + 13
	m.StepsLeft = b - 1
	dC = Fn1448(m, bF)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	dE = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = base.B2i32(dC == 0)
	Z = bF
	an = dD
	ao = dE
	goto aI
aJ:
	bG = dF
	goto aK
aL:
	dG = m.G1
	bH = 0
	if base.B2i32(dG == bH)|base.B2i32(am == bH) != 0 {
		goto aU
	}
	aU = X
aV:
	dJ = m.G1
	if dJ == 0 {
		goto aW
	}
	aa = aU
	goto aM
aU:
	m.StepsLeft = b - 1
	dH = Fn1440(m, an, ao, 5, Z)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		aX = X
		aY = Y
		aZ = Z
		a0 = 0
		goto e
	}
	aU = dH
	goto aV
aW:
	a1 = aU
	goto d
aN:
	m.StepsLeft = b - 1
	dL = Fn1440(m, an, ao, 8197, 20)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dM = m.G1
	if dM == bI {
		aX = aa
		aY = Y
		aZ = Z
		a0 = bI
		goto e
	}
	ab = dL
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(ab+16))) = aa
	ap = aa + 1
	aV = ab + 12
	goto aQ
aR:
	bJ = 1
	m.StepsLeft = b - 1
	dP = Fn1544(m, ap, bJ)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bJ {
		aX = ap
		aY = ab
		aZ = aV
		a0 = 2
		goto e
	}
	aW = dP
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(dS)
	a1 = ab
	goto d
s:
	he = *(*int64)(unsafe.Add(a, uint32(G+16)))
	bK = G + 8
	hf = *(*int64)(unsafe.Add(a, uint32(bK)))
	d4 = *(*int32)(unsafe.Add(a, _consts[38]))
	bL = G + 24
	d5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	aq = d5
	P = d4
	l = bK
	n = bL
	br = he
	bs = hf
	goto t
u:
	if aq != 0 {
		bY = aq
		bZ = U
		f = P
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(G)))
	ar = d7
	goto v
w:
	bM = 0
	d9 = m.G1
	if d9 == 2 {
		goto aX
	}
	as = ar
	a3 = P
	bN = bM
aY:
	eh = m.G1
	if eh == 2 {
		goto aZ
	}
	bO = bM
a0:
	eo = m.G1
	if eo == 0 {
		goto a1
	}
	a4 = bN
a2:
	eq = m.G1
	bP = 0
	if base.B2i32(eq == bP)|base.B2i32(bO == bP) != 0 {
		goto a3
	}
	bR = as
a4:
	et = m.G1
	if et == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bT = 1
	eD = m.G1
	if eD == bT {
		s = G
		t = ar
		u = U
		v = c
		w = P
		x = ai
		y = aj
		z = ak
		A = l
		B = n
		C = al
		E = br
		F = bs
		D = bT
		goto a
	}
	a6 = bS
	goto x
aX:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(a2)))
	ef = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	as = ee
	a3 = ef
	bN = eg
	goto aY
a6:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bQ
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = as
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	bS = 0
	goto h
aZ:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bO = en
	goto a0
a1:
	ep = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = ep
	goto a2
a3:
	bQ = 0
	m.StepsLeft = b - 1
	er = Fn4926(m, a4, as, a3, bQ)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto a6
	}
	bR = er
	goto a4
a5:
	bS = bR
	goto h
y:
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	if a6 != 0 {
		goto a7
	}
	bV = bU
a8:
	bW = bU
	bX = bV
	goto z
a7:
	bV = P
	goto a8
B:
	o = G + 40
	p = c + 12
	q = G + 4
	goto C
D:
	ad = 0
	eH = m.G1
	if eH == 2 {
		goto a9
	}
	J = c
	b0 = ad
	b1 = ad
	b2 = ad
ba:
	eQ = m.G1
	if eQ == 2 {
		goto bb
	}
	a7 = ad
bc:
	eX = m.G1
	if eX == 0 {
		goto bd
	}
	av = b0
	b3 = ad
	a8 = b1
	a9 = b2
be:
	eZ = m.G1
	if eZ == 0 {
		goto bf
	}
	ba = av
	aw = a9
bg:
	e0 = m.G1
	if aw != 0 {
		goto bh
	}
	b6 = 1
bi:
	bb = 0
	e1 = m.G1
	if base.B2i32(e1 == bb)|base.B2i32(a7 == bb) != 0 {
		goto bj
	}
	b7 = bb
bk:
	if b7 != 0 {
		goto bl
	}
	bc = ba
bm:
	e4 = m.G1
	if e4 == 0 {
		goto bn
	}
	b8 = aw
bo:
	b9 = bc
	bd = b8
bp:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(a7 == 1) != 0 {
		goto bq
	}
b:
	fi = m.G1
	if fi == 1 {
		s = K
		t = at
		u = Q
		v = c
		w = f
		x = o
		y = p
		z = r
		A = l
		B = n
		C = q
		E = e
		F = d
		D = 2
		goto a
	}
	goto E
a9:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(au)))
	eN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = eM
	b0 = eN
	b1 = eP
	b2 = eO
	goto ba
i:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = cd
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = J
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a8
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	goto b
bb:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	a7 = eW
	goto bc
bd:
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if ae&8192 == 0 {
		goto b
	}
	if ae&1073745920 == 0 {
		goto b
	}
	if J == 0 {
		goto b
	}
	if J&3 != 0 {
		goto b
	}
	if ae&31 == 27 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(J+8)))
	av = ae
	b3 = base.B2i32(uint32(ae&532676608) < 12582912)
	a8 = eY
	a9 = 1
	goto be
bf:
	if b3 != 0 {
		b9 = av
		bd = a9
		goto bp
	}
	b4 = 127
	b5 = int32(uint32(av)>>22) & b4
	ba = b5
	aw = base.B2i32(b5 != b4)
	goto bg
bh:
	b6 = e0
	goto bi
bj:
	b7 = b6
	goto bk
bl:
	m.StepsLeft = b - 1
	e2 = Fn604(m, J)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		cb = ba
		cc = aw
		cd = 0
		goto i
	}
	bc = e2
	goto bm
bn:
	m.StepsLeft = b - 1
	e5 = Fn611(m, bc)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+12)))
	b8 = e6
	goto bo
bq:
	m.StepsLeft = b - 1
	Fn3975(m, J, a8, 0, bd)
	a = m.M
	b = m.StepsLeft
	ca = 1
	e8 = m.G1
	if e8 == ca {
		cb = b9
		cc = bd
		cd = ca
		goto i
	}
	goto b
F:
	hg = *(*int64)(unsafe.Add(a, uint32(l)))
	ay = base.B2i32(0 <= hg)
	goto G
H:
	if ay == 0 {
		g = K
		ci = ay
		az = 16384
		goto R
	}
	af = base.B2i32(d != 0)
	goto I
J:
	ce = fl
	goto K
L:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(k == 3) != 0 {
		goto br
	}
	be = K
bs:
	fp = m.G1
	if fp == 0 {
		aJ = be
		aK = af
		aL = Q
		aM = r
		aN = e
		aO = d
		goto c
	}
	cf = be
	goto M
br:
	m.StepsLeft = b - 1
	fn = Fn3980(m, c, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		s = K
		t = af
		u = Q
		v = c
		w = f
		x = o
		y = p
		z = r
		A = l
		B = n
		C = q
		E = e
		F = d
		D = 3
		goto a
	}
	be = fn
	goto bs
N:
	cg = af
	ch = Q
	goto Q
O:
	cN = d
	goto P
S:
	ft = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = ft
	goto T
U:
	if aA != 0 {
		bg = aA
		ag = az
		goto Z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	cj = 1
	ck = az<<(uint(cj)%32) | cj
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	aB = fv
	bf = ck
	goto V
W:
	m.StepsLeft = b - 1
	fx = Fn5050(m, aB, f, 2, I)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		s = g
		t = aB
		u = bf
		v = c
		w = f
		x = o
		y = p
		z = r
		A = l
		B = n
		C = q
		E = e
		F = d
		D = 4
		goto a
	}
	L = fx
	goto X
Y:
	cl = *(*int32)(unsafe.Add(a, _consts[39]))
	fA = base.B2i32(f != cl)
	if f != cl {
		bh = fA
		bi = L
		bj = r
		O = e
		goto g
	}
	cm = base.B2i32(L != 2)
	if L != 2 {
		bh = cm
		bi = L
		bj = r
		O = e
		goto g
	}
	aJ = g
	aK = cm
	aL = L
	aM = r
	aN = e
	aO = d
	goto c
aa:
	m.StepsLeft = b - 1
	fC = Fn3980(m, c, 16384)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		s = g
		t = bg
		u = ag
		v = c
		w = f
		x = o
		y = p
		z = r
		A = l
		B = n
		C = q
		E = e
		F = d
		D = 5
		goto a
	}
	cn = fC
	goto ab
ac:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fF = base.B2i32(co&32 == 0)
	if co&32 == 0 {
		goto bt
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)))
	cp = fG
bu:
	aC = cp
	R = fF
	goto ad
bt:
	cp = p
	goto bu
ae:
	cq = 1
	m.StepsLeft = b - 1
	fI = Fn2162(m, cq, g, aC, ag, e)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == cq {
		s = g
		t = aC
		u = ag
		v = c
		w = f
		x = o
		y = p
		z = R
		A = l
		B = n
		C = q
		E = e
		F = d
		D = 6
		goto a
	}
	H = fI
	goto af
ag:
	cs = H
	goto ah
ai:
	aD = aC
	goto aj
ak:
	m.StepsLeft = b - 1
	fM = Fn3980(m, c, aD)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		s = g
		t = aD
		u = H
		v = c
		w = f
		x = o
		y = p
		z = R
		A = l
		B = n
		C = q
		E = e
		F = d
		D = 7
		goto a
	}
	aE = fM
	goto al
am:
	if H < 0 {
		aJ = g
		aK = aE
		aL = H
		aM = R
		aN = e
		aO = d
		goto c
	}
	if H == 0 {
		cC = g
		cD = aE
		cE = H
		cF = R
		cS = e
		cT = d
		goto az
	}
	bu = 0
	fP = base.B2i32(e < bu)
	if e < bu {
		goto bv
	}
	cO = base.I64_extend_i32_u(H)
bw:
	ct = fP
	cP = e + cO
	goto an
bv:
	cO = bu
	goto bw
ao:
	fR = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = c
	fS = *(*int32)(unsafe.Add(a, _consts[40]))
	S = fS
	aF = fR
	N = I + 12
	goto ap
aq:
	fU = m.G1
	if fU == 2 {
		goto bx
	}
	aH = aF
	bk = S
	bl = 1
	bm = N
by:
	f3 = m.G1
	f4 = m.G1
	if f4 == 2 {
		goto bz
	}
	cu = 0
bA:
	if base.B2i32(f3 == 0)|base.B2i32(cu == 0) != 0 {
		goto bB
	}
	cw = aH
bC:
	gd = m.G1
	if gd == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gn = m.G1
	if gn == 1 {
		s = g
		t = S
		u = aF
		v = c
		w = f
		x = o
		y = p
		z = N
		A = l
		B = n
		C = q
		E = O
		F = d
		D = 8
		goto a
	}
	T = cx
	goto ar
bx:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 16
	fY = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = fZ
	bk = f0
	bl = f1
	bm = f2
	goto by
bE:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bm
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 16
	cx = 0
	goto j
bz:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cu = ga
	goto bA
bB:
	cv = 1
	m.StepsLeft = b - 1
	gb = Fn4948(m, aH, bk, bl, bm, cv)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == cv {
		goto bE
	}
	cw = gb
	goto bC
bD:
	cx = cw
	goto j
as:
	cy = S
	goto at
au:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(k == 9) != 0 {
		goto bF
	}
	cz = T
bG:
	ah = cz
	goto av
bF:
	m.StepsLeft = b - 1
	gs = Fn2657(m, T)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		s = g
		t = S
		u = T
		v = c
		w = f
		x = o
		y = p
		z = N
		A = l
		B = n
		C = q
		E = O
		F = d
		D = 9
		goto a
	}
	cz = gs
	goto bG
aw:
	cQ = base.I64_extend_i32_s(ah)
	hh = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cQ + hh
	bv = d - cQ
	cA = *(*int32)(unsafe.Add(a, _consts[39]))
	gv = base.B2i32(f != cA)
	if f != cA {
		K = g
		at = gv
		Q = ah
		r = N
		e = O
		d = bv
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bn != 0 {
		K = g
		at = bn
		Q = ah
		r = N
		e = O
		d = bv
		goto f
	}
	cB = bn
	cR = bv
	goto ax
ay:
	m.G0 = I + 16
	m.StepsLeft = b
	return 2
aA:
	cG = 0
	gy = m.G1
	if gy == 2 {
		goto bH
	}
	cH = cG
bI:
	gF = m.G1
	if gF == 2 {
		goto bJ
	}
	cI = cG
bK:
	gM = m.G1
	if gM == 0 {
		goto bL
	}
	bo = cH
bM:
	gO = m.G1
	cJ = 0
	if base.B2i32(gO == cJ)|base.B2i32(cI == cJ) != 0 {
		goto bN
	}
bO:
	gQ = m.G1
	if gQ == 0 {
		goto bP
	}
bQ:
	g1 = m.G1
	if g1 == 1 {
		s = cC
		t = cD
		u = cE
		v = c
		w = f
		x = o
		y = p
		z = cF
		A = l
		B = n
		C = q
		E = cS
		F = cT
		D = 10
		goto a
	}
	goto aB
bH:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cH = gE
	goto bI
bR:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = cK
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cL = 4
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cL
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = bo
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cL
	goto bQ
bJ:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	cI = gL
	goto bK
bL:
	gN = *(*int32)(unsafe.Add(a, _consts[41]))
	bo = gN
	goto bM
bN:
	cK = 0
	m.StepsLeft = b - 1
	Fn1016(m, bo, 16860395, cK)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		goto bR
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, br, bs, bt, bu, bv, v, bw, bx, by, bz, bA, bB, bC, f, c int32
	var aQ, O, aR, w, z, bD, bE, bF, bG, bH, bI, bJ, g, bK, aS, aT int32
	var aU, e, bL, bM, bN, P, bO, aV, bP, bQ, E, bR, bS, Q, bT, ah int32
	var aW, h, R, bU, F, j, bV, aX, S, A, B, aY, C, ai, bW, aj int32
	var aZ, ak, al, T, a0, a1, am, a2, a3, a4, a5, an, a6, a7, bX, a8 int32
	var a9, ba, ao, bY, U, V, bZ, bb, b0, b1, bc, ap, aq, ar, as, b2 int32
	var b3, W, b4, b5, b6, bd, be, at, au, X, av, b7, b8, Y, Z, b9 int32
	var ca, cb, aw, ax, ay, az, aA, aB, cc, bf, aC, aD, aE, aF, aG, cd int32
	var ce, aa, cf, cg, ch, G, aH, aI, bg, ab, aJ, ci, cj, ac, ad, ck int32
	var cl, cm, bh, cn, bi, co, bj, bk, ae, u, d, af, k, i, cp, bl int32
	var cq, aK, l, cr, cs, ct, H, cu, cv, ag, cw, aL, aM, aN, cx, cy int32
	var I, J, D, K, L, N, cz, bm, aO, bn, bo, bp, bq, cA, cB, aP int32
	var cC, cD, cE, n, o, p, q, r, s, t, cF, cG, cH, cI, cJ, cK int32
	var x, cL, cM, cN int32
	y = 0
	br = m.G1
	if br == 2 {
		goto d
	}
	f = l0
	c = l1
	aQ = y
	O = y
	aR = y
	w = y
	z = y
e:
	bD = m.G1
	if bD == 2 {
		goto f
	}
	g = y
g:
	bK = m.G1
	if bK == 0 {
		goto h
	}
	aU = aQ
	e = aR
i:
	bL = m.G1
	if bL == 0 {
		goto j
	}
	P = aU
k:
	bO = m.G1
	aV = 0
	if base.B2i32(bO == aV)|base.B2i32(g == aV) != 0 {
		goto l
	}
	E = P
m:
	bR = m.G1
	if bR == 0 {
		goto n
	}
	Q = O
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	U = f
	V = c
q:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	bc = U
	ap = V
	aq = E
	ar = Q
	as = z
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	W = bc
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	bd = W
	be = ap
	at = aq
	au = ar
	X = w
	av = as
A:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	Y = bd
	Z = be
C:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	cb = m.G1
	if cb == 0 {
		goto F
	}
	aw = Y
	ax = Z
	ay = at
	az = au
	aA = X
	aB = av
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	bf = aw
	aC = ax
	aD = ay
	aE = az
	aF = aA
	aG = aB
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	aa = bf
K:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	ch = m.G1
	if ch == 0 {
		goto N
	}
	G = aa
	aH = aC
	aI = aD
	bg = aE
	ab = aF
	aJ = aG
O:
	ci = m.G1
	if ci == 0 {
		goto P
	}
	ac = aI
	ad = bg
Q:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	bh = ac
S:
	cn = m.G1
	if cn == 0 {
		goto T
	}
	bj = G
	bk = aJ
U:
	ae = bj
	u = aH
	d = bh
	af = ad
	k = ab
	i = bk
c:
	cp = m.G1
	if cp == 0 {
		goto V
	}
	aK = ae
	l = af
W:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
	H = aK
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	aM = H
	aN = u
aa:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	I = aM
	J = aN
	D = d
	K = l
	L = k
	N = i
b:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	bm = I
	aO = J
	bn = D
	bo = K
	bp = L
	bq = N
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	aP = bm
ag:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+8))
	by = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bw
	c = bC
	aQ = bx
	O = by
	aR = bz
	w = bA
	z = bB
	goto e
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = t
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 28
	m.StepsLeft = b
	return 0
f:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto g
h:
	aS = m.G0
	aT = aS - 48
	m.G0 = aT
	aU = aS
	e = aT
	goto i
j:
	if c != 0 {
		bM = *(*int32)(unsafe.Add(a, uint32(f+40)))
		bN = *(*int32)(unsafe.Add(a, uint32(bM+8)))
		P = bN
		goto k
	}
	I = f
	J = c
	D = 2
	K = O
	L = w
	N = z
	goto b
l:
	m.StepsLeft = b - 1
	bP = Fn1043(m, P, 17112640)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		n = f
		o = c
		p = P
		q = O
		r = w
		s = z
		t = 0
		goto a
	}
	E = bP
	goto m
n:
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	Q = base.B2i32(bS <= c)
	goto o
p:
	if Q != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
		bY = *(*int32)(unsafe.Add(a, _consts[0]))
		U = bY
		V = e + 32
		goto q
	}
	ah = c << 2
	aW = *(*int32)(unsafe.Add(a, uint32(ah+E+4)))
	if aW != 0 {
		I = f
		J = c
		D = aW
		K = ah
		L = w
		N = z
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+40)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = *(*int32)(unsafe.Add(a, uint32(h+16)))
	F = *(*int32)(unsafe.Add(a, uint32(ah+(R+bU))))
	j = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bV = base.B2i32(uint32(j) <= uint32(F))
	if uint32(j) <= uint32(F) {
		bc = f
		ap = c
		aq = bV
		ar = j
		as = h
		goto u
	}
	aX = R + F
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(S)
	A = F + 1
	if uint32(j) <= uint32(A) {
		bd = f
		be = c
		at = S
		au = j
		X = A
		av = h
		goto A
	}
	if S&32 == 0 {
		G = f
		aH = c
		aI = S
		bg = j
		ab = A
		aJ = h
		goto O
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(R+A))))
	aY = B & 1
	if aY != 0 {
		aw = aY
		ax = c
		ay = B
		az = j
		aA = A
		aB = h
		goto G
	}
	if B != 0 {
		goto ak
	}
	C = 9
al:
	ai = A + C
	bW = base.B2i32(uint32(j) < uint32(ai))
	if uint32(j) < uint32(ai) {
		bf = C
		aC = c
		aD = B
		aE = bW
		aF = ai
		aG = h
		goto I
	}
	aj = C - 1
	aZ = 3
	ak = aj & aZ
	if uint32(C-2) < uint32(aZ) {
		goto am
	}
	al = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = al + 4
	if aj&-4 != T {
		al = T
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(T+aX-2)))
	a1 = 16711935
	am = base.I32_rotr(a0&a1, int32(8))
	a2 = am | base.I32_rotr(a0, int32(24))&a1
	if ak == 0 {
		ae = T
		u = c
		d = a2
		af = ak
		k = am
		i = h
		goto c
	}
	a3 = a2
	a4 = am
	a5 = al + 5
ao:
	an = R + (a5 + F) + 1
	a6 = a3
	a7 = ak
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a8 = bX | a6<<8
	a9 = 1
	ba = an + a9
	ao = a7 - a9
	if ao != 0 {
		an = ba
		a6 = a8
		a7 = ao
		goto ap
	}
	ae = ba
	u = c
	d = a8
	af = ao
	k = a4
	i = h
	goto c
ak:
	C = base.I32_ctz(B) + 1
	goto al
am:
	a3 = int32(uint32(B) >> (uint(C) % 32))
	a4 = aj
	a5 = 1
	goto ao
r:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16855076, V)
	a = m.M
	b = m.StepsLeft
	bb = 1
	b0 = m.G1
	if b0 == bb {
		n = U
		o = V
		p = E
		q = Q
		r = w
		s = z
		t = bb
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b3 = *(*int32)(unsafe.Add(a, _consts[42]))
	W = b3
	goto w
x:
	m.StepsLeft = b - 1
	Fn1016(m, W, 16848124, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		n = W
		o = ap
		p = aq
		q = ar
		r = w
		s = as
		t = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = b8
	Z = e + 16
	goto C
D:
	m.StepsLeft = b - 1
	Fn1016(m, Y, 16781640, Z)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = Y
		o = Z
		p = at
		q = au
		r = X
		s = av
		t = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ae = aw
	u = ax
	d = int32(uint32(ay) >> 1)
	af = az
	k = aA
	i = aB
	goto c
J:
	ce = *(*int32)(unsafe.Add(a, _consts[42]))
	aa = ce
	goto K
L:
	m.StepsLeft = b - 1
	Fn1016(m, aa, 16850926, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		n = aa
		o = aC
		p = aD
		q = aE
		r = aF
		s = aG
		t = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cj = *(*int32)(unsafe.Add(a, uint32(aI&31<<2)+uint32(_consts[43])))
	ac = cj
	ad = e + 44
	goto Q
R:
	m.StepsLeft = b - 1
	cl = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, G, ad, ab)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		n = G
		o = aH
		p = ac
		q = ad
		r = ab
		s = aJ
		t = 5
		goto a
	}
	bh = cl
	goto S
T:
	bi = G + 40
	co = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = bi
	bk = co
	goto U
V:
	bl = i + 8
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	aK = bl
	l = cq
	goto W
X:
	m.StepsLeft = b - 1
	cs = Fn1043(m, l, 17112640)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = aK
		o = u
		p = d
		q = l
		r = k
		s = i
		t = 6
		goto a
	}
	H = cs
	goto Y
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if cv <= u {
		bm = H
		aO = u
		bn = d
		bo = l
		bp = k
		bq = i
		goto ae
	}
	ag = u << 2
	*(*int32)(unsafe.Add(a, uint32(ag+H+4))) = d
	cw = base.B2i32(d == 0)
	if d == 0 {
		I = cw
		J = ag
		D = d
		K = l
		L = k
		N = i
		goto b
	}
	aL = d & 3
	if aL != 0 {
		I = aL
		J = ag
		D = d
		K = l
		L = k
		N = i
		goto b
	}
	aM = aL
	aN = ag
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1499(m, l, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = aM
		o = aN
		p = d
		q = l
		r = k
		s = i
		t = 7
		goto a
	}
	goto ac
ad:
	m.G0 = e + 48
	m.StepsLeft = b
	return D
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = cB
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1016(m, aP, 16855076, e)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		n = aP
		o = aO
		p = bn
		q = bo
		r = bp
		s = bq
		t = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, be, bf, bg, bh, bi, c, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, l, h, ah, j, C, f, ai, I, Q, aH int32
	var aj, aI, R, aJ, S, by, bz, bA, bB, bC, bD, bE, n, bF, bG, aK int32
	var bH, T, U, J, bI, aL, aM, ak, al, bJ, bK, bL, bM, bN, am, bO int32
	var bP, an, aN, bQ, bR, bS, bT, bU, bV, bW, ao, bX, bY, aO, D, aP int32
	var bZ, aQ, b0, b1, b2, aR, b3, b4, b5, b6, aS, b7, b8, aT, b9, ca int32
	var cb, cc, cd, ce, ap, cf, cg, ch, aU, ci, g, cj, ck, cl, aV, V int32
	var E, cm, aq, aW, aX, K, W, P, i, cn, X, ar, as, Y, Z, co int32
	var at, cp, cq, F, cr, au, aY, aZ, aa, ab, cs, a0, a1, a2, a3, a4 int32
	var ct, ac, a5, cu, av, cv, a6, p, L, k, N, G, H, cw, a7, a8 int32
	var cx, cy, cz, a9, ba, d, cA, ad, q, cB, cC, cD, cE, O, cF, cG int32
	var cH, cI, cJ, bb, ae, cK, cL, cM, af, cN, ag, cO, cP, cQ, cR, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, cS, cT, cU, r, s, t, u int32
	var v, w, x, y, z, A, B, cV, cW, cX, cY, cZ, c0, e, c1, c2 int32
	var c3 int32
	var c4, bc, bd, aG int64
	o = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	l = l0
	h = l1
	ah = l2
	j = l3
	C = l4
	f = l5
	ai = l6
	I = l7
	Q = o
	aH = o
	aj = o
	aI = o
	R = o
	aJ = o
	S = o
j:
	by = m.G1
	if by == 2 {
		goto k
	}
	n = o
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	T = aH
	U = aI
	J = aJ
n:
	bI = m.G1
	aL = 0
	if base.B2i32(bI == aL)|base.B2i32(n == aL) != 0 {
		goto o
	}
	g = aj
p:
	cj = m.G1
	if cj == 0 {
		goto q
	}
	V = T
	E = U
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	K = Q
	W = V
	P = R
	i = S
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	Y = K
	Z = W
v:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	F = Z
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	aY = P
z:
	aZ = Y
	aa = F
	ab = aY
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	p = C
	L = aZ
	k = aa
	N = g
	G = E
	H = ab
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	a9 = L
G:
	ba = j
	d = a9
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	ad = ba
	q = N
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
L:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
b:
	cE = m.G1
	if cE == 0 {
		goto N
	}
	O = ad
O:
	cF = m.G1
	if cF == 0 {
		goto P
	}
Q:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(n == 4) != 0 {
		goto R
	}
c:
	cI = m.G1
	if cI == 0 {
		goto S
	}
	ae = f
T:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(n == 5) != 0 {
		goto U
	}
	af = ae
V:
	cN = m.G1
	if cN != 0 {
		goto W
	}
	ag = base.B2i32(d == 0)
X:
	cO = m.G1
	if cO == 0 {
		goto Y
	}
Z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 6) != 0 {
		goto aa
	}
d:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	aw = ag
	ax = O
	ay = p
	az = af
	aA = d
	aB = k
	aC = q
	aD = G
	aE = H
	aF = i
f:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(n == 7) != 0 {
		goto ac
	}
ad:
	cU = m.G1
	if cU == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 60
	bi = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = bj
	h = bx
	ah = bk
	j = bl
	C = bm
	f = bn
	ai = bo
	I = bp
	Q = bq
	aH = br
	aj = bs
	aI = bt
	R = bu
	aJ = bv
	S = bw
	goto j
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = A
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 60
	m.StepsLeft = b
	return 0
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	n = bE
	goto l
m:
	bG = m.G0
	aK = bG - 16
	m.G0 = aK
	bH = *(*int32)(unsafe.Add(a, _consts[42]))
	T = bH
	U = 0
	J = aK
	goto n
o:
	aM = 4
	ak = 2
	al = 0
	bJ = m.G1
	if bJ == ak {
		goto af
	}
	an = T
	aN = al
	bc = 0
ag:
	bQ = m.G1
	if bQ == 2 {
		goto ah
	}
	ao = al
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	D = aN
	aP = al
	aG = bc
ak:
	bZ = m.G1
	if bZ == 0 {
		goto al
	}
am:
	b2 = m.G1
	aR = 0
	if base.B2i32(b2 == aR)|base.B2i32(ao == aR) != 0 {
		goto an
	}
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
aq:
	b5 = m.G1
	if b5 == 0 {
		goto ar
	}
as:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(ao == 1) != 0 {
		goto at
	}
au:
	b8 = m.G1
	if b8 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G1
	if ci == 1 {
		r = h
		s = j
		t = C
		u = f
		v = Q
		w = T
		x = aj
		y = U
		z = R
		A = S
		B = 0
		goto a
	}
	g = aU
	goto p
af:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	c4 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = bO
	aN = bP
	bc = c4
	goto ag
h:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aT
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = D
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aG
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aU = 0
	goto g
ah:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ao = bW
	goto ai
aj:
	bY = m.G0
	aO = bY - 16
	m.G0 = aO
	bd = base.I64_extend_i32_u(aM) * base.I64_extend_i32_u(ak)
	D = aO
	aP = base.B2i32(int64(uint64(bd)>>32) == 0)
	aG = bd
	goto ak
al:
	if aP != 0 {
		goto aq
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aQ != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	goto am
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ+552)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+12))))
	if b1&32 != 0 {
		goto as
	}
	goto ax
an:
	m.StepsLeft = b - 1
	Fn1433(m, an, 16781206, D)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aT = 0
		goto h
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.G0 = D + 16
	aU = base.I32_wrap_i64(aG)
	goto g
at:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b7 = m.G1
	if b7 == aS {
		aT = aS
		goto h
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if ck&4 != 0 {
		goto ay
	}
	aV = U
az:
	V = base.B2i32(2147483647 <= uint32(g))
	E = aV
	goto r
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aV = cl
	goto az
s:
	if V != 0 {
		aw = h
		ax = j
		ay = C
		az = f
		aA = Q
		aB = V
		aC = g
		aD = E
		aE = R
		aF = S
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	K = aX
	W = base.B2i32(uint32(aX) < uint32(aW+g))
	P = aW
	i = aq
	goto t
u:
	if W == 0 {
		goto aA
	}
	if uint32(K) < uint32(g) {
		goto aB
	}
	as = K
aC:
	Y = as
	Z = as + 12
	goto v
aA:
	aZ = K
	aa = i
	ab = P
	goto A
aB:
	X = K
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1073741823 <= uint32(X) {
		aw = h
		ax = j
		ay = C
		az = f
		aA = X
		aB = W
		aC = g
		aD = E
		aE = P
		aF = i
		goto f
	}
	ar = X << 1
	if uint32(ar) < uint32(g) {
		X = ar
		goto aD
	}
	as = ar
	goto aC
w:
	at = 1
	m.StepsLeft = b - 1
	cp = Fn1544(m, Z, at)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == at {
		r = h
		s = j
		t = C
		u = f
		v = Y
		w = Z
		x = g
		y = E
		z = P
		A = i
		B = at
		goto a
	}
	F = cp
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(E+32))) = F
	*(*int32)(unsafe.Add(a, uint32(F+8))) = Y
	au = 0
	*(*int32)(unsafe.Add(a, uint32(F+4))) = au
	*(*int32)(unsafe.Add(a, uint32(F))) = au
	aY = au
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = g + ab
	a0 = aa + ab + 12
	if g != 0 {
		goto aE
	}
aF:
	a1 = base.B2i32(f != 0)
	a2 = 1
	a3 = ai >> (uint(a2) % 32)
	a4 = C >> (uint(a2) % 32)
	if I != 0 {
		goto aG
	}
	ac = a3
	a5 = a4
aH:
	cu = *(*int32)(unsafe.Add(a, uint32(l+8)))
	av = cu + 168
	cv = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cv + 1
	if a1|ac&8291 != 0 {
		goto aI
	}
	a6 = ac | 16
aJ:
	p = base.B2i32(32767 < uint32(j))
	L = a6
	k = a0
	N = a5
	G = av
	H = a1
	goto C
aE:
	base.MemoryFill(m, a0, int32(0), g)
	goto aF
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	ac = a3 | 32
	a5 = a4 + ct
	goto aH
aI:
	a6 = ac
	goto aJ
D:
	if p != 0 {
		goto e
	}
	if 8191 < uint32(L) {
		goto e
	}
	if I != 0 {
		goto e
	}
	if !(7 < uint32(N)) {
		a7 = 1
		a8 = j<<17 | L<<4 | N<<(uint(a7)%32)
		ba = a8
		d = a8 | a7
		goto H
	}
e:
	goto E
F:
	m.StepsLeft = b - 1
	cy = Fn4936(m, j, L, N, I)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = h
		s = j
		t = p
		u = f
		v = L
		w = k
		x = N
		y = G
		z = H
		A = i
		B = 2
		goto a
	}
	a9 = cy
	goto G
I:
	ad = base.B2i32(d == 0)
	q = d & 3
	goto J
K:
	if ad != 0 {
		goto b
	}
	if q != 0 {
		goto b
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn1499(m, l, d)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		r = h
		s = ad
		t = p
		u = f
		v = d
		w = k
		x = q
		y = G
		z = H
		A = i
		B = 3
		goto a
	}
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k+4))) = f
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	O = base.B2i32(f == 0)
	goto O
P:
	if O != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1499(m, l, f)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		r = h
		s = O
		t = p
		u = f
		v = d
		w = k
		x = q
		y = G
		z = H
		A = i
		B = 4
		goto a
	}
	goto c
S:
	if d&1 == 0 {
		goto aK
	}
aL:
	bb = 55
aM:
	ae = bb
	goto T
aK:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	if cJ&32 != 0 {
		bb = 56
		goto aM
	}
	goto aL
U:
	m.StepsLeft = b - 1
	cL = Fn2244(m, l, h, ah, ae, 2, k)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		r = h
		s = O
		t = p
		u = ae
		v = d
		w = k
		x = q
		y = G
		z = H
		A = i
		B = 5
		goto a
	}
	af = cL
	goto V
W:
	ag = h
	goto X
Y:
	if ag != 0 {
		goto d
	}
	if q != 0 {
		goto d
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1499(m, l, d)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		r = ag
		s = O
		t = p
		u = af
		v = d
		w = k
		x = q
		y = G
		z = H
		A = i
		B = 6
		goto a
	}
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = J + 12
	m.G0 = J + 16
	m.StepsLeft = b
	return af
ac:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		r = aw
		s = ax
		t = ay
		u = az
		v = aA
		w = aB
		x = aC
		y = aD
		z = aE
		A = aF
		B = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, be, bf, bg, bh, bi, e, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, d, i, c, G, s, ad, av, aw, ax, ay, az, bu, bv, bw int32
	var bx, by, bz, bA, h, bB, bC, aA, aB, bD, ae, t, f, bE, bF, bG int32
	var H, I, J, bH, aC, af, bI, bJ, y, bK, ag, aD, bL, K, j, bM int32
	var bN, aE, bO, L, z, bP, aF, bQ, bR, bS, bT, bU, bV, bW, bX, ah int32
	var bY, bZ, b0, b1, b2, b3, b4, aG, b5, b6, ai, aH, N, b7, aI, b8 int32
	var b9, aJ, ca, cb, cc, cd, ce, cf, aK, cg, ch, ci, cj, ck, aj, aL int32
	var cl, ak, cm, aM, al, O, cn, aN, co, cp, x, cq, aO, am, aP, P int32
	var Q, cr, cs, ct, R, cu, cv, aQ, aR, aS, aT, cw, cx, aU, cy, S int32
	var A, B, C, cz, T, cA, aV, cB, cC, D, cD, an, aW, cE, cF, U int32
	var V, u, W, cG, aX, cH, cI, v, cJ, ao, E, X, cK, cL, cM, aY int32
	var Y, Z, ap, cN, aa, cO, aZ, cP, cQ, F, cR, aq, ar, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, cS, a8, cT, ab, as, a9, at, cU, ba, cV, cW int32
	var ac, cX, bb, bc, bd, cY, au, cZ, k, l, n, o, p, q, r, c0 int32
	var c1, c2, c3, c4, c5, g, c6, c7, c8 int32
	w = 0
	be = m.G1
	if be == 2 {
		goto d
	}
	d = l0
	i = l1
	c = l2
	G = l3
	s = l4
	ad = l5
	av = w
	aw = w
	ax = w
	ay = w
	az = w
e:
	bu = m.G1
	if bu == 2 {
		goto f
	}
	h = w
g:
	bB = m.G1
	if bB == 0 {
		goto h
	}
	ae = av
	t = ax
	f = ay
i:
	bE = m.G1
	if bE == 0 {
		goto j
	}
	H = ae
	I = aw
	J = az
k:
	bH = m.G1
	aC = 0
	if base.B2i32(bH == aC)|base.B2i32(h == aC) != 0 {
		goto l
	}
	y = H
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	K = y
	j = J
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	L = K
	z = I
q:
	bP = m.G1
	if z != 0 {
		goto r
	}
	aF = 1
s:
	if aF != 0 {
		goto t
	}
	al = L
	O = z
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	x = O
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	P = al
	Q = x
y:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	R = P
A:
	cu = m.G1
	if cu == 0 {
		goto B
	}
	aQ = R
C:
	aR = aQ
	aS = Q
	aT = t
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	S = s
	A = aR
	B = aS
	C = aT
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	T = S
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
	D = A
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	U = T
	V = D
	u = B
	W = C
L:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
	v = V
N:
	cJ = m.G1
	if cJ == 0 {
		goto O
	}
	E = U
	X = W
P:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
R:
	cM = m.G1
	if cM == 0 {
		a4 = E
		a5 = v
		a6 = u
		a7 = X
		goto S
	}
	aY = E
	Y = v
	Z = u
	ap = X
T:
	cN = m.G1
	if cN == 0 {
		goto U
	}
	aa = aY
V:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
	F = Z
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	a1 = aa
	a2 = Y
	a3 = ap
Z:
	a4 = a1
	a5 = a2
	a6 = F
	a7 = a3
S:
	cS = m.G1
	if cS == 0 {
		goto aa
	}
	ab = c
	as = a4
	a9 = a5
	at = a6
ab:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 8) != 0 {
		goto ac
	}
	ac = ab
ad:
	cX = m.G1
	if cX == 0 {
		goto ae
	}
af:
	au = at
c:
	cZ = m.G1
	if cZ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 44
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
	br = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bj
	i = bt
	c = bk
	G = bl
	s = bm
	ad = bn
	av = bo
	aw = bp
	ax = bq
	ay = br
	az = bs
	goto e
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = r
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 44
	m.StepsLeft = b
	return 0
f:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	h = bA
	goto g
h:
	bC = m.G0
	aA = bC + -64
	m.G0 = aA
	aB = c + 24
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	ae = bD
	t = aB
	f = aA
	goto i
j:
	if ae != 0 {
		bF = *(*int32)(unsafe.Add(a, uint32(c+20)))
		bG = *(*int32)(unsafe.Add(a, uint32(c)))
		H = bG >> 15
		I = 0
		J = bF
		goto k
	}
	au = 1
	goto c
l:
	af = 0
	m.StepsLeft = b - 1
	bI = Fn2244(m, d, H, J, 40, af, af)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = c
		l = s
		n = H
		o = I
		p = t
		q = J
		r = af
		goto a
	}
	y = bI
	goto m
n:
	ag = i + 12
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aD
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = y
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	K = bL
	j = ag
	goto o
p:
	if K != 0 {
		P = K
		Q = I
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aE = bN + 52
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	L = aE
	z = bO
	goto q
r:
	aF = bP
	goto s
t:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto ah
	}
	ak = L
ai:
	cm = m.G1
	if cm != 0 {
		goto aj
	}
	aM = ak >> 1
ak:
	al = ak
	O = aM
	goto u
ah:
	bR = m.G1
	if bR == 2 {
		goto al
	}
	ah = d
am:
	bY = m.G1
	if bY == 2 {
		goto an
	}
	aG = 0
ao:
	b5 = m.G1
	if b5 == 0 {
		goto ap
	}
	N = ah
aq:
	b7 = m.G1
	aI = 0
	if base.B2i32(b7 == aI)|base.B2i32(aG == aI) != 0 {
		goto ar
	}
	aJ = N
as:
	ca = m.G1
	if ca == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = 1
	cl = m.G1
	if cl == aL {
		k = c
		l = s
		n = L
		o = z
		p = t
		q = j
		r = aL
		goto a
	}
	ak = aj
	goto ai
al:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ah = bX
	goto am
au:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + aK
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = N
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aK
	aj = 0
	goto b
an:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aG = b4
	goto ao
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(b6 - -64)))
	if !(0 <= ai+1073741824) {
		N = ai
		goto aq
	}
	aH = 1
	aj = ai<<(uint(aH)%32) | aH
	goto b
ar:
	m.StepsLeft = b - 1
	b8 = Fn360(m, N)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto au
	}
	aJ = b8
	goto as
at:
	aj = aJ
	goto b
aj:
	aM = z
	goto ak
v:
	aN = 0
	m.StepsLeft = b - 1
	co = Fn2244(m, d, O, -1, 17, aN, aN)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = c
		l = s
		n = al
		o = O
		p = t
		q = j
		r = 2
		goto a
	}
	x = co
	goto w
x:
	aO = i + 12
	am = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = am
	*(*int32)(unsafe.Add(a, uint32(aO))) = x
	aP = am + 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = x
	aR = aP
	aS = x
	aT = am
	goto D
z:
	m.StepsLeft = b - 1
	cs = Fn2254(m, d, i, P, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = c
		l = s
		n = P
		o = Q
		p = t
		q = j
		r = 3
		goto a
	}
	R = cs
	goto A
B:
	cv = base.B2i32(R == 0)
	if R == 0 {
		au = Q
		goto c
	}
	aQ = cv
	goto C
E:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = c + 20
	cy = *(*int32)(unsafe.Add(a, uint32(aU)))
	S = base.B2i32(s == 0)
	A = cy
	B = cx >> 15
	C = aU
	goto F
G:
	if S != 0 {
		aY = S
		Y = A
		Z = B
		ap = C
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 5
	T = f + 32
	goto H
I:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn2247(m, d, B, A, 41, aV, T)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		k = c
		l = T
		n = A
		o = B
		p = C
		q = j
		r = 4
		goto a
	}
	D = cB
	goto J
K:
	an = i + 12
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(an))) = D
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = D
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 5
	U = cF >> 15
	V = cE
	u = an
	W = f + 16
	goto L
M:
	aX = 1
	m.StepsLeft = b - 1
	cH = Fn2247(m, d, U, V, 49, aX, W)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aX {
		k = c
		l = U
		n = V
		o = u
		p = W
		q = j
		r = 5
		goto a
	}
	v = cH
	goto N
O:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = ao
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = v
	E = ad + 3
	X = ao
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2366(m, d, i, c, E)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		k = c
		l = E
		n = v
		o = u
		p = X
		q = j
		r = 6
		goto a
	}
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 5
	aa = f + 48
	goto V
W:
	aZ = 1
	m.StepsLeft = b - 1
	cP = Fn2247(m, d, Z, Y, 49, aZ, aa)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == aZ {
		k = c
		l = aa
		n = Y
		o = Z
		p = ap
		q = j
		r = 7
		goto a
	}
	F = cP
	goto X
Y:
	aq = i + 12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	a0 = ar + 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = F
	a1 = a0
	a2 = aq
	a3 = ar
	goto Z
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	ab = cT
	as = a8 >> 15
	a9 = a8
	at = 1
	goto ab
ac:
	ba = 1
	m.StepsLeft = b - 1
	cV = Fn2247(m, d, as, ab, 73, ba, f)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == ba {
		k = ab
		l = as
		n = a9
		o = at
		p = a7
		q = j
		r = 8
		goto a
	}
	ac = cV
	goto ad
ae:
	bb = i + 12
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(bb))) = ac
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = ac
	bd = G + 28
	cY = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cY + 1
	goto af
ag:
	m.G0 = f - -64
	m.StepsLeft = b
	return au
}
func Fn2531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, dk, dl, dm, dn, do, j, dp, dq, dr, ds, dt, du, dv, dw, bX int32
	var d, r, ai, a2, aj, ak, bY, dx, dy, dz, dA, dB, dC, dD, f, dE int32
	var dF, al, e, dG, dH, dI, bZ, am, an, k, N, dJ, b0, a3, dK, dL int32
	var a4, b1, dM, a5, a6, s, ao, dN, b2, b3, dO, dP, O, dQ, b4, b5 int32
	var b6, dR, dS, b7, b8, a7, ap, a8, a9, ba, aq, b9, ar, as, at, ca int32
	var cb, cc, cd, c, t, au, P, dT, u, dU, g, ce, bb, o, dV, p int32
	var v, dW, cf, dX, h, cg, ch, ci, dY, cj, ck, bc, av, bd, be, bf int32
	var aw, cl, ax, ay, cm, cn, az, dZ, aA, aB, bg, bh, bi, d0, bj, aC int32
	var aD, Q, aE, aF, bk, w, x, l, d1, R, aG, d2, co, d3, d4, d5 int32
	var d6, d7, bl, d8, d9, ea, bm, y, cp, eb, ec, ed, ee, ef, eg, eh int32
	var aH, ei, aI, ej, ek, el, S, em, cq, en, eo, T, ep, bn, bo, eq int32
	var cr, er, es, cs, ct, et, eu, ev, bp, bq, br, ew, ex, ey, ez, eA int32
	var eB, bs, eC, eD, eE, cu, cv, eF, bt, eG, aJ, aK, cw, eH, aL, eI int32
	var cx, eJ, eK, eL, eM, eN, bu, eO, eP, eQ, bv, z, cy, eR, eS, eT int32
	var eU, eV, eW, eX, aM, eY, aN, eZ, e0, e1, U, e2, cz, e3, e4, V int32
	var e5, bw, bx, e6, cA, e7, e8, cB, cC, e9, fa, fb, by, bz, bA, fc int32
	var fd, fe, ff, fg, fh, bB, fi, fj, fk, cD, fl, bC, fm, aO, aP, aQ int32
	var aR, aS, aT, fn, bD, fo, fp, fq, fr, fs, bE, ft, fu, fv, bF, A int32
	var cE, fw, fx, fy, fz, fA, fB, fC, aU, fD, aV, fE, fF, fG, W, fH int32
	var cF, fI, fJ, X, fK, bG, bH, fL, cG, fM, fN, cH, cI, fO, fP, fQ int32
	var bI, bJ, bK, fR, fS, fT, fU, fV, fW, bL, fX, fY, fZ, cJ, f0, bM int32
	var f1, cK, cL, bN, Y, aW, bO, bP, bQ, f2, f3, cM, aX, i, cN, q int32
	var Z, aY, f4, aZ, cO, a0, f5, f6, bR, cP, bS, cQ, cR, cS, cT, cU int32
	var cV, cW, f7, cX, cY, cZ, c0, c1, c2, c3, c4, c5, f8, aa, ab, ac int32
	var B, ad, ae, af, ag, ah, f9, ga, gb, c6, bT, c7, c8, c9, da, db int32
	var dc, dd, gc, de, gd, ge, gf, gg, gh, df, gi, gj, bU, dg, gk, gl int32
	var gm, gn, gp, gq, gr, dh, gs, gt, a1, gu, bV, bW, gv, di, gw, gx int32
	var gy, gz, gA, gB, gC, gD, dj, gE, gF, gG, gH, gI, C, D, E, F int32
	var G, H, I, J, K, gJ, gK, gL, gM, gN, gO, n, gP, gQ, gR int32
	L = 0
	dk = m.G1
	if dk == 2 {
		goto p
	}
	bX = l0
	d = l1
	r = l2
	ai = l3
	a2 = L
	aj = L
	ak = L
	bY = L
q:
	dx = m.G1
	if dx == 2 {
		goto r
	}
	f = L
s:
	dE = m.G1
	if dE == 0 {
		goto t
	}
	al = bX
	e = bY
u:
	dG = m.G1
	if dG == 0 {
		goto v
	}
	am = al
	an = r
	k = ai
	N = a2
w:
	dJ = m.G1
	if dJ == 0 {
		goto x
	}
	a5 = am
	a6 = an
	s = aj
	ao = ak
y:
	dN = m.G1
	b2 = 0
	if base.B2i32(dN == b2)|base.B2i32(f == b2) != 0 {
		goto z
	}
	O = N
A:
	dQ = m.G1
	if dQ == 0 {
		goto B
	}
	cd = a5
	c = a6
	t = O
	au = s
	P = ao
C:
	dT = m.G1
	if dT != 0 {
		goto D
	}
	u = base.B2i32(k&1 == 0)
E:
	dU = m.G1
	if dU == 0 {
		goto F
	}
	aF = u
	bk = k
	w = t
	x = au
	l = P
G:
	d1 = m.G1
	if d1 == 0 {
		goto H
	}
	R = aF
	aG = bk
I:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
	bt = c
K:
	eG = m.G1
	if eG == 0 {
		bN = R
		Y = bt
		aW = aG
		bO = w
		bP = x
		bQ = l
		goto h
	}
	aJ = R
	aK = bt
	cw = aG
L:
	eH = m.G1
	if eH != 0 {
		goto M
	}
	aL = 1
N:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	bC = aK
P:
	fm = m.G1
	if fm == 0 {
		bN = aJ
		Y = bC
		aW = aL
		bO = w
		bP = x
		bQ = l
		goto h
	}
	aO = aJ
	aP = bC
	aQ = aL
	aR = w
	aS = x
	aT = l
i:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	bM = aP
R:
	f1 = m.G1
	if f1 == 0 {
		goto S
	}
	cK = aQ
	cL = aR
T:
	bN = aO
	Y = bM
	aW = cK
	bO = cL
	bP = aS
	bQ = aT
h:
	f2 = m.G1
	if f2 == 0 {
		goto U
	}
	cM = bP
V:
	aX = bN
	i = Y
	cN = aW
	q = bO
	Z = cM
	aY = bQ
W:
	f4 = m.G1
	if f4 == 0 {
		goto X
	}
	cR = aX
	cS = i
	cT = cN
	cU = q
	cV = Z
	cW = aY
Y:
	f7 = m.G1
	if f7 == 0 {
		goto Z
	}
aa:
	cX = cR
	cY = d
	cZ = cS
	c0 = cT
	c1 = cU
	c2 = cV
	c3 = cW
	c4 = e
	c5 = f
ab:
	f8 = m.G1
	if f8 == 0 {
		goto ac
	}
	aa = cX
	ab = cY
	ac = cZ
	B = c0
	ad = c1
	ae = c2
	af = c3
	ag = c4
	ah = c5
b:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(ah == 4) != 0 {
		goto ad
	}
ae:
	gb = m.G1
	if gb == 0 {
		goto af
	}
	c6 = aa
	bT = ab
	c7 = ac
	c8 = B
	c9 = ad
	da = ae
	db = af
	dc = ag
	dd = ah
ag:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(dd == 5) != 0 {
		goto ah
	}
ai:
	gI = m.G1
	if gI == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 32
	do = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	dq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+20))
	du = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = dp
	d = dw
	r = dq
	ai = dr
	a2 = ds
	aj = dt
	ak = du
	bY = dv
	goto q
a:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = K
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = J
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 32
	m.StepsLeft = b
	return 0
r:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	f = dD
	goto s
t:
	dF = *(*int32)(unsafe.Add(a, uint32(r+4)))
	al = base.B2i32(ai == 0)
	e = dF
	goto u
v:
	if al != 0 {
		cR = al
		cS = r
		cT = ai
		cU = a2
		cV = aj
		cW = ak
		goto Y
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	am = base.B2i32(bZ&1 == 0)
	an = bZ
	k = dH
	N = dI
	goto w
x:
	if am != 0 {
		cd = am
		c = an
		t = N
		au = aj
		P = ak
		goto C
	}
	b0 = an >> 1
	a3 = *(*int32)(unsafe.Add(a, uint32(N+224)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	if dK&32 != 0 {
		goto ak
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	a4 = dL
al:
	b1 = b0<<2 + a4
	dM = *(*int32)(unsafe.Add(a, uint32(b1)))
	a5 = b1
	a6 = a4
	s = dM
	ao = b0
	goto y
ak:
	a4 = a3 + 8
	goto al
z:
	b3 = 1
	m.StepsLeft = b - 1
	dO = Fn1441(m, 16, b3)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == b3 {
		C = a5
		D = d
		E = a6
		F = k
		G = N
		H = s
		I = ao
		J = e
		K = 0
		goto a
	}
	O = dO
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(O))) = 8589934594
	b4 = 0
	if k&1 == b4 {
		at = b4
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if b5 < 4 {
		at = 1
		goto j
	}
	b6 = s + 12
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if dR&32 != 0 {
		goto am
	}
	b7 = b6
an:
	b8 = b7 + b5 - 3
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if ap == 0 {
		ar = a7
		as = ap
		goto c
	}
	if a7 != ap {
		ar = a7
		as = ap
		goto c
	}
	a8 = b8 + 1
	a9 = 16865223
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if aq == 0 {
		ar = ba
		as = aq
		goto c
	}
	b9 = 1
	if ba == aq {
		a8 = a8 + b9
		a9 = a9 + b9
		goto ao
	}
	ar = ba
	as = aq
c:
	at = base.B2i32(as-ar != 0)
j:
	ca = 2
	cb = O + 8
	*(*int32)(unsafe.Add(a, uint32(at<<(uint(ca)%32)+cb))) = ao
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(cb+(at^cc)<<(uint(ca)%32)))) = e >> (uint(cc) % 32)
	m.StepsLeft = b
	return 0
am:
	dS = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = dS
	goto an
D:
	u = cd
	goto E
F:
	if u != 0 {
		aA = u
		aB = k
		bg = t
		bh = au
		bi = P
		goto k
	}
	if c == 0 {
		aO = u
		aP = c
		aQ = k
		aR = t
		aS = au
		aT = P
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		aA = u
		aB = k
		bg = t
		bh = g
		bi = P
		goto k
	}
	ce = 8
	bb = *(*int32)(unsafe.Add(a, uint32(t+224)))
	o = bb + ce
	dV = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = 0
	v = c + ce
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dV&8192 != 0 {
		goto aq
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	cf = dW
ar:
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	h = *(*int32)(unsafe.Add(a, uint32(cf+dX<<2)))
	if h == 0 {
		aa = o
		ab = d
		ac = c
		B = h
		ad = p
		ae = g
		af = v
		ag = e
		ah = f
		goto b
	}
	if h&3 != 0 {
		aa = o
		ab = d
		ac = c
		B = h
		ad = p
		ae = g
		af = v
		ag = e
		ah = f
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if cg&31 != 5 {
		aa = o
		ab = d
		ac = c
		B = h
		ad = p
		ae = g
		af = v
		ag = e
		ah = f
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ch < 4 {
		bj = o
		aC = h
		aD = p
		Q = g
		goto l
	}
	ci = h + 12
	if cg&8192 != 0 {
		goto as
	}
	cj = ci
at:
	ck = cj + ch - 3
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if av == 0 {
		ax = bc
		ay = av
		goto d
	}
	if bc != av {
		ax = bc
		ay = av
		goto d
	}
	bd = ck + 1
	be = 16865223
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if aw == 0 {
		ax = bf
		ay = aw
		goto d
	}
	cl = 1
	if bf == aw {
		bd = bd + cl
		be = be + cl
		goto au
	}
	ax = bf
	ay = aw
d:
	cm = ay - ax
	if cm != 0 {
		bj = o
		aC = cm
		aD = p
		Q = g
		goto l
	}
	cn = v + 4
	az = p + 1
	dZ = base.B2i32(g != az)
	if g != az {
		p = az
		v = cn
		goto ap
	}
	aA = o
	aB = dZ
	bg = az
	bh = g
	bi = cn
k:
	if c == 0 {
		aO = aA
		aP = c
		aQ = aB
		aR = bg
		aS = bh
		aT = bi
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = aA
	aC = aB
	aD = -1
	Q = d0
l:
	aE = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(Q) < uint32(aE) {
		aX = bj
		i = c
		cN = aC
		q = aD
		Z = Q
		aY = aE
		goto W
	}
	aF = base.B2i32(aE == 0)
	bk = aC
	w = aD
	x = Q
	l = aE
	goto G
aq:
	cf = o
	goto ar
as:
	dY = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = dY
	goto at
H:
	if aF != 0 {
		aJ = aF
		aK = c
		cw = bk
		goto L
	}
	R = l<<3 + 8
	aG = l << 1
	goto I
J:
	co = 0
	d3 = m.G1
	if d3 == 2 {
		goto av
	}
	bm = c
	y = R
	cp = co
aw:
	eb = m.G1
	if eb == 2 {
		goto ax
	}
	aH = co
ay:
	ei = m.G1
	if ei != 0 {
		goto az
	}
	aI = base.B2i32(y < 0)
aA:
	ej = m.G1
	if ej == 0 {
		goto aB
	}
	S = aI
aC:
	em = m.G1
	cq = 0
	if base.B2i32(em == cq)|base.B2i32(aH == cq) != 0 {
		goto aD
	}
	T = y
aE:
	ep = m.G1
	if ep == 0 {
		goto aF
	}
	bn = T
	bo = S
aG:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aH == 1) != 0 {
		goto aH
	}
aI:
	es = m.G1
	if es == 0 {
		goto aJ
	}
	cs = bn
	ct = bo
aK:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aH == 2) != 0 {
		goto aL
	}
aM:
	ev = m.G1
	if ev == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cv = 1
	eF = m.G1
	if eF == cv {
		C = R
		D = d
		E = c
		F = aG
		G = w
		H = x
		I = l
		J = e
		K = cv
		goto a
	}
	bt = cu
	goto K
av:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = d8
	y = ea
	cp = d9
	goto aw
e:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = br
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bm
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bq
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	cu = 0
	goto m
ax:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aH = eh
	goto ay
az:
	aI = cp
	goto aA
aB:
	if aI != 0 {
		bn = y
		bo = aI
		goto aG
	}
	ek = *(*int32)(unsafe.Add(a, _consts[8]))
	el = *(*int32)(unsafe.Add(a, uint32(ek+552)))
	S = el
	goto aC
aD:
	m.StepsLeft = b - 1
	en = Fn1473(m, S, bm, y)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bp = y
		bq = S
		br = 0
		goto e
	}
	T = en
	goto aE
aF:
	if T == 0 {
		cs = T
		ct = S
		goto aK
	}
	cu = T
	goto m
aH:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	cr = 1
	er = m.G1
	if er == cr {
		bp = bn
		bq = bo
		br = cr
		goto e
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
	eu = m.G1
	if eu == 1 {
		bp = cs
		bq = ct
		br = 2
		goto e
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aL = cw
	goto N
O:
	cx = 0
	eJ = m.G1
	if eJ == 2 {
		goto aO
	}
	bv = aK
	z = 12
	cy = cx
aP:
	eR = m.G1
	if eR == 2 {
		goto aQ
	}
	aM = cx
aR:
	eY = m.G1
	if eY != 0 {
		goto aS
	}
	aN = base.B2i32(z < 0)
aT:
	eZ = m.G1
	if eZ == 0 {
		goto aU
	}
	U = aN
aV:
	e2 = m.G1
	cz = 0
	if base.B2i32(e2 == cz)|base.B2i32(aM == cz) != 0 {
		goto aW
	}
	V = z
aX:
	e5 = m.G1
	if e5 == 0 {
		goto aY
	}
	bw = V
	bx = U
aZ:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(aM == 1) != 0 {
		goto a0
	}
a1:
	e8 = m.G1
	if e8 == 0 {
		goto a2
	}
	cB = bw
	cC = bx
a3:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(aM == 2) != 0 {
		goto a4
	}
a5:
	fb = m.G1
	if fb == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fl = m.G1
	if fl == 1 {
		C = aJ
		D = d
		E = aK
		F = aL
		G = w
		H = x
		I = l
		J = e
		K = 2
		goto a
	}
	bC = cD
	goto P
aO:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 12
	eN = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bu)))
	eP = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = eO
	z = eQ
	cy = eP
	goto aP
f:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = bA
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bv
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bz
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 12
	cD = 0
	goto n
aQ:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aM = eX
	goto aR
aS:
	aN = cy
	goto aT
aU:
	if aN != 0 {
		bw = z
		bx = aN
		goto aZ
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[8]))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+552)))
	U = e1
	goto aV
aW:
	m.StepsLeft = b - 1
	e3 = Fn1473(m, U, bv, z)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		by = z
		bz = U
		bA = 0
		goto f
	}
	V = e3
	goto aX
aY:
	if V == 0 {
		cB = V
		cC = U
		goto a3
	}
	cD = V
	goto n
a0:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	cA = 1
	e7 = m.G1
	if e7 == cA {
		by = bw
		bz = bx
		bA = cA
		goto f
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
	fa = m.G1
	if fa == 1 {
		by = cB
		bz = cC
		bA = 2
		goto f
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bD = 0
	fo = m.G1
	if fo == 2 {
		goto a7
	}
	bF = bD
	A = 12
	cE = bD
a8:
	fw = m.G1
	if fw == 2 {
		goto a9
	}
	aU = bD
ba:
	fD = m.G1
	if fD != 0 {
		goto bb
	}
	aV = base.B2i32(A < 0)
bc:
	fE = m.G1
	if fE == 0 {
		goto bd
	}
	W = aV
be:
	fH = m.G1
	cF = 0
	if base.B2i32(fH == cF)|base.B2i32(aU == cF) != 0 {
		goto bf
	}
	X = A
bg:
	fK = m.G1
	if fK == 0 {
		goto bh
	}
	bG = X
	bH = W
bi:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aU == 1) != 0 {
		goto bj
	}
bk:
	fN = m.G1
	if fN == 0 {
		goto bl
	}
	cH = bG
	cI = bH
bm:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(aU == 2) != 0 {
		goto bn
	}
bo:
	fQ = m.G1
	if fQ == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f0 = m.G1
	if f0 == 1 {
		C = aO
		D = d
		E = aP
		F = aQ
		G = aR
		H = aS
		I = aT
		J = e
		K = 3
		goto a
	}
	bM = cJ
	goto R
a7:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bE)))
	fu = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = ft
	A = fv
	cE = fu
	goto a8
g:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = bK
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bF
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bJ
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 12
	cJ = 0
	goto o
a9:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aU = fC
	goto ba
bb:
	aV = cE
	goto bc
bd:
	if aV != 0 {
		bG = A
		bH = aV
		goto bi
	}
	fF = *(*int32)(unsafe.Add(a, _consts[8]))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+552)))
	W = fG
	goto be
bf:
	m.StepsLeft = b - 1
	fI = Fn1473(m, W, bF, A)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bI = A
		bJ = W
		bK = 0
		goto g
	}
	X = fI
	goto bg
bh:
	if X == 0 {
		cH = X
		cI = W
		goto bm
	}
	cJ = X
	goto o
bj:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fM = m.G1
	if fM == cG {
		bI = bG
		bJ = bH
		bK = cG
		goto g
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		bI = cH
		bJ = cI
		bK = 2
		goto g
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	cK = 1
	cL = -1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = aW
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	cM = f3
	goto V
X:
	aZ = i + 8
	cO = 1
	a0 = e >> (uint(cO) % 32)
	*(*int32)(unsafe.Add(a, uint32(aZ+Z<<2))) = a0
	f5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f5 + cO
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if q < 0 {
		cX = aX
		cY = d
		cZ = i
		c0 = aZ
		c1 = q
		c2 = Z
		c3 = aY
		c4 = a0
		c5 = f
		goto ab
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = f6 + (q ^ -1)
	if 1073741824 <= uint32(bR) {
		c6 = aX
		bT = bR
		c7 = i
		c8 = aZ
		c9 = q
		da = Z
		db = aY
		dc = a0
		dd = f
		goto ag
	}
	cP = 2
	bS = aZ + q<<(uint(cP)%32)
	cQ = bR << (uint(cP) % 32)
	if cQ != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(bS))) = a0
	m.StepsLeft = b
	return 0
bq:
	base.MemoryCopy(m, bS+4, bS, cQ)
	goto br
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto aa
ac:
	m.StepsLeft = b
	return 0
ad:
	m.StepsLeft = b - 1
	Fn1019(m, B, 5)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		C = aa
		D = ab
		E = ac
		F = B
		G = ad
		H = ae
		I = af
		J = ag
		K = 4
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	de = 0
	gd = m.G1
	if gd == 2 {
		goto bs
	}
	bU = 4
	dg = de
bt:
	gk = m.G1
	if gk == 2 {
		goto bu
	}
	dh = de
bv:
	gs = m.G1
	if gs == 0 {
		goto bw
	}
	bV = bU
	bW = dg
bx:
	gv = m.G1
	di = 0
	if base.B2i32(gv == di)|base.B2i32(dh == di) != 0 {
		goto by
	}
bz:
	gx = m.G1
	if gx == 0 {
		goto bA
	}
bB:
	gH = m.G1
	if gH == 1 {
		C = c6
		D = bT
		E = c7
		F = c8
		G = c9
		H = da
		I = db
		J = dc
		K = 5
		goto a
	}
	goto ai
bs:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(df)))
	gj = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bU = gi
	dg = gj
	goto bt
bC:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bV
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = bW
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	goto bB
bu:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	dh = gr
	goto bv
bw:
	gt = m.G0
	a1 = gt - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1))) = bU
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bT
	gu = *(*int32)(unsafe.Add(a, _consts[25]))
	bV = gu
	bW = a1
	goto bx
by:
	m.StepsLeft = b - 1
	Fn1016(m, bV, 16898163, bW)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bC
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2811(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bq, br, bs, bt, bu, Q, bv, bw, bx, by, d, e, aC, aD, bz int32
	var bA, bB, bC, bD, bE, bF, x, bG, bH, aE, D, E, bI, F, aF, bJ int32
	var aG, R, bK, aH, bL, bM, bN, bO, bP, aj, bQ, bR, bS, G, aI, f int32
	var bT, bU, bV, bW, bX, bY, bZ, aJ, b0, b1, S, b2, aK, b3, b4, b5 int32
	var b6, r, T, b7, aL, U, b8, ak, h, aM, b9, ca, aN, cb, H, cc int32
	var aO, aP, aQ, aR, V, cd, aS, ce, aT, cf, cg, al, aU, aV, ch, ci int32
	var am, aW, aX, cj, ck, aY, cl, cm, aZ, cn, a0, co, cp, an, a1, cq int32
	var cr, ao, cs, a2, ct, cu, cv, cw, cx, y, cy, cz, cA, cB, cC, cD int32
	var g, a3, a4, s, t, z, cE, cF, cG, cH, cI, cJ, cK, W, cL, cM int32
	var a5, I, u, cN, X, a6, cO, Y, J, k, cP, a7, cQ, cR, l, cS int32
	var cT, cU, A, v, cV, cW, a8, cX, cY, Z, a9, n, o, p, q, cZ int32
	var i, ba, bb, bc, c0, c1, ap, bd, be, c2, c3, bf, bg, c4, aa, b int32
	var c5, c6, c7, aq, ar, as, at, au, c8, c9, da, db, dc, dd, B, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, av, do, dp, dq, dr, ds, bh int32
	var dt, du, ab, dv, dw, dx, dy, dz, C, dA, dB, ac, dC, ad, dD, dE int32
	var dF, dG, dH, ae, dI, dJ, dK, dL, w, bi, bj, bk, dM, dN, dO, dP int32
	var dQ, dR, dS, bl, dT, dU, aw, bm, K, dV, dW, ax, af, ay, az, dX int32
	var bn, dY, dZ, ag, d0, bo, d1, d2, aA, d3, d4, d5, d6, d7, d8, ah int32
	var d9, ea, eb, bp, ec, aB, ed, ee, ef, eg, L, N, O, P, eh, ei int32
	var ej, ek, el, em, ai, en, eo, ep int32
	_ = cW
	j = 0
	bq = m.G1
	if bq == 2 {
		goto r
	}
	d = l0
	e = l1
	aC = j
	aD = j
s:
	bz = m.G1
	if bz == 2 {
		goto t
	}
	x = j
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	D = aC
	E = aD
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	R = D
y:
	bK = m.G1
	aH = 0
	if base.B2i32(bK == aH)|base.B2i32(x == aH) != 0 {
		goto z
	}
A:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(x == 1) != 0 {
		goto B
	}
C:
	du = m.G1
	if du != 0 {
		goto D
	}
	ab = base.B2i32(e == 0)
E:
	dv = m.G1
	if dv == 0 {
		goto F
	}
G:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(x == 2) != 0 {
		goto H
	}
d:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	C = ab
e:
	dA = m.G1
	if dA == 0 {
		goto J
	}
	ac = e
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(x == 3) != 0 {
		goto L
	}
	aB = d
M:
	ed = m.G1
	if ed == 0 {
		goto N
	}
O:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(x == 4) != 0 {
		goto P
	}
Q:
	eg = m.G1
	if eg == 0 {
		goto R
	}
	m.StepsLeft = c
	return
r:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	by = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	d = bv
	e = by
	aC = bw
	aD = bx
	goto s
c:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = P
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = E
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	m.StepsLeft = c
	return
t:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	x = bF
	goto u
v:
	bH = m.G0
	aE = bH - 16
	m.G0 = aE
	D = base.B2i32(d == 0)
	E = aE
	goto w
x:
	if D != 0 {
		C = D
		goto e
	}
	if d&3 != 0 {
		C = D
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&31 == 27 {
		C = F
		goto e
	}
	if F&2048 != 0 {
		C = F
		goto e
	}
	aF = F & -3104
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = bJ&1055 | aF
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	R = aG
	goto y
z:
	bL = m.G1
	if bL == 2 {
		goto S
	}
	G = e
	aI = j
	f = d
T:
	bT = m.G1
	if bT == 2 {
		goto U
	}
	aJ = j
V:
	b0 = m.G1
	if b0 == 0 {
		goto W
	}
	ao = aI
X:
	cs = m.G1
	a2 = 0
	if base.B2i32(cs == a2)|base.B2i32(aJ == a2) != 0 {
		goto Y
	}
i:
	dr = m.G1
	if dr == 1 {
		L = d
		N = e
		O = R
		P = 0
		goto c
	}
	goto A
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	bR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	G = bR
	aI = bS
	f = bQ
	goto T
Z:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(av))) = f
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ao
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	goto i
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aJ = bZ
	goto V
W:
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	S = *(*int32)(unsafe.Add(a, uint32(b1+552)))
	b2 = *(*int32)(unsafe.Add(a, uint32(G&-65536)))
	aK = G & 65535
	b3 = base.I32_div_u_s(aK, int32(640))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+b3<<2+44)))
	b5 = base.I32_div_u_s(aK, int32(20))
	if int32(uint32(b4)>>(uint(b5)%32))&1 != 0 {
		goto aa
	}
ab:
	ao = S
	goto X
aa:
	b6 = m.G0
	r = b6 - 16
	m.G0 = r
	T = f & -65536
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	aL = f & 65535
	U = base.I32_div_u_s(aL, int32(640))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+U<<2+44)))
	ak = base.I32_div_u_s(aL, int32(20))
	h = int32(1) << (uint(ak) % 32)
	if b8&h != 0 {
		goto j
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aM
	b9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if b9 == aM {
		goto ac
	}
	aN = 0
ad:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cb&32 != 0 {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	cn = base.I32_div_u_s(f&65535, int32(320))
	a0 = aZ + cn<<2 + 2516
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = co & int32(int64(int32(3)<<(uint(ak<<1)%32))^int64(int32(-1)))
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cp & -33
	an = aZ
k:
	a1 = an + U<<2 + 44
	cq = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = int32(int64(cq) | int64(h))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aN
	cr = *(*int32)(unsafe.Add(a, _consts[22]))
	if cr != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn5342(m, r+12)
	a = m.M
	c = m.StepsLeft
j:
	m.G0 = r + 16
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn5340(m, r+8)
	a = m.M
	c = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aN = ca
	goto ad
ae:
	H = *(*int32)(unsafe.Add(a, uint32(T)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(S+13))))
	if cc&8 != 0 {
		goto l
	}
	aO = H + U<<2 + 1692
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP&h == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP & int32(int64(h)^int64(int32(-1)))
l:
	aQ = 2
	aR = H + U<<(uint(aQ)%32)
	V = aR + 868
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	aS = -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cd & int32(int64(h)^int64(aS))
	ce = base.I32_div_u_s(f&65535, int32(320))
	aT = H + ce<<(uint(aQ)%32) + 2516
	cf = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cf & int32(int64(int32(3)<<(uint(ak<<1)%32))^int64(aS))
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cg & -33
	al = aR + 456
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if aU&h != 0 {
		goto af
	}
	am = aU
ag:
	if am&h == 0 {
		goto ah
	}
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if aW&h != 0 {
		an = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = int32(int64(aW) | int64(h))
	aX = H + 12
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ck = cj | 4
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(ck)
	aY = S + 616
	cl = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cl + 1
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	an = cm
	goto k
af:
	aV = S + 624
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ch - 1
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	am = ci
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(am) | int64(h))
	goto ai
Y:
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	g = G
	a3 = j
	a4 = j
	s = ao
	t = f
	z = j
ak:
	cE = m.G1
	if cE == 2 {
		goto al
	}
	W = j
am:
	cL = m.G1
	if cL == 0 {
		goto an
	}
	I = a3
	u = a4
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	Y = I
	J = s
	k = z
aq:
	cP = m.G1
	a7 = 0
	if base.B2i32(cP == a7)|base.B2i32(W == a7) != 0 {
		goto ar
	}
	l = Y
as:
	cS = m.G1
	if cS == 0 {
		goto at
	}
	A = g
	v = J
au:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(W == 1) != 0 {
		goto av
	}
aw:
	cY = m.G1
	if cY == 0 {
		goto ax
	}
	a9 = A
ay:
	n = a9
	o = l
	p = v
	q = k
b:
	cZ = m.G1
	if cZ == 0 {
		goto az
	}
	i = n
	ba = o
	bb = p
	bc = q
aA:
	c0 = m.G1
	if c0 == 0 {
		goto aB
	}
aC:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(W == 2) != 0 {
		goto aD
	}
aE:
	c7 = m.G1
	if c7 == 0 {
		goto aF
	}
m:
	dh = m.G1
	if dh == 1 {
		goto Z
	}
	goto i
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g = cD
	a3 = cz
	a4 = cA
	s = cy
	t = cC
	z = cB
	goto ak
h:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = au
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = at
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	goto m
al:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	W = cK
	goto am
an:
	cM = m.G0
	a5 = cM - 16
	m.G0 = a5
	I = base.B2i32(g == 0)
	u = a5
	goto ao
ap:
	if I != 0 {
		n = g
		o = I
		p = s
		q = z
		goto b
	}
	if g&3 != 0 {
		n = g
		o = I
		p = s
		q = z
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X&31 == 27 {
		n = g
		o = X
		p = s
		q = z
		goto b
	}
	if X&128 == 0 {
		n = g
		o = X
		p = s
		q = z
		goto b
	}
	a6 = s + 464
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = cO
	J = a6
	k = u + 12
	goto aq
ar:
	m.StepsLeft = c - 1
	cQ = Fn3944(m, Y, g, k)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aq = g
		ar = Y
		as = J
		at = k
		au = 0
		goto h
	}
	l = cQ
	goto as
at:
	if l == 0 {
		i = g
		ba = l
		bb = J
		bc = k
		goto aA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	cU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	A = cU
	v = cT
	goto au
av:
	m.StepsLeft = c - 1
	cW = Fn3947(m, v, t, A)
	a = m.M
	c = m.StepsLeft
	a8 = 1
	cX = m.G1
	if cX == a8 {
		aq = A
		ar = l
		as = v
		at = k
		au = a8
		goto h
	}
	goto aw
ax:
	if t == 0 {
		n = A
		o = l
		p = v
		q = k
		goto b
	}
	if t&3 != 0 {
		n = A
		o = l
		p = v
		q = k
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if Z&31 == 27 {
		n = Z
		o = l
		p = v
		q = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z | 128
	a9 = Z
	goto ay
az:
	m.G0 = u + 16
	goto m
aB:
	if i == 0 {
		goto n
	}
	if i&3 != 0 {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = c1 & 31
aG:
	switch bd {
	case 0:
		aa = 16877528
		goto f
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto aM
	case 7:
		goto aN
	case 8:
		goto aO
	case 9:
		goto aP
	case 10:
		goto aQ
	case 11:
		goto aR
	case 12:
		goto aS
	case 13:
		goto aT
	case 14:
		goto aU
	case 15:
		goto aV
	default:
	case 17:
		goto aW
	case 18:
		goto aX
	case 19:
		goto aY
	case 20:
		goto aZ
	case 21:
		goto a0
	case 22:
		goto a1
	case 26:
		goto a2
	case 28:
		goto a3
	case 29:
		goto a4
	case 30:
		goto a5
	}
	b = 16815667
a:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	goto aC
f:
	b = aa
	goto a
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[46])))
	aa = c4
	goto f
n:
	ap = base.I32_rotl(i, int32(31))
	if base.B2i32(uint32(ap) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ap)%32))&1) != 0 {
		goto a6
	}
	bd = i&1 | 20
	goto aG
aS:
	be = 16884055
	if i == 0 {
		aa = be
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 2 < uint32(c2-1) {
		aa = be
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(c3)))
	if bf != 0 {
		goto a7
	}
	bg = 16884055
a8:
	b = bg
	goto a
a4:
	b = 16878078
	goto a
a5:
	b = 16882896
	goto a
a3:
	b = 16870844
	goto a
a2:
	b = 16872727
	goto a
a1:
	b = 16876676
	goto a
a0:
	b = 16874004
	goto a
aZ:
	b = 16874114
	goto a
aY:
	b = 16877245
	goto a
aX:
	b = 16877065
	goto a
aW:
	b = 16874449
	goto a
aV:
	b = 16875018
	goto a
aU:
	b = 16868700
	goto a
aT:
	b = 16875593
	goto a
aR:
	b = 16877853
	goto a
aQ:
	b = 16874013
	goto a
aP:
	b = 16870322
	goto a
aO:
	b = 16875545
	goto a
aN:
	b = 16868561
	goto a
aM:
	b = 16872547
	goto a
aL:
	b = 16876164
	goto a
aK:
	b = 16870347
	goto a
aJ:
	b = 16877780
	goto a
aI:
	b = 16870799
	goto a
aH:
	b = 16870331
	goto a
a7:
	bg = bf
	goto a8
aD:
	m.StepsLeft = c - 1
	Fn1035(m, 16802981, u)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aq = i
		ar = ba
		as = bb
		at = bc
		au = 2
		goto h
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = c - 1
	Fn4821(m, d, e)
	a = m.M
	c = m.StepsLeft
	bh = 1
	dt = m.G1
	if dt == bh {
		L = d
		N = e
		O = R
		P = bh
		goto c
	}
	goto C
D:
	ab = R
	goto E
F:
	if ab != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if dw&31 != 1 {
		goto d
	}
	goto G
H:
	m.StepsLeft = c - 1
	Fn2807(m, d, e)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		L = d
		N = e
		O = ab
		P = 2
		goto c
	}
	goto d
I:
	m.G0 = E + 16
	m.StepsLeft = c
	return
J:
	dB = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = dB
	goto K
L:
	ad = 0
	dD = m.G1
	if dD == 2 {
		goto a9
	}
	w = d
	bi = ad
	bj = ad
	bk = ad
ba:
	dM = m.G1
	if dM == 2 {
		goto bb
	}
	bl = ad
bc:
	dT = m.G1
	if dT == 0 {
		goto bd
	}
	ax = w
	af = bi
	ay = bj
	az = bk
be:
	dX = m.G1
	bn = 0
	if base.B2i32(dX == bn)|base.B2i32(bl == bn) != 0 {
		goto bf
	}
	ag = af
bg:
	d0 = m.G1
	if d0 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ec = m.G1
	if ec == 1 {
		L = d
		N = ac
		O = C
		P = 3
		goto c
	}
	aB = bp
	goto M
a9:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	w = dI
	bi = dJ
	bj = dL
	bk = dK
	goto ba
bi:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ax
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ay
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	bp = 0
	goto o
bb:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bl = dS
	goto bc
bd:
	dU = m.G0
	aw = dU - 16
	m.G0 = aw
	if w == 0 {
		goto p
	}
	if w&3 != 0 {
		goto p
	}
	K = w + 4
g:
	dV = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = c - 1
	dW = Fn2805(m, dV)
	a = m.M
	c = m.StepsLeft
	ax = 0
	af = dW
	ay = aw + 15
	az = aw
	goto be
p:
	switch w {
	case 0:
		K = 17863916
		goto g
	default:
	case 2:
		goto bj
	case 6:
		goto bk
	}
	if w&1 != 0 {
		goto bl
	}
	bm = 17865128
bm:
	K = bm
	goto g
bk:
	K = 17863912
	goto g
bj:
	K = 17863908
	goto g
bl:
	bm = 17863836
	goto bm
bf:
	m.StepsLeft = c - 1
	dY = Fn4764(m, af, ay, 2766)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto bi
	}
	ag = dY
	goto bg
bh:
	if ag == 2 {
		aA = ax
		goto q
	}
	bo = ag + 12
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if d1&32 == 0 {
		aA = bo
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	aA = d2
q:
	m.G0 = az + 16
	bp = aA
	goto o
N:
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	goto O
P:
	m.StepsLeft = c - 1
	Fn1016(m, ac, 16857403, E)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		L = aB
		N = ac
		O = C
		P = 4
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, cd, ce, cf, cg, ch, z, ci, cj, ck, cl, cm, cn, S, c, s int32
	var a8, ac, J, co, cp, cq, cr, cs, ct, cu, f, cv, ad, cw, K, cx int32
	var a9, cy, cz, cA, cB, cC, cD, cE, ae, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, ba, cN, cO, bb, cP, cQ, cR, cS, cT, cU, bc, cV, cW, cX, cY int32
	var cZ, bd, c0, T, c1, aw, c2, c3, af, ax, c4, be, c5, c6, u, ay int32
	var az, c7, bf, bg, U, A, c8, bh, aA, bi, c9, bj, da, db, bk, bl int32
	var aB, aC, aD, dc, aE, dd, de, df, dg, dh, aF, di, dj, aG, aH, dk int32
	var dl, dm, dn, do, dp, dq, aI, dr, bm, ds, dt, t, du, aJ, dv, ag int32
	var dw, dx, aK, ah, ai, aL, dy, bn, aj, bo, bp, aM, dz, bq, dA, dB int32
	var br, bs, bt, dC, dD, dE, dF, dG, dH, aN, dI, dJ, dK, L, dL, aO int32
	var dM, g, V, aP, dN, bu, bv, dO, bw, aQ, d, dP, bx, by, aR, dQ int32
	var dR, dS, aS, dT, W, aT, dU, bz, X, B, dV, dW, dX, ak, dY, dZ int32
	var d0, q, d1, d2, d3, r, d4, d5, bA, bB, bC, aU, p, d6, bD, bE int32
	var d7, d8, d9, ea, eb, bF, ec, ed, C, bG, ee, ef, eg, eh, ei, ej int32
	var ek, aV, el, aW, em, en, al, eo, bH, ep, eq, aX, er, es, am, et int32
	var bI, eu, ev, aY, ew, ex, bJ, bK, bL, ey, ez, eA, eB, eC, eD, bM int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, an, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, bN, eY, eZ, bO, e0, e1, e2, e3, e4, e5, bP int32
	var e6, e7, e8, e9, fa, bQ, fb, y, fc, fd, bR, bS, fe, ff, fg, aZ int32
	var fh, Y, fi, bT, fj, fk, fl, ao, fm, bU, bV, fn, fo, fp, fq, fr int32
	var bW, fs, ft, D, bX, fu, fv, fw, fx, fy, fz, fA, a0, fB, a1, fC int32
	var fD, ap, fE, bY, fF, fG, a2, fH, fI, aq, fJ, bZ, fK, fL, a3, fM int32
	var fN, b0, b1, b2, fO, fP, fQ, fR, fS, fT, b3, fU, fV, fW, fX, fY int32
	var v, fZ, f0, f1, f2, E, f3, f4, f5, w, f6, f7, f8, b4, b5, N int32
	var O, F, P, Q, f9, Z, ar, aa, as, at, ga, a4, gb, gc, gd, ge int32
	var gf, b6, gg, gh, b7, b8, gi, gj, gk, gl, gm, gn, gp, b9, gq, gr int32
	var G, ca, gs, gt, a5, a6, gu, cb, gv, gw, gx, gy, gz, gA, gB, gC int32
	var cc, gD, gE, gF, gG, gH, h, i, j, k, l, n, gI, gJ, gK, gL int32
	var gM, gN, H, gO, gP, gQ int32
	var gR, I, x, au, gS, a7, e, R, av, o float64
	ab = 0
	cd = m.G1
	if cd == 2 {
		goto v
	}
	S = l0
	c = l1
	s = l2
	a8 = ab
	ac = ab
	J = ab
	I = float64(0)
w:
	co = m.G1
	if co == 2 {
		goto x
	}
	f = ab
y:
	cv = m.G1
	if cv != 0 {
		goto z
	}
	ad = base.B2i32(c == 0)
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	K = ad
C:
	cx = m.G1
	a9 = 0
	if base.B2i32(cx == a9)|base.B2i32(f == a9) != 0 {
		goto D
	}
	T = S
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	af = T
	ax = ac
G:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	u = af
	ay = K
	az = ax
f:
	c7 = m.G1
	if c7 == 0 {
		goto K
	}
	U = ay
	A = az
L:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	aB = u
	aC = U
	aD = J
	au = I
N:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	aO = aB
P:
	dM = m.G1
	if dM == 0 {
		goto Q
	}
	g = aO
	V = aC
	aP = aD
	e = au
g:
	dN = m.G1
	if dN == 0 {
		goto R
	}
	aQ = V
	d = aP
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	aR = aQ
U:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	aS = g
W:
	dT = m.G1
	if dT == 0 {
		goto X
	}
	W = aS
	aT = aR
h:
	dU = m.G1
	if dU == 0 {
		goto Y
	}
	X = aT
	B = A
Z:
	dV = m.G1
	if dV == 0 {
		goto aa
	}
	ak = W
ab:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
ad:
	d0 = m.G1
	if d0 == 0 {
		goto ae
	}
	q = ak
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
	r = X
ah:
	d4 = m.G1
	if d4 == 0 {
		goto ai
	}
	p = B
aj:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 6) != 0 {
		goto ak
	}
al:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
	y = r
an:
	fc = m.G1
	fd = m.G1
	if fd != 0 {
		goto ao
	}
	bR = base.B2i32(y == 2)
ap:
	if bR != 0 {
		goto aq
	}
	bS = 1
ar:
	if bS != 0 {
		goto as
	}
	Y = q
at:
	fi = m.G1
	if s != 0 {
		goto au
	}
	bT = 1
av:
	if bT != 0 {
		goto aw
	}
	v = Y
ax:
	fZ = m.G1
	if fZ == 0 {
		goto ay
	}
	E = c
az:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
	w = y
aB:
	f6 = m.G1
	if f6 == 0 {
		goto aC
	}
	b5 = v
aD:
	N = b5
	O = E
	F = w
	P = p
	Q = d
	R = e
c:
	f9 = m.G1
	if f9 == 0 {
		goto aE
	}
	Z = N
	ar = O
	aa = F
	as = P
	at = Q
	av = R
e:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 12) != 0 {
		goto aF
	}
aG:
	gH = m.G1
	if gH == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 32
	ch = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+16))
	gR = *(*float64)(unsafe.Add(a, uint32(z)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	S = ci
	c = cn
	s = cj
	a8 = ck
	ac = cl
	J = cm
	I = gR
	goto w
a:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = n
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(H)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = l
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 32
	m.StepsLeft = b
	return 0
x:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	f = cu
	goto y
z:
	ad = a8
	goto A
B:
	if ad != 0 {
		u = S
		ay = ad
		az = ac
		goto f
	}
	K = 2
	goto C
D:
	cy = m.G1
	if cy == 2 {
		goto aI
	}
	ae = S
aJ:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto aK
	}
	ba = 0
aL:
	if base.B2i32(cF == 0)|base.B2i32(ba == 0) != 0 {
		goto aM
	}
	bb = ae
aN:
	cP = m.G1
	if cP == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c0 = m.G1
	if c0 == 1 {
		h = S
		i = c
		j = K
		k = ac
		l = J
		o = I
		n = 0
		goto a
	}
	T = bd
	goto E
aI:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ae = cE
	goto aJ
aP:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bc
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ae
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + bc
	bd = 0
	goto i
aK:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ba = cM
	goto aL
aM:
	m.StepsLeft = b - 1
	cN = Fn2847(m, ae, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aP
	}
	bb = cN
	goto aN
aO:
	bd = bb
	goto i
F:
	aw = base.B2i32(T != 2)
	if T != 2 {
		u = T
		ay = K
		az = aw
		goto f
	}
	c2 = base.B2i32(s == 0)
	if s == 0 {
		N = c2
		O = c
		F = K
		P = aw
		Q = J
		R = I
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[25]))
	af = c3
	ax = aw
	goto G
H:
	m.StepsLeft = b - 1
	Fn1016(m, af, 16835447, 0)
	a = m.M
	b = m.StepsLeft
	be = 1
	c5 = m.G1
	if c5 == be {
		h = af
		i = c
		j = K
		k = ax
		l = J
		o = I
		n = be
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bf = 0
	bg = base.B2i32(u == bf)
	U = bg
	A = bg | base.B2i32(u&3 != bf)
	goto L
M:
	if A != 0 {
		g = u
		V = U
		aP = J
		e = I
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = base.B2i32(bh&31 != 4)
	if bh&31 != 4 {
		g = u
		V = U
		aP = aA
		e = I
		goto g
	}
	x = *(*float64)(unsafe.Add(a, uint32(u+8)))
	if s == 0 {
		goto aQ
	}
	bj = U
aR:
	da = base.B2i32(base.F64_lt(x, float64(1.073741824e+09)) == 0)
	if base.F64_lt(x, float64(1.073741824e+09)) == 0 {
		bl = da
		goto j
	}
	db = base.B2i32(base.F64_ge(x, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(x, float64(-1.073741824e+09)) == 0 {
		bl = db
		goto j
	}
	bk = 1
	m.StepsLeft = b
	return base.I32_trunc_sat_f64_s(x)<<(uint(bk)%32) | bk
aQ:
	bi = 2
	c9 = base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(x)&9223372036854775807))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(x)&9223372036854775807) {
		N = c9
		O = c
		F = bi
		P = A
		Q = aA
		R = x
		goto c
	}
	bj = bi
	goto aR
j:
	aB = bl
	aC = bj
	aD = aA
	au = x
	goto N
O:
	aE = 0
	dd = m.G1
	if dd == 2 {
		goto aS
	}
	a7 = au
	aG = aE
	aH = aE
aT:
	dk = m.G1
	if dk == 2 {
		goto aU
	}
	aI = aE
aV:
	dr = m.G1
	bm = 0
	if base.B2i32(dr == bm)|base.B2i32(aI == bm) != 0 {
		goto aW
	}
	t = aG
aX:
	du = m.G1
	if du != 0 {
		goto aY
	}
	aJ = base.B2i32(t == 0)
aZ:
	dv = m.G1
	if dv == 0 {
		goto a0
	}
	aM = aJ
a1:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aI == 1) != 0 {
		goto a2
	}
d:
	dB = m.G1
	if dB == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dL = m.G1
	if dL == 1 {
		h = aB
		i = c
		j = aC
		k = A
		l = aD
		o = au
		n = 2
		goto a
	}
	aO = L
	goto P
aS:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dh)))
	gS = *(*float64)(unsafe.Add(a, uint32(aF)))
	di = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	a7 = gS
	aG = dj
	aH = di
	goto aT
k:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bt
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*float64)(unsafe.Add(a, uint32(aN))) = a7
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bs
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	L = 0
	goto b
aU:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aI = dq
	goto aV
aW:
	m.StepsLeft = b - 1
	ds = Fn386(m, a7)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		br = aG
		bs = aH
		bt = 0
		goto k
	}
	t = ds
	goto aX
aY:
	aJ = aH
	goto aZ
a0:
	if aJ != 0 {
		goto d
	}
	if t&3 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if ag&31 != 10 {
		goto d
	}
	if ag&16384 != 0 {
		goto a4
	}
	dw = *(*int32)(unsafe.Add(a, uint32(t+12)))
	dx = *(*int32)(unsafe.Add(a, uint32(t+8)))
	aK = dw
	ah = dx
a5:
	if ah == 0 {
		goto a6
	}
	ai = ah
	aL = aK + ah<<2 - 4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dy != 0 {
		goto a8
	}
	bn = ai - 1
	if bn != 0 {
		ai = bn
		aL = aL - 4
		goto a7
	}
	L = 1
	goto b
a4:
	aK = t + 8
	ah = int32(uint32(ag)>>15) & 7
	goto a5
a6:
	L = 1
	goto b
a8:
	if ai != 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ag&8192 != 0 {
		goto a9
	}
	if !(1073741824 < uint32(aj)) {
		bp = 1
		L = bp - aj<<(uint(bp)%32)
		goto b
	}
l:
	aM = ai
	goto a1
a9:
	if 1073741823 < uint32(aj) {
		goto l
	}
	bo = 1
	L = aj<<(uint(bo)%32) | bo
	goto b
a2:
	m.StepsLeft = b - 1
	Fn352(m, t, aM)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dA = m.G1
	if dA == bq {
		br = t
		bs = aM
		bt = bq
		goto k
	}
	goto d
a3:
	L = t
	goto b
Q:
	m.StepsLeft = b
	return aO
R:
	if g&1 != 0 {
		goto ba
	}
	bu = int32(uint32(g&2)>>1) | V
	if bu != 0 {
		bw = V
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	dO = base.B2i32(bv&31 != 10)
	if bv&31 != 10 {
		bw = dO
		goto m
	}
	m.StepsLeft = b
	return g
ba:
	m.StepsLeft = b
	return g
m:
	aQ = bw
	d = bu
	goto S
T:
	if A != 0 {
		W = g
		aT = aQ
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	by = base.B2i32(bx&31 != 5)
	if bx&31 != 5 {
		W = g
		aT = by
		goto h
	}
	aR = by
	goto U
V:
	m.StepsLeft = b - 1
	dR = Fn375(m, g, c, s)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		h = g
		i = c
		j = aR
		k = A
		l = d
		o = e
		n = 3
		goto a
	}
	aS = dR
	goto W
X:
	m.StepsLeft = b
	return aS
Y:
	bz = 2
	X = bz
	B = base.B2i32(W != bz)
	goto Z
aa:
	if B != 0 {
		q = W
		goto af
	}
	dW = base.B2i32(s == 0)
	if s == 0 {
		N = dW
		O = c
		F = X
		P = B
		Q = d
		R = e
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, _consts[45]))
	ak = dX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1016(m, ak, 16810936, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		h = ak
		i = c
		j = X
		k = B
		l = d
		o = e
		n = 4
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	d2 = Fn1160(m, 1747, q, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = q
		i = c
		j = X
		k = B
		l = d
		o = e
		n = 5
		goto a
	}
	r = d2
	goto ah
ai:
	if r&1 != 0 {
		N = q
		O = c
		F = r
		P = B
		Q = d
		R = e
		goto c
	}
	d5 = base.B2i32(r == 0)
	if r == 0 {
		aU = d5
		goto n
	}
	bA = r & 2
	if bA != 0 {
		aU = bA
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	bC = base.B2i32(bB&31 == 10)
	if bB&31 == 10 {
		N = q
		O = c
		F = r
		P = bC
		Q = d
		R = e
		goto c
	}
	aU = bC
n:
	p = aU
	goto aj
ak:
	bD = 2
	bE = 0
	d7 = m.G1
	if d7 == bD {
		goto bb
	}
	C = bD
	bG = bE
bc:
	ee = m.G1
	if ee == 2 {
		goto bd
	}
	aV = bE
be:
	el = m.G1
	if el != 0 {
		goto bf
	}
	aW = base.B2i32(C == 2)
bg:
	em = m.G1
	if em == 0 {
		goto bh
	}
	al = aW
bi:
	eo = m.G1
	bH = 0
	if base.B2i32(eo == bH)|base.B2i32(aV == bH) != 0 {
		goto bj
	}
	aX = al
bk:
	er = m.G1
	if er == 0 {
		goto bl
	}
	am = C
bm:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aV == 1) != 0 {
		goto bn
	}
bo:
	ev = m.G1
	if ev == 0 {
		goto bp
	}
	aY = am
o:
	ew = m.G1
	if ew == 0 {
		goto bq
	}
p:
	eH = m.G1
	if eH == 1 {
		h = q
		i = c
		j = r
		k = p
		l = d
		o = e
		n = 6
		goto a
	}
	goto al
bb:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bF)))
	ed = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	C = ec
	bG = ed
	goto bc
q:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bL
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bK
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto p
bd:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aV = ek
	goto be
bf:
	aW = bG
	goto bg
bh:
	if aW != 0 {
		aY = C
		goto o
	}
	en = *(*int32)(unsafe.Add(a, _consts[47]))
	al = en
	goto bi
bj:
	m.StepsLeft = b - 1
	ep = Fn2825(m, C, al)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		bJ = C
		bK = al
		bL = 0
		goto q
	}
	aX = ep
	goto bk
bl:
	if aX != 0 {
		aY = C
		goto o
	}
	es = *(*int32)(unsafe.Add(a, _consts[45]))
	am = es
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1016(m, am, 16915236, 0)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eu = m.G1
	if eu == bI {
		bJ = am
		bK = aX
		bL = bI
		goto q
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	ex = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ex+60))) = aY
	goto p
am:
	eJ = m.G1
	if eJ == 2 {
		goto br
	}
	an = q
bs:
	eQ = m.G1
	eR = m.G1
	if eR == 2 {
		goto bt
	}
	bN = 0
bu:
	if base.B2i32(eQ == 0)|base.B2i32(bN == 0) != 0 {
		goto bv
	}
	bO = an
bw:
	e0 = m.G1
	if e0 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fb = m.G1
	if fb == 1 {
		h = q
		i = c
		j = r
		k = p
		l = d
		o = e
		n = 7
		goto a
	}
	y = bQ
	goto an
br:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	an = eP
	goto bs
by:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + bP
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = an
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + bP
	bQ = 0
	goto r
bt:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bN = eX
	goto bu
bv:
	m.StepsLeft = b - 1
	eY = Fn2847(m, an, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto by
	}
	bO = eY
	goto bw
bx:
	bQ = bO
	goto r
ao:
	bR = p
	goto ap
aq:
	bS = fc
	goto ar
as:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(f == 8) != 0 {
		goto bz
	}
	aZ = q
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
	Y = aZ
	goto at
bz:
	m.StepsLeft = b - 1
	ff = Fn375(m, y, c, s)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		h = q
		i = c
		j = y
		k = p
		l = d
		o = e
		n = 8
		goto a
	}
	aZ = ff
	goto bA
bB:
	m.StepsLeft = b
	return aZ
au:
	bT = fi
	goto av
aw:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 9) != 0 {
		goto bC
	}
	ao = Y
bD:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 10) != 0 {
		goto bE
	}
bF:
	fY = m.G1
	if fY == 0 {
		goto bG
	}
	v = ao
	goto ax
bC:
	m.StepsLeft = b - 1
	fk = Fn1160(m, 1748, Y, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = Y
		i = c
		j = y
		k = p
		l = d
		o = e
		n = 9
		goto a
	}
	ao = fk
	goto bD
bE:
	bU = 2
	bV = 0
	fn = m.G1
	if fn == bU {
		goto bH
	}
	D = bU
	bX = bV
bI:
	fu = m.G1
	if fu == 2 {
		goto bJ
	}
	a0 = bV
bK:
	fB = m.G1
	if fB != 0 {
		goto bL
	}
	a1 = base.B2i32(D == 2)
bM:
	fC = m.G1
	if fC == 0 {
		goto bN
	}
	ap = a1
bO:
	fE = m.G1
	bY = 0
	if base.B2i32(fE == bY)|base.B2i32(a0 == bY) != 0 {
		goto bP
	}
	a2 = ap
bQ:
	fH = m.G1
	if fH == 0 {
		goto bR
	}
	aq = D
bS:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(a0 == 1) != 0 {
		goto bT
	}
bU:
	fL = m.G1
	if fL == 0 {
		goto bV
	}
	a3 = aq
s:
	fM = m.G1
	if fM == 0 {
		goto bW
	}
t:
	fX = m.G1
	if fX == 1 {
		h = ao
		i = c
		j = y
		k = p
		l = d
		o = e
		n = 10
		goto a
	}
	goto bF
bH:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bW)))
	ft = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	D = fs
	bX = ft
	goto bI
u:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = b2
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 8
	goto t
bJ:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	a0 = fA
	goto bK
bL:
	a1 = bX
	goto bM
bN:
	if a1 != 0 {
		a3 = D
		goto s
	}
	fD = *(*int32)(unsafe.Add(a, _consts[47]))
	ap = fD
	goto bO
bP:
	m.StepsLeft = b - 1
	fF = Fn2825(m, D, ap)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		b0 = D
		b1 = ap
		b2 = 0
		goto u
	}
	a2 = fF
	goto bQ
bR:
	if a2 != 0 {
		a3 = D
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, _consts[45]))
	aq = fI
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1016(m, aq, 16915236, 0)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fK = m.G1
	if fK == bZ {
		b0 = aq
		b1 = a2
		b2 = bZ
		goto u
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	fN = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(fN+60))) = a3
	goto t
bG:
	m.StepsLeft = b
	return ao
ay:
	if d != 0 {
		goto bX
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if f0&31 == 10 {
		m.StepsLeft = b
		return v
	}
bX:
	f1 = *(*int32)(unsafe.Add(a, _consts[2]))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+8)))
	E = f2
	goto az
aA:
	m.StepsLeft = b - 1
	f4 = Fn2843(m, v, 16811085, 3377, -1)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = v
		i = E
		j = y
		k = p
		l = d
		o = e
		n = 11
		goto a
	}
	w = f4
	goto aB
aC:
	if w&1 == 0 {
		goto bY
	}
bZ:
	f8 = *(*int32)(unsafe.Add(a, _consts[2]))
	b4 = f8 + 8
	*(*int32)(unsafe.Add(a, uint32(b4))) = E
	b5 = b4
	goto aD
bY:
	if w == 0 {
		Z = v
		ar = E
		aa = w
		as = p
		at = d
		av = e
		goto e
	}
	if w&2 != 0 {
		Z = v
		ar = E
		aa = w
		as = p
		at = d
		av = e
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if f7&31 != 10 {
		Z = v
		ar = E
		aa = w
		as = p
		at = d
		av = e
		goto e
	}
	goto bZ
aE:
	m.StepsLeft = b
	return F
aF:
	a4 = 0
	gb = m.G1
	if gb == 2 {
		goto b0
	}
	b7 = a4
	b8 = a4
b1:
	gi = m.G1
	if gi == 2 {
		goto b2
	}
	b9 = a4
b3:
	gq = m.G1
	if gq == 0 {
		goto b4
	}
	a5 = b7
	a6 = b8
b5:
	gu = m.G1
	cb = 0
	if base.B2i32(gu == cb)|base.B2i32(b9 == cb) != 0 {
		goto b6
	}
b7:
	gw = m.G1
	if gw == 0 {
		goto b8
	}
b9:
	gG = m.G1
	if gG == 1 {
		h = Z
		i = ar
		j = aa
		k = as
		l = at
		o = av
		n = 12
		goto a
	}
	goto aG
b0:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(b6)))
	gh = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = gg
	b8 = gh
	goto b1
ca:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a5
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = a6
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 8
	goto b9
b2:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	b9 = gp
	goto b3
b4:
	gr = m.G0
	G = gr - 32
	m.G0 = G
	m.StepsLeft = b - 1
	ca = Fn2806(m, Z)
	a = m.M
	b = m.StepsLeft
	gs = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	gt = Fn2806(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G+16))) = gt
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 16828271
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 16811085
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	a5 = G
	a6 = gs
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn1016(m, a6, 16908764, a5)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto ca
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bB, bC, bD, bE, bF, B, bG, bH, bI, bJ, n, k, c, aI, bK int32
	var bL, bM, bN, bO, bP, bQ, f, bR, bS, aJ, bT, aK, q, bU, bV, bW int32
	var bX, bY, j, bZ, aL, b0, b1, b2, b3, b4, X, b5, b6, b7, e, aM int32
	var aN, b8, b9, ca, cb, cc, cd, ce, C, cf, cg, aO, r, Y, ch, D int32
	var aP, aQ, ci, cj, aR, s, aS, t, aT, aU, Z, aa, E, ck, aV, cl int32
	var cm, aW, ab, cn, co, F, cp, aX, cq, cr, aY, aZ, cs, ct, ac, cu int32
	var cv, cw, ad, ae, af, cx, cy, cz, cA, cB, cC, ag, cD, cE, cF, cG int32
	var cH, a0, cI, a1, a2, a3, d, G, cJ, a4, a5, H, ah, ai, cK, aj int32
	var cL, cM, cN, cO, cP, I, cQ, cR, cS, cT, u, J, ak, al, cU, cV int32
	var cW, cX, cY, cZ, c0, am, c1, c2, a6, a7, c3, c4, l, c5, a8, c6 int32
	var v, an, c7, a9, c8, ao, c9, da, ap, db, aq, dc, ba, ar, bb, bc int32
	var bd, be, dd, de, df, dg, dh, di, K, dj, dk, dl, bf, dm, dn, as int32
	var at, do, dp, L, dq, dr, ds, dt, p, du, dv, dw, dx, N, dy, dz int32
	var dA, dB, dC, w, dD, dE, dF, dG, dH, x, au, bg, bh, bi, dI, dJ int32
	var dK, dL, dM, dN, dO, av, dP, dQ, bj, dR, dS, O, y, aw, dT, bk int32
	var ax, dU, bl, dV, dW, z, dX, P, dY, bm, ay, dZ, az, d0, d1, bn int32
	var d2, bo, bp, bq, d3, d4, d5, d6, d7, d8, A, d9, ea, eb, br, ec int32
	var bs, ed, ee, ef, eg, Q, eh, R, ei, ej, ek, el, em, en, aA, eo int32
	var ep, eq, aB, aC, S, er, es, et, eu, ev, ew, ex, ey, bt, aD, ez int32
	var eA, bu, eB, eC, eD, eE, eF, eG, eH, aE, eI, eJ, eK, bv, eL, bw int32
	var bx, eM, aF, T, eN, eO, U, eP, eQ, eR, V, aG, eS, by, eT, eU int32
	var bz, bA, eV, eW, aH, eX, eY, eZ, g, h, i, e0, e1, e2, e3, e4 int32
	var e5, W, e6, e7, e8 int32
	_ = dv
	o = 0
	bB = m.G1
	if bB == 2 {
		goto o
	}
	n = l0
	k = l1
	c = l2
	aI = o
p:
	bK = m.G1
	if bK == 2 {
		goto q
	}
	f = o
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	aK = o
	q = aI
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	j = n
x:
	bZ = m.G1
	aL = 0
	if base.B2i32(bZ == aL)|base.B2i32(f == aL) != 0 {
		goto y
	}
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	a3 = k
B:
	d = j
	G = a3
f:
	cJ = m.G1
	if cJ == 0 {
		goto C
	}
D:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	dn = m.G1
	if dn == 0 {
		goto G
	}
	at = G
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	L = at
g:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	p = L
N:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
P:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	bs = d
R:
	ed = m.G1
	if ed == 0 {
		goto S
	}
	Q = bs
T:
	eh = m.G1
	if eh == 0 {
		goto U
	}
	R = Q
V:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
	bw = R
X:
	bx = bw
Y:
	eM = m.G1
	if eM == 0 {
		goto Z
	}
	aF = bx
	T = p
h:
	eN = m.G1
	if eN == 0 {
		goto aa
	}
	U = aF
ab:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
ad:
	eR = m.G1
	if eR == 0 {
		goto ae
	}
	V = U
	aG = T
af:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
ah:
	eU = m.G1
	if eU == 0 {
		goto ai
	}
	bz = V
	bA = aG
aj:
	eV = m.G1
	if eV == 0 {
		goto ak
	}
	aH = bz
al:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
an:
	eZ = m.G1
	if eZ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	bH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = bG
	k = bH
	c = bI
	aI = bJ
	goto p
a:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = i
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = q
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 16
	m.StepsLeft = b
	return 0
q:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	f = bQ
	goto r
s:
	bS = m.G0
	aJ = bS - 16
	m.G0 = aJ
	bT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aK = bT
	q = aJ
	goto t
u:
	if aK != 0 {
		aF = n
		T = k
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, _consts[48]))
	if bV == c {
		aF = n
		T = k
		goto h
	}
	if 2 <= uint32(n) {
		V = n
		aG = k
		goto af
	}
	goto v
w:
	if n != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(k)))
		j = bY
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, _consts[49]))
	d = bX
	G = k
	goto f
y:
	b0 = m.G1
	if b0 == 2 {
		goto ap
	}
	e = j
	aM = o
	aN = o
aq:
	b8 = m.G1
	if b8 == 2 {
		goto ar
	}
	C = o
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	r = aM
	Y = aN
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	aa = e
	E = Y
aw:
	ck = m.G1
	aV = 0
	if base.B2i32(ck == aV)|base.B2i32(C == aV) != 0 {
		goto ax
	}
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	aW = aa
	ab = E
aA:
	cn = m.G1
	if cn == 0 {
		goto aB
	}
	F = aW
aC:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(C == 1) != 0 {
		goto aD
	}
aE:
	cr = m.G1
	if cr == 0 {
		goto aF
	}
	aY = F
	aZ = ab
aG:
	cs = m.G1
	if cs == 0 {
		goto aH
	}
	ac = aY
aI:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(C == 2) != 0 {
		goto aJ
	}
aK:
	cw = m.G1
	if cw == 0 {
		goto aL
	}
i:
	cG = m.G1
	if cG == 1 {
		g = j
		h = k
		i = 0
		goto a
	}
	goto z
ap:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e = b5
	aM = b7
	aN = b6
	goto aq
c:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = af
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = r
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	goto i
ar:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	C = ce
	goto as
at:
	cg = m.G0
	aO = cg - 16
	m.G0 = aO
	r = aO
	Y = base.B2i32(e == 0)
	goto au
av:
	if Y != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D&31 != 2 {
		goto d
	}
	aP = 8194
	if D&aP == aP {
		aW = e
		ab = D
		goto aA
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[50]))
	ci = base.B2i32(aQ == e)
	if aQ == e {
		aY = ci
		aZ = D
		goto aG
	}
	m.G0 = r + 16
	goto i
d:
	cj = *(*int32)(unsafe.Add(a, _consts[45]))
	if e == 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	s = e + 4
b:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if aS != 0 {
		goto aM
	}
aN:
	Z = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	aa = Z
	E = cj
	goto aw
j:
	switch e {
	case 0:
		s = 17863916
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if e&1 != 0 {
		goto aR
	}
	aR = 17865128
aS:
	s = aR
	goto b
aQ:
	s = 17863912
	goto b
aP:
	s = 17863908
	goto b
aR:
	aR = 17863836
	goto aS
aM:
	t = aS
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(t&3 == 0)&base.B2i32(aT&8223 == 8194) != 0 {
		goto aU
	}
	if aT&31 != 28 {
		Z = t
		goto aO
	}
aU:
	aU = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if aU != 0 {
		t = aU
		goto aT
	}
	goto aN
ax:
	m.StepsLeft = b - 1
	Fn1016(m, E, 16908916, r)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ad = aa
		ae = E
		af = 0
		goto c
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	co = *(*int32)(unsafe.Add(a, _consts[45]))
	F = co
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1016(m, F, 16794101, 0)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cq = m.G1
	if cq == aX {
		ad = F
		ae = ab
		af = aX
		goto c
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ct = *(*int32)(unsafe.Add(a, _consts[45]))
	ac = ct
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1016(m, ac, 16794476, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		ad = ac
		ae = aZ
		af = 2
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a0 = *(*int32)(unsafe.Add(a, _consts[48]))
	cI = base.B2i32(a0 == j)
	if a0 == j {
		d = j
		G = cI
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a2 = base.B2i32(a1 == 0)
	if a1 == 0 {
		bz = j
		bA = a2
		goto aj
	}
	a3 = a2
	goto B
C:
	if d == 0 {
		goto aV
	}
	a5 = c + 48
	H = *(*int32)(unsafe.Add(a, uint32(a5)))
	if H != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	goto D
aV:
	a4 = c + 8
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	L = a4
	goto g
aW:
	ah = *(*int32)(unsafe.Add(a, uint32(H+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ai != 0 {
		goto aY
	}
aZ:
	if ah != 0 {
		goto a0
	}
a1:
	m.StepsLeft = b - 1
	Fn1451(m, H)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = ah
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = ai
	goto a1
E:
	aj = 0
	cL = m.G1
	if cL == 2 {
		goto a2
	}
	u = d
	J = c
	ak = aj
	al = aj
a3:
	cU = m.G1
	if cU == 2 {
		goto a4
	}
	am = aj
a5:
	c1 = m.G1
	if c1 == 0 {
		goto a6
	}
a7:
	c2 = m.G1
	a6 = 0
	if base.B2i32(c2 == a6)|base.B2i32(am == a6) != 0 {
		goto a8
	}
	l = ak
a9:
	c5 = m.G1
	if c5 == 0 {
		goto ba
	}
	v = u
	an = al
bb:
	c7 = m.G1
	if v != 0 {
		goto bc
	}
	a9 = 1
bd:
	if a9 != 0 {
		goto be
	}
	aq = v
bf:
	dc = m.G1
	if dc == 0 {
		goto bg
	}
e:
	bf = 1
	dm = m.G1
	if dm == bf {
		g = d
		h = G
		i = bf
		goto a
	}
	goto F
a2:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(I)))
	cR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	u = cQ
	J = cT
	ak = cR
	al = cS
	goto a3
k:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = be
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bd
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	goto e
a4:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	am = c0
	goto a5
a6:
	switch u {
	case 0, 10:
		goto e
	default:
	}
	goto a7
a8:
	a7 = 1
	m.StepsLeft = b - 1
	c3 = Fn1441(m, a7, 12)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == a7 {
		bb = u
		bc = ak
		bd = al
		be = 0
		goto k
	}
	l = c3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	a8 = u + 44
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	v = c6
	an = a8
	goto bb
bc:
	a9 = c7
	goto bd
be:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(am == 1) != 0 {
		goto bh
	}
	ap = v
bi:
	db = m.G1
	if db == 0 {
		goto bj
	}
bk:
	aq = ap
	goto bf
bh:
	ao = 1
	m.StepsLeft = b - 1
	c9 = Fn1441(m, ao, 12)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == ao {
		bb = v
		bc = l
		bd = an
		be = ao
		goto k
	}
	ap = c9
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(an))) = ap
	goto bk
bg:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aq
	ba = aq + 4
	ar = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ar
	if ar != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(J+48))) = l
	*(*int32)(unsafe.Add(a, uint32(ba))) = l
	goto e
bl:
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = l
	goto bm
G:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	as = d & 3
	if as != 0 {
		L = as
		goto g
	}
	at = as
	goto H
I:
	m.StepsLeft = b - 1
	Fn1499(m, c, d)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = d
		h = at
		i = 2
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn444(m, c)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		g = d
		h = L
		i = 3
		goto a
	}
	goto L
M:
	dt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = dt
	goto N
O:
	m.StepsLeft = b - 1
	dv = Fn459(m, c, p)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		g = d
		h = p
		i = 4
		goto a
	}
	goto P
Q:
	N = 0
	dy = m.G1
	if dy == 2 {
		goto bn
	}
	x = d
	au = c
	bg = N
	bh = N
	bi = N
bo:
	dI = m.G1
	if dI == 2 {
		goto bp
	}
	av = N
bq:
	dP = m.G1
	if dP == 0 {
		goto br
	}
	O = bg
	y = bh
	aw = bi
bs:
	dT = m.G1
	if O != 0 {
		goto bt
	}
	bk = 1
bu:
	if bk != 0 {
		goto bv
	}
	P = O
bw:
	dY = m.G1
	if dY == 0 {
		goto bx
	}
	ay = x
by:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(av == 1) != 0 {
		goto bz
	}
	bn = P
bA:
	d2 = m.G1
	if d2 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ec = m.G1
	if ec == 1 {
		g = d
		h = p
		i = 5
		goto a
	}
	bs = br
	goto R
bn:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 20
	dC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(w)))
	dE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = dD
	au = dH
	bg = dE
	bh = dF
	bi = dG
	goto bo
m:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bq
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aw
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	br = 0
	goto l
bp:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	av = dO
	goto bq
br:
	dQ = m.G0
	bj = dQ - 16
	m.G0 = bj
	dR = *(*int32)(unsafe.Add(a, _consts[49]))
	dS = *(*int32)(unsafe.Add(a, _consts[51]))
	O = dS
	y = bj
	aw = dR
	goto bs
bt:
	bk = dT
	goto bu
bv:
	ax = O
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	bl = 0
	if base.B2i32(dU == bl)|base.B2i32(av == bl) != 0 {
		goto bD
	}
	z = ax
bE:
	dX = m.G1
	if dX == 0 {
		goto bF
	}
bG:
	P = z
	goto bw
bD:
	m.StepsLeft = b - 1
	dV = Fn4342(m, 16856690, 9)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bo = x
		bp = ax
		bq = 0
		goto m
	}
	z = dV
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[51])) = z
	if z == 0 {
		ax = z
		goto bC
	}
	goto bG
bx:
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if x != 0 {
		goto bH
	}
	bm = aw
bI:
	ay = bm
	goto by
bH:
	bm = x
	goto bI
bz:
	az = 1
	m.StepsLeft = b - 1
	d0 = Fn5050(m, ay, P, az, y)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == az {
		bo = ay
		bp = P
		bq = az
		goto m
	}
	bn = d0
	goto bA
bB:
	m.G0 = y + 16
	br = bn
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	ee = *(*int32)(unsafe.Add(a, _consts[2]))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+8)))
	m.StepsLeft = b - 1
	eg = Fn4896(m, ef)
	a = m.M
	b = m.StepsLeft
	Q = base.B2i32(base.B2i32(eg != 0) == 0)
	goto T
U:
	if Q != 0 {
		bx = Q
		goto Y
	}
	R = q + 12
	goto V
W:
	ej = m.G1
	if ej == 2 {
		goto bJ
	}
	aB = R
	aC = c
	S = 1
bK:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto bL
	}
	bt = 0
bM:
	if base.B2i32(er == 0)|base.B2i32(bt == 0) != 0 {
		goto bN
	}
	bu = S
bO:
	eB = m.G1
	if eB == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eL = m.G1
	if eL == 1 {
		g = R
		h = p
		i = 6
		goto a
	}
	bw = bv
	goto X
bJ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aA)))
	ep = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = ep
	aC = eq
	S = eo
	goto bK
bQ:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = aD
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = S
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	bv = 0
	goto n
bL:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bt = ey
	goto bM
bN:
	aD = 0
	m.StepsLeft = b - 1
	ez = Fn5077(m, aC, aD, S, aB, aD)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bQ
	}
	bu = ez
	goto bO
bP:
	bv = bu
	goto n
Z:
	m.G0 = q + 16
	m.StepsLeft = b
	return c
aa:
	eO = *(*int32)(unsafe.Add(a, _consts[45]))
	U = eO
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1016(m, U, 16794402, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		g = U
		h = T
		i = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	by = 1
	m.StepsLeft = b - 1
	Fn4903(m, V, 0, by)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == by {
		g = V
		h = aG
		i = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	eW = *(*int32)(unsafe.Add(a, _consts[45]))
	aH = eW
	goto al
am:
	m.StepsLeft = b - 1
	Fn1016(m, aH, 16794330, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		g = aH
		h = bA
		i = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bo, bp, bq, br, bs, y, bt, bu, bv, bw, bx, by, d, j, L int32
	var N, ae, af, bz, bA, bB, bC, bD, bE, bF, k, bG, aE, ag, bH, bI int32
	var bJ, bK, bL, O, bM, bN, bO, bP, q, g, l, aF, bQ, bR, bS, bT int32
	var bU, bV, bW, D, bX, aG, aH, E, bY, ah, F, bZ, aI, aJ, b0, b1 int32
	var G, b2, b3, H, I, b4, aK, b5, aL, b6, P, b7, Q, b8, aM, b9 int32
	var ca, ai, cb, aN, aO, aj, aP, cc, aQ, aR, aS, aT, cd, ce, ak, cf int32
	var cg, ch, R, S, T, U, V, ci, cj, ck, cl, cm, cn, W, co, cp int32
	var cq, al, cr, e, cs, aU, ct, cu, am, h, n, cv, cw, aV, cx, cy int32
	var an, cz, cA, aW, ao, cB, cC, cD, aX, ap, cE, cF, aq, cG, aY, cH int32
	var cI, r, cJ, cK, cL, X, cM, cN, cO, cP, cQ, cR, z, cS, cT, cU int32
	var cV, cW, cX, aZ, o, Y, f, a0, ar, cY, cZ, c0, c1, c2, c3, c4 int32
	var Z, c5, c6, a1, c7, aa, J, a2, c8, c9, as, a3, a4, da, db, a5 int32
	var a6, dc, ab, c, at, dd, a7, de, df, a8, dg, a9, ac, K, dh, ba int32
	var bb, bc, au, di, dj, dk, bd, dl, dm, dn, do, dp, av, dq, dr, ds int32
	var aw, ax, be, dt, du, dv, dw, dx, dy, dz, bf, dA, dB, ad, ay, dC int32
	var bg, dD, dE, bh, dF, dG, dH, dI, dJ, dK, dL, az, dM, dN, dO, bi int32
	var bj, dP, i, dQ, dR, bk, dS, dT, dU, bl, bm, dV, dW, dX, aA, aB int32
	var aC, dY, dZ, d0, d1, d2, d3, A, d4, d5, d6, bn, d7, B, d8, aD int32
	var d9, ea, eb, ec, s, t, u, v, w, x, ed, ee, ef, eg, eh, ei int32
	var C, ej, ek, el int32
	p = 0
	bo = m.G1
	if bo == 2 {
		goto m
	}
	d = l0
	j = l1
	L = l2
	N = l3
	ae = p
	af = p
n:
	bz = m.G1
	if bz == 2 {
		goto o
	}
	k = p
p:
	bG = m.G1
	aE = 0
	if base.B2i32(bG == aE)|base.B2i32(k == aE) != 0 {
		goto q
	}
	e = ae
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	h = N
	n = af
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
v:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
e:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	an = j
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
	ao = an
A:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	cD = m.G1
	if cD == 0 {
		goto D
	}
	ap = ao
E:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	aq = ap
H:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
	r = aq
J:
	cJ = m.G1
	if cJ == 0 {
		goto K
	}
	X = h
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(k == 5) != 0 {
		goto M
	}
	B = d
N:
	d8 = m.G1
	if d8 == 0 {
		goto O
	}
	aD = r
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(k == 6) != 0 {
		goto S
	}
f:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+20))
	by = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bt
	j = by
	L = bu
	N = bv
	ae = bw
	af = bx
	goto n
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = x
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = w
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	m.StepsLeft = b
	return 0
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	k = bF
	goto p
q:
	ag = 0
	bH = m.G1
	if bH == 2 {
		goto U
	}
	q = N
	g = 20
	l = 17120260
	aF = ag
V:
	bQ = m.G1
	if bQ == 2 {
		goto W
	}
	D = ag
X:
	bX = m.G1
	if bX == 0 {
		goto Y
	}
	aH = ag
	E = aF
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	F = E
ab:
	bZ = m.G1
	aI = 0
	if base.B2i32(bZ == aI)|base.B2i32(D == aI) != 0 {
		goto ac
	}
	G = l
ad:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	H = G
	I = F
i:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(D == 1) != 0 {
		goto af
	}
	P = H
ag:
	b7 = m.G1
	if b7 != 0 {
		goto ah
	}
	Q = P + 16
ai:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(D == 2) != 0 {
		goto aj
	}
	ai = g
ak:
	cb = m.G1
	if cb == 0 {
		goto al
	}
am:
	aN = Q
	aO = ai
	aj = P
	aP = I
an:
	cc = m.G1
	if cc == 0 {
		goto ao
	}
	aQ = aN
	aR = aO
	aS = aj
	aT = aP
ap:
	cd = m.G1
	if cd == 0 {
		goto aq
	}
	ak = aQ
ar:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(D == 3) != 0 {
		goto as
	}
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		s = d
		t = j
		u = N
		v = ae
		w = af
		x = 0
		goto b
	}
	e = al
	goto r
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	q = bM
	g = bN
	l = bO
	aF = bP
	goto V
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = V
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(W))) = R
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	al = 0
	goto g
W:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	D = bW
	goto X
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(l+32)))
	aH = base.B2i32(aG&2 == 0)
	E = aG
	goto Z
aa:
	if aH != 0 {
		H = l
		I = E
		goto i
	}
	if E&1 == 0 {
		aQ = q
		aR = g
		aS = l
		aT = E
		goto ap
	}
	ah = g + 16
	if 320 < uint32(ah) {
		H = l
		I = ah
		goto i
	}
	F = ah
	goto ab
ac:
	aJ = 0
	m.StepsLeft = b - 1
	b0 = Fn1446(m, q, 2, aJ, l, F)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		R = q
		S = g
		T = l
		U = F
		V = aJ
		goto c
	}
	G = b0
	goto ad
ae:
	b3 = base.B2i32(g == 0)
	if g == 0 {
		aN = b3
		aO = g
		aj = G
		aP = F
		goto an
	}
	base.MemoryFill(m, G+16, int32(0), g)
	al = G
	goto g
af:
	aK = 0
	m.StepsLeft = b - 1
	b5 = Fn1446(m, q, aK, aK, H, 20)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b6 = m.G1
	if b6 == aL {
		R = q
		S = g
		T = H
		U = I
		V = aL
		goto c
	}
	P = b5
	goto ag
ah:
	Q = q
	goto ai
aj:
	aM = 1
	m.StepsLeft = b - 1
	b9 = Fn1441(m, aM, g)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aM {
		R = Q
		S = g
		T = P
		U = I
		V = 2
		goto c
	}
	ai = b9
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai
	goto am
ao:
	al = aj
	goto g
aq:
	ce = *(*int32)(unsafe.Add(a, _consts[45]))
	ak = ce
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1016(m, ak, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		R = ak
		S = aR
		T = aS
		U = aT
		V = 3
		goto c
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aU = e + 16
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if ct&2 == 0 {
		goto av
	}
	am = aU
aw:
	*(*int32)(unsafe.Add(a, uint32(am))) = j
	h = am
	n = base.B2i32(j == 0)
	goto t
av:
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	am = cu
	goto aw
u:
	if n != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn1499(m, e, j)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cx = m.G1
	if cx == aV {
		s = d
		t = j
		u = h
		v = e
		w = n
		x = aV
		goto b
	}
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = d
	an = base.B2i32(d == 0)
	goto y
z:
	if an == 0 {
		goto ax
	}
ay:
	aW = h + 12
	*(*int32)(unsafe.Add(a, uint32(aW))) = d
	aq = aW
	goto H
az:
	ao = cA
	goto A
ax:
	cA = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		goto az
	}
	goto ay
B:
	m.StepsLeft = b - 1
	Fn1499(m, e, d)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		s = d
		t = ao
		u = h
		v = e
		w = n
		x = 2
		goto b
	}
	goto C
D:
	aX = h + 12
	*(*int32)(unsafe.Add(a, uint32(aX))) = d
	ap = aX
	goto E
F:
	m.StepsLeft = b - 1
	Fn1499(m, e, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		s = d
		t = ap
		u = h
		v = e
		w = n
		x = 3
		goto b
	}
	goto G
I:
	aY = 1
	m.StepsLeft = b - 1
	cH = Fn1441(m, aY, 28)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aY {
		s = d
		t = aq
		u = h
		v = e
		w = n
		x = 4
		goto b
	}
	r = cH
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = L
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cL = cK&240 | 10
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cL)
	X = h + 16
	goto L
M:
	cN = m.G1
	if cN == 2 {
		goto aA
	}
	aZ = 0
	o = r
	Y = L
	f = d
	a0 = p
	ar = p
aB:
	cY = m.G1
	if cY == 2 {
		goto aC
	}
	Z = p
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	aa = aZ
	J = a0
	a2 = p
aF:
	c8 = m.G1
	if c8 == 0 {
		goto aG
	}
	at = Y
aH:
	dd = m.G1
	a7 = 0
	if base.B2i32(dd == a7)|base.B2i32(Z == a7) != 0 {
		goto aI
	}
aJ:
	df = m.G1
	if df == 0 {
		goto aK
	}
	a8 = at
aL:
	dg = m.G1
	if dg != 0 {
		goto aM
	}
	a9 = 0
aN:
	ac = a9
	K = a8
aO:
	dh = m.G1
	if o != 0 {
		goto aP
	}
	ba = 1
aQ:
	if ba == 0 {
		goto aR
	}
aS:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(Z == 1) != 0 {
		goto aT
	}
	i = ac
aU:
	dQ = m.G1
	dR = m.G1
	if dR != 0 {
		goto aV
	}
	bk = 16
	*(*int32)(unsafe.Add(a, uint32(i+bk))) = f
	*(*int32)(unsafe.Add(a, uint32(i+12))) = K
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	dT = *(*int32)(unsafe.Add(a, _consts[8]))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+172))))
	*(*int32)(unsafe.Add(a, uint32(i))) = dS&-458753 | ar<<(uint(bk)%32) | (dU^-1)&1<<18
	bl = base.B2i32(o == 0)
aW:
	if bl != 0 {
		goto aX
	}
	bm = 1
aY:
	if bm != 0 {
		goto aZ
	}
a0:
	dX = m.G1
	if dX == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d7 = m.G1
	if d7 == 1 {
		s = d
		t = r
		u = X
		v = e
		w = n
		x = 5
		goto b
	}
	B = bn
	goto N
aA:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	cT = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aZ = cX
	o = cU
	Y = cS
	f = cW
	a0 = cV
	ar = cT
	goto aB
h:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aC
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = J
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	bn = 0
	goto j
aC:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	Z = c4
	goto aD
aE:
	c6 = m.G0
	a1 = c6 - 16
	m.G0 = a1
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = f
	J = a1
	a2 = c7&31 - 2
	goto aF
aG:
	switch a2 {
	case 0:
		ac = aa
		K = Y
		goto aO
	case 1:
		a8 = Y
		goto aL
	default:
	}
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = c9 & 31
a2:
	switch a3 {
	case 0:
		ab = 16877528
		goto d
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
		goto a5
	case 4:
		goto a6
	case 5:
		goto a7
	case 6:
		goto a8
	case 7:
		goto a9
	case 8:
		goto ba
	case 9:
		goto bb
	case 10:
		goto bc
	case 11:
		goto bd
	case 12:
		goto be
	case 13:
		goto bf
	case 14:
		goto bg
	case 15:
		goto bh
	default:
	case 17:
		goto bi
	case 18:
		goto bj
	case 19:
		goto bk
	case 20:
		goto bl
	case 21:
		goto bm
	case 22:
		goto bn
	case 26:
		goto bo
	case 28:
		goto bp
	case 29:
		goto bq
	case 30:
		goto br
	}
	c = 16815667
a:
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	at = c
	goto aH
d:
	c = ab
	goto a
bs:
	dc = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[46])))
	ab = dc
	goto d
k:
	as = base.I32_rotl(f, int32(31))
	if base.B2i32(uint32(as) <= 5)&(int32(base.Ui32(int32(43))>>(uint(as)%32))&1) != 0 {
		goto bs
	}
	a3 = f&1 | 20
	goto a2
be:
	a4 = 16884055
	if f == 0 {
		ab = a4
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if 2 < uint32(da-1) {
		ab = a4
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(db)))
	if a5 != 0 {
		goto bt
	}
	a6 = 16884055
bu:
	c = a6
	goto a
bq:
	c = 16878078
	goto a
br:
	c = 16882896
	goto a
bp:
	c = 16870844
	goto a
bo:
	c = 16872727
	goto a
bn:
	c = 16876676
	goto a
bm:
	c = 16874004
	goto a
bl:
	c = 16874114
	goto a
bk:
	c = 16877245
	goto a
bj:
	c = 16877065
	goto a
bi:
	c = 16874449
	goto a
bh:
	c = 16875018
	goto a
bg:
	c = 16868700
	goto a
bf:
	c = 16875593
	goto a
bd:
	c = 16877853
	goto a
bc:
	c = 16874013
	goto a
bb:
	c = 16870322
	goto a
ba:
	c = 16875545
	goto a
a9:
	c = 16868561
	goto a
a8:
	c = 16872547
	goto a
a7:
	c = 16876164
	goto a
a6:
	c = 16870347
	goto a
a5:
	c = 16877780
	goto a
a4:
	c = 16870799
	goto a
a3:
	c = 16870331
	goto a
bt:
	a6 = a5
	goto bu
aI:
	m.StepsLeft = b - 1
	Fn1035(m, 16802038, J)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		aA = aa
		aB = at
		aC = 0
		goto h
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	a9 = aa
	goto aN
aP:
	ba = dh
	goto aQ
aR:
	bb = 4
	bc = o + bb
	au = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 0 < au<<(uint(bb)%32) {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(bc))) = au&-268435456 | (au+1)&268435455
	goto aS
bv:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dj = di | 64
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dj)
	goto bw
aT:
	bd = 0
	dl = m.G1
	if dl == 2 {
		goto bx
	}
	aw = 6
	ax = ac
	be = bd
by:
	dt = m.G1
	if dt == 2 {
		goto bz
	}
	bf = bd
bA:
	dA = m.G1
	if dA == 0 {
		goto bB
	}
	ad = aw
	ay = be
bC:
	dC = m.G1
	bg = 0
	if base.B2i32(dC == bg)|base.B2i32(bf == bg) != 0 {
		goto bD
	}
	bh = ad
bE:
	dF = m.G1
	if dF == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bj = 1
	dP = m.G1
	if dP == bj {
		aA = ac
		aB = K
		aC = bj
		goto h
	}
	i = bi
	goto aU
bx:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(av)))
	dr = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = dq
	ax = dr
	be = ds
	goto by
bG:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ad
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bi = 0
	goto l
bz:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bf = dz
	goto bA
bB:
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = aw<<12 | 26
	ay = dB
	goto bC
bD:
	m.StepsLeft = b - 1
	dD = Fn1440(m, ay, ax, ad, 20)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto bG
	}
	bh = dD
	goto bE
bF:
	bi = bh
	goto l
aV:
	bl = K
	goto aW
aX:
	bm = dQ
	goto aY
aZ:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(Z == 2) != 0 {
		goto bH
	}
bI:
	goto a0
bH:
	m.StepsLeft = b - 1
	Fn4979(m, i)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		aA = i
		aB = K
		aC = 2
		goto h
	}
	goto bI
a1:
	m.G0 = J + 16
	bn = i
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	aD = base.B2i32(B == 0)
	goto P
Q:
	if aD != 0 {
		goto f
	}
	if B&3 != 0 {
		goto f
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn1499(m, e, B)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		s = B
		t = aD
		u = X
		v = e
		w = n
		x = 6
		goto b
	}
	goto f
T:
	m.StepsLeft = b
	return e
}
func Fn3041(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cM, cN, cO, cP, cQ, n, cR, cS, cT, cU, cV, cW, B, o, bm int32
	var bn, bo, p, cX, cY, cZ, c0, c1, c2, c3, i, c4, c5, bp, c6, bq int32
	var c7, c8, aC, c, C, D, c9, br, da, bs, db, dc, dd, de, df, S int32
	var dg, dh, di, dj, q, aD, j, aE, dk, dl, dm, dn, do, dp, dq, T int32
	var dr, ds, bt, r, bu, dt, du, bv, aF, dv, dw, dx, dy, dz, aG, dA int32
	var dB, dC, E, bw, bx, dD, dE, dF, dG, dH, dI, dJ, aH, dK, dL, dM int32
	var U, aI, dN, by, dO, dP, e, dQ, dR, dS, bz, dT, dU, bA, bB, aJ int32
	var bC, dV, bD, bE, bF, bG, dW, dX, dY, dZ, d0, d1, aK, d2, d3, d4 int32
	var bH, d5, bI, bJ, aL, d6, V, d7, d8, aM, d9, ea, eb, ec, ed, aN int32
	var ee, ef, eg, F, bK, bL, eh, ei, ej, ek, el, em, en, aO, eo, ep int32
	var eq, W, aP, er, bM, es, et, f, eu, ev, ew, bN, ex, ey, bO, bP int32
	var aQ, bQ, ez, bR, bS, bT, bU, eA, eB, eC, eD, eE, eF, aR, eG, eH int32
	var eI, bV, bW, eJ, bX, bY, aS, eK, eL, X, aT, eM, bZ, eN, eO, eP int32
	var eQ, eR, Y, eS, eT, eU, eV, Z, aU, aV, aW, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, b0, b1, e4, e5, b2, e6, e7, e8, e9, fa, fb, fc, aa int32
	var fd, fe, ff, b3, fg, b4, fh, aX, aY, aZ, fi, fj, fk, fl, fm, fn int32
	var ab, fo, fp, fq, b5, fr, G, fs, ft, b6, ac, H, fu, a0, fv, ad int32
	var fw, fx, fy, fz, fA, fB, ae, fC, fD, fE, fF, a1, a2, af, a3, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, b7, b8, fO, fP, b9, fQ, fR, fS, fT int32
	var fU, fV, fW, ag, fX, fY, fZ, ca, cb, f0, cc, f1, cd, ah, a4, f2 int32
	var ce, cf, a5, a6, f3, cg, f4, a7, f5, f6, ch, ai, I, s, f7, f8 int32
	var aj, f9, ga, gb, ci, cj, gc, ak, gd, ge, gf, gg, gh, gi, al, gj int32
	var gk, gl, gm, a8, a9, am, ba, gn, gp, gq, gr, gs, gt, gu, gv, ck int32
	var cl, gw, gx, cm, gy, gz, gA, gB, gC, gD, gE, an, gF, gG, gH, cn int32
	var gI, co, gJ, ao, cp, bb, bc, gK, cq, cr, bd, gL, be, gM, cs, gN int32
	var ct, cu, ap, k, J, gO, gP, gQ, gR, aq, ar, as, gS, bf, gT, gU int32
	var gV, gW, gX, at, gY, gZ, g0, g1, l, d, g, cv, g2, g3, g4, g5 int32
	var g6, g7, g8, K, g9, cw, cx, L, ha, bg, N, hb, cy, cz, hc, hd int32
	var O, he, hf, P, Q, hg, cA, hh, cB, hi, au, hj, av, hk, cC, hl int32
	var hm, bh, hn, cD, cE, bi, cF, ho, cG, cH, cI, cJ, hp, hq, bj, hr int32
	var hs, ht, aw, ax, ay, az, aA, hu, hv, hw, hx, hy, hz, aB, hA, hB int32
	var hC, bk, hD, t, hE, cK, hF, hG, R, cL, hH, hI, hJ, bl, hK, u int32
	var v, w, x, y, z, hL, hM, hN, hO, hP, hQ, A, hR, hS, hT int32
	_ = hI
	h = 0
	cM = m.G1
	if cM == 2 {
		goto p
	}
	B = l0
	o = l1
	bm = h
	bn = h
	bo = h
	p = h
q:
	cX = m.G1
	if cX == 2 {
		goto r
	}
	i = h
s:
	c4 = m.G1
	if c4 == 0 {
		goto t
	}
	c = bm
	C = bn
	D = bo
u:
	c9 = m.G1
	if D != 0 {
		goto v
	}
	br = 1
w:
	if br != 0 {
		goto x
	}
	ac = C
	H = D
y:
	fu = m.G1
	if fu == 0 {
		goto z
	}
	ad = B
A:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	cc = ad
C:
	f1 = m.G1
	if f1 == 0 {
		goto D
	}
	ah = cc
	a4 = o
E:
	f2 = m.G1
	if ah != 0 {
		goto F
	}
	ce = 1
G:
	if ce == 0 {
		ap = ah
		k = a4
		J = ac
		goto c
	}
	cf = ah
	a5 = a4
	a6 = ac
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = m.G1
	if f3 == 0 {
		goto I
	}
	ai = cf
	I = a5
	s = a6
J:
	f7 = m.G1
	if f7 == 0 {
		goto K
	}
	aj = ai
L:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	ci = aj
N:
	cj = ci
O:
	gc = m.G1
	if gc != 0 {
		goto P
	}
	ak = c + 12
Q:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	co = ak
S:
	gJ = m.G1
	if gJ == 0 {
		goto T
	}
	bb = co
	bc = I
U:
	gK = m.G1
	if gK == 0 {
		ap = bb
		k = bc
		J = s
		goto c
	}
	cq = bb
	cr = bc
	bd = s
V:
	gL = m.G1
	if gL == 0 {
		goto W
	}
	ct = cq
	cu = cr
X:
	ap = ct
	k = cu
	J = bd
c:
	gO = m.G1
	if gO == 0 {
		goto Y
	}
	aq = ap
	ar = H
	as = p
Z:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	t = J
ab:
	hE = m.G1
	if hE == 0 {
		goto ac
	}
	cL = aq
ad:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
af:
	bl = t
f:
	hK = m.G1
	if hK == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 24
	cQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	B = cR
	o = cW
	bm = cS
	bn = cT
	bo = cU
	p = cV
	goto q
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = z
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = u
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = y
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 24
	m.StepsLeft = b
	return 0
r:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	i = c3
	goto s
t:
	c5 = m.G0
	bp = c5 - 48
	m.G0 = bp
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(c6+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bq+140)))
	if c7 != 0 {
		goto ah
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bq+136)))
	aC = c8
ai:
	c = bp
	C = aC
	D = base.B2i32(aC == 2)
	goto u
ah:
	aC = 2
	goto ai
v:
	br = c9
	goto w
x:
	da = m.G1
	bs = 0
	if base.B2i32(da == bs)|base.B2i32(i == bs) != 0 {
		goto aj
	}
	G = C
ak:
	fs = m.G1
	if fs == 0 {
		goto al
	}
	b6 = D
am:
	ac = G
	H = b6
	goto y
aj:
	db = m.G1
	if db == 2 {
		goto an
	}
	q = B
	aD = h
	j = o
	aE = C
ao:
	dk = m.G1
	if dk == 2 {
		goto ap
	}
	T = h
aq:
	dr = m.G1
	if dr != 0 {
		goto ar
	}
	ds = m.G0
	bt = ds - 16
	m.G0 = bt
	r = bt
	bu = base.B2i32(q+1073741824 < 0)
as:
	dt = m.G1
	if bu|dt != 0 {
		goto at
	}
	bJ = 1
	aL = q<<(uint(bJ)%32) | bJ
au:
	d6 = m.G1
	if d6 == 0 {
		goto av
	}
	V = aL
aw:
	d7 = m.G1
	if d7|V != 0 {
		goto ax
	}
	bY = 1
	aS = j<<(uint(bY)%32) | bY
ay:
	eK = m.G1
	if eK == 0 {
		goto az
	}
	X = aS
	aT = j
aA:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(T == 2) != 0 {
		goto aB
	}
	b4 = X
aC:
	fh = m.G1
	if fh == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fr = m.G1
	if fr == 1 {
		u = B
		v = o
		w = C
		x = D
		y = p
		z = 0
		goto a
	}
	G = b5
	goto ak
an:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 16
	df = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(S)))
	dh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	di = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	q = dj
	aD = di
	j = dh
	aE = dg
	goto ao
d:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aZ
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = r
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 16
	b5 = 0
	goto g
ap:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	T = dq
	goto aq
ar:
	r = aD
	bu = aD
	goto as
at:
	du = m.G1
	bv = 0
	if base.B2i32(du == bv)|base.B2i32(T == bv) != 0 {
		goto aE
	}
	bI = q
aF:
	aL = bI
	goto au
aE:
	aF = 0
	dv = m.G1
	if dv == 2 {
		goto aG
	}
	E = q
	bw = aF
	bx = aF
aH:
	dD = m.G1
	if dD == 2 {
		goto aI
	}
	aH = aF
aJ:
	dK = m.G1
	if dK == 0 {
		goto aK
	}
	U = bw
	aI = bx
aL:
	dN = m.G1
	by = 0
	if base.B2i32(dN == by)|base.B2i32(aH == by) != 0 {
		goto aM
	}
	e = U
aN:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
aP:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(aH == 1) != 0 {
		goto aQ
	}
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d5 = m.G1
	if d5 == 1 {
		aX = q
		aY = j
		aZ = 0
		goto d
	}
	bI = bH
	goto aF
aG:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(aG)))
	dB = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	E = dA
	bw = dC
	bx = dB
	goto aH
i:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bG
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = E
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aI
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	bH = 0
	goto h
aI:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aH = dJ
	goto aJ
aK:
	dL = *(*int32)(unsafe.Add(a, _consts[3]))
	dM = *(*int32)(unsafe.Add(a, _consts[2]))
	U = dM
	aI = dL
	goto aL
aM:
	m.StepsLeft = b - 1
	dO = Fn1440(m, U, aI, 10, 20)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bF = U
		bG = 0
		goto i
	}
	e = dO
	goto aN
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dR&-253953 | 57344
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dT = m.G1
	if dT == bz {
		bF = e
		bG = bz
		goto i
	}
	goto aR
aS:
	bA = E >> 31
	bB = bA ^ E - bA
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ&16384 != 0 {
		goto aT
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bB
	bD = aJ
	bE = 1
aU:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bE
	if E < 0 {
		goto aV
	}
aW:
	bH = e
	goto h
aT:
	bC = aJ&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	bD = bC
	bE = bB
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = bD & -8193
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aL
	V = base.B2i32(j+1073741824 < 0)
	goto aw
ax:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(T == 1) != 0 {
		goto aX
	}
	bX = V
aY:
	aS = bX
	goto ay
aX:
	aM = 0
	d9 = m.G1
	if d9 == 2 {
		goto aZ
	}
	F = j
	bK = aM
	bL = aM
a0:
	eh = m.G1
	if eh == 2 {
		goto a1
	}
	aO = aM
a2:
	eo = m.G1
	if eo == 0 {
		goto a3
	}
	W = bK
	aP = bL
a4:
	er = m.G1
	bM = 0
	if base.B2i32(er == bM)|base.B2i32(aO == bM) != 0 {
		goto a5
	}
	f = W
a6:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
a8:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aO == 1) != 0 {
		goto a9
	}
ba:
	ey = m.G1
	if ey == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bW = 1
	eJ = m.G1
	if eJ == bW {
		aX = V
		aY = j
		aZ = bW
		goto d
	}
	bX = bV
	goto aY
aZ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	ef = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	F = ee
	bK = eg
	bL = ef
	goto a0
k:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bU
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aP
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	bV = 0
	goto j
a1:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aO = en
	goto a2
a3:
	ep = *(*int32)(unsafe.Add(a, _consts[3]))
	eq = *(*int32)(unsafe.Add(a, _consts[2]))
	W = eq
	aP = ep
	goto a4
a5:
	m.StepsLeft = b - 1
	es = Fn1440(m, W, aP, 10, 20)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		bT = W
		bU = 0
		goto k
	}
	f = es
	goto a6
a7:
	ev = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ev&-253953 | 57344
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ex = m.G1
	if ex == bN {
		bT = f
		bU = bN
		goto k
	}
	goto ba
bb:
	bO = F >> 31
	bP = bO ^ F - bO
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ&16384 != 0 {
		goto bc
	}
	ez = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bP
	bR = aQ
	bS = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bS
	if F < 0 {
		goto be
	}
bf:
	bV = f
	goto j
bc:
	bQ = aQ&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	bR = bQ
	bS = bP
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(f))) = bR & -8193
	goto bf
az:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aS
	eL = *(*int32)(unsafe.Add(a, _consts[52]))
	X = eL
	aT = r + 8
	goto aA
aB:
	bZ = 2
	eN = m.G1
	if eN == bZ {
		goto bg
	}
	Z = aE
	aU = X
	aV = bZ
	aW = aT
bh:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bi
	}
	b0 = 0
bj:
	if base.B2i32(eW == 0)|base.B2i32(b0 == 0) != 0 {
		goto bk
	}
	b2 = Z
bl:
	e6 = m.G1
	if e6 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fg = m.G1
	if fg == 1 {
		aX = X
		aY = aT
		aZ = 2
		goto d
	}
	b4 = b3
	goto aC
bg:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	eT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = eS
	aU = eT
	aV = eU
	aW = eV
	goto bh
bn:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = b1
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aW
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	b3 = 0
	goto l
bi:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	b0 = e3
	goto bj
bk:
	b1 = 0
	m.StepsLeft = b - 1
	e4 = Fn4928(m, Z, aU, aV, aW, 10, b1)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bn
	}
	b2 = e4
	goto bl
bm:
	b3 = b2
	goto l
aD:
	m.G0 = r + 16
	b5 = b4
	goto g
al:
	ft = base.B2i32(G != 10)
	if G != 10 {
		bl = G
		goto f
	}
	b6 = ft
	goto am
z:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a0
	fv = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fv
	ad = c + 12
	goto A
B:
	fx = m.G1
	if fx == 2 {
		goto bo
	}
	a1 = ad
	a2 = 0
	af = 1932
	a3 = -1
bp:
	fG = m.G1
	fH = m.G1
	if fH == 2 {
		goto bq
	}
	b7 = 0
br:
	if base.B2i32(fG == 0)|base.B2i32(b7 == 0) != 0 {
		goto bs
	}
	b9 = af
bt:
	fQ = m.G1
	if fQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cb = 1
	f0 = m.G1
	if f0 == cb {
		u = ad
		v = o
		w = ac
		x = H
		y = p
		z = cb
		goto a
	}
	cc = ca
	goto C
bo:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 16
	fB = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	fD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	a1 = fD
	a2 = fF
	af = fC
	a3 = fE
	goto bp
bv:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = b8
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a2
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	ca = 0
	goto m
bq:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	b7 = fN
	goto br
bs:
	b8 = 0
	m.StepsLeft = b - 1
	fO = Fn4419(m, af, a1, a3, a2, b8)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bv
	}
	b9 = fO
	goto bt
bu:
	ca = b9
	goto m
D:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = base.B2i32(0 <= cd)
	a4 = cd
	goto E
F:
	ce = f2
	goto G
I:
	cg = *(*int32)(unsafe.Add(a, _consts[12]))
	f4 = base.B2i32(cg != 27)
	if cg != 27 {
		cq = f4
		cr = a5
		bd = a6
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	f6 = *(*int32)(unsafe.Add(a, uint32(a7+20)))
	ch = f6 ^ -1
	ai = base.B2i32(f5&ch == 0)
	I = a7
	s = ch
	goto J
K:
	if ai != 0 {
		cj = ai
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(I+28)))
	aj = f8
	goto L
M:
	m.StepsLeft = b - 1
	ga = Fn4380(m, aj, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		u = aj
		v = I
		w = s
		x = H
		y = p
		z = 2
		goto a
	}
	ci = ga
	goto N
P:
	ak = cj
	goto Q
R:
	ge = m.G1
	if ge == 2 {
		goto bw
	}
	a8 = ak
	a9 = 0
	am = 1932
	ba = -1
bx:
	gn = m.G1
	gp = m.G1
	if gp == 2 {
		goto by
	}
	ck = 0
bz:
	if base.B2i32(gn == 0)|base.B2i32(ck == 0) != 0 {
		goto bA
	}
	cm = am
bB:
	gy = m.G1
	if gy == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gI = m.G1
	if gI == 1 {
		u = ak
		v = I
		w = s
		x = H
		y = p
		z = 3
		goto a
	}
	co = cn
	goto S
bw:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(al)))
	gk = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a8 = gk
	a9 = gm
	am = gj
	ba = gl
	goto bx
bD:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = cl
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a9
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 16
	cn = 0
	goto n
by:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	ck = gv
	goto bz
bA:
	cl = 0
	m.StepsLeft = b - 1
	gw = Fn4419(m, am, a8, ba, a9, cl)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bD
	}
	cm = gw
	goto bB
bC:
	cn = cm
	goto n
T:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cp = base.B2i32(ao < 0)
	if ao < 0 {
		cf = cp
		a5 = ao
		a6 = s
		goto H
	}
	bb = cp
	bc = ao
	goto U
W:
	be = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gM = base.B2i32(be != -1)
	if be != -1 {
		ap = gM
		k = be
		J = bd
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cs
	gN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = cs
	cu = gN
	goto X
Y:
	if k != 0 {
		gP = *(*int32)(unsafe.Add(a, uint32(c)+44))
		gQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
		gR = *(*int32)(unsafe.Add(a, _consts[53]))
		aq = gR
		ar = gP
		as = gQ
		goto Z
	}
	bl = 2
	goto f
aa:
	bf = 0
	gT = m.G1
	if gT == 2 {
		goto bE
	}
	l = aq
	d = 12
	g = 17120428
	cv = bf
bF:
	g2 = m.G1
	if g2 == 2 {
		goto bG
	}
	K = bf
bH:
	g9 = m.G1
	if g9 == 0 {
		goto bI
	}
	cx = bf
	L = cv
bJ:
	ha = m.G1
	if ha == 0 {
		goto bK
	}
	N = L
bL:
	hb = m.G1
	cy = 0
	if base.B2i32(hb == cy)|base.B2i32(K == cy) != 0 {
		goto bM
	}
	O = g
bN:
	he = m.G1
	if he == 0 {
		goto bO
	}
	P = O
	Q = N
o:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(K == 1) != 0 {
		goto bP
	}
	au = P
bQ:
	hj = m.G1
	if hj != 0 {
		goto bR
	}
	av = au + 16
bS:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(K == 2) != 0 {
		goto bT
	}
	bh = d
bU:
	hn = m.G1
	if hn == 0 {
		goto bV
	}
bW:
	cD = av
	cE = bh
	bi = au
	cF = Q
bX:
	ho = m.G1
	if ho == 0 {
		goto bY
	}
	cG = cD
	cH = cE
	cI = bi
	cJ = cF
bZ:
	hp = m.G1
	if hp == 0 {
		goto b0
	}
	bj = cG
b1:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(K == 3) != 0 {
		goto b2
	}
b3:
	ht = m.G1
	if ht == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hD = m.G1
	if hD == 1 {
		u = aq
		v = k
		w = J
		x = ar
		y = as
		z = 4
		goto a
	}
	t = bk
	goto ab
bE:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	gZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	l = gY
	d = gZ
	g = g0
	cv = g1
	goto bF
b:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = aA
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aw
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 16
	bk = 0
	goto e
bG:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	K = g8
	goto bH
bI:
	cw = *(*int32)(unsafe.Add(a, uint32(g+32)))
	cx = base.B2i32(cw&2 == 0)
	L = cw
	goto bJ
bK:
	if cx != 0 {
		P = g
		Q = L
		goto o
	}
	if L&1 == 0 {
		cG = l
		cH = d
		cI = g
		cJ = L
		goto bZ
	}
	bg = d + 16
	if 320 < uint32(bg) {
		P = g
		Q = bg
		goto o
	}
	N = bg
	goto bL
bM:
	cz = 0
	m.StepsLeft = b - 1
	hc = Fn1446(m, l, 2, cz, g, N)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		aw = l
		ax = d
		ay = g
		az = N
		aA = cz
		goto b
	}
	O = hc
	goto bN
bO:
	hf = base.B2i32(d == 0)
	if d == 0 {
		cD = hf
		cE = d
		bi = O
		cF = N
		goto bX
	}
	base.MemoryFill(m, O+16, int32(0), d)
	bk = O
	goto e
bP:
	cA = 0
	m.StepsLeft = b - 1
	hh = Fn1446(m, l, cA, cA, P, 20)
	a = m.M
	b = m.StepsLeft
	cB = 1
	hi = m.G1
	if hi == cB {
		aw = l
		ax = d
		ay = P
		az = Q
		aA = cB
		goto b
	}
	au = hh
	goto bQ
bR:
	av = l
	goto bS
bT:
	cC = 1
	m.StepsLeft = b - 1
	hl = Fn1441(m, cC, d)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == cC {
		aw = av
		ax = d
		ay = au
		az = Q
		aA = 2
		goto b
	}
	bh = hl
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(av))) = bh
	goto bW
bY:
	bk = bi
	goto e
b0:
	hq = *(*int32)(unsafe.Add(a, _consts[45]))
	bj = hq
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn1016(m, bj, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		aw = bj
		ax = cH
		ay = cI
		az = cJ
		aA = 3
		goto b
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cK = t + 16
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(t+12))))
	if hF&2 == 0 {
		goto b5
	}
	R = cK
b6:
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	*(*int32)(unsafe.Add(a, uint32(R+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(R+4))) = as
	cL = R
	goto ad
b5:
	hG = *(*int32)(unsafe.Add(a, uint32(cK)))
	R = hG
	goto b6
ae:
	m.StepsLeft = b - 1
	hI = Fn2812(m, t)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		u = cL
		v = k
		w = t
		x = ar
		y = as
		z = 5
		goto a
	}
	goto af
ag:
	m.G0 = c + 48
	m.StepsLeft = b
	return bl
}
func Fn3500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bB, bC, bD, bE, bF, c, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, r, f int32
	var D, h, W, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, b3, b4, b5, b6, b7, b8, b9, E, ca, cb, aN int32
	var aO, X, k, n, cc, s, aP, aQ, aR, aS, t, aT, Y, Z, aa, ab int32
	var aU, ac, F, u, G, v, aV, H, w, x, I, cd, J, g, ce, cf int32
	var cg, K, L, ch, aW, ci, cj, aX, aY, aZ, i, ck, a0, cl, N, O int32
	var cm, cn, a1, co, cp, a2, cq, a3, a4, y, cr, a5, cs, a6, ad, ae int32
	var j, z, ct, a7, a8, a9, o, P, ba, A, bb, bc, cu, Q, cv, cw int32
	var cx, cy, R, B, C, cz, cA, cB, S, cC, bd, be, af, bf, bg, bh int32
	var bi, bj, bk, bl, bm, cD, ag, T, U, cE, bn, l, bo, p, bp, cF int32
	var cG, cH, cI, V, bq, ah, br, cJ, ai, aj, bs, bt, bu, bv, bw, bx int32
	var by, bz, ak, cK, bA, q, cL, al, am, an, ao, ap, aq, ar, as, at int32
	var au, cM, cN, cO, cP, cQ, cR, d, cS, cT, cU int32
	e = 0
	bB = m.G1
	if bB == 2 {
		goto d
	}
	r = l0
	f = l1
	D = l2
	h = l3
	W = l4
	av = e
	aw = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
	aF = e
	aG = e
	aH = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
e:
	b3 = m.G1
	if b3 == 2 {
		goto f
	}
	E = e
g:
	ca = m.G1
	if ca == 0 {
		goto h
	}
	X = av
	k = aE
	n = aH
i:
	cc = m.G1
	if cc == 0 {
		goto j
	}
	aR = X
	aS = az
	t = aA
	aT = aF
	Y = aJ
	Z = aK
	aa = aL
	ab = aM
k:
	aU = aR
	ac = aw
	F = ax
	u = ay
	G = aS
	v = aB
	aV = aC
	H = aD
	w = aT
	x = aG
	I = aI
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto m
	}
	J = aU
	g = aV
n:
	ce = m.G1
	if ce == 0 {
		goto o
	}
	K = J
	L = ac
p:
	ch = m.G1
	aW = 0
	if base.B2i32(ch == aW)|base.B2i32(E == aW) != 0 {
		goto q
	}
	aX = G
r:
	aY = K
	aZ = L
	i = aX
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	N = aY
	O = aZ
u:
	cm = m.G1
	if cm|O == 0 {
		goto v
	}
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(E == 1) != 0 {
		goto w
	}
	a3 = N
x:
	a4 = O
	y = a3
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	ad = a4
	ae = F
	j = H
	z = I
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	a7 = y
	a8 = ad
	a9 = u
C:
	o = a7
	P = a8
	ba = ae
	A = a9
	bb = v
	bc = x
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto E
	}
	R = ba
	B = bb
	C = bc
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(E == 2) != 0 {
		goto G
	}
	S = R
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	bf = P
	bg = S
	bh = A
J:
	bi = bf
	bj = bg
	bk = bh
	bl = B
	bm = C
K:
	cD = m.G1
	if cD == 0 {
		goto L
	}
	bA = bl
M:
	q = bA
a:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 92
	bF = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = bG
	f = b2
	D = bH
	h = bI
	W = bJ
	av = bK
	aw = bL
	ax = bM
	ay = bN
	az = bP
	aA = bO
	aB = bQ
	aC = bR
	aD = bS
	aE = bT
	aF = bU
	aG = bV
	aH = bW
	aI = bX
	aJ = bY
	aK = bZ
	aL = b0
	aM = b1
	goto e
b:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = au
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ab
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 92
	m.StepsLeft = b
	return 0
f:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	E = b9
	goto g
h:
	cb = m.G0
	aN = cb - 512
	m.G0 = aN
	aO = f - r
	X = base.B2i32(uint32(aO) <= 255)
	k = aN
	n = aO
	goto i
j:
	if X == 0 {
		goto O
	}
	s = *(*int32)(unsafe.Add(a, uint32(D+60)))
	base.MemoryFill(m, h, n+1, int32(256))
	aP = base.B2i32(r != f)
	if aP == 0 {
		goto P
	}
	aQ = 0
	aR = aP
	aS = aQ
	t = s
	aT = aQ
	Y = s + 12
	Z = s + 8
	aa = s + 28
	ab = s + 40
	goto k
O:
	q = -6
	goto a
P:
	q = 0
	goto a
m:
	J = base.B2i32(W == 0)
	g = r + w
	goto n
o:
	if J != 0 {
		aY = J
		aZ = ac
		i = G
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(D+72)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	K = cf
	L = cg
	goto p
q:
	m.StepsLeft = b - 1
	ci = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, K, g, f, k, t)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		al = K
		am = L
		an = F
		ao = u
		ap = G
		aq = v
		ar = H
		as = x
		at = I
		au = 0
		goto b
	}
	aX = ci
	goto r
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	N = a0
	O = base.B2i32(a0 != cl)
	goto u
v:
	cn = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto Q
	}
	a1 = 0
R:
	a4 = cn
	y = a1
	goto y
Q:
	a1 = N
	goto R
w:
	m.StepsLeft = b - 1
	cp = Fn3529(m, g, f, t)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cq = m.G1
	if cq == a2 {
		al = N
		am = O
		an = F
		ao = u
		ap = i
		aq = v
		ar = H
		as = x
		at = I
		au = a2
		goto b
	}
	a3 = cp
	goto x
z:
	a5 = f - g
	cs = base.B2i32(uint32(f) < uint32(y+g))
	if uint32(f) < uint32(y+g) {
		goto S
	}
	a6 = y
T:
	ad = a5
	ae = cs
	j = a6
	z = base.B2i32(i <= 0)
	goto A
S:
	a6 = a5
	goto T
B:
	if z != 0 {
		bi = ad
		bj = ae
		bk = u
		bl = v
		bm = x
		goto K
	}
	a7 = k
	a8 = i
	a9 = k + 272
	goto C
E:
	Q = 1
	cv = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cv != Q {
		q = Q
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if j != cw {
		q = Q
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	cy = *(*int32)(unsafe.Add(a, uint32(o+8)))
	R = cy
	B = Q
	C = cx
	goto F
G:
	m.StepsLeft = b - 1
	cA = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, R, A, t)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		al = o
		am = P
		an = R
		ao = A
		ap = i
		aq = B
		ar = j
		as = C
		at = z
		au = 2
		goto b
	}
	S = cA
	goto H
I:
	bd = base.B2i32(S != j)
	if S != j {
		q = B
		goto a
	}
	be = A + 18
	af = P - 1
	if af != 0 {
		o = o + 20
		P = af
		ba = bd
		A = be
		bb = B
		bc = C
		goto D
	}
	bf = af
	bg = bd
	bh = be
	goto J
L:
	if 0 < j {
		goto U
	}
	bv = bi
	bw = bj
	bx = bk
	by = bm
V:
	bz = 0
	ak = j + w
	cK = base.B2i32(uint32(ak) < uint32(n))
	if uint32(ak) < uint32(n) {
		aU = cK
		ac = bv
		F = bw
		u = bx
		G = i
		v = bz
		aV = g
		H = j
		w = ak
		x = by
		I = z
		goto l
	}
	bA = bz
	goto M
U:
	ag = i & 3
	T = 0
	U = k + 272
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	bn = T + w
	l = n - bn
	*(*uint8)(unsafe.Add(a, uint32(cE+h))) = uint8(l)
	if z != 0 {
		aj = bn
		goto c
	}
	bo = 0
	if 4 <= uint32(i) {
		goto X
	}
	bq = bo
Y:
	ah = U + bq*18
	br = ag
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(cJ+h))) = uint8(l)
	ai = br - 1
	if ai != 0 {
		ah = ah + 18
		br = ai
		goto Z
	}
	aj = ai
c:
	bs = 1
	bt = U + bs
	bu = T + bs
	if bu < j {
		T = bu
		U = bt
		goto W
	}
	bv = aj
	bw = bt
	bx = l
	by = ag
	goto V
X:
	p = U
	bp = bo
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(cF+h))) = uint8(l)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(p+18))))
	*(*uint8)(unsafe.Add(a, uint32(cG+h))) = uint8(l)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p+36))))
	*(*uint8)(unsafe.Add(a, uint32(cH+h))) = uint8(l)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(p+54))))
	*(*uint8)(unsafe.Add(a, uint32(cI+h))) = uint8(l)
	V = bp + 4
	if i&2147483644 != V {
		p = p + 72
		bp = V
		goto aa
	}
	if ag == 0 {
		aj = V
		goto c
	}
	bq = V
	goto Y
N:
	m.G0 = k + 512
	m.StepsLeft = b
	return q
}
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, cq, cr, cs, ct, cu, d, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, b, e, t, X, a8, au, av, aw, a9, ax, ay, cG, cH, cI int32
	var cJ, cK, cL, cM, o, cN, cO, ba, bb, cP, Y, i, cQ, bc, az, bd int32
	var be, cR, aA, bf, bg, aB, aC, aD, aE, aF, aG, aH, cS, bh, cT, bi int32
	var bj, aI, bk, u, aJ, Z, cU, aK, cV, bl, bm, p, aa, q, cW, bn int32
	var bo, cX, cY, bp, cZ, aL, bq, br, bs, c0, bt, bu, bv, bw, aM, v int32
	var J, K, c1, bx, by, aN, c2, bz, c3, c4, ab, bA, bB, bC, ac, bD int32
	var c5, bE, c6, ad, L, aO, N, O, c7, ae, c8, bF, c9, da, h, db int32
	var aP, dc, dd, af, de, bG, bH, df, dg, dh, bI, di, bJ, bK, bL, w int32
	var bM, r, bN, aQ, aR, dj, bO, x, ag, dk, bP, dl, n, dm, dn, do int32
	var dp, dq, j, dr, ds, dt, du, dv, dw, dx, dy, dz, f, P, aS, ah int32
	var aT, bQ, bR, bS, aU, dA, dB, dC, dD, dE, dF, dG, aV, dH, dI, bT int32
	var dJ, dK, dL, bU, bV, dM, dN, ai, aj, aW, aX, dO, bW, dP, dQ, bX int32
	var dR, bY, dS, bZ, dT, dU, dV, ak, aY, aZ, a0, dW, dX, b0, dY, b1 int32
	var dZ, b2, b3, b4, b5, b6, d0, d1, d2, d3, d4, d5, k, d6, d7, d8 int32
	var d9, ea, eb, b7, ec, b8, Q, al, am, y, ed, a1, ee, ef, eg, eh int32
	var ei, R, ej, ek, el, em, a2, z, A, b9, en, eo, ep, eq, er, es int32
	var et, S, eu, ev, ca, s, cb, ew, cc, cd, ex, ey, an, ez, ce, eA int32
	var eB, T, eC, eD, eE, U, ao, eF, eG, cf, eH, V, eI, a3, a4, a5 int32
	var eJ, eK, eL, cg, ch, ci, eM, eN, eO, ap, aq, ar, as, eP, eQ, eR int32
	var eS, eT, eU, W, eV, eW, eX, cj, eY, at, eZ, ck, cl, cm, a6, cn int32
	var e0, e1, e2, e3, e4, e5, B, C, D, E, F, G, H, I, e6, e7 int32
	var e8, e9, fa, fb, g, fc, fd, fe int32
	var ff, co, cp, a7 int64
	l = 0
	cq = m.G1
	if cq == 2 {
		goto i
	}
	b = l0
	e = l1
	t = l2
	X = l3
	a8 = l
	au = l
	av = l
	aw = l
	a9 = l
	ax = l
	ay = l
j:
	cG = m.G1
	if cG == 2 {
		goto k
	}
	o = l
l:
	cN = m.G1
	if cN == 0 {
		goto m
	}
	Y = a8
	i = a9
n:
	cQ = m.G1
	if cQ == 0 {
		goto o
	}
	aB = X
	aC = Y
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
p:
	cS = m.G1
	bh = 0
	if base.B2i32(cS == bh)|base.B2i32(o == bh) != 0 {
		goto q
	}
r:
	bi = aB
	bj = aC
	aI = aD
	bk = aE
	u = aF
	aJ = aG
	Z = aH
s:
	cU = m.G1
	if cU != 0 {
		goto t
	}
	aK = base.B2i32(uint32(t) <= uint32(e))
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	p = aK
	aa = bj
	q = bk
w:
	cW = m.G1
	if cW == 0 {
		goto x
	}
	aM = aa
	v = aI
	J = aJ
	K = Z
y:
	c1 = m.G1
	if c1|aM == 0 {
		goto z
	}
	aN = aM
A:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	bB = p
	bC = aN
E:
	ac = bB
	bD = bC
F:
	c5 = m.G1
	if c5 == 0 {
		goto G
	}
	ad = ac
	L = bD
	aO = v
	N = J
	O = K
c:
	c7 = m.G1
	if c7 != 0 {
		goto H
	}
	ae = 0
I:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(o == 2) != 0 {
		goto J
	}
	h = ad
K:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(o == 3) != 0 {
		goto L
	}
	af = L
M:
	de = m.G1
	if de == 0 {
		goto N
	}
	bK = af
	bL = q
O:
	w = h
	bM = bK
	r = ae
	bN = bL
	aQ = N
	aR = O
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	x = bM
	ag = bN
R:
	dk = m.G1
	if ag != 0 {
		goto S
	}
	bP = 1
T:
	if bP != 0 {
		goto U
	}
V:
	eb = m.G1
	if eb == 0 {
		goto W
	}
	Q = ag
	al = u
	am = aQ
	y = aR
X:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(o == 5) != 0 {
		goto Y
	}
	at = al
Z:
	eZ = m.G1
	if eZ == 0 {
		goto aa
	}
d:
	e2 = m.G1
	if e2 == 0 {
		goto ab
	}
e:
	e5 = m.G1
	if e5 == 0 {
		goto ac
	}
ad:
	m.StepsLeft = c
	return
i:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 44
	cu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = cv
	e = cF
	t = cw
	X = cx
	a8 = cy
	au = cz
	av = cA
	aw = cE
	a9 = cB
	ax = cD
	ay = cC
	goto j
a:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = I
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = F
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 44
	m.StepsLeft = c
	return
k:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	o = cM
	goto l
m:
	cO = m.G0
	ba = 32
	bb = cO - ba
	m.G0 = bb
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b+208))))
	Y = base.B2i32(cP&ba == 0)
	i = bb
	goto n
o:
	if Y != 0 {
		bi = X
		bj = Y
		aI = au
		bk = av
		u = aw
		aJ = ax
		Z = ay
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+36)))
	az = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+116)))
	be = i + 16
	cR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bf = cR - aA
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aA - az
	bg = az - bc
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bg
	aB = bg
	aC = bc
	aD = az
	aE = bd
	aF = bf
	aG = aA
	aH = be
	goto p
q:
	m.StepsLeft = c - 1
	Fn3655(m, b, 16936502, i)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		B = aB
		C = aC
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = 0
		goto a
	}
	goto r
t:
	aK = bi
	goto u
v:
	if aK != 0 {
		goto e
	}
	bl = b + 152
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = bm
	aa = base.B2i32(bm == 0)
	q = bl
	goto w
x:
	if aa != 0 {
		ad = p
		L = aa
		aO = aI
		N = aJ
		O = Z
		goto c
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bo <= bn {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(cY+bo-1))))
	cZ = base.B2i32(bp == 10)
	aL = *(*int32)(unsafe.Add(a, uint32(b+164)))
	bq = cZ + aL
	if bp == 10 {
		bt = bq
		bu = bn
		bv = aL
		goto af
	}
	br = bq
	bs = aL
ag:
	c0 = *(*int32)(unsafe.Add(a, uint32(b+168)))
	bt = br
	bu = c0
	bv = bs
af:
	bw = *(*int32)(unsafe.Add(a, uint32(b+116)))
	aM = base.B2i32(bw != bt)
	v = bu
	J = bw
	K = bv
	goto y
ae:
	cX = *(*int32)(unsafe.Add(a, uint32(b+164)))
	br = cX
	bs = Z
	goto ag
z:
	bx = *(*int32)(unsafe.Add(a, uint32(b+36)))
	by = base.B2i32(v == e-bx)
	if v == e-bx {
		ac = p
		bD = by
		goto F
	}
	aN = by
	goto A
B:
	m.StepsLeft = c - 1
	Fn3656(m, b, 321, 7737)
	a = m.M
	c = m.StepsLeft
	bz = 1
	c3 = m.G1
	if c3 == bz {
		B = p
		C = aN
		D = v
		E = q
		F = u
		G = J
		H = K
		I = bz
		goto a
	}
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, uint32(b+152)))
	bA = base.B2i32(ab == 0)
	if ab == 0 {
		ad = ab
		L = bA
		aO = v
		N = J
		O = K
		goto c
	}
	bB = ab
	bC = bA
	goto E
G:
	bE = ac + 8
	c6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	w = ac
	bM = bE
	r = c6
	bN = q
	aQ = J
	aR = K
	goto P
H:
	ae = aO
	goto I
J:
	bF = 1
	m.StepsLeft = c - 1
	c9 = Fn1441(m, bF, 16)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == bF {
		B = ad
		C = L
		D = ae
		E = q
		F = u
		G = N
		H = O
		I = 2
		goto a
	}
	h = c9
	goto K
L:
	aP = 1
	m.StepsLeft = c - 1
	dc = Fn1441(m, aP, aP)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == aP {
		B = h
		C = L
		D = ae
		E = q
		F = u
		G = N
		H = O
		I = 3
		goto a
	}
	af = dc
	goto M
N:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = af
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	bH = *(*int32)(unsafe.Add(a, uint32(b+128)))
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bH != df {
		goto ah
	}
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(b+116)))
	*(*int32)(unsafe.Add(a, uint32(b+156))) = dh
	bI = b + 160
	di = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bJ = e - di
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	bK = bI
	bL = bJ
	goto O
ah:
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if dg != 1 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bH
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto ak
Q:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	bO = t - e
	x = bO
	ag = base.B2i32(r <= bO^2147483647)
	goto R
S:
	bP = dk
	goto T
U:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(o == 4) != 0 {
		goto al
	}
am:
	ea = m.G1
	if ea == 0 {
		goto d
	}
	goto V
al:
	n = 0
	dm = m.G1
	if dm == 2 {
		goto an
	}
	f = b
	P = n
	aS = 16832968
	ah = n
	aT = n
	bQ = n
	bR = n
	bS = n
	aU = n
ao:
	dA = m.G1
	if dA == 2 {
		goto ap
	}
	aV = n
aq:
	dH = m.G1
	if dH == 0 {
		goto ar
	}
	ai = P
	aj = bQ
	aW = bR
	aX = bS
as:
	dO = m.G1
	bW = 0
	if base.B2i32(dO == bW)|base.B2i32(aV == bW) != 0 {
		goto at
	}
	bX = ai
au:
	dR = m.G1
	if dR == 0 {
		goto av
	}
	ak = f
	aY = bX
	aZ = aT
	a0 = aU
aw:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aV == 1) != 0 {
		goto ax
	}
	b1 = ak
ay:
	dZ = m.G1
	if dZ == 0 {
		goto az
	}
f:
	d9 = m.G1
	if d9 == 1 {
		B = w
		C = x
		D = r
		E = ag
		F = u
		G = aQ
		H = aR
		I = 4
		goto a
	}
	goto am
an:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 36
	dq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	du = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = dr
	P = dz
	aS = ds
	ah = dt
	aT = du
	bQ = dv
	bR = dw
	bS = dx
	aU = dy
	goto ao
g:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = b6
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = b5
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 36
	goto f
ap:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aV = dG
	goto aq
ar:
	dI = m.G0
	bT = dI - 16
	m.G0 = bT
	if P != 0 {
		goto aA
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f+40)))
	dL = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bU = dK - dL
	bV = f + 116
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(bV)))
	dN = *(*int32)(unsafe.Add(a, uint32(f+148)))
	ai = dN
	aj = bT
	aW = bU
	aX = dM
	goto as
aA:
	dJ = *(*int32)(unsafe.Add(a, uint32(P+12)))
	bU = dJ
	bV = P + 8
	goto aB
at:
	m.StepsLeft = c - 1
	dP = Fn1903(m, ai)
	a = m.M
	c = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		b2 = f
		b3 = ai
		b4 = aT
		b5 = aU
		b6 = 0
		goto g
	}
	bX = dP
	goto au
av:
	bY = f + 208
	dS = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dS | 512
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	bZ = f + 212
	dT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dU = *(*int32)(unsafe.Add(a, uint32(f+124)))
	dV = *(*int32)(unsafe.Add(a, uint32(f+128)))
	ak = dV
	aY = bZ
	aZ = dT
	a0 = dU
	goto aw
ax:
	m.StepsLeft = c - 1
	dX = Fn1015(m, aZ, a0, aX, aW, ak, aS, ah)
	a = m.M
	c = m.StepsLeft
	b0 = 1
	dY = m.G1
	if dY == b0 {
		b2 = ak
		b3 = aY
		b4 = aZ
		b5 = a0
		b6 = b0
		goto g
	}
	b1 = dX
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(aY))) = b1
	m.G0 = aj + 16
	goto f
W:
	b7 = w + 12
	ec = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = x + r
	Q = b8
	al = b8 + 1
	am = b7
	y = ec
	goto X
Y:
	a1 = 0
	ee = m.G1
	if ee == 2 {
		goto aC
	}
	a2 = y
	z = al
	A = 1
	b9 = a1
	co = 0
aD:
	en = m.G1
	if en == 2 {
		goto aE
	}
	S = a1
aF:
	eu = m.G1
	if eu == 0 {
		goto aG
	}
	s = b9
	cb = a1
	a7 = co
aH:
	ew = m.G1
	if ew == 0 {
		goto aI
	}
	an = a2
aJ:
	ez = m.G1
	ce = 0
	if base.B2i32(ez == ce)|base.B2i32(S == ce) != 0 {
		goto aK
	}
aL:
	eB = m.G1
	if eB == 0 {
		goto aM
	}
	T = an
aN:
	eC = m.G1
	if eC == 0 {
		goto aO
	}
	U = z
	ao = A
aP:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(S == 1) != 0 {
		goto aQ
	}
	V = ao
aR:
	eI = m.G1
	if eI == 0 {
		goto aS
	}
	a3 = T
	a4 = U
	a5 = V
aT:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(S == 2) != 0 {
		goto aU
	}
aV:
	eL = m.G1
	if eL == 0 {
		goto aW
	}
	cg = a3
	ch = a4
	ci = a5
aX:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(S == 3) != 0 {
		goto aY
	}
aZ:
	eO = m.G1
	if eO == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eY = m.G1
	if eY == 1 {
		B = w
		C = x
		D = r
		E = Q
		F = al
		G = am
		H = y
		I = 5
		goto a
	}
	at = cj
	goto Z
aC:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 24
	ei = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(R)))
	ek = *(*int32)(unsafe.Add(a, uint32(R)+8))
	el = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ff = *(*int64)(unsafe.Add(a, uint32(R)+16))
	em = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a2 = ej
	z = em
	A = ek
	b9 = el
	co = ff
	goto aD
b:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = as
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ap
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = a7
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	cj = 0
	goto h
aE:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	S = et
	goto aF
aG:
	ev = m.G0
	ca = ev - 16
	m.G0 = ca
	cp = base.I64_extend_i32_u(z) * base.I64_extend_i32_u(A)
	s = ca
	cb = base.B2i32(int64(uint64(cp)>>32) == 0)
	a7 = cp
	goto aH
aI:
	if cb != 0 {
		T = a2
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, _consts[25]))
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	if cd != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	an = cc
	goto aJ
a1:
	ex = *(*int32)(unsafe.Add(a, uint32(cd+552)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+12))))
	if ey&32 != 0 {
		a3 = cc
		a4 = z
		a5 = A
		goto aT
	}
	goto a2
aK:
	m.StepsLeft = c - 1
	Fn1433(m, an, 16781206, s)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		ap = an
		aq = z
		ar = A
		as = 0
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	eD = *(*int32)(unsafe.Add(a, _consts[8]))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+552)))
	U = eE
	ao = base.I32_wrap_i64(a7)
	goto aP
aQ:
	m.StepsLeft = c - 1
	eG = Fn1473(m, U, T, ao)
	a = m.M
	c = m.StepsLeft
	cf = 1
	eH = m.G1
	if eH == cf {
		ap = T
		aq = U
		ar = ao
		as = cf
		goto b
	}
	V = eG
	goto aR
aS:
	if V == 0 {
		cg = T
		ch = U
		ci = V
		goto aX
	}
	m.G0 = s + 16
	cj = V
	goto h
aU:
	m.StepsLeft = c - 1
	Fn1434(m)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		ap = a3
		aq = a4
		ar = a5
		as = 2
		goto b
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = c - 1
	Fn1431(m)
	a = m.M
	c = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		ap = cg
		aq = ch
		ar = ci
		as = 3
		goto b
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ck = w + 8
	*(*int32)(unsafe.Add(a, uint32(ck))) = Q
	*(*int32)(unsafe.Add(a, uint32(am))) = at
	if x != 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(ck))) = Q
	e0 = *(*int32)(unsafe.Add(a, uint32(am)))
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+e0))) = uint8(e1)
	goto d
a3:
	cl = -1
	if uint32(r+y) < uint32(e) {
		goto a5
	}
	cm = e - y
a6:
	if uint32(e) < uint32(y) {
		goto a7
	}
	a6 = cm
a8:
	if a6 == -1 {
		goto a9
	}
	cn = at + a6
ba:
	base.MemoryCopy(m, r+at, cn, x)
	goto a4
a5:
	cm = cl
	goto a6
a7:
	a6 = cl
	goto a8
a9:
	cn = e
	goto ba
ab:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	e3 = *(*int32)(unsafe.Add(a, uint32(b+116)))
	*(*int32)(unsafe.Add(a, uint32(b+164))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(b+168))) = t - e4
	goto e
ac:
	m.G0 = i + 32
	goto ad
}
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ck, cl, cm, cn, co, l, cp, cq, cr, cs, d, e, aH, aI, ct int32
	var cu, cv, cw, cx, cy, cz, n, cA, cB, aJ, J, g, cC, cD, aK, aL int32
	var K, cE, f, aM, cF, aN, aO, cG, cH, aP, cI, cJ, aQ, aR, aS, L int32
	var o, aT, N, O, P, p, aU, q, r, aV, aW, aX, cK, Q, aY, cL int32
	var cM, aZ, cN, cO, a0, cP, cQ, a1, a2, a3, R, s, a4, S, T, U int32
	var t, a5, u, v, w, a6, cR, cS, a7, cT, cU, a8, cV, cW, a9, cX int32
	var cY, ba, bb, bc, V, x, bd, W, X, Y, y, be, z, A, bf, bg int32
	var Z, bh, aa, ab, cZ, bi, c0, c1, bj, c2, c3, ac, ad, bk, c4, c5 int32
	var bl, ae, bm, bn, bo, bp, af, bq, ag, ah, c6, br, c7, c8, bs, c9 int32
	var da, ai, aj, bt, db, dc, bu, ak, bv, bw, al, bx, dd, de, by, am int32
	var bz, an, ao, df, bA, dg, dh, bB, di, dj, ap, aq, bC, dk, dl, bD int32
	var ar, bE, bF, bG, dm, dn, bH, bI, as, bJ, at, au, do, bK, dp, dq int32
	var bL, dr, ds, av, aw, bM, dt, du, bN, ax, bO, bP, bQ, dv, dw, dx int32
	var bR, ay, dy, dz, dA, dB, dC, bS, dD, dE, bT, bU, dF, dG, dH, dI int32
	var dJ, dK, dL, bV, dM, dN, bW, dO, bX, B, h, dP, dQ, bY, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, bZ, d0, d1, d2, b0, d3, i, d4, az int32
	var d5, d6, d7, d8, d9, b1, ea, eb, b2, b3, ec, ed, ee, ef, eg, eh int32
	var ei, b4, ej, ek, b5, el, b6, C, j, em, en, b7, eo, ep, eq, er int32
	var es, et, eu, ev, ew, b8, ex, ey, ez, b9, ca, eA, D, eB, eC, eD int32
	var eE, cb, cc, cd, eF, ce, cf, cg, aA, E, ch, aB, aC, aD, F, ci int32
	var G, H, cj, c, eG, aE, aF, aG, eH, eI, eJ, eK, eL, eM, I, eN int32
	var eO, eP int32
	k = 0
	ck = m.G1
	if ck == 2 {
		goto i
	}
	d = l0
	e = l1
	aH = k
	aI = k
j:
	ct = m.G1
	if ct == 2 {
		goto k
	}
	n = k
l:
	cA = m.G1
	if cA == 0 {
		goto m
	}
	J = aH
	g = aI
n:
	cC = m.G1
	if cC == 0 {
		goto o
	}
	f = J
	aM = k
p:
	cF = m.G1
	if cF == 0 {
		goto q
	}
r:
	dx = m.G1
	bR = 0
	if base.B2i32(dx == bR)|base.B2i32(n == bR) != 0 {
		goto s
	}
	i = e
t:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	D = d
v:
	eB = m.G1
	if eB == 0 {
		goto w
	}
x:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	eE = m.G1
	if eE == 0 {
		goto A
	}
	cb = D
	cc = i
	cd = f
B:
	eF = m.G1
	if eF == 0 {
		goto C
	}
	cj = cd
D:
	c = cj
a:
	eG = m.G1
	if eG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = cp
	e = cq
	aH = cr
	aI = cs
	goto j
b:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aG
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	m.StepsLeft = b
	return 0
k:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	n = cz
	goto l
m:
	cB = m.G0
	aJ = cB - 16
	m.G0 = aJ
	J = base.B2i32(d != e)
	g = aJ
	goto n
o:
	if J == 0 {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = 8
	aL = 127
	K = int32(uint32(cD)>>(uint(aK)%32)) & aL
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if K != int32(uint32(cE)>>(uint(aK)%32))&aL {
		goto G
	}
	f = K
	aM = K - 59
	goto p
F:
	c = 0
	goto a
G:
	c = -1
	goto a
q:
	switch aM {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	default:
	case 9:
		goto M
	case 42:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 52:
		goto Q
	}
	goto r
Q:
	bQ = 24
	dv = *(*int32)(unsafe.Add(a, uint32(d+bQ)))
	dw = *(*int32)(unsafe.Add(a, uint32(e+bQ)))
	c = base.B2i32(dv != dw)
	goto a
P:
	bH = 1
	bI = 24
	as = *(*int32)(unsafe.Add(a, uint32(d+bI)))
	bJ = 8
	at = *(*int32)(unsafe.Add(a, uint32(as+bJ)))
	au = *(*int32)(unsafe.Add(a, uint32(e+bI)))
	do = *(*int32)(unsafe.Add(a, uint32(au+bJ)))
	if at != do {
		c = bH
		goto a
	}
	bK = 4
	dp = *(*int32)(unsafe.Add(a, uint32(as+bK)))
	dq = *(*int32)(unsafe.Add(a, uint32(au+bK)))
	if dp != dq {
		c = bH
		goto a
	}
	bL = 12
	dr = *(*int32)(unsafe.Add(a, uint32(as+bL)))
	ds = *(*int32)(unsafe.Add(a, uint32(au+bL)))
	if at != 0 {
		goto R
	}
S:
	bP = 0
T:
	c = base.B2i32(bP != 0)
	goto a
O:
	bG = 4
	dm = *(*int32)(unsafe.Add(a, uint32(d+bG)))
	dn = *(*int32)(unsafe.Add(a, uint32(e+bG)))
	c = base.B2i32(dm != dn)
	goto a
M:
	al = 1
	bx = 28
	dd = *(*int32)(unsafe.Add(a, uint32(d+bx)))
	de = *(*int32)(unsafe.Add(a, uint32(e+bx)))
	if dd != de {
		c = al
		goto a
	}
	by = 24
	am = *(*int32)(unsafe.Add(a, uint32(d+by)))
	bz = 8
	an = *(*int32)(unsafe.Add(a, uint32(am+bz)))
	ao = *(*int32)(unsafe.Add(a, uint32(e+by)))
	df = *(*int32)(unsafe.Add(a, uint32(ao+bz)))
	if an != df {
		c = al
		goto a
	}
	bA = 4
	dg = *(*int32)(unsafe.Add(a, uint32(am+bA)))
	dh = *(*int32)(unsafe.Add(a, uint32(ao+bA)))
	if dg != dh {
		c = al
		goto a
	}
	bB = 12
	di = *(*int32)(unsafe.Add(a, uint32(am+bB)))
	dj = *(*int32)(unsafe.Add(a, uint32(ao+bB)))
	if an != 0 {
		goto U
	}
V:
	bF = 0
W:
	c = base.B2i32(bF != 0)
	goto a
N:
	bo = 1
	bp = 24
	af = *(*int32)(unsafe.Add(a, uint32(d+bp)))
	bq = 8
	ag = *(*int32)(unsafe.Add(a, uint32(af+bq)))
	ah = *(*int32)(unsafe.Add(a, uint32(e+bp)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ah+bq)))
	if ag != c6 {
		c = bo
		goto a
	}
	br = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(af+br)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ah+br)))
	if c7 != c8 {
		c = bo
		goto a
	}
	bs = 12
	c9 = *(*int32)(unsafe.Add(a, uint32(af+bs)))
	da = *(*int32)(unsafe.Add(a, uint32(ah+bs)))
	if ag != 0 {
		goto X
	}
Y:
	bw = 0
Z:
	c = base.B2i32(bw != 0)
	goto a
L:
	bf = 1
	bg = 24
	Z = *(*int32)(unsafe.Add(a, uint32(d+bg)))
	bh = 8
	aa = *(*int32)(unsafe.Add(a, uint32(Z+bh)))
	ab = *(*int32)(unsafe.Add(a, uint32(e+bg)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab+bh)))
	if aa != cZ {
		c = bf
		goto a
	}
	bi = 4
	c0 = *(*int32)(unsafe.Add(a, uint32(Z+bi)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ab+bi)))
	if c0 != c1 {
		c = bf
		goto a
	}
	bj = 12
	c2 = *(*int32)(unsafe.Add(a, uint32(Z+bj)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ab+bj)))
	if aa != 0 {
		goto aa
	}
ab:
	bn = 0
ac:
	c = base.B2i32(bn != 0)
	goto a
K:
	w = 1
	a6 = 28
	cR = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	cS = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	if cR != cS {
		c = w
		goto a
	}
	a7 = 32
	cT = *(*int32)(unsafe.Add(a, uint32(d+a7)))
	cU = *(*int32)(unsafe.Add(a, uint32(e+a7)))
	if cT != cU {
		c = w
		goto a
	}
	a8 = 36
	cV = *(*int32)(unsafe.Add(a, uint32(d+a8)))
	cW = *(*int32)(unsafe.Add(a, uint32(e+a8)))
	if cV != cW {
		c = w
		goto a
	}
	a9 = 40
	cX = *(*int32)(unsafe.Add(a, uint32(d+a9)))
	cY = *(*int32)(unsafe.Add(a, uint32(e+a9)))
	if cX != cY {
		c = w
		goto a
	}
	ba = 24
	bb = *(*int32)(unsafe.Add(a, uint32(d+ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(e+ba)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if x == 0 {
		z = V
		A = x
		goto c
	}
	if V != x {
		z = V
		A = x
		goto c
	}
	bd = 1
	W = bb + bd
	X = bc + bd
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if y == 0 {
		z = Y
		A = y
		goto c
	}
	be = 1
	if Y == y {
		W = W + be
		X = X + be
		goto ad
	}
	z = Y
	A = y
c:
	c = base.B2i32(A-z != 0)
	goto a
J:
	Q = 1
	aY = 28
	cL = *(*int32)(unsafe.Add(a, uint32(d+aY)))
	cM = *(*int32)(unsafe.Add(a, uint32(e+aY)))
	if cL != cM {
		c = Q
		goto a
	}
	aZ = 32
	cN = *(*int32)(unsafe.Add(a, uint32(d+aZ)))
	cO = *(*int32)(unsafe.Add(a, uint32(e+aZ)))
	if cN != cO {
		c = Q
		goto a
	}
	a0 = 36
	cP = *(*int32)(unsafe.Add(a, uint32(d+a0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e+a0)))
	if cP != cQ {
		c = Q
		goto a
	}
	a1 = 24
	a2 = *(*int32)(unsafe.Add(a, uint32(d+a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e+a1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if s == 0 {
		u = R
		v = s
		goto d
	}
	if R != s {
		u = R
		v = s
		goto d
	}
	a4 = 1
	S = a2 + a4
	T = a3 + a4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if t == 0 {
		u = U
		v = t
		goto d
	}
	a5 = 1
	if U == t {
		S = S + a5
		T = T + a5
		goto ae
	}
	u = U
	v = t
d:
	c = base.B2i32(v-u != 0)
	goto a
I:
	aV = 28
	aW = *(*int32)(unsafe.Add(a, uint32(e+aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(d+aV)))
	cK = base.B2i32(aW == aX)
	if aW == aX {
		cb = d
		cc = e
		cd = cK
		goto B
	}
	c = 1
	goto a
H:
	aN = 1
	aO = 28
	cG = *(*int32)(unsafe.Add(a, uint32(d+aO)))
	cH = *(*int32)(unsafe.Add(a, uint32(e+aO)))
	if cG != cH {
		c = aN
		goto a
	}
	aP = 32
	cI = *(*int32)(unsafe.Add(a, uint32(d+aP)))
	cJ = *(*int32)(unsafe.Add(a, uint32(e+aP)))
	if cI != cJ {
		c = aN
		goto a
	}
	aQ = 24
	aR = *(*int32)(unsafe.Add(a, uint32(d+aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(e+aQ)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if o == 0 {
		q = L
		r = o
		goto e
	}
	if L != o {
		q = L
		r = o
		goto e
	}
	aT = 1
	N = aR + aT
	O = aS + aT
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if p == 0 {
		q = P
		r = p
		goto e
	}
	aU = 1
	if P == p {
		N = N + aU
		O = O + aU
		goto af
	}
	q = P
	r = p
e:
	c = base.B2i32(r-q != 0)
	goto a
aa:
	ac = c2
	ad = c3
	bk = aa
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bl = c4 - c5
	if bl != 0 {
		bn = bl
		goto ac
	}
	ae = 1
	bm = bk - ae
	if bm != 0 {
		ac = ac + ae
		ad = ad + ae
		bk = bm
		goto ag
	}
	goto ab
X:
	ai = c9
	aj = da
	bt = ag
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bu = db - dc
	if bu != 0 {
		bw = bu
		goto Z
	}
	ak = 1
	bv = bt - ak
	if bv != 0 {
		ai = ai + ak
		aj = aj + ak
		bt = bv
		goto ah
	}
	goto Y
U:
	ap = di
	aq = dj
	bC = an
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bD = dk - dl
	if bD != 0 {
		bF = bD
		goto W
	}
	ar = 1
	bE = bC - ar
	if bE != 0 {
		ap = ap + ar
		aq = aq + ar
		bC = bE
		goto ai
	}
	goto V
R:
	av = dr
	aw = ds
	bM = at
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bN = dt - du
	if bN != 0 {
		bP = bN
		goto T
	}
	ax = 1
	bO = bM - ax
	if bO != 0 {
		av = av + ax
		aw = aw + ax
		bM = bO
		goto aj
	}
	goto S
s:
	ay = 0
	dy = m.G1
	if dy == 2 {
		goto ak
	}
	bT = ay
	bU = ay
al:
	dF = m.G1
	if dF == 2 {
		goto am
	}
	bV = ay
an:
	dM = m.G1
	if dM == 0 {
		goto ao
	}
	B = bT
	h = bU
ap:
	dP = m.G1
	if dP == 0 {
		goto aq
	}
ar:
	dQ = m.G1
	bY = 0
	if base.B2i32(dQ == bY)|base.B2i32(bV == bY) != 0 {
		goto as
	}
at:
	dS = m.G1
	if dS == 0 {
		goto au
	}
av:
	dT = m.G1
	if dT == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d3 = m.G1
	if d3 == 1 {
		aE = d
		aF = e
		aG = 0
		goto b
	}
	i = b0
	goto t
ak:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(bS)))
	dE = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = dE
	bU = dD
	goto al
ax:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = h
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = B
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 8
	b0 = 0
	goto g
am:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bV = dL
	goto an
ao:
	dN = m.G0
	bW = dN - 16
	m.G0 = bW
	if uint32(f) <= 111 {
		goto ay
	}
	bX = 0
az:
	B = bX
	h = bW
	goto ap
ay:
	dO = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[54])))
	bX = dO
	goto az
aq:
	if B != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1035(m, 16863176, h)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto ax
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.G0 = h + 16
	b0 = B
	goto g
u:
	az = 0
	d5 = m.G1
	if d5 == 2 {
		goto aA
	}
	b2 = az
	b3 = az
aB:
	ec = m.G1
	if ec == 2 {
		goto aC
	}
	b4 = az
aD:
	ej = m.G1
	if ej == 0 {
		goto aE
	}
	C = b2
	j = b3
aF:
	em = m.G1
	if em == 0 {
		goto aG
	}
aH:
	en = m.G1
	b7 = 0
	if base.B2i32(en == b7)|base.B2i32(b4 == b7) != 0 {
		goto aI
	}
aJ:
	ep = m.G1
	if ep == 0 {
		goto aK
	}
aL:
	eq = m.G1
	if eq == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ca = 1
	eA = m.G1
	if eA == ca {
		aE = d
		aF = i
		aG = ca
		goto b
	}
	D = b9
	goto v
aA:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(b1)))
	eb = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	b2 = eb
	b3 = ea
	goto aB
aN:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = j
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = C
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	b9 = 0
	goto h
aC:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	b4 = ei
	goto aD
aE:
	ek = m.G0
	b5 = ek - 16
	m.G0 = b5
	if uint32(f) <= 111 {
		goto aO
	}
	b6 = 0
aP:
	C = b6
	j = b5
	goto aF
aO:
	el = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[54])))
	b6 = el
	goto aP
aG:
	if C != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1035(m, 16863176, j)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto aN
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.G0 = j + 16
	b9 = C
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto x
y:
	m.StepsLeft = b - 1
	Fn1035(m, 16804249, g)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aE = D
		aF = i
		aG = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ce = 24
	cf = *(*int32)(unsafe.Add(a, uint32(cb+ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cc+ce)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if E == 0 {
		G = aA
		H = E
		goto f
	}
	if aA != E {
		G = aA
		H = E
		goto f
	}
	ch = 1
	aB = cf + ch
	aC = cg + ch
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if F == 0 {
		G = aD
		H = F
		goto f
	}
	ci = 1
	if aD == F {
		aB = aB + ci
		aC = aC + ci
		goto aQ
	}
	G = aD
	H = F
f:
	cj = base.B2i32(H-G != 0)
	goto D
E:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
}
func Fn3905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c6, c7, c8, c9, da, k, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, z, g, l, ad, bG, bH, F, bI, G, H, dl, dm, dn, do, dp int32
	var dq, dr, n, ds, dt, bJ, bK, c, aU, h, du, dv, bL, bM, bN, aV int32
	var dw, bO, dx, dy, dz, dA, dB, dC, dD, A, dE, dF, dG, dH, dI, dJ int32
	var dK, bP, dL, dM, dN, bQ, ae, dO, bR, bS, dP, dQ, bT, dR, dS, dT int32
	var dU, dV, dW, bU, dX, dY, dZ, d0, d1, aW, d2, aX, d3, bV, d4, bW int32
	var d5, L, d6, d7, d8, d9, ea, eb, ec, ed, af, ee, ef, eg, eh, ei int32
	var ej, ek, el, bX, em, en, bY, eo, ep, eq, er, es, et, bZ, eu, ev int32
	var ew, ex, ey, b0, b1, ez, N, eA, b2, b3, aY, b4, eB, e, ag, eC int32
	var aZ, eD, eE, eF, eG, eH, a0, eI, eJ, eK, ah, b5, a1, eL, eM, eN int32
	var eO, eP, eQ, eR, ai, eS, eT, b6, O, eU, b7, eV, eW, P, eX, aj int32
	var eY, ak, eZ, e0, e1, al, e2, b8, e3, e4, am, e5, e6, e7, a2, e8 int32
	var e9, fa, a3, a4, a5, fb, fc, fd, fe, ff, fg, a6, fh, fi, fj, fk int32
	var fl, b9, an, fm, fn, f, ca, d, fo, cb, Q, cc, cd, R, fp, ce int32
	var S, cf, cg, T, fq, a7, U, ch, ci, V, fr, cj, ck, i, j, B int32
	var fs, ao, a8, ft, cl, cm, cn, co, a9, ba, ap, I, J, aq, cp, fu int32
	var cq, cr, bb, bc, fv, fw, K, ar, as, cs, fx, ct, fy, cu, cv, D int32
	var W, fz, at, fA, X, bd, be, cw, fB, fC, cx, bf, cy, cz, fD, au int32
	var fE, av, aw, ax, bg, cA, o, Y, ay, fF, Z, fG, cB, cC, cD, cE int32
	var az, bh, aA, bi, fH, fI, fJ, fK, fL, fM, bj, fN, fO, fP, aB, bk int32
	var aC, fQ, fR, fS, fT, fU, fV, fW, bl, fX, cF, fY, fZ, aD, f0, cG int32
	var f1, f2, cH, cI, f3, f4, f5, f6, f7, f8, bm, f9, ga, gb, cJ, gc int32
	var cK, cL, cM, bn, aE, aF, gd, ge, aG, aH, gf, gg, gh, cN, bo, aI int32
	var aa, aJ, aK, aL, aM, gi, gj, ab, gk, aN, gl, gm, gn, gp, gq, aO int32
	var gr, gs, gt, gu, E, cO, cP, cQ, gv, gw, gx, gy, gz, gA, gB, cR int32
	var gC, gD, bp, cS, ac, gE, gF, bq, aP, br, bs, gG, cT, gH, gI, aQ int32
	var gJ, cU, gK, gL, bt, gM, gN, gO, gP, gQ, gR, aR, gS, gT, gU, cV int32
	var gV, bu, gW, aS, gX, gY, gZ, cW, bv, bw, bx, by, bz, bA, bB, g0 int32
	var g1, aT, g2, g3, g4, cX, cY, cZ, bC, bD, c0, c1, bE, g5, g6, bF int32
	var g7, g8, g9, c2, c3, ha, c4, c5, q, r, s, t, u, v, w, x int32
	var y, hb, hc, hd, he, hf, hg, p, hh, hi, hj int32
	_ = fG
	C = 0
	c6 = m.G1
	if c6 == 2 {
		goto v
	}
	z = l0
	g = l1
	l = l2
	ad = l3
	bG = C
	bH = C
	F = C
	bI = C
	G = C
	H = C
w:
	dl = m.G1
	if dl == 2 {
		goto x
	}
	n = C
y:
	ds = m.G1
	if ds == 0 {
		goto z
	}
	c = bG
	aU = bH
	h = bI
A:
	du = m.G1
	if du|aU == 0 {
		goto B
	}
	aV = aU
C:
	dw = m.G1
	bO = 0
	if base.B2i32(dw == bO)|base.B2i32(n == bO) != 0 {
		goto D
	}
	aX = aV
E:
	d3 = m.G1
	if d3 == 0 {
		aY = aX
		b4 = H
		goto F
	}
	bV = aX
G:
	d4 = m.G1
	if d4 == 0 {
		goto H
	}
	L = bV
e:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
	N = L
J:
	eA = m.G1
	if eA == 0 {
		goto K
	}
	b3 = H
L:
	aY = N
	b4 = b3
F:
	eB = m.G1
	if eB == 0 {
		goto M
	}
N:
	e = aY
	ag = b4
O:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(n == 2) != 0 {
		goto P
	}
Q:
	fl = m.G1
	if fl == 0 {
		goto R
	}
	ax = z
	bg = g
	cA = c
	o = F
	Y = G
	ay = ag
S:
	fF = m.G1
	if fF == 0 {
		goto T
	}
	az = ax
	bh = bg
	aA = l
	bi = cA
U:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
	cK = e
W:
	cL = az
	cM = bh
	bn = aA
	aE = bi
	aF = cK
X:
	gd = m.G1
	if gd == 0 {
		goto Y
	}
	aG = cL
	aH = cM
Z:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(n == 4) != 0 {
		goto aa
	}
ab:
	gh = m.G1
	if gh == 0 {
		goto ac
	}
	cN = aG
	bo = aH
	aI = bn
	aa = aE
	aJ = aF
	aK = o
	aL = Y
	aM = ay
ad:
	gi = m.G1
	if gi == 0 {
		goto ae
	}
	ab = cN
af:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(n == 5) != 0 {
		goto ag
	}
	bu = bo
ah:
	gW = m.G1
	if gW == 0 {
		goto ai
	}
	aS = bu
aj:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
al:
	gZ = m.G1
	if gZ == 0 {
		goto am
	}
	cW = ab
	bv = aS
	bw = aI
	bx = aa
	by = aJ
	bz = aK
	bA = aL
	bB = aM
an:
	g0 = m.G1
	if g0 == 0 {
		goto ao
	}
	aT = cW
ap:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(n == 7) != 0 {
		goto aq
	}
ar:
	g4 = m.G1
	if g4 == 0 {
		goto as
	}
	cX = aT
	cY = bv
	cZ = bw
	bC = bx
	bD = by
	c0 = bz
	c1 = bA
	bE = bB
at:
	g5 = m.G1
	if g5 == 0 {
		goto au
	}
	bF = cX
av:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(n == 8) != 0 {
		goto aw
	}
ax:
	g9 = m.G1
	if g9 == 0 {
		goto ay
	}
	c2 = bC
	c3 = bE
az:
	ha = m.G1
	if ha == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 40
	da = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	de = *(*int32)(unsafe.Add(a, uint32(k)+16))
	df = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+28))
	di = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = db
	g = dk
	l = dc
	ad = dd
	bG = de
	bH = df
	F = dg
	bI = dh
	G = di
	H = dj
	goto w
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = y
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = x
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 40
	m.StepsLeft = b
	return 0
x:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	n = dr
	goto y
z:
	dt = m.G0
	bJ = dt - 48
	m.G0 = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	c = bK
	aU = base.B2i32(bK&255 == 14)
	h = bJ
	goto A
B:
	dv = base.B2i32(c == 0)
	if c == 0 {
		L = dv
		goto e
	}
	bL = c & 3
	if bL != 0 {
		L = bL
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = base.B2i32(bM&31 != 20)
	if bM&31 != 20 {
		bV = bN
		goto G
	}
	aV = bN
	goto C
D:
	dx = m.G1
	if dx == 2 {
		goto aB
	}
	A = c
aC:
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	bP = 0
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	ae = A
aG:
	dO = m.G1
	bR = 0
	if base.B2i32(dO == bR)|base.B2i32(bP == bR) != 0 {
		goto aH
	}
	bT = ae
aI:
	dR = m.G1
	if dR == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d2 = m.G1
	if d2 == 1 {
		q = z
		r = g
		s = l
		t = c
		u = aV
		v = F
		w = G
		x = H
		y = 0
		goto a
	}
	aX = aW
	goto E
aB:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	A = dD
	goto aC
aK:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bS
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bU
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = ae
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bU
	aW = 0
	goto f
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bP = dK
	goto aE
aF:
	if A == 0 {
		goto i
	}
	if A&3 != 0 {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if dM&31 == 20 {
		dN = *(*int32)(unsafe.Add(a, uint32(A+12)))
		aW = dN
		goto f
	}
i:
	if 43775 < uint32(A) {
		goto aL
	}
	bQ = 8
aM:
	ae = int32(uint32(A) >> (uint(bQ) % 32))
	goto aG
aL:
	bQ = 12
	goto aM
aH:
	bS = 0
	m.StepsLeft = b - 1
	dP = Fn4333(m, ae, bS)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aK
	}
	bT = dP
	goto aI
aJ:
	aW = bT
	goto f
H:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	d5 = base.B2i32(bW&31 != 5)
	if bW&31 != 5 {
		L = d5
		goto e
	}
	e = c
	ag = H
	goto O
I:
	d7 = m.G1
	if d7 == 2 {
		goto aN
	}
	af = c
aO:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto aP
	}
	bX = 0
aQ:
	if base.B2i32(ee == 0)|base.B2i32(bX == 0) != 0 {
		goto aR
	}
	bY = af
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b1 = 1
	ez = m.G1
	if ez == b1 {
		q = z
		r = g
		s = l
		t = c
		u = L
		v = F
		w = G
		x = H
		y = b1
		goto a
	}
	N = b0
	goto J
aN:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	af = ed
	goto aO
aU:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bZ
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = af
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bZ
	b0 = 0
	goto j
aP:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bX = el
	goto aQ
aR:
	m.StepsLeft = b - 1
	em = Fn2847(m, af, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto aU
	}
	bY = em
	goto aS
aT:
	b0 = bY
	goto j
K:
	b2 = base.B2i32(N == 2)
	if N == 2 {
		cN = z
		bo = g
		aI = l
		aa = c
		aJ = N
		aK = F
		aL = G
		aM = b2
		goto ad
	}
	b3 = b2
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	goto N
P:
	aZ = 0
	eD = m.G1
	if eD == 2 {
		goto aV
	}
	ah = e
	b5 = aZ
	a1 = aZ
aW:
	eL = m.G1
	if eL == 2 {
		goto aX
	}
	ai = aZ
aY:
	eS = m.G1
	if eS == 0 {
		goto aZ
	}
	O = b5
a0:
	eU = m.G1
	b7 = 0
	if base.B2i32(eU == b7)|base.B2i32(ai == b7) != 0 {
		goto a1
	}
	P = ah
a2:
	eX = m.G1
	if eX != 0 {
		goto a3
	}
	aj = base.B2i32(P == -1)
a4:
	eY = m.G1
	if eY == 0 {
		goto a5
	}
	al = P
a6:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(ai == 1) != 0 {
		goto a7
	}
a8:
	e4 = m.G1
	if e4 == 0 {
		goto a9
	}
	am = al
k:
	e5 = m.G1
	if e5 == 0 {
		goto ba
	}
	a2 = am
bb:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(ai == 2) != 0 {
		goto bc
	}
bd:
	fa = m.G1
	if fa == 0 {
		goto be
	}
l:
	fk = m.G1
	if fk == 1 {
		q = z
		r = g
		s = l
		t = c
		u = e
		v = F
		w = G
		x = ag
		y = 2
		goto a
	}
	goto Q
aV:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	eJ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ah = eI
	b5 = eK
	a1 = eJ
	goto aW
g:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = a5
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a4
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 12
	goto l
aX:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ai = eR
	goto aY
aZ:
	eT = m.G0
	b6 = eT - 16
	m.G0 = b6
	O = b6
	goto a0
a1:
	m.StepsLeft = b - 1
	eV = Fn604(m, ah)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		a3 = ah
		a4 = a1
		a5 = 0
		goto g
	}
	P = eV
	goto a2
a3:
	aj = a1
	goto a4
a5:
	if aj != 0 {
		e1 = *(*int32)(unsafe.Add(a, _consts[45]))
		al = e1
		goto a6
	}
	if 3 <= uint32(P) {
		goto bf
	}
bg:
	m.G0 = O + 16
	goto l
bf:
	m.StepsLeft = b - 1
	ak = Fn611(m, P)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eZ != 1 {
		am = ak
		goto k
	}
	m.StepsLeft = b - 1
	e0 = Fn601(m, ak)
	a = m.M
	b = m.StepsLeft
	if e0 != 0 {
		am = ak
		goto k
	}
	goto bg
a7:
	m.StepsLeft = b - 1
	Fn1016(m, al, 16790658, 0)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	e3 = m.G1
	if e3 == b8 {
		a3 = al
		a4 = aj
		a5 = b8
		goto g
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	e6 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e6
	e7 = *(*int32)(unsafe.Add(a, _consts[55]))
	a2 = e7
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1016(m, a2, 16802747, O)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		a3 = a2
		a4 = aj
		a5 = 2
		goto g
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b9 = e + 12
	an = 0
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fm&32 != 0 {
		goto bh
	}
	f = b9
bi:
	ca = 0
	d = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if f&3 == ca {
		goto m
	}
	if d == 0 {
		goto m
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fo == 0 {
		goto bj
	}
	cb = 1
	Q = d - cb
	cc = 0
	cd = base.B2i32(Q != cc)
	R = f + cb
	if R&3 == cc {
		i = R
		j = Q
		B = cd
		goto b
	}
	if Q == 0 {
		i = R
		j = Q
		B = cd
		goto b
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if fp == 0 {
		I = R
		J = Q
		goto c
	}
	ce = 2
	S = d - ce
	cf = 0
	cg = base.B2i32(S != cf)
	T = f + ce
	if T&3 == cf {
		i = T
		j = S
		B = cg
		goto b
	}
	if S == 0 {
		i = T
		j = S
		B = cg
		goto b
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fq == 0 {
		I = T
		J = S
		goto c
	}
	a7 = 3
	U = d - a7
	ch = 0
	ci = base.B2i32(U != ch)
	V = f + a7
	if V&a7 == ch {
		i = V
		j = U
		B = ci
		goto b
	}
	if U == 0 {
		i = V
		j = U
		B = ci
		goto b
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if fr == 0 {
		I = V
		J = U
		goto c
	}
	cj = 4
	ck = d - cj
	i = f + cj
	j = ck
	B = base.B2i32(ck != 0)
b:
	if B == 0 {
		goto n
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fs == 0 {
		ba = i
		ap = j
		goto o
	}
	if uint32(j) < 4 {
		ba = i
		ap = j
		goto o
	}
	ao = i
	a8 = j
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ao)))
	cl = ft ^ 0
	cm = -2139062144
	if (16843008-cl|cl)&cm != cm {
		I = ao
		J = a8
		goto c
	}
	cn = 4
	co = ao + cn
	a9 = a8 - cn
	if 3 < uint32(a9) {
		ao = co
		a8 = a9
		goto bk
	}
	ba = co
	ap = a9
o:
	if ap == 0 {
		goto n
	}
	I = ba
	J = ap
c:
	aq = I
	cp = J
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 0 == fu {
		goto bm
	}
	cq = 1
	cr = cp - cq
	if cr != 0 {
		aq = aq + cq
		cp = cr
		goto bl
	}
n:
	bb = 0
bn:
	if bb != 0 {
		cW = bb
		bv = g
		bw = l
		bx = c
		by = e
		bz = an
		bA = d
		bB = ag
		goto an
	}
	bc = 1
	if d <= 0 {
		K = an
		ar = bc
		goto p
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fv != 45 {
		K = an
		ar = bc
		goto p
	}
	fw = base.B2i32(g == 0)
	if g == 0 {
		cX = fw
		cY = g
		cZ = l
		bC = c
		bD = e
		c0 = an
		c1 = d
		bE = bc
		goto at
	}
	K = 1
	ar = 0
p:
	as = K + 3
	if as <= d {
		goto bo
	}
	cv = g
	D = K
bp:
	if d <= D {
		av = cv
		aw = as
		goto h
	}
	if ad != 0 {
		goto bq
	}
br:
	W = d - D
	fz = base.B2i32(7 < W)
	if 7 < W {
		av = fz
		aw = as
		goto h
	}
	at = (l^1)*12 + 17206848
	fA = base.B2i32(17207256 <= uint32(at))
	if 17207256 <= uint32(at) {
		av = fA
		aw = at
		goto h
	}
	X = at
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != 0 {
		goto bt
	}
bu:
	cz = 0
bv:
	if cz == 0 {
		goto bw
	}
bx:
	au = X + 12
	fE = base.B2i32(uint32(au) < 17207256)
	if uint32(au) < 17207256 {
		X = au
		goto bs
	}
	av = fE
	aw = au
h:
	ax = base.B2i32(D != 3)
	bg = av
	cA = aw
	o = D
	Y = d
	ay = ar
	goto S
bh:
	fn = *(*int32)(unsafe.Add(a, uint32(b9)))
	f = fn
	goto bi
m:
	i = f
	j = d
	B = base.B2i32(d != ca)
	goto b
bj:
	I = f
	J = d
	goto c
bm:
	bb = aq
	goto bn
bo:
	cs = f + K
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	ct = fx ^ 18771
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cs+2))))
	if (ct|(fy^71))&65535 != 0 {
		goto by
	}
	cu = as
bz:
	cv = ct
	D = cu
	goto bp
by:
	cu = K
	goto bz
bq:
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	goto br
bt:
	bd = X
	be = f + D
	cw = W
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cx = fB - fC
	if cx != 0 {
		cz = cx
		goto bv
	}
	bf = 1
	cy = cw - bf
	if cy != 0 {
		bd = bd + bf
		be = be + bf
		cw = cy
		goto bA
	}
	goto bu
bw:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(W+X))))
	if fD == 0 {
		c2 = X
		c3 = ar
		goto az
	}
	goto bx
T:
	if ax == 0 {
		goto bB
	}
	Z = 3
	fG = base.B2i32(Z < o)
	if Z < o {
		goto bC
	}
	cB = Z
bD:
	if Z < o {
		goto bE
	}
	cC = o
bF:
	cD = 0 - o
	if Z < o {
		goto bG
	}
	cE = cD
bH:
	az = Y + cE
	bh = cD
	aA = cC
	bi = cB
	goto U
bB:
	cL = ax
	cM = bg
	bn = l
	aE = 0
	aF = e
	goto X
bC:
	cB = 0
	goto bD
bE:
	cC = 1
	goto bF
bG:
	cE = -1
	goto bH
V:
	fI = m.G1
	if fI == 2 {
		goto bI
	}
	aB = e
	bk = aA
	aC = az
bJ:
	fQ = m.G1
	if fQ == 2 {
		goto bK
	}
	bl = 0
bL:
	fX = m.G1
	cF = 0
	if base.B2i32(fX == cF)|base.B2i32(bl == cF) != 0 {
		goto bM
	}
	aD = aC
bN:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(bl == 1) != 0 {
		goto bO
	}
bP:
	f2 = m.G1
	if f2 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gc = m.G1
	if gc == 1 {
		q = az
		r = bh
		s = aA
		t = bi
		u = e
		v = o
		w = Y
		x = ay
		y = 3
		goto a
	}
	cK = cJ
	goto W
bI:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(bj)))
	fO = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	aB = fN
	bk = fO
	aC = fP
	goto bJ
r:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cI
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aB
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = cH
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	cJ = 0
	goto q
bK:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	bl = fW
	goto bL
bM:
	m.StepsLeft = b - 1
	fY = Fn4066(m, aB, bk, aC)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		cH = aC
		cI = 0
		goto r
	}
	aD = fY
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn4052(m, aD, aB)
	a = m.M
	b = m.StepsLeft
	cG = 1
	f1 = m.G1
	if f1 == cG {
		cH = aD
		cI = cG
		goto r
	}
	goto bP
bQ:
	cJ = aD
	goto q
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 17207256
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aF
	ge = *(*int32)(unsafe.Add(a, _consts[25]))
	aG = h + 16
	aH = ge
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1016(m, aH, 16911336, aG)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		q = aG
		r = aH
		s = bn
		t = aE
		u = aF
		v = o
		w = Y
		x = ay
		y = 4
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	gj = *(*int32)(unsafe.Add(a, _consts[25]))
	ab = gj
	goto af
ag:
	aN = 0
	gl = m.G1
	if gl == 2 {
		goto bR
	}
	E = aa
	cO = aN
	cP = aN
	cQ = aN
bS:
	gv = m.G1
	if gv == 2 {
		goto bT
	}
	cR = aN
bU:
	gC = m.G1
	if gC == 0 {
		goto bV
	}
	bq = E
	aP = cO
	br = cP
	bs = cQ
bW:
	gG = m.G1
	cT = 0
	if base.B2i32(gG == cT)|base.B2i32(cR == cT) != 0 {
		goto bX
	}
	aQ = aP
bY:
	gJ = m.G1
	if gJ == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gV = m.G1
	if gV == 1 {
		q = ab
		r = bo
		s = aI
		t = aa
		u = aJ
		v = aK
		w = aL
		x = aM
		y = 5
		goto a
	}
	bu = cV
	goto ah
bR:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 16
	gq = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(aO)))
	gs = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = gr
	cO = gs
	cP = gu
	cQ = gt
	goto bS
b0:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = br
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	cV = 0
	goto s
bT:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cR = gB
	goto bU
bV:
	gD = m.G0
	bp = gD - 16
	m.G0 = bp
	if E == 0 {
		goto t
	}
	if E&3 != 0 {
		goto t
	}
	ac = E + 4
d:
	gE = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	gF = Fn2805(m, gE)
	a = m.M
	b = m.StepsLeft
	bq = 0
	aP = gF
	br = bp + 15
	bs = bp
	goto bW
t:
	switch E {
	case 0:
		ac = 17863916
		goto d
	default:
	case 2:
		goto b1
	case 6:
		goto b2
	}
	if E&1 != 0 {
		goto b3
	}
	cS = 17865128
b4:
	ac = cS
	goto d
b2:
	ac = 17863912
	goto d
b1:
	ac = 17863908
	goto d
b3:
	cS = 17863836
	goto b4
bX:
	m.StepsLeft = b - 1
	gH = Fn4764(m, aP, br, 2766)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto b0
	}
	aQ = gH
	goto bY
bZ:
	if aQ == 2 {
		bt = bq
		goto u
	}
	cU = aQ + 12
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	if gK&32 == 0 {
		bt = cU
		goto u
	}
	gL = *(*int32)(unsafe.Add(a, uint32(cU)))
	bt = gL
u:
	m.G0 = bs + 16
	cV = bt
	goto s
ai:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bu
	aS = h + 32
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, ab, 16801589, aS)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		q = ab
		r = aS
		s = aI
		t = aa
		u = aJ
		v = aK
		w = aL
		x = aM
		y = 6
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	g1 = *(*int32)(unsafe.Add(a, _consts[25]))
	aT = g1
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1016(m, aT, 16835936, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		q = aT
		r = bv
		s = bw
		t = bx
		u = by
		v = bz
		w = bA
		x = bB
		y = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	g6 = *(*int32)(unsafe.Add(a, _consts[25]))
	bF = g6
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1016(m, bF, 16923683, h)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		q = bF
		r = cY
		s = cZ
		t = bC
		u = bD
		v = c0
		w = c1
		x = bE
		y = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	c4 = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	m.G0 = h + 48
	if c3 != 0 {
		goto b5
	}
	c5 = 0 - c4
b6:
	m.StepsLeft = b
	return c5
b5:
	c5 = c4
	goto b6
}
func Fn3959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, r, s, t, u, v, d, w, x, y, z, g, h, e, n, A int32
	var B, C, D, E, F, G, o, H, I, c, i, j, J, p, k, K int32
	var L, q, N, O, P, Q, R, S, T, f, U, V, W int32
	l = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	g = l0
	h = l1
	e = l2
	n = l
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	o = l
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = h
	j = n
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	q = e
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = w
	h = x
	e = y
	n = z
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	o = G
	goto d
e:
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = c + 8
	j = c
	goto f
g:
	k = 0
	m.StepsLeft = b - 1
	K = Fn3958(m, g, 2338, k, i, k)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	q = K
	goto h
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return q
}
func Fn3980(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, ce, cf, cg, ch, ci, o, cj, ck, cl, cm, cn, co, cp, cq, b int32
	var c, bb, w, aL, an, aM, g, cr, cs, ct, cu, cv, cw, cx, s, cy int32
	var ao, cz, bc, bd, ap, V, W, cA, be, cB, bf, aN, cC, cD, cE, cF int32
	var cG, cH, cI, p, cJ, cK, cL, cM, cN, cO, cP, aq, cQ, aO, bg, bh int32
	var cR, cS, bi, cT, cU, bj, cV, cW, cX, aP, cY, cZ, c0, c1, c2, bk int32
	var c3, c4, c5, c6, c7, c8, c9, x, da, aQ, bl, bm, bn, bo, bp, bq int32
	var y, aR, aS, z, db, dc, aT, e, X, dd, br, bs, ar, as, de, bt int32
	var df, dg, bu, dh, bv, at, di, aU, bw, dj, dk, aV, bx, dl, by, bz int32
	var bA, f, dm, dn, aW, do, bB, bC, bD, bE, aX, aY, t, u, dp, au int32
	var dq, dr, av, ds, Y, aw, dt, du, dv, bF, Z, dw, bG, dx, dy, bH int32
	var ax, A, ay, az, aA, aZ, dz, bI, bJ, aa, bK, a0, bL, bM, a1, bN int32
	var aB, ab, B, dA, ac, dB, dC, dD, ad, dE, bO, bP, aC, C, D, dF int32
	var bQ, bR, bS, dG, ae, af, dH, a2, dI, dJ, dK, dL, dM, ag, dN, dO int32
	var dP, dQ, a3, E, F, bT, dR, dS, dT, dU, dV, dW, dX, ah, dY, dZ int32
	var bU, v, bV, d0, bW, bX, d1, d2, aD, d3, bY, d4, d5, ai, d6, d7 int32
	var d8, aj, aE, d9, ea, bZ, eb, ak, ec, a4, a5, a6, ed, ee, ef, b0 int32
	var b1, b2, eg, eh, ei, aF, aG, aH, aI, ej, ek, el, em, en, eo, al int32
	var ep, eq, er, b3, es, aJ, et, a7, aK, a8, eu, G, H, I, J, K int32
	var ev, ew, am, ex, b4, h, i, j, k, l, n, ey, b5, b6, b7, b8 int32
	var b9, ca, cb, ez, eA, a9, eB, eC, eD, L, N, O, P, Q, R, S int32
	var T, U, eE, eF, eG, eH, eI, eJ, q, eK, eL, eM int32
	var eN, cc, cd, ba int64
	r = 0
	ce = m.G1
	if ce == 2 {
		goto p
	}
	b = l0
	c = l1
	bb = r
	w = r
	aL = r
	an = r
	aM = r
	g = r
q:
	cr = m.G1
	if cr == 2 {
		goto r
	}
	s = r
s:
	cy = m.G1
	if cy != 0 {
		goto t
	}
	ao = base.B2i32(c < 0)
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	ap = ao
	V = aL
	W = aM
w:
	cA = m.G1
	if V != 0 {
		goto x
	}
	be = 1
y:
	if be == 0 {
		y = ap
		aR = w
		aS = V
		z = W
		goto j
	}
	cB = m.G1
	bf = 0
	if base.B2i32(cB == bf)|base.B2i32(s == bf) != 0 {
		goto z
	}
A:
	c9 = m.G1
	if c9 == 0 {
		goto B
	}
	bn = ap
	bo = w
	bp = V
	bq = W
C:
	y = bn
	aR = bo
	aS = bp
	z = bq
j:
	db = m.G1
	if db == 0 {
		goto D
	}
	aT = aR
	e = aS
	X = an
E:
	dd = m.G1
	if dd == 0 {
		goto F
	}
	ar = y
	as = aT
G:
	de = m.G1
	if ar != 0 {
		goto H
	}
	bt = 1
I:
	if bt != 0 {
		goto J
	}
	at = as
K:
	di = m.G1
	if di == 0 {
		goto L
	}
	by = ar
	bz = at
M:
	bA = by
	f = bz
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	t = bA
	u = X
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	Y = t
	aw = z
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(s == 2) != 0 {
		goto S
	}
T:
	dv = m.G1
	if dv == 0 {
		G = Y
		H = e
		I = u
		J = aw
		K = g
		goto e
	}
	bF = Y
	Z = aw
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	aB = bF
	ab = u
	B = Z
W:
	dA = m.G1
	if dA == 0 {
		goto X
	}
	ac = aB
Y:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(s == 3) != 0 {
		goto Z
	}
aa:
	dD = m.G1
	if dD == 0 {
		G = ac
		H = e
		I = ab
		J = B
		K = g
		goto e
	}
	ad = ac
ab:
	dE = m.G1
	if dE == 0 {
		goto ac
	}
	aC = ab
	C = B
	D = g
ad:
	dF = m.G1
	if dF == 0 {
		goto ae
	}
	ae = e
	af = aC
af:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(s == 4) != 0 {
		goto ag
	}
	aJ = ad
ah:
	et = m.G1
	if et == 0 {
		goto ai
	}
	a7 = aJ
	aK = ae
	a8 = af
aj:
	eu = m.G1
	if base.B2i32(eu == 0)&base.B2i32(c == aK) != 0 {
		h = c
		i = a7
		j = aK
		k = a8
		l = C
		n = D
		goto a
	}
	G = a7
	H = aK
	I = a8
	J = C
	K = D
e:
	ev = m.G1
	if ev == 0 {
		goto ak
	}
	b4 = c
al:
	h = b4
	i = G
	j = H
	k = I
	l = J
	n = K
a:
	ey = m.G1
	if ey == 0 {
		goto am
	}
	b5 = h
	b6 = i
	b7 = f
	b8 = j
	b9 = k
	ca = l
	cb = n
an:
	ez = m.G1
	if ez == 0 {
		goto ao
	}
	a9 = b
ap:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(s == 5) != 0 {
		goto aq
	}
ar:
	eD = m.G1
	if eD == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 32
	ci = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+20))
	co = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = cj
	c = cq
	bb = ck
	w = cm
	aL = cl
	an = cn
	aM = co
	g = cp
	goto q
b:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = U
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = T
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	m.StepsLeft = d
	return 0
r:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	s = cx
	goto s
t:
	ao = bb
	goto u
v:
	if ao != 0 {
		b5 = c
		b6 = ao
		b7 = w
		b8 = aL
		b9 = an
		ca = aM
		cb = g
		goto an
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bd
	V = base.B2i32(bd&1074321408 == bc)
	W = bc
	goto w
x:
	be = cA
	goto y
z:
	aN = 0
	cC = m.G1
	if cC == 2 {
		goto at
	}
	p = b
au:
	cJ = m.G1
	if cJ == 2 {
		goto av
	}
	aq = aN
aw:
	cQ = m.G1
	if cQ == 0 {
		goto ax
	}
	bg = aN
	bh = aN
ay:
	cR = m.G1
	if cR == 0 {
		goto az
	}
aA:
	cS = m.G1
	bi = 0
	if base.B2i32(cS == bi)|base.B2i32(aq == bi) != 0 {
		goto aB
	}
c:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(aq == 1) != 0 {
		goto aC
	}
aD:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(aq == 2) != 0 {
		goto aE
	}
f:
	c8 = m.G1
	if c8 == 1 {
		L = b
		N = c
		O = ap
		P = w
		Q = V
		R = an
		S = W
		T = g
		U = 0
		goto b
	}
	goto A
at:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	p = cI
	goto au
g:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aP
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + bk
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = p
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + bk
	goto f
av:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aq = cP
	goto aw
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if aO&575488 == 0 {
		goto f
	}
	bg = aO
	bh = base.B2i32(aO&49152 == 0)
	goto ay
az:
	if bh != 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	if p&3 != 0 {
		goto c
	}
	if bg&31 != 5 {
		goto c
	}
	goto aA
aB:
	m.StepsLeft = d - 1
	Fn4072(m, p)
	a = m.M
	d = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aP = 0
		goto g
	}
	goto c
aC:
	m.StepsLeft = d - 1
	Fn4057(m, p)
	a = m.M
	d = m.StepsLeft
	bj = 1
	cV = m.G1
	if cV == bj {
		aP = bj
		goto g
	}
	goto aD
aE:
	m.StepsLeft = d - 1
	Fn4073(m, p)
	a = m.M
	d = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aP = 2
		goto g
	}
	goto f
B:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	da = base.B2i32(x&8192 == 0)
	if x&8192 == 0 {
		y = x
		aR = w
		aS = da
		z = W
		goto j
	}
	aQ = 0
	bl = base.B2i32(x&1073745920 != aQ)
	bm = base.B2i32(b&3 == aQ) & (base.B2i32(b != aQ) & base.B2i32(x&31 != 27))
	bn = x
	bo = bm
	bp = bl
	bq = bl & bm
	goto C
D:
	dc = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aT = 1
	e = dc
	X = base.B2i32(uint32(y&532676608) < 12582912)
	goto E
F:
	if X != 0 {
		bA = y
		f = aT
		goto N
	}
	br = 127
	bs = int32(uint32(y)>>22) & br
	ar = base.B2i32(bs != br)
	as = bs
	goto G
H:
	bt = de
	goto I
J:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(s == 1) != 0 {
		goto aF
	}
	bv = as
aG:
	at = bv
	goto K
aF:
	m.StepsLeft = d - 1
	dg = Fn604(m, b)
	a = m.M
	d = m.StepsLeft
	bu = 1
	dh = m.G1
	if dh == bu {
		L = b
		N = c
		O = ar
		P = as
		Q = e
		R = X
		S = z
		T = g
		U = bu
		goto b
	}
	bv = dg
	goto aG
L:
	aU = 0
	if at < aU {
		aV = aU
		goto k
	}
	bw = at & 16777215
	dj = *(*int32)(unsafe.Add(a, _consts[28]))
	if dj <= bw {
		aV = aU
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bw*12)+uint32(_consts[29])))
	aV = dk
k:
	bx = aV + 12
	dl = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = bx
	bz = dl
	goto M
O:
	if c < e {
		goto aH
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	do = base.B2i32(f == 1)
	if f == 1 {
		aX = aW
		aY = do
		goto l
	}
	bB = base.B2i32(c <= e)
	if c <= e {
		aX = aW
		aY = bB
		goto l
	}
	bC = aW
	bD = bB
aI:
	bE = bC & -3145729
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	aX = bE
	aY = bD
l:
	t = aX & 8192
	u = aY
	goto P
aH:
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	bC = dn
	bD = X
	goto aI
Q:
	if t != 0 {
		bF = t
		Z = z
		goto U
	}
	if c == e {
		h = c
		i = t
		j = e
		k = u
		l = z
		n = g
		goto a
	}
	au = c + f
	dq = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	if !(au <= dr-12) {
		Y = c - e
		aw = au
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	av = b + c + 12
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ds)
	if f < 2 {
		h = av
		i = t
		j = e
		k = u
		l = au
		n = g
		goto a
	}
	if f == 0 {
		h = av
		i = t
		j = e
		k = u
		l = au
		n = g
		goto a
	}
	base.MemoryFill(m, av, int32(0), f)
	m.StepsLeft = d
	return b
S:
	m.StepsLeft = d - 1
	Fn3975(m, b, e, Y, f)
	a = m.M
	d = m.StepsLeft
	du = m.G1
	if du == 1 {
		L = b
		N = c
		O = Y
		P = f
		Q = e
		R = u
		S = aw
		T = g
		U = 2
		goto b
	}
	goto T
V:
	bG = c + f
	dx = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	bH = base.B2i32(dy-12 < bG)
	if bH != 0 {
		aB = bG
		ab = bH
		B = base.B2i32(Z == 0)
		goto W
	}
	ax = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b == 0 {
		az = g
		goto h
	}
	if b&3 != 0 {
		az = g
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if ay&31 == 27 {
		az = ay
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ay & -1073754113
	az = ay
h:
	if e < c {
		goto aJ
	}
	aA = c
aK:
	if aA <= 0 {
		goto m
	}
	if aA == 0 {
		goto m
	}
	base.MemoryCopy(m, ax, A, aA)
m:
	aZ = c + ax
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(dz)
	if f < 2 {
		goto n
	}
	if f == 0 {
		goto n
	}
	base.MemoryFill(m, aZ, int32(0), f)
n:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	if Z != 0 {
		h = c
		i = ax
		j = aZ
		k = A
		l = Z
		n = az
		goto a
	}
	if A == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	if bI != 0 {
		goto aL
	}
	m.StepsLeft = d - 1
	Fn6053(m, A)
	a = m.M
	d = m.StepsLeft
i:
	m.StepsLeft = d
	return b
aJ:
	aA = e
	goto aK
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+552)))
	m.StepsLeft = d - 1
	aa = Fn6057(m, A)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn6053(m, A)
	a = m.M
	d = m.StepsLeft
	if aa == 0 {
		goto i
	}
	bK = bJ + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(a0) < uint32(aa) {
		goto aM
	}
	bL = aa
aN:
	*(*int32)(unsafe.Add(a, uint32(bK))) = a0 - bL
	bM = bJ + 632
	a1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(a1) < uint32(aa) {
		goto aO
	}
	bN = aa
aP:
	*(*int32)(unsafe.Add(a, uint32(bM))) = a1 - bN
	goto i
aM:
	bL = a0
	goto aN
aO:
	bN = a1
	goto aP
X:
	if B != 0 {
		ad = aB
		goto ab
	}
	if c == e {
		h = c
		i = aB
		j = e
		k = ab
		l = B
		n = g
		goto a
	}
	ac = c - e
	goto Y
Z:
	m.StepsLeft = d - 1
	Fn3975(m, b, e, ac, f)
	a = m.M
	d = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		L = b
		N = c
		O = ac
		P = f
		Q = e
		R = ab
		S = B
		T = g
		U = 3
		goto b
	}
	goto aa
ac:
	bO = b + 16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aC = bP
	C = bO
	D = base.B2i32(bP < c)
	goto ad
ae:
	if D == 0 {
		goto aQ
	}
aR:
	bS = b + 12
	dG = *(*int32)(unsafe.Add(a, uint32(bS)))
	ae = bS
	af = dG
	goto af
aQ:
	bQ = 1024
	if uint32(bQ) <= uint32(c) {
		goto aS
	}
	bR = c
aT:
	if aC-c <= bR {
		a7 = ad
		aK = e
		a8 = aC
		goto aj
	}
	goto aR
aS:
	bR = bQ
	goto aT
ag:
	a2 = 0
	dI = m.G1
	if dI == 2 {
		goto aU
	}
	a3 = af
	E = ad
	F = 1
	bT = a2
	cc = 0
aV:
	dR = m.G1
	if dR == 2 {
		goto aW
	}
	ah = a2
aX:
	dY = m.G1
	if dY == 0 {
		goto aY
	}
	v = bT
	bV = a2
	ba = cc
aZ:
	d0 = m.G1
	if d0 == 0 {
		goto a0
	}
	aD = a3
a1:
	d3 = m.G1
	bY = 0
	if base.B2i32(d3 == bY)|base.B2i32(ah == bY) != 0 {
		goto a2
	}
a3:
	d5 = m.G1
	if d5 == 0 {
		goto a4
	}
	ai = aD
a5:
	d6 = m.G1
	if d6 == 0 {
		goto a6
	}
	aj = E
	aE = F
a7:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ah == 1) != 0 {
		goto a8
	}
	ak = aE
a9:
	ec = m.G1
	if ec == 0 {
		goto ba
	}
	a4 = ai
	a5 = aj
	a6 = ak
bb:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(ah == 2) != 0 {
		goto bc
	}
bd:
	ef = m.G1
	if ef == 0 {
		goto be
	}
	b0 = a4
	b1 = a5
	b2 = a6
bf:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(ah == 3) != 0 {
		goto bg
	}
bh:
	ei = m.G1
	if ei == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	es = m.G1
	if es == 1 {
		L = b
		N = c
		O = ad
		P = f
		Q = ae
		R = af
		S = C
		T = D
		U = 4
		goto b
	}
	aJ = b3
	goto ah
aU:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 24
	dM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(ag)))
	dO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	eN = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a3 = dN
	E = dQ
	F = dO
	bT = dP
	cc = eN
	goto aV
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aI
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aF
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = ba
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	b3 = 0
	goto o
aW:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ah = dX
	goto aX
aY:
	dZ = m.G0
	bU = dZ - 16
	m.G0 = bU
	cd = base.I64_extend_i32_u(E) * base.I64_extend_i32_u(F)
	v = bU
	bV = base.B2i32(int64(uint64(cd)>>32) == 0)
	ba = cd
	goto aZ
a0:
	if bV != 0 {
		ai = a3
		goto a5
	}
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	bX = *(*int32)(unsafe.Add(a, _consts[8]))
	if bX != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	aD = bW
	goto a1
bj:
	d1 = *(*int32)(unsafe.Add(a, uint32(bX+552)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+12))))
	if d2&32 != 0 {
		a4 = bW
		a5 = E
		a6 = F
		goto bb
	}
	goto bk
a2:
	m.StepsLeft = d - 1
	Fn1433(m, aD, 16781206, v)
	a = m.M
	d = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		aF = aD
		aG = E
		aH = F
		aI = 0
		goto d
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	d7 = *(*int32)(unsafe.Add(a, _consts[8]))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+552)))
	aj = d8
	aE = base.I32_wrap_i64(ba)
	goto a7
a8:
	m.StepsLeft = d - 1
	ea = Fn1473(m, aj, ai, aE)
	a = m.M
	d = m.StepsLeft
	bZ = 1
	eb = m.G1
	if eb == bZ {
		aF = ai
		aG = aj
		aH = aE
		aI = bZ
		goto d
	}
	ak = ea
	goto a9
ba:
	if ak == 0 {
		b0 = ai
		b1 = aj
		b2 = ak
		goto bf
	}
	m.G0 = v + 16
	b3 = ak
	goto o
bc:
	m.StepsLeft = d - 1
	Fn1434(m)
	a = m.M
	d = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aF = a4
		aG = a5
		aH = a6
		aI = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = d - 1
	Fn1431(m)
	a = m.M
	d = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		aF = b0
		aG = b1
		aH = b2
		aI = 3
		goto d
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ
	G = aJ
	H = ae
	I = af
	J = C
	K = D
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	ew = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = ew + c
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ex)
	if f < 2 {
		h = am
		i = G
		j = H
		k = I
		l = J
		n = K
		goto a
	}
	if f == 0 {
		h = am
		i = G
		j = H
		k = I
		l = J
		n = K
		goto a
	}
	base.MemoryFill(m, am, int32(0), f)
	b4 = am
	goto al
am:
	m.StepsLeft = d
	return b
ao:
	eA = *(*int32)(unsafe.Add(a, _consts[25]))
	a9 = eA
	goto ap
aq:
	m.StepsLeft = d - 1
	Fn1016(m, a9, 16903506, 0)
	a = m.M
	d = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		L = a9
		N = b5
		O = b6
		P = b7
		Q = b8
		R = b9
		S = ca
		T = cb
		U = 5
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a0, a1, a2, a3, a4, e, a5, a6, a7, a8, a9, ba, bb, bc, d int32
	var l, f, aj, ak, g, G, H, bd, be, bf, bg, bh, bi, bj, S, bk int32
	var v, bl, al, T, I, bm, bn, bo, J, am, K, bp, an, ao, U, V int32
	var bq, br, bs, bt, c, y, bu, bv, W, n, ap, bw, aq, bx, ar, by int32
	var L, as, z, bz, at, X, Y, A, au, av, bA, aw, ax, bB, ay, az int32
	var bC, o, h, p, aA, aB, q, aC, B, C, N, w, O, bD, aD, bE int32
	var bF, D, bG, bH, r, x, Z, s, aE, bI, aF, bJ, aG, bK, P, E int32
	var bL, aH, aI, aa, ab, aJ, bM, aK, bN, aL, bO, t, i, aM, aN, ac int32
	var bP, ad, ae, af, Q, ag, ah, F, aO, bQ, aP, ai, bR, bS, aQ, bT int32
	var R, bU, bV, aR, bW, aS, j, bX, aT, aU, aV, aW, aX, aY, aZ, bY int32
	var bZ, b0, b1, b2, b3, k, b4, b5, b6 int32
	u = 0
	a0 = m.G1
	if a0 == 2 {
		goto s
	}
	d = l0
	l = l1
	f = l2
	aj = u
	ak = u
	g = u
	G = u
	H = u
t:
	bd = m.G1
	if bd == 2 {
		goto u
	}
	S = u
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	c = aj
	y = ak
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	aA = d
	aB = l
	q = y
	aC = g
	B = G
	C = H
z:
	N = aA
	w = aB
	O = aC
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = m.G1
	aD = 0
	if base.B2i32(bD == aD)|base.B2i32(S == aD) != 0 {
		goto A
	}
	D = N
B:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	aM = D
	aN = w
	ac = O
D:
	bP = m.G1
	if bP == 0 {
		j = ac
		goto a
	}
	ad = aM
	ae = aN
	af = q
	Q = ac
	ag = B
	ah = C
f:
	F = ad
	aO = ae
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	ai = aO
G:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(S == 1) != 0 {
		goto H
	}
	R = ai
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
K:
	aR = Q
L:
	bW = m.G1
	if bW != 0 {
		goto M
	}
	aS = 3145728
N:
	j = aS
a:
	bX = m.G1
	if bX == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 32
	a4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a5
	l = bc
	f = a6
	aj = a7
	ak = a8
	g = a9
	G = ba
	H = bb
	goto t
g:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aZ
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aY
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 32
	m.StepsLeft = b
	return 0
u:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	S = bj
	goto v
w:
	v = d + l
	if f == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+68)))
	al = bl & 16777215
Q:
	if al == 0 {
		goto R
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = v
	y = base.B2i32(bt != 1)
	goto x
P:
	al = 0
	goto Q
R:
	if l < 4 {
		V = d
		goto d
	}
	T = d & 3
	if T == 0 {
		J = d
		goto h
	}
	I = d - T + 4
	switch T - 2 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(I-3))))
	if 0 <= bm {
		goto i
	}
	m.StepsLeft = b
	return 2097152
d:
	switch v - V - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto S
	default:
	}
T:
	m.StepsLeft = b
	return 1048576
h:
	am = v - 3
	if uint32(am) <= uint32(J) {
		V = J
		goto d
	}
	K = J
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	an = bp & -2139062144
	if an != 0 {
		goto V
	}
	U = K + 4
	if uint32(U) < uint32(am) {
		K = U
		goto U
	}
	V = U
	goto d
j:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(I-1))))
	if 0 <= bo {
		J = I
		goto h
	}
	m.StepsLeft = b
	return 2097152
i:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(I-2))))
	if 0 <= bn {
		goto j
	}
	m.StepsLeft = b
	return 2097152
V:
	if int32(uint32(base.I32_ctz(an))>>3)+K != 0 {
		goto W
	}
	ao = 1048576
X:
	m.StepsLeft = b
	return ao
W:
	ao = 2097152
	goto X
k:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(v-1))))
	if 0 <= bs {
		goto T
	}
	m.StepsLeft = b
	return 2097152
l:
	br = int32(*(*int8)(unsafe.Add(a, uint32(v-2))))
	if 0 <= br {
		goto k
	}
	m.StepsLeft = b
	return 2097152
S:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(v-3))))
	if 0 <= bq {
		goto l
	}
	m.StepsLeft = b
	return 2097152
y:
	if y != 0 {
		ad = d
		ae = l
		af = y
		Q = g
		ag = G
		ah = H
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	if bv&1 != 0 {
		ad = d
		ae = l
		af = y
		Q = g
		ag = G
		ah = H
		goto f
	}
	if l < 4 {
		Y = d
		goto m
	}
	W = d & 3
	if W != 0 {
		goto Y
	}
	L = d
Z:
	as = c - 3
	if uint32(as) <= uint32(L) {
		Y = L
		goto m
	}
	z = L
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	at = bz & -2139062144
	if at != 0 {
		goto ab
	}
	X = z + 4
	if uint32(X) < uint32(as) {
		z = X
		goto aa
	}
	Y = X
m:
	A = 1048576
	switch c - Y - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto ac
	default:
		j = A
		goto a
	}
b:
	if h == 0 {
		goto ad
	}
	aA = o
	aB = h
	q = c - 3
	aC = p
	B = c - 1
	C = c - 2
	goto z
Y:
	n = d - W + 4
	switch W - 2 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	ap = n - 3
	bw = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bw < 0 {
		o = n
		h = ap
		p = g
		goto b
	}
ae:
	aq = n - 2
	bx = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if bx < 0 {
		o = n
		h = aq
		p = g
		goto b
	}
af:
	ar = n - 1
	by = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if by < 0 {
		o = n
		h = ar
		p = g
		goto b
	}
	L = n
	goto Z
ab:
	o = z
	h = int32(uint32(base.I32_ctz(at))>>3) + z
	p = g
	goto b
n:
	ay = c - 1
	az = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	bC = base.B2i32(0 <= az)
	if 0 <= az {
		j = A
		goto a
	}
	o = bC
	h = ay
	p = A
	goto b
o:
	aw = c - 2
	ax = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bB = base.B2i32(ax < 0)
	if ax < 0 {
		o = bB
		h = aw
		p = A
		goto b
	}
	goto n
ac:
	au = c - 3
	av = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bA = base.B2i32(av < 0)
	if av < 0 {
		o = bA
		h = au
		p = A
		goto b
	}
	goto o
ad:
	m.StepsLeft = b
	return 1048576
A:
	m.StepsLeft = b - 1
	bE = Fn637(m, w, c, f)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		aT = N
		aU = w
		aV = q
		aW = O
		aX = B
		aY = C
		aZ = 0
		goto g
	}
	D = bE
	goto B
C:
	bH = base.B2i32(D <= 0)
	if D <= 0 {
		aR = bH
		goto L
	}
	r = 2097152
	x = D + w
	if c == x {
		j = r
		goto a
	}
	if c-x < 4 {
		ab = x
		goto p
	}
	Z = x & 3
	if Z != 0 {
		goto ag
	}
	P = x
ah:
	if uint32(q) <= uint32(P) {
		ab = P
		goto p
	}
	E = P
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	aH = bL & -2139062144
	if aH != 0 {
		goto aj
	}
	aa = E + 4
	if uint32(aa) < uint32(q) {
		E = aa
		goto ai
	}
	ab = aa
p:
	switch c - ab - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto ak
	default:
		j = r
		goto a
	}
c:
	if i != 0 {
		N = t
		w = i
		O = r
		goto e
	}
	aM = t
	aN = i
	ac = r
	goto D
ag:
	s = x - Z + 4
	switch Z - 2 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	aE = s - 3
	bI = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if bI < 0 {
		t = s
		i = aE
		goto c
	}
al:
	aF = s - 2
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if bJ < 0 {
		t = s
		i = aF
		goto c
	}
am:
	aG = s - 1
	bK = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if bK < 0 {
		t = s
		i = aG
		goto c
	}
	P = s
	goto ah
aj:
	aI = int32(uint32(base.I32_ctz(aH))>>3) + E
	if aI != 0 {
		N = E
		w = aI
		O = r
		goto e
	}
	j = r
	goto a
q:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	bO = base.B2i32(0 <= aL)
	if 0 <= aL {
		j = r
		goto a
	}
	t = bO
	i = B
	goto c
r:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	bN = base.B2i32(aK < 0)
	if aK < 0 {
		t = bN
		i = C
		goto c
	}
	goto q
ak:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	bM = base.B2i32(aJ < 0)
	if aJ < 0 {
		t = bM
		i = q
		goto c
	}
	goto r
F:
	aP = base.B2i32(uint32(F) < uint32(c))
	if aP != 0 {
		ai = aP
		goto G
	}
	m.StepsLeft = b
	return 2097152
H:
	m.StepsLeft = b - 1
	bS = Fn637(m, F, c, f)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bT = m.G1
	if bT == aQ {
		aT = F
		aU = ai
		aV = af
		aW = Q
		aX = ag
		aY = ah
		aZ = aQ
		goto g
	}
	R = bS
	goto I
J:
	bV = base.B2i32(0 < R)
	if 0 < R {
		F = F + R
		aO = bV
		goto E
	}
	goto K
M:
	aS = aR
	goto N
O:
	m.StepsLeft = b
	return j
}
func Fn4029(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, bf, bg, bh, bi, bj, q, bk, bl, bm, bn, bo, bp, e, ar, as int32
	var u, v, w, bq, br, bs, bt, bu, bv, bw, g, bx, x, at, au, D int32
	var y, by, bz, av, bA, aw, ax, W, bB, ay, X, bC, bD, Y, bE, b int32
	var Z, bF, bG, z, bH, aa, bI, bJ, bK, bL, bM, A, bN, bO, bP, bQ int32
	var bR, ab, ac, ad, ae, az, bS, bT, bU, bV, bW, bX, bY, aA, bZ, af int32
	var aB, b0, aC, aD, ag, ah, b1, aE, E, aF, b2, b3, aG, b4, b5, b6 int32
	var b7, b8, b9, ca, B, cb, cc, cd, aH, aI, ce, c, cf, cg, ch, aJ int32
	var aK, aL, aM, F, ai, G, H, ci, aN, aO, I, J, cj, aP, ck, cl int32
	var cm, aQ, K, cn, aj, aR, co, cp, ak, cq, cr, aS, aT, r, al, cs int32
	var ct, cu, cv, cw, cx, L, am, s, f, N, cy, an, C, cz, aU, aV int32
	var O, P, cA, aW, cB, cC, cD, aX, Q, cE, ao, aY, cF, cG, ap, aZ int32
	var cH, a0, a1, a2, R, cI, S, cJ, cK, cL, T, cM, a3, cN, cO, a4 int32
	var a5, U, a6, cP, a7, cQ, cR, cS, V, a8, a9, ba, aq, cT, bb, cU int32
	var cV, cW, bc, bd, cX, cY, cZ, be, c0, h, i, j, k, l, n, o int32
	var c1, c2, c3, c4, c5, c6, t, c7, c8, c9 int32
	p = 0
	bf = m.G1
	if bf == 2 {
		goto m
	}
	e = l0
	ar = p
	as = p
	u = p
	v = p
	w = p
n:
	bq = m.G1
	if bq == 2 {
		goto o
	}
	g = p
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	D = ar
	y = as
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	W = D
t:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(g == ay) != 0 {
		goto u
	}
	Y = e
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	b = Y
	Z = W
d:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	z = Z
y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	c = y
A:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	F = z
	ai = u
	G = v
	H = w
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	I = F
	J = ai
G:
	cj = m.G1
	if J != 0 {
		goto H
	}
	aP = 1
I:
	if aP != 0 {
		goto J
	}
	K = I
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	aS = K
	aT = J
M:
	r = aS
	al = aT
N:
	cs = m.G1
	if cs == 0 {
		goto O
	}
	s = r
	f = al
	N = H
P:
	cy = m.G1
	if cy == 0 {
		goto Q
	}
	an = G
	C = N
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	O = s
	P = an
T:
	cA = m.G1
	if P != 0 {
		goto U
	}
	aW = 1
V:
	if aW != 0 {
		goto W
	}
	Q = O
X:
	cE = m.G1
	if cE == 0 {
		goto Y
	}
	a0 = Q
	a1 = P
Z:
	a2 = a0
	R = a1
aa:
	cI = m.G1
	if cI != 0 {
		goto ab
	}
	S = c + 12
ac:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	T = R
ae:
	cM = m.G1
	if cM == 0 {
		goto af
	}
	a5 = S
	U = T
	a6 = C
ag:
	cP = m.G1
	if cP == 0 {
		goto ah
	}
	ba = a5
	aq = a6
ai:
	cT = m.G1
	if U != 0 {
		goto aj
	}
	bb = 1
ak:
	if bb != 0 {
		goto al
	}
am:
	cW = m.G1
	if cW == 0 {
		goto an
	}
b:
	cZ = m.G1
	if cZ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bk
	ar = bp
	as = bl
	u = bm
	v = bn
	w = bo
	goto n
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = o
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	m.StepsLeft = d
	return 0
o:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	g = bw
	goto p
q:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	at = 10240
	if x&at != at {
		goto c
	}
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	if x&31 == 27 {
		goto c
	}
	if x&1073876992 != 0 {
		m.StepsLeft = d
		return e
	}
c:
	au = 12288
	D = base.B2i32(x&au != au)
	y = x
	goto r
s:
	if D != 0 {
		b = e
		Z = D
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e+16)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	bA = base.B2i32(av&32 == 0)
	if av&32 == 0 {
		b = e
		Z = bA
		goto d
	}
	aw = 0
	ax = base.B2i32(y&2048 == aw)
	if ax != aw {
		W = ax
		goto t
	}
	m.StepsLeft = d
	return e
u:
	X = 0
	m.StepsLeft = d - 1
	bC = Fn3985(m, X, e, X)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = e
		i = W
		j = y
		k = u
		l = v
		n = w
		o = X
		goto a
	}
	Y = bC
	goto v
w:
	m.StepsLeft = d
	return Y
x:
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	z = bG
	goto y
z:
	aa = 0
	bI = m.G1
	if bI == 2 {
		goto ap
	}
	ab = z
	ac = aa
	ad = 8197
	ae = 20
	az = aa
aq:
	bS = m.G1
	if bS == 2 {
		goto ar
	}
	aA = aa
as:
	bZ = m.G1
	if bZ == 0 {
		goto at
	}
	ag = ab
	ah = az
au:
	b1 = m.G1
	aE = 0
	if base.B2i32(b1 == aE)|base.B2i32(aA == aE) != 0 {
		goto av
	}
	aG = ag
aw:
	b4 = m.G1
	if b4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = 1
	ce = m.G1
	if ce == aI {
		h = b
		i = z
		j = y
		k = u
		l = v
		n = w
		o = aI
		goto a
	}
	c = aH
	goto A
ap:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ab = bN
	ac = bO
	ad = bP
	ae = bQ
	az = bR
	goto aq
ay:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = E
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ah
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aH = 0
	goto e
ar:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aA = bY
	goto as
at:
	af = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if af != 0 {
		goto az
	}
	aC = af
	aD = 0
aA:
	ag = aC
	ah = aD
	goto au
az:
	aB = af + 12
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = aB
	aD = b0
	goto aA
av:
	E = 0
	aF = 1
	m.StepsLeft = d - 1
	b2 = Fn1438(m, ah, ac, ad, E, E, E, aF, ae)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == aF {
		goto ay
	}
	aG = b2
	goto aw
ax:
	aH = aG
	goto e
B:
	m.StepsLeft = d - 1
	Fn4765(m, c)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		h = b
		i = z
		j = c
		k = u
		l = v
		n = w
		o = 2
		goto a
	}
	goto C
D:
	aJ = 0
	aK = base.B2i32(c == aJ) | base.B2i32(c&3 != aJ)
	if aK != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&31 == 27 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL | 131072
f:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	F = aM
	ai = -13
	G = aK
	H = base.B2i32(uint32(aM&532676608) < 12582912)
	goto E
F:
	if H != 0 {
		r = F
		al = ai
		goto N
	}
	aN = 127
	aO = int32(uint32(F)>>22) & aN
	I = aO
	J = base.B2i32(aO != aN)
	goto G
H:
	aP = cj
	goto I
J:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 3) != 0 {
		goto aB
	}
	aQ = I
aC:
	K = aQ
	goto K
aB:
	m.StepsLeft = d - 1
	cl = Fn604(m, b)
	a = m.M
	d = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = b
		i = I
		j = c
		k = J
		l = G
		n = H
		o = 3
		goto a
	}
	aQ = cl
	goto aC
L:
	aj = 0
	if K < aj {
		ak = aj
		goto g
	}
	aR = K & 16777215
	co = *(*int32)(unsafe.Add(a, _consts[28]))
	if co <= aR {
		ak = aj
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aR*12)+uint32(_consts[29])))
	ak = cp
g:
	cq = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = cr
	aT = -12 - cq
	goto M
O:
	if r&8192 == 0 {
		goto aD
	}
	if r&1073745920 != 0 {
		goto aE
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+16)))
	L = r
	am = cx
h:
	s = L
	f = am
	N = base.B2i32(L&537014272 == 8192)
	goto P
aD:
	ct = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	L = cv
	am = cu + al
	goto h
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	L = r
	am = cw
	goto h
Q:
	if N != 0 {
		a5 = s
		U = G
		a6 = N
		goto ag
	}
	an = 1
	C = base.B2i32(uint32(s&532676608) < 12582912)
	goto R
S:
	if C != 0 {
		a2 = s
		R = an
		goto aa
	}
	aU = 127
	aV = int32(uint32(s)>>22) & aU
	O = aV
	P = base.B2i32(aV != aU)
	goto T
U:
	aW = cA
	goto V
W:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 4) != 0 {
		goto aF
	}
	aX = O
aG:
	Q = aX
	goto X
aF:
	m.StepsLeft = d - 1
	cC = Fn604(m, b)
	a = m.M
	d = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = b
		i = O
		j = c
		k = f
		l = P
		n = C
		o = 4
		goto a
	}
	aX = cC
	goto aG
Y:
	ao = 0
	if Q < ao {
		ap = ao
		goto i
	}
	aY = Q & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[28]))
	if cF <= aY {
		ap = ao
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aY*12)+uint32(_consts[29])))
	ap = cG
i:
	aZ = ap + 12
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cH
	goto Z
ab:
	S = a2
	goto ac
ad:
	m.StepsLeft = d - 1
	cK = Fn1548(m, f, R)
	a = m.M
	d = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		h = b
		i = S
		j = c
		k = f
		l = R
		n = C
		o = 5
		goto a
	}
	T = cK
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	a3 = b + 12
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cN&32 != 0 {
		goto aH
	}
	a4 = a3
aI:
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, T, a4, f)
	goto b
aH:
	cO = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cO
	goto aI
ah:
	a7 = 12
	cQ = *(*int32)(unsafe.Add(a, uint32(b+a7)))
	*(*int32)(unsafe.Add(a, uint32(c+a7))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cR | cS&1073741824
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V & -1073741825
	a8 = 0
	a9 = base.B2i32(b == a8) | base.B2i32(b&3 != a8)
	if a9 != 0 {
		goto j
	}
	if 0 <= V {
		goto j
	}
	if V&31 != 27 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	ba = V
	aq = a9
	goto ai
aj:
	bb = cT
	goto ak
al:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 6) != 0 {
		goto aJ
	}
aK:
	goto am
aJ:
	m.StepsLeft = d - 1
	Fn1499(m, b, c)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		h = b
		i = ba
		j = c
		k = f
		l = U
		n = aq
		o = 6
		goto a
	}
	goto aK
an:
	if aq != 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if bc&31 == 27 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bc | 4096
k:
	if U != 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 == 27 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd | 131072
l:
	cX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cY | 262144
	goto b
ao:
	be = 8
	c0 = *(*int32)(unsafe.Add(a, uint32(b+be)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+be))) = c0
	m.StepsLeft = d
	return c
}
func Fn4103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, d, c, h, H, aL, am, I, an, J, K, L, aM int32
	var D, bN, bO, bP, bQ, bR, bS, bT, n, bU, aN, aO, ao, N, bV, aP int32
	var bW, bX, e, bY, aQ, V, W, bZ, aR, aS, X, Y, b0, aT, b1, b2 int32
	var aU, b3, aV, Z, b4, aW, ap, aX, b5, b6, aq, b7, b8, b9, aY, aa int32
	var ab, ac, ca, cb, cc, ar, cd, ce, aZ, a0, as, at, a1, cf, au, cg int32
	var a2, ch, ci, av, a3, aw, cj, a4, a5, a6, i, F, o, j, q, k int32
	var ck, cl, cm, cn, E, co, cp, cq, cr, ax, cs, ay, ct, a7, a8, az int32
	var aA, cu, cv, cw, a9, O, P, cx, aB, ba, ad, cy, aC, ae, G, cz int32
	var af, cA, ag, cB, cC, cD, bb, bc, Q, cE, bd, ah, aD, be, bf, bg int32
	var bh, bi, aE, cF, bj, bk, bl, ai, aF, bm, bn, cG, bo, aj, cH, bp int32
	var bq, br, aG, R, ak, S, aH, bs, cI, T, cJ, cK, cL, U, cM, aI int32
	var aJ, al, cN, bt, cO, aK, cP, bu, p, cQ, r, s, t, u, v, w int32
	var x, y, z, A, B, C, cR, cS, cT, cU, cV, cW, g, cX, cY, cZ int32
	l = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	d = l0
	c = l1
	h = l2
	H = l3
	aL = l
	am = l
	I = l
	an = l
	J = l
	K = l
	L = l
	aM = l
	D = l
f:
	bN = m.G1
	if bN == 2 {
		goto g
	}
	n = l
h:
	bU = m.G1
	if bU == 0 {
		goto i
	}
	ao = aL
	N = aM
j:
	bV = m.G1
	aP = 0
	if base.B2i32(bV == aP)|base.B2i32(n == aP) != 0 {
		goto k
	}
	e = an
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	V = ao
	W = am
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	X = V
	Y = W
p:
	b0 = m.G1
	if X != 0 {
		goto q
	}
	aT = 1
r:
	if aT != 0 {
		goto s
	}
	Z = Y
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	aa = X
	ab = Z
	ac = I
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	ar = aa
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	a0 = ab
z:
	as = ar
	at = a0
	a1 = ac
A:
	cf = m.G1
	if cf != 0 {
		goto B
	}
	au = base.B2i32(as != 3145728)
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	i = au
	F = at
	o = a1
	j = J
	q = K
	k = L
E:
	ck = m.G1
	if ck|h == 0 {
		goto F
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
	E = D
H:
	co = m.G1
	if co == 0 {
		goto I
	}
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
	ax = d
L:
	cs = m.G1
	if cs == 0 {
		az = ax
		aA = F
		goto M
	}
	ay = ax
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	a7 = ay
	a8 = F
O:
	az = a7
	aA = a8
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 5) != 0 {
		goto P
	}
	a9 = aA
Q:
	O = az
	P = a9
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	aC = O
	ae = c
	G = h
T:
	cz = m.G1
	if cz == 0 {
		goto U
	}
	af = aC
V:
	cA = m.G1
	if cA == 0 {
		goto W
	}
	ag = af
X:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(n == 6) != 0 {
		goto Y
	}
	bb = ae
Z:
	bc = ag
	Q = bb
aa:
	cE = m.G1
	if cE == 0 {
		goto ab
	}
	be = bc
	bf = Q
	bg = G
ac:
	bh = be
	bi = bf
	aE = bg
ad:
	cF = m.G1
	if cF != 0 {
		goto ae
	}
	bj = aE + i
af:
	bk = bh
	bl = bi
	ai = aE
	aF = bj
	bm = P
	bn = E
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	bp = bk
	bq = bl
	br = bm
ai:
	aG = bp
	R = bq
	ak = ai
	S = aF
	aH = br
	bs = o
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = m.G1
	if cI != 0 {
		goto ak
	}
	T = R + S
al:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 7) != 0 {
		goto am
	}
	U = aG
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	bt = R
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	aK = bt
ar:
	cP = m.G1
	if cP != 0 {
		goto as
	}
	bu = aK + ak
at:
	p = bu
a:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 52
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bA
	c = bM
	h = bB
	H = bC
	aL = bD
	am = bE
	I = bF
	an = bG
	J = bH
	K = bI
	L = bJ
	aM = bK
	D = bL
	goto f
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = C
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 52
	m.StepsLeft = b
	return 0
g:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	n = bT
	goto h
i:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	ao = aN
	N = aO
	goto j
k:
	m.StepsLeft = b - 1
	bW = Fn631(m, d, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		r = d
		s = c
		t = h
		u = ao
		v = am
		w = I
		x = an
		y = J
		z = K
		A = L
		B = D
		C = 0
		goto b
	}
	e = bW
	goto l
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aQ & 3145728
	W = aQ
	goto n
o:
	if V != 0 {
		as = V
		at = W
		a1 = I
		goto A
	}
	aR = 127
	aS = int32(uint32(W)>>22) & aR
	X = base.B2i32(aS != aR)
	Y = aS
	goto p
q:
	aT = b0
	goto r
s:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto av
	}
	aV = Y
aw:
	Z = aV
	goto t
av:
	m.StepsLeft = b - 1
	b2 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aU = 1
	b3 = m.G1
	if b3 == aU {
		r = d
		s = c
		t = h
		u = X
		v = Y
		w = I
		x = e
		y = J
		z = K
		A = L
		B = D
		C = aU
		goto b
	}
	aV = b2
	goto aw
u:
	aW = c + 12
	ap = 0
	if Z < ap {
		aq = ap
		goto d
	}
	aX = Z & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b5 <= aX {
		aq = ap
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aX*12)+uint32(_consts[29])))
	aq = b6
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b8&32 != 0 {
		goto ax
	}
	aY = aW
ay:
	aa = aY
	ab = aq
	ac = b7
	goto v
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = b9
	goto ay
w:
	m.StepsLeft = b - 1
	cb = Fn3992(m, aa, ac, ab)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = d
		s = c
		t = h
		u = aa
		v = ab
		w = ac
		x = e
		y = J
		z = K
		A = L
		B = D
		C = 2
		goto b
	}
	ar = cb
	goto x
y:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = ar | ce&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	a0 = aZ
	goto z
B:
	au = as
	goto C
D:
	if au == 0 {
		goto az
	}
	a2 = d + 12
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ch&32 != 0 {
		goto aA
	}
	av = a2
aB:
	a3 = c + 12
	aw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at&8192 != 0 {
		goto aC
	}
	a4 = a3
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a6 = base.B2i32(a5 <= aw)
	if a6 == 0 {
		goto aE
	}
	i = av
	F = a6
	o = aw
	j = av + aw
	q = a4
	k = a5
	goto E
az:
	p = -1
	goto a
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	av = ci
	goto aB
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cj
	goto aD
aE:
	p = -1
	goto a
F:
	bk = d
	bl = c
	ai = 0
	aF = i
	bm = F
	bn = D
	goto ag
G:
	m.StepsLeft = b - 1
	cm = Fn4046(m, d)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = D
		C = 3
		goto b
	}
	E = cm
	goto H
I:
	if H != 0 {
		ay = d
		goto c
	}
	if E != 0 {
		ay = d
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	cq = Fn4045(m, d, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 4
		goto b
	}
	ax = cq
	goto L
N:
	if H != 0 {
		O = o
		P = k
		goto R
	}
	a7 = o
	a8 = k
	goto O
P:
	m.StepsLeft = b - 1
	cv = Fn4045(m, c, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = az
		s = c
		t = h
		u = i
		v = aA
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 5
		goto b
	}
	a9 = cv
	goto Q
S:
	aB = -1
	if h < 0 {
		goto aF
	}
	ad = h
aG:
	cy = base.B2i32(O-ad < P)
	if O-ad < P {
		p = aB
		goto a
	}
	aC = cy
	ae = aB
	G = ad
	goto T
aF:
	ba = O + h
	if ba < 0 {
		p = aB
		goto a
	}
	ad = ba
	goto aG
U:
	if H != 0 {
		bh = aC
		bi = ae
		aE = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	af = base.B2i32(E == 0)
	goto V
W:
	if af == 0 {
		bc = af
		Q = G + i
		goto aa
	}
	ag = N + 12
	goto X
Y:
	m.StepsLeft = b - 1
	cC = Fn4063(m, i, j, ag, e)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		r = ag
		s = ae
		t = G
		u = i
		v = P
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 6
		goto b
	}
	bb = cC
	goto Z
ab:
	if uint32(j) < uint32(Q) {
		goto aH
	}
	bd = Q
aI:
	if Q != 0 {
		goto aJ
	}
	ah = 0
aK:
	if ah != 0 {
		goto aL
	}
	aD = j
aM:
	be = aD
	bf = ah
	bg = aD - i
	goto ac
aH:
	bd = j
	goto aI
aJ:
	ah = bd
	goto aK
aL:
	aD = ah
	goto aM
ae:
	bj = i
	goto af
ah:
	if k == 0 {
		goto aN
	}
	bo = o - ai
	m.StepsLeft = b - 1
	aj = Fn3382(m, q, k, aF, bo, e)
	a = m.M
	b = m.StepsLeft
	cH = base.B2i32(aj < 0)
	if aj < 0 {
		p = aj
		goto a
	}
	bp = cH
	bq = aj
	br = bo
	goto ai
aN:
	p = ai
	goto a
ak:
	T = bs
	goto al
am:
	m.StepsLeft = b - 1
	cK = Fn3531(m, e, S, T, j)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		r = aG
		s = R
		t = ak
		u = S
		v = aH
		w = T
		x = e
		y = j
		z = q
		A = k
		B = bn
		C = 7
		goto b
	}
	U = cK
	goto an
ao:
	if U == T {
		aK = R
		goto ar
	}
	aI = U - S
	aJ = aH - aI
	if !(0 < aJ) {
		bt = aI
		goto ap
	}
	m.StepsLeft = b - 1
	al = Fn3382(m, q, k, U, aJ, e)
	a = m.M
	b = m.StepsLeft
	cN = base.B2i32(al < 0)
	if al < 0 {
		p = al
		goto a
	}
	aG = cN
	R = al
	ak = aI + ak
	S = U
	aH = aJ
	bs = T
	goto aj
aq:
	p = -1
	goto a
as:
	bu = aK
	goto at
au:
	m.G0 = N + 16
	m.StepsLeft = b
	return p
}
func Fn4149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cY, cZ, c0, c1, c2, F, c3, c4, c5, c6, c7, c8, c9, u, G int32
	var B, bs, aL, bt, aM, da, db, dc, dd, de, df, dg, f, dh, di, bu int32
	var ae, C, dj, af, aN, dk, bv, dl, T, ag, e, W, v, dm, dn, bw int32
	var do, dp, bx, D, dq, by, H, ah, dr, ds, X, ai, dt, bz, bA, bB int32
	var aj, ak, al, am, du, bC, aO, dv, dw, dx, dy, dz, aP, dA, dB, dC int32
	var aQ, bD, bE, dD, dE, dF, dG, dH, dI, dJ, bF, dK, an, dL, I, dM int32
	var dN, dO, dP, dQ, dR, bG, dS, dT, aR, dU, bH, dV, aS, dW, ao, aT int32
	var aU, dX, bI, bJ, dY, dZ, d0, d1, d2, d3, d4, aV, d5, d6, d7, bK int32
	var d8, d9, Y, ap, aq, ar, as, at, ea, bL, bM, eb, ec, Z, J, d int32
	var U, c, K, ed, ee, ef, au, eg, bN, eh, ei, bO, ej, av, E, ek int32
	var bP, el, em, en, eo, ep, bQ, eq, er, aw, bR, es, ax, et, eu, ev int32
	var ew, ex, ey, ez, eA, bS, eB, eC, aW, eD, bT, eE, eF, aX, eG, eH int32
	var eI, eJ, eK, eL, bU, eM, eN, eO, bV, eP, aa, eQ, ay, L, eR, eS int32
	var eT, az, eU, bW, eV, bX, bY, bZ, g, q, h, eW, aA, eX, b0, b1 int32
	var b2, aY, eY, b3, eZ, e0, e1, e2, e3, aB, e4, e5, e6, e7, aC, aZ int32
	var a0, a1, e8, e9, fa, fb, fc, fd, fe, ff, b4, b5, b6, fg, fh, b7 int32
	var fi, fj, fk, fl, fm, fn, fo, aD, fp, fq, fr, b8, fs, a2, ft, b9 int32
	var ca, ab, fu, N, fv, fw, fx, fy, cb, fz, fA, a3, fB, cc, fC, a4 int32
	var fD, fE, cd, aE, fF, ce, cf, a5, fG, fH, a6, fI, a7, cg, ch, ci int32
	var cj, aF, aG, fJ, a8, fK, fL, fM, fN, fO, a9, fP, fQ, fR, ac, ck int32
	var cl, fS, fT, fU, fV, fW, fX, fY, ba, fZ, f0, f1, aH, bb, f2, cm int32
	var f3, f4, r, f5, f6, f7, cn, f8, f9, co, cp, bc, cq, ga, cr, cs int32
	var ct, cu, gb, gc, gd, ge, gf, gg, bd, gh, gi, gj, cv, gk, be, gl int32
	var aI, O, gm, cw, aJ, P, gn, cx, cy, cz, bf, bg, gp, gq, gr, bh int32
	var gs, bi, Q, gt, cA, gu, gv, R, gw, cB, cC, cD, cE, cF, bj, gx int32
	var bk, gy, gz, gA, gB, gC, bl, gD, gE, gF, ad, cG, cH, gG, gH, gI int32
	var gJ, gK, gL, gM, bm, gN, gO, gP, aK, bn, gQ, cI, gR, gS, s, gT int32
	var gU, gV, cJ, gW, gX, cK, cL, bo, cM, gY, cN, cO, cP, cQ, gZ, g0 int32
	var g1, g2, g3, g4, bp, g5, g6, g7, cR, g8, cS, w, x, t, y, z int32
	var A, g9, cT, cU, cV, cW, bq, cX, ha, hb, br, hc, hd, he, i, j int32
	var k, l, n, o, p, hf, hg, hh, hi, hj, hk, S, hl, hm, hn int32
	V = 0
	cY = m.G1
	if cY == 2 {
		goto s
	}
	u = l0
	G = l1
	B = l2
	bs = V
	aL = V
	bt = V
	aM = V
t:
	da = m.G1
	if da == 2 {
		goto u
	}
	f = V
v:
	dh = m.G1
	if dh == 0 {
		goto w
	}
	ae = bs
	C = bt
x:
	dj = m.G1
	if dj == 0 {
		goto y
	}
	T = u
	ag = G
	e = ae
	W = aL
	v = aM
z:
	dm = m.G1
	if dm|ag != 0 {
		goto A
	}
	D = W >> 1
B:
	dq = m.G1
	if dq == 0 {
		goto C
	}
	aj = T
	ak = ag
	al = B
	am = D
D:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	d9 = m.G1
	if d9 == 0 {
		w = aj
		x = ak
		t = al
		y = e
		z = am
		A = v
		goto b
	}
	Y = aj
	ap = ak
	aq = al
	ar = e
	as = am
	at = v
g:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	ec = m.G1
	if ec == 0 {
		goto I
	}
	Z = Y
	J = ap
	d = aq
	U = ar
	c = as
	K = at
c:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	au = Z
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	av = au
	E = U
M:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	aa = K
O:
	eQ = m.G1
	if eQ == 0 {
		goto P
	}
	ay = av
	L = J
Q:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	az = ay
S:
	eU = m.G1
	if eU == 0 {
		goto T
	}
	bX = az
	bY = E
U:
	bZ = bX
	g = L
	q = bY
	h = aa
V:
	eW = m.G1
	if eW != 0 {
		goto W
	}
	aA = base.B2i32(q == 0)
X:
	eX = m.G1
	if eX == 0 {
		goto Y
	}
	aY = aA
Z:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	a2 = aY
ab:
	ft = m.G1
	if ft == 0 {
		goto ac
	}
	aF = a2
	aG = d
ad:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 7) != 0 {
		goto ae
	}
	be = aG
af:
	gl = m.G1
	if gl == 0 {
		w = aF
		x = g
		t = be
		y = q
		z = c
		A = h
		goto b
	}
	aI = aF
	O = be
d:
	gm = m.G1
	if gm == 0 {
		goto ag
	}
	aJ = aI
	P = q
ah:
	gn = m.G1
	if gn == 0 {
		goto ai
	}
	bg = aJ
aj:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	bh = P
al:
	gs = m.G1
	if gs == 0 {
		goto am
	}
an:
	bi = bg
	Q = bh
ao:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	R = O
aq:
	gw = m.G1
	if gw == 0 {
		goto ar
	}
	bj = bi
as:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 10) != 0 {
		goto at
	}
	cS = R
au:
	w = bj
	x = g
	t = cS
	y = Q
	z = c
	A = h
b:
	g9 = m.G1
	if g9 == 0 {
		goto av
	}
	cT = w
	cU = x
	cV = t
	cW = y
	bq = z
	cX = A
aw:
	ha = m.G1
	if ha == 0 {
		goto ax
	}
	br = cT
ay:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 11) != 0 {
		goto az
	}
aA:
	he = m.G1
	if he == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 28
	c2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	u = c3
	G = c9
	B = c4
	bs = c5
	aL = c6
	bt = c7
	aM = c8
	goto t
a:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = p
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = o
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 28
	m.StepsLeft = b
	return 0
u:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	f = dg
	goto v
w:
	di = m.G0
	bu = di - 16
	m.G0 = bu
	ae = base.B2i32(u <= 0)
	C = bu
	goto x
y:
	if ae != 0 {
		Y = u
		ap = G
		aq = B
		ar = ae
		as = aL
		at = aM
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = af
	aN = base.B2i32(u == 1)
	if u == 1 {
		Z = u
		J = G
		d = B
		U = af
		c = 0
		K = aN
		goto c
	}
	dk = base.B2i32(u != 2)
	if u != 2 {
		Y = u
		ap = G
		aq = B
		ar = af
		as = dk
		at = aN
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G+4)))
	dl = *(*int32)(unsafe.Add(a, uint32(B+8)))
	T = dl
	ag = base.B2i32(bv&1 == 0)
	e = af
	W = bv
	v = aN
	goto z
A:
	dn = m.G1
	bw = 0
	if base.B2i32(dn == bw)|base.B2i32(f == bw) != 0 {
		goto aC
	}
	bx = W
aD:
	D = bx
	goto B
aC:
	m.StepsLeft = b - 1
	do = Fn2657(m, W)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = T
		j = ag
		k = B
		l = e
		n = W
		o = v
		p = 0
		goto a
	}
	bx = do
	goto aD
C:
	by = 0
	H = base.B2i32(by <= D)
	if H == by {
		goto aE
	}
	ds = base.B2i32(D <= T)
	if D <= T {
		Z = ds
		J = H
		d = B
		U = e
		c = D
		K = v
		goto c
	}
	X = D
aF:
	ai = 2
	dt = base.B2i32(e == 0)
	if e == 0 {
		w = dt
		x = H
		t = ai
		y = e
		z = X
		A = v
		goto b
	}
	bz = e & 3
	if bz != 0 {
		w = bz
		x = H
		t = ai
		y = e
		z = X
		A = v
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = base.B2i32(bA&31 != 6)
	if bA&31 != 6 {
		w = bB
		x = H
		t = ai
		y = e
		z = X
		A = v
		goto b
	}
	aj = bB
	ak = H
	al = ai
	am = X
	goto D
aE:
	ah = T + D
	dr = base.B2i32(ah < 0)
	if ah < 0 {
		X = ah
		goto aF
	}
	Z = dr
	J = H
	d = B
	U = e
	c = ah
	K = v
	goto c
E:
	bC = 2
	aO = 0
	dv = m.G1
	if dv == bC {
		goto aG
	}
	aQ = bC
	bD = aO
	bE = aO
aH:
	dD = m.G1
	if dD == 2 {
		goto aI
	}
	bF = aO
aJ:
	dK = m.G1
	if dK == 0 {
		goto aK
	}
	aT = bD
	aU = bE
aL:
	dX = m.G1
	bI = 0
	if base.B2i32(dX == bI)|base.B2i32(bF == bI) != 0 {
		goto aM
	}
h:
	bK = 1
	d8 = m.G1
	if d8 == bK {
		i = aj
		j = ak
		k = al
		l = e
		n = am
		o = v
		p = bK
		goto a
	}
	goto F
aG:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(aP)))
	dB = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = dA
	bD = dB
	bE = dC
	goto aH
aN:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	goto h
aI:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bF = dJ
	goto aJ
aK:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	dL = *(*int32)(unsafe.Add(a, uint32(an+8)))
	I = dL
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if dM != 0 {
		goto aP
	}
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(I+16)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dP&2147418113 == 1717960705 {
		goto aR
	}
	bG = I + 28
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	dT = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if uint32(bG) < uint32(dS+dT<<2) {
		I = bG
		goto aO
	}
	ao = 0
e:
	aT = ao
	aU = an
	goto aL
aS:
	aR = *(*int32)(unsafe.Add(a, uint32(I+16)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dU&2 != 0 {
		ao = aR
		goto e
	}
	bH = aR
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bH-4)))
	aS = dV & -4
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dW&2 == 0 {
		bH = aS
		goto aT
	}
	ao = aS
	goto e
aP:
	dN = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dN != 0 {
		goto aS
	}
	goto aQ
aR:
	dQ = *(*int32)(unsafe.Add(a, uint32(I+8)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	ao = dR
	goto e
aM:
	bJ = 1
	m.StepsLeft = b - 1
	Fn4951(m, aU, aT, bJ, aQ)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bJ {
		goto aN
	}
	goto h
G:
	bL = 1
	bM = 2
	m.StepsLeft = b - 1
	Fn4903(m, Y, bL, bM)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bL {
		i = Y
		j = ap
		k = aq
		l = ar
		n = as
		o = at
		p = bM
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	ee = Fn4046(m, d)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = Z
		j = J
		k = d
		l = U
		n = c
		o = K
		p = 3
		goto a
	}
	au = ee
	goto K
L:
	if au != 0 {
		bZ = au
		g = J
		q = U
		h = K
		goto V
	}
	bN = d + 12
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eh&32 != 0 {
		goto aU
	}
	bO = bN
aV:
	ej = *(*int32)(unsafe.Add(a, uint32(d+8)))
	av = ej
	E = bO
	goto M
aU:
	ei = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = ei
	goto aV
N:
	bP = 0
	el = m.G1
	if el == 2 {
		goto aW
	}
	aw = d
	bR = bP
aX:
	es = m.G1
	if es != 0 {
		goto aY
	}
	ax = 0
aZ:
	et = m.G1
	eu = m.G1
	if eu == 2 {
		goto a0
	}
	bS = bP
a1:
	if base.B2i32(et == 0)|base.B2i32(bS == 0) != 0 {
		goto a2
	}
	aW = aw
a3:
	eD = m.G1
	if eD == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eP = m.G1
	if eP == 1 {
		i = av
		j = J
		k = d
		l = E
		n = c
		o = K
		p = 4
		goto a
	}
	aa = bV
	goto O
a5:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aw
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ax
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	bV = 0
	goto i
aW:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	er = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aw = eq
	bR = er
	goto aX
aY:
	ax = bR
	goto aZ
a0:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bS = eA
	goto a1
a2:
	m.StepsLeft = b - 1
	eB = Fn604(m, aw)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto a5
	}
	aW = eB
	goto a3
a4:
	if aW < 0 {
		aX = ax
		goto j
	}
	bT = aW & 16777215
	eE = *(*int32)(unsafe.Add(a, _consts[28]))
	if eE <= bT {
		aX = ax
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bT*12)+uint32(_consts[29])))
	aX = eF
j:
	bV = aX
	goto i
P:
	ay = av + E
	L = E + c
	goto Q
R:
	m.StepsLeft = b - 1
	eS = Fn3536(m, aa, E, L, ay)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		i = ay
		j = L
		k = d
		l = E
		n = c
		o = aa
		p = 5
		goto a
	}
	az = eS
	goto S
T:
	bW = base.B2i32(az != L)
	if az != L {
		cT = bW
		cU = L
		cV = d
		cW = E
		bq = c
		cX = aa
		goto aw
	}
	eV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bX = bW
	bY = eV
	goto U
W:
	aA = bZ
	goto X
Y:
	if aA != 0 {
		aI = aA
		O = d
		goto d
	}
	b0 = q & 3
	if b0 != 0 {
		aI = b0
		O = d
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	b2 = base.B2i32(b1&31 != 6)
	if b1&31 != 6 {
		aI = b2
		O = d
		goto d
	}
	aY = b2
	goto Z
aa:
	b3 = 0
	eZ = m.G1
	if eZ == 2 {
		goto a6
	}
	aC = q
	aZ = d
	a0 = c
	a1 = b3
a7:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto a8
	}
	b4 = b3
a9:
	if base.B2i32(e8 == 0)|base.B2i32(b4 == 0) != 0 {
		goto ba
	}
	b7 = aC
bb:
	fi = m.G1
	if fi == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fs = m.G1
	if fs == 1 {
		i = aY
		j = g
		k = d
		l = q
		n = c
		o = h
		p = 6
		goto a
	}
	a2 = b8
	goto ab
a6:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = e4
	aZ = e5
	a0 = e6
	a1 = e7
	goto a7
bd:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = b6
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = a1
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	b8 = 0
	goto k
a8:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	b4 = ff
	goto a9
ba:
	b5 = 1
	b6 = 0
	m.StepsLeft = b - 1
	fg = Fn3394(m, aC, aZ, a0, a1, b5, b6)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == b5 {
		goto bd
	}
	b7 = fg
	goto bb
bc:
	b8 = b7
	goto k
ac:
	b9 = 0
	ca = base.B2i32(b9 <= a2)
	if ca == b9 {
		goto be
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	fu = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	N = fu
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if fv != 0 {
		goto bg
	}
bh:
	fx = *(*int32)(unsafe.Add(a, uint32(N+16)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if fy&2147418113 == 1717960705 {
		goto bi
	}
	cb = N + 28
	fz = *(*int32)(unsafe.Add(a, uint32(ab)))
	fA = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if uint32(cb) < uint32(fz+fA<<2) {
		N = cb
		goto bf
	}
l:
	ce = ab + 52
bj:
	cf = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if a5 == 0 {
		a6 = cf
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fG&61440 != 8192 {
		a6 = cf
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a6 = fH
m:
	fI = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(fI)))
	cg = 0
	ch = base.B2i32(a7+1073741824 < cg)
	if ch == cg {
		goto bk
	}
	aF = ch
	aG = a7
	goto ad
be:
	w = ca
	x = g
	t = 2
	y = q
	z = c
	A = h
	goto b
f:
	fF = *(*int32)(unsafe.Add(a, uint32(ab+48)))
	if fF == aE {
		goto l
	}
	ce = aE - 8
	goto bj
bi:
	fE = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cd = *(*int32)(unsafe.Add(a, uint32(fE+4)))
	if cd == 0 {
		goto l
	}
	aE = cd
	goto f
bl:
	a3 = *(*int32)(unsafe.Add(a, uint32(N+16)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fB&2 != 0 {
		aE = a3
		goto f
	}
	cc = a3
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cc-4)))
	a4 = fC & -4
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if fD&2 == 0 {
		cc = a4
		goto bm
	}
	aE = a4
	goto f
bg:
	fw = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if fw != 0 {
		goto bl
	}
	goto bh
bk:
	ci = 1
	cj = a7 << (uint(ci) % 32)
	w = cj
	x = g
	t = cj | ci
	y = q
	z = c
	A = h
	goto b
ae:
	a8 = 0
	fK = m.G1
	if fK == 2 {
		goto bn
	}
	ac = aG
	ck = a8
	cl = a8
bo:
	fS = m.G1
	if fS == 2 {
		goto bp
	}
	ba = a8
bq:
	fZ = m.G1
	if fZ == 0 {
		goto br
	}
	aH = ck
	bb = cl
bs:
	f2 = m.G1
	cm = 0
	if base.B2i32(f2 == cm)|base.B2i32(ba == cm) != 0 {
		goto bt
	}
	r = aH
bu:
	f5 = m.G1
	if f5 == 0 {
		goto bv
	}
bw:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(ba == 1) != 0 {
		goto bx
	}
by:
	f9 = m.G1
	if f9 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gk = m.G1
	if gk == 1 {
		i = aF
		j = g
		k = aG
		l = q
		n = c
		o = h
		p = 7
		goto a
	}
	be = cv
	goto af
bn:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 12
	fO = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(a9)))
	fQ = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ac = fP
	ck = fR
	cl = fQ
	goto bo
o:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = cu
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bb
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	cv = 0
	goto n
bp:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	ba = fY
	goto bq
br:
	f0 = *(*int32)(unsafe.Add(a, _consts[3]))
	f1 = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = f1
	bb = f0
	goto bs
bt:
	m.StepsLeft = b - 1
	f3 = Fn1440(m, aH, bb, 10, 20)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		ct = aH
		cu = 0
		goto o
	}
	r = f3
	goto bu
bv:
	f6 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f6&-253953 | 57344
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4765(m, r)
	a = m.M
	b = m.StepsLeft
	cn = 1
	f8 = m.G1
	if f8 == cn {
		ct = r
		cu = cn
		goto o
	}
	goto by
bz:
	co = ac >> 31
	cp = co ^ ac - co
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if bc&16384 != 0 {
		goto bA
	}
	ga = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = cp
	cr = bc
	cs = 1
bB:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = cs
	if ac < 0 {
		goto bC
	}
bD:
	cv = r
	goto n
bA:
	cq = bc&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	cr = cq
	cs = cp
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(r))) = cr & -8193
	goto bD
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aJ = base.B2i32(cw == 0)
	P = cw
	goto ah
ai:
	if aJ != 0 {
		bf = aJ
		goto p
	}
	cx = P & 3
	if cx != 0 {
		bf = cx
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	cz = base.B2i32(cy&31 == 5)
	if cy&31 == 5 {
		bi = cz
		Q = P
		goto ao
	}
	bf = cz
p:
	bg = bf
	goto aj
ak:
	m.StepsLeft = b - 1
	gq = Fn2845(m, P, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		i = bg
		j = g
		k = O
		l = P
		n = c
		o = h
		p = 8
		goto a
	}
	bh = gq
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bh
	goto an
ap:
	cA = 1
	m.StepsLeft = b - 1
	gu = Fn4103(m, O, Q, c, cA)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == cA {
		i = bi
		j = g
		k = O
		l = Q
		n = c
		o = h
		p = 9
		goto a
	}
	R = gu
	goto aq
ar:
	cB = 0
	cC = base.B2i32(cB <= R)
	if cC == cB {
		goto bE
	}
	cD = base.B2i32(1073741823 < uint32(R))
	if cD == 0 {
		goto bF
	}
	bj = cD
	goto as
bE:
	w = cC
	x = g
	t = 2
	y = Q
	z = c
	A = h
	goto b
bF:
	cE = 1
	cF = R << (uint(cE) % 32)
	w = cF
	x = g
	t = cF | cE
	y = Q
	z = c
	A = h
	goto b
at:
	bk = 0
	gy = m.G1
	if gy == 2 {
		goto bG
	}
	ad = R
	cG = bk
	cH = bk
bH:
	gG = m.G1
	if gG == 2 {
		goto bI
	}
	bm = bk
bJ:
	gN = m.G1
	if gN == 0 {
		goto bK
	}
	aK = cG
	bn = cH
bL:
	gQ = m.G1
	cI = 0
	if base.B2i32(gQ == cI)|base.B2i32(bm == cI) != 0 {
		goto bM
	}
	s = aK
bN:
	gT = m.G1
	if gT == 0 {
		goto bO
	}
bP:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(bm == 1) != 0 {
		goto bQ
	}
bR:
	gX = m.G1
	if gX == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g8 = m.G1
	if g8 == 1 {
		i = bj
		j = g
		k = R
		l = Q
		n = c
		o = h
		p = 10
		goto a
	}
	cS = cR
	goto au
bG:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 12
	gC = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(bl)))
	gE = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ad = gD
	cG = gF
	cH = gE
	goto bH
r:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = cQ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ad
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bn
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 12
	cR = 0
	goto q
bI:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	bm = gM
	goto bJ
bK:
	gO = *(*int32)(unsafe.Add(a, _consts[3]))
	gP = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = gP
	bn = gO
	goto bL
bM:
	m.StepsLeft = b - 1
	gR = Fn1440(m, aK, bn, 10, 20)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		cP = aK
		cQ = 0
		goto r
	}
	s = gR
	goto bN
bO:
	gU = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = gU&-253953 | 57344
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn4765(m, s)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gW = m.G1
	if gW == cJ {
		cP = s
		cQ = cJ
		goto r
	}
	goto bR
bS:
	cK = ad >> 31
	cL = cK ^ ad - cK
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if bo&16384 != 0 {
		goto bT
	}
	gY = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = cL
	cN = bo
	cO = 1
bU:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = cO
	if ad < 0 {
		goto bV
	}
bW:
	cR = s
	goto q
bT:
	cM = bo&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	cN = cM
	cO = cL
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(s))) = cN & -8193
	goto bW
av:
	m.G0 = C + 16
	m.StepsLeft = b
	return t
ax:
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	br = hb
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1016(m, br, 16778219, C)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		i = br
		j = cU
		k = cV
		l = cW
		n = bq
		o = cX
		p = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var aw, ax, q, bv, bw, bx, by, bz, bA, bB, e, bC, ay, az, ai, o int32
	var bD, aA, bE, bF, f, bG, bH, aB, aC, P, Q, bI, aD, bJ, bK, aE int32
	var bL, aF, R, bM, aj, aG, bN, bO, S, bP, r, T, bQ, ak, bR, bS int32
	var bT, aH, aI, bU, aJ, bV, bW, aK, bX, bY, bZ, U, V, W, w, b0 int32
	var b1, b2, d, b3, b4, aL, aM, B, x, b5, aN, b6, b7, b8, C, b9 int32
	var al, ca, cb, cc, cd, ce, aO, cf, cg, p, X, ch, ci, cj, ck, cl int32
	var cm, cn, D, co, am, cp, an, aP, aQ, aR, cq, cr, aS, cs, ct, cu int32
	var aT, cv, cw, cx, cy, cz, cA, cB, Y, cC, cD, cE, cF, cG, cH, aU int32
	var cI, cJ, cK, cL, cM, aV, cN, aW, cO, aX, aY, aZ, a0, a1, cP, a2 int32
	var cQ, cR, s, E, t, cS, ao, a3, Z, a4, cT, a5, a6, ap, a7, aq int32
	var cU, u, a8, cV, a9, ba, cW, bb, bc, cX, ar, bd, cY, aa, cZ, g int32
	var ab, ac, ad, c0, ae, c1, c2, c3, c4, af, ag, y, c5, c6, c7, F int32
	var c8, G, c9, da, db, be, as, at, dc, ah, dd, de, df, bf, H, I int32
	var J, z, K, dg, au, bg, bh, bi, bj, dh, di, dj, av, dk, dl, dm int32
	var h, i, j, k, l, n, dn, do, dp, dq, dr, ds, A, dt, du, dv int32
	_ = cu
	L = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	N = l0
	O = l1
	c = l2
	aw = L
	ax = L
	q = L
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	e = L
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	ai = aw
	o = ax
o:
	bD = m.G1
	aA = 0
	if base.B2i32(bD == aA)|base.B2i32(e == aA) != 0 {
		goto p
	}
	f = O
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	P = N
	Q = ai
s:
	bI = m.G1
	if Q != 0 {
		goto t
	}
	aD = 1
u:
	if aD != 0 {
		goto v
	}
	R = P
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
	r = R
	T = Q
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	ak = T
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	U = r
	V = f
	W = ak
	w = q
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	d = W
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	B = U
	x = V
G:
	b5 = m.G1
	if B != 0 {
		goto H
	}
	aN = 1
I:
	if aN != 0 {
		goto J
	}
	aV = B
K:
	cN = m.G1
	if cN == 0 {
		goto L
	}
	aY = aV
	aZ = x
M:
	a0 = aY
	a1 = aZ
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	g = a0
	ab = a1
	ac = d
	ad = w
f:
	c0 = m.G1
	if c0 != 0 {
		goto P
	}
	ae = base.B2i32(uint32(ab) < 4194304)
Q:
	c1 = m.G1
	if c1 == 0 {
		goto R
	}
	af = ae
	ag = ac
	y = ad
S:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	F = ag
U:
	c8 = m.G1
	if c8 != 0 {
		goto V
	}
	G = o + 12
W:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	db = m.G1
	if db == 0 {
		H = g
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	as = F
	at = y
Z:
	dc = m.G1
	if dc != 0 {
		goto aa
	}
	ah = o + 12
ab:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
	bf = as
ad:
	H = g
	I = ah
	J = c
	z = bf
	K = at
b:
	dg = m.G1
	if dg == 0 {
		goto ae
	}
	au = H
	bg = I
	bh = J
	bi = z
	bj = K
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	av = au
ah:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	dm = m.G1
	if dm == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	aw = br
	ax = bt
	q = bs
	goto k
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = n
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 24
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
	e = bB
	goto m
n:
	ay = m.G0
	az = ay - 16
	m.G0 = az
	ai = ay
	o = az
	goto o
p:
	m.StepsLeft = b - 1
	bE = Fn4259(m, N, O, 8192)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		h = N
		i = O
		j = c
		k = ai
		l = q
		n = 0
		goto a
	}
	f = bE
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 127
	aC = int32(uint32(bH)>>22) & aB
	P = aC
	Q = base.B2i32(aC != aB)
	goto s
t:
	aD = bI
	goto u
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto al
	}
	aF = P
am:
	R = aF
	goto w
al:
	m.StepsLeft = b - 1
	bK = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bL = m.G1
	if bL == aE {
		h = P
		i = f
		j = c
		k = Q
		l = q
		n = aE
		goto a
	}
	aF = bK
	goto am
x:
	aj = 0
	if R < aj {
		S = aj
		goto g
	}
	aG = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	if bN <= aG {
		S = aj
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aG*12)+uint32(_consts[29])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	r = S
	T = bP & 1
	goto y
z:
	if T != 0 {
		au = r
		bg = f
		bh = c
		bi = T
		bj = q
		goto af
	}
	ak = base.B2i32(uint32(f) < 4194304)
	goto A
B:
	if ak == 0 {
		goto an
	}
ao:
	aH = f & 1048576
	if aH != 0 {
		g = r
		ab = f
		ac = aH
		ad = q
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = base.B2i32(aI&3145728 != 1048576)
	if aI&3145728 != 1048576 {
		g = r
		ab = f
		ac = bU
		ad = q
		goto f
	}
h:
	aJ = c + 12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bV&32 != 0 {
		goto ap
	}
	aK = aJ
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bY = *(*int32)(unsafe.Add(a, _consts[56]))
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	U = bZ
	V = aK
	W = bX
	w = bY
	goto C
an:
	bS = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == bS {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bT == 1 {
		goto h
	}
	goto ao
ap:
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bW
	goto aq
D:
	m.StepsLeft = b - 1
	b1 = Fn3998(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		h = U
		i = V
		j = c
		k = W
		l = w
		n = 2
		goto a
	}
	d = b1
	goto E
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = 127
	aM = int32(uint32(b4)>>22) & aL
	B = base.B2i32(aM != aL)
	x = aM
	goto G
H:
	aN = b5
	goto I
J:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 3) != 0 {
		goto ar
	}
	C = B
as:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 4) != 0 {
		goto at
	}
au:
	cM = m.G1
	if cM == 0 {
		a0 = C
		a1 = x
		goto N
	}
	aV = C
	goto K
ar:
	m.StepsLeft = b - 1
	b7 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = B
		i = x
		j = c
		k = d
		l = w
		n = 3
		goto a
	}
	C = b7
	goto as
at:
	al = 0
	ca = m.G1
	if ca == 2 {
		goto av
	}
	p = d
	X = C
aw:
	ch = m.G1
	if ch == 2 {
		goto ax
	}
	D = al
ay:
	co = m.G1
	if co != 0 {
		goto az
	}
	am = base.B2i32(p == 0)
aA:
	cp = m.G1
	if cp == 0 {
		goto aB
	}
	aQ = am
	aR = al
aC:
	cq = m.G1
	if cq == 0 {
		goto aD
	}
aE:
	cr = m.G1
	aS = 0
	if base.B2i32(cr == aS)|base.B2i32(D == aS) != 0 {
		goto aF
	}
e:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(D == 1) != 0 {
		goto aG
	}
aH:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(D == 2) != 0 {
		goto aI
	}
aJ:
	cy = m.G1
	if cy == 0 {
		goto i
	}
c:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(D == 3) != 0 {
		goto aK
	}
aL:
	cB = m.G1
	if cB == 0 {
		goto aM
	}
i:
	cL = m.G1
	if cL == 1 {
		h = C
		i = x
		j = c
		k = d
		l = w
		n = 4
		goto a
	}
	goto au
av:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	p = cf
	X = cg
	goto aw
d:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = Y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	goto i
ax:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	D = cn
	goto ay
az:
	am = al
	goto aA
aB:
	if am != 0 {
		goto c
	}
	if p&3 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = an & 31
	if aP == 27 {
		goto c
	}
	if an&2048 != 0 {
		goto c
	}
	aQ = an
	aR = base.B2i32(aP != 5)
	goto aC
aD:
	if aR != 0 {
		goto e
	}
	if aQ&49152 == 0 {
		goto e
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4019(m, p)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		Y = 0
		goto d
	}
	goto e
aG:
	m.StepsLeft = b - 1
	cu = Fn620(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cv = m.G1
	if cv == aT {
		Y = aT
		goto d
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn625(m, p, X)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		Y = 2
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1119(m, p)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		Y = 3
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aW = x << 22
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cO&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto M
O:
	a2 = d + 12
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cQ&32 != 0 {
		goto aN
	}
	s = a2
aO:
	E = *(*int32)(unsafe.Add(a, uint32(d+8)))
	t = s + E
	cS = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cS
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	ao = E & 3
	if ao != 0 {
		goto aP
	}
	a7 = ao
	aq = s
aQ:
	cU = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cU
		I = a7
		J = aq
		z = d
		K = t
		goto b
	}
	u = aq
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-97)&255) <= 25 {
		goto aS
	}
aT:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-97)&255) <= 25 {
		goto aU
	}
aV:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-97)&255) <= 25 {
		goto aW
	}
aX:
	ar = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if uint32((bd-97)&255) <= 25 {
		goto aY
	}
aZ:
	aa = u + 4
	cZ = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aR
	}
	H = cZ
	I = ar
	J = aa
	z = d
	K = t
	goto b
aN:
	cR = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cR
	goto aO
aP:
	a3 = ao
	Z = s
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-97)&255) <= 25 {
		goto a1
	}
a2:
	a5 = 1
	a6 = Z + a5
	ap = a3 - a5
	if ap != 0 {
		a3 = ap
		Z = a6
		goto a0
	}
	a7 = ap
	aq = a6
	goto aQ
a1:
	cT = a4 - 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cT)
	goto a2
aS:
	cV = a8 - 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cV)
	goto aT
aU:
	cW = ba - 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cW)
	goto aV
aW:
	cX = bc - 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cX)
	goto aX
aY:
	cY = bd - 32
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cY)
	goto aZ
P:
	ae = ab
	goto Q
R:
	if ae != 0 {
		be = ae
		as = ac
		at = ad
		goto Z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	c3 = *(*int32)(unsafe.Add(a, _consts[56]))
	c4 = *(*int32)(unsafe.Add(a, _consts[10]))
	af = c4
	ag = c2
	y = c3
	goto S
T:
	m.StepsLeft = b - 1
	c6 = Fn3998(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		h = g
		i = af
		j = c
		k = ag
		l = y
		n = 5
		goto a
	}
	F = c6
	goto U
V:
	G = af
	goto W
X:
	m.StepsLeft = b - 1
	Fn4260(m, c, F, G, g)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		h = g
		i = G
		j = c
		k = F
		l = y
		n = 6
		goto a
	}
	goto Y
aa:
	ah = be
	goto ab
ac:
	m.StepsLeft = b - 1
	de = Fn4261(m, c, ah, g)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		h = g
		i = ah
		j = c
		k = as
		l = at
		n = 7
		goto a
	}
	bf = de
	goto ad
ae:
	m.G0 = o + 16
	m.StepsLeft = b
	return z
ag:
	di = *(*int32)(unsafe.Add(a, uint32(au+4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	dj = *(*int32)(unsafe.Add(a, _consts[55]))
	av = dj
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1016(m, av, 16802348, o)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		h = av
		i = bg
		j = bh
		k = bi
		l = bj
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var aw, ax, q, bv, bw, bx, by, bz, bA, bB, e, bC, ay, az, ai, o int32
	var bD, aA, bE, bF, f, bG, bH, aB, aC, P, Q, bI, aD, bJ, bK, aE int32
	var bL, aF, R, bM, aj, aG, bN, bO, S, bP, r, T, bQ, ak, bR, bS int32
	var bT, aH, aI, bU, aJ, bV, bW, aK, bX, bY, bZ, U, V, W, w, b0 int32
	var b1, b2, d, b3, b4, aL, aM, B, x, b5, aN, b6, b7, b8, C, b9 int32
	var al, ca, cb, cc, cd, ce, aO, cf, cg, p, X, ch, ci, cj, ck, cl int32
	var cm, cn, D, co, am, cp, an, aP, aQ, aR, cq, cr, aS, cs, ct, cu int32
	var aT, cv, cw, cx, cy, cz, cA, cB, Y, cC, cD, cE, cF, cG, cH, aU int32
	var cI, cJ, cK, cL, cM, aV, cN, aW, cO, aX, aY, aZ, a0, a1, cP, a2 int32
	var cQ, cR, s, E, t, cS, ao, a3, Z, a4, cT, a5, a6, ap, a7, aq int32
	var cU, u, a8, cV, a9, ba, cW, bb, bc, cX, ar, bd, cY, aa, cZ, g int32
	var ab, ac, ad, c0, ae, c1, c2, c3, c4, af, ag, y, c5, c6, c7, F int32
	var c8, G, c9, da, db, be, as, at, dc, ah, dd, de, df, bf, H, I int32
	var J, z, K, dg, au, bg, bh, bi, bj, dh, di, dj, av, dk, dl, dm int32
	var h, i, j, k, l, n, dn, do, dp, dq, dr, ds, A, dt, du, dv int32
	_ = cu
	L = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	N = l0
	O = l1
	c = l2
	aw = L
	ax = L
	q = L
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	e = L
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	ai = aw
	o = ax
o:
	bD = m.G1
	aA = 0
	if base.B2i32(bD == aA)|base.B2i32(e == aA) != 0 {
		goto p
	}
	f = O
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	P = N
	Q = ai
s:
	bI = m.G1
	if Q != 0 {
		goto t
	}
	aD = 1
u:
	if aD != 0 {
		goto v
	}
	R = P
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
	r = R
	T = Q
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	ak = T
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	U = r
	V = f
	W = ak
	w = q
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	d = W
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	B = U
	x = V
G:
	b5 = m.G1
	if B != 0 {
		goto H
	}
	aN = 1
I:
	if aN != 0 {
		goto J
	}
	aV = B
K:
	cN = m.G1
	if cN == 0 {
		goto L
	}
	aY = aV
	aZ = x
M:
	a0 = aY
	a1 = aZ
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	g = a0
	ab = a1
	ac = d
	ad = w
f:
	c0 = m.G1
	if c0 != 0 {
		goto P
	}
	ae = base.B2i32(uint32(ab) < 4194304)
Q:
	c1 = m.G1
	if c1 == 0 {
		goto R
	}
	af = ae
	ag = ac
	y = ad
S:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	F = ag
U:
	c8 = m.G1
	if c8 != 0 {
		goto V
	}
	G = o + 12
W:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	db = m.G1
	if db == 0 {
		H = g
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	as = F
	at = y
Z:
	dc = m.G1
	if dc != 0 {
		goto aa
	}
	ah = o + 12
ab:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
	bf = as
ad:
	H = g
	I = ah
	J = c
	z = bf
	K = at
b:
	dg = m.G1
	if dg == 0 {
		goto ae
	}
	au = H
	bg = I
	bh = J
	bi = z
	bj = K
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	av = au
ah:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	dm = m.G1
	if dm == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	aw = br
	ax = bt
	q = bs
	goto k
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = n
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 24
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
	e = bB
	goto m
n:
	ay = m.G0
	az = ay - 16
	m.G0 = az
	ai = ay
	o = az
	goto o
p:
	m.StepsLeft = b - 1
	bE = Fn4259(m, N, O, 16384)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		h = N
		i = O
		j = c
		k = ai
		l = q
		n = 0
		goto a
	}
	f = bE
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = 127
	aC = int32(uint32(bH)>>22) & aB
	P = aC
	Q = base.B2i32(aC != aB)
	goto s
t:
	aD = bI
	goto u
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto al
	}
	aF = P
am:
	R = aF
	goto w
al:
	m.StepsLeft = b - 1
	bK = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bL = m.G1
	if bL == aE {
		h = P
		i = f
		j = c
		k = Q
		l = q
		n = aE
		goto a
	}
	aF = bK
	goto am
x:
	aj = 0
	if R < aj {
		S = aj
		goto g
	}
	aG = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	if bN <= aG {
		S = aj
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aG*12)+uint32(_consts[29])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	r = S
	T = bP & 1
	goto y
z:
	if T != 0 {
		au = r
		bg = f
		bh = c
		bi = T
		bj = q
		goto af
	}
	ak = base.B2i32(uint32(f) < 4194304)
	goto A
B:
	if ak == 0 {
		goto an
	}
ao:
	aH = f & 1048576
	if aH != 0 {
		g = r
		ab = f
		ac = aH
		ad = q
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = base.B2i32(aI&3145728 != 1048576)
	if aI&3145728 != 1048576 {
		g = r
		ab = f
		ac = bU
		ad = q
		goto f
	}
h:
	aJ = c + 12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bV&32 != 0 {
		goto ap
	}
	aK = aJ
aq:
	bX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bY = *(*int32)(unsafe.Add(a, _consts[56]))
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	U = bZ
	V = aK
	W = bX
	w = bY
	goto C
an:
	bS = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == bS {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bT == 1 {
		goto h
	}
	goto ao
ap:
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bW
	goto aq
D:
	m.StepsLeft = b - 1
	b1 = Fn3998(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		h = U
		i = V
		j = c
		k = W
		l = w
		n = 2
		goto a
	}
	d = b1
	goto E
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = 127
	aM = int32(uint32(b4)>>22) & aL
	B = base.B2i32(aM != aL)
	x = aM
	goto G
H:
	aN = b5
	goto I
J:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 3) != 0 {
		goto ar
	}
	C = B
as:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 4) != 0 {
		goto at
	}
au:
	cM = m.G1
	if cM == 0 {
		a0 = C
		a1 = x
		goto N
	}
	aV = C
	goto K
ar:
	m.StepsLeft = b - 1
	b7 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = B
		i = x
		j = c
		k = d
		l = w
		n = 3
		goto a
	}
	C = b7
	goto as
at:
	al = 0
	ca = m.G1
	if ca == 2 {
		goto av
	}
	p = d
	X = C
aw:
	ch = m.G1
	if ch == 2 {
		goto ax
	}
	D = al
ay:
	co = m.G1
	if co != 0 {
		goto az
	}
	am = base.B2i32(p == 0)
aA:
	cp = m.G1
	if cp == 0 {
		goto aB
	}
	aQ = am
	aR = al
aC:
	cq = m.G1
	if cq == 0 {
		goto aD
	}
aE:
	cr = m.G1
	aS = 0
	if base.B2i32(cr == aS)|base.B2i32(D == aS) != 0 {
		goto aF
	}
e:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(D == 1) != 0 {
		goto aG
	}
aH:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(D == 2) != 0 {
		goto aI
	}
aJ:
	cy = m.G1
	if cy == 0 {
		goto i
	}
c:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(D == 3) != 0 {
		goto aK
	}
aL:
	cB = m.G1
	if cB == 0 {
		goto aM
	}
i:
	cL = m.G1
	if cL == 1 {
		h = C
		i = x
		j = c
		k = d
		l = w
		n = 4
		goto a
	}
	goto au
av:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	p = cf
	X = cg
	goto aw
d:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = Y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	goto i
ax:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	D = cn
	goto ay
az:
	am = al
	goto aA
aB:
	if am != 0 {
		goto c
	}
	if p&3 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = an & 31
	if aP == 27 {
		goto c
	}
	if an&2048 != 0 {
		goto c
	}
	aQ = an
	aR = base.B2i32(aP != 5)
	goto aC
aD:
	if aR != 0 {
		goto e
	}
	if aQ&49152 == 0 {
		goto e
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4019(m, p)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		Y = 0
		goto d
	}
	goto e
aG:
	m.StepsLeft = b - 1
	cu = Fn620(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cv = m.G1
	if cv == aT {
		Y = aT
		goto d
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn625(m, p, X)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		Y = 2
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1119(m, p)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		Y = 3
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aW = x << 22
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cO&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto M
O:
	a2 = d + 12
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cQ&32 != 0 {
		goto aN
	}
	s = a2
aO:
	E = *(*int32)(unsafe.Add(a, uint32(d+8)))
	t = s + E
	cS = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cS
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	ao = E & 3
	if ao != 0 {
		goto aP
	}
	a7 = ao
	aq = s
aQ:
	cU = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cU
		I = a7
		J = aq
		z = d
		K = t
		goto b
	}
	u = aq
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-65)&255) <= 25 {
		goto aS
	}
aT:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-65)&255) <= 25 {
		goto aU
	}
aV:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-65)&255) <= 25 {
		goto aW
	}
aX:
	ar = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if uint32((bd-65)&255) <= 25 {
		goto aY
	}
aZ:
	aa = u + 4
	cZ = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aR
	}
	H = cZ
	I = ar
	J = aa
	z = d
	K = t
	goto b
aN:
	cR = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cR
	goto aO
aP:
	a3 = ao
	Z = s
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-65)&255) <= 25 {
		goto a1
	}
a2:
	a5 = 1
	a6 = Z + a5
	ap = a3 - a5
	if ap != 0 {
		a3 = ap
		Z = a6
		goto a0
	}
	a7 = ap
	aq = a6
	goto aQ
a1:
	cT = a4 | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cT)
	goto a2
aS:
	cV = a8 | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cV)
	goto aT
aU:
	cW = ba | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cW)
	goto aV
aW:
	cX = bc | 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cX)
	goto aX
aY:
	cY = bd | 32
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cY)
	goto aZ
P:
	ae = ab
	goto Q
R:
	if ae != 0 {
		be = ae
		as = ac
		at = ad
		goto Z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	c3 = *(*int32)(unsafe.Add(a, _consts[56]))
	c4 = *(*int32)(unsafe.Add(a, _consts[10]))
	af = c4
	ag = c2
	y = c3
	goto S
T:
	m.StepsLeft = b - 1
	c6 = Fn3998(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		h = g
		i = af
		j = c
		k = ag
		l = y
		n = 5
		goto a
	}
	F = c6
	goto U
V:
	G = af
	goto W
X:
	m.StepsLeft = b - 1
	Fn4260(m, c, F, G, g)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		h = g
		i = G
		j = c
		k = F
		l = y
		n = 6
		goto a
	}
	goto Y
aa:
	ah = be
	goto ab
ac:
	m.StepsLeft = b - 1
	de = Fn4261(m, c, ah, g)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		h = g
		i = ah
		j = c
		k = as
		l = at
		n = 7
		goto a
	}
	bf = de
	goto ad
ae:
	m.G0 = o + 16
	m.StepsLeft = b
	return z
ag:
	di = *(*int32)(unsafe.Add(a, uint32(au+4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = di
	dj = *(*int32)(unsafe.Add(a, _consts[55]))
	av = dj
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1016(m, av, 16802348, o)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		h = av
		i = bg
		j = bh
		k = bi
		l = bj
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bv, bw, bx, by, bz, z, bA, bB, bC, bD, bE, bF, c, k, aH int32
	var J, aI, l, bG, bH, bI, bJ, bK, bL, bM, d, bN, bO, aJ, R, p int32
	var bP, aK, bQ, aL, ak, bR, aM, bS, bT, K, bU, bV, aN, aO, aP, S int32
	var bW, bX, aQ, bY, L, bZ, aR, aS, n, q, b0, b1, aT, aU, aV, al int32
	var b2, am, b3, b4, b5, b6, b7, T, b8, b9, ca, cb, U, an, ao, ap int32
	var cc, cd, ce, cf, cg, ch, ci, cj, aW, aX, aY, ck, cl, aZ, cm, cn int32
	var co, cp, cq, cr, cs, V, ct, cu, cv, a0, cw, W, cx, cy, N, cz int32
	var w, cA, cB, cC, cD, a1, cE, cF, aq, cG, a2, cH, ar, cI, cJ, a3 int32
	var X, cK, a4, a5, as, cL, cM, Y, cN, a6, cO, cP, A, Z, cQ, cR int32
	var cS, O, cT, cU, cV, B, t, C, cW, a7, cX, cY, P, cZ, a8, a9 int32
	var D, r, at, c0, c1, c2, s, c3, c4, c5, ba, c6, c7, bb, aa, x int32
	var c8, c9, da, y, db, dc, dd, ab, de, df, dg, au, dh, o, av, ac int32
	var ad, E, di, dj, ae, dk, dl, dm, u, dn, do, dp, af, Q, dq, bc int32
	var dr, ds, v, dt, du, dv, dw, dx, dy, bd, dz, dA, aw, ag, dB, dC int32
	var dD, dE, dF, dG, dH, ax, dI, be, dJ, dK, ay, dL, dM, bf, dN, bg int32
	var bh, dO, dP, dQ, dR, dS, dT, bi, dU, dV, dW, dX, dY, dZ, d0, ah int32
	var F, d1, bj, d2, d3, G, d4, d5, d6, d7, d8, d9, bk, ea, eb, az int32
	var ai, ec, ed, ee, ef, eg, eh, ei, aA, ej, bl, ek, el, aB, em, en int32
	var bm, eo, bn, bo, ep, eq, er, es, et, eu, bp, ev, ew, ex, ey, ez int32
	var eA, eB, eC, bq, aC, br, bs, bt, bu, eD, aD, aj, aE, aF, aG, eE int32
	var eF, eG, e, f, g, h, i, j, eH, eI, eJ, eK, eL, eM, H, eN int32
	var eO, eP int32
	_, _ = dM, en
	I = 0
	bv = m.G1
	if bv == 2 {
		goto o
	}
	c = l0
	k = l1
	aH = I
	J = I
	aI = I
	l = I
p:
	bG = m.G1
	if bG == 2 {
		goto q
	}
	d = I
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	R = aH
	p = aI
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	ak = R
v:
	bR = m.G1
	aM = 0
	if base.B2i32(bR == aM)|base.B2i32(d == aM) != 0 {
		goto w
	}
	K = ak
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	S = K
d:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	L = S
A:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
	aS = J
C:
	n = L
	q = aS
e:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	al = k
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	W = al
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	A = W
	Z = n
I:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	O = Z
K:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	cV = m.G1
	if cV == 0 {
		D = A
		r = O
		at = q
		goto N
	}
	B = A
	t = O
	C = q
b:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	P = B
P:
	cZ = m.G1
	if cZ == 0 {
		goto Q
	}
	a9 = C
R:
	D = P
	r = t
	at = a9
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	s = at
T:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 7) != 0 {
		goto U
	}
V:
	c5 = m.G1
	if c5 == 0 {
		goto W
	}
	aa = D
	x = l
X:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 8) != 0 {
		goto Y
	}
	y = aa
Z:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	dd = m.G1
	if dd == 0 {
		goto ac
	}
	ab = c
ad:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 10) != 0 {
		goto ae
	}
	au = ab
af:
	dh = m.G1
	if dh == 0 {
		aC = au
		br = y
		bs = r
		bt = s
		bu = x
		goto ag
	}
	o = au
	av = y
	ac = r
	ad = s
	E = x
f:
	di = m.G1
	if di == 0 {
		goto ah
	}
	ae = av
ai:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 11) != 0 {
		goto aj
	}
	u = ac
ak:
	dn = m.G1
	if dn == 0 {
		goto al
	}
	af = ae
	Q = ad
am:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 12) != 0 {
		goto an
	}
	v = af
ao:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 13) != 0 {
		goto ap
	}
aq:
	dY = m.G1
	if dY == 0 {
		goto ar
	}
	ah = Q
	F = E
as:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 14) != 0 {
		goto at
	}
	G = ah
au:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 15) != 0 {
		goto av
	}
aw:
	ez = m.G1
	if ez == 0 {
		goto ax
	}
ay:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 16) != 0 {
		goto az
	}
	bq = o
aA:
	aC = bq
	br = v
	bs = u
	bt = G
	bu = F
ag:
	eD = m.G1
	if eD == 0 {
		goto aB
	}
	aD = aC
	aj = br
	aE = bs
	aF = bt
	aG = bu
g:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 17) != 0 {
		goto aC
	}
aD:
	eG = m.G1
	if eG == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bA
	k = bF
	aH = bB
	J = bC
	aI = bD
	l = bE
	goto p
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = j
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = i
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 24
	m.StepsLeft = b
	return 0
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	d = bM
	goto r
s:
	bO = m.G0
	aJ = bO - 32
	m.G0 = aJ
	R = base.B2i32(k == 0)
	p = aJ
	goto t
u:
	if R != 0 {
		S = R
		goto d
	}
	aK = k & 3
	if aK != 0 {
		S = aK
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = base.B2i32(2 <= uint32(bQ&31-5))
	if aL != 0 {
		ak = aL
		goto v
	}
	n = k
	q = J
	goto e
w:
	m.StepsLeft = b - 1
	bS = Fn2847(m, k, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		e = c
		f = k
		g = ak
		h = J
		i = l
		j = 0
		goto a
	}
	K = bS
	goto x
y:
	bV = base.B2i32(K != 2)
	if K != 2 {
		n = K
		q = bV
		goto e
	}
	aN = 2
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = base.B2i32(aO&31 == 6)
	if aO&31 == 6 {
		B = k
		t = aN
		C = aP
		goto b
	}
	aD = c
	aj = k
	aE = aN
	aF = aP
	aG = l
	goto g
z:
	m.StepsLeft = b - 1
	bX = Fn2847(m, k, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bY = m.G1
	if bY == aQ {
		e = c
		f = k
		g = S
		h = J
		i = l
		j = aQ
		goto a
	}
	L = bX
	goto A
B:
	aR = base.B2i32(L == 2)
	if L == 2 {
		aD = c
		aj = k
		aE = L
		aF = aR
		aG = l
		goto g
	}
	aS = aR
	goto C
D:
	b1 = base.B2i32(n == 0)
	if n == 0 {
		B = b1
		t = n
		C = q
		goto b
	}
	aT = n & 3
	if aT != 0 {
		B = aT
		t = n
		C = q
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = base.B2i32(aU&31 != 6)
	if aU&31 != 6 {
		B = aV
		t = n
		C = q
		goto b
	}
	al = aV
	goto E
F:
	am = 0
	b3 = m.G1
	if b3 == 2 {
		goto aF
	}
	U = n
	an = c
	ao = am
	ap = am
aG:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto aH
	}
	aW = am
aI:
	if base.B2i32(cc == 0)|base.B2i32(aW == 0) != 0 {
		goto aJ
	}
	aZ = U
aK:
	cm = m.G1
	if cm == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cw = m.G1
	if cw == 1 {
		e = c
		f = al
		g = n
		h = q
		i = l
		j = 2
		goto a
	}
	W = a0
	goto G
aF:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = b8
	an = b9
	ao = ca
	ap = cb
	goto aG
aM:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aY
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ap
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	a0 = 0
	goto h
aH:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aW = cj
	goto aI
aJ:
	aX = 1
	aY = 0
	m.StepsLeft = b - 1
	ck = Fn3394(m, U, an, ao, ap, aX, aY)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == aX {
		goto aM
	}
	aZ = ck
	goto aK
aL:
	a0 = aZ
	goto h
H:
	cy = base.B2i32(W < 0)
	if W < 0 {
		o = c
		av = cy
		ac = n
		ad = q
		E = l
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	cz = *(*int32)(unsafe.Add(a, uint32(N+8)))
	w = cz
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if cA != 0 {
		goto aO
	}
aP:
	cC = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD&2147418113 == 1717960705 {
		goto aQ
	}
	a1 = w + 28
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	cF = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if uint32(a1) < uint32(cE+cF<<2) {
		w = a1
		goto aN
	}
i:
	a4 = N + 52
aR:
	a5 = 2
	as = *(*int32)(unsafe.Add(a, uint32(a4)))
	if as == 0 {
		Y = a5
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(as)))
	if cL&61440 != 8192 {
		Y = a5
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(as+12)))
	Y = cM
j:
	cN = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	A = a6
	Z = cP - a6
	goto I
c:
	cK = *(*int32)(unsafe.Add(a, uint32(N+48)))
	if cK == X {
		goto i
	}
	a4 = X - 8
	goto aR
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	if a3 == 0 {
		goto i
	}
	X = a3
	goto c
aS:
	aq = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cG&2 != 0 {
		X = aq
		goto c
	}
	a2 = aq
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a2-4)))
	ar = cH & -4
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cI&2 == 0 {
		a2 = ar
		goto aT
	}
	X = ar
	goto c
aO:
	cB = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cB != 0 {
		goto aS
	}
	goto aP
J:
	m.StepsLeft = b - 1
	cR = Fn4066(m, c, A, Z)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		e = c
		f = A
		g = Z
		h = q
		i = l
		j = 3
		goto a
	}
	O = cR
	goto K
L:
	m.StepsLeft = b - 1
	Fn4052(m, O, c)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		e = c
		f = A
		g = O
		h = q
		i = l
		j = 4
		goto a
	}
	goto M
O:
	a7 = 0
	m.StepsLeft = b - 1
	cX = Fn4103(m, c, t, a7, a7)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		e = c
		f = B
		g = t
		h = C
		i = l
		j = 5
		goto a
	}
	P = cX
	goto P
Q:
	a8 = base.B2i32(P < 0)
	if P < 0 {
		o = c
		av = P
		ac = t
		ad = a8
		E = l
		goto f
	}
	a9 = a8
	goto R
S:
	m.StepsLeft = b - 1
	c1 = Fn4066(m, c, 0, D)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		e = c
		f = D
		g = r
		h = at
		i = l
		j = 6
		goto a
	}
	s = c1
	goto T
U:
	m.StepsLeft = b - 1
	Fn4052(m, s, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		e = c
		f = D
		g = r
		h = s
		i = l
		j = 7
		goto a
	}
	goto V
W:
	ba = 8
	c6 = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	c7 = *(*int32)(unsafe.Add(a, uint32(r+ba)))
	bb = c7 + D
	aa = bb
	x = c6 - bb
	goto X
Y:
	m.StepsLeft = b - 1
	c9 = Fn4066(m, c, aa, x)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		e = c
		f = aa
		g = r
		h = s
		i = x
		j = 8
		goto a
	}
	y = c9
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4052(m, y, c)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		e = c
		f = y
		g = r
		h = s
		i = x
		j = 9
		goto a
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = s
	ab = p + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	df = Fn171(m, 3, ab)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		e = ab
		f = y
		g = r
		h = s
		i = x
		j = 10
		goto a
	}
	au = df
	goto af
ah:
	dj = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = dj
	goto ai
aj:
	m.StepsLeft = b - 1
	dl = Fn4012(m, ae, o)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		e = o
		f = ae
		g = ac
		h = ad
		i = E
		j = 11
		goto a
	}
	u = dl
	goto ak
al:
	do = *(*int32)(unsafe.Add(a, _consts[56]))
	dp = *(*int32)(unsafe.Add(a, _consts[10]))
	af = dp
	Q = do
	goto am
an:
	bc = 0
	m.StepsLeft = b - 1
	dr = Fn3998(m, af, bc, bc, Q)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		e = o
		f = af
		g = u
		h = Q
		i = E
		j = 12
		goto a
	}
	v = dr
	goto ao
ap:
	du = m.G1
	if du == 2 {
		goto aU
	}
	aw = v
	ag = o
aV:
	dB = m.G1
	if dB == 2 {
		goto aW
	}
	ax = 0
aX:
	dI = m.G1
	be = 0
	if base.B2i32(dI == be)|base.B2i32(ax == be) != 0 {
		goto aY
	}
	ay = ag
aZ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ax == 1) != 0 {
		goto a0
	}
k:
	dX = m.G1
	if dX == 1 {
		e = o
		f = v
		g = u
		h = Q
		i = E
		j = 13
		goto a
	}
	goto aq
aU:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bd)))
	dA = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aw = dz
	ag = dA
	goto aV
l:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bh
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aw
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bg
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	goto k
aW:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ax = dH
	goto aX
aY:
	m.StepsLeft = b - 1
	dJ = Fn604(m, ag)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bg = ag
		bh = 0
		goto l
	}
	ay = dJ
	goto aZ
a0:
	m.StepsLeft = b - 1
	dM = Fn626(m, aw, ay)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dN = m.G1
	if dN == bf {
		bg = ay
		bh = bf
		goto l
	}
	goto k
ar:
	dZ = *(*int32)(unsafe.Add(a, _consts[56]))
	d0 = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = d0
	F = dZ
	goto as
at:
	bj = 0
	m.StepsLeft = b - 1
	d2 = Fn3998(m, ah, bj, bj, F)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		e = o
		f = v
		g = u
		h = ah
		i = F
		j = 14
		goto a
	}
	G = d2
	goto au
av:
	d5 = m.G1
	if d5 == 2 {
		goto a1
	}
	az = G
	ai = o
a2:
	ec = m.G1
	if ec == 2 {
		goto a3
	}
	aA = 0
a4:
	ej = m.G1
	bl = 0
	if base.B2i32(ej == bl)|base.B2i32(aA == bl) != 0 {
		goto a5
	}
	aB = ai
a6:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aA == 1) != 0 {
		goto a7
	}
m:
	ey = m.G1
	if ey == 1 {
		e = o
		f = v
		g = u
		h = G
		i = F
		j = 15
		goto a
	}
	goto aw
a1:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bk)))
	eb = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	az = ea
	ai = eb
	goto a2
n:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bo
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = az
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	goto m
a3:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aA = ei
	goto a4
a5:
	m.StepsLeft = b - 1
	ek = Fn604(m, ai)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bn = ai
		bo = 0
		goto n
	}
	aB = ek
	goto a6
a7:
	m.StepsLeft = b - 1
	en = Fn626(m, az, aB)
	a = m.M
	b = m.StepsLeft
	bm = 1
	eo = m.G1
	if eo == bm {
		bn = aB
		bo = bm
		goto n
	}
	goto m
ax:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	goto ay
az:
	m.StepsLeft = b - 1
	eB = Fn171(m, 3, p)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		e = o
		f = v
		g = u
		h = G
		i = F
		j = 16
		goto a
	}
	bq = eB
	goto aA
aB:
	m.G0 = p + 32
	m.StepsLeft = b
	return aC
aC:
	m.StepsLeft = b - 1
	Fn1019(m, aj, 6)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		e = aD
		f = aj
		g = aE
		h = aF
		i = aG
		j = 17
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cB, cC, cD, cE, cF, f, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, e, p, q, r, br, bs, U, bt, s, k, cQ, cR, cS, cT, cU int32
	var cV, cW, n, cX, cY, bu, bv, t, c, V, cZ, Q, c0, c1, bw, W int32
	var K, L, c2, bx, aN, ar, c3, by, as, c4, c5, c6, c7, c8, X, c9 int32
	var da, db, dc, dd, Y, Z, bz, bA, bB, de, df, dg, dh, di, dj, dk int32
	var aO, dl, dm, bC, at, au, aa, dn, bD, do, bE, dp, dq, ab, dr, aP int32
	var ds, dt, aQ, du, dv, bF, aR, dw, bG, bH, bI, dx, bJ, bK, bL, dy int32
	var dz, dA, dB, dC, dD, ac, dE, dF, dG, bM, dH, aS, dI, aT, bN, aU int32
	var av, dJ, l, dK, aw, dL, ax, bO, aV, dM, bP, dN, dO, bQ, bR, ay int32
	var az, dP, dQ, dR, dS, bS, bT, bU, dT, u, v, N, aW, aX, dU, aA int32
	var bV, dV, aY, bW, dW, bX, dX, bY, dY, bZ, dZ, b0, d0, b1, aB, O int32
	var d1, d2, d3, aC, d4, d5, d6, d7, b2, b3, d8, b4, d9, b5, b6, aZ int32
	var a0, aD, ea, aE, eb, ec, ed, ee, ef, a1, eg, eh, ei, d, b7, w int32
	var ej, ek, el, em, en, eo, ep, aF, eq, b8, b9, g, er, es, et, ca int32
	var a2, cb, a3, a4, eu, cc, ev, ew, cd, ce, ex, cf, cg, aG, ey, ez int32
	var a5, eA, a6, eB, eC, ch, a7, a8, aH, eD, R, ad, ae, eE, eF, eG int32
	var a9, ba, bb, bc, eH, eI, eJ, eK, eL, eM, bd, eN, eO, eP, be, eQ int32
	var ci, bf, bg, aI, bh, bi, bj, bk, eR, af, ag, ah, ai, aj, ak, al int32
	var eS, eT, aJ, eU, eV, eW, cj, ck, cl, cm, cn, co, cp, eX, eY, bl int32
	var eZ, e0, e1, x, y, z, A, B, C, D, E, e2, e3, e4, e5, e6 int32
	var e7, h, e8, e9, fa int32
	var cq, fb, fc, F, j, aK, cr, cs, ct, P, fd, bm, aL, cu, cv, cw int64
	var o, cx, S, fe, am, bn, bo, bp, an, ao, cy, cz, G, H int64
	var ff, i, fg, ap, aM, T, bq, aq, cA, I float64
	J = 0
	cq = 0
	cB = m.G1
	if cB == 2 {
		goto l
	}
	e = l0
	p = l1
	q = l2
	r = l3
	br = J
	bs = J
	U = J
	bt = J
	s = J
	k = J
	F = cq
	j = cq
	i = float64(0)
m:
	cQ = m.G1
	if cQ == 2 {
		goto n
	}
	n = J
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	t = br
	c = bs
	V = bt
q:
	cZ = m.G1
	if cZ == 0 {
		goto r
	}
	W = t
	K = U
	L = V
s:
	c2 = m.G1
	if c2 == 0 {
		goto t
	}
	aN = q
	ar = W
u:
	c3 = m.G1
	by = 0
	if base.B2i32(c3 == by)|base.B2i32(n == by) != 0 {
		goto v
	}
	aS = aN
w:
	dI = m.G1
	if dI == 0 {
		goto x
	}
	bN = aS
y:
	aU = bN
	av = ar
z:
	dJ = m.G1
	if dJ == 0 {
		goto A
	}
	l = s
	aK = F
B:
	dK = m.G1
	if dK == 0 {
		goto C
	}
	aw = aU
D:
	dL = m.G1
	if dL|aw == 0 {
		goto E
	}
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	ap = i
G:
	dO = m.G1
	if dO != 0 {
		goto H
	}
	if base.F64_le(ap, float64(0)) != 0 {
		goto I
	}
	cr = base.I64_trunc_sat_f64_u(base.F64_mul(ap, float64(1e+09)))
J:
	bQ = base.F64_ge(ap, float64(9.223372036854776e+18))
	if bQ != 0 {
		goto K
	}
	cs = cr
L:
	bR = bQ
	ct = cs
M:
	ay = bR
	az = av
	aM = ap
	P = ct
f:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	bm = j
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	bS = ay
	cv = P
	cw = bm
Q:
	bT = bS
	bU = az
	o = cv
	cx = cw
	T = aM
R:
	dT = m.G1
	if dT == 0 {
		goto S
	}
	u = bT
	v = L
	N = k
T:
	aW = bU
	aX = K
	S = cx
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	if dU == 0 {
		goto U
	}
	aB = aW
	O = aX
V:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
	aC = aB
X:
	d4 = m.G1
	if l&base.B2i32(d4 == 0) != 0 {
		aW = aC
		aX = O
		goto g
	}
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
	am = S
Z:
	d7 = m.G1
	if d7 == 0 {
		goto aa
	}
	b3 = aC
ab:
	d8 = m.G1
	if d8 == 0 {
		goto ac
	}
	b5 = e
	b6 = O
ad:
	aZ = b5
	a0 = b3
	aD = b6
	bn = am
ae:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(n == 5) != 0 {
		goto af
	}
	ci = a0
ag:
	bf = aZ
	bg = u
	aI = ci
	bh = aD
	bi = v
	bj = l
	bk = N
	bo = o
	bp = bn
	bq = T
h:
	eR = m.G1
	if eR == 0 {
		goto ah
	}
	af = bf
	ag = bg
	ah = aI
	ai = bh
	aj = bi
	ak = bj
	al = bk
	an = bo
	ao = bp
	aq = bq
c:
	eS = m.G1
	if eS == 0 {
		goto ai
	}
	aJ = af
aj:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
al:
	eW = m.G1
	if eW == 0 {
		goto am
	}
	cj = aJ
	ck = ag
	cl = ah
	cm = ai
	cn = aj
	co = ak
	cp = al
	cy = an
	cz = ao
	cA = aq
an:
	eX = m.G1
	if eX == 0 {
		goto ao
	}
	bl = cj
ap:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(n == 7) != 0 {
		goto aq
	}
ar:
	e1 = m.G1
	if e1 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + -64
	cF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fb = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fc = *(*int64)(unsafe.Add(a, uint32(f)+40))
	ff = *(*float64)(unsafe.Add(a, uint32(f)+48))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = cG
	p = cP
	q = cH
	r = cI
	br = cJ
	bs = cK
	U = cL
	bt = cM
	s = cN
	k = cO
	F = fb
	j = fc
	i = ff
	goto m
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = E
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = H
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = D
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - -64
	m.StepsLeft = b
	return 0
n:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	n = cW
	goto o
p:
	cY = m.G0
	bu = cY - 48
	m.G0 = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p+16)))
	t = bv
	c = bu
	V = base.B2i32(bv == 0)
	goto q
r:
	if V != 0 {
		af = e
		ag = q
		ah = t
		ai = U
		aj = V
		ak = s
		al = k
		an = F
		ao = j
		aq = i
		goto c
	}
	if t&3 != 0 {
		af = e
		ag = q
		ah = t
		ai = U
		aj = V
		ak = s
		al = k
		an = F
		ao = j
		aq = i
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q&31 != 7 {
		af = e
		ag = q
		ah = t
		ai = U
		aj = Q
		ak = s
		al = k
		an = F
		ao = j
		aq = i
		goto c
	}
	c0 = base.B2i32(Q&8192 == 0)
	if Q&8192 == 0 {
		goto at
	}
	bw = int32(uint32(Q)>>15) & 127
au:
	W = bw
	K = c0
	L = Q
	goto s
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	bw = c1
	goto au
t:
	if W != 0 {
		aU = q
		av = W
		goto z
	}
	bx = base.B2i32(q == 0)
	if q == 0 {
		cj = e
		ck = bx
		cl = W
		cm = K
		cn = L
		co = s
		cp = k
		cy = F
		cz = j
		cA = i
		goto an
	}
	aN = bx
	ar = 2
	goto u
v:
	as = 0
	c4 = m.G1
	if c4 == 2 {
		goto av
	}
	Y = 1
	Z = r
	bz = as
	bA = as
	bB = as
aw:
	de = m.G1
	if de == 2 {
		goto ax
	}
	aO = as
ay:
	dl = m.G1
	if dl == 0 {
		goto az
	}
	at = bz
	au = bA
	aa = bB
aA:
	dn = m.G1
	if au != 0 {
		goto aB
	}
	bD = 1
aC:
	if bD != 0 {
		goto aD
	}
	bI = at
aE:
	dx = m.G1
	if dx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		x = e
		y = aN
		z = ar
		A = K
		B = L
		C = s
		D = k
		G = F
		H = j
		I = i
		E = 0
		goto a
	}
	aS = bM
	goto w
av:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	da = *(*int32)(unsafe.Add(a, uint32(X)+8))
	db = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = c9
	Z = dd
	bz = da
	bA = db
	bB = dc
	goto aw
j:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bL
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aa
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	bM = 0
	goto i
ax:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aO = dk
	goto ay
az:
	dm = m.G0
	bC = dm - 16
	m.G0 = bC
	at = 6
	au = base.B2i32(Y == Z)
	aa = bC
	goto aA
aB:
	bD = dn
	goto aC
aD:
	do = m.G1
	bE = 0
	if base.B2i32(do == bE)|base.B2i32(aO == bE) != 0 {
		goto aG
	}
	ab = at
aH:
	dr = m.G1
	if dr != 0 {
		goto aI
	}
	aP = base.B2i32(ab != 10)
aJ:
	ds = m.G1
	if ds == 0 {
		goto aK
	}
aL:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(aO == 1) != 0 {
		goto aM
	}
	bF = ab
aN:
	aR = bF
aO:
	dw = m.G1
	if dw != 0 {
		goto aP
	}
	if aR&-3 != 0 {
		goto aQ
	}
	bG = 0
aR:
	bH = bG
aS:
	bI = bH
	goto aE
aG:
	m.StepsLeft = b - 1
	dp = Fn4917(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bJ = at
		bK = au
		bL = 0
		goto j
	}
	ab = dp
	goto aH
aI:
	aP = au
	goto aJ
aK:
	if aP != 0 {
		aR = ab
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	goto aL
aM:
	aQ = 1
	m.StepsLeft = b - 1
	du = Fn5050(m, Y, 140, aQ, aa)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == aQ {
		bJ = ab
		bK = aP
		bL = aQ
		goto j
	}
	bF = du
	goto aN
aP:
	bH = aR
	goto aS
aQ:
	bG = 6
	goto aR
aF:
	m.G0 = aa + 16
	bM = bI
	goto i
x:
	aT = aS & -3
	if aT != 0 {
		bf = e
		bg = aT
		aI = ar
		bh = K
		bi = L
		bj = s
		bk = k
		bo = F
		bp = j
		bq = i
		goto h
	}
	bN = aT
	goto y
A:
	l = base.B2i32(r == 2)
	aK = 0
	goto B
C:
	if l != 0 {
		bT = aU
		bU = av
		o = aK
		cx = j
		T = i
		goto R
	}
	aw = base.B2i32(r&1 == 0)
	goto D
E:
	ax = r >> 1
	bO = 0
	aV = base.B2i32(bO < ax)
	if aV == bO {
		ay = aV
		az = ax
		aM = i
		P = 0
		goto f
	}
	ay = aV
	az = ax
	aM = i
	P = base.I64_extend_i32_u(ax) * 1000000000
	goto f
F:
	m.StepsLeft = b - 1
	fg = Fn2869(m, r)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dN = m.G1
	if dN == bP {
		x = e
		y = aw
		z = av
		A = K
		B = L
		C = l
		D = k
		G = aK
		H = j
		I = i
		E = bP
		goto a
	}
	ap = fg
	goto G
H:
	bR = aw
	ct = aK
	goto M
I:
	cr = 0
	goto J
K:
	cs = -1
	goto L
N:
	m.StepsLeft = b - 1
	fd = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		x = e
		y = ay
		z = az
		A = K
		B = L
		C = l
		D = k
		G = P
		H = j
		I = aM
		E = 2
		goto a
	}
	bm = fd
	goto O
P:
	aL = P + bm
	dS = base.B2i32(uint64(aL) < uint64(P))
	if uint64(aL) < uint64(P) {
		goto aT
	}
	cu = aL
aU:
	bS = dS
	cv = cu
	cw = aL
	goto Q
aT:
	cu = -1
	goto aU
S:
	u = p + 4
	v = c + 36
	N = p + 16
	goto T
U:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bV&8192 != 0 {
		goto aV
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	aY = dV
aW:
	if aY != 0 {
		aZ = e
		a0 = aY
		aD = aA
		bn = S
		goto ae
	}
	bW = 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dW&bW != 0 {
		bf = e
		bg = u
		aI = bW
		bh = aA
		bi = v
		bj = l
		bk = N
		bo = o
		bp = S
		bq = T
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	dX = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dX
	bY = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[58]))))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = v
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b0 = dZ + 20
	d0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = d0 + 1
	if int32(uint32(dY)>>3)&1 != 0 {
		goto aX
	}
	b1 = bY
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bZ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	aB = c + 8
	O = c + 24
	goto V
aV:
	aY = int32(uint32(bV)>>15) & 127
	goto aW
aX:
	b1 = 0
	goto aY
W:
	m.StepsLeft = b - 1
	d2 = Fn1161(m, 2543, aB, 2544, O)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		x = e
		y = u
		z = aB
		A = O
		B = v
		C = l
		D = N
		G = o
		H = S
		I = T
		E = 3
		goto a
	}
	aC = d2
	goto X
Y:
	m.StepsLeft = b - 1
	fe = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		x = e
		y = u
		z = aC
		A = O
		B = v
		C = l
		D = N
		G = o
		H = S
		I = T
		E = 4
		goto a
	}
	am = fe
	goto Z
aa:
	b2 = base.B2i32(uint64(am) < uint64(o))
	if uint64(am) < uint64(o) {
		aW = b2
		aX = O
		S = am
		goto g
	}
	b3 = b2
	goto ab
ac:
	b4 = p + 16
	d9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = b4
	b6 = d9
	goto ad
af:
	aE = 0
	eb = m.G1
	if eb == 2 {
		goto aZ
	}
	d = aD
	b7 = aE
	w = aE
a0:
	ej = m.G1
	if ej == 2 {
		goto a1
	}
	aF = aE
a2:
	eq = m.G1
	if eq == 0 {
		goto a3
	}
	b9 = aE
	g = b7
a4:
	er = m.G1
	if er == 0 {
		goto a5
	}
	a3 = g
	a4 = w
a6:
	eu = m.G1
	cc = 0
	if base.B2i32(eu == cc)|base.B2i32(aF == cc) != 0 {
		goto a7
	}
a8:
	ew = m.G1
	if ew == 0 {
		goto a9
	}
	cd = a3
	ce = a4
ba:
	ex = m.G1
	if ex != 0 {
		goto bb
	}
	cf = d + 8
bc:
	cg = ce
	aG = cf
bd:
	ey = m.G1
	if ey == 0 {
		goto be
	}
	a5 = cg
bf:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aF == 1) != 0 {
		goto bg
	}
	ch = d
bh:
	a7 = ch
	a8 = aG
	aH = a5
k:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	R = a7
	ad = a8
	ae = aH
b:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aF == 2) != 0 {
		goto bj
	}
bk:
	eG = m.G1
	if eG == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eQ = m.G1
	if eQ == 1 {
		x = aZ
		y = u
		z = a0
		A = aD
		B = v
		C = l
		D = N
		G = o
		H = bn
		I = T
		E = 5
		goto a
	}
	ci = be
	goto ag
aZ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(a1)))
	eh = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	d = eg
	b7 = eh
	w = ei
	goto a0
e:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bc
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bb
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	be = 0
	goto d
a1:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aF = ep
	goto a2
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = b8 & 8192
	g = b8
	goto a4
a5:
	if b9 == 0 {
		goto bm
	}
	if g&4161536 != 0 {
		cd = g
		ce = w
		goto ba
	}
bn:
	if d == 0 {
		R = d
		ad = g
		ae = w
		goto b
	}
	if d&3 != 0 {
		R = d
		ad = g
		ae = w
		goto b
	}
	ca = g & 31
	if ca == 27 {
		R = d
		ad = g
		ae = w
		goto b
	}
	if g&2048 != 0 {
		R = d
		ad = g
		ae = w
		goto b
	}
	a2 = 2
	if ca != 5 {
		a7 = d
		a8 = g
		aH = a2
		goto k
	}
	cb = base.B2i32(g&49152 == 0)
	if g&49152 == 0 {
		a7 = d
		a8 = cb
		aH = a2
		goto k
	}
	a3 = cb
	a4 = a2
	goto a6
bm:
	es = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if es == 0 {
		goto bn
	}
	et = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cg = w
	aG = et
	goto bd
a7:
	m.StepsLeft = b - 1
	Fn4019(m, d)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		a9 = d
		ba = a3
		bb = a4
		bc = 0
		goto e
	}
	goto a8
a9:
	be = 2
	goto d
bb:
	cf = cd
	goto bc
be:
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	a5 = ez
	goto bf
bg:
	a6 = 1
	m.StepsLeft = b - 1
	eB = Fn188(m, d, a6)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == a6 {
		a9 = d
		ba = aG
		bb = a5
		bc = a6
		goto e
	}
	ch = eB
	goto bh
bi:
	be = aH
	goto d
bj:
	m.StepsLeft = b - 1
	Fn1119(m, R)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		a9 = R
		ba = ad
		bb = ae
		bc = 2
		goto e
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.G0 = c + 48
	m.StepsLeft = b
	return aI
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	eT = *(*int32)(unsafe.Add(a, _consts[45]))
	aJ = eT
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, aJ, 16855760, c)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		x = aJ
		y = ag
		z = ah
		A = ai
		B = aj
		C = ak
		D = al
		G = an
		H = ao
		I = aq
		E = 6
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eY = *(*int32)(unsafe.Add(a, _consts[59]))
	bl = eY
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1016(m, bl, 16777479, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		x = bl
		y = ck
		z = cl
		A = cm
		B = cn
		C = co
		D = cp
		G = cy
		H = cz
		I = cA
		E = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4424(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cm, cn, co, cp, cq, s, cr, cs, ct, cu, cv, cw, c, a5, a6 int32
	var t, p, a7, cx, cy, cz, cA, cB, cC, cD, d, cE, cF, a8, a9, ba int32
	var S, T, k, cG, U, bb, V, W, cH, bc, bd, cI, cJ, be, cK, cL int32
	var au, cM, av, bf, bg, aw, X, cN, u, cO, cP, cQ, cR, cS, v, cT int32
	var cU, cV, cW, cX, cY, ax, bh, bi, bj, bk, bl, cZ, c0, c1, c2, c3 int32
	var c4, c5, bm, c6, bn, bo, c7, c8, J, bp, K, L, c9, da, bq, br int32
	var db, dc, ay, bs, dd, az, aA, aB, de, df, bt, dg, bu, aC, aD, dh int32
	var bv, di, dj, dk, dl, dm, dn, do, dp, bw, dq, bx, dr, ds, dt, du int32
	var dv, dw, w, dx, dy, dz, by, dA, dB, bz, bA, aE, Y, bB, bC, bD int32
	var aF, dC, bE, dD, bF, bG, bH, aG, aH, Z, dE, bI, dF, dG, aa, ab int32
	var dH, dI, dJ, aI, dK, bJ, bK, dL, N, x, ac, q, dM, dN, O, dO int32
	var dP, dQ, aJ, dR, n, ad, dS, dT, dU, l, dV, dW, bL, dX, bM, dY int32
	var bN, ae, af, dZ, d0, ag, d1, d2, aK, d3, ah, ai, bO, d4, bP, bQ int32
	var bR, bS, aL, aM, y, z, d5, bT, d6, d7, aj, d8, d9, ea, ak, eb int32
	var bU, ec, ed, al, A, ee, ef, eg, B, eh, bV, ei, am, aN, ej, ek int32
	var el, o, aO, C, D, E, em, en, aP, bW, aQ, an, eo, F, ep, eq int32
	var er, es, et, G, eu, ev, ew, ex, ey, ez, aR, bX, bY, bZ, b0, b1 int32
	var eA, eB, eC, eD, eE, eF, eG, b2, eH, b3, b4, eI, eJ, P, b5, Q int32
	var R, eK, eL, b6, b7, eM, eN, aS, b8, eO, aT, aU, aV, eP, eQ, b9 int32
	var eR, ca, aW, aX, eS, cb, eT, eU, eV, eW, eX, eY, eZ, e0, cc, e1 int32
	var cd, e2, e3, e4, e5, e6, e7, H, e8, e9, fa, fb, fc, ao, ce, cf int32
	var cg, ch, ci, aY, fd, cj, fe, ck, cl, ap, aq, ar, as, at, ff, aZ int32
	var a0, a1, a2, a3, fg, fh, a4, fi, fj, fk, e, f, g, h, i, j int32
	var fl, fm, fn, fo, fp, fq, I, fr, fs, ft int32
	_, _ = di, eT
	r = 0
	cm = m.G1
	if cm == 2 {
		goto n
	}
	c = l0
	a5 = r
	a6 = r
	t = r
	p = r
	a7 = r
o:
	cx = m.G1
	if cx == 2 {
		goto p
	}
	d = r
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	S = a5
	T = a6
	k = a7
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	V = S
	W = T
u:
	cH = m.G1
	bc = 0
	if base.B2i32(cH == bc)|base.B2i32(d == bc) != 0 {
		goto v
	}
	be = V
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	au = be
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	X = au
A:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
C:
	dB = m.G1
	if dB == 0 {
		goto D
	}
	bF = X
	bG = W
	bH = t
E:
	aG = bF
	aH = bG
	Z = bH
g:
	dE = m.G1
	if dE == 0 {
		goto F
	}
	aa = aG
	ab = aH
G:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	aI = ab
I:
	dK = m.G1
	if dK == 0 {
		goto J
	}
	N = aa
	x = aI
	ac = Z
	q = p
K:
	dM = m.G1
	if dM == 0 {
		goto L
	}
	O = ac
M:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	aJ = N
O:
	dR = m.G1
	if dR == 0 {
		aL = aJ
		aM = x
		y = O
		z = q
		goto P
	}
	n = aJ
	ad = O
Q:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
	l = x
S:
	dV = m.G1
	if dV == 0 {
		goto T
	}
	ae = ad
	af = q
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
	ag = af
W:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
Y:
	aK = ag
Z:
	d3 = m.G1
	if d3 == 0 {
		goto aa
	}
	bQ = n
	bR = l
	bS = ae
ab:
	aL = bQ
	aM = bR
	y = bS
	z = aK
P:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	aj = c
ad:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	ak = aL
af:
	eb = m.G1
	if eb == 0 {
		goto ag
	}
	al = aj
	A = aM
ah:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	B = al
aj:
	eh = m.G1
	if eh == 0 {
		goto ak
	}
	am = B
	aN = ak
al:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	el = m.G1
	if el == 0 {
		goto ao
	}
	o = am
	aO = aN
	C = A
	D = y
	E = z
h:
	em = m.G1
	if em == 0 {
		goto ap
	}
	an = aO
aq:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
as:
	fc = m.G1
	if fc == 0 {
		goto at
	}
	ck = o
	cl = an
au:
	ap = ck
	aq = cl
	ar = C
	as = D
	at = E
d:
	ff = m.G1
	if ff == 0 {
		goto av
	}
	aZ = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
i:
	fg = m.G1
	if fg == 0 {
		goto aw
	}
	a4 = aZ
ax:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 10) != 0 {
		goto ay
	}
az:
	fk = m.G1
	if fk == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
n:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cr
	a5 = cw
	a6 = cs
	t = ct
	p = cu
	a7 = cv
	goto o
a:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = j
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = k
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 24
	m.StepsLeft = b
	return
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	d = cD
	goto q
r:
	cF = m.G0
	a8 = 16
	a9 = cF - a8
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c+a8)))
	S = ba
	T = base.B2i32(ba == 0)
	k = a9
	goto s
t:
	if T != 0 {
		o = c
		aO = S
		C = T
		D = t
		E = p
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(S+16)))
	bb = base.B2i32(U&-3 == 0)
	if U&-3 == 0 {
		o = c
		aO = U
		C = bb
		D = t
		E = p
		goto h
	}
	V = U
	W = bb
	goto u
v:
	bd = 1
	m.StepsLeft = b - 1
	cI = Fn4387(m, V, bd)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == bd {
		e = c
		f = V
		g = W
		h = t
		i = p
		j = 0
		goto a
	}
	be = cI
	goto w
x:
	cL = *(*int32)(unsafe.Add(a, _consts[22]))
	au = base.B2i32(cL == 0)
	goto y
z:
	if au != 0 {
		X = k + 12
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = 4
	bg = av + bf
	aw = *(*int32)(unsafe.Add(a, uint32(c+bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aw
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	aG = av
	aH = aw
	Z = bg
	goto g
B:
	u = 0
	cO = m.G1
	if cO == 2 {
		goto aB
	}
	ax = X
	bh = u
	bi = u
	bj = u
	bk = u
	bl = u
aC:
	cZ = m.G1
	if cZ == 2 {
		goto aD
	}
	bm = u
aE:
	c6 = m.G1
	if c6 == 0 {
		goto aF
	}
	J = bh
	bp = bi
	K = bk
	L = bl
aG:
	c9 = m.G1
	if c9 == 0 {
		goto aH
	}
	az = J
	aA = bp
	aB = L
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	aC = aA
	aD = bj
aK:
	dh = m.G1
	bv = 0
	if base.B2i32(dh == bv)|base.B2i32(bm == bv) != 0 {
		goto aL
	}
aM:
	dk = m.G1
	if dk == 0 {
		goto aN
	}
j:
	do = m.G1
	if do == 0 {
		goto aO
	}
b:
	dp = m.G1
	if dp == 0 {
		goto aP
	}
k:
	by = 1
	dA = m.G1
	if dA == by {
		e = c
		f = X
		g = W
		h = t
		i = p
		j = by
		goto a
	}
	goto C
aB:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 24
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ax = cT
	bh = cU
	bi = cV
	bj = cY
	bk = cW
	bl = cX
	goto aC
aQ:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aD
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	goto k
aD:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bm = c5
	goto aE
aF:
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	bo = bn + 32
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c8 = *(*int32)(unsafe.Add(a, _consts[22]))
	J = c8
	bp = bo
	K = bn
	L = c7
	goto aG
aH:
	if J == 0 {
		goto aR
	}
	if J != L {
		ay = J
		goto e
	}
	goto b
e:
	bs = K + 45
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	az = ay
	aA = base.B2i32(dd != 1)
	aB = bs
	goto aI
aS:
	br = bq + 12
	db = *(*int32)(unsafe.Add(a, uint32(br)))
	if L == db {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(br)))
	ay = dc
	goto e
aR:
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(da+28)))
	if bq != 0 {
		goto aS
	}
	if L != 0 {
		ay = 0
		goto e
	}
	goto b
aJ:
	if aA != 0 {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = df + 28
	dg = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(dg+24)))
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[60]))) = 0
	aC = bu + 88
	aD = bt
	goto aK
aL:
	m.StepsLeft = b - 1
	di = Fn5860(m, aC)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aQ
	}
	goto aM
aN:
	dl = *(*int32)(unsafe.Add(a, uint32(aD)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+24)))
	m.StepsLeft = b - 1
	Fn4418(m, dm+80)
	a = m.M
	b = m.StepsLeft
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dn != 0 {
		goto aT
	}
	goto j
aO:
	*(*int32)(unsafe.Add(a, uint32(K+32))) = az
	goto b
aP:
	bw = K + 36
	dq = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = dq + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx
	goto k
D:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = 4
	aE = bz + bA
	Y = *(*int32)(unsafe.Add(a, uint32(c+bA)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	bB = *(*int32)(unsafe.Add(a, _consts[22]))
	if bB != 0 {
		aG = bB
		aH = Y
		Z = aE
		goto g
	}
	bC = k + 12
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = bD + 36
	dC = *(*int32)(unsafe.Add(a, uint32(aF)))
	bE = dC - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bE
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dD == 0 {
		goto aU
	}
aV:
	bF = bC
	bG = Y
	bH = aE
	goto E
aU:
	*(*int32)(unsafe.Add(a, uint32(bD+32))) = 0
	goto aV
F:
	bI = c + 16
	dF = *(*int32)(unsafe.Add(a, uint32(bI)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	aa = bI
	ab = dG
	goto G
H:
	m.StepsLeft = b - 1
	dI = Fn1043(m, ab, 17212264)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		e = c
		f = aa
		g = ab
		h = Z
		i = p
		j = 2
		goto a
	}
	aI = dI
	goto I
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+136)))
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	dL = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	N = dL
	x = bJ
	ac = bK
	q = base.B2i32(bJ == 2)
	goto K
L:
	if q != 0 {
		n = N
		ad = ac
		goto Q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	O = dN
	goto M
N:
	m.StepsLeft = b - 1
	dP = Fn3879(m, x, N, O)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		e = c
		f = N
		g = x
		h = O
		i = q
		j = 3
		goto a
	}
	aJ = dP
	goto O
R:
	m.StepsLeft = b - 1
	dT = Fn1043(m, n, 17212264)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		e = c
		f = n
		g = x
		h = ad
		i = q
		j = 4
		goto a
	}
	l = dT
	goto S
T:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l+52))))
	bL = 3
	if dW&bL == bL {
		aZ = c
		a0 = n
		a1 = l
		a2 = ad
		a3 = q
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bM = dX + 16
	dY = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dY | 2
	bN = *(*int32)(unsafe.Add(a, uint32(l+84)))
	ae = bN
	af = base.B2i32(bN == 0)
	goto U
V:
	if af != 0 {
		aK = af
		goto Z
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l+88)))
	ag = d0
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		e = c
		f = n
		g = l
		h = ae
		i = ag
		j = 5
		goto a
	}
	goto Y
aa:
	ah = l + 52
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bO = 1
	if uint32(ai&3-bO) <= uint32(bO) {
		goto aW
	}
aX:
	bP = base.B2i32(n&-3 == 0)
	if n&-3 == 0 {
		aZ = c
		a0 = bP
		a1 = ah
		a2 = ai
		a3 = aK
		goto i
	}
	bQ = bP
	bR = ah
	bS = ai
	goto ab
aW:
	d4 = ai & 252
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(d4)
	goto aX
ac:
	bT = 16
	d6 = *(*int32)(unsafe.Add(a, uint32(c+bT)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+bT)))
	aj = d7
	goto ad
ae:
	m.StepsLeft = b - 1
	d9 = Fn1043(m, aj, 17208608)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		e = aj
		f = aL
		g = aM
		h = y
		i = z
		j = 6
		goto a
	}
	ak = d9
	goto af
ag:
	bU = *(*int32)(unsafe.Add(a, _consts[2]))
	ec = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	ed = *(*int32)(unsafe.Add(a, uint32(bU+24)))
	al = ed
	A = ec
	goto ah
ai:
	m.StepsLeft = b - 1
	ef = Fn4393(m, ak, A, al)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		e = al
		f = ak
		g = A
		h = y
		i = z
		j = 7
		goto a
	}
	B = ef
	goto aj
ak:
	bV = base.B2i32(B == 0)
	if B == 0 {
		ap = B
		aq = bV
		ar = A
		as = y
		at = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	ei = *(*int32)(unsafe.Add(a, _consts[59]))
	am = ei
	aN = bV
	goto al
am:
	m.StepsLeft = b - 1
	Fn1016(m, am, 16804314, k)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		e = am
		f = aN
		g = A
		h = y
		i = z
		j = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	en = *(*int32)(unsafe.Add(a, _consts[22]))
	if en == 0 {
		an = k + 12
		goto aq
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	bW = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(o+bW)))
	*(*int32)(unsafe.Add(a, uint32(aP+bW))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	ap = aQ
	aq = aP
	ar = C
	as = D
	at = E
	goto d
ar:
	F = 0
	ep = m.G1
	if ep == 2 {
		goto aY
	}
	aR = an
	bX = F
	bY = F
	bZ = F
	b0 = F
	b1 = F
aZ:
	eA = m.G1
	if eA == 2 {
		goto a0
	}
	b2 = F
a1:
	eH = m.G1
	if eH == 0 {
		goto a2
	}
	P = bX
	b5 = bY
	Q = b0
	R = b1
a3:
	eK = m.G1
	if eK == 0 {
		goto a4
	}
	aT = P
	aU = b5
	aV = R
a5:
	eP = m.G1
	if eP == 0 {
		goto a6
	}
	aW = aU
	aX = bZ
a7:
	eS = m.G1
	cb = 0
	if base.B2i32(eS == cb)|base.B2i32(b2 == cb) != 0 {
		goto a8
	}
a9:
	eV = m.G1
	if eV == 0 {
		goto ba
	}
l:
	eZ = m.G1
	if eZ == 0 {
		goto bb
	}
c:
	e0 = m.G1
	if e0 == 0 {
		goto bc
	}
m:
	fb = m.G1
	if fb == 1 {
		e = o
		f = an
		g = C
		h = D
		i = E
		j = 9
		goto a
	}
	goto as
aY:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(G)))
	ev = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aR = eu
	bX = ev
	bY = ew
	bZ = ez
	b0 = ex
	b1 = ey
	goto aZ
bd:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aR
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aX
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	goto m
a0:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	b2 = eG
	goto a1
a2:
	b3 = *(*int32)(unsafe.Add(a, _consts[8]))
	b4 = b3 + 32
	eI = *(*int32)(unsafe.Add(a, uint32(b4)))
	eJ = *(*int32)(unsafe.Add(a, _consts[22]))
	P = eJ
	b5 = b4
	Q = b3
	R = eI
	goto a3
a4:
	if P == 0 {
		goto be
	}
	if P != R {
		aS = P
		goto f
	}
	goto c
f:
	b8 = Q + 45
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	aT = aS
	aU = base.B2i32(eO != 1)
	aV = b8
	goto a5
bf:
	b7 = b6 + 12
	eM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if R == eM {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b7)))
	aS = eN
	goto f
be:
	eL = *(*int32)(unsafe.Add(a, _consts[2]))
	b6 = *(*int32)(unsafe.Add(a, uint32(eL+28)))
	if b6 != 0 {
		goto bf
	}
	if R != 0 {
		aS = 0
		goto f
	}
	goto c
a6:
	if aU != 0 {
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[2]))
	b9 = eQ + 28
	eR = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(eR+24)))
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[60]))) = 0
	aW = ca + 88
	aX = b9
	goto a7
a8:
	m.StepsLeft = b - 1
	eT = Fn5860(m, aW)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bd
	}
	goto a9
ba:
	eW = *(*int32)(unsafe.Add(a, uint32(aX)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+24)))
	m.StepsLeft = b - 1
	Fn4418(m, eX+80)
	a = m.M
	b = m.StepsLeft
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if eY != 0 {
		goto bg
	}
	goto l
bb:
	*(*int32)(unsafe.Add(a, uint32(Q+32))) = aT
	goto c
bc:
	cc = Q + 36
	e1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	*(*int32)(unsafe.Add(a, uint32(aR))) = cd
	goto m
at:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = 4
	cf = *(*int32)(unsafe.Add(a, uint32(o+ce)))
	*(*int32)(unsafe.Add(a, uint32(ao+ce))) = cf
	*(*int32)(unsafe.Add(a, uint32(cf))) = ao
	cg = *(*int32)(unsafe.Add(a, _consts[22]))
	if cg != 0 {
		ap = cg
		aq = ao
		ar = C
		as = D
		at = E
		goto d
	}
	ch = k + 12
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	aY = ci + 36
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	cj = fd - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cj
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj
	fe = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fe == 0 {
		goto bh
	}
bi:
	ck = ch
	cl = ao
	goto au
bh:
	*(*int32)(unsafe.Add(a, uint32(ci+32))) = 0
	goto bi
av:
	m.G0 = k + 16
	m.StepsLeft = b
	return
aw:
	fh = *(*int32)(unsafe.Add(a, _consts[59]))
	a4 = fh
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1016(m, a4, 16861284, 0)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = a4
		f = a0
		g = a1
		h = a2
		i = a3
		j = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4548(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bD, bE, bF, bG, bH, c, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, G, aD, aE, ag, aF, aG, aH, ah, ai, aj, ak, al int32
	var am, bV, bW, bX, bY, bZ, b0, b1, j, b2, b3, aI, aJ, b4, aK, b5 int32
	var b6, b7, R, H, o, p, I, b8, b9, aL, ca, cb, cc, aM, aN, cd int32
	var aO, ce, aP, an, g, k, cf, d, h, l, n, S, aQ, aR, T, cg int32
	var ch, ci, aS, cj, ck, ao, U, L, cl, aT, cm, cn, V, W, co, aU int32
	var cp, cq, cr, cs, ct, ap, cu, cv, cw, aq, ar, aV, cx, cy, cz, cA int32
	var cB, cC, cD, aW, cE, cF, X, cG, Y, Z, cH, aX, cI, cJ, aY, cK int32
	var cL, cM, cN, cO, cP, cQ, as, cR, cS, cT, aZ, a0, cU, a1, cV, cW int32
	var a2, cX, q, at, cY, a3, cZ, a4, a5, c0, a6, N, O, P, c1, c2 int32
	var c3, c4, c5, a7, c6, c7, a8, c8, c9, a9, ba, aa, au, ab, da, db int32
	var dc, dd, bb, av, de, df, dg, bc, bd, be, bf, dh, bg, bh, bi, bj int32
	var di, bk, aw, J, Q, dj, ax, dk, bl, dl, dm, ay, dn, bm, bn, bo int32
	var az, bp, do, bq, dp, dq, br, dr, ds, dt, bs, ac, du, r, dv, s int32
	var t, u, v, w, x, y, z, A, B, C, dw, dx, dy, dz, dA, dB int32
	var e, dC, dD, dE int32
	var bt, dF, dG, ad, bu, dH, K, dI, aA, ae, bv, bw, bx, by, i, D int64
	var dJ, af, bz, bA, bB, bC, aB, aC, E, F int64
	_ = dp
	f = 0
	bt = 0
	bD = m.G1
	if bD == 2 {
		goto d
	}
	G = l0
	aD = f
	aE = f
	ag = f
	aF = f
	aG = f
	aH = f
	ah = f
	ai = f
	aj = f
	ak = f
	al = f
	am = f
	ad = bt
	bu = bt
e:
	bV = m.G1
	if bV == 2 {
		goto f
	}
	j = f
g:
	b2 = m.G1
	if b2 == 0 {
		goto h
	}
	R = aD
	H = aE
	o = aF
	p = aG
	I = aH
i:
	b8 = m.G1
	if b8 == 0 {
		goto j
	}
	K = bu
k:
	b9 = m.G1
	aL = 0
	if base.B2i32(b9 == aL)|base.B2i32(j == aL) != 0 {
		goto l
	}
	aA = ad
m:
	cb = m.G1
	if cb != 0 {
		goto n
	}
	ae = aA + K
	cc = base.B2i32(uint64(ae) < uint64(K))
	if uint64(ae) < uint64(K) {
		goto o
	}
	bv = ae
p:
	aM = cc
	bw = ae
	bx = bv
q:
	aN = aM
	by = bw
	i = bx
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	an = aN
	g = ai
	k = ak
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	d = ag
	h = aj
	l = al
	n = am
v:
	S = G
	aQ = an
	aR = H
	T = ah
	D = by
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto x
	}
	U = aQ
	L = aR
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	V = S
	W = U
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
	a1 = V
C:
	cV = m.G1
	if cV == 0 {
		goto D
	}
	q = a1
	at = W
E:
	cY = m.G1
	if cY == 0 {
		goto F
	}
	N = at
	O = L
	P = T
G:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
	a7 = N
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
	aa = a7
	au = O
	ab = P
M:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	af = D
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	av = au
	aB = af
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(j == 5) != 0 {
		goto R
	}
	bc = av
S:
	bd = aa
	be = bc
	bf = ab
	aC = aB
T:
	dh = m.G1
	if dh == 0 {
		goto U
	}
	aw = bd
	J = be
	Q = bf
V:
	dj = m.G1
	if dj == 0 {
		goto W
	}
	az = aw
	bp = J
X:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	br = az
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
ac:
	r = g
b:
	dv = m.G1
	if dv == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 68
	bH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dG = *(*int64)(unsafe.Add(a, uint32(c)+12))
	G = bI
	aD = bJ
	aE = bK
	ag = bL
	aF = bM
	aG = bN
	aH = bO
	ah = bP
	ai = bQ
	aj = bR
	ak = bS
	al = bT
	am = bU
	ad = dG
	bu = dF
	goto e
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = C
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = B
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 68
	m.StepsLeft = b
	return 0
f:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	j = b1
	goto g
h:
	b3 = m.G0
	aI = b3 - 16
	m.G0 = aI
	aJ = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(G+aJ)))
	aK = G + 12
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+aJ)))
	R = aK
	H = b7
	o = b4
	p = b5
	I = aI
	goto i
j:
	if p == 0 {
		aN = R
		by = ad
		i = 0
		goto r
	}
	dH = *(*int64)(unsafe.Add(a, uint32(p)))
	K = dH
	goto k
l:
	m.StepsLeft = b - 1
	dI = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		s = G
		t = R
		u = H
		v = ag
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		E = ad
		F = K
		C = 0
		goto a
	}
	aA = dI
	goto m
n:
	aM = R
	bw = aA
	bx = K
	goto q
o:
	bv = -1
	goto p
s:
	aO = o + 52
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = 3
	an = base.B2i32(ce&aP == aP)
	g = 6
	k = aO
	goto t
u:
	if an != 0 {
		r = g
		goto b
	}
	d = H + 52
	h = H + 12
	l = o + 68
	n = H + 24
	goto v
x:
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if ch != 10 {
		r = g
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, _consts[2]))
	aS = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(aS+140)))
	if cj != 0 {
		goto ae
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS+136)))
	ao = ck
af:
	U = base.B2i32(ao == 2)
	L = ao
	goto y
ae:
	ao = 2
	goto af
z:
	if U != 0 {
		q = S
		at = U
		goto E
	}
	aT = 8
	cm = *(*int32)(unsafe.Add(a, uint32(o+aT)))
	cn = *(*int32)(unsafe.Add(a, uint32(S+aT)))
	V = cn
	W = cm
	goto A
B:
	aU = 0
	cp = m.G1
	if cp == 2 {
		goto ag
	}
	aq = L
	ar = W
	aV = aU
ah:
	cx = m.G1
	if cx == 2 {
		goto ai
	}
	aW = aU
aj:
	cE = m.G1
	if cE == 0 {
		goto ak
	}
	Y = ar
	Z = aV
al:
	cH = m.G1
	aX = 0
	if base.B2i32(cH == aX)|base.B2i32(aW == aX) != 0 {
		goto am
	}
	aY = Y
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = 1
	cU = m.G1
	if cU == a0 {
		s = V
		t = W
		u = L
		v = d
		w = T
		x = g
		y = h
		z = k
		A = l
		B = n
		E = D
		F = i
		C = a0
		goto a
	}
	a1 = aZ
	goto C
ag:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	cv = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = cu
	ar = cv
	aV = cw
	goto ah
ap:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = Z
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	aZ = 0
	goto c
ai:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aW = cD
	goto aj
ak:
	cF = m.G0
	X = cF - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X))) = ar
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	cG = *(*int32)(unsafe.Add(a, _consts[61]))
	Y = cG
	Z = X
	goto al
am:
	m.StepsLeft = b - 1
	cI = Fn5050(m, aq, Y, 2, Z)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ap
	}
	aY = cI
	goto an
ao:
	m.G0 = Z + 16
	aZ = aY
	goto c
D:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(o+52))))
	a2 = 3
	if cW&a2 == a2 {
		r = g
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o+68)))
	if cX != 10 {
		r = g
		goto b
	}
	r = 0
	goto b
F:
	if p != 0 {
		aa = at
		au = L
		ab = T
		goto M
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cZ = a3&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cZ)
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = a4 + 136
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	N = a4
	O = a3
	P = a6
	goto G
H:
	m.StepsLeft = b - 1
	Fn4390(m, N)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		s = q
		t = N
		u = O
		v = d
		w = P
		x = g
		y = h
		z = k
		A = l
		B = n
		E = D
		F = i
		C = 2
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	c4 = Fn5896(m, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		s = q
		t = N
		u = O
		v = d
		w = P
		x = g
		y = h
		z = k
		A = l
		B = n
		E = D
		F = i
		C = 3
		goto a
	}
	a7 = c4
	goto K
L:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	a8 = c7 + 136
	c8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = c8 - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a9 = c9 & 252
	ba = a9 | O&3
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ba)
	bd = a9
	be = ba
	bf = P
	aC = D
	goto T
N:
	m.StepsLeft = b - 1
	dJ = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		s = q
		t = aa
		u = au
		v = d
		w = ab
		x = g
		y = h
		z = k
		A = l
		B = n
		E = D
		F = i
		C = 4
		goto a
	}
	af = dJ
	goto O
P:
	if !(uint64(i) < uint64(af)) {
		*(*int64)(unsafe.Add(a, uint32(p))) = i - af
		dd = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		bb = dd&252 | 1
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bb)
		bz = *(*int64)(unsafe.Add(a, uint32(p)))
		bA = 1000000000
		bB = base.I64_div_u_s(bz, bA)
		*(*int64)(unsafe.Add(a, uint32(I))) = bB
		bC = bz - bB*bA
		*(*uint32)(unsafe.Add(a, uint32(I)+8)) = uint32(bC)
		av = bb
		aB = bC
		goto Q
	}
	r = 0
	goto b
R:
	m.StepsLeft = b - 1
	df = Fn5896(m, I)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		s = q
		t = aa
		u = av
		v = d
		w = ab
		x = g
		y = h
		z = k
		A = l
		B = n
		E = aB
		F = i
		C = 5
		goto a
	}
	bc = df
	goto S
U:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+28)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+72)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj&8192 != 0 {
		goto aq
	}
	di = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	bk = di
ar:
	aw = bk
	J = bg
	Q = bh
	goto V
aq:
	bk = int32(uint32(bj)>>15) & 127
	goto ar
W:
	if aw == 0 {
		goto as
	}
	bl = Q + 52
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dm = dl & 191
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(dm)
	ay = J + 16
	dn = *(*int32)(unsafe.Add(a, uint32(ay)))
	bm = dn | 2
	*(*int32)(unsafe.Add(a, uint32(ay))) = bm
	bn = bm
	bo = ay
at:
	az = bn
	bp = bo
	goto X
as:
	ax = *(*int32)(unsafe.Add(a, uint32(J+16)))
	dk = *(*int32)(unsafe.Add(a, uint32(J+20)))
	if ax&(dk^-1) != 0 {
		bn = ax
		bo = J
		goto at
	}
	br = ax
	goto aa
Y:
	bq = 1
	m.StepsLeft = b - 1
	dp = Fn4380(m, Q, bq)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == bq {
		s = q
		t = az
		u = bp
		v = d
		w = Q
		x = g
		y = h
		z = k
		A = l
		B = n
		E = aC
		F = i
		C = 6
		goto a
	}
	goto Z
ab:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dt = ds & 252
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dt)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ac = 3
	du = base.B2i32(bs&ac != ac)
	if bs&ac != ac {
		S = q
		aQ = br
		aR = du
		T = Q
		D = aC
		goto w
	}
	goto ac
ad:
	m.G0 = I + 16
	m.StepsLeft = b
	return r
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, c8, c9, da, db, dc, B, dd, de, df, dg, dh, H, I, k, bB int32
	var bC, di, dj, dk, dl, dm, dn, do, c, dp, dq, bD, ak, w, dr, al int32
	var r, ds, J, dt, K, L, du, dv, bE, dw, dx, bF, s, dy, bG, am int32
	var dz, dA, dB, dC, dD, dE, bH, dF, dG, an, aQ, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, bI, dP, dQ, bJ, dR, dS, dT, dU, dV, dW, dX, bK, dY int32
	var dZ, d0, bL, bM, d1, ao, d2, bN, d3, d4, d5, d6, d7, aR, d8, d9 int32
	var ea, ap, aS, bO, eb, ec, ed, ee, ef, eg, eh, bP, ei, ej, aT, ek int32
	var bQ, el, em, bR, en, eo, ep, eq, er, es, et, aU, eu, ev, ew, bS int32
	var ex, bT, N, O, d, ey, ez, eA, l, eB, bU, bV, aV, eC, eD, eE int32
	var aq, eF, bW, bX, aW, eG, aX, eH, eI, eJ, eK, eL, aY, eM, eN, bY int32
	var bZ, eO, eP, eQ, eR, eS, eT, eU, aZ, eV, b0, eW, eX, ar, a0, eY int32
	var b1, eZ, e0, n, e1, e2, e3, b2, e4, e5, b3, b4, b5, e6, b6, e7 int32
	var b7, b8, e8, e9, fa, fb, fc, fd, a1, fe, ff, fg, a2, fh, a3, fi int32
	var b9, fj, ca, P, fk, as, fl, fm, fn, fo, fp, at, fq, fr, fs, ft int32
	var o, C, cb, au, fu, fv, fw, fx, fy, fz, fA, av, fB, fC, cc, a4 int32
	var Q, fD, R, a5, a6, S, aw, cd, ce, cf, D, fE, fF, fG, cg, fH int32
	var fI, a7, fJ, T, fK, fL, a8, fM, fN, ch, ax, U, fO, ci, cj, fP int32
	var fQ, fR, a9, ba, bb, fS, fT, fU, fV, fW, fX, ay, fY, fZ, f0, ck int32
	var f1, v, f2, az, f3, f4, f5, f6, f7, V, f8, f9, ga, gb, gc, W int32
	var X, cl, cm, cn, gd, ge, gf, gg, gh, gi, gj, bc, gk, gl, co, aA int32
	var aB, Y, gm, cp, gn, cq, gp, gq, Z, gr, bd, gs, gt, be, gu, gv int32
	var cr, bf, gw, cs, ct, cu, gx, cv, cw, cx, gy, gz, gA, gB, gC, gD int32
	var aa, gE, gF, gG, cy, gH, aC, gI, aD, gJ, cz, bg, aE, cA, cB, cC int32
	var bh, aF, ab, gK, bi, gL, gM, gN, gO, gP, bj, gQ, gR, gS, ac, cD int32
	var cE, gT, gU, gV, gW, gX, gY, gZ, bk, g0, g1, g2, aG, bl, g3, cF int32
	var g4, g5, p, g6, g7, g8, cG, g9, ha, cH, cI, bm, cJ, hb, cK, cL int32
	var cM, cN, hc, hd, he, hf, hg, hh, bn, hi, hj, hk, cO, hl, bo, hm int32
	var x, cP, q, hn, aH, ho, cQ, cR, cS, aI, hp, hq, hr, bp, hs, ad int32
	var ae, ht, aJ, hu, cT, hv, hw, cU, y, af, E, hx, hy, aK, hz, cV int32
	var hA, hB, bq, hC, aL, br, bs, bt, hD, cW, hE, hF, cX, bu, bv, bw int32
	var hG, hH, aM, hI, hJ, hK, cY, cZ, z, c0, hL, hM, c1, ag, c2, ah int32
	var c3, c4, c5, bx, hN, hO, hP, e, f, g, h, i, hQ, hR, hS, hT int32
	var hU, hV, F, hW, hX, hY int32
	var hZ, t, h0, aN, h1, ai, aO, aj, h2, A, c6, G, by, u, bz, bA int64
	var c7, j int64
	aP = 0
	c8 = m.G1
	if c8 == 2 {
		goto v
	}
	H = l0
	I = l1
	k = l2
	bB = aP
	bC = aP
	t = 0
w:
	di = m.G1
	if di == 2 {
		goto x
	}
	c = aP
y:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	ak = bB
	w = bC
A:
	dr = m.G1
	if dr == 0 {
		goto B
	}
	al = H
	r = ak
C:
	ds = m.G1
	if ds == 0 {
		goto D
	}
	K = al
	L = I
E:
	du = m.G1
	if du|L == 0 {
		s = K >> 1
		goto F
	}
	dv = m.G1
	bE = 0
	if base.B2i32(dv == bE)|base.B2i32(c == bE) != 0 {
		goto G
	}
	bF = K
H:
	s = bF
F:
	dy = m.G1
	if dy == 0 {
		goto I
	}
	am = L
J:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(c == 1) != 0 {
		goto K
	}
	ao = s
L:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(c == 2) != 0 {
		goto M
	}
	bT = r
N:
	N = ao
	O = am
	d = bT
d:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(c == 3) != 0 {
		goto O
	}
	l = O
P:
	eB = m.G1
	if eB == 0 {
		goto Q
	}
	aV = N
	aN = t
R:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(c == 4) != 0 {
		goto S
	}
	ai = aN
T:
	eE = m.G1
	if eE != 0 {
		goto U
	}
	aq = base.B2i32(ai&1 == 0)
V:
	eF = m.G1
	if eF == 0 {
		goto W
	}
	aW = aq
	aj = ai
X:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 5) != 0 {
		goto Y
	}
	a3 = aW
Z:
	fi = m.G1
	if fi == 0 {
		P = a3
		u = aj
		goto j
	}
	b9 = a3
	by = aj
aa:
	fj = m.G1
	if fj != 0 {
		goto ab
	}
	ca = base.I32_wrap_i64(by)
ac:
	P = ca
	u = by
j:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 6) != 0 {
		goto ad
	}
	v = P
ae:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(c == 7) != 0 {
		goto af
	}
	aC = k
ag:
	gI = m.G1
	if gI == 0 {
		goto ah
	}
	aD = aC
ai:
	gJ = m.G1
	if gJ == 0 {
		goto aj
	}
	bh = v
	aF = aD
	ab = d
ak:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	bo = bh
am:
	hm = m.G1
	if hm == 0 {
		y = bo
		af = aF
		E = ab
		goto b
	}
	x = bo
	cP = aF
	q = ab
an:
	hn = m.G1
	if hn != 0 {
		goto ao
	}
	aH = base.B2i32(q == 0)
ap:
	ho = m.G1
	if ho == 0 {
		goto aq
	}
	aI = aH
ar:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(c == 9) != 0 {
		goto as
	}
	bp = x
at:
	hs = m.G1
	if hs == 0 {
		y = bp
		af = aI
		E = q
		goto b
	}
	ad = bp
	ae = aI
e:
	ht = m.G1
	if ht == 0 {
		goto au
	}
	aJ = ad
av:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	cU = aJ
ax:
	y = cU
	af = ae
	E = q
b:
	hx = m.G1
	if hx == 0 {
		goto ay
	}
	aK = af
az:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(c == 11) != 0 {
		goto aA
	}
	bq = E
aB:
	hC = m.G1
	if hC == 0 {
		goto aC
	}
	aL = y
	br = l
	bs = aK
	bt = bq
	bz = u
aD:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(c == 12) != 0 {
		goto aE
	}
aF:
	hF = m.G1
	if hF == 0 {
		goto aG
	}
	cX = aL
	bu = br
	bv = bs
	bw = bt
	bA = bz
aH:
	hG = m.G1
	if hG == 0 {
		goto aI
	}
	aM = cX
aJ:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(c == 13) != 0 {
		goto aK
	}
aL:
	hK = m.G1
	if hK == 0 {
		goto aM
	}
	cY = aM
	cZ = bu
	z = bv
	c0 = bw
	c7 = bA
aN:
	hL = m.G1
	if hL == 0 {
		goto aO
	}
	bx = c0
aP:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 14) != 0 {
		goto aQ
	}
aR:
	hP = m.G1
	if hP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 28
	dc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	de = *(*int32)(unsafe.Add(a, uint32(B)+8))
	df = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hZ = *(*int64)(unsafe.Add(a, uint32(B)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	H = dd
	I = dh
	k = de
	bB = df
	bC = dg
	t = hZ
	goto w
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = i
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = w
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 28
	m.StepsLeft = b
	return 0
x:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	c = do
	goto y
z:
	dq = m.G0
	bD = dq - 32
	m.G0 = bD
	ak = base.B2i32(2 <= uint32(H))
	w = bD
	goto A
B:
	if ak != 0 {
		aL = H
		br = I
		bs = k
		bt = ak
		bz = t
		goto aD
	}
	al = base.B2i32(H == 0)
	r = 3
	goto C
D:
	if al != 0 {
		N = al
		O = I
		d = r
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	dt = base.B2i32(J == 2)
	if J == 2 {
		N = J
		O = dt
		d = r
		goto d
	}
	K = J
	L = base.B2i32(J&1 == 0)
	goto E
G:
	m.StepsLeft = b - 1
	dw = Fn2657(m, K)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		e = K
		f = L
		g = k
		h = r
		j = t
		i = 0
		goto a
	}
	bF = dw
	goto H
I:
	if s < 0 {
		cX = s
		bu = L
		bv = k
		bw = r
		bA = t
		goto aH
	}
	bG = base.B2i32(s == 0)
	if s == 0 {
		N = s
		O = bG
		d = r
		goto d
	}
	am = bG
	goto J
K:
	dA = m.G1
	if dA == 2 {
		goto aT
	}
	an = 10
	aQ = s
aU:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aV
	}
	bI = 0
aW:
	if base.B2i32(dH == 0)|base.B2i32(bI == 0) != 0 {
		goto aX
	}
	bJ = an
aY:
	dR = m.G1
	if dR == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bM = 1
	d1 = m.G1
	if d1 == bM {
		e = s
		f = am
		g = k
		h = r
		j = t
		i = bM
		goto a
	}
	ao = bL
	goto L
aT:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bH)))
	dG = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	an = dF
	aQ = dG
	goto aU
a0:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = an
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aQ
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	bL = 0
	goto k
aV:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bI = dO
	goto aW
aX:
	m.StepsLeft = b - 1
	dP = Fn2665(m, an, aQ)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a0
	}
	bJ = dP
	goto aY
aZ:
	bL = bJ
	goto k
M:
	bN = 0
	d3 = m.G1
	if d3 == 2 {
		goto a1
	}
	ap = 3
	aS = ao
	bO = bN
a2:
	eb = m.G1
	if eb == 2 {
		goto a3
	}
	bP = bN
a4:
	ei = m.G1
	if ei == 0 {
		goto a5
	}
	aT = bO
a6:
	ek = m.G1
	bQ = 0
	if base.B2i32(ek == bQ)|base.B2i32(bP == bQ) != 0 {
		goto a7
	}
	bR = ap
a8:
	en = m.G1
	if en == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ex = m.G1
	if ex == 1 {
		e = ao
		f = am
		g = k
		h = r
		j = t
		i = 2
		goto a
	}
	bT = bS
	goto N
a1:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ap = d8
	aS = d9
	bO = ea
	goto a2
ba:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ap
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 12
	bS = 0
	goto l
a3:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bP = eh
	goto a4
a5:
	ej = *(*int32)(unsafe.Add(a, _consts[62]))
	aT = ej
	goto a6
a7:
	m.StepsLeft = b - 1
	el = Fn3315(m, aT, ap, aS)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto ba
	}
	bR = el
	goto a8
a9:
	bS = bR
	goto l
O:
	m.StepsLeft = b - 1
	ez = Fn1043(m, k, 17209152)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		e = N
		f = O
		g = k
		h = d
		j = t
		i = 3
		goto a
	}
	l = ez
	goto P
Q:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l+28))))
	bV = base.B2i32(bU&14336 == 6144)
	if bU&14336 == 6144 {
		cY = bV
		cZ = l
		z = k
		c0 = d
		c7 = t
		goto aN
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(l)))
	aV = bV
	aN = h0
	goto R
S:
	m.StepsLeft = b - 1
	h1 = Fn4569(m, aN)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		e = aV
		f = l
		g = k
		h = d
		j = aN
		i = 4
		goto a
	}
	ai = h1
	goto T
U:
	aq = aV
	goto V
W:
	if aq != 0 {
		b9 = aq
		by = ai
		goto aa
	}
	aO = ai >> 1
	bW = base.B2i32(2147483647 < uint64(aO+1073741824))
	if bW != 0 {
		aW = bW
		aj = aO
		goto X
	}
	bX = 1
	P = base.I32_wrap_i64(aO)<<(uint(bX)%32) | bX
	u = aO
	goto j
Y:
	aX = 0
	eH = m.G1
	if eH == 2 {
		goto bb
	}
	A = aj
	bY = aX
	bZ = aX
bc:
	eO = m.G1
	if eO == 2 {
		goto bd
	}
	aZ = aX
be:
	eV = m.G1
	if eV == 0 {
		goto bf
	}
	ar = bY
	a0 = bZ
bg:
	eY = m.G1
	b1 = 0
	if base.B2i32(eY == b1)|base.B2i32(aZ == b1) != 0 {
		goto bh
	}
	n = ar
bi:
	e1 = m.G1
	if e1 == 0 {
		goto bj
	}
bk:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(aZ == 1) != 0 {
		goto bl
	}
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fh = m.G1
	if fh == 1 {
		e = aW
		f = l
		g = k
		h = d
		j = aj
		i = 5
		goto a
	}
	a3 = a2
	goto Z
bb:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(eL)))
	h2 = *(*int64)(unsafe.Add(a, uint32(aY)))
	eM = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	A = h2
	bY = eN
	bZ = eM
	goto bc
m:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = b8
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = A
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	a2 = 0
	goto f
bd:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aZ = eU
	goto be
bf:
	if !(uint64(A+1073741824) <= 2147483647) {
		eW = *(*int32)(unsafe.Add(a, _consts[3]))
		eX = *(*int32)(unsafe.Add(a, _consts[2]))
		ar = eX
		a0 = eW
		goto bg
	}
	b0 = 1
	a2 = base.I32_wrap_i64(A)<<(uint(b0)%32) | b0
	goto f
bh:
	m.StepsLeft = b - 1
	eZ = Fn1440(m, ar, a0, 10, 20)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		b7 = ar
		b8 = 0
		goto m
	}
	n = eZ
	goto bi
bj:
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e2&-253953 | 90112
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4765(m, n)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	e4 = m.G1
	if e4 == b2 {
		b7 = n
		b8 = b2
		goto m
	}
	goto bm
bn:
	c6 = A >> 63
	G = c6 ^ A - c6
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b3&16384 != 0 {
		goto bo
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int64)(unsafe.Add(a, uint32(e6))) = G
	if 4294967296 <= uint64(G) {
		goto bp
	}
	b6 = base.B2i32(base.I32_wrap_i64(G) != 0)
bq:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = b6
br:
	if A < 0 {
		goto bs
	}
bt:
	a2 = n
	goto f
bo:
	*(*int64)(unsafe.Add(a, uint32(n+8))) = G
	if base.I32_wrap_i64(G) != 0 {
		goto bu
	}
	b4 = 0
bv:
	if 4294967296 <= uint64(G) {
		goto bw
	}
	b5 = b4
bx:
	*(*int32)(unsafe.Add(a, uint32(n))) = b3&-229377 | b5
	goto br
bu:
	b4 = 32768
	goto bv
bw:
	b5 = 65536
	goto bx
bp:
	b6 = 2
	goto bq
bs:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e7 & -8193
	goto bt
ab:
	ca = b9
	goto ac
ad:
	as = 0
	fl = m.G1
	if fl == 2 {
		goto by
	}
	o = P
	C = d
	cb = as
	au = as
bz:
	fu = m.G1
	if fu == 2 {
		goto bA
	}
	av = as
bB:
	fB = m.G1
	if fB == 0 {
		goto bC
	}
	a4 = as
	Q = cb
bD:
	fD = m.G1
	if fD == 0 {
		goto bE
	}
	cf = a4
	D = au
bF:
	fE = m.G1
	if fE == 0 {
		goto bG
	}
bH:
	fG = m.G1
	cg = 0
	if base.B2i32(fG == cg)|base.B2i32(av == cg) != 0 {
		goto bI
	}
	a7 = D
bJ:
	fJ = m.G1
	if fJ == 0 {
		ax = o
		U = a7
		goto g
	}
	T = a7
h:
	fK = m.G1
	if fK == 0 {
		goto bK
	}
bL:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(av == 1) != 0 {
		goto bM
	}
	ch = T
bN:
	ax = o
	U = ch
g:
	fO = m.G1
	if fO == 0 {
		goto bO
	}
	ci = ax
	cj = U
bP:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(av == 2) != 0 {
		goto bQ
	}
bR:
	fR = m.G1
	if fR == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f1 = m.G1
	if f1 == 1 {
		e = P
		f = l
		g = k
		h = d
		j = u
		i = 6
		goto a
	}
	v = ck
	goto ae
by:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(at)))
	fr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(at)+12))
	o = fq
	C = fr
	cb = ft
	au = fs
	goto bz
i:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = bb
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a9
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = Q
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 16
	ck = 0
	goto n
bA:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	av = fA
	goto bB
bC:
	fC = m.G0
	cc = fC - 16
	m.G0 = cc
	a4 = base.B2i32(C&1 == 0)
	Q = cc
	goto bD
bE:
	if a4 != 0 {
		ce = au
		goto o
	}
	R = C >> 1
	if R == 0 {
		ci = o
		cj = au
		goto bP
	}
	a5 = 1
	if o&a5 == 0 {
		ce = a5
		goto o
	}
	a6 = o >> 1
	if base.B2i32(a6 == -1073741824)&base.B2i32(R == -1) != 0 {
		ax = a6
		U = a5
		goto g
	}
	S = base.I32_rem_s(a6, R)
	if 0 < R {
		goto bT
	}
	if S <= 0 {
		aw = S
		goto p
	}
bU:
	aw = S + R
p:
	cd = 1
	ax = aw
	U = aw<<(uint(cd)%32) | cd
	goto g
o:
	cf = base.B2i32(o == 0)
	D = ce
	goto bF
bT:
	if S < 0 {
		goto bU
	}
	aw = S
	goto p
bG:
	if cf != 0 {
		T = D
		goto h
	}
	if o&3 != 0 {
		T = D
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(o)))
	if fF&31 != 10 {
		T = D
		goto h
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	fH = Fn409(m, o, C)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		a9 = o
		ba = D
		bb = 0
		goto i
	}
	a7 = fH
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(Q))) = C
	goto bL
bM:
	a8 = 1
	m.StepsLeft = b - 1
	fM = Fn5050(m, o, 37, a8, Q)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == a8 {
		a9 = o
		ba = T
		bb = a8
		goto i
	}
	ch = fM
	goto bN
bO:
	m.G0 = Q + 16
	ck = U
	goto n
bQ:
	m.StepsLeft = b - 1
	Fn2632(m)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		a9 = ci
		ba = cj
		bb = 2
		goto i
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	az = 0
	f3 = m.G1
	if f3 == 2 {
		goto bV
	}
	W = v
	X = 1
	cl = az
	cm = az
	cn = az
bW:
	gd = m.G1
	if gd == 2 {
		goto bX
	}
	bc = az
bY:
	gk = m.G1
	if gk == 0 {
		goto bZ
	}
	aA = cl
	aB = cm
	Y = cn
b0:
	gm = m.G1
	if aB != 0 {
		goto b1
	}
	cp = 1
b2:
	if cp != 0 {
		goto b3
	}
	cu = aA
b4:
	gx = m.G1
	if gx == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gH = m.G1
	if gH == 1 {
		e = v
		f = l
		g = k
		h = d
		j = u
		i = 7
		goto a
	}
	aC = cy
	goto ag
bV:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 20
	f7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(V)))
	f9 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(V)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = f8
	X = gc
	cl = f9
	cm = ga
	cn = gb
	goto bW
r:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = cx
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = Y
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 20
	cy = 0
	goto q
bX:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bc = gj
	goto bY
bZ:
	gl = m.G0
	co = gl - 16
	m.G0 = co
	aA = 6
	aB = base.B2i32(W == X)
	Y = co
	goto b0
b1:
	cp = gm
	goto b2
b3:
	gn = m.G1
	cq = 0
	if base.B2i32(gn == cq)|base.B2i32(bc == cq) != 0 {
		goto b6
	}
	Z = aA
b7:
	gr = m.G1
	if gr != 0 {
		goto b8
	}
	bd = base.B2i32(Z != 10)
b9:
	gs = m.G1
	if gs == 0 {
		goto ca
	}
cb:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(bc == 1) != 0 {
		goto cc
	}
	cr = Z
cd:
	bf = cr
ce:
	gw = m.G1
	if gw != 0 {
		goto cf
	}
	if bf&-3 != 0 {
		goto cg
	}
	cs = 0
ch:
	ct = cs
ci:
	cu = ct
	goto b4
b6:
	m.StepsLeft = b - 1
	gp = Fn4917(m, W, X)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		cv = aA
		cw = aB
		cx = 0
		goto r
	}
	Z = gp
	goto b7
b8:
	bd = aB
	goto b9
ca:
	if bd != 0 {
		bf = Z
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	goto cb
cc:
	be = 1
	m.StepsLeft = b - 1
	gu = Fn5050(m, W, 140, be, Y)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == be {
		cv = Z
		cw = bd
		cx = be
		goto r
	}
	cr = gu
	goto cd
cf:
	ct = bf
	goto ci
cg:
	cs = 6
	goto ch
b5:
	m.G0 = Y + 16
	cy = cu
	goto q
ah:
	if aC != 0 {
		y = v
		af = aC
		E = d
		goto b
	}
	aD = base.B2i32(v&d&1 == 0)
	goto ai
aj:
	if aD != 0 {
		x = v
		cP = aD
		q = d
		goto an
	}
	cz = 1
	bg = d >> (uint(cz) % 32)
	aE = bg - v>>(uint(cz)%32)
	cA = 0
	cB = base.B2i32(aE+1073741824 < cA)
	if cB != cA {
		bh = cB
		aF = bg
		ab = aE
		goto ak
	}
	cC = 1
	y = aE<<(uint(cC)%32) | cC
	af = bg
	E = aE
	goto b
al:
	bi = 0
	gL = m.G1
	if gL == 2 {
		goto cj
	}
	ac = ab
	cD = bi
	cE = bi
ck:
	gT = m.G1
	if gT == 2 {
		goto cl
	}
	bk = bi
cm:
	g0 = m.G1
	if g0 == 0 {
		goto cn
	}
	aG = cD
	bl = cE
co:
	g3 = m.G1
	cF = 0
	if base.B2i32(g3 == cF)|base.B2i32(bk == cF) != 0 {
		goto cp
	}
	p = aG
cq:
	g6 = m.G1
	if g6 == 0 {
		goto cr
	}
cs:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(bk == 1) != 0 {
		goto ct
	}
cu:
	ha = m.G1
	if ha == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hl = m.G1
	if hl == 1 {
		e = bh
		f = l
		g = aF
		h = ab
		j = u
		i = 8
		goto a
	}
	bo = cO
	goto am
cj:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	gR = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ac = gQ
	cD = gS
	cE = gR
	goto ck
t:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = cN
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ac
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bl
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	cO = 0
	goto s
cl:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	bk = gZ
	goto cm
cn:
	g1 = *(*int32)(unsafe.Add(a, _consts[3]))
	g2 = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = g2
	bl = g1
	goto co
cp:
	m.StepsLeft = b - 1
	g4 = Fn1440(m, aG, bl, 10, 20)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		cM = aG
		cN = 0
		goto t
	}
	p = g4
	goto cq
cr:
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g7&-253953 | 57344
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn4765(m, p)
	a = m.M
	b = m.StepsLeft
	cG = 1
	g9 = m.G1
	if g9 == cG {
		cM = p
		cN = cG
		goto t
	}
	goto cu
cv:
	cH = ac >> 31
	cI = cH ^ ac - cH
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if bm&16384 != 0 {
		goto cw
	}
	hb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = cI
	cK = bm
	cL = 1
cx:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = cL
	if ac < 0 {
		goto cy
	}
cz:
	cO = p
	goto s
cw:
	cJ = bm&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	cK = cJ
	cL = cI
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(p))) = cK & -8193
	goto cz
ao:
	aH = cP
	goto ap
aq:
	if aH != 0 {
		ad = x
		ae = aH
		goto e
	}
	cQ = q & 3
	if cQ != 0 {
		ad = x
		ae = cQ
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	cS = base.B2i32(cR&31 != 10)
	if cR&31 != 10 {
		ad = x
		ae = cS
		goto e
	}
	aI = cS
	goto ar
as:
	m.StepsLeft = b - 1
	hq = Fn402(m, q, x)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		e = x
		f = l
		g = aI
		h = q
		j = u
		i = 9
		goto a
	}
	bp = hq
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ad
	aJ = w + 16
	goto av
aw:
	cT = 1
	m.StepsLeft = b - 1
	hv = Fn5050(m, q, 45, cT, aJ)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == cT {
		e = aJ
		f = l
		g = ae
		h = q
		j = u
		i = 10
		goto a
	}
	cU = hv
	goto ax
ay:
	hy = *(*int32)(unsafe.Add(a, _consts[63]))
	aK = hy
	goto az
aA:
	cV = 1
	m.StepsLeft = b - 1
	hA = Fn4642(m, aK, l, y, cV)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == cV {
		e = y
		f = l
		g = aK
		h = E
		j = u
		i = 11
		goto a
	}
	bq = hA
	goto aB
aC:
	m.G0 = w + 32
	m.StepsLeft = b
	return bq
aE:
	cW = 1
	m.StepsLeft = b - 1
	Fn4903(m, aL, 0, cW)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == cW {
		e = aL
		f = br
		g = bs
		h = bt
		j = bz
		i = 12
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	hH = *(*int32)(unsafe.Add(a, _consts[25]))
	aM = hH
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1016(m, aM, 16820706, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		e = aM
		f = bu
		g = bv
		h = bw
		j = bA
		i = 13
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	hM = *(*int32)(unsafe.Add(a, _consts[45]))
	if z == 0 {
		goto u
	}
	if z&3 != 0 {
		goto u
	}
	ag = z + 4
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c2 != 0 {
		goto cA
	}
cB:
	c5 = 0
cC:
	*(*int32)(unsafe.Add(a, uint32(w))) = c5
	bx = hM
	goto aP
u:
	switch z {
	case 0:
		ag = 17863916
		goto c
	default:
	case 2:
		goto cD
	case 6:
		goto cE
	}
	if z&1 != 0 {
		goto cF
	}
	c1 = 17865128
cG:
	ag = c1
	goto c
cE:
	ag = 17863912
	goto c
cD:
	ag = 17863908
	goto c
cF:
	c1 = 17863836
	goto cG
cA:
	ah = c2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if base.B2i32(ah&3 == 0)&base.B2i32(c3&8223 == 8194) != 0 {
		goto cI
	}
	if c3&31 != 28 {
		c5 = ah
		goto cC
	}
cI:
	c4 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if c4 != 0 {
		ah = c4
		goto cH
	}
	goto cB
aQ:
	m.StepsLeft = b - 1
	Fn1016(m, bx, 16922462, w)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		e = cY
		f = cZ
		g = z
		h = bx
		j = c7
		i = 14
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4647(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, eH, eI, eJ, eK, eL, p, eM, eN, eO, eP, eQ, eR, cK, J, K int32
	var cL, q, r, eS, eT, eU, eV, eW, eX, eY, A, eZ, e0, cM, aB, ar int32
	var e1, e2, bp, bq, e3, cN, br, e4, e5, e6, e7, e8, bs, e9, fa, cO int32
	var cP, fb, fc, fd, fe, ff, fg, fh, bt, fi, cQ, fj, fk, aR, bu, fl int32
	var cR, fm, fn, c, fo, fp, fq, cS, fr, fs, cT, cU, cV, ft, cW, fu int32
	var cX, cY, fv, fw, fx, fy, fz, fA, bv, fB, fC, fD, bw, fE, aS, fF int32
	var cZ, fG, c0, c1, c2, fH, c3, c4, c5, aT, fI, bx, fJ, fK, fL, fM int32
	var fN, by, fO, fP, c6, c7, fQ, fR, fS, fT, fU, fV, fW, bz, fX, c8 int32
	var fY, fZ, aU, bA, f0, c9, f1, f2, d, f3, f4, f5, da, f6, f7, db int32
	var dc, dd, f8, de, f9, df, dg, ga, gb, gc, gd, ge, gf, bB, gg, gh int32
	var gi, bC, dh, gj, bD, gk, di, dj, gl, dk, bE, s, gm, aV, gn, dl int32
	var dm, bF, gp, bG, gq, gr, gs, gt, gu, bH, gv, gw, dn, do, gx, gy int32
	var gz, gA, gB, gC, gD, bI, gE, dp, gF, gG, aW, bJ, gH, dq, gI, gJ int32
	var e, gK, gL, gM, dr, gN, gO, ds, dt, du, gP, dv, gQ, dw, dx, gR int32
	var gS, gT, gU, gV, gW, bK, gX, gY, gZ, bL, g0, bM, g1, dy, g2, dz int32
	var t, g3, aX, g4, bN, dA, B, aC, L, g5, g6, bO, g7, g8, g9, ha int32
	var hb, bP, hc, hd, he, aD, dB, dC, hf, hg, hh, hi, hj, hk, hl, bQ int32
	var hm, hn, ho, aY, bR, hp, dD, hq, hr, n, hs, ht, hu, dE, hv, hw int32
	var dF, dG, bS, dH, hx, dI, dJ, dK, dL, hy, hz, hA, hB, hC, hD, bT int32
	var hE, hF, hG, dM, hH, bU, hI, aZ, hJ, a0, dN, aE, a1, a2, a3, hK int32
	var bV, hL, hM, hN, hO, hP, a4, hQ, hR, hS, hT, o, N, dO, dP, hU int32
	var hV, hW, hX, hY, hZ, h0, aF, h1, h2, bW, a5, a6, h3, dQ, dR, dS int32
	var bX, h4, dT, h5, h6, bY, h7, u, a7, h8, aG, h9, ia, a8, ib, bZ int32
	var ic, id, b0, ie, ad, ig, ih, ii, b1, ij, ik, il, dU, b2, im, a9 int32
	var ba, bb, bc, in, io, ip, iq, ir, is, bd, it, iu, iv, dV, iw, dW int32
	var k, C, D, E, ix, iy, iz, iA, as, v, ae, iB, iC, iD, iE, f int32
	var dX, dY, g, b3, iF, b4, iG, iH, iI, iJ, iK, b5, iL, iM, iN, be int32
	var at, dZ, iO, iP, iQ, iR, iS, iT, iU, d0, iV, iW, d1, au, iX, d2 int32
	var iY, iZ, O, i0, d3, d4, i1, i2, b6, d5, bf, b7, aH, b8, d6, d7 int32
	var i3, b9, i4, d8, ca, i5, i6, i7, i8, i9, ja, cb, jb, jc, jd, d9 int32
	var je, bg, jf, bh, jg, aI, jh, ji, jj, jk, jl, F, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, aJ, cc, cd, ce, cf, cg, ea, ch, ci, jv, jw int32
	var jx, jy, jz, jA, jB, cj, jC, jD, ck, P, jE, eb, jF, jG, cl, jH int32
	var ec, ed, af, ee, cm, cn, co, jI, jJ, cp, cq, cr, bi, cs, ct, jK int32
	var jL, ef, jM, eg, jN, eh, ei, ej, ek, jO, jP, jQ, jR, jS, jT, G int32
	var jU, jV, jW, el, jX, w, jY, x, H, jZ, ag, ah, ai, aj, ak, j0 int32
	var cu, cv, cw, cx, cy, j1, em, j2, j3, j4, j5, j6, j7, j8, en, j9 int32
	var ka, kb, kc, kd, ke, kf, eo, kg, kh, cz, ki, ep, eq, kj, kk, kl int32
	var km, kn, ko, kp, er, kq, kr, ks, kt, ku, kv, kw, Q, R, S, T int32
	var U, V, kx, ky, kz, kA, kB, kC, y, kD, kE, kF int32
	var es, kG, kH, kI, kJ, av, z, et, eu, ev, ew, cA, bj, bk, aw, ax int64
	var aK, ex, bl, bm, aL, kK, al, ey, ay, bn, aM, cB, ez, W, aN, aO int64
	var kL, am, eA, az, cC, eB, eC, h, i, j, bo, aP, kM, an, eD, aA int64
	var cD, l, aQ, cE, eE, cF, eF, I, eG, ao, X, ap, aq, cG, cH, cI int64
	var cJ, Y, Z, aa, ab int64
	ac = 0
	es = 0
	eH = m.G1
	if eH == 2 {
		goto D
	}
	av = l0
	z = l1
	cK = ac
	J = ac
	K = ac
	cL = ac
	q = ac
	r = ac
	et = es
	eu = es
E:
	eS = m.G1
	if eS == 2 {
		goto F
	}
	A = ac
G:
	eZ = m.G1
	if eZ == 0 {
		goto H
	}
	aB = cK
	ar = cL
	cA = et
	bj = eu
I:
	e1 = m.G1
	if e1 == 0 {
		goto J
	}
	bl = av
	bq = aB
	bm = cA
	aL = bj
K:
	e3 = m.G1
	cN = 0
	if base.B2i32(e3 == cN)|base.B2i32(A == cN) != 0 {
		goto L
	}
	aS = bq
M:
	fF = m.G1
	if fF == 0 {
		goto N
	}
	bn = bl
	cZ = aS
	aM = bm
	cB = aL
O:
	fG = m.G1
	if fG == 0 {
		goto P
	}
	ez = bn
	c1 = cZ
Q:
	W = ez
	c2 = c1
	aN = aM
	aO = cB
R:
	fH = m.G1
	if fH == 0 {
		goto S
	}
	aT = c2
T:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(A == 1) != 0 {
		goto U
	}
	bD = J
V:
	gk = m.G1
	if gk == 0 {
		h = W
		bE = aT
		s = bD
		i = aN
		j = aO
		goto l
	}
	cC = W
	di = aT
	dj = bD
	eB = aN
	eC = aO
W:
	gl = m.G1
	if gl != 0 {
		goto X
	}
	dk = base.I32_wrap_i64(cC)
Y:
	h = cC
	bE = di
	s = dk
	i = eB
	j = eC
l:
	gm = m.G1
	if gm != 0 {
		goto Z
	}
	aV = base.B2i32(z&1 == 0)
aa:
	gn = m.G1
	if gn == 0 {
		goto ab
	}
	aP = z
	bF = aV
ac:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
	bM = bF
ae:
	g1 = m.G1
	if g1 == 0 {
		l = aP
		t = bM
		goto m
	}
	cD = aP
	dy = bM
af:
	g2 = m.G1
	if g2 != 0 {
		goto ag
	}
	dz = base.I32_wrap_i64(cD)
ah:
	l = cD
	t = dz
m:
	g3 = m.G1
	if g3 != 0 {
		goto ai
	}
	aX = base.B2i32(t&s&1 == 0)
aj:
	g4 = m.G1
	if g4 == 0 {
		goto ak
	}
	B = aX
	aC = q
	L = r
al:
	g5 = m.G1
	if g5 == 0 {
		goto am
	}
an:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(A == 3) != 0 {
		goto ao
	}
	bU = t
ap:
	hI = m.G1
	if hI == 0 {
		k = bU
		C = B
		D = aC
		E = L
		goto n
	}
	aZ = bU
o:
	hJ = m.G1
	if hJ == 0 {
		goto aq
	}
	aE = aZ
	a1 = B
	a2 = aC
	a3 = L
p:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(A == 4) != 0 {
		goto ar
	}
	dW = aE
as:
	k = dW
	C = a1
	D = a2
	E = a3
n:
	ix = m.G1
	if ix == 0 {
		goto at
	}
	v = k
	ae = s
au:
	iB = m.G1
	if iB == 0 {
		goto av
	}
	g = v
	b3 = ae
aw:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(A == 5) != 0 {
		goto ax
	}
	bg = b3
ay:
	jf = m.G1
	if jf == 0 {
		goto az
	}
	aQ = l
	bh = bg
aA:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(A == 6) != 0 {
		goto aB
	}
	w = bh
aC:
	jY = m.G1
	if jY == 0 {
		goto aD
	}
	I = aQ
	x = g
	H = w
a:
	jZ = m.G1
	if jZ != 0 {
		goto aE
	}
	eG = base.I64_extend_i32_u(x)
aF:
	ao = h
	X = eG
	ag = x
	ah = H
	ai = C
	aj = D
	ak = E
	ap = i
	aq = j
c:
	j0 = m.G1
	if j0 == 0 {
		goto aG
	}
	cG = ao
	cH = X
	cu = ag
	cv = ah
	cw = ai
	cx = aj
	cy = ak
	cI = ap
	cJ = aq
q:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(A == 7) != 0 {
		goto aH
	}
aI:
	kw = m.G1
	if kw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 56
	eL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eL)))
	kG = *(*int64)(unsafe.Add(a, uint32(p)))
	eM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	kH = *(*int64)(unsafe.Add(a, uint32(p)+24))
	eO = *(*int32)(unsafe.Add(a, uint32(p)+32))
	eP = *(*int32)(unsafe.Add(a, uint32(p)+36))
	kI = *(*int64)(unsafe.Add(a, uint32(p)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+52))
	kJ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	av = kG
	z = kJ
	cK = eM
	J = eN
	K = eO
	cL = eP
	q = eQ
	r = eR
	et = kH
	eu = kI
	goto E
b:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = V
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int64)(unsafe.Add(a, uint32(y))) = Y
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = R
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = ar
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = U
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 56
	m.StepsLeft = b
	return 0
F:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	A = eY
	goto G
H:
	e0 = m.G0
	cM = e0 - 16
	m.G0 = cM
	ev = av & 1
	ew = ev & z
	aB = base.B2i32(ew == 0)
	ar = cM
	cA = ev
	bj = ew
	goto I
J:
	if aB != 0 {
		bn = av
		cZ = aB
		aM = cA
		cB = bj
		goto O
	}
	bk = z >> 1
	if bk == 0 {
		cG = av
		cH = z
		cu = aB
		cv = J
		cw = K
		cx = q
		cy = r
		cI = bk
		cJ = bj
		goto q
	}
	aw = av >> 1
	ax = base.I64_div_s(aw, bk)
	aK = ax * bk
	e2 = base.B2i32(aw != aK)
	if aw != aK {
		W = aw
		c2 = e2
		aN = aK
		aO = ax
		goto R
	}
	bp = base.B2i32(ax == 4611686018427387904)
	if bp != 0 {
		bl = aw
		bq = bp
		bm = aK
		aL = ax
		goto K
	}
	ex = 1
	ao = aw
	X = ax<<(uint(ex)%64) | ex
	ag = bp
	ah = J
	ai = K
	aj = q
	ak = r
	ap = aK
	aq = ax
	goto c
L:
	br = 0
	e4 = m.G1
	if e4 == 2 {
		goto aK
	}
	al = aL
	cO = br
	cP = br
aL:
	fb = m.G1
	if fb == 2 {
		goto aM
	}
	bt = br
aN:
	fi = m.G1
	if fi == 0 {
		goto aO
	}
	aR = cO
	bu = cP
aP:
	fl = m.G1
	cR = 0
	if base.B2i32(fl == cR)|base.B2i32(bt == cR) != 0 {
		goto aQ
	}
	c = aR
aR:
	fo = m.G1
	if fo == 0 {
		goto aS
	}
aT:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(bt == 1) != 0 {
		goto aU
	}
aV:
	fs = m.G1
	if fs == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fE = m.G1
	if fE == 1 {
		Y = bl
		Z = z
		Q = bq
		R = J
		S = K
		T = q
		U = r
		aa = bm
		ab = aL
		V = 0
		goto b
	}
	aS = bw
	goto M
aK:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(e8)))
	kK = *(*int64)(unsafe.Add(a, uint32(bs)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	al = kK
	cO = fa
	cP = e9
	goto aL
r:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cY
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = al
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bu
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 16
	bw = 0
	goto f
aM:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bt = fh
	goto aN
aO:
	if !(uint64(al+1073741824) <= 2147483647) {
		fj = *(*int32)(unsafe.Add(a, _consts[3]))
		fk = *(*int32)(unsafe.Add(a, _consts[2]))
		aR = fk
		bu = fj
		goto aP
	}
	cQ = 1
	bw = base.I32_wrap_i64(al)<<(uint(cQ)%32) | cQ
	goto f
aQ:
	m.StepsLeft = b - 1
	fm = Fn1440(m, aR, bu, 10, 20)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		cX = aR
		cY = 0
		goto r
	}
	c = fm
	goto aR
aS:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fp&-253953 | 90112
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4765(m, c)
	a = m.M
	b = m.StepsLeft
	cS = 1
	fr = m.G1
	if fr == cS {
		cX = c
		cY = cS
		goto r
	}
	goto aV
aW:
	ey = al >> 63
	ay = ey ^ al - ey
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT&16384 != 0 {
		goto aX
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(ft))) = ay
	if 4294967296 <= uint64(ay) {
		goto aY
	}
	cW = base.B2i32(base.I32_wrap_i64(ay) != 0)
aZ:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = cW
a0:
	if al < 0 {
		goto a1
	}
a2:
	bw = c
	goto f
aX:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = ay
	if base.I32_wrap_i64(ay) != 0 {
		goto a3
	}
	cU = 0
a4:
	if 4294967296 <= uint64(ay) {
		goto a5
	}
	cV = cU
a6:
	*(*int32)(unsafe.Add(a, uint32(c))) = cT&-229377 | cV
	goto a0
a3:
	cU = 32768
	goto a4
a5:
	cV = 65536
	goto a6
aY:
	cW = 2
	goto aZ
a1:
	fu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fu & -8193
	goto a2
N:
	ao = bl
	X = base.I64_extend_i32_u(aS)
	ag = aS
	ah = J
	ai = K
	aj = q
	ak = r
	ap = bm
	aq = aL
	goto c
P:
	c0 = base.B2i32(aM == 0)
	if aM == 0 {
		cC = bn
		di = c0
		dj = J
		eB = aM
		eC = cB
		goto W
	}
	ez = bn >> 1
	c1 = c0
	goto Q
S:
	c3 = base.B2i32(2147483647 < uint64(W+1073741824))
	if c3 != 0 {
		aT = c3
		goto T
	}
	c4 = 1
	c5 = base.I32_wrap_i64(W) << (uint(c4) % 32)
	h = W
	bE = c5
	s = c5 | c4
	i = aN
	j = aO
	goto l
U:
	bx = 0
	fJ = m.G1
	if fJ == 2 {
		goto a7
	}
	am = W
	c6 = bx
	c7 = bx
a8:
	fQ = m.G1
	if fQ == 2 {
		goto a9
	}
	bz = bx
ba:
	fX = m.G1
	if fX == 0 {
		goto bb
	}
	aU = c6
	bA = c7
bc:
	f0 = m.G1
	c9 = 0
	if base.B2i32(f0 == c9)|base.B2i32(bz == c9) != 0 {
		goto bd
	}
	d = aU
be:
	f3 = m.G1
	if f3 == 0 {
		goto bf
	}
bg:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(bz == 1) != 0 {
		goto bh
	}
bi:
	f7 = m.G1
	if f7 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = 1
	gj = m.G1
	if gj == dh {
		Y = W
		Z = z
		Q = aT
		R = J
		S = K
		T = q
		U = r
		aa = aN
		ab = aO
		V = dh
		goto b
	}
	bD = bC
	goto V
a7:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fN)))
	kL = *(*int64)(unsafe.Add(a, uint32(by)))
	fO = *(*int32)(unsafe.Add(a, uint32(by)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(by)+8))
	am = kL
	c6 = fP
	c7 = fO
	goto a8
s:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = dg
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = am
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = bA
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 16
	bC = 0
	goto g
a9:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	bz = fW
	goto ba
bb:
	if !(uint64(am+1073741824) <= 2147483647) {
		fY = *(*int32)(unsafe.Add(a, _consts[3]))
		fZ = *(*int32)(unsafe.Add(a, _consts[2]))
		aU = fZ
		bA = fY
		goto bc
	}
	c8 = 1
	bC = base.I32_wrap_i64(am)<<(uint(c8)%32) | c8
	goto g
bd:
	m.StepsLeft = b - 1
	f1 = Fn1440(m, aU, bA, 10, 20)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		df = aU
		dg = 0
		goto s
	}
	d = f1
	goto be
bf:
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f4&-253953 | 90112
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	da = 1
	f6 = m.G1
	if f6 == da {
		df = d
		dg = da
		goto s
	}
	goto bi
bj:
	eA = am >> 63
	az = eA ^ am - eA
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if db&16384 != 0 {
		goto bk
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(f8))) = az
	if 4294967296 <= uint64(az) {
		goto bl
	}
	de = base.B2i32(base.I32_wrap_i64(az) != 0)
bm:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = de
bn:
	if am < 0 {
		goto bo
	}
bp:
	bC = d
	goto g
bk:
	*(*int64)(unsafe.Add(a, uint32(d+8))) = az
	if base.I32_wrap_i64(az) != 0 {
		goto bq
	}
	dc = 0
br:
	if 4294967296 <= uint64(az) {
		goto bs
	}
	dd = dc
bt:
	*(*int32)(unsafe.Add(a, uint32(d))) = db&-229377 | dd
	goto bn
bq:
	dc = 32768
	goto br
bs:
	dd = 65536
	goto bt
bl:
	de = 2
	goto bm
bo:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f9 & -8193
	goto bp
X:
	dk = dj
	goto Y
Z:
	aV = bE
	goto aa
ab:
	if aV != 0 {
		cD = z
		dy = aV
		goto af
	}
	bo = z >> 1
	dl = base.B2i32(2147483647 < uint64(bo+1073741824))
	if dl != 0 {
		aP = bo
		bF = dl
		goto ac
	}
	dm = 1
	l = bo
	t = base.I32_wrap_i64(bo)<<(uint(dm)%32) | dm
	goto m
ad:
	bG = 0
	gq = m.G1
	if gq == 2 {
		goto bu
	}
	an = aP
	dn = bG
	do = bG
bv:
	gx = m.G1
	if gx == 2 {
		goto bw
	}
	bI = bG
bx:
	gE = m.G1
	if gE == 0 {
		goto by
	}
	aW = dn
	bJ = do
bz:
	gH = m.G1
	dq = 0
	if base.B2i32(gH == dq)|base.B2i32(bI == dq) != 0 {
		goto bA
	}
	e = aW
bB:
	gK = m.G1
	if gK == 0 {
		goto bC
	}
bD:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(bI == 1) != 0 {
		goto bE
	}
bF:
	gO = m.G1
	if gO == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g0 = m.G1
	if g0 == 1 {
		Y = h
		Z = aP
		Q = bF
		R = s
		S = K
		T = q
		U = r
		aa = i
		ab = j
		V = 2
		goto b
	}
	bM = bL
	goto ae
bu:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 16
	gu = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gu)))
	kM = *(*int64)(unsafe.Add(a, uint32(bH)))
	gv = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	an = kM
	dn = gw
	do = gv
	goto bv
t:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = dx
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = an
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = bJ
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 16
	bL = 0
	goto h
bw:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	bI = gD
	goto bx
by:
	if !(uint64(an+1073741824) <= 2147483647) {
		gF = *(*int32)(unsafe.Add(a, _consts[3]))
		gG = *(*int32)(unsafe.Add(a, _consts[2]))
		aW = gG
		bJ = gF
		goto bz
	}
	dp = 1
	bL = base.I32_wrap_i64(an)<<(uint(dp)%32) | dp
	goto h
bA:
	m.StepsLeft = b - 1
	gI = Fn1440(m, aW, bJ, 10, 20)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		dw = aW
		dx = 0
		goto t
	}
	e = gI
	goto bB
bC:
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gL&-253953 | 90112
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gN = m.G1
	if gN == dr {
		dw = e
		dx = dr
		goto t
	}
	goto bF
bG:
	eD = an >> 63
	aA = eD ^ an - eD
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if ds&16384 != 0 {
		goto bH
	}
	gP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(gP))) = aA
	if 4294967296 <= uint64(aA) {
		goto bI
	}
	dv = base.B2i32(base.I32_wrap_i64(aA) != 0)
bJ:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = dv
bK:
	if an < 0 {
		goto bL
	}
bM:
	bL = e
	goto h
bH:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = aA
	if base.I32_wrap_i64(aA) != 0 {
		goto bN
	}
	dt = 0
bO:
	if 4294967296 <= uint64(aA) {
		goto bP
	}
	du = dt
bQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = ds&-229377 | du
	goto bK
bN:
	dt = 32768
	goto bO
bP:
	du = 65536
	goto bQ
bI:
	dv = 2
	goto bJ
bL:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gQ & -8193
	goto bM
ag:
	dz = dy
	goto ah
ai:
	aX = K
	goto aj
ak:
	if aX != 0 {
		aE = t
		a1 = aX
		a2 = q
		a3 = r
		goto p
	}
	bN = t >> 1
	if bN == 0 {
		cG = h
		cH = l
		cu = t
		cv = s
		cw = bN
		cx = q
		cy = r
		cI = i
		cJ = j
		goto q
	}
	dA = s >> 1
	B = bN
	aC = base.B2i32(dA != -1073741824)
	L = dA
	goto al
am:
	if aC != 0 {
		aZ = t
		goto o
	}
	if B != -1 {
		aZ = t
		goto o
	}
	goto an
ao:
	bO = 0
	g7 = m.G1
	if g7 == 2 {
		goto bR
	}
	aD = 1073741824
	dB = bO
	dC = bO
bS:
	hf = m.G1
	if hf == 2 {
		goto bT
	}
	bQ = bO
bU:
	hm = m.G1
	if hm == 0 {
		goto bV
	}
	aY = dB
	bR = dC
bW:
	hp = m.G1
	dD = 0
	if base.B2i32(hp == dD)|base.B2i32(bQ == dD) != 0 {
		goto bX
	}
	n = aY
bY:
	hs = m.G1
	if hs == 0 {
		goto bZ
	}
b0:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bQ == 1) != 0 {
		goto b1
	}
b2:
	hw = m.G1
	if hw == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hH = m.G1
	if hH == 1 {
		Y = h
		Z = l
		Q = t
		R = s
		S = B
		T = aC
		U = L
		aa = i
		ab = j
		V = 3
		goto b
	}
	bU = dM
	goto ap
bR:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 12
	hb = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	hd = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	he = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aD = hc
	dB = he
	dC = hd
	goto bS
v:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dL
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aD
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = bR
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	dM = 0
	goto u
bT:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	bQ = hl
	goto bU
bV:
	hn = *(*int32)(unsafe.Add(a, _consts[3]))
	ho = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = ho
	bR = hn
	goto bW
bX:
	m.StepsLeft = b - 1
	hq = Fn1440(m, aY, bR, 10, 20)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		dK = aY
		dL = 0
		goto v
	}
	n = hq
	goto bY
bZ:
	ht = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ht&-253953 | 57344
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4765(m, n)
	a = m.M
	b = m.StepsLeft
	dE = 1
	hv = m.G1
	if hv == dE {
		dK = n
		dL = dE
		goto v
	}
	goto b2
b3:
	dF = aD >> 31
	dG = dF ^ aD - dF
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if bS&16384 != 0 {
		goto b4
	}
	hx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = dG
	dI = bS
	dJ = 1
b5:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = dJ
	if aD < 0 {
		goto b6
	}
b7:
	dM = n
	goto u
b4:
	dH = bS&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	dI = dH
	dJ = dG
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(n))) = dI & -8193
	goto b7
aq:
	a0 = base.I32_div_s(L, B)
	if L != a0*B {
		aE = aZ
		a1 = B
		a2 = a0
		a3 = L
		goto p
	}
	dN = 1
	k = a0<<(uint(dN)%32) | dN
	C = B
	D = a0
	E = L
	goto n
ar:
	bV = 0
	hL = m.G1
	if hL == 2 {
		goto b8
	}
	o = s
	N = aE
	dO = bV
	dP = bV
b9:
	hU = m.G1
	if hU == 2 {
		goto ca
	}
	aF = bV
cb:
	h1 = m.G1
	if h1 == 0 {
		goto cc
	}
	a5 = dO
	a6 = dP
cd:
	h3 = m.G1
	if h3 == 0 {
		goto ce
	}
	bX = a5
cf:
	h4 = m.G1
	dT = 0
	if base.B2i32(h4 == dT)|base.B2i32(aF == dT) != 0 {
		goto cg
	}
	bY = N
ch:
	h7 = m.G1
	if h7 == 0 {
		b2 = bY
		goto w
	}
	u = bY
	a7 = bX
i:
	h8 = m.G1
	if h8 != 0 {
		goto ci
	}
	aG = base.B2i32(u == 0)
cj:
	h9 = m.G1
	if h9 == 0 {
		goto ck
	}
	a8 = u
cl:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(aF == 1) != 0 {
		goto cm
	}
	b0 = a8
cn:
	ie = m.G1
	if ie == 0 {
		b2 = b0
		goto w
	}
	ad = b0
j:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(aF == 2) != 0 {
		goto co
	}
	b1 = o
cp:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(aF == 3) != 0 {
		goto cq
	}
	dU = ad
cr:
	b2 = dU
w:
	im = m.G1
	if im == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iw = m.G1
	if iw == 1 {
		Y = h
		Z = l
		Q = aE
		R = s
		S = a1
		T = a2
		U = a3
		aa = i
		ab = j
		V = 4
		goto b
	}
	dW = dV
	goto as
b8:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 16
	hP = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	hR = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	o = hQ
	N = hT
	dO = hR
	dP = hS
	goto b9
d:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = bc
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = a6
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 16
	dV = 0
	goto x
ca:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	aF = h0
	goto cb
cc:
	h2 = m.G0
	bW = h2 - 16
	m.G0 = bW
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = N
	a5 = base.B2i32(o == 0)
	a6 = bW
	goto cd
ce:
	if a5 != 0 {
		u = N
		a7 = a5
		goto i
	}
	dQ = o & 3
	if dQ != 0 {
		u = N
		a7 = dQ
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	dS = base.B2i32(dR&31 != 14)
	if dR&31 != 14 {
		u = N
		a7 = dS
		goto i
	}
	bX = dS
	goto cf
cg:
	m.StepsLeft = b - 1
	h5 = Fn541(m, o, N)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		a9 = o
		ba = N
		bb = bX
		bc = 0
		goto d
	}
	bY = h5
	goto ch
ci:
	aG = a7
	goto cj
ck:
	if aG != 0 {
		ad = u
		goto j
	}
	if u&3 != 0 {
		ad = u
		goto j
	}
	ia = *(*int32)(unsafe.Add(a, uint32(u)))
	if ia&31 != 4 {
		ad = u
		goto j
	}
	a8 = a6 + 12
	goto cl
cm:
	bZ = 1
	m.StepsLeft = b - 1
	ic = Fn5004(m, o, 3601, bZ, a8)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == bZ {
		a9 = o
		ba = a8
		bb = aG
		bc = bZ
		goto d
	}
	b0 = ic
	goto cn
co:
	m.StepsLeft = b - 1
	ih = Fn2841(m, o, 15, 16825616, 16812520)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		a9 = o
		ba = ad
		bb = aG
		bc = 2
		goto d
	}
	b1 = ih
	goto cp
cq:
	m.StepsLeft = b - 1
	ik = Fn3324(m, b1, ad)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		a9 = b1
		ba = ad
		bb = aG
		bc = 3
		goto d
	}
	dU = ik
	goto cr
cs:
	m.G0 = a6 + 16
	dV = b2
	goto x
at:
	if k == 0 {
		as = k
		goto e
	}
	if k&3 != 0 {
		as = k
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	if iy&31 != 15 {
		as = k
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if iz != 3 {
		as = k
		goto e
	}
	iA = *(*int32)(unsafe.Add(a, uint32(k+8)))
	as = iA
e:
	v = as
	ae = base.B2i32(as == 0)
	goto au
av:
	if ae != 0 {
		f = v
		goto k
	}
	if v&3 != 0 {
		f = v
		goto k
	}
	iC = *(*int32)(unsafe.Add(a, uint32(v)))
	if iC&31 != 15 {
		f = v
		goto k
	}
	iD = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if iD != 3 {
		I = l
		x = v
		H = ae
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(v+8)))
	f = iE
k:
	if f&1 != 0 {
		goto ct
	}
	if f == 0 {
		I = l
		x = f
		H = ae
		goto a
	}
	if f&2 != 0 {
		I = l
		x = f
		H = ae
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = base.B2i32(dX&31 != 10)
	if dX&31 != 10 {
		I = l
		x = f
		H = dY
		goto a
	}
	g = f
	b3 = dY
	goto aw
ct:
	ao = h
	X = base.I64_extend_i32_s(f)
	ag = f
	ah = ae
	ai = C
	aj = D
	ak = E
	ap = i
	aq = j
	goto c
ax:
	b4 = 0
	iG = m.G1
	if iG == 2 {
		goto cu
	}
	be = g
	at = b4
	dZ = b4
cv:
	iO = m.G1
	if iO == 2 {
		goto cw
	}
	d0 = b4
cx:
	iV = m.G1
	if iV == 0 {
		goto cy
	}
	au = dZ
cz:
	iX = m.G1
	d2 = 0
	if base.B2i32(iX == d2)|base.B2i32(d0 == d2) != 0 {
		goto cA
	}
	O = be
cB:
	i0 = m.G1
	if i0 == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	je = m.G1
	if je == 1 {
		Y = h
		Z = l
		Q = g
		R = b3
		S = C
		T = D
		U = E
		aa = i
		ab = j
		V = 5
		goto b
	}
	bg = d9
	goto ay
cu:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 12
	iK = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(b5)))
	iM = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	be = iL
	at = iN
	dZ = iM
	goto cv
cD:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = be
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = au
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 12
	d9 = 0
	goto y
cw:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	d0 = iU
	goto cx
cy:
	iW = m.G0
	d1 = iW - 16
	m.G0 = d1
	au = d1
	goto cz
cA:
	m.StepsLeft = b - 1
	iY = Fn2849(m, be)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		goto cD
	}
	O = iY
	goto cB
cC:
	if O&1 != 0 {
		goto cE
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if d4&16384 == 0 {
		goto cF
	}
	b6 = O + 8
	d5 = int32(uint32(d4)>>15) & 7
cG:
	bf = b6
	b7 = d5<<2 + b6
cH:
	aH = b7
	b8 = bf - b7
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aH) <= uint32(bf) {
		goto cJ
	}
	d6 = 4
	d7 = aH - d6
	i3 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if i3 == 0 {
		aH = d7
		b8 = b8 + d6
		goto cI
	}
cJ:
	if aH == bf {
		goto cK
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aH-4)))
	d8 = base.I32_clz(i4)
	if at != 0 {
		goto cL
	}
cM:
	ca = 0 - (b8 + int32(uint32(d8)>>3))
z:
	m.G0 = au + 16
	d9 = ca
	goto y
cE:
	d3 = O >> 31
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = O>>1 ^ d3 - d3
	bf = au + 12
	b7 = au + 16
	goto cH
cF:
	i1 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	i2 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	b6 = i1
	d5 = i2
	goto cG
cK:
	b9 = 0
	if at == b9 {
		ca = b9
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	ca = b9
	goto z
cL:
	*(*int32)(unsafe.Add(a, uint32(at))) = d8 & 7
	goto cM
az:
	if 8 < uint32(bg) {
		I = l
		x = g
		H = bg
		goto a
	}
	aQ = 1
	bh = ar + 8
	goto aA
aB:
	aI = 0
	jh = m.G1
	if jh == 2 {
		goto cN
	}
	aJ = g
	cc = bh
	cd = 1
	ce = 8
	cf = aI
	cg = 64
	ea = aI
	ch = aI
	ci = aI
cO:
	jv = m.G1
	if jv == 2 {
		goto cP
	}
	cj = aI
cQ:
	jC = m.G1
	if jC == 0 {
		goto cR
	}
	P = ea
cS:
	jE = m.G1
	eb = 0
	if base.B2i32(jE == eb)|base.B2i32(cj == eb) != 0 {
		goto cT
	}
	cl = aJ
cU:
	jH = m.G1
	if jH == 0 {
		goto cV
	}
	bi = cl
	cs = ch
	ct = ci
cW:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(cj == 1) != 0 {
		goto cX
	}
	eg = bi
cY:
	jN = m.G1
	if jN == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jX = m.G1
	if jX == 1 {
		Y = h
		Z = aQ
		Q = g
		R = bh
		S = C
		T = D
		U = E
		aa = i
		ab = j
		V = 6
		goto b
	}
	w = el
	goto aC
cN:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 36
	jl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(F)))
	jn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(F)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(F)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(F)+24))
	js = *(*int32)(unsafe.Add(a, uint32(F)+28))
	jt = *(*int32)(unsafe.Add(a, uint32(F)+32))
	ju = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aJ = jm
	cc = ju
	cd = jn
	ce = jo
	cf = jp
	cg = jq
	ea = jr
	ch = js
	ci = jt
	goto cO
B:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = ek
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(G))) = eh
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ei
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = ej
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 36
	el = 0
	goto A
cP:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	cj = jB
	goto cQ
cR:
	jD = m.G0
	ck = jD - 16
	m.G0 = ck
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aJ
	P = ck
	goto cS
cT:
	m.StepsLeft = b - 1
	jF = Fn2849(m, aJ)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		eh = aJ
		ei = ch
		ej = ci
		ek = 0
		goto B
	}
	cl = jF
	goto cU
cV:
	ec = P + 12
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(ec))) = cl
	ed = 1
	af = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if af&ed != 0 {
		goto c0
	}
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if cn&8192 != 0 {
		goto c1
	}
	co = -1
c2:
	if cn&16384 == 0 {
		goto c3
	}
	cp = int32(uint32(cn)>>15) & 7
	cq = co
	cr = af + 8
C:
	bi = cr
	cs = cp
	ct = cq
	goto cW
c0:
	ee = 1
	cm = af >> 31
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = af>>(uint(ee)%32) ^ cm - cm
	cp = ed
	cq = cm | ee
	cr = P + 8
	goto C
c1:
	co = 1
	goto c2
c3:
	jI = *(*int32)(unsafe.Add(a, uint32(af+8)))
	jJ = *(*int32)(unsafe.Add(a, uint32(af+12)))
	cp = jI
	cq = co
	cr = jJ
	goto C
cX:
	m.StepsLeft = b - 1
	jL = Fn362(m, ct, bi, cs, cc, cd, ce, cf, cg)
	a = m.M
	b = m.StepsLeft
	ef = 1
	jM = m.G1
	if jM == ef {
		eh = bi
		ei = cs
		ej = ct
		ek = ef
		goto B
	}
	eg = jL
	goto cY
cZ:
	m.G0 = P + 16
	el = eg
	goto A
aD:
	switch w + 1 {
	case 0:
		goto c4
	case 1:
		ao = h
		X = aQ
		ag = g
		ah = w
		ai = C
		aj = D
		ak = E
		ap = i
		aq = j
		goto c
	default:
	}
	if w != 1 {
		I = aQ
		x = g
		H = w
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if 4611686018427387903 < uint64(cF) {
		I = cF
		x = g
		H = w
		goto a
	}
	eF = 1
	ao = h
	X = cF<<(uint(eF)%64) | eF
	ag = g
	ah = w
	ai = C
	aj = D
	ak = E
	ap = i
	aq = j
	goto c
c4:
	cE = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if 4611686018427387904 < uint64(cE) {
		I = cE
		x = g
		H = w
		goto a
	}
	eE = 1
	ao = h
	X = eE - cE<<(uint(eE)%64)
	ag = g
	ah = w
	ai = C
	aj = D
	ak = E
	ap = i
	aq = j
	goto c
aE:
	eG = I
	goto aF
aG:
	m.G0 = ar + 16
	m.StepsLeft = b
	return X
aH:
	em = 0
	j2 = m.G1
	if j2 == 2 {
		goto c5
	}
	en = em
c6:
	j9 = m.G1
	if j9 == 2 {
		goto c7
	}
	eo = em
c8:
	kg = m.G1
	if kg == 0 {
		goto c9
	}
	cz = en
da:
	ki = m.G1
	ep = 0
	if base.B2i32(ki == ep)|base.B2i32(eo == ep) != 0 {
		goto db
	}
dc:
	kk = m.G1
	if kk == 0 {
		goto dd
	}
de:
	kv = m.G1
	if kv == 1 {
		Y = cG
		Z = cH
		Q = cu
		R = cv
		S = cw
		T = cx
		U = cy
		aa = cI
		ab = cJ
		V = 7
		goto b
	}
	goto aI
c5:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	en = j8
	goto c6
df:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eq
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	er = 4
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + er
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = cz
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + er
	goto de
c7:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	eo = kf
	goto c8
c9:
	kh = *(*int32)(unsafe.Add(a, _consts[7]))
	cz = kh
	goto da
db:
	eq = 0
	m.StepsLeft = b - 1
	Fn1016(m, cz, 16891770, eq)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		goto df
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4668(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, aV, aW, aX, aY, y, aZ, a0, a1, a2, c, aj, ak, al, a3 int32
	var a4, a5, a6, a7, a8, a9, d, ba, bb, am, an, k, q, o, bc, p int32
	var ao, ap, bd, aq, ar, e, R, be, as, z, bf, at, au, av, A, bg int32
	var aw, ax, bh, bi, S, bj, l, B, bk, C, bl, T, bm, bn, D, bo int32
	var ay, bp, bq, az, U, E, br, bs, aA, f, aB, bt, r, bu, aC, F int32
	var bv, aD, aE, aF, G, bw, bx, by, V, bz, n, s, bA, bB, aG, bC int32
	var bD, H, bE, bF, bG, aH, W, I, bH, aI, aJ, aK, X, bI, aL, t int32
	var J, bJ, aM, bK, bL, bM, aN, aO, bN, aP, Y, Z, bO, bP, K, bQ int32
	var bR, bS, aQ, aa, ab, bT, bU, L, bV, bW, bX, aR, ac, ad, bY, bZ int32
	var N, b0, b1, b2, aS, ae, af, b3, b4, O, b5, b6, b7, aT, ag, ah int32
	var b8, b9, P, ca, cb, cc, u, v, w, cd, ce, ai, cf, cg, ch, g int32
	var h, i, j, ci, cj, ck, cl, cm, cn, Q, co, cp, cq int32
	x = 0
	aU = m.G1
	if aU == 2 {
		goto e
	}
	c = l0
	aj = x
	ak = x
	al = x
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	d = x
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	k = aj
	q = ak
	o = al
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	e = k
	R = q
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	z = R
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	A = z
p:
	bg = m.G1
	aw = 0
	if base.B2i32(bg == aw)|base.B2i32(d == aw) != 0 {
		goto q
	}
	S = e
r:
	bj = m.G1
	if bj == 0 {
		U = A
		E = S >> 1
		goto s
	}
	l = S
	B = A
c:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	C = B
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	D = C
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	az = l
y:
	U = D
	E = az
s:
	br = m.G1
	if br == 0 {
		goto z
	}
	aA = E
A:
	f = aA
	aB = U
B:
	bt = m.G1
	if bt != 0 {
		goto C
	}
	r = base.B2i32(f&1 == 0)
D:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	F = r
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	G = F
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	V = f
J:
	bz = m.G1
	if bz == 0 {
		W = G
		I = V >> 1
		goto K
	}
	n = V
	s = G
d:
	bA = m.G1
	if bA == 0 {
		goto L
	}
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	H = s
O:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
	aH = n
Q:
	W = H
	I = aH
K:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	aJ = I
S:
	aK = aJ
	X = W
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	t = c
	J = aK
V:
	bJ = m.G1
	if t != 0 {
		goto W
	}
	aM = 1
X:
	if aM != 0 {
		goto Y
	}
	aO = t
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	aP = aO
	Y = J
	Z = X
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	K = aP
ad:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	aQ = K
	aa = Y
	ab = Z
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	L = aQ
aj:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	aR = L
	ac = aa
	ad = ab
an:
	bY = m.G1
	if bY == 0 {
		goto ao
	}
	N = aR
ap:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 9) != 0 {
		goto aq
	}
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	aS = N
	ae = ac
	af = ad
at:
	b3 = m.G1
	if b3 == 0 {
		goto au
	}
	O = aS
av:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 10) != 0 {
		goto aw
	}
ax:
	b7 = m.G1
	if b7 == 0 {
		goto ay
	}
	aT = O
	ag = ae
	ah = af
az:
	b8 = m.G1
	if b8 == 0 {
		goto aA
	}
	P = aT
aB:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
aD:
	cc = m.G1
	if cc == 0 {
		goto aE
	}
	u = P
	v = ag
	w = ah
b:
	cd = m.G1
	if cd == 0 {
		goto aF
	}
	ai = u
aG:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 12) != 0 {
		goto aH
	}
aI:
	ch = m.G1
	if ch == 0 {
		goto aJ
	}
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aZ
	aj = a2
	ak = a0
	al = a1
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = j
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = o
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	m.StepsLeft = b
	return
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d = a9
	goto h
i:
	bb = m.G0
	am = bb - 32
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = an
	q = base.B2i32(uint32(int32(uint32(an)>>9)&15-13) <= 4294967283)
	o = am
	goto j
k:
	if q != 0 {
		aP = c
		Y = k
		Z = q
		goto ab
	}
	if k&253952 == 0 {
		aQ = c
		aa = k
		ab = q
		goto ah
	}
	p = int32(uint32(k)>>18) & 31
	if 25 <= uint32(p) {
		aR = c
		ac = k
		ad = p
		goto an
	}
	ao = base.B2i32(p == 24)
	if p == 24 {
		goto aK
	}
	ap = 59
aL:
	if uint32(ap) < uint32(int32(uint32(k)>>23)&63) {
		aS = c
		ae = ao
		af = p
		goto at
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if p == 24 {
		goto aM
	}
	aq = 60
aN:
	if uint32(aq) < uint32(bd&63) {
		aT = c
		ag = ao
		ah = p
		goto az
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = ar
	R = base.B2i32(ar&1 == 0)
	goto l
aK:
	ap = 0
	goto aL
aM:
	aq = 0
	goto aN
m:
	if R != 0 {
		z = base.B2i32(e == 0)
		goto n
	}
	as = base.B2i32(0 < e)
	if 0 < e {
		f = e
		aB = as
		goto B
	}
	u = c
	v = e
	w = as
	goto b
o:
	if z != 0 {
		l = e
		B = z
		goto c
	}
	at = e & 2
	if at != 0 {
		l = e
		B = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = base.B2i32(au&31 != 10)
	if au&31 != 10 {
		l = e
		B = av
		goto c
	}
	A = av
	goto p
q:
	ax = 1
	m.StepsLeft = b - 1
	bh = Fn390(m, e, ax)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == ax {
		g = c
		h = e
		i = A
		j = 0
		goto a
	}
	S = bh
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	C = o + 16
	goto u
v:
	T = 1
	m.StepsLeft = b - 1
	bm = Fn5050(m, l, 135, T, C)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == T {
		g = c
		h = l
		i = C
		j = T
		goto a
	}
	D = bm
	goto w
x:
	ay = 1
	m.StepsLeft = b - 1
	bp = Fn355(m, D, l, ay)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == ay {
		g = c
		h = l
		i = D
		j = 2
		goto a
	}
	az = bp
	goto y
z:
	if E < 0 {
		u = c
		v = E
		w = U
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = bs
	goto A
C:
	r = aB
	goto D
E:
	if r != 0 {
		F = base.B2i32(f == 0)
		goto F
	}
	aC = base.B2i32(2000000001 <= f)
	if 2000000001 <= f {
		u = c
		v = aC
		w = r
		goto b
	}
	aK = aC
	X = r
	goto T
G:
	if F != 0 {
		n = f
		s = F
		goto d
	}
	aD = f & 2
	if aD != 0 {
		n = f
		s = aD
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = base.B2i32(aE&31 != 10)
	if aE&31 != 10 {
		n = f
		s = aF
		goto d
	}
	G = aF
	goto H
I:
	m.StepsLeft = b - 1
	bx = Fn390(m, f, 2000000001)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = c
		h = f
		i = G
		j = 3
		goto a
	}
	V = bx
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2000000001
	goto M
N:
	aG = 1
	m.StepsLeft = b - 1
	bC = Fn5050(m, n, 135, aG, o)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aG {
		g = c
		h = n
		i = s
		j = 4
		goto a
	}
	H = bC
	goto O
P:
	m.StepsLeft = b - 1
	bF = Fn355(m, H, n, 2000000001)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = c
		h = n
		i = H
		j = 5
		goto a
	}
	aH = bF
	goto Q
R:
	aI = base.B2i32(0 <= I)
	if 0 <= I {
		u = c
		v = aI
		w = W
		goto b
	}
	aJ = aI
	goto S
U:
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = base.B2i32(aL == 2)
	J = aL
	goto V
W:
	aM = bJ
	goto X
Y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 6) != 0 {
		goto aO
	}
	aN = t
aP:
	aO = aN
	goto Z
aO:
	m.StepsLeft = b - 1
	bL = Fn4564(m, J)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = t
		h = J
		i = X
		j = 6
		goto a
	}
	aN = bL
	goto aP
aa:
	m.G0 = o + 32
	m.StepsLeft = b
	return
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[25]))
	K = bP
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1016(m, K, 16847225, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = K
		h = Y
		i = Z
		j = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bU = *(*int32)(unsafe.Add(a, _consts[25]))
	L = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1016(m, L, 16847045, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = L
		h = aa
		i = ab
		j = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bZ = *(*int32)(unsafe.Add(a, _consts[25]))
	N = bZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1016(m, N, 16847207, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = ac
		i = ad
		j = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	O = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1016(m, O, 16847242, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = O
		h = ae
		i = af
		j = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	b9 = *(*int32)(unsafe.Add(a, _consts[25]))
	P = b9
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16847305, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = P
		h = ag
		i = ah
		j = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ce = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = ce
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1016(m, ai, 16847092, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = ai
		h = v
		i = w
		j = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cx, cy, cz, cA, cB, e, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, w, p, d, c, aJ, aK, aL, aM, aN, aO, aP int32
	var bp, bq, aQ, cQ, cR, cS, cT, cU, cV, cW, g, cX, cY, br, ag, x int32
	var cZ, c0, c1, c2, c3, K, ah, c4, aR, c5, bs, c6, c7, bt, q, u int32
	var c8, c9, da, L, db, N, aS, bu, ai, O, aj, dc, aT, dd, de, df int32
	var dg, dh, aU, di, dj, dk, r, bv, bw, dl, dm, dn, do, dp, dq, dr int32
	var aV, ds, dt, du, bx, dv, aW, aX, dw, by, dx, dy, v, dz, dA, dB int32
	var dC, bz, dD, dE, bA, bB, dF, dG, dH, dI, dJ, dK, aY, dL, dM, dN int32
	var ak, bC, dO, y, bD, dP, P, dQ, dR, dS, dT, bE, aZ, dU, a0, Q int32
	var R, z, dV, al, dW, S, dX, dY, dZ, a1, d0, bF, bG, d1, bH, a2 int32
	var a3, am, s, d2, d3, an, ao, d4, d5, d6, A, d7, ap, d8, a4, bI int32
	var d9, ea, a5, eb, a6, ec, ed, ee, ef, eg, bJ, eh, ei, aq, bK, ej int32
	var ek, el, em, en, eo, ep, bL, eq, bM, B, bN, er, es, et, bO, eu int32
	var ev, a7, ew, bP, ex, ey, ez, eA, eB, eC, eD, bQ, eE, eF, eG, bR int32
	var eH, bS, t, bT, eI, eJ, ar, as, eK, eL, eM, C, eN, eO, bU, a8 int32
	var bV, eP, eQ, a9, eR, ba, eS, eT, eU, eV, eW, bW, eX, eY, at, bX int32
	var eZ, e0, e1, e2, e3, e4, e5, bY, e6, bZ, D, b0, e7, e8, e9, b1 int32
	var fa, fb, bb, fc, b2, fd, fe, ff, fg, fh, fi, fj, b3, fk, fl, fm int32
	var b4, fn, b5, E, b6, fo, H, fp, fq, fr, au, fs, ft, fu, fv, fw int32
	var bc, fx, fy, fz, T, b7, b8, fA, fB, fC, fD, fE, fF, fG, U, fH int32
	var fI, b9, ca, F, cb, V, fJ, fK, fL, cc, fM, fN, bd, fO, av, fP int32
	var W, fQ, fR, cd, fS, aw, fT, ce, fU, ax, fV, fW, fX, be, fY, bf int32
	var fZ, f0, f1, ay, az, aA, f2, f3, f4, f5, f6, f7, bg, f8, f9, ga int32
	var cf, gb, cg, aB, gc, gd, ch, ge, gf, aC, gg, gh, gi, gj, gk, bh int32
	var gl, gm, gn, X, ci, cj, gp, gq, gr, gs, gt, gu, gv, Y, gw, gx int32
	var ck, cl, G, cm, Z, gy, gz, gA, cn, gB, gC, bi, gD, aD, gE, aa int32
	var gF, gG, co, gH, aE, gI, cp, gJ, aF, gK, gL, gM, bj, gN, bk, gO int32
	var gP, gQ, aG, aH, aI, gR, gS, gT, gU, gV, gW, bl, gX, gY, gZ, cq int32
	var g0, cr, bm, g1, g2, I, ab, ac, ad, ae, af, g3, g4, g5, bn, cs int32
	var ct, cu, cv, cw, g6, bo, g7, g8, g9, h, i, j, k, l, n, o int32
	var ha, hb, hc, hd, he, hf, f, hg, hh, hi int32
	J = 0
	cx = m.G1
	if cx == 2 {
		goto u
	}
	w = l0
	p = l1
	d = l2
	c = l3
	aJ = l4
	aK = l5
	aL = l6
	aM = l7
	aN = l8
	aO = l9
	aP = J
	bp = J
	bq = J
	aQ = J
v:
	cQ = m.G1
	if cQ == 2 {
		goto w
	}
	g = J
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	ag = bp
	x = bq
z:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	K = aP
	ah = ag
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	aR = w
D:
	c5 = m.G1
	bs = 0
	if base.B2i32(c5 == bs)|base.B2i32(g == bs) != 0 {
		goto E
	}
	bt = ah
F:
	q = aR
	u = bt
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	L = K
I:
	db = m.G1
	if db == 0 {
		goto J
	}
	ai = p
	O = L
	aj = u
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 1) != 0 {
		goto L
	}
	y = q
M:
	bD = 1
	dP = m.G1
	if dP != 0 {
		goto N
	}
	P = base.B2i32(y&bD == 0)
O:
	dQ = m.G1
	if P|dQ == 0 {
		aZ = y >> (uint(bD) % 32)
		goto P
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 2) != 0 {
		goto Q
	}
	bE = aj
R:
	aZ = bE
P:
	dU = m.G1
	if dU == 0 {
		goto S
	}
	a0 = y
	Q = P
	R = O
	z = aZ
h:
	dV = m.G1
	if dV != 0 {
		goto T
	}
	al = base.B2i32(z == 2)
U:
	dW = m.G1
	if dW == 0 {
		goto V
	}
	S = al
W:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	a1 = z
Y:
	d0 = m.G1
	if d0 == 0 {
		a2 = S
		a3 = Q
		am = R
		s = a1
		goto i
	}
	bF = S
	bG = a1
Z:
	d1 = m.G1
	if d1 == 0 {
		goto aa
	}
	bH = bG
ab:
	a2 = bF
	a3 = Q
	am = R
	s = bH
i:
	d2 = m.G1
	if d2 == 0 {
		goto ac
	}
	an = a2
	ao = a3
ad:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 4) != 0 {
		goto ae
	}
	A = ao
af:
	d7 = m.G1
	if d7 != 0 {
		goto ag
	}
	ap = base.B2i32(A < 0)
ah:
	d8 = m.G1
	if ap|d8 == 0 {
		goto ai
	}
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(g == 5) != 0 {
		goto aj
	}
	bS = A
ak:
	t = an
	bT = bS
al:
	eI = m.G1
	if eI == 0 {
		goto am
	}
	ar = bT
	as = ap
an:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 6) != 0 {
		goto ao
	}
	C = as
ap:
	eN = m.G1
	eO = m.G1
	if eO != 0 {
		goto aq
	}
	bU = base.B2i32(C < 0)
ar:
	if eN|bU == 0 {
		goto as
	}
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 7) != 0 {
		goto at
	}
	b5 = C
au:
	E = ar
	b6 = b5
av:
	fo = m.G1
	if fo != 0 {
		goto aw
	}
	H = base.B2i32(t == 0)
ax:
	fp = m.G1
	if H|fp == 0 {
		goto ay
	}
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 8) != 0 {
		goto az
	}
	cg = d
aA:
	aB = cg
aB:
	gc = m.G1
	gd = m.G1
	if gd != 0 {
		goto aC
	}
	ch = base.B2i32(E == 0)
aD:
	if gc|ch == 0 {
		goto aE
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 9) != 0 {
		goto aF
	}
	cr = c
aG:
	bm = cr
aH:
	g1 = m.G1
	if g1 == 0 {
		goto aI
	}
	I = t
	ab = E
	ac = aB
	ad = bm
	ae = H
	af = s
e:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(g == 10) != 0 {
		goto aJ
	}
aK:
	g5 = m.G1
	if g5 == 0 {
		goto aL
	}
	bn = I
	cs = ab
	ct = ac
	cu = ad
	cv = ae
	cw = af
aM:
	g6 = m.G1
	if g6 != 0 {
		goto aN
	}
	bo = bn + 1
aO:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 11) != 0 {
		goto aP
	}
aQ:
	g9 = m.G1
	if g9 == 0 {
		goto aR
	}
	m.StepsLeft = b
	return
u:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 56
	cB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = cC
	p = cP
	d = cD
	c = cE
	aJ = cF
	aK = cG
	aL = cH
	aM = cI
	aN = cJ
	aO = cK
	aP = cL
	bp = cM
	bq = cN
	aQ = cO
	goto v
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = o
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aQ
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 56
	m.StepsLeft = b
	return
w:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	g = cW
	goto x
y:
	cY = m.G0
	br = cY - 16
	m.G0 = br
	ag = base.B2i32(w <= 0)
	x = br
	goto z
A:
	if ag != 0 {
		I = w
		ab = p
		ac = d
		ad = c
		ae = aP
		af = ag
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w<<2+p-4)))
	c1 = *(*int32)(unsafe.Add(a, _consts[2]))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+8)))
	m.StepsLeft = b - 1
	c3 = Fn4895(m, c2)
	a = m.M
	b = m.StepsLeft
	K = c3
	ah = c0
	goto B
C:
	if K == 0 {
		q = w
		u = 2
		goto G
	}
	aR = w - 1
	goto D
E:
	m.StepsLeft = b - 1
	c6 = Fn1634(m, ah)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		h = aR
		i = p
		j = d
		k = c
		l = K
		n = ah
		o = 0
		goto a
	}
	bt = c6
	goto F
H:
	if uint32(q) < 2 {
		I = q
		ab = p
		ac = d
		ad = c
		ae = K
		af = u
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	L = base.B2i32(q == 2)
	goto I
J:
	if L != 0 {
		a0 = q
		Q = p
		R = L
		z = u
		goto h
	}
	if q != 3 {
		I = q
		ab = p
		ac = d
		ad = c
		ae = L
		af = u
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+8)))
	aS = base.B2i32(N == 2)
	if N == 2 {
		a0 = q
		Q = N
		R = aS
		z = u
		goto h
	}
	bu = base.B2i32(u != 2)
	if u != 2 {
		bn = q
		cs = N
		ct = d
		cu = c
		cv = aS
		cw = bu
		goto aM
	}
	ai = N
	O = aS
	aj = bu
	goto K
L:
	aT = 0
	dd = m.G1
	if dd == 2 {
		goto aS
	}
	r = ai
	bv = aT
	bw = aT
aT:
	dl = m.G1
	if dl == 2 {
		goto aU
	}
	aV = aT
aV:
	ds = m.G1
	if ds == 0 {
		goto aW
	}
	aW = bv
	aX = bw
aX:
	dw = m.G1
	by = 0
	if base.B2i32(dw == by)|base.B2i32(aV == by) != 0 {
		goto aY
	}
	v = aW
aZ:
	dz = m.G1
	if dz == 0 {
		goto a0
	}
a1:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aV == 1) != 0 {
		goto a2
	}
a3:
	dE = m.G1
	if dE == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = 1
	dO = m.G1
	if dO == bC {
		h = q
		i = ai
		j = d
		k = c
		l = O
		n = aj
		o = bC
		goto a
	}
	y = ak
	goto M
aS:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(aU)))
	dj = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	r = di
	bv = dk
	bw = dj
	goto aT
j:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bB
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = r
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	ak = 0
	goto b
aU:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aV = dr
	goto aV
aW:
	if r&1 != 0 {
		goto a5
	}
	if r == 0 {
		goto f
	}
	if r&2 != 0 {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if dt&31 != 10 {
		goto f
	}
	ak = r
	goto b
a5:
	ak = r
	goto b
f:
	du = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = du + 8
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	aW = bx
	aX = dv
	goto aX
aY:
	m.StepsLeft = b - 1
	dx = Fn2843(m, r, 16811085, 3233, -1)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bA = aW
		bB = 0
		goto j
	}
	v = dx
	goto aZ
a0:
	if v&1 == 0 {
		goto a6
	}
a7:
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(dB+8))) = aX
	ak = v
	goto b
g:
	goto a1
a6:
	if v == 0 {
		goto g
	}
	if v&2 != 0 {
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if dA&31 != 10 {
		goto g
	}
	goto a7
a2:
	m.StepsLeft = b - 1
	Fn2844(m, r, 16811085, 16784433, v)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dD = m.G1
	if dD == bz {
		bA = v
		bB = bz
		goto j
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	P = ai
	goto O
Q:
	m.StepsLeft = b - 1
	dS = Fn2657(m, y)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = y
		i = P
		j = d
		k = c
		l = O
		n = aj
		o = 2
		goto a
	}
	bE = dS
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 2
	a2 = y
	a3 = P
	am = O
	s = aZ
	goto i
T:
	al = a0
	goto U
V:
	if al != 0 {
		bF = al
		bG = z
		goto Z
	}
	S = x + 12
	goto W
X:
	m.StepsLeft = b - 1
	dY = Fn4694(m, z, S, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		h = S
		i = Q
		j = d
		k = c
		l = R
		n = z
		o = 3
		goto a
	}
	a1 = dY
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 2
	bH = 0
	goto ab
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	an = 0
	ao = d3
	goto ad
ae:
	m.StepsLeft = b - 1
	d5 = Fn602(m, ao)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		h = an
		i = ao
		j = d
		k = c
		l = am
		n = s
		o = 4
		goto a
	}
	A = d5
	goto af
ag:
	ap = am
	goto ah
ai:
	a4 = 0
	if A < a4 {
		a5 = a4
		goto k
	}
	bI = A & 16777215
	d9 = *(*int32)(unsafe.Add(a, _consts[28]))
	if d9 <= bI {
		a5 = a4
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bI*12)+uint32(_consts[29])))
	a5 = ea
k:
	t = a5
	bT = A
	goto al
aj:
	a6 = 0
	ec = m.G1
	if ec == 2 {
		goto a8
	}
	aq = d
	bK = a6
a9:
	ej = m.G1
	if ej == 2 {
		goto ba
	}
	bL = a6
bb:
	eq = m.G1
	if eq == 0 {
		goto bc
	}
	B = bK
	bN = a6
bd:
	er = m.G1
	if er == 0 {
		goto be
	}
bf:
	et = m.G1
	bO = 0
	if base.B2i32(et == bO)|base.B2i32(bL == bO) != 0 {
		goto bg
	}
	a7 = B
bh:
	ew = m.G1
	if ew == 0 {
		goto bi
	}
bj:
	bP = a7
bk:
	ex = m.G1
	if ex == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eH = m.G1
	if eH == 1 {
		h = an
		i = A
		j = d
		k = c
		l = ap
		n = s
		o = 5
		goto a
	}
	bS = bR
	goto ak
a8:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ei = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	aq = eh
	bK = ei
	goto a9
bm:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aq
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = B
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	bR = 0
	goto l
ba:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bL = ep
	goto bb
bc:
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = bM
	bN = base.B2i32(bM == 0)
	goto bd
be:
	if bN != 0 {
		goto m
	}
	if B&3 != 0 {
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(B)))
	if es&31 == 5 {
		bP = B
		goto bk
	}
m:
	goto bf
bg:
	m.StepsLeft = b - 1
	eu = Fn2845(m, B, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bm
	}
	a7 = eu
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aq))) = a7
	goto bj
bl:
	bR = bP
	goto l
am:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = 0
	as = eJ
	goto an
ao:
	m.StepsLeft = b - 1
	eL = Fn602(m, as)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = t
		i = ar
		j = d
		k = c
		l = as
		n = s
		o = 6
		goto a
	}
	C = eL
	goto ap
aq:
	bU = aQ
	goto ar
as:
	a8 = 0
	if C < a8 {
		a9 = a8
		goto n
	}
	bV = C & 16777215
	eP = *(*int32)(unsafe.Add(a, _consts[28]))
	if eP <= bV {
		a9 = a8
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bV*12)+uint32(_consts[29])))
	a9 = eQ
n:
	E = a9
	b6 = C
	goto av
at:
	ba = 0
	eS = m.G1
	if eS == 2 {
		goto bn
	}
	at = c
	bX = ba
bo:
	eZ = m.G1
	if eZ == 2 {
		goto bp
	}
	bY = ba
bq:
	e6 = m.G1
	if e6 == 0 {
		goto br
	}
	D = bX
	b0 = ba
bs:
	e7 = m.G1
	if e7 == 0 {
		goto bt
	}
bu:
	e9 = m.G1
	b1 = 0
	if base.B2i32(e9 == b1)|base.B2i32(bY == b1) != 0 {
		goto bv
	}
	bb = D
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
by:
	b2 = bb
bz:
	fd = m.G1
	if fd == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fn = m.G1
	if fn == 1 {
		h = t
		i = ar
		j = d
		k = c
		l = C
		n = s
		o = 7
		goto a
	}
	b5 = b4
	goto au
bn:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bW)))
	eY = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	at = eX
	bX = eY
	goto bo
bB:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = at
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = D
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	b4 = 0
	goto o
bp:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bY = e5
	goto bq
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	D = bZ
	b0 = base.B2i32(bZ == 0)
	goto bs
bt:
	if b0 != 0 {
		goto p
	}
	if D&3 != 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if e8&31 == 5 {
		b2 = D
		goto bz
	}
p:
	goto bu
bv:
	m.StepsLeft = b - 1
	fa = Fn2845(m, D, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bB
	}
	bb = fa
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(at))) = bb
	goto by
bA:
	b4 = b2
	goto o
aw:
	H = b6
	goto ax
ay:
	fq = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aB = fq
	goto aB
az:
	au = 0
	fs = m.G1
	if fs == 2 {
		goto bC
	}
	T = d
	b7 = au
	b8 = au
bD:
	fA = m.G1
	if fA == 2 {
		goto bE
	}
	U = au
bF:
	fH = m.G1
	if fH == 0 {
		goto bG
	}
	F = b7
	cb = au
	V = b8
bH:
	fJ = m.G1
	if fJ == 0 {
		goto bI
	}
bJ:
	fL = m.G1
	cc = 0
	if base.B2i32(fL == cc)|base.B2i32(U == cc) != 0 {
		goto bK
	}
	bd = F
bL:
	fO = m.G1
	if fO == 0 {
		goto bM
	}
bN:
	av = bd
bO:
	fP = m.G1
	if fP != 0 {
		goto bP
	}
	W = V + 12
bQ:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(U == 1) != 0 {
		goto bR
	}
	aw = av
bS:
	fT = m.G1
	if fT == 0 {
		goto bT
	}
	ax = aw
bU:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(U == 2) != 0 {
		goto bV
	}
bW:
	fX = m.G1
	if fX == 0 {
		goto bX
	}
	be = ax
bY:
	fY = m.G1
	if fY == 0 {
		goto bZ
	}
	bf = be
b0:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(U == 3) != 0 {
		goto b1
	}
b2:
	f1 = m.G1
	if f1 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gb = m.G1
	if gb == 1 {
		h = t
		i = E
		j = d
		k = c
		l = H
		n = s
		o = 8
		goto a
	}
	cg = cf
	goto aA
bC:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 12
	fw = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(bc)))
	fy = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	T = fx
	b7 = fy
	b8 = fz
	goto bD
c:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = aA
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ay
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = V
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cf = 0
	goto q
bE:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	U = fG
	goto bF
bG:
	fI = m.G0
	b9 = fI - 16
	m.G0 = b9
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	F = ca
	cb = base.B2i32(ca == 0)
	V = b9
	goto bH
bI:
	if cb != 0 {
		goto r
	}
	if F&3 != 0 {
		goto r
	}
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if fK&31 == 5 {
		av = F
		goto bO
	}
r:
	goto bJ
bK:
	m.StepsLeft = b - 1
	fM = Fn2845(m, F, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		ay = T
		az = F
		aA = 0
		goto c
	}
	bd = fM
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	goto bN
bP:
	W = T
	goto bQ
bR:
	m.StepsLeft = b - 1
	fR = Fn4059(m, av, W)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fS = m.G1
	if fS == cd {
		ay = W
		az = av
		aA = cd
		goto c
	}
	aw = fR
	goto bS
bT:
	if aw != 0 {
		be = aw
		goto bY
	}
	ce = *(*int32)(unsafe.Add(a, _consts[25]))
	fU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if fU != 0 {
		bf = ce
		goto b0
	}
	ax = ce
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn1016(m, ax, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		ay = W
		az = ax
		aA = 2
		goto c
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.G0 = V + 16
	cf = be
	goto q
b1:
	m.StepsLeft = b - 1
	Fn1016(m, bf, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		ay = W
		az = bf
		aA = 3
		goto c
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ch = H
	goto aD
aE:
	ge = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bm = ge
	goto aH
aF:
	aC = 0
	gg = m.G1
	if gg == 2 {
		goto b4
	}
	X = c
	ci = aC
	cj = aC
b5:
	gp = m.G1
	if gp == 2 {
		goto b6
	}
	Y = aC
b7:
	gw = m.G1
	if gw == 0 {
		goto b8
	}
	G = ci
	cm = aC
	Z = cj
b9:
	gy = m.G1
	if gy == 0 {
		goto ca
	}
cb:
	gA = m.G1
	cn = 0
	if base.B2i32(gA == cn)|base.B2i32(Y == cn) != 0 {
		goto cc
	}
	bi = G
cd:
	gD = m.G1
	if gD == 0 {
		goto ce
	}
cf:
	aD = bi
cg:
	gE = m.G1
	if gE != 0 {
		goto ch
	}
	aa = Z + 12
ci:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(Y == 1) != 0 {
		goto cj
	}
	aE = aD
ck:
	gI = m.G1
	if gI == 0 {
		goto cl
	}
	aF = aE
cm:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(Y == 2) != 0 {
		goto cn
	}
co:
	gM = m.G1
	if gM == 0 {
		goto cp
	}
	bj = aF
cq:
	gN = m.G1
	if gN == 0 {
		goto cr
	}
	bk = bj
cs:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(Y == 3) != 0 {
		goto ct
	}
cu:
	gQ = m.G1
	if gQ == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g0 = m.G1
	if g0 == 1 {
		h = t
		i = E
		j = aB
		k = c
		l = H
		n = s
		o = 9
		goto a
	}
	cr = cq
	goto aG
b4:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 12
	gk = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(bh)))
	gm = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	X = gl
	ci = gm
	cj = gn
	goto b5
d:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = aI
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aG
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = Z
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 12
	cq = 0
	goto s
b6:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	Y = gv
	goto b7
b8:
	gx = m.G0
	ck = gx - 16
	m.G0 = ck
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	G = cl
	cm = base.B2i32(cl == 0)
	Z = ck
	goto b9
ca:
	if cm != 0 {
		goto t
	}
	if G&3 != 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if gz&31 == 5 {
		aD = G
		goto cg
	}
t:
	goto cb
cc:
	m.StepsLeft = b - 1
	gB = Fn2845(m, G, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		aG = X
		aH = G
		aI = 0
		goto d
	}
	bi = gB
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(X))) = bi
	goto cf
ch:
	aa = X
	goto ci
cj:
	m.StepsLeft = b - 1
	gG = Fn4059(m, aD, aa)
	a = m.M
	b = m.StepsLeft
	co = 1
	gH = m.G1
	if gH == co {
		aG = aa
		aH = aD
		aI = co
		goto d
	}
	aE = gG
	goto ck
cl:
	if aE != 0 {
		bj = aE
		goto cq
	}
	cp = *(*int32)(unsafe.Add(a, _consts[25]))
	gJ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if gJ != 0 {
		bk = cp
		goto cs
	}
	aF = cp
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1016(m, aF, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aG = aa
		aH = aF
		aI = 2
		goto d
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.G0 = Z + 16
	cq = bj
	goto s
ct:
	m.StepsLeft = b - 1
	Fn1016(m, bk, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		aG = aa
		aH = bk
		aI = 3
		goto d
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aB
	*(*int32)(unsafe.Add(a, uint32(aL))) = t
	*(*int32)(unsafe.Add(a, uint32(aN))) = s
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(aO))) = g2
	*(*int32)(unsafe.Add(a, uint32(aK))) = bm
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	m.G0 = x + 16
	m.StepsLeft = b
	return
aJ:
	m.StepsLeft = b - 1
	Fn4903(m, I, 2, 3)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		h = I
		i = ab
		j = ac
		k = ad
		l = ae
		n = af
		o = 10
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bo = bn
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4903(m, bo, 2, 3)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		h = bo
		i = cs
		j = ct
		k = cu
		l = cv
		n = cw
		o = 11
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, dn, do, dp, dq, dr, G, ds, dt, du, dv, dw, dx, e, t, w int32
	var bF, bG, am, dy, dz, dA, dB, dC, dD, dE, f, dF, dG, bH, c, U int32
	var dH, bI, bJ, bK, V, d, dI, dJ, bL, aX, dK, dL, dM, dN, dO, bM int32
	var dP, dQ, H, bN, dR, dS, dT, dU, dV, dW, dX, bO, dY, an, bP, dZ int32
	var ao, aY, d0, bQ, d1, d2, bR, W, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, bS, ec, ed, ee, bT, ef, y, eg, eh, aZ, ei, ej, ek, el, em int32
	var bU, en, eo, I, bV, ep, eq, er, es, et, eu, ev, bW, ew, ap, bX int32
	var ex, aq, a0, ey, bY, ez, eA, bZ, X, eB, eC, eD, eE, eF, eG, eH int32
	var b0, eI, eJ, eK, b1, b2, eL, a1, eM, C, eN, eO, ar, Y, eP, b3 int32
	var eQ, eR, eS, eT, eU, as, eV, eW, eX, eY, a2, a3, at, b4, eZ, e0 int32
	var e1, e2, e3, e4, e5, b5, e6, e7, Z, a4, a5, e8, b6, a6, e9, fa int32
	var b7, fb, fc, fd, fe, ff, fg, fh, au, fi, fj, fk, b8, fl, a7, fm int32
	var b9, aa, fn, av, fo, fp, fq, a8, fr, u, D, J, ca, fs, ft, aw int32
	var fu, fv, cb, fw, fx, fy, cc, ax, fz, K, fA, fB, fC, fD, fE, L int32
	var fF, fG, fH, fI, fJ, fK, a9, cd, ce, cf, cg, ch, fL, fM, fN, fO int32
	var fP, fQ, fR, ci, fS, cj, ck, fT, fU, ab, cl, ac, ad, fV, fW, cm int32
	var cn, fX, fY, ba, co, fZ, bb, bc, bd, f0, f1, cp, f2, cq, be, bf int32
	var f3, cr, f4, f5, f6, f7, f8, f9, ga, gb, cs, gc, ct, gd, ge, gf int32
	var gg, gh, gi, N, gj, gk, gl, gm, ay, gn, bg, gp, gq, gr, gs, gt int32
	var cu, gu, gv, O, cv, gw, gx, gy, gz, gA, gB, gC, cw, gD, az, cx int32
	var gE, aA, bh, gF, cy, gG, gH, cz, ae, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, cA, gR, gS, gT, cB, gU, z, gV, gW, bi, gX, gY, gZ, g0 int32
	var g1, cC, g2, g3, P, cD, g4, g5, g6, g7, g8, g9, ha, cE, hb, aB int32
	var cF, hc, aC, bj, hd, cG, he, hf, cH, af, hg, hh, hi, hj, hk, hl int32
	var hm, cI, hn, ho, hp, cJ, hq, bk, hr, E, hs, ht, aD, ag, hu, cK int32
	var hv, hw, hx, hy, hz, aE, hA, hB, hC, hD, bl, bm, aF, cL, hE, hF int32
	var hG, hH, hI, hJ, hK, cM, hL, hM, ah, bn, bo, hN, cN, bp, hO, hP int32
	var cO, hQ, hR, hS, hT, hU, hV, hW, aG, hX, hY, hZ, cP, h0, bq, h1 int32
	var cQ, aH, h2, aI, h3, h4, h5, cR, cS, aJ, h6, cT, cU, cV, br, h7 int32
	var cW, h8, n, v, A, aK, h9, cX, bs, ia, bt, ib, ic, id, ie, ig int32
	var cY, ih, ii, Q, cZ, ij, ik, il, im, in, io, ip, c0, iq, aL, c1 int32
	var ir, aM, bu, is, c2, it, iu, c3, ai, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, c4, iE, iF, iG, c5, iH, x, iI, aN, iJ, iK, iL, B, iM int32
	var c6, F, iN, bv, iO, iP, iQ, iR, iS, c7, iT, iU, R, c8, iV, iW int32
	var iX, iY, iZ, i0, i1, c9, i2, aO, da, i3, aP, bw, i4, db, i5, i6 int32
	var dc, aj, i7, i8, i9, ja, jb, jc, jd, dd, je, jf, jg, de, jh, bx int32
	var ji, aQ, jj, jk, aR, ak, jl, df, jm, jn, jo, jp, jq, aS, jr, js int32
	var jt, ju, by, bz, aT, dg, jv, jw, jx, jy, jz, jA, jB, dh, jC, jD int32
	var al, bA, bB, jE, di, bC, jF, jG, dj, jH, jI, jJ, jK, jL, jM, jN int32
	var aU, jO, jP, jQ, dk, jR, bD, jS, dl, aV, jT, aW, jU, jV, jW, dm int32
	var o, p, q, r, s, jX, jY, jZ, bE, j0, j1, j2, g, h, i, j int32
	var k, l, j3, j4, j5, j6, j7, j8, S, j9, ka, kb int32
	_ = f4
	T = 0
	dn = m.G1
	if dn == 2 {
		goto w
	}
	e = l0
	t = l1
	w = l2
	bF = T
	bG = T
	am = T
x:
	dy = m.G1
	if dy == 2 {
		goto y
	}
	f = T
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
	c = bF
	U = bG
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
	bK = T
	V = U
	d = am
D:
	dI = m.G1
	if dI == 0 {
		goto E
	}
F:
	dJ = m.G1
	bL = 0
	if base.B2i32(dJ == bL)|base.B2i32(f == bL) != 0 {
		goto G
	}
	y = V
H:
	eg = m.G1
	if eg == 0 {
		goto I
	}
J:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 1) != 0 {
		goto K
	}
	a1 = w
L:
	eM = m.G1
	if eM != 0 {
		goto M
	}
	C = base.B2i32(a1 == 0)
N:
	eN = m.G1
	if eN == 0 {
		goto O
	}
	ar = e
	Y = t
P:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	a7 = ar
R:
	fm = m.G1
	if fm == 0 {
		o = a7
		p = Y
		q = C
		r = y
		s = d
		goto b
	}
	b9 = a7
	aa = Y
S:
	fn = m.G1
	if fn != 0 {
		goto T
	}
	av = c + 12
U:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	a8 = av
W:
	fr = m.G1
	if fr == 0 {
		o = a8
		p = aa
		q = C
		r = y
		s = d
		goto b
	}
	u = a8
	D = aa
	J = C
	ca = y
X:
	fs = m.G1
	if fs == 0 {
		goto Y
	}
	aw = ca
Z:
	fu = m.G1
	if fu == 0 {
		goto aa
	}
	ax = aw
ab:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
ad:
	ay = ax
k:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
	z = ay
af:
	gV = m.G1
	if gV == 0 {
		goto ag
	}
ah:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	bk = J
aj:
	hr = m.G1
	if hr != 0 {
		goto ak
	}
	E = base.B2i32(bk == 0)
al:
	hs = m.G1
	if hs == 0 {
		goto am
	}
	aD = u
	ag = D
an:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	bq = aD
ap:
	h1 = m.G1
	if h1 == 0 {
		cS = bq
		aJ = ag
		goto aq
	}
	cQ = bq
	aH = ag
ar:
	h2 = m.G1
	if h2 != 0 {
		goto as
	}
	aI = c + 12
at:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
	cR = aI
av:
	cS = cR
	aJ = aH
aq:
	h6 = m.G1
	if h6 == 0 {
		goto aw
	}
	n = cS
	v = aJ
	A = E
	aK = z
ax:
	h9 = m.G1
	if h9 == 0 {
		goto ay
	}
	bs = aK
az:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
	x = bs
aB:
	iI = m.G1
	if iI != 0 {
		goto aC
	}
	aN = c + 28
aD:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
	B = aN
aF:
	iM = m.G1
	if iM == 0 {
		goto aG
	}
	F = A
aH:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 11) != 0 {
		goto aI
	}
	bx = n
aJ:
	ji = m.G1
	if ji != 0 {
		goto aK
	}
	aQ = base.B2i32(bx == 0)
aL:
	jj = m.G1
	if jj == 0 {
		goto aM
	}
	aR = aQ
	ak = v
aN:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
	bD = aR
aP:
	jS = m.G1
	if jS == 0 {
		o = bD
		p = ak
		q = F
		r = x
		s = B
		goto b
	}
	dl = bD
	aV = ak
aQ:
	jT = m.G1
	if jT != 0 {
		goto aR
	}
	aW = c + 12
aS:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
	dm = aW
aU:
	o = dm
	p = aV
	q = F
	r = x
	s = B
b:
	jX = m.G1
	if jX == 0 {
		goto aV
	}
	jY = m.G1
	if jY == 0 {
		goto aW
	}
	bE = o
aX:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(f == 14) != 0 {
		goto aY
	}
aZ:
	j2 = m.G1
	if j2 == 0 {
		goto a0
	}
	m.StepsLeft = b
	return
w:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	dt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	du = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+20))
	e = ds
	t = dt
	w = du
	bF = dv
	bG = dw
	am = dx
	goto x
a:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = l
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = k
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 24
	m.StepsLeft = b
	return
y:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	f = dE
	goto z
A:
	dG = m.G0
	bH = dG - 32
	m.G0 = bH
	c = bH
	U = base.B2i32(e == 0)
	goto B
C:
	if U != 0 {
		o = e
		p = t
		q = w
		r = U
		s = am
		goto b
	}
	if e&3 != 0 {
		o = e
		p = t
		q = w
		r = U
		s = am
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = bI & 31
	bK = bJ - 1
	V = bJ
	d = bI
	goto D
E:
	switch bK {
	case 0:
	case 1, 2:
		u = e
		D = t
		J = w
		ca = V
		goto X
	default:
		n = e
		v = t
		A = w
		aK = V
		goto ax
	}
	goto F
G:
	aX = 0
	dK = m.G1
	if dK == 2 {
		goto a1
	}
	H = e
	bN = aX
a2:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	bO = aX
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	an = bN
	bP = aX
a6:
	dZ = m.G1
	if dZ == 0 {
		goto a7
	}
	aY = an
a8:
	d0 = m.G1
	bQ = 0
	if base.B2i32(d0 == bQ)|base.B2i32(bO == bQ) != 0 {
		goto a9
	}
	bR = aY
ba:
	W = bR
c:
	d3 = m.G1
	if d3 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ef = m.G1
	if ef == 1 {
		g = e
		h = t
		i = w
		j = V
		k = d
		l = 0
		goto a
	}
	y = bT
	goto H
a1:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bM)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	H = dP
	bN = dQ
	goto a2
bc:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = H
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aY
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	bT = 0
	goto l
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bO = dX
	goto a4
a5:
	an = 1
	bP = base.B2i32(H == 0)
	goto a6
a7:
	if bP != 0 {
		W = an
		goto c
	}
	if H&3 != 0 {
		W = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	switch ao&31 - 1 {
	case 0:
		goto bd
	case 1, 2:
		goto be
	default:
	}
	aY = ao
	goto a8
be:
	W = int32(uint32(ao) >> 16)
	goto c
bd:
	W = int32(uint32(ao) >> 16)
	goto c
a9:
	m.StepsLeft = b - 1
	d1 = Fn4806(m, H)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto bc
	}
	bR = d1
	goto ba
bb:
	d4 = *(*int32)(unsafe.Add(a, _consts[65]))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bT = d5 + W*24
	goto l
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	goto J
K:
	aZ = 0
	ei = m.G1
	if ei == 2 {
		goto bf
	}
	I = e
	bV = aZ
bg:
	ep = m.G1
	if ep == 2 {
		goto bh
	}
	bW = aZ
bi:
	ew = m.G1
	if ew == 0 {
		goto bj
	}
	ap = bV
	bX = aZ
bk:
	ex = m.G1
	if ex == 0 {
		goto bl
	}
	a0 = ap
bm:
	ey = m.G1
	bY = 0
	if base.B2i32(ey == bY)|base.B2i32(bW == bY) != 0 {
		goto bn
	}
	bZ = a0
bo:
	X = bZ
d:
	eB = m.G1
	if eB == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b2 = 1
	eL = m.G1
	if eL == b2 {
		g = e
		h = t
		i = w
		j = y
		k = d
		l = b2
		goto a
	}
	a1 = b1
	goto L
bf:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 8
	em = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(bU)))
	eo = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	I = en
	bV = eo
	goto bg
bq:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = I
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = a0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	b1 = 0
	goto m
bh:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bW = ev
	goto bi
bj:
	ap = 1
	bX = base.B2i32(I == 0)
	goto bk
bl:
	if bX != 0 {
		X = ap
		goto d
	}
	if I&3 != 0 {
		X = ap
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	switch aq&31 - 1 {
	case 0:
		goto br
	case 1, 2:
		goto bs
	default:
	}
	a0 = aq
	goto bm
bs:
	X = int32(uint32(aq) >> 16)
	goto d
br:
	X = int32(uint32(aq) >> 16)
	goto d
bn:
	m.StepsLeft = b - 1
	ez = Fn4806(m, I)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bq
	}
	bZ = ez
	goto bo
bp:
	b1 = base.B2i32(X == 2)
	goto m
M:
	C = a1
	goto N
O:
	if C != 0 {
		b9 = e
		aa = t
		goto S
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ar = eO
	Y = c + 12
	goto P
Q:
	b3 = 0
	eQ = m.G1
	if eQ == 2 {
		goto bt
	}
	a2 = ar
	a3 = 2769
	at = Y
	b4 = b3
bu:
	eZ = m.G1
	if eZ == 2 {
		goto bv
	}
	b5 = b3
bw:
	e6 = m.G1
	if e6 == 0 {
		goto bx
	}
	a4 = a3
	a5 = b4
by:
	e8 = m.G1
	b6 = 0
	if base.B2i32(e8 == b6)|base.B2i32(b5 == b6) != 0 {
		goto bz
	}
	b7 = at
bA:
	fb = m.G1
	if fb == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fl = m.G1
	if fl == 1 {
		g = ar
		h = Y
		i = C
		j = y
		k = d
		l = 2
		goto a
	}
	a7 = b8
	goto R
bt:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 16
	eU = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(as)))
	eW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(as)+12))
	a2 = eV
	a3 = eW
	at = eX
	b4 = eY
	goto bu
bC:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = a6
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a2
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a5
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	b8 = 0
	goto n
bv:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	b5 = e5
	goto bw
bx:
	e7 = m.G0
	Z = e7 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a3
	a4 = Z + 8
	a5 = Z
	goto by
bz:
	a6 = 0
	m.StepsLeft = b - 1
	e9 = Fn3958(m, a2, 2338, a6, a4, a6)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto bC
	}
	b7 = e9
	goto bA
bB:
	m.G0 = a5 + 16
	b8 = b7
	goto n
T:
	av = b9
	goto U
V:
	m.StepsLeft = b - 1
	fp = Fn4814(m, y, aa, av)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		g = av
		h = aa
		i = C
		j = y
		k = d
		l = 3
		goto a
	}
	a8 = fp
	goto W
Y:
	ft = *(*int32)(unsafe.Add(a, _consts[22]))
	aw = ft
	goto Z
aa:
	if aw != 0 {
		ay = aw
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, _consts[2]))
	cb = *(*int32)(unsafe.Add(a, uint32(fv+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(cb+12)))
	fx = *(*int32)(unsafe.Add(a, uint32(cb+16)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+20)))
	if base.B2i32(fw == fy) != 0 {
	}
	cc = *(*int32)(unsafe.Add(a, _consts[22]))
	if cc != 0 {
		ay = cc
		goto k
	}
	ax = c + 28
	goto ab
ac:
	K = 0
	fA = m.G1
	if fA == 2 {
		goto bD
	}
	a9 = ax
	cd = K
	ce = K
	cf = K
	cg = K
	ch = K
bE:
	fL = m.G1
	if fL == 2 {
		goto bF
	}
	ci = K
bG:
	fS = m.G1
	if fS == 0 {
		goto bH
	}
	ab = cd
	cl = ce
	ac = cg
	ad = ch
bI:
	fV = m.G1
	if fV == 0 {
		goto bJ
	}
	bb = ab
	bc = cl
	bd = ad
bK:
	f0 = m.G1
	if f0 == 0 {
		goto bL
	}
	be = bc
	bf = cf
bM:
	f3 = m.G1
	cr = 0
	if base.B2i32(f3 == cr)|base.B2i32(ci == cr) != 0 {
		goto bN
	}
bO:
	f6 = m.G1
	if f6 == 0 {
		goto bP
	}
o:
	ga = m.G1
	if ga == 0 {
		goto bQ
	}
e:
	gb = m.G1
	if gb == 0 {
		goto bR
	}
p:
	gm = m.G1
	if gm == 1 {
		g = u
		h = D
		i = J
		j = ax
		k = d
		l = 4
		goto a
	}
	goto ad
bD:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 24
	fE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(L)))
	fG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(L)+20))
	a9 = fF
	cd = fG
	ce = fH
	cf = fK
	cg = fI
	ch = fJ
	goto bE
bS:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bf
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 24
	goto p
bF:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ci = fR
	goto bG
bH:
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	ck = cj + 32
	fT = *(*int32)(unsafe.Add(a, uint32(ck)))
	fU = *(*int32)(unsafe.Add(a, _consts[22]))
	ab = fU
	cl = ck
	ac = cj
	ad = fT
	goto bI
bJ:
	if ab == 0 {
		goto bT
	}
	if ab != ad {
		ba = ab
		goto j
	}
	goto e
j:
	co = ac + 45
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	bb = ba
	bc = base.B2i32(fZ != 1)
	bd = co
	goto bK
bU:
	cn = cm + 12
	fX = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ad == fX {
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cn)))
	ba = fY
	goto j
bT:
	fW = *(*int32)(unsafe.Add(a, _consts[2]))
	cm = *(*int32)(unsafe.Add(a, uint32(fW+28)))
	if cm != 0 {
		goto bU
	}
	if ad != 0 {
		ba = 0
		goto j
	}
	goto e
bL:
	if bc != 0 {
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[2]))
	cp = f1 + 28
	f2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(f2+24)))
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[60]))) = 0
	be = cq + 88
	bf = cp
	goto bM
bN:
	m.StepsLeft = b - 1
	f4 = Fn5860(m, be)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bS
	}
	goto bO
bP:
	f7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+24)))
	m.StepsLeft = b - 1
	Fn4418(m, f8+80)
	a = m.M
	b = m.StepsLeft
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if f9 != 0 {
		goto bV
	}
	goto o
bQ:
	*(*int32)(unsafe.Add(a, uint32(ac+32))) = bb
	goto e
bR:
	cs = ac + 36
	gc = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = gc + 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	*(*int32)(unsafe.Add(a, uint32(a9))) = ct
	goto p
ae:
	bg = 0
	gp = m.G1
	if gp == 2 {
		goto bW
	}
	O = u
	cv = bg
bX:
	gw = m.G1
	if gw == 2 {
		goto bY
	}
	cw = bg
bZ:
	gD = m.G1
	if gD == 0 {
		goto b0
	}
	az = cv
	cx = bg
b1:
	gE = m.G1
	if gE == 0 {
		goto b2
	}
	bh = az
b3:
	gF = m.G1
	cy = 0
	if base.B2i32(gF == cy)|base.B2i32(cw == cy) != 0 {
		goto b4
	}
	cz = bh
b5:
	ae = cz
f:
	gI = m.G1
	if gI == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gU = m.G1
	if gU == 1 {
		g = u
		h = D
		i = J
		j = ay
		k = d
		l = 5
		goto a
	}
	z = cB
	goto af
bW:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cu)))
	gv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	O = gu
	cv = gv
	goto bX
b7:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = O
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bh
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 8
	cB = 0
	goto q
bY:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cw = gC
	goto bZ
b0:
	az = 1
	cx = base.B2i32(O == 0)
	goto b1
b2:
	if cx != 0 {
		ae = az
		goto f
	}
	if O&3 != 0 {
		ae = az
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	switch aA&31 - 1 {
	case 0:
		goto b8
	case 1, 2:
		goto b9
	default:
	}
	bh = aA
	goto b3
b9:
	ae = int32(uint32(aA) >> 16)
	goto f
b8:
	ae = int32(uint32(aA) >> 16)
	goto f
b4:
	m.StepsLeft = b - 1
	gG = Fn4806(m, O)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto b7
	}
	cz = gG
	goto b5
b6:
	gJ = *(*int32)(unsafe.Add(a, _consts[65]))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	cB = gK + ae*24
	goto q
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	goto ah
ai:
	bi = 0
	gX = m.G1
	if gX == 2 {
		goto ca
	}
	P = u
	cD = bi
cb:
	g4 = m.G1
	if g4 == 2 {
		goto cc
	}
	cE = bi
cd:
	hb = m.G1
	if hb == 0 {
		goto ce
	}
	aB = cD
	cF = bi
cf:
	hc = m.G1
	if hc == 0 {
		goto cg
	}
	bj = aB
ch:
	hd = m.G1
	cG = 0
	if base.B2i32(hd == cG)|base.B2i32(cE == cG) != 0 {
		goto ci
	}
	cH = bj
cj:
	af = cH
g:
	hg = m.G1
	if hg == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hq = m.G1
	if hq == 1 {
		g = u
		h = D
		i = J
		j = z
		k = d
		l = 6
		goto a
	}
	bk = cJ
	goto aj
ca:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 8
	g1 = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	g3 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	P = g2
	cD = g3
	goto cb
cl:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = 0
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = P
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = bj
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 8
	cJ = 0
	goto r
cc:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cE = ha
	goto cd
ce:
	aB = 1
	cF = base.B2i32(P == 0)
	goto cf
cg:
	if cF != 0 {
		af = aB
		goto g
	}
	if P&3 != 0 {
		af = aB
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	switch aC&31 - 1 {
	case 0:
		goto cm
	case 1, 2:
		goto cn
	default:
	}
	bj = aC
	goto ch
cn:
	af = int32(uint32(aC) >> 16)
	goto g
cm:
	af = int32(uint32(aC) >> 16)
	goto g
ci:
	m.StepsLeft = b - 1
	he = Fn4806(m, P)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		goto cl
	}
	cH = he
	goto cj
ck:
	cJ = base.B2i32(af == 2)
	goto r
ak:
	E = bk
	goto al
am:
	if E != 0 {
		cQ = u
		aH = D
		goto ar
	}
	ht = *(*int32)(unsafe.Add(a, uint32(u+16)))
	aD = ht
	ag = c + 12
	goto an
ao:
	cK = 0
	hv = m.G1
	if hv == 2 {
		goto co
	}
	bl = aD
	bm = 2769
	aF = ag
	cL = cK
cp:
	hE = m.G1
	if hE == 2 {
		goto cq
	}
	cM = cK
cr:
	hL = m.G1
	if hL == 0 {
		goto cs
	}
	bn = bm
	bo = cL
ct:
	hN = m.G1
	cN = 0
	if base.B2i32(hN == cN)|base.B2i32(cM == cN) != 0 {
		goto cu
	}
	cO = aF
cv:
	hQ = m.G1
	if hQ == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h0 = m.G1
	if h0 == 1 {
		g = aD
		h = ag
		i = E
		j = z
		k = d
		l = 7
		goto a
	}
	bq = cP
	goto ap
co:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 16
	hz = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	hB = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bl = hA
	bm = hB
	aF = hC
	cL = hD
	goto cp
cx:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = bp
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bl
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bo
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 16
	cP = 0
	goto s
cq:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	cM = hK
	goto cr
cs:
	hM = m.G0
	ah = hM - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bm
	bn = ah + 8
	bo = ah
	goto ct
cu:
	bp = 0
	m.StepsLeft = b - 1
	hO = Fn3958(m, bl, 2338, bp, bn, bp)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto cx
	}
	cO = hO
	goto cv
cw:
	m.G0 = bo + 16
	cP = cO
	goto s
as:
	aI = cQ
	goto at
au:
	m.StepsLeft = b - 1
	h4 = Fn4814(m, z, aH, aI)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		g = aI
		h = aH
		i = E
		j = z
		k = d
		l = 8
		goto a
	}
	cR = h4
	goto av
aw:
	cT = *(*int32)(unsafe.Add(a, _consts[22]))
	if cT != 0 {
		o = cT
		p = aJ
		q = E
		r = z
		s = d
		goto b
	}
	cU = c + 28
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	br = cV + 36
	h7 = *(*int32)(unsafe.Add(a, uint32(br)))
	cW = h7 - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = cW
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW
	h8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if h8 == 0 {
		goto cy
	}
cz:
	o = cU
	p = aJ
	q = E
	r = z
	s = d
	goto b
cy:
	*(*int32)(unsafe.Add(a, uint32(cV+32))) = 0
	goto cz
ay:
	if aK == 27 {
		o = n
		p = v
		q = A
		r = aK
		s = d
		goto b
	}
	cX = base.B2i32(d&1024 == 0)
	if d&1024 == 0 {
		o = n
		p = v
		q = A
		r = cX
		s = d
		goto b
	}
	bs = cX
	goto az
aA:
	bt = 0
	ib = m.G1
	if ib == 2 {
		goto cA
	}
	Q = n
	cZ = bt
cB:
	ij = m.G1
	if ij == 2 {
		goto cC
	}
	c0 = bt
cD:
	iq = m.G1
	if iq == 0 {
		goto cE
	}
	aL = cZ
	c1 = bt
cF:
	ir = m.G1
	if ir == 0 {
		goto cG
	}
	bu = aL
cH:
	is = m.G1
	c2 = 0
	if base.B2i32(is == c2)|base.B2i32(c0 == c2) != 0 {
		goto cI
	}
	c3 = bu
cJ:
	ai = c3
h:
	iv = m.G1
	if iv == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iH = m.G1
	if iH == 1 {
		g = n
		h = v
		i = A
		j = bs
		k = d
		l = 9
		goto a
	}
	x = c5
	goto aB
cA:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 8
	ig = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(cY)))
	ii = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	Q = ih
	cZ = ii
	goto cB
cL:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Q
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bu
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 8
	c5 = 0
	goto t
cC:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	c0 = ip
	goto cD
cE:
	aL = 1
	c1 = base.B2i32(Q == 0)
	goto cF
cG:
	if c1 != 0 {
		ai = aL
		goto h
	}
	if Q&3 != 0 {
		ai = aL
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch aM&31 - 1 {
	case 0:
		goto cM
	case 1, 2:
		goto cN
	default:
	}
	bu = aM
	goto cH
cN:
	ai = int32(uint32(aM) >> 16)
	goto h
cM:
	ai = int32(uint32(aM) >> 16)
	goto h
cI:
	m.StepsLeft = b - 1
	it = Fn4806(m, Q)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto cL
	}
	c3 = it
	goto cJ
cK:
	iw = *(*int32)(unsafe.Add(a, _consts[65]))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	c5 = ix + ai*24
	goto t
aC:
	aN = d
	goto aD
aE:
	m.StepsLeft = b - 1
	iK = Fn4803(m, n, 0, aN)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		g = n
		h = v
		i = A
		j = x
		k = aN
		l = 10
		goto a
	}
	B = iK
	goto aF
aG:
	if B == 0 {
		o = n
		p = v
		q = A
		r = x
		s = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c6
	F = c6
	goto aH
aI:
	bv = 0
	iO = m.G1
	if iO == 2 {
		goto cO
	}
	R = n
	c8 = bv
cP:
	iV = m.G1
	if iV == 2 {
		goto cQ
	}
	c9 = bv
cR:
	i2 = m.G1
	if i2 == 0 {
		goto cS
	}
	aO = c8
	da = bv
cT:
	i3 = m.G1
	if i3 == 0 {
		goto cU
	}
	bw = aO
cV:
	i4 = m.G1
	db = 0
	if base.B2i32(i4 == db)|base.B2i32(c9 == db) != 0 {
		goto cW
	}
	dc = bw
cX:
	aj = dc
i:
	i7 = m.G1
	if i7 == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jh = m.G1
	if jh == 1 {
		g = n
		h = v
		i = F
		j = x
		k = B
		l = 11
		goto a
	}
	bx = de
	goto aJ
cO:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(c7)))
	iU = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	R = iT
	c8 = iU
	goto cP
cZ:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = R
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = bw
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 8
	de = 0
	goto u
cQ:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	c9 = i1
	goto cR
cS:
	aO = 1
	da = base.B2i32(R == 0)
	goto cT
cU:
	if da != 0 {
		aj = aO
		goto i
	}
	if R&3 != 0 {
		aj = aO
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	switch aP&31 - 1 {
	case 0:
		goto c0
	case 1, 2:
		goto c1
	default:
	}
	bw = aP
	goto cV
c1:
	aj = int32(uint32(aP) >> 16)
	goto i
c0:
	aj = int32(uint32(aP) >> 16)
	goto i
cW:
	m.StepsLeft = b - 1
	i5 = Fn4806(m, R)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		goto cZ
	}
	dc = i5
	goto cX
cY:
	de = base.B2i32(aj == 2)
	goto u
aK:
	aQ = bx
	goto aL
aM:
	if aQ != 0 {
		dl = aQ
		aV = v
		goto aQ
	}
	jk = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aR = jk
	ak = c + 12
	goto aN
aO:
	df = 0
	jm = m.G1
	if jm == 2 {
		goto c2
	}
	by = aR
	bz = 2769
	aT = ak
	dg = df
c3:
	jv = m.G1
	if jv == 2 {
		goto c4
	}
	dh = df
c5:
	jC = m.G1
	if jC == 0 {
		goto c6
	}
	bA = bz
	bB = dg
c7:
	jE = m.G1
	di = 0
	if base.B2i32(jE == di)|base.B2i32(dh == di) != 0 {
		goto c8
	}
	dj = aT
c9:
	jH = m.G1
	if jH == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jR = m.G1
	if jR == 1 {
		g = aR
		h = ak
		i = F
		j = x
		k = B
		l = 12
		goto a
	}
	bD = dk
	goto aP
c2:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 16
	jq = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(aS)))
	js = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	by = jr
	bz = js
	aT = jt
	dg = ju
	goto c3
db:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = bC
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = by
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bB
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 16
	dk = 0
	goto v
c4:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	dh = jB
	goto c5
c6:
	jD = m.G0
	al = jD - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bz
	bA = al + 8
	bB = al
	goto c7
c8:
	bC = 0
	m.StepsLeft = b - 1
	jF = Fn3958(m, by, 2338, bC, bA, bC)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto db
	}
	dj = jF
	goto c9
da:
	m.G0 = bB + 16
	dk = dj
	goto v
aR:
	aW = dl
	goto aS
aT:
	m.StepsLeft = b - 1
	jV = Fn4814(m, x, aV, aW)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		g = aW
		h = aV
		i = F
		j = x
		k = B
		l = 13
		goto a
	}
	dm = jV
	goto aU
aV:
	m.G0 = c + 32
	m.StepsLeft = b
	return
aW:
	jZ = *(*int32)(unsafe.Add(a, _consts[64]))
	bE = jZ
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1016(m, bE, 16794602, 0)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		g = bE
		h = p
		i = q
		j = r
		k = s
		l = 14
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bY, bZ, b0, b1, b2, r, b3, b4, b5, b6, b7, b8, b9, c, e int32
	var g, a1, ax, a2, o, ca, cb, cc, cd, ce, cf, cg, f, ch, a3, a4 int32
	var ay, s, ci, a5, az, cj, ck, cl, cm, cn, a6, co, cp, y, a7, cq int32
	var cr, cs, ct, cu, cv, cw, a8, cx, W, a9, cy, X, aA, cz, ba, cA int32
	var cB, bb, J, cC, cD, cE, cF, cG, cH, cI, cJ, cK, bc, cL, cM, cN int32
	var bd, cO, d, cP, cQ, Y, cR, Z, cS, cT, be, cU, aa, cV, aB, bf int32
	var aC, cW, cX, cY, p, cZ, c0, bg, bh, bi, ab, ac, K, c1, bj, ad int32
	var ae, c2, c3, c4, c5, c6, c7, af, c8, c9, da, db, t, L, aD, ag int32
	var dc, dd, de, df, dg, dh, di, aE, dj, dk, dl, z, bk, bl, dm, bm int32
	var dn, do, ah, dp, bn, dq, aF, dr, ds, ai, dt, aG, du, dv, dw, dx int32
	var dy, N, dz, dA, dB, dC, aH, A, B, bo, dD, dE, dF, dG, dH, dI int32
	var dJ, O, dK, dL, bp, u, bq, dM, br, bs, dN, dO, aj, dP, bt, dQ int32
	var dR, P, dS, dT, dU, Q, ak, dV, dW, bu, dX, R, dY, aI, aJ, aK int32
	var dZ, d0, d1, bv, bw, bx, d2, d3, d4, al, am, an, ao, d5, d6, d7 int32
	var d8, d9, ea, S, eb, ec, ed, by, bz, ee, bA, ef, bB, bC, bD, eg int32
	var eh, ei, ej, ek, el, ap, em, en, eo, ep, aL, aM, eq, er, es, et int32
	var eu, ev, bE, ew, ex, aN, aO, ey, ez, eA, eB, eC, eD, eE, bF, eF int32
	var eG, eH, eI, aP, eJ, bG, eK, eL, eM, eN, eO, eP, eQ, eR, bH, eS int32
	var eT, eU, eV, bI, bJ, C, D, eW, aQ, eX, eY, bK, aq, aR, aS, ar int32
	var eZ, e0, e1, e2, aT, aU, aV, aW, e3, bL, e4, e5, e6, e7, e8, bM int32
	var e9, fa, T, aX, fb, fc, fd, fe, ff, fg, fh, U, fi, bN, fj, fk int32
	var as, fl, fm, bO, fn, V, fo, fp, fq, fr, at, au, fs, ft, fu, fv int32
	var fw, fx, bP, fy, fz, fA, fB, av, bQ, E, F, fC, fD, v, fE, fF int32
	var fG, bR, fH, aw, aY, fI, fJ, w, G, H, I, fK, bS, bT, bU, bV int32
	var fL, fM, aZ, fN, fO, fP, h, i, j, k, l, n, fQ, fR, fS, fT int32
	var fU, fV, x, fW, fX, fY int32
	var fZ, bW, bX, a0 int64
	_ = eK
	q = 0
	bY = m.G1
	if bY == 2 {
		goto m
	}
	c = l0
	e = l1
	g = l2
	a1 = q
	ax = q
	a2 = q
	o = q
n:
	ca = m.G1
	if ca == 2 {
		goto o
	}
	f = q
p:
	ch = m.G1
	if ch == 0 {
		goto q
	}
	ay = a1
	s = a2
r:
	ci = m.G1
	a5 = 0
	if base.B2i32(ci == a5)|base.B2i32(f == a5) != 0 {
		goto s
	}
	d = ay
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	Y = ax
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	Z = Y
x:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	aa = Z
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	aC = aa
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	p = aC
D:
	cZ = m.G1
	if cZ == 0 {
		goto E
	}
	ab = e
	ac = d
	K = o
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	ad = ab
	ae = ac
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	aL = ad
	aM = ae
K:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	bI = aL
	bJ = aM
	C = p
	D = K
N:
	eW = m.G1
	if eW == 0 {
		goto O
	}
	aS = bI
	ar = bJ
P:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	e1 = m.G1
	if e1 == 0 {
		goto S
	}
	aT = aS
	aU = ar
	aV = C
	aW = D
T:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	av = aT
	bQ = aU
	E = aV
	F = aW
W:
	fC = m.G1
	if fC == 0 {
		goto X
	}
	v = bQ
Y:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
	bR = av
aa:
	fH = m.G1
	if fH == 0 {
		goto ab
	}
	aY = bR
ac:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
ae:
	w = aY
	G = v
	H = E
	I = F
b:
	fK = m.G1
	if fK == 0 {
		goto af
	}
	bS = w
	bT = G
	bU = H
	bV = I
ag:
	fL = m.G1
	if fL == 0 {
		goto ah
	}
	aZ = c
ai:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	fP = m.G1
	if fP == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 28
	b2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = b3
	e = b9
	g = b4
	a1 = b5
	ax = b6
	a2 = b7
	o = b8
	goto n
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = n
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = l
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 28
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
	f = cg
	goto p
q:
	a3 = m.G0
	a4 = a3 - 16
	m.G0 = a4
	ay = a3
	s = a4
	goto r
s:
	az = 0
	cj = m.G1
	if cj == 2 {
		goto am
	}
	y = c
	a7 = az
an:
	cq = m.G1
	if cq == 2 {
		goto ao
	}
	a8 = az
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
	W = a7
	a9 = az
ar:
	cy = m.G1
	if cy == 0 {
		goto as
	}
	aA = W
at:
	cz = m.G1
	ba = 0
	if base.B2i32(cz == ba)|base.B2i32(a8 == ba) != 0 {
		goto au
	}
	bb = aA
av:
	J = bb
c:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 1 {
		h = c
		i = e
		j = ay
		k = ax
		l = o
		n = 0
		goto a
	}
	d = bd
	goto t
am:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(a6)))
	cp = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	y = co
	a7 = cp
	goto an
ax:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = y
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = aA
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	bd = 0
	goto g
ao:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a8 = cw
	goto ap
aq:
	W = 1
	a9 = base.B2i32(y == 0)
	goto ar
as:
	if a9 != 0 {
		J = W
		goto c
	}
	if y&3 != 0 {
		J = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	switch X&31 - 1 {
	case 0:
		goto ay
	case 1, 2:
		goto az
	default:
	}
	aA = X
	goto at
az:
	J = int32(uint32(X) >> 16)
	goto c
ay:
	J = int32(uint32(X) >> 16)
	goto c
au:
	m.StepsLeft = b - 1
	cA = Fn4806(m, y)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ax
	}
	bb = cA
	goto av
aw:
	cD = *(*int32)(unsafe.Add(a, _consts[65]))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bd = cE + J*24
	goto g
u:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	Y = base.B2i32(cQ == 4)
	goto v
w:
	if Y != 0 {
		av = e
		bQ = d
		E = Y
		F = o
		goto W
	}
	Z = s + 14
	goto x
y:
	m.StepsLeft = b - 1
	cT = Fn3899(m, d, e, Z)
	a = m.M
	b = m.StepsLeft
	be = 1
	cU = m.G1
	if cU == be {
		h = c
		i = e
		j = d
		k = Z
		l = o
		n = be
		goto a
	}
	aa = cT
	goto z
A:
	if aa != 0 {
		bI = e
		bJ = d
		C = aa
		D = o
		goto N
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	*(*uint16)(unsafe.Add(a, uint32(s)+14)) = uint16(aB)
	bf = base.B2i32(aB == 65535)
	if aB == 65535 {
		bS = e
		bT = d
		bU = bf
		bV = o
		goto ag
	}
	aC = bf
	goto B
C:
	m.StepsLeft = b - 1
	cX = Fn3897(m, d, c, e)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		h = c
		i = e
		j = d
		k = aC
		l = o
		n = 2
		goto a
	}
	p = cX
	goto D
E:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if c0 == 4 {
		aT = e
		aU = d
		aV = p
		aW = o
		goto T
	}
	bg = 12
	bh = *(*int32)(unsafe.Add(a, uint32(p+bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+bg)))
	ab = bh
	ac = bi
	K = base.B2i32(bh == bi)
	goto F
G:
	if K != 0 {
		aL = ab
		aM = ac
		goto K
	}
	bj = 65535
	ad = ab & bj
	ae = ac & bj
	goto H
I:
	c3 = m.G1
	if c3 == 2 {
		goto aA
	}
	t = c
	L = ad
	aD = q
	ag = ae
aB:
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	aE = q
aD:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto aE
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	z = t + 8
	bk = base.B2i32(dl&32 == 0)
aF:
	if bk != 0 {
		goto aG
	}
	bl = 1
aH:
	if bl != 0 {
		goto aI
	}
	aF = L
aJ:
	dr = m.G1
	if dr == 0 {
		goto aK
	}
	ai = t
aL:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(aE == 1) != 0 {
		goto aM
	}
	bA = ai
aN:
	ef = m.G1
	if ef == 0 {
		goto aO
	}
f:
	ep = m.G1
	if ep == 1 {
		h = c
		i = ad
		j = ae
		k = p
		l = K
		n = 3
		goto a
	}
	goto J
aA:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(af)))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	da = *(*int32)(unsafe.Add(a, uint32(af)+4))
	db = *(*int32)(unsafe.Add(a, uint32(af)+8))
	t = c8
	L = db
	aD = c9
	ag = da
	goto aB
h:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bD
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bB
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = z
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	goto f
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aE = di
	goto aD
aE:
	z = aD
	bk = aD
	goto aF
aG:
	bl = dj
	goto aH
aI:
	dm = m.G1
	bm = 0
	if base.B2i32(dm == bm)|base.B2i32(aE == bm) != 0 {
		goto aP
	}
	ah = L
aQ:
	dp = m.G1
	if dp == 0 {
		goto aR
	}
	aF = ah
	goto aJ
aP:
	m.StepsLeft = b - 1
	dn = Fn1544(m, L, 4)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bB = t
		bC = L
		bD = 0
		goto h
	}
	ah = dn
	goto aQ
aR:
	if ag == 0 {
		goto i
	}
	bn = ag << 2
	if bn == 0 {
		goto i
	}
	base.MemoryCopy(m, ah, z, bn)
i:
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dq & -8193
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	goto f
aK:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = ds
	goto aL
aM:
	aG = 0
	du = m.G1
	if du == 2 {
		goto aS
	}
	aH = ai
	A = aF
	B = 4
	bo = aG
	bW = 0
aT:
	dD = m.G1
	if dD == 2 {
		goto aU
	}
	O = aG
aV:
	dK = m.G1
	if dK == 0 {
		goto aW
	}
	u = bo
	bq = aG
	a0 = bW
aX:
	dM = m.G1
	if dM == 0 {
		goto aY
	}
	aj = aH
aZ:
	dP = m.G1
	bt = 0
	if base.B2i32(dP == bt)|base.B2i32(O == bt) != 0 {
		goto a0
	}
a1:
	dR = m.G1
	if dR == 0 {
		goto a2
	}
	P = aj
a3:
	dS = m.G1
	if dS == 0 {
		goto a4
	}
	Q = A
	ak = B
a5:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(O == 1) != 0 {
		goto a6
	}
	R = ak
a7:
	dY = m.G1
	if dY == 0 {
		goto a8
	}
	aI = P
	aJ = Q
	aK = R
a9:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(O == 2) != 0 {
		goto ba
	}
bb:
	d1 = m.G1
	if d1 == 0 {
		goto bc
	}
	bv = aI
	bw = aJ
	bx = aK
bd:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(O == 3) != 0 {
		goto be
	}
bf:
	d4 = m.G1
	if d4 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bz = 1
	ee = m.G1
	if ee == bz {
		bB = ai
		bC = aF
		bD = bz
		goto h
	}
	bA = by
	goto aN
aS:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 24
	dy = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	dA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fZ = *(*int64)(unsafe.Add(a, uint32(N)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aH = dz
	A = dC
	B = dA
	bo = dB
	bW = fZ
	goto aT
d:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ao
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(S))) = al
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = a0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
	by = 0
	goto j
aU:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	O = dJ
	goto aV
aW:
	dL = m.G0
	bp = dL - 16
	m.G0 = bp
	bX = base.I64_extend_i32_u(A) * base.I64_extend_i32_u(B)
	u = bp
	bq = base.B2i32(int64(uint64(bX)>>32) == 0)
	a0 = bX
	goto aX
aY:
	if bq != 0 {
		P = aH
		goto a3
	}
	br = *(*int32)(unsafe.Add(a, _consts[25]))
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	if bs != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	aj = br
	goto aZ
bh:
	dN = *(*int32)(unsafe.Add(a, uint32(bs+552)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+12))))
	if dO&32 != 0 {
		aI = br
		aJ = A
		aK = B
		goto a9
	}
	goto bi
a0:
	m.StepsLeft = b - 1
	Fn1433(m, aj, 16781206, u)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		al = aj
		am = A
		an = B
		ao = 0
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dT = *(*int32)(unsafe.Add(a, _consts[8]))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+552)))
	Q = dU
	ak = base.I32_wrap_i64(a0)
	goto a5
a6:
	m.StepsLeft = b - 1
	dW = Fn1473(m, Q, P, ak)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dX = m.G1
	if dX == bu {
		al = P
		am = Q
		an = ak
		ao = bu
		goto d
	}
	R = dW
	goto a7
a8:
	if R == 0 {
		bv = P
		bw = Q
		bx = R
		goto bd
	}
	m.G0 = u + 16
	by = R
	goto j
ba:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		al = aI
		am = aJ
		an = aK
		ao = 2
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		al = bv
		am = bw
		an = bx
		ao = 3
		goto d
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	goto f
L:
	er = m.G1
	if er == 2 {
		goto bj
	}
	aN = c
	aO = p
bk:
	ey = m.G1
	if ey == 2 {
		goto bl
	}
	bF = 0
bm:
	eF = m.G1
	if eF == 0 {
		goto bn
	}
	aP = aO
bo:
	eJ = m.G1
	bG = 0
	if base.B2i32(eJ == bG)|base.B2i32(bF == bG) != 0 {
		goto bp
	}
k:
	eV = m.G1
	if eV == 1 {
		h = c
		i = aL
		j = aM
		k = p
		l = K
		n = 4
		goto a
	}
	goto M
bj:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	ex = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	aN = ew
	aO = ex
	goto bk
bq:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aN
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aP
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	goto k
bl:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bF = eE
	goto bm
bn:
	eG = *(*int32)(unsafe.Add(a, _consts[65]))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = base.I32_div_s(aO-eH, int32(24))
	aP = eI & 65535
	goto bo
bp:
	m.StepsLeft = b - 1
	eK = Fn4811(m, aN, aP)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		goto bq
	}
	goto k
O:
	aQ = c + 8
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eX&32 != 0 {
		goto br
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bK = eY
bs:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	*(*int32)(unsafe.Add(a, uint32(bK+aq<<2))) = g
	if g == 0 {
		w = aq
		G = aQ
		H = C
		I = D
		goto b
	}
	aR = g & 3
	if aR != 0 {
		w = aq
		G = aR
		H = C
		I = D
		goto b
	}
	aS = aq
	ar = aR
	goto P
br:
	bK = aQ
	goto bs
Q:
	m.StepsLeft = b - 1
	Fn1499(m, c, g)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		h = c
		i = aS
		j = ar
		k = C
		l = D
		n = 5
		goto a
	}
	goto R
S:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	w = e2
	G = ar
	H = C
	I = D
	goto b
U:
	bL = 0
	e4 = m.G1
	if e4 == 2 {
		goto bt
	}
	T = c
	aX = bL
bu:
	fb = m.G1
	if fb == 2 {
		goto bv
	}
	U = bL
bw:
	fi = m.G1
	bN = 0
	if base.B2i32(fi == bN)|base.B2i32(U == bN) != 0 {
		goto bx
	}
	as = aX
by:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(U == 1) != 0 {
		goto bz
	}
	V = as
bA:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(U == 2) != 0 {
		goto bB
	}
bC:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(U == 3) != 0 {
		goto bD
	}
l:
	fB = m.G1
	if fB == 1 {
		h = c
		i = aT
		j = aU
		k = aV
		l = aW
		n = 6
		goto a
	}
	goto V
bt:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 8
	e8 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	fa = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	T = e9
	aX = fa
	goto bu
e:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = au
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = T
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = at
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	goto l
bv:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	U = fh
	goto bw
bx:
	m.StepsLeft = b - 1
	fj = Fn4770(m, T)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		at = aX
		au = 0
		goto e
	}
	as = fj
	goto by
bz:
	m.StepsLeft = b - 1
	fm = Fn3938(m, as)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fn = m.G1
	if fn == bO {
		at = as
		au = bO
		goto e
	}
	V = fm
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4771(m, T, 2767, V)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		at = V
		au = 2
		goto e
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4772(m, T, V)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		at = V
		au = 3
		goto e
	}
	goto l
X:
	fD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = fD
	goto Y
Z:
	m.StepsLeft = b - 1
	fF = Fn3947(m, v, av, g)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		h = c
		i = av
		j = v
		k = E
		l = F
		n = 7
		goto a
	}
	bR = fF
	goto aa
ab:
	aw = 0
	if g == aw {
		w = aw
		G = v
		H = E
		I = F
		goto b
	}
	if g&3 != 0 {
		w = aw
		G = v
		H = E
		I = F
		goto b
	}
	aY = aw
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1499(m, c, g)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = aY
		j = v
		k = E
		l = F
		n = 8
		goto a
	}
	goto ae
af:
	m.G0 = s + 16
	m.StepsLeft = b
	return w & 65535
ah:
	fM = *(*int32)(unsafe.Add(a, _consts[25]))
	aZ = fM
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1016(m, aZ, 16798563, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = aZ
		i = bS
		j = bT
		k = bU
		l = bV
		n = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bB, bC, bD, bE, bF, j, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var t, c, z, g, f, k, aS, A, as, bP, bQ, bR, bS, bT, bU, bV int32
	var u, bW, aT, bX, S, aU, bY, bZ, b0, T, d, b1, aV, b2, b3, b4 int32
	var U, l, b5, aW, b6, V, W, v, b7, aX, b8, b9, B, ca, cb, cc int32
	var cd, ce, cf, cg, ch, X, ci, cj, ck, cl, cm, cn, co, cp, aY, cq int32
	var cr, aZ, cs, ct, cu, cv, cw, cx, a0, cy, cz, cA, cB, cC, a1, a2 int32
	var cD, h, cE, cF, a3, cG, a4, cH, Y, at, C, au, cI, p, av, a5 int32
	var a6, D, a7, a8, cJ, cK, a9, cL, cM, cN, ba, cO, bb, Z, aw, bc int32
	var cP, cQ, bd, be, aa, ax, ay, bf, bg, bh, bi, bj, bk, ab, e, q int32
	var ac, r, o, cR, az, i, cS, aA, aB, bl, bm, aC, w, bn, bo, bp int32
	var E, bq, x, br, s, ad, cT, bs, cU, ae, bt, F, aD, aE, cV, cW int32
	var cX, af, ag, ah, ai, aj, aF, aG, aH, cY, cZ, c0, bu, ak, al, am int32
	var an, G, ao, ap, aq, c1, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, c2 int32
	var bv, c3, c4, c5, c6, c7, c8, c9, bw, da, db, dc, dd, de, df, dg int32
	var bx, dh, di, aR, dj, by, bz, dk, dl, dm, dn, do, dp, dq, bA, dr int32
	var ds, dt, du, dv, dw, dx, H, I, J, K, L, N, O, P, Q, R int32
	var dy, dz, dA, dB, dC, dD, n, dE, dF, dG int32
	var ar int64
	y = 0
	bB = m.G1
	if bB == 2 {
		goto g
	}
	t = l0
	c = l1
	z = l2
	g = l3
	f = l4
	k = l5
	aS = y
	A = y
	as = y
h:
	bP = m.G1
	if bP == 2 {
		goto i
	}
	u = y
j:
	bW = m.G1
	if bW == 0 {
		goto k
	}
	S = aS
	aU = y
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	T = S
	d = as
n:
	b1 = m.G1
	aV = 0
	if base.B2i32(b1 == aV)|base.B2i32(u == aV) != 0 {
		goto o
	}
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	U = z
	l = T
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	V = t
	W = U
	v = A
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	B = V
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	h = k
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	bg = B
	bh = W
	bi = g
	bj = l
	bk = v
z:
	ab = bg
	e = bh
	q = bi
	ac = h
	r = bj
	o = bk
b:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	E = ab
	bq = e
	x = q
	br = ac
	s = r
	ad = o
B:
	cT = m.G1
	if cT == 0 {
		goto C
	}
	F = c
	aD = bq
	aE = br
D:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(u == 2) != 0 {
		goto E
	}
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	af = E
	ag = F
	ah = aD
	ai = x
	aj = aE
	aF = s
	aG = ad
	aH = d
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(u == 3) != 0 {
		goto I
	}
	bu = aj
J:
	ak = af
	al = ag
	am = ah
	an = ai
	G = bu
	ao = aF
	ap = aG
	aq = aH
c:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
	aI = ak
	aJ = al
	aK = am
	aL = an
	aM = f
	aN = G
	aO = ao
	aP = ap
	aQ = aq
d:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 4) != 0 {
		goto L
	}
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 36
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+32))
	t = bG
	c = bH
	z = bI
	g = bJ
	f = bK
	k = bL
	aS = bM
	A = bO
	as = bN
	goto h
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = R
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = P
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 36
	m.StepsLeft = b
	return 0
i:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	u = bV
	goto j
k:
	aT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aT+12))))
	S = aT
	aU = bX & 8574
	goto l
m:
	if aU != 0 {
		af = t
		ag = c
		ah = z
		ai = g
		aj = k
		aF = S
		aG = A
		aH = as
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(S+20)))
	T = b0
	d = bZ
	goto n
o:
	m.StepsLeft = b - 1
	Fn5176(m, d, c, z, T)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		H = t
		I = c
		J = z
		K = g
		L = f
		N = k
		O = T
		P = A
		Q = d
		R = 0
		goto a
	}
	goto p
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = base.B2i32(k == 0)
	l = b4
	goto r
s:
	if U != 0 {
		E = t
		bq = U
		x = g
		br = k
		s = l
		ad = A
		goto B
	}
	aW = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	V = base.B2i32(l == aW)
	W = aW
	v = b6
	goto t
u:
	if V == 0 {
		goto O
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	b8 = base.B2i32(aX&129 != 1)
	if aX&129 != 1 {
		ab = b8
		e = W
		q = g
		ac = k
		r = l
		o = v
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = b9
	goto v
O:
	ab = V
	e = l
	q = g
	ac = k
	r = l
	o = v
	goto b
w:
	cb = m.G1
	if cb == 2 {
		goto P
	}
	X = B
Q:
	ci = m.G1
	cj = m.G1
	if cj == 2 {
		goto R
	}
	aY = 0
S:
	if base.B2i32(ci == 0)|base.B2i32(aY == 0) != 0 {
		goto T
	}
	aZ = X
U:
	cs = m.G1
	if cs == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a2 = 1
	cD = m.G1
	if cD == a2 {
		H = B
		I = c
		J = W
		K = g
		L = f
		N = k
		O = l
		P = v
		Q = d
		R = a2
		goto a
	}
	h = a1
	goto x
P:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	X = ch
	goto Q
W:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + a0
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = X
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + a0
	a1 = 0
	goto e
R:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aY = cp
	goto S
T:
	m.StepsLeft = b - 1
	cq = Fn2847(m, X, 7, 16779354, 3249)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto W
	}
	aZ = cq
	goto U
V:
	a1 = aZ
	goto e
y:
	if h == 2 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4&8192 != 0 {
		goto Y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	Y = cH
Z:
	at = *(*int32)(unsafe.Add(a, uint32(g+8)))
	C = *(*int32)(unsafe.Add(a, uint32(at+20)))
	au = C << 2
	cI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(d) <= uint32(au+cI+28) {
		aI = B
		aJ = c
		aK = Y
		aL = C
		aM = f
		aN = h
		aO = au
		aP = at
		aQ = d
		goto d
	}
	if Y < C {
		goto aa
	}
	p = C
ab:
	if p <= 0 {
		goto ac
	}
	av = h + 8
	a5 = 0
	if p != 1 {
		goto ad
	}
	aw = a5
ae:
	bc = aw << 2
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cP&32 != 0 {
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bd = cQ
ag:
	be = *(*int32)(unsafe.Add(a, uint32(bd+bc)))
	*(*int32)(unsafe.Add(a, uint32(f+bc))) = be
	aa = p
	ax = be
	ay = aw
f:
	bf = c + 16
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa
	bg = bf
	bh = aa
	bi = ax
	bj = ay
	bk = at
	goto z
X:
	cF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	a3 = c + 16
	cG = *(*int32)(unsafe.Add(a, uint32(a3)))
	ab = a3
	e = cG
	q = g
	ac = h
	r = l
	o = cF
	goto b
Y:
	Y = int32(uint32(a4)>>15) & 127
	goto Z
aa:
	p = Y
	goto ab
ac:
	aa = 0
	ax = C
	ay = au
	goto f
ad:
	a6 = h + 16
	D = 4
	a7 = a5
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = D + f
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cJ&32 != 0 {
		goto ai
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a6)))
	a9 = cK
aj:
	cL = *(*int32)(unsafe.Add(a, uint32(a9+D-4)))
	*(*int32)(unsafe.Add(a, uint32(a8-4))) = cL
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cM&32 != 0 {
		goto ak
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a6)))
	ba = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(ba+D)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cO
	bb = D + 8
	Z = a7 + 2
	if p&2147483646 != Z {
		D = bb
		a7 = Z
		goto ah
	}
	if p&1 == 0 {
		aa = p
		ax = bb
		ay = Z
		goto f
	}
	aw = Z
	goto ae
ai:
	a9 = av
	goto aj
ak:
	ba = av
	goto al
af:
	bd = av
	goto ag
A:
	az = 0
	i = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if e == i {
		ak = i
		al = c
		am = e
		an = q
		G = az
		ao = r
		ap = o
		aq = d
		goto c
	}
	if e < i {
		goto am
	}
	if e <= i {
		ak = i
		al = c
		am = e
		an = q
		G = az
		ao = r
		ap = o
		aq = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	m.StepsLeft = b
	return 0
am:
	cS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(d) <= uint32(cS+i<<2+28) {
		aI = i
		aJ = c
		aK = e
		aL = q
		aM = f
		aN = az
		aO = r
		aP = o
		aQ = d
		goto d
	}
	aA = (i - e) & 7
	if aA != 0 {
		goto an
	}
	aC = e
ao:
	if uint32(e-i) <= 4294967288 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	m.StepsLeft = b
	return 0
an:
	aB = f + e<<2
	bl = aA
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 2
	bm = bl - 1
	if bm != 0 {
		aB = aB + 4
		bl = bm
		goto ar
	}
	aC = e + aA
	goto ao
ap:
	w = f + aC<<2
	bn = i - aC
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 8589934594
	*(*int64)(unsafe.Add(a, uint32(w))) = ar
	*(*int64)(unsafe.Add(a, uint32(w+24))) = ar
	*(*int64)(unsafe.Add(a, uint32(w+16))) = ar
	bo = 8
	*(*int64)(unsafe.Add(a, uint32(w+bo))) = ar
	bp = bn - bo
	if bp != 0 {
		w = w + 32
		bn = bp
		goto as
	}
	goto aq
C:
	bs = 0
	cU = *(*int32)(unsafe.Add(a, uint32(x+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(cU+20)))
	bt = base.B2i32(s == ae)
	if s == ae {
		ak = E
		al = ae
		am = bt
		an = x
		G = bs
		ao = s
		ap = ad
		aq = d
		goto c
	}
	F = ae
	aD = bt
	aE = bs
	goto D
E:
	m.StepsLeft = b - 1
	Fn5200(m, E, x, s, F, F)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		H = E
		I = F
		J = aD
		K = x
		L = f
		N = aE
		O = s
		P = ad
		Q = d
		R = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	cZ = Fn5209(m, af, ai, ag, ah, f, aj)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		H = af
		I = ag
		J = ah
		K = ai
		L = f
		N = aj
		O = aF
		P = aG
		Q = aH
		R = 3
		goto a
	}
	bu = cZ
	goto J
K:
	m.StepsLeft = b
	return G
L:
	bv = 0
	c3 = m.G1
	if c3 == 2 {
		goto at
	}
	bw = bv
au:
	da = m.G1
	if da == 2 {
		goto av
	}
	bx = bv
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	aR = bw
ay:
	dj = m.G1
	by = 0
	if base.B2i32(dj == by)|base.B2i32(bx == by) != 0 {
		goto az
	}
aA:
	dl = m.G1
	if dl == 0 {
		goto aB
	}
aC:
	dw = m.G1
	if dw == 1 {
		H = aI
		I = aJ
		J = aK
		K = aL
		L = aM
		N = aN
		O = aO
		P = aP
		Q = aQ
		R = 4
		goto a
	}
	goto M
at:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bw = c9
	goto au
aD:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bA = 4
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bA
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aR
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + bA
	goto aC
av:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bx = dg
	goto aw
ax:
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = di
	goto ay
az:
	bz = 1
	m.StepsLeft = b - 1
	Fn4899(m, aR, bz)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == bz {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5145(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aL, aM, aN, aO, aP, F, aQ, aR, aS, c, aa, G, aT, aU, aV int32
	var aW, aX, aY, aZ, d, a0, ab, a1, a2, n, a3, ac, ad, a4, a5, a6 int32
	var a7, a8, ae, a9, ba, h, H, bb, bc, bd, be, bf, bg, bh, I, bi int32
	var bj, af, J, ag, ah, bk, ai, bl, bm, bn, K, bo, aj, bp, ak, al int32
	var bq, br, bs, bt, bu, bv, am, bw, bx, by, bz, bA, bB, i, bC, bD int32
	var o, bE, an, bF, bG, bH, j, bI, bJ, bK, ao, bL, bM, p, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, L, bV, bW, bX, bY, bZ, b0, b1, b2, ap int32
	var b3, b4, b5, b6, b7, b8, aq, b9, ca, cb, cc, cd, ce, N, cf, cg int32
	var ch, q, ci, cj, ck, cl, r, cm, cn, co, cp, s, cq, cr, cs, ct int32
	var t, cu, cv, cw, cx, u, cy, cz, cA, cB, v, cC, cD, cE, cF, w int32
	var cG, cH, cI, cJ, ar, x, as, at, cK, au, cL, cM, cN, cO, cP, av int32
	var cQ, cR, k, O, cS, cT, cU, cV, cW, cX, cY, P, cZ, c0, aw, Q int32
	var ax, ay, c1, az, c2, c3, c4, R, c5, aA, c6, aB, aC, c7, c8, c9 int32
	var da, db, dc, aD, dd, de, df, dg, dh, di, y, dj, dk, dl, dm, z int32
	var dn, do, dp, dq, A, dr, ds, dt, du, B, dv, dw, dx, dy, C, dz int32
	var dA, dB, dC, dD, dE, dF, dG, S, dH, dI, dJ, T, aE, aF, dK, dL int32
	var dM, dN, dO, dP, dQ, aG, dR, D, U, dS, aH, aI, E, l, aJ, dT int32
	var dU, V, dV, dW, W, dX, aK, dY, dZ, X, d0, d1, d2, d3, d4, d5 int32
	var d6, Y, d7, d8, d9, ea, e, f, eb, ec, ed, ee, ef, eg, Z, eh int32
	var ei, ej int32
	g = 0
	aL = m.G1
	if aL == 2 {
		goto j
	}
	c = l0
	aa = g
	G = g
k:
	aT = m.G1
	if aT == 2 {
		goto l
	}
	d = g
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	n = aa
o:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(d == ac) != 0 {
		goto p
	}
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	i = n
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	o = i
u:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	j = o
y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	bK = m.G1
	if bK == 0 {
		N = j
		goto e
	}
	ao = j
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	p = ao
D:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	N = p
e:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	q = N
H:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	ck = m.G1
	if ck == 0 {
		goto K
	}
	r = q
L:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	co = m.G1
	if co == 0 {
		goto O
	}
	s = r
P:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	cs = m.G1
	if cs == 0 {
		goto S
	}
	t = s
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(d == 7) != 0 {
		goto U
	}
V:
	cw = m.G1
	if cw == 0 {
		goto W
	}
	u = t
X:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 8) != 0 {
		goto Y
	}
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	v = u
ab:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 9) != 0 {
		goto ac
	}
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	w = v
af:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(d == 10) != 0 {
		goto ag
	}
ah:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto ai
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+132)))
	x = ar
	as = base.B2i32(ar == 0)
aj:
	if as != 0 {
		goto ak
	}
	at = 1
al:
	if at != 0 {
		goto am
	}
an:
	dh = m.G1
	if dh == 0 {
		goto ao
	}
	y = x
ap:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 12) != 0 {
		goto aq
	}
ar:
	dl = m.G1
	if dl == 0 {
		goto as
	}
	z = y
at:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 13) != 0 {
		goto au
	}
av:
	dp = m.G1
	if dp == 0 {
		goto aw
	}
	A = z
ax:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 14) != 0 {
		goto ay
	}
az:
	dt = m.G1
	if dt == 0 {
		goto aA
	}
	B = A
aB:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 15) != 0 {
		goto aC
	}
aD:
	dx = m.G1
	if dx == 0 {
		goto aE
	}
	C = B
aF:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 16) != 0 {
		goto aG
	}
aH:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 17) != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b
	return
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	aR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = aQ
	aa = aR
	G = aS
	goto k
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = f
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = G
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	m.StepsLeft = b
	return
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	d = aZ
	goto m
n:
	ab = 24
	a1 = *(*int32)(unsafe.Add(a, uint32(c+ab)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+ab)))
	n = a2
	goto o
p:
	ad = 0
	a4 = m.G1
	if a4 == 2 {
		goto aK
	}
	h = n
	H = ad
aL:
	bb = m.G1
	if bb == 2 {
		goto aM
	}
	I = ad
aN:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto aO
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+12)))
	J = af
	ag = base.B2i32(af == 0)
aP:
	if ag != 0 {
		goto aQ
	}
	ah = 1
aR:
	if ah != 0 {
		goto aS
	}
aT:
	bn = m.G1
	if bn != 0 {
		goto aU
	}
	K = h + 44
aV:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(I == 1) != 0 {
		goto aW
	}
c:
	bz = m.G1
	if bz == 1 {
		e = n
		f = 0
		goto a
	}
	goto q
aK:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	h = a9
	H = ba
	goto aL
f:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = al
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto c
aM:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	I = bh
	goto aN
aO:
	J = H
	ag = H
	goto aP
aQ:
	ah = bi
	goto aR
aS:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(I == ai) != 0 {
		goto aX
	}
aY:
	bm = m.G1
	if bm == 0 {
		goto c
	}
	goto aT
aX:
	m.StepsLeft = b - 1
	Fn1466(m, J)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ak = h
		al = 0
		goto f
	}
	goto aY
aU:
	K = h
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5144(m, K)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bp = m.G1
	if bp == aj {
		ak = K
		al = aj
		goto f
	}
	goto c
r:
	bB = *(*int32)(unsafe.Add(a, uint32(c+124)))
	i = bB - 1
	goto s
t:
	switch i {
	case 0, 1:
	case 2:
		ao = i
		goto B
	default:
		N = i
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+112)))
	o = bD
	goto u
v:
	m.StepsLeft = b - 1
	Fn1469(m, o)
	a = m.M
	b = m.StepsLeft
	an = 1
	bF = m.G1
	if bF == an {
		e = o
		f = an
		goto a
	}
	goto w
x:
	bH = *(*int32)(unsafe.Add(a, uint32(c+116)))
	j = bH
	goto y
z:
	m.StepsLeft = b - 1
	Fn1469(m, j)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		e = j
		f = 2
		goto a
	}
	goto A
C:
	bM = *(*int32)(unsafe.Add(a, uint32(c+116)))
	p = bM
	goto D
E:
	bO = m.G1
	if bO == 2 {
		goto aZ
	}
	L = p
a0:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto a1
	}
	ap = 0
a2:
	if base.B2i32(bV == 0)|base.B2i32(ap == 0) != 0 {
		goto a3
	}
g:
	ce = m.G1
	if ce == 1 {
		e = p
		f = 3
		goto a
	}
	goto F
aZ:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	L = bU
	goto a0
a4:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aq
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = L
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aq
	goto g
a1:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ap = b2
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1471(m, L)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto a4
	}
	goto g
G:
	cg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	q = ch
	goto H
I:
	m.StepsLeft = b - 1
	Fn1469(m, q)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		e = q
		f = 4
		goto a
	}
	goto J
K:
	cl = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	r = cl
	goto L
M:
	m.StepsLeft = b - 1
	Fn1469(m, r)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		e = r
		f = 5
		goto a
	}
	goto N
O:
	cp = *(*int32)(unsafe.Add(a, uint32(c+68)))
	s = cp
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1469(m, s)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		e = s
		f = 6
		goto a
	}
	goto R
S:
	ct = *(*int32)(unsafe.Add(a, uint32(c+72)))
	t = ct
	goto T
U:
	m.StepsLeft = b - 1
	Fn1469(m, t)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		e = t
		f = 7
		goto a
	}
	goto V
W:
	cx = *(*int32)(unsafe.Add(a, uint32(c+76)))
	u = cx
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1469(m, u)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		e = u
		f = 8
		goto a
	}
	goto Z
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(c+44)))
	v = cB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1469(m, v)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		e = v
		f = 9
		goto a
	}
	goto ad
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(c+48)))
	w = cF
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1469(m, w)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		e = w
		f = 10
		goto a
	}
	goto ah
ai:
	x = w
	as = G
	goto aj
ak:
	at = cI
	goto al
am:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 11) != 0 {
		goto a5
	}
a6:
	goto an
a5:
	au = 0
	cL = m.G1
	if cL == 2 {
		goto a7
	}
	k = x
	O = au
a8:
	cS = m.G1
	if cS == 2 {
		goto a9
	}
	P = au
ba:
	cZ = m.G1
	c0 = m.G1
	if c0 != 0 {
		goto bb
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Q = aw
	ax = base.B2i32(aw == 0)
bc:
	if ax != 0 {
		goto bd
	}
	ay = 1
be:
	if ay != 0 {
		goto bf
	}
bg:
	c4 = m.G1
	if c4 != 0 {
		goto bh
	}
	R = k + 44
bi:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(P == 1) != 0 {
		goto bj
	}
d:
	dg = m.G1
	if dg == 1 {
		e = x
		f = 11
		goto a
	}
	goto a6
a7:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	k = cQ
	O = cR
	goto a8
h:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aC
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Q
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	goto d
a9:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	P = cY
	goto ba
bb:
	Q = O
	ax = O
	goto bc
bd:
	ay = cZ
	goto be
bf:
	c1 = m.G1
	az = 0
	if base.B2i32(c1 == az)|base.B2i32(P == az) != 0 {
		goto bk
	}
bl:
	c3 = m.G1
	if c3 == 0 {
		goto d
	}
	goto bg
bk:
	m.StepsLeft = b - 1
	Fn1466(m, Q)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aB = k
		aC = 0
		goto h
	}
	goto bl
bh:
	R = k
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5144(m, R)
	a = m.M
	b = m.StepsLeft
	aA = 1
	c6 = m.G1
	if c6 == aA {
		aB = R
		aC = aA
		goto h
	}
	goto d
ao:
	di = *(*int32)(unsafe.Add(a, uint32(c+128)))
	y = di
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1469(m, y)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		e = y
		f = 12
		goto a
	}
	goto ar
as:
	dm = *(*int32)(unsafe.Add(a, uint32(c+36)))
	z = dm
	goto at
au:
	m.StepsLeft = b - 1
	Fn1469(m, z)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		e = z
		f = 13
		goto a
	}
	goto av
aw:
	dq = *(*int32)(unsafe.Add(a, uint32(c+92)))
	A = dq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1469(m, A)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		e = A
		f = 14
		goto a
	}
	goto az
aA:
	du = *(*int32)(unsafe.Add(a, uint32(c+144)))
	B = du
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1469(m, B)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		e = B
		f = 15
		goto a
	}
	goto aD
aE:
	dy = *(*int32)(unsafe.Add(a, uint32(c+136)))
	C = dy
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1469(m, C)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		e = C
		f = 16
		goto a
	}
	goto aH
aI:
	dC = m.G1
	if dC == 2 {
		goto bm
	}
	T = c
	aE = g
	aF = g
bn:
	dK = m.G1
	if dK == 2 {
		goto bo
	}
	aG = g
bp:
	dR = m.G1
	if dR == 0 {
		goto bq
	}
	aH = T
	aI = aE
	E = aF
br:
	l = aH
	aJ = aI
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = m.G1
	if dT == 0 {
		goto bt
	}
	V = aJ
bu:
	dV = m.G1
	if dV == 0 {
		goto bv
	}
	W = V
bw:
	dX = m.G1
	aK = 0
	if base.B2i32(dX == aK)|base.B2i32(aG == aK) != 0 {
		goto bx
	}
i:
	dZ = m.G1
	if dZ == 0 {
		goto by
	}
b:
	ea = m.G1
	if ea == 1 {
		e = C
		f = 17
		goto a
	}
	goto aJ
bm:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 12
	dG = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	dI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = dH
	aE = dI
	aF = dJ
	goto bn
bz:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = l
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = E
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	goto b
bo:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aG = dQ
	goto bp
bq:
	D = T + 100
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	dS = base.B2i32(U == D)
	if U == D {
		goto b
	}
	aH = U
	aI = dS
	E = D
	goto br
bt:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	V = base.B2i32(dU&1 == 0)
	goto bu
bv:
	if V != 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	W = dW
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1469(m, W)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto bz
	}
	goto i
by:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	d0 = base.B2i32(E != X)
	if E != X {
		l = X
		aJ = d0
		goto bs
	}
	goto b
	goto b
}
func Fn5619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var I, br, bs, bt, bu, bv, F, bw, bx, by, bz, bA, bB, bC, b, g int32
	var h, i, an, ao, D, bD, bE, bF, bG, bH, bI, bJ, T, bK, U, ap int32
	var aq, O, P, c, l, bL, n, bM, ar, as, at, au, N, E, bN, bO int32
	var av, bP, V, bQ, aw, Q, bR, ax, ay, W, G, X, bS, Y, az, aA int32
	var aB, aC, aD, Z, R, bT, aE, aF, aG, aH, aa, ab, aI, k, aJ, e int32
	var f, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, S, aX int32
	var ac, bU, ad, aY, aZ, a0, J, ae, a1, af, bV, ag, bW, o, p, ah int32
	var ai, bX, a2, a3, bY, bZ, b0, b1, b2, b3, b4, a4, b5, b6, b7, b8 int32
	var b9, ca, cb, a5, cc, cd, K, aj, ce, a6, cf, cg, ch, ci, cj, ck int32
	var cl, cm, a7, cn, co, cp, cq, cr, cs, ct, ak, al, cu, a8, cv, cw int32
	var cx, cy, cz, cA, cB, a9, cC, cD, cE, cF, cG, cH, cI, ba, cJ, cK int32
	var L, am, cL, bb, cM, cN, cO, cP, cQ, cR, cS, cT, bc, cU, cV, cW int32
	var cX, cY, bd, cZ, c0, be, bf, bg, bh, bi, bj, bk, c1, q, r, s int32
	var t, u, v, w, c2, x, y, z, A, j, B, C, c3, bl, bm, bn int32
	var bo, bp, c4, c5, c6, c7, c8, c9, H, da, db, dc int32
	var bq, dd, de, df int64
	_, _ = cf, cM
	I = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	b = l1
	g = l2
	h = l3
	i = l4
	an = I
	ao = I
	D = I
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	T = I
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	O = l0
	P = an
	c = ao
	l = I
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	ah = P
	ai = D
p:
	bX = m.G1
	a2 = 0
	if base.B2i32(bX == a2)|base.B2i32(T == a2) != 0 {
		goto q
	}
r:
	ct = m.G1
	if ct == 0 {
		goto s
	}
	ak = ah
	al = ai
t:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(T == 1) != 0 {
		goto u
	}
v:
	c0 = m.G1
	if c0 == 0 {
		goto w
	}
	be = b
	bf = g
	bg = h
	bh = i
	bi = ak
	bj = c
	bk = al
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	q = be
	r = bf
	s = bg
	t = bh
	u = bi
	v = bj
	w = bk
a:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
	x = q
	y = r
	z = s
	A = t
	j = u
	B = v
	C = w
b:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
B:
	m.StepsLeft = d
	return
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	by = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b = bw
	g = bC
	h = bx
	i = by
	an = bz
	ao = bA
	D = bB
	goto j
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bp
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = b
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = bo
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 28
	m.StepsLeft = d
	return
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	T = bJ
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0+276)))
	ap = *(*int32)(unsafe.Add(a, uint32(U+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(U+8)))
	O = ap
	P = base.B2i32(uint32(int32(uint32(aq)>>2)*3) <= uint32(ap))
	c = U
	l = aq
	goto n
o:
	if P == 0 {
		goto C
	}
	if l != 0 {
		goto D
	}
	n = 4
E:
	bM = base.B2i32(uint32(n) <= uint32(l))
	if uint32(n) <= uint32(l) {
		ak = bM
		al = D
		goto t
	}
	ar = 24
	as = 0
	if n == as {
		N = as
		goto f
	}
	bq = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(ar)
	at = base.I32_wrap_i64(bq)
	if uint32(n|ar) < 65536 {
		N = at
		goto f
	}
	if base.I32_wrap_i64(int64(uint64(bq)>>32)) != 0 {
		goto F
	}
	au = at
G:
	N = au
f:
	m.StepsLeft = d - 1
	E = Fn6052(m, N)
	a = m.M
	d = m.StepsLeft
	if E == 0 {
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E-4))))
	if bN&3 == 0 {
		goto d
	}
	if N == 0 {
		goto d
	}
	base.MemoryFill(m, E, int32(0), N)
d:
	bO = base.B2i32(E == 0)
	if E == 0 {
		be = b
		bf = g
		bg = h
		bh = i
		bi = bO
		bj = c
		bk = D
		goto x
	}
	av = base.B2i32(8 < uint32(n))
	if av == 0 {
		goto H
	}
	if l == 0 {
		aa = av
		ab = D
		goto g
	}
	ax = n - 1
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = I
I:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	G = ay + W*24
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if X != 0 {
		goto J
	}
K:
	aE = W + 1
	if aE != l {
		W = aE
		goto I
	}
	aF = ax
	aG = G
	aH = ay
L:
	m.StepsLeft = d - 1
	Fn6053(m, aH)
	a = m.M
	d = m.StepsLeft
	aa = aF
	ab = aG
g:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = n
	*(*int32)(unsafe.Add(a, uint32(c+12))) = E
	aI = aa
	k = n
	aJ = ab
M:
	if uint32(k) <= 8 {
		goto N
	}
	ac = k - 1
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = 16
	aY = 73244475
	aZ = (b ^ int32(uint32(b)>>(uint(ad)%32))) * aY
	a0 = (aZ ^ int32(uint32(aZ)>>(uint(ad)%32))) * aY
	J = a0 ^ int32(uint32(a0)>>(uint(ad)%32))
	ae = J
O:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a1 = bU + ae&ac*24
	af = *(*int32)(unsafe.Add(a, uint32(a1)))
	if af == 0 {
		x = b
		y = g
		z = h
		A = i
		j = a1
		B = c
		C = J
		goto b
	}
	bV = base.B2i32(b == af)
	if b == af {
		q = b
		r = g
		s = h
		t = i
		u = bV
		v = c
		w = J
		goto a
	}
	ag = ae + 1
	bW = base.B2i32(J != ac&ag)
	if J != ac&ag {
		ae = ag
		goto O
	}
	o = bW
	p = J
c:
	ah = o
	ai = p
	goto p
C:
	aI = P
	k = l
	aJ = D
	goto M
D:
	n = l << 1
	goto E
F:
	au = -1
	goto G
H:
	bP = base.B2i32(O == 0)
	if O == 0 {
		Q = bP
		goto h
	}
	V = O * 24
	bQ = base.B2i32(V == 0)
	if V == 0 {
		Q = bQ
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	base.MemoryCopy(m, E, aw, V)
	Q = aw
h:
	if l == 0 {
		aa = Q
		ab = D
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = Q
	aG = D
	aH = bR
	goto L
J:
	if base.B2i32(uint32(l) < 10) == 0 {
		goto P
	}
	Y = 16
	az = 73244475
	aA = (int32(uint32(X)>>(uint(Y)%32)) ^ X) * az
	aB = (aA ^ int32(uint32(aA)>>(uint(Y)%32))) * az
	aC = aB ^ int32(uint32(aB)>>(uint(Y)%32))
	*(*int32)(unsafe.Add(a, uint32(G+20))) = aC
	aD = aC
Q:
	Z = aD
R:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	R = E + Z&ax*24
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if bT != 0 {
		Z = Z + 1
		goto R
	}
	dd = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(R))) = df
	goto K
P:
	bS = *(*int32)(unsafe.Add(a, uint32(G+20)))
	aD = bS
	goto Q
N:
	if k == 0 {
		o = aI
		p = aJ
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK == e {
		x = b
		y = g
		z = h
		A = i
		j = f
		B = c
		C = e
		goto b
	}
	if aK == b {
		q = b
		r = g
		s = h
		t = i
		u = f
		v = c
		w = e
		goto a
	}
	if k == 1 {
		o = f
		p = e
		goto c
	}
	aL = f + 24
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto S
	}
	if aM == b {
		q = b
		r = g
		s = h
		t = i
		u = f
		v = c
		w = e
		goto a
	}
	if k == 2 {
		o = f
		p = e
		goto c
	}
	aN = f + 48
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto T
	}
	if aO == b {
		q = b
		r = g
		s = h
		t = i
		u = f
		v = c
		w = e
		goto a
	}
	if k == 3 {
		o = f
		p = e
		goto c
	}
	aP = f + 72
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto U
	}
	if aQ == b {
		q = b
		r = g
		s = h
		t = i
		u = f
		v = c
		w = e
		goto a
	}
	if k == 4 {
		o = f
		p = e
		goto c
	}
	aR = f + 96
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto V
	}
	if aS == b {
		q = b
		r = g
		s = h
		t = i
		u = f
		v = c
		w = e
		goto a
	}
	if k == 5 {
		o = f
		p = e
		goto c
	}
	aT = f + 120
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		goto W
	}
	if aU == b {
		q = b
		r = g
		s = h
		t = i
		u = f
		v = c
		w = e
		goto a
	}
	if k == 6 {
		o = f
		p = e
		goto c
	}
	aV = f + 144
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		goto X
	}
	if aW == b {
		q = b
		r = g
		s = h
		t = i
		u = f
		v = c
		w = e
		goto a
	}
	if k == 7 {
		o = f
		p = e
		goto c
	}
	S = f + 168
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if aX == 0 {
		x = b
		y = g
		z = h
		A = i
		j = S
		B = c
		C = e
		goto b
	}
	if aX != b {
		o = S
		p = e
		goto c
	}
	q = b
	r = g
	s = h
	t = i
	u = S
	v = c
	w = e
	goto a
S:
	x = b
	y = g
	z = h
	A = i
	j = aL
	B = c
	C = e
	goto b
T:
	x = b
	y = g
	z = h
	A = i
	j = aN
	B = c
	C = e
	goto b
U:
	x = b
	y = g
	z = h
	A = i
	j = aP
	B = c
	C = e
	goto b
V:
	x = b
	y = g
	z = h
	A = i
	j = aR
	B = c
	C = e
	goto b
W:
	x = b
	y = g
	z = h
	A = i
	j = aT
	B = c
	C = e
	goto b
X:
	x = b
	y = g
	z = h
	A = i
	j = aV
	B = c
	C = e
	goto b
q:
	a3 = 0
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	a4 = a3
Z:
	b5 = m.G1
	if b5 == 2 {
		goto aa
	}
	a5 = a3
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	aj = a4
ad:
	ce = m.G1
	a6 = 0
	if base.B2i32(ce == a6)|base.B2i32(a5 == a6) != 0 {
		goto ae
	}
af:
	ch = m.G1
	if ch == 0 {
		goto ag
	}
ah:
	cs = m.G1
	if cs == 1 {
		bn = ah
		bo = ai
		bp = 0
		goto e
	}
	goto r
Y:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	a4 = b4
	goto Z
ai:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + a7
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aj
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + a7
	goto ah
aa:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	a5 = cb
	goto ab
ac:
	cd = m.G0
	K = cd - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 860
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 16836015
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(K))) = 16912678
	aj = K
	goto ad
ae:
	m.StepsLeft = d - 1
	cf = Fn6012(m, 17843864, 16936608, aj)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a8 = 0
	cv = m.G1
	if cv == 2 {
		goto aj
	}
	a9 = a8
ak:
	cC = m.G1
	if cC == 2 {
		goto al
	}
	ba = a8
am:
	cJ = m.G1
	if cJ == 0 {
		goto an
	}
	am = a9
ao:
	cL = m.G1
	bb = 0
	if base.B2i32(cL == bb)|base.B2i32(ba == bb) != 0 {
		goto ap
	}
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
as:
	bd = 1
	cZ = m.G1
	if cZ == bd {
		bn = ak
		bo = al
		bp = bd
		goto e
	}
	goto v
aj:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a9 = cB
	goto ak
at:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + bc
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = am
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + bc
	goto as
al:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ba = cI
	goto am
an:
	cK = m.G0
	L = cK - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 764
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 16833813
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(L))) = 16777676
	am = L
	goto ao
ap:
	m.StepsLeft = d - 1
	cM = Fn6012(m, 17843864, 16936608, am)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = d
	return
A:
	bl = B + 4
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	goto B
}
func Fn5777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cW, cX, cY, cZ, c0, d, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, c, j, aO, bQ, P, aP, aQ, Q, bR, R int32
	var X, Y, Z, aR, aS, dg, dh, di, dj, dk, dl, dm, p, dn, do, bS int32
	var dp, ai, h, dq, bT, dr, bU, ds, dt, t, aa, u, v, l, n, du int32
	var bV, dv, bW, dw, dx, bX, bY, aj, k, S, q, dy, dz, dA, dB, dC int32
	var dD, aT, dE, dF, dG, ak, aU, aV, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var bZ, b0, dP, dQ, b1, dR, dS, dT, dU, dV, dW, dX, aW, dY, dZ, d0 int32
	var b2, b3, d1, g, d2, b4, al, am, d3, aX, b5, b6, b7, an, b8, o int32
	var ab, ao, b9, aY, ac, d4, ap, aZ, d5, ca, a0, ad, aq, ae, ar, cb int32
	var a1, as, af, at, au, T, w, U, x, d6, a2, cc, av, aw, ax, ay int32
	var az, aA, a3, a4, a5, a6, a7, a8, a9, d7, d8, aB, cd, aC, aD, aE int32
	var ag, aF, d9, ea, aG, eb, ce, ec, ba, bb, cf, ed, cg, ah, ee, aH int32
	var ef, bc, eg, eh, ei, ej, ek, el, em, bd, en, ch, r, ci, eo, ep int32
	var eq, er, cj, es, et, eu, ck, ev, ew, cl, ex, ey, ez, eA, eB, cm int32
	var eC, be, eD, s, eE, cn, co, bf, eF, bg, cp, eG, bh, eH, cq, bi int32
	var cr, cs, ct, bj, aI, eI, aJ, eJ, eK, eL, cu, bk, cv, bl, bm, V int32
	var bn, bo, bp, bq, br, bs, eM, bt, i, eN, eO, cw, eP, cx, eQ, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, eR int32
	var cy, eS, eT, eU, eV, eW, eX, eY, cz, eZ, e0, e1, e2, e3, e4, e5 int32
	var cA, e6, e7, W, bK, e8, cB, e9, fa, fb, fc, fd, fe, ff, fg, cC int32
	var fh, fi, fj, fk, fl, fm, fn, cD, cE, cF, cG, cH, cI, cJ, cK, aK int32
	var cL, cM, cN, cO, cP, cQ, cR, fo, fp, bL, fq, cS, fr, fs, ft, fu int32
	var fv, aL, fw, fx, fy, fz, bM, bN, aM, cT, fA, fB, fC, fD, fE, fF int32
	var fG, cU, fH, fI, bO, bP, fJ, cV, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, aN, fT, fU, fV, fW, fX, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, fY, fZ, f0, f1, f2, f3, e, f4, f5 int32
	var f6 int32
	_, _ = e9, fK
	f = 0
	cW = m.G1
	if cW == 2 {
		goto k
	}
	c = l0
	j = l1
	aO = f
	bQ = f
	P = f
	aP = f
	aQ = f
	Q = f
	bR = f
	R = f
	X = f
	Y = f
	Z = f
	aR = f
	aS = f
l:
	dg = m.G1
	if dg == 2 {
		goto m
	}
	p = f
n:
	dn = m.G1
	if dn == 0 {
		goto o
	}
	ai = bQ
	h = bR
p:
	dq = m.G1
	if dq == 0 {
		goto q
	}
	t = aO
	aa = ai
	u = aP
	v = aQ
	l = aR
	n = aS
r:
	du = m.G1
	if aa != 0 {
		goto s
	}
	bV = 1
t:
	if bV != 0 {
		goto u
	}
	bk = j
	cv = t
	bl = aa
	bm = P
	V = u
	bn = v
	bo = Q
	bp = R
	bq = X
	br = Y
	bs = Z
v:
	eM = m.G1
	if eM == 0 {
		goto w
	}
	bu = c
	bv = bk
	bw = cv
	bx = bl
	by = bm
	bz = V
	bA = bn
	bB = bo
	bC = h
	bD = bp
	bE = p
	bF = bq
	bG = br
	bH = bs
	bI = l
	bJ = n
x:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(bE == 5) != 0 {
		goto y
	}
z:
	fn = m.G1
	if fn == 0 {
		goto A
	}
	cD = bu
	cE = bv
	cF = bw
	cG = bx
	cH = by
	cI = bz
	cJ = bA
	cK = bB
	aK = bC
	cL = bD
	cM = bE
	cN = bF
	cO = bG
	cP = bH
	cQ = bI
	cR = bJ
B:
	fo = m.G1
	if fo == 0 {
		goto C
	}
	bL = cD
D:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(cM == 6) != 0 {
		goto E
	}
F:
	fX = m.G1
	if fX == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 60
	c0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	da = *(*int32)(unsafe.Add(a, uint32(d)+40))
	db = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+52))
	de = *(*int32)(unsafe.Add(a, uint32(d)+56))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = c1
	j = df
	aO = c2
	bQ = c3
	P = c5
	aP = c6
	aQ = c4
	Q = c7
	bR = c8
	R = c9
	X = da
	Y = db
	Z = dc
	aR = dd
	aS = de
	goto l
a:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = O
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = N
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 60
	m.StepsLeft = b
	return 0
m:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	p = dm
	goto n
o:
	do = m.G0
	bS = do - 16
	m.G0 = bS
	dp = *(*int32)(unsafe.Add(a, uint32(c+188)))
	ai = base.B2i32(dp != 159)
	h = bS
	goto p
q:
	if ai != 0 {
		bu = c
		bv = j
		bw = aO
		bx = ai
		by = P
		bz = aP
		bA = aQ
		bB = Q
		bC = h
		bD = R
		bE = p
		bF = X
		bG = Y
		bH = Z
		bI = aR
		bJ = aS
		goto x
	}
	bT = c + 196
	dr = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = c + 192
	ds = *(*int32)(unsafe.Add(a, uint32(bU)))
	dt = *(*int32)(unsafe.Add(a, uint32(c+200)))
	t = bT
	aa = base.B2i32(dt != 65)
	u = 0
	v = bU
	l = dr
	n = ds
	goto r
s:
	bV = du
	goto t
u:
	dv = m.G1
	bW = 0
	if base.B2i32(dv == bW)|base.B2i32(p == bW) != 0 {
		goto H
	}
I:
	dx = m.G1
	if dx == 0 {
		goto J
	}
	aj = aa
	k = X
	S = Y
	q = Z
K:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	g = P
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	al = aj
	am = Q
O:
	d3 = m.G1
	if d3 == 0 {
		goto P
	}
	a3 = t
	a4 = al
	a5 = u
	a6 = v
	a7 = am
	a8 = R
	a9 = S
Q:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
S:
	aB = a3
	cd = a4
	aC = a5
	aD = a6
	aE = a7
	ag = a8
	aF = a9
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
	aG = cd
V:
	eb = m.G1
	if eb == 0 {
		goto W
	}
	ah = aG
X:
	ee = m.G1
	if ee == 0 {
		goto Y
	}
	aH = j
Z:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(p == 3) != 0 {
		goto aa
	}
	be = aH
ab:
	eD = m.G1
	if eD == 0 {
		bj = be
		aI = ah
		goto e
	}
	s = be
ac:
	eE = m.G1
	if eE == 0 {
		goto ad
	}
	ct = s
ae:
	bj = ct
	aI = ah
e:
	eI = m.G1
	if eI == 0 {
		goto af
	}
	aJ = bj
ag:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(p == 4) != 0 {
		goto ah
	}
	cu = aC
ai:
	bk = aJ
	cv = aB
	bl = aI
	bm = g
	V = cu
	bn = aD
	bo = aE
	bp = ag
	bq = k
	br = aF
	bs = q
	goto v
H:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		y = c
		z = j
		A = t
		B = aa
		C = P
		D = u
		E = v
		F = Q
		G = h
		H = R
		I = X
		J = Y
		K = Z
		L = l
		N = n
		O = 0
		goto a
	}
	goto I
J:
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	aj = bX - bY
	k = bY
	S = c + 316
	q = bX
	goto K
L:
	dz = m.G1
	if dz == 2 {
		goto aj
	}
	ak = S
	aU = k
	aV = aj
ak:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto al
	}
	bZ = 0
am:
	if base.B2i32(dH == 0)|base.B2i32(bZ == 0) != 0 {
		goto an
	}
	b1 = ak
ao:
	dR = m.G1
	if dR == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = 1
	d1 = m.G1
	if d1 == b3 {
		y = c
		z = j
		A = t
		B = aj
		C = P
		D = u
		E = v
		F = Q
		G = h
		H = R
		I = k
		J = S
		K = q
		L = l
		N = n
		O = b3
		goto a
	}
	g = b2
	goto M
aj:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aT)))
	dF = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ak = dE
	aU = dF
	aV = dG
	goto ak
aq:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = b0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ak
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	b2 = 0
	goto f
al:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bZ = dO
	goto am
an:
	b0 = 0
	m.StepsLeft = b - 1
	dP = Fn5569(m, ak, aU, aV, b0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aq
	}
	b1 = dP
	goto ao
ap:
	b2 = b1
	goto f
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+276)))
	al = base.B2i32(b4 == 0)
	am = b4
	goto O
P:
	if al != 0 {
		av = t
		aw = al
		ax = u
		ay = v
		az = am
		aA = S
		goto c
	}
	aX = 16
	b5 = 73244475
	b6 = (g ^ int32(uint32(g)>>(uint(aX)%32))) * b5
	b7 = (int32(uint32(b6)>>(uint(aX)%32)) ^ b6) * b5
	an = int32(uint32(b7)>>(uint(aX)%32)) ^ b7
	b8 = u
	o = am
	ab = 0
	ao = S
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = 8
	aY = *(*int32)(unsafe.Add(a, uint32(o+b9)))
	if uint32(aY) <= uint32(b9) {
		goto as
	}
	ad = aY - 1
	aq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ae = an
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = ae & ad
	cb = *(*int32)(unsafe.Add(a, uint32(aq+ar*24)))
	if cb == 0 {
		T = ae
		w = ar
		U = ad
		x = aq
		goto b
	}
	if cb == g {
		as = ae
		af = ar
		at = ad
		au = aq
		goto g
	}
	a1 = ae + 1
	if (a1^an)&ad != 0 {
		ae = a1
		goto at
	}
	T = a1
	w = ar
	U = ad
	x = aq
b:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+30))))
	if d6 != 0 {
		av = T
		aw = an
		ax = w
		ay = U
		az = o
		aA = x
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a2 != 0 {
		b8 = w
		o = a2
		ab = ab + 1
		ao = x
		goto ar
	}
	av = T
	aw = an
	ax = w
	ay = U
	az = a2
	aA = x
c:
	a3 = av
	a4 = aw
	a5 = ax
	a6 = ay
	a7 = az
	a8 = 0
	a9 = aA
	goto Q
au:
	cc = base.B2i32(ab != -1)
	if ab != -1 {
		aB = as
		cd = cc
		aC = af
		aD = at
		aE = o
		ag = ab
		aF = au
		goto T
	}
	av = as
	aw = cc
	ax = af
	ay = at
	az = o
	aA = au
	goto c
g:
	if af != -1 {
		goto au
	}
	T = as
	w = af
	U = at
	x = au
	goto b
as:
	ac = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ac == 0 {
		T = aY
		w = b8
		U = ac
		x = ao
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ap = d4
	aZ = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if g == d5 {
		as = ap
		af = aZ
		at = ac
		au = ao
		goto g
	}
	ca = ap + 24
	a0 = aZ + 1
	if a0 != ac {
		ap = ca
		aZ = a0
		goto av
	}
	T = ca
	w = a0
	U = ac
	x = ao
	goto b
R:
	m.StepsLeft = b - 1
	Fn5619(m, c, g, k, q, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		y = c
		z = j
		A = a3
		B = a4
		C = g
		D = a5
		E = a6
		F = a7
		G = h
		H = a8
		I = k
		J = a9
		K = q
		L = l
		N = n
		O = 2
		goto a
	}
	goto S
U:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aG = base.B2i32(ea == 95)
	goto V
W:
	if aG != 0 {
		bj = j
		aI = aG
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if ce == 0 {
		goto aw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ba = ec
	bb = ce - 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ba)))
	ed = base.B2i32(cf == g)
	if cf == g {
		goto ay
	}
	if bb != 0 {
		ba = ba + 4
		bb = bb - 1
		goto ax
	}
ay:
	cg = ed
az:
	ah = base.B2i32(cg == 0)
	goto X
aw:
	cg = 0
	goto az
Y:
	if ah != 0 {
		s = j
		goto ac
	}
	aH = c + 264
	goto Z
aa:
	bc = 0
	eg = m.G1
	if eg == 2 {
		goto aA
	}
	bd = bc
aB:
	en = m.G1
	if en == 0 {
		goto aC
	}
	r = bc
	ci = bc
aD:
	eo = m.G1
	if eo == 0 {
		goto aE
	}
	er = m.G1
	cj = 0
	if base.B2i32(er == cj)|base.B2i32(bd == cj) != 0 {
		goto aF
	}
aG:
	et = m.G1
	if et == 0 {
		goto aH
	}
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(bd == 1) != 0 {
		goto aI
	}
aJ:
	ew = m.G1
	if ew == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eC = m.G1
	if eC == 1 {
		y = c
		z = aH
		A = aB
		B = ah
		C = g
		D = aC
		E = aD
		F = aE
		G = h
		H = ag
		I = k
		J = aF
		K = q
		L = l
		N = n
		O = 3
		goto a
	}
	be = cm
	goto ab
i:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = cl
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	cm = 0
	goto h
aA:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bd = em
	goto aB
aC:
	m.StepsLeft = b - 1
	ch = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	r = ch
	ci = base.B2i32(ch == 0)
	goto aD
aE:
	if ci == 0 {
		goto aL
	}
aM:
	cm = base.B2i32(r != 0)
	goto h
aL:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 219
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(r)+21)) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = eq
	m.StepsLeft = b - 1
	Fn5589(m, aH, r)
	a = m.M
	b = m.StepsLeft
	goto aM
aF:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		cl = 0
		goto i
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	ck = 1
	ev = m.G1
	if ev == ck {
		cl = ck
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	co = s + 4
	bf = *(*int32)(unsafe.Add(a, uint32(co)))
	if uint32(cn) < uint32(bf) {
		goto aN
	}
	if bf != 0 {
		goto aO
	}
	bg = 8
aP:
	*(*int32)(unsafe.Add(a, uint32(co))) = bg
	cp = s + 8
	eG = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.StepsLeft = b - 1
	bh = Fn6055(m, eG, bg<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cp))) = bh
	if bh == 0 {
		goto aQ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	cq = bh
	bi = eH
aR:
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi + cr
	*(*int32)(unsafe.Add(a, uint32(cq+bi<<2))) = g
	cs = cr
aS:
	ct = cs
	goto ae
aN:
	eF = *(*int32)(unsafe.Add(a, uint32(s+8)))
	cq = eF
	bi = cn
	goto aR
aO:
	bg = bf << 1
	goto aP
aQ:
	cs = 0
	goto aS
af:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	aJ = h + 8
	goto ag
ah:
	m.StepsLeft = b - 1
	eK = Fn5782(m, c, aJ, g, ag)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		y = c
		z = aJ
		A = aB
		B = aI
		C = g
		D = aC
		E = aD
		F = aE
		G = h
		H = ag
		I = k
		J = aF
		K = q
		L = l
		N = n
		O = 4
		goto a
	}
	cu = eK
	goto ai
w:
	bt = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(28)))
	m.StepsLeft = b - 1
	i = Fn6052(m, bt)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto d
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	if eN&3 == 0 {
		goto d
	}
	if bt == 0 {
		goto d
	}
	base.MemoryFill(m, i, int32(0), bt)
d:
	if i == 0 {
		cD = c
		cE = bk
		cF = i
		cG = bl
		cH = bm
		cI = V
		cJ = bn
		cK = bo
		aK = h
		cL = bp
		cM = p
		cN = bq
		cO = br
		cP = bs
		cQ = l
		cR = n
		goto B
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = eO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if V != 0 {
		goto aT
	}
	cx = l
aU:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cw
	eQ = 139
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(eQ)
	m.G0 = h + 16
	m.StepsLeft = b
	return i
aT:
	eP = *(*int32)(unsafe.Add(a, uint32(V+12)))
	cx = eP
	goto aU
y:
	cy = 0
	eS = m.G1
	if eS == 2 {
		goto aV
	}
	cz = cy
aW:
	eZ = m.G1
	if eZ == 2 {
		goto aX
	}
	cA = cy
aY:
	e6 = m.G1
	if e6 == 0 {
		goto aZ
	}
	bK = cz
a0:
	e8 = m.G1
	cB = 0
	if base.B2i32(e8 == cB)|base.B2i32(cA == cB) != 0 {
		goto a1
	}
a2:
	fb = m.G1
	if fb == 0 {
		goto a3
	}
a4:
	fm = m.G1
	if fm == 1 {
		y = bu
		z = bv
		A = bw
		B = bx
		C = by
		D = bz
		E = bA
		F = bB
		G = bC
		H = bD
		I = bF
		J = bG
		K = bH
		L = bI
		N = bJ
		O = 5
		goto a
	}
	goto z
aV:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cz = eY
	goto aW
a5:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + cC
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bK
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + cC
	goto a4
aX:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cA = e5
	goto aY
aZ:
	e7 = m.G0
	W = e7 - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 17108
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16783190
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16864238
	*(*int32)(unsafe.Add(a, uint32(W))) = 16872389
	bK = W
	goto a0
a1:
	m.StepsLeft = b - 1
	e9 = Fn6012(m, 17843864, 16936608, bK)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 28
	fp = *(*int32)(unsafe.Add(a, _consts[68]))
	bL = fp
	goto D
E:
	cS = 0
	fr = m.G1
	if fr == 2 {
		goto a6
	}
	bM = bL
	bN = 16925499
	aM = aK
	cT = cS
a7:
	fA = m.G1
	if fA == 2 {
		goto a8
	}
	cU = cS
a9:
	fH = m.G1
	if fH == 0 {
		goto ba
	}
	bP = cT
bb:
	fJ = m.G1
	cV = 0
	if base.B2i32(fJ == cV)|base.B2i32(cU == cV) != 0 {
		goto bc
	}
bd:
	fM = m.G1
	if fM == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fW = m.G1
	if fW == 1 {
		y = bL
		z = cE
		A = cF
		B = cG
		C = cH
		D = cI
		E = cJ
		F = cK
		G = aK
		H = cL
		I = cN
		J = cO
		K = cP
		L = cQ
		N = cR
		O = 6
		goto a
	}
	goto F
a6:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 16
	fv = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(aL)))
	fx = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bM = fw
	bN = fx
	aM = fy
	cT = fz
	goto a7
bf:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bM
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bP
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	goto j
a8:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cU = fG
	goto a9
ba:
	fI = m.G0
	bO = fI - 16
	m.G0 = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = aM
	bP = bO
	goto bb
bc:
	m.StepsLeft = b - 1
	fK = Fn5876(m, bM, bN, aM)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto bf
	}
	goto bd
be:
	m.G0 = bP + 16
	goto j
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6058(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, h, i, al, am, an, ao, ap, aq, l, D, n, H, ar, as int64
	var at, au, I, J, a7, a8, av, K, o, p, aw, ax, ay, L, N, a9 int64
	var ba, O, az, P, aA, q, r, aB, Q, R, aC, S, T, bb, bc, bd int64
	var be, w, j, U, E, V, u, k, aD, aE, aF, W, X, bf, bg, Y int64
	var F, Z, e, f, aG, aH, aa, ab, aI, ac, ad, bh, bi, bj, bk, ae int64
	var af, aJ, x, aK, ag, aL, aM, aN, aO, c, d int64
	var bl, b, aP, aQ, aR, aS, aT, bm, y, aU, aV, aW, aX, bn, aY, z int32
	var s, aZ, bo, a0, A, ah, t, a1, B, a2, a3, bp, v, g, a4, a5 int32
	var G, C, a6, ai int32
	_, _, _, _ = bm, bn, bo, bp
	aj = 0
	bl = m.G0
	b = bl - 112
	m.G0 = b
	ak = 9223372036854775807
	h = l4 & ak
	aP = base.B2i32(l1 == aj)
	i = l2 & ak
	if i == aj {
		goto l
	}
	aQ = base.B2i32(uint64(i-9223090561878065152) < 9223653511831486464)
m:
	if aQ == 0 {
		goto n
	}
o:
	an = 9223090561878065152
	if i == an {
		goto p
	}
	aS = base.B2i32(uint64(i) < uint64(an))
q:
	if aS == 0 {
		goto r
	}
	ao = 9223090561878065152
	if h == ao {
		goto s
	}
	aT = base.B2i32(uint64(h) < uint64(ao))
t:
	if aT == 0 {
		goto u
	}
	if l1|(i^9223090561878065152) == 0 {
		goto v
	}
	if l3|(h^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|i == 0 {
		goto w
	}
	if l3|h != 0 {
		goto c
	}
	c = l1
	d = l2
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
c:
	if i == h {
		goto x
	}
	y = base.B2i32(uint64(i) < uint64(h))
y:
	if y != 0 {
		goto z
	}
	l = l1
A:
	if y != 0 {
		goto B
	}
	D = l2
C:
	n = D & 281474976710655
	if y != 0 {
		goto D
	}
	H = l4
E:
	ar = 48
	aU = 32767
	aV = base.I32_wrap_i64(int64(uint64(H)>>(uint(ar)%64))) & aU
	aW = base.I32_wrap_i64(int64(uint64(D)>>(uint(ar)%64))) & aU
	if aW == 0 {
		goto F
	}
	av = n
	K = l
	s = aW
G:
	if y != 0 {
		goto H
	}
	o = l3
I:
	p = H & 281474976710655
	if aV != 0 {
		goto J
	}
	aZ = b + 80
	bo = base.B2i32(p == 0)
	if p == 0 {
		goto K
	}
	aw = p
L:
	if p == 0 {
		goto M
	}
	ax = 0
N:
	a0 = base.I32_wrap_i64(base.I64_clz(aw) + ax)
	A = a0 - 15
	if A&64 != 0 {
		goto O
	}
	if A == 0 {
		L = o
		N = p
		goto d
	}
	ay = base.I64_extend_i32_u(A)
	L = o << (uint(ay) % 64)
	N = p<<(uint(ay)%64) | int64(uint64(o)>>(uint(base.I64_extend_i32_u(64-A))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = L
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = a9
	ah = 16 - a0
	az = ba
P:
	P = 3
	aA = 61
	q = az<<(uint(P)%64) | int64(uint64(O)>>(uint(aA)%64)) | 2251799813685248
	r = O << (uint(P) % 64)
	if s == ah {
		w = q
		j = r
		goto e
	}
	t = s - ah
	if 127 < uint32(t) {
		goto Q
	}
	a1 = b - -64
	B = 128 - t
	if B&64 != 0 {
		goto R
	}
	if B == 0 {
		Q = r
		R = q
		goto f
	}
	aB = base.I64_extend_i32_u(B)
	Q = r << (uint(aB) % 64)
	R = q<<(uint(aB)%64) | int64(uint64(r)>>(uint(base.I64_extend_i32_u(64-B))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(a1))) = Q
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = R
	a2 = b + 48
	if t&64 != 0 {
		goto S
	}
	if t == 0 {
		S = r
		T = q
		goto g
	}
	aC = base.I64_extend_i32_u(t)
	S = q<<(uint(base.I64_extend_i32_u(64-t))%64) | int64(uint64(r)>>(uint(aC)%64))
	T = int64(uint64(q) >> (uint(aC) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(a2))) = S
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = T
	bb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	be = *(*int64)(unsafe.Add(a, uint32(b)+56))
	w = be
	j = bb | base.I64_extend_i32_u(base.B2i32(bc|bd != 0))
e:
	U = av<<(uint(P)%64) | int64(uint64(K)>>(uint(aA)%64)) | 2251799813685248
	E = K << 3
	if l2^l4 < 0 {
		goto T
	}
	Y = j + E
	F = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(j))) + (w + U)
	if F&4503599627370496 == 0 {
		e = Y
		f = F
		g = s
		goto b
	}
	Z = 1
	e = j&Z | (F<<63 | int64(uint64(Y)>>(uint(Z)%64)))
	f = int64(uint64(F) >> (uint(Z) % 64))
	g = s + 1
b:
	aG = D & int64(-9223372036854775807-1)
	if 32767 <= g {
		goto U
	}
	a4 = 0
	if a4 < g {
		goto V
	}
	a5 = b + 16
	G = g + 127
	if G&64 != 0 {
		goto W
	}
	if G == 0 {
		aa = e
		ab = f
		goto h
	}
	aH = base.I64_extend_i32_u(G)
	aa = e << (uint(aH) % 64)
	ab = f<<(uint(aH)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-G))%64))
h:
	*(*int64)(unsafe.Add(a, uint32(a5))) = aa
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = ab
	C = 1 - g
	if C&64 != 0 {
		goto X
	}
	if C == 0 {
		ac = e
		ad = f
		goto i
	}
	aI = base.I64_extend_i32_u(C)
	ac = f<<(uint(base.I64_extend_i32_u(64-C))%64) | int64(uint64(e)>>(uint(aI)%64))
	ad = int64(uint64(f) >> (uint(aI) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	af = bk
	a6 = a4
Y:
	aJ = 3
	x = af<<61 | int64(uint64(ae)>>(uint(aJ)%64))
	aK = int64(uint64(af)>>(uint(aJ)%64))&281474976710655 | base.I64_extend_i32_u(a6)<<48 | aG
	ai = base.I32_wrap_i64(ae) & 7
	if ai != 4 {
		goto Z
	}
	aM = x + x&1
	aN = aM
	aO = aK + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(x)))
aa:
	c = aN
	d = aO
	goto a
l:
	aQ = aP
	goto m
n:
	al = h - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto ab
	}
	aR = base.B2i32(uint64(am) < uint64(al))
ac:
	if aR != 0 {
		goto c
	}
	goto o
ab:
	aR = base.B2i32(l3 != 0)
	goto ac
p:
	aS = aP
	goto q
r:
	c = l1
	d = l2 | 140737488355328
	goto a
s:
	aT = base.B2i32(l3 == 0)
	goto t
u:
	c = l3
	d = l4 | 140737488355328
	goto a
v:
	bm = base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0)
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto ad
	}
	ap = l2
ae:
	if l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0 {
		goto af
	}
	aq = l1
ag:
	c = aq
	d = ap
	goto a
ad:
	ap = 9223231299366420480
	goto ae
af:
	aq = 0
	goto ag
w:
	if l3|h != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l1 & l3
	d = l2 & l4
	goto a
x:
	y = base.B2i32(uint64(l1) < uint64(l3))
	goto y
z:
	l = l3
	goto A
B:
	D = l4
	goto C
D:
	H = l2
	goto E
F:
	aX = b + 96
	bn = base.B2i32(n == 0)
	if n == 0 {
		goto ah
	}
	as = n
ai:
	if n == 0 {
		goto aj
	}
	at = 0
ak:
	aY = base.I32_wrap_i64(base.I64_clz(as) + at)
	z = aY - 15
	if z&64 != 0 {
		goto al
	}
	if z == 0 {
		I = l
		J = n
		goto j
	}
	au = base.I64_extend_i32_u(z)
	I = l << (uint(au) % 64)
	J = n<<(uint(au)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-z))%64))
j:
	*(*int64)(unsafe.Add(a, uint32(aX))) = I
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	av = a8
	K = a7
	s = 16 - aY
	goto G
ah:
	as = l
	goto ai
aj:
	at = 64
	goto ak
al:
	I = 0
	J = l << (uint(base.I64_extend_i32_u(z+-64)) % 64)
	goto j
H:
	o = l1
	goto I
J:
	O = o
	ah = aV
	az = p
	goto P
K:
	aw = o
	goto L
M:
	ax = 64
	goto N
O:
	L = 0
	N = o << (uint(base.I64_extend_i32_u(A+-64)) % 64)
	goto d
Q:
	w = 0
	j = 1
	goto e
R:
	Q = 0
	R = r << (uint(base.I64_extend_i32_u(B+-64)) % 64)
	goto f
S:
	S = int64(uint64(q) >> (uint(base.I64_extend_i32_u(t+-64)) % 64))
	T = 0
	goto g
T:
	V = 0
	if j^E|(w^U) == V {
		c = V
		d = V
		goto a
	}
	u = E - j
	k = U - w - base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(j)))
	if 2251799813685247 < uint64(k) {
		e = u
		f = k
		g = s
		goto b
	}
	a3 = b + 32
	bp = base.B2i32(k == 0)
	if k == 0 {
		goto am
	}
	aD = k
an:
	if k == 0 {
		goto ao
	}
	aE = 0
ap:
	v = base.I32_wrap_i64(base.I64_clz(aD)|aE) - 12
	if v&64 != 0 {
		goto aq
	}
	if v == 0 {
		W = u
		X = k
		goto k
	}
	aF = base.I64_extend_i32_u(v)
	W = u << (uint(aF) % 64)
	X = k<<(uint(aF)%64) | int64(uint64(u)>>(uint(base.I64_extend_i32_u(64-v))%64))
k:
	*(*int64)(unsafe.Add(a, uint32(a3))) = W
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bg
	f = bf
	g = s - v
	goto b
am:
	aD = u
	goto an
ao:
	aE = 64
	goto ap
aq:
	W = 0
	X = u << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto k
U:
	c = 0
	d = aG | 9223090561878065152
	goto a
V:
	ae = e
	af = f
	a6 = g
	goto Y
W:
	aa = 0
	ab = e << (uint(base.I64_extend_i32_u(g+63)) % 64)
	goto h
X:
	ac = int64(uint64(f) >> (uint(base.I64_extend_i32_u(C+-64)) % 64))
	ad = 0
	goto i
ar:
	if ai == 0 {
		c = ag
		d = aL
		goto a
	}
	aN = ag
	aO = aL
	goto aa
Z:
	ag = x + base.I64_extend_i32_u(base.B2i32(4 < uint32(ai)))
	aL = aK + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(x)))
	goto ar
}
