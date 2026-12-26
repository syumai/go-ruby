package p39

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p29"
	"math"
	"unsafe"
)

func Fn197(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cO, cP, cQ, cR, cS, u, cT, cU, cV, cW, cX, cY, cZ, e, v int32
	var bu, bv, bw, bx, by, c0, c1, c2, c3, c4, c5, c6, ae, c7, c8, bz int32
	var aP, o, c9, bA, da, db, bB, af, aQ, ag, bC, bD, dc, bE, dd, bF int32
	var ah, P, aR, aS, de, bG, df, dg, dh, di, dj, p, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, H, bH, bI, h, aT, f, s, Q, k, dt, du int32
	var dv, dw, dx, dy, dz, t, dA, dB, aU, ai, c, dC, bJ, dD, dE, dF int32
	var dG, dH, R, dI, dJ, dK, dL, dM, bK, bL, g, q, w, dN, dO, dP int32
	var dQ, dR, dS, dT, x, dU, dV, aj, ak, dW, bM, dX, dY, aV, dZ, S int32
	var d0, d1, al, d2, d3, d4, d5, d6, d7, bN, d8, d9, am, aW, ea, eb int32
	var ec, ed, ee, ef, eg, eh, bO, ei, ej, bP, ek, el, em, en, eo, ep int32
	var eq, bQ, er, es, et, bR, bS, eu, aX, ev, ew, an, ao, ex, ey, ez int32
	var eA, eB, eC, bT, eD, eE, ap, aY, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var bU, eN, eO, bV, eP, eQ, eR, eS, eT, eU, eV, bW, eW, eX, eY, bX int32
	var eZ, aZ, e0, e1, aq, ar, e2, e3, e4, e5, e6, e7, bY, e8, e9, as int32
	var a0, fa, fb, fc, fd, fe, ff, fg, fh, bZ, fi, fj, b0, fk, fl, fm int32
	var fn, fo, fp, fq, b1, fr, fs, ft, b2, fu, at, fv, fw, au, fx, fy int32
	var fz, fA, fB, fC, b3, fD, fE, av, a1, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, b4, fN, fO, b5, fP, fQ, fR, fS, fT, fU, fV, b6, fW, fX, fY int32
	var b7, fZ, a2, f0, b8, aw, ax, f1, a3, a4, f2, f3, f4, a5, f5, b9 int32
	var ca, a6, cb, f6, cc, cd, f7, I, J, K, L, N, f8, f9, ga, gb int32
	var gc, gd, T, ge, gf, gg, ce, gh, a7, gi, cf, cg, ay, y, gj, gk int32
	var U, gl, gm, gn, ch, gp, ci, i, gq, a8, gr, gs, gt, gu, a9, l int32
	var gv, cj, az, gw, gx, gy, gz, ck, aA, gA, aB, V, cl, gB, gC, ba int32
	var gD, gE, gF, gG, gH, bb, gI, gJ, gK, W, cm, cn, gL, gM, gN, gO int32
	var gP, gQ, gR, bc, gS, gT, gU, aC, bd, gV, co, gW, gX, j, gY, gZ int32
	var g0, cp, g1, g2, cq, cr, be, cs, g3, ct, cu, cv, cw, g4, g5, g6 int32
	var g7, g8, g9, bf, ha, hb, hc, cx, hd, cy, cz, he, aD, bg, hf, cA int32
	var cB, O, bh, hg, hh, hi, hj, X, Y, hk, cC, hl, hm, aE, hn, ho int32
	var cD, hp, cE, hq, bi, hr, bj, aF, bk, hs, ht, hu, Z, aG, aH, aI int32
	var aa, ab, hv, hw, hx, bl, aJ, hy, hz, hA, cF, bm, hB, z, A, B int32
	var C, D, E, F, hC, hD, hE, hF, hG, hH, r, hI, hJ, hK, cG, hL int32
	var ac, hM, hN, hO, hP, aK, aL, aM, hQ, hR, cH, hS, bn, hT, aN, bo int32
	var cI, hU, hV, hW, ad, hX, cJ, hY, hZ, cK, aO, bp, cL, cM, h0, cN int32
	var n, h1, bq, br, bs, bt, h2, h3, h4, h5, h6, h7, G, h8, h9, ia int32
	d = 0
	cO = m.G1
	if cO == 2 {
		goto q
	}
	e = l0
	v = l1
	bu = d
	bv = d
	bw = d
	bx = d
	by = d
r:
	c0 = m.G1
	if c0 == 2 {
		goto s
	}
	ae = d
t:
	c7 = m.G1
	if c7 == 0 {
		goto u
	}
	aP = bu
	o = bw
v:
	c9 = m.G1
	if c9 == 0 {
		goto w
	}
	ah = aP
	P = bv
	aR = bx
	aS = by
x:
	de = m.G1
	bG = 0
	if base.B2i32(de == bG)|base.B2i32(ae == bG) != 0 {
		goto y
	}
	ac = ah
z:
	hM = m.G1
	if hM == 0 {
		goto A
	}
	aK = v
	aL = ac
	aM = P
B:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(ae == 1) != 0 {
		goto C
	}
	bn = aL
D:
	hT = m.G1
	if hT == 0 {
		n = bn
		goto a
	}
	aN = aK
	bo = bn
	cI = aM
E:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(ae == 2) != 0 {
		goto F
	}
	ad = aN
G:
	hX = m.G1
	if hX == 0 {
		goto H
	}
	cN = bo
I:
	n = cN
a:
	h1 = m.G1
	if h1 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 28
	cS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	cU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = cT
	v = cZ
	bu = cU
	bv = cV
	bw = cW
	bx = cX
	by = cY
	goto r
d:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = bt
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aS
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 28
	m.StepsLeft = b
	return 0
s:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ae = c6
	goto t
u:
	c8 = m.G0
	bz = c8 - 16
	m.G0 = bz
	aP = base.B2i32(v&1 == 0)
	o = bz
	goto v
w:
	if aP == 0 {
		goto K
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bE&8192 != 0 {
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bF = dd
M:
	ah = bF
	P = o + 12
	aR = o + 8
	aS = o + 4
	goto x
K:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA&8192 != 0 {
		goto N
	}
	da = *(*int32)(unsafe.Add(a, uint32(e+16)))
	db = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bB = da
	af = db
O:
	aQ = 2
	if af == 0 {
		n = aQ
		goto a
	}
	ag = v >> 1
	if ag < 0 {
		goto P
	}
	if af <= ag {
		n = aQ
		goto a
	}
	bD = ag
Q:
	dc = *(*int32)(unsafe.Add(a, uint32(bB+bD<<2)))
	n = dc
	goto a
N:
	bB = e + 8
	af = int32(uint32(bA)>>15) & 127
	goto O
P:
	bC = af + ag
	if 0 <= bC {
		bD = bC
		goto Q
	}
	n = aQ
	goto a
L:
	bF = int32(uint32(bE)>>15) & 127
	goto M
y:
	df = m.G1
	if df == 2 {
		goto R
	}
	H = aS
	bH = d
	bI = d
	h = v
	aT = d
	f = P
	s = ah
	Q = aR
	k = d
S:
	dt = m.G1
	if dt == 2 {
		goto T
	}
	t = d
U:
	dA = m.G1
	if dA == 0 {
		goto V
	}
	ai = bH
	c = bI
W:
	dC = m.G1
	bJ = 0
	if base.B2i32(dC == bJ)|base.B2i32(t == bJ) != 0 {
		goto X
	}
	a7 = ai
Y:
	gi = m.G1
	if gi == 0 {
		goto Z
	}
	ay = a7
	y = aT
aa:
	gj = m.G1
	if gj == 0 {
		goto ab
	}
	U = ay
ac:
	gl = m.G1
	if gl|U != 0 {
		goto ad
	}
	i = y >> 1
ae:
	gq = m.G1
	if gq == 0 {
		goto af
	}
	a8 = H
ag:
	gr = m.G1
	if gr == 0 {
		goto ah
	}
	a9 = a8
	l = U
ai:
	gv = m.G1
	if gv == 0 {
		goto aj
	}
	az = a9
ak:
	gw = m.G1
	if gw|az != 0 {
		goto al
	}
	aA = l >> 1
am:
	gA = m.G1
	if gA == 0 {
		goto an
	}
	aB = aA
	V = l
ao:
	cl = 1
	gB = m.G1
	if gB|aB == 0 {
		cz = V<<(uint(cl)%32) | cl
		goto ap
	}
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(t == 3) != 0 {
		goto aq
	}
	cy = aB
ar:
	cz = cy
ap:
	he = m.G1
	if he == 0 {
		goto as
	}
at:
	aD = cz
	bg = V
g:
	hf = m.G1
	if hf == 0 {
		goto au
	}
	cB = bg
av:
	O = aD
	bh = cB
aw:
	hg = m.G1
	if hg == 0 {
		goto ax
	}
	X = bh
	Y = k
ay:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(t == 4) != 0 {
		goto az
	}
	aE = O
aA:
	hn = m.G1
	if hn == 0 {
		goto aB
	}
	bj = aE
	aF = h
	bk = f
aC:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(t == 5) != 0 {
		goto aD
	}
aE:
	hu = m.G1
	if hu == 0 {
		goto aF
	}
	Z = bj
	aG = X
	aH = aF
	aI = i
	aa = bk
	ab = Y
e:
	hv = m.G1
	if hv == 0 {
		goto aG
	}
	bl = aG
	aJ = aH
aH:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(t == 6) != 0 {
		goto aI
	}
	cF = aJ
aJ:
	bm = cF
h:
	hB = m.G1
	if hB == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hL = m.G1
	if hL == 1 {
		bq = v
		br = ah
		bs = P
		bt = 0
		goto d
	}
	ac = cG
	goto z
R:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 36
	dj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(p)+20))
	do = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(p)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = ds
	bH = do
	bI = dp
	h = dk
	aT = dq
	f = dr
	s = dm
	Q = dl
	k = dn
	goto S
b:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = F
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = C
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 36
	cG = 0
	goto i
T:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	t = dz
	goto U
V:
	dB = m.G0
	aU = dB - 32
	m.G0 = aU
	ai = aU + 16
	c = aU
	goto W
X:
	dD = m.G1
	if dD == 2 {
		goto aL
	}
	bK = d
	bL = d
	g = h
	q = ai
	w = d
aM:
	dN = m.G1
	if dN == 2 {
		goto aN
	}
	x = d
aO:
	dU = m.G1
	if dU == 0 {
		goto aP
	}
	aj = bK
	ak = bL
aQ:
	dW = m.G1
	bM = 0
	if base.B2i32(dW == bM)|base.B2i32(x == bM) != 0 {
		goto aR
	}
	aV = aj
aS:
	dZ = m.G1
	if dZ != 0 {
		goto aT
	}
	S = base.B2i32(aV == 0)
aU:
	d0 = m.G1
	if d0 == 0 {
		goto aV
	}
	al = ak
aW:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(x == 1) != 0 {
		goto aX
	}
	aX = al
aY:
	ev = m.G1
	if ev == 0 {
		goto aZ
	}
	an = S
	ao = aX
a0:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(x == 2) != 0 {
		goto a1
	}
	aZ = an
a2:
	e0 = m.G1
	if e0 == 0 {
		goto a3
	}
	aq = aZ
	ar = ao
a4:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(x == 3) != 0 {
		goto a5
	}
	at = aq
a6:
	fv = m.G1
	if fv == 0 {
		goto a7
	}
	au = ar
a8:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(x == 4) != 0 {
		goto a9
	}
	a2 = g
ba:
	f0 = m.G1
	if f0 == 0 {
		goto bb
	}
	b8 = at
	aw = au
	ax = a2
bc:
	f1 = m.G1
	if f1 == 0 {
		goto bd
	}
	a3 = b8
	a4 = w
be:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(x == 5) != 0 {
		goto bf
	}
	a5 = ax
bg:
	f5 = m.G1
	if f5 != 0 {
		goto bh
	}
	if a5 == 0 {
		cd = aw
		goto bi
	}
	b9 = 8
	ca = 3
bj:
	a6 = b9
	cb = ca
bk:
	f6 = m.G1
	if f6 == 0 {
		goto bl
	}
	cc = a6
bm:
	cd = cc
bi:
	f7 = m.G1
	if f7 == 0 {
		ce = cd
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gh = m.G1
	if gh == 1 {
		z = H
		A = ai
		B = h
		C = aT
		D = f
		E = k
		F = 0
		goto b
	}
	a7 = ce
	goto Y
aL:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(R)))
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bK = dM
	bL = dJ
	g = dI
	q = dL
	w = dK
	goto aM
c:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = N
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = K
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = L
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 20
	ce = 0
	goto j
aN:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	x = dT
	goto aO
aP:
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = dV
	ak = 0
	goto aQ
aR:
	m.StepsLeft = b - 1
	dX = Fn2825(m, g, aj)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		I = aj
		J = ak
		K = g
		L = w
		N = 0
		goto c
	}
	aV = dX
	goto aS
aT:
	S = aV
	goto aU
aV:
	if S != 0 {
		b8 = S
		aw = ak
		ax = g
		goto bc
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	al = d1
	goto aW
aX:
	d3 = m.G1
	if d3 == 2 {
		goto bn
	}
	am = g
	aW = al
bo:
	ea = m.G1
	eb = m.G1
	if eb == 2 {
		goto bp
	}
	bO = 0
bq:
	if base.B2i32(ea == 0)|base.B2i32(bO == 0) != 0 {
		goto br
	}
	bP = am
bs:
	ek = m.G1
	if ek == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bS = 1
	eu = m.G1
	if eu == bS {
		I = S
		J = al
		K = g
		L = w
		N = bS
		goto c
	}
	aX = bR
	goto aY
bn:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	am = d8
	aW = d9
	goto bo
bu:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aW
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	bR = 0
	goto k
bp:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bO = eh
	goto bq
br:
	m.StepsLeft = b - 1
	ei = Fn4807(m, am, aW, 2)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto bu
	}
	bP = ei
	goto bs
bt:
	bR = bP
	goto k
aZ:
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	ew = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ew
	ao = q + 4
	goto a0
a1:
	ey = m.G1
	if ey == 2 {
		goto bv
	}
	ap = g
	aY = an
bw:
	eF = m.G1
	eG = m.G1
	if eG == 2 {
		goto bx
	}
	bU = 0
by:
	if base.B2i32(eF == 0)|base.B2i32(bU == 0) != 0 {
		goto bz
	}
	bV = ap
bA:
	eP = m.G1
	if eP == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eZ = m.G1
	if eZ == 1 {
		I = an
		J = ao
		K = g
		L = w
		N = 2
		goto c
	}
	aZ = bX
	goto a2
bv:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(bT)))
	eE = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ap = eD
	aY = eE
	goto bw
bC:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ap
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aY
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	bX = 0
	goto l
bx:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bU = eM
	goto by
bz:
	m.StepsLeft = b - 1
	eN = Fn4807(m, ap, aY, 2)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bC
	}
	bV = eN
	goto bA
bB:
	bX = bV
	goto l
a3:
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ
	e1 = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = e1
	ar = q + 8
	goto a4
a5:
	e3 = m.G1
	if e3 == 2 {
		goto bD
	}
	as = g
	a0 = aq
bE:
	fa = m.G1
	fb = m.G1
	if fb == 2 {
		goto bF
	}
	bZ = 0
bG:
	if base.B2i32(fa == 0)|base.B2i32(bZ == 0) != 0 {
		goto bH
	}
	b0 = as
bI:
	fk = m.G1
	if fk == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fu = m.G1
	if fu == 1 {
		I = aq
		J = ar
		K = g
		L = w
		N = 3
		goto c
	}
	at = b2
	goto a6
bD:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	as = e8
	a0 = e9
	goto bE
bK:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = as
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = a0
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	b2 = 0
	goto m
bF:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bZ = fh
	goto bG
bH:
	m.StepsLeft = b - 1
	fi = Fn4807(m, as, a0, 2)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bK
	}
	b0 = fi
	goto bI
bJ:
	b2 = b0
	goto m
a7:
	*(*int32)(unsafe.Add(a, uint32(ar))) = at
	fw = *(*int32)(unsafe.Add(a, _consts[4]))
	au = fw
	goto a8
a9:
	fy = m.G1
	if fy == 2 {
		goto bL
	}
	av = g
	a1 = au
bM:
	fF = m.G1
	fG = m.G1
	if fG == 2 {
		goto bN
	}
	b4 = 0
bO:
	if base.B2i32(fF == 0)|base.B2i32(b4 == 0) != 0 {
		goto bP
	}
	b5 = av
bQ:
	fP = m.G1
	if fP == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fZ = m.G1
	if fZ == 1 {
		I = at
		J = au
		K = g
		L = w
		N = 4
		goto c
	}
	a2 = b7
	goto ba
bL:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 8
	fC = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(b3)))
	fE = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	av = fD
	a1 = fE
	goto bM
bS:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = av
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = a1
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 8
	b7 = 0
	goto n
bN:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	b4 = fM
	goto bO
bP:
	m.StepsLeft = b - 1
	fN = Fn4807(m, av, a1, 2)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto bS
	}
	b5 = fN
	goto bQ
bR:
	b7 = b5
	goto n
bb:
	a6 = 12
	cb = base.B2i32(a2&-3 != 0)
	goto bk
bd:
	a3 = q + 4
	a4 = q + 12
	goto be
bf:
	m.StepsLeft = b - 1
	f3 = Fn3265(m, ax, q, a3, a4)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		I = a3
		J = aw
		K = ax
		L = a4
		N = 5
		goto c
	}
	a5 = f3
	goto bg
bh:
	b9 = aw
	ca = a5
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(a6+q))) = cb
	cc = 1
	goto bm
Z:
	cf = 0
	if a7 == cf {
		bm = cf
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = base.B2i32(cg != 2)
	y = cg
	goto aa
ab:
	if ay != 0 {
		U = base.B2i32(y&1 == 0)
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	gk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = gk
	aG = ay
	aH = h
	aI = y
	aa = f
	ab = k
	goto e
ad:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(t == 1) != 0 {
		goto bT
	}
	ci = y
bU:
	i = ci
	goto ae
bT:
	m.StepsLeft = b - 1
	gn = Fn2657(m, y)
	a = m.M
	b = m.StepsLeft
	ch = 1
	gp = m.G1
	if gp == ch {
		z = H
		A = U
		B = h
		C = y
		D = f
		E = k
		F = ch
		goto b
	}
	ci = gn
	goto bU
af:
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	a8 = base.B2i32(i < 0)
	goto ag
ah:
	if a8 != 0 {
		gt = *(*int32)(unsafe.Add(a, uint32(c)+20))
		gu = *(*int32)(unsafe.Add(a, uint32(c)+28))
		a9 = gu
		l = gt
		goto ai
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = gs
	bh = U
	goto aw
aj:
	if a9 == 0 {
		goto bV
	}
	cj = 2
	if l == cj {
		aD = cj
		bg = l
		goto g
	}
	az = base.B2i32(l&1 == 0)
	goto ak
bV:
	aD = l
	bg = l
	goto g
al:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(t == 2) != 0 {
		goto bW
	}
	ck = az
bX:
	aA = ck
	goto am
bW:
	m.StepsLeft = b - 1
	gy = Fn2657(m, l)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		z = az
		A = l
		B = h
		C = i
		D = f
		E = k
		F = 2
		goto b
	}
	ck = gy
	goto bX
an:
	aB = base.B2i32(aA+1073741825 < 0)
	V = aA + 1
	goto ao
aq:
	ba = 0
	gD = m.G1
	if gD == 2 {
		goto bY
	}
	W = V
	cm = ba
	cn = ba
bZ:
	gL = m.G1
	if gL == 2 {
		goto b0
	}
	bc = ba
b1:
	gS = m.G1
	if gS == 0 {
		goto b2
	}
	aC = cm
	bd = cn
b3:
	gV = m.G1
	co = 0
	if base.B2i32(gV == co)|base.B2i32(bc == co) != 0 {
		goto b4
	}
	j = aC
b5:
	gY = m.G1
	if gY == 0 {
		goto b6
	}
b7:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(bc == 1) != 0 {
		goto b8
	}
b9:
	g2 = m.G1
	if g2 == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hd = m.G1
	if hd == 1 {
		z = aB
		A = V
		B = h
		C = i
		D = f
		E = k
		F = 3
		goto b
	}
	cy = cx
	goto ar
bY:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bb)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	W = gI
	cm = gK
	cn = gJ
	goto bZ
p:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = cw
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = W
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bd
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	cx = 0
	goto o
b0:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bc = gR
	goto b1
b2:
	gT = *(*int32)(unsafe.Add(a, _consts[5]))
	gU = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = gU
	bd = gT
	goto b3
b4:
	m.StepsLeft = b - 1
	gW = Fn1440(m, aC, bd, 10, 20)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		cv = aC
		cw = 0
		goto p
	}
	j = gW
	goto b5
b6:
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = gZ&-253953 | 57344
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn4765(m, j)
	a = m.M
	b = m.StepsLeft
	cp = 1
	g1 = m.G1
	if g1 == cp {
		cv = j
		cw = cp
		goto p
	}
	goto b9
ca:
	cq = W >> 31
	cr = cq ^ W - cq
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if be&16384 != 0 {
		goto cb
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cr
	ct = be
	cu = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = cu
	if W < 0 {
		goto cd
	}
ce:
	cx = j
	goto o
cb:
	cs = be&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	ct = cs
	cu = cr
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(j))) = ct & -8193
	goto ce
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto at
au:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	cB = cA
	goto av
ax:
	if k != 0 {
		Z = O
		aG = bh
		aH = h
		aI = i
		aa = f
		ab = k
		goto e
	}
	hh = base.B2i32(4294967292 < uint32(i-2))
	if 4294967292 < uint32(i-2) {
		Z = O
		aG = hh
		aH = h
		aI = i
		aa = f
		ab = k
		goto e
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = hj
	Y = hi
	goto ay
az:
	cC = 1
	m.StepsLeft = b - 1
	hl = Fn3266(m, O, Y, X, f, Q, s, cC)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == cC {
		z = O
		A = X
		B = h
		C = i
		D = f
		E = Y
		F = 4
		goto b
	}
	aE = hl
	goto aA
aB:
	ho = base.B2i32(aE != 6)
	if aE != 6 {
		bi = f
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	hp = base.B2i32(s < cD)
	if s < cD {
		bi = hp
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)))
	hq = base.B2i32(s < cE)
	if s < cE {
		bi = hq
		goto f
	}
	bm = 6
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	hr = *(*int32)(unsafe.Add(a, _consts[7]))
	bj = ho
	aF = hr
	bk = bi
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1016(m, aF, 16847322, c)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		z = bj
		A = X
		B = aF
		C = i
		D = bk
		E = Y
		F = 5
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = hx
	aJ = hw
	goto aH
aI:
	m.StepsLeft = b - 1
	hz = Fn3266(m, Z, aJ, bl, aa, Q, s, ab)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		z = Z
		A = bl
		B = aJ
		C = aI
		D = aa
		E = ab
		F = 6
		goto b
	}
	cF = hz
	goto aJ
aK:
	m.G0 = c + 32
	cG = bm
	goto i
A:
	switch ac {
	case 0:
		aN = v
		bo = ac
		cI = P
		goto E
	default:
	case 2:
		n = ac
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = hP
	aL = hN
	aM = hO
	goto B
C:
	m.StepsLeft = b - 1
	hR = Fn194(m, e, aK, aL, aM)
	a = m.M
	b = m.StepsLeft
	cH = 1
	hS = m.G1
	if hS == cH {
		bq = aK
		br = aL
		bs = aM
		bt = cH
		goto d
	}
	bn = hR
	goto D
F:
	m.StepsLeft = b - 1
	hV = Fn2657(m, aN)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		bq = aN
		br = bo
		bs = cI
		bt = 2
		goto d
	}
	ad = hV
	goto G
H:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cJ&8192 != 0 {
		goto cf
	}
	hY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	hZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cK = hY
	aO = hZ
cg:
	bp = 2
	if aO == 0 {
		n = bp
		goto a
	}
	if ad < 0 {
		goto ch
	}
	if aO <= ad {
		n = bp
		goto a
	}
	cM = ad
ci:
	h0 = *(*int32)(unsafe.Add(a, uint32(cK+cM<<2)))
	cN = h0
	goto I
cf:
	cK = e + 8
	aO = int32(uint32(cJ)>>15) & 127
	goto cg
ch:
	cL = aO + ad
	if 0 <= cL {
		cM = cL
		goto ci
	}
	n = bp
	goto a
J:
	m.G0 = o + 16
	m.StepsLeft = b
	return n
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, fX, fY, fZ, f0, f1, C, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, b, Q, N, D, d, dD, bE, bF, bG, dE, aN, aO, ge int32
	var gf, gg, gh, gi, gj, gk, h, gl, gm, dF, aP, f, gn, aQ, bH, gp int32
	var J, bI, al, bJ, dG, dH, dI, gq, aR, dJ, bK, dK, am, aS, aT, A int32
	var e, an, g, i, gr, dL, aU, bL, R, gs, dM, gt, gu, K, gv, gw int32
	var gx, bM, dN, bN, dO, bO, dP, dQ, bP, bQ, V, dR, dS, dT, bR, bS int32
	var bT, aV, aW, ao, gy, gz, gA, bU, dU, dV, aX, bV, S, gB, dW, gC int32
	var bW, gD, gE, gF, gG, gH, dX, gI, gJ, O, dY, gK, gL, gM, gN, gO int32
	var gP, gQ, dZ, gR, gS, d0, gT, d1, bX, gU, gV, d2, gW, d3, gX, gY int32
	var d4, gZ, g0, d5, g1, g2, g3, g4, d6, d7, g5, d8, d9, g6, ea, eb int32
	var g7, g8, g9, ha, hb, hc, hd, he, ec, hf, hg, hh, ed, hi, hj, hk int32
	var hl, aY, hm, ap, hn, ee, ef, ho, hp, hq, bY, eg, eh, ei, aq, ej int32
	var ar, aZ, ek, hr, bZ, W, a0, hs, b0, b1, ht, hu, a1, hv, el, em int32
	var en, b2, eo, ep, eq, a2, a3, a4, X, Y, hw, b3, a5, er, es, et int32
	var eu, ev, j, as, z, B, k, H, hx, a6, a7, hy, ew, b4, hz, at int32
	var hA, hB, hC, hD, hE, au, hF, hG, hH, hI, hJ, E, ex, ey, b5, b6 int32
	var hK, hL, hM, hN, hO, hP, hQ, a8, hR, ez, a9, ba, hS, eA, hT, eB int32
	var hU, hV, I, hW, bb, b7, bc, bd, hX, eC, eD, be, bf, hY, eE, hZ int32
	var h0, eF, h1, eG, b8, h2, h3, eH, h4, eI, eJ, b9, ca, h5, h6, h7 int32
	var h8, eK, T, h9, cb, cc, cd, ce, cf, ia, ib, ic, id, ie, ig, av int32
	var ih, ii, ij, ik, cg, il, F, im, in, io, eL, ip, iq, ir, is, ch int32
	var bg, it, eM, iu, iv, iw, ix, ci, eN, eO, cj, ck, iy, eP, bh, cl int32
	var iz, iA, eQ, cm, iB, iC, iD, iE, aw, cn, eR, eS, eT, co, cp, cq int32
	var eU, eV, cr, eW, bi, bj, bk, bl, iF, ax, cs, ay, az, aA, iG, eX int32
	var iH, ct, iI, iJ, iK, iL, iM, eY, iN, iO, P, eZ, iP, iQ, iR, iS int32
	var iT, iU, iV, e0, iW, iX, e1, iY, e2, cu, iZ, i0, e3, i1, e4, i2 int32
	var i3, e5, i4, i5, e6, i6, i7, i8, i9, e7, e8, ja, e9, fa, jb, fb int32
	var fc, jc, jd, je, jf, jg, jh, ji, jj, fd, jk, jl, jm, jn, jo, jp int32
	var jq, fe, jr, ff, fg, fh, fi, fj, cv, cw, aB, js, jt, aC, aD, ju int32
	var fk, fl, fm, fn, aE, aF, aG, aH, aI, aJ, aK, jv, fo, cx, bm, cy int32
	var cz, cA, cB, cC, cD, cE, jw, jx, bn, jy, jz, jA, fp, cF, cG, cH int32
	var cI, bo, cJ, cK, cL, cM, jB, jC, bp, bq, jD, jE, jF, fq, fr, cN int32
	var cO, cP, cQ, cR, br, cS, cT, aL, cU, cV, jG, jH, bs, bt, jI, jJ int32
	var jK, cW, cX, cY, cZ, bu, c0, c1, c2, c3, c4, c5, c6, c7, jL, fs int32
	var jM, jN, jO, jP, jQ, ft, jR, jS, c8, fu, jT, jU, jV, jW, jX, jY int32
	var jZ, fv, j0, j1, bv, j2, c9, da, j3, fw, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, fx, kc, kd, ke, kf, kg, fy, db, dc, dd, bw, de, bx, df int32
	var dg, dh, aM, di, dj, kh, ki, by, bz, kj, kk, kl, U, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, km, kn, ko, dk, dl, dm, dn int32
	var do, bA, dp, dq, dr, ds, dt, du, dv, kp, fz, kq, kr, ks, kt, ku int32
	var fA, kv, kw, dw, fB, kx, ky, kz, kA, kB, kC, kD, fC, kE, kF, bB int32
	var kG, dx, dy, kH, fD, kI, kJ, kK, kL, kM, kN, kO, kP, fE, kQ, kR int32
	var kS, kT, kU, fF, fG, fH, fI, dz, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var kV, fR, kW, kX, kY, kZ, k0, fS, k1, k2, dA, fT, k3, k4, k5, k6 int32
	var k7, k8, k9, fU, la, lb, bC, lc, dB, dC, ld, fV, le, lf, lg, lh int32
	var li, lj, lk, ll, fW, lm, ln, lo, lp, lq, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, lr, ls, lt, lu, lv, lw, G, lx, ly int32
	var lz int32
	var bD int64
	L = 0
	fX = m.G1
	if fX == 2 {
		goto p
	}
	b = l0
	Q = l1
	N = l2
	D = l3
	d = l4
	dD = L
	bE = L
	bF = L
	bG = L
	dE = L
	aN = L
	aO = L
q:
	ge = m.G1
	if ge == 2 {
		goto r
	}
	h = L
s:
	gl = m.G1
	if gl == 0 {
		goto t
	}
	aP = dD
	f = dE
u:
	gn = m.G1
	if gn == 0 {
		goto v
	}
	am = Q
	aS = N
	aT = aP
	A = bE
	e = bF
	an = bG
	g = aN
	i = aO
w:
	gr = m.G1
	if gr == 0 {
		goto x
	}
	aU = am
	bL = aS
	R = aT
y:
	gs = m.G1
	dM = 0
	if base.B2i32(gs == dM)|base.B2i32(h == dM) != 0 {
		goto z
	}
	K = an
A:
	gv = m.G1
	if gv == 0 {
		goto B
	}
	aV = aU
	aW = bL
	ao = R
C:
	gy = m.G1
	if gy == 0 {
		goto D
	}
	aX = aV
	bV = aW
	S = D
E:
	gB = m.G1
	if aX != 0 {
		goto F
	}
	dW = 1
G:
	if dW != 0 {
		goto H
	}
I:
	ho = m.G1
	if ho == 0 {
		goto J
	}
	eg = aX
	eh = bV
	ei = ao
K:
	aq = eg
	ej = eh
	ar = S
	aZ = ei
	ek = A
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hr = m.G1
	if hr == 0 {
		goto M
	}
	W = ej
	a0 = ek
N:
	hs = m.G1
	if hs == 0 {
		goto O
	}
	b1 = a0
P:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
R:
	a1 = b1
i:
	hv = m.G1
	if hv == 0 {
		goto S
	}
	eo = aq
	ep = ar
	eq = aZ
T:
	a2 = eo
	a3 = W
	a4 = ep
	X = eq
	Y = a1
g:
	hw = m.G1
	if hw == 0 {
		goto U
	}
	j = a2
	as = a3
	z = a4
	B = X
	k = Y
	H = K
V:
	hx = m.G1
	if hx == 0 {
		goto W
	}
	a7 = as
X:
	hy = m.G1
	if hy == 0 {
		goto Y
	}
	b4 = a7
Z:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
ab:
	cg = b4
j:
	il = m.G1
	if il != 0 {
		goto ac
	}
	F = d + k - j
ad:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
af:
	io = m.G1
	if io == 0 {
		goto ag
	}
	bg = B
ah:
	it = m.G1
	if it == 0 {
		goto ai
	}
	bh = bg
	cl = H
aj:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(h == 5) != 0 {
		goto ak
	}
al:
	eQ = bh
	cm = cl
am:
	iB = m.G1
	if iB == 0 {
		goto an
	}
	ax = j
	cs = F
	ay = eQ
	az = k
	aA = cm
ao:
	iG = m.G1
	if ax != 0 {
		goto ap
	}
	eX = 1
aq:
	if eX != 0 {
		goto ar
	}
as:
	jq = m.G1
	if jq == 0 {
		goto at
	}
	fh = ax
	fi = cs
	fj = z
au:
	cv = fh
	cw = fi
	aB = fj
av:
	js = m.G1
	if js == 0 {
		goto aw
	}
	fl = b
	fm = cv
	fn = cw
ax:
	aE = fl
	aF = fm
	aG = fn
	aH = aB
	aI = ay
	aJ = az
	aK = aA
e:
	jv = m.G1
	if jv == 0 {
		goto ay
	}
	fo = aE
	cx = aF
	bm = aG
	cy = aH
	cz = aI
	cA = aJ
	cB = e
	cC = aK
	cD = g
	cE = i
az:
	jw = m.G1
	if jw == 0 {
		goto aA
	}
	bn = fo
aB:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(h == 7) != 0 {
		goto aC
	}
aD:
	jA = m.G1
	if jA == 0 {
		goto aE
	}
	fp = bn
	cF = cx
	cG = bm
	cH = cy
	cI = cz
	bo = cA
	cJ = cB
	cK = cC
	cL = cD
	cM = cE
aF:
	jB = m.G1
	if jB == 0 {
		goto aG
	}
	bp = fp
	bq = cF
aH:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(h == 8) != 0 {
		goto aI
	}
aJ:
	jF = m.G1
	if jF == 0 {
		goto aK
	}
	fq = bp
	fr = bq
	cN = cG
	cO = cH
	cP = d
	cQ = cI
	cR = bo
	br = cJ
	cS = h
	cT = cK
	aL = f
	cU = cL
	cV = cM
aL:
	jG = m.G1
	if jG == 0 {
		goto aM
	}
	bs = fq
	bt = fr
aN:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(cS == 9) != 0 {
		goto aO
	}
aP:
	jK = m.G1
	if jK == 0 {
		goto aQ
	}
	cW = bs
	cX = bt
	cY = cN
	cZ = cO
	bu = cP
	c0 = cQ
	c1 = cR
	c2 = br
	c3 = cS
	c4 = cT
	c5 = aL
	c6 = cU
	c7 = cV
aR:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(c3 == 10) != 0 {
		goto aS
	}
aT:
	kg = m.G1
	if kg == 0 {
		goto aU
	}
	fy = cW
	db = cX
	dc = cY
	dd = cZ
	bw = bu
	de = c0
	bx = c1
	df = c2
	dg = c3
	dh = c4
	aM = c5
	di = c6
	dj = c7
aV:
	kh = m.G1
	if kh == 0 {
		goto aW
	}
	by = fy
	bz = db
aX:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(dg == 11) != 0 {
		goto aY
	}
aZ:
	kl = m.G1
	if kl == 0 {
		goto a0
	}
	U = by
	Z = bz
	aa = dc
	ab = dd
	ac = bw
	ad = de
	ae = bx
	af = df
	ag = dg
	ah = dh
	ai = aM
	aj = di
	ak = dj
f:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(ag == 12) != 0 {
		goto a1
	}
a2:
	ko = m.G1
	if ko == 0 {
		goto a3
	}
	dk = U
	dl = Z
	dm = aa
	dn = ab
	do = ac
	bA = ad
	dp = ae
	dq = af
	dr = ag
	ds = ah
	dt = ai
	du = aj
	dv = ak
a4:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(dr == 13) != 0 {
		goto a5
	}
a6:
	kU = m.G1
	if kU == 0 {
		goto a7
	}
	fF = dk
	fG = dl
	fH = dm
	fI = dn
	dz = do
	fJ = bA
	fK = dp
	fL = dq
	fM = dr
	fN = ds
	fO = dt
	fP = du
	fQ = dv
a8:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(fM == 14) != 0 {
		goto a9
	}
ba:
	lq = m.G1
	if lq == 0 {
		goto bb
	}
	m.StepsLeft = c
	return
p:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 48
	f1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(C)))
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+36))
	gb = *(*int32)(unsafe.Add(a, uint32(C)+40))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+44))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b = f2
	Q = gd
	N = f3
	D = f4
	d = f5
	dD = f6
	bE = f7
	bF = f8
	bG = f9
	dE = ga
	aN = gb
	aO = gc
	goto q
a:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = y
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = x
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 48
	m.StepsLeft = c
	return
r:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	h = gk
	goto s
t:
	gm = m.G0
	dF = gm + -64
	m.G0 = dF
	aP = base.B2i32(N < 0)
	f = dF
	goto u
v:
	if aP != 0 {
		fo = b
		cx = Q
		bm = N
		cy = D
		cz = aP
		cA = bE
		cB = bF
		cC = bG
		cD = aN
		cE = aO
		goto az
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bH = aQ & 8192
	if bH != 0 {
		goto bc
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	J = gp
bd:
	if 0 <= Q {
		goto be
	}
	bI = Q + J
	if bI < 0 {
		fp = b
		cF = Q
		cG = N
		cH = D
		cI = aQ
		bo = J
		cJ = bI
		cK = bH
		cL = aN
		cM = aO
		goto aF
	}
	al = bI
bf:
	bJ = J - al
	if J < N+al {
		goto bg
	}
	dG = N
bh:
	if J < N {
		goto bi
	}
	dH = dG
bj:
	dI = -1
	if bH != 0 {
		goto bk
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aR = gq
bl:
	dJ = 2
	if uint32(J<<(uint(dJ)%32)+aR) <= uint32(D) {
		goto bm
	}
	bK = (D - aR) >> (uint(dJ) % 32)
bn:
	if uint32(D) < uint32(aR) {
		goto bo
	}
	dK = bK
bp:
	am = dH
	aS = base.B2i32(al < J)
	aT = aQ
	A = J
	e = al
	an = bK
	g = dK
	i = bJ
	goto w
bc:
	J = int32(uint32(aQ)>>15) & 127
	goto bd
be:
	al = Q
	goto bf
bg:
	dG = bJ
	goto bh
bi:
	dH = bJ
	goto bj
bk:
	aR = b + 8
	goto bl
bm:
	bK = dI
	goto bn
bo:
	dK = dI
	goto bp
x:
	if aS != 0 {
		j = am
		as = aS
		z = D
		B = aT
		k = A
		H = an
		goto V
	}
	dL = base.B2i32(536870911-d < e)
	if 536870911-d < e {
		fq = b
		fr = am
		cN = dL
		cO = D
		cP = d
		cQ = aT
		cR = A
		br = e
		cS = h
		cT = an
		aL = f
		cU = g
		cV = i
		goto aL
	}
	aU = d - am
	bL = dL
	R = e - A
	goto y
z:
	m.StepsLeft = c - 1
	gt = Fn184(m, b, aU)
	a = m.M
	c = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		l = b
		n = aU
		o = bL
		p = D
		q = d
		r = R
		s = A
		t = e
		u = an
		v = f
		w = g
		x = i
		y = 0
		goto a
	}
	K = gt
	goto A
B:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gw&32 != 0 {
		goto bq
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bM = gx
br:
	if R == 0 {
		bS = bM
		bT = R
		goto k
	}
	dN = bM + A<<2
	bN = R & 7
	if bN != 0 {
		goto bs
	}
	bP = dN
	bQ = R
bt:
	if 4294967288 < uint32(i) {
		bS = bP
		bT = bQ
		goto k
	}
	V = bP
	dR = bQ
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bD = 8589934594
	*(*int64)(unsafe.Add(a, uint32(V))) = bD
	*(*int64)(unsafe.Add(a, uint32(V+24))) = bD
	*(*int64)(unsafe.Add(a, uint32(V+16))) = bD
	dS = 8
	*(*int64)(unsafe.Add(a, uint32(V+dS))) = bD
	dT = V + 32
	bR = dR - dS
	if bR != 0 {
		V = dT
		dR = bR
		goto bu
	}
	bS = dT
	bT = bR
k:
	aV = base.B2i32(d <= 0)
	aW = bS
	ao = bT
	goto C
bq:
	bM = b + 8
	goto br
bs:
	dO = bN
	bO = dN
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = 2
	dP = bO + 4
	dQ = dO - 1
	if dQ != 0 {
		dO = dQ
		bO = dP
		goto bv
	}
	bP = dP
	bQ = e - A - bN
	goto bt
D:
	if aV != 0 {
		a2 = aV
		a3 = aW
		a4 = D
		X = ao
		Y = A
		goto g
	}
	if g != -1 {
		goto bw
	}
	dU = aW
	dV = D
bx:
	aX = base.B2i32(uint32(d) < 33)
	bV = dU
	S = dV
	goto E
bw:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gz&32 != 0 {
		goto by
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bU = gA
bz:
	dU = bU
	dV = bU + g<<2
	goto bx
by:
	bU = b + 8
	goto bz
F:
	dW = gB
	goto G
H:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(h == 1) != 0 {
		goto bA
	}
bB:
	hj = m.G1
	if hj == 0 {
		goto bC
	}
	goto I
bA:
	bW = 0
	gD = m.G1
	if gD == 2 {
		goto bD
	}
	O = K
	dY = bW
bE:
	gK = m.G1
	if gK == 2 {
		goto bF
	}
	dZ = bW
bG:
	gR = m.G1
	if gR == 0 {
		goto bH
	}
	d1 = bW
	bX = dY
bI:
	gU = m.G1
	if gU == 0 {
		goto bJ
	}
bK:
	g0 = m.G1
	d5 = 0
	if base.B2i32(g0 == d5)|base.B2i32(dZ == d5) != 0 {
		goto bL
	}
bM:
	g2 = m.G1
	if g2 == 0 {
		goto b
	}
bN:
	g3 = m.G1
	if g3 == 0 {
		goto bO
	}
b:
	ed = 1
	hi = m.G1
	if hi == ed {
		l = b
		n = aX
		o = bV
		p = S
		q = d
		r = ao
		s = A
		t = e
		u = K
		v = f
		w = g
		x = i
		y = ed
		goto a
	}
	goto bB
bD:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 8
	gH = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(dX)))
	gJ = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	O = gI
	dY = gJ
	goto bE
bP:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = O
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = bX
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 8
	goto b
bF:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	dZ = gQ
	goto bG
bH:
	gS = *(*int32)(unsafe.Add(a, _consts[8]))
	d0 = *(*int32)(unsafe.Add(a, uint32(gS+552)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(d0+13))))
	d1 = base.B2i32(gT&8 == 0)
	bX = d0
	goto bI
bJ:
	if d1 != 0 {
		goto bN
	}
	gV = *(*int32)(unsafe.Add(a, uint32(O&-65536)))
	d2 = O & 65535
	gW = base.I32_div_u_s(d2, int32(640))
	d3 = gV + gW<<2
	gX = *(*int32)(unsafe.Add(a, uint32(d3+456)))
	gY = base.I32_div_u_s(d2, int32(20))
	d4 = int32(1) << (uint(gY) % 32)
	if gX&d4 == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(d3+1280)))
	if gZ&d4 != 0 {
		goto b
	}
	goto bK
bL:
	m.StepsLeft = c - 1
	Fn1503(m, bX, O)
	a = m.M
	c = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto bP
	}
	goto bM
bO:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if g4&32 == 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(O&-65536)))
	d7 = O & 65535
	g5 = base.I32_div_u_s(d7, int32(640))
	d8 = d6 + g5<<2 + 1692
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	g6 = base.I32_div_u_s(d7, int32(20))
	ea = int32(1) << (uint(g6) % 32)
	if d9&ea != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = int32(int64(ea) | int64(d9))
	eb = d6 + 12
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	g8 = g7 | 2
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(g8)
	goto b
bC:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if hk&32 != 0 {
		goto bQ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aY = hl
bR:
	hm = base.B2i32(1073741824 <= uint32(d))
	if 1073741824 <= uint32(d) {
		cW = b
		cX = hm
		cY = aY
		cZ = S
		bu = d
		c0 = ao
		c1 = A
		c2 = e
		c3 = h
		c4 = K
		c5 = f
		c6 = g
		c7 = i
		goto aR
	}
	ap = d << 2
	hn = base.B2i32(ap == 0)
	if ap == 0 {
		a2 = ap
		a3 = aY
		a4 = S
		X = hn
		Y = A
		goto g
	}
	ee = e << 2
	ef = ee + aY
	base.MemoryCopy(m, ef, S, ap)
	a2 = ap
	a3 = ef
	a4 = S
	X = ee
	Y = A
	goto g
bQ:
	aY = b + 8
	goto bR
J:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if hp&32 != 0 {
		goto bS
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bY = hq
bT:
	eg = bY + e<<2
	eh = bY
	ei = d
	goto K
bS:
	bY = b + 8
	goto bT
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bZ
	W = bZ
	a0 = base.B2i32(bZ == 0)
	goto N
O:
	if a0 != 0 {
		a1 = a0
		goto i
	}
	b0 = W & 3
	if b0 != 0 {
		a1 = b0
		goto i
	}
	b1 = b0
	goto P
Q:
	m.StepsLeft = c - 1
	Fn1499(m, K, W)
	a = m.M
	c = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		l = b
		n = aq
		o = W
		p = ar
		q = d
		r = aZ
		s = b1
		t = e
		u = K
		v = f
		w = g
		x = i
		y = 2
		goto a
	}
	goto R
S:
	el = 4
	em = aq + el
	en = ar + el
	b2 = aZ - 1
	if b2 != 0 {
		aq = em
		ej = W
		ar = en
		aZ = b2
		ek = a1
		goto L
	}
	eo = em
	ep = en
	eq = b2
	goto T
U:
	b3 = d + e
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	er = 0
	es = base.B2i32(a5&8192 == er)
	if es != er {
		ev = b + 8
		*(*int32)(unsafe.Add(a, uint32(ev))) = b3
		aE = ev
		aF = es
		aG = b3
		aH = a5
		aI = X
		aJ = Y
		aK = K
		goto e
	}
	et = b3 << 15
	eu = et | a5&-4161537
	*(*int32)(unsafe.Add(a, uint32(b))) = eu
	aE = b
	aF = eu
	aG = et
	aH = a5
	aI = X
	aJ = Y
	aK = K
	goto e
W:
	if 536870911-d < k-j {
		fy = b
		db = j
		dc = as
		dd = z
		bw = d
		de = B
		bx = k
		df = e
		dg = h
		dh = H
		aM = f
		di = g
		dj = i
		goto aV
	}
	if b == 0 {
		U = b
		Z = j
		aa = as
		ab = z
		ac = d
		ad = B
		ae = k
		af = e
		ag = h
		ah = H
		ai = f
		aj = g
		ak = i
		goto f
	}
	if b&3 != 0 {
		U = b
		Z = j
		aa = as
		ab = z
		ac = d
		ad = B
		ae = k
		af = e
		ag = h
		ah = H
		ai = f
		aj = g
		ak = i
		goto f
	}
	a6 = B & 31
	if a6 == 27 {
		U = b
		Z = j
		aa = a6
		ab = z
		ac = d
		ad = B
		ae = k
		af = e
		ag = h
		ah = H
		ai = f
		aj = g
		ak = i
		goto f
	}
	if B&2048 != 0 {
		U = b
		Z = j
		aa = a6
		ab = z
		ac = d
		ad = B
		ae = k
		af = e
		ag = h
		ah = H
		ai = f
		aj = g
		ak = i
		goto f
	}
	a7 = base.B2i32(a6 != 5)
	goto X
Y:
	if a7 != 0 {
		cg = a7
		goto j
	}
	ew = base.B2i32(B&49152 == 0)
	if B&49152 == 0 {
		cg = ew
		goto j
	}
	b4 = ew
	goto Z
aa:
	at = 0
	hA = m.G1
	if hA == 2 {
		goto bU
	}
	E = b
	ex = at
	ey = at
	b5 = at
	b6 = at
bV:
	hK = m.G1
	if hK == 2 {
		goto bW
	}
	a8 = at
bX:
	hR = m.G1
	if hR == 0 {
		goto bY
	}
	a9 = ex
	ba = ey
bZ:
	hS = m.G1
	if ba != 0 {
		goto b0
	}
	eA = 1
b1:
	if eA == 0 {
		T = a9
		goto d
	}
	hT = m.G1
	eB = 0
	if base.B2i32(hT == eB)|base.B2i32(a8 == eB) != 0 {
		goto b2
	}
b3:
	hV = m.G1
	if hV == 0 {
		goto b4
	}
	bb = a9
	b7 = ba
	bc = b5
	bd = b6
b5:
	hX = m.G1
	if hX == 0 {
		goto b6
	}
	be = bb
	bf = b7
b7:
	hY = m.G1
	if bf != 0 {
		goto b8
	}
	eE = 1
b9:
	if eE != 0 {
		goto ca
	}
	b8 = be
cb:
	h2 = m.G1
	if h2 == 0 {
		goto cc
	}
	eI = b8
	eJ = bf
cd:
	b9 = eI
	ca = eJ
ce:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(a8 == 2) != 0 {
		goto cf
	}
cg:
	h7 = m.G1
	if h7 == 0 {
		goto ch
	}
	eK = b9
ci:
	T = eK
d:
	h9 = m.G1
	if h9 == 0 {
		goto cj
	}
l:
	ik = m.G1
	if ik == 1 {
		l = b
		n = j
		o = b4
		p = z
		q = d
		r = B
		s = k
		t = e
		u = H
		v = f
		w = g
		x = i
		y = 3
		goto a
	}
	goto ab
bU:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 20
	hE = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(au)))
	hG = *(*int32)(unsafe.Add(a, uint32(au)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(au)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(au)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	E = hF
	ex = hJ
	ey = hG
	b5 = hI
	b6 = hH
	goto bV
h:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = cf
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(av))) = E
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = cd
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 20
	goto l
bW:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	a8 = hQ
	goto bX
bY:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	a9 = ez
	ba = base.B2i32(ez&1074321408 == 0)
	goto bZ
b0:
	eA = hS
	goto b1
b2:
	m.StepsLeft = c - 1
	Fn3983(m, E)
	a = m.M
	c = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		cb = a9
		cc = ba
		cd = b5
		ce = b6
		cf = 0
		goto h
	}
	goto b3
b4:
	I = *(*int32)(unsafe.Add(a, uint32(E)))
	if I&8192 == 0 {
		T = I
		goto d
	}
	if I&1073745920 == 0 {
		T = I
		goto d
	}
	if E == 0 {
		T = I
		goto d
	}
	if E&3 != 0 {
		T = I
		goto d
	}
	if I&31 == 27 {
		T = I
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bb = I
	b7 = 1
	bc = base.B2i32(uint32(I&532676608) < 12582912)
	bd = hW
	goto b5
b6:
	if bc != 0 {
		b9 = bb
		ca = b7
		goto ce
	}
	eC = 127
	eD = int32(uint32(bb)>>22) & eC
	be = eD
	bf = base.B2i32(eD != eC)
	goto b7
b8:
	eE = hY
	goto b9
ca:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(a8 == 1) != 0 {
		goto ck
	}
	eG = be
cl:
	b8 = eG
	goto cb
ck:
	m.StepsLeft = c - 1
	h0 = Fn604(m, E)
	a = m.M
	c = m.StepsLeft
	eF = 1
	h1 = m.G1
	if h1 == eF {
		cb = be
		cc = bf
		cd = bc
		ce = bd
		cf = eF
		goto h
	}
	eG = h0
	goto cl
cc:
	m.StepsLeft = c - 1
	h3 = Fn611(m, b8)
	a = m.M
	c = m.StepsLeft
	eH = h3 + 12
	h4 = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = eH
	eJ = h4
	goto cd
cf:
	m.StepsLeft = c - 1
	Fn3975(m, E, bd, 0, ca)
	a = m.M
	c = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		cb = b9
		cc = ca
		cd = bc
		ce = bd
		cf = 2
		goto h
	}
	goto cg
ch:
	h8 = *(*int32)(unsafe.Add(a, uint32(E)))
	eK = h8
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(E))) = T & -3145729
	goto l
ac:
	F = cg
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn164(m, b)
	a = m.M
	c = m.StepsLeft
	in = m.G1
	if in == 1 {
		l = b
		n = j
		o = F
		p = z
		q = d
		r = B
		s = k
		t = e
		u = H
		v = f
		w = g
		x = i
		y = 4
		goto a
	}
	goto af
ag:
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	if eL&8192 != 0 {
		goto cm
	}
	if eL&16777216 != 0 {
		goto cn
	}
	is = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ch = is
m:
	bg = base.B2i32(F < ch)
	goto ah
cm:
	ip = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(ip))))
	ch = int32(uint32(iq-8) >> 2)
	goto m
cn:
	ir = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ch = ir
	goto m
ai:
	if bg != 0 {
		eQ = bg
		cm = H
		goto am
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	if eM&8192 != 0 {
		goto co
	}
	if eM&16777216 != 0 {
		goto cp
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ci = ix
n:
	eN = base.I32_div_s(ci, int32(2))
	eO = 16
	if eO < eN {
		goto cq
	}
	cj = eO
cr:
	ck = 536870911 - F
	iy = base.I32_div_s(ck, int32(2))
	if cj < ck {
		goto cs
	}
	eP = iy
ct:
	bh = eP + F
	cl = ck
	goto aj
co:
	iu = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(iu))))
	ci = int32(uint32(iv-8) >> 2)
	goto n
cp:
	iw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ci = iw
	goto n
cq:
	cj = eN
	goto cr
cs:
	eP = cj
	goto ct
ak:
	m.StepsLeft = c - 1
	Fn182(m, b, bh)
	a = m.M
	c = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		l = b
		n = j
		o = F
		p = z
		q = d
		r = bh
		s = k
		t = e
		u = cl
		v = f
		w = g
		x = i
		y = 5
		goto a
	}
	goto al
an:
	iC = base.B2i32(j == d)
	if j == d {
		bi = F
		bj = iC
		bk = k
		bl = cm
		goto o
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if iD&32 != 0 {
		goto cu
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aw = iE
cv:
	cn = k - (j + e)
	if 1073741824 <= uint32(cn) {
		dk = b
		dl = j
		dm = F
		dn = z
		do = d
		bA = cn
		dp = k
		dq = e
		dr = h
		ds = aw
		dt = f
		du = g
		dv = i
		goto a4
	}
	eR = cn << 2
	eS = 0
	eT = base.B2i32(eR == eS)
	if eT == eS {
		goto cw
	}
	cq = eT
cx:
	eU = *(*int32)(unsafe.Add(a, uint32(b)))
	eV = 0
	cr = base.B2i32(eU&8192 == eV)
	if cr == eV {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = F
	bi = F
	bj = cr
	bk = cq
	bl = aw
o:
	iF = base.B2i32(d <= 0)
	if d <= 0 {
		aE = b
		aF = iF
		aG = bi
		aH = z
		aI = bj
		aJ = bk
		aK = bl
		goto e
	}
	ax = base.B2i32(g != -1)
	cs = bi
	ay = bj
	az = bk
	aA = bl
	goto ao
cu:
	aw = b + 8
	goto cv
cw:
	co = 2
	cp = e<<(uint(co)%32) + aw
	base.MemoryCopy(m, cp+d<<(uint(co)%32), cp+j<<(uint(co)%32), eR)
	cq = cp
	goto cx
cy:
	eW = F << 15
	*(*int32)(unsafe.Add(a, uint32(b))) = eW | eU&-4161537
	bi = eW
	bj = cr
	bk = cq
	bl = aw
	goto o
ap:
	eX = iG
	goto aq
ar:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(h == 6) != 0 {
		goto cz
	}
cA:
	jo = m.G1
	if jo == 0 {
		goto cB
	}
	goto as
cz:
	ct = 0
	iI = m.G1
	if iI == 2 {
		goto cC
	}
	P = b
	eZ = ct
cD:
	iP = m.G1
	if iP == 2 {
		goto cE
	}
	e0 = ct
cF:
	iW = m.G1
	if iW == 0 {
		goto cG
	}
	e2 = ct
	cu = eZ
cH:
	iZ = m.G1
	if iZ == 0 {
		goto cI
	}
cJ:
	i5 = m.G1
	e6 = 0
	if base.B2i32(i5 == e6)|base.B2i32(e0 == e6) != 0 {
		goto cK
	}
cL:
	i7 = m.G1
	if i7 == 0 {
		goto c
	}
cM:
	i8 = m.G1
	if i8 == 0 {
		goto cN
	}
c:
	jn = m.G1
	if jn == 1 {
		l = b
		n = ax
		o = cs
		p = z
		q = d
		r = ay
		s = az
		t = e
		u = aA
		v = f
		w = g
		x = i
		y = 6
		goto a
	}
	goto cA
cC:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 8
	iM = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(eY)))
	iO = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	P = iN
	eZ = iO
	goto cD
cO:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = P
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = cu
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 8
	goto c
cE:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	e0 = iV
	goto cF
cG:
	iX = *(*int32)(unsafe.Add(a, _consts[8]))
	e1 = *(*int32)(unsafe.Add(a, uint32(iX+552)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(e1+13))))
	e2 = base.B2i32(iY&8 == 0)
	cu = e1
	goto cH
cI:
	if e2 != 0 {
		goto cM
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(P&-65536)))
	e3 = P & 65535
	i1 = base.I32_div_u_s(e3, int32(640))
	e4 = i0 + i1<<2
	i2 = *(*int32)(unsafe.Add(a, uint32(e4+456)))
	i3 = base.I32_div_u_s(e3, int32(20))
	e5 = int32(1) << (uint(i3) % 32)
	if i2&e5 == 0 {
		goto c
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(e4+1280)))
	if i4&e5 != 0 {
		goto c
	}
	goto cJ
cK:
	m.StepsLeft = c - 1
	Fn1503(m, cu, P)
	a = m.M
	c = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		goto cO
	}
	goto cL
cN:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if i9&32 == 0 {
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(P&-65536)))
	e8 = P & 65535
	ja = base.I32_div_u_s(e8, int32(640))
	e9 = e7 + ja<<2 + 1692
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	jb = base.I32_div_u_s(e8, int32(20))
	fb = int32(1) << (uint(jb) % 32)
	if fa&fb != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = int32(int64(fb) | int64(fa))
	fc = e7 + 12
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	jd = jc | 2
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(jd)
	goto c
cB:
	jp = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = ax
	cw = jp
	aB = z
	goto av
at:
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if fe&8192 != 0 {
		goto cP
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ff = jr
cQ:
	fg = g << 2
	fh = fg
	fi = fe
	fj = ff + fg
	goto au
cP:
	ff = b + 8
	goto cQ
aw:
	if cw&8192 != 0 {
		goto cR
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aC = jt
cS:
	if 1073741824 <= uint32(d) {
		fF = b
		fG = cv
		fH = aC
		fI = aB
		dz = d
		fJ = ay
		fK = az
		fL = e
		fM = h
		fN = aA
		fO = f
		fP = g
		fQ = i
		goto a8
	}
	aD = d << 2
	ju = base.B2i32(aD == 0)
	if aD == 0 {
		aE = ju
		aF = aD
		aG = aC
		aH = aB
		aI = ay
		aJ = az
		aK = aA
		goto e
	}
	fk = aC + e<<2
	base.MemoryCopy(m, fk, aB, aD)
	fl = fk
	fm = aD
	fn = aC
	goto ax
cR:
	aC = b + 8
	goto cS
ay:
	m.G0 = f - -64
	m.StepsLeft = c
	return
aA:
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	jx = *(*int32)(unsafe.Add(a, _consts[9]))
	bn = jx
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn1016(m, bn, 16905201, f)
	a = m.M
	c = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		l = bn
		n = cx
		o = bm
		p = cy
		q = d
		r = cz
		s = cA
		t = cB
		u = cC
		v = f
		w = cD
		x = cE
		y = 7
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0 - bo
	jC = *(*int32)(unsafe.Add(a, _consts[9]))
	bp = jC
	bq = f + 16
	goto aH
aI:
	m.StepsLeft = c - 1
	Fn1016(m, bp, 16855032, bq)
	a = m.M
	c = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		l = bp
		n = bq
		o = cG
		p = cH
		q = d
		r = cI
		s = bo
		t = cJ
		u = cK
		v = f
		w = cL
		x = cM
		y = 8
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(aL)+48)) = br
	jH = *(*int32)(unsafe.Add(a, _consts[9]))
	bs = jH
	bt = aL + 48
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn1016(m, bs, 16833171, bt)
	a = m.M
	c = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		l = bs
		n = bt
		o = cN
		p = cO
		q = cP
		r = cQ
		s = cR
		t = br
		u = cT
		v = aL
		w = cU
		x = cV
		y = 9
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fs = 0
	jM = m.G1
	if jM == 2 {
		goto cT
	}
	c8 = 4
	fu = fs
cU:
	jT = m.G1
	if jT == 2 {
		goto cV
	}
	fv = fs
cW:
	j0 = m.G1
	if j0 == 0 {
		goto cX
	}
	c9 = c8
	da = fu
cY:
	j3 = m.G1
	fw = 0
	if base.B2i32(j3 == fw)|base.B2i32(fv == fw) != 0 {
		goto cZ
	}
c0:
	j5 = m.G1
	if j5 == 0 {
		goto c1
	}
c2:
	kf = m.G1
	if kf == 1 {
		l = cW
		n = cX
		o = cY
		p = cZ
		q = bu
		r = c0
		s = c1
		t = c2
		u = c4
		v = c5
		w = c6
		x = c7
		y = 10
		goto a
	}
	goto aT
cT:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 8
	jQ = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(ft)))
	jS = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	c8 = jR
	fu = jS
	goto cU
c3:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = 0
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = c9
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = da
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 8
	goto c2
cV:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	fv = jZ
	goto cW
cX:
	j1 = m.G0
	bv = j1 - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv))) = c8
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bu
	j2 = *(*int32)(unsafe.Add(a, _consts[10]))
	c9 = j2
	da = bv
	goto cY
cZ:
	m.StepsLeft = c - 1
	Fn1016(m, c9, 16898163, da)
	a = m.M
	c = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		goto c3
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(aM)+32)) = bw + bx - db
	ki = *(*int32)(unsafe.Add(a, _consts[9]))
	by = ki
	bz = aM + 32
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn1016(m, by, 16833171, bz)
	a = m.M
	c = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		l = by
		n = bz
		o = dc
		p = dd
		q = bw
		r = de
		s = bx
		t = df
		u = dh
		v = aM
		w = di
		x = dj
		y = 11
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = c - 1
	Fn1119(m, U)
	a = m.M
	c = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		l = U
		n = Z
		o = aa
		p = ab
		q = ac
		r = ad
		s = ae
		t = af
		u = ah
		v = ai
		w = aj
		x = ak
		y = 12
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	fz = 0
	kq = m.G1
	if kq == 2 {
		goto c4
	}
	dw = 4
	fB = fz
c5:
	kx = m.G1
	if kx == 2 {
		goto c6
	}
	fC = fz
c7:
	kE = m.G1
	if kE == 0 {
		goto c8
	}
	dx = dw
	dy = fB
c9:
	kH = m.G1
	fD = 0
	if base.B2i32(kH == fD)|base.B2i32(fC == fD) != 0 {
		goto da
	}
db:
	kJ = m.G1
	if kJ == 0 {
		goto dc
	}
dd:
	kT = m.G1
	if kT == 1 {
		l = dk
		n = dl
		o = dm
		p = dn
		q = do
		r = bA
		s = dp
		t = dq
		u = ds
		v = dt
		w = du
		x = dv
		y = 13
		goto a
	}
	goto a6
c4:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 8
	ku = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = *(*int32)(unsafe.Add(a, uint32(fA)))
	kw = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	dw = kv
	fB = kw
	goto c5
de:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = 0
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = dx
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = dy
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 8
	goto dd
c6:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	fC = kD
	goto c7
c8:
	kF = m.G0
	bB = kF - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB))) = dw
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bA
	kG = *(*int32)(unsafe.Add(a, _consts[10]))
	dx = kG
	dy = bB
	goto c9
da:
	m.StepsLeft = c - 1
	Fn1016(m, dx, 16898163, dy)
	a = m.M
	c = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		goto de
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	fR = 0
	kW = m.G1
	if kW == 2 {
		goto df
	}
	dA = 4
	fT = fR
dg:
	k3 = m.G1
	if k3 == 2 {
		goto dh
	}
	fU = fR
di:
	la = m.G1
	if la == 0 {
		goto dj
	}
	dB = dA
	dC = fT
dk:
	ld = m.G1
	fV = 0
	if base.B2i32(ld == fV)|base.B2i32(fU == fV) != 0 {
		goto dl
	}
dm:
	lf = m.G1
	if lf == 0 {
		goto dn
	}
do:
	lp = m.G1
	if lp == 1 {
		l = fF
		n = fG
		o = fH
		p = fI
		q = dz
		r = fJ
		s = fK
		t = fL
		u = fN
		v = fO
		w = fP
		x = fQ
		y = 14
		goto a
	}
	goto ba
df:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 8
	k0 = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(fS)))
	k2 = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	dA = k1
	fT = k2
	goto dg
dp:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = dB
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = dC
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 8
	goto do
dh:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	fU = k9
	goto di
dj:
	lb = m.G0
	bC = lb - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC))) = dA
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = dz
	lc = *(*int32)(unsafe.Add(a, _consts[10]))
	dB = lc
	dC = bC
	goto dk
dl:
	m.StepsLeft = c - 1
	Fn1016(m, dB, 16898163, dC)
	a = m.M
	c = m.StepsLeft
	le = m.G1
	if le == 1 {
		goto dp
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, fw, fx, fy, fz, fA, J, fB, fC, fD, fE, fF, fG, fH, fI, bK int32
	var w, t, U, cK, cL, K, cM, fJ, fK, fL, fM, fN, fO, fP, e, fQ int32
	var fR, cN, cO, aS, aT, V, fS, cP, cQ, fT, aU, bL, fU, cR, cS, fV int32
	var fW, f, ab, fX, aV, fY, cT, cU, fZ, aW, f0, f1, cV, f2, aX, f3 int32
	var f4, cW, p, aY, L, f5, aZ, f6, cX, cY, f7, a0, f8, f9, ga, a1 int32
	var gb, gc, cZ, q, a2, W, gd, a3, ge, c0, c1, gf, ac, bM, bN, c2 int32
	var gg, x, ad, a4, gh, gi, c3, c4, c5, ap, c6, bO, c7, c8, c9, aq int32
	var ar, gj, a5, gk, gl, gm, gn, gp, as, gq, gr, gs, gt, gu, at, au int32
	var da, db, dc, gv, gw, gx, gy, gz, gA, gB, bP, gC, gD, dd, a6, a7 int32
	var av, gE, de, gF, df, gG, gH, aw, gI, bQ, gJ, gK, bR, gL, gM, dg int32
	var bS, gN, dh, di, dj, gO, dk, dl, dm, gP, gQ, gR, gS, gT, gU, ax int32
	var gV, gW, gX, dn, gY, ay, gZ, az, a8, a9, g0, do, dp, bT, bU, bV int32
	var g1, g2, dq, c, N, C, y, g3, ba, g4, dr, ds, g5, ae, bW, bX int32
	var g6, D, af, X, g7, g8, dt, bY, du, dv, dw, aA, g9, bb, ha, hb int32
	var hc, hd, he, aB, hf, hg, hh, hi, hj, aC, aD, dx, dy, dz, hk, hl int32
	var hm, hn, ho, hp, hq, bZ, hr, hs, dA, bc, bd, aE, ht, dB, hu, dC int32
	var hv, hw, aF, hx, b0, hy, hz, b1, hA, hB, dD, b2, hC, dE, dF, dG int32
	var hD, dH, dI, dJ, hE, hF, hG, hH, hI, hJ, aG, hK, hL, hM, dK, hN int32
	var aH, hO, aI, be, hP, dL, dM, b3, b4, hQ, hR, dN, r, O, H, d int32
	var hS, bf, hT, dO, dP, hU, hV, dQ, dR, dS, b5, b6, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, s, h4, h5, h6, h7, h8, h9, ia, dT, ib, dU, dV int32
	var ic, id, ie, ig, ih, dW, dX, ii, ij, dY, ik, il, im, in, io, ip int32
	var dZ, iq, ir, is, it, iu, aJ, iv, bg, iw, ix, ag, iy, iz, bh, iA int32
	var iB, iC, I, iD, u, iE, aK, iF, d0, iG, b7, iH, iI, iJ, iK, iL int32
	var d1, iM, iN, E, d2, iO, iP, iQ, iR, iS, iT, iU, b8, iV, d3, P int32
	var b9, iW, d4, iX, iY, iZ, z, d5, ca, i0, i1, d6, i2, i3, d7, bi int32
	var cb, i4, d8, d9, i5, i6, cc, i7, ah, bj, i8, i9, bk, ja, ea, jb int32
	var eb, jc, ec, jd, ed, bl, je, ee, ef, eg, jf, jg, jh, ji, jj, jk int32
	var eh, jl, jm, jn, ai, jo, bm, jp, cd, jq, jr, bn, js, jt, ju, Y int32
	var jv, ei, jw, ej, jx, jy, jz, bo, jA, ek, el, jB, jC, jD, jE, jF int32
	var em, jG, jH, Z, en, jI, jJ, jK, jL, jM, jN, jO, ce, jP, cf, jQ int32
	var jR, bp, jS, eo, jT, jU, cg, jV, jW, bq, jX, ep, jY, jZ, ch, j0 int32
	var j1, eq, er, es, j2, j3, j4, j5, j6, j7, et, j8, j9, ka, kb, kc int32
	var ci, kd, ke, kf, cj, kg, g, ck, kh, br, ki, kj, bs, kk, kl, km int32
	var bt, kn, eu, cl, ko, cm, kp, kq, kr, ks, kt, ev, ku, kv, F, ew int32
	var kw, kx, ky, kz, kA, kB, kC, cn, kD, ex, Q, co, kE, ey, kF, kG int32
	var kH, A, ez, cp, kI, kJ, eA, kK, kL, eB, bu, cq, kM, eC, eD, kN int32
	var kO, cr, kP, aj, bv, kQ, kR, bw, kS, eE, kT, eF, kU, eG, kV, eH int32
	var bx, kW, eI, eJ, eK, kX, kY, kZ, k0, k1, k2, eL, k3, k4, k5, ak int32
	var k6, cs, k7, k8, aL, eM, k9, ct, la, lb, lc, ld, le, eN, lf, lg int32
	var G, eO, lh, li, lj, lk, ll, lm, ln, cu, lo, eP, R, cv, lp, eQ int32
	var lq, lr, ls, B, eR, cw, lt, lu, eS, lv, lw, eT, by, cx, lx, eU int32
	var eV, ly, lz, cy, lA, al, bz, lB, lC, bA, lD, eW, lE, eX, lF, eY int32
	var lG, eZ, bB, lH, e0, e1, e2, lI, lJ, lK, lL, lM, lN, e3, lO, lP int32
	var lQ, am, lR, bC, lS, e4, aM, lT, lU, bD, lV, lW, lX, lY, lZ, l4 int32
	var e5, l5, l6, bE, e6, l7, l8, l9, ma, mb, mc, md, cz, me, mf, cA int32
	var mg, e7, e8, mh, mi, mj, mk, ml, aN, mm, mn, mo, mp, mq, cB, cC int32
	var cD, cE, e9, mr, ms, mt, mu, mv, mw, mx, fa, my, cF, fb, mz, fc int32
	var fd, cG, cH, mA, fe, bF, ff, mB, mC, fg, mD, mE, mF, mG, mH, mI int32
	var mJ, aO, mK, mL, mM, fh, mN, aP, mO, mP, fi, mQ, mR, fj, fk, mS int32
	var mT, mU, mV, mW, mX, fl, mY, mZ, m0, fm, m1, bG, m2, m3, m4, bH int32
	var m5, m6, m7, cI, m8, aa, bI, m9, an, fn, na, fo, nb, fp, fq, fr int32
	var fs, nc, ft, fu, aQ, bJ, aR, ao, nd, cJ, ne, nf, ng, fv, v, nh int32
	var h, i, j, k, l, n, o, ni, nj, nk, nl, nm, nn, S, no, np int32
	var nq int32
	var nr, ns, nt, nu float64
	T = 0
	fw = m.G1
	if fw == 2 {
		goto Y
	}
	bK = l0
	w = l1
	t = l2
	U = l3
	cK = T
	cL = T
	K = T
	cM = T
Z:
	fJ = m.G1
	if fJ == 2 {
		goto aa
	}
	e = T
ab:
	fQ = m.G1
	if fQ == 0 {
		goto ac
	}
	aS = cK
	aT = cL
	V = cM
ad:
	fS = m.G1
	if fS == 0 {
		goto ae
	}
	aU = bK
	bL = aT
af:
	fU = m.G1
	cR = 0
	if base.B2i32(fU == cR)|base.B2i32(e == cR) != 0 {
		goto ag
	}
ah:
	fW = m.G1
	if fW == 0 {
		goto ai
	}
	f = aU
	ab = bL
aj:
	fX = m.G1
	if fX != 0 {
		goto ak
	}
	aV = base.B2i32(w == 0)
al:
	fY = m.G1
	if fY == 0 {
		goto am
	}
	aW = aV
an:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 1) != 0 {
		goto ao
	}
	aX = w
ap:
	f3 = m.G1
	if f3 == 0 {
		goto aq
	}
	cW = ab
ar:
	p = aX
	aY = aW
	L = cW
j:
	f5 = m.G1
	if f5 != 0 {
		goto as
	}
	aZ = base.B2i32(t == 0)
at:
	f6 = m.G1
	if f6 == 0 {
		goto au
	}
	a0 = aZ
av:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 2) != 0 {
		goto aw
	}
	a1 = t
ax:
	gb = m.G1
	if gb == 0 {
		goto ay
	}
	cZ = L
az:
	q = a1
	a2 = a0
	W = cZ
k:
	gd = m.G1
	if gd != 0 {
		goto aA
	}
	a3 = base.B2i32(p == 0)
aB:
	ge = m.G1
	if ge == 0 {
		goto aC
	}
	x = a3
	ad = W
	a4 = K
aD:
	gh = m.G1
	if gh == 0 {
		goto aE
	}
	aq = ad
	ar = a4
aF:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 3) != 0 {
		goto aG
	}
	ay = x
aH:
	gZ = m.G1
	if gZ == 0 {
		goto aI
	}
	az = ay
	a8 = aq
	a9 = ar
x:
	g0 = m.G1
	if g0 == 0 {
		goto aJ
	}
	dp = az
aK:
	bT = dp
	bU = a8
	bV = a9
y:
	g1 = m.G1
	if g1 == 0 {
		goto aL
	}
	dq = p
aM:
	c = dq
	N = bT
	C = bU
	y = bV
c:
	g3 = m.G1
	if g3 != 0 {
		goto aN
	}
	ba = base.B2i32(q == 0)
aO:
	g4 = m.G1
	if g4 == 0 {
		goto aP
	}
	D = ba
	af = C
	X = y
aQ:
	g7 = m.G1
	if g7 == 0 {
		goto aR
	}
	aA = af
aS:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 4) != 0 {
		goto aT
	}
	aH = D
aU:
	hO = m.G1
	if hO == 0 {
		goto aV
	}
	aI = aH
	be = aA
z:
	hP = m.G1
	if hP == 0 {
		goto aW
	}
	dM = aI
aX:
	b3 = dM
	b4 = be
A:
	hQ = m.G1
	if hQ == 0 {
		goto aY
	}
	dN = q
aZ:
	r = dN
	O = b3
	H = b4
	d = X
d:
	hS = m.G1
	if hS != 0 {
		goto a0
	}
	bf = base.B2i32(c == 0)
a1:
	hT = m.G1
	if hT == 0 {
		goto a2
	}
	b6 = bf
a3:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(e == 5) != 0 {
		goto a4
	}
	bg = b6
a5:
	iw = m.G1
	if iw == 0 {
		goto a6
	}
	ag = bg
h:
	iy = m.G1
	if iy == 0 {
		goto a7
	}
	bh = ag
a8:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(e == 6) != 0 {
		goto a9
	}
	I = bh
ba:
	iD = m.G1
	if iD != 0 {
		goto bb
	}
	u = base.B2i32(r != 10)
bc:
	iE = m.G1
	if iE == 0 {
		goto bd
	}
	aK = r
be:
	iF = m.G1
	if aK != 0 {
		goto bf
	}
	d0 = 1
bg:
	if d0 == 0 {
		cd = aK
		goto B
	}
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(e == 7) != 0 {
		goto bh
	}
	bm = aK
bi:
	jp = m.G1
	if jp == 0 {
		goto bj
	}
	cd = bm
B:
	jq = m.G1
	if jq == 0 {
		goto bk
	}
	bn = cd
bl:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(e == 8) != 0 {
		goto bm
	}
	Y = bn
bn:
	jv = m.G1
	if Y != 0 {
		goto bo
	}
	ei = 1
bp:
	if ei == 0 {
		fq = f
		fr = Y
		fs = I
		goto bq
	}
	jw = m.G1
	if U != 0 {
		goto br
	}
	ej = 1
bs:
	if ej != 0 {
		goto bt
	}
	ci = I
bu:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(e == 11) != 0 {
		goto bv
	}
	cj = ci
bw:
	kg = m.G1
	if kg == 0 {
		v = cj
		goto b
	}
	g = Y
	ck = cj
bx:
	kh = m.G1
	if kh != 0 {
		goto by
	}
	br = base.B2i32(ck == 0)
bz:
	ki = m.G1
	if ki == 0 {
		goto bA
	}
	bs = br
bB:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(e == 12) != 0 {
		goto bC
	}
	bt = bs
bD:
	kn = m.G1
	if kn == 0 {
		goto bE
	}
	cl = bt
bF:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(e == 13) != 0 {
		goto bG
	}
	cs = cl
bH:
	k7 = m.G1
	k8 = m.G1
	if k8 != 0 {
		goto bI
	}
	aL = base.B2i32(cs == 0)
bJ:
	if aL != 0 {
		goto bK
	}
	eM = 1
bL:
	if eM != 0 {
		goto bM
	}
	aM = aL
bN:
	lT = m.G1
	if lT == 0 {
		goto bO
	}
	bD = f
bP:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(e == 15) != 0 {
		goto bQ
	}
	bG = bD
bR:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(e == 16) != 0 {
		goto bS
	}
	bH = bG
bT:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(e == 17) != 0 {
		goto bU
	}
	cI = aM
bV:
	m8 = m.G1
	if m8 == 0 {
		v = cI
		goto b
	}
	aa = bH
	bI = cI
l:
	m9 = m.G1
	if m9 == 0 {
		goto bW
	}
	fq = aa
	fr = g
	fs = bI
bq:
	nc = m.G1
	if nc == 0 {
		goto bX
	}
	ft = fr
	fu = fs
bY:
	aQ = fq
	bJ = c
	aR = ft
	ao = fu
m:
	nd = m.G1
	if nd == 0 {
		goto bZ
	}
	cJ = bJ
b0:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(e == 18) != 0 {
		goto b1
	}
	fv = ao
b2:
	v = fv
b:
	nh = m.G1
	if nh == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 32
	fA = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	fC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(J)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(J)+28))
	fI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bK = fB
	w = fI
	t = fC
	U = fD
	cK = fE
	cL = fF
	K = fG
	cM = fH
	goto Z
a:
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = o
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 4
	nn = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = V
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq + 32
	m.StepsLeft = b
	return 0
aa:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	e = fP
	goto ab
ac:
	fR = m.G0
	cN = fR - 16
	m.G0 = cN
	cO = 2
	aS = cO
	aT = base.B2i32(w == cO)
	V = cN
	goto ad
ae:
	if aT == 0 {
		goto b4
	}
	cQ = aT
b5:
	if U == 0 {
		v = aS
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, _consts[12]))
	aU = fT
	bL = cQ
	goto af
b4:
	cP = base.B2i32(t != 2)
	if t != 2 {
		f = bK
		ab = cP
		goto aj
	}
	cQ = cP
	goto b5
ag:
	cS = 0
	m.StepsLeft = b - 1
	Fn1016(m, aU, 16780207, cS)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		h = aU
		i = w
		j = t
		k = aS
		l = bL
		n = K
		o = cS
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aV = aS
	goto al
am:
	if aV != 0 {
		p = w
		aY = aV
		L = ab
		goto j
	}
	cT = w & 3
	if cT != 0 {
		p = w
		aY = cT
		L = ab
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	fZ = base.B2i32(cU&31 != 5)
	if cU&31 != 5 {
		p = w
		aY = fZ
		L = ab
		goto j
	}
	aW = 2
	goto an
ao:
	m.StepsLeft = b - 1
	f1 = Fn593(m, w, U)
	a = m.M
	b = m.StepsLeft
	cV = 1
	f2 = m.G1
	if f2 == cV {
		h = f
		i = w
		j = t
		k = aW
		l = ab
		n = K
		o = cV
		goto a
	}
	aX = f1
	goto ap
aq:
	f4 = base.B2i32(aX == 2)
	if aX == 2 {
		v = aW
		goto b
	}
	cW = f4
	goto ar
as:
	aZ = aY
	goto at
au:
	if aZ != 0 {
		q = t
		a2 = aZ
		W = L
		goto k
	}
	cX = t & 3
	if cX != 0 {
		q = t
		a2 = cX
		W = L
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	f7 = base.B2i32(cY&31 != 5)
	if cY&31 != 5 {
		q = t
		a2 = f7
		W = L
		goto k
	}
	a0 = 2
	goto av
aw:
	m.StepsLeft = b - 1
	f9 = Fn593(m, t, U)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		h = f
		i = p
		j = t
		k = a0
		l = L
		n = K
		o = 2
		goto a
	}
	a1 = f9
	goto ax
ay:
	gc = base.B2i32(a1 == 2)
	if a1 == 2 {
		v = a0
		goto b
	}
	cZ = gc
	goto az
aA:
	a3 = a2
	goto aB
aC:
	if a3 != 0 {
		c = p
		N = a3
		C = W
		y = K
		goto c
	}
	c0 = p & 3
	if c0 != 0 {
		c = p
		N = c0
		C = W
		y = K
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	gf = base.B2i32(c1&31 != 14)
	if c1&31 != 14 {
		c = p
		N = gf
		C = W
		y = K
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bM = 0
	bN = base.B2i32(ac == bM) | base.B2i32(ac&3 != bM)
	if bN == bM {
		goto b6
	}
b7:
	x = ac
	ad = bN
	a4 = ac & 1
	goto aD
b6:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	gg = base.B2i32(c2&31 == 4)
	if c2&31 == 4 {
		c = p
		N = ac
		C = bN
		y = gg
		goto c
	}
	goto b7
aE:
	if a4 != 0 {
		az = x
		a8 = ad
		a9 = a4
		goto x
	}
	gi = base.B2i32(x == 0)
	if x == 0 {
		ap = gi
		goto C
	}
	c3 = x & 2
	if c3 != 0 {
		ap = c3
		goto C
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	c5 = base.B2i32(c4&31 == 10)
	if c4&31 == 10 {
		az = x
		a8 = ad
		a9 = c5
		goto x
	}
	ap = c5
C:
	if ad != 0 {
		c9 = ad
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	bO = base.B2i32(c6&31 != 15)
	if c6&31 != 15 {
		c9 = bO
		goto D
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	c8 = base.B2i32(c7 == 1)
	if c7 == 1 {
		bT = c8
		bU = bO
		bV = ap
		goto y
	}
	c = p
	N = c8
	C = bO
	y = ap
	goto c
D:
	aq = c9
	ar = ap
	goto aF
aG:
	a5 = 0
	gk = m.G1
	if gk == 2 {
		goto b8
	}
	at = x
	au = 1
	da = a5
	db = a5
	dc = a5
b9:
	gv = m.G1
	if gv == 2 {
		goto ca
	}
	bP = a5
cb:
	gC = m.G1
	if gC == 0 {
		goto cc
	}
	a6 = da
	a7 = db
	av = dc
cd:
	gE = m.G1
	if a7 != 0 {
		goto ce
	}
	de = 1
cf:
	if de != 0 {
		goto cg
	}
	dj = a6
ch:
	gO = m.G1
	if gO == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	gY = m.G1
	if gY == 1 {
		h = f
		i = p
		j = q
		k = x
		l = aq
		n = ar
		o = 3
		goto a
	}
	ay = dn
	goto aH
b8:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 20
	gp = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(as)))
	gr = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(as)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(as)+16))
	gu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = gq
	au = gu
	da = gr
	db = gs
	dc = gt
	goto b9
F:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = dm
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = av
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 20
	dn = 0
	goto E
ca:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	bP = gB
	goto cb
cc:
	gD = m.G0
	dd = gD - 16
	m.G0 = dd
	a6 = 6
	a7 = base.B2i32(at == au)
	av = dd
	goto cd
ce:
	de = gE
	goto cf
cg:
	gF = m.G1
	df = 0
	if base.B2i32(gF == df)|base.B2i32(bP == df) != 0 {
		goto cj
	}
	aw = a6
ck:
	gI = m.G1
	if gI != 0 {
		goto cl
	}
	bQ = base.B2i32(aw != 10)
cm:
	gJ = m.G1
	if gJ == 0 {
		goto cn
	}
co:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(bP == 1) != 0 {
		goto cp
	}
	dg = aw
cq:
	bS = dg
cr:
	gN = m.G1
	if gN != 0 {
		goto cs
	}
	if bS&-3 != 0 {
		goto ct
	}
	dh = 0
cu:
	di = dh
cv:
	dj = di
	goto ch
cj:
	m.StepsLeft = b - 1
	gG = Fn4917(m, at, au)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		dk = a6
		dl = a7
		dm = 0
		goto F
	}
	aw = gG
	goto ck
cl:
	bQ = a7
	goto cm
cn:
	if bQ != 0 {
		bS = aw
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	goto co
cp:
	bR = 1
	m.StepsLeft = b - 1
	gL = Fn5050(m, at, 140, bR, av)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == bR {
		dk = aw
		dl = bQ
		dm = bR
		goto F
	}
	dg = gL
	goto cq
cs:
	di = bS
	goto cv
ct:
	dh = 6
	goto cu
ci:
	m.G0 = av + 16
	dn = dj
	goto E
aI:
	if ay != 0 {
		bT = ay
		bU = aq
		bV = ar
		goto y
	}
	c = p
	N = ay
	C = aq
	y = ar
	goto c
aJ:
	do = base.B2i32(az != 1)
	if az != 1 {
		c = p
		N = do
		C = a8
		y = a9
		goto c
	}
	dp = do
	goto aK
aL:
	g2 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	dq = g2
	goto aM
aN:
	ba = N
	goto aO
aP:
	if ba != 0 {
		r = q
		O = ba
		H = C
		d = y
		goto d
	}
	dr = q & 3
	if dr != 0 {
		r = q
		O = dr
		H = C
		d = y
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	g5 = base.B2i32(ds&31 != 14)
	if ds&31 != 14 {
		r = q
		O = g5
		H = C
		d = y
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bW = 0
	bX = base.B2i32(ae == bW) | base.B2i32(ae&3 != bW)
	if bX == bW {
		goto cw
	}
cx:
	D = ae
	af = bX
	X = ae & 1
	goto aQ
cw:
	g6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if g6&31 == 4 {
		r = q
		O = ae
		H = bX
		d = y
		goto d
	}
	goto cx
aR:
	if X != 0 {
		aI = D
		be = af
		goto z
	}
	if D == 0 {
		goto G
	}
	if D&2 != 0 {
		goto G
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if g8&31 == 10 {
		aI = D
		be = af
		goto z
	}
G:
	if af != 0 {
		dw = af
		goto H
	}
	dt = *(*int32)(unsafe.Add(a, uint32(D)))
	bY = base.B2i32(dt&31 != 15)
	if dt&31 != 15 {
		dw = bY
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(D+8)))
	dv = base.B2i32(du == 1)
	if du == 1 {
		b3 = dv
		b4 = bY
		goto A
	}
	r = q
	O = dv
	H = bY
	d = X
	goto d
H:
	aA = dw
	goto aS
aT:
	bb = 0
	ha = m.G1
	if ha == 2 {
		goto cy
	}
	aC = D
	aD = 1
	dx = bb
	dy = bb
	dz = bb
cz:
	hk = m.G1
	if hk == 2 {
		goto cA
	}
	bZ = bb
cB:
	hr = m.G1
	if hr == 0 {
		goto cC
	}
	bc = dx
	bd = dy
	aE = dz
cD:
	ht = m.G1
	if bd != 0 {
		goto cE
	}
	dB = 1
cF:
	if dB != 0 {
		goto cG
	}
	dG = bc
cH:
	hD = m.G1
	if hD == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	hN = m.G1
	if hN == 1 {
		h = f
		i = c
		j = q
		k = D
		l = aA
		n = X
		o = 4
		goto a
	}
	aH = dK
	goto aU
cy:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 20
	he = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(aB)))
	hg = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = hf
	aD = hj
	dx = hg
	dy = hh
	dz = hi
	goto cz
J:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = dJ
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = aE
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 20
	dK = 0
	goto I
cA:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	bZ = hq
	goto cB
cC:
	hs = m.G0
	dA = hs - 16
	m.G0 = dA
	bc = 6
	bd = base.B2i32(aC == aD)
	aE = dA
	goto cD
cE:
	dB = ht
	goto cF
cG:
	hu = m.G1
	dC = 0
	if base.B2i32(hu == dC)|base.B2i32(bZ == dC) != 0 {
		goto cJ
	}
	aF = bc
cK:
	hx = m.G1
	if hx != 0 {
		goto cL
	}
	b0 = base.B2i32(aF != 10)
cM:
	hy = m.G1
	if hy == 0 {
		goto cN
	}
cO:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(bZ == 1) != 0 {
		goto cP
	}
	dD = aF
cQ:
	b2 = dD
cR:
	hC = m.G1
	if hC != 0 {
		goto cS
	}
	if b2&-3 != 0 {
		goto cT
	}
	dE = 0
cU:
	dF = dE
cV:
	dG = dF
	goto cH
cJ:
	m.StepsLeft = b - 1
	hv = Fn4917(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		dH = bc
		dI = bd
		dJ = 0
		goto J
	}
	aF = hv
	goto cK
cL:
	b0 = bd
	goto cM
cN:
	if b0 != 0 {
		b2 = aF
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	goto cO
cP:
	b1 = 1
	m.StepsLeft = b - 1
	hA = Fn5050(m, aC, 140, b1, aE)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == b1 {
		dH = aF
		dI = b0
		dJ = b1
		goto J
	}
	dD = hA
	goto cQ
cS:
	dF = b2
	goto cV
cT:
	dE = 6
	goto cU
cI:
	m.G0 = aE + 16
	dK = dG
	goto I
aV:
	if aH != 0 {
		b3 = aH
		b4 = aA
		goto A
	}
	r = q
	O = aH
	H = aA
	d = X
	goto d
aW:
	dL = base.B2i32(aI != 1)
	if aI != 1 {
		r = q
		O = dL
		H = be
		d = X
		goto d
	}
	dM = dL
	goto aX
aY:
	hR = *(*int32)(unsafe.Add(a, uint32(q+8)))
	dN = hR
	goto aZ
a0:
	bf = O
	goto a1
a2:
	if bf != 0 {
		ag = bf
		goto h
	}
	dO = c & 3
	if dO != 0 {
		ag = dO
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	hU = base.B2i32(dP&31 != 14)
	if dP&31 != 14 {
		ag = hU
		goto h
	}
	if r == 10 {
		goto cW
	}
	hV = base.B2i32(r == 0)
	if r == 0 {
		b5 = hV
		goto K
	}
	dQ = r & 3
	if dQ != 0 {
		b5 = dQ
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	dS = base.B2i32(dR&31 == 4)
	if dR&31 == 4 {
		ag = dS
		goto h
	}
	b5 = dS
K:
	b6 = b5
	goto a3
cW:
	v = c
	goto b
a4:
	hX = m.G1
	if hX == 2 {
		goto cX
	}
	s = r
cY:
	h4 = m.G1
	if h4 == 2 {
		goto cZ
	}
	dT = 0
c0:
	ib = m.G1
	if ib == 0 {
		goto c1
	}
c2:
	ih = m.G1
	dW = 0
	if base.B2i32(ih == dW)|base.B2i32(dT == dW) != 0 {
		goto c3
	}
	dY = s
c4:
	ik = m.G1
	if ik == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iv = m.G1
	if iv == 1 {
		h = f
		i = c
		j = r
		k = b6
		l = H
		n = d
		o = 5
		goto a
	}
	bg = aJ
	goto a5
cX:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	s = h3
	goto cY
c6:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = 0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	dZ = 4
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + dZ
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = s
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + dZ
	aJ = 0
	goto i
cZ:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	dT = ia
	goto c0
c1:
	dU = 0
	dV = base.B2i32(s == dU) | base.B2i32(s&3 != dU)
	if dV != 0 {
		goto c7
	}
	ic = *(*int32)(unsafe.Add(a, uint32(s)))
	if ic&31 == 4 {
		nr = *(*float64)(unsafe.Add(a, uint32(s+8)))
		aJ = base.F64_eq(nr, float64(0))
		goto i
	}
c7:
	if s&1 == 0 {
		goto c8
	}
c9:
	aJ = base.B2i32(s == 1)
	goto i
n:
	if dV != 0 {
		goto L
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if ie&31 != 15 {
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(s+8)))
	aJ = base.B2i32(ig == 1)
	goto i
c8:
	if s == 0 {
		goto n
	}
	if s&2 != 0 {
		goto n
	}
	id = *(*int32)(unsafe.Add(a, uint32(s)))
	if id&31 != 10 {
		goto n
	}
	goto c9
L:
	goto c2
c3:
	dX = 1
	m.StepsLeft = b - 1
	ii = Fn2800(m, s, dX)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == dX {
		goto c6
	}
	dY = ii
	goto c4
c5:
	aJ = base.B2i32(dY != 0)
	goto i
a6:
	ix = base.B2i32(bg == 0)
	if bg == 0 {
		ag = ix
		goto h
	}
	v = c
	goto b
a7:
	iz = *(*int32)(unsafe.Add(a, _consts[11]))
	bh = iz
	goto a8
a9:
	m.StepsLeft = b - 1
	iB = Fn2825(m, c, bh)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		h = f
		i = c
		j = r
		k = bh
		l = H
		n = d
		o = 6
		goto a
	}
	I = iB
	goto ba
bb:
	u = H
	goto bc
bd:
	if u != 0 {
		g = r
		ck = I
		goto bx
	}
	aK = base.B2i32(I == 0)
	goto be
bf:
	d0 = iF
	goto bg
bh:
	b7 = 0
	iH = m.G1
	if iH == 2 {
		goto da
	}
	E = c
	d2 = b7
db:
	iO = m.G1
	if iO == 2 {
		goto dc
	}
	b8 = b7
dd:
	iV = m.G1
	if iV == 0 {
		goto de
	}
	P = d2
	b9 = b7
df:
	iW = m.G1
	if iW == 0 {
		goto dg
	}
	d4 = b9
dh:
	iX = m.G1
	if iX == 0 {
		goto di
	}
	bi = E
	cb = P
dj:
	i4 = m.G1
	d8 = 0
	if base.B2i32(i4 == d8)|base.B2i32(b8 == d8) != 0 {
		goto dk
	}
	cc = bi
dl:
	i7 = m.G1
	if i7 == 0 {
		goto dm
	}
	ah = cc
	bj = cb
o:
	i8 = m.G1
	if i8 == 0 {
		goto dn
	}
	bk = bj
do:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(b8 == 1) != 0 {
		goto dp
	}
	ec = ah
dq:
	jd = m.G1
	if jd != 0 {
		goto dr
	}
	ed = base.B2i32(ec != 0)
ds:
	bl = ed
p:
	je = m.G1
	if je == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jo = m.G1
	if jo == 1 {
		h = f
		i = c
		j = aK
		k = I
		l = u
		n = d
		o = 7
		goto a
	}
	bm = ai
	goto bi
da:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 8
	iL = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(d1)))
	iN = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	E = iM
	d2 = iN
	goto db
M:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = eg
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ee
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ef
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 8
	ai = 0
	goto e
dc:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	b8 = iU
	goto dd
de:
	d3 = 1
	P = d3
	b9 = E & d3
	goto df
dg:
	if b9 != 0 {
		bl = P
		goto p
	}
	d4 = base.B2i32(E == 0)
	goto dh
di:
	if d4 != 0 {
		ah = E
		bj = P
		goto o
	}
	if E&2 != 0 {
		ah = E
		bj = P
		goto o
	}
	iY = *(*int32)(unsafe.Add(a, uint32(E)))
	if iY&31 == 10 {
		bl = P
		goto p
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(E)))
	switch iZ&31 - 4 {
	case 0, 11:
		bl = P
		goto p
	default:
		ah = E
		bj = P
		goto o
	case 10:
	}
	z = *(*int32)(unsafe.Add(a, uint32(E+12)))
	d5 = 0
	ca = base.B2i32(z == d5) | base.B2i32(z&3 != d5)
	if ca != 0 {
		goto du
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if i0&31 == 4 {
		ns = *(*float64)(unsafe.Add(a, uint32(z+8)))
		ai = base.F64_eq(ns, float64(0))
		goto e
	}
du:
	if z&1 == 0 {
		goto dv
	}
dw:
	ai = base.B2i32(z == 1)
	goto e
q:
	if ca != 0 {
		d7 = ca
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	i2 = base.B2i32(d6&31 != 15)
	if d6&31 != 15 {
		d7 = i2
		goto N
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ai = base.B2i32(i3 == 1)
	goto e
dv:
	if z == 0 {
		goto q
	}
	if z&2 != 0 {
		goto q
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if i1&31 != 10 {
		goto q
	}
	goto dw
N:
	bi = z
	cb = d7
	goto dj
dk:
	d9 = 1
	m.StepsLeft = b - 1
	i5 = Fn2800(m, bi, d9)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == d9 {
		ee = bi
		ef = cb
		eg = 0
		goto M
	}
	cc = i5
	goto dl
dm:
	ai = base.B2i32(cc != 0)
	goto e
dn:
	i9 = *(*int32)(unsafe.Add(a, _consts[13]))
	bk = i9
	goto do
dp:
	ea = 0
	m.StepsLeft = b - 1
	jb = Fn5050(m, ah, bk, ea, ea)
	a = m.M
	b = m.StepsLeft
	eb = 1
	jc = m.G1
	if jc == eb {
		ee = ah
		ef = bk
		eg = eb
		goto M
	}
	ec = jb
	goto dq
dr:
	ed = bk
	goto ds
dt:
	ai = bl
	goto e
bj:
	if bm != 0 {
		cd = bm
		goto B
	}
	v = c
	goto b
bk:
	jr = *(*int32)(unsafe.Add(a, _consts[11]))
	bn = jr
	goto bl
bm:
	m.StepsLeft = b - 1
	jt = Fn2825(m, c, bn)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		h = f
		i = c
		j = bn
		k = I
		l = u
		n = d
		o = 8
		goto a
	}
	Y = jt
	goto bn
bo:
	ei = jv
	goto bp
br:
	ej = jw
	goto bs
bt:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(e == 9) != 0 {
		goto dx
	}
	bo = I
dy:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 10) != 0 {
		goto dz
	}
dA:
	kc = m.G1
	if kc == 0 {
		v = bo
		goto b
	}
	ci = bo
	goto bu
dx:
	m.StepsLeft = b - 1
	jy = Fn1160(m, 266, c, 0)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		h = f
		i = c
		j = Y
		k = I
		l = u
		n = d
		o = 9
		goto a
	}
	bo = jy
	goto dy
dz:
	ek = 2
	el = 0
	jB = m.G1
	if jB == ek {
		goto dB
	}
	Z = ek
	en = el
dC:
	jI = m.G1
	if jI == 2 {
		goto dD
	}
	ce = el
dE:
	jP = m.G1
	if jP != 0 {
		goto dF
	}
	cf = base.B2i32(Z == 2)
dG:
	jQ = m.G1
	if jQ == 0 {
		goto dH
	}
	bp = cf
dI:
	jS = m.G1
	eo = 0
	if base.B2i32(jS == eo)|base.B2i32(ce == eo) != 0 {
		goto dJ
	}
	cg = bp
dK:
	jV = m.G1
	if jV == 0 {
		goto dL
	}
	bq = Z
dM:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(ce == 1) != 0 {
		goto dN
	}
dO:
	jZ = m.G1
	if jZ == 0 {
		goto dP
	}
	ch = bq
O:
	j0 = m.G1
	if j0 == 0 {
		goto dQ
	}
P:
	kb = m.G1
	if kb == 1 {
		h = f
		i = c
		j = Y
		k = bo
		l = u
		n = d
		o = 10
		goto a
	}
	goto dA
dB:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 8
	jF = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(em)))
	jH = *(*int32)(unsafe.Add(a, uint32(em)+4))
	Z = jG
	en = jH
	goto dC
Q:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = es
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(et))) = eq
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = er
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 8
	goto P
dD:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	ce = jO
	goto dE
dF:
	cf = en
	goto dG
dH:
	if cf != 0 {
		ch = Z
		goto O
	}
	jR = *(*int32)(unsafe.Add(a, _consts[14]))
	bp = jR
	goto dI
dJ:
	m.StepsLeft = b - 1
	jT = Fn2825(m, Z, bp)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		eq = Z
		er = bp
		es = 0
		goto Q
	}
	cg = jT
	goto dK
dL:
	if cg != 0 {
		ch = Z
		goto O
	}
	jW = *(*int32)(unsafe.Add(a, _consts[12]))
	bq = jW
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn1016(m, bq, 16915236, 0)
	a = m.M
	b = m.StepsLeft
	ep = 1
	jY = m.G1
	if jY == ep {
		eq = bq
		er = cg
		es = ep
		goto Q
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	j1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(j1+60))) = ch
	goto P
bv:
	m.StepsLeft = b - 1
	ke = Fn2841(m, c, 14, 16780230, 16864089)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		h = f
		i = c
		j = Y
		k = ci
		l = u
		n = d
		o = 11
		goto a
	}
	cj = ke
	goto bw
by:
	br = ck
	goto bz
bA:
	if br != 0 {
		aa = f
		bI = br
		goto l
	}
	kj = *(*int32)(unsafe.Add(a, _consts[11]))
	bs = kj
	goto bB
bC:
	m.StepsLeft = b - 1
	kl = Fn2825(m, g, bs)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		h = f
		i = c
		j = g
		k = bs
		l = u
		n = d
		o = 12
		goto a
	}
	bt = kl
	goto bD
bE:
	eu = base.B2i32(bt == 0)
	if bt == 0 {
		aa = f
		bI = eu
		goto l
	}
	cl = eu
	goto bF
bG:
	cm = 0
	kp = m.G1
	if kp == 2 {
		goto dR
	}
	F = c
	ew = cm
dS:
	kw = m.G1
	if kw == 2 {
		goto dT
	}
	cn = cm
dU:
	kD = m.G1
	if kD == 0 {
		goto dV
	}
	Q = ew
	co = cm
dW:
	kE = m.G1
	if kE == 0 {
		goto dX
	}
	ey = co
dY:
	kF = m.G1
	if kF == 0 {
		goto dZ
	}
	bu = F
	cq = Q
d0:
	kM = m.G1
	eC = 0
	if base.B2i32(kM == eC)|base.B2i32(cn == eC) != 0 {
		goto d1
	}
	cr = bu
d2:
	kP = m.G1
	if kP == 0 {
		goto d3
	}
	aj = cr
	bv = cq
r:
	kQ = m.G1
	if kQ == 0 {
		goto d4
	}
	bw = bv
d5:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(cn == 1) != 0 {
		goto d6
	}
	eG = aj
d7:
	kV = m.G1
	if kV != 0 {
		goto d8
	}
	eH = base.B2i32(eG != 0)
d9:
	bx = eH
s:
	kW = m.G1
	if kW == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k6 = m.G1
	if k6 == 1 {
		h = f
		i = c
		j = g
		k = cl
		l = u
		n = d
		o = 13
		goto a
	}
	cs = ak
	goto bH
dR:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 8
	kt = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(ev)))
	kv = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	F = ku
	ew = kv
	goto dS
R:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = eK
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eI
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = eJ
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 8
	ak = 0
	goto f
dT:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	cn = kC
	goto dU
dV:
	ex = 1
	Q = ex
	co = F & ex
	goto dW
dX:
	if co != 0 {
		bx = Q
		goto s
	}
	ey = base.B2i32(F == 0)
	goto dY
dZ:
	if ey != 0 {
		aj = F
		bv = Q
		goto r
	}
	if F&2 != 0 {
		aj = F
		bv = Q
		goto r
	}
	kG = *(*int32)(unsafe.Add(a, uint32(F)))
	if kG&31 == 10 {
		bx = Q
		goto s
	}
	kH = *(*int32)(unsafe.Add(a, uint32(F)))
	switch kH&31 - 4 {
	case 0, 11:
		bx = Q
		goto s
	default:
		aj = F
		bv = Q
		goto r
	case 10:
	}
	A = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ez = 0
	cp = base.B2i32(A == ez) | base.B2i32(A&3 != ez)
	if cp != 0 {
		goto eb
	}
	kI = *(*int32)(unsafe.Add(a, uint32(A)))
	if kI&31 == 4 {
		nt = *(*float64)(unsafe.Add(a, uint32(A+8)))
		ak = base.F64_eq(nt, float64(0))
		goto f
	}
eb:
	if A&1 == 0 {
		goto ec
	}
ed:
	ak = base.B2i32(A == 1)
	goto f
t:
	if cp != 0 {
		eB = cp
		goto S
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	kK = base.B2i32(eA&31 != 15)
	if eA&31 != 15 {
		eB = kK
		goto S
	}
	kL = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ak = base.B2i32(kL == 1)
	goto f
ec:
	if A == 0 {
		goto t
	}
	if A&2 != 0 {
		goto t
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if kJ&31 != 10 {
		goto t
	}
	goto ed
S:
	bu = A
	cq = eB
	goto d0
d1:
	eD = 1
	m.StepsLeft = b - 1
	kN = Fn2800(m, bu, eD)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == eD {
		eI = bu
		eJ = cq
		eK = 0
		goto R
	}
	cr = kN
	goto d2
d3:
	ak = base.B2i32(cr != 0)
	goto f
d4:
	kR = *(*int32)(unsafe.Add(a, _consts[13]))
	bw = kR
	goto d5
d6:
	eE = 0
	m.StepsLeft = b - 1
	kT = Fn5050(m, aj, bw, eE, eE)
	a = m.M
	b = m.StepsLeft
	eF = 1
	kU = m.G1
	if kU == eF {
		eI = aj
		eJ = bw
		eK = eF
		goto R
	}
	eG = kT
	goto d7
d8:
	eH = bw
	goto d9
ea:
	ak = bx
	goto f
bI:
	aL = cs
	goto bJ
bK:
	eM = k7
	goto bL
bM:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(e == 14) != 0 {
		goto ee
	}
	bC = aL
ef:
	lS = m.G1
	if bC != 0 {
		goto eg
	}
	e4 = 1
eh:
	if e4 == 0 {
		aa = f
		bI = bC
		goto l
	}
	aM = bC
	goto bN
ee:
	ct = 0
	la = m.G1
	if la == 2 {
		goto ei
	}
	G = g
	eO = ct
ej:
	lh = m.G1
	if lh == 2 {
		goto ek
	}
	cu = ct
el:
	lo = m.G1
	if lo == 0 {
		goto em
	}
	R = eO
	cv = ct
en:
	lp = m.G1
	if lp == 0 {
		goto eo
	}
	eQ = cv
ep:
	lq = m.G1
	if lq == 0 {
		goto eq
	}
	by = G
	cx = R
er:
	lx = m.G1
	eU = 0
	if base.B2i32(lx == eU)|base.B2i32(cu == eU) != 0 {
		goto es
	}
	cy = by
et:
	lA = m.G1
	if lA == 0 {
		goto eu
	}
	al = cy
	bz = cx
u:
	lB = m.G1
	if lB == 0 {
		goto ev
	}
	bA = bz
ew:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(cu == 1) != 0 {
		goto ex
	}
	eY = al
ey:
	lG = m.G1
	if lG != 0 {
		goto ez
	}
	eZ = base.B2i32(eY != 0)
eA:
	bB = eZ
v:
	lH = m.G1
	if lH == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lR = m.G1
	if lR == 1 {
		h = f
		i = c
		j = g
		k = aL
		l = u
		n = d
		o = 14
		goto a
	}
	bC = am
	goto ef
ei:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 8
	le = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(eN)))
	lg = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	G = lf
	eO = lg
	goto ej
T:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = e2
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e0
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = e1
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 8
	am = 0
	goto g
ek:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	cu = ln
	goto el
em:
	eP = 1
	R = eP
	cv = G & eP
	goto en
eo:
	if cv != 0 {
		bB = R
		goto v
	}
	eQ = base.B2i32(G == 0)
	goto ep
eq:
	if eQ != 0 {
		al = G
		bz = R
		goto u
	}
	if G&2 != 0 {
		al = G
		bz = R
		goto u
	}
	lr = *(*int32)(unsafe.Add(a, uint32(G)))
	if lr&31 == 10 {
		bB = R
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, uint32(G)))
	switch ls&31 - 4 {
	case 0, 11:
		bB = R
		goto v
	default:
		al = G
		bz = R
		goto u
	case 10:
	}
	B = *(*int32)(unsafe.Add(a, uint32(G+12)))
	eR = 0
	cw = base.B2i32(B == eR) | base.B2i32(B&3 != eR)
	if cw != 0 {
		goto eC
	}
	lt = *(*int32)(unsafe.Add(a, uint32(B)))
	if lt&31 == 4 {
		nu = *(*float64)(unsafe.Add(a, uint32(B+8)))
		am = base.F64_eq(nu, float64(0))
		goto g
	}
eC:
	if B&1 == 0 {
		goto eD
	}
eE:
	am = base.B2i32(B == 1)
	goto g
w:
	if cw != 0 {
		eT = cw
		goto U
	}
	eS = *(*int32)(unsafe.Add(a, uint32(B)))
	lv = base.B2i32(eS&31 != 15)
	if eS&31 != 15 {
		eT = lv
		goto U
	}
	lw = *(*int32)(unsafe.Add(a, uint32(B+8)))
	am = base.B2i32(lw == 1)
	goto g
eD:
	if B == 0 {
		goto w
	}
	if B&2 != 0 {
		goto w
	}
	lu = *(*int32)(unsafe.Add(a, uint32(B)))
	if lu&31 != 10 {
		goto w
	}
	goto eE
U:
	by = B
	cx = eT
	goto er
es:
	eV = 1
	m.StepsLeft = b - 1
	ly = Fn2800(m, by, eV)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == eV {
		e0 = by
		e1 = cx
		e2 = 0
		goto T
	}
	cy = ly
	goto et
eu:
	am = base.B2i32(cy != 0)
	goto g
ev:
	lC = *(*int32)(unsafe.Add(a, _consts[13]))
	bA = lC
	goto ew
ex:
	eW = 0
	m.StepsLeft = b - 1
	lE = Fn5050(m, al, bA, eW, eW)
	a = m.M
	b = m.StepsLeft
	eX = 1
	lF = m.G1
	if lF == eX {
		e0 = al
		e1 = bA
		e2 = eX
		goto T
	}
	eY = lE
	goto ey
ez:
	eZ = bA
	goto eA
eB:
	am = bB
	goto g
eg:
	e4 = lS
	goto eh
bO:
	lU = *(*int32)(unsafe.Add(a, _consts[15]))
	bD = lU
	goto bP
bQ:
	lW = m.G1
	if lW == 2 {
		goto eF
	}
	bE = bD
	e6 = T
eG:
	l7 = m.G1
	if l7 == 2 {
		goto eH
	}
	cz = T
eI:
	me = m.G1
	if me == 0 {
		goto eJ
	}
	cA = e6
eK:
	mg = m.G1
	e7 = 0
	if base.B2i32(mg == e7)|base.B2i32(cz == e7) != 0 {
		goto eL
	}
	aP = bE
eM:
	mO = m.G1
	if mO == 0 {
		goto eN
	}
eO:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(cz == 1) != 0 {
		goto eP
	}
eQ:
	mR = m.G1
	if mR == 0 {
		fm = aP
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m1 = m.G1
	if m1 == 1 {
		h = bD
		i = c
		j = g
		k = aM
		l = u
		n = d
		o = 15
		goto a
	}
	bG = fm
	goto bR
eF:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 8
	l4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(e5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	bE = l5
	e6 = l6
	goto eG
W:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = fk
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fj
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = cA
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 8
	fm = 0
	goto V
eH:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	cz = md
	goto eI
eJ:
	mf = *(*int32)(unsafe.Add(a, _consts[6]))
	cA = mf
	goto eK
eL:
	e8 = 0
	mh = m.G1
	if mh == 2 {
		goto eR
	}
	cB = cA
	cC = bE
	cD = 14
	cE = 16
	e9 = e8
eS:
	mr = m.G1
	if mr == 2 {
		goto eT
	}
	fa = e8
eU:
	my = m.G1
	if my == 0 {
		goto eV
	}
	cG = cB
	cH = e9
eW:
	mA = m.G1
	fe = 0
	if base.B2i32(mA == fe)|base.B2i32(fa == fe) != 0 {
		goto eX
	}
	fg = cG
eY:
	mD = m.G1
	if mD == 0 {
		goto eZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	mN = m.G1
	if mN == 1 {
		fj = bE
		fk = 0
		goto W
	}
	aP = fh
	goto eM
eR:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 20
	ml = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(aN)))
	mn = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	cB = mm
	cC = mn
	cD = mo
	cE = mp
	e9 = mq
	goto eS
e0:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = bF
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cG
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = cH
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 20
	fh = 0
	goto X
eT:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 4
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	fa = mx
	goto eU
eV:
	cF = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	if cF != 0 {
		goto e1
	}
	fc = cF
	fd = 0
e2:
	cG = fc
	cH = fd
	goto eW
e1:
	fb = cF + 12
	mz = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = fb
	fd = mz
	goto e2
eX:
	bF = 0
	ff = 1
	m.StepsLeft = b - 1
	mB = Fn1438(m, cH, cC, cD, bF, bF, bF, ff, cE)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == ff {
		goto e0
	}
	fg = mB
	goto eY
eZ:
	fh = fg
	goto X
eN:
	*(*int64)(unsafe.Add(a, uint32(aP+8))) = 12884901889
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn4765(m, aP)
	a = m.M
	b = m.StepsLeft
	fi = 1
	mQ = m.G1
	if mQ == fi {
		fj = aP
		fk = fi
		goto W
	}
	goto eQ
bS:
	m.StepsLeft = b - 1
	m3 = Fn540(m, g, bG)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		h = bG
		i = c
		j = g
		k = aM
		l = u
		n = d
		o = 16
		goto a
	}
	bH = m3
	goto bT
bU:
	m.StepsLeft = b - 1
	m6 = Fn533(m, c, bH)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		h = bH
		i = c
		j = g
		k = aM
		l = u
		n = d
		o = 17
		goto a
	}
	cI = m6
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c
	an = 2
	fn = U | g&1
	if fn != 0 {
		aQ = aa
		bJ = fn
		aR = g
		ao = an
		goto m
	}
	if g == 0 {
		v = an
		goto b
	}
	if g&2 != 0 {
		v = an
		goto b
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)))
	fo = base.B2i32(na&31 != 10)
	if fo == 0 {
		aQ = aa
		bJ = fo
		aR = g
		ao = an
		goto m
	}
	nb = *(*int32)(unsafe.Add(a, uint32(g)))
	fp = nb&31 - 4
	switch fp {
	case 0, 11:
		aQ = aa
		bJ = fp
		aR = g
		ao = an
		goto m
	default:
		v = an
		goto b
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = c
	ft = 2
	fu = 1
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aR
	cJ = V + 8
	goto b0
b1:
	m.StepsLeft = b - 1
	nf = Fn559(m, ao, cJ, aQ)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		h = aQ
		i = cJ
		j = aR
		k = ao
		l = u
		n = d
		o = 18
		goto a
	}
	fv = nf
	goto b2
b3:
	m.G0 = V + 16
	m.StepsLeft = b
	return v
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, gg, gh, gi, gj, gk, A, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, x, aK, T, an, c9, bL, H, y, I, da, J, v int32
	var L, gz, gA, gB, gC, gD, gE, gF, d, gG, db, aL, c, af, gH, dc int32
	var dd, gI, gJ, gK, gL, gM, de, gN, gO, U, df, gP, gQ, gR, gS, gT int32
	var gU, gV, dg, gW, gX, bM, gY, gZ, bN, g0, dh, di, g1, g2, dj, dk int32
	var g3, g4, g5, g6, g7, g8, g9, dl, ha, hb, hc, dm, hd, u, he, aM int32
	var hf, bO, hg, dn, hh, hi, aN, hj, do, bP, bQ, hk, hl, dp, hm, ag int32
	var hn, dq, dr, ao, aO, ho, bR, hp, hq, hr, hs, ht, ap, hu, hv, hw int32
	var hx, hy, aP, bS, bT, bU, bV, hz, hA, hB, hC, hD, hE, hF, hG, ds int32
	var dt, hH, hI, du, hJ, hK, hL, hM, hN, hO, hP, aq, hQ, hR, hS, dv int32
	var hT, bW, hU, aQ, hV, bX, hW, hX, hY, hZ, h0, dw, h1, h2, aR, dx int32
	var h3, h4, h5, h6, h7, h8, h9, dy, ia, dz, V, dA, ib, ic, id, dB int32
	var ie, ig, bY, ih, dC, ii, ij, ik, il, im, in, io, dD, ip, iq, ir int32
	var dE, is, dF, it, iu, dG, aS, bZ, aT, iv, iw, ix, aU, iy, dH, iz int32
	var aV, iA, dI, iB, iC, iD, iE, iF, dJ, iG, iH, W, dK, iI, iJ, iK int32
	var iL, iM, iN, iO, dL, iP, iQ, b0, iR, iS, b1, iT, dM, dN, iU, iV int32
	var dO, dP, iW, iX, iY, iZ, i0, i1, i2, dQ, i3, i4, i5, dR, i6, b2 int32
	var i7, dS, b3, aW, i8, ar, i9, dT, ja, jb, jc, jd, je, dU, jf, jg int32
	var aX, dV, jh, aY, ji, jj, jk, jl, jm, jn, jo, jp, dW, jq, jr, b4 int32
	var js, dX, jt, ju, b5, jv, jw, jx, jy, jz, jA, dY, jB, jC, jD, dZ int32
	var jE, q, jF, jG, jH, jI, d0, N, as, jJ, d1, jK, jL, jM, jN, jO int32
	var d2, jP, jQ, aZ, d3, jR, a0, jS, jT, jU, jV, jW, jX, jY, jZ, d4 int32
	var j0, j1, b6, j2, d5, j3, j4, b7, j5, j6, j7, j8, j9, ka, d6, kb int32
	var kc, kd, d7, ke, d8, kf, d9, ea, a1, kg, eb, ec, at, ed, b8, au int32
	var av, t, b9, kh, ee, a2, O, aw, ki, ef, eg, kj, kk, kl, eh, D int32
	var ah, ca, km, ei, kn, ko, kp, kq, kr, ej, ks, kt, a3, ek, ku, a4 int32
	var kv, kw, kx, ky, kz, kA, kB, kC, el, kD, kE, cb, kF, em, kG, kH int32
	var cc, kI, kJ, kK, kL, kM, kN, en, kO, kP, kQ, eo, kR, ep, kS, cd int32
	var kT, a5, ce, eq, er, es, cf, X, a6, a7, et, eu, ev, ew, ex, ey int32
	var cg, ch, ci, ax, a8, Y, kU, a9, kV, kW, kX, kY, kZ, cj, k0, k1 int32
	var k2, ez, eA, ck, k3, k4, k5, k6, k7, k8, k9, ba, la, eB, eC, cl int32
	var ay, lb, eD, eE, lc, ld, az, le, bb, lf, lg, eF, lh, aA, li, lj int32
	var lk, ll, eG, lm, cm, cn, co, ln, lo, lp, lq, lr, ls, cp, lt, lu int32
	var lv, eH, lw, E, lx, eI, eJ, ly, lz, lA, eK, F, cq, P, lB, eL int32
	var lC, lD, lE, lF, lG, eM, lH, lI, bc, eN, lJ, bd, lK, lL, lM, lN int32
	var lO, lP, lQ, lR, eO, lS, lT, cr, lU, eP, lV, lW, cs, lX, lY, lZ int32
	var l4, l5, l6, eQ, l7, l8, l9, eR, ma, eS, mb, ct, be, cu, eT, eU int32
	var cv, eV, cw, eW, eX, eY, eZ, e0, mc, md, e1, e2, e3, ai, Z, aa int32
	var ab, aj, w, r, ak, me, bf, mf, e4, mg, mh, mi, mj, mk, cx, ml int32
	var mm, mn, bg, cy, bh, mo, mp, mq, mr, ms, mt, mu, cz, mv, e5, mw int32
	var mx, bi, my, e6, mz, mA, e7, e8, mB, mC, mD, mE, mF, mG, cA, mH int32
	var mI, mJ, e9, mK, al, mL, fa, mM, mN, aB, cB, fb, bj, cC, s, cD int32
	var z, mO, fc, fd, cE, bk, Q, mP, mQ, bl, mR, am, fe, mS, ff, aC int32
	var mT, mU, mV, mW, cF, mX, fg, fh, cG, cH, aD, mY, fi, fj, cI, bm int32
	var R, K, mZ, bn, m0, fk, m1, bo, bp, m2, m3, fl, bq, m4, m5, fm int32
	var br, m6, m7, aE, m8, aF, m9, na, nb, nc, nd, cJ, ne, nf, ng, fn int32
	var fo, fp, nh, ni, nj, nk, nl, nm, nn, fq, no, np, cK, cL, fr, cM int32
	var cN, aG, fs, nq, bs, nr, ft, ns, nt, cO, nu, fu, fv, fw, fx, fy int32
	var fz, nv, nw, nx, ny, nz, nA, nB, cP, nC, nD, nE, fA, nF, bt, nG int32
	var nH, nI, fB, cQ, cR, nJ, cS, nK, nL, nM, nN, nO, fC, nP, nQ, fD int32
	var fE, nR, nS, nT, nU, nV, nW, nX, fF, nY, nZ, n0, bu, cT, n1, fG int32
	var n2, n3, cU, n4, n5, n6, n7, n8, n9, oa, fH, ob, oc, od, fI, oe int32
	var S, of, bv, og, bw, bx, by, oh, oi, oj, cV, ok, fJ, fK, cW, ac int32
	var ol, bz, om, bA, bB, bC, on, oo, op, cX, oq, fL, fM, fN, fO, or int32
	var bD, ad, ae, os, fP, ot, ou, cY, ov, ow, bE, B, ox, fQ, oy, fR int32
	var oz, oA, oB, oC, oD, fS, oE, oF, bF, fT, oG, bG, oH, oI, oJ, oK int32
	var oL, oM, oN, oO, fU, oP, oQ, cZ, oR, fV, oS, oT, c0, oU, oV, oW int32
	var oX, oY, oZ, fW, o0, o1, o2, fX, o3, bH, o4, o5, c1, o6, o7, o8 int32
	var aH, o9, pa, fY, fZ, pb, pc, pd, pe, pf, pg, f0, ph, pi, aI, aJ int32
	var pj, pk, pl, pm, pn, po, pp, c2, pq, f1, pr, f2, f3, ps, pt, f4 int32
	var pu, c3, pv, pw, c4, px, py, f5, pz, pA, f6, f7, f8, pB, pC, pD int32
	var pE, pF, pG, f9, pH, pI, pJ, pK, pL, pM, ga, pN, pO, pP, pQ, pR int32
	var c5, pS, pT, pU, bI, c6, c7, pV, pW, pX, pY, pZ, p0, p1, p2, gb int32
	var gc, p3, p4, gd, p5, p6, p7, p8, p9, qa, qb, c8, qc, qd, qe, ge int32
	var qf, gf, bJ, qg, bK, qh, e, f, g, h, i, j, k, l, n, o int32
	var p, qi, qj, qk, ql, qm, qn, C, qo, qp, qq int32
	_ = py
	G = 0
	gg = m.G1
	if gg == 2 {
		goto G
	}
	x = l0
	aK = l1
	T = l2
	an = l3
	c9 = G
	bL = G
	H = G
	y = G
	I = G
	da = G
	J = G
	v = G
	L = G
H:
	gz = m.G1
	if gz == 2 {
		goto I
	}
	d = G
J:
	gG = m.G1
	if gG == 0 {
		goto K
	}
	c = c9
	af = da
L:
	gH = m.G1
	dc = 0
	if base.B2i32(gH == dc)|base.B2i32(d == dc) != 0 {
		goto M
	}
	u = bL
N:
	he = m.G1
	if he == 0 {
		goto O
	}
	aM = aK
P:
	hf = m.G1
	if hf == 0 {
		goto Q
	}
	bO = aM
R:
	hg = m.G1
	if hg == 0 {
		goto S
	}
	aN = bO
T:
	hj = m.G1
	if aN != 0 {
		goto U
	}
	do = 1
V:
	if do != 0 {
		goto W
	}
	ao = aN
	aO = af
X:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(d == 2) != 0 {
		goto Y
	}
	bW = x
Z:
	hU = m.G1
	if hU == 0 {
		goto aa
	}
	aQ = bW
ab:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	dF = aQ
ad:
	it = m.G1
	if it == 0 {
		goto ae
	}
	dG = dF
af:
	aS = dG
	bZ = ao
	aT = aO
ag:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(d == 4) != 0 {
		goto ah
	}
	aU = bZ
ai:
	iy = m.G1
	if iy == 0 {
		goto aj
	}
	aV = aS
ak:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 5) != 0 {
		goto al
	}
	b2 = aV
am:
	i7 = m.G1
	if i7 == 0 {
		goto an
	}
ao:
	dS = b2
	b3 = aU
	aW = aT
ap:
	i8 = m.G1
	if i8 != 0 {
		goto aq
	}
	ar = u + 12
ar:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(d == 6) != 0 {
		goto as
	}
	q = L
at:
	jF = m.G1
	if jF == 0 {
		goto au
	}
	N = ar
	as = b3
av:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
	d8 = aW
ax:
	kf = m.G1
	if kf == 0 {
		goto ay
	}
	b8 = as
	au = H
	av = I
	t = d8
	b9 = J
az:
	kh = m.G1
	if kh == 0 {
		goto aA
	}
	a2 = N
	O = b8
	aw = b9
aB:
	ki = m.G1
	if ki == 0 {
		goto aC
	}
	D = a2
	ah = u
	ca = au
aD:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(d == 8) != 0 {
		goto aE
	}
	ep = O
aF:
	kS = m.G1
	if kS == 0 {
		goto aG
	}
	eu = ep
	ev = ah
	ew = ca
	ex = av
	ey = aw
aH:
	cg = D
	ch = eu
	ci = ev
	ax = ew
	a8 = ex
	Y = ey
aI:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(d == 9) != 0 {
		goto aJ
	}
	E = ci
aK:
	lx = m.G1
	if lx == 0 {
		goto aL
	}
	F = cg
	cq = ch
	P = y
aM:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(d == 10) != 0 {
		goto aN
	}
	eS = cq
aO:
	mb = m.G1
	if mb == 0 {
		goto aP
	}
	eV = F
	cw = eS
	eW = E
	eX = ax
	eY = P
	eZ = a8
	e0 = Y
aQ:
	mc = m.G1
	if mc == 0 {
		goto aR
	}
	e1 = eW
	e2 = eZ
	e3 = e0
aS:
	ai = eV
	Z = cw
	aa = e1
	ab = eX
	aj = eY
	w = e2
	r = e3
	ak = v
b:
	me = m.G1
	if me != 0 {
		goto aT
	}
	bf = Z - ai
aU:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(d == 11) != 0 {
		goto aV
	}
	al = Z
aW:
	mL = m.G1
	if mL == 0 {
		goto aX
	}
	bj = bf
	cC = al
	s = aa
	cD = aj
	z = ak
aY:
	mO = m.G1
	if bj != 0 {
		goto aZ
	}
	fc = 1
a0:
	if fc == 0 {
		cI = bj
		bm = cC
		R = ab
		K = cD
		goto g
	}
	fd = bj
	cE = cC
	bk = ab
	Q = cD
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = m.G1
	if mP == 0 {
		goto a2
	}
	bl = fd
a3:
	mR = m.G1
	if mR|bl == 0 {
		goto a4
	}
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 12) != 0 {
		goto a5
	}
	cF = bl
a6:
	mX = m.G1
	if mX != 0 {
		goto a7
	}
	fg = cF + Q
a8:
	fh = cF
	cG = cE
	cH = bk
	aD = fg
a9:
	mY = m.G1
	if mY == 0 {
		goto ba
	}
	fj = fh
bb:
	cI = fj
	bm = cG
	R = cH
	K = aD
g:
	mZ = m.G1
	if mZ != 0 {
		goto bc
	}
	bn = base.B2i32(uint32(s) <= uint32(K))
bd:
	m0 = m.G1
	if m0 == 0 {
		goto be
	}
	bo = bn
	bp = bm
bf:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(d == 13) != 0 {
		goto bg
	}
bh:
	fl = bo
	bq = bp
bi:
	m4 = m.G1
	if m4 == 0 {
		goto bj
	}
	br = fl
bk:
	m6 = m.G1
	if m6 == 0 {
		goto bl
	}
	aE = br
bm:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(d == 14) != 0 {
		goto bn
	}
	bt = bq
bo:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(d == 15) != 0 {
		goto bp
	}
	fB = aE
bq:
	cQ = fB
	cR = bt
br:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(d == 16) != 0 {
		goto bs
	}
	S = cQ
bt:
	of = m.G1
	if of != 0 {
		goto bu
	}
	bv = base.B2i32(w == 0)
bv:
	og = m.G1
	if og == 0 {
		goto bw
	}
	bw = bv
	bx = R
	by = K
bx:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(d == 17) != 0 {
		goto by
	}
	cV = bx
bz:
	ok = m.G1
	if cV != 0 {
		goto bA
	}
	fJ = 1
bB:
	if fJ == 0 {
		bK = bw
		goto c
	}
	fK = bw
	cW = cV
	ac = by
bC:
	ol = m.G1
	if ol != 0 {
		goto bD
	}
	bz = base.B2i32(r == 0)
bE:
	om = m.G1
	if om == 0 {
		goto bF
	}
	bA = bz
	bB = cW
	bC = w
bG:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(d == 18) != 0 {
		goto bH
	}
	cX = bB
bI:
	oq = m.G1
	if cX != 0 {
		goto bJ
	}
	fL = 1
bK:
	if fL == 0 {
		bK = bA
		goto c
	}
	fM = bA
	fN = cX
	fO = bC
bL:
	or = m.G1
	if or == 0 {
		goto bM
	}
	bD = fM
	ad = fN
	ae = fO
bN:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(d == 19) != 0 {
		goto bO
	}
	cY = S
bP:
	ov = m.G1
	if ov == 0 {
		goto bQ
	}
	bE = cY
	B = bD
bR:
	ox = m.G1
	if bE != 0 {
		goto bS
	}
	fQ = 1
bT:
	if fQ == 0 {
		bJ = B
		goto d
	}
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(d == 20) != 0 {
		goto bU
	}
	bH = bE
bV:
	o4 = m.G1
	if o4 == 0 {
		goto bW
	}
	c1 = bH
bX:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(d == 21) != 0 {
		goto bY
	}
	aH = c1
bZ:
	o9 = m.G1
	pa = m.G1
	if pa != 0 {
		goto b0
	}
	fY = base.B2i32(aH == 0)
b1:
	if fY != 0 {
		goto b2
	}
	fZ = 1
b3:
	if fZ != 0 {
		goto b4
	}
b5:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(d == 23) != 0 {
		goto b6
	}
	gf = B
b7:
	bJ = gf
d:
	qg = m.G1
	if qg == 0 {
		goto b8
	}
b9:
	bK = bJ
c:
	qh = m.G1
	if qh == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 52
	gk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(A)))
	gm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(A)+24))
	gs = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(A)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(A)+36))
	gv = *(*int32)(unsafe.Add(a, uint32(A)+40))
	gw = *(*int32)(unsafe.Add(a, uint32(A)+44))
	gx = *(*int32)(unsafe.Add(a, uint32(A)+48))
	gy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	x = gl
	aK = gy
	T = gm
	an = gn
	c9 = gp
	bL = gq
	H = gr
	y = gt
	I = gs
	da = gu
	J = gv
	v = gw
	L = gx
	goto H
a:
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = p
	qk = m.G2
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = qm + 4
	qn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = o
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq + 52
	m.StepsLeft = b
	return 0
I:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	d = gF
	goto J
K:
	db = m.G0
	aL = db - 32
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = 2
	c = aL
	af = db
	goto L
M:
	dd = 0
	gI = m.G1
	if gI == 2 {
		goto cb
	}
	U = aK
	df = dd
cc:
	gP = m.G1
	if gP == 2 {
		goto cd
	}
	dg = dd
ce:
	gW = m.G1
	if gW == 0 {
		goto cf
	}
	bM = df
cg:
	gY = m.G1
	if gY == 0 {
		goto ch
	}
	bN = bM
ci:
	g0 = m.G1
	dh = 0
	if base.B2i32(g0 == dh)|base.B2i32(dg == dh) != 0 {
		goto cj
	}
	dj = U
ck:
	dk = dj
cl:
	g3 = m.G1
	if g3 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hd = m.G1
	if hd == 1 {
		e = x
		f = aK
		g = bL
		h = H
		i = y
		j = I
		k = af
		l = J
		n = v
		o = L
		p = 0
		goto a
	}
	u = dm
	goto N
cb:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 8
	gM = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(de)))
	gO = *(*int32)(unsafe.Add(a, uint32(de)+4))
	U = gN
	df = gO
	goto cc
cn:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = U
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = bN
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 8
	dm = 0
	goto h
cd:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	dg = gV
	goto ce
cf:
	gX = *(*int32)(unsafe.Add(a, uint32(U)))
	bM = base.B2i32(gX&51200 == 2048)
	goto cg
ch:
	if bM != 0 {
		dk = U
		goto cl
	}
	m.StepsLeft = b - 1
	gZ = Fn2806(m, U)
	a = m.M
	b = m.StepsLeft
	bN = gZ
	goto ci
cj:
	di = 1
	m.StepsLeft = b - 1
	g1 = Fn3985(m, bN, U, di)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == di {
		goto cn
	}
	dj = g1
	goto ck
cm:
	dm = dk
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	aM = base.B2i32(x == 2)
	goto P
Q:
	if aM != 0 {
		dS = x
		b3 = aM
		aW = af
		goto ap
	}
	bO = base.B2i32(x == 0)
	goto R
S:
	if bO != 0 {
		goto i
	}
	if x&3 != 0 {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	hh = base.B2i32(dn&31 == 5)
	if dn&31 == 5 {
		aS = x
		bZ = hh
		aT = af
		goto ag
	}
i:
	hi = *(*int32)(unsafe.Add(a, _consts[16]))
	aN = hi
	goto T
U:
	do = hj
	goto V
W:
	bP = aN
	bQ = af
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(d == 1) != 0 {
		goto cp
	}
	ag = bP
cq:
	hn = m.G1
	if hn == 0 {
		goto cr
	}
	dr = bQ
cs:
	ao = ag
	aO = dr
	goto X
cp:
	m.StepsLeft = b - 1
	hl = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	dp = 1
	hm = m.G1
	if hm == dp {
		e = x
		f = bP
		g = u
		h = H
		i = y
		j = I
		k = bQ
		l = J
		n = v
		o = L
		p = dp
		goto a
	}
	ag = hl
	goto cq
cr:
	*(*int32)(unsafe.Add(a, _consts[16])) = ag
	dq = base.B2i32(ag == 0)
	if ag == 0 {
		bP = ag
		bQ = dq
		goto co
	}
	dr = dq
	goto cs
Y:
	bR = 0
	hp = m.G1
	if hp == 2 {
		goto ct
	}
	aP = x
	bS = ao
	bT = bR
	bU = bR
	bV = x
cu:
	hz = m.G1
	hA = m.G1
	if hA == 2 {
		goto cv
	}
	ds = bR
cw:
	if base.B2i32(hz == 0)|base.B2i32(ds == 0) != 0 {
		goto cx
	}
	du = aP
cy:
	hJ = m.G1
	if hJ == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hT = m.G1
	if hT == 1 {
		e = x
		f = ao
		g = u
		h = H
		i = y
		j = I
		k = aO
		l = J
		n = v
		o = L
		p = 2
		goto a
	}
	bW = dv
	goto Z
ct:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 20
	ht = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	hv = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aP = hu
	bS = hv
	bT = hw
	bU = hx
	bV = hy
	goto cu
cA:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = dt
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bV
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 20
	dv = 0
	goto j
cv:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	ds = hG
	goto cw
cx:
	dt = 0
	m.StepsLeft = b - 1
	hH = Fn4928(m, aP, bS, bT, bU, bV, dt)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		goto cA
	}
	du = hH
	goto cy
cz:
	dv = du
	goto j
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bW
	aQ = c + 28
	goto ab
ac:
	bX = 0
	hW = m.G1
	if hW == 2 {
		goto cB
	}
	aR = aQ
	dx = bX
cC:
	h3 = m.G1
	if h3 == 2 {
		goto cD
	}
	dy = bX
cE:
	ia = m.G1
	if ia == 0 {
		goto cF
	}
	V = dx
	dA = bX
cG:
	ib = m.G1
	if ib == 0 {
		goto cH
	}
cI:
	id = m.G1
	dB = 0
	if base.B2i32(id == dB)|base.B2i32(dy == dB) != 0 {
		goto cJ
	}
	bY = V
cK:
	ih = m.G1
	if ih == 0 {
		goto cL
	}
cM:
	dC = bY
cN:
	ii = m.G1
	if ii == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	is = m.G1
	if is == 1 {
		e = aQ
		f = ao
		g = u
		h = H
		i = y
		j = I
		k = aO
		l = J
		n = v
		o = L
		p = 3
		goto a
	}
	dF = dE
	goto ad
cB:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 8
	h0 = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(dw)))
	h2 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	aR = h1
	dx = h2
	goto cC
cP:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aR
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = V
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 8
	dE = 0
	goto k
cD:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	dy = h9
	goto cE
cF:
	dz = *(*int32)(unsafe.Add(a, uint32(aR)))
	V = dz
	dA = base.B2i32(dz == 0)
	goto cG
cH:
	if dA != 0 {
		goto l
	}
	if V&3 != 0 {
		goto l
	}
	ic = *(*int32)(unsafe.Add(a, uint32(V)))
	if ic&31 == 5 {
		dC = V
		goto cN
	}
l:
	goto cI
cJ:
	m.StepsLeft = b - 1
	ie = Fn2845(m, V, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cP
	}
	bY = ie
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY
	goto cM
cO:
	dE = dC
	goto k
ae:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dG = iu
	goto af
ah:
	m.StepsLeft = b - 1
	iw = Fn1278(m, aS)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		e = aS
		f = bZ
		g = u
		h = H
		i = y
		j = I
		k = aT
		l = J
		n = v
		o = L
		p = 4
		goto a
	}
	aU = iw
	goto ai
aj:
	dH = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dH
	*(*int32)(unsafe.Add(a, uint32(dH))) = aU
	iz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = iz
	goto ak
al:
	dI = 0
	iB = m.G1
	if iB == 2 {
		goto cQ
	}
	W = aV
	dK = dI
cR:
	iI = m.G1
	if iI == 2 {
		goto cS
	}
	dL = dI
cT:
	iP = m.G1
	if iP == 0 {
		goto cU
	}
	b0 = dK
cV:
	iR = m.G1
	if iR == 0 {
		goto cW
	}
	b1 = b0
cX:
	iT = m.G1
	dM = 0
	if base.B2i32(iT == dM)|base.B2i32(dL == dM) != 0 {
		goto cY
	}
	dO = W
cZ:
	dP = dO
c0:
	iW = m.G1
	if iW == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i6 = m.G1
	if i6 == 1 {
		e = aV
		f = aU
		g = u
		h = H
		i = y
		j = I
		k = aT
		l = J
		n = v
		o = L
		p = 5
		goto a
	}
	b2 = dR
	goto am
cQ:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 8
	iF = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(dJ)))
	iH = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	W = iG
	dK = iH
	goto cR
c2:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = 0
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = W
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = b1
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 8
	dR = 0
	goto m
cS:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	dL = iO
	goto cT
cU:
	iQ = *(*int32)(unsafe.Add(a, uint32(W)))
	b0 = base.B2i32(iQ&51200 == 2048)
	goto cV
cW:
	if b0 != 0 {
		dP = W
		goto c0
	}
	m.StepsLeft = b - 1
	iS = Fn2806(m, W)
	a = m.M
	b = m.StepsLeft
	b1 = iS
	goto cX
cY:
	dN = 1
	m.StepsLeft = b - 1
	iU = Fn3985(m, b1, W, dN)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == dN {
		goto c2
	}
	dO = iU
	goto cZ
c1:
	dR = dP
	goto m
an:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b2
	goto ao
aq:
	ar = dS
	goto ar
as:
	dT = 0
	ja = m.G1
	if ja == 2 {
		goto c3
	}
	aX = u
	dV = dT
c4:
	jh = m.G1
	if jh != 0 {
		goto c5
	}
	aY = 0
c6:
	ji = m.G1
	jj = m.G1
	if jj == 2 {
		goto c7
	}
	dW = dT
c8:
	if base.B2i32(ji == 0)|base.B2i32(dW == 0) != 0 {
		goto c9
	}
	b4 = aX
da:
	js = m.G1
	if js == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jE = m.G1
	if jE == 1 {
		e = ar
		f = b3
		g = u
		h = H
		i = y
		j = I
		k = aW
		l = J
		n = v
		o = L
		p = 6
		goto a
	}
	q = dZ
	goto at
dc:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = 0
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aX
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = aY
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 8
	dZ = 0
	goto n
c3:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 8
	je = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(dU)))
	jg = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	aX = jf
	dV = jg
	goto c4
c5:
	aY = dV
	goto c6
c7:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	dW = jp
	goto c8
c9:
	m.StepsLeft = b - 1
	jq = Fn604(m, aX)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		goto dc
	}
	b4 = jq
	goto da
db:
	if b4 < 0 {
		b5 = aY
		goto o
	}
	dX = b4 & 16777215
	jt = *(*int32)(unsafe.Add(a, _consts[17]))
	if jt <= dX {
		b5 = aY
		goto o
	}
	ju = *(*int32)(unsafe.Add(a, uint32(dX*12)+uint32(_consts[18])))
	b5 = ju
o:
	dZ = b5
	goto n
au:
	jG = *(*int32)(unsafe.Add(a, uint32(u+8)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if jH&32 != 0 {
		goto dd
	}
	d0 = ar
de:
	N = d0
	as = jG
	goto av
dd:
	jI = *(*int32)(unsafe.Add(a, uint32(ar)))
	d0 = jI
	goto de
aw:
	d1 = 0
	jK = m.G1
	if jK == 2 {
		goto df
	}
	aZ = u
	d3 = d1
dg:
	jR = m.G1
	if jR != 0 {
		goto dh
	}
	a0 = 0
di:
	jS = m.G1
	jT = m.G1
	if jT == 2 {
		goto dj
	}
	d4 = d1
dk:
	if base.B2i32(jS == 0)|base.B2i32(d4 == 0) != 0 {
		goto dl
	}
	b6 = aZ
dm:
	j2 = m.G1
	if j2 == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ke = m.G1
	if ke == 1 {
		e = N
		f = as
		g = u
		h = H
		i = y
		j = I
		k = aW
		l = J
		n = v
		o = q
		p = 7
		goto a
	}
	d8 = d7
	goto ax
do:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aZ
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = a0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 8
	d7 = 0
	goto p
df:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 8
	jO = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(d2)))
	jQ = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	aZ = jP
	d3 = jQ
	goto dg
dh:
	a0 = d3
	goto di
dj:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	d4 = jZ
	goto dk
dl:
	m.StepsLeft = b - 1
	j0 = Fn604(m, aZ)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		goto do
	}
	b6 = j0
	goto dm
dn:
	if b6 < 0 {
		b7 = a0
		goto q
	}
	d5 = b6 & 16777215
	j3 = *(*int32)(unsafe.Add(a, _consts[17]))
	if j3 <= d5 {
		b7 = a0
		goto q
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(d5*12)+uint32(_consts[18])))
	b7 = j4
q:
	d7 = b7
	goto p
ay:
	d9 = N + as
	if uint32(d9) <= uint32(N) {
		at = N
		goto r
	}
	ea = as
	a1 = N
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if kg != 47 {
		at = a1
		goto r
	}
	eb = 1
	ec = ea - eb
	if ec != 0 {
		ea = ec
		a1 = a1 + eb
		goto dp
	}
	at = d9
r:
	ed = 0
	b8 = at
	au = base.B2i32(at != N)
	av = ed
	t = at
	b9 = ed
	goto az
aA:
	if au != 0 {
		ai = N
		Z = b8
		aa = u
		ab = au
		aj = y
		w = av
		r = b9
		ak = v
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = base.B2i32(ee == 2)
	O = ee
	aw = 0
	goto aB
aC:
	if a2 != 0 {
		cg = a2
		ch = O
		ci = u
		ax = au
		a8 = av
		Y = aw
		goto aI
	}
	ef = O + 12
	eg = O + 8
	kj = *(*int32)(unsafe.Add(a, uint32(eg)))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if kk&32 != 0 {
		goto dq
	}
	eh = ef
dr:
	D = eh
	ah = kj
	ca = eg
	goto aD
dq:
	kl = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = kl
	goto dr
aE:
	ei = 0
	kn = m.G1
	if kn == 2 {
		goto ds
	}
	a3 = O
	ek = ei
dt:
	ku = m.G1
	if ku != 0 {
		goto du
	}
	a4 = 0
dv:
	kv = m.G1
	kw = m.G1
	if kw == 2 {
		goto dw
	}
	el = ei
dx:
	if base.B2i32(kv == 0)|base.B2i32(el == 0) != 0 {
		goto dy
	}
	cb = a3
dz:
	kF = m.G1
	if kF == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kR = m.G1
	if kR == 1 {
		e = D
		f = O
		g = ah
		h = ca
		i = y
		j = av
		k = t
		l = aw
		n = v
		o = q
		p = 8
		goto a
	}
	ep = eo
	goto aF
dB:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(en))) = a3
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = a4
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 8
	eo = 0
	goto s
ds:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 8
	kr = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(ej)))
	kt = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	a3 = ks
	ek = kt
	goto dt
du:
	a4 = ek
	goto dv
dw:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	el = kC
	goto dx
dy:
	m.StepsLeft = b - 1
	kD = Fn604(m, a3)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		goto dB
	}
	cb = kD
	goto dz
dA:
	if cb < 0 {
		cc = a4
		goto t
	}
	em = cb & 16777215
	kG = *(*int32)(unsafe.Add(a, _consts[17]))
	if kG <= em {
		cc = a4
		goto t
	}
	kH = *(*int32)(unsafe.Add(a, uint32(em*12)+uint32(_consts[18])))
	cc = kH
t:
	eo = cc
	goto s
aG:
	cd = D + ah
	kT = base.B2i32(uint32(cd) <= uint32(D))
	if uint32(cd) <= uint32(D) {
		X = D
		a6 = ah
		a7 = kT
		goto u
	}
	a5 = D
	ce = ah
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	er = base.B2i32(eq != 47)
	if eq != 47 {
		X = a5
		a6 = ce
		a7 = er
		goto u
	}
	es = 1
	cf = ce - es
	if cf != 0 {
		a5 = a5 + es
		ce = cf
		goto dC
	}
	X = cd
	a6 = cf
	a7 = er
u:
	et = base.B2i32(D != X)
	if D != X {
		eV = D
		cw = X
		eW = a6
		eX = et
		eY = y
		eZ = a7
		e0 = aw
		goto aQ
	}
	eu = X
	ev = a6
	ew = et
	ex = a7
	ey = X
	goto aH
aJ:
	a9 = 0
	kV = m.G1
	if kV == 2 {
		goto dD
	}
	ez = a9
	eA = a9
	ck = a9
dE:
	k3 = m.G1
	if k3 == 2 {
		goto dF
	}
	ba = a9
dG:
	la = m.G1
	if la == 0 {
		goto dH
	}
	cl = ez
	ay = eA
dI:
	lb = m.G1
	eD = 0
	if base.B2i32(lb == eD)|base.B2i32(ba == eD) != 0 {
		goto dJ
	}
	az = cl
dK:
	le = m.G1
	if le == 0 {
		goto dL
	}
	bb = ck
dM:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(ba == 1) != 0 {
		goto dN
	}
	aA = az
dO:
	li = m.G1
	if li == 0 {
		goto dP
	}
dQ:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(ba == 2) != 0 {
		goto dR
	}
	eG = aA
dS:
	lm = m.G1
	if lm == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lw = m.G1
	if lw == 1 {
		e = cg
		f = ch
		g = ci
		h = ax
		i = y
		j = a8
		k = t
		l = Y
		n = v
		o = q
		p = 9
		goto a
	}
	E = eH
	goto aK
dD:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	k1 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ez = k0
	eA = k1
	ck = k2
	goto dE
e:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = co
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cm
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = cn
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 12
	eH = 0
	goto v
dF:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	ba = k9
	goto dG
dH:
	eB = m.G0
	eC = eB - 16
	m.G0 = eC
	cl = eB
	ay = eC
	goto dI
dJ:
	eE = 0
	m.StepsLeft = b - 1
	lc = Fn1861(m, 8, eE)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		cm = cl
		cn = ck
		co = eE
		goto e
	}
	az = lc
	goto dK
dL:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	bb = az + 8
	goto dM
dN:
	m.StepsLeft = b - 1
	lg = Fn4746(m)
	a = m.M
	b = m.StepsLeft
	eF = 1
	lh = m.G1
	if lh == eF {
		cm = az
		cn = bb
		co = eF
		goto e
	}
	aA = lg
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(bb))) = aA
	goto dQ
dR:
	m.StepsLeft = b - 1
	lk = Fn4002(m, aA)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		cm = aA
		cn = bb
		co = 2
		goto e
	}
	eG = lk
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn1864(m, ay+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + 16
	eH = eG
	goto v
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	eI = E + 12
	eJ = E + 8
	ly = *(*int32)(unsafe.Add(a, uint32(eJ)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if lz&32 != 0 {
		goto dU
	}
	eK = eI
dV:
	F = eK
	cq = eJ
	P = ly
	goto aM
dU:
	lA = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = lA
	goto dV
aN:
	eL = 0
	lC = m.G1
	if lC == 2 {
		goto dW
	}
	bc = E
	eN = eL
dX:
	lJ = m.G1
	if lJ != 0 {
		goto dY
	}
	bd = 0
dZ:
	lK = m.G1
	lL = m.G1
	if lL == 2 {
		goto d0
	}
	eO = eL
d1:
	if base.B2i32(lK == 0)|base.B2i32(eO == 0) != 0 {
		goto d2
	}
	cr = bc
d3:
	lU = m.G1
	if lU == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ma = m.G1
	if ma == 1 {
		e = F
		f = cq
		g = E
		h = ax
		i = P
		j = a8
		k = t
		l = Y
		n = v
		o = q
		p = 10
		goto a
	}
	eS = eR
	goto aO
d5:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l5 + 4
	l6 = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bc
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = bd
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 8
	eR = 0
	goto w
dW:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 8
	lG = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(eM)))
	lI = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	bc = lH
	eN = lI
	goto dX
dY:
	bd = eN
	goto dZ
d0:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	eO = lR
	goto d1
d2:
	m.StepsLeft = b - 1
	lS = Fn604(m, bc)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		goto d5
	}
	cr = lS
	goto d3
d4:
	if cr < 0 {
		cs = bd
		goto x
	}
	eP = cr & 16777215
	lV = *(*int32)(unsafe.Add(a, _consts[17]))
	if lV <= eP {
		cs = bd
		goto x
	}
	lW = *(*int32)(unsafe.Add(a, uint32(eP*12)+uint32(_consts[18])))
	cs = lW
x:
	eR = cs
	goto w
aP:
	ct = F + P
	if uint32(ct) <= uint32(F) {
		goto d6
	}
	be = 0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = F + be
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	eU = base.B2i32(eT != 47)
	if eT != 47 {
		goto d8
	}
	cv = be + 1
	if P != cv {
		be = cv
		goto d7
	}
	ai = F
	Z = ct
	aa = E
	ab = cv
	aj = P
	w = ct
	r = Y
	ak = eU
	goto b
d6:
	ai = F
	Z = F
	aa = E
	ab = ax
	aj = P
	w = F
	r = Y
	ak = v
	goto b
d8:
	ai = F
	Z = cu
	aa = E
	ab = be
	aj = P
	w = cu
	r = Y
	ak = eU
	goto b
aR:
	md = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e1 = md
	e2 = 0
	e3 = cw
	goto aS
aT:
	bf = ai
	goto aU
aV:
	e4 = 0
	mg = m.G1
	if mg == 2 {
		goto d9
	}
	bg = aa
	cy = e4
	bh = bf
ea:
	mo = m.G1
	if mo == 2 {
		goto eb
	}
	cz = e4
ec:
	mv = m.G1
	e5 = 0
	if base.B2i32(mv == e5)|base.B2i32(cz == e5) != 0 {
		goto ed
	}
	bi = bh
ee:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(cz == 1) != 0 {
		goto ef
	}
eg:
	mA = m.G1
	if mA == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mK = m.G1
	if mK == 1 {
		e = bf
		f = Z
		g = aa
		h = ab
		i = aj
		j = w
		k = t
		l = r
		n = ak
		o = q
		p = 11
		goto a
	}
	al = e9
	goto aW
d9:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 12
	mk = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = *(*int32)(unsafe.Add(a, uint32(cx)))
	mm = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	bg = ml
	cy = mm
	bh = mn
	goto ea
z:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = e8
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = bg
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = e7
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 12
	e9 = 0
	goto y
eb:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	cz = mu
	goto ec
ed:
	m.StepsLeft = b - 1
	mw = Fn4066(m, bg, cy, bh)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		e7 = bh
		e8 = 0
		goto z
	}
	bi = mw
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn4052(m, bi, bg)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	mz = m.G1
	if mz == e6 {
		e7 = bi
		e8 = e6
		goto z
	}
	goto eg
eh:
	e9 = bi
	goto y
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al
	fa = al + 12
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if mM&32 != 0 {
		goto ei
	}
	aB = fa
ej:
	cB = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cB
	fb = aB + cB
	bj = base.B2i32(uint32(fb) <= uint32(aB))
	cC = cB
	s = fb
	cD = aB
	z = aB
	goto aY
ei:
	mN = *(*int32)(unsafe.Add(a, uint32(fa)))
	aB = mN
	goto ej
aZ:
	fc = mO
	goto a0
a2:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bl = base.B2i32(mQ != 47)
	goto a3
a4:
	am = Q + 1
	fe = bk
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = base.B2i32(uint32(s) <= uint32(am))
	if uint32(s) <= uint32(am) {
		cI = mS
		bm = am
		R = fe
		K = Q
		goto g
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aC = am + 1
	mT = base.B2i32(ff == 47)
	if ff == 47 {
		am = aC
		fe = aC
		goto ek
	}
	fh = mT
	cG = aC
	cH = aC
	aD = aC - 1
	goto a9
a5:
	m.StepsLeft = b - 1
	mV = Fn636(m, Q, s, q)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		e = bl
		f = cE
		g = s
		h = bk
		i = Q
		j = w
		k = t
		l = r
		n = z
		o = q
		p = 12
		goto a
	}
	cF = mV
	goto a6
a7:
	fg = Q
	goto a8
ba:
	fi = base.B2i32(uint32(aD) < uint32(s))
	if uint32(aD) < uint32(s) {
		fd = fi
		cE = cG
		bk = cH
		Q = aD
		goto a1
	}
	fj = fi
	goto bb
bc:
	bn = cI
	goto bd
be:
	if bn != 0 {
		fl = bn
		bq = bm
		goto bi
	}
	fk = K - z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fk
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = m1
	bp = fk
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn4015(m, bo, bp)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		e = bo
		f = bp
		g = s
		h = R
		i = K
		j = w
		k = t
		l = r
		n = z
		o = q
		p = 13
		goto a
	}
	goto bh
bj:
	if q == 0 {
		goto el
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(q+68)))
	fm = m5 & 16777215
em:
	br = fm
	goto bk
el:
	fm = 0
	goto em
bl:
	switch br {
	case 0, 2:
	default:
		cQ = br
		cR = bq
		goto br
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = m7
	goto bm
bn:
	aF = 0
	m9 = m.G1
	if m9 == 2 {
		goto en
	}
	fn = aF
	fo = aF
	fp = aF
eo:
	nh = m.G1
	if nh == 2 {
		goto ep
	}
	fq = aF
eq:
	no = m.G1
	if no == 0 {
		goto er
	}
	cM = fn
	cN = fo
	aG = fp
	fs = aF
es:
	nq = m.G1
	if nq == 0 {
		goto et
	}
	bs = cM
eu:
	nr = m.G1
	ft = 0
	if base.B2i32(nr == ft)|base.B2i32(fq == ft) != 0 {
		goto ev
	}
	cO = bs
ew:
	nu = m.G1
	if nu == 0 {
		goto ex
	}
	fy = cO
ey:
	fz = fy
ez:
	nv = m.G1
	if nv == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nF = m.G1
	if nF == 1 {
		e = aE
		f = bq
		g = s
		h = R
		i = K
		j = w
		k = t
		l = r
		n = z
		o = q
		p = 14
		goto a
	}
	bt = fA
	goto bo
en:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 12
	nd = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = *(*int32)(unsafe.Add(a, uint32(cJ)))
	nf = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	fn = ne
	fo = ng
	fp = nf
	goto eo
eB:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = 0
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bs
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = cN
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 12
	fA = 0
	goto A
ep:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	fq = nn
	goto eq
er:
	np = m.G0
	cK = np - 16
	m.G0 = cK
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = cL
	fr = *(*int32)(unsafe.Add(a, _consts[19]))
	cM = cL
	cN = fr
	aG = cK
	fs = base.B2i32(fr == cL)
	goto es
et:
	if fs != 0 {
		fz = cM
		goto ez
	}
	bs = aG + 12
	goto eu
ev:
	m.StepsLeft = b - 1
	ns = Fn3944(m, cN, 16822849, bs)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		goto eB
	}
	cO = ns
	goto ew
ex:
	fu = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fv = 0
	if fv < fu {
		goto eC
	}
	fw = fv
eD:
	if cO != 0 {
		goto eE
	}
	fx = 0
eF:
	fy = fx
	goto ey
eC:
	fw = fu
	goto eD
eE:
	fx = fw
	goto eF
eA:
	m.G0 = aG + 16
	fA = fz
	goto A
bp:
	m.StepsLeft = b - 1
	nH = Fn626(m, aE, bt)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		e = aE
		f = bt
		g = s
		h = R
		i = K
		j = w
		k = t
		l = r
		n = z
		o = q
		p = 15
		goto a
	}
	fB = nH
	goto bq
bs:
	cS = 0
	nK = m.G1
	if nK == 2 {
		goto eG
	}
	fD = cS
	fE = cS
eH:
	nR = m.G1
	if nR == 2 {
		goto eI
	}
	fF = cS
eJ:
	nY = m.G1
	if nY == 0 {
		goto eK
	}
	bu = fD
	cT = fE
eL:
	n1 = m.G1
	fG = 0
	if base.B2i32(n1 == fG)|base.B2i32(fF == fG) != 0 {
		goto eM
	}
	cU = bu
eN:
	n4 = m.G1
	if n4 == 0 {
		goto eO
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oe = m.G1
	if oe == 1 {
		e = cQ
		f = cR
		g = s
		h = R
		i = K
		j = w
		k = t
		l = r
		n = z
		o = q
		p = 16
		goto a
	}
	S = fI
	goto bt
eG:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 8
	nO = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = *(*int32)(unsafe.Add(a, uint32(fC)))
	nQ = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	fD = nP
	fE = nQ
	goto eH
eP:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = 0
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bu
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = cT
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 8
	fI = 0
	goto B
eI:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	fF = nX
	goto eJ
eK:
	nZ = *(*int32)(unsafe.Add(a, _consts[20]))
	n0 = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = n0
	cT = nZ
	goto eL
eM:
	m.StepsLeft = b - 1
	n2 = Fn1440(m, bu, cT, 8, 48)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		goto eP
	}
	cU = n2
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(cU+8))) = 2
	fI = cU
	goto B
bu:
	bv = cR
	goto bv
bw:
	if bv != 0 {
		fK = bv
		cW = R
		ac = K
		goto bC
	}
	bw = 2
	bx = c + 28
	by = c + 20
	goto bx
by:
	m.StepsLeft = b - 1
	oi = Fn1423(m, bx, by, w, 2, S, an, 0)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		e = S
		f = bw
		g = s
		h = bx
		i = by
		j = w
		k = t
		l = r
		n = z
		o = q
		p = 17
		goto a
	}
	cV = oi
	goto bz
bA:
	fJ = ok
	goto bB
bD:
	bz = fK
	goto bE
bF:
	if bz != 0 {
		fM = bz
		fN = cW
		fO = w
		goto bL
	}
	bA = 2
	bB = c + 28
	bC = c + 20
	goto bG
bH:
	m.StepsLeft = b - 1
	oo = Fn1423(m, bB, bC, r, 2, S, an, 0)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		e = S
		f = bA
		g = s
		h = bB
		i = ac
		j = bC
		k = t
		l = r
		n = z
		o = q
		p = 18
		goto a
	}
	cX = oo
	goto bI
bJ:
	fL = oq
	goto bK
bM:
	bD = 2
	ad = c + 28
	ae = c + 20
	goto bN
bO:
	fP = 1
	m.StepsLeft = b - 1
	ot = Fn1423(m, ad, ae, t, 2, S, an, fP)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == fP {
		e = S
		f = bD
		g = s
		h = ad
		i = ac
		j = ae
		k = t
		l = r
		n = z
		o = q
		p = 19
		goto a
	}
	cY = ot
	goto bP
bQ:
	if cY != 0 {
		bK = bD
		goto c
	}
	ow = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bE = base.B2i32(T == 0)
	B = ow
	goto bR
bS:
	fQ = ox
	goto bT
bU:
	fR = 0
	oz = m.G1
	if oz == 2 {
		goto eQ
	}
	bF = B
	fT = fR
eR:
	oG = m.G1
	if oG != 0 {
		goto eS
	}
	bG = 0
eT:
	oH = m.G1
	oI = m.G1
	if oI == 2 {
		goto eU
	}
	fU = fR
eV:
	if base.B2i32(oH == 0)|base.B2i32(fU == 0) != 0 {
		goto eW
	}
	cZ = bF
eX:
	oR = m.G1
	if oR == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	o3 = m.G1
	if o3 == 1 {
		e = bE
		f = B
		g = s
		h = ad
		i = ac
		j = ae
		k = t
		l = r
		n = z
		o = q
		p = 20
		goto a
	}
	bH = fX
	goto bV
eZ:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = bF
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = bG
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 8
	fX = 0
	goto C
eQ:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 8
	oD = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(oD)))
	oE = *(*int32)(unsafe.Add(a, uint32(fS)))
	oF = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	bF = oE
	fT = oF
	goto eR
eS:
	bG = fT
	goto eT
eU:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 4
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	fU = oO
	goto eV
eW:
	m.StepsLeft = b - 1
	oP = Fn604(m, bF)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		goto eZ
	}
	cZ = oP
	goto eX
eY:
	if cZ < 0 {
		c0 = bG
		goto D
	}
	fV = cZ & 16777215
	oS = *(*int32)(unsafe.Add(a, _consts[17]))
	if oS <= fV {
		c0 = bG
		goto D
	}
	oT = *(*int32)(unsafe.Add(a, uint32(fV*12)+uint32(_consts[18])))
	c0 = oT
D:
	fX = c0
	goto C
bW:
	o5 = base.B2i32(bH == T)
	if bH == T {
		bJ = B
		goto d
	}
	c1 = o5
	goto bX
bY:
	m.StepsLeft = b - 1
	o7 = Fn3995(m, B)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		e = c1
		f = B
		g = s
		h = ad
		i = ac
		j = ae
		k = t
		l = r
		n = z
		o = q
		p = 21
		goto a
	}
	aH = o7
	goto bZ
b0:
	fY = aH
	goto b1
b2:
	fZ = o9
	goto b3
b4:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(d == 22) != 0 {
		goto e0
	}
e1:
	pL = m.G1
	if pL == 0 {
		bJ = B
		goto d
	}
	goto b5
e0:
	pc = m.G1
	if pc == 2 {
		goto e2
	}
	aI = B
	aJ = T
e3:
	pj = m.G1
	if pj == 2 {
		goto e4
	}
	c2 = 0
e5:
	pq = m.G1
	if aJ != 0 {
		goto e6
	}
	f1 = 1
e7:
	if f1 != 0 {
		goto e8
	}
	c3 = aI
e9:
	pv = m.G1
	if pv == 0 {
		goto fa
	}
	c4 = aJ
fb:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(c2 == 1) != 0 {
		goto fc
	}
fd:
	pA = m.G1
	if pA == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	pK = m.G1
	if pK == 1 {
		e = aH
		f = B
		g = s
		h = ad
		i = ac
		j = ae
		k = t
		l = r
		n = z
		o = q
		p = 22
		goto a
	}
	goto e1
e2:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 8
	pg = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(pg)))
	ph = *(*int32)(unsafe.Add(a, uint32(f0)))
	pi = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	aI = ph
	aJ = pi
	goto e3
E:
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = f8
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 4
	pG = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = f6
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = f7
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 8
	goto f
e4:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	c2 = pp
	goto e5
e6:
	f1 = pq
	goto e7
e8:
	pr = m.G1
	f2 = 0
	if base.B2i32(pr == f2)|base.B2i32(c2 == f2) != 0 {
		goto fe
	}
	f4 = aI
ff:
	pu = m.G1
	if pu == 0 {
		goto f
	}
	c3 = f4
	goto e9
fe:
	f3 = 0
	m.StepsLeft = b - 1
	ps = Fn626(m, aI, f3)
	a = m.M
	b = m.StepsLeft
	pt = m.G1
	if pt == 1 {
		f6 = aI
		f7 = aJ
		f8 = f3
		goto E
	}
	f4 = ps
	goto ff
fa:
	pw = *(*int32)(unsafe.Add(a, uint32(aJ+68)))
	c4 = pw & 16777215
	goto fb
fc:
	m.StepsLeft = b - 1
	py = Fn626(m, c3, c4)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	pz = m.G1
	if pz == f5 {
		f6 = c3
		f7 = c4
		f8 = f5
		goto E
	}
	goto fd
b6:
	ga = 0
	pN = m.G1
	if pN == 2 {
		goto fg
	}
	bI = B
	c6 = ga
	c7 = T
fh:
	pV = m.G1
	pW = m.G1
	if pW == 2 {
		goto fi
	}
	gb = ga
fj:
	if base.B2i32(pV == 0)|base.B2i32(gb == 0) != 0 {
		goto fk
	}
	gd = bI
fl:
	p5 = m.G1
	if p5 == 0 {
		goto fm
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qf = m.G1
	if qf == 1 {
		e = aH
		f = B
		g = s
		h = ad
		i = ac
		j = ae
		k = t
		l = r
		n = z
		o = q
		p = 23
		goto a
	}
	gf = ge
	goto b7
fg:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 12
	pR = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(pR)))
	pS = *(*int32)(unsafe.Add(a, uint32(c5)))
	pT = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	bI = pS
	c6 = pT
	c7 = pU
	goto fh
fn:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = gc
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bI
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c7
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 12
	ge = 0
	goto F
fi:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 4
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	gb = p2
	goto fj
fk:
	gc = 0
	m.StepsLeft = b - 1
	p3 = Fn4011(m, bI, c6, c7, gc)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		goto fn
	}
	gd = p3
	goto fl
fm:
	ge = gd
	goto F
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	goto b9
ca:
	m.G0 = c + 32
	m.StepsLeft = b
	return bK
}
func Fn1511(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, dC, dD, dE, dF, dG, v, dH, dI, dJ, dK, dL, b, bF, bG, bH int32
	var I, dM, dN, dO, dP, dQ, dR, dS, f, dT, dU, bI, bJ, J, Y, d int32
	var dV, dW, dX, dY, dZ, d0, d1, K, d2, bK, d3, bL, w, d4, d5, d6 int32
	var d7, d8, x, d9, ea, eb, ec, ed, ee, aS, bM, bN, bO, bP, bQ, ef int32
	var eg, eh, ei, ej, ek, el, bR, em, bS, bT, en, eo, L, bU, N, O int32
	var ep, eq, bV, bW, er, es, aT, bX, et, aU, aV, aW, eu, ev, bY, ew int32
	var bZ, aX, aY, ex, b0, ey, ez, eA, eB, eC, eD, eE, eF, b1, eG, b2 int32
	var eH, eI, eJ, eK, eL, eM, y, eN, eO, eP, eQ, eR, eS, eT, b3, b4 int32
	var Z, e, eU, eV, eW, aa, b5, eX, P, ab, eY, z, aZ, eZ, b6, e0 int32
	var e1, ac, a0, e2, b7, e3, e4, e5, b8, s, ad, e6, ae, e7, Q, e8 int32
	var b9, e9, fa, fb, fc, fd, fe, ca, ff, n, fg, fh, fi, fj, fk, fl int32
	var fm, cb, fn, cc, fo, fp, cd, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, ce, fB, fC, fD, af, fE, ag, fF, fG, cf, cg, fH, ch, ci int32
	var a1, cj, fI, A, ck, ah, o, fJ, cl, a2, fK, fL, fM, ai, fN, cm int32
	var a3, fO, a4, fP, fQ, a5, fR, fS, fT, fU, aj, fV, a6, fW, cn, co int32
	var a7, fX, fY, fZ, f0, f1, f2, cp, f3, p, f4, f5, f6, f7, f8, f9 int32
	var ga, cq, gb, cr, gc, gd, cs, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, ct, gq, gr, gs, ak, gt, al, gu, gv, cu, cv, cw, cx, am int32
	var an, gw, a8, cy, a9, ba, gx, gy, cz, bb, gz, gA, B, gB, gC, gD int32
	var gE, gF, gG, R, gH, cA, gI, gJ, gK, gL, gM, gN, cB, gO, q, gP int32
	var gQ, gR, gS, gT, gU, gV, cC, gW, cD, gX, gY, cE, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, cF, ha, hb, hc, ao, hd, ap, he, hf int32
	var cG, cH, hg, cI, cJ, bc, bd, hh, aq, hi, ar, as, hj, hk, hl, hm int32
	var hn, cK, cL, ho, cM, hp, at, au, hq, av, hr, hs, ht, hu, hv, cN int32
	var hw, cO, hx, aw, ax, hy, ay, hz, hA, hB, hC, hD, cP, hE, cQ, hF int32
	var az, aA, hG, aB, hH, hI, hJ, hK, hL, cR, hM, cS, hN, aC, aD, hO int32
	var aE, hP, hQ, hR, hS, hT, aF, hU, cT, hV, be, hW, cU, cV, bf, hX int32
	var hY, hZ, h0, h1, h2, cW, h3, r, h4, h5, h6, h7, h8, h9, ia, cX int32
	var ib, cY, ic, id, cZ, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var c0, iq, ir, is, aG, it, aH, iu, iv, iw, c1, c2, aI, ix, bg, c3 int32
	var bh, aJ, iy, iz, aK, iA, S, C, iB, c4, iC, iD, aL, bi, iE, iF int32
	var aM, T, iG, aN, iH, bj, iI, c5, bk, iJ, c6, iK, c7, c8, bl, bm int32
	var bn, bo, iL, c9, da, db, dc, iM, iN, iO, g, h, i, j, k, iP int32
	var iQ, iR, iS, iT, iU, D, iV, iW, iX int32
	var iY, t, dd, iZ, bp, i0, bq, de, df, dg, aO, i1, br, dh, E, di int64
	var i2, F, i3, bs, i4, bt, dj, dk, dl, aP, bu, bv, i5, dm, U, i6 int64
	var dn, do, bw, V, i7, bx, i8, by, dp, dq, dr, aQ, i9, bz, ds, u int64
	var dt, ja, G, jb, bA, jc, bB, du, dv, dw, aR, bC, bD, jd, dx, W int64
	var je, dy, dz, X, dA, bE, dB, l int64
	_, _, _, _, _, _ = ey, hk, hs, hA, hI, hQ
	H = 0
	dC = m.G1
	if dC == 2 {
		goto w
	}
	b = l0
	bF = H
	bG = H
	bH = H
	I = H
	t = 0
x:
	dM = m.G1
	if dM == 2 {
		goto y
	}
	f = H
z:
	dT = m.G1
	if dT == 0 {
		goto A
	}
	J = bF
	Y = bG
	d = bH
B:
	dV = m.G1
	if dV == 0 {
		goto C
	}
	K = Y
D:
	d2 = m.G1
	if K != 0 {
		goto E
	}
	bK = 1
F:
	if bK != 0 {
		goto G
	}
	Z = J
	e = I
H:
	eU = m.G1
	if eU == 0 {
		goto I
	}
	P = Z
	ab = K
J:
	eY = m.G1
	if eY == 0 {
		goto K
	}
	ac = P
	a0 = ab
L:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 1) != 0 {
		goto M
	}
N:
	e4 = m.G1
	if e4 == 0 {
		goto O
	}
	b8 = ac
P:
	s = b8
	ad = a0
i:
	e6 = m.G1
	if e6 != 0 {
		goto Q
	}
	ae = base.B2i32(s&2048 == 0)
R:
	e7 = m.G1
	if e7 == 0 {
		goto S
	}
	Q = ae
T:
	e8 = m.G1
	if Q != 0 {
		goto U
	}
	b9 = 1
V:
	if b9 != 0 {
		goto W
	}
	a1 = s
	cj = Q
	E = t
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	ah = a1
	o = cj
Z:
	fJ = m.G1
	if ah != 0 {
		goto aa
	}
	cl = 1
ab:
	if cl != 0 {
		goto ac
	}
	a4 = ah
ad:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 4) != 0 {
		goto ae
	}
af:
	a5 = a4
ag:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
ai:
	fT = m.G1
	if fT == 0 {
		goto aj
	}
	aj = a5
ak:
	fV = m.G1
	if fV == 0 {
		goto al
	}
	a6 = aj
	F = E
am:
	fW = m.G1
	if fW|a6 == 0 {
		goto an
	}
	a7 = a6
ao:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(f == 6) != 0 {
		goto ap
	}
	al = a7
aq:
	gu = m.G1
	if gu == 0 {
		goto ar
	}
	cw = al
	cx = o
	dm = F
as:
	am = cw
	an = cx
	U = dm
j:
	gw = m.G1
	if gw == 0 {
		goto at
	}
	cy = am
	do = U
au:
	a9 = cy
	ba = an
	bw = do
av:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 7) != 0 {
		goto aw
	}
ax:
	cz = a9
	bb = ba
	V = bw
ay:
	gz = m.G1
	if gz == 0 {
		goto az
	}
	B = cz
aA:
	gB = m.G1
	if gB == 0 {
		goto aB
	}
	R = bb
aC:
	gH = m.G1
	if R != 0 {
		goto aD
	}
	cA = 1
aE:
	if cA != 0 {
		goto aF
	}
	bc = B
	bd = R
	u = V
aG:
	hh = m.G1
	if hh != 0 {
		goto aH
	}
	aq = base.B2i32(bc == 0)
aI:
	hi = m.G1
	if hi == 0 {
		goto aJ
	}
	ar = aq
	as = bd
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 9) != 0 {
		goto aK
	}
aL:
	hm = m.G1
	if hm == 0 {
		goto aM
	}
aN:
	cK = ar
	cL = as
aO:
	ho = m.G1
	if ho == 0 {
		goto aP
	}
	at = cK
	au = cL
aQ:
	hq = m.G1
	if hq == 0 {
		goto aR
	}
	av = au
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(f == 10) != 0 {
		goto aS
	}
aT:
	hu = m.G1
	if hu == 0 {
		goto aU
	}
aV:
	cN = av
aW:
	hw = m.G1
	if hw == 0 {
		goto aX
	}
	aw = at
	ax = cN
aY:
	hy = m.G1
	if hy == 0 {
		goto aZ
	}
	ay = ax
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(f == 11) != 0 {
		goto a0
	}
a1:
	hC = m.G1
	if hC == 0 {
		goto a2
	}
a3:
	cP = ay
a4:
	hE = m.G1
	if hE == 0 {
		goto a5
	}
	az = aw
	aA = cP
a6:
	hG = m.G1
	if hG == 0 {
		goto a7
	}
	aB = aA
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(f == 12) != 0 {
		goto a8
	}
a9:
	hK = m.G1
	if hK == 0 {
		goto ba
	}
bb:
	cR = aB
bc:
	hM = m.G1
	if hM == 0 {
		goto bd
	}
	aC = az
	aD = cR
be:
	hO = m.G1
	if hO == 0 {
		goto bf
	}
	aE = aD
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(f == 13) != 0 {
		goto bg
	}
bh:
	hS = m.G1
	if hS == 0 {
		goto bi
	}
bj:
	aF = aE
bk:
	hU = m.G1
	if hU == 0 {
		goto bl
	}
	be = aC
	G = u
bm:
	hW = m.G1
	if hW|be == 0 {
		goto bn
	}
	bf = be
bo:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 14) != 0 {
		goto bp
	}
	aH = bf
bq:
	iu = m.G1
	if iu == 0 {
		goto br
	}
	c2 = aH
	dx = G
bs:
	aI = c2
	W = dx
k:
	ix = m.G1
	if ix == 0 {
		goto bt
	}
	c3 = aI
	dz = W
bu:
	bh = c3
	aJ = aF
	X = dz
s:
	iy = m.G1
	if iy == 0 {
		goto bv
	}
	aK = bh
bw:
	iA = m.G1
	if iA == 0 {
		goto bx
	}
	aL = aK
	bi = aJ
by:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(f == 15) != 0 {
		goto bz
	}
bA:
	aM = aL
	T = bi
l:
	iG = m.G1
	if iG == 0 {
		goto bB
	}
	c7 = b
	c8 = aM
bC:
	bl = c7
	bm = c8
	bn = T
	bo = e
	bE = X
t:
	iL = m.G1
	if iL == 0 {
		goto bD
	}
	c9 = bl
	da = bm
	db = bn
	dc = bo
	dB = bE
bE:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(f == 16) != 0 {
		goto bF
	}
bG:
	iO = m.G1
	if iO == 0 {
		goto bH
	}
	m.StepsLeft = c
	return
w:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 28
	dG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iY = *(*int64)(unsafe.Add(a, uint32(v)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = dH
	bF = dL
	bG = dI
	bH = dJ
	I = dK
	t = iY
	goto x
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = k
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = j
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 28
	m.StepsLeft = c
	return
y:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	f = dS
	goto z
A:
	dU = m.G0
	bI = dU - 48
	m.G0 = bI
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	J = bJ
	Y = bJ & 2048
	d = bI
	goto B
C:
	if Y != 0 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if dW != 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if dX != 0 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b+224)))
	if dY != 0 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+296)))
	if dZ != 0 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b+368)))
	if d0 == 0 {
		bl = b
		bm = J
		bn = Y
		bo = I
		bE = t
		goto t
	}
b:
	d1 = *(*int32)(unsafe.Add(a, _consts[21]))
	K = d1
	goto D
E:
	bK = d2
	goto F
G:
	d3 = m.G1
	bL = 0
	if base.B2i32(d3 == bL)|base.B2i32(f == bL) != 0 {
		goto bI
	}
bJ:
	eR = m.G1
	if eR != 0 {
		goto bK
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	b3 = eS
	b4 = eT
bL:
	Z = b4
	e = b3
	goto H
bI:
	w = 0
	d4 = m.G1
	if d4 == 2 {
		goto bM
	}
	aS = d
	bM = w
	bN = w
	bO = w
	bP = w
	bQ = w
bN:
	ef = m.G1
	if ef == 2 {
		goto bO
	}
	bR = w
bP:
	em = m.G1
	if em == 0 {
		goto bQ
	}
	L = bM
	bU = bN
	N = bP
	O = bQ
bR:
	ep = m.G1
	if ep == 0 {
		goto bS
	}
	aU = L
	aV = bU
	aW = O
bT:
	eu = m.G1
	if eu == 0 {
		goto bU
	}
	aX = aV
	aY = bO
bV:
	ex = m.G1
	b0 = 0
	if base.B2i32(ex == b0)|base.B2i32(bR == b0) != 0 {
		goto bW
	}
bX:
	eA = m.G1
	if eA == 0 {
		goto bY
	}
u:
	eE = m.G1
	if eE == 0 {
		goto bZ
	}
c:
	eF = m.G1
	if eF == 0 {
		goto b0
	}
v:
	eQ = m.G1
	if eQ == 1 {
		g = b
		h = J
		i = K
		j = I
		l = t
		k = 0
		goto a
	}
	goto bJ
bM:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 24
	d8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aS = d9
	bM = ea
	bN = eb
	bO = ee
	bP = ec
	bQ = ed
	goto bN
b1:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aY
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 24
	goto v
bO:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bR = el
	goto bP
bQ:
	bS = *(*int32)(unsafe.Add(a, _consts[8]))
	bT = bS + 32
	en = *(*int32)(unsafe.Add(a, uint32(bT)))
	eo = *(*int32)(unsafe.Add(a, _consts[21]))
	L = eo
	bU = bT
	N = bS
	O = en
	goto bR
bS:
	if L == 0 {
		goto b2
	}
	if L != O {
		aT = L
		goto m
	}
	goto c
m:
	bX = N + 45
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	aU = aT
	aV = base.B2i32(et != 1)
	aW = bX
	goto bT
b3:
	bW = bV + 12
	er = *(*int32)(unsafe.Add(a, uint32(bW)))
	if O == er {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	aT = es
	goto m
b2:
	eq = *(*int32)(unsafe.Add(a, _consts[6]))
	bV = *(*int32)(unsafe.Add(a, uint32(eq+28)))
	if bV != 0 {
		goto b3
	}
	if O != 0 {
		aT = 0
		goto m
	}
	goto c
bU:
	if aV != 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, _consts[6]))
	bY = ev + 28
	ew = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ew+24)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[22]))) = 0
	aX = bZ + 88
	aY = bY
	goto bV
bW:
	m.StepsLeft = c - 1
	ey = Fn5860(m, aX)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto b1
	}
	goto bX
bY:
	eB = *(*int32)(unsafe.Add(a, uint32(aY)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+24)))
	m.StepsLeft = c - 1
	Fn4418(m, eC+80)
	a = m.M
	c = m.StepsLeft
b4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if eD != 0 {
		goto b4
	}
	goto u
bZ:
	*(*int32)(unsafe.Add(a, uint32(N+32))) = aU
	goto c
b0:
	b1 = N + 36
	eG = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = eG + 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	*(*int32)(unsafe.Add(a, uint32(aS))) = b2
	goto v
bK:
	b3 = I
	b4 = J
	goto bL
I:
	if Z&3 == 1 {
		goto b5
	}
	aa = Z
b6:
	if aa&32 != 0 {
		c9 = b
		da = aa
		db = K
		dc = e
		dB = t
		goto bE
	}
	b5 = aa | 32
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(b5)
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	P = b5
	ab = base.B2i32(eX&2 == 0)
	goto J
b5:
	eV = *(*int32)(unsafe.Add(a, _consts[21]))
	if eV != 0 {
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	aa = eW
	goto b6
K:
	if ab != 0 {
		s = P
		ad = ab
		goto i
	}
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aZ == 0 {
		s = P
		ad = z
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(z+28)))
	b6 = *(*int32)(unsafe.Add(a, uint32(eZ+12)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+15))))
	if e0&2 == 0 {
		s = P
		ad = z
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	ac = b6 + 8
	a0 = z
	goto L
M:
	m.StepsLeft = c - 1
	Fn5351(m, d, ac, 0)
	a = m.M
	c = m.StepsLeft
	b7 = 1
	e3 = m.G1
	if e3 == b7 {
		g = b
		h = ac
		i = a0
		j = e
		l = t
		k = b7
		goto a
	}
	goto N
O:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	b8 = e5
	goto P
Q:
	ae = ad
	goto R
S:
	if ae != 0 {
		cz = s
		bb = ae
		V = t
		goto ay
	}
	Q = base.B2i32(s&4096 == 0)
	goto T
U:
	b9 = e8
	goto V
W:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 2) != 0 {
		goto b7
	}
	ag = s
b8:
	fF = m.G1
	if fF != 0 {
		goto b9
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i1 = *(*int64)(unsafe.Add(a, uint32(d)))
	if ag != 0 {
		goto ca
	}
	br = i1
cb:
	*(*int64)(unsafe.Add(a, uint32(b+552))) = br
	cf = fG * 1000
	if ag != 0 {
		goto cc
	}
	cg = cf
cd:
	*(*int32)(unsafe.Add(a, uint32(b+560))) = cg
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	ch = cf
	dh = br
	ci = fH
ce:
	a1 = ci
	cj = ch
	E = dh
	goto X
b7:
	fa = m.G1
	if fa == 2 {
		goto cf
	}
	n = d
	bp = 0
cg:
	fg = m.G1
	if fg == 2 {
		goto ch
	}
	cb = 0
ci:
	fn = m.G1
	if fn != 0 {
		goto cj
	}
	cc = 0
ck:
	fo = m.G1
	if fo == 0 {
		goto cl
	}
cm:
	fp = m.G1
	cd = 0
	if base.B2i32(fp == cd)|base.B2i32(cb == cd) != 0 {
		goto cn
	}
	bq = bp
co:
	fr = m.G1
	if fr == 0 {
		goto cp
	}
cq:
	ft = m.G1
	if ft == 0 {
		goto cr
	}
cs:
	fu = m.G1
	if fu == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fE = m.G1
	if fE == 1 {
		g = b
		h = s
		i = Q
		j = e
		l = t
		k = 2
		goto a
	}
	ag = af
	goto b8
cf:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 12
	fe = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(ca)))
	iZ = *(*int64)(unsafe.Add(a, uint32(ca)+4))
	n = ff
	bp = iZ
	goto cg
cu:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = n
	*(*int64)(unsafe.Add(a, uint32(ce)+4)) = bp
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 12
	af = 0
	goto d
ch:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cb = fm
	goto ci
cj:
	cc = 1
	goto ck
cl:
	switch cc {
	case 0:
	case 1:
		goto cq
	default:
		goto cs
	}
	goto cm
cn:
	m.StepsLeft = c - 1
	i0 = Fn5873(m)
	a = m.M
	c = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto cu
	}
	bq = i0
	goto co
cp:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = de
	df = 1000000000
	dg = base.I64_div_u_s(bq, df)
	*(*int64)(unsafe.Add(a, uint32(n))) = dg
	fs = base.I32_div_u_s(base.I32_wrap_i64(bq-dg*df), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(fs)
	af = 0
	goto d
cr:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aO
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(n))) = aO
	af = 0
	goto d
ct:
	*(*int32)(unsafe.Add(a, _consts[24])) = 28
	af = -1
	goto d
b9:
	ch = Q
	dh = t
	ci = ag
	goto ce
ca:
	br = 0
	goto cb
cc:
	cg = 0
	goto cd
Y:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b+380))) = A
	*(*int32)(unsafe.Add(a, uint32(b+308))) = A
	*(*int32)(unsafe.Add(a, uint32(b+236))) = A
	*(*int32)(unsafe.Add(a, uint32(b+164))) = A
	ck = b + 92
	*(*int32)(unsafe.Add(a, uint32(ck))) = A
	ah = base.B2i32(a1&2048 == A)
	o = ck
	goto Z
aa:
	cl = fJ
	goto ab
ac:
	a2 = ah
cv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 3) != 0 {
		goto cw
	}
	ai = a2
cx:
	fN = m.G1
	if fN == 0 {
		goto cy
	}
	a3 = ai
cz:
	fO = m.G1
	if fO == 0 {
		a5 = a3
		goto ag
	}
	a4 = a3
	goto ad
cw:
	m.StepsLeft = c - 1
	fL = Fn1593(m, b, 2147483647)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		g = b
		h = a2
		i = o
		j = e
		l = E
		k = 3
		goto a
	}
	ai = fL
	goto cx
cy:
	cm = base.B2i32(ai == 0)
	if ai == 0 {
		a2 = cm
		goto cv
	}
	a3 = cm
	goto cz
ae:
	m.StepsLeft = c - 1
	Fn1594(m, b)
	a = m.M
	c = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		g = b
		h = a4
		i = o
		j = e
		l = E
		k = 4
		goto a
	}
	goto af
ah:
	m.StepsLeft = c - 1
	Fn1595(m, b)
	a = m.M
	c = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		g = b
		h = a5
		i = o
		j = e
		l = E
		k = 5
		goto a
	}
	goto ai
aj:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	aj = base.B2i32(fU&16 == 0)
	goto ak
al:
	if aj != 0 {
		a9 = aj
		ba = o
		bw = E
		goto av
	}
	di = 0
	i2 = *(*int64)(unsafe.Add(a, uint32(b+552)))
	a6 = base.B2i32(di < i2)
	F = di
	goto am
an:
	cn = *(*int32)(unsafe.Add(a, uint32(b+560)))
	co = base.B2i32(cn <= 0)
	if cn <= 0 {
		am = co
		an = o
		U = F
		goto j
	}
	a7 = co
	goto ao
ap:
	fY = m.G1
	if fY == 2 {
		goto cA
	}
	p = d
	bs = 0
cB:
	f4 = m.G1
	if f4 == 2 {
		goto cC
	}
	cq = 0
cD:
	gb = m.G1
	if gb != 0 {
		goto cE
	}
	cr = 0
cF:
	gc = m.G1
	if gc == 0 {
		goto cG
	}
cH:
	gd = m.G1
	cs = 0
	if base.B2i32(gd == cs)|base.B2i32(cq == cs) != 0 {
		goto cI
	}
	bt = bs
cJ:
	gf = m.G1
	if gf == 0 {
		goto cK
	}
cL:
	gh = m.G1
	if gh == 0 {
		goto cM
	}
cN:
	gi = m.G1
	if gi == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gt = m.G1
	if gt == 1 {
		g = b
		h = a7
		i = o
		j = e
		l = F
		k = 6
		goto a
	}
	al = ak
	goto aq
cA:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 12
	f2 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	i3 = *(*int64)(unsafe.Add(a, uint32(cp)+4))
	p = f3
	bs = i3
	goto cB
cP:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = p
	*(*int64)(unsafe.Add(a, uint32(ct)+4)) = bs
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	ak = 0
	goto e
cC:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cq = ga
	goto cD
cE:
	cr = 1
	goto cF
cG:
	switch cr {
	case 0:
	case 1:
		goto cL
	default:
		goto cN
	}
	goto cH
cI:
	m.StepsLeft = c - 1
	i4 = Fn5873(m)
	a = m.M
	c = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto cP
	}
	bt = i4
	goto cJ
cK:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dj
	dk = 1000000000
	dl = base.I64_div_u_s(bt, dk)
	*(*int64)(unsafe.Add(a, uint32(p))) = dl
	gg = base.I32_div_u_s(base.I32_wrap_i64(bt-dl*dk), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(gg)
	ak = 0
	goto e
cM:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aP
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(p))) = aP
	ak = 0
	goto e
cO:
	*(*int32)(unsafe.Add(a, _consts[24])) = 28
	ak = -1
	goto e
ar:
	if al != 0 {
		am = al
		an = o
		U = F
		goto j
	}
	bu = *(*int64)(unsafe.Add(a, uint32(d)))
	bv = *(*int64)(unsafe.Add(a, uint32(b+552)))
	gv = base.B2i32(bu < bv)
	if bu < bv {
		am = gv
		an = o
		U = F
		goto j
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(b+560)))
	cv = base.I32_wrap_i64(i5)*1000 - cu
	cw = cv
	cx = cu
	dm = base.I64_extend_i32_s(cv) + (bu-bv)*1000000000
	goto as
at:
	a8 = b + 544
	i6 = *(*int64)(unsafe.Add(a, uint32(a8)))
	dn = i6 + U
	*(*int64)(unsafe.Add(a, uint32(a8))) = dn
	cy = a8
	do = dn
	goto au
aw:
	m.StepsLeft = c - 1
	Fn1596(m, b)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		g = b
		h = a9
		i = ba
		j = e
		l = bw
		k = 7
		goto a
	}
	goto ax
az:
	gA = *(*int32)(unsafe.Add(a, uint32(b+80)))
	B = gA
	goto aA
aB:
	if B != 0 {
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if gC != 0 {
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b+224)))
	if gD != 0 {
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b+296)))
	if gE != 0 {
		goto f
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b+368)))
	if gF == 0 {
		bh = B
		aJ = bb
		X = V
		goto s
	}
f:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	R = base.B2i32(gG&16 == 0)
	goto aC
aD:
	cA = gH
	goto aE
aF:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(f == 8) != 0 {
		goto cQ
	}
	ap = B
cR:
	he = m.G1
	if he != 0 {
		goto cS
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i9 = *(*int64)(unsafe.Add(a, uint32(d)))
	if ap != 0 {
		goto cT
	}
	bz = i9
cU:
	*(*int64)(unsafe.Add(a, uint32(b+576))) = bz
	cG = hf * 1000
	if ap != 0 {
		goto cV
	}
	cH = cG
cW:
	*(*int32)(unsafe.Add(a, uint32(b+584))) = cH
	hg = *(*int32)(unsafe.Add(a, uint32(b+80)))
	cI = cG
	ds = bz
	cJ = hg
cX:
	bc = cJ
	bd = cI
	u = ds
	goto aG
cQ:
	gJ = m.G1
	if gJ == 2 {
		goto cY
	}
	q = d
	bx = 0
cZ:
	gP = m.G1
	if gP == 2 {
		goto c0
	}
	cC = 0
c1:
	gW = m.G1
	if gW != 0 {
		goto c2
	}
	cD = 0
c3:
	gX = m.G1
	if gX == 0 {
		goto c4
	}
c5:
	gY = m.G1
	cE = 0
	if base.B2i32(gY == cE)|base.B2i32(cC == cE) != 0 {
		goto c6
	}
	by = bx
c7:
	g0 = m.G1
	if g0 == 0 {
		goto c8
	}
c9:
	g2 = m.G1
	if g2 == 0 {
		goto da
	}
db:
	g3 = m.G1
	if g3 == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hd = m.G1
	if hd == 1 {
		g = b
		h = B
		i = R
		j = e
		l = V
		k = 8
		goto a
	}
	ap = ao
	goto cR
cY:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(cB)))
	i7 = *(*int64)(unsafe.Add(a, uint32(cB)+4))
	q = gO
	bx = i7
	goto cZ
dd:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = q
	*(*int64)(unsafe.Add(a, uint32(cF)+4)) = bx
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	ao = 0
	goto g
c0:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	cC = gV
	goto c1
c2:
	cD = 1
	goto c3
c4:
	switch cD {
	case 0:
	case 1:
		goto c9
	default:
		goto db
	}
	goto c5
c6:
	m.StepsLeft = c - 1
	i8 = Fn5873(m)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto dd
	}
	by = i8
	goto c7
c8:
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dp
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dp
	dq = 1000000000
	dr = base.I64_div_u_s(by, dq)
	*(*int64)(unsafe.Add(a, uint32(q))) = dr
	g1 = base.I32_div_u_s(base.I32_wrap_i64(by-dr*dq), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(g1)
	ao = 0
	goto g
da:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(q))) = aQ
	ao = 0
	goto g
dc:
	*(*int32)(unsafe.Add(a, _consts[24])) = 28
	ao = -1
	goto g
cS:
	cI = R
	ds = V
	cJ = ap
	goto cX
cT:
	bz = 0
	goto cU
cV:
	cH = 0
	goto cW
aH:
	aq = bc
	goto aI
aJ:
	if aq != 0 {
		cK = aq
		cL = bd
		goto aO
	}
	ar = b + 32
	as = b + 80
	goto n
aK:
	m.StepsLeft = c - 1
	hk = Fn1597(m, b, ar)
	a = m.M
	c = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		g = b
		h = ar
		i = as
		j = e
		l = u
		k = 9
		goto a
	}
	goto aL
aM:
	hn = *(*int32)(unsafe.Add(a, uint32(as)))
	if hn != 0 {
		goto n
	}
	goto aN
aP:
	cM = b + 152
	hp = *(*int32)(unsafe.Add(a, uint32(cM)))
	at = cM
	au = base.B2i32(hp == 0)
	goto aQ
aR:
	if au != 0 {
		cN = au
		goto aW
	}
	av = b + 104
	goto o
aS:
	m.StepsLeft = c - 1
	hs = Fn1597(m, b, av)
	a = m.M
	c = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		g = b
		h = at
		i = av
		j = e
		l = u
		k = 10
		goto a
	}
	goto aT
aU:
	hv = *(*int32)(unsafe.Add(a, uint32(at)))
	if hv != 0 {
		goto o
	}
	goto aV
aX:
	cO = b + 224
	hx = *(*int32)(unsafe.Add(a, uint32(cO)))
	aw = cO
	ax = base.B2i32(hx == 0)
	goto aY
aZ:
	if ax != 0 {
		cP = ax
		goto a4
	}
	ay = b + 176
	goto p
a0:
	m.StepsLeft = c - 1
	hA = Fn1597(m, b, ay)
	a = m.M
	c = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		g = b
		h = aw
		i = ay
		j = e
		l = u
		k = 11
		goto a
	}
	goto a1
a2:
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hD != 0 {
		goto p
	}
	goto a3
a5:
	cQ = b + 296
	hF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	az = cQ
	aA = base.B2i32(hF == 0)
	goto a6
a7:
	if aA != 0 {
		cR = aA
		goto bc
	}
	aB = b + 248
	goto q
a8:
	m.StepsLeft = c - 1
	hI = Fn1597(m, b, aB)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		g = b
		h = az
		i = aB
		j = e
		l = u
		k = 12
		goto a
	}
	goto a9
ba:
	hL = *(*int32)(unsafe.Add(a, uint32(az)))
	if hL != 0 {
		goto q
	}
	goto bb
bd:
	cS = b + 368
	hN = *(*int32)(unsafe.Add(a, uint32(cS)))
	aC = cS
	aD = base.B2i32(hN == 0)
	goto be
bf:
	if aD != 0 {
		aF = aD
		goto bk
	}
	aE = b + 320
	goto r
bg:
	m.StepsLeft = c - 1
	hQ = Fn1597(m, b, aE)
	a = m.M
	c = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		g = b
		h = aC
		i = aE
		j = e
		l = u
		k = 13
		goto a
	}
	goto bh
bi:
	hT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if hT != 0 {
		goto r
	}
	goto bj
bl:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	hV = base.B2i32(cT&16 == 0)
	if cT&16 == 0 {
		bh = hV
		aJ = aF
		X = u
		goto s
	}
	dt = 0
	ja = *(*int64)(unsafe.Add(a, uint32(b+576)))
	be = base.B2i32(dt < ja)
	G = dt
	goto bm
bn:
	cU = *(*int32)(unsafe.Add(a, uint32(b+584)))
	cV = base.B2i32(cU <= 0)
	if cU <= 0 {
		aI = cV
		W = G
		goto k
	}
	bf = cV
	goto bo
bp:
	hY = m.G1
	if hY == 2 {
		goto de
	}
	r = d
	bA = 0
df:
	h4 = m.G1
	if h4 == 2 {
		goto dg
	}
	cX = 0
dh:
	ib = m.G1
	if ib != 0 {
		goto di
	}
	cY = 0
dj:
	ic = m.G1
	if ic == 0 {
		goto dk
	}
dl:
	id = m.G1
	cZ = 0
	if base.B2i32(id == cZ)|base.B2i32(cX == cZ) != 0 {
		goto dm
	}
	bB = bA
dn:
	ig = m.G1
	if ig == 0 {
		goto do
	}
dp:
	ii = m.G1
	if ii == 0 {
		goto dq
	}
dr:
	ij = m.G1
	if ij == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	it = m.G1
	if it == 1 {
		g = b
		h = bf
		i = aF
		j = e
		l = G
		k = 14
		goto a
	}
	aH = aG
	goto bq
de:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	jb = *(*int64)(unsafe.Add(a, uint32(cW)+4))
	r = h3
	bA = jb
	goto df
dt:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = r
	*(*int64)(unsafe.Add(a, uint32(c0)+4)) = bA
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 12
	aG = 0
	goto h
dg:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	cX = ia
	goto dh
di:
	cY = 1
	goto dj
dk:
	switch cY {
	case 0:
	case 1:
		goto dp
	default:
		goto dr
	}
	goto dl
dm:
	m.StepsLeft = c - 1
	jc = Fn5873(m)
	a = m.M
	c = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto dt
	}
	bB = jc
	goto dn
do:
	du = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = du
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = du
	dv = 1000000000
	dw = base.I64_div_u_s(bB, dv)
	*(*int64)(unsafe.Add(a, uint32(r))) = dw
	ih = base.I32_div_u_s(base.I32_wrap_i64(bB-dw*dv), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(ih)
	aG = 0
	goto h
dq:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(r))) = aR
	aG = 0
	goto h
ds:
	*(*int32)(unsafe.Add(a, _consts[24])) = 28
	aG = -1
	goto h
br:
	if aH != 0 {
		aI = aH
		W = G
		goto k
	}
	bC = *(*int64)(unsafe.Add(a, uint32(d)))
	bD = *(*int64)(unsafe.Add(a, uint32(b+576)))
	iv = base.B2i32(bC < bD)
	if bC < bD {
		aI = iv
		W = G
		goto k
	}
	jd = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(b+584)))
	c1 = base.I32_wrap_i64(jd)*1000 - iw
	c2 = c1
	dx = base.I64_extend_i32_s(c1) + (bC-bD)*1000000000
	goto bs
bt:
	bg = b + 568
	je = *(*int64)(unsafe.Add(a, uint32(bg)))
	dy = je + W
	*(*int64)(unsafe.Add(a, uint32(bg))) = dy
	c3 = bg
	dz = dy
	goto bu
bv:
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aK = base.B2i32(iz&4 == 0)
	goto bw
bx:
	if aK != 0 {
		aM = aK
		T = aJ
		goto l
	}
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if C == 0 {
		aM = S
		T = C
		goto l
	}
	iB = *(*int32)(unsafe.Add(a, uint32(S+28)))
	c4 = *(*int32)(unsafe.Add(a, uint32(iB+12)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c4+15))))
	if iC&4 == 0 {
		aM = S
		T = C
		goto l
	}
	iD = *(*int32)(unsafe.Add(a, uint32(C+12)))
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = 67108864
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dA
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	aL = c4 + 8
	bi = C
	goto by
bz:
	m.StepsLeft = c - 1
	Fn5351(m, d, aL, 0)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		g = b
		h = aL
		i = bi
		j = e
		l = X
		k = 15
		goto a
	}
	goto bA
bB:
	aN = b + 12
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	bj = iH & 65503
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	iI = *(*int32)(unsafe.Add(a, _consts[21]))
	if iI != 0 {
		bl = aN
		bm = bj
		bn = T
		bo = e
		bE = X
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	bk = c5 + 36
	iJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	c6 = iJ - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = c6
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	iK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if iK == 0 {
		goto du
	}
dv:
	c7 = aN
	c8 = bj
	goto bC
du:
	*(*int32)(unsafe.Add(a, uint32(c5+32))) = 0
	goto dv
bD:
	m.G0 = d + 48
	m.StepsLeft = c
	return
bF:
	m.StepsLeft = c - 1
	Fn1035(m, 16892102, 0)
	a = m.M
	c = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		g = c9
		h = da
		i = db
		j = dc
		l = dB
		k = 16
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1577(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ey, ez, eA, eB, eC, A, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, eN, eO, eP, eQ, eR int32
	var eS, eT, h, eU, ct, at, eV, eW, eX, eY, eZ, bf, e0, e1, e2, cu int32
	var cv, cw, e3, e4, e5, e6, e7, e8, e9, au, fa, fb, fc, fd, Y, Z int32
	var av, fe, cx, ff, cy, fg, fh, bg, fi, aw, fj, fk, cz, fl, N, fm int32
	var cA, bh, fn, fo, fp, cB, fq, bi, bj, bk, fr, fs, ft, fu, fv, fw int32
	var bl, fx, fy, fz, bm, fA, d, fB, fC, bn, fD, cC, fE, bo, e, i int32
	var fF, cD, j, cE, cF, cG, O, bp, f, fG, cH, cI, bq, ax, g, fH int32
	var br, fI, fJ, fK, fL, fM, cJ, fN, fO, cK, cL, fP, fQ, fR, fS, fT int32
	var fU, fV, cM, fW, fX, fY, ay, bs, fZ, cN, f0, f1, bt, f2, f3, f4 int32
	var f5, f6, f7, f8, cO, f9, ga, gb, cP, cQ, gc, c, gd, ge, az, gf int32
	var cR, bu, bv, gg, gh, gi, P, gj, cS, cT, aA, aB, gk, gl, gm, Q int32
	var gn, bw, gp, gq, gr, gs, gt, cU, gu, gv, cV, cW, gw, gx, gy, gz int32
	var gA, gB, gC, cX, gD, gE, gF, aC, bx, gG, cY, gH, gI, by, gJ, gK int32
	var gL, gM, gN, gO, gP, cZ, gQ, gR, gS, c0, gT, aD, gU, gV, y, gW int32
	var gX, gY, aa, gZ, g0, g1, c1, g2, g3, aE, g4, c2, bz, bA, g5, c3 int32
	var g6, g7, R, g8, c4, c5, aF, bB, g9, ha, hb, ab, hc, c6, bC, hd int32
	var bD, he, hf, hg, hh, hi, bE, hj, hk, c7, c8, hl, hm, hn, ho, hp int32
	var hq, hr, bF, hs, ht, hu, aG, bG, hv, c9, hw, hx, ac, hy, hz, da int32
	var hA, hB, db, dc, hC, hD, hE, hF, hG, hH, bH, hI, hJ, hK, dd, hL int32
	var ad, hM, hN, hO, de, hP, hQ, aH, hR, df, bI, bJ, hS, hT, hU, S int32
	var hV, dg, dh, aI, bK, hW, hX, hY, ae, hZ, di, bL, h0, bM, h1, h2 int32
	var h3, h4, h5, bN, h6, h7, dj, dk, h8, h9, ia, ib, ic, id, ie, bO int32
	var ig, ih, ii, aJ, bP, ij, dl, ik, il, af, im, in, dm, io, ip, dn int32
	var do, iq, ir, is, it, iu, iv, bQ, iw, ix, iy, dp, iz, ag, iA, iB int32
	var iC, dq, iD, iE, aK, iF, dr, bR, bS, iG, iH, iI, T, iJ, ds, dt int32
	var aL, bT, iK, iL, iM, ah, iN, du, ai, J, dv, iO, iP, bU, iQ, iR int32
	var iS, iT, iU, bV, iV, iW, iX, aM, dw, dx, iY, iZ, i0, i1, i2, i3 int32
	var i4, bW, i5, i6, i7, aN, bX, i8, dy, i9, ja, D, jb, jc, jd, dz int32
	var je, jf, dA, jg, dB, dC, dD, jh, ji, jj, jk, jl, jm, bY, jn, jo int32
	var jp, dE, jq, dF, aj, jr, js, jt, dG, ju, jv, aO, jw, dH, bZ, b0 int32
	var jx, jy, jz, U, jA, dI, dJ, aP, b1, jB, jC, jD, ak, jE, dK, al int32
	var K, dL, jF, jG, b2, jH, jI, jJ, jK, jL, b3, jM, jN, jO, aQ, dM int32
	var dN, jP, jQ, jR, jS, jT, jU, jV, b4, jW, jX, jY, aR, b5, jZ, dO int32
	var j0, j1, E, j2, j3, j4, dP, j5, j6, dQ, j7, dR, dS, dT, j8, j9 int32
	var ka, kb, kc, kd, b6, ke, kf, kg, dU, kh, dV, am, ki, kj, kk, dW int32
	var kl, km, aS, kn, dX, b7, b8, ko, kp, kq, V, kr, dY, dZ, aT, b9 int32
	var ks, kt, ku, an, kv, d0, ao, z, d1, kw, kx, ca, ky, kz, kA, kB int32
	var kC, cb, kD, kE, kF, aU, d2, d3, kG, kH, kI, kJ, kK, kL, kM, cc int32
	var kN, kO, kP, aV, cd, kQ, d4, kR, kS, F, kT, kU, kV, d5, kW, kX int32
	var d6, kY, d7, d8, d9, kZ, k0, k1, k2, k3, k4, ce, k5, k6, k7, ea int32
	var k8, eb, ap, k9, la, lb, ec, lc, ld, aW, le, ed, cf, cg, lf, lg int32
	var lh, W, li, ee, ef, aX, ch, lj, lk, ll, aq, lm, eg, aY, ar, ln int32
	var eh, ei, lo, ci, lp, lq, lr, ls, lt, cj, lu, lv, lw, aZ, ej, ek int32
	var lx, ly, lz, lA, lB, lC, lD, ck, lE, lF, lG, a0, cl, lH, el, lI int32
	var lJ, G, lK, lL, lM, em, lN, lO, en, lP, eo, ep, eq, lQ, lR, lS int32
	var lT, lU, lV, cm, lW, lX, lY, er, lZ, es, a1, I, l1, l2, l3, et int32
	var l4, l5, a2, l6, eu, cn, co, l7, l8, l9, X, ma, ev, ew, a3, as int32
	var mb, mc, md, a4, me, mf, mg, mh, mi, mj, mk, cp, ex, ml, mm, k int32
	var l, n, o, p, q, r, s, t, u, v, mn, mo, mp, mq, mr, ms int32
	var B, mt, mu, mv int32
	var mw, cq, H, mx, L, my, cr, mz, x, mA, cs, w float64
	_, _ = mf, mi
	C = 0
	ey = m.G1
	if ey == 2 {
		goto s
	}
	a5 = l0
	a6 = C
	a7 = C
	a8 = C
	a9 = C
	ba = C
	bb = C
	bc = C
	bd = C
	be = C
	cq = float64(0)
t:
	eN = m.G1
	if eN == 2 {
		goto u
	}
	h = C
v:
	eU = m.G1
	ct = 0
	if base.B2i32(eU == ct)|base.B2i32(h == ct) != 0 {
		goto w
	}
	d = bc
x:
	fB = m.G1
	if fB == 0 {
		goto y
	}
	bo = a5
	e = bb
	i = bd
z:
	fF = m.G1
	if fF == 0 {
		goto A
	}
	cD = ba
	j = be
B:
	cE = bo
	cF = a6
	cG = a7
	O = a8
	bp = a9
	f = cD
	H = cq
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = m.G1
	if fG == 0 {
		goto D
	}
	bq = cE
	ax = cF
	g = cG
E:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	c = bp
G:
	gd = m.G1
	if gd == 0 {
		goto H
	}
	az = bq
I:
	gf = m.G1
	if az != 0 {
		goto J
	}
	cR = 1
K:
	if cR != 0 {
		goto L
	}
	aA = az
	aB = ax
M:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	Q = aA
O:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	aD = aB
Q:
	gU = m.G1
	if gU == 0 {
		goto R
	}
	y = O
S:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
	aa = aD
U:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(h == 6) != 0 {
		goto V
	}
	c1 = Q
W:
	g2 = m.G1
	if g2 == 0 {
		goto X
	}
	aE = c1
Y:
	g4 = m.G1
	if aE != 0 {
		goto Z
	}
	c2 = 1
aa:
	if c2 != 0 {
		goto ab
	}
	aF = aE
	bB = aa
ac:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(h == 8) != 0 {
		goto ad
	}
	ab = aF
ae:
	hc = m.G1
	if hc == 0 {
		goto af
	}
	bC = bB
	L = H
ag:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(h == 9) != 0 {
		goto ah
	}
	ad = bC
ai:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(h == 10) != 0 {
		goto aj
	}
	de = ab
ak:
	hP = m.G1
	if hP == 0 {
		goto al
	}
	aH = de
am:
	hR = m.G1
	if aH != 0 {
		goto an
	}
	df = 1
ao:
	if df != 0 {
		goto ap
	}
	aI = aH
	bK = ad
aq:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(h == 12) != 0 {
		goto ar
	}
	ae = aI
as:
	hZ = m.G1
	if hZ == 0 {
		goto at
	}
	bL = bK
	x = L
au:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(h == 13) != 0 {
		goto av
	}
	ag = bL
aw:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(h == 14) != 0 {
		goto ax
	}
	dq = ae
ay:
	iD = m.G1
	if iD == 0 {
		goto az
	}
	aK = dq
aA:
	iF = m.G1
	if aK != 0 {
		goto aB
	}
	dr = 1
aC:
	if dr != 0 {
		goto aD
	}
	aL = aK
	bT = ag
aE:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(h == 16) != 0 {
		goto aF
	}
	ah = aL
aG:
	iN = m.G1
	if iN == 0 {
		goto aH
	}
	ai = bT
	J = y
aI:
	dv = 1
	iO = m.G1
	if iO|J == 0 {
		aj = ai<<(uint(dv)%32) | dv
		goto aJ
	}
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(h == 17) != 0 {
		goto aK
	}
	dF = ai
aL:
	aj = dF
aJ:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(h == 18) != 0 {
		goto aM
	}
	dG = ah
aN:
	ju = m.G1
	if ju == 0 {
		goto aO
	}
	aO = dG
aP:
	jw = m.G1
	if aO != 0 {
		goto aQ
	}
	dH = 1
aR:
	if dH != 0 {
		goto aS
	}
	aP = aO
	b1 = aj
aT:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(h == 20) != 0 {
		goto aU
	}
	ak = aP
aV:
	jE = m.G1
	if jE == 0 {
		goto aW
	}
	al = b1
	K = J
aX:
	dL = 1
	jF = m.G1
	if jF|K == 0 {
		am = al<<(uint(dL)%32) | dL
		goto aY
	}
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(h == 21) != 0 {
		goto aZ
	}
	dV = al
a0:
	am = dV
aY:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(h == 22) != 0 {
		goto a1
	}
	dW = ak
a2:
	kl = m.G1
	if kl == 0 {
		goto a3
	}
	aS = dW
a4:
	kn = m.G1
	if aS != 0 {
		goto a5
	}
	dX = 1
a6:
	if dX != 0 {
		goto a7
	}
	aT = aS
	b9 = am
a8:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(h == 24) != 0 {
		goto a9
	}
	an = aT
ba:
	kv = m.G1
	if kv == 0 {
		goto bb
	}
	ao = b9
	z = K
bc:
	d1 = 1
	kw = m.G1
	if kw|z == 0 {
		ap = ao<<(uint(d1)%32) | d1
		goto bd
	}
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(h == 25) != 0 {
		goto be
	}
	eb = ao
bf:
	ap = eb
bd:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(h == 26) != 0 {
		goto bg
	}
	ec = an
bh:
	lc = m.G1
	if lc == 0 {
		goto bi
	}
	aW = ec
bj:
	le = m.G1
	if aW != 0 {
		goto bk
	}
	ed = 1
bl:
	if ed != 0 {
		goto bm
	}
	aX = aW
	ch = ap
bn:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(h == 28) != 0 {
		goto bo
	}
	aq = aX
bp:
	lm = m.G1
	if lm == 0 {
		goto bq
	}
	aY = ch
	ar = g
br:
	ln = m.G1
	if ln|aY == 0 {
		goto bs
	}
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(h == 29) != 0 {
		goto bt
	}
	es = ar
bu:
	a1 = aY
	I = es
bv:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(h == 30) != 0 {
		goto bw
	}
	et = aq
bx:
	l4 = m.G1
	if l4 == 0 {
		goto by
	}
	a2 = et
bz:
	l6 = m.G1
	if a2 != 0 {
		goto bA
	}
	eu = 1
bB:
	if eu != 0 {
		goto bC
	}
	a3 = a2
	as = a1
bD:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(h == 32) != 0 {
		goto bE
	}
	a4 = a3
bF:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(h == 33) != 0 {
		goto bG
	}
bH:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(h == 34) != 0 {
		goto bI
	}
bJ:
	mk = m.G1
	if mk == 0 {
		goto bK
	}
d:
	mm = m.G1
	if mm == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 48
	eC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	eE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	mw = *(*float64)(unsafe.Add(a, uint32(A)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(A)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(A)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(A)+36))
	eK = *(*int32)(unsafe.Add(a, uint32(A)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(A)+44))
	eM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a5 = eD
	a6 = eM
	a7 = eE
	a8 = eG
	a9 = eF
	ba = eH
	bb = eI
	bc = eJ
	bd = eK
	be = eL
	cq = mw
	goto t
a:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = v
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(B)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = u
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 48
	m.StepsLeft = b
	return 0
u:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	h = eT
	goto v
w:
	at = 0
	eV = m.G1
	if eV == 2 {
		goto bM
	}
	cu = at
	cv = at
	cw = at
bN:
	e3 = m.G1
	if e3 == 2 {
		goto bO
	}
	au = at
bP:
	fa = m.G1
	if fa == 0 {
		goto bQ
	}
	Y = cu
	Z = cv
	av = cw
bR:
	fe = m.G1
	if Z != 0 {
		goto bS
	}
	cx = 1
bT:
	if cx != 0 {
		goto bU
	}
	aw = Y
bV:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(au == 1) != 0 {
		goto bW
	}
	N = aw
bX:
	fm = m.G1
	if fm == 0 {
		goto bY
	}
	bh = Z
bZ:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(au == 2) != 0 {
		goto b0
	}
	cB = bh
b1:
	fq = m.G1
	if fq == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fA = m.G1
	if fA == 1 {
		k = a5
		l = a6
		n = a7
		o = a8
		p = a9
		q = ba
		r = bb
		s = bc
		t = bd
		u = be
		w = cq
		v = 0
		goto a
	}
	d = bm
	goto x
bM:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 12
	eZ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	cu = e0
	cv = e2
	cw = e1
	goto bN
c:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = bk
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = av
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	bm = 0
	goto b
bO:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	au = e9
	goto bP
bQ:
	fb = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	fc = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = fb
	Z = base.B2i32(fc == 0)
	av = fd
	goto bR
bS:
	cx = fe
	goto bT
bU:
	ff = m.G1
	cy = 0
	if base.B2i32(ff == cy)|base.B2i32(au == cy) != 0 {
		goto b3
	}
	bg = Y
b4:
	fi = m.G1
	if fi == 0 {
		goto b5
	}
	aw = bg
	goto bV
b3:
	m.StepsLeft = b - 1
	fg = Fn1440(m, av, Y, 8199, 8)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		bi = Y
		bj = Z
		bk = 0
		goto c
	}
	bg = fg
	goto b4
b5:
	bm = bg
	goto b
bW:
	m.StepsLeft = b - 1
	fk = Fn1440(m, av, aw, 7, 20)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fl = m.G1
	if fl == cz {
		bi = aw
		bj = Z
		bk = cz
		goto c
	}
	N = fk
	goto bX
bY:
	cA = N + 12
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	bh = cA
	goto bZ
b0:
	m.StepsLeft = b - 1
	fo = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		bi = N
		bj = bh
		bk = 2
		goto c
	}
	cB = fo
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(N+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(N+16))) = cB
	bm = N
	goto b
y:
	fC = *(*int32)(unsafe.Add(a, _consts[8]))
	bn = *(*int32)(unsafe.Add(a, uint32(fC+552)))
	fD = *(*int32)(unsafe.Add(a, uint32(bn+472)))
	if fD != 0 {
		cC = bn + 488
		fE = *(*int32)(unsafe.Add(a, uint32(cC)))
		bo = base.B2i32(fE == 0)
		e = bn
		i = cC
		goto z
	}
	m.StepsLeft = b
	return 2
A:
	if bo != 0 {
		goto d
	}
	cD = 0
	j = e + 480
	goto B
D:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	cI = f * 40
	bq = cH
	ax = cI
	g = cH + cI
	goto E
F:
	br = 0
	fI = m.G1
	if fI == 2 {
		goto b6
	}
	cK = br
	cL = br
b7:
	fP = m.G1
	if fP == 2 {
		goto b8
	}
	cM = br
b9:
	fW = m.G1
	if fW == 0 {
		goto ca
	}
	ay = cK
	bs = cL
cb:
	fZ = m.G1
	cN = 0
	if base.B2i32(fZ == cN)|base.B2i32(cM == cN) != 0 {
		goto cc
	}
	bt = ay
cd:
	f2 = m.G1
	if f2 == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cQ = 1
	gc = m.G1
	if gc == cQ {
		k = bq
		l = ax
		n = g
		o = O
		p = bp
		q = f
		r = e
		s = d
		t = i
		u = j
		w = H
		v = cQ
		goto a
	}
	c = cP
	goto G
b6:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fO = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	cK = fN
	cL = fO
	goto b7
cf:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ay
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bs
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	cP = 0
	goto e
b8:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cM = fV
	goto b9
ca:
	fX = *(*int32)(unsafe.Add(a, _consts[20]))
	fY = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = fY
	bs = fX
	goto cb
cc:
	m.StepsLeft = b - 1
	f0 = Fn1440(m, ay, bs, 8, 48)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto cf
	}
	bt = f0
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(bt+8))) = 2
	cP = bt
	goto e
H:
	ge = *(*int32)(unsafe.Add(a, _consts[26]))
	az = ge
	goto I
J:
	cR = gf
	goto K
L:
	bu = az
	bv = ax
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(h == 2) != 0 {
		goto ch
	}
	P = bu
ci:
	gj = m.G1
	if gj == 0 {
		goto cj
	}
	cT = bv
ck:
	aA = P
	aB = cT
	goto M
ch:
	m.StepsLeft = b - 1
	gh = Fn4342(m, 16870990, 8)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		k = bu
		l = bv
		n = g
		o = O
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = H
		v = 2
		goto a
	}
	P = gh
	goto ci
cj:
	*(*int32)(unsafe.Add(a, _consts[26])) = P
	cS = base.B2i32(P == 0)
	if P == 0 {
		bu = P
		bv = cS
		goto cg
	}
	cT = cS
	goto ck
N:
	m.StepsLeft = b - 1
	gl = Fn4347(m, aA)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		k = aA
		l = aB
		n = g
		o = O
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = H
		v = 3
		goto a
	}
	Q = gl
	goto O
P:
	bw = 0
	gp = m.G1
	if gp == 2 {
		goto cl
	}
	cV = bw
	cW = bw
cm:
	gw = m.G1
	if gw == 2 {
		goto cn
	}
	cX = bw
co:
	gD = m.G1
	if gD == 0 {
		goto cp
	}
	aC = cV
	bx = cW
cq:
	gG = m.G1
	cY = 0
	if base.B2i32(gG == cY)|base.B2i32(cX == cY) != 0 {
		goto cr
	}
	by = aC
cs:
	gJ = m.G1
	if gJ == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gT = m.G1
	if gT == 1 {
		k = Q
		l = aB
		n = g
		o = O
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = H
		v = 4
		goto a
	}
	aD = c0
	goto Q
cl:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cU)))
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = gu
	cW = gv
	goto cm
cu:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aC
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bx
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	c0 = 0
	goto f
cn:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cX = gC
	goto co
cp:
	gE = *(*int32)(unsafe.Add(a, _consts[20]))
	gF = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = gF
	bx = gE
	goto cq
cr:
	m.StepsLeft = b - 1
	gH = Fn1440(m, aC, bx, 8, 48)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto cu
	}
	by = gH
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(by+8))) = 2
	c0 = by
	goto f
R:
	gV = *(*int32)(unsafe.Add(a, uint32(g)))
	y = gV
	goto S
T:
	m.StepsLeft = b - 1
	gX = Fn1533(m, e, aD, y)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		k = Q
		l = aD
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = H
		v = 5
		goto a
	}
	aa = gX
	goto U
V:
	m.StepsLeft = b - 1
	g0 = Fn1661(m, c, Q, aa)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		k = Q
		l = aa
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = H
		v = 6
		goto a
	}
	c1 = g0
	goto W
X:
	g3 = *(*int32)(unsafe.Add(a, _consts[27]))
	aE = g3
	goto Y
Z:
	c2 = g4
	goto aa
ab:
	bz = aE
	bA = aa
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(h == 7) != 0 {
		goto cw
	}
	R = bz
cx:
	g8 = m.G1
	if g8 == 0 {
		goto cy
	}
	c5 = bA
cz:
	aF = R
	bB = c5
	goto ac
cw:
	c3 = 7
	m.StepsLeft = b - 1
	g6 = Fn4342(m, 16877631, c3)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		k = bz
		l = bA
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = H
		v = c3
		goto a
	}
	R = g6
	goto cx
cy:
	*(*int32)(unsafe.Add(a, _consts[27])) = R
	c4 = base.B2i32(R == 0)
	if R == 0 {
		bz = R
		bA = c4
		goto cv
	}
	c5 = c4
	goto cz
ad:
	m.StepsLeft = b - 1
	ha = Fn4347(m, aF)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		k = aF
		l = bB
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = H
		v = 8
		goto a
	}
	ab = ha
	goto ae
af:
	c6 = g + 8
	mx = *(*float64)(unsafe.Add(a, uint32(c6)))
	bC = c6
	L = mx
	goto ag
ah:
	bD = 0
	he = m.G1
	if he == 2 {
		goto cA
	}
	cr = L
	c7 = bD
	c8 = bD
cB:
	hl = m.G1
	if hl == 2 {
		goto cC
	}
	bF = bD
cD:
	hs = m.G1
	if hs == 0 {
		goto cE
	}
	aG = c7
	bG = c8
cF:
	hv = m.G1
	c9 = 0
	if base.B2i32(hv == c9)|base.B2i32(bF == c9) != 0 {
		goto cG
	}
	ac = aG
cH:
	hy = m.G1
	if hy == 0 {
		goto cI
	}
cJ:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(bF == 1) != 0 {
		goto cK
	}
cL:
	hB = m.G1
	if hB == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hL = m.G1
	if hL == 1 {
		k = ab
		l = bC
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = L
		v = 9
		goto a
	}
	ad = dd
	goto ai
cA:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 16
	hi = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(hi)))
	my = *(*float64)(unsafe.Add(a, uint32(bE)))
	hj = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	cr = my
	c7 = hk
	c8 = hj
	goto cB
h:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = dc
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*float64)(unsafe.Add(a, uint32(bH))) = cr
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bG
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 16
	dd = 0
	goto g
cC:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	bF = hr
	goto cD
cE:
	ht = *(*int32)(unsafe.Add(a, _consts[28]))
	hu = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = hu
	bG = ht
	goto cF
cG:
	m.StepsLeft = b - 1
	hw = Fn1440(m, aG, bG, 4, 16)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		db = aG
		dc = 0
		goto h
	}
	ac = hw
	goto cH
cI:
	*(*float64)(unsafe.Add(a, uint32(ac+8))) = cr
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn4765(m, ac)
	a = m.M
	b = m.StepsLeft
	da = 1
	hA = m.G1
	if hA == da {
		db = ac
		dc = da
		goto h
	}
	goto cL
cM:
	dd = ac
	goto g
aj:
	m.StepsLeft = b - 1
	hN = Fn1661(m, c, ab, ad)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		k = ab
		l = ad
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = L
		v = 10
		goto a
	}
	de = hN
	goto ak
al:
	hQ = *(*int32)(unsafe.Add(a, _consts[29]))
	aH = hQ
	goto am
an:
	df = hR
	goto ao
ap:
	bI = aH
	bJ = ad
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(h == 11) != 0 {
		goto cO
	}
	S = bI
cP:
	hV = m.G1
	if hV == 0 {
		goto cQ
	}
	dh = bJ
cR:
	aI = S
	bK = dh
	goto aq
cO:
	m.StepsLeft = b - 1
	hT = Fn4342(m, 16877616, 14)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		k = bI
		l = bJ
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = L
		v = 11
		goto a
	}
	S = hT
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[29])) = S
	dg = base.B2i32(S == 0)
	if S == 0 {
		bI = S
		bJ = dg
		goto cN
	}
	dh = dg
	goto cR
ar:
	m.StepsLeft = b - 1
	hX = Fn4347(m, aI)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		k = aI
		l = bK
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = L
		v = 12
		goto a
	}
	ae = hX
	goto as
at:
	di = g + 16
	mz = *(*float64)(unsafe.Add(a, uint32(di)))
	bL = di
	x = mz
	goto au
av:
	bM = 0
	h1 = m.G1
	if h1 == 2 {
		goto cS
	}
	cs = x
	dj = bM
	dk = bM
cT:
	h8 = m.G1
	if h8 == 2 {
		goto cU
	}
	bO = bM
cV:
	ig = m.G1
	if ig == 0 {
		goto cW
	}
	aJ = dj
	bP = dk
cX:
	ij = m.G1
	dl = 0
	if base.B2i32(ij == dl)|base.B2i32(bO == dl) != 0 {
		goto cY
	}
	af = aJ
cZ:
	im = m.G1
	if im == 0 {
		goto c0
	}
c1:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bO == 1) != 0 {
		goto c2
	}
c3:
	ip = m.G1
	if ip == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iz = m.G1
	if iz == 1 {
		k = ae
		l = bL
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 13
		goto a
	}
	ag = dp
	goto aw
cS:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 16
	h5 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(h5)))
	mA = *(*float64)(unsafe.Add(a, uint32(bN)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	cs = mA
	dj = h7
	dk = h6
	goto cT
j:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = do
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*float64)(unsafe.Add(a, uint32(bQ))) = cs
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = bP
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 16
	dp = 0
	goto i
cU:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	bO = ie
	goto cV
cW:
	ih = *(*int32)(unsafe.Add(a, _consts[28]))
	ii = *(*int32)(unsafe.Add(a, _consts[6]))
	aJ = ii
	bP = ih
	goto cX
cY:
	m.StepsLeft = b - 1
	ik = Fn1440(m, aJ, bP, 4, 16)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		dn = aJ
		do = 0
		goto j
	}
	af = ik
	goto cZ
c0:
	*(*float64)(unsafe.Add(a, uint32(af+8))) = cs
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn4765(m, af)
	a = m.M
	b = m.StepsLeft
	dm = 1
	io = m.G1
	if io == dm {
		dn = af
		do = dm
		goto j
	}
	goto c3
c4:
	dp = af
	goto i
ax:
	m.StepsLeft = b - 1
	iB = Fn1661(m, c, ae, ag)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		k = ae
		l = ag
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 14
		goto a
	}
	dq = iB
	goto ay
az:
	iE = *(*int32)(unsafe.Add(a, _consts[30]))
	aK = iE
	goto aA
aB:
	dr = iF
	goto aC
aD:
	bR = aK
	bS = ag
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(h == 15) != 0 {
		goto c6
	}
	T = bR
c7:
	iJ = m.G1
	if iJ == 0 {
		goto c8
	}
	dt = bS
c9:
	aL = T
	bT = dt
	goto aE
c6:
	m.StepsLeft = b - 1
	iH = Fn4342(m, 16876993, 13)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		k = bR
		l = bS
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 15
		goto a
	}
	T = iH
	goto c7
c8:
	*(*int32)(unsafe.Add(a, _consts[30])) = T
	ds = base.B2i32(T == 0)
	if T == 0 {
		bR = T
		bS = ds
		goto c5
	}
	dt = ds
	goto c9
aF:
	m.StepsLeft = b - 1
	iL = Fn4347(m, aL)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		k = aL
		l = bT
		n = g
		o = y
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 16
		goto a
	}
	ah = iL
	goto aG
aH:
	du = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ai = du
	J = base.B2i32(1073741823 < uint32(du))
	goto aI
aK:
	bU = 0
	iQ = m.G1
	if iQ == 2 {
		goto da
	}
	aM = ai
	dw = bU
	dx = bU
db:
	iY = m.G1
	if iY == 2 {
		goto dc
	}
	bW = bU
dd:
	i5 = m.G1
	if i5 == 0 {
		goto de
	}
	aN = dw
	bX = dx
df:
	i8 = m.G1
	dy = 0
	if base.B2i32(i8 == dy)|base.B2i32(bW == dy) != 0 {
		goto dg
	}
	D = aN
dh:
	jb = m.G1
	if jb == 0 {
		goto di
	}
dj:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(bW == 1) != 0 {
		goto dk
	}
dl:
	jf = m.G1
	if jf == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jq = m.G1
	if jq == 1 {
		k = ah
		l = ai
		n = g
		o = J
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 17
		goto a
	}
	dF = dE
	goto aL
da:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 12
	iU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(bV)))
	iW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	aM = iV
	dw = iX
	dx = iW
	goto db
l:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = dD
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aM
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bX
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 12
	dE = 0
	goto k
dc:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	bW = i4
	goto dd
de:
	i6 = *(*int32)(unsafe.Add(a, _consts[5]))
	i7 = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = i7
	bX = i6
	goto df
dg:
	m.StepsLeft = b - 1
	i9 = Fn1440(m, aN, bX, 10, 20)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		dC = aN
		dD = 0
		goto l
	}
	D = i9
	goto dh
di:
	jc = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = jc&-253953 | 57344
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn4765(m, D)
	a = m.M
	b = m.StepsLeft
	dz = 1
	je = m.G1
	if je == dz {
		dC = D
		dD = dz
		goto l
	}
	goto dl
dm:
	dA = *(*int32)(unsafe.Add(a, uint32(D)))
	if dA&16384 != 0 {
		goto dn
	}
	jg = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = aM
	dB = 1
do:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = dB
	dE = D
	goto k
dn:
	*(*int32)(unsafe.Add(a, uint32(D))) = dA&-229377 | 32768
	dB = aM
	goto do
aM:
	m.StepsLeft = b - 1
	js = Fn1661(m, c, ah, aj)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		k = ah
		l = aj
		n = g
		o = J
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 18
		goto a
	}
	dG = js
	goto aN
aO:
	jv = *(*int32)(unsafe.Add(a, _consts[31]))
	aO = jv
	goto aP
aQ:
	dH = jw
	goto aR
aS:
	bZ = aO
	b0 = aj
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 19) != 0 {
		goto dq
	}
	U = bZ
dr:
	jA = m.G1
	if jA == 0 {
		goto ds
	}
	dJ = b0
dt:
	aP = U
	b1 = dJ
	goto aT
dq:
	m.StepsLeft = b - 1
	jy = Fn4342(m, 16876840, 15)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		k = bZ
		l = b0
		n = g
		o = J
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 19
		goto a
	}
	U = jy
	goto dr
ds:
	*(*int32)(unsafe.Add(a, _consts[31])) = U
	dI = base.B2i32(U == 0)
	if U == 0 {
		bZ = U
		b0 = dI
		goto dp
	}
	dJ = dI
	goto dt
aU:
	m.StepsLeft = b - 1
	jC = Fn4347(m, aP)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		k = aP
		l = b1
		n = g
		o = J
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 20
		goto a
	}
	ak = jC
	goto aV
aW:
	dK = *(*int32)(unsafe.Add(a, uint32(g+32)))
	al = dK
	K = base.B2i32(1073741823 < uint32(dK))
	goto aX
aZ:
	b2 = 0
	jH = m.G1
	if jH == 2 {
		goto du
	}
	aQ = al
	dM = b2
	dN = b2
dv:
	jP = m.G1
	if jP == 2 {
		goto dw
	}
	b4 = b2
dx:
	jW = m.G1
	if jW == 0 {
		goto dy
	}
	aR = dM
	b5 = dN
dz:
	jZ = m.G1
	dO = 0
	if base.B2i32(jZ == dO)|base.B2i32(b4 == dO) != 0 {
		goto dA
	}
	E = aR
dB:
	j2 = m.G1
	if j2 == 0 {
		goto dC
	}
dD:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(b4 == 1) != 0 {
		goto dE
	}
dF:
	j6 = m.G1
	if j6 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kh = m.G1
	if kh == 1 {
		k = ak
		l = al
		n = g
		o = K
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 21
		goto a
	}
	dV = dU
	goto a0
du:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 12
	jL = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(b3)))
	jN = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aQ = jM
	dM = jO
	dN = jN
	goto dv
n:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = dT
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b5
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 12
	dU = 0
	goto m
dw:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	b4 = jV
	goto dx
dy:
	jX = *(*int32)(unsafe.Add(a, _consts[5]))
	jY = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = jY
	b5 = jX
	goto dz
dA:
	m.StepsLeft = b - 1
	j0 = Fn1440(m, aR, b5, 10, 20)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		dS = aR
		dT = 0
		goto n
	}
	E = j0
	goto dB
dC:
	j3 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j3&-253953 | 57344
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn4765(m, E)
	a = m.M
	b = m.StepsLeft
	dP = 1
	j5 = m.G1
	if j5 == dP {
		dS = E
		dT = dP
		goto n
	}
	goto dF
dG:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if dQ&16384 != 0 {
		goto dH
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = aQ
	dR = 1
dI:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = dR
	dU = E
	goto m
dH:
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ&-229377 | 32768
	dR = aQ
	goto dI
a1:
	m.StepsLeft = b - 1
	kj = Fn1661(m, c, ak, am)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		k = ak
		l = am
		n = g
		o = K
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 22
		goto a
	}
	dW = kj
	goto a2
a3:
	km = *(*int32)(unsafe.Add(a, _consts[32]))
	aS = km
	goto a4
a5:
	dX = kn
	goto a6
a7:
	b7 = aS
	b8 = am
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(h == 23) != 0 {
		goto dK
	}
	V = b7
dL:
	kr = m.G1
	if kr == 0 {
		goto dM
	}
	dZ = b8
dN:
	aT = V
	b9 = dZ
	goto a8
dK:
	m.StepsLeft = b - 1
	kp = Fn4342(m, 16870692, 18)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		k = b7
		l = b8
		n = g
		o = K
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 23
		goto a
	}
	V = kp
	goto dL
dM:
	*(*int32)(unsafe.Add(a, _consts[32])) = V
	dY = base.B2i32(V == 0)
	if V == 0 {
		b7 = V
		b8 = dY
		goto dJ
	}
	dZ = dY
	goto dN
a9:
	m.StepsLeft = b - 1
	kt = Fn4347(m, aT)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		k = aT
		l = b9
		n = g
		o = K
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 24
		goto a
	}
	an = kt
	goto ba
bb:
	d0 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	ao = d0
	z = base.B2i32(1073741823 < uint32(d0))
	goto bc
be:
	ca = 0
	ky = m.G1
	if ky == 2 {
		goto dO
	}
	aU = ao
	d2 = ca
	d3 = ca
dP:
	kG = m.G1
	if kG == 2 {
		goto dQ
	}
	cc = ca
dR:
	kN = m.G1
	if kN == 0 {
		goto dS
	}
	aV = d2
	cd = d3
dT:
	kQ = m.G1
	d4 = 0
	if base.B2i32(kQ == d4)|base.B2i32(cc == d4) != 0 {
		goto dU
	}
	F = aV
dV:
	kT = m.G1
	if kT == 0 {
		goto dW
	}
dX:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(cc == 1) != 0 {
		goto dY
	}
dZ:
	kX = m.G1
	if kX == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k8 = m.G1
	if k8 == 1 {
		k = an
		l = ao
		n = g
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 25
		goto a
	}
	eb = ea
	goto bf
dO:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 12
	kC = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(cb)))
	kE = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	aU = kD
	d2 = kF
	d3 = kE
	goto dP
p:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = d9
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aU
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = cd
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 12
	ea = 0
	goto o
dQ:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	cc = kM
	goto dR
dS:
	kO = *(*int32)(unsafe.Add(a, _consts[5]))
	kP = *(*int32)(unsafe.Add(a, _consts[6]))
	aV = kP
	cd = kO
	goto dT
dU:
	m.StepsLeft = b - 1
	kR = Fn1440(m, aV, cd, 10, 20)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		d8 = aV
		d9 = 0
		goto p
	}
	F = kR
	goto dV
dW:
	kU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = kU&-253953 | 57344
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn4765(m, F)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	kW = m.G1
	if kW == d5 {
		d8 = F
		d9 = d5
		goto p
	}
	goto dZ
d0:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d6&16384 != 0 {
		goto d1
	}
	kY = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = aU
	d7 = 1
d2:
	*(*int32)(unsafe.Add(a, uint32(F+8))) = d7
	ea = F
	goto o
d1:
	*(*int32)(unsafe.Add(a, uint32(F))) = d6&-229377 | 32768
	d7 = aU
	goto d2
bg:
	m.StepsLeft = b - 1
	la = Fn1661(m, c, an, ap)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		k = an
		l = ap
		n = g
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 26
		goto a
	}
	ec = la
	goto bh
bi:
	ld = *(*int32)(unsafe.Add(a, _consts[33]))
	aW = ld
	goto bj
bk:
	ed = le
	goto bl
bm:
	cf = aW
	cg = ap
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(h == 27) != 0 {
		goto d4
	}
	W = cf
d5:
	li = m.G1
	if li == 0 {
		goto d6
	}
	ef = cg
d7:
	aX = W
	ch = ef
	goto bn
d4:
	m.StepsLeft = b - 1
	lg = Fn4342(m, 16870711, 13)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		k = cf
		l = cg
		n = g
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 27
		goto a
	}
	W = lg
	goto d5
d6:
	*(*int32)(unsafe.Add(a, _consts[33])) = W
	ee = base.B2i32(W == 0)
	if W == 0 {
		cf = W
		cg = ee
		goto d3
	}
	ef = ee
	goto d7
bo:
	m.StepsLeft = b - 1
	lk = Fn4347(m, aX)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		k = aX
		l = ch
		n = g
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 28
		goto a
	}
	aq = lk
	goto bp
bq:
	eg = *(*int32)(unsafe.Add(a, uint32(g+36)))
	aY = base.B2i32(1073741823 < uint32(eg))
	ar = eg
	goto br
bs:
	eh = 1
	ei = ar << (uint(eh) % 32)
	a1 = ei
	I = ei | eh
	goto bv
bt:
	ci = 0
	lp = m.G1
	if lp == 2 {
		goto d8
	}
	aZ = ar
	ej = ci
	ek = ci
d9:
	lx = m.G1
	if lx == 2 {
		goto ea
	}
	ck = ci
eb:
	lE = m.G1
	if lE == 0 {
		goto ec
	}
	a0 = ej
	cl = ek
ed:
	lH = m.G1
	el = 0
	if base.B2i32(lH == el)|base.B2i32(ck == el) != 0 {
		goto ee
	}
	G = a0
ef:
	lK = m.G1
	if lK == 0 {
		goto eg
	}
eh:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(ck == 1) != 0 {
		goto ei
	}
ej:
	lO = m.G1
	if lO == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lZ = m.G1
	if lZ == 1 {
		k = aq
		l = aY
		n = ar
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 29
		goto a
	}
	es = er
	goto bu
d8:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 12
	lt = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(cj)))
	lv = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aZ = lu
	ej = lw
	ek = lv
	goto d9
r:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = eq
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aZ
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = cl
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 12
	er = 0
	goto q
ea:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	ck = lD
	goto eb
ec:
	lF = *(*int32)(unsafe.Add(a, _consts[5]))
	lG = *(*int32)(unsafe.Add(a, _consts[6]))
	a0 = lG
	cl = lF
	goto ed
ee:
	m.StepsLeft = b - 1
	lI = Fn1440(m, a0, cl, 10, 20)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		ep = a0
		eq = 0
		goto r
	}
	G = lI
	goto ef
eg:
	lL = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = lL&-253953 | 57344
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn4765(m, G)
	a = m.M
	b = m.StepsLeft
	em = 1
	lN = m.G1
	if lN == em {
		ep = G
		eq = em
		goto r
	}
	goto ej
ek:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if en&16384 != 0 {
		goto el
	}
	lP = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = aZ
	eo = 1
em:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = eo
	er = G
	goto q
el:
	*(*int32)(unsafe.Add(a, uint32(G))) = en&-229377 | 32768
	eo = aZ
	goto em
bw:
	m.StepsLeft = b - 1
	l2 = Fn1661(m, c, aq, I)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		k = aq
		l = a1
		n = I
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 30
		goto a
	}
	et = l2
	goto bx
by:
	l5 = *(*int32)(unsafe.Add(a, _consts[34]))
	a2 = l5
	goto bz
bA:
	eu = l6
	goto bB
bC:
	cn = a2
	co = a1
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(h == 31) != 0 {
		goto eo
	}
	X = cn
ep:
	ma = m.G1
	if ma == 0 {
		goto eq
	}
	ew = co
er:
	a3 = X
	as = ew
	goto bD
eo:
	m.StepsLeft = b - 1
	l8 = Fn4342(m, 16883130, 12)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		k = cn
		l = co
		n = I
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 31
		goto a
	}
	X = l8
	goto ep
eq:
	*(*int32)(unsafe.Add(a, _consts[34])) = X
	ev = base.B2i32(X == 0)
	if X == 0 {
		cn = X
		co = ev
		goto en
	}
	ew = ev
	goto er
bE:
	m.StepsLeft = b - 1
	mc = Fn4347(m, a3)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		k = a3
		l = as
		n = I
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 32
		goto a
	}
	a4 = mc
	goto bF
bG:
	m.StepsLeft = b - 1
	mf = Fn1661(m, c, a4, 6)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		k = a4
		l = as
		n = I
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 33
		goto a
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	mi = Fn183(m, d, c)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		k = a4
		l = as
		n = I
		o = z
		p = c
		q = f
		r = e
		s = d
		t = i
		u = j
		w = x
		v = 34
		goto a
	}
	goto bJ
bK:
	cp = f + 1
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	ml = base.B2i32(uint32(cp) < uint32(ex))
	if uint32(cp) < uint32(ex) {
		cE = ml
		cF = as
		cG = I
		O = z
		bp = c
		f = cp
		H = x
		goto C
	}
	goto d
bL:
	m.StepsLeft = b
	return d
}
func Fn1607(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, gF, gG, gH, gI, gJ, p, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, b, aG, dV, U, cx, dW, Z, R, dX int32
	var aa, ab, ac, dY, V, ad, ae, g0, g1, g2, g3, g4, g5, g6, w, g7 int32
	var g8, aH, g9, cy, ha, cz, cA, cB, hb, dZ, d0, hc, hd, cC, d1, he int32
	var d2, hf, d3, cD, d, W, cE, hg, hh, hi, be, aI, hj, d4, d5, hk int32
	var hl, hm, hn, ho, bf, hp, hq, hr, hs, cF, cG, aJ, d6, ht, hu, hv int32
	var hw, hx, hy, hz, d7, hA, hB, cH, cI, hC, d8, hD, hE, d9, hF, hG int32
	var hH, hI, hJ, hK, hL, bg, hM, hN, hO, ea, hP, cJ, hQ, eb, aK, hR int32
	var hS, bh, hT, ec, ed, hU, cK, hV, ee, bi, bj, hW, hX, ef, hY, az int32
	var hZ, h0, ak, h1, aA, h2, aB, eg, bk, h3, cL, eh, cM, cN, ei, ej int32
	var ek, el, em, en, af, L, X, N, h4, eo, bl, al, h5, ep, h6, bm int32
	var aL, h7, eq, h8, h9, ia, ib, ic, bn, id, ie, ig, ih, cO, cP, aM int32
	var er, ii, ij, ik, il, im, in, io, es, ip, iq, cQ, cR, ir, et, is int32
	var it, eu, iu, iv, iw, ix, iy, iz, iA, bo, iB, iC, iD, ev, iE, cS int32
	var iF, ew, ex, iG, iH, bp, aN, iI, ey, iJ, iK, iL, iM, iN, bq, iO int32
	var iP, iQ, iR, cT, cU, aO, ez, iS, iT, iU, iV, iW, iX, iY, eA, iZ int32
	var i0, cV, cW, i1, eB, i2, i3, eC, i4, i5, i6, i7, i8, i9, ja, br int32
	var jb, jc, jd, eD, je, cX, jf, eE, eF, bs, as, O, jg, bt, jh, cY int32
	var aP, ji, jj, jk, jl, jm, jn, jo, jp, cZ, c0, bu, am, aQ, an, at int32
	var q, r, jq, jr, c1, eG, eH, js, jt, eI, eJ, ju, bv, e, jv, bw int32
	var bx, jw, eK, jx, jy, jz, jA, jB, by, jC, jD, jE, jF, c2, c3, aR int32
	var eL, jG, jH, jI, jJ, jK, jL, jM, eM, jN, jO, c4, c5, jP, eN, jQ int32
	var jR, eO, jS, jT, jU, jV, jW, jX, jY, bz, jZ, j0, j1, eP, j2, eQ int32
	var j3, eR, aS, eS, j4, eT, bA, c6, bB, j5, j6, c7, eU, eV, j7, j8 int32
	var eW, eX, j9, bC, f, ka, bD, bE, kb, eY, kc, kd, ke, kf, kg, bF int32
	var kh, ki, kj, kk, c8, c9, aT, eZ, kl, km, kn, ko, kp, kq, kr, e0 int32
	var ks, kt, da, db, ku, e1, kv, kw, e2, kx, ky, kz, kA, kB, kC, kD int32
	var bG, kE, kF, kG, e3, kH, e4, kI, kJ, e5, e6, aU, dc, P, kK, e7 int32
	var dd, bH, au, kL, kM, de, e8, e9, kN, kO, fa, fb, kP, bI, g, kQ int32
	var bJ, bK, kR, fc, kS, kT, kU, kV, kW, bL, kX, kY, kZ, k0, df, dg int32
	var aV, fd, k1, k2, k3, k4, k5, k6, k7, fe, k8, k9, dh, di, la, ff int32
	var lb, lc, fg, ld, le, lf, lg, lh, li, lj, bM, lk, ll, lm, fh, ln int32
	var fi, lo, fj, fk, fl, fm, av, dj, fn, lp, aW, s, t, lq, fo, lr int32
	var ls, lt, fp, fq, lu, bN, S, lv, lw, lx, dk, fr, fs, ly, lz, ft int32
	var fu, lA, bO, h, lB, bP, bQ, lC, fv, lD, lE, lF, lG, lH, bR, lI int32
	var lJ, lK, lL, dl, dm, aX, fw, lM, lN, lO, lP, lQ, lR, lS, fx, lT int32
	var lU, dn, do, lV, fy, lW, lX, fz, lY, lZ, l2, l3, l4, l5, l6, bS int32
	var l7, l8, l9, fA, ma, fB, mb, fC, ao, dp, dq, mc, fD, aC, aY, Q int32
	var aD, md, me, dr, fE, fF, mf, mg, fG, fH, mh, bT, i, mi, bU, bV int32
	var mj, fI, mk, ml, mm, mn, mo, bW, mp, mq, mr, ms, ds, dt, aZ, fJ int32
	var mt, mu, mv, mw, mx, my, mz, fK, mA, mB, du, dv, mC, fL, mD, mE int32
	var fM, mF, mG, mH, mI, mJ, mK, mL, bX, mM, mN, mO, fN, mP, fO, mQ int32
	var mR, fP, fQ, Y, a0, T, mS, bY, mT, bZ, aw, mU, fR, mV, dw, fS int32
	var fT, mW, mX, fU, fV, mY, b0, j, mZ, b1, b2, m0, fW, m1, m2, m3 int32
	var m4, m5, b3, m6, m7, m8, m9, dx, dy, a1, fX, na, nb, nc, nd, ne int32
	var nf, ng, fY, nh, ni, dz, dA, nj, fZ, nk, nl, f0, nm, nn, no, np int32
	var nq, nr, ns, b4, nt, nu, nv, f1, nw, f2, nx, f3, ap, aE, ax, ny int32
	var nz, dB, f4, f5, nA, nB, f6, f7, nC, b5, k, nD, b6, b7, nE, f8 int32
	var nF, nG, nH, nI, nJ, b8, nK, nL, nM, nN, dC, dD, b9, f9, nO, nP int32
	var nQ, nR, nS, nT, nU, ga, nV, nW, dE, dF, nX, gb, nY, nZ, n0, n1 int32
	var n2, n3, n4, n5, n6, ca, n7, n8, n9, oa, ob, gc, aq, ag, ah, ai int32
	var aj, oc, ay, od, dG, gd, ge, oe, of, gf, gg, og, cb, l, oh, cc int32
	var cd, dH, oi, gh, oj, ok, ol, om, on, ce, oo, op, oq, or, dI, dJ int32
	var a2, gi, os, ot, ou, ov, ow, ox, oy, gj, oz, oA, dK, dL, oB, gk int32
	var oC, oD, gl, oE, oF, oG, oH, oI, oJ, oK, cf, oL, oM, oN, gm, oO int32
	var gn, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, oP, gp, aF int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, oQ, oR, gq, dM, oS int32
	var gr, oT, dN, oU, oV, dO, gs, gt, oW, oX, gu, gv, oY, cs, n, ar int32
	var oZ, dP, gw, gx, o0, o1, gy, gz, o2, ct, o, o3, dQ, o4, gA, o5 int32
	var o6, o7, o8, o9, cu, pa, pb, pc, pd, dR, dS, cv, gB, pe, pf, pg int32
	var ph, pi, pj, pk, gC, pl, pm, dT, dU, pn, gD, po, pp, pq, pr, ps int32
	var pt, pu, pv, pw, cw, px, py, pz, pA, pB, gE, pC, pD, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, pE, pF, pG, pH, pI int32
	var pJ, u, pK, pL, pM int32
	_, _ = nY, po
	v = 0
	gF = m.G1
	if gF == 2 {
		goto ab
	}
	b = l0
	aG = l1
	dV = v
	U = v
	cx = v
	dW = v
	Z = v
	R = v
	dX = v
	aa = v
	ab = v
	ac = v
	dY = v
	V = v
	ad = v
	ae = v
ac:
	g0 = m.G1
	if g0 == 2 {
		goto ad
	}
	w = v
ae:
	g7 = m.G1
	if g7 == 0 {
		goto af
	}
	cD = dV
	d = dW
	W = dX
	cE = dY
ag:
	hg = m.G1
	if hg == 0 {
		goto ah
	}
	be = cD
	aI = cx
ai:
	hj = m.G1
	d4 = 0
	if base.B2i32(hj == d4)|base.B2i32(w == d4) != 0 {
		goto aj
	}
	cJ = be
ak:
	hQ = m.G1
	if hQ == 0 {
		cg = cJ
		ch = U
		ci = aI
		cj = Z
		ck = R
		cl = W
		cm = aa
		cn = ab
		co = ac
		cp = V
		cq = ad
		cr = ae
		goto x
	}
	eb = cJ
	aK = aI
al:
	hR = m.G1
	if hR == 0 {
		goto am
	}
	bh = eb
an:
	hT = m.G1
	if hT == 0 {
		goto ao
	}
	bi = bh
	bj = aK
ap:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(w == 1) != 0 {
		goto aq
	}
	az = bi
ar:
	hZ = m.G1
	if hZ == 0 {
		goto as
	}
	ek = az
	el = U
	em = bj
	en = R
at:
	af = ek
	L = el
	X = em
	N = en
l:
	h4 = m.G1
	if h4 == 0 {
		goto au
	}
	bl = af
	al = W
av:
	h5 = m.G1
	if h5 == 0 {
		goto aw
	}
	bm = bl
	aL = X
ax:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(w == 2) != 0 {
		goto ay
	}
	cS = bm
az:
	iF = m.G1
	if iF == 0 {
		cg = cS
		ch = L
		ci = aL
		cj = Z
		ck = N
		cl = al
		cm = aa
		cn = ab
		co = ac
		cp = V
		cq = ad
		cr = ae
		goto x
	}
	ew = cS
	ex = aL
aA:
	iG = m.G1
	if iG == 0 {
		goto aB
	}
	bp = ew
	aN = ex
aC:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(w == 3) != 0 {
		goto aD
	}
	cX = bp
aE:
	jf = m.G1
	if jf == 0 {
		cg = cX
		ch = L
		ci = aN
		cj = Z
		ck = N
		cl = al
		cm = aa
		cn = ab
		co = ac
		cp = V
		cq = ad
		cr = ae
		goto x
	}
	eE = cX
	eF = L
	bs = aN
	as = N
	O = al
aF:
	jg = m.G1
	if jg == 0 {
		goto aG
	}
	cZ = eE
	c0 = eF
	bu = bs
	am = Z
	aQ = aa
	an = ab
	at = ac
	q = ad
	r = ae
aH:
	jq = m.G1
	if jq == 0 {
		goto aI
	}
	bw = cZ
	bx = bu
aJ:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(w == 4) != 0 {
		goto aK
	}
	eQ = bw
aL:
	j3 = m.G1
	if j3 != 0 {
		goto aM
	}
	eR = 1
aN:
	aS = eR
	eS = bx
aO:
	j4 = m.G1
	if j4 == 0 {
		goto aP
	}
	bA = c0
	c6 = eS
	bB = V
aQ:
	j5 = m.G1
	if j5 == 0 {
		goto aR
	}
	bD = c6
	bE = bB
aS:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(w == 5) != 0 {
		goto aT
	}
	e4 = bD
aU:
	kI = m.G1
	if kI == 0 {
		goto aV
	}
	e5 = aS
	e6 = e4
aW:
	aU = e5
	dc = e6
	P = bE
aX:
	kK = m.G1
	if kK == 0 {
		goto aY
	}
	dd = bA
	bH = dc
	au = aQ
aZ:
	kL = m.G1
	if kL == 0 {
		goto a0
	}
	bJ = dd
	bK = bH
a1:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(w == 6) != 0 {
		goto a2
	}
	fi = bK
a3:
	lo = m.G1
	if lo == 0 {
		goto a4
	}
	fk = aU
	fl = bJ
	fm = fi
a5:
	av = fk
	dj = fl
	fn = fm
a6:
	lp = m.G1
	if lp == 0 {
		goto a7
	}
	aW = dj
	s = fn
	t = as
a8:
	lq = m.G1
	if aW != 0 {
		goto a9
	}
	fo = 1
ba:
	if fo != 0 {
		goto bb
	}
	fq = aW
bc:
	lu = m.G1
	if lu == 0 {
		goto bd
	}
	bN = fq
	S = at
be:
	lv = m.G1
	if lv == 0 {
		goto bf
	}
	bP = bN
	bQ = au
bg:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(w == 8) != 0 {
		goto bh
	}
	fB = bP
bi:
	mb = m.G1
	if mb != 0 {
		goto bj
	}
	fC = av + 1
bk:
	ao = fC
	dp = fB
	dq = bQ
D:
	mc = m.G1
	if mc == 0 {
		goto bl
	}
	aC = dp
	aY = am
	Q = dq
	aD = an
bm:
	md = m.G1
	if md == 0 {
		goto bn
	}
	bU = aY
	bV = aD
bo:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(w == 9) != 0 {
		goto bp
	}
	fO = bU
bq:
	mQ = m.G1
	if mQ == 0 {
		goto br
	}
	fP = ao
	fQ = fO
bs:
	Y = fP
	a0 = fQ
	T = bV
y:
	mS = m.G1
	if mS != 0 {
		goto bt
	}
	bY = base.B2i32(a0&1024 == 0)
bu:
	mT = m.G1
	if mT == 0 {
		goto bv
	}
	bZ = aC
	aw = bY
bw:
	mU = m.G1
	if mU == 0 {
		goto bx
	}
	b1 = bZ
	b2 = S
by:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(w == 10) != 0 {
		goto bz
	}
	f2 = b1
bA:
	nx = m.G1
	if nx != 0 {
		goto bB
	}
	f3 = Y + 1
bC:
	ap = f3
	aE = f2
	ax = b2
z:
	ny = m.G1
	if ny == 0 {
		goto bD
	}
	b6 = aE
	b7 = t
bE:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(w == 11) != 0 {
		goto bF
	}
bG:
	ob = m.G1
	if ob != 0 {
		goto bH
	}
	gc = ap + 1
bI:
	aq = gc
	ag = b6
	ah = aw
	ai = b7
	aj = ax
A:
	oc = m.G1
	if oc == 0 {
		goto bJ
	}
	cc = aq
	cd = s
	dH = O
bK:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(w == 12) != 0 {
		goto bL
	}
	gn = cc
bM:
	cg = gn
	ch = ag
	ci = cd
	cj = ah
	ck = ai
	cl = dH
	cm = Q
	cn = T
	co = aj
	cp = P
	cq = q
	cr = r
x:
	oP = m.G1
	if oP != 0 {
		goto bN
	}
	gp = 1
bO:
	aF = gp
	a3 = ch
	a4 = ci
	a5 = cj
	a6 = ck
	a7 = cl
	a8 = cm
	a9 = cn
	ba = co
	bb = cp
	bc = cq
	bd = cr
m:
	oQ = m.G1
	if oQ == 0 {
		goto bP
	}
	dN = aF
bQ:
	oU = m.G1
	if oU == 0 {
		goto bR
	}
	dQ = b
bS:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(w == 13) != 0 {
		goto bT
	}
bU:
	pB = m.G1
	if pB == 0 {
		goto bV
	}
E:
	pD = m.G1
	if pD == 0 {
		goto bW
	}
bX:
	m.StepsLeft = c
	return
ab:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + -64
	gJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	gL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(p)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	gR = *(*int32)(unsafe.Add(a, uint32(p)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(p)+36))
	gT = *(*int32)(unsafe.Add(a, uint32(p)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(p)+44))
	gV = *(*int32)(unsafe.Add(a, uint32(p)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(p)+52))
	gX = *(*int32)(unsafe.Add(a, uint32(p)+56))
	gY = *(*int32)(unsafe.Add(a, uint32(p)+60))
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = gK
	aG = gZ
	dV = gL
	U = gM
	cx = gN
	dW = gO
	Z = gQ
	R = gP
	dX = gR
	aa = gS
	ab = gT
	ac = gU
	dY = gV
	V = gW
	ad = gX
	ae = gY
	goto ac
k:
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = K
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = cE
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = J
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - -64
	m.StepsLeft = c
	return
ad:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	w = g6
	goto ae
af:
	g8 = m.G0
	aH = g8 - 192
	m.G0 = aH
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+188)) = cy
	ha = *(*int32)(unsafe.Add(a, _consts[21]))
	if ha == cy {
		goto bY
	}
	d3 = cy
bZ:
	cD = base.B2i32(b == 0)
	d = aH
	W = g9
	cE = d3
	goto ag
bY:
	cz = *(*int32)(unsafe.Add(a, _consts[8]))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+32)))
	cB = *(*int32)(unsafe.Add(a, _consts[21]))
	if cB == 0 {
		goto b0
	}
	if cB != cA {
		cC = cB
		goto B
	}
C:
	d1 = cz + 36
	he = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = he + 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	*(*int32)(unsafe.Add(a, uint32(aH+188))) = d2
	hf = *(*int32)(unsafe.Add(a, uint32(aH)+188))
	d3 = hf
	goto bZ
B:
	*(*int32)(unsafe.Add(a, uint32(cz+32))) = cC
	goto C
b1:
	d0 = dZ + 12
	hc = *(*int32)(unsafe.Add(a, uint32(d0)))
	if cA == hc {
		goto C
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d0)))
	cC = hd
	goto B
b0:
	hb = *(*int32)(unsafe.Add(a, _consts[6]))
	dZ = *(*int32)(unsafe.Add(a, uint32(hb+28)))
	if dZ != 0 {
		goto b1
	}
	if cA != 0 {
		cC = 0
		goto B
	}
	goto C
ah:
	if cD == 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	hi = *(*int32)(unsafe.Add(a, _consts[35]))
	be = hi
	aI = d + 16
	goto ai
b2:
	hh = base.B2i32(b&3 == 0)
	if b&3 == 0 {
		eb = hh
		aK = cx
		goto al
	}
	goto b3
aj:
	d5 = 0
	hk = m.G1
	if hk == 2 {
		goto b4
	}
	cF = be
	cG = 16934320
	aJ = aI
	d6 = d5
b5:
	ht = m.G1
	if ht == 2 {
		goto b6
	}
	d7 = d5
b7:
	hA = m.G1
	if hA == 0 {
		goto b8
	}
	cI = d6
b9:
	hC = m.G1
	d8 = 0
	if base.B2i32(hC == d8)|base.B2i32(d7 == d8) != 0 {
		goto ca
	}
	d9 = aJ
cb:
	hF = m.G1
	if hF == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	hP = m.G1
	if hP == 1 {
		x = b
		y = be
		z = U
		A = aI
		B = Z
		C = R
		D = W
		E = aa
		F = ab
		G = ac
		H = V
		I = ad
		J = ae
		K = 0
		goto k
	}
	cJ = ea
	goto ak
b4:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 16
	ho = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bf)))
	hq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	cF = hp
	cG = hq
	aJ = hr
	d6 = hs
	goto b5
cd:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cF
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cI
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	ea = 0
	goto F
b6:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	d7 = hz
	goto b7
b8:
	hB = m.G0
	cH = hB - 16
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aJ
	cI = cH
	goto b9
ca:
	m.StepsLeft = c - 1
	hD = Fn5876(m, cF, cG, aJ)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto cd
	}
	d9 = hD
	goto cb
cc:
	m.G0 = cI + 16
	ea = d9
	goto F
am:
	hS = *(*int32)(unsafe.Add(a, uint32(W+444)))
	bh = base.B2i32(uint32(b) < uint32(hS))
	goto an
ao:
	if bh != 0 {
		af = bh
		L = U
		X = aK
		N = R
		goto l
	}
	ec = base.I32_rem_u_s(b, int32(20))
	if ec != 0 {
		af = ec
		L = U
		X = aK
		N = R
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(W+448)))
	hU = base.B2i32(uint32(ed) < uint32(b))
	if uint32(ed) < uint32(b) {
		af = hU
		L = U
		X = aK
		N = R
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(W+432)))
	if cK != 0 {
		goto ce
	}
	ee = 0
cf:
	bi = ee
	bj = cK + 8
	goto ap
ce:
	hV = *(*int32)(unsafe.Add(a, uint32(cK)))
	ee = hV
	goto cf
aq:
	m.StepsLeft = c - 1
	hX = Fn6027(m, b, bj, bi, 4, 939)
	a = m.M
	c = m.StepsLeft
	ef = 1
	hY = m.G1
	if hY == ef {
		x = b
		y = bi
		z = U
		A = bj
		B = Z
		C = R
		D = W
		E = aa
		F = ab
		G = ac
		H = V
		I = ad
		J = ae
		K = ef
		goto k
	}
	az = hX
	goto ar
as:
	h0 = base.B2i32(az == 0)
	if az == 0 {
		af = az
		L = U
		X = h0
		N = R
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(az)))
	h1 = base.B2i32(ak == 0)
	if ak == 0 {
		af = ak
		L = U
		X = h1
		N = R
		goto l
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	h2 = base.B2i32(aA == 0)
	if aA == 0 {
		af = ak
		L = h2
		X = aA
		N = R
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	eg = base.B2i32(uint32(b) < uint32(aB))
	if uint32(b) < uint32(aB) {
		af = ak
		L = eg
		X = aA
		N = aB
		goto l
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	h3 = base.B2i32(uint32(aB+aA*bk) <= uint32(b))
	if uint32(aB+aA*bk) <= uint32(b) {
		af = bk
		L = eg
		X = h3
		N = aB
		goto l
	}
	cL = b & 65535
	eh = 20
	cM = base.I32_div_u_s(cL, eh)
	cN = cM * eh & 65532
	ei = base.I32_rem_u_s(cN, bk)
	ej = base.B2i32(ei == 0)
	if ei == 0 {
		eE = ej
		eF = cN
		bs = cL
		as = cM
		O = W
		goto aF
	}
	ek = ej
	el = cN
	em = cL
	en = cM
	goto at
au:
	eo = *(*int32)(unsafe.Add(a, uint32(W+396)))
	bl = base.B2i32(eo == 0)
	al = eo
	goto av
aw:
	if bl != 0 {
		ew = bl
		ex = X
		goto aA
	}
	ep = *(*int32)(unsafe.Add(a, uint32(al+24)))
	if base.B2i32(uint32(ep) <= uint32(b))&base.B2i32(uint32(b) < uint32(ep+65536)) != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = al
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
		h6 = *(*int32)(unsafe.Add(a, _consts[35]))
		bm = h6
		aL = d + 48
		goto ax
	}
cg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	goto cg
ay:
	eq = 0
	h8 = m.G1
	if h8 == 2 {
		goto ch
	}
	cO = bm
	cP = 16935107
	aM = aL
	er = eq
ci:
	ii = m.G1
	if ii == 2 {
		goto cj
	}
	es = eq
ck:
	ip = m.G1
	if ip == 0 {
		goto cl
	}
	cR = er
cm:
	ir = m.G1
	et = 0
	if base.B2i32(ir == et)|base.B2i32(es == et) != 0 {
		goto cn
	}
	eu = aM
co:
	iu = m.G1
	if iu == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	iE = m.G1
	if iE == 1 {
		x = b
		y = bm
		z = L
		A = aL
		B = Z
		C = N
		D = al
		E = aa
		F = ab
		G = ac
		H = V
		I = ad
		J = ae
		K = 2
		goto k
	}
	cS = ev
	goto az
ch:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 16
	ic = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bn)))
	ie = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	cO = id
	cP = ie
	aM = ig
	er = ih
	goto ci
cq:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cO
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cR
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 16
	ev = 0
	goto G
cj:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	es = io
	goto ck
cl:
	iq = m.G0
	cQ = iq - 16
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = aM
	cR = cQ
	goto cm
cn:
	m.StepsLeft = c - 1
	is = Fn5876(m, cO, cP, aM)
	a = m.M
	c = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto cq
	}
	eu = is
	goto co
cp:
	m.G0 = cR + 16
	ev = eu
	goto G
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	iH = *(*int32)(unsafe.Add(a, _consts[35]))
	bp = iH
	aN = d + 32
	goto aC
aD:
	ey = 0
	iJ = m.G1
	if iJ == 2 {
		goto cr
	}
	cT = bp
	cU = 16934370
	aO = aN
	ez = ey
cs:
	iS = m.G1
	if iS == 2 {
		goto ct
	}
	eA = ey
cu:
	iZ = m.G1
	if iZ == 0 {
		goto cv
	}
	cW = ez
cw:
	i1 = m.G1
	eB = 0
	if base.B2i32(i1 == eB)|base.B2i32(eA == eB) != 0 {
		goto cx
	}
	eC = aO
cy:
	i4 = m.G1
	if i4 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	je = m.G1
	if je == 1 {
		x = b
		y = bp
		z = L
		A = aN
		B = Z
		C = N
		D = al
		E = aa
		F = ab
		G = ac
		H = V
		I = ad
		J = ae
		K = 3
		goto k
	}
	cX = eD
	goto aE
cr:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 16
	iN = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(bq)))
	iP = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	cT = iO
	cU = iP
	aO = iQ
	ez = iR
	goto cs
cA:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cT
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cW
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 16
	eD = 0
	goto H
ct:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	eA = iY
	goto cu
cv:
	i0 = m.G0
	cV = i0 - 16
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = aO
	cW = cV
	goto cw
cx:
	m.StepsLeft = c - 1
	i2 = Fn5876(m, cT, cU, aO)
	a = m.M
	c = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto cA
	}
	eC = i2
	goto cy
cz:
	m.G0 = cW + 16
	eD = eC
	goto H
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	jh = base.I32_div_u_s(bs, int32(640))
	cY = 2
	aP = bt + jh<<(uint(cY)%32)
	ji = *(*int32)(unsafe.Add(a, uint32(aP+1692)))
	jj = *(*int32)(unsafe.Add(a, uint32(aP+1280)))
	jk = *(*int32)(unsafe.Add(a, uint32(aP+456)))
	jl = *(*int32)(unsafe.Add(a, uint32(aP+868)))
	jm = *(*int32)(unsafe.Add(a, uint32(aP+44)))
	jn = base.I32_div_u_s(bs, int32(320))
	jo = *(*int32)(unsafe.Add(a, uint32(bt+jn<<(uint(cY)%32)+2516)))
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(bt+cY))))
	cZ = 0
	c0 = bt
	bu = jp
	am = jk
	aQ = jo
	an = jl
	at = jm
	q = ji
	r = jj
	goto aH
aI:
	if bu != 0 {
		aS = cZ
		eS = bu
		goto aO
	}
	if b == 0 {
		goto I
	}
	if b&3 != 0 {
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)))
	eG = jr & 31
cB:
	switch eG {
	case 0:
		bv = 16877528
		goto n
	case 1:
		goto cC
	case 2:
		goto cD
	case 3:
		goto cE
	case 4:
		goto cF
	case 5:
		goto cG
	case 6:
		goto cH
	case 7:
		goto cI
	case 8:
		goto cJ
	case 9:
		goto cK
	case 10:
		goto cL
	case 11:
		goto cM
	case 12:
		goto cN
	case 13:
		goto cO
	case 14:
		goto cP
	case 15:
		goto cQ
	default:
	case 17:
		goto cR
	case 18:
		goto cS
	case 19:
		goto cT
	case 20:
		goto cU
	case 21:
		goto cV
	case 22:
		goto cW
	case 26:
		goto cX
	case 28:
		goto cY
	case 29:
		goto cZ
	case 30:
		goto c0
	}
	e = 16815667
a:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = e
	jv = *(*int32)(unsafe.Add(a, _consts[35]))
	bw = jv
	bx = d + 176
	goto aJ
n:
	e = bv
	goto a
c1:
	ju = *(*int32)(unsafe.Add(a, uint32(c1<<2)+uint32(_consts[36])))
	bv = ju
	goto n
I:
	c1 = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(c1) <= 5)&(int32(base.Ui32(int32(43))>>(uint(c1)%32))&1) != 0 {
		goto c1
	}
	eG = b&1 | 20
	goto cB
cN:
	eH = 16884055
	if b == 0 {
		bv = eH
		goto n
	}
	js = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(js-1) {
		bv = eH
		goto n
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(jt)))
	if eI != 0 {
		goto c2
	}
	eJ = 16884055
c3:
	e = eJ
	goto a
cZ:
	e = 16878078
	goto a
c0:
	e = 16882896
	goto a
cY:
	e = 16870844
	goto a
cX:
	e = 16872727
	goto a
cW:
	e = 16876676
	goto a
cV:
	e = 16874004
	goto a
cU:
	e = 16874114
	goto a
cT:
	e = 16877245
	goto a
cS:
	e = 16877065
	goto a
cR:
	e = 16874449
	goto a
cQ:
	e = 16875018
	goto a
cP:
	e = 16868700
	goto a
cO:
	e = 16875593
	goto a
cM:
	e = 16877853
	goto a
cL:
	e = 16874013
	goto a
cK:
	e = 16870322
	goto a
cJ:
	e = 16875545
	goto a
cI:
	e = 16868561
	goto a
cH:
	e = 16872547
	goto a
cG:
	e = 16876164
	goto a
cF:
	e = 16870347
	goto a
cE:
	e = 16877780
	goto a
cD:
	e = 16870799
	goto a
cC:
	e = 16870331
	goto a
c2:
	eJ = eI
	goto c3
aK:
	eK = 0
	jx = m.G1
	if jx == 2 {
		goto c4
	}
	c2 = bw
	c3 = 16934585
	aR = bx
	eL = eK
c5:
	jG = m.G1
	if jG == 2 {
		goto c6
	}
	eM = eK
c7:
	jN = m.G1
	if jN == 0 {
		goto c8
	}
	c5 = eL
c9:
	jP = m.G1
	eN = 0
	if base.B2i32(jP == eN)|base.B2i32(eM == eN) != 0 {
		goto da
	}
	eO = aR
db:
	jS = m.G1
	if jS == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	j2 = m.G1
	if j2 == 1 {
		x = b
		y = bw
		z = c0
		A = bx
		B = am
		C = as
		D = O
		E = aQ
		F = an
		G = at
		H = V
		I = q
		J = r
		K = 4
		goto k
	}
	eQ = eP
	goto aL
c4:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 16
	jB = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(by)))
	jD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(by)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(by)+12))
	c2 = jC
	c3 = jD
	aR = jE
	eL = jF
	goto c5
dd:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = 0
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c2
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = c5
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 16
	eP = 0
	goto J
c6:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	eM = jM
	goto c7
c8:
	jO = m.G0
	c4 = jO - 16
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = aR
	c5 = c4
	goto c9
da:
	m.StepsLeft = c - 1
	jQ = Fn5876(m, c2, c3, aR)
	a = m.M
	c = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto dd
	}
	eO = jQ
	goto db
dc:
	m.G0 = c5 + 16
	eP = eO
	goto J
aM:
	eR = eQ
	goto aN
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = as << 1
	c6 = eT
	bB = eT & 31
	goto aQ
aR:
	if bB != 0 {
		aU = aS
		dc = c6
		P = bB
		goto aX
	}
	if b == 0 {
		goto K
	}
	if b&3 != 0 {
		goto K
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)))
	eU = j6 & 31
de:
	switch eU {
	case 0:
		bC = 16877528
		goto o
	case 1:
		goto df
	case 2:
		goto dg
	case 3:
		goto dh
	case 4:
		goto di
	case 5:
		goto dj
	case 6:
		goto dk
	case 7:
		goto dl
	case 8:
		goto dm
	case 9:
		goto dn
	case 10:
		goto do
	case 11:
		goto dp
	case 12:
		goto dq
	case 13:
		goto dr
	case 14:
		goto ds
	case 15:
		goto dt
	default:
	case 17:
		goto du
	case 18:
		goto dv
	case 19:
		goto dw
	case 20:
		goto dx
	case 21:
		goto dy
	case 22:
		goto dz
	case 26:
		goto dA
	case 28:
		goto dB
	case 29:
		goto dC
	case 30:
		goto dD
	}
	f = 16815667
b:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = f
	ka = *(*int32)(unsafe.Add(a, _consts[35]))
	bD = ka
	bE = d + 160
	goto aS
o:
	f = bC
	goto b
dE:
	j9 = *(*int32)(unsafe.Add(a, uint32(c7<<2)+uint32(_consts[36])))
	bC = j9
	goto o
K:
	c7 = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(c7) <= 5)&(int32(base.Ui32(int32(43))>>(uint(c7)%32))&1) != 0 {
		goto dE
	}
	eU = b&1 | 20
	goto de
dq:
	eV = 16884055
	if b == 0 {
		bC = eV
		goto o
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(j7-1) {
		bC = eV
		goto o
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	eW = *(*int32)(unsafe.Add(a, uint32(j8)))
	if eW != 0 {
		goto dF
	}
	eX = 16884055
dG:
	f = eX
	goto b
dC:
	f = 16878078
	goto b
dD:
	f = 16882896
	goto b
dB:
	f = 16870844
	goto b
dA:
	f = 16872727
	goto b
dz:
	f = 16876676
	goto b
dy:
	f = 16874004
	goto b
dx:
	f = 16874114
	goto b
dw:
	f = 16877245
	goto b
dv:
	f = 16877065
	goto b
du:
	f = 16874449
	goto b
dt:
	f = 16875018
	goto b
ds:
	f = 16868700
	goto b
dr:
	f = 16875593
	goto b
dp:
	f = 16877853
	goto b
do:
	f = 16874013
	goto b
dn:
	f = 16870322
	goto b
dm:
	f = 16875545
	goto b
dl:
	f = 16868561
	goto b
dk:
	f = 16872547
	goto b
dj:
	f = 16876164
	goto b
di:
	f = 16870347
	goto b
dh:
	f = 16877780
	goto b
dg:
	f = 16870799
	goto b
df:
	f = 16870331
	goto b
dF:
	eX = eW
	goto dG
aT:
	eY = 0
	kc = m.G1
	if kc == 2 {
		goto dH
	}
	c8 = bD
	c9 = 16934861
	aT = bE
	eZ = eY
dI:
	kl = m.G1
	if kl == 2 {
		goto dJ
	}
	e0 = eY
dK:
	ks = m.G1
	if ks == 0 {
		goto dL
	}
	db = eZ
dM:
	ku = m.G1
	e1 = 0
	if base.B2i32(ku == e1)|base.B2i32(e0 == e1) != 0 {
		goto dN
	}
	e2 = aT
dO:
	kx = m.G1
	if kx == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	kH = m.G1
	if kH == 1 {
		x = b
		y = aS
		z = bA
		A = bD
		B = am
		C = as
		D = O
		E = aQ
		F = an
		G = at
		H = bE
		I = q
		J = r
		K = 5
		goto k
	}
	e4 = e3
	goto aU
dH:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 16
	kg = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(bF)))
	ki = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	c8 = kh
	c9 = ki
	aT = kj
	eZ = kk
	goto dI
dQ:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = 0
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = c8
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = db
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 16
	e3 = 0
	goto L
dJ:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	e0 = kr
	goto dK
dL:
	kt = m.G0
	da = kt - 16
	m.G0 = da
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = aT
	db = da
	goto dM
dN:
	m.StepsLeft = c - 1
	kv = Fn5876(m, c8, c9, aT)
	a = m.M
	c = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		goto dQ
	}
	e2 = kv
	goto dO
dP:
	m.G0 = db + 16
	e3 = e2
	goto L
aV:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)))
	e5 = aS + 1
	e6 = kJ
	goto aW
aY:
	e7 = dc & 31
	dd = e7
	bH = base.B2i32(e7 != 29)
	au = int32(uint32(aQ) >> (uint(bA) % 32))
	goto aZ
a0:
	if bH != 0 {
		av = aU
		dj = dd
		fn = bH
		goto a6
	}
	if b == 0 {
		goto M
	}
	if b&3 != 0 {
		goto M
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)))
	e8 = kM & 31
dR:
	switch e8 {
	case 0:
		bI = 16877528
		goto p
	case 1:
		goto dS
	case 2:
		goto dT
	case 3:
		goto dU
	case 4:
		goto dV
	case 5:
		goto dW
	case 6:
		goto dX
	case 7:
		goto dY
	case 8:
		goto dZ
	case 9:
		goto d0
	case 10:
		goto d1
	case 11:
		goto d2
	case 12:
		goto d3
	case 13:
		goto d4
	case 14:
		goto d5
	case 15:
		goto d6
	default:
	case 17:
		goto d7
	case 18:
		goto d8
	case 19:
		goto d9
	case 20:
		goto ea
	case 21:
		goto eb
	case 22:
		goto ec
	case 26:
		goto ed
	case 28:
		goto ee
	case 29:
		goto ef
	case 30:
		goto eg
	}
	g = 16815667
c:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = g
	kQ = *(*int32)(unsafe.Add(a, _consts[35]))
	bJ = d + 144
	bK = kQ
	goto a1
p:
	g = bI
	goto c
eh:
	kP = *(*int32)(unsafe.Add(a, uint32(de<<2)+uint32(_consts[36])))
	bI = kP
	goto p
M:
	de = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(de) <= 5)&(int32(base.Ui32(int32(43))>>(uint(de)%32))&1) != 0 {
		goto eh
	}
	e8 = b&1 | 20
	goto dR
d3:
	e9 = 16884055
	if b == 0 {
		bI = e9
		goto p
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(kN-1) {
		bI = e9
		goto p
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fa = *(*int32)(unsafe.Add(a, uint32(kO)))
	if fa != 0 {
		goto ei
	}
	fb = 16884055
ej:
	g = fb
	goto c
ef:
	g = 16878078
	goto c
eg:
	g = 16882896
	goto c
ee:
	g = 16870844
	goto c
ed:
	g = 16872727
	goto c
ec:
	g = 16876676
	goto c
eb:
	g = 16874004
	goto c
ea:
	g = 16874114
	goto c
d9:
	g = 16877245
	goto c
d8:
	g = 16877065
	goto c
d7:
	g = 16874449
	goto c
d6:
	g = 16875018
	goto c
d5:
	g = 16868700
	goto c
d4:
	g = 16875593
	goto c
d2:
	g = 16877853
	goto c
d1:
	g = 16874013
	goto c
d0:
	g = 16870322
	goto c
dZ:
	g = 16875545
	goto c
dY:
	g = 16868561
	goto c
dX:
	g = 16872547
	goto c
dW:
	g = 16876164
	goto c
dV:
	g = 16870347
	goto c
dU:
	g = 16877780
	goto c
dT:
	g = 16870799
	goto c
dS:
	g = 16870331
	goto c
ei:
	fb = fa
	goto ej
a2:
	fc = 0
	kS = m.G1
	if kS == 2 {
		goto ek
	}
	df = bK
	dg = 16934902
	aV = bJ
	fd = fc
el:
	k1 = m.G1
	if k1 == 2 {
		goto em
	}
	fe = fc
en:
	k8 = m.G1
	if k8 == 0 {
		goto eo
	}
	di = fd
ep:
	la = m.G1
	ff = 0
	if base.B2i32(la == ff)|base.B2i32(fe == ff) != 0 {
		goto eq
	}
	fg = aV
er:
	ld = m.G1
	if ld == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ln = m.G1
	if ln == 1 {
		x = b
		y = aU
		z = bJ
		A = bK
		B = am
		C = as
		D = O
		E = au
		F = an
		G = at
		H = P
		I = q
		J = r
		K = 6
		goto k
	}
	fi = fh
	goto a3
ek:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 16
	kW = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(bL)))
	kY = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	df = kX
	dg = kY
	aV = kZ
	fd = k0
	goto el
et:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = df
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = di
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 16
	fh = 0
	goto N
em:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fe = k7
	goto en
eo:
	k9 = m.G0
	dh = k9 - 16
	m.G0 = dh
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = aV
	di = dh
	goto ep
eq:
	m.StepsLeft = c - 1
	lb = Fn5876(m, df, dg, aV)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto et
	}
	fg = lb
	goto er
es:
	m.G0 = di + 16
	fh = fg
	goto N
a4:
	fj = *(*int32)(unsafe.Add(a, uint32(b)))
	fk = aU + 1
	fl = fj & 31
	fm = fj
	goto a5
a7:
	aW = base.B2i32(dj == 12)
	s = int32(1) << (uint(as) % 32)
	t = au & 3
	goto a8
a9:
	fo = lq
	goto ba
bb:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(w == 7) != 0 {
		goto eu
	}
	fp = aW
ev:
	fq = fp
	goto bc
eu:
	m.StepsLeft = c - 1
	ls = Fn1462(m, b)
	a = m.M
	c = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		x = b
		y = av
		z = aW
		A = s
		B = am
		C = t
		D = O
		E = au
		F = an
		G = at
		H = P
		I = q
		J = r
		K = 7
		goto k
	}
	fp = ls
	goto ev
bd:
	bN = base.B2i32(t == 0)
	S = s & at
	goto be
bf:
	if bN != 0 {
		ao = av
		dp = bN
		dq = au
		goto D
	}
	lw = base.B2i32(S == 0)
	if S == 0 {
		ao = av
		dp = lw
		dq = au
		goto D
	}
	if b == 0 {
		goto O
	}
	if b&3 != 0 {
		goto O
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b)))
	fr = lx & 31
ew:
	switch fr {
	case 0:
		bO = 16877528
		goto q
	case 1:
		goto ex
	case 2:
		goto ey
	case 3:
		goto ez
	case 4:
		goto eA
	case 5:
		goto eB
	case 6:
		goto eC
	case 7:
		goto eD
	case 8:
		goto eE
	case 9:
		goto eF
	case 10:
		goto eG
	case 11:
		goto eH
	case 12:
		goto eI
	case 13:
		goto eJ
	case 14:
		goto eK
	case 15:
		goto eL
	default:
	case 17:
		goto eM
	case 18:
		goto eN
	case 19:
		goto eO
	case 20:
		goto eP
	case 21:
		goto eQ
	case 22:
		goto eR
	case 26:
		goto eS
	case 28:
		goto eT
	case 29:
		goto eU
	case 30:
		goto eV
	}
	h = 16815667
d:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = h
	lB = *(*int32)(unsafe.Add(a, _consts[35]))
	bP = lB
	bQ = d + 128
	goto bg
q:
	h = bO
	goto d
eW:
	lA = *(*int32)(unsafe.Add(a, uint32(dk<<2)+uint32(_consts[36])))
	bO = lA
	goto q
O:
	dk = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(dk) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dk)%32))&1) != 0 {
		goto eW
	}
	fr = b&1 | 20
	goto ew
eI:
	fs = 16884055
	if b == 0 {
		bO = fs
		goto q
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(ly-1) {
		bO = fs
		goto q
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ft = *(*int32)(unsafe.Add(a, uint32(lz)))
	if ft != 0 {
		goto eX
	}
	fu = 16884055
eY:
	h = fu
	goto d
eU:
	h = 16878078
	goto d
eV:
	h = 16882896
	goto d
eT:
	h = 16870844
	goto d
eS:
	h = 16872727
	goto d
eR:
	h = 16876676
	goto d
eQ:
	h = 16874004
	goto d
eP:
	h = 16874114
	goto d
eO:
	h = 16877245
	goto d
eN:
	h = 16877065
	goto d
eM:
	h = 16874449
	goto d
eL:
	h = 16875018
	goto d
eK:
	h = 16868700
	goto d
eJ:
	h = 16875593
	goto d
eH:
	h = 16877853
	goto d
eG:
	h = 16874013
	goto d
eF:
	h = 16870322
	goto d
eE:
	h = 16875545
	goto d
eD:
	h = 16868561
	goto d
eC:
	h = 16872547
	goto d
eB:
	h = 16876164
	goto d
eA:
	h = 16870347
	goto d
ez:
	h = 16877780
	goto d
ey:
	h = 16870799
	goto d
ex:
	h = 16870331
	goto d
eX:
	fu = ft
	goto eY
bh:
	fv = 0
	lD = m.G1
	if lD == 2 {
		goto eZ
	}
	dl = bP
	dm = 16934945
	aX = bQ
	fw = fv
e0:
	lM = m.G1
	if lM == 2 {
		goto e1
	}
	fx = fv
e2:
	lT = m.G1
	if lT == 0 {
		goto e3
	}
	do = fw
e4:
	lV = m.G1
	fy = 0
	if base.B2i32(lV == fy)|base.B2i32(fx == fy) != 0 {
		goto e5
	}
	fz = aX
e6:
	lY = m.G1
	if lY == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ma = m.G1
	if ma == 1 {
		x = b
		y = av
		z = bP
		A = s
		B = am
		C = t
		D = O
		E = bQ
		F = an
		G = S
		H = P
		I = q
		J = r
		K = 8
		goto k
	}
	fB = fA
	goto bi
eZ:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 16
	lH = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(bR)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	dl = lI
	dm = lJ
	aX = lK
	fw = lL
	goto e0
e8:
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dl
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = do
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 16
	fA = 0
	goto P
e1:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	fx = lS
	goto e2
e3:
	lU = m.G0
	dn = lU - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = aX
	do = dn
	goto e4
e5:
	m.StepsLeft = c - 1
	lW = Fn5876(m, dl, dm, aX)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		goto e8
	}
	fz = lW
	goto e6
e7:
	m.G0 = do + 16
	fA = fz
	goto P
bj:
	fC = av
	goto bk
bl:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(O+12))))
	aC = s & an
	aY = fD
	Q = s & am
	aD = base.B2i32(fD&3 == 1)
	goto bm
bn:
	if aD != 0 {
		Y = ao
		a0 = aY
		T = aD
		goto y
	}
	if aC == 0 {
		Y = ao
		a0 = aY
		T = aD
		goto y
	}
	if Q != 0 {
		Y = ao
		a0 = aY
		T = aD
		goto y
	}
	if b == 0 {
		goto Q
	}
	if b&3 != 0 {
		goto Q
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)))
	fE = me & 31
e9:
	switch fE {
	case 0:
		bT = 16877528
		goto r
	case 1:
		goto fa
	case 2:
		goto fb
	case 3:
		goto fc
	case 4:
		goto fd
	case 5:
		goto fe
	case 6:
		goto ff
	case 7:
		goto fg
	case 8:
		goto fh
	case 9:
		goto fi
	case 10:
		goto fj
	case 11:
		goto fk
	case 12:
		goto fl
	case 13:
		goto fm
	case 14:
		goto fn
	case 15:
		goto fo
	default:
	case 17:
		goto fp
	case 18:
		goto fq
	case 19:
		goto fr
	case 20:
		goto fs
	case 21:
		goto ft
	case 22:
		goto fu
	case 26:
		goto fv
	case 28:
		goto fw
	case 29:
		goto fx
	case 30:
		goto fy
	}
	i = 16815667
e:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = i
	mi = *(*int32)(unsafe.Add(a, _consts[35]))
	bU = mi
	bV = d + 112
	goto bo
r:
	i = bT
	goto e
fz:
	mh = *(*int32)(unsafe.Add(a, uint32(dr<<2)+uint32(_consts[36])))
	bT = mh
	goto r
Q:
	dr = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(dr) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dr)%32))&1) != 0 {
		goto fz
	}
	fE = b&1 | 20
	goto e9
fl:
	fF = 16884055
	if b == 0 {
		bT = fF
		goto r
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(mf-1) {
		bT = fF
		goto r
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fG = *(*int32)(unsafe.Add(a, uint32(mg)))
	if fG != 0 {
		goto fA
	}
	fH = 16884055
fB:
	i = fH
	goto e
fx:
	i = 16878078
	goto e
fy:
	i = 16882896
	goto e
fw:
	i = 16870844
	goto e
fv:
	i = 16872727
	goto e
fu:
	i = 16876676
	goto e
ft:
	i = 16874004
	goto e
fs:
	i = 16874114
	goto e
fr:
	i = 16877245
	goto e
fq:
	i = 16877065
	goto e
fp:
	i = 16874449
	goto e
fo:
	i = 16875018
	goto e
fn:
	i = 16868700
	goto e
fm:
	i = 16875593
	goto e
fk:
	i = 16877853
	goto e
fj:
	i = 16874013
	goto e
fi:
	i = 16870322
	goto e
fh:
	i = 16875545
	goto e
fg:
	i = 16868561
	goto e
ff:
	i = 16872547
	goto e
fe:
	i = 16876164
	goto e
fd:
	i = 16870347
	goto e
fc:
	i = 16877780
	goto e
fb:
	i = 16870799
	goto e
fa:
	i = 16870331
	goto e
fA:
	fH = fG
	goto fB
bp:
	fI = 0
	mk = m.G1
	if mk == 2 {
		goto fC
	}
	ds = bU
	dt = 16934784
	aZ = bV
	fJ = fI
fD:
	mt = m.G1
	if mt == 2 {
		goto fE
	}
	fK = fI
fF:
	mA = m.G1
	if mA == 0 {
		goto fG
	}
	dv = fJ
fH:
	mC = m.G1
	fL = 0
	if base.B2i32(mC == fL)|base.B2i32(fK == fL) != 0 {
		goto fI
	}
	fM = aZ
fJ:
	mF = m.G1
	if mF == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	mP = m.G1
	if mP == 1 {
		x = b
		y = ao
		z = aC
		A = s
		B = bU
		C = t
		D = O
		E = Q
		F = bV
		G = S
		H = P
		I = q
		J = r
		K = 9
		goto k
	}
	fO = fN
	goto bq
fC:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 16
	mo = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(bW)))
	mq = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ds = mp
	dt = mq
	aZ = mr
	fJ = ms
	goto fD
fL:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = 0
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 4
	mL = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ds
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dv
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 16
	fN = 0
	goto R
fE:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	fK = mz
	goto fF
fG:
	mB = m.G0
	du = mB - 16
	m.G0 = du
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = aZ
	dv = du
	goto fH
fI:
	m.StepsLeft = c - 1
	mD = Fn5876(m, ds, dt, aZ)
	a = m.M
	c = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		goto fL
	}
	fM = mD
	goto fJ
fK:
	m.G0 = dv + 16
	fN = fM
	goto R
br:
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(O+12))))
	fP = ao + 1
	fQ = mR
	goto bs
bt:
	bY = a0
	goto bu
bv:
	if bY != 0 {
		aq = Y
		ag = aC
		ah = bY
		ai = t
		aj = S
		goto A
	}
	bZ = base.B2i32(aC == 0)
	aw = s & q
	goto bw
bx:
	if bZ != 0 {
		ap = Y
		aE = bZ
		ax = S
		goto z
	}
	fR = base.B2i32(t == 3)
	if t == 3 {
		ap = Y
		aE = fR
		ax = S
		goto z
	}
	if S != 0 {
		ap = Y
		aE = fR
		ax = S
		goto z
	}
	if b == 0 {
		goto S
	}
	if b&3 != 0 {
		goto S
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)))
	fS = mV & 31
fM:
	switch fS {
	case 0:
		b0 = 16877528
		goto s
	case 1:
		goto fN
	case 2:
		goto fO
	case 3:
		goto fP
	case 4:
		goto fQ
	case 5:
		goto fR
	case 6:
		goto fS
	case 7:
		goto fT
	case 8:
		goto fU
	case 9:
		goto fV
	case 10:
		goto fW
	case 11:
		goto fX
	case 12:
		goto fY
	case 13:
		goto fZ
	case 14:
		goto f0
	case 15:
		goto f1
	default:
	case 17:
		goto f2
	case 18:
		goto f3
	case 19:
		goto f4
	case 20:
		goto f5
	case 21:
		goto f6
	case 22:
		goto f7
	case 26:
		goto f8
	case 28:
		goto f9
	case 29:
		goto ga
	case 30:
		goto gb
	}
	j = 16815667
f:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = j
	mZ = *(*int32)(unsafe.Add(a, _consts[35]))
	b1 = mZ
	b2 = d + 96
	goto by
s:
	j = b0
	goto f
gc:
	mY = *(*int32)(unsafe.Add(a, uint32(dw<<2)+uint32(_consts[36])))
	b0 = mY
	goto s
S:
	dw = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(dw) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dw)%32))&1) != 0 {
		goto gc
	}
	fS = b&1 | 20
	goto fM
fY:
	fT = 16884055
	if b == 0 {
		b0 = fT
		goto s
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(mW-1) {
		b0 = fT
		goto s
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fU = *(*int32)(unsafe.Add(a, uint32(mX)))
	if fU != 0 {
		goto gd
	}
	fV = 16884055
ge:
	j = fV
	goto f
ga:
	j = 16878078
	goto f
gb:
	j = 16882896
	goto f
f9:
	j = 16870844
	goto f
f8:
	j = 16872727
	goto f
f7:
	j = 16876676
	goto f
f6:
	j = 16874004
	goto f
f5:
	j = 16874114
	goto f
f4:
	j = 16877245
	goto f
f3:
	j = 16877065
	goto f
f2:
	j = 16874449
	goto f
f1:
	j = 16875018
	goto f
f0:
	j = 16868700
	goto f
fZ:
	j = 16875593
	goto f
fX:
	j = 16877853
	goto f
fW:
	j = 16874013
	goto f
fV:
	j = 16870322
	goto f
fU:
	j = 16875545
	goto f
fT:
	j = 16868561
	goto f
fS:
	j = 16872547
	goto f
fR:
	j = 16876164
	goto f
fQ:
	j = 16870347
	goto f
fP:
	j = 16877780
	goto f
fO:
	j = 16870799
	goto f
fN:
	j = 16870331
	goto f
gd:
	fV = fU
	goto ge
bz:
	fW = 0
	m1 = m.G1
	if m1 == 2 {
		goto gf
	}
	dx = b1
	dy = 16934632
	a1 = b2
	fX = fW
gg:
	na = m.G1
	if na == 2 {
		goto gh
	}
	fY = fW
gi:
	nh = m.G1
	if nh == 0 {
		goto gj
	}
	dA = fX
gk:
	nj = m.G1
	fZ = 0
	if base.B2i32(nj == fZ)|base.B2i32(fY == fZ) != 0 {
		goto gl
	}
	f0 = a1
gm:
	nm = m.G1
	if nm == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	nw = m.G1
	if nw == 1 {
		x = b
		y = Y
		z = b1
		A = s
		B = aw
		C = t
		D = O
		E = Q
		F = T
		G = b2
		H = P
		I = q
		J = r
		K = 10
		goto k
	}
	f2 = f1
	goto bA
gf:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 16
	m5 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m7 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	dx = m6
	dy = m7
	a1 = m8
	fX = m9
	goto gg
gp:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = dx
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = dA
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 16
	f1 = 0
	goto T
gh:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 4
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	fY = ng
	goto gi
gj:
	ni = m.G0
	dz = ni - 16
	m.G0 = dz
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = a1
	dA = dz
	goto gk
gl:
	m.StepsLeft = c - 1
	nk = Fn5876(m, dx, dy, a1)
	a = m.M
	c = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		goto gp
	}
	f0 = nk
	goto gm
gn:
	m.G0 = dA + 16
	f1 = f0
	goto T
bB:
	f3 = Y
	goto bC
bD:
	if aw == 0 {
		aq = ap
		ag = aE
		ah = aw
		ai = t
		aj = ax
		goto A
	}
	if t == 3 {
		aq = ap
		ag = aE
		ah = aw
		ai = t
		aj = ax
		goto A
	}
	if b == 0 {
		goto U
	}
	if b&3 != 0 {
		goto U
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)))
	f4 = nz & 31
gq:
	switch f4 {
	case 0:
		b5 = 16877528
		goto t
	case 1:
		goto gr
	case 2:
		goto gs
	case 3:
		goto gt
	case 4:
		goto gu
	case 5:
		goto gv
	case 6:
		goto gw
	case 7:
		goto gx
	case 8:
		goto gy
	case 9:
		goto gz
	case 10:
		goto gA
	case 11:
		goto gB
	case 12:
		goto gC
	case 13:
		goto gD
	case 14:
		goto gE
	case 15:
		goto gF
	default:
	case 17:
		goto gG
	case 18:
		goto gH
	case 19:
		goto gI
	case 20:
		goto gJ
	case 21:
		goto gK
	case 22:
		goto gL
	case 26:
		goto gM
	case 28:
		goto gN
	case 29:
		goto gO
	case 30:
		goto gP
	}
	k = 16815667
g:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = k
	nD = *(*int32)(unsafe.Add(a, _consts[35]))
	b6 = nD
	b7 = d + 80
	goto bE
t:
	k = b5
	goto g
gQ:
	nC = *(*int32)(unsafe.Add(a, uint32(dB<<2)+uint32(_consts[36])))
	b5 = nC
	goto t
U:
	dB = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(dB) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dB)%32))&1) != 0 {
		goto gQ
	}
	f4 = b&1 | 20
	goto gq
gC:
	f5 = 16884055
	if b == 0 {
		b5 = f5
		goto t
	}
	nA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(nA-1) {
		b5 = f5
		goto t
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f6 = *(*int32)(unsafe.Add(a, uint32(nB)))
	if f6 != 0 {
		goto gR
	}
	f7 = 16884055
gS:
	k = f7
	goto g
gO:
	k = 16878078
	goto g
gP:
	k = 16882896
	goto g
gN:
	k = 16870844
	goto g
gM:
	k = 16872727
	goto g
gL:
	k = 16876676
	goto g
gK:
	k = 16874004
	goto g
gJ:
	k = 16874114
	goto g
gI:
	k = 16877245
	goto g
gH:
	k = 16877065
	goto g
gG:
	k = 16874449
	goto g
gF:
	k = 16875018
	goto g
gE:
	k = 16868700
	goto g
gD:
	k = 16875593
	goto g
gB:
	k = 16877853
	goto g
gA:
	k = 16874013
	goto g
gz:
	k = 16870322
	goto g
gy:
	k = 16875545
	goto g
gx:
	k = 16868561
	goto g
gw:
	k = 16872547
	goto g
gv:
	k = 16876164
	goto g
gu:
	k = 16870347
	goto g
gt:
	k = 16877780
	goto g
gs:
	k = 16870799
	goto g
gr:
	k = 16870331
	goto g
gR:
	f7 = f6
	goto gS
bF:
	f8 = 0
	nF = m.G1
	if nF == 2 {
		goto gT
	}
	dC = b6
	dD = 16935163
	b9 = b7
	f9 = f8
gU:
	nO = m.G1
	if nO == 2 {
		goto gV
	}
	ga = f8
gW:
	nV = m.G1
	if nV == 0 {
		goto gX
	}
	dF = f9
gY:
	nX = m.G1
	gb = 0
	if base.B2i32(nX == gb)|base.B2i32(ga == gb) != 0 {
		goto gZ
	}
g0:
	n0 = m.G1
	if n0 == 0 {
		goto g1
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	oa = m.G1
	if oa == 1 {
		x = b
		y = ap
		z = b6
		A = s
		B = aw
		C = b7
		D = O
		E = Q
		F = T
		G = ax
		H = P
		I = q
		J = r
		K = 11
		goto k
	}
	goto bG
gT:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 16
	nJ = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(b8)))
	nL = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	dC = nK
	dD = nL
	b9 = nM
	f9 = nN
	goto gU
g2:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = 0
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = dC
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = dF
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 16
	goto V
gV:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	ga = nU
	goto gW
gX:
	nW = m.G0
	dE = nW - 16
	m.G0 = dE
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = b9
	dF = dE
	goto gY
gZ:
	m.StepsLeft = c - 1
	nY = Fn5876(m, dC, dD, b9)
	a = m.M
	c = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		goto g2
	}
	goto g0
g1:
	m.G0 = dF + 16
	goto V
bH:
	gc = ap
	goto bI
bJ:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(O+12))))
	if ay&2048 == 0 {
		aF = aq
		a3 = ag
		a4 = s
		a5 = ah
		a6 = ai
		a7 = ay
		a8 = Q
		a9 = T
		ba = aj
		bb = P
		bc = q
		bd = r
		goto m
	}
	if s&r == 0 {
		aF = aq
		a3 = ag
		a4 = s
		a5 = ah
		a6 = ai
		a7 = ay
		a8 = Q
		a9 = T
		ba = aj
		bb = P
		bc = q
		bd = r
		goto m
	}
	if ay&3 == 1 {
		aF = aq
		a3 = ag
		a4 = s
		a5 = ah
		a6 = ai
		a7 = ay
		a8 = Q
		a9 = T
		ba = aj
		bb = P
		bc = q
		bd = r
		goto m
	}
	if Q != 0 {
		aF = aq
		a3 = ag
		a4 = s
		a5 = ah
		a6 = ai
		a7 = ay
		a8 = Q
		a9 = T
		ba = aj
		bb = P
		bc = q
		bd = r
		goto m
	}
	if b == 0 {
		goto W
	}
	if b&3 != 0 {
		goto W
	}
	od = *(*int32)(unsafe.Add(a, uint32(b)))
	gd = od & 31
g3:
	switch gd {
	case 0:
		cb = 16877528
		goto u
	case 1:
		goto g4
	case 2:
		goto g5
	case 3:
		goto g6
	case 4:
		goto g7
	case 5:
		goto g8
	case 6:
		goto g9
	case 7:
		goto ha
	case 8:
		goto hb
	case 9:
		goto hc
	case 10:
		goto hd
	case 11:
		goto he
	case 12:
		goto hf
	case 13:
		goto hg
	case 14:
		goto hh
	case 15:
		goto hi
	default:
	case 17:
		goto hj
	case 18:
		goto hk
	case 19:
		goto hl
	case 20:
		goto hm
	case 21:
		goto hn
	case 22:
		goto ho
	case 26:
		goto hp
	case 28:
		goto hq
	case 29:
		goto hr
	case 30:
		goto hs
	}
	l = 16815667
h:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l
	oh = *(*int32)(unsafe.Add(a, _consts[35]))
	cc = oh
	cd = d - -64
	dH = ay
	goto bK
u:
	l = cb
	goto h
ht:
	og = *(*int32)(unsafe.Add(a, uint32(dG<<2)+uint32(_consts[36])))
	cb = og
	goto u
W:
	dG = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(dG) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dG)%32))&1) != 0 {
		goto ht
	}
	gd = b&1 | 20
	goto g3
hf:
	ge = 16884055
	if b == 0 {
		cb = ge
		goto u
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(oe-1) {
		cb = ge
		goto u
	}
	of = *(*int32)(unsafe.Add(a, uint32(b+8)))
	gf = *(*int32)(unsafe.Add(a, uint32(of)))
	if gf != 0 {
		goto hu
	}
	gg = 16884055
hv:
	l = gg
	goto h
hr:
	l = 16878078
	goto h
hs:
	l = 16882896
	goto h
hq:
	l = 16870844
	goto h
hp:
	l = 16872727
	goto h
ho:
	l = 16876676
	goto h
hn:
	l = 16874004
	goto h
hm:
	l = 16874114
	goto h
hl:
	l = 16877245
	goto h
hk:
	l = 16877065
	goto h
hj:
	l = 16874449
	goto h
hi:
	l = 16875018
	goto h
hh:
	l = 16868700
	goto h
hg:
	l = 16875593
	goto h
he:
	l = 16877853
	goto h
hd:
	l = 16874013
	goto h
hc:
	l = 16870322
	goto h
hb:
	l = 16875545
	goto h
ha:
	l = 16868561
	goto h
g9:
	l = 16872547
	goto h
g8:
	l = 16876164
	goto h
g7:
	l = 16870347
	goto h
g6:
	l = 16877780
	goto h
g5:
	l = 16870799
	goto h
g4:
	l = 16870331
	goto h
hu:
	gg = gf
	goto hv
bL:
	gh = 0
	oj = m.G1
	if oj == 2 {
		goto hw
	}
	dI = cc
	dJ = 16934726
	a2 = cd
	gi = gh
hx:
	os = m.G1
	if os == 2 {
		goto hy
	}
	gj = gh
hz:
	oz = m.G1
	if oz == 0 {
		goto hA
	}
	dL = gi
hB:
	oB = m.G1
	gk = 0
	if base.B2i32(oB == gk)|base.B2i32(gj == gk) != 0 {
		goto hC
	}
	gl = a2
hD:
	oE = m.G1
	if oE == 0 {
		goto hE
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	oO = m.G1
	if oO == 1 {
		x = b
		y = cc
		z = ag
		A = cd
		B = ah
		C = ai
		D = dH
		E = Q
		F = T
		G = aj
		H = P
		I = q
		J = r
		K = 12
		goto k
	}
	gn = gm
	goto bM
hw:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 16
	on = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(ce)))
	op = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	or = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	dI = oo
	dJ = op
	a2 = oq
	gi = or
	goto hx
hF:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dI
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dL
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 16
	gm = 0
	goto X
hy:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	gj = oy
	goto hz
hA:
	oA = m.G0
	dK = oA - 16
	m.G0 = dK
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = a2
	dL = dK
	goto hB
hC:
	m.StepsLeft = c - 1
	oC = Fn5876(m, dI, dJ, a2)
	a = m.M
	c = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto hF
	}
	gl = oC
	goto hD
hE:
	m.G0 = dL + 16
	gm = gl
	goto X
bN:
	gp = cg
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = cE
	oR = *(*int32)(unsafe.Add(a, _consts[21]))
	if oR == 0 {
		goto hG
	}
hH:
	dN = base.B2i32(aF == 0)
	goto bQ
hG:
	gq = *(*int32)(unsafe.Add(a, _consts[8]))
	dM = gq + 36
	oS = *(*int32)(unsafe.Add(a, uint32(dM)))
	gr = oS - 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = gr
	*(*int32)(unsafe.Add(a, uint32(d+188))) = gr
	oT = *(*int32)(unsafe.Add(a, uint32(dM)))
	if oT == 0 {
		goto hI
	}
hJ:
	goto hH
hI:
	*(*int32)(unsafe.Add(a, uint32(gq+32))) = 0
	goto hJ
bR:
	if dN != 0 {
		goto E
	}
	if b == 0 {
		goto Y
	}
	if b&3 != 0 {
		goto Y
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)))
	gs = oV & 31
hK:
	switch gs {
	case 0:
		cs = 16877528
		goto v
	case 1:
		goto hL
	case 2:
		goto hM
	case 3:
		goto hN
	case 4:
		goto hO
	case 5:
		goto hP
	case 6:
		goto hQ
	case 7:
		goto hR
	case 8:
		goto hS
	case 9:
		goto hT
	case 10:
		goto hU
	case 11:
		goto hV
	case 12:
		goto hW
	case 13:
		goto hX
	case 14:
		goto hY
	case 15:
		goto hZ
	default:
	case 17:
		goto h0
	case 18:
		goto h1
	case 19:
		goto h2
	case 20:
		goto h3
	case 21:
		goto h4
	case 22:
		goto h5
	case 26:
		goto h6
	case 28:
		goto h7
	case 29:
		goto h8
	case 30:
		goto h9
	}
	n = 16815667
i:
	ar = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	if ar == 0 {
		goto Z
	}
	if ar&3 != 0 {
		goto Z
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	gw = oZ & 31
ia:
	switch gw {
	case 0:
		ct = 16877528
		goto w
	case 1:
		goto ib
	case 2:
		goto ic
	case 3:
		goto id
	case 4:
		goto ie
	case 5:
		goto ig
	case 6:
		goto ih
	case 7:
		goto ii
	case 8:
		goto ij
	case 9:
		goto ik
	case 10:
		goto il
	case 11:
		goto im
	case 12:
		goto in
	case 13:
		goto io
	case 14:
		goto ip
	case 15:
		goto iq
	default:
	case 17:
		goto ir
	case 18:
		goto is
	case 19:
		goto it
	case 20:
		goto iu
	case 21:
		goto iv
	case 22:
		goto iw
	case 26:
		goto ix
	case 28:
		goto iy
	case 29:
		goto iz
	case 30:
		goto iA
	}
	o = 16815667
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o3 = *(*int32)(unsafe.Add(a, _consts[35]))
	dQ = o3
	goto bS
v:
	n = cs
	goto i
iB:
	oY = *(*int32)(unsafe.Add(a, uint32(dO<<2)+uint32(_consts[36])))
	cs = oY
	goto v
Y:
	dO = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(dO) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dO)%32))&1) != 0 {
		goto iB
	}
	gs = b&1 | 20
	goto hK
hW:
	gt = 16884055
	if b == 0 {
		cs = gt
		goto v
	}
	oW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 2 < uint32(oW-1) {
		cs = gt
		goto v
	}
	oX = *(*int32)(unsafe.Add(a, uint32(b+8)))
	gu = *(*int32)(unsafe.Add(a, uint32(oX)))
	if gu != 0 {
		goto iC
	}
	gv = 16884055
iD:
	n = gv
	goto i
h8:
	n = 16878078
	goto i
h9:
	n = 16882896
	goto i
h7:
	n = 16870844
	goto i
h6:
	n = 16872727
	goto i
h5:
	n = 16876676
	goto i
h4:
	n = 16874004
	goto i
h3:
	n = 16874114
	goto i
h2:
	n = 16877245
	goto i
h1:
	n = 16877065
	goto i
h0:
	n = 16874449
	goto i
hZ:
	n = 16875018
	goto i
hY:
	n = 16868700
	goto i
hX:
	n = 16875593
	goto i
hV:
	n = 16877853
	goto i
hU:
	n = 16874013
	goto i
hT:
	n = 16870322
	goto i
hS:
	n = 16875545
	goto i
hR:
	n = 16868561
	goto i
hQ:
	n = 16872547
	goto i
hP:
	n = 16876164
	goto i
hO:
	n = 16870347
	goto i
hN:
	n = 16877780
	goto i
hM:
	n = 16870799
	goto i
hL:
	n = 16870331
	goto i
iC:
	gv = gu
	goto iD
w:
	o = ct
	goto j
iE:
	o2 = *(*int32)(unsafe.Add(a, uint32(dP<<2)+uint32(_consts[36])))
	ct = o2
	goto w
Z:
	dP = base.I32_rotl(ar, int32(31))
	if base.B2i32(uint32(dP) <= 5)&(int32(base.Ui32(int32(43))>>(uint(dP)%32))&1) != 0 {
		goto iE
	}
	gw = ar&1 | 20
	goto ia
in:
	gx = 16884055
	if ar == 0 {
		ct = gx
		goto w
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if 2 < uint32(o0-1) {
		ct = gx
		goto w
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	gy = *(*int32)(unsafe.Add(a, uint32(o1)))
	if gy != 0 {
		goto iF
	}
	gz = 16884055
iG:
	o = gz
	goto j
iz:
	o = 16878078
	goto j
iA:
	o = 16882896
	goto j
iy:
	o = 16870844
	goto j
ix:
	o = 16872727
	goto j
iw:
	o = 16876676
	goto j
iv:
	o = 16874004
	goto j
iu:
	o = 16874114
	goto j
it:
	o = 16877245
	goto j
is:
	o = 16877065
	goto j
ir:
	o = 16874449
	goto j
iq:
	o = 16875018
	goto j
ip:
	o = 16868700
	goto j
io:
	o = 16875593
	goto j
im:
	o = 16877853
	goto j
il:
	o = 16874013
	goto j
ik:
	o = 16870322
	goto j
ij:
	o = 16875545
	goto j
ii:
	o = 16868561
	goto j
ih:
	o = 16872547
	goto j
ig:
	o = 16876164
	goto j
ie:
	o = 16870347
	goto j
id:
	o = 16877780
	goto j
ic:
	o = 16870799
	goto j
ib:
	o = 16870331
	goto j
iF:
	gz = gy
	goto iG
bT:
	gA = 0
	o5 = m.G1
	if o5 == 2 {
		goto iH
	}
	dR = dQ
	dS = 16900773
	cv = d
	gB = gA
iI:
	pe = m.G1
	if pe == 2 {
		goto iJ
	}
	gC = gA
iK:
	pl = m.G1
	if pl == 0 {
		goto iL
	}
	dU = gB
iM:
	pn = m.G1
	gD = 0
	if base.B2i32(pn == gD)|base.B2i32(gC == gD) != 0 {
		goto iN
	}
iO:
	pq = m.G1
	if pq == 0 {
		goto iP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	pA = m.G1
	if pA == 1 {
		x = dQ
		y = dN
		z = a3
		A = a4
		B = a5
		C = a6
		D = a7
		E = a8
		F = a9
		G = ba
		H = bb
		I = bc
		J = bd
		K = 13
		goto k
	}
	goto bU
iH:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 16
	o9 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = *(*int32)(unsafe.Add(a, uint32(cu)))
	pb = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	pc = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	dR = pa
	dS = pb
	cv = pc
	gB = pd
	goto iI
iQ:
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = 0
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 4
	pw = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = dR
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = dU
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 16
	goto aa
iJ:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	gC = pk
	goto iK
iL:
	pm = m.G0
	dT = pm - 16
	m.G0 = dT
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = cv
	dU = dT
	goto iM
iN:
	m.StepsLeft = c - 1
	po = Fn5876(m, dR, dS, cv)
	a = m.M
	c = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		goto iQ
	}
	goto iO
iP:
	m.G0 = dU + 16
	goto aa
bV:
	gE = aG + 4
	pC = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = pC + 1
	goto E
bW:
	m.G0 = d + 192
	goto bX
}
func Fn1996(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, gq, gr, gs, gt, gu, D, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var f, aS, dW, B, O, E, b6, dX, y, gE, gF, gG, gH, gI, gJ, gK int32
	var h, gL, dY, dZ, P, g, gM, d0, gN, gO, d, gP, gQ, aq, d1, gR int32
	var gS, d2, gT, aT, gU, ar, as, gV, b7, F, aU, Q, gW, d3, b8, gX int32
	var at, gY, gZ, g0, g1, g2, au, g3, g4, g5, g6, g7, C, d4, d5, b9 int32
	var ca, g8, g9, ha, hb, hc, hd, he, aV, hf, d6, aW, aX, hg, d7, hh int32
	var d8, hi, hj, G, hk, aY, cb, aZ, a0, hl, d9, ea, a1, a2, hm, eb int32
	var hn, ho, ec, hp, ed, cc, hq, hr, ee, hs, ef, eg, cd, ce, ht, hu int32
	var hv, hw, eh, R, hx, cf, cg, ch, ci, cj, hy, hz, hA, hB, hC, hD int32
	var av, hE, hF, hG, hH, ck, hI, Y, hJ, ei, ej, a3, e, hK, hL, hM int32
	var c, hN, hO, hP, ek, hQ, el, hR, em, en, eo, hS, ep, hT, eq, hU int32
	var er, es, et, eu, ev, a4, a5, K, u, hV, hW, Z, a6, hX, ew, ex int32
	var a7, ey, ez, cl, eA, eB, cm, cn, hY, eC, hZ, h0, h1, h2, h3, eD int32
	var h4, h5, aa, eE, h6, h7, h8, h9, ia, ib, ic, a8, id, a9, ie, ig int32
	var ih, aw, ii, eF, ij, ik, ax, il, co, cp, im, eG, in, io, eH, eI int32
	var ip, iq, ir, cq, cr, cs, is, it, iu, iv, iw, ix, eJ, iy, iz, iA int32
	var eK, iB, ab, iC, iD, eL, L, eM, iE, iF, iG, ba, ac, iH, iI, S int32
	var ct, eN, eO, eP, ay, eQ, cu, eR, eS, cv, eT, eU, eV, eW, ad, T int32
	var U, iJ, iK, H, iL, eX, iM, iN, iO, iP, iQ, cw, iR, iS, iT, bb int32
	var bc, eY, iU, iV, iW, iX, iY, iZ, i0, cx, i1, bd, eZ, cy, i2, e0 int32
	var i3, i4, cz, i5, i6, e1, i7, i8, e2, e3, i9, ja, jb, jc, jd, je int32
	var cA, jf, jg, jh, cB, ji, be, jj, bf, jk, bg, bh, e4, bi, az, jl int32
	var e5, jm, jn, jo, jp, jq, jr, js, e6, jt, ju, jv, jw, jx, jy, jz int32
	var e7, jA, e8, jB, cC, jC, e9, bj, fa, jD, jE, jF, jG, jH, jI, fb int32
	var jJ, jK, jL, jM, jN, jO, jP, fc, jQ, jR, jS, jT, jU, cD, jV, jW int32
	var jX, bk, bl, fd, jY, jZ, j0, j1, j2, j3, j4, cE, j5, bm, fe, cF int32
	var j6, ff, j7, j8, cG, j9, ka, fg, kb, kc, fh, fi, kd, ke, kf, kg int32
	var kh, ki, cH, kj, kk, kl, cI, km, aA, kn, fj, fk, fl, v, fm, ko int32
	var fn, aB, ae, kp, fo, kq, kr, ks, bn, kt, ku, fp, kv, af, fq, kw int32
	var fr, fs, ft, z, kx, fu, cJ, ky, kz, kA, bo, kB, fv, cK, kC, kD int32
	var kE, kF, bp, kG, kH, kI, bq, kJ, kK, cL, kL, kM, kN, br, kO, fw int32
	var cM, kP, fx, kQ, kR, kS, bs, kT, kU, fy, kV, kW, aC, kX, fz, kY int32
	var kZ, k0, fA, fB, k1, cN, V, k2, fC, bt, cO, aD, k3, k4, k5, ag int32
	var k6, k7, bu, k8, fD, cP, cQ, k9, la, lb, ah, lc, fE, fF, bv, cR int32
	var ld, cS, le, lf, lg, lh, li, cT, lj, lk, ll, N, cU, cV, lm, ln int32
	var lo, lp, lq, lr, ls, bw, lt, cW, lu, cX, fG, fH, fI, lv, lw, fJ int32
	var lx, ly, fK, lz, lA, lB, lC, lD, cY, lE, lF, lG, lH, lI, lJ, cZ int32
	var lK, lL, lM, lN, bx, by, bz, bA, bB, bC, lO, ai, aj, ak, al, am int32
	var an, lP, lQ, lR, c0, c1, c2, c3, c4, c5, lS, lT, bD, lU, lV, lW int32
	var c6, bE, bF, bG, bH, bI, bJ, bK, bL, bM, lX, bN, lY, lZ, l2, l3 int32
	var l4, l5, l6, fL, l7, l8, l9, ma, mb, mc, md, fM, me, fN, fO, fP int32
	var fQ, mf, fR, fS, bO, bP, mg, mh, mi, fT, mj, mk, fU, ml, mm, fV int32
	var fW, mn, mo, mp, mq, mr, ms, mt, fX, mu, mv, mw, mx, my, mz, mA int32
	var mB, bQ, mC, mD, mE, bR, aE, aF, aG, aH, ao, aI, aJ, aK, aL, mF int32
	var c7, mG, fY, mH, mI, mJ, mK, mL, fZ, mM, mN, bS, c8, mO, mP, mQ int32
	var mR, mS, mT, mU, c9, mV, f0, mW, mX, da, mY, f1, mZ, m0, f2, f3 int32
	var m1, m2, m3, m4, m5, m6, f4, m7, m8, m9, na, nb, db, dc, bT, dd int32
	var de, df, dg, dh, aM, di, nc, nd, ne, nf, dj, dk, dl, dm, dn, do int32
	var bU, dp, dq, dr, ng, ds, nh, ni, nj, nk, nl, dt, nm, nn, no, W int32
	var f5, f6, np, nq, nr, ns, nt, nu, nv, bV, nw, nx, ny, bW, aN, nz int32
	var f7, nA, nB, aO, nC, bX, nD, nE, nF, bY, nG, nH, f8, nI, du, nJ int32
	var nK, nL, dv, dw, dx, dy, nM, nN, nO, nP, nQ, nR, dz, nS, nT, nU int32
	var nV, nW, dA, dB, dC, dD, bZ, dE, dF, dG, dH, dI, nX, dJ, nY, nZ int32
	var n0, n1, n2, dK, n3, n4, n5, X, f9, ga, n6, n7, n8, n9, oa, ob int32
	var oc, b0, od, oe, of, b1, aP, og, gb, oh, oi, aQ, oj, b2, ok, ol int32
	var om, b3, on, oo, gc, op, dL, oq, or, os, dM, dN, dO, dP, ot, ou int32
	var ov, ow, ox, oy, dQ, oz, oA, oB, oC, oD, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, oE, oF, dR, oG, oH, oI, i, j, k, l, n, o int32
	var p, q, r, s, oJ, oK, oL, oM, oN, oO, I, oP, oQ, oR int32
	var oS, A, oT, gn, w, oU, x, oV, b4, ap, dS, b5, aR, dT, dU, dV int64
	var gp, t int64
	_, _, _, _, _, _, _, _ = iD, i6, ka, kv, mn, nH, oo, oV
	J = 0
	gq = m.G1
	if gq == 2 {
		goto B
	}
	f = l0
	aS = l1
	dW = J
	B = J
	O = J
	E = J
	b6 = J
	dX = J
	y = J
	A = 0
C:
	gE = m.G1
	if gE == 2 {
		goto D
	}
	h = J
E:
	gL = m.G1
	if gL == 0 {
		goto F
	}
	P = dW
	g = dX
G:
	gM = m.G1
	d0 = 0
	if base.B2i32(gM == d0)|base.B2i32(h == d0) != 0 {
		goto H
	}
	d = b6
I:
	gP = m.G1
	gQ = m.G1
	if gQ != 0 {
		goto J
	}
	aq = base.B2i32(f == d)
K:
	if aq != 0 {
		goto L
	}
	d1 = 1
M:
	if d1 == 0 {
		bx = aq
		by = P
		bz = B
		bA = O
		bB = E
		bC = y
		b4 = A
		goto f
	}
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
	aT = aq
O:
	gU = m.G1
	if gU == 0 {
		goto P
	}
	F = aT
	aU = P
	Q = O
Q:
	gW = m.G1
	if gW == 0 {
		goto R
	}
	b8 = aU
S:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(h == 2) != 0 {
		goto T
	}
U:
	ck = b8
s:
	hI = m.G1
	if hI == 0 {
		goto V
	}
	a3 = ck
	e = E
W:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(h == 3) != 0 {
		goto X
	}
	c = B
Y:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	ek = F
aa:
	hQ = m.G1
	if hQ == 0 {
		goto ab
	}
	a4 = ek
	a5 = a3
	K = Q
	u = y
	w = A
ac:
	hV = m.G1
	if hV == 0 {
		goto ad
	}
	Z = a4
	a6 = a5
ae:
	hX = m.G1
	if hX == 0 {
		goto af
	}
	cm = Z
	cn = a6
ag:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 5) != 0 {
		goto ah
	}
	ab = cm
ai:
	iC = m.G1
	if iC == 0 {
		goto aj
	}
	L = ab
	eM = cn
ak:
	iE = m.G1
	if iE == 0 {
		goto al
	}
	eU = L
	eV = eM
	eW = K
am:
	ad = eU
	T = eV
	U = eW
c:
	iJ = m.G1
	if iJ == 0 {
		goto an
	}
	H = ad
ao:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(h == 6) != 0 {
		goto ap
	}
	be = T
aq:
	jj = m.G1
	if jj != 0 {
		goto ar
	}
	bf = base.B2i32(0 <= be)
as:
	jk = m.G1
	if jk == 0 {
		goto at
	}
	bi = be
	az = bf
au:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(h == 7) != 0 {
		goto av
	}
aw:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(h == 8) != 0 {
		goto ax
	}
	aA = bi
ay:
	kn = m.G1
	if kn == 0 {
		goto az
	}
	fk = H
aA:
	fl = fk
	v = aA
	fm = az
aB:
	ko = m.G1
	if ko == 0 {
		goto aC
	}
	aB = fl
	ae = fm
aD:
	kp = m.G1
	if aB != 0 {
		goto aE
	}
	fo = 1
aF:
	if fo != 0 {
		goto aG
	}
	ft = aB
	z = ae
aH:
	kx = m.G1
	if kx == 0 {
		goto aI
	}
	cJ = ft
aJ:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(h == 10) != 0 {
		goto aK
	}
	bo = cJ
aL:
	kB = m.G1
	if kB == 0 {
		goto aM
	}
	cK = bo
aN:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(h == 11) != 0 {
		goto aO
	}
aP:
	kE = m.G1
	if kE == 0 {
		goto aQ
	}
	bp = cK
aR:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(h == 12) != 0 {
		goto aS
	}
	x = w
aT:
	kI = m.G1
	if kI != 0 {
		goto aU
	}
	bq = base.B2i32(x < 0)
aV:
	kJ = m.G1
	if kJ == 0 {
		goto aW
	}
	cL = bq
aX:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(h == 13) != 0 {
		goto aY
	}
	br = cL
aZ:
	kO = m.G1
	if kO == 0 {
		goto a0
	}
	cM = br
a1:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(h == 14) != 0 {
		goto a2
	}
a3:
	kR = m.G1
	if kR == 0 {
		goto a4
	}
	bs = cM
a5:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(h == 15) != 0 {
		goto a6
	}
a7:
	fy = bs
a8:
	kV = m.G1
	if kV == 0 {
		goto a9
	}
	aC = fy
ba:
	kX = m.G1
	if aC != 0 {
		goto bb
	}
	fz = 1
bc:
	if fz != 0 {
		goto bd
	}
	fB = aC
be:
	k1 = m.G1
	if k1 == 0 {
		goto bf
	}
	bt = fB
	cO = v
	aD = z
bg:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(h == 17) != 0 {
		goto bh
	}
	ag = cO
bi:
	k6 = m.G1
	if k6 == 0 {
		goto bj
	}
	bu = bt
bk:
	k8 = m.G1
	if bu != 0 {
		goto bl
	}
	fD = 1
bm:
	if fD != 0 {
		goto bn
	}
	bv = bu
	cR = aD
bo:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(h == 19) != 0 {
		goto bp
	}
bq:
	bx = bv
	by = ag
	bz = c
	bA = cR
	bB = e
	bC = u
	b4 = x
f:
	lO = m.G1
	if lO == 0 {
		goto br
	}
	ai = bx
	aj = by
	ak = bz
	al = bA
	am = bB
	an = bC
	ap = b4
d:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(h == 20) != 0 {
		goto bs
	}
bt:
	lR = m.G1
	if lR == 0 {
		goto bu
	}
	c0 = ai
	c1 = aj
	c2 = ak
	c3 = al
	c4 = am
	c5 = an
	dS = ap
bv:
	lS = m.G1
	if lS == 0 {
		goto bw
	}
	bD = f
bx:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(h == 21) != 0 {
		goto by
	}
bz:
	lW = m.G1
	if lW == 0 {
		goto bA
	}
	c6 = bD
	bE = c0
	bF = c1
	bG = h
	bH = c2
	bI = c3
	bJ = c4
	bK = d
	bL = g
	bM = c5
	b5 = dS
bB:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(bG == 22) != 0 {
		goto bC
	}
bD:
	mA = m.G1
	if mA == 0 {
		goto bE
	}
	bQ = c6
bF:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(bG == 23) != 0 {
		goto bG
	}
bH:
	mE = m.G1
	if mE == 0 {
		goto bI
	}
	bR = bQ
	aE = bE
	aF = bF
	aG = bG
	aH = bH
	ao = bI
	aI = bJ
	aJ = bK
	aK = bL
	aL = bM
	aR = b5
g:
	mF = m.G1
	if mF != 0 {
		goto bJ
	}
	c7 = 17882132
bK:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(aG == 24) != 0 {
		goto bL
	}
bM:
	nb = m.G1
	if nb == 0 {
		goto bN
	}
	db = c7
	dc = aE
	bT = aF
	dd = aG
	de = aH
	df = ao
	dg = aI
	dh = aJ
	aM = aK
	di = aL
	dT = aR
bO:
	nc = m.G1
	if nc == 0 {
		goto bP
	}
bQ:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(dd == 25) != 0 {
		goto bR
	}
bS:
	nf = m.G1
	if nf == 0 {
		goto bT
	}
	dj = db
	dk = dc
	dl = bT
	dm = dd
	dn = de
	do = df
	bU = dg
	dp = dh
	dq = aM
	dr = di
	dU = dT
bU:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(dm == 26) != 0 {
		goto bV
	}
bW:
	nW = m.G1
	if nW == 0 {
		goto bX
	}
	dA = dj
	dB = dk
	dC = dl
	dD = dm
	bZ = dn
	dE = do
	dF = bU
	dG = dp
	dH = dq
	dI = dr
	dV = dU
bY:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(dD == 27) != 0 {
		goto bZ
	}
b0:
	oD = m.G1
	if oD == 0 {
		goto b1
	}
	gd = dA
	ge = dB
	gf = dC
	gg = dD
	gh = bZ
	gi = dE
	gj = dF
	gk = dG
	gl = dH
	gm = dI
	gp = dV
b2:
	oE = m.G1
	if oE == 0 {
		goto b3
	}
	dR = gd
b4:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(gg == 28) != 0 {
		goto b5
	}
b6:
	oI = m.G1
	if oI == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 44
	gu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	gw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gB = *(*int32)(unsafe.Add(a, uint32(D)+28))
	oS = *(*int64)(unsafe.Add(a, uint32(D)+32))
	gC = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = gv
	aS = gD
	dW = gw
	B = gy
	O = gx
	E = gz
	b6 = gA
	dX = gB
	y = gC
	A = oS
	goto C
a:
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = s
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 4
	oO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = r
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 44
	m.StepsLeft = b
	return 0
D:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	h = gK
	goto E
F:
	dY = m.G0
	dZ = dY - 16
	m.G0 = dZ
	P = dY
	g = dZ
	goto G
H:
	m.StepsLeft = b - 1
	gN = Fn2845(m, aS, 11, 16873065, 3329)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		i = f
		j = aS
		k = P
		l = B
		n = O
		o = E
		p = b6
		q = g
		r = y
		t = A
		s = 0
		goto a
	}
	d = gN
	goto I
J:
	aq = aS
	goto K
L:
	d1 = gP
	goto M
N:
	m.StepsLeft = b - 1
	gS = Fn2820(m, f, d)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	gT = m.G1
	if gT == d2 {
		i = f
		j = aq
		k = P
		l = B
		n = O
		o = E
		p = d
		q = g
		r = y
		t = A
		s = d2
		goto a
	}
	aT = gS
	goto O
P:
	if d == 0 {
		ai = aT
		aj = P
		ak = B
		al = O
		am = E
		an = y
		ap = A
		goto d
	}
	if d&3 != 0 {
		ai = aT
		aj = P
		ak = B
		al = O
		am = E
		an = y
		ap = A
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = ar & 31
	gV = base.B2i32(as == 27)
	if as == 27 {
		ai = ar
		aj = as
		ak = B
		al = gV
		am = E
		an = y
		ap = A
		goto d
	}
	b7 = ar & 2048
	if b7 != 0 {
		ai = ar
		aj = as
		ak = B
		al = b7
		am = E
		an = y
		ap = A
		goto d
	}
	F = ar
	aU = base.B2i32(as != 5)
	Q = b7
	goto Q
R:
	if aU != 0 {
		ck = aU
		goto s
	}
	d3 = base.B2i32(F&49152 == 0)
	if F&49152 == 0 {
		ck = d3
		goto s
	}
	b8 = d3
	goto S
T:
	at = 0
	gY = m.G1
	if gY == 2 {
		goto b8
	}
	C = d
	d4 = at
	d5 = at
	b9 = at
	ca = at
b9:
	g8 = m.G1
	if g8 == 2 {
		goto ca
	}
	aV = at
cb:
	hf = m.G1
	if hf == 0 {
		goto cc
	}
	aW = d4
	aX = d5
cd:
	hg = m.G1
	if aX != 0 {
		goto ce
	}
	d7 = 1
cf:
	if d7 == 0 {
		R = aW
		goto b
	}
	hh = m.G1
	d8 = 0
	if base.B2i32(hh == d8)|base.B2i32(aV == d8) != 0 {
		goto cg
	}
ch:
	hj = m.G1
	if hj == 0 {
		goto ci
	}
	aY = aW
	cb = aX
	aZ = b9
	a0 = ca
cj:
	hl = m.G1
	if hl == 0 {
		goto ck
	}
	a1 = aY
	a2 = cb
cl:
	hm = m.G1
	if a2 != 0 {
		goto cm
	}
	eb = 1
cn:
	if eb != 0 {
		goto co
	}
	cc = a1
cp:
	hq = m.G1
	if hq == 0 {
		goto cq
	}
	ef = cc
	eg = a2
cr:
	cd = ef
	ce = eg
cs:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aV == 2) != 0 {
		goto ct
	}
cu:
	hv = m.G1
	if hv == 0 {
		goto cv
	}
	eh = cd
cw:
	R = eh
b:
	hx = m.G1
	if hx == 0 {
		goto cx
	}
t:
	hH = m.G1
	if hH == 1 {
		i = f
		j = F
		k = b8
		l = B
		n = Q
		o = E
		p = d
		q = g
		r = y
		t = A
		s = 2
		goto a
	}
	goto U
b8:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 20
	g2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(au)))
	g4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	C = g3
	d4 = g7
	d5 = g4
	b9 = g6
	ca = g5
	goto b9
h:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = cj
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(av))) = C
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = ch
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 20
	goto t
ca:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	aV = he
	goto cb
cc:
	d6 = *(*int32)(unsafe.Add(a, uint32(C)))
	aW = d6
	aX = base.B2i32(d6&1074321408 == 0)
	goto cd
ce:
	d7 = hg
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn3983(m, C)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		cf = aW
		cg = aX
		ch = b9
		ci = ca
		cj = 0
		goto h
	}
	goto ch
ci:
	G = *(*int32)(unsafe.Add(a, uint32(C)))
	if G&8192 == 0 {
		R = G
		goto b
	}
	if G&1073745920 == 0 {
		R = G
		goto b
	}
	if C == 0 {
		R = G
		goto b
	}
	if C&3 != 0 {
		R = G
		goto b
	}
	if G&31 == 27 {
		R = G
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aY = G
	cb = 1
	aZ = base.B2i32(uint32(G&532676608) < 12582912)
	a0 = hk
	goto cj
ck:
	if aZ != 0 {
		cd = aY
		ce = cb
		goto cs
	}
	d9 = 127
	ea = int32(uint32(aY)>>22) & d9
	a1 = ea
	a2 = base.B2i32(ea != d9)
	goto cl
cm:
	eb = hm
	goto cn
co:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(aV == 1) != 0 {
		goto cy
	}
	ed = a1
cz:
	cc = ed
	goto cp
cy:
	m.StepsLeft = b - 1
	ho = Fn604(m, C)
	a = m.M
	b = m.StepsLeft
	ec = 1
	hp = m.G1
	if hp == ec {
		cf = a1
		cg = a2
		ch = aZ
		ci = a0
		cj = ec
		goto h
	}
	ed = ho
	goto cz
cq:
	m.StepsLeft = b - 1
	hr = Fn611(m, cc)
	a = m.M
	b = m.StepsLeft
	ee = hr + 12
	hs = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = ee
	eg = hs
	goto cr
ct:
	m.StepsLeft = b - 1
	Fn3975(m, C, a0, 0, ce)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		cf = cd
		cg = ce
		ch = aZ
		ci = a0
		cj = 2
		goto h
	}
	goto cu
cv:
	hw = *(*int32)(unsafe.Add(a, uint32(C)))
	eh = hw
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(C))) = R & -3145729
	goto t
V:
	Y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	hJ = base.B2i32(Y == 0)
	if Y == 0 {
		c0 = F
		c1 = hJ
		c2 = B
		c3 = Q
		c4 = Y
		c5 = y
		dS = A
		goto bv
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	ej = base.B2i32(ei < 0)
	if ei < 0 {
		c6 = f
		bE = F
		bF = ej
		bG = h
		bH = B
		bI = Q
		bJ = Y
		bK = d
		bL = g
		bM = y
		b5 = A
		goto bB
	}
	a3 = ej
	e = Y
	goto W
X:
	m.StepsLeft = b - 1
	hL = Fn1940(m, f)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		i = f
		j = F
		k = a3
		l = B
		n = Q
		o = e
		p = d
		q = g
		r = y
		t = A
		s = 3
		goto a
	}
	c = hL
	goto Y
Z:
	m.StepsLeft = b - 1
	hO = Fn1902(m, d, F)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		i = f
		j = F
		k = a3
		l = c
		n = Q
		o = e
		p = d
		q = g
		r = y
		t = A
		s = 4
		goto a
	}
	ek = hO
	goto aa
ab:
	el = 12
	hR = *(*int32)(unsafe.Add(a, uint32(e+el)))
	*(*int32)(unsafe.Add(a, uint32(c+el))) = hR & -65537
	em = 68
	oT = *(*int64)(unsafe.Add(a, uint32(e+em)))
	*(*int64)(unsafe.Add(a, uint32(c+em))) = oT
	en = 76
	gn = *(*int64)(unsafe.Add(a, uint32(e+en)))
	*(*int64)(unsafe.Add(a, uint32(c+en))) = gn
	eo = 20
	hS = *(*int32)(unsafe.Add(a, uint32(e+eo)))
	*(*int32)(unsafe.Add(a, uint32(c+eo))) = hS
	ep = 128
	hT = *(*int32)(unsafe.Add(a, uint32(e+ep)))
	*(*int32)(unsafe.Add(a, uint32(c+ep))) = hT
	eq = 16
	hU = *(*int32)(unsafe.Add(a, uint32(e+eq)))
	*(*int32)(unsafe.Add(a, uint32(c+eq))) = hU
	er = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if er != 2 {
		goto cA
	}
cB:
	es = 28
	et = c + es
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(e+es)))
	a4 = et
	a5 = eu
	K = ev
	u = base.B2i32(eu == ev)
	w = gn
	goto ac
cA:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = er
	goto cB
ad:
	if u != 0 {
		ad = a4
		T = a5
		U = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = K
	hW = *(*int32)(unsafe.Add(a, _consts[37]))
	Z = hW
	a6 = base.B2i32(a5 == 1214)
	goto ae
af:
	if a6 != 0 {
		L = Z
		eM = a6
		goto ak
	}
	ew = 0
	ex = base.B2i32(Z == ew)
	if ex == ew {
		goto cC
	}
	eA = Z
	eB = ex
cD:
	cm = eA
	cn = eB
	goto ag
cC:
	a7 = Z
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a7)))
	ez = base.B2i32(c == ey)
	if c == ey {
		ad = a7
		T = ez
		U = K
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if cl != 0 {
		a7 = cl
		goto cE
	}
	eA = cl
	eB = ez
	goto cD
ah:
	eC = 0
	hZ = m.G1
	if hZ == 2 {
		goto cF
	}
	aa = 8
	eE = eC
cG:
	h6 = m.G1
	if h6 == 2 {
		goto cH
	}
	a8 = eC
cI:
	id = m.G1
	if id != 0 {
		goto cJ
	}
	a9 = base.B2i32(aa < 0)
cK:
	ie = m.G1
	if ie == 0 {
		goto cL
	}
	aw = a9
cM:
	ii = m.G1
	eF = 0
	if base.B2i32(ii == eF)|base.B2i32(a8 == eF) != 0 {
		goto cN
	}
	ax = aa
cO:
	il = m.G1
	if il == 0 {
		goto cP
	}
	co = ax
	cp = aw
cQ:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(a8 == 1) != 0 {
		goto cR
	}
cS:
	io = m.G1
	if io == 0 {
		goto cT
	}
	eH = co
	eI = cp
cU:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(a8 == 2) != 0 {
		goto cV
	}
cW:
	ir = m.G1
	if ir == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iB = m.G1
	if iB == 1 {
		i = f
		j = cm
		k = cn
		l = c
		n = K
		o = e
		p = d
		q = g
		r = u
		t = w
		s = 5
		goto a
	}
	ab = eK
	goto ai
cF:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(eD)))
	h5 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	aa = h4
	eE = h5
	goto cG
i:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = cs
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cq
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = cr
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 8
	eK = 0
	goto u
cH:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	a8 = ic
	goto cI
cJ:
	a9 = eE
	goto cK
cL:
	if a9 != 0 {
		co = aa
		cp = a9
		goto cQ
	}
	ig = *(*int32)(unsafe.Add(a, _consts[8]))
	ih = *(*int32)(unsafe.Add(a, uint32(ig+552)))
	aw = ih
	goto cM
cN:
	m.StepsLeft = b - 1
	ij = Fn1430(m, aw, aa)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		cq = aa
		cr = aw
		cs = 0
		goto i
	}
	ax = ij
	goto cO
cP:
	if ax == 0 {
		eH = ax
		eI = aw
		goto cU
	}
	eK = ax
	goto u
cR:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	eG = 1
	in = m.G1
	if in == eG {
		cq = co
		cr = cp
		cs = eG
		goto i
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		cq = eH
		cr = eI
		cs = 2
		goto i
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	iD = 17860628
	eL = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = eL
	ad = ab
	T = eL
	U = K
	goto c
al:
	iF = base.B2i32(L == 0)
	if L == 0 {
		ad = L
		T = iF
		U = K
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(L)))
	if iG == c {
		goto cY
	}
	ba = L
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	iH = base.B2i32(ac == 0)
	if ac == 0 {
		ad = ac
		T = ba
		U = iH
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c != iI {
		ba = ac
		goto cZ
	}
	S = ac
	ct = ba + 4
c0:
	eN = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = eN
	if S == 0 {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, _consts[8]))
	if eO != 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	Fn6053(m, S)
	a = m.M
	b = m.StepsLeft
j:
	eU = S
	eV = ct
	eW = eN
	goto am
cY:
	S = L
	ct = 17860628
	goto c0
c1:
	eP = *(*int32)(unsafe.Add(a, uint32(eO+552)))
	m.StepsLeft = b - 1
	ay = Fn6057(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, S)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto j
	}
	eQ = eP + 4
	cu = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if uint32(cu) < uint32(ay) {
		goto c2
	}
	eR = ay
c3:
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cu - eR
	eS = eP + 632
	cv = *(*int32)(unsafe.Add(a, uint32(eS)))
	if uint32(cv) < uint32(ay) {
		goto c4
	}
	eT = ay
c5:
	*(*int32)(unsafe.Add(a, uint32(eS))) = cv - eT
	goto j
c2:
	eR = cu
	goto c3
c4:
	eT = cv
	goto c5
an:
	iK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	H = iK
	goto ao
ap:
	eX = 0
	iM = m.G1
	if iM == 2 {
		goto c6
	}
	bb = H
	bc = 3
	eY = eX
c7:
	iU = m.G1
	if iU == 2 {
		goto c8
	}
	cx = eX
c9:
	i1 = m.G1
	if i1 == 0 {
		goto da
	}
	cy = eY
db:
	i2 = m.G1
	e0 = 0
	if base.B2i32(i2 == e0)|base.B2i32(cx == e0) != 0 {
		goto dc
	}
	cz = bb
dd:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(cx == 1) != 0 {
		goto de
	}
df:
	i8 = m.G1
	if i8 == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ji = m.G1
	if ji == 1 {
		i = f
		j = H
		k = T
		l = c
		n = U
		o = e
		p = d
		q = g
		r = u
		t = w
		s = 6
		goto a
	}
	be = cB
	goto aq
c6:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 12
	iQ = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(cw)))
	iS = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	bb = iR
	bc = iT
	eY = iS
	goto c7
v:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = e3
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = e2
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = cy
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 12
	cB = 0
	goto k
c8:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	cx = i0
	goto c9
da:
	m.StepsLeft = b - 1
	bd = Fn5855(m)
	a = m.M
	b = m.StepsLeft
	eZ = 0
	if base.B2i32(eZ <= bd)&base.B2i32(bd < bc) != eZ {
		cy = bd
		goto db
	}
	cB = bd
	goto k
dc:
	m.StepsLeft = b - 1
	i3 = Fn1877(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e2 = bb
		e3 = 0
		goto v
	}
	cz = i3
	goto dd
de:
	m.StepsLeft = b - 1
	i6 = Fn5905(m, cy)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	i7 = m.G1
	if i7 == e1 {
		e2 = cz
		e3 = e1
		goto v
	}
	goto df
dg:
	cB = cz
	goto k
ar:
	bf = U
	goto as
at:
	if bf != 0 {
		fl = H
		v = be
		fm = bf
		goto aB
	}
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
	bh = bg - 33
	if 15 < uint32(bh) {
		bR = f
		aE = H
		aF = bh
		aG = h
		aH = c
		ao = bg
		aI = e
		aJ = d
		aK = g
		aL = u
		aR = w
		goto g
	}
	e4 = base.B2i32(int32(1)<<(uint(bh)%32)&33025 == 0)
	if int32(1)<<(uint(bh)%32)&33025 == 0 {
		bR = f
		aE = H
		aF = e4
		aG = h
		aH = c
		ao = bg
		aI = e
		aJ = d
		aK = g
		aL = u
		aR = w
		goto g
	}
	bi = e4
	az = bg
	goto au
av:
	e5 = 0
	jm = m.G1
	if jm == 2 {
		goto dh
	}
	e6 = e5
di:
	jt = m.G1
	if jt == 2 {
		goto dj
	}
	e7 = e5
dk:
	jA = m.G1
	if jA == 0 {
		goto dl
	}
	cC = e6
dm:
	jC = m.G1
	e9 = 0
	if base.B2i32(jC == e9)|base.B2i32(e7 == e9) != 0 {
		goto dn
	}
l:
	jO = m.G1
	if jO == 1 {
		i = f
		j = H
		k = bi
		l = c
		n = az
		o = e
		p = d
		q = g
		r = u
		t = w
		s = 7
		goto a
	}
	goto aw
dh:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	e6 = js
	goto di
do:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = fa
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	fb = 4
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + fb
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = cC
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + fb
	goto l
dj:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	e7 = jz
	goto dk
dl:
	e8 = *(*int32)(unsafe.Add(a, _consts[8]))
	if e8 == 0 {
		goto l
	}
	jB = *(*int32)(unsafe.Add(a, uint32(e8+552)))
	cC = jB
	goto dm
dn:
	bj = 1
	fa = 0
	m.StepsLeft = b - 1
	Fn1521(m, cC, bj, bj, bj, fa)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == bj {
		goto do
	}
	goto l
ax:
	fc = 0
	jQ = m.G1
	if jQ == 2 {
		goto dp
	}
	bk = H
	bl = 3
	fd = fc
dq:
	jY = m.G1
	if jY == 2 {
		goto dr
	}
	cE = fc
ds:
	j5 = m.G1
	if j5 == 0 {
		goto dt
	}
	cF = fd
du:
	j6 = m.G1
	ff = 0
	if base.B2i32(j6 == ff)|base.B2i32(cE == ff) != 0 {
		goto dv
	}
	cG = bk
dw:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(cE == 1) != 0 {
		goto dx
	}
dy:
	kc = m.G1
	if kc == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	km = m.G1
	if km == 1 {
		i = f
		j = H
		k = bi
		l = c
		n = az
		o = e
		p = d
		q = g
		r = u
		t = w
		s = 8
		goto a
	}
	aA = cI
	goto ay
dp:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 12
	jU = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(cD)))
	jW = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	bk = jV
	bl = jX
	fd = jW
	goto dq
w:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = fi
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = fh
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cF
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 12
	cI = 0
	goto m
dr:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	cE = j4
	goto ds
dt:
	m.StepsLeft = b - 1
	bm = Fn5855(m)
	a = m.M
	b = m.StepsLeft
	fe = 0
	if base.B2i32(fe <= bm)&base.B2i32(bm < bl) != fe {
		cF = bm
		goto du
	}
	cI = bm
	goto m
dv:
	m.StepsLeft = b - 1
	j7 = Fn1877(m, bk, bl)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		fh = bk
		fi = 0
		goto w
	}
	cG = j7
	goto dw
dx:
	m.StepsLeft = b - 1
	ka = Fn5905(m, cF)
	a = m.M
	b = m.StepsLeft
	fg = 1
	kb = m.G1
	if kb == fg {
		fh = cG
		fi = fg
		goto w
	}
	goto dy
dz:
	cI = cG
	goto m
az:
	fj = base.B2i32(aA < 0)
	if aA < 0 {
		bR = f
		aE = fj
		aF = aA
		aG = h
		aH = c
		ao = az
		aI = e
		aJ = d
		aK = g
		aL = u
		aR = w
		goto g
	}
	fk = fj
	goto aA
aC:
	fn = *(*int32)(unsafe.Add(a, _consts[38]))
	aB = base.B2i32(uint32(v) <= uint32(fn))
	ae = fn
	goto aD
aE:
	fo = kp
	goto aF
aG:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(h == 9) != 0 {
		goto dA
	}
	bn = aB
dB:
	kt = m.G1
	if kt == 0 {
		goto dC
	}
	fr = bn
	fs = ae
dD:
	ft = fr
	z = fs
	goto aH
dA:
	m.StepsLeft = b - 1
	kr = Fn5888(m, v, 3, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		i = f
		j = aB
		k = v
		l = c
		n = ae
		o = e
		p = d
		q = g
		r = u
		t = w
		s = 9
		goto a
	}
	bn = kr
	goto dB
dC:
	if bn == -1 {
		goto dE
	}
dF:
	fp = ae
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = 17841772
	af = *(*int32)(unsafe.Add(a, _consts[38]))
	if fp == af {
		goto dH
	}
	fq = af
dI:
	*(*int32)(unsafe.Add(a, _consts[38])) = fq
	kw = base.B2i32(uint32(af) < uint32(v))
	if uint32(af) < uint32(v) {
		fp = af
		goto dG
	}
	fr = kw
	fs = af
	goto dD
dE:
	ku = *(*int32)(unsafe.Add(a, _consts[24]))
	if ku == 8 {
		db = f
		dc = bn
		bT = v
		dd = h
		de = c
		df = ae
		dg = e
		dh = d
		aM = g
		di = u
		dT = w
		goto bO
	}
	goto dF
dH:
	fq = v
	goto dI
aI:
	fu = c + 8
	*(*int32)(unsafe.Add(a, uint32(fu))) = v
	cJ = fu
	goto aJ
aK:
	m.StepsLeft = b - 1
	kz = Fn1887(m, e)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		i = f
		j = cJ
		k = v
		l = c
		n = z
		o = e
		p = d
		q = g
		r = u
		t = w
		s = 10
		goto a
	}
	bo = kz
	goto aL
aM:
	fv = base.B2i32(bo < 0)
	if bo < 0 {
		dj = f
		dk = fv
		dl = v
		dm = h
		dn = c
		do = z
		bU = e
		dp = d
		dq = g
		dr = u
		dU = w
		goto bU
	}
	cK = fv
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1893(m, e, 0)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		i = f
		j = cK
		k = v
		l = c
		n = z
		o = e
		p = d
		q = g
		r = u
		t = w
		s = 11
		goto a
	}
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bp = kF
	goto aR
aS:
	m.StepsLeft = b - 1
	oU = Fn5914(m, bp)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		i = f
		j = bp
		k = v
		l = c
		n = z
		o = e
		p = d
		q = g
		r = u
		t = w
		s = 12
		goto a
	}
	x = oU
	goto aT
aU:
	bq = bp
	goto aV
aW:
	if bq != 0 {
		fy = bq
		goto a8
	}
	kK = 17882132
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	cL = kK
	goto aX
aY:
	m.StepsLeft = b - 1
	kM = Fn1887(m, c)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		i = f
		j = cL
		k = v
		l = c
		n = z
		o = e
		p = d
		q = g
		r = u
		t = x
		s = 13
		goto a
	}
	br = kM
	goto aZ
a0:
	fw = base.B2i32(br < 0)
	if br < 0 {
		dA = f
		dB = fw
		dC = v
		dD = h
		bZ = c
		dE = z
		dF = e
		dG = d
		dH = g
		dI = u
		dV = x
		goto bY
	}
	cM = fw
	goto a1
a2:
	fx = 1
	m.StepsLeft = b - 1
	Fn1893(m, c, fx)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == fx {
		i = f
		j = cM
		k = v
		l = c
		n = z
		o = e
		p = d
		q = g
		r = u
		t = x
		s = 14
		goto a
	}
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bs = kS
	goto a5
a6:
	m.StepsLeft = b - 1
	oV = Fn5899(m, bs, x, 0)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		i = f
		j = bs
		k = v
		l = c
		n = z
		o = e
		p = d
		q = g
		r = u
		t = x
		s = 15
		goto a
	}
	goto a7
a9:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aC = base.B2i32(kW&4 == 0)
	goto ba
bb:
	fz = kX
	goto bc
bd:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(h == 16) != 0 {
		goto dJ
	}
	fA = aC
dK:
	fB = fA
	goto be
dJ:
	m.StepsLeft = b - 1
	kZ = Fn1927(m, f)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		i = f
		j = aC
		k = v
		l = c
		n = z
		o = e
		p = d
		q = g
		r = u
		t = x
		s = 16
		goto a
	}
	fA = kZ
	goto dK
bf:
	cN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cN == 0 {
		gd = f
		ge = cN
		gf = v
		gg = h
		gh = c
		gi = z
		gj = e
		gk = d
		gl = g
		gm = u
		gp = x
		goto b2
	}
	V = *(*int32)(unsafe.Add(a, uint32(cN - -64)))
	k2 = base.B2i32(V == 0)
	if V == 0 {
		bx = V
		by = k2
		bz = c
		bA = z
		bB = e
		bC = u
		b4 = x
		goto f
	}
	fC = base.B2i32(V == d)
	if V == d {
		bx = V
		by = fC
		bz = c
		bA = z
		bB = e
		bC = u
		b4 = x
		goto f
	}
	bt = V
	cO = fC
	aD = c - -64
	goto bg
bh:
	m.StepsLeft = b - 1
	k4 = Fn2817(m, bt)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		i = f
		j = bt
		k = cO
		l = c
		n = aD
		o = e
		p = d
		q = g
		r = u
		t = x
		s = 17
		goto a
	}
	ag = k4
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(aD))) = ag
	k7 = *(*int32)(unsafe.Add(a, _consts[39]))
	bu = k7
	goto bk
bl:
	fD = k8
	goto bm
bn:
	cP = bu
	cQ = aD
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(h == 18) != 0 {
		goto dM
	}
	ah = cP
dN:
	lc = m.G1
	if lc == 0 {
		goto dO
	}
	fF = cQ
dP:
	bv = ah
	cR = fF
	goto bo
dM:
	m.StepsLeft = b - 1
	la = Fn4342(m, 16830335, 20)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		i = f
		j = cP
		k = ag
		l = c
		n = cQ
		o = e
		p = d
		q = g
		r = u
		t = x
		s = 18
		goto a
	}
	ah = la
	goto dN
dO:
	*(*int32)(unsafe.Add(a, _consts[39])) = ah
	fE = base.B2i32(ah == 0)
	if ah == 0 {
		cP = ah
		cQ = fE
		goto dL
	}
	fF = fE
	goto dP
bp:
	cS = 0
	le = m.G1
	if le == 2 {
		goto dQ
	}
	N = f
	cU = bv
	cV = ag
dR:
	lm = m.G1
	if lm == 2 {
		goto dS
	}
	bw = cS
dT:
	lt = m.G1
	if lt != 0 {
		goto dU
	}
	cW = base.B2i32(N == 0)
dV:
	lu = m.G1
	if lu == 0 {
		goto dW
	}
	fH = cW
	fI = cS
dX:
	lv = m.G1
	if lv == 0 {
		goto dY
	}
dZ:
	lw = m.G1
	fJ = 0
	if base.B2i32(lw == fJ)|base.B2i32(bw == fJ) != 0 {
		goto d0
	}
n:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(bw == 1) != 0 {
		goto d1
	}
d2:
	lA = m.G1
	if lA == 0 {
		goto x
	}
e:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(bw == 2) != 0 {
		goto d3
	}
d4:
	lD = m.G1
	if lD == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lN = m.G1
	if lN == 1 {
		i = f
		j = bv
		k = ag
		l = c
		n = cR
		o = e
		p = d
		q = g
		r = u
		t = x
		s = 19
		goto a
	}
	goto bq
dQ:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 12
	li = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(cT)))
	lk = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	N = lj
	cU = lk
	cV = ll
	goto dR
o:
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = cY
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 4
	lJ = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = N
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = cV
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 12
	goto x
dS:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	bw = ls
	goto dT
dU:
	cW = cS
	goto dV
dW:
	if cW != 0 {
		goto e
	}
	if N&3 != 0 {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(N)))
	fG = cX & 31
	if fG == 27 {
		goto e
	}
	if cX&2048 != 0 {
		goto e
	}
	fH = cX
	fI = base.B2i32(fG != 5)
	goto dX
dY:
	if fI != 0 {
		goto n
	}
	if fH&49152 == 0 {
		goto n
	}
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn4019(m, N)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		cY = 0
		goto o
	}
	goto n
d1:
	m.StepsLeft = b - 1
	Fn4817(m, N, cU, cV)
	a = m.M
	b = m.StepsLeft
	fK = 1
	lz = m.G1
	if lz == fK {
		cY = fK
		goto o
	}
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn1119(m, N)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		cY = 2
		goto o
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
bs:
	m.StepsLeft = b - 1
	Fn1119(m, d)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		i = f
		j = ai
		k = aj
		l = ak
		n = al
		o = am
		p = d
		q = g
		r = an
		t = ap
		s = 20
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	lT = *(*int32)(unsafe.Add(a, _consts[40]))
	bD = lT
	goto bx
by:
	m.StepsLeft = b - 1
	Fn1016(m, bD, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		i = bD
		j = c0
		k = c1
		l = c2
		n = c3
		o = c4
		p = d
		q = g
		r = c5
		t = dS
		s = 21
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	bN = 0
	lY = m.G1
	if lY == 2 {
		goto d6
	}
	fL = bN
d7:
	l7 = m.G1
	if l7 == 2 {
		goto d8
	}
	fM = bN
d9:
	me = m.G1
	if me == 0 {
		goto ea
	}
	fS = bN
	bO = fL
	bP = bN
eb:
	mg = m.G1
	if mg == 0 {
		goto ec
	}
ed:
	mm = m.G1
	fV = 0
	if base.B2i32(mm == fV)|base.B2i32(fM == fV) != 0 {
		goto ee
	}
p:
	mz = m.G1
	if mz == 1 {
		i = c6
		j = bE
		k = bF
		l = bH
		n = bI
		o = bJ
		p = bK
		q = bL
		r = bM
		t = b5
		s = 22
		goto a
	}
	goto bD
d6:
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	fL = l6
	goto d7
ef:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = 0
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	fX = 4
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + fX
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = bO
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + fX
	goto p
d8:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	fM = md
	goto d9
ea:
	fN = *(*int32)(unsafe.Add(a, _consts[6]))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+28)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+72)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ&8192 != 0 {
		goto eg
	}
	mf = *(*int32)(unsafe.Add(a, uint32(fP+8)))
	fR = mf
eh:
	fS = fR
	bO = fO
	bP = fN
	goto eb
eg:
	fR = int32(uint32(fQ)>>15) & 127
	goto eh
ec:
	if fS == 0 {
		goto ei
	}
	fT = bO + 52
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	mk = mj & 191
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(mk)
	fU = bP + 16
	ml = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = ml | 2
ej:
	goto ed
ei:
	mh = *(*int32)(unsafe.Add(a, uint32(bP+16)))
	mi = *(*int32)(unsafe.Add(a, uint32(bP+20)))
	if mh&(mi^-1) != 0 {
		goto ej
	}
	goto p
ee:
	fW = 1
	m.StepsLeft = b - 1
	mn = Fn4380(m, bO, fW)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == fW {
		goto ef
	}
	goto p
bE:
	mB = *(*int32)(unsafe.Add(a, _consts[40]))
	bQ = mB
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn1016(m, bQ, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		i = bQ
		j = bE
		k = bF
		l = bH
		n = bI
		o = bJ
		p = bK
		q = bL
		r = bM
		t = b5
		s = 23
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	c7 = bR
	goto bK
bL:
	fY = 0
	mH = m.G1
	if mH == 2 {
		goto ek
	}
	bS = ao
	c8 = fY
el:
	mO = m.G1
	if mO == 2 {
		goto em
	}
	c9 = fY
en:
	mV = m.G1
	f0 = 0
	if base.B2i32(mV == f0)|base.B2i32(c9 == f0) != 0 {
		goto eo
	}
	da = bS
ep:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(c9 == 1) != 0 {
		goto eq
	}
er:
	m0 = m.G1
	if m0 == 0 {
		goto es
	}
et:
	na = m.G1
	if na == 1 {
		i = c7
		j = aE
		k = aF
		l = aH
		n = ao
		o = aI
		p = aJ
		q = aK
		r = aL
		t = aR
		s = 24
		goto a
	}
	goto bM
ek:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 8
	mL = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(fZ)))
	mN = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	bS = mM
	c8 = mN
	goto el
y:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = f3
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f2
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = c8
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 8
	goto et
em:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	c9 = mU
	goto en
eo:
	m.StepsLeft = b - 1
	mW = Fn1108(m, bS, c8)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		f2 = bS
		f3 = 0
		goto y
	}
	da = mW
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn1138(m, da)
	a = m.M
	b = m.StepsLeft
	f1 = 1
	mZ = m.G1
	if mZ == f1 {
		f2 = da
		f3 = f1
		goto y
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bT
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1035(m, 16894177, aM)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		i = db
		j = dc
		k = bT
		l = de
		n = df
		o = dg
		p = dh
		q = aM
		r = di
		t = dT
		s = 25
		goto a
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	ds = 0
	nh = m.G1
	if nh == 2 {
		goto eu
	}
	W = bU
	f5 = ds
	f6 = ds
ev:
	np = m.G1
	if np == 2 {
		goto ew
	}
	bV = ds
ex:
	nw = m.G1
	if nw == 0 {
		goto ey
	}
	bW = f5
	aN = f6
ez:
	nz = m.G1
	f7 = 0
	if base.B2i32(nz == f7)|base.B2i32(bV == f7) != 0 {
		goto eA
	}
	aO = bW
eB:
	nC = m.G1
	if nC != 0 {
		goto eC
	}
	bX = base.B2i32(aN != 64)
eD:
	nD = m.G1
	if nD == 0 {
		goto eE
	}
	bY = W
eF:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(bV == 1) != 0 {
		goto eG
	}
eH:
	du = bY
z:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(bV == 2) != 0 {
		goto eI
	}
eJ:
	nL = m.G1
	if nL == 0 {
		goto eK
	}
eL:
	nV = m.G1
	if nV == 1 {
		i = dj
		j = dk
		k = dl
		l = dn
		n = do
		o = bU
		p = dp
		q = dq
		r = dr
		t = dU
		s = 26
		goto a
	}
	goto bW
eu:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 12
	nl = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(dt)))
	nn = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	no = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	W = nm
	f5 = no
	f6 = nn
	goto ev
q:
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = dy
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 4
	nR = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dv
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = dw
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 12
	goto eL
ew:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 4
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	bV = nv
	goto ex
ey:
	nx = *(*int32)(unsafe.Add(a, _consts[24]))
	ny = *(*int32)(unsafe.Add(a, uint32(W+24)))
	bW = ny
	aN = nx
	goto ez
eA:
	m.StepsLeft = b - 1
	nA = Fn1115(m, 16836040, aN, bW)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		dv = W
		dw = bW
		dx = aN
		dy = 0
		goto q
	}
	aO = nA
	goto eB
eC:
	bX = aN
	goto eD
eE:
	if bX != 0 {
		du = W
		goto z
	}
	nE = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if nE&131072 == 0 {
		du = W
		goto z
	}
	nF = *(*int32)(unsafe.Add(a, _consts[41]))
	bY = nF
	goto eF
eG:
	m.StepsLeft = b - 1
	nH = Fn4816(m, aO, bY, 27)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	nI = m.G1
	if nI == f8 {
		dv = bY
		dw = aO
		dx = bX
		dy = f8
		goto q
	}
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn1138(m, aO)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		dv = du
		dw = aO
		dx = bX
		dy = 2
		goto q
	}
	goto eJ
eK:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	dJ = 0
	nY = m.G1
	if nY == 2 {
		goto eM
	}
	X = bZ
	f9 = dJ
	ga = dJ
eN:
	n6 = m.G1
	if n6 == 2 {
		goto eO
	}
	b0 = dJ
eP:
	od = m.G1
	if od == 0 {
		goto eQ
	}
	b1 = f9
	aP = ga
eR:
	og = m.G1
	gb = 0
	if base.B2i32(og == gb)|base.B2i32(b0 == gb) != 0 {
		goto eS
	}
	aQ = b1
eT:
	oj = m.G1
	if oj != 0 {
		goto eU
	}
	b2 = base.B2i32(aP != 64)
eV:
	ok = m.G1
	if ok == 0 {
		goto eW
	}
	b3 = X
eX:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(b0 == 1) != 0 {
		goto eY
	}
eZ:
	dL = b3
A:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(b0 == 2) != 0 {
		goto e0
	}
e1:
	os = m.G1
	if os == 0 {
		goto e2
	}
e3:
	oC = m.G1
	if oC == 1 {
		i = dA
		j = dB
		k = dC
		l = bZ
		n = dE
		o = dF
		p = dG
		q = dH
		r = dI
		t = dV
		s = 27
		goto a
	}
	goto b0
eM:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 12
	n2 = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(dK)))
	n4 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	X = n3
	f9 = n5
	ga = n4
	goto eN
r:
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = dP
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 4
	oy = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dM
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = dN
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 12
	goto e3
eO:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 4
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	b0 = oc
	goto eP
eQ:
	oe = *(*int32)(unsafe.Add(a, _consts[24]))
	of = *(*int32)(unsafe.Add(a, uint32(X+24)))
	b1 = of
	aP = oe
	goto eR
eS:
	m.StepsLeft = b - 1
	oh = Fn1115(m, 16836040, aP, b1)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		dM = X
		dN = b1
		dO = aP
		dP = 0
		goto r
	}
	aQ = oh
	goto eT
eU:
	b2 = aP
	goto eV
eW:
	if b2 != 0 {
		dL = X
		goto A
	}
	ol = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if ol&131072 == 0 {
		dL = X
		goto A
	}
	om = *(*int32)(unsafe.Add(a, _consts[41]))
	b3 = om
	goto eX
eY:
	m.StepsLeft = b - 1
	oo = Fn4816(m, aQ, b3, 27)
	a = m.M
	b = m.StepsLeft
	gc = 1
	op = m.G1
	if op == gc {
		dM = b3
		dN = aQ
		dO = b2
		dP = gc
		goto r
	}
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn1138(m, aQ)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		dM = dL
		dN = aQ
		dO = b2
		dP = 2
		goto r
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	oF = *(*int32)(unsafe.Add(a, _consts[40]))
	dR = oF
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1016(m, dR, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		i = dR
		j = ge
		k = gf
		l = gh
		n = gi
		o = gj
		p = gk
		q = gl
		r = gm
		t = gp
		s = 28
		goto a
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e7, e8, e9, fa, fb, D, fc, fd, fe, ff, fg, fh, fi, ac, K int32
	var aC, cS, cT, bK, bL, fj, fk, fl, fm, fn, fo, fp, ak, fq, fr, cU int32
	var aD, L, fs, cV, ft, al, aE, ad, fu, cW, fv, cX, fw, cY, fx, cZ int32
	var aF, aG, am, an, fy, c0, fz, fA, fB, fC, aH, aI, fD, fE, fF, fG int32
	var fH, fI, x, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, N, c1, e, c2 int32
	var c3, d, f, E, i, fS, fT, fU, fV, fW, fX, fY, k, fZ, f0, c4 int32
	var f1, c5, f2, f3, bM, ao, h, ap, f4, c6, f5, c7, f6, f7, f8, f9 int32
	var ga, O, gb, gc, gd, ge, gf, gg, F, bN, c8, P, aJ, bO, gh, gi int32
	var gj, gk, gl, gm, gn, aq, gp, gq, aK, aL, Q, gr, c9, da, gs, db int32
	var bP, gt, gu, gv, gw, gx, bQ, gy, gz, dc, dd, gA, gB, gC, gD, gE int32
	var gF, gG, bR, gH, de, gI, gJ, aM, bS, gK, df, gL, gM, l, gN, gO int32
	var gP, dg, gQ, gR, dh, di, dj, gS, dk, gT, dl, dm, gU, gV, gW, gX int32
	var gY, gZ, bT, g0, g1, g2, bU, g3, dn, do, ar, g4, aN, g5, dp, dq int32
	var g6, bV, g7, g8, g9, ha, hb, bW, hc, hd, he, aO, dr, ds, hf, hg int32
	var hh, hi, hj, hk, hl, bX, hm, hn, ho, aP, bY, hp, dt, hq, hr, y int32
	var hs, ht, hu, du, hv, hw, dv, hx, dw, dx, dy, hy, hz, hA, hB, hC int32
	var hD, bZ, hE, hF, hG, dz, dA, hH, dB, dC, aQ, hI, aR, hJ, dD, dE int32
	var hK, b0, hL, hM, hN, hO, hP, b1, hQ, hR, hS, aS, dF, dG, hT, hU int32
	var hV, hW, hX, hY, hZ, b2, h0, h1, h2, aT, b3, h3, dH, h4, h5, z int32
	var h6, h7, h8, dI, h9, ia, dJ, ib, dK, dL, dM, ic, id, ie, ig, ih int32
	var ii, b4, ij, ik, il, dN, im, dO, dP, aU, in, io, b5, ip, iq, ir int32
	var is, it, iu, aV, iv, iw, ix, iy, aW, b6, b7, b8, iz, iA, iB, iC int32
	var iD, iE, iF, iG, dQ, dR, iH, iI, dS, iJ, iK, iL, iM, iN, iO, iP int32
	var aX, iQ, iR, iS, dT, iT, dU, iU, aY, aZ, a0, a1, a2, iV, iW, iX int32
	var iY, iZ, i0, R, i1, i2, i3, dV, i4, as, i5, dW, dX, b9, a3, i6 int32
	var i7, dY, i8, c, i9, a4, a5, dZ, a6, a7, ja, jb, jc, g, jd, je int32
	var d0, n, ae, jf, a8, jg, jh, at, au, ji, a9, jj, jk, jl, jm, jn int32
	var af, jo, jp, jq, jr, js, jt, B, ba, ca, d1, bb, cb, ju, jv, jw int32
	var jx, jy, jz, jA, cc, jB, bc, jC, d2, bd, jD, d3, jE, d4, cd, ce int32
	var cf, cg, jF, d5, jG, jH, S, jI, d6, av, be, jJ, jK, jL, aw, ch int32
	var jM, jN, d7, jO, bf, jP, ci, cj, jQ, d8, d9, ea, bg, eb, jR, ck int32
	var jS, cl, ec, ed, ee, ef, eg, jT, jU, jV, jW, jX, jY, ag, jZ, j0 int32
	var j1, bh, j2, bi, j3, eh, ei, ej, ek, G, j4, cm, j5, cn, el, T int32
	var H, ax, j6, j7, j8, j9, ka, kb, kc, kd, bj, ke, kf, kg, kh, ki int32
	var kj, kk, kl, em, km, kn, en, ko, kp, kq, kr, ks, kt, eo, ku, kv int32
	var kw, kx, ky, ep, kz, bk, kA, co, kB, kC, kD, kE, kF, kG, kH, I int32
	var kI, kJ, kK, kL, kM, kN, kO, cp, kP, cq, kQ, cr, eq, er, es, kR int32
	var kS, et, kT, kU, kV, eu, kW, kX, ev, kY, kZ, k0, k1, k2, ew, k3 int32
	var k4, k5, k6, k7, ex, k8, cs, k9, ey, la, ct, C, lb, ez, lc, ld int32
	var le, lf, lg, lh, li, bl, lj, lk, ll, lm, ln, lo, lp, bm, lq, eA int32
	var lr, eB, ls, lt, bn, lu, eC, eD, lv, lw, cu, lx, eE, ly, lz, lA int32
	var cv, lB, lC, lD, cw, cx, lE, lF, lG, lH, lI, eF, lJ, lK, lL, lM int32
	var lN, lO, lP, eG, eH, eI, cy, ay, ah, lQ, az, lR, lS, lT, lU, lV int32
	var lW, cz, lX, lY, lZ, cA, cB, cC, l3, l4, l5, l6, l7, l8, l9, eJ int32
	var ma, mb, bo, mc, eK, eL, md, me, eM, mf, mg, mh, mi, mj, mk, ml int32
	var cD, mm, mn, mo, eN, mp, cE, mq, cF, cG, mr, eO, eP, bp, bq, ms int32
	var mt, mu, eQ, cH, br, cI, cJ, cK, cL, cM, cN, mv, cO, bs, bt, bu int32
	var bv, bw, bx, by, mw, mx, bz, my, mz, mA, ai, U, V, W, X, Y int32
	var Z, aa, mB, mC, bA, mD, mE, mF, eR, eS, eT, eU, eV, eW, eX, eY int32
	var mG, mH, cP, mI, mJ, mK, o, p, q, r, s, t, u, v, w, mL int32
	var mM, mN, mO, mP, mQ, A, mR, mS, mT, eZ, mU, cQ, mV, cR, e0, e1 int32
	var e2, e3, mW, mX, mY, bB, bC, bD, bE, bF, bG, mZ, m0, m1, m2, m3 int32
	var m4, J, m5, m6, m7 int32
	var m8, bH, m9, e4, aA, na, bI, nb, aB, nc, ab, e5, aj, e6, bJ int64
	j = 0
	e7 = m.G1
	if e7 == 2 {
		goto C
	}
	ac = l0
	K = l1
	aC = l2
	cS = j
	cT = j
	bK = j
	bL = j
	bH = 0
D:
	fj = m.G1
	if fj == 2 {
		goto E
	}
	ak = j
F:
	fq = m.G1
	if fq == 0 {
		goto G
	}
	aD = cS
	L = cT
H:
	fs = m.G1
	if fs == 0 {
		goto I
	}
	al = aD
	aE = bK
	ad = bL
J:
	fu = m.G1
	if fu|aE == 0 {
		goto K
	}
	fv = m.G1
	cX = 0
	if base.B2i32(fv == cX)|base.B2i32(ak == cX) != 0 {
		goto L
	}
	e4 = bH
M:
	cY = al
	aA = e4
N:
	fx = m.G1
	if fx == 0 {
		goto O
	}
	aF = ac
	aG = K
	am = cY
	an = aE
P:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(ak == 1) != 0 {
		goto Q
	}
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	aH = aF
	aI = aG
T:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(ak == 2) != 0 {
		goto U
	}
	cQ = aI
V:
	mV = m.G1
	if mV == 0 {
		goto W
	}
	cR = aH
	e0 = cQ
	e1 = am
	e2 = an
	e3 = ad
	e6 = aA
X:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(ak == 3) != 0 {
		goto Y
	}
Z:
	mY = m.G1
	if mY == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 36
	fb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	fd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m8 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(D)+32))
	fi = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ac = fc
	K = fi
	aC = fd
	cS = fe
	cT = ff
	bK = fg
	bL = fh
	bH = m8
	goto D
c:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = bG
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bE
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = bF
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 36
	m.StepsLeft = b
	return 0
E:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ak = fp
	goto F
G:
	fr = m.G0
	cU = fr - 16
	m.G0 = cU
	aD = base.B2i32(uint32(ac-5) <= 4294967292)
	L = cU
	goto H
I:
	if aD != 0 {
		cR = ac
		e0 = K
		e1 = aD
		e2 = bK
		e3 = bL
		e6 = bH
		goto X
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ft = *(*int32)(unsafe.Add(a, uint32(K)))
	al = cV
	aE = base.B2i32(cV&1 == 0)
	ad = ft
	goto J
K:
	cW = al >> 1
	cY = cW
	aA = base.I64_extend_i32_s(cW)
	goto N
L:
	m.StepsLeft = b - 1
	m9 = Fn2681(m, al)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		bB = ac
		bC = K
		bD = al
		bE = aE
		bF = ad
		bJ = bH
		bG = 0
		goto c
	}
	e4 = m9
	goto M
O:
	cZ = 8
	aF = ac - 2
	aG = K + cZ
	am = L + 12
	an = L + cZ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2242(m, aC, aF, aG, am, an)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	fz = m.G1
	if fz == c0 {
		bB = aF
		bC = aG
		bD = am
		bE = an
		bF = ad
		bJ = aA
		bG = c0
		goto c
	}
	goto R
S:
	fB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aH = fC
	aI = fB
	goto T
U:
	fE = m.G1
	if fE == 2 {
		goto ab
	}
	N = aC
	c1 = j
	e = ad
	c2 = j
	c3 = j
	d = aI
	f = aH
	E = j
	i = j
	bI = aA
ac:
	fS = m.G1
	if fS == 2 {
		goto ad
	}
	k = j
ae:
	fZ = m.G1
	if fZ == 0 {
		goto af
	}
	ao = c1
	h = c2
	ap = c3
ag:
	f4 = m.G1
	if ap != 0 {
		goto ah
	}
	c6 = 1
ai:
	if c6 != 0 {
		goto aj
	}
	b9 = ao
	a3 = ap
ak:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(k == 1) != 0 {
		goto al
	}
	c = N
am:
	i9 = m.G1
	if i9 == 0 {
		goto an
	}
	a6 = b9
	a7 = a3
ao:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(k == 2) != 0 {
		goto ap
	}
	g = E
aq:
	jd = m.G1
	if jd == 0 {
		goto ar
	}
	n = a6
	ae = a7
as:
	jf = m.G1
	if jf == 0 {
		goto at
	}
	at = ae
	au = i
au:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(k == 3) != 0 {
		goto av
	}
	bi = n
aw:
	j3 = m.G1
	if j3 == 0 {
		goto ax
	}
	ei = bi
ay:
	ej = ei
	ek = at
	G = au
az:
	j4 = m.G1
	if j4 == 0 {
		goto aA
	}
	T = ej
	H = ek
	ax = f
aB:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(k == 4) != 0 {
		goto aC
	}
	bk = e
aD:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(k == 5) != 0 {
		goto aE
	}
	cs = bk
aF:
	k9 = m.G1
	if k9 == 0 {
		goto aG
	}
	ct = cs
	C = d
aH:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(k == 6) != 0 {
		goto aI
	}
aJ:
	lP = m.G1
	if lP == 0 {
		goto aK
	}
	cy = c
	ay = ct
	ah = ax
aL:
	lQ = m.G1
	if lQ == 0 {
		goto aM
	}
	az = cy
aN:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(k == 7) != 0 {
		goto aO
	}
	cE = T
aP:
	mq = m.G1
	if mq == 0 {
		cH = az
		br = cE
		cI = ay
		cJ = H
		cK = C
		cL = ah
		cM = g
		cN = G
		goto k
	}
	cF = az
	cG = cE
aQ:
	mr = m.G1
	if mr == 0 {
		goto aR
	}
	bp = cF
	bq = ay
aS:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(k == 8) != 0 {
		goto aT
	}
	eQ = cG
aU:
	cH = bp
	br = eQ
	cI = bq
	cJ = H
	cK = C
	cL = ah
	cM = g
	cN = G
k:
	mv = m.G1
	if mv == 0 {
		goto aV
	}
	cO = cH
	bs = br
	bt = cI
	bu = cJ
	bv = cK
	bw = cL
	bx = cM
	by = cN
l:
	mw = m.G1
	if mw == 0 {
		goto aW
	}
	bz = cO
aX:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(k == 9) != 0 {
		goto aY
	}
aZ:
	mA = m.G1
	if mA == 0 {
		goto a0
	}
	ai = bz
	U = bs
	V = bt
	W = bu
	X = bv
	Y = bw
	Z = bx
	aa = by
b:
	mB = m.G1
	if mB == 0 {
		goto a1
	}
	bA = ai
a2:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(k == 10) != 0 {
		goto a3
	}
a4:
	mF = m.G1
	if mF == 0 {
		goto a5
	}
	eR = bA
	eS = U
	eT = V
	eU = W
	eV = X
	eW = Y
	eX = Z
	eY = aa
a6:
	mG = m.G1
	if mG == 0 {
		goto a7
	}
	cP = eR
a8:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(k == 11) != 0 {
		goto a9
	}
ba:
	mK = m.G1
	if mK == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mU = m.G1
	if mU == 1 {
		bB = aH
		bC = aI
		bD = am
		bE = an
		bF = ad
		bJ = aA
		bG = 2
		goto c
	}
	cQ = eZ
	goto V
ab:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 44
	fI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(x)))
	na = *(*int64)(unsafe.Add(a, uint32(x)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(x)+28))
	fN = *(*int32)(unsafe.Add(a, uint32(x)+32))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+36))
	fP = *(*int32)(unsafe.Add(a, uint32(x)+40))
	fQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(x)+24))
	N = fJ
	c1 = fR
	e = fQ
	c2 = fM
	c3 = fN
	d = fL
	f = fK
	E = fO
	i = fP
	bI = na
	goto ac
a:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = w
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = v
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 44
	eZ = 0
	goto m
ad:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	k = fY
	goto ae
af:
	f0 = m.G0
	c4 = f0 - 48
	m.G0 = c4
	f1 = *(*int32)(unsafe.Add(a, _consts[6]))
	c5 = *(*int32)(unsafe.Add(a, uint32(f1+28)))
	f2 = *(*int32)(unsafe.Add(a, uint32(c5+140)))
	if f2 != 0 {
		goto bc
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c5+136)))
	bM = f3
bd:
	ao = bM
	h = c4
	ap = base.B2i32(bM == 2)
	goto ag
bc:
	bM = 2
	goto bd
ah:
	c6 = f4
	goto ai
aj:
	f5 = m.G1
	c7 = 0
	if base.B2i32(f5 == c7)|base.B2i32(k == c7) != 0 {
		goto be
	}
	as = ao
bf:
	i5 = m.G1
	if i5 == 0 {
		goto bg
	}
	dX = ap
bh:
	b9 = as
	a3 = dX
	goto ak
be:
	f6 = m.G1
	if f6 == 2 {
		goto bi
	}
	F = d
	bN = e
	c8 = j
	P = f
	aJ = N
	bO = ao
	aB = bI
bj:
	gh = m.G1
	if gh == 2 {
		goto bk
	}
	aq = j
bl:
	gp = m.G1
	if gp == 0 {
		goto bm
	}
	aL = bN
	Q = c8
bn:
	gr = m.G1
	if gr|aL == 0 {
		goto bo
	}
	gs = m.G1
	db = 0
	if base.B2i32(gs == db)|base.B2i32(aq == db) != 0 {
		goto bp
	}
	dn = aJ
bq:
	do = aL
	ar = dn
br:
	g4 = m.G1
	if g4 == 0 {
		goto bs
	}
	aN = do
bt:
	g5 = m.G1
	if g5|aN == 0 {
		goto bu
	}
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aq == 1) != 0 {
		goto bv
	}
	dB = P
bw:
	dC = aN
	aQ = dB
bx:
	hI = m.G1
	if hI == 0 {
		goto by
	}
	aR = dC
bz:
	hJ = m.G1
	if hJ|aR == 0 {
		goto bA
	}
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(aq == 2) != 0 {
		goto bB
	}
	dO = F
bC:
	dP = aR
	aU = dO
bD:
	in = m.G1
	if in == 0 {
		goto bE
	}
	b5 = dP
bF:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aq == 3) != 0 {
		goto bG
	}
	dU = aU
bH:
	iU = m.G1
	if iU == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i4 = m.G1
	if i4 == 1 {
		o = N
		p = ao
		q = e
		r = ap
		s = d
		t = f
		u = E
		v = i
		w = 0
		goto a
	}
	as = dV
	goto bf
bi:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 32
	ga = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(O)))
	nb = *(*int64)(unsafe.Add(a, uint32(O)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(O)+28))
	gf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(O)+24))
	F = gg
	bN = gf
	c8 = ge
	P = gd
	aJ = gc
	bO = gb
	aB = nb
	goto bj
d:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = a2
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bO
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aZ
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = Q
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 32
	dV = 0
	goto n
bk:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aq = gn
	goto bl
bm:
	gq = m.G0
	aK = gq - 32
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = bN
	aL = base.B2i32(2147483647 < uint64(aB+1073741824))
	Q = aK
	goto bn
bo:
	c9 = 1
	da = base.I32_wrap_i64(aB) << (uint(c9) % 32)
	do = da
	ar = da | c9
	goto br
bp:
	bP = 0
	gt = m.G1
	if gt == 2 {
		goto bJ
	}
	ab = aB
	dc = bP
	dd = bP
bK:
	gA = m.G1
	if gA == 2 {
		goto bL
	}
	bR = bP
bM:
	gH = m.G1
	if gH == 0 {
		goto bN
	}
	aM = dc
	bS = dd
bO:
	gK = m.G1
	df = 0
	if base.B2i32(gK == df)|base.B2i32(bR == df) != 0 {
		goto bP
	}
	l = aM
bQ:
	gN = m.G1
	if gN == 0 {
		goto bR
	}
bS:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(bR == 1) != 0 {
		goto bT
	}
bU:
	gR = m.G1
	if gR == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g3 = m.G1
	if g3 == 1 {
		aY = F
		aZ = aL
		a0 = P
		a1 = aJ
		a2 = 0
		goto d
	}
	dn = bU
	goto bq
bJ:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gx)))
	nc = *(*int64)(unsafe.Add(a, uint32(bQ)))
	gy = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	ab = nc
	dc = gz
	dd = gy
	goto bK
o:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = dm
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = ab
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = bS
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	bU = 0
	goto g
bL:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bR = gG
	goto bM
bN:
	if !(uint64(ab+1073741824) <= 2147483647) {
		gI = *(*int32)(unsafe.Add(a, _consts[5]))
		gJ = *(*int32)(unsafe.Add(a, _consts[6]))
		aM = gJ
		bS = gI
		goto bO
	}
	de = 1
	bU = base.I32_wrap_i64(ab)<<(uint(de)%32) | de
	goto g
bP:
	m.StepsLeft = b - 1
	gL = Fn1440(m, aM, bS, 10, 20)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		dl = aM
		dm = 0
		goto o
	}
	l = gL
	goto bQ
bR:
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = gO&-253953 | 90112
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4765(m, l)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gQ = m.G1
	if gQ == dg {
		dl = l
		dm = dg
		goto o
	}
	goto bU
bV:
	e5 = ab >> 63
	aj = e5 ^ ab - e5
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	if dh&16384 != 0 {
		goto bW
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int64)(unsafe.Add(a, uint32(gS))) = aj
	if 4294967296 <= uint64(aj) {
		goto bX
	}
	dk = base.B2i32(base.I32_wrap_i64(aj) != 0)
bY:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = dk
bZ:
	if ab < 0 {
		goto b0
	}
b1:
	bU = l
	goto g
bW:
	*(*int64)(unsafe.Add(a, uint32(l+8))) = aj
	if base.I32_wrap_i64(aj) != 0 {
		goto b2
	}
	di = 0
b3:
	if 4294967296 <= uint64(aj) {
		goto b4
	}
	dj = di
b5:
	*(*int32)(unsafe.Add(a, uint32(l))) = dh&-229377 | dj
	goto bZ
b2:
	di = 32768
	goto b3
b4:
	dj = 65536
	goto b5
bX:
	dk = 2
	goto bY
b0:
	gT = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = gT & -8193
	goto b1
bs:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ar
	aN = base.B2i32(1073741823 < uint32(P))
	goto bt
bu:
	dp = 1
	dq = P << (uint(dp) % 32)
	dC = dq
	aQ = dq | dp
	goto bx
bv:
	bV = 0
	g7 = m.G1
	if g7 == 2 {
		goto b6
	}
	aO = P
	dr = bV
	ds = bV
b7:
	hf = m.G1
	if hf == 2 {
		goto b8
	}
	bX = bV
b9:
	hm = m.G1
	if hm == 0 {
		goto ca
	}
	aP = dr
	bY = ds
cb:
	hp = m.G1
	dt = 0
	if base.B2i32(hp == dt)|base.B2i32(bX == dt) != 0 {
		goto cc
	}
	y = aP
cd:
	hs = m.G1
	if hs == 0 {
		goto ce
	}
cf:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bX == 1) != 0 {
		goto cg
	}
ch:
	hw = m.G1
	if hw == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dA = 1
	hH = m.G1
	if hH == dA {
		aY = F
		aZ = aN
		a0 = P
		a1 = ar
		a2 = dA
		goto d
	}
	dB = dz
	goto bw
b6:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 12
	hb = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bW)))
	hd = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	he = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	aO = hc
	dr = he
	ds = hd
	goto b7
q:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dy
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aO
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bY
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	dz = 0
	goto p
b8:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	bX = hl
	goto b9
ca:
	hn = *(*int32)(unsafe.Add(a, _consts[5]))
	ho = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = ho
	bY = hn
	goto cb
cc:
	m.StepsLeft = b - 1
	hq = Fn1440(m, aP, bY, 10, 20)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		dx = aP
		dy = 0
		goto q
	}
	y = hq
	goto cd
ce:
	ht = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ht&-253953 | 57344
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4765(m, y)
	a = m.M
	b = m.StepsLeft
	du = 1
	hv = m.G1
	if hv == du {
		dx = y
		dy = du
		goto q
	}
	goto ch
ci:
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if dv&16384 != 0 {
		goto cj
	}
	hx = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = aO
	dw = 1
ck:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = dw
	dz = y
	goto p
cj:
	*(*int32)(unsafe.Add(a, uint32(y))) = dv&-229377 | 32768
	dw = aO
	goto ck
by:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aQ
	aR = base.B2i32(1073741823 < uint32(F))
	goto bz
bA:
	dD = 1
	dE = F << (uint(dD) % 32)
	dP = dE
	aU = dE | dD
	goto bD
bB:
	b0 = 0
	hL = m.G1
	if hL == 2 {
		goto cl
	}
	aS = F
	dF = b0
	dG = b0
cm:
	hT = m.G1
	if hT == 2 {
		goto cn
	}
	b2 = b0
co:
	h0 = m.G1
	if h0 == 0 {
		goto cp
	}
	aT = dF
	b3 = dG
cq:
	h3 = m.G1
	dH = 0
	if base.B2i32(h3 == dH)|base.B2i32(b2 == dH) != 0 {
		goto cr
	}
	z = aT
cs:
	h6 = m.G1
	if h6 == 0 {
		goto ct
	}
cu:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(b2 == 1) != 0 {
		goto cv
	}
cw:
	ia = m.G1
	if ia == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	im = m.G1
	if im == 1 {
		aY = F
		aZ = aR
		a0 = aQ
		a1 = ar
		a2 = 2
		goto d
	}
	dO = dN
	goto bC
cl:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	hR = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aS = hQ
	dF = hS
	dG = hR
	goto cm
s:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = dM
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aS
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b3
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 12
	dN = 0
	goto r
cn:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	b2 = hZ
	goto co
cp:
	h1 = *(*int32)(unsafe.Add(a, _consts[5]))
	h2 = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = h2
	b3 = h1
	goto cq
cr:
	m.StepsLeft = b - 1
	h4 = Fn1440(m, aT, b3, 10, 20)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		dL = aT
		dM = 0
		goto s
	}
	z = h4
	goto cs
ct:
	h7 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h7&-253953 | 57344
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn4765(m, z)
	a = m.M
	b = m.StepsLeft
	dI = 1
	h9 = m.G1
	if h9 == dI {
		dL = z
		dM = dI
		goto s
	}
	goto cw
cx:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if dJ&16384 != 0 {
		goto cy
	}
	ib = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = aS
	dK = 1
cz:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = dK
	dN = z
	goto r
cy:
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ&-229377 | 32768
	dK = aS
	goto cz
bE:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aU
	io = *(*int32)(unsafe.Add(a, _consts[42]))
	b5 = io
	goto bF
bG:
	iq = m.G1
	if iq == 2 {
		goto cA
	}
	aW = bO
	b6 = b5
	b7 = 5
	b8 = Q
cB:
	iz = m.G1
	iA = m.G1
	if iA == 2 {
		goto cC
	}
	dQ = 0
cD:
	if base.B2i32(iz == 0)|base.B2i32(dQ == 0) != 0 {
		goto cE
	}
	dS = aW
cF:
	iJ = m.G1
	if iJ == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iT = m.G1
	if iT == 1 {
		aY = aU
		aZ = b5
		a0 = aQ
		a1 = ar
		a2 = 3
		goto d
	}
	dU = dT
	goto bH
cA:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 16
	iu = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(aV)))
	iw = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = iv
	b6 = iw
	b7 = ix
	b8 = iy
	goto cB
cH:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = dR
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = b8
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 16
	dT = 0
	goto t
cC:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	dQ = iG
	goto cD
cE:
	dR = 0
	m.StepsLeft = b - 1
	iH = Fn4928(m, aW, b6, b7, b8, 10, dR)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		goto cH
	}
	dS = iH
	goto cF
cG:
	dT = dS
	goto t
bI:
	m.G0 = Q + 32
	dV = dU
	goto n
bg:
	dW = base.B2i32(as != 10)
	if as != 10 {
		cH = N
		br = as
		cI = e
		cJ = dW
		cK = d
		cL = f
		cM = E
		cN = i
		goto k
	}
	dX = dW
	goto bh
al:
	m.StepsLeft = b - 1
	i7 = Fn1043(m, N, 17112008)
	a = m.M
	b = m.StepsLeft
	dY = 1
	i8 = m.G1
	if i8 == dY {
		o = N
		p = b9
		q = e
		r = a3
		s = d
		t = f
		u = E
		v = i
		w = dY
		goto a
	}
	c = i7
	goto am
an:
	a4 = d + f
	if uint32(a4) < uint32(d) {
		cO = c
		bs = a4
		bt = e
		bu = a3
		bv = d
		bw = f
		bx = E
		by = i
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dZ = base.B2i32(uint32(a5) < uint32(a4))
	if uint32(a5) < uint32(a4) {
		cO = c
		bs = dZ
		bt = e
		bu = a5
		bv = d
		bw = f
		bx = E
		by = i
		goto l
	}
	a6 = dZ
	a7 = a5
	goto ao
ap:
	m.StepsLeft = b - 1
	jb = Fn1907(m, e)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		o = c
		p = a6
		q = e
		r = a7
		s = d
		t = f
		u = E
		v = i
		w = 2
		goto a
	}
	g = jb
	goto aq
ar:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if je&128 != 0 {
		ai = c
		U = a6
		V = e
		W = a7
		X = d
		Y = f
		Z = g
		aa = i
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = d0
	ae = base.B2i32(d0 == 2)
	goto as
at:
	if ae != 0 {
		ej = n
		ek = ae
		G = i
		goto az
	}
	if n == 0 {
		ai = c
		U = n
		V = e
		W = ae
		X = d
		Y = f
		Z = g
		aa = i
		goto b
	}
	if n&3 != 0 {
		ai = c
		U = n
		V = e
		W = ae
		X = d
		Y = f
		Z = g
		aa = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8&31 == 27 {
		ai = c
		U = n
		V = e
		W = a8
		X = d
		Y = f
		Z = g
		aa = i
		goto b
	}
	if a8&2048 != 0 {
		ai = c
		U = n
		V = e
		W = a8
		X = d
		Y = f
		Z = g
		aa = i
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	jh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = jg
	au = jh
	goto au
av:
	a9 = 0
	jj = m.G1
	if jj == 2 {
		goto cI
	}
	B = n
	ba = at
	ca = au
	d1 = a9
	bb = a9
	cb = a9
cJ:
	ju = m.G1
	if ju == 2 {
		goto cK
	}
	cc = a9
cL:
	jB = m.G1
	if jB != 0 {
		goto cM
	}
	bc = base.B2i32(B == 0)
cN:
	jC = m.G1
	if jC == 0 {
		goto cO
	}
	cf = bc
	cg = bb
cP:
	jF = m.G1
	d5 = 0
	if base.B2i32(jF == d5)|base.B2i32(cc == d5) != 0 {
		goto cQ
	}
	S = B
cR:
	jI = m.G1
	if jI == 0 {
		goto cS
	}
	av = cf
	be = cg
cT:
	jJ = m.G1
	if jJ == 0 {
		goto cU
	}
	aw = be
	ch = cb
cV:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(cc == 1) != 0 {
		goto cW
	}
	bf = av
cX:
	jP = m.G1
	if jP == 0 {
		goto cY
	}
	ci = bf
	cj = aw
u:
	jQ = m.G1
	if jQ != 0 {
		goto cZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d8 == 0 {
		goto c0
	}
	d9 = d8
	ea = S + 4
c1:
	bg = d9
	eb = ea
c2:
	jR = m.G1
	if jR == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j2 = m.G1
	if j2 == 1 {
		o = c
		p = n
		q = e
		r = at
		s = d
		t = f
		u = g
		v = au
		w = 3
		goto a
	}
	bi = bh
	goto aw
cI:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 24
	jn = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(af)))
	jp = *(*int32)(unsafe.Add(a, uint32(af)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(af)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(af)+16))
	js = *(*int32)(unsafe.Add(a, uint32(af)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	B = jo
	ba = jt
	ca = jp
	d1 = jq
	bb = jr
	cb = js
	goto cJ
v:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = eg
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ec
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ed
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = ee
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ef
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 24
	bh = 0
	goto e
cK:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	cc = jA
	goto cL
cM:
	bc = d1
	goto cN
cO:
	if bc != 0 {
		cd = bc
		ce = bb
		goto h
	}
	d2 = B & 3
	if d2 != 0 {
		cd = d2
		ce = bb
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	jD = base.B2i32(bd&31 != 5)
	if bd&31 != 5 {
		cd = jD
		ce = bd
		goto h
	}
	d3 = B + 12
	if bd&8192 != 0 {
		goto c4
	}
	d4 = d3
c5:
	bg = d4
	eb = B + 8
	goto c2
h:
	cf = cd
	cg = ce
	goto cP
c4:
	jE = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = jE
	goto c5
cQ:
	m.StepsLeft = b - 1
	jG = Fn1043(m, B, 17112008)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		ec = B
		ed = cf
		ee = cg
		ef = cb
		eg = 0
		goto v
	}
	S = jG
	goto cR
cS:
	d6 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	av = d6
	be = base.B2i32(d6 == 2)
	goto cT
cU:
	if be != 0 {
		ci = av
		cj = be
		goto u
	}
	jK = *(*int32)(unsafe.Add(a, uint32(S+4)))
	jL = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = jL
	ch = jK
	goto cV
cW:
	m.StepsLeft = b - 1
	jN = Fn2181(m, av, aw, ch)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	jO = m.G1
	if jO == d7 {
		ec = S
		ed = av
		ee = aw
		ef = ch
		eg = d7
		goto v
	}
	bf = jN
	goto cX
cY:
	if bf != 0 {
		ci = bf
		cj = aw
		goto u
	}
	bh = 0
	goto e
cZ:
	d9 = ci
	ea = cj
	goto c1
c0:
	bh = 0
	goto e
c3:
	ck = 0
	if bg == ck {
		cl = ck
		goto w
	}
	if uint32(ba) < uint32(bg) {
		cl = ck
		goto w
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eb)))
	cl = base.B2i32(uint32(ba+ca) <= uint32(bg+jS))
w:
	bh = cl
	goto e
ax:
	eh = base.B2i32(bi == 0)
	if bi == 0 {
		eR = c
		eS = eh
		eT = e
		eU = at
		eV = d
		eW = f
		eX = g
		eY = au
		goto a6
	}
	ei = eh
	goto ay
aA:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm != 0 {
		goto c6
	}
	cn = 0
c7:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bI
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cn - d
	el = cm + d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = el
	T = cm
	H = cn
	ax = el
	goto aB
c6:
	j5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cn = j5
	goto c7
aC:
	j7 = m.G1
	if j7 == 2 {
		goto c8
	}
	bj = e
c9:
	ke = m.G1
	kf = m.G1
	if kf == 2 {
		goto da
	}
	em = 0
db:
	if base.B2i32(ke == 0)|base.B2i32(em == 0) != 0 {
		goto dc
	}
	en = bj
dd:
	ko = m.G1
	if ko == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kz = m.G1
	if kz == 1 {
		o = c
		p = T
		q = e
		r = H
		s = d
		t = ax
		u = g
		v = G
		w = 4
		goto a
	}
	bk = ep
	goto aD
c8:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	bj = kd
	goto c9
df:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = 0
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	eo = 4
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + eo
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = bj
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + eo
	ep = 0
	goto x
da:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	em = kl
	goto db
dc:
	m.StepsLeft = b - 1
	km = Fn2845(m, bj, 11, 16873065, 3329)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		goto df
	}
	en = km
	goto dd
de:
	ep = en
	goto x
aE:
	co = 0
	kB = m.G1
	if kB == 2 {
		goto dg
	}
	I = bk
dh:
	kI = m.G1
	if kI == 2 {
		goto di
	}
	cp = co
dj:
	kP = m.G1
	if kP != 0 {
		goto dk
	}
	cq = base.B2i32(I == 0)
dl:
	kQ = m.G1
	if kQ == 0 {
		goto dm
	}
	er = cq
	es = co
dn:
	kR = m.G1
	if kR == 0 {
		goto do
	}
dp:
	kS = m.G1
	et = 0
	if base.B2i32(kS == et)|base.B2i32(cp == et) != 0 {
		goto dq
	}
i:
	kU = m.G1
	if kU == 0 {
		goto dr
	}
f:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(cp == 1) != 0 {
		goto ds
	}
dt:
	kX = m.G1
	if kX == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k8 = m.G1
	if k8 == 1 {
		o = c
		p = T
		q = bk
		r = H
		s = d
		t = ax
		u = g
		v = G
		w = 5
		goto a
	}
	cs = ex
	goto aF
dg:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	I = kH
	goto dh
z:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = ev
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	ew = 4
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + ew
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = I
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + ew
	ex = 0
	goto y
di:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	cp = kO
	goto dj
dk:
	cq = co
	goto dl
dm:
	if cq != 0 {
		goto f
	}
	if I&3 != 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(I)))
	eq = cr & 31
	if eq == 27 {
		goto f
	}
	if cr&2048 != 0 {
		goto f
	}
	er = cr
	es = base.B2i32(eq != 5)
	goto dn
do:
	if es != 0 {
		goto i
	}
	if er&49152 == 0 {
		goto i
	}
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn4019(m, I)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		ev = 0
		goto z
	}
	goto i
dr:
	ex = I
	goto y
ds:
	m.StepsLeft = b - 1
	Fn1119(m, I)
	a = m.M
	b = m.StepsLeft
	eu = 1
	kW = m.G1
	if kW == eu {
		ev = eu
		goto z
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ey = cs + 8
	la = *(*int32)(unsafe.Add(a, uint32(ey)))
	ct = ey
	C = la
	goto aH
aI:
	ez = 0
	lc = m.G1
	if lc == 2 {
		goto dv
	}
	bl = C
dw:
	lj = m.G1
	if lj == 2 {
		goto dx
	}
	bm = ez
dy:
	lq = m.G1
	if lq != 0 {
		goto dz
	}
	eA = base.B2i32(bl == 0)
dA:
	lr = m.G1
	if lr == 0 {
		goto dB
	}
	bn = bl
dC:
	lu = m.G1
	eC = 0
	if base.B2i32(lu == eC)|base.B2i32(bm == eC) != 0 {
		goto dD
	}
dE:
	lw = m.G1
	if lw == 0 {
		goto dF
	}
	cu = bn
dG:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(bm == 1) != 0 {
		goto dH
	}
dI:
	lz = m.G1
	if lz == 0 {
		goto dJ
	}
	cv = cu
dK:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(bm == 2) != 0 {
		goto dL
	}
dM:
	lD = m.G1
	if lD == 0 {
		goto dN
	}
A:
	lO = m.G1
	if lO == 1 {
		o = c
		p = T
		q = ct
		r = H
		s = C
		t = ax
		u = g
		v = G
		w = 6
		goto a
	}
	goto aJ
dv:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	bl = li
	goto dw
j:
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = cx
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	eF = 4
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + eF
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = cw
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + eF
	goto A
dx:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	bm = lp
	goto dy
dz:
	eA = ez
	goto dA
dB:
	if eA != 0 {
		lt = *(*int32)(unsafe.Add(a, _consts[40]))
		bn = lt
		goto dC
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	ls = base.B2i32(eB < 0)
	if eB < 0 {
		cu = ls
		goto dG
	}
	goto A
dD:
	eD = 0
	m.StepsLeft = b - 1
	Fn1016(m, bn, 16822976, eD)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		cw = bn
		cx = eD
		goto j
	}
	goto dE
dF:
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	m.StepsLeft = b - 1
	Fn4414(m)
	a = m.M
	b = m.StepsLeft
	eE = 1
	ly = m.G1
	if ly == eE {
		cw = cu
		cx = eE
		goto j
	}
	goto dI
dJ:
	lA = *(*int32)(unsafe.Add(a, _consts[40]))
	cv = lA
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn1016(m, cv, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		cw = cv
		cx = 2
		goto j
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 1422
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = c
	eG = 8
	eH = c + eG
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = h + eG
	cy = eI
	ay = base.B2i32(eI&32 == 0)
	ah = eH
	goto aL
aM:
	if ay != 0 {
		cF = cy
		cG = T
		goto aQ
	}
	az = h + 8
	goto aN
aO:
	lS = m.G1
	if lS == 2 {
		goto dO
	}
	cA = C
	cB = 1422
	cC = az
dP:
	l3 = m.G1
	if l3 == 2 {
		goto dQ
	}
	eJ = 0
dR:
	ma = m.G1
	if ma == 0 {
		goto dS
	}
	bo = cA
dT:
	mc = m.G1
	eK = 0
	if base.B2i32(mc == eK)|base.B2i32(eJ == eK) != 0 {
		goto dU
	}
	eM = bo
dV:
	mf = m.G1
	if mf == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mp = m.G1
	if mp == 1 {
		o = az
		p = T
		q = ay
		r = H
		s = C
		t = ah
		u = g
		v = G
		w = 7
		goto a
	}
	cE = eN
	goto aP
dO:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 12
	lW = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(cz)))
	lY = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cA = lX
	cB = lY
	cC = lZ
	goto dP
dX:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = eL
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bo
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = cC
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 12
	eN = 0
	goto B
dQ:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	eJ = l9
	goto dR
dS:
	mb = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	bo = mb
	goto dT
dU:
	eL = 0
	m.StepsLeft = b - 1
	md = Fn4423(m, cB, cC, bo, eL)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto dX
	}
	eM = md
	goto dV
dW:
	eN = eM
	goto B
aR:
	eO = 32
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF | eO
	eP = h + eO
	bp = eP
	bq = eP
	goto aS
aT:
	m.StepsLeft = b - 1
	mt = Fn1161(m, 1420, bp, 1421, bq)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		o = bp
		p = cG
		q = bq
		r = H
		s = C
		t = ah
		u = g
		v = G
		w = 8
		goto a
	}
	eQ = mt
	goto aU
aV:
	m.G0 = h + 48
	eZ = br
	goto m
aW:
	mx = *(*int32)(unsafe.Add(a, _consts[10]))
	bz = mx
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1016(m, bz, 16914371, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		o = bz
		p = bs
		q = bt
		r = bu
		s = bv
		t = bw
		u = bx
		v = by
		w = 9
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	mC = *(*int32)(unsafe.Add(a, _consts[43]))
	bA = mC
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1016(m, bA, 16914870, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		o = bA
		p = U
		q = V
		r = W
		s = X
		t = Y
		u = Z
		v = aa
		w = 10
		goto a
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	mH = *(*int32)(unsafe.Add(a, _consts[44]))
	cP = mH
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn1016(m, cP, 16915070, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		o = cP
		p = eS
		q = eT
		r = eU
		s = eV
		t = eW
		u = eX
		v = eY
		w = 11
		goto a
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = L + 16
	m.StepsLeft = b
	return cQ
Y:
	m.StepsLeft = b - 1
	Fn4903(m, cR, 2, 4)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		bB = cR
		bC = e0
		bD = e1
		bE = e2
		bF = e3
		bJ = e6
		bG = 3
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, c, j int32
	var g, K, L, N, O, ap, aq, ar, as, at, au, av, p, aw, ax, P int32
	var Q, R, h, k, e, l, ay, az, aA, q, r, s, aB, S, T, aC int32
	var aD, n, aE, U, V, o, W, t, aF, B, u, aG, aH, X, aI, Y int32
	var aJ, v, w, C, x, aK, aL, y, z, aM, Z, aN, aO, A, aP, aa int32
	var ab, ac, D, aQ, E, F, G, H, I, J, aR, aS, aT, aU, aV, aW int32
	var f, aX, aY, aZ int32
	i = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	c = l0
	j = l1
	g = l2
	K = i
	L = i
	N = i
	O = i
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	p = i
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	h = K
	k = L
	e = N
	l = O
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	q = g
	r = k
	s = l
k:
	aB = m.G1
	S = 0
	if base.B2i32(aB == S)|base.B2i32(p == S) != 0 {
		goto l
	}
	n = q
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	o = n
	W = r
	t = s
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	u = W
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
	Y = c
s:
	aJ = m.G1
	if aJ == 0 {
		D = h
		goto b
	}
	v = Y
	w = o
	C = u
	x = t
c:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	y = w
	z = h
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
	A = y
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	ac = z
y:
	D = ac
b:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 28
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ai
	j = ao
	g = aj
	K = ak
	L = al
	N = am
	O = an
	goto e
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = J
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 28
	m.StepsLeft = b
	return 0
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	p = av
	goto g
h:
	ax = m.G0
	P = ax - 32
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = 8
	h = R
	k = int32(uint32(Q)>>(uint(R)%32))&127 - 88
	e = P
	l = Q
	goto i
j:
	switch k {
	case 0:
		o = g
		W = k
		t = l
		goto o
	case 1:
	default:
		v = c
		w = g
		C = k
		x = l
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aA = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aA
	q = az
	r = e + 16
	s = l >> 15
	goto k
l:
	T = 1
	m.StepsLeft = b - 1
	aC = Fn2247(m, j, s, q, 19, T, r)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == T {
		E = c
		F = q
		G = h
		H = r
		I = s
		J = 0
		goto a
	}
	n = aC
	goto m
n:
	U = c + 12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = V
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	*(*int32)(unsafe.Add(a, uint32(V+4))) = n
	D = h
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if B == 0 {
		v = c
		w = o
		C = B
		x = t
		goto c
	}
	u = B
	goto q
r:
	m.StepsLeft = b - 1
	aH = Fn2254(m, j, c, u, 0)
	a = m.M
	b = m.StepsLeft
	X = 1
	aI = m.G1
	if aI == X {
		E = c
		F = o
		G = h
		H = u
		I = t
		J = X
		goto a
	}
	Y = aH
	goto s
t:
	aL = *(*int32)(unsafe.Add(a, uint32(w+20)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	y = aL
	z = x >> 15
	goto u
v:
	Z = 1
	m.StepsLeft = b - 1
	aN = Fn2247(m, j, z, y, 20, Z, e)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == Z {
		E = v
		F = y
		G = z
		H = C
		I = x
		J = 2
		goto a
	}
	A = aN
	goto w
x:
	aa = v + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = A
	ac = 0
	goto y
z:
	m.G0 = e + 32
	m.StepsLeft = b
	return D
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, ci, cj, ck, cl, cm, x, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, f, O, d, D, aM, A, be, aa, bf, bg, bh int32
	var bi, bj, bk, cB, cC, cD, cE, cF, cG, cH, i, cI, cJ, bl, cK, cL int32
	var aN, aO, bm, bn, bo, G, H, aP, g, ab, ac, aQ, cM, aR, bp, aS int32
	var ad, ae, cN, bq, br, cO, cP, E, cQ, bs, bt, aT, bu, bv, bw, bx int32
	var by, af, ag, cR, C, bz, bA, bB, bC, cS, bD, bE, bF, cT, cU, bG int32
	var cV, bH, cW, I, ah, e, j, h, ai, cX, bI, cY, bJ, cZ, P, c0 int32
	var aU, bK, c1, c2, aj, ak, b, al, c3, bL, c4, c5, Q, c6, bM, c7 int32
	var c8, bN, am, an, aV, y, c9, bO, da, db, R, dc, bP, dd, bQ, ao int32
	var ap, aq, aW, de, bR, df, dg, S, dh, bS, di, bT, ar, as, at, aX int32
	var dj, bU, dk, dl, J, dm, aY, dn, do, au, av, aZ, dp, bV, dq, dr int32
	var K, ds, a0, dt, du, aw, ax, a1, dv, a2, bW, dw, dx, T, dy, bX int32
	var dz, bY, ay, az, aA, a3, dA, bZ, dB, dC, L, dD, a4, dE, dF, aB int32
	var aC, a5, dG, b0, b1, b2, dH, dI, U, dJ, b3, dK, b4, b5, aD, aE int32
	var F, aF, a6, dL, b6, dM, dN, V, dO, b7, dP, b8, aG, W, aH, a7 int32
	var dQ, b9, dR, dS, X, dT, ca, dU, cb, aI, aJ, a8, dV, cc, dW, dX int32
	var N, dY, a9, dZ, d0, aK, aL, ba, d1, cd, d2, d3, Y, d4, bb, d5 int32
	var d6, bc, bd, ce, d7, cf, d8, d9, Z, ea, cg, ch, k, l, n, o int32
	var p, q, r, s, t, u, v, w, eb, ec, ed, ee, ef, eg, z, eh int32
	var ei, ej int32
	B = 0
	ci = m.G1
	if ci == 2 {
		goto b
	}
	f = l0
	O = l1
	d = l2
	D = l3
	aM = l4
	A = l5
	be = B
	aa = B
	bf = B
	bg = B
	bh = B
	bi = B
	bj = B
	bk = B
c:
	cB = m.G1
	if cB == 2 {
		goto d
	}
	i = B
e:
	cI = m.G1
	if cI == 0 {
		goto f
	}
	G = be
	H = bf
	aP = bg
	g = bh
	ab = bi
	ac = bj
	aQ = bk
g:
	cM = m.G1
	if cM == 0 {
		goto h
	}
	ad = H
	ae = aP
i:
	cN = m.G1
	bq = 0
	if base.B2i32(cN == bq)|base.B2i32(i == bq) != 0 {
		goto j
	}
	E = ae
k:
	cQ = m.G1
	if cQ == 0 {
		goto l
	}
	bu = G
	bv = ad
	bw = ab
m:
	bx = bu
	by = bv
	af = E
	ag = bw
n:
	cR = m.G1
	if cR == 0 {
		goto o
	}
	I = bx
	ah = by
	e = af
	j = ag
	h = ac
	ai = aQ
p:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	P = aa
r:
	c0 = m.G1
	if c0 == 0 {
		goto s
	}
	aj = O
	ak = P
	b = ah
	al = ai
t:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	Q = ak
v:
	c6 = m.G1
	if c6 == 0 {
		goto w
	}
	am = aj
	an = I
	aV = Q
	y = al
x:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
	R = an
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	ao = am
	ap = D
	aq = R
	aW = aV
B:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
	S = aq
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	ar = ao
	as = ap
	at = S
	aX = aW
F:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 5) != 0 {
		goto G
	}
	J = at
H:
	dm = m.G1
	if dm == 0 {
		goto I
	}
	au = ar
	av = as
	aZ = aX
J:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 6) != 0 {
		goto K
	}
	K = J
L:
	ds = m.G1
	if ds == 0 {
		goto M
	}
	aw = au
	ax = av
	a1 = aZ
N:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 7) != 0 {
		goto O
	}
	T = K
P:
	dy = m.G1
	if dy == 0 {
		goto Q
	}
	ay = aw
	az = ax
	aA = T
	a3 = a1
R:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 8) != 0 {
		goto S
	}
	L = aA
T:
	dD = m.G1
	if dD == 0 {
		goto U
	}
	aB = ay
	aC = az
	a5 = a3
V:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 9) != 0 {
		goto W
	}
	U = L
X:
	dJ = m.G1
	if dJ == 0 {
		goto Y
	}
	aD = aB
	aE = aC
	F = A
	aF = U
	a6 = a5
Z:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 10) != 0 {
		goto aa
	}
	V = aF
ab:
	dO = m.G1
	if dO == 0 {
		goto ac
	}
	aG = aD
	W = aE
	aH = V
	a7 = a6
ad:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 11) != 0 {
		goto ae
	}
	X = aH
af:
	dT = m.G1
	if dT == 0 {
		goto ag
	}
	aI = aG
	aJ = X
	a8 = a7
ah:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(i == 12) != 0 {
		goto ai
	}
	N = aJ
aj:
	dY = m.G1
	if dY == 0 {
		goto ak
	}
	aK = aI
	aL = W
	ba = a8
al:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 13) != 0 {
		goto am
	}
	Y = N
an:
	d4 = m.G1
	if d4 == 0 {
		goto ao
	}
	bc = aK
	bd = d
	ce = ba
ap:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 14) != 0 {
		goto aq
	}
	Z = f
ar:
	ea = m.G1
	if ea == 0 {
		goto as
	}
at:
	m.StepsLeft = c
	return
b:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 56
	cm = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	co = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(x)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(x)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(x)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = cn
	O = cA
	d = co
	D = cp
	aM = cq
	A = cr
	be = cs
	aa = ct
	bf = cu
	bg = cv
	bh = cw
	bi = cx
	bj = cy
	bk = cz
	goto c
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = w
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = v
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 56
	m.StepsLeft = c
	return
d:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	i = cH
	goto e
f:
	cJ = m.G0
	bl = cJ - 128
	m.G0 = bl
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cK&4 != 0 {
		goto au
	}
	aN = 0
av:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	bm = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	bn = bm + 36
	bo = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	G = aO
	H = bo
	aP = base.B2i32(uint32(bo) < uint32(bn))
	g = bl
	ab = bm
	ac = aN
	aQ = bn
	goto g
au:
	cL = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aN = cL
	goto av
h:
	if aP == 0 {
		goto aw
	}
	if uint32(H) <= 35 {
		goto ax
	}
	aS = H
ay:
	ad = aS
	ae = aS + 12
	goto i
aw:
	bx = G
	by = H
	af = G
	ag = ab
	goto n
ax:
	aR = H
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bp = aR << 1
	if uint32(aR) < 18 {
		aR = bp
		goto az
	}
	aS = bp
	goto ay
j:
	br = 1
	m.StepsLeft = c - 1
	cO = Fn1544(m, ae, br)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == br {
		k = O
		l = d
		n = D
		o = A
		p = G
		q = aa
		r = ad
		s = ae
		t = ab
		u = ac
		v = aQ
		w = 0
		goto a
	}
	E = cO
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(ac+32))) = E
	bs = E + 8
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad
	bt = E + 4
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(bt))) = aT
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	bu = bs
	bv = bt
	bw = aT
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(af+4))) = ag + 36
	C = af + ag
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(C+16))) = bz
	bA = 12
	bB = C + bA
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	cS = *(*int32)(unsafe.Add(a, uint32(f+bA)))
	bD = cS + 56
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE + bC
	bF = C + 44
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	cU = cT & 240
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(cU)
	bG = C + 40
	*(*int32)(unsafe.Add(a, uint32(bG))) = bz
	*(*int64)(unsafe.Add(a, uint32(C+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(C+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(C+24))) = bE
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = d + 20
	cW = *(*int32)(unsafe.Add(a, uint32(bH)))
	I = bG
	ah = cW
	e = bH
	j = C
	h = bB
	ai = cV >> 15
	goto p
q:
	bI = 0
	m.StepsLeft = c - 1
	cY = Fn2244(m, f, ai, ah, 40, bI, bI)
	a = m.M
	c = m.StepsLeft
	bJ = 1
	cZ = m.G1
	if cZ == bJ {
		k = O
		l = d
		n = D
		o = A
		p = I
		q = aa
		r = ah
		s = e
		t = j
		u = h
		v = ai
		w = bJ
		goto a
	}
	P = cY
	goto r
s:
	aU = O + 12
	bK = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(aU))) = P
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = P
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = h
	aj = g + 112
	ak = c1
	b = aU
	al = c2 >> 15
	goto t
u:
	bL = 1
	m.StepsLeft = c - 1
	c4 = Fn2247(m, f, al, ak, 72, bL, aj)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == bL {
		k = aj
		l = d
		n = D
		o = A
		p = I
		q = ak
		r = b
		s = e
		t = j
		u = h
		v = al
		w = 2
		goto a
	}
	Q = c4
	goto v
w:
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = bM
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = Q
	c7 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c7 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = 3
	am = g + 96
	an = c8
	aV = bN
	y = bN >> 15
	goto x
y:
	bO = 1
	m.StepsLeft = c - 1
	da = Fn2247(m, f, y, an, 20, bO, am)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == bO {
		k = am
		l = d
		n = D
		o = A
		p = an
		q = aV
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 3
		goto a
	}
	R = da
	goto z
A:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = bP
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(bP+4))) = R
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = D
	ao = g + 80
	ap = bQ >> 15
	aq = dd
	aW = bQ
	goto B
C:
	bR = 1
	m.StepsLeft = c - 1
	df = Fn2247(m, f, ap, aq, 19, bR, ao)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == bR {
		k = ao
		l = d
		n = ap
		o = A
		p = aq
		q = aW
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 4
		goto a
	}
	S = df
	goto D
E:
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = bS
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(bS+4))) = S
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 7
	ar = g - -64
	as = bT >> 15
	at = di
	aX = bT
	goto F
G:
	bU = 1
	m.StepsLeft = c - 1
	dk = Fn2247(m, f, as, at, 44, bU, ar)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == bU {
		k = ar
		l = d
		n = as
		o = A
		p = at
		q = aX
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 5
		goto a
	}
	J = dk
	goto H
I:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = J
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	au = do
	av = dn >> 15
	aZ = aY
	goto J
K:
	bV = 0
	m.StepsLeft = c - 1
	dq = Fn2244(m, f, av, au, 40, bV, bV)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		k = au
		l = d
		n = av
		o = A
		p = J
		q = aZ
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 6
		goto a
	}
	K = dq
	goto L
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = a0
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = K
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = du
	ax = dt >> 15
	a1 = a0
	goto N
O:
	a2 = 1
	bW = 0
	m.StepsLeft = c - 1
	dw = Fn2281(m, f, ax, aw, 3009, a2, bW, a2, bW)
	a = m.M
	c = m.StepsLeft
	dx = m.G1
	if dx == a2 {
		k = aw
		l = d
		n = ax
		o = A
		p = K
		q = a1
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 7
		goto a
	}
	T = dw
	goto P
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = bX
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	*(*int32)(unsafe.Add(a, uint32(bX+4))) = T
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aM
	ay = g + 48
	az = bY >> 15
	aA = dz
	a3 = bY
	goto R
S:
	bZ = 1
	m.StepsLeft = c - 1
	dB = Fn2247(m, f, az, aA, 19, bZ, ay)
	a = m.M
	c = m.StepsLeft
	dC = m.G1
	if dC == bZ {
		k = ay
		l = d
		n = az
		o = A
		p = aA
		q = a3
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 8
		goto a
	}
	L = dB
	goto T
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = a4
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = L
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = dF
	aC = dE >> 15
	a5 = a4
	goto V
W:
	b0 = 9
	b1 = 0
	b2 = 1
	m.StepsLeft = c - 1
	dH = Fn2281(m, f, aC, aB, 169, b0, b1, b2, b1)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == b2 {
		k = aB
		l = d
		n = aC
		o = A
		p = L
		q = a5
		r = b
		s = e
		t = j
		u = h
		v = y
		w = b0
		goto a
	}
	U = dH
	goto X
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = U
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = A << 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b5 + 5
	aD = g + 32
	aE = b4 >> 15
	F = b5
	aF = dK
	a6 = b4
	goto Z
aa:
	b6 = 1
	m.StepsLeft = c - 1
	dM = Fn2247(m, f, aE, aF, 45, b6, aD)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == b6 {
		k = aD
		l = d
		n = aE
		o = F
		p = aF
		q = a6
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 10
		goto a
	}
	V = dM
	goto ab
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = b7
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = V
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aG = g + 16
	W = b8 >> 15
	aH = dP
	a7 = b8
	goto ad
ae:
	b9 = 1
	m.StepsLeft = c - 1
	dR = Fn2247(m, f, W, aH, 19, b9, aG)
	a = m.M
	c = m.StepsLeft
	dS = m.G1
	if dS == b9 {
		k = aG
		l = d
		n = W
		o = F
		p = aH
		q = a7
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 11
		goto a
	}
	X = dR
	goto af
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = X
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 9
	aI = cb >> 15
	aJ = dU
	a8 = cb
	goto ah
ai:
	cc = 1
	m.StepsLeft = c - 1
	dW = Fn2247(m, f, aI, aJ, 45, cc, g)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == cc {
		k = aI
		l = d
		n = W
		o = F
		p = aJ
		q = a8
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 12
		goto a
	}
	N = dW
	goto aj
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = N
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = d0
	aL = dZ >> 15
	ba = a9
	goto al
am:
	cd = 0
	m.StepsLeft = c - 1
	d2 = Fn2244(m, f, aL, aK, 39, cd, cd)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		k = aK
		l = d
		n = aL
		o = F
		p = N
		q = ba
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 13
		goto a
	}
	Y = d2
	goto an
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = bb
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = Y
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = d6
	bd = d5 >> 15
	ce = bb
	goto ap
aq:
	cf = 0
	m.StepsLeft = c - 1
	d8 = Fn2244(m, f, bd, bc, 39, cf, cf)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		k = bc
		l = bd
		n = aL
		o = F
		p = Y
		q = ce
		r = b
		s = e
		t = j
		u = h
		v = y
		w = 14
		goto a
	}
	Z = d8
	goto ar
as:
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = cg
	ch = 4
	*(*int32)(unsafe.Add(a, uint32(cg+ch))) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(j+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(Z+ch))) = h
	m.G0 = g + 128
	goto at
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cI, cJ, cK, cL, cM, w, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, f, L, d, x, bs, ae, bt, bu, bv, bw, bx, by, cZ int32
	var c0, c1, c2, c3, c4, c5, h, c6, c7, bz, c8, c9, aV, aW, bA, bB int32
	var bC, F, G, aX, af, g, aY, ag, da, aZ, bD, a0, ah, ai, db, bE int32
	var bF, dc, dd, E, de, bG, bH, a1, bI, bJ, bK, bL, bM, aj, ak, df int32
	var C, bN, bO, bP, bQ, dg, bR, bS, bT, dh, di, bU, dj, bV, dk, H int32
	var al, e, v, am, i, dl, bW, dm, bX, dn, N, do, a2, bY, dp, dq int32
	var an, ao, c, ap, dr, bZ, ds, dt, O, du, b0, dv, dw, b1, aq, ar int32
	var a3, P, dx, b2, dy, dz, Q, dA, b3, b4, dB, dC, a4, R, S, dD int32
	var b5, dE, dF, dG, dH, dI, a5, dJ, dK, dL, as, T, b6, dM, dN, dO int32
	var dP, dQ, dR, dS, a6, dT, dU, b7, A, dV, b8, a7, dW, b9, dX, dY int32
	var at, dZ, d0, au, d1, ca, d2, cb, d3, cc, d4, cd, ce, d5, d6, d7 int32
	var d8, d9, ea, a8, eb, ec, ed, cf, ee, a9, ef, av, aw, eg, cg, eh int32
	var ei, U, ej, ch, ek, ci, ax, ay, ba, az, el, cj, em, en, V, eo int32
	var ck, ep, cl, aA, aB, bb, W, eq, cm, er, es, X, et, bc, eu, ev int32
	var aC, aD, bd, ew, cn, co, ex, ey, Y, ez, cp, eA, cq, cr, aE, Z int32
	var aF, be, aG, eB, cs, eC, eD, aa, eE, ct, eF, cu, aH, aI, bf, B int32
	var eG, cv, eH, eI, ab, eJ, cw, eK, cx, aJ, aK, aL, bg, eL, cy, eM int32
	var eN, I, eO, bh, eP, eQ, aM, aN, bi, eR, cz, eS, eT, J, eU, bj int32
	var eV, eW, aO, ac, bk, eX, cA, eY, eZ, D, e0, bl, cB, e1, cC, aP int32
	var aQ, aR, bm, e2, cD, e3, e4, K, e5, bn, e6, e7, aS, aT, bo, e8 int32
	var cE, e9, fa, ad, fb, bp, fc, fd, bq, br, cF, fe, cG, ff, fg, aU int32
	var fh, cH, j, k, l, n, o, p, q, r, s, t, u, fi, fj, fk int32
	var fl, fm, fn, y, fo, fp, fq int32
	z = 0
	cI = m.G1
	if cI == 2 {
		goto e
	}
	f = l0
	L = l1
	d = l2
	x = l3
	bs = z
	ae = z
	bt = z
	bu = z
	bv = z
	bw = z
	bx = z
	by = z
f:
	cZ = m.G1
	if cZ == 2 {
		goto g
	}
	h = z
h:
	c6 = m.G1
	if c6 == 0 {
		goto i
	}
	F = bs
	G = bt
	aX = bu
	af = bv
	g = bw
	aY = bx
	ag = by
j:
	da = m.G1
	if da == 0 {
		goto k
	}
	ah = G
	ai = aX
l:
	db = m.G1
	bE = 0
	if base.B2i32(db == bE)|base.B2i32(h == bE) != 0 {
		goto m
	}
	E = ai
n:
	de = m.G1
	if de == 0 {
		goto o
	}
	bI = F
	bJ = ah
	bK = af
p:
	bL = bI
	bM = bJ
	aj = E
	ak = bK
q:
	df = m.G1
	if df == 0 {
		goto r
	}
	H = bL
	al = bM
	e = aj
	v = ak
	am = aY
	i = ag
s:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	N = ae
u:
	do = m.G1
	if do == 0 {
		goto v
	}
	an = L
	ao = N
	c = al
	ap = am
w:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	O = ao
y:
	du = m.G1
	if du == 0 {
		goto z
	}
	aq = an
	ar = H
	a3 = O
	P = ap
A:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	Q = ar
C:
	dA = m.G1
	if dA == 0 {
		goto D
	}
	a4 = aq
	R = Q
	S = a3
E:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	a9 = a4
G:
	ef = m.G1
	if ef == 0 {
		goto H
	}
	av = a9
	aw = P
I:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
	U = R
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	ax = av
	ay = U
	ba = S
	az = aw
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 6) != 0 {
		goto N
	}
	V = ay
O:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	aA = ax
	aB = V
	bb = ba
	W = az
Q:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(h == 7) != 0 {
		goto R
	}
	X = aB
S:
	et = m.G1
	if et == 0 {
		goto T
	}
	aC = aA
	aD = X
	bd = bb
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(h == 8) != 0 {
		goto V
	}
	Y = aD
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	aE = aC
	Z = x
	aF = Y
	be = bd
	aG = W
Y:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 9) != 0 {
		goto Z
	}
	aa = aF
aa:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
	aH = aE
	aI = aa
	bf = be
	B = aG
ac:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 10) != 0 {
		goto ad
	}
	ab = aI
ae:
	eJ = m.G1
	if eJ == 0 {
		goto af
	}
	aJ = aH
	aK = Z
	aL = ab
	bg = bf
ag:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 11) != 0 {
		goto ah
	}
	I = aL
ai:
	eO = m.G1
	if eO == 0 {
		goto aj
	}
	aM = aJ
	aN = aK
	bi = bg
ak:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 12) != 0 {
		goto al
	}
	J = I
am:
	eU = m.G1
	if eU == 0 {
		goto an
	}
	aO = aM
	ac = aN
	bk = bi
ao:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 13) != 0 {
		goto ap
	}
	D = J
aq:
	e0 = m.G1
	if e0 == 0 {
		goto ar
	}
	aP = aO
	aQ = bk
	aR = v
	bm = i
as:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(h == 14) != 0 {
		goto at
	}
	K = aR
au:
	e5 = m.G1
	if e5 == 0 {
		goto av
	}
	aS = aP
	aT = ac
	bo = bm
aw:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 15) != 0 {
		goto ax
	}
	ad = K
ay:
	fb = m.G1
	if fb == 0 {
		goto az
	}
	bq = aS
	br = d
	cF = bo
aA:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(h == 16) != 0 {
		goto aB
	}
	aU = f
aC:
	fh = m.G1
	if fh == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b
	return
e:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 48
	cM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+40))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = cN
	L = cY
	d = cO
	x = cP
	bs = cQ
	ae = cR
	bt = cS
	bu = cT
	bv = cU
	bw = cV
	bx = cW
	by = cX
	goto f
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = u
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = t
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 48
	m.StepsLeft = b
	return
g:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	h = c5
	goto h
i:
	c7 = m.G0
	bz = c7 - 144
	m.G0 = bz
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if c8&4 != 0 {
		goto aF
	}
	aV = 0
aG:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+32)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	bB = bA + 36
	bC = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	F = aW
	G = bC
	aX = base.B2i32(uint32(bC) < uint32(bB))
	af = bA
	g = bz
	aY = bB
	ag = aV
	goto j
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aV = c9
	goto aG
k:
	if aX == 0 {
		goto aH
	}
	if uint32(G) <= 35 {
		goto aI
	}
	a0 = G
aJ:
	ah = a0
	ai = a0 + 12
	goto l
aH:
	bL = F
	bM = G
	aj = F
	ak = af
	goto q
aI:
	aZ = G
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = aZ << 1
	if uint32(aZ) < 18 {
		aZ = bD
		goto aK
	}
	a0 = bD
	goto aJ
m:
	bF = 1
	m.StepsLeft = b - 1
	dc = Fn1544(m, ai, bF)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == bF {
		j = L
		k = d
		l = x
		n = F
		o = ae
		p = ah
		q = ai
		r = af
		s = aY
		t = ag
		u = 0
		goto a
	}
	E = dc
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(ag+32))) = E
	bG = E + 8
	*(*int32)(unsafe.Add(a, uint32(bG))) = ah
	bH = E + 4
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = a1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	bI = bG
	bJ = bH
	bK = a1
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = ak + 36
	C = aj + ak
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(C+16))) = bN
	bO = 12
	bP = C + bO
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	dg = *(*int32)(unsafe.Add(a, uint32(f+bO)))
	bR = dg + 56
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS + bQ
	bT = C + 44
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	di = dh & 240
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(di)
	bU = C + 40
	*(*int32)(unsafe.Add(a, uint32(bU))) = bN
	*(*int64)(unsafe.Add(a, uint32(C+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(C+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(C+24))) = bS
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = d + 20
	dk = *(*int32)(unsafe.Add(a, uint32(bV)))
	H = bU
	al = dk
	e = bV
	v = C
	am = dj >> 15
	i = bP
	goto s
t:
	bW = 0
	m.StepsLeft = b - 1
	dm = Fn2244(m, f, am, al, 40, bW, bW)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dn = m.G1
	if dn == bX {
		j = L
		k = d
		l = x
		n = H
		o = ae
		p = al
		q = e
		r = v
		s = am
		t = i
		u = bX
		goto a
	}
	N = dm
	goto u
v:
	a2 = L + 12
	bY = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bY
	*(*int32)(unsafe.Add(a, uint32(a2))) = N
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = N
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = i
	an = g + 128
	ao = dp
	c = a2
	ap = dq >> 15
	goto w
x:
	bZ = 1
	m.StepsLeft = b - 1
	ds = Fn2247(m, f, ap, ao, 72, bZ, an)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bZ {
		j = an
		k = d
		l = x
		n = H
		o = ao
		p = c
		q = e
		r = v
		s = ap
		t = i
		u = 2
		goto a
	}
	O = ds
	goto y
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = b0
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(b0+4))) = O
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dv + 1
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = 3
	aq = g + 112
	ar = dw
	a3 = b1
	P = b1 >> 15
	goto A
B:
	b2 = 1
	m.StepsLeft = b - 1
	dy = Fn2247(m, f, P, ar, 20, b2, aq)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == b2 {
		j = aq
		k = d
		l = x
		n = ar
		o = a3
		p = c
		q = e
		r = v
		s = P
		t = i
		u = 3
		goto a
	}
	Q = dy
	goto C
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	b4 = b3 + 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = Q
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = b4
	R = dC
	S = dB
	goto E
F:
	b5 = 0
	dE = m.G1
	if dE == 2 {
		goto aL
	}
	as = 16834744
	T = 30
	b6 = b5
aM:
	dM = m.G1
	if dM == 2 {
		goto aN
	}
	a6 = b5
aO:
	dT = m.G1
	if dT == 0 {
		goto aP
	}
	A = b6
aQ:
	dV = m.G1
	if dV == 0 {
		goto aR
	}
	a7 = as
aS:
	dW = m.G1
	b9 = 0
	if base.B2i32(dW == b9)|base.B2i32(a6 == b9) != 0 {
		goto aT
	}
aU:
	dY = m.G1
	if dY == 0 {
		goto aV
	}
	at = a7
b:
	dZ = m.G1
	if dZ == 0 {
		goto aW
	}
	au = at
aX:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(a6 == 1) != 0 {
		goto aY
	}
	cc = au
aZ:
	d4 = m.G1
	if d4 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ee = m.G1
	if ee == 1 {
		j = a4
		k = d
		l = x
		n = R
		o = S
		p = c
		q = e
		r = v
		s = P
		t = i
		u = 4
		goto a
	}
	a9 = cf
	goto G
aL:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	dK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	as = dJ
	T = dK
	b6 = dL
	goto aM
d:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ce
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cd
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = A
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	cf = 0
	goto c
aN:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a6 = dS
	goto aO
aP:
	dU = m.G0
	b7 = dU - 32
	m.G0 = b7
	A = b7
	goto aQ
aR:
	if as != 0 {
		at = as
		goto b
	}
	b8 = 16938476
	if T == 0 {
		at = b8
		goto b
	}
	a7 = b8
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1038(m, 16864332, 582, 16804911, 16892082)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		cd = a7
		ce = 0
		goto d
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = T
	d0 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d0
	au = A + 12
	goto aX
aY:
	ca = 0
	m.StepsLeft = b - 1
	d2 = Fn3981(m, au, ca, ca)
	a = m.M
	b = m.StepsLeft
	cb = 1
	d3 = m.G1
	if d3 == cb {
		cd = au
		ce = cb
		goto d
	}
	cc = d2
	goto aZ
a0:
	m.G0 = A + 32
	cf = cc
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = a9
	av = g + 96
	aw = S >> 15
	goto I
J:
	cg = 1
	m.StepsLeft = b - 1
	eh = Fn2247(m, f, aw, R, 19, cg, av)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == cg {
		j = av
		k = d
		l = x
		n = R
		o = S
		p = c
		q = e
		r = v
		s = aw
		t = i
		u = 5
		goto a
	}
	U = eh
	goto K
L:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = ch
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	*(*int32)(unsafe.Add(a, uint32(ch+4))) = U
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 7
	ax = g + 80
	ay = ek
	ba = ci
	az = ci >> 15
	goto M
N:
	cj = 1
	m.StepsLeft = b - 1
	em = Fn2247(m, f, az, ay, 44, cj, ax)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == cj {
		j = ax
		k = d
		l = x
		n = ay
		o = ba
		p = c
		q = e
		r = v
		s = az
		t = i
		u = 6
		goto a
	}
	V = em
	goto O
P:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = ck
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = V
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 11
	aA = g - -64
	aB = ep
	bb = cl
	W = cl >> 15
	goto Q
R:
	cm = 1
	m.StepsLeft = b - 1
	er = Fn2247(m, f, W, aB, 44, cm, aA)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == cm {
		j = aA
		k = d
		l = x
		n = aB
		o = bb
		p = c
		q = e
		r = v
		s = W
		t = i
		u = 7
		goto a
	}
	X = er
	goto S
T:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = X
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = ev
	aD = eu >> 15
	bd = bc
	goto U
V:
	cn = 0
	co = 1
	m.StepsLeft = b - 1
	ex = Fn2281(m, f, aD, aC, 169, 7, cn, co, cn)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == co {
		j = aC
		k = d
		l = x
		n = aD
		o = bd
		p = c
		q = e
		r = v
		s = W
		t = i
		u = 8
		goto a
	}
	Y = ex
	goto W
X:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = cp
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	*(*int32)(unsafe.Add(a, uint32(cp+4))) = Y
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = x << 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cr + 5
	aE = g + 48
	Z = cr
	aF = eA
	be = cq
	aG = cq >> 15
	goto Y
Z:
	cs = 1
	m.StepsLeft = b - 1
	eC = Fn2247(m, f, aG, aF, 45, cs, aE)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == cs {
		j = aE
		k = d
		l = Z
		n = aF
		o = be
		p = c
		q = e
		r = v
		s = aG
		t = i
		u = 9
		goto a
	}
	aa = eC
	goto aa
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = ct
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = aa
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	aH = g + 32
	aI = eF
	bf = cu
	B = cu >> 15
	goto ac
ad:
	cv = 1
	m.StepsLeft = b - 1
	eH = Fn2247(m, f, B, aI, 19, cv, aH)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == cv {
		j = aH
		k = d
		l = Z
		n = aI
		o = bf
		p = c
		q = e
		r = v
		s = B
		t = i
		u = 10
		goto a
	}
	ab = eH
	goto ae
af:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = cw
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(cw+4))) = ab
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Z + 9
	aJ = g + 16
	aK = cx >> 15
	aL = eK
	bg = cx
	goto ag
ah:
	cy = 1
	m.StepsLeft = b - 1
	eM = Fn2247(m, f, aK, aL, 45, cy, aJ)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == cy {
		j = aJ
		k = d
		l = aK
		n = aL
		o = bg
		p = c
		q = e
		r = v
		s = B
		t = i
		u = 11
		goto a
	}
	I = eM
	goto ai
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = bh
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = I
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = eQ
	aN = eP >> 15
	bi = bh
	goto ak
al:
	cz = 0
	m.StepsLeft = b - 1
	eS = Fn2244(m, f, aN, aM, 39, cz, cz)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		j = aM
		k = d
		l = aN
		n = I
		o = bi
		p = c
		q = e
		r = v
		s = B
		t = i
		u = 12
		goto a
	}
	J = eS
	goto am
an:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = bj
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = J
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = eW
	ac = eV >> 15
	bk = bj
	goto ao
ap:
	cA = 0
	m.StepsLeft = b - 1
	eY = Fn2244(m, f, ac, aO, 39, cA, cA)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		j = aO
		k = d
		l = ac
		n = J
		o = bk
		p = c
		q = e
		r = v
		s = B
		t = i
		u = 13
		goto a
	}
	D = eY
	goto aq
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = bl
	cB = 4
	*(*int32)(unsafe.Add(a, uint32(bl+cB))) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(v+20))) = D
	*(*int32)(unsafe.Add(a, uint32(D+cB))) = i
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
	aP = cC >> 15
	aQ = bl
	aR = e1
	bm = cC
	goto as
at:
	cD = 1
	m.StepsLeft = b - 1
	e3 = Fn2247(m, f, aP, aR, 45, cD, g)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == cD {
		j = aP
		k = d
		l = ac
		n = D
		o = aQ
		p = c
		q = e
		r = aR
		s = B
		t = bm
		u = 14
		goto a
	}
	K = e3
	goto au
av:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = K
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = e7
	aT = e6 >> 15
	bo = bn
	goto aw
ax:
	cE = 0
	m.StepsLeft = b - 1
	e9 = Fn2244(m, f, aT, aS, 39, cE, cE)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		j = aS
		k = d
		l = aT
		n = D
		o = aQ
		p = c
		q = e
		r = K
		s = B
		t = bo
		u = 15
		goto a
	}
	ad = e9
	goto ay
az:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = bp
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	*(*int32)(unsafe.Add(a, uint32(bp+4))) = ad
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = fd
	br = fc >> 15
	cF = bp
	goto aA
aB:
	cG = 0
	m.StepsLeft = b - 1
	ff = Fn2244(m, f, br, bq, 39, cG, cG)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = bq
		k = br
		l = aT
		n = D
		o = aQ
		p = c
		q = e
		r = ad
		s = B
		t = cF
		u = 16
		goto a
	}
	aU = ff
	goto aC
aD:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = cH
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	*(*int32)(unsafe.Add(a, uint32(cH+4))) = aU
	m.G0 = g + 144
	goto aE
}
func Fn2620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, cf, aj, cg, c, ch, ak, ci, al, aO, cj, aP, aQ, aR, j, r float64
	var aS, l, aT, aU, aV, J, s, aW, n, aX, aY, aZ, y, a0, a1, ck float64
	var e, a2, cl, am, a3, a4, K, k, a5, z, a6, f, g, a7, A, d float64
	var a8, a9, ba, bb, bc, cm, bd, an, B, o, be, L, C, cn, ao, ap float64
	var bf, t float64
	var bg, co, cp, cq, cr, cs, N, ct, cu, cv, bh, O, p, cw, cx, cy int32
	var cz, cA, cB, cC, q, cD, cE, aq, h, cF, bi, cG, cH, P, cI, bj int32
	var ar, cJ, as, cK, cL, cM, cN, cO, at, cP, cQ, bk, bl, cR, cS, cT int32
	var cU, cV, cW, cX, au, cY, cZ, c0, Q, av, c1, bm, c2, c3, D, c4 int32
	var c5, bn, c6, c7, bo, bp, c8, c9, da, db, dc, dd, aw, de, df, dg int32
	var bq, br, dh, R, di, bs, dj, dk, dl, dm, dn, bt, do, dp, S, bu int32
	var dq, dr, ds, dt, du, dv, dw, bv, dx, dy, T, U, dz, bw, dA, dB int32
	var bx, dC, dD, dE, dF, dG, dH, dI, by, dJ, dK, dL, bz, dM, ax, dN int32
	var bA, dO, dP, E, bB, dQ, ay, dR, dS, dT, dU, dV, az, dW, dX, bC int32
	var bD, dY, dZ, d0, d1, d2, d3, d4, aA, d5, d6, d7, V, aB, d8, bE int32
	var d9, ea, F, eb, ec, bF, ed, ee, bG, bH, ef, eg, eh, ei, ej, ek int32
	var aC, el, em, en, bI, eo, W, ep, bJ, G, eq, bK, er, es, et, eu int32
	var ev, bL, ew, ex, X, bM, ey, ez, eA, eB, eC, eD, eE, bN, eF, eG int32
	var Y, Z, eH, bO, eI, eJ, bP, eK, eL, eM, eN, eO, eP, eQ, bQ, eR int32
	var eS, eT, bR, eU, aD, eV, bS, aE, eW, aa, i, bT, bU, bV, aF, eX int32
	var aG, eY, eZ, e0, e1, e2, aH, e3, e4, bW, bX, e5, e6, e7, e8, e9 int32
	var fa, fb, aI, fc, fd, fe, ab, aJ, ff, bY, fg, fh, H, fi, fj, bZ int32
	var fk, fl, b0, b1, fm, fn, fo, fp, fq, fr, aK, fs, ft, fu, b2, fv int32
	var ac, fw, fx, b3, ad, fy, b4, fz, fA, fB, fC, fD, b5, fE, fF, ae int32
	var b6, fG, fH, fI, fJ, fK, fL, fM, b7, fN, fO, af, ag, fP, b8, fQ int32
	var fR, b9, fS, fT, fU, fV, fW, fX, fY, ca, fZ, f0, f1, cb, f2, cc int32
	var ah, aL, f3, cd, ce, f4, f5, aM, f6, f7, f8, u, v, w, x, f9 int32
	var ga, gb, gc, gd, ge, ai, gf, gg, gh int32
	var I int64
	aN = float64(0)
	bg = 0
	co = m.G1
	if co == 2 {
		goto t
	}
	bh = l0
	O = l1
	aj = aN
	p = bg
u:
	cw = m.G1
	if cw == 2 {
		goto v
	}
	q = bg
w:
	cD = m.G1
	if cD == 0 {
		goto x
	}
	h = bh
y:
	cF = m.G1
	bi = 0
	if base.B2i32(cF == bi)|base.B2i32(q == bi) != 0 {
		goto z
	}
	c = aj
A:
	cH = m.G1
	if cH != 0 {
		goto B
	}
	P = base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000)))
C:
	cI = m.G1
	if cI == 0 {
		goto D
	}
	ar = P
E:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(q == 1) != 0 {
		goto F
	}
	R = ar
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(q == 2) != 0 {
		goto H
	}
	ax = R
I:
	dN = m.G1
	if dN == 0 {
		ah = ax
		ap = c
		aL = p
		goto e
	}
	bA = ax
J:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto K
	}
	E = base.F64_ne(c, float64(0))
L:
	if E != 0 {
		goto M
	}
	bB = 1
N:
	if bB != 0 {
		goto O
	}
	bS = E
	aE = p
P:
	eW = m.G1
	if eW == 0 {
		goto Q
	}
	aF = bS
	C = c
R:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(q == 5) != 0 {
		goto S
	}
	ac = aF
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	ad = aE
V:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(q == 6) != 0 {
		goto W
	}
	cc = ac
X:
	ah = cc
	ap = C
	aL = ad
e:
	f3 = m.G1
	if f3 == 0 {
		goto Y
	}
	cd = ah
	bf = ap
	ce = aL
Z:
	f4 = m.G1
	if f4 == 0 {
		goto aa
	}
	aM = h
ab:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(q == 7) != 0 {
		goto ac
	}
ad:
	f8 = m.G1
	if f8 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	cf = *(*float64)(unsafe.Add(a, uint32(N)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bh = ct
	O = cv
	aj = cf
	p = cu
	goto u
a:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = x
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = u
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(ai)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = w
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 20
	m.StepsLeft = b
	return 0
v:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	q = cC
	goto w
x:
	cE = m.G0
	aq = cE - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 1
	h = aq
	goto y
z:
	m.StepsLeft = b - 1
	cg = Fn2868(m, O)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		u = h
		v = O
		t = aj
		w = p
		x = 0
		goto a
	}
	c = cg
	goto A
B:
	P = O
	goto C
D:
	if P != 0 {
		bA = P
		goto J
	}
	bj = base.B2i32(base.I64_reinterpret_f64(c) < 0)
	if base.I64_reinterpret_f64(c) < 0 {
		cd = bj
		bf = c
		ce = p
		goto Z
	}
	ar = bj
	goto E
F:
	as = 0
	cK = m.G1
	if cK == 2 {
		goto af
	}
	ak = math.Float64frombits(uint64(0x7ff0000000000000))
	bk = as
	bl = as
ag:
	cR = m.G1
	if cR == 2 {
		goto ah
	}
	au = as
ai:
	cY = m.G1
	if cY == 0 {
		goto aj
	}
	Q = bk
	av = bl
ak:
	c1 = m.G1
	bm = 0
	if base.B2i32(c1 == bm)|base.B2i32(au == bm) != 0 {
		goto al
	}
	D = Q
am:
	c4 = m.G1
	if c4 == 0 {
		goto an
	}
ao:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(au == 1) != 0 {
		goto ap
	}
aq:
	c7 = m.G1
	if c7 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = 1
	dh = m.G1
	if dh == br {
		u = h
		v = ar
		t = c
		w = p
		x = br
		goto a
	}
	R = bq
	goto G
af:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cO)))
	ch = *(*float64)(unsafe.Add(a, uint32(at)))
	cP = *(*int32)(unsafe.Add(a, uint32(at)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ak = ch
	bk = cQ
	bl = cP
	goto ag
g:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bp
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*float64)(unsafe.Add(a, uint32(aw))) = ak
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = av
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	bq = 0
	goto f
ah:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	au = cX
	goto ai
aj:
	cZ = *(*int32)(unsafe.Add(a, _consts[28]))
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = c0
	av = cZ
	goto ak
al:
	m.StepsLeft = b - 1
	c2 = Fn1440(m, Q, av, 4, 16)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bo = Q
		bp = 0
		goto g
	}
	D = c2
	goto am
an:
	*(*float64)(unsafe.Add(a, uint32(D+8))) = ak
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4765(m, D)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c6 = m.G1
	if c6 == bn {
		bo = D
		bp = bn
		goto g
	}
	goto aq
ar:
	bq = D
	goto f
H:
	bs = 0
	dj = m.G1
	if dj == 2 {
		goto as
	}
	S = 3
	bu = bs
at:
	dq = m.G1
	if dq == 2 {
		goto au
	}
	bv = bs
av:
	dx = m.G1
	if dx == 0 {
		goto aw
	}
	U = bu
ax:
	dz = m.G1
	bw = 0
	if base.B2i32(dz == bw)|base.B2i32(bv == bw) != 0 {
		goto ay
	}
	bx = S
az:
	dC = m.G1
	if dC == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		u = h
		v = R
		t = c
		w = p
		x = 2
		goto a
	}
	ax = bz
	goto I
as:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bt)))
	dp = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	S = do
	bu = dp
	goto at
aB:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(by))) = S
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = U
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	bz = 0
	goto h
au:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bv = dw
	goto av
aw:
	dy = m.G0
	T = dy - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = R
	U = T
	goto ax
ay:
	m.StepsLeft = b - 1
	dA = Fn171(m, 2, U)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aB
	}
	bx = dA
	goto az
aA:
	m.G0 = U + 16
	bz = bx
	goto h
K:
	E = bA
	goto L
M:
	bB = dO
	goto N
O:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(q == 3) != 0 {
		goto aC
	}
	W = E
aD:
	ep = m.G1
	if ep == 0 {
		goto aE
	}
	G = p
aF:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(q == 4) != 0 {
		goto aG
	}
	aD = W
aH:
	eV = m.G1
	if eV == 0 {
		ah = aD
		ap = c
		aL = G
		goto e
	}
	bS = aD
	aE = G
	goto P
aC:
	ay = 0
	dR = m.G1
	if dR == 2 {
		goto aI
	}
	al = math.Float64frombits(uint64(0x7ff0000000000000))
	bC = ay
	bD = ay
aJ:
	dY = m.G1
	if dY == 2 {
		goto aK
	}
	aA = ay
aL:
	d5 = m.G1
	if d5 == 0 {
		goto aM
	}
	V = bC
	aB = bD
aN:
	d8 = m.G1
	bE = 0
	if base.B2i32(d8 == bE)|base.B2i32(aA == bE) != 0 {
		goto aO
	}
	F = V
aP:
	eb = m.G1
	if eb == 0 {
		goto aQ
	}
aR:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aA == 1) != 0 {
		goto aS
	}
aT:
	ee = m.G1
	if ee == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		u = h
		v = E
		t = c
		w = p
		x = 3
		goto a
	}
	W = bI
	goto aD
aI:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dV)))
	ci = *(*float64)(unsafe.Add(a, uint32(az)))
	dW = *(*int32)(unsafe.Add(a, uint32(az)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(az)+8))
	al = ci
	bC = dX
	bD = dW
	goto aJ
j:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bH
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*float64)(unsafe.Add(a, uint32(aC))) = al
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aB
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	bI = 0
	goto i
aK:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aA = d4
	goto aL
aM:
	d6 = *(*int32)(unsafe.Add(a, _consts[28]))
	d7 = *(*int32)(unsafe.Add(a, _consts[6]))
	V = d7
	aB = d6
	goto aN
aO:
	m.StepsLeft = b - 1
	d9 = Fn1440(m, V, aB, 4, 16)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bG = V
		bH = 0
		goto j
	}
	F = d9
	goto aP
aQ:
	*(*float64)(unsafe.Add(a, uint32(F+8))) = al
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4765(m, F)
	a = m.M
	b = m.StepsLeft
	bF = 1
	ed = m.G1
	if ed == bF {
		bG = F
		bH = bF
		goto j
	}
	goto aT
aU:
	bI = F
	goto i
aE:
	if base.I64_reinterpret_f64(c) < 0 {
		goto aV
	}
	bJ = 3
aW:
	G = bJ
	goto aF
aV:
	bJ = -1
	goto aW
aG:
	bK = 0
	er = m.G1
	if er == 2 {
		goto aX
	}
	X = G
	bM = bK
aY:
	ey = m.G1
	if ey == 2 {
		goto aZ
	}
	bN = bK
a0:
	eF = m.G1
	if eF == 0 {
		goto a1
	}
	Z = bM
a2:
	eH = m.G1
	bO = 0
	if base.B2i32(eH == bO)|base.B2i32(bN == bO) != 0 {
		goto a3
	}
	bP = X
a4:
	eK = m.G1
	if eK == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eU = m.G1
	if eU == 1 {
		u = h
		v = W
		t = c
		w = G
		x = 4
		goto a
	}
	aD = bR
	goto aH
aX:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bL)))
	ex = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	X = ew
	bM = ex
	goto aY
a6:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = X
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = Z
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	bR = 0
	goto k
aZ:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bN = eE
	goto a0
a1:
	eG = m.G0
	Y = eG - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	Z = Y
	goto a2
a3:
	m.StepsLeft = b - 1
	eI = Fn171(m, 2, Z)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto a6
	}
	bP = eI
	goto a4
a5:
	m.G0 = Z + 16
	bR = bP
	goto k
Q:
	aa = h + 12
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	I = base.I64_reinterpret_f64(c)
	i = base.I32_wrap_i64(int64(uint64(I)>>32)) & 2147483647
	if 2146435072 <= uint32(i) {
		L = base.F64_mul(c, c)
		goto c
	}
	if uint32(i) <= 999292927 {
		goto a7
	}
	if I < 0 {
		goto a8
	}
	e = c
	a2 = aN
a9:
	if base.I32_wrap_i64(I) == 0 {
		goto ba
	}
bb:
	if uint32(i) <= 1073741823 {
		goto bc
	}
	if uint32(i) <= 1075838975 {
		goto bd
	}
	m.StepsLeft = b - 1
	bd = Fn5986(m, e)
	a = m.M
	b = m.StepsLeft
	if uint32(i) <= 1133510655 {
		goto be
	}
	o = base.F64_mul(e, base.F64_add(bd, float64(-1)))
b:
	if 0 <= I {
		goto bf
	}
	be = base.F64_sub(a2, o)
bg:
	L = be
c:
	aF = aa
	C = L
	goto R
a7:
	if I < 0 {
		goto bh
	}
	aO = c
bi:
	m.StepsLeft = b - 1
	cj = Fn5986(m, aO)
	a = m.M
	b = m.StepsLeft
	L = base.F64_neg(cj)
	goto c
bh:
	*(*int32)(unsafe.Add(a, uint32(aa))) = -1
	aO = base.F64_neg(c)
	goto bi
a8:
	aP = base.F64_mul(c, float64(-0.5))
	aQ = base.F64_sub(aP, base.F64_floor(aP))
	aR = base.F64_add(aQ, aQ)
	bT = 1
	bU = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_mul(aR, float64(4)))+bT, int32(2))
	j = base.F64_mul(base.F64_add(aR, base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(bU), float32(-0.5)))), float64(3.141592653589793))
	switch bU - bT {
	case 0:
		goto bj
	case 1:
		goto bk
	case 2:
		goto bl
	default:
	}
	r = base.F64_mul(j, j)
	y = base.F64_add(base.F64_mul(base.F64_mul(j, r), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(r, base.F64_mul(r, r)), base.F64_add(base.F64_mul(r, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), j)
d:
	if base.F64_eq(y, float64(0)) != 0 {
		L = base.F64_div(float64(1), base.F64_sub(c, c))
		goto c
	}
	a0 = base.F64_neg(c)
	if base.F64_gt(y, float64(0)) != 0 {
		goto bm
	}
	a1 = base.F64_neg(y)
bn:
	m.StepsLeft = b - 1
	ck = Fn5986(m, base.F64_div(float64(3.141592653589793), base.F64_mul(a1, a0)))
	a = m.M
	b = m.StepsLeft
	e = a0
	a2 = ck
	goto a9
bl:
	aW = float64(1)
	n = base.F64_mul(j, j)
	aX = base.F64_mul(n, float64(0.5))
	aY = base.F64_sub(aW, aX)
	aZ = base.F64_mul(n, n)
	y = base.F64_neg(base.F64_add(aY, base.F64_add(base.F64_sub(base.F64_sub(aW, aY), aX), base.F64_sub(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(aZ, aZ), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(j, float64(0))))))
	goto d
bk:
	J = base.F64_neg(j)
	s = base.F64_mul(J, J)
	y = base.F64_add(base.F64_mul(base.F64_mul(J, s), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(base.F64_mul(s, base.F64_mul(s, s)), base.F64_add(base.F64_mul(s, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), J)
	goto d
bj:
	aS = float64(1)
	l = base.F64_mul(j, j)
	aT = base.F64_mul(l, float64(0.5))
	aU = base.F64_sub(aS, aT)
	aV = base.F64_mul(l, l)
	y = base.F64_add(aU, base.F64_add(base.F64_sub(base.F64_sub(aS, aU), aT), base.F64_sub(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(aV, aV), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(j, float64(0)))))
	goto d
bm:
	*(*int32)(unsafe.Add(a, uint32(aa))) = -1
	a1 = y
	goto bn
ba:
	if base.B2i32(i == 1072693248)|base.B2i32(i == 1073741824) != 0 {
		o = float64(0)
		goto b
	}
	goto bb
bc:
	if uint32(i) <= 1072483532 {
		goto bo
	}
	if uint32(i) <= 1073460418 {
		goto bp
	}
	a3 = float64(0)
	a4 = float64(2)
bq:
	K = base.F64_sub(a4, e)
	k = base.F64_mul(K, K)
	o = base.F64_add(a3, base.F64_add(base.F64_mul(K, float64(-0.5)), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(2.5214456545125733e-05)), float64(0.00022086279071390839))), float64(0.0011927076318336207))), float64(0.007385550860814029))), float64(0.06735230105312927))), float64(0.07721566490153287))), base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(4.4864094961891516e-05)), float64(0.00010801156724758394))), float64(0.0005100697921535113))), float64(0.0028905138367341563))), float64(0.020580808432516733))), float64(0.3224670334241136))))))
	goto b
l:
	o = base.F64_add(a7, base.F64_add(base.F64_mul(g, float64(-0.5)), base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.013381091853678766)), float64(0.22896372806469245))), float64(0.9777175279633727))), float64(1.4549225013723477))), float64(0.6328270640250934))), float64(-0.07721566490153287))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.003217092422824239)), float64(0.10422264559336913))), float64(0.7692851504566728))), float64(2.128489763798934))), float64(2.4559779371304113))), float64(1)))))
	goto b
br:
	g = base.F64_add(e, float64(-1))
	a7 = float64(0)
	goto l
m:
	a6 = base.F64_mul(z, z)
	f = base.F64_mul(z, a6)
	o = base.F64_add(a5, base.F64_add(base.F64_sub(base.F64_mul(a6, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.00031563207090362595)), float64(-0.0014034646998923284))), float64(0.006100538702462913))), float64(-0.032788541075985965))), float64(0.48383612272381005))), base.F64_sub(float64(-3.638676997039505e-18), base.F64_mul(f, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.0003355291926355191)), float64(-0.0005385953053567405))), float64(0.0022596478090061247))), float64(-0.010314224129834144))), float64(0.06462494023913339))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-0.00031275416837512086)), float64(0.000881081882437654))), float64(-0.0036845201678113826))), float64(0.01797067508118204))), float64(-0.1475877229945939)))))), float64(-0.12148629053584961)))
	goto b
bp:
	if uint32(i) < 1072936132 {
		goto br
	}
	a5 = float64(0)
	z = base.F64_add(e, float64(-1.4616321449683622))
	goto m
bo:
	m.StepsLeft = b - 1
	cl = Fn5986(m, e)
	a = m.M
	b = m.StepsLeft
	am = base.F64_neg(cl)
	if 1072130371 < uint32(i) {
		a3 = am
		a4 = float64(1)
		goto bq
	}
	if uint32(i) <= 1070442080 {
		g = e
		a7 = am
		goto l
	}
	a5 = am
	z = base.F64_add(e, float64(-0.46163214496836225))
	goto m
bd:
	A = float64(1)
	bV = base.I32_trunc_sat_f64_s(e)
	d = base.F64_sub(e, base.F64_convert_i32_s(bV))
	a8 = base.F64_add(base.F64_mul(d, float64(0.5)), base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.194753265841009e-05)), float64(0.0018402845140733772))), float64(0.02664227030336386))), float64(0.14635047265246445))), float64(0.325778796408931))), float64(0.21498241596060885))), float64(-0.07721566490153287))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(7.326684307446256e-06)), float64(0.0007779424963818936))), float64(0.01864591917156529))), float64(0.17193386563280308))), float64(0.7219355475671381))), float64(1.3920053346762105))), A)))
	switch bV - 3 {
	case 0:
		bc = A
	case 1:
		bb = A
		goto n
	case 2:
		ba = A
		goto o
	case 3:
		a9 = A
		goto p
	case 4:
		goto bs
	default:
		o = a8
		goto b
	}
bt:
	m.StepsLeft = b - 1
	cm = Fn5986(m, base.F64_mul(base.F64_add(d, float64(2)), bc))
	a = m.M
	b = m.StepsLeft
	o = base.F64_add(a8, cm)
	goto b
n:
	bc = base.F64_mul(base.F64_add(d, float64(3)), bb)
	goto bt
o:
	bb = base.F64_mul(base.F64_add(d, float64(4)), ba)
	goto n
p:
	ba = base.F64_mul(base.F64_add(d, float64(5)), a9)
	goto o
bs:
	a9 = base.F64_add(d, float64(6))
	goto p
be:
	an = base.F64_div(float64(1), e)
	B = base.F64_mul(an, an)
	o = base.F64_add(base.F64_mul(base.F64_add(e, float64(-0.5)), base.F64_add(bd, float64(-1))), base.F64_add(base.F64_mul(an, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, float64(-0.0016309293409657527)), float64(0.0008363399189962821))), float64(-0.00059518755745034))), float64(0.0007936505586430196))), float64(-0.0027777777772877554))), float64(0.08333333333333297))), float64(0.4189385332046727)))
	goto b
bf:
	be = o
	goto bg
S:
	aG = 0
	eY = m.G1
	if eY == 2 {
		goto bu
	}
	ao = C
	bW = aG
	bX = aG
bv:
	e5 = m.G1
	if e5 == 2 {
		goto bw
	}
	aI = aG
bx:
	fc = m.G1
	if fc == 0 {
		goto by
	}
	ab = bW
	aJ = bX
bz:
	ff = m.G1
	bY = 0
	if base.B2i32(ff == bY)|base.B2i32(aI == bY) != 0 {
		goto bA
	}
	H = ab
bB:
	fi = m.G1
	if fi == 0 {
		goto bC
	}
bD:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aI == 1) != 0 {
		goto bE
	}
bF:
	fl = m.G1
	if fl == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fv = m.G1
	if fv == 1 {
		u = h
		v = aF
		t = C
		w = aE
		x = 5
		goto a
	}
	ac = b2
	goto T
bu:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 16
	e2 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(e2)))
	cn = *(*float64)(unsafe.Add(a, uint32(aH)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ao = cn
	bW = e4
	bX = e3
	goto bv
r:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = b1
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*float64)(unsafe.Add(a, uint32(aK))) = ao
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aJ
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	b2 = 0
	goto q
bw:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aI = fb
	goto bx
by:
	fd = *(*int32)(unsafe.Add(a, _consts[28]))
	fe = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = fe
	aJ = fd
	goto bz
bA:
	m.StepsLeft = b - 1
	fg = Fn1440(m, ab, aJ, 4, 16)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		b0 = ab
		b1 = 0
		goto r
	}
	H = fg
	goto bB
bC:
	*(*float64)(unsafe.Add(a, uint32(H+8))) = ao
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4765(m, H)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fk = m.G1
	if fk == bZ {
		b0 = H
		b1 = bZ
		goto r
	}
	goto bF
bG:
	b2 = H
	goto q
U:
	fx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b3 = 1
	ad = fx<<(uint(b3)%32) | b3
	goto V
W:
	b4 = 0
	fz = m.G1
	if fz == 2 {
		goto bH
	}
	ae = ad
	b6 = b4
bI:
	fG = m.G1
	if fG == 2 {
		goto bJ
	}
	b7 = b4
bK:
	fN = m.G1
	if fN == 0 {
		goto bL
	}
	ag = b6
bM:
	fP = m.G1
	b8 = 0
	if base.B2i32(fP == b8)|base.B2i32(b7 == b8) != 0 {
		goto bN
	}
	b9 = ae
bO:
	fS = m.G1
	if fS == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f2 = m.G1
	if f2 == 1 {
		u = h
		v = ac
		t = C
		w = ad
		x = 6
		goto a
	}
	cc = cb
	goto X
bH:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 8
	fD = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(b5)))
	fF = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ae = fE
	b6 = fF
	goto bI
bQ:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ae
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ag
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	cb = 0
	goto s
bJ:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	b7 = fM
	goto bK
bL:
	fO = m.G0
	af = fO - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	ag = af
	goto bM
bN:
	m.StepsLeft = b - 1
	fQ = Fn171(m, 2, ag)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bQ
	}
	b9 = fQ
	goto bO
bP:
	m.G0 = ag + 16
	cb = b9
	goto s
Y:
	m.G0 = h + 16
	m.StepsLeft = b
	return ah
aa:
	f5 = *(*int32)(unsafe.Add(a, _consts[47]))
	aM = f5
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1016(m, aM, 16865679, 0)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		u = aM
		v = cd
		t = bf
		w = ce
		x = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d6, d7, d8, d9, ea, E, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, K, L, cq, aJ, bt, cr, q, r, z, s, t, u, en int32
	var eo, ep, eq, er, es, et, c, eu, ev, cs, aK, P, ew, ct, cu, cv int32
	var bu, ex, cw, cx, ey, ez, eA, eB, eC, cy, eD, eE, N, cz, eF, eG int32
	var eH, eI, eJ, eK, eL, cA, eM, bv, eN, aL, eO, eP, bw, aM, aN, bx int32
	var eQ, cB, aO, cC, cD, by, eR, cE, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var cF, e0, e1, e2, ad, e3, cG, A, aP, e4, cH, bz, X, e5, bA, aQ int32
	var e6, cI, cJ, e7, cK, aR, aS, e8, aT, e9, fa, cL, fb, bB, fc, v int32
	var ap, fd, aU, fe, aV, ff, cM, fg, fh, bC, fi, B, cN, fj, aW, ae int32
	var fk, cO, cP, cQ, bD, fl, fm, fn, cR, aX, Q, fo, bE, fp, cS, cT int32
	var aY, fq, cU, cV, cW, bF, bG, fr, fs, ft, cX, aq, C, fu, cY, fv int32
	var ar, cZ, fw, fx, fy, bH, fz, I, fA, fB, c0, c1, c2, bI, fC, fD int32
	var fE, fF, fG, fH, c3, fI, fJ, aZ, bJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, c4, fS, fT, c5, fU, fV, fW, fX, fY, fZ, f0, c6, f1, f2, f3 int32
	var c7, f4, c8, c9, x, f5, da, f6, db, dc, dd, bK, f7, f8, f9, ga int32
	var gb, gc, de, gd, ge, a0, bL, gf, gg, gh, gi, gj, gk, gl, gm, df int32
	var gn, gp, dg, gq, gr, gs, gt, gu, gv, gw, dh, gx, gy, gz, di, gA int32
	var a1, gB, dj, dk, R, S, gC, a2, gD, gE, gF, gG, gH, bM, gI, gJ int32
	var gK, dl, dm, dn, gL, gM, gN, gO, gP, gQ, gR, a3, gS, gT, gU, gV int32
	var as, at, a4, gW, do, gX, dp, gY, gZ, bN, g0, a5, g1, g2, dq, g3 int32
	var af, g4, dr, bO, g5, g6, g7, ds, g8, bP, bQ, bR, g9, ha, hb, hc int32
	var hd, he, bS, hf, hg, hh, bT, hi, ag, au, a6, a7, hj, hk, hl, T int32
	var hm, hn, ho, bU, hp, a8, bV, hq, hr, hs, dt, ht, hu, hv, du, av int32
	var bW, bX, dv, dw, dx, bY, a9, bZ, hw, hx, ba, bb, hy, hz, hA, dy int32
	var b0, b1, b2, b3, hB, hC, bc, hD, hE, hF, F, Z, aw, U, V, hG int32
	var bd, hH, hI, hJ, hK, hL, b4, hM, hN, hO, dz, dA, dB, hP, hQ, hR int32
	var hS, hT, hU, hV, be, hW, hX, hY, hZ, ax, ay, bf, h0, dC, h1, dD int32
	var h2, h3, b5, h4, bg, h5, h6, dE, h7, ah, h8, dF, b6, h9, ia, ib int32
	var dG, ic, b7, b8, b9, id, ie, ig, ih, ii, ij, ca, ik, il, im, cb int32
	var in, y, io, ip, iq, cc, ir, is, bh, dH, aa, cd, it, iu, iv, bi int32
	var iw, ix, iy, az, iz, iA, iB, bj, iC, dI, dJ, ce, cf, iD, iE, dK int32
	var iF, iG, w, iH, J, O, aA, aB, ai, bk, aC, aD, aj, iI, dL, dM int32
	var dN, iJ, cg, iK, ch, ci, iL, iM, iN, D, iO, dO, dP, cj, bl, iP int32
	var iQ, aE, iR, ck, dQ, dR, dS, iS, Y, bm, W, cl, iT, iU, iV, aF int32
	var iW, iX, iY, cm, iZ, dT, dU, ak, ab, bn, al, i0, bo, i1, i2, bp int32
	var i3, i4, i5, i6, dV, dW, dX, dY, ac, am, dZ, aG, cn, d0, i7, i8 int32
	var d1, i9, d2, ja, bq, co, jb, jc, jd, aH, je, jf, jg, cp, jh, ji int32
	var br, an, ao, jj, jk, jl, jm, jn, d3, d4, bs, d5, aI, jo, d, e int32
	var f, g, h, i, j, k, l, n, o, p, jp, jq, jr, js, jt, ju int32
	var G, jv, jw, jx int32
	H = 0
	d6 = m.G1
	if d6 == 2 {
		goto t
	}
	K = l0
	L = l1
	cq = H
	aJ = H
	bt = H
	cr = H
	q = H
	r = H
	z = H
	s = H
	t = H
	u = H
u:
	en = m.G1
	if en == 2 {
		goto v
	}
	c = H
w:
	eu = m.G1
	if eu == 0 {
		goto x
	}
	aK = cq
	P = cr
y:
	ew = m.G1
	if ew == 0 {
		goto z
	}
	bu = aK
A:
	ex = m.G1
	cw = 0
	if base.B2i32(ex == cw)|base.B2i32(c == cw) != 0 {
		goto B
	}
	cG = L
C:
	A = cG
	aP = bu
h:
	e4 = m.G1
	if e4 == 0 {
		goto D
	}
	bz = aP
	X = bt
E:
	e5 = m.G1
	if e5 == 0 {
		goto F
	}
	aR = bz
	aS = aJ
G:
	e8 = m.G1
	if e8 == 0 {
		goto H
	}
	aT = A
I:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(c == 1) != 0 {
		goto J
	}
	bB = aS
K:
	fc = m.G1
	if fc == 0 {
		aI = bB
		goto d
	}
	v = aT
	ap = bB
L:
	fd = m.G1
	if fd != 0 {
		goto M
	}
	aU = base.B2i32(ap == 0)
N:
	fe = m.G1
	if fe == 0 {
		goto O
	}
	aV = K
P:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(c == 2) != 0 {
		goto Q
	}
	bC = ap
R:
	fi = m.G1
	if fi == 0 {
		aI = bC
		goto d
	}
	B = aV
	cN = bC
S:
	fj = m.G1
	if fj == 0 {
		goto T
	}
	aW = aU
	ae = cN
U:
	fk = m.G1
	if fk == 0 {
		goto V
	}
	bD = aW
W:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(c == 3) != 0 {
		goto X
	}
	cR = ae
Y:
	aX = bD
	Q = cR
i:
	fo = m.G1
	if fo != 0 {
		goto Z
	}
	bE = base.B2i32(X == 0)
aa:
	fp = m.G1
	if fp == 0 {
		goto ab
	}
	bF = bE
	bG = X
ac:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	cX = bG
ae:
	aq = bF
	C = cX
e:
	fu = m.G1
	cY = 1
	fv = m.G1
	if fv != 0 {
		goto af
	}
	ar = base.B2i32(Q&cY == 0)
ag:
	if ar != 0 {
		goto ah
	}
	cZ = cY
ai:
	if cZ != 0 {
		goto aj
	}
	I = Q
ak:
	fA = m.G1
	if fA == 0 {
		goto al
	}
	bI = ar
am:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(c == 6) != 0 {
		goto an
	}
	c8 = I
ao:
	c9 = bI
	x = c8
ap:
	f5 = m.G1
	if f5 == 0 {
		goto aq
	}
	bK = c9
ar:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 7) != 0 {
		goto as
	}
	a1 = bK
at:
	gB = m.G1
	if gB == 0 {
		goto au
	}
	dk = a1
av:
	R = dk
	S = x
b:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(c == 8) != 0 {
		goto aw
	}
	ag = S
ax:
	au = B
	a6 = R
	a7 = C
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(c == 9) != 0 {
		goto ay
	}
	T = au
az:
	hm = m.G1
	if hm == 0 {
		goto aA
	}
	a8 = a6
	bV = a7
aB:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(c == 10) != 0 {
		goto aC
	}
	dt = a8
aD:
	ht = m.G1
	if ht == 0 {
		goto aE
	}
	dw = T
	dx = v
	bY = dt
	a9 = ag
	bZ = bV
aF:
	hw = m.G1
	if hw == 0 {
		goto aG
	}
	ba = dw
	bb = dx
aH:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(c == 11) != 0 {
		goto aI
	}
aJ:
	hA = m.G1
	if hA == 0 {
		goto aK
	}
	dy = ba
	b0 = bb
	b1 = bY
	b2 = a9
	b3 = bZ
aL:
	hB = m.G1
	if hB == 0 {
		goto aM
	}
	bc = dy
aN:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(c == 12) != 0 {
		goto aO
	}
aP:
	hF = m.G1
	if hF == 0 {
		goto aQ
	}
	F = bc
	Z = b0
	aw = b1
	U = b2
	V = b3
o:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(c == 13) != 0 {
		goto aR
	}
	y = z
aS:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c == 14) != 0 {
		goto aT
	}
	cc = aw
aU:
	ir = m.G1
	is = m.G1
	if is != 0 {
		goto aV
	}
	bh = base.B2i32(cc != 6)
aW:
	if bh != 0 {
		goto aX
	}
	dH = 1
aY:
	if dH != 0 {
		goto aZ
	}
	ce = Z
	cf = bh
a0:
	iD = m.G1
	if iD == 0 {
		goto a1
	}
a2:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 18) != 0 {
		goto a3
	}
	w = U
a4:
	iH = m.G1
	if iH == 0 {
		goto a5
	}
	J = cf
	O = u
a6:
	aA = F
	aB = ce
	ai = V
	bk = q
	aC = r
	aD = s
	aj = t
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = m.G1
	if iI == 0 {
		goto a7
	}
	ch = aA
	ci = aB
a8:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(c == 19) != 0 {
		goto a9
	}
	D = aj
ba:
	iO = m.G1
	if iO == 0 {
		goto bb
	}
	Y = ch
	bm = ci
	W = ai
	cl = bk
bc:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(c == 20) != 0 {
		goto bd
	}
	aF = bm
be:
	iW = m.G1
	if iW == 0 {
		goto bf
	}
	ak = aF
	ab = cl
	bn = aC
	al = aD
bg:
	i0 = m.G1
	if i0 == 0 {
		goto bh
	}
	bo = bn
bi:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(c == 21) != 0 {
		goto bj
	}
bk:
	bp = bo
bl:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(c == 22) != 0 {
		goto bm
	}
bn:
	i5 = m.G1
	if i5 == 0 {
		goto bo
	}
	dW = Y
	dX = ak
	dY = ab
bp:
	ac = dW
	am = dX
	dZ = W
	aG = dY
	cn = bp
	d0 = al
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = m.G1
	if i7 == 0 {
		goto br
	}
	bq = dZ
	co = d0
bs:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(c == 23) != 0 {
		goto bt
	}
	aH = bq
bu:
	je = m.G1
	if je == 0 {
		goto bv
	}
	br = aH
	an = cn
	ao = co
bw:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(c == 24) != 0 {
		goto bx
	}
by:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(c == 25) != 0 {
		goto bz
	}
bA:
	jn = m.G1
	if jn == 0 {
		goto bB
	}
	aI = w
d:
	jo = m.G1
	if jo == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 48
	ea = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	ec = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(E)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(E)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(E)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(E)+36))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+40))
	el = *(*int32)(unsafe.Add(a, uint32(E)+44))
	em = *(*int32)(unsafe.Add(a, uint32(E)+4))
	K = eb
	L = em
	cq = ec
	aJ = ed
	bt = ee
	cr = ef
	q = eg
	r = eh
	z = ei
	s = ej
	t = el
	u = ek
	goto u
a:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = p
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = n
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 48
	m.StepsLeft = b
	return 0
v:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	c = et
	goto w
x:
	ev = m.G0
	cs = ev - 48
	m.G0 = cs
	aK = base.B2i32(L == 0)
	P = cs
	goto y
z:
	if aK != 0 {
		A = L
		aP = aK
		goto h
	}
	ct = L & 3
	if ct != 0 {
		A = L
		aP = ct
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	cv = base.B2i32(cu&31 != 10)
	if cu&31 != 10 {
		A = L
		aP = cv
		goto h
	}
	bu = cv
	goto A
B:
	cx = 0
	ey = m.G1
	if ey == 2 {
		goto bD
	}
	N = L
	cz = cx
bE:
	eF = m.G1
	if eF == 2 {
		goto bF
	}
	cA = cx
bG:
	eM = m.G1
	if eM != 0 {
		goto bH
	}
	bv = base.B2i32(N == 0)
bI:
	eN = m.G1
	if eN == 0 {
		goto bJ
	}
	by = bv
bK:
	eR = m.G1
	cE = 0
	if base.B2i32(eR == cE)|base.B2i32(cA == cE) != 0 {
		goto bL
	}
g:
	eT = m.G1
	if eT == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e3 = m.G1
	if e3 == 1 {
		d = K
		e = L
		f = bu
		g = aJ
		h = bt
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 0
		goto a
	}
	cG = ad
	goto C
bD:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(cy)))
	eE = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	N = eD
	cz = eE
	goto bE
bN:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = N
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = by
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 8
	ad = 0
	goto c
bF:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	cA = eL
	goto bG
bH:
	bv = cz
	goto bI
bJ:
	if bv != 0 {
		goto g
	}
	if N&3 != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if aL&31 != 10 {
		goto g
	}
	if aL&16384 != 0 {
		goto bO
	}
	eO = *(*int32)(unsafe.Add(a, uint32(N+12)))
	eP = *(*int32)(unsafe.Add(a, uint32(N+8)))
	bw = eO
	aM = eP
bP:
	if aM == 0 {
		goto bQ
	}
	aN = aM
	bx = bw + aM<<2 - 4
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eQ != 0 {
		goto bS
	}
	cB = aN - 1
	if cB != 0 {
		aN = cB
		bx = bx - 4
		goto bR
	}
	ad = 1
	goto c
bO:
	bw = N + 8
	aM = int32(uint32(aL)>>15) & 7
	goto bP
bQ:
	ad = 1
	goto c
bS:
	if aN != 1 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aL&8192 != 0 {
		goto bT
	}
	if !(1073741824 < uint32(aO)) {
		cD = 1
		ad = cD - aO<<(uint(cD)%32)
		goto c
	}
p:
	by = aN
	goto bK
bT:
	if 1073741823 < uint32(aO) {
		goto p
	}
	cC = 1
	ad = aO<<(uint(cC)%32) | cC
	goto c
bL:
	m.StepsLeft = b - 1
	Fn352(m, N, by)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bN
	}
	goto g
bM:
	ad = N
	goto c
D:
	cH = A & 1
	bz = base.B2i32(cH == 0)
	X = cH
	goto E
F:
	if bz == 0 {
		goto bU
	}
	cI = aJ
bV:
	if A == 0 {
		goto q
	}
	if A&3 != 0 {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(A)))
	e7 = base.B2i32(cJ&8223 == 10)
	if cJ&8223 == 10 {
		dy = K
		b0 = A
		b1 = e7
		b2 = cI
		b3 = X
		goto aL
	}
q:
	cK = K & 1
	aR = base.B2i32(cK&A == 0)
	aS = cK
	goto G
bU:
	bA = 1
	aQ = A >> (uint(bA) % 32)
	e6 = base.B2i32(aQ <= bA)
	if aQ <= bA {
		dw = K
		dx = A
		bY = e6
		a9 = aQ
		bZ = X
		goto aF
	}
	cI = aQ
	goto bV
H:
	if aR != 0 {
		v = A
		ap = aS
		goto L
	}
	aT = A >> 1
	goto I
J:
	m.StepsLeft = b - 1
	fa = Fn2778(m, K, aT)
	a = m.M
	b = m.StepsLeft
	cL = 1
	fb = m.G1
	if fb == cL {
		d = K
		e = aT
		f = aR
		g = aS
		h = X
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = cL
		goto a
	}
	bB = fa
	goto K
M:
	aU = aR
	goto N
O:
	if aU != 0 {
		B = K
		cN = ap
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = K
	aV = P + 16
	goto P
Q:
	cM = 1
	m.StepsLeft = b - 1
	fg = Fn171(m, cM, aV)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == cM {
		d = aV
		e = v
		f = aU
		g = ap
		h = X
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 2
		goto a
	}
	bC = fg
	goto R
T:
	aW = base.B2i32(B == 0)
	ae = 2
	goto U
V:
	if aW != 0 {
		aX = aW
		Q = ae
		goto i
	}
	cO = B & 2
	if cO != 0 {
		aX = cO
		Q = ae
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	cQ = base.B2i32(cP&31 != 10)
	if cP&31 != 10 {
		aX = cQ
		Q = ae
		goto i
	}
	bD = cQ
	goto W
X:
	m.StepsLeft = b - 1
	fm = Fn428(m, B)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		d = B
		e = v
		f = bD
		g = ae
		h = X
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 3
		goto a
	}
	cR = fm
	goto Y
Z:
	bE = aX
	goto aa
ab:
	if bE == 0 {
		goto bW
	}
	aY = 2
	fq = base.B2i32(v == 0)
	if v == 0 {
		aq = fq
		C = aY
		goto e
	}
	cU = v & 2
	if cU != 0 {
		aq = cU
		C = aY
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	cW = base.B2i32(cV&31 != 10)
	if cV&31 != 10 {
		aq = cW
		C = aY
		goto e
	}
	bF = cW
	bG = aY
	goto ac
bW:
	cS = 1
	cT = base.I32_clz(v>>(uint(cS)%32)^v>>31) << (uint(cS) % 32)
	aq = cT
	C = 65 - cT
	goto e
ad:
	m.StepsLeft = b - 1
	fs = Fn428(m, v)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		d = B
		e = v
		f = bF
		g = Q
		h = bG
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 4
		goto a
	}
	cX = fs
	goto ae
af:
	ar = aq
	goto ag
ah:
	cZ = fu
	goto ai
aj:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(c == 5) != 0 {
		goto bX
	}
	bH = Q
bY:
	fz = m.G1
	if fz == 0 {
		c9 = ar
		x = bH
		goto ap
	}
	I = bH
	goto ak
bX:
	m.StepsLeft = b - 1
	fx = Fn2668(m, Q, C, 47)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		d = B
		e = v
		f = ar
		g = Q
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 5
		goto a
	}
	bH = fx
	goto bY
al:
	fB = base.B2i32(I == 0)
	if I == 0 {
		R = fB
		S = I
		goto b
	}
	c0 = I & 2
	if c0 != 0 {
		R = c0
		S = I
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	c2 = base.B2i32(c1&31 != 10)
	if c1&31 != 10 {
		R = c2
		S = I
		goto b
	}
	bI = c2
	goto am
an:
	fD = m.G1
	if fD == 2 {
		goto bZ
	}
	aZ = I
	bJ = C
b0:
	fK = m.G1
	fL = m.G1
	if fL == 2 {
		goto b1
	}
	c4 = 0
b2:
	if base.B2i32(fK == 0)|base.B2i32(c4 == 0) != 0 {
		goto b3
	}
	c5 = aZ
b4:
	fU = m.G1
	if fU == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f4 = m.G1
	if f4 == 1 {
		d = B
		e = v
		f = bI
		g = I
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 6
		goto a
	}
	c8 = c7
	goto ao
bZ:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(c3)))
	fJ = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	aZ = fI
	bJ = fJ
	goto b0
b6:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bJ
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	c7 = 0
	goto r
b1:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	c4 = fR
	goto b2
b3:
	m.StepsLeft = b - 1
	fS = Fn407(m, aZ, bJ, 47)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto b6
	}
	c5 = fS
	goto b4
b5:
	c7 = c5
	goto r
aq:
	if x&1 != 0 {
		goto b7
	}
	f6 = base.B2i32(x == 0)
	if x == 0 {
		R = f6
		S = x
		goto b
	}
	db = x & 2
	if db != 0 {
		R = db
		S = x
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	dd = base.B2i32(dc&31 != 10)
	if dc&31 != 10 {
		R = dd
		S = x
		goto b
	}
	bK = dd
	goto ar
b7:
	da = base.B2i32(x < 100)
	if x < 100 {
		R = da
		S = x
		goto b
	}
	F = B
	Z = v
	aw = da
	U = x
	V = C
	goto o
as:
	f8 = m.G1
	if f8 == 2 {
		goto b8
	}
	a0 = x
	bL = 101
b9:
	gf = m.G1
	gg = m.G1
	if gg == 2 {
		goto ca
	}
	df = 0
cb:
	if base.B2i32(gf == 0)|base.B2i32(df == 0) != 0 {
		goto cc
	}
	dg = a0
cd:
	gq = m.G1
	if gq == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gA = m.G1
	if gA == 1 {
		d = B
		e = v
		f = bK
		g = x
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 7
		goto a
	}
	a1 = di
	goto at
b8:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(de)))
	ge = *(*int32)(unsafe.Add(a, uint32(de)+4))
	a0 = gd
	bL = ge
	goto b9
cf:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = a0
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = bL
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	di = 0
	goto s
ca:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	df = gm
	goto cb
cc:
	m.StepsLeft = b - 1
	gn = Fn393(m, a0, bL, 2)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto cf
	}
	dg = gn
	goto cd
ce:
	di = dg
	goto s
au:
	dj = base.B2i32(a1 == 0)
	if a1 == 0 {
		F = B
		Z = v
		aw = dj
		U = x
		V = C
		goto o
	}
	dk = dj
	goto av
aw:
	a2 = 0
	gD = m.G1
	if gD == 2 {
		goto cg
	}
	dl = a2
	dm = a2
	dn = a2
ch:
	gL = m.G1
	if gL == 2 {
		goto ci
	}
	a3 = a2
cj:
	gS = m.G1
	if gS == 0 {
		goto ck
	}
	as = dl
	at = dm
	a4 = dn
cl:
	gW = m.G1
	if at != 0 {
		goto cm
	}
	do = 1
cn:
	if do != 0 {
		goto co
	}
	a5 = as
cp:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(a3 == 1) != 0 {
		goto cq
	}
	af = a5
cr:
	g4 = m.G1
	if g4 == 0 {
		goto cs
	}
	bO = at
ct:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(a3 == 2) != 0 {
		goto cu
	}
	ds = bO
cv:
	g8 = m.G1
	if g8 == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hi = m.G1
	if hi == 1 {
		d = B
		e = v
		f = R
		g = S
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 8
		goto a
	}
	ag = bT
	goto ax
cg:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bM)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	dl = gI
	dm = gK
	dn = gJ
	goto ch
k:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bR
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bP
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = a4
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	bT = 0
	goto j
ci:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	a3 = gR
	goto cj
ck:
	gT = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	gU = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	gV = *(*int32)(unsafe.Add(a, _consts[6]))
	as = gT
	at = base.B2i32(gU == 0)
	a4 = gV
	goto cl
cm:
	do = gW
	goto cn
co:
	gX = m.G1
	dp = 0
	if base.B2i32(gX == dp)|base.B2i32(a3 == dp) != 0 {
		goto cx
	}
	bN = as
cy:
	g0 = m.G1
	if g0 == 0 {
		goto cz
	}
	a5 = bN
	goto cp
cx:
	m.StepsLeft = b - 1
	gY = Fn1440(m, a4, as, 8199, 8)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		bP = as
		bQ = at
		bR = 0
		goto k
	}
	bN = gY
	goto cy
cz:
	bT = bN
	goto j
cq:
	m.StepsLeft = b - 1
	g2 = Fn1440(m, a4, a5, 7, 20)
	a = m.M
	b = m.StepsLeft
	dq = 1
	g3 = m.G1
	if g3 == dq {
		bP = a5
		bQ = at
		bR = dq
		goto k
	}
	af = g2
	goto cr
cs:
	dr = af + 12
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	bO = dr
	goto ct
cu:
	m.StepsLeft = b - 1
	g6 = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		bP = af
		bQ = bO
		bR = 2
		goto k
	}
	ds = g6
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(af+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(af+16))) = ds
	bT = af
	goto j
ay:
	m.StepsLeft = b - 1
	hk = Fn2696(m, au, v)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		d = au
		e = v
		f = a6
		g = ag
		h = a7
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 9
		goto a
	}
	T = hk
	goto az
aA:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if hn&32 != 0 {
		goto cA
	}
	ho = *(*int32)(unsafe.Add(a, uint32(T+16)))
	bU = ho
cB:
	hp = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	a8 = hp
	bV = bU
	goto aB
cA:
	bU = T + 8
	goto cB
aC:
	m.StepsLeft = b - 1
	hr = Fn183(m, ag, a8)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		d = T
		e = v
		f = a8
		g = ag
		h = bV
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 10
		goto a
	}
	dt = hr
	goto aD
aE:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if hu&32 != 0 {
		goto cC
	}
	hv = *(*int32)(unsafe.Add(a, uint32(T+16)))
	du = hv
cD:
	av = *(*int32)(unsafe.Add(a, uint32(du)))
	bW = 1
	bX = av & bW
	dv = base.B2i32(bW < av)
	if bW < av {
		au = av
		a6 = dv
		a7 = bX
		goto n
	}
	if bX != 0 {
		aI = ag
		goto d
	}
	au = av
	a6 = dv
	a7 = bX
	goto n
cC:
	du = T + 8
	goto cD
aG:
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = a9
	hx = *(*int32)(unsafe.Add(a, _consts[10]))
	ba = hx
	bb = P + 32
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1016(m, ba, 16854669, bb)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		d = ba
		e = bb
		f = bY
		g = a9
		h = bZ
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 11
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	hC = *(*int32)(unsafe.Add(a, _consts[10]))
	bc = hC
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1016(m, bc, 16780180, 0)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		d = bc
		e = b0
		f = b1
		g = b2
		h = b3
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 12
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bd = 0
	hH = m.G1
	if hH == 2 {
		goto cE
	}
	dz = bd
	dA = bd
	dB = bd
cF:
	hP = m.G1
	if hP == 2 {
		goto cG
	}
	be = bd
cH:
	hW = m.G1
	if hW == 0 {
		goto cI
	}
	ax = dz
	ay = dA
	bf = dB
cJ:
	h0 = m.G1
	if ay != 0 {
		goto cK
	}
	dC = 1
cL:
	if dC != 0 {
		goto cM
	}
	bg = ax
cN:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(be == 1) != 0 {
		goto cO
	}
	ah = bg
cP:
	h8 = m.G1
	if h8 == 0 {
		goto cQ
	}
	b6 = ay
cR:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(be == 2) != 0 {
		goto cS
	}
	dG = b6
cT:
	ic = m.G1
	if ic == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	in = m.G1
	if in == 1 {
		d = F
		e = Z
		f = aw
		g = U
		h = V
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 13
		goto a
	}
	y = cb
	goto aS
cE:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 12
	hL = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(b4)))
	hN = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	dz = hM
	dA = hO
	dB = hN
	goto cF
m:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = b9
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = bf
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 12
	cb = 0
	goto l
cG:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	be = hV
	goto cH
cI:
	hX = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	hY = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	hZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = hX
	ay = base.B2i32(hY == 0)
	bf = hZ
	goto cJ
cK:
	dC = h0
	goto cL
cM:
	h1 = m.G1
	dD = 0
	if base.B2i32(h1 == dD)|base.B2i32(be == dD) != 0 {
		goto cV
	}
	b5 = ax
cW:
	h4 = m.G1
	if h4 == 0 {
		goto cX
	}
	bg = b5
	goto cN
cV:
	m.StepsLeft = b - 1
	h2 = Fn1440(m, bf, ax, 8199, 8)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		b7 = ax
		b8 = ay
		b9 = 0
		goto m
	}
	b5 = h2
	goto cW
cX:
	cb = b5
	goto l
cO:
	m.StepsLeft = b - 1
	h6 = Fn1440(m, bf, bg, 7, 20)
	a = m.M
	b = m.StepsLeft
	dE = 1
	h7 = m.G1
	if h7 == dE {
		b7 = bg
		b8 = ay
		b9 = dE
		goto m
	}
	ah = h6
	goto cP
cQ:
	dF = ah + 12
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	b6 = dF
	goto cR
cS:
	m.StepsLeft = b - 1
	ia = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		b7 = ah
		b8 = b6
		b9 = 2
		goto m
	}
	dG = ia
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(ah+16))) = dG
	cb = ah
	goto l
aT:
	m.StepsLeft = b - 1
	ip = Fn2748(m, Z, F)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		d = F
		e = Z
		f = aw
		g = U
		h = V
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 14
		goto a
	}
	cc = ip
	goto aU
aV:
	bh = cc
	goto aW
aX:
	dH = ir
	goto aY
aZ:
	aa = Z
	cd = bh
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(c == 15) != 0 {
		goto cZ
	}
	bi = cd
c0:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(c == 16) != 0 {
		goto c1
	}
	az = aa
c2:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 17) != 0 {
		goto c3
	}
	bj = bi
c4:
	iC = m.G1
	if iC == 0 {
		goto c5
	}
	dJ = bj
c6:
	ce = az
	cf = dJ
	goto a0
cZ:
	m.StepsLeft = b - 1
	iu = Fn183(m, y, aa)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		d = F
		e = aa
		f = cd
		g = U
		h = V
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 15
		goto a
	}
	bi = iu
	goto c0
c1:
	m.StepsLeft = b - 1
	ix = Fn2669(m, aa, aa)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		d = F
		e = aa
		f = bi
		g = U
		h = V
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 16
		goto a
	}
	az = ix
	goto c2
c3:
	m.StepsLeft = b - 1
	iA = Fn2748(m, az, F)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		d = F
		e = az
		f = bi
		g = U
		h = V
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 17
		goto a
	}
	bj = iA
	goto c4
c5:
	dI = base.B2i32(bj == 6)
	if bj == 6 {
		aa = az
		cd = dI
		goto cY
	}
	dJ = dI
	goto c6
a1:
	*(*int32)(unsafe.Add(a, uint32(P))) = F
	goto a2
a3:
	dK = 1
	m.StepsLeft = b - 1
	iF = Fn171(m, dK, P)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == dK {
		d = F
		e = ce
		f = cf
		g = U
		h = V
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 18
		goto a
	}
	w = iF
	goto a4
a5:
	J = w + 8
	O = w + 16
	goto a6
a7:
	dL = *(*int32)(unsafe.Add(a, uint32(y)))
	dM = 0
	dN = base.B2i32(dL&8192 == dM)
	if dN == dM {
		goto c7
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cg = iJ
c8:
	iK = base.B2i32(cg == 0)
	if cg == 0 {
		aI = w
		goto d
	}
	ch = iK
	ci = dN
	goto a8
c7:
	cg = int32(uint32(dL)>>15) & 127
	goto c8
a9:
	m.StepsLeft = b - 1
	iM = Fn186(m, y)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		d = ch
		e = ci
		f = J
		g = w
		h = ai
		i = bk
		j = aC
		k = y
		l = aD
		n = aj
		o = O
		p = 19
		goto a
	}
	D = iM
	goto ba
bb:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	dP = dO & 8192
	if dP == 0 {
		goto c9
	}
	aE = int32(uint32(dO)>>15) & 127
	iR = base.B2i32(aE == 0)
	if aE == 0 {
		aA = iR
		aB = dP
		ai = aE
		aj = D
		goto f
	}
	ck = aE - 1
	dQ = aE
	dR = J
da:
	dS = ck << 2
	iS = *(*int32)(unsafe.Add(a, uint32(dR+dS)))
	Y = ck
	bm = iS
	W = dQ
	cl = dS
	goto bc
c9:
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	bl = cj - 1
	iP = base.B2i32(bl < 0)
	if bl < 0 {
		aA = bl
		aB = iP
		ai = cj
		aj = D
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(O)))
	ck = bl
	dQ = cj
	dR = iQ
	goto da
bd:
	m.StepsLeft = b - 1
	iU = Fn2696(m, bm, D)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		d = Y
		e = bm
		f = J
		g = w
		h = W
		i = cl
		j = aC
		k = y
		l = aD
		n = D
		o = O
		p = 20
		goto a
	}
	aF = iU
	goto be
bf:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if iX&32 != 0 {
		goto db
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	cm = iY
dc:
	iZ = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	dT = *(*int32)(unsafe.Add(a, uint32(cm)))
	dU = 1
	ak = dT
	ab = Y << (uint(dU) % 32)
	bn = base.B2i32(dT == dU)
	al = iZ
	goto bg
db:
	cm = aF + 8
	goto dc
bh:
	if bn != 0 {
		bp = bn
		goto bl
	}
	bo = ab | 1
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn181(m, w, bo, ak)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		d = Y
		e = ak
		f = J
		g = w
		h = W
		i = ab
		j = bo
		k = y
		l = al
		n = D
		o = O
		p = 21
		goto a
	}
	goto bk
bm:
	m.StepsLeft = b - 1
	Fn181(m, w, ab, al)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		d = Y
		e = ak
		f = J
		g = w
		h = W
		i = ab
		j = bp
		k = y
		l = al
		n = D
		o = O
		p = 22
		goto a
	}
	goto bn
bo:
	i6 = base.B2i32(Y == 0)
	if Y == 0 {
		aA = i6
		aB = ak
		ai = W
		bk = ab
		aC = bp
		aD = al
		aj = D
		goto f
	}
	dV = 1
	dW = W<<(uint(dV)%32) - 4
	dX = W<<2 - 8
	dY = W - dV
	goto bp
br:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	d1 = i8 & 32
	if d1 != 0 {
		goto dd
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(O)))
	d2 = i9
de:
	ja = *(*int32)(unsafe.Add(a, uint32(d2+am)))
	bq = ja
	co = d1
	goto bs
dd:
	d2 = J
	goto de
bt:
	m.StepsLeft = b - 1
	jc = Fn2696(m, bq, D)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		d = ac
		e = am
		f = J
		g = w
		h = bq
		i = aG
		j = cn
		k = y
		l = co
		n = D
		o = O
		p = 23
		goto a
	}
	aH = jc
	goto bu
bv:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if jf&32 != 0 {
		goto df
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	cp = jg
dg:
	jh = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	ji = *(*int32)(unsafe.Add(a, uint32(cp)))
	br = ji
	an = ac + 1
	ao = jh
	goto bw
df:
	cp = aH + 8
	goto dg
bx:
	m.StepsLeft = b - 1
	Fn181(m, w, an, br)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		d = ac
		e = am
		f = J
		g = w
		h = br
		i = aG
		j = an
		k = y
		l = ao
		n = D
		o = O
		p = 24
		goto a
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn181(m, w, ac, ao)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		d = ac
		e = am
		f = J
		g = w
		h = br
		i = aG
		j = an
		k = y
		l = ao
		n = D
		o = O
		p = 25
		goto a
	}
	goto bA
bB:
	d3 = am - 4
	d4 = ac - 2
	bs = aG - 1
	d5 = base.B2i32(bs <= 0)
	if bs <= 0 {
		aA = d4
		aB = d3
		ai = d5
		bk = bs
		aC = an
		aD = ao
		aj = D
		goto f
	}
	ac = d4
	am = d3
	dZ = d5
	aG = bs
	cn = an
	d0 = ao
	goto bq
bC:
	m.G0 = P + 48
	m.StepsLeft = b
	return aI
}
func Fn3125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, fu, fv, fw, fx, fy, g, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, aT, j, d, aU, o, cg, ch, ci, aV, cj, aW int32
	var V, p, ck, fN, fO, fP, fQ, fR, fS, fT, r, fU, cl, aX, cm, cn int32
	var aY, aZ, ak, c, h, s, fV, u, v, co, cp, al, a0, fW, a1, a2 int32
	var a3, fX, am, fY, cq, a4, cr, cs, a5, fZ, ct, f0, a6, an, f1, ao int32
	var cu, f2, cv, a7, cw, f3, f4, f5, ap, f6, a8, a9, aq, ba, f7, w int32
	var ar, bb, f8, cx, bc, cy, cz, cA, f9, cB, cC, as, cD, cE, cF, cG int32
	var ga, cH, cI, cJ, gb, gc, cK, cL, cM, cN, cO, cP, bd, at, cQ, gd int32
	var cR, au, ge, gf, cS, cT, be, gg, bf, bg, bh, bi, bj, W, X, Y int32
	var Z, cU, cV, gh, gi, av, bk, bl, bm, bn, bo, gj, cW, cX, gk, gl int32
	var q, cY, cZ, c0, aw, aa, gm, bp, c1, gn, c2, c3, bq, br, c4, c5 int32
	var c6, c7, bs, gp, c8, c9, ax, da, db, dc, dd, gq, de, df, dg, gr int32
	var gs, dh, di, dj, dk, dl, dm, bt, bu, dn, do, dp, dq, gt, dr, bv int32
	var bw, bx, by, gu, gv, gw, k, bz, n, bA, bB, ds, ay, gx, dt, bC int32
	var du, bD, dv, dw, gy, dx, bE, bF, gz, dy, dz, gA, bG, dA, bH, O int32
	var P, Q, az, gB, dB, gC, gD, gE, gF, gG, dC, gH, gI, R, dD, gJ int32
	var gK, gL, gM, gN, gO, gP, aA, gQ, aB, gR, gS, gT, ab, gU, dE, gV int32
	var gW, ac, gX, bI, bJ, gY, dF, gZ, g0, dG, dH, g1, g2, g3, bK, bL int32
	var bM, g4, g5, g6, g7, g8, g9, dI, ha, hb, hc, dJ, dK, hd, x, he int32
	var hf, hg, hh, hi, hj, hk, dL, hl, hm, e, dM, hn, ho, bN, hp, hq int32
	var hr, hs, ht, hu, hv, hw, dN, hx, dO, hy, bO, hz, dP, hA, hB, hC int32
	var hD, hE, hF, hG, dQ, hH, hI, hJ, dR, hK, aC, hL, dS, hM, aD, aE int32
	var aF, aG, hN, hO, hP, hQ, ad, dT, dU, ae, dV, bP, dW, dX, bQ, dY int32
	var hR, dZ, d0, bR, d1, d2, d3, bS, bT, aH, hS, d4, hT, bU, bV, bW int32
	var bX, d5, d6, hU, d7, d8, bY, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, bZ, ek, el, em, en, eo, ep, eq, b0, hV, af, aI, f, ag int32
	var aJ, t, er, S, b1, ah, aK, aL, aM, aN, aO, hW, hX, T, hY, U int32
	var hZ, h0, h1, h2, h3, aP, h4, h5, h6, h7, ai, es, et, eu, h8, h9 int32
	var ia, ib, ic, id, ie, ev, ig, ih, ew, ex, ii, b2, b3, ij, ey, ez int32
	var eA, eB, ik, il, b4, eC, b5, b6, b7, eD, eE, b8, im, eF, in, io int32
	var ip, iq, ir, is, it, iu, aQ, iv, iw, ix, eG, iy, aR, iz, eH, eI int32
	var aj, eJ, b9, eK, eL, ca, eM, eN, eO, eP, cb, cc, eQ, eR, eS, eT int32
	var iA, eU, eV, aS, eW, eX, eY, eZ, iB, e0, e1, e2, iC, iD, e3, e4 int32
	var e5, e6, e7, cd, e8, e9, iE, iF, fa, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, ce, iO, iP, iQ, iR, iS, iT, iU, fb, iV, fc, iW, cf, iX, fd int32
	var iY, iZ, i0, i1, i2, i3, i4, fe, i5, i6, i7, i8, i9, ja, jb, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, jc, jd int32
	var je, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var jf, jg, jh, ji, jj, jk, i, jl, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB int64
	l = 0
	fu = m.G1
	if fu == 2 {
		goto n
	}
	aT = l0
	j = l1
	d = l2
	aU = l3
	o = l4
	cg = l
	ch = l
	ci = l
	aV = l
	cj = l
	aW = l
	V = l
	p = l
	ck = l
o:
	fN = m.G1
	if fN == 2 {
		goto p
	}
	r = l
q:
	fU = m.G1
	if fU == 0 {
		goto r
	}
	aY = aU
	aZ = cg
	ak = ch
	c = ci
	h = cj
	s = ck
s:
	fV = m.G1
	if fV == 0 {
		goto t
	}
	av = aT
	bk = aY
	bl = aZ
	bm = ak
	bn = aV
	bo = aW
u:
	gj = m.G1
	cW = 0
	if base.B2i32(gj == cW)|base.B2i32(r == cW) != 0 {
		goto v
	}
w:
	gl = m.G1
	if gl == 0 {
		goto x
	}
	q = av
	cY = bk
	cZ = bl
	c0 = bm
	aw = bn
	aa = bo
y:
	gm = m.G1
	if gm == 0 {
		goto z
	}
	k = cY
	bz = cZ
	n = c0
	bA = aw
	bB = h
	ds = aa
	ay = V
A:
	gx = m.G1
	if gx == 0 {
		goto B
	}
	bH = bz
	O = bA
	P = bB
	Q = ds
	az = ay
C:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
	x = bH
E:
	he = m.G1
	if he == 0 {
		goto F
	}
G:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
	aC = az
I:
	hL = m.G1
	if hL == 0 {
		goto J
	}
	aD = q
	aE = d
	aF = x
	aG = aC
K:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(r == 3) != 0 {
		goto L
	}
M:
	hP = m.G1
	if hP != 0 {
		goto N
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aF))) = hQ
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ad == 0 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, _consts[8]))
	if dT != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn6053(m, ad)
	a = m.M
	b = m.StepsLeft
b:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dZ = ad
	d0 = hR
P:
	bR = dZ
	d1 = aE
	d2 = aF
	d3 = O
	bS = P
	bT = aG
	aH = d0
Q:
	hS = m.G1
	if hS != 0 {
		goto R
	}
	d4 = n + 24
	hT = *(*int32)(unsafe.Add(a, uint32(j)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*uint8)(unsafe.Add(a, uint32(k+12))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(k+4))) = hT
	bV = 8
	*(*int32)(unsafe.Add(a, uint32(k+bV))) = bU
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	bX = base.B2i32(bW == bV)
	if bW == bV {
		goto S
	}
	d5 = bW
T:
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if bX == 0 {
		ff = bR
		fg = j
		fh = d4
		fi = k
		fj = o
		fk = bX
		fl = n
		fm = c
		fn = bU
		fo = bS
		fp = aH
		fq = bT
		fr = r
		fs = p
		ft = s
		goto U
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+96))))
	hU = base.B2i32(d6&2 == 0)
	if d6&2 == 0 {
		bY = hU
		goto g
	}
	d7 = n + 100
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if d8 != 0 {
		bY = d8
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2
	bY = n + 108
g:
	d9 = bY
	ea = d4
	eb = bX
	ec = bU
	ed = 1
V:
	ee = d9
	ef = j
	eg = ea
	eh = o
	ei = eb
	ej = n
	bZ = c
	ek = ec
	el = bS
	em = aH
	en = bT
	eo = r
	ep = p
	eq = s
	b0 = ed
W:
	hV = m.G1
	if hV == 0 {
		goto X
	}
	af = ee
	aI = ef
	f = eg
	ag = b0
	aJ = eh
	t = ei
	er = ej
	S = bZ
	b1 = ek
	ah = el
	aK = em
	aL = en
	aM = eo
	aN = ep
	aO = eq
Y:
	hW = m.G1
	if hW == 0 {
		goto Z
	}
	T = er
aa:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(aM == 4) != 0 {
		goto ab
	}
	aR = b1
ac:
	iz = m.G1
	if iz == 0 {
		goto ad
	}
ae:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(aM == 5) != 0 {
		goto af
	}
ag:
	jb = m.G1
	if jb == 0 {
		goto ah
	}
	ff = af
	fg = aI
	fh = f
	fi = ag
	fj = aJ
	fk = t
	fl = T
	fm = S
	fn = aR
	fo = ah
	fp = aK
	fq = aL
	fr = aM
	fs = aN
	ft = aO
U:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(fr == 6) != 0 {
		goto ai
	}
aj:
	je = m.G1
	if je == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 56
	fy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(g)))
	fA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fI = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	fK = *(*int32)(unsafe.Add(a, uint32(g)+48))
	fL = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = fz
	j = fM
	d = fA
	aU = fB
	o = fC
	cg = fF
	ch = fG
	ci = fH
	aV = fI
	cj = fJ
	aW = fK
	V = fE
	p = fD
	ck = fL
	goto o
a:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = N
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = L
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 56
	m.StepsLeft = b
	return 0
p:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	r = fT
	goto q
r:
	cl = m.G0
	aX = cl + -64
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+60)) = aU
	cm = d + 8
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aY = base.B2i32(cn <= 0)
	aZ = cl
	ak = cn
	c = aX
	h = cm
	s = j + 24
	goto s
t:
	if aY != 0 {
		W = aZ
		X = ak
		Y = aV
		Z = aW
		goto c
	}
	u = d + 12
	v = d + 4
	co = d + 16
	cp = ak
	al = l
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	fW = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = fW
	a3 = cp
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = base.I32_rem_s(a2, a0)
	am = a1 + fX<<4
	fY = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(fY-5) < 2 {
		goto an
	}
	jo = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 5
	jp = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jp
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jo
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	fZ = base.B2i32(a5 <= 0)
	if a5 <= 0 {
		a8 = fZ
		a9 = a3
		aq = a0
		ba = a1
		goto h
	}
	ct = a5
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	f1 = base.I32_rem_s(a6, an)
	ao = f0 + f1<<4
	cu = *(*int32)(unsafe.Add(a, uint32(ao)))
	f2 = base.B2i32(cu != 5)
	if cu != 5 {
		a8 = a6
		a9 = ao
		aq = an
		ba = f2
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if cv == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 5
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = f5
aq:
	f6 = base.B2i32(0 < ap)
	if 0 < ap {
		ct = ap
		goto ao
	}
	a8 = f6
	a9 = ao
	aq = an
	ba = cv
h:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f7 != 7 {
		bf = a8
		bg = aq
		bh = ba
		bi = al
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if ar != 0 {
		goto ar
	}
	bb = 8
as:
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	f8 = base.B2i32(ar == 0)
	if ar == 0 {
		q = aT
		cY = f8
		cZ = bb
		c0 = a9
		aw = aq
		aa = w
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc <= cy {
		goto at
	}
	cO = bc
	cP = cx
	bd = cy
au:
	*(*int32)(unsafe.Add(a, uint32(h))) = bd + 1
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	cQ = bd + at
	gd = base.I32_rem_s(cQ, cO)
	cR = cP + gd<<4
	js = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(cR))) = jt
	if al != 0 {
		goto av
	}
	au = w
aw:
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	cS = ge + gf<<4
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	be = base.B2i32(cT != 7)
	if cT != 7 {
		bf = be
		bg = at
		bh = w
		bi = au
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cS+8)))
	if au == gg {
		W = be
		X = cQ
		Y = at
		Z = w
		goto c
	}
	bf = be
	bg = at
	bh = w
	bi = au
i:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < bj {
		cp = bj
		al = bi
		goto al
	}
	W = bf
	X = bj
	Y = bg
	Z = bh
c:
	cU = 0
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j+29))))
	gh = base.B2i32(cV != 1)
	if cV != 1 {
		ee = gh
		ef = j
		eg = d
		eh = o
		ei = W
		ej = X
		bZ = c
		ek = Y
		el = h
		em = Z
		en = V
		eo = r
		ep = p
		eq = s
		b0 = cU
		goto W
	}
	gi = *(*int32)(unsafe.Add(a, _consts[48]))
	av = gi
	bk = cU
	bl = W
	bm = X
	bn = Y
	bo = Z
	goto u
an:
	cq = 1
	a4 = a3 - cq
	cr = 0
	cs = base.B2i32(a4 == cr)
	if cs == cr {
		a2 = a2 + cq
		a3 = a4
		goto am
	}
	W = cs
	X = a4
	Y = a0
	Z = a1
	goto c
ap:
	a7 = 1
	cw = ct - a7
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	f3 = base.I32_rem_s(a6+a7, an)
	*(*int32)(unsafe.Add(a, uint32(v))) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = f4 + a7
	ap = cw
	goto aq
ar:
	bb = ar
	goto as
at:
	m.StepsLeft = b - 1
	cz = Fn6055(m, cx, bc<<5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	f9 = *(*int32)(unsafe.Add(a, uint32(v)))
	cB = cA - f9
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if cB < cC {
		goto ax
	}
	cK = cz
	cL = cC
	cM = cA
ay:
	cN = cM << 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	cO = cN
	cP = cK
	bd = cL
	goto au
ax:
	as = cB
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = *(*int32)(unsafe.Add(a, uint32(v)))
	cF = 4
	cG = cD + (cE+as)<<(uint(cF)%32)
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	cH = cD + (cE-ga+as)<<(uint(cF)%32)
	jq = *(*int64)(unsafe.Add(a, uint32(cH)+8))
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = jr
	cI = as + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cI < cJ {
		as = cI
		goto az
	}
	gb = *(*int32)(unsafe.Add(a, uint32(u)))
	gc = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = gc
	cL = cJ
	cM = gb
	goto ay
av:
	au = al
	goto aw
v:
	cX = 0
	m.StepsLeft = b - 1
	Fn1016(m, av, 16857785, cX)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		y = av
		z = j
		A = d
		B = bk
		C = o
		D = bl
		E = bm
		F = c
		G = bn
		H = h
		I = bo
		J = V
		K = p
		L = s
		N = cX
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	c1 = base.B2i32(bp == 0)
	if bp == 0 {
		bv = c1
		bw = aw
		bx = h
		by = aa
		goto j
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	if gn != 0 {
		bv = c1
		bw = aw
		bx = h
		by = aa
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = d + 12
	bq = *(*int32)(unsafe.Add(a, uint32(c3)))
	br = d + 8
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	c5 = base.B2i32(c4 < bq)
	if c5 == 0 {
		goto aA
	}
	dm = bq
	bt = c2
	bu = c4
	dn = c5
	do = aa
aB:
	*(*int32)(unsafe.Add(a, uint32(br))) = bu + 1
	dp = 4
	dq = *(*int32)(unsafe.Add(a, uint32(d+dp)))
	gt = base.I32_rem_s(bu+dq, dm)
	dr = bt + gt<<(uint(dp)%32)
	jw = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(dr))) = jx
	bv = bt
	bw = dq
	bx = dn
	by = do
j:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gv = *(*int32)(unsafe.Add(a, uint32(gu+16)))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = gw
	bz = bv
	n = gv
	bA = bw
	bB = bx
	ds = by
	ay = base.B2i32(V == 0)
	goto A
aA:
	m.StepsLeft = b - 1
	c6 = Fn6055(m, c2, bq<<5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bs = d + 4
	gp = *(*int32)(unsafe.Add(a, uint32(bs)))
	c8 = c7 - gp
	c9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if c8 < c9 {
		goto aC
	}
	dh = c6
	di = c9
	dj = c7
aD:
	dk = d + 12
	dl = dj << 1
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	dm = dl
	bt = dh
	bu = di
	dn = dk
	do = bs
	goto aB
aC:
	ax = c8
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	db = *(*int32)(unsafe.Add(a, uint32(bs)))
	dc = 4
	dd = da + (db+ax)<<(uint(dc)%32)
	gq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	de = da + (db-gq+ax)<<(uint(dc)%32)
	ju = *(*int64)(unsafe.Add(a, uint32(de)+8))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(dd))) = jv
	df = ax + 1
	dg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if df < dg {
		ax = df
		goto aE
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d+12)))
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = gs
	di = dg
	dj = gr
	goto aD
B:
	if ay == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bC
	du = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = du
	bD = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if bD == bC {
		goto aG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bD+16)))
	gy = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	dx = dw
	bE = dw + 32
	bF = gy
aH:
	gz = *(*int32)(unsafe.Add(a, uint32(bE)))
	dy = base.B2i32(bF != gz)
	if dy == 0 {
		goto aI
	}
	bG = bC
	dA = dy
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bG
	bH = bG
	O = bF
	P = du
	Q = bE
	az = dA
	goto C
aF:
	dt = 4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dt
	bR = q
	d1 = d
	d2 = bz
	d3 = bA
	bS = bB
	bT = ay
	aH = dt
	goto Q
aG:
	dv = 0
	dx = dv
	bE = 32
	bF = dv
	goto aH
aI:
	dz = dx + 36
	gA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bG = gA
	dA = dz
	goto aJ
D:
	dB = 0
	gC = m.G1
	if gC == 2 {
		goto aK
	}
	R = 6168
	dD = dB
aL:
	gJ = m.G1
	if gJ == 2 {
		goto aM
	}
	aA = dB
aN:
	gQ = m.G1
	if gQ != 0 {
		goto aO
	}
	aB = base.B2i32(R < 0)
aP:
	gR = m.G1
	if gR == 0 {
		goto aQ
	}
	ab = aB
aR:
	gU = m.G1
	dE = 0
	if base.B2i32(gU == dE)|base.B2i32(aA == dE) != 0 {
		goto aS
	}
	ac = R
aT:
	gX = m.G1
	if gX == 0 {
		goto aU
	}
	bI = ac
	bJ = ab
aV:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(aA == 1) != 0 {
		goto aW
	}
aX:
	g0 = m.G1
	if g0 == 0 {
		goto aY
	}
	dG = bI
	dH = bJ
aZ:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aA == 2) != 0 {
		goto a0
	}
a1:
	g3 = m.G1
	if g3 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dK = 1
	hd = m.G1
	if hd == dK {
		y = q
		z = j
		A = d
		B = k
		C = o
		D = bH
		E = n
		F = c
		G = O
		H = P
		I = Q
		J = az
		K = p
		L = s
		N = dK
		goto a
	}
	x = dJ
	goto E
aK:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 8
	gG = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(dC)))
	gI = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	R = gH
	dD = gI
	goto aL
d:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = bM
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = bK
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = bL
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 8
	dJ = 0
	goto k
aM:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	aA = gP
	goto aN
aO:
	aB = dD
	goto aP
aQ:
	if aB != 0 {
		bI = R
		bJ = aB
		goto aV
	}
	gS = *(*int32)(unsafe.Add(a, _consts[8]))
	gT = *(*int32)(unsafe.Add(a, uint32(gS+552)))
	ab = gT
	goto aR
aS:
	m.StepsLeft = b - 1
	gV = Fn1430(m, ab, R)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bK = R
		bL = ab
		bM = 0
		goto d
	}
	ac = gV
	goto aT
aU:
	if ac == 0 {
		dG = ac
		dH = ab
		goto aZ
	}
	dJ = ac
	goto k
aW:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gZ = m.G1
	if gZ == dF {
		bK = bI
		bL = bJ
		bM = dF
		goto d
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		bK = dG
		bL = dH
		bM = 2
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	goto G
H:
	hg = m.G1
	if hg == 2 {
		goto a3
	}
	e = x
	dM = 0
a4:
	hn = m.G0
	ho = m.G1
	if ho != 0 {
		goto a5
	}
	bN = hn
a6:
	hp = m.G1
	hq = m.G1
	if hq == 2 {
		goto a7
	}
	dN = 0
a8:
	if base.B2i32(hp == 0)|base.B2i32(dN == 0) != 0 {
		goto a9
	}
	dP = e
ba:
	hA = m.G1
	if hA == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hK = m.G1
	if hK == 1 {
		y = q
		z = j
		A = d
		B = k
		C = o
		D = x
		E = n
		F = c
		G = O
		H = P
		I = Q
		J = az
		K = p
		L = s
		N = 2
		goto a
	}
	aC = dR
	goto I
bc:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = e
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = bN
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 8
	dR = 0
	goto l
a3:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 8
	hk = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(dL)))
	hm = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	e = hl
	dM = hm
	goto a4
a5:
	bN = dM
	goto a6
a7:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	dN = hw
	goto a8
a9:
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	switch hx {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	case 3:
		goto bf
	}
	m.StepsLeft = b - 1
	Fn5941(m, 16912567, 16864219, 108, 16825460)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hz = m.G1
	if hz == 1 {
		goto bc
	}
	dP = bO
	goto ba
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = e
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 6152
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[53])) = e
	m.StepsLeft = b - 1
	Fn6071(m, e)
	a = m.M
	b = m.StepsLeft
	bO = -1
	goto e
bf:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = 2
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	bO = hy
	goto e
be:
	m.StepsLeft = b - 1
	Fn6072(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = 2
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = dO
	bO = dO
	goto e
bb:
	m.G0 = bN
	dR = dP
	goto l
J:
	if aC != 0 {
		af = q
		aI = j
		f = d
		ag = k
		aJ = o
		t = x
		er = n
		S = c
		b1 = O
		ah = P
		aK = Q
		aL = aC
		aM = r
		aN = p
		aO = s
		goto Y
	}
	dS = q + 12
	*(*int32)(unsafe.Add(a, uint32(dS))) = c + 8
	hM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aD = hM
	aE = c + 60
	aF = dS
	aG = c + 36
	goto K
L:
	m.StepsLeft = b - 1
	Fn3130(m, aD, o, aE, aG)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		y = aD
		z = j
		A = aE
		B = k
		C = o
		D = aF
		E = n
		F = c
		G = O
		H = P
		I = Q
		J = aG
		K = p
		L = s
		N = 3
		goto a
	}
	goto M
N:
	dZ = aD
	d0 = Q
	goto P
O:
	dU = *(*int32)(unsafe.Add(a, uint32(dT+552)))
	m.StepsLeft = b - 1
	ae = Fn6057(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, ad)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto b
	}
	dV = dU + 4
	bP = *(*int32)(unsafe.Add(a, uint32(dV)))
	if uint32(bP) < uint32(ae) {
		goto bg
	}
	dW = ae
bh:
	*(*int32)(unsafe.Add(a, uint32(dV))) = bP - dW
	dX = dU + 632
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if uint32(bQ) < uint32(ae) {
		goto bi
	}
	dY = ae
bj:
	*(*int32)(unsafe.Add(a, uint32(dX))) = bQ - dY
	goto b
bg:
	dW = bP
	goto bh
bi:
	dY = bQ
	goto bj
R:
	d9 = bR
	ea = d1
	eb = d2
	ec = d3
	ed = k
	goto V
S:
	d5 = aH
	goto T
X:
	m.G0 = bZ - -64
	m.StepsLeft = b
	return b0
Z:
	hX = *(*int32)(unsafe.Add(a, uint32(S)+32))
	T = hX
	goto aa
ab:
	U = 0
	hZ = m.G1
	if hZ == 2 {
		goto bk
	}
	ai = T
	es = U
	et = U
	eu = U
bl:
	h8 = m.G1
	if h8 == 2 {
		goto bm
	}
	ev = U
bn:
	ig = m.G1
	ih = m.G1
	if ih != 0 {
		goto bo
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	ex = ew + 16
	ii = *(*int32)(unsafe.Add(a, uint32(ex)))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(ex))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if b3 == b2 {
		goto bp
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	ey = *(*int32)(unsafe.Add(a, uint32(b3+16)))
	ez = ey
	eA = ij
	eB = ey + 32
bq:
	ik = *(*int32)(unsafe.Add(a, uint32(eB)))
	if ik == eA {
		goto br
	}
	b4 = b2
bs:
	eC = *(*int32)(unsafe.Add(a, uint32(ew+20)))
	b5 = eC
	b6 = ii
	b7 = b4
	eD = base.B2i32(b4 == eC)
bt:
	if eD != 0 {
		goto bu
	}
	eE = 1
bv:
	b8 = 0
	im = m.G1
	if base.B2i32(im == b8)|base.B2i32(ev == b8) != 0 {
		goto bw
	}
	eF = b8
bx:
	if eF != 0 {
		goto by
	}
bz:
	io = m.G1
	if io == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iy = m.G1
	if iy == 1 {
		y = af
		z = aI
		A = f
		B = ag
		C = aJ
		D = t
		E = T
		F = S
		G = b1
		H = ah
		I = aK
		J = aL
		K = aN
		L = aO
		N = 4
		goto a
	}
	aR = eG
	goto ac
bk:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 16
	h3 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	ai = h4
	es = h5
	et = h7
	eu = h6
	goto bl
bB:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = 0
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ai
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = b6
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 16
	eG = 0
	goto m
bm:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ev = ie
	goto bn
bo:
	b5 = es
	b6 = et
	b7 = eu
	eD = U
	goto bt
bp:
	ez = 0
	eA = U
	eB = 32
	goto bq
br:
	il = *(*int32)(unsafe.Add(a, uint32(ez+36)))
	b4 = il
	goto bs
bu:
	eE = ig
	goto bv
bw:
	eF = eE
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5346(m, ai, b5, b7)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto bB
	}
	goto bz
bA:
	eG = b6
	goto m
ad:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = ah
	if t == 0 {
		goto f
	}
	eH = *(*int32)(unsafe.Add(a, _consts[8]))
	if eH != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn6053(m, t)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	eN = S + 40
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	eP = f + 12
	cb = *(*int32)(unsafe.Add(a, uint32(eP)))
	cc = f + 8
	eQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cb <= eQ {
		goto bD
	}
	e7 = cb
	cd = eQ
	e8 = eO
bE:
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd + 1
	e9 = 4
	iE = *(*int32)(unsafe.Add(a, uint32(f+e9)))
	iF = base.I32_rem_s(cd+iE, e7)
	fa = e8 + iF<<(uint(e9)%32)
	jA = *(*int64)(unsafe.Add(a, uint32(eN)+8))
	*(*int64)(unsafe.Add(a, uint32(fa)+8)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(eN)))
	*(*int64)(unsafe.Add(a, uint32(fa))) = jB
	goto ae
bC:
	eI = *(*int32)(unsafe.Add(a, uint32(eH+552)))
	m.StepsLeft = b - 1
	aj = Fn6057(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, t)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto f
	}
	eJ = eI + 4
	b9 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if uint32(b9) < uint32(aj) {
		goto bF
	}
	eK = aj
bG:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b9 - eK
	eL = eI + 632
	ca = *(*int32)(unsafe.Add(a, uint32(eL)))
	if uint32(ca) < uint32(aj) {
		goto bH
	}
	eM = aj
bI:
	*(*int32)(unsafe.Add(a, uint32(eL))) = ca - eM
	goto f
bF:
	eK = b9
	goto bG
bH:
	eM = ca
	goto bI
bD:
	m.StepsLeft = b - 1
	eR = Fn6055(m, eO, cb<<5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(eP)))
	eT = f + 4
	iA = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = eS - iA
	eV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if eU < eV {
		goto bJ
	}
	e3 = eV
	e4 = eR
	e5 = eS
bK:
	e6 = e5 << 1
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e6
	e7 = e6
	cd = e3
	e8 = e4
	goto bE
bJ:
	aS = eU
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	eX = *(*int32)(unsafe.Add(a, uint32(eT)))
	eY = 4
	eZ = eW + (aS+eX)<<(uint(eY)%32)
	iB = *(*int32)(unsafe.Add(a, uint32(f+12)))
	e0 = eW + (aS+(eX-iB))<<(uint(eY)%32)
	jy = *(*int64)(unsafe.Add(a, uint32(e0)+8))
	*(*int64)(unsafe.Add(a, uint32(eZ)+8)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(e0)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = jz
	e1 = aS + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if e1 < e2 {
		aS = e1
		goto bL
	}
	iC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	iD = *(*int32)(unsafe.Add(a, uint32(f)))
	e3 = e2
	e4 = iD
	e5 = iC
	goto bK
af:
	iH = m.G1
	if iH == 2 {
		goto bM
	}
	ce = af
bN:
	iO = m.G1
	if iO == 2 {
		goto bO
	}
	fb = 0
bP:
	iV = m.G1
	if iV == 0 {
		goto bQ
	}
	cf = ce
bR:
	iX = m.G1
	fd = 0
	if base.B2i32(iX == fd)|base.B2i32(fb == fd) != 0 {
		goto bS
	}
bT:
	iZ = m.G1
	if iZ == 0 {
		goto bU
	}
bV:
	ja = m.G1
	if ja == 1 {
		y = af
		z = aI
		A = f
		B = ag
		C = aJ
		D = t
		E = T
		F = S
		G = aR
		H = ah
		I = aK
		J = aL
		K = aN
		L = aO
		N = 5
		goto a
	}
	goto ag
bM:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	ce = iN
	goto bN
bW:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = 0
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	fe = 4
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + fe
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = cf
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + fe
	goto bV
bO:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	fb = iU
	goto bP
bQ:
	fc = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	*(*int32)(unsafe.Add(a, uint32(fc+16))) = aR
	iW = *(*int32)(unsafe.Add(a, uint32(fc+8)))
	cf = iW
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5859(m, cf)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		goto bW
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn1035(m, 16846216, 0)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		y = ff
		z = fg
		A = fh
		B = fi
		C = fj
		D = fk
		E = fl
		F = fm
		G = fn
		H = fo
		I = fp
		J = fq
		K = fs
		L = ft
		N = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, f6, f7, f8, f9, ga, F, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, c, D, dD, aj, af, P, bc, dE, X int32
	var Y, Q, Z, aF, aa, R, ab, gs, gt, gu, gv, gw, gx, gy, f, gz int32
	var dF, dG, ch, E, gA, dH, dI, aG, gB, gC, gD, gE, gF, aH, gG, gH int32
	var gI, gJ, gK, aI, dJ, dK, dL, dM, gL, gM, gN, gO, gP, gQ, gR, bd int32
	var gS, dN, gT, gU, gV, aJ, aK, be, bf, gW, dO, gX, dP, gY, gZ, ci int32
	var g0, aL, g1, g2, dQ, g3, aM, g4, bg, cj, g5, dR, g6, g7, ck, g8 int32
	var g9, cl, cm, cn, co, ha, hb, hc, hd, he, hf, aN, hg, hh, hi, cp int32
	var hj, aO, hk, hl, dS, hm, d, hn, dT, ho, hp, hq, hr, hs, dU, ht int32
	var hu, bh, dV, hv, bi, hw, hx, hy, hz, hA, hB, hC, hD, dW, hE, hF int32
	var cq, hG, dX, hH, hI, cr, hJ, hK, hL, hM, hN, hO, dY, hP, hQ, hR int32
	var dZ, hS, e, hT, hU, aP, hV, ak, d0, hW, hX, aQ, d1, cs, bj, bk int32
	var hY, hZ, h0, h1, h2, h3, d2, h4, h5, ct, bl, h6, h7, h8, h9, ia int32
	var ib, ic, cu, id, d3, ie, ig, cv, ih, ii, d4, ij, d5, d6, ik, il int32
	var im, in, io, ip, d7, iq, ir, is, it, iu, iv, iw, d8, aR, d9, ix int32
	var ea, iy, eb, ec, aS, cw, cx, cy, cz, cA, iz, ed, ag, bm, bn, ee int32
	var L, aT, bo, S, T, bp, U, iA, ef, iB, eg, iC, eh, aU, al, cB int32
	var aV, cC, bq, ei, cD, aW, ej, ek, el, iD, iE, br, cE, cF, em, en int32
	var cG, eo, ep, cH, iF, cI, eq, er, iG, aX, bs, bt, bu, bv, ad, V int32
	var bw, ah, am, aY, iH, bx, iI, es, iJ, et, eu, iK, ev, iL, cJ, iM int32
	var ew, ex, iN, ey, iO, cK, ez, eA, iP, by, an, ao, ap, aZ, aq, iQ int32
	var iR, iS, ar, iT, iU, bz, iV, iW, iX, iY, iZ, i0, i1, i2, a0, i3 int32
	var i4, i5, i6, i7, i8, i9, eB, ja, jb, eC, jc, jd, je, jf, jg, jh int32
	var ji, eD, jj, jk, jl, jm, jn, jo, jp, eE, eF, jq, eG, jr, cL, js int32
	var eH, jt, ju, jv, eI, eJ, eK, a1, bA, bB, cM, bC, cN, as, bD, a2 int32
	var jw, eL, jx, eM, jy, cO, at, eN, eO, cP, eP, cQ, cR, cS, jz, eQ int32
	var eR, eS, eT, eU, eV, eW, au, av, aw, ax, g, z, ay, h, A, B int32
	var C, jA, eX, jB, bE, eY, jC, bF, eZ, jD, cT, e0, jE, bG, bH, K int32
	var I, J, jF, bI, jG, e1, jH, jI, jJ, jK, jL, cU, jM, jN, jO, cV int32
	var a3, cW, jP, jQ, jR, jS, jT, jU, jV, cX, jW, jX, bJ, jY, e2, e3 int32
	var jZ, j0, bK, j1, j2, cY, j3, j4, e4, j5, e5, j6, e6, e7, e8, j7 int32
	var j8, j9, ka, kb, kc, cZ, kd, ke, kf, e9, kg, fa, fb, fc, kh, bL int32
	var ki, kj, kk, bM, kl, bN, km, c0, kn, bO, c1, ko, fd, kp, kq, kr int32
	var ks, kt, c2, ku, kv, kw, c3, a4, c4, kx, ky, kz, kA, kB, kC, kD int32
	var c5, kE, kF, bP, kG, fe, ff, kH, kI, bQ, kJ, kK, c6, kL, kM, fg int32
	var kN, fh, kO, fi, fj, fk, kP, kQ, kR, kS, kT, kU, c7, kV, kW, kX int32
	var fl, kY, fm, c8, W, kZ, fn, k0, k1, fo, k2, k3, bR, k4, k5, c9 int32
	var a5, k6, k7, k8, fp, k9, la, da, lb, N, bS, lc, fq, ld, le, fr int32
	var lf, lg, bT, lh, li, lj, lk, ll, lm, fs, ln, lo, a6, a7, lp, lq int32
	var lr, ls, lt, lu, lv, db, lw, ft, lx, fu, fv, ly, lz, dc, lA, bU int32
	var lB, lC, dd, lD, lE, fw, lF, fx, lG, fy, fz, fA, lH, lI, lJ, lK int32
	var lL, lM, fB, lN, lO, lP, de, lQ, df, lR, fC, lS, lT, lU, lV, lW int32
	var fD, lX, lY, bV, fE, lZ, l2, l3, l4, l5, l6, l7, fF, l8, l9, fG int32
	var a8, ma, mb, dg, fH, mc, dh, fI, di, md, fJ, me, mf, dj, mg, mh int32
	var mi, mj, mk, ml, mm, fK, mn, mo, mp, fL, mq, bW, mr, bX, fM, ms int32
	var mt, mu, mv, mw, az, mx, my, mz, mA, mB, mC, a9, dk, bY, dl, fN int32
	var fO, mD, mE, mF, mG, mH, mI, mJ, dm, mK, mL, aA, bZ, b0, dn, mM int32
	var fP, fQ, mN, mO, do, mP, mQ, dp, mR, mS, fR, mT, fS, mU, fT, fU int32
	var fV, mV, mW, mX, mY, mZ, m0, aB, m1, m2, m3, fW, m4, O, m5, fX int32
	var m6, m7, dq, fY, m8, fZ, b1, ac, b2, ai, m9, na, nb, ae, nc, ba int32
	var dr, nd, aC, aD, aE, ne, nf, ng, nh, ni, nj, nk, nl, ds, dt, du int32
	var dv, dw, bb, dx, dy, nm, nn, no, np, nq, nr, f0, ns, nt, dz, b3 int32
	var nu, nv, nw, nx, ny, nz, nA, dA, nB, f1, nC, nD, dB, nE, nF, f2 int32
	var nG, f3, f4, nH, nI, nJ, nK, nL, nM, f5, nN, nO, nP, nQ, nR, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, nS, nT, dC, nU int32
	var nV, nW, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, nX, nY, nZ, n0, n1, n2, G, n3, n4, n5 int32
	_, _, _, _ = ii, nf, nk, nF
	H = 0
	f6 = m.G1
	if f6 == 2 {
		goto G
	}
	c = l0
	D = l1
	dD = H
	aj = H
	af = H
	P = H
	bc = H
	dE = H
	X = H
	Y = H
	Q = H
	Z = H
	aF = H
	aa = H
	R = H
	ab = H
H:
	gs = m.G1
	if gs == 2 {
		goto I
	}
	f = H
J:
	gz = m.G1
	if gz == 0 {
		goto K
	}
	ch = dD
	E = dE
L:
	gA = m.G1
	dH = 0
	if base.B2i32(gA == dH)|base.B2i32(f == dH) != 0 {
		goto M
	}
	aO = ch
N:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	d = bc
P:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	e = aF
R:
	hT = m.G1
	if hT == 0 {
		goto S
	}
	aP = aO
T:
	hV = m.G1
	if hV == 0 {
		goto U
	}
	cs = aP
	bj = aj
	bk = af
V:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
X:
	iu = m.G1
	if iu == 0 {
		goto Y
	}
	aS = cs
	cw = X
	cx = Y
	cy = Z
	cz = aa
	cA = ab
Z:
	iz = m.G1
	if iz == 0 {
		goto aa
	}
	ed = cx
ab:
	ag = aS
	bm = bj
	bn = bk
	ee = P
	L = cw
	aT = ed
	bo = Q
	S = cy
	T = cz
	bp = R
	U = cA
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = m.G1
	if iA == 0 {
		goto ad
	}
	ad = bm
	V = bn
	bw = ee
	ah = aT
	am = bo
	aY = bp
ae:
	iH = m.G1
	if iH == 0 {
		goto af
	}
	bx = bw
ag:
	iI = m.G1
	if iI == 0 {
		goto ah
	}
	by = ag
	an = bx
	ao = L
	ap = am
	aZ = S
	aq = aY
ai:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(f == 4) != 0 {
		goto aj
	}
	ar = ad
ak:
	iT = m.G1
	if iT == 0 {
		goto al
	}
	bz = by
am:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(f == 5) != 0 {
		goto an
	}
ao:
	jp = m.G1
	if jp == 0 {
		goto ap
	}
	eI = bz
	eJ = T
	eK = U
aq:
	a1 = eI
	bA = ar
	bB = an
	cM = ao
	bC = ap
	cN = aZ
	as = eJ
	bD = aq
	a2 = eK
j:
	jw = m.G1
	if jw == 0 {
		goto ar
	}
	cO = a1
	at = bA
	eN = bB
	eO = cM
	cP = bC
	eP = cN
	cQ = as
	cR = bD
	cS = a2
as:
	jz = m.G1
	if jz == 0 {
		goto at
	}
	eU = eN
	eV = eO
	eW = eP
au:
	au = cO
	av = at
	aw = V
	ax = eU
	g = eV
	z = ah
	ay = cP
	h = eW
	A = cQ
	B = cR
	C = cS
b:
	jA = m.G1
	if jA == 0 {
		goto av
	}
	bG = au
	bH = av
	K = aw
	I = ax
	J = ay
aw:
	jF = m.G1
	if jF == 0 {
		goto ax
	}
	bI = bG
ay:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(f == 6) != 0 {
		goto az
	}
	fa = bI
aA:
	fb = fa
aB:
	fc = 7
	kh = m.G1
	if kh != 0 {
		goto aC
	}
	bL = base.B2i32(z&fc == fc)
aD:
	ki = m.G1
	if ki == 0 {
		goto aE
	}
	bO = bL
	c1 = bH
aF:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(f == 7) != 0 {
		goto aG
	}
	fm = bO
aH:
	c8 = fm
	W = c1
aI:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 8) != 0 {
		goto aJ
	}
	fo = c8
aK:
	k2 = m.G1
	if k2 == 0 {
		goto aL
	}
	bR = fo
aM:
	k4 = m.G1
	if k4 == 0 {
		goto aN
	}
	a5 = bR
aO:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 9) != 0 {
		goto aP
	}
aQ:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(f == 10) != 0 {
		goto aR
	}
	da = D
aS:
	lb = m.G1
	if lb == 0 {
		ds = da
		dt = a5
		du = W
		dv = K
		dw = I
		bb = d
		dx = z
		dy = J
		goto aT
	}
	N = da
	bS = a5
k:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(f == 11) != 0 {
		goto aU
	}
	fr = bS
aV:
	lf = m.G1
	if lf == 0 {
		goto aW
	}
	bT = fr
aX:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(f == 12) != 0 {
		goto aY
	}
	df = bT
aZ:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(f == 13) != 0 {
		goto a0
	}
	bW = df
a1:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(f == 14) != 0 {
		goto a2
	}
	O = d
a3:
	m5 = m.G1
	if m5 == 0 {
		goto a4
	}
	b1 = bW
	ac = W
	b2 = K
	ai = z
a5:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(f == 15) != 0 {
		goto a6
	}
	ae = J
a7:
	nc = m.G1
	if nc == 0 {
		goto a8
	}
	aC = b1
	aD = b2
	aE = I
a9:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(f == 16) != 0 {
		goto ba
	}
bb:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(f == 17) != 0 {
		goto bc
	}
bd:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(f == 18) != 0 {
		goto be
	}
bf:
	ds = N
	dt = aC
	du = ac
	dv = aD
	dw = aE
	bb = O
	dx = ai
	dy = ae
aT:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(f == 19) != 0 {
		goto bg
	}
bh:
	nR = m.G1
	if nR == 0 {
		goto bi
	}
	b4 = ds
	b5 = dt
	b6 = du
	b7 = dv
	b8 = dw
	b9 = bb
	ca = g
	cb = dx
	cc = dy
	cd = h
	ce = A
	cf = B
	cg = C
c:
	nS = m.G1
	if nS == 0 {
		goto bj
	}
	dC = c
bk:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(f == 20) != 0 {
		goto bl
	}
bm:
	nW = m.G1
	if nW == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + -64
	ga = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(F)))
	gc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(F)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(F)+28))
	gi = *(*int32)(unsafe.Add(a, uint32(F)+32))
	gj = *(*int32)(unsafe.Add(a, uint32(F)+36))
	gk = *(*int32)(unsafe.Add(a, uint32(F)+40))
	gl = *(*int32)(unsafe.Add(a, uint32(F)+44))
	gm = *(*int32)(unsafe.Add(a, uint32(F)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(F)+52))
	gp = *(*int32)(unsafe.Add(a, uint32(F)+56))
	gq = *(*int32)(unsafe.Add(a, uint32(F)+60))
	gr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = gb
	D = gr
	dD = gc
	aj = gd
	af = ge
	P = gf
	bc = gh
	dE = gg
	X = gi
	Y = gj
	Q = gk
	Z = gl
	aF = gm
	aa = gn
	R = gp
	ab = gq
	goto H
a:
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = y
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 4
	n2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = x
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - -64
	m.StepsLeft = b
	return 0
I:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	f = gy
	goto J
K:
	dF = m.G0
	dG = dF - 16
	m.G0 = dG
	ch = dF
	E = dG
	goto L
M:
	dI = 2
	aG = 0
	gB = m.G1
	if gB == dI {
		goto bo
	}
	aI = dI
	dJ = aG
	dK = aG
	dL = aG
	dM = aG
bp:
	gL = m.G1
	if gL == 2 {
		goto bq
	}
	bd = aG
br:
	gS = m.G1
	if gS == 0 {
		goto bs
	}
	aJ = dJ
	aK = dK
	be = dL
	bf = dM
bt:
	gW = m.G1
	if aJ != 0 {
		goto bu
	}
	dO = 1
bv:
	if dO != 0 {
		goto bw
	}
	aL = aI
bx:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bd == 1) != 0 {
		goto by
	}
	aM = aJ
bz:
	g4 = m.G1
	if g4 == 0 {
		goto bA
	}
	bg = aL
	cj = aK
bB:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bd == 2) != 0 {
		goto bC
	}
	ck = bg
bD:
	g8 = m.G1
	if g8 == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hj = m.G1
	if hj == 1 {
		i = c
		j = D
		k = ch
		l = aj
		n = af
		o = P
		p = bc
		q = X
		r = Y
		s = Q
		t = Z
		u = aF
		v = aa
		w = R
		x = ab
		y = 0
		goto a
	}
	aO = cp
	goto N
bo:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 20
	gF = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aH)))
	gH = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = gG
	dJ = gK
	dK = gH
	dL = gI
	dM = gJ
	goto bp
e:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = co
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cl
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = bf
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 20
	cp = 0
	goto d
bq:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bd = gR
	goto br
bs:
	dN = aI + 13
	m.StepsLeft = b - 1
	gT = Fn1448(m, dN)
	a = m.M
	b = m.StepsLeft
	gU = *(*int32)(unsafe.Add(a, _consts[6]))
	gV = *(*int32)(unsafe.Add(a, _consts[46]))
	aJ = base.B2i32(gT == 0)
	aK = dN
	be = gU
	bf = gV
	goto bt
bu:
	dO = gW
	goto bv
bw:
	gX = m.G1
	dP = 0
	if base.B2i32(gX == dP)|base.B2i32(bd == dP) != 0 {
		goto bF
	}
	ci = aI
bG:
	g0 = m.G1
	if g0 == 0 {
		goto bH
	}
	aL = ci
	goto bx
bF:
	m.StepsLeft = b - 1
	gY = Fn1440(m, be, bf, 5, aK)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		cl = aI
		cm = aJ
		cn = aK
		co = 0
		goto e
	}
	ci = gY
	goto bG
bH:
	cp = ci
	goto d
by:
	m.StepsLeft = b - 1
	g2 = Fn1440(m, be, bf, 8197, 20)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	g3 = m.G1
	if g3 == dQ {
		cl = aL
		cm = aJ
		cn = aK
		co = dQ
		goto e
	}
	aM = g2
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(aM+16))) = aL
	bg = aL + 1
	cj = aM + 12
	goto bB
bC:
	dR = 1
	m.StepsLeft = b - 1
	g6 = Fn1544(m, bg, dR)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == dR {
		cl = bg
		cm = aM
		cn = cj
		co = 2
		goto e
	}
	ck = g6
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	g9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(g9)
	cp = aM
	goto d
O:
	m.StepsLeft = b - 1
	hl = Fn4020(m, aO, 16885964, 2)
	a = m.M
	b = m.StepsLeft
	dS = 1
	hm = m.G1
	if hm == dS {
		i = c
		j = D
		k = aO
		l = aj
		n = af
		o = P
		p = bc
		q = X
		r = Y
		s = Q
		t = Z
		u = aF
		v = aa
		w = R
		x = ab
		y = dS
		goto a
	}
	d = hl
	goto P
Q:
	dT = 0
	ho = m.G1
	if ho == 2 {
		goto bI
	}
	bh = c
	dV = dT
bJ:
	hv = m.G1
	if hv != 0 {
		goto bK
	}
	bi = 0
bL:
	hw = m.G1
	hx = m.G1
	if hx == 2 {
		goto bM
	}
	dW = dT
bN:
	if base.B2i32(hw == 0)|base.B2i32(dW == 0) != 0 {
		goto bO
	}
	cq = bh
bP:
	hG = m.G1
	if hG == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hS = m.G1
	if hS == 1 {
		i = c
		j = D
		k = aO
		l = aj
		n = af
		o = P
		p = d
		q = X
		r = Y
		s = Q
		t = Z
		u = aF
		v = aa
		w = R
		x = ab
		y = 2
		goto a
	}
	e = dZ
	goto R
bR:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bh
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = bi
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	dZ = 0
	goto l
bI:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 8
	hs = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(dU)))
	hu = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	bh = ht
	dV = hu
	goto bJ
bK:
	bi = dV
	goto bL
bM:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dW = hD
	goto bN
bO:
	m.StepsLeft = b - 1
	hE = Fn604(m, bh)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto bR
	}
	cq = hE
	goto bP
bQ:
	if cq < 0 {
		cr = bi
		goto m
	}
	dX = cq & 16777215
	hH = *(*int32)(unsafe.Add(a, _consts[17]))
	if hH <= dX {
		cr = bi
		goto m
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dX*12)+uint32(_consts[18])))
	cr = hI
m:
	dZ = cr
	goto l
S:
	hU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aP = base.B2i32(hU == 0)
	goto T
U:
	if aP != 0 {
		b4 = D
		b5 = aP
		b6 = aj
		b7 = af
		b8 = P
		b9 = d
		ca = X
		cb = Y
		cc = Q
		cd = Z
		ce = aa
		cf = R
		cg = ab
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ak == 0 {
		b4 = D
		b5 = aP
		b6 = ak
		b7 = af
		b8 = P
		b9 = d
		ca = X
		cb = Y
		cc = Q
		cd = Z
		ce = aa
		cf = R
		cg = ab
		goto c
	}
	d0 = ak + 12
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if hW&32 != 0 {
		goto bS
	}
	aQ = d0
bT:
	d1 = base.B2i32(aQ == 0)
	if aQ == 0 {
		b4 = D
		b5 = d1
		b6 = ak
		b7 = aQ
		b8 = P
		b9 = d
		ca = X
		cb = Y
		cc = Q
		cd = Z
		ce = aa
		cf = R
		cg = ab
		goto c
	}
	cs = d1
	bj = ak
	bk = aQ
	goto V
bS:
	hX = *(*int32)(unsafe.Add(a, uint32(d0)))
	aQ = hX
	goto bT
W:
	hZ = m.G1
	if hZ == 2 {
		goto bU
	}
	ct = d
	bl = c
bV:
	h6 = m.G1
	if h6 == 2 {
		goto bW
	}
	cu = 0
bX:
	id = m.G1
	d3 = 0
	if base.B2i32(id == d3)|base.B2i32(cu == d3) != 0 {
		goto bY
	}
	cv = bl
bZ:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(cu == 1) != 0 {
		goto b0
	}
n:
	it = m.G1
	if it == 1 {
		i = c
		j = D
		k = cs
		l = bj
		n = bk
		o = P
		p = d
		q = X
		r = Y
		s = Q
		t = Z
		u = e
		v = aa
		w = R
		x = ab
		y = 3
		goto a
	}
	goto X
bU:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	h5 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ct = h4
	bl = h5
	goto bV
o:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = d6
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ct
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = d5
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 8
	goto n
bW:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	cu = ic
	goto bX
bY:
	m.StepsLeft = b - 1
	ie = Fn604(m, bl)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		d5 = bl
		d6 = 0
		goto o
	}
	cv = ie
	goto bZ
b0:
	m.StepsLeft = b - 1
	ii = Fn626(m, ct, cv)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	ij = m.G1
	if ij == d4 {
		d5 = cv
		d6 = d4
		goto o
	}
	goto n
Y:
	iv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv+52)))
	d8 = 12
	aR = *(*int32)(unsafe.Add(a, uint32(c+d8)))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aR
	d9 = aR + d8
	ix = *(*int32)(unsafe.Add(a, uint32(aR)))
	ea = ix & 8192
	if ea != 0 {
		goto b1
	}
	eb = d9
b2:
	ec = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	aS = iw
	cw = eb
	cx = base.B2i32(4 <= ec)
	cy = ec
	cz = aR
	cA = ea
	goto Z
b1:
	iy = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = iy
	goto b2
aa:
	if cx != 0 {
		ed = aS
		goto ab
	}
	au = aS
	av = bj
	aw = bk
	ax = P
	g = cw
	z = aS
	ay = Q
	h = cy
	A = cz
	B = R
	C = cA
	goto b
ad:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	iB = base.B2i32(ef != 40)
	if ef != 40 {
		au = ag
		av = bm
		aw = bn
		ax = iB
		g = L
		z = aT
		ay = bo
		h = S
		A = T
		B = bp
		C = U
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	iC = base.B2i32(eg != 63)
	if eg != 63 {
		au = ag
		av = bm
		aw = bn
		ax = iC
		g = L
		z = aT
		ay = bo
		h = S
		A = T
		B = bp
		C = U
		goto b
	}
	eh = 2
	aU = S - eh
	al = L + eh
	cB = L + 3
	aV = aT
	cC = S - 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	ei = bq - 105
	switch ei {
	case 0:
		cD = 1
		goto f
	default:
	case 4:
		goto b4
	case 15:
		goto b5
	}
	el = base.B2i32(2 <= uint32(aU))
	if el == 0 {
		goto b6
	}
	iE = base.B2i32(bq != 45)
	if bq != 45 {
		aX = bq
		bs = aU
		bt = al
		bu = aV
		bv = iE
		goto g
	}
	br = cB
	cE = aV
	cF = cC
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	en = em - 105
	switch en {
	case 0:
		cG = -2
		goto h
	default:
	case 4:
		goto b8
	case 15:
		goto b9
	}
	aX = em
	bs = cF - 2
	bt = br
	bu = cE
	bv = en
g:
	ad = bs
	V = bt
	bw = base.B2i32(aX == 41)
	ah = bu
	am = aX
	aY = bv
	goto ae
p:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	aX = iG
	bs = 0
	bt = cI
	bu = eq
	bv = er
	goto g
ca:
	cI = ej
	eq = ek
	er = ei
	goto p
f:
	aW = 1
	ej = al + aW
	ek = aV | cD
	if aW < aU {
		aU = aU - aW
		al = ej
		cB = cB + aW
		aV = ek
		cC = cC - aW
		goto b3
	}
	goto ca
b4:
	cD = 4
	goto f
b5:
	cD = 2
	goto f
b6:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	aX = iD
	bs = 1
	bt = al
	bu = aV
	bv = el
	goto g
cb:
	cI = L + S
	eq = ep
	er = iF
	goto p
h:
	eo = 1
	ep = cG & cE
	cH = cF - eo
	iF = base.B2i32(2 < uint32(cH))
	if 2 < uint32(cH) {
		br = br + eo
		cE = ep
		cF = cH
		goto b7
	}
	goto cb
b8:
	cG = -5
	goto h
b9:
	cG = -3
	goto h
af:
	if bw != 0 {
		cO = ag
		at = ad
		eN = bw
		eO = L
		cP = am
		eP = S
		cQ = T
		cR = aY
		cS = U
		goto as
	}
	bx = base.B2i32(am != 58)
	goto ag
ah:
	if bx != 0 {
		a1 = ag
		bA = ad
		bB = bx
		cM = L
		bC = am
		cN = S
		as = T
		bD = aY
		a2 = U
		goto j
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ad+V-1))))
	iJ = base.B2i32(es != 41)
	if es != 41 {
		a1 = ag
		bA = ad
		bB = iJ
		cM = L
		bC = am
		cN = S
		as = T
		bD = aY
		a2 = U
		goto j
	}
	et = *(*int32)(unsafe.Add(a, _consts[21]))
	if et != 0 {
		cJ = et
		goto q
	}
	eu = 0
	iK = *(*int32)(unsafe.Add(a, _consts[6]))
	ev = *(*int32)(unsafe.Add(a, uint32(iK+28)))
	if ev == eu {
		cJ = eu
		goto q
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ev+12)))
	cJ = iL
q:
	iM = *(*int32)(unsafe.Add(a, uint32(cJ+196)))
	ew = *(*int32)(unsafe.Add(a, _consts[21]))
	if ew != 0 {
		cK = ew
		goto r
	}
	ex = 0
	iN = *(*int32)(unsafe.Add(a, _consts[6]))
	ey = *(*int32)(unsafe.Add(a, uint32(iN+28)))
	if ey == ex {
		cK = ex
		goto r
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ey+12)))
	cK = iO
r:
	*(*int32)(unsafe.Add(a, uint32(cK+196))) = 0
	ez = V + 1
	eA = ad - 2
	iP = *(*int32)(unsafe.Add(a, _consts[54]))
	by = iP
	an = ez + eA
	ao = ez
	ap = iM
	aZ = eA
	aq = E + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	iR = Fn3523(m, aq, ao, an, ah, e, by, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		i = c
		j = D
		k = by
		l = ad
		n = V
		o = an
		p = d
		q = ao
		r = ah
		s = ap
		t = aZ
		u = e
		v = T
		w = aq
		x = U
		y = 4
		goto a
	}
	ar = iR
	goto ak
al:
	iU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bz = iU
	goto am
an:
	iW = m.G1
	if iW == 2 {
		goto cc
	}
	a0 = bz
cd:
	i3 = m.G1
	if i3 == 2 {
		goto ce
	}
	eB = 0
cf:
	ja = m.G1
	if ja|a0 != 0 {
		goto cg
	}
s:
	jo = m.G1
	if jo == 1 {
		i = c
		j = D
		k = bz
		l = ar
		n = V
		o = an
		p = d
		q = ao
		r = ah
		s = ap
		t = aZ
		u = e
		v = T
		w = aq
		x = U
		y = 5
		goto a
	}
	goto ao
cc:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	a0 = i2
	goto cd
ch:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	eD = 4
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + eD
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = a0
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + eD
	goto s
ce:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	eB = i9
	goto cf
cg:
	jb = m.G1
	eC = 0
	if base.B2i32(jb == eC)|base.B2i32(eB == eC) != 0 {
		goto ci
	}
cj:
	jd = m.G1
	if jd == 0 {
		goto ck
	}
cl:
	goto s
ci:
	m.StepsLeft = b - 1
	Fn3489(m, a0)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto ch
	}
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn6053(m, a0)
	a = m.M
	b = m.StepsLeft
	goto cl
ap:
	eE = *(*int32)(unsafe.Add(a, _consts[21]))
	if eE != 0 {
		cL = eE
		goto t
	}
	eF = 0
	jq = *(*int32)(unsafe.Add(a, _consts[6]))
	eG = *(*int32)(unsafe.Add(a, uint32(jq+28)))
	if eG == eF {
		cL = eF
		goto t
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eG+12)))
	cL = jr
t:
	*(*int32)(unsafe.Add(a, uint32(cL+196))) = ap
	js = base.B2i32(ar == 0)
	if ar == 0 {
		au = js
		av = ar
		aw = V
		ax = an
		g = ao
		z = ah
		ay = ap
		h = aZ
		A = T
		B = aq
		C = U
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	jt = *(*int32)(unsafe.Add(a, uint32(eH)))
	ju = *(*int32)(unsafe.Add(a, uint32(c+8)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+52)))
	eI = jv
	eJ = eH
	eK = jt & 8192
	goto aq
ar:
	eL = as + 12
	if a2 != 0 {
		goto cm
	}
	eM = eL
cn:
	jy = *(*int32)(unsafe.Add(a, uint32(as+8)))
	au = a1
	av = bA
	aw = V
	ax = bB
	g = eM
	z = a1
	ay = bC
	h = jy
	A = as
	B = bD
	C = a2
	goto b
cm:
	jx = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = jx
	goto cn
at:
	eQ = 1
	eR = V + eQ
	eS = at - eQ
	eT = base.B2i32(4 < at)
	if 4 < at {
		ag = cO
		bm = at
		bn = V
		ee = eT
		L = eR
		aT = ah
		bo = cP
		S = eS
		T = cQ
		bp = cR
		U = cS
		goto ac
	}
	eU = eT
	eV = eR
	eW = eS
	goto au
av:
	eX = z & 4
	if eX != 0 {
		goto co
	}
	bE = E + 8
cp:
	eY = z & 1
	if eY != 0 {
		goto cq
	}
	bF = bE
cr:
	eZ = z & 2
	if eZ != 0 {
		goto cs
	}
	cT = bF
ct:
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(e0)
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	bG = base.B2i32(jE == e0)
	bH = cT
	K = eX
	I = eZ
	J = eY
	goto aw
co:
	jB = 109
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(jB)
	bE = E + 9
	goto cp
cq:
	jC = 105
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(jC)
	bF = bE + 1
	goto cr
cs:
	jD = 120
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(jD)
	cT = bF + 1
	goto ct
ax:
	if bG != 0 {
		fb = bG
		goto aB
	}
	bI = E + 8
	goto ay
az:
	e1 = 0
	jH = m.G1
	if jH == 2 {
		goto cu
	}
	cV = d
	a3 = bI
	cW = e1
cv:
	jP = m.G1
	if jP == 2 {
		goto cw
	}
	cX = e1
cx:
	jW = m.G1
	if jW == 0 {
		goto cy
	}
	bJ = cV
cz:
	jY = m.G1
	e2 = 0
	if base.B2i32(jY == e2)|base.B2i32(cX == e2) != 0 {
		goto cA
	}
cB:
	j0 = m.G1
	if j0 == 0 {
		goto cC
	}
	bK = bJ
cD:
	j1 = m.G1
	if j1 == 0 {
		goto cE
	}
	cY = cW
cF:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(cX == 1) != 0 {
		goto cG
	}
	e5 = bK
cH:
	j6 = m.G1
	if j6 == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kg = m.G1
	if kg == 1 {
		i = c
		j = D
		k = bI
		l = bH
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 6
		goto a
	}
	fa = e9
	goto aA
cu:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 12
	jL = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(cU)))
	jN = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	cV = jM
	a3 = jN
	cW = jO
	goto cv
v:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = e8
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e6
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = e7
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 12
	e9 = 0
	goto u
cw:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	cX = jV
	goto cx
cy:
	if a3 != 0 {
		bK = cV
		goto cD
	}
	jX = *(*int32)(unsafe.Add(a, _consts[10]))
	bJ = jX
	goto cz
cA:
	e3 = 0
	m.StepsLeft = b - 1
	Fn1016(m, bJ, 16820794, e3)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		e6 = bJ
		e7 = cW
		e8 = e3
		goto v
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	m.StepsLeft = b - 1
	j2 = Fn6046(m, a3)
	a = m.M
	b = m.StepsLeft
	cY = j2
	goto cF
cG:
	m.StepsLeft = b - 1
	j4 = Fn4020(m, bK, a3, cY)
	a = m.M
	b = m.StepsLeft
	e4 = 1
	j5 = m.G1
	if j5 == e4 {
		e6 = bK
		e7 = cY
		e8 = e4
		goto v
	}
	e5 = j4
	goto cH
cI:
	e9 = e5
	goto u
aC:
	bL = fb
	goto aD
aE:
	if bL != 0 {
		c8 = bL
		W = bH
		goto aI
	}
	kj = 45
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(kj)
	if K != 0 {
		goto cJ
	}
	kk = 109
	*(*uint8)(unsafe.Add(a, uint32(E)+9)) = uint8(kk)
	bM = E + 10
cK:
	if J == 0 {
		goto cL
	}
	bN = bM
cM:
	if I == 0 {
		goto cN
	}
	c0 = bN
cO:
	kn = 0
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(kn)
	bO = E + 8
	c1 = c0
	goto aF
cJ:
	bM = E + 9
	goto cK
cL:
	kl = 105
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(kl)
	bN = bM + 1
	goto cM
cN:
	km = 120
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(km)
	c0 = bN + 1
	goto cO
aG:
	fd = 0
	kp = m.G1
	if kp == 2 {
		goto cP
	}
	c3 = d
	a4 = bO
	c4 = fd
cQ:
	kx = m.G1
	if kx == 2 {
		goto cR
	}
	c5 = fd
cS:
	kE = m.G1
	if kE == 0 {
		goto cT
	}
	bP = c3
cU:
	kG = m.G1
	fe = 0
	if base.B2i32(kG == fe)|base.B2i32(c5 == fe) != 0 {
		goto cV
	}
cW:
	kI = m.G1
	if kI == 0 {
		goto cX
	}
	bQ = bP
cY:
	kJ = m.G1
	if kJ == 0 {
		goto cZ
	}
	c6 = c4
c0:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(c5 == 1) != 0 {
		goto c1
	}
	fh = bQ
c2:
	kO = m.G1
	if kO == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kY = m.G1
	if kY == 1 {
		i = c
		j = D
		k = bO
		l = c1
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 7
		goto a
	}
	fm = fl
	goto aH
cP:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 12
	kt = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(c2)))
	kv = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	c3 = ku
	a4 = kv
	c4 = kw
	goto cQ
x:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = fk
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fi
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = fj
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 12
	fl = 0
	goto w
cR:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	c5 = kD
	goto cS
cT:
	if a4 != 0 {
		bQ = c3
		goto cY
	}
	kF = *(*int32)(unsafe.Add(a, _consts[10]))
	bP = kF
	goto cU
cV:
	ff = 0
	m.StepsLeft = b - 1
	Fn1016(m, bP, 16820794, ff)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		fi = bP
		fj = c4
		fk = ff
		goto x
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	m.StepsLeft = b - 1
	kK = Fn6046(m, a4)
	a = m.M
	b = m.StepsLeft
	c6 = kK
	goto c0
c1:
	m.StepsLeft = b - 1
	kM = Fn4020(m, bQ, a4, c6)
	a = m.M
	b = m.StepsLeft
	fg = 1
	kN = m.G1
	if kN == fg {
		fi = bQ
		fj = c6
		fk = fg
		goto x
	}
	fh = kM
	goto c2
c3:
	fl = fh
	goto w
aJ:
	fn = 1
	m.StepsLeft = b - 1
	k0 = Fn4020(m, d, 16889225, fn)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == fn {
		i = c
		j = D
		k = c8
		l = W
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 8
		goto a
	}
	fo = k0
	goto aK
aL:
	k3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bR = base.B2i32(k3 != 1)
	goto aM
aN:
	if bR != 0 {
		N = D
		bS = bR
		goto k
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	c9 = k5 & 1
	if c9 != 0 {
		N = D
		bS = c9
		goto k
	}
	a5 = c9
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3485(m, d, g, h, e, 0, D)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		i = c
		j = D
		k = a5
		l = W
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 9
		goto a
	}
	goto aQ
aR:
	fp = 1
	m.StepsLeft = b - 1
	k9 = Fn4020(m, d, 16909086, fp)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == fp {
		i = c
		j = D
		k = a5
		l = W
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 10
		goto a
	}
	da = k9
	goto aS
aU:
	fq = 1
	m.StepsLeft = b - 1
	ld = Fn4020(m, d, 16909086, fq)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == fq {
		i = c
		j = N
		k = bS
		l = W
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 11
		goto a
	}
	fr = ld
	goto aV
aW:
	lg = *(*int32)(unsafe.Add(a, _consts[55]))
	bT = lg
	goto aX
aY:
	li = m.G1
	if li == 2 {
		goto c4
	}
	a6 = d
	a7 = bT
c5:
	lp = m.G1
	if lp == 2 {
		goto c6
	}
	db = 0
c7:
	lw = m.G1
	if a7 != 0 {
		goto c8
	}
	ft = 1
c9:
	if ft != 0 {
		goto da
	}
	bU = a6
db:
	lB = m.G1
	if lB == 0 {
		goto dc
	}
	dd = a7
dd:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(db == 1) != 0 {
		goto de
	}
	fx = bU
df:
	lG = m.G1
	if lG == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lQ = m.G1
	if lQ == 1 {
		i = c
		j = N
		k = bT
		l = W
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 12
		goto a
	}
	df = de
	goto aZ
c4:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 8
	lm = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = *(*int32)(unsafe.Add(a, uint32(fs)))
	lo = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	a6 = ln
	a7 = lo
	goto c5
y:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = fA
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fy
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = fz
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 8
	de = 0
	goto i
c6:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	db = lv
	goto c7
c8:
	ft = lw
	goto c9
da:
	lx = m.G1
	fu = 0
	if base.B2i32(lx == fu)|base.B2i32(db == fu) != 0 {
		goto dh
	}
	dc = a6
di:
	lA = m.G1
	if lA == 0 {
		goto dj
	}
	bU = dc
	goto db
dh:
	fv = 0
	m.StepsLeft = b - 1
	ly = Fn626(m, a6, fv)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		fy = a6
		fz = a7
		fA = fv
		goto y
	}
	dc = ly
	goto di
dj:
	de = dc
	goto i
dc:
	lC = *(*int32)(unsafe.Add(a, uint32(a7+68)))
	dd = lC & 16777215
	goto dd
de:
	m.StepsLeft = b - 1
	lE = Fn626(m, bU, dd)
	a = m.M
	b = m.StepsLeft
	fw = 1
	lF = m.G1
	if lF == fw {
		fy = bU
		fz = dd
		fA = fw
		goto y
	}
	fx = lE
	goto df
dg:
	de = fx
	goto i
a0:
	fC = 0
	lS = m.G1
	if lS == 2 {
		goto dk
	}
	bV = e
	fE = fC
dl:
	lZ = m.G1
	if lZ == 2 {
		goto dm
	}
	fF = fC
dn:
	l8 = m.G1
	if l8 == 0 {
		goto do
	}
	a8 = fE
dp:
	ma = m.G1
	if ma == 0 {
		goto dq
	}
	di = bV
dr:
	md = m.G1
	fJ = 0
	if base.B2i32(md == fJ)|base.B2i32(fF == fJ) != 0 {
		goto ds
	}
dt:
	mf = m.G1
	if mf == 0 {
		goto du
	}
	dj = di
z:
	mg = m.G1
	if mg == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mq = m.G1
	if mq == 1 {
		i = c
		j = N
		k = df
		l = W
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 13
		goto a
	}
	bW = fL
	goto a1
dk:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 8
	lW = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(fD)))
	lY = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	bV = lX
	fE = lY
	goto dl
dw:
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = 0
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 4
	mm = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = di
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = a8
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 8
	fL = 0
	goto A
dm:
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	fF = l7
	goto dn
do:
	l9 = m.G0
	fG = l9 - 16
	m.G0 = fG
	a8 = fG
	goto dp
dq:
	if bV == 0 {
		goto dx
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bV+68)))
	dg = mb & 16777215
	fH = base.B2i32(255 < uint32(dg))
	if fH == 0 {
		goto dy
	}
	fI = fH
dz:
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg
	di = fI
	goto dr
dx:
	dj = 2
	goto z
dy:
	mc = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	dh = Fn193(m, mc, dg)
	a = m.M
	b = m.StepsLeft
	if dh != 2 {
		dj = dh
		goto z
	}
	fI = dh
	goto dz
ds:
	m.StepsLeft = b - 1
	Fn1035(m, 16788682, a8)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto dw
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	m.G0 = a8 + 16
	fL = dj
	goto A
a2:
	bX = 0
	fM = 2
	ms = m.G1
	if ms == fM {
		goto dA
	}
	a9 = d
	dk = bW
	bY = bX
	dl = fM
	fN = bX
	fO = bX
dB:
	mD = m.G1
	if mD == 2 {
		goto dC
	}
	dm = bX
dD:
	mK = m.G1
	if mK == 0 {
		goto dE
	}
	bZ = dk
	b0 = fN
	dn = fO
dF:
	mM = m.G1
	fP = 0
	if base.B2i32(mM == fP)|base.B2i32(dm == fP) != 0 {
		goto dG
	}
	do = bZ
dH:
	mP = m.G1
	if mP == 0 {
		goto dI
	}
	dp = bY
dJ:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(dm == 1) != 0 {
		goto dK
	}
	fS = a9
dL:
	mU = m.G1
	if mU == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m4 = m.G1
	if m4 == 1 {
		i = c
		j = N
		k = bW
		l = W
		n = K
		o = I
		p = d
		q = g
		r = z
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 14
		goto a
	}
	O = fW
	goto a3
dA:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 24
	mw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(az)))
	my = *(*int32)(unsafe.Add(a, uint32(az)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(az)+12))
	mA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	mB = *(*int32)(unsafe.Add(a, uint32(az)+20))
	mC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	a9 = mx
	dk = mC
	bY = my
	dl = mz
	fN = mA
	fO = mB
	goto dB
C:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = fV
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = dn
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 24
	fW = 0
	goto B
dC:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	dm = mJ
	goto dD
dE:
	mL = m.G0
	aA = mL - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = a9
	bZ = aA + 12
	b0 = aA
	dn = aA + 8
	goto dF
dG:
	fQ = 1
	m.StepsLeft = b - 1
	mN = Fn4697(m, fQ, bZ, dn, bY, dl)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == fQ {
		fT = bZ
		fU = bY
		fV = 0
		goto C
	}
	do = mN
	goto dH
dI:
	mQ = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	dp = mQ
	goto dJ
dK:
	m.StepsLeft = b - 1
	mS = Fn4698(m, dp, a9, do)
	a = m.M
	b = m.StepsLeft
	fR = 1
	mT = m.G1
	if mT == fR {
		fT = do
		fU = dp
		fV = fR
		goto C
	}
	fS = mS
	goto dL
dM:
	m.G0 = b0 + 16
	fW = fS
	goto B
a4:
	fX = O + 12
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if m6&32 != 0 {
		goto dN
	}
	dq = fX
dO:
	fY = O + 8
	m8 = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = dq + m8
	b1 = fZ - 1
	ac = fZ
	b2 = dq
	ai = fY
	goto a5
dN:
	m7 = *(*int32)(unsafe.Add(a, uint32(fX)))
	dq = m7
	goto dO
a6:
	m.StepsLeft = b - 1
	na = Fn3536(m, e, b2, b1, ac)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		i = c
		j = N
		k = b1
		l = ac
		n = b2
		o = I
		p = O
		q = g
		r = ai
		s = J
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 15
		goto a
	}
	ae = na
	goto a7
a8:
	ba = ac - ae
	dr = E - (ba+15)&-16
	m.G0 = dr
	if ac == ae {
		goto D
	}
	if ba == 0 {
		goto D
	}
	base.MemoryCopy(m, dr, ae, ba)
D:
	nd = *(*int32)(unsafe.Add(a, uint32(ai)))
	aC = nd - ba
	aD = ba
	aE = dr
	goto a9
ba:
	m.StepsLeft = b - 1
	nf = Fn3980(m, O, aC)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		i = c
		j = N
		k = aC
		l = ac
		n = aD
		o = aE
		p = O
		q = g
		r = ai
		s = ae
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 16
		goto a
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3485(m, O, g, h, e, 0, N)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		i = c
		j = N
		k = aC
		l = ac
		n = aD
		o = aE
		p = O
		q = g
		r = ai
		s = ae
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 17
		goto a
	}
	goto bd
be:
	m.StepsLeft = b - 1
	nk = Fn4020(m, O, aE, aD)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		i = c
		j = N
		k = aC
		l = ac
		n = aD
		o = aE
		p = O
		q = g
		r = ai
		s = ae
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 18
		goto a
	}
	goto bf
bg:
	nn = m.G1
	if nn == 2 {
		goto dP
	}
	dz = bb
	b3 = c
dQ:
	nu = m.G1
	if nu == 2 {
		goto dR
	}
	dA = 0
dS:
	nB = m.G1
	f1 = 0
	if base.B2i32(nB == f1)|base.B2i32(dA == f1) != 0 {
		goto dT
	}
	dB = b3
dU:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(dA == 1) != 0 {
		goto dV
	}
E:
	nQ = m.G1
	if nQ == 1 {
		i = c
		j = ds
		k = dt
		l = du
		n = dv
		o = dw
		p = bb
		q = g
		r = dx
		s = dy
		t = h
		u = e
		v = A
		w = B
		x = C
		y = 19
		goto a
	}
	goto bh
dP:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 8
	nr = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(nr)))
	ns = *(*int32)(unsafe.Add(a, uint32(f0)))
	nt = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	dz = ns
	b3 = nt
	goto dQ
F:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = f4
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = dz
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = f3
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 8
	goto E
dR:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	dA = nA
	goto dS
dT:
	m.StepsLeft = b - 1
	nC = Fn604(m, b3)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		f3 = b3
		f4 = 0
		goto F
	}
	dB = nC
	goto dU
dV:
	m.StepsLeft = b - 1
	nF = Fn626(m, dz, dB)
	a = m.M
	b = m.StepsLeft
	f2 = 1
	nG = m.G1
	if nG == f2 {
		f3 = dB
		f4 = f2
		goto F
	}
	goto E
bi:
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 4
	m.G0 = E + 16
	m.StepsLeft = b
	return bb
bj:
	nT = *(*int32)(unsafe.Add(a, _consts[12]))
	dC = nT
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn1016(m, dC, 16812938, 0)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		i = dC
		j = b4
		k = b5
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		r = cb
		s = cc
		t = cd
		u = e
		v = ce
		w = cf
		x = cg
		y = 20
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, et, eu, ev, ew, ex, c, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, H, bM, bN, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, e0 int32
	var e1, e2, e3, e4, e5, e6, cZ, e7, e8, c0, c1, e9, c2, bO, bP, fa int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, i, h, e, R, I, V, dc int32
	var bQ, bR, bS, a1, W, l, S, X, Y, an, Z, n, T, bT, bU, dd int32
	var de, df, dg, dh, di, aa, fb, dj, U, a2, fc, dk, a3, ab, fd, a4 int32
	var fe, ff, dl, fg, fh, aH, dm, aI, ao, dn, fi, fj, fk, do, dp, bV int32
	var fl, dq, fm, fn, aJ, fo, dr, ds, fp, a5, dt, du, bW, fq, fr, fs int32
	var dv, dw, dx, a6, a7, L, J, N, ac, ft, fu, a8, fv, fw, dy, fx int32
	var dz, ad, fy, dA, dB, ap, dC, ae, dD, bX, bY, fz, dE, dF, dG, aA int32
	var dH, bZ, dI, fA, fB, a9, aK, fC, fD, fE, aB, fF, b0, ba, bb, b1 int32
	var fG, fH, b2, b3, aL, b4, b5, dJ, b6, bc, bd, be, fI, fJ, fK, aM int32
	var fL, dK, dL, fM, bf, dM, dN, dO, b7, b8, dP, b9, dQ, ca, aN, fN int32
	var fO, dR, dS, dT, bg, af, bh, aq, ag, fP, fQ, bi, fR, fS, fT, dU int32
	var bj, fU, dV, fV, dW, aO, ar, dX, dY, cb, bk, bl, fW, dZ, fX, d0 int32
	var bm, d1, d2, aC, d3, cc, bn, d4, fY, cd, ce, cf, d5, d6, d7, d8 int32
	var d9, ea, cg, bo, bp, bq, br, fZ, f0, f1, aP, f2, eb, ec, f3, aD int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, f4, ed, ch, ci, bs, cj int32
	var ck, cl, cm, cn, co, cp, cq, f5, cr, cs, f, as, Q, ah, C, D int32
	var E, F, G, f6, ee, aE, at, f7, f8, bt, f9, ga, gb, j, gc, gd int32
	var ge, k, bu, gf, ef, gg, bv, K, gh, gi, gj, bw, gk, eg, gl, bx int32
	var by, gm, gn, eh, gp, gq, gr, ei, ej, ct, gs, bz, gt, gu, aF, bA int32
	var gv, gw, gx, bB, gy, gz, gA, a0, gB, gC, gD, bC, gE, ek, el, bD int32
	var au, av, gF, gG, aG, gH, gI, gJ, bE, gK, em, cu, cv, aw, ax, ay int32
	var gL, gM, gN, bF, az, gO, gP, gQ, bG, gR, gS, bH, gT, gU, gV, bI int32
	var gW, en, gX, ai, aj, ak, al, am, gY, eo, cw, cx, ep, bJ, bK, gZ int32
	var bL, cy, eq, er, cz, g0, g1, g2, es, g3, O, P, g4, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, g5, g6, g7, g8, g9 int32
	var ha, d, hb, hc, hd int32
	g = 0
	et = m.G1
	if et == 2 {
		goto i
	}
	H = l0
	bM = l1
	bN = l2
	cA = l3
	cB = l4
	cC = l5
	cD = l6
	cE = l7
	cF = g
	cG = g
	cH = g
	cI = g
	cJ = g
	cK = g
	cL = g
	cM = g
	cN = g
	cO = g
	cP = g
	cQ = g
	cR = g
	cS = g
	cT = g
	cU = g
	cV = g
	cW = g
	cX = g
	cY = g
j:
	e0 = m.G1
	if e0 == 2 {
		goto k
	}
	cZ = g
l:
	e7 = m.G1
	if e7 == 0 {
		goto m
	}
	c2 = cF
	bO = cG
	bP = cO
n:
	fa = m.G1
	if fa == 0 {
		goto o
	}
	c3 = cK
	c4 = cQ
	c5 = cR
	c6 = cS
	c7 = cT
	c8 = cU
	c9 = cV
	da = cW
	db = cX
p:
	i = H
	h = bM
	e = bN
	R = cA
	I = cB
	V = cC
	dc = cD
	bQ = cE
	bR = c2
	bS = bO
	a1 = cH
	W = cI
	l = cZ
	S = cJ
	X = c3
	Y = cL
	an = cM
	Z = cN
	n = bP
	T = cP
	bT = c4
	bU = c5
	dd = c6
	de = c7
	df = c8
	dg = c9
	dh = da
	di = db
	aa = cY
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = m.G1
	if fb == 0 {
		goto q
	}
	U = bR
	a2 = bS
r:
	fc = m.G1
	if fc == 0 {
		goto s
	}
	a3 = a2
	ab = a1
t:
	fd = m.G1
	if fd == 0 {
		goto u
	}
	a4 = a3
v:
	fe = m.G1
	if fe == 0 {
		goto w
	}
	aH = U
	dm = a4
	aI = an
x:
	ao = R
	dn = dm
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = m.G1
	if fi == 0 {
		goto z
	}
	bV = dn
A:
	fl = m.G1
	dq = 0
	if base.B2i32(fl == dq)|base.B2i32(l == dq) != 0 {
		goto B
	}
	aJ = ao
C:
	fo = m.G1
	if fo == 0 {
		goto D
	}
	ds = bV
E:
	fp = m.G1
	if fp == 0 {
		O = aI
		P = n
		goto b
	}
	a5 = aJ
	dt = aH
	du = ds
	bW = aI
F:
	fq = m.G1
	if fq == 0 {
		goto G
	}
	a6 = dt
	a7 = du
	L = W
	J = Y
	N = Z
	ac = aa
H:
	ft = m.G1
	if ft == 0 {
		goto I
	}
	a8 = a5
J:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 1) != 0 {
		goto K
	}
	dz = a8
L:
	ad = dz
M:
	fy = m.G1
	if fy == 0 {
		goto N
	}
	dB = a7
	ap = bW
O:
	dC = a6
	ae = dB
	dD = ab
	bX = S
	bY = T
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = m.G1
	if fz == 0 {
		goto Q
	}
	dF = dC
	dG = dD
R:
	aA = dF
	dH = dG
	bZ = bX
	dI = bY
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = m.G1
	if fA == 0 {
		goto T
	}
	a9 = dH
	aK = dI
U:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(l == 2) != 0 {
		goto V
	}
	aB = bZ
W:
	fF = m.G1
	if fF == 0 {
		goto X
	}
	b6 = aA
	bc = a9
	bd = aB
	be = aK
Y:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
	aM = ae
aa:
	fL = m.G1
	if fL == 0 {
		goto ab
	}
	dL = b6
ac:
	fM = m.G1
	if fM == 0 {
		O = ap
		P = n
		goto b
	}
	bf = ad
	dM = dL
	dN = aM
	dO = bc
	b7 = L
	b8 = bd
	dP = J
	b9 = ap
	dQ = N
	ca = be
	aN = ac
ad:
	fN = m.G1
	if fN == 0 {
		goto ae
	}
	bg = dM
	af = dN
	bh = dO
	aq = dP
	ag = dQ
af:
	fP = m.G1
	if fP == 0 {
		goto ag
	}
	bi = bf
ah:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(l == 4) != 0 {
		goto ai
	}
	dU = bi
aj:
	bj = dU
ak:
	fU = m.G1
	if fU == 0 {
		goto al
	}
	dW = bg
	aO = b9
am:
	ar = bj
	dX = dW
	dY = bh
	cb = b7
	bk = b8
	bl = ca
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = m.G1
	if fW == 0 {
		goto ao
	}
	cg = dX
	bo = dY
	bp = cb
	bq = bk
	br = bl
ap:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(l == 5) != 0 {
		goto aq
	}
	aP = ar
ar:
	f2 = m.G1
	if f2 == 0 {
		goto as
	}
	ec = cg
at:
	f3 = m.G1
	if f3 == 0 {
		O = aO
		P = n
		goto b
	}
	aD = aP
	aQ = ec
	aR = af
	aS = bo
	aT = bp
	aU = bq
	aV = aq
	aW = aO
	aX = ag
	aY = br
	aZ = aN
d:
	f4 = m.G1
	if f4 != 0 {
		goto au
	}
	ed = aD
av:
	ch = aD
	ci = aQ
	bs = ed
	cj = aS
	ck = aT
	cl = aU
	cm = aV
	cn = aW
	co = aX
	cp = aY
	cq = aZ
aw:
	f5 = m.G1
	if f5 == 0 {
		goto ax
	}
	cr = ch
	cs = ci
	f = bs
	as = cj
	Q = ck
	ah = cl
	C = cm
	D = cn
	E = co
	F = cp
	G = cq
g:
	f6 = m.G1
	if f6 == 0 {
		goto ay
	}
	aE = cr
	at = cs
az:
	f7 = m.G1
	if f7 == 0 {
		goto aA
	}
	bt = aE
aB:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(l == 6) != 0 {
		goto aC
	}
	j = bt
aD:
	gc = m.G1
	if gc == 0 {
		goto aE
	}
	k = at
	bu = as
aF:
	gf = m.G1
	if gf == 0 {
		goto aG
	}
	bv = bu
	K = ah
aH:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(l == 7) != 0 {
		goto aI
	}
	bw = bv
aJ:
	gk = m.G1
	if gk == 0 {
		goto aK
	}
	bx = bw
	by = Q
aL:
	gm = m.G1
	if gm|by == 0 {
		goto aM
	}
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(l == 8) != 0 {
		goto aN
	}
	ei = bx
aO:
	ej = by
	ct = ei
aP:
	gs = m.G1
	if gs == 0 {
		goto aQ
	}
	aF = ct
	bA = ej
aR:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(l == 9) != 0 {
		goto aS
	}
	bB = bA
aT:
	gy = m.G1
	if gy == 0 {
		goto aU
	}
	a0 = bB
aV:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(l == 10) != 0 {
		goto aW
	}
	bC = aF
aX:
	gE = m.G1
	if gE == 0 {
		goto aY
	}
	el = bC
aZ:
	bD = el
	au = a0
	av = K
e:
	gF = m.G1
	if gF == 0 {
		goto a0
	}
	aG = bD
a1:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 11) != 0 {
		goto a2
	}
	bE = k
a3:
	gK = m.G1
	if gK == 0 {
		goto a4
	}
	cu = j
	cv = bE
	aw = aG
	ax = au
	ay = av
a5:
	gL = m.G1
	if gL == 0 {
		goto a6
	}
	bF = cu
	az = cv
a7:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(l == 12) != 0 {
		goto a8
	}
	bG = bF
a9:
	gR = m.G1
	if gR == 0 {
		goto ba
	}
	bH = bG
bb:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(l == 13) != 0 {
		goto bc
	}
	bI = bH
bd:
	gW = m.G1
	if bI != 0 {
		goto be
	}
	en = 1
bf:
	if en == 0 {
		R = bI
		bR = az
		bS = f
		a1 = aw
		W = ax
		S = ay
		Y = C
		an = D
		Z = E
		T = F
		aa = G
		goto f
	}
	gX = m.G1
	if gX == 0 {
		goto bg
	}
	ai = bI
	aj = az
	ak = aw
	al = ax
	am = ay
c:
	gY = m.G1
	if gY == 0 {
		goto bh
	}
	bL = i
	cy = h
	eq = aj
	er = ak
	cz = D
bi:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(l == 14) != 0 {
		goto bj
	}
	es = bL
bk:
	g3 = m.G1
	if g3 == 0 {
		goto bl
	}
bm:
	O = cz
	P = n
b:
	g4 = m.G1
	if g4 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 112
	ex = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+96))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = ey
	bM = eZ
	bN = ez
	cA = eA
	cB = eB
	cC = eC
	cD = eD
	cE = eE
	cF = eF
	cG = eG
	cH = eH
	cI = eI
	cJ = eJ
	cK = eK
	cL = eL
	cM = eM
	cN = eN
	cO = eO
	cP = eP
	cQ = eQ
	cR = eR
	cS = eS
	cT = eT
	cU = eU
	cV = eV
	cW = eW
	cX = eX
	cY = eY
	goto j
a:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = B
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dc
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = de
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = df
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = dg
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = dh
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = di
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = A
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 112
	m.StepsLeft = b
	return 0
k:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	cZ = e6
	goto l
m:
	e8 = m.G0
	c0 = e8 - 32
	m.G0 = c0
	c1 = bN - bM
	e9 = *(*int32)(unsafe.Add(a, uint32(H+372)))
	c2 = c1
	bO = base.B2i32(uint32(e9) <= uint32(c1))
	bP = c0
	goto n
o:
	if bO != 0 {
		c3 = H + 60
		c4 = H + 104
		c5 = H + 100
		c6 = H + 108
		c7 = H + 76
		c8 = H + 96
		c9 = H + 52
		da = H + 54
		db = H + 72
		goto p
	}
	O = 0
	P = bP
	goto b
q:
	dj = *(*int32)(unsafe.Add(a, uint32(de)))
	U = dj
	a2 = base.B2i32(7 < uint32(dj))
	goto r
s:
	if a2 != 0 {
		aD = R
		aQ = U
		aR = a2
		aS = a1
		aT = W
		aU = S
		aV = Y
		aW = an
		aX = Z
		aY = T
		aZ = aa
		goto d
	}
	dk = int32(1) << (uint(U) % 32)
	a3 = dk & 14
	ab = dk
	goto t
u:
	if a3 != 0 {
		bf = R
		dM = U
		dN = a3
		dO = ab
		b7 = W
		b8 = S
		dP = Y
		b9 = an
		dQ = Z
		ca = T
		aN = aa
		goto ad
	}
	a4 = ab & 208
	goto v
w:
	if a4 != 0 {
		a5 = R
		dt = U
		du = a4
		bW = an
		goto F
	}
	ff = base.B2i32(U != 5)
	if U != 5 {
		aD = R
		aQ = U
		aR = ff
		aS = ab
		aT = W
		aU = S
		aV = Y
		aW = an
		aX = Z
		aY = T
		aZ = aa
		goto d
	}
	dl = 0
	fg = base.B2i32(uint32(R) < uint32(I))
	if uint32(R) < uint32(I) {
		O = dl
		P = n
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(X)))
	aH = fh
	dm = fg
	aI = dl
	goto x
z:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(dd+fj))))
	do = 0
	dp = base.B2i32(fk == do)
	if dp != do {
		bV = dp
		goto A
	}
	cr = ao
	cs = aH
	f = ao
	as = ab
	Q = W
	ah = S
	C = Y
	D = aI
	E = Z
	F = T
	G = aa
	goto g
B:
	m.StepsLeft = b - 1
	fm = Fn3532(m, aH, V, ao, e)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		o = i
		p = h
		q = ao
		r = aH
		s = bV
		t = ab
		u = W
		v = S
		w = Y
		x = aI
		y = Z
		z = T
		A = aa
		B = 0
		goto a
	}
	aJ = fm
	goto C
D:
	dr = base.B2i32(uint32(I) <= uint32(aJ))
	if uint32(I) <= uint32(aJ) {
		ao = aJ
		dn = dr
		goto y
	}
	ds = dr
	goto E
G:
	fr = *(*int32)(unsafe.Add(a, uint32(di)))
	fs = *(*int32)(unsafe.Add(a, uint32(X)))
	dv = *(*int32)(unsafe.Add(a, uint32(bU)))
	dw = *(*int32)(unsafe.Add(a, uint32(bT)))
	dx = dv - dw + e
	a6 = dx
	a7 = base.B2i32(uint32(a5) < uint32(dx))
	L = dv
	J = fs
	N = dw
	ac = fr
	goto H
I:
	if a7 != 0 {
		ad = a5
		goto M
	}
	fu = *(*int32)(unsafe.Add(a, uint32(J+56)))
	a8 = fu
	goto J
K:
	m.StepsLeft = b - 1
	fw = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, a6, e, J)
	a = m.M
	b = m.StepsLeft
	dy = 1
	fx = m.G1
	if fx == dy {
		o = i
		p = h
		q = a8
		r = a6
		s = a7
		t = ab
		u = L
		v = S
		w = J
		x = bW
		y = N
		z = T
		A = ac
		B = dy
		goto a
	}
	dz = fw
	goto L
N:
	dA = 0
	if uint32(ad) < uint32(I) {
		O = dA
		P = n
		goto b
	}
	dB = ad
	ap = dA
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ae
	dE = base.B2i32(uint32(N) <= uint32(L))
	if uint32(N) <= uint32(L) {
		aD = ad
		aQ = L
		aR = ae
		aS = dE
		aT = L
		aU = bX
		aV = J
		aW = ap
		aX = N
		aY = bY
		aZ = ac
		goto d
	}
	dF = L
	dG = dE
	goto R
T:
	fB = *(*int32)(unsafe.Add(a, uint32(J+32)))
	a9 = n + 28
	aK = fB
	goto U
V:
	m.StepsLeft = b - 1
	fD = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ac, a9, e, n, J)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		o = i
		p = h
		q = ad
		r = aA
		s = ae
		t = a9
		u = L
		v = bZ
		w = J
		x = ap
		y = N
		z = aK
		A = ac
		B = 2
		goto a
	}
	aB = fD
	goto W
X:
	if 0 < aB {
		goto bo
	}
	aL = aA
	b4 = aB
	b5 = aK
bp:
	dJ = base.B2i32(uint32(N) <= uint32(aL))
	if uint32(N) <= uint32(aL) {
		ch = ad
		ci = aL
		bs = ae
		cj = dJ
		ck = L
		cl = b4
		cm = J
		cn = ap
		co = N
		cp = b5
		cq = ac
		goto aw
	}
	aA = aL
	dH = dJ
	bZ = b4
	dI = b5
	goto S
bo:
	b0 = aA + aB
	ba = aA
	bb = n
	b1 = aB
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if fG != fH {
		b6 = ba
		bc = bb
		bd = b1
		be = b0
		goto Y
	}
	b2 = 1
	b3 = b1 - b2
	if b3 != 0 {
		ba = ba + b2
		bb = bb + b2
		b1 = b3
		goto bq
	}
	aL = b0
	b4 = b3
	b5 = b0
	goto bp
Z:
	m.StepsLeft = b - 1
	fJ = Fn3532(m, J, V, ae, e)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		o = i
		p = h
		q = ad
		r = b6
		s = ae
		t = bc
		u = L
		v = bd
		w = J
		x = ap
		y = N
		z = be
		A = ac
		B = 3
		goto a
	}
	aM = fJ
	goto aa
ab:
	dK = base.B2i32(uint32(I) <= uint32(aM))
	if uint32(I) <= uint32(aM) {
		dC = dK
		ae = aM
		dD = bc
		bX = bd
		bY = be
		goto P
	}
	dL = dK
	goto ac
ae:
	fO = *(*int32)(unsafe.Add(a, uint32(X)))
	dR = *(*int32)(unsafe.Add(a, uint32(bU)))
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	dT = dR - dS + e
	bg = dT
	af = dS
	bh = base.B2i32(uint32(bf) < uint32(dT))
	aq = dR
	ag = fO
	goto af
ag:
	if bh != 0 {
		bj = bf
		goto ak
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ag+56)))
	bi = fQ
	goto ah
ai:
	m.StepsLeft = b - 1
	fS = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, bg, e, ag)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		o = i
		p = h
		q = bi
		r = bg
		s = af
		t = bh
		u = b7
		v = b8
		w = aq
		x = b9
		y = ag
		z = ca
		A = aN
		B = 4
		goto a
	}
	dU = fS
	goto aj
al:
	dV = 0
	fV = base.B2i32(uint32(bj) < uint32(I))
	if uint32(bj) < uint32(I) {
		O = dV
		P = n
		goto b
	}
	dW = fV
	aO = dV
	goto am
ao:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	d0 = base.B2i32(dZ != fX)
	if d0 == 0 {
		goto br
	}
	d6 = d0
	d7 = dZ
	d8 = cb
	d9 = bk
	ea = bl
bs:
	cg = d6
	bo = d7
	bp = d8
	bq = d9
	br = ea
	goto ap
br:
	bm = 1
	d1 = bk
	d2 = bl
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = bm + aq
	d3 = base.B2i32(uint32(af) <= uint32(aC))
	if d3 == 0 {
		goto bu
	}
	cd = d3
	ce = d1
	cf = d2
bv:
	d5 = base.B2i32(af == aC)
	if af == aC {
		aD = ar
		aQ = d5
		aR = af
		aS = aC
		aT = cd
		aU = ce
		aV = aq
		aW = aO
		aX = ag
		aY = cf
		aZ = aN
		goto d
	}
	d6 = d5
	d7 = aC
	d8 = cd
	d9 = ce
	ea = cf
	goto bs
bu:
	cc = ar + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	fY = base.B2i32(bn == d4)
	if bn == d4 {
		bm = bm + 1
		d1 = cc
		d2 = bn
		goto bt
	}
	cd = fY
	ce = cc
	cf = bn
	goto bv
aq:
	m.StepsLeft = b - 1
	f0 = Fn3532(m, ag, V, ar, e)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		o = i
		p = h
		q = ar
		r = cg
		s = af
		t = bo
		u = bp
		v = bq
		w = aq
		x = aO
		y = ag
		z = br
		A = aN
		B = 5
		goto a
	}
	aP = f0
	goto ar
as:
	eb = base.B2i32(uint32(I) <= uint32(aP))
	if uint32(I) <= uint32(aP) {
		ar = aP
		dX = eb
		dY = bo
		cb = bp
		bk = bq
		bl = br
		goto an
	}
	ec = eb
	goto at
au:
	ed = aR
	goto av
ax:
	if bs != 0 {
		cr = ch
		cs = ci
		f = bs
		as = cj
		Q = ck
		ah = cl
		C = cm
		D = cn
		E = co
		F = cp
		G = cq
		goto g
	}
	O = 0
	P = n
	goto b
ay:
	ee = *(*int32)(unsafe.Add(a, uint32(df)))
	aE = base.B2i32(ee == 32)
	at = ee
	goto az
aA:
	if aE != 0 {
		cu = aE
		cv = at
		aw = as
		ax = Q
		ay = ah
		goto a5
	}
	if at != 2 {
		ai = aE
		aj = at
		ak = as
		al = Q
		am = ah
		goto c
	}
	if h == f {
		ai = aE
		aj = at
		ak = as
		al = Q
		am = ah
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(X)))
	bt = f8
	goto aB
aC:
	m.StepsLeft = b - 1
	ga = Fn3532(m, bt, h, f, e)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		o = i
		p = h
		q = bt
		r = at
		s = f
		t = as
		u = Q
		v = ah
		w = C
		x = D
		y = E
		z = F
		A = G
		B = 6
		goto a
	}
	j = ga
	goto aD
aE:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	ge = *(*int32)(unsafe.Add(a, uint32(X)))
	k = ge
	bu = base.B2i32(gd&1 == 0)
	goto aF
aG:
	if bu != 0 {
		bD = bu
		au = Q
		av = ah
		goto e
	}
	ef = k + 20
	gg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bv = gg
	K = ef
	goto aH
aI:
	m.StepsLeft = b - 1
	gi = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, j, e, k)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		o = i
		p = h
		q = j
		r = k
		s = f
		t = bv
		u = Q
		v = K
		w = C
		x = D
		y = E
		z = F
		A = G
		B = 7
		goto a
	}
	bw = gi
	goto aJ
aK:
	if bw == 10 {
		ai = j
		aj = k
		ak = bw
		al = Q
		am = K
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	gl = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bx = eg
	by = base.B2i32(eg != gl)
	goto aL
aM:
	gn = base.B2i32(uint32(j) < uint32(e))
	if uint32(j) < uint32(e) {
		goto bw
	}
	eh = 0
bx:
	ej = gn
	ct = eh
	goto aP
bw:
	eh = bx
	goto bx
aN:
	m.StepsLeft = b - 1
	gq = Fn3529(m, j, e, k)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		o = i
		p = h
		q = j
		r = k
		s = f
		t = bx
		u = by
		v = K
		w = C
		x = D
		y = E
		z = F
		A = G
		B = 8
		goto a
	}
	ei = gq
	goto aO
aQ:
	bz = j + ct
	gt = base.B2i32(uint32(e) <= uint32(bz))
	if uint32(e) <= uint32(bz) {
		bD = bz
		au = gt
		av = K
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(K)))
	aF = bz
	bA = gu
	goto aR
aS:
	m.StepsLeft = b - 1
	gw = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, j, e, k)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		o = i
		p = h
		q = j
		r = k
		s = f
		t = aF
		u = bA
		v = K
		w = C
		x = D
		y = E
		z = F
		A = G
		B = 9
		goto a
	}
	bB = gw
	goto aT
aU:
	gz = base.B2i32(bB != 13)
	if bB != 13 {
		bD = aF
		au = gz
		av = K
		goto e
	}
	gA = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = gA
	goto aV
aW:
	m.StepsLeft = b - 1
	gC = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aF, e, k)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		o = i
		p = h
		q = j
		r = k
		s = f
		t = aF
		u = a0
		v = K
		w = C
		x = D
		y = E
		z = F
		A = G
		B = 10
		goto a
	}
	bC = gC
	goto aX
aY:
	ek = base.B2i32(bC == 10)
	if bC == 10 {
		ai = j
		aj = k
		ak = ek
		al = a0
		am = K
		goto c
	}
	el = ek
	goto aZ
a0:
	gG = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aG = gG
	goto a1
a2:
	m.StepsLeft = b - 1
	gI = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, j, e, k)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		o = i
		p = h
		q = j
		r = k
		s = f
		t = aG
		u = au
		v = av
		w = C
		x = D
		y = E
		z = F
		A = G
		B = 11
		goto a
	}
	bE = gI
	goto a3
a4:
	em = base.B2i32(bE == 0)
	if bE == 0 {
		R = j
		bR = em
		bS = f
		a1 = aG
		W = au
		S = av
		Y = C
		an = D
		Z = E
		T = F
		aa = G
		goto f
	}
	ai = j
	aj = em
	ak = aG
	al = au
	am = av
	goto c
a6:
	if e == f {
		ai = cu
		aj = cv
		ak = aw
		al = ax
		am = ay
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(dg)))
	gN = *(*int32)(unsafe.Add(a, uint32(X)))
	bF = gN
	az = gM
	goto a7
a8:
	m.StepsLeft = b - 1
	gP = Fn3561(m, bF, f, h, e, az)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		o = i
		p = h
		q = bF
		r = az
		s = f
		t = aw
		u = ax
		v = ay
		w = C
		x = D
		y = E
		z = F
		A = G
		B = 12
		goto a
	}
	bG = gP
	goto a9
ba:
	if bG != 0 {
		ai = bG
		aj = az
		ak = aw
		al = ax
		am = ay
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(X)))
	bH = gS
	goto bb
bc:
	m.StepsLeft = b - 1
	gU = Fn3532(m, bH, V, f, e)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		o = i
		p = h
		q = bH
		r = az
		s = f
		t = aw
		u = ax
		v = ay
		w = C
		x = D
		y = E
		z = F
		A = G
		B = 13
		goto a
	}
	bI = gU
	goto bd
be:
	en = gW
	goto bf
bg:
	O = 0
	P = n
	goto b
bh:
	eo = 1
	cw = *(*int32)(unsafe.Add(a, uint32(i+376)))
	if cw == -1 {
		O = eo
		P = n
		goto b
	}
	cx = f - h
	if uint32(cx) < uint32(cw) {
		goto by
	}
	ep = f - cw
bz:
	*(*int32)(unsafe.Add(a, uint32(dc))) = ep
	bJ = *(*int32)(unsafe.Add(a, uint32(i+372)))
	if bJ == 0 {
		goto bA
	}
	if uint32(cx) < uint32(bJ) {
		bK = h
		goto h
	}
	bK = f - bJ
h:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bK
	gZ = *(*int32)(unsafe.Add(a, uint32(i+60)))
	bL = gZ
	cy = bK
	eq = bJ
	er = cx
	cz = eo
	goto bi
by:
	ep = h
	goto bz
bA:
	bK = f
	goto h
bj:
	m.StepsLeft = b - 1
	g1 = Fn3531(m, bL, V, cy, e)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		o = bL
		p = cy
		q = ai
		r = eq
		s = f
		t = er
		u = al
		v = am
		w = C
		x = cz
		y = E
		z = F
		A = G
		B = 14
		goto a
	}
	es = g1
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = es
	goto bm
bn:
	m.G0 = P + 32
	m.StepsLeft = b
	return O
}
func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, ga, gb, gc, gd, ge, Z, gf, gg, gh, gi, gj, gk, gl, c, d int32
	var g, e, dm, dn, do, gm, gn, gp, gq, gr, gs, gt, h, gu, gv, dp int32
	var aW, f, C, gw, gx, dq, gy, dr, A, ds, T, gz, gA, dt, du, aX int32
	var gB, dv, gC, gD, aY, gE, dw, as, dx, at, aZ, a0, gF, dy, aa, gG int32
	var gH, gI, gJ, gK, L, gL, gM, gN, gO, gP, gQ, gR, gS, gT, D, au int32
	var b5, a1, b6, dz, dA, dB, b7, gU, gV, gW, gX, gY, gZ, g0, b8, g1 int32
	var g2, dC, g3, g4, g5, dD, dE, g6, g7, a2, a3, b9, ca, g8, dF, g9 int32
	var ha, dG, hb, dH, hc, dI, hd, he, hf, a4, cb, cc, cd, hg, hh, dJ int32
	var hi, dK, hj, dL, dM, dN, dO, dP, hk, hl, hm, hn, ho, hp, N, hq int32
	var hr, hs, ht, hu, i, av, U, hv, dQ, ce, dR, hw, dS, cf, hx, dT int32
	var cg, dU, hy, dV, ch, hz, dW, ci, a5, hA, dX, cj, hB, a6, aw, dY int32
	var hC, ck, dZ, hD, d0, d1, hE, cl, d2, hF, d3, cm, hG, d4, d5, cn int32
	var d6, d7, a7, d8, d9, ea, hH, eb, co, hI, ec, hJ, cp, cq, a8, ed int32
	var ee, ef, cr, cs, a9, eg, hK, hL, eh, ba, bb, ei, hM, ej, ct, hN int32
	var ek, el, hO, cu, em, hP, en, ai, cv, hQ, bc, hR, hS, hT, hU, hV int32
	var ax, hW, hX, hY, hZ, h0, ab, V, eo, bd, ep, h1, h2, h3, h4, h5 int32
	var h6, h7, be, h8, h9, eq, bf, ay, ia, er, az, es, cw, cx, ib, et int32
	var eu, ic, bg, bh, id, ev, ie, ig, bi, bj, ih, ew, ii, ij, ik, ex int32
	var cy, cz, il, im, cA, in, io, ip, cB, cC, cD, cE, iq, ir, is, it int32
	var iu, iv, aA, iw, ix, iy, ey, iz, cF, iA, iB, bk, iC, iD, iE, l int32
	var iF, ez, eA, iG, iH, O, cG, aB, iI, eB, eC, eD, cH, cI, bl, eE int32
	var iJ, iK, eF, bm, bn, eG, iL, eH, cJ, iM, eI, eJ, iN, cK, eK, iO int32
	var eL, aj, cL, iP, bo, iQ, iR, iS, iT, iU, aC, iV, iW, iX, iY, iZ int32
	var ac, W, eM, bp, eN, i0, i1, i2, i3, i4, i5, i6, bq, i7, i8, eO int32
	var br, aD, i9, eP, aE, eQ, cM, cN, ja, eR, eS, jb, bs, bt, jc, eT int32
	var jd, je, bu, bv, jf, eU, jg, jh, ji, eV, cO, cP, jj, jk, cQ, jl int32
	var jm, jn, cR, cS, cT, cU, jo, jp, jq, jr, js, jt, aF, ju, jv, jw int32
	var jx, aG, cV, bw, jy, jz, bx, jA, jB, jC, n, jD, eW, eX, jE, jF int32
	var by, eY, eZ, jG, bz, jH, bA, aH, aI, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, aJ, jQ, jR, jS, jT, jU, jV, jW, e0, jX, e1, bB, jY, e2, e3 int32
	var jZ, j0, e4, j1, j2, j3, j4, j5, j6, e5, j7, j8, j9, ka, kb, e6 int32
	var kc, aK, kd, ke, ad, kf, kg, kh, ki, kj, P, kk, kl, km, kn, ko int32
	var kp, kq, kr, ks, E, aL, cW, bC, cX, e7, e8, e9, cY, kt, ku, kv int32
	var kw, kx, ky, kz, cZ, kA, kB, fa, kC, kD, kE, fb, fc, kF, kG, bD int32
	var bE, c0, c1, kH, fd, kI, kJ, fe, kK, ff, kL, fg, kM, kN, kO, bF int32
	var c2, c3, c4, kP, kQ, fh, kR, fi, kS, fj, fk, fl, fm, fn, kT, kU int32
	var kV, kW, kX, kY, Q, kZ, k0, k1, k2, k3, aM, bG, bH, ak, fo, bI int32
	var c5, c6, k4, k5, bJ, k6, k7, k8, o, k9, fp, fq, la, lb, aN, bK int32
	var bL, al, fr, bM, c7, c8, lc, ld, bN, le, lf, lg, p, lh, fs, ft int32
	var li, lj, aO, bO, bP, am, fu, bQ, bR, c9, lk, ll, bS, lm, ln, lo int32
	var j, lp, fv, fw, lq, lr, aP, bT, bU, an, fx, bV, da, db, ls, lt int32
	var bW, lu, lv, lw, q, lx, fy, fz, ly, lz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, lA, fI, k, X, J, r, K, B, F, G, lB, bX, lC, ao int32
	var lD, lE, lF, lG, lH, R, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, H int32
	var aQ, dc, bY, dd, fJ, fK, fL, de, lR, lS, lT, lU, lV, lW, lX, df int32
	var lY, lZ, fM, l4, l5, l6, fN, fO, l7, l8, bZ, b0, dg, dh, l9, fP int32
	var ma, mb, fQ, mc, fR, md, fS, me, mf, mg, b1, di, dj, dk, mh, mi int32
	var fT, mj, fU, mk, fV, fW, fX, fY, fZ, ml, mm, mn, mo, mp, mq, S int32
	var mr, ms, mt, mu, mv, b2, f0, mw, mx, my, b3, b4, aR, mz, mA, ae int32
	var aS, aT, Y, ap, aq, aU, aV, mB, mC, dl, mD, mE, mF, I, mG, f1 int32
	var f2, mH, mI, af, ag, mJ, s, t, u, v, w, x, y, z, mK, mL int32
	var mM, mN, mO, mP, ah, mQ, mR, mS int32
	var f3, mT, mU, f4, mV, mW, f5, mX, mY, f6, mZ, m0, f7, m1, m2, f8 int64
	var m3, m4, f9, m5, m6 int64
	ar = 0
	ga = m.G1
	if ga == 2 {
		goto Q
	}
	c = l0
	d = l1
	g = l2
	e = l3
	dm = ar
	dn = ar
	do = ar
R:
	gm = m.G1
	if gm == 2 {
		goto S
	}
	h = ar
T:
	gu = m.G1
	if gu == 0 {
		goto U
	}
	aW = dm
	f = dn
	C = do
V:
	gw = m.G1
	if gw == 0 {
		goto W
	}
	A = aW
	ds = ar
	T = C
X:
	gz = m.G1
	if gz == 0 {
		goto Y
	}
	du = ds
	aX = T
Z:
	gB = m.G1
	if gB == 0 {
		goto aa
	}
	aY = aX
ab:
	gE = m.G1
	if gE == 0 {
		goto ac
	}
	at = d
	aZ = A
	a0 = aY
ad:
	gF = m.G1
	dy = 0
	if base.B2i32(gF == dy)|base.B2i32(h == dy) != 0 {
		goto ae
	}
af:
	hu = m.G1
	if hu == 0 {
		ae = c
		aS = at
		aT = g
		Y = e
		ap = aZ
		aq = f
		aU = a0
		aV = h
		goto d
	}
	i = at
	av = aZ
	U = a0
e:
	hv = m.G1
	if hv == 0 {
		goto ag
	}
	a5 = av
ah:
	hA = m.G1
	if hA == 0 {
		goto ai
	}
	cv = a5
aj:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(h == 1) != 0 {
		goto ak
	}
al:
	cF = cv
m:
	iA = m.G1
	if iA == 0 {
		goto am
	}
	bk = cF
an:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(h == 2) != 0 {
		goto ao
	}
	l = bk
ap:
	iF = m.G1
	if iF == 0 {
		goto aq
	}
	O = i
	cG = l
	aB = U
n:
	iI = m.G1
	if iI == 0 {
		goto ar
	}
	cL = cG
as:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(h == 3) != 0 {
		goto at
	}
au:
	aG = O
	cV = cL
	bw = aB
o:
	jy = m.G1
	if jy == 0 {
		goto av
	}
	bx = cV
aw:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(h == 4) != 0 {
		goto ax
	}
	n = bx
ay:
	jD = m.G1
	if jD == 0 {
		goto az
	}
	by = aG
	eY = n
	eZ = bw
aA:
	jG = m.G1
	if jG == 0 {
		goto aB
	}
	bA = by
	aH = eY
	aI = eZ
aC:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(h == 5) != 0 {
		goto aD
	}
	aK = bA
aE:
	kd = m.G1
	if kd == 0 {
		goto aF
	}
aG:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(h == 6) != 0 {
		goto aH
	}
aI:
	k3 = m.G1
	if k3 == 0 {
		ae = c
		aS = aK
		aT = g
		Y = e
		ap = aH
		aq = f
		aU = aI
		aV = h
		goto d
	}
	aM = c
	bG = aK
	bH = g
	ak = e
	fo = aH
	bI = f
	c5 = aI
	c6 = h
aJ:
	k4 = m.G1
	if k4 == 0 {
		goto aK
	}
	bJ = fo
aL:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(c6 == 7) != 0 {
		goto aM
	}
	o = bJ
aN:
	k9 = m.G1
	if k9 == 0 {
		goto aO
	}
	aN = aM
	bK = bG
	bL = bH
	al = ak
	fr = o
	bM = bI
	c7 = c5
	c8 = c6
aP:
	lc = m.G1
	if lc == 0 {
		goto aQ
	}
	bN = fr
aR:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(c8 == 8) != 0 {
		goto aS
	}
	p = bN
aT:
	lh = m.G1
	if lh == 0 {
		goto aU
	}
	aO = aN
	bO = bK
	bP = bL
	am = al
	fu = p
	bQ = bM
	bR = c7
	c9 = c8
aV:
	lk = m.G1
	if lk == 0 {
		goto aW
	}
	bS = fu
aX:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(c9 == 9) != 0 {
		goto aY
	}
	j = bS
aZ:
	lp = m.G1
	if lp == 0 {
		goto a0
	}
	aP = aO
	bT = bO
	bU = bP
	an = am
	fx = j
	bV = bQ
	da = bR
	db = c9
a1:
	ls = m.G1
	if ls == 0 {
		goto a2
	}
	bW = fx
a3:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(db == 10) != 0 {
		goto a4
	}
	q = bW
a5:
	lx = m.G1
	if lx == 0 {
		goto a6
	}
	fA = aP
	fB = bT
	fC = bU
	fD = an
	fE = q
	fF = bV
	fG = da
	fH = db
a7:
	lA = m.G1
	if lA != 0 {
		goto a8
	}
	fI = 16824159
a9:
	k = fA
	X = fB
	J = fC
	r = fD
	K = fI
	B = fF
	F = fG
	G = fH
b:
	lB = m.G1
	if lB == 0 {
		goto ba
	}
	bX = X
bb:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(G == 11) != 0 {
		goto bc
	}
bd:
	mv = m.G1
	if mv == 0 {
		goto be
	}
	b3 = bX
	b4 = J
	aR = K
bf:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(G == 12) != 0 {
		goto bg
	}
bh:
	ae = k
	aS = b3
	aT = b4
	Y = r
	ap = aR
	aq = B
	aU = F
	aV = G
d:
	mB = m.G1
	if mB == 0 {
		goto bi
	}
	dl = aS
bj:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(aV == 13) != 0 {
		goto bk
	}
	I = ap
bl:
	mG = m.G1
	if mG == 0 {
		goto bm
	}
bn:
	af = I
	ag = aq
c:
	mJ = m.G1
	if mJ == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 28
	ge = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(Z)))
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	gl = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	c = gf
	d = gg
	g = gh
	e = gi
	dm = gj
	dn = gl
	do = gk
	goto R
a:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = z
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = x
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 28
	m.StepsLeft = b
	return 0
S:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	h = gt
	goto T
U:
	gv = m.G0
	dp = gv - 48
	m.G0 = dp
	aW = 16833462
	f = dp
	C = d - 288
	goto V
W:
	switch C {
	case 0:
		k = c
		X = d
		J = g
		r = e
		K = aW
		B = f
		F = C
		G = h
		goto b
	case 1:
		fA = c
		fB = d
		fC = g
		fD = e
		fE = aW
		fF = f
		fG = C
		fH = h
		goto a7
	case 2:
		goto bp
	case 3:
		goto bq
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto br
	case 16:
		goto bs
	case 17:
		goto bt
	case 18:
		goto bu
	default:
	}
	gx = base.B2i32(d == 0)
	if d == 0 {
		ae = c
		aS = d
		aT = g
		Y = e
		ap = gx
		aq = f
		aU = C
		aV = h
		goto d
	}
br:
	dq = d & 14
	gy = base.B2i32(170 < uint32(d))
	if 170 < uint32(d) {
		goto bv
	}
	dr = -1
bw:
	A = dq
	ds = gy
	T = dr
	goto X
bu:
	k = c
	X = d
	J = g
	r = e
	K = 16867714
	B = f
	F = C
	G = h
	goto b
bs:
	k = c
	X = d
	J = g
	r = e
	K = 16867800
	B = f
	F = C
	G = h
	goto b
bt:
	k = c
	X = d
	J = g
	r = e
	K = 16867889
	B = f
	F = C
	G = h
	goto b
bq:
	k = c
	X = d
	J = g
	r = e
	K = 16839571
	B = f
	F = C
	G = h
	goto b
bp:
	k = c
	X = d
	J = g
	r = e
	K = 16834723
	B = f
	F = C
	G = h
	goto b
bv:
	dr = int32(uint32(dq) >> 1)
	goto bw
Y:
	switch T {
	case 0:
	case 1:
		aN = c
		bK = d
		bL = g
		al = e
		fr = A
		bM = f
		c7 = T
		c8 = h
		goto aP
	default:
		bA = d
		aH = A
		aI = T
		goto aC
	case 3:
		aM = c
		bG = d
		bH = g
		ak = e
		fo = A
		bI = f
		c5 = T
		c6 = h
		goto aJ
	case 5:
		by = d
		eY = A
		eZ = T
		goto aA
	case 6:
		aP = c
		bT = d
		bU = g
		an = e
		fx = A
		bV = f
		da = T
		db = h
		goto a1
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c+100)))
	dt = *(*int32)(unsafe.Add(a, uint32(gA+4)))
	du = base.B2i32(uint32(dt) < 2)
	aX = dt
	goto Z
aa:
	if du != 0 {
		O = d
		cG = A
		aB = aX
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	gC = base.B2i32(dv == 0)
	if dv == 0 {
		O = d
		cG = A
		aB = gC
		goto n
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c+184)))
	aY = base.B2i32(gD <= 0)
	goto ab
ac:
	if aY != 0 {
		i = d
		av = A
		U = aY
		goto e
	}
	dw = base.B2i32(uint32(d) < 3728)
	if uint32(d) < 3728 {
		i = d
		av = A
		U = dw
		goto e
	}
	if A != 0 {
		i = d
		av = A
		U = dw
		goto e
	}
	as = int32(uint32(d)>>4) - 232
	dx = base.B2i32(9 < uint32(as))
	if 9 < uint32(as) {
		i = d
		av = as
		U = dx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = as
	at = f + 16
	aZ = as
	a0 = dx
	goto ad
ae:
	aa = 0
	gG = m.G1
	if gG == 2 {
		goto bx
	}
	D = c
	au = aa
	b5 = 16861622
	a1 = at
	b6 = aa
	dz = aa
	dA = aa
	dB = aa
	b7 = aa
by:
	gU = m.G1
	if gU == 2 {
		goto bz
	}
	b8 = aa
bA:
	g1 = m.G1
	if g1 == 0 {
		goto bB
	}
	a2 = au
	a3 = dz
	b9 = dA
	ca = dB
bC:
	g8 = m.G1
	dF = 0
	if base.B2i32(g8 == dF)|base.B2i32(b8 == dF) != 0 {
		goto bD
	}
	dG = a2
bE:
	hb = m.G1
	if hb == 0 {
		goto bF
	}
	a4 = D
	cb = dG
	cc = b6
	cd = b7
bG:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(b8 == 1) != 0 {
		goto bH
	}
	dK = a4
bI:
	hj = m.G1
	if hj == 0 {
		goto bJ
	}
p:
	ht = m.G1
	if ht == 1 {
		s = c
		t = at
		u = g
		v = e
		w = aZ
		x = f
		y = a0
		z = 0
		goto a
	}
	goto af
bx:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 36
	gK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(L)))
	gM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(L)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(L)+24))
	gR = *(*int32)(unsafe.Add(a, uint32(L)+28))
	gS = *(*int32)(unsafe.Add(a, uint32(L)+32))
	gT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	D = gL
	au = gT
	b5 = gM
	a1 = gN
	b6 = gO
	dz = gP
	dA = gQ
	dB = gR
	b7 = gS
	goto by
q:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = dP
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = ca
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = dO
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 36
	goto p
bz:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	b8 = g0
	goto bA
bB:
	g2 = m.G0
	dC = g2 - 16
	m.G0 = dC
	if au != 0 {
		goto bK
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(D+40)))
	g5 = *(*int32)(unsafe.Add(a, uint32(D+36)))
	dD = g4 - g5
	dE = D + 116
bL:
	g6 = *(*int32)(unsafe.Add(a, uint32(dE)))
	g7 = *(*int32)(unsafe.Add(a, uint32(D+148)))
	a2 = g7
	a3 = dC
	b9 = dD
	ca = g6
	goto bC
bK:
	g3 = *(*int32)(unsafe.Add(a, uint32(au+12)))
	dD = g3
	dE = au + 8
	goto bL
bD:
	m.StepsLeft = b - 1
	g9 = Fn1903(m, a2)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		dL = D
		dM = a2
		dN = b6
		dO = b7
		dP = 0
		goto q
	}
	dG = g9
	goto bE
bF:
	dH = D + 208
	hc = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = hc | 512
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a1
	dI = D + 212
	hd = *(*int32)(unsafe.Add(a, uint32(dI)))
	he = *(*int32)(unsafe.Add(a, uint32(D+124)))
	hf = *(*int32)(unsafe.Add(a, uint32(D+128)))
	a4 = hf
	cb = dI
	cc = hd
	cd = he
	goto bG
bH:
	m.StepsLeft = b - 1
	hh = Fn1015(m, cc, cd, ca, b9, a4, b5, a1)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	hi = m.G1
	if hi == dJ {
		dL = a4
		dM = cb
		dN = cc
		dO = cd
		dP = dJ
		goto q
	}
	dK = hh
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(cb))) = dK
	m.G0 = a3 + 16
	goto p
ag:
	dQ = *(*int32)(unsafe.Add(a, uint32(c+100)))
	ce = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if uint32(ce) < 2 {
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	if dR <= 0 {
		goto r
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ce)))
	dS = dR
	cf = hw
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if i == hx {
		ci = 1
		goto s
	}
	dT = dS - 1
	if dT != 0 {
		dS = dT
		cf = cf + 4
		goto bM
	}
r:
	cg = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	if uint32(cg) < 2 {
		goto t
	}
	dU = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	if dU <= 0 {
		goto t
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cg)))
	dV = dU
	ch = hy
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if i == hz {
		ci = 1
		goto s
	}
	dW = dV - 1
	if dW != 0 {
		dV = dW
		ch = ch + 4
		goto bN
	}
t:
	ci = 0
s:
	a5 = ci
	goto ah
ai:
	if a5 != 0 {
		cF = a5
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c+100)))
	cj = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	if 2 <= uint32(cj) {
		goto bO
	}
	d4 = cj
bP:
	d5 = 0
	if d4 != 1 {
		cq = d5
		goto f
	}
	if uint32(i) < 3728 {
		goto u
	}
	if i&14 != 0 {
		goto u
	}
	if 4294967285 < uint32(int32(uint32(i)>>4)-242) {
		cq = d5
		goto f
	}
u:
	cn = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	if d6 == cn {
		cp = cn
		goto v
	}
	d7 = d6
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d7+8)))
	d8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d9 = 4
	if base.B2i32(uint32(d9) <= uint32(d8-d9))&base.B2i32(d8 != 2) != 0 {
		cp = cn
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a7+148)))
	if ea == 0 {
		goto w
	}
	hH = *(*int32)(unsafe.Add(a, uint32(a7+104)))
	eb = ea
	co = hH
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(co)))
	if i != hI {
		goto bS
	}
	cp = 1
v:
	a8 = cp
x:
	if a8 != 0 {
		cF = a8
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+100)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	if ef == 0 {
		eh = ee
		goto y
	}
	cr = ee
	cs = ef
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	if 2 <= uint32(a9) {
		goto bU
	}
	if a9 != 1 {
		ba = cr
		bb = cs
		goto z
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c+204)))
	m.StepsLeft = b - 1
	hL = Fn2262(m, i, hK)
	a = m.M
	b = m.StepsLeft
	ai = hL
g:
	if ai != 0 {
		aG = i
		cV = ai
		bw = U
		goto o
	}
	cv = ai
	goto aj
f:
	a8 = cq
	goto x
bV:
	cq = 1
	goto f
bO:
	hB = *(*int32)(unsafe.Add(a, uint32(dX)))
	a6 = cj
	aw = hB
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aw) < 2 {
		goto A
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if dY <= 0 {
		goto A
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aw)))
	ck = hC
	dZ = dY
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ck)))
	if i == hD {
		goto bY
	}
	d0 = dZ - 1
	if d0 != 0 {
		ck = ck + 4
		dZ = d0
		goto bX
	}
A:
	d1 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if 0 < d1 {
		goto bZ
	}
b0:
	cm = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	hG = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if 1 < uint32(cm) {
		a6 = cm
		aw = hG
		goto bW
	}
	d4 = cm
	goto bP
bY:
	a8 = 1
	goto x
bZ:
	hE = *(*int32)(unsafe.Add(a, uint32(a6)))
	cl = 0
	d2 = d1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cl+hE)))
	if hF == i {
		goto bV
	}
	d3 = d2 - 1
	if d3 != 0 {
		cl = cl + 4
		d2 = d3
		goto b1
	}
	goto b0
w:
	hJ = *(*int32)(unsafe.Add(a, uint32(a7+112)))
	d7 = hJ
	goto bQ
bS:
	ec = eb - 1
	if ec != 0 {
		eb = ec
		co = co + 4
		goto bR
	}
	goto w
z:
	if uint32(ba) < 2 {
		goto B
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if ei <= 0 {
		goto B
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ba)))
	ej = ei
	ct = hM
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if i == hN {
		goto b3
	}
	ek = ej - 1
	if ek != 0 {
		ej = ek
		ct = ct + 4
		goto b2
	}
B:
	if uint32(bb) < 2 {
		goto C
	}
	el = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	if el <= 0 {
		goto C
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bb)))
	cu = hO
	em = el
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if i == hP {
		goto b5
	}
	en = em - 1
	if en != 0 {
		cu = cu + 4
		em = en
		goto b4
	}
C:
	ai = 0
	goto g
y:
	ba = eh
	bb = 0
	goto z
bU:
	eg = *(*int32)(unsafe.Add(a, uint32(cr+12)))
	if a9 != 0 {
		cr = eg
		cs = a9
		goto bT
	}
	eh = eg
	goto y
b3:
	ai = 1
	goto g
b5:
	ai = 1
	goto g
ak:
	bc = 0
	hR = m.G1
	if hR == 2 {
		goto b6
	}
	ab = c
	V = i
	eo = bc
	bd = bc
	ep = bc
b7:
	h1 = m.G1
	if h1 == 2 {
		goto b8
	}
	be = bc
b9:
	h8 = m.G1
	if h8 == 0 {
		goto ca
	}
	bf = eo
	ay = ep
cb:
	ia = m.G1
	if ia == 0 {
		goto cc
	}
	cw = bf
	cx = bd
cd:
	ib = m.G1
	et = 0
	if base.B2i32(ib == et)|base.B2i32(be == et) != 0 {
		goto ce
	}
cf:
	bg = cw
	bh = cx
h:
	id = m.G1
	if id == 0 {
		goto cg
	}
	bi = bg
	bj = bh
ch:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(be == 1) != 0 {
		goto ci
	}
cj:
	ij = m.G1
	if ij == 0 {
		goto ck
	}
	cy = V
	cz = bi
cl:
	il = m.G1
	if il == 0 {
		goto cm
	}
	cA = cz
cn:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(be == 2) != 0 {
		goto co
	}
D:
	ip = m.G1
	if ip == 0 {
		goto cp
	}
E:
	ey = 1
	iz = m.G1
	if iz == ey {
		s = c
		t = i
		u = g
		v = e
		w = cv
		x = f
		y = U
		z = ey
		goto a
	}
	goto al
b6:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 20
	hV = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(ax)))
	hX = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	ab = hW
	V = hX
	eo = hY
	bd = h0
	ep = hZ
	goto b7
i:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = cE
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ab
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = cD
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 20
	goto E
b8:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	be = h7
	goto b9
ca:
	h9 = m.G0
	eq = h9 - 16
	m.G0 = eq
	bf = base.B2i32(uint32(V) < 3728)
	ay = eq
	goto cb
cc:
	if bf != 0 {
		bg = bf
		bh = bd
		goto h
	}
	er = V & 14
	if er != 0 {
		bg = er
		bh = bd
		goto h
	}
	az = int32(uint32(V)>>4) - 232
	es = base.B2i32(9 < uint32(az))
	if 9 < uint32(az) {
		bg = az
		bh = es
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	cw = az
	cx = es
	goto cd
ce:
	eu = 0
	m.StepsLeft = b - 1
	Fn3692(m, ab, eu, 16809880, ay)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		cB = V
		cC = cw
		cD = cx
		cE = eu
		goto i
	}
	goto cf
cg:
	ev = ab + 100
	ie = *(*int32)(unsafe.Add(a, uint32(ev)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie+4)))
	bi = ev
	bj = ig
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn3776(m, ab, 15032, 16795766, bj, V)
	a = m.M
	b = m.StepsLeft
	ew = 1
	ii = m.G1
	if ii == ew {
		cB = V
		cC = bi
		cD = bj
		cE = ew
		goto i
	}
	goto cj
ck:
	ik = *(*int32)(unsafe.Add(a, uint32(bi)))
	ex = *(*int32)(unsafe.Add(a, uint32(ik+8)))
	cy = ex
	cz = base.B2i32(ex == 0)
	goto cl
cm:
	if cz != 0 {
		goto D
	}
	im = *(*int32)(unsafe.Add(a, uint32(ab+116)))
	cA = im
	goto cn
co:
	m.StepsLeft = b - 1
	Fn3776(m, ab, 15034, 16857569, cy, cA)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		cB = cy
		cC = cA
		cD = bj
		cE = 2
		goto i
	}
	goto D
cp:
	m.G0 = ay + 16
	goto E
am:
	iB = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bk = iB
	goto an
ao:
	m.StepsLeft = b - 1
	iD = Fn2626(m, bk, 26, 32)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		s = c
		t = i
		u = g
		v = e
		w = bk
		x = f
		y = U
		z = 2
		goto a
	}
	l = iD
	goto ap
aq:
	f3 = 0
	*(*int64)(unsafe.Add(a, uint32(l+4))) = f3
	*(*int64)(unsafe.Add(a, uint32(l+12))) = f3
	*(*int32)(unsafe.Add(a, uint32(l+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = 6656
	mT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l+12))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l+4))) = mU
	*(*int32)(unsafe.Add(a, uint32(l+28))) = g
	*(*int32)(unsafe.Add(a, uint32(l+24))) = i
	ez = c + 176
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(l+20))) = eA
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA + 1
	iG = *(*int32)(unsafe.Add(a, uint32(l)))
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l))) = iG&32767 | iH<<15
	af = l
	ag = f
	goto c
ar:
	eB = *(*int32)(unsafe.Add(a, uint32(c+100)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	if eD == 0 {
		eF = eC
		goto F
	}
	cH = eC
	cI = eD
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	if 2 <= uint32(bl) {
		goto cr
	}
	if bl != 1 {
		bm = cH
		bn = cI
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c+204)))
	m.StepsLeft = b - 1
	iK = Fn2262(m, O, iJ)
	a = m.M
	b = m.StepsLeft
	aj = iK
j:
	if aj != 0 {
		aG = O
		cV = aj
		bw = aB
		goto o
	}
	cL = aj
	goto as
G:
	if uint32(bm) < 2 {
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if eG <= 0 {
		goto H
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bm)))
	eH = eG
	cJ = iL
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if O == iM {
		goto ct
	}
	eI = eH - 1
	if eI != 0 {
		eH = eI
		cJ = cJ + 4
		goto cs
	}
H:
	if uint32(bn) < 2 {
		goto I
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if eJ <= 0 {
		goto I
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bn)))
	cK = iN
	eK = eJ
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if O == iO {
		goto cv
	}
	eL = eK - 1
	if eL != 0 {
		cK = cK + 4
		eK = eL
		goto cu
	}
I:
	aj = 0
	goto j
F:
	bm = eF
	bn = 0
	goto G
cr:
	eE = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	if bl != 0 {
		cH = eE
		cI = bl
		goto cq
	}
	eF = eE
	goto F
ct:
	aj = 1
	goto j
cv:
	aj = 1
	goto j
at:
	bo = 0
	iQ = m.G1
	if iQ == 2 {
		goto cw
	}
	ac = c
	W = O
	eM = bo
	bp = bo
	eN = bo
cx:
	i0 = m.G1
	if i0 == 2 {
		goto cy
	}
	bq = bo
cz:
	i7 = m.G1
	if i7 == 0 {
		goto cA
	}
	br = eM
	aD = eN
cB:
	i9 = m.G1
	if i9 == 0 {
		goto cC
	}
	cM = br
	cN = bp
cD:
	ja = m.G1
	eR = 0
	if base.B2i32(ja == eR)|base.B2i32(bq == eR) != 0 {
		goto cE
	}
cF:
	bs = cM
	bt = cN
k:
	jc = m.G1
	if jc == 0 {
		goto cG
	}
	bu = bs
	bv = bt
cH:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(bq == 1) != 0 {
		goto cI
	}
cJ:
	jh = m.G1
	if jh == 0 {
		goto cK
	}
	cO = W
	cP = bu
cL:
	jj = m.G1
	if jj == 0 {
		goto cM
	}
	cQ = cP
cN:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(bq == 2) != 0 {
		goto cO
	}
J:
	jn = m.G1
	if jn == 0 {
		goto cP
	}
K:
	jx = m.G1
	if jx == 1 {
		s = c
		t = O
		u = g
		v = e
		w = cL
		x = f
		y = aB
		z = 3
		goto a
	}
	goto au
cw:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 20
	iU = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(aC)))
	iW = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	ac = iV
	W = iW
	eM = iX
	bp = iZ
	eN = iY
	goto cx
l:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = cU
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ac
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = cT
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 20
	goto K
cy:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	bq = i6
	goto cz
cA:
	i8 = m.G0
	eO = i8 - 16
	m.G0 = eO
	br = base.B2i32(uint32(W) < 3728)
	aD = eO
	goto cB
cC:
	if br != 0 {
		bs = br
		bt = bp
		goto k
	}
	eP = W & 14
	if eP != 0 {
		bs = eP
		bt = bp
		goto k
	}
	aE = int32(uint32(W)>>4) - 232
	eQ = base.B2i32(9 < uint32(aE))
	if 9 < uint32(aE) {
		bs = aE
		bt = eQ
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	cM = aE
	cN = eQ
	goto cD
cE:
	eS = 0
	m.StepsLeft = b - 1
	Fn3692(m, ac, eS, 16809880, aD)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		cR = W
		cS = cM
		cT = cN
		cU = eS
		goto l
	}
	goto cF
cG:
	eT = ac + 100
	jd = *(*int32)(unsafe.Add(a, uint32(eT)))
	je = *(*int32)(unsafe.Add(a, uint32(jd+4)))
	bu = eT
	bv = je
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn3776(m, ac, 15032, 16795766, bv, W)
	a = m.M
	b = m.StepsLeft
	eU = 1
	jg = m.G1
	if jg == eU {
		cR = W
		cS = bu
		cT = bv
		cU = eU
		goto l
	}
	goto cJ
cK:
	ji = *(*int32)(unsafe.Add(a, uint32(bu)))
	eV = *(*int32)(unsafe.Add(a, uint32(ji+8)))
	cO = eV
	cP = base.B2i32(eV == 0)
	goto cL
cM:
	if cP != 0 {
		goto J
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ac+116)))
	cQ = jk
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn3776(m, ac, 15034, 16857569, cO, cQ)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		cR = cO
		cS = cQ
		cT = bv
		cU = 2
		goto l
	}
	goto J
cP:
	m.G0 = aD + 16
	goto K
av:
	jz = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bx = jz
	goto aw
ax:
	m.StepsLeft = b - 1
	jB = Fn2626(m, bx, 25, 32)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		s = c
		t = aG
		u = g
		v = e
		w = bx
		x = f
		y = bw
		z = 4
		goto a
	}
	n = jB
	goto ay
az:
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(n+4))) = f4
	*(*int64)(unsafe.Add(a, uint32(n+12))) = f4
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = 6400
	mV = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n+12))) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n+4))) = mW
	*(*int32)(unsafe.Add(a, uint32(n+28))) = g
	*(*int32)(unsafe.Add(a, uint32(n+24))) = aG
	eW = c + 176
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = eX
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX + 1
	jE = *(*int32)(unsafe.Add(a, uint32(n)))
	jF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(n))) = jE&32767 | jF<<15
	af = n
	ag = f
	goto c
aB:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+192))))
	jH = base.B2i32(bz&8 == 0)
	if bz&8 == 0 {
		aO = c
		bO = by
		bP = g
		am = e
		fu = jH
		bQ = f
		bR = bz
		c9 = h
		goto aV
	}
	k = c
	X = by
	J = g
	r = e
	K = 16785643
	B = f
	F = bz
	G = h
	goto b
aD:
	jJ = m.G1
	if jJ == 2 {
		goto cQ
	}
	aJ = bA
cR:
	jQ = m.G1
	if jQ == 2 {
		goto cS
	}
	e0 = 0
cT:
	jX = m.G1
	if jX == 0 {
		goto cU
	}
	bB = aJ
cV:
	jY = m.G1
	e2 = 0
	if base.B2i32(jY == e2)|base.B2i32(e0 == e2) != 0 {
		goto cW
	}
	e4 = bB
cX:
	j1 = m.G1
	if j1 == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	kc = m.G1
	if kc == 1 {
		s = c
		t = bA
		u = g
		v = e
		w = aH
		x = f
		y = aI
		z = 5
		goto a
	}
	aK = e6
	goto aE
cQ:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	aJ = jP
	goto cR
cZ:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = e3
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	e5 = 4
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + e5
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = bB
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + e5
	e6 = 0
	goto L
cS:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	e0 = jW
	goto cT
cU:
	if 170 < uint32(aJ) {
		goto c0
	}
	e1 = aJ
c1:
	bB = e1
	goto cV
c0:
	e1 = int32(uint32(aJ) >> 4)
	goto c1
cW:
	e3 = 0
	m.StepsLeft = b - 1
	jZ = Fn4333(m, bB, e3)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		goto cZ
	}
	e4 = jZ
	goto cX
cY:
	e6 = e4
	goto L
aF:
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	goto aG
aH:
	ad = 0
	kf = m.G1
	if kf == 2 {
		goto c2
	}
	E = c
	aL = ad
	cW = 16789383
	bC = f
	cX = ad
	e7 = ad
	e8 = ad
	e9 = ad
	cY = ad
c3:
	kt = m.G1
	if kt == 2 {
		goto c4
	}
	cZ = ad
c5:
	kA = m.G1
	if kA == 0 {
		goto c6
	}
	bD = aL
	bE = e7
	c0 = e8
	c1 = e9
c7:
	kH = m.G1
	fd = 0
	if base.B2i32(kH == fd)|base.B2i32(cZ == fd) != 0 {
		goto c8
	}
	fe = bD
c9:
	kK = m.G1
	if kK == 0 {
		goto da
	}
	bF = E
	c2 = fe
	c3 = cX
	c4 = cY
db:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(cZ == 1) != 0 {
		goto dc
	}
	fi = bF
dd:
	kS = m.G1
	if kS == 0 {
		goto de
	}
M:
	k2 = m.G1
	if k2 == 1 {
		s = c
		t = aK
		u = g
		v = e
		w = aH
		x = f
		y = aI
		z = 6
		goto a
	}
	goto aI
c2:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 36
	kj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(P)))
	kl = *(*int32)(unsafe.Add(a, uint32(P)+8))
	km = *(*int32)(unsafe.Add(a, uint32(P)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(P)+20))
	kp = *(*int32)(unsafe.Add(a, uint32(P)+24))
	kq = *(*int32)(unsafe.Add(a, uint32(P)+28))
	kr = *(*int32)(unsafe.Add(a, uint32(P)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(P)+4))
	E = kk
	aL = ks
	cW = kl
	bC = km
	cX = kn
	e7 = ko
	e8 = kp
	e9 = kq
	cY = kr
	goto c3
N:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = fn
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = fj
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = fl
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = c0
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = c1
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = fm
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 36
	goto M
c4:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	cZ = kz
	goto c5
c6:
	kB = m.G0
	fa = kB - 16
	m.G0 = fa
	if aL != 0 {
		goto df
	}
	kD = *(*int32)(unsafe.Add(a, uint32(E+40)))
	kE = *(*int32)(unsafe.Add(a, uint32(E+36)))
	fb = kD - kE
	fc = E + 116
dg:
	kF = *(*int32)(unsafe.Add(a, uint32(fc)))
	kG = *(*int32)(unsafe.Add(a, uint32(E+148)))
	bD = kG
	bE = fa
	c0 = fb
	c1 = kF
	goto c7
df:
	kC = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	fb = kC
	fc = aL + 8
	goto dg
c8:
	m.StepsLeft = b - 1
	kI = Fn1903(m, bD)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		fj = E
		fk = bD
		fl = cX
		fm = cY
		fn = 0
		goto N
	}
	fe = kI
	goto c9
da:
	ff = E + 208
	kL = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = kL | 512
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bC
	fg = E + 212
	kM = *(*int32)(unsafe.Add(a, uint32(fg)))
	kN = *(*int32)(unsafe.Add(a, uint32(E+124)))
	kO = *(*int32)(unsafe.Add(a, uint32(E+128)))
	bF = kO
	c2 = fg
	c3 = kM
	c4 = kN
	goto db
dc:
	m.StepsLeft = b - 1
	kQ = Fn1015(m, c3, c4, c1, c0, bF, cW, bC)
	a = m.M
	b = m.StepsLeft
	fh = 1
	kR = m.G1
	if kR == fh {
		fj = bF
		fk = c2
		fl = c3
		fm = c4
		fn = fh
		goto N
	}
	fi = kQ
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(c2))) = fi
	m.G0 = bE + 16
	goto M
aK:
	k5 = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	bJ = k5
	goto aL
aM:
	m.StepsLeft = b - 1
	k7 = Fn2626(m, bJ, 27, 32)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		s = aM
		t = bG
		u = bH
		v = ak
		w = bJ
		x = bI
		y = c5
		z = 7
		goto a
	}
	o = k7
	goto aN
aO:
	f5 = 0
	*(*int64)(unsafe.Add(a, uint32(o+4))) = f5
	*(*int64)(unsafe.Add(a, uint32(o+12))) = f5
	*(*int32)(unsafe.Add(a, uint32(o+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = 6912
	mX = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(o+12))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(o+4))) = mY
	*(*int32)(unsafe.Add(a, uint32(o+28))) = bH
	*(*int32)(unsafe.Add(a, uint32(o+24))) = bG
	fp = aM + 176
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = fq
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq + 1
	la = *(*int32)(unsafe.Add(a, uint32(o)))
	lb = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = la&32767 | lb<<15
	af = o
	ag = bI
	goto c
aQ:
	ld = *(*int32)(unsafe.Add(a, uint32(aN+172)))
	bN = ld
	goto aR
aS:
	m.StepsLeft = b - 1
	lf = Fn2626(m, bN, 28, 32)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		s = aN
		t = bK
		u = bL
		v = al
		w = bN
		x = bM
		y = c7
		z = 8
		goto a
	}
	p = lf
	goto aT
aU:
	f6 = 0
	*(*int64)(unsafe.Add(a, uint32(p+4))) = f6
	*(*int64)(unsafe.Add(a, uint32(p+12))) = f6
	*(*int32)(unsafe.Add(a, uint32(p+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = 7168
	mZ = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(p+12))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(p+4))) = m0
	*(*int32)(unsafe.Add(a, uint32(p+28))) = bL
	*(*int32)(unsafe.Add(a, uint32(p+24))) = bK
	fs = aN + 176
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(p+20))) = ft
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft + 1
	li = *(*int32)(unsafe.Add(a, uint32(p)))
	lj = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = li&32767 | lj<<15
	af = p
	ag = bM
	goto c
aW:
	ll = *(*int32)(unsafe.Add(a, uint32(aO+172)))
	bS = ll
	goto aX
aY:
	m.StepsLeft = b - 1
	ln = Fn2626(m, bS, 29, 40)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		s = aO
		t = bO
		u = bP
		v = am
		w = bS
		x = bQ
		y = bR
		z = 9
		goto a
	}
	j = ln
	goto aZ
a0:
	f7 = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = f7
	*(*int64)(unsafe.Add(a, uint32(j+12))) = f7
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 7424
	m1 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = m2
	*(*int32)(unsafe.Add(a, uint32(j+36))) = int32(uint32(bR)>>5) & 3
	*(*int32)(unsafe.Add(a, uint32(j+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+28))) = bP
	*(*int32)(unsafe.Add(a, uint32(j+24))) = bO
	fv = aO + 176
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = fw
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw + 1
	lq = *(*int32)(unsafe.Add(a, uint32(j)))
	lr = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(j))) = lq&32767 | lr<<15
	af = j
	ag = bQ
	goto c
a2:
	lt = *(*int32)(unsafe.Add(a, uint32(aP+172)))
	bW = lt
	goto a3
a4:
	m.StepsLeft = b - 1
	lv = Fn2626(m, bW, 30, 32)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		s = aP
		t = bT
		u = bU
		v = an
		w = bW
		x = bV
		y = da
		z = 10
		goto a
	}
	q = lv
	goto a5
a6:
	f8 = 0
	*(*int64)(unsafe.Add(a, uint32(q+4))) = f8
	*(*int64)(unsafe.Add(a, uint32(q+12))) = f8
	*(*int32)(unsafe.Add(a, uint32(q+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = 7680
	m3 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(q+12))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(q+4))) = m4
	*(*int32)(unsafe.Add(a, uint32(q+28))) = bU
	*(*int32)(unsafe.Add(a, uint32(q+24))) = bT
	fy = aP + 176
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(q+20))) = fz
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz + 1
	ly = *(*int32)(unsafe.Add(a, uint32(q)))
	lz = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ly&32767 | lz<<15
	af = q
	ag = bV
	goto c
a8:
	fI = fE
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = K
	bX = B + 32
	goto bb
bc:
	ao = 0
	lD = m.G1
	if lD == 2 {
		goto dh
	}
	H = k
	aQ = r
	dc = 16804314
	bY = bX
	dd = ao
	fJ = ao
	fK = ao
	fL = ao
	de = ao
di:
	lR = m.G1
	if lR == 2 {
		goto dj
	}
	df = ao
dk:
	lY = m.G1
	if lY == 0 {
		goto dl
	}
	bZ = aQ
	b0 = fJ
	dg = fK
	dh = fL
dm:
	l9 = m.G1
	fP = 0
	if base.B2i32(l9 == fP)|base.B2i32(df == fP) != 0 {
		goto dn
	}
	fQ = bZ
do:
	mc = m.G1
	if mc == 0 {
		goto dp
	}
	b1 = H
	di = fQ
	dj = dd
	dk = de
dq:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(df == 1) != 0 {
		goto dr
	}
	fU = b1
ds:
	mk = m.G1
	if mk == 0 {
		goto dt
	}
O:
	mu = m.G1
	if mu == 1 {
		s = k
		t = bX
		u = J
		v = r
		w = K
		x = B
		y = F
		z = 11
		goto a
	}
	goto bd
dh:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 36
	lH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(R)))
	lJ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(R)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(R)+16))
	lM = *(*int32)(unsafe.Add(a, uint32(R)+20))
	lN = *(*int32)(unsafe.Add(a, uint32(R)+24))
	lO = *(*int32)(unsafe.Add(a, uint32(R)+28))
	lP = *(*int32)(unsafe.Add(a, uint32(R)+32))
	lQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	H = lI
	aQ = lQ
	dc = lJ
	bY = lK
	dd = lL
	fJ = lM
	fK = lN
	fL = lO
	de = lP
	goto di
P:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = fZ
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(S))) = fV
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = fX
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = b0
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = fY
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 36
	goto O
dj:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	df = lX
	goto dk
dl:
	lZ = m.G0
	fM = lZ - 16
	m.G0 = fM
	if aQ != 0 {
		goto du
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(H+40)))
	l6 = *(*int32)(unsafe.Add(a, uint32(H+36)))
	fN = l5 - l6
	fO = H + 116
dv:
	l7 = *(*int32)(unsafe.Add(a, uint32(fO)))
	l8 = *(*int32)(unsafe.Add(a, uint32(H+148)))
	bZ = l8
	b0 = fM
	dg = fN
	dh = l7
	goto dm
du:
	l4 = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	fN = l4
	fO = aQ + 8
	goto dv
dn:
	m.StepsLeft = b - 1
	ma = Fn1903(m, bZ)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		fV = H
		fW = bZ
		fX = dd
		fY = de
		fZ = 0
		goto P
	}
	fQ = ma
	goto do
dp:
	fR = H + 208
	md = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = md | 512
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = bY
	fS = H + 212
	me = *(*int32)(unsafe.Add(a, uint32(fS)))
	mf = *(*int32)(unsafe.Add(a, uint32(H+124)))
	mg = *(*int32)(unsafe.Add(a, uint32(H+128)))
	b1 = mg
	di = fS
	dj = me
	dk = mf
	goto dq
dr:
	m.StepsLeft = b - 1
	mi = Fn1015(m, dj, dk, dh, dg, b1, dc, bY)
	a = m.M
	b = m.StepsLeft
	fT = 1
	mj = m.G1
	if mj == fT {
		fV = b1
		fW = di
		fX = dj
		fY = dk
		fZ = fT
		goto P
	}
	fU = mi
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(di))) = fU
	m.G0 = b0 + 16
	goto O
be:
	b2 = *(*int32)(unsafe.Add(a, uint32(k+116)))
	f0 = *(*int32)(unsafe.Add(a, uint32(r)))
	mw = base.B2i32(b2 != f0)
	if b2 != f0 {
		ae = k
		aS = mw
		aT = J
		Y = r
		ap = b2
		aq = B
		aU = F
		aV = G
		goto d
	}
	mx = *(*int32)(unsafe.Add(a, uint32(k+28)))
	my = *(*int32)(unsafe.Add(a, uint32(k+212)))
	b3 = my
	b4 = mx
	aR = b2
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn3778(m, aR, b3, r, aR, b4)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		s = k
		t = b3
		u = b4
		v = r
		w = aR
		x = B
		y = F
		z = 12
		goto a
	}
	goto bh
bi:
	mC = *(*int32)(unsafe.Add(a, uint32(ae+172)))
	dl = mC
	goto bj
bk:
	m.StepsLeft = b - 1
	mE = Fn2626(m, dl, 108, 24)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		s = ae
		t = dl
		u = aT
		v = Y
		w = ap
		x = aq
		y = aU
		z = 13
		goto a
	}
	I = mE
	goto bl
bm:
	f9 = 0
	*(*int64)(unsafe.Add(a, uint32(I+4))) = f9
	*(*int64)(unsafe.Add(a, uint32(I+12))) = f9
	*(*int32)(unsafe.Add(a, uint32(I+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(I))) = 27648
	m5 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(I+12))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(I+4))) = m6
	f1 = ae + 176
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(I+20))) = f2
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2 + 1
	mH = *(*int32)(unsafe.Add(a, uint32(I)))
	mI = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(I))) = mH&32767 | mI<<15
	goto bn
bo:
	m.G0 = ag + 48
	m.StepsLeft = b
	return af
}
func Fn4213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, fE, fF, fG, fH, fI, B, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, N, C, c, da, ay, bN, v, db, r, e, fT, fU, fV, fW, fX int32
	var fY, fZ, f, f0, f1, aO, bO, aP, d, f2, bP, ab, aQ, f3, dc, dd int32
	var de, bQ, bR, f4, df, f5, f6, bS, f7, w, bT, f8, f9, dg, ga, s int32
	var gb, ac, gc, gd, aR, ge, dh, gf, gg, di, dj, gh, gi, gj, bU, O int32
	var P, aS, gk, gl, gm, aT, gn, gp, dk, aU, aV, gq, dl, dm, aW, aX int32
	var gr, dn, gs, gt, gu, do, aY, gv, dp, bV, dq, gw, gx, bW, gy, gz int32
	var gA, dr, aZ, a0, a1, gB, gC, gD, bX, gE, gF, ds, dt, a2, bY, bZ int32
	var gG, gH, gI, du, az, aA, Q, aB, ad, gJ, aC, aD, aE, gK, dv, gL int32
	var gM, a3, a4, dw, b0, a5, gN, a6, gO, gP, gQ, J, gR, ak, dx, gS int32
	var aF, gT, D, aG, b1, b2, gU, dy, b3, dz, b4, a7, dA, dB, al, gV int32
	var b5, gW, gX, gY, b6, dC, b7, b8, dD, dE, dF, dG, b9, dH, gZ, dI int32
	var dJ, dK, dL, ca, aH, cb, cc, cd, ce, g0, dM, dN, dO, dP, dQ, dR int32
	var dS, a8, a9, ba, bb, bc, bd, g1, cf, g2, g3, g4, g5, g6, cg, g7 int32
	var g8, g9, be, dT, dU, ha, hb, hc, hd, he, hf, hg, ch, hh, hi, hj int32
	var bf, ci, hk, dV, hl, hm, E, hn, ho, hp, dW, hq, hr, dX, hs, dY int32
	var dZ, d0, ht, hu, hv, hw, hx, hy, cj, hz, hA, hB, d1, hC, ck, hD int32
	var bg, bh, ae, bi, d2, bj, d3, hE, bk, bl, bm, hF, d4, hG, hH, d5 int32
	var d6, am, af, d7, cl, d8, cm, cn, hI, co, ag, bn, hJ, d9, ea, eb int32
	var cp, cq, hK, hL, hM, cr, hN, ah, cs, hO, an, ao, ap, hP, hQ, hR int32
	var aI, hS, hT, hU, ec, ct, ed, ee, ef, eg, aq, eh, ei, t, cu, aJ int32
	var hV, ar, ej, hW, bo, hX, as, bp, ek, hY, el, em, en, hZ, h0, eo int32
	var x, bq, cv, cw, F, cx, h1, ep, eq, y, z, cy, aK, aL, h2, br int32
	var h3, bs, h4, er, h5, es, et, eu, cz, cA, h6, h7, h8, R, h9, bt int32
	var ia, ib, ic, A, bu, ai, id, ev, ew, ie, cB, ig, ih, ii, ij, ik int32
	var cC, il, im, in, bv, ex, ey, io, ip, iq, ir, is, it, iu, cD, iv int32
	var iw, ix, bw, cE, iy, ez, iz, iA, G, iB, iC, iD, eA, iE, iF, eB int32
	var iG, eC, eD, eE, iH, iI, iJ, iK, iL, iM, cF, iN, iO, iP, eF, iQ int32
	var eG, eH, u, iR, bx, iS, S, iT, iU, iV, iW, iX, iY, eI, iZ, i0 int32
	var by, cG, i1, i2, i3, i4, i5, i6, i7, i8, eJ, i9, ja, eK, jb, jc int32
	var jd, je, jf, jg, jh, eL, ji, jj, jk, eM, jl, bz, jm, jn, eN, aM int32
	var jo, jp, jq, jr, js, jt, eO, ju, jv, bA, cH, jw, jx, jy, jz, jA int32
	var jB, jC, jD, eP, jE, jF, eQ, jG, jH, jI, jJ, jK, jL, jM, eR, jN int32
	var jO, jP, eS, jQ, bB, jR, eT, eU, aj, eV, jS, eW, eX, bC, bD, jT int32
	var jU, jV, jW, jX, jY, eY, jZ, j0, bE, cI, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, eZ, j9, ka, e0, kb, kc, kd, ke, kf, kg, kh, e1, ki, kj int32
	var kk, e2, kl, bF, km, e3, e4, at, aN, au, av, kn, cJ, e5, e6, e7 int32
	var e8, cK, cL, cM, cN, ko, e9, cO, cP, cQ, cR, cS, kp, fa, fb, fc int32
	var fd, aw, bG, bH, bI, ax, kq, fe, cT, kr, ff, fg, fh, fi, bJ, cU int32
	var cV, cW, cX, ks, fj, fk, cY, cZ, bK, c0, c1, c2, c3, kt, c4, ku int32
	var kv, kw, kx, ky, c5, kz, kA, kB, bL, fl, fm, kC, kD, kE, kF, kG int32
	var kH, kI, c6, kJ, kK, kL, bM, c7, kM, fn, kN, kO, H, kP, kQ, kR int32
	var fo, kS, kT, fp, kU, fq, fr, fs, kV, kW, kX, kY, kZ, k0, c8, k1 int32
	var k2, k3, ft, k4, fu, T, K, U, V, W, X, Y, Z, aa, k5, c9 int32
	var fv, fw, fx, fy, fz, fA, fB, fC, k6, fD, k7, k8, g, h, i, j int32
	var k, l, n, o, p, q, k9, la, lb, lc, ld, le, I, lf, lg, lh int32
	L = 0
	fE = m.G1
	if fE == 2 {
		goto t
	}
	N = l0
	C = l1
	c = l2
	da = L
	ay = L
	bN = L
	v = L
	db = L
	r = L
	e = L
u:
	fT = m.G1
	if fT == 2 {
		goto v
	}
	f = L
w:
	f0 = m.G1
	if f0 == 0 {
		goto x
	}
	aP = da
	d = db
y:
	f2 = m.G1
	if f2 == 0 {
		goto z
	}
	ab = aP
	aQ = bN
A:
	f3 = m.G1
	if f3 == 0 {
		goto B
	}
	bR = aQ
C:
	f4 = m.G1
	df = 0
	if base.B2i32(f4 == df)|base.B2i32(f == df) != 0 {
		goto D
	}
	bS = ab
E:
	f7 = m.G1
	if f7 == 0 {
		goto F
	}
G:
	w = bS
	bT = bR
H:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	s = bT
J:
	gb = m.G1
	if gb != 0 {
		goto K
	}
	ac = base.B2i32(N != 1)
L:
	gc = m.G1
	if gc == 0 {
		goto M
	}
	aR = N
N:
	ge = m.G1
	if ge == 0 {
		goto O
	}
	O = aR
	P = C
	aS = ac
P:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	aT = aS
R:
	gn = m.G1
	if gn == 0 {
		goto S
	}
	aU = w
	aV = aT
T:
	gq = m.G1
	if gq == 0 {
		goto U
	}
	aW = aU
	aX = aV
V:
	gr = m.G1
	if aW != 0 {
		goto W
	}
	dn = 1
X:
	if dn != 0 {
		goto Y
	}
	aY = aX
Z:
	gv = m.G1
	if gv == 0 {
		goto aa
	}
	aZ = aW
	a0 = aY
	a1 = v
ab:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
	bX = aZ
ad:
	gE = m.G1
	if gE == 0 {
		goto ae
	}
	dt = a0
af:
	a2 = bX
	bY = dt
	bZ = a1
ag:
	gG = m.G1
	if gG == 0 {
		goto ah
	}
	du = a2
ai:
	az = O
	aA = P
	Q = du
	aB = bY
	ad = bZ
c:
	gJ = m.G1
	if gJ == 0 {
		goto aj
	}
	aC = az
	aD = aA
	aE = aB
ak:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(f == 5) != 0 {
		goto al
	}
am:
	gM = m.G1
	if gM == 0 {
		ef = aC
		eg = aD
		aq = c
		eh = Q
		ei = aE
		t = s
		cu = ad
		aJ = r
		goto an
	}
	a3 = aC
	a4 = aD
	dw = Q
	b0 = aE
	a5 = ad
ao:
	gN = m.G1
	if gN != 0 {
		goto ap
	}
	a6 = d + 16
aq:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 6) != 0 {
		goto ar
	}
	J = b0
as:
	gR = m.G1
	if gR == 0 {
		goto at
	}
	a8 = a3
	a9 = a4
	ba = c
	bb = a6
	bc = s
	bd = a5
au:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 7) != 0 {
		goto av
	}
	ck = a9
aw:
	hD = m.G1
	if hD == 0 {
		T = a8
		K = ck
		U = ba
		V = bb
		W = J
		X = bc
		Y = bd
		Z = r
		aa = e
		goto b
	}
	bg = a8
	bh = ck
	ae = ba
	bi = bb
	d2 = J
	bj = bc
	d3 = bd
ax:
	hE = m.G1
	if hE == 0 {
		goto ay
	}
	bk = d2
	bl = d3
	bm = r
az:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 8) != 0 {
		goto aA
	}
aB:
	hH = m.G1
	if hH == 0 {
		goto aC
	}
	d5 = bg
	d6 = bh
aD:
	am = d5
	af = d6
	d7 = bi
	cl = bk
	d8 = bj
	cm = bl
	cn = bm
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = m.G1
	if hI == 0 {
		goto aF
	}
	ag = d7
	bn = d8
aG:
	hJ = m.G1
	if hJ == 0 {
		goto aH
	}
	cq = bn
aI:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 9) != 0 {
		goto aJ
	}
	cr = ag
aK:
	hN = m.G1
	if hN == 0 {
		goto aL
	}
aM:
	ah = cr
	cs = cq
aN:
	hO = m.G1
	if hO == 0 {
		goto aO
	}
	an = cl
	ao = cm
	ap = cn
aP:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(f == 10) != 0 {
		goto aQ
	}
	aI = cs
aR:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(f == 11) != 0 {
		goto aS
	}
aT:
	hU = m.G1
	if hU == 0 {
		goto aU
	}
	ed = am
	ee = af
aV:
	ef = ed
	eg = ee
	aq = ae
	eh = ah
	ei = an
	t = aI
	cu = ao
	aJ = ap
an:
	hV = m.G1
	if hV == 0 {
		goto aW
	}
	x = ef
	bq = eg
	cv = aq
	cw = eh
	F = ei
	cx = cu
aX:
	h1 = m.G1
	if h1 == 0 {
		goto aY
	}
	ep = cv
aZ:
	eq = bq
	y = ep
	z = cw
	cy = cx
	aK = aJ
	aL = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = m.G1
	if h2 != 0 {
		goto a1
	}
	br = base.B2i32(F == 0)
a2:
	h3 = m.G1
	if h3 == 0 {
		goto a3
	}
	cz = br
	cA = cy
a4:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 12) != 0 {
		goto a5
	}
	R = cz
a6:
	h9 = m.G1
	if h9 != 0 {
		goto a7
	}
	bt = base.B2i32(uint32(R) < 256)
a8:
	ia = m.G1
	if ia == 0 {
		goto a9
	}
	A = bt
	bu = aK
	ai = aL
ba:
	id = m.G1
	if id|bu == 0 {
		goto bb
	}
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(f == 13) != 0 {
		goto bc
	}
	eG = bu
bd:
	eH = R
	u = eG
be:
	iR = m.G1
	if iR != 0 {
		goto bf
	}
	bx = base.B2i32(ai == 0)
bg:
	iS = m.G1
	if iS == 0 {
		goto bh
	}
	S = bx
bi:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(f == 14) != 0 {
		goto bj
	}
	bz = ai
bk:
	jm = m.G1
	if jm == 0 {
		goto bl
	}
	aM = bz
bm:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 15) != 0 {
		goto bn
	}
	bB = A
bo:
	jR = m.G1
	if jR == 0 {
		goto bp
	}
	eU = S
	aj = bB
	eV = aM
bq:
	jS = m.G1
	if jS == 0 {
		goto br
	}
	bC = eU
	bD = eV
bs:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(f == 16) != 0 {
		goto bt
	}
	bF = aj
bu:
	km = m.G1
	if km == 0 {
		goto bv
	}
	e4 = bF
bw:
	at = bC
	aN = e4
	au = u
	av = bD
d:
	kn = m.G1
	if kn == 0 {
		goto bx
	}
	e7 = at
	e8 = aN
by:
	cK = e7
	cL = e8
	cM = au
	cN = av
e:
	ko = m.G1
	if ko != 0 {
		goto bz
	}
	e9 = y + 1
bA:
	cO = cK
	cP = e9
	cQ = cL
	cR = cM
	cS = cN
f:
	kp = m.G1
	if kp != 0 {
		goto bB
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	fb = fa
	fc = z + fa
bC:
	fd = fb
	aw = cP
	bG = cQ
	bH = cR
	bI = cS
	ax = fc
bD:
	kq = m.G1
	if kq == 0 {
		goto bE
	}
	cT = fd
bF:
	kr = m.G1
	if kr == 0 {
		goto bG
	}
	fg = x
bH:
	fh = fg
	fi = cT
	bJ = aw
	cU = ax
	cV = bG
	cW = bH
	cX = bI
bI:
	ks = m.G1
	if ks == 0 {
		goto bJ
	}
	cY = fh
	cZ = fi
	bK = bJ
	c0 = cU
	c1 = cV
	c2 = cW
	c3 = cX
bK:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(f == 17) != 0 {
		goto bL
	}
	fu = cZ
bM:
	T = cY
	K = fu
	U = bK
	V = c0
	W = F
	X = t
	Y = c1
	Z = c2
	aa = c3
b:
	k5 = m.G1
	if k5 == 0 {
		goto bN
	}
	c9 = T
	fv = K
	fw = U
	fx = V
	fy = W
	fz = X
	fA = Y
	fB = Z
	fC = aa
bO:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 18) != 0 {
		goto bP
	}
bQ:
	k8 = m.G1
	if k8 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 40
	fI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(B)))
	fK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	N = fJ
	C = fS
	c = fK
	da = fL
	ay = fM
	bN = fN
	v = fO
	db = fP
	r = fQ
	e = fR
	goto u
a:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = q
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = p
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 40
	m.StepsLeft = b
	return 0
v:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f = fZ
	goto w
x:
	f1 = m.G0
	aO = f1 - 288
	m.G0 = aO
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bO
	aP = base.B2i32(N <= bO)
	d = aO
	goto y
z:
	if aP != 0 {
		c9 = N
		fv = C
		fw = c
		fx = aP
		fy = ay
		fz = bN
		fA = v
		fB = r
		fC = e
		goto bO
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bP
	ab = bP
	aQ = base.B2i32(bP == 0)
	goto A
B:
	if aQ != 0 {
		bQ = aQ
		goto g
	}
	dc = ab & 3
	if dc != 0 {
		bQ = dc
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	de = base.B2i32(dd&31 == 5)
	if dd&31 == 5 {
		w = ab
		bT = de
		goto H
	}
	bQ = de
g:
	bR = bQ
	goto C
D:
	m.StepsLeft = b - 1
	f5 = Fn2845(m, ab, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		g = N
		h = C
		i = c
		j = ab
		k = ay
		l = bR
		n = v
		o = r
		p = e
		q = 0
		goto a
	}
	bS = f5
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bS
	goto G
I:
	m.StepsLeft = b - 1
	f9 = Fn631(m, c, w)
	a = m.M
	b = m.StepsLeft
	dg = 1
	ga = m.G1
	if ga == dg {
		g = N
		h = C
		i = c
		j = w
		k = ay
		l = bT
		n = v
		o = r
		p = e
		q = dg
		goto a
	}
	s = f9
	goto J
K:
	ac = ay
	goto L
M:
	if ac != 0 {
		bg = N
		bh = C
		ae = c
		bi = w
		d2 = ac
		bj = s
		d3 = v
		goto ax
	}
	gd = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aR = base.B2i32(gd != 1)
	goto N
O:
	if aR != 0 {
		az = aR
		aA = C
		Q = w
		aB = ac
		ad = v
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(s+12)))
	gf = base.B2i32(dh != 1)
	if dh != 1 {
		az = gf
		aA = C
		Q = w
		aB = ac
		ad = v
		goto c
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(s+71))))
	di = gg & 1
	if di != 0 {
		az = di
		aA = C
		Q = w
		aB = ac
		ad = v
		goto c
	}
	dj = w + 12
	gh = *(*int32)(unsafe.Add(a, uint32(s+60)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gi&32 != 0 {
		goto bS
	}
	bU = dj
bT:
	O = bU + 1
	P = bU
	aS = gh
	goto P
bS:
	gj = *(*int32)(unsafe.Add(a, uint32(dj)))
	bU = gj
	goto bT
Q:
	m.StepsLeft = b - 1
	gl = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, P, O, s)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		g = O
		h = P
		i = c
		j = w
		k = aS
		l = s
		n = v
		o = r
		p = e
		q = 2
		goto a
	}
	aT = gl
	goto R
S:
	gp = base.B2i32(aT == 0)
	if aT == 0 {
		az = O
		aA = P
		Q = w
		aB = gp
		ad = v
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = dk & 3145728
	aV = dk
	goto T
U:
	if aU != 0 {
		a2 = aU
		bY = aV
		bZ = v
		goto ag
	}
	dl = 127
	dm = int32(uint32(aV)>>22) & dl
	aW = base.B2i32(dm != dl)
	aX = dm
	goto V
W:
	dn = gr
	goto X
Y:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 3) != 0 {
		goto bU
	}
	do = aX
bV:
	aY = do
	goto Z
bU:
	m.StepsLeft = b - 1
	gt = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		g = O
		h = P
		i = c
		j = aW
		k = aX
		l = s
		n = v
		o = r
		p = e
		q = 3
		goto a
	}
	do = gt
	goto bV
aa:
	dp = c + 12
	bV = 0
	if aY < bV {
		bW = bV
		goto h
	}
	dq = aY & 16777215
	gw = *(*int32)(unsafe.Add(a, _consts[17]))
	if gw <= dq {
		bW = bV
		goto h
	}
	gx = *(*int32)(unsafe.Add(a, uint32(dq*12)+uint32(_consts[18])))
	bW = gx
h:
	gy = *(*int32)(unsafe.Add(a, uint32(c+8)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gz&32 != 0 {
		goto bW
	}
	dr = dp
bX:
	aZ = dr
	a0 = bW
	a1 = gy
	goto ab
bW:
	gA = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = gA
	goto bX
ac:
	m.StepsLeft = b - 1
	gC = Fn3992(m, aZ, a1, a0)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		g = O
		h = P
		i = c
		j = aZ
		k = a0
		l = s
		n = a1
		o = r
		p = e
		q = 4
		goto a
	}
	bX = gC
	goto ad
ae:
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	ds = gF&-3145729 | bX
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	dt = ds
	goto af
ah:
	gH = base.B2i32(a2 != 3145728)
	if a2 != 3145728 {
		a3 = O
		a4 = P
		dw = gH
		b0 = bY
		a5 = bZ
		goto ao
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = gI
	goto ai
aj:
	aC = d + 16
	aD = d + 12
	aE = d + 8
	goto ak
al:
	dv = 1
	m.StepsLeft = b - 1
	Fn4278(m, Q, aC, dv, aD, aE, s)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == dv {
		g = aC
		h = aD
		i = c
		j = Q
		k = aE
		l = s
		n = ad
		o = r
		p = e
		q = 5
		goto a
	}
	goto am
ap:
	a6 = dw
	goto aq
ar:
	m.StepsLeft = b - 1
	gP = Fn639(m, a4, a3, a6, s)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		g = a3
		h = a4
		i = c
		j = a6
		k = b0
		l = s
		n = a5
		o = r
		p = e
		q = 6
		goto a
	}
	J = gP
	goto as
at:
	ak = c + 12
	dx = 1
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = gS & 8192
	if aF != 0 {
		goto bY
	}
	D = ak
bZ:
	if D == 0 {
		T = ak
		K = dx
		U = c
		V = D
		W = J
		X = aF
		Y = a5
		Z = r
		aa = e
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b1 = base.B2i32(aG == 0)
	if aG == 0 {
		T = ak
		K = dx
		U = aG
		V = D
		W = J
		X = aF
		Y = b1
		Z = r
		aa = e
		goto b
	}
	b2 = 0
	if aF != 0 {
		goto b0
	}
	dy = ak
b1:
	b3 = dy + aG
	if uint32(D) < uint32(b3) {
		goto b2
	}
	dM = b2
	dN = aG
	dO = D
	dP = aF
	dQ = b1
b3:
	dR = 1
	dS = dM << (uint(dR) % 32)
	T = dS
	K = dS | dR
	U = dN
	V = dO
	W = J
	X = dP
	Y = dQ
	Z = r
	aa = e
	goto b
bY:
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	D = gT
	goto bZ
b4:
	a8 = g0
	a9 = aH
	ba = cb
	bb = cc
	bc = cd
	bd = ce
	goto au
b0:
	gU = *(*int32)(unsafe.Add(a, uint32(ak)))
	dy = gU
	goto b1
b2:
	dz = b3 - D
	b4 = dz & 3
	if uint32(D-b3) <= 4294967292 {
		goto b5
	}
	dD = b2
	dE = D
	dF = b1
b6:
	dG = dD
	b9 = dE
	dH = b4
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	dI = base.B2i32(gZ == J&255)
	dJ = dI + dG
	dK = 1
	dL = b9 + dK
	ca = dH - dK
	if ca != 0 {
		dG = dJ
		b9 = dL
		dH = ca
		goto b7
	}
	aH = dJ
	cb = dI
	cc = dL
	cd = ca
	ce = dF
b8:
	g0 = base.B2i32(1073741823 < uint32(aH))
	if 1073741823 < uint32(aH) {
		goto b4
	}
	dM = aH
	dN = cb
	dO = cc
	dP = cd
	dQ = ce
	goto b3
b5:
	a7 = J & 255
	dA = b2
	dB = dz & -4
	al = D
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	b5 = base.B2i32(gV == a7)
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	b6 = b5 + (base.B2i32(gW == a7) + dA + base.B2i32(gX == a7) + base.B2i32(gY == a7))
	dC = 4
	b7 = al + dC
	b8 = dB - dC
	if b8 != 0 {
		dA = b6
		dB = b8
		al = b7
		goto b9
	}
	if b4 == 0 {
		aH = b6
		cb = b8
		cc = b7
		cd = b4
		ce = b5
		goto b8
	}
	dD = b6
	dE = b7
	dF = b5
	goto b6
av:
	cf = 0
	g2 = m.G1
	if g2 == 2 {
		goto ca
	}
	be = a9
	dT = cf
	dU = cf
cb:
	ha = m.G1
	if ha == 2 {
		goto cc
	}
	ch = cf
cd:
	hh = m.G1
	if hh == 0 {
		goto ce
	}
	bf = dT
	ci = dU
cf:
	hk = m.G1
	dV = 0
	if base.B2i32(hk == dV)|base.B2i32(ch == dV) != 0 {
		goto cg
	}
	E = bf
ch:
	hn = m.G1
	if hn == 0 {
		goto ci
	}
cj:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(ch == 1) != 0 {
		goto ck
	}
cl:
	hr = m.G1
	if hr == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hC = m.G1
	if hC == 1 {
		g = a8
		h = a9
		i = ba
		j = bb
		k = J
		l = bc
		n = bd
		o = r
		p = e
		q = 7
		goto a
	}
	ck = d1
	goto aw
ca:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 12
	g6 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	be = g7
	dT = g9
	dU = g8
	goto cb
j:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = d0
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = be
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = ci
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 12
	d1 = 0
	goto i
cc:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	ch = hg
	goto cd
ce:
	hi = *(*int32)(unsafe.Add(a, _consts[5]))
	hj = *(*int32)(unsafe.Add(a, _consts[6]))
	bf = hj
	ci = hi
	goto cf
cg:
	m.StepsLeft = b - 1
	hl = Fn1440(m, bf, ci, 10, 20)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		dZ = bf
		d0 = 0
		goto j
	}
	E = hl
	goto ch
ci:
	ho = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ho&-253953 | 57344
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn4765(m, E)
	a = m.M
	b = m.StepsLeft
	dW = 1
	hq = m.G1
	if hq == dW {
		dZ = E
		d0 = dW
		goto j
	}
	goto cl
cm:
	dX = *(*int32)(unsafe.Add(a, uint32(E)))
	if dX&16384 != 0 {
		goto cn
	}
	hs = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = be
	dY = 1
co:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = dY
	d1 = E
	goto i
cn:
	*(*int32)(unsafe.Add(a, uint32(E))) = dX&-229377 | 32768
	dY = be
	goto co
ay:
	bk = d + 16
	bl = d + 12
	bm = d + 8
	goto az
aA:
	d4 = 1
	m.StepsLeft = b - 1
	Fn4278(m, bi, bk, d4, bl, bm, bj)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == d4 {
		g = bg
		h = bh
		i = ae
		j = bi
		k = bk
		l = bj
		n = bl
		o = bm
		p = e
		q = 8
		goto a
	}
	goto aB
aC:
	d5 = bg - 1
	d6 = bh + 4
	goto aD
aF:
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = co
	ag = co
	bn = base.B2i32(co == 0)
	goto aG
aH:
	if bn != 0 {
		cp = bn
		goto k
	}
	d9 = ag & 3
	if d9 != 0 {
		cp = d9
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ag)))
	eb = base.B2i32(ea&31 == 5)
	if ea&31 == 5 {
		ah = ag
		cs = eb
		goto aN
	}
	cp = eb
k:
	cq = cp
	goto aI
aJ:
	m.StepsLeft = b - 1
	hL = Fn2845(m, ag, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		g = am
		h = af
		i = ae
		j = ag
		k = cl
		l = cq
		n = cm
		o = cn
		p = e
		q = 9
		goto a
	}
	cr = hL
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cr
	goto aM
aO:
	an = d + 16
	ao = d + 12
	ap = d + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	hQ = Fn631(m, ae, ah)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		g = am
		h = af
		i = ae
		j = ah
		k = an
		l = cs
		n = ao
		o = ap
		p = e
		q = 10
		goto a
	}
	aI = hQ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4278(m, ah, an, 0, ao, ap, aI)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		g = am
		h = af
		i = ae
		j = ah
		k = an
		l = aI
		n = ao
		o = ap
		p = e
		q = 11
		goto a
	}
	goto aT
aU:
	ec = af + 4
	ct = am - 1
	if ct != 0 {
		am = ct
		af = ec
		d7 = ah
		cl = an
		d8 = aI
		cm = ao
		cn = ap
		goto aE
	}
	ed = ct
	ee = ec
	goto aV
aW:
	ar = aq + 12
	ej = 1
	hW = *(*int32)(unsafe.Add(a, uint32(aq)))
	bo = hW & 8192
	if bo != 0 {
		goto cp
	}
	as = ar
cq:
	if as == 0 {
		T = ar
		K = ej
		U = aq
		V = as
		W = bo
		X = t
		Y = cu
		Z = aJ
		aa = e
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	ek = base.B2i32(bp == 0)
	if bp == 0 {
		T = ar
		K = ej
		U = bp
		V = as
		W = bo
		X = t
		Y = ek
		Z = aJ
		aa = e
		goto b
	}
	if bo != 0 {
		goto cr
	}
	el = ar
cs:
	em = el + bp
	en = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if hZ == 1 {
		goto ct
	}
	eo = en
cu:
	x = em
	bq = base.B2i32(uint32(em) <= uint32(as))
	cv = en
	cw = as
	F = eo
	cx = ek
	goto aX
cp:
	hX = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = hX
	goto cq
cr:
	hY = *(*int32)(unsafe.Add(a, uint32(ar)))
	el = hY
	goto cs
ct:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+71))))
	eo = base.B2i32(h0&1 == 0)
	goto cu
aY:
	if bq != 0 {
		fh = x
		fi = bq
		bJ = cv
		cU = cw
		cV = cx
		cW = aJ
		cX = e
		goto bI
	}
	ep = 0
	goto aZ
a1:
	br = eq
	goto a2
a3:
	if br != 0 {
		et = br
		eu = cy
		goto l
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	h4 = base.B2i32(bs < 0)
	if bs < 0 {
		et = bs
		eu = h4
		goto l
	}
	er = d + 16
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(er+bs))))
	es = base.B2i32(h5 != 0)
	fd = es
	aw = y + es
	bG = er
	bH = aK
	bI = aL
	ax = z + 1
	goto bD
l:
	cz = et
	cA = eu
	goto a4
a5:
	m.StepsLeft = b - 1
	h7 = Fn639(m, z, x, d, t)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		g = x
		h = cz
		i = y
		j = z
		k = F
		l = t
		n = cA
		o = aK
		p = aL
		q = 12
		goto a
	}
	R = h7
	goto a6
a7:
	bt = cA
	goto a8
a9:
	if bt != 0 {
		at = R
		aN = bt
		au = aK
		av = aL
		goto d
	}
	ib = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = ic
	bu = base.B2i32(1073741823 < uint32(R))
	ai = ib
	goto ba
bb:
	ev = 1
	ew = R << (uint(ev) % 32)
	eH = ew
	u = ew | ev
	goto be
bc:
	cB = 0
	ig = m.G1
	if ig == 2 {
		goto cv
	}
	bv = R
	ex = cB
	ey = cB
cw:
	io = m.G1
	if io == 2 {
		goto cx
	}
	cD = cB
cy:
	iv = m.G1
	if iv == 0 {
		goto cz
	}
	bw = ex
	cE = ey
cA:
	iy = m.G1
	ez = 0
	if base.B2i32(iy == ez)|base.B2i32(cD == ez) != 0 {
		goto cB
	}
	G = bw
cC:
	iB = m.G1
	if iB == 0 {
		goto cD
	}
cE:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(cD == 1) != 0 {
		goto cF
	}
cG:
	iF = m.G1
	if iF == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iQ = m.G1
	if iQ == 1 {
		g = x
		h = R
		i = y
		j = z
		k = F
		l = t
		n = A
		o = bu
		p = ai
		q = 13
		goto a
	}
	eG = eF
	goto bd
cv:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(cC)))
	im = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	in = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	bv = il
	ex = in
	ey = im
	goto cw
n:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = eE
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bv
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = cE
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 12
	eF = 0
	goto m
cx:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	cD = iu
	goto cy
cz:
	iw = *(*int32)(unsafe.Add(a, _consts[5]))
	ix = *(*int32)(unsafe.Add(a, _consts[6]))
	bw = ix
	cE = iw
	goto cA
cB:
	m.StepsLeft = b - 1
	iz = Fn1440(m, bw, cE, 10, 20)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		eD = bw
		eE = 0
		goto n
	}
	G = iz
	goto cC
cD:
	iC = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = iC&-253953 | 57344
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn4765(m, G)
	a = m.M
	b = m.StepsLeft
	eA = 1
	iE = m.G1
	if iE == eA {
		eD = G
		eE = eA
		goto n
	}
	goto cG
cH:
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if eB&16384 != 0 {
		goto cI
	}
	iG = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = bv
	eC = 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = eC
	eF = G
	goto m
cI:
	*(*int32)(unsafe.Add(a, uint32(G))) = eB&-229377 | 32768
	eC = bv
	goto cJ
bf:
	bx = eH
	goto bg
bh:
	if bx != 0 {
		eU = bx
		aj = A
		eV = ai
		goto bq
	}
	S = 256
	goto bi
bj:
	iU = m.G1
	if iU == 2 {
		goto cK
	}
	by = ai
	cG = u
cL:
	i1 = m.G1
	i2 = m.G1
	if i2 == 2 {
		goto cM
	}
	eJ = 0
cN:
	if base.B2i32(i1 == 0)|base.B2i32(eJ == 0) != 0 {
		goto cO
	}
	eK = by
cP:
	jb = m.G1
	if jb == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jl = m.G1
	if jl == 1 {
		g = x
		h = S
		i = y
		j = z
		k = F
		l = t
		n = A
		o = u
		p = ai
		q = 14
		goto a
	}
	bz = eM
	goto bk
cK:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 8
	iY = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(eI)))
	i0 = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	by = iZ
	cG = i0
	goto cL
cR:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = by
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = cG
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 8
	eM = 0
	goto o
cM:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	eJ = i8
	goto cN
cO:
	m.StepsLeft = b - 1
	i9 = Fn1648(m, by, cG, 2)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto cR
	}
	eK = i9
	goto cP
cQ:
	eM = eK
	goto o
bl:
	jn = base.B2i32(bz == 2)
	if bz == 2 {
		at = S
		aN = A
		au = u
		av = jn
		goto d
	}
	eN = base.B2i32(A == 0)
	if A == 0 {
		cK = S
		cL = A
		cM = u
		cN = eN
		goto e
	}
	aM = eN
	goto bm
bn:
	jp = m.G1
	if jp == 2 {
		goto cS
	}
	bA = A
	cH = u
cT:
	jw = m.G1
	jx = m.G1
	if jx == 2 {
		goto cU
	}
	eP = 0
cV:
	if base.B2i32(jw == 0)|base.B2i32(eP == 0) != 0 {
		goto cW
	}
	eQ = bA
cX:
	jG = m.G1
	if jG == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jQ = m.G1
	if jQ == 1 {
		g = x
		h = S
		i = y
		j = z
		k = F
		l = t
		n = A
		o = u
		p = aM
		q = 15
		goto a
	}
	bB = eS
	goto bo
cS:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 8
	jt = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(eO)))
	jv = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	bA = ju
	cH = jv
	goto cT
cZ:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = 0
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bA
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = cH
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 8
	eS = 0
	goto p
cU:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	eP = jD
	goto cV
cW:
	m.StepsLeft = b - 1
	jE = Fn1648(m, bA, cH, 2)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		goto cZ
	}
	eQ = jE
	goto cX
cY:
	eS = eQ
	goto p
bp:
	eT = base.B2i32(bB != 2)
	if bB != 2 {
		at = S
		aN = eT
		au = u
		av = aM
		goto d
	}
	cK = S
	cL = eT
	cM = u
	cN = aM
	goto e
br:
	eW = 256
	eX = base.B2i32(aj == 0)
	if aj == 0 {
		at = eW
		aN = aj
		au = u
		av = eX
		goto d
	}
	bC = eW
	bD = eX
	goto bs
bt:
	jU = m.G1
	if jU == 2 {
		goto c0
	}
	bE = aj
	cI = u
c1:
	j1 = m.G1
	j2 = m.G1
	if j2 == 2 {
		goto c2
	}
	eZ = 0
c3:
	if base.B2i32(j1 == 0)|base.B2i32(eZ == 0) != 0 {
		goto c4
	}
	e0 = bE
c5:
	kb = m.G1
	if kb == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kl = m.G1
	if kl == 1 {
		g = x
		h = bC
		i = y
		j = z
		k = F
		l = t
		n = aj
		o = u
		p = bD
		q = 16
		goto a
	}
	bF = e2
	goto bu
c0:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 8
	jY = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	bE = jZ
	cI = j0
	goto c1
c7:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = 0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bE
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = cI
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 8
	e2 = 0
	goto q
c2:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	eZ = j8
	goto c3
c4:
	m.StepsLeft = b - 1
	j9 = Fn1648(m, bE, cI, 2)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		goto c7
	}
	e0 = j9
	goto c5
c6:
	e2 = e0
	goto q
bv:
	e3 = base.B2i32(bF != 2)
	if bF != 2 {
		cO = bC
		cP = y
		cQ = e3
		cR = u
		cS = bD
		goto f
	}
	e4 = e3
	goto bw
bx:
	cJ = d + 16
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+at))))
	e6 = base.B2i32(e5 == 0)
	if e5 == 0 {
		cO = e6
		cP = y
		cQ = cJ
		cR = au
		cS = av
		goto f
	}
	e7 = e6
	e8 = cJ
	goto by
bz:
	e9 = y
	goto bA
bB:
	fb = cO
	fc = z
	goto bC
bE:
	fe = base.B2i32(uint32(ax) < uint32(x))
	if uint32(ax) < uint32(x) {
		eq = fe
		y = aw
		z = ax
		cy = bG
		aK = bH
		aL = bI
		goto a0
	}
	cT = fe
	goto bF
bG:
	ff = base.B2i32(1073741823 < uint32(aw))
	if 1073741823 < uint32(aw) {
		cY = ff
		cZ = cT
		bK = aw
		c0 = ax
		c1 = bG
		c2 = bH
		c3 = bI
		goto bK
	}
	fg = ff
	goto bH
bJ:
	fj = 1
	fk = bJ << (uint(fj) % 32)
	T = fk
	K = fk | fj
	U = bJ
	V = cU
	W = F
	X = t
	Y = cV
	Z = cW
	aa = cX
	goto b
bL:
	c4 = 0
	ku = m.G1
	if ku == 2 {
		goto c8
	}
	bL = bK
	fl = c4
	fm = c4
c9:
	kC = m.G1
	if kC == 2 {
		goto da
	}
	c6 = c4
db:
	kJ = m.G1
	if kJ == 0 {
		goto dc
	}
	bM = fl
	c7 = fm
dd:
	kM = m.G1
	fn = 0
	if base.B2i32(kM == fn)|base.B2i32(c6 == fn) != 0 {
		goto de
	}
	H = bM
df:
	kP = m.G1
	if kP == 0 {
		goto dg
	}
dh:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(c6 == 1) != 0 {
		goto di
	}
dj:
	kT = m.G1
	if kT == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k4 = m.G1
	if k4 == 1 {
		g = cY
		h = cZ
		i = bK
		j = c0
		k = F
		l = t
		n = c1
		o = c2
		p = c3
		q = 17
		goto a
	}
	fu = ft
	goto bM
c8:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 12
	ky = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(c5)))
	kA = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	bL = kz
	fl = kB
	fm = kA
	goto c9
s:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = fs
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bL
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c7
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 12
	ft = 0
	goto r
da:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	c6 = kI
	goto db
dc:
	kK = *(*int32)(unsafe.Add(a, _consts[5]))
	kL = *(*int32)(unsafe.Add(a, _consts[6]))
	bM = kL
	c7 = kK
	goto dd
de:
	m.StepsLeft = b - 1
	kN = Fn1440(m, bM, c7, 10, 20)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		fr = bM
		fs = 0
		goto s
	}
	H = kN
	goto df
dg:
	kQ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = kQ&-253953 | 57344
	goto dh
di:
	m.StepsLeft = b - 1
	Fn4765(m, H)
	a = m.M
	b = m.StepsLeft
	fo = 1
	kS = m.G1
	if kS == fo {
		fr = H
		fs = fo
		goto s
	}
	goto dj
dk:
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if fp&16384 != 0 {
		goto dl
	}
	kU = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = bL
	fq = 1
dm:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = fq
	ft = H
	goto r
dl:
	*(*int32)(unsafe.Add(a, uint32(H))) = fp&-229377 | 32768
	fq = bL
	goto dm
bN:
	m.G0 = d + 288
	m.StepsLeft = b
	return K
bP:
	fD = 1
	m.StepsLeft = b - 1
	Fn4903(m, c9, fD, -1)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == fD {
		g = c9
		h = fv
		i = fw
		j = fx
		k = fy
		l = fz
		n = fA
		o = fB
		p = fC
		q = 18
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, fx, fy, fz, fA, fB, h, fC, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, c, aV, i, dt, aW, aX, I int32
	var du, cn, aY, dv, J, aZ, aa, a0, K, L, N, fU, fV, fW, fX, fY int32
	var fZ, f0, o, f1, dw, bn, co, cp, j, a1, f2, dx, f3, f4, bo, f5 int32
	var bp, f6, dy, dz, dA, ac, dB, ad, dC, aD, a2, bq, a3, a4, f7, cq int32
	var ai, br, f8, dD, dE, dF, cr, cs, f9, ga, dG, gb, ct, gc, ae, bs int32
	var gd, ge, gf, aj, gg, gh, gi, gj, dH, a5, gk, aE, aF, aG, aH, gl int32
	var gm, gn, dI, bt, dJ, cu, cv, cw, gp, dK, dL, cx, cy, cz, cA, cB int32
	var cC, cD, gq, gr, dM, dN, bu, bv, gs, dO, gt, gu, gv, dP, bw, gw int32
	var cE, dQ, gx, gy, cF, dR, bx, by, bz, bA, ab, bB, f, bC, bD, gz int32
	var a6, gA, gB, gC, gD, gE, a7, gF, gG, gH, gI, gJ, Q, dS, dT, cG int32
	var cH, gK, gL, gM, gN, gO, gP, gQ, bE, gR, dU, bF, bG, gS, dV, gT int32
	var dW, gU, gV, U, gW, bH, cI, bI, bJ, gX, dX, dY, bK, bL, gY, dZ int32
	var gZ, g0, d0, g1, d1, cJ, g2, g3, d2, g4, d3, d4, cK, cL, g5, g6 int32
	var g7, g8, d5, af, g9, d6, cM, cN, cO, cP, cQ, ha, hb, hc, hd, he int32
	var hf, a8, hg, hh, hi, hj, hk, cR, hl, d7, hm, cS, cT, p, cU, O int32
	var T, hn, bM, ho, hp, d8, hq, hr, d9, cV, bN, aI, d, P, hs, ht int32
	var ea, hu, hv, eb, ec, V, W, R, g, e, ed, cW, cX, ak, X, hw int32
	var cY, hx, aJ, al, hy, ee, hz, cZ, ef, eg, eh, ei, bO, a9, c0, hA int32
	var hB, hC, Y, hD, ba, hE, bP, bQ, hF, hG, hH, bR, am, k, hI, ej int32
	var ek, hJ, c1, hK, hL, hM, hN, hO, c2, hP, hQ, hR, bS, el, em, hS int32
	var hT, hU, hV, hW, hX, hY, c3, hZ, h0, h1, bT, c4, h2, en, h3, h4 int32
	var Z, h5, h6, h7, eo, h8, h9, ep, ia, eq, er, es, ib, ic, id, ie int32
	var ig, ih, c5, ii, ij, ik, et, il, eu, ev, q, im, bU, in, ag, io int32
	var ip, iq, ir, is, it, ew, iu, iv, bV, c6, iw, ix, iy, iz, iA, iB int32
	var iC, iD, ex, iE, iF, ey, iG, iH, iI, iJ, iK, iL, iM, ez, iN, iO int32
	var iP, eA, iQ, bW, iR, iS, eB, c7, iT, iU, iV, iW, iX, iY, eC, iZ int32
	var i0, bX, c8, i1, i2, i3, i4, i5, i6, i7, i8, eD, i9, ja, eE, jb int32
	var jc, jd, je, jf, jg, jh, eF, ji, jj, jk, eG, jl, bY, jm, eH, eI int32
	var eJ, jn, eK, eL, bZ, c9, jo, jp, jq, jr, js, jt, eM, ju, jv, b0 int32
	var da, jw, jx, jy, jz, jA, jB, jC, jD, eN, jE, jF, eO, jG, jH, jI int32
	var jJ, jK, jL, jM, eP, jN, jO, jP, eQ, jQ, b1, jR, eR, eS, an, bb int32
	var aK, aL, jS, db, jT, eT, b2, b3, b4, b5, jU, b6, jV, jW, b7, jX int32
	var jY, jZ, eU, eV, j0, j1, eW, eX, bc, bd, be, bf, bg, bh, j2, j3 int32
	var eY, aM, aN, b8, aO, ao, aP, aQ, j4, b9, eZ, dc, dd, j5, e0, bi int32
	var e1, de, df, e2, dg, dh, di, dj, j6, e3, dk, e4, bj, ap, bk, e5 int32
	var dl, j7, aR, aS, dm, j8, aT, bl, e6, ca, e7, e8, e9, fa, fb, fc int32
	var fd, ah, dn, aU, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, j9, fe int32
	var ff, fg, fh, fi, fj, fk, fl, aq, ar, S, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, ka, fm, cl, do, kb, kc, kd, fn, fo, cm, fp int32
	var fq, ke, kf, kg, fr, dp, kh, dq, fs, ki, kj, dr, ds, kk, kl, km int32
	var ft, kn, ko, fu, kp, fv, fw, bm, kq, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, kr, ks, kt, ku, kv, kw int32
	var l, kx, ky, kz int32
	n = 0
	fx = m.G1
	if fx == 2 {
		goto A
	}
	c = l0
	aV = l1
	i = l2
	dt = n
	aW = n
	aX = n
	I = n
	du = n
	cn = n
	aY = n
	dv = n
	J = n
	aZ = n
	aa = n
	a0 = n
	K = n
	L = n
	N = n
B:
	fU = m.G1
	if fU == 2 {
		goto C
	}
	o = n
D:
	f1 = m.G1
	if f1 == 0 {
		goto E
	}
	cp = dt
	j = du
	a1 = dv
F:
	f2 = m.G1
	dx = 0
	if base.B2i32(f2 == dx)|base.B2i32(o == dx) != 0 {
		goto G
	}
	bo = cn
H:
	f5 = m.G1
	if f5 != 0 {
		goto I
	}
	bp = base.B2i32(c == 0)
J:
	f6 = m.G1
	if f6 == 0 {
		goto K
	}
	dz = bp
	dA = aW
L:
	ac = aV
	dB = dz
	ad = dA
	dC = aX
	aD = bo
	a2 = aY
	bq = a1
	a3 = aZ
	a4 = a0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = m.G1
	if f7 == 0 {
		goto N
	}
	ai = dB
	br = dC
O:
	f8 = m.G1
	if f8 == 0 {
		goto P
	}
	cs = br
Q:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(o == 1) != 0 {
		goto R
	}
	ct = ai
S:
	gc = m.G1
	if gc == 0 {
		goto T
	}
U:
	ae = ct
	bs = cs
V:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(o == 2) != 0 {
		goto W
	}
	aj = bq
X:
	gg = m.G1
	if gg|aD != 0 {
		goto Y
	}
	a5 = 0
Z:
	gk = m.G1
	if gk == 0 {
		goto aa
	}
	aE = bs
	aF = a2
	aG = a3
	aH = a4
ab:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(o == 4) != 0 {
		goto ac
	}
ad:
	gn = m.G1
	if gn == 0 {
		goto ae
	}
	cu = ac
	cv = ae
	cw = ad
af:
	gp = m.G1
	if gp == 0 {
		bx = cu
		by = cv
		bz = cw
		bA = aE
		ab = a5
		bB = aF
		f = aj
		bC = aG
		bD = aH
		goto j
	}
	dK = cu
	dL = cv
	cx = cw
	cy = aE
	cz = a5
	cA = aF
	cB = aj
	cC = aG
	cD = aH
ag:
	gq = m.G1
	if gq == 0 {
		goto ah
	}
	bu = dK
	bv = dL
ai:
	gs = m.G1
	if bu != 0 {
		goto aj
	}
	dO = 1
ak:
	if dO != 0 {
		goto al
	}
	bw = bv
am:
	gw = m.G1
	if gw == 0 {
		goto an
	}
	dR = cB
ao:
	bx = bu
	by = bw
	bz = cx
	bA = cy
	ab = cz
	bB = cA
	f = dR
	bC = cC
	bD = cD
j:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(o == 6) != 0 {
		goto ap
	}
aq:
	hk = m.G1
	if hk == 0 {
		goto ar
	}
	cT = bx
	p = by
	cU = bz
	O = bC
	T = bD
as:
	hn = m.G1
	if hn == 0 {
		goto at
	}
	cV = cT
	bN = cU
	aI = bA
	d = bB
	P = aa
au:
	hs = m.G1
	if hs == 0 {
		goto av
	}
	eb = cV
	ec = bN
	V = L
	W = N
aw:
	R = eb
	g = p
	e = ec
	ed = aI
	cW = I
	cX = ab
	ak = J
	X = K
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = m.G1
	if hw != 0 {
		goto ay
	}
	cY = base.B2i32(P == 0)
az:
	hx = m.G1
	if hx == 0 {
		goto aA
	}
	bO = cY
	a9 = cW
	c0 = cX
aB:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(o == 7) != 0 {
		goto aC
	}
	Y = c0
aD:
	hD = m.G1
	if hD != 0 {
		goto aE
	}
	ba = base.B2i32(e != Y)
aF:
	hE = m.G1
	if hE == 0 {
		goto aG
	}
	bP = ba
	bQ = a9
aH:
	hF = m.G1
	if hF == 0 {
		goto aI
	}
	bR = bP
	am = bQ
	k = ak
aJ:
	hI = m.G1
	if hI|bR == 0 {
		goto aK
	}
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(o == 8) != 0 {
		goto aL
	}
	eu = X
aM:
	ev = bR
	q = eu
aN:
	im = m.G1
	if im != 0 {
		goto aO
	}
	bU = base.B2i32(am == 0)
aP:
	in = m.G1
	if in == 0 {
		goto aQ
	}
	ag = bU
aR:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(o == 9) != 0 {
		goto aS
	}
	bW = am
aT:
	iR = m.G1
	if iR == 0 {
		goto aU
	}
	c7 = bW
aV:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(o == 10) != 0 {
		goto aW
	}
	bY = c7
aX:
	jm = m.G1
	if jm == 0 {
		goto aY
	}
	eI = ag
	eJ = bY
aZ:
	jn = m.G1
	if jn == 0 {
		goto a0
	}
	bZ = eI
	c9 = eJ
a1:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(o == 11) != 0 {
		goto a2
	}
	b1 = c9
a3:
	jR = m.G1
	if jR == 0 {
		goto a4
	}
	eS = b1
a5:
	an = bZ
	bb = eS
	aK = k
	aL = q
d:
	jS = m.G1
	if jS == 0 {
		goto a6
	}
	eT = bb
a7:
	b2 = an
	b3 = eT
	b4 = aK
	b5 = aL
k:
	jU = m.G1
	if jU != 0 {
		goto a8
	}
	b6 = base.B2i32(R == g)
a9:
	jV = m.G1
	if jV == 0 {
		goto ba
	}
	b7 = b6
bb:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(o == 12) != 0 {
		goto bc
	}
	eU = b7
bd:
	eV = eU
be:
	j0 = m.G1
	if j0 == 0 {
		goto bf
	}
	eW = g
	eX = eV
bg:
	bc = eW
	bd = eX
	be = b2
	bf = b3
	bg = b4
	bh = b5
e:
	j2 = m.G1
	if j2 == 0 {
		goto bh
	}
	eY = Y
bi:
	aM = bc
	aN = bd
	b8 = be
	aO = bf
	ao = eY
	aP = bg
	aQ = bh
h:
	j4 = m.G1
	if j4 == 0 {
		goto bj
	}
	dc = R
	dd = b8
bk:
	j5 = m.G1
	if j5 == 0 {
		aq = c
		ar = dc
		S = aM
		as = aN
		at = dd
		au = aO
		av = ao
		aw = d
		ax = f
		ay = aP
		az = P
		aA = aQ
		aB = V
		aC = W
		goto b
	}
	e0 = dc
	bi = aM
	e1 = aN
	de = dd
	df = aO
	e2 = ao
	dg = aP
	dh = aQ
	di = V
	dj = W
bl:
	j6 = m.G1
	if j6 == 0 {
		goto bm
	}
	e7 = e0
	e8 = bi
	e9 = e1
	fa = e2
	fb = d
	fc = f
	fd = P
bn:
	ah = e7
	dn = e8
	aU = e9
	cb = de
	cc = df
	cd = fa
	ce = fb
	cf = fc
	cg = dg
	ch = fd
	ci = dh
	cj = di
	ck = dj
bo:
	j9 = m.G1
	if j9 == 0 {
		goto bp
	}
	fk = c
	fl = dn
bq:
	aq = fk
	ar = ah
	S = fl
	as = aU
	at = cb
	au = cc
	av = cd
	aw = ce
	ax = cf
	ay = cg
	az = ch
	aA = ci
	aB = cj
	aC = ck
b:
	ka = m.G1
	if ka == 0 {
		goto br
	}
	cl = aq
	do = ar
bs:
	kb = m.G1
	kc = m.G1
	if kc != 0 {
		goto bt
	}
	if cl == 0 {
		goto bu
	}
	fn = 127
	fo = int32(uint32(do)>>22) & fn
	cm = fo
	fp = base.B2i32(fo != fn)
bv:
	if fp != 0 {
		goto bw
	}
	fq = 1
bx:
	if fq != 0 {
		goto by
	}
	dp = cm
bz:
	kh = m.G1
	if kh == 0 {
		goto bA
	}
f:
	kl = m.G1
	if kl == 0 {
		goto bB
	}
	fw = O
bC:
	bm = fw
g:
	kq = m.G1
	if kq == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 72
	fB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	fD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	fK = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fL = *(*int32)(unsafe.Add(a, uint32(h)+40))
	fM = *(*int32)(unsafe.Add(a, uint32(h)+44))
	fN = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fO = *(*int32)(unsafe.Add(a, uint32(h)+52))
	fP = *(*int32)(unsafe.Add(a, uint32(h)+56))
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+60))
	fR = *(*int32)(unsafe.Add(a, uint32(h)+64))
	fS = *(*int32)(unsafe.Add(a, uint32(h)+68))
	fT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = fC
	aV = fT
	i = fD
	dt = fE
	aW = fF
	aX = fG
	I = fI
	du = fH
	cn = fJ
	aY = fK
	dv = fL
	J = fM
	aZ = fN
	aa = fO
	a0 = fP
	K = fQ
	L = fR
	N = fS
	goto B
a:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = H
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = G
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 72
	m.StepsLeft = b
	return 0
C:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	o = f0
	goto D
E:
	dw = m.G0
	bn = dw - 288
	m.G0 = bn
	co = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = co
	cp = dw
	j = bn
	a1 = co
	goto F
G:
	m.StepsLeft = b - 1
	f3 = Fn4046(m, i)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		r = c
		s = aV
		t = cp
		u = aW
		v = aX
		w = I
		x = cn
		y = aY
		z = a1
		A = J
		B = aZ
		C = aa
		D = a0
		E = K
		F = L
		G = N
		H = 0
		goto a
	}
	bo = f3
	goto H
I:
	bp = cp
	goto J
K:
	if bp != 0 {
		dK = aV
		dL = bp
		cx = aW
		cy = aX
		cz = bo
		cA = aY
		cB = a1
		cC = aZ
		cD = a0
		goto ag
	}
	dy = base.B2i32(c <= 0)
	if c <= 0 {
		bx = aV
		by = dy
		bz = aW
		bA = aX
		ab = bo
		bB = aY
		f = a1
		bC = aZ
		bD = a0
		goto j
	}
	dz = dy
	dA = 0
	goto L
N:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cq
	ai = cq
	br = base.B2i32(cq == 0)
	goto O
P:
	if br != 0 {
		cr = br
		goto l
	}
	dD = ai & 3
	if dD != 0 {
		cr = dD
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dF = base.B2i32(dE&31 == 5)
	if dE&31 == 5 {
		ae = ai
		bs = dF
		goto V
	}
	cr = dF
l:
	cs = cr
	goto Q
R:
	m.StepsLeft = b - 1
	ga = Fn2845(m, ai, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	dG = 1
	gb = m.G1
	if gb == dG {
		r = c
		s = ac
		t = ai
		u = ad
		v = cs
		w = I
		x = aD
		y = a2
		z = bq
		A = J
		B = a3
		C = aa
		D = a4
		E = K
		F = L
		G = N
		H = dG
		goto a
	}
	ct = ga
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ct
	goto U
W:
	m.StepsLeft = b - 1
	ge = Fn631(m, i, ae)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		r = c
		s = ac
		t = ae
		u = ad
		v = bs
		w = I
		x = aD
		y = a2
		z = bq
		A = J
		B = a3
		C = aa
		D = a4
		E = K
		F = L
		G = N
		H = 2
		goto a
	}
	aj = ge
	goto X
Y:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(o == 3) != 0 {
		goto bE
	}
	dH = aD
bF:
	a5 = dH
	goto Z
bE:
	m.StepsLeft = b - 1
	gi = Fn4046(m, ae)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		r = c
		s = ac
		t = ae
		u = ad
		v = bs
		w = I
		x = aD
		y = a2
		z = aj
		A = J
		B = a3
		C = aa
		D = a4
		E = K
		F = L
		G = N
		H = 3
		goto a
	}
	dH = gi
	goto bF
aa:
	aE = j + 16
	aF = j + 12
	aG = j + 8
	aH = base.B2i32(ad == 0)
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4278(m, ae, aE, aH, aF, aG, aj)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		r = c
		s = ac
		t = ae
		u = ad
		v = aE
		w = I
		x = a5
		y = aF
		z = aj
		A = J
		B = aG
		C = aa
		D = aH
		E = K
		F = L
		G = N
		H = 4
		goto a
	}
	goto ad
ae:
	dI = ac + 4
	bt = ad + 1
	dJ = base.B2i32(bt != c)
	if bt != c {
		ac = dI
		dB = dJ
		ad = bt
		dC = aE
		aD = a5
		a2 = aF
		bq = aj
		a3 = aG
		a4 = aH
		goto M
	}
	cu = dI
	cv = dJ
	cw = bt
	goto af
ah:
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	dM = 127
	dN = int32(uint32(gr)>>22) & dM
	bu = base.B2i32(dN != dM)
	bv = dN
	goto ai
aj:
	dO = gs
	goto ak
al:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(o == 5) != 0 {
		goto bG
	}
	dP = bv
bH:
	bw = dP
	goto am
bG:
	m.StepsLeft = b - 1
	gu = Fn604(m, i)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		r = c
		s = bu
		t = bv
		u = cx
		v = cy
		w = I
		x = cz
		y = cA
		z = cB
		A = J
		B = cC
		C = aa
		D = cD
		E = K
		F = L
		G = N
		H = 5
		goto a
	}
	dP = gu
	goto bH
an:
	cE = 0
	if bw < cE {
		cF = cE
		goto m
	}
	dQ = bw & 16777215
	gx = *(*int32)(unsafe.Add(a, _consts[17]))
	if gx <= dQ {
		cF = cE
		goto m
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dQ*12)+uint32(_consts[18])))
	cF = gy
m:
	dR = cF
	goto ao
ap:
	a6 = 0
	gA = m.G1
	if gA == 2 {
		goto bI
	}
	Q = i
	dS = a6
	dT = a6
	cG = a6
	cH = a6
bJ:
	gK = m.G1
	if gK == 2 {
		goto bK
	}
	bE = a6
bL:
	gR = m.G1
	if gR == 0 {
		goto bM
	}
	bF = dS
	bG = dT
bN:
	gS = m.G1
	if bG != 0 {
		goto bO
	}
	dV = 1
bP:
	if dV == 0 {
		af = bF
		goto c
	}
	gT = m.G1
	dW = 0
	if base.B2i32(gT == dW)|base.B2i32(bE == dW) != 0 {
		goto bQ
	}
bR:
	gV = m.G1
	if gV == 0 {
		goto bS
	}
	bH = bF
	cI = bG
	bI = cG
	bJ = cH
bT:
	gX = m.G1
	if gX == 0 {
		goto bU
	}
	bK = bH
	bL = cI
bV:
	gY = m.G1
	if bL != 0 {
		goto bW
	}
	dZ = 1
bX:
	if dZ != 0 {
		goto bY
	}
	cJ = bK
bZ:
	g2 = m.G1
	if g2 == 0 {
		goto b0
	}
	d3 = cJ
	d4 = bL
b1:
	cK = d3
	cL = d4
b2:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bE == 2) != 0 {
		goto b3
	}
b4:
	g7 = m.G1
	if g7 == 0 {
		goto b5
	}
	d5 = cK
b6:
	af = d5
c:
	g9 = m.G1
	d6 = 3145728
	if base.B2i32(g9 == 0)&base.B2i32(af&d6 == d6) != 0 {
		goto b7
	}
n:
	hj = m.G1
	if hj == 1 {
		r = c
		s = bx
		t = by
		u = bz
		v = bA
		w = I
		x = ab
		y = bB
		z = f
		A = J
		B = bC
		C = aa
		D = bD
		E = K
		F = L
		G = N
		H = 6
		goto a
	}
	goto aq
bI:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 20
	gE = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(a7)))
	gG = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Q = gF
	dS = gJ
	dT = gG
	cG = gI
	cH = gH
	goto bJ
i:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = cQ
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = cO
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 20
	goto n
bK:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	bE = gQ
	goto bL
bM:
	dU = *(*int32)(unsafe.Add(a, uint32(Q)))
	bF = dU
	bG = base.B2i32(dU&1074321408 == 0)
	goto bN
bO:
	dV = gS
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3983(m, Q)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		cM = bF
		cN = bG
		cO = cG
		cP = cH
		cQ = 0
		goto i
	}
	goto bR
bS:
	U = *(*int32)(unsafe.Add(a, uint32(Q)))
	if U&8192 == 0 {
		af = U
		goto c
	}
	if U&1073745920 == 0 {
		af = U
		goto c
	}
	if Q == 0 {
		af = U
		goto c
	}
	if Q&3 != 0 {
		af = U
		goto c
	}
	if U&31 == 27 {
		af = U
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bH = U
	cI = 1
	bI = base.B2i32(uint32(U&532676608) < 12582912)
	bJ = gW
	goto bT
bU:
	if bI != 0 {
		cK = bH
		cL = cI
		goto b2
	}
	dX = 127
	dY = int32(uint32(bH)>>22) & dX
	bK = dY
	bL = base.B2i32(dY != dX)
	goto bV
bW:
	dZ = gY
	goto bX
bY:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(bE == 1) != 0 {
		goto b8
	}
	d1 = bK
b9:
	cJ = d1
	goto bZ
b8:
	m.StepsLeft = b - 1
	g0 = Fn604(m, Q)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	g1 = m.G1
	if g1 == d0 {
		cM = bK
		cN = bL
		cO = bI
		cP = bJ
		cQ = d0
		goto i
	}
	d1 = g0
	goto b9
b0:
	m.StepsLeft = b - 1
	g3 = Fn611(m, cJ)
	a = m.M
	b = m.StepsLeft
	d2 = g3 + 12
	g4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = d2
	d4 = g4
	goto b1
b3:
	m.StepsLeft = b - 1
	Fn3975(m, Q, bJ, 0, cL)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		cM = cK
		cN = cL
		cO = bI
		cP = bJ
		cQ = 2
		goto i
	}
	goto b4
b5:
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d5 = g8
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(Q))) = af & -3145729
	goto n
ar:
	cR = i + 12
	hl = *(*int32)(unsafe.Add(a, uint32(i)))
	d7 = hl & 8192
	if d7 != 0 {
		goto ca
	}
	cS = cR
cb:
	cT = d7
	p = cS
	cU = base.B2i32(cS == 0)
	O = 2
	T = cR
	goto as
ca:
	hm = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = hm
	goto cb
at:
	if cU != 0 {
		bm = O
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ho = base.B2i32(bM == 0)
	if bM == 0 {
		bm = O
		goto g
	}
	if cT != 0 {
		goto cc
	}
	d8 = T
cd:
	hq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if hq == 1 {
		goto ce
	}
	d9 = 0
cf:
	cV = base.B2i32(ab == 0)
	bN = bM
	aI = ho
	d = bM + d8
	P = d9
	goto au
cc:
	hp = *(*int32)(unsafe.Add(a, uint32(T)))
	d8 = hp
	goto cd
ce:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	d9 = base.B2i32(hr&1 == 0)
	goto cf
av:
	if cV == 0 {
		goto cg
	}
	hv = base.B2i32(uint32(d) <= uint32(p))
	if uint32(d) <= uint32(p) {
		aq = c
		ar = hv
		S = p
		as = bN
		at = aI
		au = I
		av = ab
		aw = d
		ax = f
		ay = J
		az = P
		aA = K
		aB = L
		aC = N
		goto b
	}
	eb = p
	ec = -1
	V = base.B2i32(c <= 0)
	W = f + 28
	goto aw
cg:
	ht = base.B2i32(uint32(d) <= uint32(p))
	if uint32(d) <= uint32(p) {
		aq = c
		ar = ht
		S = p
		as = bN
		at = aI
		au = I
		av = ab
		aw = d
		ax = f
		ay = J
		az = P
		aA = K
		aB = L
		aC = N
		goto b
	}
	ea = -1
	hu = base.B2i32(d != p+1)
	if d != p+1 {
		e0 = hu
		bi = p
		e1 = ea
		de = aI
		df = I
		e2 = ab
		dg = J
		dh = K
		di = L
		dj = N
		goto bl
	}
	ah = p
	dn = p
	aU = ea
	cb = aI
	cc = I
	cd = ab
	ce = d
	cf = f
	cg = J
	ch = P
	ci = K
	cj = L
	ck = N
	goto bo
ay:
	cY = ed
	goto az
aA:
	if cY != 0 {
		eh = cW
		ei = cX
		goto o
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	al = base.I32_extend8_s(aJ)
	hy = base.B2i32(al < 0)
	if al < 0 {
		eh = al
		ei = hy
		goto o
	}
	if e == aJ {
		goto ch
	}
	ef = ak
ci:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(al)
	eg = 1
	aM = g + eg
	aN = aJ
	b8 = aJ
	aO = al
	ao = eg
	aP = ef
	aQ = X
	goto h
o:
	bO = j + 4
	a9 = eh
	c0 = ei
	goto aB
ch:
	ee = 1
	hz = base.B2i32(c <= 0)
	if c <= 0 {
		aM = g
		aN = e
		b8 = aJ
		aO = al
		ao = ee
		aP = hz
		aQ = X
		goto h
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+e))))
	if cZ != 0 {
		aM = g
		aN = e
		b8 = aJ
		aO = al
		ao = ee
		aP = cZ
		aQ = X
		goto h
	}
	ef = cZ
	goto ci
aC:
	m.StepsLeft = b - 1
	hB = Fn639(m, R, d, bO, f)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		r = c
		s = R
		t = g
		u = e
		v = bO
		w = a9
		x = c0
		y = d
		z = f
		A = ak
		B = O
		C = P
		D = T
		E = X
		F = V
		G = W
		H = 7
		goto a
	}
	Y = hB
	goto aD
aE:
	ba = bO
	goto aF
aG:
	if ba != 0 {
		b2 = ba
		b3 = a9
		b4 = ak
		b5 = X
		goto k
	}
	if V != 0 {
		bc = g
		bd = e
		be = ba
		bf = a9
		bg = ak
		bh = X
		goto e
	}
	bP = e
	bQ = base.B2i32(uint32(e) < 256)
	goto aH
aI:
	if bQ != 0 {
		an = bP
		bb = bQ
		aK = ak
		aL = X
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bR = base.B2i32(1073741823 < uint32(bP))
	am = hH
	k = hG
	goto aJ
aK:
	ej = 1
	ek = e << (uint(ej) % 32)
	ev = ek
	q = ek | ej
	goto aN
aL:
	c1 = 0
	hK = m.G1
	if hK == 2 {
		goto cj
	}
	bS = e
	el = c1
	em = c1
ck:
	hS = m.G1
	if hS == 2 {
		goto cl
	}
	c3 = c1
cm:
	hZ = m.G1
	if hZ == 0 {
		goto cn
	}
	bT = el
	c4 = em
co:
	h2 = m.G1
	en = 0
	if base.B2i32(h2 == en)|base.B2i32(c3 == en) != 0 {
		goto cp
	}
	Z = bT
cq:
	h5 = m.G1
	if h5 == 0 {
		goto cr
	}
cs:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(c3 == 1) != 0 {
		goto ct
	}
cu:
	h9 = m.G1
	if h9 == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	il = m.G1
	if il == 1 {
		r = c
		s = R
		t = g
		u = e
		v = bR
		w = am
		x = Y
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = X
		F = V
		G = W
		H = 8
		goto a
	}
	eu = et
	goto aM
cj:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 12
	hO = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(c2)))
	hQ = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	bS = hP
	el = hR
	em = hQ
	goto ck
q:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = es
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bS
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = c4
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 12
	et = 0
	goto p
cl:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	c3 = hY
	goto cm
cn:
	h0 = *(*int32)(unsafe.Add(a, _consts[5]))
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	bT = h1
	c4 = h0
	goto co
cp:
	m.StepsLeft = b - 1
	h3 = Fn1440(m, bT, c4, 10, 20)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		er = bT
		es = 0
		goto q
	}
	Z = h3
	goto cq
cr:
	h6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = h6&-253953 | 57344
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn4765(m, Z)
	a = m.M
	b = m.StepsLeft
	eo = 1
	h8 = m.G1
	if h8 == eo {
		er = Z
		es = eo
		goto q
	}
	goto cu
cv:
	ep = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ep&16384 != 0 {
		goto cw
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = bS
	eq = 1
cx:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = eq
	et = Z
	goto p
cw:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ep&-229377 | 32768
	eq = bS
	goto cx
aO:
	bU = ev
	goto aP
aQ:
	if bU != 0 {
		eI = bU
		eJ = am
		goto aZ
	}
	ag = 256
	goto aR
aS:
	ip = m.G1
	if ip == 2 {
		goto cy
	}
	bV = am
	c6 = q
cz:
	iw = m.G1
	ix = m.G1
	if ix == 2 {
		goto cA
	}
	ex = 0
cB:
	if base.B2i32(iw == 0)|base.B2i32(ex == 0) != 0 {
		goto cC
	}
	ey = bV
cD:
	iG = m.G1
	if iG == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iQ = m.G1
	if iQ == 1 {
		r = c
		s = R
		t = g
		u = e
		v = ag
		w = am
		x = Y
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = V
		G = W
		H = 9
		goto a
	}
	bW = eA
	goto aT
cy:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 8
	it = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(ew)))
	iv = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	bV = iu
	c6 = iv
	goto cz
cF:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bV
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = c6
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 8
	eA = 0
	goto r
cA:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	ex = iD
	goto cB
cC:
	m.StepsLeft = b - 1
	iE = Fn1648(m, bV, c6, 2)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto cF
	}
	ey = iE
	goto cD
cE:
	eA = ey
	goto r
aU:
	iS = base.B2i32(bW == 2)
	if bW == 2 {
		an = ag
		bb = iS
		aK = k
		aL = q
		goto d
	}
	eB = base.B2i32(k == 0)
	if k == 0 {
		bc = g
		bd = e
		be = ag
		bf = eB
		bg = k
		bh = q
		goto e
	}
	c7 = eB
	goto aV
aW:
	iU = m.G1
	if iU == 2 {
		goto cG
	}
	bX = k
	c8 = q
cH:
	i1 = m.G1
	i2 = m.G1
	if i2 == 2 {
		goto cI
	}
	eD = 0
cJ:
	if base.B2i32(i1 == 0)|base.B2i32(eD == 0) != 0 {
		goto cK
	}
	eE = bX
cL:
	jb = m.G1
	if jb == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jl = m.G1
	if jl == 1 {
		r = c
		s = R
		t = g
		u = e
		v = ag
		w = c7
		x = Y
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = V
		G = W
		H = 10
		goto a
	}
	bY = eG
	goto aX
cG:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 8
	iY = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(eC)))
	i0 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	bX = iZ
	c8 = i0
	goto cH
cN:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bX
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = c8
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 8
	eG = 0
	goto s
cI:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	eD = i8
	goto cJ
cK:
	m.StepsLeft = b - 1
	i9 = Fn1648(m, bX, c8, 2)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto cN
	}
	eE = i9
	goto cL
cM:
	eG = eE
	goto s
aY:
	eH = base.B2i32(bY != 2)
	if bY != 2 {
		an = ag
		bb = eH
		aK = k
		aL = q
		goto d
	}
	bc = g
	bd = e
	be = ag
	bf = eH
	bg = k
	bh = q
	goto e
a0:
	eK = 256
	eL = base.B2i32(k == 0)
	if k == 0 {
		an = eK
		bb = eL
		aK = k
		aL = q
		goto d
	}
	bZ = eK
	c9 = eL
	goto a1
a2:
	jp = m.G1
	if jp == 2 {
		goto cO
	}
	b0 = k
	da = q
cP:
	jw = m.G1
	jx = m.G1
	if jx == 2 {
		goto cQ
	}
	eN = 0
cR:
	if base.B2i32(jw == 0)|base.B2i32(eN == 0) != 0 {
		goto cS
	}
	eO = b0
cT:
	jG = m.G1
	if jG == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jQ = m.G1
	if jQ == 1 {
		r = c
		s = R
		t = g
		u = e
		v = bZ
		w = c9
		x = Y
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = V
		G = W
		H = 11
		goto a
	}
	b1 = eQ
	goto a3
cO:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 8
	jt = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(eM)))
	jv = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	b0 = ju
	da = jv
	goto cP
cV:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = 0
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = b0
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = da
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 8
	eQ = 0
	goto t
cQ:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	eN = jD
	goto cR
cS:
	m.StepsLeft = b - 1
	jE = Fn1648(m, b0, da, 2)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		goto cV
	}
	eO = jE
	goto cT
cU:
	eQ = eO
	goto t
a4:
	eR = base.B2i32(b1 != 2)
	if b1 != 2 {
		b2 = bZ
		b3 = eR
		b4 = k
		b5 = q
		goto k
	}
	eS = eR
	goto a5
a6:
	db = j + 16
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(db+an))))
	if jT != 0 {
		bc = g
		bd = e
		be = an
		bf = db
		bg = aK
		bh = aL
		goto e
	}
	eT = db
	goto a7
a8:
	b6 = e
	goto a9
ba:
	if b6 != 0 {
		eV = b6
		goto be
	}
	jW = *(*int32)(unsafe.Add(a, uint32(W)))
	b7 = jW
	goto bb
bc:
	m.StepsLeft = b - 1
	jY = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, Y, g, f)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		r = c
		s = R
		t = g
		u = b7
		v = b2
		w = b3
		x = Y
		y = d
		z = f
		A = b4
		B = O
		C = P
		D = T
		E = b5
		F = V
		G = W
		H = 12
		goto a
	}
	eU = jY
	goto bd
bf:
	j1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eW = j1 + g
	eX = Y
	goto bg
bh:
	j3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eY = j3
	goto bi
bj:
	b9 = R + ao
	eZ = base.B2i32(uint32(b9) < uint32(d))
	if uint32(b9) < uint32(d) {
		R = b9
		g = aM
		e = aN
		ed = eZ
		cW = aO
		cX = ao
		ak = aP
		X = aQ
		goto ax
	}
	dc = b9
	dd = eZ
	goto bk
bm:
	e3 = d - bi
	dk = e3 & 1
	e4 = base.B2i32(c <= 0)
	bj = bi
	ap = bi
	bk = -1
	e5 = e3 & -2
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bk != dl {
		goto u
	}
	if c <= 0 {
		goto cX
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bk+(j+16)))))
	if j7 == 0 {
		goto u
	}
	aR = bj
	aS = bk
v:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ap+1))))
	if dm != aS {
		goto w
	}
	if c <= 0 {
		goto cY
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+aS))))
	if j8 == 0 {
		goto w
	}
	aT = aR
	bl = aS
x:
	e6 = 2
	ca = e5 - e6
	if ca != 0 {
		bj = aT
		ap = ap + e6
		bk = bl
		e5 = ca
		goto cW
	}
	if dk == 0 {
		goto cZ
	}
	e7 = aT
	e8 = ap + 2
	e9 = bl
	fa = ca
	fb = e4
	fc = ap
	fd = dk
	goto bn
u:
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(dl)
	aR = bj + 1
	aS = dl
	goto v
cX:
	aR = bj
	aS = bk
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(dm)
	aT = aR + 1
	bl = dm
	goto x
cY:
	aT = aR
	bl = aS
	goto x
cZ:
	aq = c
	ar = aT
	S = aT
	as = bl
	at = de
	au = df
	av = ca
	aw = e4
	ax = ap
	ay = dg
	az = dk
	aA = dh
	aB = di
	aC = dj
	goto b
bp:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if aU != fe {
		fj = c
		goto y
	}
	ff = 0
	fg = base.B2i32(ff < c)
	if fg == ff {
		goto c0
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aU+(j+16)))))
	fi = base.B2i32(fh == 0)
	if fh == 0 {
		fj = fi
		goto y
	}
	aq = fi
	ar = ah
	S = ah
	as = aU
	at = cb
	au = cc
	av = cd
	aw = ce
	ax = cf
	ay = cg
	az = ch
	aA = ci
	aB = cj
	aC = ck
	goto b
y:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(fe)
	fk = fj
	fl = ah + 1
	goto bq
c0:
	aq = fg
	ar = ah
	S = ah
	as = aU
	at = cb
	au = cc
	av = cd
	aw = ce
	ax = cf
	ay = cg
	az = ch
	aA = ci
	aB = cj
	aC = ck
	goto b
br:
	fm = *(*int32)(unsafe.Add(a, uint32(i)))
	cl = base.B2i32(12582911 < uint32(fm&532676608))
	do = fm
	goto bs
bt:
	cm = do
	fp = cl
	goto bv
bu:
	kd = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(kd)
	goto f
bw:
	fq = kb
	goto bx
by:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(o == 13) != 0 {
		goto c1
	}
	fr = cm
c2:
	dp = fr
	goto bz
c1:
	m.StepsLeft = b - 1
	kf = Fn604(m, i)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		r = cl
		s = cm
		t = S
		u = as
		v = at
		w = au
		x = av
		y = aw
		z = ax
		A = ay
		B = O
		C = az
		D = T
		E = aA
		F = aB
		G = aC
		H = 13
		goto a
	}
	fr = kf
	goto c2
bA:
	dq = 0
	if dp < dq {
		dr = dq
		goto z
	}
	fs = dp & 16777215
	ki = *(*int32)(unsafe.Add(a, _consts[17]))
	if ki <= fs {
		dr = dq
		goto z
	}
	kj = *(*int32)(unsafe.Add(a, uint32(fs*12)+uint32(_consts[18])))
	dr = kj
z:
	ds = *(*int32)(unsafe.Add(a, uint32(dr+12)))
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(kk)
	if ds < 2 {
		goto f
	}
	if ds == 0 {
		goto f
	}
	base.MemoryFill(m, S, int32(0), ds)
	goto f
bB:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if km&32 == 0 {
		goto c3
	}
	ko = *(*int32)(unsafe.Add(a, uint32(i+12)))
	fu = S - ko
	kp = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if fu == kp {
		bm = O
		goto g
	}
	fv = fu
c4:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = fv
	fw = i
	goto bC
c3:
	ft = S - T
	kn = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ft != kn {
		fv = ft
		goto c4
	}
	bm = O
	goto g
bD:
	m.G0 = j + 288
	m.StepsLeft = b
	return bm
}
func Fn4661(m *base.Module, l0 int64, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ej, ek, el, em, en, A, eo, ep, eq, er, es, et, eu, p, b8 int32
	var b9, E, w, ca, x, ev, ew, ex, ey, ez, eA, eB, d, eC, a6, cb int32
	var cc, eD, eE, Z, ap, c, eF, cd, eG, eH, aq, eI, ce, cf, a7, eJ int32
	var a8, eK, eL, eM, eN, eO, a9, eP, eQ, cg, ch, eR, eS, eT, eU, eV int32
	var eW, eX, ba, eY, ci, eZ, e0, ar, bb, e1, cj, e2, e3, q, e4, e5 int32
	var e6, ck, e7, e8, cl, cm, cn, e9, co, fa, cp, cq, fb, fc, fd, fe int32
	var ff, fg, bc, fh, fi, fj, bd, cr, fk, be, fl, cs, fm, ct, as, fn int32
	var aa, at, fo, fp, fq, au, fr, cu, cv, bf, fs, bg, ft, fu, fv, fw int32
	var fx, bh, fy, fz, cw, cx, fA, fB, fC, fD, fE, fF, fG, bi, fH, cy int32
	var fI, fJ, av, bj, fK, cz, fL, fM, r, fN, fO, fP, cA, fQ, fR, cB int32
	var cC, cD, fS, cE, fT, cF, cG, fU, fV, fW, fX, fY, fZ, bk, f0, f1 int32
	var f2, bl, f3, bm, f4, cH, f5, cI, e, f6, aw, f7, cJ, cK, cL, ax int32
	var f8, bn, f9, ga, gb, gc, gd, bo, ge, gf, cM, cN, gg, gh, gi, gj int32
	var gk, gl, gm, bp, gn, cO, gp, gq, ay, bq, gr, cP, gs, gt, s, gu int32
	var gv, gw, cQ, gx, gy, cR, cS, cT, gz, cU, gA, cV, cW, gB, gC, gD int32
	var gE, gF, gG, br, gH, gI, gJ, bs, gK, bt, gL, cX, cY, gM, cZ, bu int32
	var u, gN, bv, gO, c0, c1, bw, c2, c3, az, gP, c4, c5, c6, bx, gQ int32
	var gR, gS, by, gT, aA, gU, aB, gV, c7, gW, gX, c8, H, bz, aC, gY int32
	var aD, gZ, g0, g1, g2, c9, bA, g3, g4, bB, g5, da, aE, aF, aG, g6 int32
	var g7, g8, g9, db, ha, hb, dc, ab, bC, hc, dd, de, df, hd, bD, he int32
	var hf, hg, aH, F, I, J, hh, hi, hj, dg, R, aI, hk, dh, di, bE int32
	var hl, bF, hm, hn, ho, hp, hq, bG, hr, hs, dj, dk, ht, hu, hv, hw int32
	var hx, hy, hz, bH, hA, dl, hB, hC, aJ, bI, hD, dm, hE, hF, t, hG int32
	var hH, hI, dn, hJ, hK, do, dp, dq, hL, dr, hM, ds, dt, hN, hO, hP int32
	var hQ, hR, hS, bJ, hT, hU, hV, bK, hW, bL, hX, y, hY, aK, hZ, du int32
	var dv, dw, aL, h0, h1, h2, bM, h3, aM, S, h4, aN, h5, dx, h6, h7 int32
	var dy, aO, ac, h8, dz, aP, ad, h9, ia, ib, ic, dA, K, id, bN, dB int32
	var dC, dD, ae, bO, dE, dF, dG, af, bP, dH, dI, aQ, ag, dJ, dK, dL int32
	var ie, dM, aR, B, T, aS, bQ, ig, bR, dN, dO, dP, aT, bS, ih, bT int32
	var ii, ij, ik, il, im, bU, in, io, ip, ah, dQ, dR, iq, ir, is, it int32
	var iu, iv, iw, bV, ix, iy, iz, aU, bW, iA, dS, iB, iC, v, iD, iE int32
	var iF, dT, iG, iH, dU, dV, bX, dW, iI, dX, dY, dZ, d0, iJ, iK, iL int32
	var iM, iN, iO, bY, iP, iQ, iR, d1, iS, bZ, iT, z, d2, iU, d3, ai int32
	var aV, iV, iW, iX, iY, iZ, b0, i0, U, i1, i2, d4, i3, i4, d5, aW int32
	var i5, d6, aX, d7, d8, d9, ea, b1, b2, i6, eb, i7, i8, i9, f, g int32
	var h, i, j, k, ja, jb, jc, jd, je, jf, C, jg, jh, ji int32
	var jj, jk, aY, b3, ec, jl, aj, aZ, a0, ak, jm, L, ed, V, b4, l int64
	var ee, a1, a2, al, jn, N, ef, W, b5, b6, eg, a3, a4, am, jo, O int64
	var eh, X, b7, D, a5, an, jp, P, ei, Y, ao, Q, n, o int64
	G = 0
	ej = m.G1
	if ej == 2 {
		goto x
	}
	aY = l0
	p = l1
	b8 = G
	b9 = G
	E = G
	w = G
	ca = G
	x = G
	b3 = 0
y:
	ev = m.G1
	if ev == 2 {
		goto z
	}
	d = G
A:
	eC = m.G1
	if eC == 0 {
		goto B
	}
	Z = b8
	ap = b9
	c = ca
C:
	eF = m.G1
	cd = 0
	if base.B2i32(eF == cd)|base.B2i32(d == cd) != 0 {
		goto D
	}
E:
	eH = m.G1
	if eH == 0 {
		goto F
	}
	aj = aY
	aq = ap
	aZ = b3
G:
	eI = m.G1
	if eI == 0 {
		goto H
	}
	a7 = aq
	ak = aZ
I:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	be = a7
K:
	fl = m.G1
	if fl == 0 {
		as = be
		l = ak
		goto l
	}
	cs = be
	b4 = ak
L:
	fm = m.G1
	if fm != 0 {
		goto M
	}
	ct = base.I32_wrap_i64(b4)
N:
	as = ct
	l = b4
l:
	fn = m.G1
	if fn == 0 {
		goto O
	}
	aa = Z
	at = as
P:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 2) != 0 {
		goto Q
	}
R:
	fq = m.G1
	if fq == 0 {
		goto S
	}
	a1 = aj
	au = at
T:
	fr = m.G1
	if fr == 0 {
		goto U
	}
	al = a1
	bf = au
V:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 3) != 0 {
		goto W
	}
	bm = bf
X:
	f4 = m.G1
	if f4 == 0 {
		b6 = al
		e = bm
		goto m
	}
	b5 = al
	cH = bm
Y:
	f5 = m.G1
	if f5 != 0 {
		goto Z
	}
	cI = base.I32_wrap_i64(b5)
aa:
	b6 = b5
	e = cI
m:
	f6 = m.G1
	if f6 == 0 {
		goto ab
	}
	a3 = b6
	aw = aa
ac:
	f7 = m.G1
	if f7 == 0 {
		goto ad
	}
	am = a3
	ax = aw
ae:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(d == 4) != 0 {
		goto af
	}
	bt = E
ag:
	gL = m.G1
	if gL == 0 {
		D = am
		bu = ax
		u = bt
		goto n
	}
	b7 = am
	cX = ax
	cY = bt
ah:
	gM = m.G1
	if gM != 0 {
		goto ai
	}
	cZ = base.I32_wrap_i64(b7)
aj:
	D = b7
	bu = cX
	u = cZ
n:
	gN = m.G1
	if gN == 0 {
		goto ak
	}
	bv = bu
al:
	gO = m.G1
	if gO == 0 {
		goto am
	}
	az = bv
an:
	gP = m.G1
	if gP == 0 {
		goto ao
	}
	bx = az
ap:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(d == 5) != 0 {
		goto aq
	}
	by = bx
ar:
	gT = m.G1
	if gT == 0 {
		H = by
		bz = w
		aC = x
		goto o
	}
	aA = by
b:
	gU = m.G1
	if gU == 0 {
		goto as
	}
	aB = aA
at:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
	c8 = aB
av:
	H = c8
	bz = w
	aC = x
o:
	gY = m.G1
	if gY != 0 {
		goto aw
	}
	aD = base.B2i32(H&1 == 0)
ax:
	gZ = m.G1
	if aD|gZ != 0 {
		goto ay
	}
	bA = H >> 1
az:
	g3 = m.G1
	if g3 == 0 {
		goto aA
	}
	aE = H
	aF = bA
	aG = aC
aB:
	g6 = m.G1
	if g6|aG == 0 {
		goto aC
	}
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(d == 8) != 0 {
		goto aD
	}
	db = u
aE:
	ha = m.G1
	if ha == 0 {
		goto aF
	}
	dc = aF
aG:
	ab = db
	bC = dc
aH:
	hc = m.G1
	if hc == 0 {
		goto aI
	}
	aH = aE
	F = ab
	I = bC
	J = aG
aJ:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(d == 9) != 0 {
		goto aK
	}
aL:
	hj = m.G1
	if hj == 0 {
		goto aM
	}
	R = aH
	aI = e
aN:
	hk = m.G1
	if hk == 0 {
		goto aO
	}
	an = D
	bE = aI
aP:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(d == 10) != 0 {
		goto aQ
	}
	bL = bE
aR:
	hX = m.G1
	if hX == 0 {
		Q = an
		aO = R
		ac = bL
		goto c
	}
	ao = an
	y = bL
aS:
	hY = m.G1
	if hY != 0 {
		goto aT
	}
	aK = base.B2i32(y == 0)
aU:
	hZ = m.G1
	if hZ == 0 {
		goto aV
	}
	aL = aK
aW:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(d == 11) != 0 {
		goto aX
	}
	bM = y
aY:
	h3 = m.G1
	if h3 == 0 {
		Q = ao
		aO = aL
		ac = bM
		goto c
	}
	aM = aL
	S = bM
d:
	h4 = m.G1
	if h4 == 0 {
		goto aZ
	}
	aN = aM
a0:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(d == 12) != 0 {
		goto a1
	}
	dy = S
a2:
	Q = ao
	aO = aN
	ac = dy
c:
	h8 = m.G1
	if h8 == 0 {
		goto a3
	}
	aP = aO
	ad = ac
a4:
	h9 = m.G1
	if h9|aP == 0 {
		K = ad >> 1
		goto a5
	}
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 13) != 0 {
		goto a6
	}
	dA = ad
a7:
	K = dA
a5:
	id = m.G1
	if id == 0 {
		goto a8
	}
	aR = aP
	B = K
	T = F
	aS = I
	bQ = J
a9:
	ig = m.G1
	if ig == 0 {
		goto ba
	}
	aT = aR
	bS = aS
bb:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 14) != 0 {
		goto bc
	}
	bZ = aT
bd:
	iT = m.G1
	if iT == 0 {
		aW = bZ
		goto e
	}
	z = bZ
	d2 = bS
be:
	iU = m.G1
	if iU == 0 {
		goto bf
	}
	ai = d2
	aV = bQ
bg:
	iV = m.G1
	if iV == 0 {
		goto bh
	}
bi:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 15) != 0 {
		goto bj
	}
	b0 = z
bk:
	i0 = m.G1
	if i0 == 0 {
		aW = b0
		goto e
	}
	U = b0
f:
	i1 = m.G1
	if i1 == 0 {
		goto bl
	}
bm:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 16) != 0 {
		goto bn
	}
	d5 = U
bo:
	aW = d5
e:
	i5 = m.G1
	if i5 == 0 {
		goto bp
	}
bq:
	m.StepsLeft = b
	return
x:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 44
	en = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(en)))
	jj = *(*int64)(unsafe.Add(a, uint32(A)))
	eo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(A)+20))
	er = *(*int32)(unsafe.Add(a, uint32(A)+24))
	es = *(*int32)(unsafe.Add(a, uint32(A)+28))
	et = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jk = *(*int64)(unsafe.Add(a, uint32(A)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aY = jj
	p = eu
	b8 = eo
	b9 = ep
	E = eq
	w = er
	ca = es
	x = et
	b3 = jk
	goto y
a:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = k
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int64)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(C)+36)) = o
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 44
	m.StepsLeft = b
	return
z:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	d = eB
	goto A
B:
	a6 = m.G0
	cb = a6 + -64
	m.G0 = cb
	cc = p + 20
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	eE = eD & 63999
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(eE)
	Z = a6 + -16
	ap = a6 + -8
	c = cb
	goto C
D:
	m.StepsLeft = b - 1
	Fn4567(m, aY, 2000000001, ap, Z)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		n = aY
		f = Z
		g = ap
		h = E
		i = w
		j = x
		o = b3
		k = 0
		goto a
	}
	goto E
F:
	ec = *(*int64)(unsafe.Add(a, uint32(c)+48))
	jl = *(*int64)(unsafe.Add(a, uint32(c)+56))
	aj = jl
	aq = base.B2i32(ec&1 == 0)
	aZ = ec
	goto G
H:
	if aq != 0 {
		cs = aq
		b4 = aZ
		goto L
	}
	a0 = aZ >> 1
	ce = base.B2i32(2147483647 < uint64(a0+1073741824))
	if ce != 0 {
		a7 = ce
		ak = a0
		goto I
	}
	cf = 1
	as = base.I32_wrap_i64(a0)<<(uint(cf)%32) | cf
	l = a0
	goto l
J:
	a8 = 0
	eK = m.G1
	if eK == 2 {
		goto br
	}
	L = ak
	cg = a8
	ch = a8
bs:
	eR = m.G1
	if eR == 2 {
		goto bt
	}
	ba = a8
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	ar = cg
	bb = ch
bw:
	e1 = m.G1
	cj = 0
	if base.B2i32(e1 == cj)|base.B2i32(ba == cj) != 0 {
		goto bx
	}
	q = ar
by:
	e4 = m.G1
	if e4 == 0 {
		goto bz
	}
bA:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(ba == 1) != 0 {
		goto bB
	}
bC:
	e8 = m.G1
	if e8 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = 1
	fk = m.G1
	if fk == cr {
		n = aj
		f = Z
		g = a7
		h = E
		i = w
		j = x
		o = ak
		k = cr
		goto a
	}
	be = bd
	goto K
br:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	jm = *(*int64)(unsafe.Add(a, uint32(a9)))
	eP = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	L = jm
	cg = eQ
	ch = eP
	goto bs
p:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = cq
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = L
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bb
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	bd = 0
	goto g
bt:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	ba = eX
	goto bu
bv:
	if !(uint64(L+1073741824) <= 2147483647) {
		eZ = *(*int32)(unsafe.Add(a, _consts[5]))
		e0 = *(*int32)(unsafe.Add(a, _consts[6]))
		ar = e0
		bb = eZ
		goto bw
	}
	ci = 1
	bd = base.I32_wrap_i64(L)<<(uint(ci)%32) | ci
	goto g
bx:
	m.StepsLeft = b - 1
	e2 = Fn1440(m, ar, bb, 10, 20)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		cp = ar
		cq = 0
		goto p
	}
	q = e2
	goto by
bz:
	e5 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e5&-253953 | 90112
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4765(m, q)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e7 = m.G1
	if e7 == ck {
		cp = q
		cq = ck
		goto p
	}
	goto bC
bD:
	ed = L >> 63
	V = ed ^ L - ed
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if cl&16384 != 0 {
		goto bE
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int64)(unsafe.Add(a, uint32(e9))) = V
	if 4294967296 <= uint64(V) {
		goto bF
	}
	co = base.B2i32(base.I32_wrap_i64(V) != 0)
bG:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = co
bH:
	if L < 0 {
		goto bI
	}
bJ:
	bd = q
	goto g
bE:
	*(*int64)(unsafe.Add(a, uint32(q+8))) = V
	if base.I32_wrap_i64(V) != 0 {
		goto bK
	}
	cm = 0
bL:
	if 4294967296 <= uint64(V) {
		goto bM
	}
	cn = cm
bN:
	*(*int32)(unsafe.Add(a, uint32(q))) = cl&-229377 | cn
	goto bH
bK:
	cm = 32768
	goto bL
bM:
	cn = 65536
	goto bN
bF:
	co = 2
	goto bG
bI:
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = fa & -8193
	goto bJ
M:
	ct = cs
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = as
	aa = c + 56
	at = c + 48
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4567(m, aj, 172801, at, aa)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		n = aj
		f = aa
		g = at
		h = E
		i = w
		j = x
		o = l
		k = 2
		goto a
	}
	goto R
S:
	ee = *(*int64)(unsafe.Add(a, uint32(c)+48))
	a1 = ee
	au = base.B2i32(ee&1 == 0)
	goto T
U:
	if au != 0 {
		b5 = a1
		cH = au
		goto Y
	}
	a2 = a1 >> 1
	cu = base.B2i32(2147483647 < uint64(a2+1073741824))
	if cu != 0 {
		al = a2
		bf = cu
		goto V
	}
	cv = 1
	b6 = a2
	e = base.I32_wrap_i64(a2)<<(uint(cv)%32) | cv
	goto m
W:
	bg = 0
	ft = m.G1
	if ft == 2 {
		goto bO
	}
	N = al
	cw = bg
	cx = bg
bP:
	fA = m.G1
	if fA == 2 {
		goto bQ
	}
	bi = bg
bR:
	fH = m.G1
	if fH == 0 {
		goto bS
	}
	av = cw
	bj = cx
bT:
	fK = m.G1
	cz = 0
	if base.B2i32(fK == cz)|base.B2i32(bi == cz) != 0 {
		goto bU
	}
	r = av
bV:
	fN = m.G1
	if fN == 0 {
		goto bW
	}
bX:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bi == 1) != 0 {
		goto bY
	}
bZ:
	fR = m.G1
	if fR == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f3 = m.G1
	if f3 == 1 {
		n = al
		f = aa
		g = bf
		h = E
		i = w
		j = x
		o = l
		k = 3
		goto a
	}
	bm = bl
	goto X
bO:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 16
	fx = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fx)))
	jn = *(*int64)(unsafe.Add(a, uint32(bh)))
	fy = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	N = jn
	cw = fz
	cx = fy
	goto bP
q:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cG
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = N
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	bl = 0
	goto h
bQ:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bi = fG
	goto bR
bS:
	if !(uint64(N+1073741824) <= 2147483647) {
		fI = *(*int32)(unsafe.Add(a, _consts[5]))
		fJ = *(*int32)(unsafe.Add(a, _consts[6]))
		av = fJ
		bj = fI
		goto bT
	}
	cy = 1
	bl = base.I32_wrap_i64(N)<<(uint(cy)%32) | cy
	goto h
bU:
	m.StepsLeft = b - 1
	fL = Fn1440(m, av, bj, 10, 20)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		cF = av
		cG = 0
		goto q
	}
	r = fL
	goto bV
bW:
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = fO&-253953 | 90112
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn4765(m, r)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fQ = m.G1
	if fQ == cA {
		cF = r
		cG = cA
		goto q
	}
	goto bZ
b0:
	ef = N >> 63
	W = ef ^ N - ef
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if cB&16384 != 0 {
		goto b1
	}
	fS = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int64)(unsafe.Add(a, uint32(fS))) = W
	if 4294967296 <= uint64(W) {
		goto b2
	}
	cE = base.B2i32(base.I32_wrap_i64(W) != 0)
b3:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = cE
b4:
	if N < 0 {
		goto b5
	}
b6:
	bl = r
	goto h
b1:
	*(*int64)(unsafe.Add(a, uint32(r+8))) = W
	if base.I32_wrap_i64(W) != 0 {
		goto b7
	}
	cC = 0
b8:
	if 4294967296 <= uint64(W) {
		goto b9
	}
	cD = cC
ca:
	*(*int32)(unsafe.Add(a, uint32(r))) = cB&-229377 | cD
	goto b4
b7:
	cC = 32768
	goto b8
b9:
	cD = 65536
	goto ca
b2:
	cE = 2
	goto b3
b5:
	fT = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = fT & -8193
	goto b6
Z:
	cI = cH
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	eg = *(*int64)(unsafe.Add(a, uint32(c)+56))
	a3 = eg
	aw = base.B2i32(eg&1 == 0)
	goto ac
ad:
	if aw != 0 {
		b7 = a3
		cX = aw
		cY = E
		goto ah
	}
	a4 = a3 >> 1
	cJ = base.B2i32(2147483647 < uint64(a4+1073741824))
	if cJ != 0 {
		am = a4
		ax = cJ
		goto ae
	}
	cK = 1
	cL = base.I32_wrap_i64(a4) << (uint(cK) % 32)
	D = a4
	bu = cL
	u = cL | cK
	goto n
af:
	bn = 0
	f9 = m.G1
	if f9 == 2 {
		goto cb
	}
	O = am
	cM = bn
	cN = bn
cc:
	gg = m.G1
	if gg == 2 {
		goto cd
	}
	bp = bn
ce:
	gn = m.G1
	if gn == 0 {
		goto cf
	}
	ay = cM
	bq = cN
cg:
	gr = m.G1
	cP = 0
	if base.B2i32(gr == cP)|base.B2i32(bp == cP) != 0 {
		goto ch
	}
	s = ay
ci:
	gu = m.G1
	if gu == 0 {
		goto cj
	}
ck:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(bp == 1) != 0 {
		goto cl
	}
cm:
	gy = m.G1
	if gy == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gK = m.G1
	if gK == 1 {
		n = am
		f = ax
		g = e
		h = E
		i = w
		j = x
		o = l
		k = 4
		goto a
	}
	bt = bs
	goto ag
cb:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 16
	gd = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gd)))
	jo = *(*int64)(unsafe.Add(a, uint32(bo)))
	ge = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	O = jo
	cM = gf
	cN = ge
	goto cc
r:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = cW
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int64)(unsafe.Add(a, uint32(br))) = O
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = bq
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	bs = 0
	goto i
cd:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	bp = gm
	goto ce
cf:
	if !(uint64(O+1073741824) <= 2147483647) {
		gp = *(*int32)(unsafe.Add(a, _consts[5]))
		gq = *(*int32)(unsafe.Add(a, _consts[6]))
		ay = gq
		bq = gp
		goto cg
	}
	cO = 1
	bs = base.I32_wrap_i64(O)<<(uint(cO)%32) | cO
	goto i
ch:
	m.StepsLeft = b - 1
	gs = Fn1440(m, ay, bq, 10, 20)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		cV = ay
		cW = 0
		goto r
	}
	s = gs
	goto ci
cj:
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = gv&-253953 | 90112
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn4765(m, s)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	gx = m.G1
	if gx == cQ {
		cV = s
		cW = cQ
		goto r
	}
	goto cm
cn:
	eh = O >> 63
	X = eh ^ O - eh
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if cR&16384 != 0 {
		goto co
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int64)(unsafe.Add(a, uint32(gz))) = X
	if 4294967296 <= uint64(X) {
		goto cp
	}
	cU = base.B2i32(base.I32_wrap_i64(X) != 0)
cq:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = cU
cr:
	if O < 0 {
		goto cs
	}
ct:
	bs = s
	goto i
co:
	*(*int64)(unsafe.Add(a, uint32(s+8))) = X
	if base.I32_wrap_i64(X) != 0 {
		goto cu
	}
	cS = 0
cv:
	if 4294967296 <= uint64(X) {
		goto cw
	}
	cT = cS
cx:
	*(*int32)(unsafe.Add(a, uint32(s))) = cR&-229377 | cT
	goto cr
cu:
	cS = 32768
	goto cv
cw:
	cT = 65536
	goto cx
cp:
	cU = 2
	goto cq
cs:
	gA = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = gA & -8193
	goto ct
ai:
	cZ = cY
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	bv = base.B2i32(e&1 == 0)
	goto al
am:
	if bv != 0 {
		az = base.B2i32(e == 0)
		goto an
	}
	c0 = 1
	c1 = base.I32_rem_s(e>>(uint(c0)%32), int32(7))
	bw = c1 << (uint(c0) % 32)
	c2 = bw + 14
	if c1 < 0 {
		goto cy
	}
	c3 = bw
cz:
	H = c3 | 1
	bz = bw
	aC = c2
	goto o
cy:
	c3 = c2
	goto cz
ao:
	if az != 0 {
		aA = az
		goto b
	}
	c4 = e & 2
	if c4 != 0 {
		aA = c4
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	c6 = base.B2i32(c5&31 != 10)
	if c5&31 != 10 {
		aA = c6
		goto b
	}
	bx = c6
	goto ap
aq:
	m.StepsLeft = b - 1
	gR = Fn409(m, e, 15)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		n = D
		f = bx
		g = e
		h = u
		i = w
		j = x
		o = l
		k = 5
		goto a
	}
	by = gR
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15
	aB = c + 32
	goto at
au:
	c7 = 1
	m.StepsLeft = b - 1
	gW = Fn5050(m, e, 37, c7, aB)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == c7 {
		n = D
		f = aB
		g = e
		h = u
		i = w
		j = x
		o = l
		k = 6
		goto a
	}
	c8 = gW
	goto av
aw:
	aD = bz
	goto ax
ay:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 7) != 0 {
		goto cA
	}
	c9 = aD
cB:
	bA = c9
	goto az
cA:
	m.StepsLeft = b - 1
	g1 = Fn2657(m, H)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		n = D
		f = H
		g = e
		h = u
		i = aD
		j = aC
		o = l
		k = 7
		goto a
	}
	c9 = g1
	goto cB
aA:
	g4 = base.I32_rem_s(bA+4, int32(7))
	bB = p + 20
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	da = g4<<6&448 | g5&-449
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(da)
	aE = bB
	aF = da
	aG = base.B2i32(u&1 == 0)
	goto aB
aC:
	ab = u >> 1
	bC = aF
	goto aH
aD:
	m.StepsLeft = b - 1
	g8 = Fn2657(m, u)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		n = D
		f = aE
		g = e
		h = u
		i = aF
		j = aG
		o = l
		k = 8
		goto a
	}
	db = g8
	goto aE
aF:
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	dc = hb
	goto aG
aI:
	dd = p + 20
	de = 60
	df = base.I32_div_s(ab, de)
	hd = bC&65472 | (df<<2+ab)&63
	*(*uint16)(unsafe.Add(a, uint32(dd))) = uint16(hd)
	bD = p + 16
	he = *(*int32)(unsafe.Add(a, uint32(bD)))
	hf = base.I32_rem_s(df, de)
	hg = base.I32_div_s(ab, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(bD))) = he&-536608769 | (hf<<23&528482304 | hg<<18&8126464)
	aH = c + 40
	F = c + 44
	I = bD
	J = dd
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4645(m, e, 292195, aH, F)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		n = D
		f = aH
		g = e
		h = F
		i = I
		j = J
		o = l
		k = 9
		goto a
	}
	goto aL
aM:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = base.B2i32(dg&1 == 0)
	aI = dg
	goto aN
aO:
	if R != 0 {
		ao = D
		y = aI
		goto aS
	}
	a5 = base.I64_extend_i32_s(aI>>1) * 400
	dh = base.B2i32(2147483647 < uint64(a5+1073741824))
	if dh != 0 {
		an = a5
		bE = dh
		goto aP
	}
	di = 1
	Q = a5
	aO = R
	ac = base.I32_wrap_i64(a5)<<(uint(di)%32) | di
	goto c
aQ:
	bF = 0
	hm = m.G1
	if hm == 2 {
		goto cC
	}
	P = an
	dj = bF
	dk = bF
cD:
	ht = m.G1
	if ht == 2 {
		goto cE
	}
	bH = bF
cF:
	hA = m.G1
	if hA == 0 {
		goto cG
	}
	aJ = dj
	bI = dk
cH:
	hD = m.G1
	dm = 0
	if base.B2i32(hD == dm)|base.B2i32(bH == dm) != 0 {
		goto cI
	}
	t = aJ
cJ:
	hG = m.G1
	if hG == 0 {
		goto cK
	}
cL:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(bH == 1) != 0 {
		goto cM
	}
cN:
	hK = m.G1
	if hK == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hW = m.G1
	if hW == 1 {
		n = an
		f = R
		g = bE
		h = F
		i = I
		j = J
		o = l
		k = 10
		goto a
	}
	bL = bK
	goto aR
cC:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 16
	hq = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hq)))
	jp = *(*int64)(unsafe.Add(a, uint32(bG)))
	hr = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	P = jp
	dj = hs
	dk = hr
	goto cD
s:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = dt
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = P
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bI
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 16
	bK = 0
	goto j
cE:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	bH = hz
	goto cF
cG:
	if !(uint64(P+1073741824) <= 2147483647) {
		hB = *(*int32)(unsafe.Add(a, _consts[5]))
		hC = *(*int32)(unsafe.Add(a, _consts[6]))
		aJ = hC
		bI = hB
		goto cH
	}
	dl = 1
	bK = base.I32_wrap_i64(P)<<(uint(dl)%32) | dl
	goto j
cI:
	m.StepsLeft = b - 1
	hE = Fn1440(m, aJ, bI, 10, 20)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		ds = aJ
		dt = 0
		goto s
	}
	t = hE
	goto cJ
cK:
	hH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hH&-253953 | 90112
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn4765(m, t)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hJ = m.G1
	if hJ == dn {
		ds = t
		dt = dn
		goto s
	}
	goto cN
cO:
	ei = P >> 63
	Y = ei ^ P - ei
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if do&16384 != 0 {
		goto cP
	}
	hL = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int64)(unsafe.Add(a, uint32(hL))) = Y
	if 4294967296 <= uint64(Y) {
		goto cQ
	}
	dr = base.B2i32(base.I32_wrap_i64(Y) != 0)
cR:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = dr
cS:
	if P < 0 {
		goto cT
	}
cU:
	bK = t
	goto j
cP:
	*(*int64)(unsafe.Add(a, uint32(t+8))) = Y
	if base.I32_wrap_i64(Y) != 0 {
		goto cV
	}
	dp = 0
cW:
	if 4294967296 <= uint64(Y) {
		goto cX
	}
	dq = dp
cY:
	*(*int32)(unsafe.Add(a, uint32(t))) = do&-229377 | dq
	goto cS
cV:
	dp = 32768
	goto cW
cX:
	dq = 65536
	goto cY
cQ:
	dr = 2
	goto cR
cT:
	hM = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hM & -8193
	goto cU
aT:
	aK = R
	goto aU
aV:
	if aK != 0 {
		aM = aK
		S = y
		goto d
	}
	du = y & 2
	if du != 0 {
		aM = du
		S = y
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	dw = base.B2i32(dv&31 != 10)
	if dv&31 != 10 {
		aM = dw
		S = y
		goto d
	}
	aL = dw
	goto aW
aX:
	m.StepsLeft = b - 1
	h1 = Fn403(m, y, 801)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		n = ao
		f = aL
		g = y
		h = F
		i = I
		j = J
		o = l
		k = 11
		goto a
	}
	bM = h1
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 801
	aN = c + 16
	goto a0
a1:
	dx = 1
	m.StepsLeft = b - 1
	h6 = Fn5050(m, S, 42, dx, aN)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == dx {
		n = ao
		f = aN
		g = S
		h = F
		i = I
		j = J
		o = l
		k = 12
		goto a
	}
	dy = h6
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	dz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aP = base.B2i32(dz&1 == 0)
	ad = dz
	goto a4
a6:
	m.StepsLeft = b - 1
	ib = Fn2657(m, ad)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		n = Q
		f = aP
		g = ad
		h = F
		i = I
		j = J
		o = l
		k = 13
		goto a
	}
	dA = ib
	goto a7
a8:
	if 11016 <= K {
		goto cZ
	}
	bN = K
c0:
	dB = 36524
	dC = base.I32_div_s(bN, dB)
	dD = dC * 100
	ae = bN - dC*dB
	if 11016 <= ae {
		goto c1
	}
	bO = ae
c2:
	dE = 1461
	dF = base.I32_div_s(bO, dE)
	dG = dD + 1970 + dF<<2
	af = bO - dF*dE
	if 789 <= af {
		goto c3
	}
	bP = af
c4:
	dH = 365
	dI = base.I32_div_s(base.I32_extend16_s(bP), dH)
	aQ = dG + base.I32_extend16_s(dI)
	ag = base.I32_extend16_s(bP - dI*dH)
k:
	dJ = 1
	dK = (ag + dJ) & 511
	dL = p + 16
	ie = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dK | ie&-512
	dM = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = dM
	B = aQ
	T = ag
	aS = base.B2i32(dM&dJ == 0)
	bQ = dK
	goto a9
cZ:
	if !(uint32(K) <= 11322) {
		bN = K - 1
		goto c0
	}
	aQ = 2000
	ag = K - 10957
	goto k
c1:
	if !(uint32(ae) <= 11321) {
		bO = ae + 1
		goto c2
	}
	aQ = dD + 2000
	ag = ae - 10957
	goto k
c3:
	if !(uint32(af) <= 1095) {
		bP = af - 1
		goto c4
	}
	aQ = dG + 2
	ag = af - 730
	goto k
ba:
	if aS != 0 {
		z = aR
		d2 = aS
		goto be
	}
	bR = B + aR>>1
	dN = 0
	dO = base.B2i32(bR+1073741824 < dN)
	if dO != dN {
		aT = bR
		bS = dO
		goto bb
	}
	dP = 1
	aW = bR<<(uint(dP)%32) | dP
	goto e
bc:
	bT = 0
	ii = m.G1
	if ii == 2 {
		goto c5
	}
	ah = aT
	dQ = bT
	dR = bT
c6:
	iq = m.G1
	if iq == 2 {
		goto c7
	}
	bV = bT
c8:
	ix = m.G1
	if ix == 0 {
		goto c9
	}
	aU = dQ
	bW = dR
da:
	iA = m.G1
	dS = 0
	if base.B2i32(iA == dS)|base.B2i32(bV == dS) != 0 {
		goto db
	}
	v = aU
dc:
	iD = m.G1
	if iD == 0 {
		goto dd
	}
de:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(bV == 1) != 0 {
		goto df
	}
dg:
	iH = m.G1
	if iH == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iS = m.G1
	if iS == 1 {
		n = Q
		f = aT
		g = B
		h = T
		i = bS
		j = bQ
		o = l
		k = 14
		goto a
	}
	bZ = d1
	goto bd
c5:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 12
	im = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(bU)))
	io = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ah = in
	dQ = ip
	dR = io
	goto c6
u:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = d0
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ah
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bW
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 12
	d1 = 0
	goto t
c7:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bV = iw
	goto c8
c9:
	iy = *(*int32)(unsafe.Add(a, _consts[5]))
	iz = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = iz
	bW = iy
	goto da
db:
	m.StepsLeft = b - 1
	iB = Fn1440(m, aU, bW, 10, 20)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		dZ = aU
		d0 = 0
		goto u
	}
	v = iB
	goto dc
dd:
	iE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = iE&-253953 | 57344
	goto de
df:
	m.StepsLeft = b - 1
	Fn4765(m, v)
	a = m.M
	b = m.StepsLeft
	dT = 1
	iG = m.G1
	if iG == dT {
		dZ = v
		d0 = dT
		goto u
	}
	goto dg
dh:
	dU = ah >> 31
	dV = dU ^ ah - dU
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if bX&16384 != 0 {
		goto di
	}
	iI = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dV
	dX = bX
	dY = 1
dj:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = dY
	if ah < 0 {
		goto dk
	}
dl:
	d1 = v
	goto t
di:
	dW = bX&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	dX = dW
	dY = dV
	goto dj
dk:
	*(*int32)(unsafe.Add(a, uint32(v))) = dX & -8193
	goto dl
bf:
	d3 = 1
	ai = B<<(uint(d3)%32) | d3
	aV = base.B2i32(z == 0)
	goto bg
bh:
	if aV != 0 {
		U = z
		goto f
	}
	if z&2 != 0 {
		U = z
		goto f
	}
	iW = *(*int32)(unsafe.Add(a, uint32(z)))
	if iW&31 != 10 {
		U = z
		goto f
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	iY = Fn397(m, z, ai)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		n = Q
		f = z
		g = B
		h = T
		i = ai
		j = aV
		o = l
		k = 15
		goto a
	}
	b0 = iY
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	goto bm
bn:
	d4 = 1
	m.StepsLeft = b - 1
	i3 = Fn5050(m, U, 43, d4, c)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == d4 {
		n = Q
		f = U
		g = B
		h = T
		i = ai
		j = aV
		o = l
		k = 16
		goto a
	}
	d5 = i3
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	d6 = 0
	if B < d6 {
		goto dm
	}
	aX = B
dn:
	if aX&3 == 0 {
		goto do
	}
v:
	b1 = 17210416
	b2 = 17210048
w:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(T+b2))))
	eb = p + 16
	i7 = *(*int32)(unsafe.Add(a, uint32(eb)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+T))))
	*(*int32)(unsafe.Add(a, uint32(eb))) = i6<<9&7680 | i7&-261633 | i8&31<<13
	i9 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = i9
	m.G0 = c - -64
	goto bq
dm:
	aX = d6 - B
	goto dn
do:
	d7 = 17209680
	d8 = 17209312
	d9 = 100
	ea = base.I32_div_u_s(aX, d9)
	if ea*d9 != aX {
		b1 = d7
		b2 = d8
		goto w
	}
	if ea&3 == 0 {
		b1 = d7
		b2 = d8
		goto w
	}
	goto v
	goto v
}
func Fn4684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, dJ, dK, dL, dM, dN, c, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, j, u, J, ac, ad, p, K, b2, b3, b4, aO, b5, b6, aP int32
	var b7, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, ef, eg, eh int32
	var ei, ej, ek, el, aq, em, en, ar, b8, b9, ca, cb, cc, as, aQ, q int32
	var aR, v, L, eo, cd, ce, N, w, cf, aS, cg, ep, ch, ci, x, y int32
	var eq, cj, aT, ck, aU, er, cl, cm, es, et, aV, eu, cn, at, co, cp int32
	var cq, cr, cs, O, P, Q, R, ev, ew, ct, cu, au, aW, ex, cv, ey int32
	var cw, ez, av, eA, cx, cy, aX, cz, cA, cB, cC, eB, cD, z, aY, aZ int32
	var a0, a1, a2, eC, cE, cF, cG, cH, cI, cJ, cK, aw, ax, a3, a4, a5 int32
	var a6, a7, ay, a8, S, a9, r, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var eD, cL, cM, cN, cO, cP, cQ, cR, A, cS, f, bj, n, T, cT, cU int32
	var cV, cW, cX, az, U, cY, cZ, eE, eF, k, eG, bk, c0, c1, c2, c3 int32
	var bl, c4, aA, bm, eH, c5, eI, eJ, eK, bn, c6, eL, eM, eN, eO, bo int32
	var eP, c7, V, aB, W, s, B, C, D, E, F, G, eQ, H, eR, eS int32
	var eT, eU, eV, h, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, g int32
	var c8, c9, da, aC, aD, db, bp, bq, aE, br, e7, e8, e9, fa, fb, fc int32
	var fd, bs, fe, ff, bt, dc, aF, o, aG, I, fg, aH, dd, de, fh, fi int32
	var fj, df, fk, X, Y, t, fl, dg, fm, fn, Z, fo, dh, di, fp, fq int32
	var fr, dj, bu, bv, fs, ft, dk, fu, bw, aI, bx, by, fv, fw, dl, fx int32
	var dm, dn, fy, do, dp, dq, dr, ds, fz, fA, fB, fC, fD, fE, i, fF int32
	var fG, fH, dt, fI, l, fJ, fK, fL, aJ, aa, fM, du, bz, aK, bA, dv int32
	var aL, dw, dx, dy, dz, bB, dA, bC, dB, dC, bD, dD, fN, aM, ab, fO int32
	var dE, dF, bE, dG, fP, dH, aN, dI, bF, fQ, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var fR, fS, fT, fU, fV, fW, d, fX, fY, fZ int32
	e = 0
	dJ = m.G1
	if dJ == 2 {
		goto l
	}
	j = l0
	u = l1
	J = l2
	ac = l3
	ad = l4
	p = l5
	K = l6
	b2 = e
	b3 = e
	b4 = e
	aO = e
	b5 = e
	b6 = e
	aP = e
	b7 = e
	ae = e
	af = e
	ag = e
	ah = e
	ai = e
	aj = e
	ak = e
	al = e
	am = e
	an = e
	ao = e
	ap = e
m:
	ef = m.G1
	if ef == 2 {
		goto n
	}
	aq = e
o:
	em = m.G1
	if em == 0 {
		goto p
	}
	as = b2
	aQ = b3
	q = b4
	aR = b5
	v = b6
	L = b7
q:
	eo = m.G1
	if eo == 0 {
		goto r
	}
	cd = as
	ce = aQ
s:
	N = cd
	w = ce
	cf = aO
	aS = aR
	cg = aP
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if ep == 0 {
		goto u
	}
	x = cf
	y = cg
v:
	eq = m.G1
	if eq == 0 {
		goto w
	}
	aU = aS
x:
	er = m.G1
	cl = 0
	if base.B2i32(er == cl)|base.B2i32(aq == cl) != 0 {
		goto y
	}
z:
	et = m.G1
	if et == 0 {
		goto A
	}
	aV = aU
B:
	eu = m.G1
	if eu == 0 {
		goto C
	}
	cp = N
	cq = w
	cr = x
D:
	cs = cp
	O = cq
	P = cr
	Q = aV
	R = y
E:
	ev = m.G1
	if ev == 0 {
		goto F
	}
	au = u
	aW = cs
G:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aq == 1) != 0 {
		goto H
	}
	av = O
I:
	eA = m.G1
	if eA == 0 {
		goto J
	}
	cy = au
	aX = aW
	cz = av
	cA = P
	cB = Q
	cC = R
K:
	eB = m.G1
	if eB != 0 {
		goto L
	}
	cD = aX
M:
	z = cy
	aY = aX
	aZ = cz
	a0 = cA
	a1 = cD
	a2 = cC
c:
	eC = m.G1
	if eC == 0 {
		goto N
	}
	cI = J
	cJ = aY
	cK = a0
	aw = ah
	ax = ai
	a3 = am
	a4 = an
	a5 = ao
O:
	a6 = z
	a7 = cI
	ay = cJ
	a8 = aZ
	S = q
	a9 = cK
	r = a1
	ba = v
	bb = a2
	bc = ae
	bd = af
	be = ag
	bf = aj
	bg = ak
	bh = al
	bi = ap
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = m.G1
	if eD == 0 {
		goto P
	}
	cM = a6
	cN = a7
	cO = a8
	cP = bf
	cQ = bg
Q:
	cR = cM
	A = cN
	cS = ay
	f = cO
	bj = S
	n = a9
	T = r
	cT = ba
	cU = bb
	cV = bc
	cW = bd
	cX = be
	az = cP
	U = cQ
	cY = bh
	cZ = bi
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto S
	}
	V = cR
	aB = cS
	W = bj
	s = cT
	B = cU
	C = cV
	D = cW
	E = cX
	F = cY
	G = cZ
T:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aq == 2) != 0 {
		goto U
	}
	l = aB
V:
	fJ = m.G1
	if fJ == 0 {
		goto W
	}
	dy = V
	dz = A
	bB = l
	dA = f
	bC = W
	dB = n
	dC = T
	bD = az
	dD = U
X:
	fN = m.G1
	if bD&base.B2i32(fN == 0) != 0 {
		a6 = dy
		a7 = dz
		ay = bB
		a8 = dA
		S = bC
		a9 = dB
		r = dC
		ba = s
		bb = B
		bc = C
		bd = D
		be = E
		bf = bD
		bg = dD
		bh = F
		bi = G
		goto d
	}
	aM = bB
	ab = bC
a:
	fO = m.G1
	if fO == 0 {
		goto Y
	}
	dI = aM
Z:
	bF = dI
e:
	fQ = m.G1
	if fQ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 108
	dN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+92))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = dO
	u = ee
	J = dP
	ac = dQ
	ad = dR
	p = dS
	K = dT
	b2 = dU
	b3 = dV
	b4 = dW
	aO = dX
	b5 = dY
	b6 = dZ
	aP = d0
	b7 = d1
	ae = d2
	af = d3
	ag = d4
	ah = d5
	ai = d6
	aj = d7
	ak = d8
	al = d9
	am = ea
	an = eb
	ao = ec
	ap = ed
	goto m
b:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = b1
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bW
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bY
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = b0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 108
	m.StepsLeft = b
	return 0
n:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aq = el
	goto o
p:
	en = m.G0
	ar = en - 16
	m.G0 = ar
	b8 = *(*int32)(unsafe.Add(a, uint32(j+44)))
	b9 = b8 + 20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ar + 15
	if ca == 5 {
		goto ab
	}
ac:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, uint32(j+56)))
	as = base.B2i32(cc-1 < cb)
	aQ = ca
	q = cc
	aR = cb
	v = b8
	L = ar
	goto q
ab:
	*(*int32)(unsafe.Add(a, uint32(b9))) = 3
	goto ac
r:
	if as != 0 {
		cs = as
		O = aQ
		P = aO
		Q = aR
		R = aP
		goto E
	}
	cd = q
	ce = v + q*24 - 4
	goto s
u:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = 2
	x = ch
	y = base.B2i32(uint32(ch-ci) < uint32(ci))
	goto v
w:
	if y != 0 {
		aV = aS
		goto B
	}
	cj = base.B2i32(6 < uint32(x))
	if cj == 0 {
		goto ad
	}
	ck = cj
ae:
	aU = ck
	goto x
ad:
	aT = int32(1) << (uint(x) % 32) & 115
	if aT != 0 {
		cy = u
		aX = N
		cz = w
		cA = x
		cB = aT
		cC = y
		goto K
	}
	ck = aT
	goto ae
y:
	cm = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16787757, cm)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bG = u
		bH = J
		bI = N
		bJ = w
		bK = q
		bL = x
		bM = aU
		bN = v
		bO = y
		bP = ae
		bQ = af
		bR = ag
		bS = ah
		bT = ai
		bU = aj
		bV = ak
		bW = al
		bX = am
		bY = an
		bZ = ao
		b0 = ap
		b1 = cm
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cn = w - 24
	at = N - 1
	co = base.B2i32(0 < at)
	if 0 < at {
		N = at
		w = cn
		cf = co
		aS = aV
		cg = y
		goto t
	}
	cp = at
	cq = cn
	cr = co
	goto D
F:
	ew = base.B2i32(p&262144 == 0)
	if p&262144 == 0 {
		z = u
		aY = ew
		aZ = O
		a0 = P
		a1 = Q
		a2 = R
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v+q*24-4)))
	cu = base.B2i32(ct != 2)
	if ct != 2 {
		z = u
		aY = cu
		aZ = O
		a0 = P
		a1 = Q
		a2 = R
		goto c
	}
	au = p&-393217 | 131072
	aW = cu
	goto G
H:
	cv = 0
	m.StepsLeft = b - 1
	ey = Fn4684(m, j, cv, cv, ac, ad, au, K)
	a = m.M
	b = m.StepsLeft
	cw = 1
	ez = m.G1
	if ez == cw {
		bG = au
		bH = J
		bI = aW
		bJ = O
		bK = q
		bL = P
		bM = Q
		bN = v
		bO = R
		bP = ae
		bQ = af
		bR = ag
		bS = ah
		bT = ai
		bU = aj
		bV = ak
		bW = al
		bX = am
		bY = an
		bZ = ao
		b0 = ap
		b1 = cw
		goto b
	}
	av = ey
	goto I
J:
	if av == 3 {
		goto af
	}
	cx = av
ag:
	bF = cx
	goto e
af:
	cx = 5
	goto ag
L:
	cD = cB
	goto M
N:
	cE = L + 15
	if z != 0 {
		goto ah
	}
	cF = cE
ai:
	cG = L + 8
	if z != 0 {
		goto aj
	}
	cH = cG
ak:
	cI = cG
	cJ = cE
	cK = p
	aw = j + 60
	ax = j + 56
	a3 = cF
	a4 = cH
	a5 = j + 44
	goto O
ah:
	cF = J
	goto ai
aj:
	cH = z
	goto ak
P:
	if S <= r {
		aM = ay
		ab = S
		goto a
	}
	cL = r * 24
	cM = cL
	cN = cL - 16
	cO = r + 1
	cP = 0
	cQ = r
	goto Q
S:
	eF = *(*int32)(unsafe.Add(a, uint32(a5)))
	k = A + eF
	if f != 1 {
		goto al
	}
	bk = a4
	c0 = a3
am:
	c1 = 1
	c2 = f - c1
	if c2 != bj-c1 {
		goto an
	}
	bn = ac
	c6 = ad
ao:
	eL = *(*int32)(unsafe.Add(a, uint32(bn)))
	eM = *(*int32)(unsafe.Add(a, uint32(bk)))
	eN = *(*int32)(unsafe.Add(a, uint32(k+16)))
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if c2 == eO {
		goto ap
	}
	bo = n | 131072
aq:
	eP = base.B2i32(f != 1)
	if f != 1 {
		goto ar
	}
	c7 = bo
as:
	V = bk
	aB = c7
	W = eP
	s = bn
	B = c6
	C = eM
	D = eL
	E = k + 36
	F = c0
	G = eN
	goto T
al:
	eG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bk = k
	c0 = eG
	goto am
an:
	c3 = k + 20
	bl = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = k + 24
	aA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if bl != aA {
		goto at
	}
au:
	eK = *(*int32)(unsafe.Add(a, uint32(k+32)))
	bn = k + 28
	c6 = eK
	goto ao
at:
	bm = k + 28
	eH = *(*int32)(unsafe.Add(a, uint32(bm)))
	c5 = eH - aA
	if c5 != 0 {
		goto av
	}
aw:
	eI = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = eJ + (bl - aA)
	goto au
av:
	base.MemoryCopy(m, bl, aA, c5)
	goto aw
ap:
	bo = n
	goto aq
ar:
	c7 = bo & -262145
	goto as
U:
	H = 0
	eR = m.G1
	if eR == 2 {
		goto ax
	}
	g = G
	c8 = H
	c9 = H
	da = H
	aC = aB
	aD = B
	db = H
	bp = H
	bq = V
	aE = s
	br = F
ay:
	e7 = m.G1
	if e7 == 2 {
		goto az
	}
	bs = H
aA:
	fe = m.G1
	if fe == 0 {
		goto aB
	}
	aF = c8
	o = c9
	aG = da
	I = db
aC:
	fg = m.G1
	if fg == 0 {
		goto aD
	}
	X = aF
	Y = aG
	t = bp
aE:
	fl = m.G1
	dg = 0
	if base.B2i32(fl == dg)|base.B2i32(bs == dg) != 0 {
		goto aF
	}
	Z = o
aG:
	fo = m.G1
	if fo == 0 {
		goto aH
	}
	bw = X
	aI = Z
	bx = Y
	by = t
f:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(bs == 1) != 0 {
		goto aI
	}
	dm = aI
aJ:
	dn = dm
aK:
	fy = m.G1
	if fy == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fI = m.G1
	if fI == 1 {
		bG = V
		bH = A
		bI = aB
		bJ = f
		bK = W
		bL = n
		bM = T
		bN = s
		bO = B
		bP = C
		bQ = D
		bR = E
		bS = aw
		bT = ax
		bU = az
		bV = U
		bW = F
		bX = a3
		bY = a4
		bZ = a5
		b0 = G
		b1 = 2
		goto b
	}
	l = dt
	goto V
ax:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 44
	eV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	eX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	g = eZ
	c8 = e1
	c9 = e6
	da = e2
	aC = e0
	aD = eY
	db = e3
	bp = e4
	bq = eW
	aE = e5
	br = eX
	goto ay
h:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = ds
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = do
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dq
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dp
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = dr
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 44
	dt = 0
	goto g
az:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bs = fd
	goto aA
aB:
	ff = m.G0
	bt = ff - 16
	m.G0 = bt
	dc = *(*int32)(unsafe.Add(a, uint32(g+32)))
	aF = bt
	o = dc
	aG = base.B2i32(dc == 0)
	I = bt
	goto aC
aD:
	if aG != 0 {
		bw = aF
		aI = o
		bx = aG
		by = bp
		goto f
	}
	aH = aF - (o+15)&-16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aH
	dd = 36
	de = g + dd
	fh = *(*int32)(unsafe.Add(a, uint32(g)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh+dd)))
	if 9 <= fi {
		goto aM
	}
	df = de
aN:
	if o != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
	X = aC | 131072
	Y = I + 12
	t = aH + o
	goto aE
aM:
	fj = *(*int32)(unsafe.Add(a, uint32(de)))
	df = fj
	goto aN
aO:
	fk = *(*int32)(unsafe.Add(a, uint32(g+28)))
	base.MemoryCopy(m, aH, df+fk, o)
	goto aP
aF:
	m.StepsLeft = b - 1
	fm = Fn4736(m, Y, aE, t, aD, g, X)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		do = X
		dp = o
		dq = Y
		dr = t
		ds = 0
		goto h
	}
	Z = fm
	goto aG
aH:
	if Z == 3 {
		bw = X
		aI = Z
		bx = Y
		by = t
		goto f
	}
	dh = 36
	di = g + dh
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+dh)))
	if 9 <= fq {
		goto aQ
	}
	dj = di
aR:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bv = t - bu
	if bu == t {
		goto i
	}
	if bv == 0 {
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g+32)))
	ft = *(*int32)(unsafe.Add(a, uint32(g+28)))
	base.MemoryCopy(m, fs+(dj+ft), bu, bv)
i:
	dk = g + 32
	fu = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bv + fu
	dn = Z
	goto aK
aQ:
	fr = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = fr
	goto aR
aI:
	m.StepsLeft = b - 1
	fw = Fn4736(m, bq, aE, br, aD, g, aC)
	a = m.M
	b = m.StepsLeft
	dl = 1
	fx = m.G1
	if fx == dl {
		do = bw
		dp = aI
		dq = bx
		dr = by
		ds = dl
		goto h
	}
	dm = fw
	goto aJ
aL:
	m.G0 = I + 16
	dt = dn
	goto g
W:
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	fK = *(*int32)(unsafe.Add(a, uint32(V)))
	if fK == C {
		goto aS
	}
aT:
	aJ = 1
aU:
	if 6 < uint32(l) {
		goto j
	}
	if l != 4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = f
j:
	du = U + 1
	if W != 0 {
		goto aW
	}
	bz = n & -262145
aX:
	if n&262144 != 0 {
		goto aY
	}
	aK = T
aZ:
	if W != 0 {
		goto a0
	}
	bA = aK
a1:
	dv = A + 24
	aL = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = base.B2i32(f < aL)
	dx = f + 1
	if f < aL {
		cR = aK
		A = dv
		cS = dw
		f = dx
		bj = aL
		n = bz
		T = bA
		cT = s
		cU = B
		cV = C
		cW = D
		cX = E
		az = aJ
		U = du
		cY = F
		cZ = G
		goto R
	}
	dy = aK
	dz = dv
	bB = dw
	dA = dx
	bC = aL
	dB = bz
	dC = bA
	bD = aJ
	dD = du
	goto X
aS:
	fL = *(*int32)(unsafe.Add(a, uint32(s)))
	if D == fL {
		aJ = az
		goto aU
	}
	goto aT
aV:
	if int32(1)<<(uint(l)%32)&99 == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(ax)))
	if f == 0 {
		aM = l
		ab = aa
		goto a
	}
	fM = base.B2i32(f != aa)
	if f != aa {
		a6 = fM
		a7 = A
		ay = l
		a8 = f
		S = aa
		a9 = p
		r = f
		ba = s
		bb = B
		bc = C
		bd = D
		be = E
		bf = aJ
		bg = U
		bh = F
		bi = G
		goto d
	}
	aM = l
	ab = aa
	goto a
aW:
	bz = n
	goto aX
aY:
	aK = 1
	goto aZ
a0:
	bA = T
	goto a1
Y:
	dE = ab*24 + 20
	dF = ab
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = dF - 1
	if bE < 0 {
		goto a3
	}
	dG = dE - 24
	fP = *(*int32)(unsafe.Add(a, uint32(j+44)))
	dH = dG + fP
	aN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aN == 3 {
		dE = dG
		dF = bE
		goto a2
	}
	if 6 < uint32(aN) {
		goto k
	}
	if int32(1)<<(uint(aN)%32)&99 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = 3
k:
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	bF = aN
	goto e
a3:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	dI = 3
	goto Z
aa:
	m.G0 = L + 16
	m.StepsLeft = b
	return bF
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, fg, fh, fi, fj, fk, E, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var d, ap, q, aq, W, c1, X, c2, Y, fu, fv, fw, fx, fy, fz, fA int32
	var f, fB, fC, c3, Z, D, fD, fE, fF, bP, fG, bQ, aT, fH, c4, fI int32
	var c5, fJ, bR, fK, c6, aa, ar, fL, c7, fM, fN, aU, fO, c8, fP, fQ int32
	var F, ab, c9, bS, da, fR, as, db, fS, bT, dc, r, aV, bU, fT, dd int32
	var aW, bV, de, df, fU, dg, v, aX, aY, af, fV, dh, at, di, ag, aZ int32
	var dj, bW, c, fW, dk, bX, fX, fY, fZ, f0, f1, a0, f2, f3, f4, f5 int32
	var bY, bZ, dl, dm, f6, f7, f8, f9, ga, gb, gc, dn, gd, ge, do, dp int32
	var au, ac, b0, gf, gg, b1, gh, b2, gi, dq, gj, gk, dr, gl, gm, gn int32
	var b3, gp, ds, dt, gq, gr, gs, gt, gu, gv, gw, a1, gx, gy, gz, du int32
	var gA, I, gB, dv, b4, gC, dw, gD, gE, gF, gG, gH, a2, gI, gJ, gK int32
	var gL, b5, J, a3, dx, gM, gN, gO, gP, gQ, gR, gS, ah, gT, gU, dy int32
	var gV, b6, K, gW, gX, gY, av, gZ, dz, g0, dA, g1, g2, a4, g3, g4 int32
	var b7, g5, g6, b8, g7, g8, g9, a5, ha, hb, hc, b9, hd, ca, he, dB int32
	var hf, hg, aw, ax, ay, hh, hi, hj, hk, hl, hm, a6, hn, ho, hp, dC int32
	var hq, hr, dD, cb, G, hs, ht, a7, hu, hv, hw, hx, hy, hz, a8, hA int32
	var hB, hC, hD, a9, ba, bb, cc, hE, hF, hG, hH, hI, hJ, hK, hL, dE int32
	var hM, hN, bc, hO, dF, hP, hQ, hR, hS, hT, hU, hV, hW, bd, hX, hY int32
	var hZ, cd, h0, az, h1, dG, h2, h3, h4, ce, h5, cf, h6, h7, h8, h9 int32
	var ia, be, ib, ic, id, ie, cg, ch, dH, dI, ig, ih, ii, ij, ik, il int32
	var im, dJ, in, io, dK, dL, aA, ad, ci, ip, iq, cj, ir, ck, is, dM int32
	var it, iu, dN, iv, iw, ix, cl, iy, dO, dP, iz, iA, iB, iC, iD, iE int32
	var iF, bf, iG, iH, iI, dQ, iJ, L, iK, dR, aB, iL, dS, iM, iN, iO int32
	var iP, iQ, bg, iR, iS, iT, iU, cm, N, bh, dT, iV, iW, iX, iY, iZ int32
	var i0, i1, ai, i2, i3, dU, i4, cn, O, i5, i6, i7, aC, i8, dV, i9 int32
	var dW, ja, jb, bi, jc, jd, co, je, jf, cp, jg, jh, ji, bj, jj, jk int32
	var jl, cq, jm, cr, jn, dX, jo, jp, aD, aE, aF, jq, jr, js, jt, ju int32
	var jv, bk, jw, jx, jy, jz, jA, bl, dY, cs, ct, jB, jC, dZ, d0, jD int32
	var jE, aG, aj, ak, jF, cu, d1, bm, w, bn, x, jG, d2, bo, e, jH int32
	var d3, d4, bp, d5, aH, d6, d7, d8, cv, d9, ea, eb, ec, ed, bq, br int32
	var P, Q, R, jI, jJ, y, jK, cw, bs, ee, ef, eg, eh, ei, z, A int32
	var o, s, t, u, jL, jM, aI, al, jN, ej, jO, jP, jQ, jR, jS, jT int32
	var ek, jU, jV, bt, cx, jW, jX, jY, jZ, j0, j1, j2, j3, el, cy, em int32
	var j4, j5, en, j6, j7, j8, j9, ka, kb, kc, eo, kd, ke, kf, ep, kg int32
	var cz, kh, cA, ki, kj, kk, kl, km, kn, eq, ko, kp, bu, cB, kq, kr int32
	var ks, kt, ku, kv, kw, kx, er, cC, es, ky, kz, et, kA, kB, kC, kD int32
	var kE, kF, kG, eu, kH, kI, kJ, ev, kK, cD, kL, cE, p, S, T, U int32
	var V, kM, kN, ew, ex, kO, aJ, kP, ey, kQ, kR, kS, kT, kU, kV, ez int32
	var kW, kX, bv, cF, kY, kZ, k0, k1, k2, k3, k4, k5, eA, bw, k6, k7 int32
	var eB, k8, k9, la, lb, lc, ld, le, eC, lf, lg, lh, eD, li, cG, lj int32
	var cH, lk, ll, lm, ln, lo, lp, eE, lq, lr, bx, cI, ls, lt, lu, lv int32
	var lw, lx, ly, lz, eF, by, lA, lB, eG, lC, lD, lE, lF, lG, lH, lI int32
	var eH, lJ, lK, lL, eI, lM, cJ, lN, cK, cL, cM, cN, cO, cP, lO, lP int32
	var lQ, bz, aK, aL, aM, aN, aO, lR, lS, bA, bB, lT, lU, lV, cQ, bC int32
	var aP, B, ae, am, lW, lX, lY, eJ, eK, lZ, eL, l5, cR, l6, cS, l7 int32
	var l8, l9, ma, mb, eM, mc, md, an, eN, me, mf, mg, mh, mi, mj, mk int32
	var eO, ml, bD, eP, mm, cT, mn, cU, mo, eQ, mp, mq, eR, bE, mr, ms int32
	var mt, mu, mv, mw, mx, eS, my, mz, mA, eT, mB, aQ, mC, mD, aR, mE int32
	var bF, mF, mG, mH, mI, mJ, bG, mK, mL, mM, mN, bH, eU, eV, eW, mO int32
	var mP, mQ, mR, mS, mT, mU, cV, mV, mW, cW, bI, bJ, cX, mX, eX, mY int32
	var mZ, bK, m0, m1, eY, eZ, m2, m3, e0, m4, e1, e2, m5, e3, e4, m6 int32
	var m7, m8, m9, na, nb, bL, nc, nd, ne, e5, nf, bM, ng, e6, nh, ni int32
	var nj, nk, nl, e7, nm, nn, aS, e8, no, np, nq, nr, ns, nt, nu, e9 int32
	var nv, fa, bN, cY, nw, fb, fc, nx, ny, bO, nz, fd, nA, nB, cZ, nC int32
	var nD, nE, nF, nG, nH, fe, nI, nJ, nK, ff, nL, c0, nM, nN, nO, nP int32
	var C, nQ, g, h, i, j, k, l, n, nR, nS, nT, nU, nV, nW, H int32
	var nX, nY, nZ int32
	ao = 0
	fg = m.G1
	if fg == 2 {
		goto N
	}
	d = l0
	ap = l1
	q = l2
	aq = l3
	W = l4
	c1 = ao
	X = ao
	c2 = ao
	Y = ao
O:
	fu = m.G1
	if fu == 2 {
		goto P
	}
	f = ao
Q:
	fB = m.G1
	if fB == 0 {
		goto R
	}
	Z = c1
	D = c2
S:
	fD = m.G1
	if fD == 0 {
		goto T
	}
	bS = ap
	da = aq
U:
	fR = m.G1
	if fR == 0 {
		goto V
	}
	r = bS
	aV = da
	bU = Z
W:
	fT = m.G1
	if fT == 0 {
		goto X
	}
	dd = aV
Y:
	aW = dd
	bV = bU
	de = X
	df = Y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = m.G1
	if fU == 0 {
		goto aa
	}
	v = aW
	aX = bV
	aY = de
	af = df
ab:
	fV = m.G1
	if fV == 0 {
		goto ac
	}
	bW = aX
	c = aY
ad:
	fW = m.G1
	dk = 0
	if base.B2i32(fW == dk)|base.B2i32(f == dk) != 0 {
		goto ae
	}
	I = bW
af:
	gB = m.G1
	if gB == 0 {
		goto ag
	}
	b4 = af
ah:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 1) != 0 {
		goto ai
	}
aj:
	hr = m.G1
	if hr == 0 {
		goto ak
	}
	cb = I
	G = b4
al:
	hs = m.G1
	if hs == 0 {
		goto am
	}
	a7 = cb
an:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
	az = a7
ap:
	h1 = m.G1
	if az != 0 {
		goto aq
	}
	dG = 1
ar:
	if dG == 0 {
		dZ = az
		d0 = G
		goto as
	}
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 3) != 0 {
		goto at
	}
	ce = az
au:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 4) != 0 {
		goto av
	}
	L = ce
aw:
	iK = m.G1
	if iK == 0 {
		goto ax
	}
	aB = G
ay:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
aA:
	jA = m.G1
	if jA == 0 {
		goto aB
	}
	cs = L
	ct = aB
aC:
	jB = m.G1
	if jB == 0 {
		goto aD
	}
	dZ = cs
	d0 = ct
as:
	jD = m.G1
	if jD == 0 {
		goto aE
	}
	aG = dZ
	aj = c
	ak = d0
h:
	jF = m.G1
	if jF == 0 {
		goto aF
	}
	d1 = aG
aG:
	bm = v
	w = d1
	bn = aj
	x = ak
k:
	jG = m.G1
	if jG == 0 {
		goto aH
	}
	eb = r
	ec = bm
	ed = bn
aI:
	bq = eb
	br = ec
	P = w
	Q = ed
	R = x
l:
	jI = m.G1
	if jI == 0 {
		goto aJ
	}
	eg = d
	eh = bq
	ei = br
aK:
	z = eg
	A = eh
	o = ei
	s = P
	t = Q
	u = R
b:
	jL = m.G1
	if jL == 0 {
		goto aL
	}
	aI = z
	al = A
aM:
	jN = m.G1
	if aI != 0 {
		goto aN
	}
	ej = 1
aO:
	if ej != 0 {
		goto aP
	}
	cA = s
aQ:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 7) != 0 {
		goto aR
	}
	cD = cA
aS:
	kL = m.G1
	if kL == 0 {
		C = cD
		goto c
	}
	cE = aI
	p = al
	S = o
	T = cD
	U = t
	V = u
s:
	kM = m.G1
	if kM == 0 {
		goto aT
	}
	aJ = cE
aU:
	kP = m.G1
	if aJ != 0 {
		goto aV
	}
	ey = 1
aW:
	if ey != 0 {
		goto aX
	}
	cH = T
aY:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(f == 9) != 0 {
		goto aZ
	}
	cJ = cH
a0:
	lN = m.G1
	if lN == 0 {
		C = cJ
		goto c
	}
	cK = aJ
	cL = p
	cM = S
	cN = cJ
	cO = U
	cP = V
a1:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(f == 10) != 0 {
		goto a2
	}
a3:
	lQ = m.G1
	if lQ == 0 {
		goto a4
	}
	bz = cK
	aK = cL
	aL = cM
	aM = cN
	aN = cO
	aO = cP
m:
	lR = m.G1
	if lR == 0 {
		goto a5
	}
	bA = bz
	bB = aK
a6:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(f == 11) != 0 {
		goto a7
	}
a8:
	lV = m.G1
	if lV == 0 {
		goto a9
	}
	cQ = bA
	bC = bB
	aP = aL
	B = aM
	ae = aN
	am = aO
t:
	lW = m.G1
	if lW == 0 {
		goto ba
	}
	cR = cQ
bb:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(f == 12) != 0 {
		goto bc
	}
	aQ = cR
bd:
	mC = m.G1
	if mC == 0 {
		goto be
	}
	aR = bC
bf:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(f == 13) != 0 {
		goto bg
	}
	bM = aP
bh:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(f == 14) != 0 {
		goto bi
	}
	c0 = aQ
bj:
	nM = m.G1
	if nM == 0 {
		goto bk
	}
bl:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(f == 15) != 0 {
		goto bm
	}
bn:
	nP = m.G1
	if nP == 0 {
		goto bo
	}
	C = B
c:
	nQ = m.G1
	if nQ == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 36
	fk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(E)))
	fm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(E)+32))
	ft = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = fl
	ap = ft
	q = fm
	aq = fn
	W = fo
	c1 = fp
	X = fq
	c2 = fr
	Y = fs
	goto O
a:
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = n
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 4
	nW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = l
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ + 36
	m.StepsLeft = b
	return 0
P:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	f = fA
	goto Q
R:
	fC = m.G0
	c3 = fC - 32
	m.G0 = c3
	Z = base.B2i32(ap != 2)
	D = c3
	goto S
T:
	if Z != 0 {
		cE = d
		p = ap
		S = aq
		T = Z
		U = X
		V = Y
		goto s
	}
	fE = base.B2i32(aq == 0)
	if aq == 0 {
		cE = d
		p = ap
		S = fE
		T = Z
		U = X
		V = Y
		goto s
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(fF+16)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if fG&2 == 0 {
		goto bq
	}
	c6 = bP
br:
	aa = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c6-8)))
	if ar == aa {
		F = aa
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch int32(uint32(fL)>>12)&15 - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		F = aa
	case 5:
		goto bu
	}
d:
	ab = F
n:
	c9 = base.B2i32(ab == 0)
	if ab == 0 {
		cK = d
		cL = ab
		cM = c9
		cN = Z
		cO = X
		cP = Y
		goto a1
	}
	bS = ab
	da = c9
	goto U
bq:
	bQ = bP
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(bQ-8)))
	if aT == 0 {
		goto o
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aT)))
	switch int32(uint32(fH)>>12)&15 - 1 {
	case 0:
		F = aT
		goto d
	default:
	case 5:
		goto bw
	}
o:
	fJ = *(*int32)(unsafe.Add(a, uint32(bQ-4)))
	bR = fJ & -4
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fK&2 == 0 {
		bQ = bR
		goto bv
	}
	c6 = bR
	goto br
bw:
	c4 = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if fI&15 != 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+12)))
	if c5 != 0 {
		F = c5
		goto d
	}
	goto o
bt:
	aU = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if aU == 0 {
		F = aa
		goto d
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aU)))
	switch int32(uint32(fO)>>12)&15 - 1 {
	case 0:
		goto bx
	default:
		F = aa
		goto d
	case 5:
		goto by
	}
bs:
	ab = ar
	goto n
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if fM&15 != 0 {
		F = aa
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c7+12)))
	ab = fN
	goto n
bx:
	F = aU
	goto d
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if fP&15 != 0 {
		F = aa
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	ab = fQ
	goto n
V:
	as = bS
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	fS = base.B2i32(db&2 == 0)
	if db&2 == 0 {
		goto bA
	}
	bT = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if bT != 0 {
		as = bT
		goto bz
	}
	bq = bT
	br = fS
	P = Z
	Q = X
	R = Y
	goto l
bA:
	dc = *(*int32)(unsafe.Add(a, uint32(as+12)))
	r = as
	aV = base.B2i32(dc == 0)
	bU = dc
	goto W
X:
	if aV != 0 {
		bm = aV
		w = bU
		bn = X
		x = Y
		goto k
	}
	dd = r
	goto Y
aa:
	dg = *(*int32)(unsafe.Add(a, uint32(aW)))
	v = bV
	aX = dg
	aY = aW
	af = dg & 131072
	goto ab
ac:
	if af != 0 {
		aG = aX
		aj = aY
		ak = af
		goto h
	}
	dh = aY + 8
	if aX&524288 == 0 {
		ag = dh
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(dh)))
	if at == 0 {
		goto u
	}
	if at&3 != 0 {
		goto u
	}
	ag = at + 4
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	dj = base.B2i32(aZ == 2)
	if aZ == 2 {
		aG = dj
		aj = aZ
		ak = af
		goto h
	}
	bW = dj
	c = aZ
	goto ad
u:
	switch at {
	case 0:
		ag = 17863916
		goto e
	default:
	case 2:
		goto bB
	case 6:
		goto bC
	}
	if at&1 != 0 {
		goto bD
	}
	di = 17865128
bE:
	ag = di
	goto e
bC:
	ag = 17863912
	goto e
bB:
	ag = 17863908
	goto e
bD:
	di = 17863836
	goto bE
ae:
	bX = 0
	fX = m.G1
	if fX == 2 {
		goto bF
	}
	bY = c
	bZ = q
	dl = bX
	dm = bX
bG:
	f6 = m.G1
	if f6 == 2 {
		goto bH
	}
	dn = bX
bI:
	gd = m.G1
	if gd == 0 {
		goto bJ
	}
	au = bY
	ac = dl
	b0 = dm
bK:
	gf = m.G1
	if gf == 0 {
		goto bL
	}
	b1 = b0
bM:
	gh = m.G1
	if gh == 0 {
		goto bN
	}
	b2 = b1
bO:
	gi = m.G1
	dq = 0
	if base.B2i32(gi == dq)|base.B2i32(dn == dq) != 0 {
		goto bP
	}
v:
	gk = m.G1
	if gk == 0 {
		goto bQ
	}
	b3 = au
w:
	gp = m.G1
	if gp != 0 {
		goto bR
	}
	ds = 0
bS:
	dt = ds
bT:
	gq = m.G1
	if gq == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gA = m.G1
	if gA == 1 {
		g = d
		h = r
		i = v
		j = bW
		k = c
		l = af
		n = 0
		goto a
	}
	I = du
	goto af
bF:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 16
	f1 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	f3 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	bY = f2
	bZ = f3
	dl = f5
	dm = f4
	goto bG
bV:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = au
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ac
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 16
	du = 0
	goto x
bH:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	dn = gc
	goto bI
bJ:
	ge = m.G0
	do = ge - 16
	m.G0 = do
	dp = *(*int32)(unsafe.Add(a, uint32(bY+20)))
	au = dp
	ac = do
	b0 = base.B2i32(dp == 0)
	goto bK
bL:
	if b0 != 0 {
		b3 = au
		goto w
	}
	gg = *(*int32)(unsafe.Add(a, _consts[21]))
	b1 = gg
	goto bM
bN:
	if b1 != 0 {
		goto v
	}
	b2 = ac + 8
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5339(m, b2)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto bV
	}
	goto v
bQ:
	m.StepsLeft = b - 1
	dr = Fn4372(m, au, bZ, ac+12)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, _consts[21]))
	if gl == 0 {
		goto bW
	}
bX:
	gm = base.B2i32(dr == 0)
	if dr == 0 {
		b3 = gm
		goto w
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dt = gn
	goto bT
bW:
	m.StepsLeft = b - 1
	Fn5342(m, ac+8)
	a = m.M
	b = m.StepsLeft
	goto bX
bR:
	ds = b3
	goto bS
bU:
	m.G0 = ac + 16
	du = dt
	goto x
ag:
	dv = base.B2i32(I == 0)
	if I == 0 {
		aG = I
		aj = c
		ak = dv
		goto h
	}
	b4 = dv
	goto ah
ai:
	dw = 0
	gD = m.G1
	if gD == 2 {
		goto bY
	}
	b5 = I
	J = c
	a3 = q
	dx = dw
bZ:
	gM = m.G1
	if gM == 2 {
		goto b0
	}
	ah = dw
b1:
	gT = m.G1
	if gT == 0 {
		goto b2
	}
	b6 = b5
	K = dx
b3:
	gW = m.G1
	if gW == 0 {
		goto b4
	}
	av = b6
b5:
	gZ = m.G1
	if av != 0 {
		goto b6
	}
	dz = 1
b7:
	if dz != 0 {
		goto b8
	}
	b8 = av
b9:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(ah == 2) != 0 {
		goto ca
	}
	a5 = b8
cb:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(ah == 3) != 0 {
		goto cc
	}
	b9 = J
cd:
	hd = m.G1
	if hd == 0 {
		goto ce
	}
	ca = a5
cf:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(ah == 4) != 0 {
		goto cg
	}
i:
	hg = m.G1
	if hg == 0 {
		goto ch
	}
y:
	dC = 1
	hq = m.G1
	if hq == dC {
		g = d
		h = r
		i = v
		j = I
		k = c
		l = b4
		n = dC
		goto a
	}
	goto aj
bY:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 16
	gH = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(a2)))
	gJ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	b5 = gI
	J = gL
	a3 = gJ
	dx = gK
	goto bZ
f:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = ay
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aw
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = K
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 16
	goto y
b0:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ah = gS
	goto b1
b2:
	gU = m.G0
	dy = gU - 32
	m.G0 = dy
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1)))
	b6 = base.B2i32(gV&1 == 0)
	K = dy
	goto b3
b4:
	if b6 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	gX = Fn1021(m, 1)
	a = m.M
	b = m.StepsLeft
	if gX == 0 {
		goto i
	}
	gY = *(*int32)(unsafe.Add(a, _consts[45]))
	av = base.B2i32(J != gY)
	goto b5
b6:
	dz = gZ
	goto b7
b8:
	g0 = m.G1
	dA = 0
	if base.B2i32(g0 == dA)|base.B2i32(ah == dA) != 0 {
		goto ci
	}
	a4 = av
cj:
	g3 = m.G1
	if g3 == 0 {
		goto ck
	}
cl:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ah == 1) != 0 {
		goto cm
	}
cn:
	g6 = m.G1
	if g6 == 0 {
		goto i
	}
	b8 = a4
	goto b9
ci:
	m.StepsLeft = b - 1
	g1 = Fn4120(m, a3)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		aw = av
		ax = J
		ay = 0
		goto f
	}
	a4 = g1
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	goto cl
cm:
	b7 = 1
	m.StepsLeft = b - 1
	Fn1027(m, b7, 16857505, K)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == b7 {
		aw = a4
		ax = J
		ay = b7
		goto f
	}
	goto cn
ca:
	m.StepsLeft = b - 1
	g8 = Fn4776(m, J)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		aw = b8
		ax = J
		ay = 2
		goto f
	}
	a5 = g8
	goto cb
cc:
	m.StepsLeft = b - 1
	hb = Fn4120(m, a3)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		aw = a5
		ax = J
		ay = 3
		goto f
	}
	b9 = hb
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = b9
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a5
	ca = K + 16
	goto cf
cg:
	dB = 1
	m.StepsLeft = b - 1
	Fn1027(m, dB, 16857535, ca)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == dB {
		aw = ca
		ax = b9
		ay = 4
		goto f
	}
	goto i
ch:
	m.G0 = K + 32
	goto y
ak:
	dD = *(*int32)(unsafe.Add(a, uint32(I+8)))
	cb = dD
	G = base.B2i32(dD != 10)
	goto al
am:
	if G != 0 {
		cs = cb
		ct = G
		goto aC
	}
	ht = base.B2i32(c == 0)
	if c == 0 {
		bm = v
		w = ht
		bn = c
		x = G
		goto k
	}
	if W == 0 {
		a7 = D + 28
		goto an
	}
	C = 1
	goto c
ao:
	hv = m.G1
	if hv == 2 {
		goto co
	}
	a9 = q
	ba = a7
	bb = 0
	cc = c
cp:
	hE = m.G1
	hF = m.G1
	if hF == 2 {
		goto cq
	}
	dE = 0
cr:
	if base.B2i32(hE == 0)|base.B2i32(dE == 0) != 0 {
		goto cs
	}
	bc = a9
ct:
	hO = m.G1
	if hO == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	h0 = m.G1
	if h0 == 1 {
		g = d
		h = r
		i = v
		j = a7
		k = c
		l = G
		n = 2
		goto a
	}
	az = cd
	goto ap
co:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 16
	hz = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(a8)))
	hB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = hB
	ba = hC
	bb = hD
	cc = hA
	goto cp
cv:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = 0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cc
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bb
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 16
	cd = 0
	goto p
cq:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	dE = hL
	goto cr
cs:
	m.StepsLeft = b - 1
	hM = Fn4830(m, cc, a9)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto cv
	}
	bc = hM
	goto ct
cu:
	dF = 0
	if bc == dF {
		cd = dF
		goto p
	}
	if ba != 0 {
		goto cw
	}
cx:
	if bb != 0 {
		goto cy
	}
cz:
	cd = 1
	goto p
cw:
	hP = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = hP
	goto cx
cy:
	hQ = *(*int32)(unsafe.Add(a, uint32(bc+24)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = hQ
	goto cz
aq:
	dG = h1
	goto ar
at:
	m.StepsLeft = b - 1
	h3 = Fn4831(m, c, q)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		g = d
		h = r
		i = v
		j = az
		k = c
		l = G
		n = 3
		goto a
	}
	ce = h3
	goto au
av:
	cf = 0
	h6 = m.G1
	if h6 == 2 {
		goto cA
	}
	cg = c
	ch = q
	dH = cf
	dI = cf
cB:
	ig = m.G1
	if ig == 2 {
		goto cC
	}
	dJ = cf
cD:
	in = m.G1
	if in == 0 {
		goto cE
	}
	aA = cg
	ad = dH
	ci = dI
cF:
	ip = m.G1
	if ip == 0 {
		goto cG
	}
	cj = ci
cH:
	ir = m.G1
	if ir == 0 {
		goto cI
	}
	ck = cj
cJ:
	is = m.G1
	dM = 0
	if base.B2i32(is == dM)|base.B2i32(dJ == dM) != 0 {
		goto cK
	}
z:
	iu = m.G1
	if iu == 0 {
		goto cL
	}
	cl = aA
A:
	iy = m.G1
	if iy != 0 {
		goto cM
	}
	dO = 0
cN:
	dP = dO
cO:
	iz = m.G1
	if iz == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	iJ = m.G1
	if iJ == 1 {
		g = d
		h = r
		i = v
		j = ce
		k = c
		l = G
		n = 4
		goto a
	}
	L = dQ
	goto aw
cA:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 16
	ia = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(be)))
	ic = *(*int32)(unsafe.Add(a, uint32(be)+4))
	id = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cg = ib
	ch = ic
	dH = ie
	dI = id
	goto cB
cQ:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aA
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ad
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 16
	dQ = 0
	goto B
cC:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	dJ = im
	goto cD
cE:
	io = m.G0
	dK = io - 16
	m.G0 = dK
	dL = *(*int32)(unsafe.Add(a, uint32(cg+20)))
	aA = dL
	ad = dK
	ci = base.B2i32(dL == 0)
	goto cF
cG:
	if ci != 0 {
		cl = aA
		goto A
	}
	iq = *(*int32)(unsafe.Add(a, _consts[21]))
	cj = iq
	goto cH
cI:
	if cj != 0 {
		goto z
	}
	ck = ad + 8
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5339(m, ck)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto cQ
	}
	goto z
cL:
	m.StepsLeft = b - 1
	dN = Fn4372(m, aA, ch, ad+12)
	a = m.M
	b = m.StepsLeft
	iv = *(*int32)(unsafe.Add(a, _consts[21]))
	if iv == 0 {
		goto cR
	}
cS:
	iw = base.B2i32(dN == 0)
	if dN == 0 {
		cl = iw
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dP = ix
	goto cO
cR:
	m.StepsLeft = b - 1
	Fn5342(m, ad+8)
	a = m.M
	b = m.StepsLeft
	goto cS
cM:
	dO = cl
	goto cN
cP:
	m.G0 = ad + 16
	dQ = dP
	goto B
ax:
	dR = base.B2i32(L == 0)
	if L == 0 {
		aG = L
		aj = c
		ak = dR
		goto h
	}
	aB = dR
	goto ay
az:
	dS = 0
	iM = m.G1
	if iM == 2 {
		goto cT
	}
	cm = L
	N = c
	bh = q
	dT = dS
cU:
	iV = m.G1
	if iV == 2 {
		goto cV
	}
	ai = dS
cW:
	i2 = m.G1
	if i2 == 0 {
		goto cX
	}
	cn = cm
	O = dT
cY:
	i5 = m.G1
	if i5 == 0 {
		goto cZ
	}
	aC = cn
c0:
	i8 = m.G1
	if aC != 0 {
		goto c1
	}
	dV = 1
c2:
	if dV != 0 {
		goto c3
	}
	cp = aC
c4:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(ai == 2) != 0 {
		goto c5
	}
	bj = cp
c6:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(ai == 3) != 0 {
		goto c7
	}
	cq = N
c8:
	jm = m.G1
	if jm == 0 {
		goto c9
	}
	cr = bj
da:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(ai == 4) != 0 {
		goto db
	}
j:
	jp = m.G1
	if jp == 0 {
		goto dc
	}
C:
	jz = m.G1
	if jz == 1 {
		g = d
		h = r
		i = v
		j = L
		k = c
		l = aB
		n = 5
		goto a
	}
	goto aA
cT:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 16
	iQ = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(bg)))
	iS = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cm = iR
	N = iU
	bh = iS
	dT = iT
	goto cU
g:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = aF
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aD
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = O
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 16
	goto C
cV:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	ai = i1
	goto cW
cX:
	i3 = m.G0
	dU = i3 - 32
	m.G0 = dU
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+1)))
	cn = base.B2i32(i4&1 == 0)
	O = dU
	goto cY
cZ:
	if cn != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	i6 = Fn1021(m, 1)
	a = m.M
	b = m.StepsLeft
	if i6 == 0 {
		goto j
	}
	i7 = *(*int32)(unsafe.Add(a, _consts[45]))
	aC = base.B2i32(N != i7)
	goto c0
c1:
	dV = i8
	goto c2
c3:
	i9 = m.G1
	dW = 0
	if base.B2i32(i9 == dW)|base.B2i32(ai == dW) != 0 {
		goto dd
	}
	bi = aC
de:
	jc = m.G1
	if jc == 0 {
		goto df
	}
dg:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(ai == 1) != 0 {
		goto dh
	}
di:
	jf = m.G1
	if jf == 0 {
		goto j
	}
	cp = bi
	goto c4
dd:
	m.StepsLeft = b - 1
	ja = Fn4120(m, bh)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		aD = aC
		aE = N
		aF = 0
		goto g
	}
	bi = ja
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	goto dg
dh:
	co = 1
	m.StepsLeft = b - 1
	Fn1027(m, co, 16857505, O)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == co {
		aD = bi
		aE = N
		aF = co
		goto g
	}
	goto di
c5:
	m.StepsLeft = b - 1
	jh = Fn4776(m, N)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		aD = cp
		aE = N
		aF = 2
		goto g
	}
	bj = jh
	goto c6
c7:
	m.StepsLeft = b - 1
	jk = Fn4120(m, bh)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		aD = bj
		aE = N
		aF = 3
		goto g
	}
	cq = jk
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = cq
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bj
	cr = O + 16
	goto da
db:
	dX = 1
	m.StepsLeft = b - 1
	Fn1027(m, dX, 16857535, cr)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == dX {
		aD = cr
		aE = cq
		aF = 4
		goto g
	}
	goto j
dc:
	m.G0 = O + 32
	goto C
aB:
	bl = *(*int32)(unsafe.Add(a, uint32(L+8)))
	dY = base.B2i32(bl == 10)
	if bl == 10 {
		bm = dY
		w = bl
		bn = c
		x = aB
		goto k
	}
	cQ = d
	bC = r
	aP = dY
	B = bl
	ae = c
	am = aB
	goto t
aD:
	jC = base.B2i32(W == 0)
	if W == 0 {
		cQ = jC
		bC = r
		aP = v
		B = cs
		ae = c
		am = ct
		goto t
	}
	C = 1
	goto c
aE:
	jE = *(*int32)(unsafe.Add(a, uint32(D)+28))
	C = jE
	goto c
aF:
	cu = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cu != 0 {
		aW = v
		bV = cu
		de = aj
		df = ak
		goto Z
	}
	d1 = cu
	goto aG
aH:
	d2 = 8
	bo = r + d2
	e = *(*int32)(unsafe.Add(a, uint32(bo)))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if jH&d2 != 0 {
		goto dj
	}
	d6 = base.B2i32(e == 2)
	if e == 2 {
		bq = d6
		br = bo
		P = w
		Q = e
		R = x
		goto l
	}
	z = d
	A = d6
	o = bo
	s = w
	t = e
	u = x
	goto b
dk:
	cv = e + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	ea = base.B2i32(d9 != 2)
	if d9 != 2 {
		z = d
		A = ea
		o = cv
		s = w
		t = e
		u = x
		goto b
	}
	eb = ea
	ec = cv
	ed = e
	goto aI
dl:
	d7 = e & 1
	if d7 != 0 {
		goto dm
	}
	d8 = 17865128
dn:
	z = d7
	A = aH
	o = d8
	s = w
	t = e
	u = x
	goto b
do:
	z = d
	A = aH
	o = 17863912
	s = w
	t = e
	u = x
	goto b
dp:
	z = d
	A = aH
	o = 17863908
	s = w
	t = e
	u = x
	goto b
dj:
	d3 = 0
	if base.B2i32(e&3 == d3)&base.B2i32(e != d3) != 0 {
		goto dk
	}
	switch e {
	case 0:
		bp = 17863916
		goto q
	default:
	case 2:
		goto dq
	case 6:
		goto dr
	}
	if e&1 != 0 {
		goto ds
	}
	d4 = 17865128
dt:
	bp = d4
q:
	d5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	aH = base.B2i32(d5 == 2)
	if d5 == 2 {
		bq = aH
		br = bo
		P = w
		Q = e
		R = x
		goto l
	}
	switch e {
	case 0:
		z = d
		A = aH
		o = 17863916
		s = w
		t = e
		u = x
		goto b
	default:
		goto dl
	case 2:
		goto dp
	case 6:
		goto do
	}
dr:
	bp = 17863912
	goto q
dq:
	bp = 17863908
	goto q
ds:
	d4 = 17863836
	goto dt
dm:
	d8 = 17863836
	goto dn
aJ:
	jJ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	y = *(*int32)(unsafe.Add(a, uint32(jJ+12)))
	jK = base.B2i32(y == 0)
	if y == 0 {
		bs = jK
		goto D
	}
	cw = y & 3
	if cw != 0 {
		bs = cw
		goto D
	}
	z = cw
	A = y
	o = y + 4
	s = P
	t = Q
	u = R
	goto b
D:
	switch y {
	case 0:
		z = bs
		A = y
		o = 17863916
		s = P
		t = Q
		u = R
		goto b
	default:
	case 2:
		goto du
	case 6:
		goto dv
	}
	ee = y & 1
	if ee != 0 {
		goto dw
	}
	ef = 17865128
dx:
	eg = ee
	eh = y
	ei = ef
	goto aK
dv:
	z = bs
	A = y
	o = 17863912
	s = P
	t = Q
	u = R
	goto b
du:
	z = bs
	A = y
	o = 17863908
	s = P
	t = Q
	u = R
	goto b
dw:
	ef = 17863836
	goto dx
aL:
	jM = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = base.B2i32(W == 0)
	al = jM
	goto aM
aN:
	ej = jN
	goto aO
aP:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(f == 6) != 0 {
		goto dy
	}
	cz = s
dz:
	kh = m.G1
	if kh == 0 {
		C = cz
		goto c
	}
	cA = cz
	goto aQ
dy:
	jP = m.G1
	if jP == 2 {
		goto dA
	}
	bt = al
	cx = q
dB:
	jW = m.G1
	jX = m.G1
	if jX == 2 {
		goto dC
	}
	el = 0
dD:
	if base.B2i32(jW == 0)|base.B2i32(el == 0) != 0 {
		goto dE
	}
	en = bt
dF:
	j6 = m.G1
	if j6 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kg = m.G1
	if kg == 1 {
		g = aI
		h = al
		i = o
		j = s
		k = t
		l = u
		n = 6
		goto a
	}
	cz = ep
	goto dz
dA:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 8
	jT = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(ek)))
	jV = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	bt = jU
	cx = jV
	goto dB
dH:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = cy
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bt
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = cx
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 8
	ep = 0
	goto E
dC:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	el = j3
	goto dD
dE:
	cy = 0
	em = 1
	m.StepsLeft = b - 1
	j4 = Fn4851(m, bt, cx, cy, em, cy)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == em {
		goto dH
	}
	en = j4
	goto dF
dG:
	ep = en
	goto E
aR:
	kj = m.G1
	if kj == 2 {
		goto dI
	}
	bu = al
	cB = q
dJ:
	kq = m.G1
	kr = m.G1
	if kr == 2 {
		goto dK
	}
	er = 0
dL:
	if base.B2i32(kq == 0)|base.B2i32(er == 0) != 0 {
		goto dM
	}
	et = bu
dN:
	kA = m.G1
	if kA == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	kK = m.G1
	if kK == 1 {
		g = aI
		h = al
		i = o
		j = cA
		k = t
		l = u
		n = 7
		goto a
	}
	cD = ev
	goto aS
dI:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 8
	kn = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(eq)))
	kp = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	bu = ko
	cB = kp
	goto dJ
dP:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = cC
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bu
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = cB
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 8
	ev = 0
	goto F
dK:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	er = kx
	goto dL
dM:
	cC = 0
	es = 1
	m.StepsLeft = b - 1
	ky = Fn4841(m, bu, cB, cC, es, cC)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == es {
		goto dP
	}
	et = ky
	goto dN
dO:
	ev = et
	goto F
aT:
	kN = base.B2i32(p == 0)
	if p == 0 {
		bz = kN
		aK = p
		aL = S
		aM = T
		aN = U
		aO = V
		goto m
	}
	ew = p & 3
	if ew != 0 {
		bz = ew
		aK = p
		aL = S
		aM = T
		aN = U
		aO = V
		goto m
	}
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	kO = base.B2i32(ex&30 != 2)
	if ex&30 != 2 {
		bz = kO
		aK = p
		aL = S
		aM = T
		aN = U
		aO = V
		goto m
	}
	aJ = base.B2i32(W == 0)
	goto aU
aV:
	ey = kP
	goto aW
aX:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(f == 8) != 0 {
		goto dQ
	}
	cG = T
dR:
	lj = m.G1
	if lj == 0 {
		C = cG
		goto c
	}
	cH = cG
	goto aY
dQ:
	kR = m.G1
	if kR == 2 {
		goto dS
	}
	bv = p
	cF = q
dT:
	kY = m.G1
	kZ = m.G1
	if kZ == 2 {
		goto dU
	}
	eA = 0
dV:
	if base.B2i32(kY == 0)|base.B2i32(eA == 0) != 0 {
		goto dW
	}
	eB = bv
dX:
	k8 = m.G1
	if k8 == 0 {
		eD = eB
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	li = m.G1
	if li == 1 {
		g = aJ
		h = p
		i = S
		j = T
		k = U
		l = V
		n = 8
		goto a
	}
	cG = eD
	goto dR
dS:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 8
	kV = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(ez)))
	kX = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bv = kW
	cF = kX
	goto dT
dY:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = 0
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bv
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = cF
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 8
	eD = 0
	goto G
dU:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	eA = k5
	goto dV
dW:
	bw = 1
	m.StepsLeft = b - 1
	k6 = Fn4851(m, bv, cF, bw, bw, bw)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == bw {
		goto dY
	}
	eB = k6
	goto dX
aZ:
	ll = m.G1
	if ll == 2 {
		goto dZ
	}
	bx = p
	cI = q
d0:
	ls = m.G1
	lt = m.G1
	if lt == 2 {
		goto d1
	}
	eF = 0
d2:
	if base.B2i32(ls == 0)|base.B2i32(eF == 0) != 0 {
		goto d3
	}
	eG = bx
d4:
	lC = m.G1
	if lC == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lM = m.G1
	if lM == 1 {
		g = aJ
		h = p
		i = S
		j = cH
		k = U
		l = V
		n = 9
		goto a
	}
	cJ = eI
	goto a0
dZ:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 8
	lp = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(eE)))
	lr = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	bx = lq
	cI = lr
	goto d0
d6:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = 0
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bx
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = cI
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 8
	eI = 0
	goto H
d1:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	eF = lz
	goto d2
d3:
	by = 1
	m.StepsLeft = b - 1
	lA = Fn4841(m, bx, cI, by, by, by)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == by {
		goto d6
	}
	eG = lA
	goto d4
d5:
	eI = eG
	goto H
a2:
	m.StepsLeft = b - 1
	Fn1035(m, 16846107, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		g = cK
		h = cL
		i = cM
		j = cN
		k = cO
		l = cP
		n = 10
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aK
	lS = *(*int32)(unsafe.Add(a, _consts[12]))
	bA = lS
	bB = D + 16
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1016(m, bA, 16843681, bB)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		g = bA
		h = bB
		i = aL
		j = aM
		k = aN
		l = aO
		n = 11
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	lX = *(*int32)(unsafe.Add(a, _consts[21]))
	if lX != 0 {
		C = B
		goto c
	}
	lY = *(*int32)(unsafe.Add(a, _consts[6]))
	eJ = *(*int32)(unsafe.Add(a, uint32(lY+28)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+12)))
	lZ = *(*int32)(unsafe.Add(a, uint32(eJ+16)))
	eL = *(*int32)(unsafe.Add(a, uint32(lZ+20)))
	l5 = base.B2i32(eK == eL)
	if eK == eL {
		C = B
		goto c
	}
	cR = l5
	goto bb
bc:
	cS = 0
	l7 = m.G1
	if l7 == 2 {
		goto d7
	}
	an = B
	eN = cS
d8:
	me = m.G1
	if me == 2 {
		goto d9
	}
	eO = cS
ea:
	ml = m.G1
	if ml == 0 {
		goto eb
	}
	bD = eN
	eP = cS
ec:
	mm = m.G1
	if mm == 0 {
		goto ed
	}
	cU = bD
ee:
	mo = m.G1
	eQ = 0
	if base.B2i32(mo == eQ)|base.B2i32(eO == eQ) != 0 {
		goto ef
	}
	eR = cU
eg:
	bE = eR
r:
	mr = m.G1
	if mr == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	mB = m.G1
	if mB == 1 {
		g = cR
		h = bC
		i = aP
		j = B
		k = ae
		l = am
		n = 12
		goto a
	}
	aQ = eT
	goto bd
d7:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 8
	mb = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(eM)))
	md = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	an = mc
	eN = md
	goto d8
ei:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = an
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = cU
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 8
	eT = 0
	goto I
d9:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	eO = mk
	goto ea
eb:
	bD = 1
	eP = base.B2i32(an == 0)
	goto ec
ed:
	if eP != 0 {
		bE = bD
		goto r
	}
	if an&3 != 0 {
		bE = bD
		goto r
	}
	cT = 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if mn&cT != 0 {
		bE = cT
		goto r
	}
	cU = cT
	goto ee
ef:
	m.StepsLeft = b - 1
	mp = Fn3156(m, an)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		goto ei
	}
	eR = mp
	goto eg
eh:
	eT = bE
	goto I
be:
	if aQ != 0 {
		C = B
		goto c
	}
	mD = *(*int32)(unsafe.Add(a, _consts[58]))
	aR = mD
	goto bf
bg:
	bF = 0
	mF = m.G1
	if mF == 2 {
		goto ej
	}
	bH = ae
	eU = bF
	eV = bF
	eW = bF
ek:
	mO = m.G1
	if mO == 2 {
		goto el
	}
	cV = bF
em:
	mV = m.G1
	if mV == 0 {
		goto en
	}
	bI = eU
	bJ = eV
	cX = eW
eo:
	mX = m.G1
	eX = 0
	if base.B2i32(mX == eX)|base.B2i32(cV == eX) != 0 {
		goto ep
	}
	bK = bH
eq:
	m0 = m.G1
	m1 = m.G1
	if m1 != 0 {
		goto er
	}
	eY = base.B2i32(bK == 2)
es:
	if eY != 0 {
		goto et
	}
	eZ = 1
eu:
	if eZ != 0 {
		goto ev
	}
	e2 = bI
ew:
	m5 = m.G1
	if m5 == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nf = m.G1
	if nf == 1 {
		g = aQ
		h = aR
		i = aP
		j = B
		k = ae
		l = am
		n = 13
		goto a
	}
	bM = e5
	goto bh
ej:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 16
	mJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mK = *(*int32)(unsafe.Add(a, uint32(bG)))
	mL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = mK
	eU = mN
	eV = mL
	eW = mM
	goto ek
K:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = e4
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 4
	nb = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = e3
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bI
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 16
	e5 = 0
	goto J
el:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	cV = mU
	goto em
en:
	mW = m.G0
	cW = mW - 16
	m.G0 = cW
	bI = 2
	bJ = cW + 15
	cX = cW
	goto eo
ep:
	m.StepsLeft = b - 1
	mY = Fn4764(m, bH, bJ, 2766)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		e3 = bH
		e4 = 0
		goto K
	}
	bK = mY
	goto eq
er:
	eY = bJ
	goto es
et:
	eZ = m0
	goto eu
ev:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(cV == 1) != 0 {
		goto ey
	}
	e1 = bI
ez:
	e2 = e1
	goto ew
ey:
	m.StepsLeft = b - 1
	m3 = Fn4014(m, bK)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	m4 = m.G1
	if m4 == e0 {
		e3 = bK
		e4 = e0
		goto K
	}
	e1 = m3
	goto ez
ex:
	m.G0 = cX + 16
	e5 = e2
	goto J
bi:
	e6 = 0
	nh = m.G1
	if nh == 2 {
		goto eA
	}
	aS = q
	e8 = e6
eB:
	no = m.G1
	if no == 2 {
		goto eC
	}
	e9 = e6
eD:
	nv = m.G1
	if nv == 0 {
		goto eE
	}
	bN = aS
	cY = e8
eF:
	nw = m.G1
	fb = 0
	if base.B2i32(nw == fb)|base.B2i32(e9 == fb) != 0 {
		goto eG
	}
	bO = bN
eH:
	nz = m.G1
	if nz == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nL = m.G1
	if nL == 1 {
		g = aQ
		h = aR
		i = bM
		j = B
		k = ae
		l = am
		n = 14
		goto a
	}
	c0 = ff
	goto bj
eA:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 8
	nl = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(e7)))
	nn = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	aS = nm
	e8 = nn
	goto eB
eJ:
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = fc
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 4
	nH = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bN
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = cY
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 8
	ff = 0
	goto L
eC:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 4
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	e9 = nu
	goto eD
eE:
	if 170 < uint32(aS) {
		goto eK
	}
	fa = aS
eL:
	bN = fa
	cY = 0
	goto eF
eK:
	fa = int32(uint32(aS) >> 4)
	goto eL
eG:
	fc = 0
	m.StepsLeft = b - 1
	nx = Fn4333(m, bN, fc)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		goto eJ
	}
	bO = nx
	goto eH
eI:
	if bO == 0 {
		cZ = cY
		goto M
	}
	fd = bO + 12
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+1)))
	if nA&32 == 0 {
		cZ = fd
		goto M
	}
	nB = *(*int32)(unsafe.Add(a, uint32(fd)))
	cZ = nB
M:
	ff = cZ
	goto L
bk:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1016(m, aR, 16893701, D)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		g = c0
		h = aR
		i = bM
		j = B
		k = ae
		l = am
		n = 15
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.G0 = D + 32
	m.StepsLeft = b
	return C
}
func Fn5117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, fP, fQ, fR, fS, fT, i, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, d, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, f9, ga, gb, gc, gd, ge, gf, e, gg, dQ, dR int32
	var dS, dT, c, k, g, S, T, I, J, l, dU, n, dV, ak, ay, U int32
	var gh, dW, al, am, gi, dX, gj, dY, dZ, ca, d0, d1, gk, d2, gl, cb int32
	var cc, d3, K, L, bk, h, gm, bl, bm, gn, d4, cd, gp, gq, gr, gs int32
	var gt, aa, gu, gv, gw, gx, gy, gz, gA, az, aA, an, V, ce, d5, cf int32
	var gB, gC, gD, gE, gF, gG, gH, aB, gI, gJ, gK, bn, gL, d6, gM, gN int32
	var ab, gO, gP, aC, gQ, gR, d7, gS, bo, gT, gU, d8, d9, gV, gW, gX int32
	var cg, gY, ch, gZ, g0, g1, g2, g3, ea, eb, g4, bp, bq, br, bs, bt int32
	var g5, g6, g7, g8, g9, ha, ac, hb, hc, hd, ec, he, ed, hf, hg, ee int32
	var E, aD, bu, hh, hi, aE, hj, ci, ef, cj, eg, eh, ck, ei, hk, bv int32
	var bw, bx, by, aF, F, hl, hm, ej, hn, N, ho, cl, hp, cm, cn, hq int32
	var ek, hr, el, hs, ao, f, O, aG, ap, W, co, ht, em, aH, bz, en int32
	var hu, cp, bA, eo, aq, ep, eq, cq, bB, er, es, cr, et, eu, ev, ar int32
	var cs, ct, cu, ew, ex, ey, ez, cv, bC, bD, bE, bF, bG, bH, hv, hw int32
	var hx, cw, hy, aI, bI, bJ, cx, ad, eA, eB, hz, eC, aJ, cy, as, eD int32
	var hA, cz, cA, cB, eE, at, eF, eG, cC, cD, eH, eI, eJ, eK, eL, cE int32
	var eM, eN, eO, au, cF, cG, cH, aK, eP, eQ, eR, eS, hB, eT, cI, bK int32
	var bL, bM, bN, bO, bP, bQ, hC, hD, hE, cJ, hF, ae, P, af, G, H int32
	var Q, R, cK, cL, eU, aL, Y, Z, hG, bR, hH, eV, eW, ag, bS, ah int32
	var hI, eX, bT, eY, cM, cN, cO, cP, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var bU, hR, hS, hT, hU, hV, hW, hX, hY, eZ, hZ, h0, e0, h1, h2, h3 int32
	var h4, h5, h6, e1, h7, h8, h9, ia, ib, e2, ic, cQ, id, ie, e3, ai int32
	var bV, e4, ig, e5, ih, e6, av, aM, ii, aN, ij, ik, il, cR, im, cS int32
	var cT, in, io, ip, cU, iq, bW, aO, bX, bY, bZ, b0, ir, is, it, cV int32
	var iu, cW, cX, cY, cZ, c0, c1, c2, c3, e7, e8, c4, c5, c6, iv, iw int32
	var e9, fa, ix, fb, fc, c7, c8, b1, b2, b3, b4, c9, da, db, dc, dd int32
	var de, df, iy, iz, b5, iA, iB, iC, fd, aP, aw, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, ax, aZ, a0, a1, a2, iD, a3, fe, ff, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, iE, dt, iF, fg, du, dv int32
	var iG, fh, iH, iI, iJ, iK, iL, iM, iN, aj, iO, iP, iQ, iR, iS, iT int32
	var iU, b6, iV, iW, fi, iX, fj, iY, fk, fl, iZ, i0, i1, fm, i2, i3 int32
	var i4, i5, i6, i7, i8, i9, ja, jb, dw, jc, jd, je, jf, jg, fn, jh int32
	var ji, jj, jk, jl, jm, jn, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, jo, fo, jp, jq, jr, js, jt, ju, jv, fp int32
	var jw, jx, jy, jz, jA, jB, jC, fq, jD, jE, dx, jF, fr, fs, jG, jH int32
	var jI, jJ, jK, jL, jM, ft, jN, jO, jP, jQ, jR, jS, jT, fu, fv, fw int32
	var dy, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, jU, fJ, jV int32
	var jW, jX, jY, jZ, fK, j0, j1, dz, fL, j2, j3, j4, j5, j6, j7, j8 int32
	var fM, j9, ka, b7, kb, dA, dB, kc, fN, kd, ke, kf, kg, kh, ki, kj int32
	var kk, fO, kl, km, kn, ko, kp, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, kq, kr, ks, kt, ku, kv, j, kw, kx int32
	var ky int32
	var b8, b9 int64
	X = 0
	fP = m.G1
	if fP == 2 {
		goto l
	}
	d = l0
	dC = l1
	dD = l2
	dE = l3
	dF = l4
	dG = l5
	dH = l6
	dI = l7
	dJ = X
	dK = X
	dL = X
	dM = X
	dN = X
	dO = X
	dP = X
m:
	f9 = m.G1
	if f9 == 2 {
		goto n
	}
	e = X
o:
	gg = m.G1
	if gg == 0 {
		goto p
	}
	dS = dK
	dT = dL
	c = dM
q:
	k = dC
	g = dD
	S = dE
	T = dF
	I = dG
	J = dH
	l = dI
	dU = dJ
	n = dS
	dV = dT
	ak = dN
	ay = dO
	U = dP
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if gh == 0 {
		goto s
	}
	al = dU
	am = dV
t:
	gi = m.G1
	if am != 0 {
		goto u
	}
	dX = 1
v:
	if dX != 0 {
		goto w
	}
	cW = k
	cX = g
	cY = S
	cZ = T
	c0 = I
	c1 = J
	c2 = l
	c3 = al
	e7 = n
	e8 = am
	c4 = ak
	c5 = ay
	c6 = U
x:
	iv = m.G1
	if iv == 0 {
		goto y
	}
	c7 = cW
	c8 = cX
	b1 = cY
	b2 = cZ
	b3 = c0
	b4 = c1
	c9 = c2
	da = c3
	db = e7
	dc = e8
	dd = c4
	de = c5
	df = c6
z:
	iy = m.G1
	if iy == 0 {
		goto A
	}
	b5 = c7
B:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(e == 8) != 0 {
		goto C
	}
	fd = b5
D:
	aP = d
	aw = fd
	aQ = c8
	aR = b1
	aS = b2
	aT = b3
	aU = b4
	aV = c9
	aW = da
	aX = db
	aY = dc
	ax = c
	aZ = dd
	a0 = e
	a1 = de
	a2 = df
b:
	iD = m.G1
	if iD == 0 {
		goto E
	}
	a3 = aP
	fe = aw
	ff = aQ
	dg = aR
	dh = aS
	di = aT
	dj = aU
	dk = aV
	dl = aW
	dm = aX
	dn = aY
	do = ax
	dp = aZ
	dq = a0
	dr = a1
	ds = a2
F:
	iE = m.G1
	if iE == 0 {
		goto G
	}
	du = fe
	dv = ff
H:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(dq == 9) != 0 {
		goto I
	}
J:
	jn = m.G1
	if jn == 0 {
		goto K
	}
	a4 = a3
	a5 = du
	a6 = dv
	a7 = dg
	a8 = dh
	a9 = di
	ba = dj
	bb = dk
	bc = dl
	bd = dm
	be = dn
	bf = do
	bg = dp
	bh = dq
	bi = dr
	bj = ds
d:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(bh == 10) != 0 {
		goto L
	}
M:
	jT = m.G1
	if jT == 0 {
		goto N
	}
	fu = a4
	fv = a5
	fw = a6
	dy = a7
	fx = a8
	fy = a9
	fz = ba
	fA = bb
	fB = bc
	fC = bd
	fD = be
	fE = bf
	fF = bg
	fG = bh
	fH = bi
	fI = bj
O:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(fG == 11) != 0 {
		goto P
	}
Q:
	kp = m.G1
	if kp == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 60
	fT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = fU
	dC = f8
	dD = fV
	dE = fW
	dF = fX
	dG = fY
	dH = fZ
	dI = f0
	dJ = f1
	dK = f2
	dL = f3
	dM = f4
	dN = f5
	dO = f6
	dP = f7
	goto m
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = D
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = C
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 60
	m.StepsLeft = b
	return 0
n:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	e = gf
	goto o
p:
	dQ = m.G0
	dR = dQ + -64
	m.G0 = dR
	dS = 1
	dT = dQ
	c = dR
	goto q
s:
	dW = *(*int32)(unsafe.Add(a, uint32(k+12)))
	al = dW
	am = base.B2i32(dW == 3)
	goto t
u:
	dX = gi
	goto v
w:
	gj = m.G1
	if gj == 0 {
		goto S
	}
	K = al
	L = am
	bk = ak
	h = ay
T:
	gm = m.G1
	if gm == 0 {
		goto U
	}
	bl = S
	bm = bk
V:
	gn = m.G1
	d4 = 0
	if base.B2i32(gn == d4)|base.B2i32(e == d4) != 0 {
		goto W
	}
	ed = T
X:
	hf = m.G1
	if hf == 0 {
		goto Y
	}
	ee = bl
Z:
	E = ee
	aD = ed
	bu = bm
aa:
	hh = m.G1
	if hh == 0 {
		goto ab
	}
	bv = E
	bw = aD
	bx = I
	by = J
	aF = bu
	F = U
ac:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(e == 1) != 0 {
		goto ad
	}
	N = bx
ae:
	ho = m.G1
	if ho == 0 {
		goto af
	}
	ao = k
	f = bv
	O = bw
	aG = by
	ap = K
	W = n
	co = L
ag:
	ht = m.G1
	if ht == 0 {
		goto ah
	}
	cv = ao
	bC = aG
	bD = l
	bE = ap
	bF = W
	bG = co
	bH = aF
ai:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(e == 2) != 0 {
		goto aj
	}
	cw = cv
ak:
	hy = m.G1
	if hy == 0 {
		aP = d
		aw = cw
		aQ = g
		aR = f
		aS = O
		aT = N
		aU = bC
		aV = bD
		aW = bE
		aX = bF
		aY = bG
		ax = c
		aZ = bH
		a0 = e
		a1 = h
		a2 = F
		goto b
	}
	aI = cw
	bI = bC
	bJ = bD
	cx = bE
	ad = bF
	eA = bG
	eB = bH
al:
	hz = m.G1
	if hz == 0 {
		goto am
	}
	cI = aI
	bK = g
	bL = bI
	bM = bJ
	bN = cx
	bO = ad
	bP = eA
	bQ = eB
an:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(e == 3) != 0 {
		goto ao
	}
	cJ = cI
ap:
	hF = m.G1
	if hF == 0 {
		aP = d
		aw = cJ
		aQ = bK
		aR = f
		aS = O
		aT = N
		aU = bL
		aV = bM
		aW = bN
		aX = bO
		aY = bP
		ax = c
		aZ = bQ
		a0 = e
		a1 = h
		a2 = F
		goto b
	}
	ae = cJ
	P = bK
	af = f
	G = O
	H = N
	Q = bL
	R = bM
	cK = bN
	cL = bO
	eU = bP
	aL = bQ
	Y = h
	Z = F
aq:
	hG = m.G1
	if hG != 0 {
		goto ar
	}
	bR = base.B2i32(H != 1)
as:
	hH = m.G1
	if hH == 0 {
		goto at
	}
	ag = cK
	bS = cL
	ah = bR
au:
	hI = m.G1
	if hI == 0 {
		goto av
	}
	cO = bS
	cP = aL
aw:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 4) != 0 {
		goto ax
	}
	cQ = ag
ay:
	id = m.G1
	if id == 0 {
		goto az
	}
	e3 = cO
aA:
	ai = cQ
	bV = e3
	e4 = cP
aB:
	ig = m.G1
	if ig == 0 {
		goto aC
	}
	av = bV
	aM = e4
aD:
	ii = m.G1
	if ii == 0 {
		goto aE
	}
	aN = af
aF:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 5) != 0 {
		goto aG
	}
	cR = ae
aH:
	im = m.G1
	if im == 0 {
		aP = d
		aw = cR
		aQ = P
		aR = aN
		aS = G
		aT = H
		aU = Q
		aV = R
		aW = ai
		aX = av
		aY = ah
		ax = c
		aZ = aM
		a0 = e
		a1 = Y
		a2 = Z
		goto b
	}
	cS = cR
	cT = aN
aI:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(e == 6) != 0 {
		goto aJ
	}
	cU = ai
aK:
	iq = m.G1
	if iq == 0 {
		goto aL
	}
aM:
	bW = cS
	aO = cT
	bX = cU
	bY = av
	bZ = ah
	b0 = aM
aN:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(e == 7) != 0 {
		goto aO
	}
	cV = bW
aP:
	iu = m.G1
	if iu == 0 {
		aP = d
		aw = cV
		aQ = P
		aR = aO
		aS = G
		aT = H
		aU = Q
		aV = R
		aW = bX
		aX = bY
		aY = bZ
		ax = c
		aZ = b0
		a0 = e
		a1 = Y
		a2 = Z
		goto b
	}
	cW = cV
	cX = P
	cY = aO
	cZ = G
	c0 = H
	c1 = Q
	c2 = R
	c3 = bX
	e7 = bY
	e8 = bZ
	c4 = b0
	c5 = Y
	c6 = Z
	goto x
S:
	switch al - 1 {
	case 0:
		ae = k
		P = g
		af = S
		G = T
		H = I
		Q = J
		R = l
		cK = al
		cL = n
		eU = am
		aL = ak
		Y = ay
		Z = U
		goto aq
	case 1:
		c7 = k
		c8 = g
		b1 = S
		b2 = T
		b3 = I
		b4 = J
		c9 = l
		da = al
		db = n
		dc = am
		dd = ak
		de = ay
		df = U
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	dY = 8
	dZ = *(*int32)(unsafe.Add(a, uint32(k+dY)))
	ca = *(*int32)(unsafe.Add(a, uint32(d+dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	if I != 0 {
		goto aQ
	}
	d1 = 0
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(d+68))))
	if gk&2 == 0 {
		goto aS
	}
aT:
	K = ca
	L = d0
	bk = base.B2i32(S < 129)
	h = dZ
	goto T
aQ:
	d1 = 64
	goto aR
aS:
	d2 = d + 80
	m.StepsLeft = b - 1
	Fn4418(m, d2)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(d+84)))
	cb = *(*int32)(unsafe.Add(a, uint32(d2)))
	cc = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if uint32(cb) < uint32(cc) {
		goto aU
	}
	d3 = (cb-cc)>>2 + 1
aV:
	if uint32(int32(uint32(gl)>>2)-2048) < uint32(d3) {
		a3 = d
		fe = k
		ff = g
		dg = S
		dh = T
		di = I
		dj = J
		dk = l
		dl = ca
		dm = n
		dn = d0
		do = c
		dp = ak
		dq = e
		dr = dZ
		ds = U
		goto F
	}
	goto aT
aU:
	d3 = (cc - cb) >> 2
	goto aV
U:
	if bk != 0 {
		E = S
		aD = T
		bu = bk
		goto aa
	}
	bl = c + 8
	bm = c + 12
	goto V
W:
	cd = 0
	gp = m.G1
	if gp == 2 {
		goto aW
	}
	az = c
	aA = T
	an = bl
	V = bm
	ce = I
	d5 = cd
	cf = cd
aX:
	gB = m.G1
	if gB == 2 {
		goto aY
	}
	aB = cd
aZ:
	gI = m.G1
	if gI == 0 {
		goto a0
	}
	bn = d5
a1:
	gL = m.G1
	d6 = 0
	if base.B2i32(gL == d6)|base.B2i32(aB == d6) != 0 {
		goto a2
	}
	ab = bn
a3:
	gO = m.G1
	if gO == 0 {
		goto a4
	}
	aC = cf
a5:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(aB == 1) != 0 {
		goto a6
	}
	bo = aA
a7:
	gT = m.G1
	gU = m.G1
	if gU != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ab
	*(*int32)(unsafe.Add(a, uint32(V))) = 2
	d8 = base.B2i32(ce == 0)
a9:
	if d8 != 0 {
		goto ba
	}
	d9 = 1
bb:
	if d9 != 0 {
		goto bc
	}
	ch = V
bd:
	gZ = m.G1
	if gZ == 0 {
		goto be
	}
bf:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aB == 3) != 0 {
		goto bg
	}
	ea = ch
bh:
	eb = ea
bi:
	g4 = m.G1
	if g4 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	he = m.G1
	if he == 1 {
		o = d
		p = k
		q = g
		r = bl
		s = T
		t = I
		u = J
		v = l
		w = K
		x = n
		y = L
		z = c
		A = bm
		B = h
		C = U
		D = 0
		goto a
	}
	ed = ec
	goto X
aW:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 28
	gt = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(aa)))
	gv = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	gA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	az = gu
	aA = gA
	an = gv
	V = gw
	ce = gx
	d5 = gy
	cf = gz
	goto aX
c:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = bt
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = az
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = bs
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 28
	ec = 0
	goto f
aY:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	aB = gH
	goto aZ
a0:
	gJ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = gJ | 1
	gK = *(*int32)(unsafe.Add(a, uint32(V)))
	bn = gK
	goto a1
a2:
	m.StepsLeft = b - 1
	gM = Fn175(m, bn)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		bp = aA
		bq = V
		br = bn
		bs = cf
		bt = 0
		goto c
	}
	ab = gM
	goto a3
a4:
	gP = *(*int32)(unsafe.Add(a, uint32(V)))
	aC = gP
	goto a5
a6:
	m.StepsLeft = b - 1
	gR = Fn185(m, ab, aA, aC)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	gS = m.G1
	if gS == d7 {
		bp = aA
		bq = V
		br = ab
		bs = aC
		bt = d7
		goto c
	}
	bo = gR
	goto a7
a8:
	d8 = bo
	goto a9
ba:
	d9 = gT
	goto bb
bc:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(aB == 2) != 0 {
		goto bk
	}
	cg = V
bl:
	gY = m.G1
	if gY == 0 {
		eb = cg
		goto bi
	}
	ch = cg
	goto bd
bk:
	m.StepsLeft = b - 1
	gW = Fn186(m, ab)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		bp = bo
		bq = V
		br = ab
		bs = aC
		bt = 2
		goto c
	}
	cg = gW
	goto bl
be:
	g0 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = g0 | 64
	goto bf
bg:
	m.StepsLeft = b - 1
	g2 = Fn1632(m)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		bp = bo
		bq = ch
		br = ab
		bs = aC
		bt = 3
		goto c
	}
	ea = g2
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint32(az+4))) = eb
	ec = az
	goto f
Y:
	hg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ee = hg
	goto Z
ab:
	hi = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(K) <= uint32(hi+E<<2+32) {
		a4 = d
		a5 = k
		a6 = g
		a7 = E
		a8 = aD
		a9 = I
		ba = J
		bb = l
		bc = K
		bd = n
		be = L
		bf = c
		bg = bu
		bh = e
		bi = h
		bj = U
		goto d
	}
	if l != 0 {
		goto bm
	}
	aE = L
bn:
	*(*int32)(unsafe.Add(a, uint32(K+4))) = E<<2 + aE
	if 1073741824 <= uint32(E) {
		fu = d
		fv = k
		fw = g
		dy = E
		fx = aD
		fy = aE
		fz = J
		fA = l
		fB = K
		fC = n
		fD = L
		fE = c
		fF = bu
		fG = e
		fH = h
		fI = U
		goto O
	}
	hj = base.B2i32(E == 0)
	if E == 0 {
		cj = hj
		goto g
	}
	ci = E << 2
	ef = base.B2i32(ci == 0)
	if ci == 0 {
		cj = ef
		goto g
	}
	base.MemoryCopy(m, aE, aD, ci)
	cj = ef
g:
	if n != 0 {
		goto bo
	}
	eg = 572653569
bp:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 10
	ei = 1
	hk = int32(uint32(eh)>>6) & ei
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 110618
	bv = c + 36
	bw = c + 16
	bx = aE
	by = n ^ ei
	aF = cj
	F = eg
	goto ac
bm:
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	aE = L + 4
	goto bn
bo:
	eg = 572653825
	goto bp
ad:
	m.StepsLeft = b - 1
	hm = Fn5119(m, d, bv, bw, h, bx, by)
	a = m.M
	b = m.StepsLeft
	ej = 1
	hn = m.G1
	if hn == ej {
		o = d
		p = k
		q = g
		r = bv
		s = bw
		t = bx
		u = by
		v = l
		w = K
		x = n
		y = L
		z = c
		A = aF
		B = h
		C = F
		D = ej
		goto a
	}
	N = hm
	goto ae
af:
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(K+cl))) = L
	hp = *(*int32)(unsafe.Add(a, uint32(k+cl)))
	cm = 8
	cn = *(*int32)(unsafe.Add(a, uint32(h+cm)))
	hq = *(*int32)(unsafe.Add(a, uint32(cn+cm)))
	ek = cn + 16
	hr = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(d+cm)))
	hs = *(*int32)(unsafe.Add(a, uint32(el+cl)))
	ao = cn
	f = el
	O = hq
	aG = hp
	ap = hs
	W = hr
	co = ek
	goto ag
ah:
	if l != 0 {
		aI = ao
		bI = aG
		bJ = l
		cx = ap
		ad = W
		eA = co
		eB = aF
		goto al
	}
	em = 28
	aH = f - em
	bz = *(*int32)(unsafe.Add(a, uint32(ao+148)))
	en = 2
	hu = *(*int32)(unsafe.Add(a, uint32(ao+172)))
	if uint32(aH) <= uint32(ap+bz<<(uint(en)%32)+hu<<(uint(en)%32)+em) {
		a4 = d
		a5 = ao
		a6 = g
		a7 = f
		a8 = O
		a9 = N
		ba = aG
		bb = aH
		bc = ap
		bd = W
		be = bz
		bf = c
		bg = aF
		bh = e
		bi = h
		bj = F
		goto d
	}
	cp = ap + W<<2
	bA = bz - W
	if bA <= 0 {
		ar = cp
		cs = W
		goto h
	}
	eo = bA & 7
	if uint32(W-bz) <= 4294967288 {
		goto bq
	}
	er = cp
	es = W
br:
	cr = er
	et = eo
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = 2
	eu = cr + 4
	ev = et - 1
	if ev != 0 {
		cr = eu
		et = ev
		goto bs
	}
	ar = eu
	cs = es
h:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	ct = 8
	cu = ar + ct
	*(*int32)(unsafe.Add(a, uint32(cu))) = F | 32
	ew = ar + 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = aG | 1
	*(*int64)(unsafe.Add(a, uint32(f-ct))) = 0
	ex = 12
	*(*int32)(unsafe.Add(a, uint32(f-ex))) = cu
	*(*int32)(unsafe.Add(a, uint32(f-20))) = h
	ey = f - 24
	*(*int32)(unsafe.Add(a, uint32(ey))) = ar + ex
	*(*int32)(unsafe.Add(a, uint32(aH))) = O + N<<2
	*(*int32)(unsafe.Add(a, uint32(f-16))) = g
	ez = d + ct
	*(*int32)(unsafe.Add(a, uint32(ez))) = aH
	cv = ez
	bC = ey
	bD = aH
	bE = cu
	bF = cs
	bG = ew
	bH = bA
	goto ai
bq:
	aq = cp
	ep = bA & 2147483640
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aq))) = b8
	*(*int64)(unsafe.Add(a, uint32(aq+24))) = b8
	*(*int64)(unsafe.Add(a, uint32(aq+16))) = b8
	eq = 8
	*(*int64)(unsafe.Add(a, uint32(aq+eq))) = b8
	cq = aq + 32
	bB = ep - eq
	if bB != 0 {
		aq = cq
		ep = bB
		goto bt
	}
	if eo == 0 {
		ar = cq
		cs = bB
		goto h
	}
	er = cq
	es = bB
	goto br
aj:
	m.StepsLeft = b - 1
	hw = Fn4934(m, d)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		o = d
		p = cv
		q = g
		r = f
		s = O
		t = N
		u = bC
		v = bD
		w = bE
		x = bF
		y = bG
		z = c
		A = bH
		B = h
		C = F
		D = 2
		goto a
	}
	cw = hw
	goto ak
am:
	eC = 28
	aJ = f - eC
	cy = cx + 4
	as = *(*int32)(unsafe.Add(a, uint32(aI+148)))
	eD = 2
	hA = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	if uint32(aJ) <= uint32(cy+as<<(uint(eD)%32)+hA<<(uint(eD)%32)+eC) {
		a4 = d
		a5 = aI
		a6 = g
		a7 = f
		a8 = O
		a9 = N
		ba = bI
		bb = bJ
		bc = cy
		bd = ad
		be = aJ
		bf = c
		bg = as
		bh = e
		bi = h
		bj = F
		goto d
	}
	cz = cy + ad<<2
	cA = as - ad
	if cA <= 0 {
		au = cz
		cF = ad
		cG = as
		goto i
	}
	cB = cA & 7
	eE = base.B2i32(4294967288 < uint32(ad-as))
	if eE == 0 {
		goto bu
	}
	eJ = cz
	eK = eE
	eL = as
bv:
	cE = eJ
	eM = cB
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = 2
	eN = cE + 4
	eO = eM - 1
	if eO != 0 {
		cE = eN
		eM = eO
		goto bw
	}
	au = eN
	cF = eK
	cG = eL
i:
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ
	cH = 8
	aK = au + cH
	*(*int32)(unsafe.Add(a, uint32(aK))) = F | 64
	eP = au + 4
	*(*int32)(unsafe.Add(a, uint32(eP))) = bI | 1
	*(*int64)(unsafe.Add(a, uint32(f-cH))) = 0
	eQ = f - 16
	*(*int32)(unsafe.Add(a, uint32(eQ))) = g
	*(*int32)(unsafe.Add(a, uint32(f-20))) = h
	eR = f - 24
	eS = 12
	*(*int32)(unsafe.Add(a, uint32(eR))) = au + eS
	*(*int32)(unsafe.Add(a, uint32(f-eS))) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + N<<2
	*(*int32)(unsafe.Add(a, uint32(d+cH))) = aJ
	hB = *(*int32)(unsafe.Add(a, uint32(aK)))
	eT = hB | 32
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	cI = eT
	bK = eR
	bL = eQ
	bM = eP
	bN = aK
	bO = cF
	bP = aJ
	bQ = cG
	goto an
bu:
	at = cz
	eF = cA & 2147483640
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(at))) = b9
	*(*int64)(unsafe.Add(a, uint32(at+24))) = b9
	*(*int64)(unsafe.Add(a, uint32(at+16))) = b9
	eG = 8
	cC = at + eG
	*(*int64)(unsafe.Add(a, uint32(cC))) = b9
	cD = at + 32
	eH = eF - eG
	if eH != 0 {
		at = cD
		eF = eH
		goto bx
	}
	eI = base.B2i32(cB == 0)
	if cB == 0 {
		au = cD
		cF = eI
		cG = cC
		goto i
	}
	eJ = cD
	eK = eI
	eL = cC
	goto bv
ao:
	m.StepsLeft = b - 1
	hD = Fn4934(m, d)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		o = d
		p = cI
		q = bK
		r = f
		s = O
		t = N
		u = bL
		v = bM
		w = bN
		x = bO
		y = bP
		z = c
		A = bQ
		B = h
		C = F
		D = 3
		goto a
	}
	cJ = hD
	goto ap
ar:
	bR = eU
	goto as
at:
	if bR != 0 {
		bW = ae
		aO = af
		bX = cK
		bY = cL
		bZ = bR
		b0 = aL
		goto aN
	}
	eV = af<<2 + G - 4
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	ag = eW
	bS = base.B2i32(eW == 0)
	ah = eV
	goto au
av:
	if bS != 0 {
		cM = bS
		cN = aL
		goto j
	}
	eX = ag & 3
	if eX != 0 {
		cM = eX
		cN = aL
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	eY = base.B2i32(bT&31 == 8)
	if bT&31 == 8 {
		ai = ag
		bV = bT
		e4 = eY
		goto aB
	}
	cM = bT
	cN = eY
j:
	cO = cM
	cP = cN
	goto aw
ax:
	hK = m.G1
	if hK == 2 {
		goto by
	}
	bU = ag
bz:
	hR = m.G1
	hS = m.G1
	if hS == 2 {
		goto bA
	}
	eZ = 0
bB:
	if base.B2i32(hR == 0)|base.B2i32(eZ == 0) != 0 {
		goto bC
	}
	e0 = bU
bD:
	h1 = m.G1
	if h1 == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ic = m.G1
	if ic == 1 {
		o = d
		p = ae
		q = P
		r = af
		s = G
		t = H
		u = Q
		v = R
		w = ag
		x = cO
		y = ah
		z = c
		A = cP
		B = Y
		C = Z
		D = 4
		goto a
	}
	cQ = e2
	goto ay
by:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	bU = hQ
	goto bz
bF:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	e1 = 4
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + e1
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bU
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + e1
	e2 = 0
	goto k
bA:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	eZ = hY
	goto bB
bC:
	m.StepsLeft = b - 1
	hZ = Fn2845(m, bU, 8, 16829482, 3297)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		goto bF
	}
	e0 = hZ
	goto bD
bE:
	e2 = e0
	goto k
az:
	ie = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e3 = ie
	goto aA
aC:
	e5 = bV & 32768
	if e5 != 0 {
		goto bG
	}
	e6 = int32(uint32(bV)>>16) & 15
bH:
	av = e6
	aM = e5
	goto aD
bG:
	ih = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	e6 = ih
	goto bH
aE:
	if av != 0 {
		cS = ae
		cT = af
		goto aI
	}
	aN = af - 1
	goto aF
aG:
	m.StepsLeft = b - 1
	ik = Fn4925(m, d, ae, P, aN, G, H, Q, R)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		o = d
		p = ae
		q = P
		r = aN
		s = G
		t = H
		u = Q
		v = R
		w = ai
		x = av
		y = ah
		z = c
		A = aM
		B = Y
		C = Z
		D = 5
		goto a
	}
	cR = ik
	goto aH
aJ:
	m.StepsLeft = b - 1
	io = Fn1634(m, ai)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		o = d
		p = cS
		q = P
		r = cT
		s = G
		t = H
		u = Q
		v = R
		w = ai
		x = av
		y = ah
		z = c
		A = aM
		B = Y
		C = Z
		D = 6
		goto a
	}
	cU = io
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	goto aM
aO:
	m.StepsLeft = b - 1
	is = Fn4925(m, d, bW, P, aO, G, H, Q, R)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		o = d
		p = bW
		q = P
		r = aO
		s = G
		t = H
		u = Q
		v = R
		w = bX
		x = bY
		y = bZ
		z = c
		A = b0
		B = Y
		C = Z
		D = 7
		goto a
	}
	cV = is
	goto aP
y:
	iw = *(*int32)(unsafe.Add(a, uint32(cW)))
	e9 = 16
	fa = *(*int32)(unsafe.Add(a, uint32(iw+e9)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(fa+e9))))
	fb = 1
	fc = int32(uint32(ix) >> (uint(fb) % 32))
	k = fa
	g = cX
	S = cY
	T = cZ
	I = c0
	J = c1
	l = c2
	dU = c3
	n = fc & fb
	dV = fc
	ak = c4
	ay = c5
	U = c6
	goto r
A:
	iz = *(*int32)(unsafe.Add(a, uint32(c7)))
	b5 = iz
	goto B
C:
	m.StepsLeft = b - 1
	iB = Fn5120(m, d, b5, b1, b2, b3, b4)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		o = d
		p = b5
		q = c8
		r = b1
		s = b2
		t = b3
		u = b4
		v = c9
		w = da
		x = db
		y = dc
		z = c
		A = dd
		B = de
		C = df
		D = 8
		goto a
	}
	fd = iB
	goto D
E:
	m.G0 = ax - -64
	m.StepsLeft = b
	return aw
G:
	dt = a3 + 68
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	fg = iF | 2
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(fg)
	du = dt
	dv = fg
	goto H
I:
	fh = 0
	iH = m.G1
	if iH == 2 {
		goto bI
	}
	aj = a3
bJ:
	iO = m.G1
	if iO == 2 {
		goto bK
	}
	b6 = fh
bL:
	iV = m.G1
	if iV == 0 {
		goto bM
	}
	fi = fh
bN:
	iX = m.G1
	if fi != 0 {
		goto bO
	}
	fj = 1
bP:
	if fj != 0 {
		goto bQ
	}
bR:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(b6 == 1) != 0 {
		goto bS
	}
bT:
	i3 = m.G1
	if i3 == 0 {
		goto bU
	}
	i4 = m.G1
	if i4 == 0 {
		goto bV
	}
bW:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(b6 == 2) != 0 {
		goto bX
	}
bY:
	jb = m.G1
	if jb == 0 {
		goto bZ
	}
b0:
	jm = m.G1
	if jm == 1 {
		o = a3
		p = du
		q = dv
		r = dg
		s = dh
		t = di
		u = dj
		v = dk
		w = dl
		x = dm
		y = dn
		z = do
		A = dp
		B = dr
		C = ds
		D = 9
		goto a
	}
	goto J
bI:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	aj = iN
	goto bJ
e:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = dw
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	fn = 4
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + fn
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = aj
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + fn
	goto b0
bK:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	b6 = iU
	goto bL
bM:
	m.StepsLeft = b - 1
	iW = Fn1531(m)
	a = m.M
	b = m.StepsLeft
	fi = iW
	goto bN
bO:
	fj = iX
	goto bP
bQ:
	iY = m.G1
	fk = 0
	if base.B2i32(iY == fk)|base.B2i32(b6 == fk) != 0 {
		goto b1
	}
b2:
	i0 = m.G1
	if i0 == 0 {
		goto b3
	}
	goto bR
b1:
	fl = 0
	m.StepsLeft = b - 1
	Fn4899(m, aj, fl)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		dw = fl
		goto e
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn1035(m, 16884786, 0)
	a = m.M
	b = m.StepsLeft
	fm = 1
	i2 = m.G1
	if i2 == fm {
		dw = fm
		goto e
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	i5 = 2
	*(*uint8)(unsafe.Add(a, uint32(aj+68))) = uint8(i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+16)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+196)))
	*(*int32)(unsafe.Add(a, uint32(aj+60))) = i8
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn1154(m, aj, 6)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		dw = 2
		goto e
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fo = 0
	jp = m.G1
	if jp == 2 {
		goto b4
	}
	fp = fo
b5:
	jw = m.G1
	if jw == 2 {
		goto b6
	}
	fq = fo
b7:
	jD = m.G1
	if jD == 0 {
		goto b8
	}
	dx = fp
b9:
	jF = m.G1
	fr = 0
	if base.B2i32(jF == fr)|base.B2i32(fq == fr) != 0 {
		goto ca
	}
cb:
	jH = m.G1
	if jH == 0 {
		goto cc
	}
cd:
	jS = m.G1
	if jS == 1 {
		o = a4
		p = a5
		q = a6
		r = a7
		s = a8
		t = a9
		u = ba
		v = bb
		w = bc
		x = bd
		y = be
		z = bf
		A = bg
		B = bi
		C = bj
		D = 10
		goto a
	}
	goto M
b4:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	fp = jv
	goto b5
ce:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = 0
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	ft = 4
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + ft
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = dx
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + ft
	goto cd
b6:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	fq = jC
	goto b7
b8:
	jE = *(*int32)(unsafe.Add(a, _consts[6]))
	dx = jE
	goto b9
ca:
	fs = 1
	m.StepsLeft = b - 1
	Fn4899(m, dx, fs)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == fs {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fJ = 0
	jV = m.G1
	if jV == 2 {
		goto cf
	}
	dz = 4
	fL = fJ
cg:
	j2 = m.G1
	if j2 == 2 {
		goto ch
	}
	fM = fJ
ci:
	j9 = m.G1
	if j9 == 0 {
		goto cj
	}
	dA = dz
	dB = fL
ck:
	kc = m.G1
	fN = 0
	if base.B2i32(kc == fN)|base.B2i32(fM == fN) != 0 {
		goto cl
	}
cm:
	ke = m.G1
	if ke == 0 {
		goto cn
	}
co:
	ko = m.G1
	if ko == 1 {
		o = fu
		p = fv
		q = fw
		r = dy
		s = fx
		t = fy
		u = fz
		v = fA
		w = fB
		x = fC
		y = fD
		z = fE
		A = fF
		B = fH
		C = fI
		D = 11
		goto a
	}
	goto Q
cf:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 8
	jZ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(fK)))
	j1 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	dz = j0
	fL = j1
	goto cg
cp:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = 0
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = dA
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = dB
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 8
	goto co
ch:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	fM = j8
	goto ci
cj:
	ka = m.G0
	b7 = ka - 16
	m.G0 = b7
	*(*int32)(unsafe.Add(a, uint32(b7))) = dz
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = dy
	kb = *(*int32)(unsafe.Add(a, _consts[10]))
	dA = kb
	dB = b7
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn1016(m, dA, 16898163, dB)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		goto cp
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cS, cT, cU, cV, cW, v, cX, cY, cZ, c0, c1, c2, D, E, bC int32
	var o, p, bD, c3, c4, c5, c6, c7, c8, c9, d, da, db, bE, t, F int32
	var dc, S, dd, r, de, df, bF, bG, dg, bH, bI, bJ, aN, aO, dh, T int32
	var aP, aQ, di, bK, bL, dj, dk, aR, bM, U, dl, V, dm, aS, dn, do int32
	var dp, dq, dr, bN, ds, dt, bO, bP, du, dv, dw, dx, dy, dz, dA, bQ int32
	var dB, dC, dD, W, aT, dE, bR, dF, dG, aU, dH, dI, dJ, dK, dL, dM int32
	var dN, bS, dO, dP, dQ, bT, bU, dR, aV, dS, X, aW, aX, dT, bV, dU int32
	var dV, Y, aY, aZ, dW, bW, bX, l, c, Z, dX, dY, dZ, a0, d0, d1 int32
	var d2, aa, d3, d4, d5, ab, d6, d7, d8, d9, a1, ea, eb, ec, ac, ed int32
	var ee, ef, ad, eg, eh, ei, ej, a2, ek, el, em, ae, en, eo, ep, af int32
	var eq, er, es, et, a3, eu, bY, ev, ew, ag, ex, ey, ez, ah, eA, eB int32
	var eC, eD, a4, eE, bZ, eF, eG, ai, eH, eI, eJ, G, eK, b0, w, aj int32
	var eL, eM, b1, q, eN, ak, b2, eO, eP, eQ, eR, b3, al, eS, eT, eU int32
	var a5, eV, am, eW, b4, x, eX, eY, b5, eZ, b6, a6, b7, a7, a8, e0 int32
	var e1, e2, b8, an, ao, e3, e4, e5, b9, e6, ap, ca, cb, cc, a9, ba int32
	var e7, cd, ce, bb, e8, e9, fa, bc, fb, C, cf, H, fc, aq, cg, fd int32
	var fe, ff, fg, ch, ar, fh, fi, fj, ci, fk, as, cj, ck, cl, cm, cn int32
	var co, fl, fm, fn, cp, I, cq, at, fo, fp, fq, cr, au, fr, fs, ft int32
	var cs, fu, av, ct, cu, cv, cw, bd, be, fv, fw, aw, cx, cy, bf, bg int32
	var fx, fy, fz, bh, fA, J, ax, cz, K, fB, fC, cA, L, N, fD, cB int32
	var fE, fF, fG, cC, ay, fH, fI, fJ, bi, O, az, aA, aB, fK, fL, P int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, u, fU, fV, fW, fX, fY, fZ, f0 int32
	var cD, f1, f2, f3, cE, aC, f4, cF, cG, f5, f6, cH, f7, f8, f9, ga int32
	var gb, gc, cI, gd, ge, gf, gg, gh, bj, gi, aD, gj, gk, gl, gm, bk int32
	var bl, bm, bn, bo, gn, gp, gq, bp, gr, bq, br, bs, bt, bu, gs, cJ int32
	var cK, bv, gt, gu, gv, cL, s, gw, e, f, g, h, i, j, gx, gy int32
	var gz, gA, gB, gC, y, gD, gE, gF int32
	var gG, n, aE, cM, z, Q, A, aF, aG, cN, bw, aH, cO, cP, B, cQ int64
	var aI, cR, aJ, bx, aK, by, aL, aM, bz, bA, bB, k int64
	_ = fI
	R = 0
	cS = m.G1
	if cS == 2 {
		goto j
	}
	D = l0
	E = l1
	bC = l2
	o = R
	p = R
	bD = R
	n = 0
k:
	c3 = m.G1
	if c3 == 2 {
		goto l
	}
	d = R
m:
	da = m.G1
	if da == 0 {
		goto n
	}
	t = bC
	F = bD
o:
	dc = m.G1
	if dc == 0 {
		goto p
	}
	S = D
q:
	dd = m.G1
	if dd == 0 {
		goto r
	}
	T = S
	aP = E
	aQ = t
s:
	di = m.G1
	bK = 0
	if base.B2i32(di == bK)|base.B2i32(d == bK) != 0 {
		goto t
	}
u:
	dk = m.G1
	if dk == 0 {
		goto v
	}
	aR = T
	bM = aP
	U = aQ
w:
	dl = m.G1
	if dl != 0 {
		goto x
	}
	V = 2
y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	aV = aR
A:
	dS = m.G1
	if dS == 0 {
		l = aV
		c = V
		Z = U
		goto d
	}
	X = aV
	aW = V
	aX = U
B:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	Y = X
	aY = aW
	aZ = aX
e:
	dW = m.G1
	if dW == 0 {
		goto F
	}
	bW = Y
	bX = aY
G:
	l = bW
	c = bX
	Z = aZ
d:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
	a0 = Z
I:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	aa = a0
K:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	ab = aa
M:
	d6 = m.G1
	if d6 == 0 {
		goto N
	}
O:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
	a1 = ab
Q:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
	ac = a1
S:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
	ad = ac
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
W:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 9) != 0 {
		goto X
	}
	a2 = ad
Y:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 10) != 0 {
		goto Z
	}
	ae = a2
aa:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 11) != 0 {
		goto ab
	}
	af = ae
ac:
	eq = m.G1
	if eq == 0 {
		goto ad
	}
ae:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 12) != 0 {
		goto af
	}
	a3 = af
ag:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 13) != 0 {
		goto ah
	}
	ag = a3
ai:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 14) != 0 {
		goto aj
	}
	ah = ag
ak:
	eA = m.G1
	if eA == 0 {
		goto al
	}
am:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 15) != 0 {
		goto an
	}
	a4 = ah
ao:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 16) != 0 {
		goto ap
	}
	ai = a4
aq:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 17) != 0 {
		goto ar
	}
	G = ai
as:
	eK = m.G1
	if eK == 0 {
		goto at
	}
	w = o
	aj = p
au:
	eL = m.G1
	if eL == 0 {
		goto av
	}
	q = aj
aw:
	eN = m.G1
	if eN == 0 {
		goto ax
	}
	ak = G
	z = n
ay:
	b2 = 1
	eO = m.G1
	if eO|ak == 0 {
		al = base.I32_wrap_i64(z)<<(uint(b2)%32) | b2
		goto az
	}
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 18) != 0 {
		goto aA
	}
	b3 = ak
aB:
	al = b3
az:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(d == 19) != 0 {
		goto aC
	}
	a5 = al
aD:
	eV = m.G1
	if eV == 0 {
		goto aE
	}
	x = a5
	A = z
aF:
	eX = m.G1
	if eX == 0 {
		goto aG
	}
	a7 = x
	a8 = w
	aF = A
aH:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 20) != 0 {
		goto aI
	}
	b8 = a7
aJ:
	an = a8
	aG = aF
	ao = b8
aK:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(d == 21) != 0 {
		goto aL
	}
	b9 = ao
aM:
	e6 = m.G1
	if e6 == 0 {
		goto aN
	}
	cb = b9
	cc = an
aO:
	a9 = cb
	ba = cc
	cN = aG
aP:
	e7 = m.G1
	if e7 == 0 {
		goto aQ
	}
	bb = l
	aH = cN
aR:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 22) != 0 {
		goto aS
	}
	bc = bb
aT:
	fb = m.G1
	if fb == 0 {
		s = bc
		goto b
	}
	C = bc
	cf = a9
	H = ba
	cO = aH
aU:
	fc = m.G1
	if fc == 0 {
		goto aV
	}
	aq = cf
	B = cO
aW:
	cg = 1
	fd = m.G1
	if fd|aq == 0 {
		ar = base.I32_wrap_i64(B)<<(uint(cg)%32) | cg
		goto aX
	}
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(d == 23) != 0 {
		goto aY
	}
	ch = aq
aZ:
	ar = ch
aX:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 24) != 0 {
		goto a0
	}
	ci = ar
a1:
	fk = m.G1
	if fk == 0 {
		goto a2
	}
	ck = ci
	cl = H
a3:
	cm = C
	cn = ck
	co = cl
	cQ = B
a4:
	fl = m.G1
	if fl == 0 {
		goto a5
	}
	I = cm
	cq = cn
	at = co
	aI = cQ
a6:
	fo = m.G1
	if fo == 0 {
		goto a7
	}
	au = cq
a8:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 25) != 0 {
		goto a9
	}
	cs = au
ba:
	fu = m.G1
	if fu == 0 {
		goto bb
	}
	cu = cs
	cv = at
bc:
	cw = I
	bd = cu
	be = cv
	cR = aI
bd:
	fv = m.G1
	if fv == 0 {
		goto be
	}
	bf = cw
	bg = c
	aJ = cR
bf:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 26) != 0 {
		goto bg
	}
	bh = bf
bh:
	fA = m.G1
	if fA == 0 {
		s = bh
		goto b
	}
	J = bh
	ax = bg
	cz = bd
	K = be
	bx = aJ
bi:
	fB = m.G1
	if fB == 0 {
		goto bj
	}
	L = cz
	N = q
bk:
	fD = m.G1
	if fD == 0 {
		goto bl
	}
	aK = bx
bm:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 27) != 0 {
		goto bn
	}
	cC = L
bo:
	by = aK
	ay = cC
bp:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(d == 28) != 0 {
		goto bq
	}
br:
	bi = J
	O = ax
	az = ay
	aA = K
	aB = N
	aL = by
bs:
	fK = m.G1
	if fK == 0 {
		goto bt
	}
	P = bi
bu:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 29) != 0 {
		goto bv
	}
	aD = O
bw:
	gj = m.G1
	if gj == 0 {
		goto bx
	}
by:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 30) != 0 {
		goto bz
	}
bA:
	gm = m.G1
	if gm == 0 {
		goto bB
	}
	bk = P
	bl = aD
	bm = az
	bn = aA
	bo = aB
	aM = aL
bC:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 31) != 0 {
		goto bD
	}
	bp = bk
bE:
	gr = m.G1
	if gr == 0 {
		s = bp
		goto b
	}
	bq = bp
	br = bl
	bs = bm
	bt = bn
	bu = bo
	bz = aM
f:
	gs = m.G1
	if gs == 0 {
		goto bF
	}
	bv = bq
	bB = bz
bG:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 32) != 0 {
		goto bH
	}
	cL = bv
bI:
	s = cL
b:
	gw = m.G1
	if gw == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 32
	cW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gG = *(*int64)(unsafe.Add(a, uint32(v)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	D = cX
	E = c2
	bC = cY
	o = cZ
	p = c0
	bD = c1
	n = gG
	goto k
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = j
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = F
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 32
	m.StepsLeft = b
	return 0
l:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	d = c9
	goto m
n:
	db = m.G0
	bE = db - 16
	m.G0 = bE
	t = base.B2i32(2 <= uint32(D))
	F = bE
	goto o
p:
	if t != 0 {
		X = D
		aW = E
		aX = t
		goto B
	}
	S = base.B2i32(D != 1)
	goto q
r:
	if S != 0 {
		aR = S
		bM = E
		U = t
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	de = base.B2i32(r&255 == 14)
	if r&255 == 14 {
		Y = r
		aY = de
		aZ = t
		goto e
	}
	df = base.B2i32(r == 0)
	if r == 0 {
		aN = df
		aO = t
		goto g
	}
	bF = r & 3
	if bF != 0 {
		aN = bF
		aO = t
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	dg = base.B2i32(bG&31 == 20)
	if bG&31 == 20 {
		Y = r
		aY = dg
		aZ = t
		goto e
	}
	bH = 2
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = base.B2i32(bI&31 == 8)
	if bI&31 == 8 {
		l = r
		c = bH
		Z = bJ
		goto d
	}
	aN = bH
	aO = bJ
g:
	dh = *(*int32)(unsafe.Add(a, _consts[12]))
	T = dh
	aP = aN
	aQ = aO
	goto s
t:
	bL = 0
	m.StepsLeft = b - 1
	Fn1016(m, T, 16820829, bL)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		e = T
		f = aP
		g = aQ
		h = o
		i = p
		k = n
		j = bL
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	V = bM
	goto y
z:
	aS = 0
	dn = m.G1
	if dn == 2 {
		goto bK
	}
	bO = aS
	bP = aS
bL:
	du = m.G1
	if du == 2 {
		goto bM
	}
	bQ = aS
bN:
	dB = m.G1
	if dB == 0 {
		goto bO
	}
	W = bO
	aT = bP
bP:
	dE = m.G1
	bR = 0
	if base.B2i32(dE == bR)|base.B2i32(bQ == bR) != 0 {
		goto bQ
	}
	aU = W
bR:
	dH = m.G1
	if dH == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bU = 1
	dR = m.G1
	if dR == bU {
		e = aR
		f = V
		g = U
		h = o
		i = p
		k = n
		j = bU
		goto a
	}
	aV = bT
	goto A
bK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bN)))
	dt = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = ds
	bP = dt
	goto bL
bT:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = W
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aT
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bT = 0
	goto h
bM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bQ = dA
	goto bN
bO:
	dC = *(*int32)(unsafe.Add(a, _consts[20]))
	dD = *(*int32)(unsafe.Add(a, _consts[6]))
	W = dD
	aT = dC
	goto bP
bQ:
	m.StepsLeft = b - 1
	dF = Fn1440(m, W, aT, 8, 48)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto bT
	}
	aU = dF
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = 2
	bT = aU
	goto h
C:
	bV = 1
	m.StepsLeft = b - 1
	Fn4903(m, X, 0, bV)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bV {
		e = X
		f = aW
		g = aX
		h = o
		i = p
		k = n
		j = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bW = 2
	bX = Y
	goto G
H:
	m.StepsLeft = b - 1
	dY = Fn4342(m, 16796195, 28)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		e = l
		f = c
		g = Z
		h = o
		i = p
		k = n
		j = 3
		goto a
	}
	a0 = dY
	goto I
J:
	m.StepsLeft = b - 1
	d1 = Fn4342(m, 16796195, 28)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		e = l
		f = c
		g = a0
		h = o
		i = p
		k = n
		j = 4
		goto a
	}
	aa = d1
	goto K
L:
	m.StepsLeft = b - 1
	d4 = Fn4347(m, aa)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		e = l
		f = c
		g = aa
		h = o
		i = p
		k = n
		j = 5
		goto a
	}
	ab = d4
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[59])) = ab
	goto O
P:
	m.StepsLeft = b - 1
	d8 = Fn4342(m, 16797865, 21)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		e = l
		f = c
		g = ab
		h = o
		i = p
		k = n
		j = 6
		goto a
	}
	a1 = d8
	goto Q
R:
	m.StepsLeft = b - 1
	eb = Fn4342(m, 16797865, 21)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		e = l
		f = c
		g = a1
		h = o
		i = p
		k = n
		j = 7
		goto a
	}
	ac = eb
	goto S
T:
	m.StepsLeft = b - 1
	ee = Fn4347(m, ac)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		e = l
		f = c
		g = ac
		h = o
		i = p
		k = n
		j = 8
		goto a
	}
	ad = ee
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[60])) = ad
	goto W
X:
	m.StepsLeft = b - 1
	ei = Fn4342(m, 16836267, 17)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		e = l
		f = c
		g = ad
		h = o
		i = p
		k = n
		j = 9
		goto a
	}
	a2 = ei
	goto Y
Z:
	m.StepsLeft = b - 1
	el = Fn4342(m, 16836267, 17)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		e = l
		f = c
		g = a2
		h = o
		i = p
		k = n
		j = 10
		goto a
	}
	ae = el
	goto aa
ab:
	m.StepsLeft = b - 1
	eo = Fn4347(m, ae)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		e = l
		f = c
		g = ae
		h = o
		i = p
		k = n
		j = 11
		goto a
	}
	af = eo
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[61])) = af
	goto ae
af:
	m.StepsLeft = b - 1
	es = Fn4342(m, 16855515, 13)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		e = l
		f = c
		g = af
		h = o
		i = p
		k = n
		j = 12
		goto a
	}
	a3 = es
	goto ag
ah:
	bY = 13
	m.StepsLeft = b - 1
	ev = Fn4342(m, 16855515, bY)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = l
		f = c
		g = a3
		h = o
		i = p
		k = n
		j = bY
		goto a
	}
	ag = ev
	goto ai
aj:
	m.StepsLeft = b - 1
	ey = Fn4347(m, ag)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		e = l
		f = c
		g = ag
		h = o
		i = p
		k = n
		j = 14
		goto a
	}
	ah = ey
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[62])) = ah
	goto am
an:
	m.StepsLeft = b - 1
	eC = Fn4342(m, 16834004, 16)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		e = l
		f = c
		g = ah
		h = o
		i = p
		k = n
		j = 15
		goto a
	}
	a4 = eC
	goto ao
ap:
	bZ = 16
	m.StepsLeft = b - 1
	eF = Fn4342(m, 16834004, bZ)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		e = l
		f = c
		g = a4
		h = o
		i = p
		k = n
		j = bZ
		goto a
	}
	ai = eF
	goto aq
ar:
	m.StepsLeft = b - 1
	eI = Fn4347(m, ai)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		e = l
		f = c
		g = ai
		h = o
		i = p
		k = n
		j = 17
		goto a
	}
	G = eI
	goto as
at:
	*(*int32)(unsafe.Add(a, _consts[63])) = G
	b0 = *(*int32)(unsafe.Add(a, _consts[59]))
	w = b0
	aj = base.B2i32(b0 != c)
	goto au
av:
	if aj != 0 {
		q = base.B2i32(l == 2)
		goto aw
	}
	aE = *(*int64)(unsafe.Add(a, _consts[64]))
	eM = base.B2i32(1073741823 < uint64(aE))
	if 1073741823 < uint64(aE) {
		bk = eM
		bl = c
		bm = G
		bn = w
		bo = aj
		aM = aE
		goto bC
	}
	b1 = 1
	s = base.I32_wrap_i64(aE)<<(uint(b1)%32) | b1
	goto b
ax:
	if q != 0 {
		x = G
		A = n
		goto aF
	}
	cM = *(*int64)(unsafe.Add(a, _consts[64]))
	ak = base.B2i32(1073741823 < uint64(cM))
	z = cM
	goto ay
aA:
	m.StepsLeft = b - 1
	eQ = Fn378(m, z)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		e = l
		f = c
		g = ak
		h = w
		i = q
		k = z
		j = 18
		goto a
	}
	b3 = eQ
	goto aB
aC:
	m.StepsLeft = b - 1
	eT = Fn1661(m, l, w, al)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		e = l
		f = c
		g = al
		h = w
		i = q
		k = z
		j = 19
		goto a
	}
	a5 = eT
	goto aD
aE:
	am = *(*int32)(unsafe.Add(a, _consts[60]))
	if am == c {
		bq = l
		br = c
		bs = a5
		bt = am
		bu = q
		bz = z
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, _consts[65]))
	eW = base.B2i32(1073741823 < uint64(Q))
	if 1073741823 < uint64(Q) {
		a7 = eW
		a8 = am
		aF = Q
		goto aH
	}
	b4 = 1
	an = am
	aG = Q
	ao = base.I32_wrap_i64(Q)<<(uint(b4)%32) | b4
	goto aK
aG:
	eY = *(*int32)(unsafe.Add(a, _consts[60]))
	if eY == c {
		bq = l
		br = c
		bs = x
		bt = w
		bu = q
		bz = A
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[61]))
	eZ = base.B2i32(b5 == c)
	if b5 == c {
		a9 = x
		ba = eZ
		cN = A
		goto aP
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[62]))
	a6 = base.B2i32(b6 == c)
	if b6 == c {
		cm = l
		cn = x
		co = a6
		cQ = A
		goto a4
	}
	b7 = base.B2i32(c == x)
	if c == x {
		cw = l
		bd = b7
		be = a6
		cR = A
		goto bd
	}
	bi = l
	O = c
	az = b7
	aA = a6
	aB = q
	aL = A
	goto bs
aI:
	m.StepsLeft = b - 1
	e1 = Fn378(m, aF)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		e = l
		f = c
		g = a7
		h = a8
		i = q
		k = aF
		j = 20
		goto a
	}
	b8 = e1
	goto aJ
aL:
	m.StepsLeft = b - 1
	e4 = Fn1661(m, l, an, ao)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		e = l
		f = c
		g = ao
		h = an
		i = q
		k = aG
		j = 21
		goto a
	}
	b9 = e4
	goto aM
aN:
	ap = *(*int32)(unsafe.Add(a, _consts[61]))
	ca = base.B2i32(ap != c)
	if ap != c {
		C = l
		cf = ca
		H = ap
		cO = aG
		goto aU
	}
	cb = ca
	cc = ap
	goto aO
aQ:
	bw = *(*int64)(unsafe.Add(a, _consts[66]))
	cd = base.B2i32(1073741823 < uint64(bw))
	if cd != 0 {
		bb = cd
		aH = bw
		goto aR
	}
	ce = 1
	s = base.I32_wrap_i64(bw)<<(uint(ce)%32) | ce
	goto b
aS:
	m.StepsLeft = b - 1
	e9 = Fn378(m, aH)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = bb
		f = c
		g = a9
		h = ba
		i = q
		k = aH
		j = 22
		goto a
	}
	bc = e9
	goto aT
aV:
	cP = *(*int64)(unsafe.Add(a, _consts[66]))
	aq = base.B2i32(1073741823 < uint64(cP))
	B = cP
	goto aW
aY:
	m.StepsLeft = b - 1
	ff = Fn378(m, B)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		e = C
		f = c
		g = aq
		h = H
		i = q
		k = B
		j = 23
		goto a
	}
	ch = ff
	goto aZ
a0:
	m.StepsLeft = b - 1
	fi = Fn1661(m, C, H, ar)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = C
		f = c
		g = ar
		h = H
		i = q
		k = B
		j = 24
		goto a
	}
	ci = fi
	goto a1
a2:
	as = *(*int32)(unsafe.Add(a, _consts[62]))
	cj = base.B2i32(as != c)
	if as != c {
		I = C
		cq = cj
		at = as
		aI = B
		goto a6
	}
	ck = cj
	cl = as
	goto a3
a5:
	fm = *(*int32)(unsafe.Add(a, _consts[67]))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(fm+8))))
	cp = 1
	s = fn<<(uint(cp)%32) | cp
	goto b
a7:
	fp = *(*int32)(unsafe.Add(a, _consts[67]))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(fp+8))))
	cr = 1
	au = fq<<(uint(cr)%32) | cr
	goto a8
a9:
	m.StepsLeft = b - 1
	fs = Fn1661(m, I, at, au)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = I
		f = c
		g = au
		h = at
		i = q
		k = aI
		j = 25
		goto a
	}
	cs = fs
	goto ba
bb:
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	ct = base.B2i32(av != c)
	if av != c {
		J = I
		ax = c
		cz = ct
		K = av
		bx = aI
		goto bi
	}
	cu = ct
	cv = av
	goto bc
be:
	fw = *(*int32)(unsafe.Add(a, _consts[67]))
	aw = *(*int32)(unsafe.Add(a, uint32(fw+16)))
	cx = base.B2i32(1073741823 < uint32(aw))
	if cx != 0 {
		bf = aw
		bg = cx
		aJ = base.I64_extend_i32_u(aw)
		goto bf
	}
	cy = 1
	s = aw<<(uint(cy)%32) | cy
	goto b
bg:
	m.StepsLeft = b - 1
	fy = Fn378(m, aJ)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		e = bf
		f = bg
		g = bd
		h = be
		i = q
		k = aJ
		j = 26
		goto a
	}
	bh = fy
	goto bh
bj:
	fC = *(*int32)(unsafe.Add(a, _consts[67]))
	cA = *(*int32)(unsafe.Add(a, uint32(fC+16)))
	L = cA
	N = base.B2i32(1073741823 < uint32(cA))
	goto bk
bl:
	cB = 1
	if N == 0 {
		by = bx
		ay = L<<(uint(cB)%32) | cB
		goto bp
	}
	aK = base.I64_extend_i32_u(L)
	goto bm
bn:
	m.StepsLeft = b - 1
	fF = Fn378(m, aK)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		e = J
		f = ax
		g = L
		h = K
		i = N
		k = aK
		j = 27
		goto a
	}
	cC = fF
	goto bo
bq:
	m.StepsLeft = b - 1
	fI = Fn1661(m, J, K, ay)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		e = J
		f = ax
		g = ay
		h = K
		i = N
		k = by
		j = 28
		goto a
	}
	goto br
bt:
	if O == 2 {
		s = bi
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, _consts[10]))
	P = fL
	goto bu
bv:
	fN = m.G1
	if fN == 2 {
		goto bU
	}
	u = O
bV:
	fU = m.G1
	if fU == 2 {
		goto bW
	}
	cD = 0
bX:
	f1 = m.G1
	if f1 == 0 {
		goto bY
	}
	aC = u
bZ:
	f4 = m.G1
	cF = 0
	if base.B2i32(f4 == cF)|base.B2i32(cD == cF) != 0 {
		goto b0
	}
	cH = aC
b1:
	f7 = m.G1
	if f7 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gi = m.G1
	if gi == 1 {
		e = P
		f = O
		g = az
		h = aA
		i = aB
		k = aL
		j = 29
		goto a
	}
	aD = bj
	goto bw
bU:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	u = fT
	goto bV
b3:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cG
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cI = 4
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + cI
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = aC
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + cI
	bj = 0
	goto c
bW:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cD = f0
	goto bX
bY:
	if u == 0 {
		goto i
	}
	if u&3 != 0 {
		goto i
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f2&31 == 20 {
		f3 = *(*int32)(unsafe.Add(a, uint32(u+12)))
		bj = f3
		goto c
	}
i:
	if 43775 < uint32(u) {
		goto b4
	}
	cE = 8
b5:
	aC = int32(uint32(u) >> (uint(cE) % 32))
	goto bZ
b4:
	cE = 12
	goto b5
b0:
	cG = 0
	m.StepsLeft = b - 1
	f5 = Fn4333(m, aC, cG)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto b3
	}
	cH = f5
	goto b1
b2:
	bj = cH
	goto c
bx:
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1016(m, P, 16922537, F)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		e = P
		f = aD
		g = az
		h = aA
		i = aB
		k = aL
		j = 30
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.StepsLeft = b - 1
	gp = Fn378(m, aM)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		e = bk
		f = bl
		g = bm
		h = bn
		i = bo
		k = aM
		j = 31
		goto a
	}
	bp = gp
	goto bE
bF:
	bA = *(*int64)(unsafe.Add(a, _consts[65]))
	cJ = base.B2i32(1073741823 < uint64(bA))
	if cJ != 0 {
		bv = cJ
		bB = bA
		goto bG
	}
	cK = 1
	s = base.I32_wrap_i64(bA)<<(uint(cK)%32) | cK
	goto b
bH:
	m.StepsLeft = b - 1
	gu = Fn378(m, bB)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		e = bv
		f = br
		g = bs
		h = bt
		i = bu
		k = bB
		j = 32
		goto a
	}
	cL = gu
	goto bI
bJ:
	m.G0 = F + 16
	m.StepsLeft = b
	return s
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, cW, cX, cY, cZ, c0, k, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var g, V, aL, c, bH, bI, bJ, bK, aM, da, db, dc, dd, de, df, dg int32
	var h, dh, bL, bM, aN, b, bN, di, dj, dk, bO, dl, bP, bQ, H, i int32
	var W, K, dm, dn, do, f, I, dp, dq, bR, bS, dr, X, Y, ds, dt int32
	var L, bT, du, dv, z, bU, Z, aa, aO, dw, bV, bW, dx, bX, ab, aP int32
	var dy, ac, dz, bY, dA, aQ, bZ, N, b0, dB, dC, A, b1, ad, aR, aS int32
	var aT, dD, aU, dE, aV, aW, aX, aY, dF, b2, dG, e, ae, b3, x, af int32
	var dH, ag, dI, ah, b4, b5, b6, dJ, dK, O, dL, b7, dM, b8, dN, ai int32
	var aj, B, j, dO, dP, b9, ak, al, dQ, ca, dR, cb, am, dS, an, dT int32
	var cc, dU, aZ, cd, ce, ao, a0, a1, dV, cf, dW, a2, a3, a4, dX, cg int32
	var a5, dY, a6, a7, dZ, d0, a8, d1, ch, a9, ap, d2, d3, P, d4, ci int32
	var cj, d5, aq, ar, J, y, d6, d7, ba, d8, bb, bc, d9, ea, bd, eb int32
	var ck, as, at, ec, be, ed, cl, Q, bf, cm, ee, ef, au, av, eg, cn int32
	var eh, co, cp, ei, ej, cq, aw, R, ek, cr, el, ax, cs, bg, em, bh int32
	var bi, en, eo, bj, ep, ct, ay, az, eq, bk, er, cu, S, bl, es, et int32
	var cv, aA, bm, bn, bo, eu, cw, ev, bp, bq, br, bs, ew, cx, ex, l int32
	var cy, cz, C, D, bt, aB, ey, ez, cA, eA, aC, aD, eB, eC, T, cB int32
	var eD, eE, E, cC, aE, aF, bu, eF, cD, eG, cE, aG, bv, eH, aH, eI int32
	var cF, eJ, bw, cG, U, cH, eK, eL, F, cI, aI, bx, by, bz, eM, cJ int32
	var eN, bA, bB, bC, bD, eO, cK, eP, aJ, cL, cM, aK, cN, cO, cP, eQ int32
	var eR, cQ, bE, eS, cR, cS, bF, bG, cT, cU, eT, cV, eU, eV, n, o int32
	var p, q, r, s, t, u, v, eW, eX, eY, eZ, e0, e1, w, e2, e3 int32
	var e4 int32
	var e5, e6 int64
	G = 0
	cW = m.G1
	if cW == 2 {
		goto o
	}
	g = l0
	V = l1
	aL = l2
	c = l3
	bH = G
	bI = G
	bJ = G
	bK = G
	aM = G
p:
	da = m.G1
	if da == 2 {
		goto q
	}
	h = G
r:
	dh = m.G1
	if dh == 0 {
		goto s
	}
	aN = aL
	b = bH
	bN = bI
t:
	di = m.G1
	if di == 0 {
		goto u
	}
	H = aN
	i = bN
	W = bJ
	K = bK
v:
	dm = m.G1
	if dm == 0 {
		goto w
	}
	f = W
	I = aM
x:
	dp = m.G1
	if dp == 0 {
		goto y
	}
	X = V
	Y = H
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	Z = X
	aa = Y
	aO = K
B:
	dw = m.G1
	bV = 0
	if base.B2i32(dw == bV)|base.B2i32(h == bV) != 0 {
		goto C
	}
D:
	bX = Z
	ab = aa
	aP = aO
E:
	dy = m.G1
	if dy != 0 {
		goto F
	}
	ac = base.B2i32(f == 0)
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	ad = g
	aR = ac
	aS = ab
	aT = i
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 1) != 0 {
		goto J
	}
K:
	aV = ad
	aW = aR
	aX = aS
	aY = aT
k:
	dF = m.G1
	if dF == 0 {
		goto L
	}
	e = aV
	ae = aW
	b3 = aX
	x = aY
	af = aP
M:
	dH = m.G1
	if dH != 0 {
		goto N
	}
	ag = base.B2i32(af&64 == 0)
O:
	dI = m.G1
	if dI == 0 {
		goto P
	}
	ai = ae
	aj = ag
	B = af
	j = I
Q:
	dO = m.G1
	if dO == 0 {
		goto R
	}
	ak = ai
	al = aj
S:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 2) != 0 {
		goto T
	}
U:
	cb = ak
	am = al
V:
	dS = m.G1
	if dS != 0 {
		goto W
	}
	an = base.B2i32(f == 0)
X:
	dT = m.G1
	if dT == 0 {
		goto Y
	}
	ao = an
	a0 = am
	a1 = x
Z:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 3) != 0 {
		goto aa
	}
ab:
	a2 = ao
	a3 = a0
	a4 = a1
l:
	dX = m.G1
	if dX == 0 {
		goto ac
	}
	aq = a2
	ar = a3
	J = a4
	y = f
ad:
	d6 = m.G1
	if d6 == 0 {
		goto ae
	}
	au = aq
	av = ar
af:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 4) != 0 {
		goto ag
	}
ah:
	co = au
	cp = av
ai:
	ei = m.G1
	if ei == 0 {
		goto aj
	}
	aw = co
	R = cp
ak:
	ek = m.G1
	if ek == 0 {
		goto al
	}
	aA = e
	bm = aw
	bn = J
	bo = y
am:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 5) != 0 {
		goto an
	}
ao:
	bp = aA
	bq = bm
	br = bn
	bs = bo
m:
	ew = m.G1
	if ew == 0 {
		goto ap
	}
	l = bp
	cy = bq
	cz = R
	C = br
	D = bs
	bt = B
	aB = j
aq:
	ey = m.G1
	if ey == 0 {
		goto ar
	}
	aC = cy
	aD = cz
as:
	eB = m.G1
	if eB == 0 {
		goto at
	}
	aE = aC
	aF = aD
	bu = bt
au:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(h == 6) != 0 {
		goto av
	}
aw:
	cE = aE
	aG = aF
	bv = bu
ax:
	eH = m.G1
	if eH != 0 {
		goto ay
	}
	aH = base.B2i32(D == 0)
az:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	aI = l
	bx = aH
	by = aG
	bz = C
aB:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(h == 7) != 0 {
		goto aC
	}
aD:
	bA = aI
	bB = bx
	bC = by
	bD = bz
n:
	eO = m.G1
	if eO == 0 {
		goto aE
	}
	aJ = bA
	cL = bB
	cM = bC
	aK = bD
	cN = D
	cO = bv
	cP = aB
aF:
	eQ = m.G1
	if eQ == 0 {
		goto aG
	}
	bF = aJ
	bG = cL
	cT = cM
	cU = c
aH:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(h == 8) != 0 {
		goto aI
	}
a:
	eV = m.G1
	if eV == 0 {
		goto aJ
	}
aK:
	m.StepsLeft = d
	return
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 36
	c0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	g = c1
	V = c2
	aL = c3
	c = c4
	bH = c5
	bI = c6
	bJ = c7
	bK = c9
	aM = c8
	goto p
b:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = v
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = t
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 36
	m.StepsLeft = d
	return
q:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	h = dg
	goto r
s:
	bL = m.G0
	bM = bL - 48
	m.G0 = bM
	aN = base.B2i32(aL != 6)
	b = bM
	bN = bL
	goto t
u:
	if aN == 0 {
		goto aL
	}
aM:
	bO = *(*int32)(unsafe.Add(a, uint32(g+8)))
	dl = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	bP = *(*int32)(unsafe.Add(a, uint32(dl)))
	bQ = bP & 2147418113
	H = bQ
	i = bO
	W = base.B2i32(bQ == 858980353)
	K = bP
	goto v
aL:
	dj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dk = *(*int32)(unsafe.Add(a, _consts[68]))
	if dj == dk {
		goto a
	}
	goto aM
w:
	if W != 0 {
		aJ = g
		cL = V
		cM = H
		aK = i
		cN = W
		cO = K
		cP = aM
		goto aF
	}
	dn = *(*int32)(unsafe.Add(a, uint32(i+8)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+12)))
	f = do
	I = base.B2i32(H == 572653569)
	goto x
y:
	if I != 0 {
		e = g
		ae = V
		b3 = H
		x = i
		af = K
		goto M
	}
	if H != 286326785 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bR = 12
	bS = *(*int32)(unsafe.Add(a, uint32(dq+bR)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bS+bR))))
	X = base.B2i32(dr&16 == 0)
	Y = bS
	goto z
A:
	if X != 0 {
		bX = X
		ab = Y
		aP = K
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i+12)))
	L = 2
	if c == 0 {
		z = L
		goto c
	}
	if c&3 != 0 {
		z = L
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT&31 != 26 {
		z = L
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if du != 2 {
		z = L
		goto c
	}
	if bT&65536 != 0 {
		z = L
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	z = dv
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	Z = b + 4
	aa = Y + 8
	aO = z
	goto B
C:
	bW = 1
	m.StepsLeft = d - 1
	Fn5351(m, Z, aa, bW)
	a = m.M
	d = m.StepsLeft
	dx = m.G1
	if dx == bW {
		n = g
		o = Z
		p = aa
		q = c
		r = i
		s = f
		t = aO
		u = I
		v = 0
		goto b
	}
	goto D
F:
	ac = bX
	goto G
H:
	if ac != 0 {
		aV = g
		aW = ac
		aX = ab
		aY = i
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	dA = base.B2i32(bY&16 == 0)
	if bY&16 == 0 {
		aV = g
		aW = dA
		aX = ab
		aY = i
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	N = 2
	if c == 0 {
		A = N
		goto d
	}
	if c&3 != 0 {
		A = N
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0&31 != 26 {
		A = N
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dB != 2 {
		A = N
		goto d
	}
	if b0&65536 != 0 {
		A = N
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	A = dC
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	ad = b + 4
	aR = A
	aS = aQ
	aT = bZ
	goto I
J:
	aU = 1
	m.StepsLeft = d - 1
	Fn5351(m, ad, f, aU)
	a = m.M
	d = m.StepsLeft
	dE = m.G1
	if dE == aU {
		n = ad
		o = aR
		p = aS
		q = c
		r = aT
		s = f
		t = aP
		u = I
		v = aU
		goto b
	}
	goto K
L:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&31 != 26 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dG != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 | 65536
	goto a
N:
	ag = b3
	goto O
P:
	if ag != 0 {
		l = e
		cy = ae
		cz = ag
		C = x
		D = f
		bt = af
		aB = I
		goto aq
	}
	ah = 2
	b4 = 0
	b5 = base.B2i32(c == b4) | base.B2i32(c&3 != b4)
	if b5 != 0 {
		O = ah
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&31 != 26 {
		O = ah
		goto g
	}
	if b6&65536 != 0 {
		O = ah
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dJ != 2 {
		O = ah
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	O = dK
g:
	if ae != 0 {
		goto aN
	}
	b7 = O
aO:
	dM = *(*int32)(unsafe.Add(a, uint32(e+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(dM+12)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b8+13))))
	ai = base.B2i32(dN&2 == 0)
	aj = b8
	B = b5
	j = b7
	goto Q
aN:
	dL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b7 = dL
	goto aO
R:
	if ai != 0 {
		cb = ai
		am = aj
		goto V
	}
	dP = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9
	ak = b + 4
	al = aj + 8
	goto S
T:
	ca = 1
	m.StepsLeft = d - 1
	Fn5351(m, ak, al, ca)
	a = m.M
	d = m.StepsLeft
	dR = m.G1
	if dR == ca {
		n = e
		o = ak
		p = al
		q = c
		r = x
		s = f
		t = B
		u = j
		v = 2
		goto b
	}
	goto U
W:
	an = cb
	goto X
Y:
	if an != 0 {
		a2 = an
		a3 = am
		a4 = x
		goto l
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	dU = base.B2i32(cc&2 == 0)
	if cc&2 == 0 {
		a2 = dU
		a3 = am
		a4 = x
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cd = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce
	ao = b + 4
	a0 = aZ
	a1 = cd
	goto Z
aa:
	cf = 1
	m.StepsLeft = d - 1
	Fn5351(m, ao, f, cf)
	a = m.M
	d = m.StepsLeft
	dW = m.G1
	if dW == cf {
		n = e
		o = ao
		p = a0
		q = c
		r = a1
		s = f
		t = B
		u = j
		v = 3
		goto b
	}
	goto ab
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cg+16)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if dY&2 == 0 {
		goto aP
	}
	ch = a5
aQ:
	a9 = 0
	ap = *(*int32)(unsafe.Add(a, uint32(ch-8)))
	if ap == a9 {
		P = a9
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	switch int32(uint32(d2)>>12)&15 - 2 {
	case 0:
		goto aR
	default:
		P = a9
	case 4:
		goto aS
	}
h:
	d4 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ci = 12
	cj = *(*int32)(unsafe.Add(a, uint32(d4+ci)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cj+ci))))
	aq = base.B2i32(d5&16 == 0)
	ar = cj
	J = P
	y = cg
	goto ad
aP:
	a6 = a5
aT:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6-8)))
	if a7 != 0 {
		goto aU
	}
aV:
	d0 = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	a8 = d0 & -4
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if d1&2 == 0 {
		a6 = a8
		goto aT
	}
	ch = a8
	goto aQ
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if dZ&61440 == 24576 {
		P = a7
		goto h
	}
	goto aV
aR:
	d3 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	P = d3
	goto h
aS:
	P = ap
	goto h
ae:
	if aq != 0 {
		co = aq
		cp = ar
		goto ai
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(y+16)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if d8&2 == 0 {
		goto aW
	}
	ck = ba
aX:
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(ck-8)))
	if at == as {
		Q = as
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(at)))
	switch int32(uint32(ec)>>12)&15 - 2 {
	case 0:
		goto aY
	default:
		Q = as
	case 4:
		goto aZ
	}
i:
	bf = Q
a0:
	cm = 8
	ee = *(*int32)(unsafe.Add(a, uint32(bf+cm)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+20)))
	e5 = *(*int64)(unsafe.Add(a, uint32(bf+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	au = b + 4
	av = ar + cm
	goto af
aW:
	bb = ba
a1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb-8)))
	if bc != 0 {
		goto a2
	}
a3:
	ea = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	bd = ea & -4
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if eb&2 == 0 {
		bb = bd
		goto a1
	}
	ck = bd
	goto aX
a2:
	d9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if d9&61440 == 24576 {
		Q = bc
		goto i
	}
	goto a3
aY:
	be = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if be == 0 {
		Q = as
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(be)))
	if ed&61440 == 24576 {
		goto a4
	}
	cl = 0
a5:
	Q = cl
	goto i
aZ:
	bf = at
	goto a0
a4:
	cl = be
	goto a5
ag:
	cn = 1
	m.StepsLeft = d - 1
	Fn5351(m, au, av, cn)
	a = m.M
	d = m.StepsLeft
	eh = m.G1
	if eh == cn {
		n = e
		o = au
		p = av
		q = c
		r = J
		s = y
		t = B
		u = j
		v = 4
		goto b
	}
	goto ah
aj:
	ej = *(*int32)(unsafe.Add(a, uint32(J+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	aw = base.B2i32(cq == 0)
	R = cq
	goto ak
al:
	if aw != 0 {
		bp = e
		bq = aw
		br = J
		bs = y
		goto m
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(R+4))))
	el = base.B2i32(cr&16 == 0)
	if cr&16 == 0 {
		bp = e
		bq = el
		br = J
		bs = y
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cs = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if em&2 == 0 {
		goto a6
	}
	ct = bg
a7:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(ct-8)))
	if az == ay {
		S = ay
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	switch int32(uint32(eq)>>12)&15 - 2 {
	case 0:
		goto a8
	default:
		S = ay
	case 4:
		goto a9
	}
j:
	bl = S
ba:
	es = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	et = *(*int32)(unsafe.Add(a, uint32(es+20)))
	cv = bl + 12
	e6 = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aA = b + 4
	bm = cv
	bn = ax
	bo = cs
	goto am
a6:
	bh = bg
bb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	if bi != 0 {
		goto bc
	}
bd:
	eo = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	bj = eo & -4
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if ep&2 == 0 {
		bh = bj
		goto bb
	}
	ct = bj
	goto a7
bc:
	en = *(*int32)(unsafe.Add(a, uint32(bi)))
	if en&61440 == 24576 {
		S = bi
		goto j
	}
	goto bd
a8:
	bk = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if bk == 0 {
		S = ay
		goto j
	}
	er = *(*int32)(unsafe.Add(a, uint32(bk)))
	if er&61440 == 24576 {
		goto be
	}
	cu = 0
bf:
	S = cu
	goto j
a9:
	bl = az
	goto ba
be:
	cu = bk
	goto bf
an:
	cw = 1
	m.StepsLeft = d - 1
	Fn5351(m, aA, R, cw)
	a = m.M
	d = m.StepsLeft
	ev = m.G1
	if ev == cw {
		n = aA
		o = bm
		p = R
		q = c
		r = bn
		s = bo
		t = B
		u = j
		v = 5
		goto b
	}
	goto ao
ap:
	if B != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if cx&31 != 26 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ex != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx | 65536
	goto a
ar:
	ez = *(*int32)(unsafe.Add(a, uint32(l+28)))
	cA = *(*int32)(unsafe.Add(a, uint32(ez+12)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cA+13))))
	aC = base.B2i32(eA&2 == 0)
	aD = cA
	goto as
at:
	if aC != 0 {
		cE = aC
		aG = aD
		bv = bt
		goto ax
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C+12)))
	T = 2
	if c == 0 {
		E = T
		goto e
	}
	if c&3 != 0 {
		E = T
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if cB&31 != 26 {
		E = T
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if eD != 2 {
		E = T
		goto e
	}
	if cB&65536 != 0 {
		E = T
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	E = eE
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC
	aE = b + 4
	aF = aD + 8
	bu = E
	goto au
av:
	cD = 1
	m.StepsLeft = d - 1
	Fn5351(m, aE, aF, cD)
	a = m.M
	d = m.StepsLeft
	eG = m.G1
	if eG == cD {
		n = l
		o = aE
		p = aF
		q = c
		r = C
		s = D
		t = bu
		u = aB
		v = 6
		goto b
	}
	goto aw
ay:
	aH = cE
	goto az
aA:
	if aH != 0 {
		bA = l
		bB = aH
		bC = aG
		bD = C
		goto n
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	eJ = base.B2i32(cF&2 == 0)
	if cF&2 == 0 {
		bA = l
		bB = eJ
		bC = aG
		bD = C
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cG = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	U = 2
	if c == 0 {
		F = U
		goto f
	}
	if c&3 != 0 {
		F = U
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if cH&31 != 26 {
		F = U
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if eK != 2 {
		F = U
		goto f
	}
	if cH&65536 != 0 {
		F = U
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	F = eL
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cI
	aI = b + 4
	bx = F
	by = bw
	bz = cG
	goto aB
aC:
	cJ = 1
	m.StepsLeft = d - 1
	Fn5351(m, aI, D, cJ)
	a = m.M
	d = m.StepsLeft
	eN = m.G1
	if eN == cJ {
		n = aI
		o = bx
		p = by
		q = c
		r = bz
		s = D
		t = bv
		u = aB
		v = 7
		goto b
	}
	goto aD
aE:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if cK&31 != 26 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if eP != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cK | 65536
	goto a
aG:
	eR = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	cQ = 12
	bE = *(*int32)(unsafe.Add(a, uint32(eR+cQ)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bE+cQ))))
	if eS&4 == 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	cS = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bF = b + cS
	bG = bE + 8
	cT = bE
	cU = cR
	goto aH
aI:
	cV = 1
	m.StepsLeft = d - 1
	Fn5351(m, bF, bG, cV)
	a = m.M
	d = m.StepsLeft
	eU = m.G1
	if eU == cV {
		n = bF
		o = bG
		p = cT
		q = cU
		r = aK
		s = cN
		t = cO
		u = cP
		v = 8
		goto b
	}
	goto a
aJ:
	m.G0 = b + 48
	goto aK
}
func Fn5550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, eG, eH, eI, eJ, eK, n, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, e, ac, A, cb, cc, cd, ce, cf, B, cg, eV, eW, eX, eY, eZ int32
	var e0, e1, S, e2, e3, ch, a5, h, e4, c, d, ci, cj, ck, T, e5 int32
	var cl, o, ad, e6, e7, cm, a6, C, e8, e9, cn, U, fa, fb, fc, fd int32
	var fe, r, ff, fg, fh, fi, fj, fk, fl, i, ae, D, co, a7, cp, a8 int32
	var fm, fn, fo, fp, fq, fr, fs, a9, ft, cq, ba, bb, af, fu, cr, bc int32
	var fv, fw, ag, fx, bd, fy, cs, ct, V, be, cu, ah, cv, ai, cw, cx int32
	var fz, cy, fA, bf, cz, bg, fB, fC, cA, fD, fE, fF, fG, cB, cC, cD int32
	var cE, fH, fI, fJ, fK, fL, fM, s, fN, fO, fP, fQ, fR, fS, aj, fT int32
	var W, fU, fV, fW, fX, fY, t, fZ, f0, f1, f2, f3, f4, f5, j, ak int32
	var E, cF, bh, cG, bi, f6, f7, f8, f9, ga, gb, gc, bj, gd, cH, bk int32
	var bl, al, ge, cI, bm, gf, gg, am, gh, bn, gi, cJ, cK, X, bo, cL int32
	var an, cM, ao, cN, cO, gj, cP, gk, bp, cQ, bq, gl, gm, cR, gn, gp int32
	var gq, gr, cS, cT, cU, cV, gs, gt, gu, gv, gw, gx, u, gy, gz, gA int32
	var cW, gB, gC, g, cX, gD, v, gE, br, cY, F, gF, cZ, ap, c0, aq int32
	var c1, gG, bs, c2, gH, ar, gI, Y, gJ, gK, gL, gM, gN, w, gO, gP int32
	var gQ, gR, gS, gT, gU, k, as, G, c3, bt, c4, bu, gV, gW, gX, gY int32
	var gZ, g0, g1, bv, g2, c5, bw, bx, at, g3, c6, by, g4, g5, au, g6 int32
	var bz, g7, c7, c8, Z, bA, c9, av, da, aw, db, dc, g8, dd, g9, bB int32
	var de, bC, ha, hb, df, hc, hd, he, hf, dg, dh, di, dj, hg, hh, hi int32
	var hj, hk, hl, x, hm, hn, ho, hp, hq, dk, hr, bD, dl, H, hs, dm int32
	var ax, dn, ay, do, ht, bE, dp, hu, dq, hv, bF, dr, I, hw, ds, az int32
	var dt, aA, du, hx, bG, dv, hy, dw, hz, bH, dx, J, hA, dy, aB, dz int32
	var aC, dA, hB, bI, dB, hC, bJ, hD, bK, dC, K, hE, dD, aD, dE, aE int32
	var dF, hF, bL, dG, hG, aF, hH, aa, hI, hJ, hK, hL, hM, y, hN, hO int32
	var hP, hQ, hR, hS, hT, l, aG, L, dH, bM, dI, bN, hU, hV, hW, hX int32
	var hY, hZ, h0, bO, h1, dJ, bP, bQ, aH, h2, dK, bR, h3, h4, aI, h5 int32
	var bS, h6, dL, dM, ab, bT, dN, aJ, dO, aK, dP, dQ, h7, dR, h8, bU int32
	var dS, bV, h9, ia, dT, ib, ic, id, ie, dU, dV, dW, dX, ig, ih, ii int32
	var ij, ik, il, z, im, in, io, ip, iq, dY, ir, bW, dZ, N, is, d0 int32
	var aL, d1, aM, d2, it, bX, d3, iu, d4, iv, bY, d5, O, iw, d6, aN int32
	var d7, aO, d8, ix, bZ, d9, iy, ea, iz, b0, eb, P, iA, ec, aP, ed int32
	var aQ, ee, iB, b1, ef, iC, eg, iD, eh, b2, b3, ei, aR, iE, ej, aS int32
	var ek, aT, el, iF, b4, em, iG, b5, en, Q, iH, eo, aU, ep, aV, eq int32
	var iI, b6, er, iJ, es, iK, b7, et, R, iL, eu, aW, ev, aX, ew, iM int32
	var b8, ex, iN, ey, iO, b9, ez, aY, iP, eA, aZ, eB, a0, eC, iQ, a1 int32
	var eD, eE, eF, f, iR, ca, iS, iT, a2, a3, a4, iU, iV, iW, iX, iY int32
	var iZ, p, i0, i1, i2 int32
	_, _, _, _ = fC, gm, hb, ia
	q = 0
	eG = m.G1
	if eG == 2 {
		goto s
	}
	e = l0
	ac = l1
	A = l2
	cb = q
	cc = q
	cd = q
	ce = q
	cf = q
	B = q
	cg = q
t:
	eV = m.G1
	if eV == 2 {
		goto u
	}
	S = q
v:
	e2 = m.G1
	if e2 == 0 {
		goto w
	}
	a5 = cb
	h = cf
x:
	e4 = m.G1
	if e4 == 0 {
		goto y
	}
	c = cd
	d = ce
	ci = cg
z:
	cj = a5
	ck = cc
	T = ci
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = m.G1
	if e5 == 0 {
		goto B
	}
	o = cj
	ad = ck
C:
	e6 = m.G1
	if e6 == 0 {
		goto D
	}
	C = ad
E:
	e8 = m.G1
	if e8 == 0 {
		goto F
	}
G:
	e9 = m.G1
	cn = 0
	if base.B2i32(e9 == cn)|base.B2i32(S == cn) != 0 {
		goto H
	}
I:
	fR = m.G1
	if fR == 0 {
		f = C
		goto a
	}
J:
	fS = m.G1
	if fS == 0 {
		goto K
	}
	aj = o
L:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(S == 1) != 0 {
		goto M
	}
N:
	gC = m.G1
	if gC == 0 {
		f = C
		goto a
	}
	g = aj
	cX = C
O:
	gD = m.G1
	if gD != 0 {
		goto P
	}
	v = g - 7
Q:
	gE = m.G1
	if gE == 0 {
		goto R
	}
	ar = g
S:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(S == 2) != 0 {
		goto T
	}
U:
	hq = m.G1
	if hq == 0 {
		f = v
		goto a
	}
	dk = ar
V:
	hr = m.G1
	if hr == 0 {
		goto W
	}
	dq = dk
X:
	hv = m.G1
	if hv == 0 {
		goto Y
	}
	dw = dq
Z:
	hz = m.G1
	if hz == 0 {
		goto aa
	}
	bJ = dw
ab:
	hD = m.G1
	if hD == 0 {
		goto ac
	}
	aF = bJ
ad:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(S == 3) != 0 {
		goto ae
	}
af:
	iq = m.G1
	if iq == 0 {
		f = v
		goto a
	}
	dY = aF
ag:
	ir = m.G1
	if ir == 0 {
		goto ah
	}
	d4 = dY
ai:
	iv = m.G1
	if iv == 0 {
		goto aj
	}
	ea = d4
ak:
	iz = m.G1
	if iz == 0 {
		goto al
	}
	eg = ea
am:
	iD = m.G1
	if iD == 0 {
		goto an
	}
	es = eg
ao:
	iK = m.G1
	if iK == 0 {
		goto ap
	}
	ey = es
aq:
	iO = m.G1
	if iO == 0 {
		goto ar
	}
	eF = v
as:
	f = eF
a:
	iR = m.G1
	if iR == 0 {
		goto at
	}
h:
	iT = m.G1
	if iT == 0 {
		goto au
	}
av:
	m.StepsLeft = b
	return
s:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 40
	eK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(n)))
	eM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(n)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eT = *(*int32)(unsafe.Add(a, uint32(n)+36))
	eU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = eL
	ac = eU
	A = eM
	cb = eO
	cc = eP
	cd = eQ
	ce = eR
	cf = eS
	B = eN
	cg = eT
	goto t
b:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = a4
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = T
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 40
	m.StepsLeft = b
	return
u:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	S = e1
	goto v
w:
	e3 = m.G0
	ch = e3 + -64
	m.G0 = ch
	a5 = base.B2i32(A == 0)
	h = ch
	goto x
y:
	if a5 != 0 {
		goto h
	}
	c = e + 4
	d = e + 8
	ci = 0
	goto z
B:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ac+T))))
	o = cl
	ad = base.B2i32(uint32(cl) < 7)
	goto C
D:
	if ad != 0 {
		a6 = ad
		goto i
	}
	e7 = base.B2i32(126 < uint32(o))
	if 126 < uint32(o) {
		a6 = e7
		goto i
	}
	cm = base.B2i32(17 < uint32((o-14)&255))
	if 17 < uint32((o-14)&255) {
		g = o
		cX = cm
		goto O
	}
	a6 = cm
i:
	C = a6
	goto E
F:
	if B != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	goto G
H:
	U = 0
	fa = m.G1
	if fa == 2 {
		goto aw
	}
	i = e
	ae = 16868943
	D = h
	co = U
	a7 = U
	cp = U
	a8 = U
ax:
	fm = m.G1
	if fm == 2 {
		goto ay
	}
	a9 = U
az:
	ft = m.G1
	if ft == 0 {
		goto aA
	}
	bb = co
	af = cp
aB:
	fu = m.G1
	cr = 0
	if base.B2i32(fu == cr)|base.B2i32(a9 == cr) != 0 {
		goto aC
	}
	ag = bb
aD:
	fx = m.G1
	if fx != 0 {
		goto aE
	}
	bd = base.B2i32(ag < 0)
aF:
	fy = m.G1
	if fy == 0 {
		goto aG
	}
	bf = ag
	cz = bd
	bg = a8
aH:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(a9 == 1) != 0 {
		goto aI
	}
aJ:
	fE = m.G1
	if fE == 0 {
		goto aK
	}
d:
	fG = m.G1
	if fG == 0 {
		goto aL
	}
j:
	fQ = m.G1
	if fQ == 1 {
		a2 = o
		a3 = C
		a4 = 0
		goto b
	}
	goto I
aw:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 28
	fe = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(r)))
	fg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(r)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = ff
	ae = fl
	D = fg
	co = fh
	a7 = fi
	cp = fj
	a8 = fk
	goto ax
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cE
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = cD
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 28
	goto j
ay:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	a9 = fs
	goto az
aA:
	cq = m.G0
	ba = cq - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = D
	bb = cq
	af = ba
	goto aB
aC:
	bc = 0
	m.StepsLeft = b - 1
	fv = Fn6024(m, bc, bc, ae, D)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		cB = bb
		cC = a7
		cD = a8
		cE = bc
		goto k
	}
	ag = fv
	goto aD
aE:
	bd = a7
	goto aF
aG:
	if bd != 0 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	ct = ag + 1
	V = cs + ct
	be = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(be) < uint32(V) {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = D
	fA = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bf = cs + fA
	cz = V
	bg = ct
	goto aH
aM:
	if be == 0 {
		goto aO
	}
	ah = be
aP:
	if uint32(ah) < uint32(V) {
		goto aQ
	}
	cw = ah
aR:
	cx = i + 8
	fz = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.StepsLeft = b - 1
	cy = Fn6055(m, fz, cw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	if cy == 0 {
		goto d
	}
	goto aN
aO:
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(i+4))) = cu
	ah = cu
	goto aP
aQ:
	cv = ah
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = cv << 1
	if uint32(ai) < uint32(V) {
		cv = ai
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = ai
	cw = ai
	goto aR
aI:
	m.StepsLeft = b - 1
	fC = Fn6024(m, bf, bg, ae, D)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fD = m.G1
	if fD == cA {
		cB = bf
		cC = cz
		cD = bg
		cE = cA
		goto k
	}
	goto aJ
aK:
	fF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fF - 1
	goto d
aL:
	m.G0 = af + 16
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	aj = h + 16
	goto L
M:
	W = 0
	fU = m.G1
	if fU == 2 {
		goto aT
	}
	j = e
	ak = 16868929
	E = aj
	cF = W
	bh = W
	cG = W
	bi = W
aU:
	f6 = m.G1
	if f6 == 2 {
		goto aV
	}
	bj = W
aW:
	gd = m.G1
	if gd == 0 {
		goto aX
	}
	bl = cF
	al = cG
aY:
	ge = m.G1
	cI = 0
	if base.B2i32(ge == cI)|base.B2i32(bj == cI) != 0 {
		goto aZ
	}
	am = bl
a0:
	gh = m.G1
	if gh != 0 {
		goto a1
	}
	bn = base.B2i32(am < 0)
a2:
	gi = m.G1
	if gi == 0 {
		goto a3
	}
	bp = am
	cQ = bn
	bq = bi
a4:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bj == 1) != 0 {
		goto a5
	}
a6:
	gp = m.G1
	if gp == 0 {
		goto a7
	}
e:
	gr = m.G1
	if gr == 0 {
		goto a8
	}
l:
	cW = 1
	gB = m.G1
	if gB == cW {
		a2 = aj
		a3 = C
		a4 = cW
		goto b
	}
	goto N
aT:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 28
	fY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = fZ
	ak = f5
	E = f0
	cF = f1
	bh = f2
	cG = f3
	bi = f4
	goto aU
m:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = cV
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cT
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = cU
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 28
	goto l
aV:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bj = gc
	goto aW
aX:
	cH = m.G0
	bk = cH - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = E
	bl = cH
	al = bk
	goto aY
aZ:
	bm = 0
	m.StepsLeft = b - 1
	gf = Fn6024(m, bm, bm, ak, E)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		cS = bl
		cT = bh
		cU = bi
		cV = bm
		goto m
	}
	am = gf
	goto a0
a1:
	bn = bh
	goto a2
a3:
	if bn != 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	cK = am + 1
	X = cJ + cK
	bo = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if uint32(bo) < uint32(X) {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = E
	gk = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bp = cJ + gk
	cQ = X
	bq = cK
	goto a4
a9:
	if bo == 0 {
		goto bb
	}
	an = bo
bc:
	if uint32(an) < uint32(X) {
		goto bd
	}
	cN = an
be:
	cO = j + 8
	gj = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.StepsLeft = b - 1
	cP = Fn6055(m, gj, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if cP == 0 {
		goto e
	}
	goto ba
bb:
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(j+4))) = cL
	an = cL
	goto bc
bd:
	cM = an
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = cM << 1
	if uint32(ao) < uint32(X) {
		cM = ao
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ao
	cN = ao
	goto be
a5:
	m.StepsLeft = b - 1
	gm = Fn6024(m, bp, bq, ak, E)
	a = m.M
	b = m.StepsLeft
	cR = 1
	gn = m.G1
	if gn == cR {
		cS = bp
		cT = cQ
		cU = bq
		cV = cR
		goto m
	}
	goto a6
a7:
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = gq - 1
	goto e
a8:
	m.G0 = al + 16
	goto l
P:
	v = cX
	goto Q
R:
	switch v {
	case 0:
	case 1:
		dk = g
		goto V
	case 2:
		dq = g
		goto X
	case 3:
		dw = g
		goto Z
	case 4:
		bJ = g
		goto ab
	case 5:
		dY = g
		goto ag
	case 6:
		d4 = g
		goto ai
	default:
		ey = g
		goto aq
	case 27:
		ea = g
		goto ak
	case 28:
		eg = g
		goto am
	case 85:
		es = g
		goto ao
	}
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+32)) = g
		ar = h + 32
		goto S
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	F = cY + 2
	if uint32(F) <= uint32(br) {
		goto bg
	}
	if br == 0 {
		goto bh
	}
	ap = br
bi:
	if uint32(ap) < uint32(F) {
		goto bj
	}
	c1 = ap
bk:
	gG = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bs = Fn6055(m, gG, c1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs == 0 {
		f = F
		goto a
	}
	c2 = bs
bl:
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	gH = 24924
	*(*uint16)(unsafe.Add(a, uint32(c2+cY))) = uint16(gH)
	f = F
	goto a
bg:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	c2 = gF
	goto bl
bh:
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	ap = cZ
	goto bi
bj:
	c0 = ap
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = c0 << 1
	if uint32(aq) < uint32(F) {
		c0 = aq
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	c1 = aq
	goto bk
T:
	Y = 0
	gJ = m.G1
	if gJ == 2 {
		goto bn
	}
	k = e
	as = 16868929
	G = ar
	c3 = Y
	bt = Y
	c4 = Y
	bu = Y
bo:
	gV = m.G1
	if gV == 2 {
		goto bp
	}
	bv = Y
bq:
	g2 = m.G1
	if g2 == 0 {
		goto br
	}
	bx = c3
	at = c4
bs:
	g3 = m.G1
	c6 = 0
	if base.B2i32(g3 == c6)|base.B2i32(bv == c6) != 0 {
		goto bt
	}
	au = bx
bu:
	g6 = m.G1
	if g6 != 0 {
		goto bv
	}
	bz = base.B2i32(au < 0)
bw:
	g7 = m.G1
	if g7 == 0 {
		goto bx
	}
	bB = au
	de = bz
	bC = bu
by:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(bv == 1) != 0 {
		goto bz
	}
bA:
	hd = m.G1
	if hd == 0 {
		goto bB
	}
f:
	hf = m.G1
	if hf == 0 {
		goto bC
	}
n:
	hp = m.G1
	if hp == 1 {
		a2 = ar
		a3 = v
		a4 = 2
		goto b
	}
	goto U
bn:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 28
	gN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(w)))
	gP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(w)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = gO
	as = gU
	G = gP
	c3 = gQ
	bt = gR
	c4 = gS
	bu = gT
	goto bo
o:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = dj
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = di
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 28
	goto n
bp:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bv = g1
	goto bq
br:
	c5 = m.G0
	bw = c5 - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = G
	bx = c5
	at = bw
	goto bs
bt:
	by = 0
	m.StepsLeft = b - 1
	g4 = Fn6024(m, by, by, as, G)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		dg = bx
		dh = bt
		di = bu
		dj = by
		goto o
	}
	au = g4
	goto bu
bv:
	bz = bt
	goto bw
bx:
	if bz != 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	c8 = au + 1
	Z = c7 + c8
	bA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if uint32(bA) < uint32(Z) {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = G
	g9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	bB = c7 + g9
	de = Z
	bC = c8
	goto by
bD:
	if bA == 0 {
		goto bF
	}
	av = bA
bG:
	if uint32(av) < uint32(Z) {
		goto bH
	}
	db = av
bI:
	dc = k + 8
	g8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.StepsLeft = b - 1
	dd = Fn6055(m, g8, db)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	if dd == 0 {
		goto f
	}
	goto bE
bF:
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(k+4))) = c9
	av = c9
	goto bG
bH:
	da = av
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = da << 1
	if uint32(aw) < uint32(Z) {
		da = aw
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aw
	db = aw
	goto bI
bz:
	m.StepsLeft = b - 1
	hb = Fn6024(m, bB, bC, as, G)
	a = m.M
	b = m.StepsLeft
	df = 1
	hc = m.G1
	if hc == df {
		dg = bB
		dh = de
		di = bC
		dj = df
		goto o
	}
	goto bA
bB:
	he = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = he - 1
	goto f
bC:
	m.G0 = at + 16
	goto n
W:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	H = dl + 2
	if uint32(H) <= uint32(bD) {
		goto bK
	}
	if bD == 0 {
		goto bL
	}
	ax = bD
bM:
	if uint32(ax) < uint32(H) {
		goto bN
	}
	do = ax
bO:
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bE = Fn6055(m, ht, do)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE == 0 {
		f = H
		goto a
	}
	dp = bE
bP:
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	hu = 25180
	*(*uint16)(unsafe.Add(a, uint32(dp+dl))) = uint16(hu)
	f = H
	goto a
bK:
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = hs
	goto bP
bL:
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	ax = dm
	goto bM
bN:
	dn = ax
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = dn << 1
	if uint32(ay) < uint32(H) {
		dn = ay
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	do = ay
	goto bO
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	I = dr + 2
	if uint32(I) <= uint32(bF) {
		goto bR
	}
	if bF == 0 {
		goto bS
	}
	az = bF
bT:
	if uint32(az) < uint32(I) {
		goto bU
	}
	du = az
bV:
	hx = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bG = Fn6055(m, hx, du)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		f = I
		goto a
	}
	dv = bG
bW:
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	hy = 29788
	*(*uint16)(unsafe.Add(a, uint32(dv+dr))) = uint16(hy)
	f = I
	goto a
bR:
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	dv = hw
	goto bW
bS:
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	az = ds
	goto bT
bU:
	dt = az
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = dt << 1
	if uint32(aA) < uint32(I) {
		dt = aA
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	du = aA
	goto bV
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	J = dx + 2
	if uint32(J) <= uint32(bH) {
		goto bY
	}
	if bH == 0 {
		goto bZ
	}
	aB = bH
b0:
	if uint32(aB) < uint32(J) {
		goto b1
	}
	dA = aB
b2:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bI = Fn6055(m, hB, dA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI == 0 {
		f = J
		goto a
	}
	dB = bI
b3:
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	hC = 28252
	*(*uint16)(unsafe.Add(a, uint32(dB+dx))) = uint16(hC)
	f = J
	goto a
bY:
	hA = *(*int32)(unsafe.Add(a, uint32(d)))
	dB = hA
	goto b3
bZ:
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	aB = dy
	goto b0
b1:
	dz = aB
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = dz << 1
	if uint32(aC) < uint32(J) {
		dz = aC
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	dA = aC
	goto b2
ac:
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+48)) = bJ
		aF = h + 48
		goto ad
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	K = dC + 2
	if uint32(K) <= uint32(bK) {
		goto b5
	}
	if bK == 0 {
		goto b6
	}
	aD = bK
b7:
	if uint32(aD) < uint32(K) {
		goto b8
	}
	dF = aD
b9:
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bL = Fn6055(m, hF, dF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL == 0 {
		f = K
		goto a
	}
	dG = bL
ca:
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	hG = 30300
	*(*uint16)(unsafe.Add(a, uint32(dG+dC))) = uint16(hG)
	f = K
	goto a
b5:
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	dG = hE
	goto ca
b6:
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	aD = dD
	goto b7
b8:
	dE = aD
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = dE << 1
	if uint32(aE) < uint32(K) {
		dE = aE
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	dF = aE
	goto b9
ae:
	aa = 0
	hI = m.G1
	if hI == 2 {
		goto cc
	}
	l = e
	aG = 16868929
	L = aF
	dH = aa
	bM = aa
	dI = aa
	bN = aa
cd:
	hU = m.G1
	if hU == 2 {
		goto ce
	}
	bO = aa
cf:
	h1 = m.G1
	if h1 == 0 {
		goto cg
	}
	bQ = dH
	aH = dI
ch:
	h2 = m.G1
	dK = 0
	if base.B2i32(h2 == dK)|base.B2i32(bO == dK) != 0 {
		goto ci
	}
	aI = bQ
cj:
	h5 = m.G1
	if h5 != 0 {
		goto ck
	}
	bS = base.B2i32(aI < 0)
cl:
	h6 = m.G1
	if h6 == 0 {
		goto cm
	}
	bU = aI
	dS = bS
	bV = bN
cn:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(bO == 1) != 0 {
		goto co
	}
cp:
	ic = m.G1
	if ic == 0 {
		goto cq
	}
g:
	ie = m.G1
	if ie == 0 {
		goto cr
	}
p:
	ip = m.G1
	if ip == 1 {
		a2 = aF
		a3 = v
		a4 = 3
		goto b
	}
	goto af
cc:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 28
	hM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(y)))
	hO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	hS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = hN
	aG = hT
	L = hO
	dH = hP
	bM = hQ
	dI = hR
	bN = hS
	goto cd
q:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = dX
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = dW
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 28
	goto p
ce:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bO = h0
	goto cf
cg:
	dJ = m.G0
	bP = dJ - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = L
	bQ = dJ
	aH = bP
	goto ch
ci:
	bR = 0
	m.StepsLeft = b - 1
	h3 = Fn6024(m, bR, bR, aG, L)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		dU = bQ
		dV = bM
		dW = bN
		dX = bR
		goto q
	}
	aI = h3
	goto cj
ck:
	bS = bM
	goto cl
cm:
	if bS != 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	dM = aI + 1
	ab = dL + dM
	bT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(bT) < uint32(ab) {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = L
	h8 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bU = dL + h8
	dS = ab
	bV = dM
	goto cn
cs:
	if bT == 0 {
		goto cu
	}
	aJ = bT
cv:
	if uint32(aJ) < uint32(ab) {
		goto cw
	}
	dP = aJ
cx:
	dQ = l + 8
	h7 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.StepsLeft = b - 1
	dR = Fn6055(m, h7, dP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	if dR == 0 {
		goto g
	}
	goto ct
cu:
	dN = 1
	*(*int32)(unsafe.Add(a, uint32(l+4))) = dN
	aJ = dN
	goto cv
cw:
	dO = aJ
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = dO << 1
	if uint32(aK) < uint32(ab) {
		dO = aK
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = aK
	dP = aK
	goto cx
co:
	m.StepsLeft = b - 1
	ia = Fn6024(m, bU, bV, aG, L)
	a = m.M
	b = m.StepsLeft
	dT = 1
	ib = m.G1
	if ib == dT {
		dU = bU
		dV = dS
		dW = bV
		dX = dT
		goto q
	}
	goto cp
cq:
	id = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = id - 1
	goto g
cr:
	m.G0 = aH + 16
	goto p
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	N = dZ + 2
	if uint32(N) <= uint32(bW) {
		goto cz
	}
	if bW == 0 {
		goto cA
	}
	aL = bW
cB:
	if uint32(aL) < uint32(N) {
		goto cC
	}
	d2 = aL
cD:
	it = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bX = Fn6055(m, it, d2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX == 0 {
		f = N
		goto a
	}
	d3 = bX
cE:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	iu = 26204
	*(*uint16)(unsafe.Add(a, uint32(d3+dZ))) = uint16(iu)
	f = N
	goto a
cz:
	is = *(*int32)(unsafe.Add(a, uint32(d)))
	d3 = is
	goto cE
cA:
	d0 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	aL = d0
	goto cB
cC:
	d1 = aL
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = d1 << 1
	if uint32(aM) < uint32(N) {
		d1 = aM
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	d2 = aM
	goto cD
aj:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	O = d5 + 2
	if uint32(O) <= uint32(bY) {
		goto cG
	}
	if bY == 0 {
		goto cH
	}
	aN = bY
cI:
	if uint32(aN) < uint32(O) {
		goto cJ
	}
	d8 = aN
cK:
	ix = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bZ = Fn6055(m, ix, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		f = O
		goto a
	}
	d9 = bZ
cL:
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	iy = 29276
	*(*uint16)(unsafe.Add(a, uint32(d9+d5))) = uint16(iy)
	f = O
	goto a
cG:
	iw = *(*int32)(unsafe.Add(a, uint32(d)))
	d9 = iw
	goto cL
cH:
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	aN = d6
	goto cI
cJ:
	d7 = aN
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = d7 << 1
	if uint32(aO) < uint32(O) {
		d7 = aO
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	d8 = aO
	goto cK
al:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	P = eb + 2
	if uint32(P) <= uint32(b0) {
		goto cN
	}
	if b0 == 0 {
		goto cO
	}
	aP = b0
cP:
	if uint32(aP) < uint32(P) {
		goto cQ
	}
	ee = aP
cR:
	iB = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	b1 = Fn6055(m, iB, ee)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 == 0 {
		f = P
		goto a
	}
	ef = b1
cS:
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	iC = 8796
	*(*uint16)(unsafe.Add(a, uint32(ef+eb))) = uint16(iC)
	f = P
	goto a
cN:
	iA = *(*int32)(unsafe.Add(a, uint32(d)))
	ef = iA
	goto cS
cO:
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	aP = ec
	goto cP
cQ:
	ed = aP
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = ed << 1
	if uint32(aQ) < uint32(P) {
		ed = aQ
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	ee = aQ
	goto cR
an:
	if B != 0 {
		goto c
	}
	eh = T + 1
	if uint32(A) <= uint32(eh) {
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+eh))))
	if b2 == 36 {
		goto r
	}
	if b2 == 123 {
		goto r
	}
	if b2 != 64 {
		goto c
	}
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = ei + 1
	if uint32(aR) <= uint32(b3) {
		goto cU
	}
	if b3 == 0 {
		goto cV
	}
	aS = b3
cW:
	if uint32(aS) < uint32(aR) {
		goto cX
	}
	el = aS
cY:
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	b4 = Fn6055(m, iF, el)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 == 0 {
		goto c
	}
	em = b4
cZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	iG = 92
	*(*uint8)(unsafe.Add(a, uint32(em+ei))) = uint8(iG)
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = en + 1
	if uint32(Q) <= uint32(b5) {
		goto c0
	}
	if b5 == 0 {
		goto c1
	}
	aU = b5
c2:
	if uint32(aU) < uint32(Q) {
		goto c3
	}
	eq = aU
c4:
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	b6 = Fn6055(m, iI, eq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 == 0 {
		f = Q
		goto a
	}
	er = b6
c5:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	iJ = 35
	*(*uint8)(unsafe.Add(a, uint32(er+en))) = uint8(iJ)
	f = Q
	goto a
cU:
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	em = iE
	goto cZ
cV:
	ej = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	aS = ej
	goto cW
cX:
	ek = aS
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = ek << 1
	if uint32(aT) < uint32(aR) {
		ek = aT
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	el = aT
	goto cY
c0:
	iH = *(*int32)(unsafe.Add(a, uint32(d)))
	er = iH
	goto c5
c1:
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eo
	aU = eo
	goto c2
c3:
	ep = aU
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = ep << 1
	if uint32(aV) < uint32(Q) {
		ep = aV
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	eq = aV
	goto c4
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	R = et + 2
	if uint32(R) <= uint32(b7) {
		goto c8
	}
	if b7 == 0 {
		goto c9
	}
	aW = b7
da:
	if uint32(aW) < uint32(R) {
		goto db
	}
	ew = aW
dc:
	iM = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	b8 = Fn6055(m, iM, ew)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 == 0 {
		f = R
		goto a
	}
	ex = b8
dd:
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	iN = 23644
	*(*uint16)(unsafe.Add(a, uint32(ex+et))) = uint16(iN)
	f = R
	goto a
c8:
	iL = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = iL
	goto dd
c9:
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	aW = eu
	goto da
db:
	ev = aW
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = ev << 1
	if uint32(aX) < uint32(R) {
		ev = aX
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	ew = aX
	goto dc
ar:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = ez + 1
	if uint32(aY) <= uint32(b9) {
		goto df
	}
	if b9 == 0 {
		goto dg
	}
	aZ = b9
dh:
	if uint32(aZ) < uint32(aY) {
		goto di
	}
	eC = aZ
dj:
	iQ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	a1 = Fn6055(m, iQ, eC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 == 0 {
		f = a1
		goto a
	}
	eD = a1
dk:
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	eE = eD + ez
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(ey)
	eF = eE
	goto as
df:
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	eD = iP
	goto dk
dg:
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	aZ = eA
	goto dh
di:
	eB = aZ
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = eB << 1
	if uint32(a0) < uint32(aY) {
		eB = a0
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	eC = a0
	goto dj
at:
	ca = T + 1
	iS = base.B2i32(ca != A)
	if ca != A {
		cj = iS
		ck = f
		T = ca
		goto A
	}
	goto h
au:
	m.G0 = h - -64
	goto av
}
func Fn5601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, gg, gh, gi, gj, gk, i, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, aw, d, f, c, g, dQ, bC, bD, bE int32
	var bF, dR, bG, bH, X, H, C, gC, gD, gE, gF, gG, gH, gI, h, gJ int32
	var gK, dS, bI, e, gL, gM, bJ, gN, dT, aa, ab, dU, dV, L, ao, ap int32
	var dW, gO, cD, bK, dX, gP, bL, bM, bN, D, gQ, ac, gR, dY, gS, gT int32
	var gU, gV, gW, gX, gY, dZ, gZ, d0, d1, g0, g1, d2, g2, g3, d3, g4 int32
	var g5, d4, d5, g6, g7, g8, cE, g9, d6, ha, hb, hc, hd, he, hf, hg int32
	var aN, hh, aO, hi, d7, cF, bO, cG, hj, d8, d9, R, ad, ea, cH, bP int32
	var hk, hl, bQ, bR, aq, hm, hn, ho, hp, hq, hr, hs, ht, eb, hu, ec int32
	var ed, hv, hw, ee, hx, hy, ef, hz, hA, eg, eh, hB, hC, hD, cI, hE int32
	var ei, hF, hG, hH, hI, hJ, hK, hL, aP, ej, hM, aQ, hN, ek, el, em int32
	var en, eo, ep, aR, bS, bT, hO, hP, bU, aS, hQ, hR, hS, cJ, hT, eq int32
	var er, cK, es, et, hU, eu, bV, ax, ae, ay, az, hV, ev, cL, hW, aA int32
	var ew, ex, cM, cN, cO, ey, ez, hX, eA, eB, eC, cP, bW, cQ, af, hY int32
	var eD, ag, ar, as, eE, I, at, cR, eF, hZ, cS, bX, eG, h0, eH, aT int32
	var aU, aB, h1, h2, eI, ah, bY, h3, cT, h4, eJ, cU, cV, h5, h6, h7 int32
	var eK, h8, h9, eL, cW, bZ, cX, ia, cY, aV, aW, ib, b0, eM, cZ, c0 int32
	var ic, aC, eN, c1, c2, c3, c4, E, c5, id, eO, c6, eP, eQ, N, O int32
	var P, S, eR, c7, J, aX, aY, eS, ie, c8, b1, eT, ig, eU, aZ, b2 int32
	var K, ih, ii, eV, ij, b3, b4, ik, il, im, au, in, eW, io, ai, b5 int32
	var Y, ip, iq, ir, is, b6, b7, it, iu, iv, eX, iw, ix, eY, a0, b8 int32
	var iy, eZ, e0, aD, aj, e1, c9, da, iz, iA, iB, b9, ca, cb, cc, iC int32
	var iD, iE, a1, iF, e2, e3, e4, e5, e6, e7, a2, cd, ce, iG, iH, cf int32
	var a3, iI, iJ, iK, db, iL, dc, dd, de, df, dg, iM, e8, iN, iO, iP int32
	var iQ, iR, iS, iT, e9, iU, iV, iW, iX, iY, iZ, i0, fa, i1, i2, aE int32
	var dh, i3, fb, i4, i5, i6, i7, i8, i9, ja, jb, fc, jc, jd, je, jf int32
	var jg, jh, ji, fd, di, dj, fe, ff, jj, fg, dk, a4, av, a5, a6, jk int32
	var fh, dl, jl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, jm, fi int32
	var jn, jo, jp, jq, jr, js, jt, fj, ju, jv, jw, jx, jy, jz, jA, fk int32
	var jB, jC, aF, dx, jD, fl, jE, jF, jG, jH, jI, jJ, jK, jL, fm, jM int32
	var jN, jO, jP, jQ, jR, jS, cg, fn, fo, fp, fq, fr, T, fs, ft, U int32
	var fu, jT, fv, V, W, Z, fw, fx, F, aG, aH, fy, jU, dy, ch, fz int32
	var jV, ci, cj, dz, Q, jW, jX, ck, cl, jY, jZ, j0, ak, j1, cm, j2 int32
	var fA, j3, al, cn, am, j4, fB, j5, co, cp, j6, j7, j8, fC, j9, ka int32
	var fD, a7, cq, kb, fE, fF, aI, an, fG, dA, dB, kc, kd, ke, cr, cs int32
	var ct, cu, kf, kg, kh, a8, ki, fH, fI, fJ, fK, fL, fM, a9, cv, cw int32
	var kj, kk, cx, ba, kl, km, kn, dC, ko, bb, fN, dD, dE, dF, kp, fO int32
	var fP, cy, dG, dH, dI, dJ, kq, dK, dL, cz, dM, dN, kr, fQ, dO, cA int32
	var aJ, cB, cC, ks, fR, fS, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, kt, fT, bn, bo, bp, bq, br, bs, bt, bu, bv, aK, bw, aL, bx int32
	var by, bz, bA, bB, ku, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, kv, gb, kw, kx, ky, kz, kA, kB, kC, gc int32
	var kD, kE, kF, kG, kH, kI, kJ, gd, kK, kL, aM, dP, kM, ge, kN, kO int32
	var kP, kQ, kR, kS, kT, kU, gf, kV, kW, kX, kY, kZ, k0, k1, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, k2 int32
	var k3, k4, k5, k6, k7, j, k8, k9, la int32
	_, _, _ = i4, jE, kN
	G = 0
	gg = m.G1
	if gg == 2 {
		goto r
	}
	aw = l0
	d = l1
	f = l2
	c = l3
	g = l4
	dQ = G
	bC = G
	bD = G
	bE = G
	bF = G
	dR = G
	bG = G
	bH = G
	X = G
	H = G
	C = G
s:
	gC = m.G1
	if gC == 2 {
		goto t
	}
	h = G
u:
	gJ = m.G1
	if gJ == 0 {
		goto v
	}
	bI = dQ
	e = dR
w:
	gL = m.G1
	if gL == 0 {
		goto x
	}
	bJ = bI
y:
	gN = m.G1
	if gN == 0 {
		goto z
	}
	dT = bC
	aa = bG
	ab = bH
A:
	dU = aw
	dV = bJ
	L = dT
	ao = bD
	ap = bE
	dW = bF
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = m.G1
	if gO == 0 {
		goto C
	}
	bM = dU
	bN = dV
	D = dW
D:
	gQ = m.G1
	if gQ == 0 {
		goto E
	}
	ac = bM
F:
	gR = m.G1
	dY = 0
	if base.B2i32(gR == dY)|base.B2i32(h == dY) != 0 {
		goto G
	}
	aO = ac
H:
	hi = m.G1
	if hi == 0 {
		goto I
	}
	bO = aO
	cG = bN
J:
	hj = m.G1
	if hj == 0 {
		goto K
	}
	d8 = bO
	d9 = cG
L:
	R = d8
	ad = d9
	ea = L
	cH = ao
	bP = ap
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = m.G1
	if hk == 0 {
		goto N
	}
	bQ = ad
	bR = ea
	aq = cH
O:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	aQ = bP
Q:
	hN = m.G1
	if hN == 0 {
		goto R
	}
	em = R
	en = aq
S:
	eo = em
	ep = bQ
	aR = bR
	bS = en
	bT = aQ
T:
	hO = m.G1
	if hO == 0 {
		goto U
	}
	bU = eo
	aS = ep
V:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(h == 2) != 0 {
		goto W
	}
	cJ = bU
X:
	hT = m.G1
	if hT == 0 {
		bV = cJ
		ax = aS
		ae = aR
		ay = bS
		az = bT
		goto f
	}
	eq = cJ
	er = aS
	cK = aR
	es = bS
	et = bT
Y:
	hU = m.G1
	if hU != 0 {
		goto Z
	}
	eu = cK + 1
aa:
	bV = eq
	ax = er
	ae = eu
	ay = es
	az = et
f:
	hV = m.G1
	if hV == 0 {
		goto ab
	}
	cL = bV
ac:
	hW = m.G1
	if hW == 0 {
		bc = cL
		bd = ax
		be = ae
		bf = ay
		bg = az
		bh = D
		bi = aa
		bj = ab
		bk = X
		bl = H
		bm = C
		goto d
	}
	aA = cL
	ew = ax
	ex = ae
	cM = ay
	cN = az
	cO = D
	ey = aa
	ez = ab
ad:
	hX = m.G1
	if hX == 0 {
		goto ae
	}
	cP = ew
	bW = ex
	cQ = ey
	af = ez
af:
	hY = m.G1
	if hY == 0 {
		goto ag
	}
	eD = bW
	ag = cN
	ar = cQ
	as = X
ah:
	eE = aA
	I = cP
	at = eD
	cR = cM
	eF = cO
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = m.G1
	if hZ == 0 {
		goto aj
	}
	aT = eE
	aU = cR
	aB = eF
ak:
	h1 = m.G1
	if h1 == 0 {
		goto al
	}
	ah = aT
	bY = aU
am:
	h3 = m.G1
	if h3 == 0 {
		goto an
	}
	cU = ah
	cV = bY
ao:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(h == 3) != 0 {
		goto ap
	}
	eK = cU
aq:
	h8 = m.G1
	if h8 == 0 {
		goto ar
	}
	eL = I
as:
	cW = eK
	bZ = eL
	cX = cV
i:
	ia = m.G1
	if ia == 0 {
		goto at
	}
au:
	cY = cW
	aV = bZ
	aW = cX
j:
	ib = m.G1
	if ib == 0 {
		goto av
	}
	cZ = cY
	c0 = at
aw:
	ic = m.G1
	if ic == 0 {
		bc = cZ
		bd = aV
		be = c0
		bf = aW
		bg = ag
		bh = aB
		bi = ar
		bj = af
		bk = as
		bl = H
		bm = C
		goto d
	}
	aC = cZ
	eN = aV
	c1 = c0
	c2 = aW
	c3 = ag
	c4 = aB
	E = ar
	c5 = as
ax:
	id = m.G1
	if id == 0 {
		goto ay
	}
	eP = eN
	eQ = c1
	N = af
	O = c5
	P = H
	S = C
az:
	eR = aC
	c7 = eP
	J = eQ
	aX = c2
	aY = c3
	eS = c4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = m.G1
	if ie == 0 {
		goto aB
	}
	aZ = eR
	b2 = c7
	K = eS
aC:
	ih = m.G1
	if ih == 0 {
		goto aD
	}
	b3 = aZ
	b4 = b2
aE:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(h == 4) != 0 {
		goto aF
	}
	au = b4
aG:
	in = m.G1
	if in == 0 {
		goto aH
	}
	ai = b3
	b5 = aX
	Y = aY
aI:
	ip = m.G1
	if ip == 0 {
		goto aJ
	}
	b6 = ai
	b7 = b5
aK:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(h == 5) != 0 {
		goto aL
	}
	eX = b6
aM:
	iw = m.G1
	if iw == 0 {
		goto aN
	}
	eY = eX
aO:
	a0 = eY
	b8 = b7
k:
	iy = m.G1
	if iy == 0 {
		goto aP
	}
	eZ = a0
	e0 = au
aQ:
	aD = eZ
	aj = e0
	e1 = J
	c9 = b8
	da = Y
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = m.G1
	if iz == 0 {
		goto aS
	}
	b9 = aj
	ca = e1
	cb = c9
	cc = da
aT:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(h == 6) != 0 {
		goto aU
	}
	a1 = cc
aV:
	iF = m.G1
	if iF == 0 {
		goto aW
	}
	e4 = aD
	e5 = cb
aX:
	e6 = e4
	e7 = b9
	a2 = ca
	cd = e5
	ce = a1
aY:
	iG = m.G1
	if iG == 0 {
		goto aZ
	}
	cf = e6
	a3 = e7
a0:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(h == 7) != 0 {
		goto a1
	}
	db = cf
a2:
	iL = m.G1
	if iL == 0 {
		dk = db
		a4 = a3
		av = a2
		a5 = cd
		a6 = ce
		goto l
	}
	dc = db
	dd = a3
	de = a2
	df = cd
	dg = ce
a3:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(h == 8) != 0 {
		goto a4
	}
a5:
	ji = m.G1
	if ji == 0 {
		goto a6
	}
	fd = dc
	di = dd
	dj = de
	fe = df
	ff = dg
a7:
	jj = m.G1
	if jj != 0 {
		goto a8
	}
	fg = di + dj
a9:
	dk = fd
	a4 = di
	av = fg
	a5 = fe
	a6 = ff
l:
	jk = m.G1
	if jk == 0 {
		goto ba
	}
	dl = dk
bb:
	jl = m.G1
	if jl == 0 {
		bc = dl
		bd = a4
		be = av
		bf = a5
		bg = a6
		bh = K
		bi = E
		bj = N
		bk = O
		bl = P
		bm = S
		goto d
	}
	dm = dl
	dn = a4
	do = av
	dp = a5
	dq = a6
	dr = K
	ds = E
	dt = N
	du = O
	dv = P
	dw = S
bc:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 9) != 0 {
		goto bd
	}
be:
	jS = m.G1
	if jS == 0 {
		goto bf
	}
	cg = dm
	fn = dn
	fo = do
	fp = dp
	fq = dq
	fr = dr
	T = ds
	fs = dt
	ft = du
	U = dv
	fu = dw
bg:
	jT = m.G1
	if jT == 0 {
		goto bh
	}
	fv = fo
	V = fs
	W = ft
	Z = fu
bi:
	fw = cg
	fx = fn
	F = fv
	aG = fp
	aH = fq
	fy = fr
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = m.G1
	if jU == 0 {
		goto bk
	}
	cj = fw
	dz = fx
	Q = fy
bl:
	jW = m.G1
	if jW == 0 {
		goto bm
	}
	ck = cj
	cl = dz
bn:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(h == 10) != 0 {
		goto bo
	}
	ak = ck
bp:
	j1 = m.G1
	if j1 != 0 {
		goto bq
	}
	cm = base.B2i32(g == 0)
br:
	j2 = m.G1
	if j2 == 0 {
		goto bs
	}
	al = cm
	cn = aG
	am = aH
bt:
	j4 = m.G1
	if j4 == 0 {
		goto bu
	}
	co = al
	cp = cn
bv:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(h == 11) != 0 {
		goto bw
	}
	fC = co
bx:
	j9 = m.G1
	if j9 == 0 {
		goto by
	}
	fD = fC
bz:
	a7 = fD
	cq = cp
m:
	kb = m.G1
	if kb == 0 {
		goto bA
	}
	fE = ak
	fF = a7
bB:
	aI = fE
	an = fF
	fG = F
	dA = cq
	dB = am
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = m.G1
	if kc == 0 {
		goto bD
	}
	cr = an
	cs = fG
	ct = dA
	cu = dB
bE:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(h == 12) != 0 {
		goto bF
	}
	a8 = cu
bG:
	ki = m.G1
	if ki == 0 {
		goto bH
	}
	fJ = aI
	fK = ct
bI:
	fL = fJ
	fM = cr
	a9 = cs
	cv = fK
	cw = a8
bJ:
	kj = m.G1
	if kj == 0 {
		goto bK
	}
	cx = fL
	ba = fM
bL:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(h == 13) != 0 {
		goto bM
	}
	dC = cx
bN:
	ko = m.G1
	if ko == 0 {
		dO = dC
		cA = ba
		aJ = a9
		cB = cv
		cC = cw
		goto n
	}
	bb = dC
	fN = ba
	dD = a9
	dE = cv
	dF = cw
bO:
	kp = m.G1
	if kp == 0 {
		goto bP
	}
	fP = fN
bQ:
	cy = bb
	dG = fP
	dH = dD
	dI = dE
	dJ = dF
bR:
	kq = m.G1
	if kq == 0 {
		goto bS
	}
	dK = cy
	dL = dG
	cz = dH
	dM = dI
	dN = dJ
o:
	kr = m.G1
	if kr != 0 {
		goto bT
	}
	fQ = cz + 1
bU:
	dO = dK
	cA = dL
	aJ = fQ
	cB = dM
	cC = dN
n:
	ks = m.G1
	if ks == 0 {
		goto bV
	}
	fS = dO
bW:
	bc = fS
	bd = cA
	be = aJ
	bf = cB
	bg = cC
	bh = Q
	bi = T
	bj = V
	bk = W
	bl = U
	bm = Z
d:
	kt = m.G1
	if kt != 0 {
		goto bX
	}
	fT = 0
bY:
	bn = bc
	bo = d
	bp = f
	bq = c
	br = g
	bs = bd
	bt = be
	bu = bf
	bv = bg
	aK = fT
	bw = h
	aL = e
	bx = bi
	by = bj
	bz = bk
	bA = bl
	bB = bm
e:
	ku = m.G1
	if ku == 0 {
		goto bZ
	}
	fU = bn
	fV = bo
	fW = bp
	fX = bq
	fY = br
	fZ = bs
	f0 = bt
	f1 = bu
	f2 = bv
	f3 = aK
	f4 = bw
	f5 = aL
	f6 = bx
	f7 = by
	f8 = bz
	f9 = bA
	ga = bB
b0:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(f4 == 14) != 0 {
		goto b1
	}
b2:
	k1 = m.G1
	if k1 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + -64
	gk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(i)))
	gm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gs = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(i)+36))
	gv = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gw = *(*int32)(unsafe.Add(a, uint32(i)+44))
	gx = *(*int32)(unsafe.Add(a, uint32(i)+48))
	gy = *(*int32)(unsafe.Add(a, uint32(i)+52))
	gz = *(*int32)(unsafe.Add(a, uint32(i)+56))
	gA = *(*int32)(unsafe.Add(a, uint32(i)+60))
	gB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = gl
	d = gB
	f = gm
	c = gn
	g = gp
	dQ = gq
	bC = gr
	bD = gs
	bE = gt
	bF = gu
	dR = gv
	bG = gw
	bH = gx
	X = gy
	H = gz
	C = gA
	goto s
a:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = B
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = A
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - -64
	m.StepsLeft = b
	return 0
t:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	h = gI
	goto u
v:
	gK = m.G0
	dS = gK - 96
	m.G0 = dS
	bI = base.B2i32(c <= 0)
	e = dS
	goto w
x:
	if bI != 0 {
		bc = aw
		bd = bI
		be = bC
		bf = bD
		bg = bE
		bh = bF
		bi = bG
		bj = bH
		bk = X
		bl = H
		bm = C
		goto d
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aw+387))))
	bJ = gM
	goto y
z:
	if bJ != 0 {
		aA = aw
		ew = bJ
		ex = bC
		cM = bD
		cN = bE
		cO = bF
		ey = bG
		ez = bH
		goto ad
	}
	dT = 0
	aa = c - 1
	ab = aw + 264
	goto A
C:
	cD = d + L
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	m.StepsLeft = b - 1
	dX = Fn6040(m, f, bK)
	a = m.M
	b = m.StepsLeft
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if gP == bK&255 {
		goto b4
	}
	bL = 0
b5:
	if bL != 0 {
		bn = bK
		bo = d
		bp = f
		bq = c
		br = g
		bs = bL
		bt = L
		bu = ao
		bv = ap
		aK = cD
		bw = h
		aL = e
		bx = aa
		by = ab
		bz = X
		bA = H
		bB = C
		goto e
	}
	bM = base.B2i32(base.I32_extend8_s(bK) < 0)
	bN = bL
	D = cD
	goto D
b4:
	bL = dX
	goto b5
E:
	if bM != 0 {
		ac = c - L
		goto F
	}
	bV = bM
	ax = bN
	ae = L + 1
	ay = ao
	az = ap
	goto f
G:
	gS = m.G1
	if gS == 2 {
		goto b6
	}
	dZ = 0
b7:
	gZ = m.G1
	d0 = 0
	if base.B2i32(gZ == d0)&base.B2i32(d0 <= ac) != 0 {
		goto b8
	}
	g9 = m.G1
	d6 = 0
	if base.B2i32(g9 == d6)|base.B2i32(dZ == d6) != 0 {
		goto b9
	}
ca:
	hb = m.G1
	if hb == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hh = m.G1
	if hh == 1 {
		k = ac
		l = d
		n = f
		o = c
		p = g
		q = bN
		r = L
		s = ao
		t = ap
		u = D
		v = e
		w = aa
		x = ab
		y = X
		z = H
		A = C
		B = 0
		goto a
	}
	aO = aN
	goto H
cc:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	aN = 0
	goto b
b6:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	dZ = gY
	goto b7
b8:
	d1 = 0
	if ac == d1 {
		cE = d1
		goto p
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[69]))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[70]))))
	if d2 == 0 {
		goto cd
	}
	if ac == 1 {
		goto g
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[69]))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+d2<<4)+uint32(_consts[70]))))
	if d3 == 0 {
		goto ce
	}
	if ac == 2 {
		goto g
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+uint32(_consts[69]))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g5+d3<<4)+uint32(_consts[70]))))
	if d4 == 0 {
		goto cf
	}
	if ac == 3 {
		goto g
	}
	d5 = 4
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6)+uint32(_consts[69]))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+d4<<(uint(d5)%32))+uint32(_consts[70]))))
	if g8 == 0 {
		cE = d5
		goto p
	}
g:
	cE = 0
p:
	aN = cE
	goto b
cd:
	aN = 1
	goto b
ce:
	aN = 2
	goto b
cf:
	aN = 3
	goto b
b9:
	m.StepsLeft = b - 1
	Fn5941(m, 16891962, 16864341, 2288, 16828547)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto cc
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	d7 = 0
	cF = base.B2i32(aO == d7)
	if cF != d7 {
		bO = base.B2i32(g == 0)
		cG = cF
		goto J
	}
	bV = aO
	ax = cF
	ae = aO + L
	ay = ao
	az = ap
	goto f
K:
	if bO != 0 {
		eq = bO
		er = cG
		cK = L
		es = ao
		et = ap
		goto Y
	}
	d8 = aa - L
	d9 = L + 1
	goto L
N:
	hl = base.B2i32(uint32(c) <= uint32(ad))
	if uint32(c) <= uint32(ad) {
		eo = R
		ep = hl
		aR = ad
		bS = cH
		bT = bP
		goto T
	}
	bQ = ad + 1
	bR = ad
	aq = d + ad
	goto O
P:
	hn = m.G1
	if hn == 2 {
		goto cg
	}
	eb = 0
ch:
	hu = m.G1
	ec = 0
	if base.B2i32(hu == ec)&base.B2i32(ec <= R) != 0 {
		goto ci
	}
	hE = m.G1
	ei = 0
	if base.B2i32(hE == ei)|base.B2i32(eb == ei) != 0 {
		goto cj
	}
ck:
	hG = m.G1
	if hG == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ej = 1
	hM = m.G1
	if hM == ej {
		k = R
		l = d
		n = f
		o = c
		p = g
		q = bQ
		r = bR
		s = aq
		t = bP
		u = D
		v = e
		w = aa
		x = ab
		y = X
		z = H
		A = C
		B = ej
		goto a
	}
	aQ = aP
	goto Q
cm:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	aP = 0
	goto c
cg:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	eb = ht
	goto ch
ci:
	ed = 0
	if R == ed {
		cI = ed
		goto q
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[69]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[70]))))
	if ee == 0 {
		goto cn
	}
	if R == 1 {
		goto h
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+uint32(_consts[69]))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(hy+ee<<4)+uint32(_consts[70]))))
	if ef == 0 {
		goto co
	}
	if R == 2 {
		goto h
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aq+2))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[69]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(hA+ef<<4)+uint32(_consts[70]))))
	if eg == 0 {
		goto cp
	}
	if R == 3 {
		goto h
	}
	eh = 4
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[69]))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+eg<<(uint(eh)%32))+uint32(_consts[70]))))
	if hD == 0 {
		cI = eh
		goto q
	}
h:
	cI = 0
q:
	aP = cI
	goto c
cn:
	aP = 1
	goto c
co:
	aP = 2
	goto c
cp:
	aP = 3
	goto c
cj:
	m.StepsLeft = b - 1
	Fn5941(m, 16891962, 16864341, 2288, 16828547)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto cm
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ek = R - 1
	el = base.B2i32(aQ == 0)
	if aQ == 0 {
		R = ek
		ad = bQ
		ea = bR
		cH = el
		bP = aQ
		goto M
	}
	em = ek
	en = el
	goto S
U:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = hP
	bU = e + 80
	aS = d + aR
	goto V
W:
	m.StepsLeft = b - 1
	hR = Fn5592(m, ab, D, aS, 152, bU)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		k = bU
		l = d
		n = f
		o = c
		p = g
		q = aS
		r = aR
		s = bS
		t = bT
		u = D
		v = e
		w = aa
		x = ab
		y = X
		z = H
		A = C
		B = 2
		goto a
	}
	cJ = hR
	goto X
Z:
	eu = cK
	goto aa
ab:
	ev = base.B2i32(uint32(ae) < uint32(c))
	if uint32(ae) < uint32(c) {
		dU = ev
		dV = ax
		L = ae
		ao = ay
		ap = az
		dW = D
		goto B
	}
	cL = ev
	goto ac
ae:
	eA = 17232384
	eB = aA + 288
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	cP = eA
	bW = base.B2i32(eA != eC)
	cQ = eC
	af = eB
	goto af
ag:
	if bW != 0 {
		aC = aA
		eN = cP
		c1 = bW
		c2 = cM
		c3 = cN
		c4 = cO
		E = cQ
		c5 = X
		goto ax
	}
	eD = 0
	ag = aA + 368
	ar = d + 1
	as = aA + 264
	goto ah
aj:
	cS = d + at
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	m.StepsLeft = b - 1
	eG = Fn6040(m, f, bX)
	a = m.M
	b = m.StepsLeft
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if h0 == bX&255 {
		goto cq
	}
	eH = 0
cr:
	if eH != 0 {
		bn = bX
		bo = d
		bp = f
		bq = c
		br = g
		bs = I
		bt = at
		bu = cR
		bv = ag
		aK = cS
		bw = h
		aL = e
		bx = ar
		by = af
		bz = as
		bA = H
		bB = C
		goto e
	}
	aT = bX
	aU = base.B2i32(g == 0)
	aB = cS
	goto ak
cq:
	eH = eG
	goto cr
al:
	if aU != 0 {
		cY = aT
		aV = I
		aW = aU
		goto j
	}
	h2 = base.B2i32(0 <= base.I32_extend8_s(aT))
	if 0 <= base.I32_extend8_s(aT) {
		cY = h2
		aV = I
		aW = aU
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = eI
	bY = base.B2i32(eI == 0)
	goto am
an:
	if bY != 0 {
		cW = ah
		bZ = I
		cX = bY
		goto i
	}
	cT = base.B2i32(ah == I)
	if ah == I {
		cW = ah
		bZ = I
		cX = cT
		goto i
	}
	h4 = base.B2i32(ah != 17232336)
	if ah != 17232336 {
		dm = h4
		dn = I
		do = at
		dp = cT
		dq = ag
		dr = aB
		ds = ar
		dt = af
		du = as
		dv = H
		dw = C
		goto bc
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	cU = eJ
	cV = cT
	goto ao
ap:
	m.StepsLeft = b - 1
	h6 = Fn5592(m, as, d, ar, 185, e)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		k = cU
		l = d
		n = f
		o = c
		p = g
		q = I
		r = at
		s = cV
		t = ag
		u = aB
		v = e
		w = ar
		x = af
		y = as
		z = H
		A = C
		B = 3
		goto a
	}
	eK = h6
	goto aq
ar:
	h9 = *(*int32)(unsafe.Add(a, uint32(af)))
	eL = h9
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bZ
	goto au
av:
	b0 = at + 1
	eM = base.B2i32(b0 != c)
	if b0 != c {
		eE = eM
		I = aV
		at = b0
		cR = aW
		eF = aB
		goto ai
	}
	cZ = eM
	c0 = b0
	goto aw
ay:
	eO = aC + 264
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(E+20))))
	if c6 != 0 {
		cg = aC
		fn = c6
		fo = c1
		fp = c2
		fq = c3
		fr = c4
		T = E
		fs = af
		ft = c5
		U = eO
		fu = C
		goto bg
	}
	eP = c6
	eQ = 0
	N = aC + 368
	O = aC + 288
	P = eO
	S = c - 1
	goto az
aB:
	c8 = d + J
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	m.StepsLeft = b - 1
	eT = Fn6040(m, f, b1)
	a = m.M
	b = m.StepsLeft
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if ig == b1&255 {
		goto cs
	}
	eU = 0
ct:
	if eU != 0 {
		bn = b1
		bo = d
		bp = f
		bq = c
		br = g
		bs = c7
		bt = J
		bu = aX
		bv = aY
		aK = c8
		bw = h
		aL = e
		bx = E
		by = N
		bz = O
		bA = P
		bB = S
		goto e
	}
	aZ = b1
	b2 = base.B2i32(g == 0)
	K = c8
	goto aC
cs:
	eU = eT
	goto ct
aD:
	if b2 == 0 {
		goto cu
	}
	eV = aZ
cv:
	dk = eV
	a4 = b2
	av = J + 1
	a5 = aX
	a6 = aY
	goto l
cw:
	ij = *(*int32)(unsafe.Add(a, uint32(E)))
	b3 = ij
	b4 = c - J
	goto aE
cu:
	ii = base.B2i32(base.I32_extend8_s(aZ) < 0)
	if base.I32_extend8_s(aZ) < 0 {
		goto cw
	}
	eV = ii
	goto cv
aF:
	m.StepsLeft = b - 1
	il = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, K, b4)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		k = b3
		l = d
		n = f
		o = c
		p = g
		q = b4
		r = J
		s = aX
		t = aY
		u = K
		v = e
		w = E
		x = N
		y = O
		z = P
		A = S
		B = 4
		goto a
	}
	au = il
	goto aG
aH:
	eW = *(*int32)(unsafe.Add(a, uint32(N)))
	io = *(*int32)(unsafe.Add(a, uint32(O)))
	ai = io
	b5 = base.B2i32(eW == 0)
	Y = eW
	goto aI
aJ:
	if b5 != 0 {
		a0 = ai
		b8 = b5
		goto k
	}
	iq = base.B2i32(ai == Y)
	if ai == Y {
		a0 = ai
		b8 = iq
		goto k
	}
	ir = base.B2i32(Y != 17232336)
	if Y != 17232336 {
		dc = ai
		dd = au
		de = J
		df = ir
		dg = Y
		goto a3
	}
	is = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = is
	b6 = e - -64
	b7 = d + au
	goto aK
aL:
	m.StepsLeft = b - 1
	iu = Fn5592(m, P, d, b7, 185, b6)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		k = b6
		l = d
		n = f
		o = c
		p = g
		q = au
		r = J
		s = b7
		t = Y
		u = K
		v = e
		w = E
		x = N
		y = O
		z = P
		A = S
		B = 5
		goto a
	}
	eX = iu
	goto aM
aN:
	ix = *(*int32)(unsafe.Add(a, uint32(O)))
	eY = ix
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(N))) = a0
	if au != 0 {
		fd = a0
		di = au
		dj = J
		fe = b8
		ff = Y
		goto a7
	}
	eZ = S - J
	e0 = J + 1
	goto aQ
aS:
	iA = base.B2i32(uint32(c) <= uint32(aj))
	if uint32(c) <= uint32(aj) {
		e6 = aD
		e7 = iA
		a2 = aj
		cd = c9
		ce = da
		goto aY
	}
	iB = *(*int32)(unsafe.Add(a, uint32(E)))
	b9 = aj + 1
	ca = aj
	cb = iB
	cc = d + aj
	goto aT
aU:
	m.StepsLeft = b - 1
	iD = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, cc, aD)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		k = aD
		l = d
		n = f
		o = c
		p = g
		q = b9
		r = ca
		s = cb
		t = cc
		u = K
		v = e
		w = E
		x = N
		y = O
		z = P
		A = S
		B = 6
		goto a
	}
	a1 = iD
	goto aV
aW:
	e2 = aD - 1
	e3 = base.B2i32(a1 == 0)
	if a1 == 0 {
		aD = e2
		aj = b9
		e1 = ca
		c9 = e3
		da = a1
		goto aR
	}
	e4 = e2
	e5 = e3
	goto aX
aZ:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iH
	cf = e + 48
	a3 = d + a2
	goto a0
a1:
	m.StepsLeft = b - 1
	iJ = Fn5592(m, P, K, a3, 152, cf)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		k = cf
		l = d
		n = f
		o = c
		p = g
		q = a3
		r = a2
		s = cd
		t = ce
		u = K
		v = e
		w = E
		x = N
		y = O
		z = P
		A = S
		B = 7
		goto a
	}
	db = iJ
	goto a2
a4:
	e8 = 0
	iN = m.G1
	if iN == 2 {
		goto cx
	}
	e9 = e8
cy:
	iU = m.G1
	if iU == 2 {
		goto cz
	}
	fa = e8
cA:
	i1 = m.G1
	if i1 == 0 {
		goto cB
	}
	dh = e9
cC:
	i3 = m.G1
	fb = 0
	if base.B2i32(i3 == fb)|base.B2i32(fa == fb) != 0 {
		goto cD
	}
cE:
	i6 = m.G1
	if i6 == 0 {
		goto cF
	}
cG:
	jh = m.G1
	if jh == 1 {
		k = dc
		l = d
		n = f
		o = c
		p = g
		q = dd
		r = de
		s = df
		t = dg
		u = K
		v = e
		w = E
		x = N
		y = O
		z = P
		A = S
		B = 8
		goto a
	}
	goto a5
cx:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	e9 = iT
	goto cy
cH:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	fc = 4
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + fc
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = dh
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + fc
	goto cG
cz:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	fa = i0
	goto cA
cB:
	i2 = m.G0
	aE = i2 - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 16789024
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 16864294
	*(*int32)(unsafe.Add(a, uint32(aE))) = 16912678
	dh = aE
	goto cC
cD:
	m.StepsLeft = b - 1
	i4 = Fn6012(m, 17843864, 16936608, dh)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto cH
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	fg = dj
	goto a9
ba:
	fh = base.B2i32(uint32(av) < uint32(c))
	if uint32(av) < uint32(c) {
		eR = fh
		c7 = a4
		J = av
		aX = a5
		aY = a6
		eS = K
		goto aA
	}
	dl = fh
	goto bb
bd:
	fi = 0
	jn = m.G1
	if jn == 2 {
		goto cI
	}
	fj = fi
cJ:
	ju = m.G1
	if ju == 2 {
		goto cK
	}
	fk = fi
cL:
	jB = m.G1
	if jB == 0 {
		goto cM
	}
	dx = fj
cN:
	jD = m.G1
	fl = 0
	if base.B2i32(jD == fl)|base.B2i32(fk == fl) != 0 {
		goto cO
	}
cP:
	jG = m.G1
	if jG == 0 {
		goto cQ
	}
cR:
	jR = m.G1
	if jR == 1 {
		k = dm
		l = d
		n = f
		o = c
		p = g
		q = dn
		r = do
		s = dp
		t = dq
		u = dr
		v = e
		w = ds
		x = dt
		y = du
		z = dv
		A = dw
		B = 9
		goto a
	}
	goto be
cI:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	fj = jt
	goto cJ
cS:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = 0
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	fm = 4
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + fm
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = dx
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + fm
	goto cR
cK:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	fk = jA
	goto cL
cM:
	jC = m.G0
	aF = jC - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 16789024
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 16864294
	*(*int32)(unsafe.Add(a, uint32(aF))) = 16912678
	dx = aF
	goto cN
cO:
	m.StepsLeft = b - 1
	jE = Fn6012(m, 17843864, 16936608, dx)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		goto cS
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	fv = 0
	V = cg + 368
	W = cg + 288
	Z = c - 1
	goto bi
bk:
	dy = d + F
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	m.StepsLeft = b - 1
	fz = Fn6040(m, f, ch)
	a = m.M
	b = m.StepsLeft
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if jV == ch&255 {
		goto cT
	}
	ci = 0
cU:
	if ci != 0 {
		bn = ch
		bo = d
		bp = f
		bq = c
		br = g
		bs = ci
		bt = F
		bu = aG
		bv = aH
		aK = dy
		bw = h
		aL = e
		bx = T
		by = V
		bz = W
		bA = U
		bB = Z
		goto e
	}
	cj = base.B2i32(0 <= base.I32_extend8_s(ch))
	dz = ci
	Q = dy
	goto bl
cT:
	ci = fz
	goto cU
bm:
	if cj != 0 {
		dK = cj
		dL = dz
		cz = F
		dM = aG
		dN = aH
		goto o
	}
	jX = *(*int32)(unsafe.Add(a, uint32(T)))
	ck = jX
	cl = c - F
	goto bn
bo:
	m.StepsLeft = b - 1
	jZ = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, Q, cl)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		k = ck
		l = d
		n = f
		o = c
		p = g
		q = cl
		r = F
		s = aG
		t = aH
		u = Q
		v = e
		w = T
		x = V
		y = W
		z = U
		A = Z
		B = 10
		goto a
	}
	ak = jZ
	goto bp
bq:
	cm = cl
	goto br
bs:
	if cm != 0 {
		bb = ak
		fN = cm
		dD = F
		dE = aG
		dF = aH
		goto bO
	}
	fA = *(*int32)(unsafe.Add(a, uint32(V)))
	j3 = *(*int32)(unsafe.Add(a, uint32(W)))
	al = j3
	cn = base.B2i32(fA == 0)
	am = fA
	goto bt
bu:
	if cn != 0 {
		a7 = al
		cq = cn
		goto m
	}
	fB = base.B2i32(al == am)
	if al == am {
		a7 = al
		cq = fB
		goto m
	}
	if am != 17232336 {
		fU = ak
		fV = d
		fW = f
		fX = c
		fY = g
		fZ = al
		f0 = F
		f1 = fB
		f2 = am
		f3 = Q
		f4 = h
		f5 = e
		f6 = T
		f7 = V
		f8 = W
		f9 = U
		ga = Z
		goto b0
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(al+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j5
	co = e + 32
	cp = ak + d
	goto bv
bw:
	m.StepsLeft = b - 1
	j7 = Fn5592(m, U, d, cp, 185, co)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		k = ak
		l = d
		n = f
		o = c
		p = g
		q = co
		r = F
		s = cp
		t = am
		u = Q
		v = e
		w = T
		x = V
		y = W
		z = U
		A = Z
		B = 11
		goto a
	}
	fC = j7
	goto bx
by:
	ka = *(*int32)(unsafe.Add(a, uint32(W)))
	fD = ka
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(V))) = a7
	if ak != 0 {
		cy = ak
		dG = a7
		dH = F
		dI = cq
		dJ = am
		goto bR
	}
	fE = Z - F
	fF = F + 1
	goto bB
bD:
	kd = base.B2i32(uint32(c) <= uint32(an))
	if uint32(c) <= uint32(an) {
		fL = aI
		fM = kd
		a9 = an
		cv = dA
		cw = dB
		goto bJ
	}
	ke = *(*int32)(unsafe.Add(a, uint32(T)))
	cr = an + 1
	cs = an
	ct = ke
	cu = d + an
	goto bE
bF:
	m.StepsLeft = b - 1
	kg = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, cu, aI)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		k = aI
		l = d
		n = f
		o = c
		p = g
		q = cr
		r = cs
		s = ct
		t = cu
		u = Q
		v = e
		w = T
		x = V
		y = W
		z = U
		A = Z
		B = 12
		goto a
	}
	a8 = kg
	goto bG
bH:
	fH = aI - 1
	fI = base.B2i32(a8 == 0)
	if a8 == 0 {
		aI = fH
		an = cr
		fG = cs
		dA = fI
		dB = a8
		goto bC
	}
	fJ = fH
	fK = fI
	goto bI
bK:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = kk
	cx = e + 16
	ba = d + a9
	goto bL
bM:
	m.StepsLeft = b - 1
	km = Fn5592(m, U, Q, ba, 152, cx)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		k = cx
		l = d
		n = f
		o = c
		p = g
		q = ba
		r = a9
		s = cv
		t = cw
		u = Q
		v = e
		w = T
		x = V
		y = W
		z = U
		A = Z
		B = 13
		goto a
	}
	dC = km
	goto bN
bP:
	fO = base.B2i32(bb == 0)
	if bb == 0 {
		dK = bb
		dL = fO
		cz = dD
		dM = dE
		dN = dF
		goto o
	}
	fP = fO
	goto bQ
bS:
	dO = cy
	cA = dG
	aJ = cy + dH
	cB = dI
	cC = dJ
	goto n
bT:
	fQ = cz
	goto bU
bV:
	fR = base.B2i32(uint32(aJ) < uint32(c))
	if uint32(aJ) < uint32(c) {
		fw = fR
		fx = cA
		F = aJ
		aG = cB
		aH = cC
		fy = Q
		goto bj
	}
	fS = fR
	goto bW
bX:
	fT = bh
	goto bY
bZ:
	m.G0 = aL + 96
	m.StepsLeft = b
	return aK
b1:
	gb = 0
	kw = m.G1
	if kw == 2 {
		goto cV
	}
	gc = gb
cW:
	kD = m.G1
	if kD == 2 {
		goto cX
	}
	gd = gb
cY:
	kK = m.G1
	if kK == 0 {
		goto cZ
	}
	dP = gc
c0:
	kM = m.G1
	ge = 0
	if base.B2i32(kM == ge)|base.B2i32(gd == ge) != 0 {
		goto c1
	}
c2:
	kP = m.G1
	if kP == 0 {
		goto c3
	}
c4:
	k0 = m.G1
	if k0 == 1 {
		k = fU
		l = fV
		n = fW
		o = fX
		p = fY
		q = fZ
		r = f0
		s = f1
		t = f2
		u = f3
		v = f5
		w = f6
		x = f7
		y = f8
		z = f9
		A = ga
		B = 14
		goto a
	}
	goto b2
cV:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	gc = kC
	goto cW
c5:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	gf = 4
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + gf
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = dP
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + gf
	goto c4
cX:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	gd = kJ
	goto cY
cZ:
	kL = m.G0
	aM = kL - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 16789024
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 16864294
	*(*int32)(unsafe.Add(a, uint32(aM))) = 16912678
	dP = aM
	goto c0
c1:
	m.StepsLeft = b - 1
	kN = Fn6012(m, 17843864, 16936608, dP)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto c5
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ec, ed, ee, ef, eg, x, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, c, v, bl, y, cl, bm, cm, cn, bn, co, bo, bp, et int32
	var eu, ev, ew, ex, ey, ez, g, eA, eB, cp, cq, cr, aP, C, bq, E int32
	var eC, F, Y, Z, aa, ab, br, al, eD, cs, eE, eF, eG, eH, aF, eI int32
	var ct, eJ, cu, eK, eL, eM, eN, am, eO, bs, eP, eQ, eR, eS, eT, eU int32
	var eV, bt, eW, cv, S, cw, eX, eY, eZ, e0, cx, e1, e2, e3, cy, e4 int32
	var e5, cz, e6, e7, e8, e9, fa, cA, fb, cB, fc, cC, bu, fd, aQ, fe int32
	var ff, fg, bv, fh, aR, cD, cE, cF, e, cG, aG, ac, aH, aI, aJ, fi int32
	var aS, fj, cH, bw, fk, fl, fm, cI, fn, cJ, fo, cK, cL, aT, an, N int32
	var O, P, Q, G, fp, cM, fq, fr, fs, ft, cN, aU, fu, cO, aV, bx int32
	var fv, fw, fx, ao, fy, cP, cQ, aW, ad, aX, fz, cR, fA, fB, fC, fD int32
	var cS, ae, fE, cT, aY, fF, fG, fH, af, ap, by, bz, bA, bB, bC, bD int32
	var bE, fI, fJ, fK, cU, fL, cV, fM, cW, cX, aZ, aq, H, I, J, K int32
	var D, fN, cY, fO, fP, fQ, fR, cZ, a0, fS, c0, a1, bF, fT, fU, fV int32
	var ag, fW, c1, c2, a2, T, a3, fX, c3, fY, fZ, f0, f1, c4, aK, f2 int32
	var f3, aL, c5, f4, f5, f6, f7, f8, a4, ah, f9, bG, ga, gb, gc, gd int32
	var ge, gf, gg, bH, gh, c6, U, c7, gi, gj, gk, gl, c8, gm, gn, gp int32
	var c9, gq, gr, da, gs, gt, gu, gv, gw, db, gx, dc, gy, dd, a5, ar int32
	var a6, as, a7, ai, a8, aj, at, gz, gA, gB, bI, bJ, bK, u, gC, gD int32
	var gE, de, bL, df, dg, bM, bN, dh, bO, bP, bQ, bR, bS, gF, gG, a9 int32
	var au, gH, bT, gI, gJ, gK, gL, gM, gN, gO, bU, gP, di, V, dj, gQ int32
	var gR, gS, gT, dk, gU, gV, gW, dl, gX, gY, dm, gZ, g0, g1, g2, g3 int32
	var dn, g4, do, g5, dp, dq, ba, W, d, bb, aM, z, aN, A, X, g6 int32
	var w, R, dr, g7, bV, g8, ds, dt, du, g9, bW, ha, dv, dw, dx, hb int32
	var bX, hc, dy, dz, dA, bY, f, hd, he, hf, dB, dC, bZ, hg, bc, dD int32
	var bd, be, hh, b0, av, dE, hi, b1, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, aw, ax, ay, ak, az, aA, aB, aC, aD, aE, hj, dQ, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, hk, hl, bf, hm, dR, hn, ho, hp int32
	var hq, hr, bg, hs, ht, hu, hv, cb, cc, aO, dS, hw, hx, hy, hz, hA int32
	var hB, hC, dT, hD, hE, cd, ce, hF, dU, hG, hH, dV, hI, hJ, hK, hL int32
	var hM, hN, hO, bh, hP, hQ, hR, dW, hS, dX, hT, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, hU, hV, cf, cg, hW, d8, hX, hY, hZ, h0, h1 int32
	var bi, h2, h3, h4, h5, ch, ci, bj, d9, h6, h7, h8, h9, ia, ib, ic int32
	var ea, id, ie, cj, ck, ig, eb, ih, ii, ij, ik, il, im, in, io, ip int32
	var bk, iq, ir, is, it, iu, h, i, j, k, l, n, o, p, q, r int32
	var s, t, iv, iw, ix, iy, iz, iA, B, iB, iC, iD int32
	var iE int64
	_ = ih
	L = 0
	ec = m.G1
	if ec == 2 {
		goto q
	}
	c = l0
	v = l1
	bl = l2
	y = l3
	cl = L
	bm = L
	cm = L
	cn = L
	bn = L
	co = L
	bo = L
	bp = L
r:
	et = m.G1
	if et == 2 {
		goto s
	}
	g = L
t:
	eA = m.G1
	if eA == 0 {
		goto u
	}
	aP = cl
	C = cm
	bq = cn
	E = co
v:
	eC = m.G1
	if eC == 0 {
		goto w
	}
	F = aP
	Y = bm
	Z = bn
	aa = bo
x:
	ab = bl
	br = bq
	al = bp
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = m.G1
	cs = 0
	if base.B2i32(eD == cs)|base.B2i32(g == cs) != 0 {
		goto z
	}
A:
	eF = m.G1
	if eF == 0 {
		goto B
	}
	aF = br
C:
	eI = m.G1
	if aF != 0 {
		goto D
	}
	ct = 1
E:
	if ct != 0 {
		goto F
	}
G:
	eM = m.G1
	if eM == 0 {
		goto H
	}
	am = aF
I:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	cB = al
K:
	fc = m.G1
	if fc == 0 {
		goto L
	}
M:
	cC = am
	bu = cB
N:
	fd = m.G1
	if fd != 0 {
		goto O
	}
	aQ = E + 32
P:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bv = ab
R:
	fh = m.G1
	if fh == 0 {
		goto S
	}
	cE = aQ
	cF = bu
T:
	e = bv
	cG = F
	aG = Y
	ac = cE
	aH = Z
	aI = aa
	aJ = cF
U:
	fi = m.G1
	if fi != 0 {
		goto V
	}
	aS = base.B2i32(ac == 123)
W:
	fj = m.G1
	if fj == 0 {
		goto X
	}
	bw = aS
Y:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	fm = m.G1
	if fm == 0 {
		goto ab
	}
	aT = bw
	an = aG
	N = C
	O = ac
	P = aH
	Q = aI
	G = aJ
ac:
	fp = m.G1
	if G != 0 {
		goto ad
	}
	cM = 1
ae:
	if cM != 0 {
		goto af
	}
	aU = aT
ag:
	fu = m.G1
	if fu == 0 {
		goto ah
	}
	aV = y
	bx = aU
ai:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	ao = bx
ak:
	fy = m.G1
	if fy == 0 {
		goto al
	}
	aW = v
	ad = aV
	aX = an
am:
	fz = m.G1
	if aW != 0 {
		goto an
	}
	cR = 1
ao:
	if cR != 0 {
		goto ap
	}
	ae = aX
aq:
	fE = m.G1
	if fE == 0 {
		goto ar
	}
	aY = aW
as:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(g == 8) != 0 {
		goto at
	}
au:
	fH = m.G1
	if fH == 0 {
		ba = aY
		W = ad
		d = ao
		bb = ae
		aM = N
		z = O
		aN = P
		A = Q
		X = G
		goto e
	}
	af = aY
	ap = ad
	by = ao
	bz = ae
	bA = N
	bB = O
	bC = P
	bD = Q
	bE = G
av:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 9) != 0 {
		goto aw
	}
ax:
	fK = m.G1
	if fK == 0 {
		goto ay
	}
	aZ = by
	aq = bz
	H = bA
	I = bB
	J = bC
	K = bD
	D = bE
az:
	fN = m.G1
	if D != 0 {
		goto aA
	}
	cY = 1
aB:
	if cY != 0 {
		goto aC
	}
	a0 = aZ
aD:
	fS = m.G1
	if fS == 0 {
		goto aE
	}
	a1 = ap
	bF = a0
aF:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 11) != 0 {
		goto aG
	}
	ag = bF
aH:
	fW = m.G1
	if fW == 0 {
		goto aI
	}
	a2 = af
	T = a1
	a3 = aq
aJ:
	fX = m.G1
	if a2 != 0 {
		goto aK
	}
	c3 = 1
aL:
	if c3 != 0 {
		goto aM
	}
	aK = a3
aN:
	f2 = m.G1
	f3 = m.G1
	if f3 != 0 {
		goto aO
	}
	aL = base.B2i32(aK != 15)
aP:
	if aL != 0 {
		goto aQ
	}
	c5 = 1
aR:
	if c5 != 0 {
		goto aS
	}
aT:
	f7 = m.G1
	if f7 == 0 {
		goto aU
	}
	a4 = aL
	ah = aK
aV:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(g == 14) != 0 {
		goto aW
	}
	dc = a4
aX:
	gy = m.G1
	if gy == 0 {
		goto aY
	}
	a5 = dc
	ar = T
	a6 = ag
	as = ah
	a7 = H
	ai = I
	a8 = J
	aj = K
	at = D
h:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 15) != 0 {
		goto aZ
	}
a0:
	gB = m.G1
	if gB == 0 {
		goto a1
	}
	dg = a5
	bM = ar
	bN = a6
	dh = as
	bO = a7
	bP = ai
	bQ = a8
	bR = aj
	bS = at
a2:
	gF = m.G1
	if gF == 0 {
		goto a3
	}
	a9 = dg
	au = dh
a4:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 16) != 0 {
		goto a5
	}
	do = a9
a6:
	g5 = m.G1
	if g5 == 0 {
		goto a7
	}
	dq = do
a8:
	ba = dq
	W = bM
	d = bN
	bb = au
	aM = bO
	z = bP
	aN = bQ
	A = bR
	X = bS
e:
	g6 = m.G1
	if g6 == 0 {
		goto a9
	}
	dJ = c
	dK = ba
	dL = d
	dM = bb
	dN = aM
	dO = z
	dP = aN
ba:
	aw = dJ
	ax = dK
	ay = W
	ak = dL
	az = dM
	aA = dN
	aB = dO
	aC = dP
	aD = A
	aE = X
c:
	hj = m.G1
	if hj == 0 {
		goto bb
	}
	dQ = aw
	b2 = ax
	b3 = ay
	b4 = ak
	b5 = az
	b6 = aA
	b7 = aB
	b8 = aC
	b9 = aD
	ca = aE
bc:
	hk = m.G1
	if hk == 0 {
		goto bd
	}
	bf = dQ
be:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(g == 17) != 0 {
		goto bf
	}
	dX = bf
bg:
	hT = m.G1
	if hT == 0 {
		goto bh
	}
	dY = dX
	dZ = b2
	d0 = b3
	d1 = b4
	d2 = b5
	d3 = b6
	d4 = b7
	d5 = b8
	d6 = b9
	d7 = ca
bi:
	hU = m.G1
	if hU == 0 {
		goto bj
	}
	cf = dY
	cg = dZ
bk:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(g == 18) != 0 {
		goto bl
	}
bm:
	iu = m.G1
	if iu == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 48
	eg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	ei = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(x)+16))
	el = *(*int32)(unsafe.Add(a, uint32(x)+20))
	em = *(*int32)(unsafe.Add(a, uint32(x)+24))
	en = *(*int32)(unsafe.Add(a, uint32(x)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(x)+36))
	eq = *(*int32)(unsafe.Add(a, uint32(x)+40))
	er = *(*int32)(unsafe.Add(a, uint32(x)+44))
	es = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = eh
	v = es
	bl = ei
	y = ej
	cl = ek
	bm = el
	cm = em
	cn = en
	bn = eo
	co = ep
	bo = eq
	bp = er
	goto r
a:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = t
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = s
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 48
	m.StepsLeft = b
	return 0
s:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	g = ez
	goto t
u:
	eB = m.G0
	cp = eB - 48
	m.G0 = cp
	cq = c + 200
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aP = base.B2i32(cr != 38)
	C = cq
	bq = cr
	E = cp
	goto v
w:
	if aP != 0 {
		e = bl
		cG = aP
		aG = bm
		ac = bq
		aH = bn
		aI = bo
		aJ = bp
		goto U
	}
	F = c + 188
	Y = c + 192
	Z = c + 196
	aa = c + 264
	goto x
z:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = c
		i = v
		j = ab
		k = y
		l = F
		n = Y
		o = C
		p = br
		q = Z
		r = aa
		s = al
		t = 0
		goto a
	}
	goto A
B:
	eG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = eG
	iE = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = iE
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = base.B2i32(eH != 40)
	goto C
D:
	ct = eI
	goto E
F:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 1) != 0 {
		goto bo
	}
bp:
	eL = m.G1
	if eL == 0 {
		cC = aF
		bu = al
		goto N
	}
	goto G
bo:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	cu = 1
	eK = m.G1
	if eK == cu {
		h = c
		i = v
		j = ab
		k = y
		l = F
		n = Y
		o = C
		p = aF
		q = Z
		r = aa
		s = al
		t = cu
		goto a
	}
	goto bp
H:
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	am = eN
	goto I
J:
	bs = 0
	eP = m.G1
	if eP == 2 {
		goto bq
	}
	bt = bs
br:
	eW = m.G1
	if eW == 0 {
		goto bs
	}
	S = bs
	cw = bs
bt:
	eX = m.G1
	if eX == 0 {
		goto bu
	}
	e0 = m.G1
	cx = 0
	if base.B2i32(e0 == cx)|base.B2i32(bt == cx) != 0 {
		goto bv
	}
bw:
	e2 = m.G1
	if e2 == 0 {
		goto bx
	}
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(bt == 1) != 0 {
		goto by
	}
bz:
	e5 = m.G1
	if e5 == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fb = m.G1
	if fb == 1 {
		h = c
		i = v
		j = ab
		k = y
		l = F
		n = Y
		o = C
		p = am
		q = Z
		r = aa
		s = al
		t = 2
		goto a
	}
	cB = cA
	goto K
j:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cz
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	cA = 0
	goto i
bq:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bt = eV
	goto br
bs:
	m.StepsLeft = b - 1
	cv = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	S = cv
	cw = base.B2i32(cv == 0)
	goto bt
bu:
	if cw == 0 {
		goto bB
	}
bC:
	cA = base.B2i32(S != 0)
	goto i
bB:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 59
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = am
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(S)+21)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = eZ
	m.StepsLeft = b - 1
	Fn5589(m, aa, S)
	a = m.M
	b = m.StepsLeft
	goto bC
bv:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		cz = 0
		goto j
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	cy = 1
	e4 = m.G1
	if e4 == cy {
		cz = cy
		goto j
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(F))) = 163
	*(*int32)(unsafe.Add(a, uint32(Y))) = am
	goto M
O:
	aQ = cC
	goto P
Q:
	m.StepsLeft = b - 1
	ff = Fn5706(m, c, ab, aQ, F)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		h = c
		i = v
		j = ab
		k = y
		l = F
		n = Y
		o = C
		p = aQ
		q = Z
		r = aa
		s = bu
		t = 3
		goto a
	}
	bv = ff
	goto R
S:
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	cD = base.B2i32(aR == 38)
	if aR == 38 {
		ab = bv
		br = aR
		al = cD
		goto y
	}
	cE = aR
	cF = cD
	goto T
V:
	aS = cG
	goto W
X:
	if aS != 0 {
		af = v
		ap = y
		by = aS
		bz = aG
		bA = C
		bB = ac
		bC = aH
		bD = aI
		bE = aJ
		goto av
	}
	cH = base.B2i32(ac == 28)
	if cH != 0 {
		bw = cH
		goto Y
	}
	aw = c
	ax = v
	ay = y
	ak = e
	az = aG
	aA = C
	aB = ac
	aC = aH
	aD = aI
	aE = aJ
	goto c
Z:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = c
		i = v
		j = e
		k = y
		l = bw
		n = aG
		o = C
		p = ac
		q = aH
		r = aI
		s = aJ
		t = 4
		goto a
	}
	goto aa
ab:
	cI = c + 192
	fn = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = c + 196
	fo = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = c + 200
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aT = cL
	an = cK
	N = cJ
	O = fo
	P = cI
	Q = fn
	G = base.B2i32(cL != 14)
	goto ac
ad:
	cM = fp
	goto ae
af:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 5) != 0 {
		goto bD
	}
bE:
	fs = m.G1
	if fs != 0 {
		goto bF
	}
	ft = *(*int32)(unsafe.Add(a, uint32(an)))
	cN = ft
bG:
	aU = cN
	goto ag
bD:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		h = c
		i = v
		j = e
		k = y
		l = aT
		n = an
		o = N
		p = O
		q = P
		r = Q
		s = G
		t = 5
		goto a
	}
	goto bE
bF:
	cN = aT
	goto bG
ah:
	cO = base.B2i32(aU == 32)
	if aU == 32 {
		a5 = v
		ar = y
		a6 = cO
		as = an
		a7 = N
		ai = O
		a8 = P
		aj = Q
		at = G
		goto h
	}
	aV = (y + 1) & 65535
	bx = cO
	goto ai
aj:
	m.StepsLeft = b - 1
	fw = Fn5728(m, c, v, 3, 220, aV)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		h = c
		i = v
		j = e
		k = aV
		l = bx
		n = an
		o = N
		p = O
		q = P
		r = Q
		s = G
		t = 6
		goto a
	}
	ao = fw
	goto ak
al:
	cP = c + 200
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aW = base.B2i32(cQ != 14)
	ad = cP
	aX = cQ
	goto am
an:
	cR = fz
	goto ao
ap:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 7) != 0 {
		goto bH
	}
bI:
	fC = m.G1
	if fC != 0 {
		goto bJ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ad)))
	cS = fD
bK:
	ae = cS
	goto aq
bH:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		h = c
		i = aW
		j = e
		k = ad
		l = ao
		n = aX
		o = N
		p = O
		q = P
		r = Q
		s = G
		t = 7
		goto a
	}
	goto bI
bJ:
	cS = aX
	goto bK
ar:
	cT = base.B2i32(ae != 32)
	if ae != 32 {
		dg = cT
		bM = ad
		bN = ao
		dh = ae
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = G
		goto a2
	}
	aY = cT
	goto as
at:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		h = c
		i = aY
		j = e
		k = ad
		l = ao
		n = ae
		o = N
		p = O
		q = P
		r = Q
		s = G
		t = 8
		goto a
	}
	goto au
aw:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = af
		j = e
		k = ap
		l = by
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = 9
		goto a
	}
	goto ax
ay:
	cU = c + 192
	fL = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = c + 196
	fM = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = c + 200
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aZ = cX
	aq = cW
	H = cV
	I = fM
	J = cU
	K = fL
	D = base.B2i32(cX != 14)
	goto az
aA:
	cY = fN
	goto aB
aC:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto bL
	}
bM:
	fQ = m.G1
	if fQ != 0 {
		goto bN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aq)))
	cZ = fR
bO:
	a0 = cZ
	goto aD
bL:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = c
		i = af
		j = e
		k = ap
		l = aZ
		n = aq
		o = H
		p = I
		q = J
		r = K
		s = D
		t = 10
		goto a
	}
	goto bM
bN:
	cZ = aZ
	goto bO
aE:
	c0 = base.B2i32(a0 == 15)
	if a0 == 15 {
		a5 = af
		ar = ap
		a6 = c0
		as = aq
		a7 = H
		ai = I
		a8 = J
		aj = K
		at = D
		goto h
	}
	a1 = (ap + 1) & 65535
	bF = c0
	goto aF
aG:
	m.StepsLeft = b - 1
	fU = Fn5728(m, c, af, 3, 225, a1)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		h = c
		i = af
		j = e
		k = a1
		l = bF
		n = aq
		o = H
		p = I
		q = J
		r = K
		s = D
		t = 11
		goto a
	}
	ag = fU
	goto aH
aI:
	c1 = c + 200
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a2 = base.B2i32(c2 != 14)
	T = c1
	a3 = c2
	goto aJ
aK:
	c3 = fX
	goto aL
aM:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(g == 12) != 0 {
		goto bP
	}
bQ:
	f0 = m.G1
	if f0 != 0 {
		goto bR
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(T)))
	c4 = f1
bS:
	aK = c4
	goto aN
bP:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		h = c
		i = a2
		j = e
		k = T
		l = ag
		n = a3
		o = H
		p = I
		q = J
		r = K
		s = D
		t = 12
		goto a
	}
	goto bQ
bR:
	c4 = a3
	goto bS
aO:
	aL = a2
	goto aP
aQ:
	c5 = f2
	goto aR
aS:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(g == 13) != 0 {
		goto bT
	}
bU:
	f6 = m.G1
	if f6 == 0 {
		ba = aL
		W = T
		d = ag
		bb = aK
		aM = H
		z = I
		aN = J
		A = K
		X = D
		goto e
	}
	goto aT
bT:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = c
		i = aL
		j = e
		k = T
		l = ag
		n = aK
		o = H
		p = I
		q = J
		r = K
		s = D
		t = 13
		goto a
	}
	goto bU
aU:
	f8 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	a4 = c + 264
	ah = f8
	goto aV
aW:
	bG = 0
	ga = m.G1
	if ga == 2 {
		goto bV
	}
	bH = bG
bW:
	gh = m.G1
	if gh == 0 {
		goto bX
	}
	U = bG
	c7 = bG
bY:
	gi = m.G1
	if gi == 0 {
		goto bZ
	}
	gl = m.G1
	c8 = 0
	if base.B2i32(gl == c8)|base.B2i32(bH == c8) != 0 {
		goto b0
	}
b1:
	gn = m.G1
	if gn == 0 {
		goto b2
	}
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(bH == 1) != 0 {
		goto b3
	}
b4:
	gr = m.G1
	if gr == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gx = m.G1
	if gx == 1 {
		h = c
		i = a4
		j = e
		k = T
		l = ag
		n = ah
		o = H
		p = I
		q = J
		r = K
		s = D
		t = 14
		goto a
	}
	dc = db
	goto aX
l:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = da
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	db = 0
	goto k
bV:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	bH = gg
	goto bW
bX:
	m.StepsLeft = b - 1
	c6 = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	U = c6
	c7 = base.B2i32(c6 == 0)
	goto bY
bZ:
	if c7 == 0 {
		goto b6
	}
b7:
	db = base.B2i32(U != 0)
	goto k
b6:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 242
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ah
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(U)+21)) = uint8(gj)
	gk = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = gk
	m.StepsLeft = b - 1
	Fn5589(m, a4, U)
	a = m.M
	b = m.StepsLeft
	goto b7
b0:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		da = 0
		goto l
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	gq = m.G1
	if gq == c9 {
		da = c9
		goto l
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c+188))) = 163
	dd = c + 192
	*(*int32)(unsafe.Add(a, uint32(dd))) = ah
	ba = dd
	W = T
	d = ag
	bb = ah
	aM = H
	z = I
	aN = J
	A = K
	X = D
	goto e
aZ:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		h = c
		i = a5
		j = e
		k = ar
		l = a6
		n = as
		o = a7
		p = ai
		q = a8
		r = aj
		s = at
		t = 15
		goto a
	}
	goto a0
a1:
	bI = *(*int32)(unsafe.Add(a, uint32(c+196)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+192)))
	bK = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(64)))
	m.StepsLeft = b - 1
	u = Fn6052(m, bK)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto f
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(u-4))))
	if gC&3 == 0 {
		goto f
	}
	if bK == 0 {
		goto f
	}
	base.MemoryFill(m, u, int32(0), bK)
f:
	gD = base.B2i32(u == 0)
	if u == 0 {
		dQ = c
		b2 = gD
		b3 = ar
		b4 = u
		b5 = as
		b6 = bI
		b7 = ai
		b8 = bJ
		b9 = aj
		ca = at
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = bI
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bI
	gE = 7
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gE)
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = de + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	df = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bL
	aw = df
	ax = de
	ay = ar
	ak = u
	az = as
	aA = bL
	aB = ai
	aC = bJ
	aD = aj
	aE = at
	goto c
a3:
	gG = *(*int32)(unsafe.Add(a, uint32(c+196)))
	a9 = c + 264
	au = gG
	goto a4
a5:
	bT = 0
	gI = m.G1
	if gI == 2 {
		goto b8
	}
	bU = bT
b9:
	gP = m.G1
	if gP == 0 {
		goto ca
	}
	V = bT
	dj = bT
cb:
	gQ = m.G1
	if gQ == 0 {
		goto cc
	}
	gT = m.G1
	dk = 0
	if base.B2i32(gT == dk)|base.B2i32(bU == dk) != 0 {
		goto cd
	}
ce:
	gV = m.G1
	if gV == 0 {
		goto cf
	}
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bU == 1) != 0 {
		goto cg
	}
ch:
	gY = m.G1
	if gY == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g4 = m.G1
	if g4 == 1 {
		h = c
		i = a9
		j = e
		k = bM
		l = bN
		n = au
		o = bO
		p = bP
		q = bQ
		r = bR
		s = bS
		t = 16
		goto a
	}
	do = dn
	goto a6
n:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = dm
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	dn = 0
	goto m
b8:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bU = gO
	goto b9
ca:
	m.StepsLeft = b - 1
	di = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	V = di
	dj = base.B2i32(di == 0)
	goto cb
cc:
	if dj == 0 {
		goto cj
	}
ck:
	dn = base.B2i32(V != 0)
	goto m
cj:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 241
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = au
	gR = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(V)+21)) = uint8(gR)
	gS = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = gS
	m.StepsLeft = b - 1
	Fn5589(m, a9, V)
	a = m.M
	b = m.StepsLeft
	goto ck
cd:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		dm = 0
		goto n
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	dl = 1
	gX = m.G1
	if gX == dl {
		dm = dl
		goto n
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(c+188))) = 163
	dp = c + 192
	*(*int32)(unsafe.Add(a, uint32(dp))) = au
	dq = dp
	goto a8
a9:
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch dr - 52 {
	case 0:
		goto cl
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b
	case 14:
		goto cm
	default:
	}
	if dr != 7 {
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if g7 != 0 {
		goto b
	}
	bV = d + 48
	g8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if g8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+16))) = e
		*(*int32)(unsafe.Add(a, uint32(d+12))) = w
		ds = 8
		dt = *(*int32)(unsafe.Add(a, uint32(e+ds)))
		*(*int32)(unsafe.Add(a, uint32(d+60))) = w
		*(*int32)(unsafe.Add(a, uint32(d+56))) = R
		*(*int32)(unsafe.Add(a, uint32(d+52))) = z
		*(*int32)(unsafe.Add(a, uint32(bV))) = A
		du = d + ds
		*(*int32)(unsafe.Add(a, uint32(du))) = dt
		aw = dt
		ax = du
		ay = W
		ak = d
		az = w
		aA = bV
		aB = z
		aC = R
		aD = A
		aE = X
		goto c
	}
b:
	bY = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(64)))
	m.StepsLeft = b - 1
	f = Fn6052(m, bY)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto g
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	if hd&3 == 0 {
		goto g
	}
	if bY == 0 {
		goto g
	}
	base.MemoryFill(m, f, int32(0), bY)
g:
	he = base.B2i32(f == 0)
	if f == 0 {
		dY = c
		dZ = he
		d0 = W
		d1 = d
		d2 = w
		d3 = f
		d4 = z
		d5 = R
		d6 = A
		d7 = X
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	hf = 7
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(hf)
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = 1
	bZ = dB + dC
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	hg = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bZ
	bc = f + 20
	dD = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dD + dC
	if bd == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if uint32(bd) < uint32(be) {
		goto cn
	}
	if be != 0 {
		goto co
	}
	b0 = 4
cp:
	if uint32(b0) < uint32(be) {
		goto d
	}
	av = b0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(av) < uint32(bd) {
		goto cr
	}
	dE = f + 28
	hi = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.StepsLeft = b - 1
	b1 = Fn6055(m, hi, av<<2)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = av
	*(*int32)(unsafe.Add(a, uint32(dE))) = b1
	dF = *(*int32)(unsafe.Add(a, uint32(bc)))
	dG = dF
	dH = b1
	dI = dF + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(bc))) = dI
	*(*int32)(unsafe.Add(a, uint32(dH+dG<<2))) = d
d:
	dJ = bc
	dK = dB
	dL = f
	dM = w
	dN = f
	dO = bZ
	dP = R
	goto ba
cm:
	hb = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if hb != 0 {
		goto b
	}
	bX = d + 36
	hc = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e
	*(*int32)(unsafe.Add(a, uint32(d+12))) = w
	dy = 8
	dz = *(*int32)(unsafe.Add(a, uint32(e+dy)))
	*(*int32)(unsafe.Add(a, uint32(d+48))) = w
	*(*int32)(unsafe.Add(a, uint32(d+44))) = R
	*(*int32)(unsafe.Add(a, uint32(d+40))) = z
	*(*int32)(unsafe.Add(a, uint32(bX))) = A
	dA = d + dy
	*(*int32)(unsafe.Add(a, uint32(dA))) = dz
	aw = dz
	ax = dA
	ay = W
	ak = d
	az = w
	aA = bX
	aB = z
	aC = R
	aD = A
	aE = X
	goto c
cl:
	g9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if g9 != 0 {
		goto b
	}
	bW = d + 40
	ha = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ha != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e
	*(*int32)(unsafe.Add(a, uint32(d+12))) = w
	dv = 8
	dw = *(*int32)(unsafe.Add(a, uint32(e+dv)))
	*(*int32)(unsafe.Add(a, uint32(d+52))) = w
	*(*int32)(unsafe.Add(a, uint32(d+48))) = R
	*(*int32)(unsafe.Add(a, uint32(d+44))) = z
	*(*int32)(unsafe.Add(a, uint32(bW))) = A
	dx = d + dv
	*(*int32)(unsafe.Add(a, uint32(dx))) = dw
	aw = dw
	ax = dx
	ay = W
	ak = d
	az = w
	aA = bW
	aB = z
	aC = R
	aD = A
	aE = X
	goto c
cn:
	hh = *(*int32)(unsafe.Add(a, uint32(f+28)))
	dG = dD
	dH = hh
	dI = bd
	goto cs
co:
	b0 = be << 1
	goto cp
cr:
	if 0 <= av {
		av = av << 1
		goto cq
	}
	goto d
bb:
	m.G0 = E + 48
	m.StepsLeft = b
	return ak
bd:
	*(*int32)(unsafe.Add(a, uint32(E))) = 64
	hl = *(*int32)(unsafe.Add(a, _consts[35]))
	bf = hl
	goto be
bf:
	dR = 0
	hn = m.G1
	if hn == 2 {
		goto ct
	}
	cb = bf
	cc = 16925499
	aO = E
	dS = dR
cu:
	hw = m.G1
	if hw == 2 {
		goto cv
	}
	dT = dR
cw:
	hD = m.G1
	if hD == 0 {
		goto cx
	}
	ce = dS
cy:
	hF = m.G1
	dU = 0
	if base.B2i32(hF == dU)|base.B2i32(dT == dU) != 0 {
		goto cz
	}
	dV = aO
cA:
	hI = m.G1
	if hI == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hS = m.G1
	if hS == 1 {
		h = bf
		i = b2
		j = e
		k = b3
		l = b4
		n = b5
		o = b6
		p = b7
		q = b8
		r = b9
		s = ca
		t = 17
		goto a
	}
	dX = dW
	goto bg
ct:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 16
	hr = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	ht = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cb = hs
	cc = ht
	aO = hu
	dS = hv
	goto cu
cC:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cb
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ce
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 16
	dW = 0
	goto o
cv:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	dT = hC
	goto cw
cx:
	hE = m.G0
	cd = hE - 16
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aO
	ce = cd
	goto cy
cz:
	m.StepsLeft = b - 1
	hG = Fn5876(m, cb, cc, aO)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cC
	}
	dV = hG
	goto cA
cB:
	m.G0 = ce + 16
	dW = dV
	goto o
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 64
	hV = *(*int32)(unsafe.Add(a, _consts[35]))
	cf = hV
	cg = E + 16
	goto bk
bl:
	d8 = 0
	hX = m.G1
	if hX == 2 {
		goto cD
	}
	ch = cf
	ci = 16925499
	bj = cg
	d9 = d8
cE:
	h6 = m.G1
	if h6 == 2 {
		goto cF
	}
	ea = d8
cG:
	id = m.G1
	if id == 0 {
		goto cH
	}
	ck = d9
cI:
	ig = m.G1
	eb = 0
	if base.B2i32(ig == eb)|base.B2i32(ea == eb) != 0 {
		goto cJ
	}
cK:
	ij = m.G1
	if ij == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	it = m.G1
	if it == 1 {
		h = cf
		i = cg
		j = e
		k = d0
		l = d1
		n = d2
		o = d3
		p = d4
		q = d5
		r = d6
		s = d7
		t = 18
		goto a
	}
	goto bm
cD:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 16
	h1 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ch = h2
	ci = h3
	bj = h4
	d9 = h5
	goto cE
cM:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ch
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ck
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 16
	goto p
cF:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	ea = ic
	goto cG
cH:
	ie = m.G0
	cj = ie - 16
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = bj
	ck = cj
	goto cI
cJ:
	m.StepsLeft = b - 1
	ih = Fn5876(m, ch, ci, bj)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		goto cM
	}
	goto cK
cL:
	m.G0 = ck + 16
	goto p
bn:
	base.Wasm_trap_unreachable()
	for {
	}
}
