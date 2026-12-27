package p62

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p52"
	"unsafe"
)

func Fn327(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, aW, aX, aY, aZ, a0, f, a1, a2, a3, a4, a5, a6, a7, G, b int32
	var ak, al, t, am, H, a8, a9, ba, bb, bc, bd, be, e, bf, bg, an int32
	var ao, I, u, d, bh, J, bi, bj, bk, bl, K, v, bm, ap, bn, bo int32
	var bp, aq, V, ar, as, at, au, av, aw, ax, ay, az, aA, W, g, bq int32
	var br, X, w, bs, L, bt, Y, bu, bv, aB, bw, bx, aC, aD, x, y int32
	var by, N, bz, bA, aE, bB, bC, aF, bD, bE, aG, aH, z, p, bF, O int32
	var bG, Z, aa, bH, bI, bJ, bK, aI, P, ab, bL, ac, ad, Q, ae, bM int32
	var bN, bO, aJ, bP, af, A, r, bQ, R, bR, aK, bS, bT, aL, bU, bV int32
	var aM, aN, S, B, bW, T, bX, U, bY, aO, bZ, b0, aP, b1, b2, aQ int32
	var aR, C, s, b3, ag, b4, b5, b6, b7, b8, aS, ah, b9, ca, cb, cc int32
	var h, i, j, k, l, cd, ce, cf, cg, ch, ci, n, cj, ck, cl int32
	var cm, D, cn, ai, aT, aU, aj, aV, E, F, o float64
	q = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	G = l0
	b = l1
	ak = q
	al = q
	t = q
	am = q
	H = q
	D = float64(0)
f:
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	e = q
h:
	bf = m.G1
	if bf == 0 {
		goto i
	}
	I = ak
	u = al
	d = am
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	J = I
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	K = J
	v = u
n:
	bm = m.G1
	ap = 0
	if base.B2i32(bm == ap)|base.B2i32(e == ap) != 0 {
		goto o
	}
	ai = D
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	aw = K
	ax = t
	ay = H
r:
	az = aw
	aA = v
	W = ax
	g = ay
	E = ai
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	X = az
	w = aA
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	L = X
w:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	aB = w
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	aD = L
A:
	x = aD
	y = aB
B:
	by = m.G1
	if by != 0 {
		goto C
	}
	N = base.B2i32(x < 213447717)
D:
	bz = m.G1
	if bz == 0 {
		goto E
	}
F:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	aF = y
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	aH = x
J:
	z = aH
	p = aF
K:
	bF = m.G1
	if bF == 0 {
		goto L
	}
	O = N
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	aa = O
O:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
Q:
	bJ = m.G1
	if bJ == 0 {
		goto R
	}
	aI = z
S:
	P = aI
	ab = aa
c:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	ac = P
	ad = p
	Q = ab
	ae = g
	F = E
U:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	af = ac
	A = ad
	r = ae
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	R = af
aa:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	aL = A
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	aN = R
ae:
	S = aN
	B = aL
af:
	bW = m.G1
	if bW != 0 {
		goto ag
	}
	T = base.B2i32(S < 213447717)
ah:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	U = S
aj:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
	aP = B
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
	aR = U
an:
	C = aR
	s = aP
ao:
	b3 = m.G1
	if b3 == 0 {
		goto ap
	}
	ag = T
aq:
	b4 = m.G1
	if b4 == 0 {
		goto ar
	}
as:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
au:
	b7 = m.G1
	if b7 == 0 {
		goto av
	}
	aS = C
aw:
	ah = aS
d:
	b9 = m.G1
	if base.B2i32(b9 == 0)&base.B2i32(ah == r) != 0 {
		goto b
	}
ax:
	ca = m.G1
	if ca == 0 {
		goto ay
	}
b:
	cc = m.G1
	if cc == 0 {
		goto az
	}
aA:
	m.StepsLeft = c
	return
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cm = *(*float64)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = a1
	b = a7
	ak = a2
	al = a3
	t = a4
	am = a5
	H = a6
	D = cm
	goto f
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = l
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(n)+28)) = o
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 36
	m.StepsLeft = c
	return
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto h
i:
	bg = m.G0
	an = bg + -64
	m.G0 = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	I = ao & 128
	u = ao
	d = an
	goto j
k:
	if I != 0 {
		ac = I
		ad = u
		Q = t
		ae = H
		F = D
		goto U
	}
	J = base.B2i32(u&1 == 0)
	goto l
m:
	if J != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
		bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
		K = bk
		v = bl
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = J
	aA = u
	W = t
	g = bj
	E = D
	goto s
o:
	m.StepsLeft = c - 1
	cn = Fn320(m, b)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		h = K
		i = v
		j = t
		k = H
		o = D
		l = 0
		goto a
	}
	ai = cn
	goto p
q:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp | aq
	V = int32(uint32(v)>>22) & 15
	ar = base.B2i32(uint32(V) < 3)
	if uint32(V) < 3 {
		goto aB
	}
	as = aq
aC:
	at = K - ar
	aT = base.F64_floor(base.F64_div(base.F64_convert_i32_s(at), float64(100)))
	aU = base.F64_add(base.F64_sub(float64(2), aT), base.F64_floor(base.F64_mul(aT, float64(0.25))))
	aj = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(as+V), float64(30.6001))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(at+4716), float64(365.25)))), base.F64_convert_i32_u(int32(uint32(v)>>17)&31)), aU), float64(-1524))
	au = base.F64_lt(aj, ai)
	if au != 0 {
		goto aD
	}
	aV = aj
aE:
	av = base.I32_trunc_sat_f64_s(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = au
	ax = ar
	ay = av
	goto r
aB:
	as = 13
	goto aC
aD:
	aV = base.F64_sub(aj, aU)
	goto aE
t:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = base.B2i32(g < 0)
	w = br
	goto u
v:
	if X != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
		L = d + 16
		goto w
	}
	x = g
	y = w
	goto B
x:
	Y = 1
	m.StepsLeft = c - 1
	bu = Fn6295(m, w, 45, Y, L)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == Y {
		h = L
		i = w
		j = W
		k = g
		o = E
		l = Y
		goto a
	}
	aB = bu
	goto y
z:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = bx + 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = aC
	goto A
C:
	N = W
	goto D
E:
	if N != 0 {
		z = x
		p = y
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto F
G:
	aE = 1
	m.StepsLeft = c - 1
	bB = Fn6295(m, y, 43, aE, d)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == aE {
		h = x
		i = y
		j = N
		k = g
		o = E
		l = 2
		goto a
	}
	aF = bB
	goto H
I:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = bE - 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = aG
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	O = base.B2i32(p == 0)
	goto M
N:
	if O != 0 {
		P = z
		ab = O
		goto c
	}
	Z = p & 3
	if Z != 0 {
		P = z
		ab = Z
		goto c
	}
	aa = Z
	goto O
P:
	m.StepsLeft = c - 1
	Fn2721(m, G, p)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		h = z
		i = p
		j = aa
		k = g
		o = E
		l = 3
		goto a
	}
	goto Q
R:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = bK
	goto S
T:
	if P != g {
		goto ax
	}
	goto b
V:
	m.StepsLeft = c - 1
	Fn324(m, b)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		h = ac
		i = ad
		j = Q
		k = ae
		o = F
		l = 4
		goto a
	}
	goto W
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = base.B2i32(aJ < 0)
	A = bP
	r = aJ
	goto Y
Z:
	if af != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = 3
		R = d + 48
		goto aa
	}
	S = r
	B = A
	goto af
ab:
	aK = 1
	m.StepsLeft = c - 1
	bS = Fn6295(m, A, 45, aK, R)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == aK {
		h = R
		i = A
		j = Q
		k = r
		o = F
		l = 5
		goto a
	}
	aL = bS
	goto ac
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = bV + 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	aN = aM
	goto ae
ag:
	T = Q
	goto ah
ai:
	if T != 0 {
		C = S
		s = B
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	U = d + 32
	goto aj
ak:
	aO = 1
	m.StepsLeft = c - 1
	bZ = Fn6295(m, B, 43, aO, U)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == aO {
		h = U
		i = B
		j = T
		k = r
		o = F
		l = 6
		goto a
	}
	aP = bZ
	goto al
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = b2 - 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = aQ
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	ag = base.B2i32(s == 0)
	goto aq
ar:
	if ag != 0 {
		ah = C
		goto d
	}
	if s&3 != 0 {
		ah = C
		goto d
	}
	goto as
at:
	m.StepsLeft = c - 1
	Fn2721(m, G, s)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		h = C
		i = s
		j = ag
		k = r
		o = F
		l = 7
		goto a
	}
	goto au
av:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = b8
	goto aw
ay:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb & -5
	goto b
az:
	m.G0 = d - -64
	goto aA
}
func Fn330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, ds, dt, du, dv, dw, D, dx, dy, dz, dA, dB, dC, w, L, t int32
	var x, bC, bD, dD, dE, dF, dG, dH, dI, dJ, f, dK, dL, af, c, ag int32
	var dM, o, dN, dO, bE, ah, ai, dP, bF, aS, dQ, dR, dS, dT, dU, bG int32
	var dV, dW, aj, bH, dX, dY, dZ, d0, d1, d2, d3, bI, d4, bJ, A, bK int32
	var d5, d6, d7, bL, d8, d9, aT, ea, bM, eb, ec, ed, ee, ef, eg, eh int32
	var bN, ei, ej, ek, bO, el, bP, em, en, ak, eo, bQ, ep, eq, er, es int32
	var et, bR, eu, ev, al, bS, ew, am, ex, ey, ez, eA, eB, eC, eD, eE int32
	var bT, eF, eG, aU, eH, bU, eI, eJ, aV, eK, eL, eM, eN, eO, eP, bV int32
	var eQ, eR, eS, bW, bX, eT, an, eU, bY, eV, eW, bZ, eX, eY, ao, aW int32
	var eZ, e0, e1, aX, aY, e2, ap, e3, e4, e5, e6, e7, aq, e8, e9, fa int32
	var fb, aZ, b0, b1, a0, fc, fd, fe, ff, fg, fh, fi, a1, fj, b2, fk int32
	var a2, ar, fl, fm, as, fn, b3, b4, fo, fp, N, fq, fr, fs, a3, a4 int32
	var ft, fu, b5, fv, b6, fw, b7, b8, b9, ca, fx, fy, fz, fA, fB, fC int32
	var at, fD, fE, fF, cb, fG, a5, fH, cc, O, fI, cd, fJ, ce, cf, fK int32
	var cg, fL, e, d, E, fM, fN, fO, a6, fP, ch, fQ, ci, P, cj, ck int32
	var Q, fR, cl, R, cm, cn, S, fS, a7, T, co, cp, U, fT, cq, cr int32
	var p, q, z, fU, au, a8, fV, cs, ct, cu, cv, a9, ba, av, F, G int32
	var aw, cw, fW, cx, cy, cz, V, fX, cA, fY, ax, fZ, f0, f1, f2, f3 int32
	var bb, f4, f5, f6, ay, bc, cB, f7, f8, f9, ga, gb, gc, gd, cC, ge int32
	var gf, bd, gg, cD, cE, gh, gi, cF, gj, gk, gl, gm, gn, gp, gq, be int32
	var gr, gs, gt, cG, gu, y, gv, cH, r, cI, g, cJ, cK, gw, az, aA int32
	var gx, gy, gz, aB, gA, gB, u, gC, gD, gE, cL, gF, gG, aC, gH, aD int32
	var gI, cM, aE, gJ, bf, H, cN, cO, cP, cQ, bg, cR, cS, cT, bh, cU int32
	var cV, gK, W, cW, cX, cY, cZ, X, c0, bi, c1, c2, bj, c3, bk, s int32
	var gL, aF, gM, c4, I, gN, bl, aG, gO, gP, gQ, c5, B, bm, Y, gR int32
	var c6, bn, gS, aH, c7, c8, Z, aI, gT, aJ, J, gU, gV, gW, aa, gX int32
	var gY, v, gZ, bo, g0, g1, g2, g3, g4, aK, g5, g6, g7, g8, aL, bp int32
	var c9, da, g9, ha, hb, hc, hd, he, hf, db, hg, hh, hi, bq, br, hj int32
	var dc, hk, hl, dd, hm, hn, ho, hp, hq, hr, hs, aM, ht, hu, hv, de int32
	var hw, bs, hx, df, dg, ab, dh, bt, di, dj, bu, dk, aN, ac, ad, ae int32
	var C, hy, hz, aO, hA, hB, hC, hD, hE, hF, dl, hG, hH, bv, aP, hI int32
	var hJ, hK, hL, hM, hN, hO, bw, hP, dm, hQ, hR, bx, hS, hT, dn, hU int32
	var do, dp, hV, hW, hX, hY, hZ, h0, dq, h1, h2, h3, h4, h5, aQ, by int32
	var bz, bA, bB, h6, dr, h7, h8, h, i, j, k, l, n, h9, ia, ib int32
	var ic, id, ie, K, ig, ih, ii int32
	_ = hT
	aR = 0
	ds = m.G1
	if ds == 2 {
		goto x
	}
	w = l0
	L = l1
	t = l2
	x = l3
	bC = aR
	bD = aR
y:
	dD = m.G1
	if dD == 2 {
		goto z
	}
	f = aR
A:
	dK = m.G1
	if dK == 0 {
		goto B
	}
	c = bC
	ag = bD
C:
	dM = m.G1
	if dM == 0 {
		goto D
	}
	o = ag
E:
	dN = m.G1
	if dN == 0 {
		goto F
	}
	ah = w
	ai = L
G:
	dP = m.G1
	bF = 0
	if base.B2i32(dP == bF)|base.B2i32(f == bF) != 0 {
		goto H
	}
	bP = ah
I:
	em = m.G1
	if em == 0 {
		goto J
	}
	ak = bP
K:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	an = ak
M:
	eU = m.G1
	if eU == 0 {
		goto N
	}
	ao = an
	aW = ai
O:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	aX = ao
	aY = aW
S:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	a5 = aY
U:
	fH = m.G1
	if fH == 0 {
		goto V
	}
W:
	cc = aX
	O = a5
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	e = cc
	d = O
	E = x
Z:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	a6 = t
ab:
	fP = m.G1
	if fP == 0 {
		goto ac
	}
	V = a6
ad:
	fX = m.G1
	if V != 0 {
		goto ae
	}
	cA = 1
af:
	if cA != 0 {
		goto ag
	}
	aH = e
	c7 = d
	c8 = V
	Z = E
	aI = o
ah:
	gT = m.G1
	if gT == 0 {
		goto ai
	}
	aJ = c7
	J = c8
aj:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 9) != 0 {
		goto ak
	}
	aa = aJ
al:
	gX = m.G1
	if gX == 0 {
		goto am
	}
	v = aH
an:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	bs = aI
ap:
	hx = m.G1
	if hx == 0 {
		goto aq
	}
ar:
	aN = v
	ac = aa
	ad = J
	ae = Z
	C = bs
f:
	hy = m.G1
	if hy == 0 {
		goto as
	}
	aO = aN
at:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	h5 = m.G1
	if h5 == 0 {
		goto aw
	}
	aQ = aO
	by = ac
	bz = ad
	bA = ae
	bB = C
i:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 12) != 0 {
		goto ax
	}
ay:
	h8 = m.G1
	if h8 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 24
	dw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	w = dx
	L = dC
	t = dy
	x = dz
	bC = dA
	bD = dB
	goto y
a:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = n
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = l
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 24
	m.StepsLeft = b
	return 0
z:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	f = dJ
	goto A
B:
	dL = m.G0
	af = dL - 128
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = af + 16
	c = af
	ag = base.B2i32(w < 0)
	goto C
D:
	if ag != 0 {
		aQ = w
		by = L
		bz = t
		bA = x
		bB = ag
		goto i
	}
	o = base.B2i32(w == 0)
	goto E
F:
	if o != 0 {
		aX = w
		aY = L
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dO
	bE = base.B2i32(w != 1)
	if w != 1 {
		aQ = w
		by = bE
		bz = t
		bA = x
		bB = o
		goto i
	}
	ah = c + 124
	ai = bE
	goto G
H:
	aS = 0
	dQ = m.G1
	if dQ == 2 {
		goto aA
	}
	aj = ah
	bH = aS
aB:
	dX = m.G1
	if dX == 2 {
		goto aC
	}
	bI = aS
aD:
	d4 = m.G1
	if d4 == 0 {
		goto aE
	}
	A = bH
	bK = aS
aF:
	d5 = m.G1
	if d5 == 0 {
		goto aG
	}
aH:
	d7 = m.G1
	bL = 0
	if base.B2i32(d7 == bL)|base.B2i32(bI == bL) != 0 {
		goto aI
	}
	aT = A
aJ:
	ea = m.G1
	if ea == 0 {
		goto aK
	}
aL:
	bM = aT
aM:
	eb = m.G1
	if eb == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	el = m.G1
	if el == 1 {
		h = ah
		i = ai
		j = t
		k = x
		l = o
		n = 0
		goto a
	}
	bP = bO
	goto I
aA:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bG)))
	dW = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aj = dV
	bH = dW
	goto aB
aO:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = A
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	bO = 0
	goto j
aC:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bI = d3
	goto aD
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	A = bJ
	bK = base.B2i32(bJ == 0)
	goto aF
aG:
	if bK != 0 {
		goto k
	}
	if A&3 != 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d6&31 == 5 {
		bM = A
		goto aM
	}
k:
	goto aH
aI:
	m.StepsLeft = b - 1
	d8 = Fn4071(m, A, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto aO
	}
	aT = d8
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT
	goto aL
aN:
	bO = bM
	goto j
J:
	en = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ak = en
	goto K
L:
	bQ = 0
	ep = m.G1
	if ep == 2 {
		goto aP
	}
	al = ak
	bS = bQ
aQ:
	ew = m.G1
	if ew != 0 {
		goto aR
	}
	am = 0
aS:
	ex = m.G1
	ey = m.G1
	if ey == 2 {
		goto aT
	}
	bT = bQ
aU:
	if base.B2i32(ex == 0)|base.B2i32(bT == 0) != 0 {
		goto aV
	}
	aU = al
aW:
	eH = m.G1
	if eH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bX = 1
	eT = m.G1
	if eT == bX {
		h = ak
		i = ai
		j = t
		k = x
		l = o
		n = bX
		goto a
	}
	an = bW
	goto M
aY:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = al
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = am
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 8
	bW = 0
	goto l
aP:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bR)))
	ev = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	al = eu
	bS = ev
	goto aQ
aR:
	am = bS
	goto aS
aT:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bT = eE
	goto aU
aV:
	m.StepsLeft = b - 1
	eF = Fn1944(m, al)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto aY
	}
	aU = eF
	goto aW
aX:
	if aU < 0 {
		aV = am
		goto m
	}
	bU = aU & 16777215
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	if eI <= bU {
		aV = am
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bU*12)+uint32(_consts[1])))
	aV = eJ
m:
	bW = aV
	goto l
N:
	bY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eV = base.B2i32(bY != 1)
	if bY != 1 {
		goto aZ
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(an+71))))
	bZ = eW & 1
	if bZ == 0 {
		eX = *(*int32)(unsafe.Add(a, uint32(c)+124))
		cc = bZ
		O = eX
		goto X
	}
aZ:
	eY = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = eY
	aW = eV
	goto O
P:
	m.StepsLeft = b - 1
	Fn2311(m, ao, 16840054, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		h = ao
		i = aW
		j = t
		k = x
		l = o
		n = 2
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ap = 0
	e3 = m.G1
	if e3 == 2 {
		goto a0
	}
	aZ = x
	b0 = ap
	b1 = ap
	a0 = ap
a1:
	fc = m.G1
	if fc == 2 {
		goto a2
	}
	a1 = ap
a3:
	fj = m.G1
	if fj == 0 {
		goto a4
	}
	a2 = b0
	ar = b1
a5:
	fl = m.G1
	if fl == 0 {
		goto a6
	}
	as = aZ
a7:
	fn = m.G1
	b3 = 0
	if base.B2i32(fn == b3)|base.B2i32(a1 == b3) != 0 {
		goto a8
	}
a9:
	fp = m.G1
	if fp == 0 {
		goto ba
	}
	N = as
bb:
	fq = m.G1
	if fq == 0 {
		goto bc
	}
	a3 = ar
	a4 = a0
bd:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(a1 == 1) != 0 {
		goto be
	}
	b6 = N
bf:
	fw = m.G1
	if fw == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fG = m.G1
	if fG == 1 {
		h = aX
		i = aY
		j = t
		k = x
		l = o
		n = 3
		goto a
	}
	a5 = cb
	goto U
a0:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 16
	e7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aZ = e8
	b0 = fb
	b1 = e9
	a0 = fa
	goto a1
o:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = ca
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(at))) = b7
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a2
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	cb = 0
	goto n
a2:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	a1 = fi
	goto a3
a4:
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	fk = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	a2 = b2
	ar = base.B2i32(fk == 1)
	goto a5
a6:
	if ar != 0 {
		N = aZ
		goto bb
	}
	fm = *(*int32)(unsafe.Add(a, _consts[2]))
	as = fm
	goto a7
a8:
	b4 = 0
	m.StepsLeft = b - 1
	Fn2311(m, as, 16826640, b4)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		b7 = as
		b8 = ar
		b9 = a0
		ca = b4
		goto o
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	fr = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	fs = Fn7293(m, N)
	a = m.M
	b = m.StepsLeft
	a3 = fr
	a4 = fs
	goto bd
be:
	m.StepsLeft = b - 1
	fu = Fn5236(m, a3, N, a4, a2)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fv = m.G1
	if fv == b5 {
		b7 = N
		b8 = a3
		b9 = a4
		ca = b5
		goto o
	}
	b6 = fu
	goto bf
bg:
	cb = b6
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a5
	goto W
Y:
	cd = O + 12
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	ce = 0
	cf = base.B2i32(fJ&32 == ce)
	if cf == ce {
		goto bh
	}
	cg = cd
bi:
	fL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e = cg
	d = fL
	E = cf
	goto Z
bh:
	fK = *(*int32)(unsafe.Add(a, uint32(cd)))
	cg = fK
	goto bi
aa:
	m.StepsLeft = b - 1
	fN = Fn2338(m, t, 17127700)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = e
		i = d
		j = t
		k = E
		l = o
		n = 4
		goto a
	}
	a6 = fN
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17127960
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	ch = 0
	if e&3 == ch {
		goto p
	}
	if d == 0 {
		goto p
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fQ == 0 {
		goto bj
	}
	ci = 1
	P = d - ci
	cj = 0
	ck = base.B2i32(P != cj)
	Q = e + ci
	if Q&3 == cj {
		p = Q
		q = P
		z = ck
		goto b
	}
	if P == 0 {
		p = Q
		q = P
		z = ck
		goto b
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if fR == 0 {
		F = Q
		G = P
		goto c
	}
	cl = 2
	R = d - cl
	cm = 0
	cn = base.B2i32(R != cm)
	S = e + cl
	if S&3 == cm {
		p = S
		q = R
		z = cn
		goto b
	}
	if R == 0 {
		p = S
		q = R
		z = cn
		goto b
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if fS == 0 {
		F = S
		G = R
		goto c
	}
	a7 = 3
	T = d - a7
	co = 0
	cp = base.B2i32(T != co)
	U = e + a7
	if U&a7 == co {
		p = U
		q = T
		z = cp
		goto b
	}
	if T == 0 {
		p = U
		q = T
		z = cp
		goto b
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if fT == 0 {
		F = U
		G = T
		goto c
	}
	cq = 4
	cr = d - cq
	p = e + cq
	q = cr
	z = base.B2i32(cr != 0)
b:
	if z == 0 {
		goto q
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if fU == 0 {
		ba = p
		av = q
		goto r
	}
	if uint32(q) < 4 {
		ba = p
		av = q
		goto r
	}
	au = p
	a8 = q
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(au)))
	cs = fV ^ 0
	ct = -2139062144
	if (16843008-cs|cs)&ct != ct {
		F = au
		G = a8
		goto c
	}
	cu = 4
	cv = au + cu
	a9 = a8 - cu
	if 3 < uint32(a9) {
		au = cv
		a8 = a9
		goto bk
	}
	ba = cv
	av = a9
r:
	if av == 0 {
		goto q
	}
	F = ba
	G = av
c:
	aw = F
	cw = G
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if 0 == fW {
		goto bm
	}
	cx = 1
	cy = cw - cx
	if cy != 0 {
		aw = aw + cx
		cw = cy
		goto bl
	}
q:
	cz = 0
bn:
	V = base.B2i32(cz == 0)
	goto ad
p:
	p = e
	q = d
	z = base.B2i32(d != ch)
	goto b
bj:
	F = e
	G = d
	goto c
bm:
	cz = aw
	goto bn
ae:
	cA = fX
	goto af
ag:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(f == 5) != 0 {
		goto bo
	}
	y = o
bp:
	gv = m.G1
	if gv == 0 {
		goto bq
	}
	r = d
	cI = V
br:
	g = e
	cJ = cI
	cK = E
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto bt
	}
	az = cJ
	aA = cK
bu:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 6) != 0 {
		goto bv
	}
	aB = az
bw:
	gA = m.G1
	if gA == 0 {
		goto bx
	}
	u = aA
by:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 7) != 0 {
		goto bz
	}
	cL = aB
bA:
	gF = m.G1
	if gF == 0 {
		goto bB
	}
	bk = g
	s = cL
bC:
	gL = m.G1
	if gL == 0 {
		goto bD
	}
	bl = bk
	aG = u
bE:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 8) != 0 {
		goto bF
	}
	c5 = s
bG:
	B = bl
	bm = c5
	Y = aG
s:
	gR = m.G1
	if gR == 0 {
		goto bH
	}
	bn = bm
bI:
	gS = m.G1
	if gS == 0 {
		aN = B
		ac = r
		ad = bn
		ae = Y
		C = y
		goto f
	}
	aH = B
	c7 = r
	c8 = bn
	Z = Y
	aI = y
	goto ah
bo:
	ax = 0
	fZ = m.G1
	if fZ == 2 {
		goto bJ
	}
	ay = ax
	bc = ax
	cB = ax
bK:
	f7 = m.G1
	if f7 == 2 {
		goto bL
	}
	cC = ax
bM:
	ge = m.G1
	if ge == 0 {
		goto bN
	}
	bd = cB
bO:
	gg = m.G1
	cD = 0
	if base.B2i32(gg == cD)|base.B2i32(cC == cD) != 0 {
		goto bP
	}
	cF = ay
bQ:
	gj = m.G1
	if gj == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gu = m.G1
	if gu == 1 {
		h = e
		i = d
		j = V
		k = E
		l = o
		n = 5
		goto a
	}
	y = cG
	goto bp
bJ:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 12
	f3 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ay = f4
	bc = f5
	cB = f6
	goto bK
bS:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cE
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ay
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = bd
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	cG = 0
	goto t
bL:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cC = gd
	goto bM
bN:
	gf = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = gf
	goto bO
bP:
	cE = 0
	m.StepsLeft = b - 1
	gh = Fn5245(m, bd, ay, bc, cE)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bS
	}
	cF = gh
	goto bQ
bR:
	cG = cF
	goto t
bq:
	cH = base.B2i32(d <= 0)
	if d <= 0 {
		aN = e
		ac = d
		ad = cH
		ae = E
		C = y
		goto f
	}
	r = e + d
	cI = cH
	goto br
bt:
	az = c + 12
	aA = c + 4
	goto bu
bv:
	m.StepsLeft = b - 1
	gy = Fn329(m, az, g, aA)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		h = g
		i = r
		j = az
		k = aA
		l = y
		n = 6
		goto a
	}
	aB = gy
	goto bw
bx:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = gB
	goto by
bz:
	m.StepsLeft = b - 1
	gD = Fn5258(m, y, u, aB)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		h = g
		i = r
		j = aB
		k = u
		l = y
		n = 7
		goto a
	}
	cL = gD
	goto bA
bB:
	if g&3 == 0 {
		H = g
		goto d
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gG == 0 {
		goto bT
	}
	aC = g + 1
	if aC&3 == 0 {
		H = aC
		goto d
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if gH == 0 {
		W = aC
		goto e
	}
	aD = g + 2
	if aD&3 == 0 {
		H = aD
		goto d
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gI == 0 {
		W = aD
		goto e
	}
	cM = 3
	aE = g + cM
	if aE&cM == 0 {
		H = aE
		goto d
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if gJ == 0 {
		W = aE
		goto e
	}
	bf = g + 4
	if bf&3 != 0 {
		W = bf
		goto e
	}
	H = bf
d:
	cN = H - 5
	cO = H - 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = 4
	cQ = cN + cP
	bg = cO + cP
	cR = *(*int32)(unsafe.Add(a, uint32(bg)))
	cS = -2139062144
	if (16843008-cR|cR)&cS == cS {
		cN = cQ
		cO = bg
		goto bU
	}
	cT = cQ
	bh = bg
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = 1
	cV = cT + cU
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if gK != 0 {
		cT = cV
		bh = bh + cU
		goto bV
	}
	W = cV
e:
	cW = W - g
bW:
	cX = cW + g
	if c+16 != u {
		goto bX
	}
bY:
	bk = base.B2i32(uint32(cX) < uint32(r))
	s = cX
	goto bC
bT:
	cW = 0
	goto bW
bX:
	if u == 0 {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, _consts[5]))
	if cY != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn7301(m, u)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	goto bY
bZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+552)))
	m.StepsLeft = b - 1
	X = Fn7305(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, u)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto g
	}
	c0 = cZ + 4
	bi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(bi) < uint32(X) {
		goto b0
	}
	c1 = X
b1:
	*(*int32)(unsafe.Add(a, uint32(c0))) = bi - c1
	c2 = cZ + 632
	bj = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(bj) < uint32(X) {
		goto b2
	}
	c3 = X
b3:
	*(*int32)(unsafe.Add(a, uint32(c2))) = bj - c3
	goto g
b0:
	c1 = bi
	goto b1
b2:
	c3 = bj
	goto b3
bD:
	if bk == 0 {
		goto b4
	}
	aF = s
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if gM != 0 {
		I = aF
		goto b6
	}
	c4 = aF + 1
	if uint32(c4) < uint32(r) {
		aF = c4
		goto b5
	}
	I = r
b6:
	gN = base.B2i32(uint32(I) <= uint32(s))
	if uint32(I) <= uint32(s) {
		B = I
		bm = s
		Y = gN
		goto s
	}
	bl = I
	aG = I - s
	goto bE
b4:
	B = s
	bm = s
	Y = u
	goto s
bF:
	m.StepsLeft = b - 1
	gP = Fn5258(m, y, s, aG)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		h = bl
		i = r
		j = s
		k = aG
		l = y
		n = 8
		goto a
	}
	c5 = gP
	goto bG
bH:
	c6 = base.B2i32(uint32(B) < uint32(r))
	if uint32(B) < uint32(r) {
		g = B
		cJ = c6
		cK = Y
		goto bs
	}
	bn = c6
	goto bI
ai:
	aJ = c + 12
	J = c + 4
	goto aj
ak:
	m.StepsLeft = b - 1
	gV = Fn329(m, aJ, aH, J)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		h = aH
		i = aJ
		j = J
		k = Z
		l = aI
		n = 9
		goto a
	}
	aa = gV
	goto al
am:
	gY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = gY
	goto an
ao:
	bo = 0
	g0 = m.G1
	if g0 == 2 {
		goto b7
	}
	aL = v
	bp = aa
	c9 = bo
	da = bo
b8:
	g9 = m.G1
	if g9 == 2 {
		goto b9
	}
	db = bo
ca:
	hg = m.G1
	if hg == 0 {
		goto cb
	}
	bq = c9
	br = da
cc:
	hj = m.G1
	dc = 0
	if base.B2i32(hj == dc)|base.B2i32(db == dc) != 0 {
		goto cd
	}
	dd = aL
ce:
	hm = m.G1
	if hm == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hw = m.G1
	if hw == 1 {
		h = v
		i = aa
		j = J
		k = Z
		l = aI
		n = 10
		goto a
	}
	bs = de
	goto ap
b7:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 16
	g4 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = g5
	bp = g6
	c9 = g8
	da = g7
	goto b8
cg:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bq
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 16
	de = 0
	goto u
b9:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	db = hf
	goto ca
cb:
	hh = *(*int32)(unsafe.Add(a, _consts[6]))
	hi = *(*int32)(unsafe.Add(a, _consts[4]))
	bq = hi
	br = hh
	goto cc
cd:
	m.StepsLeft = b - 1
	hk = Fn5236(m, bq, aL, bp, br)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto cg
	}
	dd = hk
	goto ce
cf:
	de = dd
	goto u
aq:
	if c+16 == v {
		aN = v
		ac = aa
		ad = J
		ae = Z
		C = bs
		goto f
	}
	if v == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	if df != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn7301(m, v)
	a = m.M
	b = m.StepsLeft
h:
	goto ar
ch:
	dg = *(*int32)(unsafe.Add(a, uint32(df+552)))
	m.StepsLeft = b - 1
	ab = Fn7305(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, v)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto h
	}
	dh = dg + 4
	bt = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(bt) < uint32(ab) {
		goto ci
	}
	di = ab
cj:
	*(*int32)(unsafe.Add(a, uint32(dh))) = bt - di
	dj = dg + 632
	bu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(bu) < uint32(ab) {
		goto ck
	}
	dk = ab
cl:
	*(*int32)(unsafe.Add(a, uint32(dj))) = bu - dk
	goto h
ci:
	di = bt
	goto cj
ck:
	dk = bu
	goto cl
as:
	hz = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aO = hz
	goto at
au:
	hB = m.G1
	if hB == 2 {
		goto cm
	}
	bv = C
	aP = aO
cn:
	hI = m.G1
	if hI == 2 {
		goto co
	}
	bw = 0
cp:
	hP = m.G1
	dm = 0
	if base.B2i32(hP == dm)|base.B2i32(bw == dm) != 0 {
		goto cq
	}
	bx = aP
cr:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(bw == 1) != 0 {
		goto cs
	}
v:
	h4 = m.G1
	if h4 == 1 {
		h = aO
		i = ac
		j = ad
		k = ae
		l = C
		n = 11
		goto a
	}
	goto av
cm:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 8
	hF = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(dl)))
	hH = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	bv = hG
	aP = hH
	goto cn
w:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = dp
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bv
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = do
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 8
	goto v
co:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	bw = hO
	goto cp
cq:
	m.StepsLeft = b - 1
	hQ = Fn1944(m, aP)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		do = aP
		dp = 0
		goto w
	}
	bx = hQ
	goto cr
cs:
	m.StepsLeft = b - 1
	hT = Fn1971(m, bv, bx)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hU = m.G1
	if hU == dn {
		do = bx
		dp = dn
		goto w
	}
	goto v
aw:
	m.G0 = c + 128
	m.StepsLeft = b
	return C
ax:
	dr = 1
	m.StepsLeft = b - 1
	Fn6149(m, aQ, 0, dr)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == dr {
		h = aQ
		i = by
		j = bz
		k = bA
		l = bB
		n = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cz, cA, cB, cC, cD, d, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, l, c, h, K, D, a9, L, an, ao, ba, N, ap int32
	var O, cR, cS, cT, cU, cV, cW, cX, P, cY, bb, bc, aq, n, cZ, bd int32
	var c0, c1, ar, c2, c3, c4, be, c5, bf, c6, bg, o, p, c7, c8, c9 int32
	var bh, bi, Q, as, at, au, av, E, da, bj, bk, R, bl, bm, bn, bo int32
	var bp, bq, F, db, dc, br, bs, k, v, bt, aw, q, w, dd, de, G int32
	var ax, df, S, dg, ay, dh, di, dj, dk, dl, x, dm, dn, do, dp, dq int32
	var dr, r, T, az, U, bu, bv, ds, dt, du, dv, dw, dx, dy, bw, dz int32
	var dA, bx, V, e, dB, by, bz, dC, bA, aA, aB, aC, dD, bB, dE, dF int32
	var aD, dG, dH, dI, aE, dJ, dK, dL, dM, dN, dO, dP, y, dQ, dR, dS int32
	var bC, bD, dT, H, dU, bE, bF, bG, W, X, Y, dV, bH, bI, bJ, bK int32
	var aF, aG, dW, Z, bL, bM, bN, bO, bP, bQ, bR, z, s, bS, bT, dX int32
	var dY, bU, aa, bV, bW, bX, bY, aH, ab, dZ, i, aI, d0, bZ, b0, b1 int32
	var d1, aJ, aK, ac, aL, b2, b3, b4, b5, b6, b7, b8, b9, aM, ca, aN int32
	var d2, aO, d3, d4, d5, d6, d7, A, d8, d9, ea, eb, ec, ed, t, ad int32
	var aP, ae, cb, cc, ee, ef, eg, eh, ei, ej, ek, cd, el, em, ce, af int32
	var f, en, cf, eo, cg, aQ, aR, ch, ep, ci, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, B, eC, eD, eE, eF, eG, aS, eH, ag, eI int32
	var ah, eJ, cj, ai, eK, aT, C, ck, cl, cm, cn, aU, co, cp, cq, aV int32
	var cr, cs, eL, I, aW, aX, aj, u, aY, ak, al, ct, cu, cv, eM, cw int32
	var am, J, cx, cy, eN, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, eO int32
	var eP, eQ, eR, eS, eT, g, eU, eV, eW int32
	_ = eq
	j = 0
	cz = m.G1
	if cz == 2 {
		goto m
	}
	l = l0
	c = l1
	h = l2
	K = l3
	D = l4
	a9 = j
	L = j
	an = j
	ao = j
	ba = j
	N = j
	ap = j
	O = j
n:
	cR = m.G1
	if cR == 2 {
		goto o
	}
	P = j
p:
	cY = m.G1
	if cY == 0 {
		goto q
	}
	aq = a9
	n = ba
r:
	cZ = m.G1
	bd = 0
	if base.B2i32(cZ == bd)|base.B2i32(P == bd) != 0 {
		goto s
	}
	ar = aq
t:
	c2 = m.G1
	if c2 == 0 {
		goto u
	}
	Q = h
	as = D
	at = ar
	au = an
	av = ao
	E = ap
v:
	da = m.G1
	if da == 0 {
		goto w
	}
	bj = L
	bk = N
	R = O
x:
	bl = Q
	bm = as
	bn = at
	bo = bj
	bp = au
	bq = av
	F = bk
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db == 0 {
		goto z
	}
	br = bl
	bs = bm
A:
	k = br
	v = bs
	bt = bn
	aw = bo
	q = bp
	w = bq
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = m.G1
	if dd == 0 {
		goto C
	}
	G = bt
	ax = aw
D:
	df = m.G1
	if df == 0 {
		goto E
	}
	S = ax
F:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(P == 1) != 0 {
		goto G
	}
	H = S
H:
	dU = m.G1
	if dU != 0 {
		goto I
	}
	if uint32(q) < uint32(H) {
		goto a
	}
	bE = q - H
	bF = H + w
	bG = 0
J:
	W = bE
	X = bF
	Y = bG
K:
	dV = m.G1
	if dV == 0 {
		goto L
	}
	bK = k
	aF = v
	aG = G
M:
	dW = m.G1
	if dW == 0 {
		goto N
	}
	bM = bK
	bN = F
O:
	bO = bM
	bP = aF
	bQ = aG
	bR = Y
	z = W
	s = X
	bS = bN
	bT = R
P:
	dX = m.G1
	if dX == 0 {
		goto Q
	}
	b7 = bO
	b8 = bP
	b9 = bQ
	aM = bR
	ca = z
	aN = s
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(P == 2) != 0 {
		goto S
	}
T:
	eG = m.G1
	if eG == 0 {
		goto U
	}
a:
	eN = m.G1
	if eN == 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return
m:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 52
	cD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = cE
	c = cQ
	h = cF
	K = cG
	D = cH
	a9 = cI
	L = cJ
	an = cL
	ao = cK
	ba = cM
	N = cN
	ap = cO
	O = cP
	goto n
d:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = a8
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = a7
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 52
	m.StepsLeft = b
	return
o:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	P = cX
	goto p
q:
	bb = m.G0
	bc = bb - 32
	m.G0 = bc
	aq = bb
	n = bc
	goto r
s:
	m.StepsLeft = b - 1
	c0 = Fn480(m, l, c, h, D)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aZ = h
		a0 = D
		a1 = aq
		a2 = L
		a3 = an
		a4 = ao
		a5 = N
		a6 = ap
		a7 = O
		a8 = 0
		goto d
	}
	ar = c0
	goto t
u:
	if ar != 0 {
		goto a
	}
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(l)+16)))
	if c3 < 0 {
		goto X
	}
	switch D - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		o = h
		p = c
	}
e:
	c7 = 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(c7)
	if o == 0 {
		goto a
	}
	c8 = 46
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(c8)
	c9 = base.B2i32(o == 1)
	if o == 1 {
		goto a
	}
	bh = 2
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Q = base.B2i32(bi == 0)
	as = c9
	at = p
	au = o - bh
	av = p + bh
	E = bi
	goto v
X:
	c4 = 45
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c4)
	if h == 0 {
		goto a
	}
	be = 1
	o = h - be
	p = c + be
	goto e
Z:
	c6 = 43
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c6)
	if h == 0 {
		goto a
	}
	bg = 1
	o = h - bg
	p = c + bg
	goto e
Y:
	c5 = 32
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c5)
	if h == 0 {
		goto a
	}
	bf = 1
	o = h - bf
	p = c + bf
	goto e
w:
	if Q != 0 {
		bO = Q
		bP = as
		bQ = at
		bR = L
		z = au
		s = av
		bS = N
		bT = O
		goto P
	}
	bj = 1
	bk = 0
	R = l + 20
	goto x
z:
	dc = *(*int32)(unsafe.Add(a, uint32(R+F<<2)))
	br = 100000000
	bs = dc
	goto A
C:
	de = base.I32_div_u_s(v, k)
	G = de
	ax = base.B2i32(aw == 0)
	goto D
E:
	if ax == 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = G
	S = n + 16
	goto F
aa:
	if uint32(v) < uint32(k) {
		W = q
		X = w
		Y = 1
		goto K
	}
	goto ab
G:
	ay = 0
	dh = m.G1
	if dh == 2 {
		goto ac
	}
	r = w
	T = q
	az = 16782649
	U = S
	bu = ay
	bv = ay
ad:
	ds = m.G1
	if ds == 2 {
		goto ae
	}
	bw = ay
af:
	dz = m.G1
	if dz == 0 {
		goto ag
	}
	V = bu
	e = bv
ah:
	dB = m.G1
	if dB == 0 {
		goto ai
	}
	aB = T
	aC = V
aj:
	dD = m.G1
	bB = 0
	if base.B2i32(dD == bB)|base.B2i32(bw == bB) != 0 {
		goto ak
	}
	aD = aC
al:
	dG = m.G1
	if dG == 0 {
		goto am
	}
an:
	aE = aD
i:
	dJ = m.G1
	if dJ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bD = 1
	dT = m.G1
	if dT == bD {
		aZ = k
		a0 = v
		a1 = G
		a2 = S
		a3 = q
		a4 = w
		a5 = F
		a6 = E
		a7 = R
		a8 = bD
		goto d
	}
	H = bC
	goto H
ac:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	do = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+20))
	r = dm
	T = dn
	az = do
	U = dp
	bu = dr
	bv = dq
	goto ad
ap:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aC
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	bC = 0
	goto j
ae:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bw = dy
	goto af
ag:
	dA = m.G0
	bx = dA - 32
	m.G0 = bx
	V = base.B2i32(r == 0)
	e = bx
	goto ah
ai:
	if V == 0 {
		goto aq
	}
	bz = V
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	dC = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3215
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bA
	if r != 0 {
		goto as
	}
	aA = bA
at:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA
	aB = e + 4
	aC = bz
	goto aj
aq:
	by = -1
	if T <= 0 {
		aE = by
		goto i
	}
	bz = by
	goto ar
as:
	aA = T - 1
	goto at
ak:
	m.StepsLeft = b - 1
	dE = Fn5164(m, aB, az, U)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto ap
	}
	aD = dE
	goto al
am:
	if r == 0 {
		aE = aD
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(dI)
	goto an
ao:
	m.G0 = e + 32
	bC = aE
	goto j
I:
	bE = q
	bF = w
	bG = H
	goto J
L:
	bH = v - k*G
	bI = base.B2i32(9 < uint32(k))
	bJ = base.I32_div_u_s(k, int32(10))
	if 9 < uint32(k) {
		k = bJ
		v = bH
		bt = bI
		aw = Y
		q = W
		w = X
		goto B
	}
	bK = bJ
	aF = bH
	aG = bI
	goto M
N:
	Z = F + 1
	bL = base.B2i32(E != Z)
	if E != Z {
		bl = bL
		bm = aF
		bn = aG
		bo = Y
		bp = W
		bq = X
		F = Z
		goto y
	}
	bM = bL
	bN = Z
	goto O
Q:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = dY * 9
	aa = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aa) <= 99999999 {
		goto au
	}
	aH = bU
av:
	ab = s - 1
	if uint32(ab) <= uint32(c) {
		aJ = ab
		aK = aa
		ac = z
		aL = s
		goto k
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dZ != 48 {
		aJ = ab
		aK = aa
		ac = z
		aL = s
		goto k
	}
	i = s - 2
	aI = z
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(d0)
	if uint32(i) <= uint32(c) {
		goto ax
	}
	bZ = 1
	b0 = i - bZ
	b1 = aI + bZ
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d1 == 48 {
		i = b0
		aI = b1
		goto aw
	}
	aJ = i
	aK = b0
	ac = b1
	aL = i + 1
k:
	b2 = aJ
	b3 = aK
	b4 = ac
	b5 = ac
	b6 = aL
ay:
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	b7 = aH
	b8 = b2
	b9 = b3
	aM = b4
	ca = b5
	aN = b6
	goto R
au:
	bV = bU
	bW = 100000000
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = bV - 1
	bY = base.I32_div_u_s(bW, int32(10))
	if uint32(aa) < uint32(bY) {
		bV = bX
		bW = bY
		goto az
	}
	aH = bX
	goto av
ax:
	b2 = i
	b3 = i
	b4 = z + s + (c ^ -1)
	b5 = aI
	b6 = i + 1
	goto ay
S:
	aO = 0
	d3 = m.G1
	if d3 == 2 {
		goto aA
	}
	t = aN
	ad = aM
	aP = 16862436
	ae = n
	cb = aO
	cc = aO
aB:
	ee = m.G1
	if ee == 2 {
		goto aC
	}
	cd = aO
aD:
	el = m.G1
	if el == 0 {
		goto aE
	}
	af = cb
	f = cc
aF:
	en = m.G1
	if en == 0 {
		goto aG
	}
	aR = ad
	ch = af
aH:
	ep = m.G1
	ci = 0
	if base.B2i32(ep == ci)|base.B2i32(cd == ci) != 0 {
		goto aI
	}
aJ:
	es = m.G1
	if es == 0 {
		goto aK
	}
f:
	ev = m.G1
	if ev == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eF = m.G1
	if eF == 1 {
		aZ = b7
		a0 = b8
		a1 = b9
		a2 = aM
		a3 = ca
		a4 = aN
		a5 = bS
		a6 = E
		a7 = bT
		a8 = 2
		goto d
	}
	goto T
aA:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 24
	d7 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(A)+20))
	t = d8
	ad = d9
	aP = ea
	ae = eb
	cb = ed
	cc = ec
	goto aB
aM:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ch
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	goto l
aC:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cd = ek
	goto aD
aE:
	em = m.G0
	ce = em - 32
	m.G0 = ce
	af = base.B2i32(t == 0)
	f = ce
	goto aF
aG:
	if af == 0 {
		goto aN
	}
	cf = af
aO:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	eo = 520
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3215
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cg
	if t != 0 {
		goto aP
	}
	aQ = cg
aQ:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	aR = f + 4
	ch = cf
	goto aH
aN:
	if ad <= 0 {
		goto f
	}
	cf = -1
	goto aO
aP:
	aQ = ad - 1
	goto aQ
aI:
	m.StepsLeft = b - 1
	eq = Fn5164(m, aR, aP, ae)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto aM
	}
	goto aJ
aK:
	if t == 0 {
		goto f
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(eu)
	goto f
aL:
	m.G0 = f + 32
	goto l
U:
	if K == 0 {
		goto a
	}
	aS = 0
	if c&3 == aS {
		C = c
		goto b
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eH == 0 {
		goto aR
	}
	ag = c + 1
	if ag&3 == 0 {
		C = ag
		goto b
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eI == 0 {
		I = ag
		goto c
	}
	ah = c + 2
	if ah&3 == 0 {
		C = ah
		goto b
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eJ == 0 {
		I = ah
		goto c
	}
	cj = 3
	ai = c + cj
	if ai&cj == 0 {
		C = ai
		goto b
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if eK == 0 {
		I = ai
		goto c
	}
	aT = c + 4
	if aT&3 != 0 {
		I = aT
		goto c
	}
	C = aT
b:
	ck = C - 5
	cl = C - 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = 4
	cn = ck + cm
	aU = cl + cm
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	cp = -2139062144
	if (16843008-co|co)&cp == cp {
		ck = cn
		cl = aU
		goto aS
	}
	cq = cn
	aV = aU
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = 1
	cs = cq + cr
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if eL != 0 {
		cq = cs
		aV = aV + cr
		goto aT
	}
	I = cs
c:
	aW = I - c
aU:
	if aW == 0 {
		goto g
	}
	aX = 1
	aj = aS
	u = aW
	aY = aS
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = c + aY
	al = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	ct = al & 255
	if ct == 0 {
		goto g
	}
	if base.B2i32(al == 32)|base.B2i32(uint32(al-9) < 5) != 0 {
		am = aj
		J = u
		goto h
	}
	switch ct - 43 {
	case 0, 2:
		am = aj
		J = u
		goto h
	default:
	case 3:
		cw = u
		goto aW
	}
	if al&-33 == 69 {
		goto g
	}
	cu = aj + 1
	if uint32(cu) <= uint32(K) {
		am = cu
		J = u
		goto h
	}
	cv = aX + u
	if cv != 0 {
		goto aX
	}
aY:
	eM = 32
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(eM)
	cw = u + 1
aW:
	am = 0
	J = cw
h:
	cx = 1
	cy = aY + cx
	if uint32(cy) < uint32(J) {
		aX = aX - cx
		aj = am
		u = J
		aY = cy
		goto aV
	}
g:
	goto a
aR:
	aW = 0
	goto aU
aX:
	base.MemoryCopy(m, ak+1, ak, cv)
	goto aY
V:
	m.G0 = n + 32
	goto W
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, am, an, ao, ap, aq, w, ar, as, at, au, av, f, z, g, l int32
	var N, aw, ax, ay, az, aA, aB, aC, j, aD, aE, A, aF, S, aG, aH int32
	var h, aI, T, U, aJ, aK, b, aL, aM, n, aN, V, aO, W, aP, aQ int32
	var B, C, aR, aS, X, aT, d, aU, Y, Z, aV, aW, aX, D, aa, aY int32
	var aZ, E, a0, a1, a2, F, a3, k, ab, ac, a4, a5, a6, G, o, a7 int32
	var a8, a9, e, ba, ad, ae, bb, bc, af, O, bd, be, bf, H, bg, bh int32
	var x, I, ag, bi, P, bj, J, bk, bl, bm, K, bn, u, v, Q, bo int32
	var bp, L, bq, br, bs, i, bt, ah, bu, bv, p, q, r, s, t, bw int32
	var bx, by, bz, bA, bB, y, bC, bD, bE int32
	var ai, bF, bG, aj, bH, bI, bJ, bK, ak, bL, bM, bN, bO, al, bP, bQ int64
	R = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	f = l0
	z = l1
	g = l2
	l = l3
	N = R
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	j = R
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	A = z
h:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(j == S) != 0 {
		goto i
	}
	h = A
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	b = h
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	n = N
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	B = l
	C = n
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = B
r:
	aU = m.G1
	if aU == 0 {
		goto s
	}
	D = d
	aa = C
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	E = aa
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	F = f
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	k = F
	ab = D
	ac = E
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	G = ab
	o = ac
B:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = G
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	O = o
F:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	H = k
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	x = H
	I = e
	ag = O
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	J = ag
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	K = x
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	u = K
	v = I
	Q = J
b:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	L = Q
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = L
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+16))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = ar
	z = av
	g = as
	l = at
	N = au
	goto d
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = t
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = c
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	j = aC
	goto f
g:
	if z != 0 {
		b = z
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+172))
	A = aE
	goto h
i:
	m.StepsLeft = c - 1
	aG = Fn3848(m, A, 43, 36)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		p = f
		q = A
		r = l
		s = N
		t = 0
		goto a
	}
	h = aG
	goto j
k:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = ai
	*(*int64)(unsafe.Add(a, uint32(h+12))) = ai
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 11008
	bF = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bG
	T = *(*int32)(unsafe.Add(a, uint32(f)+176))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = T + U
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ&32767 | aK<<15
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = U
	m.StepsLeft = c
	return h
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(uint32(aM)>>8)&127 - 43
	goto n
o:
	switch n {
	case 0:
	default:
		u = f
		v = l
		Q = n
		goto b
	case 33:
		x = f
		I = l
		ag = n
		goto J
	case 34:
		k = f
		ab = l
		ac = n
		goto z
	case 36:
		D = l
		aa = n
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 0 {
		goto U
	}
	W = b
V:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+172))
	B = aQ
	C = W
	goto p
U:
	aO = *(*int32)(unsafe.Add(a, uint32(V)+28))
	W = aO
	goto V
q:
	m.StepsLeft = c - 1
	aS = Fn3848(m, B, 43, 36)
	a = m.M
	c = m.StepsLeft
	X = 1
	aT = m.G1
	if aT == X {
		p = f
		q = b
		r = B
		s = C
		t = X
		goto a
	}
	d = aS
	goto r
s:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aj
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	bH = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bI
	Y = *(*int32)(unsafe.Add(a, uint32(f)+176))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = Y + Z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&32767 | aV<<15
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = d
	bJ = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bJ
	m.StepsLeft = c
	return b
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = aZ
	goto v
w:
	m.StepsLeft = c - 1
	a1 = Fn808(m, f, E, g, D)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		p = f
		q = b
		r = D
		s = E
		t = 2
		goto a
	}
	F = a1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	bK = *(*int64)(unsafe.Add(a, uint32(F)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bK
	m.StepsLeft = c
	return b
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+172))
	G = a6
	o = a5
	goto B
C:
	m.StepsLeft = c - 1
	a8 = Fn3848(m, G, 43, 36)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		p = k
		q = b
		r = G
		s = o
		t = 3
		goto a
	}
	e = a8
	goto D
E:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ak
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	bL = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bM
	ad = *(*int32)(unsafe.Add(a, uint32(k)+176))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = bb&32767 | bc<<15
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	O = af
	goto F
G:
	m.StepsLeft = c - 1
	be = Fn794(m, k, e, g)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		p = k
		q = b
		r = e
		s = O
		t = 4
		goto a
	}
	H = be
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	bN = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bN
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj&32512 != 11008 {
		u = x
		v = I
		Q = P
		goto b
	}
	J = P
	goto L
M:
	m.StepsLeft = c - 1
	bl = Fn794(m, x, J, g)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		p = x
		q = b
		r = I
		s = J
		t = 5
		goto a
	}
	K = bl
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	bO = *(*int64)(unsafe.Add(a, uint32(K)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bO
	m.StepsLeft = c
	return b
P:
	bp = *(*int32)(unsafe.Add(a, uint32(u)+172))
	L = bp
	goto Q
R:
	m.StepsLeft = c - 1
	br = Fn3848(m, L, 77, 32)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		p = u
		q = b
		r = v
		s = L
		t = 6
		goto a
	}
	i = br
	goto S
T:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = al
	*(*int64)(unsafe.Add(a, uint32(i+12))) = al
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	bP = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b
	ah = *(*int32)(unsafe.Add(a, uint32(u)+176))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+176)) = ah + 1
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bu&32767 | bv<<15
	m.StepsLeft = c
	return i
}
func Fn1016(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cm, cn, co, cp, cq, y, cr, cs, ct, cu, cv, cw, cx, C, bh int32
	var D, n, r, o, bi, cy, cz, cA, cB, cC, cD, cE, d, cF, cG, bj int32
	var cH, cI, cJ, K, G, cK, cL, cM, bk, cN, cO, bl, L, cP, bm, cQ int32
	var cR, N, cS, H, cT, cU, cV, cW, cX, E, cY, cZ, c0, c1, c2, c3 int32
	var O, aw, ax, ay, az, bn, c4, c5, c6, c7, c8, c9, da, bo, db, dc int32
	var aA, dd, bp, de, df, bq, dg, dh, di, dj, dk, dl, dm, F, dn, do int32
	var dp, br, bs, dq, aB, dr, c, aC, ds, aD, dt, du, dv, dw, dx, dy int32
	var dz, u, dA, dB, dC, dD, dE, dF, dG, aE, dH, aF, dI, aG, bt, bu int32
	var bv, dJ, dK, bw, dL, dM, dN, bx, dO, dP, by, dQ, dR, dS, dT, dU int32
	var bz, dV, dW, dX, dY, dZ, bA, d0, P, d1, d2, d3, s, d4, I, d5 int32
	var d6, d7, bB, bC, d8, aH, Q, d9, bD, R, bE, S, aI, aJ, ea, bF int32
	var eb, ec, ed, ee, ef, bG, eg, eh, T, bH, ei, U, ej, ek, el, em int32
	var en, eo, ep, eq, bI, er, es, aK, et, bJ, eu, ev, aL, ew, ex, ey int32
	var ez, eA, eB, bK, eC, eD, eE, bL, eF, bM, V, J, l, eG, aM, eH int32
	var eI, eJ, eK, eL, eM, eN, v, eO, eP, eQ, eR, eS, eT, eU, aN, eV int32
	var aO, eW, aP, bN, bO, bP, eX, eY, bQ, eZ, e0, e1, bR, e2, e3, bS int32
	var e4, e5, e6, e7, e8, bT, e9, fa, fb, fc, fd, bU, fe, W, ff, fg int32
	var fh, X, fi, fj, Y, bV, t, Z, aa, ab, fk, fl, fm, fn, ac, bW int32
	var bX, bY, fo, fp, aQ, ad, ae, af, fq, fr, fs, p, ft, bZ, fu, b0 int32
	var ag, z, A, fv, fw, aR, fx, fy, fz, fA, fB, aS, fC, fD, fE, ah int32
	var b1, b2, fF, fG, fH, fI, fJ, fK, fL, aT, fM, fN, fO, ai, aU, fP int32
	var b3, fQ, fR, q, fS, fT, fU, b4, fV, fW, b5, fX, b6, b7, b8, fY int32
	var fZ, f0, f1, f2, f3, aV, f4, f5, f6, b9, f7, ca, cb, aj, f8, f9 int32
	var ga, aW, gb, aX, gc, gd, ge, gf, gg, gh, gi, w, gj, gk, gl, gm int32
	var gn, gp, gq, aY, gr, aZ, gs, a0, cc, cd, ce, gt, gu, cf, gv, gw int32
	var gx, cg, gy, gz, ch, gA, gB, gC, gD, gE, ci, gF, gG, gH, gI, gJ int32
	var cj, gK, ak, gL, gM, gN, al, gO, ck, a1, a2, a3, a4, gP, gQ, am int32
	var gR, gS, gT, cl, a5, a6, a7, a8, a9, gU, gV, an, gW, gX, gY, ba int32
	var ao, ap, aq, ar, as, gZ, g0, at, g1, g2, g3, bb, bc, bd, be, bf int32
	var bg, g4, g5, au, g6, g7, g8, av, g9, e, f, g, h, i, j, k int32
	var ha, hb, hc, hd, he, hf, B, hg, hh, hi int32
	x = 0
	cm = m.G1
	if cm == 2 {
		goto w
	}
	C = l0
	bh = x
	D = x
	n = x
	r = x
	o = x
	bi = x
x:
	cy = m.G1
	if cy == 2 {
		goto y
	}
	d = x
z:
	cF = m.G1
	if cF == 0 {
		goto A
	}
	K = bh
	G = bi
B:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	L = K
D:
	cP = m.G1
	bm = 0
	if base.B2i32(cP == bm)|base.B2i32(d == bm) != 0 {
		goto E
	}
	N = L
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
	aB = C
H:
	dr = m.G1
	if dr == 0 {
		av = aB
		goto e
	}
	c = aB
	aC = N
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	P = aC
K:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	s = P
M:
	d4 = m.G1
	if d4 != 0 {
		goto N
	}
	I = base.B2i32(s == 0)
O:
	d5 = m.G1
	if d5 == 0 {
		goto P
	}
	aH = I
	Q = r
Q:
	d9 = m.G1
	if d9 == 0 {
		goto R
	}
	S = s
	aI = aH
	aJ = Q
S:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 4) != 0 {
		goto T
	}
	bM = aJ
U:
	V = S
	J = aI
	l = bM
i:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
	W = V
W:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	X = W
Y:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto Z
	}
	Y = base.B2i32(X == 0)
aa:
	if Y != 0 {
		goto ab
	}
	bV = 1
ac:
	if bV != 0 {
		goto ad
	}
	a1 = X
	a2 = Y
	a3 = n
	a4 = o
ae:
	gP = m.G1
	if gP == 0 {
		goto af
	}
	am = c
ag:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 12) != 0 {
		goto ah
	}
ai:
	gT = m.G1
	if gT == 0 {
		goto aj
	}
	cl = am
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = l
	a9 = a4
ak:
	gU = m.G1
	if gU == 0 {
		goto al
	}
	an = cl
am:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 13) != 0 {
		goto an
	}
ao:
	gY = m.G1
	if gY == 0 {
		goto ap
	}
	ba = an
	ao = a5
	ap = a6
	aq = a7
	ar = a8
	as = a9
j:
	gZ = m.G1
	if gZ == 0 {
		goto aq
	}
	at = ba
ar:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(d == 14) != 0 {
		goto as
	}
at:
	g3 = m.G1
	if g3 == 0 {
		goto au
	}
	bb = at
	bc = ao
	bd = ap
	be = aq
	bf = ar
	bg = as
k:
	g4 = m.G1
	if g4 == 0 {
		goto av
	}
	au = bb
aw:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 15) != 0 {
		goto ax
	}
ay:
	g8 = m.G1
	if g8 == 0 {
		goto az
	}
	av = au
e:
	g9 = m.G1
	if g9 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 28
	cq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	C = cr
	bh = cx
	D = cs
	n = ct
	r = cu
	o = cv
	bi = cw
	goto x
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = k
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = G
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 28
	m.StepsLeft = b
	return 0
y:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	d = cE
	goto z
A:
	cG = m.G0
	bj = cG - 16
	m.G0 = bj
	cH = *(*int32)(unsafe.Add(a, _consts[7]))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	m.StepsLeft = b - 1
	cJ = Fn6142(m, cI)
	a = m.M
	b = m.StepsLeft
	K = base.B2i32(cJ != 0)
	G = bj
	goto B
C:
	if K != 0 {
		c = C
		aC = K
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, _consts[7]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+8)))
	m.StepsLeft = b - 1
	bk = Fn6153(m, cM)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto aB
	}
	bl = 0
aC:
	L = bl
	goto D
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+20)))
	bl = cO
	goto aC
E:
	m.StepsLeft = b - 1
	cQ = Fn5587(m, L)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		e = C
		f = L
		g = D
		h = n
		i = r
		j = o
		k = 0
		goto a
	}
	N = cQ
	goto F
G:
	H = 0
	cT = m.G1
	if cT == 2 {
		goto aD
	}
	O = C
	aw = N
	ax = H
	ay = H
	az = H
	bn = H
aE:
	c4 = m.G1
	if c4 == 2 {
		goto aF
	}
	bo = H
aG:
	db = m.G1
	if db == 0 {
		goto aH
	}
	aA = bn
aI:
	dd = m.G1
	bp = 0
	if base.B2i32(dd == bp)|base.B2i32(bo == bp) != 0 {
		goto aJ
	}
	bq = O
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = 1
	dq = m.G1
	if dq == bs {
		e = C
		f = N
		g = D
		h = n
		i = r
		j = o
		k = bs
		goto a
	}
	aB = br
	goto H
aD:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	O = cY
	aw = cZ
	ax = c0
	ay = c1
	az = c2
	bn = c3
	goto aE
aM:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(F))) = O
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aA
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 24
	br = 0
	goto l
aF:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bo = da
	goto aG
aH:
	m.StepsLeft = b - 1
	dc = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	aA = dc
	goto aI
aJ:
	m.StepsLeft = b - 1
	de = Fn2166(m, O, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aM
	}
	bq = de
	goto aK
aL:
	br = bq
	goto l
J:
	aD = 0
	dt = m.G1
	if dt == 2 {
		goto aN
	}
	u = c
aO:
	dA = m.G1
	if dA == 2 {
		goto aP
	}
	aE = aD
aQ:
	dH = m.G1
	if dH != 0 {
		goto aR
	}
	aF = base.B2i32(u == 0)
aS:
	dI = m.G1
	if dI == 0 {
		goto aT
	}
	bu = aF
	bv = aD
aU:
	dJ = m.G1
	if dJ == 0 {
		goto aV
	}
aW:
	dK = m.G1
	bw = 0
	if base.B2i32(dK == bw)|base.B2i32(aE == bw) != 0 {
		goto aX
	}
f:
	dM = m.G1
	if dM == 0 {
		goto aY
	}
b:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(aE == 1) != 0 {
		goto aZ
	}
a0:
	dP = m.G1
	if dP == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d0 = m.G1
	if d0 == 1 {
		e = c
		f = aC
		g = D
		h = n
		i = r
		j = o
		k = 2
		goto a
	}
	P = bA
	goto K
aN:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	u = dz
	goto aO
n:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = by
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + bz
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = u
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + bz
	bA = 0
	goto m
aP:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aE = dG
	goto aQ
aR:
	aF = aD
	goto aS
aT:
	if aF != 0 {
		goto b
	}
	if u&3 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	bt = aG & 31
	if bt == 27 {
		goto b
	}
	if aG&2048 != 0 {
		goto b
	}
	bu = aG
	bv = base.B2i32(bt != 5)
	goto aU
aV:
	if bv != 0 {
		goto f
	}
	if bu&49152 == 0 {
		goto f
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5257(m, u)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		by = 0
		goto n
	}
	goto f
aY:
	bA = u
	goto m
aZ:
	m.StepsLeft = b - 1
	Fn2415(m, u)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dO = m.G1
	if dO == bx {
		by = bx
		goto n
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	d2 = Fn2338(m, P, 17228748)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		e = c
		f = P
		g = D
		h = n
		i = r
		j = o
		k = 3
		goto a
	}
	s = d2
	goto M
N:
	I = D
	goto O
P:
	if I != 0 {
		cl = c
		a5 = s
		a6 = I
		a7 = n
		a8 = r
		a9 = o
		goto ak
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if d6&1 == 0 {
		ba = c
		ao = s
		ap = I
		aq = n
		ar = r
		as = o
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+16)))
	bC = base.B2i32(bB&1 == 0)
	if bB&1 == 0 {
		ba = c
		ao = s
		ap = bC
		aq = n
		ar = r
		as = o
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aH = bC
	Q = d8
	goto Q
R:
	if Q != 0 {
		V = s
		J = aH
		l = Q
		goto i
	}
	bD = 0
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = base.B2i32(R == 2)
	if R == 2 {
		V = R
		J = bE
		l = bD
		goto i
	}
	S = R
	aI = bE
	aJ = bD
	goto S
T:
	bF = 0
	eb = m.G1
	if eb == 2 {
		goto a2
	}
	T = S
	bH = bF
a3:
	ei = m.G1
	if ei != 0 {
		goto a4
	}
	U = 0
a5:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto a6
	}
	bI = bF
a7:
	if base.B2i32(ej == 0)|base.B2i32(bI == 0) != 0 {
		goto a8
	}
	aK = T
a9:
	et = m.G1
	if et == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eF = m.G1
	if eF == 1 {
		e = c
		f = S
		g = aI
		h = n
		i = aJ
		j = o
		k = 4
		goto a
	}
	bM = bL
	goto U
bb:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = T
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = U
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 8
	bL = 0
	goto o
a2:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bG)))
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	T = eg
	bH = eh
	goto a3
a4:
	U = bH
	goto a5
a6:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bI = eq
	goto a7
a8:
	m.StepsLeft = b - 1
	er = Fn1944(m, T)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto bb
	}
	aK = er
	goto a9
ba:
	if aK < 0 {
		aL = U
		goto p
	}
	bJ = aK & 16777215
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	if eu <= bJ {
		aL = U
		goto p
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bJ*12)+uint32(_consts[1])))
	aL = ev
p:
	bL = aL
	goto o
V:
	aM = 0
	eH = m.G1
	if eH == 2 {
		goto bc
	}
	v = c
bd:
	eO = m.G1
	if eO == 2 {
		goto be
	}
	aN = aM
bf:
	eV = m.G1
	if eV != 0 {
		goto bg
	}
	aO = base.B2i32(v == 0)
bh:
	eW = m.G1
	if eW == 0 {
		goto bi
	}
	bO = aO
	bP = aM
bj:
	eX = m.G1
	if eX == 0 {
		goto bk
	}
bl:
	eY = m.G1
	bQ = 0
	if base.B2i32(eY == bQ)|base.B2i32(aN == bQ) != 0 {
		goto bm
	}
g:
	e0 = m.G1
	if e0 == 0 {
		goto bn
	}
c:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aN == 1) != 0 {
		goto bo
	}
bp:
	e3 = m.G1
	if e3 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fe = m.G1
	if fe == 1 {
		e = c
		f = V
		g = J
		h = n
		i = l
		j = o
		k = 5
		goto a
	}
	W = bU
	goto W
bc:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	v = eN
	goto bd
r:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bS
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bT
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = v
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + bT
	bU = 0
	goto q
be:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aN = eU
	goto bf
bg:
	aO = aM
	goto bh
bi:
	if aO != 0 {
		goto c
	}
	if v&3 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	bN = aP & 31
	if bN == 27 {
		goto c
	}
	if aP&2048 != 0 {
		goto c
	}
	bO = aP
	bP = base.B2i32(bN != 5)
	goto bj
bk:
	if bP != 0 {
		goto g
	}
	if bO&49152 == 0 {
		goto g
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5257(m, v)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		bS = 0
		goto r
	}
	goto g
bn:
	bU = v
	goto q
bo:
	m.StepsLeft = b - 1
	Fn2415(m, v)
	a = m.M
	b = m.StepsLeft
	bR = 1
	e2 = m.G1
	if e2 == bR {
		bS = bR
		goto r
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	fg = Fn2338(m, W, 17228748)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		e = c
		f = W
		g = J
		h = n
		i = l
		j = o
		k = 6
		goto a
	}
	X = fg
	goto Y
Z:
	Y = J
	goto aa
ab:
	bV = fi
	goto ac
ad:
	t = X
	Z = Y
	aa = n
	ab = o
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = m.G1
	if fk == 0 {
		goto bs
	}
	ad = Z
	ae = aa
	af = ab
bt:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 7) != 0 {
		goto bu
	}
	p = ad
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	ag = t
	z = ae
	A = af
bx:
	fv = m.G1
	if fv|ag != 0 {
		goto by
	}
	cb = 1
	aj = p<<(uint(cb)%32) | cb
bz:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(d == 9) != 0 {
		goto bA
	}
	aW = aj
bB:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 10) != 0 {
		goto bC
	}
	ak = aW
bD:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 11) != 0 {
		goto bE
	}
	al = ak
bF:
	gO = m.G1
	if al != 0 {
		goto bG
	}
	ck = 1
bH:
	if ck == 0 {
		t = al
		Z = p
		aa = z
		ab = A
		goto br
	}
	a1 = al
	a2 = p
	a3 = z
	a4 = A
	goto ae
bs:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if fl&1 == 0 {
		bb = c
		bc = t
		bd = Z
		be = aa
		bf = l
		bg = ab
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+16)))
	if fn&1 == 0 {
		bb = c
		bc = t
		bd = Z
		be = aa
		bf = l
		bg = ab
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 2 {
		av = c
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bX <= bW {
		av = c
		goto e
	}
	bY = ac + 12
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if fo&32 != 0 {
		goto bI
	}
	aQ = bY
bJ:
	ad = aQ + bW
	ae = bX + aQ
	af = G + 12
	goto bt
bI:
	fp = *(*int32)(unsafe.Add(a, uint32(bY)))
	aQ = fp
	goto bJ
bu:
	m.StepsLeft = b - 1
	fr = Fn1984(m, ad, ae, af, l)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		e = c
		f = t
		g = ad
		h = ae
		i = l
		j = af
		k = 7
		goto a
	}
	p = fr
	goto bv
bw:
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b0 = bZ + fu
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b0
	ag = base.B2i32(1073741823 < uint32(p))
	z = b0
	A = bZ
	goto bx
by:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 8) != 0 {
		goto bK
	}
	ca = ag
bL:
	aj = ca
	goto bz
bK:
	aR = 0
	fx = m.G1
	if fx == 2 {
		goto bM
	}
	ah = p
	b1 = aR
	b2 = aR
bN:
	fF = m.G1
	if fF == 2 {
		goto bO
	}
	aT = aR
bP:
	fM = m.G1
	if fM == 0 {
		goto bQ
	}
	ai = b1
	aU = b2
bR:
	fP = m.G1
	b3 = 0
	if base.B2i32(fP == b3)|base.B2i32(aT == b3) != 0 {
		goto bS
	}
	q = ai
bT:
	fS = m.G1
	if fS == 0 {
		goto bU
	}
bV:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(aT == 1) != 0 {
		goto bW
	}
bX:
	fW = m.G1
	if fW == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f7 = m.G1
	if f7 == 1 {
		e = c
		f = ag
		g = p
		h = z
		i = l
		j = A
		k = 8
		goto a
	}
	ca = b9
	goto bL
bM:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 12
	fB = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(aS)))
	fD = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ah = fC
	b1 = fE
	b2 = fD
	goto bN
t:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = b8
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ah
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	b9 = 0
	goto s
bO:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	aT = fL
	goto bP
bQ:
	fN = *(*int32)(unsafe.Add(a, _consts[8]))
	fO = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = fO
	aU = fN
	goto bR
bS:
	m.StepsLeft = b - 1
	fQ = Fn2662(m, ai, aU, 10, 20)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		b7 = ai
		b8 = 0
		goto t
	}
	q = fQ
	goto bT
bU:
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = fT&-253953 | 57344
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn6011(m, q)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fV = m.G1
	if fV == b4 {
		b7 = q
		b8 = b4
		goto t
	}
	goto bX
bY:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b5&16384 != 0 {
		goto bZ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = ah
	b6 = 1
b0:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = b6
	b9 = q
	goto s
bZ:
	*(*int32)(unsafe.Add(a, uint32(q))) = b5&-229377 | 32768
	b6 = ah
	goto b0
bA:
	m.StepsLeft = b - 1
	f9 = Fn6302(m, aj)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		e = c
		f = aj
		g = p
		h = z
		i = l
		j = A
		k = 9
		goto a
	}
	aW = f9
	goto bB
bC:
	aX = 0
	gc = m.G1
	if gc == 2 {
		goto b1
	}
	w = c
b2:
	gj = m.G1
	if gj == 2 {
		goto b3
	}
	aY = aX
b4:
	gr = m.G1
	if gr != 0 {
		goto b5
	}
	aZ = base.B2i32(w == 0)
b6:
	gs = m.G1
	if gs == 0 {
		goto b7
	}
	cd = aZ
	ce = aX
b8:
	gt = m.G1
	if gt == 0 {
		goto b9
	}
ca:
	gu = m.G1
	cf = 0
	if base.B2i32(gu == cf)|base.B2i32(aY == cf) != 0 {
		goto cb
	}
h:
	gw = m.G1
	if gw == 0 {
		goto cc
	}
d:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aY == 1) != 0 {
		goto cd
	}
ce:
	gz = m.G1
	if gz == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gK = m.G1
	if gK == 1 {
		e = c
		f = aW
		g = p
		h = z
		i = l
		j = A
		k = 10
		goto a
	}
	ak = cj
	goto bD
b1:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	w = gi
	goto b2
v:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = ch
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + ci
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = w
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + ci
	cj = 0
	goto u
b3:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	aY = gq
	goto b4
b5:
	aZ = aX
	goto b6
b7:
	if aZ != 0 {
		goto d
	}
	if w&3 != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	cc = a0 & 31
	if cc == 27 {
		goto d
	}
	if a0&2048 != 0 {
		goto d
	}
	cd = a0
	ce = base.B2i32(cc != 5)
	goto b8
b9:
	if ce != 0 {
		goto h
	}
	if cd&49152 == 0 {
		goto h
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5257(m, w)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		ch = 0
		goto v
	}
	goto h
cc:
	cj = w
	goto u
cd:
	m.StepsLeft = b - 1
	Fn2415(m, w)
	a = m.M
	b = m.StepsLeft
	cg = 1
	gy = m.G1
	if gy == cg {
		ch = cg
		goto v
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	gM = Fn2338(m, ak, 17228748)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		e = c
		f = ak
		g = p
		h = z
		i = l
		j = A
		k = 11
		goto a
	}
	al = gM
	goto bF
bG:
	ck = gO
	goto bH
af:
	gQ = *(*int32)(unsafe.Add(a, _consts[9]))
	am = gQ
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2311(m, am, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		e = am
		f = a1
		g = a2
		h = a3
		i = l
		j = a4
		k = 12
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	gV = *(*int32)(unsafe.Add(a, _consts[9]))
	an = gV
	goto am
an:
	m.StepsLeft = b - 1
	Fn2311(m, an, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		e = an
		f = a5
		g = a6
		h = a7
		i = a8
		j = a9
		k = 13
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	g0 = *(*int32)(unsafe.Add(a, _consts[9]))
	at = g0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2311(m, at, 16840295, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		e = at
		f = ao
		g = ap
		h = aq
		i = ar
		j = as
		k = 14
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	g5 = *(*int32)(unsafe.Add(a, _consts[9]))
	au = g5
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2311(m, au, 16840295, 0)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		e = au
		f = bc
		g = bd
		h = be
		i = bf
		j = bg
		k = 15
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.G0 = G + 16
	m.StepsLeft = b
	return av
}
func Fn1194(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK, bL, bM, b, aw, A int32
	var r, V, i, bN, bO, bP, bQ, bR, bS, bT, g, bU, B, bV, ax, C int32
	var j, bW, ay, D, e, bX, W, X, k, az, E, bY, bZ, F, G, b0 int32
	var aA, b1, b2, Y, b3, aB, Z, aC, aD, b4, H, aE, aF, aG, aH, l int32
	var aI, d, I, b5, aJ, aK, b6, J, K, aL, aM, L, s, aN, aO, aP int32
	var aQ, aR, N, aS, O, b7, P, aT, b8, b9, aU, aV, ca, aa, aW, aX int32
	var aY, aZ, ab, a0, a1, cb, a2, a3, a4, Q, ac, ad, cc, a5, cd, ce int32
	var cf, a6, a7, a8, ae, a9, cg, ch, ci, ba, bb, cj, ck, bc, cl, R int32
	var S, T, af, U, cm, cn, bd, co, ag, cp, be, bf, ah, ai, aj, ak int32
	var al, cq, bg, cr, cs, ct, cu, cv, cw, cx, bh, cy, cz, cA, cB, cC int32
	var cD, cE, bi, cF, cG, n, am, cH, bj, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, bk, cQ, cR, cS, cT, cU, cV, cW, an, ao, ap, aq, ar, as, at int32
	var cX, bl, cY, cZ, c0, c1, c2, c3, c4, bm, c5, c6, c7, c8, c9, da int32
	var db, bn, dc, dd, o, au, de, bo, df, dg, dh, di, dj, dk, dl, dm int32
	var bp, dn, do, dp, dq, dr, ds, dt, bq, br, bs, bt, bu, bv, bw, du int32
	var bx, dv, dw, dx, dy, dz, dA, dB, by, dC, dD, dE, dF, dG, dH, dI int32
	var bz, dJ, dK, p, av, dL, bA, dM, dN, dO, dP, dQ, dR, dS, dT, bB int32
	var dU, dV, dW, dX, dY, dZ, d0, t, u, v, w, x, y, z, d1, d2 int32
	var d3, d4, d5, d6, q, d7, d8, d9 int32
	_, _, _, _, _ = b5, b6, cI, df, dM
	f = 0
	bC = m.G1
	if bC == 2 {
		goto d
	}
	b = l0
	aw = f
	A = f
	r = f
	V = f
	i = f
e:
	bN = m.G1
	if bN == 2 {
		goto f
	}
	g = f
g:
	bU = m.G1
	if bU != 0 {
		goto h
	}
	B = base.B2i32(b == 0)
i:
	bV = m.G1
	if bV == 0 {
		goto j
	}
	C = B
	j = V
k:
	bW = m.G1
	if bW == 0 {
		goto l
	}
	D = C
	e = A
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	k = D
	az = f
	E = r
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	F = E
	G = i
q:
	b0 = m.G1
	aA = 0
	if base.B2i32(b0 == aA)|base.B2i32(g == aA) != 0 {
		goto r
	}
	Y = k
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	Z = Y
	aC = F
	aD = G
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	R = Z
	S = e
	T = aC
	af = j
	U = aD
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	ag = R
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	ah = ag
	ai = S
	aj = T
	ak = af
	al = U
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	an = b
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = g
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(at == 3) != 0 {
		goto F
	}
G:
	dt = m.G1
	if dt == 0 {
		goto H
	}
	bq = an
	br = ao
	bs = ap
	bt = aq
	bu = ar
	bv = as
	bw = at
I:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(bw == 4) != 0 {
		goto J
	}
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = bH
	aw = bM
	A = bI
	r = bJ
	V = bK
	i = bL
	goto e
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = z
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = y
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	m.StepsLeft = c
	return 0
f:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	g = bT
	goto g
h:
	B = aw
	goto i
j:
	if B != 0 {
		bq = b
		br = B
		bs = A
		bt = r
		bu = V
		bv = i
		bw = g
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = base.B2i32(ax == 0)
	j = ax
	goto k
l:
	if C != 0 {
		an = b
		ao = C
		ap = A
		aq = r
		ar = j
		as = i
		at = g
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = base.B2i32(ay == 0)
	e = ay
	goto m
n:
	if D != 0 {
		ah = D
		ai = e
		aj = r
		ak = j
		al = i
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	if X != W {
		k = X
		az = W
		E = base.B2i32(e != 1)
		goto o
	}
	m.StepsLeft = c
	return 1
p:
	if E != 0 {
		Z = k
		aC = E
		aD = i
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = bZ
	G = az - k
	goto q
r:
	m.StepsLeft = c - 1
	b1 = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, F, k, G)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		t = b
		u = k
		v = e
		w = F
		x = j
		y = G
		z = 0
		goto a
	}
	Y = b1
	goto s
t:
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16810799
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		m.StepsLeft = c
		return 0
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	m.StepsLeft = c
	return 1
v:
	H = 2
	aE = base.B2i32(e != H)
	if e != H {
		goto M
	}
	aF = H
N:
	if e != H {
		goto O
	}
	aG = 3
P:
	aH = base.B2i32(e == 2)
	l = Z
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	d = aI & 255
	if 0 <= aI {
		aL = d
		aM = 1
		goto b
	}
	if d&224 != 192 {
		goto R
	}
	L = d & 31
	s = 2
c:
	aN = 1
	aO = s - aN
	aP = 3
	aQ = aO & aP
	if uint32(aP) <= uint32(s-2) {
		goto S
	}
	aX = L
	aY = aN
T:
	aZ = aX
	ab = aY + l
	a0 = aQ
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = aZ << 6
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a2 = a1 | cb&63
	a3 = 1
	a4 = a0 - a3
	if a4 != 0 {
		aZ = a2
		ab = ab + a3
		a0 = a4
		goto U
	}
	Q = a2
	ac = a1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + s
	if 65535 < uint32(ac) {
		goto W
	}
	ad = Q
X:
	a6 = aE
	a7 = ad
	a8 = int32(uint32(ad) >> 8)
	ae = 2
	a9 = aH
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(a9+cg))) = uint8(a8)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(ch+a6))) = uint8(a7)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = ae + ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb != cj {
		l = bb
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = cl
	S = bc
	T = ba - bc
	af = ae
	U = ck
	goto w
M:
	aF = 3
	goto N
O:
	aG = 2
	goto P
W:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = Q - 65536
	cd = int32(uint32(a5)>>18) - 40
	*(*uint8)(unsafe.Add(a, uint32(aH+cc))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cf = int32(uint32(a5) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(aE+ce))) = uint8(cf)
	a6 = aF
	a7 = Q
	a8 = int32(uint32(ac)>>8) - 36
	ae = 4
	a9 = aG
	goto Y
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + aM
	ad = aL
	goto X
R:
	I = d & 248
	b5 = base.B2i32(I == 240)
	if I == 240 {
		goto Z
	}
	aJ = 0
aa:
	if I == 240 {
		goto ab
	}
	aK = 0
ac:
	b6 = base.B2i32(d&240 == 224)
	if d&240 == 224 {
		goto ad
	}
	J = aK
ae:
	if d&240 == 224 {
		goto af
	}
	K = aJ
ag:
	if d&240 == 224 {
		L = J
		s = K
		goto c
	}
	if I != 240 {
		aL = J
		aM = K
		goto b
	}
	L = J
	s = K
	goto c
Z:
	aJ = 4
	goto aa
ab:
	aK = d & 7
	goto ac
ad:
	J = d & 15
	goto ae
af:
	K = 3
	goto ag
S:
	aR = L
	N = 0
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = 12
	O = l + N
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	P = 63
	aT = 6
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	aU = (aR<<(uint(aS)%32)|b7&P<<(uint(aT)%32)|b8&P)<<(uint(aS)%32) | b9&P<<(uint(aT)%32)
	aV = 4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O+aV))))
	aa = aU | ca&P
	aW = N + aV
	if aO&-4 != aW {
		aR = aa
		N = aW
		goto ah
	}
	if aQ == 0 {
		Q = aa
		ac = aU
		goto V
	}
	aX = aa
	aY = N + 5
	goto T
x:
	m.StepsLeft = c - 1
	cn = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, R, S, T)
	a = m.M
	c = m.StepsLeft
	bd = 1
	co = m.G1
	if co == bd {
		t = b
		u = R
		v = S
		w = T
		x = af
		y = U
		z = bd
		goto a
	}
	ag = cn
	goto y
z:
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16810799
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		m.StepsLeft = c
		return 0
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	m.StepsLeft = c
	return 1
B:
	bg = 0
	cr = m.G1
	if cr == 2 {
		goto ai
	}
	bh = bg
aj:
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	bi = bg
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	am = bh
an:
	cH = m.G1
	bj = 0
	if base.B2i32(cH == bj)|base.B2i32(bi == bj) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
ar:
	cV = m.G1
	if cV == 1 {
		t = b
		u = ah
		v = ai
		w = aj
		x = ak
		y = al
		z = 2
		goto a
	}
	goto C
ai:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	bh = cx
	goto aj
as:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + bk
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = am
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bk
	goto ar
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bi = cE
	goto al
am:
	cG = m.G0
	n = cG - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 38
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16835832
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16875569
	*(*int32)(unsafe.Add(a, uint32(n))) = 16839662
	am = n
	goto an
ao:
	m.StepsLeft = c - 1
	cI = Fn7259(m, 18572104, 16955816, am)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bl = 0
	cY = m.G1
	if cY == 2 {
		goto at
	}
	bm = bl
au:
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	bn = bl
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	au = bm
ay:
	de = m.G1
	bo = 0
	if base.B2i32(de == bo)|base.B2i32(bn == bo) != 0 {
		goto az
	}
aA:
	dh = m.G1
	if dh == 0 {
		goto aB
	}
aC:
	ds = m.G1
	if ds == 1 {
		t = an
		u = ao
		v = ap
		w = aq
		x = ar
		y = as
		z = 3
		goto a
	}
	goto G
at:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bm = c4
	goto au
aD:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bp
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bp
	goto aC
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bn = db
	goto aw
ax:
	dd = m.G0
	o = dd - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 37
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16835832
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16875569
	*(*int32)(unsafe.Add(a, uint32(o))) = 16814375
	au = o
	goto ay
az:
	m.StepsLeft = c - 1
	df = Fn7259(m, 18572104, 16955816, au)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bx = 0
	dv = m.G1
	if dv == 2 {
		goto aE
	}
	by = bx
aF:
	dC = m.G1
	if dC == 2 {
		goto aG
	}
	bz = bx
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	av = by
aJ:
	dL = m.G1
	bA = 0
	if base.B2i32(dL == bA)|base.B2i32(bz == bA) != 0 {
		goto aK
	}
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
aN:
	dZ = m.G1
	if dZ == 1 {
		t = bq
		u = br
		v = bs
		w = bt
		x = bu
		y = bv
		z = 4
		goto a
	}
	goto K
aE:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	by = dB
	goto aF
aO:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bB
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = av
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bB
	goto aN
aG:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bz = dI
	goto aH
aI:
	dK = m.G0
	p = dK - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16835832
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16875569
	*(*int32)(unsafe.Add(a, uint32(p))) = 16812370
	av = p
	goto aJ
aK:
	m.StepsLeft = c - 1
	dM = Fn7259(m, 18572104, 16955816, av)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, g, r, n int32
	var F, G, H, bb, bc, bd, be, bf, bg, bh, I, bi, f, y, bj, bk int32
	var bl, o, bm, z, s, bn, bo, k, A, c, J, bp, K, L, bq, N int32
	var br, t, O, bs, u, B, bt, P, bu, bv, Q, bw, C, bx, by, bz int32
	var bA, R, D, bB, S, bC, p, T, bD, U, d, V, W, X, v, Y int32
	var Z, aa, ab, ac, ad, h, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, bE, aw, ax, ay, az, w, aA, aB int32
	var aC, aD, aE, aF, i, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, bF, E, aX, aY, x, bG, bH, bI, bJ, aZ int32
	var e, bK, bL, bM, bN, bO, bP, bQ, l, bR, bS, bT int32
	q = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	g = l0
	r = l1
	n = l2
	F = q
	G = q
	H = q
g:
	bb = m.G1
	if bb == 2 {
		goto h
	}
	I = q
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	f = F
	y = G
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	k = r
	A = f
	c = y
	J = H
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	u = A
	B = J
o:
	bt = m.G1
	P = 0
	if base.B2i32(bt == P)|base.B2i32(I == P) != 0 {
		goto p
	}
	Q = B
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	R = u
s:
	D = R
b:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	aZ = D
u:
	e = aZ
a:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	g = a5
	r = a6
	n = a7
	F = a9
	G = a8
	H = ba
	goto g
w:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	I = bh
	goto i
j:
	f = -2
	y = base.B2i32(g == 0)
	goto k
l:
	if y != 0 {
		e = f
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bk == 0 {
		e = f
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bl == 0 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if o == 0 {
		e = f
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm != g {
		e = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch z - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = f
		goto a
	default:
	}
	if z == 666 {
		goto c
	}
	if z != 42 {
		e = f
		goto a
	}
c:
	if 4 < uint32(n) {
		e = f
		goto a
	}
	if r == -1 {
		goto x
	}
	s = r
y:
	bn = base.B2i32(9 < uint32(s))
	if 9 < uint32(s) {
		e = f
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)+136))
	k = s
	A = base.B2i32(bo != n)
	c = o
	J = bn
	goto m
x:
	s = 6
	goto y
n:
	if A == 0 {
		goto z
	}
A:
	t = -2
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = base.B2i32(O == t)
	if O == t {
		D = t
		goto b
	}
	u = t
	B = bs
	goto o
z:
	K = 12
	L = *(*int32)(unsafe.Add(a, uint32(k*K)+uint32(_consts[10])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+132))
	N = *(*int32)(unsafe.Add(a, uint32(bq*K)+uint32(_consts[10])))
	br = base.B2i32(L == N)
	if L == N {
		D = br
		goto b
	}
	goto A
p:
	m.StepsLeft = b - 1
	bu = Fn1202(m, g, 5)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto w
	}
	Q = bu
	goto q
r:
	if Q == -2 {
		e = u
		goto a
	}
	C = -5
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bx != 0 {
		e = C
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if by-bz != 0-bA {
		e = C
		goto a
	}
	R = C
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if S != k {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = n
	aZ = 0
	goto u
B:
	if S != 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	switch bC {
	case 0:
		goto d
	case 1:
		goto D
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	E = bF<<1 - 2
	aX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(E+aX))) = uint16(aY)
	if E == aY {
		goto e
	}
	base.MemoryFill(m, aX, int32(0), E)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = k
	x = k * 12
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[12]))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bG
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[13]))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bH
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+uint32(_consts[15]))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bJ
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(c)+76))
	T = 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	U = bD + p<<(uint(T)%32)
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = p & 3
	if V != 0 {
		goto E
	}
	ac = U
	ad = p
F:
	if 3 <= uint32(p-T) {
		goto G
	}
H:
	av = 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aw = bE + d<<(uint(av)%32)
	ax = d & 3
	if ax == 0 {
		goto I
	}
	ay = ax
	az = aw
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = az - 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aB = aA - d
	if uint32(aB) <= uint32(aA) {
		goto K
	}
	aC = 0
L:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(aC)
	aD = ay - 1
	if aD != 0 {
		ay = aD
		az = w
		goto J
	}
	aE = w
	aF = d & -4
M:
	if 3 <= uint32(d-av) {
		goto N
	}
O:
	goto e
E:
	W = V
	X = U
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = X - 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	Z = Y - d
	if uint32(Z) <= uint32(Y) {
		goto Q
	}
	aa = 0
R:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aa)
	ab = W - 1
	if ab != 0 {
		W = ab
		X = v
		goto P
	}
	ac = v
	ad = p & -4
	goto F
Q:
	aa = Z
	goto R
G:
	h = ac - 8
	ae = ad
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ag = af - d
	if uint32(ag) <= uint32(af) {
		goto T
	}
	ah = 0
U:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ah)
	ai = h + 6
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	ak = aj - d
	if uint32(ak) <= uint32(aj) {
		goto V
	}
	al = 0
W:
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(al)
	am = h + 4
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	ao = an - d
	if uint32(ao) <= uint32(an) {
		goto X
	}
	ap = 0
Y:
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(ap)
	aq = h + 2
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	as = ar - d
	if uint32(as) <= uint32(ar) {
		goto Z
	}
	at = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(at)
	au = ae - 4
	if au != 0 {
		h = h - 8
		ae = au
		goto S
	}
	goto H
T:
	ah = ag
	goto U
V:
	al = ak
	goto W
X:
	ap = ao
	goto Y
Z:
	at = as
	goto aa
I:
	aE = aw
	aF = d
	goto M
K:
	aC = aB
	goto L
N:
	i = aE - 8
	aG = aF
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aI = aH - d
	if uint32(aI) <= uint32(aH) {
		goto ac
	}
	aJ = 0
ad:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aJ)
	aK = i + 6
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aM = aL - d
	if uint32(aM) <= uint32(aL) {
		goto ae
	}
	aN = 0
af:
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aN)
	aO = i + 4
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	aQ = aP - d
	if uint32(aQ) <= uint32(aP) {
		goto ag
	}
	aR = 0
ah:
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(aR)
	aS = i + 2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	aU = aT - d
	if uint32(aU) <= uint32(aT) {
		goto ai
	}
	aV = 0
aj:
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(aV)
	aW = aG - 4
	if aW != 0 {
		i = i - 8
		aG = aW
		goto ab
	}
	goto O
ac:
	aJ = aI
	goto ad
ae:
	aN = aM
	goto af
ag:
	aR = aQ
	goto ah
ai:
	aV = aU
	goto aj
v:
	m.StepsLeft = b
	return e
}
func Fn1261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, eZ, e0, e1, e2, e3, C, e4, e5, e6, e7, e8, e9, fa, aK, aL int32
	var c2, aa, ab, L, c3, fb, fc, fd, fe, ff, fg, fh, i, fi, c4, bF int32
	var ac, ad, fj, c5, fk, fl, c, fm, fn, aM, fo, aN, fp, bG, fq, fr int32
	var fs, ft, fu, c6, fv, fw, aO, c7, fx, fy, fz, fA, fB, fC, fD, c8 int32
	var fE, c9, D, da, fF, fG, fH, db, fI, fJ, bH, fK, dc, fL, fM, fN int32
	var fO, fP, fQ, fR, dd, fS, fT, fU, de, df, fV, dg, fW, bI, dh, fX int32
	var fY, di, dj, fZ, r, aP, N, h, f0, dk, dl, f1, f2, dm, f3, dn int32
	var f, f4, bJ, O, f5, f6, d, f7, do, dp, f8, f9, ga, bK, bL, dq int32
	var dr, ds, dt, du, aQ, bM, bN, dv, dw, bO, bP, dx, dy, dz, dA, dB int32
	var dC, dD, bQ, aR, aS, dE, dF, dG, ae, dH, aT, gb, af, bR, dI, aU int32
	var aV, bS, dJ, dK, dL, ag, aW, ah, P, gc, dM, gd, dN, ge, aX, bT int32
	var gf, bU, bV, E, bW, gg, aY, aZ, ai, gh, gi, dO, aj, bX, gj, bY int32
	var gk, gl, gm, gn, gp, a0, gq, gr, gs, gt, u, ak, dP, dQ, gu, gv int32
	var gw, gx, gy, gz, gA, a1, gB, bZ, gC, a2, F, gD, dR, gE, gF, b0 int32
	var gG, Q, gH, dS, b1, gI, dT, al, R, a3, gJ, dU, gK, gL, b2, gM int32
	var gN, a4, gO, dV, gP, gQ, a5, S, dW, a6, gR, dX, b3, gS, gT, gU int32
	var dY, gV, b4, b5, b6, b7, b8, gW, gX, gY, gZ, g0, g1, a7, g2, g3 int32
	var g4, g5, g6, b9, a8, dZ, ca, am, an, g7, ao, g8, g9, ha, hb, hc int32
	var ap, hd, he, hf, hg, hh, aq, d0, d1, d2, d3, hi, hj, hk, hl, hm int32
	var hn, ho, a9, hp, d4, hq, hr, hs, ar, as, ba, bb, ht, d5, hu, d6 int32
	var hv, hw, cb, hx, at, hy, hz, d7, hA, au, hB, bc, cc, hC, d8, hD int32
	var hE, cd, hF, hG, ce, cf, cg, ch, hH, hI, hJ, hK, hL, hM, av, hN int32
	var hO, hP, ci, hQ, T, hR, hS, hT, hU, d9, hV, bd, be, v, U, ea int32
	var hW, bf, hX, cj, bg, hY, hZ, h0, ck, h1, cl, cm, h2, eb, cn, h3 int32
	var ec, ed, aw, co, ee, V, h4, cp, ef, g, h5, cq, W, h6, h7, e int32
	var h8, eg, eh, h9, ia, ib, cr, cs, ei, ej, ek, el, em, bh, ct, cu int32
	var en, eo, cv, cw, ep, eq, er, es, et, eu, ev, cx, bi, bj, ew, ex int32
	var ey, ax, ez, bk, ic, ay, cy, eA, bl, bm, cz, eB, eC, eD, az, bn int32
	var aA, X, id, eE, ie, eF, ig, bo, cA, ih, cB, cC, G, bp, bq, Y int32
	var br, ii, eG, cD, eH, ij, H, bs, I, s, w, ik, eI, il, aB, im int32
	var in, io, ip, iq, aC, ir, is, it, iu, iv, aD, eJ, eK, eL, eM, iw int32
	var ix, iy, iz, iA, iB, iC, bt, iD, eN, iE, iF, iG, aE, aF, bu, bv int32
	var iH, eO, iI, eP, iJ, iK, cE, iL, aG, iM, iN, eQ, iO, aH, iP, bw int32
	var cF, iQ, eR, iR, iS, cG, iT, iU, cH, cI, cJ, cK, iV, iW, iX, iY int32
	var iZ, i0, aI, i1, i2, i3, cL, i4, Z, i5, i6, i7, i8, eS, i9, bx int32
	var by, aJ, ja, jb, jc, cM, jd, bz, cN, cO, cP, cQ, je, jf, bA, jg int32
	var jh, ji, bB, cR, bC, cS, bD, cT, jj, jk, jl, eT, x, y, z, t int32
	var A, B, jm, eU, cU, cV, cW, cX, cY, jn, jo, bE, jp, jq, jr, eV int32
	var cZ, eW, c0, eX, eY, js, jt, c1, ju, jv, jw, j, k, l, n, o int32
	var p, q, jx, jy, jz, jA, jB, jC, J, jD, jE, jF int32
	K = 0
	eZ = m.G1
	if eZ == 2 {
		goto x
	}
	aK = l0
	aL = l1
	c2 = K
	aa = K
	ab = K
	L = K
	c3 = K
y:
	fb = m.G1
	if fb == 2 {
		goto z
	}
	i = K
A:
	fi = m.G1
	if fi == 0 {
		goto B
	}
	ac = c2
	ad = c3
C:
	fj = m.G1
	c5 = 0
	if base.B2i32(fj == c5)|base.B2i32(i == c5) != 0 {
		goto D
	}
	c = aL
E:
	fm = m.G1
	if fm == 0 {
		goto F
	}
	aM = aK
G:
	fo = m.G1
	if fo == 0 {
		goto H
	}
	aN = aM
I:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	dg = aN
K:
	fW = m.G1
	if fW == 0 {
		goto L
	}
	r = dg
	aP = ac
	N = aa
	h = ab
M:
	f0 = m.G1
	if f0 == 0 {
		goto N
	}
	aY = aP
	aZ = N
	ai = L
O:
	gh = m.G1
	if gh == 0 {
		goto P
	}
	aj = aY
	bX = aZ
Q:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(i == 2) != 0 {
		goto R
	}
S:
	g6 = m.G1
	if g6 == 0 {
		goto T
	}
	ca = aj
	am = bX
	an = ai
U:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(i == 3) != 0 {
		goto V
	}
	T = ca
W:
	hR = m.G1
	if hR == 0 {
		goto X
	}
Y:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	d9 = r
aa:
	hV = m.G1
	if hV == 0 {
		goto ab
	}
	be = d9
	v = T
	U = am
	ea = an
ac:
	hW = m.G1
	if hW != 0 {
		goto ad
	}
	bf = base.B2i32(v == 2)
ae:
	hX = m.G1
	if hX == 0 {
		goto af
	}
	bg = bf
ag:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(i == 5) != 0 {
		goto ah
	}
	ck = v
ai:
	h1 = m.G1
	if h1 == 0 {
		eb = ck
		cn = bg
		goto aj
	}
	cl = ck
	cm = bg
m:
	h2 = m.G1
	if h2 == 0 {
		goto ak
	}
al:
	eb = cl
	cn = cm
aj:
	h3 = m.G1
	if h3 == 0 {
		goto am
	}
	ed = eb
an:
	aw = be
	co = ed
	ee = U
	V = cn
ao:
	h4 = m.G1
	if h4 == 0 {
		goto ap
	}
	bq = aw
	Y = co
	br = ee
aq:
	ii = m.G1
	if ii == 0 {
		goto ar
	}
	H = bq
	bs = Y
	I = br
	s = h
	w = V
as:
	ik = m.G1
	if w != 0 {
		goto at
	}
	eI = 1
au:
	if eI != 0 {
		goto av
	}
	by = H
	aJ = bs
aw:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(i == 8) != 0 {
		goto ax
	}
	cM = by
ay:
	jd = m.G1
	if jd == 0 {
		x = cM
		y = c
		z = aJ
		t = I
		A = s
		B = w
		goto b
	}
	bz = cM
	cN = aJ
	cO = I
	cP = s
	cQ = w
az:
	je = m.G1
	if je == 0 {
		goto aA
	}
	bA = c
aB:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(i == 9) != 0 {
		goto aC
	}
aD:
	ji = m.G1
	if ji == 0 {
		goto aE
	}
	bB = bz
	cR = bA
	bC = cN
	cS = cO
	bD = cP
	cT = cQ
aF:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(i == 10) != 0 {
		goto aG
	}
	eT = bB
aH:
	x = eT
	y = cR
	z = bC
	t = cS
	A = bD
	B = cT
b:
	jm = m.G1
	if jm == 0 {
		goto aI
	}
	eU = x
	cU = y
	cV = z
	cW = t
	cX = A
	cY = B
aJ:
	jn = m.G1
	if jn == 0 {
		goto aK
	}
	bE = eU
aL:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(i == 11) != 0 {
		goto aM
	}
aN:
	jr = m.G1
	if jr == 0 {
		goto aO
	}
	eV = bE
	cZ = cU
	eW = cV
	c0 = cW
	eX = cX
	eY = cY
aP:
	js = m.G1
	if js == 0 {
		goto aQ
	}
	c1 = eV
aR:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(i == 12) != 0 {
		goto aS
	}
aT:
	jw = m.G1
	if jw == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 28
	e3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(C)))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fa = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aK = e4
	aL = fa
	c2 = e5
	aa = e6
	ab = e7
	L = e8
	c3 = e9
	goto y
a:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = q
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ad
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 28
	m.StepsLeft = b
	return 0
z:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	i = fh
	goto A
B:
	c4 = m.G0
	bF = c4 - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = aL
	ac = c4
	ad = bF
	goto C
D:
	m.StepsLeft = b - 1
	fk = Fn2338(m, aK, 17835928)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		j = aK
		k = aL
		l = ac
		n = aa
		o = ab
		p = L
		q = 0
		goto a
	}
	c = fk
	goto E
F:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = base.B2i32(fn&1 == 0)
	goto G
H:
	if aM != 0 {
		eU = aM
		cU = c
		cV = ac
		cW = aa
		cX = ab
		cY = L
		goto aJ
	}
	aN = ad + 12
	goto I
J:
	bG = 0
	fq = m.G1
	if fq == 2 {
		goto aV
	}
	aO = aN
	c7 = bG
aW:
	fx = m.G1
	if fx == 2 {
		goto aX
	}
	c8 = bG
aY:
	fE = m.G1
	if fE == 0 {
		goto aZ
	}
	D = c7
	da = bG
a0:
	fF = m.G1
	if fF == 0 {
		goto a1
	}
a2:
	fH = m.G1
	db = 0
	if base.B2i32(fH == db)|base.B2i32(c8 == db) != 0 {
		goto a3
	}
	bH = D
a4:
	fK = m.G1
	if fK == 0 {
		goto a5
	}
a6:
	dc = bH
a7:
	fL = m.G1
	if fL == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	df = 1
	fV = m.G1
	if fV == df {
		j = aN
		k = c
		l = ac
		n = aa
		o = ab
		p = L
		q = df
		goto a
	}
	dg = de
	goto K
aV:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 8
	fu = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(c6)))
	fw = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aO = fv
	c7 = fw
	goto aW
a9:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aO
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = D
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 8
	de = 0
	goto n
aX:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	c8 = fD
	goto aY
aZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	D = c9
	da = base.B2i32(c9 == 0)
	goto a0
a1:
	if da != 0 {
		goto o
	}
	if D&3 != 0 {
		goto o
	}
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	if fG&31 == 5 {
		dc = D
		goto a7
	}
o:
	goto a2
a3:
	m.StepsLeft = b - 1
	fI = Fn4071(m, D, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto a9
	}
	bH = fI
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bH
	goto a6
a8:
	de = dc
	goto n
L:
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dh = bI + 12
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+1)))
	if fX&32 != 0 {
		goto ba
	}
	di = dh
bb:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	r = fZ
	aP = base.B2i32(dj == 2)
	N = dj
	h = di
	goto M
ba:
	fY = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = fY
	goto bb
N:
	if aP != 0 {
		aw = r
		co = aP
		ee = N
		V = L
		goto ao
	}
	dk = N + 12
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	f1 = base.B2i32(dl&32 == 0)
	if dl&32 == 0 {
		goto bc
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = f2
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dm
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f3
	dn = 16
	f = c + dn
	f4 = m.G0
	bJ = f4 - dn
	O = -2
	if f == 0 {
		E = O
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if f5 == 0 {
		E = O
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if f6 == 0 {
		E = O
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if d == 0 {
		E = O
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if f7 != f {
		E = O
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(do-16180) {
		E = O
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dp != 0 {
		goto p
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if 8 <= uint32(f8) {
		goto p
	}
	bW = -5
q:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = gg
	aZ = bW
	ai = f1
	goto O
bc:
	dm = dk
	goto bd
c:
	bW = E
	goto q
p:
	if do == 16211 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16211
	ga = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bL = int32(uint32(ga) >> (uint(bK&7) % 32))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bL
	if 8 <= uint32(bK) {
		goto bf
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dH
	aT = dH
r:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aT
	gb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = aT
	bR = gb
bg:
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = 0
	if bR == aU {
		ah = af
		P = aU
		goto f
	}
	if 3 < uint32(af) {
		ah = af
		P = aU
		goto f
	}
	aV = af
	bS = aU
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bS+dI))))
	if dJ != 0 {
		goto bi
	}
	dK = 4 - aV
bj:
	if 2 <= uint32(aV) {
		goto bk
	}
	dL = 0
bl:
	if dL == dJ {
		goto bm
	}
	ag = dK
bn:
	aW = bS + 1
	if uint32(bR) <= uint32(aW) {
		ah = ag
		P = aW
		goto f
	}
	if uint32(ag) < 4 {
		aV = ag
		bS = aW
		goto bh
	}
	ah = ag
	P = aW
f:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ah
	*(*int32)(unsafe.Add(a, uint32(f))) = P + dI
	gc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dM = gc + P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dM
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gd - P
	if ah != 4 {
		goto bo
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dN != -1 {
		goto bp
	}
	aX = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bT
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bT
	gf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aX != 0 {
		goto br
	}
bs:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 16191
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 32768
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bU
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dN
	bV = d + 1332
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = gf
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dM
	E = bU
	goto c
be:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	af = f9
	bR = dp
	goto bg
bf:
	dq = bK - 8
	dr = 3
	ds = int32(uint32(dq)>>(uint(dr)%32)) + 1
	dt = ds & dr
	if 24 <= uint32(dq) {
		goto bt
	}
	dv = bL
	dw = 0
bu:
	bO = dv
	bP = dw
	dx = dt
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(bJ+12+bP))) = uint8(bO)
	dy = int32(uint32(bO) >> 8)
	dz = 1
	dA = bP + dz
	dB = dx - dz
	if dB != 0 {
		bO = dy
		bP = dA
		dx = dB
		goto bv
	}
	dC = dy
	dD = dA - 1
bw:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dC
	aR = bQ
	aS = bQ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+12+aS))))
	if dE != 0 {
		goto by
	}
	dF = 4 - aR
bz:
	if 2 <= uint32(aR) {
		goto bA
	}
	dG = 0
bB:
	if dG == dE {
		goto bC
	}
	ae = dF
bD:
	if uint32(dD) <= uint32(aS) {
		aT = ae
		goto r
	}
	if uint32(ae) < 4 {
		aR = ae
		aS = aS + 1
		goto bx
	}
	aT = ae
	goto r
bt:
	du = bL
	aQ = -1
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bJ+aQ+13))) = du
	bM = 0
	bN = aQ + 4
	if 0-ds&1073741820+bN != -1 {
		du = bM
		aQ = bN
		goto bE
	}
	if dt == 0 {
		dC = bM
		dD = bN
		goto bw
	}
	dv = bM
	dw = aQ + 5
	goto bu
by:
	dF = 0
	goto bz
bA:
	dG = 255
	goto bB
bC:
	ae = aR + 1
	goto bD
bi:
	dK = 0
	goto bj
bk:
	dL = 255
	goto bl
bm:
	ag = aV + 1
	goto bn
bo:
	bW = -3
	goto q
bp:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = ge & -5
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aX & 1
	goto bs
P:
	if aZ != 0 {
		be = r
		v = aY
		U = aZ
		ea = ai
		goto ac
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = gi - dO
	bX = dO
	goto Q
R:
	bY = 0
	gk = m.G1
	if gk == 2 {
		goto bF
	}
	u = c
	ak = aj
	dP = bY
	dQ = bY
bG:
	gu = m.G1
	if gu == 2 {
		goto bH
	}
	a1 = bY
bI:
	gB = m.G1
	if gB == 0 {
		goto bJ
	}
	a2 = dP
	F = dQ
bK:
	gD = m.G1
	if gD == 0 {
		goto bL
	}
	al = ak
	R = a2
	a3 = F
bM:
	gJ = m.G1
	dU = 0
	if base.B2i32(gJ == dU)|base.B2i32(a1 == dU) != 0 {
		goto bN
	}
	b2 = a3
bO:
	gM = m.G1
	if gM == 0 {
		goto bP
	}
	a4 = u
bQ:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(a1 == 1) != 0 {
		goto bR
	}
bS:
	gQ = m.G1
	if gQ == 0 {
		goto e
	}
	a5 = a4
	S = al
	dW = R
	a6 = b2
bT:
	gR = m.G1
	if gR == 0 {
		goto bU
	}
	b3 = dW
bV:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(a1 == 2) != 0 {
		goto bW
	}
	dY = S
bX:
	gV = m.G1
	if gV == 0 {
		goto bY
	}
e:
	g5 = m.G1
	if g5 == 1 {
		j = r
		k = c
		l = aj
		n = bX
		o = h
		p = ai
		q = 2
		goto a
	}
	goto S
bF:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 16
	gp = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	gr = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	u = gq
	ak = gt
	dP = gr
	dQ = gs
	goto bG
g:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = b8
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = b7
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 16
	goto e
bH:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	a1 = gA
	goto bI
bJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bZ == 2 {
		goto e
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	a2 = gC
	F = bZ
	goto bK
bL:
	if a2 != 0 {
		a5 = u
		S = ak
		dW = a2
		a6 = F
		goto bT
	}
	dR = F + 12
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if gE&32 != 0 {
		goto bZ
	}
	b0 = dR
b0:
	gG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	Q = gG - ak
	if 0 < Q {
		goto b1
	}
	dS = F
b2:
	b1 = 0
	gI = base.B2i32(b1 < Q)
	if b1 < Q {
		goto b3
	}
	dT = b1
b4:
	al = gI
	R = dT
	a3 = dS
	goto bM
bZ:
	gF = *(*int32)(unsafe.Add(a, uint32(dR)))
	b0 = gF
	goto b0
b1:
	if Q != 0 {
		goto b5
	}
b6:
	gH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dS = gH
	goto b2
b5:
	base.MemoryCopy(m, b0, ak+b0, Q)
	goto b6
b3:
	dT = Q
	goto b4
bN:
	m.StepsLeft = b - 1
	gK = Fn5218(m, a3, R)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		b4 = u
		b5 = al
		b6 = R
		b7 = a3
		b8 = 0
		goto g
	}
	b2 = gK
	goto bO
bP:
	if al != 0 {
		gN = *(*int32)(unsafe.Add(a, uint32(u)+8))
		a4 = gN
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 2
	goto e
bR:
	m.StepsLeft = b - 1
	Fn5253(m, a4, R)
	a = m.M
	b = m.StepsLeft
	dV = 1
	gP = m.G1
	if gP == dV {
		b4 = a4
		b5 = al
		b6 = R
		b7 = b2
		b8 = dV
		goto g
	}
	goto bS
bU:
	dX = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if !(dX <= S) {
		b3 = dX - S
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 2
	goto e
bW:
	m.StepsLeft = b - 1
	gT = Fn5304(m, a6, S, b3)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		b4 = a5
		b5 = S
		b6 = b3
		b7 = a6
		b8 = 2
		goto g
	}
	dY = gT
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dY
	goto e
T:
	b9 = 6
	if r <= 0 {
		x = r
		y = c
		z = aj
		t = b9
		A = h
		B = ai
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = base.B2i32(a8 != 2)
	if a8 != 2 {
		bB = r
		cR = c
		bC = a8
		cS = b9
		bD = h
		cT = dZ
		goto aF
	}
	ca = a8
	am = b9
	an = dZ
	goto U
V:
	ao = 0
	g8 = m.G1
	if g8 == 2 {
		goto b7
	}
	aq = r
	d0 = ao
	d1 = ao
	d2 = ao
	d3 = ao
b8:
	hi = m.G1
	if hi == 2 {
		goto b9
	}
	a9 = ao
ca:
	hp = m.G1
	if hp == 0 {
		goto cb
	}
	ar = d0
	as = d1
	ba = d2
	bb = d3
cc:
	ht = m.G1
	if ar != 0 {
		goto cd
	}
	d5 = 1
ce:
	if d5 != 0 {
		goto cf
	}
	at = aq
cg:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(a9 == 1) != 0 {
		goto ch
	}
	au = ar
ci:
	hB = m.G1
	if hB == 0 {
		goto cj
	}
	bc = at
	cc = as
ck:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(a9 == 2) != 0 {
		goto cl
	}
	cd = bc
cm:
	hF = m.G1
	if hF == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hQ = m.G1
	if hQ == 1 {
		j = r
		k = c
		l = ca
		n = am
		o = h
		p = an
		q = 3
		goto a
	}
	T = ci
	goto W
b7:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 20
	hc = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(ap)))
	he = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = hd
	d0 = hh
	d1 = he
	d2 = hf
	d3 = hg
	goto b8
i:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = ch
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ce
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bb
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 20
	ci = 0
	goto h
b9:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	a9 = ho
	goto ca
cb:
	d4 = aq + 13
	m.StepsLeft = b - 1
	hq = Fn2670(m, d4)
	a = m.M
	b = m.StepsLeft
	hr = *(*int32)(unsafe.Add(a, _consts[7]))
	hs = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = base.B2i32(hq == 0)
	as = d4
	ba = hr
	bb = hs
	goto cc
cd:
	d5 = ht
	goto ce
cf:
	hu = m.G1
	d6 = 0
	if base.B2i32(hu == d6)|base.B2i32(a9 == d6) != 0 {
		goto co
	}
	cb = aq
cp:
	hx = m.G1
	if hx == 0 {
		goto cq
	}
	at = cb
	goto cg
co:
	m.StepsLeft = b - 1
	hv = Fn2662(m, ba, bb, 5, as)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		ce = aq
		cf = ar
		cg = as
		ch = 0
		goto i
	}
	cb = hv
	goto cp
cq:
	ci = cb
	goto h
ch:
	m.StepsLeft = b - 1
	hz = Fn2662(m, ba, bb, 8197, 20)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	hA = m.G1
	if hA == d7 {
		ce = at
		cf = ar
		cg = as
		ch = d7
		goto i
	}
	au = hz
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(au+16))) = at
	bc = at + 1
	cc = au + 12
	goto ck
cl:
	d8 = 1
	m.StepsLeft = b - 1
	hD = Fn2766(m, bc, d8)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == d8 {
		ce = bc
		cf = au
		cg = cc
		ch = 2
		goto i
	}
	cd = hD
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	hG = 0
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(hG)
	ci = au
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	goto Y
Z:
	m.StepsLeft = b - 1
	hT = Fn5258(m, T, h, r)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		j = r
		k = c
		l = T
		n = am
		o = h
		p = an
		q = 4
		goto a
	}
	d9 = hT
	goto aa
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 0 {
		goto s
	}
	if bd&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = 0
s:
	x = bd
	y = c
	z = T
	t = am
	A = h
	B = an
	goto b
ad:
	bf = ea
	goto ae
af:
	if bf != 0 {
		cl = v
		cm = bf
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cj != 0 {
		cl = v
		cm = cj
		goto m
	}
	bg = cj
	goto ag
ah:
	m.StepsLeft = b - 1
	hZ = Fn5218(m, v, 0)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		j = be
		k = c
		l = v
		n = U
		o = h
		p = bg
		q = 5
		goto a
	}
	ck = hZ
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	goto al
am:
	ec = base.B2i32(U != -3)
	if U != -3 {
		eV = be
		cZ = c
		eW = ec
		c0 = U
		eX = h
		eY = cn
		goto aP
	}
	ed = ec
	goto an
ap:
	cp = 0
	if aw <= cp {
		x = aw
		y = c
		z = co
		t = cp
		A = h
		B = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	ef = 16
	g = c + ef
	h5 = m.G0
	cq = h5 - ef
	W = -2
	if g == 0 {
		G = W
		goto d
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if h6 == 0 {
		G = W
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if h7 == 0 {
		G = W
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if e == 0 {
		G = W
		goto d
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if h8 != g {
		G = W
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 31 < uint32(eg-16180) {
		G = W
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eh != 0 {
		goto t
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if 8 <= uint32(h9) {
		goto t
	}
	bp = -5
u:
	bq = bp
	Y = bp + 3
	br = cp
	goto aq
d:
	bp = G
	goto u
t:
	if eg == 16211 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16211
	ib = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cs = int32(uint32(ib) >> (uint(cr&7) % 32))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cs
	if 8 <= uint32(cr) {
		goto cs
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ez
	bk = ez
v:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bk
	ic = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = bk
	cy = ic
ct:
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = 0
	if cy == bl {
		aA = ay
		X = bl
		goto j
	}
	if 3 < uint32(ay) {
		aA = ay
		X = bl
		goto j
	}
	bm = ay
	cz = bl
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cz+eA))))
	if eB != 0 {
		goto cv
	}
	eC = 4 - bm
cw:
	if 2 <= uint32(bm) {
		goto cx
	}
	eD = 0
cy:
	if eD == eB {
		goto cz
	}
	az = eC
cA:
	bn = cz + 1
	if uint32(cy) <= uint32(bn) {
		aA = az
		X = bn
		goto j
	}
	if uint32(az) < 4 {
		bm = az
		cz = bn
		goto cu
	}
	aA = az
	X = bn
j:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(g))) = X + eA
	id = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eE = id + X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eE
	ie = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ie - X
	if aA != 4 {
		goto cB
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eF != -1 {
		goto cC
	}
	bo = 0
cD:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cA
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cA
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cA
	ih = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bo != 0 {
		goto cE
	}
cF:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 16191
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = 0
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 32768
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eF
	cC = e + 1332
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = cC
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cC
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cC
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ih
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eE
	G = cB
	goto d
cr:
	ia = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ay = ia
	cy = eh
	goto ct
cs:
	ei = cr - 8
	ej = 3
	ek = int32(uint32(ei)>>(uint(ej)%32)) + 1
	el = ek & ej
	if 24 <= uint32(ei) {
		goto cG
	}
	en = cs
	eo = 0
cH:
	cv = en
	cw = eo
	ep = el
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(cq+12+cw))) = uint8(cv)
	eq = int32(uint32(cv) >> 8)
	er = 1
	es = cw + er
	et = ep - er
	if et != 0 {
		cv = eq
		cw = es
		ep = et
		goto cI
	}
	eu = eq
	ev = es - 1
cJ:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cx
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = eu
	bi = cx
	bj = cx
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cq+12+bj))))
	if ew != 0 {
		goto cL
	}
	ex = 4 - bi
cM:
	if 2 <= uint32(bi) {
		goto cN
	}
	ey = 0
cO:
	if ey == ew {
		goto cP
	}
	ax = ex
cQ:
	if uint32(ev) <= uint32(bj) {
		bk = ax
		goto v
	}
	if uint32(ax) < 4 {
		bi = ax
		bj = bj + 1
		goto cK
	}
	bk = ax
	goto v
cG:
	em = cs
	bh = -1
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cq+bh+13))) = em
	ct = 0
	cu = bh + 4
	if 0-ek&1073741820+cu != -1 {
		em = ct
		bh = cu
		goto cR
	}
	if el == 0 {
		eu = ct
		ev = cu
		goto cJ
	}
	en = ct
	eo = bh + 5
	goto cH
cL:
	ex = 0
	goto cM
cN:
	ey = 255
	goto cO
cP:
	ax = bi + 1
	goto cQ
cv:
	eC = 0
	goto cw
cx:
	eD = 255
	goto cy
cz:
	az = bm + 1
	goto cA
cB:
	bp = -3
	goto u
cC:
	ig = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = ig & -5
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bo & 1
	goto cF
ar:
	switch Y {
	case 0:
		x = bq
		y = c
		z = Y
		t = br
		A = h
		B = V
		goto b
	default:
		bz = bq
		cN = Y
		cO = br
		cP = h
		cQ = V
		goto az
	case 3:
	}
	eG = 6
	cD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cD <= 0 {
		x = cD
		y = c
		z = Y
		t = eG
		A = h
		B = V
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = cD
	bs = eH
	I = eG
	s = ij
	w = base.B2i32(eH != 2)
	goto as
at:
	eI = ik
	goto au
av:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(i == 6) != 0 {
		goto cS
	}
	Z = bs
cT:
	i5 = m.G1
	if i5 == 0 {
		goto cU
	}
cV:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(i == 7) != 0 {
		goto cW
	}
	eS = H
cX:
	i9 = m.G1
	if i9 == 0 {
		goto cY
	}
	by = eS
	aJ = Z
	goto aw
cS:
	aB = 0
	im = m.G1
	if im == 2 {
		goto cZ
	}
	aD = H
	eJ = aB
	eK = aB
	eL = aB
	eM = aB
c0:
	iw = m.G1
	if iw == 2 {
		goto c1
	}
	bt = aB
c2:
	iD = m.G1
	if iD == 0 {
		goto c3
	}
	aE = eJ
	aF = eK
	bu = eL
	bv = eM
c4:
	iH = m.G1
	if aE != 0 {
		goto c5
	}
	eO = 1
c6:
	if eO != 0 {
		goto c7
	}
	aG = aD
c8:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(bt == 1) != 0 {
		goto c9
	}
	aH = aE
da:
	iP = m.G1
	if iP == 0 {
		goto db
	}
	bw = aG
	cF = aF
dc:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bt == 2) != 0 {
		goto dd
	}
	cG = bw
de:
	iT = m.G1
	if iT == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i4 = m.G1
	if i4 == 1 {
		j = H
		k = c
		l = bs
		n = I
		o = s
		p = w
		q = 6
		goto a
	}
	Z = cL
	goto cT
cZ:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 20
	iq = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(aC)))
	is = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	it = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	iv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = ir
	eJ = iv
	eK = is
	eL = it
	eM = iu
	goto c0
l:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = cK
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = bv
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 20
	cL = 0
	goto k
c1:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	bt = iC
	goto c2
c3:
	eN = aD + 13
	m.StepsLeft = b - 1
	iE = Fn2670(m, eN)
	a = m.M
	b = m.StepsLeft
	iF = *(*int32)(unsafe.Add(a, _consts[7]))
	iG = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = base.B2i32(iE == 0)
	aF = eN
	bu = iF
	bv = iG
	goto c4
c5:
	eO = iH
	goto c6
c7:
	iI = m.G1
	eP = 0
	if base.B2i32(iI == eP)|base.B2i32(bt == eP) != 0 {
		goto dg
	}
	cE = aD
dh:
	iL = m.G1
	if iL == 0 {
		goto di
	}
	aG = cE
	goto c8
dg:
	m.StepsLeft = b - 1
	iJ = Fn2662(m, bu, bv, 5, aF)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		cH = aD
		cI = aE
		cJ = aF
		cK = 0
		goto l
	}
	cE = iJ
	goto dh
di:
	cL = cE
	goto k
c9:
	m.StepsLeft = b - 1
	iN = Fn2662(m, bu, bv, 8197, 20)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	iO = m.G1
	if iO == eQ {
		cH = aG
		cI = aE
		cJ = aF
		cK = eQ
		goto l
	}
	aH = iN
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(aH+16))) = aG
	bw = aG + 1
	cF = aH + 12
	goto dc
dd:
	eR = 1
	m.StepsLeft = b - 1
	iR = Fn2766(m, bw, eR)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == eR {
		cH = bw
		cI = aH
		cJ = cF
		cK = 2
		goto l
	}
	cG = iR
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	iU = 0
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(iU)
	cL = aH
	goto k
cU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	goto cV
cW:
	m.StepsLeft = b - 1
	i7 = Fn5258(m, Z, s, H)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		j = H
		k = c
		l = Z
		n = I
		o = s
		p = w
		q = 7
		goto a
	}
	eS = i7
	goto cX
cY:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx == 0 {
		goto w
	}
	if bx&3 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bx+4))) = 0
w:
	x = bx
	y = c
	z = Z
	t = I
	A = s
	B = w
	goto b
ax:
	m.StepsLeft = b - 1
	jb = Fn5258(m, aJ, s, by)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		j = by
		k = c
		l = aJ
		n = I
		o = s
		p = w
		q = 8
		goto a
	}
	cM = jb
	goto ay
aA:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bA = jf
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1316(m, bz, bA)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		j = bz
		k = bA
		l = cN
		n = cO
		o = cP
		p = cQ
		q = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	jk = Fn5258(m, bC, bD, bB)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		j = bB
		k = cR
		l = bC
		n = cS
		o = bD
		p = cT
		q = 10
		goto a
	}
	eT = jk
	goto aH
aI:
	m.G0 = ad + 16
	m.StepsLeft = b
	return t
aK:
	jo = *(*int32)(unsafe.Add(a, _consts[17]))
	bE = jo
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2311(m, bE, 16779706, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		j = bE
		k = cU
		l = cV
		n = cW
		o = cX
		p = cY
		q = 11
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	jt = *(*int32)(unsafe.Add(a, uint32(cZ)+40))
	c1 = jt
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1316(m, c0, c1)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		j = c1
		k = cZ
		l = eW
		n = c0
		o = eX
		p = eY
		q = 12
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, cS, cT, cU, cV, cW, J, cX, cY, cZ, c0, c1, c2, u, z, ai int32
	var bj, Q, bk, c3, c4, c5, c6, c7, c8, c9, j, da, bl, bm, aG, R int32
	var db, bn, dc, dd, c, de, df, aj, dg, dh, bo, di, aH, aI, bp, bq int32
	var S, ak, g, t, dj, dk, dl, br, dm, bs, h, dn, do, T, dp, dq int32
	var bt, bu, dr, bv, ds, al, dt, du, dv, dw, dx, aJ, dy, dz, dA, am int32
	var aK, bw, dB, dC, dD, dE, dF, dG, dH, bx, dI, dJ, aL, dK, by, bz int32
	var dL, dM, bA, dN, dO, dP, dQ, dR, dS, dT, aM, dU, dV, dW, bB, dX int32
	var aN, dY, aO, U, dZ, d0, d1, bC, d2, bD, aP, aQ, aR, d3, d4, an int32
	var d5, d6, d7, V, ao, ap, aq, d8, bE, d9, ea, bF, ar, aS, aT, eb int32
	var ec, as, ed, ee, ef, W, X, K, Y, eg, eh, ei, aU, A, k, L int32
	var ej, ek, bG, aV, bH, bI, bJ, el, aW, aX, bK, aY, em, en, eo, aZ int32
	var bL, at, ep, au, eq, av, Z, er, bM, es, et, eu, ev, aa, bN, ew int32
	var ex, ey, bO, bP, ez, eA, aw, eB, eC, eD, a0, a1, eE, eF, eG, ab int32
	var eH, ax, a2, bQ, eI, eJ, eK, bR, s, F, x, ay, eL, eM, a3, bS int32
	var bT, bU, eN, a4, eO, a5, bV, bW, eP, eQ, a6, bX, bY, bZ, eR, eS int32
	var b0, N, G, O, a7, b1, b2, H, b3, b4, b5, b6, b7, eT, az, ac int32
	var i, eU, ad, eV, ae, eW, af, ag, eX, b8, eY, aA, eZ, e0, e1, e2 int32
	var b9, e3, aB, e4, e5, e6, e7, ca, e8, aC, e9, fa, fb, fc, cb, fd int32
	var aD, fe, ff, fg, fh, cc, cd, ce, cf, I, cg, ch, ci, cj, fi, fj int32
	var fk, fl, fm, ck, d, e, f, fn, cl, fo, cm, fp, cn, fq, co, fr int32
	var cp, fs, cq, ft, cr, fu, cs, fv, ct, fw, cu, fx, cv, fy, cw, fz int32
	var cx, fA, cy, fB, cz, fC, cA, fD, cB, fE, cC, fF, cD, fG, a8, a9 int32
	var aE, ba, v, cE, fH, B, y, fI, w, cF, fJ, fK, cG, fL, fM, cH int32
	var fN, fO, cI, fP, fQ, cJ, fR, fS, cK, fT, fU, cL, cM, fV, fW, cN int32
	var cO, bb, aF, C, D, fX, fY, bc, fZ, cP, f0, bd, f1, f2, be, f3 int32
	var f4, bf, f5, f6, bg, f7, f8, bh, f9, ga, E, cQ, cR, bi, gb, l int32
	var n, o, p, q, r, gc, gd, ge, gf, gg, gh, P, gi, gj, gk int32
	ah = 0
	cS = m.G1
	if cS == 2 {
		goto m
	}
	u = l0
	z = l1
	ai = l2
	bj = ah
	Q = ah
	bk = ah
n:
	c3 = m.G1
	if c3 == 2 {
		goto o
	}
	j = ah
p:
	da = m.G1
	if da == 0 {
		goto q
	}
	aG = bj
	R = bk
r:
	db = m.G1
	bn = 0
	if base.B2i32(db == bn)|base.B2i32(j == bn) != 0 {
		goto s
	}
	c = ai
t:
	de = m.G1
	if de == 0 {
		goto u
	}
	aj = aG
v:
	dg = m.G1
	if dg == 0 {
		goto w
	}
	S = u
	ak = z
	g = aj
	t = Q
x:
	dj = m.G1
	if dj|ak == 0 {
		h = S >> 1
		goto y
	}
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	bs = ak
A:
	h = bs
y:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	T = S
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
E:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 2) != 0 {
		goto F
	}
	aN = g
G:
	dY = m.G1
	if dY == 0 {
		bi = aN
		goto e
	}
	aO = T
	U = aN
H:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	bC = aO
J:
	d2 = m.G1
	if d2 == 0 {
		bi = U
		goto e
	}
	bD = bC
	aP = h
	aQ = U
	aR = t
K:
	d3 = m.G1
	if d3 == 0 {
		goto L
	}
	an = bD
M:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
O:
	d7 = m.G1
	if d7 == 0 {
		goto P
	}
	V = an
	ao = aP
	ap = aQ
	aq = aR
f:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
R:
	ea = m.G1
	if ea == 0 {
		goto S
	}
	bF = V
	ar = ao
	aS = ap
	aT = aq
T:
	eb = m.G1
	if eb == 0 {
		goto U
	}
	as = bF
V:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	ef = m.G1
	if ef == 0 {
		goto Y
	}
	W = as
	X = ar
	K = aS
	Y = aT
d:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(j == 7) != 0 {
		goto Z
	}
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
	aU = W
	A = X
	k = K
	L = Y
g:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bG
	bH = bG & 4
ad:
	if bH != 0 {
		goto ae
	}
	bI = 1
af:
	if bI != 0 {
		goto ag
	}
	at = aV
ah:
	ep = m.G1
	if ep == 0 {
		goto ai
	}
	av = at
	Z = L
aj:
	er = m.G1
	if av != 0 {
		goto ak
	}
	bM = 1
al:
	if bM != 0 {
		goto am
	}
an:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto ao
	}
	aa = base.B2i32(k == 2)
ap:
	if aa != 0 {
		goto aq
	}
	bN = 1
ar:
	if bN != 0 {
		goto as
	}
	bP = aa
at:
	ez = m.G1
	if ez == 0 {
		goto au
	}
	aw = bP
av:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(j == 11) != 0 {
		goto aw
	}
ax:
	eD = m.G1
	if eD == 0 {
		goto ay
	}
	a0 = aw
	a1 = Z
h:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(j == 12) != 0 {
		goto az
	}
	ab = k
aA:
	eH = m.G1
	if eH == 0 {
		goto aB
	}
aC:
	bi = ab
e:
	gb = m.G1
	if gb == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 24
	cW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	cY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = cX
	z = c2
	ai = cY
	bj = cZ
	Q = c0
	bk = c1
	goto n
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = r
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = R
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 24
	m.StepsLeft = b
	return 0
o:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	j = c9
	goto p
q:
	bl = m.G0
	bm = bl - 16
	m.G0 = bm
	aG = bl
	R = bm
	goto r
s:
	m.StepsLeft = b - 1
	dc = Fn2338(m, ai, 17835988)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		l = u
		n = z
		o = ai
		p = aG
		q = Q
		r = 0
		goto a
	}
	c = dc
	goto t
u:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aj = base.B2i32(df&1 == 0)
	goto v
w:
	if aj != 0 {
		bD = u
		aP = z
		aQ = aj
		aR = Q
		goto K
	}
	dh = base.B2i32(u <= 0)
	if u <= 0 {
		V = u
		ao = z
		ap = dh
		aq = Q
		goto f
	}
	bo = 1
	if u != bo {
		goto aE
	}
	aH = 2
	aI = bo
aF:
	bp = base.B2i32(aI == 0)
	if aI == 0 {
		V = u
		ao = z
		ap = aH
		aq = bp
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	S = bq
	ak = base.B2i32(bq&1 == 0)
	g = aH
	t = bp
	goto x
aE:
	di = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aH = di
	aI = base.B2i32(u == 2)
	goto aF
z:
	m.StepsLeft = b - 1
	dl = Fn3881(m, S)
	a = m.M
	b = m.StepsLeft
	br = 1
	dm = m.G1
	if dm == br {
		l = S
		n = ak
		o = c
		p = g
		q = t
		r = br
		goto a
	}
	bs = dl
	goto A
B:
	do = base.B2i32(h < 0)
	if h < 0 {
		bF = do
		ar = h
		aS = g
		aT = t
		goto T
	}
	T = base.B2i32(g == 2)
	goto C
D:
	if T == 0 {
		goto aG
	}
	if h != 0 {
		aU = T
		A = h
		k = g
		L = t
		goto g
	}
	goto E
aG:
	dq = base.B2i32(g == 0)
	if g == 0 {
		W = dq
		X = h
		K = g
		Y = t
		goto d
	}
	bt = g & 3
	if bt != 0 {
		W = bt
		X = h
		K = g
		Y = t
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	dr = base.B2i32(bu&31 != 5)
	if bu&31 != 5 {
		W = dr
		X = h
		K = g
		Y = t
		goto d
	}
	bv = base.B2i32(h == 0)
	if h == 0 {
		aO = bv
		U = g
		goto H
	}
	aU = bv
	A = h
	k = g
	L = t
	goto g
F:
	al = 0
	dt = m.G1
	if dt == 2 {
		goto aH
	}
	am = al
	aK = al
	bw = al
aI:
	dB = m.G1
	if dB == 2 {
		goto aJ
	}
	bx = al
aK:
	dI = m.G1
	if dI == 0 {
		goto aL
	}
	aL = bw
aM:
	dK = m.G1
	by = 0
	if base.B2i32(dK == by)|base.B2i32(bx == by) != 0 {
		goto aN
	}
	bA = am
aO:
	dN = m.G1
	if dN == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dX = m.G1
	if dX == 1 {
		l = T
		n = h
		o = c
		p = g
		q = t
		r = 2
		goto a
	}
	aN = bB
	goto G
aH:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dz = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	am = dy
	aK = dz
	bw = dA
	goto aI
aQ:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bz
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = am
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	bB = 0
	goto i
aJ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bx = dH
	goto aK
aL:
	dJ = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = dJ
	goto aM
aN:
	bz = 0
	m.StepsLeft = b - 1
	dL = Fn5245(m, aL, am, aK, bz)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aQ
	}
	bA = dL
	goto aO
aP:
	bB = bA
	goto i
I:
	m.StepsLeft = b - 1
	d0 = Fn5218(m, U, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		l = aO
		n = h
		o = c
		p = U
		q = t
		r = 3
		goto a
	}
	bC = d0
	goto J
L:
	d4 = *(*int32)(unsafe.Add(a, _consts[18]))
	an = d4
	goto M
N:
	m.StepsLeft = b - 1
	Fn2311(m, an, 16828994, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		l = an
		n = aP
		o = c
		p = aQ
		q = aR
		r = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bE = 1
	m.StepsLeft = b - 1
	Fn6149(m, V, bE, 2)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == bE {
		l = V
		n = ao
		o = c
		p = ap
		q = aq
		r = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(R))) = ar
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	as = ec
	goto V
W:
	m.StepsLeft = b - 1
	Fn2311(m, as, 16826776, R)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		l = as
		n = ar
		o = c
		p = aS
		q = aT
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn2314(m, K, 5)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		l = W
		n = X
		o = c
		p = K
		q = Y
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aV = aU
	bH = L
	goto ad
ae:
	bI = ej
	goto af
ag:
	bJ = aV
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto aS
	}
	aY = bJ
aT:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(j == 8) != 0 {
		goto aU
	}
aV:
	eo = m.G1
	if eo == 0 {
		goto aW
	}
	bL = aY
aX:
	at = bL
	goto ah
aS:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW != 2 {
		goto aY
	}
	bK = aW
aZ:
	aY = bK
	goto aT
aY:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if aX != 0 {
		a0 = aX
		a1 = L
		goto h
	}
	bK = aX
	goto aZ
aU:
	m.StepsLeft = b - 1
	Fn1333(m, c, k)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		l = aY
		n = A
		o = c
		p = k
		q = L
		r = 8
		goto a
	}
	goto aV
aW:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&4 == 0 {
		bJ = aZ
		goto aR
	}
	bL = aZ
	goto aX
ai:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au != 2 {
		goto a0
	}
a1:
	av = at & 512
	Z = au
	goto aj
a0:
	eq = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if eq != 0 {
		a0 = at
		a1 = au
		goto h
	}
	goto a1
ak:
	bM = er
	goto al
am:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(j == 9) != 0 {
		goto a2
	}
a3:
	goto an
a2:
	m.StepsLeft = b - 1
	Fn1341(m, c, k)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		l = av
		n = A
		o = c
		p = k
		q = Z
		r = 9
		goto a
	}
	goto a3
ao:
	aa = av
	goto ap
aq:
	bN = eu
	goto ar
as:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 10) != 0 {
		goto a4
	}
	bO = aa
a5:
	bP = bO
	goto at
a4:
	m.StepsLeft = b - 1
	ex = Fn5218(m, k, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		l = aa
		n = A
		o = c
		p = k
		q = Z
		r = 10
		goto a
	}
	bO = ex
	goto a5
au:
	eA = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = eA
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2311(m, aw, 16871155, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		l = aw
		n = A
		o = c
		p = k
		q = Z
		r = 11
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	eF = Fn1345(m, c, A, k)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		l = a0
		n = A
		o = c
		p = k
		q = a1
		r = 12
		goto a
	}
	ab = eF
	goto aA
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+116))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if a2 <= ax {
		goto a6
	}
	bQ = ab + 12
	eI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if eJ&32 != 0 {
		goto a7
	}
	bR = bQ
a8:
	s = bR + ax
	F = a2 - ax
	x = 0
	if s == x {
		goto a9
	}
	ay = eI ^ -1
	if 23 <= uint32(F) {
		goto ba
	}
	a8 = ay
	a9 = s
	aE = F
bb:
	if 8 <= uint32(aE) {
		goto bc
	}
	aF = a8
	C = a9
	D = aE
bd:
	if D == 0 {
		E = aF
		goto b
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	fY = *(*int32)(unsafe.Add(a, uint32((fX^aF)&255<<2)+uint32(_consts[20])))
	bc = fY ^ int32(uint32(aF)>>8)
	if D == 1 {
		E = bc
		goto b
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	cP = 2
	f0 = *(*int32)(unsafe.Add(a, uint32((fZ^bc)&255<<(uint(cP)%32))+uint32(_consts[20])))
	bd = f0 ^ int32(uint32(bc)>>8)
	if D == cP {
		E = bd
		goto b
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	f2 = *(*int32)(unsafe.Add(a, uint32((f1^bd)&255<<2)+uint32(_consts[20])))
	be = f2 ^ int32(uint32(bd)>>8)
	if D == 3 {
		E = be
		goto b
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	f4 = *(*int32)(unsafe.Add(a, uint32((f3^be)&255<<2)+uint32(_consts[20])))
	bf = f4 ^ int32(uint32(be)>>8)
	if D == 4 {
		E = bf
		goto b
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	f6 = *(*int32)(unsafe.Add(a, uint32((f5^bf)&255<<2)+uint32(_consts[20])))
	bg = f6 ^ int32(uint32(bf)>>8)
	if D == 5 {
		E = bg
		goto b
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	f8 = *(*int32)(unsafe.Add(a, uint32((f7^bg)&255<<2)+uint32(_consts[20])))
	bh = f8 ^ int32(uint32(bg)>>8)
	if D == 6 {
		E = bh
		goto b
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	ga = *(*int32)(unsafe.Add(a, uint32((f9^bh)&255<<2)+uint32(_consts[20])))
	E = ga ^ int32(uint32(bh)>>8)
b:
	cQ = E ^ -1
be:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cQ
	cR = 0
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cR
	goto aC
a6:
	cR = ax - a2
	goto bf
a7:
	eK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = eK
	goto a8
a9:
	cQ = 0
	goto be
ba:
	if s&3 == 0 {
		N = ay
		G = s
		O = F
		goto c
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	eM = *(*int32)(unsafe.Add(a, uint32((eL^ay)&255<<2)+uint32(_consts[20])))
	a3 = eM ^ int32(uint32(ay)>>8)
	bS = 1
	bT = s + bS
	bU = F - bS
	if bU == 0 {
		goto j
	}
	if bT&3 == 0 {
		goto j
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	a4 = 2
	eO = *(*int32)(unsafe.Add(a, uint32((eN^a3)&255<<(uint(a4)%32))+uint32(_consts[20])))
	a5 = eO ^ int32(uint32(a3)>>8)
	bV = s + a4
	bW = F - a4
	if bW == 0 {
		goto k
	}
	if bV&3 == 0 {
		goto k
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	eQ = *(*int32)(unsafe.Add(a, uint32((eP^a5)&255<<2)+uint32(_consts[20])))
	a6 = eQ ^ int32(uint32(a5)>>8)
	bX = 3
	bY = s + bX
	bZ = F - bX
	if bZ == 0 {
		goto l
	}
	if bY&3 == 0 {
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	eS = *(*int32)(unsafe.Add(a, uint32((eR^a6)&255<<2)+uint32(_consts[20])))
	b0 = 4
	N = eS ^ int32(uint32(a6)>>8)
	G = s + b0
	O = F - b0
c:
	a7 = base.I32_div_u_s(O, int32(20))
	b1 = a7 - 1
	if b1 == 0 {
		goto bg
	}
	b2 = N
	H = G
	b3 = x
	b4 = x
	b5 = x
	b6 = x
	b7 = b1
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	az = eT ^ b2
	ac = 22
	i = 1020
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(ac)%32))&i)+uint32(_consts[21])))
	ad = 14
	eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(ad)%32))&i)+uint32(_consts[22])))
	ae = 6
	eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(ae)%32))&i)+uint32(_consts[23])))
	af = 255
	ag = 2
	eX = *(*int32)(unsafe.Add(a, uint32(az&af<<(uint(ag)%32))+uint32(_consts[24])))
	b8 = eU ^ (eV ^ (eW ^ eX))
	eY = *(*int32)(unsafe.Add(a, uint32(H+16)))
	aA = eY ^ b6
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(ac)%32))&i)+uint32(_consts[21])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(ad)%32))&i)+uint32(_consts[22])))
	e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(ae)%32))&i)+uint32(_consts[23])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA&af<<(uint(ag)%32))+uint32(_consts[24])))
	b9 = eZ ^ (e0 ^ (e1 ^ e2))
	e3 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aB = e3 ^ b5
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(ac)%32))&i)+uint32(_consts[21])))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(ad)%32))&i)+uint32(_consts[22])))
	e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(ae)%32))&i)+uint32(_consts[23])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aB&af<<(uint(ag)%32))+uint32(_consts[24])))
	ca = e4 ^ (e5 ^ (e6 ^ e7))
	e8 = *(*int32)(unsafe.Add(a, uint32(H+8)))
	aC = e8 ^ b3
	e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(ac)%32))&i)+uint32(_consts[21])))
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(ad)%32))&i)+uint32(_consts[22])))
	fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(ae)%32))&i)+uint32(_consts[23])))
	fc = *(*int32)(unsafe.Add(a, uint32(aC&af<<(uint(ag)%32))+uint32(_consts[24])))
	cb = e9 ^ (fa ^ (fb ^ fc))
	fd = *(*int32)(unsafe.Add(a, uint32(H+4)))
	aD = fd ^ b4
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(ac)%32))&i)+uint32(_consts[21])))
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(ad)%32))&i)+uint32(_consts[22])))
	fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(ae)%32))&i)+uint32(_consts[23])))
	fh = *(*int32)(unsafe.Add(a, uint32(aD&af<<(uint(ag)%32))+uint32(_consts[24])))
	cc = fe ^ (ff ^ (fg ^ fh))
	cd = b7 - 1
	if cd != 0 {
		b2 = b8
		H = H + 20
		b3 = cb
		b4 = cc
		b5 = ca
		b6 = b9
		b7 = cd
		goto bh
	}
	ce = 20
	cf = b8
	I = G + a7*ce - ce
	cg = cb
	ch = cc
	ci = ca
	cj = b9
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(I)))
	ck = fm ^ cf
	d = 8
	e = 255
	f = 2
	fn = *(*int32)(unsafe.Add(a, uint32(ck&e<<(uint(f)%32))+uint32(_consts[20])))
	cl = int32(uint32(ck)>>(uint(d)%32)) ^ fn
	fo = *(*int32)(unsafe.Add(a, uint32(cl&e<<(uint(f)%32))+uint32(_consts[20])))
	cm = int32(uint32(cl)>>(uint(d)%32)) ^ fo
	fp = *(*int32)(unsafe.Add(a, uint32(cm&e<<(uint(f)%32))+uint32(_consts[20])))
	cn = int32(uint32(cm)>>(uint(d)%32)) ^ fp
	fq = *(*int32)(unsafe.Add(a, uint32(cn&e<<(uint(f)%32))+uint32(_consts[20])))
	co = fl ^ (fq ^ ch) ^ int32(uint32(cn)>>(uint(d)%32))
	fr = *(*int32)(unsafe.Add(a, uint32(co&e<<(uint(f)%32))+uint32(_consts[20])))
	cp = int32(uint32(co)>>(uint(d)%32)) ^ fr
	fs = *(*int32)(unsafe.Add(a, uint32(cp&e<<(uint(f)%32))+uint32(_consts[20])))
	cq = int32(uint32(cp)>>(uint(d)%32)) ^ fs
	ft = *(*int32)(unsafe.Add(a, uint32(cq&e<<(uint(f)%32))+uint32(_consts[20])))
	cr = int32(uint32(cq)>>(uint(d)%32)) ^ ft
	fu = *(*int32)(unsafe.Add(a, uint32(cr&e<<(uint(f)%32))+uint32(_consts[20])))
	cs = fk ^ (fu ^ cg) ^ int32(uint32(cr)>>(uint(d)%32))
	fv = *(*int32)(unsafe.Add(a, uint32(cs&e<<(uint(f)%32))+uint32(_consts[20])))
	ct = int32(uint32(cs)>>(uint(d)%32)) ^ fv
	fw = *(*int32)(unsafe.Add(a, uint32(ct&e<<(uint(f)%32))+uint32(_consts[20])))
	cu = int32(uint32(ct)>>(uint(d)%32)) ^ fw
	fx = *(*int32)(unsafe.Add(a, uint32(cu&e<<(uint(f)%32))+uint32(_consts[20])))
	cv = int32(uint32(cu)>>(uint(d)%32)) ^ fx
	fy = *(*int32)(unsafe.Add(a, uint32(cv&e<<(uint(f)%32))+uint32(_consts[20])))
	cw = fj ^ (fy ^ ci) ^ int32(uint32(cv)>>(uint(d)%32))
	fz = *(*int32)(unsafe.Add(a, uint32(cw&e<<(uint(f)%32))+uint32(_consts[20])))
	cx = int32(uint32(cw)>>(uint(d)%32)) ^ fz
	fA = *(*int32)(unsafe.Add(a, uint32(cx&e<<(uint(f)%32))+uint32(_consts[20])))
	cy = int32(uint32(cx)>>(uint(d)%32)) ^ fA
	fB = *(*int32)(unsafe.Add(a, uint32(cy&e<<(uint(f)%32))+uint32(_consts[20])))
	cz = int32(uint32(cy)>>(uint(d)%32)) ^ fB
	fC = *(*int32)(unsafe.Add(a, uint32(cz&e<<(uint(f)%32))+uint32(_consts[20])))
	cA = fi ^ (fC ^ cj) ^ int32(uint32(cz)>>(uint(d)%32))
	fD = *(*int32)(unsafe.Add(a, uint32(cA&e<<(uint(f)%32))+uint32(_consts[20])))
	cB = int32(uint32(cA)>>(uint(d)%32)) ^ fD
	fE = *(*int32)(unsafe.Add(a, uint32(cB&e<<(uint(f)%32))+uint32(_consts[20])))
	cC = int32(uint32(cB)>>(uint(d)%32)) ^ fE
	fF = *(*int32)(unsafe.Add(a, uint32(cC&e<<(uint(f)%32))+uint32(_consts[20])))
	cD = int32(uint32(cC)>>(uint(d)%32)) ^ fF
	fG = *(*int32)(unsafe.Add(a, uint32(cD&e<<(uint(f)%32))+uint32(_consts[20])))
	a8 = int32(uint32(cD)>>(uint(d)%32)) ^ fG
	a9 = I + 20
	aE = O + a7*-20
	goto bb
j:
	N = a3
	G = bT
	O = bU
	goto c
k:
	N = a5
	G = bV
	O = bW
	goto c
l:
	N = a6
	G = bY
	O = bZ
	goto c
bg:
	cf = N
	I = G
	cg = x
	ch = x
	ci = x
	cj = x
	goto bi
bc:
	ba = a8
	v = a9
	cE = aE
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	B = 255
	y = 2
	fI = *(*int32)(unsafe.Add(a, uint32((fH^ba)&B<<(uint(y)%32))+uint32(_consts[20])))
	w = 8
	cF = fI ^ int32(uint32(ba)>>(uint(w)%32))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	fK = *(*int32)(unsafe.Add(a, uint32((fJ^cF)&B<<(uint(y)%32))+uint32(_consts[20])))
	cG = int32(uint32(cF)>>(uint(w)%32)) ^ fK
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(v+y))))
	fM = *(*int32)(unsafe.Add(a, uint32((fL^cG)&B<<(uint(y)%32))+uint32(_consts[20])))
	cH = int32(uint32(cG)>>(uint(w)%32)) ^ fM
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	fO = *(*int32)(unsafe.Add(a, uint32((fN^cH)&B<<(uint(y)%32))+uint32(_consts[20])))
	cI = int32(uint32(cH)>>(uint(w)%32)) ^ fO
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	fQ = *(*int32)(unsafe.Add(a, uint32((fP^cI)&B<<(uint(y)%32))+uint32(_consts[20])))
	cJ = int32(uint32(cI)>>(uint(w)%32)) ^ fQ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	fS = *(*int32)(unsafe.Add(a, uint32((fR^cJ)&B<<(uint(y)%32))+uint32(_consts[20])))
	cK = int32(uint32(cJ)>>(uint(w)%32)) ^ fS
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	fU = *(*int32)(unsafe.Add(a, uint32((fT^cK)&B<<(uint(y)%32))+uint32(_consts[20])))
	cL = int32(uint32(cK)>>(uint(w)%32)) ^ fU
	cM = 7
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(v+cM))))
	fW = *(*int32)(unsafe.Add(a, uint32((fV^cL)&B<<(uint(y)%32))+uint32(_consts[20])))
	cN = int32(uint32(cL)>>(uint(w)%32)) ^ fW
	cO = v + w
	bb = cE - w
	if uint32(cM) < uint32(bb) {
		ba = cN
		v = cO
		cE = bb
		goto bj
	}
	aF = cN
	C = cO
	D = bb
	goto bd
aD:
	m.G0 = R + 16
	m.StepsLeft = b
	return bi
}
func Fn1398(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bS = *(*int32)(unsafe.Add(a, _consts[25]))
	J = bS
	ai = ah
	goto s
t:
	m.StepsLeft = b - 1
	Fn2311(m, J, 16865372, k)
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
	Fn5221(m, f)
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
	cq = Fn1944(m, f)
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
	ct = Fn1951(m, ap)
	a = m.M
	b = m.StepsLeft
	a2 = ct + 12
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = a2
	a4 = cu
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn5213(m, f, S, 0, ar)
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
	Fn1381(m, c)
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
	Fn1399(m, c, Z)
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
	Fn2721(m, c, v)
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
	db = *(*int32)(unsafe.Add(a, _consts[25]))
	ad = db
	ae = k + 16
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2311(m, ad, 16840740, ae)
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
	Fn2415(m, y)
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
func Fn1464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5221(m, h)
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
	cV = Fn1944(m, h)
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
	cY = Fn1951(m, aL)
	a = m.M
	b = m.StepsLeft
	bw = cY + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bw
	by = cZ
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn5213(m, h, al, 0, aN)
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
	dj = Fn4071(m, ao, 7, 16780132, 3249)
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
	Fn1444(m, c, aq, 0, ar, S)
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
	dw = Fn1386(m, 0, E)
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
	dC = Fn4071(m, av, 7, 16780132, 3249)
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
	Fn1444(m, i, ay, 0, ax, I)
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
	Fn1444(m, c, aE, 0, aF, aC)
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
	Fn2415(m, c)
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
func Fn1501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c3, c4, c5, c6, c7, u, c8, c9, da, db, dc, dd, de, df, dg int32
	var d, ai, aT, aU, v, aV, aW, aX, w, dh, di, dj, dk, dl, dm, dn int32
	var e, do, bF, dp, dq, c, dr, aY, bG, ds, bH, bI, bJ, bK, dt, bL int32
	var aZ, aj, a0, a1, a2, x, du, dv, dw, R, E, J, A, dx, bM, dy int32
	var bN, dz, dA, dB, dC, dD, S, dE, dF, dG, dH, dI, a3, a4, a5, a6 int32
	var bO, dJ, dK, dL, dM, dN, dO, dP, bP, dQ, a7, bQ, dR, bR, bS, a8 int32
	var a9, dS, bT, ak, bU, dT, dU, bV, dV, dW, dX, dY, dZ, d0, d1, T int32
	var d2, d3, d4, bW, bX, d5, ba, d6, al, d7, bY, d8, d9, ea, eb, ec int32
	var U, ed, ee, ef, eg, eh, bb, bc, bd, be, bZ, ei, ej, ek, el, em int32
	var en, eo, b0, ep, bf, b1, eq, b2, b3, bg, bh, er, b4, am, b5, es int32
	var et, b6, eu, ev, ew, ex, ey, ez, eA, V, eB, eC, eD, b7, eE, K int32
	var eF, b8, bi, eG, eH, eI, bj, eJ, b9, ca, F, an, ao, eK, eL, eM int32
	var eN, eO, cb, ap, cc, bk, eP, eQ, cd, aq, bl, eR, ar, eS, eT, eU int32
	var eV, eW, as, eX, eY, eZ, e0, W, ce, cf, cg, e1, e2, e3, e4, e5 int32
	var e6, e7, bm, e8, e9, ch, fa, at, au, bn, fb, ci, fc, fd, G, fe int32
	var bo, ff, bp, fg, fh, cj, fi, fj, fk, fl, ck, cl, cm, fm, fn, fo int32
	var fp, fq, fr, av, fs, ft, fu, cn, fv, r, fw, co, cp, cq, L, X int32
	var B, cr, aw, cs, H, fx, ct, bq, N, fy, cu, fz, fA, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, O, C, s, cE, I, cF, fB, cG, br, P int32
	var fC, cH, fD, fE, cI, cJ, cK, bs, bt, fF, fG, fH, bu, fI, Q, ax int32
	var ay, fJ, fK, f, fL, cL, fM, fN, fO, fP, fQ, Y, fR, fS, fT, fU int32
	var fV, D, az, aA, aB, cM, fW, fX, fY, fZ, f0, f1, f2, aC, f3, f4 int32
	var Z, f5, cN, f6, cO, f7, f8, aa, f9, ga, gb, cP, gc, cQ, bv, gd int32
	var bw, ge, gf, gg, cR, cS, gh, bx, by, bz, gi, gj, gk, gl, gm, gn int32
	var ab, gp, gq, gr, cT, gs, aD, gt, gu, bA, bB, gv, gw, ac, gx, aE int32
	var aF, aG, ad, aH, aI, gy, gz, ae, gA, cU, gB, gC, gD, gE, gF, aJ int32
	var gG, gH, gI, gJ, t, aK, bC, cV, gK, gL, gM, gN, gO, gP, gQ, af int32
	var gR, gS, aL, gT, aM, ag, gU, aN, gV, cW, gW, gX, ah, gY, gZ, g0 int32
	var cX, g1, cY, bD, g2, g3, g4, bE, g5, aO, g6, g7, g8, cZ, c0, g9 int32
	var aP, aQ, aR, ha, hb, hc, hd, he, hf, aS, hg, hh, hi, c1, hj, c2 int32
	var hk, g, h, i, j, k, l, n, o, p, q, hl, hm, hn, ho, hp int32
	var hq, y, hr, hs, ht int32
	_ = fh
	z = 0
	c3 = m.G1
	if c3 == 2 {
		goto n
	}
	d = l0
	ai = l1
	aT = z
	aU = z
	v = z
	aV = z
	aW = z
	aX = z
	w = z
o:
	dh = m.G1
	if dh == 2 {
		goto p
	}
	e = z
q:
	do = m.G1
	bF = 0
	if base.B2i32(do == bF)|base.B2i32(e == bF) != 0 {
		goto r
	}
	c = aX
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	aj = ai
	a0 = aT
	a1 = aU
	a2 = aV
	x = aW
u:
	du = m.G1
	if du == 0 {
		goto v
	}
	R = aj
	E = a0
	J = a1
	A = a2
w:
	dx = m.G1
	if A != 0 {
		goto x
	}
	bM = 1
y:
	if bM != 0 {
		goto z
	}
	al = R
A:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	K = al
C:
	eF = m.G1
	if eF == 0 {
		goto D
	}
	bi = E
E:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	bj = J
G:
	eJ = m.G1
	if eJ == 0 {
		goto H
	}
	ca = bi
I:
	F = K
	an = ca
	ao = bj
J:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	eO = m.G1
	if eO == 0 {
		goto O
	}
	cb = F
	ap = an
	cc = ao
	bk = A
P:
	eP = m.G1
	if eP == 0 {
		goto Q
	}
	aq = cb
	bl = cc
R:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	r = x
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	cp = aq
	cq = bk
	L = w
V:
	X = d
	B = cp
	cr = ap
	aw = bl
	cs = v
	H = cq
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = m.G1
	if fx == 0 {
		goto X
	}
	bq = cr
	N = cs
Y:
	fy = m.G1
	if fy == 0 {
		goto Z
	}
	cz = X
	cA = B
	cB = bq
	cC = aw
	cD = N
	O = H
aa:
	C = cz
	s = cA
	cE = cB
	I = cC
	cF = cD
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = m.G1
	if fB == 0 {
		goto ac
	}
	br = cE
	P = cF
ad:
	fC = m.G1
	if fC == 0 {
		goto ae
	}
	bs = br
	bt = P
af:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
	bu = C
ah:
	fI = m.G1
	if fI == 0 {
		goto ai
	}
	Q = bu
	ax = bs
	ay = bt
e:
	fJ = m.G1
	if fJ == 0 {
		goto aj
	}
	f = ax
ak:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
	aD = ay
am:
	gt = m.G1
	if gt == 0 {
		goto an
	}
	bB = aD
ao:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
aq:
	ac = bB
c:
	gx = m.G1
	if gx == 0 {
		goto ar
	}
	aE = Q
	aF = s
	aG = f
	ad = I
	aH = ac
	aI = O
f:
	gy = m.G1
	if gy == 0 {
		goto as
	}
	ae = aG
at:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 10) != 0 {
		goto au
	}
	c2 = ae
av:
	hk = m.G1
	if hk == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 36
	c7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	da = *(*int32)(unsafe.Add(a, uint32(u)+12))
	db = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+24))
	de = *(*int32)(unsafe.Add(a, uint32(u)+28))
	df = *(*int32)(unsafe.Add(a, uint32(u)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = c8
	ai = dg
	aT = c9
	aU = da
	v = db
	aV = dc
	aW = dd
	aX = de
	w = df
	goto o
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = q
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 36
	m.StepsLeft = b
	return 0
p:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	e = dn
	goto q
r:
	m.StepsLeft = b - 1
	dp = Fn4071(m, ai, 7, 16780132, 3249)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		g = d
		h = ai
		i = aT
		j = aU
		k = v
		l = aV
		n = aW
		o = aX
		p = w
		q = 0
		goto a
	}
	c = dp
	goto s
t:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = aY & 8192
	if bG != 0 {
		goto ax
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bH = ds
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&8192 != 0 {
		goto az
	}
	bK = c + 8
	dt = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = bK
	aZ = dt
aA:
	aj = base.B2i32(16 < bH+aZ)
	a0 = aY
	a1 = aZ
	a2 = bL
	x = bG
	goto u
ax:
	bH = int32(uint32(aY)>>15) & 127
	goto ay
az:
	bJ = int32(uint32(bI) >> 15)
	bL = bJ
	aZ = bJ & 127
	goto aA
v:
	if aj != 0 {
		cb = aj
		ap = a0
		cc = a1
		bk = a2
		goto P
	}
	dv = *(*int32)(unsafe.Add(a, _consts[26]))
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	R = dv
	E = dw
	J = 1
	A = 0
	goto w
x:
	bM = dx
	goto y
z:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 1) != 0 {
		goto aB
	}
	ba = R
aC:
	d6 = m.G1
	if d6 == 0 {
		F = ba
		an = E
		ao = J
		goto J
	}
	al = ba
	goto A
aB:
	bN = 0
	dz = m.G1
	if dz == 2 {
		goto aD
	}
	a3 = E
	a4 = R
	a5 = 8199
	a6 = 8
	bO = bN
aE:
	dJ = m.G1
	if dJ == 2 {
		goto aF
	}
	bP = bN
aG:
	dQ = m.G1
	if dQ == 0 {
		goto aH
	}
	a8 = a3
	a9 = bO
aI:
	dS = m.G1
	bT = 0
	if base.B2i32(dS == bT)|base.B2i32(bP == bT) != 0 {
		goto aJ
	}
	bV = a8
aK:
	dV = m.G1
	if dV == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bX = 1
	d5 = m.G1
	if d5 == bX {
		g = d
		h = R
		i = E
		j = J
		k = v
		l = A
		n = x
		o = c
		p = w
		q = bX
		goto a
	}
	ba = bW
	goto aC
aD:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 20
	dD = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	dF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(S)+16))
	a3 = dE
	a4 = dF
	a5 = dG
	a6 = dH
	bO = dI
	goto aE
aM:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ak
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a8
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a9
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 20
	bW = 0
	goto g
aF:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bP = dP
	goto aG
aH:
	a7 = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if a7 != 0 {
		goto aN
	}
	bR = a7
	bS = 0
aO:
	a8 = bR
	a9 = bS
	goto aI
aN:
	bQ = a7 + 12
	dR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = bQ
	bS = dR
	goto aO
aJ:
	ak = 0
	bU = 1
	m.StepsLeft = b - 1
	dT = Fn2660(m, a9, a4, a5, ak, ak, ak, bU, a6)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bU {
		goto aM
	}
	bV = dT
	goto aK
aL:
	bW = bV
	goto g
B:
	bY = 0
	d8 = m.G1
	if d8 == 2 {
		goto aP
	}
	bb = E
	bc = al
	bd = 7
	be = 20
	bZ = bY
aQ:
	ei = m.G1
	if ei == 2 {
		goto aR
	}
	b0 = bY
aS:
	ep = m.G1
	if ep == 0 {
		goto aT
	}
	bg = bb
	bh = bZ
aU:
	er = m.G1
	b4 = 0
	if base.B2i32(er == b4)|base.B2i32(b0 == b4) != 0 {
		goto aV
	}
	b6 = bg
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eE = m.G1
	if eE == 1 {
		g = d
		h = al
		i = E
		j = J
		k = v
		l = A
		n = x
		o = c
		p = w
		q = 2
		goto a
	}
	K = b7
	goto C
aP:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 20
	ec = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(U)))
	ee = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bb = ed
	bc = ee
	bd = ef
	be = eg
	bZ = eh
	goto aQ
aY:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = am
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bg
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bh
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	b7 = 0
	goto h
aR:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	b0 = eo
	goto aS
aT:
	bf = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	if bf != 0 {
		goto aZ
	}
	b2 = bf
	b3 = 0
a0:
	bg = b2
	bh = b3
	goto aU
aZ:
	b1 = bf + 12
	eq = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b1
	b3 = eq
	goto a0
aV:
	am = 0
	b5 = 1
	m.StepsLeft = b - 1
	es = Fn2660(m, bh, bc, bd, am, am, am, b5, be)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == b5 {
		goto aY
	}
	b6 = es
	goto aW
aX:
	b7 = b6
	goto h
D:
	b8 = K + 12
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	bi = b8
	goto E
F:
	m.StepsLeft = b - 1
	eH = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		g = d
		h = K
		i = bi
		j = J
		k = v
		l = A
		n = x
		o = c
		p = w
		q = 3
		goto a
	}
	bj = eH
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(K+8))) = 0
	b9 = K + 16
	*(*int32)(unsafe.Add(a, uint32(b9))) = bj
	ca = b9
	goto I
K:
	m.StepsLeft = b - 1
	Fn1532(m, F, d)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		g = d
		h = F
		i = an
		j = ao
		k = v
		l = A
		n = x
		o = c
		p = w
		q = 4
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn1532(m, F, c)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		g = d
		h = F
		i = an
		j = ao
		k = v
		l = A
		n = x
		o = c
		p = w
		q = 5
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return F
Q:
	if x != 0 {
		goto a1
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cd = eQ
a2:
	aq = cd
	bl = 0
	goto R
a1:
	cd = int32(uint32(ap)>>15) & 127
	goto a2
S:
	ar = 0
	eS = m.G1
	if eS == 2 {
		goto a3
	}
	W = aq
	ce = ar
	cf = ar
	cg = ar
a4:
	e1 = m.G1
	if e1 == 2 {
		goto a5
	}
	bm = ar
a6:
	e8 = m.G1
	if e8 == 0 {
		goto a7
	}
	at = ce
	au = cf
	bn = cg
a8:
	fb = m.G1
	ci = 0
	if base.B2i32(fb == ci)|base.B2i32(bm == ci) != 0 {
		goto a9
	}
	G = at
ba:
	fe = m.G1
	if fe == 0 {
		goto bb
	}
	bo = au
bc:
	ff = m.G1
	if ff == 0 {
		goto bd
	}
	bp = bo
be:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(bm == 1) != 0 {
		goto bf
	}
bg:
	fj = m.G1
	if fj == 0 {
		goto bh
	}
i:
	fl = m.G1
	if fl == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fv = m.G1
	if fv == 1 {
		g = d
		h = aq
		i = ap
		j = bl
		k = v
		l = bk
		n = x
		o = c
		p = w
		q = 6
		goto a
	}
	r = cn
	goto T
a3:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	eY = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	W = eX
	ce = e0
	cf = eY
	cg = eZ
	goto a4
k:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = cm
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(av))) = W
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bn
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	cn = 0
	goto j
a5:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bm = e7
	goto a6
a7:
	e9 = *(*int32)(unsafe.Add(a, _consts[27]))
	if 4 < uint32(W) {
		goto bj
	}
	ch = 48
bk:
	fa = *(*int32)(unsafe.Add(a, _consts[7]))
	at = fa
	au = e9
	bn = ch
	goto a8
bj:
	ch = 44
	goto bk
a9:
	m.StepsLeft = b - 1
	fc = Fn2662(m, at, au, 8, bn)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		ck = at
		cl = au
		cm = 0
		goto k
	}
	G = fc
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 2
	bo = base.B2i32(uint32(W) < 5)
	goto bc
bd:
	if bo != 0 {
		goto i
	}
	bp = G + 12
	goto be
bf:
	m.StepsLeft = b - 1
	fh = Fn5172(m, bp, 17839016, W)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fi = m.G1
	if fi == cj {
		ck = G
		cl = bp
		cm = cj
		goto k
	}
	goto bg
bh:
	fk = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = fk | 32768
	goto i
bi:
	cn = G
	goto j
U:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(r+4))) = co
	cp = co
	cq = d + 8
	L = d + 16
	goto V
X:
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	bq = ct & 8192
	N = ct
	goto Y
Z:
	if bq == 0 {
		goto bl
	}
	cv = base.B2i32(uint32(B) < uint32(int32(uint32(N)>>15)&127))
	if uint32(B) < uint32(int32(uint32(N)>>15)&127) {
		aE = X
		aF = B
		aG = H
		ad = aw
		aH = cv
		aI = H
		goto f
	}
	cw = H
	cx = cv
bm:
	cy = 0
	cz = c + 8
	cA = cy
	cB = cw
	cC = cy
	cD = cx
	O = c + 16
	goto aa
bl:
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	fz = base.B2i32(cu <= B)
	if cu <= B {
		cw = fz
		cx = N
		goto bm
	}
	fA = *(*int32)(unsafe.Add(a, uint32(L)))
	aE = X
	aF = B
	aG = fA
	ad = aw
	aH = N
	aI = H
	goto f
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	br = cG & 8192
	P = cG
	goto ad
ae:
	if br == 0 {
		goto bn
	}
	cI = base.B2i32(uint32(s) < uint32(int32(uint32(P)>>15)&127))
	if uint32(s) < uint32(int32(uint32(P)>>15)&127) {
		Q = C
		ax = C
		ay = cI
		goto e
	}
	cJ = C
	cK = cI
bo:
	bs = cJ
	bt = cK
	goto af
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	fD = base.B2i32(cH <= s)
	if cH <= s {
		cJ = fD
		cK = P
		goto bo
	}
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = C
	ax = fE
	ay = P
	goto e
ag:
	m.StepsLeft = b - 1
	fG = Fn2895(m, r)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		g = C
		h = s
		i = bs
		j = I
		k = bt
		l = O
		n = r
		o = c
		p = L
		q = 7
		goto a
	}
	bu = fG
	goto ah
ai:
	m.StepsLeft = b
	return bu
aj:
	fK = *(*int32)(unsafe.Add(a, uint32(ax+I)))
	f = fK
	goto ak
al:
	cL = 0
	fM = m.G1
	if fM == 2 {
		goto bp
	}
	D = r
	az = f
	aA = 1089
	aB = f
	cM = cL
bq:
	fW = m.G1
	if fW == 2 {
		goto br
	}
	aC = cL
bs:
	f3 = m.G1
	if f3 == 0 {
		goto bt
	}
	Z = cM
bu:
	f5 = m.G1
	if Z != 0 {
		goto bv
	}
	cN = 1
bw:
	if cN != 0 {
		goto bx
	}
	bv = Z
by:
	gd = m.G1
	if gd != 0 {
		goto bz
	}
	bw = D + 12
bA:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aC == 2) != 0 {
		goto bB
	}
	cR = bv
bC:
	cS = cR
bD:
	gh = m.G1
	if gh == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gs = m.G1
	if gs == 1 {
		g = Q
		h = s
		i = f
		j = I
		k = ay
		l = O
		n = r
		o = c
		p = L
		q = 8
		goto a
	}
	aD = cT
	goto am
bp:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 20
	fQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	D = fR
	az = fV
	aA = fS
	aB = fT
	cM = fU
	goto bq
d:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = bz
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = by
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 20
	cT = 0
	goto l
br:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	aC = f2
	goto bs
bt:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	Z = f4 & 128
	goto bu
bv:
	cN = f5
	goto bw
bx:
	f6 = m.G1
	cO = 0
	if base.B2i32(f6 == cO)|base.B2i32(aC == cO) != 0 {
		goto bF
	}
	aa = Z
bG:
	f9 = m.G1
	if base.B2i32(f9 == 0)&base.B2i32(aa != -1) != 0 {
		cS = aa
		goto bD
	}
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aC == 1) != 0 {
		goto bH
	}
	cQ = aa
bI:
	bv = cQ
	goto by
bF:
	m.StepsLeft = b - 1
	f7 = Fn2862(m, D, az, aA, aB)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bx = D
		by = Z
		bz = 0
		goto d
	}
	aa = f7
	goto bG
bH:
	m.StepsLeft = b - 1
	gb = Fn2860(m, D)
	a = m.M
	b = m.StepsLeft
	cP = 1
	gc = m.G1
	if gc == cP {
		bx = D
		by = aa
		bz = cP
		goto d
	}
	cQ = gb
	goto bI
bz:
	bw = D
	goto bA
bB:
	m.StepsLeft = b - 1
	gf = Fn5194(m, bw, az, aA, aB)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		bx = bw
		by = bv
		bz = 2
		goto d
	}
	cR = gf
	goto bC
bE:
	cT = cS
	goto l
an:
	if aD != 0 {
		ac = aD
		goto c
	}
	gu = base.B2i32(f == 0)
	if f == 0 {
		ac = gu
		goto c
	}
	bA = f & 3
	if bA != 0 {
		ac = bA
		goto c
	}
	bB = bA
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2721(m, r, f)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = Q
		h = s
		i = f
		j = I
		k = bB
		l = O
		n = r
		o = c
		p = L
		q = 9
		goto a
	}
	goto aq
ar:
	C = Q
	s = s + 1
	cE = f
	I = I + 4
	cF = ac
	goto ab
as:
	gz = *(*int32)(unsafe.Add(a, uint32(aG+ad)))
	ae = gz
	goto at
au:
	cU = 0
	gB = m.G1
	if gB == 2 {
		goto bJ
	}
	t = r
	aK = ae
	bC = ae
	cV = cU
bK:
	gK = m.G1
	if gK == 2 {
		goto bL
	}
	af = cU
bM:
	gR = m.G1
	if gR == 0 {
		goto bN
	}
	aM = bC
	ag = cV
bO:
	gU = m.G1
	if gU == 0 {
		goto bP
	}
	aN = aM
bQ:
	gV = m.G1
	cW = 0
	if base.B2i32(gV == cW)|base.B2i32(af == cW) != 0 {
		goto bR
	}
	ah = aN
bS:
	gY = m.G1
	if base.B2i32(gY == 0)&base.B2i32(ah != -1) != 0 {
		c0 = ah
		goto bT
	}
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(af == 1) != 0 {
		goto bU
	}
	cY = ah
bV:
	bD = cY
bW:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(af == 2) != 0 {
		goto bX
	}
	bE = t
bY:
	g5 = m.G1
	if g5 != 0 {
		goto bZ
	}
	aO = ag + 8
b0:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(af == 3) != 0 {
		goto b1
	}
	cZ = aO
b2:
	c0 = cZ
bT:
	g9 = m.G1
	if g9 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hj = m.G1
	if hj == 1 {
		g = aE
		h = aF
		i = ae
		j = ad
		k = aH
		l = aI
		n = r
		o = c
		p = L
		q = 10
		goto a
	}
	c2 = c1
	goto av
bJ:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gH = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	t = gG
	aK = gJ
	bC = gH
	cV = gI
	goto bK
b:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = aR
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aP
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ag
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 16
	c1 = 0
	goto m
bL:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	af = gQ
	goto bM
bN:
	gS = m.G0
	aL = gS - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = t
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	aM = gT & 128
	ag = aL
	goto bO
bP:
	if aM != 0 {
		bD = aM
		goto bW
	}
	aN = ag + 8
	goto bQ
bR:
	m.StepsLeft = b - 1
	gW = Fn2862(m, t, aK, 1909, aN)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		aP = t
		aQ = aN
		aR = 0
		goto b
	}
	ah = gW
	goto bS
bU:
	m.StepsLeft = b - 1
	g0 = Fn2860(m, t)
	a = m.M
	b = m.StepsLeft
	cX = 1
	g1 = m.G1
	if g1 == cX {
		aP = t
		aQ = ah
		aR = cX
		goto b
	}
	cY = g0
	goto bV
bX:
	m.StepsLeft = b - 1
	g3 = Fn2860(m, t)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		aP = t
		aQ = bD
		aR = 2
		goto b
	}
	bE = g3
	goto bY
bZ:
	aO = bD
	goto b0
b1:
	m.StepsLeft = b - 1
	g7 = Fn5194(m, bE, aK, 1909, aO)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		aP = bE
		aQ = aO
		aR = 3
		goto b
	}
	cZ = g7
	goto b2
b3:
	m.G0 = ag + 16
	c1 = c0
	goto m
aw:
	X = aE
	B = aF + 1
	cr = c2
	aw = ad + 4
	cs = aH
	H = aI
	goto W
}
func Fn1630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bO, bP, bQ, bR, bS, G, bT, bU, bV, bW, bX, k, c, aR, al int32
	var aS, bY, bZ, b0, b1, b2, b3, b4, p, b5, b6, aT, S, t, b7, b8 int32
	var b9, T, U, ca, aU, aV, cb, cc, cd, ce, cf, H, cg, ch, ci, cj int32
	var ck, am, an, ao, ap, aW, cl, cm, cn, co, cp, cq, cr, aX, cs, aq int32
	var aY, ct, aZ, a0, ar, as, cu, a1, V, a2, cv, cw, a3, cx, cy, cz int32
	var cA, cB, cC, cD, I, cE, cF, cG, a4, cH, d, cI, cJ, a5, at, cK int32
	var a6, cL, cM, au, a7, a8, av, a9, cN, ba, W, cO, bb, J, K, cP int32
	var cQ, bc, aw, q, ax, cR, X, C, cS, cT, cU, bd, e, Y, cV, be int32
	var l, cW, bf, cX, bg, cY, bh, ay, L, az, u, cZ, bi, aA, c0, i int32
	var bj, bk, bl, bm, aB, aC, aD, Z, aE, c1, c2, g, r, h, s, c3 int32
	var bn, aa, f, c4, bo, N, c5, bp, c6, bq, c7, br, aF, O, aG, v int32
	var c8, bs, aH, c9, D, bt, bu, bv, bw, aI, aJ, ab, da, db, n, o int32
	var j, dc, bx, dd, de, df, dg, dh, by, di, dj, ac, bz, dk, dl, dm int32
	var dn, do, dp, dq, bA, dr, ds, ad, ae, dt, bB, du, dv, bC, dw, dx int32
	var dy, dz, dA, dB, dC, bD, dD, dE, dF, bE, dG, aK, dH, P, E, af int32
	var ag, dI, bF, dJ, dK, dL, dM, dN, ah, dO, dP, dQ, dR, aL, aM, aN int32
	var bG, dS, dT, dU, dV, dW, dX, dY, aO, dZ, d0, F, ai, aj, w, d1 int32
	var bH, d2, d3, d4, d5, aP, d6, aQ, d7, d8, bI, d9, bJ, bK, ea, eb int32
	var ec, ed, ee, ef, ak, eg, eh, ei, bL, ej, bM, bN, ek, x, y, z int32
	var A, B, el, em, en, eo, ep, eq, Q, er, es, et int32
	R = 0
	bO = m.G1
	if bO == 2 {
		goto l
	}
	k = l0
	c = l1
	aR = R
	al = R
	aS = R
m:
	bY = m.G1
	if bY == 2 {
		goto n
	}
	p = R
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	S = aR
	t = aS
q:
	b7 = m.G1
	if b7 == 0 {
		goto r
	}
	T = S
	U = al
s:
	ca = m.G1
	aU = 0
	if base.B2i32(ca == aU)|base.B2i32(p == aU) != 0 {
		goto t
	}
	d = T
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	at = U
w:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	J = d
	K = at
A:
	cP = m.G1
	if cP == 0 {
		goto B
	}
	bc = J
C:
	aw = c
	q = bc
	ax = K
g:
	cR = m.G1
	if cR == 0 {
		goto D
	}
	X = aw
	C = ax
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
G:
	cU = m.G1
	if cU == 0 {
		goto H
	}
	e = k
	Y = X
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	aD = Y
	Z = q
	aE = C
K:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(p == 3) != 0 {
		goto L
	}
M:
	g = e
	r = aD
	h = Z
	s = aE
a:
	c3 = m.G1
	if c3 == 0 {
		goto N
	}
	aa = r
	f = s
O:
	c4 = m.G1
	if c4 == 0 {
		goto P
	}
	aJ = aa
	ab = h
Q:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(p == 4) != 0 {
		goto R
	}
S:
	n = aJ
	o = ab
	j = f
b:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 5) != 0 {
		goto T
	}
	aK = n
U:
	dH = m.G1
	if dH == 0 {
		bN = aK
		goto V
	}
	P = g
	E = aK
	af = o
	ag = j
d:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(p == 6) != 0 {
		goto W
	}
	bM = E
X:
	bN = bM
V:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	bU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k = bT
	c = bX
	aR = bU
	al = bV
	aS = bW
	goto m
c:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = B
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = t
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 20
	m.StepsLeft = b
	return 0
n:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	p = b4
	goto o
p:
	b6 = m.G0
	aT = b6 - 16
	m.G0 = aT
	S = base.B2i32(c&1 == 0)
	t = aT
	goto q
r:
	if S != 0 {
		J = S
		K = al
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[8]))
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	T = b9
	U = b8
	goto s
t:
	aV = 0
	cb = m.G1
	if cb == 2 {
		goto Z
	}
	am = T
	an = U
	ao = 10
	ap = 20
	aW = aV
aa:
	cl = m.G1
	if cl == 2 {
		goto ab
	}
	aX = aV
ac:
	cs = m.G1
	if cs == 0 {
		goto ad
	}
	ar = am
	as = aW
ae:
	cu = m.G1
	a1 = 0
	if base.B2i32(cu == a1)|base.B2i32(aX == a1) != 0 {
		goto af
	}
	a3 = ar
ag:
	cx = m.G1
	if cx == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cH = m.G1
	if cH == 1 {
		x = k
		y = c
		z = T
		A = U
		B = 0
		goto c
	}
	d = a4
	goto u
Z:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(H)+16))
	am = cg
	an = ch
	ao = ci
	ap = cj
	aW = ck
	goto aa
ai:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = V
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = as
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a4 = 0
	goto h
ab:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aX = cr
	goto ac
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if aq != 0 {
		goto aj
	}
	aZ = aq
	a0 = 0
ak:
	ar = aZ
	as = a0
	goto ae
aj:
	aY = aq + 12
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = aY
	a0 = ct
	goto ak
af:
	V = 0
	a2 = 1
	m.StepsLeft = b - 1
	cv = Fn2660(m, as, an, ao, V, V, V, a2, ap)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == a2 {
		goto ai
	}
	a3 = cv
	goto ag
ah:
	a4 = a3
	goto h
v:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = cJ&-253953 | 57344
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	at = a5
	goto w
x:
	m.StepsLeft = b - 1
	Fn6011(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cL = m.G1
	if cL == a6 {
		x = k
		y = c
		z = d
		A = at
		B = a6
		goto c
	}
	goto y
z:
	au = c >> 1
	a7 = c >> 31
	a8 = au ^ a7 - a7
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&16384 != 0 {
		goto al
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = a8
	ba = 1
	W = av
am:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ba
	cO = base.B2i32(0 <= au)
	if 0 <= au {
		aw = cO
		q = d
		ax = W
		goto g
	}
	bb = W & -8193
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	aw = bb
	q = d
	ax = W
	goto g
al:
	a9 = av&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	ba = a8
	W = a9
	goto am
B:
	if c == 0 {
		P = k
		E = c
		af = J
		ag = K
		goto d
	}
	if c&2 != 0 {
		P = k
		E = c
		af = J
		ag = K
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cQ&31 != 10 {
		P = k
		E = c
		af = J
		ag = K
		goto d
	}
	bc = c
	goto C
D:
	X = t + 12
	C = t + 8
	goto E
F:
	m.StepsLeft = b - 1
	Fn1627(m, k, q, X, C)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		x = k
		y = X
		z = q
		A = C
		B = 2
		goto c
	}
	goto G
H:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e = bd
	Y = base.B2i32(bd == 0)
	goto I
J:
	if Y != 0 {
		g = e
		r = Y
		h = q
		s = C
		goto a
	}
	be = e & 3
	if be != 0 {
		g = e
		r = be
		h = q
		s = C
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	cW = base.B2i32(l&31 != 10)
	if l&31 != 10 {
		g = e
		r = cW
		h = q
		s = l
		goto a
	}
	if l&16384 != 0 {
		goto an
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bg = e + 8
	cY = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = bg
	ay = cX
	L = cY
ao:
	if L == 0 {
		goto ap
	}
	az = ay + L<<2 - 4
	u = L
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if cZ != 0 {
		goto ar
	}
	bi = az - 4
	aA = u - 1
	if aA != 0 {
		az = bi
		u = aA
		goto aq
	}
	g = 1
	r = bi
	h = aA
	s = l
	goto a
an:
	bf = int32(uint32(l) >> 15)
	bh = bf
	ay = e + 8
	L = bf & 7
	goto ao
ap:
	g = 1
	r = bh
	h = L
	s = l
	goto a
ar:
	c0 = base.B2i32(u != 1)
	if u != 1 {
		aB = c0
		aC = l
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	if l&8192 != 0 {
		goto as
	}
	bl = base.B2i32(1073741824 < uint32(i))
	if 1073741824 < uint32(i) {
		aB = i
		aC = bl
		goto e
	}
	bm = 1
	g = bm - i<<(uint(bm)%32)
	r = i
	h = u
	s = bl
	goto a
e:
	aD = aB
	Z = u
	aE = aC
	goto K
as:
	bj = base.B2i32(1073741823 < uint32(i))
	if 1073741823 < uint32(i) {
		aB = i
		aC = bj
		goto e
	}
	bk = 1
	g = i<<(uint(bk)%32) | bk
	r = i
	h = u
	s = bj
	goto a
L:
	m.StepsLeft = b - 1
	Fn1568(m, e, Z)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		x = e
		y = aD
		z = Z
		A = aE
		B = 3
		goto c
	}
	goto M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aa = base.B2i32(bn == 0)
	f = bn
	goto O
P:
	if aa != 0 {
		n = aa
		o = h
		j = f
		goto b
	}
	bo = f & 3
	if bo != 0 {
		n = bo
		o = h
		j = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	c5 = base.B2i32(N&31 != 10)
	if N&31 != 10 {
		n = c5
		o = h
		j = f
		goto b
	}
	if N&16384 != 0 {
		goto at
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bq = f + 8
	c7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = bq
	aF = c6
	O = c7
au:
	if O == 0 {
		goto av
	}
	aG = aF + O<<2 - 4
	v = O
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c8 != 0 {
		goto ax
	}
	bs = aG - 4
	aH = v - 1
	if aH != 0 {
		aG = bs
		v = aH
		goto aw
	}
	n = bs
	o = aH
	j = 1
	goto b
at:
	bp = int32(uint32(N) >> 15)
	br = bp
	aF = f + 8
	O = bp & 7
	goto au
av:
	n = br
	o = O
	j = 1
	goto b
ax:
	c9 = base.B2i32(v != 1)
	if v != 1 {
		aI = c9
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(aF)))
	if N&8192 != 0 {
		goto ay
	}
	if 1073741824 < uint32(D) {
		aI = D
		goto f
	}
	bv = 1
	bw = D << (uint(bv) % 32)
	n = bw
	o = v
	j = bv - bw
	goto b
f:
	aJ = aI
	ab = v
	goto Q
ay:
	if 1073741823 < uint32(D) {
		aI = D
		goto f
	}
	bt = 1
	bu = D << (uint(bt) % 32)
	n = bu
	o = v
	j = bu | bt
	goto b
R:
	m.StepsLeft = b - 1
	Fn1568(m, f, ab)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		x = g
		y = aJ
		z = ab
		A = f
		B = 4
		goto c
	}
	goto S
T:
	bx = 0
	dd = m.G1
	if dd == 2 {
		goto az
	}
	ac = j
	bz = bx
aA:
	dk = m.G1
	if dk == 2 {
		goto aB
	}
	bA = bx
aC:
	dr = m.G1
	if dr == 0 {
		goto aD
	}
	ae = bz
aE:
	dt = m.G1
	bB = 0
	if base.B2i32(dt == bB)|base.B2i32(bA == bB) != 0 {
		goto aF
	}
	bC = ac
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		x = g
		y = n
		z = o
		A = j
		B = 5
		goto c
	}
	aK = bE
	goto U
az:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(by)))
	dj = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ac = di
	bz = dj
	goto aA
aI:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ac
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ae
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bE = 0
	goto i
aB:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bA = dq
	goto aC
aD:
	ds = m.G0
	ad = ds - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = g
	ae = ad
	goto aE
aF:
	m.StepsLeft = b - 1
	du = Fn1388(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aI
	}
	bC = du
	goto aG
aH:
	m.G0 = ae + 16
	bE = bC
	goto i
W:
	bF = 0
	dJ = m.G1
	if dJ == 2 {
		goto aJ
	}
	aL = P
	aM = E
	aN = 3585
	bG = bF
aK:
	dS = m.G1
	if dS == 2 {
		goto aL
	}
	aO = bF
aM:
	dZ = m.G1
	if dZ == 0 {
		goto aN
	}
	ai = aL
	aj = aM
	w = bG
aO:
	d1 = m.G1
	bH = 0
	if base.B2i32(d1 == bH)|base.B2i32(aO == bH) != 0 {
		goto aP
	}
aQ:
	d3 = m.G1
	if d3 == 0 {
		goto aR
	}
	aP = ai
aS:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aO == 1) != 0 {
		goto aT
	}
	bI = aj
aU:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ej = m.G1
	if ej == 1 {
		x = P
		y = E
		z = af
		A = ag
		B = 6
		goto c
	}
	bM = bL
	goto X
aJ:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	dP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aL = dO
	aM = dP
	aN = dQ
	bG = dR
	goto aK
k:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bK
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = w
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	bL = 0
	goto j
aL:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aO = dY
	goto aM
aN:
	d0 = m.G0
	F = d0 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aL
	ai = F + 12
	aj = F + 8
	w = F
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3863(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bJ = ai
		bK = 0
		goto k
	}
	goto aQ
aR:
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aP = d5
	goto aS
aT:
	aQ = 1
	m.StepsLeft = b - 1
	d7 = Fn6295(m, aP, aN, aQ, w)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == aQ {
		bJ = aP
		bK = aQ
		goto k
	}
	bI = d7
	goto aU
aV:
	m.G0 = w + 16
	bL = bI
	goto j
Y:
	m.G0 = t + 16
	m.StepsLeft = b
	return bN
}
func Fn1647(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b0, b1, b2, b3, b4, i, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var p, af, aT, ag, ah, aU, ai, aj, ak, ce, cf, cg, ch, ci, cj, ck int32
	var y, cl, aV, aW, al, c, cm, aX, am, cn, co, cp, cq, cr, an, cs int32
	var ct, cu, f, aY, aZ, cv, cw, cx, cy, cz, cA, cB, ao, cC, cD, cE int32
	var a0, cF, ap, aq, cG, a1, cH, cI, q, cJ, cK, cL, cM, a2, cN, cO int32
	var a3, a4, cP, cQ, cR, cS, cT, cU, ar, cV, cW, cX, W, cY, j, cZ int32
	var a5, a6, c0, c1, as, a7, z, at, v, au, c2, a8, av, a9, c3, ba int32
	var bb, bc, aw, ax, bd, be, r, c4, bf, c5, ay, bg, bh, c6, X, F int32
	var Y, w, s, A, c7, bi, c8, az, c9, da, db, dc, dd, aA, de, df int32
	var dg, g, bj, bk, dh, di, dj, dk, dl, dm, dn, aB, do, dp, dq, bl int32
	var dr, aC, aD, ds, bm, dt, du, t, dv, dw, dx, dy, bn, dz, dA, bo int32
	var bp, dB, dC, dD, dE, dF, dG, aE, dH, dI, dJ, Z, bq, dK, k, dL int32
	var br, bs, dM, dN, aF, bt, aa, bu, u, bv, dO, aG, ab, dP, aH, B int32
	var l, dQ, G, bw, bx, by, bz, bA, bB, bC, bD, bE, H, x, C, D int32
	var d, n, dR, ac, dS, aI, bF, dT, dU, ad, I, E, dV, bG, dW, dX int32
	var dY, dZ, d0, J, d1, d2, d3, d4, d5, aJ, aK, aL, aM, bH, d6, d7 int32
	var d8, d9, ea, eb, ec, bI, ed, aN, bJ, ee, bK, bL, aO, aP, ef, bM int32
	var ae, bN, eg, eh, bO, ei, ej, ek, el, em, en, eo, K, ep, eq, er int32
	var bP, es, e, et, eu, bQ, aQ, ev, ew, ex, bR, ey, bS, bT, aR, bU int32
	var bV, ez, aS, eA, bW, eB, eC, bX, L, eD, N, O, P, Q, R, S int32
	var T, U, V, eE, eF, eG, eH, eI, eJ, o, eK, eL, eM int32
	var bY, bZ int64
	h = 0
	b0 = m.G1
	if b0 == 2 {
		goto n
	}
	p = l0
	af = h
	aT = h
	ag = h
	ah = h
	aU = h
	ai = h
	aj = h
	ak = h
o:
	ce = m.G1
	if ce == 2 {
		goto p
	}
	y = h
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	al = aT
	c = aU
s:
	cm = m.G1
	aX = 0
	if base.B2i32(cm == aX)|base.B2i32(y == aX) != 0 {
		goto t
	}
	j = af
u:
	cZ = m.G1
	if cZ == 0 {
		goto v
	}
	bc = j
	aw = al
	ax = ag
	bd = ah
	be = ai
	r = aj
w:
	c4 = m.G1
	if c4 == 0 {
		goto x
	}
	X = bc
	F = aw
	Y = ax
	w = bd
	s = be
	A = ak
y:
	c7 = m.G1
	if F != 0 {
		goto z
	}
	bi = 1
A:
	if bi == 0 {
		H = p
		x = X
		C = F
		D = Y
		d = w
		n = s
		goto b
	}
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(y == 1) != 0 {
		goto B
	}
	k = X
C:
	dL = m.G1
	if dL == 0 {
		goto D
	}
	bz = p
	bA = k
	bB = F
	bC = Y
	bD = w
	bE = s
E:
	H = bz
	x = bA
	C = bB
	D = bC
	d = bD
	n = bE
b:
	dR = m.G1
	if dR != 0 {
		goto F
	}
	ac = base.B2i32(536870911 < uint32(d))
G:
	dS = m.G1
	if dS == 0 {
		goto H
	}
	ad = ac
	I = C
	E = D
I:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(y == 2) != 0 {
		goto J
	}
	e = x
K:
	et = m.G1
	if et == 0 {
		goto L
	}
	aQ = ad
M:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(y == 3) != 0 {
		goto N
	}
O:
	ex = m.G1
	if ex == 0 {
		goto P
	}
	bT = aQ
	aR = e
	bU = I
	bV = E
Q:
	ez = m.G1
	if ez == 0 {
		goto R
	}
	aS = bT
S:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(y == 4) != 0 {
		goto T
	}
	bX = aR
U:
	L = bX
c:
	eD = m.G1
	if eD == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 36
	b4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = b5
	af = cd
	aT = b6
	ag = b7
	ah = b8
	aU = b9
	ai = ca
	aj = cb
	ak = cc
	goto o
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = V
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = U
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 36
	m.StepsLeft = b
	return 0
p:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	y = ck
	goto q
r:
	aV = m.G0
	aW = aV - 16
	m.G0 = aW
	al = aV
	c = aW
	goto s
t:
	am = 0
	cn = m.G1
	if cn == 2 {
		goto W
	}
	f = p
	aY = am
	aZ = am
X:
	cv = m.G1
	if cv == 2 {
		goto Y
	}
	ao = am
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	ap = aY
	aq = aZ
ab:
	cG = m.G1
	a1 = 0
	if base.B2i32(cG == a1)|base.B2i32(ao == a1) != 0 {
		goto ac
	}
	q = ap
ad:
	cJ = m.G1
	if cJ == 0 {
		goto ae
	}
af:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ao == 1) != 0 {
		goto ag
	}
ah:
	cO = m.G1
	if cO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		N = p
		O = af
		P = al
		Q = ag
		R = ah
		S = ai
		T = aj
		U = ak
		V = 0
		goto a
	}
	j = W
	goto u
W:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(an)))
	ct = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(an)+4))
	f = cs
	aY = cu
	aZ = ct
	goto X
j:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a4
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = f
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	W = 0
	goto d
Y:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ao = cB
	goto Z
aa:
	if f&1 != 0 {
		goto aj
	}
	if f == 0 {
		goto f
	}
	if f&2 != 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD&31 != 10 {
		goto f
	}
	W = f
	goto d
aj:
	W = f
	goto d
f:
	cE = *(*int32)(unsafe.Add(a, _consts[7]))
	a0 = cE + 8
	cF = *(*int32)(unsafe.Add(a, uint32(a0)))
	ap = a0
	aq = cF
	goto ab
ac:
	m.StepsLeft = b - 1
	cH = Fn4069(m, f, 16815153, 3233, -1)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		a3 = ap
		a4 = 0
		goto j
	}
	q = cH
	goto ad
ae:
	if q&1 == 0 {
		goto ak
	}
al:
	cL = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cL+8))) = aq
	W = q
	goto d
g:
	goto af
ak:
	if q == 0 {
		goto g
	}
	if q&2 != 0 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if cK&31 != 10 {
		goto g
	}
	goto al
ag:
	m.StepsLeft = b - 1
	Fn4070(m, f, 16815153, 16786030, q)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cN = m.G1
	if cN == a2 {
		a3 = q
		a4 = a2
		goto j
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if j&1 != 0 {
		goto am
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6&16384 == 0 {
		goto an
	}
	as = j + 8
	a7 = int32(uint32(a6)>>15) & 7
ao:
	z = as
	at = a7<<2 + as
ap:
	v = at
	au = z - at
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = base.B2i32(uint32(v) <= uint32(z))
	if uint32(v) <= uint32(z) {
		ba = v
		bb = c2
		goto ar
	}
	a8 = 4
	av = v - a8
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	c3 = base.B2i32(a9 == 0)
	if a9 == 0 {
		v = av
		au = au + a8
		goto aq
	}
	ba = av
	bb = c3
ar:
	bc = ba
	aw = base.B2i32(v != z)
	ax = v
	bd = z
	be = bb
	r = au
	goto w
am:
	a5 = j >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j>>1 ^ a5 - a5
	z = c + 8
	at = c + 12
	goto ap
an:
	c0 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c1 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	as = c0
	a7 = c1
	goto ao
x:
	if aw == 0 {
		goto as
	}
	bf = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	ay = base.I32_clz(c5)
	bg = int32(uint32(ay) >> 3)
	bh = 0 - bg
	if r == bh {
		L = bf
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	X = bf
	F = c6 & 32
	Y = ay
	w = bh - r
	s = ay & 7
	A = bg
	goto y
as:
	L = 1
	goto c
z:
	bi = c7
	goto A
B:
	az = 0
	c9 = m.G1
	if c9 == 2 {
		goto at
	}
	g = p
	bj = az
	bk = az
au:
	dh = m.G1
	if dh == 2 {
		goto av
	}
	aB = az
aw:
	do = m.G1
	if do == 0 {
		goto ax
	}
	aC = bj
	aD = bk
ay:
	ds = m.G1
	bm = 0
	if base.B2i32(ds == bm)|base.B2i32(aB == bm) != 0 {
		goto az
	}
	t = aC
aA:
	dv = m.G1
	if dv == 0 {
		goto aB
	}
aC:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aB == 1) != 0 {
		goto aD
	}
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = 1
	dK = m.G1
	if dK == bq {
		N = p
		O = X
		P = F
		Q = Y
		R = w
		S = s
		T = r
		U = A
		V = bq
		goto a
	}
	k = Z
	goto C
at:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	df = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	g = de
	bj = dg
	bk = df
	goto au
k:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bp
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = g
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	Z = 0
	goto e
av:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aB = dn
	goto aw
ax:
	if g&1 != 0 {
		goto aG
	}
	if g == 0 {
		goto h
	}
	if g&2 != 0 {
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if dp&31 != 10 {
		goto h
	}
	Z = g
	goto e
aG:
	Z = g
	goto e
h:
	dq = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = dq + 8
	dr = *(*int32)(unsafe.Add(a, uint32(bl)))
	aC = bl
	aD = dr
	goto ay
az:
	m.StepsLeft = b - 1
	dt = Fn4069(m, g, 16815153, 3233, -1)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bo = aC
		bp = 0
		goto k
	}
	t = dt
	goto aA
aB:
	if t&1 == 0 {
		goto aH
	}
aI:
	dx = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dx+8))) = aD
	Z = t
	goto e
i:
	goto aC
aH:
	if t == 0 {
		goto i
	}
	if t&2 != 0 {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if dw&31 != 10 {
		goto i
	}
	goto aI
aD:
	m.StepsLeft = b - 1
	Fn4070(m, g, 16815153, 16786030, t)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dz = m.G1
	if dz == bn {
		bo = t
		bp = bn
		goto k
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if k&1 != 0 {
		goto aJ
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if bs&16384 == 0 {
		goto aK
	}
	aF = k + 8
	bt = int32(uint32(bs)>>15) & 7
aL:
	aa = aF
	bu = bt<<2 + aF
aM:
	u = bu - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u+4) <= uint32(aa) {
		B = u
		l = aa
		goto l
	}
	bv = u - 4
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if dO == 0 {
		u = bv
		goto aN
	}
	aG = bv + 8
	ab = aa
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dP != 0 {
		B = aG
		l = ab
		goto l
	}
	aH = ab + 4
	if uint32(aH) < uint32(aG) {
		ab = aH
		goto aO
	}
	B = aG
	l = aH
l:
	dQ = base.B2i32(u != l)
	if u != l {
		H = dQ
		x = u
		C = B
		D = l
		d = w
		n = s
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	bw = (G - 1) & G
	if bw != 0 {
		H = bw
		x = G
		C = B
		D = l
		d = w
		n = s
		goto b
	}
	bx = base.B2i32(s == 7)
	if bx == 0 {
		goto aP
	}
	by = r ^ -1
	bz = by
	bA = G
	bB = B
	bC = l
	bD = by - A
	bE = 0
	goto E
aJ:
	br = k >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k>>1 ^ br - br
	aa = c + 8
	bu = c + 12
	goto aM
aK:
	dM = *(*int32)(unsafe.Add(a, uint32(k+12)))
	dN = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aF = dM
	bt = dN
	goto aL
aP:
	H = bx
	x = G
	C = B
	D = l
	d = w
	n = s + 1
	goto b
F:
	ac = H
	goto G
H:
	if ac != 0 {
		bT = ac
		aR = x
		bU = C
		bV = D
		goto Q
	}
	aI = d<<3 - n
	if !(uint32(aI) <= 1073741823) {
		dT = *(*int32)(unsafe.Add(a, _consts[7]))
		dU = *(*int32)(unsafe.Add(a, _consts[8]))
		ad = dU
		I = dT
		E = aI
		goto I
	}
	bF = 1
	L = aI<<(uint(bF)%32) | bF
	goto c
J:
	bG = 0
	dW = m.G1
	if dW == 2 {
		goto aQ
	}
	aJ = I
	aK = ad
	aL = 10
	aM = 20
	bH = bG
aR:
	d6 = m.G1
	if d6 == 2 {
		goto aS
	}
	bI = bG
aT:
	ed = m.G1
	if ed == 0 {
		goto aU
	}
	aO = aJ
	aP = bH
aV:
	ef = m.G1
	bM = 0
	if base.B2i32(ef == bM)|base.B2i32(bI == bM) != 0 {
		goto aW
	}
	bO = aO
aX:
	ei = m.G1
	if ei == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	es = m.G1
	if es == 1 {
		N = ad
		O = x
		P = I
		Q = E
		R = d
		S = n
		T = r
		U = A
		V = 2
		goto a
	}
	e = bP
	goto K
aQ:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 20
	d0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aJ = d1
	aK = d2
	aL = d3
	aM = d4
	bH = d5
	goto aR
aZ:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ae
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	bP = 0
	goto m
aS:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bI = ec
	goto aT
aU:
	aN = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if aN != 0 {
		goto a0
	}
	bK = aN
	bL = 0
a1:
	aO = bK
	aP = bL
	goto aV
a0:
	bJ = aN + 12
	ee = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = bJ
	bL = ee
	goto a1
aW:
	ae = 0
	bN = 1
	m.StepsLeft = b - 1
	eg = Fn2660(m, aP, aK, aL, ae, ae, ae, bN, aM)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == bN {
		goto aZ
	}
	bO = eg
	goto aX
aY:
	bP = bO
	goto m
L:
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = eu&-253953 | 57344
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	aQ = bQ
	goto M
N:
	m.StepsLeft = b - 1
	Fn6011(m, e)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		N = aQ
		O = e
		P = I
		Q = E
		R = d
		S = n
		T = r
		U = A
		V = 3
		goto a
	}
	goto O
P:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR&16384 != 0 {
		goto a2
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = E
	bS = 1
a3:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bS
	L = e
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(e))) = bR&-229377 | 32768
	bS = E
	goto a3
R:
	bY = base.I64_extend_i32_u(d) << 3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bY
	bZ = bY&4294967288 - base.I64_extend_i32_u(n)
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bZ)
	if 4294967296 <= uint64(bZ) {
		goto a4
	}
a5:
	aS = c + 8
	goto S
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32(d)>>29) - 1
	goto a5
T:
	bW = 4
	m.StepsLeft = b - 1
	eB = Fn1582(m, aS, 2, bW, 0, 66)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		N = aS
		O = aR
		P = bU
		Q = bV
		R = d
		S = n
		T = r
		U = A
		V = bW
		goto a
	}
	bX = eB
	goto U
V:
	m.G0 = c + 16
	m.StepsLeft = b
	return L
}
func Fn1827(m *base.Module, l0 int32, l1 int32) {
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
	aV = *(*int32)(unsafe.Add(a, _consts[28]))
	aW = aV
	o = h + aV
	goto n
p:
	ck = 18760052
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	v = i * o
	ab = ck
	goto q
r:
	m.StepsLeft = b - 1
	cm = Fn7111(m, v, 3, 131106, -1, 0)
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
	cu = *(*int32)(unsafe.Add(a, _consts[30]))
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	cv = *(*int32)(unsafe.Add(a, _consts[31]))
	if cv != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 18760132
O:
	if uint32(a8) <= 76 {
		goto P
	}
	a9 = 0
Q:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[32]))))
	ba = cw + 18537440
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
	Fn2311(m, H, 16806775, c)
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
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+552)))
	x = cU
	goto Y
Z:
	m.StepsLeft = b - 1
	cW = Fn2652(m, x, r)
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
	Fn2697(m)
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
	Fn2653(m)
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
	dg = *(*int32)(unsafe.Add(a, _consts[33]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Fn5658(m, R+12)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(c+28) < uint32(dq) {
		goto au
	}
	aC = -1
av:
	*(*int32)(unsafe.Add(a, _consts[33])) = aC
	m.G0 = R + 16
	bE = *(*int32)(unsafe.Add(a, _consts[28]))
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
	bI = *(*int32)(unsafe.Add(a, _consts[33]))
	if bI != 0 {
		aF = bI
		goto e
	}
	dr = m.G0
	S = dr - 16
	m.G0 = S
	m.StepsLeft = b - 1
	Fn5658(m, S+12)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if uint32(c+28) < uint32(ds) {
		goto ay
	}
	bJ = -1
az:
	*(*int32)(unsafe.Add(a, _consts[33])) = bJ
	m.G0 = S + 16
	bK = *(*int32)(unsafe.Add(a, _consts[33]))
	if bK != 0 {
		aF = bK
		goto e
	}
	dt = m.G0
	T = dt - 16
	m.G0 = T
	m.StepsLeft = b - 1
	Fn5658(m, T+12)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if uint32(c+28) < uint32(du) {
		goto aA
	}
	aE = -1
aB:
	*(*int32)(unsafe.Add(a, _consts[33])) = aE
	m.G0 = T + 16
	dv = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn5658(m, O+12)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(c+24) < uint32(dk) {
		goto aF
	}
	av = -1
aG:
	*(*int32)(unsafe.Add(a, _consts[33])) = av
	m.G0 = O + 16
	bv = *(*int32)(unsafe.Add(a, _consts[28]))
	bw = 0
	if av <= bw {
		goto aH
	}
	aw = bw
aI:
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	if ax != 0 {
		goto aJ
	}
	dl = m.G0
	P = dl - 16
	m.G0 = P
	m.StepsLeft = b - 1
	Fn5658(m, P+12)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if uint32(c+28) < uint32(dm) {
		goto aK
	}
	ay = -1
aL:
	*(*int32)(unsafe.Add(a, _consts[33])) = ay
	m.G0 = P + 16
	dn = *(*int32)(unsafe.Add(a, _consts[28]))
	do = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn5658(m, L+12)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(c+24) < uint32(di) {
		goto aM
	}
	bq = -1
aN:
	*(*int32)(unsafe.Add(a, _consts[33])) = bq
	m.G0 = L + 16
	br = *(*int32)(unsafe.Add(a, _consts[33]))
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
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g5 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[35]))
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
	dn = Fn5182(m, ar, 16828772, U)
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
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	if au < dr {
		goto bc
	}
	bq = as
bd:
	m.G0 = H + 16
	br = bq
	goto e
bc:
	ds = *(*int32)(unsafe.Add(a, uint32(au*12)+uint32(_consts[1])))
	bq = ds
	goto bd
y:
	m.StepsLeft = b - 1
	dF = Fn1948(m, x)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[36]))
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
	d4 = Fn5582(m, 16835736, 7)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = J
	if J == 0 {
		aA = J
		goto bC
	}
	goto bG
bq:
	bA = 0
	m.StepsLeft = b - 1
	d8 = Fn6288(m, p, K, bA, bA, p)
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
	ec = Fn5289(m, X)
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
	eh = Fn2500(m, aC)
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
	eO = Fn4032(m, y)
	a = m.M
	b = m.StepsLeft
	aJ = eO
	goto bO
bP:
	bL = 1
	m.StepsLeft = b - 1
	eQ = Fn5223(m, aJ, y, bL)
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
	fm = Fn4032(m, z)
	a = m.M
	b = m.StepsLeft
	aL = fm
	goto b1
b2:
	bW = 1
	m.StepsLeft = b - 1
	fo = Fn5223(m, aL, z, bW)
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
	fD = Fn2338(m, F, 17837120)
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
	Fn7301(m, fY)
	a = m.M
	b = m.StepsLeft
	fZ = *(*int32)(unsafe.Add(a, uint32(E)+32))
	m.StepsLeft = b - 1
	Fn7301(m, fZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, E)
	a = m.M
	b = m.StepsLeft
	ae = fX
	goto cg
ch:
	m.StepsLeft = b - 1
	f1 = Fn7152(m, ae)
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
	gj = *(*int32)(unsafe.Add(a, _consts[34]))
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
	gm = Fn5659(m, 1282, o, -1, 0, 4)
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
	gr = Fn7179(m, o)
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
	gv = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn2751(m)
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
	g7 = Fn5659(m, 1282, o, -1, 0, 4)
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
	hb = Fn7179(m, ah)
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
	Fn2721(m, F, e)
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
	hn = *(*int32)(unsafe.Add(a, _consts[29]))
	ak = hn
	goto aI
aJ:
	hp = m.G1
	if hp == 2 {
		goto cG
	}
	al = ak
	aZ = 16812034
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
	hE = Fn2404(m, al, aZ)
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
	Fn2434(m, a1)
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
	an = 16842631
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
	ic = Fn2411(m, an, a4, a5)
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
	Fn2434(m, a7)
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
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	cn = Fn5325(m, d, c)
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
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	cM = Fn3880(m, H, S)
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
	cR = Fn3881(m, y)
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
	Fn1734(m, aC, S)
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
	dq = Fn6194(m, X, aJ, aK, aL, bp)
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
	dG = Fn1571(m, Z, d, aa)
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
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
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
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	dW = Fn5325(m, e, ad)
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
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	el = Fn3880(m, K, ai)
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
	eq = Fn3881(m, z)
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
	Fn1734(m, aY, ai)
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
	e0 = Fn6194(m, an, a5, a6, a7, bH)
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
	fg = Fn1571(m, ap, e, aq)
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
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cy, cz, cA, cB, cC, f, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, a7, K, v, w, a8, at, a9, D, ba, E, cN, cO, cP, cQ, cR int32
	var cS, cT, e, cU, cV, au, cW, L, bb, cX, av, z, aw, d, g, N int32
	var cY, bc, bd, cZ, c0, c1, c2, c3, be, c4, c5, O, bf, c6, c7, c8 int32
	var c9, da, db, dc, bg, dd, de, ax, df, bh, dg, dh, bi, di, dj, dk int32
	var dl, dm, dn, do, bj, dp, dq, dr, bk, ds, c, dt, P, du, dv, dw int32
	var bl, dx, dy, dz, dA, dB, ay, dC, dD, dE, Q, az, bm, dF, dG, dH int32
	var dI, dJ, dK, dL, bn, dM, dN, aA, dO, bo, dP, dQ, bp, dR, dS, dT int32
	var dU, dV, dW, dX, aB, dY, dZ, d0, bq, br, d1, bs, F, d2, d3, d4 int32
	var bt, bu, bv, bw, h, G, x, i, bx, by, d5, bz, R, t, d6, bA int32
	var d7, d8, bB, d9, ea, bC, bD, S, A, eb, bE, bF, ec, aC, H, B int32
	var u, ed, bG, ee, T, ef, eg, eh, ei, ej, U, ek, el, em, en, aD int32
	var bH, bI, bJ, eo, ep, eq, er, es, et, eu, aE, ev, ew, bK, aF, bL int32
	var ex, aG, ey, bM, bN, ez, aH, bO, eA, bP, bQ, eB, I, aI, aJ, V int32
	var eC, bR, eD, bS, bT, eE, eF, eG, aK, eH, W, aL, eI, eJ, bU, eK int32
	var bV, bW, eL, eM, eN, eO, eP, eQ, X, eR, eS, eT, bX, eU, aM, eV int32
	var bY, eW, Y, eX, eY, aN, eZ, Z, aa, e0, e1, e2, aO, e3, aP, ab int32
	var e4, J, e5, e6, e7, e8, e9, ac, fa, fb, fc, fd, ad, aQ, bZ, b0 int32
	var fe, ff, fg, fh, fi, fj, fk, aR, fl, b1, fm, aS, fn, b2, fo, aT int32
	var fp, b3, fq, aU, ae, fr, b4, fs, b5, b6, ft, fu, fv, af, fw, b7 int32
	var fx, b8, fy, b9, fz, fA, fB, fC, fD, fE, ag, fF, fG, fH, ca, fI int32
	var aV, fJ, aW, aX, aY, fK, fL, fM, cb, ah, ai, aj, fN, aZ, ak, a0 int32
	var cc, fO, cd, ce, cf, al, am, an, a1, fP, fQ, fR, a2, fS, a3, cg int32
	var ch, ci, fT, cj, ao, C, ap, a4, fU, fV, fW, ck, aq, ar, fX, fY int32
	var fZ, cl, f0, cm, cn, f1, f2, co, cp, a5, cq, cr, as, a6, f3, f4 int32
	var f5, cs, ct, cu, cv, cw, cx, f6, j, k, l, n, o, p, q, r int32
	var f7, f8, f9, ga, gb, gc, s, gd, ge, gf int32
	y = 0
	cy = m.G1
	if cy == 2 {
		goto j
	}
	a7 = l0
	K = l1
	v = l2
	w = l3
	a8 = l4
	at = y
	a9 = y
	D = y
	ba = y
	E = y
k:
	cN = m.G1
	if cN == 2 {
		goto l
	}
	e = y
m:
	cU = m.G1
	if cU == 0 {
		goto n
	}
	z = a7
	aw = K
	d = a8
	g = a9
	N = ba
o:
	cY = m.G1
	bc = 0
	if base.B2i32(cY == bc)|base.B2i32(e == bc) != 0 {
		goto p
	}
	c = at
q:
	dt = m.G1
	if dt != 0 {
		goto r
	}
	P = 2
s:
	du = m.G1
	if du == 0 {
		goto t
	}
u:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	bs = P
w:
	F = bs
c:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	d4 = m.G1
	if d4 == 0 {
		goto z
	}
	bu = z
	bv = F
	bw = v
	h = E
A:
	G = bu
	x = bv
	i = bw
	bx = w
	by = D
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = m.G1
	if d5 == 0 {
		goto C
	}
	R = bx
	t = by
D:
	d6 = m.G1
	if d6 == 0 {
		goto E
	}
	S = G
	A = R
F:
	eb = m.G1
	if eb == 0 {
		goto G
	}
	H = S
	B = x
	u = i
H:
	ed = m.G1
	if H != 0 {
		goto I
	}
	bG = 1
J:
	if bG != 0 {
		goto K
	}
	bY = H
L:
	eW = m.G1
	if eW != 0 {
		goto M
	}
	Y = base.B2i32(B != 1)
N:
	eX = m.G1
	if eX == 0 {
		goto O
	}
	Z = Y
	aa = B
P:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	aO = Z
R:
	e3 = m.G1
	if e3 == 0 {
		ah = aO
		ai = aa
		aj = u
		goto b
	}
	aP = aO
	ab = aa
S:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	aV = aP
U:
	fJ = m.G1
	if fJ == 0 {
		ah = aV
		ai = ab
		aj = u
		goto b
	}
	aW = aV
	aX = ab
	aY = u
V:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	cb = aW
X:
	ah = cb
	ai = aX
	aj = aY
b:
	fN = m.G1
	if fN == 0 {
		goto Y
	}
	aZ = ah
	ak = ai
	a0 = aj
	cc = A
Z:
	fO = m.G1
	if fO == 0 {
		goto aa
	}
	cf = cc
ab:
	al = aZ
	am = ak
	an = a0
	a1 = cf
ac:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	a2 = a1
ae:
	fS = m.G1
	if fS == 0 {
		ct = al
		cu = am
		cv = an
		cw = a2
		cx = t
		goto af
	}
	a3 = al
	cg = am
	ch = an
	ci = a2
ag:
	fT = m.G1
	if fT != 0 {
		goto ah
	}
	cj = a3
ai:
	ao = a3
	C = cg
	ap = ch
	a4 = cj
aj:
	fU = m.G1
	if fU == 0 {
		goto ak
	}
	aq = a4
	ar = t
al:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
	cl = aq
an:
	f0 = m.G1
	if f0 == 0 {
		goto ao
	}
	as = cl
	a6 = ar
ap:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
	cs = as
ar:
	ct = ao
	cu = C
	cv = ap
	cw = cs
	cx = a6
af:
	f6 = m.G1
	if f6 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 40
	cC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = cD
	K = cM
	v = cE
	w = cF
	a8 = cG
	at = cI
	a9 = cH
	D = cJ
	ba = cK
	E = cL
	goto k
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = r
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = q
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 40
	m.StepsLeft = b
	return 0
l:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	e = cT
	goto m
n:
	cV = m.G0
	au = cV - 32
	m.G0 = au
	cW = *(*int32)(unsafe.Add(a, uint32(K+8)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = L
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if bb&8192 != 0 {
		goto at
	}
	cX = *(*int32)(unsafe.Add(a, uint32(L+8)))
	av = cX
au:
	z = av + 1
	aw = av
	d = au
	g = L
	N = cW
	goto o
at:
	av = int32(uint32(bb)>>15) & 127
	goto au
p:
	bd = 0
	cZ = m.G1
	if cZ == 2 {
		goto av
	}
	O = z
	bf = bd
aw:
	c6 = m.G1
	if c6 == 2 {
		goto ax
	}
	bg = bd
ay:
	dd = m.G1
	if dd == 0 {
		goto az
	}
	ax = bf
aA:
	df = m.G1
	bh = 0
	if base.B2i32(df == bh)|base.B2i32(bg == bh) != 0 {
		goto aB
	}
	bi = O
aC:
	di = m.G1
	if di == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ds = m.G1
	if ds == 1 {
		j = z
		k = aw
		l = v
		n = w
		o = at
		p = D
		q = E
		r = 0
		goto a
	}
	c = bk
	goto q
av:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	c5 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	O = c4
	bf = c5
	goto aw
aE:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = O
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ax
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	bk = 0
	goto d
ax:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bg = dc
	goto ay
az:
	de = *(*int32)(unsafe.Add(a, _consts[26]))
	ax = de
	goto aA
aB:
	m.StepsLeft = b - 1
	dg = Fn1386(m, ax, O)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aE
	}
	bi = dg
	goto aC
aD:
	bk = bi
	goto d
r:
	P = aw
	goto s
t:
	switch v {
	case 0:
		F = P
		goto c
	case 1:
		goto aF
	default:
	}
	goto u
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	F = dv
	goto c
v:
	bl = 0
	dx = m.G1
	if dx == 2 {
		goto aG
	}
	Q = v
	az = w
	bm = bl
aH:
	dF = m.G1
	if dF == 2 {
		goto aI
	}
	bn = bl
aJ:
	dM = m.G1
	if dM == 0 {
		goto aK
	}
	aA = bm
aL:
	dO = m.G1
	bo = 0
	if base.B2i32(dO == bo)|base.B2i32(bn == bo) != 0 {
		goto aM
	}
	bp = Q
aN:
	dR = m.G1
	if dR == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = 1
	d1 = m.G1
	if d1 == br {
		j = z
		k = P
		l = v
		n = w
		o = c
		p = D
		q = E
		r = br
		goto a
	}
	bs = bq
	goto w
aG:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(ay)))
	dD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	Q = dC
	az = dD
	bm = dE
	goto aH
aP:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = Q
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	bq = 0
	goto e
aI:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bn = dL
	goto aJ
aK:
	dN = *(*int32)(unsafe.Add(a, _consts[26]))
	aA = dN
	goto aL
aM:
	m.StepsLeft = b - 1
	dP = Fn1389(m, aA, Q, az)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aP
	}
	bp = dP
	goto aN
aO:
	bq = bp
	goto e
x:
	m.StepsLeft = b - 1
	Fn1398(m, c, 0, F)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		j = z
		k = F
		l = v
		n = w
		o = c
		p = D
		q = E
		r = 2
		goto a
	}
	goto y
z:
	bt = 0
	bu = g + 8
	bv = bt
	bw = bt
	h = g + 16
	goto A
C:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	R = bz
	t = bz & 8192
	goto D
E:
	if t == 0 {
		goto aQ
	}
	bC = base.B2i32(uint32(i) < uint32(int32(uint32(R)>>15)&127))
	if uint32(i) < uint32(int32(uint32(R)>>15)&127) {
		aZ = G
		ak = x
		a0 = i
		cc = bC
		goto Z
	}
	bD = bC
aR:
	S = base.B2i32(N != 2)
	A = bD
	goto F
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(g+8)))
	d7 = base.B2i32(bA <= i)
	if bA <= i {
		bD = d7
		goto aR
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = *(*int32)(unsafe.Add(a, uint32(d8+x)))
	d9 = base.B2i32(bB == 2)
	if bB == 2 {
		al = G
		am = x
		an = i
		a1 = d9
		goto ac
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = G
	C = x
	ap = i
	a4 = ea
	goto aj
G:
	if S != 0 {
		aW = S
		aX = x
		aY = i
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = bE & 8192
	if bF != 0 {
		goto aS
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aC = ec
aT:
	H = base.B2i32(aC < 2)
	B = aC
	u = bF
	goto H
aS:
	aC = int32(uint32(bE)>>15) & 127
	goto aT
I:
	bG = ed
	goto J
K:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 3) != 0 {
		goto aU
	}
	aM = H
aV:
	eV = m.G1
	if eV == 0 {
		ah = aM
		ai = B
		aj = u
		goto b
	}
	bY = aM
	goto L
aU:
	T = 0
	ef = m.G1
	if ef == 2 {
		goto aW
	}
	aD = c
	bH = T
	bI = T
	bJ = T
aX:
	eo = m.G1
	if eo == 2 {
		goto aY
	}
	aE = T
aZ:
	ev = m.G1
	if ev == 0 {
		goto a0
	}
	I = aD
	aI = bH
	aJ = bI
	V = bJ
a1:
	eC = m.G1
	if I != 0 {
		goto a2
	}
	bR = 1
a3:
	if bR != 0 {
		goto a4
	}
a5:
	eG = m.G1
	if eG != 0 {
		goto a6
	}
	aK = V + 12
a7:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(aE == 1) != 0 {
		goto a8
	}
	bU = I
a9:
	eK = m.G1
	if eK == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eU = m.G1
	if eU == 1 {
		j = H
		k = B
		l = u
		n = A
		o = c
		p = t
		q = h
		r = 3
		goto a
	}
	aM = bX
	goto aV
aW:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	el = *(*int32)(unsafe.Add(a, uint32(U)+4))
	em = *(*int32)(unsafe.Add(a, uint32(U)+8))
	en = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aD = ek
	bH = en
	bI = el
	bJ = em
	goto aX
g:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bW
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = I
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aI
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 16
	bX = 0
	goto f
aY:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aE = eu
	goto aZ
a0:
	ew = m.G0
	bK = 16
	aF = ew - bK
	m.G0 = aF
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aD
	ex = *(*int32)(unsafe.Add(a, uint32(bL+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(ex+bK)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bM = ey & 2
	if bM == 0 {
		goto bb
	}
	bP = aG
	bQ = bM
bc:
	eB = *(*int32)(unsafe.Add(a, uint32(bP-4)))
	I = eB
	aI = bL
	aJ = bQ
	V = aF
	goto a1
bb:
	bN = aG
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bN-4)))
	aH = ez & -4
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	eA = base.B2i32(bO&2 == 0)
	if bO&2 == 0 {
		bN = aH
		goto bd
	}
	bP = aH
	bQ = eA
	goto bc
a2:
	bR = eC
	goto a3
a4:
	eD = m.G1
	bS = 0
	if base.B2i32(eD == bS)|base.B2i32(aE == bS) != 0 {
		goto be
	}
bf:
	eF = m.G1
	if eF == 0 {
		goto bg
	}
	goto a5
be:
	bT = 0
	m.StepsLeft = b - 1
	Fn6159(m, 16826544, 2, bT)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bV = aJ
		bW = bT
		goto g
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	aK = aJ
	goto a7
a8:
	W = 1
	aL = 0
	m.StepsLeft = b - 1
	eI = Fn6301(m, aI, I, W, aK, aL, aL, aL, W)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == W {
		bV = aK
		bW = W
		goto g
	}
	bU = eI
	goto a9
ba:
	m.G0 = V + 16
	bX = bU
	goto f
M:
	Y = bY
	goto N
O:
	if Y != 0 {
		aP = Y
		ab = B
		goto S
	}
	if u != 0 {
		goto bh
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aN = eY
bi:
	eZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	Z = eZ
	aa = aN
	goto P
bh:
	aN = c + 8
	goto bi
Q:
	m.StepsLeft = b - 1
	e1 = Fn6302(m, Z)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		j = Z
		k = aa
		l = u
		n = A
		o = c
		p = t
		q = h
		r = 4
		goto a
	}
	aO = e1
	goto R
T:
	J = 0
	e5 = m.G1
	if e5 == 2 {
		goto bj
	}
	ad = J
	aQ = J
	bZ = J
	b0 = J
bk:
	fe = m.G1
	if fe == 2 {
		goto bl
	}
	aR = J
bm:
	fl = m.G1
	if fl == 0 {
		goto bn
	}
	aU = bZ
	ae = b0
bo:
	fr = m.G1
	if ae != 0 {
		goto bp
	}
	b4 = 1
bq:
	if b4 != 0 {
		goto br
	}
bs:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aR == 1) != 0 {
		goto bt
	}
	b8 = ad
bu:
	fy = m.G1
	if fy == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fI = m.G1
	if fI == 1 {
		j = aP
		k = ab
		l = u
		n = A
		o = c
		p = t
		q = h
		r = 5
		goto a
	}
	aV = ca
	goto U
bj:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 16
	e9 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(ac)))
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = fa
	aQ = fb
	bZ = fd
	b0 = fc
	goto bk
i:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b9
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aU
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	ca = 0
	goto h
bl:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	aR = fk
	goto bm
bn:
	b1 = *(*int32)(unsafe.Add(a, _consts[7]))
	fm = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(fm+16)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if fn&2 == 0 {
		goto bw
	}
	b3 = aS
bx:
	fq = *(*int32)(unsafe.Add(a, uint32(b3-4)))
	aU = b1
	ae = fq
	goto bo
bw:
	b2 = aS
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b2-4)))
	aT = fo & -4
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if fp&2 == 0 {
		b2 = aT
		goto by
	}
	b3 = aT
	goto bx
bp:
	b4 = fr
	goto bq
br:
	fs = m.G1
	b5 = 0
	if base.B2i32(fs == b5)|base.B2i32(aR == b5) != 0 {
		goto bz
	}
bA:
	fu = m.G1
	if fu == 0 {
		goto bB
	}
	goto bs
bz:
	b6 = 0
	m.StepsLeft = b - 1
	Fn6159(m, 16826544, 2, b6)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		b9 = b6
		goto i
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	af = 0
	m.StepsLeft = b - 1
	fw = Fn6301(m, aU, ae, ad, aQ, af, af, af, af)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	fx = m.G1
	if fx == b7 {
		b9 = b7
		goto i
	}
	b8 = fw
	goto bu
bv:
	ca = b8
	goto h
W:
	m.StepsLeft = b - 1
	fL = Fn1400(m, N, c)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		j = aW
		k = aX
		l = aY
		n = A
		o = c
		p = t
		q = h
		r = 6
		goto a
	}
	cb = fL
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 28
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(ak+g+8)))
	ce = base.B2i32(cd != 2)
	if cd != 2 {
		a3 = aZ
		cg = ak
		ch = a0
		ci = ce
		goto ag
	}
	cf = ce
	goto ab
ad:
	m.StepsLeft = b - 1
	fQ = Fn1400(m, c, 2)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		j = al
		k = am
		l = an
		n = a1
		o = c
		p = t
		q = h
		r = 7
		goto a
	}
	a2 = fQ
	goto ae
ah:
	cj = ci
	goto ai
ak:
	fV = *(*int32)(unsafe.Add(a, uint32(C+a4)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fV
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	fW = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(d))) = fW
	ck = d + 20
	aq = ck
	ar = ck
	goto al
am:
	m.StepsLeft = b - 1
	fY = Fn2454(m, 1446, aq, 1447, ar, d)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		j = ao
		k = C
		l = ap
		n = aq
		o = c
		p = ar
		q = h
		r = 8
		goto a
	}
	cl = fY
	goto an
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cn = base.B2i32(cm != 10)
	if cn == 0 {
		goto bC
	}
	cq = cm
	cr = cn
bD:
	as = cq
	a6 = cr
	goto ap
bC:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if f1&32 != 0 {
		goto bE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	co = f2
bF:
	cp = co + C
	a5 = 2
	*(*int32)(unsafe.Add(a, uint32(cp))) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a5
	cq = a5
	cr = cp
	goto bD
bE:
	co = g + 8
	goto bF
aq:
	m.StepsLeft = b - 1
	f4 = Fn1400(m, c, as)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		j = ao
		k = C
		l = ap
		n = as
		o = c
		p = a6
		q = h
		r = 9
		goto a
	}
	cs = f4
	goto ar
as:
	G = ct
	x = cu + 4
	i = cv + 1
	bx = cw
	by = cx
	goto B
}
func Fn2268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a9, ba, bb, bc, bd, A, be, bf, bg, bh, d, g, aw, ax, bi int32
	var bj, bk, bl, bm, bn, bo, f, bp, bq, Y, t, B, br, ay, az, C int32
	var bs, aA, bt, bu, Z, bv, q, aB, bw, bx, h, by, bz, bA, aC, bB int32
	var aa, bC, D, bD, bE, bF, ab, bG, E, u, bH, F, bI, bJ, bK, bL int32
	var bM, bN, G, bO, bP, bQ, bR, H, ac, ad, ae, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, aD, aE, b0, b1, aF, b2, b3, b4, b5, b6, b7, b8, I int32
	var b9, ca, cb, aG, cc, aH, c, n, cd, af, ce, J, cf, aI, cg, ch int32
	var r, ci, cj, ck, cl, ag, cm, K, cn, co, cp, cq, cr, cs, L, ct int32
	var cu, cv, cw, N, v, aJ, ah, cx, cy, cz, cA, cB, cC, cD, O, cE int32
	var cF, aK, w, cG, cH, cI, P, Q, cJ, aL, cK, cL, ai, cM, s, R int32
	var cN, cO, aM, cP, aj, cQ, cR, cS, cT, cU, ak, cV, cW, cX, x, aN int32
	var aO, cY, cZ, c0, c1, c2, c3, c4, al, c5, c6, c7, S, am, c8, aP int32
	var c9, da, e, db, dc, dd, aQ, de, df, aR, aS, an, aT, dg, aU, aV int32
	var aW, aX, dh, di, dj, dk, dl, dm, ao, dn, do, dp, aY, aZ, dq, a0 int32
	var a1, ap, dr, T, ds, a2, dt, du, a3, a4, dv, aq, ar, as, dw, dx int32
	var dy, dz, dA, dB, U, dC, dD, dE, a5, dF, at, dG, V, o, dH, dI int32
	var W, dJ, a6, au, dK, dL, dM, y, dN, av, dO, a7, dP, dQ, a8, z int32
	var dR, i, j, k, l, dS, dT, dU, dV, dW, dX, X, dY, dZ, d0 int32
	p = 0
	a9 = m.G1
	if a9 == 2 {
		goto k
	}
	d = l0
	g = l1
	aw = p
	ax = p
l:
	bi = m.G1
	if bi == 2 {
		goto m
	}
	f = p
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	t = aw
	B = ax
p:
	br = m.G1
	if br|t == 0 {
		goto q
	}
	C = t
r:
	bs = m.G1
	aA = 0
	if base.B2i32(bs == aA)|base.B2i32(f == aA) != 0 {
		goto s
	}
	Z = g
t:
	bv = m.G1
	if bv == 0 {
		c = Z
		n = C
		goto c
	}
	q = Z
	aB = C
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	h = aB
w:
	by = m.G1
	if by == 0 {
		goto x
	}
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	aa = q
A:
	bC = m.G1
	if bC == 0 {
		c = aa
		n = h
		goto c
	}
	D = aa
B:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	ab = D
D:
	bG = m.G1
	if bG == 0 {
		c = ab
		n = h
		goto c
	}
	E = ab
	u = h
d:
	bH = m.G1
	if bH != 0 {
		goto E
	}
	F = B + 12
F:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	aH = F
H:
	c = aH
	n = u
c:
	cd = m.G1
	if cd != 0 {
		goto I
	}
	af = c & 1
J:
	ce = m.G1
	if ce == 0 {
		goto K
	}
	J = af
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	r = J
N:
	ci = m.G1
	if ci == 0 {
		goto O
	}
P:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	ag = c
R:
	cm = m.G1
	if cm == 0 {
		z = ag
		goto b
	}
	K = ag
S:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	at = K
U:
	dG = m.G1
	if dG == 0 {
		z = at
		goto b
	}
	V = r
	o = at
e:
	dH = m.G1
	if dH == 0 {
		goto V
	}
	W = V
W:
	dJ = m.G1
	if W != 0 {
		goto X
	}
	a6 = 1
Y:
	if a6 != 0 {
		goto Z
	}
	av = W
aa:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
	a8 = o
ac:
	z = a8
b:
	dR = m.G1
	if dR == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = be
	g = bh
	aw = bf
	ax = bg
	goto l
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = l
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = B
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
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
	f = bo
	goto n
o:
	bq = m.G0
	Y = bq - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = g
	t = d & 1
	B = Y
	goto p
q:
	if d == 0 {
		E = g
		u = t
		goto d
	}
	if d&2 != 0 {
		E = g
		u = t
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = base.B2i32(ay&31 != 10)
	if ay&31 != 10 {
		q = g
		aB = az
		goto u
	}
	C = az
	goto r
s:
	m.StepsLeft = b - 1
	bt = Fn3917(m, d, g)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		i = d
		j = g
		k = C
		l = 0
		goto a
	}
	Z = bt
	goto t
v:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	h = bx&31 - 4
	goto w
x:
	switch h {
	case 0:
	default:
		E = q
		u = h
		goto d
	case 11:
		D = q
		goto B
	}
	goto y
z:
	m.StepsLeft = b - 1
	bA = Fn3874(m, d, q)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bB = m.G1
	if bB == aC {
		i = d
		j = q
		k = h
		l = aC
		goto a
	}
	aa = bA
	goto A
C:
	m.StepsLeft = b - 1
	bE = Fn4739(m, d, D)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = d
		j = D
		k = h
		l = 2
		goto a
	}
	ab = bE
	goto D
E:
	F = E
	goto F
G:
	bJ = m.G1
	if bJ == 2 {
		goto ae
	}
	H = d
	ac = 3569
	ad = 1
	ae = F
af:
	bS = m.G1
	bT = m.G1
	if bT == 2 {
		goto ag
	}
	aD = 0
ah:
	if base.B2i32(bS == 0)|base.B2i32(aD == 0) != 0 {
		goto ai
	}
	aF = H
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cc = m.G1
	if cc == 1 {
		i = d
		j = F
		k = u
		l = 3
		goto a
	}
	aH = aG
	goto H
ae:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bO
	ac = bP
	ad = bQ
	ae = bR
	goto af
al:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ae
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aG = 0
	goto g
ag:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aD = bZ
	goto ah
ai:
	aE = 1
	m.StepsLeft = b - 1
	b0 = Fn6194(m, H, ac, ad, ae, aE)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aE {
		goto al
	}
	aF = b0
	goto aj
ak:
	aG = aF
	goto g
I:
	af = d
	goto J
K:
	if af != 0 {
		z = c
		goto b
	}
	J = base.B2i32(c == 0)
	goto L
M:
	if J != 0 {
		V = J
		o = c
		goto e
	}
	aI = c & 2
	if aI != 0 {
		V = aI
		o = c
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg&31 == 10 {
		z = c
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ch&31 - 4
	goto N
O:
	switch r {
	case 0:
	default:
		V = r
		o = c
		goto e
	case 11:
		K = c
		goto S
	}
	goto P
Q:
	m.StepsLeft = b - 1
	ck = Fn3887(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = r
		j = c
		k = n
		l = 4
		goto a
	}
	ag = ck
	goto R
T:
	co = m.G1
	if co == 2 {
		goto am
	}
	N = 0
	v = K
	aJ = p
	ah = p
an:
	cx = m.G1
	if cx == 2 {
		goto ao
	}
	O = p
ap:
	cE = m.G1
	if cE == 0 {
		goto aq
	}
	w = aJ
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	P = N
	Q = v
at:
	cJ = m.G1
	aL = 0
	if base.B2i32(cJ == aL)|base.B2i32(O == aL) != 0 {
		goto au
	}
	ai = P
av:
	cM = m.G1
	if cM == 0 {
		a4 = ai
		goto aw
	}
	s = ai
	R = Q
ax:
	cN = m.G1
	cO = m.G1
	if cO != 0 {
		goto ay
	}
	aM = base.B2i32(s+1073741824 < 0)
az:
	if cN|aM != 0 {
		goto aA
	}
	a1 = 1
	ap = s<<(uint(a1)%32) | a1
aB:
	dr = m.G1
	if dr == 0 {
		goto aC
	}
	T = ap
aD:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(O == 2) != 0 {
		goto aE
	}
	a3 = T
aF:
	a4 = a3
aw:
	dv = m.G1
	if dv == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		i = r
		j = K
		k = n
		l = 5
		goto a
	}
	at = a5
	goto U
am:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = cw
	v = ct
	aJ = cu
	ah = cv
	goto an
f:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = as
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ar
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ah
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	a5 = 0
	goto h
ao:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	O = cD
	goto ap
aq:
	cF = m.G0
	aK = cF - 16
	m.G0 = aK
	w = aK
	goto ar
as:
	if N != 0 {
		s = N
		R = v
		goto ax
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(v+12)))
	P = cH
	Q = cI
	goto at
au:
	m.StepsLeft = b - 1
	cK = Fn3917(m, P, Q)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aq = P
		ar = Q
		as = 0
		goto f
	}
	ai = cK
	goto av
ay:
	aM = ah
	goto az
aA:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(O == 1) != 0 {
		goto aH
	}
	a0 = s
aI:
	ap = a0
	goto aB
aH:
	aj = 0
	cQ = m.G1
	if cQ == 2 {
		goto aJ
	}
	x = s
	aN = aj
	aO = aj
aK:
	cY = m.G1
	if cY == 2 {
		goto aL
	}
	al = aj
aM:
	c5 = m.G1
	if c5 == 0 {
		goto aN
	}
	S = aN
	am = aO
aO:
	c8 = m.G1
	aP = 0
	if base.B2i32(c8 == aP)|base.B2i32(al == aP) != 0 {
		goto aP
	}
	e = S
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
aS:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(al == 1) != 0 {
		goto aT
	}
aU:
	df = m.G1
	if df == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aZ = 1
	dq = m.G1
	if dq == aZ {
		aq = s
		ar = R
		as = aZ
		goto f
	}
	a0 = aY
	goto aI
aJ:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	x = cV
	aN = cX
	aO = cW
	goto aK
j:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aX
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = x
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 12
	aY = 0
	goto i
aL:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	al = c4
	goto aM
aN:
	c6 = *(*int32)(unsafe.Add(a, _consts[8]))
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	S = c7
	am = c6
	goto aO
aP:
	m.StepsLeft = b - 1
	c9 = Fn2662(m, S, am, 10, 20)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		aW = S
		aX = 0
		goto j
	}
	e = c9
	goto aQ
aR:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dc&-253953 | 57344
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn6011(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	de = m.G1
	if de == aQ {
		aW = e
		aX = aQ
		goto j
	}
	goto aU
aV:
	aR = x >> 31
	aS = aR ^ x - aR
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an&16384 != 0 {
		goto aW
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aS
	aU = an
	aV = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aV
	if x < 0 {
		goto aY
	}
aZ:
	aY = e
	goto i
aW:
	aT = an&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	aU = aT
	aV = aS
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(e))) = aU & -8193
	goto aZ
aC:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	T = w + 12
	goto aD
aE:
	a2 = 1
	m.StepsLeft = b - 1
	dt = Fn4746(m, a2, T, R, 3039)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == a2 {
		aq = T
		ar = R
		as = 2
		goto f
	}
	a3 = dt
	goto aF
aG:
	m.G0 = w + 16
	a5 = a4
	goto h
V:
	dI = *(*int32)(unsafe.Add(a, _consts[39]))
	W = dI
	goto W
X:
	a6 = dJ
	goto Y
Z:
	au = W
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 6) != 0 {
		goto a1
	}
	y = au
a2:
	dN = m.G1
	if dN == 0 {
		goto a3
	}
a4:
	av = y
	goto aa
a1:
	m.StepsLeft = b - 1
	dL = Fn5582(m, 16811758, 5)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		i = au
		j = o
		k = n
		l = 6
		goto a
	}
	y = dL
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[39])) = y
	if y == 0 {
		au = y
		goto a0
	}
	goto a4
ab:
	a7 = 0
	m.StepsLeft = b - 1
	dP = Fn6295(m, o, av, a7, a7)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = av
		j = o
		k = n
		l = 7
		goto a
	}
	a8 = dP
	goto ac
ad:
	m.G0 = B + 16
	m.StepsLeft = b
	return z
}
func Fn2275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cG = *(*int32)(unsafe.Add(a, _consts[40]))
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
	cX = Fn6053(m, Y, ax, 2)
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
	du = Fn5573(m, aa, bq)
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
	d0 = Fn5573(m, ac, bx)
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
	ef = Fn5258(m, k, 16906289, bC)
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
	ei = Fn5318(m, k, L)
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
	el = *(*int32)(unsafe.Add(a, _consts[41]))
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
	eC = Fn6053(m, af, aE, 2)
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
	eV = Fn5258(m, k, 16927680, bL)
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
	Fn2848(m, s, 1546, aj)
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
	fn = Fn6250(m, al, 2801, aO, aO)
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
	fq = Fn5275(m, an)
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
	ft = Fn1995(m)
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
	fw = Fn1991(m)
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
	b1 = Fn1941(m, H)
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
	fC = Fn5233(m, i)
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
	fG = Fn1946(m, i)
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
	fL = Fn5233(m, i)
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
	fP = Fn5343(m, i)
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
	gn = Fn4071(m, q, 5, 16838830, 3265)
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
	gs = Fn5318(m, aW, at)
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
	gG = Fn5258(m, k, 16940013, 2)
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
	Fn2848(m, B, 1547, k)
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
	Fn5253(m, k, W)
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
	gS = Fn5258(m, k, 16927645, cl)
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
	Fn2314(m, av, 20)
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
func Fn3247(m *base.Module, l0 int32) int32 {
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
	Fn5221(m, k)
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
	d4 = Fn1944(m, k)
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
	d7 = Fn1951(m, aY)
	a = m.M
	b = m.StepsLeft
	b6 = d7 + 12
	d8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = b6
	b8 = d8
	goto bh
bj:
	m.StepsLeft = b - 1
	Fn5213(m, k, af, 0, a0)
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
	es = Fn7135(m, ak, a7, 0)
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
	Fn5221(m, n)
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
	eZ = Fn1944(m, n)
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
	e2 = Fn1951(m, bd)
	a = m.M
	b = m.StepsLeft
	co = e2 + 12
	e3 = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = co
	cq = e3
	goto bJ
bL:
	m.StepsLeft = b - 1
	Fn5213(m, n, ar, 0, bf)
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
	fm = Fn7135(m, aw, ct, 0)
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
	fr = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = fr
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2311(m, ax, 16829054, 0)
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
	Fn2415(m, y)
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
	fz = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = fz
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2311(m, ay, 16829054, 0)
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
	cG = *(*int32)(unsafe.Add(a, _consts[7]))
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
	f1 = Fn5620(m, aD, cP)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cP {
		goto b1
	}
	goto h
aq:
	gf = *(*int32)(unsafe.Add(a, _consts[9]))
	aF = gf
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2311(m, aF, 17839664, 0)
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
	gl = *(*int32)(unsafe.Add(a, _consts[29]))
	aH = gl
	aI = gk
	goto ax
ay:
	gn = m.G1
	if gn == 2 {
		goto b6
	}
	aJ = 16818947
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
	gE = Fn2411(m, aJ, bx, by)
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
	Fn2434(m, bA)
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
	Fn2415(m, t)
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
	gY = *(*int32)(unsafe.Add(a, _consts[9]))
	aK = gY
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2311(m, aK, 16829054, 0)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	hq = Fn5620(m, aP, c9)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == c9 {
		goto cp
	}
	goto i
aN:
	hE = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = hE
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2311(m, aR, 17839664, 0)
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
	hJ = *(*int32)(unsafe.Add(a, _consts[29]))
	hK = *(*int32)(unsafe.Add(a, uint32(bG+24)))
	bH = hK
	bI = hJ
	goto aU
aV:
	hM = m.G1
	if hM == 2 {
		goto cu
	}
	aS = 16818947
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
	h2 = Fn2411(m, aS, bK, bL)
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
	Fn2434(m, bN)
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
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bK = *(*int32)(unsafe.Add(a, _consts[42]))
	dr = base.B2i32(q == bK)
	if q == bK {
		F = q
		v = dr
		c = bJ
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, _consts[43]))
	bL = base.B2i32(ds != q)
	if bL == 0 {
		F = q
		v = bL
		c = 1
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, _consts[44]))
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
	dv = Fn3881(m, ae)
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
	hC = Fn3907(m, t)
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
	Fn5221(m, p)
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
	d6 = Fn1944(m, p)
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
	d9 = Fn1951(m, aZ)
	a = m.M
	b = m.StepsLeft
	b7 = d9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = b7
	b9 = ea
	goto a2
a4:
	m.StepsLeft = b - 1
	Fn5213(m, p, al, 0, a1)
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
	aq = 16887521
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
	eO = Fn6413(m)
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
	eR = Fn6351(m, y+8)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ar = eR
	bc = eS
	goto bk
bl:
	cn = 0
	m.StepsLeft = b - 1
	eU = Fn2318(m, cn, ar, bc, aq, Z)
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
	eX = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bd
	eY = *(*int32)(unsafe.Add(a, _consts[46]))
	be = eX
	bf = eY
	bg = y + 12
	goto bo
bp:
	bh = 1
	m.StepsLeft = b - 1
	e0 = Fn6250(m, be, bf, bh, bg)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(x+8)))
	as = fe
	goto W
X:
	m.StepsLeft = b - 1
	hD = Fn7146(m, as, f, c)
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
	cs = *(*int32)(unsafe.Add(a, _consts[29]))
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
		fy = *(*int32)(unsafe.Add(a, _consts[8]))
		fz = *(*int32)(unsafe.Add(a, _consts[7]))
		at = fz
		bn = fy
		goto bz
	}
	cx = 1
	bp = base.I32_wrap_i64(D)<<(uint(cx)%32) | cx
	goto f
bA:
	m.StepsLeft = b - 1
	fB = Fn2662(m, at, bn, 10, 20)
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
	Fn6011(m, g)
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
	Fn6149(m, ab, cG, 2)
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
	Fn2415(m, C)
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
	f2 = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = f2
	goto am
an:
	m.StepsLeft = b - 1
	Fn2311(m, ay, 16829054, 0)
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
	cK = *(*int32)(unsafe.Add(a, _consts[7]))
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
	gv = Fn5620(m, aE, cT)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == cT {
		goto b0
	}
	goto g
at:
	gJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = gJ
	goto au
av:
	m.StepsLeft = b - 1
	Fn2311(m, aG, 17839664, 0)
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
	gO = *(*int32)(unsafe.Add(a, _consts[9]))
	aL = gO
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2311(m, aL, 16887521, 0)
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
	gU = *(*int32)(unsafe.Add(a, _consts[29]))
	by = gU
	bz = gT
	goto aF
aG:
	gW = m.G1
	if gW == 2 {
		goto b5
	}
	aM = 16832727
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
	hc = Fn2411(m, aM, bB, bC)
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
	Fn2434(m, bE)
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
func Fn3257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, dx, dy, dz, dA, dB, z, dC, dD, dE, dF, dG, dH, dI, A, I int32
	var d, bZ, b0, aW, b1, dJ, dK, dL, dM, dN, dO, dP, g, dQ, dR, b2 int32
	var ah, ai, B, dS, aX, dT, aY, aZ, b3, b4, R, aj, c, a0, S, dU int32
	var dV, b5, dW, dX, dY, dZ, d0, d1, d2, ak, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, b6, b7, eb, ec, b8, ed, ee, ef, eg, eh, ei, b9, ej, ek int32
	var el, em, en, ca, eo, cb, h, ep, a1, eq, a2, al, cc, a3, a4, x int32
	var er, es, et, eu, ev, ew, ex, ey, am, ez, eA, eB, eC, eD, eE, eF int32
	var eG, cd, eH, eI, ce, eJ, eK, eL, eM, eN, eO, cf, eP, eQ, eR, eS int32
	var eT, cg, ch, eU, i, eV, eW, T, ci, eX, eY, eZ, a5, e0, a6, e1 int32
	var U, e2, e3, e4, e5, e6, V, e7, e8, e9, fa, fb, r, cj, ck, a7 int32
	var a8, fc, fd, fe, ff, fg, fh, fi, an, fj, cl, ao, ap, fk, cm, fl int32
	var cn, fm, fn, t, fo, aq, a9, ar, as, fp, co, cp, at, au, fq, cq int32
	var fr, fs, cr, ft, cs, ba, fu, fv, ct, fw, cu, cv, bb, bc, fx, fy int32
	var fz, fA, cw, C, fB, bd, be, bf, bg, bh, fC, fD, fE, fF, fG, fH int32
	var W, fI, fJ, fK, fL, fM, cx, J, X, fN, cy, fO, fP, fQ, cz, fR int32
	var cA, fS, fT, bi, bj, cB, cC, cD, bk, cE, cF, fU, cG, fV, cH, cI int32
	var fW, bl, cJ, fX, cK, cL, cM, e, D, f, E, fY, Y, av, Z, y int32
	var fZ, cN, bm, f0, aa, f1, f2, f3, f4, f5, ab, f6, f7, f8, f9, ga int32
	var s, cO, cP, bn, bo, gb, gc, gd, ge, gf, gg, gh, aw, gi, cQ, ax int32
	var ay, gj, cR, gk, cS, gl, gm, u, gn, az, bp, aA, aB, gp, cT, cU int32
	var aC, aD, gq, cV, gr, gs, cW, gt, cX, bq, gu, gv, cY, gw, cZ, c0 int32
	var br, bs, gx, gy, gz, gA, c1, F, gB, bt, bu, bv, bw, bx, gC, gD int32
	var gE, gF, gG, gH, ac, gI, gJ, gK, gL, aE, gM, ad, aF, aG, ae, af int32
	var gN, gO, gP, aH, gQ, gR, gS, gT, gU, gV, by, gW, gX, gY, v, w int32
	var bz, gZ, g0, g1, g2, g3, g4, g5, aI, c2, g6, c3, g7, g8, c4, bA int32
	var c5, g9, c6, ha, bB, c7, c8, hb, aJ, c9, da, bC, bD, hc, db, hd int32
	var he, bE, hf, dc, dd, aK, hg, hh, hi, aL, aM, hj, de, hk, hl, df int32
	var dg, dh, hm, hn, bF, ho, hp, hq, bG, bH, bI, bJ, hr, hs, ht, hu int32
	var hv, hw, bK, hx, hy, hz, bL, hA, bM, hB, ag, aN, aO, aP, aQ, aR int32
	var hC, di, hD, hE, K, L, G, N, O, P, hF, hG, hH, dj, bN, bO int32
	var bP, bQ, bR, hI, hJ, aS, hK, hL, hM, bS, bT, bU, bV, bW, bX, hN int32
	var aT, hO, hP, hQ, hR, hS, hT, hU, dk, hV, hW, hX, hY, hZ, h0, h1 int32
	var dl, h2, dm, dn, do, dp, h3, dq, dr, aU, aV, h4, h5, h6, ds, h7 int32
	var h8, dt, h9, ia, du, dv, ib, ic, id, ie, ig, ih, ii, dw, ij, ik int32
	var il, im, in, io, ip, iq, bY, ir, is, it, j, k, l, n, o, p int32
	var q, iu, iv, iw, ix, iy, iz, H, iA, iB, iC int32
	_ = ib
	Q = 0
	dx = m.G1
	if dx == 2 {
		goto r
	}
	A = l0
	I = l1
	d = l2
	bZ = Q
	b0 = Q
	aW = Q
	b1 = Q
s:
	dJ = m.G1
	if dJ == 2 {
		goto t
	}
	g = Q
u:
	dQ = m.G1
	if dQ == 0 {
		goto v
	}
	ah = bZ
	ai = b0
	B = b1
w:
	dS = m.G1
	if dS == 0 {
		goto x
	}
	R = A
	aj = I
	c = ah
	a0 = ai
	S = aW
y:
	dU = m.G1
	if dU|aj == 0 {
		h = R >> 1
		goto z
	}
	dV = m.G1
	b5 = 0
	if base.B2i32(dV == b5)|base.B2i32(g == b5) != 0 {
		goto A
	}
	cb = aj
B:
	h = cb
z:
	ep = m.G1
	if ep != 0 {
		goto C
	}
	a1 = c & -3
D:
	eq = m.G1
	if eq == 0 {
		goto E
	}
	a3 = a1
	a4 = a0
	x = S
F:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	i = a3
H:
	eV = m.G1
	eW = m.G1
	if eW != 0 {
		goto I
	}
	T = base.B2i32(i != 2)
J:
	if T != 0 {
		goto K
	}
	ci = 1
L:
	if ci != 0 {
		goto M
	}
	a6 = T
N:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
P:
	fM = m.G1
	if fM == 0 {
		goto Q
	}
	J = c
	X = a6
R:
	fN = m.G1
	if X != 0 {
		goto S
	}
	cy = 1
T:
	if cy != 0 {
		goto U
	}
	bk = J
	cE = X
	cF = x
V:
	fU = m.G1
	if fU == 0 {
		goto W
	}
	cK = bk
	cL = cE
	cM = cF
X:
	e = i
	D = cK
	f = cL
	E = cM
d:
	fY = m.G1
	if fY == 0 {
		goto Y
	}
	Z = D
	y = E
Z:
	fZ = m.G1
	if fZ == 0 {
		goto aa
	}
	bm = Z
ab:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	aE = bm
l:
	gM = m.G1
	if gM == 0 {
		goto ae
	}
	aG = h
	ae = d
	af = aE
af:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	aH = aG
ah:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
	bM = ae
aj:
	hB = m.G1
	if hB == 0 {
		goto ak
	}
	ag = e
	aN = aH
	aO = bM
	aP = af
	aQ = f
	aR = y
m:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	hE = m.G1
	if hE == 0 {
		goto an
	}
	K = ag
	L = aN
	G = aO
	N = aP
	O = aQ
	P = aR
e:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	hH = m.G1
	if hH == 0 {
		goto aq
	}
	dj = K
	bN = L
	bO = G
	bP = N
	bQ = O
	bR = P
ar:
	hI = m.G1
	if hI == 0 {
		goto as
	}
	aS = dj
at:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(g == 10) != 0 {
		goto au
	}
av:
	hM = m.G1
	if hM == 0 {
		goto aw
	}
	bS = aS
	bT = bN
	bU = bO
	bV = bP
	bW = bQ
	bX = bR
ax:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(g == 11) != 0 {
		goto ay
	}
az:
	ip = m.G1
	if ip == 0 {
		goto aA
	}
	bY = bS
aB:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(g == 12) != 0 {
		goto aC
	}
aD:
	it = m.G1
	if it == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 28
	dB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = dC
	I = dI
	d = dD
	bZ = dE
	b0 = dF
	aW = dG
	b1 = dH
	goto s
a:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = q
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = B
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 28
	m.StepsLeft = b
	return 0
t:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	g = dP
	goto u
v:
	dR = m.G0
	b2 = dR - 16
	m.G0 = b2
	ah = base.B2i32(A <= 0)
	ai = 1
	B = b2
	goto w
x:
	if ah != 0 {
		ag = A
		aN = I
		aO = d
		aP = ah
		aQ = ai
		aR = aW
		goto m
	}
	aX = base.B2i32(A == 1)
	if aX == 0 {
		goto aF
	}
	aY = 2
	aZ = ai
aG:
	b3 = base.B2i32(aZ == 0)
	if aZ == 0 {
		ag = A
		aN = I
		aO = d
		aP = aY
		aQ = b3
		aR = aX
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	R = b4
	aj = base.B2i32(b4&1 == 0)
	c = aY
	a0 = b3
	S = aX
	goto y
aF:
	dT = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aY = dT
	aZ = base.B2i32(A == 2)
	goto aG
A:
	dW = m.G1
	if dW == 2 {
		goto aH
	}
	ak = R
aI:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto aJ
	}
	b6 = 0
aK:
	if base.B2i32(d3 == 0)|base.B2i32(b6 == 0) != 0 {
		goto aL
	}
	b8 = ak
aM:
	ed = m.G1
	if ed == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eo = m.G1
	if eo == 1 {
		j = R
		k = aj
		l = d
		n = c
		o = a0
		p = S
		q = 0
		goto a
	}
	cb = ca
	goto B
aH:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	ak = d2
	goto aI
aO:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = b7
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + b9
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ak
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + b9
	ca = 0
	goto n
aJ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	b6 = ea
	goto aK
aL:
	b7 = 0
	m.StepsLeft = b - 1
	eb = Fn3905(m, ak, b7)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aO
	}
	b8 = eb
	goto aM
aN:
	ca = b8
	goto n
C:
	a1 = R
	goto D
E:
	if a1 == 0 {
		goto aP
	}
	a2 = 1
	if c&a2 != 0 {
		goto aQ
	}
	al = 6
	cc = base.B2i32(c == al)
	if c == al {
		e = al
		D = c
		f = a2
		E = cc
		goto d
	}
	a3 = al
	a4 = a2
	x = cc
	goto F
aP:
	e = c
	D = c
	f = 0
	E = S
	goto d
aQ:
	e = c
	D = c
	f = c >> 1
	E = S
	goto d
G:
	es = m.G1
	if es == 2 {
		goto aR
	}
	am = c
aS:
	ez = m.G1
	eA = m.G1
	if eA == 2 {
		goto aT
	}
	cd = 0
aU:
	if base.B2i32(ez == 0)|base.B2i32(cd == 0) != 0 {
		goto aV
	}
	ce = am
aW:
	eJ = m.G1
	if eJ == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ch = 1
	eU = m.G1
	if eU == ch {
		j = a3
		k = h
		l = d
		n = c
		o = a4
		p = x
		q = ch
		goto a
	}
	i = cg
	goto H
aR:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	am = ey
	goto aS
aY:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + cf
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = am
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + cf
	cg = 0
	goto o
aT:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	cd = eG
	goto aU
aV:
	m.StepsLeft = b - 1
	eH = Fn4073(m, am, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto aY
	}
	ce = eH
	goto aW
aX:
	cg = ce
	goto o
I:
	T = a4
	goto J
K:
	ci = eV
	goto L
M:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 2) != 0 {
		goto aZ
	}
	a5 = T
a0:
	e0 = m.G1
	if e0 == 0 {
		goto a1
	}
	a6 = a5
	goto N
aZ:
	m.StepsLeft = b - 1
	eY = Fn3881(m, c)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		j = i
		k = h
		l = d
		n = c
		o = T
		p = x
		q = 2
		goto a
	}
	a5 = eY
	goto a0
a1:
	e = c
	D = c
	f = a5
	E = x
	goto d
O:
	U = 0
	e2 = m.G1
	if e2 == 2 {
		goto a2
	}
	r = i
	cj = U
	ck = U
	a7 = U
	a8 = U
a3:
	fc = m.G1
	if fc == 2 {
		goto a4
	}
	an = U
a5:
	fj = m.G1
	if fj == 0 {
		goto a6
	}
	ao = cj
	ap = ck
a7:
	fk = m.G1
	if ap != 0 {
		goto a8
	}
	cm = 1
a9:
	if cm == 0 {
		C = ao
		goto b
	}
	fl = m.G1
	cn = 0
	if base.B2i32(fl == cn)|base.B2i32(an == cn) != 0 {
		goto ba
	}
bb:
	fn = m.G1
	if fn == 0 {
		goto bc
	}
	aq = ao
	a9 = ap
	ar = a7
	as = a8
bd:
	fp = m.G1
	if fp == 0 {
		goto be
	}
	at = aq
	au = a9
bf:
	fq = m.G1
	if au != 0 {
		goto bg
	}
	cq = 1
bh:
	if cq != 0 {
		goto bi
	}
	ba = at
bj:
	fu = m.G1
	if fu == 0 {
		goto bk
	}
	cu = ba
	cv = au
bl:
	bb = cu
	bc = cv
bm:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(an == 2) != 0 {
		goto bn
	}
bo:
	fz = m.G1
	if fz == 0 {
		goto bp
	}
	cw = bb
bq:
	C = cw
b:
	fB = m.G1
	if fB == 0 {
		goto br
	}
p:
	fL = m.G1
	if fL == 1 {
		j = i
		k = h
		l = d
		n = c
		o = a6
		p = x
		q = 3
		goto a
	}
	goto P
a2:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(V)))
	e8 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	r = e7
	cj = fb
	ck = e8
	a7 = fa
	a8 = e9
	goto a3
f:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bh
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bf
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	goto p
a4:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	an = fi
	goto a5
a6:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = cl
	ap = base.B2i32(cl&1074321408 == 0)
	goto a7
a8:
	cm = fk
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5221(m, r)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bd = ao
		be = ap
		bf = a7
		bg = a8
		bh = 0
		goto f
	}
	goto bb
bc:
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t&8192 == 0 {
		C = t
		goto b
	}
	if t&1073745920 == 0 {
		C = t
		goto b
	}
	if r == 0 {
		C = t
		goto b
	}
	if r&3 != 0 {
		C = t
		goto b
	}
	if t&31 == 27 {
		C = t
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aq = t
	a9 = 1
	ar = base.B2i32(uint32(t&532676608) < 12582912)
	as = fo
	goto bd
be:
	if ar != 0 {
		bb = aq
		bc = a9
		goto bm
	}
	co = 127
	cp = int32(uint32(aq)>>22) & co
	at = cp
	au = base.B2i32(cp != co)
	goto bf
bg:
	cq = fq
	goto bh
bi:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(an == 1) != 0 {
		goto bs
	}
	cs = at
bt:
	ba = cs
	goto bj
bs:
	m.StepsLeft = b - 1
	fs = Fn1944(m, r)
	a = m.M
	b = m.StepsLeft
	cr = 1
	ft = m.G1
	if ft == cr {
		bd = at
		be = au
		bf = ar
		bg = as
		bh = cr
		goto f
	}
	cs = fs
	goto bt
bk:
	m.StepsLeft = b - 1
	fv = Fn1951(m, ba)
	a = m.M
	b = m.StepsLeft
	ct = fv + 12
	fw = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = ct
	cv = fw
	goto bl
bn:
	m.StepsLeft = b - 1
	Fn5213(m, r, as, 0, bc)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bd = bb
		be = bc
		bf = ar
		bg = as
		bh = 2
		goto f
	}
	goto bo
bp:
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = fA
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(r))) = C & -3145729
	goto p
Q:
	cx = *(*int32)(unsafe.Add(a, uint32(i+8)))
	J = cx
	X = base.B2i32(256 < cx)
	goto R
S:
	cy = fN
	goto T
U:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 4) != 0 {
		goto bu
	}
	cz = X
bv:
	fR = m.G1
	if fR != 0 {
		goto bw
	}
	cA = i + 12
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if fS&32 != 0 {
		goto bx
	}
	bi = cA
by:
	bj = 256 - J
	if bj != 0 {
		goto bz
	}
bA:
	cB = bi
	cC = bj
	cD = 257
bB:
	bk = cD
	cE = cB
	cF = cC
	goto V
bu:
	m.StepsLeft = b - 1
	fP = Fn5218(m, i, 257)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		j = i
		k = h
		l = d
		n = J
		o = X
		p = x
		q = 4
		goto a
	}
	cz = fP
	goto bv
bw:
	cB = cz
	cC = x
	cD = J
	goto bB
bx:
	fT = *(*int32)(unsafe.Add(a, uint32(cA)))
	bi = fT
	goto by
bz:
	base.MemoryFill(m, J+bi, int32(0), bj)
	goto bA
W:
	cG = i + 12
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	cH = 0
	cI = base.B2i32(fV&32 == cH)
	if cI == cH {
		goto bC
	}
	bl = cG
bD:
	cJ = bk + bl - 1
	fX = 17
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(fX)
	cK = cJ
	cL = bl
	cM = cI
	goto X
bC:
	fW = *(*int32)(unsafe.Add(a, uint32(cG)))
	bl = fW
	goto bD
Y:
	if d == 0 {
		K = e
		L = h
		G = d
		N = D
		O = f
		P = E
		goto e
	}
	if d&3 != 0 {
		K = e
		L = h
		G = d
		N = D
		O = f
		P = E
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	av = Y & 31
	if av == 27 {
		K = e
		L = h
		G = d
		N = Y
		O = f
		P = av
		goto e
	}
	if Y&2048 != 0 {
		K = e
		L = h
		G = d
		N = Y
		O = f
		P = av
		goto e
	}
	Z = Y
	y = base.B2i32(av != 5)
	goto Z
aa:
	if y != 0 {
		aE = Z
		goto l
	}
	cN = base.B2i32(Z&49152 == 0)
	if Z&49152 == 0 {
		aE = cN
		goto l
	}
	bm = cN
	goto ab
ac:
	aa = 0
	f1 = m.G1
	if f1 == 2 {
		goto bE
	}
	s = d
	cO = aa
	cP = aa
	bn = aa
	bo = aa
bF:
	gb = m.G1
	if gb == 2 {
		goto bG
	}
	aw = aa
bH:
	gi = m.G1
	if gi == 0 {
		goto bI
	}
	ax = cO
	ay = cP
bJ:
	gj = m.G1
	if ay != 0 {
		goto bK
	}
	cR = 1
bL:
	if cR == 0 {
		F = ax
		goto c
	}
	gk = m.G1
	cS = 0
	if base.B2i32(gk == cS)|base.B2i32(aw == cS) != 0 {
		goto bM
	}
bN:
	gm = m.G1
	if gm == 0 {
		goto bO
	}
	az = ax
	bp = ay
	aA = bn
	aB = bo
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	aC = az
	aD = bp
bR:
	gq = m.G1
	if aD != 0 {
		goto bS
	}
	cV = 1
bT:
	if cV != 0 {
		goto bU
	}
	bq = aC
bV:
	gu = m.G1
	if gu == 0 {
		goto bW
	}
	cZ = bq
	c0 = aD
bX:
	br = cZ
	bs = c0
bY:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aw == 2) != 0 {
		goto bZ
	}
b0:
	gz = m.G1
	if gz == 0 {
		goto b1
	}
	c1 = br
b2:
	F = c1
c:
	gB = m.G1
	if gB == 0 {
		goto b3
	}
q:
	gL = m.G1
	if gL == 1 {
		j = e
		k = h
		l = d
		n = bm
		o = f
		p = y
		q = 5
		goto a
	}
	goto ad
bE:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 20
	f5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = f6
	cO = ga
	cP = f7
	bn = f9
	bo = f8
	goto bF
g:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = bx
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = s
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bv
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 20
	goto q
bG:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aw = gh
	goto bH
bI:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = cQ
	ay = base.B2i32(cQ&1074321408 == 0)
	goto bJ
bK:
	cR = gj
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5221(m, s)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		bt = ax
		bu = ay
		bv = bn
		bw = bo
		bx = 0
		goto g
	}
	goto bN
bO:
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u&8192 == 0 {
		F = u
		goto c
	}
	if u&1073745920 == 0 {
		F = u
		goto c
	}
	if s == 0 {
		F = u
		goto c
	}
	if s&3 != 0 {
		F = u
		goto c
	}
	if u&31 == 27 {
		F = u
		goto c
	}
	gn = *(*int32)(unsafe.Add(a, uint32(s+8)))
	az = u
	bp = 1
	aA = base.B2i32(uint32(u&532676608) < 12582912)
	aB = gn
	goto bP
bQ:
	if aA != 0 {
		br = az
		bs = bp
		goto bY
	}
	cT = 127
	cU = int32(uint32(az)>>22) & cT
	aC = cU
	aD = base.B2i32(cU != cT)
	goto bR
bS:
	cV = gq
	goto bT
bU:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aw == 1) != 0 {
		goto b4
	}
	cX = aC
b5:
	bq = cX
	goto bV
b4:
	m.StepsLeft = b - 1
	gs = Fn1944(m, s)
	a = m.M
	b = m.StepsLeft
	cW = 1
	gt = m.G1
	if gt == cW {
		bt = aC
		bu = aD
		bv = aA
		bw = aB
		bx = cW
		goto g
	}
	cX = gs
	goto b5
bW:
	m.StepsLeft = b - 1
	gv = Fn1951(m, bq)
	a = m.M
	b = m.StepsLeft
	cY = gv + 12
	gw = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = cY
	c0 = gw
	goto bX
bZ:
	m.StepsLeft = b - 1
	Fn5213(m, s, aB, 0, bs)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		bt = br
		bu = bs
		bv = aA
		bw = aB
		bx = 2
		goto g
	}
	goto b0
b1:
	gA = *(*int32)(unsafe.Add(a, uint32(s)))
	c1 = gA
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(s))) = F & -3145729
	goto q
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		dj = e
		bN = h
		bO = ad
		bP = aE
		bQ = f
		bR = y
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if aF < 0 {
		bS = e
		bT = h
		bU = ad
		bV = aF
		bW = f
		bX = y
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aF
	aG = B + 4
	ae = ad
	af = aF
	goto af
ag:
	m.StepsLeft = b - 1
	gO = Fn5663(m, 2276, aG, af, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		j = e
		k = aG
		l = ae
		n = af
		o = f
		p = y
		q = 6
		goto a
	}
	aH = gO
	goto ah
ai:
	gR = m.G1
	if gR == 2 {
		goto b6
	}
	v = aH
	w = e
	bz = ae
b7:
	gZ = m.G1
	if gZ == 2 {
		goto b8
	}
	aI = 0
b9:
	c2 = 0
	g6 = m.G1
	if g6 != 0 {
		goto ca
	}
	c3 = base.B2i32(v < c2)
cb:
	g7 = m.G1
	if g7 == 0 {
		goto cc
	}
	bC = w
	bD = bz
cd:
	hc = m.G1
	db = 0
	if base.B2i32(hc == db)|base.B2i32(aI == db) != 0 {
		goto ce
	}
	bE = v
cf:
	hf = m.G1
	if hf == 0 {
		goto cg
	}
	dc = bE
	dd = bC
	aK = bD
ch:
	hg = m.G1
	if hg == 0 {
		goto ci
	}
	aL = dc
	aM = dd
cj:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(aI == 1) != 0 {
		goto ck
	}
cl:
	hl = m.G1
	if hl == 0 {
		goto cm
	}
	df = aL
	dg = aM
	dh = aK
cn:
	hm = m.G1
	if hm == 0 {
		goto co
	}
	bF = df
cp:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(aI == 2) != 0 {
		goto cq
	}
cr:
	hq = m.G1
	if hq == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hA = m.G1
	if hA == 1 {
		j = e
		k = aH
		l = ae
		n = af
		o = f
		p = y
		q = 7
		goto a
	}
	bM = bL
	goto aj
b6:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(by)))
	gX = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(by)+8))
	v = gW
	w = gX
	bz = gY
	goto b7
i:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = bJ
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bI
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 12
	bL = 0
	goto h
b8:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	aI = g5
	goto b9
ca:
	c3 = c2
	goto cb
cc:
	if c3 != 0 {
		dc = v
		dd = w
		aK = bz
		goto ch
	}
	g8 = base.B2i32(w == 0)
	if w == 0 {
		aJ = g8
		goto j
	}
	c4 = w & 3
	if c4 != 0 {
		aJ = c4
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if bA&31 != 5 {
		aJ = bA
		goto j
	}
	c5 = w + 12
	if bA&8192 != 0 {
		goto ct
	}
	c6 = c5
cu:
	ha = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bB = c6 + ha - 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	c8 = base.B2i32(c7 != 17)
	if c7 != 17 {
		df = v
		dg = bB
		dh = c8
		goto cn
	}
	hb = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(hb)
	aJ = c8
j:
	c9 = base.B2i32(1073741823 < uint32(v))
	if c9 == 0 {
		goto cv
	}
	bC = c9
	bD = aJ
	goto cd
ct:
	g9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = g9
	goto cu
cv:
	da = 1
	bL = v<<(uint(da)%32) | da
	goto h
ce:
	m.StepsLeft = b - 1
	hd = Fn1576(m, v)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		bG = v
		bH = bC
		bI = bD
		bJ = 0
		goto i
	}
	bE = hd
	goto cf
cg:
	bL = bE
	goto h
ci:
	hh = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	hi = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = hi
	aM = hh
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn2410(m, 16836951, aL, aM)
	a = m.M
	b = m.StepsLeft
	de = 1
	hk = m.G1
	if hk == de {
		bG = aL
		bH = aM
		bI = aK
		bJ = de
		goto i
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	hn = *(*int32)(unsafe.Add(a, _consts[2]))
	bF = hn
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn2311(m, bF, 16838466, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		bG = bF
		bH = dg
		bI = dh
		bJ = 2
		goto i
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.G0 = B + 16
	m.StepsLeft = b
	return bM
al:
	di = 1
	m.StepsLeft = b - 1
	Fn6149(m, ag, di, 2)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == di {
		j = ag
		k = aN
		l = aO
		n = aP
		o = aQ
		p = aR
		q = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn2415(m, G)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		j = K
		k = L
		l = G
		n = N
		o = O
		p = P
		q = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	hJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = hJ
	goto at
au:
	m.StepsLeft = b - 1
	Fn2311(m, aS, 16829054, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		j = aS
		k = bN
		l = bO
		n = bP
		o = bQ
		p = bR
		q = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aT = 0
	hO = m.G1
	if hO == 2 {
		goto cw
	}
	dk = aT
cx:
	hV = m.G1
	if hV == 2 {
		goto cy
	}
	dl = aT
cz:
	h2 = m.G1
	if h2 == 0 {
		goto cA
	}
	dr = aT
	aU = dk
	aV = aT
cB:
	h4 = m.G1
	if h4 == 0 {
		goto cC
	}
cD:
	ia = m.G1
	du = 0
	if base.B2i32(ia == du)|base.B2i32(dl == du) != 0 {
		goto cE
	}
k:
	io = m.G1
	if io == 1 {
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = bX
		q = 11
		goto a
	}
	goto az
cw:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	dk = hU
	goto cx
cF:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = 0
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	dw = 4
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + dw
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = aU
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + dw
	goto k
cy:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	dl = h1
	goto cz
cA:
	dm = *(*int32)(unsafe.Add(a, _consts[7]))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+72)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp&8192 != 0 {
		goto cG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(do+8)))
	dq = h3
cH:
	dr = dq
	aU = dn
	aV = dm
	goto cB
cG:
	dq = int32(uint32(dp)>>15) & 127
	goto cH
cC:
	if dr == 0 {
		goto cI
	}
	ds = aU + 52
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	h8 = h7 & 191
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(h8)
	dt = aV + 16
	h9 = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = h9 | 2
cJ:
	goto cD
cI:
	h5 = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	h6 = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	if h5&(h6^-1) != 0 {
		goto cJ
	}
	goto k
cE:
	dv = 1
	m.StepsLeft = b - 1
	ib = Fn5620(m, aU, dv)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == dv {
		goto cF
	}
	goto k
aA:
	iq = *(*int32)(unsafe.Add(a, _consts[9]))
	bY = iq
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2311(m, bY, 17839664, 0)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		j = bY
		k = bT
		l = bU
		n = bV
		o = bW
		p = bX
		q = 12
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3353(m *base.Module, l0 int32) int32 {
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
	c9 = Fn3127(m, c, h, f)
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
	df = *(*int32)(unsafe.Add(a, _consts[29]))
	an = df
	o = -1
	L = de
	goto A
B:
	m.StepsLeft = b - 1
	dh = Fn3118(m, an, L)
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
	dn = Fn3127(m, c, h, f)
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
	dt = *(*int32)(unsafe.Add(a, _consts[29]))
	aq = dt
	N = ds
	goto aB
aC:
	m.StepsLeft = b - 1
	dv = Fn3118(m, aq, N)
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
	bS = *(*int32)(unsafe.Add(a, _consts[7]))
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
	dW = Fn5620(m, av, b1)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == b1 {
		goto aP
	}
	goto e
L:
	ea = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = ea
	goto M
N:
	m.StepsLeft = b - 1
	Fn2311(m, ax, 17839664, 0)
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
	eo = Fn3126(m, c)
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
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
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
	eS = Fn5620(m, a0, cp)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == cp {
		goto a9
	}
	goto f
ak:
	e6 = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = e6
	goto al
am:
	m.StepsLeft = b - 1
	Fn2311(m, a2, 17839664, 0)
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
	ct = *(*int32)(unsafe.Add(a, _consts[7]))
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
	fy = Fn5620(m, a4, cC)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == cC {
		goto bn
	}
	goto g
as:
	fM = *(*int32)(unsafe.Add(a, _consts[9]))
	by = fM
	goto at
au:
	m.StepsLeft = b - 1
	Fn2311(m, by, 17839664, 0)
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
func Fn3487(m *base.Module, l0 int32, l1 int32) int32 {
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
	bP = Fn2338(m, P, 17840416)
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
		bY = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn2311(m, U, 16865416, V)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[47]))
	W = b3
	goto w
x:
	m.StepsLeft = b - 1
	Fn2311(m, W, 16857792, 0)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = b8
	Z = e + 16
	goto C
D:
	m.StepsLeft = b - 1
	Fn2311(m, Y, 16782866, Z)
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
	ce = *(*int32)(unsafe.Add(a, _consts[47]))
	aa = ce
	goto K
L:
	m.StepsLeft = b - 1
	Fn2311(m, aa, 16860786, 0)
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
	cj = *(*int32)(unsafe.Add(a, uint32(aI&31<<2)+uint32(_consts[48])))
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
	cs = Fn2338(m, l, 17840416)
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
	Fn2721(m, l, d)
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
	cB = *(*int32)(unsafe.Add(a, _consts[25]))
	aP = cB
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2311(m, aP, 16865416, e)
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
func Fn3502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	bH = *(*int32)(unsafe.Add(a, _consts[47]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn2655(m, an, 16782428, D)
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
	Fn2656(m)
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
	cp = Fn2766(m, Z, at)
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
	cy = Fn6182(m, j, L, N, I)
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
	Fn2721(m, l, d)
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
	Fn2721(m, l, f)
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
	cL = Fn3465(m, l, h, ah, ae, 2, k)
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
	Fn2721(m, l, d)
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
	Fn2656(m)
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
func Fn3507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aX, aY, aZ, a0, a1, i, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, c, n, h, D, d, ab, e, aw, ax, ay, az, S, be int32
	var bf, bg, bh, bi, bj, bk, j, bl, bm, aA, aB, aC, E, o, H, F int32
	var bn, bo, bp, bq, aD, br, bs, f, g, T, ac, bt, aE, bu, bv, k int32
	var bw, aF, I, G, bx, aG, by, aH, bz, bA, bB, bC, U, bD, aI, bE int32
	var bF, J, bG, aJ, aK, aL, aM, aN, aO, bH, bI, p, B, bJ, bK, V int32
	var bL, bM, bN, K, bO, aP, bP, bQ, ad, bR, bS, W, bT, aQ, bU, aR int32
	var bV, bW, L, bX, ae, af, X, ag, N, bY, aS, bZ, b0, O, b1, ah int32
	var aT, ai, Y, aj, b2, aU, b3, b4, P, b5, ak, al, Z, am, Q, b6 int32
	var aV, b7, b8, R, b9, aW, an, ao, ap, aq, ar, as, at, au, aa, av int32
	var ca, cb, cc, cd, q, r, s, t, u, v, w, x, y, z, A, ce int32
	var cf, cg, ch, ci, cj, l, ck, cl, cm int32
	C = 0
	aX = m.G1
	if aX == 2 {
		goto c
	}
	c = l0
	n = l1
	h = l2
	D = l3
	d = l4
	ab = l5
	e = l6
	aw = C
	ax = C
	ay = C
	az = C
	S = C
d:
	be = m.G1
	if be == 2 {
		goto e
	}
	j = C
f:
	bl = m.G1
	if bl == 0 {
		goto g
	}
	E = aw
	o = ax
	H = ay
	F = az
h:
	bn = m.G1
	if bn == 0 {
		goto i
	}
	f = D
	g = H
	T = F
	ac = S
j:
	bt = m.G1
	aE = 0
	if base.B2i32(bt == aE)|base.B2i32(j == aE) != 0 {
		goto k
	}
	k = T
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	I = E
	G = ac
n:
	bx = m.G1
	if G != 0 {
		goto o
	}
	aG = 1
p:
	if aG != 0 {
		goto q
	}
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	U = I
t:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	J = U
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	aM = G
x:
	aN = J
	aO = aM
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	p = aN
	B = aO
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	V = n
C:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	K = V
E:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(j == 4) != 0 {
		goto F
	}
G:
	bQ = m.G1
	if bQ == 0 {
		W = K
		goto H
	}
	ad = K
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 5) != 0 {
		goto J
	}
K:
	W = ad
H:
	bT = m.G1
	if ab != 0 {
		goto L
	}
	aQ = 1
M:
	if aQ != 0 {
		goto N
	}
	ai = W
	Y = h
	aj = e
O:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(j == 8) != 0 {
		goto P
	}
	P = ai
Q:
	b5 = m.G1
	if b5 == 0 {
		goto R
	}
	Z = P
	am = d
	Q = aj
S:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 9) != 0 {
		goto T
	}
	R = c
U:
	b9 = m.G1
	if b9 == 0 {
		goto V
	}
	an = R
	ao = Z
	ap = Y
	aq = f
	ar = am
	as = Q
	at = p
	au = g
	aa = k
	av = B
b:
	ca = m.G1
	if ca == 0 {
		goto W
	}
X:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 10) != 0 {
		goto Y
	}
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
	m.StepsLeft = b
	return
c:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 48
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = a2
	n = bd
	h = a3
	D = a4
	d = a5
	ab = a6
	e = a7
	aw = a8
	ax = a9
	ay = ba
	az = bb
	S = bc
	goto d
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = A
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 48
	m.StepsLeft = b
	return
e:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto f
g:
	bm = m.G0
	aA = bm + -64
	m.G0 = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	E = aB
	o = aA
	H = base.B2i32(aC == 0)
	F = aC
	goto h
i:
	if H != 0 {
		an = c
		ao = n
		ap = h
		aq = D
		ar = d
		as = e
		at = E
		au = H
		aa = F
		av = S
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e+44)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+324)))
	if uint32(bp) < uint32(F) {
		an = c
		ao = n
		ap = h
		aq = D
		ar = d
		as = e
		at = E
		au = H
		aa = F
		av = S
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	br = *(*int32)(unsafe.Add(a, uint32(aD+F<<2-4)))
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	f = bs
	g = bq
	T = br
	ac = aD
	goto j
k:
	m.StepsLeft = b - 1
	bu = Fn5587(m, T)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		q = c
		r = n
		s = h
		t = f
		u = d
		v = e
		w = E
		x = g
		y = T
		z = ac
		A = 0
		goto a
	}
	k = bu
	goto l
m:
	aF = *(*int32)(unsafe.Add(a, uint32(E+16)))
	I = aF
	G = base.B2i32(aF == 0)
	goto n
o:
	aG = bx
	goto p
q:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 1) != 0 {
		goto ab
	}
ac:
	bA = m.G1
	if bA == 0 {
		aN = I
		aO = G
		goto y
	}
	goto r
ab:
	m.StepsLeft = b - 1
	Fn3492(m, c, I, d, 0, e)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bz = m.G1
	if bz == aH {
		q = c
		r = n
		s = h
		t = f
		u = d
		v = e
		w = I
		x = g
		y = k
		z = G
		A = aH
		goto a
	}
	goto ac
s:
	bC = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = bC
	U = o + 48
	goto t
u:
	aI = 1
	m.StepsLeft = b - 1
	bE = Fn3468(m, c, f, g, 19, aI, U)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aI {
		q = c
		r = n
		s = h
		t = f
		u = d
		v = e
		w = U
		x = g
		y = k
		z = G
		A = 2
		goto a
	}
	J = bE
	goto v
w:
	aJ = d + 12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J
	aL = aK + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = J
	aM = aL
	goto x
z:
	bI = *(*int32)(unsafe.Add(a, uint32(n+28)))
	p = bI
	B = base.B2i32(h == 0)
	goto A
B:
	if B != 0 {
		ad = n
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n+16)))
	V = bK
	goto C
D:
	m.StepsLeft = b - 1
	bM = Fn3630(m, V, e)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		q = c
		r = V
		s = h
		t = f
		u = d
		v = e
		w = p
		x = g
		y = k
		z = B
		A = 3
		goto a
	}
	K = bM
	goto E
F:
	aP = 1
	m.StepsLeft = b - 1
	Fn3631(m, c, p, h, K, d, e, aP)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aP {
		q = c
		r = K
		s = h
		t = f
		u = d
		v = e
		w = p
		x = g
		y = k
		z = B
		A = 4
		goto a
	}
	goto G
J:
	m.StepsLeft = b - 1
	Fn3492(m, c, p, d, 0, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = c
		r = ad
		s = h
		t = f
		u = d
		v = e
		w = p
		x = g
		y = k
		z = B
		A = 5
		goto a
	}
	goto K
L:
	aQ = bT
	goto M
N:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 6) != 0 {
		goto ad
	}
	L = W
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	X = L
	ag = h
	N = e
ag:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(j == 7) != 0 {
		goto ah
	}
	O = X
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	aT = ag
ak:
	ai = O
	Y = aT
	aj = N
	goto O
ad:
	aR = 0
	m.StepsLeft = b - 1
	bV = Fn3465(m, c, f, g, 42, aR, aR)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		q = c
		r = W
		s = h
		t = f
		u = d
		v = e
		w = p
		x = g
		y = k
		z = B
		A = 6
		goto a
	}
	L = bV
	goto ae
af:
	ae = d + 12
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = af
	*(*int32)(unsafe.Add(a, uint32(ae))) = L
	*(*int32)(unsafe.Add(a, uint32(af+4))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 3
	X = o + 32
	ag = af
	N = ae
	goto ag
ah:
	aS = 1
	m.StepsLeft = b - 1
	bZ = Fn3468(m, c, f, g, 44, aS, X)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == aS {
		q = c
		r = X
		s = ag
		t = f
		u = d
		v = N
		w = p
		x = g
		y = k
		z = B
		A = 7
		goto a
	}
	O = bZ
	goto ai
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = O
	aT = ah
	goto ak
P:
	aU = 0
	m.StepsLeft = b - 1
	b3 = Fn3465(m, c, f, g, 42, aU, aU)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		q = c
		r = ai
		s = Y
		t = f
		u = d
		v = aj
		w = p
		x = g
		y = k
		z = B
		A = 8
		goto a
	}
	P = b3
	goto Q
R:
	ak = d + 12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = al
	*(*int32)(unsafe.Add(a, uint32(ak))) = P
	*(*int32)(unsafe.Add(a, uint32(al+4))) = P
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	Z = o + 16
	am = al
	Q = ak
	goto S
T:
	aV = 1
	m.StepsLeft = b - 1
	b7 = Fn3468(m, c, f, g, 14, aV, Z)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aV {
		q = c
		r = Z
		s = Y
		t = f
		u = am
		v = Q
		w = p
		x = g
		y = k
		z = B
		A = 9
		goto a
	}
	R = b7
	goto U
V:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = R
	m.G0 = o - -64
	m.StepsLeft = b
	return
W:
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2330(m, 16782897, o)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		q = an
		r = ao
		s = ap
		t = aq
		u = ar
		v = as
		w = at
		x = au
		y = aa
		z = av
		A = 10
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ce, cf, cg, ch, ci, h, cj, ck, cl, cm, cn, co, cp, cq, c int32
	var F, i, a6, a7, a8, a9, P, cr, cs, ct, cu, cv, cw, cx, j, cy int32
	var ba, bb, bc, bd, k, z, A, an, B, cz, ao, q, ap, be, bf, bg int32
	var bh, Q, aq, ar, bi, bj, bk, bl, bm, bn, bo, as, bp, bq, cA, br int32
	var bs, at, au, av, aw, ax, R, bt, bu, G, e, l, ay, bv, bw, az int32
	var S, cB, C, T, aA, bx, by, bz, aB, U, bA, bB, bC, bD, bE, bF int32
	var aC, bG, cC, bH, bI, bJ, bK, aD, aE, aF, V, W, f, n, cD, H int32
	var cE, bL, cF, cG, I, cH, bM, bN, cI, cJ, bO, aG, X, cK, cL, bP int32
	var cM, bQ, bR, bS, bT, Y, cN, bU, aH, bV, cO, cP, aI, J, K, D int32
	var E, cQ, bW, cR, aJ, cS, cT, cU, cV, cW, Z, cX, cY, cZ, c0, L int32
	var N, r, bX, c1, c2, c3, c4, c5, c6, c7, aa, c8, c9, bY, g, bZ int32
	var da, db, dc, b0, dd, de, df, dg, O, dh, b1, aK, di, b2, dj, dk int32
	var ab, dl, dm, aL, dn, aM, do, dp, b3, dq, aN, aO, aP, dr, ds, dt int32
	var du, dv, dw, ac, dx, dy, dz, b4, dA, aQ, dB, aR, dC, b5, dD, dE int32
	var dF, dG, dH, ad, dI, dJ, dK, dL, ae, aS, aT, b6, dM, dN, dO, dP int32
	var dQ, dR, dS, b7, dT, dU, aU, dV, b8, dW, dX, b9, dY, dZ, d0, d1 int32
	var d2, d3, d4, af, d5, d6, d7, ca, d8, o, d9, aV, ea, cb, ag, aW int32
	var eb, cc, ec, ed, ee, cd, aX, ef, aY, ah, ai, aj, ak, al, eg, eh int32
	var am, ei, ej, ek, aZ, a0, a1, a2, a3, a4, el, em, a5, en, eo, ep int32
	var s, t, u, v, w, x, y, eq, er, es, et, eu, ev, p, ew, ex int32
	var ey int32
	_ = dd
	d = 0
	ce = m.G1
	if ce == 2 {
		goto m
	}
	c = l0
	F = l1
	i = l2
	a6 = d
	a7 = d
	a8 = d
	a9 = d
	P = d
n:
	cr = m.G1
	if cr == 2 {
		goto o
	}
	j = d
p:
	cy = m.G1
	if cy == 0 {
		goto q
	}
	k = a6
	z = a7
	A = a8
	an = d
	B = a9
r:
	cz = m.G1
	if cz == 0 {
		goto s
	}
	G = i
	e = k
	l = z
	ay = A
	bv = an
	bw = P
	az = d
	S = d
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	V = G
	W = e
	f = ay
	n = bw
v:
	cD = m.G1
	if cD == 0 {
		goto w
	}
	H = V
x:
	cE = m.G1
	bL = 0
	if base.B2i32(cE == bL)|base.B2i32(j == bL) != 0 {
		goto y
	}
	I = l
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	aG = c
	X = W
B:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	bQ = I
D:
	bR = aG
	bS = H
	bT = X
	Y = bQ
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	J = bR
	K = bS
	D = bT
	E = Y
G:
	cQ = m.G1
	if J != 0 {
		goto H
	}
	bW = 1
I:
	if bW != 0 {
		goto J
	}
	aR = J
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
	o = D
M:
	d9 = m.G1
	if d9 == 0 {
		goto N
	}
	ag = aR
	aW = E
O:
	eb = m.G1
	if ag != 0 {
		goto P
	}
	cc = 1
Q:
	if cc != 0 {
		goto R
	}
	aX = o
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	aY = ag
	ah = K
	ai = aX
	aj = aW
	ak = f
	al = n
d:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	am = aY
V:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	aZ = am
	a0 = ah
	a1 = ai
	a2 = aj
	a3 = ak
	a4 = al
e:
	el = m.G1
	if el == 0 {
		goto Z
	}
	a5 = aZ
aa:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
ac:
	ep = m.G1
	if ep == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 32
	ci = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c = cj
	F = ck
	i = cl
	a6 = cm
	a7 = cn
	a8 = co
	a9 = cq
	P = cp
	goto n
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = y
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = B
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 32
	m.StepsLeft = b
	return 0
o:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	j = cx
	goto p
q:
	ba = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = bb + i
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	k = bd
	z = ba
	A = bd & 1
	an = bc
	B = bb
	goto r
s:
	if A == 0 {
		goto ae
	}
	be = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bf = i + 1
	if uint32(be) < uint32(bf) {
		aZ = c
		a0 = i
		a1 = k
		a2 = z
		a3 = A
		a4 = P
		goto e
	}
	au = int32(uint32(k) >> 1)
	av = A
	aw = P
	ax = be
	R = bf
f:
	bt = B + R
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	G = bu & 1
	e = bu
	l = au
	ay = av
	bv = bt
	bw = aw
	az = ax
	S = R
	goto t
af:
	bg = q - 1
	bh = 3
	Q = bg & bh
	if uint32(q-2) < uint32(bh) {
		goto ag
	}
	aq = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq + 4
	if bg&-4 != ar {
		aq = ar
		goto ah
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ar+an-3)))
	bj = 16711935
	bk = base.I32_rotr(bi&bj, int32(8)) | base.I32_rotr(bi, int32(24))&bj
	bl = base.B2i32(Q == 0)
	if Q == 0 {
		au = bk
		av = Q
		aw = bl
		ax = ao
		R = ap
		goto f
	}
	bm = bk
	bn = bl
	bo = aq + 5
ai:
	as = B + (bo + i)
	bp = bm
	bq = Q
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	br = cA | bp<<8
	bs = 1
	at = bq - bs
	if at != 0 {
		as = as + bs
		bp = br
		bq = at
		goto aj
	}
	au = br
	av = at
	aw = bn
	ax = ao
	R = ap
	goto f
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if k != 0 {
		goto ak
	}
	q = 9
al:
	ap = q + i
	if uint32(ap) <= uint32(ao) {
		goto af
	}
	aZ = c
	a0 = i
	a1 = k
	a2 = z
	a3 = A
	a4 = q
	goto e
ak:
	q = base.I32_ctz(k) + 1
	goto al
ag:
	bm = int32(uint32(k) >> (uint(q) % 32))
	bn = q
	bo = 1
	goto ai
u:
	if G == 0 {
		goto am
	}
	aA = S + 1
	if uint32(az) < uint32(aA) {
		aY = c
		ah = G
		ai = e
		aj = l
		ak = ay
		al = aA
		goto d
	}
	aD = e
	aE = int32(uint32(e) >> 1)
	aF = aA
g:
	V = base.B2i32(l < 13)
	W = aD
	f = aE
	n = aF
	goto v
an:
	bx = C - 1
	by = 3
	bz = bx & by
	if uint32(C-2) < uint32(by) {
		goto ao
	}
	aB = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = aB + 4
	if bx&-4 != U {
		aB = U
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U+bv-3)))
	bB = 16711935
	bC = base.I32_rotr(bA&bB, int32(8)) | base.I32_rotr(bA, int32(24))&bB
	if bz == 0 {
		aD = U
		aE = bC
		aF = T
		goto g
	}
	bD = bC
	bE = aB + 5
aq:
	bF = bz
	aC = B + (bE + S)
	bG = bD
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bH = cC | bG<<8
	bI = 1
	bJ = aC + bI
	bK = bF - bI
	if bK != 0 {
		bF = bK
		aC = bJ
		bG = bH
		goto ar
	}
	aD = bJ
	aE = bH
	aF = T
	goto g
am:
	if e != 0 {
		goto as
	}
	C = 9
at:
	T = S + C
	if uint32(T) <= uint32(az) {
		goto an
	}
	aY = c
	ah = G
	ai = e
	aj = l
	ak = C
	al = T
	goto d
as:
	C = base.I32_ctz(e) + 1
	goto at
ao:
	bD = int32(uint32(e) >> (uint(C) % 32))
	bE = 1
	goto aq
w:
	if V != 0 {
		bR = c
		bS = V
		bT = W
		Y = l
		goto E
	}
	H = l - 12
	goto x
y:
	m.StepsLeft = b - 1
	cF = Fn3487(m, c, H)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		s = c
		t = H
		u = W
		v = l
		w = f
		x = n
		y = 0
		goto a
	}
	I = cF
	goto z
A:
	bM = I + 12
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	cI = base.B2i32(bN&32 == 0)
	if bN&32 == 0 {
		goto au
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = cJ
av:
	aG = cI
	X = bO
	goto B
au:
	bO = bM
	goto av
C:
	m.StepsLeft = b - 1
	cL = Fn1945(m, X)
	a = m.M
	b = m.StepsLeft
	bP = 1
	cM = m.G1
	if cM == bP {
		s = aG
		t = H
		u = X
		v = I
		w = f
		x = n
		y = bP
		goto a
	}
	bQ = cL
	goto D
F:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aH = 0
	if Y < aH {
		aI = aH
		goto h
	}
	bV = Y & 16777215
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	if cO <= bV {
		aI = aH
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bV*12)+uint32(_consts[1])))
	aI = cP
h:
	J = base.B2i32(bU&192 != 64)
	K = bU
	D = B + n
	E = aI
	goto G
H:
	bW = cQ
	goto I
J:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(j == 2) != 0 {
		goto aw
	}
	aQ = J
ax:
	dB = m.G1
	if dB == 0 {
		goto ay
	}
	aR = aQ
	goto K
aw:
	aJ = 0
	cS = m.G1
	if cS == 2 {
		goto az
	}
	L = D
	N = f
	r = E
	bX = aJ
aA:
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	aa = aJ
aC:
	c8 = m.G1
	if c8 == 0 {
		goto aD
	}
	g = bX
	bZ = aJ
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
aG:
	dc = m.G1
	b0 = 0
	if base.B2i32(dc == b0)|base.B2i32(aa == b0) != 0 {
		goto aH
	}
b:
	df = m.G1
	if df == 0 {
		goto aI
	}
	O = r
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	aK = L
aL:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(aa == 1) != 0 {
		goto aM
	}
aN:
	dk = m.G1
	if dk == 0 {
		goto aO
	}
	ab = aK
i:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	aL = ab
aQ:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(aa == 2) != 0 {
		goto aR
	}
	b3 = O
aS:
	dq = m.G1
	if dq == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dA = m.G1
	if dA == 1 {
		s = J
		t = K
		u = D
		v = E
		w = f
		x = n
		y = 2
		goto a
	}
	aQ = b4
	goto ax
az:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	cY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	L = cX
	N = cY
	r = cZ
	bX = c0
	goto aA
c:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aP
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = g
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	b4 = 0
	goto j
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aa = c7
	goto aC
aD:
	c9 = m.G0
	bY = c9 - 32
	m.G0 = bY
	g = bY
	bZ = base.B2i32(r == 0)
	goto aE
aF:
	if bZ != 0 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if db != 0 {
		goto b
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	dd = Fn1943(m, r)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		aN = L
		aO = r
		aP = 0
		goto c
	}
	goto b
aI:
	m.StepsLeft = b - 1
	dg = Fn1940(m, r)
	a = m.M
	b = m.StepsLeft
	O = dg
	goto aJ
aK:
	if L != 0 {
		ab = L
		goto i
	}
	b1 = 16957783
	if N == 0 {
		ab = b1
		goto i
	}
	aK = b1
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2333(m, 16875834, 582, 16807881, 16909794)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	dj = m.G1
	if dj == b2 {
		aN = aK
		aO = O
		aP = b2
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = N
	dm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O<<22 | -1073733627
	aL = g + 12
	goto aQ
aR:
	aM = 1
	m.StepsLeft = b - 1
	do = Fn5219(m, aL, aM, aM)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == aM {
		aN = aL
		aO = O
		aP = 2
		goto c
	}
	b3 = do
	goto aS
aT:
	m.G0 = g + 32
	b4 = b3
	goto j
ay:
	m.StepsLeft = b
	return aQ
L:
	b5 = 0
	dD = m.G1
	if dD == 2 {
		goto aU
	}
	ae = D
	aS = f
	aT = E
	b6 = b5
aV:
	dM = m.G1
	if dM == 2 {
		goto aW
	}
	b7 = b5
aX:
	dT = m.G1
	if dT == 0 {
		goto aY
	}
	aU = b6
aZ:
	dV = m.G1
	b8 = 0
	if base.B2i32(dV == b8)|base.B2i32(b7 == b8) != 0 {
		goto a0
	}
	b9 = ae
a1:
	dY = m.G1
	if dY == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d8 = m.G1
	if d8 == 1 {
		s = aR
		t = K
		u = D
		v = E
		w = f
		x = n
		y = 3
		goto a
	}
	o = ca
	goto M
aU:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ad)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = dI
	aS = dJ
	aT = dK
	b6 = dL
	goto aV
a3:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aU
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	ca = 0
	goto k
aW:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	b7 = dS
	goto aX
aY:
	dU = *(*int32)(unsafe.Add(a, _consts[4]))
	aU = dU
	goto aZ
a0:
	m.StepsLeft = b - 1
	dW = Fn5236(m, aU, ae, aS, aT)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto a3
	}
	b9 = dW
	goto a1
a2:
	ca = b9
	goto k
N:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if aV < 0 {
		goto a4
	}
	cb = aV
a5:
	ag = base.B2i32(cb&64 == 0)
	aW = aV
	goto O
a4:
	if o == 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
l:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cb = ea
	goto a5
P:
	cc = eb
	goto Q
R:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 4) != 0 {
		goto a6
	}
	cd = o
a7:
	aX = cd
	goto S
a6:
	m.StepsLeft = b - 1
	ed = Fn5217(m, o)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = ag
		t = K
		u = o
		v = aW
		w = f
		x = n
		y = 4
		goto a
	}
	cd = ed
	goto a7
T:
	m.StepsLeft = b
	return aX
U:
	eh = *(*int32)(unsafe.Add(a, _consts[47]))
	am = eh
	goto V
W:
	m.StepsLeft = b - 1
	Fn2311(m, am, 16860786, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		s = am
		t = ah
		u = ai
		v = aj
		w = ak
		x = al
		y = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	em = *(*int32)(unsafe.Add(a, _consts[47]))
	a5 = em
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2311(m, a5, 16860786, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		s = a5
		t = a0
		u = a1
		v = a2
		w = a3
		x = a4
		y = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, hQ, hR, hS, hT, hU, e, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, aK, aL, q, dk, bI, bJ, dl, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ic, id, ie, ig, ih, ii, ij int32
	var u, ik, dm, bU, d, bV, il, dn, bW, im, in, io, ip, iq, bX, ir int32
	var is, it, aM, do, dp, iu, iv, iw, ix, iy, iz, iA, dq, iB, dr, aN int32
	var z, iC, ds, bY, bZ, b0, iD, dt, iE, iF, aO, iG, iH, du, dv, dw int32
	var iI, dx, iJ, dy, iK, iL, iM, iN, iO, iP, b1, iQ, iR, iS, dz, iT int32
	var c, iU, iV, dA, ak, aP, dB, dC, b2, iW, aQ, dD, dE, b3, aR, b4 int32
	var b5, b6, aS, dF, aT, aU, al, dG, aV, dH, dI, dJ, dK, o, r, p int32
	var s, t, k, g, l, dL, h, i, am, an, ao, iX, aW, iY, dM, iZ int32
	var i0, A, Y, dN, v, dO, aX, dP, dQ, b7, b8, dR, aY, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, b9, i1, d7, i2 int32
	var d8, i3, d9, ap, ca, ea, cb, aZ, a0, a1, eb, ec, ed, ee, ef, cc int32
	var cd, ce, cf, a2, eg, eh, ei, cg, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ch, Z, a3, B, ci, ex, i4, aq, i5, ey int32
	var i6, ez, i7, eA, cj, eB, aa, ar, a4, eC, i8, eD, i9, eE, ja, eF int32
	var ck, eG, eH, eI, eJ, eK, jb, a5, n, as, C, jc, jd, eL, je, eM int32
	var jf, jg, ab, eN, w, eO, a6, eP, eQ, cl, cm, eR, a7, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, cn, jh, e7, ji int32
	var e8, jj, e9, at, co, fa, cp, a8, a9, ba, fb, fc, fd, fe, ff, cq int32
	var cr, cs, ct, bb, fg, fh, fi, cu, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, cv, ac, bc, D, cw, fx, jk, au, jl, fy int32
	var jm, fz, jn, fA, cx, fB, ad, av, bd, fC, jo, fD, jp, fE, jq, fF int32
	var cy, fG, fH, fI, fJ, fK, jr, fL, be, aw, ax, js, jt, ju, cz, jv int32
	var cA, ay, az, aA, jw, jx, ae, fM, x, fN, bf, fO, fP, cB, cC, fQ int32
	var bg, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var cD, jy, f6, jz, f7, jA, f8, aB, cE, f9, cF, bh, bi, bj, ga, gb int32
	var gc, gd, ge, cG, cH, cI, cJ, bk, gf, gg, gh, cK, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, cL, af, bl, E, cM, gx int32
	var jB, aC, jC, gy, jD, gz, jE, gA, cN, gB, ag, aD, bm, gC, jF, gD int32
	var jG, gE, jH, gF, cO, gG, gH, gI, gJ, gK, gL, jI, bn, aE, aF, aG int32
	var jJ, jK, jL, gM, jM, bo, jN, F, ah, gN, y, gO, bp, gP, gQ, cP int32
	var cQ, gR, bq, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, cR, jO, g7, jP, g8, jQ, g9, aH, cS, ha, cT, br, bs, bt int32
	var hb, hc, hd, he, hf, cU, cV, cW, cX, bu, hg, hh, hi, cY, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, cZ, ai, bv, G int32
	var c0, hx, jR, aI, jS, hy, jT, hz, jU, hA, c1, hB, aj, aJ, bw, hC int32
	var jV, hD, jW, hE, jX, hF, c2, hG, hH, hI, hJ, hK, jY, hL, bx, by int32
	var bz, jZ, j0, j1, hM, hN, hO, hP, j2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, j3, j4, j5, db, dc, dd, de, df, dg, dh, di, j6, j7, j8, bA int32
	var bB, bC, bD, bE, bF, bG, bH, j9, dj, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, ka, kb, kc, kd, ke, kf, f int32
	var kg, kh, ki int32
	_, _, _, _ = i4, jk, jB, jR
	j = 0
	hQ = m.G1
	if hQ == 2 {
		goto P
	}
	aK = l0
	aL = l1
	q = l2
	dk = j
	bI = j
	bJ = j
	dl = j
	bK = j
	bL = j
	bM = j
	bN = j
	bO = j
	bP = j
	bQ = j
	bR = j
	bS = j
	bT = j
Q:
	ic = m.G1
	if ic == 2 {
		goto R
	}
	u = j
S:
	ik = m.G1
	if ik == 0 {
		goto T
	}
	d = dk
	bV = dl
U:
	il = m.G1
	dn = 0
	if base.B2i32(il == dn)|base.B2i32(u == dn) != 0 {
		goto V
	}
	c = bK
W:
	iU = m.G1
	if iU == 0 {
		goto X
	}
	dI = aL
	dJ = bJ
	dK = bV
	o = bL
	r = bN
	p = bP
	s = bQ
	t = bR
	k = bT
Y:
	g = aK
	l = dI
	dL = bI
	h = dJ
	i = dK
	am = bM
	an = bO
	ao = bS
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = m.G1
	if iX != 0 {
		goto aa
	}
	aW = base.B2i32(uint32(l) < uint32(c))
ab:
	iY = m.G1
	if iY == 0 {
		goto ac
	}
	a5 = aW
	n = am
	as = an
	C = ao
ad:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(u == 1) != 0 {
		goto ae
	}
	eM = a5
af:
	jf = m.G1
	if jf == 0 {
		goto ag
	}
	be = eM
	aw = n
	ax = as
ah:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(u == 2) != 0 {
		goto ai
	}
	cz = be
aj:
	jv = m.G1
	if jv == 0 {
		bA = g
		bB = l
		bC = cz
		bD = h
		bE = i
		bF = aw
		bG = ax
		bH = C
		goto b
	}
	cA = cz
	ay = aw
	az = ax
	aA = C
ak:
	jw = m.G1
	if jw == 0 {
		goto al
	}
	bn = l
	aE = cA
	aF = h
	aG = i
am:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(u == 3) != 0 {
		goto an
	}
	gM = bn
ao:
	jM = m.G1
	if jM != 0 {
		goto ap
	}
	bo = base.B2i32(o == 0)
aq:
	jN = m.G1
	if jN == 0 {
		goto ar
	}
	bx = g
	by = bo
	bz = aF
as:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(u == 4) != 0 {
		goto at
	}
	hM = bx
au:
	hN = hM
	hO = by
	hP = bz
av:
	j2 = m.G1
	if j2 == 0 {
		goto aw
	}
	c3 = hN
	c4 = hO
	c5 = aE
	c6 = hP
	c7 = aG
	c8 = ay
	c9 = az
	da = aA
ax:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(u == 5) != 0 {
		goto ay
	}
az:
	j5 = m.G1
	if j5 == 0 {
		goto aA
	}
	db = c3
	dc = c4
	dd = c5
	de = c6
	df = c7
	dg = c8
	dh = c9
	di = da
aB:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(u == 6) != 0 {
		goto aC
	}
aD:
	j8 = m.G1
	if j8 == 0 {
		goto aE
	}
	bA = db
	bB = dc
	bC = dd
	bD = de
	bE = df
	bF = dg
	bG = dh
	bH = di
b:
	j9 = m.G1
	if j9 == 0 {
		goto aF
	}
	m.StepsLeft = b
	return
P:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 68
	hU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	hW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = hV
	aL = ib
	q = hW
	dk = hX
	bI = hY
	bJ = hZ
	dl = h0
	bK = h1
	bL = h2
	bM = h3
	bN = h4
	bO = h5
	bP = h6
	bQ = h7
	bR = h8
	bS = h9
	bT = ia
	goto Q
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = X
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = W
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 68
	m.StepsLeft = b
	return
R:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	u = ij
	goto S
T:
	dm = m.G0
	bU = dm - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU))) = aL
	d = bU
	bV = dm
	goto U
V:
	bW = 0
	im = m.G1
	if im == 2 {
		goto aG
	}
	aM = d
	do = bW
	dp = bW
aH:
	iu = m.G1
	if iu == 2 {
		goto aI
	}
	dq = bW
aJ:
	iB = m.G1
	if iB == 0 {
		goto aK
	}
	aN = do
	z = dp
aL:
	iC = m.G1
	if iC == 0 {
		goto aM
	}
	b0 = aN
aN:
	iD = m.G1
	dt = 0
	if base.B2i32(iD == dt)|base.B2i32(dq == dt) != 0 {
		goto aO
	}
	aO = z
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	du = b0
aR:
	dv = du
	dw = aO
aS:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iT = m.G1
	if iT == 1 {
		H = aK
		I = aL
		J = bI
		K = bJ
		L = bV
		N = bK
		O = bL
		P = bM
		Q = bN
		R = bO
		S = bP
		T = bQ
		U = bR
		V = bS
		W = bT
		X = 0
		goto a
	}
	c = dz
	goto W
aG:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bX)))
	is = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	it = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aM = ir
	do = it
	dp = is
	goto aH
aU:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aM
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = b0
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 12
	dz = 0
	goto h
aI:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dq = iA
	goto aJ
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = base.B2i32(dr == 0)
	z = dr
	goto aL
aM:
	if aN != 0 {
		bZ = aN
		goto i
	}
	ds = z & 3
	if ds != 0 {
		bZ = ds
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if bY&31 == 5 {
		dv = bY
		dw = z
		goto aS
	}
	bZ = bY
i:
	b0 = bZ
	goto aN
aO:
	m.StepsLeft = b - 1
	iE = Fn4071(m, z, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto aU
	}
	aO = iE
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO
	iH = *(*int32)(unsafe.Add(a, uint32(aO)))
	du = iH
	goto aR
aT:
	dx = dw + 12
	if dv&8192 != 0 {
		goto aV
	}
	dy = dx
aW:
	dz = dy
	goto h
aV:
	iJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = iJ
	goto aW
X:
	iV = *(*int32)(unsafe.Add(a, uint32(d)))
	dA = *(*int32)(unsafe.Add(a, uint32(iV+8)))
	ak = dA + c
	if uint32(c) < uint32(ak) {
		goto aX
	}
	b2 = ak
aY:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	aQ = b2
	dD = iW
aZ:
	dE = 0
	if dD&255 == 46 {
		goto a0
	}
	al = dE
	dG = dE
a1:
	if al != 0 {
		goto a2
	}
	aV = ak
a3:
	dH = 1
	dI = aV - dH
	dJ = ak - aV
	dK = al - aV
	o = al
	r = dG
	p = q & dH
	s = d + 13
	t = aK + 240
	k = dA
	goto Y
aX:
	aP = ak
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dB&254 == 46 {
		aQ = aP
		dD = dB
		goto aZ
	}
	dC = aP - 1
	if uint32(c) < uint32(dC) {
		aP = dC
		goto a4
	}
	b2 = c
	goto aY
a0:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if aR == 0 {
		aT = b3
		aU = aR
		goto c
	}
	if b3 != aR {
		aT = b3
		aU = aR
		goto c
	}
	b4 = aQ + 1
	b5 = 16876725
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if aS == 0 {
		aT = b6
		aU = aS
		goto c
	}
	dF = 1
	if b6 == aS {
		b4 = b4 + dF
		b5 = b5 + dF
		goto a5
	}
	aT = b6
	aU = aS
c:
	al = aQ
	dG = base.B2i32(aU-aT == 0)
	goto a1
a2:
	aV = al
	goto a3
aa:
	aW = dL
	goto ab
ac:
	if aW != 0 {
		cA = aW
		ay = am
		az = an
		aA = ao
		goto ak
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	iZ = base.B2i32(dM != 47)
	if dM != 47 {
		bA = g
		bB = l
		bC = iZ
		bD = h
		bE = i
		bF = am
		bG = an
		bH = ao
		goto b
	}
	i0 = base.B2i32(p == 0)
	if p == 0 {
		c3 = g
		c4 = l
		c5 = i0
		c6 = h
		c7 = i
		c8 = am
		c9 = an
		da = ao
		goto ax
	}
	A = l + 1
	Y = -22609762
	dN = 0
	if uint32(h) < 4 {
		goto a6
	}
	v = A & 3
	switch v - 1 {
	case 0:
		goto a7
	case 1:
		d7 = dN
		goto j
	case 2:
		d8 = dN
		goto k
	default:
	}
	dO = 4
	aX = h - dO
	if aX&dO != 0 {
		goto a8
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	dQ = int32(uint32(dP*-862048943)>>15) | dP*1520566272 ^ Y
	b7 = l + 5
	b8 = int32(uint32(dQ*461845907)>>21) | dQ*967612416
	dR = aX
a9:
	if uint32(aX) < 4 {
		aa = b7
		ar = b8
		a4 = aX
		goto d
	}
	aY = b7
	dS = b8
	dT = dR
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	dV = -862048943
	dW = 15
	dX = 1520566272
	dY = *(*int32)(unsafe.Add(a, uint32(aY)))
	dZ = int32(uint32(dY*dV)>>(uint(dW)%32)) | dY*dX ^ dS
	d0 = 461845907
	d1 = 21
	d2 = 967612416
	d3 = int32(uint32(dU*dV)>>(uint(dW)%32)) | dU*dX ^ (int32(uint32(dZ*d0)>>(uint(d1)%32)) | dZ*d2)
	d4 = int32(uint32(d3*d0)>>(uint(d1)%32)) | d3*d2
	d5 = 8
	d6 = aY + d5
	b9 = dT - d5
	if 3 < uint32(b9) {
		aY = d6
		dS = d4
		dT = b9
		goto ba
	}
	aa = d6
	ar = d4
	a4 = b9
d:
	eC = 0
	switch a4 - 1 {
	case 0:
		eE = eC
		goto l
	case 1:
		eD = eC
		goto m
	case 2:
		goto bb
	default:
		eG = ar
	}
bc:
	eH = h ^ eG
	eI = 16
	eJ = (int32(uint32(eH)>>(uint(eI)%32)) ^ eH) * -2048144789
	eK = (int32(uint32(eJ)>>13) ^ eJ) * -1028477387
	jb = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	a5 = int32(uint32(eK)>>(uint(eI)%32)) ^ eK
	n = A
	as = jb
	C = d + 4
	goto ad
n:
	eG = (eF ^ ck - base.I32_rotl(ck, int32(7))) * 461845907
	goto bc
a6:
	aa = A
	ar = Y
	a4 = h
	goto d
k:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	d9 = 3
	ap = v << (uint(d9) % 32)
	ca = (d8 | i3) << (uint(ap) % 32)
	ea = 4
	cb = ea - v
	aZ = cb << (uint(d9) % 32)
	a0 = A + cb
	a1 = h - cb
	if uint32(a1) < uint32(ea) {
		Z = a0
		a3 = Y
		B = a1
		ci = ca
		goto o
	}
	eb = h + v
	if eb&4 == 0 {
		goto bd
	}
	cc = a0
	cd = Y
	ce = a1
	cf = ca
be:
	if eb&-4 == 8 {
		Z = cc
		a3 = cd
		B = ce
		ci = cf
		goto o
	}
	a2 = cc
	eg = cd
	eh = ce
	ei = cf
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	ej = *(*int32)(unsafe.Add(a, uint32(a2)))
	ek = int32(int64(cg<<(uint(aZ)%32)) | int64(int32(uint32(ej)>>(uint(ap)%32))))
	el = -862048943
	em = 15
	en = 1520566272
	eo = int32(int64(int32(uint32(ei)>>(uint(ap)%32))) | int64(ej<<(uint(aZ)%32)))
	ep = int32(uint32(eo*el)>>(uint(em)%32)) | eo*en ^ eg
	eq = 461845907
	er = 21
	es = 967612416
	et = int32(uint32(ek*el)>>(uint(em)%32)) | ek*en ^ (int32(uint32(ep*eq)>>(uint(er)%32)) | ep*es)
	eu = int32(uint32(et*eq)>>(uint(er)%32)) | et*es
	ev = 8
	ew = a2 + ev
	ch = eh - ev
	if 3 < uint32(ch) {
		a2 = ew
		eg = eu
		eh = ch
		ei = cg
		goto bf
	}
	Z = ew
	a3 = eu
	B = ch
	ci = cg
o:
	ex = 0
	i4 = base.B2i32(uint32(B) < uint32(v))
	if uint32(B) < uint32(v) {
		goto bg
	}
	aq = v
bh:
	switch aq - 1 {
	case 0:
		ez = ex
		goto p
	case 1:
		ey = ex
		goto q
	case 2:
		goto bi
	default:
		eA = aq
	}
bj:
	cj = int32(int64(eA<<(uint(aZ)%32)) | int64(int32(uint32(ci)>>(uint(ap)%32))))
	if uint32(B) < uint32(v) {
		eF = a3
		ck = cj
		goto n
	}
	eB = cj*1520566272 | int32(uint32(cj*-862048943)>>15) ^ a3
	aa = Z + aq
	ar = int32(uint32(eB*461845907)>>21) | eB*967612416
	a4 = B - aq
	goto d
j:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	d8 = i2<<8 | d7
	goto k
a7:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	d7 = i1 << 16
	goto j
a8:
	b7 = A
	b8 = Y
	dR = h
	goto a9
bd:
	ec = *(*int32)(unsafe.Add(a, uint32(a0)))
	ed = int32(int64(int32(uint32(ca)>>(uint(ap)%32))) | int64(ec<<(uint(aZ)%32)))
	ee = int32(uint32(ed*-862048943)>>15) | ed*1520566272 ^ Y
	ef = 4
	cc = a0 + ef
	cd = int32(uint32(ee*461845907)>>21) | ee*967612416
	ce = a1 - ef
	cf = ec
	goto be
bg:
	aq = B
	goto bh
p:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	eA = ez | i7
	goto bj
q:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	ez = i6<<8 | ey
	goto p
bi:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	ey = i5 << 16
	goto q
l:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eF = ar
	ck = eE | ja
	goto n
m:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	eE = i9<<8 | eD
	goto l
bb:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	eD = i8 << 16
	goto m
ae:
	m.StepsLeft = b - 1
	jd = Fn5194(m, as, a5, 2444, C)
	a = m.M
	b = m.StepsLeft
	eL = 1
	je = m.G1
	if je == eL {
		H = g
		I = l
		J = a5
		K = h
		L = i
		N = c
		O = o
		P = n
		Q = r
		R = as
		S = p
		T = s
		U = t
		V = C
		W = k
		X = eL
		goto a
	}
	eM = jd
	goto af
ag:
	jg = base.B2i32(o == 0)
	if o == 0 {
		bA = g
		bB = l
		bC = jg
		bD = h
		bE = i
		bF = n
		bG = as
		bH = C
		goto b
	}
	ab = -22609762
	eN = 0
	if uint32(i) < 4 {
		goto bk
	}
	w = n & 3
	switch w - 1 {
	case 0:
		goto bl
	case 1:
		e7 = eN
		goto r
	case 2:
		e8 = eN
		goto s
	default:
	}
	eO = 4
	a6 = i - eO
	if a6&eO != 0 {
		goto bm
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	eQ = int32(uint32(eP*-862048943)>>15) | eP*1520566272 ^ ab
	cl = n + 4
	cm = int32(uint32(eQ*461845907)>>21) | eQ*967612416
	eR = a6
bn:
	if uint32(a6) < 4 {
		ad = cl
		av = cm
		bd = a6
		goto e
	}
	a7 = cl
	eS = cm
	eT = eR
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	eV = -862048943
	eW = 15
	eX = 1520566272
	eY = *(*int32)(unsafe.Add(a, uint32(a7)))
	eZ = int32(uint32(eY*eV)>>(uint(eW)%32)) | eY*eX ^ eS
	e0 = 461845907
	e1 = 21
	e2 = 967612416
	e3 = int32(uint32(eU*eV)>>(uint(eW)%32)) | eU*eX ^ (int32(uint32(eZ*e0)>>(uint(e1)%32)) | eZ*e2)
	e4 = int32(uint32(e3*e0)>>(uint(e1)%32)) | e3*e2
	e5 = 8
	e6 = a7 + e5
	cn = eT - e5
	if 3 < uint32(cn) {
		a7 = e6
		eS = e4
		eT = cn
		goto bo
	}
	ad = e6
	av = e4
	bd = cn
e:
	fC = 0
	switch bd - 1 {
	case 0:
		fE = fC
		goto t
	case 1:
		fD = fC
		goto u
	case 2:
		goto bp
	default:
		fG = av
	}
bq:
	fH = i ^ fG
	fI = 16
	fJ = (int32(uint32(fH)>>(uint(fI)%32)) ^ fH) * -2048144789
	fK = (int32(uint32(fJ)>>13) ^ fJ) * -1028477387
	jr = *(*int32)(unsafe.Add(a, uint32(t)))
	fL = 0
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fL)
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(fL)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	be = int32(uint32(fK)>>(uint(fI)%32)) ^ fK
	aw = d + 4
	ax = jr
	goto ah
v:
	fG = (fF ^ cy - base.I32_rotl(cy, int32(7))) * 461845907
	goto bq
bk:
	ad = n
	av = ab
	bd = i
	goto e
s:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	e9 = 3
	at = w << (uint(e9) % 32)
	co = (e8 | jj) << (uint(at) % 32)
	fa = 4
	cp = fa - w
	a8 = cp << (uint(e9) % 32)
	a9 = n + cp
	ba = i - cp
	if uint32(ba) < uint32(fa) {
		ac = a9
		bc = ab
		D = ba
		cw = co
		goto w
	}
	fb = i + w
	if fb&4 == 0 {
		goto br
	}
	cq = a9
	cr = ab
	cs = ba
	ct = co
bs:
	if fb&-4 == 8 {
		ac = cq
		bc = cr
		D = cs
		cw = ct
		goto w
	}
	bb = cq
	fg = cr
	fh = cs
	fi = ct
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	fk = int32(int64(cu<<(uint(a8)%32)) | int64(int32(uint32(fj)>>(uint(at)%32))))
	fl = -862048943
	fm = 15
	fn = 1520566272
	fo = int32(int64(int32(uint32(fi)>>(uint(at)%32))) | int64(fj<<(uint(a8)%32)))
	fp = int32(uint32(fo*fl)>>(uint(fm)%32)) | fo*fn ^ fg
	fq = 461845907
	fr = 21
	fs = 967612416
	ft = int32(uint32(fk*fl)>>(uint(fm)%32)) | fk*fn ^ (int32(uint32(fp*fq)>>(uint(fr)%32)) | fp*fs)
	fu = int32(uint32(ft*fq)>>(uint(fr)%32)) | ft*fs
	fv = 8
	fw = bb + fv
	cv = fh - fv
	if 3 < uint32(cv) {
		bb = fw
		fg = fu
		fh = cv
		fi = cu
		goto bt
	}
	ac = fw
	bc = fu
	D = cv
	cw = cu
w:
	fx = 0
	jk = base.B2i32(uint32(D) < uint32(w))
	if uint32(D) < uint32(w) {
		goto bu
	}
	au = w
bv:
	switch au - 1 {
	case 0:
		fz = fx
		goto x
	case 1:
		fy = fx
		goto y
	case 2:
		goto bw
	default:
		fA = au
	}
bx:
	cx = int32(int64(fA<<(uint(a8)%32)) | int64(int32(uint32(cw)>>(uint(at)%32))))
	if uint32(D) < uint32(w) {
		fF = bc
		cy = cx
		goto v
	}
	fB = cx*1520566272 | int32(uint32(cx*-862048943)>>15) ^ bc
	ad = ac + au
	av = int32(uint32(fB*461845907)>>21) | fB*967612416
	bd = D - au
	goto e
r:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	e8 = ji<<8 | e7
	goto s
bl:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	e7 = jh << 16
	goto r
bm:
	cl = n
	cm = ab
	eR = i
	goto bn
br:
	fc = *(*int32)(unsafe.Add(a, uint32(a9)))
	fd = int32(int64(int32(uint32(co)>>(uint(at)%32))) | int64(fc<<(uint(a8)%32)))
	fe = int32(uint32(fd*-862048943)>>15) | fd*1520566272 ^ ab
	ff = 4
	cq = a9 + ff
	cr = int32(uint32(fe*461845907)>>21) | fe*967612416
	cs = ba - ff
	ct = fc
	goto bs
bu:
	au = D
	goto bv
x:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	fA = fz | jn
	goto bx
y:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	fz = jm<<8 | fy
	goto x
bw:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	fy = jl << 16
	goto y
t:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	fF = av
	cy = fE | jq
	goto v
u:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	fE = jp<<8 | fD
	goto t
bp:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	fD = jo << 16
	goto u
ai:
	m.StepsLeft = b - 1
	jt = Fn5194(m, ax, be, 2444, aw)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		H = g
		I = l
		J = be
		K = h
		L = i
		N = c
		O = o
		P = aw
		Q = r
		R = ax
		S = p
		T = s
		U = t
		V = C
		W = k
		X = 2
		goto a
	}
	cz = jt
	goto aj
al:
	jx = base.B2i32(p == 0)
	if p == 0 {
		db = g
		dc = jx
		dd = cA
		de = h
		df = i
		dg = ay
		dh = az
		di = aA
		goto aB
	}
	ae = -22609762
	fM = 0
	if uint32(k) < 4 {
		goto by
	}
	x = c & 3
	switch x - 1 {
	case 0:
		goto bz
	case 1:
		f6 = fM
		goto z
	case 2:
		f7 = fM
		goto A
	default:
	}
	fN = 4
	bf = k - fN
	if bf&fN != 0 {
		goto bA
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	fP = int32(uint32(fO*-862048943)>>15) | fO*1520566272 ^ ae
	cB = c + 4
	cC = int32(uint32(fP*461845907)>>21) | fP*967612416
	fQ = bf
bB:
	if uint32(bf) < 4 {
		ag = cB
		aD = cC
		bm = bf
		goto f
	}
	bg = cB
	fR = cC
	fS = fQ
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	fU = -862048943
	fV = 15
	fW = 1520566272
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	fY = int32(uint32(fX*fU)>>(uint(fV)%32)) | fX*fW ^ fR
	fZ = 461845907
	f0 = 21
	f1 = 967612416
	f2 = int32(uint32(fT*fU)>>(uint(fV)%32)) | fT*fW ^ (int32(uint32(fY*fZ)>>(uint(f0)%32)) | fY*f1)
	f3 = int32(uint32(f2*fZ)>>(uint(f0)%32)) | f2*f1
	f4 = 8
	f5 = bg + f4
	cD = fS - f4
	if 3 < uint32(cD) {
		bg = f5
		fR = f3
		fS = cD
		goto bC
	}
	ag = f5
	aD = f3
	bm = cD
f:
	gC = 0
	switch bm - 1 {
	case 0:
		gE = gC
		goto B
	case 1:
		gD = gC
		goto C
	case 2:
		goto bD
	default:
		gG = aD
	}
bE:
	gH = k ^ gG
	gI = 16
	gJ = (int32(uint32(gH)>>(uint(gI)%32)) ^ gH) * -2048144789
	gK = (int32(uint32(gJ)>>13) ^ gJ) * -1028477387
	gL = g + 240
	jI = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	bn = int32(uint32(gK)>>(uint(gI)%32)) ^ gK
	aE = d + 4
	aF = jI
	aG = gL
	goto am
D:
	gG = (gF ^ cO - base.I32_rotl(cO, int32(7))) * 461845907
	goto bE
by:
	ag = c
	aD = ae
	bm = k
	goto f
A:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f8 = 3
	aB = x << (uint(f8) % 32)
	cE = (f7 | jA) << (uint(aB) % 32)
	f9 = 4
	cF = f9 - x
	bh = cF << (uint(f8) % 32)
	bi = c + cF
	bj = k - cF
	if uint32(bj) < uint32(f9) {
		af = bi
		bl = ae
		E = bj
		cM = cE
		goto E
	}
	ga = k + x
	if ga&4 == 0 {
		goto bF
	}
	cG = bi
	cH = ae
	cI = bj
	cJ = cE
bG:
	if ga&-4 == 8 {
		af = cG
		bl = cH
		E = cI
		cM = cJ
		goto E
	}
	bk = cG
	gf = cH
	gg = cI
	gh = cJ
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	gj = int32(int64(cK<<(uint(bh)%32)) | int64(int32(uint32(gi)>>(uint(aB)%32))))
	gk = -862048943
	gl = 15
	gm = 1520566272
	gn = int32(int64(int32(uint32(gh)>>(uint(aB)%32))) | int64(gi<<(uint(bh)%32)))
	gp = int32(uint32(gn*gk)>>(uint(gl)%32)) | gn*gm ^ gf
	gq = 461845907
	gr = 21
	gs = 967612416
	gt = int32(uint32(gj*gk)>>(uint(gl)%32)) | gj*gm ^ (int32(uint32(gp*gq)>>(uint(gr)%32)) | gp*gs)
	gu = int32(uint32(gt*gq)>>(uint(gr)%32)) | gt*gs
	gv = 8
	gw = bk + gv
	cL = gg - gv
	if 3 < uint32(cL) {
		bk = gw
		gf = gu
		gg = cL
		gh = cK
		goto bH
	}
	af = gw
	bl = gu
	E = cL
	cM = cK
E:
	gx = 0
	jB = base.B2i32(uint32(E) < uint32(x))
	if uint32(E) < uint32(x) {
		goto bI
	}
	aC = x
bJ:
	switch aC - 1 {
	case 0:
		gz = gx
		goto F
	case 1:
		gy = gx
		goto G
	case 2:
		goto bK
	default:
		gA = aC
	}
bL:
	cN = int32(int64(gA<<(uint(bh)%32)) | int64(int32(uint32(cM)>>(uint(aB)%32))))
	if uint32(E) < uint32(x) {
		gF = bl
		cO = cN
		goto D
	}
	gB = cN*1520566272 | int32(uint32(cN*-862048943)>>15) ^ bl
	ag = af + aC
	aD = int32(uint32(gB*461845907)>>21) | gB*967612416
	bm = E - aC
	goto f
z:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	f7 = jz<<8 | f6
	goto A
bz:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	f6 = jy << 16
	goto z
bA:
	cB = c
	cC = ae
	fQ = k
	goto bB
bF:
	gb = *(*int32)(unsafe.Add(a, uint32(bi)))
	gc = int32(int64(int32(uint32(cE)>>(uint(aB)%32))) | int64(gb<<(uint(bh)%32)))
	gd = int32(uint32(gc*-862048943)>>15) | gc*1520566272 ^ ae
	ge = 4
	cG = bi + ge
	cH = int32(uint32(gd*461845907)>>21) | gd*967612416
	cI = bj - ge
	cJ = gb
	goto bG
bI:
	aC = E
	goto bJ
F:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	gA = gz | jE
	goto bL
G:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	gz = jD<<8 | gy
	goto F
bK:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(af+2))))
	gy = jC << 16
	goto G
B:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	gF = aD
	cO = gE | jH
	goto D
C:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	gE = jG<<8 | gD
	goto B
bD:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	gD = jF << 16
	goto C
an:
	m.StepsLeft = b - 1
	jK = Fn5194(m, aF, bn, 2444, aE)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		H = g
		I = bn
		J = aE
		K = aF
		L = aG
		N = c
		O = o
		P = ay
		Q = r
		R = az
		S = p
		T = s
		U = t
		V = aA
		W = k
		X = 3
		goto a
	}
	gM = jK
	goto ao
ap:
	bo = gM
	goto aq
ar:
	if bo != 0 {
		hN = g
		hO = bo
		hP = aF
		goto av
	}
	F = o - c
	ah = -22609762
	gN = 0
	if uint32(F) < 4 {
		goto bM
	}
	y = c & 3
	switch y - 1 {
	case 0:
		goto bN
	case 1:
		g7 = gN
		goto H
	case 2:
		g8 = gN
		goto I
	default:
	}
	gO = 4
	bp = F - gO
	if bp&gO != 0 {
		goto bO
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)))
	gQ = int32(uint32(gP*-862048943)>>15) | gP*1520566272 ^ ah
	cP = c + 4
	cQ = int32(uint32(gQ*461845907)>>21) | gQ*967612416
	gR = bp
bP:
	if uint32(bp) < 4 {
		aj = cP
		aJ = cQ
		bw = bp
		goto g
	}
	bq = cP
	gS = cQ
	gT = gR
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	gV = -862048943
	gW = 15
	gX = 1520566272
	gY = *(*int32)(unsafe.Add(a, uint32(bq)))
	gZ = int32(uint32(gY*gV)>>(uint(gW)%32)) | gY*gX ^ gS
	g0 = 461845907
	g1 = 21
	g2 = 967612416
	g3 = int32(uint32(gU*gV)>>(uint(gW)%32)) | gU*gX ^ (int32(uint32(gZ*g0)>>(uint(g1)%32)) | gZ*g2)
	g4 = int32(uint32(g3*g0)>>(uint(g1)%32)) | g3*g2
	g5 = 8
	g6 = bq + g5
	cR = gT - g5
	if 3 < uint32(cR) {
		bq = g6
		gS = g4
		gT = cR
		goto bQ
	}
	aj = g6
	aJ = g4
	bw = cR
g:
	hC = 0
	switch bw - 1 {
	case 0:
		hE = hC
		goto J
	case 1:
		hD = hC
		goto K
	case 2:
		goto bR
	default:
		hG = aJ
	}
bS:
	hH = F ^ hG
	hI = 16
	hJ = (int32(uint32(hH)>>(uint(hI)%32)) ^ hH) * -2048144789
	hK = (int32(uint32(hJ)>>13) ^ hJ) * -1028477387
	jY = *(*int32)(unsafe.Add(a, uint32(aG)))
	hL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(hL)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(hL)
	bx = d + 4
	by = int32(uint32(hK)>>(uint(hI)%32)) ^ hK
	bz = jY
	goto as
L:
	hG = (hF ^ c2 - base.I32_rotl(c2, int32(7))) * 461845907
	goto bS
bM:
	aj = c
	aJ = ah
	bw = F
	goto g
I:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g9 = 3
	aH = y << (uint(g9) % 32)
	cS = (g8 | jQ) << (uint(aH) % 32)
	ha = 4
	cT = ha - y
	br = cT << (uint(g9) % 32)
	bs = c + cT
	bt = F - cT
	if uint32(bt) < uint32(ha) {
		ai = bs
		bv = ah
		G = bt
		c0 = cS
		goto M
	}
	hb = F + y
	if hb&4 == 0 {
		goto bT
	}
	cU = bs
	cV = ah
	cW = bt
	cX = cS
bU:
	if hb&-4 == 8 {
		ai = cU
		bv = cV
		G = cW
		c0 = cX
		goto M
	}
	bu = cU
	hg = cV
	hh = cW
	hi = cX
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	hj = *(*int32)(unsafe.Add(a, uint32(bu)))
	hk = int32(int64(cY<<(uint(br)%32)) | int64(int32(uint32(hj)>>(uint(aH)%32))))
	hl = -862048943
	hm = 15
	hn = 1520566272
	ho = int32(int64(int32(uint32(hi)>>(uint(aH)%32))) | int64(hj<<(uint(br)%32)))
	hp = int32(uint32(ho*hl)>>(uint(hm)%32)) | ho*hn ^ hg
	hq = 461845907
	hr = 21
	hs = 967612416
	ht = int32(uint32(hk*hl)>>(uint(hm)%32)) | hk*hn ^ (int32(uint32(hp*hq)>>(uint(hr)%32)) | hp*hs)
	hu = int32(uint32(ht*hq)>>(uint(hr)%32)) | ht*hs
	hv = 8
	hw = bu + hv
	cZ = hh - hv
	if 3 < uint32(cZ) {
		bu = hw
		hg = hu
		hh = cZ
		hi = cY
		goto bV
	}
	ai = hw
	bv = hu
	G = cZ
	c0 = cY
M:
	hx = 0
	jR = base.B2i32(uint32(G) < uint32(y))
	if uint32(G) < uint32(y) {
		goto bW
	}
	aI = y
bX:
	switch aI - 1 {
	case 0:
		hz = hx
		goto N
	case 1:
		hy = hx
		goto O
	case 2:
		goto bY
	default:
		hA = aI
	}
bZ:
	c1 = int32(int64(hA<<(uint(br)%32)) | int64(int32(uint32(c0)>>(uint(aH)%32))))
	if uint32(G) < uint32(y) {
		hF = bv
		c2 = c1
		goto L
	}
	hB = c1*1520566272 | int32(uint32(c1*-862048943)>>15) ^ bv
	aj = ai + aI
	aJ = int32(uint32(hB*461845907)>>21) | hB*967612416
	bw = G - aI
	goto g
H:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	g8 = jP<<8 | g7
	goto I
bN:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	g7 = jO << 16
	goto H
bO:
	cP = c
	cQ = ah
	gR = F
	goto bP
bT:
	hc = *(*int32)(unsafe.Add(a, uint32(bs)))
	hd = int32(int64(int32(uint32(cS)>>(uint(aH)%32))) | int64(hc<<(uint(br)%32)))
	he = int32(uint32(hd*-862048943)>>15) | hd*1520566272 ^ ah
	hf = 4
	cU = bs + hf
	cV = int32(uint32(he*461845907)>>21) | he*967612416
	cW = bt - hf
	cX = hc
	goto bU
bW:
	aI = G
	goto bX
N:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	hA = hz | jU
	goto bZ
O:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	hz = jT<<8 | hy
	goto N
bY:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	hy = jS << 16
	goto O
J:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	hF = aJ
	c2 = hE | jX
	goto L
K:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	hE = jW<<8 | hD
	goto J
bR:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	hD = jV << 16
	goto K
at:
	m.StepsLeft = b - 1
	j0 = Fn5194(m, bz, by, 2444, bx)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		H = bx
		I = by
		J = aE
		K = bz
		L = aG
		N = c
		O = o
		P = ay
		Q = r
		R = az
		S = p
		T = s
		U = t
		V = aA
		W = k
		X = 4
		goto a
	}
	hM = j0
	goto au
aw:
	m.G0 = d + 16
	m.StepsLeft = b
	return
ay:
	m.StepsLeft = b - 1
	Fn2314(m, q, 21)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		H = c3
		I = c4
		J = c5
		K = c6
		L = c7
		N = c
		O = o
		P = c8
		Q = r
		R = c9
		S = p
		T = s
		U = t
		V = da
		W = k
		X = 5
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn2314(m, q, 21)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		H = db
		I = dc
		J = dd
		K = de
		L = df
		N = c
		O = o
		P = dg
		Q = r
		R = dh
		S = p
		T = s
		U = t
		V = di
		W = k
		X = 6
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dj = 1
	g = bA
	l = bB - dj
	dL = bC
	h = bD + dj
	i = bE + dj
	am = bF
	an = bG
	ao = bH
	goto Z
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dO = Fn2663(m, 16, b3)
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
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	a9 = 16876725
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
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	be = 16876725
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
	ek = *(*int32)(unsafe.Add(a, _consts[5]))
	el = *(*int32)(unsafe.Add(a, uint32(ek+552)))
	S = el
	goto aC
aD:
	m.StepsLeft = b - 1
	en = Fn2695(m, S, bm, y)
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
	Fn2697(m)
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
	Fn2653(m)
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
	e0 = *(*int32)(unsafe.Add(a, _consts[5]))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+552)))
	U = e1
	goto aV
aW:
	m.StepsLeft = b - 1
	e3 = Fn2695(m, U, bv, z)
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
	Fn2697(m)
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
	Fn2653(m)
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
	fF = *(*int32)(unsafe.Add(a, _consts[5]))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+552)))
	W = fG
	goto be
bf:
	m.StepsLeft = b - 1
	fI = Fn2695(m, W, bF, A)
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
	Fn2697(m)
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
	Fn2653(m)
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
	Fn2314(m, B, 5)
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
	gu = *(*int32)(unsafe.Add(a, _consts[2]))
	bV = gu
	bW = a1
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2311(m, bV, 16916280, bW)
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
func Fn4135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bV = *(*int32)(unsafe.Add(a, _consts[51]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[52]))
	ci = base.B2i32(aQ == e)
	if aQ == e {
		aY = ci
		aZ = D
		goto aG
	}
	m.G0 = r + 16
	goto i
d:
	cj = *(*int32)(unsafe.Add(a, _consts[53]))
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
		s = 18598476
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
	aR = 18599684
aS:
	s = aR
	goto b
aQ:
	s = 18598472
	goto b
aP:
	s = 18598468
	goto b
aR:
	aR = 18598396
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
	Fn2311(m, E, 16927475, r)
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
	co = *(*int32)(unsafe.Add(a, _consts[53]))
	F = co
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2311(m, F, 16796734, 0)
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
	ct = *(*int32)(unsafe.Add(a, _consts[53]))
	ac = ct
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2311(m, ac, 16797109, 0)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn2673(m, H)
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
	c3 = Fn2663(m, a7, 12)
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
	c9 = Fn2663(m, ao, 12)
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
	Fn2721(m, c, d)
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
	Fn1663(m, c)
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
	dv = Fn1678(m, c, p)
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
	dS = *(*int32)(unsafe.Add(a, _consts[54]))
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
	dV = Fn5582(m, 16867213, 9)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = z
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
	d0 = Fn6295(m, ay, P, az, y)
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
	ee = *(*int32)(unsafe.Add(a, _consts[7]))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+8)))
	m.StepsLeft = b - 1
	eg = Fn6142(m, ef)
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
	ez = Fn6322(m, aC, aD, S, aB, aD)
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
	eO = *(*int32)(unsafe.Add(a, _consts[53]))
	U = eO
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2311(m, U, 16797035, 0)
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
	Fn6149(m, V, 0, by)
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
	eW = *(*int32)(unsafe.Add(a, _consts[53]))
	aH = eW
	goto al
am:
	m.StepsLeft = b - 1
	Fn2311(m, aH, 16796963, 0)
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
func Fn4166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cw, cx, cy, cz, cA, f, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, d, v, L, av, a8, aw, ax, ay, az, a9, aA, cM, cN, cO int32
	var cP, cQ, cR, cS, e, cT, cU, ba, aB, w, cV, bb, bc, cW, cX, cY int32
	var cZ, c0, aC, c1, c2, c3, N, aD, bd, c4, c5, c6, c7, c8, c9, da int32
	var be, db, dc, aE, dd, bf, bg, de, df, bh, dg, dh, di, dj, dk, dl int32
	var dm, aF, dn, do, dp, bi, dq, c, dr, bj, bk, bl, O, bm, bn, bo int32
	var bp, ds, bq, br, r, x, P, C, bs, dt, y, du, E, dv, bt, dw int32
	var aG, dx, dy, bu, aH, dz, bv, dA, dB, dC, dD, dE, aI, dF, dG, dH int32
	var aJ, F, aK, dI, dJ, dK, dL, dM, dN, dO, aL, dP, dQ, Q, dR, bw int32
	var bx, dS, dT, R, dU, dV, aM, dW, dX, by, dY, bz, dZ, bA, bB, bC int32
	var d0, d1, d2, d3, d4, d5, aN, d6, d7, d8, bD, d9, bE, ea, bF, bG int32
	var bH, z, aO, eb, bI, bJ, bK, S, bL, T, U, V, W, ec, bM, aP int32
	var ed, ee, ef, bN, X, Y, Z, aa, ab, s, eg, bO, eh, ei, bP, ej int32
	var bQ, bR, bS, bT, bU, ac, bV, bW, bX, ek, bY, bZ, ad, t, A, b0 int32
	var D, el, B, em, G, en, b1, eo, b2, ep, eq, b3, aQ, er, b4, es int32
	var et, eu, ev, ew, aR, ex, ey, ez, aS, H, aT, eA, eB, eC, eD, eE int32
	var eF, eG, aU, eH, eI, ae, eJ, b5, b6, eK, eL, af, eM, eN, aV, eO int32
	var eP, b7, eQ, b8, eR, b9, ca, cb, eS, eT, eU, eV, eW, eX, aW, eY int32
	var eZ, e0, cc, e1, cd, e2, ce, cf, cg, I, e3, ch, ci, cj, ag, ck int32
	var ah, ai, aj, ak, e4, cl, aX, e5, e6, e7, cm, al, am, an, J, K int32
	var e8, e9, fa, fb, cn, fc, fd, aY, ao, ap, aq, fe, co, ff, ar, fg int32
	var cp, fh, fi, cq, aZ, fj, a0, fk, fl, fm, a1, fn, a2, fo, fp, fq int32
	var fr, fs, as, ft, fu, fv, fw, a3, a4, cr, cs, fx, fy, fz, fA, fB int32
	var fC, fD, ct, fE, fF, at, fG, a5, a6, a7, fH, cu, cv, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, au, fR, fS, fT, fU, fV, g, h, i, j int32
	var k, l, n, o, p, fW, fX, fY, fZ, f0, f1, q, f2, f3, f4 int32
	_ = fI
	u = 0
	cw = m.G1
	if cw == 2 {
		goto l
	}
	d = l0
	v = l1
	L = l2
	av = l3
	a8 = u
	aw = u
	ax = u
	ay = u
	az = u
	a9 = u
	aA = u
m:
	cM = m.G1
	if cM == 2 {
		goto n
	}
	e = u
o:
	cT = m.G1
	if cT == 0 {
		goto p
	}
	aB = a8
	w = a9
q:
	cV = m.G1
	bb = 0
	if base.B2i32(cV == bb)|base.B2i32(e == bb) != 0 {
		goto r
	}
	c = ay
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	bk = aw
	bl = ax
u:
	O = aB
	bm = bk
	bn = bl
	bo = az
	bp = aA
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = m.G1
	if ds == 0 {
		goto w
	}
	bq = O
	br = bo
x:
	r = bq
	x = bm
	P = bn
	C = br
	bs = bp
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = m.G1
	if dt != 0 {
		goto z
	}
	y = base.B2i32(v&x == 0)
A:
	du = m.G1
	if du == 0 {
		goto B
	}
	E = P
C:
	dv = m.G1
	if E != 0 {
		goto D
	}
	bt = 1
E:
	if bt != 0 {
		goto F
	}
	aH = E
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	bE = C
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	z = aH
	aO = bE
K:
	eb = m.G1
	if eb == 0 {
		goto L
	}
	T = r
	U = x
	V = aO
	W = y
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	aP = v
O:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	bN = aP
Q:
	X = bN
	Y = T
	Z = U
	aa = z
	ab = V
	s = W
c:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
	bP = X
S:
	ej = m.G1
	if ej == 0 {
		goto T
	}
	bR = bP
	bS = Y
	bT = Z
U:
	bU = bR
	ac = bS
	bV = bT
	bW = aa
	bX = ab
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = m.G1
	if ek == 0 {
		goto W
	}
	bY = ac
	bZ = bX
X:
	ad = bU
	t = bY
	A = bV
	b0 = bW
	D = bZ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el != 0 {
		goto Z
	}
	B = base.B2i32(L&A == 0)
aa:
	em = m.G1
	if em == 0 {
		goto ab
	}
	G = ad
ac:
	en = m.G1
	if G != 0 {
		goto ad
	}
	b1 = 1
ae:
	if b1 != 0 {
		goto af
	}
	aQ = G
ag:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	cd = aQ
ai:
	e2 = m.G1
	if e2 == 0 {
		goto aj
	}
	I = cd
ak:
	e3 = m.G1
	if e3 == 0 {
		goto al
	}
	ah = t
	ai = A
	aj = B
	ak = D
am:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
	aX = I
ao:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	cm = aX
aq:
	al = cm
	am = ah
	an = ai
	J = aj
	K = ak
d:
	e8 = m.G1
	if e8 == 0 {
		goto ar
	}
as:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
	cn = al
au:
	fc = m.G1
	if fc == 0 {
		goto av
	}
	ao = cn
	ap = am
	aq = an
aw:
	fe = m.G1
	if fe == 0 {
		goto ax
	}
	ar = ao
ay:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
	cq = ar
aA:
	aZ = cq
e:
	fj = m.G1
	if fj != 0 {
		goto aB
	}
	a0 = base.B2i32(c == 2)
aC:
	fk = m.G1
	if fk == 0 {
		goto aD
	}
	a1 = d
aE:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
b:
	fV = m.G1
	if fV == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 44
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
	cK = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = cB
	v = cL
	L = cC
	av = cD
	a8 = cE
	aw = cF
	ax = cH
	ay = cG
	az = cI
	a9 = cJ
	aA = cK
	goto m
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = p
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 44
	m.StepsLeft = b
	return 0
n:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	e = cS
	goto o
p:
	cU = m.G0
	ba = cU - 16
	m.G0 = ba
	aB = 0
	w = ba
	goto q
r:
	bc = 0
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	N = 16939830
	aD = 11
	bd = bc
aI:
	c4 = m.G1
	if c4 == 2 {
		goto aJ
	}
	be = bc
aK:
	db = m.G1
	if db == 0 {
		goto aL
	}
	aE = bd
aM:
	dd = m.G1
	bf = 0
	if base.B2i32(dd == bf)|base.B2i32(be == bf) != 0 {
		goto aN
	}
	bh = N
aO:
	dg = m.G1
	if dg == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dq = m.G1
	if dq == 1 {
		g = d
		h = v
		i = aB
		j = aw
		k = ax
		l = ay
		n = az
		o = aA
		p = 0
		goto a
	}
	c = bi
	goto s
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	N = c1
	aD = c2
	bd = c3
	goto aI
aQ:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bg
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = N
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 12
	bi = 0
	goto f
aJ:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	be = da
	goto aK
aL:
	dc = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = dc
	goto aM
aN:
	bg = 0
	m.StepsLeft = b - 1
	de = Fn5245(m, aE, N, aD, bg)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aQ
	}
	bh = de
	goto aO
aP:
	bi = bh
	goto f
t:
	bj = 1
	bk = bj
	bl = bj
	goto u
w:
	bq = O + 1
	br = O<<3 + 17927808
	goto x
z:
	y = bs
	goto A
B:
	if y != 0 {
		z = P
		aO = C
		goto K
	}
	E = P & 1
	goto C
D:
	bt = dv
	goto E
F:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 1) != 0 {
		goto aR
	}
	bu = E
aS:
	aH = bu
	goto G
aR:
	aG = 1
	m.StepsLeft = b - 1
	dx = Fn5258(m, c, 16777336, aG)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aG {
		g = d
		h = v
		i = r
		j = x
		k = E
		l = c
		n = C
		o = y
		p = aG
		goto a
	}
	bu = dx
	goto aS
H:
	bv = 0
	dA = m.G1
	if dA == 2 {
		goto aT
	}
	aJ = c
	F = C
	aK = bv
aU:
	dI = m.G1
	if dI == 2 {
		goto aV
	}
	aL = bv
aW:
	dP = m.G1
	if dP == 0 {
		goto aX
	}
	Q = aJ
aY:
	dR = m.G1
	bw = 0
	if base.B2i32(dR == bw)|base.B2i32(aL == bw) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	R = Q
a2:
	dU = m.G1
	if dU == 0 {
		goto a3
	}
	aM = aK
a4:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aL == 1) != 0 {
		goto a5
	}
	bz = R
a6:
	dZ = m.G1
	if dZ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		g = d
		h = v
		i = r
		j = x
		k = aH
		l = c
		n = C
		o = y
		p = 2
		goto a
	}
	bE = bD
	goto I
aT:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aI)))
	dG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = dF
	F = dG
	aK = dH
	goto aU
h:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bC
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bB
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	bD = 0
	goto g
aV:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aL = dO
	goto aW
aX:
	if F != 0 {
		R = aJ
		goto a2
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = dQ
	goto aY
aZ:
	bx = 0
	m.StepsLeft = b - 1
	Fn2311(m, Q, 16826484, bx)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bA = Q
		bB = aK
		bC = bx
		goto h
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	dV = Fn7293(m, F)
	a = m.M
	b = m.StepsLeft
	aM = dV
	goto a4
a5:
	m.StepsLeft = b - 1
	dX = Fn5258(m, R, F, aM)
	a = m.M
	b = m.StepsLeft
	by = 1
	dY = m.G1
	if dY == by {
		bA = R
		bB = aM
		bC = by
		goto h
	}
	bz = dX
	goto a6
a7:
	bD = bz
	goto g
J:
	bF = x << 1
	bG = 0
	bH = base.B2i32(r != 13)
	if r != 13 {
		O = r
		bm = bF
		bn = bG
		bo = bH
		bp = y
		goto v
	}
	X = v
	Y = r
	Z = bF
	aa = bG
	ab = bH
	s = y
	goto c
L:
	bI = aO + 8
	bJ = 1
	bK = x << (uint(bJ) % 32)
	S = r + bJ
	bL = base.B2i32(S != 14)
	if S != 14 {
		r = S
		x = bK
		P = z
		C = bI
		bs = bL
		goto y
	}
	T = S
	U = bK
	V = bI
	W = bL
	goto M
N:
	bM = base.B2i32(z&1 == 0)
	if z&1 == 0 {
		X = bM
		Y = T
		Z = U
		aa = z
		ab = V
		s = W
		goto c
	}
	aP = bM
	goto O
P:
	m.StepsLeft = b - 1
	ee = Fn5258(m, c, 17927796, 4)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		g = d
		h = aP
		i = T
		j = U
		k = z
		l = c
		n = V
		o = W
		p = 3
		goto a
	}
	bN = ee
	goto Q
R:
	bO = 4
	m.StepsLeft = b - 1
	eh = Fn5258(m, c, 16934905, bO)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = d
		h = X
		i = Y
		j = Z
		k = aa
		l = c
		n = ab
		o = s
		p = bO
		goto a
	}
	bP = eh
	goto S
T:
	bQ = 1
	bR = bQ
	bS = 0
	bT = bQ
	goto U
W:
	bY = ac + 1
	bZ = ac<<3 + 17927808
	goto X
Z:
	B = b0
	goto aa
ab:
	if B != 0 {
		I = ad
		goto ak
	}
	G = ad & 1
	goto ac
ad:
	b1 = en
	goto ae
af:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 5) != 0 {
		goto a8
	}
	b3 = G
a9:
	aQ = b3
	goto ag
a8:
	b2 = 1
	m.StepsLeft = b - 1
	ep = Fn5258(m, c, 16777336, b2)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == b2 {
		g = d
		h = G
		i = t
		j = A
		k = B
		l = c
		n = D
		o = s
		p = 5
		goto a
	}
	b3 = ep
	goto a9
ah:
	b4 = 0
	es = m.G1
	if es == 2 {
		goto ba
	}
	aS = c
	H = D
	aT = b4
bb:
	eA = m.G1
	if eA == 2 {
		goto bc
	}
	aU = b4
bd:
	eH = m.G1
	if eH == 0 {
		goto be
	}
	ae = aS
bf:
	eJ = m.G1
	b5 = 0
	if base.B2i32(eJ == b5)|base.B2i32(aU == b5) != 0 {
		goto bg
	}
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	af = ae
bj:
	eM = m.G1
	if eM == 0 {
		goto bk
	}
	aV = aT
bl:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aU == 1) != 0 {
		goto bm
	}
	b8 = af
bn:
	eR = m.G1
	if eR == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e1 = m.G1
	if e1 == 1 {
		g = d
		h = aQ
		i = t
		j = A
		k = B
		l = c
		n = D
		o = s
		p = 6
		goto a
	}
	cd = cc
	goto ai
ba:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	ey = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = ex
	H = ey
	aT = ez
	goto bb
j:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cb
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = b9
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = ca
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	cc = 0
	goto i
bc:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	aU = eG
	goto bd
be:
	if H != 0 {
		af = aS
		goto bj
	}
	eI = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = eI
	goto bf
bg:
	b6 = 0
	m.StepsLeft = b - 1
	Fn2311(m, ae, 16826484, b6)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		b9 = ae
		ca = aT
		cb = b6
		goto j
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	eN = Fn7293(m, H)
	a = m.M
	b = m.StepsLeft
	aV = eN
	goto bl
bm:
	m.StepsLeft = b - 1
	eP = Fn5258(m, af, H, aV)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eQ = m.G1
	if eQ == b7 {
		b9 = af
		ca = aV
		cb = b7
		goto j
	}
	b8 = eP
	goto bn
bo:
	cc = b8
	goto i
aj:
	ce = A << 1
	cf = 0
	cg = base.B2i32(t != 13)
	if t != 13 {
		bU = cf
		ac = t
		bV = ce
		bW = B
		bX = cg
		goto V
	}
	al = cf
	am = t
	an = ce
	J = B
	K = cg
	goto d
al:
	ch = D + 8
	ci = 1
	cj = A << (uint(ci) % 32)
	ag = t + ci
	ck = base.B2i32(ag != 14)
	if ag != 14 {
		ad = I
		t = ag
		A = cj
		b0 = ck
		D = ch
		goto Y
	}
	ah = ag
	ai = cj
	aj = ck
	ak = ch
	goto am
an:
	cl = base.B2i32(I&1 == 0)
	if I&1 == 0 {
		al = cl
		am = ah
		an = ai
		J = aj
		K = ak
		goto d
	}
	aX = cl
	goto ao
ap:
	m.StepsLeft = b - 1
	e6 = Fn5258(m, c, 17927796, 4)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		g = d
		h = aX
		i = ah
		j = ai
		k = aj
		l = c
		n = ak
		o = s
		p = 7
		goto a
	}
	cm = e6
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	goto as
at:
	m.StepsLeft = b - 1
	fa = Fn5159(m, c, 16950892, w)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		g = d
		h = al
		i = am
		j = an
		k = J
		l = c
		n = K
		o = s
		p = 8
		goto a
	}
	cn = fa
	goto au
av:
	fd = *(*int32)(unsafe.Add(a, uint32(d+148)))
	aY = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aY
	ao = base.B2i32(aY == 2)
	ap = fd
	aq = aY
	goto aw
ax:
	if ao != 0 {
		aZ = ao
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	ff = base.B2i32(co == 0)
	if co == 0 {
		aZ = ff
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+144))) = 2
	ar = w + 12
	goto ay
az:
	cp = 1
	m.StepsLeft = b - 1
	fh = Fn3167(m, cp, ar, ap)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cp {
		g = d
		h = ar
		i = ap
		j = aq
		k = J
		l = c
		n = K
		o = s
		p = 9
		goto a
	}
	cq = fh
	goto aA
aB:
	a0 = aZ
	goto aC
aD:
	if a0 != 0 {
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if fl == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d+148)))
	a1 = fm
	goto aE
aF:
	a2 = 0
	fo = m.G1
	if fo == 2 {
		goto bp
	}
	a3 = a1
	a4 = c
	cr = a2
	cs = a2
bq:
	fx = m.G1
	if fx == 2 {
		goto br
	}
	ct = a2
bs:
	fE = m.G1
	if fE == 0 {
		goto bt
	}
	a5 = a4
	a6 = cr
	a7 = cs
bu:
	fH = m.G1
	cu = 0
	if base.B2i32(fH == cu)|base.B2i32(ct == cu) != 0 {
		goto bv
	}
bw:
	fK = m.G1
	if fK == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fU = m.G1
	if fU == 1 {
		g = a1
		h = a0
		i = ap
		j = aq
		k = J
		l = c
		n = K
		o = s
		p = 10
		goto a
	}
	goto b
bp:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 16
	fs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(as)))
	fu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(as)+12))
	a3 = ft
	a4 = fu
	cr = fw
	cs = fv
	goto bq
by:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a6
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	goto k
br:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	ct = fD
	goto bs
bt:
	fF = m.G0
	at = fF - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a4
	fG = *(*int32)(unsafe.Add(a, _consts[55]))
	a5 = fG
	a6 = at + 12
	a7 = at
	goto bu
bv:
	cv = 1
	m.StepsLeft = b - 1
	fI = Fn6250(m, a3, a5, cv, a6)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == cv {
		goto by
	}
	goto bw
bx:
	m.G0 = a7 + 16
	goto k
aG:
	m.G0 = w + 16
	m.StepsLeft = b
	return L
}
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aP, aQ, aR, aS, aT, o, aU, aV, aW, aX, aY, aZ, a0, h, c int32
	var i, g, W, l, p, a1, a2, a3, a4, a5, a6, a7, w, a8, a9, s int32
	var ba, bb, X, x, Y, Z, bc, aa, bd, be, Q, bf, ab, bg, bh, B int32
	var bi, bj, ac, bk, e, bl, ad, ae, af, ag, bm, ah, bn, ai, aj, ak int32
	var al, am, an, R, ao, bo, t, j, ap, S, bp, aq, bq, ar, br, bs int32
	var C, D, E, bt, bu, bv, d, bw, as, at, au, T, av, aw, bx, by int32
	var ax, ay, az, bz, aA, bA, aB, bB, F, k, aC, G, H, bC, aD, bD int32
	var n, bE, aE, bF, aF, U, aG, bG, bH, V, bI, aH, bJ, aI, aJ, q int32
	var u, y, z, A, bK, bL, I, bM, bN, bO, f, bP, aK, aL, bQ, bR int32
	var J, K, L, N, O, P, bS, bT, bU, bV, bW, bX, r, bY, bZ, b0 int32
	var aM, b1, b2, aN, b3, b4, b5, b6, aO, b7, b8 int64
	v = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	h = l0
	c = l1
	i = l2
	g = l3
	W = v
	l = v
	p = v
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	w = v
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	s = W
k:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto l
	}
	switch s {
	case 0:
		F = h
		k = i
		aC = s
		G = l
		H = p
		goto c
	case 1:
		t = h
		j = i
		ap = s
		S = l
		goto d
	default:
		q = h
		u = i
		y = s
		z = l
		A = p
	case 3:
		goto m
	}
a:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	I = y
o:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(w == 3) != 0 {
		goto p
	}
	f = I
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 28
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = aU
	c = a0
	i = aV
	g = aW
	W = aX
	l = aY
	p = aZ
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 28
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
	w = a7
	goto i
j:
	if i != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(c)))
		s = int32(uint32(a9)>>8)&127 - 76
		goto k
	}
	m.StepsLeft = b
	return c
c:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	q = F
	u = k
	y = aC
	z = G
	A = H
	goto a
d:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	C = ap
	D = S
	E = p
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 2) != 0 {
		goto v
	}
	d = C
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	F = t
	k = j
	aC = d
	G = D
	H = E
	goto c
e:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	t = am
	j = an
	ap = R
	S = ao
	goto d
l:
	x = s
	Y = v
z:
	if Y != 0 {
		goto A
	}
	Z = 1
B:
	if Z != 0 {
		goto C
	}
	ab = x
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	B = ab
F:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(w == 1) != 0 {
		goto G
	}
	e = B
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	aj = h
	ak = i
	al = l
J:
	am = aj
	an = ak
	R = e
	ao = al
	goto e
m:
	X = *(*int32)(unsafe.Add(a, uint32(c+24)))
	x = X
	Y = base.B2i32(X == 0)
	goto z
A:
	Z = ba
	goto B
C:
	bc = m.G1
	aa = 0
	if base.B2i32(bc == aa)|base.B2i32(w == aa) != 0 {
		goto K
	}
	Q = x
L:
	bf = m.G1
	if bf == 0 {
		am = h
		an = i
		R = Q
		ao = l
		goto e
	}
	ab = Q
	goto D
K:
	m.StepsLeft = b - 1
	bd = Fn4295(m, h, x, i, g)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		J = h
		K = i
		L = x
		N = l
		O = p
		P = 0
		goto b
	}
	Q = bd
	goto L
E:
	bh = *(*int32)(unsafe.Add(a, uint32(h+172)))
	B = bh
	goto F
G:
	m.StepsLeft = b - 1
	bj = Fn3848(m, B, 43, 36)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bk = m.G1
	if bk == ac {
		J = h
		K = i
		L = B
		N = l
		O = p
		P = ac
		goto b
	}
	e = bj
	goto H
I:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aM
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aM
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	b1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b2
	ad = h + 176
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = 1
	ag = ae + af
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = i
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ae
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = bm & 32767
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah | bn<<15
	ai = e + 28
	*(*int32)(unsafe.Add(a, uint32(ai))) = af
	aj = ai
	ak = ah
	al = ag
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = R
	m.StepsLeft = b
	return c
t:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = base.B2i32(aq&32512 != 11008)
	if aq&32512 != 11008 {
		q = t
		u = j
		y = bq
		z = S
		A = p
		goto a
	}
	ar = c + 28
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	bs = *(*int32)(unsafe.Add(a, uint32(t+172)))
	C = bs
	D = br
	E = ar
	goto u
v:
	m.StepsLeft = b - 1
	bu = Fn3848(m, C, 43, 36)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		J = t
		K = j
		L = C
		N = D
		O = E
		P = 2
		goto b
	}
	d = bu
	goto w
x:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aN
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	as = d + 12
	b3 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(as))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = b4
	at = t + 176
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au + T
	av = 32
	aw = d + av
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = D
	*(*int32)(unsafe.Add(a, uint32(d+20))) = au
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx&32767 | by<<15
	ax = 28
	ay = d + ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = T
	az = j + ax
	bz = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = j
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz + T
	aA = *(*int32)(unsafe.Add(a, uint32(j+av)))
	if aA != 0 {
		goto M
	}
	aB = j
N:
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	b5 = *(*int64)(unsafe.Add(a, uint32(j+12)))
	*(*int64)(unsafe.Add(a, uint32(as))) = b5
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bB&-32513 | 19456
	m.StepsLeft = b
	return c
M:
	bA = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	aB = bA
	goto N
s:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = base.B2i32(aD&32512 != 11008)
	if aD&32512 != 11008 {
		q = F
		u = k
		y = bD
		z = G
		A = H
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if bE&32512 != 11008 {
		q = F
		u = k
		y = n
		z = G
		A = H
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if aE != 0 {
		goto O
	}
	aF = n
P:
	U = 28
	aG = n + U
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	bH = *(*int32)(unsafe.Add(a, uint32(k+U)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + bH
	V = 32
	*(*int32)(unsafe.Add(a, uint32(aF+V))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(n+V)))
	aH = *(*int32)(unsafe.Add(a, uint32(k+V)))
	if aH != 0 {
		goto Q
	}
	aI = k
R:
	*(*int32)(unsafe.Add(a, uint32(bI+U))) = aI
	aJ = 12
	b6 = *(*int64)(unsafe.Add(a, uint32(k+aJ)))
	*(*int64)(unsafe.Add(a, uint32(n+aJ))) = b6
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	m.StepsLeft = b
	return c
O:
	bF = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	aF = bF
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	aI = bJ
	goto R
n:
	bL = *(*int32)(unsafe.Add(a, uint32(q+172)))
	I = bL
	goto o
p:
	m.StepsLeft = b - 1
	bN = Fn3848(m, I, 76, 32)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		J = q
		K = u
		L = I
		N = z
		O = A
		P = 3
		goto b
	}
	f = bN
	goto q
r:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = aO
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 19456
	b7 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = b8
	*(*int32)(unsafe.Add(a, uint32(f+28))) = u
	*(*int32)(unsafe.Add(a, uint32(f+24))) = c
	aK = q + 176
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aL
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ&32767 | bR<<15
	m.StepsLeft = b
	return f
}
func Fn4320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4162(m, b, 16955710, i)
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
	Fn4163(m, b, 321, 7737)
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
	c9 = Fn2663(m, bF, 16)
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
	dc = Fn2663(m, aP, aP)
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
	aS = 16840537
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
	dP = Fn3124(m, ai)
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
	dX = Fn2310(m, aZ, a0, aX, aW, ak, aS, ah)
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
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn2655(m, an, 16782428, s)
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
	eD = *(*int32)(unsafe.Add(a, _consts[5]))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+552)))
	U = eE
	ao = base.I32_wrap_i64(a7)
	goto aP
aQ:
	m.StepsLeft = c - 1
	eG = Fn2695(m, U, T, ao)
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
	Fn2656(m)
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
	Fn2653(m)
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
func Fn4345(m *base.Module, l0 int32, l1 int32) int32 {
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
	dO = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[56])))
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
	Fn2330(m, 16874491, h)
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
	el = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[56])))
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
	Fn2330(m, 16874491, j)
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
	Fn2330(m, 16807211, g)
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
func Fn4380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = 17928904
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
	b0 = Fn2668(m, q, 2, aJ, l, F)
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
	b5 = Fn2668(m, q, aK, aK, H, 20)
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
	b9 = Fn2663(m, aM, g)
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
	ce = *(*int32)(unsafe.Add(a, _consts[53]))
	ak = ce
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2311(m, ak, 16779167, 0)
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
	Fn2721(m, e, j)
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
	Fn2721(m, e, d)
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
	Fn2721(m, e, d)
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
	cH = Fn2663(m, aY, 28)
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
	dT = *(*int32)(unsafe.Add(a, _consts[5]))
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
		ab = 16893420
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
	c = 16820851
a:
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	at = c
	goto aH
d:
	c = ab
	goto a
bs:
	dc = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[57])))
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
	a4 = 16900460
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
	a6 = 16900460
bu:
	c = a6
	goto a
bq:
	c = 16894120
	goto a
br:
	c = 16899186
	goto a
bp:
	c = 16883824
	goto a
bo:
	c = 16887199
	goto a
bn:
	c = 16892307
	goto a
bm:
	c = 16889049
	goto a
bl:
	c = 16889231
	goto a
bk:
	c = 16893123
	goto a
bj:
	c = 16892828
	goto a
bi:
	c = 16889595
	goto a
bh:
	c = 16890203
	goto a
bg:
	c = 16880445
	goto a
bf:
	c = 16890950
	goto a
bd:
	c = 16893828
	goto a
bc:
	c = 16889058
	goto a
bb:
	c = 16883068
	goto a
ba:
	c = 16890902
	goto a
a9:
	c = 16880241
	goto a
a8:
	c = 16886913
	goto a
a7:
	c = 16891606
	goto a
a6:
	c = 16883146
	goto a
a5:
	c = 16893751
	goto a
a4:
	c = 16883768
	goto a
a3:
	c = 16883130
	goto a
bt:
	a6 = a5
	goto bu
aI:
	m.StepsLeft = b - 1
	Fn2330(m, 16804974, J)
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
	dB = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = aw<<12 | 26
	ay = dB
	goto bC
bD:
	m.StepsLeft = b - 1
	dD = Fn2662(m, ay, ax, ad, 20)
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
	Fn6225(m, i)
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
	Fn2721(m, e, B)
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
func Fn4919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cp = Fn4948(m, g, f, t)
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
func Fn5143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dP = Fn5573(m, ae, bS)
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
	em = Fn4073(m, af, 5, 16838830, 3265)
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
	eV = Fn1944(m, ah)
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
		e1 = *(*int32)(unsafe.Add(a, _consts[53]))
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
	ak = Fn1951(m, P)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eZ != 1 {
		am = ak
		goto k
	}
	m.StepsLeft = b - 1
	e0 = Fn1941(m, ak)
	a = m.M
	b = m.StepsLeft
	if e0 != 0 {
		am = ak
		goto k
	}
	goto bg
a7:
	m.StepsLeft = b - 1
	Fn2311(m, al, 16792988, 0)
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
	e7 = *(*int32)(unsafe.Add(a, _consts[58]))
	a2 = e7
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2311(m, a2, 16805683, O)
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
	at = (l^1)*12 + 17934880
	fA = base.B2i32(17935288 <= uint32(at))
	if 17935288 <= uint32(at) {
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
	fE = base.B2i32(uint32(au) < 17935288)
	if uint32(au) < 17935288 {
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
	fY = Fn5305(m, aB, bk, aC)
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
	Fn5291(m, aD, aB)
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
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 17935288
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aF
	ge = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = h + 16
	aH = ge
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2311(m, aH, 16930381, aG)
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
	gj = *(*int32)(unsafe.Add(a, _consts[2]))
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
	gF = Fn4031(m, gE)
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
		ac = 18598476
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
	cS = 18599684
b4:
	ac = cS
	goto d
b2:
	ac = 18598472
	goto d
b1:
	ac = 18598468
	goto d
b3:
	cS = 18598396
	goto b4
bX:
	m.StepsLeft = b - 1
	gH = Fn6010(m, aP, br, 3644)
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
	Fn2311(m, ab, 16804525, aS)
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
	g1 = *(*int32)(unsafe.Add(a, _consts[2]))
	aT = g1
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2311(m, aT, 16844658, 0)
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
	g6 = *(*int32)(unsafe.Add(a, _consts[2]))
	bF = g6
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2311(m, bF, 16942865, h)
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
func Fn5190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bS, bT, bU, bV, bW, c, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, e, l, af, a8, aE, aF, aG int32
	var a9, aH, aI, aJ, ba, aK, aL, aM, aN, aO, aP, cf, cg, ch, ci, cj int32
	var ck, cl, w, cm, cn, bb, bc, co, cp, ag, n, aQ, cq, bd, cr, cs int32
	var E, ct, cu, aR, be, o, p, x, y, z, F, A, q, r, B, s int32
	var t, cv, bf, cw, cx, cy, ah, cz, G, ai, cA, bg, cB, bh, cC, bi int32
	var bj, bk, g, i, h, j, u, bl, aS, cD, cE, aj, cF, ak, cG, cH int32
	var cI, al, am, cJ, cK, cL, H, cM, bm, aT, bn, bo, bp, bq, an, cN int32
	var br, ao, bs, aU, aV, aW, cO, ap, aq, ar, I, cP, bt, bu, C, J int32
	var K, cQ, as, bv, bw, L, N, O, P, Q, cR, at, au, cS, cT, cU int32
	var k, cV, bx, by, cW, cX, bz, bA, aX, bB, bC, bD, bE, bF, cY, cZ int32
	var aY, bG, aZ, a0, a1, a2, a3, c0, c1, av, aw, ax, ay, az, aA, aB int32
	var c2, a4, c3, bH, bI, a5, bJ, bK, bL, bM, bN, v, c4, c5, c6, bO int32
	var c7, bP, a6, c8, a7, R, bQ, aC, aD, c9, bR, D, da, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, db, dc, dd, de, df, dg int32
	var d, dh, di, dj int32
	f = 0
	bS = m.G1
	if bS == 2 {
		goto f
	}
	e = l0
	l = l1
	af = l2
	a8 = f
	aE = f
	aF = f
	aG = f
	a9 = f
	aH = f
	aI = f
	aJ = 1296
	ba = f
	aK = f
	aL = f
	aM = f
	aN = f
	aO = f
	aP = f
g:
	cf = m.G1
	if cf == 2 {
		goto h
	}
	w = f
i:
	cm = m.G1
	if cm == 0 {
		goto j
	}
	ag = a8
	n = a9
	aQ = ba
k:
	cq = m.G1
	bd = 0
	if base.B2i32(cq == bd)|base.B2i32(w == bd) != 0 {
		goto l
	}
	E = ag
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	be = aE
	o = aG
	p = aI
	x = aK
	y = aL
	z = aM
o:
	F = E
	A = be
	q = aF
	r = aH
	B = aN
	s = aO
	t = aP
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(w == 1) != 0 {
		goto p
	}
q:
	cx = m.G1
	if cx == 0 {
		goto r
	}
	ah = F
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	bi = ah
	bj = A
	bk = q
	g = B
	i = s
	h = t
u:
	j = bi
	u = bj
	bl = bk
	aS = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto w
	}
	aj = bl
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	al = aj
	am = aS
z:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(w == 2) != 0 {
		goto A
	}
	H = al
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	bo = H
	bp = am
D:
	bq = bo
	an = bp
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	aU = j
	aV = u
	aW = bq
G:
	cO = m.G1
	if cO == 0 {
		av = aU
		aw = aV
		ax = aW
		ay = an
		az = g
		aA = i
		aB = h
		goto d
	}
	ap = aU
	aq = aV
	ar = aW
	I = an
e:
	cP = m.G1
	if I != 0 {
		goto H
	}
	bt = 1
I:
	if bt == 0 {
		F = ap
		A = aq
		q = ar
		r = I
		B = g
		s = i
		t = h
		goto c
	}
	bu = ap
	C = aq
	J = ar
	K = I
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	bv = bu
	bw = C
	L = J
	N = K
	O = g
	P = i
	Q = h
L:
	cR = m.G1
	if cR == 0 {
		goto M
	}
	at = bv
	au = bw
N:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(w == 3) != 0 {
		goto O
	}
	k = at
P:
	cV = m.G1
	if cV == 0 {
		goto Q
	}
	by = au
R:
	cW = m.G1
	if cW == 0 {
		goto S
	}
	bz = by
T:
	bA = k
	aX = bz
	bB = L
	bC = N
	bD = O
	bE = P
	bF = Q
U:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	aY = bA
	bG = aX
	aZ = bB
	a0 = bC
	a1 = bD
	a2 = bE
	a3 = bF
W:
	c0 = m.G1
	if c0 == 0 {
		goto X
	}
	av = aY
	aw = bG
	ax = aZ
	ay = a0
	az = a1
	aA = a2
	aB = a3
d:
	c2 = m.G1
	if c2 != 0 {
		goto Y
	}
	a4 = e + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = c3 + 1
	bH = a4
	bI = -1
Z:
	a5 = bH
	bJ = ax
	bK = ay
	bL = az
	bM = aA
	bN = aB
	v = bI
aa:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(w == 4) != 0 {
		goto ab
	}
	bO = p
ac:
	c7 = m.G1
	if c7 == 0 {
		goto ad
	}
	bR = a5
ae:
	D = bR
a:
	da = m.G1
	if da == 0 {
		goto af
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
	e = bX
	l = ce
	af = bY
	a8 = b0
	aE = b1
	aF = b2
	aG = b3
	a9 = b4
	aH = b5
	aI = b6
	aJ = bZ
	ba = b7
	aK = b8
	aL = b9
	aM = ca
	aN = cb
	aO = cc
	aP = cd
	goto g
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ae
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ad
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 72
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
	w = cl
	goto i
j:
	cn = m.G0
	bb = cn - 16
	m.G0 = bb
	bc = e + 8
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+4)))
	ag = cp
	n = bb
	aQ = bc
	goto k
l:
	m.StepsLeft = b - 1
	cr = m.T0[ag].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		S = ag
		T = aE
		U = aF
		V = aG
		W = aH
		X = aI
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aO
		ad = aP
		ae = 0
		goto b
	}
	E = cr
	goto m
n:
	cu = base.B2i32(E == -1)
	if E == -1 {
		goto ag
	}
	aR = E
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aR
	be = cu
	o = aR
	p = e + 16
	x = e + 24
	y = e + 20
	z = e + 28
	goto o
ag:
	aR = 0
	goto ah
p:
	m.StepsLeft = b - 1
	Fn5186(m, e)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cw = m.G1
	if cw == bf {
		S = F
		T = A
		U = q
		V = o
		W = r
		X = p
		Y = x
		Z = y
		aa = z
		ab = B
		ac = s
		ad = t
		ae = bf
		goto b
	}
	goto q
r:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = cy
	goto s
t:
	if ah != 0 {
		bv = ah
		bw = A
		L = q
		N = r
		O = B
		P = s
		Q = t
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	cA = base.B2i32(uint32(ai) <= uint32(G))
	if uint32(ai) <= uint32(G) {
		av = cA
		aw = G
		ax = q
		ay = r
		az = ai
		aA = s
		aB = t
		goto d
	}
	bg = e + 4
	cB = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = G * 12
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	bi = bh + cC
	bj = G
	bk = bh
	g = ai
	i = bg
	h = cB
	goto u
w:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = base.B2i32(o != cE)
	goto x
y:
	if aj != 0 {
		bq = aj
		an = aS
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cG = base.B2i32(ak == l)
	if ak == l {
		bu = j
		C = u
		J = ak
		K = cG
		goto J
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	al = ak
	am = cI
	goto z
A:
	m.StepsLeft = b - 1
	cK = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l, al)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		S = j
		T = u
		U = al
		V = o
		W = am
		X = p
		Y = x
		Z = y
		aa = z
		ab = g
		ac = i
		ad = h
		ae = 2
		goto b
	}
	H = cK
	goto B
C:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = base.B2i32(h != bm)
	if h != bm {
		ap = j
		aq = u
		ar = H
		I = aT
		goto e
	}
	bn = base.B2i32(H == 0)
	if H == 0 {
		ap = j
		aq = u
		ar = bn
		I = aT
		goto e
	}
	bo = bn
	bp = aT
	goto D
F:
	br = j + 12
	ao = u + 1
	bs = base.B2i32(g != ao)
	if g != ao {
		j = br
		u = ao
		bl = bs
		aS = an
		goto v
	}
	aU = br
	aV = ao
	aW = bs
	goto G
H:
	bt = cP
	goto I
K:
	as = C + 2
	switch as {
	case 0:
		F = as
		A = C
		q = J
		r = K
		B = g
		s = i
		t = h
		goto c
	case 1:
		av = as
		aw = C
		ax = J
		ay = K
		az = g
		aA = i
		aB = h
		goto d
	default:
		bA = as
		aX = C
		bB = J
		bC = K
		bD = g
		bE = i
		bF = h
		goto U
	}
M:
	at = n + 12
	au = n + 8
	goto N
O:
	m.StepsLeft = b - 1
	cT = Fn5187(m, e, at, l, au)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		S = at
		T = au
		U = L
		V = o
		W = N
		X = p
		Y = x
		Z = y
		aa = z
		ab = O
		ac = P
		ad = Q
		ae = 3
		goto b
	}
	k = cT
	goto P
Q:
	bx = base.B2i32(k == -2)
	if k == -2 {
		F = k
		A = bx
		q = L
		r = N
		B = O
		s = P
		t = Q
		goto c
	}
	by = bx
	goto R
S:
	cX = base.B2i32(k == -1)
	if k == -1 {
		aY = k
		bG = cX
		aZ = L
		a0 = N
		a1 = O
		a2 = P
		a3 = Q
		goto W
	}
	bz = k - 2
	goto T
V:
	cZ = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*int32)(unsafe.Add(a, uint32(cZ+aX*12+8))) = af
	D = 1
	goto a
X:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	v = c1
	goto aa
Y:
	bH = av
	bI = aw
	goto Z
ab:
	m.StepsLeft = b - 1
	c5 = m.T0[aJ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		S = a5
		T = v
		U = bJ
		V = o
		W = bK
		X = p
		Y = x
		Z = y
		aa = z
		ab = bL
		ac = bM
		ad = bN
		ae = 4
		goto b
	}
	bO = c5
	goto ac
ad:
	bP = e + 24
	a6 = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = a6 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	a7 = c8 + a6*12
	*(*int32)(unsafe.Add(a, uint32(a7))) = o
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = af
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = bO
	R = 0
	if v == -1 {
		D = R
		goto a
	}
	bQ = 2
	aC = a6 + bQ
	aD = *(*int32)(unsafe.Add(a, uint32(e+16)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bQ))))
	switch c9 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aD+v<<2))) = aC
	bR = R
	goto ae
ak:
	*(*int32)(unsafe.Add(a, uint32(aD+v<<2))) = aC
	D = R
	goto a
aj:
	*(*uint16)(unsafe.Add(a, uint32(aD+v<<1))) = uint16(aC)
	D = R
	goto a
ai:
	*(*uint8)(unsafe.Add(a, uint32(v+aD))) = uint8(aC)
	D = R
	goto a
af:
	m.G0 = n + 16
	m.StepsLeft = b
	return D
}
func Fn5218(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5311(m, p)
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
	Fn5296(m, p)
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
	Fn5312(m, p)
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
	dg = Fn1944(m, b)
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
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	if dj <= bw {
		aV = aU
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bw*12)+uint32(_consts[1])))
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
	Fn5213(m, b, e, Y, f)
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
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	if bI != 0 {
		goto aL
	}
	m.StepsLeft = d - 1
	Fn7301(m, A)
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
	aa = Fn7305(m, A)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn7301(m, A)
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
	Fn5213(m, b, e, ac, f)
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
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn2655(m, aD, 16782428, v)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+552)))
	aj = d8
	aE = base.I32_wrap_i64(ba)
	goto a7
a8:
	m.StepsLeft = d - 1
	ea = Fn2695(m, aj, ai, aE)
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
	Fn2656(m)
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
	Fn2653(m)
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
	eA = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = eA
	goto ap
aq:
	m.StepsLeft = d - 1
	Fn2311(m, a9, 16921771, 0)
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
func Fn5220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bG, bH, bI, bJ, bK, k, bL, bM, bN, bO, bP, bQ, bR, c, d int32
	var aF, aG, aH, al, am, bS, bT, bU, bV, bW, bX, bY, t, bZ, aI, S int32
	var T, U, b0, aJ, aK, V, an, b1, aL, ao, b2, aM, b3, b4, W, b5 int32
	var ap, aN, b6, b7, aq, aO, b8, aP, aQ, aR, f, aS, b9, aT, aU, aV int32
	var ca, cb, ar, g, l, h, cc, aW, aX, cd, ce, B, aY, C, cf, aZ int32
	var a0, X, D, cg, a1, ch, ci, Y, cj, a2, E, a3, F, a4, a5, a6 int32
	var Z, ck, as, cl, cm, at, cn, co, a7, aa, a8, au, cp, a9, cq, ba int32
	var bb, bc, e, av, j, bd, cr, cs, be, i, n, G, ct, aw, o, H int32
	var cu, cv, bf, bg, ab, bh, bi, cw, cx, cy, bj, ac, cz, ax, bk, cA int32
	var cB, ay, bl, bm, cC, bn, bo, I, bp, az, bq, br, aA, bs, aB, ad int32
	var ae, cD, bt, aC, p, u, bu, bv, aD, aE, bw, J, v, af, ag, cE int32
	var bx, cF, cG, cH, ah, ai, aj, ak, cI, cJ, by, bz, w, x, y, q int32
	var z, A, cK, bA, bB, bC, bD, bE, bF, cL, cM, cN, K, L, N, O int32
	var P, Q, R, cO, cP, cQ, cR, cS, cT, r, cU, cV, cW int32
	s = 0
	bG = m.G1
	if bG == 2 {
		goto o
	}
	c = l0
	d = l1
	aF = s
	aG = s
	aH = s
	al = s
	am = s
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	t = s
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	S = aF
	T = aG
	U = aH
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	V = S
	an = U
v:
	b1 = m.G1
	if V != 0 {
		goto w
	}
	aL = 1
x:
	ao = 0
	b2 = m.G1
	if base.B2i32(b2 == ao)|base.B2i32(t == ao) != 0 {
		goto y
	}
	aM = ao
z:
	if aM != 0 {
		goto A
	}
	W = an
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	aP = V
	aQ = T
D:
	aR = aP
	f = aQ
	aS = W
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	ar = aR
	g = aS
	l = al
	h = am
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	X = f
	D = g
I:
	cg = m.G1
	if cg == 0 {
		goto J
	}
	Y = ar
K:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	Z = Y
M:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(t == 1) != 0 {
		goto N
	}
	at = d
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
	a7 = D
Q:
	aa = at
	a8 = Z
	au = a7
R:
	cp = m.G1
	if cp == 0 {
		goto S
	}
	bb = a8
	bc = X
T:
	e = aa
	av = bb
	j = bc
	bd = au
U:
	cr = m.G1
	if cr == 0 {
		goto V
	}
	i = av
	n = bd
	G = l
W:
	ct = m.G1
	if ct == 0 {
		goto X
	}
	o = G
	H = h
Y:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto Z
	}
	if H != 0 {
		bm = i
		goto aa
	}
	bf = 127
	bg = int32(uint32(i)>>22) & bf
	ab = bg
	bh = base.B2i32(bg != bf)
ab:
	if bh != 0 {
		goto ac
	}
	bi = 1
ad:
	if bi != 0 {
		goto ae
	}
	ac = ab
af:
	cz = m.G1
	if cz == 0 {
		goto ag
	}
	bl = ac
ah:
	bm = bl
aa:
	cC = m.G1
	if cC == 0 {
		goto ai
	}
aj:
	aB = bm
	ad = o
	ae = H
g:
	cD = m.G1
	if cD == 0 {
		goto ak
	}
	J = aB
	v = j
	af = ad
	ag = ae
al:
	cE = m.G1
	if v != 0 {
		goto am
	}
	bx = 1
an:
	if bx != 0 {
		goto ao
	}
ap:
	cH = m.G1
	if cH == 0 {
		goto aq
	}
	by = J
	bz = v
ar:
	w = e
	x = by
	y = bz
	q = n
	z = af
	A = ag
a:
	cK = m.G1
	if cK == 0 {
		goto as
	}
	bA = w
	bB = x
	bC = y
	bD = q
	bE = z
	bF = A
at:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(t == 4) != 0 {
		goto au
	}
av:
	cN = m.G1
	if cN == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 28
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bL
	d = bR
	aF = bM
	aG = bN
	aH = bO
	al = bP
	am = bQ
	goto p
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = R
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = Q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 28
	m.StepsLeft = b
	return 0
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	t = bY
	goto r
s:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	S = base.B2i32(uint32(aI&532676608) < 12582912)
	T = 1
	U = aI
	goto t
u:
	if S != 0 {
		aR = S
		f = T
		aS = U
		goto E
	}
	aJ = 127
	aK = int32(uint32(U)>>22) & aJ
	V = base.B2i32(aK != aJ)
	an = aK
	goto v
w:
	aL = b1
	goto x
y:
	aM = aL
	goto z
A:
	m.StepsLeft = b - 1
	b3 = Fn1944(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		K = d
		L = V
		N = T
		O = an
		P = al
		Q = am
		R = 0
		goto b
	}
	W = b3
	goto B
C:
	ap = 0
	if W < ap {
		aq = ap
		goto h
	}
	aN = W & 16777215
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b6 <= aN {
		aq = ap
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aN*12)+uint32(_consts[1])))
	aq = b7
h:
	aO = aq + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = aO
	aQ = b8
	goto D
F:
	aT = d + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = aU + f
	ca = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	ar = aT
	g = aU
	l = base.B2i32(cb-12 < aV)
	h = aV
	goto G
H:
	if l != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(d)))
		a0 = 12288
		X = base.B2i32(aZ&a0 != a0)
		D = aZ
		goto I
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 == 27 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW & -1073754113
d:
	aX = d + 12
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cd&32 != 0 {
		goto ax
	}
	B = aX
ay:
	aY = c + 12
	if g == 0 {
		goto i
	}
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, aY, B, g)
i:
	C = aY + g
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cf)
	if f < 2 {
		w = C
		x = B
		y = f
		q = g
		z = l
		A = h
		goto a
	}
	if f == 0 {
		w = C
		x = B
		y = f
		q = g
		z = l
		A = h
		goto a
	}
	base.MemoryFill(m, C, int32(0), f)
	w = C
	x = B
	y = f
	q = g
	z = l
	A = h
	goto a
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(aX)))
	B = ce
	goto ay
J:
	if X != 0 {
		Y = base.B2i32(D&51200 == 2048)
		goto K
	}
	a1 = d + 12
	ch = *(*int32)(unsafe.Add(a, uint32(a1)))
	ci = *(*int32)(unsafe.Add(a, uint32(d+16)))
	e = ci
	av = ar
	j = ch
	bd = a1
	goto U
L:
	if Y != 0 {
		aa = d
		a8 = Y
		au = D
		goto R
	}
	if d == 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	E = d + 4
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 != 0 {
		goto az
	}
aA:
	a6 = 0
aB:
	Z = a6
	goto M
j:
	switch d {
	case 0:
		E = 18598476
		goto c
	default:
	case 2:
		goto aC
	case 6:
		goto aD
	}
	if d&1 != 0 {
		goto aE
	}
	a2 = 18599684
aF:
	E = a2
	goto c
aD:
	E = 18598472
	goto c
aC:
	E = 18598468
	goto c
aE:
	a2 = 18598396
	goto aF
az:
	F = a3
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.B2i32(F&3 == 0)&base.B2i32(a4&8223 == 8194) != 0 {
		goto aH
	}
	if a4&31 != 28 {
		a6 = F
		goto aB
	}
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if a5 != 0 {
		F = a5
		goto aG
	}
	goto aA
N:
	as = 1
	m.StepsLeft = b - 1
	cl = Fn5223(m, Z, d, as)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == as {
		K = d
		L = Z
		N = X
		O = D
		P = l
		Q = h
		R = as
		goto b
	}
	at = cl
	goto O
P:
	co = *(*int32)(unsafe.Add(a, uint32(at)))
	a7 = co
	goto Q
S:
	a9 = aa + 12
	if au&8192 != 0 {
		goto aI
	}
	ba = a9
aJ:
	bb = aa + 8
	bc = ba
	goto T
aI:
	cq = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cq
	goto aJ
V:
	cs = *(*int32)(unsafe.Add(a, uint32(av)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	i = be
	n = cs
	G = base.B2i32(be&1073754112 != 8192)
	goto W
X:
	if G != 0 {
		aB = i
		ad = G
		ae = h
		goto g
	}
	if i&131072 != 0 {
		bA = e
		bB = i
		bC = j
		bD = n
		bE = G
		bF = h
		goto at
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == aw {
		aB = i
		ad = aw
		ae = h
		goto g
	}
	o = aw
	H = base.B2i32(uint32(i&532676608) < 12582912)
	goto Y
Z:
	ab = i
	bh = H
	goto ab
ac:
	bi = cu
	goto ad
ae:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(t == 2) != 0 {
		goto aK
	}
	bj = ab
aL:
	ac = bj
	goto af
aK:
	m.StepsLeft = b - 1
	cx = Fn1944(m, c)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		K = e
		L = ab
		N = j
		O = n
		P = o
		Q = H
		R = 2
		goto b
	}
	bj = cx
	goto aL
ag:
	ax = 0
	if ac < ax {
		ay = ax
		goto k
	}
	bk = ac & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	if cA <= bk {
		ay = ax
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bk*12)+uint32(_consts[1])))
	ay = cB
k:
	bl = ay
	goto ah
ai:
	if o == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	if bn != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn7301(m, o)
	a = m.M
	b = m.StepsLeft
e:
	goto aj
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(bn+552)))
	m.StepsLeft = b - 1
	I = Fn7305(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, o)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto e
	}
	bp = bo + 4
	az = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(az) < uint32(I) {
		goto aN
	}
	bq = I
aO:
	*(*int32)(unsafe.Add(a, uint32(bp))) = az - bq
	br = bo + 632
	aA = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(aA) < uint32(I) {
		goto aP
	}
	bs = I
aQ:
	*(*int32)(unsafe.Add(a, uint32(br))) = aA - bs
	goto e
aN:
	bq = az
	goto aO
aP:
	bs = aA
	goto aQ
ak:
	bt = 0
	aC = base.B2i32(c == bt) | base.B2i32(c&3 != bt)
	if aC != 0 {
		bu = ad
		bv = ae
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	u = p & 31
	if u == 27 {
		bu = p
		bv = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = p | 8192
	if 0 <= p {
		aD = p
		aE = u
		goto f
	}
	if u == 27 {
		aD = p
		aE = u
		goto f
	}
	w = e
	x = aC
	y = j
	q = n
	z = p
	A = u
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	bw = 0
	J = aC
	v = base.B2i32(e == bw) | base.B2i32(e&3 != bw)
	af = aD
	ag = aE
	goto al
l:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = j
	aD = bu
	aE = bv
	goto f
am:
	bx = cE
	goto an
ao:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(t == 3) != 0 {
		goto aR
	}
aS:
	goto ap
aR:
	m.StepsLeft = b - 1
	Fn2721(m, c, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		K = e
		L = J
		N = v
		O = n
		P = af
		Q = ag
		R = 3
		goto b
	}
	goto aS
aq:
	if J != 0 {
		ai = J
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 == 27 {
		ai = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah | 4096
	ai = ah
m:
	if v != 0 {
		ak = v
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj&31 == 27 {
		ak = aj
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj | 131072
	ak = aj
n:
	cI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if cI != 0 {
		w = e
		x = ai
		y = ak
		q = n
		z = af
		A = ag
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ | 262144
	by = ai
	bz = ak
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q
	m.StepsLeft = b
	return c
au:
	m.StepsLeft = b - 1
	Fn2403(m, 16785676, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		K = bA
		L = bB
		N = bC
		O = bD
		P = bE
		Q = bF
		R = 4
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, c, f, j, y, z, A int32
	var B, C, D, E, k, F, l, G, H, n, I, d, g, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, h, U, V, W int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	f = l1
	j = i
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	k = i
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	d = c
	g = j
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	p = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = v
	f = w
	j = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto d
e:
	l = c + 12
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if G&32 != 0 {
		goto k
	}
	n = l
l:
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = I
	g = n
	goto f
k:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	n = H
	goto l
g:
	m.StepsLeft = b - 1
	K = Fn5230(m, g, d, f)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn5230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bE = Fn1982(m, w, c, f)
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
	bS = Fn1982(m, F, c, f)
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
func Fn5388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	do = Fn3881(m, W)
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
	an = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn6197(m, aU, aT, bJ, aQ)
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
	Fn6149(m, Y, bL, bM)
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
	ee = Fn5285(m, d)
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
	eB = Fn1944(m, aw)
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
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	if eE <= bT {
		aX = ax
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bT*12)+uint32(_consts[1])))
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
	eS = Fn4955(m, aa, E, L, ay)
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
	fg = Fn4811(m, aC, aZ, a0, a1, b5, b6)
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
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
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
	f0 = *(*int32)(unsafe.Add(a, _consts[8]))
	f1 = *(*int32)(unsafe.Add(a, _consts[7]))
	aH = f1
	bb = f0
	goto bs
bt:
	m.StepsLeft = b - 1
	f3 = Fn2662(m, aH, bb, 10, 20)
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
	Fn6011(m, r)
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
	gq = Fn4071(m, P, 5, 16838830, 3265)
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
	gu = Fn5342(m, O, Q, c, cA)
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
	gO = *(*int32)(unsafe.Add(a, _consts[8]))
	gP = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = gP
	bn = gO
	goto bL
bM:
	m.StepsLeft = b - 1
	gR = Fn2662(m, aK, bn, 10, 20)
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
	Fn6011(m, s)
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
	hb = *(*int32)(unsafe.Add(a, _consts[25]))
	br = hb
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2311(m, br, 16778541, C)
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
func Fn5462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bK, bL, bM, bN, bO, h, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, A, H, B, I, aZ, Y, Z, a0, J, aa, ab, b0, b1, b2 int32
	var b3, b4, b5, b6, k, b7, b8, a1, c, K, b9, a2, ca, a3, L, ac int32
	var cb, cc, a4, cd, ce, a5, N, cf, ar, cg, a6, a7, a8, a9, as, d int32
	var ch, at, ci, cj, ad, ba, bb, ae, e, g, f, i, ck, bc, bd, be int32
	var bf, O, x, P, bg, cl, C, cm, bh, af, cn, au, co, cp, ag, cq int32
	var cr, cs, av, ct, bi, cu, bj, aw, y, cv, cw, bk, ah, bl, z, ax int32
	var D, cx, bm, bn, bo, ai, aj, cy, bp, cz, cA, ay, cB, bq, ak, az int32
	var al, cC, br, aA, bs, Q, aB, cD, bt, bu, aC, aD, bv, aE, cE, aF int32
	var bw, bx, by, R, bz, S, E, cF, T, cG, bA, am, cH, bB, cI, cJ int32
	var bC, bD, F, cK, bE, an, cL, bF, cM, cN, ao, cO, U, cP, bG, cQ int32
	var cR, aG, cS, ap, cT, bH, cU, cV, bI, V, W, G, X, cW, aq, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, cX, bJ, cY, cZ, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, c0, c1, aY, c2, c3, c4, n, o, p, q, r, s int32
	var t, u, v, w, c5, c6, c7, c8, c9, da, j, db, dc, dd int32
	l = 0
	bK = m.G1
	if bK == 2 {
		goto d
	}
	A = l0
	H = l1
	B = l2
	I = l
	aZ = l
	Y = l
	Z = l
	a0 = l
	J = l
	aa = l
	ab = l
e:
	b0 = m.G1
	if b0 == 2 {
		goto f
	}
	k = l
g:
	b7 = m.G1
	if b7 == 0 {
		goto h
	}
	c = aZ
	K = a0
i:
	b9 = m.G1
	if K != 0 {
		goto j
	}
	a2 = 1
k:
	if a2 != 0 {
		goto l
	}
	aq = A
	aH = H
	aI = I
	aJ = Y
	aK = Z
	aL = K
	aM = J
	aN = aa
	aO = ab
m:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(k == 7) != 0 {
		goto n
	}
o:
	cZ = m.G1
	if cZ == 0 {
		goto p
	}
	aP = aq
	aQ = aH
	aR = aI
	aS = aJ
	aT = aK
	aU = aL
	aV = aM
	aW = aN
	aX = aO
c:
	c0 = m.G1
	if c0 == 0 {
		goto q
	}
	aY = aP
r:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(k == 8) != 0 {
		goto s
	}
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 44
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = bP
	H = bZ
	B = bQ
	I = bS
	aZ = bR
	Y = bT
	Z = bU
	a0 = bV
	J = bW
	aa = bX
	ab = bY
	goto e
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = w
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = v
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 44
	m.StepsLeft = b
	return 0
f:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	k = b6
	goto g
h:
	b8 = m.G0
	a1 = b8 - 96
	m.G0 = a1
	c = a1
	K = base.B2i32(2 <= uint32(A))
	goto i
j:
	a2 = b9
	goto k
l:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	L = A
	ac = H
w:
	cb = m.G1
	if cb|ac == 0 {
		N = L >> 1
		goto x
	}
	cc = m.G1
	a4 = 0
	if base.B2i32(cc == a4)|base.B2i32(k == a4) != 0 {
		goto y
	}
	a5 = L
z:
	N = a5
x:
	cf = m.G1
	if cf != 0 {
		goto A
	}
	ar = 0
	cg = base.B2i32(ar < N)
	if ar < N {
		goto B
	}
	a6 = ar
C:
	a7 = cg
	a8 = a6
D:
	a9 = N
	as = a7
	d = a8
E:
	ch = m.G1
	if ch == 0 {
		goto F
	}
	ae = a9
	e = Z
	g = K
	f = aa
	i = ab
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	bd = ae
	be = as
	bf = I
I:
	O = bd
	x = be
	P = bf
	bg = J
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl != 0 {
		goto K
	}
	C = base.B2i32(uint32(O) < 1073741569)
L:
	cm = m.G1
	if cm == 0 {
		goto M
	}
	af = O
N:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(k == 1) != 0 {
		goto O
	}
	ag = P
P:
	cq = m.G1
	if cq == 0 {
		goto Q
	}
	bj = af
R:
	aw = bj
	y = ag
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	z = aw
	ax = x
	D = C
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	ai = z
	aj = ax
W:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
	ay = y
Y:
	cB = m.G1
	if cB == 0 {
		V = ai
		W = aj
		G = ay
		X = D
		goto b
	}
	bq = ai
	ak = aj
	az = ay
	al = D
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	aA = bq
	bs = ak
	Q = az
	aB = al
ab:
	cD = m.G1
	if cD == 0 {
		goto ac
	}
	bu = bs
ad:
	aC = aA
	aD = bu
	bv = Q
	aE = aB
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	R = aC
	bz = aD
	S = bv
	E = aE
ag:
	cF = m.G1
	if cF != 0 {
		goto ah
	}
	T = base.B2i32(R == 0)
ai:
	cG = m.G1
	if cG == 0 {
		goto aj
	}
	am = R
ak:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 3) != 0 {
		goto al
	}
	bC = S
am:
	bD = am
	F = bC
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	an = bD
ap:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 4) != 0 {
		goto aq
	}
	ao = an
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	U = T
at:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 5) != 0 {
		goto au
	}
	aG = ao
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	ap = aG
ax:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 6) != 0 {
		goto ay
	}
	bI = F
az:
	V = ap
	W = U
	G = bI
	X = E
b:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	aq = V
	aH = W
	aI = G
	aJ = d
	aK = e
	aL = g
	aM = X
	aN = f
	aO = i
	goto m
v:
	if A == 0 {
		a9 = A
		as = H
		d = 16
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	L = a3
	ac = base.B2i32(a3&1 == 0)
	goto w
y:
	m.StepsLeft = b - 1
	cd = Fn3881(m, L)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = L
		o = ac
		p = I
		q = Y
		r = Z
		s = K
		t = J
		u = aa
		v = ab
		w = 0
		goto a
	}
	a5 = cd
	goto z
A:
	a7 = ac
	a8 = Y
	goto D
B:
	a6 = N
	goto C
F:
	at = B + 12
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if ci&32 != 0 {
		goto aB
	}
	ad = at
aC:
	ba = B + 8
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ae = base.B2i32(uint32(bb+ad) <= uint32(ad))
	e = ad
	g = at
	f = bb
	i = ba
	goto G
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	ad = cj
	goto aC
H:
	if ae != 0 {
		bq = ae
		ak = as
		az = I
		al = J
		goto Z
	}
	bc = 0
	bd = bc
	be = bc
	bf = 1
	goto I
K:
	C = bg
	goto L
M:
	if C != 0 {
		aw = O
		y = P
		goto S
	}
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O<<(uint(bh)%32) | bh
	af = c + 80
	goto N
O:
	au = 1
	m.StepsLeft = b - 1
	co = Fn6295(m, P, 43, au, af)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == au {
		n = af
		o = x
		p = P
		q = d
		r = e
		s = g
		t = C
		u = f
		v = i
		w = au
		goto a
	}
	ag = co
	goto P
Q:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if cr&32 != 0 {
		goto aD
	}
	av = g
aE:
	ct = base.B2i32(av != e)
	if av != e {
		aP = ct
		aQ = x
		aR = ag
		aS = d
		aT = e
		aU = g
		aV = C
		aW = f
		aX = i
		goto c
	}
	bi = 0
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if f != cu {
		aP = bi
		aQ = x
		aR = ag
		aS = d
		aT = e
		aU = g
		aV = C
		aW = f
		aX = i
		goto c
	}
	bj = bi
	goto R
aD:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	av = cs
	goto aE
T:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(x+e))))
	bk = cw + aw
	ah = x + 1
	bl = base.B2i32(f != ah)
	if f != ah {
		O = bk
		x = ah
		P = y
		bg = bl
		goto J
	}
	z = bk
	ax = ah
	D = bl
	goto U
V:
	if d != 0 {
		aA = z
		bs = ax
		Q = y
		aB = D
		goto ab
	}
	bm = base.B2i32(z == 0)
	if z == 0 {
		V = z
		W = bm
		G = y
		X = D
		goto b
	}
	bn = 1
	bo = z<<(uint(bn)%32) | bn
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	ai = bo
	aj = bm
	goto W
X:
	bp = 1
	m.StepsLeft = b - 1
	cz = Fn6295(m, y, 43, bp, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == bp {
		n = ai
		o = aj
		p = y
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 2
		goto a
	}
	ay = cz
	goto Y
aa:
	br = 0
	if d != 0 {
		aC = br
		aD = ak
		bv = az
		aE = al
		goto ae
	}
	V = br
	W = ak
	G = 1
	X = al
	goto b
ac:
	bt = base.B2i32(Q != 1)
	if Q != 1 {
		R = aA
		bz = bt
		S = Q
		E = aB
		goto ag
	}
	bu = bt
	goto ad
af:
	aF = -1
	if 32 <= uint32(d) {
		goto aF
	}
	bw = int32(int64(aF<<(uint(d)%32)) ^ int64(aF))
aG:
	bx = 1
	by = bw & aC << (uint(bx) % 32)
	V = by
	W = aD
	G = by | bx
	X = aE
	goto b
aF:
	bw = aF
	goto aG
ah:
	T = bz
	goto ai
aj:
	if T != 0 {
		bD = R
		F = S
		goto an
	}
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R<<(uint(bA)%32) | bA
	am = c - -64
	goto ak
al:
	bB = 1
	m.StepsLeft = b - 1
	cI = Fn6295(m, S, 43, bB, am)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == bB {
		n = am
		o = T
		p = S
		q = d
		r = e
		s = g
		t = E
		u = f
		v = i
		w = 3
		goto a
	}
	bC = cI
	goto am
ao:
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d<<(uint(bE)%32) | bE
	an = c + 48
	goto ap
aq:
	bF = 1
	m.StepsLeft = b - 1
	cM = Fn6295(m, 3, 136, bF, an)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == bF {
		n = an
		o = T
		p = F
		q = d
		r = e
		s = g
		t = E
		u = f
		v = i
		w = 4
		goto a
	}
	ao = cM
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	U = c + 32
	goto at
au:
	bG = 1
	m.StepsLeft = b - 1
	cQ = Fn6295(m, ao, 45, bG, U)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == bG {
		n = ao
		o = U
		p = F
		q = d
		r = e
		s = g
		t = E
		u = f
		v = i
		w = 5
		goto a
	}
	aG = cQ
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	ap = c + 16
	goto ax
ay:
	bH = 1
	m.StepsLeft = b - 1
	cU = Fn6295(m, F, 38, bH, ap)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == bH {
		n = ap
		o = U
		p = F
		q = d
		r = e
		s = g
		t = E
		u = f
		v = i
		w = 6
		goto a
	}
	bI = cU
	goto az
aA:
	m.G0 = c + 96
	m.StepsLeft = b
	return G
n:
	bJ = 1
	m.StepsLeft = b - 1
	Fn6149(m, aq, 0, bJ)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bJ {
		n = aq
		o = aH
		p = aI
		q = aJ
		r = aK
		s = aL
		t = aM
		u = aN
		v = aO
		w = 7
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c1 = *(*int32)(unsafe.Add(a, _consts[47]))
	aY = c1
	goto r
s:
	m.StepsLeft = b - 1
	Fn2311(m, aY, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		n = aY
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		u = aW
		v = aX
		w = 8
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dw = Fn3881(m, K)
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
	dP = Fn3889(m, an, aQ)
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
	ej = *(*int32)(unsafe.Add(a, _consts[59]))
	aT = ej
	goto a6
a7:
	m.StepsLeft = b - 1
	el = Fn4730(m, aT, ap, aS)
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
	ez = Fn2338(m, k, 17937184)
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
	h1 = Fn5810(m, aN)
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
		eW = *(*int32)(unsafe.Add(a, _consts[8]))
		eX = *(*int32)(unsafe.Add(a, _consts[7]))
		ar = eX
		a0 = eW
		goto bg
	}
	b0 = 1
	a2 = base.I32_wrap_i64(A)<<(uint(b0)%32) | b0
	goto f
bh:
	m.StepsLeft = b - 1
	eZ = Fn2662(m, ar, a0, 10, 20)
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
	Fn6011(m, n)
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
	fH = Fn1628(m, o, C)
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
	fM = Fn6295(m, o, 37, a8, Q)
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
	Fn3856(m)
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
	gp = Fn6163(m, W, X)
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
	gu = Fn6295(m, W, 140, be, Y)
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
	g1 = *(*int32)(unsafe.Add(a, _consts[8]))
	g2 = *(*int32)(unsafe.Add(a, _consts[7]))
	aG = g2
	bl = g1
	goto co
cp:
	m.StepsLeft = b - 1
	g4 = Fn2662(m, aG, bl, 10, 20)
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
	Fn6011(m, p)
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
	hq = Fn1621(m, q, x)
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
	hv = Fn6295(m, q, 45, cT, aJ)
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
	hy = *(*int32)(unsafe.Add(a, _consts[60]))
	aK = hy
	goto az
aA:
	cV = 1
	m.StepsLeft = b - 1
	hA = Fn5883(m, aK, l, y, cV)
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
	Fn6149(m, aL, 0, cW)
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
	hH = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = hH
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2311(m, aM, 16826396, 0)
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
	hM = *(*int32)(unsafe.Add(a, _consts[53]))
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
		ag = 18598476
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
	c1 = 18599684
cG:
	ag = c1
	goto c
cE:
	ag = 18598472
	goto c
cD:
	ag = 18598468
	goto c
cF:
	c1 = 18598396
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
	Fn2311(m, bx, 16941562, w)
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
func Fn5909(m *base.Module, l0 int32) {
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
	bh = Fn1609(m, e, ax)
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
	bm = Fn6295(m, l, 135, T, C)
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
	bp = Fn1571(m, D, l, ay)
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
	bx = Fn1609(m, f, 2000000001)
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
	bC = Fn6295(m, n, 135, aG, o)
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
	bF = Fn1571(m, H, n, 2000000001)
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
	bL = Fn5805(m, J)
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
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	K = bP
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2311(m, K, 16856655, 0)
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
	bU = *(*int32)(unsafe.Add(a, _consts[2]))
	L = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2311(m, L, 16856475, 0)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	N = bZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2311(m, N, 16856637, 0)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[2]))
	O = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2311(m, O, 16856672, 0)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	P = b9
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2311(m, P, 16856735, 0)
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
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = ce
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2311(m, ai, 16856522, 0)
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
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+8)))
	m.StepsLeft = b - 1
	c3 = Fn6141(m, c2)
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
	c6 = Fn2856(m, ah)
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
	du = *(*int32)(unsafe.Add(a, _consts[7]))
	bx = du + 8
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	aW = bx
	aX = dv
	goto aX
aY:
	m.StepsLeft = b - 1
	dx = Fn4069(m, r, 16815153, 3233, -1)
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
	dB = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4070(m, r, 16815153, 16786030, v)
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
	dS = Fn3881(m, y)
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
	dY = Fn5939(m, z, S, 0)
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
	d5 = Fn1942(m, ao)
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
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if d9 <= bI {
		a5 = a4
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bI*12)+uint32(_consts[1])))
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
	eu = Fn4071(m, B, 5, 16838830, 3265)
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
	eL = Fn1942(m, as)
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
	eP = *(*int32)(unsafe.Add(a, _consts[0]))
	if eP <= bV {
		a9 = a8
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bV*12)+uint32(_consts[1])))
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
	fa = Fn4071(m, D, 5, 16838830, 3265)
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
	fM = Fn4071(m, F, 5, 16838830, 3265)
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
	fR = Fn5298(m, av, W)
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
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	fU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if fU != 0 {
		bf = ce
		goto b0
	}
	ax = ce
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn2311(m, ax, 16844527, 0)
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
	Fn2311(m, bf, 16817025, 0)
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
	gB = Fn4071(m, G, 5, 16838830, 3265)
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
	gG = Fn5298(m, aD, aa)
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
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	gJ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if gJ != 0 {
		bk = cp
		goto cs
	}
	aF = cp
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn2311(m, aF, 16844527, 0)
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
	Fn2311(m, bk, 16817025, 0)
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
	Fn6149(m, I, 2, 3)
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
	Fn6149(m, bo, 2, 3)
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
func Fn6061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cA = Fn6052(m, y)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ax
	}
	bb = cA
	goto av
aw:
	cD = *(*int32)(unsafe.Add(a, _consts[61]))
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
	cT = Fn5137(m, d, e, Z)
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
	cX = Fn5135(m, d, c, e)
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
	dn = Fn2766(m, L, 4)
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
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn2655(m, aj, 16782428, u)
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
	dT = *(*int32)(unsafe.Add(a, _consts[5]))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+552)))
	Q = dU
	ak = base.I32_wrap_i64(a0)
	goto a5
a6:
	m.StepsLeft = b - 1
	dW = Fn2695(m, Q, P, ak)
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
	Fn2656(m)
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
	Fn2653(m)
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
	eG = *(*int32)(unsafe.Add(a, _consts[61]))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = base.I32_div_s(aO-eH, int32(24))
	aP = eI & 65535
	goto bo
bp:
	m.StepsLeft = b - 1
	eK = Fn6057(m, aN, aP)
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
	Fn2721(m, c, g)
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
	fj = Fn6016(m, T)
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
	fm = Fn5176(m, as)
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
	Fn6017(m, T, 3645, V)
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
	Fn6018(m, T, V)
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
	fF = Fn5185(m, v, av, g)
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
	Fn2721(m, c, g)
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
	fM = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = fM
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2311(m, aZ, 16801388, 0)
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
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, eC, eD, eE, eF, eG, t, eH, eI, eJ, eK, eL, eM, eN, eO, w int32
	var c, x, aD, bY, bZ, aE, P, eP, eQ, eR, eS, eT, eU, eV, g, eW int32
	var eX, b0, eY, aa, e, eZ, ab, e0, b1, J, e1, e2, e3, e4, e5, K int32
	var e6, e7, e8, e9, fa, fb, aF, b2, b3, b4, b5, b6, fc, fd, fe, ff int32
	var fg, fh, fi, b7, fj, b8, b9, fk, fl, Q, ca, R, S, fm, fn, cb int32
	var cc, fo, fp, aG, cd, fq, aH, aI, aJ, fr, fs, ce, ft, cf, aK, aL int32
	var fu, cg, fv, fw, fx, fy, fz, fA, fB, fC, ch, fD, ci, fE, fF, fG int32
	var fH, fI, fJ, L, fK, fL, fM, fN, cj, fO, ck, aM, u, fP, aN, cl int32
	var ac, aO, cm, cn, aP, co, cp, aQ, cq, cr, aR, cs, ct, fQ, aS, ad int32
	var ae, cu, fR, cv, af, ag, cw, N, cx, fS, T, ah, fT, fU, fV, aT int32
	var cy, aU, cz, fW, cA, cB, ai, aV, cC, cD, aW, aX, aY, cE, cF, cG int32
	var aZ, a0, cH, cI, cJ, cK, cL, fX, cM, cN, fY, a1, fZ, aj, cO, cP int32
	var a2, cQ, ak, a3, cR, cS, a4, cT, cU, a5, cV, cW, a6, cX, cY, f0 int32
	var a7, cZ, c0, c1, a8, a9, c2, c3, al, r, f, am, h, f1, c4, c5 int32
	var c6, y, an, c7, f2, ba, c8, ao, bb, c9, da, bc, db, dc, bd, dd int32
	var de, be, df, dg, f3, ap, dh, f4, f5, aq, f6, f7, f8, f9, ga, bf int32
	var gb, gc, gd, z, bg, bh, ge, gf, gg, gh, gi, gj, gk, bi, gl, di int32
	var gm, gn, A, gp, bj, gq, bk, dj, dk, dl, dm, dn, do, dp, ar, dq int32
	var gr, gs, dr, gt, ds, gu, gv, dt, du, dv, dw, gw, gx, gy, gz, gA int32
	var gB, bl, gC, gD, gE, dx, dy, gF, bm, gG, U, dz, gH, gI, s, gJ int32
	var gK, gL, i, gM, gN, gO, dA, gP, gQ, bn, as, gR, gS, gT, dB, dC int32
	var V, gU, gV, bo, dD, dE, bp, dF, at, bq, dG, dH, br, dI, dJ, bs int32
	var dK, dL, bt, dM, dN, gW, bu, dO, bv, gX, bw, bx, W, gY, dP, dQ int32
	var gZ, g0, g1, g2, g3, by, g4, g5, g6, bz, bA, dR, g7, g8, g9, ha int32
	var hb, hc, hd, dS, he, hf, au, bB, hg, dT, hh, hi, dU, hj, hk, hl int32
	var hm, hn, ho, hp, bC, hq, hr, hs, dV, ht, B, hu, hv, av, hw, hx int32
	var hy, dW, C, d, D, q, hz, dX, hA, aw, X, hB, dY, hC, dZ, bD int32
	var hD, hE, hF, hG, hH, bE, hI, hJ, hK, E, bF, bG, hL, hM, hN, hO int32
	var hP, hQ, hR, bH, hS, d0, hT, hU, F, hV, bI, hW, bJ, d1, d2, d3 int32
	var d4, d5, d6, d7, ax, d8, hX, hY, d9, hZ, ea, h0, h1, eb, ec, ed int32
	var ee, h2, h3, h4, h5, h6, h7, bK, h8, h9, ia, ef, ib, bL, ic, G int32
	var id, bM, eg, ay, bN, eh, ei, bO, ej, ek, bP, el, em, bQ, en, eo int32
	var ie, az, bR, ig, ep, ih, ii, ij, ik, il, eq, im, in, O, er, io int32
	var ip, iq, ir, is, it, iu, aA, iv, aB, iw, ix, iy, Y, iz, es, iA int32
	var iB, Z, iC, bS, bT, iD, et, iE, iF, eu, ev, iG, iH, iI, bU, bV int32
	var bW, iJ, iK, iL, iM, iN, iO, ew, iP, iQ, iR, ex, iS, H, iT, iU int32
	var iV, iW, iX, iY, iZ, aC, i0, i1, ey, bX, i2, ez, i3, j, k, l int32
	var n, o, p, i4, i5, i6, i7, i8, i9, v, ja, jb, jc int32
	var eA, eB int64
	_, _ = fv, iW
	I = 0
	eC = m.G1
	if eC == 2 {
		goto y
	}
	w = l0
	c = l1
	x = l2
	aD = I
	bY = I
	bZ = I
	aE = I
	P = I
z:
	eP = m.G1
	if eP == 2 {
		goto A
	}
	g = I
B:
	eW = m.G1
	if eW == 0 {
		goto C
	}
	aa = bY
	e = bZ
D:
	eZ = m.G1
	if eZ == 0 {
		goto E
	}
	ab = aa
F:
	e0 = m.G1
	b1 = 0
	if base.B2i32(e0 == b1)|base.B2i32(g == b1) != 0 {
		goto G
	}
H:
	cj = ab
I:
	fO = m.G1
	if fO == 0 {
		goto J
	}
	aM = aD
	u = cj
K:
	fP = m.G1
	if fP == 0 {
		goto L
	}
	al = x
	r = aM
	f = u
	am = aE
	h = P
M:
	f1 = m.G1
	if f1 != 0 {
		goto N
	}
	if al != 0 {
		dB = al
		dC = r
		V = am
		goto O
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if c4 != 0 {
		C = c4
		d = r
		D = f
		q = am
		goto b
	}
	c5 = f + 24
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	y = c6
	an = c5
	c7 = base.B2i32(c6 == 0)
P:
	f2 = m.G1
	if c7|f2 == 0 {
		goto Q
	}
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
	bm = y
S:
	gG = m.G1
	if gG == 0 {
		goto T
	}
U:
	U = bm
	dz = an
V:
	gH = m.G1
	if gH == 0 {
		goto W
	}
	s = dz
X:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	i = r
Z:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 3) != 0 {
		goto aa
	}
	dA = U
ab:
	gP = m.G1
	if gP == 0 {
		goto ac
	}
	as = dA
ad:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(g == 4) != 0 {
		goto ae
	}
af:
	gT = m.G1
	if gT == 0 {
		C = as
		d = i
		D = f
		q = s
		goto b
	}
	dB = as
	dC = i
	V = s
O:
	gU = m.G1
	if gU == 0 {
		goto ag
	}
	bw = dB
	bx = dC
	W = f
ah:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
	B = bx
aj:
	hu = m.G1
	if hu == 0 {
		goto ak
	}
	av = bw
al:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(g == 6) != 0 {
		goto am
	}
	dW = av
an:
	C = dW
	d = B
	D = W
	q = V
b:
	hz = m.G1
	if hz == 0 {
		goto ao
	}
	aw = C
	X = D
ap:
	hB = m.G1
	if X != 0 {
		goto aq
	}
	dY = 1
ar:
	if dY != 0 {
		goto as
	}
	G = X
at:
	id = m.G1
	if id == 0 {
		goto au
	}
	bR = aw
av:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(g == 8) != 0 {
		goto aw
	}
	H = bR
ax:
	iT = m.G1
	if iT == 0 {
		goto ay
	}
az:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
aB:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(g == 10) != 0 {
		goto aC
	}
aD:
	aC = d
d:
	i0 = m.G1
	if i0 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 32
	eG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	w = eH
	c = eO
	x = eI
	aD = eJ
	bY = eK
	bZ = eL
	aE = eM
	P = eN
	goto z
a:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = p
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = o
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 32
	m.StepsLeft = b
	return 0
A:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	g = eV
	goto B
C:
	eX = m.G0
	b0 = eX - 16
	m.G0 = b0
	eY = *(*int32)(unsafe.Add(a, _consts[62]))
	aa = eY
	e = b0
	goto D
E:
	if aa != 0 {
		cj = aa
		goto I
	}
	ab = e + 8
	goto F
G:
	J = 0
	e1 = m.G1
	if e1 == 2 {
		goto aF
	}
	aF = ab
	b2 = J
	b3 = J
	b4 = J
	b5 = J
	b6 = J
aG:
	fc = m.G1
	if fc == 2 {
		goto aH
	}
	b7 = J
aI:
	fj = m.G1
	if fj == 0 {
		goto aJ
	}
	Q = b2
	ca = b3
	R = b5
	S = b6
aK:
	fm = m.G1
	if fm == 0 {
		goto aL
	}
	aH = Q
	aI = ca
	aJ = S
aM:
	fr = m.G1
	if fr == 0 {
		goto aN
	}
	aK = aI
	aL = b4
aO:
	fu = m.G1
	cg = 0
	if base.B2i32(fu == cg)|base.B2i32(b7 == cg) != 0 {
		goto aP
	}
aQ:
	fx = m.G1
	if fx == 0 {
		goto aR
	}
g:
	fB = m.G1
	if fB == 0 {
		goto aS
	}
c:
	fC = m.G1
	if fC == 0 {
		goto aT
	}
h:
	fN = m.G1
	if fN == 1 {
		j = x
		k = aD
		l = ab
		n = aE
		o = P
		p = 0
		goto a
	}
	goto H
aF:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 24
	e5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(K)))
	e7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	aF = e6
	b2 = e7
	b3 = e8
	b4 = fb
	b5 = e9
	b6 = fa
	goto aG
aU:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aL
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 24
	goto h
aH:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	b7 = fi
	goto aI
aJ:
	b8 = *(*int32)(unsafe.Add(a, _consts[5]))
	b9 = b8 + 32
	fk = *(*int32)(unsafe.Add(a, uint32(b9)))
	fl = *(*int32)(unsafe.Add(a, _consts[62]))
	Q = fl
	ca = b9
	R = b8
	S = fk
	goto aK
aL:
	if Q == 0 {
		goto aV
	}
	if Q != S {
		aG = Q
		goto e
	}
	goto c
e:
	cd = R + 45
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	aH = aG
	aI = base.B2i32(fq != 1)
	aJ = cd
	goto aM
aW:
	cc = cb + 12
	fo = *(*int32)(unsafe.Add(a, uint32(cc)))
	if S == fo {
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cc)))
	aG = fp
	goto e
aV:
	fn = *(*int32)(unsafe.Add(a, _consts[7]))
	cb = *(*int32)(unsafe.Add(a, uint32(fn+28)))
	if cb != 0 {
		goto aW
	}
	if S != 0 {
		aG = 0
		goto e
	}
	goto c
aN:
	if aI != 0 {
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, _consts[7]))
	ce = fs + 28
	ft = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ft+24)))
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[63]))) = 0
	aK = cf + 88
	aL = ce
	goto aO
aP:
	m.StepsLeft = b - 1
	fv = Fn7107(m, aK)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto aU
	}
	goto aQ
aR:
	fy = *(*int32)(unsafe.Add(a, uint32(aL)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+24)))
	m.StepsLeft = b - 1
	Fn5658(m, fz+80)
	a = m.M
	b = m.StepsLeft
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fA != 0 {
		goto aX
	}
	goto g
aS:
	*(*int32)(unsafe.Add(a, uint32(R+32))) = aH
	goto c
aT:
	ch = R + 36
	fD = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = fD + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	*(*int32)(unsafe.Add(a, uint32(aF))) = ci
	goto h
J:
	ck = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aM = base.B2i32(ck == 0)
	u = ck
	goto K
L:
	if aM != 0 {
		a1 = P
		goto i
	}
	aN = 0
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if cl <= aN {
		aS = aN
		goto j
	}
	if 170 < uint32(c) {
		goto aY
	}
	ac = c
aZ:
	aO = *(*int32)(unsafe.Add(a, uint32(u+12)))
	cm = 1
	cn = cl - cm
	aP = ac & cn
	co = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)))
	if ac != int32(uint32(co)>>(uint(cm)%32)) {
		goto a0
	}
	ct = aP
a1:
	fQ = *(*int32)(unsafe.Add(a, uint32(aO+ct<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = fQ
	aS = 1
j:
	if aS == 0 {
		a1 = P
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	fR = base.B2i32(cu&32 == 0)
	if cu&32 == 0 {
		goto a2
	}
	cv = 0
	af = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	if af != 0 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn2673(m, ad)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if cB <= 0 {
		goto k
	}
	if 170 < uint32(c) {
		goto a5
	}
	ai = c
a6:
	aV = *(*int32)(unsafe.Add(a, uint32(u+12)))
	cC = 1
	cD = cB - cC
	aW = ai & cD
	aX = *(*int32)(unsafe.Add(a, uint32(aV+aW<<3)))
	if ai != int32(uint32(aX)>>(uint(cC)%32)) {
		goto a7
	}
	cH = aX
	cI = aW
a8:
	cJ = aV + cI<<3
	cK = cH & 1
	if cK == 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(cJ+cM))) = 0
	cN = u + cM
	fY = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = fY - 1
k:
	a1 = fR
i:
	if w != 0 {
		goto bb
	}
bc:
	c1 = 0
	a8 = c1
	a9 = c1
bd:
	c2 = 0
	c3 = base.B2i32(x == c2)
	if c3 == c2 {
		goto be
	}
bf:
	al = base.B2i32(a8 == 0)
	r = a8
	f = a9
	am = c3
	h = a1
	goto M
bb:
	aj = w
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = 12
	cP = *(*int32)(unsafe.Add(a, uint32(aj+cO)))
	a2 = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ <= a2 {
		a7 = a2
		goto l
	}
	if 170 < uint32(c) {
		goto bh
	}
	ak = c
bi:
	a3 = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	cR = 1
	cS = cQ - cR
	a4 = ak & cS
	cT = *(*int32)(unsafe.Add(a, uint32(a3+a4<<3)))
	if ak != int32(uint32(cT)>>(uint(cR)%32)) {
		goto bj
	}
	cY = a4
bk:
	f0 = *(*int32)(unsafe.Add(a, uint32(a3+cY<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(e+cO))) = f0
	a7 = 1
l:
	if a7 != 0 {
		goto bl
	}
bm:
	c0 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if c0 != 0 {
		aj = c0
		goto bg
	}
	goto bc
a2:
	if x == 0 {
		aC = ae
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = fZ
	aC = ae
	goto d
aY:
	ac = int32(uint32(c) >> 4)
	goto aZ
a0:
	cp = aP
	aQ = 1
	cq = co
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq&1 == 0 {
		aS = aN
		goto j
	}
	cr = 1
	aR = (cp + aQ) & cn
	cs = *(*int32)(unsafe.Add(a, uint32(aO+aR<<3)))
	if ac != int32(uint32(cs)>>(uint(cr)%32)) {
		cp = aR
		aQ = aQ + cr
		cq = cs
		goto bn
	}
	ct = aR
	goto a1
a3:
	ag = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if ag <= 0 {
		goto m
	}
	cw = ag & 3
	if 4 <= uint32(ag) {
		goto bo
	}
	cy = cv
bp:
	aU = cy*12 + af + 8
	cz = cw
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(fW+4))) = 0
	cA = cz - 1
	if cA != 0 {
		aU = aU + 12
		cz = cA
		goto bq
	}
m:
	m.StepsLeft = b - 1
	Fn2673(m, af)
	a = m.M
	b = m.StepsLeft
	goto a4
bo:
	N = af + 44
	cx = cv
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(N-36)))
	T = 4
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(fS+T))) = ah
	fT = *(*int32)(unsafe.Add(a, uint32(N-24)))
	*(*int32)(unsafe.Add(a, uint32(fT+T))) = ah
	fU = *(*int32)(unsafe.Add(a, uint32(N-12)))
	*(*int32)(unsafe.Add(a, uint32(fU+T))) = ah
	fV = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(fV+T))) = ah
	aT = cx + T
	if ag&2147483644 != aT {
		N = N + 48
		cx = aT
		goto br
	}
	if cw == 0 {
		goto m
	}
	cy = aT
	goto bp
a5:
	ai = int32(uint32(c) >> 4)
	goto a6
a7:
	aY = 1
	cE = aX
	cF = aW
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE&1 == 0 {
		goto k
	}
	cG = 1
	aZ = (aY + cF) & cD
	a0 = *(*int32)(unsafe.Add(a, uint32(aV+aZ<<3)))
	if ai != int32(uint32(a0)>>(uint(cG)%32)) {
		aY = aY + cG
		cE = a0
		cF = aZ
		goto bs
	}
	cH = a0
	cI = aZ
	goto a8
a9:
	cL = u + 8
	fX = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = fX - 1
	goto ba
bh:
	ak = int32(uint32(c) >> 4)
	goto bi
bj:
	cU = a4
	a5 = 1
	cV = cT
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV&1 == 0 {
		a7 = a2
		goto l
	}
	cW = 1
	a6 = (cU + a5) & cS
	cX = *(*int32)(unsafe.Add(a, uint32(a3+a6<<3)))
	if ak != int32(uint32(cX)>>(uint(cW)%32)) {
		cU = a6
		a5 = a5 + cW
		cV = cX
		goto bt
	}
	cY = a6
	goto bk
bl:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cZ != 0 {
		a8 = cZ
		a9 = aj
		goto bd
	}
	goto bm
be:
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	goto bf
N:
	y = al
	an = am
	c7 = h
	goto P
Q:
	ba = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c8 <= ba {
		ap = ba
		goto n
	}
	if 170 < uint32(c) {
		goto bu
	}
	ao = c
bv:
	bb = *(*int32)(unsafe.Add(a, uint32(y+12)))
	c9 = 1
	da = c8 - c9
	bc = ao & da
	db = *(*int32)(unsafe.Add(a, uint32(bb+bc<<3)))
	if ao != int32(uint32(db)>>(uint(c9)%32)) {
		goto bw
	}
	dg = bc
bx:
	f3 = *(*int32)(unsafe.Add(a, uint32(bb+dg<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f3
	ap = 1
n:
	dh = base.B2i32(ap == 0)
	if ap == 0 {
		U = y
		dz = dh
		goto V
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = y
	d = f4
	D = f
	q = dh
	goto b
bu:
	ao = int32(uint32(c) >> 4)
	goto bv
bw:
	dc = bc
	bd = 1
	dd = db
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dd&1 == 0 {
		ap = ba
		goto n
	}
	de = 1
	be = (dc + bd) & da
	df = *(*int32)(unsafe.Add(a, uint32(bb+be<<3)))
	if ao != int32(uint32(df)>>(uint(de)%32)) {
		dc = be
		bd = bd + de
		dd = df
		goto by
	}
	dg = be
	goto bx
R:
	aq = 0
	f6 = m.G1
	if f6 == 2 {
		goto bz
	}
	z = aq
	bg = aq
	bh = aq
bA:
	ge = m.G1
	if ge == 2 {
		goto bB
	}
	bi = aq
bC:
	gl = m.G1
	di = 0
	if base.B2i32(gl == di)|base.B2i32(bi == di) != 0 {
		goto bD
	}
	A = bh
bE:
	gp = m.G1
	if gp == 0 {
		goto bF
	}
	bj = bg
bG:
	gq = m.G1
	if gq == 0 {
		goto bH
	}
	ar = z
	dq = bj
bI:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(bi == 1) != 0 {
		goto bJ
	}
	ds = ar
bK:
	gu = m.G1
	if gu == 0 {
		goto bL
	}
o:
	gv = m.G1
	if gv == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dy = 1
	gF = m.G1
	if gF == dy {
		j = y
		k = r
		l = f
		n = an
		o = h
		p = dy
		goto a
	}
	bm = dx
	goto S
bz:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 12
	ga = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(bf)))
	gc = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	z = gb
	bg = gc
	bh = gd
	goto bA
q:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = dw
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = dt
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = dv
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 12
	dx = 0
	goto p
bB:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bi = gk
	goto bC
bD:
	m.StepsLeft = b - 1
	gm = Fn2731(m, 16)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		dt = z
		du = bg
		dv = bh
		dw = 0
		goto q
	}
	A = gm
	goto bE
bF:
	eA = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = eA
	*(*int64)(unsafe.Add(a, uint32(A))) = eA
	bj = base.B2i32(z <= 0)
	goto bG
bH:
	if bj != 0 {
		goto o
	}
	bk = 2
	dj = int32(uint32(z) >> 3)
	dk = dj | int32(uint32(int32(uint32(z)>>(uint(bk)%32))|z|dj)>>(uint(bk)%32))
	dl = 4
	dm = dk | int32(uint32(dk)>>(uint(dl)%32))
	dn = dm | int32(uint32(dm)>>8)
	do = int32(uint32(dn) >> 16)
	dp = (dn|do)<<(uint(bk)%32) + dl
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	ar = dp
	dq = do
	goto bI
bJ:
	m.StepsLeft = b - 1
	gs = Fn2663(m, ar, 8)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gt = m.G1
	if gt == dr {
		dt = ar
		du = dq
		dv = A
		dw = dr
		goto q
	}
	ds = gs
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ds
	goto o
bM:
	dx = A
	goto p
T:
	*(*int32)(unsafe.Add(a, uint32(an))) = bm
	goto U
W:
	gI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = gI
	goto X
Y:
	m.StepsLeft = b - 1
	gK = Fn6167(m, r, s, f)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		j = U
		k = r
		l = f
		n = s
		o = h
		p = 2
		goto a
	}
	i = gK
	goto Z
aa:
	m.StepsLeft = b - 1
	gN = Fn5613(m, U, c, i)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		j = U
		k = i
		l = f
		n = s
		o = h
		p = 3
		goto a
	}
	dA = gN
	goto ab
ac:
	gQ = base.B2i32(i == 0)
	if i == 0 {
		C = gQ
		d = i
		D = f
		q = s
		goto b
	}
	bn = i & 3
	if bn != 0 {
		C = bn
		d = i
		D = f
		q = s
		goto b
	}
	as = bn
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2721(m, f, i)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		j = as
		k = i
		l = f
		n = s
		o = h
		p = 4
		goto a
	}
	goto af
ag:
	gV = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = gV + 576
	dD = *(*int32)(unsafe.Add(a, uint32(bo)))
	dE = e + 12
	bp = 0
	dF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dF <= bp {
		bu = bp
		goto r
	}
	if 170 < uint32(c) {
		goto bN
	}
	at = c
bO:
	bq = *(*int32)(unsafe.Add(a, uint32(dD+12)))
	dG = 1
	dH = dF - dG
	br = at & dH
	dI = *(*int32)(unsafe.Add(a, uint32(bq+br<<3)))
	if at != int32(uint32(dI)>>(uint(dG)%32)) {
		goto bP
	}
	dN = br
bQ:
	gW = *(*int32)(unsafe.Add(a, uint32(bq+dN<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = gW
	bu = 1
r:
	dO = 0
	bv = base.B2i32(bu == dO)
	if bv == dO {
		goto bR
	}
	bw = bv
	bx = dE
	W = bo
	goto ah
bN:
	at = int32(uint32(c) >> 4)
	goto bO
bP:
	dJ = br
	bs = 1
	dK = dI
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dK&1 == 0 {
		bu = bp
		goto r
	}
	dL = 1
	bt = (dJ + bs) & dH
	dM = *(*int32)(unsafe.Add(a, uint32(bq+bt<<3)))
	if at != int32(uint32(dM)>>(uint(dL)%32)) {
		dJ = bt
		bs = bs + dL
		dK = dM
		goto bS
	}
	dN = bt
	goto bQ
bR:
	gX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = bv
	d = gX
	D = bo
	q = V
	goto b
ai:
	dP = 2
	dQ = 0
	gZ = m.G1
	if gZ == dP {
		goto bT
	}
	bz = 6
	bA = dP
	dR = dQ
bU:
	g7 = m.G1
	if g7 == 2 {
		goto bV
	}
	dS = dQ
bW:
	he = m.G1
	if he == 0 {
		goto bX
	}
	au = bz
	bB = dR
bY:
	hg = m.G1
	dT = 0
	if base.B2i32(hg == dT)|base.B2i32(dS == dT) != 0 {
		goto bZ
	}
	dU = au
b0:
	hj = m.G1
	if hj == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ht = m.G1
	if ht == 1 {
		j = bw
		k = bx
		l = W
		n = V
		o = h
		p = 5
		goto a
	}
	B = dV
	goto aj
bT:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(by)))
	g5 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = g4
	bA = g5
	dR = g6
	goto bU
b2:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = au
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bB
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	dV = 0
	goto s
bV:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dS = hd
	goto bW
bX:
	hf = *(*int32)(unsafe.Add(a, _consts[7]))
	au = bz<<12 | 26
	bB = hf
	goto bY
bZ:
	m.StepsLeft = b - 1
	hh = Fn2662(m, bB, bA, au, 20)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto b2
	}
	dU = hh
	goto b0
b1:
	dV = dU
	goto s
ak:
	*(*int32)(unsafe.Add(a, uint32(B+16))) = 2
	*(*int32)(unsafe.Add(a, uint32(B+12))) = c
	*(*int32)(unsafe.Add(a, uint32(B+8))) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(W)))
	av = hv
	goto al
am:
	m.StepsLeft = b - 1
	hx = Fn5613(m, av, c, B)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		j = av
		k = B
		l = W
		n = V
		o = h
		p = 6
		goto a
	}
	dW = hx
	goto an
ao:
	dX = w + 28
	hA = *(*int32)(unsafe.Add(a, uint32(dX)))
	aw = dX
	X = hA
	goto ap
aq:
	dY = hB
	goto ar
as:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(g == 7) != 0 {
		goto b3
	}
	bL = X
b4:
	ic = m.G1
	if ic == 0 {
		goto b5
	}
b6:
	G = bL
	goto at
b3:
	dZ = 2
	bD = 0
	hD = m.G1
	if hD == dZ {
		goto b7
	}
	E = dZ
	bF = bD
	bG = bD
b8:
	hL = m.G1
	if hL == 2 {
		goto b9
	}
	bH = bD
ca:
	hS = m.G1
	d0 = 0
	if base.B2i32(hS == d0)|base.B2i32(bH == d0) != 0 {
		goto cb
	}
	F = bG
cc:
	hV = m.G1
	if hV == 0 {
		goto cd
	}
	bI = bF
ce:
	hW = m.G1
	if hW == 0 {
		goto cf
	}
	ax = E
	d8 = bI
cg:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(bH == 1) != 0 {
		goto ch
	}
	ea = ax
ci:
	h0 = m.G1
	if h0 == 0 {
		goto cj
	}
t:
	h1 = m.G1
	if h1 == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ib = m.G1
	if ib == 1 {
		j = aw
		k = d
		l = X
		n = q
		o = h
		p = 7
		goto a
	}
	bL = ef
	goto b4
b7:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 12
	hH = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(bE)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	E = hI
	bF = hJ
	bG = hK
	goto b8
v:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = ee
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = eb
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = ed
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 12
	ef = 0
	goto u
b9:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	bH = hR
	goto ca
cb:
	m.StepsLeft = b - 1
	hT = Fn2731(m, 16)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		eb = E
		ec = bF
		ed = bG
		ee = 0
		goto v
	}
	F = hT
	goto cc
cd:
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(F))) = eB
	bI = base.B2i32(E <= 0)
	goto ce
cf:
	if bI != 0 {
		goto t
	}
	bJ = 2
	d1 = int32(uint32(E) >> 3)
	d2 = d1 | int32(uint32(int32(uint32(E)>>(uint(bJ)%32))|E|d1)>>(uint(bJ)%32))
	d3 = 4
	d4 = d2 | int32(uint32(d2)>>(uint(d3)%32))
	d5 = d4 | int32(uint32(d4)>>8)
	d6 = int32(uint32(d5) >> 16)
	d7 = (d5|d6)<<(uint(bJ)%32) + d3
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	ax = d7
	d8 = d6
	goto cg
ch:
	m.StepsLeft = b - 1
	hY = Fn2663(m, ax, 8)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	hZ = m.G1
	if hZ == d9 {
		eb = ax
		ec = d8
		ed = F
		ee = d9
		goto v
	}
	ea = hY
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ea
	goto t
ck:
	ef = F
	goto u
b5:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL
	goto b6
au:
	bM = 0
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	if eg <= bM {
		az = bM
		goto w
	}
	if 170 < uint32(c) {
		goto cl
	}
	ay = c
cm:
	bN = *(*int32)(unsafe.Add(a, uint32(G+12)))
	eh = 1
	ei = eg - eh
	bO = ay & ei
	ej = *(*int32)(unsafe.Add(a, uint32(bN+bO<<3)))
	if ay != int32(uint32(ej)>>(uint(eh)%32)) {
		goto cn
	}
	eo = bO
co:
	ie = *(*int32)(unsafe.Add(a, uint32(bN+eo<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ie
	az = 1
w:
	if az != 0 {
		aC = d
		goto d
	}
	bR = az
	goto av
cl:
	ay = int32(uint32(c) >> 4)
	goto cm
cn:
	ek = bO
	bP = 1
	el = ej
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if el&1 == 0 {
		az = bM
		goto w
	}
	em = 1
	bQ = (ek + bP) & ei
	en = *(*int32)(unsafe.Add(a, uint32(bN+bQ<<3)))
	if ay != int32(uint32(en)>>(uint(em)%32)) {
		ek = bQ
		bP = bP + em
		el = en
		goto cp
	}
	eo = bQ
	goto co
aw:
	ep = 0
	ih = m.G1
	if ih == 2 {
		goto cq
	}
	O = 16
	er = ep
cr:
	io = m.G1
	if io == 2 {
		goto cs
	}
	aA = ep
ct:
	iv = m.G1
	if iv != 0 {
		goto cu
	}
	aB = base.B2i32(O < 0)
cv:
	iw = m.G1
	if iw == 0 {
		goto cw
	}
	Y = aB
cx:
	iz = m.G1
	es = 0
	if base.B2i32(iz == es)|base.B2i32(aA == es) != 0 {
		goto cy
	}
	Z = O
cz:
	iC = m.G1
	if iC == 0 {
		goto cA
	}
	bS = Z
	bT = Y
cB:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(aA == 1) != 0 {
		goto cC
	}
cD:
	iF = m.G1
	if iF == 0 {
		goto cE
	}
	eu = bS
	ev = bT
cF:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(aA == 2) != 0 {
		goto cG
	}
cH:
	iI = m.G1
	if iI == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iS = m.G1
	if iS == 1 {
		j = bR
		k = d
		l = G
		n = q
		o = h
		p = 8
		goto a
	}
	H = ex
	goto ax
cq:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 8
	il = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(eq)))
	in = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	O = im
	er = in
	goto cr
f:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = bW
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bU
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = bV
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 8
	ex = 0
	goto x
cs:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	aA = iu
	goto ct
cu:
	aB = er
	goto cv
cw:
	if aB != 0 {
		bS = O
		bT = aB
		goto cB
	}
	ix = *(*int32)(unsafe.Add(a, _consts[5]))
	iy = *(*int32)(unsafe.Add(a, uint32(ix+552)))
	Y = iy
	goto cx
cy:
	m.StepsLeft = b - 1
	iA = Fn2652(m, Y, O)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		bU = O
		bV = Y
		bW = 0
		goto f
	}
	Z = iA
	goto cz
cA:
	if Z == 0 {
		eu = Z
		ev = Y
		goto cF
	}
	ex = Z
	goto x
cC:
	m.StepsLeft = b - 1
	Fn2697(m)
	a = m.M
	b = m.StepsLeft
	et = 1
	iE = m.G1
	if iE == et {
		bU = bS
		bV = bT
		bW = et
		goto f
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		bU = eu
		bV = ev
		bW = 2
		goto f
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = iU | 1048576
	goto az
aA:
	m.StepsLeft = b - 1
	iW = Fn5613(m, G, c, H)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		j = H
		k = d
		l = G
		n = q
		o = h
		p = 9
		goto a
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2721(m, w, d)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		j = H
		k = d
		l = G
		n = q
		o = h
		p = 10
		goto a
	}
	goto aD
aE:
	i1 = *(*int32)(unsafe.Add(a, _consts[62]))
	if i1 == 0 {
		goto cJ
	}
cK:
	m.G0 = e + 16
	m.StepsLeft = b
	return aC
cJ:
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	bX = ey + 36
	i2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	ez = i2 - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ez
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ez
	i3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if i3 == 0 {
		goto cL
	}
cM:
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(ey+32))) = 0
	goto cM
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ex, ey, ez, eA, eB, w, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var E, e, c, N, cx, F, cy, j, k, eL, eM, eN, eO, eP, eQ, eR int32
	var f, eS, eT, cz, X, d, eU, cA, cB, G, eV, eW, cC, av, z, eX int32
	var O, eY, eZ, cD, e0, e1, e2, cE, e3, e4, cF, aw, ax, e5, cG, cH int32
	var e6, e7, e8, e9, fa, cI, fb, fc, Y, cJ, fd, fe, ff, fg, fh, fi int32
	var fj, cK, fk, cL, ay, bi, fl, cM, cN, fm, fn, az, fo, cO, fp, fq int32
	var bj, fr, fs, ft, fu, fv, fw, cP, fx, fy, fz, cQ, fA, aA, fB, fC int32
	var aB, fD, fE, fF, fG, fH, Z, fI, fJ, fK, fL, fM, aC, aa, cR, cS int32
	var cT, fN, fO, fP, fQ, fR, fS, fT, bk, fU, fV, cU, fW, fX, A, bl int32
	var fY, fZ, f0, aD, bm, f1, cV, cW, f2, f3, bn, f4, f5, f6, bo, bp int32
	var bq, f7, br, f8, f9, ga, cX, cY, cZ, c0, gb, gc, gd, ge, gf, gg int32
	var ab, gh, gi, gj, c1, gk, gl, gm, c2, gn, c3, c4, ac, P, aE, gp int32
	var c5, gq, bs, c6, gr, Q, gs, bt, aF, gt, c7, gu, c8, gv, bu, gw int32
	var c9, H, ad, gx, da, gy, gz, aG, gA, db, gB, gC, x, R, dc, gD int32
	var dd, h, aH, aI, gE, de, gF, gG, aJ, gH, df, bv, dg, bw, bx, B int32
	var gI, gJ, aK, gK, by, gL, gM, gN, gO, gP, bz, gQ, gR, gS, i, dh int32
	var di, gT, gU, gV, gW, gX, gY, gZ, ae, g0, g1, dj, bA, af, g2, g3 int32
	var dk, dl, dm, aL, g4, dn, g5, g6, bB, g7, S, do, g8, dp, g9, I int32
	var ag, ha, hb, dq, hc, aM, hd, bC, aN, he, hf, hg, dr, bD, ds, hh int32
	var bE, dt, hi, hj, bF, hk, hl, hm, aO, aP, aQ, hn, ho, hp, hq, hr int32
	var hs, bG, ht, hu, hv, du, hw, g, hx, dv, dw, J, dx, hy, bH, hz int32
	var bI, dy, bJ, dz, aR, bK, dA, dB, bL, dC, dD, bM, dE, dF, bN, dG int32
	var dH, hA, bO, dI, dJ, aS, hB, bP, dK, dL, bQ, dM, aT, bR, dN, dO int32
	var bS, dP, dQ, bT, dR, dS, bU, dT, dU, hC, bV, dV, dW, bW, dX, bX int32
	var T, bY, hD, U, dY, aU, aV, aW, bZ, b0, b1, hE, b2, hF, hG, hH int32
	var hI, hJ, aX, hK, hL, hM, hN, V, ah, b3, dZ, hO, hP, hQ, hR, hS int32
	var hT, hU, aY, hV, b4, hW, aZ, a0, d0, hX, d1, hY, a1, b5, hZ, d2 int32
	var h0, h1, a2, h2, h3, d3, h4, b6, h5, h6, h7, b7, b8, b9, h8, h9 int32
	var ia, ib, ic, id, a3, ie, ig, ih, ii, ij, ca, cb, cc, ik, cd, d4 int32
	var ce, a4, C, il, cf, im, in, io, ip, iq, cg, ir, is, it, K, ch int32
	var ci, iu, iv, iw, ix, iy, iz, iA, cj, iB, d5, iC, iD, W, iE, ai int32
	var iF, iG, aj, ak, iH, al, d6, d7, iI, iJ, d8, iK, iL, d9, ea, eb int32
	var ec, iM, iN, iO, iP, iQ, iR, ck, iS, iT, iU, ed, iV, L, iW, ee int32
	var iX, iY, iZ, a5, ef, a6, a7, i0, i1, a8, a9, ba, bb, bc, i2, eg int32
	var i3, i4, i5, i6, i7, cl, i8, i9, ja, bd, cm, eh, jb, jc, jd, je int32
	var jf, jg, jh, ei, ji, jj, cn, jk, ej, jl, jm, ek, jn, jo, jp, jq int32
	var jr, js, jt, co, ju, jv, jw, el, jx, em, cp, cq, cr, cs, ct, cu int32
	var be, cv, cw, bf, jy, bg, am, an, ao, ap, aq, ar, as, at, au, jz int32
	var jA, bh, jB, jC, jD, en, eo, ep, eq, er, es, et, eu, ev, ew, jE int32
	var jF, jG, l, n, o, p, q, r, s, t, u, v, jH, jI, jJ, jK int32
	var jL, jM, y, jN, jO, jP int32
	_, _, _ = f8, iJ, iX
	D = 0
	ex = m.G1
	if ex == 2 {
		goto B
	}
	E = l0
	e = l1
	c = l2
	N = D
	cx = D
	F = D
	cy = D
	j = D
	k = D
C:
	eL = m.G1
	if eL == 2 {
		goto D
	}
	f = D
E:
	eS = m.G1
	if eS == 0 {
		goto F
	}
	X = cx
	d = cy
G:
	eU = m.G1
	if eU == 0 {
		goto H
	}
	G = X
I:
	eV = m.G1
	if eV == 0 {
		goto J
	}
	av = E
	z = N
K:
	eX = m.G1
	if eX == 0 {
		goto L
	}
	aw = av
	ax = F
M:
	e5 = m.G1
	cG = 0
	if base.B2i32(e5 == cG)|base.B2i32(f == cG) != 0 {
		goto N
	}
	aA = aw
O:
	fB = m.G1
	if fB == 0 {
		goto P
	}
Q:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 1) != 0 {
		goto R
	}
S:
	gl = m.G1
	if gl == 0 {
		goto T
	}
	c3 = aA
	c4 = z
U:
	ac = c3
	P = c4
	aE = ax
f:
	gp = m.G1
	if gp == 0 {
		goto V
	}
	h = ac
	aH = P
	aI = aE
W:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(f == 2) != 0 {
		goto X
	}
Y:
	gG = m.G1
	if gG != 0 {
		goto Z
	}
	aJ = base.B2i32(h <= 0)
aa:
	gH = m.G1
	if gH == 0 {
		goto ab
	}
	df = k
ac:
	bv = aH
	dg = aJ
	bw = aI
	bx = j
	B = df
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = m.G1
	if gI == 0 {
		goto ae
	}
	aK = dg
af:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(f == 3) != 0 {
		goto ag
	}
	g = bw
ah:
	hx = m.G1
	if hx != 0 {
		goto ai
	}
	dv = c
aj:
	dw = bv
	J = dv
	dx = bx
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if hy != 0 {
		goto al
	}
	bH = J
am:
	hz = m.G1
	if hz == 0 {
		goto an
	}
	bZ = bH
	b0 = J
	b1 = dx
ao:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(f == 4) != 0 {
		goto ap
	}
aq:
	ij = m.G1
	if ij == 0 {
		goto ar
	}
	ca = bZ
	cb = b0
	cc = b1
as:
	ik = m.G1
	if ik == 0 {
		goto at
	}
	d4 = cb
au:
	ce = ca
	a4 = d4
	C = cc
av:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 5) != 0 {
		goto aw
	}
	L = ce
ax:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(f == 6) != 0 {
		goto ay
	}
az:
	iZ = m.G1
	if iZ == 0 {
		goto aA
	}
	a6 = a4
	a7 = B
aB:
	i0 = m.G1
	if i0 == 0 {
		goto aC
	}
	a8 = L
	a9 = a6
	ba = g
	bb = C
	bc = a7
m:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(f == 7) != 0 {
		goto aD
	}
	em = a8
aE:
	cp = h
	cq = e
	cr = c
	cs = a9
	ct = ba
	cu = f
	be = d
	cv = bb
	cw = bc
	bf = em
n:
	jy = m.G1
	if jy == 0 {
		goto aF
	}
	bg = cp
	am = cq
	an = cr
	ao = bf
	ap = cs
	aq = ct
	ar = cu
	as = be
	at = cv
	au = cw
g:
	jz = m.G1
	if jz == 0 {
		goto aG
	}
	bh = bg
aH:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(ar == 8) != 0 {
		goto aI
	}
aJ:
	jD = m.G1
	if jD == 0 {
		goto aK
	}
	en = bh
	eo = am
	ep = an
	eq = ao
	er = ap
	es = aq
	et = ar
	eu = as
	ev = at
	ew = au
aL:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(et == 9) != 0 {
		goto aM
	}
aN:
	jG = m.G1
	if jG == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 36
	eB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	eD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(w)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	E = eC
	e = eK
	c = eD
	N = eE
	cx = eF
	F = eG
	cy = eH
	j = eI
	k = eJ
	goto C
a:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = v
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = u
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 36
	m.StepsLeft = b
	return 0
D:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	f = eR
	goto E
F:
	eT = m.G0
	cz = eT - 16
	m.G0 = cz
	X = base.B2i32(c == 0)
	d = cz
	goto G
H:
	if X != 0 {
		bg = E
		am = e
		an = c
		ao = N
		ap = X
		aq = F
		ar = f
		as = d
		at = j
		au = k
		goto g
	}
	if c&3 != 0 {
		bg = E
		am = e
		an = c
		ao = N
		ap = X
		aq = F
		ar = f
		as = d
		at = j
		au = k
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = base.B2i32(cA&31 != 3)
	if cA&31 != 3 {
		bg = E
		am = e
		an = c
		ao = N
		ap = cB
		aq = F
		ar = f
		as = d
		at = j
		au = k
		goto g
	}
	G = cB
	goto I
J:
	if E != 0 {
		h = E
		aH = N
		aI = F
		goto W
	}
	eW = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = *(*int32)(unsafe.Add(a, uint32(eW+8)))
	av = base.B2i32(cC == -28)
	z = cC
	goto K
L:
	if av != 0 {
		ac = av
		P = z
		aE = F
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(z+36)))
	eY = base.B2i32(O == 0)
	if O == 0 {
		ac = eY
		P = z
		aE = O
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(O+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = base.B2i32(cD != 1)
	if cD != 1 {
		ac = e0
		P = z
		aE = O
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[7]))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+8)))
	m.StepsLeft = b - 1
	cE = Fn6153(m, e2)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		goto aP
	}
	cF = 0
aQ:
	aw = cF
	ax = O
	goto M
aP:
	e3 = *(*int32)(unsafe.Add(a, uint32(cE+8)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+20)))
	cF = e4
	goto aQ
N:
	cH = 0
	e6 = m.G1
	if e6 == 2 {
		goto aR
	}
	Y = aw
	cJ = cH
aS:
	fd = m.G1
	if fd == 2 {
		goto aT
	}
	cK = cH
aU:
	fk = m.G1
	if fk == 0 {
		goto aV
	}
	ay = Y
	bi = cJ
aW:
	fl = m.G1
	cM = 0
	if base.B2i32(fl == cM)|base.B2i32(cK == cM) != 0 {
		goto aX
	}
	az = ay
aY:
	fo = m.G1
	if fo == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fA = m.G1
	if fA == 1 {
		l = aw
		n = e
		o = c
		p = z
		q = G
		r = ax
		s = d
		t = j
		u = k
		v = 0
		goto a
	}
	aA = cQ
	goto O
aR:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 8
	fa = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(cI)))
	fc = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	Y = fb
	cJ = fc
	goto aS
a0:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cN
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ay
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = bi
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 8
	cQ = 0
	goto o
aT:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cK = fj
	goto aU
aV:
	if 170 < uint32(Y) {
		goto a1
	}
	cL = Y
a2:
	ay = cL
	bi = 0
	goto aW
a1:
	cL = int32(uint32(Y) >> 4)
	goto a2
aX:
	cN = 0
	m.StepsLeft = b - 1
	fm = Fn5573(m, ay, cN)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		goto a0
	}
	az = fm
	goto aY
aZ:
	if az == 0 {
		bj = bi
		goto p
	}
	cO = az + 12
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if fp&32 == 0 {
		bj = cO
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cO)))
	bj = fq
p:
	cQ = bj
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	goto Q
R:
	aB = 0
	fD = m.G1
	if fD == 2 {
		goto a3
	}
	aC = 16793306
	aa = d
	cR = aB
	cS = aB
	cT = aB
a4:
	fN = m.G1
	if fN == 2 {
		goto a5
	}
	bk = aB
a6:
	fU = m.G1
	if fU == 0 {
		goto a7
	}
	A = cR
	bl = cS
a8:
	fY = m.G1
	if fY == 0 {
		goto a9
	}
	aD = bl
	bm = cT
ba:
	f1 = m.G1
	cV = 0
	if base.B2i32(f1 == cV)|base.B2i32(bk == cV) != 0 {
		goto bb
	}
	bn = aa
bc:
	f4 = m.G1
	if f4 == 0 {
		goto bd
	}
	bo = aC
	bp = bn
	bq = aD
be:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(bk == 1) != 0 {
		goto bf
	}
q:
	ga = m.G1
	if ga == 0 {
		goto bg
	}
r:
	c1 = 1
	gk = m.G1
	if gk == c1 {
		l = aA
		n = e
		o = c
		p = z
		q = G
		r = ax
		s = d
		t = j
		u = k
		v = c1
		goto a
	}
	goto S
a3:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 20
	fH = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(Z)))
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aC = fI
	aa = fM
	cR = fJ
	cS = fK
	cT = fL
	goto a4
s:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = c0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = cX
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bm
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 20
	goto r
a5:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bk = fT
	goto a6
a7:
	fV = m.G0
	cU = fV - 16
	m.G0 = cU
	m.StepsLeft = b - 1
	fW = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	A = cU
	bl = base.B2i32(fX == 2)
	goto a8
a9:
	if bl != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	m.StepsLeft = b - 1
	fZ = Fn6351(m, A+8)
	a = m.M
	b = m.StepsLeft
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aD = fZ
	bm = f0
	goto ba
bb:
	cW = 0
	m.StepsLeft = b - 1
	f2 = Fn2318(m, cW, aD, bm, aC, aa)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		cX = aC
		cY = aa
		cZ = aD
		c0 = cW
		goto s
	}
	bn = f2
	goto bc
bd:
	f5 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bn
	f6 = *(*int32)(unsafe.Add(a, _consts[46]))
	bo = f5
	bp = f6
	bq = A + 12
	goto be
bf:
	br = 1
	m.StepsLeft = b - 1
	f8 = Fn6250(m, bo, bp, br, bq)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == br {
		cX = bo
		cY = bp
		cZ = bq
		c0 = br
		goto s
	}
	goto q
bg:
	m.G0 = A + 16
	goto r
T:
	gm = *(*int32)(unsafe.Add(a, _consts[7]))
	c2 = gm + 8
	gn = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = c2
	c4 = gn
	goto U
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if gq&128 != 0 {
		goto bh
	}
	Q = c5
bi:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if gs&2 == 0 {
		goto bj
	}
	c9 = Q
bk:
	H = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c9-8)))
	if ad == H {
		x = H
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch int32(uint32(gx)>>12)&15 - 1 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
		x = H
	case 5:
		goto bn
	}
b:
	R = x
h:
	if R == 0 {
		en = ac
		eo = e
		ep = c
		eq = R
		er = G
		es = Q
		et = f
		eu = d
		ev = j
		ew = k
		goto aL
	}
	dc = R + 16
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	dd = gD&240 | 10
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(dd)
	cp = dd
	cq = e
	cr = c
	cs = G
	ct = Q
	cu = f
	be = d
	cv = j
	cw = k
	bf = 2
	goto n
bh:
	bs = P + 44
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if gr&128 != 0 {
		bs = bs + 28
		goto bo
	}
	Q = c6
	goto bi
bj:
	bt = Q
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bt-8)))
	if aF == 0 {
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aF)))
	switch int32(uint32(gt)>>12)&15 - 1 {
	case 0:
		x = aF
		goto b
	default:
	case 5:
		goto bq
	}
i:
	gv = *(*int32)(unsafe.Add(a, uint32(bt-4)))
	bu = gv & -4
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if gw&2 == 0 {
		bt = bu
		goto bp
	}
	c9 = bu
	goto bk
bq:
	c7 = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gu&15 != 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+12)))
	if c8 != 0 {
		x = c8
		goto b
	}
	goto i
bm:
	aG = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if aG == 0 {
		x = H
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aG)))
	switch int32(uint32(gA)>>12)&15 - 1 {
	case 0:
		goto br
	default:
		x = H
		goto b
	case 5:
		goto bs
	}
bl:
	R = ad
	goto h
bn:
	da = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if gy&15 != 0 {
		x = H
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(da+12)))
	R = gz
	goto h
br:
	x = aG
	goto b
bs:
	db = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if gB&15 != 0 {
		x = H
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(db+12)))
	R = gC
	goto h
X:
	de = 2
	m.StepsLeft = b - 1
	Fn6276(m, c, h, e, de)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		l = h
		n = e
		o = c
		p = aH
		q = G
		r = aI
		s = d
		t = j
		u = k
		v = de
		goto a
	}
	goto Y
Z:
	aJ = G
	goto aa
ab:
	if aJ != 0 {
		a8 = aH
		a9 = aJ
		ba = aI
		bb = j
		bc = k
		goto m
	}
	df = 0
	goto ac
ae:
	gJ = *(*int32)(unsafe.Add(a, uint32(B<<2+e)))
	aK = gJ
	goto af
ag:
	by = 0
	gL = m.G1
	if gL == 2 {
		goto bt
	}
	i = aK
	dh = by
	di = by
bu:
	gT = m.G1
	if gT == 2 {
		goto bv
	}
	ae = by
bw:
	g0 = m.G1
	if g0 == 0 {
		goto bx
	}
	bA = dh
	af = di
by:
	g2 = m.G1
	if g2|bA == 0 {
		goto bz
	}
	aL = bA
bA:
	g4 = m.G1
	dn = 0
	if base.B2i32(g4 == dn)|base.B2i32(ae == dn) != 0 {
		goto bB
	}
	bB = i
bC:
	g7 = m.G1
	if g7 == 0 {
		bD = bB
		ds = aL
		goto bD
	}
	S = bB
	do = aL
bE:
	g8 = m.G1
	if g8 == 0 {
		goto bF
	}
	I = S
	ag = do
j:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(ae == 1) != 0 {
		goto bG
	}
	aM = ag
bH:
	hd = m.G1
	if base.B2i32(hd == 0)&base.B2i32(aM == 2) != 0 {
		bE = I
		dt = aM
		goto bI
	}
	bC = I
	aN = aM
bJ:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(ae == 2) != 0 {
		goto bK
	}
	dr = bC
bL:
	bD = dr
	ds = aN
bD:
	hh = m.G1
	if hh == 0 {
		goto bM
	}
	bE = bD
	dt = ds
bI:
	hi = m.G1
	if hi == 0 {
		goto bN
	}
	bF = bE
bO:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(ae == 3) != 0 {
		goto bP
	}
bQ:
	hm = m.G1
	if hm == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hw = m.G1
	if hw == 1 {
		l = h
		n = e
		o = c
		p = bv
		q = aK
		r = bw
		s = d
		t = bx
		u = B
		v = 3
		goto a
	}
	g = du
	goto ah
bt:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	gR = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	i = gQ
	dh = gS
	di = gR
	goto bu
d:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = aQ
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aO
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = af
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 12
	du = 0
	goto t
bv:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	ae = gZ
	goto bw
bx:
	g1 = m.G0
	dj = g1 - 16
	m.G0 = dj
	bA = base.B2i32(i&255 == 14)
	af = dj
	goto by
bz:
	g3 = base.B2i32(i == 0)
	if i == 0 {
		I = i
		ag = g3
		goto j
	}
	dk = i & 3
	if dk != 0 {
		I = i
		ag = dk
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(i)))
	dm = base.B2i32(dl&31 != 20)
	if dl&31 != 20 {
		S = i
		do = dm
		goto bE
	}
	aL = dm
	goto bA
bB:
	m.StepsLeft = b - 1
	g5 = Fn5575(m, i)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		aO = i
		aP = aL
		aQ = 0
		goto d
	}
	bB = g5
	goto bC
bF:
	dp = *(*int32)(unsafe.Add(a, uint32(S)))
	g9 = base.B2i32(dp&31 != 5)
	if dp&31 != 5 {
		I = S
		ag = g9
		goto j
	}
	bC = S
	aN = S
	goto bJ
bG:
	m.StepsLeft = b - 1
	hb = Fn4073(m, I, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	dq = 1
	hc = m.G1
	if hc == dq {
		aO = I
		aP = ag
		aQ = dq
		goto d
	}
	aM = hb
	goto bH
bK:
	m.StepsLeft = b - 1
	hf = Fn5584(m, aN)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		aO = bC
		aP = aN
		aQ = 2
		goto d
	}
	dr = hf
	goto bL
bM:
	m.G0 = af + 16
	du = bD
	goto t
bN:
	*(*int32)(unsafe.Add(a, uint32(af))) = bE
	hj = *(*int32)(unsafe.Add(a, _consts[53]))
	bF = hj
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn2311(m, bF, 16838773, af)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		aO = bF
		aP = dt
		aQ = 3
		goto d
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dv = aK
	goto aj
al:
	bH = dw
	goto am
an:
	bI = bH
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	bJ = 0
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if dz <= bJ {
		bO = bJ
		goto u
	}
	if 170 < uint32(g) {
		goto bT
	}
	aR = g
bU:
	bK = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	dA = 1
	dB = dz - dA
	bL = aR & dB
	dC = *(*int32)(unsafe.Add(a, uint32(bK+bL<<3)))
	if aR != int32(uint32(dC)>>(uint(dA)%32)) {
		goto bV
	}
	dH = bL
bW:
	hA = *(*int32)(unsafe.Add(a, uint32(bK+dH<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = hA
	bO = 1
u:
	if bO != 0 {
		goto bX
	}
bY:
	dJ = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	if dJ != 0 {
		bI = dJ
		goto bS
	}
	aS = *(*int32)(unsafe.Add(a, _consts[49]))
	hB = base.B2i32(aS == 0)
	if aS == 0 {
		aU = aS
		aV = J
		aW = hB
		goto k
	}
	bP = aS
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 12
	dL = *(*int32)(unsafe.Add(a, uint32(bP+dK)))
	bQ = 0
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dM <= bQ {
		bV = bQ
		goto v
	}
	if 170 < uint32(g) {
		goto b0
	}
	aT = g
b1:
	bR = *(*int32)(unsafe.Add(a, uint32(dL+12)))
	dN = 1
	dO = dM - dN
	bS = aT & dO
	dP = *(*int32)(unsafe.Add(a, uint32(bR+bS<<3)))
	if aT != int32(uint32(dP)>>(uint(dN)%32)) {
		goto b2
	}
	dU = bS
b3:
	hC = *(*int32)(unsafe.Add(a, uint32(bR+dU<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(d+dK))) = hC
	bV = 1
v:
	dV = 0
	dW = base.B2i32(bV == dV)
	if dW == dV {
		goto b4
	}
	dX = dW
b5:
	bX = *(*int32)(unsafe.Add(a, uint32(bP+8)))
	if bX != 0 {
		bP = bX
		goto bZ
	}
	aU = bX
	aV = J
	aW = dX
k:
	bZ = aU
	b0 = aV
	b1 = aW
	goto ao
w:
	bY = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if bY == 0 {
		aU = bY
		aV = J
		aW = T
		goto k
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	U = hD & 15
	if U == 5 {
		ca = U
		cb = J
		cc = T
		goto as
	}
	dY = base.B2i32(U != 7)
	if U != 7 {
		ce = U
		a4 = dY
		C = T
		goto av
	}
	aU = U
	aV = dY
	aW = T
	goto k
bT:
	aR = int32(uint32(g) >> 4)
	goto bU
bV:
	dD = bL
	bM = 1
	dE = dC
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dE&1 == 0 {
		bO = bJ
		goto u
	}
	dF = 1
	bN = (dD + bM) & dB
	dG = *(*int32)(unsafe.Add(a, uint32(bK+bN<<3)))
	if aR != int32(uint32(dG)>>(uint(dF)%32)) {
		dD = bN
		bM = bM + dF
		dE = dG
		goto b6
	}
	dH = bN
	goto bW
bX:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI != 0 {
		T = dI
		goto w
	}
	goto bY
b0:
	aT = int32(uint32(g) >> 4)
	goto b1
b2:
	dQ = bS
	bT = 1
	dR = dP
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dR&1 == 0 {
		bV = bQ
		goto v
	}
	dS = 1
	bU = (dQ + bT) & dO
	dT = *(*int32)(unsafe.Add(a, uint32(bR+bU<<3)))
	if aT != int32(uint32(dT)>>(uint(dS)%32)) {
		dQ = bU
		bT = bT + dS
		dR = dT
		goto b7
	}
	dU = bU
	goto b3
b4:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bW != 0 {
		T = bW
		goto w
	}
	dX = bW
	goto b5
ap:
	b2 = 0
	hF = m.G1
	if hF == 2 {
		goto b8
	}
	V = c
	ah = g
	b3 = b2
	dZ = b2
b9:
	hO = m.G1
	if hO == 2 {
		goto ca
	}
	aY = b2
cb:
	hV = m.G1
	if hV == 0 {
		goto cc
	}
	a1 = b3
	b5 = dZ
cd:
	hZ = m.G1
	d2 = 0
	if base.B2i32(hZ == d2)|base.B2i32(aY == d2) != 0 {
		goto ce
	}
	a2 = a1
cf:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aY == 1) != 0 {
		goto cg
	}
	b6 = ah
ch:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(aY == 2) != 0 {
		goto ci
	}
cj:
	h7 = m.G1
	if h7 == 0 {
		goto ck
	}
cl:
	ii = m.G1
	if ii == 1 {
		l = h
		n = e
		o = c
		p = bZ
		q = b0
		r = g
		s = d
		t = b1
		u = B
		v = 4
		goto a
	}
	goto aq
b8:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 16
	hJ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(aX)))
	hL = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	V = hK
	ah = hN
	b3 = hL
	dZ = hM
	goto b9
l:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = b9
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = V
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = b5
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 16
	goto cl
ca:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	aY = hU
	goto cb
cc:
	b4 = 0
	if V == b4 {
		aZ = b4
		goto x
	}
	if V&3 != 0 {
		aZ = b4
		goto x
	}
	hW = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = base.B2i32(hW&31 == 3)
x:
	a0 = b3 << 2 & 12
	if aZ != 0 {
		goto cm
	}
	d0 = a0 + 17838340
cn:
	hX = *(*int32)(unsafe.Add(a, uint32(d0)))
	if aZ != 0 {
		goto co
	}
	d1 = a0 + 17838308
cp:
	hY = *(*int32)(unsafe.Add(a, uint32(d1)))
	a1 = hY
	b5 = hX
	goto cd
cm:
	d0 = a0 + 17838356
	goto cn
co:
	d1 = a0 + 17838324
	goto cp
ce:
	m.StepsLeft = b - 1
	h0 = Fn5225(m, b5, a1)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		b7 = ah
		b8 = a1
		b9 = 0
		goto l
	}
	a2 = h0
	goto cf
cg:
	m.StepsLeft = b - 1
	h3 = Fn5587(m, ah)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	h4 = m.G1
	if h4 == d3 {
		b7 = ah
		b8 = a2
		b9 = d3
		goto l
	}
	b6 = h3
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn2433(m, a2, V, b6)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		b7 = b6
		b8 = a2
		b9 = 2
		goto l
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cd = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	if cd != 0 {
		dw = ca
		J = cd
		dx = cc
		goto ak
	}
	d4 = cd
	goto au
aw:
	cf = 0
	im = m.G1
	if im == 2 {
		goto cq
	}
	K = c
	ch = cf
	ci = cf
cr:
	iu = m.G1
	if iu == 2 {
		goto cs
	}
	cj = cf
ct:
	iB = m.G1
	d5 = 0
	if base.B2i32(iB == d5)|base.B2i32(cj == d5) != 0 {
		goto cu
	}
	W = ch
cv:
	iE = m.G1
	if iE != 0 {
		goto cw
	}
	ai = base.B2i32(K == 0)
cx:
	iF = m.G1
	if iF == 0 {
		goto cy
	}
	d6 = K
	d7 = ai
cz:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(cj == 1) != 0 {
		goto cA
	}
c:
	iL = m.G1
	if iL == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iV = m.G1
	if iV == 1 {
		l = h
		n = e
		o = c
		p = ce
		q = a4
		r = g
		s = d
		t = C
		u = B
		v = 5
		goto a
	}
	L = ed
	goto ax
cq:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(cg)))
	is = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	it = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	K = ir
	ch = it
	ci = is
	goto cr
z:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = ec
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = d9
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = eb
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 12
	ed = 0
	goto y
cs:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	cj = iA
	goto ct
cu:
	m.StepsLeft = b - 1
	iC = Fn1717(m, K)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		d9 = K
		ea = ch
		eb = ci
		ec = 0
		goto z
	}
	W = iC
	goto cv
cw:
	ai = ci
	goto cx
cy:
	if ai != 0 {
		goto c
	}
	if K&3 != 0 {
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(K)))
	if iG&31 != 2 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aj == 0 {
		al = ai
		goto e
	}
	if aj&3 != 0 {
		al = ai
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak&31 == 27 {
		al = ak
		goto e
	}
	if ak&8192 == 0 {
		al = ak
		goto e
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aj - -64)))
	if W == iH {
		goto c
	}
	al = ak
e:
	d6 = aj
	d7 = al
	goto cz
cA:
	m.StepsLeft = b - 1
	iJ = Fn1677(m, W)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	iK = m.G1
	if iK == d8 {
		d9 = d6
		ea = W
		eb = d7
		ec = d8
		goto z
	}
	goto c
cB:
	ed = W
	goto y
ay:
	ee = 1
	m.StepsLeft = b - 1
	iX = Fn6232(m, L, g, C, ee, L)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == ee {
		l = h
		n = e
		o = c
		p = L
		q = a4
		r = g
		s = d
		t = C
		u = B
		v = 6
		goto a
	}
	goto az
aA:
	a5 = B + 1
	ef = base.B2i32(a5 != h)
	if a5 != h {
		bv = L
		dg = ef
		bw = g
		bx = C
		B = a5
		goto ad
	}
	a6 = ef
	a7 = a5
	goto aB
aC:
	if h != 1 {
		a8 = L
		a9 = a6
		ba = g
		bb = C
		bc = a7
		goto m
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)))
	cp = h
	cq = e
	cr = c
	cs = a6
	ct = g
	cu = f
	be = d
	cv = C
	cw = a7
	bf = i1
	goto n
aD:
	eg = 0
	i3 = m.G1
	if i3 == 2 {
		goto cC
	}
	bd = h
	cm = e
	eh = eg
cD:
	jb = m.G1
	if jb == 2 {
		goto cE
	}
	ei = eg
cF:
	ji = m.G1
	if ji == 0 {
		goto cG
	}
	cn = eh
cH:
	jk = m.G1
	ej = 0
	if base.B2i32(jk == ej)|base.B2i32(ei == ej) != 0 {
		goto cI
	}
	ek = bd
cJ:
	jn = m.G1
	if jn == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jx = m.G1
	if jx == 1 {
		l = h
		n = e
		o = c
		p = a8
		q = a9
		r = ba
		s = d
		t = bb
		u = bc
		v = 7
		goto a
	}
	em = el
	goto aE
cC:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 12
	i7 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	i9 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	bd = i8
	cm = i9
	eh = ja
	goto cD
cL:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(co))) = bd
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = cn
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	el = 0
	goto A
cE:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ei = jh
	goto cF
cG:
	jj = *(*int32)(unsafe.Add(a, _consts[26]))
	cn = jj
	goto cH
cI:
	m.StepsLeft = b - 1
	jl = Fn1389(m, cn, bd, cm)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cL
	}
	ek = jl
	goto cJ
cK:
	el = ek
	goto A
aF:
	m.G0 = be + 16
	m.StepsLeft = b
	return bf
aG:
	jA = *(*int32)(unsafe.Add(a, _consts[53]))
	bh = jA
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2311(m, bh, 16801080, 0)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		l = bh
		n = am
		o = an
		p = ao
		q = ap
		r = aq
		s = as
		t = at
		u = au
		v = 8
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn2330(m, 16855504, 0)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		l = en
		n = eo
		o = ep
		p = eq
		q = er
		r = es
		s = eu
		t = ev
		u = ew
		v = 9
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bE, bF, bG, bH, bI, w, bJ, bK, bL, bM, bN, bO, bP, h, i int32
	var a1, av, a2, a3, t, bQ, bR, bS, bT, bU, bV, bW, j, bX, bY, a4 int32
	var bZ, a5, S, x, aw, b0, T, b1, a6, E, F, b2, a7, ax, ay, b3 int32
	var b4, g, U, B, c, b5, b6, b7, az, V, b8, a8, b9, ca, C, cb int32
	var cc, W, cd, ce, cf, cg, ch, ci, cj, ck, X, cl, cm, cn, co, cp int32
	var cq, cr, cs, a9, aA, ct, cu, cv, cw, cx, Y, cy, cz, cA, cB, y int32
	var e, u, ba, cC, cD, cE, cF, cG, cH, cI, G, cJ, bb, bc, H, cK int32
	var aB, I, cL, bd, be, cM, cN, J, cO, cP, K, L, cQ, bf, cR, bg int32
	var cS, Z, cT, aa, cU, bh, cV, cW, aC, cX, bi, bj, aD, bk, cY, bl int32
	var bm, bn, bo, cZ, c0, aE, c1, c2, c3, ab, ac, ad, ae, af, c4, c5 int32
	var c6, c7, c8, c9, ag, da, db, dc, aF, dd, bp, de, df, dg, dh, di int32
	var dj, bq, dk, dl, dm, dn, do, br, bs, dp, d, dq, bt, aG, N, f int32
	var v, dr, ds, dt, du, bu, bv, bw, O, ah, dv, aH, aI, dw, dx, aJ int32
	var dy, aK, P, D, dz, dA, dB, dC, bx, aL, ai, Q, dD, aM, aN, dE int32
	var dF, aO, dG, by, dH, dI, aP, aj, R, dJ, aQ, aR, dK, dL, aS, dM int32
	var bz, dN, dO, ak, al, aT, dP, dQ, bA, bB, dR, aU, dS, bC, dT, am int32
	var bD, aV, aW, aX, aY, aZ, dU, dV, an, dW, dX, dY, ao, ap, aq, ar int32
	var as, at, au, dZ, d0, a0, d1, d2, d3, k, l, n, o, p, q, r int32
	var s, d4, d5, d6, d7, d8, d9, z, ea, eb, ec int32
	A = 0
	bE = m.G1
	if bE == 2 {
		goto m
	}
	h = l0
	i = l1
	a1 = A
	av = A
	a2 = A
	a3 = A
	t = A
n:
	bQ = m.G1
	if bQ == 2 {
		goto o
	}
	j = A
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	S = a1
	x = a2
	aw = a3
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	g = S
	U = av
	B = x
	c = aw
t:
	b5 = m.G1
	if b5|B == 0 {
		goto u
	}
	V = i
v:
	b8 = m.G1
	a8 = 0
	if base.B2i32(b8 == a8)|base.B2i32(j == a8) != 0 {
		goto w
	}
	C = U
x:
	cb = m.G1
	if cb == 0 {
		goto y
	}
	W = h
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	d = V
B:
	dq = m.G1
	if dq == 0 {
		goto C
	}
	N = W
	f = B
	v = t
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
F:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
c:
	du = m.G1
	if du == 0 {
		goto H
	}
	O = N
	ah = C
I:
	dv = m.G1
	if dv == 0 {
		goto J
	}
	aI = ah
K:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
M:
	aJ = aI
h:
	dy = m.G1
	if dy == 0 {
		goto N
	}
	P = O
	D = aJ
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
Q:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
d:
	dC = m.G1
	if dC == 0 {
		goto S
	}
	ai = P
	Q = g
T:
	dD = m.G1
	if dD == 0 {
		goto U
	}
	aN = ai
V:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	aO = aN
i:
	dG = m.G1
	if dG == 0 {
		goto Y
	}
	aj = aO
	R = Q
Z:
	dJ = m.G1
	if dJ == 0 {
		goto aa
	}
	aR = aj
ab:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	aS = aR
j:
	dM = m.G1
	if dM == 0 {
		goto ae
	}
	bD = aS
	aV = d
	aW = R
	aX = D
	aY = f
	aZ = v
af:
	dU = m.G1
	if dU == 0 {
		goto ag
	}
	an = bD
ah:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 7) != 0 {
		goto ai
	}
aj:
	dY = m.G1
	if dY == 0 {
		goto ak
	}
	ao = an
	ap = aV
	aq = aW
	ar = aX
	as = aY
	at = c
	au = aZ
e:
	dZ = m.G1
	if dZ == 0 {
		goto al
	}
	a0 = ao
am:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(j == 8) != 0 {
		goto an
	}
ao:
	d3 = m.G1
	if d3 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 28
	bI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = bJ
	i = bP
	a1 = bK
	av = bM
	a2 = bL
	a3 = bN
	t = bO
	goto n
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = s
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = r
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 28
	m.StepsLeft = b
	return 0
o:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	j = bW
	goto p
q:
	bY = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a4 = bY << 2
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = a4 + bZ
	S = base.B2i32(uint32(a5) <= uint32(i))
	x = a5
	aw = a4
	goto r
s:
	if S != 0 {
		ao = h
		ap = i
		aq = S
		ar = av
		as = x
		at = aw
		au = t
		goto e
	}
	T = i
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if b1 != 0 {
		E = T
		goto ar
	}
	a6 = T + 28
	if uint32(a6) < uint32(x) {
		T = a6
		goto aq
	}
	E = 0
ar:
	F = i
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	ax = base.B2i32(a7&128 == 0)
	if a7&128 == 0 {
		goto at
	}
	ay = F + 28
	if uint32(ay) < uint32(x) {
		F = ay
		goto as
	}
	ao = h
	ap = i
	aq = E
	ar = ax
	as = x
	at = ay
	au = t
	goto e
at:
	if E == 0 {
		ao = h
		ap = i
		aq = E
		ar = ax
		as = x
		at = F
		au = t
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	g = E
	U = ax
	B = base.B2i32(b4&128 == 0)
	c = F
	goto t
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(i+44)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	az = b7 & 128
	if az != 0 {
		bD = h
		aV = az
		aW = g
		aX = U
		aY = B
		aZ = t
		goto af
	}
	V = az
	goto v
w:
	m.StepsLeft = b - 1
	b9 = Fn6317(m, h, g)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = h
		l = V
		n = g
		o = U
		p = B
		q = c
		r = t
		s = 0
		goto a
	}
	C = b9
	goto x
y:
	cc = *(*int32)(unsafe.Add(a, _consts[64]))
	W = cc
	goto z
A:
	ce = m.G1
	if ce == 2 {
		goto au
	}
	X = W
av:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto aw
	}
	a9 = 0
ax:
	if base.B2i32(cl == 0)|base.B2i32(a9 == 0) != 0 {
		goto ay
	}
	bp = X
az:
	de = m.G1
	if de == 0 {
		br = bp
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bs = 1
	dp = m.G1
	if dp == bs {
		k = W
		l = V
		n = g
		o = C
		p = B
		q = c
		r = t
		s = bs
		goto a
	}
	d = br
	goto B
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	X = ck
	goto av
aA:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bq
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = X
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + bq
	br = 0
	goto k
aw:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a9 = cs
	goto ax
ay:
	aA = 0
	ct = m.G1
	if ct == 2 {
		goto aB
	}
	y = X
	e = 24
	u = 17928868
	ba = aA
aC:
	cC = m.G1
	if cC == 2 {
		goto aD
	}
	G = aA
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	bc = aA
	H = ba
aG:
	cK = m.G1
	if cK == 0 {
		goto aH
	}
	I = H
aI:
	cL = m.G1
	bd = 0
	if base.B2i32(cL == bd)|base.B2i32(G == bd) != 0 {
		goto aJ
	}
	J = u
aK:
	cO = m.G1
	if cO == 0 {
		goto aL
	}
	K = J
	L = I
l:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(G == 1) != 0 {
		goto aM
	}
	Z = K
aN:
	cT = m.G1
	if cT != 0 {
		goto aO
	}
	aa = Z + 16
aP:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(G == 2) != 0 {
		goto aQ
	}
	aC = e
aR:
	cX = m.G1
	if cX == 0 {
		goto aS
	}
aT:
	bi = aa
	bj = aC
	aD = Z
	bk = L
aU:
	cY = m.G1
	if cY == 0 {
		goto aV
	}
	bl = bi
	bm = bj
	bn = aD
	bo = bk
aW:
	cZ = m.G1
	if cZ == 0 {
		goto aX
	}
	aE = bl
aY:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(G == 3) != 0 {
		goto aZ
	}
a0:
	c3 = m.G1
	if c3 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dd = m.G1
	if dd == 1 {
		goto aA
	}
	bp = aF
	goto az
aB:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(Y)))
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = cy
	e = cz
	u = cA
	ba = cB
	goto aC
b:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = af
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ab
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	aF = 0
	goto f
aD:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	G = cI
	goto aE
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(u+32)))
	bc = base.B2i32(bb&2 == 0)
	H = bb
	goto aG
aH:
	if bc != 0 {
		K = u
		L = H
		goto l
	}
	if H&1 == 0 {
		bl = y
		bm = e
		bn = u
		bo = H
		goto aW
	}
	aB = e + 16
	if 320 < uint32(aB) {
		K = u
		L = aB
		goto l
	}
	I = aB
	goto aI
aJ:
	be = 0
	m.StepsLeft = b - 1
	cM = Fn2668(m, y, 2, be, u, I)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ab = y
		ac = e
		ad = u
		ae = I
		af = be
		goto b
	}
	J = cM
	goto aK
aL:
	cP = base.B2i32(e == 0)
	if e == 0 {
		bi = cP
		bj = e
		aD = J
		bk = I
		goto aU
	}
	base.MemoryFill(m, J+16, int32(0), e)
	aF = J
	goto f
aM:
	bf = 0
	m.StepsLeft = b - 1
	cR = Fn2668(m, y, bf, bf, K, 20)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cS = m.G1
	if cS == bg {
		ab = y
		ac = e
		ad = K
		ae = L
		af = bg
		goto b
	}
	Z = cR
	goto aN
aO:
	aa = y
	goto aP
aQ:
	bh = 1
	m.StepsLeft = b - 1
	cV = Fn2663(m, bh, e)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == bh {
		ab = aa
		ac = e
		ad = Z
		ae = L
		af = 2
		goto b
	}
	aC = cV
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC
	goto aT
aV:
	aF = aD
	goto f
aX:
	c0 = *(*int32)(unsafe.Add(a, _consts[53]))
	aE = c0
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2311(m, aE, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ab = aE
		ac = bm
		ad = bn
		ae = bo
		af = 3
		goto b
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(C+4)))
	*(*int32)(unsafe.Add(a, uint32(bt+8))) = aG
	N = aG
	f = bt
	v = base.B2i32(aG == 0)
	goto D
E:
	if v != 0 {
		goto c
	}
	if N&3 != 0 {
		goto c
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn2721(m, d, N)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		k = N
		l = d
		n = g
		o = C
		p = f
		q = c
		r = v
		s = 2
		goto a
	}
	goto c
H:
	bu = 4
	bv = *(*int32)(unsafe.Add(a, uint32(C+8)))
	*(*int32)(unsafe.Add(a, uint32(f+bu))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bv+bu)))
	O = bw
	ah = base.B2i32(bw == 0)
	goto I
J:
	if ah != 0 {
		aJ = ah
		goto h
	}
	aH = O & 3
	if aH != 0 {
		aJ = aH
		goto h
	}
	aI = aH
	goto K
L:
	m.StepsLeft = b - 1
	Fn2721(m, d, O)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		k = O
		l = d
		n = g
		o = aI
		p = f
		q = c
		r = v
		s = 3
		goto a
	}
	goto M
N:
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	P = aK
	D = base.B2i32(aK == 0)
	goto O
P:
	if D != 0 {
		goto d
	}
	if P&3 != 0 {
		goto d
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2721(m, d, P)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		k = P
		l = d
		n = g
		o = D
		p = f
		q = c
		r = v
		s = 4
		goto a
	}
	goto d
S:
	bx = 8
	aL = *(*int32)(unsafe.Add(a, uint32(g+bx)))
	*(*int32)(unsafe.Add(a, uint32(f+bx))) = aL
	ai = base.B2i32(aL == 0)
	Q = aL
	goto T
U:
	if ai != 0 {
		aO = ai
		goto i
	}
	aM = Q & 3
	if aM != 0 {
		aO = aM
		goto i
	}
	aN = aM
	goto V
W:
	m.StepsLeft = b - 1
	Fn2721(m, d, Q)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		k = aN
		l = d
		n = Q
		o = D
		p = f
		q = c
		r = v
		s = 5
		goto a
	}
	goto X
Y:
	by = 8
	dH = *(*int32)(unsafe.Add(a, uint32(c+by)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+by)))
	aP = *(*int32)(unsafe.Add(a, uint32(dI+52)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aP
	aj = base.B2i32(aP == 0)
	R = aP
	goto Z
aa:
	if aj != 0 {
		aS = aj
		goto j
	}
	aQ = R & 3
	if aQ != 0 {
		aS = aQ
		goto j
	}
	aR = aQ
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2721(m, d, R)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		k = aR
		l = d
		n = R
		o = D
		p = f
		q = c
		r = v
		s = 6
		goto a
	}
	goto ad
ae:
	bz = 0
	dN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if dO&128 != 0 {
		am = bz
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ak == 0 {
		am = bz
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT == 0 {
		goto a2
	}
	bA = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if aT != bA {
		goto a3
	}
	bB = 0
a4:
	m.StepsLeft = b - 1
	dR = Fn3674(m, ak, bB)
	a = m.M
	b = m.StepsLeft
	aU = dR
a5:
	if aU != 0 {
		am = aU
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	bC = dS
a6:
	dT = *(*int32)(unsafe.Add(a, uint32(bC - -64)))
	am = dT
g:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = am
	m.StepsLeft = b
	return d
a2:
	dP = *(*int32)(unsafe.Add(a, uint32(al)))
	if dP == 0 {
		bC = al
		goto a6
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(al - -64)))
	aU = dQ
	goto a5
a3:
	bB = (aT-bA)>>2 - 1
	goto a4
ag:
	dV = *(*int32)(unsafe.Add(a, _consts[47]))
	an = dV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2311(m, an, 16814308, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		k = an
		l = aV
		n = aW
		o = aX
		p = aY
		q = c
		r = aZ
		s = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	d0 = *(*int32)(unsafe.Add(a, _consts[47]))
	a0 = d0
	goto am
an:
	m.StepsLeft = b - 1
	Fn2311(m, a0, 16911637, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = a0
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn6421(m, d, c, z, T)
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
	cq = Fn4073(m, X, 7, 16780132, 3249)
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
	Fn6445(m, E, x, s, F, F)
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
	cZ = Fn6454(m, af, ai, ag, ah, f, aj)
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
	di = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = di
	goto ay
az:
	bz = 1
	m.StepsLeft = b - 1
	Fn6145(m, aR, bz)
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
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	E = Fn7300(m, N)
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
	Fn7301(m, aH)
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
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 16844744
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(K))) = 16931728
	aj = K
	goto ad
ae:
	m.StepsLeft = d - 1
	cf = Fn7259(m, 18572104, 16955816, aj)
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
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 16841698
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 16875716
	*(*int32)(unsafe.Add(a, uint32(L))) = 16777884
	am = L
	goto ao
ap:
	m.StepsLeft = d - 1
	cM = Fn7259(m, 18572104, 16955816, am)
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
func Fn7008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ca, cb, cc, cd, ce, j, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, c, h, ah, k, l, q, aZ, H, ai, a0, cp, cq, cr, cs, ct int32
	var cu, cv, o, cw, a1, a2, aj, i, cx, a3, cy, cz, z, cA, I, cB int32
	var cC, cD, J, K, L, cE, ak, cF, cG, cH, cI, cJ, cK, cL, al, cM int32
	var a4, p, a5, cN, cO, cP, cQ, a6, cR, cS, cT, a7, cU, cV, a8, cW int32
	var cX, cY, cZ, c0, a9, ba, c1, bb, am, N, an, c2, c3, c4, ao, D int32
	var c5, O, e, c6, c7, c8, bc, bd, c9, ap, aq, be, P, Q, da, ar int32
	var A, bf, db, as, bg, bh, bi, bj, bk, dc, bl, bm, at, d, dd, de int32
	var df, bn, bo, dg, au, bp, bq, R, S, dh, av, B, br, di, aw, bs int32
	var bt, bu, bv, bw, dj, bx, by, ax, f, dk, dl, dm, ay, bz, bA, dn int32
	var az, aA, g, do, bB, dp, dq, dr, T, ds, bC, dt, du, dv, dw, dx int32
	var U, dy, dz, dA, dB, aB, aC, E, bD, dC, dD, dE, dF, dG, dH, dI int32
	var bE, dJ, dK, aD, aE, dL, bF, dM, dN, bG, dO, dP, dQ, dR, dS, dT int32
	var dU, V, dV, dW, dX, bH, dY, bI, dZ, bJ, aF, aG, aH, d0, d1, W int32
	var X, d2, bK, d3, d4, d5, d6, d7, Y, d8, d9, ea, eb, aI, aJ, F int32
	var bL, ec, ed, ee, ef, eg, eh, ei, bM, ej, ek, aK, aL, el, bN, em int32
	var en, bO, eo, ep, eq, er, es, et, eu, Z, ev, ew, ex, bP, ey, bQ int32
	var ez, bR, bS, aM, aN, aO, eA, eB, aa, ab, eC, bT, eD, eE, eF, eG int32
	var eH, ac, eI, eJ, eK, eL, aP, aQ, G, bU, eM, eN, eO, eP, eQ, eR int32
	var eS, bV, eT, eU, aR, aS, eV, bW, eW, eX, bX, eY, eZ, e0, e1, e2 int32
	var e3, e4, ad, e5, e6, e7, bY, e8, bZ, e9, b0, b1, b2, b3, b4, b5 int32
	var fa, fb, aT, aU, fc, b6, fd, fe, ff, fg, fh, ae, fi, fj, fk, fl int32
	var aV, aW, af, b7, fm, fn, fo, fp, fq, fr, fs, b8, ft, fu, aX, aY int32
	var fv, b9, fw, fx, fy, fz, fA, fB, fC, fD, fE, ag, fF, fG, fH, fI int32
	var fJ, r, s, t, u, v, w, x, y, fK, fL, fM, fN, fO, fP, n int32
	var fQ, fR, fS int32
	var fT int64
	_ = fw
	C = 0
	ca = m.G1
	if ca == 2 {
		goto n
	}
	c = l0
	h = l1
	ah = l2
	k = l3
	l = l4
	q = l5
	aZ = C
	H = C
	ai = C
	a0 = C
o:
	cp = m.G1
	if cp == 2 {
		goto p
	}
	o = C
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	aj = aZ
	i = a0
s:
	cx = m.G1
	a3 = 0
	if base.B2i32(cx == a3)|base.B2i32(o == a3) != 0 {
		goto t
	}
	z = aj
u:
	cA = m.G1
	if cA != 0 {
		goto v
	}
	I = base.B2i32(z == 0)
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	J = z
	K = H
	L = I
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	bb = J
A:
	am = bb
	N = K
	an = L
B:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	O = am
	e = an
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	T = c
H:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	bI = T
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	bJ = bI
	aF = k
	aG = O
	aH = N
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	W = bJ
	X = h
N:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(o == 4) != 0 {
		goto O
	}
	bQ = W
P:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	bR = bQ
	bS = X
	aM = aF
	aN = aG
	aO = aH
R:
	eA = m.G1
	if eA == 0 {
		goto S
	}
	aa = bR
	ab = bS
T:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(o == 5) != 0 {
		goto U
	}
	bZ = aa
V:
	e9 = m.G1
	if e9 == 0 {
		goto W
	}
	b0 = bZ
	b1 = ab
	b2 = aM
	b3 = l
	b4 = aN
	b5 = aO
X:
	fa = m.G1
	if fa == 0 {
		goto Y
	}
	aT = b0
	aU = b1
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(o == 6) != 0 {
		goto aa
	}
ab:
	fJ = m.G1
	if fJ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 40
	ce = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+36))
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cf
	h = co
	ah = cg
	k = ch
	l = ci
	q = cj
	aZ = ck
	H = cl
	ai = cm
	a0 = cn
	goto o
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = y
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = i
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 40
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
	o = cv
	goto q
r:
	a1 = m.G0
	a2 = a1 + -64
	m.G0 = a2
	aj = a1
	i = a2
	goto s
t:
	m.StepsLeft = b - 1
	cy = Fn6909(m, c, h)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = c
		s = h
		t = k
		u = l
		v = aj
		w = H
		x = ai
		y = 0
		goto a
	}
	z = cy
	goto u
v:
	I = ai
	goto w
x:
	if I != 0 {
		am = z
		N = H
		an = I
		goto B
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(z+12)))
	J = cD
	K = cC
	L = c + 264
	goto y
z:
	ak = 0
	cF = m.G1
	if cF == 2 {
		goto ad
	}
	al = ak
ae:
	cM = m.G1
	if cM == 0 {
		goto af
	}
	p = ak
	a5 = ak
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(al == a6) != 0 {
		goto ai
	}
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(al == 1) != 0 {
		goto al
	}
am:
	cV = m.G1
	if cV == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = 1
	c1 = m.G1
	if c1 == ba {
		r = c
		s = h
		t = k
		u = l
		v = J
		w = K
		x = L
		y = ba
		goto a
	}
	bb = a9
	goto A
i:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = a8
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	a9 = 0
	goto h
ad:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	al = cL
	goto ae
af:
	m.StepsLeft = b - 1
	a4 = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	p = a4
	a5 = base.B2i32(a4 == 0)
	goto ag
ah:
	if a5 == 0 {
		goto ao
	}
ap:
	a9 = base.B2i32(p != 0)
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 286
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(p)+21)) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cP
	m.StepsLeft = b - 1
	Fn6835(m, L, p)
	a = m.M
	b = m.StepsLeft
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a8 = 0
		goto i
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cU = m.G1
	if cU == a7 {
		a8 = a7
		goto i
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn6930(m, c, h, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		r = c
		s = h
		t = k
		u = l
		v = am
		w = N
		x = an
		y = 2
		goto a
	}
	goto D
E:
	ao = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(28)))
	m.StepsLeft = b - 1
	D = Fn7300(m, ao)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto d
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(D-4))))
	if c5&3 == 0 {
		goto d
	}
	if ao == 0 {
		goto d
	}
	base.MemoryFill(m, D, int32(0), ao)
d:
	O = base.B2i32(D == 0)
	e = D
	goto F
G:
	if O != 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 28
		dr = *(*int32)(unsafe.Add(a, _consts[67]))
		T = dr
		goto H
	}
	c7 = 140
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c+180)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bc
	c9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c9
	ap = e + 16
	aq = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if uint32(bd) < uint32(aq) {
		goto aq
	}
ar:
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	P = be + 1
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if uint32(P) < uint32(Q) {
		goto as
	}
	if Q != 0 {
		goto at
	}
	ar = 4
au:
	if uint32(ar) < uint32(Q) {
		goto b
	}
	A = ar
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A) < uint32(P) {
		goto aw
	}
	bf = e + 24
	db = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.StepsLeft = b - 1
	as = Fn7303(m, db, A<<2)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = A
	*(*int32)(unsafe.Add(a, uint32(bf))) = as
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	bh = bg
	bi = as
	bj = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj
	*(*int32)(unsafe.Add(a, uint32(bi+bh<<2))) = k
b:
	bk = k + 2
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	bl = 1
	bm = dc | bl
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(bm)
	at = base.I32_wrap_i64(base.I64_extend_i32_u(bl) * base.I64_extend_i32_u(int32(28)))
	m.StepsLeft = b - 1
	d = Fn7300(m, at)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto e
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if dd&3 == 0 {
		goto e
	}
	if at == 0 {
		goto e
	}
	base.MemoryFill(m, d, int32(0), at)
e:
	if d == 0 {
		bJ = c
		aF = d
		aG = bm
		aH = aq
		goto L
	}
	de = 140
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(de)
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = df + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c+180)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bn
	dg = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dg
	au = d + 16
	bp = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if uint32(bo) < uint32(bp) {
		goto ay
	}
az:
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	R = bq + 1
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if uint32(R) < uint32(S) {
		goto aA
	}
	if S != 0 {
		goto aB
	}
	av = 4
aC:
	if uint32(av) < uint32(S) {
		goto c
	}
	B = av
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) < uint32(R) {
		goto aE
	}
	br = d + 24
	di = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	aw = Fn7303(m, di, B<<2)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = B
	*(*int32)(unsafe.Add(a, uint32(br))) = aw
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	bt = bs
	bu = aw
	bv = bs + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(au))) = bv
	*(*int32)(unsafe.Add(a, uint32(bu+bt<<2))) = q
c:
	bw = q + 2
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	bx = 1
	by = dj | bx
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(by)
	ax = base.I32_wrap_i64(base.I64_extend_i32_u(bx) * base.I64_extend_i32_u(int32(36)))
	m.StepsLeft = b - 1
	f = Fn7300(m, ax)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto f
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	if dk&3 == 0 {
		goto f
	}
	if ax == 0 {
		goto f
	}
	base.MemoryFill(m, f, int32(0), ax)
f:
	if f == 0 {
		bR = c
		bS = h
		aM = d
		aN = f
		aO = by
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	dl = 47
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dm
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = 1
	bA = ay + bz
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	dn = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dn
	az = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bA
	aA = base.I32_wrap_i64(base.I64_extend_i32_u(bz) * base.I64_extend_i32_u(int32(52)))
	m.StepsLeft = b - 1
	g = Fn7300(m, aA)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto g
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if do&3 == 0 {
		goto g
	}
	if aA == 0 {
		goto g
	}
	base.MemoryFill(m, g, int32(0), aA)
g:
	if g == 0 {
		b0 = c
		b1 = h
		b2 = g
		b3 = az
		b4 = f
		b5 = ay
		goto X
	}
	bB = ay + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(g))) = 65603
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bB
	dp = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dq
	fT = *(*int64)(unsafe.Add(a, uint32(ah+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = fT
	m.G0 = i - -64
	m.StepsLeft = b
	return g
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	goto ar
as:
	da = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bh = be
	bi = da
	bj = P
	goto ax
at:
	ar = Q << 1
	goto au
aw:
	if 0 <= A {
		A = A << 1
		goto av
	}
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	goto az
aA:
	dh = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bt = bq
	bu = dh
	bv = R
	goto aF
aB:
	av = S << 1
	goto aC
aE:
	if 0 <= B {
		B = B << 1
		goto aD
	}
	goto c
I:
	bC = 0
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	aB = T
	aC = 16944681
	E = i
	bD = bC
aH:
	dC = m.G1
	if dC == 2 {
		goto aI
	}
	bE = bC
aJ:
	dJ = m.G1
	if dJ == 0 {
		goto aK
	}
	aE = bD
aL:
	dL = m.G1
	bF = 0
	if base.B2i32(dL == bF)|base.B2i32(bE == bF) != 0 {
		goto aM
	}
	bG = E
aN:
	dO = m.G1
	if dO == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dY = m.G1
	if dY == 1 {
		r = T
		s = h
		t = k
		u = l
		v = O
		w = N
		x = e
		y = 3
		goto a
	}
	bI = bH
	goto J
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	dz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aB = dy
	aC = dz
	E = dA
	bD = dB
	goto aH
aP:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aB
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aE
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bH = 0
	goto j
aI:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bE = dI
	goto aJ
aK:
	dK = m.G0
	aD = dK - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = E
	aE = aD
	goto aL
aM:
	m.StepsLeft = b - 1
	dM = Fn7123(m, aB, aC, E)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aP
	}
	bG = dM
	goto aN
aO:
	m.G0 = aE + 16
	bH = bG
	goto j
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 28
	d1 = *(*int32)(unsafe.Add(a, _consts[67]))
	W = d1
	X = i + 16
	goto N
O:
	bK = 0
	d3 = m.G1
	if d3 == 2 {
		goto aQ
	}
	aI = W
	aJ = 16944681
	F = X
	bL = bK
aR:
	ec = m.G1
	if ec == 2 {
		goto aS
	}
	bM = bK
aT:
	ej = m.G1
	if ej == 0 {
		goto aU
	}
	aL = bL
aV:
	el = m.G1
	bN = 0
	if base.B2i32(el == bN)|base.B2i32(bM == bN) != 0 {
		goto aW
	}
	bO = F
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		r = W
		s = X
		t = aF
		u = l
		v = aG
		w = aH
		x = e
		y = 4
		goto a
	}
	bQ = bP
	goto P
aQ:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	d9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aI = d8
	aJ = d9
	F = ea
	bL = eb
	goto aR
aZ:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	bP = 0
	goto k
aS:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bM = ei
	goto aT
aU:
	ek = m.G0
	aK = ek - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = F
	aL = aK
	goto aV
aW:
	m.StepsLeft = b - 1
	em = Fn7123(m, aI, aJ, F)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto aZ
	}
	bO = em
	goto aX
aY:
	m.G0 = aL + 16
	bP = bO
	goto k
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 36
	eB = *(*int32)(unsafe.Add(a, _consts[67]))
	aa = eB
	ab = i + 32
	goto T
U:
	bT = 0
	eD = m.G1
	if eD == 2 {
		goto a0
	}
	aP = aa
	aQ = 16944681
	G = ab
	bU = bT
a1:
	eM = m.G1
	if eM == 2 {
		goto a2
	}
	bV = bT
a3:
	eT = m.G1
	if eT == 0 {
		goto a4
	}
	aS = bU
a5:
	eV = m.G1
	bW = 0
	if base.B2i32(eV == bW)|base.B2i32(bV == bW) != 0 {
		goto a6
	}
	bX = G
a7:
	eY = m.G1
	if eY == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e8 = m.G1
	if e8 == 1 {
		r = aa
		s = ab
		t = aM
		u = l
		v = aN
		w = aO
		x = e
		y = 5
		goto a
	}
	bZ = bY
	goto V
a0:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aP = eI
	aQ = eJ
	G = eK
	bU = eL
	goto a1
a9:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aP
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aS
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	bY = 0
	goto l
a2:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bV = eS
	goto a3
a4:
	eU = m.G0
	aR = eU - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = G
	aS = aR
	goto a5
a6:
	m.StepsLeft = b - 1
	eW = Fn7123(m, aP, aQ, G)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto a9
	}
	bX = eW
	goto a7
a8:
	m.G0 = aS + 16
	bY = bX
	goto l
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 52
	fb = *(*int32)(unsafe.Add(a, _consts[67]))
	aT = fb
	aU = i + 48
	goto Z
aa:
	b6 = 0
	fd = m.G1
	if fd == 2 {
		goto ba
	}
	aV = aT
	aW = 16944681
	af = aU
	b7 = b6
bb:
	fm = m.G1
	if fm == 2 {
		goto bc
	}
	b8 = b6
bd:
	ft = m.G1
	if ft == 0 {
		goto be
	}
	aY = b7
bf:
	fv = m.G1
	b9 = 0
	if base.B2i32(fv == b9)|base.B2i32(b8 == b9) != 0 {
		goto bg
	}
bh:
	fy = m.G1
	if fy == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fI = m.G1
	if fI == 1 {
		r = aT
		s = aU
		t = b2
		u = b3
		v = b4
		w = b5
		x = e
		y = 6
		goto a
	}
	goto ab
ba:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 16
	fh = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(ae)))
	fj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aV = fi
	aW = fj
	af = fk
	b7 = fl
	goto bb
bj:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aY
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	goto m
bc:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	b8 = fs
	goto bd
be:
	fu = m.G0
	aX = fu - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = af
	aY = aX
	goto bf
bg:
	m.StepsLeft = b - 1
	fw = Fn7123(m, aV, aW, af)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bj
	}
	goto bh
bi:
	m.G0 = aY + 16
	goto m
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
