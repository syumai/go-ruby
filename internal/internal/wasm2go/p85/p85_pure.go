package p85

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p75"
	"math"
	"unsafe"
)

func Fn51(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, bd, K, x, be int32
	var as, cK, cL, cM, cN, cO, cP, cQ, f, cR, cS, bf, cT, L, s, cU int32
	var cV, N, cW, bg, cX, cY, cZ, c0, c1, c2, c3, y, c4, c5, c6, c7 int32
	var c8, c9, da, O, db, dc, bh, at, dd, de, df, dg, dh, au, di, dj int32
	var dk, z, av, bi, dl, dm, dn, do, dp, dq, dr, aw, ds, dt, ax, du int32
	var bj, dv, dw, ay, dx, dy, bk, dz, bl, dA, bm, bn, dB, dC, dD, dE int32
	var dF, dG, az, dH, dI, dJ, bo, dK, P, dL, aA, dM, dN, dO, dP, dQ int32
	var bp, dR, dS, c, bq, dT, dU, dV, dW, dX, dY, dZ, aB, d0, br, bs int32
	var bt, aC, d1, d2, d3, aD, d4, bu, d5, d6, Q, d7, d8, bv, d9, bw int32
	var R, ea, bx, by, eb, ec, ed, ee, ef, eg, bz, eh, ei, ej, bA, bB int32
	var ek, A, el, bC, em, S, en, eo, ep, eq, er, T, es, et, eu, ev int32
	var U, aE, bD, bE, ew, ex, ey, ez, eA, eB, eC, aF, eD, eE, eF, bF int32
	var eG, eH, V, aG, eI, bG, eJ, eK, aH, eL, bH, eM, aI, aJ, eN, bI int32
	var eO, bJ, bK, bL, bM, eP, eQ, eR, eS, eT, eU, W, eV, eW, eX, eY int32
	var aK, aL, eZ, e0, e1, e2, e3, bN, e4, e5, e6, e7, e8, e9, bO, fa int32
	var fb, fc, B, e, fd, bP, fe, ff, bQ, fg, aM, fh, t, fi, fj, X int32
	var fk, Y, fl, fm, fn, fo, fp, Z, fq, fr, fs, ft, aN, bR, bS, aO int32
	var fu, fv, fw, fx, fy, fz, fA, aP, fB, bT, fC, aQ, aa, fD, fE, ab int32
	var fF, bU, bV, fG, fH, C, fI, fJ, fK, aR, aS, fL, fM, bW, fN, bX int32
	var fO, bY, bZ, b0, b1, fP, fQ, fR, fS, fT, fU, ac, fV, fW, fX, b2 int32
	var fY, u, fZ, f0, ad, f1, ae, f2, f3, f4, f5, f6, af, f7, f8, f9 int32
	var ga, aT, b3, b4, aU, gb, gc, gd, ge, gf, gg, gh, aV, gi, b5, gj int32
	var aW, ag, gk, gl, ah, gm, b6, b7, gn, gp, D, gq, gr, gs, aX, aY int32
	var gt, gu, b8, gv, b9, gw, ca, cb, cc, cd, gx, gy, gz, gA, gB, gC int32
	var ai, gD, gE, gF, ce, gG, E, gH, gI, gJ, gK, aj, gL, gM, gN, cf int32
	var cg, gO, aZ, gP, gQ, gR, gS, gT, a0, gU, gV, gW, ak, a1, ch, gX int32
	var gY, gZ, g0, g1, g2, g3, ci, g4, g5, a2, g6, cj, ck, g7, g8, cl int32
	var g9, ha, hb, hc, hd, he, hf, a3, hg, hh, hi, cm, hj, a4, hk, al int32
	var hl, a5, hm, hn, ho, hp, hq, a6, hr, hs, ht, am, an, F, hu, hv int32
	var hw, hx, hy, hz, hA, g, hB, cn, a7, hC, hD, ao, hE, hF, co, hG int32
	var d, hH, hI, G, hJ, cp, hK, hL, hM, cq, v, hN, hO, a8, hP, cr int32
	var cs, ap, hQ, hR, hS, aq, hT, H, a9, hU, hV, hW, I, hX, hY, ba int32
	var hZ, h0, h1, bb, h2, ct, cu, cv, h3, h4, h5, cw, ar, h6, h, i int32
	var j, k, h7, h8, h9, ia, ib, ic, bc, id, ie, ig, cx, ih, cy, cz int32
	var ii, l, n, o, p, q, ij, ik, il, im, in, io, J, ip, iq, ir int32
	r = 0
	cA = m.G1
	if cA == 2 {
		goto t
	}
	bd = l0
	K = r
	x = r
	be = r
	as = r
u:
	cK = m.G1
	if cK == 2 {
		goto v
	}
	f = r
w:
	cR = m.G1
	if cR == 0 {
		goto x
	}
	L = bd
	s = be
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	N = L
A:
	cW = m.G1
	bg = 0
	if base.B2i32(cW == bg)|base.B2i32(f == bg) != 0 {
		goto B
	}
C:
	bO = N
D:
	fa = m.G1
	if fa == 0 {
		goto E
	}
	B = bO
	e = as
F:
	fd = m.G1
	if B != 0 {
		goto G
	}
	bP = 1
H:
	if bP != 0 {
		goto I
	}
	t = B
J:
	fi = m.G1
	if fi == 0 {
		goto K
	}
	X = K
L:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	u = X
N:
	fZ = m.G1
	if fZ == 0 {
		goto O
	}
	ad = x
P:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	E = ad
R:
	gH = m.G1
	if gH == 0 {
		goto S
	}
T:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	aj = t
V:
	gL = m.G1
	gM = m.G1
	if gM != 0 {
		goto W
	}
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = base.B2i32(gN == 0)
X:
	if cf != 0 {
		goto Y
	}
	cg = 1
Z:
	if cg != 0 {
		goto aa
	}
	al = aj
ab:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	cy = al
ad:
	cz = cy
ae:
	ii = m.G1
	if ii == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bd = cF
	K = cJ
	x = cI
	be = cG
	as = cH
	goto u
a:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = q
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 20
	m.StepsLeft = b
	return 0
v:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	f = cQ
	goto w
x:
	cS = m.G0
	bf = cS - 16
	m.G0 = bf
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	L = base.B2i32(cT == 0)
	s = bf
	goto y
z:
	if L != 0 {
		bO = L
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	N = cV
	goto A
B:
	cX = m.G1
	if cX == 2 {
		goto ag
	}
	y = N
ah:
	c4 = m.G1
	if c4 == 2 {
		goto ai
	}
	O = r
aj:
	db = m.G1
	if db|y != 0 {
		goto ak
	}
g:
	e9 = m.G1
	if e9 == 1 {
		l = N
		n = K
		o = x
		p = as
		q = 0
		goto a
	}
	goto C
ag:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	y = c3
	goto ah
c:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aL
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + bN
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = aK
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bN
	goto g
ai:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	O = da
	goto aj
ak:
	dc = m.G1
	bh = 0
	if base.B2i32(dc == bh)|base.B2i32(O == bh) != 0 {
		goto al
	}
	P = y
am:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(O == 1) != 0 {
		goto an
	}
	A = P
ao:
	el = m.G1
	if el == 0 {
		goto ap
	}
aq:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(O == 2) != 0 {
		goto ar
	}
as:
	goto g
al:
	at = 0
	dd = m.G1
	if dd == 2 {
		goto at
	}
	z = y
	av = at
	bi = at
au:
	dl = m.G1
	if dl == 2 {
		goto av
	}
	aw = at
aw:
	ds = m.G1
	if ds == 0 {
		goto ax
	}
	ax = bi
ay:
	du = m.G1
	bj = 0
	if base.B2i32(du == bj)|base.B2i32(aw == bj) != 0 {
		goto az
	}
	ay = av
aA:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aw == 1) != 0 {
		goto aB
	}
	bl = z
aC:
	dA = m.G1
	if dA == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dK = m.G1
	if dK == 1 {
		aK = y
		aL = 0
		goto c
	}
	P = bo
	goto am
at:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	dj = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(au)+8))
	z = di
	av = dk
	bi = dj
	goto au
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bn
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(az))) = z
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bm
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	bo = 0
	goto h
av:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aw = dr
	goto aw
ax:
	m.StepsLeft = b - 1
	dt = Fn8120(m, z)
	a = m.M
	b = m.StepsLeft
	ax = dt
	goto ay
az:
	m.StepsLeft = b - 1
	dv = Fn1892(m)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bm = av
		bn = 0
		goto i
	}
	ay = dv
	goto aA
aB:
	m.StepsLeft = b - 1
	dy = Fn5841(m, z, ax, ay)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dz = m.G1
	if dz == bk {
		bm = ay
		bn = bk
		goto i
	}
	bl = dy
	goto aC
aD:
	bo = bl
	goto h
an:
	aA = 0
	dM = m.G1
	if dM == 2 {
		goto aE
	}
	c = P
	bq = aA
aF:
	dT = m.G1
	if dT == 2 {
		goto aG
	}
	aB = aA
aH:
	d0 = m.G1
	if d0 == 0 {
		goto aI
	}
	bt = aA
	aC = bq
aJ:
	d1 = m.G1
	if d1 == 0 {
		goto aK
	}
	aD = aC
aL:
	d4 = m.G1
	bu = 0
	if base.B2i32(d4 == bu)|base.B2i32(aB == bu) != 0 {
		goto aM
	}
	Q = c
aN:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(aB == 1) != 0 {
		goto aO
	}
	bw = Q
aP:
	R = bw
d:
	ea = m.G1
	if ea == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bB = 1
	ek = m.G1
	if ek == bB {
		aK = P
		aL = bB
		goto c
	}
	A = bA
	goto ao
aE:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bp)))
	dS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	c = dR
	bq = dS
	goto aF
k:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = by
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bx
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aD
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bA = 0
	goto j
aG:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aB = dZ
	goto aH
aI:
	br = c & 3
	if c == 0 {
		goto e
	}
	if br != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs&16415 != 16389 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs & -16411
e:
	bt = base.B2i32(c == 0)
	aC = br
	goto aJ
aK:
	if bt != 0 {
		R = c
		goto d
	}
	if aC != 0 {
		R = c
		goto d
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d2&8 != 0 {
		R = c
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aD = d3
	goto aL
aM:
	m.StepsLeft = b - 1
	d5 = Fn5802(m, c, aD)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bx = c
		by = 0
		goto k
	}
	Q = d5
	goto aN
aO:
	m.StepsLeft = b - 1
	d8 = Fn4351(m, Q)
	a = m.M
	b = m.StepsLeft
	bv = 1
	d9 = m.G1
	if d9 == bv {
		bx = Q
		by = bv
		goto k
	}
	bw = d8
	goto aP
aQ:
	bA = R
	goto j
ap:
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bC+556))) = A
	*(*int32)(unsafe.Add(a, uint32(bC+552))) = A
	goto aq
ar:
	S = 0
	en = m.G1
	if en == 2 {
		goto aR
	}
	U = A
	aE = S
	bD = S
	bE = S
aS:
	ew = m.G1
	if ew == 2 {
		goto aT
	}
	aF = S
aU:
	eD = m.G1
	if eD == 0 {
		goto aV
	}
	V = bD
	aG = bE
aW:
	eI = m.G1
	bG = 0
	if base.B2i32(eI == bG)|base.B2i32(aF == bG) != 0 {
		goto aX
	}
	aH = aE
aY:
	eL = m.G1
	if eL == 0 {
		goto aZ
	}
	aI = U
	aJ = V
a0:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aF == 1) != 0 {
		goto a1
	}
l:
	eY = m.G1
	if eY == 1 {
		aK = A
		aL = 2
		goto c
	}
	goto as
aR:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	et = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = es
	aE = ev
	bD = et
	bE = eu
	goto aS
m:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bM
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bK
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 16
	goto l
aT:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aF = eC
	goto aU
aV:
	eE = *(*int32)(unsafe.Add(a, _consts[7]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+36)))
	bF = *(*int32)(unsafe.Add(a, uint32(eF+24)))
	eG = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	V = eH
	aG = eG
	goto aW
aX:
	m.StepsLeft = b - 1
	eJ = Fn5846(m, U)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bJ = U
		bK = aE
		bL = V
		bM = 0
		goto m
	}
	aH = eJ
	goto aY
aZ:
	bH = *(*int32)(unsafe.Add(a, uint32(V+aG<<2-20)))
	m.StepsLeft = b - 1
	eM = Fn3942(m, bH)
	a = m.M
	b = m.StepsLeft
	aI = bH
	aJ = eM
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3923(m, aI, aH, aJ)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eO = m.G1
	if eO == bI {
		bJ = aI
		bK = aH
		bL = aJ
		bM = bI
		goto m
	}
	goto l
E:
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	B = fc
	e = fb
	goto F
G:
	bP = fd
	goto H
I:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(f == 1) != 0 {
		goto a2
	}
	aM = B
a3:
	fh = m.G1
	if fh == 0 {
		goto a4
	}
a5:
	t = aM
	goto J
a2:
	m.StepsLeft = b - 1
	ff = Fn6212(m, 16836186, 4)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	fg = m.G1
	if fg == bQ {
		l = B
		n = K
		o = x
		p = e
		q = bQ
		goto a
	}
	aM = ff
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[2])) = aM
	goto a5
K:
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	X = fj
	goto L
M:
	Y = 0
	fl = m.G1
	if fl == 2 {
		goto a6
	}
	aN = X
	bR = Y
	bS = Y
	aO = Y
a7:
	fu = m.G1
	if fu == 2 {
		goto a8
	}
	aP = Y
a9:
	fB = m.G1
	if fB == 0 {
		goto ba
	}
	aQ = bR
	aa = bS
bb:
	fD = m.G1
	if fD == 0 {
		goto bc
	}
	ab = aN
bd:
	fF = m.G1
	bU = 0
	if base.B2i32(fF == bU)|base.B2i32(aP == bU) != 0 {
		goto be
	}
bf:
	fH = m.G1
	if fH == 0 {
		goto bg
	}
	C = ab
bh:
	fI = m.G1
	if fI == 0 {
		goto bi
	}
	aR = aa
	aS = aO
bj:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aP == 1) != 0 {
		goto bk
	}
	bX = C
bl:
	fO = m.G1
	if fO == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		l = t
		n = X
		o = x
		p = e
		q = 2
		goto a
	}
	u = b2
	goto N
a6:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 16
	fp = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(Z)))
	fr = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aN = fq
	bR = ft
	bS = fr
	aO = fs
	goto a7
o:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = b1
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	b2 = 0
	goto n
a8:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aP = fA
	goto a9
ba:
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	fC = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	aQ = bT
	aa = base.B2i32(fC == 1)
	goto bb
bc:
	if aa != 0 {
		C = aN
		goto bh
	}
	fE = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = fE
	goto bd
be:
	bV = 0
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16831666, bV)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bY = ab
		bZ = aa
		b0 = aO
		b1 = bV
		goto o
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	fJ = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	fK = Fn8120(m, C)
	a = m.M
	b = m.StepsLeft
	aR = fJ
	aS = fK
	goto bj
bk:
	m.StepsLeft = b - 1
	fM = Fn5801(m, aR, C, aS, aQ)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fN = m.G1
	if fN == bW {
		bY = C
		bZ = aR
		b0 = aS
		b1 = bW
		goto o
	}
	bX = fM
	goto bl
bm:
	b2 = bX
	goto n
O:
	f0 = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = f0
	goto P
Q:
	ae = 0
	f2 = m.G1
	if f2 == 2 {
		goto bn
	}
	aT = ad
	b3 = ae
	b4 = ae
	aU = ae
bo:
	gb = m.G1
	if gb == 2 {
		goto bp
	}
	aV = ae
bq:
	gi = m.G1
	if gi == 0 {
		goto br
	}
	aW = b3
	ag = b4
bs:
	gk = m.G1
	if gk == 0 {
		goto bt
	}
	ah = aT
bu:
	gm = m.G1
	b6 = 0
	if base.B2i32(gm == b6)|base.B2i32(aV == b6) != 0 {
		goto bv
	}
bw:
	gp = m.G1
	if gp == 0 {
		goto bx
	}
	D = ah
by:
	gq = m.G1
	if gq == 0 {
		goto bz
	}
	aX = ag
	aY = aU
bA:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aV == 1) != 0 {
		goto bB
	}
	b9 = D
bC:
	gw = m.G1
	if gw == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gG = m.G1
	if gG == 1 {
		l = t
		n = u
		o = ad
		p = e
		q = 3
		goto a
	}
	E = ce
	goto R
bn:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 16
	f6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(af)))
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aT = f7
	b3 = ga
	b4 = f8
	aU = f9
	goto bo
q:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cd
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ca
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aW
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	ce = 0
	goto p
bp:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aV = gh
	goto bq
br:
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	gj = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	aW = b5
	ag = base.B2i32(gj == 1)
	goto bs
bt:
	if ag != 0 {
		D = aT
		goto by
	}
	gl = *(*int32)(unsafe.Add(a, _consts[8]))
	ah = gl
	goto bu
bv:
	b7 = 0
	m.StepsLeft = b - 1
	Fn2269(m, ah, 16831666, b7)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		ca = ah
		cb = ag
		cc = aU
		cd = b7
		goto q
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	gr = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	gs = Fn8120(m, D)
	a = m.M
	b = m.StepsLeft
	aX = gr
	aY = gs
	goto bA
bB:
	m.StepsLeft = b - 1
	gu = Fn5801(m, aX, D, aY, aW)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	gv = m.G1
	if gv == b8 {
		ca = D
		cb = aX
		cc = aY
		cd = b8
		goto q
	}
	b9 = gu
	goto bC
bD:
	ce = b9
	goto p
S:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto T
U:
	m.StepsLeft = b - 1
	gJ = Fn6899(m, e, t, 2, s)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		l = t
		n = u
		o = E
		p = e
		q = 4
		goto a
	}
	aj = gJ
	goto V
W:
	cf = e
	goto X
Y:
	cg = gL
	goto Z
aa:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 5) != 0 {
		goto bE
	}
	a4 = aj
bF:
	hk = m.G1
	if hk == 0 {
		cz = a4
		goto ae
	}
	al = a4
	goto ab
bE:
	aZ = 0
	gP = m.G1
	if gP == 2 {
		goto bG
	}
	ak = 16974672
	a1 = aZ
	ch = aZ
bH:
	gX = m.G1
	if gX == 2 {
		goto bI
	}
	ci = aZ
bJ:
	g4 = m.G1
	if g4 == 0 {
		goto bK
	}
	a2 = ch
bL:
	g6 = m.G1
	cj = 0
	if base.B2i32(g6 == cj)|base.B2i32(ci == cj) != 0 {
		goto bM
	}
	cl = ak
bN:
	g9 = m.G1
	if g9 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hj = m.G1
	if hj == 1 {
		l = aj
		n = u
		o = E
		p = e
		q = 5
		goto a
	}
	a4 = cm
	goto bF
bG:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(a0)))
	gV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ak = gU
	a1 = gV
	ch = gW
	goto bH
bP:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = ck
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ak
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	cm = 0
	goto r
bI:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	ci = g3
	goto bJ
bK:
	g5 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = g5
	goto bL
bM:
	ck = 0
	m.StepsLeft = b - 1
	g7 = Fn5826(m, a2, ak, a1, ck)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bP
	}
	cl = g7
	goto bN
bO:
	cm = cl
	goto r
ac:
	a5 = 0
	hm = m.G1
	if hm == 2 {
		goto bQ
	}
	am = al
	an = a5
	F = a5
bR:
	hu = m.G1
	if hu == 2 {
		goto bS
	}
	g = a5
bT:
	hB = m.G1
	cn = 0
	if base.B2i32(hB == cn)|base.B2i32(g == cn) != 0 {
		goto bU
	}
	ao = am
bV:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(g == 1) != 0 {
		goto bW
	}
	d = ao
bX:
	hH = m.G1
	if hH == 0 {
		goto bY
	}
	G = an
bZ:
	hJ = m.G1
	if G != 0 {
		goto b0
	}
	cp = 1
b1:
	if cp != 0 {
		goto b2
	}
	v = G
b3:
	hN = m.G1
	if hN == 0 {
		goto b4
	}
	a8 = F
b5:
	hP = m.G1
	if hP|a8 == 0 {
		goto b6
	}
	ap = a8
b7:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(g == 3) != 0 {
		goto b8
	}
	aq = v
b9:
	hT = m.G1
	if hT == 0 {
		goto ca
	}
	H = aq
	a9 = ap
cb:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(g == 4) != 0 {
		goto cc
	}
	I = a9
cd:
	hX = m.G1
	if hX == 0 {
		goto ce
	}
	ba = H
cf:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 5) != 0 {
		goto cg
	}
	bb = ba
ch:
	h2 = m.G1
	if bb != 0 {
		goto ci
	}
	ct = 1
cj:
	if ct == 0 {
		ar = d
		goto f
	}
	cu = bb
	cv = I
ck:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(g == 6) != 0 {
		goto cl
	}
	cw = d
cm:
	ar = cw
f:
	h6 = m.G1
	if h6 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ih = m.G1
	if ih == 1 {
		l = al
		n = u
		o = E
		p = e
		q = 6
		goto a
	}
	cy = cx
	goto ad
bQ:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 12
	hq = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(a6)))
	hs = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	am = hr
	an = ht
	F = hs
	goto bR
b:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = k
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = h
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = j
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 12
	cx = 0
	goto s
bS:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	g = hA
	goto bT
bU:
	a7 = 0
	m.StepsLeft = b - 1
	hC = Fn6986(m, am, 2865, a7, a7)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		h = am
		i = an
		j = F
		k = a7
		goto b
	}
	ao = hC
	goto bV
bW:
	m.StepsLeft = b - 1
	hF = Fn5860(m, ao)
	a = m.M
	b = m.StepsLeft
	co = 1
	hG = m.G1
	if hG == co {
		h = ao
		i = an
		j = F
		k = co
		goto b
	}
	d = hF
	goto bX
bY:
	m.StepsLeft = b - 1
	hI = Fn1896(m)
	a = m.M
	b = m.StepsLeft
	G = hI
	goto bZ
b0:
	cp = hJ
	goto b1
b2:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(g == 2) != 0 {
		goto co
	}
	cq = G
cp:
	v = cq
	goto b3
co:
	m.StepsLeft = b - 1
	hL = Fn1892(m)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		h = d
		i = G
		j = F
		k = 2
		goto b
	}
	cq = hL
	goto cp
b4:
	hO = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a8 = base.B2i32(hO != 1)
	goto b5
b6:
	m.StepsLeft = b - 1
	cr = Fn1840(m, v)
	a = m.M
	b = m.StepsLeft
	cs = base.B2i32(cr == 0)
	if cr == 0 {
		H = v
		a9 = cs
		goto cb
	}
	ap = cs
	goto b7
b8:
	m.StepsLeft = b - 1
	hR = Fn5816(m, d)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		h = d
		i = v
		j = ap
		k = 3
		goto b
	}
	aq = hR
	goto b9
ca:
	if aq == 0 {
		cu = aq
		cv = ap
		goto ck
	}
	ar = d
	goto f
cc:
	m.StepsLeft = b - 1
	hV = Fn1845(m, d)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		h = d
		i = H
		j = a9
		k = 4
		goto b
	}
	I = hV
	goto cd
ce:
	hY = base.B2i32(H == I)
	if H == I {
		ar = d
		goto f
	}
	ba = hY
	goto cf
cg:
	m.StepsLeft = b - 1
	h0 = Fn5816(m, d)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		h = d
		i = ba
		j = I
		k = 5
		goto b
	}
	bb = h0
	goto ch
ci:
	ct = h2
	goto cj
cl:
	m.StepsLeft = b - 1
	h4 = Fn5933(m, d)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		h = d
		i = cu
		j = cv
		k = 6
		goto b
	}
	cw = h4
	goto cm
cn:
	cx = ar
	goto s
af:
	m.G0 = s + 16
	m.StepsLeft = b
	return cz
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, cl, cm, cn, co, cp, D, cq, cr, cs, ct, cu, y, d, R, h int32
	var bf, cv, cw, cx, cy, cz, cA, cB, i, cC, cD, bg, l, cE, ar, cF int32
	var as, E, S, cG, bh, at, cH, cI, cJ, cK, cL, T, cM, cN, cO, cP int32
	var U, au, av, aw, cQ, cR, cS, cT, cU, cV, cW, cX, bi, bj, cY, cZ int32
	var bk, c0, c1, c2, c3, c4, c5, c6, V, c7, c8, c9, bl, da, c, db int32
	var F, dc, ax, G, dd, bm, de, W, df, dg, dh, di, dj, X, dk, dl int32
	var dm, dn, j, bn, bo, ay, do, dp, dq, dr, ds, dt, du, az, dv, dw int32
	var bp, bq, Y, aA, dx, br, aB, dy, bs, dz, dA, aC, dB, bt, dC, dD int32
	var dE, dF, bu, Z, aD, aE, dG, dH, bv, dI, aF, dJ, dK, bw, bx, by int32
	var bz, dL, dM, dN, dO, dP, dQ, aa, dR, dS, dT, bA, bB, dU, bC, t int32
	var dV, aG, dW, H, dX, aH, bD, bE, aI, aJ, dY, bF, dZ, d0, d1, d2 int32
	var d3, aK, d4, d5, d6, aL, ab, ac, d7, d8, d9, ea, eb, ec, ed, aM int32
	var ee, ef, bG, eg, bH, eh, ei, aN, ej, bI, ek, el, bJ, bK, em, en int32
	var eo, ep, eq, er, aO, es, et, eu, ev, ew, z, u, ex, ey, ez, eA int32
	var bL, bM, eB, ad, eC, eD, eE, eF, eG, eH, aP, eI, eJ, eK, aQ, ae int32
	var af, eL, eM, eN, eO, eP, eQ, eR, aR, eS, eT, bN, eU, bO, eV, eW int32
	var aS, eX, bP, eY, eZ, bQ, bR, e0, e1, e2, e3, e4, e5, aT, e6, e7 int32
	var e8, e9, fa, f, A, g, fb, bS, fc, fd, fe, ff, fg, I, fh, fi int32
	var fj, fk, fl, aU, aV, aW, ag, bT, fm, fn, fo, fp, fq, fr, fs, bU int32
	var ft, fu, ah, fv, ai, fw, bV, fx, fy, bW, fz, fA, fB, fC, fD, fE int32
	var fF, J, fG, fH, fI, bX, fJ, e, fK, aX, K, fL, bY, fM, aj, fN int32
	var fO, fP, fQ, fR, ak, fS, fT, fU, fV, k, bZ, b0, aY, fW, fX, fY int32
	var fZ, f0, f1, f2, aZ, f3, f4, b1, b2, al, a0, f5, b3, a1, f6, b4 int32
	var f7, f8, a2, f9, b5, ga, gb, gc, gd, b6, am, a3, a4, ge, gf, b7 int32
	var gg, a5, gh, gi, b8, b9, ca, cb, gj, gk, gl, gm, gn, gp, an, gq int32
	var gr, gs, cc, gt, cd, B, gu, gv, L, gw, gx, ce, v, w, n, x int32
	var gy, N, O, C, P, gz, gA, gB, a6, a7, ao, a8, gC, cf, gD, gE int32
	var gF, gG, gH, a9, gI, gJ, gK, ba, ap, aq, gL, gM, gN, gO, gP, gQ int32
	var gR, bb, gS, gT, cg, gU, ch, gV, gW, bc, gX, ci, gY, gZ, cj, ck int32
	var g0, g1, g2, g3, g4, g5, bd, g6, g7, g8, g9, ha, o, p, q, r int32
	var s, hb, hc, hd, he, hf, hg, Q, hh, hi, hj int32
	be = 0
	cl = m.G1
	if cl == 2 {
		goto r
	}
	y = l0
	d = l1
	R = l2
	h = l3
	bf = be
s:
	cv = m.G1
	if cv == 2 {
		goto t
	}
	i = be
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
	l = bf
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	E = y
	S = R
y:
	cG = m.G1
	bh = 0
	if base.B2i32(cG == bh)|base.B2i32(i == bh) != 0 {
		goto z
	}
	c = S
A:
	db = m.G1
	if db == 0 {
		goto B
	}
	F = E
C:
	dc = m.G1
	if dc == 0 {
		goto D
	}
	G = F
E:
	dd = m.G1
	if G != 0 {
		goto F
	}
	bm = 1
G:
	if bm != 0 {
		goto H
	}
	t = G
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	aI = t
	aJ = h
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
M:
	ew = m.G1
	if ew == 0 {
		goto N
	}
	z = aI
	u = aJ
d:
	ex = m.G1
	if ex == 0 {
		goto O
	}
P:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	f = z
	A = c
	g = u
c:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	e = A
U:
	fK = m.G1
	if fK == 0 {
		goto V
	}
	K = d
W:
	fL = m.G1
	if K != 0 {
		goto X
	}
	bY = 1
Y:
	if bY != 0 {
		goto Z
	}
	B = K
aa:
	gu = m.G1
	if gu == 0 {
		goto ab
	}
	ce = B
ac:
	v = f
	w = ce
	n = e
	x = g
b:
	gy = m.G1
	if gy == 0 {
		goto ad
	}
	N = v
	O = w
	C = n
	P = x
e:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
af:
	gB = m.G1
	if gB == 0 {
		goto ag
	}
	a6 = N
	a7 = O
	ao = C
	a8 = P
g:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(i == 7) != 0 {
		goto ah
	}
ai:
	ha = m.G1
	if ha == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	y = cq
	d = cu
	R = cr
	h = cs
	bf = ct
	goto s
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = s
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = l
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 20
	m.StepsLeft = b
	return 0
t:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	i = cB
	goto u
v:
	cD = m.G0
	bg = cD - 16
	m.G0 = bg
	l = bg
	goto w
x:
	if R != 0 {
		f = y
		A = R
		g = h
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+40)))
	if cF != 1 {
		f = y
		A = ar
		g = h
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if as&-3 == 0 {
		f = y
		A = as
		g = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	E = l + 8
	S = as
	goto y
z:
	at = 2
	cH = m.G1
	if cH == at {
		goto ak
	}
	U = S
	au = at
	av = E
	aw = at
al:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto am
	}
	bi = 0
an:
	if base.B2i32(cQ == 0)|base.B2i32(bi == 0) != 0 {
		goto ao
	}
	bk = U
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	da = m.G1
	if da == 1 {
		o = E
		p = d
		q = S
		r = h
		s = 0
		goto a
	}
	c = bl
	goto A
ak:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	cN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cM
	au = cN
	av = cO
	aw = cP
	goto al
ar:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bj
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bl = 0
	goto h
am:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bi = cX
	goto an
ao:
	bj = 0
	m.StepsLeft = b - 1
	cY = Fn4695(m, U, au, av, aw, bj)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto ar
	}
	bk = cY
	goto ap
aq:
	bl = bk
	goto h
B:
	if d == c {
		f = E
		A = c
		g = h
		goto c
	}
	F = base.B2i32(c == 0)
	goto C
D:
	if F != 0 {
		z = F
		u = h
		goto d
	}
	if c&3 != 0 {
		z = F
		u = h
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 5 {
		z = ax
		u = h
		goto d
	}
	G = ax & 3145728
	goto E
F:
	bm = dd
	goto G
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 1) != 0 {
		goto as
	}
	bC = G
at:
	t = bC
	goto I
as:
	W = 0
	df = m.G1
	if df == 2 {
		goto au
	}
	j = c
	bn = W
	bo = W
	ay = W
av:
	do = m.G1
	if do == 2 {
		goto aw
	}
	az = W
ax:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
	Y = bn
	aA = bo
az:
	dx = m.G1
	if Y != 0 {
		goto aA
	}
	br = 1
aB:
	aB = 0
	dy = m.G1
	if base.B2i32(dy == aB)|base.B2i32(az == aB) != 0 {
		goto aC
	}
	bs = aB
aD:
	if bs != 0 {
		goto aE
	}
	aC = aA
aF:
	dB = m.G1
	if dB == 0 {
		goto aG
	}
	Z = Y
	aD = aC
	aE = ay
aH:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(az == 1) != 0 {
		goto aI
	}
	aF = Z
aJ:
	dJ = m.G1
	if dJ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = 1
	dU = m.G1
	if dU == bB {
		o = G
		p = d
		q = c
		r = h
		s = bB
		goto a
	}
	bC = bA
	goto at
au:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(X)))
	dl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j = dk
	bn = dn
	bo = dl
	ay = dm
	goto av
j:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bz
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = by
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bA = 0
	goto i
aw:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	az = du
	goto ax
ay:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	bp = 127
	bq = int32(uint32(dw)>>22) & bp
	Y = base.B2i32(bq != bp)
	aA = bq
	goto az
aA:
	br = dx
	goto aB
aC:
	bs = br
	goto aD
aE:
	m.StepsLeft = b - 1
	dz = Fn1843(m, j)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		bw = Y
		bx = aA
		by = ay
		bz = 0
		goto j
	}
	aC = dz
	goto aF
aG:
	bt = j + 16
	m.StepsLeft = b - 1
	dC = Fn1850(m, aC)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dE&32 != 0 {
		goto aL
	}
	bu = bt
aM:
	Z = bu
	aD = dC
	aE = dD
	goto aH
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dF
	goto aM
aI:
	m.StepsLeft = b - 1
	dH = Fn5814(m, Z, aE, aD)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dI = m.G1
	if dI == bv {
		bw = Z
		bx = aD
		by = aE
		bz = bv
		goto j
	}
	aF = dH
	goto aJ
aK:
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dK&-3145729 | aF
	bA = aF
	goto i
J:
	aG = base.B2i32(t == 1048576)
	if t == 1048576 {
		v = t
		w = d
		n = c
		x = aG
		goto b
	}
	if t == 2097152 {
		goto aN
	}
	bD = t
	bE = aG
aO:
	aI = bD
	aJ = bE
	goto K
aN:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	H = int32(uint32(dW)>>22) & 127
	dX = *(*int32)(unsafe.Add(a, _consts[10]))
	if H == dX {
		v = H
		w = d
		n = c
		x = aG
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	if aH == H {
		v = H
		w = d
		n = c
		x = aH
		goto b
	}
	bD = H
	bE = aH
	goto aO
L:
	bF = 0
	dZ = m.G1
	if dZ == 2 {
		goto aP
	}
	aL = d
	ab = 16917232
	ac = bF
aQ:
	d7 = m.G1
	if d7 == 2 {
		goto aR
	}
	aM = bF
aS:
	ee = m.G1
	if ee == 0 {
		goto aT
	}
aU:
	eg = m.G1
	bH = 0
	if base.B2i32(eg == bH)|base.B2i32(aM == bH) != 0 {
		goto aV
	}
	aN = ab
aW:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aM == 1) != 0 {
		goto aX
	}
aY:
	el = m.G1
	if el == 0 {
		goto aZ
	}
a0:
	ev = m.G1
	if ev == 1 {
		o = aI
		p = d
		q = c
		r = aJ
		s = 2
		goto a
	}
	goto M
aP:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = d4
	ab = d5
	ac = d6
	goto aQ
k:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bK
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ac
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	goto a0
aR:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aM = ed
	goto aS
aT:
	ef = m.G0
	bG = ef - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = ac
	goto aU
aV:
	m.StepsLeft = b - 1
	eh = Fn5722(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bJ = ab
		bK = 0
		goto k
	}
	aN = eh
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn196(m, aL, aN)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ek = m.G1
	if ek == bI {
		bJ = aN
		bK = bI
		goto k
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if u == 0 {
		v = z
		w = d
		n = c
		x = u
		goto b
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ad = ey
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	goto P
l:
	switch c {
	case 0:
		bM = 18650180
		goto a1
	default:
	case 2:
		goto a2
	case 6:
		goto a3
	}
	if c&1 != 0 {
		goto a4
	}
	bL = 18651740
a5:
	bM = bL
a1:
	eB = *(*int32)(unsafe.Add(a, uint32(bM)))
	ad = eB
	goto f
a3:
	eA = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = eA
	goto f
a2:
	ez = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = ez
	goto f
a4:
	bL = 18650108
	goto a5
Q:
	eD = m.G1
	if eD == 2 {
		goto a6
	}
	aQ = c
	ae = 16897614
	af = l
a7:
	eL = m.G1
	if eL == 2 {
		goto a8
	}
	aR = 0
a9:
	eS = m.G1
	if eS == 0 {
		goto ba
	}
bb:
	eU = m.G1
	bO = 0
	if base.B2i32(eU == bO)|base.B2i32(aR == bO) != 0 {
		goto bc
	}
	aS = ae
bd:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aR == 1) != 0 {
		goto be
	}
bf:
	eZ = m.G1
	if eZ == 0 {
		goto bg
	}
bh:
	e9 = m.G1
	if e9 == 1 {
		o = z
		p = d
		q = c
		r = u
		s = 3
		goto a
	}
	goto R
a6:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = eI
	ae = eJ
	af = eK
	goto a7
m:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bR
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = af
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto bh
a8:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	aR = eR
	goto a9
ba:
	eT = m.G0
	bN = eT - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = af
	goto bb
bc:
	m.StepsLeft = b - 1
	eV = Fn5722(m, ae, af)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bQ = ae
		bR = 0
		goto m
	}
	aS = eV
	goto bd
be:
	m.StepsLeft = b - 1
	Fn196(m, aQ, aS)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eY = m.G1
	if eY == bP {
		bQ = aS
		bR = bP
		goto m
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bS = 0
	fc = m.G1
	if fc == 2 {
		goto bi
	}
	aU = 133
	aV = d
	aW = 134
	ag = d
	bT = bS
bj:
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	bU = bS
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	ai = bT
bn:
	fw = m.G1
	bV = 0
	if base.B2i32(fw == bV)|base.B2i32(bU == bV) != 0 {
		goto bo
	}
	bW = ag
bp:
	fz = m.G1
	if fz == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fJ = m.G1
	if fJ == 1 {
		o = f
		p = d
		q = A
		r = g
		s = 4
		goto a
	}
	e = bX
	goto U
bi:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 20
	fg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aU = fh
	aV = fi
	aW = fj
	ag = fk
	bT = fl
	goto bj
br:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ai
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	bX = 0
	goto n
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bU = fs
	goto bl
bm:
	fu = m.G0
	ah = fu - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	fv = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(ah))) = fv
	ai = ah
	goto bn
bo:
	m.StepsLeft = b - 1
	fx = Fn2422(m, aU, aV, aW, ag, ai)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto br
	}
	bW = fx
	goto bp
bq:
	m.G0 = ai + 16
	bX = bW
	goto n
V:
	if e == 0 {
		N = f
		O = d
		C = e
		P = g
		goto e
	}
	if e&3 != 0 {
		N = f
		O = d
		C = e
		P = g
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX&31 != 5 {
		N = f
		O = aX
		C = e
		P = g
		goto e
	}
	K = aX & 3145728
	goto W
X:
	bY = fL
	goto Y
Z:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 5) != 0 {
		goto bs
	}
	cd = K
bt:
	B = cd
	goto aa
bs:
	aj = 0
	fN = m.G1
	if fN == 2 {
		goto bu
	}
	k = e
	bZ = aj
	b0 = aj
	aY = aj
bv:
	fW = m.G1
	if fW == 2 {
		goto bw
	}
	aZ = aj
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	al = bZ
	a0 = b0
bz:
	f5 = m.G1
	if al != 0 {
		goto bA
	}
	b3 = 1
bB:
	a1 = 0
	f6 = m.G1
	if base.B2i32(f6 == a1)|base.B2i32(aZ == a1) != 0 {
		goto bC
	}
	b4 = a1
bD:
	if b4 != 0 {
		goto bE
	}
	a2 = a0
bF:
	f9 = m.G1
	if f9 == 0 {
		goto bG
	}
	am = al
	a3 = a2
	a4 = aY
bH:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(aZ == 1) != 0 {
		goto bI
	}
	a5 = am
bJ:
	gh = m.G1
	if gh == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gt = m.G1
	if gt == 1 {
		o = f
		p = K
		q = e
		r = g
		s = 5
		goto a
	}
	cd = cc
	goto bt
bu:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 16
	fR = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	fT = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	k = fS
	bZ = fV
	b0 = fT
	aY = fU
	goto bv
p:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cb
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ca
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	cc = 0
	goto o
bw:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	aZ = f2
	goto bx
by:
	f4 = *(*int32)(unsafe.Add(a, uint32(k)))
	b1 = 127
	b2 = int32(uint32(f4)>>22) & b1
	al = base.B2i32(b2 != b1)
	a0 = b2
	goto bz
bA:
	b3 = f5
	goto bB
bC:
	b4 = b3
	goto bD
bE:
	m.StepsLeft = b - 1
	f7 = Fn1843(m, k)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		b8 = al
		b9 = a0
		ca = aY
		cb = 0
		goto p
	}
	a2 = f7
	goto bF
bG:
	b5 = k + 16
	m.StepsLeft = b - 1
	ga = Fn1850(m, a2)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(k+12)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if gc&32 != 0 {
		goto bL
	}
	b6 = b5
bM:
	am = b6
	a3 = ga
	a4 = gb
	goto bH
bL:
	gd = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = gd
	goto bM
bI:
	m.StepsLeft = b - 1
	gf = Fn5814(m, am, a4, a3)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	gg = m.G1
	if gg == b7 {
		b8 = am
		b9 = a3
		ca = a4
		cb = b7
		goto p
	}
	a5 = gf
	goto bJ
bK:
	gi = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gi&-3145729 | a5
	cc = a5
	goto o
ab:
	if B == 1048576 {
		v = f
		w = B
		n = e
		x = g
		goto b
	}
	if B != 2097152 {
		a6 = f
		a7 = B
		ao = e
		a8 = g
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(uint32(gv)>>22) & 127
	gw = *(*int32)(unsafe.Add(a, _consts[10]))
	if L == gw {
		v = f
		w = L
		n = e
		x = g
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, _consts[11]))
	if L != gx {
		a6 = f
		a7 = L
		ao = e
		a8 = g
		goto g
	}
	ce = L
	goto ac
ad:
	m.G0 = l + 16
	m.StepsLeft = b
	return n
ae:
	m.StepsLeft = b - 1
	Fn2272(m, C, 5)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		o = N
		p = O
		q = C
		r = P
		s = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cf = 0
	gD = m.G1
	if gD == 2 {
		goto bN
	}
	ba = ao
	ap = 16917232
	aq = cf
bO:
	gL = m.G1
	if gL == 2 {
		goto bP
	}
	bb = cf
bQ:
	gS = m.G1
	if gS == 0 {
		goto bR
	}
bS:
	gU = m.G1
	ch = 0
	if base.B2i32(gU == ch)|base.B2i32(bb == ch) != 0 {
		goto bT
	}
	bc = ap
bU:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(bb == 1) != 0 {
		goto bV
	}
bW:
	gZ = m.G1
	if gZ == 0 {
		goto bX
	}
bY:
	g9 = m.G1
	if g9 == 1 {
		o = a6
		p = a7
		q = ao
		r = a8
		s = 7
		goto a
	}
	goto ai
bN:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(a9)))
	gJ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ba = gI
	ap = gJ
	aq = gK
	goto bO
q:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = ck
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = aq
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	goto bY
bP:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bb = gR
	goto bQ
bR:
	gT = m.G0
	cg = gT - 16
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = aq
	goto bS
bT:
	m.StepsLeft = b - 1
	gV = Fn5722(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		cj = ap
		ck = 0
		goto q
	}
	bc = gV
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn196(m, ba, bc)
	a = m.M
	b = m.StepsLeft
	ci = 1
	gY = m.G1
	if gY == ci {
		cj = bc
		ck = ci
		goto q
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aX, aY, aZ, a0, a1, t, a2, a3, a4, a5, a6, a7, c, d, ax int32
	var x, q, e, a8, a9, ba, bb, bc, bd, be, g, bf, r, bg, Q, R int32
	var h, bh, ay, ab, bi, az, bj, bk, aA, y, S, bl, aB, ac, bm, aC int32
	var aD, T, bn, bo, aE, bp, f, bq, aF, z, U, br, aG, ad, bs, aH int32
	var aI, V, bt, bu, bv, s, bw, bx, aJ, aK, A, ae, B, by, W, af int32
	var ag, bz, bA, bB, ah, bC, aL, bD, ai, bE, aM, aN, C, D, aj, E int32
	var bF, X, ak, al, bG, bH, bI, aO, bJ, aP, bK, Y, Z, aQ, aR, am int32
	var an, ao, ap, aq, bL, F, G, H, I, J, bM, bN, bO, ar, as, at int32
	var au, av, bP, bQ, aa, bR, bS, bT, K, u, L, N, O, P, bU, bV int32
	var bW, aw, aS, aT, aU, aV, aW, bX, bY, bZ, i, j, k, l, n, o int32
	var p, b0, b1, b2, b3, b4, b5, v, b6, b7, b8 int32
	w = 0
	aX = m.G1
	if aX == 2 {
		goto i
	}
	c = l0
	d = l1
	ax = w
	x = w
	q = w
	e = w
j:
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	g = w
l:
	bf = m.G1
	if bf != 0 {
		goto m
	}
	r = base.B2i32(c == d)
n:
	bg = m.G1
	if bg == 0 {
		goto o
	}
	R = r
	h = x
p:
	bh = m.G1
	if R != 0 {
		goto q
	}
	ay = 1
r:
	ab = 0
	bi = m.G1
	if base.B2i32(bi == ab)|base.B2i32(g == ab) != 0 {
		goto s
	}
	az = ab
t:
	if az != 0 {
		goto u
	}
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	T = R
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	f = q
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	V = T
B:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	s = V
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	A = s
	ae = h
	B = e
F:
	by = m.G1
	if by == 0 {
		goto G
	}
	ag = ae
H:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	bB = m.G1
	if bB == 0 {
		goto K
	}
	ah = ag
L:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	C = d
	D = A
	aj = ah
	E = B
N:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	al = aj
P:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	aO = al
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aQ = aO
	aR = f
V:
	am = C
	an = D
	ao = aQ
	ap = aR
	aq = E
f:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	F = am
	G = an
	H = ao
	I = ap
	J = aq
d:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	ar = F
	as = G
	at = H
	au = I
	av = J
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	aa = c
ac:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	K = aa
	u = ar
	L = as
	N = at
	O = au
	P = av
e:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	aw = K
	aS = u
	aT = L
	aU = N
	aV = O
	aW = P
aj:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a2
	d = a7
	ax = a3
	x = a4
	q = a5
	e = a6
	goto j
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = p
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = b
	return 0
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	g = be
	goto l
m:
	r = ax
	goto n
o:
	if r != 0 {
		am = d
		an = r
		ao = x
		ap = q
		aq = e
		goto f
	}
	if c == 0 {
		F = d
		G = r
		H = x
		I = q
		J = e
		goto d
	}
	if c&3 != 0 {
		F = d
		G = r
		H = x
		I = q
		J = e
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&2048 != 0 {
		F = d
		G = r
		H = Q
		I = q
		J = e
		goto d
	}
	R = base.B2i32(Q&16415 != 16389)
	h = Q
	goto p
q:
	ay = bh
	goto r
s:
	az = ay
	goto t
u:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		i = c
		j = d
		k = R
		l = h
		n = q
		o = e
		p = 0
		goto a
	}
	goto v
w:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	y = c + 4
b:
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S == 0 {
		goto an
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if bl&8220 != 0 {
		goto ao
	}
	aC = S
ap:
	aD = aC
aq:
	T = aD
	goto x
g:
	switch c {
	case 0:
		y = 18650180
		goto b
	default:
	case 2:
		goto ar
	case 6:
		goto as
	}
	if c&1 != 0 {
		goto at
	}
	aA = 18651740
au:
	y = aA
	goto b
as:
	y = 18650176
	goto b
ar:
	y = 18650172
	goto b
at:
	aA = 18650108
	goto au
an:
	aD = 0
	goto aq
ao:
	aB = S
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bm&8220 != 0 {
		aB = ac
		goto av
	}
	aC = ac
	goto ap
y:
	m.StepsLeft = b - 1
	bo = Fn580(m, T)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bp = m.G1
	if bp == aE {
		i = c
		j = d
		k = T
		l = h
		n = q
		o = e
		p = aE
		goto a
	}
	f = bo
	goto z
A:
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	z = d + 4
c:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if U == 0 {
		goto aw
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if br&8220 != 0 {
		goto ax
	}
	aH = U
ay:
	aI = aH
az:
	V = aI
	goto B
h:
	switch d {
	case 0:
		z = 18650180
		goto c
	default:
	case 2:
		goto aA
	case 6:
		goto aB
	}
	if d&1 != 0 {
		goto aC
	}
	aF = 18651740
aD:
	z = aF
	goto c
aB:
	z = 18650176
	goto c
aA:
	z = 18650172
	goto c
aC:
	aF = 18650108
	goto aD
aw:
	aI = 0
	goto az
ax:
	aG = U
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bs&8220 != 0 {
		aG = ad
		goto aE
	}
	aH = ad
	goto ay
C:
	m.StepsLeft = b - 1
	bu = Fn580(m, V)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		i = c
		j = d
		k = V
		l = h
		n = f
		o = e
		p = 2
		goto a
	}
	s = bu
	goto D
E:
	if s != f {
		ar = d
		as = s
		at = h
		au = f
		av = e
		goto aa
	}
	if d == 0 {
		K = c
		u = d
		L = s
		N = h
		O = f
		P = e
		goto e
	}
	if d&3 != 0 {
		K = c
		u = d
		L = s
		N = h
		O = f
		P = e
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		K = c
		u = d
		L = s
		N = h
		O = f
		P = e
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = aJ & -2
	A = aK
	ae = aK
	B = aJ
	goto F
G:
	W = ae
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17174016 {
		ah = W
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if af != 0 {
		W = af
		goto aF
	}
	ag = af
	goto H
I:
	m.StepsLeft = b - 1
	Fn2295(m, A, 17174016)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		i = c
		j = d
		k = A
		l = ag
		n = f
		o = B
		p = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aL = d + 20
	if B&1 == 0 {
		goto aG
	}
	ai = aL
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		aw = c
		aS = ai
		aT = A
		aU = ah
		aV = f
		aW = B
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = aM & -2
	C = ai
	D = aN
	aj = aN
	E = aM
	goto N
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	ai = bD
	goto aH
O:
	X = aj
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 17174016 {
		aO = X
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if ak != 0 {
		X = ak
		goto aI
	}
	al = ak
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2295(m, D, 17174016)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		i = c
		j = C
		k = D
		l = al
		n = f
		o = E
		p = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aP = c + 20
	if E&1 == 0 {
		goto aJ
	}
	Y = aP
aK:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Z == 0 {
		am = C
		an = D
		ao = Y
		ap = Z
		aq = E
		goto f
	}
	base.MemoryCopy(m, Y, C, Z)
	aQ = Y
	aR = Z
	goto V
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	Y = bK
	goto aK
W:
	m.StepsLeft = b
	return c
X:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		i = c
		j = F
		k = G
		l = H
		n = I
		o = J
		p = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bQ = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = bQ
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 16801492, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = aa
		j = ar
		k = as
		l = at
		n = au
		o = av
		p = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn2296(m, u, 16785740)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = K
		j = u
		k = L
		l = N
		n = O
		o = P
		p = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn2296(m, aw, 16785740)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = aw
		j = aS
		k = aT
		l = aU
		n = aV
		o = aW
		p = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn644(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, s, as, at, au, av, aw, c, Q, t, R int32
	var u, ax, ay, az, aA, aB, aC, aD, f, aE, aF, S, j, g, aG, aH int32
	var T, U, z, G, e, aI, A, H, I, aJ, V, aK, aL, W, aM, X int32
	var aN, Y, B, h, aO, aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, aY int32
	var aZ, a0, a1, a2, Z, a3, aa, a4, ab, ac, a5, a6, a7, a8, a9, ba int32
	var bb, ad, bc, bd, be, bf, bg, bh, bi, ae, bj, bk, k, J, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, aj, bM, C int32
	var bN, D, bO, bP, bQ, E, bR, v, w, x, bS, bT, bU, K, L, N int32
	var bV, bW, F, bX, bY, bZ, ak, al, O, am, b0, b1, b2, P, b3, b4 int32
	var b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, y, cc, cd, ce int32
	var r int64
	_ = bm
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	Q = i
	t = i
	R = i
	u = i
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	f = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	j = Q
	g = R
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	z = j
	G = t
	e = u
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	I = G
m:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(f == V) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	W = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	B = z
	h = W
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	D = C
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	E = D
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	v = E
	w = h
	x = e
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	K = v
	L = w
	N = x
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	F = c
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ak = F
	al = K
	O = L
	am = N
J:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	P = ak
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = as
	Q = aw
	t = at
	R = au
	u = av
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	f = aD
	goto g
h:
	aF = m.G0
	S = aF + -64
	m.G0 = S
	j = base.B2i32(c == 0)
	g = S
	goto i
j:
	if j != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	if c&3 != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		v = j
		w = t
		x = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	z = U
	G = U
	e = T
	goto k
l:
	A = G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17178776 {
		W = A
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if H != 0 {
		A = H
		goto P
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, z, 17178776)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = c
		n = z
		o = I
		p = e
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if e&1 == 0 {
		goto Q
	}
	Y = X
R:
	B = g + 8
	h = Y
	goto s
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aN
	goto R
t:
	aP = m.G1
	if aP == 2 {
		goto S
	}
	d = B
T:
	aW = m.G1
	if aW == 2 {
		goto U
	}
	Z = i
V:
	a3 = m.G1
	if d != 0 {
		goto W
	}
	aa = 1
X:
	if aa != 0 {
		goto Y
	}
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bM = m.G1
	if bM == aj {
		l = c
		n = B
		o = h
		p = e
		q = aj
		goto a
	}
	C = ai
	goto u
S:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	d = aV
	goto T
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ah
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = d
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ah
	ai = 0
	goto c
U:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = a2
	goto V
W:
	aa = a3
	goto X
Y:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	goto Z
ac:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto af
	}
	ad = ac
ag:
	bc = m.G1
	if bc == 2 {
		goto ah
	}
	ae = ac
ai:
	bj = m.G1
	if bj == 0 {
		goto aj
	}
	J = ad
ak:
	bl = m.G1
	af = 0
	if base.B2i32(bl == af)|base.B2i32(ae == af) != 0 {
		goto al
	}
am:
	bo = m.G1
	if bo == 0 {
		goto an
	}
ao:
	bz = m.G1
	if bz == 1 {
		goto ab
	}
	goto ad
af:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto ag
ap:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	goto ao
ah:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = bi
	goto ai
aj:
	bk = m.G0
	k = bk - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 690
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16848883
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(k))) = 16787615
	J = k
	goto ak
al:
	m.StepsLeft = b - 1
	bm = Fn8087(m, 18620688, 16972695, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	ai = 1
	goto c
v:
	if C == 0 {
		K = C
		L = h
		N = e
		goto D
	}
	D = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	bP = Fn581(m, h, D)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		l = c
		n = D
		o = h
		p = e
		q = 2
		goto a
	}
	E = bP
	goto y
z:
	if E == 0 {
		ak = c
		al = E
		O = h
		am = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16815982)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = c
		n = v
		o = w
		p = x
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bW = *(*int32)(unsafe.Add(a, _consts[15]))
	F = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn2269(m, F, 16787504, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = F
		n = K
		o = L
		p = N
		q = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[15]))
	P = b2
	goto L
M:
	m.StepsLeft = b - 1
	Fn2269(m, P, 16809877, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = P
		n = al
		o = O
		p = am
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn649(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, s, as, at, au, av, aw, c, Q, t, R int32
	var u, ax, ay, az, aA, aB, aC, aD, f, aE, aF, S, j, g, aG, aH int32
	var T, U, z, G, e, aI, A, H, I, aJ, V, aK, aL, W, aM, X int32
	var aN, Y, B, h, aO, aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, aY int32
	var aZ, a0, a1, a2, Z, a3, aa, a4, ab, ac, a5, a6, a7, a8, a9, ba int32
	var bb, ad, bc, bd, be, bf, bg, bh, bi, ae, bj, bk, k, J, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, aj, bM, C int32
	var bN, D, bO, bP, bQ, E, bR, v, w, x, bS, bT, bU, K, L, N int32
	var bV, bW, F, bX, bY, bZ, ak, al, O, am, b0, b1, b2, P, b3, b4 int32
	var b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, y, cc, cd, ce int32
	var r int64
	_ = bm
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	Q = i
	t = i
	R = i
	u = i
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	f = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	j = Q
	g = R
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	z = j
	G = t
	e = u
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	I = G
m:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(f == V) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	W = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	B = z
	h = W
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	D = C
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	E = D
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	v = E
	w = h
	x = e
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	K = v
	L = w
	N = x
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	F = c
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ak = F
	al = K
	O = L
	am = N
J:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	P = ak
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = as
	Q = aw
	t = at
	R = au
	u = av
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	f = aD
	goto g
h:
	aF = m.G0
	S = aF + -64
	m.G0 = S
	j = base.B2i32(c == 0)
	g = S
	goto i
j:
	if j != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	if c&3 != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		v = j
		w = t
		x = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	z = U
	G = U
	e = T
	goto k
l:
	A = G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17178776 {
		W = A
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if H != 0 {
		A = H
		goto P
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, z, 17178776)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = c
		n = z
		o = I
		p = e
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if e&1 == 0 {
		goto Q
	}
	Y = X
R:
	B = g + 8
	h = Y
	goto s
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aN
	goto R
t:
	aP = m.G1
	if aP == 2 {
		goto S
	}
	d = B
T:
	aW = m.G1
	if aW == 2 {
		goto U
	}
	Z = i
V:
	a3 = m.G1
	if d != 0 {
		goto W
	}
	aa = 1
X:
	if aa != 0 {
		goto Y
	}
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bM = m.G1
	if bM == aj {
		l = c
		n = B
		o = h
		p = e
		q = aj
		goto a
	}
	C = ai
	goto u
S:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	d = aV
	goto T
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ah
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = d
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ah
	ai = 0
	goto c
U:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = a2
	goto V
W:
	aa = a3
	goto X
Y:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	goto Z
ac:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto af
	}
	ad = ac
ag:
	bc = m.G1
	if bc == 2 {
		goto ah
	}
	ae = ac
ai:
	bj = m.G1
	if bj == 0 {
		goto aj
	}
	J = ad
ak:
	bl = m.G1
	af = 0
	if base.B2i32(bl == af)|base.B2i32(ae == af) != 0 {
		goto al
	}
am:
	bo = m.G1
	if bo == 0 {
		goto an
	}
ao:
	bz = m.G1
	if bz == 1 {
		goto ab
	}
	goto ad
af:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto ag
ap:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	goto ao
ah:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = bi
	goto ai
aj:
	bk = m.G0
	k = bk - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 918
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16848950
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(k))) = 16787615
	J = k
	goto ak
al:
	m.StepsLeft = b - 1
	bm = Fn8087(m, 18620688, 16972695, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	ai = 1
	goto c
v:
	if C == 0 {
		K = C
		L = h
		N = e
		goto D
	}
	D = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	bP = Fn581(m, h, D)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		l = c
		n = D
		o = h
		p = e
		q = 2
		goto a
	}
	E = bP
	goto y
z:
	if E == 0 {
		ak = c
		al = E
		O = h
		am = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16815982)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = c
		n = v
		o = w
		p = x
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bW = *(*int32)(unsafe.Add(a, _consts[15]))
	F = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn2269(m, F, 16787581, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = F
		n = K
		o = L
		p = N
		q = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[15]))
	P = b2
	goto L
M:
	m.StepsLeft = b - 1
	Fn2269(m, P, 16809877, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = P
		n = al
		o = O
		p = am
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn651(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, s, as, at, au, av, aw, c, Q, t, R int32
	var u, ax, ay, az, aA, aB, aC, aD, f, aE, aF, S, j, g, aG, aH int32
	var T, U, z, G, e, aI, A, H, I, aJ, V, aK, aL, W, aM, X int32
	var aN, Y, B, h, aO, aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, aY int32
	var aZ, a0, a1, a2, Z, a3, aa, a4, ab, ac, a5, a6, a7, a8, a9, ba int32
	var bb, ad, bc, bd, be, bf, bg, bh, bi, ae, bj, bk, k, J, bl, af int32
	var bm, bn, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, aj, bM, C int32
	var bN, D, bO, bP, bQ, E, bR, v, w, x, bS, bT, bU, K, L, N int32
	var bV, bW, F, bX, bY, bZ, ak, al, O, am, b0, b1, b2, P, b3, b4 int32
	var b5, l, n, o, p, q, b6, b7, b8, b9, ca, cb, y, cc, cd, ce int32
	var r int64
	_ = bm
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	Q = i
	t = i
	R = i
	u = i
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	f = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	j = Q
	g = R
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	z = j
	G = t
	e = u
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	I = G
m:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(f == V) != 0 {
		goto n
	}
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	W = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	B = z
	h = W
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	D = C
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	E = D
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	v = E
	w = h
	x = e
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	K = v
	L = w
	N = x
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	F = c
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ak = F
	al = K
	O = L
	am = N
J:
	b0 = m.G1
	if b0 == 0 {
		goto K
	}
	P = ak
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = as
	Q = aw
	t = at
	R = au
	u = av
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	f = aD
	goto g
h:
	aF = m.G0
	S = aF + -64
	m.G0 = S
	j = base.B2i32(c == 0)
	g = S
	goto i
j:
	if j != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	if c&3 != 0 {
		v = j
		w = t
		x = u
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&31 != 12 {
		v = j
		w = t
		x = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	z = U
	G = U
	e = T
	goto k
l:
	A = G
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17178776 {
		W = A
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if H != 0 {
		A = H
		goto P
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, z, 17178776)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = c
		n = z
		o = I
		p = e
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = c + 20
	if e&1 == 0 {
		goto Q
	}
	Y = X
R:
	B = g + 8
	h = Y
	goto s
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aN
	goto R
t:
	aP = m.G1
	if aP == 2 {
		goto S
	}
	d = B
T:
	aW = m.G1
	if aW == 2 {
		goto U
	}
	Z = i
V:
	a3 = m.G1
	if d != 0 {
		goto W
	}
	aa = 1
X:
	if aa != 0 {
		goto Y
	}
Z:
	bB = m.G1
	if bB == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bM = m.G1
	if bM == aj {
		l = c
		n = B
		o = h
		p = e
		q = aj
		goto a
	}
	C = ai
	goto u
S:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	d = aV
	goto T
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ah
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = d
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ah
	ai = 0
	goto c
U:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = a2
	goto V
W:
	aa = a3
	goto X
Y:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto ac
	}
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	goto Z
ac:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto af
	}
	ad = ac
ag:
	bc = m.G1
	if bc == 2 {
		goto ah
	}
	ae = ac
ai:
	bj = m.G1
	if bj == 0 {
		goto aj
	}
	J = ad
ak:
	bl = m.G1
	af = 0
	if base.B2i32(bl == af)|base.B2i32(ae == af) != 0 {
		goto al
	}
am:
	bo = m.G1
	if bo == 0 {
		goto an
	}
ao:
	bz = m.G1
	if bz == 1 {
		goto ab
	}
	goto ad
af:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = bb
	goto ag
ap:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = J
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	goto ao
ah:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ae = bi
	goto ai
aj:
	bk = m.G0
	k = bk - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 973
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16848916
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(k))) = 16787615
	J = k
	goto ak
al:
	m.StepsLeft = b - 1
	bm = Fn8087(m, 18620688, 16972695, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	ai = 1
	goto c
v:
	if C == 0 {
		K = C
		L = h
		N = e
		goto D
	}
	D = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	bP = Fn581(m, h, D)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		l = c
		n = D
		o = h
		p = e
		q = 2
		goto a
	}
	E = bP
	goto y
z:
	if E == 0 {
		ak = c
		al = E
		O = h
		am = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16815982)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = c
		n = v
		o = w
		p = x
		q = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bW = *(*int32)(unsafe.Add(a, _consts[15]))
	F = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn2269(m, F, 16787542, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = F
		n = K
		o = L
		p = N
		q = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[15]))
	P = b2
	goto L
M:
	m.StepsLeft = b - 1
	Fn2269(m, P, 16809877, g)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = P
		n = al
		o = O
		p = am
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, aF, g, e int32
	var f, P, r, D, Q, aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, R int32
	var E, n, aP, aQ, s, aR, aS, t, aT, S, T, aU, aV, b, aW, U int32
	var aX, V, aY, W, X, aZ, Y, a0, Z, aa, i, F, o, ab, a1, a2 int32
	var ac, u, p, a3, a4, a5, q, a6, ad, a7, a8, a9, ba, bb, G, bc int32
	var bd, be, v, H, ae, bf, bg, bh, bi, bj, bk, bl, af, bm, bn, I int32
	var bo, ag, bp, bq, ah, br, bs, bt, bu, bv, bw, bx, J, by, bz, bA int32
	var ai, aj, bB, K, bC, bD, w, bE, ak, bF, bG, al, am, an, bH, bI int32
	var L, bJ, bK, bL, x, bM, ao, bN, bO, c, bP, ap, bQ, bR, aq, N int32
	var ar, bS, O, bT, y, z, A, B, C, bU, bV, bW, bX, bY, bZ, j int32
	var b0, b1, b2 int32
	var as, b3, b4, at, b5, b6, b7 int64
	k = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	g = l0
	e = l1
	f = l2
	P = k
	r = k
	D = k
	Q = k
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	l = k
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	E = P
	n = Q
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	s = E
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	t = s
m:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(l == S) != 0 {
		goto n
	}
	b = r
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	W = t
	X = b
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	Z = W
	aa = X
s:
	i = e
	F = Z
	o = aa
	ab = D
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	u = F
	p = ab
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	q = u
x:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	K = p
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	w = K
B:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	al = q
D:
	am = al
	an = w
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
	L = am
G:
	bJ = m.G1
	if bJ == 0 {
		goto H
	}
	x = L
I:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	c = x
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	aq = f
M:
	N = aq
	ar = c
N:
	bS = m.G1
	if bS == 0 {
		goto O
	}
P:
	O = i
b:
	bT = m.G1
	if bT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = az
	e = aF
	f = aA
	P = aB
	r = aC
	D = aD
	Q = aE
	goto e
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = C
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = n
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 28
	m.StepsLeft = d
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	l = aM
	goto g
h:
	aO = m.G0
	R = aO - 16
	m.G0 = R
	E = base.B2i32(f == 0)
	n = R
	goto i
j:
	if E != 0 {
		O = e
		goto b
	}
	if e != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(e)))
		s = base.B2i32(aQ&32512 == 256)
		goto k
	}
	O = f
	goto b
l:
	if s != 0 {
		W = s
		X = r
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+204))
	t = aS
	goto m
n:
	T = 1
	m.StepsLeft = d - 1
	aU = Fn4142(m, t, T, 36)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == T {
		y = e
		z = t
		A = r
		B = D
		C = 0
		goto a
	}
	b = aU
	goto o
p:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = as
	*(*int64)(unsafe.Add(a, uint32(b+12))) = as
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	U = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = U + 1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = aX << 15
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V | aY&32767
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	i = b
	F = e
	o = b
	ab = V
	goto t
r:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	Z = a0
	aa = Y
	goto s
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	ac = int32(uint32(a2)>>8) & 127
	u = ac
	p = base.B2i32(uint32(ac-14) < 4)
	goto v
w:
	if p == 0 {
		goto R
	}
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+256))
	q = a5
	goto x
R:
	a4 = base.B2i32(u != 46)
	if u != 46 {
		am = a4
		an = p
		goto E
	}
	goto S
y:
	ad = 0
	a7 = m.G1
	if a7 == 2 {
		goto T
	}
	v = 16880278
	H = 21
	ae = ad
U:
	bf = m.G1
	if bf == 2 {
		goto V
	}
	af = ad
W:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	I = ae
Y:
	bo = m.G1
	ag = 0
	if base.B2i32(bo == ag)|base.B2i32(af == ag) != 0 {
		goto Z
	}
	ah = v
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bB = m.G1
	if bB == aj {
		y = i
		z = q
		A = o
		B = p
		C = aj
		goto a
	}
	K = ai
	goto z
T:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	be = *(*int32)(unsafe.Add(a, uint32(G)+8))
	v = bc
	H = bd
	ae = be
	goto U
ac:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	ai = 0
	goto c
V:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	af = bl
	goto W
X:
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	I = bn
	goto Y
Z:
	m.StepsLeft = d - 1
	bp = Fn5826(m, I, v, H, 2)
	a = m.M
	d = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto ac
	}
	ah = bp
	goto aa
ab:
	ai = ah
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	bD = *(*int32)(unsafe.Add(a, _consts[16]))
	w = bD
	goto B
C:
	ak = 1
	m.StepsLeft = d - 1
	bF = Fn6899(m, q, w, ak, n)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == ak {
		y = i
		z = q
		A = o
		B = w
		C = 2
		goto a
	}
	al = bF
	goto D
F:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	L = base.B2i32(bI&32512 != 256)
	goto G
H:
	if L != 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(g)+204))
		x = bL
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	N = f
	ar = bK
	goto N
J:
	ao = 1
	m.StepsLeft = d - 1
	bN = Fn4142(m, x, ao, 36)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == ao {
		y = i
		z = x
		A = o
		B = an
		C = 3
		goto a
	}
	c = bN
	goto K
L:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = at
	*(*int64)(unsafe.Add(a, uint32(c+12))) = at
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	b5 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = ap + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ&32767 | bR<<15
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	aq = c
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = N
	b7 = *(*int64)(unsafe.Add(a, uint32(N)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = b7
	goto P
Q:
	m.G0 = n + 16
	m.StepsLeft = d
	return O
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ag, ah, ai, aj, ak, t, al, am, an, ao, h, u, j, v, ap int32
	var aq, ar, as, at, au, av, k, aw, ax, w, ay, P, x, az, aA, aB int32
	var aC, aD, y, aE, aF, aG, aH, z, G, H, Q, aI, aJ, aK, aL, aM int32
	var aN, aO, R, aP, aQ, aR, I, J, aS, S, aT, aU, T, aV, aW, aX int32
	var aY, aZ, a0, a1, A, a2, a3, a4, U, a5, r, a6, a7, B, a8, a9 int32
	var V, ba, d, bb, W, bc, bd, X, K, be, bf, bg, L, bh, s, e int32
	var f, Y, bi, bj, C, bk, bl, bm, bn, bo, bp, bq, N, br, i, bs int32
	var bt, D, bu, bv, bw, c, bx, Z, aa, by, bz, bA, E, bB, bC, bD int32
	var g, bE, ab, ac, bF, bG, l, n, o, p, q, bH, bI, bJ, bK, bL int32
	var bM, F, bN, bO, bP int32
	var ad, bQ, bR, bS, bT, ae, bU, bV, af, bW, bX int64
	O = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	u = l1
	j = l2
	v = O
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	k = O
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	w = u
h:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(k == P) != 0 {
		goto i
	}
	r = v
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	B = w
l:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	d = B
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	K = j
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
	L = h
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	s = L
	e = d
	f = K
	Y = r
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	C = Y
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto y
	}
	N = s
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	i = N
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	D = C
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
	c = D
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	E = e
H:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 5) != 0 {
		goto I
	}
	g = E
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = al
	u = ao
	j = am
	v = an
	goto d
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = q
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	k = av
	goto f
g:
	if u != 0 {
		s = h
		e = u
		f = j
		Y = v
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+156))
	w = ax
	goto h
i:
	x = 0
	az = m.G1
	if az == 2 {
		goto L
	}
	z = x
	G = x
	H = w
	Q = x
M:
	aI = m.G1
	if aI == 2 {
		goto N
	}
	R = x
O:
	aP = m.G1
	if aP == 0 {
		goto P
	}
	I = H
	J = Q
Q:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(R == S) != 0 {
		goto R
	}
	T = z
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	if a5 == 1 {
		l = h
		n = w
		o = j
		p = v
		q = 0
		goto a
	}
	r = U
	goto j
L:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aE
	G = aF
	H = aG
	Q = aH
	goto M
U:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = J
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	U = 0
	goto b
N:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto O
P:
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	aR = Fn1839(m, H)
	a = m.M
	b = m.StepsLeft
	I = aR
	J = aQ
	goto Q
R:
	m.StepsLeft = b - 1
	aT = Fn5826(m, J, z, G, I)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto U
	}
	T = aT
	goto S
T:
	U = T
	goto b
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+204))
	B = a7
	goto l
m:
	m.StepsLeft = b - 1
	a9 = Fn4142(m, B, 101, 28)
	a = m.M
	b = m.StepsLeft
	V = 1
	ba = m.G1
	if ba == V {
		l = h
		n = B
		o = j
		p = r
		q = V
		goto a
	}
	d = a9
	goto n
o:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ad
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ad
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25856
	bQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bR
	W = *(*int32)(unsafe.Add(a, uint32(h)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = W + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bc&32767 | bd<<15
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	K = X
	goto p
q:
	m.StepsLeft = b - 1
	bf = Fn4476(m, h, r)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		l = h
		n = d
		o = K
		p = r
		q = 2
		goto a
	}
	L = bf
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	m.StepsLeft = b
	return d
u:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(uint32(bj)>>8)&127 - 63
	goto v
w:
	switch C {
	case 0:
	case 1:
		goto V
	default:
		i = s
		goto B
	}
	goto x
V:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bl&-32513 | 26112
	bS = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bT
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bm&32767 | bn<<15
	m.StepsLeft = b
	return e
y:
	m.StepsLeft = b - 1
	bp = Fn817(m, s, e, f)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		l = s
		n = e
		o = f
		p = C
		q = 3
		goto a
	}
	N = bp
	goto z
A:
	m.StepsLeft = b
	return N
C:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+204))
	D = bt
	goto D
E:
	m.StepsLeft = b - 1
	bv = Fn4142(m, D, 43, 36)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		l = i
		n = e
		o = f
		p = D
		q = 4
		goto a
	}
	c = bv
	goto F
G:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	bU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bV
	Z = *(*int32)(unsafe.Add(a, uint32(i)+208))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = Z + aa
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bz&32767 | by<<15
	bA = *(*int32)(unsafe.Add(a, uint32(i)+204))
	E = bA
	goto H
I:
	m.StepsLeft = b - 1
	bC = Fn4142(m, E, 102, 36)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		l = i
		n = E
		o = f
		p = c
		q = 5
		goto a
	}
	g = bC
	goto J
K:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = af
	*(*int64)(unsafe.Add(a, uint32(g+12))) = af
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 26112
	bW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bX
	ab = *(*int32)(unsafe.Add(a, uint32(i)+208))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = ab + ac
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ab
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bF&32767 | bG<<15
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ac
	m.StepsLeft = b
	return g
}
func Fn824(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aZ, a0, a1, a2, a3, l, a4, a5, a6, a7, a8, a9, b, y, an int32
	var z, g, h, ba, bb, bc, bd, be, bf, bg, p, bh, bi, q, bj, V int32
	var bk, W, bl, ao, bm, A, bn, bo, bp, B, C, r, bq, ap, br, bs int32
	var e, bt, bu, bv, aq, ar, D, X, as, Y, E, Z, at, aa, au, av int32
	var aw, ab, ax, ay, ac, ad, i, n, bw, F, ae, bx, by, az, bz, j int32
	var bA, aA, bB, G, H, bC, aB, af, bD, ag, aC, aD, aE, bE, I, ah int32
	var ai, bF, bG, bH, f, s, t, u, v, w, bI, bJ, bK, bL, J, aF int32
	var aG, aH, aI, aJ, bM, bN, aK, aL, d, aM, x, aN, aO, aP, bO, bP int32
	var bQ, aj, K, bR, bS, bT, aQ, bU, aR, aS, L, bV, aT, aU, bW, N int32
	var O, P, Q, R, S, T, bX, bY, bZ, b0, b1, b2, o, b3, b4, b5 int32
	var ak, aV, b6, U, b7, b8, b9, al, aW, aX, ca, aY, am int64
	k = 0
	aZ = m.G1
	if aZ == 2 {
		goto d
	}
	b = l0
	y = k
	an = k
	z = k
	g = k
	h = k
e:
	ba = m.G1
	if ba == 2 {
		goto f
	}
	p = k
g:
	bh = m.G1
	if bh == 0 {
		goto h
	}
	q = an
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	B = y
	C = q
	r = z
k:
	bq = m.G1
	ap = 0
	if base.B2i32(bq == ap)|base.B2i32(p == ap) != 0 {
		goto l
	}
	e = C
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	ac = B
	ad = r
	i = g
	n = h
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	F = ac
	ae = ad
q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
	j = F
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	G = j
	H = ae
v:
	bC = m.G1
	if bC == 0 {
		goto w
	}
	I = b
	ah = G
	ai = H
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	f = I
	s = ah
	t = e
	u = ai
	v = i
	w = n
a:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	J = f
	aF = s
	aG = t
	aH = u
	aI = v
	aJ = w
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	aL = aF
E:
	d = J
	aM = aL
	x = aG
	aN = aH
	aO = aI
	aP = aJ
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	aj = aM
	K = aN
H:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
J:
	bT = m.G1
	if bT != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aQ <= 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	aR = aQ
M:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aR + 1
	L = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = L
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bV + L
	aT = aS
N:
	aU = aT
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = a4
	y = a9
	an = a5
	z = a6
	g = a7
	h = a8
	goto e
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = S
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = c
	return 0
f:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	p = bg
	goto g
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	q = bi
	goto i
j:
	switch q {
	case 0:
	case 1:
		f = b
		s = y
		t = q
		u = z
		v = g
		w = h
		goto a
	default:
		d = b
		aM = y
		x = q
		aN = z
		aO = g
		aP = h
		goto F
	}
	V = -1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if bk&64 != 0 {
		aU = V
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bl) < uint32(W) {
		goto Q
	}
R:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = base.B2i32(A == 0)
	if A == 0 {
		f = b
		s = bn
		t = A
		u = V
		v = g
		w = h
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	B = bp
	C = A
	r = bo
	goto k
Q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(W-1))))
	bm = base.B2i32(ao != 10)
	if ao != 10 {
		f = b
		s = bm
		t = W
		u = V
		v = g
		w = h
		goto a
	}
	goto R
l:
	m.StepsLeft = c - 1
	br = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, b, C, B)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		N = b
		O = B
		P = C
		Q = r
		R = g
		S = h
		T = 0
		goto b
	}
	e = br
	goto m
n:
	bu = base.B2i32(e == 0)
	if e == 0 {
		f = b
		s = bu
		t = e
		u = r
		v = g
		w = h
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv + 1
	aq = b + 248
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = 0
	ak = *(*int64)(unsafe.Add(a, uint32(aq)))
	if D == X {
		am = ak
		goto c
	}
	as = D & 3
	if 4 <= uint32(D) {
		goto S
	}
	aW = ak
	at = X
T:
	aa = ar + at
	aX = aW
	au = as
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aY = (aX ^ ca) * 1099511628211
	av = 1
	aw = au - av
	if aw != 0 {
		aa = aa + av
		aX = aY
		au = aw
		goto U
	}
	am = aY
c:
	*(*int64)(unsafe.Add(a, uint32(aq))) = am
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = ab
	ad = ax
	i = ay
	n = base.B2i32(ax < ay)
	goto o
S:
	aV = ak
	Y = X
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = ar + Y
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(E))))
	U = 1099511628211
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	al = ((((aV^b6)*U^b7)*U^b8)*U ^ b9) * U
	Z = Y + 4
	if D&-4 != Z {
		aV = al
		Y = Z
		goto V
	}
	if as == 0 {
		am = al
		goto c
	}
	aW = al
	at = Z
	goto T
p:
	if n != 0 {
		G = ac
		H = ad
		goto v
	}
	F = i<<3 + 12
	ae = 0
	goto q
r:
	m.StepsLeft = c - 1
	by = Fn2867(m, F)
	a = m.M
	c = m.StepsLeft
	az = 1
	bz = m.G1
	if bz == az {
		N = b
		O = F
		P = e
		Q = ae
		R = i
		S = n
		T = az
		goto b
	}
	j = by
	goto s
t:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bB))) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i << 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	goto u
w:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H + aB
	*(*int32)(unsafe.Add(a, uint32(H<<2+G+12))) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = base.B2i32(bD != aB)
	if ag == 0 {
		goto W
	}
	aE = af
X:
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	I = bE
	ah = aE
	ai = ag
	goto x
W:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(af+71))))
	aD = base.B2i32(aC&1 == 0)
	if aC&1 == 0 {
		J = b
		aF = aD
		aG = e
		aH = ag
		aI = i
		aJ = n
		goto C
	}
	aE = aD
	goto X
y:
	m.StepsLeft = c - 1
	Fn2269(m, I, 16846484, 0)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		N = I
		O = ah
		P = e
		Q = ai
		R = i
		S = n
		T = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bJ
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+240)))
	bL = bK | 64
	*(*uint16)(unsafe.Add(a, uint32(f)+240)) = uint16(bL)
	m.StepsLeft = c
	return -1
D:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(J)+240)))
	aK = bN & 57343
	*(*uint16)(unsafe.Add(a, uint32(J)+240)) = uint16(aK)
	aL = aK
	goto E
G:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aj = bQ
	K = bP
	goto H
I:
	m.StepsLeft = c - 1
	Fn830(m, d, aj, K, 8001)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		N = d
		O = aj
		P = x
		Q = K
		R = aO
		S = aP
		T = 3
		goto b
	}
	goto J
K:
	aT = K
	goto N
L:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aR = bU
	goto M
P:
	m.StepsLeft = c
	return aU
}
func Fn1006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b9, ca, cb, cc, cd, k, ce, cf, cg, ch, ci, cj, l, n, aJ int32
	var an, B, aK, ck, cl, cm, cn, co, cp, cq, j, cr, aL, ao, N, C int32
	var cs, aM, O, ct, cu, cv, cw, cx, P, cy, cz, cA, cB, h, o, D int32
	var aN, cC, cD, cE, cF, cG, cH, cI, ap, cJ, p, cK, cL, aO, aP, aQ int32
	var Q, R, cM, aq, aR, cN, aS, cO, cP, cQ, aT, cR, aU, S, T, cS int32
	var cT, ar, cU, aV, cV, cW, aW, aX, aY, aZ, cX, cY, cZ, c0, c1, c2 int32
	var U, c3, c4, c5, a0, c6, d, c7, V, c8, c9, da, db, dc, W, dd int32
	var de, df, dg, i, q, E, a1, dh, di, dj, dk, dl, dm, dn, as, do int32
	var r, dp, dq, a2, a3, a4, X, Y, dr, at, a5, ds, a6, dt, du, dv int32
	var a7, dw, a8, Z, aa, dx, dy, au, dz, a9, dA, dB, ba, bb, bc, bd int32
	var dC, dD, dE, dF, dG, dH, ab, dI, dJ, dK, be, bf, dL, e, dM, ac int32
	var dN, dO, av, F, ad, dP, aw, ax, dQ, dR, ay, dS, az, G, s, dT int32
	var dU, dV, dW, dX, bg, ae, H, dY, dZ, d0, d1, d2, d3, aA, d4, d5 int32
	var d6, f, bh, c, d7, d8, d9, ea, eb, ec, ed, bi, ee, bj, ef, eg int32
	var I, bk, bl, bm, bn, bo, bp, bq, t, br, bs, bt, eh, bu, bv, ei int32
	var af, ej, ek, aB, bw, ag, el, em, en, ah, bx, eo, by, ep, bz, aC int32
	var eq, er, es, et, eu, bA, ev, ew, bB, bC, ex, ey, ez, eA, eB, eC int32
	var eD, bD, eE, eF, bE, eG, aD, ai, eH, bF, aE, aF, bG, eI, J, eJ int32
	var eK, aj, eL, bH, aG, eM, bI, K, bJ, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, bK, eV, eW, eX, eY, eZ, bL, e0, e1, L, bM, bN, bO, bP, bQ int32
	var bR, bS, u, bT, bU, bV, e2, bW, bX, e3, ak, e4, e5, aH, bY, al int32
	var e6, e7, e8, bZ, b0, b1, e9, fa, fb, fc, fd, fe, ff, aI, fg, fh int32
	var fi, b2, fj, am, fk, b3, b4, b5, fl, b6, b7, b8, fm, fn, fo, v int32
	var w, x, y, z, fp, fq, fr, fs, ft, fu, A, fv, fw, fx int32
	var fy int64
	g = 0
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	l = l0
	n = l1
	aJ = g
	an = g
	B = g
	aK = g
s:
	ck = m.G1
	if ck == 2 {
		goto t
	}
	j = g
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	N = aJ
	C = aK
w:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(j == aM) != 0 {
		goto x
	}
	d = an
y:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	e = n
A:
	dM = m.G1
	if dM != 0 {
		goto B
	}
	ac = base.B2i32(e == d)
C:
	dN = m.G1
	if dN == 0 {
		goto D
	}
	F = ac
	ad = B
E:
	dP = m.G1
	if dP == 0 {
		goto F
	}
	ax = ad
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	ay = ax
f:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	G = F
	s = ay
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
M:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
c:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	ae = e
	H = G
P:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	am = ae
R:
	fk = m.G1
	if fk == 0 {
		goto S
	}
T:
	b3 = am
	b4 = H
	b5 = s
U:
	fl = m.G1
	if fl == 0 {
		goto V
	}
	b6 = b3
	b7 = b4
	b8 = b5
W:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
Y:
	fo = m.G1
	if fo == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = ce
	n = cj
	aJ = cf
	an = cg
	B = ch
	aK = ci
	goto s
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = z
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = C
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 24
	m.StepsLeft = b
	return 0
t:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	j = cq
	goto u
v:
	aL = m.G0
	ao = aL - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = n
	N = aL
	C = ao
	goto w
x:
	O = 0
	ct = m.G1
	if ct == 2 {
		goto aa
	}
	h = l
	o = 17277820
	D = O
	aN = O
ab:
	cC = m.G1
	if cC == 2 {
		goto ac
	}
	ap = O
ad:
	cJ = m.G1
	if cJ != 0 {
		goto ae
	}
	p = base.B2i32(h == 0)
af:
	cK = m.G1
	if cK == 0 {
		goto ag
	}
	aQ = O
	Q = D
	R = p
ah:
	cM = m.G1
	if cM == 0 {
		goto ai
	}
aj:
	cN = m.G1
	aS = 0
	if base.B2i32(cN == aS)|base.B2i32(ap == aS) != 0 {
		goto ak
	}
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	S = Q
	T = R
d:
	cS = m.G1
	if cS == 0 {
		goto ap
	}
	ar = o
aq:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ap == 1) != 0 {
		goto ar
	}
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c6 = m.G1
	if c6 == 1 {
		v = n
		w = N
		x = an
		y = B
		z = 0
		goto a
	}
	d = a0
	goto y
aa:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	cz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h = cy
	o = cz
	D = cB
	aN = cA
	goto ab
h:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aZ
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = h
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aX
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a0 = 0
	goto g
ac:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ap = cI
	goto ad
ae:
	p = aN
	goto af
ag:
	if p != 0 {
		S = D
		T = p
		goto d
	}
	if h&3 != 0 {
		S = D
		T = p
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if cL&31 != 12 {
		S = D
		T = p
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aP = aO & -2
	aQ = aP
	Q = aO
	R = aP
	goto ah
ai:
	aq = aQ
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == aq {
		goto an
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aq+52)))
	if aR != 0 {
		aq = aR
		goto au
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2295(m, R, o)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		aW = o
		aX = Q
		aY = R
		aZ = 0
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aT = h + 20
	if Q&1 != 0 {
		goto av
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cR
aw:
	a0 = aU
	goto g
av:
	aU = aT
	goto aw
ap:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = cT
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2296(m, h, ar)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cV = m.G1
	if cV == aV {
		aW = ar
		aX = S
		aY = T
		aZ = aV
		goto h
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = 0
	c8 = m.G1
	if c8 == 2 {
		goto ax
	}
	i = n
	q = 17277820
	E = V
	a1 = V
ay:
	dh = m.G1
	if dh == 2 {
		goto az
	}
	as = V
aA:
	do = m.G1
	if do != 0 {
		goto aB
	}
	r = base.B2i32(i == 0)
aC:
	dp = m.G1
	if dp == 0 {
		goto aD
	}
	a4 = V
	X = E
	Y = r
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
aG:
	ds = m.G1
	a6 = 0
	if base.B2i32(ds == a6)|base.B2i32(as == a6) != 0 {
		goto aH
	}
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
aK:
	dv = m.G1
	if dv == 0 {
		goto aL
	}
	Z = X
	aa = Y
e:
	dx = m.G1
	if dx == 0 {
		goto aM
	}
	au = q
aN:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(as == 1) != 0 {
		goto aO
	}
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = 1
	dL = m.G1
	if dL == bf {
		v = n
		w = N
		x = d
		y = B
		z = bf
		goto a
	}
	e = be
	goto A
ax:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	df = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	i = dd
	q = de
	E = dg
	a1 = df
	goto ay
j:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bd
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bb
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	be = 0
	goto i
az:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	as = dn
	goto aA
aB:
	r = a1
	goto aC
aD:
	if r != 0 {
		Z = E
		aa = r
		goto e
	}
	if i&3 != 0 {
		Z = E
		aa = r
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if dq&31 != 12 {
		Z = E
		aa = r
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	a3 = a2 & -2
	a4 = a3
	X = a2
	Y = a3
	goto aE
aF:
	at = a4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == at {
		goto aK
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if a5 != 0 {
		at = a5
		goto aR
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2295(m, Y, q)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ba = q
		bb = X
		bc = Y
		bd = 0
		goto j
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	a7 = i + 20
	if X&1 != 0 {
		goto aS
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = dw
aT:
	be = a8
	goto i
aS:
	a8 = a7
	goto aT
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	au = dy
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2296(m, i, au)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dA = m.G1
	if dA == a9 {
		ba = au
		bb = Z
		bc = aa
		bd = a9
		goto j
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ac = N
	goto C
D:
	if ac != 0 {
		b3 = e
		b4 = ac
		b5 = B
		goto U
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av
	F = av
	ad = base.B2i32(av == 0)
	goto E
F:
	if ad != 0 {
		ay = ad
		goto f
	}
	aw = F & 3
	if aw != 0 {
		ay = aw
		goto f
	}
	ax = aw
	goto G
H:
	m.StepsLeft = b - 1
	Fn2743(m, l, F)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		v = e
		w = F
		x = d
		y = ax
		z = 2
		goto a
	}
	goto I
J:
	fy = *(*int64)(unsafe.Add(a, uint32(e)+8))
	az = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fy
	G = az
	s = base.B2i32(az == 0)
	goto K
L:
	if s != 0 {
		goto c
	}
	if G&3 != 0 {
		goto c
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn2743(m, l, G)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		v = e
		w = G
		x = d
		y = s
		z = 3
		goto a
	}
	goto c
O:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(dX)
	bg = 16
	ae = e + bg
	H = d + bg
	goto P
Q:
	dZ = m.G1
	if dZ == 2 {
		goto aU
	}
	f = ae
	bh = g
	c = H
aV:
	d7 = m.G1
	if d7 == 2 {
		goto aW
	}
	bi = g
aX:
	ee = m.G1
	if ee == 0 {
		goto aY
	}
	ah = bh
	bx = g
aZ:
	eo = m.G1
	if bx != 0 {
		goto a0
	}
	by = 1
a1:
	if by != 0 {
		goto a2
	}
	b1 = ah
a3:
	e9 = m.G1
	if e9 == 0 {
		b2 = b1
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fj = m.G1
	if fj == 1 {
		v = ae
		w = H
		x = d
		y = s
		z = 4
		goto a
	}
	am = b2
	goto R
aU:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	f = d5
	bh = d6
	c = d4
	goto aV
a4:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = c
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ah
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 12
	b2 = 0
	goto k
aW:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bi = ed
	goto aX
aY:
	if c == f {
		goto l
	}
	bj = f + 4
	ef = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.StepsLeft = b - 1
	eg = Fn5407(m, c, ef)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(bj)))
	if I <= 0 {
		goto m
	}
	bk = 12
	bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(f+bk)))
	bn = 8
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(f+bn)))
	bq = 0
	if I != 1 {
		goto a5
	}
	bw = bq
a6:
	ag = bw << 2
	el = *(*int32)(unsafe.Add(a, uint32(ag+bp)))
	*(*int32)(unsafe.Add(a, uint32(bo+ag))) = el
	em = *(*int32)(unsafe.Add(a, uint32(ag+bm)))
	*(*int32)(unsafe.Add(a, uint32(ag+bl))) = em
m:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = I
l:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = 0
	bx = en
	goto aZ
a5:
	t = 0
	br = bq
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = t + bo
	bt = t + bp
	eh = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = eh
	bu = t + bl
	bv = t + bm
	ei = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ei
	af = 4
	ej = *(*int32)(unsafe.Add(a, uint32(bt+af)))
	*(*int32)(unsafe.Add(a, uint32(bs+af))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(bv+af)))
	*(*int32)(unsafe.Add(a, uint32(bu+af))) = ek
	aB = br + 2
	if I&2147483646 != aB {
		t = t + 8
		br = aB
		goto a7
	}
	if I&1 == 0 {
		goto m
	}
	bw = aB
	goto a6
a0:
	by = eo
	goto a1
a2:
	ep = m.G1
	bz = 0
	if base.B2i32(ep == bz)|base.B2i32(bi == bz) != 0 {
		goto a8
	}
a9:
	eZ = m.G1
	if eZ != 0 {
		goto ba
	}
	if c == f {
		goto n
	}
	bL = f + 4
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.StepsLeft = b - 1
	e1 = Fn5407(m, c, e0)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(bL)))
	if L <= 0 {
		goto o
	}
	bM = 12
	bN = *(*int32)(unsafe.Add(a, uint32(c+bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(f+bM)))
	bP = 8
	bQ = *(*int32)(unsafe.Add(a, uint32(c+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(f+bP)))
	bS = 0
	if L != 1 {
		goto bb
	}
	bY = bS
bc:
	al = bY << 2
	e6 = *(*int32)(unsafe.Add(a, uint32(al+bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ+al))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(al+bO)))
	*(*int32)(unsafe.Add(a, uint32(al+bN))) = e7
o:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = L
n:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e8 != 0 {
		goto bd
	}
	bZ = -5
be:
	b0 = bZ
bf:
	b1 = b0
	goto a3
a8:
	aC = 0
	eq = m.G1
	if eq == 2 {
		goto bg
	}
	bB = aC
	bC = aC
bh:
	ex = m.G1
	if ex == 2 {
		goto bi
	}
	bD = aC
bj:
	eE = m.G1
	if eE == 0 {
		goto bk
	}
	aD = bB
	ai = bC
bl:
	eH = m.G1
	if eH == 0 {
		goto bm
	}
	aG = aD
bn:
	eM = m.G1
	bI = 0
	if base.B2i32(eM == bI)|base.B2i32(bD == bI) != 0 {
		goto bo
	}
p:
	eO = m.G1
	if eO == 0 {
		goto bp
	}
q:
	eY = m.G1
	if eY == 1 {
		goto a4
	}
	goto a9
bg:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bA)))
	ew = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = ev
	bC = ew
	goto bh
bq:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bJ
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ai
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	goto q
bi:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bD = eD
	goto bj
bk:
	eF = m.G0
	bE = eF - 16
	m.G0 = bE
	eG = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = base.B2i32(eG == 0)
	ai = bE
	goto bl
bm:
	if aD != 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, _consts[17]))
	if bF == 0 {
		goto br
	}
	J = bF
bs:
	if J == 0 {
		aj = J
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if eJ != 0 {
		aj = J
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(J+328)))
	bH = eK
bt:
	aG = bH
	goto bn
b:
	m.StepsLeft = b - 1
	eL = Fn2724(m, aj)
	a = m.M
	b = m.StepsLeft
	bH = eL
	goto bt
br:
	aE = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aE
	aF = 0
	if aE == aF {
		aj = aF
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if bG == 0 {
		aj = aF
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	J = eI
	goto bs
bo:
	K = 1
	bJ = 0
	m.StepsLeft = b - 1
	Fn2852(m, aG, K, K, K, bJ, K)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == K {
		goto bq
	}
	goto p
bp:
	m.G0 = ai + 16
	goto q
ba:
	b0 = ah
	goto bf
bb:
	u = 0
	bT = bS
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = u + bQ
	bV = u + bR
	e2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = e2
	bW = u + bN
	bX = u + bO
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = e3
	ak = 4
	e4 = *(*int32)(unsafe.Add(a, uint32(bV+ak)))
	*(*int32)(unsafe.Add(a, uint32(bU+ak))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(bX+ak)))
	*(*int32)(unsafe.Add(a, uint32(bW+ak))) = e5
	aH = bT + 2
	if L&2147483646 != aH {
		u = u + 8
		bT = aH
		goto bu
	}
	if L&1 == 0 {
		goto o
	}
	bY = aH
	goto bc
bd:
	bZ = 0
	goto be
S:
	if am != 0 {
		b6 = am
		b7 = H
		b8 = s
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	goto T
V:
	m.G0 = C + 16
	m.StepsLeft = b
	return l
X:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		v = b6
		w = b7
		x = d
		y = b8
		z = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1025(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b7, b8, b9, ca, cb, j, cc, cd, ce, cf, cg, ch, D, aj, ak int32
	var E, aP, F, ci, e, cj, ck, cl, cm, cn, co, cp, h, cq, aQ, G int32
	var cr, cs, ct, cu, cv, H, cw, cx, cy, cz, f, k, w, aR, cA, cB int32
	var cC, cD, cE, cF, cG, al, cH, l, cI, cJ, aS, aT, aU, I, J, cK int32
	var am, aV, cL, aW, cM, cN, cO, aX, cP, aY, K, L, cQ, cR, an, cS int32
	var aZ, cT, cU, a0, a1, a2, a3, cV, cW, cX, cY, cZ, c0, N, c1, c2 int32
	var c3, a4, c4, b, c5, a5, d, O, c6, c7, a6, a7, P, Q, n, c8 int32
	var a8, c9, da, ao, x, y, db, a9, dc, dd, de, df, dg, ba, dh, di int32
	var R, bb, dj, ap, dk, dl, dm, dn, do, dp, dq, dr, bc, ds, dt, aq int32
	var du, bd, dv, dw, ar, dx, dy, dz, dA, dB, dC, be, dD, dE, dF, bf int32
	var bg, dG, S, dH, dI, dJ, T, dK, as, dL, dM, dN, bh, bi, at, au int32
	var U, bj, bk, bl, V, bm, W, g, X, av, bn, bo, aw, bp, bq, ax int32
	var ay, br, bs, bt, bu, bv, bw, bx, by, bz, bA, dO, bB, bC, bD, dP int32
	var bE, bF, dQ, dR, bG, dS, bH, dT, dU, bI, dV, dW, dX, dY, bJ, dZ int32
	var d0, bK, d1, d2, d3, d4, bL, bM, d5, d6, z, Y, Z, A, az, bN int32
	var d7, d8, aA, B, aa, C, aB, ab, d9, aC, ea, eb, ec, ed, ee, ac int32
	var ef, eg, eh, ei, ad, aD, bO, bP, ej, ek, el, em, en, eo, ep, bQ int32
	var eq, er, es, aE, aF, et, bR, eu, ev, bS, ew, ex, ey, ez, eA, eB int32
	var eC, ae, eD, eE, eF, bT, eG, af, eH, eI, ag, eJ, eK, eL, eM, eN int32
	var eO, bU, eP, eQ, aG, ah, eR, eS, eT, eU, eV, eW, eX, aH, eY, bV int32
	var eZ, e0, aI, e1, e2, bW, e3, bX, bY, e4, e5, e6, e7, e8, e9, bZ int32
	var fa, fb, fc, fd, aJ, aK, aL, aM, ai, aN, fe, b0, b1, b2, b3, b4 int32
	var b5, ff, fg, aO, fh, fi, fj, o, p, q, r, s, t, u, fk, fl int32
	var fm, fn, fo, fp, v, fq, fr, fs int32
	var b6 int64
	_ = e2
	i = 0
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	D = l0
	aj = i
	ak = i
	E = i
	aP = i
	F = i
o:
	ci = m.G1
	if ci != 0 {
		goto p
	}
	e = 2
q:
	cj = m.G1
	if cj == 2 {
		goto r
	}
	h = i
s:
	cq = m.G1
	aQ = 0
	if base.B2i32(cq == aQ)|base.B2i32(h == aQ) != 0 {
		goto t
	}
	b = D
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	d = aj
	O = ak
w:
	c6 = m.G1
	if c6 == 0 {
		goto x
	}
	P = O
	Q = E
	n = F
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	x = P
	y = Q
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	S = d
C:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	T = S
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	B = T
	aa = x
	C = y
	aB = e
	ab = n
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	af = aB
I:
	eH = m.G1
	if eH == 0 {
		goto J
	}
	ag = b
K:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
M:
	aJ = ag
	aK = B
	aL = aa
	aM = C
	ai = af
	aN = ab
d:
	fe = m.G1
	if fe == 0 {
		goto N
	}
	b0 = aJ
	b1 = aK
	b2 = aL
	b3 = aM
	b4 = ai
	b5 = aN
O:
	ff = m.G1
	if ff == 0 {
		goto P
	}
	aO = b0
Q:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	fj = m.G1
	if fj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = cc
	aj = ch
	ak = cd
	E = ce
	aP = cf
	F = cg
	goto o
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = u
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 24
	m.StepsLeft = c
	return 0
p:
	e = aP
	goto q
r:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	h = cp
	goto s
t:
	G = 0
	cr = m.G1
	if cr == 2 {
		goto U
	}
	f = D
	k = 17277820
	w = G
	aR = G
V:
	cA = m.G1
	if cA == 2 {
		goto W
	}
	al = G
X:
	cH = m.G1
	if cH != 0 {
		goto Y
	}
	l = base.B2i32(f == 0)
Z:
	cI = m.G1
	if cI == 0 {
		goto aa
	}
	aU = G
	I = w
	J = l
ab:
	cK = m.G1
	if cK == 0 {
		goto ac
	}
ad:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(al == aW) != 0 {
		goto ae
	}
af:
	cN = m.G1
	if cN == 0 {
		goto ag
	}
ah:
	cO = m.G1
	if cO == 0 {
		goto ai
	}
	K = I
	L = J
c:
	cQ = m.G1
	if cQ == 0 {
		goto aj
	}
	an = k
ak:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(al == 1) != 0 {
		goto al
	}
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c4 = m.G1
	if c4 == 1 {
		o = D
		p = aj
		q = ak
		r = E
		s = e
		t = F
		u = 0
		goto a
	}
	b = a4
	goto u
U:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	cx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f = cw
	k = cx
	w = cz
	aR = cy
	goto V
f:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a1
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a4 = 0
	goto e
W:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	al = cG
	goto X
Y:
	l = aR
	goto Z
aa:
	if l != 0 {
		K = w
		L = l
		goto c
	}
	if f&3 != 0 {
		K = w
		L = l
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ&31 != 12 {
		K = w
		L = l
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aT = aS & -2
	aU = aT
	I = aS
	J = aT
	goto ab
ac:
	am = aU
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k == am {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(am+52)))
	if aV != 0 {
		am = aV
		goto ao
	}
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn2295(m, J, k)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		a0 = k
		a1 = I
		a2 = J
		a3 = 0
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aX = f + 20
	if I&1 != 0 {
		goto ap
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cP
aq:
	a4 = aY
	goto e
ap:
	aY = aX
	goto aq
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	an = cR
	goto ak
al:
	m.StepsLeft = c - 1
	Fn2296(m, f, an)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	cT = m.G1
	if cT == aZ {
		a0 = an
		a1 = K
		a2 = L
		a3 = aZ
		goto f
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = a5
	O = base.B2i32(a5 == 2)
	goto w
x:
	if O != 0 {
		b0 = b
		b1 = d
		b2 = O
		b3 = E
		b4 = e
		b5 = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7 & -2
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = base.B2i32(a7 <= a6)
	Q = a6
	n = a7
	goto y
z:
	if P != 0 {
		aJ = b
		aK = d
		aL = P
		aM = Q
		ai = e
		aN = n
		goto d
	}
	a8 = d + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c9&32 != 0 {
		goto ar
	}
	ao = a8
as:
	x = ao + n
	y = ao + Q
	goto A
ar:
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	ao = da
	goto as
B:
	a9 = 0
	dc = m.G1
	if dc == 2 {
		goto at
	}
	R = d
	bb = a9
au:
	dj = m.G1
	if dj != 0 {
		goto av
	}
	ap = 0
aw:
	dk = m.G1
	dl = m.G1
	if dl == 2 {
		goto ax
	}
	bc = a9
ay:
	if base.B2i32(dk == 0)|base.B2i32(bc == 0) != 0 {
		goto az
	}
	aq = R
aA:
	du = m.G1
	if du == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = 1
	dG = m.G1
	if dG == bg {
		o = b
		p = d
		q = x
		r = y
		s = e
		t = n
		u = bg
		goto a
	}
	S = bf
	goto C
aC:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(be))) = R
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ap
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bf = 0
	goto g
at:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	di = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	R = dh
	bb = di
	goto au
av:
	ap = bb
	goto aw
ax:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bc = dr
	goto ay
az:
	m.StepsLeft = c - 1
	ds = Fn1843(m, R)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aC
	}
	aq = ds
	goto aA
aB:
	if aq < 0 {
		ar = ap
		goto h
	}
	bd = aq & 16777215
	dv = *(*int32)(unsafe.Add(a, _consts[20]))
	if dv <= bd {
		ar = 0
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[21])))
	ar = dw
h:
	bf = ar
	goto g
D:
	m.StepsLeft = c - 1
	dI = Fn1883(m, y, x, S)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		o = b
		p = S
		q = x
		r = y
		s = e
		t = n
		u = 2
		goto a
	}
	T = dI
	goto E
F:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dL | 1
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bh = dN - as
	if T < bh {
		goto aD
	}
	bi = bh
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + bi
	at = b + 16
	au = 0
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if U <= au {
		goto i
	}
	bj = U & 3
	bk = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if 4 <= uint32(U) {
		goto aF
	}
	bp = au
aG:
	bq = bp << 2
	ax = bl + bq
	ay = bq + bk
	br = bj
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs
	*(*int32)(unsafe.Add(a, uint32(ay))) = bs
	bt = 4
	bu = br - 1
	if bu != 0 {
		ax = ax + bt
		ay = ay + bt
		br = bu
		goto aH
	}
i:
	bv = 4
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	if bw == 0 {
		goto aI
	}
	if bv <= bw {
		goto aJ
	}
	bA = b + 24
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = 16
	m.StepsLeft = c - 1
	bC = Fn8130(m, dO, bB)
	a = m.M
	c = m.StepsLeft
	if bC == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC
	bD = b + 28
	dP = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = c - 1
	bE = Fn8130(m, dP, bB)
	a = m.M
	c = m.StepsLeft
	if bE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
aK:
	*(*int32)(unsafe.Add(a, uint32(at))) = bv
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 1
	bG = 0
aL:
	if bG != 0 {
		goto aM
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if dU != 1 {
		goto aN
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = dY
aO:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	z = bJ
	Y = d0
aP:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if A < z {
		aJ = b
		aK = z
		aL = Y
		aM = Z
		ai = e
		aN = A
		goto d
	}
	if Y < A {
		goto aQ
	}
	az = A
aR:
	bN = Z + 16
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if d7&32 != 0 {
		goto aS
	}
	aA = bN
aT:
	B = az - z
	aa = az
	C = z + aA
	aB = aA
	ab = A
	goto G
aD:
	bi = T
	goto aE
aF:
	V = 0
	bm = au
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = V + bl
	g = -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	X = V + bk
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	av = 4
	*(*int32)(unsafe.Add(a, uint32(W+av))) = g
	*(*int32)(unsafe.Add(a, uint32(X+av))) = g
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(W+bn))) = g
	*(*int32)(unsafe.Add(a, uint32(X+bn))) = g
	bo = 12
	*(*int32)(unsafe.Add(a, uint32(W+bo))) = g
	*(*int32)(unsafe.Add(a, uint32(X+bo))) = g
	aw = bm + av
	if U&2147483644 != aw {
		V = V + 16
		bm = aw
		goto aU
	}
	if bj == 0 {
		goto i
	}
	bp = aw
	goto aG
j:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	z = bM + bL
	Y = d6 + bM
	goto aP
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2 - d3
	d4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = d4
	goto j
b:
	bF = b + 24
	dQ = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = c - 1
	Fn8128(m, dQ)
	a = m.M
	c = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.StepsLeft = c - 1
	Fn8128(m, dR)
	a = m.M
	c = m.StepsLeft
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(bF))) = b6
	*(*int64)(unsafe.Add(a, uint32(at))) = b6
	bG = -5
	goto aL
aI:
	bx = 16
	m.StepsLeft = c - 1
	by = Fn8127(m, bx)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+24))) = by
	m.StepsLeft = c - 1
	bz = Fn8127(m, bx)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bz
	if by == 0 {
		goto b
	}
	if bz != 0 {
		goto aK
	}
	goto b
aM:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if dT != 0 {
		bJ = bH
		goto aO
	}
	bL = bH
	goto j
aQ:
	az = Y
	goto aR
aS:
	d8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	aA = d8
	goto aT
H:
	aC = 0
	ea = m.G1
	if ea == 2 {
		goto aV
	}
	ad = C
	aD = B
	bO = aC
	bP = aC
aW:
	ej = m.G1
	if ej == 2 {
		goto aX
	}
	bQ = aC
aY:
	eq = m.G1
	if eq == 0 {
		goto aZ
	}
	aE = bO
	aF = bP
a0:
	et = m.G1
	bR = 0
	if base.B2i32(et == bR)|base.B2i32(bQ == bR) != 0 {
		goto a1
	}
	bS = ad
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eG = m.G1
	if eG == 1 {
		o = b
		p = B
		q = aa
		r = C
		s = aB
		t = ab
		u = 3
		goto a
	}
	af = bT
	goto I
aV:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ef
	aD = eg
	bO = ei
	bP = eh
	goto aW
a4:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aE
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bT = 0
	goto k
aX:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bQ = ep
	goto aY
aZ:
	er = *(*int32)(unsafe.Add(a, _consts[22]))
	es = *(*int32)(unsafe.Add(a, _consts[5]))
	aE = es
	aF = er
	goto a0
a1:
	m.StepsLeft = c - 1
	eu = Fn5801(m, aE, ad, aD, aF)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto a4
	}
	bS = eu
	goto a2
a3:
	bT = bS
	goto k
J:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = eI
	goto K
L:
	eK = m.G1
	if eK == 2 {
		goto a5
	}
	aG = af
	ah = ag
a6:
	eR = m.G1
	if eR == 2 {
		goto a7
	}
	aH = 0
a8:
	eY = m.G1
	bV = 0
	if base.B2i32(eY == bV)|base.B2i32(aH == bV) != 0 {
		goto a9
	}
	aI = ah
ba:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aH == 1) != 0 {
		goto bb
	}
l:
	fd = m.G1
	if fd == 1 {
		o = ag
		p = B
		q = aa
		r = C
		s = af
		t = ab
		u = 4
		goto a
	}
	goto M
a5:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bU)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aG = eP
	ah = eQ
	goto a6
m:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bY
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aG
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	goto l
a7:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aH = eX
	goto a8
a9:
	m.StepsLeft = c - 1
	eZ = Fn1843(m, ah)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bX = ah
		bY = 0
		goto m
	}
	aI = eZ
	goto ba
bb:
	m.StepsLeft = c - 1
	e2 = Fn1872(m, aG, aI)
	a = m.M
	c = m.StepsLeft
	bW = 1
	e3 = m.G1
	if e3 == bW {
		bX = aI
		bY = bW
		goto m
	}
	goto l
N:
	m.StepsLeft = c
	return ai
P:
	fg = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = fg
	goto Q
R:
	m.StepsLeft = c - 1
	Fn2269(m, aO, 16794616, 0)
	a = m.M
	c = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		o = aO
		p = b1
		q = b2
		r = b3
		s = b4
		t = b5
		u = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1031(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, bv, bw, bx, by, j, bz, bA, bB, bC, bD, bE, bF, D, E int32
	var aq, ar, F, t, u, bG, bH, bI, bJ, bK, bL, bM, v, bN, aK, G int32
	var bO, bP, bQ, bR, bS, H, bT, bU, bV, bW, g, n, w, aL, bX, bY int32
	var bZ, b0, b1, b2, b3, as, b4, o, b5, b6, aM, aN, aO, I, J, b7 int32
	var at, aP, b8, aQ, b9, ca, cb, aR, cc, aS, K, L, cd, ce, au, cf int32
	var aT, cg, ch, aU, aV, aW, aX, ci, cj, ck, cl, cm, cn, N, co, cp int32
	var cq, aY, cr, c, cs, aZ, e, O, ct, cu, a0, a1, cv, k, p, h int32
	var cw, cx, a2, a3, av, cy, aw, cz, cA, cB, cC, cD, ax, cE, cF, cG int32
	var P, a4, ay, cH, cI, cJ, cK, cL, cM, cN, Q, cO, cP, a5, x, cQ int32
	var a6, cR, cS, y, cT, R, cU, S, cV, cW, cX, T, cY, a7, cZ, c0 int32
	var U, c1, c2, c3, az, c4, c5, c6, aA, aB, aC, c7, c8, c9, da, db int32
	var dc, aD, dd, de, df, a8, dg, dh, a9, di, ba, bb, q, V, z, dj int32
	var bc, dk, bd, dl, be, bf, W, X, f, r, A, dm, B, dn, bg, s int32
	var bh, bi, do, dp, Y, dq, Z, bj, bk, bl, d, aa, aE, ab, ac, ad int32
	var bm, aF, aG, ae, aH, aI, dr, ds, dt, bn, af, ag, ah, C, du, bo int32
	var bp, bq, br, bs, bt, dv, dw, aJ, dx, dy, dz, ai, aj, ak, al, am int32
	var an, ao, ap, dA, dB, dC, dD, dE, dF, l, dG, dH, dI int32
	i = 0
	bu = m.G1
	if bu == 2 {
		goto n
	}
	D = l0
	E = i
	aq = i
	ar = i
	F = i
	t = i
	u = i
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	v = i
q:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(v == aK) != 0 {
		goto r
	}
	c = ar
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	e = D
	O = aq
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	k = E
	p = O
	h = F
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	av = k
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	ba = e
	bb = p
C:
	q = ba
	V = av
	z = bb
b:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	W = q
	X = V
	f = z
	r = t
	A = u
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	ae = W
	aH = X
	aI = h
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(v == 2) != 0 {
		goto H
	}
	bn = r
I:
	af = ae
	ag = aH
	ah = aI
	C = bn
c:
	du = m.G1
	if du == 0 {
		goto J
	}
	bo = af
	bp = ag
	bq = f
	br = ah
	bs = C
	bt = A
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aJ = bo
M:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(v == 3) != 0 {
		goto N
	}
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = bz
	E = bA
	aq = bF
	ar = bB
	F = bC
	t = bD
	u = bE
	goto o
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ap
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ao
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	m.StepsLeft = b
	return 0
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	v = bM
	goto q
r:
	G = 0
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	g = D
	n = 17277820
	w = G
	aL = G
R:
	bX = m.G1
	if bX == 2 {
		goto S
	}
	as = G
T:
	b4 = m.G1
	if b4 != 0 {
		goto U
	}
	o = base.B2i32(g == 0)
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	aO = G
	I = w
	J = o
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	aQ = 0
	if base.B2i32(b8 == aQ)|base.B2i32(as == aQ) != 0 {
		goto aa
	}
ab:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	K = I
	L = J
d:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	au = n
ag:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(as == 1) != 0 {
		goto ah
	}
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		ai = D
		aj = E
		ak = aq
		al = ar
		am = F
		an = t
		ao = u
		ap = 0
		goto a
	}
	c = aY
	goto s
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g = bT
	n = bU
	w = bW
	aL = bV
	goto R
h:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aX
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aV
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	aY = 0
	goto g
S:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto T
U:
	o = aL
	goto V
W:
	if o != 0 {
		K = w
		L = o
		goto d
	}
	if g&3 != 0 {
		K = w
		L = o
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b6&31 != 12 {
		K = w
		L = o
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aN = aM & -2
	aO = aN
	I = aM
	J = aN
	goto X
Y:
	at = aO
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == at {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aP != 0 {
		at = aP
		goto ak
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2295(m, J, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aU = n
		aV = I
		aW = J
		aX = 0
		goto h
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aR = g + 20
	if I&1 != 0 {
		goto al
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cc
am:
	aY = aS
	goto g
al:
	aS = aR
	goto am
af:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	au = ce
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2296(m, g, au)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cg = m.G1
	if cg == aT {
		aU = au
		aV = K
		aW = L
		aX = aT
		goto h
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aZ
	O = base.B2i32(aZ == 2)
	goto u
v:
	if O != 0 {
		bo = e
		bp = E
		bq = O
		br = F
		bs = t
		bt = u
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cu & -2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = int32(uint32(a0)>>22) & 127
	cv = *(*int32)(unsafe.Add(a, _consts[23]))
	k = a1
	p = a0
	h = base.B2i32(a1 == cv)
	goto w
x:
	if h != 0 {
		q = e
		V = k
		z = p
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[24]))
	if cx == k {
		q = e
		V = k
		z = p
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[25]))
	a3 = base.B2i32(a2 == k)
	if a2 == k {
		q = e
		V = a3
		z = p
		goto b
	}
	av = a3
	goto y
z:
	aw = 0
	cz = m.G1
	if cz == 2 {
		goto an
	}
	P = e
	a4 = aw
	ay = aw
ao:
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	Q = aw
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	x = a4
as:
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(Q == a6) != 0 {
		goto at
	}
	y = P
au:
	cT = m.G1
	if cT != 0 {
		goto av
	}
	R = base.B2i32(y == -1)
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	T = y
ay:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(Q == 1) != 0 {
		goto az
	}
aA:
	c0 = m.G1
	if c0 == 0 {
		goto aB
	}
	U = T
i:
	c1 = m.G1
	if c1 == 0 {
		goto aC
	}
	az = U
aD:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(Q == 2) != 0 {
		goto aE
	}
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
j:
	a8 = 1
	dg = m.G1
	if dg == a8 {
		ai = e
		aj = av
		ak = p
		al = c
		am = h
		an = t
		ao = u
		ap = a8
		goto a
	}
	goto A
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)))
	cF = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	P = cE
	a4 = cG
	ay = cF
	goto ao
e:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aC
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto j
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	Q = cN
	goto aq
ar:
	cP = m.G0
	a5 = cP - 16
	m.G0 = a5
	x = a5
	goto as
at:
	m.StepsLeft = b - 1
	cR = Fn1843(m, P)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aA = P
		aB = ay
		aC = 0
		goto e
	}
	y = cR
	goto au
av:
	R = ay
	goto aw
ax:
	if R != 0 {
		cX = *(*int32)(unsafe.Add(a, _consts[14]))
		T = cX
		goto ay
	}
	if 3 <= uint32(y) {
		goto aH
	}
aI:
	m.G0 = x + 16
	goto j
aH:
	m.StepsLeft = b - 1
	S = Fn1850(m, y)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if cV != 1 {
		U = S
		goto i
	}
	m.StepsLeft = b - 1
	cW = Fn1840(m, S)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		U = S
		goto i
	}
	goto aI
az:
	m.StepsLeft = b - 1
	Fn2269(m, T, 16794853, 0)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cZ = m.G1
	if cZ == a7 {
		aA = T
		aB = R
		aC = a7
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[26]))
	az = c3
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2269(m, az, 16808292, x)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aA = az
		aB = R
		aC = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = a9
	bb = di
	goto C
D:
	bc = q + 16
	if z&8192 != 0 {
		goto aJ
	}
	bd = bc
aK:
	dl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = dl - be
	W = base.B2i32(bf <= 0)
	X = bd
	f = bf
	r = 2
	A = be
	goto E
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dk
	goto aK
F:
	if W != 0 {
		af = W
		ag = X
		ah = h
		C = r
		goto c
	}
	B = X + A
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bg = (dn - 43) & 253
	s = base.B2i32(bg == 0)
	if bg != 0 {
		goto aL
	}
	bh = 4
aM:
	if uint32(f) < uint32(bh) {
		d = s
		aa = h
		goto f
	}
	bi = s + B
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if do != 48 {
		d = s
		aa = h
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if dp != 120 {
		d = s
		aa = h
		goto f
	}
	Y = s | 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(B+Y))))
	Z = base.I32_extend8_s(dq)
	if uint32(Z-103) < 4294967290 {
		goto aN
	}
	bj = Y
aO:
	if uint32(Z-71) < 4294967290 {
		goto aP
	}
	bk = Y
aQ:
	if uint32(Z-58) < 4294967286 {
		goto aR
	}
	bl = Y
aS:
	d = bl
	aa = Z
f:
	aE = base.B2i32(uint32(f) <= uint32(d))
	if uint32(f) <= uint32(d) {
		af = d
		ag = aE
		ah = aa
		C = r
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	if 4294967285 < uint32(base.I32_extend8_s(ab)-58) {
		goto k
	}
	switch ab&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		af = d
		ag = aE
		ah = ab
		C = r
		goto c
	}
aL:
	bh = 3
	goto aM
aN:
	bj = s
	goto aO
aP:
	bk = bj
	goto aQ
aR:
	bl = bk
	goto aS
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	if uint32(f) <= uint32(d) {
		aF = d
		aG = aE
		goto l
	}
	ac = d
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+B))))
	if 4294967285 < uint32(base.I32_extend8_s(ad)-58) {
		goto m
	}
	switch ad&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto m
	default:
		aF = ac
		aG = ad
	}
l:
	ae = aF
	aH = aG
	aI = ab
	goto G
aU:
	aF = f
	aG = ad
	goto l
m:
	bm = ac + 1
	if bm < f {
		ac = bm
		goto aT
	}
	goto aU
H:
	m.StepsLeft = b - 1
	ds = Fn1052(m, c, 16, ae)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ai = ae
		aj = aH
		ak = f
		al = c
		am = aI
		an = r
		ao = A
		ap = 2
		goto a
	}
	bn = ds
	goto I
J:
	m.StepsLeft = b
	return C
L:
	dw = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = dw
	goto M
N:
	m.StepsLeft = b - 1
	Fn2269(m, aJ, 16794616, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		ai = aJ
		aj = bp
		ak = bq
		al = c
		am = br
		an = bs
		ao = bt
		ap = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bi, bj, bk, bl, bm, q, bn, bo, bp, bq, br, bs, bt, c, X int32
	var e, aE, aF, y, z, bu, bv, bw, bx, by, bz, bA, h, bB, bC, aG int32
	var s, d, bD, bE, aH, aI, Y, i, f, bF, J, Z, aa, bG, aJ, bH int32
	var bI, aK, bJ, aL, bK, A, K, g, t, bL, aM, B, ab, ac, L, aN int32
	var bM, aO, ad, aP, bN, bO, bP, aQ, N, ae, af, O, P, bQ, ag, bR int32
	var bS, bT, bU, bV, u, bW, bX, bY, bZ, b0, b1, ah, ai, aj, Q, aR int32
	var aS, b2, b3, b4, b5, b6, b7, b8, aT, b9, ca, ak, aU, al, am, cb int32
	var aV, cc, cd, aW, ce, cf, cg, ch, ci, cj, ck, v, cl, cm, cn, aX int32
	var aY, co, aZ, cp, an, a0, ao, ap, aq, cq, cr, cs, ar, ct, C, w int32
	var D, E, F, cu, cv, cw, a1, as, at, au, av, cx, cy, R, cz, cA int32
	var cB, G, S, T, U, V, cC, a2, cD, cE, a3, aw, ax, ay, az, cF int32
	var cG, W, cH, cI, cJ, aA, a4, a5, a6, a7, cK, aB, cL, cM, cN, cO int32
	var cP, a8, cQ, cR, H, a9, cS, cT, cU, cV, cW, cX, cY, aC, cZ, c0 int32
	var ba, I, bb, c1, c2, bc, c3, c4, c5, c6, aD, c7, bd, c8, c9, be int32
	var bf, da, db, dc, dd, de, df, bg, dg, dh, di, dj, dk, j, k, l int32
	var n, o, p, dl, dm, dn, do, dp, dq, r, dr, ds, dt int32
	var bh int64
	x = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	c = l0
	X = l1
	e = l2
	aE = x
	aF = x
	y = x
	z = x
h:
	bu = m.G1
	if bu == 2 {
		goto i
	}
	h = x
j:
	bB = m.G1
	if bB == 0 {
		goto k
	}
	s = aE
	d = aF
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	Y = s
	i = y
	f = z
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	aa = Y
p:
	bG = m.G1
	aJ = 0
	if base.B2i32(bG == aJ)|base.B2i32(h == aJ) != 0 {
		goto q
	}
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	aK = aa
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	g = e
	t = aK
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	af = c
	O = t
	P = i
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aZ = af
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	a0 = aZ
B:
	ao = a0
	ap = O
	aq = P
C:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	ar = g
E:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	C = ao
	w = ar
	D = ap
	E = aq
	F = f
b:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	a1 = C
	as = w
	at = D
	au = E
	av = F
J:
	cx = m.G1
	if cx == 0 {
		goto K
	}
	R = a1
L:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	cB = m.G1
	if cB == 0 {
		goto O
	}
	G = R
	S = as
	T = at
	U = au
	V = av
c:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
Q:
	cE = m.G1
	if cE == 0 {
		goto R
	}
	a3 = G
	aw = S
	ax = T
	ay = U
	az = V
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
	W = a3
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 6) != 0 {
		goto V
	}
W:
	cJ = m.G1
	if cJ == 0 {
		goto X
	}
	aA = W
	a4 = aw
	a5 = ax
	a6 = ay
	a7 = az
Y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
aa:
	dk = m.G1
	if dk == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 28
	bm = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	br = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bn
	X = bt
	e = bo
	aE = bp
	aF = bq
	y = br
	z = bs
	goto h
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = p
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = o
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 28
	m.StepsLeft = b
	return 0
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	h = bA
	goto j
k:
	bC = m.G0
	aG = bC - 32
	m.G0 = aG
	s = base.B2i32(e == 0)
	d = aG
	goto l
m:
	if s != 0 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	if e&3 != 0 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bE&31 != 12 {
		C = c
		w = e
		D = s
		E = y
		F = z
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = aH & -2
	Y = aI
	i = aH
	f = aI
	goto n
o:
	J = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17884984 {
		aK = J
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if Z != 0 {
		J = Z
		goto ac
	}
	aa = Z
	goto p
q:
	m.StepsLeft = b - 1
	Fn2295(m, f, 17884984)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		j = c
		k = e
		l = aa
		n = i
		o = f
		p = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aL = e + 20
	if i&1 == 0 {
		goto ad
	}
	A = aL
ae:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K&1 == 0 {
		a1 = c
		as = A
		at = K
		au = i
		av = f
		goto J
	}
	if c < 0 {
		G = c
		S = A
		T = K
		U = i
		V = f
		goto c
	}
	g = A
	t = K
	goto v
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	A = bK
	goto ae
w:
	if c == 0 {
		goto af
	}
	if c != 1 {
		G = c
		S = g
		T = t
		U = i
		V = f
		goto c
	}
	aM = 2
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	if B == aM {
		ac = aM
		L = B
		goto d
	}
	ab = B >> 1
	if ab == 0 {
		ao = ab
		ap = t
		aq = B
		goto C
	}
	ac = ab
	L = B
d:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16974672
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	aN = 0
	if t&16 == aN {
		goto ag
	}
	aQ = aN
	N = t
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ
	ae = N & 64
	if ae != 0 {
		a3 = ae
		aw = g
		ax = N
		ay = L
		az = f
		goto S
	}
	af = ae
	O = N
	P = L
	goto x
af:
	ac = 2
	L = i
	goto d
ag:
	bM = m.G0
	aO = 16
	ad = bM - aO
	m.G0 = ad
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aP
	bN = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	bO = Fn6862(m, bN)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + aO
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = base.B2i32(base.B2i32(bO != 0) != 0)
	N = bP
	goto ah
y:
	ag = 0
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	ah = 846
	ai = d
	aj = 847
	Q = d
	aR = ag
	aS = ag
aj:
	b2 = m.G1
	if b2 == 2 {
		goto ak
	}
	aT = ag
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	al = aR
	am = aS
an:
	cb = m.G1
	aV = 0
	if base.B2i32(cb == aV)|base.B2i32(aT == aV) != 0 {
		goto ao
	}
	aW = Q
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 1
	co = m.G1
	if co == aY {
		j = af
		k = g
		l = O
		n = P
		o = f
		p = aY
		goto a
	}
	aZ = aX
	goto z
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 24
	bV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ah = bW
	ai = bX
	aj = bY
	Q = bZ
	aR = b1
	aS = b0
	goto aj
ar:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = al
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	aX = 0
	goto e
ak:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aT = b8
	goto al
am:
	ca = m.G0
	ak = ca - 16
	m.G0 = ak
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aU
	al = aU
	am = ak
	goto an
ao:
	m.StepsLeft = b - 1
	cc = Fn2425(m, al, ah, ai, aj, Q)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ar
	}
	aW = cc
	goto ap
aq:
	m.G0 = am + 16
	aX = aW
	goto e
A:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if an != 0 {
		aA = an
		a4 = g
		a5 = O
		a6 = P
		a7 = f
		goto Y
	}
	a0 = an
	goto B
D:
	m.StepsLeft = b - 1
	cr = Fn1271(m, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		j = ao
		k = g
		l = ap
		n = aq
		o = f
		p = 2
		goto a
	}
	ar = cr
	goto E
F:
	m.G0 = d + 32
	m.StepsLeft = b
	return ar
G:
	m.StepsLeft = b - 1
	Fn2296(m, w, 16834021)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		j = C
		k = w
		l = D
		n = E
		o = F
		p = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cy = *(*int32)(unsafe.Add(a, _consts[27]))
	R = cy
	goto L
M:
	m.StepsLeft = b - 1
	Fn2269(m, R, 16780489, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		j = R
		k = as
		l = at
		n = au
		o = av
		p = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	a2 = 1
	m.StepsLeft = b - 1
	Fn6875(m, G, 0, a2)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == a2 {
		j = G
		k = S
		l = T
		n = U
		o = V
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cG = *(*int32)(unsafe.Add(a, _consts[28]))
	W = cG
	goto U
V:
	m.StepsLeft = b - 1
	Fn2269(m, W, 16798255, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		j = W
		k = aw
		l = ax
		n = ay
		o = az
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aB = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	H = aA
	a9 = aB
at:
	cS = m.G1
	if cS == 2 {
		goto au
	}
	aC = aB
av:
	cZ = m.G1
	if cZ == 0 {
		goto aw
	}
	I = a9
	bb = aB
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
az:
	c2 = m.G1
	bc = 0
	if base.B2i32(c2 == bc)|base.B2i32(aC == bc) != 0 {
		goto aA
	}
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	aD = I
aF:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto aG
	}
aH:
	c9 = m.G1
	if c9 == 0 {
		goto aI
	}
aJ:
	dj = m.G1
	if dj == 1 {
		j = aA
		k = a4
		l = a5
		n = a6
		o = a7
		p = 7
		goto a
	}
	goto aa
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	cR = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	H = cQ
	a9 = cR
	goto at
f:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bf
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = H
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto aJ
au:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aC = cY
	goto av
aw:
	c0 = m.G0
	ba = c0 - 16
	m.G0 = ba
	I = ba
	bb = base.B2i32(4294967287 < uint32(H-9))
	goto ax
ay:
	if bb != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2289(m, 16882316, I)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		be = I
		bf = 0
		goto f
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	c6 = Fn2403(m)
	a = m.M
	b = m.StepsLeft
	aD = c6
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2418(m, aD, H)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c8 = m.G1
	if c8 == bd {
		be = aD
		bf = bd
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1330(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, eI, eJ, eK, eL, eM, Q, eN, eO, eP, eQ, eR, eS, c, b3, b4 int32
	var b5, b6, b7, eT, eU, eV, eW, eX, eY, eZ, Y, b8, b9, Z, bf, aa int32
	var e0, ca, aB, s, e1, ab, e2, e3, bg, cb, e4, e5, cc, cd, e6, aC int32
	var bh, bi, bj, e7, ce, R, ac, aD, ad, cf, e8, e9, ae, fa, fb, cg int32
	var fc, fd, af, fe, aE, aF, ch, ci, cj, ff, fg, ck, l, G, t, aG int32
	var fh, fi, bk, cl, cm, cn, fj, bl, fk, bm, co, cp, fl, fm, bn, cq int32
	var cr, cs, fn, fo, ct, S, H, T, bo, cu, cv, I, cw, cx, cy, cz int32
	var cA, fp, aH, ag, j, fq, ah, fr, ai, fs, aj, ak, ft, cB, fu, aI int32
	var fv, fw, fx, fy, cC, fz, aJ, fA, fB, fC, fD, cD, fE, aK, fF, fG int32
	var fH, fI, cE, fJ, aL, fK, fL, fM, fN, cF, cG, cH, cI, J, cJ, cK int32
	var cL, cM, fO, fP, fQ, fR, fS, cN, d, e, f, fT, cO, fU, cP, fV int32
	var cQ, fW, cR, fX, cS, fY, cT, fZ, cU, f0, cV, f1, cW, f2, cX, f3 int32
	var cY, f4, cZ, f5, c0, f6, c1, f7, c2, f8, c3, f9, c4, ga, c5, gb int32
	var c6, gc, bp, bq, aM, br, o, c7, gd, x, u, ge, p, c8, gf, gg int32
	var c9, gh, gi, da, gj, gk, db, gl, gm, dc, gn, gp, dd, gq, gr, de int32
	var df, gs, gt, dg, dh, bs, aN, y, z, gu, gv, bt, gw, di, gx, bu int32
	var gy, gz, bv, gA, gB, bw, gC, gD, bx, gE, gF, by, gG, gH, A, bz int32
	var dj, dk, bA, dl, dm, al, am, dn, do, aO, gI, B, an, gJ, gK, bB int32
	var dp, dq, gL, gM, dr, gN, bC, ds, dt, aP, aQ, aR, gO, du, gP, gQ int32
	var bD, aS, ao, aT, ap, gR, dv, gS, dw, bE, bF, bG, bH, aq, gT, dx int32
	var gU, gV, U, gW, aU, aV, dy, dz, dA, dB, gX, gY, dC, n, K, v int32
	var aW, gZ, g0, bI, dD, dE, dF, g1, bJ, g2, bK, dG, dH, g3, g4, bL int32
	var dI, dJ, dK, g5, g6, dL, V, L, W, bM, dM, dN, N, dO, dP, dQ int32
	var dR, dS, g7, aX, ar, k, g8, as, g9, at, ha, au, av, hb, dT, hc int32
	var aY, hd, he, hf, hg, dU, hh, aZ, hi, hj, hk, hl, dV, hm, a0, hn int32
	var ho, hp, hq, dW, hr, a1, hs, ht, hu, hv, dX, dY, dZ, d0, O, d1 int32
	var d2, d3, d4, hw, hx, hy, hz, hA, d5, g, h, i, hB, d6, hC, d7 int32
	var hD, d8, hE, d9, hF, ea, hG, eb, hH, ec, hI, ed, hJ, ee, hK, ef int32
	var hL, eg, hM, eh, hN, ei, hO, ej, hP, ek, hQ, el, hR, em, hS, en int32
	var hT, eo, hU, bN, bO, a2, bP, q, ep, hV, C, w, hW, r, eq, hX int32
	var hY, er, hZ, h0, es, h1, h2, et, h3, h4, eu, h5, h6, ev, h7, h8 int32
	var ew, ex, h9, ia, ey, ez, bQ, a3, D, E, ib, ic, bR, id, eA, ie int32
	var bS, ig, ih, bT, ii, ij, bU, ik, il, bV, im, in, bW, io, ip, F int32
	var bX, eB, eC, eD, bY, eE, bZ, b0, b1, b2, iq, eF, eG, eH, aw, ax int32
	var ay, az, aA, ir, a4, a5, a6, a7, a8, is, it, iu, a9, ba, bb, bc int32
	var bd, be, iv, iw, ix, iy, iz, iA, X, iB, iC, iD int32
	P = 0
	eI = m.G1
	if eI == 2 {
		goto p
	}
	c = l0
	b3 = P
	b4 = P
	b5 = P
	b6 = P
	b7 = P
q:
	eT = m.G1
	if eT == 2 {
		goto r
	}
	Y = P
s:
	b8 = b3
	b9 = b4
	Z = b5
	bf = b6
	aa = b7
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = m.G1
	if e0 == 0 {
		goto u
	}
	aB = b8
	s = b9
v:
	e1 = m.G1
	if e1 == 0 {
		goto w
	}
	aC = aB
	bh = Z
	bi = bf
	bj = aa
x:
	e7 = m.G1
	if e7 == 0 {
		goto y
	}
	ce = aC
z:
	R = ce
	ac = s
	aD = bh
	ad = bi
	cf = bj
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = m.G1
	if e8 == 0 {
		goto B
	}
	ae = cf
C:
	fa = m.G1
	if fa|ae == 0 {
		goto D
	}
	fb = m.G1
	cg = 0
	if base.B2i32(fb == cg)|base.B2i32(Y == cg) != 0 {
		goto E
	}
	af = ad
F:
	fe = m.G1
	if fe == 0 {
		goto G
	}
	dl = R
	dm = ac
	al = aD
	am = ae
H:
	dn = dl
	do = dm
	aO = af
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = m.G1
	if gI == 0 {
		goto J
	}
	aP = dn
	aQ = do
	aR = aO
K:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(Y == 1) != 0 {
		goto L
	}
M:
	gQ = m.G1
	if gQ == 0 {
		dn = aP
		do = aQ
		aO = aR
		goto I
	}
	bD = aP
	aS = aQ
	ao = al
	aT = aR
	ap = am
g:
	gR = m.G1
	if gR == 0 {
		goto N
	}
	dw = bD
O:
	bE = dw
	bF = aS
	bG = ao
	bH = aT
	aq = ap
P:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(Y == 2) != 0 {
		goto Q
	}
	U = bH
R:
	gW = m.G1
	if gW == 0 {
		goto S
	}
	eE = bE
	bZ = bF
	b0 = bG
	b1 = U
	b2 = aq
T:
	iq = m.G1
	if iq == 0 {
		goto U
	}
	eH = eE
V:
	aw = eH
	ax = bZ
	ay = b0
	az = b1
	aA = b2
c:
	ir = m.G1
	if ir == 0 {
		goto W
	}
	a4 = aw
	a5 = ax
	a6 = ay
	a7 = az
	a8 = aA
h:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(Y == 3) != 0 {
		goto X
	}
i:
	iu = m.G1
	if iu == 0 {
		b8 = a4
		b9 = a5
		Z = a6
		bf = a7
		aa = a8
		goto t
	}
	m.StepsLeft = b
	return
p:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 24
	eM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	c = eN
	b3 = eO
	b4 = eP
	b5 = eQ
	b6 = eS
	b7 = eR
	goto q
d:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = be
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bd
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 24
	m.StepsLeft = b
	return
r:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	Y = eZ
	goto s
u:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = base.B2i32(ca == 2)
	s = ca
	goto v
w:
	if aB != 0 {
		eE = aB
		bZ = s
		b0 = Z
		b1 = bf
		b2 = aa
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ab == e2 {
		goto Y
	}
	cb = s + 16
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if e4&32 != 0 {
		goto Z
	}
	cc = cb
aa:
	cd = cc + ab
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	aC = base.B2i32(e6 != 10)
	bh = cd
	bi = ab
	bj = 0
	goto x
Y:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bg = e3 & 4
	if bg != 0 {
		aw = bg
		ax = s
		ay = Z
		az = ab
		aA = aa
		goto c
	}
	a4 = bg
	a5 = s
	a6 = Z
	a7 = ab
	a8 = aa
	goto h
Z:
	e5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = e5
	goto aa
y:
	if aC != 0 {
		bE = aC
		bF = s
		bG = bh
		bH = bi
		aq = bj
		goto P
	}
	ce = 1
	goto z
B:
	e9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = base.B2i32(e9-ad <= R)
	goto C
D:
	bD = R
	aS = ac
	ao = aD + 1
	aT = ad
	ap = R
	goto g
E:
	m.StepsLeft = b - 1
	fc = Fn1271(m, c)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		a9 = R
		ba = ac
		bb = aD
		bc = ad
		bd = ae
		be = 0
		goto d
	}
	af = fc
	goto F
G:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ch = base.B2i32(aE < aF)
	if ch == 0 {
		goto ab
	}
	ci = af + 16
	cj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if ff&32 != 0 {
		goto ac
	}
	ck = ci
ad:
	l = ck + aE
	G = aF - aE
	t = 0
	if l == t {
		goto ae
	}
	aG = cj ^ -1
	if 23 <= uint32(G) {
		goto af
	}
	bp = aG
	bq = l
	aM = G
ag:
	if 8 <= uint32(aM) {
		goto ah
	}
	aN = bp
	y = bq
	z = aM
ai:
	if z == 0 {
		A = aN
		goto a
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	gv = *(*int32)(unsafe.Add(a, uint32((gu^aN)&255<<2)+uint32(_consts[29])))
	bt = gv ^ int32(uint32(aN)>>8)
	if z == 1 {
		A = bt
		goto a
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	di = 2
	gx = *(*int32)(unsafe.Add(a, uint32((gw^bt)&255<<(uint(di)%32))+uint32(_consts[29])))
	bu = gx ^ int32(uint32(bt)>>8)
	if z == di {
		A = bu
		goto a
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gz = *(*int32)(unsafe.Add(a, uint32((gy^bu)&255<<2)+uint32(_consts[29])))
	bv = gz ^ int32(uint32(bu)>>8)
	if z == 3 {
		A = bv
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	gB = *(*int32)(unsafe.Add(a, uint32((gA^bv)&255<<2)+uint32(_consts[29])))
	bw = gB ^ int32(uint32(bv)>>8)
	if z == 4 {
		A = bw
		goto a
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	gD = *(*int32)(unsafe.Add(a, uint32((gC^bw)&255<<2)+uint32(_consts[29])))
	bx = gD ^ int32(uint32(bw)>>8)
	if z == 5 {
		A = bx
		goto a
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gF = *(*int32)(unsafe.Add(a, uint32((gE^bx)&255<<2)+uint32(_consts[29])))
	by = gF ^ int32(uint32(bx)>>8)
	if z == 6 {
		A = by
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	gH = *(*int32)(unsafe.Add(a, uint32((gG^by)&255<<2)+uint32(_consts[29])))
	A = gH ^ int32(uint32(by)>>8)
a:
	bz = A ^ -1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bz
	dj = bz
	dk = cj
	bA = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bA
	dl = dj
	dm = bA
	al = aF
	am = dk
	goto H
ab:
	dj = ch
	dk = ae
	bA = aE - aF
	goto ak
ac:
	fg = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = fg
	goto ad
ae:
	bz = 0
	goto aj
af:
	if l&3 == 0 {
		S = aG
		H = l
		T = G
		goto e
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	fi = *(*int32)(unsafe.Add(a, uint32((fh^aG)&255<<2)+uint32(_consts[29])))
	bk = fi ^ int32(uint32(aG)>>8)
	cl = 1
	cm = l + cl
	cn = G - cl
	if cn == 0 {
		goto j
	}
	if cm&3 == 0 {
		goto j
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bl = 2
	fk = *(*int32)(unsafe.Add(a, uint32((fj^bk)&255<<(uint(bl)%32))+uint32(_consts[29])))
	bm = fk ^ int32(uint32(bk)>>8)
	co = l + bl
	cp = G - bl
	if cp == 0 {
		goto k
	}
	if co&3 == 0 {
		goto k
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	fm = *(*int32)(unsafe.Add(a, uint32((fl^bm)&255<<2)+uint32(_consts[29])))
	bn = fm ^ int32(uint32(bm)>>8)
	cq = 3
	cr = l + cq
	cs = G - cq
	if cs == 0 {
		goto l
	}
	if cr&3 == 0 {
		goto l
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	fo = *(*int32)(unsafe.Add(a, uint32((fn^bn)&255<<2)+uint32(_consts[29])))
	ct = 4
	S = fo ^ int32(uint32(bn)>>8)
	H = l + ct
	T = G - ct
e:
	bo = base.I32_div_u_s(T, int32(20))
	cu = bo - 1
	if cu == 0 {
		goto al
	}
	cv = S
	I = H
	cw = t
	cx = t
	cy = t
	cz = t
	cA = cu
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	aH = fp ^ cv
	ag = 22
	j = 1020
	fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ag)%32))&j)+uint32(_consts[30])))
	ah = 14
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ah)%32))&j)+uint32(_consts[31])))
	ai = 6
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(ai)%32))&j)+uint32(_consts[32])))
	aj = 255
	ak = 2
	ft = *(*int32)(unsafe.Add(a, uint32(aH&aj<<(uint(ak)%32))+uint32(_consts[33])))
	cB = fq ^ (fr ^ (fs ^ ft))
	fu = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aI = fu ^ cz
	fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ag)%32))&j)+uint32(_consts[30])))
	fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ah)%32))&j)+uint32(_consts[31])))
	fx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(ai)%32))&j)+uint32(_consts[32])))
	fy = *(*int32)(unsafe.Add(a, uint32(aI&aj<<(uint(ak)%32))+uint32(_consts[33])))
	cC = fv ^ (fw ^ (fx ^ fy))
	fz = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aJ = fz ^ cy
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ag)%32))&j)+uint32(_consts[30])))
	fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ah)%32))&j)+uint32(_consts[31])))
	fC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(ai)%32))&j)+uint32(_consts[32])))
	fD = *(*int32)(unsafe.Add(a, uint32(aJ&aj<<(uint(ak)%32))+uint32(_consts[33])))
	cD = fA ^ (fB ^ (fC ^ fD))
	fE = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aK = fE ^ cw
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ag)%32))&j)+uint32(_consts[30])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ah)%32))&j)+uint32(_consts[31])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(ai)%32))&j)+uint32(_consts[32])))
	fI = *(*int32)(unsafe.Add(a, uint32(aK&aj<<(uint(ak)%32))+uint32(_consts[33])))
	cE = fF ^ (fG ^ (fH ^ fI))
	fJ = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aL = fJ ^ cx
	fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ag)%32))&j)+uint32(_consts[30])))
	fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ah)%32))&j)+uint32(_consts[31])))
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(ai)%32))&j)+uint32(_consts[32])))
	fN = *(*int32)(unsafe.Add(a, uint32(aL&aj<<(uint(ak)%32))+uint32(_consts[33])))
	cF = fK ^ (fL ^ (fM ^ fN))
	cG = cA - 1
	if cG != 0 {
		cv = cB
		I = I + 20
		cw = cE
		cx = cF
		cy = cD
		cz = cC
		cA = cG
		goto am
	}
	cH = 20
	cI = cB
	J = H + bo*cH - cH
	cJ = cE
	cK = cF
	cL = cD
	cM = cC
an:
	fO = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	cN = fS ^ cI
	d = 8
	e = 255
	f = 2
	fT = *(*int32)(unsafe.Add(a, uint32(cN&e<<(uint(f)%32))+uint32(_consts[29])))
	cO = int32(uint32(cN)>>(uint(d)%32)) ^ fT
	fU = *(*int32)(unsafe.Add(a, uint32(cO&e<<(uint(f)%32))+uint32(_consts[29])))
	cP = int32(uint32(cO)>>(uint(d)%32)) ^ fU
	fV = *(*int32)(unsafe.Add(a, uint32(cP&e<<(uint(f)%32))+uint32(_consts[29])))
	cQ = int32(uint32(cP)>>(uint(d)%32)) ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(cQ&e<<(uint(f)%32))+uint32(_consts[29])))
	cR = fR ^ (fW ^ cK) ^ int32(uint32(cQ)>>(uint(d)%32))
	fX = *(*int32)(unsafe.Add(a, uint32(cR&e<<(uint(f)%32))+uint32(_consts[29])))
	cS = int32(uint32(cR)>>(uint(d)%32)) ^ fX
	fY = *(*int32)(unsafe.Add(a, uint32(cS&e<<(uint(f)%32))+uint32(_consts[29])))
	cT = int32(uint32(cS)>>(uint(d)%32)) ^ fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cT&e<<(uint(f)%32))+uint32(_consts[29])))
	cU = int32(uint32(cT)>>(uint(d)%32)) ^ fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cU&e<<(uint(f)%32))+uint32(_consts[29])))
	cV = fQ ^ (f0 ^ cJ) ^ int32(uint32(cU)>>(uint(d)%32))
	f1 = *(*int32)(unsafe.Add(a, uint32(cV&e<<(uint(f)%32))+uint32(_consts[29])))
	cW = int32(uint32(cV)>>(uint(d)%32)) ^ f1
	f2 = *(*int32)(unsafe.Add(a, uint32(cW&e<<(uint(f)%32))+uint32(_consts[29])))
	cX = int32(uint32(cW)>>(uint(d)%32)) ^ f2
	f3 = *(*int32)(unsafe.Add(a, uint32(cX&e<<(uint(f)%32))+uint32(_consts[29])))
	cY = int32(uint32(cX)>>(uint(d)%32)) ^ f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cY&e<<(uint(f)%32))+uint32(_consts[29])))
	cZ = fP ^ (f4 ^ cL) ^ int32(uint32(cY)>>(uint(d)%32))
	f5 = *(*int32)(unsafe.Add(a, uint32(cZ&e<<(uint(f)%32))+uint32(_consts[29])))
	c0 = int32(uint32(cZ)>>(uint(d)%32)) ^ f5
	f6 = *(*int32)(unsafe.Add(a, uint32(c0&e<<(uint(f)%32))+uint32(_consts[29])))
	c1 = int32(uint32(c0)>>(uint(d)%32)) ^ f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c1&e<<(uint(f)%32))+uint32(_consts[29])))
	c2 = int32(uint32(c1)>>(uint(d)%32)) ^ f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c2&e<<(uint(f)%32))+uint32(_consts[29])))
	c3 = fO ^ (f8 ^ cM) ^ int32(uint32(c2)>>(uint(d)%32))
	f9 = *(*int32)(unsafe.Add(a, uint32(c3&e<<(uint(f)%32))+uint32(_consts[29])))
	c4 = int32(uint32(c3)>>(uint(d)%32)) ^ f9
	ga = *(*int32)(unsafe.Add(a, uint32(c4&e<<(uint(f)%32))+uint32(_consts[29])))
	c5 = int32(uint32(c4)>>(uint(d)%32)) ^ ga
	gb = *(*int32)(unsafe.Add(a, uint32(c5&e<<(uint(f)%32))+uint32(_consts[29])))
	c6 = int32(uint32(c5)>>(uint(d)%32)) ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(c6&e<<(uint(f)%32))+uint32(_consts[29])))
	bp = int32(uint32(c6)>>(uint(d)%32)) ^ gc
	bq = J + 20
	aM = T + bo*-20
	goto ag
j:
	S = bk
	H = cm
	T = cn
	goto e
k:
	S = bm
	H = co
	T = cp
	goto e
l:
	S = bn
	H = cr
	T = cs
	goto e
al:
	cI = S
	J = H
	cJ = t
	cK = t
	cL = t
	cM = t
	goto an
ah:
	br = bp
	o = bq
	c7 = aM
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = 255
	u = 2
	ge = *(*int32)(unsafe.Add(a, uint32((gd^br)&x<<(uint(u)%32))+uint32(_consts[29])))
	p = 8
	c8 = ge ^ int32(uint32(br)>>(uint(p)%32))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	gg = *(*int32)(unsafe.Add(a, uint32((gf^c8)&x<<(uint(u)%32))+uint32(_consts[29])))
	c9 = int32(uint32(c8)>>(uint(p)%32)) ^ gg
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(o+u))))
	gi = *(*int32)(unsafe.Add(a, uint32((gh^c9)&x<<(uint(u)%32))+uint32(_consts[29])))
	da = int32(uint32(c9)>>(uint(p)%32)) ^ gi
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	gk = *(*int32)(unsafe.Add(a, uint32((gj^da)&x<<(uint(u)%32))+uint32(_consts[29])))
	db = int32(uint32(da)>>(uint(p)%32)) ^ gk
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	gm = *(*int32)(unsafe.Add(a, uint32((gl^db)&x<<(uint(u)%32))+uint32(_consts[29])))
	dc = int32(uint32(db)>>(uint(p)%32)) ^ gm
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	gp = *(*int32)(unsafe.Add(a, uint32((gn^dc)&x<<(uint(u)%32))+uint32(_consts[29])))
	dd = int32(uint32(dc)>>(uint(p)%32)) ^ gp
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	gr = *(*int32)(unsafe.Add(a, uint32((gq^dd)&x<<(uint(u)%32))+uint32(_consts[29])))
	de = int32(uint32(dd)>>(uint(p)%32)) ^ gr
	df = 7
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(o+df))))
	gt = *(*int32)(unsafe.Add(a, uint32((gs^de)&x<<(uint(u)%32))+uint32(_consts[29])))
	dg = int32(uint32(de)>>(uint(p)%32)) ^ gt
	dh = o + p
	bs = c7 - p
	if uint32(df) < uint32(bs) {
		br = dg
		o = dh
		c7 = bs
		goto ao
	}
	aN = dg
	y = dh
	z = bs
	goto ai
J:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 2 {
		goto ap
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bC = gN & 4
	if bC != 0 {
		aw = bC
		ax = B
		ay = al
		az = aO
		aA = am
		goto c
	}
	ds = bC
	dt = aO
aq:
	aP = ds
	aQ = B
	aR = dt
	goto K
ap:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if an == gJ {
		goto ar
	}
	dp = B + 16
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	gL = base.B2i32(dq&32 == 0)
	if dq&32 == 0 {
		goto as
	}
	gM = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = gM
at:
	bD = gL
	aS = B
	ao = dr + an
	aT = an
	ap = 0
	goto g
ar:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bB = gK & 4
	if bB != 0 {
		aw = bB
		ax = B
		ay = al
		az = an
		aA = am
		goto c
	}
	ds = bB
	dt = an
	goto aq
as:
	dr = dp
	goto at
L:
	m.StepsLeft = b - 1
	Fn1286(m, c, 2)
	a = m.M
	b = m.StepsLeft
	du = 1
	gP = m.G1
	if gP == du {
		a9 = aP
		ba = aQ
		bb = al
		bc = aR
		bd = am
		be = du
		goto d
	}
	goto M
N:
	dv = ap + 1
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if gS == 10 {
		R = dv
		ac = aS
		aD = ao
		ad = aT
		cf = ap
		goto A
	}
	dw = dv
	goto O
Q:
	dx = 2
	m.StepsLeft = b - 1
	gU = Fn1298(m, c, aq, dx)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		a9 = bE
		ba = bF
		bb = bG
		bc = bH
		bd = aq
		be = dx
		goto d
	}
	U = gU
	goto R
S:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aV = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dy = base.B2i32(aU < aV)
	if dy == 0 {
		goto au
	}
	dz = U + 16
	dA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	gX = base.B2i32(dB&32 == 0)
	if dB&32 == 0 {
		goto av
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dz)))
	dC = gY
aw:
	n = dC + aU
	K = aV - aU
	v = 0
	if n == v {
		goto ax
	}
	aW = dA ^ -1
	if 23 <= uint32(K) {
		goto ay
	}
	bN = aW
	bO = n
	a2 = K
az:
	if 8 <= uint32(a2) {
		goto aA
	}
	a3 = bN
	D = bO
	E = a2
aB:
	if E == 0 {
		F = a3
		goto b
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ic = *(*int32)(unsafe.Add(a, uint32((ib^a3)&255<<2)+uint32(_consts[29])))
	bR = ic ^ int32(uint32(a3)>>8)
	if E == 1 {
		F = bR
		goto b
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	eA = 2
	ie = *(*int32)(unsafe.Add(a, uint32((id^bR)&255<<(uint(eA)%32))+uint32(_consts[29])))
	bS = ie ^ int32(uint32(bR)>>8)
	if E == eA {
		F = bS
		goto b
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	ih = *(*int32)(unsafe.Add(a, uint32((ig^bS)&255<<2)+uint32(_consts[29])))
	bT = ih ^ int32(uint32(bS)>>8)
	if E == 3 {
		F = bT
		goto b
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	ij = *(*int32)(unsafe.Add(a, uint32((ii^bT)&255<<2)+uint32(_consts[29])))
	bU = ij ^ int32(uint32(bT)>>8)
	if E == 4 {
		F = bU
		goto b
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	il = *(*int32)(unsafe.Add(a, uint32((ik^bU)&255<<2)+uint32(_consts[29])))
	bV = il ^ int32(uint32(bU)>>8)
	if E == 5 {
		F = bV
		goto b
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	in = *(*int32)(unsafe.Add(a, uint32((im^bV)&255<<2)+uint32(_consts[29])))
	bW = in ^ int32(uint32(bV)>>8)
	if E == 6 {
		F = bW
		goto b
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(D)+6)))
	ip = *(*int32)(unsafe.Add(a, uint32((io^bW)&255<<2)+uint32(_consts[29])))
	F = ip ^ int32(uint32(bW)>>8)
b:
	bX = F ^ -1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bX
	eB = bX
	eC = gX
	eD = dA
	bY = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bY
	aw = eB
	ax = bY
	ay = aV
	az = eC
	aA = eD
	goto c
au:
	eB = dy
	eC = U
	eD = aq
	bY = aU - aV
	goto aD
av:
	dC = dz
	goto aw
ax:
	bX = 0
	goto aC
ay:
	if n&3 == 0 {
		V = aW
		L = n
		W = K
		goto f
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	g0 = *(*int32)(unsafe.Add(a, uint32((gZ^aW)&255<<2)+uint32(_consts[29])))
	bI = g0 ^ int32(uint32(aW)>>8)
	dD = 1
	dE = n + dD
	dF = K - dD
	if dF == 0 {
		goto m
	}
	if dE&3 == 0 {
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	bJ = 2
	g2 = *(*int32)(unsafe.Add(a, uint32((g1^bI)&255<<(uint(bJ)%32))+uint32(_consts[29])))
	bK = g2 ^ int32(uint32(bI)>>8)
	dG = n + bJ
	dH = K - bJ
	if dH == 0 {
		goto n
	}
	if dG&3 == 0 {
		goto n
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	g4 = *(*int32)(unsafe.Add(a, uint32((g3^bK)&255<<2)+uint32(_consts[29])))
	bL = g4 ^ int32(uint32(bK)>>8)
	dI = 3
	dJ = n + dI
	dK = K - dI
	if dK == 0 {
		goto o
	}
	if dJ&3 == 0 {
		goto o
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	g6 = *(*int32)(unsafe.Add(a, uint32((g5^bL)&255<<2)+uint32(_consts[29])))
	dL = 4
	V = g6 ^ int32(uint32(bL)>>8)
	L = n + dL
	W = K - dL
f:
	bM = base.I32_div_u_s(W, int32(20))
	dM = bM - 1
	if dM == 0 {
		goto aE
	}
	dN = V
	N = L
	dO = v
	dP = v
	dQ = v
	dR = v
	dS = dM
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(N)))
	aX = g7 ^ dN
	ar = 22
	k = 1020
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(ar)%32))&k)+uint32(_consts[30])))
	as = 14
	g9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(as)%32))&k)+uint32(_consts[31])))
	at = 6
	ha = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aX)>>(uint(at)%32))&k)+uint32(_consts[32])))
	au = 255
	av = 2
	hb = *(*int32)(unsafe.Add(a, uint32(aX&au<<(uint(av)%32))+uint32(_consts[33])))
	dT = g8 ^ (g9 ^ (ha ^ hb))
	hc = *(*int32)(unsafe.Add(a, uint32(N+16)))
	aY = hc ^ dR
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(ar)%32))&k)+uint32(_consts[30])))
	he = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(as)%32))&k)+uint32(_consts[31])))
	hf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(at)%32))&k)+uint32(_consts[32])))
	hg = *(*int32)(unsafe.Add(a, uint32(aY&au<<(uint(av)%32))+uint32(_consts[33])))
	dU = hd ^ (he ^ (hf ^ hg))
	hh = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aZ = hh ^ dQ
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(ar)%32))&k)+uint32(_consts[30])))
	hj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(as)%32))&k)+uint32(_consts[31])))
	hk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(at)%32))&k)+uint32(_consts[32])))
	hl = *(*int32)(unsafe.Add(a, uint32(aZ&au<<(uint(av)%32))+uint32(_consts[33])))
	dV = hi ^ (hj ^ (hk ^ hl))
	hm = *(*int32)(unsafe.Add(a, uint32(N+8)))
	a0 = hm ^ dO
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(ar)%32))&k)+uint32(_consts[30])))
	ho = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(as)%32))&k)+uint32(_consts[31])))
	hp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(at)%32))&k)+uint32(_consts[32])))
	hq = *(*int32)(unsafe.Add(a, uint32(a0&au<<(uint(av)%32))+uint32(_consts[33])))
	dW = hn ^ (ho ^ (hp ^ hq))
	hr = *(*int32)(unsafe.Add(a, uint32(N+4)))
	a1 = hr ^ dP
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(ar)%32))&k)+uint32(_consts[30])))
	ht = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(as)%32))&k)+uint32(_consts[31])))
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(at)%32))&k)+uint32(_consts[32])))
	hv = *(*int32)(unsafe.Add(a, uint32(a1&au<<(uint(av)%32))+uint32(_consts[33])))
	dX = hs ^ (ht ^ (hu ^ hv))
	dY = dS - 1
	if dY != 0 {
		dN = dT
		N = N + 20
		dO = dW
		dP = dX
		dQ = dV
		dR = dU
		dS = dY
		goto aF
	}
	dZ = 20
	d0 = dT
	O = L + bM*dZ - dZ
	d1 = dW
	d2 = dX
	d3 = dV
	d4 = dU
aG:
	hw = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(O)))
	d5 = hA ^ d0
	g = 8
	h = 255
	i = 2
	hB = *(*int32)(unsafe.Add(a, uint32(d5&h<<(uint(i)%32))+uint32(_consts[29])))
	d6 = int32(uint32(d5)>>(uint(g)%32)) ^ hB
	hC = *(*int32)(unsafe.Add(a, uint32(d6&h<<(uint(i)%32))+uint32(_consts[29])))
	d7 = int32(uint32(d6)>>(uint(g)%32)) ^ hC
	hD = *(*int32)(unsafe.Add(a, uint32(d7&h<<(uint(i)%32))+uint32(_consts[29])))
	d8 = int32(uint32(d7)>>(uint(g)%32)) ^ hD
	hE = *(*int32)(unsafe.Add(a, uint32(d8&h<<(uint(i)%32))+uint32(_consts[29])))
	d9 = hz ^ (hE ^ d2) ^ int32(uint32(d8)>>(uint(g)%32))
	hF = *(*int32)(unsafe.Add(a, uint32(d9&h<<(uint(i)%32))+uint32(_consts[29])))
	ea = int32(uint32(d9)>>(uint(g)%32)) ^ hF
	hG = *(*int32)(unsafe.Add(a, uint32(ea&h<<(uint(i)%32))+uint32(_consts[29])))
	eb = int32(uint32(ea)>>(uint(g)%32)) ^ hG
	hH = *(*int32)(unsafe.Add(a, uint32(eb&h<<(uint(i)%32))+uint32(_consts[29])))
	ec = int32(uint32(eb)>>(uint(g)%32)) ^ hH
	hI = *(*int32)(unsafe.Add(a, uint32(ec&h<<(uint(i)%32))+uint32(_consts[29])))
	ed = hy ^ (hI ^ d1) ^ int32(uint32(ec)>>(uint(g)%32))
	hJ = *(*int32)(unsafe.Add(a, uint32(ed&h<<(uint(i)%32))+uint32(_consts[29])))
	ee = int32(uint32(ed)>>(uint(g)%32)) ^ hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ee&h<<(uint(i)%32))+uint32(_consts[29])))
	ef = int32(uint32(ee)>>(uint(g)%32)) ^ hK
	hL = *(*int32)(unsafe.Add(a, uint32(ef&h<<(uint(i)%32))+uint32(_consts[29])))
	eg = int32(uint32(ef)>>(uint(g)%32)) ^ hL
	hM = *(*int32)(unsafe.Add(a, uint32(eg&h<<(uint(i)%32))+uint32(_consts[29])))
	eh = hx ^ (hM ^ d3) ^ int32(uint32(eg)>>(uint(g)%32))
	hN = *(*int32)(unsafe.Add(a, uint32(eh&h<<(uint(i)%32))+uint32(_consts[29])))
	ei = int32(uint32(eh)>>(uint(g)%32)) ^ hN
	hO = *(*int32)(unsafe.Add(a, uint32(ei&h<<(uint(i)%32))+uint32(_consts[29])))
	ej = int32(uint32(ei)>>(uint(g)%32)) ^ hO
	hP = *(*int32)(unsafe.Add(a, uint32(ej&h<<(uint(i)%32))+uint32(_consts[29])))
	ek = int32(uint32(ej)>>(uint(g)%32)) ^ hP
	hQ = *(*int32)(unsafe.Add(a, uint32(ek&h<<(uint(i)%32))+uint32(_consts[29])))
	el = hw ^ (hQ ^ d4) ^ int32(uint32(ek)>>(uint(g)%32))
	hR = *(*int32)(unsafe.Add(a, uint32(el&h<<(uint(i)%32))+uint32(_consts[29])))
	em = int32(uint32(el)>>(uint(g)%32)) ^ hR
	hS = *(*int32)(unsafe.Add(a, uint32(em&h<<(uint(i)%32))+uint32(_consts[29])))
	en = int32(uint32(em)>>(uint(g)%32)) ^ hS
	hT = *(*int32)(unsafe.Add(a, uint32(en&h<<(uint(i)%32))+uint32(_consts[29])))
	eo = int32(uint32(en)>>(uint(g)%32)) ^ hT
	hU = *(*int32)(unsafe.Add(a, uint32(eo&h<<(uint(i)%32))+uint32(_consts[29])))
	bN = int32(uint32(eo)>>(uint(g)%32)) ^ hU
	bO = O + 20
	a2 = W + bM*-20
	goto az
m:
	V = bI
	L = dE
	W = dF
	goto f
n:
	V = bK
	L = dG
	W = dH
	goto f
o:
	V = bL
	L = dJ
	W = dK
	goto f
aE:
	d0 = V
	O = L
	d1 = v
	d2 = v
	d3 = v
	d4 = v
	goto aG
aA:
	bP = bN
	q = bO
	ep = a2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	C = 255
	w = 2
	hW = *(*int32)(unsafe.Add(a, uint32((hV^bP)&C<<(uint(w)%32))+uint32(_consts[29])))
	r = 8
	eq = hW ^ int32(uint32(bP)>>(uint(r)%32))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	hY = *(*int32)(unsafe.Add(a, uint32((hX^eq)&C<<(uint(w)%32))+uint32(_consts[29])))
	er = int32(uint32(eq)>>(uint(r)%32)) ^ hY
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+w))))
	h0 = *(*int32)(unsafe.Add(a, uint32((hZ^er)&C<<(uint(w)%32))+uint32(_consts[29])))
	es = int32(uint32(er)>>(uint(r)%32)) ^ h0
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	h2 = *(*int32)(unsafe.Add(a, uint32((h1^es)&C<<(uint(w)%32))+uint32(_consts[29])))
	et = int32(uint32(es)>>(uint(r)%32)) ^ h2
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	h4 = *(*int32)(unsafe.Add(a, uint32((h3^et)&C<<(uint(w)%32))+uint32(_consts[29])))
	eu = int32(uint32(et)>>(uint(r)%32)) ^ h4
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	h6 = *(*int32)(unsafe.Add(a, uint32((h5^eu)&C<<(uint(w)%32))+uint32(_consts[29])))
	ev = int32(uint32(eu)>>(uint(r)%32)) ^ h6
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	h8 = *(*int32)(unsafe.Add(a, uint32((h7^ev)&C<<(uint(w)%32))+uint32(_consts[29])))
	ew = int32(uint32(ev)>>(uint(r)%32)) ^ h8
	ex = 7
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ex))))
	ia = *(*int32)(unsafe.Add(a, uint32((h9^ew)&C<<(uint(w)%32))+uint32(_consts[29])))
	ey = int32(uint32(ew)>>(uint(r)%32)) ^ ia
	ez = q + r
	bQ = ep - r
	if uint32(ex) < uint32(bQ) {
		bP = ey
		q = ez
		ep = bQ
		goto aH
	}
	a3 = ey
	D = ez
	E = bQ
	goto aB
U:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	eG = base.B2i32(eF&4 == 0)
	if eF&4 == 0 {
		a4 = eG
		a5 = bZ
		a6 = b0
		a7 = b1
		a8 = b2
		goto h
	}
	eH = eG
	goto V
W:
	m.StepsLeft = b
	return
X:
	m.StepsLeft = b - 1
	Fn1286(m, c, 2)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		a9 = a4
		ba = a5
		bb = a6
		bc = a7
		bd = a8
		be = 3
		goto d
	}
	goto i
	goto i
}
func Fn1390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, t, ae, af, ag, d, g, D, ah, ai, aj int32
	var ak, al, am, an, i, ao, ap, E, u, h, aq, ar, F, G, H, v int32
	var as, I, at, au, J, av, aw, K, L, ax, e, w, N, ay, az, f int32
	var aA, c, aB, x, j, O, aC, P, Q, R, k, l, aD, y, S, aE int32
	var T, U, n, o, aF, z, V, aG, W, p, q, aH, A, X, aI, Y int32
	var r, aJ, aK, aL, B, aM, aN, aO, aP, aQ, aR, C, aS, aT, aU int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	d = l0
	g = l1
	D = s
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	i = s
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	u = s
	h = D
k:
	aq = m.G1
	ar = m.G1
	if ar != 0 {
		goto l
	}
	if u != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&2048 != 0 {
		goto a
	}
	G = base.B2i32(F&16415 != 16389)
m:
	if G != 0 {
		goto n
	}
	H = 1
o:
	v = 0
	as = m.G1
	if base.B2i32(as == v)|base.B2i32(i == v) != 0 {
		goto p
	}
	I = v
q:
	if I != 0 {
		goto r
	}
s:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
a:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = ae
	g = ag
	D = af
	goto g
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	m.StepsLeft = b
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto i
j:
	ap = m.G0
	E = ap - 16
	m.G0 = E
	u = base.B2i32(d == 0)
	h = E
	goto k
l:
	G = u
	goto m
n:
	H = aq
	goto o
p:
	I = H
	goto q
r:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		B = 0
		goto b
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn1334(m, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	av = m.G1
	if av == J {
		B = J
		goto b
	}
	goto u
v:
	if g == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = K & 8192
	if L != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e = ax
B:
	w = 2
	if e < w {
		r = w
		goto c
	}
	if g < 0 {
		goto C
	}
	az = base.I32_rem_u_s(g, e)
	f = az
D:
	if f <= 0 {
		r = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	if L != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	c = aA
F:
	if f == 1 {
		goto G
	}
	j = e - 1
	if f == j {
		goto H
	}
	if uint32(j) <= uint32(f) {
		goto e
	}
	Q = 2
	R = f<<(uint(Q)%32) + c
	if uint32(j<<(uint(Q)%32)+c) <= uint32(R) {
		goto e
	}
	k = R
	l = e<<2 + c - 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	y = 4
	S = l + y
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	*(*int32)(unsafe.Add(a, uint32(S))) = aD
	T = k + y
	if uint32(T) < uint32(l) {
		k = T
		l = l - y
		goto I
	}
e:
	U = f<<2 + c
	if uint32(c) < uint32(U-4) {
		goto J
	}
K:
	if uint32(j<<2+c) <= uint32(c) {
		goto d
	}
	p = c
	q = e<<2 + c - 8
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	A = 4
	X = q + A
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	*(*int32)(unsafe.Add(a, uint32(X))) = aH
	Y = p + A
	if uint32(Y) < uint32(q) {
		p = Y
		q = q - A
		goto L
	}
d:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	r = d
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return r
z:
	r = 2
	goto c
A:
	e = int32(uint32(K)>>15) & 127
	goto B
C:
	N = -1
	ay = base.I32_rem_u_s(g^N, e)
	f = e + (ay ^ N)
	goto D
E:
	c = d + 12
	goto F
G:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	x = e<<2 - 4
	if x != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c+x))) = aB
	goto d
M:
	base.MemoryCopy(m, c, c+4, x)
	goto N
H:
	O = 2
	aC = *(*int32)(unsafe.Add(a, uint32(e<<(uint(O)%32)+c-4)))
	P = f << (uint(O) % 32)
	if P != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	goto d
O:
	base.MemoryCopy(m, c+4, c, P)
	goto P
J:
	n = U - 8
	o = c
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	z = 4
	V = n + z
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	W = o + z
	if uint32(W) < uint32(n) {
		n = n - z
		o = W
		goto Q
	}
	goto K
w:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		B = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bb, bc, bd, be, bf, q, bg, bh, bi, e, f, U, bj, bk, bl int32
	var bm, bn, bo, bp, V, bq, br, W, X, Y, Z, r, s, t, aa, u int32
	var c, ab, h, ac, ad, i, ae, v, bs, af, j, ag, ah, k, w, ai int32
	var bt, x, aj, ak, y, z, A, al, am, an, B, C, ao, ap, D, E int32
	var aq, ar, F, as, at, au, av, G, H, bu, bv, aw, ax, ay, bw, az int32
	var I, l, bx, aA, by, bz, bA, aB, bB, bC, bD, J, g, aC, aD, aE int32
	var K, aF, aG, aH, n, L, bE, N, aI, aJ, aK, aL, o, aM, p, aN int32
	var aO, aP, aQ, aR, aS, bF, O, P, bG, bH, bI, bJ, bK, bL, bM, Q int32
	var bN, bO, bP int32
	var R, aT, aU, aV, aW, bQ, S, bR, aX, bS, bT, aY, aZ, bU, a0, a1 int64
	var a2, bV, bW, a3, a4, T, bX, bY, a5, a6, a7, a8, a9, ba, bZ int64
	_ = by
	d = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	e = l0
	f = l1
	U = d
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	V = d
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	u = d
	c = U
	ab = d
	h = d
	ac = d
	ad = d
	i = d
	ae = d
	v = d
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	G = e
	H = h
l:
	bu = m.G1
	if bu|G == 0 {
		goto m
	}
	aw = G
n:
	ax = aw
	ay = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto p
	}
	I = ax
	l = ay
q:
	bx = m.G1
	aA = 0
	if base.B2i32(bx == aA)|base.B2i32(V == aA) != 0 {
		goto r
	}
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	bC = m.G1
	if bC == 0 {
		goto a
	}
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
a:
	bG = m.G1
	if bG == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e = bg
	f = bh
	U = bi
	goto f
z:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = I
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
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
	V = bp
	goto h
i:
	br = m.G0
	W = br - 32
	m.G0 = W
	X = 2
	Y = f << (uint(X) % 32)
	Z = d
	r = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = Z + 1
	t = r + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	if aa == 0 {
		Z = s
		r = t
		goto A
	}
	u = s
	c = W
	ab = t
	h = aa
	ac = base.B2i32(l3 != s)
	ad = Y - 4
	i = t
	ae = l3 << (uint(X) % 32)
	v = Y
	goto j
k:
	if ac != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
		as = 4
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2 + i - as
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = e + i - as
		at = 1
		au = l3 - u + at
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
		av = f - u + at
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
		G = base.B2i32(10000 < uint32(av))
		H = au
		goto l
	}
	af = ab + (v - ae + e) - 8
	j = f - l3
	ag = e + i
	ah = 4
	k = ag - ah
	w = *(*int32)(unsafe.Add(a, uint32(f<<2+e-ah)))
	ai = h - 1
	if h&ai == 0 {
		goto B
	}
	if f == l3 {
		goto C
	}
	aY = base.I64_extend_i32_u(h)
	ap = j
	D = e + ad
	E = af
	aZ = base.I64_extend_i32_u(w)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	a0 = bU | aZ<<32
	a1 = base.I64_div_u_s(a0, aY)
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(a1)
	a2 = a0 - aY*a1
	aq = 4
	ar = ap - 1
	if ar != 0 {
		ap = ar
		D = D - aq
		E = E - aq
		aZ = a2
		goto D
	}
	F = base.I32_wrap_i64(a2)
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	goto a
B:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	x = bt & ai
	if f == l3 {
		F = x
		goto b
	}
	aj = l3<<2 + e
	R = base.I64_extend_i32_u(base.I32_clz(h) ^ 31)
	aT = base.I64_extend_i32_u(w)
	ak = 0
	if f != l3+1 {
		goto E
	}
	C = ak
	aX = aT
F:
	ao = 2
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(i+(e+v-(l3+C)<<(uint(ao)%32))-8))))
	bT = int64(uint64(bS|aX<<32) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(aj+(j+(C^-1))<<(uint(ao)%32)))) = uint32(bT)
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	goto a
E:
	y = ak
	z = af
	A = f<<2 + e - 4
	aU = aT
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 32
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bQ = int64(uint64(aU<<(uint(aV)%64)|aW) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(bQ)
	al = 2
	am = (j + (y ^ 1073741822)) << (uint(al) % 32)
	S = int64(*(*uint32)(unsafe.Add(a, uint32(am+ag-4))))
	bR = int64(uint64(aW<<(uint(aV)%64)|S) >> (uint(R) % 64))
	*(*uint32)(unsafe.Add(a, uint32(aj+am))) = uint32(bR)
	an = 8
	B = y + al
	if j&-2 != B {
		y = B
		z = z - an
		A = A - an
		aU = S
		goto G
	}
	if j&1 == 0 {
		F = x
		goto b
	}
	C = B
	aX = S
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto a
m:
	bv = base.B2i32(uint32(H) < 10001)
	if uint32(H) < 10001 {
		goto v
	}
	aw = bv
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	az = c + 12
	I = az
	l = az
	goto q
r:
	m.StepsLeft = b - 1
	by = Fn6365(m, 1035, I, 1036, l, 6)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto z
	}
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = base.B2i32(aB == 6)
	if aB == 6 {
		ax = bB
		ay = l
		goto o
	}
	goto u
w:
	J = *(*int32)(unsafe.Add(a, uint32(c+20)))
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aC = 2
	aD = g << (uint(aC) % 32)
	aE = 4
	K = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = 1
	if uint32(g) <= uint32(aG) {
		goto H
	}
	aH = g
I:
	n = aF
	L = K + (aF<<(uint(aC)%32) - aD) - aE
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bE != 0 {
		goto K
	}
	N = K + n<<2
	aI = N - 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(J+aD-aE)))
	if aJ == aK {
		o = -1
		goto c
	}
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(N-8))))
	bW = base.I64_div_u_s(bV|base.I64_extend_i32_u(aJ)<<32, base.I64_extend_i32_u(aK))
	aL = base.I32_wrap_i64(bW)
	if aL != 0 {
		o = aL
		goto c
	}
	O = 0
d:
	P = n - 1
	*(*int32)(unsafe.Add(a, uint32(K+P<<2))) = O
	if uint32(g) < uint32(P) {
		n = P
		L = L - 4
		goto J
	}
L:
	goto a
H:
	aH = aG
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = n
	goto L
c:
	aM = N + (g^-1)<<2
	a3 = 0
	p = 0
	aN = aH
	a4 = a3
	T = a3
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = p + L
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(p+J))))
	a5 = bY*base.I64_extend_i32_u(o) + a4
	a6 = a5 & 4294967295
	a7 = bX + (T - a6)
	if T != a6 {
		goto N
	}
O:
	a8 = 32
	a9 = int64(uint64(a5) >> (uint(a8) % 64))
	ba = a7 >> (uint(a8) % 64)
	aP = aN - 1
	if aP != 0 {
		p = p + 4
		aN = aP
		a4 = a9
		T = ba
		goto M
	}
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	if ba-a9 == 0-bZ {
		O = o
		goto d
	}
	aQ = o
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ - 1
	aS = 0
	m.StepsLeft = b - 1
	bF = Fn1533(m, aM, g, aM, g, J, g, aS)
	a = m.M
	b = m.StepsLeft
	if bF == aS {
		aQ = aR
		goto P
	}
	O = aR
	goto d
N:
	*(*uint32)(unsafe.Add(a, uint32(aO))) = uint32(a7)
	goto O
x:
	m.G0 = c + 32
	goto y
}
func Fn1794(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bm, bn, bo, bp, bq, z, br, bs, bt, bu, k, ax, ay, az, bv int32
	var bw, bx, by, bz, bA, bB, e, bC, aA, s, bD, bE, aB, d, A, c int32
	var o, bF, bG, aC, bH, p, aD, B, bI, aE, aF, bJ, bK, bL, bM, bN int32
	var aG, bO, bP, t, aH, bQ, bR, bS, bT, bU, bV, bW, aa, bX, C, bY int32
	var aI, aJ, aK, aL, aM, ab, D, bZ, aN, b0, b1, ac, b2, E, aO, b3 int32
	var b4, aP, b5, aQ, b6, aR, aS, aT, b7, b8, b9, ca, cb, cc, aU, cd int32
	var ce, cf, F, cg, ad, ch, G, H, ci, ae, cj, ck, cl, cm, cn, I int32
	var co, cp, cq, af, aV, aW, cr, cs, ct, cu, cv, cw, cx, ag, cy, cz int32
	var ah, aX, cA, J, K, ai, cB, aY, cC, cD, l, cE, aj, cF, cG, cH int32
	var aZ, cI, cJ, a0, a1, a2, cK, cL, cM, cN, cO, cP, L, cQ, cR, cS int32
	var a3, a4, cT, ak, cU, N, O, cV, al, cW, cX, cY, cZ, c0, am, c1 int32
	var c2, c3, f, a5, a6, c4, c5, c6, c7, c8, c9, da, an, db, a7, u int32
	var dc, dd, ao, P, de, a8, df, dg, ap, dh, di, Q, dj, dk, a9, dl int32
	var ba, dm, bb, bc, bd, dn, do, dp, dq, dr, ds, aq, dt, du, dv, be int32
	var dw, ar, dx, R, S, dy, dz, dA, as, dB, q, v, dC, bf, dD, dE int32
	var bg, n, r, dF, bh, dG, dH, dI, at, dJ, w, dK, dL, T, bi, dM int32
	var dN, dO, au, dP, x, dQ, dR, U, dS, bj, dT, dU, dV, av, dW, V int32
	var dX, dY, dZ, W, X, d0, d1, d2, Y, d3, d4, d5, bk, d6, g, h int32
	var i, j, d7, d8, d9, ea, eb, ec, Z, ed, ee, ef int32
	var eg, bl, eh, aw float64
	y = 0
	bm = m.G1
	if bm == 2 {
		goto o
	}
	k = l0
	ax = y
	ay = y
	az = y
p:
	bv = m.G1
	if bv == 2 {
		goto q
	}
	e = y
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	d = k
	A = ax
	c = ay
	o = az
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	B = A
v:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(e == aE) != 0 {
		goto w
	}
	ad = d
x:
	ch = m.G1
	if ch == 0 {
		n = ad
		r = B
		goto b
	}
	G = ad
	H = B
y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	ak = G
A:
	cU = m.G1
	if cU == 0 {
		n = ak
		r = H
		goto b
	}
	N = ak
	O = H
B:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	ar = N
D:
	dx = m.G1
	if dx == 0 {
		n = ar
		r = O
		goto b
	}
	R = ar
	S = O
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	as = R
G:
	dB = m.G1
	if dB == 0 {
		n = as
		r = S
		goto b
	}
	q = as
	v = S
g:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	bg = q
I:
	n = bg
	r = v
b:
	dF = m.G1
	if c != 0 {
		goto J
	}
	bh = 1
K:
	if bh != 0 {
		goto L
	}
	w = n
M:
	dK = m.G1
	dL = m.G1
	if dL != 0 {
		goto N
	}
	T = base.B2i32(c&3 == 0)
O:
	if T != 0 {
		goto P
	}
	bi = 1
Q:
	if bi != 0 {
		goto R
	}
	x = w
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	U = T
U:
	dS = m.G1
	if U != 0 {
		goto V
	}
	bj = 1
W:
	if bj != 0 {
		goto X
	}
	V = x
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	W = U
	X = c
aa:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
	Y = V
ac:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
	bk = Y
ae:
	d6 = m.G1
	if d6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	k = br
	ax = bu
	ay = bt
	az = bs
	goto p
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = j
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	m.StepsLeft = b
	return 0
q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto r
s:
	if k == 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	s = k + 4
c:
	bD = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(k+16)))
	d = aB
	A = aB & 1
	c = bD
	o = bE
	goto t
h:
	switch k {
	case 0:
		s = 18650180
		goto c
	default:
	case 2:
		goto ag
	case 6:
		goto ah
	}
	if k&1 != 0 {
		goto ai
	}
	aA = 18651740
aj:
	s = aA
	goto c
ah:
	s = 18650176
	goto c
ag:
	s = 18650172
	goto c
ai:
	aA = 18650108
	goto aj
u:
	if A != 0 {
		aD = A
		goto ak
	}
	bG = base.B2i32(d == 0)
	if d == 0 {
		q = d
		v = bG
		goto g
	}
	aC = d & 2
	if aC != 0 {
		q = d
		v = aC
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	p = bH&31 - 4
	switch p {
	case 0:
		G = d
		H = p
		goto y
	default:
		q = d
		v = p
		goto g
	case 6:
		aD = p
	case 10:
		R = d
		S = p
		goto E
	case 11:
		N = d
		O = p
		goto B
	}
ak:
	B = aD
	goto v
w:
	aF = 0
	bJ = m.G1
	if bJ == 2 {
		goto al
	}
	t = d
	aH = aF
am:
	bQ = m.G1
	if bQ == 2 {
		goto an
	}
	aa = aF
ao:
	bX = m.G1
	if bX != 0 {
		goto ap
	}
	C = base.B2i32(t&1 == 0)
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	ab = t
	D = C
as:
	bZ = m.G1
	aN = 0
	if base.B2i32(bZ == aN)|base.B2i32(aa == aN) != 0 {
		goto at
	}
	ac = ab
au:
	b2 = m.G1
	if b2 == 0 {
		goto av
	}
	E = ac
	aO = D
aw:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
	aQ = E
ay:
	b6 = m.G1
	if b6 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		g = d
		h = B
		i = c
		j = 0
		goto a
	}
	ad = F
	goto x
al:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	t = bO
	aH = bP
	goto am
i:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aT
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	F = 0
	goto d
an:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aa = bW
	goto ao
ap:
	C = aH
	goto aq
ar:
	if C != 0 {
		E = t
		aO = C
		goto aw
	}
	aI = 0
	aJ = t >> 1
	aK = aI - aJ
	aL = base.B2i32(aJ == -1073741824)
	if aL != aI {
		ab = aL
		D = aK
		goto as
	}
	aM = 1
	F = aK<<(uint(aM)%32) | aM
	goto d
at:
	m.StepsLeft = b - 1
	b0 = Fn1546(m, D)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aR = ab
		aS = D
		aT = 0
		goto i
	}
	ac = b0
	goto au
av:
	F = ac
	goto d
ax:
	m.StepsLeft = b - 1
	b4 = Fn1583(m, E)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b5 = m.G1
	if b5 == aP {
		aR = E
		aS = aO
		aT = aP
		goto i
	}
	aQ = b4
	goto ay
az:
	F = aQ
	goto d
z:
	ae = 0
	cj = m.G1
	if cj == 2 {
		goto aA
	}
	af = G
	aV = ae
	aW = ae
	bl = float64(0)
aB:
	cr = m.G1
	if cr == 2 {
		goto aC
	}
	ag = ae
aD:
	cy = m.G1
	if cy == 0 {
		goto aE
	}
	J = af
	K = aV
	ai = aW
	aw = bl
aF:
	cB = m.G1
	aY = 0
	if base.B2i32(cB == aY)|base.B2i32(ag == aY) != 0 {
		goto aG
	}
	l = J
aH:
	cE = m.G1
	if cE == 0 {
		goto aI
	}
	aj = K
aJ:
	cF = m.G1
	if cF == 0 {
		goto aK
	}
aL:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(ag == 1) != 0 {
		goto aM
	}
e:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = 1
	cT = m.G1
	if cT == a4 {
		g = G
		h = H
		i = c
		j = a4
		goto a
	}
	ak = a3
	goto A
aA:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 20
	cn = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(I)))
	eg = *(*float64)(unsafe.Add(a, uint32(I)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = co
	aV = cq
	aW = cp
	bl = eg
	goto aB
k:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = a2
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(L))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(L)+12)) = aw
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	a3 = 0
	goto j
aC:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ag = cx
	goto aD
aE:
	cz = m.G0
	ah = cz - 16
	m.G0 = ah
	eh = *(*float64)(unsafe.Add(a, uint32(af+12)))
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aX
	cA = *(*int32)(unsafe.Add(a, _consts[34]))
	J = aX
	K = cA
	ai = ah
	aw = eh
	goto aF
aG:
	m.StepsLeft = b - 1
	cC = Fn2738(m, J, K, 4, 20)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		a0 = J
		a1 = K
		a2 = 0
		goto k
	}
	l = cC
	goto aH
aI:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = base.F64_neg(aw)
	aj = base.B2i32(l == 0)
	goto aJ
aK:
	if aj != 0 {
		goto e
	}
	if l&3 != 0 {
		goto e
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cG&8 != 0 {
		goto e
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn6705(m, l)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cI = m.G1
	if cI == aZ {
		a0 = l
		a1 = aj
		a2 = aZ
		goto k
	}
	goto e
aN:
	m.G0 = ai + 16
	a3 = l
	goto j
C:
	al = 0
	cW = m.G1
	if cW == 2 {
		goto aO
	}
	f = N
	a5 = al
	a6 = al
aP:
	c4 = m.G1
	if c4 == 2 {
		goto aQ
	}
	an = al
aR:
	db = m.G1
	if db == 0 {
		goto aS
	}
	ao = a5
	P = a6
aT:
	de = m.G1
	a8 = 0
	if base.B2i32(de == a8)|base.B2i32(an == a8) != 0 {
		goto aU
	}
	ap = P
aV:
	dh = m.G1
	if dh == 0 {
		goto aW
	}
	Q = f
aX:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(an == 1) != 0 {
		goto aY
	}
	ba = Q
aZ:
	dm = m.G1
	if dm == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dw = m.G1
	if dw == 1 {
		g = N
		h = O
		i = c
		j = 2
		goto a
	}
	ar = be
	goto D
aO:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	c2 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f = c1
	a5 = c2
	a6 = c3
	goto aP
m:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bd
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bb
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bc
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	be = 0
	goto l
aQ:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	an = da
	goto aR
aS:
	if f == 0 {
		goto n
	}
	if f&3 != 0 {
		goto n
	}
	u = f + 4
f:
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	dd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ao = dc
	P = dd
	goto aT
n:
	switch f {
	case 0:
		u = 18650180
		goto f
	default:
	case 2:
		goto a1
	case 6:
		goto a2
	}
	if f&1 != 0 {
		goto a3
	}
	a7 = 18651740
a4:
	u = a7
	goto f
a2:
	u = 18650176
	goto f
a1:
	u = 18650172
	goto f
a3:
	a7 = 18650108
	goto a4
aU:
	m.StepsLeft = b - 1
	df = Fn4211(m, P)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bb = f
		bc = P
		bd = 0
		goto m
	}
	ap = df
	goto aV
aW:
	di = *(*int32)(unsafe.Add(a, uint32(f+16)))
	Q = di
	goto aX
aY:
	m.StepsLeft = b - 1
	dk = Fn5145(m, ao, ap, Q)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dl = m.G1
	if dl == a9 {
		bb = Q
		bc = ap
		bd = a9
		goto m
	}
	ba = dk
	goto aZ
a0:
	be = ba
	goto l
F:
	m.StepsLeft = b - 1
	dz = Fn1770(m, R)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = R
		h = S
		i = c
		j = 3
		goto a
	}
	as = dz
	goto G
H:
	bf = 0
	m.StepsLeft = b - 1
	dD = Fn6899(m, q, 133, bf, bf)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = q
		h = v
		i = c
		j = 4
		goto a
	}
	bg = dD
	goto I
J:
	bh = dF
	goto K
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 5) != 0 {
		goto a5
	}
	at = n
a6:
	dJ = m.G1
	if dJ == 0 {
		goto a7
	}
	w = at
	goto M
a5:
	m.StepsLeft = b - 1
	dH = Fn1766(m, o, c, n)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		g = n
		h = r
		i = c
		j = 5
		goto a
	}
	at = dH
	goto a6
a7:
	m.StepsLeft = b
	return at
N:
	T = r
	goto O
P:
	bi = dK
	goto Q
R:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 6) != 0 {
		goto a8
	}
	au = w
a9:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	x = au
	goto S
a8:
	m.StepsLeft = b - 1
	dN = Fn1766(m, o, c, w)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		g = w
		h = T
		i = c
		j = 6
		goto a
	}
	au = dN
	goto a9
ba:
	m.StepsLeft = b
	return au
T:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	U = base.B2i32(dR&31 == 14)
	goto U
V:
	bj = dS
	goto W
X:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 7) != 0 {
		goto bb
	}
	av = x
bc:
	dW = m.G1
	if dW == 0 {
		goto bd
	}
	V = av
	goto Y
bb:
	m.StepsLeft = b - 1
	dU = Fn1766(m, o, c, x)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		g = x
		h = U
		i = c
		j = 7
		goto a
	}
	av = dU
	goto bc
bd:
	m.StepsLeft = b
	return av
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = dY
	X = dZ
	goto aa
ab:
	m.StepsLeft = b - 1
	d1 = Fn1772(m, X, V)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		g = V
		h = W
		i = X
		j = 8
		goto a
	}
	Y = d1
	goto ac
ad:
	m.StepsLeft = b - 1
	d4 = Fn1766(m, o, W, Y)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = Y
		h = W
		i = X
		j = 9
		goto a
	}
	bk = d4
	goto ae
af:
	m.StepsLeft = b
	return bk
}
func Fn1842(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bd, be, bf, bg, bh, n, bi, bj, bk, bl, f, o, ad, ae, bm int32
	var bn, bo, bp, bq, br, bs, h, bt, bu, af, bv, P, b, bw, bx, by int32
	var p, bz, ag, i, bA, bB, bC, bD, bE, q, bF, bG, bH, bI, r, ah int32
	var ai, aj, bJ, bK, bL, bM, bN, bO, bP, ak, bQ, bR, Q, al, am, an int32
	var ao, ap, bS, s, bT, aq, t, ar, u, bU, as, bV, at, au, av, aw int32
	var ax, bW, R, S, bX, ay, bY, bZ, b0, b1, b2, b3, b4, b5, v, b6 int32
	var b7, b8, b9, ca, cb, az, aA, aB, w, cc, cd, T, ce, aC, cf, aD int32
	var aE, U, d, cg, x, ch, ci, cj, j, ck, aF, cl, cm, aG, cn, y int32
	var co, aH, aI, cp, cq, z, cr, A, cs, k, ct, cu, cv, cw, cx, B int32
	var cy, cz, cA, cB, C, aJ, aK, aL, cC, cD, cE, cF, cG, cH, cI, aM int32
	var cJ, cK, V, aN, aO, aP, aQ, aR, cL, D, cM, aS, E, aT, F, cN int32
	var aU, cO, aV, aW, aX, aY, aZ, cP, W, X, cQ, a0, cR, cS, cT, cU int32
	var cV, cW, cX, cY, G, cZ, c0, c1, c2, a1, c3, c4, Y, Z, c5, a2 int32
	var g, c6, e, c7, c8, a3, c9, da, db, H, dc, dd, aa, de, a4, df int32
	var ab, dg, dh, ac, di, dj, dk, a5, I, dl, J, K, L, N, dm, dn int32
	var do, dp, dq, dr, O, ds, dt, du int32
	var a6, a7, a8, a9, ba, bb, bc int64
	l = 0
	bd = m.G1
	if bd == 2 {
		goto l
	}
	f = l0
	o = l
	ad = l
	ae = l
m:
	bm = m.G1
	if bm == 2 {
		goto n
	}
	h = l
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	P = ad
	b = ae
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	p = P
s:
	bz = m.G1
	ag = 0
	if base.B2i32(bz == ag)|base.B2i32(h == ag) != 0 {
		goto t
	}
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	aD = o
	aE = p
w:
	U = aD
	d = aE
c:
	cg = m.G1
	if cg != 0 {
		goto x
	}
	x = base.B2i32(d == 0)
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	j = x
A:
	ck = m.G1
	if j != 0 {
		goto B
	}
	aF = 1
C:
	if aF != 0 {
		goto D
	}
	aI = j
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	z = aI
G:
	cr = m.G1
	if cr == 0 {
		goto H
	}
	A = z
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
K:
	a1 = A
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	ab = a1
N:
	dg = m.G1
	if dg == 0 {
		goto O
	}
	ac = f
P:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	a5 = ab
R:
	I = a5
b:
	dl = m.G1
	if dl == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = bi
	o = bl
	ad = bj
	ae = bk
	goto m
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = N
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	m.StepsLeft = c
	return 0
n:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	h = bs
	goto o
p:
	bu = m.G0
	af = bu - 80
	m.G0 = af
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
	P = base.B2i32(bv == 0)
	b = af
	goto q
r:
	if P != 0 {
		p = b + 16
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+68)))
	by = *(*int32)(unsafe.Add(a, uint32(bx&16777215<<4)+uint32(_consts[35])))
	U = o
	d = by
	goto c
t:
	i = 0
	bA = m.G1
	if bA == 2 {
		goto T
	}
	r = p
	ah = i
	ai = i
	aj = i
U:
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	ak = i
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	aq = i
	t = ah
	ar = ai
	u = aj
Y:
	bU = m.G1
	if bU == 0 {
		goto Z
	}
	S = ar
aa:
	bX = m.G1
	ay = 0
	if base.B2i32(bX == ay)|base.B2i32(ak == ay) != 0 {
		goto ab
	}
d:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
e:
	b9 = m.G1
	if b9 == 1 {
		J = f
		K = o
		L = p
		N = 0
		goto a
	}
	goto u
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bF
	ah = bI
	ai = bG
	aj = bH
	goto U
ad:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	goto e
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ak = bP
	goto W
X:
	bR = m.G0
	Q = bR - 16
	m.G0 = Q
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	if am != 0 {
		s = am
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = an
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if ap == ao {
		s = ao
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	s = bS
f:
	bT = *(*int32)(unsafe.Add(a, uint32(al+44)))
	aq = base.B2i32(s != bT)
	t = Q
	ar = s
	u = al
	goto Y
Z:
	if aq == 0 {
		goto ae
	}
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	if au != 0 {
		R = au
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		R = aw
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	R = bW
g:
	S = R
	goto aa
ae:
	as = u + 48
	bV = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bV + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	goto d
ab:
	m.StepsLeft = c - 1
	Fn7358(m, S, u, r)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ad
	}
	goto d
ac:
	m.G0 = t + 16
	goto e
v:
	cb = *(*int32)(unsafe.Add(a, uint32(f+68)))
	az = *(*int32)(unsafe.Add(a, uint32(cb&16777215<<4)+uint32(_consts[35])))
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	if aA != 0 {
		U = aA
		d = az
		goto c
	}
	aB = b + 16
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	cc = *(*int32)(unsafe.Add(a, uint32(w+184)))
	cd = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if cc == cd {
	}
	T = w + 48
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	aC = ce - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if cf == 0 {
		goto af
	}
ag:
	aD = aB
	aE = az
	goto w
af:
	*(*int32)(unsafe.Add(a, uint32(w+44))) = 0
	goto ag
x:
	x = U
	goto y
z:
	if x != 0 {
		ab = x
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+68)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci&16777215<<4)+uint32(_consts[36])))
	j = cj
	goto A
B:
	aF = ck
	goto C
D:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 1) != 0 {
		goto ah
	}
	y = j
ai:
	co = m.G1
	aH = 0
	if base.B2i32(co == aH)&base.B2i32(y < aH) != 0 {
		I = y
		goto b
	}
	aI = y
	goto E
ah:
	m.StepsLeft = c - 1
	cm = Fn1842(m, d)
	a = m.M
	c = m.StepsLeft
	aG = 1
	cn = m.G1
	if cn == aG {
		J = f
		K = j
		L = d
		N = aG
		goto a
	}
	y = cm
	goto ai
F:
	cq = *(*int32)(unsafe.Add(a, _consts[17]))
	z = cq
	goto G
H:
	if z != 0 {
		a1 = z
		goto L
	}
	A = b + 12
	goto I
J:
	k = 0
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	C = A
	aJ = k
	aK = k
	aL = k
ak:
	cC = m.G1
	if cC == 2 {
		goto al
	}
	aM = k
am:
	cJ = m.G1
	if cJ == 0 {
		goto an
	}
	aS = k
	E = aJ
	aT = aK
	F = aL
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	X = aT
aq:
	cQ = m.G1
	a0 = 0
	if base.B2i32(cQ == a0)|base.B2i32(aM == a0) != 0 {
		goto ar
	}
h:
	cS = m.G1
	if cS == 0 {
		goto as
	}
i:
	c2 = m.G1
	if c2 == 1 {
		J = f
		K = A
		L = d
		N = 2
		goto a
	}
	goto K
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	cz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = cy
	aJ = cB
	aK = cz
	aL = cA
	goto ak
at:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	goto i
al:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aM = cI
	goto am
an:
	cK = m.G0
	V = cK - 16
	m.G0 = V
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
	if aO != 0 {
		D = aO
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if aR == aQ {
		D = aQ
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	D = cL
j:
	cM = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	aS = base.B2i32(D != cM)
	E = V
	aT = D
	F = aN
	goto ao
ap:
	if aS == 0 {
		goto au
	}
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	if aW != 0 {
		W = aW
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		W = aY
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	W = cP
k:
	X = W
	goto aq
au:
	aU = F + 48
	cO = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cO + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	goto h
ar:
	m.StepsLeft = c - 1
	Fn7358(m, X, F, C)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto at
	}
	goto h
as:
	m.G0 = E + 16
	goto i
M:
	c4 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	Y = c4 & 16777215
	Z = Y << 4
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	if c5 == 0 {
		goto av
	}
aw:
	db = *(*int32)(unsafe.Add(a, _consts[17]))
	if db != 0 {
		I = Y
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	dc = *(*int32)(unsafe.Add(a, uint32(H+184)))
	dd = *(*int32)(unsafe.Add(a, uint32(H+44)))
	if dc == dd {
	}
	aa = H + 48
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	a4 = de - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+12))) = a4
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if df == 0 {
		goto ax
	}
ay:
	I = Y
	goto b
av:
	a2 = 8
	g = d + a2
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	a6 = *(*int64)(unsafe.Add(a, uint32(g)))
	a7 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ba = *(*int64)(unsafe.Add(a, uint32(g)+32))
	bb = *(*int64)(unsafe.Add(a, uint32(g)+40))
	bc = *(*int64)(unsafe.Add(a, uint32(g)+48))
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(e+56))) = bc
	*(*int64)(unsafe.Add(a, uint32(e+48))) = bb
	*(*int64)(unsafe.Add(a, uint32(e+40))) = ba
	*(*int64)(unsafe.Add(a, uint32(e+32))) = a9
	*(*int64)(unsafe.Add(a, uint32(e+24))) = a8
	*(*int64)(unsafe.Add(a, uint32(e+16))) = a7
	a3 = e + a2
	*(*int64)(unsafe.Add(a, uint32(a3))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c6
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36]))) = da
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(H+44))) = 0
	goto ay
O:
	dh = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = dh
	goto P
Q:
	m.StepsLeft = c - 1
	dj = Fn1846(m, ac)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		J = ac
		K = ab
		L = d
		N = 3
		goto a
	}
	a5 = dj
	goto R
S:
	m.G0 = b + 80
	m.StepsLeft = c
	return I
}
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bp, bq, br, bs, bt, h, bu, bv, bw, bx, by, bz, bA, aG, e int32
	var w, x, aH, aI, aa, bB, bC, bD, bE, bF, bG, bH, i, bI, bJ, aJ int32
	var aK, ab, bK, ac, aL, ad, aM, bL, z, bM, ae, bN, bO, aN, bP, aO int32
	var bQ, aP, o, A, f, bR, bS, bT, aQ, af, bU, bV, bW, bX, bY, B int32
	var bZ, b0, b1, b2, j, C, aR, ag, b3, b4, b5, b6, b7, b8, b9, ah int32
	var ca, cb, D, cc, aS, cd, ce, g, cf, ai, cg, ch, aT, ci, cj, aU int32
	var ck, aV, aW, aX, cl, cm, cn, co, cp, cq, E, cr, cs, ct, aj, cu int32
	var aY, d, cv, aZ, a0, F, k, l, cw, G, cx, ak, cy, cz, al, cA int32
	var am, c, cB, cC, H, I, cD, a1, cE, cF, cG, cH, cI, J, cJ, cK int32
	var cL, cM, K, an, ao, ap, cN, cO, cP, cQ, cR, cS, cT, cU, a2, a3 int32
	var cV, cW, a4, cX, cY, cZ, c0, c1, c2, c3, L, c4, c5, c6, a5, c7 int32
	var aq, c8, a6, ar, c9, as, a7, at, a8, da, N, db, au, dc, dd, a9 int32
	var de, ba, df, av, dg, y, O, dh, di, P, Q, dj, dk, dl, dm, dn int32
	var do, R, dp, dq, dr, ds, S, aw, ax, ay, dt, du, dv, dw, dx, dy int32
	var dz, dA, bb, bc, dB, dC, bd, dD, dE, dF, dG, dH, dI, dJ, T, dK int32
	var dL, dM, be, dN, bf, dO, bg, az, dP, aA, bh, aB, bi, dQ, U, dR int32
	var aC, dS, dT, bj, dU, bk, dV, aD, V, W, X, dW, bl, dX, dY, aE int32
	var dZ, Y, bm, bn, d0, d1, aF, d2, d3, d4, bo, d5, d6, p, q, r int32
	var s, t, u, v, d7, d8, d9, ea, eb, ec, n, ed, ee, ef int32
	_ = d3
	Z = 0
	bp = m.G1
	if bp == 2 {
		goto l
	}
	aG = l0
	e = l1
	w = l2
	x = l3
	aH = l4
	aI = Z
	aa = Z
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	i = Z
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	o = aG
	A = aH
	f = aI
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
s:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(i == aQ) != 0 {
		goto t
	}
	aY = A
u:
	d = aY
d:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	F = w
	k = x
	l = aa
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	G = o
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	al = e
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
	am = G
	c = al
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	H = am
	I = F
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	aq = I
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	y = H
	O = aq
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	P = y
	Q = O
K:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	bf = P
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	V = bf
	W = c
	X = Q
O:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	aE = X
Q:
	dZ = m.G1
	if dZ == 0 {
		goto R
	}
	Y = V
	bm = W
	bn = aE
S:
	d0 = m.G1
	if d0 == 0 {
		goto T
	}
	aF = bm
U:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	bo = Y
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
e:
	d6 = m.G1
	if d6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	by = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = bu
	e = bA
	w = bv
	x = bw
	aH = bx
	aI = by
	aa = bz
	goto m
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = v
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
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
	i = bH
	goto o
p:
	bJ = m.G0
	aJ = bJ - 32
	m.G0 = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK&2048 != 0 {
		goto aa
	}
	ab = 0
	bK = m.G0
	ac = bK - 16
	m.G0 = ac
	aL = *(*int32)(unsafe.Add(a, _consts[17]))
	if aL == ab {
		goto ab
	}
	z = aL
ac:
	if z != 0 {
		goto ad
	}
ae:
	ae = z
f:
	m.StepsLeft = b - 1
	bN = Fn2724(m, ae)
	a = m.M
	b = m.StepsLeft
	aN = bN
af:
	m.StepsLeft = b - 1
	Fn2818(m, aN, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + 16
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = bP
ag:
	if aO&8192 != 0 {
		goto ah
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aP = bQ
ai:
	o = aP
	A = 2
	f = aJ
	goto q
aa:
	aO = aK
	goto ag
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aN = bO
	goto af
ab:
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ad
	if ad == 0 {
		ae = ab
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if aM == 0 {
		ae = ab
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	z = bL
	goto ac
ad:
	bM = *(*int32)(unsafe.Add(a, _consts[18]))
	if bM == 0 {
		goto aj
	}
	goto ae
ah:
	aP = e + 12
	goto ai
r:
	switch w {
	case 0:
		d = A
		goto d
	case 1:
		goto ak
	default:
	}
	goto s
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	d = bS
	goto d
t:
	af = 0
	bU = m.G1
	if bU == 2 {
		goto al
	}
	j = w
	C = x
	aR = af
	ag = af
am:
	b3 = m.G1
	if b3 == 2 {
		goto an
	}
	ah = af
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	D = aR
aq:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(ah == aS) != 0 {
		goto ar
	}
	g = D
as:
	cf = m.G1
	if cf != 0 {
		goto at
	}
	ai = base.B2i32(j <= 0)
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
aw:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cj = m.G1
	if cj == 0 {
		goto az
	}
b:
	ck = m.G1
	if ck == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = m.G1
	if cu == 1 {
		p = o
		q = e
		r = w
		s = x
		t = A
		u = aa
		v = 0
		goto a
	}
	aY = aj
	goto u
al:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = bZ
	C = b2
	aR = b0
	ag = b1
	goto am
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aj = 0
	goto c
an:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ah = b9
	goto ao
ap:
	cb = *(*int32)(unsafe.Add(a, _consts[37]))
	D = cb
	goto aq
ar:
	m.StepsLeft = b - 1
	cd = Fn1339(m, D, j)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aV = D
		aW = ag
		aX = 0
		goto g
	}
	g = cd
	goto as
at:
	ai = ag
	goto au
av:
	if ai != 0 {
		goto b
	}
	if C == 0 {
		goto b
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1343(m, g, 0, j, C, g)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ci = m.G1
	if ci == aT {
		aV = g
		aW = ai
		aX = aT
		goto g
	}
	goto ay
az:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU&-4161537 | j<<15
	aj = g
	goto c
aA:
	aj = g
	goto c
v:
	aZ = o + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = aZ
	k = a0
	l = base.B2i32(a0 != 10)
	goto w
x:
	if l != 0 {
		am = o
		c = e
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	G = o + 8
	goto y
z:
	ak = 1
	m.StepsLeft = b - 1
	cy = Fn1341(m, ak, f)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == ak {
		p = G
		q = e
		r = F
		s = k
		t = d
		u = l
		v = ak
		goto a
	}
	al = cy
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	H = cC
	I = f + 24
	goto E
F:
	a1 = 2
	cE = m.G1
	if cE == a1 {
		goto aB
	}
	K = H
	an = 3569
	ao = a1
	ap = I
aC:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto aD
	}
	a2 = 0
aE:
	if base.B2i32(cN == 0)|base.B2i32(a2 == 0) != 0 {
		goto aF
	}
	a4 = K
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		p = H
		q = c
		r = I
		s = k
		t = d
		u = l
		v = 2
		goto a
	}
	aq = a5
	goto G
aB:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cJ
	an = cK
	ao = cL
	ap = cM
	goto aC
aI:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a5 = 0
	goto h
aD:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a2 = cU
	goto aE
aF:
	a3 = 1
	m.StepsLeft = b - 1
	cV = Fn6923(m, K, an, ao, ap, a3)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == a3 {
		goto aI
	}
	a4 = cV
	goto aG
aH:
	a5 = a4
	goto h
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&2048 != 0 {
		goto aJ
	}
	ar = 0
	c9 = m.G0
	as = c9 - 16
	m.G0 = as
	a7 = *(*int32)(unsafe.Add(a, _consts[17]))
	if a7 == ar {
		goto aK
	}
	N = a7
aL:
	if N != 0 {
		goto aM
	}
aN:
	au = N
i:
	m.StepsLeft = b - 1
	dc = Fn2724(m, au)
	a = m.M
	b = m.StepsLeft
	a9 = dc
aO:
	m.StepsLeft = b - 1
	Fn2818(m, a9, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + 16
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = de
aP:
	if ba&8192 != 0 {
		goto aQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+20)))
	av = df
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(av+16)))
	y = av
	O = base.B2i32(base.B2i32(aq&-3 != 0) == base.B2i32(dg != 0))
	goto I
aJ:
	ba = a6
	goto aP
aS:
	dd = *(*int32)(unsafe.Add(a, uint32(N+328)))
	a9 = dd
	goto aO
aK:
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	if at == 0 {
		au = ar
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if a8 == 0 {
		au = ar
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	N = da
	goto aL
aM:
	db = *(*int32)(unsafe.Add(a, _consts[18]))
	if db == 0 {
		goto aS
	}
	goto aN
aQ:
	av = c + 12
	goto aR
J:
	if O != 0 {
		Y = y
		bm = c
		bn = O
		goto S
	}
	di = *(*int32)(unsafe.Add(a, uint32(y+12)))
	P = y + 8
	Q = di
	goto K
L:
	dk = m.G1
	if dk == 2 {
		goto aT
	}
	S = Q
	aw = 136
	ax = 1
	ay = P
aU:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aV
	}
	bb = 0
aW:
	if base.B2i32(dt == 0)|base.B2i32(bb == 0) != 0 {
		goto aX
	}
	bd = S
aY:
	dD = m.G1
	if dD == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dN = m.G1
	if dN == 1 {
		p = P
		q = c
		r = Q
		s = k
		t = d
		u = l
		v = 3
		goto a
	}
	bf = be
	goto M
aT:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	dq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dp
	aw = dq
	ax = dr
	ay = ds
	goto aU
a0:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	be = 0
	goto j
aV:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bb = dA
	goto aW
aX:
	bc = 1
	m.StepsLeft = b - 1
	dB = Fn6923(m, S, aw, ax, ay, bc)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bc {
		goto a0
	}
	bd = dB
	goto aY
aZ:
	be = bd
	goto j
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&2048 != 0 {
		goto a1
	}
	az = 0
	dP = m.G0
	aA = dP - 16
	m.G0 = aA
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	if bh == az {
		goto a2
	}
	U = bh
a3:
	if U != 0 {
		goto a4
	}
a5:
	aC = U
k:
	m.StepsLeft = b - 1
	dS = Fn2724(m, aC)
	a = m.M
	b = m.StepsLeft
	bj = dS
a6:
	m.StepsLeft = b - 1
	Fn2818(m, bj, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + 16
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = dU
a7:
	if bk&8192 != 0 {
		goto a8
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aD = dV
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	V = aD
	W = aD + 8
	X = f + 16
	goto O
a1:
	bk = bg
	goto a7
ba:
	dT = *(*int32)(unsafe.Add(a, uint32(U+328)))
	bj = dT
	goto a6
a2:
	aB = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	if aB == 0 {
		aC = az
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bi == 0 {
		aC = az
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	U = dQ
	goto a3
a4:
	dR = *(*int32)(unsafe.Add(a, _consts[18]))
	if dR == 0 {
		goto ba
	}
	goto a5
a8:
	aD = c + 12
	goto a9
P:
	bl = 1
	m.StepsLeft = b - 1
	dX = Fn1341(m, bl, X)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bl {
		p = V
		q = W
		r = X
		s = k
		t = d
		u = l
		v = 4
		goto a
	}
	aE = dX
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(W))) = aE
	bo = V
	goto X
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aF = d1
	goto U
V:
	m.StepsLeft = b - 1
	d3 = Fn1353(m, aF, d)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		p = Y
		q = aF
		r = bn
		s = k
		t = d
		u = l
		v = 5
		goto a
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = d
	goto e
Z:
	m.G0 = f + 32
	m.StepsLeft = b
	return 2
}
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ao, ap, aq, ar, as, v, at, au, av, aw, r, w, x, P, ax int32
	var ay, az, aA, aB, aC, aD, Q, aE, aF, R, D, S, aG, aH, y, aI int32
	var T, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, c, s, U int32
	var E, F, G, aU, aV, aW, aX, aY, aZ, a0, g, a1, j, a2, a3, V int32
	var W, X, d, e, a4, H, Y, a5, Z, a6, a7, a8, aa, a9, f, ba int32
	var bb, z, bc, ab, bd, ac, be, I, bf, k, t, u, bg, bh, bi, ad int32
	var J, K, bj, bk, A, bl, bm, bn, ae, L, N, bo, bp, B, bq, br int32
	var bs, af, ag, ah, bt, bu, O, bv, bw, bx, l, n, o, p, by, bz int32
	var bA, bB, bC, bD, q, bE, bF, bG, ai, aj, ak, al, am, bH, an, bI int32
	var bJ, bK, bL, bM, bN, bO, C, bP, bQ, bR int32
	h = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	r = l0
	w = l1
	x = l2
	P = h
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	Q = h
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	y = P
i:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(Q == T) != 0 {
		goto j
	}
	an = r
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	r = at
	w = au
	x = av
	P = aw
	goto e
m:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = al
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Q = aD
	goto g
h:
	aF = m.G0
	R = 16
	D = aF - R
	m.G0 = D
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = S
	aG = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aH = Fn6861(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + R
	y = aH
	goto i
j:
	aJ = m.G1
	if aJ == 2 {
		goto n
	}
	c = x
	s = h
	U = h
	E = r
	F = w
	G = y
o:
	aU = m.G1
	if aU == 2 {
		goto p
	}
	g = h
q:
	a1 = m.G1
	if a1 != 0 {
		goto r
	}
	j = base.B2i32(c == 0)
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	X = h
	d = s
	e = j
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
w:
	a5 = m.G1
	Z = 0
	if base.B2i32(a5 == Z)|base.B2i32(g == Z) != 0 {
		goto x
	}
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	z = c
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	I = z
E:
	bf = m.G1
	if bf == 0 {
		ai = r
		aj = w
		ak = x
		al = y
		am = I
		goto c
	}
	k = I
	t = d
	u = e
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	bi = m.G1
	if bi == 0 {
		goto H
	}
	ad = k
	J = t
	K = u
I:
	bj = m.G1
	if bj == 0 {
		goto J
	}
	A = ad
K:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bn = m.G1
	if bn == 0 {
		goto N
	}
	ae = A
	L = J
	N = K
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	B = ae
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	af = B
	ag = L
	ah = N
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
	O = af
W:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		goto m
	}
	an = am
	goto k
n:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = aO
	s = aT
	U = aS
	E = aP
	F = aQ
	G = aR
	goto o
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = p
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	ai = r
	aj = w
	ak = x
	al = y
	am = 0
	goto c
p:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = a0
	goto q
r:
	j = U
	goto s
t:
	if j != 0 {
		k = c
		t = s
		u = j
		goto b
	}
	if c&3 != 0 {
		k = c
		t = s
		u = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		k = c
		t = s
		u = j
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = V & -2
	X = W
	d = V
	e = W
	goto u
v:
	H = X
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 17886676 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if Y != 0 {
		H = Y
		goto aa
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, e, 17886676)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = c
		n = d
		o = e
		p = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aa = c + 20
	if d&1 == 0 {
		goto ab
	}
	f = aa
ac:
	if f == 0 {
		ad = f
		J = d
		K = e
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if ba != 0 {
		ae = f
		L = d
		N = e
		goto O
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))))
	if bb&4 != 0 {
		af = f
		ag = d
		ah = e
		goto U
	}
	z = f
	goto C
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = a9
	goto ac
D:
	ab = 0
	m.StepsLeft = b - 1
	bd = Fn2077(m, z, E, F, G, ab, ab)
	a = m.M
	b = m.StepsLeft
	ac = 1
	be = m.G1
	if be == ac {
		l = z
		n = d
		o = e
		p = ac
		goto a
	}
	I = bd
	goto E
F:
	m.StepsLeft = b - 1
	Fn2296(m, k, 16820207)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		l = k
		n = t
		o = u
		p = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bk = *(*int32)(unsafe.Add(a, _consts[40]))
	A = bk
	goto K
L:
	m.StepsLeft = b - 1
	Fn2269(m, A, 16820116, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		l = A
		n = J
		o = K
		p = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bp = *(*int32)(unsafe.Add(a, _consts[40]))
	B = bp
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2269(m, B, 16820001, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		l = B
		n = L
		o = N
		p = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bu = *(*int32)(unsafe.Add(a, _consts[40]))
	O = bu
	goto W
X:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16820076, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		l = O
		n = ag
		o = ah
		p = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return an
}
func Fn2180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aK, aL, aM, aN, aO, v, aP, aQ, aR, aS, aT, aU, c, d, ak int32
	var q, r, s, aV, aW, aX, aY, aZ, a0, a1, e, a2, a3, D, al, a4 int32
	var am, a5, a6, E, a7, a8, an, ao, ac, F, f, a9, G, ap, ad, ae int32
	var af, ba, aq, bb, bc, t, u, bd, ar, be, g, w, bf, as, at, x int32
	var ag, h, H, y, bg, T, ah, ai, bh, bi, bj, au, bk, av, bl, I int32
	var U, V, bm, bn, bo, bp, aw, ax, ay, az, aA, aB, aC, aD, bq, z int32
	var J, K, L, N, br, bs, bt, W, X, Y, Z, aa, bu, bv, ab, bw int32
	var bx, by, A, O, P, Q, R, S, bz, bA, bB, aE, aF, aG, aH, aI int32
	var aJ, bC, bD, aj, bE, bF, bG, i, j, k, l, n, o, p, bH, bI int32
	var bJ, bK, bL, bM, B, bN, bO, bP int32
	C = 0
	aK = m.G1
	if aK == 2 {
		goto f
	}
	c = l0
	d = l1
	ak = C
	q = C
	r = C
	s = C
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	e = C
i:
	a2 = m.G1
	a3 = m.G1
	if a3 != 0 {
		goto j
	}
	D = base.B2i32(c == d)
k:
	if D != 0 {
		goto l
	}
	al = 1
m:
	if al != 0 {
		goto n
	}
	az = d
	aA = D
	aB = q
	aC = r
	aD = s
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	z = az
	J = aA
	K = aB
	L = aC
	N = aD
b:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 4) != 0 {
		goto q
	}
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	W = z
	X = J
	Y = K
	Z = L
	aa = N
e:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	ab = c
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 5) != 0 {
		goto v
	}
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	A = ab
	O = W
	P = X
	Q = Y
	R = Z
	S = aa
c:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 6) != 0 {
		goto y
	}
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	aE = A
	aF = O
	aG = P
	aH = Q
	aI = R
	aJ = S
B:
	bC = m.G1
	if bC == 0 {
		goto C
	}
	aj = aE
D:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 7) != 0 {
		goto E
	}
F:
	bG = m.G1
	if bG == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aP
	d = aU
	ak = aQ
	q = aR
	r = aS
	s = aT
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = p
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	m.StepsLeft = b
	return 0
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto i
j:
	D = ak
	goto k
l:
	al = a2
	goto m
n:
	a4 = m.G1
	am = 0
	if base.B2i32(a4 == am)|base.B2i32(e == am) != 0 {
		goto H
	}
	E = D
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	ac = E
	F = q
	f = r
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	ae = ac
	af = s
M:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
O:
	bc = m.G1
	if bc == 0 {
		goto P
	}
	t = ae
	u = af
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	x = d
	ag = t
	h = F
	H = f
	y = u
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	ai = ag
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 2) != 0 {
		goto V
	}
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	au = ai
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	U = au
	V = H
aa:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
ac:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
d:
	bp = m.G1
	if bp == 0 {
		goto ae
	}
	ay = x
af:
	az = ay
	aA = U
	aB = h
	aC = V
	aD = y
	goto o
H:
	m.StepsLeft = b - 1
	a5 = Fn4344(m, c, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		i = c
		j = d
		k = D
		l = q
		n = r
		o = s
		p = 0
		goto a
	}
	E = a5
	goto I
J:
	if d == 0 {
		z = d
		J = E
		K = q
		L = r
		N = s
		goto b
	}
	if d&3 != 0 {
		z = d
		J = E
		K = q
		L = r
		N = s
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8&31 != 12 {
		z = d
		J = E
		K = q
		L = r
		N = s
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ao = an & -2
	ac = ao
	F = an
	f = ao
	goto K
L:
	G = ac
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = base.B2i32(G == 17887508)
	if G == 17887508 {
		t = G
		u = ap
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ad != 0 {
		G = ad
		goto ag
	}
	ae = ad
	af = ap
	goto M
N:
	m.StepsLeft = b - 1
	Fn2295(m, f, 17887508)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bb = m.G1
	if bb == aq {
		i = c
		j = d
		k = ae
		l = F
		n = f
		o = af
		p = aq
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ar = d + 20
	if F&1 == 0 {
		goto ah
	}
	g = ar
ai:
	if g == 0 {
		W = g
		X = t
		Y = F
		Z = f
		aa = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == 10 {
		W = g
		X = t
		Y = w
		Z = f
		aa = u
		goto e
	}
	if c == 0 {
		A = c
		O = g
		P = t
		Q = w
		R = f
		S = u
		goto c
	}
	if c&3 != 0 {
		A = c
		O = g
		P = t
		Q = w
		R = f
		S = u
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&31 != 12 {
		A = c
		O = g
		P = t
		Q = w
		R = f
		S = u
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	x = g
	ag = at
	h = w
	H = as
	y = at
	goto S
ah:
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = be
	goto ai
T:
	T = ag
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 17887508 {
		au = T
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if ah != 0 {
		T = ah
		goto aj
	}
	ai = ah
	goto U
V:
	m.StepsLeft = b - 1
	Fn2295(m, y, 17887508)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		i = c
		j = x
		k = ai
		l = h
		n = H
		o = y
		p = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	av = c + 20
	if H&1 == 0 {
		goto ak
	}
	I = av
al:
	if I == 0 {
		aE = c
		aF = x
		aG = I
		aH = h
		aI = H
		aJ = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	U = I
	V = base.B2i32(h == 0)
	goto aa
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	I = bl
	goto al
ab:
	if V != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2743(m, c, h)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = c
		j = x
		k = U
		l = h
		n = V
		o = y
		p = 3
		goto a
	}
	goto d
ae:
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(x+aw)))
	*(*int32)(unsafe.Add(a, uint32(U+aw))) = ax
	ay = ax
	goto af
p:
	m.StepsLeft = b
	return c
q:
	m.StepsLeft = b - 1
	Fn2296(m, z, 16831056)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		i = c
		j = z
		k = J
		l = K
		n = L
		o = N
		p = 4
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = bv
	goto u
v:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16831024, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		i = ab
		j = W
		k = X
		l = Y
		n = Z
		o = aa
		p = 5
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn2296(m, A, 16831056)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		i = A
		j = O
		k = P
		l = Q
		n = R
		o = S
		p = 6
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = bD
	goto D
E:
	m.StepsLeft = b - 1
	Fn2269(m, aj, 16831044, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = aj
		j = aF
		k = aG
		l = aH
		n = aI
		o = aJ
		p = 7
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, c1, c2, c3, c4, c5, o, c6, c7, c8, c9, da, db, I, ap, c int32
	var bs, cd, ce, dc, dd, de, df, dg, dh, di, d, dj, dk, bt, aq, cf int32
	var cg, dl, ch, bu, ci, g, dm, ar, dn, do, cj, dp, dq, J, dr, ds int32
	var dt, du, dv, p, dw, dx, dy, dz, dA, dB, q, h, bv, ck, bw, bx int32
	var dC, dD, dE, dF, dG, dH, dI, K, dJ, dK, cl, L, dL, cm, dM, dN int32
	var as, dO, cn, N, O, dP, dQ, dR, dS, at, dT, by, dU, dV, co, dW int32
	var au, av, dX, dY, dZ, bz, d0, d1, bA, bB, d2, cp, d3, d4, d5, aw int32
	var ax, ay, az, aA, aB, d6, d7, d8, d9, ea, eb, r, ec, ed, ee, cq int32
	var ef, eg, eh, cr, ei, ej, P, ek, el, em, en, eo, s, ep, eq, er int32
	var es, et, eu, t, i, bC, cs, bD, bE, ev, ew, ex, ey, ez, eA, eB int32
	var Q, eC, eD, ct, R, eE, cu, eF, eG, aC, eH, cv, S, T, eI, eJ int32
	var eK, eL, aD, eM, bF, eN, eO, cw, eP, aE, aF, eQ, eR, eS, bG, eT int32
	var eU, bH, bI, eV, cx, eW, eX, eY, aG, aH, aI, aJ, aK, aL, eZ, e0 int32
	var e1, e2, e3, e4, u, e5, e6, e7, e8, e9, fa, fb, fc, U, fd, fe int32
	var ff, fg, fh, v, fi, fj, fk, fl, fm, fn, w, j, bJ, cy, bK, bL int32
	var fo, fp, fq, fr, fs, ft, fu, V, fv, fw, cz, W, fx, cA, fy, fz int32
	var aM, fA, cB, X, Y, fB, fC, fD, fE, aN, fF, bM, fG, fH, cC, fI int32
	var aO, aP, fJ, fK, fL, bN, fM, fN, bO, bP, fO, cD, fP, fQ, fR, aQ int32
	var aR, aS, aT, aU, aV, fS, fT, fU, fV, fW, fX, x, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, Z, f6, f7, f8, f9, ga, y, gb, gc, gd, ge, gf int32
	var gg, z, k, bQ, cE, bR, bS, gh, gi, gj, gk, gl, gm, gn, aa, gp int32
	var gq, cF, ab, gr, cG, gs, gt, aW, gu, cH, ac, ad, gv, gw, gx, gy int32
	var aX, gz, bT, gA, gB, cI, gC, aY, aZ, gD, gE, gF, bU, gG, gH, bV int32
	var bW, gI, cJ, gJ, gK, gL, a0, a1, a2, a3, a4, a5, gM, gN, gO, gP int32
	var gQ, gR, A, gS, gT, gU, gV, gW, gX, gY, gZ, ae, g0, g1, g2, g3 int32
	var g4, B, g5, g6, g7, g8, g9, ha, C, l, bX, cK, bY, bZ, hb, hc int32
	var hd, he, hf, hg, hh, af, hi, hj, cL, ag, hk, cM, hl, hm, a6, hn int32
	var cN, ah, ai, ho, hp, hq, hr, a7, hs, b0, ht, hu, cO, hv, a8, a9 int32
	var hw, hx, hy, b1, hz, hA, b2, b3, hB, cP, hC, hD, hE, ba, bb, bc int32
	var bd, be, bf, hF, hG, hH, hI, hJ, hK, D, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, aj, hT, hU, hV, hW, hX, E, hY, hZ, h0, h1, h2, h3, F int32
	var n, b4, cQ, b5, b6, h4, h5, h6, h7, h8, h9, ia, ak, ib, ic, cR int32
	var al, id, cS, ie, ig, bg, ih, cT, am, an, ii, ij, ik, il, bh, im int32
	var b7, in, io, cU, ip, bi, bj, iq, ir, is, b8, it, iu, b9, ca, iv int32
	var cV, iw, ix, iy, bk, bl, bm, bn, bo, bp, iz, iA, iB, iC, iD, iE int32
	var G, iF, iG, iH, iI, iJ, iK, bq, iL, iM, iN, br, iO, iP, cW, cb int32
	var iQ, iR, iS, cc, iT, iU, iV, iW, iX, iY, cX, cY, iZ, i0, cZ, c0 int32
	var i1, e, f, i2, i3, i4, i5, i6, i7, H, i8, i9, ja int32
	_, _, _, _, _, _ = d3, eW, fP, gJ, hC, iw
	ao = 0
	c1 = m.G1
	if c1 == 2 {
		goto u
	}
	I = l0
	ap = l1
	c = l2
	bs = l3
	cd = ao
	ce = ao
v:
	dc = m.G1
	if dc == 2 {
		goto w
	}
	d = ao
x:
	dj = m.G1
	if dj == 0 {
		goto y
	}
	bu = cd
	ci = ao
	g = ce
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	ar = bu
B:
	dn = m.G1
	if dn == 0 {
		goto C
	}
D:
	do = m.G1
	cj = 0
	if base.B2i32(do == cj)|base.B2i32(d == cj) != 0 {
		goto E
	}
F:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	eg = m.G1
	if eg == 0 {
		goto b
	}
I:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
K:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	e9 = m.G1
	if e9 == 0 {
		goto b
	}
N:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	f2 = m.G1
	if f2 == 0 {
		goto b
	}
S:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
W:
	gW = m.G1
	if gW == 0 {
		goto b
	}
X:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 8) != 0 {
		goto Y
	}
Z:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	hP = m.G1
	if hP == 0 {
		goto b
	}
ac:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(d == 10) != 0 {
		goto ad
	}
ae:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 11) != 0 {
		goto af
	}
ag:
	iJ = m.G1
	if iJ == 0 {
		goto b
	}
ah:
	iK = m.G1
	if iK != 0 {
		goto ai
	}
	bq = g + 12
aj:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 12) != 0 {
		goto ak
	}
	br = bq
al:
	iO = m.G1
	if iO == 0 {
		goto am
	}
	cW = br
an:
	cb = cW
ao:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 13) != 0 {
		goto ap
	}
aq:
	iS = m.G1
	if iS == 0 {
		goto b
	}
	cc = cb
ar:
	iT = m.G1
	if iT == 0 {
		goto as
	}
at:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 14) != 0 {
		goto au
	}
av:
	iW = m.G1
	if iW == 0 {
		goto aw
	}
ax:
	iX = m.G1
	if iX == 0 {
		goto ay
	}
b:
	iY = m.G1
	if iY == 0 {
		goto az
	}
	cZ = ar
aA:
	c0 = cZ
aB:
	i1 = m.G1
	if i1 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 24
	c5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	da = *(*int32)(unsafe.Add(a, uint32(o)+16))
	db = *(*int32)(unsafe.Add(a, uint32(o)+20))
	I = c6
	ap = c7
	c = c8
	bs = c9
	cd = db
	ce = da
	goto v
a:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = f
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ar
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 24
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
	bt = dk - 16
	m.G0 = bt
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aq
	cf = I + 84
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if cg&aq != 0 {
		goto aD
	}
	dl = cg | 1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(dl)
	ch = 0
aE:
	bu = aq
	ci = ch
	g = bt
	goto z
aD:
	ch = aq
	goto aE
A:
	if ci != 0 {
		c0 = bu
		goto aB
	}
	ar = c & 15
	goto B
C:
	switch ar {
	case 0:
		goto ax
	case 1:
	case 2:
		goto N
	case 3:
		goto I
	case 4:
		goto X
	case 5:
		goto S
	case 6:
		goto ah
	case 7:
		goto ac
	case 8:
		cb = c
		goto ao
	default:
		cc = c
		goto ar
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn2469(m, 2)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		e = c
		f = 0
		goto a
	}
	goto F
G:
	J = 0
	dr = m.G1
	if dr == 2 {
		goto aF
	}
	q = 16963001
	h = 18
	bv = J
	ck = J
	bw = J
	bx = J
aG:
	dC = m.G1
	if dC == 2 {
		goto aH
	}
	K = J
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	L = ck
aK:
	dL = m.G1
	cm = 0
	if base.B2i32(dL == cm)|base.B2i32(K == cm) != 0 {
		goto aL
	}
	as = bv
aM:
	dO = m.G1
	if dO == 0 {
		goto aN
	}
	N = bw
	O = bx
aO:
	dP = m.G1
	if dP == 0 {
		goto aP
	}
	at = as
aQ:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(K == 1) != 0 {
		goto aR
	}
	co = q
aS:
	dW = m.G1
	if dW == 0 {
		goto i
	}
	au = co
	av = at
aT:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(K == 2) != 0 {
		goto aU
	}
	bz = au
aV:
	d0 = m.G1
	if d0 == 0 {
		goto aW
	}
	bA = bz
	bB = h
aX:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(K == 3) != 0 {
		goto aY
	}
i:
	d5 = m.G1
	if d5 == 0 {
		goto aZ
	}
j:
	cq = 1
	ef = m.G1
	if ef == cq {
		e = c
		f = cq
		goto a
	}
	goto H
aF:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = dw
	h = dB
	bv = dx
	ck = dy
	bw = dz
	bx = dA
	goto aG
c:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aA
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	goto j
aH:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	K = dI
	goto aI
aJ:
	dK = m.G0
	cl = dK - 16
	m.G0 = cl
	L = cl
	goto aK
aL:
	m.StepsLeft = b - 1
	dM = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aw = q
		ax = h
		ay = bv
		az = bw
		aA = bx
		aB = 0
		goto c
	}
	as = dM
	goto aM
aN:
	cn = *(*int32)(unsafe.Add(a, _consts[41]))
	N = base.B2i32(as == cn)
	O = cn
	goto aO
aP:
	if N == 0 {
		goto a0
	}
a1:
	dS = *(*int32)(unsafe.Add(a, _consts[42]))
	at = dS
	goto aQ
a0:
	dQ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+8)))
	if 0 <= dR {
		au = q
		av = as
		goto aT
	}
	goto a1
aR:
	by = 1
	m.StepsLeft = b - 1
	dU = Fn8092(m, q, by, h, at)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == by {
		aw = q
		ax = h
		ay = at
		az = N
		aA = O
		aB = by
		goto c
	}
	co = dU
	goto aS
aU:
	m.StepsLeft = b - 1
	dY = Fn5817(m, au, h)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aw = au
		ax = h
		ay = av
		az = N
		aA = O
		aB = 2
		goto c
	}
	bz = dY
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bz
	d1 = *(*int32)(unsafe.Add(a, _consts[43]))
	bA = d1
	bB = L + 12
	goto aX
aY:
	cp = 1
	m.StepsLeft = b - 1
	d3 = Fn6986(m, av, bA, cp, bB)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == cp {
		aw = bA
		ax = bB
		ay = av
		az = N
		aA = O
		aB = 3
		goto c
	}
	goto i
aZ:
	m.G0 = L + 16
	goto j
J:
	cr = 2
	m.StepsLeft = b - 1
	Fn2469(m, cr)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = c
		f = cr
		goto a
	}
	goto K
L:
	P = 0
	ek = m.G1
	if ek == 2 {
		goto a2
	}
	t = 16959666
	i = 16
	bC = P
	cs = P
	bD = P
	bE = P
a3:
	ev = m.G1
	if ev == 2 {
		goto a4
	}
	Q = P
a5:
	eC = m.G1
	if eC == 0 {
		goto a6
	}
	R = cs
a7:
	eE = m.G1
	cu = 0
	if base.B2i32(eE == cu)|base.B2i32(Q == cu) != 0 {
		goto a8
	}
	aC = bC
a9:
	eH = m.G1
	if eH == 0 {
		goto ba
	}
	S = bD
	T = bE
bb:
	eI = m.G1
	if eI == 0 {
		goto bc
	}
	aD = aC
bd:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(Q == 1) != 0 {
		goto be
	}
	cw = t
bf:
	eP = m.G1
	if eP == 0 {
		goto k
	}
	aE = cw
	aF = aD
bg:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(Q == 2) != 0 {
		goto bh
	}
	bG = aE
bi:
	eT = m.G1
	if eT == 0 {
		goto bj
	}
	bH = bG
	bI = i
bk:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(Q == 3) != 0 {
		goto bl
	}
k:
	eY = m.G1
	if eY == 0 {
		goto bm
	}
l:
	e8 = m.G1
	if e8 == 1 {
		e = c
		f = 3
		goto a
	}
	goto M
a2:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	eq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	er = *(*int32)(unsafe.Add(a, uint32(s)+12))
	es = *(*int32)(unsafe.Add(a, uint32(s)+16))
	et = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ep
	i = eu
	bC = eq
	cs = er
	bD = es
	bE = et
	goto a3
d:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aL
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aK
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
	goto l
a4:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	Q = eB
	goto a5
a6:
	eD = m.G0
	ct = eD - 16
	m.G0 = ct
	R = ct
	goto a7
a8:
	m.StepsLeft = b - 1
	eF = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aG = t
		aH = i
		aI = bC
		aJ = bD
		aK = bE
		aL = 0
		goto d
	}
	aC = eF
	goto a9
ba:
	cv = *(*int32)(unsafe.Add(a, _consts[41]))
	S = base.B2i32(aC == cv)
	T = cv
	goto bb
bc:
	if S == 0 {
		goto bn
	}
bo:
	eL = *(*int32)(unsafe.Add(a, _consts[42]))
	aD = eL
	goto bd
bn:
	eJ = *(*int32)(unsafe.Add(a, uint32(T+12)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+8)))
	if 0 <= eK {
		aE = t
		aF = aC
		goto bg
	}
	goto bo
be:
	bF = 1
	m.StepsLeft = b - 1
	eN = Fn8092(m, t, bF, i, aD)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bF {
		aG = t
		aH = i
		aI = aD
		aJ = S
		aK = T
		aL = bF
		goto d
	}
	cw = eN
	goto bf
bh:
	m.StepsLeft = b - 1
	eR = Fn5817(m, aE, i)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		aG = aE
		aH = i
		aI = aF
		aJ = S
		aK = T
		aL = 2
		goto d
	}
	bG = eR
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bG
	eU = *(*int32)(unsafe.Add(a, _consts[43]))
	bH = eU
	bI = R + 12
	goto bk
bl:
	cx = 1
	m.StepsLeft = b - 1
	eW = Fn6986(m, aF, bH, cx, bI)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cx {
		aG = bH
		aH = bI
		aI = aF
		aJ = S
		aK = T
		aL = 3
		goto d
	}
	goto k
bm:
	m.G0 = R + 16
	goto l
O:
	m.StepsLeft = b - 1
	Fn2469(m, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = c
		f = 4
		goto a
	}
	goto P
Q:
	U = 0
	fd = m.G1
	if fd == 2 {
		goto bp
	}
	w = 16963929
	j = 17
	bJ = U
	cy = U
	bK = U
	bL = U
bq:
	fo = m.G1
	if fo == 2 {
		goto br
	}
	V = U
bs:
	fv = m.G1
	if fv == 0 {
		goto bt
	}
	W = cy
bu:
	fx = m.G1
	cA = 0
	if base.B2i32(fx == cA)|base.B2i32(V == cA) != 0 {
		goto bv
	}
	aM = bJ
bw:
	fA = m.G1
	if fA == 0 {
		goto bx
	}
	X = bK
	Y = bL
by:
	fB = m.G1
	if fB == 0 {
		goto bz
	}
	aN = aM
bA:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(V == 1) != 0 {
		goto bB
	}
	cC = w
bC:
	fI = m.G1
	if fI == 0 {
		goto m
	}
	aO = cC
	aP = aN
bD:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(V == 2) != 0 {
		goto bE
	}
	bN = aO
bF:
	fM = m.G1
	if fM == 0 {
		goto bG
	}
	bO = bN
	bP = j
bH:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(V == 3) != 0 {
		goto bI
	}
m:
	fR = m.G1
	if fR == 0 {
		goto bJ
	}
n:
	f1 = m.G1
	if f1 == 1 {
		e = c
		f = 5
		goto a
	}
	goto R
bp:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 24
	fh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	fj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = fi
	j = fn
	bJ = fj
	cy = fk
	bK = fl
	bL = fm
	goto bq
e:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = aV
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aU
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	goto n
br:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	V = fu
	goto bs
bt:
	fw = m.G0
	cz = fw - 16
	m.G0 = cz
	W = cz
	goto bu
bv:
	m.StepsLeft = b - 1
	fy = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		aQ = w
		aR = j
		aS = bJ
		aT = bK
		aU = bL
		aV = 0
		goto e
	}
	aM = fy
	goto bw
bx:
	cB = *(*int32)(unsafe.Add(a, _consts[41]))
	X = base.B2i32(aM == cB)
	Y = cB
	goto by
bz:
	if X == 0 {
		goto bK
	}
bL:
	fE = *(*int32)(unsafe.Add(a, _consts[42]))
	aN = fE
	goto bA
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+8)))
	if 0 <= fD {
		aO = w
		aP = aM
		goto bD
	}
	goto bL
bB:
	bM = 1
	m.StepsLeft = b - 1
	fG = Fn8092(m, w, bM, j, aN)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == bM {
		aQ = w
		aR = j
		aS = aN
		aT = X
		aU = Y
		aV = bM
		goto e
	}
	cC = fG
	goto bC
bE:
	m.StepsLeft = b - 1
	fK = Fn5817(m, aO, j)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aQ = aO
		aR = j
		aS = aP
		aT = X
		aU = Y
		aV = 2
		goto e
	}
	bN = fK
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bN
	fN = *(*int32)(unsafe.Add(a, _consts[43]))
	bO = fN
	bP = W + 12
	goto bH
bI:
	cD = 1
	m.StepsLeft = b - 1
	fP = Fn6986(m, aP, bO, cD, bP)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == cD {
		aQ = bO
		aR = bP
		aS = aP
		aT = X
		aU = Y
		aV = 3
		goto e
	}
	goto m
bJ:
	m.G0 = W + 16
	goto n
T:
	m.StepsLeft = b - 1
	Fn2469(m, 2)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		e = c
		f = 6
		goto a
	}
	goto U
V:
	Z = 0
	f6 = m.G1
	if f6 == 2 {
		goto bM
	}
	z = 16962915
	k = 16
	bQ = Z
	cE = Z
	bR = Z
	bS = Z
bN:
	gh = m.G1
	if gh == 2 {
		goto bO
	}
	aa = Z
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	ab = cE
bR:
	gr = m.G1
	cG = 0
	if base.B2i32(gr == cG)|base.B2i32(aa == cG) != 0 {
		goto bS
	}
	aW = bQ
bT:
	gu = m.G1
	if gu == 0 {
		goto bU
	}
	ac = bR
	ad = bS
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	aX = aW
bX:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(aa == 1) != 0 {
		goto bY
	}
	cI = z
bZ:
	gC = m.G1
	if gC == 0 {
		goto o
	}
	aY = cI
	aZ = aX
b0:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(aa == 2) != 0 {
		goto b1
	}
	bU = aY
b2:
	gG = m.G1
	if gG == 0 {
		goto b3
	}
	bV = bU
	bW = k
b4:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aa == 3) != 0 {
		goto b5
	}
o:
	gL = m.G1
	if gL == 0 {
		goto b6
	}
p:
	gV = m.G1
	if gV == 1 {
		e = c
		f = 7
		goto a
	}
	goto W
bM:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 24
	ga = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	gc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = gb
	k = gg
	bQ = gc
	cE = gd
	bR = ge
	bS = gf
	goto bN
f:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = a5
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a4
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 24
	goto p
bO:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aa = gn
	goto bP
bQ:
	gq = m.G0
	cF = gq - 16
	m.G0 = cF
	ab = cF
	goto bR
bS:
	m.StepsLeft = b - 1
	gs = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		a0 = z
		a1 = k
		a2 = bQ
		a3 = bR
		a4 = bS
		a5 = 0
		goto f
	}
	aW = gs
	goto bT
bU:
	cH = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = base.B2i32(aW == cH)
	ad = cH
	goto bV
bW:
	if ac == 0 {
		goto b7
	}
b8:
	gy = *(*int32)(unsafe.Add(a, _consts[42]))
	aX = gy
	goto bX
b7:
	gw = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+8)))
	if 0 <= gx {
		aY = z
		aZ = aW
		goto b0
	}
	goto b8
bY:
	bT = 1
	m.StepsLeft = b - 1
	gA = Fn8092(m, z, bT, k, aX)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == bT {
		a0 = z
		a1 = k
		a2 = aX
		a3 = ac
		a4 = ad
		a5 = bT
		goto f
	}
	cI = gA
	goto bZ
b1:
	m.StepsLeft = b - 1
	gE = Fn5817(m, aY, k)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		a0 = aY
		a1 = k
		a2 = aZ
		a3 = ac
		a4 = ad
		a5 = 2
		goto f
	}
	bU = gE
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bU
	gH = *(*int32)(unsafe.Add(a, _consts[43]))
	bV = gH
	bW = ab + 12
	goto b4
b5:
	cJ = 1
	m.StepsLeft = b - 1
	gJ = Fn6986(m, aZ, bV, cJ, bW)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == cJ {
		a0 = bV
		a1 = bW
		a2 = aZ
		a3 = ac
		a4 = ad
		a5 = 3
		goto f
	}
	goto o
b6:
	m.G0 = ab + 16
	goto p
Y:
	m.StepsLeft = b - 1
	Fn2469(m, 2)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = c
		f = 8
		goto a
	}
	goto Z
aa:
	ae = 0
	g0 = m.G1
	if g0 == 2 {
		goto b9
	}
	C = 16964177
	l = 31
	bX = ae
	cK = ae
	bY = ae
	bZ = ae
ca:
	hb = m.G1
	if hb == 2 {
		goto cb
	}
	af = ae
cc:
	hi = m.G1
	if hi == 0 {
		goto cd
	}
	ag = cK
ce:
	hk = m.G1
	cM = 0
	if base.B2i32(hk == cM)|base.B2i32(af == cM) != 0 {
		goto cf
	}
	a6 = bX
cg:
	hn = m.G1
	if hn == 0 {
		goto ch
	}
	ah = bY
	ai = bZ
ci:
	ho = m.G1
	if ho == 0 {
		goto cj
	}
	a7 = a6
ck:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(af == 1) != 0 {
		goto cl
	}
	cO = C
cm:
	hv = m.G1
	if hv == 0 {
		goto q
	}
	a8 = cO
	a9 = a7
cn:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(af == 2) != 0 {
		goto co
	}
	b1 = a8
cp:
	hz = m.G1
	if hz == 0 {
		goto cq
	}
	b2 = b1
	b3 = l
cr:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(af == 3) != 0 {
		goto cs
	}
q:
	hE = m.G1
	if hE == 0 {
		goto ct
	}
r:
	hO = m.G1
	if hO == 1 {
		e = c
		f = 9
		goto a
	}
	goto ab
b9:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 24
	g4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(B)))
	g6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ha = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = g5
	l = ha
	bX = g6
	cK = g7
	bY = g8
	bZ = g9
	goto ca
g:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = bf
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = be
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 24
	goto r
cb:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	af = hh
	goto cc
cd:
	hj = m.G0
	cL = hj - 16
	m.G0 = cL
	ag = cL
	goto ce
cf:
	m.StepsLeft = b - 1
	hl = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		ba = C
		bb = l
		bc = bX
		bd = bY
		be = bZ
		bf = 0
		goto g
	}
	a6 = hl
	goto cg
ch:
	cN = *(*int32)(unsafe.Add(a, _consts[41]))
	ah = base.B2i32(a6 == cN)
	ai = cN
	goto ci
cj:
	if ah == 0 {
		goto cu
	}
cv:
	hr = *(*int32)(unsafe.Add(a, _consts[42]))
	a7 = hr
	goto ck
cu:
	hp = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+8)))
	if 0 <= hq {
		a8 = C
		a9 = a6
		goto cn
	}
	goto cv
cl:
	b0 = 1
	m.StepsLeft = b - 1
	ht = Fn8092(m, C, b0, l, a7)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == b0 {
		ba = C
		bb = l
		bc = a7
		bd = ah
		be = ai
		bf = b0
		goto g
	}
	cO = ht
	goto cm
co:
	m.StepsLeft = b - 1
	hx = Fn5817(m, a8, l)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		ba = a8
		bb = l
		bc = a9
		bd = ah
		be = ai
		bf = 2
		goto g
	}
	b1 = hx
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b1
	hA = *(*int32)(unsafe.Add(a, _consts[43]))
	b2 = hA
	b3 = ag + 12
	goto cr
cs:
	cP = 1
	m.StepsLeft = b - 1
	hC = Fn6986(m, a9, b2, cP, b3)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == cP {
		ba = b2
		bb = b3
		bc = a9
		bd = ah
		be = ai
		bf = 3
		goto g
	}
	goto q
ct:
	m.G0 = ag + 16
	goto r
ad:
	m.StepsLeft = b - 1
	Fn2469(m, 2)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		e = c
		f = 10
		goto a
	}
	goto ae
af:
	aj = 0
	hT = m.G1
	if hT == 2 {
		goto cw
	}
	F = 16959585
	n = 17
	b4 = aj
	cQ = aj
	b5 = aj
	b6 = aj
cx:
	h4 = m.G1
	if h4 == 2 {
		goto cy
	}
	ak = aj
cz:
	ib = m.G1
	if ib == 0 {
		goto cA
	}
	al = cQ
cB:
	id = m.G1
	cS = 0
	if base.B2i32(id == cS)|base.B2i32(ak == cS) != 0 {
		goto cC
	}
	bg = b4
cD:
	ih = m.G1
	if ih == 0 {
		goto cE
	}
	am = b5
	an = b6
cF:
	ii = m.G1
	if ii == 0 {
		goto cG
	}
	bh = bg
cH:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(ak == 1) != 0 {
		goto cI
	}
	cU = F
cJ:
	ip = m.G1
	if ip == 0 {
		goto s
	}
	bi = cU
	bj = bh
cK:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(ak == 2) != 0 {
		goto cL
	}
	b8 = bi
cM:
	it = m.G1
	if it == 0 {
		goto cN
	}
	b9 = b8
	ca = n
cO:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(ak == 3) != 0 {
		goto cP
	}
s:
	iy = m.G1
	if iy == 0 {
		goto cQ
	}
t:
	iI = m.G1
	if iI == 1 {
		e = c
		f = 11
		goto a
	}
	goto ag
cw:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 24
	hX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = hY
	n = h3
	b4 = hZ
	cQ = h0
	b5 = h1
	b6 = h2
	goto cx
h:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = bp
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bo
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 24
	goto t
cy:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ak = ia
	goto cz
cA:
	ic = m.G0
	cR = ic - 16
	m.G0 = cR
	al = cR
	goto cB
cC:
	m.StepsLeft = b - 1
	ie = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bk = F
		bl = n
		bm = b4
		bn = b5
		bo = b6
		bp = 0
		goto h
	}
	bg = ie
	goto cD
cE:
	cT = *(*int32)(unsafe.Add(a, _consts[41]))
	am = base.B2i32(bg == cT)
	an = cT
	goto cF
cG:
	if am == 0 {
		goto cR
	}
cS:
	il = *(*int32)(unsafe.Add(a, _consts[42]))
	bh = il
	goto cH
cR:
	ij = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+8)))
	if 0 <= ik {
		bi = F
		bj = bg
		goto cK
	}
	goto cS
cI:
	b7 = 1
	m.StepsLeft = b - 1
	in = Fn8092(m, F, b7, n, bh)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == b7 {
		bk = F
		bl = n
		bm = bh
		bn = am
		bo = an
		bp = b7
		goto h
	}
	cU = in
	goto cJ
cL:
	m.StepsLeft = b - 1
	ir = Fn5817(m, bi, n)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		bk = bi
		bl = n
		bm = bj
		bn = am
		bo = an
		bp = 2
		goto h
	}
	b8 = ir
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b8
	iu = *(*int32)(unsafe.Add(a, _consts[43]))
	b9 = iu
	ca = al + 12
	goto cO
cP:
	cV = 1
	m.StepsLeft = b - 1
	iw = Fn6986(m, bj, b9, cV, ca)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == cV {
		bk = b9
		bl = ca
		bm = bj
		bn = am
		bo = an
		bp = 3
		goto h
	}
	goto s
cQ:
	m.G0 = al + 16
	goto t
ai:
	bq = c
	goto aj
ak:
	m.StepsLeft = b - 1
	iM = Fn2406(m, ap, bq, 0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		e = bq
		f = 12
		goto a
	}
	br = iM
	goto al
am:
	iP = base.B2i32(br&1 == 0)
	if br&1 == 0 {
		goto b
	}
	cW = iP
	goto an
ap:
	m.StepsLeft = b - 1
	Fn2395(m, I, ap, 2, bs)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		e = cb
		f = 13
		goto a
	}
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	goto at
au:
	m.StepsLeft = b - 1
	Fn2289(m, 16882316, g)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		e = cc
		f = 14
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto b
az:
	cX = I + 84
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if cY&1 != 0 {
		goto cT
	}
cU:
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cZ = i0
	goto aA
cT:
	iZ = cY & 254
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(iZ)
	goto cU
aC:
	m.G0 = g + 16
	m.StepsLeft = b
	return c0
}
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, a5, a6, a7, a8, a9, w, ba, bb, bc, bd, be, bf, d, f, D int32
	var ax, ay, e, bg, bh, bi, bj, bk, bl, bm, g, bn, ab, h, bo, ac int32
	var bp, bq, br, bs, L, bt, az, bu, bv, ad, bw, E, bx, by, N, bz int32
	var bA, bB, bC, bD, bE, aA, bF, bG, O, ae, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, aB, bP, bQ, aC, bR, bS, bT, bU, bV, bW, bX, aD, bY, bZ int32
	var b0, aE, aF, b1, x, b2, aG, i, c, b3, b4, P, b5, b6, b7, af int32
	var b8, r, b9, ca, Q, cb, cc, cd, ce, cf, cg, aH, ch, ci, R, ag int32
	var cj, ck, cl, cm, cn, co, cp, cq, aI, cr, cs, aJ, ct, cu, cv, cw int32
	var cx, cy, cz, aK, cA, cB, cC, aL, cD, s, cE, cF, t, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, u, cO, cP, cQ, cR, cS, cT, cU, aM, cV, cW int32
	var aN, aO, aP, F, aQ, S, cX, aR, ah, cY, ai, aS, cZ, aj, c0, aT int32
	var aU, c1, c2, c3, c4, c5, c6, c7, aV, c8, c9, da, db, dc, aW, dd int32
	var ak, de, y, z, T, df, dg, A, U, dh, di, dj, al, dk, dl, V int32
	var W, dm, dn, do, dp, dq, dr, aX, ds, dt, X, am, du, dv, dw, dx int32
	var dy, dz, dA, dB, aY, dC, dD, aZ, dE, dF, dG, dH, dI, dJ, dK, a0 int32
	var dL, dM, dN, a1, dO, G, dP, an, ao, ap, a2, aq, ar, dQ, as, dR int32
	var dS, dT, a3, B, H, v, I, J, dU, at, au, av, dV, a4, Y, aw int32
	var Z, dW, aa, dX, j, k, l, n, o, p, q, dY, dZ, d0, d1, d2 int32
	var d3, C, d4, d5, d6 int32
	K = 0
	a5 = m.G1
	if a5 == 2 {
		goto o
	}
	d = l0
	f = l1
	D = l2
	ax = K
	ay = K
	e = K
p:
	bg = m.G1
	if bg == 2 {
		goto q
	}
	g = K
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	ab = ax
	h = ay
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	ac = ab
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	L = ac
x:
	bt = m.G1
	az = 0
	if base.B2i32(bt == az)|base.B2i32(g == az) != 0 {
		goto y
	}
	ad = L
z:
	bw = m.G1
	if bw != 0 {
		goto A
	}
	E = base.B2i32(ad == 0)
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	N = D
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	x = d
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
	i = x
	c = N
H:
	b3 = m.G1
	if b3 == 0 {
		goto I
	}
	P = E
J:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	af = P
L:
	b8 = m.G1
	if b8 != 0 {
		goto M
	}
	r = base.B2i32(af == 0)
N:
	b9 = m.G1
	if b9 == 0 {
		goto O
	}
	Q = f
P:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	s = e
R:
	cE = m.G1
	if cE == 0 {
		goto S
	}
	t = Q
T:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	ak = i
V:
	de = m.G1
	if de == 0 {
		goto W
	}
	y = ak
	z = t
	T = s
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	A = r
	U = h
Z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	al = U
ab:
	dk = m.G1
	if dk == 0 {
		goto ac
	}
	V = al
	W = T
ad:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
	G = W
af:
	dP = m.G1
	if dP == 0 {
		goto ag
	}
	an = y
	ao = z
	ap = c
	a2 = A
	aq = V
	ar = G
ah:
	dQ = m.G1
	if dQ != 0 {
		goto ai
	}
	as = 2
aj:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
	a3 = aq
al:
	B = ao
	H = ap
	v = as
	I = a3
	J = ar
b:
	dU = m.G1
	if dU == 0 {
		goto am
	}
	at = H
	au = v
	av = J
f:
	dV = m.G1
	if dV != 0 {
		goto an
	}
	a4 = 5
ao:
	Y = at
	aw = av
	Z = a4
g:
	dW = m.G1
	if dW == 0 {
		goto ap
	}
aq:
	aa = Z
d:
	dX = m.G1
	if dX == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	be = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = ba
	f = bf
	D = bb
	ax = bc
	ay = bd
	e = be
	goto p
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = q
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	m.StepsLeft = b
	return 0
q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	g = bm
	goto r
s:
	ab = 0
	h = base.B2i32(d == 2)
	goto t
u:
	if h != 0 {
		aa = ab
		goto d
	}
	ac = base.B2i32(d == 0)
	goto v
w:
	if ac != 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 == 26 {
		br = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
		B = f
		H = D
		v = 2
		I = br
		J = e
		goto b
	}
h:
	bs = *(*int32)(unsafe.Add(a, _consts[44]))
	L = bs
	goto x
y:
	m.StepsLeft = b - 1
	bu = Fn4349(m, d, L)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = d
		k = f
		l = D
		n = L
		o = h
		p = e
		q = 0
		goto a
	}
	ad = bu
	goto z
A:
	E = ad
	goto B
C:
	if E != 0 {
		i = d
		c = D
		goto H
	}
	by = *(*int32)(unsafe.Add(a, _consts[46]))
	N = by
	goto D
E:
	bA = m.G1
	if bA == 2 {
		goto as
	}
	O = d
	ae = N
at:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto au
	}
	aB = 0
av:
	if base.B2i32(bH == 0)|base.B2i32(aB == 0) != 0 {
		goto aw
	}
	aC = O
ax:
	bR = m.G1
	if bR == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = 1
	b1 = m.G1
	if b1 == aF {
		j = d
		k = f
		l = N
		n = E
		o = h
		p = e
		q = aF
		goto a
	}
	x = aE
	goto F
as:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	O = bF
	ae = bG
	goto at
az:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = O
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ae
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	aE = 0
	goto i
au:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aB = bO
	goto av
aw:
	m.StepsLeft = b - 1
	bP = Fn6759(m, O, ae, 2)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto az
	}
	aC = bP
	goto ax
ay:
	aE = aC
	goto i
G:
	aG = base.B2i32(x&1 == 0)
	if x&1 == 0 {
		an = x
		ao = f
		ap = aG
		a2 = E
		aq = h
		ar = e
		goto ah
	}
	B = f
	H = aG
	v = 2
	I = x >> 1
	J = e
	goto b
I:
	b4 = *(*int32)(unsafe.Add(a, _consts[45]))
	P = b4
	goto J
K:
	m.StepsLeft = b - 1
	b6 = Fn4349(m, i, P)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = i
		k = f
		l = c
		n = P
		o = h
		p = e
		q = 2
		goto a
	}
	af = b6
	goto L
M:
	r = af
	goto N
O:
	if r != 0 {
		y = i
		z = f
		T = e
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, _consts[47]))
	Q = ca
	goto P
Q:
	cc = m.G1
	if cc == 2 {
		goto aA
	}
	R = i
	ag = Q
aB:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto aC
	}
	aI = 0
aD:
	if base.B2i32(cj == 0)|base.B2i32(aI == 0) != 0 {
		goto aE
	}
	aJ = R
aF:
	ct = m.G1
	if ct == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cD = m.G1
	if cD == 1 {
		j = i
		k = Q
		l = c
		n = r
		o = h
		p = e
		q = 3
		goto a
	}
	s = aL
	goto R
aA:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aH)))
	ci = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	R = ch
	ag = ci
	goto aB
aH:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = R
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ag
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aL = 0
	goto j
aC:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aI = cq
	goto aD
aE:
	m.StepsLeft = b - 1
	cr = Fn6759(m, R, ag, 2)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aH
	}
	aJ = cr
	goto aF
aG:
	aL = aJ
	goto j
S:
	if s == 23 {
		at = c
		au = r
		av = s
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, _consts[45]))
	t = cF
	goto T
U:
	cH = m.G1
	if cH == 2 {
		goto aI
	}
	u = i
aJ:
	cO = m.G1
	if cO == 2 {
		goto aK
	}
	aM = 0
aL:
	cV = m.G1
	if cV == 0 {
		goto aM
	}
	aj = u
aN:
	c0 = m.G1
	aT = 0
	if base.B2i32(c0 == aT)|base.B2i32(aM == aT) != 0 {
		goto aO
	}
aP:
	c2 = m.G1
	if c2 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dd = m.G1
	if dd == 1 {
		j = i
		k = t
		l = c
		n = r
		o = h
		p = s
		q = 4
		goto a
	}
	ak = aW
	goto V
aI:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	u = cN
	goto aJ
aR:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aU
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + aV
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aj
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + aV
	aW = 0
	goto k
aK:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = cU
	goto aL
aM:
	if t == 0 {
		goto e
	}
	if t&3 != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = cW & 31
	aO = 2
	if base.B2i32(uint32(aO) <= uint32(aN-aO))&base.B2i32(aN != 28) != 0 {
		goto e
	}
	if u == 0 {
		goto l
	}
	if u&3 != 0 {
		goto l
	}
	F = u + 4
c:
	aQ = 0
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if S == aQ {
		ai = aQ
		goto m
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if cX&8220 == 0 {
		goto aS
	}
	aR = S
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if cY&8220 != 0 {
		aR = ah
		goto aT
	}
	ai = ah
m:
	if ai == t {
		goto aU
	}
	aS = 0
aV:
	aW = aS
	goto k
e:
	cZ = *(*int32)(unsafe.Add(a, _consts[14]))
	aj = cZ
	goto aN
l:
	switch u {
	case 0:
		F = 18650180
		goto c
	default:
	case 2:
		goto aW
	case 6:
		goto aX
	}
	if u&1 != 0 {
		goto aY
	}
	aP = 18651740
aZ:
	F = aP
	goto c
aX:
	F = 18650176
	goto c
aW:
	F = 18650172
	goto c
aY:
	aP = 18650108
	goto aZ
aS:
	ai = S
	goto m
aU:
	aS = 6
	goto aV
aO:
	aU = 0
	m.StepsLeft = b - 1
	Fn2269(m, aj, 16878239, aU)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aR
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if ak == 0 {
		at = c
		au = r
		av = s
		goto f
	}
	Y = c
	aw = s
	Z = 4
	goto g
Y:
	dg = *(*int32)(unsafe.Add(a, _consts[48]))
	A = 3
	U = dg
	goto Z
aa:
	m.StepsLeft = b - 1
	di = Fn4349(m, y, U)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = y
		k = z
		l = c
		n = A
		o = U
		p = T
		q = 5
		goto a
	}
	al = di
	goto ab
ac:
	if al != 0 {
		dl = *(*int32)(unsafe.Add(a, _consts[47]))
		V = 1
		W = dl
		goto ad
	}
	B = z
	H = c
	v = A
	I = 1
	J = T
	goto b
ae:
	dn = m.G1
	if dn == 2 {
		goto a0
	}
	X = y
	am = W
a1:
	du = m.G1
	dv = m.G1
	if dv == 2 {
		goto a2
	}
	aY = 0
a3:
	if base.B2i32(du == 0)|base.B2i32(aY == 0) != 0 {
		goto a4
	}
	aZ = X
a5:
	dE = m.G1
	if dE == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dO = m.G1
	if dO == 1 {
		j = y
		k = z
		l = c
		n = A
		o = V
		p = W
		q = 6
		goto a
	}
	G = a1
	goto af
a0:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aX)))
	dt = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	X = ds
	am = dt
	goto a1
a7:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = X
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = am
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	a1 = 0
	goto n
a2:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aY = dB
	goto a3
a4:
	m.StepsLeft = b - 1
	dC = Fn6759(m, X, am, 2)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a7
	}
	aZ = dC
	goto a5
a6:
	a1 = aZ
	goto n
ag:
	if G&1 == 0 {
		B = z
		H = c
		v = A
		I = V
		J = G
		goto b
	}
	Y = c
	aw = G
	Z = 4
	goto g
ai:
	as = a2
	goto aj
ak:
	m.StepsLeft = b - 1
	dS = Fn4175(m, an)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = an
		k = ao
		l = ap
		n = as
		o = aq
		p = ar
		q = 7
		goto a
	}
	a3 = dS
	goto al
am:
	if B == 0 {
		aa = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	m.StepsLeft = b
	return v
an:
	a4 = au
	goto ao
ap:
	if Y == 0 {
		aa = Z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw >> 1
	goto aq
ar:
	m.StepsLeft = b
	return aa
}
func Fn2430(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bb, bc, bd, be, bf, q, bg, bh, bi, bj, bk, bl, bm, d, c int32
	var at, G, au, z, r, bn, bo, bp, bq, br, bs, bt, e, bu, bv, av int32
	var bw, af, s, bx, aw, ag, by, ax, ah, bz, bA, bB, bC, bD, ay, bE int32
	var bF, az, aA, bG, bH, bI, bJ, bK, bL, bM, aB, bN, bO, aC, bP, H int32
	var I, bQ, bR, aD, J, bS, aE, bT, bU, aF, ai, bV, bW, bX, bY, bZ int32
	var b0, b1, aG, b2, b3, b4, aH, b5, f, b6, b7, b8, b9, aI, x, K int32
	var ca, aj, cb, L, A, B, cc, cd, aJ, ce, N, cf, aK, cg, aL, aM int32
	var y, O, P, Q, ch, aN, aO, aP, aQ, ak, g, h, R, ci, aR, S int32
	var T, cj, aS, ck, cl, cm, cn, aT, U, t, co, cp, cq, aU, cr, C int32
	var D, cs, aV, ct, cu, cv, al, cw, V, cx, cy, cz, cA, cB, cC, aW int32
	var cD, cE, W, am, cF, cG, cH, cI, cJ, cK, cL, cM, aX, cN, cO, aY int32
	var cP, cQ, cR, cS, cT, cU, cV, aZ, cW, cX, cY, a0, cZ, E, c0, c1 int32
	var X, a1, c2, c3, c4, Y, a2, c5, c6, Z, c7, aa, c8, c9, da, db int32
	var dc, ab, dd, de, df, dg, u, a3, a4, a5, dh, di, dj, dk, dl, dm int32
	var dn, a6, do, dp, an, a7, F, dq, dr, ao, ac, ap, aq, ds, a8, dt int32
	var du, ad, dv, a9, dw, dx, ar, dy, dz, dA, dB, dC, dD, ae, dE, dF int32
	var dG, ba, dH, as, dI, dJ, dK, dL, i, j, k, l, n, o, p, dM int32
	var dN, dO, dP, dQ, dR, v, dS, dT, dU int32
	w = 0
	bb = m.G1
	if bb == 2 {
		goto l
	}
	d = l0
	c = l1
	at = w
	G = w
	au = w
	z = w
	r = w
m:
	bn = m.G1
	if bn == 2 {
		goto n
	}
	e = w
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	af = at
	s = au
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	ag = af
s:
	by = m.G1
	ax = 0
	if base.B2i32(by == ax)|base.B2i32(e == ax) != 0 {
		goto t
	}
	f = G
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	x = ag
	K = z
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	L = f
	A = K
	B = r
y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	N = L
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	aL = x
	aM = N
C:
	y = aL
	O = aM
	P = A
	Q = B
c:
	ch = m.G1
	if ch != 0 {
		goto D
	}
	aN = c + 16
	if y != 0 {
		goto E
	}
	aO = aN
F:
	aP = aN
	aQ = aO
G:
	ak = aP
	g = P
	h = Q
	R = aQ
d:
	ci = m.G1
	if ci == 0 {
		goto H
	}
	S = R
	T = ak
I:
	cj = m.G1
	if T != 0 {
		goto J
	}
	aS = 1
K:
	if aS != 0 {
		goto L
	}
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	U = S
	t = T
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	C = c
	D = U
Q:
	cs = m.G1
	if D != 0 {
		goto R
	}
	aV = 1
S:
	if aV != 0 {
		goto T
	}
	V = D
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	E = C
W:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto X
	}
	X = base.B2i32(E == 2)
Y:
	if X != 0 {
		goto Z
	}
	a1 = 1
aa:
	if a1 != 0 {
		goto ab
	}
ac:
	c4 = m.G1
	if c4 == 0 {
		goto ad
	}
	Y = E
	a2 = X
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	Z = a2
ag:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	as = d
ai:
	dI = m.G1
	if dI == 0 {
		goto aj
	}
ak:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
	m.StepsLeft = b
	return
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bg
	c = bm
	at = bh
	G = bi
	au = bj
	z = bk
	r = bl
	goto m
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = p
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 28
	m.StepsLeft = b
	return
n:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	e = bt
	goto o
p:
	bv = m.G0
	av = bv - 16
	m.G0 = av
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	af = base.B2i32(bw&1 == 0)
	s = av
	goto q
r:
	if af == 0 {
		goto ao
	}
ap:
	ak = G
	g = z
	h = r
	R = c + 16
	goto d
aq:
	ag = aw
	goto s
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aw != 0 {
		goto aq
	}
	goto ap
t:
	ah = 0
	bz = m.G1
	if bz == 2 {
		goto ar
	}
	az = ah
	aA = ah
as:
	bG = m.G1
	if bG == 2 {
		goto at
	}
	aB = ah
au:
	bN = m.G1
	if bN == 0 {
		goto av
	}
	H = az
	I = aA
aw:
	bQ = m.G1
	if bQ == 0 {
		goto ax
	}
	J = H
ay:
	bS = m.G1
	aE = 0
	if base.B2i32(bS == aE)|base.B2i32(aB == aE) != 0 {
		goto az
	}
	aF = J
aA:
	ai = aF
e:
	bV = m.G1
	if bV == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b5 = m.G1
	if b5 == 1 {
		i = d
		j = c
		k = ag
		l = G
		n = z
		o = r
		p = 0
		goto a
	}
	f = aH
	goto u
ar:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bE
	aA = bF
	goto as
aC:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = J
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = I
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	aH = 0
	goto f
at:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aB = bM
	goto au
av:
	bO = m.G0
	aC = bO - 16
	m.G0 = aC
	bP = *(*int32)(unsafe.Add(a, _consts[49]))
	H = bP
	I = aC
	goto aw
ax:
	if H == 0 {
		goto aD
	}
	bR = *(*int32)(unsafe.Add(a, _consts[50]))
	if bR == 0 {
		ai = H
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aD
	J = aD
	goto ay
aD:
	ai = 18634480
	goto e
az:
	m.StepsLeft = b - 1
	bT = Fn7137(m, J)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aC
	}
	aF = bT
	goto aA
aB:
	m.G0 = I + 16
	aH = ai
	goto f
v:
	if f == 0 {
		goto g
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if b7 != 0 {
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if b8 == 0 {
		ak = f
		g = z
		h = r
		R = c + 16
		goto d
	}
g:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aI = 0
	x = aI
	K = base.B2i32(b9&1 == aI)
	goto w
x:
	if K != 0 {
		y = x
		O = f
		P = K
		Q = r
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj == 0 {
		y = x
		O = f
		P = aj
		Q = r
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	L = cb
	A = aj
	B = s + 12
	goto y
z:
	m.StepsLeft = b - 1
	cd = Fn5738(m, A, L, B)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ce = m.G1
	if ce == aJ {
		i = d
		j = c
		k = x
		l = L
		n = A
		o = B
		p = aJ
		goto a
	}
	N = cd
	goto A
B:
	aK = base.B2i32(N == 0)
	if N == 0 {
		y = x
		O = aK
		P = A
		Q = B
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aL = cg
	aM = aK
	goto C
D:
	aP = O
	aQ = y
	goto G
E:
	aO = y
	goto F
H:
	aR = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aR
	T = base.B2i32(aR == 0)
	goto I
J:
	aS = cj
	goto K
L:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto aE
	}
aF:
	goto M
aE:
	m.StepsLeft = b - 1
	Fn2430(m, d, S)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = d
		j = c
		k = S
		l = T
		n = g
		o = h
		p = 2
		goto a
	}
	goto aF
N:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = cn & 31
	U = aT
	t = base.B2i32(aT == 3)
	goto O
P:
	if t == 0 {
		goto aG
	}
	aU = c
aH:
	cr = *(*int32)(unsafe.Add(a, _consts[51]))
	C = aU
	D = cr
	goto Q
aG:
	cp = base.B2i32(U != 28)
	if U != 28 {
		Y = c
		a2 = cp
		goto ae
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aU = cq
	goto aH
R:
	aV = cs
	goto S
T:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto aI
	}
	al = D
aJ:
	cw = m.G1
	if cw == 0 {
		goto aK
	}
aL:
	V = al
	goto U
aI:
	m.StepsLeft = b - 1
	cu = Fn6212(m, 16888703, 15)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = d
		j = C
		k = D
		l = t
		n = g
		o = h
		p = 3
		goto a
	}
	al = cu
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, _consts[51])) = al
	goto aL
V:
	cy = m.G1
	if cy == 2 {
		goto aM
	}
	W = C
	am = V
aN:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto aO
	}
	aX = 0
aP:
	if base.B2i32(cF == 0)|base.B2i32(aX == 0) != 0 {
		goto aQ
	}
	aY = W
aR:
	cP = m.G1
	if cP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		i = d
		j = C
		k = V
		l = t
		n = g
		o = h
		p = 4
		goto a
	}
	E = a0
	goto W
aM:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aW)))
	cE = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	W = cD
	am = cE
	goto aN
aT:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = W
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = am
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	a0 = 0
	goto h
aO:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aX = cM
	goto aP
aQ:
	m.StepsLeft = b - 1
	cN = Fn6759(m, W, am, 2)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aT
	}
	aY = cN
	goto aR
aS:
	a0 = aY
	goto h
X:
	X = V
	goto Y
Z:
	a1 = c0
	goto aa
ab:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto aU
	}
aV:
	goto ac
aU:
	m.StepsLeft = b - 1
	Fn3008(m, E, 1542, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = d
		j = E
		k = X
		l = t
		n = g
		o = h
		p = 5
		goto a
	}
	goto aV
ad:
	m.G0 = s + 16
	m.StepsLeft = b
	return
af:
	c6 = *(*int32)(unsafe.Add(a, _consts[14]))
	Z = c6
	goto ag
ah:
	aa = 0
	c8 = m.G1
	if c8 == 2 {
		goto aW
	}
	u = Y
	a3 = aa
	a4 = aa
	a5 = aa
aX:
	dh = m.G1
	if dh == 2 {
		goto aY
	}
	a6 = aa
aZ:
	do = m.G1
	if do == 0 {
		goto a0
	}
	ao = u
	ac = a3
	ap = a4
	aq = a5
a1:
	ds = m.G1
	a8 = 0
	if base.B2i32(ds == a8)|base.B2i32(a6 == a8) != 0 {
		goto a2
	}
	ad = ac
a3:
	dv = m.G1
	if dv == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		i = d
		j = Y
		k = Z
		l = t
		n = g
		o = h
		p = 6
		goto a
	}
	as = ba
	goto ai
aW:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	de = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	u = dd
	a3 = de
	a4 = dg
	a5 = df
	goto aX
a5:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ao
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ap
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	ba = 0
	goto i
aY:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a6 = dn
	goto aZ
a0:
	dp = m.G0
	an = dp - 16
	m.G0 = an
	if u == 0 {
		goto j
	}
	if u&3 != 0 {
		goto j
	}
	F = u + 4
b:
	dq = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	dr = Fn4330(m, dq)
	a = m.M
	b = m.StepsLeft
	ao = 0
	ac = dr
	ap = an + 15
	aq = an
	goto a1
j:
	switch u {
	case 0:
		F = 18650180
		goto b
	default:
	case 2:
		goto a6
	case 6:
		goto a7
	}
	if u&1 != 0 {
		goto a8
	}
	a7 = 18651740
a9:
	F = a7
	goto b
a7:
	F = 18650176
	goto b
a6:
	F = 18650172
	goto b
a8:
	a7 = 18650108
	goto a9
a2:
	m.StepsLeft = b - 1
	dt = Fn6704(m, ac, ap, 3896)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto a5
	}
	ad = dt
	goto a3
a4:
	if ad == 2 {
		ar = ao
		goto k
	}
	a9 = ad + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if dw&32 == 0 {
		ar = a9
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a9)))
	ar = dx
k:
	m.G0 = aq + 16
	ba = ar
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2269(m, Z, 16935514, s)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = as
		j = Y
		k = Z
		l = t
		n = g
		o = h
		p = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aJ, aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var i, d, A, ad, B, ae, C, af, S, aX, aY, aZ, a0, a1, a2, a3 int32
	var f, a4, ag, T, a5, D, x, E, a6, ah, a7, ai, a8, a9, U, ba int32
	var g, bb, bc, F, bd, aj, be, bf, ak, bg, V, bh, j, bi, J, bj int32
	var al, am, K, y, G, an, ao, bk, ap, z, L, bl, aq, W, X, Y int32
	var bm, bn, bo, k, bp, l, bq, br, N, bs, bt, bu, O, bv, ar, Z int32
	var as, at, bw, au, av, aw, H, ax, n, ay, bx, by, P, Q, bz, bA int32
	var bB, az, bC, bD, R, I, bE, bF, bG, aa, bH, aA, ab, aB, aC, bI int32
	var bJ, ac, aD, aE, aF, aG, aH, bK, aI, bL, bM, o, p, q, r, s int32
	var t, u, v, w, bN, bO, bP, bQ, bR, bS, e, bT, bU, bV int32
	h = 0
	aJ = m.G1
	if aJ == 2 {
		goto c
	}
	i = l0
	d = l1
	A = l2
	ad = h
	B = h
	ae = h
	C = h
	af = h
	S = h
d:
	aX = m.G1
	if aX == 2 {
		goto e
	}
	f = h
f:
	a4 = m.G1
	if a4 == 0 {
		goto g
	}
	D = ad
	x = ae
	E = af
h:
	a6 = m.G1
	if E != 0 {
		goto i
	}
	ah = 1
j:
	if ah != 0 {
		goto k
	}
	g = E
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	F = S
n:
	bd = m.G1
	if F != 0 {
		goto o
	}
	aj = 1
p:
	if aj != 0 {
		goto q
	}
	j = F
r:
	bi = m.G1
	if bi != 0 {
		goto s
	}
	J = base.B2i32(i <= 0)
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	al = J
	am = D
v:
	K = i
	y = al
	G = am
	an = B
	ao = C
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = m.G1
	if bk == 0 {
		goto x
	}
	z = an
	L = ao
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	Y = L
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	k = Y
E:
	bp = m.G1
	if bp != 0 {
		goto F
	}
	l = base.B2i32(k&8192 == 0)
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	N = K
I:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	O = N
M:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	as = y
	at = G
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	av = d
	aw = as
Q:
	H = O
	ax = av
	n = aw
	ay = at
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto S
	}
	P = ax
	Q = ay
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	az = P
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	R = az
	I = Q
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	aa = R
Z:
	bH = m.G1
	if bH == 0 {
		goto aa
	}
	aB = H
	aC = n
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	ac = aB
	aD = aa
	aE = aC
	aF = I
	aG = l
	aH = k
ad:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 36
	aN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aO
	d = aW
	A = aP
	ad = aQ
	B = aR
	ae = aS
	C = aT
	af = aU
	S = aV
	goto d
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = w
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 36
	m.StepsLeft = b
	return 0
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f = a3
	goto f
g:
	ag = m.G0
	T = ag - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	a5 = *(*int32)(unsafe.Add(a, _consts[52]))
	D = ag
	x = T
	E = a5
	goto h
i:
	ah = a6
	goto j
k:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(f == ai) != 0 {
		goto ah
	}
	U = E
ai:
	ba = m.G1
	if ba == 0 {
		goto aj
	}
ak:
	g = U
	goto l
ah:
	m.StepsLeft = b - 1
	a8 = Fn6212(m, 16794438, 13)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		o = i
		p = d
		q = A
		r = D
		s = B
		t = C
		u = E
		v = S
		w = 0
		goto a
	}
	U = a8
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[52])) = U
	goto ak
m:
	bc = *(*int32)(unsafe.Add(a, _consts[53]))
	F = bc
	goto n
o:
	aj = bd
	goto p
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 1) != 0 {
		goto al
	}
	V = F
am:
	bh = m.G1
	if bh == 0 {
		goto an
	}
ao:
	j = V
	goto r
al:
	m.StepsLeft = b - 1
	bf = Fn6212(m, 16880478, 8)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bg = m.G1
	if bg == ak {
		o = i
		p = d
		q = A
		r = D
		s = B
		t = C
		u = g
		v = F
		w = ak
		goto a
	}
	V = bf
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[53])) = V
	goto ao
s:
	J = A
	goto t
u:
	if J != 0 {
		ac = i
		aD = d
		aE = J
		aF = D
		aG = B
		aH = C
		goto ad
	}
	al = d
	am = i
	goto v
x:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ap
	L = base.B2i32(ap == 0)
	goto y
z:
	if L != 0 {
		X = L
		goto b
	}
	aq = z & 3
	if aq != 0 {
		X = aq
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W&31 == 3 {
		k = W
		goto E
	}
	X = W
b:
	Y = X
	goto A
B:
	m.StepsLeft = b - 1
	Fn2272(m, z, 3)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		o = K
		p = d
		q = y
		r = G
		s = z
		t = Y
		u = g
		v = j
		w = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	l = z
	goto G
H:
	if l != 0 {
		O = K
		goto M
	}
	br = *(*int32)(unsafe.Add(a, _consts[14]))
	N = br
	goto I
J:
	m.StepsLeft = b - 1
	Fn2269(m, N, 16790538, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = N
		p = d
		q = y
		r = G
		s = l
		t = k
		u = g
		v = j
		w = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ar = y + 4
	Z = G - 1
	if Z != 0 {
		K = O
		y = ar
		G = Z
		an = l
		ao = k
		goto w
	}
	as = ar
	at = Z
	goto O
P:
	au = O<<2 + d
	av = au
	aw = au - 4
	goto Q
S:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	P = by
	Q = x + 12
	goto T
U:
	m.StepsLeft = b - 1
	bA = Fn6960(m, P, g, Q)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = H
		p = P
		q = n
		r = Q
		s = l
		t = k
		u = g
		v = j
		w = 4
		goto a
	}
	az = bA
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	R = bD
	I = x + 12
	goto X
Y:
	m.StepsLeft = b - 1
	bF = Fn6960(m, R, j, I)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = H
		p = R
		q = n
		r = I
		s = l
		t = k
		u = g
		v = j
		w = 5
		goto a
	}
	aa = bF
	goto Z
aa:
	aA = n - 4
	ab = H - 1
	if ab != 0 {
		H = ab
		ax = aa
		n = aA
		ay = I
		goto R
	}
	aB = ab
	aC = aA
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.G0 = x + 16
	m.StepsLeft = b
	return bJ
ae:
	aI = 1
	m.StepsLeft = b - 1
	Fn6875(m, ac, aI, -1)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aI {
		o = ac
		p = aD
		q = aE
		r = aF
		s = aG
		t = aH
		u = g
		v = j
		w = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bc, bd, be, bf, bg, e, bh, bi, bj, bk, bl, bm, bn, n, c int32
	var f, aw, ax, ay, E, bo, bp, bq, br, bs, bt, bu, o, bv, bw, az int32
	var aA, bx, F, r, p, by, bz, G, bA, aB, g, bB, bC, bD, bE, bF int32
	var h, bG, bH, bI, bJ, bK, bL, bM, i, aC, aD, aE, aF, aG, aH, bN int32
	var bO, bP, bQ, bR, bS, bT, aI, bU, bV, aJ, bW, aK, H, X, Y, Z int32
	var aa, ab, bX, aL, bY, bZ, s, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var j, b9, ca, cb, aM, cc, k, cd, aN, ce, ac, t, u, cf, cg, aO int32
	var ch, ci, cj, aP, ck, cl, cm, I, J, K, cn, co, cp, cq, cr, cs int32
	var v, ct, cu, cv, cw, cx, ad, aQ, ae, af, ag, cy, cz, cA, cB, cC int32
	var cD, cE, aR, cF, cG, q, ah, ai, cH, aS, aT, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, w, cQ, cR, cS, cT, cU, aU, aj, ak, al, am, cV, cW int32
	var cX, L, N, cY, O, cZ, c0, c1, c2, c3, P, c4, c5, c6, c7, Q int32
	var aV, aW, aX, c8, c9, da, db, dc, dd, de, an, df, dg, ao, R, S int32
	var ap, dh, aY, di, dj, T, dk, dl, aZ, a0, dm, dn, a1, do, a2, a3 int32
	var dp, a4, a5, dq, dr, ds, dt, du, dv, U, dw, dx, dy, a6, dz, aq int32
	var dA, V, dB, ar, x, dC, as, a7, dD, dE, at, a8, dF, dG, au, a9 int32
	var dH, dI, ba, W, dJ, av, bb, dK, dL, dM, y, z, A, B, C, D int32
	var dN, dO, dP, dQ, dR, dS, l, dT, dU, dV int32
	d = 0
	bc = m.G1
	if bc == 2 {
		goto i
	}
	n = l0
	c = l1
	f = l2
	aw = d
	ax = d
	ay = d
	E = d
j:
	bo = m.G1
	if bo == 2 {
		goto k
	}
	o = d
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	F = aw
	r = ax
	p = ay
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	G = F
p:
	bA = m.G1
	aB = 0
	if base.B2i32(bA == aB)|base.B2i32(o == aB) != 0 {
		goto q
	}
	k = r
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	t = G
	u = E
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
b:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	I = c
	J = f
	K = t
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	aU = I
	aj = J
	ak = K
	al = k
	am = u
C:
	cV = m.G1
	if cV == 0 {
		goto D
	}
	L = aU
	N = aj
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
	aq = ak
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
I:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	dM = m.G1
	if dM == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 28
	bg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = bh
	c = bn
	f = bi
	aw = bj
	ax = bk
	ay = bl
	E = bm
	goto j
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = D
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = C
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 28
	m.StepsLeft = b
	return 0
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	o = bu
	goto l
m:
	bw = m.G0
	az = bw - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	F = aA
	r = bx & 15
	p = az
	goto n
o:
	if r != 0 {
		aU = c
		aj = f
		ak = F
		al = r
		am = E
		goto C
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = bz
	goto p
q:
	g = 0
	bB = m.G1
	if bB == 2 {
		goto M
	}
	i = G
	aC = g
	aD = g
	aE = g
	aF = g
	aG = g
	aH = g
N:
	bN = m.G1
	if bN == 2 {
		goto O
	}
	aI = g
P:
	bU = m.G1
	if bU == 0 {
		goto Q
	}
	H = aC
	X = aD
	Y = aE
	Z = aF
	aa = aG
	ab = aH
R:
	bX = m.G1
	aL = 0
	if base.B2i32(bX == aL)|base.B2i32(aI == aL) != 0 {
		goto S
	}
	s = H
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		y = c
		z = f
		A = G
		B = r
		C = E
		D = 0
		goto a
	}
	k = aM
	goto r
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 28
	bF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	i = bG
	aC = bH
	aD = bM
	aE = bI
	aF = bJ
	aG = bK
	aH = bL
	goto N
V:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = X
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	aM = 0
	goto c
O:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aI = bT
	goto P
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	bW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	H = aK & 2097152
	X = aK & 524288
	Y = bV
	Z = aJ & 7
	aa = int32(uint32(aJ)>>3) & 1
	ab = bW
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn6864(m, Y, Z, aa, ab, X, H)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto V
	}
	s = bY
	goto T
U:
	b1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if b1 != 2 {
		goto W
	}
X:
	aM = s
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b2 & -1048577
	goto X
s:
	aN = 4
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(ce+aN)))
	*(*int32)(unsafe.Add(a, uint32(k+aN))) = ac
	t = ac
	u = base.B2i32(ac == 0)
	goto t
u:
	if u != 0 {
		goto b
	}
	if t&3 != 0 {
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn2743(m, k, t)
	a = m.M
	b = m.StepsLeft
	aO = 1
	ch = m.G1
	if ch == aO {
		y = c
		z = f
		A = t
		B = k
		C = u
		D = aO
		goto a
	}
	goto b
x:
	cj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aP = 8
	ck = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+aP)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	I = int32(uint32(cm)>>18) & 3
	J = cj
	K = cl
	goto y
z:
	co = m.G1
	if co == 2 {
		goto Y
	}
	ad = I
	aQ = d
	ae = K
	af = J
	ag = n
Z:
	cy = m.G1
	if cy == 2 {
		goto aa
	}
	aR = d
ab:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	ah = aQ
	ai = ae
ad:
	cH = m.G1
	aS = 0
	if base.B2i32(cH == aS)|base.B2i32(aR == aS) != 0 {
		goto ae
	}
af:
	cJ = m.G1
	if cJ == 0 {
		goto ag
	}
d:
	cT = m.G1
	if cT == 1 {
		y = I
		z = J
		A = K
		B = k
		C = u
		D = 2
		goto a
	}
	goto A
Y:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ad = cw
	aQ = cx
	ae = cv
	af = ct
	ag = cu
	goto Z
ah:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aT
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ah
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	goto d
aa:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aR = cE
	goto ab
ac:
	cG = m.G0
	q = cG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ae
	ah = q
	ai = q + 4
	goto ad
ae:
	aT = 0
	m.StepsLeft = b - 1
	Fn6957(m, af, ag, aT, ai, ad)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto ah
	}
	goto af
ag:
	m.G0 = ah + 16
	goto d
B:
	m.G0 = p + 16
	m.StepsLeft = b
	return 0
D:
	cW = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	cX = *(*int32)(unsafe.Add(a, _consts[8]))
	L = cX
	N = cW
	goto E
F:
	O = 0
	cZ = m.G1
	if cZ == 2 {
		goto ai
	}
	Q = N
	aV = O
	aW = O
	aX = O
aj:
	c8 = m.G1
	if c8 == 2 {
		goto ak
	}
	an = O
al:
	df = m.G1
	if df == 0 {
		goto am
	}
	R = aV
	S = aW
	ap = aX
an:
	dh = m.G1
	aY = 0
	if base.B2i32(dh == aY)|base.B2i32(an == aY) != 0 {
		goto ao
	}
	T = Q
ap:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto aq
	}
	aZ = base.B2i32(T == 2)
ar:
	if aZ != 0 {
		goto as
	}
	a0 = 1
at:
	if a0 != 0 {
		goto au
	}
	a3 = R
av:
	dp = m.G1
	if dp == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dz = m.G1
	if dz == 1 {
		y = L
		z = N
		A = ak
		B = al
		C = am
		D = 3
		goto a
	}
	aq = a6
	goto G
ai:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = c4
	aV = c7
	aW = c5
	aX = c6
	goto aj
f:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = a5
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	a6 = 0
	goto e
ak:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	an = de
	goto al
am:
	dg = m.G0
	ao = dg - 16
	m.G0 = ao
	R = 2
	S = ao + 15
	ap = ao
	goto an
ao:
	m.StepsLeft = b - 1
	di = Fn6704(m, Q, S, 3896)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		a4 = Q
		a5 = 0
		goto f
	}
	T = di
	goto ap
aq:
	aZ = S
	goto ar
as:
	a0 = dk
	goto at
au:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(an == 1) != 0 {
		goto ax
	}
	a2 = R
ay:
	a3 = a2
	goto av
ax:
	m.StepsLeft = b - 1
	dn = Fn5834(m, T)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	do = m.G1
	if do == a1 {
		a4 = T
		a5 = a1
		goto f
	}
	a2 = dn
	goto ay
aw:
	m.G0 = ap + 16
	a6 = a3
	goto e
H:
	V = 0
	dB = m.G0
	ar = dB - 16
	if 174 < uint32(n) {
		goto az
	}
	x = n
aA:
	if x == 0 {
		av = V
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(dC) <= uint32(x) {
		av = V
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	a7 = as + 20
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if dD&1 == 0 {
		goto aB
	}
	at = a7
aC:
	a8 = int32(uint32(x) >> 9)
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(dF) <= uint32(a8) {
		W = V
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = *(*int32)(unsafe.Add(a, uint32(dG+a8<<2)))
	if au == 0 {
		W = V
		goto h
	}
	a9 = au + 20
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if dH&1 != 0 {
		goto aD
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dI
aE:
	W = ba + x&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ar + 12
	if W == 0 {
		goto aF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	av = dJ
g:
	bb = av
aG:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	goto I
az:
	x = int32(uint32(n) >> 4)
	goto aA
aB:
	dE = *(*int32)(unsafe.Add(a, uint32(a7)))
	at = dE
	goto aC
aD:
	ba = a9
	goto aE
aF:
	bb = 0
	goto aG
J:
	m.StepsLeft = b - 1
	Fn2269(m, L, 16955792, p)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		y = L
		z = N
		A = aq
		B = al
		C = am
		D = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, b3, b4, b5, b6, b7, w, b8, b9, ca, cb, cc, cd, i, e, a9 int32
	var ba, au, av, ce, cf, cg, ch, ci, cj, ck, g, cl, cm, bb, c, O int32
	var cn, co, cp, P, j, h, cq, aw, bc, ax, ay, Q, cr, bd, cs, ct int32
	var be, az, d, cu, R, cv, S, cw, cx, cy, cz, cA, aA, cB, cC, cD int32
	var C, bf, bg, cE, cF, cG, cH, cI, cJ, cK, D, cL, cM, bh, bi, s int32
	var bj, E, cN, cO, cP, bk, cQ, cR, aB, cS, T, cT, F, cU, cV, bl int32
	var cW, U, cX, bm, cY, V, cZ, c0, c1, aC, c2, aD, c3, c4, c5, W int32
	var X, Y, c6, c7, c8, c9, da, db, aE, dc, dd, de, bn, bo, df, aF int32
	var dg, aG, dh, di, dj, dk, dl, aH, dm, dn, do, f, bp, bq, dp, dq int32
	var dr, ds, dt, du, dv, G, dw, dx, br, Z, x, dy, dz, dA, H, dB int32
	var bs, dC, bt, dD, dE, aI, dF, I, dG, bu, dH, bv, dI, aJ, dJ, aa int32
	var dK, dL, dM, bw, dN, dO, bx, ab, by, dP, dQ, dR, bz, dS, ac, ad int32
	var ae, dT, dU, dV, dW, dX, dY, aK, dZ, d0, d1, bA, d2, af, d3, ag int32
	var d4, aL, bB, d5, d6, bC, ah, t, u, d7, bD, d8, d9, ea, eb, ec int32
	var bE, ed, ee, ai, bF, ef, aM, eg, eh, ei, ej, ek, el, em, en, bG int32
	var eo, ep, aN, eq, bH, er, es, aO, et, eu, ev, ew, ex, ey, bI, ez int32
	var eA, eB, bJ, eC, aj, eD, eE, y, eF, eG, eH, ak, eI, bK, v, bL int32
	var al, aP, eJ, eK, J, eL, aQ, eM, eN, eO, eP, eQ, am, eR, eS, eT int32
	var eU, K, an, aR, ao, eV, eW, eX, eY, eZ, e0, e1, ap, e2, bM, e3 int32
	var e4, aq, e5, e6, bN, e7, aS, e8, e9, fa, bO, fb, aT, aU, aV, fc int32
	var fd, fe, ff, fg, fh, ar, fi, fj, fk, bP, fl, k, fm, bQ, bR, fn int32
	var fo, bS, bT, bU, fp, fq, bV, aW, z, A, fr, fs, ft, L, fu, aX int32
	var aY, aZ, a0, fv, bW, fw, bX, bY, bZ, b0, b1, fx, b2, a1, a2, a3 int32
	var a4, as, fy, at, a5, a6, a7, a8, fz, fA, fB, l, n, o, p, q int32
	var r, fC, fD, fE, fF, fG, fH, B, fI, fJ, fK int32
	N = 0
	b3 = m.G1
	if b3 == 2 {
		goto p
	}
	i = l0
	e = l1
	a9 = l2
	ba = N
	au = N
	av = N
q:
	ce = m.G1
	if ce == 2 {
		goto r
	}
	g = N
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	c = a9
	O = ba
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	P = O
	j = au
	h = av
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	ay = i
	Q = P
y:
	cr = m.G1
	bd = 0
	if base.B2i32(cr == bd)|base.B2i32(g == bd) != 0 {
		goto z
	}
	be = Q
A:
	az = ay
	d = be
e:
	cu = m.G1
	if cu != 0 {
		goto B
	}
	R = c + 28
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aF = R
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	af = aF
G:
	d3 = m.G1
	if d3 != 0 {
		goto H
	}
	ag = base.B2i32(d&16 == 0)
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	ah = af
	t = ag
	u = j
K:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	aj = ah
M:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	y = h
O:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	ak = aj
Q:
	eI = m.G1
	if eI == 0 {
		goto R
	}
	v = ak
	bL = t
	al = u
	aP = y
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	J = bL
U:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	k = aP
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	aW = v
	z = J
	A = al
Y:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	L = aW
aa:
	fu = m.G1
	if fu == 0 {
		goto ab
	}
	aX = L
	aY = z
	aZ = A
	a0 = k
f:
	fv = m.G1
	if fv == 0 {
		goto ac
	}
	bX = aX
ad:
	bY = bX
	bZ = aY
	b0 = aZ
	b1 = a0
ae:
	fx = m.G1
	if fx != 0 {
		goto af
	}
	b2 = 0
ag:
	a1 = bY
	a2 = bZ
	a3 = b0
	a4 = b1
	as = b2
g:
	fy = m.G1
	if fy == 0 {
		goto ah
	}
	at = a1
	a5 = a2
	a6 = as
	a7 = a3
	a8 = a4
h:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
aj:
	fB = m.G1
	if fB == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = b8
	e = cd
	a9 = b9
	ba = ca
	au = cb
	av = cc
	goto q
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = r
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 24
	m.StepsLeft = b
	return 0
r:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = ck
	goto s
t:
	cm = m.G0
	bb = cm - 32
	m.G0 = bb
	c = bb
	O = base.B2i32(i < 2)
	goto u
v:
	if O != 0 {
		at = i
		a5 = e
		a6 = O
		a7 = au
		a8 = av
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	P = 0
	j = cp
	h = base.B2i32(i == 2)
	goto w
x:
	if h != 0 {
		az = i
		d = P
		goto e
	}
	if i != 3 {
		at = i
		a5 = e
		a6 = P
		a7 = j
		a8 = h
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bc = 0
	ax = base.B2i32(aw&1 == bc)
	if ax != bc {
		ay = ax
		Q = aw
		goto y
	}
	az = ax
	d = aw >> 1
	goto e
z:
	m.StepsLeft = b - 1
	cs = Fn4175(m, Q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		l = ay
		n = e
		o = Q
		p = j
		q = h
		r = 0
		goto a
	}
	be = cs
	goto A
B:
	R = az
	goto C
D:
	S = 0
	cw = m.G1
	if cw == 2 {
		goto al
	}
	C = R
	bf = S
	bg = S
am:
	cE = m.G1
	if cE == 2 {
		goto an
	}
	D = S
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	s = bf
	bj = S
	E = bg
aq:
	cN = m.G1
	if cN == 0 {
		goto ar
	}
as:
	cP = m.G1
	bk = 0
	if base.B2i32(cP == bk)|base.B2i32(D == bk) != 0 {
		goto at
	}
	aB = s
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
aw:
	T = aB
ax:
	cT = m.G1
	if cT != 0 {
		goto ay
	}
	F = E + 12
az:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(D == 1) != 0 {
		goto aA
	}
	U = T
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	V = U
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(D == 2) != 0 {
		goto aE
	}
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	aC = V
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
	aD = aC
aJ:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(D == 3) != 0 {
		goto aK
	}
aL:
	c5 = m.G1
	if c5 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = 1
	df = m.G1
	if df == bo {
		l = R
		n = e
		o = d
		p = j
		q = h
		r = bo
		goto a
	}
	aF = bn
	goto E
al:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aA)))
	cC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = cB
	bf = cC
	bg = cD
	goto am
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = Y
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = W
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = E
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	bn = 0
	goto i
an:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	D = cK
	goto ao
ap:
	cM = m.G0
	bh = cM - 16
	m.G0 = bh
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	s = bi
	bj = base.B2i32(bi == 0)
	E = bh
	goto aq
ar:
	if bj != 0 {
		goto j
	}
	if s&3 != 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if cO&31 == 5 {
		T = s
		goto ax
	}
j:
	goto as
at:
	m.StepsLeft = b - 1
	cQ = Fn4368(m, s, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		W = C
		X = s
		Y = 0
		goto b
	}
	aB = cQ
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	goto aw
ay:
	F = C
	goto az
aA:
	m.StepsLeft = b - 1
	cV = Fn5888(m, T, F)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cW = m.G1
	if cW == bl {
		W = F
		X = T
		Y = bl
		goto b
	}
	U = cV
	goto aB
aC:
	if U != 0 {
		aC = U
		goto aH
	}
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	cY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cY != 0 {
		aD = bm
		goto aJ
	}
	V = bm
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2269(m, V, 16851166, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		W = F
		X = V
		Y = 2
		goto b
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.G0 = E + 16
	bn = aC
	goto i
aK:
	m.StepsLeft = b - 1
	Fn2269(m, aD, 16820888, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		W = F
		X = aD
		Y = 3
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aG = 0
	dh = m.G1
	if dh == 2 {
		goto aN
	}
	f = j
	bp = aG
	bq = aG
aO:
	dp = m.G1
	if dp == 2 {
		goto aP
	}
	G = aG
aQ:
	dw = m.G1
	if dw == 0 {
		goto aR
	}
	Z = bp
	x = bq
aS:
	dy = m.G1
	if dy == 0 {
		goto aT
	}
	H = Z
aU:
	dB = m.G1
	if H != 0 {
		goto aV
	}
	bs = 1
aW:
	if bs != 0 {
		goto aX
	}
	I = H
aY:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(G == 1) != 0 {
		goto aZ
	}
	aJ = f
a0:
	dJ = m.G1
	if dJ == 0 {
		goto a1
	}
	aa = aJ
a2:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(G == 2) != 0 {
		goto a3
	}
	bw = aa
a4:
	dN = m.G1
	if dN == 0 {
		goto a5
	}
	bx = bw
a6:
	ab = bx
	by = I
a7:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(G == 3) != 0 {
		goto a8
	}
	bz = ab
a9:
	dS = m.G1
	if dS == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d2 = m.G1
	if d2 == 1 {
		l = aF
		n = e
		o = d
		p = j
		q = h
		r = 2
		goto a
	}
	af = bA
	goto G
aN:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	dn = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	f = dm
	bp = do
	bq = dn
	goto aO
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = ae
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ac
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = x
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	bA = 0
	goto k
aP:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	G = dv
	goto aQ
aR:
	dx = m.G0
	br = dx - 16
	m.G0 = br
	Z = base.B2i32(f == 0)
	x = br
	goto aS
aT:
	if Z != 0 {
		goto l
	}
	if f&3 != 0 {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if dz&31 == 5 {
		ab = f
		by = Z
		goto a7
	}
l:
	dA = *(*int32)(unsafe.Add(a, _consts[56]))
	H = dA
	goto aU
aV:
	bs = dB
	goto aW
aX:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(G == bt) != 0 {
		goto bb
	}
	aI = H
bc:
	dF = m.G1
	if dF == 0 {
		goto bd
	}
be:
	I = aI
	goto aY
bb:
	m.StepsLeft = b - 1
	dD = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ac = f
		ad = H
		ae = 0
		goto c
	}
	aI = dD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, _consts[56])) = aI
	goto be
aZ:
	bu = 0
	m.StepsLeft = b - 1
	dH = Fn7037(m, f, I, bu, bu, f)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dI = m.G1
	if dI == bv {
		ac = f
		ad = I
		ae = bv
		goto c
	}
	aJ = dH
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aJ
	aa = x + 12
	goto a2
a3:
	m.StepsLeft = b - 1
	dL = Fn5880(m, aa)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		ac = aa
		ad = I
		ae = 2
		goto c
	}
	bw = dL
	goto a4
a5:
	dO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bx = dO
	goto a6
a8:
	m.StepsLeft = b - 1
	dQ = Fn2559(m, ab)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ac = ab
		ad = by
		ae = 3
		goto c
	}
	bz = dQ
	goto a9
ba:
	m.G0 = x + 16
	bA = bz
	goto k
H:
	ag = e
	goto I
J:
	if ag != 0 {
		v = af
		bL = ag
		al = j
		aP = h
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = aL + 16
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if d5&32 != 0 {
		goto bf
	}
	bC = bB
bg:
	ah = aL
	t = bC
	u = c + 12
	goto K
bf:
	d6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = d6
	goto bg
L:
	bD = 0
	d8 = m.G1
	if d8 == 2 {
		goto bh
	}
	ai = ah
	bF = bD
bi:
	ef = m.G1
	if ef != 0 {
		goto bj
	}
	aM = 0
bk:
	eg = m.G1
	eh = m.G1
	if eh == 2 {
		goto bl
	}
	bG = bD
bm:
	if base.B2i32(eg == 0)|base.B2i32(bG == 0) != 0 {
		goto bn
	}
	aN = ai
bo:
	eq = m.G1
	if eq == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eC = m.G1
	if eC == 1 {
		l = ah
		n = t
		o = d
		p = u
		q = h
		r = 3
		goto a
	}
	aj = bJ
	goto M
bq:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ai
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aM
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	bJ = 0
	goto m
bh:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(bE)))
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ai = ed
	bF = ee
	goto bi
bj:
	aM = bF
	goto bk
bl:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bG = en
	goto bm
bn:
	m.StepsLeft = b - 1
	eo = Fn1843(m, ai)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bq
	}
	aN = eo
	goto bo
bp:
	if aN < 0 {
		aO = aM
		goto n
	}
	bH = aN & 16777215
	er = *(*int32)(unsafe.Add(a, _consts[20]))
	if er <= bH {
		aO = 0
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(bH<<4)+uint32(_consts[21])))
	aO = es
n:
	bJ = aO
	goto m
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = eE
	goto O
P:
	m.StepsLeft = b - 1
	eG = Fn2475(m, t, d, 1618, u, aj, y)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		l = aj
		n = t
		o = d
		p = u
		q = y
		r = 4
		goto a
	}
	ak = eG
	goto Q
R:
	bK = base.B2i32(ak <= 0)
	if ak <= 0 {
		aX = bK
		aY = t
		aZ = u
		a0 = y
		goto f
	}
	a1 = bK
	a2 = t
	a3 = u
	a4 = y
	as = 6
	goto g
T:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = eK
	goto U
V:
	aQ = 0
	eM = m.G1
	if eM == 2 {
		goto br
	}
	K = J
	an = v
	aR = aQ
	ao = aQ
bs:
	eV = m.G1
	if eV == 2 {
		goto bt
	}
	ap = aQ
bu:
	e2 = m.G1
	bM = 0
	if base.B2i32(e2 == bM)|base.B2i32(ap == bM) != 0 {
		goto bv
	}
	aq = aR
bw:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(ap == 1) != 0 {
		goto bx
	}
	aS = ao
by:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(ap == 2) != 0 {
		goto bz
	}
	bO = K
bA:
	fb = m.G1
	if fb == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fl = m.G1
	if fl == 1 {
		l = v
		n = J
		o = d
		p = al
		q = aP
		r = 5
		goto a
	}
	k = bP
	goto W
br:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	eS = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	K = eR
	an = eU
	aR = eS
	ao = eT
	goto bs
d:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = aV
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = K
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aU
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	bP = 0
	goto o
bt:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ap = e1
	goto bu
bv:
	m.StepsLeft = b - 1
	e3 = Fn1843(m, K)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aT = aR
		aU = ao
		aV = 0
		goto d
	}
	aq = e3
	goto bw
bx:
	m.StepsLeft = b - 1
	e6 = Fn1843(m, an)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e7 = m.G1
	if e7 == bN {
		aT = aq
		aU = ao
		aV = bN
		goto d
	}
	aS = e6
	goto by
bz:
	m.StepsLeft = b - 1
	e9 = Fn1876(m, K, an, aq, aS)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		aT = aq
		aU = aS
		aV = 2
		goto d
	}
	bO = e9
	goto bA
bB:
	bP = bO
	goto o
X:
	if k == 0 {
		bY = v
		bZ = J
		b0 = al
		b1 = k
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = bQ + 16
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if fn&32 != 0 {
		goto bC
	}
	bS = bR
bD:
	bT = v + 16
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	fp = base.B2i32(bU&32 == 0)
	if bU&32 == 0 {
		goto bE
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = fq
bF:
	aW = fp
	z = bS
	A = bV
	goto Y
bC:
	fo = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = fo
	goto bD
bE:
	bV = bT
	goto bF
Z:
	m.StepsLeft = b - 1
	fs = Fn2517(m, z, k, A, d)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		l = aW
		n = z
		o = d
		p = A
		q = k
		r = 6
		goto a
	}
	L = fs
	goto aa
ab:
	if L != 0 {
		aX = L
		aY = z
		aZ = A
		a0 = k
		goto f
	}
	a1 = L
	a2 = z
	a3 = A
	a4 = k
	as = 6
	goto g
ac:
	bW = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	fw = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = fw
	goto ad
af:
	b2 = d
	goto ag
ah:
	m.G0 = c + 32
	m.StepsLeft = b
	return as
ai:
	m.StepsLeft = b - 1
	Fn6875(m, at, 2, 3)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		l = at
		n = a5
		o = a6
		p = a7
		q = a8
		r = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c6, c7, c8, c9, da, F, db, dc, dd, de, df, c, s, bM, bN int32
	var bO, dg, dh, di, dj, dk, dl, dm, d, dn, do, bP, dp, bQ, aN, bR int32
	var dq, dr, ds, p, X, e, dt, du, bS, aO, bT, dv, dw, Y, dx, bU int32
	var Z, dy, dz, dA, dB, dC, aa, dD, dE, dF, dG, l, t, G, bV, dH int32
	var dI, dJ, dK, dL, dM, dN, aP, dO, u, dP, dQ, bW, bX, bY, ab, ac int32
	var dR, aQ, bZ, dS, b0, dT, dU, dV, b1, dW, b2, ad, ae, dX, dY, aR int32
	var dZ, b3, d0, d1, b4, b5, b6, b7, d2, d3, d4, d5, d6, d7, af, d8 int32
	var d9, ea, b8, eb, ag, ec, b9, ah, H, ed, ca, ai, aj, ak, ee, al int32
	var ef, eg, eh, ei, ej, I, ek, el, em, en, eo, J, v, cb, cc, aS int32
	var ep, eq, er, es, et, eu, ev, am, ew, ex, cd, ey, ez, aT, n, eA int32
	var an, eB, ce, eC, eD, ao, eE, eF, ap, eG, eH, cf, eI, aU, eJ, eK int32
	var eL, aV, aW, aX, eM, cg, eN, eO, eP, aY, aZ, a0, a1, a2, eQ, eR int32
	var eS, eT, eU, eV, K, eW, eX, eY, ch, eZ, e0, a3, aq, a4, e1, ci int32
	var cj, w, ck, a5, e2, cl, cm, cn, e3, e4, ar, e5, co, x, e6, e7 int32
	var e8, as, e9, y, fa, fb, fc, fd, fe, z, ff, fg, fh, fi, fj, fk int32
	var q, cp, cq, cr, at, a6, fl, fm, fn, fo, fp, fq, fr, L, fs, ft int32
	var a7, fu, cs, au, av, a8, fv, ct, fw, fx, k, fy, cu, a9, fz, fA int32
	var cv, fB, N, fC, fD, fE, cw, cx, aw, cy, cz, fF, fG, fH, cA, ba int32
	var fI, fJ, fK, fL, fM, ax, ay, az, aA, fN, fO, fP, fQ, fR, fS, A int32
	var fT, fU, fV, cB, fW, B, cC, fX, aB, fY, fZ, f0, aC, f1, cD, O int32
	var P, f2, bb, f3, f4, f5, f6, f7, C, f8, f9, ga, gb, gc, gd, bc int32
	var bd, be, aD, cE, cF, ge, gf, gg, gh, gi, gj, gk, cG, gl, gm, bf int32
	var cH, bg, bh, gn, cI, gp, gq, cJ, gr, gs, gt, gu, gv, gw, gx, D int32
	var gy, gz, gA, cK, gB, bi, gC, bj, bk, bl, bm, gD, Q, gE, gF, gG int32
	var gH, gI, R, gJ, gK, gL, gM, gN, S, E, cL, cM, bn, gO, gP, gQ int32
	var gR, gS, gT, gU, aE, gV, gW, cN, gX, gY, bo, o, gZ, aF, g0, cO int32
	var g1, g2, aG, g3, g4, aH, g5, g6, cP, g7, bp, g8, g9, ha, bq, br int32
	var bs, hb, cQ, hc, hd, he, bt, bu, bv, bw, bx, hf, hg, hh, hi, hj int32
	var hk, T, hl, hm, hn, ho, r, by, bz, U, hp, cR, hq, hr, cS, aI int32
	var aJ, hs, ht, hu, aK, hv, cT, cU, cV, cW, bA, cX, hw, cY, bB, bC int32
	var bD, hx, hy, aL, hz, hA, hB, bE, cZ, c0, c1, hC, hD, bF, hE, hF int32
	var hG, hH, hI, hJ, bG, hK, hL, hM, aM, bH, bI, hN, hO, hP, hQ, hR int32
	var hS, hT, bJ, hU, c2, hV, hW, bK, hX, c3, hY, hZ, c4, c5, h0, h1 int32
	var h2, h3, h4, h5, bL, h6, h7, h8, h9, ia, f, g, h, i, j, ib int32
	var ic, id, ie, ig, ih, V, ii, ij, ik int32
	_, _ = eN, hc
	W = 0
	c6 = m.G1
	if c6 == 2 {
		goto q
	}
	c = l0
	s = l1
	bM = W
	bN = W
	bO = W
r:
	dg = m.G1
	if dg == 2 {
		goto s
	}
	d = W
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	p = bM
	X = bN
	e = bO
v:
	dt = m.G1
	if dt == 0 {
		goto w
	}
	Y = X
x:
	dx = m.G1
	bU = 0
	if base.B2i32(dx == bU)|base.B2i32(d == bU) != 0 {
		goto y
	}
	ag = Y
z:
	ec = m.G1
	if ec == 0 {
		goto A
	}
	ai = s
	aj = p
	ak = ag
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
D:
	e0 = m.G1
	if e0 == 0 {
		r = c
		by = ai
		bz = aj
		U = ak
		goto f
	}
	a3 = ai
	aq = aj
	a4 = ak
E:
	e1 = m.G1
	if e1 == 0 {
		goto F
	}
	cj = aq
G:
	w = a3
	ck = cj
	a5 = a4
H:
	e2 = m.G1
	if e2 == 0 {
		goto I
	}
	x = ck
J:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	as = a5
L:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	B = as
N:
	if x != 2 {
		goto O
	}
	cC = 0
P:
	fX = m.G1
	if fX != 0 {
		goto Q
	}
	aB = cC
R:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	aC = aB
T:
	f1 = m.G1
	if f1 == 0 {
		goto U
	}
	O = c
	P = w
V:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	bi = aC
X:
	gC = m.G1
	if gC == 0 {
		cV = O
		cW = P
		bA = bi
		cX = B
		goto Y
	}
	bj = O
	bk = P
	bl = bi
	bm = B
Z:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	r = bj
	by = bk
	bz = bl
	U = bm
f:
	hp = m.G1
	if hp == 0 {
		goto ac
	}
	aI = by
	aJ = bz
ad:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	aK = aI
af:
	hv = m.G1
	if hv == 0 {
		goto ag
	}
	cU = aK
ah:
	cV = r
	cW = cU
	bA = aJ
	cX = U
Y:
	hw = m.G1
	if hw == 0 {
		goto ai
	}
	cY = cV
	bB = cW
	bC = bA
	bD = cX
aj:
	hx = m.G1
	if hx == 0 {
		goto ak
	}
	aL = cY
al:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	hB = m.G1
	if hB == 0 {
		goto ao
	}
	bE = aL
	cZ = bB
	c0 = bC
	c1 = bD
ap:
	hC = m.G1
	if hC == 0 {
		goto aq
	}
	bF = cZ
ar:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
at:
	ia = m.G1
	if ia == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	de = *(*int32)(unsafe.Add(a, uint32(F)+16))
	df = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = db
	s = df
	bM = dc
	bN = dd
	bO = de
	goto r
a:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = j
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = e
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 20
	m.StepsLeft = b
	return 0
s:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	d = dm
	goto t
u:
	do = m.G0
	bP = do - 32
	m.G0 = bP
	dp = m.G0
	bQ = 16
	aN = dp - bQ
	m.G0 = aN
	bR = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bR
	dq = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	m.StepsLeft = b - 1
	dr = Fn6862(m, dq)
	a = m.M
	b = m.StepsLeft
	m.G0 = aN + bQ
	ds = *(*int32)(unsafe.Add(a, _consts[57]))
	p = base.B2i32(dr != 0)
	X = base.B2i32(ds <= 0)
	e = bP
	goto v
w:
	if X != 0 {
		a3 = s
		aq = p
		a4 = X
		goto E
	}
	du = m.G0
	bS = 16
	aO = du - bS
	m.G0 = aO
	bT = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bT
	dv = *(*int32)(unsafe.Add(a, uint32(bT+28)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	m.G0 = aO + bS
	Y = dw
	goto x
y:
	Z = 0
	dy = m.G1
	if dy == 2 {
		goto av
	}
	l = Y
	t = 18010064
	G = Z
	bV = Z
aw:
	dH = m.G1
	if dH == 2 {
		goto ax
	}
	aP = Z
ay:
	dO = m.G1
	if dO != 0 {
		goto az
	}
	u = base.B2i32(l == 0)
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bY = Z
	ab = G
	ac = u
aC:
	dR = m.G1
	if dR == 0 {
		goto aD
	}
aE:
	dS = m.G1
	b0 = 0
	if base.B2i32(dS == b0)|base.B2i32(aP == b0) != 0 {
		goto aF
	}
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
	ad = ab
	ae = ac
c:
	dX = m.G1
	if dX == 0 {
		goto aK
	}
	aR = t
aL:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aP == 1) != 0 {
		goto aM
	}
aN:
	d1 = m.G1
	if d1 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		f = c
		g = s
		h = p
		i = Y
		j = 0
		goto a
	}
	ag = b8
	goto z
av:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	l = dD
	t = dE
	G = dG
	bV = dF
	goto aw
h:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = b7
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(af))) = l
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b5
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	b8 = 0
	goto g
ax:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aP = dN
	goto ay
az:
	u = bV
	goto aA
aB:
	if u != 0 {
		ad = G
		ae = u
		goto c
	}
	if l&3 != 0 {
		ad = G
		ae = u
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if dQ&31 != 12 {
		ad = G
		ae = u
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bX = bW & -2
	bY = bX
	ab = bW
	ac = bX
	goto aC
aD:
	aQ = bY
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == aQ {
		goto aI
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ+52)))
	if bZ != 0 {
		aQ = bZ
		goto aP
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2295(m, ac, t)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		b4 = t
		b5 = ab
		b6 = ac
		b7 = 0
		goto h
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	b1 = l + 20
	if ab&1 != 0 {
		goto aQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = dW
aR:
	b8 = b2
	goto g
aQ:
	b2 = b1
	goto aR
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	aR = dY
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2296(m, l, aR)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	d0 = m.G1
	if d0 == b3 {
		b4 = aR
		b5 = ad
		b6 = ae
		b7 = b3
		goto h
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b9 = *(*int32)(unsafe.Add(a, _consts[58]))
	ah = base.B2i32(b9 != ag)
	if b9 != ag {
		cY = c
		bB = s
		bC = p
		bD = ah
		goto aj
	}
	if p != 0 {
		w = s
		ck = p
		a5 = ah
		goto H
	}
	H = *(*int32)(unsafe.Add(a, _consts[59]))
	ed = base.B2i32(H == 2)
	if H == 2 {
		bj = c
		bk = ed
		bl = H
		bm = ah
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	ca = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ca
	ai = ca
	aj = H
	ak = ah
	goto B
C:
	al = 0
	ef = m.G1
	if ef == 2 {
		goto aS
	}
	J = 16856165
	v = e
	cb = al
	cc = al
	aS = al
aT:
	ep = m.G1
	if ep == 2 {
		goto aU
	}
	am = al
aV:
	ew = m.G1
	if ew == 0 {
		goto aW
	}
	aT = cb
	n = cc
aX:
	eA = m.G1
	if eA == 0 {
		goto aY
	}
	an = aT
aZ:
	eB = m.G1
	ce = 0
	if base.B2i32(eB == ce)|base.B2i32(am == ce) != 0 {
		goto a0
	}
	ao = an
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	ap = aS
a3:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(am == 1) != 0 {
		goto a4
	}
	aU = v
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	aV = J
	aW = aU
	aX = ao
a7:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(am == 2) != 0 {
		goto a8
	}
i:
	eP = m.G1
	if eP == 0 {
		goto a9
	}
j:
	ch = 1
	eZ = m.G1
	if eZ == ch {
		f = c
		g = ai
		h = aj
		i = ak
		j = ch
		goto a
	}
	goto D
aS:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	el = *(*int32)(unsafe.Add(a, uint32(I)+8))
	em = *(*int32)(unsafe.Add(a, uint32(I)+12))
	en = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = ek
	v = eo
	cb = el
	cc = em
	aS = en
	goto aT
d:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a2
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aY
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a1
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	goto j
aU:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	am = ev
	goto aV
aW:
	ex = m.G0
	cd = ex - 16
	m.G0 = cd
	m.StepsLeft = b - 1
	ey = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aT = base.B2i32(ez == 2)
	n = cd
	goto aX
aY:
	if aT != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	an = n + 8
	goto aZ
a0:
	m.StepsLeft = b - 1
	eC = Fn7102(m, an)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aY = J
		aZ = v
		a0 = an
		a1 = aS
		a2 = 0
		goto d
	}
	ao = eC
	goto a1
a2:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ap = eF
	goto a3
a4:
	m.StepsLeft = b - 1
	eH = Fn2276(m, 0, ao, ap, J, v)
	a = m.M
	b = m.StepsLeft
	cf = 1
	eI = m.G1
	if eI == cf {
		aY = J
		aZ = v
		a0 = ao
		a1 = ap
		a2 = cf
		goto d
	}
	aU = eH
	goto a5
a6:
	eK = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aU
	eL = *(*int32)(unsafe.Add(a, _consts[62]))
	aV = eK
	aW = eL
	aX = n + 12
	goto a7
a8:
	cg = 1
	m.StepsLeft = b - 1
	eN = Fn6986(m, aV, aW, cg, aX)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cg {
		aY = aV
		aZ = aW
		a0 = aX
		a1 = ap
		a2 = 2
		goto d
	}
	goto i
a9:
	m.G0 = n + 16
	goto j
F:
	ci = base.B2i32(aq == 0)
	if aq == 0 {
		r = c
		by = a3
		bz = ci
		U = a4
		goto f
	}
	cj = ci
	goto G
I:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[63]))
	if cm < cl {
		ar = cl
		goto k
	}
	cn = cm & 16777215
	e3 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e3 <= cn {
		ar = 0
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cn<<4)+uint32(_consts[21])))
	ar = e4
k:
	if ar == 0 {
		goto ba
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ar+68)))
	co = e5 & 16777215
bb:
	x = co
	goto J
ba:
	co = 0
	goto bb
K:
	m.StepsLeft = b - 1
	e7 = Fn2470(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		f = c
		g = w
		h = x
		i = a5
		j = 2
		goto a
	}
	as = e7
	goto L
M:
	y = 0
	fa = m.G1
	if fa == 2 {
		goto bc
	}
	q = as
	cp = y
	cq = y
	cr = y
	at = y
	a6 = y
bd:
	fl = m.G1
	if fl == 2 {
		goto be
	}
	L = y
bf:
	fs = m.G1
	if fs == 0 {
		goto bg
	}
	au = cp
	av = cq
	a8 = cr
bh:
	fv = m.G1
	ct = 0
	if base.B2i32(fv == ct)|base.B2i32(L == ct) != 0 {
		goto bi
	}
	k = au
bj:
	fy = m.G1
	if fy == 0 {
		goto bk
	}
	a9 = av
bl:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(L == 1) != 0 {
		goto bm
	}
	N = at
bn:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto bo
	}
	fE = *(*int32)(unsafe.Add(a, uint32(q)))
	cw = 127
	cx = int32(uint32(fE)>>22) & cw
	aw = cx
	cy = base.B2i32(cx != cw)
bp:
	if cy != 0 {
		goto bq
	}
	cz = 1
br:
	if cz != 0 {
		goto bs
	}
	ba = aw
bt:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(L == 3) != 0 {
		goto bu
	}
bv:
	fK = m.G1
	if fK == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fW = m.G1
	if fW == 1 {
		f = c
		g = w
		h = x
		i = as
		j = 3
		goto a
	}
	B = cB
	goto N
bc:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 24
	fe = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(z)))
	fg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = ff
	cp = fk
	cq = fg
	cr = fh
	at = fi
	a6 = fj
	goto bd
b:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = aA
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a6
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 24
	cB = 0
	goto l
be:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	L = fr
	goto bf
bg:
	ft = m.G0
	a7 = ft - 16
	m.G0 = a7
	m.StepsLeft = b - 1
	fu = Fn4331(m, q)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cs
	au = fu
	av = cs
	a8 = a7
	goto bh
bi:
	m.StepsLeft = b - 1
	fw = Fn2738(m, av, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		ax = au
		ay = av
		az = at
		aA = 0
		goto b
	}
	k = fw
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	cu = k + 12
	*(*int64)(unsafe.Add(a, uint32(cu))) = 0
	a9 = cu
	goto bl
bm:
	m.StepsLeft = b - 1
	fA = Fn5804(m, k, q)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fB = m.G1
	if fB == cv {
		ax = k
		ay = a9
		az = at
		aA = cv
		goto b
	}
	N = fA
	goto bn
bo:
	aw = a9
	cy = a6
	goto bp
bq:
	cz = fC
	goto br
bs:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(L == 2) != 0 {
		goto bx
	}
	cA = aw
by:
	ba = cA
	goto bt
bx:
	m.StepsLeft = b - 1
	fG = Fn1843(m, q)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		ax = k
		ay = aw
		az = N
		aA = 2
		goto b
	}
	cA = fG
	goto by
bu:
	m.StepsLeft = b - 1
	Fn1870(m, N, ba)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		ax = k
		ay = ba
		az = N
		aA = 3
		goto b
	}
	goto bv
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	fM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fL&3145728 | fM&-3145729
	m.G0 = a8 + 16
	cB = N
	goto l
O:
	cC = x
	goto P
Q:
	aB = x
	goto R
S:
	m.StepsLeft = b - 1
	fZ = Fn1872(m, B, aB)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = c
		g = w
		h = aB
		i = B
		j = 4
		goto a
	}
	aC = fZ
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	cD = e + 16
	O = cD
	P = cD
	goto V
W:
	bb = 0
	f3 = m.G1
	if f3 == 2 {
		goto bz
	}
	bc = 1621
	bd = O
	be = 1622
	aD = P
	cE = bb
	cF = bb
bA:
	ge = m.G1
	if ge == 2 {
		goto bB
	}
	cG = bb
bC:
	gl = m.G1
	if gl == 0 {
		goto bD
	}
	bg = cE
	bh = cF
bE:
	gn = m.G1
	cI = 0
	if base.B2i32(gn == cI)|base.B2i32(cG == cI) != 0 {
		goto bF
	}
	cJ = aD
bG:
	gr = m.G1
	if gr == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gB = m.G1
	if gB == 1 {
		f = O
		g = P
		h = aC
		i = B
		j = 5
		goto a
	}
	bi = cK
	goto X
bz:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bc = f8
	bd = f9
	be = ga
	aD = gb
	cE = gd
	cF = gc
	goto bA
bI:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bg
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 24
	cK = 0
	goto m
bB:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cG = gk
	goto bC
bD:
	gm = m.G0
	bf = gm - 16
	m.G0 = bf
	cH = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cH
	bg = cH
	bh = bf
	goto bE
bF:
	m.StepsLeft = b - 1
	gp = Fn2425(m, bg, bc, bd, be, aD)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bI
	}
	cJ = gp
	goto bG
bH:
	m.G0 = bh + 16
	cK = cJ
	goto m
aa:
	Q = 0
	gE = m.G1
	if gE == 2 {
		goto bJ
	}
	S = 16838713
	E = Q
	cL = Q
	cM = Q
	bn = Q
bK:
	gO = m.G1
	if gO == 2 {
		goto bL
	}
	aE = Q
bM:
	gV = m.G1
	if gV == 0 {
		goto bN
	}
	bo = cL
	o = cM
bO:
	gZ = m.G1
	if gZ == 0 {
		goto bP
	}
	aF = bo
bQ:
	g0 = m.G1
	cO = 0
	if base.B2i32(g0 == cO)|base.B2i32(aE == cO) != 0 {
		goto bR
	}
	aG = aF
bS:
	g3 = m.G1
	if g3 == 0 {
		goto bT
	}
	aH = bn
bU:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aE == 1) != 0 {
		goto bV
	}
	bp = E
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
	bq = S
	br = bp
	bs = aG
bY:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(aE == 2) != 0 {
		goto bZ
	}
n:
	he = m.G1
	if he == 0 {
		goto b0
	}
o:
	ho = m.G1
	if ho == 1 {
		f = bj
		g = bk
		h = bl
		i = bm
		j = 6
		goto a
	}
	goto ab
bJ:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 20
	gI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(R)))
	gK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = gJ
	E = gN
	cL = gK
	cM = gL
	bn = gM
	goto bK
e:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bx
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bw
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 20
	goto o
bL:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aE = gU
	goto bM
bN:
	gW = m.G0
	cN = gW - 16
	m.G0 = cN
	m.StepsLeft = b - 1
	gX = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	bo = base.B2i32(gY == 2)
	o = cN
	goto bO
bP:
	if bo != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	aF = o + 8
	goto bQ
bR:
	m.StepsLeft = b - 1
	g1 = Fn7102(m, aF)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		bt = S
		bu = E
		bv = aF
		bw = bn
		bx = 0
		goto e
	}
	aG = g1
	goto bS
bT:
	g4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = g4
	goto bU
bV:
	m.StepsLeft = b - 1
	g6 = Fn2276(m, 0, aG, aH, S, E)
	a = m.M
	b = m.StepsLeft
	cP = 1
	g7 = m.G1
	if g7 == cP {
		bt = S
		bu = E
		bv = aG
		bw = aH
		bx = cP
		goto e
	}
	bp = g6
	goto bW
bX:
	g9 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bp
	ha = *(*int32)(unsafe.Add(a, _consts[62]))
	bq = g9
	br = ha
	bs = o + 12
	goto bY
bZ:
	cQ = 1
	m.StepsLeft = b - 1
	hc = Fn6986(m, bq, br, cQ, bs)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == cQ {
		bt = bq
		bu = br
		bv = bs
		bw = aH
		bx = 2
		goto e
	}
	goto n
b0:
	m.G0 = o + 16
	goto o
ac:
	cR = r + 16
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if hq&32 != 0 {
		goto b1
	}
	cS = cR
b2:
	aI = cS
	aJ = 1
	goto ad
b1:
	hr = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = hr
	goto b2
ae:
	m.StepsLeft = b - 1
	ht = Fn6365(m, 1623, aI, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		f = r
		g = aI
		h = aJ
		i = U
		j = 7
		goto a
	}
	aK = ht
	goto af
ag:
	cT = base.B2i32(aK < 0)
	if aK < 0 {
		bE = r
		cZ = cT
		c0 = aJ
		c1 = U
		goto ap
	}
	cU = cT
	goto ah
ai:
	m.G0 = e + 32
	m.StepsLeft = b
	return bA
ak:
	hy = *(*int32)(unsafe.Add(a, _consts[15]))
	aL = hy
	goto al
am:
	m.StepsLeft = b - 1
	Fn2269(m, aL, 16838713, 0)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		f = aL
		g = bB
		h = bC
		i = bD
		j = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hD = *(*int32)(unsafe.Add(a, _consts[64]))
	bF = hD
	goto ar
as:
	hF = m.G1
	if hF == 2 {
		goto b3
	}
	aM = 16841413
	bH = bF
	bI = bE
b4:
	hN = m.G1
	if hN == 2 {
		goto b5
	}
	bJ = 0
b6:
	hU = m.G1
	c2 = 0
	if base.B2i32(hU == c2)|base.B2i32(bJ == c2) != 0 {
		goto b7
	}
	bK = aM
b8:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(bJ == 1) != 0 {
		goto b9
	}
ca:
	hZ = m.G1
	if hZ == 0 {
		goto cb
	}
cc:
	h9 = m.G1
	if h9 == 1 {
		f = bE
		g = bF
		h = c0
		i = c1
		j = 9
		goto a
	}
	goto at
b3:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 12
	hJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(bG)))
	hL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aM = hK
	bH = hL
	bI = hM
	goto b4
p:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = c5
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = c4
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	goto cc
b5:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	bJ = hT
	goto b6
b7:
	m.StepsLeft = b - 1
	hV = Fn2375(m, aM, bH, bI)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		c4 = aM
		c5 = 0
		goto p
	}
	bK = hV
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2398(m, bK)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	hY = m.G1
	if hY == c3 {
		c4 = bK
		c5 = c3
		goto p
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, c, e, ag, r int32
	var s, aO, aP, aQ, aR, aS, aT, aU, f, aV, ah, z, O, aW, ai, T int32
	var aX, aj, ak, P, aY, al, aZ, a0, U, a1, t, a2, a3, am, an, g int32
	var V, h, a4, Q, W, X, a5, ao, a6, a7, u, a8, ap, a9, i, ba int32
	var bb, bc, aq, ar, Y, A, B, v, bd, R, Z, aa, be, bf, bg, as int32
	var bh, at, bi, C, bj, au, av, aw, w, D, E, F, bk, bl, bm, ax int32
	var ab, ac, ad, bn, bo, S, bp, bq, br, G, H, I, J, bs, bt, bu int32
	var ay, az, aA, aB, bv, bw, ae, bx, by, bz, j, k, l, n, o, bA int32
	var bB, bC, bD, bE, bF, x, bG, bH, bI int32
	var bJ, d, bK, y, aC, K, af, L, aD, p int64
	N = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	e = l1
	ag = N
	r = N
	s = N
	d = 0
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	f = N
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	P = ag
k:
	aY = m.G1
	al = 0
	if base.B2i32(aY == al)|base.B2i32(f == al) != 0 {
		goto l
	}
	U = P
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	t = U
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	g = t
	V = r
	h = s
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	X = V
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	u = X
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	Y = c
	A = g
	B = u
	v = h
	y = d
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	aa = Y
A:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	as = aa
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	w = as
	D = A
	E = B
	F = v
	K = y
c:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
	ax = w
	ab = D
	ac = E
	ad = F
	af = K
J:
	bn = m.G1
	if bn == 0 {
		goto K
	}
	S = ax
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	G = S
	H = ab
	I = ac
	J = ad
	L = af
d:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	ay = G
	az = H
	aA = I
	aB = J
	aD = L
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	ae = ay
U:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(q)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aJ
	e = aN
	ag = aK
	r = aL
	s = aM
	d = bJ
	goto g
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = o
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 28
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
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	z = c + 4
b:
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if O == 0 {
		goto Y
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if aW&8220 != 0 {
		goto Z
	}
	aj = O
aa:
	ak = aj
ab:
	P = ak
	goto k
e:
	switch c {
	case 0:
		z = 18650180
		goto b
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if c&1 != 0 {
		goto ae
	}
	ah = 18651740
af:
	z = ah
	goto b
ad:
	z = 18650176
	goto b
ac:
	z = 18650172
	goto b
ae:
	ah = 18650108
	goto af
Y:
	ak = 0
	goto ab
Z:
	ai = O
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aX&8220 != 0 {
		ai = T
		goto ag
	}
	aj = T
	goto aa
l:
	m.StepsLeft = b - 1
	aZ = Fn4349(m, e, P)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = c
		k = P
		l = r
		n = s
		p = d
		o = 0
		goto a
	}
	U = aZ
	goto m
n:
	if U != 0 {
		t = base.B2i32(c == 0)
		goto o
	}
	m.StepsLeft = b
	return 2
p:
	if t != 0 {
		w = c
		D = t
		E = r
		F = s
		K = d
		goto c
	}
	if c&3 != 0 {
		w = c
		D = t
		E = r
		F = s
		K = d
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		w = c
		D = t
		E = r
		F = s
		K = d
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	g = an
	V = an
	h = am
	goto q
r:
	Q = V
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 17888680 {
		u = Q
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if W != 0 {
		Q = W
		goto ah
	}
	X = W
	goto s
t:
	m.StepsLeft = b - 1
	Fn2295(m, g, 17888680)
	a = m.M
	b = m.StepsLeft
	ao = 1
	a6 = m.G1
	if a6 == ao {
		j = c
		k = g
		l = X
		n = h
		p = d
		o = ao
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ap = c + 20
	if h&1 == 0 {
		goto ai
	}
	i = ap
aj:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i+144))))
	if ba == 0 {
		ax = i
		ab = g
		ac = u
		ad = h
		af = d
		goto J
	}
	if e == 0 {
		G = i
		H = g
		I = u
		J = h
		L = d
		goto d
	}
	if e&3 != 0 {
		G = i
		H = g
		I = u
		J = h
		L = d
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb&31 != 12 {
		G = i
		H = g
		I = u
		J = h
		L = d
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i+96)))
	bK = *(*int64)(unsafe.Add(a, uint32(i+88)))
	aq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ar = aq & -2
	Y = ar
	A = ar
	B = aq
	v = bc
	y = bK
	goto y
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	i = a9
	goto aj
z:
	R = Y
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 17888680 {
		as = R
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if Z != 0 {
		R = Z
		goto ak
	}
	aa = Z
	goto A
B:
	m.StepsLeft = b - 1
	Fn2295(m, A, 17888680)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = aa
		k = A
		l = B
		n = v
		p = y
		o = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	at = e + 20
	if B&1 == 0 {
		goto al
	}
	C = at
am:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C+144))))
	if bj == 0 {
		ay = C
		az = A
		aA = B
		aB = v
		aD = y
		goto S
	}
	aC = *(*int64)(unsafe.Add(a, uint32(C+88)))
	if y == aC {
		goto an
	}
	if y < aC {
		goto ao
	}
	aw = 3
ap:
	m.StepsLeft = b
	return aw
al:
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	C = bi
	goto am
an:
	au = *(*int32)(unsafe.Add(a, uint32(C+96)))
	if au == v {
		goto aq
	}
	if v < au {
		goto ar
	}
	av = 3
as:
	m.StepsLeft = b
	return av
aq:
	m.StepsLeft = b
	return 1
ar:
	av = -1
	goto as
ao:
	aw = -1
	goto ap
G:
	m.StepsLeft = b - 1
	Fn2296(m, w, 16795405)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		j = w
		k = D
		l = E
		n = F
		p = K
		o = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bo = *(*int32)(unsafe.Add(a, _consts[14]))
	S = bo
	goto L
M:
	m.StepsLeft = b - 1
	Fn2269(m, S, 16795410, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = S
		k = ab
		l = ac
		n = ad
		p = af
		o = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn2296(m, e, 16795405)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = G
		k = H
		l = I
		n = J
		p = L
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bw = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = bw
	goto U
V:
	m.StepsLeft = b - 1
	Fn2269(m, ae, 16795410, 0)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		j = ae
		k = az
		l = aA
		n = aB
		p = aD
		o = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bt, bu, bv, bw, bx, w, by, bz, bA, bB, bC, c, e, aI, aJ int32
	var J, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL, aK, x, o, bM, ad int32
	var ae, K, af, bN, aL, ag, bO, aM, bP, bQ, aN, L, f, bR, bS, aO int32
	var bT, ah, bU, bV, bW, bX, bY, q, bZ, b0, b1, b2, b3, b4, N, O int32
	var ai, P, aj, aP, b5, y, b6, b7, b8, b9, ca, cb, cc, ak, cd, aQ int32
	var al, ce, cf, h, cg, ch, aR, z, ci, am, an, aS, cj, ao, aT, ck int32
	var aU, cl, cm, aV, aW, aX, aY, cn, co, cp, cq, cr, cs, r, ct, cu int32
	var cv, aZ, a0, cw, d, cx, cy, cz, ap, a1, a2, aq, Q, cA, a3, cB int32
	var cC, cD, a4, cE, cF, a5, cG, A, cH, a6, cI, ar, cJ, cK, cL, cM int32
	var cN, as, cO, cP, cQ, R, a7, a8, cR, cS, cT, cU, cV, cW, cX, a9 int32
	var cY, cZ, ba, at, bb, c0, c1, bc, S, T, U, c2, bd, c3, c4, B int32
	var c5, be, c6, au, c7, c8, c9, da, db, dc, av, dd, de, df, bf, dg int32
	var s, dh, bg, aw, di, dj, V, dk, ax, ay, dl, dm, az, bh, aA, dn int32
	var t, u, v, do, dp, dq, C, D, E, dr, ds, F, dt, W, du, dv int32
	var dw, dx, dy, X, dz, dA, dB, dC, p, bi, bj, bk, dD, dE, dF, dG int32
	var dH, dI, dJ, bl, dK, dL, aB, bm, G, dM, dN, aC, Y, aD, aE, dO int32
	var bn, dP, dQ, Z, dR, bo, dS, dT, aF, dU, dV, dW, dX, dY, dZ, aa int32
	var d0, d1, d2, bp, d3, ab, d4, d5, d6, d7, bq, ac, br, bs, d8, d9 int32
	var aG, aH, ea, eb, ec, i, j, k, l, n, ed, ee, ef, eg, eh, ei int32
	var H, ej, ek, el int32
	I = 0
	bt = m.G1
	if bt == 2 {
		goto q
	}
	c = l0
	e = l1
	aI = I
	aJ = I
	J = I
r:
	bD = m.G1
	if bD == 2 {
		goto s
	}
	g = I
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	x = aI
	o = aJ
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	K = x
	af = J
x:
	bN = m.G1
	if K != 0 {
		goto y
	}
	aL = 1
z:
	ag = 0
	bO = m.G1
	if base.B2i32(bO == ag)|base.B2i32(g == ag) != 0 {
		goto A
	}
	aM = ag
B:
	if aM != 0 {
		goto C
	}
D:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	L = K
	f = af
F:
	bR = m.G1
	if bR|f == 0 {
		goto G
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	d = L
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	Q = e
K:
	cA = m.G1
	if Q != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	A = Q
Q:
	cH = m.G1
	if A != 0 {
		goto R
	}
	a6 = 1
S:
	if a6 == 0 {
		aw = A
		goto e
	}
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	s = A
U:
	dh = m.G1
	if dh == 0 {
		goto V
	}
W:
	aw = s
e:
	di = m.G1
	if di == 0 {
		goto X
	}
	V = aw
Y:
	dk = m.G1
	if dk == 0 {
		goto Z
	}
	ay = V
aa:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
ac:
	az = ay
f:
	bh = az
	aA = d
ad:
	dn = m.G1
	if dn == 0 {
		goto ae
	}
	t = bh
	u = aA
	v = f
b:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	dq = m.G1
	if dq == 0 {
		goto ah
	}
	C = t
	D = u
	E = v
g:
	dr = m.G1
	if dr == 0 {
		goto ai
	}
	F = c
aj:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	ab = C
al:
	d4 = m.G1
	if d4 == 0 {
		goto am
	}
an:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
ap:
	d7 = m.G1
	if d7 == 0 {
		goto aq
	}
	bq = F
	ac = ab
	br = D
	bs = E
ar:
	d8 = m.G1
	if d8 == 0 {
		goto as
	}
	aG = bq
	aH = ac
at:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
av:
	ec = m.G1
	if ec == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = by
	e = bC
	aI = bz
	aJ = bA
	J = bB
	goto r
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = n
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	m.StepsLeft = b
	return 0
s:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto t
u:
	bL = m.G0
	aK = bL - 32
	m.G0 = aK
	x = base.B2i32(c == 0)
	o = aK
	goto v
w:
	if x != 0 {
		t = e
		u = x
		v = J
		goto b
	}
	if c&3 != 0 {
		t = e
		u = x
		v = J
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = ad & 2048
	if ae != 0 {
		t = e
		u = ad
		v = ae
		goto b
	}
	K = base.B2i32(ad&16415 != 16389)
	af = ae
	goto x
y:
	aL = bN
	goto z
A:
	aM = aL
	goto B
C:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = c
		j = e
		k = K
		l = af
		n = 0
		goto a
	}
	goto D
E:
	aN = 2
	L = aN
	f = base.B2i32(e != aN)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 2
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = bS & -16385
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	bh = aO
	aA = L
	goto ad
H:
	ah = 0
	bU = m.G1
	if bU == 2 {
		goto ax
	}
	N = e
	O = 12
	ai = 16884319
	P = 3425
	aj = ah
	aP = ah
ay:
	b5 = m.G1
	if b5 != 0 {
		goto az
	}
	y = 2
aA:
	b6 = m.G1
	if b6 == 2 {
		goto aB
	}
	ak = ah
aC:
	cd = m.G1
	aQ = 0
	if base.B2i32(cd == aQ)|base.B2i32(ak == aQ) != 0 {
		goto aD
	}
	h = aj
aE:
	cg = m.G1
	if cg == 0 {
		goto aF
	}
	ao = O
	aT = y
aG:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(ak == 1) != 0 {
		goto aH
	}
aI:
	cm = m.G1
	if cm == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = 1
	cw = m.G1
	if cw == a0 {
		i = c
		j = e
		k = L
		l = f
		n = a0
		goto a
	}
	d = aZ
	goto I
i:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aY
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aW
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	aZ = 0
	goto h
ax:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	N = bZ
	O = b0
	ai = b1
	P = b2
	aj = b3
	aP = b4
	goto ay
az:
	y = aP
	goto aA
aB:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ak = cc
	goto aC
aD:
	al = 0
	m.StepsLeft = b - 1
	ce = Fn7036(m, N, P, al, al)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aV = O
		aW = y
		aX = aj
		aY = al
		goto i
	}
	h = ce
	goto aE
aF:
	switch h - 2 {
	case 0, 8:
		aS = y
		goto aK
	default:
	}
	if h == 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	am = y
	an = ch & 31
k:
	if an != O {
		goto aL
	}
	aS = h
aK:
	aZ = aS
	goto h
aL:
	m.StepsLeft = b - 1
	cj = Fn6220(m, P)
	a = m.M
	b = m.StepsLeft
	ao = cj
	aT = am
	goto aG
j:
	aR = 1
	z = base.I32_rotl(h, int32(31))
	if base.B2i32(uint32(z) <= 5)&(int32(base.Ui32(int32(43))>>(uint(z)%32))&aR) == 0 {
		am = z
		an = h&aR | 20
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[65])))
	am = z
	an = ci
	goto k
aH:
	m.StepsLeft = b - 1
	Fn2316(m, N, ai, ao, h)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cl = m.G1
	if cl == aU {
		aV = ao
		aW = aT
		aX = h
		aY = aU
		goto i
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if d == 2 {
		C = e
		D = d
		E = f
		goto g
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy&31 != 12 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = cz & -2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17995232 {
		a2 = 6
		goto aN
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if a1 != 0 {
		ap = a1
		goto aM
	}
d:
	a2 = 0
aN:
	if a2 == 0 {
		C = e
		D = d
		E = f
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&2048 != 0 {
		t = aq
		u = d
		v = f
		goto b
	}
	Q = base.B2i32(aq&16415 != 16389)
	goto K
L:
	a3 = cA
	goto M
N:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 2) != 0 {
		goto aO
	}
aP:
	goto O
aO:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = c
		j = Q
		k = d
		l = f
		n = 2
		goto a
	}
	goto aP
P:
	a4 = d + 20
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cE&1 != 0 {
		goto aQ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cF
aR:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	A = base.B2i32(cG<<30>>31&6 == 0)
	goto Q
aQ:
	a5 = a4
	goto aR
R:
	a6 = cH
	goto S
T:
	ar = 0
	cJ = m.G1
	if cJ == 2 {
		goto aS
	}
	R = d
	a7 = ar
	a8 = ar
aT:
	cR = m.G1
	if cR == 2 {
		goto aU
	}
	a9 = ar
aV:
	cY = m.G1
	if cY == 0 {
		goto aW
	}
	S = R
	T = a7
	U = a8
aX:
	c2 = m.G1
	bd = 0
	if base.B2i32(c2 == bd)|base.B2i32(a9 == bd) != 0 {
		goto aY
	}
	B = S
aZ:
	c5 = m.G1
	if c5 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dg = m.G1
	if dg == 1 {
		i = c
		j = A
		k = d
		l = f
		n = 3
		goto a
	}
	s = bf
	goto U
aS:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	cP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	R = cO
	a7 = cQ
	a8 = cP
	goto aT
a1:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(av))) = S
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = T
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	bf = 0
	goto l
aU:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a9 = cX
	goto aV
aW:
	cZ = m.G0
	ba = 16
	at = cZ - ba
	m.G0 = at
	bb = R + 20
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+ba))))
	if c0&1 == 0 {
		goto a2
	}
	bc = bb
a3:
	S = at + 12
	T = at
	U = bc
	goto aX
a2:
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = c1
	goto a3
aY:
	m.StepsLeft = b - 1
	c3 = Fn4698(m, U, S)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto a1
	}
	B = c3
	goto aZ
a0:
	be = *(*int32)(unsafe.Add(a, uint32(T)+12))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if c6&2 != 0 {
		goto a4
	}
	if be != -1 {
		au = B
		goto m
	}
a5:
	au = B ^ -1
m:
	m.G0 = T + 16
	bf = au
	goto l
a4:
	if B != be {
		goto a5
	}
	au = B
	goto m
V:
	bg = 3
	if uint32(s+bg) < uint32(bg) {
		aw = s
		goto e
	}
	if s != 2 {
		bq = c
		ac = s
		br = d
		bs = f
		goto ar
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dj | 16384
	V = base.B2i32(d == 0)
	goto Y
Z:
	if V != 0 {
		az = V
		goto f
	}
	ax = d & 3
	if ax != 0 {
		az = ax
		goto f
	}
	ay = ax
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2743(m, c, d)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = c
		j = ay
		k = d
		l = f
		n = 4
		goto a
	}
	goto ac
ae:
	m.G0 = o + 32
	m.StepsLeft = b
	return aA
af:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = c
		j = t
		k = u
		l = v
		n = 5
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ds = *(*int32)(unsafe.Add(a, _consts[14]))
	F = ds
	goto aj
ak:
	W = 0
	du = m.G1
	if du == 2 {
		goto a6
	}
	p = C
	bi = W
	bj = W
	bk = W
a7:
	dD = m.G1
	if dD == 2 {
		goto a8
	}
	bl = W
a9:
	dK = m.G1
	if dK == 0 {
		goto ba
	}
	aC = p
	Y = bi
	aD = bj
	aE = bk
bb:
	dO = m.G1
	bn = 0
	if base.B2i32(dO == bn)|base.B2i32(bl == bn) != 0 {
		goto bc
	}
	Z = Y
bd:
	dR = m.G1
	if dR == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d3 = m.G1
	if d3 == 1 {
		i = F
		j = C
		k = D
		l = E
		n = 6
		goto a
	}
	ab = bp
	goto al
a6:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(X)))
	dA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	p = dz
	bi = dA
	bj = dC
	bk = dB
	goto a7
bf:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aD
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bp = 0
	goto n
a8:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bl = dJ
	goto a9
ba:
	dL = m.G0
	aB = dL - 16
	m.G0 = aB
	if p == 0 {
		goto o
	}
	if p&3 != 0 {
		goto o
	}
	G = p + 4
c:
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	dN = Fn4330(m, dM)
	a = m.M
	b = m.StepsLeft
	aC = 0
	Y = dN
	aD = aB + 15
	aE = aB
	goto bb
o:
	switch p {
	case 0:
		G = 18650180
		goto c
	default:
	case 2:
		goto bg
	case 6:
		goto bh
	}
	if p&1 != 0 {
		goto bi
	}
	bm = 18651740
bj:
	G = bm
	goto c
bh:
	G = 18650176
	goto c
bg:
	G = 18650172
	goto c
bi:
	bm = 18650108
	goto bj
bc:
	m.StepsLeft = b - 1
	dP = Fn6704(m, Y, aD, 3896)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto bf
	}
	Z = dP
	goto bd
be:
	if Z == 2 {
		aF = aC
		goto p
	}
	bo = Z + 16
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if dS&32 == 0 {
		aF = bo
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bo)))
	aF = dT
p:
	m.G0 = aE + 16
	bp = aF
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2269(m, F, 16937887, o)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = F
		j = ab
		k = D
		l = E
		n = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac ^ ac>>31
	d9 = *(*int32)(unsafe.Add(a, _consts[14]))
	aG = d9
	aH = o + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn2269(m, aG, 16937668, aH)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		i = aG
		j = aH
		k = br
		l = bs
		n = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bb, bc, bd, be, bf, r, bg, bh, bi, bj, bk, s, t, c, ao int32
	var ap, bl, bm, bn, bo, bp, bq, br, e, bs, bt, aq, o, u, bu, D int32
	var bv, ar, v, E, bw, bx, as, by, bz, at, l, bA, au, F, d, bB int32
	var bC, av, G, bD, aw, bE, bF, bG, bH, bI, ax, bJ, bK, H, ay, bL int32
	var bM, bN, bO, bP, bQ, bR, az, bS, bT, Z, bU, aA, bV, bW, aB, bX int32
	var bY, bZ, b0, b1, b2, b3, aC, b4, b5, b6, aD, aE, b7, w, b8, b9 int32
	var ca, aa, cb, cc, aF, I, cd, aG, ce, cf, cg, ch, ci, aH, cj, ck int32
	var J, aI, cl, cm, cn, co, cp, cq, cr, aJ, cs, ct, ab, cu, aK, cv int32
	var cw, aL, cx, cy, cz, cA, cB, cC, cD, aM, cE, cF, cG, aN, cH, f int32
	var cI, cJ, cK, aO, K, L, cL, aP, cM, N, x, cN, cO, cP, cQ, cR int32
	var cS, O, cT, cU, cV, cW, P, ac, ad, ae, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, aQ, aR, c5, c6, aS, c7, c8, c9, da, db, dc, dd, Q, de int32
	var df, dg, aT, dh, af, di, ag, p, dj, dk, y, dl, ah, dm, dn, do int32
	var dp, dq, R, dr, ds, dt, du, ai, aj, ak, al, dv, dw, dx, dy, dz int32
	var dA, dB, dC, aU, aV, dD, dE, dF, dG, dH, dI, dJ, dK, dL, S, dM int32
	var dN, dO, dP, dQ, aW, T, n, U, dR, aX, dS, aY, V, dT, aZ, dU int32
	var dV, dW, dX, dY, a0, dZ, d0, W, a1, d1, d2, d3, d4, d5, d6, d7 int32
	var a2, d8, d9, am, ea, a3, eb, ec, a4, ed, ee, ef, eg, eh, ei, ej int32
	var a5, ek, el, em, a6, en, X, eo, ep, q, z, A, B, eq, an, a7 int32
	var a8, a9, er, ba, es, et, g, h, i, j, k, eu, ev, ew, ex, ey int32
	var ez, C, eA, eB, eC int32
	_ = dD
	Y = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	s = l0
	t = l1
	c = l2
	ao = Y
	ap = Y
i:
	bl = m.G1
	if bl == 2 {
		goto j
	}
	e = Y
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	o = ao
	u = ap
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	D = s
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	v = D
	E = t
q:
	bw = m.G1
	if bw|E == 0 {
		l = v >> 1
		goto r
	}
	bx = m.G1
	as = 0
	if base.B2i32(bx == as)|base.B2i32(e == as) != 0 {
		goto s
	}
	at = E
t:
	l = at
r:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	F = v
	d = o
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	G = F
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	w = G
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	ca = m.G1
	if ca == 0 {
		q = w
		z = l
		A = c
		B = d
		goto b
	}
	aa = w
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	I = aa
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	f = I
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	K = l
	L = c
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	N = K
	x = L
M:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	af = N
O:
	di = m.G1
	if di == 0 {
		q = f
		z = af
		A = x
		B = d
		goto b
	}
	ag = af
	p = x
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	y = ag
R:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
T:
	dQ = m.G1
	if dQ == 0 {
		q = f
		z = y
		A = p
		B = d
		goto b
	}
	aW = f
	T = y
	n = p
	U = d
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	V = aW
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	X = V
Y:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
aa:
	q = X
	z = T
	A = n
	B = U
b:
	eq = m.G1
	if eq == 0 {
		goto ab
	}
	an = q
	a7 = z
	a8 = A
	a9 = B
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
ae:
	et = m.G1
	if et == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bg
	t = bk
	c = bh
	ao = bi
	ap = bj
	goto i
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	m.StepsLeft = b
	return 0
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	e = br
	goto k
l:
	bt = m.G0
	aq = bt - 16
	m.G0 = aq
	o = base.B2i32(2 <= uint32(s))
	u = aq
	goto m
n:
	if o != 0 {
		an = s
		a7 = t
		a8 = c
		a9 = o
		goto ac
	}
	D = base.B2i32(s == 0)
	goto o
p:
	if D != 0 {
		aW = D
		T = t
		n = c
		U = o
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ar
	E = base.B2i32(ar&1 == 0)
	goto q
s:
	m.StepsLeft = b - 1
	by = Fn4175(m, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = v
		h = E
		i = c
		j = o
		k = 0
		goto a
	}
	at = by
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	F = au & 32768
	d = au
	goto v
w:
	if l != 0 {
		aa = F
		goto C
	}
	if F != 0 {
		goto ag
	}
	av = int32(uint32(d)>>16) & 15
ah:
	G = av
	goto x
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	av = bC
	goto ah
y:
	aw = 0
	bE = m.G1
	if bE == 2 {
		goto ai
	}
	H = G
	ay = aw
aj:
	bL = m.G1
	if bL == 2 {
		goto ak
	}
	az = aw
al:
	bS = m.G1
	if bS == 0 {
		goto am
	}
	Z = ay
an:
	bU = m.G1
	aA = 0
	if base.B2i32(bU == aA)|base.B2i32(az == aA) != 0 {
		goto ao
	}
	aB = H
ap:
	bX = m.G1
	if bX == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	b7 = m.G1
	if b7 == aE {
		g = G
		h = l
		i = c
		j = d
		k = aE
		goto a
	}
	w = aD
	goto z
ai:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	H = bJ
	ay = bK
	goto aj
ar:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aD = 0
	goto c
ak:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	az = bR
	goto al
am:
	bT = *(*int32)(unsafe.Add(a, _consts[37]))
	Z = bT
	goto an
ao:
	m.StepsLeft = b - 1
	bV = Fn1339(m, Z, H)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ar
	}
	aB = bV
	goto ap
aq:
	aD = aB
	goto c
A:
	m.StepsLeft = b - 1
	Fn3008(m, c, 1995, w)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		g = w
		h = l
		i = c
		j = d
		k = 2
		goto a
	}
	goto B
D:
	if aa != 0 {
		goto as
	}
	aF = int32(uint32(d)>>16) & 15
at:
	I = aF << 1
	goto E
as:
	cc = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aF = cc
	goto at
F:
	aG = 0
	ce = m.G1
	if ce == 2 {
		goto au
	}
	J = I
	aI = aG
av:
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	aJ = aG
ax:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	ab = aI
az:
	cu = m.G1
	aK = 0
	if base.B2i32(cu == aK)|base.B2i32(aJ == aK) != 0 {
		goto aA
	}
	aL = J
aB:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cH = m.G1
	if cH == 1 {
		g = I
		h = l
		i = c
		j = d
		k = 3
		goto a
	}
	f = aN
	goto G
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aH)))
	ck = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	J = cj
	aI = ck
	goto av
aD:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = J
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ab
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	aN = 0
	goto d
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aJ = cr
	goto ax
ay:
	ct = *(*int32)(unsafe.Add(a, _consts[37]))
	ab = ct
	goto az
aA:
	m.StepsLeft = b - 1
	cv = Fn1339(m, ab, J)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aD
	}
	aL = cv
	goto aB
aC:
	aN = aL
	goto d
H:
	m.StepsLeft = b - 1
	Fn3008(m, c, 2006, f)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = f
		h = l
		i = c
		j = d
		k = 4
		goto a
	}
	goto I
J:
	aO = l - 1
	K = base.B2i32(aO <= 0)
	L = aO
	goto K
L:
	if K != 0 {
		ag = K
		p = L
		goto P
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L<<(uint(aP)%32) | aP
	cM = *(*int32)(unsafe.Add(a, _consts[66]))
	N = cM
	x = u + 12
	goto M
N:
	cO = m.G1
	if cO == 2 {
		goto aE
	}
	P = f
	ac = N
	ad = 1
	ae = x
aF:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto aG
	}
	aQ = 0
aH:
	if base.B2i32(cX == 0)|base.B2i32(aQ == 0) != 0 {
		goto aI
	}
	aS = P
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		g = f
		h = N
		i = x
		j = d
		k = 5
		goto a
	}
	af = aT
	goto O
aE:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cT
	ac = cU
	ad = cV
	ae = cW
	goto aF
aL:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ae
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	aT = 0
	goto e
aG:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aQ = c4
	goto aH
aI:
	aR = 1
	m.StepsLeft = b - 1
	c5 = Fn6923(m, P, ac, ad, ae, aR)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == aR {
		goto aL
	}
	aS = c5
	goto aJ
aK:
	aT = aS
	goto e
Q:
	if 0 <= p {
		q = f
		z = ag
		A = p
		B = d
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, _consts[66]))
	y = dk
	goto R
S:
	ah = 0
	dm = m.G1
	if dm == 2 {
		goto aM
	}
	ai = f
	aj = y
	ak = ah
	al = ah
aN:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aO
	}
	aU = ah
aP:
	if base.B2i32(dv == 0)|base.B2i32(aU == 0) != 0 {
		goto aQ
	}
aR:
	dF = m.G1
	if dF == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dP = m.G1
	if dP == 1 {
		g = f
		h = y
		i = p
		j = d
		k = 6
		goto a
	}
	goto T
aM:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	du = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ai = dr
	aj = ds
	ak = dt
	al = du
	goto aN
aS:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	goto f
aO:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aU = dC
	goto aP
aQ:
	aV = 1
	m.StepsLeft = b - 1
	dD = Fn6923(m, ai, aj, ak, al, aV)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == aV {
		goto aS
	}
	goto aR
V:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if aX&32768 == 0 {
		goto aT
	}
	dS = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aY = dS
aU:
	V = aY << 1
	goto W
aT:
	aY = int32(uint32(aX)>>16) & 15
	goto aU
X:
	aZ = 0
	dU = m.G1
	if dU == 2 {
		goto aV
	}
	W = V
	a1 = aZ
aW:
	d1 = m.G1
	if d1 == 2 {
		goto aX
	}
	a2 = aZ
aY:
	d8 = m.G1
	if d8 == 0 {
		goto aZ
	}
	am = a1
a0:
	ea = m.G1
	a3 = 0
	if base.B2i32(ea == a3)|base.B2i32(a2 == a3) != 0 {
		goto a1
	}
	a4 = W
a2:
	ed = m.G1
	if ed == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	en = m.G1
	if en == 1 {
		g = V
		h = T
		i = n
		j = U
		k = 7
		goto a
	}
	X = a6
	goto Y
aV:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	d0 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	W = dZ
	a1 = d0
	goto aW
a4:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = am
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	a6 = 0
	goto g
aX:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	a2 = d7
	goto aY
aZ:
	d9 = *(*int32)(unsafe.Add(a, _consts[37]))
	am = d9
	goto a0
a1:
	m.StepsLeft = b - 1
	eb = Fn1339(m, am, W)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a4
	}
	a4 = eb
	goto a2
a3:
	a6 = a4
	goto g
Z:
	m.StepsLeft = b - 1
	Fn3008(m, n, 2006, X)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = X
		h = T
		i = n
		j = U
		k = 8
		goto a
	}
	goto aa
ab:
	m.G0 = u + 16
	m.StepsLeft = b
	return q
ad:
	ba = 1
	m.StepsLeft = b - 1
	Fn6875(m, an, 0, ba)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == ba {
		g = an
		h = a7
		i = a8
		j = a9
		k = 9
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3204(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ce, cf, cg, ch, ci, e, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var aZ, C, D, ar, a0, i, j, k, N, cs, ct, cu, cv, cw, cx, cy int32
	var g, cz, a1, a2, O, h, cA, a3, x, cB, cC, cD, cE, cF, E, cG int32
	var cH, cI, cJ, cK, a4, a5, a6, as, P, cL, cM, cN, cO, cP, cQ, cR int32
	var Q, cS, cT, a7, cU, cV, F, R, S, cW, a8, cX, a9, cY, cZ, at int32
	var c0, T, c1, ba, U, c2, c3, bb, c4, G, c5, bc, bd, au, av, c6 int32
	var c7, c8, be, c9, bf, da, aw, ax, ay, az, db, dc, dd, de, df, dg int32
	var H, dh, di, dj, bg, dk, c, dl, aA, dm, dn, do, dp, dq, bh, dr int32
	var ds, aB, bi, dt, aC, du, dv, dw, dx, dy, dz, dA, dB, bj, dC, dD int32
	var aD, dE, bk, dF, dG, aE, dH, dI, dJ, dK, dL, dM, bl, dN, dO, dP int32
	var bm, bn, dQ, l, dR, dS, V, dT, W, dU, I, dV, dW, dX, dY, dZ int32
	var X, d0, d1, d2, d3, Y, bo, bp, bq, d4, d5, d6, d7, d8, d9, ea int32
	var br, eb, ec, aF, bs, bt, bu, bv, bw, ed, Z, ee, bx, aa, by, ab int32
	var ef, bz, eg, bA, bB, bC, bD, bE, eh, aG, aH, ei, bF, ej, ek, el int32
	var em, en, eo, ep, eq, ac, er, es, et, eu, bG, ev, bH, bI, ad, aI int32
	var ae, ew, bJ, bK, aJ, y, ex, bL, bM, ey, aK, af, J, ez, ag, eA int32
	var ah, eB, eC, eD, eE, eF, ai, eG, eH, eI, eJ, aj, aL, aM, aN, eK int32
	var eL, eM, eN, eO, eP, eQ, aO, eR, eS, ak, eT, bN, bO, eU, eV, K int32
	var eW, eX, eY, eZ, aP, aQ, aR, e0, e1, bP, e2, bQ, e3, bR, bS, bT int32
	var bU, bV, e4, e5, e6, e7, e8, e9, al, fa, fb, fc, bW, fd, am, fe int32
	var ff, fg, bX, aS, fh, aT, bY, bZ, b0, b1, b2, b3, fi, b4, fj, an int32
	var fk, fl, aU, fm, b5, fn, z, b6, b7, L, b8, A, b9, n, fo, ao int32
	var fp, fq, fr, ca, cb, fs, ap, aV, ft, fu, fv, B, fw, fx, fy, cc int32
	var aq, fz, aW, aX, fA, fB, aY, fC, cd, fD, o, p, q, r, s, t int32
	var u, v, w, fE, fF, fG, fH, fI, fJ, f, fK, fL, fM int32
	d = 0
	ce = m.G1
	if ce == 2 {
		goto n
	}
	aZ = d
	C = d
	D = d
	ar = d
	a0 = d
	i = d
	j = d
	k = d
	N = d
o:
	cs = m.G1
	if cs == 2 {
		goto p
	}
	g = d
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	O = aZ
	h = a0
s:
	cA = m.G1
	a3 = 0
	if base.B2i32(cA == a3)|base.B2i32(g == a3) != 0 {
		goto t
	}
	c = ar
u:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	l = N
w:
	dR = m.G1
	if dR == 0 {
		goto x
	}
	V = O
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
	W = V
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	bG = W
D:
	ev = m.G1
	if ev == 0 {
		goto E
	}
	ad = bG
	aI = C
	ae = D
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	bJ = ae
H:
	bK = ad
	aJ = aI
	y = bJ
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto J
	}
	af = bK
	J = aJ
K:
	ez = m.G1
	if ez == 0 {
		goto L
	}
	ag = af
M:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	am = ag
O:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	bX = am
Q:
	aS = bX
R:
	fh = m.G1
	if fh == 0 {
		goto S
	}
	bZ = J
	b0 = y
T:
	b1 = aS
	b2 = bZ
	b3 = b0
U:
	fi = m.G1
	if fi == 0 {
		goto V
	}
	z = b1
	b6 = b3
	b7 = j
	L = k
W:
	b8 = b2
	A = b6
	b9 = i
	n = b7
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = m.G1
	if fo == 0 {
		goto Y
	}
	ap = b8
	aV = b9
Z:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	B = ap
ab:
	fw = m.G1
	if fw == 0 {
		goto ac
	}
	aq = aV
ad:
	fz = m.G1
	if fz == 0 {
		goto ae
	}
	aX = aq
af:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
ah:
	aY = aX
c:
	fC = m.G1
	if fC == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 36
	ci = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	co = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = cj
	C = cr
	D = ck
	ar = cl
	a0 = cn
	i = cm
	j = co
	k = cp
	N = cq
	goto o
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = w
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 36
	m.StepsLeft = b
	return 0
p:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	g = cy
	goto q
r:
	a1 = m.G0
	a2 = a1 - 16
	m.G0 = a2
	O = a1
	h = a2
	goto s
t:
	x = 0
	cB = m.G1
	if cB == 2 {
		goto aj
	}
	a4 = x
	a5 = x
	a6 = x
	as = x
	P = x
ak:
	cL = m.G1
	if cL == 2 {
		goto al
	}
	Q = x
am:
	cS = m.G1
	if cS == 0 {
		goto an
	}
	F = a4
	R = a5
	S = a6
ao:
	cW = m.G1
	if R != 0 {
		goto ap
	}
	a8 = 1
aq:
	if a8 != 0 {
		goto ar
	}
	T = F
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	U = R
au:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(Q == 1) != 0 {
		goto av
	}
	G = T
aw:
	c5 = m.G1
	if c5 == 0 {
		goto ax
	}
	au = U
	av = P
ay:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(Q == 2) != 0 {
		goto az
	}
	be = as
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
aC:
	bf = G
aD:
	da = m.G1
	if da == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		o = O
		p = C
		q = D
		r = ar
		s = i
		t = j
		u = k
		v = N
		w = 0
		goto a
	}
	c = bg
	goto u
aj:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 20
	cF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a4 = cG
	a5 = cH
	a6 = cI
	as = cK
	P = cJ
	goto ak
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = az
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = as
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	bg = 0
	goto d
al:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Q = cR
	goto am
an:
	cT = m.G0
	a7 = cT - 16
	m.G0 = a7
	cU = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	cV = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	F = cU
	R = base.B2i32(cV == 0)
	S = a7
	goto ao
ap:
	a8 = cW
	goto aq
ar:
	cX = m.G1
	a9 = 0
	if base.B2i32(cX == a9)|base.B2i32(Q == a9) != 0 {
		goto aF
	}
	at = F
aG:
	c0 = m.G1
	if c0 == 0 {
		bf = at
		goto aD
	}
	T = at
	goto as
aF:
	m.StepsLeft = b - 1
	cY = Fn2739(m, F, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aw = F
		ax = R
		ay = P
		az = 0
		goto b
	}
	at = cY
	goto aG
at:
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ba
	U = ba
	goto au
av:
	m.StepsLeft = b - 1
	c3 = Fn2738(m, U, T, 7, 24)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c4 = m.G1
	if c4 == bb {
		aw = T
		ax = U
		ay = P
		az = bb
		goto b
	}
	G = c3
	goto aw
ax:
	bc = G + 20
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = G + 12
	*(*int64)(unsafe.Add(a, uint32(bd))) = 0
	au = bc
	av = bd
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aw = G
		ax = au
		ay = av
		az = 2
		goto b
	}
	be = c7
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = be
	goto aC
aE:
	m.G0 = S + 16
	bg = bf
	goto d
v:
	aA = 0
	dm = m.G1
	if dm == 2 {
		goto aH
	}
	aB = aA
	bi = aA
aI:
	dt = m.G1
	if dt != 0 {
		goto aJ
	}
	aC = 0
aK:
	du = m.G1
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	bj = aA
aM:
	if base.B2i32(du == 0)|base.B2i32(bj == 0) != 0 {
		goto aN
	}
	aD = aB
aO:
	dE = m.G1
	if dE == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bn = 1
	dQ = m.G1
	if dQ == bn {
		o = O
		p = C
		q = D
		r = c
		s = i
		t = j
		u = k
		v = N
		w = bn
		goto a
	}
	l = bm
	goto w
aH:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bh)))
	ds = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	aB = ds
	bi = dr
	goto aI
aQ:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aC
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aB
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bm = 0
	goto e
aJ:
	aC = bi
	goto aK
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bj = dB
	goto aM
aN:
	m.StepsLeft = b - 1
	dC = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aQ
	}
	aD = dC
	goto aO
aP:
	if aD < 0 {
		aE = aC
		goto f
	}
	bk = aD & 16777215
	dF = *(*int32)(unsafe.Add(a, _consts[20]))
	if dF <= bk {
		aE = 0
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[21])))
	aE = dG
f:
	bm = aE
	goto e
x:
	dS = *(*int32)(unsafe.Add(a, _consts[17]))
	V = dS
	goto y
z:
	if V != 0 {
		bG = V
		goto D
	}
	W = h + 4
	goto A
B:
	I = 0
	dV = m.G1
	if dV == 2 {
		goto aR
	}
	Y = W
	bo = I
	bp = I
	bq = I
aS:
	d4 = m.G1
	if d4 == 2 {
		goto aT
	}
	br = I
aU:
	eb = m.G1
	if eb == 0 {
		goto aV
	}
	bx = I
	aa = bo
	by = bp
	ab = bq
aW:
	ef = m.G1
	if ef == 0 {
		goto aX
	}
	aH = by
aY:
	ei = m.G1
	bF = 0
	if base.B2i32(ei == bF)|base.B2i32(br == bF) != 0 {
		goto aZ
	}
g:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
h:
	eu = m.G1
	if eu == 1 {
		o = W
		p = C
		q = D
		r = c
		s = i
		t = j
		u = k
		v = l
		w = 2
		goto a
	}
	goto C
aR:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(X)))
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = d0
	bo = d3
	bp = d1
	bq = d2
	goto aS
a1:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	goto h
aT:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	br = ea
	goto aU
aV:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	bt = *(*int32)(unsafe.Add(a, _consts[17]))
	if bt != 0 {
		Z = bt
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bu
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	if bw == bv {
		Z = bv
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	Z = ed
i:
	ee = *(*int32)(unsafe.Add(a, uint32(bs+44)))
	bx = base.B2i32(Z != ee)
	aa = aF
	by = Z
	ab = bs
	goto aW
aX:
	if bx == 0 {
		goto a2
	}
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	if bB != 0 {
		aG = bB
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bC
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	if bE == bD {
		aG = bD
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	aG = eh
j:
	aH = aG
	goto aY
a2:
	bz = ab + 48
	eg = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = eg + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	goto g
aZ:
	m.StepsLeft = b - 1
	Fn7358(m, aH, ab, Y)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto a1
	}
	goto g
a0:
	m.G0 = aa + 16
	goto h
E:
	bH = *(*int32)(unsafe.Add(a, _consts[67]))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ad = base.B2i32(bI == 0)
	aI = bI
	ae = bH
	goto F
G:
	if ad != 0 {
		b1 = ad
		b2 = aI
		b3 = ae
		goto U
	}
	bJ = ae + 4
	goto H
J:
	bL = 61
	m.StepsLeft = b - 1
	bM = Fn8114(m, aJ, bL)
	a = m.M
	b = m.StepsLeft
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if ey == bL {
		goto a3
	}
	aK = 0
a4:
	af = base.B2i32(aK == 0)
	J = aK
	goto K
a3:
	aK = bM
	goto a4
L:
	if af != 0 {
		aS = af
		goto R
	}
	ag = J + 1
	goto M
N:
	ah = 0
	eB = m.G1
	if eB == 2 {
		goto a5
	}
	aj = ag
	aL = ah
	aM = ah
	aN = ah
a6:
	eK = m.G1
	if eK == 2 {
		goto a7
	}
	aO = ah
a8:
	eR = m.G1
	if eR == 0 {
		goto a9
	}
	ak = aj
ba:
	eT = m.G1
	bN = 0
	if base.B2i32(eT == bN)|base.B2i32(aO == bN) != 0 {
		goto bb
	}
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	K = ak
be:
	eW = m.G1
	if eW == 0 {
		goto bf
	}
	aP = aL
	aQ = aM
	aR = aN
bg:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(aO == 1) != 0 {
		goto bh
	}
	bQ = K
bi:
	e3 = m.G1
	if e3 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fd = m.G1
	if fd == 1 {
		o = ag
		p = J
		q = y
		r = c
		s = i
		t = j
		u = k
		v = l
		w = 3
		goto a
	}
	am = bW
	goto O
a5:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(ai)))
	eH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = eG
	aL = eJ
	aM = eH
	aN = eI
	goto a6
l:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bV
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bR
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bS
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bW = 0
	goto k
a7:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aO = eQ
	goto a8
a9:
	if aj != 0 {
		K = aj
		goto be
	}
	eS = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = eS
	goto ba
bb:
	bO = 0
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16831490, bO)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		bR = ak
		bS = aL
		bT = aM
		bU = aN
		bV = bO
		goto l
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	eX = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	eY = Fn8120(m, K)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, _consts[22]))
	aP = eY
	aQ = eZ
	aR = eX
	goto bg
bh:
	m.StepsLeft = b - 1
	e1 = Fn5801(m, aR, K, aP, aQ)
	a = m.M
	b = m.StepsLeft
	bP = 1
	e2 = m.G1
	if e2 == bP {
		bR = K
		bS = aP
		bT = aQ
		bU = aR
		bV = bP
		goto l
	}
	bQ = e1
	goto bi
bj:
	bW = bQ
	goto k
P:
	m.StepsLeft = b - 1
	ff = Fn1353(m, c, am)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		o = am
		p = J
		q = y
		r = c
		s = i
		t = j
		u = k
		v = l
		w = 4
		goto a
	}
	bX = ff
	goto Q
S:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	bY = y + 4
	if aT != 0 {
		bK = aS
		aJ = aT
		y = bY
		goto I
	}
	bZ = aT
	b0 = bY
	goto T
V:
	b4 = 0
	fj = *(*int32)(unsafe.Add(a, _consts[17]))
	if fj == b4 {
		goto bk
	}
bl:
	z = c + 12
	b6 = b4
	b7 = 0
	L = c + 20
	goto W
bk:
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	fk = *(*int32)(unsafe.Add(a, uint32(an+184)))
	fl = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if fk == fl {
	}
	aU = an + 48
	fm = *(*int32)(unsafe.Add(a, uint32(aU)))
	b5 = fm - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = b5
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b5
	fn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fn == 0 {
		goto bm
	}
bn:
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(an+44))) = 0
	goto bn
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&8192 == 0 {
		goto bo
	}
	fr = base.B2i32(uint32(n) < uint32(int32(uint32(ao)>>15)&127))
	if uint32(n) < uint32(int32(uint32(ao)>>15)&127) {
		ca = z
		cb = fr
		goto m
	}
bp:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
m:
	fs = *(*int32)(unsafe.Add(a, uint32(ca+A)))
	ap = fs
	aV = cb
	goto Z
bo:
	fp = *(*int32)(unsafe.Add(a, uint32(z)))
	if fp <= n {
		goto bp
	}
	fq = *(*int32)(unsafe.Add(a, uint32(L)))
	ca = fq
	cb = ao
	goto m
aa:
	m.StepsLeft = b - 1
	fu = Fn3080(m, ap, l)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = z
		p = ap
		q = A
		r = c
		s = aV
		t = n
		u = L
		v = l
		w = 5
		goto a
	}
	B = fu
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fx&32 != 0 {
		goto bq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	cc = fy
br:
	*(*int32)(unsafe.Add(a, uint32(cc+A))) = B
	aq = base.B2i32(B == 0)
	goto ad
bq:
	cc = z
	goto br
ae:
	if aq != 0 {
		aY = aq
		goto c
	}
	aW = B & 3
	if aW != 0 {
		aY = aW
		goto c
	}
	aX = aW
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2743(m, c, B)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		o = z
		p = B
		q = A
		r = c
		s = aX
		t = n
		u = L
		v = l
		w = 6
		goto a
	}
	goto ah
ai:
	cd = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cd
	fD = *(*int32)(unsafe.Add(a, uint32(cd)))
	b8 = fD
	A = A + 4
	b9 = aY
	n = n + 1
	goto X
}
func Fn3323(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aC, aD, aE, aF, aG, x, aH, aI, aJ, c, y, k, aK, aL, aM int32
	var aN, aO, aP, aQ, e, aR, Z, aS, aT, aU, l, aV, aa, ab, ac, ad int32
	var z, aW, aX, ae, aY, d, aZ, a0, n, a1, af, a2, a3, ag, A, o int32
	var B, a4, ah, ai, C, a5, a6, a7, aj, j, a8, a9, ba, D, bb, ak int32
	var al, p, am, bc, bd, be, E, F, bf, bg, q, bh, bi, bj, G, r int32
	var s, bk, H, bl, bm, bn, bo, bp, an, bq, br, ao, ap, bs, bt, bu int32
	var bv, bw, bx, by, aq, bz, bA, I, ar, J, K, bB, as, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, at, bK, bL, bM, bN, bO, bP, t, bQ, bR, bS int32
	var L, N, u, bT, bU, bV, au, O, P, bW, bX, v, bY, bZ, b0, Q int32
	var R, S, b1, T, b2, b3, b4, b5, b6, av, b7, b8, aw, ax, b9, ca int32
	var cb, cc, cd, ce, cf, ay, cg, ch, U, az, V, W, ci, aA, cj, ck int32
	var cl, cm, cn, co, cp, cq, aB, cr, cs, ct, cu, cv, cw, X, cx, cy int32
	var cz, f, g, h, i, cA, cB, cC, cD, cE, cF, Y, cG, cH, cI int32
	w = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	c = l0
	y = w
	k = w
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	e = w
h:
	aR = m.G1
	Z = 0
	if base.B2i32(aR == Z)|base.B2i32(e == Z) != 0 {
		goto i
	}
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	l = y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	z = l
n:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	d = k
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	n = z
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	C = n
t:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	aj = C
v:
	j = aj
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
	D = j
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	E = D
	F = d
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	q = c
B:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
D:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	G = q
	r = E
	s = F
F:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	t = G
J:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 6) != 0 {
		goto K
	}
L:
	bS = m.G1
	if bS == 0 {
		goto M
	}
	L = t
	N = r
	u = s
N:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 7) != 0 {
		goto O
	}
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	au = L
	O = N
	P = u
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	v = au
T:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
V:
	b0 = m.G1
	if b0 == 0 {
		goto W
	}
	Q = v
	R = O
	S = P
X:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 9) != 0 {
		goto Y
	}
Z:
	cv = m.G1
	if cv == 0 {
		goto aa
	}
	X = Q
ab:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
ad:
	cz = m.G1
	if cz == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aH
	y = aJ
	k = aI
	goto f
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = i
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = h
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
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
	e = aQ
	goto h
i:
	m.StepsLeft = b - 1
	Fn3290(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = c
		g = y
		h = k
		i = 0
		goto a
	}
	goto j
k:
	aU = *(*int32)(unsafe.Add(a, uint32(c+96)))
	l = aU
	goto l
m:
	if l != 0 {
		E = l
		F = k
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aa == 0 {
		goto af
	}
	ad = aa
ag:
	z = ad
	goto n
af:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = base.B2i32(ab < 0)
	if ab < 0 {
		G = c
		r = ac
		s = k
		goto F
	}
	ad = ac
	goto ag
o:
	m.StepsLeft = b - 1
	aX = Fn4922(m)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aY = m.G1
	if aY == ae {
		f = c
		g = z
		h = k
		i = ae
		goto a
	}
	d = aX
	goto p
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = a0
	goto r
s:
	if n != 0 {
		j = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	a2 = base.B2i32(af&16 == 0)
	if af&16 == 0 {
		j = a2
		goto b
	}
	a3 = base.B2i32(d == 0)
	if d == 0 {
		j = a3
		goto b
	}
	ag = d & 3
	if ag != 0 {
		j = ag
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.B2i32(A&31 != 11)
	if A&31 != 11 {
		j = o
		goto b
	}
	if A&2048 != 0 {
		L = c
		N = o
		u = d
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if B == 0 {
		au = c
		O = o
		P = d
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if a4 < 0 {
		Q = c
		R = o
		S = d
		goto X
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B+12))))
	ai = base.B2i32(ah&16 == 0)
	if ah&16 == 0 {
		j = ai
		goto b
	}
	C = ai
	goto t
u:
	m.StepsLeft = b - 1
	a6 = Fn3305(m, d, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = c
		g = C
		h = d
		i = 2
		goto a
	}
	aj = a6
	goto v
w:
	m.StepsLeft = b - 1
	a9 = Fn3308(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		f = c
		g = j
		h = d
		i = 3
		goto a
	}
	D = a9
	goto x
y:
	if !(D < 0) {
		ak = c + 52
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		p = 1
		*(*int32)(unsafe.Add(a, uint32(ak))) = al + p
		am = c + 56
		bc = *(*int32)(unsafe.Add(a, uint32(am)))
		*(*int32)(unsafe.Add(a, uint32(am))) = bc - p
		bd = *(*int32)(unsafe.Add(a, uint32(c+48)))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(al+bd))))
		m.StepsLeft = b
		return be<<(uint(p)%32) | p
	}
	m.StepsLeft = b
	return 2
A:
	bg = *(*int32)(unsafe.Add(a, _consts[68]))
	q = bg
	goto B
C:
	m.StepsLeft = b - 1
	Fn2269(m, q, 16897196, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		f = q
		g = E
		h = F
		i = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = 0
	bl = m.G1
	if bl == 2 {
		goto ah
	}
	ao = H
	ap = H
ai:
	bs = m.G1
	if bs == 2 {
		goto aj
	}
	aq = H
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
	J = ao
	K = ap
am:
	bB = m.G1
	as = 0
	if base.B2i32(bB == as)|base.B2i32(aq == as) != 0 {
		goto an
	}
ao:
	bD = m.G1
	if bD == 0 {
		goto ap
	}
c:
	bN = m.G1
	if bN == 1 {
		f = G
		g = r
		h = s
		i = 5
		goto a
	}
	goto H
ah:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	br = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = br
	ap = bq
	goto ai
aq:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(at))) = K
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = J
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto c
aj:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aq = by
	goto ak
al:
	bA = m.G0
	I = bA - 16
	m.G0 = I
	ar = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ar
	J = ar
	K = I
	goto am
an:
	m.StepsLeft = b - 1
	Fn6360(m, J)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto aq
	}
	goto ao
ap:
	m.G0 = K + 16
	goto c
I:
	bP = *(*int32)(unsafe.Add(a, _consts[68]))
	t = bP
	goto J
K:
	m.StepsLeft = b - 1
	Fn2269(m, t, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		f = t
		g = r
		h = s
		i = 6
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn2379(m, u)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		f = L
		g = N
		h = u
		i = 7
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bX = *(*int32)(unsafe.Add(a, _consts[68]))
	v = bX
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, v, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = v
		g = O
		h = P
		i = 8
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	T = 0
	b2 = m.G1
	if b2 == 2 {
		goto ar
	}
	aw = T
	ax = T
as:
	b9 = m.G1
	if b9 == 2 {
		goto at
	}
	ay = T
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
	V = aw
	W = ax
aw:
	ci = m.G1
	aA = 0
	if base.B2i32(ci == aA)|base.B2i32(ay == aA) != 0 {
		goto ax
	}
ay:
	ck = m.G1
	if ck == 0 {
		goto az
	}
d:
	cu = m.G1
	if cu == 1 {
		f = Q
		g = R
		h = S
		i = 9
		goto a
	}
	goto Z
ar:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(av)))
	b8 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = b8
	ax = b7
	goto as
aA:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = W
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = V
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	goto d
at:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ay = cf
	goto au
av:
	ch = m.G0
	U = ch - 16
	m.G0 = U
	az = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	V = az
	W = U
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6360(m, V)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aA
	}
	goto ay
az:
	m.G0 = W + 16
	goto d
aa:
	cw = *(*int32)(unsafe.Add(a, _consts[68]))
	X = cw
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2269(m, X, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		f = X
		g = R
		h = S
		i = 10
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, F, R, c, S, aO, aP, aQ, T, aR, U, bO, bP, bQ, bR, bS int32
	var bT, bU, g, bV, bW, aS, aT, bX, aU, bY, am, w, d, an, bZ, aV int32
	var b0, b1, ao, b2, aW, aX, A, i, b3, b4, j, b5, aY, aZ, a0, B int32
	var ap, b6, V, a1, a2, G, W, b7, b8, a3, b9, aq, ca, x, X, Y int32
	var cb, cc, cd, ce, cf, cg, Z, aa, ab, ch, ci, cj, a4, H, a5, k int32
	var l, ck, cl, a6, cm, a7, a8, ar, C, cn, co, cp, cq, a9, cr, as int32
	var cs, ct, cu, I, cv, ba, cw, D, ac, ad, E, cx, cy, bb, at, bc int32
	var cz, cA, ae, J, cB, af, cC, cD, cE, cF, cG, n, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, au, av, aw, ax, ay, bd, be, bf, cP, cQ, cR, cS int32
	var cT, cU, cV, bg, cW, cX, az, aA, cY, cZ, bh, ag, aB, aC, aD, c0 int32
	var bi, c1, c2, bj, c3, c4, c5, c6, c7, c8, c9, o, da, db, dc, bk int32
	var dd, ah, de, aE, bl, bm, bn, df, aF, aG, bo, bp, bq, K, L, y int32
	var N, O, P, dg, ai, dh, di, dj, dk, dl, aj, dm, dn, do, dp, aH int32
	var br, bs, bt, dq, dr, ds, dt, du, dv, dw, bu, dx, dy, aI, Q, dz int32
	var z, dA, dB, dC, dD, dE, dF, bv, dG, dH, aJ, dI, bw, dJ, aK, dK int32
	var ak, aL, aM, aN, dL, bx, by, dM, dN, dO, dP, dQ, dR, dS, dT, al int32
	var dU, dV, dW, dX, dY, p, q, r, s, t, u, v, dZ, d0, d1, d2 int32
	var d3, d4, f, d5, d6, d7 int32
	h = 0
	bz = m.G1
	if bz == 2 {
		goto h
	}
	F = l0
	R = l1
	c = l2
	S = h
	aO = h
	aP = h
	aQ = h
	T = h
	aR = h
	U = h
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	g = h
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	am = aO
	w = aP
	d = aQ
	an = aR
m:
	bZ = m.G1
	aV = 0
	if base.B2i32(bZ == aV)|base.B2i32(g == aV) != 0 {
		goto n
	}
	ao = am
o:
	b2 = m.G1
	if b2|ao == 0 {
		goto p
	}
	aW = S
	aX = ao
	A = T
	i = U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	B = aW
	ap = aX
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	G = ap
	W = A
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	aq = B
w:
	ca = m.G1
	if ca == 0 {
		H = aq
		a5 = G
		k = W
		l = i
		goto x
	}
	x = aq
	X = G
	Y = W
e:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	Z = X
	aa = Y
	ab = i
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	a4 = x
D:
	H = a4
	a5 = Z
	k = aa
	l = ab
x:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	ar = H
	C = a5
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	cp = m.G1
	if cp == 0 {
		goto I
	}
	as = ar
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
	I = as
L:
	cv = m.G1
	if I != 0 {
		goto M
	}
	ba = 1
N:
	if ba == 0 {
		aW = I
		aX = C
		A = k
		i = l
		goto q
	}
	cw = m.G1
	if cw == 0 {
		K = c
		L = I
		y = C
		N = d
		O = k
		P = l
		goto b
	}
	D = I
	ac = C
	ad = k
	E = l
c:
	cx = m.G1
	if cx == 0 {
		goto O
	}
	ae = ac
	J = ad
P:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 6) != 0 {
		goto Q
	}
	ah = D
R:
	de = m.G1
	if base.B2i32(de == 0)&base.B2i32(ah == 2) != 0 {
		K = c
		L = ah
		y = ae
		N = d
		O = J
		P = E
		goto b
	}
	aE = ah
	bl = ae
	bm = J
	bn = E
S:
	df = m.G1
	if df == 0 {
		goto T
	}
	bo = c
	bp = bl
	bq = d
U:
	K = bo
	L = aE
	y = bp
	N = bq
	O = bm
	P = bn
b:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 7) != 0 {
		goto V
	}
W:
	dY = m.G1
	if dY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 40
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = bE
	R = bN
	c = bF
	S = bH
	aO = bG
	aP = bI
	aQ = bJ
	T = bK
	aR = bL
	U = bM
	goto i
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = v
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 40
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto k
l:
	bW = m.G0
	aS = bW - 16
	m.G0 = aS
	aT = c + 20
	bX = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bX + 12
	bY = *(*int32)(unsafe.Add(a, uint32(aU)))
	am = aU
	w = aS
	d = aT
	an = bY
	goto m
n:
	m.StepsLeft = b - 1
	b0 = Fn3367(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		p = c
		q = S
		r = am
		s = d
		t = T
		u = U
		v = 0
		goto a
	}
	ao = b0
	goto o
p:
	K = c
	L = S
	y = 2
	N = d
	O = T
	P = U
	goto b
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	b5 = base.B2i32(j == 0)
	if j == 0 {
		D = j
		ac = b5
		ad = A
		E = i
		goto c
	}
	aY = j & 3
	if aY != 0 {
		D = j
		ac = aY
		ad = A
		E = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = base.B2i32(aZ&31 != 11)
	if aZ&31 != 11 {
		D = j
		ac = a0
		ad = A
		E = i
		goto c
	}
	B = j
	ap = a0
	goto s
t:
	if F != 0 {
		x = B
		X = ap
		Y = A
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	a1 = *(*int32)(unsafe.Add(a, _consts[70]))
	a2 = base.B2i32(V != a1)
	if V != a1 {
		x = B
		X = V
		Y = a2
		goto e
	}
	G = V
	W = a2
	goto u
v:
	m.StepsLeft = b - 1
	b8 = Fn3315(m, G, -1, 0, B)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	b9 = m.G1
	if b9 == a3 {
		p = c
		q = B
		r = G
		s = d
		t = W
		u = i
		v = a3
		goto a
	}
	aq = b8
	goto w
y:
	m.StepsLeft = b - 1
	Fn3529(m, F, R, w, x)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = c
		q = x
		r = X
		s = d
		t = Y
		u = i
		v = 2
		goto a
	}
	goto z
A:
	ce = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	Z = cg & 1
	aa = cf
	ab = ce
	goto B
C:
	m.StepsLeft = b - 1
	ci = Fn3315(m, ab, aa, Z, x)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		p = c
		q = x
		r = Z
		s = d
		t = aa
		u = ab
		v = 3
		goto a
	}
	a4 = ci
	goto D
E:
	cl = base.B2i32(H != 2)
	if H != 2 {
		aE = H
		bl = cl
		bm = k
		bn = l
		goto S
	}
	a6 = 2
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cm+41))))
	a8 = base.B2i32(a7 == 255)
	if a7 == 255 {
		K = c
		L = a8
		y = a6
		N = d
		O = k
		P = l
		goto b
	}
	ar = a8
	C = a6
	goto F
G:
	m.StepsLeft = b - 1
	Fn3370(m, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		p = c
		q = ar
		r = C
		s = d
		t = k
		u = l
		v = 4
		goto a
	}
	goto H
I:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = cq + 41
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cr)
	as = a9
	goto J
K:
	m.StepsLeft = b - 1
	ct = Fn3367(m, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		p = c
		q = as
		r = C
		s = d
		t = k
		u = l
		v = 5
		goto a
	}
	I = ct
	goto L
M:
	ba = cv
	goto N
O:
	cy = m.G0
	bb = 16
	at = cy - bb
	m.G0 = at
	bc = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bc
	cz = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	m.StepsLeft = b - 1
	cA = Fn6861(m, cz)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + bb
	ae = 2
	J = base.B2i32(cA != 0)
	goto P
Q:
	af = 0
	cC = m.G1
	if cC == 2 {
		goto Y
	}
	au = D
	av = 3137
	aw = F
	ax = R
	ay = J
	bd = af
	be = af
	bf = af
Z:
	cP = m.G1
	if cP == 2 {
		goto aa
	}
	bg = af
ab:
	cW = m.G1
	if cW == 0 {
		goto ac
	}
	ag = ay
	aB = bd
	aC = be
	aD = bf
ad:
	c0 = m.G1
	bi = 0
	if base.B2i32(c0 == bi)|base.B2i32(bg == bi) != 0 {
		goto ae
	}
	bj = ag
af:
	c3 = m.G1
	if c3 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dd = m.G1
	if dd == 1 {
		p = c
		q = D
		r = ae
		s = d
		t = J
		u = E
		v = 6
		goto a
	}
	ah = bk
	goto R
Y:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 32
	cG = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+28))
	au = cH
	av = cI
	aw = cJ
	ax = cK
	ay = cL
	bd = cO
	be = cM
	bf = cN
	goto Z
ah:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aB
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 32
	bk = 0
	goto f
aa:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bg = cV
	goto ab
ac:
	cX = m.G0
	az = cX - 16
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	cY = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	if ay != 0 {
		goto ai
	}
	bh = 0
aj:
	ag = bh
	aB = cZ
	aC = az
	aD = aA
	goto ad
ai:
	bh = 3
	goto aj
ae:
	m.StepsLeft = b - 1
	c1 = Fn7042(m, aD, au, av, aw, ax, ag, aB)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto ah
	}
	bj = c1
	goto af
ag:
	m.G0 = aC + 16
	bk = bj
	goto f
T:
	aF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aG = an + 1
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = aG
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = aG
	bo = aG
	bp = aE
	bq = aF
	goto U
V:
	ai = 0
	dh = m.G1
	if dh == 2 {
		goto ak
	}
	aH = y
	br = ai
	bs = ai
	bt = ai
al:
	dq = m.G1
	if dq == 2 {
		goto am
	}
	bu = ai
an:
	dx = m.G1
	if dx == 0 {
		goto ao
	}
	aL = br
	aM = bs
	aN = bt
ap:
	dL = m.G1
	bx = 0
	if base.B2i32(dL == bx)|base.B2i32(bu == bx) != 0 {
		goto aq
	}
ar:
	dN = m.G1
	if dN == 0 {
		goto as
	}
g:
	dX = m.G1
	if dX == 1 {
		p = K
		q = L
		r = y
		s = N
		t = O
		u = P
		v = 7
		goto a
	}
	goto W
ak:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aj)))
	dn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aH = dm
	br = dn
	bs = dp
	bt = do
	goto al
at:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = by
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aH
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aM
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	goto g
am:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bu = dw
	goto an
ao:
	dy = m.G0
	aI = dy - 16
	m.G0 = aI
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = Q
	dz = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	z = dz
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	if dA != 0 {
		goto av
	}
aw:
	dC = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD&2147418113 == 1717960705 {
		goto ax
	}
	bv = z + 28
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	dH = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(bv) < uint32(dG+dH<<2) {
		z = bv
		goto au
	}
	ak = 0
d:
	aL = ak
	aM = Q
	aN = aI
	goto ap
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dI&2 != 0 {
		ak = aJ
		goto d
	}
	bw = aJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bw-4)))
	aK = dJ & -4
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dK&2 == 0 {
		bw = aK
		goto az
	}
	ak = aK
	goto d
av:
	dB = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dB != 0 {
		goto ay
	}
	goto aw
ax:
	dE = *(*int32)(unsafe.Add(a, uint32(z+8)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	ak = dF
	goto d
aq:
	by = 0
	m.StepsLeft = b - 1
	Fn6927(m, aM, aL, by, aH)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto at
	}
	goto ar
as:
	m.G0 = aN + 16
	goto g
X:
	m.G0 = w + 16
	m.StepsLeft = b
	return y
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, N, O, u, aY, P, ae, aZ, a0, Q, a1, R, cg, ch, ci int32
	var cj, ck, cl, cm, f, cn, co, a2, a3, cp, a4, cq, S, v, B, af int32
	var cr, a5, w, cs, ct, cu, cv, cw, C, cx, cy, cz, cA, cB, a6, a7 int32
	var a8, ag, T, cC, cD, cE, cF, cG, cH, cI, U, cJ, cK, a9, cL, cM int32
	var D, V, W, cN, ba, cO, bb, cP, cQ, ah, cR, X, cS, bc, Y, cT int32
	var cU, bd, cV, E, cW, be, bf, ai, aj, cX, cY, cZ, bg, c0, bh, c1 int32
	var ak, al, am, an, c2, c3, c4, c5, c6, c7, F, c8, c9, da, bi, db int32
	var c, dc, dd, bj, de, ao, df, ap, dg, h, bk, bl, Z, dh, di, bm int32
	var q, aq, dj, bn, dk, dl, G, dm, bo, dn, do, dp, ar, dq, H, dr int32
	var ds, bp, as, bq, dt, du, I, dv, aa, dw, dx, dy, dz, dA, r, dB int32
	var dC, dD, dE, dF, dG, dH, dI, at, au, av, aw, ax, br, bs, bt, dJ int32
	var dK, dL, dM, dN, dO, dP, bu, dQ, dR, ay, az, dS, dT, bv, ab, aA int32
	var aB, aC, dU, bw, dV, dW, bx, dX, dY, dZ, d0, d1, d2, d3, s, d4 int32
	var d5, d6, by, d7, aD, d8, x, J, K, d9, ea, eb, ec, ed, aE, ee int32
	var ef, ac, bz, aF, eg, eh, bA, ei, aG, ej, L, ek, el, em, en, eo int32
	var y, ep, eq, er, es, et, eu, t, ad, bB, bC, aH, aI, ev, ew, ex int32
	var ey, ez, eA, eB, aJ, eC, bD, bE, aK, z, eD, bF, eE, eF, i, eG int32
	var aL, bG, eH, bH, aM, aN, aO, eI, bI, eJ, bJ, eK, eL, bK, bL, aP int32
	var aQ, aR, aS, eM, bM, eN, eO, eP, bN, bO, bP, bQ, bR, eQ, eR, eS int32
	var eT, eU, eV, A, eW, eX, eY, bS, eZ, bT, e0, bU, bV, bW, e1, bX int32
	var aT, bY, aU, aV, aW, e2, e3, e4, aX, e5, bZ, e6, e7, e8, j, k int32
	var l, n, o, p, e9, fa, fb, fc, fd, fe, e, ff, fg, fh int32
	g = 0
	b0 = m.G1
	if b0 == 2 {
		goto i
	}
	N = l0
	O = l1
	u = l2
	aY = g
	P = g
	ae = g
	aZ = g
	a0 = g
	Q = g
	a1 = g
	R = g
j:
	cg = m.G1
	if cg == 2 {
		goto k
	}
	f = g
l:
	cn = m.G1
	if cn == 0 {
		goto m
	}
	S = aY
	v = aZ
	B = a0
	af = a1
n:
	cr = m.G1
	a5 = 0
	if base.B2i32(cr == a5)|base.B2i32(f == a5) != 0 {
		goto o
	}
	c = ae
p:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	ao = S
r:
	df = m.G1
	if df != 0 {
		goto s
	}
	ap = base.B2i32(ao == 0)
t:
	dg = m.G1
	if dg == 0 {
		goto u
	}
	h = R
v:
	bk = ap
	bl = P
	Z = Q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = m.G1
	if dh == 0 {
		goto x
	}
	q = bk
	aq = bl
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	G = aq
A:
	dm = m.G1
	if G != 0 {
		goto B
	}
	bo = 1
C:
	if bo != 0 {
		goto D
	}
	H = G
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	I = Z
G:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	aD = q
I:
	d8 = m.G1
	if d8 == 0 {
		ac = aD
		bz = H
		aF = I
		goto J
	}
	x = aD
	J = H
	K = I
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	aE = x
O:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
Q:
	ac = aE
	bz = J
	aF = K
J:
	eg = m.G1
	if eg == 0 {
		goto R
	}
	aG = bz
S:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 7) != 0 {
		goto T
	}
	bT = ac
U:
	e0 = m.G1
	if e0 == 0 {
		goto V
	}
	aU = bT
	aV = aG
	aW = aF
W:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
	aX = aU
Y:
	e5 = m.G1
	if aX != 0 {
		goto Z
	}
	bZ = 1
aa:
	if bZ == 0 {
		bk = aX
		bl = aV
		Z = aW
		goto w
	}
ab:
	e6 = m.G1
	if e6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 44
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = b5
	O = cf
	u = b6
	aY = b7
	P = b8
	ae = ca
	aZ = b9
	a0 = cb
	Q = cc
	a1 = cd
	R = ce
	goto j
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = p
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 44
	m.StepsLeft = b
	return 0
k:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	f = cm
	goto l
m:
	co = m.G0
	a2 = co - 16
	m.G0 = a2
	a3 = u + 20
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cp + 12
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = a4
	v = a3
	B = a2
	af = cq
	goto n
o:
	w = 0
	cs = m.G1
	if cs == 2 {
		goto ad
	}
	a6 = w
	a7 = w
	a8 = w
	ag = w
	T = w
ae:
	cC = m.G1
	if cC == 2 {
		goto af
	}
	U = w
ag:
	cJ = m.G1
	if cJ == 0 {
		goto ah
	}
	D = a6
	V = a7
	W = a8
ai:
	cN = m.G1
	if V != 0 {
		goto aj
	}
	ba = 1
ak:
	if ba != 0 {
		goto al
	}
	X = D
am:
	cS = m.G1
	if cS == 0 {
		goto an
	}
	Y = V
ao:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(U == 1) != 0 {
		goto ap
	}
	E = X
aq:
	cW = m.G1
	if cW == 0 {
		goto ar
	}
	ai = Y
	aj = T
as:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(U == 2) != 0 {
		goto at
	}
	bg = ag
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
aw:
	bh = E
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	db = m.G1
	if db == 1 {
		j = S
		k = P
		l = ae
		n = Q
		o = R
		p = 0
		goto a
	}
	c = bi
	goto p
ad:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	a6 = cx
	a7 = cy
	a8 = cz
	ag = cB
	T = cA
	goto ae
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = an
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ag
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	bi = 0
	goto c
af:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	U = cI
	goto ag
ah:
	cK = m.G0
	a9 = cK - 16
	m.G0 = a9
	cL = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	cM = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	D = cL
	V = base.B2i32(cM == 0)
	W = a9
	goto ai
aj:
	ba = cN
	goto ak
al:
	cO = m.G1
	bb = 0
	if base.B2i32(cO == bb)|base.B2i32(U == bb) != 0 {
		goto az
	}
	ah = D
aA:
	cR = m.G1
	if cR == 0 {
		bh = ah
		goto ax
	}
	X = ah
	goto am
az:
	m.StepsLeft = b - 1
	cP = Fn2739(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		ak = D
		al = V
		am = T
		an = 0
		goto b
	}
	ah = cP
	goto aA
an:
	bc = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bc
	Y = bc
	goto ao
ap:
	m.StepsLeft = b - 1
	cU = Fn2738(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cV = m.G1
	if cV == bd {
		ak = X
		al = Y
		am = T
		an = bd
		goto b
	}
	E = cU
	goto aq
ar:
	be = E + 20
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = E + 12
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	ai = be
	aj = bf
	goto as
at:
	m.StepsLeft = b - 1
	cY = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ak = E
		al = ai
		am = aj
		an = 2
		goto b
	}
	bg = cY
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg
	goto aw
ay:
	m.G0 = W + 16
	bi = bh
	goto c
q:
	m.StepsLeft = b - 1
	dd = Fn3367(m, u)
	a = m.M
	b = m.StepsLeft
	bj = 1
	de = m.G1
	if de == bj {
		j = S
		k = P
		l = c
		n = Q
		o = R
		p = bj
		goto a
	}
	ao = dd
	goto r
s:
	ap = ao
	goto t
u:
	if ap != 0 {
		goto ab
	}
	h = c + 12
	goto v
x:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(di+4)))
	q = bm
	aq = base.B2i32(bm == 0)
	goto y
z:
	if aq != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	dk = base.B2i32(bn&31 == 11)
	if bn&31 == 11 {
		x = q
		J = dk
		K = Z
		goto K
	}
d:
	dl = *(*int32)(unsafe.Add(a, _consts[71]))
	G = dl
	goto A
B:
	bo = dm
	goto C
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto aB
	}
	ar = G
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
aE:
	H = ar
	goto E
aB:
	m.StepsLeft = b - 1
	do = Fn6212(m, 16803158, 9)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = q
		k = G
		l = c
		n = Z
		o = h
		p = 2
		goto a
	}
	ar = do
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[71])) = ar
	goto aE
F:
	ds = m.G0
	bp = 16
	as = ds - bp
	m.G0 = as
	bq = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bq
	dt = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	du = Fn6861(m, dt)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + bp
	I = base.B2i32(du != 0)
	goto G
H:
	aa = 0
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	at = q
	au = H
	av = N
	aw = O
	ax = I
	br = aa
	bs = aa
	bt = aa
aG:
	dJ = m.G1
	if dJ == 2 {
		goto aH
	}
	bu = aa
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	ab = ax
	aA = br
	aB = bs
	aC = bt
aK:
	dU = m.G1
	bw = 0
	if base.B2i32(dU == bw)|base.B2i32(bu == bw) != 0 {
		goto aL
	}
	bx = ab
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d7 = m.G1
	if d7 == 1 {
		j = q
		k = H
		l = c
		n = I
		o = h
		p = 3
		goto a
	}
	aD = by
	goto I
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 32
	dA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+28))
	at = dB
	au = dC
	av = dD
	aw = dE
	ax = dF
	br = dI
	bs = dG
	bt = dH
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
	s = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 32
	by = 0
	goto e
aH:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bu = dP
	goto aI
aJ:
	dR = m.G0
	ay = dR - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	dS = *(*int32)(unsafe.Add(a, uint32(az+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	if ax != 0 {
		goto aP
	}
	bv = 0
aQ:
	ab = bv
	aA = dT
	aB = ay
	aC = az
	goto aK
aP:
	bv = 3
	goto aQ
aL:
	m.StepsLeft = b - 1
	dV = Fn7042(m, aC, at, au, av, aw, ab, aA)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aO
	}
	bx = dV
	goto aM
aN:
	m.G0 = aB + 16
	by = bx
	goto e
L:
	m.StepsLeft = b - 1
	Fn3529(m, N, O, B, x)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		j = x
		k = J
		l = c
		n = K
		o = h
		p = 4
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	ec = Fn3537(m, B, x)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = x
		k = J
		l = c
		n = K
		o = h
		p = 5
		goto a
	}
	aE = ec
	goto O
P:
	m.StepsLeft = b - 1
	Fn3370(m, u)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		j = aE
		k = J
		l = c
		n = K
		o = h
		p = 6
		goto a
	}
	goto Q
R:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = eh + 41
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(ei)
	aG = bA
	goto S
T:
	L = 0
	ek = m.G1
	if ek == 2 {
		goto aR
	}
	t = c
	ad = ac
	bB = L
	bC = L
	aH = L
	aI = L
aS:
	ev = m.G1
	if ev == 2 {
		goto aT
	}
	aJ = L
aU:
	eC = m.G1
	if eC == 0 {
		goto aV
	}
	aK = bB
	z = bC
aW:
	eD = m.G1
	bF = 0
	if base.B2i32(eD == bF)|base.B2i32(aJ == bF) != 0 {
		goto aX
	}
	i = ad
aY:
	eG = m.G1
	if eG == 0 {
		goto aZ
	}
	aM = aK
	aN = aH
	aO = aI
a0:
	eI = m.G1
	if eI == 0 {
		goto a1
	}
	aP = i
	aQ = aM
	aR = aN
	aS = aO
a2:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(aJ == 1) != 0 {
		goto a3
	}
a4:
	eO = m.G1
	if eO == 0 {
		goto a5
	}
f:
	eP = m.G1
	if eP == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eZ = m.G1
	if eZ == 1 {
		j = ac
		k = aG
		l = c
		n = aF
		o = h
		p = 7
		goto a
	}
	bT = bS
	goto U
aR:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	er = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	et = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = ep
	ad = eu
	bB = eq
	bC = er
	aH = es
	aI = et
	goto aS
h:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bR
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bQ
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	bS = 0
	goto g
aT:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aJ = eB
	goto aU
aV:
	bD = m.G0
	bE = bD - 16
	m.G0 = bE
	aK = bD
	z = bE
	goto aW
aX:
	m.StepsLeft = b - 1
	eE = Fn4368(m, ad, 7, 16780906, 3361)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bN = ad
		bO = aK
		bP = aH
		bQ = aI
		bR = 0
		goto h
	}
	i = eE
	goto aY
aZ:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = aL & 8192
	if bG != 0 {
		goto a7
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bH = eH
a8:
	aM = base.B2i32(bH <= 0)
	aN = aL
	aO = bG
	goto a0
a7:
	bH = int32(uint32(aL)>>15) & 127
	goto a8
a1:
	if aM != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI&8192 != 0 {
		goto a9
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bJ = eJ
ba:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	if aO != 0 {
		goto bb
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i+20)))
	eL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bK = eK
	bL = eL
bc:
	aP = base.B2i32(t == i)
	aQ = bJ
	aR = bL
	aS = bK
	goto a2
a9:
	bJ = int32(uint32(bI)>>15) & 127
	goto ba
bb:
	bK = i + 12
	bL = int32(uint32(aN)>>15) & 127
	goto bc
a3:
	m.StepsLeft = b - 1
	Fn1405(m, t, aQ, 0, aS, aR, aP)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eN = m.G1
	if eN == bM {
		bN = aP
		bO = aQ
		bP = aR
		bQ = aS
		bR = bM
		goto h
	}
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	goto f
a6:
	m.G0 = z + 16
	bS = t
	goto g
V:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = bU + 12
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW&8192 != 0 {
		goto bd
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = e1
be:
	aT = bX + af
	*(*int32)(unsafe.Add(a, uint32(bV))) = aT
	bY = bU + 8
	*(*int32)(unsafe.Add(a, uint32(bY))) = aT
	aU = aT
	aV = bY
	aW = bV
	goto W
bd:
	bX = int32(uint32(bW)>>15) & 127
	goto be
X:
	m.StepsLeft = b - 1
	e3 = Fn3367(m, u)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = aU
		k = aV
		l = c
		n = aW
		o = h
		p = 8
		goto a
	}
	aX = e3
	goto Y
Z:
	bZ = e5
	goto aa
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e7+40))) = uint8(e8)
	m.G0 = B + 16
	m.StepsLeft = b
	return c
}
func Fn3527(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bM, bN, bO, bP, bQ, q, bR, bS, bT, bU, bV, bW, c, aU, aV int32
	var ap, aW, aq, bX, bY, bZ, b0, b1, b2, b3, e, b4, b5, aX, aY, b6 int32
	var J, r, l, b7, K, L, ar, aZ, a0, as, N, B, b8, a1, b9, ca int32
	var s, cb, cc, O, a2, cd, ce, a3, at, a4, cf, cg, P, Q, R, ch int32
	var C, ci, cj, ck, cl, cm, t, cn, co, cp, cq, cr, cs, S, T, U int32
	var a5, au, a6, ct, cu, cv, cw, cx, cy, cz, av, cA, cB, a7, V, W int32
	var cC, a8, cD, cE, D, cF, cG, a9, ba, cH, cI, bb, cJ, X, cK, bc int32
	var cL, bd, cM, be, cN, bf, aw, cO, bg, bh, cP, cQ, cR, cS, cT, cU int32
	var u, cV, cW, cX, bi, bj, cY, bk, cZ, v, w, d, c0, c1, Y, c2 int32
	var Z, aa, ax, bl, bm, x, ay, E, c3, c4, c5, F, c6, ab, c7, c8 int32
	var bn, az, bo, c9, da, ac, ad, ae, db, G, dc, dd, de, df, dg, y int32
	var dh, di, dj, dk, dl, dm, af, ag, ah, bp, aA, bq, dn, do, dp, dq int32
	var dr, ds, dt, aB, du, dv, br, bs, ai, dw, bt, dx, dy, H, dz, dA int32
	var bu, bv, dB, dC, bw, dD, aj, dE, dF, dG, dH, bx, dI, dJ, by, bz int32
	var dK, dL, dM, dN, dO, dP, z, dQ, dR, dS, dT, dU, n, I, o, dV int32
	var aC, bA, aD, aE, aF, aG, dW, dX, ak, dY, dZ, d0, bB, aH, aI, aJ int32
	var aK, d1, d2, al, d3, d4, d5, aL, aM, am, aN, aO, d6, d7, an, d8 int32
	var d9, ea, eb, ec, ed, bC, ee, ef, ao, aP, eg, eh, ei, ej, ek, el int32
	var em, aQ, en, bD, eo, ep, aR, eq, bE, er, es, bF, bG, et, eu, ev int32
	var ew, ex, ey, bH, ez, eA, eB, eC, eD, aS, bI, bJ, bK, bL, eE, eF int32
	var aT, eG, eH, eI, f, g, h, i, j, k, eJ, eK, eL, eM, eN, eO int32
	var A, eP, eQ, eR int32
	p = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	c = l0
	aU = p
	aV = p
	ap = p
	aW = p
	aq = p
l:
	bX = m.G1
	if bX == 2 {
		goto m
	}
	e = p
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	J = aU
	r = aV
	l = aW
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	as = J
	N = ap
	B = aq
r:
	b8 = m.G1
	a1 = 0
	if base.B2i32(b8 == a1)|base.B2i32(e == a1) != 0 {
		goto s
	}
	s = as
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	P = s
	Q = N
	R = B
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	bk = Q
x:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
z:
	v = P
	w = bk
	d = R
b:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	Y = r
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	x = v
	ay = Y
	E = w
D:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	F = ay
F:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	ac = x
	ad = F
	ae = E
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
J:
	dU = m.G1
	if dU == 0 {
		goto K
	}
L:
	n = ac
	I = ad
	o = ae
c:
	dV = m.G1
	if dV == 0 {
		goto M
	}
	aD = n
	aE = I
	aF = o
	aG = d
N:
	dW = m.G1
	if dW == 0 {
		goto O
	}
	ak = c
P:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	d0 = m.G1
	if d0 == 0 {
		goto S
	}
	bB = ak
	aH = aD
	aI = aE
	aJ = aF
	aK = aG
T:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	al = bB
V:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
	aL = al
	aM = aH
	am = aI
	aN = aJ
	aO = aK
Z:
	d6 = m.G1
	if d6 == 0 {
		goto aa
	}
	an = aL
ab:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	eD = m.G1
	if eD == 0 {
		goto ae
	}
	aS = an
	bI = aM
	bJ = am
	bK = aN
	bL = aO
af:
	eE = m.G1
	if eE == 0 {
		goto ag
	}
	aT = aS
ah:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
aj:
	eI = m.G1
	if eI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = bR
	aU = bV
	aV = bW
	ap = bS
	aW = bT
	aq = bU
	goto l
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = k
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	m.StepsLeft = b
	return 0
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	e = b3
	goto n
o:
	b5 = m.G0
	aX = b5 - 16
	m.G0 = aX
	aY = c + 40
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	J = base.B2i32(b6&1 == 0)
	r = aY
	l = aX
	goto p
q:
	if J != 0 {
		v = J
		w = ap
		d = aq
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ar = base.B2i32(L == 0)
	if L == 0 {
		aD = L
		aE = r
		aF = K
		aG = ar
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L+8)))
	a0 = base.B2i32(aZ < 0)
	if aZ < 0 {
		v = a0
		w = K
		d = ar
		goto b
	}
	as = a0
	N = K
	B = ar
	goto r
s:
	m.StepsLeft = b - 1
	b9 = Fn3331(m, N)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		f = c
		g = as
		h = r
		i = N
		j = B
		k = 0
		goto a
	}
	s = b9
	goto t
u:
	cc = base.B2i32(s == 0)
	if s == 0 {
		v = s
		w = cc
		d = B
		goto b
	}
	O = s + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	cd = base.B2i32(a2 == 0)
	if a2 == 0 {
		v = O
		w = cd
		d = B
		goto b
	}
	ce = m.G0
	a3 = 16
	at = ce - a3
	m.G0 = at
	a4 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a4
	cf = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	*(*int32)(unsafe.Add(a, uint32(cf+144))) = 2
	m.G0 = at + a3
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	P = O
	Q = cg
	R = l + 8
	goto v
w:
	C = 0
	ci = m.G1
	if ci == 2 {
		goto al
	}
	S = Q
	T = R
	U = C
	a5 = C
	au = C
	a6 = C
am:
	ct = m.G1
	if ct == 2 {
		goto an
	}
	av = C
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	V = a5
	W = a6
aq:
	cC = m.G1
	a8 = 0
	if base.B2i32(cC == a8)|base.B2i32(av == a8) != 0 {
		goto ar
	}
	D = U
as:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto at
	}
	a9 = base.B2i32(D == 2)
au:
	if a9 != 0 {
		goto av
	}
	ba = 1
aw:
	if ba == 0 {
		aw = V
		goto e
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(av == 1) != 0 {
		goto ax
	}
	X = au
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
	bf = V
aA:
	aw = bf
e:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = 1
	cY = m.G1
	if cY == bj {
		f = c
		g = P
		h = r
		i = Q
		j = R
		k = bj
		goto a
	}
	bk = bi
	goto x
al:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 24
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	co = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = cn
	T = cs
	U = co
	a5 = cp
	au = cr
	a6 = cq
	goto am
g:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bh
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = au
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	bi = 0
	goto f
an:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	av = cz
	goto ao
ap:
	cB = m.G0
	a7 = cB - 16
	m.G0 = a7
	V = 0
	W = a7
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn4808(m, S, U)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		bg = U
		bh = 0
		goto g
	}
	D = cD
	goto as
at:
	a9 = S
	goto au
av:
	ba = cF
	goto aw
ax:
	m.StepsLeft = b - 1
	cI = Fn2297(m, D, 17995564)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cJ = m.G1
	if cJ == bb {
		bg = D
		bh = bb
		goto g
	}
	X = cI
	goto ay
az:
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if T != 0 {
		goto aC
	}
aD:
	bd = -1
	if bc == bd {
		goto aE
	}
	be = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = be
	cN = *(*int32)(unsafe.Add(a, uint32(be+28)))
	*(*int32)(unsafe.Add(a, uint32(cN+144))) = D
	bf = bc
	goto aA
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	goto aD
aE:
	cM = *(*int32)(unsafe.Add(a, uint32(X+8)))
	*(*int32)(unsafe.Add(a, _consts[64])) = cM
	aw = bd
	goto e
aB:
	m.G0 = W + 16
	bi = aw
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto z
A:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = base.B2i32(c1&2 == 0)
	goto B
C:
	if Y != 0 {
		n = v
		I = Y
		o = w
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	ax = base.B2i32(aa == 0)
	if aa == 0 {
		bB = c
		aH = Z
		aI = aa
		aJ = ax
		aK = d
		goto T
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	bm = base.B2i32(bl < 0)
	if bl < 0 {
		n = Z
		I = bm
		o = ax
		goto c
	}
	x = Z
	ay = bm
	E = ax
	goto D
E:
	m.StepsLeft = b - 1
	c4 = Fn3331(m, x)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = c
		g = x
		h = ay
		i = E
		j = d
		k = 2
		goto a
	}
	F = c4
	goto F
G:
	if F == 0 {
		n = x
		I = F
		o = E
		goto c
	}
	ab = F + 16
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c7 == 0 {
		n = x
		I = ab
		o = E
		goto c
	}
	c8 = m.G0
	bn = 16
	az = c8 - bn
	m.G0 = az
	bo = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bo
	c9 = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	*(*int32)(unsafe.Add(a, uint32(c9+144))) = 2
	m.G0 = az + bn
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = da
	ad = ab
	ae = l + 12
	goto H
I:
	G = 0
	dc = m.G1
	if dc == 2 {
		goto aF
	}
	af = ac
	ag = ae
	ah = G
	bp = G
	aA = G
	bq = G
aG:
	dn = m.G1
	if dn == 2 {
		goto aH
	}
	aB = G
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
	bs = bp
	ai = bq
aK:
	dw = m.G1
	bt = 0
	if base.B2i32(dw == bt)|base.B2i32(aB == bt) != 0 {
		goto aL
	}
	H = ah
aM:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto aN
	}
	bu = base.B2i32(H == 2)
aO:
	if bu != 0 {
		goto aP
	}
	bv = 1
aQ:
	if bv == 0 {
		goto d
	}
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aB == 1) != 0 {
		goto aR
	}
	aj = aA
aS:
	dE = m.G1
	if dE == 0 {
		goto aT
	}
d:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dT = m.G1
	if dT == 1 {
		f = c
		g = ac
		h = ad
		i = ae
		j = d
		k = 3
		goto a
	}
	goto J
aF:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 24
	dg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	di = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	af = dh
	ag = dm
	ah = di
	bp = dj
	aA = dl
	bq = dk
	goto aG
i:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bz
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aA
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	goto h
aH:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aB = dt
	goto aI
aJ:
	dv = m.G0
	br = dv - 16
	m.G0 = br
	bs = 0
	ai = br
	goto aK
aL:
	m.StepsLeft = b - 1
	dx = Fn4808(m, af, ah)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		by = ah
		bz = 0
		goto i
	}
	H = dx
	goto aM
aN:
	bu = af
	goto aO
aP:
	bv = dz
	goto aQ
aR:
	m.StepsLeft = b - 1
	dC = Fn2297(m, H, 17995564)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dD = m.G1
	if dD == bw {
		by = H
		bz = bw
		goto i
	}
	aj = dC
	goto aS
aT:
	dF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ag != 0 {
		goto aV
	}
aW:
	if dF == -1 {
		goto aX
	}
	bx = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bx
	dI = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	*(*int32)(unsafe.Add(a, uint32(dI+144))) = H
	goto d
aV:
	dG = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dG
	goto aW
aX:
	dH = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	*(*int32)(unsafe.Add(a, _consts[64])) = dH
	goto d
aU:
	m.G0 = ai + 16
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto L
M:
	aC = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aC != 0 {
		aL = c
		aM = n
		am = aC
		aN = o
		aO = d
		goto Z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if bA != 0 {
		aS = bA
		bI = n
		bJ = aC
		bK = o
		bL = d
		goto af
	}
	m.G0 = l + 16
	m.StepsLeft = b
	return 2
O:
	dX = *(*int32)(unsafe.Add(a, _consts[68]))
	ak = dX
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		f = ak
		g = aD
		h = aE
		i = aF
		j = aG
		k = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	d2 = *(*int32)(unsafe.Add(a, _consts[68]))
	al = d2
	goto V
W:
	m.StepsLeft = b - 1
	Fn2269(m, al, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		f = al
		g = aH
		h = aI
		i = aJ
		j = aK
		k = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	d7 = *(*int32)(unsafe.Add(a, uint32(aL+44)))
	an = d7
	goto ab
ac:
	d9 = m.G1
	if d9 == 2 {
		goto aY
	}
	ao = an
	aP = am
aZ:
	eg = m.G1
	if eg == 2 {
		goto a0
	}
	aQ = 0
a1:
	en = m.G1
	bD = 0
	if base.B2i32(en == bD)|base.B2i32(aQ == bD) != 0 {
		goto a2
	}
	aR = ao
a3:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aQ == 1) != 0 {
		goto a4
	}
a5:
	es = m.G1
	if es == 0 {
		goto a6
	}
a7:
	eC = m.G1
	if eC == 1 {
		f = an
		g = aM
		h = am
		i = aN
		j = aO
		k = 6
		goto a
	}
	goto ad
aY:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 8
	ed = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(bC)))
	ef = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ao = ee
	aP = ef
	goto aZ
j:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bG
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aP
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	goto a7
a0:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aQ = em
	goto a1
a2:
	m.StepsLeft = b - 1
	eo = Fn2368(m, ao, aP)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bF = ao
		bG = 0
		goto j
	}
	aR = eo
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2398(m, aR)
	a = m.M
	b = m.StepsLeft
	bE = 1
	er = m.G1
	if er == bE {
		bF = aR
		bG = bE
		goto j
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	eF = *(*int32)(unsafe.Add(a, _consts[72]))
	aT = eF
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2269(m, aT, 16876206, l)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = aT
		g = bI
		h = bJ
		i = bK
		j = bL
		k = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bh, bi, bj, bk, bl, d, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, k, aw, ax, ay, az, aA, aB, aC, aD, aE, bw, bx, by, bz, bA int32
	var bB, bC, i, bD, aF, bE, V, W, bF, bG, aG, bH, B, aH, aI, aJ int32
	var aK, aL, u, C, X, g, D, E, F, G, H, bI, aM, bJ, bK, j int32
	var bL, v, bM, I, bN, aN, aO, aP, l, bO, w, n, Y, Z, aa, aQ int32
	var aR, aS, bP, bQ, J, K, bR, ab, aT, bS, bT, bU, bV, bW, L, bX int32
	var bY, bZ, b0, h, o, N, ac, b1, b2, b3, b4, b5, b6, b7, p, b8 int32
	var aU, ad, aV, b9, ca, aW, cb, aX, aY, ae, af, cc, aZ, cd, ce, ag int32
	var O, cf, cg, a0, ch, a1, ci, cj, a2, a3, ah, ck, a4, ai, cl, cm int32
	var P, cn, co, cp, aj, ak, cq, cr, cs, ct, al, cu, cv, cw, x, y int32
	var z, cx, cy, cz, cA, cB, cC, Q, cD, cE, cF, am, a5, cG, e, cH int32
	var R, cI, a6, cJ, S, cK, cL, cM, an, ao, cN, cO, cP, a7, A, T int32
	var ap, cQ, a8, a9, aq, cR, ar, cS, cT, cU, cV, cW, ba, cX, cY, bb int32
	var bc, cZ, c0, c1, c2, c3, c4, c5, bd, c6, c7, as, be, at, au, c8 int32
	var bf, c9, da, db, dc, dd, de, df, dg, bg, dh, di, dj, dk, dl, dm int32
	var av, dn, do, dp, U, dq, q, r, s, t, dr, ds, dt, du, dv, dw int32
	var f, dx, dy, dz int32
	c = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	k = l0
	aw = c
	ax = c
	ay = c
	az = c
	aA = c
	aB = c
	aC = c
	aD = c
	aE = c
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	i = c
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	V = aw
	W = aD
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	aH = k
	aI = V
	aJ = ay
	aK = az
	aL = aA
	u = aB
	C = aC
	X = aE
o:
	g = aH
	D = aI
	E = ax
	F = aJ
	G = aK
	H = aL
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	aM = 0
	if base.B2i32(bI == aM)|base.B2i32(i == aM) != 0 {
		goto p
	}
	j = D
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	J = j
	K = E
s:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	e = J
u:
	cH = m.G1
	if cH != 0 {
		goto v
	}
	R = base.B2i32(e&-3 == 0)
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	S = g
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	an = S
	ao = R
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	a7 = e
E:
	A = an
	T = ao
	ap = a7
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	aq = ap
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	av = A
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
	U = F
c:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 40
	bl = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bm
	aw = bv
	ax = bn
	ay = bo
	az = bp
	aA = bq
	aB = br
	aC = bs
	aD = bt
	aE = bu
	goto i
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = t
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = X
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 40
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
	i = bC
	goto k
l:
	aF = k + 12
	bE = *(*int32)(unsafe.Add(a, uint32(aF)))
	V = bE
	W = aF
	goto m
n:
	if V != 0 {
		bG = *(*int32)(unsafe.Add(a, uint32(k+4)))
		aG = k + 8
		bH = *(*int32)(unsafe.Add(a, uint32(aG)))
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		aH = B
		aI = aG
		aJ = 0
		aK = bG
		aL = bH
		u = B + 36
		C = B + 40
		X = B + 32
		goto o
	}
	U = 0
	goto c
p:
	m.StepsLeft = b - 1
	bJ = Fn3553(m, g, G, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		q = g
		r = D
		s = E
		t = 0
		goto a
	}
	j = bJ
	goto q
r:
	if !(0 <= j) {
		bP = *(*int32)(unsafe.Add(a, uint32(g)))
		bQ = *(*int32)(unsafe.Add(a, _consts[64]))
		J = bQ
		K = bP
		goto s
	}
	v = j + F
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if bM == 0 {
		l = v
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if I == 0 {
		l = v
		goto f
	}
	if uint32(v) < uint32(I) {
		goto Q
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	aO = v - I
	aP = aN
R:
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	l = aO
f:
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == bO {
		U = l
		goto c
	}
	w = j
	n = G
	Y = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = n + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa <= w {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa - w
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = aR + w
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	D = aS
	E = aR
	F = l
	G = n
	H = Y
	goto e
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bN + j
	aO = v
	aP = I - j
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aQ = Y - 1
	if aQ != 0 {
		w = w - aa
		n = n + 8
		Y = aQ
		goto S
	}
	U = l
	goto c
t:
	ab = 0
	aT = 2
	bS = m.G1
	if bS == aT {
		goto U
	}
	h = J
	o = K
	N = 5
	ac = aT
V:
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	p = ab
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	ad = ab
	aV = ab
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	aW = ad
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	ae = h
	af = o
ad:
	cc = m.G1
	aZ = 0
	if base.B2i32(cc == aZ)|base.B2i32(p == aZ) != 0 {
		goto ae
	}
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	ag = ae
	O = af
ah:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 1) != 0 {
		goto ai
	}
	a1 = O
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
	a2 = ag
al:
	a3 = a2
	ah = a1
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	a4 = a3
	ai = ah
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	P = a4
aq:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 2) != 0 {
		goto ar
	}
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	aj = P
	ak = ai
au:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(p == 3) != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	al = aj
ay:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 4) != 0 {
		goto az
	}
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = 1
	cG = m.G1
	if cG == a5 {
		q = g
		r = J
		s = K
		t = a5
		goto a
	}
	e = am
	goto u
U:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	h = bX
	o = bY
	N = bZ
	ac = b0
	goto V
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ac
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	am = 0
	goto d
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	p = b7
	goto X
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ad = aU
	aV = base.B2i32(aU == 0)
	goto Z
aa:
	if aV != 0 {
		a4 = h
		ai = o
		goto ao
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if ca < 0 {
		aj = h
		ak = o
		goto au
	}
	aW = base.B2i32(h == 6)
	goto ab
ac:
	if aW != 0 {
		ag = h
		O = o
		goto ah
	}
	aX = 2
	aY = base.B2i32(h != 27)
	if h != 27 {
		a3 = aY
		ah = aX
		goto am
	}
	ae = aY
	af = aX
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6361(m)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		x = ae
		y = af
		z = 0
		goto b
	}
	goto af
ag:
	am = N
	goto d
ai:
	m.StepsLeft = b - 1
	cg = Fn3297(m, O, N, ac)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ch = m.G1
	if ch == a0 {
		x = ag
		y = O
		z = a0
		goto b
	}
	a1 = cg
	goto aj
ak:
	cj = 18815604
	*(*int32)(unsafe.Add(a, _consts[64])) = 6
	a2 = cj
	goto al
an:
	am = ah
	goto d
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[68]))
	P = cm
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2269(m, P, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		x = P
		y = ai
		z = 2
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn6361(m)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		x = aj
		y = ak
		z = 3
		goto b
	}
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, _consts[68]))
	al = ct
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2269(m, al, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		x = al
		y = ak
		z = 4
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = K
	goto w
x:
	if R == 0 {
		goto aC
	}
	if e != 0 {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[73]))
	S = cJ
	goto y
aC:
	a6 = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		an = g
		ao = a6
		goto C
	}
	A = g
	T = a6
	ap = e >> 1
	goto F
aD:
	m.StepsLeft = b
	return -1
z:
	m.StepsLeft = b - 1
	Fn2269(m, S, 16948003, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = S
		r = e
		s = R
		t = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	cO = Fn4175(m, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		q = an
		r = e
		s = ao
		t = 3
		goto a
	}
	a7 = cO
	goto E
G:
	if ap == 0 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	a9 = base.B2i32(0 <= a8)
	if 0 <= a8 {
		g = A
		D = a9
		E = T
		goto e
	}
	aq = a9
	goto H
aE:
	m.StepsLeft = b
	return -1
I:
	ar = 0
	cS = m.G1
	if cS == 2 {
		goto aF
	}
	bb = ar
	bc = ar
aG:
	cZ = m.G1
	if cZ == 2 {
		goto aH
	}
	bd = ar
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
	at = bb
	au = bc
aK:
	c8 = m.G1
	bf = 0
	if base.B2i32(c8 == bf)|base.B2i32(bd == bf) != 0 {
		goto aL
	}
aM:
	da = m.G1
	if da == 0 {
		goto aN
	}
g:
	dk = m.G1
	if dk == 1 {
		q = A
		r = aq
		s = T
		t = 4
		goto a
	}
	goto J
aF:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ba)))
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = cY
	bc = cX
	goto aG
aO:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = au
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = at
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	goto g
aH:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto aI
aJ:
	c7 = m.G0
	as = c7 - 16
	m.G0 = as
	be = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = be
	at = be
	au = as
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6360(m, at)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = au + 16
	goto g
K:
	dm = *(*int32)(unsafe.Add(a, _consts[68]))
	av = dm
	goto L
M:
	m.StepsLeft = b - 1
	Fn2269(m, av, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = av
		r = aq
		s = T
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b
	return U
}
func Fn3770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var aG, c, g, Y, d, j, l, i, Z, aa, v, G, aH, ab, ac, H int32
	var p, I, ad, ae, J, af, aI, ag, ah, ai, aj, K, L, w, ak, al int32
	var am, x, aJ, an, y, N, z, A, aK, B, O, ao, aL, ap, aq, aM int32
	var ar, aN, as, aO, e, q, h, k, n, o, aP, f, at, au, P, Q int32
	var aQ, av, R, r, S, aw, ax, aR, ay, az, aA, aB, T, U, V, aC int32
	var aS, aD, C, W, D, E, aT, F, X, aE, aU, aF, aV, aW, s, t int32
	var u, aX int32
	_, _ = aK, aT
	aG = m.G0
	c = aG - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	Y = 8
	d = *(*int32)(unsafe.Add(a, uint32(l2+Y)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	l = *(*int32)(unsafe.Add(a, uint32(j+Y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	Z = l + i<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(d) {
		goto e
	}
	ai = i - 8
	if uint32(ai) <= uint32(i) {
		goto f
	}
	aj = 0
g:
	K = i
	L = Z - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) <= uint32(aj) {
		goto c
	}
	w = K - 1
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(d) < uint32(ak) {
		K = w
		L = L - 4
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - ak
	al = w + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	e = w
	q = d
	h = g
	k = al
	n = l
	o = j
a:
	aP = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	f = aP + q
	at = n + e<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) <= uint32(f) {
		goto i
	}
	aA = e - 8
	if uint32(aA) <= uint32(e) {
		goto j
	}
	aB = 0
k:
	T = e
	U = at - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(aB) {
		goto d
	}
	V = T - 1
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(f) < uint32(aC) {
		T = V
		U = U - 4
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = V
	s = V + h
	t = k
	u = f - aC
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	am = 8
	x = c + am
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j+am)))
	y = 0
	N = aJ - 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(uint32(N-y)>>1) + y
	A = *(*int32)(unsafe.Add(a, uint32(an+z<<2)))
	if d == A {
		goto n
	}
	aK = base.B2i32(uint32(A) < uint32(d))
	if uint32(A) < uint32(d) {
		goto o
	}
	B = y
p:
	if uint32(A) < uint32(d) {
		goto q
	}
	O = z - 1
r:
	if uint32(B) <= uint32(O) {
		y = B
		N = O
		goto m
	}
	ao = B - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + g
	aL = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d - aL
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = ap - g
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = aq
	aM = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	ar = 8
	aN = *(*int32)(unsafe.Add(a, uint32(l2+ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	aO = *(*int32)(unsafe.Add(a, uint32(as+ar)))
	e = aq
	q = aN
	h = aM
	k = ap
	n = aO
	o = as
	goto a
e:
	v = i + 1
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(v) < uint32(G) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - aa
	ab = i + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	e = i
	q = d
	h = g
	k = ab
	n = l
	o = j
	goto a
v:
	ac = i + 9
	if uint32(ac) < uint32(G) {
		goto w
	}
	H = G
x:
	if uint32(H) <= uint32(v) {
		goto c
	}
	p = v
	I = l + i<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = I + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(d) < uint32(ae) {
		goto z
	}
	if ae == d {
		goto A
	}
	ah = p + 1
	if H != ah {
		p = ah
		I = ad
		goto y
	}
	goto c
t:
	aH = *(*int32)(unsafe.Add(a, uint32(l+v<<2)))
	if uint32(aH) <= uint32(d) {
		goto v
	}
	goto u
w:
	H = ac
	goto x
z:
	J = p - 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = J
	af = J + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - aI
	e = J
	q = d
	h = g
	k = af
	n = l
	o = j
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ag = p + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	e = p
	q = d
	h = g
	k = ag
	n = l
	o = j
	goto a
f:
	aj = ai
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = g + z
	goto s
o:
	B = z + 1
	goto p
q:
	O = N
	goto r
d:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	C = 0
	W = aS - 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(uint32(W-C)>>1) + C
	E = *(*int32)(unsafe.Add(a, uint32(aD+D<<2)))
	if f == E {
		goto C
	}
	aT = base.B2i32(uint32(E) < uint32(f))
	if uint32(E) < uint32(f) {
		goto D
	}
	F = C
E:
	if uint32(E) < uint32(f) {
		goto F
	}
	X = D - 1
G:
	if uint32(F) <= uint32(X) {
		C = F
		W = X
		goto B
	}
	aE = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + h
	aU = *(*int32)(unsafe.Add(a, uint32(aD+aE<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f - aU
H:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = aF - h
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aF
	t = aV
	u = aW
	goto b
i:
	P = e + 1
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(P) < uint32(Q) {
		goto I
	}
J:
	s = e + h
	t = k
	u = f - au
	goto b
K:
	av = e + 9
	if uint32(av) < uint32(Q) {
		goto L
	}
	R = Q
M:
	if uint32(R) <= uint32(P) {
		goto d
	}
	r = e
	S = n + e<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = S + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(f) < uint32(ax) {
		goto O
	}
	if ax == f {
		goto P
	}
	az = r + 1
	if R-1 != az {
		r = az
		S = aw
		goto N
	}
	goto d
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(n+P<<2)))
	if uint32(aQ) <= uint32(f) {
		goto K
	}
	goto J
L:
	R = av
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = r
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	s = r + h
	t = k
	u = f - aR
	goto b
P:
	ay = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = ay
	s = ay + h
	t = k
	u = 0
	goto b
j:
	aB = aA
	goto k
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h + D
	goto H
D:
	F = D + 1
	goto E
F:
	X = W
	goto G
}
func Fn3858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, t int32
	var g, Q, R, ao, ap, S, T, a9, ba, bb, bc, bd, be, bf, p, bg int32
	var bh, u, H, h, I, bi, aq, bj, bk, ar, as, at, au, av, e, q int32
	var v, i, j, r, bl, w, U, bm, aw, bn, ax, ay, az, V, W, aA int32
	var aB, aC, aD, aE, X, aF, aG, bo, aH, aI, aJ, Y, Z, bp, aK, aL int32
	var aM, bq, br, aa, x, k, s, l, bs, bt, y, bu, bv, aN, bw, ab int32
	var bx, J, n, by, aO, bz, bA, bB, bC, bD, K, bE, bF, bG, bH, L int32
	var ac, ad, aP, bI, bJ, bK, bL, bM, bN, bO, aQ, bP, bQ, ae, bR, aR int32
	var bS, bT, aS, bU, bV, bW, bX, bY, bZ, b0, N, b1, b2, b3, aT, b4 int32
	var c, b5, b6, b7, O, b8, aU, af, b9, ca, cb, aV, P, ag, ah, cc int32
	var ai, aj, ak, al, am, cd, ce, an, cf, cg, ch, z, A, B, C, D int32
	var E, F, G, ci, cj, ck, cl, cm, cn, f, co, cp, cq int32
	o = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	t = l0
	g = l1
	Q = l2
	R = o
	ao = o
	ap = o
	S = o
	T = o
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	p = o
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	H = Q
	h = ao
	I = ap
m:
	bi = m.G1
	aq = 0
	if base.B2i32(bi == aq)|base.B2i32(p == aq) != 0 {
		goto n
	}
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	e = t
	q = H
	v = R
	i = I
	j = S
	r = T
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	x = e
	k = q
	s = v
	l = i
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	y = g
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
	ab = x
w:
	bx = m.G1
	if bx == 0 {
		P = ab
		ag = y
		ah = k
		goto b
	}
	J = ab
	n = y
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
	c = J
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	af = k
B:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
	aV = c
D:
	P = aV
	ag = n
	ah = af
b:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	ai = P
	aj = ag
	ak = ah
	al = s
	am = l
c:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	an = ai
G:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 4) != 0 {
		goto H
	}
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 32
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = a1
	g = a8
	Q = a2
	R = a3
	ao = a4
	ap = a5
	S = a6
	T = a7
	goto i
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = G
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = b
	return 0
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	p = bf
	goto k
l:
	bh = m.G0
	u = bh - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Q
	H = u + 4
	h = u
	I = u + 12
	goto m
n:
	m.StepsLeft = b - 1
	Fn3859(m, H, t, I)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		z = t
		A = g
		B = H
		C = R
		D = I
		E = S
		F = T
		G = 0
		goto a
	}
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(t - -64)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = ar + at
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	e = av
	q = as
	v = av & 1
	i = ar
	j = at
	r = au
	goto q
r:
	if v == 0 {
		goto K
	}
	aw = i + 1
	bn = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(bn) < uint32(aw) {
		ai = e
		aj = g
		ak = q
		al = v
		am = i
		goto c
	}
	Y = int32(uint32(e) >> 1)
	Z = aw
d:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = 0
	if aK < aL {
		aa = aL
		goto e
	}
	aM = aK & 16777215
	bq = *(*int32)(unsafe.Add(a, _consts[20]))
	if bq <= aM {
		aa = 0
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(aM<<4)+uint32(_consts[21])))
	aa = br
e:
	x = j + Z
	k = Y
	s = base.B2i32(bp&192 != 64)
	l = aa
	goto s
L:
	ax = w - 1
	ay = 3
	az = ax & ay
	if uint32(w-2) < uint32(ay) {
		goto M
	}
	V = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = V + 4
	if ax&-4 != W {
		V = W
		goto N
	}
	aA = *(*int32)(unsafe.Add(a, uint32(W+r-3)))
	aB = 16711935
	aC = base.I32_rotr(aA&aB, int32(8)) | base.I32_rotr(aA, int32(24))&aB
	if az == 0 {
		Y = aC
		Z = U
		goto d
	}
	aD = aC
	aE = V + 5
O:
	X = j + (aE + i)
	aF = aD
	aG = az
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aH = bo | aF<<8
	aI = 1
	aJ = aG - aI
	if aJ != 0 {
		X = X + aI
		aF = aH
		aG = aJ
		goto P
	}
	Y = aH
	Z = U
	goto d
K:
	if e != 0 {
		goto Q
	}
	w = 9
R:
	U = w + i
	bm = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(U) <= uint32(bm) {
		goto L
	}
	ai = e
	aj = g
	ak = q
	al = v
	am = i
	goto c
Q:
	w = base.I32_ctz(e) + 1
	goto R
M:
	aD = int32(uint32(e) >> (uint(w) % 32))
	aE = 1
	goto O
t:
	if s != 0 {
		J = x
		n = g
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = bt
	goto u
v:
	m.StepsLeft = b - 1
	bv = Fn5957(m, x, k, l, y)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bw = m.G1
	if bw == aN {
		z = x
		A = y
		B = k
		C = s
		D = l
		E = j
		F = r
		G = aN
		goto a
	}
	ab = bv
	goto w
y:
	aO = 0
	bz = m.G1
	if bz == 2 {
		goto S
	}
	L = J
	ac = k
	ad = l
	aP = aO
T:
	bI = m.G1
	if bI == 2 {
		goto U
	}
	aQ = aO
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	ae = aP
X:
	bR = m.G1
	aR = 0
	if base.B2i32(bR == aR)|base.B2i32(aQ == aR) != 0 {
		goto Y
	}
	aS = L
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b4 = m.G1
	if b4 == 1 {
		z = J
		A = n
		B = k
		C = s
		D = l
		E = j
		F = r
		G = 2
		goto a
	}
	c = aT
	goto z
S:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bE
	ac = bF
	ad = bG
	aP = bH
	goto T
ab:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aT = 0
	goto f
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aQ = bO
	goto V
W:
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	bS = Fn5801(m, ae, L, ac, ad)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ab
	}
	aS = bS
	goto Z
aa:
	aT = aS
	goto f
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 | b7&-3145729
	O = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if O < 0 {
		goto ac
	}
	aU = O
ad:
	if aU&64 == 0 {
		P = c
		ag = n
		ah = O
		goto b
	}
	af = O
	goto B
ac:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
g:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aU = b8
	goto ad
C:
	m.StepsLeft = b - 1
	ca = Fn5800(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		z = c
		A = n
		B = af
		C = s
		D = l
		E = j
		F = r
		G = 3
		goto a
	}
	aV = ca
	goto D
E:
	m.G0 = h + 16
	m.StepsLeft = b
	return P
F:
	ce = *(*int32)(unsafe.Add(a, _consts[15]))
	an = ce
	goto G
H:
	m.StepsLeft = b - 1
	Fn2269(m, an, 16869179, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		z = an
		A = aj
		B = ak
		C = al
		D = am
		E = j
		F = r
		G = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, b7, b8, b9, ca, cb, G, cc, cd, ce, cf, h, c, aW, aX, cg int32
	var ch, ci, cj, ck, cl, cm, l, cn, co, aY, R, d, cp, ao, S, z int32
	var H, ap, aZ, T, cq, a0, cr, s, cs, U, ct, a1, aq, cu, cv, cw int32
	var cx, cy, ar, cz, cA, cB, I, a2, a3, cC, cD, cE, cF, cG, cH, cI int32
	var a4, cJ, a5, cK, V, W, cL, a6, as, cM, cN, t, cO, at, a7, cP int32
	var a8, a9, cQ, cR, cS, cT, cU, cV, au, cW, cX, cY, ba, cZ, J, c0 int32
	var c1, bb, c2, av, c3, X, Y, c4, bc, bd, aw, be, bf, bg, bh, ax int32
	var Z, bi, bj, bk, ay, aa, bl, bm, az, bn, bo, ab, bp, c5, A, i int32
	var c6, aA, c7, c8, c9, da, db, B, dc, dd, de, df, dg, dh, aB, ac int32
	var ad, ae, bq, br, di, dj, dk, dl, dm, dn, do, aC, dp, dq, aD, bs int32
	var dr, ds, dt, af, ag, aE, du, bt, bu, dv, dw, n, dx, dy, bv, ah int32
	var ai, aF, dz, bw, bx, by, dA, bz, bA, bB, bC, dB, bD, dC, dD, bE int32
	var bF, bG, bH, dE, dF, dG, dH, dI, dJ, C, dK, dL, dM, bI, dN, e int32
	var dO, dP, aG, aj, dQ, dR, dS, K, L, D, dT, ak, N, dU, dV, dW int32
	var dX, dY, al, dZ, bJ, d0, d1, bK, o, p, j, d2, aH, aI, aJ, d3 int32
	var bL, d4, d5, d6, d7, d8, d9, ea, bM, eb, ec, ed, ee, ef, eg, eh int32
	var bN, ei, ej, aK, ek, bO, bP, el, em, en, eo, ep, eq, er, bQ, es int32
	var et, eu, ev, ew, ex, ey, u, v, w, x, ez, eA, eB, eC, eD, eE int32
	var O, eF, eG, eH int32
	var eI, g, f, q, bR, bS, P, bT, aL, bU, bV, k, E, r, aM, y float64
	var Q, aN, F, bW, bX, bY, bZ, aO, b0, b1, b2, aP, aQ, aR, b3, b4 int64
	var aS, aT, am, aU, b5, aV, b6 int64
	an = 0
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	h = l0
	c = l1
	aW = an
	aX = an
	g = float64(0)
o:
	cg = m.G1
	if cg == 2 {
		goto p
	}
	l = an
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	R = aW
	d = aX
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	T = R
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	s = T
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	U = h
y:
	ct = m.G1
	a1 = 0
	if base.B2i32(ct == a1)|base.B2i32(l == a1) != 0 {
		goto z
	}
	J = U
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	av = s
C:
	c3 = m.G1
	if c3 == 0 {
		o = J
		p = c
		j = av
		r = g
		goto a
	}
	X = J
	Y = av
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	A = X
	i = c
	k = g
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	e = Y
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	aj = A
J:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
L:
	dS = m.G1
	if dS == 0 {
		o = aj
		p = i
		j = e
		r = k
		goto a
	}
	K = aj
	L = i
	D = e
	E = k
d:
	dT = m.G1
	if dT == 0 {
		goto M
	}
	ak = K
	N = L
N:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	al = ak
R:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
	bK = D
T:
	o = al
	p = N
	j = bK
	r = E
a:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
	aH = o
	aI = p
	aJ = j
	aM = r
f:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 6) != 0 {
		goto V
	}
W:
	ey = m.G1
	if ey == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eI = *(*float64)(unsafe.Add(a, uint32(G)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = cc
	c = cf
	aW = cd
	aX = ce
	g = eI
	goto o
b:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = x
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(O)+16)) = y
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	m.StepsLeft = b
	return 0
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	l = cm
	goto q
r:
	co = m.G0
	aY = co - 16
	m.G0 = aY
	R = base.B2i32(c&1 == 0)
	d = aY
	goto s
t:
	if R != 0 {
		T = base.B2i32(c == 0)
		goto u
	}
	if c == 1 {
		aH = h
		aI = c
		aJ = R
		aM = g
		goto f
	}
	ao = 1
	S = h >> (uint(ao) % 32)
	z = c >> (uint(ao) % 32)
	if base.B2i32(S == -1073741824)&base.B2i32(z == -1) != 0 {
		o = S
		p = z
		j = ao
		r = g
		goto a
	}
	H = base.I32_rem_s(S, z)
	if 0 < z {
		goto Y
	}
	if H <= 0 {
		ap = H
		goto g
	}
Z:
	ap = z + H
g:
	aZ = 1
	o = S
	p = z
	j = ap<<(uint(aZ)%32) | aZ
	r = g
	goto a
Y:
	if H < 0 {
		goto Z
	}
	ap = H
	goto g
v:
	if T != 0 {
		K = h
		L = c
		D = T
		E = g
		goto d
	}
	a0 = c & 2
	if a0 != 0 {
		K = h
		L = c
		D = a0
		E = g
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cr&31 - 4
	goto w
x:
	switch s {
	case 0:
		X = h
		Y = s
		goto D
	default:
		K = h
		L = c
		D = s
		E = g
		goto d
	case 6:
	}
	U = h >> 1
	goto y
z:
	aq = 0
	cu = m.G1
	if cu == 2 {
		goto aa
	}
	I = U
	a2 = aq
	a3 = aq
ab:
	cC = m.G1
	if cC == 2 {
		goto ac
	}
	a4 = aq
ad:
	cJ = m.G1
	if cJ == 0 {
		goto ae
	}
	V = a2
	W = a3
af:
	cL = m.G1
	a6 = 0
	if base.B2i32(cL == a6)|base.B2i32(a4 == a6) != 0 {
		goto ag
	}
	t = V
ah:
	cO = m.G1
	if cO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		u = U
		v = c
		w = s
		y = g
		x = 0
		goto b
	}
	J = ba
	goto A
aa:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	cA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	I = cz
	a2 = cA
	a3 = cB
	goto ab
aj:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = W
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	ba = 0
	goto h
ac:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a4 = cI
	goto ad
ae:
	a5 = I >> 31
	cK = *(*int32)(unsafe.Add(a, _consts[74]))
	V = cK
	W = a5 ^ I - a5
	goto af
ag:
	as = 1
	m.StepsLeft = b - 1
	cM = Fn1529(m, V, as, as)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == as {
		goto aj
	}
	t = cM
	goto ah
ai:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at&16384 != 0 {
		goto ak
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = W
	a8 = at
	a9 = 1
al:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = a9
	if I < 0 {
		goto am
	}
an:
	ba = t
	goto h
ak:
	a7 = at&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	a8 = a7
	a9 = W
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(t))) = a8 & -8193
	goto an
B:
	m.StepsLeft = b - 1
	c1 = Fn1597(m, J, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c2 = m.G1
	if c2 == bb {
		u = J
		v = c
		w = s
		y = g
		x = bb
		goto b
	}
	av = c1
	goto C
E:
	f = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_eq(f, f) != 0 {
		goto ao
	}
	bV = f
ap:
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	c5 = *(*int32)(unsafe.Add(a, _consts[34]))
	A = bp
	i = c5
	k = bV
	goto F
ao:
	if base.F64_eq(f, float64(0)) != 0 {
		aH = X
		aI = c
		aJ = Y
		aM = f
		goto f
	}
	bc = X >> 1
	q = base.F64_convert_i32_s(bc)
	Q = base.I64_reinterpret_f64(f)
	aN = Q << 1
	if aN == 0 {
		goto i
	}
	if base.F64_ne(f, f) != 0 {
		goto i
	}
	F = base.I64_reinterpret_f64(q)
	bd = 2047
	aw = base.I32_wrap_i64(int64(uint64(F)>>52)) & bd
	if aw != bd {
		goto aq
	}
i:
	bR = base.F64_mul(q, f)
	P = base.F64_div(bR, bR)
c:
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ar
	}
	bT = q
as:
	if bc != 0 {
		goto at
	}
	aL = q
au:
	if base.F64_lt(base.F64_mul(f, aL), float64(0)) != 0 {
		goto av
	}
	bU = math.Float64frombits(uint64(0x8000000000000000))
aw:
	bV = base.F64_add(aL, bU)
	goto ap
aq:
	bW = F << 1
	if uint64(bW) <= uint64(aN) {
		goto ax
	}
	be = base.I32_wrap_i64(int64(uint64(Q)>>52)) & 2047
	if aw == 0 {
		goto ay
	}
	Z = aw
	aO = F&4503599627370495 | 4503599627370496
az:
	if be == 0 {
		goto aA
	}
	aa = be
	aP = Q&4503599627370495 | 4503599627370496
aB:
	if aa < Z {
		goto aC
	}
	aS = aO
	az = Z
aD:
	aT = aS - aP
	if aT < 0 {
		am = aS
		goto j
	}
	if aT != 0 {
		am = aT
		goto j
	}
	P = base.F64_mul(q, float64(0))
	goto c
ax:
	if aN == bW {
		goto aE
	}
	bS = q
aF:
	P = bS
	goto c
aE:
	bS = base.F64_mul(q, float64(0))
	goto aF
ay:
	bf = 0
	bX = F << 12
	if 0 <= bX {
		goto aG
	}
	ax = bf
aH:
	Z = ax
	aO = F << (uint(base.I64_extend_i32_u(1-ax)) % 64)
	goto az
aG:
	bY = bX
	bg = bf
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = bg - 1
	bZ = bY << 1
	if 0 <= bZ {
		bY = bZ
		bg = bh
		goto aI
	}
	ax = bh
	goto aH
aA:
	bi = 0
	b0 = Q << 12
	if 0 <= b0 {
		goto aJ
	}
	ay = bi
aK:
	aa = ay
	aP = Q << (uint(base.I64_extend_i32_u(1-ay)) % 64)
	goto aB
aJ:
	b1 = b0
	bj = bi
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bj - 1
	b2 = b1 << 1
	if 0 <= b2 {
		b1 = b2
		bj = bk
		goto aL
	}
	ay = bk
	goto aK
aC:
	aQ = aO
	bl = Z
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ - aP
	if aR < 0 {
		b3 = aQ
		goto k
	}
	if aR != 0 {
		b3 = aR
		goto k
	}
	P = base.F64_mul(q, float64(0))
	goto c
aN:
	aS = b4
	az = aa
	goto aD
k:
	b4 = b3 << 1
	bm = bl - 1
	if aa < bm {
		aQ = b4
		bl = bm
		goto aM
	}
	goto aN
j:
	if uint64(am) <= 4503599627370495 {
		goto aO
	}
	aV = am
	ab = az
aP:
	if 0 < ab {
		goto aQ
	}
	b6 = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(1-ab)) % 64))
aR:
	P = base.F64_reinterpret_i64(b6 | F&int64(-9223372036854775807-1))
	goto c
aO:
	aU = am
	bn = az
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = bn - 1
	b5 = aU << 1
	if uint64(aU) < 2251799813685248 {
		aU = b5
		bn = bo
		goto aS
	}
	aV = b5
	ab = bo
	goto aP
aQ:
	b6 = aV - 4503599627370496 | base.I64_extend_i32_u(ab)<<52
	goto aR
ar:
	bT = P
	goto as
at:
	aL = bT
	goto au
av:
	bU = f
	goto aw
G:
	aA = 0
	c7 = m.G1
	if c7 == 2 {
		goto aT
	}
	aB = A
	ac = i
	ad = 4
	ae = 20
	bq = aA
	br = aA
aU:
	di = m.G1
	if di == 2 {
		goto aV
	}
	aC = aA
aW:
	dp = m.G1
	if dp == 0 {
		goto aX
	}
	af = aB
	ag = bq
	aE = br
aY:
	du = m.G1
	bt = 0
	if base.B2i32(du == bt)|base.B2i32(aC == bt) != 0 {
		goto aZ
	}
	n = af
a0:
	dx = m.G1
	dy = m.G1
	if dy != 0 {
		goto a1
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if n&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah&31 != 26 {
		goto e
	}
	if ah&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah & -131078
	bx = ah
	by = bv
a2:
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	bz = bx
	bA = by
	bB = base.B2i32(dA&64 == 0)
a3:
	if bB != 0 {
		goto a4
	}
	bC = 1
a5:
	if bC != 0 {
		goto a6
	}
a7:
	dD = m.G1
	if dD == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dN = m.G1
	if dN == 1 {
		u = A
		v = i
		w = Y
		y = k
		x = 2
		goto b
	}
	e = bI
	goto H
aT:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	dd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	de = *(*int32)(unsafe.Add(a, uint32(B)+12))
	df = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aB = dc
	ac = dh
	ad = dd
	ae = de
	bq = df
	br = dg
	goto aU
m:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bH
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aE
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	bI = 0
	goto l
aV:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aC = do
	goto aW
aX:
	dq = m.G0
	aD = dq - 16
	m.G0 = aD
	bs = 12
	dr = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+bs)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+328)))
	af = dt
	ag = aD
	aE = aD + bs
	goto aY
aZ:
	bu = 1
	m.StepsLeft = b - 1
	dv = Fn2736(m, af, ac, ad, bu, ae, aE)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bu {
		bE = af
		bF = ad
		bG = ae
		bH = 0
		goto m
	}
	n = dv
	goto a0
a1:
	bz = ad
	bA = ae
	bB = ac
	goto a3
e:
	ai = int32(uint32(bv-12) >> 2)
	aF = 127
	dz = base.B2i32(uint32(ai) < uint32(aF))
	if uint32(ai) < uint32(aF) {
		goto a9
	}
	bw = aF
ba:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bw<<19 | 1610612736
	bx = dz
	by = ai
	goto a2
a9:
	bw = ai
	goto ba
a4:
	bC = dx
	goto a5
a6:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aC == 1) != 0 {
		goto bb
	}
bc:
	goto a7
bb:
	m.StepsLeft = b - 1
	Fn2737(m, n)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dC = m.G1
	if dC == bD {
		bE = n
		bF = bz
		bG = bA
		bH = bD
		goto m
	}
	goto bc
a8:
	m.G0 = ag + 16
	bI = n
	goto l
I:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = k
	if e == 0 {
		o = A
		p = i
		j = e
		r = k
		goto a
	}
	if e&3 != 0 {
		o = A
		p = i
		j = e
		r = k
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aG = dP & 8
	if aG != 0 {
		o = aG
		p = i
		j = e
		r = k
		goto a
	}
	aj = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn6705(m, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		u = aj
		v = i
		w = e
		y = k
		x = 3
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	ak = d + 12
	N = d + 8
	goto N
O:
	m.StepsLeft = b - 1
	Fn4157(m, ak, N)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		u = ak
		v = N
		w = D
		y = E
		x = 4
		goto b
	}
	goto P
Q:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = dY
	goto R
S:
	bJ = 1
	m.StepsLeft = b - 1
	d0 = Fn6899(m, al, 37, bJ, d)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == bJ {
		u = al
		v = N
		w = D
		y = E
		x = 5
		goto b
	}
	bK = d0
	goto T
U:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
V:
	bL = 0
	d4 = m.G1
	if d4 == 2 {
		goto bd
	}
	bM = bL
be:
	eb = m.G1
	if eb == 2 {
		goto bf
	}
	bN = bL
bg:
	ei = m.G1
	if ei == 0 {
		goto bh
	}
	aK = bM
bi:
	ek = m.G1
	bO = 0
	if base.B2i32(ek == bO)|base.B2i32(bN == bO) != 0 {
		goto bj
	}
bk:
	em = m.G1
	if em == 0 {
		goto bl
	}
bm:
	ex = m.G1
	if ex == 1 {
		u = aH
		v = aI
		w = aJ
		y = aM
		x = 6
		goto b
	}
	goto W
bd:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bM = ea
	goto be
bn:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bQ
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aK
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bQ
	goto bm
bf:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bN = eh
	goto bg
bh:
	ej = *(*int32)(unsafe.Add(a, _consts[76]))
	aK = ej
	goto bi
bj:
	bP = 0
	m.StepsLeft = b - 1
	Fn2269(m, aK, 16920358, bP)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, eV, eW, eX, eY, eZ, aC, e0, e1, e2, e3, q, e, cM, bO, e4 int32
	var e5, e6, e7, e8, e9, fa, d, fb, L, fc, c, fd, cN, fe, cO, ff int32
	var fg, cP, fh, aD, fi, cQ, fj, N, cR, fk, bP, fl, fm, fn, fo, fp int32
	var bQ, fq, fr, fs, O, cS, cT, ft, fu, fv, fw, fx, fy, fz, cU, fA int32
	var cV, fB, aE, aF, fC, cW, bR, fD, fE, r, fF, bS, cX, fG, cY, cZ int32
	var fH, fI, fJ, fK, fL, fM, bT, fN, fO, fP, c0, c1, fQ, aG, fR, bU int32
	var fS, fT, fU, fV, fW, aH, fX, fY, fZ, f0, bV, aI, c2, P, f1, f2 int32
	var f3, f4, f5, f6, f7, B, f8, c3, f9, aJ, c4, s, f, c5, ga, aK int32
	var gb, c6, c7, c8, aL, gc, c9, da, gd, ge, aM, gf, gg, db, gh, bW int32
	var gi, C, Q, gj, gk, gl, R, gm, dc, dd, aN, S, de, gn, bX, df int32
	var dg, aO, aP, aQ, gp, gq, gr, aR, gs, gt, gu, dh, gv, T, U, V int32
	var W, X, gw, gx, gy, gz, gA, gB, aS, gC, gD, gE, bY, gF, bZ, gG int32
	var aT, gH, b0, t, aU, b1, gI, di, p, u, gJ, dj, b2, gK, b3, gL int32
	var gM, gN, gO, gP, b4, gQ, gR, gS, Y, dk, dl, gT, gU, gV, gW, gX int32
	var gY, gZ, dm, g0, dn, g1, aV, aW, g2, do, b5, g3, g4, v, g5, b6 int32
	var dp, g6, dq, dr, g7, g8, g9, ha, hb, hc, b7, hd, he, hf, ds, hg int32
	var b8, hh, b9, hi, ca, hj, hk, hl, hm, hn, cb, ho, hp, hq, Z, dt int32
	var du, hr, hs, ht, hu, hv, hw, hx, dv, hy, dw, hz, aX, aY, hA, dx int32
	var cc, hB, hC, w, hD, cd, dy, hE, dz, dA, hF, hG, hH, hI, hJ, hK int32
	var ce, hL, hM, hN, dB, hO, cf, hP, dC, dD, aZ, cg, dE, hQ, a0, hR int32
	var ch, hS, hT, hU, hV, hW, a1, hX, hY, hZ, h0, ci, a2, dF, aa, h1 int32
	var h2, h3, h4, h5, h6, h7, D, h8, dG, h9, a3, dH, x, g, dI, ia int32
	var a4, ib, dJ, dK, dL, a5, ic, dM, dN, id, ie, a6, ig, ih, dO, ii int32
	var cj, ij, E, ab, ik, il, im, ac, in, dP, dQ, a7, a8, dR, io, dS int32
	var ck, dT, dU, a9, ba, bb, ip, iq, ir, bc, is, it, iu, dV, iv, ad int32
	var ae, af, ag, ah, iw, ix, iy, iz, iA, iB, bd, iC, iD, iE, cl, iF int32
	var cm, iG, ai, cn, be, iH, dW, iI, iJ, iK, iL, iM, dX, iN, iO, bf int32
	var dY, iP, iQ, iR, iS, iT, iU, iV, dZ, iW, iX, bg, iY, d0, co, iZ int32
	var i0, F, i1, d1, i2, d2, i3, i4, i5, i6, i7, i8, d3, i9, ja, jb int32
	var d4, jc, bh, jd, cp, je, jf, jg, jh, ji, bi, jj, jk, jl, jm, cq int32
	var bj, d5, aj, jn, jo, jp, jq, jr, js, jt, G, ju, d6, jv, bk, d7 int32
	var y, h, d8, jw, bl, jx, d9, ea, eb, bm, jy, ec, ed, jz, jA, bn int32
	var jB, jC, ee, jD, cr, jE, H, ak, jF, jG, jH, al, jI, ef, eg, bo int32
	var bp, eh, jJ, ei, cs, ej, ek, bq, br, bs, jK, jL, jM, bt, jN, jO int32
	var jP, el, jQ, am, an, ao, ap, aq, jR, jS, jT, jU, jV, jW, bu, jX int32
	var jY, jZ, ct, j0, cu, j1, em, cv, cw, j2, cx, en, eo, ep, bv, cy int32
	var j3, cz, j4, j5, j6, j7, j8, cA, j9, ka, kb, ar, eq, er, kc, kd int32
	var ke, kf, kg, kh, ki, es, kj, et, kk, bw, bx, kl, eu, cB, km, kn int32
	var z, ko, cC, ev, kp, ew, ex, kq, kr, ks, kt, ku, kv, cD, kw, kx int32
	var ky, ey, kz, cE, kA, by, ez, eA, kB, eB, I, cF, eC, eD, kC, bz int32
	var kD, cG, kE, cH, kF, kG, kH, kI, kJ, bA, kK, kL, kM, kN, cI, bB int32
	var eE, as, kO, kP, kQ, kR, kS, kT, kU, J, kV, eF, kW, bC, eG, A int32
	var i, eH, kX, bD, kY, eI, eJ, eK, bE, kZ, eL, eM, k0, k1, bF, k2 int32
	var k3, eN, k4, cJ, k5, K, at, k6, k7, k8, au, k9, eO, eP, bG, av int32
	var eQ, la, cK, eR, eS, bH, bI, bJ, lb, lc, ld, bK, le, lf, lg, eT int32
	var lh, aw, ax, ay, az, aA, li, lj, lk, ll, lm, ln, bL, lo, lp, lq int32
	var cL, lr, eU, aB, ls, j, k, l, n, o, lt, lu, lv, lw, lx, ly int32
	var bM, lz, lA, lB int32
	bN = 0
	eV = m.G1
	if eV == 2 {
		goto t
	}
	q = l0
	e = l1
	cM = bN
	bO = bN
u:
	e4 = m.G1
	if e4 == 2 {
		goto v
	}
	d = bN
w:
	fb = m.G1
	if fb != 0 {
		goto x
	}
	L = base.B2i32(q&1 == 0)
y:
	fc = m.G1
	if fc == 0 {
		goto z
	}
	c = bO
A:
	fd = m.G1
	if c != 0 {
		goto B
	}
	cN = 1
C:
	if cN != 0 {
		goto D
	}
	aD = q
E:
	fi = m.G1
	cQ = 1
	fj = m.G1
	if fj != 0 {
		goto F
	}
	N = e & cQ
G:
	if N != 0 {
		goto H
	}
	cR = cQ
I:
	if cR != 0 {
		goto J
	}
	aT = aD
K:
	gH = m.G1
	if gH == 0 {
		goto L
	}
	t = aT
	aU = e
	b1 = N
M:
	gI = m.G1
	if gI == 0 {
		goto N
	}
	p = aU
	u = b1
O:
	gJ = m.G1
	if gJ == 0 {
		goto P
	}
	b2 = t
Q:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	b8 = b2
S:
	hh = m.G1
	if hh == 0 {
		aZ = b8
		cg = u
		goto T
	}
	b9 = b8
U:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	cf = b9
W:
	hP = m.G1
	if hP == 0 {
		goto X
	}
	dD = u
Y:
	aZ = cf
	cg = dD
T:
	dE = 1
	hQ = m.G1
	if hQ != 0 {
		goto Z
	}
	a0 = p<<(uint(dE)%32) | dE
aa:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(d == 5) != 0 {
		goto ab
	}
	cm = aZ
ac:
	iG = m.G1
	if iG == 0 {
		goto ad
	}
	ai = cm
	cn = a0
	be = cg
ae:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	bh = cn
ag:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	cu = ai
ai:
	j1 = m.G1
	if j1 == 0 {
		goto aj
	}
	em = cu
	cv = bh
	cw = be
ak:
	j2 = m.G1
	if j2 == 0 {
		goto al
	}
	bv = em
	cy = cv
am:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	cE = bv
ao:
	kA = m.G1
	if kA == 0 {
		goto ap
	}
	by = cE
	ez = cy
	eA = cw
aq:
	kB = m.G1
	if kB == 0 {
		goto ar
	}
	I = by
	cF = ez
	eC = eA
	eD = c
as:
	kC = m.G1
	if kC == 0 {
		goto at
	}
	cG = eC
au:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 9) != 0 {
		goto av
	}
	eU = cG
aw:
	aB = eU
f:
	ls = m.G1
	if ls == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	q = e0
	e = e3
	cM = e1
	bO = e2
	goto u
a:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = o
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = j
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = n
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 16
	m.StepsLeft = b
	return 0
v:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	d = fa
	goto w
x:
	L = cM
	goto y
z:
	if L != 0 {
		I = q
		cF = e
		eC = L
		eD = bO
		goto as
	}
	c = q >> 1
	goto A
B:
	cN = fd
	goto C
D:
	fe = m.G1
	cO = 0
	if base.B2i32(fe == cO)|base.B2i32(d == cO) != 0 {
		goto ay
	}
	cP = q
az:
	fh = m.G1
	if fh == 0 {
		goto aA
	}
	aD = cP
	goto E
ay:
	m.StepsLeft = b - 1
	ff = Fn4372(m, e)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = q
		k = e
		l = L
		n = c
		o = 0
		goto a
	}
	cP = ff
	goto az
aA:
	m.StepsLeft = b
	return 1
F:
	N = L
	goto G
H:
	cR = fi
	goto I
J:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 1) != 0 {
		goto aB
	}
	aG = aD
aC:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 2) != 0 {
		goto aD
	}
	bZ = aG
aE:
	gG = m.G1
	if gG == 0 {
		goto aF
	}
	aT = bZ
	goto K
aB:
	bP = 0
	fl = m.G1
	if fl == 2 {
		goto aG
	}
	O = c
	cS = bP
	cT = bP
aH:
	ft = m.G1
	if ft == 2 {
		goto aI
	}
	cU = bP
aJ:
	fA = m.G1
	if fA == 0 {
		goto aK
	}
	aE = cS
	aF = cT
aL:
	fC = m.G1
	cW = 0
	if base.B2i32(fC == cW)|base.B2i32(cU == cW) != 0 {
		goto aM
	}
	r = aE
aN:
	fF = m.G1
	if fF == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c1 = 1
	fQ = m.G1
	if fQ == c1 {
		j = aD
		k = e
		l = N
		n = c
		o = c1
		goto a
	}
	aG = c0
	goto aC
aG:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 12
	fp = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fr = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	O = fq
	cS = fr
	cT = fs
	goto aH
aP:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = O
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = aF
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	c0 = 0
	goto o
aI:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cU = fz
	goto aJ
aK:
	cV = O >> 31
	fB = *(*int32)(unsafe.Add(a, _consts[74]))
	aE = fB
	aF = cV ^ O - cV
	goto aL
aM:
	bR = 1
	m.StepsLeft = b - 1
	fD = Fn1529(m, aE, bR, bR)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == bR {
		goto aP
	}
	r = fD
	goto aN
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if bS&16384 != 0 {
		goto aQ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = aF
	cY = bS
	cZ = 1
aR:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cZ
	if O < 0 {
		goto aS
	}
aT:
	c0 = r
	goto o
aQ:
	cX = bS&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	cY = cX
	cZ = aF
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(r))) = cY & -8193
	goto aT
aD:
	bU = 0
	fS = m.G1
	if fS == 2 {
		goto aU
	}
	bV = aG
	aI = e
	c2 = bU
	P = bU
aV:
	f1 = m.G1
	if f1 == 2 {
		goto aW
	}
	B = bU
aX:
	f8 = m.G1
	c3 = 1
	f9 = m.G1
	if f9 != 0 {
		goto aY
	}
	aJ = aI & c3
aZ:
	if aJ != 0 {
		goto a0
	}
	c4 = c3
a1:
	if c4 != 0 {
		goto a2
	}
	aN = bV
	S = aI
	de = aJ
a3:
	gn = m.G1
	if gn == 0 {
		goto a4
	}
	aO = S
	aP = de
	aQ = P
a5:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(B == 3) != 0 {
		goto a6
	}
	aR = aN
a7:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(B == 4) != 0 {
		goto a8
	}
	dh = aR
a9:
	gv = m.G1
	if gv == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gF = m.G1
	if gF == 1 {
		j = aG
		k = e
		l = N
		n = c
		o = 2
		goto a
	}
	bZ = bY
	goto aE
aU:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 16
	fW = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(aH)))
	fY = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bV = fX
	aI = f0
	c2 = fY
	P = fZ
	goto aV
b:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = X
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = T
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = W
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 16
	bY = 0
	goto g
aW:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	B = f7
	goto aX
aY:
	aJ = c2
	goto aZ
a0:
	c4 = f8
	goto a1
a2:
	s = bV
	f = aI
	c5 = aJ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = m.G1
	if ga != 0 {
		goto bc
	}
	aK = base.B2i32(f == 0)
bd:
	gb = m.G1
	if gb == 0 {
		goto be
	}
	aL = aK
bf:
	gc = m.G1
	c9 = 0
	if base.B2i32(gc == c9)|base.B2i32(B == c9) != 0 {
		goto bg
	}
	aM = s
bh:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(B == 1) != 0 {
		goto bi
	}
	bW = aM
bj:
	gi = m.G1
	if gi == 0 {
		goto bk
	}
	C = bW
	Q = aL
h:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(B == 2) != 0 {
		goto bl
	}
	R = f
bm:
	gm = m.G1
	if gm == 0 {
		goto bn
	}
	dd = Q
bo:
	aN = C
	S = R
	de = dd
	goto a3
bc:
	aK = c5
	goto bd
be:
	if aK != 0 {
		C = s
		Q = aK
		goto h
	}
	c6 = f & 2
	if c6 != 0 {
		C = s
		Q = c6
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	c8 = base.B2i32(c7&31 != 10)
	if c7&31 != 10 {
		C = s
		Q = c8
		goto h
	}
	aL = c8
	goto bf
bg:
	da = 0
	m.StepsLeft = b - 1
	gd = Fn1610(m, s, da, f)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		T = s
		U = f
		V = aL
		W = P
		X = da
		goto b
	}
	aM = gd
	goto bh
bi:
	m.StepsLeft = b - 1
	gg = Fn1544(m, aM)
	a = m.M
	b = m.StepsLeft
	db = 1
	gh = m.G1
	if gh == db {
		T = aM
		U = f
		V = aL
		W = P
		X = db
		goto b
	}
	bW = gg
	goto bj
bk:
	bY = bW
	goto g
bl:
	m.StepsLeft = b - 1
	gk = Fn4372(m, f)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		T = C
		U = f
		V = Q
		W = P
		X = 2
		goto b
	}
	R = gk
	goto bm
bn:
	dc = base.B2i32(R&1 == 0)
	if R&1 == 0 {
		s = C
		f = R
		c5 = dc
		goto bb
	}
	dd = dc
	goto bo
a4:
	bX = 31
	df = S >> (uint(bX) % 32)
	dg = S>>1 ^ df - df
	aO = dg & bX
	aP = int32(uint32(S) >> (uint(bX) % 32))
	aQ = int32(uint32(dg) >> 5)
	goto a5
a6:
	m.StepsLeft = b - 1
	gq = Fn1603(m, aN, aP, aQ, aO)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		T = aN
		U = aO
		V = aP
		W = aQ
		X = 3
		goto b
	}
	aR = gq
	goto a7
a8:
	m.StepsLeft = b - 1
	gt = Fn1544(m, aR)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		T = aR
		U = aO
		V = aP
		W = aQ
		X = 4
		goto b
	}
	dh = gt
	goto a9
ba:
	bY = dh
	goto g
aF:
	m.StepsLeft = b
	return bZ
L:
	b0 = e >> 1
	if b0 == 0 {
		aB = aT
		goto f
	}
	t = b0
	aU = base.B2i32(0 <= b0)
	b1 = aT
	goto M
N:
	if aU != 0 {
		by = t
		ez = aU
		eA = b1
		goto aq
	}
	di = 0 - t
	p = di
	u = base.B2i32(31 < uint32(di))
	goto O
P:
	if u != 0 {
		b9 = t
		goto U
	}
	dj = base.B2i32(int32(uint32(c)>>(uint(t+31)%32)) == 0)
	if int32(uint32(c)>>(uint(t+31)%32)) == 0 {
		em = dj
		cv = p
		cw = u
		goto ak
	}
	b2 = dj
	goto Q
R:
	b3 = 0
	gL = m.G1
	if gL == 2 {
		goto bp
	}
	Y = c
	dk = b3
	dl = b3
bq:
	gT = m.G1
	if gT == 2 {
		goto br
	}
	dm = b3
bs:
	g0 = m.G1
	if g0 == 0 {
		goto bt
	}
	aV = dk
	aW = dl
bu:
	g2 = m.G1
	do = 0
	if base.B2i32(g2 == do)|base.B2i32(dm == do) != 0 {
		goto bv
	}
	v = aV
bw:
	g5 = m.G1
	if g5 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hg = m.G1
	if hg == 1 {
		j = b2
		k = p
		l = u
		n = c
		o = 3
		goto a
	}
	b8 = ds
	goto S
bp:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	gR = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	Y = gQ
	dk = gR
	dl = gS
	goto bq
by:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = Y
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = aW
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	ds = 0
	goto p
br:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dm = gZ
	goto bs
bt:
	dn = Y >> 31
	g1 = *(*int32)(unsafe.Add(a, _consts[74]))
	aV = g1
	aW = dn ^ Y - dn
	goto bu
bv:
	b5 = 1
	m.StepsLeft = b - 1
	g3 = Fn1529(m, aV, b5, b5)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == b5 {
		goto by
	}
	v = g3
	goto bw
bx:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b6&16384 != 0 {
		goto bz
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aW
	dq = b6
	dr = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = dr
	if Y < 0 {
		goto bB
	}
bC:
	ds = v
	goto p
bz:
	dp = b6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	dq = dp
	dr = aW
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(v))) = dq & -8193
	goto bC
V:
	ca = 0
	hj = m.G1
	if hj == 2 {
		goto bD
	}
	Z = c
	dt = ca
	du = ca
bE:
	hr = m.G1
	if hr == 2 {
		goto bF
	}
	dv = ca
bG:
	hy = m.G1
	if hy == 0 {
		goto bH
	}
	aX = dt
	aY = du
bI:
	hA = m.G1
	dx = 0
	if base.B2i32(hA == dx)|base.B2i32(dv == dx) != 0 {
		goto bJ
	}
	w = aX
bK:
	hD = m.G1
	if hD == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hO = m.G1
	if hO == 1 {
		j = b9
		k = p
		l = u
		n = c
		o = 4
		goto a
	}
	cf = dB
	goto W
bD:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 12
	hn = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(cb)))
	hp = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	Z = ho
	dt = hp
	du = hq
	goto bE
bM:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = 0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = Z
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = aY
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 12
	dB = 0
	goto q
bF:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	dv = hx
	goto bG
bH:
	dw = Z >> 31
	hz = *(*int32)(unsafe.Add(a, _consts[74]))
	aX = hz
	aY = dw ^ Z - dw
	goto bI
bJ:
	cc = 1
	m.StepsLeft = b - 1
	hB = Fn1529(m, aX, cc, cc)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == cc {
		goto bM
	}
	w = hB
	goto bK
bL:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if cd&16384 != 0 {
		goto bN
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = aY
	dz = cd
	dA = 1
bO:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = dA
	if Z < 0 {
		goto bP
	}
bQ:
	dB = w
	goto q
bN:
	dy = cd&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	dz = dy
	dA = aY
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(w))) = dz & -8193
	goto bQ
X:
	dC = base.B2i32(1073741823 < uint32(p))
	if 1073741823 < uint32(p) {
		ai = cf
		cn = p
		be = dC
		goto ae
	}
	dD = dC
	goto Y
Z:
	a0 = p
	goto aa
ab:
	ch = 0
	hS = m.G1
	if hS == 2 {
		goto bR
	}
	ci = aZ
	a2 = a0
	dF = ch
	aa = ch
bS:
	h1 = m.G1
	if h1 == 2 {
		goto bT
	}
	D = ch
bU:
	h8 = m.G1
	dG = 1
	h9 = m.G1
	if h9 != 0 {
		goto bV
	}
	a3 = a2 & dG
bW:
	if a3 != 0 {
		goto bX
	}
	dH = dG
bY:
	if dH != 0 {
		goto bZ
	}
	a7 = ci
	a8 = a2
	dR = a3
b0:
	io = m.G1
	if io == 0 {
		goto b1
	}
	a9 = a8
	ba = dR
	bb = aa
b2:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(D == 3) != 0 {
		goto b3
	}
	bc = a7
b4:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(D == 4) != 0 {
		goto b5
	}
	dV = bc
b6:
	iv = m.G1
	if iv == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iF = m.G1
	if iF == 1 {
		j = aZ
		k = a0
		l = cg
		n = c
		o = 5
		goto a
	}
	cm = cl
	goto ac
bR:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 16
	hW = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(a1)))
	hY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ci = hX
	a2 = h0
	dF = hY
	aa = hZ
	goto bS
c:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = ah
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ag
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 16
	cl = 0
	goto i
bT:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	D = h7
	goto bU
bV:
	a3 = dF
	goto bW
bX:
	dH = h8
	goto bY
bZ:
	x = ci
	g = a2
	dI = a3
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	if ia != 0 {
		goto b9
	}
	a4 = base.B2i32(g == 0)
ca:
	ib = m.G1
	if ib == 0 {
		goto cb
	}
	a5 = a4
cc:
	ic = m.G1
	dM = 0
	if base.B2i32(ic == dM)|base.B2i32(D == dM) != 0 {
		goto cd
	}
	a6 = x
ce:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(D == 1) != 0 {
		goto cf
	}
	cj = a6
cg:
	ij = m.G1
	if ij == 0 {
		goto ch
	}
	E = cj
	ab = a5
j:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(D == 2) != 0 {
		goto ci
	}
	ac = g
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	dQ = ab
cl:
	a7 = E
	a8 = ac
	dR = dQ
	goto b0
b9:
	a4 = dI
	goto ca
cb:
	if a4 != 0 {
		E = x
		ab = a4
		goto j
	}
	dJ = g & 2
	if dJ != 0 {
		E = x
		ab = dJ
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	dL = base.B2i32(dK&31 != 10)
	if dK&31 != 10 {
		E = x
		ab = dL
		goto j
	}
	a5 = dL
	goto cc
cd:
	dN = 1
	m.StepsLeft = b - 1
	id = Fn1610(m, x, dN, g)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == dN {
		ad = x
		ae = g
		af = a5
		ag = aa
		ah = 0
		goto c
	}
	a6 = id
	goto ce
cf:
	m.StepsLeft = b - 1
	ih = Fn1544(m, a6)
	a = m.M
	b = m.StepsLeft
	dO = 1
	ii = m.G1
	if ii == dO {
		ad = a6
		ae = g
		af = a5
		ag = aa
		ah = dO
		goto c
	}
	cj = ih
	goto cg
ch:
	cl = cj
	goto i
ci:
	m.StepsLeft = b - 1
	il = Fn4372(m, g)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		ad = E
		ae = g
		af = ab
		ag = aa
		ah = 2
		goto c
	}
	ac = il
	goto cj
ck:
	dP = base.B2i32(ac&1 == 0)
	if ac&1 == 0 {
		x = E
		g = ac
		dI = dP
		goto b8
	}
	dQ = dP
	goto cl
b1:
	dS = a8 >> 1
	ck = 31
	dT = a8 >> (uint(ck) % 32)
	dU = dS ^ dT - dT
	a9 = dU & ck
	ba = int32(uint32(dU) >> 5)
	bb = int32(uint32(dS^-1) >> (uint(ck) % 32))
	goto b2
b3:
	m.StepsLeft = b - 1
	iq = Fn1603(m, a7, bb, ba, a9)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		ad = a7
		ae = a9
		af = ba
		ag = bb
		ah = 3
		goto c
	}
	bc = iq
	goto b4
b5:
	m.StepsLeft = b - 1
	it = Fn1544(m, bc)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		ad = bc
		ae = a9
		af = ba
		ag = bb
		ah = 4
		goto c
	}
	dV = it
	goto b6
b7:
	cl = dV
	goto i
ad:
	m.StepsLeft = b
	return cm
af:
	dW = 0
	iI = m.G1
	if iI == 2 {
		goto cm
	}
	bf = 1073741824
	dY = dW
cn:
	iP = m.G1
	if iP == 2 {
		goto co
	}
	dZ = dW
cp:
	iW = m.G1
	if iW == 0 {
		goto cq
	}
	bg = dY
cr:
	iY = m.G1
	d0 = 0
	if base.B2i32(iY == d0)|base.B2i32(dZ == d0) != 0 {
		goto cs
	}
	F = bg
ct:
	i1 = m.G1
	if i1 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jc = m.G1
	if jc == 1 {
		j = ai
		k = cn
		l = be
		n = c
		o = 6
		goto a
	}
	bh = d4
	goto ag
cm:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 8
	iM = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(dX)))
	iO = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	bf = iN
	dY = iO
	goto cn
cv:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bf
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = bg
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 8
	d4 = 0
	goto r
co:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	dZ = iV
	goto cp
cq:
	iX = *(*int32)(unsafe.Add(a, _consts[74]))
	bg = iX
	goto cr
cs:
	co = 1
	m.StepsLeft = b - 1
	iZ = Fn1529(m, bg, co, co)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == co {
		goto cv
	}
	F = iZ
	goto ct
cu:
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d1&16384 != 0 {
		goto cw
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = bf
	d2 = 1
cx:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = d2
	d4 = F
	goto r
cw:
	*(*int32)(unsafe.Add(a, uint32(F))) = d1&-16744449 | 32768
	d2 = bf
	goto cx
ah:
	cp = 0
	je = m.G1
	if je == 2 {
		goto cy
	}
	cq = ai
	bj = bh
	d5 = cp
	aj = cp
cz:
	jn = m.G1
	if jn == 2 {
		goto cA
	}
	G = cp
cB:
	ju = m.G1
	d6 = 1
	jv = m.G1
	if jv != 0 {
		goto cC
	}
	bk = bj & d6
cD:
	if bk != 0 {
		goto cE
	}
	d7 = d6
cF:
	if d7 != 0 {
		goto cG
	}
	bo = cq
	bp = bj
	eh = bk
cH:
	jJ = m.G1
	if jJ == 0 {
		goto cI
	}
	bq = bp
	br = eh
	bs = aj
cJ:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(G == 3) != 0 {
		goto cK
	}
	bt = bo
cL:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(G == 4) != 0 {
		goto cM
	}
	el = bt
cN:
	jQ = m.G1
	if jQ == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j0 = m.G1
	if j0 == 1 {
		j = ai
		k = bh
		l = be
		n = c
		o = 7
		goto a
	}
	cu = ct
	goto ai
cy:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 16
	ji = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(bi)))
	jk = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cq = jj
	bj = jm
	d5 = jk
	aj = jl
	goto cz
d:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = aq
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = am
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ap
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 16
	ct = 0
	goto k
cA:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	G = jt
	goto cB
cC:
	bk = d5
	goto cD
cE:
	d7 = ju
	goto cF
cG:
	y = cq
	h = bj
	d8 = bk
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = m.G1
	if jw != 0 {
		goto cQ
	}
	bl = base.B2i32(h == 0)
cR:
	jx = m.G1
	if jx == 0 {
		goto cS
	}
	bm = bl
cT:
	jy = m.G1
	ec = 0
	if base.B2i32(jy == ec)|base.B2i32(G == ec) != 0 {
		goto cU
	}
	bn = y
cV:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(G == 1) != 0 {
		goto cW
	}
	cr = bn
cX:
	jE = m.G1
	if jE == 0 {
		goto cY
	}
	H = cr
	ak = bm
l:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(G == 2) != 0 {
		goto cZ
	}
	al = h
c0:
	jI = m.G1
	if jI == 0 {
		goto c1
	}
	eg = ak
c2:
	bo = H
	bp = al
	eh = eg
	goto cH
cQ:
	bl = d8
	goto cR
cS:
	if bl != 0 {
		H = y
		ak = bl
		goto l
	}
	d9 = h & 2
	if d9 != 0 {
		H = y
		ak = d9
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	eb = base.B2i32(ea&31 != 10)
	if ea&31 != 10 {
		H = y
		ak = eb
		goto l
	}
	bm = eb
	goto cT
cU:
	ed = 1
	m.StepsLeft = b - 1
	jz = Fn1610(m, y, ed, h)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == ed {
		am = y
		an = h
		ao = bm
		ap = aj
		aq = 0
		goto d
	}
	bn = jz
	goto cV
cW:
	m.StepsLeft = b - 1
	jC = Fn1544(m, bn)
	a = m.M
	b = m.StepsLeft
	ee = 1
	jD = m.G1
	if jD == ee {
		am = bn
		an = h
		ao = bm
		ap = aj
		aq = ee
		goto d
	}
	cr = jC
	goto cX
cY:
	ct = cr
	goto k
cZ:
	m.StepsLeft = b - 1
	jG = Fn4372(m, h)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		am = H
		an = h
		ao = ak
		ap = aj
		aq = 2
		goto d
	}
	al = jG
	goto c0
c1:
	ef = base.B2i32(al&1 == 0)
	if al&1 == 0 {
		y = H
		h = al
		d8 = ef
		goto cP
	}
	eg = ef
	goto c2
cI:
	ei = bp >> 1
	cs = 31
	ej = bp >> (uint(cs) % 32)
	ek = ei ^ ej - ej
	bq = ek & cs
	br = int32(uint32(ek) >> 5)
	bs = int32(uint32(ei^-1) >> (uint(cs) % 32))
	goto cJ
cK:
	m.StepsLeft = b - 1
	jL = Fn1603(m, bo, bs, br, bq)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		am = bo
		an = bq
		ao = br
		ap = bs
		aq = 3
		goto d
	}
	bt = jL
	goto cL
cM:
	m.StepsLeft = b - 1
	jO = Fn1544(m, bt)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		am = bt
		an = bq
		ao = br
		ap = bs
		aq = 4
		goto d
	}
	el = jO
	goto cN
cO:
	ct = el
	goto k
aj:
	m.StepsLeft = b
	return cu
al:
	cx = c << (uint(cv) % 32)
	en = 0
	eo = base.B2i32(int32(int64(cx)+int64(int32(1073741824))) < en)
	if eo != en {
		bv = cx
		cy = eo
		goto am
	}
	ep = 1
	m.StepsLeft = b
	return cx<<(uint(ep)%32) | ep
an:
	cz = 0
	j4 = m.G1
	if j4 == 2 {
		goto c3
	}
	ar = bv
	eq = cz
	er = cz
c4:
	kc = m.G1
	if kc == 2 {
		goto c5
	}
	es = cz
c6:
	kj = m.G1
	if kj == 0 {
		goto c7
	}
	bw = eq
	bx = er
c8:
	kl = m.G1
	eu = 0
	if base.B2i32(kl == eu)|base.B2i32(es == eu) != 0 {
		goto c9
	}
	z = bw
da:
	ko = m.G1
	if ko == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kz = m.G1
	if kz == 1 {
		j = bv
		k = cy
		l = cw
		n = c
		o = 8
		goto a
	}
	cE = ey
	goto ao
c3:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 12
	j8 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	ka = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ar = j9
	eq = ka
	er = kb
	goto c4
dc:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = 0
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ar
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bx
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 12
	ey = 0
	goto s
c5:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	es = ki
	goto c6
c7:
	et = ar >> 31
	kk = *(*int32)(unsafe.Add(a, _consts[74]))
	bw = kk
	bx = et ^ ar - et
	goto c8
c9:
	cB = 1
	m.StepsLeft = b - 1
	km = Fn1529(m, bw, cB, cB)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == cB {
		goto dc
	}
	z = km
	goto da
db:
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if cC&16384 != 0 {
		goto dd
	}
	kp = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = bx
	ew = cC
	ex = 1
de:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = ex
	if ar < 0 {
		goto df
	}
dg:
	ey = z
	goto s
dd:
	ev = cC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(z))) = ev
	ew = ev
	ex = bx
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(z))) = ew & -8193
	goto dg
ap:
	m.StepsLeft = b
	return cE
ar:
	if !(31 <= uint32(by)) {
		eB = 1
		m.StepsLeft = b
		return c>>(uint(by)%32)<<(uint(eB)%32) | eB
	}
	m.StepsLeft = b
	return c>>31 | 1
at:
	bz = 2
	if I == 0 {
		aB = bz
		goto f
	}
	if I&2 != 0 {
		aB = bz
		goto f
	}
	kD = *(*int32)(unsafe.Add(a, uint32(I)))
	if kD&31 != 10 {
		aB = bz
		goto f
	}
	cG = bz
	goto au
av:
	cH = 0
	kF = m.G1
	if kF == 2 {
		goto dh
	}
	cI = I
	bB = cF
	eE = cH
	as = cH
di:
	kO = m.G1
	if kO == 2 {
		goto dj
	}
	J = cH
dk:
	kV = m.G1
	eF = 1
	kW = m.G1
	if kW != 0 {
		goto dl
	}
	bC = bB & eF
dm:
	if bC != 0 {
		goto dn
	}
	eG = eF
do:
	if eG != 0 {
		goto dp
	}
	bG = cI
	av = bB
	eQ = bC
dq:
	la = m.G1
	if la == 0 {
		goto dr
	}
	bH = av
	bI = eQ
	bJ = as
ds:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(J == 3) != 0 {
		goto dt
	}
	bK = bG
du:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(J == 4) != 0 {
		goto dv
	}
	eT = bK
dw:
	lh = m.G1
	if lh == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lr = m.G1
	if lr == 1 {
		j = I
		k = cF
		l = cG
		n = eD
		o = 9
		goto a
	}
	eU = cL
	goto aw
dh:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 16
	kJ = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(bA)))
	kL = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cI = kK
	bB = kN
	eE = kL
	as = kM
	goto di
e:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = aA
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = az
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 16
	cL = 0
	goto m
dj:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	J = kU
	goto dk
dl:
	bC = eE
	goto dm
dn:
	eG = kV
	goto do
dp:
	A = cI
	i = bB
	eH = bC
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = m.G1
	if kX != 0 {
		goto dz
	}
	bD = base.B2i32(i == 0)
dA:
	kY = m.G1
	if kY == 0 {
		goto dB
	}
	bE = bD
dC:
	kZ = m.G1
	eL = 0
	if base.B2i32(kZ == eL)|base.B2i32(J == eL) != 0 {
		goto dD
	}
	bF = A
dE:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(J == 1) != 0 {
		goto dF
	}
	cJ = bF
dG:
	k5 = m.G1
	if k5 == 0 {
		goto dH
	}
	K = cJ
	at = bE
n:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(J == 2) != 0 {
		goto dI
	}
	au = i
dJ:
	k9 = m.G1
	if k9 == 0 {
		goto dK
	}
	eP = at
dL:
	bG = K
	av = au
	eQ = eP
	goto dq
dz:
	bD = eH
	goto dA
dB:
	if bD != 0 {
		K = A
		at = bD
		goto n
	}
	eI = i & 2
	if eI != 0 {
		K = A
		at = eI
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	eK = base.B2i32(eJ&31 != 10)
	if eJ&31 != 10 {
		K = A
		at = eK
		goto n
	}
	bE = eK
	goto dC
dD:
	eM = 0
	m.StepsLeft = b - 1
	k0 = Fn1610(m, A, eM, i)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		aw = A
		ax = i
		ay = bE
		az = as
		aA = eM
		goto e
	}
	bF = k0
	goto dE
dF:
	m.StepsLeft = b - 1
	k3 = Fn1544(m, bF)
	a = m.M
	b = m.StepsLeft
	eN = 1
	k4 = m.G1
	if k4 == eN {
		aw = bF
		ax = i
		ay = bE
		az = as
		aA = eN
		goto e
	}
	cJ = k3
	goto dG
dH:
	cL = cJ
	goto m
dI:
	m.StepsLeft = b - 1
	k7 = Fn4372(m, i)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		aw = K
		ax = i
		ay = at
		az = as
		aA = 2
		goto e
	}
	au = k7
	goto dJ
dK:
	eO = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		A = K
		i = au
		eH = eO
		goto dy
	}
	eP = eO
	goto dL
dr:
	cK = 31
	eR = av >> (uint(cK) % 32)
	eS = av>>1 ^ eR - eR
	bH = eS & cK
	bI = int32(uint32(av) >> (uint(cK) % 32))
	bJ = int32(uint32(eS) >> 5)
	goto ds
dt:
	m.StepsLeft = b - 1
	lc = Fn1603(m, bG, bI, bJ, bH)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		aw = bG
		ax = bH
		ay = bI
		az = bJ
		aA = 3
		goto e
	}
	bK = lc
	goto du
dv:
	m.StepsLeft = b - 1
	lf = Fn1544(m, bK)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		aw = bK
		ax = bH
		ay = bI
		az = bJ
		aA = 4
		goto e
	}
	eT = lf
	goto dw
dx:
	cL = eT
	goto m
ax:
	m.StepsLeft = b
	return aB
}
func Fn4357(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, aY, aZ, a0, a1, a2, h, a3, a4, a5, a6, a7, a8, a9, ba, b int32
	var c, ar, B, as, i, at, e, bb, bc, bd, be, bf, bg, bh, n, bi int32
	var bj, au, o, f, C, bk, P, Q, bl, av, p, q, aw, bm, ax, bn int32
	var ay, az, bo, aA, bp, aB, aj, aC, aD, ak, R, D, bq, aE, al, br int32
	var aF, am, bs, bt, bu, bv, bw, aG, bx, by, aH, aI, bz, bA, bB, bC int32
	var bD, bE, bF, aJ, bG, bH, aK, bI, S, T, bJ, bK, aL, U, bL, aM int32
	var bM, bN, aN, an, bO, bP, bQ, bR, bS, bT, bU, aO, bV, bW, bX, aP int32
	var bY, g, bZ, b0, b1, b2, aQ, r, V, b3, ao, b4, W, E, F, b5 int32
	var b6, aR, b7, X, b8, b9, aS, s, Y, Z, aa, aT, ca, aU, t, u int32
	var v, ab, cb, cc, ac, cd, ce, cf, G, cg, aV, ch, ci, cj, ap, aW int32
	var ck, aX, w, x, y, l, z, A, cl, ad, ae, af, ag, ah, ai, cm int32
	var cn, aq, co, cp, cq, H, I, J, K, L, N, O, cr, cs, ct, cu int32
	var cv, cw, j, cx, cy, cz int32
	k = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	b = l0
	c = l1
	ar = k
	B = k
	as = k
	i = k
	at = k
	e = k
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	n = k
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	o = ar
	f = as
	C = at
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	ak = o
	R = B
	D = i
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	al = ak
s:
	br = m.G1
	aF = 0
	if base.B2i32(br == aF)|base.B2i32(n == aF) != 0 {
		goto t
	}
	g = R
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	r = al
	V = D
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	W = g
	E = V
	F = e
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	X = W
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	aS = r
C:
	s = aS
	Y = X
	Z = E
	aa = F
d:
	if s != 0 {
		goto D
	}
	aT = c + 16
E:
	ca = m.G1
	if ca != 0 {
		goto F
	}
	aU = aT
G:
	t = Y
	u = Z
	v = aa
	ab = aU
f:
	cb = m.G1
	if cb == 0 {
		goto H
	}
	ac = ab
I:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 2) != 0 {
		goto J
	}
	G = ac
K:
	cg = m.G1
	if G != 0 {
		goto L
	}
	aV = 1
M:
	if aV == 0 {
		w = b
		x = G
		y = t
		l = f
		z = u
		A = v
		goto a
	}
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto N
	}
	ap = b
O:
	if ap != 0 {
		goto P
	}
	aW = 2
Q:
	ck = m.G1
	if ck != 0 {
		goto R
	}
	aX = aW
S:
	w = ap
	x = G
	y = t
	l = aX
	z = u
	A = v
a:
	cl = m.G1
	if cl == 0 {
		goto T
	}
	ad = w
	ae = x
	af = y
	ag = l
	ah = z
	ai = A
e:
	cm = m.G1
	if cm == 0 {
		goto U
	}
	aq = ad
V:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 4) != 0 {
		goto W
	}
X:
	cq = m.G1
	if cq == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = a3
	c = ba
	ar = a4
	B = a5
	as = a6
	i = a7
	at = a8
	e = a9
	goto k
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 32
	m.StepsLeft = d
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	n = bh
	goto m
n:
	bj = m.G0
	au = bj - 16
	m.G0 = au
	o = base.B2i32(b == c)
	f = 6
	C = au
	goto o
p:
	if o != 0 {
		w = b
		x = o
		y = B
		l = f
		z = i
		A = e
		goto a
	}
	if c == 0 {
		ad = b
		ae = o
		af = B
		ag = f
		ah = i
		ai = e
		goto e
	}
	if c&3 != 0 {
		ad = b
		ae = o
		af = B
		ag = f
		ah = i
		ai = e
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = P & 31
	if Q != 2 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl&31 != 2 {
		goto c
	}
	av = 88
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+av))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b+av))))
	if uint32(p) < uint32(q) {
		goto Z
	}
	if uint32(p) <= uint32(q) {
		w = b
		x = p
		y = q
		l = 2
		z = i
		A = e
		goto a
	}
	az = 2
	bo = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aA = *(*int32)(unsafe.Add(a, uint32(bo+q<<(uint(az)%32))))
	bp = base.B2i32(aA == b)
	if aA == b {
		goto aa
	}
	aB = az
ab:
	w = bp
	x = p
	y = q
	l = aB
	z = i
	A = e
	goto a
c:
	aj = base.B2i32(P&30 == 2)
	if aj == 0 {
		goto ac
	}
	aD = Q
ad:
	ak = base.B2i32(P&65536 == 0)
	R = aD
	D = aj
	goto q
Z:
	aw = 2
	bm = *(*int32)(unsafe.Add(a, uint32(b+52)))
	ax = *(*int32)(unsafe.Add(a, uint32(bm+p<<(uint(aw)%32))))
	bn = base.B2i32(c == ax)
	if c == ax {
		goto ae
	}
	ay = aw
af:
	w = bn
	x = p
	y = q
	l = ay
	z = i
	A = e
	goto a
ae:
	ay = 6
	goto af
aa:
	aB = 0
	goto ab
ac:
	aC = base.B2i32(Q != 28)
	if Q != 28 {
		ad = b
		ae = P
		af = aC
		ag = f
		ah = aj
		ai = e
		goto e
	}
	aD = aC
	goto ad
r:
	if ak == 0 {
		goto ag
	}
ah:
	t = R
	u = D
	v = e
	ab = c + 16
	goto f
ai:
	al = aE
	goto s
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aE != 0 {
		goto ai
	}
	goto ah
t:
	am = 0
	bs = m.G1
	if bs == 2 {
		goto aj
	}
	aH = am
	aI = am
ak:
	bz = m.G1
	if bz == 2 {
		goto al
	}
	aJ = am
am:
	bG = m.G1
	if bG == 0 {
		goto an
	}
	S = aH
	T = aI
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	U = S
aq:
	bL = m.G1
	aM = 0
	if base.B2i32(bL == aM)|base.B2i32(aJ == aM) != 0 {
		goto ar
	}
	aN = U
as:
	an = aN
g:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G1
	if bY == 1 {
		H = b
		I = al
		J = R
		K = f
		L = D
		N = e
		O = 0
		goto b
	}
	g = aP
	goto u
aj:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	by = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = bx
	aI = by
	goto ak
au:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = U
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = T
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	aP = 0
	goto h
al:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aJ = bF
	goto am
an:
	bH = m.G0
	aK = bH - 16
	m.G0 = aK
	bI = *(*int32)(unsafe.Add(a, _consts[49]))
	S = bI
	T = aK
	goto ao
ap:
	if S == 0 {
		goto av
	}
	bK = *(*int32)(unsafe.Add(a, _consts[50]))
	if bK == 0 {
		an = S
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aL
	U = aL
	goto aq
av:
	an = 18634480
	goto g
ar:
	m.StepsLeft = d - 1
	bM = Fn7137(m, U)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto au
	}
	aN = bM
	goto as
at:
	m.G0 = T + 16
	aP = an
	goto h
v:
	if g == 0 {
		goto i
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if b0 != 0 {
		goto i
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if b1 == 0 {
		t = g
		u = D
		v = e
		ab = c + 16
		goto f
	}
i:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aQ = 0
	r = aQ
	V = base.B2i32(b2&1 == aQ)
	goto w
x:
	if V != 0 {
		s = r
		Y = g
		Z = V
		aa = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ao == 0 {
		s = r
		Y = g
		Z = ao
		aa = e
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	W = b4
	E = ao
	F = C + 12
	goto y
z:
	m.StepsLeft = d - 1
	b6 = Fn5738(m, E, W, F)
	a = m.M
	d = m.StepsLeft
	aR = 1
	b7 = m.G1
	if b7 == aR {
		H = b
		I = r
		J = W
		K = f
		L = E
		N = F
		O = aR
		goto b
	}
	X = b6
	goto A
B:
	if X == 0 {
		s = r
		Y = X
		Z = E
		aa = F
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aS = b9
	goto C
D:
	aT = s
	goto E
F:
	aU = s
	goto G
H:
	cc = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	ac = cc
	goto I
J:
	m.StepsLeft = d - 1
	ce = Fn4350(m, b, ac)
	a = m.M
	d = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		H = b
		I = ac
		J = t
		K = f
		L = u
		N = v
		O = 2
		goto b
	}
	G = ce
	goto K
L:
	aV = cg
	goto M
N:
	m.StepsLeft = d - 1
	ci = Fn4350(m, c, b)
	a = m.M
	d = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		H = b
		I = G
		J = t
		K = f
		L = u
		N = v
		O = 3
		goto b
	}
	ap = ci
	goto O
P:
	aW = 0
	goto Q
R:
	aX = f
	goto S
T:
	m.G0 = C + 16
	m.StepsLeft = d
	return l
U:
	cn = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = cn
	goto V
W:
	m.StepsLeft = d - 1
	Fn2269(m, aq, 16860335, 0)
	a = m.M
	d = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		H = aq
		I = ae
		J = af
		K = ag
		L = ah
		N = ai
		O = 4
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cu, cv, cw, cx, cy, h, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var aI, Z, aa, w, bg, bh, ab, J, ac, cI, cJ, cK, cL, cM, cN, cO int32
	var o, cP, cQ, K, bi, ad, e, j, cR, bj, aJ, cS, cT, cU, cV, cW int32
	var bk, cX, cY, ae, bl, cZ, c0, c1, c2, c3, c4, c5, bm, c6, bn, p int32
	var bo, c7, c8, c9, bp, da, db, aK, dc, bq, dd, de, df, dg, dh, di int32
	var dj, br, dk, dl, dm, bs, dn, bt, do, dp, af, dq, aL, dr, ds, dt int32
	var du, dv, aM, dw, dx, dy, ag, bu, aN, dz, dA, dB, dC, dD, dE, dF int32
	var ah, dG, dH, bv, L, dI, bw, dJ, dK, N, dL, ai, dM, aj, dN, dO int32
	var dP, ak, dQ, bx, dR, dS, al, dT, dU, dV, aO, dW, dX, dY, aP, aQ int32
	var aR, dZ, d0, d1, d2, d3, d4, aS, d5, d6, d7, by, d8, d9, aT, bz int32
	var ea, eb, aU, c, k, x, ec, d, bA, ed, bB, O, bC, bD, P, ee int32
	var bE, Q, bF, bG, R, ef, aV, S, bH, bI, T, eg, bJ, bK, f, g int32
	var l, eh, am, aW, ei, bL, bM, bN, bO, aX, aY, an, y, z, ao, bP int32
	var ej, bQ, bR, bS, bT, ek, bU, ap, U, q, el, aq, em, V, en, eo int32
	var ep, eq, er, r, es, et, eu, ev, ew, ex, ey, aZ, W, a0, bV, bW int32
	var ar, as, ez, eA, eB, eC, eD, eE, eF, at, eG, eH, bX, au, av, eI int32
	var eJ, aw, eK, bY, bZ, eL, eM, X, eN, b0, ax, eO, b1, eP, b2, eQ int32
	var A, eR, b3, eS, b4, a1, a2, eT, eU, eV, a3, eW, a4, a5, a6, a7 int32
	var a8, eX, eY, eZ, e0, e1, e2, s, e3, e4, e5, b5, e6, a9, e7, b6 int32
	var e8, b7, ba, b8, ay, e9, az, fa, b9, fb, fc, ca, cb, aA, t, u int32
	var B, fd, cc, fe, ff, fg, fh, fi, cd, fj, fk, aB, ce, fl, bb, fm int32
	var fn, fo, fp, fq, fr, fs, ft, cf, fu, fv, bc, fw, cg, fx, fy, bd int32
	var fz, fA, fB, fC, fD, fE, ch, fF, fG, fH, ci, fI, aC, fJ, fK, fL int32
	var fM, aD, fN, cj, ck, cl, fO, cm, fP, cn, aE, aF, aG, aH, fQ, co int32
	var cp, cq, cr, fR, fS, be, fT, fU, fV, C, D, E, F, G, H, fW int32
	var fX, fY, fZ, f0, f1, i, f2, f3, f4 int32
	var f5, n, cs, f6, bf, Y, ct, I float64
	v = 0
	cu = m.G1
	if cu == 2 {
		goto u
	}
	aI = l0
	Z = l1
	aa = l2
	w = l3
	bg = v
	bh = v
	ab = v
	J = v
	ac = v
	n = float64(0)
v:
	cI = m.G1
	if cI == 2 {
		goto w
	}
	o = v
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	ad = aI
	e = bg
	j = bh
z:
	cR = m.G1
	bj = 0
	if base.B2i32(cR == bj)|base.B2i32(o == bj) != 0 {
		goto A
	}
	bt = ad
B:
	do = m.G1
	if do == 0 {
		goto C
	}
	af = bt
D:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
F:
	d9 = m.G1
	if d9 == 0 {
		goto G
	}
	c = af
	k = ab
	x = ac
H:
	ec = m.G1
	if ec == 0 {
		goto I
	}
	ap = j
	U = k
	q = J
J:
	el = m.G1
	if el == 0 {
		goto K
	}
	aq = ap
L:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(o == 2) != 0 {
		goto M
	}
	a9 = aq
N:
	e7 = m.G1
	if e7 == 0 {
		ay = a9
		goto O
	}
	b6 = a9
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	b8 = b6
R:
	ay = b8
O:
	e9 = m.G1
	if e9 == 0 {
		goto S
	}
T:
	az = ay
g:
	fa = m.G1
	if fa == 0 {
		goto U
	}
	ca = c
	cb = U
V:
	aA = ca
	t = az
	u = cb
	B = q
h:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(o == 3) != 0 {
		goto W
	}
	aC = aA
X:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(o == 4) != 0 {
		goto Y
	}
	bf = n
Z:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	cn = aC
ab:
	aE = cn
	aF = t
	aG = u
	aH = B
	Y = bf
d:
	fQ = m.G1
	if fQ == 0 {
		goto ac
	}
	co = aE
	cp = aF
	cq = aG
	cr = aH
	ct = Y
ad:
	fR = m.G1
	if fR == 0 {
		goto ae
	}
	be = co
af:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(o == 5) != 0 {
		goto ag
	}
ah:
	fV = m.G1
	if fV == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 44
	cy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	f5 = *(*float64)(unsafe.Add(a, uint32(h)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = cz
	Z = cH
	aa = cA
	w = cB
	bg = cC
	bh = cD
	ab = cE
	J = cF
	ac = cG
	n = f5
	goto v
b:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = H
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = G
	*(*float64)(unsafe.Add(a, uint32(i)+36)) = I
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 44
	m.StepsLeft = b
	return float64(0)
w:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	o = cO
	goto x
y:
	cQ = m.G0
	K = cQ - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aI
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bi
	ad = K + 12
	e = K
	j = bi
	goto z
A:
	aJ = 0
	cS = m.G1
	if cS == 2 {
		goto aj
	}
	ae = ad
	bl = aJ
ak:
	cZ = m.G1
	if cZ == 2 {
		goto al
	}
	bm = aJ
am:
	c6 = m.G1
	if c6 == 0 {
		goto an
	}
	p = bl
	bo = aJ
ao:
	c7 = m.G1
	if c7 == 0 {
		goto ap
	}
aq:
	c9 = m.G1
	bp = 0
	if base.B2i32(c9 == bp)|base.B2i32(bm == bp) != 0 {
		goto ar
	}
	aK = p
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
au:
	bq = aK
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		C = ad
		D = j
		E = ab
		F = J
		G = ac
		I = n
		H = 0
		goto b
	}
	bt = bs
	goto B
aj:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bk)))
	cY = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ae = cX
	bl = cY
	goto ak
ax:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ae
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = p
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	bs = 0
	goto i
al:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bm = c5
	goto am
an:
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = bn
	bo = base.B2i32(bn == 0)
	goto ao
ap:
	if bo != 0 {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c8&31 == 5 {
		bq = p
		goto av
	}
j:
	goto aq
ar:
	m.StepsLeft = b - 1
	da = Fn4368(m, p, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto ax
	}
	aK = da
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK
	goto au
aw:
	bs = bq
	goto i
C:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = dp
	goto D
E:
	aL = 0
	dr = m.G1
	if dr == 2 {
		goto ay
	}
	ag = af
	bu = aL
	aN = aL
az:
	dz = m.G1
	if dz == 2 {
		goto aA
	}
	ah = aL
aB:
	dG = m.G1
	if dG == 0 {
		goto aC
	}
	L = bu
aD:
	dI = m.G1
	bw = 0
	if base.B2i32(dI == bw)|base.B2i32(ah == bw) != 0 {
		goto aE
	}
	N = ag
aF:
	dL = m.G1
	if dL != 0 {
		goto aG
	}
	ai = base.B2i32(N == -1)
aH:
	dM = m.G1
	if dM == 0 {
		goto aI
	}
	ak = N
aJ:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ah == 1) != 0 {
		goto aK
	}
aL:
	dS = m.G1
	if dS == 0 {
		goto aM
	}
	al = ak
k:
	dT = m.G1
	if dT == 0 {
		goto aN
	}
	aO = al
aO:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(ah == 2) != 0 {
		goto aP
	}
aQ:
	dY = m.G1
	if dY == 0 {
		goto aR
	}
l:
	by = 1
	d8 = m.G1
	if d8 == by {
		C = af
		D = j
		E = ab
		F = J
		G = ac
		I = n
		H = by
		goto b
	}
	goto F
ay:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	dx = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ag = dw
	bu = dy
	aN = dx
	goto az
e:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aR
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aP
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aQ
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	goto l
aA:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ah = dF
	goto aB
aC:
	dH = m.G0
	bv = dH - 16
	m.G0 = bv
	L = bv
	goto aD
aE:
	m.StepsLeft = b - 1
	dJ = Fn1843(m, ag)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aP = ag
		aQ = aN
		aR = 0
		goto e
	}
	N = dJ
	goto aF
aG:
	ai = aN
	goto aH
aI:
	if ai != 0 {
		dP = *(*int32)(unsafe.Add(a, _consts[14]))
		ak = dP
		goto aJ
	}
	if 3 <= uint32(N) {
		goto aS
	}
aT:
	m.G0 = L + 16
	goto l
aS:
	m.StepsLeft = b - 1
	aj = Fn1850(m, N)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if dN != 1 {
		al = aj
		goto k
	}
	m.StepsLeft = b - 1
	dO = Fn1840(m, aj)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		al = aj
		goto k
	}
	goto aT
aK:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16794853, 0)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dR = m.G1
	if dR == bx {
		aP = ak
		aQ = ai
		aR = bx
		goto e
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dU = *(*int32)(unsafe.Add(a, uint32(al+4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = dU
	dV = *(*int32)(unsafe.Add(a, _consts[26]))
	aO = dV
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2269(m, aO, 16808292, L)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aP = aO
		aQ = ai
		aR = 2
		goto e
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = aT + 16
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if ea&32 != 0 {
		goto aU
	}
	aU = bz
aV:
	c = aU
	k = aT
	x = base.B2i32(aU == 0)
	goto H
aU:
	eb = *(*int32)(unsafe.Add(a, uint32(bz)))
	aU = eb
	goto aV
I:
	if x != 0 {
		aA = c
		t = j
		u = k
		B = J
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if Z == 0 {
		goto m
	}
	bA = 0
	if c&3 == bA {
		goto n
	}
	if d == 0 {
		goto n
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ed == 0 {
		goto aW
	}
	bB = 1
	O = d - bB
	bC = 0
	bD = base.B2i32(O != bC)
	P = c + bB
	if P&3 == bC {
		f = P
		g = O
		l = bD
		goto a
	}
	if O == 0 {
		f = P
		g = O
		l = bD
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ee == 0 {
		y = P
		z = O
		goto c
	}
	bE = 2
	Q = d - bE
	bF = 0
	bG = base.B2i32(Q != bF)
	R = c + bE
	if R&3 == bF {
		f = R
		g = Q
		l = bG
		goto a
	}
	if Q == 0 {
		f = R
		g = Q
		l = bG
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ef == 0 {
		y = R
		z = Q
		goto c
	}
	aV = 3
	S = d - aV
	bH = 0
	bI = base.B2i32(S != bH)
	T = c + aV
	if T&aV == bH {
		f = T
		g = S
		l = bI
		goto a
	}
	if S == 0 {
		f = T
		g = S
		l = bI
		goto a
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if eg == 0 {
		y = T
		z = S
		goto c
	}
	bJ = 4
	bK = d - bJ
	f = c + bJ
	g = bK
	l = base.B2i32(bK != 0)
a:
	if l == 0 {
		goto o
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eh == 0 {
		aY = f
		an = g
		goto p
	}
	if uint32(g) < 4 {
		aY = f
		an = g
		goto p
	}
	am = f
	aW = g
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(am)))
	bL = ei ^ 0
	bM = -2139062144
	if (16843008-bL|bL)&bM != bM {
		y = am
		z = aW
		goto c
	}
	bN = 4
	bO = am + bN
	aX = aW - bN
	if 3 < uint32(aX) {
		am = bO
		aW = aX
		goto aX
	}
	aY = bO
	an = aX
p:
	if an == 0 {
		goto o
	}
	y = aY
	z = an
c:
	ao = y
	bP = z
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 0 == ej {
		goto aZ
	}
	bQ = 1
	bR = bP - bQ
	if bR != 0 {
		ao = ao + bQ
		bP = bR
		goto aY
	}
o:
	bS = 0
a0:
	if bS == 0 {
		goto m
	}
	if aa != 0 {
		co = c
		cp = j
		cq = k
		cr = d
		ct = n
		goto ad
	}
	cs = float64(0)
	bT = base.B2i32(w == 0)
	if w == 0 {
		aE = bT
		aF = j
		aG = k
		aH = d
		Y = cs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	aE = bT
	aF = j
	aG = k
	aH = d
	Y = cs
	goto d
m:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	if ek == 0 {
		goto a1
	}
	bU = d + 1
	ap = base.B2i32(uint32(bU) < 1024)
	U = bU
	q = d
	goto J
n:
	f = c
	g = d
	l = base.B2i32(d != bA)
	goto a
aW:
	y = c
	z = d
	goto c
aZ:
	bS = ao
	goto a0
a1:
	aA = c
	t = c
	u = k
	B = d
	goto h
K:
	if ap != 0 {
		b6 = ap
		goto P
	}
	aq = e + 8
	goto L
M:
	V = 0
	en = m.G1
	if en == 2 {
		goto a2
	}
	aZ = aq
	W = U
	a0 = 1
	bV = V
	bW = V
	ar = V
	as = V
a3:
	ez = m.G1
	if ez == 2 {
		goto a4
	}
	at = V
a5:
	eG = m.G1
	if eG == 0 {
		goto a6
	}
	au = bV
	av = bW
a7:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
	aw = aZ
a9:
	eK = m.G1
	bY = 0
	if base.B2i32(eK == bY)|base.B2i32(at == bY) != 0 {
		goto ba
	}
bb:
	eM = m.G1
	if eM == 0 {
		goto bc
	}
	X = aw
bd:
	eN = m.G1
	if eN == 0 {
		goto be
	}
	ax = au
bf:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(at == 1) != 0 {
		goto bg
	}
	A = ax
bh:
	eR = m.G1
	if eR == 0 {
		goto bi
	}
	a1 = ar
	a2 = as
bj:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(at == 2) != 0 {
		goto bk
	}
	a3 = X
bl:
	eW = m.G1
	if eW == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e6 = m.G1
	if e6 == 1 {
		C = c
		D = aq
		E = U
		F = q
		G = x
		I = n
		H = 2
		goto b
	}
	a9 = b5
	goto N
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 28
	er = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	et = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = es
	W = ey
	a0 = et
	bV = eu
	bW = ev
	ar = ew
	as = ex
	goto a3
f:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = a8
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = a7
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 28
	b5 = 0
	goto q
a4:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	at = eF
	goto a5
a6:
	eH = m.G0
	bX = eH - 16
	m.G0 = bX
	au = base.B2i32(0 <= W)
	av = bX
	goto a7
a8:
	if au != 0 {
		X = aZ
		goto bd
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = eJ
	goto a9
ba:
	bZ = 0
	m.StepsLeft = b - 1
	Fn2269(m, aw, 16934528, bZ)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		a4 = aw
		a5 = au
		a6 = ar
		a7 = as
		a8 = bZ
		goto f
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	b0 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b0
	ax = b0
	goto bf
bg:
	b1 = 0
	m.StepsLeft = b - 1
	eP = Fn2735(m, ax, b1, 32794, 1610612736, b1, 16)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eQ = m.G1
	if eQ == b2 {
		a4 = X
		a5 = ax
		a6 = ar
		a7 = as
		a8 = b2
		goto f
	}
	A = eP
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2745(m)
	a = m.M
	b = m.StepsLeft
	b3 = A + 12
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(eS)
	b4 = A + 4
	*(*int64)(unsafe.Add(a, uint32(b4))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	a1 = b3
	a2 = b4
	goto bj
bk:
	m.StepsLeft = b - 1
	eU = Fn2867(m, W)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		a4 = X
		a5 = A
		a6 = a1
		a7 = a2
		a8 = 2
		goto f
	}
	a3 = eU
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = W
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a0)
	m.G0 = av + 16
	b5 = a3
	goto q
Q:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b7
	ba = e - (U+15)&-16
	m.G0 = ba
	if q == b7 {
		az = ba
		goto g
	}
	b8 = ba
	goto R
S:
	if q == 0 {
		az = ay
		goto g
	}
	base.MemoryCopy(m, ay, c, q)
	goto T
U:
	b9 = az + q
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ca = b9
	cb = fc
	goto V
W:
	cc = 0
	fe = m.G1
	if fe == 2 {
		goto bn
	}
	aB = u
	ce = cc
bo:
	fl = m.G1
	if fl != 0 {
		goto bp
	}
	bb = 0
bq:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto br
	}
	cf = cc
bs:
	if base.B2i32(fm == 0)|base.B2i32(cf == 0) != 0 {
		goto bt
	}
	bc = aB
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fI = m.G1
	if fI == 1 {
		C = aA
		D = t
		E = u
		F = B
		G = x
		I = n
		H = 3
		goto b
	}
	aC = ci
	goto X
bw:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = bb
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	ci = 0
	goto r
bn:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(cd)))
	fk = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aB = fj
	ce = fk
	goto bo
bp:
	bb = ce
	goto bq
br:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cf = ft
	goto bs
bt:
	m.StepsLeft = b - 1
	fu = Fn1843(m, aB)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bw
	}
	bc = fu
	goto bu
bv:
	if bc < 0 {
		bd = bb
		goto s
	}
	cg = bc & 16777215
	fx = *(*int32)(unsafe.Add(a, _consts[20]))
	if fx <= cg {
		bd = 0
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cg<<4)+uint32(_consts[21])))
	bd = fy
s:
	ci = bd
	goto r
Y:
	m.StepsLeft = b - 1
	f6 = Fn4381(m, t, aC, Z, aa, w)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		C = aC
		D = t
		E = u
		F = B
		G = x
		I = n
		H = 4
		goto b
	}
	bf = f6
	goto Z
aa:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fM == 0 {
		cm = e + 12
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = cm
		fP = *(*int32)(unsafe.Add(a, uint32(cm)))
		cn = fP
		goto ab
	}
	aD = e + 8
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if fN == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = ck
	if cj == ck {
		goto t
	}
	cl = cj + 4
	fO = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(cl))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, fO)
	a = m.M
	b = m.StepsLeft
t:
	aE = aD
	aF = t
	aG = u
	aH = B
	Y = bf
	goto d
ac:
	m.G0 = e + 16
	m.StepsLeft = b
	return Y
ae:
	fS = *(*int32)(unsafe.Add(a, _consts[8]))
	be = fS
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2269(m, be, 16851130, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		C = be
		D = cp
		E = cq
		F = cr
		G = x
		I = ct
		H = 5
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, g, f, e int32
	var V, q, E, aV, aW, aX, aY, aZ, a0, a1, r, a2, F, a3, a4, s int32
	var a5, a6, t, a7, W, X, a8, a9, b, ba, Y, Z, aa, ab, ac, bb int32
	var ad, bc, ae, af, bd, ag, be, ah, ai, i, G, u, aj, bf, bg, ak int32
	var v, w, bh, bi, bj, bk, x, y, bl, z, bm, bn, bo, bp, bq, l int32
	var br, bs, bt, bu, bv, A, B, C, n, al, bw, bx, by, bz, bA, bB int32
	var bC, H, bD, bE, am, bF, bG, j, an, bH, bI, ao, ap, bJ, bK, I int32
	var bL, bM, bN, J, K, L, bO, N, bP, bQ, bR, aq, ar, as, at, au int32
	var bS, bT, bU, bV, bW, bX, o, bY, bZ, b0, av, b1, aw, ax, b2, b3 int32
	var O, b4, b5, b6, D, b7, ay, b8, b9, c, ca, az, aA, aB, aC, aD int32
	var cb, cc, aE, P, aF, cd, aG, aH, ce, Q, R, S, T, U, cf, cg int32
	var ch, ci, cj, ck, k, cl, cm, cn int32
	var aI, co, cp, aJ, cq, cr, cs int64
	_ = bP
	p = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	g = l0
	f = l1
	e = l2
	V = p
	q = p
	E = p
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	r = p
h:
	a2 = m.G1
	if a2 != 0 {
		goto i
	}
	F = base.B2i32(e == 0)
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	s = F
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	t = s
n:
	a7 = m.G1
	W = 0
	if base.B2i32(a7 == W)|base.B2i32(r == W) != 0 {
		goto o
	}
	b = q
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	ae = t
	af = b
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	ah = ae
	ai = af
t:
	i = f
	G = ah
	u = ai
	aj = E
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	v = G
	w = aj
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	x = v
	y = w
y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
A:
	aw = x
	ax = y
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	O = aw
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	D = O
F:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(r == 2) != 0 {
		goto G
	}
	c = D
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	aE = e
J:
	P = aE
	aF = c
K:
	cd = m.G1
	if cd == 0 {
		goto L
	}
M:
	aH = i
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = aP
	f = aU
	e = aQ
	V = aR
	q = aS
	E = aT
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = U
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	m.StepsLeft = d
	return 0
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	r = a1
	goto h
i:
	F = V
	goto j
k:
	if F != 0 {
		aH = f
		goto N
	}
	if f != 0 {
		a4 = *(*int32)(unsafe.Add(a, uint32(f)))
		s = base.B2i32(a4&32512 == 256)
		goto l
	}
	m.StepsLeft = d
	return e
m:
	if s != 0 {
		ae = s
		af = q
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+204)))
	t = a6
	goto n
o:
	X = 1
	m.StepsLeft = d - 1
	a8 = Fn4142(m, t, X, 36)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == X {
		Q = f
		R = t
		S = q
		T = E
		U = 0
		goto a
	}
	b = a8
	goto p
q:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aI
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	Y = 12
	co = *(*int64)(unsafe.Add(a, uint32(f+Y)))
	*(*int64)(unsafe.Add(a, uint32(b+Y))) = co
	Z = 4
	aa = f + Z
	cp = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = cp
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f
	ab = g + 208
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = bb & 32767
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad | bc<<15
	i = b
	G = f
	u = b
	aj = ad
	goto u
s:
	ag = *(*int32)(unsafe.Add(a, uint32(f+28)))
	be = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	ah = be
	ai = ag
	goto t
v:
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = int32(uint32(bg)>>8) & 127
	v = ak
	w = base.B2i32(uint32(ak-14) < 4)
	goto w
x:
	if w == 0 {
		goto P
	}
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(g+148)))
	x = bk
	y = bj >> 15
	goto y
P:
	bi = base.B2i32(v != 46)
	if v != 46 {
		aw = bi
		ax = w
		goto B
	}
	goto Q
z:
	z = 0
	bm = m.G1
	if bm == 2 {
		goto R
	}
	A = x
	B = y
	C = 16880278
	n = z
	al = z
S:
	bw = m.G1
	if bw == 2 {
		goto T
	}
	H = z
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	j = al
	an = z
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
Y:
	bI = m.G1
	ao = 0
	if base.B2i32(bI == ao)|base.B2i32(H == ao) != 0 {
		goto Z
	}
	I = n
aa:
	bL = m.G1
	if bL == 0 {
		goto ab
	}
	J = A
	K = B
	L = C
ac:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(H == 1) != 0 {
		goto ad
	}
b:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
c:
	av = 1
	b1 = m.G1
	if b1 == av {
		Q = i
		R = x
		S = u
		T = y
		U = av
		goto a
	}
	goto A
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+16))
	A = br
	B = bs
	C = bt
	n = bu
	al = bv
	goto S
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = au
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	goto c
T:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	H = bC
	goto U
V:
	bE = m.G0
	am = bE - 16
	m.G0 = am
	m.StepsLeft = d - 1
	bF = Fn7002(m)
	a = m.M
	d = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = am
	an = base.B2i32(bG&-3 == 0)
	goto W
X:
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	goto Y
Z:
	ap = 0
	m.StepsLeft = d - 1
	bJ = Fn2276(m, ap, A, B, C, n)
	a = m.M
	d = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aq = A
		ar = B
		as = C
		at = n
		au = ap
		goto d
	}
	I = bJ
	goto aa
ab:
	bM = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	bN = *(*int32)(unsafe.Add(a, _consts[62]))
	J = bN
	K = j + 12
	L = bM
	goto ac
ad:
	N = 1
	m.StepsLeft = d - 1
	bP = Fn6986(m, L, J, N, K)
	a = m.M
	d = m.StepsLeft
	bQ = m.G1
	if bQ == N {
		aq = J
		ar = K
		as = L
		at = I
		au = N
		goto d
	}
	goto b
ae:
	m.G0 = j + 16
	goto c
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	O = base.B2i32(b3&32512 != 256)
	goto D
E:
	if O != 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(g+204)))
		D = b6
		goto F
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	P = e
	aF = b5
	goto K
G:
	ay = 1
	m.StepsLeft = d - 1
	b8 = Fn4142(m, D, ay, 36)
	a = m.M
	d = m.StepsLeft
	b9 = m.G1
	if b9 == ay {
		Q = i
		R = D
		S = u
		T = ax
		U = 2
		goto a
	}
	c = b8
	goto H
I:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aJ
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aJ
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	az = 12
	cq = *(*int64)(unsafe.Add(a, uint32(e+az)))
	*(*int64)(unsafe.Add(a, uint32(c+az))) = cq
	aA = 4
	aB = e + aA
	cr = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(c+aA))) = cr
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	aC = g + 208
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aD
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cb&32767 | cc<<15
	aE = c
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aF
	*(*int32)(unsafe.Add(a, uint32(u+32))) = P
	aG = 12
	cs = *(*int64)(unsafe.Add(a, uint32(P+aG)))
	*(*int64)(unsafe.Add(a, uint32(i+aG))) = cs
	goto M
O:
	m.StepsLeft = d
	return aH
}
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, as, at, au, av, aw, j, ax, ay, az, aA, aB, aC, aD, h, g int32
	var d, r, Q, R, S, aE, aF, aG, aH, aI, aJ, aK, s, aL, T, U int32
	var V, i, aM, A, W, X, Y, Z, aa, B, C, t, u, v, aN, ab int32
	var ac, ad, aO, w, D, o, aP, ae, af, aQ, aR, b, aS, E, ag, aT int32
	var ah, aU, aV, x, F, p, aW, aX, ai, aY, e, aZ, aj, a0, a1, l int32
	var G, y, H, I, a2, a3, z, a4, a5, a6, f, a7, ak, al, a8, a9 int32
	var am, an, n, ao, ba, J, K, L, N, O, P, bb, bc, bd, be, bf int32
	var bg, k, bh, bi, bj int32
	var ap, bk, bl, aq, bm, bn, ar, bo, bp, bq, br int64
	q = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	h = l0
	g = l1
	d = l2
	r = l3
	Q = q
	R = q
	S = q
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	s = q
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	t = Q
	u = R
	v = S
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	w = t
	D = u
	o = v
l:
	aP = m.G1
	ae = 0
	if base.B2i32(aP == ae)|base.B2i32(s == ae) != 0 {
		goto m
	}
	b = w
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	x = h
	F = g
	p = D
p:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(s == 1) != 0 {
		goto q
	}
	e = F
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	l = x
	G = e
	y = b
	H = p
	I = o
b:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	z = G
u:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
	f = z
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	am = l
y:
	an = am
	n = f
	ao = y
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = ax
	g = aD
	d = ay
	r = az
	Q = aA
	R = aB
	S = aC
	goto f
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = P
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = O
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 28
	m.StepsLeft = c
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = aK
	goto h
i:
	T = h + 224
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = U & -33
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	if g != 0 {
		goto B
	}
	aa = V
C:
	B = 0
	C = aa
c:
	t = B
	u = base.B2i32(U&32 == 0)
	v = C
	goto j
B:
	i = g
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(uint32(aM)>>8)&127 - 1
	switch A {
	case 0:
		goto E
	default:
		B = i
		C = A
		goto c
	case 17:
		Y = A
		goto d
	}
F:
	aa = Y
	goto C
d:
	Z = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if Z != 0 {
		i = Z
		goto D
	}
	goto F
E:
	W = *(*int32)(unsafe.Add(a, uint32(i+28)))
	X = base.B2i32(W != i)
	if W != i {
		B = i
		C = X
		goto c
	}
	Y = X
	goto d
k:
	if u != 0 {
		l = h
		G = g
		y = t
		H = u
		I = v
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = base.B2i32(ab&32512 == 256)
	if ab&32512 == 256 {
		l = h
		G = g
		y = t
		H = ac
		I = v
		goto b
	}
	ad = h + 204
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	w = aO
	D = ac
	o = ad
	goto l
m:
	af = 1
	m.StepsLeft = c - 1
	aQ = Fn4142(m, w, af, 36)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == af {
		J = h
		K = g
		L = w
		N = D
		O = o
		P = 0
		goto a
	}
	b = aQ
	goto n
o:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ap
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bl
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	E = h + 208
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ag
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = aT << 15
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah | aU&32767
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	x = aV
	F = ah
	p = E
	goto p
q:
	m.StepsLeft = c - 1
	aX = Fn4142(m, x, 99, 44)
	a = m.M
	c = m.StepsLeft
	ai = 1
	aY = m.G1
	if aY == ai {
		J = x
		K = F
		L = b
		N = p
		O = o
		P = ai
		goto a
	}
	e = aX
	goto r
s:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aq
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 25344
	bm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bn
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0&32767 | a1<<15
	an = aj
	n = e
	ao = b
	goto z
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(l+204)))
	z = a3
	goto u
v:
	m.StepsLeft = c - 1
	a5 = Fn4142(m, z, 99, 44)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		J = l
		K = z
		L = y
		N = H
		O = I
		P = 2
		goto a
	}
	f = a5
	goto w
x:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = ar
	*(*int64)(unsafe.Add(a, uint32(f+12))) = ar
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 25344
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bp
	ak = l + 208
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a8&32767 | a9<<15
	am = al
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(n+24))) = ao
	*(*int32)(unsafe.Add(a, uint32(n+20))) = an
	bq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(n+28))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(n+36))) = br
	m.StepsLeft = c
	return n
}
func Fn4660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, c, z, ar, W, X, Y, Z, aa, ab, ac, ad, a4, A, a5 int32
	var a6, a7, a8, a9, ba, bb, o, bc, as, bd, be, ae, bf, af, bg, h int32
	var k, l, p, q, at, au, B, C, ag, bh, av, bi, D, ah, bj, bk int32
	var aw, bl, E, bm, ai, bn, bo, F, bp, bq, ax, i, ay, br, n, aj int32
	var bs, az, aA, ak, aB, aC, aD, aE, aF, r, g, s, t, bt, bu, G int32
	var bv, aG, bw, bx, aH, by, H, u, v, w, bz, bA, bB, al, bC, I int32
	var aI, bD, am, x, an, bE, bF, bG, J, bH, bI, ao, ap, bJ, y, aJ int32
	var bK, bL, aK, aL, aq, bM, bN, aM, bO, aN, j, bP, K, L, N, O int32
	var P, Q, R, S, T, U, V, bQ, bR, bS, bT, bU, bV, e, bW, bX int32
	var bY int32
	f = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	c = l0
	z = l1
	ar = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
	ad = f
h:
	a4 = m.G1
	if a4 != 0 {
		goto i
	}
	A = -1
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	o = f
l:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(o == as) != 0 {
		goto m
	}
	ae = z
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	af = base.B2i32(ae == -1)
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	h = af
	k = Y
	l = aa
	p = ab
	q = ac
r:
	at = A
	au = W
	B = X
	C = Z
	ag = ad
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto t
	}
	D = at
	ah = au
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	E = ah
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	F = D
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	ax = F
A:
	i = ax
	ay = E
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	aD = ay
	aE = B
	aF = C
D:
	r = i
	g = aD
	s = aE
	t = aF
b:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	G = r
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	H = G
	u = s
	v = t
	w = ag
H:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	al = H
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	x = al
	an = u
L:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	J = g
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
	ao = x
	ap = J
d:
	bJ = m.G1
	if bJ == 0 {
		goto P
	}
	aN = ao
Q:
	j = aN
a:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 44
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aT
	z = a3
	ar = aU
	W = aV
	X = aW
	Y = aX
	Z = aY
	aa = aZ
	ab = a0
	ac = a1
	ad = a2
	goto h
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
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
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 44
	m.StepsLeft = b
	return 0
i:
	A = ar
	goto j
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = bb
	goto l
m:
	m.StepsLeft = b - 1
	bd = Fn4654(m, c, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		K = z
		L = A
		N = W
		O = X
		P = Y
		Q = Z
		R = aa
		S = ab
		T = ac
		U = ad
		V = 0
		goto c
	}
	ae = bd
	goto n
o:
	af = ae
	goto p
q:
	if af != 0 {
		j = A
		goto a
	}
	h = c + 40
	k = c + 240
	l = c + 44
	p = c + 32
	q = c + 156
	goto r
t:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	D = av
	ah = base.B2i32(uint32(bi) <= uint32(av))
	goto u
v:
	if ah != 0 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bk&64 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = base.B2i32(uint32(aw) < 2)
	if uint32(aw) < 2 {
		i = D
		ay = bl
		goto B
	}
e:
	E = -1
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	bn = Fn4639(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ai {
		K = h
		L = D
		N = E
		O = B
		P = k
		Q = C
		R = l
		S = p
		T = q
		U = ag
		V = ai
		goto c
	}
	F = bn
	goto y
z:
	if F != 0 {
		r = F
		g = E
		s = B
		t = C
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = bq
	goto A
C:
	n = i + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bs = base.B2i32(aj != 13)
	if aj != 13 {
		r = i
		g = aj
		s = n
		t = bs
		goto b
	}
	az = 13
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = base.B2i32(uint32(aA) <= uint32(n))
	if uint32(aA) <= uint32(n) {
		r = i
		g = az
		s = n
		t = ak
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aC = base.B2i32(aB != 10)
	if aB != 10 {
		r = i
		g = az
		s = aC
		t = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 2
	aD = 10
	aE = aC
	aF = ak
	goto D
E:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = bu & 64
	goto F
G:
	if G != 0 {
		ao = G
		ap = g
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(aG+48)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = bx - 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	H = aG
	u = aH
	v = by
	w = bw
	goto H
I:
	m.StepsLeft = b - 1
	bA = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, v, 13, H)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		K = h
		L = H
		N = g
		O = u
		P = k
		Q = v
		R = l
		S = p
		T = q
		U = w
		V = 2
		goto c
	}
	al = bA
	goto J
K:
	if al != 0 {
		am = u
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aI = base.B2i32(I == 95)
	if I == 95 {
		am = aI
		goto f
	}
	bD = base.B2i32(0 <= I)
	if 0 <= I {
		ao = bD
		ap = g
		goto d
	}
	am = aI
f:
	x = -1
	an = am
	goto L
M:
	m.StepsLeft = b - 1
	bF = Fn4654(m, c, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		K = h
		L = x
		N = g
		O = an
		P = k
		Q = v
		R = l
		S = p
		T = q
		U = w
		V = 3
		goto c
	}
	J = bF
	goto N
O:
	bI = base.B2i32(J != -1)
	if J != -1 {
		at = x
		au = bI
		B = an
		C = v
		ag = w
		goto s
	}
	j = x
	goto a
P:
	y = 0
	if ap == -1 {
		j = y
		goto a
	}
	aJ = c + 240
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bL = bK & 65471
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bL)
	aK = c + 40
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aq = aL - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aq
	bM = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(aq) <= uint32(bM) {
		j = y
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bN != 10 {
		j = y
		goto a
	}
	aM = aL - 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bO != 13 {
		j = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aM
	aN = y
	goto Q
R:
	m.StepsLeft = b
	return j
}
func Fn4698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aw, ax, ay, az, aA, o, aB, aC, aD, aE, F, f, p, c, aF int32
	var aG, aH, aI, aJ, aK, aL, q, aM, g, G, aN, R, S, i, T, r int32
	var aO, aP, aQ, U, V, W, d, X, s, t, Y, Z, aa, ab, aR, aS int32
	var u, v, w, H, I, J, aT, aU, ac, aV, x, ad, h, aW, e, aX int32
	var ae, af, y, ag, j, k, aY, K, ah, aZ, ai, a0, a1, a2, aj, a3 int32
	var ak, a4, a5, z, a6, a7, al, a8, L, a9, A, am, an, ba, bb, bc int32
	var ao, ap, aq, bd, ar, as, at, be, l, B, C, bf, bg, bh, N, O int32
	var P, Q, bi, bj, bk, bl, bm, bn, D, bo, bp, bq int32
	var E, au, av int64
	n = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	F = l0
	f = l1
	p = n
	c = n
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	q = n
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	x = F
	ad = n
	h = p
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	y = x
	ag = ad
	j = h
	k = c
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
n:
	aZ = m.G1
	ai = 0
	if base.B2i32(aZ == ai)|base.B2i32(q == ai) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	z = y
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	L = z
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	A = L
	am = j
	an = k
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	ao = A
	ap = am
	aq = an
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	ar = ao
	as = ap
	at = aq
B:
	be = m.G1
	if be == 0 {
		goto C
	}
	l = ar
	B = as
	C = at
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	F = aB
	f = aC
	p = aE
	c = aD
	goto f
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = N
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = O
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	q = aL
	goto h
i:
	g = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G != 3 {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	g = aU
	goto G
I:
	ac = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	x = ac
	ad = G
	h = base.B2i32(aV != 2797)
	goto j
H:
	switch G {
	case 0:
		goto J
	case 1:
	case 2:
		ao = g
		ap = p
		aq = c
		goto z
	default:
		ar = g
		as = p
		at = c
		goto B
	}
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	R = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	S = R + 16
	E = *(*int64)(unsafe.Add(a, uint32(S)))
	i = base.I32_wrap_i64(E)
	au = E & 1
	if au == 0 {
		goto K
	}
	T = R + 17
L:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if r&4 != 0 {
		goto M
	}
	if au == 0 {
		goto N
	}
	U = base.I32_wrap_i64(int64(uint64(E)>>56)) + int32(uint32(i)>>24)
	V = base.I32_wrap_i64(int64(uint64(E)>>32)) & 255
O:
	W = V + (base.B2i32(r&8240 != 0) + U)
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	av = *(*int64)(unsafe.Add(a, uint32(S)))
	d = base.I32_wrap_i64(av)
	if d&1 == 0 {
		goto Q
	}
	Y = int32(uint32(d) >> 24)
	Z = base.I32_wrap_i64(int64(uint64(av)>>32)) & 255
	aa = 0
	if r&16 == aa {
		H = Y
		I = Z
		J = aa
		goto d
	}
	u = Y
	v = Z
	w = int32(uint32(d)>>1) & 127
c:
	H = u
	I = v
	J = base.B2i32(0 < w)
d:
	m.StepsLeft = b
	return J + (H + I)
K:
	T = i
	goto L
M:
	W = -1
	goto P
N:
	aO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	U = aO + aP
	V = aQ
	goto O
R:
	ab = 0
	if d == -24 {
		u = t
		v = s
		w = ab
		goto c
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aR&48 == 0 {
		u = t
		v = s
		w = ab
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+28)))
	u = t
	v = s
	w = aS
	goto c
Q:
	X = 16
	s = *(*int32)(unsafe.Add(a, uint32(d+X)))
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r&X != 0 {
		goto R
	}
	H = t
	I = s
	J = 0
	goto d
k:
	if h != 0 {
		A = x
		am = h
		an = c
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if e == 0 {
		l = e
		B = h
		C = c
		goto a
	}
	if e&3 != 0 {
		l = e
		B = h
		C = c
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX&31 != 12 {
		l = e
		B = h
		C = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+16)))
	af = ae & -2
	y = e
	ag = af
	j = af
	k = ae
	goto l
m:
	K = ag
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17995360 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ah != 0 {
		K = ah
		goto S
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, j, 17995360)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		N = y
		O = j
		P = k
		Q = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aj = y + 20
	if k&1 != 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a3
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	z = a5
	goto t
T:
	ak = aj
	goto U
u:
	m.StepsLeft = b - 1
	a7 = Fn4700(m, z, f)
	a = m.M
	b = m.StepsLeft
	al = 1
	a8 = m.G1
	if a8 == al {
		N = z
		O = j
		P = k
		Q = al
		goto b
	}
	L = a7
	goto v
w:
	m.StepsLeft = b
	return L
y:
	bb = int32(*(*int16)(unsafe.Add(a, uint32(A+18))))
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	bc = int32(*(*int16)(unsafe.Add(a, uint32(A+16))))
	m.StepsLeft = b
	return bc
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	m.StepsLeft = b
	return 1
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	Fn2296(m, l, 16871837)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		N = l
		O = B
		P = C
		Q = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, a3, a4, d, s, c int32
	var Q, ag, ah, a5, a6, a7, a8, a9, ba, bb, e, bc, bd, R, F, f int32
	var be, ai, bf, bg, g, bh, bi, G, bj, bk, x, bl, aj, bm, bn, ak int32
	var bo, S, bp, T, bq, al, br, h, bs, am, bt, an, U, ao, bu, bv int32
	var H, bw, V, bx, by, bz, bA, bB, ap, bC, bD, t, aq, bE, bF, bG int32
	var bH, bI, bJ, bK, W, bL, ar, I, as, bM, J, bN, at, bO, bP, X int32
	var bQ, y, au, bR, bS, Y, bT, bU, av, bV, aw, bW, ax, ay, az, bX int32
	var bY, bZ, b0, b1, b2, aA, b3, b4, b5, Z, b6, i, b7, aB, b8, K int32
	var b9, aC, ca, cb, aD, cc, L, aE, aF, z, aG, cd, aH, aI, A, N int32
	var ce, aJ, cf, cg, u, v, ch, aK, ci, cj, aL, B, C, ck, cl, cm int32
	var q, cn, D, co, aM, aN, aO, aa, ab, ac, O, ad, cp, cq, cr, ae int32
	var cs, aP, aQ, aR, af, ct, cu, P, cv, cw, cx, aS, aT, cy, j, k int32
	var l, n, o, p, cz, cA, cB, cC, cD, cE, w, cF, cG, cH int32
	E = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	d = l0
	s = l1
	c = l2
	Q = E
	ag = E
	ah = E
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	e = E
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	F = ag
	f = ah
l:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(e == ai) != 0 {
		goto m
	}
	g = F
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	G = Q
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	x = G
r:
	bl = m.G1
	if x != 0 {
		goto s
	}
	aj = 1
t:
	if aj != 0 {
		goto u
	}
	T = x
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
x:
	al = T
y:
	br = m.G1
	if br != 0 {
		goto z
	}
	h = base.B2i32(d <= 0)
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	H = s
C:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	i = H
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	K = d
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	aD = K
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
	z = aD
	aG = i
K:
	cd = m.G1
	if cd == 0 {
		goto L
	}
	aI = aG
M:
	A = z
	N = aI
d:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	cg = m.G1
	if cg == 0 {
		goto P
	}
	u = A
	v = N
b:
	ch = m.G1
	if ch == 0 {
		goto Q
	}
	B = u
	C = v
R:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	q = c
T:
	cn = m.G1
	if cn == 0 {
		goto U
	}
	ac = B
	O = q
	ad = g
V:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	ae = ac
X:
	cs = m.G1
	if cs == 0 {
		aT = ae
		goto Y
	}
	aP = ae
	aQ = C
	aR = O
	af = ad
Z:
	ct = m.G1
	if ct == 0 {
		goto aa
	}
	P = aP
ab:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
	aS = P
ad:
	aT = aS
Y:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aZ
	s = a4
	c = a0
	Q = a1
	ag = a3
	ah = a2
	goto h
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = p
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	e = bb
	goto j
k:
	bd = m.G0
	R = bd - 16
	m.G0 = R
	F = R + 4
	f = R
	goto l
m:
	m.StepsLeft = b - 1
	bf = Fn4703(m, c, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		j = d
		k = s
		l = c
		n = Q
		o = F
		p = 0
		goto a
	}
	g = bf
	goto n
o:
	bi = *(*int32)(unsafe.Add(a, _consts[77]))
	G = bi
	goto p
q:
	if G != 0 {
		al = G
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, _consts[78]))
	x = bk
	goto r
s:
	aj = bl
	goto t
u:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 1) != 0 {
		goto af
	}
	S = x
ag:
	bp = m.G1
	if bp == 0 {
		goto ah
	}
ai:
	T = S
	goto v
af:
	m.StepsLeft = b - 1
	bn = Fn6212(m, 16887010, 6)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bo = m.G1
	if bo == ak {
		j = d
		k = s
		l = c
		n = x
		o = g
		p = ak
		goto a
	}
	S = bn
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[78])) = S
	goto ai
w:
	*(*int32)(unsafe.Add(a, _consts[77])) = T
	goto x
z:
	h = al
	goto A
B:
	if h != 0 {
		z = d
		aG = s
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(d<<2+s-4)))
	bt = m.G0
	an = 16
	U = bt - an
	m.G0 = U
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ao
	bu = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bv = Fn6861(m, bu)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + an
	if bv == 0 {
		A = d
		N = am
		goto d
	}
	H = am
	goto C
D:
	V = 0
	bx = m.G1
	if bx == 2 {
		goto aj
	}
	t = H
	aq = V
ak:
	bE = m.G1
	if bE == 2 {
		goto al
	}
	W = V
am:
	bL = m.G1
	if bL == 0 {
		goto an
	}
	I = aq
	as = V
ao:
	bM = m.G1
	if bM == 0 {
		goto ap
	}
	J = I
aq:
	bN = m.G1
	at = 0
	if base.B2i32(bN == at)|base.B2i32(W == at) != 0 {
		goto ar
	}
	X = t
as:
	bQ = m.G1
	if bQ == 0 {
		goto at
	}
	y = X
	au = J
au:
	bR = m.G1
	if bR == 0 {
		goto av
	}
	Y = au
aw:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
	aw = y
ay:
	bW = m.G1
	if bW == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b6 = m.G1
	if b6 == 1 {
		j = d
		k = H
		l = c
		n = h
		o = g
		p = 2
		goto a
	}
	i = Z
	goto E
aj:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	t = bC
	aq = bD
	goto ak
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = az
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	Z = 0
	goto c
al:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	W = bK
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	I = ar
	as = ar & 32768
	goto ao
ap:
	if as != 0 {
		y = t
		au = I
		goto au
	}
	J = int32(uint32(I)>>16) & 15
	goto aq
ar:
	m.StepsLeft = b - 1
	bO = Fn3019(m, t, J)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ax = t
		ay = J
		az = 0
		goto e
	}
	X = bO
	goto as
at:
	Z = X
	goto c
av:
	bS = *(*int32)(unsafe.Add(a, uint32(y+28)))
	Y = bS
	goto aw
ax:
	m.StepsLeft = b - 1
	bU = Fn3019(m, y, Y)
	a = m.M
	b = m.StepsLeft
	av = 1
	bV = m.G1
	if bV == av {
		ax = y
		ay = Y
		az = av
		goto e
	}
	aw = bU
	goto ay
az:
	Z = aw
	goto c
F:
	aB = d - 1
	if aB != 0 {
		A = aB
		N = i
		goto d
	}
	b8 = base.B2i32(i == 2)
	if i == 2 {
		u = b8
		v = i
		goto b
	}
	K = f + 8
	goto G
H:
	aC = 1
	m.StepsLeft = b - 1
	ca = Fn1752(m, i, 18650532, aC, K)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aC {
		j = K
		k = i
		l = c
		n = h
		o = g
		p = 3
		goto a
	}
	aD = ca
	goto I
J:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = base.B2i32(L == 2)
	if L == 2 {
		u = L
		v = aE
		goto b
	}
	aF = base.B2i32(L&-3 == 0)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	u = aF
	v = aE
	goto b
L:
	aH = base.B2i32(0 <= z)
	if 0 <= z {
		u = z
		v = aH
		goto b
	}
	aI = aH
	goto M
N:
	aJ = 0
	m.StepsLeft = b - 1
	Fn6875(m, A, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = A
		k = N
		l = c
		n = h
		o = g
		p = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if g != 0 {
		aP = u
		aQ = v
		aR = c
		af = g
		goto Z
	}
	aK = c + 20
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if ci&1 != 0 {
		goto aA
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cj
aB:
	B = aL
	C = f + 12
	goto R
aA:
	aL = aK
	goto aB
S:
	m.StepsLeft = b - 1
	cl = Fn4698(m, B, C)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		j = B
		k = C
		l = c
		n = h
		o = g
		p = 5
		goto a
	}
	q = cl
	goto T
U:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if co&2 != 0 {
		goto aC
	}
	aN = base.B2i32(D != -1)
	if D != -1 {
		aa = aN
		ab = q
		goto f
	}
	aO = aN
aD:
	aa = aO
	ab = q ^ -1
f:
	ac = aa
	O = ab
	ad = D
	goto V
aC:
	aM = base.B2i32(q != D)
	if q != D {
		aO = aM
		goto aD
	}
	aa = aM
	ab = q
	goto f
W:
	m.StepsLeft = b - 1
	cq = Fn4708(m, O)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		j = ac
		k = C
		l = O
		n = h
		o = ad
		p = 6
		goto a
	}
	ae = cq
	goto X
aa:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = cu
	goto ab
ac:
	m.StepsLeft = b - 1
	cw = Fn3956(m, af, P)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		j = P
		k = aQ
		l = aR
		n = h
		o = af
		p = 7
		goto a
	}
	aS = cw
	goto ad
ae:
	m.G0 = f + 16
	m.StepsLeft = b
	return aT
}
func Fn4828(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, c, p, al, am, q, r, i, j, k, l, a9, ba, bb, bc, bd int32
	var be, bf, A, bg, bh, S, g, n, bi, bj, an, ao, ap, B, aq, T int32
	var C, bk, s, bl, ar, U, V, W, bm, as, bn, bo, at, au, bp, av int32
	var aw, bq, ax, t, br, ay, az, u, aA, aB, D, v, E, aC, aD, o int32
	var w, aE, bs, aF, bt, bu, aG, X, bv, bw, aH, F, bx, by, aI, aJ int32
	var h, G, H, bz, x, I, bA, aK, bB, bC, aL, bD, aM, aN, bE, aO int32
	var bF, bG, aP, aQ, aR, bH, aS, aT, Y, Z, aa, bI, y, J, K, L int32
	var N, O, P, z, Q, bJ, bK, bL, R, bM, bN, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, bO, bP, bQ, bR, bS, bT, f, bU, bV, bW int32
	d = 0
	aU = m.G1
	if aU == 2 {
		goto d
	}
	c = l0
	p = d
	al = d
	am = d
	q = d
	r = d
	i = d
	j = d
	k = d
	l = d
e:
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	A = d
g:
	bg = m.G1
	if bg == 0 {
		goto h
	}
	g = al
	n = am
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	B = p
	aq = n
	T = q
	C = r
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	V = aq
	W = T
m:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(A == as) != 0 {
		goto n
	}
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	at = V
	au = W
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	az = c
	u = at
	aA = au
	aB = C
	D = j
	v = k
	E = l
s:
	aC = az
	aD = B
	o = aA
	w = aB
	aE = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto u
	}
	h = aC
	G = aD
	H = aE
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	x = G
	I = H
x:
	bA = m.G1
	if I != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
	aN = x
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	aS = h
	aT = aN
D:
	Y = aS
	Z = aT
	aa = I
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	y = Y
	J = Z
	K = u
	L = o
	N = w
	O = aa
	P = D
	z = v
	Q = E
a:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 2) != 0 {
		goto G
	}
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	R = z
b:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 40
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = aZ
	p = a7
	al = a0
	am = a8
	q = a1
	r = a2
	i = a3
	j = a4
	k = a5
	l = a6
	goto e
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aj
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 40
	m.StepsLeft = b
	return 0
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	A = bf
	goto g
h:
	bh = m.G0
	S = bh - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	g = S
	n = base.B2i32(c == 0)
	goto i
j:
	if n != 0 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	if c&3 != 0 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&31 != 12 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	an = c + 16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = ao & -2
	B = ap
	aq = an
	T = ap
	C = ao
	goto k
l:
	s = T
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = base.B2i32(s == 17995628)
	if s == 17995628 {
		at = bl
		au = s
		goto q
	}
	ar = s + 52
	U = *(*int32)(unsafe.Add(a, uint32(ar)))
	if U != 0 {
		s = U
		goto K
	}
	V = ar
	W = U
	goto m
n:
	m.StepsLeft = b - 1
	Fn2295(m, B, 17995628)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ab = c
		ac = B
		ad = V
		ae = W
		af = C
		ag = i
		ah = j
		ai = k
		aj = l
		ak = 0
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	av = c + 20
	aw = *(*int32)(unsafe.Add(a, _consts[64]))
	if C&1 != 0 {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = bq
M:
	t = *(*int32)(unsafe.Add(a, uint32(ax+76)))
	br = base.B2i32(t == 0)
	if t == 0 {
		R = aw
		goto b
	}
	ay = 0
	az = br
	u = t + 12
	aA = ay
	aB = ay
	D = t
	v = aw
	E = t + 20
	goto s
L:
	ax = av
	goto M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF&8192 == 0 {
		goto N
	}
	if uint32(int32(uint32(aF)>>15)&127) <= uint32(o) {
		R = v
		goto b
	}
	aG = u
O:
	X = *(*int32)(unsafe.Add(a, uint32(aG+w)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if bv&32 != 0 {
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X+20)))
	aH = bw
Q:
	F = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bx&32 != 0 {
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(F+20)))
	aI = by
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	h = F
	G = aJ
	H = base.B2i32(aJ == 2)
	goto v
N:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if bt <= o {
		R = v
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	aG = bu
	goto O
P:
	aH = X + 12
	goto Q
R:
	aI = F + 12
	goto S
w:
	if H != 0 {
		Y = h
		Z = G
		aa = H
		goto E
	}
	x = G >> 1
	I = 0
	goto x
y:
	aK = bA
	goto z
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(A == 1) != 0 {
		goto T
	}
	aM = x
U:
	aN = aM
	goto B
T:
	m.StepsLeft = b - 1
	bC = Fn7977(m, x)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bD = m.G1
	if bD == aL {
		ab = h
		ac = x
		ad = u
		ae = o
		af = w
		ag = I
		ah = D
		ai = v
		aj = E
		ak = aL
		goto c
	}
	aM = bC
	goto U
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bF = base.B2i32(aO&32 == 0)
	if aO&32 == 0 {
		goto V
	}
	aP = h + 12
W:
	aQ = 12
	*(*int32)(unsafe.Add(a, uint32(aP+aQ))) = 2
	aR = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	bH = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bH
	aT = bF
	goto D
V:
	bG = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aP = bG
	goto W
F:
	aC = Y
	aD = Z
	o = o + 1
	w = w + 4
	aE = aa
	goto t
G:
	m.StepsLeft = b - 1
	Fn2296(m, y, 16843307)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		ab = y
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		ah = P
		ai = z
		aj = Q
		ak = 2
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[64])) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 4
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.G0 = g + 16
	m.StepsLeft = b
	return bN
}
func Fn4886(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, I, J, K, L, N, z, O, P, Q, c, D, E, R, S, T int32
	var U, V, W, X, d, Y, Z, aa, h, A, ab, F, ac, ad, i, ae int32
	var af, j, ag, G, ah, ai, aj, k, ak, al, am, an, l, ao, ap, H int32
	var aq, ar, n, as, at, au, av, o, aw, ax, ay, az, p, aA, aB, aC int32
	var aD, q, aE, aF, aG, aH, r, aI, aJ, aK, aL, s, aM, aN, aO, aP int32
	var t, aQ, aR, aS, aT, u, aU, aV, aW, aX, v, aY, aZ, a0, a1, w int32
	var a2, a3, a4, a5, x, a6, a7, a8, a9, B, ba, bb, e, f, g, bc int32
	var bd, be, bf, bg, bh, C, bi, bj, bk int32
	y = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	D = y
	E = y
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	d = y
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	h = D
	A = E
h:
	ab = m.G1
	F = 0
	if base.B2i32(ab == F)|base.B2i32(d == F) != 0 {
		goto i
	}
j:
	ad = m.G1
	if ad != 0 {
		goto k
	}
	i = h & 1
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	j = i
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	k = j
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	l = k
v:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
x:
	H = l
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
	n = H
A:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
C:
	au = m.G1
	if au == 0 {
		goto D
	}
	o = n
E:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
G:
	ay = m.G1
	if ay == 0 {
		goto H
	}
	p = o
I:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 6) != 0 {
		goto J
	}
K:
	aC = m.G1
	if aC == 0 {
		goto L
	}
	q = p
M:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
O:
	aG = m.G1
	if aG == 0 {
		goto P
	}
	r = q
Q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 8) != 0 {
		goto R
	}
S:
	aK = m.G1
	if aK == 0 {
		goto T
	}
	s = r
U:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 9) != 0 {
		goto V
	}
W:
	aO = m.G1
	if aO == 0 {
		goto X
	}
	t = s
Y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 10) != 0 {
		goto Z
	}
aa:
	aS = m.G1
	if aS == 0 {
		goto ab
	}
	u = t
ac:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 11) != 0 {
		goto ad
	}
ae:
	aW = m.G1
	if aW == 0 {
		goto af
	}
	v = u
ag:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(d == 12) != 0 {
		goto ah
	}
ai:
	a0 = m.G1
	if a0 == 0 {
		goto aj
	}
	w = v
ak:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 13) != 0 {
		goto al
	}
am:
	a4 = m.G1
	if a4 == 0 {
		goto an
	}
	x = w
ao:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(d == 14) != 0 {
		goto ap
	}
aq:
	a8 = m.G1
	if a8 == 0 {
		goto ar
	}
	B = c
as:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 15) != 0 {
		goto at
	}
b:
	m.StepsLeft = b
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	P = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = O
	D = P
	E = Q
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = g
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	d = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+32))))
	h = aa
	A = Z
	goto h
i:
	m.StepsLeft = b - 1
	Fn2789(m, A)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	i = h
	goto l
m:
	if i != 0 {
		H = i
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = af
	goto n
o:
	m.StepsLeft = b - 1
	Fn2789(m, j)
	a = m.M
	b = m.StepsLeft
	G = 1
	ah = m.G1
	if ah == G {
		e = c
		f = j
		g = G
		goto a
	}
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = aj
	goto r
s:
	m.StepsLeft = b - 1
	Fn2789(m, k)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		e = c
		f = k
		g = 2
		goto a
	}
	goto t
u:
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = an
	goto v
w:
	m.StepsLeft = b - 1
	Fn2789(m, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		e = c
		f = l
		g = 3
		goto a
	}
	goto x
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = ar
	goto A
B:
	m.StepsLeft = b - 1
	Fn2789(m, n)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		e = c
		f = n
		g = 4
		goto a
	}
	goto C
D:
	av = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = av
	goto E
F:
	m.StepsLeft = b - 1
	Fn2789(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		e = c
		f = o
		g = 5
		goto a
	}
	goto G
H:
	az = *(*int32)(unsafe.Add(a, uint32(c+24)))
	p = az
	goto I
J:
	m.StepsLeft = b - 1
	Fn2789(m, p)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		e = c
		f = p
		g = 6
		goto a
	}
	goto K
L:
	aD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	q = aD
	goto M
N:
	m.StepsLeft = b - 1
	Fn2789(m, q)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		e = c
		f = q
		g = 7
		goto a
	}
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(c+48)))
	r = aH
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2789(m, r)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		e = c
		f = r
		g = 8
		goto a
	}
	goto S
T:
	aL = *(*int32)(unsafe.Add(a, uint32(c+68)))
	s = aL
	goto U
V:
	m.StepsLeft = b - 1
	Fn2789(m, s)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		e = c
		f = s
		g = 9
		goto a
	}
	goto W
X:
	aP = *(*int32)(unsafe.Add(a, uint32(c+72)))
	t = aP
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2789(m, t)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		e = c
		f = t
		g = 10
		goto a
	}
	goto aa
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(c+76)))
	u = aT
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2789(m, u)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		e = c
		f = u
		g = 11
		goto a
	}
	goto ae
af:
	aX = *(*int32)(unsafe.Add(a, uint32(c+80)))
	v = aX
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2789(m, v)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		e = c
		f = v
		g = 12
		goto a
	}
	goto ai
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+84)))
	w = a1
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2789(m, w)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		e = c
		f = w
		g = 13
		goto a
	}
	goto am
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	x = a5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2789(m, x)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		e = c
		f = x
		g = 14
		goto a
	}
	goto aq
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+92)))
	B = a9
	goto as
at:
	m.StepsLeft = b - 1
	Fn2789(m, B)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		e = B
		f = x
		g = 15
		goto a
	}
	goto b
	goto b
}
func Fn4972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aR, aS, aT, aU, aV, s, aW, aX, aY, aZ, a0, a1, t, f, O int32
	var ae, u, v, a2, a3, a4, a5, a6, a7, a8, d, a9, ba, z, bb, af int32
	var bc, ag, P, bd, be, bf, bg, bh, ah, bi, bj, g, ai, bk, bl, bm int32
	var bn, bo, bp, bq, aj, br, ak, bs, al, Q, bt, R, bu, bv, am, bw int32
	var an, ao, bx, by, ap, aq, bz, bA, bB, bC, bD, bE, bF, ar, bG, bH int32
	var bI, as, bJ, D, bK, bL, at, bM, au, w, bN, E, bO, av, aw, bP int32
	var ax, bQ, F, S, bR, bS, bT, G, H, bU, ay, az, p, h, T, bV int32
	var I, bW, bX, bY, bZ, b0, A, b1, b2, b3, b4, b5, U, V, J, aA int32
	var aB, b6, b7, b8, b9, ca, cb, cc, aC, cd, ce, W, aD, cf, cg, ch int32
	var X, Y, ci, aE, cj, ck, aF, cl, cm, cn, co, cp, cq, cr, B, cs int32
	var ct, cu, aG, cv, c, cw, aH, cx, aI, cy, aJ, e, Z, cz, cA, cB int32
	var q, cC, cD, cE, cF, K, cG, aa, ab, cH, cI, ac, cJ, aK, aL, r int32
	var cK, cL, cM, x, cN, cO, cP, L, cQ, cR, cS, N, cT, cU, aM, aN int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, ad, c3, c4, c5, c6, c7, c8, c9 int32
	var da, aO, db, dc, dd, de, df, dg, dh, aP, di, dj, dk, dl, dm, dn int32
	var do, dp, i, j, k, l, n, o, dq, dr, ds, dt, du, dv, y, dw int32
	var dx, dy int32
	var aQ int64
	C = 0
	aR = m.G1
	if aR == 2 {
		goto i
	}
	t = l0
	f = l1
	O = l2
	ae = C
	u = C
	v = C
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	d = C
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	z = ae
n:
	bb = m.G1
	if z != 0 {
		goto o
	}
	af = 1
p:
	if af != 0 {
		goto q
	}
	w = t
r:
	bN = m.G1
	if bN != 0 {
		goto s
	}
	E = base.B2i32(f == 0)
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	F = w
	S = E
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	G = F
	H = S
b:
	bU = m.G1
	if bU == 0 {
		goto z
	}
	az = f
A:
	p = G
	h = az
	T = H
B:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	c = u
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	e = T
	Z = v
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	cB = m.G1
	if cB == 0 {
		goto I
	}
	q = Z
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
L:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
c:
	cF = m.G1
	if cF == 0 {
		goto N
	}
	K = p
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	ab = K
Q:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
S:
	ac = ab
e:
	cJ = m.G1
	if cJ == 0 {
		goto T
	}
	r = ac
U:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
	x = h
W:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
	L = e
Y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 9) != 0 {
		goto Z
	}
	N = x
aa:
	cT = m.G1
	cU = m.G1
	if cU != 0 {
		goto ab
	}
	aM = base.B2i32(L&-3 == 0)
ac:
	if aM != 0 {
		goto ad
	}
	aN = 1
ae:
	if aN != 0 {
		goto af
	}
ag:
	dp = m.G1
	if dp == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = aW
	f = a1
	O = aX
	ae = aY
	u = aZ
	v = a0
	goto j
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = o
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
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
	d = a8
	goto l
m:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	z = ba & 1
	goto n
o:
	af = bb
	goto p
q:
	bc = m.G1
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(d == ag) != 0 {
		goto ai
	}
	D = t
aj:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 1) != 0 {
		goto ak
	}
	au = D
al:
	w = au
	goto r
ai:
	P = 0
	bd = m.G1
	if bd == 2 {
		goto am
	}
	g = t
	ai = P
an:
	bk = m.G1
	if bk == 2 {
		goto ao
	}
	aj = P
ap:
	br = m.G1
	if br == 0 {
		goto aq
	}
	al = P
	Q = ai
ar:
	bt = m.G1
	if bt == 0 {
		goto as
	}
at:
	bw = m.G1
	an = 0
	if base.B2i32(bw == an)|base.B2i32(aj == an) != 0 {
		goto au
	}
	ap = g
av:
	aq = ap
aw:
	bz = m.G1
	if bz == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G1
	if bJ == 1 {
		i = t
		j = f
		k = z
		l = u
		n = v
		o = 0
		goto a
	}
	D = as
	goto aj
am:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = bi
	ai = bj
	goto an
ay:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = Q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	as = 0
	goto f
ao:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	aj = bq
	goto ap
aq:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	bs = *(*int32)(unsafe.Add(a, uint32(g+4)))
	al = base.B2i32(ak != bs)
	Q = ak
	goto ar
as:
	if al != 0 {
		goto g
	}
	if g == 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R&31 != 26 {
		goto d
	}
	if R&127002 != 53274 {
		am = R
		goto az
	}
d:
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bu&67633150 != 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	am = bv
az:
	if am&2048 != 0 {
		aq = g
		goto aw
	}
g:
	goto at
au:
	ao = 1
	m.StepsLeft = b - 1
	bx = Fn5806(m, Q, g, ao)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == ao {
		goto ay
	}
	ap = bx
	goto av
ax:
	as = aq
	goto f
ak:
	m.StepsLeft = b - 1
	bL = Fn5800(m, D)
	a = m.M
	b = m.StepsLeft
	at = 1
	bM = m.G1
	if bM == at {
		i = D
		j = f
		k = z
		l = u
		n = v
		o = at
		goto a
	}
	au = bL
	goto al
s:
	E = z
	goto t
u:
	if E != 0 {
		G = w
		H = E
		goto b
	}
	av = f & 3
	if av != 0 {
		G = w
		H = av
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	bP = base.B2i32(aw&31 != 3)
	if aw&31 != 3 {
		G = w
		H = bP
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(f+80)))
	ax = base.B2i32(aQ == 0)
	if aQ == 0 {
		p = w
		h = f
		T = ax
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[79]))
	F = bQ
	S = ax
	goto v
w:
	m.StepsLeft = b - 1
	Fn2269(m, F, 16811826, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = F
		j = f
		k = S
		l = u
		n = v
		o = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if f&-3 != 0 {
		goto aA
	}
	ay = 0
aB:
	az = ay
	goto A
aA:
	ay = 6
	goto aB
C:
	I = 0
	bW = m.G1
	if bW == 2 {
		goto aC
	}
	U = I
	V = 28
	J = 17996032
	aA = I
	aB = I
aD:
	b6 = m.G1
	if b6 == 2 {
		goto aE
	}
	aC = I
aF:
	cd = m.G1
	if cd == 0 {
		goto aG
	}
	X = aA
	Y = aB
aH:
	ci = m.G1
	aE = 0
	if base.B2i32(ci == aE)|base.B2i32(aC == aE) != 0 {
		goto aI
	}
	aF = J
aJ:
	cl = m.G1
	if cl == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cv = m.G1
	if cv == 1 {
		i = p
		j = h
		k = T
		l = u
		n = v
		o = 3
		goto a
	}
	c = aG
	goto D
aC:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	U = b1
	V = b2
	J = b3
	aA = b5
	aB = b4
	goto aD
aL:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = X
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aG = 0
	goto h
aE:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aC = cc
	goto aF
aG:
	ce = m.G0
	W = ce - 16
	m.G0 = W
	aD = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	cf = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	X = ch
	Y = W
	goto aH
aI:
	m.StepsLeft = b - 1
	cj = Fn2750(m, X, U, V, J)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aL
	}
	aF = cj
	goto aJ
aK:
	m.G0 = Y + 16
	aG = aF
	goto h
E:
	aH = c + 20
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	aI = cx & 1
	if aI != 0 {
		goto aM
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = cy
aN:
	e = aJ
	Z = aI
	goto F
aM:
	aJ = aH
	goto aN
G:
	m.StepsLeft = b - 1
	Fn4905(m, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = p
		j = h
		k = e
		l = c
		n = Z
		o = 4
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = p
	q = base.B2i32(p == 0)
	goto J
K:
	if q != 0 {
		goto c
	}
	if p&3 != 0 {
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn2743(m, c, p)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = p
		j = h
		k = e
		l = c
		n = q
		o = 5
		goto a
	}
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = h
	K = base.B2i32(h == 0)
	goto O
P:
	if K != 0 {
		ac = K
		goto e
	}
	aa = h & 2
	if aa != 0 {
		ac = aa
		goto e
	}
	ab = aa
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2743(m, c, h)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		i = ab
		j = h
		k = e
		l = c
		n = q
		o = 6
		goto a
	}
	goto S
T:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e+24))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e+8))) = uint8(aK)
	if O != 0 {
		goto aO
	}
	aL = 2990
aP:
	r = aL
	goto U
aO:
	aL = 2989
	goto aP
V:
	m.StepsLeft = b - 1
	cL = Fn4967(m, c, e, r)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = r
		j = h
		k = e
		l = c
		n = q
		o = 7
		goto a
	}
	x = cL
	goto W
X:
	m.StepsLeft = b - 1
	cO = Fn1356(m, x)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = r
		j = x
		k = e
		l = c
		n = q
		o = 8
		goto a
	}
	L = cO
	goto Y
Z:
	m.StepsLeft = b - 1
	cR = Fn1356(m, x)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = r
		j = x
		k = L
		l = c
		n = q
		o = 9
		goto a
	}
	N = cR
	goto aa
ab:
	aM = r
	goto ac
ad:
	aN = cT
	goto ae
af:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 10) != 0 {
		goto aQ
	}
aR:
	do = m.G1
	if do == 0 {
		goto aS
	}
	goto ag
aQ:
	cW = m.G1
	if cW == 2 {
		goto aT
	}
	ad = N
aU:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aV
	}
	aO = 0
aW:
	if base.B2i32(c3 == 0)|base.B2i32(aO == 0) != 0 {
		goto aX
	}
aY:
	dc = m.G1
	if dc == 0 {
		goto aZ
	}
a0:
	dn = m.G1
	if dn == 1 {
		i = r
		j = N
		k = L
		l = c
		n = q
		o = 10
		goto a
	}
	goto aR
aT:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ad = c2
	goto aU
a1:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + aP
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ad
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aP
	goto a0
aV:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aO = da
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2410(m, ad, 6, 10)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto a1
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b
	return N
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, b, j int32
	var n, t, u, v, w, ad, ae, af, ag, ah, ai, aj, x, ak, y, z int32
	var al, k, e, o, p, am, A, B, an, ao, C, ap, aq, ar, as, D int32
	var E, q, c, at, F, au, av, aw, G, ax, H, I, ay, az, aA, J int32
	var K, r, f, L, N, aB, O, s, P, Q, l, aC, aD, aE, aF, aG int32
	var aH, h, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	i = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	b = l0
	j = l1
	n = l2
	t = i
	u = i
	v = i
	w = i
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	x = i
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	k = t
	e = u
	o = v
	p = w
j:
	am = m.G1
	A = 0
	if base.B2i32(am == A)|base.B2i32(x == A) != 0 {
		goto k
	}
	C = j
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b = W
	j = X
	n = Y
	t = Z
	u = aa
	v = ac
	w = ab
	goto f
n:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = B
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 28
	m.StepsLeft = d
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	x = aj
	goto h
i:
	y = m.G0
	z = y + -64
	m.G0 = z
	al = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = -122
	e = z
	o = y + -52
	p = al
	goto j
k:
	B = 0
	m.StepsLeft = d - 1
	an = Fn5369(m, p, j, o, B)
	a = m.M
	d = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto n
	}
	C = an
	goto l
m:
	switch C + 1 {
	case 0:
		l = k
		goto a
	case 1:
		goto o
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n+12)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+8))))
	if as&64 == 0 {
		l = k
		goto a
	}
	D = 4
	E = *(*int32)(unsafe.Add(a, uint32(b+D)))
	q = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(c+D)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(q)))
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)))
	aU = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	aV = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aw != 0 {
		goto b
	}
	G = b + 4
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	H = b + 20
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = b + 8
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H + (ay - ax)
b:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aA != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 20
c:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	J = 8
	*(*int32)(unsafe.Add(a, uint32(c+J))) = at
	K = *(*int32)(unsafe.Add(a, uint32(b+J)))
	if K != 0 {
		goto p
	}
q:
	if E != 8192 {
		goto d
	}
	s = b
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = 8
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(s+P)))
	if Q != 0 {
		s = Q
		goto r
	}
d:
	l = 0
a:
	m.G0 = e - -64
	m.StepsLeft = d
	return l
o:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aq
	goto d
p:
	r = K
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	m.StepsLeft = d - 1
	f = Fn8127(m, 44)
	a = m.M
	d = m.StepsLeft
	if f != 0 {
		goto t
	}
u:
	if f == 0 {
		goto v
	}
	L = 8
	N = r + 4
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f+L))) = aB
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	O = *(*int32)(unsafe.Add(a, uint32(r+L)))
	if O != 0 {
		r = O
		goto s
	}
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+8))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(f+4))) = E
	goto u
v:
	l = -5
	goto a
}
func Fn5634(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cj, ck, cl, cm, cn, y, co, cp, cq, cr, cs, ct, cu, cv, c int32
	var E, ba, F, ax, G, H, z, cw, cx, cy, cz, cA, cB, cC, g, cD int32
	var cE, Z, cF, bb, bc, cG, cH, cI, cJ, cK, bd, cL, cM, L, C, cN int32
	var cO, cP, cQ, cR, cS, cT, ay, cU, cV, cW, be, bf, cX, bg, cY, cZ int32
	var az, c0, aa, c1, bh, bi, bj, bk, aA, c2, c3, bl, c4, bm, c5, bn int32
	var bo, bp, c6, c7, c8, c9, da, db, bq, dc, dd, de, aB, df, d, dg int32
	var I, dh, di, dj, br, bs, aC, ab, N, h, dk, O, bt, aD, aE, aF int32
	var dl, bu, dm, dn, bv, aG, do, ac, dp, bw, bx, dq, by, bz, P, e int32
	var aH, t, u, dr, ad, aI, aJ, ds, dt, du, D, dv, dw, bA, dx, Q int32
	var dy, bB, dz, aK, dA, dB, dC, dD, dE, aL, dF, dG, dH, aM, bC, aN int32
	var dI, dJ, dK, dL, dM, dN, dO, aO, dP, dQ, ae, dR, bD, dS, dT, v int32
	var dU, dV, aP, dW, dX, bE, dY, dZ, d0, bF, bG, bH, d1, d2, d3, d4 int32
	var d5, d6, aQ, d7, d8, d9, bI, ea, aR, eb, aS, ec, af, ed, ee, ef int32
	var eg, eh, ag, ei, ej, ek, el, f, bJ, aT, R, em, en, eo, ep, eq int32
	var er, es, ah, et, ai, eu, ev, bK, aj, ak, ew, bL, ex, ey, w, ez int32
	var al, eA, eB, bM, am, an, eC, eD, bN, eE, bO, eF, eG, bP, bQ, bR int32
	var bS, bT, eH, bU, bV, bW, bX, eI, eJ, aU, eK, eL, eM, aV, aW, aX int32
	var aY, aZ, eN, eO, eP, eQ, eR, eS, ao, eT, eU, eV, bY, eW, bZ, A int32
	var eX, ap, eY, eZ, e0, e1, e2, a0, e3, e4, e5, i, J, b0, e6, e7 int32
	var e8, e9, fa, fb, fc, aq, fd, S, fe, ff, ar, as, b1, b2, fg, b3 int32
	var fh, fi, fj, b4, a1, fk, at, fl, fm, b5, fn, fo, au, fp, fq, fr int32
	var a2, a3, fs, ft, fu, fv, fw, fx, a4, fy, fz, fA, fB, fC, fD, b6 int32
	var b7, fE, fF, fG, fH, fI, fJ, fK, fL, a5, fM, fN, fO, av, a6, aw int32
	var fP, fQ, fR, fS, fT, fU, fV, a7, fW, b8, fX, fY, fZ, b9, f0, f1 int32
	var ca, f2, f3, f4, f5, f6, f7, a8, f8, f9, ga, cb, gb, cc, gc, K int32
	var T, U, V, W, X, Y, gd, ge, gf, a9, cd, ce, cf, cg, ch, ci int32
	var gg, gh, gi, j, k, l, n, o, p, q, r, s, gj, gk, gl, gm int32
	var gn, gp, B, gq, gr, gs int32
	_, _ = dX, fZ
	x = 0
	cj = m.G1
	if cj == 2 {
		goto p
	}
	c = l0
	E = x
	ba = x
	F = x
	ax = x
	G = x
	H = x
	z = x
q:
	cw = m.G1
	if cw == 2 {
		goto r
	}
	g = x
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	Z = ba
u:
	cF = m.G1
	bb = 0
	if base.B2i32(cF == bb)|base.B2i32(g == bb) != 0 {
		goto v
	}
	d = ax
w:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	I = base.B2i32(c == 0)
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	aC = E
	ab = I
	N = F
	h = H
A:
	dk = m.G1
	if dk == 0 {
		goto B
	}
	aE = aC
	aF = G
C:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
	bv = aE
	aG = aF
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	P = bv
	e = ab
	aH = N
	t = aG
	u = z
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
	aJ = aH
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	D = aJ
O:
	dv = m.G1
	if dv == 0 {
		goto P
	}
	Q = P
Q:
	dy = m.G1
	if Q != 0 {
		goto R
	}
	bB = 1
S:
	if bB != 0 {
		goto T
	}
	aS = Q
U:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	bZ = aS
W:
	A = bZ
X:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto aa
	}
	b6 = base.B2i32(e == 0)
ab:
	if b6 != 0 {
		goto ac
	}
	b7 = 1
ad:
	if b7 != 0 {
		goto ae
	}
af:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	cc = c
ah:
	gc = m.G1
	if gc == 0 {
		goto ai
	}
	K = cc
	T = A
	U = e
	V = D
	W = t
	X = h
	Y = u
b:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
ak:
	gf = m.G1
	if gf == 0 {
		goto al
	}
	a9 = K
	cd = T
	ce = U
	cf = V
	cg = W
	ch = X
	ci = Y
am:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	gi = m.G1
	if gi == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 32
	cn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = co
	E = cv
	ba = cp
	F = cq
	ax = cr
	G = cs
	H = ct
	z = cu
	goto q
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = s
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 32
	m.StepsLeft = b
	return 0
r:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	g = cC
	goto s
t:
	cE = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = cE
	goto u
v:
	bc = 0
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	L = Z
	C = 1
ar:
	cN = m.G1
	if cN == 2 {
		goto as
	}
	ay = bc
at:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto au
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	be = base.B2i32(uint32(C) <= uint32(cW))
av:
	if be != 0 {
		goto aw
	}
	bf = 1
ax:
	if bf != 0 {
		goto ay
	}
	aa = L
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	aA = C
aB:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ay == 1) != 0 {
		goto aC
	}
	bm = aa
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	df = m.G1
	if df == 1 {
		j = c
		k = E
		l = Z
		n = F
		o = ax
		p = G
		q = H
		r = z
		s = 0
		goto a
	}
	d = aB
	goto w
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bd)))
	cM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	L = cL
	C = cM
	goto ar
h:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bp
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	aB = 0
	goto c
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ay = cT
	goto at
au:
	be = bc
	goto av
aw:
	bf = cU
	goto ax
ay:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(ay == bg) != 0 {
		goto aF
	}
	az = L
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	aa = az
	goto az
aF:
	m.StepsLeft = b - 1
	cY = Fn2741(m, L, C)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bn = L
		bo = C
		bp = 0
		goto h
	}
	az = cY
	goto aG
aH:
	aB = az
	goto c
aA:
	bh = 4
	bi = C << 2
	if uint32(bi) <= uint32(bh) {
		goto aI
	}
	bj = bi
aJ:
	if 126 <= uint32(C) {
		goto aK
	}
	bk = bj + 12
aL:
	aA = bk
	goto aB
aI:
	bj = bh
	goto aJ
aK:
	bk = 16
	goto aL
aC:
	m.StepsLeft = b - 1
	c3 = Fn2742(m, aa, 0, aA)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c4 = m.G1
	if c4 == bl {
		bn = aa
		bo = aA
		bp = bl
		goto h
	}
	bm = c3
	goto aD
aE:
	aB = bm
	goto c
x:
	I = Z
	goto y
z:
	if I != 0 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	if c&3 != 0 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if di&31 != 12 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, _consts[82]))
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bs = br & -2
	aC = bs
	ab = bs
	N = br
	h = dj
	goto A
B:
	O = aC
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = base.B2i32(O == 18001916)
	if O == 18001916 {
		bv = O
		aG = bt
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aD != 0 {
		O = aD
		goto aM
	}
	aE = aD
	aF = bt
	goto C
D:
	m.StepsLeft = b - 1
	Fn2295(m, ab, 18001916)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dm = m.G1
	if dm == bu {
		j = c
		k = aE
		l = ab
		n = N
		o = d
		p = aF
		q = h
		r = z
		s = bu
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ac = c + 20
	if N&1 != 0 {
		goto aN
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bw = dp
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&31 != 12 {
		a9 = c
		cd = ac
		ce = bx
		cf = N
		cg = aG
		ch = h
		ci = z
		goto am
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bz = by & -2
	P = ac
	e = bx
	aH = bz
	t = bz
	u = by
	goto I
aN:
	bw = ac
	goto aO
J:
	ad = aH
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18001916 {
		D = ad
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aI != 0 {
		ad = aI
		goto aP
	}
	aJ = aI
	goto K
L:
	m.StepsLeft = b - 1
	Fn2295(m, t, 18001916)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = c
		k = P
		l = e
		n = aJ
		o = d
		p = t
		q = h
		r = u
		s = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if u&1 != 0 {
		goto aQ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = dw
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	Q = base.B2i32(dx != 18001980)
	goto Q
aQ:
	bA = P
	goto aR
R:
	bB = dy
	goto S
T:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 3) != 0 {
		goto aS
	}
	aR = Q
aT:
	eb = m.G1
	if eb == 0 {
		A = aR
		goto X
	}
	aS = aR
	goto U
aS:
	aK = 0
	dA = m.G1
	if dA == 2 {
		goto aU
	}
	aM = e
	bC = aK
	aN = aK
aV:
	dI = m.G1
	if dI == 2 {
		goto aW
	}
	aO = aK
aX:
	dP = m.G1
	if dP == 0 {
		goto aY
	}
	ae = bC
aZ:
	dR = m.G1
	bD = 0
	if base.B2i32(dR == bD)|base.B2i32(aO == bD) != 0 {
		goto a0
	}
	v = ae
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	aP = aN
a3:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aO == 1) != 0 {
		goto a4
	}
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		j = c
		k = Q
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 3
		goto a
	}
	aR = bI
	goto aT
aU:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	dG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = dF
	bC = dH
	aN = dG
	goto aV
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bH
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bG
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bI = 0
	goto i
aW:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aO = dO
	goto aX
aY:
	dQ = *(*int32)(unsafe.Add(a, _consts[83]))
	ae = dQ
	goto aZ
a0:
	m.StepsLeft = b - 1
	dS = Fn2739(m, ae, 8, 40)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bF = ae
		bG = aN
		bH = 0
		goto j
	}
	v = dS
	goto a1
a2:
	*(*int64)(unsafe.Add(a, uint32(v+12))) = 2
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = dV | 16777216
	aP = v + 16
	goto a3
a4:
	m.StepsLeft = b - 1
	dX = Fn5724(m, aP, 17889328, aM)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dY = m.G1
	if dY == bE {
		bF = v
		bG = aP
		bH = bE
		goto j
	}
	goto a5
a6:
	d0 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d0 | 32768
	m.StepsLeft = b - 1
	Fn2745(m)
	a = m.M
	b = m.StepsLeft
	bI = v
	goto i
V:
	af = 0
	ed = m.G1
	if ed == 2 {
		goto a7
	}
	f = e
	bJ = af
	aT = af
	R = af
a8:
	em = m.G1
	if em == 2 {
		goto a9
	}
	ah = af
ba:
	et = m.G1
	if et != 0 {
		goto bb
	}
	ai = base.B2i32(f < 0)
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	aj = ai
	ak = aT
be:
	ew = m.G1
	bL = 0
	if base.B2i32(ew == bL)|base.B2i32(ah == bL) != 0 {
		goto bf
	}
	w = aj
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	al = ak
bi:
	eA = m.G1
	if eA == 0 {
		goto bj
	}
	am = al
	an = R
bk:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ah == 1) != 0 {
		goto bl
	}
	bO = f
bm:
	eF = m.G1
	if eF == 0 {
		goto bn
	}
	bQ = bO
bo:
	bR = bQ
	bS = am
	bT = an
bp:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	bU = bR
	bV = w
	bW = bS
	bX = bT
br:
	eI = m.G1
	if eI == 0 {
		goto bs
	}
	aU = bU
bt:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ah == 2) != 0 {
		goto bu
	}
bv:
	eM = m.G1
	if eM == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eW = m.G1
	if eW == 1 {
		j = c
		k = aS
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 4
		goto a
	}
	bZ = bY
	goto W
a7:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(ag)))
	ej = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	f = ei
	bJ = el
	aT = ej
	R = ek
	goto a8
d:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = aZ
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aY
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	bY = 0
	goto k
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	ah = es
	goto ba
bb:
	ai = bJ
	goto bc
bd:
	if ai != 0 {
		bU = f
		bV = ai
		bW = aT
		bX = R
		goto br
	}
	ev = *(*int32)(unsafe.Add(a, _consts[83]))
	if 4 < uint32(f) {
		goto l
	}
	if uint32(f) <= 2 {
		goto l
	}
	bK = f<<3 + 20
bx:
	aj = ev
	ak = bK
	goto be
l:
	bK = 40
	goto bx
bf:
	m.StepsLeft = b - 1
	ex = Fn2739(m, aj, 8, ak)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aV = f
		aW = aj
		aX = ak
		aY = R
		aZ = 0
		goto d
	}
	w = ex
	goto bg
bh:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 2
	al = base.B2i32(uint32(f) < 5)
	goto bi
bj:
	if al != 0 {
		bR = f
		bS = al
		bT = R
		goto bp
	}
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if eB&16777216 != 0 {
		goto by
	}
	bM = 17889440
bz:
	am = w + 16
	an = bM
	goto bk
by:
	bM = 17889328
	goto bz
bl:
	m.StepsLeft = b - 1
	eD = Fn5724(m, am, an, f)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eE = m.G1
	if eE == bN {
		aV = f
		aW = w
		aX = am
		aY = an
		aZ = bN
		goto d
	}
	bO = eD
	goto bm
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	bP = eG | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	bQ = bP
	goto bo
bq:
	bY = w
	goto k
bs:
	eJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = eJ
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn2269(m, aU, 16934567, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		aV = aU
		aW = bV
		aX = bW
		aY = bX
		aZ = 2
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ap = 0
	eY = m.G1
	if eY == 2 {
		goto bA
	}
	i = A
	J = ap
	b0 = ap
bB:
	e6 = m.G1
	if e6 == 2 {
		goto bC
	}
	aq = ap
bD:
	fd = m.G1
	if fd != 0 {
		goto bE
	}
	S = base.B2i32(i == 0)
bF:
	fe = m.G1
	ff = m.G1
	if ff != 0 {
		goto bG
	}
	if S != 0 {
		au = S
		goto e
	}
	if i&3 != 0 {
		au = S
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar&2048 != 0 {
		au = ar
		goto e
	}
	as = ar
	b1 = base.B2i32(ar&16415 != 16389)
bH:
	if b1 != 0 {
		goto bI
	}
	b2 = 1
bJ:
	if b2 != 0 {
		goto bK
	}
	a1 = as
bL:
	fk = m.G1
	if fk == 0 {
		goto bM
	}
	at = a1
bN:
	fl = m.G1
	if fl == 0 {
		goto bO
	}
bP:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aq == 1) != 0 {
		goto bQ
	}
f:
	fo = m.G1
	if fo == 0 {
		goto m
	}
	au = at
e:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aq == 2) != 0 {
		goto bR
	}
bS:
	fr = m.G1
	if fr == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fB = m.G1
	if fB == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 5
		goto a
	}
	goto Z
bA:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	i = e3
	J = e4
	b0 = e5
	goto bB
g:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = a3
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = i
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	goto m
bC:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aq = fc
	goto bD
bE:
	S = b0
	goto bF
bG:
	as = S
	b1 = ap
	goto bH
bI:
	b2 = fe
	goto bJ
bK:
	fg = m.G1
	b3 = 0
	if base.B2i32(fg == b3)|base.B2i32(aq == b3) != 0 {
		goto bU
	}
bV:
	fi = m.G1
	if fi != 0 {
		goto bW
	}
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = fj
bX:
	a1 = b4
	goto bL
bU:
	m.StepsLeft = b - 1
	Fn5838(m, i)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		a2 = as
		a3 = 0
		goto g
	}
	goto bV
bW:
	b4 = as
	goto bX
bM:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 & -16385
	at = base.B2i32(J == 0)
	goto bN
bO:
	if at != 0 {
		goto f
	}
	if J&3 != 0 {
		goto f
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2743(m, i, J)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fn = m.G1
	if fn == b5 {
		a2 = at
		a3 = b5
		goto g
	}
	goto f
bR:
	m.StepsLeft = b - 1
	Fn2379(m, i)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		a2 = au
		a3 = 2
		goto g
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b6 = e
	goto ab
ac:
	b7 = fC
	goto ad
ae:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 6) != 0 {
		goto bY
	}
bZ:
	goto af
bY:
	m.StepsLeft = b - 1
	Fn5579(m, c, 3376, A)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 6
		goto a
	}
	goto bZ
ag:
	fH = m.G1
	if fH == 2 {
		goto b0
	}
	av = d
	a6 = h
	aw = A
b1:
	fP = m.G1
	if fP == 2 {
		goto b2
	}
	a7 = 0
b3:
	fW = m.G1
	b8 = 0
	if base.B2i32(fW == b8)|base.B2i32(a7 == b8) != 0 {
		goto b4
	}
b5:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(a7 == 1) != 0 {
		goto b6
	}
b7:
	f1 = m.G1
	if f1 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gb = m.G1
	if gb == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 7
		goto a
	}
	cc = cb
	goto ah
b0:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	fN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	av = fM
	a6 = fN
	aw = fO
	goto b1
o:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ca
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = av
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = aw
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cb = 0
	goto n
b2:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	a7 = fV
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn6772(m, av)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		ca = 0
		goto o
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	fZ = Fn6775(m, av, a6, aw)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	f0 = m.G1
	if f0 == b9 {
		ca = b9
		goto o
	}
	goto b7
b8:
	cb = aw
	goto n
ai:
	m.StepsLeft = b
	return d
aj:
	m.StepsLeft = b - 1
	Fn2296(m, K, 16793422)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = K
		k = T
		l = U
		n = V
		o = d
		p = W
		q = X
		r = Y
		s = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn2296(m, a9, 16793422)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		j = a9
		k = cd
		l = ce
		n = cf
		o = d
		p = cg
		q = ch
		r = ci
		s = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aZ, a0, a1, a2, a3, k, a4, a5, a6, a7, a8, a9, ba, c, e int32
	var s, o, aj, ak, al, bb, bc, bd, be, bf, bg, bh, p, bi, bj, am int32
	var an, X, i, G, bk, ao, bl, bm, bn, bo, q, t, bp, ap, bq, br int32
	var j, bs, H, bt, aq, ar, bu, as, bv, u, r, bw, at, bx, by, bz int32
	var bA, bB, bC, bD, bE, I, bF, bG, bH, bI, bJ, bK, bL, bM, au, av int32
	var bN, bO, aw, bP, bQ, bR, bS, bT, bU, ax, bV, bW, bX, bY, bZ, ay int32
	var az, b0, Y, b1, l, b2, aA, v, J, b3, aB, Z, b4, aC, aD, g int32
	var K, b5, aE, w, L, b6, aF, aa, b7, aG, aH, aI, d, ab, b8, b9 int32
	var ca, cb, cc, cd, N, O, P, x, ce, cf, cg, f, ch, aJ, ci, cj int32
	var ck, ac, cl, aK, aL, cm, aM, cn, ad, ae, co, Q, cp, cq, cr, cs int32
	var ct, R, cu, cv, cw, cx, S, aN, aO, aP, cy, cz, cA, cB, cC, cD int32
	var cE, af, cF, cG, ag, T, U, ah, cH, aQ, cI, cJ, V, cK, cL, aR int32
	var aS, cM, cN, aT, cO, aU, aV, cP, aW, aX, cQ, cR, cS, cT, cU, cV int32
	var W, cW, cX, cY, aY, cZ, ai, c0, c1, c2, h, c3, y, z, A, B int32
	var C, D, E, c4, c5, c6, c7, c8, c9, n, da, db, dc int32
	F = 0
	aZ = m.G1
	if aZ == 2 {
		goto n
	}
	c = l0
	e = l1
	s = l2
	o = l3
	aj = F
	ak = F
	al = F
o:
	bb = m.G1
	if bb == 2 {
		goto p
	}
	p = F
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	X = aj
	i = ak
	G = al
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	q = X
	t = G
u:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(p == ap) != 0 {
		goto v
	}
	j = o
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	H = s
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	u = c
	r = H
A:
	bw = m.G1
	if r != 0 {
		goto B
	}
	at = 1
C:
	if at != 0 {
		goto D
	}
	l = u
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	g = l
	K = r
e:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	aI = g
H:
	d = aI
	ab = K
f:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	N = e
	O = ab
	P = q
	x = t
J:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
	f = P
L:
	ch = m.G1
	if ch == 0 {
		goto M
	}
	ad = N
	ae = O
N:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(p == 3) != 0 {
		goto O
	}
	ai = ad
P:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
R:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(p == 4) != 0 {
		goto S
	}
T:
	h = f
a:
	c3 = m.G1
	if c3 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 28
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = a4
	e = ba
	s = a5
	o = a6
	aj = a7
	ak = a8
	al = a9
	goto o
b:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = E
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = D
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 28
	m.StepsLeft = b
	return 0
p:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	p = bh
	goto q
r:
	bj = m.G0
	am = bj - 16
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	X = base.B2i32(an != 524287)
	i = am
	G = an
	goto s
t:
	if X == 0 {
		goto V
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	if bl != 1 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bm != s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	bn = *(*int32)(unsafe.Add(a, _consts[84]))
	h = bn + G&524287*20
	goto a
V:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	h = ao
	goto a
g:
	bo = *(*int32)(unsafe.Add(a, _consts[84]))
	q = 0
	t = bo + G&524287*20
	goto u
v:
	m.StepsLeft = b - 1
	bq = Fn5678(m, c, t, s, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = c
		z = e
		A = s
		B = o
		C = q
		D = t
		E = 0
		goto b
	}
	j = bq
	goto w
x:
	if j == 0 {
		h = q
		goto a
	}
	H = base.B2i32(c == 0)
	goto y
z:
	if H != 0 {
		g = c
		K = H
		goto e
	}
	aq = c & 3
	if aq != 0 {
		g = c
		K = aq
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = base.B2i32(ar&127007 != 53274)
	if ar&127007 != 53274 {
		g = c
		K = bu
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	u = as
	r = base.B2i32(bv&30 != 2)
	goto A
B:
	at = bw
	goto C
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	Y = u
X:
	b1 = m.G1
	if b1 == 0 {
		d = Y
		ab = r
		goto f
	}
	l = Y
	goto E
W:
	by = m.G1
	if by == 2 {
		goto Y
	}
	I = u
Z:
	bF = m.G1
	bG = m.G1
	if bG == 2 {
		goto aa
	}
	au = 0
ab:
	if base.B2i32(bF == 0)|base.B2i32(au == 0) != 0 {
		goto ac
	}
	aw = I
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = 1
	b0 = m.G1
	if b0 == az {
		y = u
		z = e
		A = r
		B = j
		C = q
		D = t
		E = az
		goto b
	}
	Y = ay
	goto X
Y:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	I = bE
	goto Z
af:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ax
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = I
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + ax
	ay = 0
	goto h
aa:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	au = bM
	goto ab
ac:
	av = 1
	m.StepsLeft = b - 1
	bN = Fn1708(m, I, av, 10)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == av {
		goto af
	}
	aw = bN
	goto ad
ae:
	ay = aw
	goto h
F:
	if l == 0 {
		goto i
	}
	if l&3 != 0 {
		goto i
	}
	v = l + 4
c:
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J == 0 {
		goto ag
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if b3&8220 != 0 {
		goto ah
	}
	aC = J
ai:
	aD = aC
aj:
	d = aD
	ab = r
	goto f
i:
	switch l {
	case 0:
		v = 18650180
		goto c
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if l&1 != 0 {
		goto am
	}
	aA = 18651740
an:
	v = aA
	goto c
al:
	v = 18650176
	goto c
ak:
	v = 18650172
	goto c
am:
	aA = 18650108
	goto an
ag:
	aD = 0
	goto aj
ah:
	aB = J
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if b4&8220 != 0 {
		aB = Z
		goto ao
	}
	aC = Z
	goto ai
G:
	if g == 0 {
		goto j
	}
	if g&3 != 0 {
		goto j
	}
	w = g + 4
d:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L == 0 {
		goto ap
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if b6&8220 != 0 {
		goto aq
	}
	aG = L
ar:
	aH = aG
as:
	aI = aH
	goto H
j:
	switch g {
	case 0:
		w = 18650180
		goto d
	default:
	case 2:
		goto at
	case 6:
		goto au
	}
	if g&1 != 0 {
		goto av
	}
	aE = 18651740
aw:
	w = aE
	goto d
au:
	w = 18650176
	goto d
at:
	w = 18650172
	goto d
av:
	aE = 18650108
	goto aw
ap:
	aH = 0
	goto as
aq:
	aF = L
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if b7&8220 != 0 {
		aF = aa
		goto ax
	}
	aG = aa
	goto ar
I:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if uint32(ca) <= uint32(b9) {
		h = q
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d+91))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+18))))
	N = cd
	O = cb
	P = i + 15
	x = base.B2i32(uint32(cc) < 8)
	goto J
K:
	m.StepsLeft = b - 1
	cf = Fn5675(m, j, O, N, P, x)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = d
		z = N
		A = O
		B = j
		C = P
		D = x
		E = 2
		goto b
	}
	f = cf
	goto L
M:
	if f == 0 {
		h = f
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d+90))))
	if uint32(aJ) <= uint32(ci) {
		goto k
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if cj&16 != 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(d+90))) = uint8(aJ)
k:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if ck != 1 {
		h = f
		goto a
	}
	ac = d + 91
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aK = 1
	aL = cl + aK
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aL)
	cm = *(*int32)(unsafe.Add(a, _consts[85]))
	if base.B2i32(int32(uint32(cm)>>3)&aK == 0) == 0 {
		h = f
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cn = base.B2i32(uint32(aM) < 8)
	if uint32(aM) < 8 {
		h = f
		goto a
	}
	ad = cn
	ae = aL
	goto N
O:
	Q = 0
	cp = m.G1
	if cp == 2 {
		goto ay
	}
	S = d
	aN = Q
	aO = Q
	aP = Q
az:
	cy = m.G1
	if cy == 2 {
		goto aA
	}
	af = Q
aB:
	cF = m.G1
	if cF == 0 {
		goto aC
	}
	T = aN
	U = aO
	ah = aP
aD:
	cH = m.G1
	aQ = 0
	if base.B2i32(cH == aQ)|base.B2i32(af == aQ) != 0 {
		goto aE
	}
	V = S
aF:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto aG
	}
	aR = base.B2i32(V == 2)
aH:
	if aR != 0 {
		goto aI
	}
	aS = 1
aJ:
	if aS != 0 {
		goto aK
	}
	aV = T
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cZ = m.G1
	if cZ == 1 {
		y = d
		z = ad
		A = ae
		B = j
		C = f
		D = x
		E = 3
		goto b
	}
	ai = aY
	goto P
ay:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	cv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = cu
	aN = cx
	aO = cv
	aP = cw
	goto az
m:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aX
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = T
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aY = 0
	goto l
aA:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	af = cE
	goto aB
aC:
	cG = m.G0
	ag = cG - 16
	m.G0 = ag
	T = 2
	U = ag + 15
	ah = ag
	goto aD
aE:
	m.StepsLeft = b - 1
	cI = Fn6704(m, S, U, 3896)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aW = S
		aX = 0
		goto m
	}
	V = cI
	goto aF
aG:
	aR = U
	goto aH
aI:
	aS = cK
	goto aJ
aK:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(af == 1) != 0 {
		goto aN
	}
	aU = T
aO:
	aV = aU
	goto aL
aN:
	m.StepsLeft = b - 1
	cN = Fn5834(m, V)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cO = m.G1
	if cO == aT {
		aW = V
		aX = aT
		goto m
	}
	aU = cN
	goto aO
aM:
	m.G0 = ah + 16
	aY = aV
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	goto R
S:
	m.StepsLeft = b - 1
	Fn2280(m, 3, 16924797, i)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		y = d
		z = ai
		A = ae
		B = j
		C = f
		D = x
		E = 4
		goto b
	}
	goto T
U:
	m.G0 = i + 16
	m.StepsLeft = b
	return h
}
func Fn5685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ce, cf, cg, ch, ci, d, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, h, e, av, f, aw, bl, bm, bn, bo, ax, ct, cu, cv, cw, cx int32
	var cy, cz, s, cA, cB, ay, bp, az, bq, br, bs, bt, bu, cC, R, aA int32
	var S, t, T, u, cD, aB, U, bv, bw, bx, by, n, bz, v, i, j int32
	var w, cE, cF, V, cG, bA, aC, cH, bB, aD, aE, cI, x, bC, cJ, bD int32
	var bE, cK, k, cL, aF, aG, aH, W, cM, bF, cN, cO, cP, bG, o, X int32
	var Y, y, cQ, aI, aJ, aK, aL, Z, bH, aM, aN, aO, aP, aQ, cR, aa int32
	var z, aR, aS, A, B, cS, aT, aU, ab, bI, bJ, bK, bL, ac, C, bM int32
	var bN, D, ad, cT, bO, E, ae, cU, aV, aW, cV, bP, cW, cX, cY, bQ int32
	var af, p, cZ, bR, ag, bS, bT, bU, bV, F, G, H, I, J, K, L int32
	var N, c0, aX, aY, aZ, ah, a0, a1, a2, a3, c1, a4, c2, c3, c4, c5 int32
	var c6, a5, c7, c8, c9, c, bW, bX, da, db, dc, dd, de, df, dg, bY int32
	var dh, di, bZ, a6, q, dj, dk, a7, dl, a8, b0, dm, dn, a9, b1, b2 int32
	var do, dp, ba, b3, dq, dr, b4, ai, b5, bb, ds, b6, dt, du, bc, dv int32
	var O, dw, b7, bd, dx, dy, dz, dA, dB, dC, dD, be, dE, dF, dG, b8 int32
	var dH, P, dI, aj, dJ, bf, Q, dK, bg, b9, dL, dM, bh, ca, dN, dO int32
	var bi, cb, dP, dQ, cc, ak, bj, bk, cd, dR, dS, r, dT, dU, dV, al int32
	var am, an, ao, ap, aq, ar, as, at, au, dW, dX, dY, dZ, d0, d1, g int32
	var d2, d3, d4 int32
	l = 0
	ce = m.G1
	if ce == 2 {
		goto k
	}
	h = l0
	e = l1
	av = l2
	f = l3
	aw = l4
	bl = l
	bm = l
	bn = l
	bo = l
	ax = l
l:
	ct = m.G1
	if ct == 2 {
		goto m
	}
	s = l
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	R = av
	aA = aw
	S = bl
	t = bm
	T = bn
	u = bo
p:
	cD = m.G1
	if cD == 0 {
		goto q
	}
	bw = aA
	bx = T
	by = ax
r:
	n = R
	bz = bw
	v = S
	i = t
	j = bx
	w = by
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto t
	}
	V = bz
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	aG = n
	aH = V
	W = v
w:
	cM = m.G1
	bF = 0
	if base.B2i32(cM == bF)|base.B2i32(s == bF) != 0 {
		goto x
	}
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	bG = j
A:
	o = aG
	X = aH
	Y = W
	y = bG
d:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	aM = X
	aN = Y
	aO = i
	aP = y
	aQ = w
C:
	cR = m.G1
	if cR == 0 {
		F = e
		G = o
		H = f
		I = aM
		J = aN
		K = aO
		L = aP
		N = aQ
		goto b
	}
	aa = o
	z = aM
	aR = aN
	aS = aO
	A = aP
	B = aQ
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
	bJ = aa
	bK = z
	bL = aR
	ac = aS
F:
	C = e
	bM = bJ
	bN = f
	D = bK
	ad = bL
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto H
	}
	E = bM
	ae = bN
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	aW = ae
K:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
M:
	cX = m.G1
	if cX == 0 {
		goto N
	}
	bQ = D
O:
	af = aW
	p = bQ
f:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	bT = C
	bU = E
	bV = ad
Q:
	F = bT
	G = bU
	H = af
	I = p
	J = bV
	K = ac
	L = A
	N = B
b:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	aX = F
	aY = G
	aZ = H
	ah = I
	a0 = J
	a1 = K
	a2 = L
	a3 = N
S:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(s == 2) != 0 {
		goto T
	}
	P = h
U:
	dI = m.G1
	if dI == 0 {
		goto V
	}
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(s == 3) != 0 {
		goto X
	}
Y:
	dV = m.G1
	if dV == 0 {
		goto Z
	}
	m.StepsLeft = b
	return
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 40
	ci = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	co = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = cj
	e = cs
	av = ck
	f = cl
	aw = cm
	bl = cn
	bm = co
	bn = cp
	bo = cq
	ax = cr
	goto l
c:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = au
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = at
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 40
	m.StepsLeft = b
	return
m:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	s = cz
	goto n
o:
	cB = m.G0
	ay = 16
	bp = cB - ay
	m.G0 = bp
	az = *(*int32)(unsafe.Add(a, _consts[84]))
	bq = 524287
	br = 20
	bs = az + aw&bq*br
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+ay))))
	bu = az + av&bq*br
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ay))))
	R = bu
	aA = bt
	S = az
	t = bs
	T = base.B2i32(bt == cC)
	u = bp
	goto p
q:
	if T != 0 {
		aa = R
		z = aA
		aR = S
		aS = t
		A = T
		B = ax
		goto D
	}
	aB = t + 12
	U = *(*int32)(unsafe.Add(a, uint32(aB)))
	bv = base.B2i32(U == 524287)
	if U == 524287 {
		F = e
		G = R
		H = f
		I = bv
		J = S
		K = t
		L = U
		N = aB
		goto b
	}
	bw = bv
	bx = U
	by = aB
	goto r
t:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i+18))))
	V = base.B2i32(cF != 1)
	goto u
v:
	if V != 0 {
		o = n
		X = V
		Y = v
		y = j
		goto d
	}
	bA = 4
	aC = *(*int32)(unsafe.Add(a, uint32(i+bA)))
	cH = *(*int32)(unsafe.Add(a, uint32(n+bA)))
	if aC != cH {
		goto aa
	}
	x = n
ab:
	bC = 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+bC))))
	bD = 2
	bE = 4
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i+bC))))
	k = *(*int32)(unsafe.Add(a, uint32(cK<<(uint(bD)%32)+f-bE)))
	*(*int32)(unsafe.Add(a, uint32(cJ<<(uint(bD)%32)+e-bE))) = k
	cL = base.B2i32(k == 0)
	if k == 0 {
		o = x
		X = cL
		Y = k
		y = j
		goto d
	}
	aF = k & 3
	if aF != 0 {
		o = x
		X = aF
		Y = k
		y = j
		goto d
	}
	aG = x
	aH = aF
	W = k
	goto w
aa:
	bB = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	if aD == 524287 {
		aX = e
		aY = aD
		aZ = f
		ah = aC
		a0 = v
		a1 = i
		a2 = j
		a3 = w
		goto S
	}
	aE = v + aD&524287*20
	cI = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if cI != aC {
		bB = aE
		goto ac
	}
	x = aE
	goto ab
x:
	m.StepsLeft = b - 1
	Fn2743(m, h, W)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		al = h
		am = e
		an = aG
		ao = f
		ap = aH
		aq = W
		ar = i
		as = j
		at = w
		au = 0
		goto c
	}
	goto y
z:
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = cP
	goto A
B:
	aI = *(*int32)(unsafe.Add(a, _consts[84]))
	aJ = 524287
	aK = aI + y&aJ*20
	aL = aK + 12
	Z = *(*int32)(unsafe.Add(a, uint32(aL)))
	bH = base.B2i32(Z != aJ)
	if Z != aJ {
		n = o
		bz = bH
		v = aI
		i = aK
		j = Z
		w = aL
		goto s
	}
	aM = bH
	aN = aI
	aO = aK
	aP = Z
	aQ = aL
	goto C
E:
	if z == 0 {
		F = e
		G = aa
		H = f
		I = z
		J = aR
		K = aS
		L = A
		N = B
		goto b
	}
	aT = z << 2
	if aT != 0 {
		goto ad
	}
ae:
	aU = aa + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bI = base.B2i32(ab == 0)
	if ab == 0 {
		F = e
		G = bI
		H = f
		I = ab
		J = aT
		K = aU
		L = A
		N = B
		goto b
	}
	bJ = bI
	bK = ab
	bL = 0
	ac = aU
	goto F
ad:
	base.MemoryCopy(m, e, f, aT)
	goto ae
H:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	E = bO
	ae = base.B2i32(bO == 0)
	goto I
J:
	if ae != 0 {
		af = ae
		p = D
		goto f
	}
	aV = E & 3
	if aV != 0 {
		af = aV
		p = D
		goto f
	}
	aW = aV
	goto K
L:
	m.StepsLeft = b - 1
	Fn2743(m, h, E)
	a = m.M
	b = m.StepsLeft
	bP = 1
	cW = m.G1
	if cW == bP {
		al = h
		am = C
		an = E
		ao = aW
		ap = D
		aq = ad
		ar = ac
		as = A
		at = B
		au = bP
		goto c
	}
	goto M
N:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bQ = cY
	goto O
P:
	bR = C + 4
	ag = ad + 1
	bS = base.B2i32(uint32(ag) < uint32(p&255))
	if uint32(ag) < uint32(p&255) {
		C = bR
		bM = bS
		bN = af
		D = p
		ad = ag
		goto G
	}
	bT = bR
	bU = bS
	bV = ag
	goto Q
R:
	m.G0 = u + 16
	m.StepsLeft = b
	return
T:
	a4 = 0
	c2 = m.G1
	if c2 == 2 {
		goto af
	}
	c = ah
	bW = a4
	bX = a4
ag:
	da = m.G1
	if da == 2 {
		goto ah
	}
	bY = a4
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	a6 = bW
	q = bX
ak:
	dj = m.G1
	if dj == 0 {
		goto al
	}
	a7 = a6
am:
	dl = m.G1
	if dl == 0 {
		goto an
	}
	bb = a7
ao:
	ds = m.G1
	b6 = 0
	if base.B2i32(ds == b6)|base.B2i32(bY == b6) != 0 {
		goto ap
	}
	bc = c
aq:
	dv = m.G1
	if dv == 0 {
		bd = bc
		goto g
	}
	O = bc
e:
	dw = m.G1
	if dw != 0 {
		goto ar
	}
	b7 = O<<4 | 15
as:
	bd = b7
g:
	dx = m.G1
	if dx == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		al = h
		am = aX
		an = aY
		ao = aZ
		ap = ah
		aq = a0
		ar = a1
		as = a2
		at = a3
		au = 2
		goto c
	}
	P = b8
	goto U
af:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	c = c7
	bW = c9
	bX = c8
	goto ag
au:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = q
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	b8 = 0
	goto h
ah:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bY = dg
	goto ai
aj:
	di = m.G0
	bZ = di - 16
	m.G0 = bZ
	a6 = base.B2i32(uint32(c) < 175)
	q = bZ
	goto ak
al:
	if a6 != 0 {
		bd = c
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, _consts[54]))
	a7 = base.B2i32(uint32(dk) <= uint32(c))
	goto am
an:
	if a7 != 0 {
		O = c
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a8
	b0 = a8 + 20
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(a8+16))))
	if dm&1 == 0 {
		goto av
	}
	a9 = b0
aw:
	b1 = 0
	b2 = int32(uint32(c) >> 9)
	do = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(do) <= uint32(b2) {
		ai = b1
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(dp+b2<<2)))
	if ba == 0 {
		ai = b1
		goto i
	}
	b3 = ba + 20
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ba+16))))
	if dq&1 != 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = dr
ay:
	ai = b4 + c&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	if ai == 0 {
		O = c
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b5 == 0 {
		O = c
		goto e
	}
	bb = b5
	goto ao
av:
	dn = *(*int32)(unsafe.Add(a, uint32(b0)))
	a9 = dn
	goto aw
ax:
	b4 = b3
	goto ay
ap:
	m.StepsLeft = b - 1
	dt = Fn6205(m, bb)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto au
	}
	bc = dt
	goto aq
ar:
	b7 = O
	goto as
at:
	m.G0 = q + 16
	b8 = bd
	goto h
V:
	aj = 0
	dJ = m.G0
	bf = dJ - 16
	if 174 < uint32(P) {
		goto az
	}
	Q = P
aA:
	if Q == 0 {
		r = aj
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(dK) <= uint32(Q) {
		r = aj
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bg
	b9 = bg + 20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bg+16))))
	if dL&1 == 0 {
		goto aB
	}
	bh = b9
aC:
	ca = int32(uint32(Q) >> 9)
	dN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(dN) <= uint32(ca) {
		ak = aj
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(dO+ca<<2)))
	if bi == 0 {
		ak = aj
		goto j
	}
	cb = bi + 20
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bi+16))))
	if dP&1 != 0 {
		goto aD
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = dQ
aE:
	ak = cc + Q&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bf + 12
	bj = 0
	if ak == bj {
		r = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if bk == 0 {
		r = bj
		goto a
	}
	cd = bk + 16
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if dR&32 == 0 {
		r = cd
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(cd)))
	r = dS
a:
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	goto W
az:
	Q = int32(uint32(P) >> 4)
	goto aA
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(b9)))
	bh = dM
	goto aC
aD:
	cc = cb
	goto aE
X:
	m.StepsLeft = b - 1
	Fn2289(m, 16807081, u)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		al = P
		am = aX
		an = aY
		ao = aZ
		ap = ah
		aq = a0
		ar = a1
		as = a2
		at = a3
		au = 3
		goto c
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, br, bs, bt, bu, bv, c, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, l, x, aL, V, W, X, Y, Z, aa int32
	var ab, ac, ad, aM, ae, af, ag, bM, bN, bO, bP, bQ, bR, bS, H, bT int32
	var aN, bU, bV, I, ah, bW, aO, bX, bY, A, bZ, b0, aP, aQ, y, B int32
	var C, D, w, o, p, q, r, s, t, u, v, b1, b2, J, b3, ai int32
	var aR, b4, aS, aT, aU, aV, aW, aX, aY, f, g, h, n, i, j, aZ int32
	var a0, k, b5, b6, aj, K, b7, L, ak, a1, a2, b8, b9, N, O, ca int32
	var cb, a3, cc, E, cd, a4, ce, a5, cf, a6, a7, a8, a9, ba, F, bb int32
	var cg, bc, P, bd, Q, be, bf, bg, bh, bi, ch, R, S, G, T, ci int32
	var bj, bk, bl, al, U, cj, am, bm, bn, an, ao, ap, aq, ar, as, at int32
	var au, ck, z, cl, cm, cn, bo, co, bp, av, cp, bq, aw, cq, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, cr, cs, ct, cu int32
	var cv, cw, d, cx, cy, cz int32
	e = 0
	br = m.G1
	if br == 2 {
		goto f
	}
	l = l0
	x = l1
	aL = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	aM = e
	ae = e
	af = e
	ag = e
g:
	bM = m.G1
	if bM == 2 {
		goto h
	}
	H = e
i:
	bT = m.G1
	if bT == 0 {
		goto j
	}
	I = aL
	ah = aM
k:
	bW = m.G1
	aO = 0
	if base.B2i32(bW == aO)|base.B2i32(H == aO) != 0 {
		goto l
	}
	A = I
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	aQ = V
	y = X
	B = Z
	C = aa
	D = ab
o:
	w = A
	o = aQ
	p = W
	q = Y
	r = ac
	s = ad
	t = ae
	u = af
	v = ag
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	J = w
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	aW = J
	aX = o
	aY = q
	f = r
	g = s
	h = t
	n = u
	i = v
s:
	j = aW
	aZ = aX
	a0 = p
	k = aY
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	aj = aZ
	K = a0
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	N = aj
	O = K
x:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(H == 1) != 0 {
		goto y
	}
	E = N
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	a9 = E
	ba = O
B:
	F = a9
	bb = ba
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	bf = j
	bg = F
	bh = bb
	bi = k
E:
	ch = m.G1
	if ch == 0 {
		goto F
	}
	R = bf
	S = bg
	G = bh
	T = bi
c:
	ci = m.G1
	if G != 0 {
		goto G
	}
	bj = 1
H:
	if bj == 0 {
		w = R
		o = S
		p = G
		q = T
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	bk = R
	bl = S
	al = G
	U = T
I:
	cj = m.G1
	if cj == 0 {
		goto J
	}
	bn = bk
	an = bl
	ao = al
	ap = U
	aq = f
	ar = g
	as = h
	at = n
	au = i
K:
	ck = m.G1
	if ck != 0 {
		goto L
	}
	z = 0
M:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(H == 2) != 0 {
		goto N
	}
	bo = an
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	av = z
d:
	cp = m.G1
	if cp != 0 {
		goto Q
	}
	bq = 1
R:
	aw = bq
e:
	cq = m.G1
	if cq == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + -64
	bv = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = bw
	x = bL
	aL = bx
	V = by
	W = bz
	X = bA
	Y = bB
	Z = bC
	aa = bD
	ab = bE
	ac = bF
	ad = bG
	aM = bH
	ae = bI
	af = bJ
	ag = bK
	goto g
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aK
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aJ
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - -64
	m.StepsLeft = b
	return 0
h:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	H = bS
	goto i
j:
	aN = l + 8
	bU = *(*int32)(unsafe.Add(a, uint32(aN)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	I = bV
	ah = aN
	goto k
l:
	m.StepsLeft = b - 1
	bX = m.T0[I].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ax = I
		ay = V
		az = W
		aA = X
		aB = Y
		aC = Z
		aD = aa
		aE = ab
		aF = ac
		aG = ad
		aH = ae
		aI = af
		aJ = ag
		aK = 0
		goto b
	}
	A = bX
	goto m
n:
	b0 = base.B2i32(A == -1)
	if A == -1 {
		goto T
	}
	aP = A
U:
	aQ = b0
	y = l + 20
	B = aP
	C = l + 16
	D = l + 12
	goto o
T:
	aP = 0
	goto U
p:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = base.B2i32(4 < uint32(b2))
	goto q
r:
	if J != 0 {
		bn = J
		an = o
		ao = p
		ap = q
		aq = r
		ar = s
		as = t
		at = u
		au = v
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(uint32(aR) <= uint32(ai)) {
		b4 = *(*int32)(unsafe.Add(a, uint32(D)))
		aS = 3
		aT = l + aS
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
		aV = *(*int32)(unsafe.Add(a, uint32(y)))
		aW = aV + ai<<(uint(aS)%32)
		aX = aU
		aY = ai
		f = aR
		g = aV
		h = b4
		n = aT
		i = aU
		goto s
	}
	m.StepsLeft = b
	return 0
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = 0
	K = base.B2i32(B != b6)
	goto v
w:
	if K != 0 {
		F = aj
		bb = K
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ak = base.B2i32(L != x)
	if ak != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
		b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
		N = L
		O = b9
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = base.B2i32(g != a1)
	if g != a1 {
		w = a2
		o = L
		p = ak
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	bk = a2
	bl = L
	al = ak
	U = k
	goto I
y:
	m.StepsLeft = b - 1
	cb = m.T0[O].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cc = m.G1
	if cc == a3 {
		ax = j
		ay = N
		az = O
		aA = y
		aB = k
		aC = B
		aD = C
		aE = D
		aF = f
		aG = g
		aH = h
		aI = n
		aJ = i
		aK = a3
		goto b
	}
	E = cb
	goto z
A:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ce = base.B2i32(i != a4)
	if i != a4 {
		w = j
		o = E
		p = ce
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	cf = base.B2i32(f != a5)
	if f != a5 {
		w = j
		o = E
		p = cf
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a6 = base.B2i32(E == 0)
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	a8 = base.B2i32(h != a7)
	if h != a7 {
		w = j
		o = a6
		p = a8
		q = k
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	}
	a9 = a6
	ba = a8
	goto B
D:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	P = base.B2i32(g != bc)
	if g != bc {
		R = j
		S = F
		G = P
		T = k
		goto c
	}
	if F != 0 {
		R = j
		S = F
		G = P
		T = k
		goto c
	}
	bd = j + 8
	Q = k + 1
	be = base.B2i32(f != Q)
	if f != Q {
		j = bd
		aZ = be
		a0 = P
		k = Q
		goto t
	}
	bf = bd
	bg = be
	bh = P
	bi = Q
	goto E
F:
	m.StepsLeft = b
	return 0
G:
	bj = ci
	goto H
J:
	am = 0
	bm = U + 2
	switch bm {
	case 0:
		w = am
		o = bm
		p = al
		q = U
		r = f
		s = g
		t = h
		u = n
		v = i
		goto a
	case 1:
		aw = am
		goto e
	default:
		av = am
		goto d
	}
L:
	z = bn
	goto M
N:
	m.StepsLeft = b - 1
	cm = Fn5773(m, l, B, x)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ax = z
		ay = an
		az = ao
		aA = y
		aB = ap
		aC = B
		aD = C
		aE = D
		aF = aq
		aG = ar
		aH = as
		aI = at
		aJ = au
		aK = 2
		goto b
	}
	bo = cm
	goto O
P:
	bp = bo + 2
	switch bp {
	case 0:
		w = z
		o = bp
		p = ao
		q = ap
		r = aq
		s = ar
		t = as
		u = at
		v = au
		goto a
	case 1:
		aw = z
		goto e
	default:
		av = z
		goto d
	}
Q:
	bq = av
	goto R
S:
	m.StepsLeft = b
	return aw
}
func Fn5773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, a4, a5, a6, a7, a8, b, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, f, l, w, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, bs, bt, bu int32
	var bv, bw, bx, by, ay, bz, az, aA, aB, aC, aD, aE, aF, aG, x, y int32
	var aH, F, G, H, I, J, aI, aJ, h, g, n, K, L, o, p, bA int32
	var bB, z, bC, bD, bE, bF, bG, q, N, r, bH, bI, aK, bJ, O, P int32
	var i, bK, aL, aM, bL, aN, bM, bN, bO, A, Q, B, j, k, bP, aO int32
	var bQ, bR, s, bS, aP, bT, bU, aQ, t, u, v, C, bV, bW, aR, aS int32
	var R, bX, S, T, U, V, W, bY, aT, X, aU, aV, aW, aX, aY, bZ int32
	var aZ, D, Y, Z, aa, ab, ac, b0, ad, ae, af, E, ag, ah, b1, a0 int32
	var a1, a2, a3, b2, b3, b4, b5, b6, b7, c, b8, b9, ca int32
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	f = l0
	l = l1
	w = l2
	ai = d
	aj = d
	ak = d
	al = d
	am = d
	an = d
	ao = d
	ap = d
	aq = d
	ar = d
	as = d
	at = d
	au = d
	av = d
	aw = d
	ax = d
f:
	bs = m.G1
	if bs == 2 {
		goto g
	}
	ay = d
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	aE = al
	aF = am
	aG = ao
	x = ap
	y = aq
	aH = ar
	F = as
	G = at
	H = au
	I = av
j:
	J = ai
	aI = aj
	aJ = ak
	h = aE
	g = aF
	n = an
	K = aG
	L = aH
	o = aw
	p = ax
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bA = m.G1
	if bA == 0 {
		goto l
	}
	N = aI
	r = aJ
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	O = J
	P = N
	i = K
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	A = O
	Q = P
	B = n
	j = o
	k = p
q:
	bP = m.G1
	aO = 0
	if base.B2i32(bP == aO)|base.B2i32(ay == aO) != 0 {
		goto r
	}
	s = B
s:
	bS = m.G1
	if bS != 0 {
		goto t
	}
	aP = -2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if k != bT {
		D = aP
		Y = g
		Z = s
		aa = i
		ab = j
		ac = k
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if j != bU {
		D = aP
		Y = g
		Z = s
		aa = i
		ab = j
		ac = k
		goto b
	}
	aQ = base.B2i32(s == 0)
u:
	t = s
	u = j
	v = k
	C = aQ
c:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	S = C
	T = t
	U = i
	V = u
	W = v
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	aT = S
	X = g
	aU = T
	aV = U
	aW = V
	aX = W
y:
	if X != 0 {
		goto z
	}
	aY = r
A:
	bZ = m.G1
	if bZ != 0 {
		goto B
	}
	aZ = aY
C:
	D = aZ
	Y = X
	Z = aU
	aa = aV
	ab = aW
	ac = aX
b:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	ad = D
	ae = Y
	af = Z
	E = aa
	ag = ab
	ah = ac
d:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 76
	a8 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = a9
	l = br
	w = ba
	ai = bb
	aj = bc
	ak = bd
	al = be
	am = bf
	an = bh
	ao = bg
	ap = bi
	aq = bj
	ar = bk
	as = bl
	at = bm
	au = bn
	av = bo
	aw = bp
	ax = bq
	goto f
F:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 76
	m.StepsLeft = e
	return 0
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ay = by
	goto h
i:
	az = -1
	aA = f + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aC = f + 20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = int32(int64(az<<(uint(aB)%32))^int64(az)) & l
	aF = aD
	aG = aB
	x = f + 12
	y = f + 16
	aH = l
	F = aA
	G = f + 2
	H = aC
	I = aD
	goto j
l:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(int64(g) + int64(int32(8)<<(uint(bB)%32)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch bC {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bG
a:
	N = base.B2i32(uint32(q) < 2)
	r = q
	goto m
I:
	bF = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bF
	goto a
H:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(z+h<<1))))
	q = bE
	goto a
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(z+h))))
	q = bD
	goto a
n:
	if N != 0 {
		S = J
		T = n
		U = K
		V = o
		W = p
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = I + r<<3
	bJ = *(*int32)(unsafe.Add(a, uint32(aK-16)))
	O = aK
	P = base.B2i32(bJ == l)
	i = bI
	goto o
p:
	aL = 0
	if P == aL {
		t = n
		u = o
		v = p
		C = aL
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O-12)))
	if w == aM {
		t = n
		u = o
		v = p
		C = 1
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = f + 3
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	A = aM
	Q = aN
	B = bO
	j = bL
	k = bM
	goto q
r:
	m.StepsLeft = e - 1
	bQ = m.T0[B].(func(*base.Module, int32, int32) int32)(m, w, A)
	a = m.M
	e = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto F
	}
	s = bQ
	goto s
t:
	aQ = A
	goto u
v:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if bW != i {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = base.B2i32(g != aR)
	R = (aS | C) & 1
	if R != 0 {
		aT = R
		X = aS
		aU = t
		aV = i
		aW = u
		aX = v
		goto y
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = R
	ae = aR
	af = t
	E = bX
	ag = u
	ah = v
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if r != 0 {
		ad = S
		ae = g
		af = T
		E = U
		ag = V
		ah = W
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	aY = -2
	goto A
B:
	aZ = aT
	goto C
D:
	m.StepsLeft = e
	return D
E:
	a0 = int32(uint32(L) >> 11)
	a1 = a0 + h*5 + 1
	a2 = -1
	a3 = int32(int64(a2<<(uint(E)%32)) ^ int64(a2))
	J = ad
	aI = a1
	aJ = a3
	h = a1 & a3
	g = ae
	n = af
	K = E
	L = a0
	o = ag
	p = ah
	goto k
}
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, h, cl, cm, cn, co, cp, cq, cr, cs, p int32
	var I, c, y, aU, ap, aV, aq, ct, cu, cv, cw, cx, cy, cz, q, cA int32
	var cB, aW, J, z, cC, cD, ar, aX, aY, aZ, as, f, A, K, d, cE int32
	var a0, r, cF, a1, at, cG, cH, cI, cJ, cK, s, cL, cM, cN, cO, cP int32
	var cQ, au, L, N, O, a2, a3, cR, cS, cT, cU, cV, cW, cX, av, cY int32
	var cZ, aw, a4, c0, c1, c2, P, Q, ax, c3, a5, a6, c4, c5, i, c6 int32
	var c7, a7, R, S, ay, c8, a8, a9, ba, c9, bb, bc, bd, be, da, bf int32
	var db, dc, bg, bh, bi, bj, dd, de, df, dg, dh, di, t, dj, dk, dl int32
	var bk, dm, j, dn, bl, do, dp, bm, bn, dq, T, U, dr, bo, V, ds int32
	var az, dt, du, dv, dw, dx, u, dy, dz, dA, dB, dC, dD, aA, W, X int32
	var Y, bp, bq, dE, dF, dG, dH, dI, dJ, dK, aB, dL, dM, aC, br, dN int32
	var dO, dP, Z, aa, aD, dQ, bs, bt, dR, dS, k, dT, dU, bu, ab, ac int32
	var aE, dV, bv, bw, bx, dW, by, bz, bA, bB, dX, bC, dY, dZ, bD, bE int32
	var bF, bG, d0, d1, d2, d3, d4, d5, v, d6, d7, d8, bH, bI, d9, w int32
	var ea, ad, eb, ae, ec, ed, ee, ef, eg, af, eh, ei, ej, ek, n, bJ int32
	var bK, bL, el, em, en, eo, ep, eq, er, ag, es, et, bM, eu, aF, g int32
	var ev, bN, ah, ew, bO, aG, ex, bP, ey, ez, ai, eA, eB, bQ, eC, aH int32
	var eD, bR, bS, eE, eF, eG, aI, aJ, aK, eH, eI, eJ, eK, eL, eM, aj int32
	var eN, eO, eP, bT, eQ, aL, eR, e, ak, al, eS, bU, eT, eU, eV, eW int32
	var eX, aM, eY, eZ, e0, o, am, bV, e1, e2, e3, e4, e5, e6, e7, aN int32
	var e8, e9, aO, bW, fa, fb, fc, an, B, fd, bX, fe, bY, ff, fg, aP int32
	var fh, aQ, bZ, fi, aR, fj, fk, b0, fl, b1, b2, b3, fm, fn, fo, fp int32
	var fq, fr, aS, fs, ft, fu, fv, fw, ao, fx, b4, fy, b5, fz, b6, b7 int32
	var fA, fB, b8, b9, fC, ca, cb, cc, cd, ce, fD, fE, aT, fF, fG, fH int32
	var C, D, E, F, G, H, fI, fJ, fK, fL, fM, fN, l, fO, fP, fQ int32
	var cf int64
	_ = fk
	x = 0
	cg = m.G1
	if cg == 2 {
		goto o
	}
	p = l0
	I = l1
	c = l2
	y = l3
	aU = x
	ap = x
	aV = x
	aq = x
p:
	ct = m.G1
	if ct == 2 {
		goto q
	}
	q = x
r:
	cA = m.G1
	if cA == 0 {
		goto s
	}
	J = aU
	z = aV
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	f = y
	A = J
	K = ap
	d = aq
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	r = K
x:
	cF = m.G1
	a1 = 0
	if base.B2i32(cF == a1)|base.B2i32(q == a1) != 0 {
		goto y
	}
	j = p
z:
	dn = m.G1
	if dn == 0 {
		goto A
	}
	T = j
	U = r
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	V = A
D:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	w = T
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	ad = V
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
	aL = U
J:
	eR = m.G1
	if eR == 0 {
		goto K
	}
L:
	e = w
	ak = ad
	al = aL
g:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
N:
	fw = m.G1
	if fw == 0 {
		goto O
	}
	ca = e
	cb = f
	cc = ak
	cd = al
	ce = d
P:
	fD = m.G1
	if fD == 0 {
		goto Q
	}
	aT = ca
R:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(q == 4) != 0 {
		goto S
	}
T:
	fH = m.G1
	if fH == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 32
	ck = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = cl
	I = cs
	c = cm
	y = cn
	aU = co
	ap = cp
	aV = cq
	aq = cr
	goto p
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = H
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = G
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 32
	m.StepsLeft = b
	return 0
q:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	q = cz
	goto r
s:
	cB = m.G0
	aW = cB - 16
	m.G0 = aW
	J = base.B2i32(c < 0)
	z = aW
	goto t
u:
	if J != 0 {
		ca = p
		cb = y
		cc = J
		cd = ap
		ce = aq
		goto P
	}
	if y == 0 {
		goto V
	}
	ar = y
W:
	aX = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	aY = aX + c + 16
	aZ = 24
	if uint32(aZ) < uint32(aY) {
		goto X
	}
	as = aZ
Y:
	f = ar
	A = as
	K = base.B2i32(base.B2i32(uint32(as) < 513) == 0)
	d = aX
	goto v
V:
	cD = *(*int32)(unsafe.Add(a, _consts[22]))
	ar = cD
	goto W
X:
	as = aY
	goto Y
w:
	if K != 0 {
		T = p
		U = K
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a0
	r = a0
	goto x
y:
	at = 0
	cG = m.G1
	if cG == 2 {
		goto Z
	}
	au = r
	L = p
	N = 5
	O = A
	a2 = at
	a3 = at
aa:
	cR = m.G1
	if cR == 2 {
		goto ab
	}
	av = at
ac:
	cY = m.G1
	if cY == 0 {
		goto ad
	}
	P = au
	Q = a2
	ax = a3
ae:
	c3 = m.G1
	a5 = 0
	if base.B2i32(c3 == a5)|base.B2i32(av == a5) != 0 {
		goto af
	}
	i = P
ag:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto ah
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if i&3 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R&31 != 26 {
		goto c
	}
	if R&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R & -131078
	a9 = R
	ba = a7
ai:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	bb = a9
	bc = ba
	bd = base.B2i32(c9&64 == 0)
aj:
	if bd != 0 {
		goto ak
	}
	be = 1
al:
	if be != 0 {
		goto am
	}
an:
	dc = m.G1
	if dc == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dm = m.G1
	if dm == 1 {
		C = p
		D = f
		E = A
		F = r
		G = d
		H = 0
		goto a
	}
	j = bk
	goto z
Z:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = cL
	L = cQ
	N = cM
	O = cN
	a2 = cO
	a3 = cP
	goto aa
i:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ax
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bk = 0
	goto h
ab:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	av = cX
	goto ac
ad:
	cZ = m.G0
	aw = cZ - 16
	m.G0 = aw
	a4 = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(au+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+a4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	P = c2
	Q = aw
	ax = aw + a4
	goto ae
af:
	a6 = 1
	m.StepsLeft = b - 1
	c4 = Fn2736(m, P, L, N, a6, O, ax)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a6 {
		bg = P
		bh = N
		bi = O
		bj = 0
		goto i
	}
	i = c4
	goto ag
ah:
	bb = N
	bc = O
	bd = L
	goto aj
c:
	S = int32(uint32(a7-12) >> 2)
	ay = 127
	c8 = base.B2i32(uint32(S) < uint32(ay))
	if uint32(S) < uint32(ay) {
		goto ap
	}
	a8 = ay
aq:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = a8<<19 | 1610612736
	a9 = c8
	ba = S
	goto ai
ap:
	a8 = S
	goto aq
ak:
	be = c6
	goto al
am:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(av == 1) != 0 {
		goto ar
	}
as:
	goto an
ar:
	m.StepsLeft = b - 1
	Fn2737(m, i)
	a = m.M
	b = m.StepsLeft
	bf = 1
	db = m.G1
	if db == bf {
		bg = i
		bh = bb
		bi = bc
		bj = bf
		goto i
	}
	goto as
ao:
	m.G0 = Q + 16
	bk = i
	goto h
A:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(j+16))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bl
	if c != 0 {
		e = j
		ak = A
		al = r
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if do == 1 {
		goto at
	}
	bn = 2097152
au:
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bn | dq&-3145729
	e = j
	ak = 2097152
	al = r
	goto g
at:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	if dp&1 != 0 {
		goto av
	}
	bm = 1048576
aw:
	bn = bm
	goto au
av:
	bm = 2097152
	goto aw
C:
	bo = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bo
	V = bo
	goto D
E:
	az = 0
	dt = m.G1
	if dt == 2 {
		goto ax
	}
	aA = V
	W = T
	X = 8197
	Y = 24
	bp = az
	bq = az
ay:
	dE = m.G1
	if dE == 2 {
		goto az
	}
	aB = az
aA:
	dL = m.G1
	if dL == 0 {
		goto aB
	}
	Z = aA
	aa = bp
	aD = bq
aC:
	dQ = m.G1
	bs = 0
	if base.B2i32(dQ == bs)|base.B2i32(aB == bs) != 0 {
		goto aD
	}
	k = Z
aE:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto aF
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if k&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab & -131078
	bw = ab
	bx = bu
aG:
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	by = bw
	bz = bx
	bA = base.B2i32(dW&64 == 0)
aH:
	if bA != 0 {
		goto aI
	}
	bB = 1
aJ:
	if bB != 0 {
		goto aK
	}
aL:
	dZ = m.G1
	if dZ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = 1
	d9 = m.G1
	if d9 == bI {
		C = T
		D = f
		E = V
		F = U
		G = d
		H = bI
		goto a
	}
	w = bH
	goto F
ax:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 24
	dx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = dy
	W = dD
	X = dz
	Y = dA
	bp = dB
	bq = dC
	goto ay
k:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bG
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aD
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	bH = 0
	goto j
az:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aB = dK
	goto aA
aB:
	dM = m.G0
	aC = dM - 16
	m.G0 = aC
	br = 12
	dN = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+br)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+328)))
	Z = dP
	aa = aC
	aD = aC + br
	goto aC
aD:
	bt = 1
	m.StepsLeft = b - 1
	dR = Fn2736(m, Z, W, X, bt, Y, aD)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bt {
		bD = Z
		bE = X
		bF = Y
		bG = 0
		goto k
	}
	k = dR
	goto aE
aF:
	by = X
	bz = Y
	bA = W
	goto aH
d:
	ac = int32(uint32(bu-12) >> 2)
	aE = 127
	dV = base.B2i32(uint32(ac) < uint32(aE))
	if uint32(ac) < uint32(aE) {
		goto aN
	}
	bv = aE
aO:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bv<<19 | 1610612736
	bw = dV
	bx = ac
	goto aG
aN:
	bv = ac
	goto aO
aI:
	bB = dT
	goto aJ
aK:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aB == 1) != 0 {
		goto aP
	}
aQ:
	goto aL
aP:
	m.StepsLeft = b - 1
	Fn2737(m, k)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dY = m.G1
	if dY == bC {
		bD = k
		bE = by
		bF = bz
		bG = bC
		goto k
	}
	goto aQ
aM:
	m.G0 = aa + 16
	bH = k
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = c
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 0
	ad = w + 16
	goto H
I:
	ae = 0
	ec = m.G1
	if ec == 2 {
		goto aR
	}
	n = c
	bJ = ae
	bK = ae
	bL = ae
aS:
	el = m.G1
	if el == 2 {
		goto aT
	}
	ag = ae
aU:
	es = m.G1
	if es == 0 {
		goto aV
	}
	aF = bJ
	g = bK
	cf = 0
aW:
	ev = m.G1
	if ev == 0 {
		goto aX
	}
	aG = bL
aY:
	ex = m.G1
	bP = 0
	if base.B2i32(ex == bP)|base.B2i32(ag == bP) != 0 {
		goto aZ
	}
a0:
	ez = m.G1
	if ez == 0 {
		goto a1
	}
	ai = aG
a2:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(ag == 1) != 0 {
		goto a3
	}
	aH = n
a4:
	eD = m.G1
	if eD == 0 {
		goto a5
	}
	bR = aH
	bS = ai
a6:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(ag == 2) != 0 {
		goto a7
	}
a8:
	eG = m.G1
	if eG == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		C = w
		D = f
		E = ad
		F = U
		G = d
		H = 2
		goto a
	}
	aL = bT
	goto J
aR:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	ei = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(af)+12))
	n = eh
	bJ = ek
	bK = ei
	bL = ej
	goto aS
e:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aK
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aF
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bT = 0
	goto l
aT:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	ag = er
	goto aU
aV:
	et = m.G0
	bM = et - 32
	m.G0 = bM
	eu = *(*int32)(unsafe.Add(a, _consts[8]))
	aF = eu
	g = bM
	cf = base.I64_extend_i32_u(n)
	goto aW
aX:
	bN = base.I32_wrap_i64(cf)
	ah = d + bN
	if uint32(bN) <= uint32(ah) {
		ai = ah
		goto a2
	}
	m.StepsLeft = b - 1
	ew = Fn2726(m)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		bR = n
		bS = ah
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(g+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	aG = ah
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2727(m, aF, 16870788, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aI = n
		aJ = aG
		aK = 0
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	eB = Fn2867(m, ai)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eC = m.G1
	if eC == bQ {
		aI = n
		aJ = ai
		aK = bQ
		goto e
	}
	aH = eB
	goto a4
a5:
	m.G0 = g + 32
	bT = aH
	goto l
a7:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aI = bR
		aJ = bS
		aK = 2
		goto e
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	goto L
M:
	bU = 0
	eT = m.G1
	if eT == 2 {
		goto ba
	}
	o = e
	am = f
	bV = bU
bb:
	e1 = m.G1
	if e1 == 2 {
		goto bc
	}
	aN = bU
bd:
	e8 = m.G1
	if e8 == 0 {
		goto be
	}
	an = am
	B = bV
bf:
	fd = m.G1
	if B != 0 {
		goto bg
	}
	bX = 1
bh:
	if bX != 0 {
		goto bi
	}
	aQ = B
bj:
	bZ = 1
	fi = m.G1
	if fi != 0 {
		goto bk
	}
	aR = an<<(uint(bZ)%32) | bZ
bl:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aN == 1) != 0 {
		goto bm
	}
f:
	fv = m.G1
	if fv == 1 {
		C = e
		D = f
		E = ak
		F = al
		G = d
		H = 3
		goto a
	}
	goto N
ba:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	o = eY
	am = e0
	bV = eZ
	goto bb
m:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = b3
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = b2
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 12
	goto f
bc:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aN = e7
	goto bd
be:
	if am == 0 {
		goto bn
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(am+68)))
	aO = e9 & 16777215
	if 126 < uint32(aO) {
		goto bo
	}
	bW = aO
bp:
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = fa&-532676609 | bW<<22
	goto f
bo:
	fb = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = fb | 532676608
	fc = *(*int32)(unsafe.Add(a, _consts[86]))
	an = aO
	B = fc
	goto bf
bn:
	bW = 0
	goto bp
bg:
	bX = fd
	goto bh
bi:
	fe = m.G1
	bY = 0
	if base.B2i32(fe == bY)|base.B2i32(aN == bY) != 0 {
		goto bq
	}
	aP = B
br:
	fh = m.G1
	if fh == 0 {
		goto bs
	}
bt:
	aQ = aP
	goto bj
bq:
	m.StepsLeft = b - 1
	ff = Fn6212(m, 16846499, 8)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		b1 = an
		b2 = B
		b3 = 0
		goto m
	}
	aP = ff
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[86])) = aP
	goto bt
bk:
	aR = an
	goto bl
bm:
	m.StepsLeft = b - 1
	fk = Fn6774(m, o, aQ, aR)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	fl = m.G1
	if fl == b0 {
		b1 = aR
		b2 = aQ
		b3 = b0
		goto m
	}
	goto f
O:
	ao = e + 16
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = fx & 8192
	if I != 0 {
		goto bu
	}
	if b4 != 0 {
		goto bv
	}
	b6 = ao
bw:
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, b6, int32(0), c)
b:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	b7 = e + 16
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fA&32 != 0 {
		goto bx
	}
	b8 = b7
by:
	b9 = b8 + c
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fC)
	if d < 2 {
		goto n
	}
	if d == 0 {
		goto n
	}
	base.MemoryFill(m, b9, int32(0), d)
n:
	m.G0 = z + 16
	m.StepsLeft = b
	return e
bu:
	if b4 != 0 {
		goto bz
	}
	b5 = ao
bA:
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, b5, I, c)
	goto b
bz:
	fy = *(*int32)(unsafe.Add(a, uint32(ao)))
	b5 = fy
	goto bA
bv:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	b6 = fz
	goto bw
bx:
	fB = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = fB
	goto by
Q:
	fE = *(*int32)(unsafe.Add(a, _consts[8]))
	aT = fE
	goto R
S:
	m.StepsLeft = b - 1
	Fn2269(m, aT, 16934604, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		C = aT
		D = cb
		E = cc
		F = cd
		G = ce
		H = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aI, aJ, aK, aL, aM, i, aN, aO, aP, aQ, aR, aS, aT, f, c int32
	var j, k, Z, aa, ab, aU, aV, aW, aX, aY, aZ, a0, L, a1, a2, ac int32
	var v, N, d, a3, O, a4, ad, A, p, a5, a6, ae, B, a7, af, ag int32
	var e, ah, ai, q, a8, g, a9, P, C, aj, ba, ak, bb, al, bc, D int32
	var am, E, bd, an, Q, R, ao, be, ap, bf, aq, bg, h, S, ar, as int32
	var T, U, l, n, bh, at, bi, bj, V, bk, w, bl, au, av, aw, x int32
	var F, G, r, bm, ax, s, W, X, H, bn, bo, ay, t, Y, I, bp int32
	var J, bq, br, az, bs, aA, bt, K, bu, aB, u, y, bv, aC, aD, aE int32
	var aF, aG, aH, bw, bx, by, bz, bA, bB, o, bC, bD, bE int32
	z = 0
	aI = m.G1
	if aI == 2 {
		goto k
	}
	f = l0
	c = l1
	j = l2
	k = l3
	Z = z
	aa = z
	ab = z
l:
	aU = m.G1
	if aU == 2 {
		goto m
	}
	L = z
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	v = Z
	N = aa
	d = ab
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	A = v
	p = N
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	B = A
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	ag = B
v:
	e = f
	ah = ag
	ai = p
	q = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	T = e
	U = ah
	l = ai
	n = q
y:
	bh = m.G1
	at = 0
	if base.B2i32(bh == at)|base.B2i32(L == at) != 0 {
		goto z
	}
	V = T
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	av = V
	aw = U
C:
	x = av
	F = aw
	G = l
	r = n
c:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	s = x
	W = F
	X = G
	H = r
d:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	ay = W
F:
	t = s
	Y = ay
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto H
	}
	J = I
I:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(L == 1) != 0 {
		goto J
	}
	aA = Y
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	aB = t
M:
	u = aB
	y = J
b:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = aN
	c = aT
	j = aO
	k = aP
	Z = aQ
	aa = aR
	ab = aS
	goto l
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aH
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aG
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	m.StepsLeft = b
	return 0
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	L = a0
	goto n
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(k+8)))
	v = ac
	N = base.B2i32(ac != 1)
	d = a2
	goto p
q:
	if N == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if v == O {
		goto P
	}
	A = base.B2i32(O != 1)
	p = O
	goto r
O:
	u = f + d
	y = d
	goto b
P:
	a4 = base.I32_div_s(c-f, v)
	if a4 < d {
		goto Q
	}
	ad = v*d + f
R:
	u = ad
	y = d
	goto b
Q:
	ad = c
	goto R
s:
	if A != 0 {
		s = f
		W = A
		X = p
		H = d
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	ae = a6 & 1
	if ae != 0 {
		s = f
		W = ae
		X = p
		H = d
		goto d
	}
	B = base.B2i32(uint32(c) <= uint32(f))
	goto t
u:
	if B != 0 {
		x = f
		F = B
		G = p
		r = d
		goto c
	}
	af = base.B2i32(d <= 0)
	if d <= 0 {
		x = f
		F = af
		G = p
		r = d
		goto c
	}
	ag = af
	goto v
x:
	g = e + q
	if uint32(c) < uint32(g) {
		goto S
	}
	if uint32(e) < uint32(g) {
		goto T
	}
U:
	if uint32(q) < 4 {
		R = e
		goto f
	}
	P = e & 3
	if P != 0 {
		goto V
	}
	D = e
W:
	am = g - 3
	if uint32(am) <= uint32(D) {
		R = D
		goto f
	}
	E = D
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	an = bd & -2139062144
	if an != 0 {
		goto Y
	}
	Q = E + 4
	if uint32(Q) < uint32(am) {
		E = Q
		goto X
	}
	R = Q
f:
	switch g - R - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto Z
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = b
	return g
S:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	m.StepsLeft = b
	return c
j:
	ar = e + q
	as = S ^ -1
	T = ar
	U = as
	l = S
	n = ar + as
	goto y
T:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if a9 < 0 {
		S = e
		goto j
	}
	goto U
a:
	if h != 0 {
		S = h
		goto j
	}
	goto i
V:
	C = e - P + 4
	switch P - 2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	aj = C - 3
	ba = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if ba < 0 {
		h = aj
		goto a
	}
aa:
	ak = C - 2
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if bb < 0 {
		h = ak
		goto a
	}
ab:
	al = C - 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if bc < 0 {
		h = al
		goto a
	}
	D = C
	goto W
Y:
	h = int32(uint32(base.I32_ctz(an))>>3) + E
	goto a
g:
	aq = g - 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if 0 <= bg {
		goto i
	}
	h = aq
	goto a
h:
	ap = g - 2
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bf < 0 {
		h = ap
		goto a
	}
	goto g
Z:
	ao = g - 3
	be = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if be < 0 {
		h = ao
		goto a
	}
	goto h
z:
	m.StepsLeft = b - 1
	bi = Fn1883(m, l, c, k)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		aD = T
		aE = U
		aF = l
		aG = n
		aH = 0
		goto e
	}
	V = bi
	goto A
B:
	w = V + l
	bl = base.B2i32(uint32(c) <= uint32(w))
	if uint32(c) <= uint32(w) {
		x = w
		F = bl
		G = l
		r = n
		goto c
	}
	au = base.B2i32(0 < n)
	if 0 < n {
		e = w
		ah = au
		ai = l
		q = n
		goto w
	}
	av = w
	aw = au
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if r != 0 {
		goto ac
	}
	ax = x
ad:
	m.StepsLeft = b
	return ax
ac:
	ax = c
	goto ad
E:
	bo = base.B2i32(uint32(c) <= uint32(s))
	if uint32(c) <= uint32(s) {
		u = s
		y = H
		goto b
	}
	ay = bo
	goto F
H:
	if I != 0 {
		J = I - 1
		goto I
	}
	u = t
	y = -1
	goto b
J:
	m.StepsLeft = b - 1
	br = Fn1883(m, t, c, k)
	a = m.M
	b = m.StepsLeft
	az = 1
	bs = m.G1
	if bs == az {
		aD = t
		aE = Y
		aF = X
		aG = J
		aH = az
		goto e
	}
	aA = br
	goto K
L:
	K = t + aA
	bu = base.B2i32(uint32(K) < uint32(c))
	if uint32(K) < uint32(c) {
		t = K
		Y = bu
		I = J
		goto G
	}
	aB = K
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if uint32(c) < uint32(u) {
		goto ae
	}
	aC = u
af:
	m.StepsLeft = b
	return aC
ae:
	aC = c
	goto af
}
func Fn6191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, bv, bw, bx, by, bz, e, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, u, z, ac, at, au, av, aw, ax, ay, az, aA, aB, bM int32
	var bN, bO, bP, bQ, bR, bS, ad, bT, aC, aD, aE, bU, L, bV, aF, aG int32
	var aH, aI, aJ, ae, af, ag, aK, aL, aM, j, A, N, ah, bW, bX, bY int32
	var aN, aO, bZ, b0, aP, aQ, c, O, b, b1, b2, P, b3, q, b4, b5 int32
	var b6, aR, aS, b7, ai, v, g, b8, b9, aT, aU, ca, aV, Q, aW, aX int32
	var aj, k, cb, aY, cc, cd, R, ce, cf, aZ, cg, ch, w, a0, ci, cj int32
	var B, ak, al, am, a1, ck, cl, a2, an, a3, S, T, a4, cm, a5, U int32
	var a6, a7, a8, a9, r, s, t, cn, V, co, cp, cq, cr, cs, C, ct int32
	var cu, cv, cw, cx, y, W, ba, bb, bc, cy, cz, cA, cB, cC, cD, cE int32
	var ao, cF, cG, x, bd, D, X, Y, cH, be, cI, cJ, E, cK, ap, cL int32
	var aq, Z, cM, cN, bf, aa, bg, cO, ar, cP, cQ, as, cR, bh, bi, bj int32
	var cS, bk, bl, bm, cT, cU, cV, cW, cX, cY, F, cZ, c0, c1, bn, bo int32
	var c2, ab, c3, bp, l, n, o, p, i, c4, G, H, I, J, K, c5 int32
	var bq, c6, br, bs, bt, bu, c7, c8, c9, da, db, dc, f, dd, de, df int32
	h = 0
	bv = m.G1
	if bv == 2 {
		goto i
	}
	u = l0
	z = l1
	ac = l2
	at = h
	au = h
	av = h
	aw = h
	ax = h
	ay = h
	az = h
	aA = h
	aB = h
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	ad = h
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	aG = ac
	aH = au
	aI = aw
	aJ = ay
	ae = az
	af = aA
	ag = aB
n:
	aK = aG
	aL = at
	aM = aH
	j = av
	A = aI
	N = ax
	ah = aJ
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bW = m.G1
	if bW == 0 {
		goto p
	}
	c = aK
	O = aL
	b = aM
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	P = O
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	ai = P
	v = j
	g = N
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	aj = ai
	k = v
w:
	cb = m.G1
	aY = 0
	if base.B2i32(cb == aY)|base.B2i32(ad == aY) != 0 {
		goto x
	}
	R = aj
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	T = R
	a4 = k
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	a7 = T
	a8 = a4
	a9 = g
C:
	r = a7
	s = a8
	t = a9
b:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ad == 1) != 0 {
		goto D
	}
	ab = c
E:
	c3 = m.G1
	if c3 == 0 {
		goto F
	}
	bp = t
G:
	l = ab
	n = r
	o = b
	p = s
	i = bp
a:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	G = l
	H = n
	I = o
	J = p
	K = i
c:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
e:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 48
	bz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = bA
	z = bL
	ac = bB
	at = bC
	au = bD
	av = bE
	aw = bF
	ax = bG
	ay = bH
	az = bJ
	aA = bI
	aB = bK
	goto j
f:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bu
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ag
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 48
	m.StepsLeft = d
	return 0
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ad = bS
	goto l
m:
	if ac != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = 0
	aE = base.B2i32(aC&1040384 == aD)
	if aE == aD {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u+16)))
	L = bU
L:
	bV = base.B2i32(L <= 0)
	if L <= 0 {
		goto e
	}
	aF = 16
	aG = bV
	aH = aE
	aI = 0
	aJ = L
	ae = u + aF
	af = z + aF
	ag = u + 20
	goto n
K:
	L = int32(uint32(aC)>>13) & 127
	goto L
p:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(u)+1)))
	if bX&4064 != 0 {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	aN = bY
N:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+A)))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+1)))
	if bZ&4064 != 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aP = b0
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+A)))
	c = aO
	O = base.B2i32(aO == aQ)
	b = aQ
	goto q
M:
	aN = ae
	goto N
O:
	aP = af
	goto P
r:
	if O != 0 {
		G = c
		H = O
		I = b
		J = j
		K = N
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	P = b2 & 32
	goto s
t:
	if P != 0 {
		r = P
		s = j
		t = N
		goto b
	}
	q = 0
	b4 = base.B2i32(c == q)
	if c == q {
		l = c
		n = b4
		o = b
		p = j
		i = q
		goto a
	}
	if c&3 == 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(c+4)))
		b7 = *(*int32)(unsafe.Add(a, _consts[5]))
		ai = aS
		v = base.B2i32(aS != b7)
		g = q
		goto u
	}
	b5 = base.B2i32(c&1 == 0)
	if c&1 == 0 {
		l = c
		n = b5
		o = b
		p = j
		i = q
		goto a
	}
	b6 = base.B2i32(b == 0)
	if b == 0 {
		l = c
		n = b6
		o = b
		p = j
		i = q
		goto a
	}
	aR = base.B2i32(b&3 == 0)
	if b&3 == 0 {
		r = aR
		s = j
		t = q
		goto b
	}
	l = c
	n = aR
	o = b
	p = j
	i = q
	goto a
v:
	if v != 0 {
		T = ai
		a4 = v
		goto A
	}
	b9 = base.B2i32(b == 0)
	if b == 0 {
		r = b9
		s = v
		t = g
		goto b
	}
	aT = b & 3
	if aT != 0 {
		r = aT
		s = v
		t = g
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = base.B2i32(aU&31 != 5)
	if aU&31 != 5 {
		r = ca
		s = v
		t = g
		goto b
	}
	aV = 12
	Q = *(*int32)(unsafe.Add(a, uint32(c+aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+aV)))
	aX = base.B2i32(Q != aW)
	if Q != aW {
		l = c
		n = aX
		o = b
		p = Q
		i = g
		goto a
	}
	aj = aX
	k = Q
	goto w
x:
	m.StepsLeft = d - 1
	cc = Fn5913(m, c, b)
	a = m.M
	d = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		br = aj
		bs = k
		bt = g
		bu = 0
		goto f
	}
	R = cc
	goto y
z:
	cf = base.B2i32(R == 0)
	if R == 0 {
		l = c
		n = cf
		o = b
		p = k
		i = g
		goto a
	}
	aZ = c + 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cg&32 != 0 {
		goto Q
	}
	w = aZ
R:
	a0 = b + 16
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ci&32 != 0 {
		goto S
	}
	B = a0
T:
	ak = base.B2i32(B == w)
	if B == w {
		G = B
		H = w
		I = ak
		J = k
		K = g
		goto c
	}
	if k != 0 {
		goto U
	}
V:
	S = 0
W:
	if S != 0 {
		l = S
		n = w
		o = ak
		p = k
		i = g
		goto a
	}
	G = S
	H = w
	I = ak
	J = k
	K = g
	goto c
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	w = ch
	goto R
S:
	cj = *(*int32)(unsafe.Add(a, uint32(a0)))
	B = cj
	goto T
U:
	al = w
	am = B
	a1 = k
X:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a2 = ck - cl
	if a2 != 0 {
		S = a2
		goto W
	}
	an = 1
	a3 = a1 - an
	if a3 != 0 {
		al = al + an
		am = am + an
		a1 = a3
		goto X
	}
	goto V
B:
	a5 = 0
	U = *(*int32)(unsafe.Add(a, _consts[88]))
	a6 = base.B2i32(U == T)
	if U == T {
		l = c
		n = a6
		o = b
		p = U
		i = a5
		goto a
	}
	a7 = a6
	a8 = U
	a9 = a5
	goto C
D:
	V = 0
	co = m.G1
	if co == 2 {
		goto Y
	}
	y = c
	W = b
	ba = V
	bb = V
	bc = V
Z:
	cy = m.G1
	if cy == 2 {
		goto aa
	}
	ao = V
ab:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	D = ba
	X = bb
	Y = bc
ad:
	cH = m.G1
	be = 0
	if base.B2i32(cH == be)|base.B2i32(ao == be) != 0 {
		goto ae
	}
	E = X
af:
	cK = m.G1
	if cK != 0 {
		goto ag
	}
	ap = base.B2i32(E == 0)
ah:
	cL = m.G1
	if cL == 0 {
		goto ai
	}
	bg = E
aj:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(ao == 1) != 0 {
		goto ak
	}
	as = y
al:
	cR = m.G1
	if cR != 0 {
		goto am
	}
	if as&-3 != 0 {
		goto an
	}
	bh = 0
ao:
	bi = bh
ap:
	bj = bi
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bo = 1
	c2 = m.G1
	if c2 == bo {
		br = r
		bs = s
		bt = t
		bu = bo
		goto f
	}
	ab = bn
	goto E
Y:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	cu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	y = ct
	W = cx
	ba = cu
	bb = cv
	bc = cw
	goto Z
h:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bm
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = y
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bl
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	bn = 0
	goto g
aa:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ao = cE
	goto ab
ac:
	cG = m.G0
	x = cG - 32
	m.G0 = x
	bd = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 303130
	D = x
	X = bd
	Y = x + 8
	goto ad
ae:
	m.StepsLeft = d - 1
	cI = Fn6898(m, X, y, 140, Y)
	a = m.M
	d = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		bk = X
		bl = Y
		bm = 0
		goto h
	}
	E = cI
	goto af
ag:
	ap = Y
	goto ah
ai:
	if ap != 0 {
		aa = E
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if aq == 0 {
		aa = aq
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cM&15 != 1 {
		aa = Z
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if cN != 2658 {
		aa = Z
		goto d
	}
	if y == W {
		goto as
	}
	bf = 0
at:
	bj = bf
	goto aq
d:
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	bg = aa
	goto aj
as:
	bf = 6
	goto at
ak:
	ar = 1
	m.StepsLeft = d - 1
	cP = Fn6899(m, y, 140, ar, D)
	a = m.M
	d = m.StepsLeft
	cQ = m.G1
	if cQ == ar {
		bk = bg
		bl = ap
		bm = ar
		goto h
	}
	as = cP
	goto al
am:
	bi = as
	goto ap
an:
	bh = 6
	goto ao
ar:
	m.G0 = D + 32
	bn = bj
	goto g
F:
	if ab != 0 {
		G = ab
		H = r
		I = b
		J = s
		K = t
		goto c
	}
	bp = 0
	goto G
H:
	m.StepsLeft = d
	return i
I:
	bq = ah - 1
	if bq != 0 {
		aK = G
		aL = H
		aM = I
		j = J
		A = A + 4
		N = K
		ah = bq
		goto o
	}
	goto e
J:
	m.StepsLeft = d
	return 6
}
func Fn6192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bx, by, bz, bA, bB, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, j, u, V, as, at, au, av, aw, ax, ay, az, aA, bO int32
	var bP, bQ, bR, bS, bT, bU, W, bV, D, bW, aB, aC, aD, bX, E, bY int32
	var aE, aF, aG, aH, aI, X, Y, Z, aJ, aK, aL, F, v, w, aa, bZ int32
	var b0, b1, aM, aN, b2, b3, aO, aP, d, G, c, b4, b5, H, b6, k int32
	var b7, aQ, b8, i, ab, l, b9, ca, aR, aS, cb, aT, ac, aU, cc, n int32
	var ad, cd, aV, ce, cf, I, cg, aW, aX, ch, ci, s, aY, cj, ck, x int32
	var aZ, ae, af, a0, cl, cm, a1, ag, a2, a3, a4, J, a5, cn, a6, ah int32
	var co, a7, a8, a9, o, p, q, cp, K, cq, cr, cs, ct, cu, y, cv int32
	var cw, cx, cy, cz, t, L, ba, bb, bc, cA, cB, cC, cD, cE, cF, cG int32
	var ai, cH, cI, r, bd, z, N, O, cJ, be, cK, cL, A, cM, aj, cN int32
	var ak, P, cO, cP, bf, Q, bg, cQ, al, cR, cS, am, cT, bh, bi, bj int32
	var cU, bk, bl, bm, cV, cW, cX, cY, cZ, c0, B, c1, c2, c3, bn, bo int32
	var c4, bp, an, ao, ap, aq, ar, c5, bq, R, C, S, T, U, c6, br int32
	var c7, bs, h, c8, bt, bu, bv, bw, c9, da, db, dc, dd, de, f, df int32
	var dg, dh int32
	g = 0
	bx = m.G1
	if bx == 2 {
		goto h
	}
	j = l0
	u = l1
	V = l2
	as = g
	at = g
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	W = g
k:
	bV = m.G1
	if bV != 0 {
		goto l
	}
	D = 6
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	aF = V
	aG = at
	aH = aw
	aI = ax
	X = ay
	Y = az
	Z = aA
o:
	aJ = aF
	aK = D
	aL = aG
	F = au
	v = av
	w = aH
	aa = aI
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	d = aJ
	G = aK
	c = aL
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	H = G
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	i = H
	ab = F
	l = v
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	n = ab
	ad = l
x:
	cd = m.G1
	aV = 0
	if base.B2i32(cd == aV)|base.B2i32(W == aV) != 0 {
		goto y
	}
	I = ad
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	J = n
	a5 = I
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	a7 = i
	a8 = J
	a9 = a5
D:
	o = a7
	p = a8
	q = a9
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(W == 1) != 0 {
		goto E
	}
	bp = d
F:
	an = o
	ao = c
	ap = p
	aq = q
	ar = bp
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	R = ar
	C = an
	S = ao
	T = ap
	U = aq
d:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
J:
	c7 = m.G1
	if c7 != 0 {
		goto K
	}
	bs = 6
L:
	h = bs
a:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 48
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bC
	u = bN
	V = bD
	as = bE
	at = bF
	au = bG
	av = bH
	aw = bI
	ax = bJ
	ay = bL
	az = bK
	aA = bM
	goto i
e:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bw
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Z
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 48
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	W = bU
	goto k
l:
	D = as
	goto m
n:
	if V != 0 {
		h = D
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = 0
	aD = base.B2i32(aB&1040384 == aC)
	if aD == aC {
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j+16)))
	E = bX
O:
	bY = base.B2i32(E <= 0)
	if E <= 0 {
		h = D
		goto a
	}
	aE = 16
	aF = bY
	aG = aD
	aH = 0
	aI = E
	X = j + aE
	Y = u + aE
	Z = j + 20
	goto o
N:
	E = int32(uint32(aB)>>13) & 127
	goto O
q:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if b0&4064 != 0 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = b1
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(aM+w)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+1)))
	if b2&4064 != 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aO = b3
S:
	aP = *(*int32)(unsafe.Add(a, uint32(aO+w)))
	d = aN
	G = base.B2i32(aN == aP)
	c = aP
	goto r
P:
	aM = X
	goto Q
R:
	aO = Y
	goto S
s:
	if G != 0 {
		R = d
		C = G
		S = c
		T = F
		U = v
		goto d
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	H = b5 & 32
	goto t
u:
	if H != 0 {
		o = H
		p = F
		q = v
		goto b
	}
	k = 0
	if d == k {
		h = k
		goto a
	}
	if d&3 == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
		b8 = *(*int32)(unsafe.Add(a, _consts[5]))
		i = k
		ab = aQ
		l = base.B2i32(aQ != b8)
		goto v
	}
	if d&1 == 0 {
		h = k
		goto a
	}
	if c == 0 {
		h = k
		goto a
	}
	b7 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		o = k
		p = b7
		q = v
		goto b
	}
	h = k
	goto a
w:
	if l != 0 {
		J = ab
		a5 = l
		goto B
	}
	ca = base.B2i32(c == 0)
	if c == 0 {
		o = i
		p = ca
		q = l
		goto b
	}
	aR = c & 3
	if aR != 0 {
		o = i
		p = aR
		q = l
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(aS&31 != 5)
	if aS&31 != 5 {
		o = i
		p = cb
		q = l
		goto b
	}
	aT = 12
	ac = *(*int32)(unsafe.Add(a, uint32(d+aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c+aT)))
	cc = base.B2i32(ac != aU)
	if ac != aU {
		h = i
		goto a
	}
	n = ac
	ad = cc
	goto x
y:
	m.StepsLeft = b - 1
	ce = Fn5913(m, d, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		bt = i
		bu = n
		bv = ad
		bw = 0
		goto e
	}
	I = ce
	goto z
A:
	aW = base.B2i32(I == 0)
	if I == 0 {
		h = i
		goto a
	}
	aX = d + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ch&32 != 0 {
		goto T
	}
	s = aX
U:
	aY = c + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cj&32 != 0 {
		goto V
	}
	x = aY
W:
	aZ = base.B2i32(x == s)
	if x == s {
		R = x
		C = s
		S = aZ
		T = n
		U = aW
		goto d
	}
	if n != 0 {
		goto X
	}
Y:
	a3 = 0
Z:
	if a3 != 0 {
		goto aa
	}
	a4 = 6
ab:
	an = s
	ao = aZ
	ap = n
	aq = aW
	ar = a4
	goto G
T:
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	s = ci
	goto U
V:
	ck = *(*int32)(unsafe.Add(a, uint32(aY)))
	x = ck
	goto W
X:
	ae = s
	af = x
	a0 = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a1 = cl - cm
	if a1 != 0 {
		a3 = a1
		goto Z
	}
	ag = 1
	a2 = a0 - ag
	if a2 != 0 {
		ae = ae + ag
		af = af + ag
		a0 = a2
		goto ac
	}
	goto Y
aa:
	a4 = 0
	goto ab
C:
	a6 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[88]))
	co = base.B2i32(ah == J)
	if ah == J {
		h = a6
		goto a
	}
	a7 = a6
	a8 = co
	a9 = ah
	goto D
E:
	K = 0
	cq = m.G1
	if cq == 2 {
		goto ad
	}
	t = d
	L = c
	ba = K
	bb = K
	bc = K
ae:
	cA = m.G1
	if cA == 2 {
		goto af
	}
	ai = K
ag:
	cH = m.G1
	if cH == 0 {
		goto ah
	}
	z = ba
	N = bb
	O = bc
ai:
	cJ = m.G1
	be = 0
	if base.B2i32(cJ == be)|base.B2i32(ai == be) != 0 {
		goto aj
	}
	A = N
ak:
	cM = m.G1
	if cM != 0 {
		goto al
	}
	aj = base.B2i32(A == 0)
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	bg = A
ao:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ai == 1) != 0 {
		goto ap
	}
	am = t
aq:
	cT = m.G1
	if cT != 0 {
		goto ar
	}
	if am&-3 != 0 {
		goto as
	}
	bh = 0
at:
	bi = bh
au:
	bj = bi
av:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bo = 1
	c4 = m.G1
	if c4 == bo {
		bt = o
		bu = p
		bv = q
		bw = bo
		goto e
	}
	bp = bn
	goto F
ad:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = cv
	L = cz
	ba = cw
	bb = cx
	bc = cy
	goto ae
g:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bm
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bl
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	bn = 0
	goto f
af:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ai = cG
	goto ag
ah:
	cI = m.G0
	r = cI - 32
	m.G0 = r
	bd = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 156
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 303130
	z = r
	N = bd
	O = r + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	cK = Fn6898(m, N, t, 156, O)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		bk = N
		bl = O
		bm = 0
		goto g
	}
	A = cK
	goto ak
al:
	aj = O
	goto am
an:
	if aj != 0 {
		Q = A
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ak == 0 {
		Q = ak
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cO&15 != 1 {
		Q = P
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if cP != 2658 {
		Q = P
		goto c
	}
	if t == L {
		goto ax
	}
	bf = 0
ay:
	bj = bf
	goto av
c:
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	bg = Q
	goto ao
ax:
	bf = 6
	goto ay
ap:
	al = 1
	m.StepsLeft = b - 1
	cR = Fn6899(m, t, 156, al, z)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == al {
		bk = bg
		bl = aj
		bm = al
		goto g
	}
	am = cR
	goto aq
ar:
	bi = am
	goto au
as:
	bh = 6
	goto at
aw:
	m.G0 = z + 32
	bn = bj
	goto f
H:
	bq = ar & -3
	if bq != 0 {
		R = bq
		C = an
		S = ao
		T = ap
		U = aq
		goto d
	}
	m.StepsLeft = b
	return 0
I:
	br = aa - 1
	if br != 0 {
		aJ = R
		aK = C
		aL = S
		F = T
		v = U
		w = w + 4
		aa = br
		goto p
	}
	goto J
K:
	bs = C
	goto L
M:
	m.StepsLeft = b
	return h
}
func Fn6218(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, d, h, p, e, i, j, q, r, f, s, t, g, k, u int32
	var v, l, c, w, n int32
	b = 0
	o = m.G0
	d = o - 16
	if base.B2i32(l0&1 == b)&base.B2i32(175 <= uint32(l0)) == b {
		goto b
	}
	h = int32(uint32(l0) >> 4)
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(h) < uint32(p) {
		goto c
	}
	n = b
d:
	return n
b:
	return l0<<8 | 14
c:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	i = int32(uint32(l0) >> 13)
	j = e + 20
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if q&1 == 0 {
		goto e
	}
	f = j
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(s) <= uint32(i) {
		c = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = *(*int32)(unsafe.Add(a, uint32(t+i<<2)))
	if g == 0 {
		c = b
		goto a
	}
	k = g + 20
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if u&1 != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	l = v
h:
	c = l + h&511<<3 + 8
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	if c == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	f = r
	goto f
g:
	l = k
	goto h
i:
	return 0
}
func Fn6348(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY, c, aj, ak int32
	var f, al, N, aZ, a0, a1, a2, a3, a4, a5, h, a6, a7, am, an, ao int32
	var C, d, i, a8, D, ap, aq, E, n, a9, e, ba, ar, as, bb, at int32
	var au, O, F, j, o, bc, G, P, Q, bd, av, be, bf, aw, bg, ax int32
	var bh, g, ay, az, H, x, aA, aB, R, aC, aD, aE, S, I, T, U int32
	var bi, aF, bj, aG, aH, aI, aJ, aK, bk, aL, V, W, X, Y, bl, bm int32
	var J, bn, bo, bp, Z, K, aa, ab, ac, bq, br, bs, bt, y, z, p int32
	var A, B, bu, bv, bw, ad, ae, L, af, ag, bx, by, ah, ai, bz, bA int32
	var bB, q, r, s, t, u, v, bC, bD, bE, bF, bG, bH, w, bI, bJ int32
	var bK int32
	var bL, bM, aM, aN int64
	k = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	c = l0
	aj = k
	ak = k
	f = k
	al = k
	N = k
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	h = k
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	C = aj
	d = ak
	i = al
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	E = C
	n = N
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	O = E
	F = d
	j = f
	o = n
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	Q = O
p:
	bd = m.G1
	av = 0
	if base.B2i32(bd == av)|base.B2i32(h == av) != 0 {
		goto q
	}
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	aw = Q
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	S = c
	I = aw
	T = F
	U = o
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aG = S
	aH = I
	aI = T
	aJ = j
	aK = U
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	aL = aG
	V = aH
	W = aI
	X = aJ
	Y = aK
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	J = aL
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	Z = J
	K = V
	aa = W
	ab = X
	ac = Y
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	y = Z
	z = K
	p = aa
	A = ab
	B = ac
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	ad = y
	ae = z
	L = p
	af = A
	ag = B
c:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	ah = ad
	ai = ae
Q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	m.StepsLeft = b
	return
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c = aT
	aj = aU
	ak = aV
	f = aY
	al = aW
	N = aX
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 24
	m.StepsLeft = b
	return
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	h = a5
	goto h
i:
	a7 = m.G0
	am = a7 - 32
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = 8
	bL = *(*int64)(unsafe.Add(a, uint32(an+ao)))
	bM = *(*int64)(unsafe.Add(a, uint32(c+ao)))
	C = base.B2i32(bL != bM)
	d = an
	i = am
	goto j
k:
	if C != 0 {
		aL = c
		V = C
		W = d
		X = f
		Y = N
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = base.B2i32(D <= 0)
	if D <= 0 {
		Z = c
		K = D
		aa = d
		ab = f
		ac = ap
		goto G
	}
	aq = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	E = aq
	n = ap
	goto l
m:
	if E != 0 {
		aG = c
		aH = E
		aI = d
		aJ = f
		aK = n
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ba = base.B2i32(e == 0)
	if e == 0 {
		y = c
		z = ba
		p = e
		A = f
		B = n
		goto b
	}
	ar = e & 3
	if ar != 0 {
		y = c
		z = ar
		p = e
		A = f
		B = n
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = base.B2i32(as&31 != 12)
	if as&31 != 12 {
		y = c
		z = bb
		p = e
		A = f
		B = n
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+16)))
	au = at & -2
	O = au
	F = e
	j = au
	o = at
	goto n
o:
	G = O
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 18005248 {
		aw = G
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if P != 0 {
		G = P
		goto U
	}
	Q = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn2295(m, j, 18005248)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		q = c
		r = Q
		s = F
		t = j
		u = o
		v = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = F + 20
	if o&1 == 0 {
		goto V
	}
	g = ax
W:
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	if aM == 0 {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	aN = *(*int64)(unsafe.Add(a, uint32(ay+32)))
	if aN == 0 {
		goto d
	}
	if aM == aN {
		goto d
	}
	ad = az
	ae = g
	L = 16819821
	af = j
	ag = o
	goto c
V:
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = bh
	goto W
X:
	ad = c
	ae = g
	L = 16879559
	af = j
	ag = o
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	H = az + 208
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(H)))
	if x == 0 {
		goto Z
	}
	if g != x {
		H = x + 12
		goto Y
	}
Z:
	aA = 0
	aB = base.B2i32(x == aA)
	if aB == aA {
		goto aa
	}
	aD = aB
	aE = x
ab:
	S = aD
	I = g
	T = aE
	U = H
	goto v
aa:
	R = g + 12
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	aD = aC
	aE = R
	goto ab
w:
	m.StepsLeft = b - 1
	Fn6301(m, I)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bj = m.G1
	if bj == aF {
		q = S
		r = I
		s = T
		t = j
		u = U
		v = aF
		goto a
	}
	goto x
z:
	m.G0 = i + 32
	m.StepsLeft = b
	return
B:
	bm = *(*int32)(unsafe.Add(a, _consts[89]))
	J = bm
	goto C
D:
	m.StepsLeft = b - 1
	Fn2269(m, J, 16818081, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = J
		r = V
		s = W
		t = X
		u = Y
		v = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	goto I
J:
	m.StepsLeft = b - 1
	Fn2289(m, 16881984, i)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		q = Z
		r = K
		s = aa
		t = ab
		u = ac
		v = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn2296(m, p, 16781987)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		q = y
		r = z
		s = p
		t = A
		u = B
		v = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	by = *(*int32)(unsafe.Add(a, _consts[89]))
	ah = by
	ai = i + 16
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2269(m, ah, 16809877, ai)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = ah
		r = ai
		s = L
		t = af
		u = ag
		v = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, v, aU, aV, aW, aX, aY, d, i, j, af int32
	var ag, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, F, G, ah, g, c int32
	var H, ai, a8, a9, ba, bb, aj, ak, bc, al, am, bd, be, I, an, z int32
	var k, w, bf, ao, J, bg, bh, bi, bj, bk, l, bl, bm, bn, bo, bp int32
	var bq, K, L, N, A, ap, aq, br, bs, bt, bu, bv, bw, bx, ar, by int32
	var bz, O, as, P, Q, bA, at, bB, bC, au, bD, bE, bF, bG, bH, bI int32
	var bJ, n, bK, bL, bM, av, bN, x, bO, R, o, S, bP, bQ, aw, B int32
	var e, bR, h, bS, ax, T, bT, ay, bU, bV, az, bW, bX, aA, aB, aC int32
	var U, V, bY, bZ, b0, b1, b2, b3, b4, b5, W, b6, b7, b8, b9, ca int32
	var cb, cc, cd, aD, ce, cf, cg, ch, ci, cj, ck, aE, cl, cm, cn, co int32
	var cp, cq, cr, C, X, cs, ct, aF, aG, aH, aI, Y, cu, aJ, Z, aa int32
	var ab, cv, cw, D, cx, cy, cz, aK, ac, ad, ae, cA, cB, E, cC, cD int32
	var cE, aL, aM, aN, aO, cF, cG, cH, p, q, r, s, t, cI, cJ, cK int32
	var cL, cM, cN, y, cO, cP, cQ int32
	u = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	d = l0
	i = l1
	j = l2
	af = u
	ag = u
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	f = u
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	g = af
	c = ag
	H = u
	ai = u
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	ak = H
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	z = i
	k = j
	w = g
o:
	bf = m.G1
	ao = 0
	if base.B2i32(bf == ao)|base.B2i32(f == ao) != 0 {
		goto p
	}
	x = z
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
	R = x
	o = k
	S = w
b:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	B = R
	e = S
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	h = B
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	T = d
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	az = T
B:
	bW = m.G1
	if bW == 0 {
		goto C
	}
	V = az
D:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	C = V
	X = h
c:
	cs = m.G1
	if cs != 0 {
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aF = ct
I:
	aG = X
	aH = o
	aI = e
	Y = aF
J:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	aJ = Y
	Z = aG
	aa = aH
	ab = aI
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	D = aJ
N:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	cz = m.G1
	if cz == 0 {
		goto Q
	}
	aK = D
	ac = Z
	ad = aa
	ae = ab
R:
	cA = m.G1
	if cA == 0 {
		goto S
	}
	E = aK
T:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	cE = m.G1
	if cE == 0 {
		goto W
	}
	aL = E
	aM = ac
	aN = ad
	aO = ae
X:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	cH = m.G1
	if cH == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = aU
	i = aV
	j = aW
	af = aY
	ag = aX
	goto g
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = t
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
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
	f = a5
	goto i
j:
	a7 = m.G0
	F = a7 - 32
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	ah = *(*int32)(unsafe.Add(a, uint32(G+28)))
	g = ah
	c = F
	H = base.B2i32(ah == d)
	ai = G
	goto k
l:
	if H != 0 {
		aJ = d
		Z = i
		aa = j
		ab = g
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+232)))
	if ba == d {
		aK = d
		ac = i
		ad = j
		ae = g
		goto R
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	aj = 3
	ak = base.B2i32(bb&aj == aj)
	goto m
n:
	if ak != 0 {
		R = i
		o = j
		S = g
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	am = d + 220
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[39]))))
	*(*int32)(unsafe.Add(a, uint32(am))) = c + 20
	if int32(uint32(be)>>3)&1 != 0 {
		goto ab
	}
	I = al
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	an = c + 4
	z = an
	k = an
	w = I
	goto o
ab:
	I = 0
	goto ac
p:
	J = 0
	bg = m.G1
	if bg == 2 {
		goto ad
	}
	K = 3740
	L = z
	N = 3741
	A = k
	ap = J
	aq = J
ae:
	br = m.G1
	if br == 2 {
		goto af
	}
	ar = J
ag:
	by = m.G1
	if by == 0 {
		goto ah
	}
	P = ap
	Q = aq
ai:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(ar == at) != 0 {
		goto aj
	}
	au = A
ak:
	bD = m.G1
	if bD == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		p = d
		q = z
		r = k
		s = w
		t = 0
		goto a
	}
	x = av
	goto q
ad:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = bl
	L = bm
	N = bn
	A = bo
	ap = bq
	aq = bp
	goto ae
am:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	av = 0
	goto d
af:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ar = bx
	goto ag
ah:
	bz = m.G0
	O = bz - 16
	m.G0 = O
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	P = as
	Q = O
	goto ai
aj:
	m.StepsLeft = b - 1
	bB = Fn2425(m, P, K, L, N, A)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto am
	}
	au = bB
	goto ak
al:
	m.G0 = Q + 16
	av = au
	goto d
r:
	if x != 0 {
		R = x
		o = k
		S = w
		goto b
	}
	aG = x
	aH = k
	aI = w
	Y = 2
	goto J
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ+76)))
	B = base.B2i32(aw == 2)
	e = aw
	goto t
u:
	if B != 0 {
		C = d
		X = B
		goto c
	}
	h = base.B2i32(e&1 == 0)
	goto v
w:
	if h != 0 {
		az = d
		goto B
	}
	switch e - 5 {
	case 0, 12:
		C = d
		X = h
		goto c
	default:
	}
	ax = e >> 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	T = ax
	goto x
y:
	m.StepsLeft = b - 1
	Fn2289(m, 16924251, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bU = m.G1
	if bU == ay {
		p = T
		q = h
		r = o
		s = e
		t = ay
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bX = base.B2i32(e == 0)
	if e == 0 {
		U = bX
		goto e
	}
	aA = e & 2
	if aA != 0 {
		U = aA
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = base.B2i32(aB&31 == 26)
	if aB&31 == 26 {
		aL = aC
		aM = h
		aN = o
		aO = e
		goto X
	}
	U = aC
e:
	V = U
	goto D
E:
	bZ = m.G1
	if bZ == 2 {
		goto an
	}
	W = e
ao:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto ap
	}
	aD = 0
aq:
	if base.B2i32(b6 == 0)|base.B2i32(aD == 0) != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
au:
	cq = m.G1
	if cq == 1 {
		p = V
		q = h
		r = o
		s = e
		t = 2
		goto a
	}
	goto F
an:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	W = b5
	goto ao
av:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aE
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = W
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aE
	goto au
ap:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aD = cd
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2410(m, W, 6, 10)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aF = C
	goto I
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return Y
M:
	cw = *(*int32)(unsafe.Add(a, _consts[89]))
	D = cw
	goto N
O:
	m.StepsLeft = b - 1
	Fn2269(m, D, 16881129, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		p = D
		q = Z
		r = aa
		s = ab
		t = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cB = *(*int32)(unsafe.Add(a, _consts[89]))
	E = cB
	goto T
U:
	m.StepsLeft = b - 1
	Fn2269(m, E, 16881202, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = E
		q = ac
		r = ad
		s = ae
		t = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn2289(m, 16924204, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = aL
		q = aM
		r = aN
		s = aO
		t = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bZ, b0, b1, b2, b3, l, b4, b5, b6, b7, b8, I, ai, B, J int32
	var aM, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aN, Q, K, ci, R int32
	var cj, aO, aj, ck, aP, aQ, cl, cm, cn, co, cp, ak, cq, aR, cr, cs int32
	var ct, cu, cv, cw, cx, aS, cy, aT, cz, S, cA, aU, aV, cB, cC, d int32
	var cD, aW, aX, aY, cE, aZ, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN int32
	var cO, am, cP, an, cQ, a0, cR, a1, a2, ao, cS, a3, cT, cU, cV, cW int32
	var cX, ap, cY, a4, cZ, c0, c1, c2, c3, c4, c5, a5, c6, a6, c7, T int32
	var c8, a7, a8, c9, da, e, db, a9, ba, bb, dc, bc, dd, de, df, dg int32
	var dh, di, dj, aq, dk, dl, dm, ar, bd, dn, as, do, be, dp, bf, n int32
	var dq, U, dr, bg, bh, at, ds, bi, dt, du, dv, dw, dx, au, dy, bj int32
	var dz, dA, dB, dC, dD, dE, dF, bk, dG, bl, dH, V, dI, bm, bn, dJ int32
	var dK, f, dL, bo, bp, bq, dM, br, dN, dO, dP, dQ, dR, dS, dT, av int32
	var dU, dV, dW, aw, dX, ax, dY, bs, dZ, bt, C, d0, D, d1, bu, ay int32
	var bv, az, bw, W, X, d2, aA, d3, d4, d5, d6, d7, aB, d8, d9, ea int32
	var L, bx, by, eb, ec, ed, ee, ef, eg, eh, bz, ei, bA, ej, Y, Z int32
	var ek, bB, aC, el, em, o, en, aD, bC, eo, bD, bE, ep, eq, er, es int32
	var et, eu, aE, ev, ew, ex, bF, ey, aF, ez, c, p, eA, E, eB, eC int32
	var eD, eE, eF, aG, eG, F, eH, eI, bG, eJ, eK, bH, N, aa, ab, eL int32
	var eM, eN, q, r, s, t, eO, eP, eQ, eR, eS, eT, u, eU, eV, eW int32
	var bI, eX, eY, bJ, bK, bL, bM, aH, ac, bN, bO, ad, ae, aI, bP, bQ int64
	var af, aJ, eZ, e0, v, bR, bS, h, O, i, e1, e2, w, bT, bU, j int64
	var bV, aK, e3, bW, G, x, ag, P, e4, e5, y, bX, bY, k, aL, H int64
	var z, A int64
	ah = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	I = l0
	ai = l1
	B = l2
	J = ah
	aM = ah
	bJ = bI
	bK = bI
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	g = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = ai
	K = aM
	aH = bJ
	ac = bK
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	R = Q
	ad = aH
	ae = ac
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	aj = R
	af = ad
	aJ = ae
t:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
	an = aj
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	a0 = an
	O = af
	i = aJ
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	ao = a0
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	as = ao
B:
	do = m.G1
	if do == 0 {
		n = as
		G = O
		x = i
		goto h
	}
	be = as
	bV = O
	aK = i
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	bf = be
	bW = bV
E:
	n = bf
	G = bW
	x = aK
h:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	U = base.B2i32(G&1 == 0)
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	at = U
	P = G
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ax = at
K:
	dY = m.G1
	if dY == 0 {
		C = ax
		H = P
		goto i
	}
	bs = ax
	aL = P
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	bt = base.I32_wrap_i64(aL)
N:
	C = bt
	H = aL
i:
	d0 = m.G1
	if d0 != 0 {
		goto O
	}
	D = base.B2i32(n&C&1 == 0)
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	W = n
	X = C
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aF = W
T:
	ez = m.G1
	if ez == 0 {
		N = aF
		aa = X
		ab = D
		goto b
	}
	c = aF
	p = X
U:
	eA = m.G1
	if eA != 0 {
		goto V
	}
	E = base.B2i32(c == 0)
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	aG = c
aa:
	eG = m.G1
	if eG == 0 {
		N = aG
		aa = p
		ab = E
		goto b
	}
	F = aG
c:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	bH = F
ae:
	N = bH
	aa = p
	ab = E
b:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
d:
	eN = m.G1
	if eN == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l)+12))
	eY = *(*int64)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = b4
	ai = b8
	B = b5
	J = b6
	aM = b7
	bJ = eX
	bK = eY
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = t
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto n
o:
	ch = m.G0
	aN = ch - 16
	m.G0 = aN
	bL = *(*int64)(unsafe.Add(a, uint32(ai)))
	bM = bL & 1
	Q = base.B2i32(bM == 0)
	K = aN
	aH = bM
	ac = bL
	goto p
q:
	if Q != 0 {
		be = Q
		bV = aH
		aK = ac
		goto C
	}
	bN = 1
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(bO&bN == 0)
	ad = bO
	ae = ac >> (uint(bN) % 64)
	goto r
s:
	if R != 0 {
		a0 = R
		O = ad
		i = ae
		goto x
	}
	aI = ae + ad>>1
	bP = aI - -4611686018427387904
	aO = base.B2i32(bP < 0)
	if aO != 0 {
		aj = aO
		af = aI
		aJ = bP
		goto t
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = aI<<(uint(bQ)%64) | bQ
	goto d
u:
	aQ = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	v = af
	aR = aQ
	bR = 0
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aS = aQ
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	S = aR
	h = bR
an:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(aS == aU) != 0 {
		goto ao
	}
	d = S
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		q = aj
		r = B
		s = J
		z = af
		A = aJ
		t = 0
		goto a
	}
	an = am
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = eZ
	aR = cq
	bR = e0
	goto aj
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	am = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto al
am:
	if !(uint64(v+1073741824) <= 2147483647) {
		bS = v >> 63
		cz = *(*int32)(unsafe.Add(a, _consts[74]))
		S = cz
		h = bS ^ v - bS
		goto an
	}
	aT = 1
	am = base.I32_wrap_i64(v)<<(uint(aT)%32) | aT
	goto e
ao:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn1529(m, S, 2, aV)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		goto ar
	}
	d = cB
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&16384 != 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = h
	if 4294967296 <= uint64(h) {
		goto at
	}
	aZ = base.B2i32(base.I32_wrap_i64(h) != 0)
au:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
av:
	if v < 0 {
		goto aw
	}
ax:
	am = d
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ay
	}
	aX = 0
az:
	if 4294967296 <= uint64(h) {
		goto aA
	}
	aY = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&-16744449 | aY
	goto av
ay:
	aX = 32768
	goto az
aA:
	aY = 65536
	goto aB
at:
	aZ = 2
	goto au
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -8193
	goto ax
w:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an)
	goto d
y:
	a1 = base.B2i32(2147483647 < uint64(i+1073741824))
	if a1 != 0 {
		ao = a1
		goto z
	}
	a2 = 1
	n = base.I32_wrap_i64(i)<<(uint(a2)%32) | a2
	G = O
	x = i
	goto h
A:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	w = i
	a4 = a3
	bT = 0
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	a5 = a3
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	T = a4
	j = bT
aH:
	c8 = m.G1
	a7 = 0
	if base.B2i32(c8 == a7)|base.B2i32(a5 == a7) != 0 {
		goto aI
	}
	e = T
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = 1
	dn = m.G1
	if dn == bd {
		q = ao
		r = B
		s = J
		z = O
		A = i
		t = bd
		goto a
	}
	as = ar
	goto B
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	e2 = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = e1
	a4 = cY
	bT = e2
	goto aD
aL:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ar = 0
	goto f
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = c5
	goto aF
aG:
	if !(uint64(w+1073741824) <= 2147483647) {
		bU = w >> 63
		c7 = *(*int32)(unsafe.Add(a, _consts[74]))
		T = c7
		j = bU ^ w - bU
		goto aH
	}
	a6 = 1
	ar = base.I32_wrap_i64(w)<<(uint(a6)%32) | a6
	goto f
aI:
	a8 = 1
	m.StepsLeft = b - 1
	c9 = Fn1529(m, T, 2, a8)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a8 {
		goto aL
	}
	e = c9
	goto aJ
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9&16384 != 0 {
		goto aM
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = j
	if 4294967296 <= uint64(j) {
		goto aN
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bc
aP:
	if w < 0 {
		goto aQ
	}
aR:
	ar = e
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aS
	}
	ba = 0
aT:
	if 4294967296 <= uint64(j) {
		goto aU
	}
	bb = ba
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9&-16744449 | bb
	goto aP
aS:
	ba = 32768
	goto aT
aU:
	bb = 65536
	goto aV
aN:
	bc = 2
	goto aO
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd & -8193
	goto aR
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = base.I32_wrap_i64(aK)
	bW = e3
	goto E
F:
	U = B
	goto G
H:
	if U != 0 {
		bs = U
		aL = G
		goto L
	}
	ag = G >> 1
	bg = base.B2i32(2147483647 < uint64(ag+1073741824))
	if bg != 0 {
		at = bg
		P = ag
		goto I
	}
	bh = 1
	C = base.I32_wrap_i64(ag)<<(uint(bh)%32) | bh
	H = ag
	goto i
J:
	bi = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	y = P
	bj = bi
	bX = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bk = bi
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	V = bj
	k = bX
a1:
	dI = m.G1
	bm = 0
	if base.B2i32(dI == bm)|base.B2i32(bk == bm) != 0 {
		goto a2
	}
	f = V
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		q = n
		r = at
		s = J
		z = P
		A = x
		t = 2
		goto a
	}
	ax = aw
	goto K
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	e4 = *(*int64)(unsafe.Add(a, uint32(au)))
	e5 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = e4
	bj = dy
	bX = e5
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	aw = 0
	goto g
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bk = dF
	goto aZ
a0:
	if !(uint64(y+1073741824) <= 2147483647) {
		bY = y >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[74]))
		V = dH
		k = bY ^ y - bY
		goto a1
	}
	bl = 1
	aw = base.I32_wrap_i64(y)<<(uint(bl)%32) | bl
	goto g
a2:
	bn = 1
	m.StepsLeft = b - 1
	dJ = Fn1529(m, V, 2, bn)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bn {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = k
	if 4294967296 <= uint64(k) {
		goto a7
	}
	br = base.B2i32(base.I32_wrap_i64(k) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = br
a9:
	if y < 0 {
		goto ba
	}
bb:
	aw = f
	goto g
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bc
	}
	bp = 0
bd:
	if 4294967296 <= uint64(k) {
		goto be
	}
	bq = bp
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo&-16744449 | bq
	goto a9
bc:
	bp = 32768
	goto bd
be:
	bq = 65536
	goto bf
a7:
	br = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
M:
	bt = bs
	goto N
O:
	D = J
	goto P
Q:
	if D != 0 {
		c = n
		p = C
		goto U
	}
	bu = 1
	ay = n>>(uint(bu)%32) + C>>(uint(bu)%32)
	bv = 0
	az = base.B2i32(ay+1073741824 < bv)
	if az != bv {
		W = ay
		X = az
		goto R
	}
	bw = 1
	N = ay<<(uint(bw)%32) | bw
	aa = az
	ab = D
	goto b
S:
	aA = 0
	d3 = m.G1
	if d3 == 2 {
		goto bg
	}
	L = W
	bx = aA
	by = aA
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bz = aA
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	Y = bx
	Z = by
bl:
	ek = m.G1
	bB = 0
	if base.B2i32(ek == bB)|base.B2i32(bz == bB) != 0 {
		goto bm
	}
	o = Y
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		q = W
		r = X
		s = D
		z = H
		A = x
		t = 3
		goto a
	}
	aF = bF
	goto T
bg:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = d8
	bx = d9
	by = ea
	goto bh
bp:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bF = 0
	goto j
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = eh
	goto bj
bk:
	bA = L >> 31
	ej = *(*int32)(unsafe.Add(a, _consts[74]))
	Y = ej
	Z = bA ^ L - bA
	goto bl
bm:
	aC = 1
	m.StepsLeft = b - 1
	el = Fn1529(m, Y, aC, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aC {
		goto bp
	}
	o = el
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD&16384 != 0 {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = Z
	bD = aD
	bE = 1
br:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bE
	if L < 0 {
		goto bs
	}
bt:
	bF = o
	goto j
bq:
	bC = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = bC
	bE = Z
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(o))) = bD & -8193
	goto bt
V:
	E = D
	goto W
X:
	if E != 0 {
		F = c
		goto c
	}
	if c&3 != 0 {
		F = c
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 10 {
		F = c
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	eE = Fn1584(m, c, p)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = c
		r = p
		s = E
		z = H
		A = x
		t = 4
		goto a
	}
	aG = eE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	goto ac
ad:
	bG = 1
	m.StepsLeft = b - 1
	eJ = Fn6899(m, F, 43, bG, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bG {
		q = F
		r = p
		s = E
		z = H
		A = x
		t = 5
		goto a
	}
	bH = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6495(m, I, N)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		q = N
		r = aa
		s = ab
		z = H
		A = x
		t = 6
		goto a
	}
	goto d
ag:
	m.G0 = K + 16
	goto ah
}
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bZ, b0, b1, b2, b3, l, b4, b5, b6, b7, b8, I, ai, B, J int32
	var aM, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aN, Q, K, ci, R int32
	var cj, aO, aj, ck, aP, aQ, cl, cm, cn, co, cp, ak, cq, aR, cr, cs int32
	var ct, cu, cv, cw, cx, aS, cy, aT, cz, S, cA, aU, aV, cB, cC, d int32
	var cD, aW, aX, aY, cE, aZ, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN int32
	var cO, am, cP, an, cQ, a0, cR, a1, a2, ao, cS, a3, cT, cU, cV, cW int32
	var cX, ap, cY, a4, cZ, c0, c1, c2, c3, c4, c5, a5, c6, a6, c7, T int32
	var c8, a7, a8, c9, da, e, db, a9, ba, bb, dc, bc, dd, de, df, dg int32
	var dh, di, dj, aq, dk, dl, dm, ar, bd, dn, as, do, be, dp, bf, n int32
	var dq, U, dr, bg, bh, at, ds, bi, dt, du, dv, dw, dx, au, dy, bj int32
	var dz, dA, dB, dC, dD, dE, dF, bk, dG, bl, dH, V, dI, bm, bn, dJ int32
	var dK, f, dL, bo, bp, bq, dM, br, dN, dO, dP, dQ, dR, dS, dT, av int32
	var dU, dV, dW, aw, dX, ax, dY, bs, dZ, bt, C, d0, D, d1, bu, ay int32
	var bv, az, bw, W, X, d2, aA, d3, d4, d5, d6, d7, aB, d8, d9, ea int32
	var L, bx, by, eb, ec, ed, ee, ef, eg, eh, bz, ei, bA, ej, Y, Z int32
	var ek, bB, aC, el, em, o, en, aD, bC, eo, bD, bE, ep, eq, er, es int32
	var et, eu, aE, ev, ew, ex, bF, ey, aF, ez, c, p, eA, E, eB, eC int32
	var eD, eE, eF, aG, eG, F, eH, eI, bG, eJ, eK, bH, N, aa, ab, eL int32
	var eM, eN, q, r, s, t, eO, eP, eQ, eR, eS, eT, u, eU, eV, eW int32
	var bI, eX, eY, bJ, bK, bL, bM, aH, ac, bN, bO, ad, ae, aI, bP, bQ int64
	var af, aJ, eZ, e0, v, bR, bS, h, O, i, e1, e2, w, bT, bU, j int64
	var bV, aK, e3, bW, G, x, ag, P, e4, e5, y, bX, bY, k, aL, H int64
	var z, A int64
	ah = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	I = l0
	ai = l1
	B = l2
	J = ah
	aM = ah
	bJ = bI
	bK = bI
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	g = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = ai
	K = aM
	aH = bJ
	ac = bK
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	R = Q
	ad = aH
	ae = ac
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	aj = R
	af = ad
	aJ = ae
t:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
	an = aj
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	a0 = an
	O = af
	i = aJ
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	ao = a0
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	as = ao
B:
	do = m.G1
	if do == 0 {
		n = as
		G = O
		x = i
		goto h
	}
	be = as
	bV = O
	aK = i
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	bf = be
	bW = bV
E:
	n = bf
	G = bW
	x = aK
h:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	U = base.B2i32(G&1 == 0)
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	at = U
	P = G
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ax = at
K:
	dY = m.G1
	if dY == 0 {
		C = ax
		H = P
		goto i
	}
	bs = ax
	aL = P
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	bt = base.I32_wrap_i64(aL)
N:
	C = bt
	H = aL
i:
	d0 = m.G1
	if d0 != 0 {
		goto O
	}
	D = base.B2i32(n&C&1 == 0)
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	W = n
	X = C
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aF = W
T:
	ez = m.G1
	if ez == 0 {
		N = aF
		aa = X
		ab = D
		goto b
	}
	c = aF
	p = X
U:
	eA = m.G1
	if eA != 0 {
		goto V
	}
	E = base.B2i32(c == 0)
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	aG = c
aa:
	eG = m.G1
	if eG == 0 {
		N = aG
		aa = p
		ab = E
		goto b
	}
	F = aG
c:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	bH = F
ae:
	N = bH
	aa = p
	ab = E
b:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
d:
	eN = m.G1
	if eN == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l)+12))
	eY = *(*int64)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = b4
	ai = b8
	B = b5
	J = b6
	aM = b7
	bJ = eX
	bK = eY
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = t
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto n
o:
	ch = m.G0
	aN = ch - 16
	m.G0 = aN
	bL = *(*int64)(unsafe.Add(a, uint32(ai)))
	bM = bL & 1
	Q = base.B2i32(bM == 0)
	K = aN
	aH = bM
	ac = bL
	goto p
q:
	if Q != 0 {
		be = Q
		bV = aH
		aK = ac
		goto C
	}
	bN = 1
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(bO&bN == 0)
	ad = bO
	ae = ac >> (uint(bN) % 64)
	goto r
s:
	if R != 0 {
		a0 = R
		O = ad
		i = ae
		goto x
	}
	aI = ae - ad>>1
	bP = aI - -4611686018427387904
	aO = base.B2i32(bP < 0)
	if aO != 0 {
		aj = aO
		af = aI
		aJ = bP
		goto t
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = aI<<(uint(bQ)%64) | bQ
	goto d
u:
	aQ = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	v = af
	aR = aQ
	bR = 0
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aS = aQ
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	S = aR
	h = bR
an:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(aS == aU) != 0 {
		goto ao
	}
	d = S
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		q = aj
		r = B
		s = J
		z = af
		A = aJ
		t = 0
		goto a
	}
	an = am
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = eZ
	aR = cq
	bR = e0
	goto aj
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	am = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto al
am:
	if !(uint64(v+1073741824) <= 2147483647) {
		bS = v >> 63
		cz = *(*int32)(unsafe.Add(a, _consts[74]))
		S = cz
		h = bS ^ v - bS
		goto an
	}
	aT = 1
	am = base.I32_wrap_i64(v)<<(uint(aT)%32) | aT
	goto e
ao:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn1529(m, S, 2, aV)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		goto ar
	}
	d = cB
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&16384 != 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = h
	if 4294967296 <= uint64(h) {
		goto at
	}
	aZ = base.B2i32(base.I32_wrap_i64(h) != 0)
au:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
av:
	if v < 0 {
		goto aw
	}
ax:
	am = d
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ay
	}
	aX = 0
az:
	if 4294967296 <= uint64(h) {
		goto aA
	}
	aY = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&-16744449 | aY
	goto av
ay:
	aX = 32768
	goto az
aA:
	aY = 65536
	goto aB
at:
	aZ = 2
	goto au
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -8193
	goto ax
w:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an)
	goto d
y:
	a1 = base.B2i32(2147483647 < uint64(i+1073741824))
	if a1 != 0 {
		ao = a1
		goto z
	}
	a2 = 1
	n = base.I32_wrap_i64(i)<<(uint(a2)%32) | a2
	G = O
	x = i
	goto h
A:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	w = i
	a4 = a3
	bT = 0
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	a5 = a3
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	T = a4
	j = bT
aH:
	c8 = m.G1
	a7 = 0
	if base.B2i32(c8 == a7)|base.B2i32(a5 == a7) != 0 {
		goto aI
	}
	e = T
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = 1
	dn = m.G1
	if dn == bd {
		q = ao
		r = B
		s = J
		z = O
		A = i
		t = bd
		goto a
	}
	as = ar
	goto B
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	e2 = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = e1
	a4 = cY
	bT = e2
	goto aD
aL:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ar = 0
	goto f
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = c5
	goto aF
aG:
	if !(uint64(w+1073741824) <= 2147483647) {
		bU = w >> 63
		c7 = *(*int32)(unsafe.Add(a, _consts[74]))
		T = c7
		j = bU ^ w - bU
		goto aH
	}
	a6 = 1
	ar = base.I32_wrap_i64(w)<<(uint(a6)%32) | a6
	goto f
aI:
	a8 = 1
	m.StepsLeft = b - 1
	c9 = Fn1529(m, T, 2, a8)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a8 {
		goto aL
	}
	e = c9
	goto aJ
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9&16384 != 0 {
		goto aM
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = j
	if 4294967296 <= uint64(j) {
		goto aN
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bc
aP:
	if w < 0 {
		goto aQ
	}
aR:
	ar = e
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aS
	}
	ba = 0
aT:
	if 4294967296 <= uint64(j) {
		goto aU
	}
	bb = ba
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9&-16744449 | bb
	goto aP
aS:
	ba = 32768
	goto aT
aU:
	bb = 65536
	goto aV
aN:
	bc = 2
	goto aO
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd & -8193
	goto aR
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = base.I32_wrap_i64(aK)
	bW = e3
	goto E
F:
	U = B
	goto G
H:
	if U != 0 {
		bs = U
		aL = G
		goto L
	}
	ag = G >> 1
	bg = base.B2i32(2147483647 < uint64(ag+1073741824))
	if bg != 0 {
		at = bg
		P = ag
		goto I
	}
	bh = 1
	C = base.I32_wrap_i64(ag)<<(uint(bh)%32) | bh
	H = ag
	goto i
J:
	bi = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	y = P
	bj = bi
	bX = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bk = bi
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	V = bj
	k = bX
a1:
	dI = m.G1
	bm = 0
	if base.B2i32(dI == bm)|base.B2i32(bk == bm) != 0 {
		goto a2
	}
	f = V
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		q = n
		r = at
		s = J
		z = P
		A = x
		t = 2
		goto a
	}
	ax = aw
	goto K
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	e4 = *(*int64)(unsafe.Add(a, uint32(au)))
	e5 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = e4
	bj = dy
	bX = e5
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	aw = 0
	goto g
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bk = dF
	goto aZ
a0:
	if !(uint64(y+1073741824) <= 2147483647) {
		bY = y >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[74]))
		V = dH
		k = bY ^ y - bY
		goto a1
	}
	bl = 1
	aw = base.I32_wrap_i64(y)<<(uint(bl)%32) | bl
	goto g
a2:
	bn = 1
	m.StepsLeft = b - 1
	dJ = Fn1529(m, V, 2, bn)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bn {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = k
	if 4294967296 <= uint64(k) {
		goto a7
	}
	br = base.B2i32(base.I32_wrap_i64(k) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = br
a9:
	if y < 0 {
		goto ba
	}
bb:
	aw = f
	goto g
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bc
	}
	bp = 0
bd:
	if 4294967296 <= uint64(k) {
		goto be
	}
	bq = bp
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo&-16744449 | bq
	goto a9
bc:
	bp = 32768
	goto bd
be:
	bq = 65536
	goto bf
a7:
	br = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
M:
	bt = bs
	goto N
O:
	D = J
	goto P
Q:
	if D != 0 {
		c = n
		p = C
		goto U
	}
	bu = 1
	ay = n>>(uint(bu)%32) - C>>(uint(bu)%32)
	bv = 0
	az = base.B2i32(ay+1073741824 < bv)
	if az != bv {
		W = ay
		X = az
		goto R
	}
	bw = 1
	N = ay<<(uint(bw)%32) | bw
	aa = az
	ab = D
	goto b
S:
	aA = 0
	d3 = m.G1
	if d3 == 2 {
		goto bg
	}
	L = W
	bx = aA
	by = aA
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bz = aA
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	Y = bx
	Z = by
bl:
	ek = m.G1
	bB = 0
	if base.B2i32(ek == bB)|base.B2i32(bz == bB) != 0 {
		goto bm
	}
	o = Y
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		q = W
		r = X
		s = D
		z = H
		A = x
		t = 3
		goto a
	}
	aF = bF
	goto T
bg:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = d8
	bx = d9
	by = ea
	goto bh
bp:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bF = 0
	goto j
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = eh
	goto bj
bk:
	bA = L >> 31
	ej = *(*int32)(unsafe.Add(a, _consts[74]))
	Y = ej
	Z = bA ^ L - bA
	goto bl
bm:
	aC = 1
	m.StepsLeft = b - 1
	el = Fn1529(m, Y, aC, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aC {
		goto bp
	}
	o = el
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD&16384 != 0 {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = Z
	bD = aD
	bE = 1
br:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bE
	if L < 0 {
		goto bs
	}
bt:
	bF = o
	goto j
bq:
	bC = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = bC
	bE = Z
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(o))) = bD & -8193
	goto bt
V:
	E = D
	goto W
X:
	if E != 0 {
		F = c
		goto c
	}
	if c&3 != 0 {
		F = c
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 10 {
		F = c
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	eE = Fn1589(m, c, p)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = c
		r = p
		s = E
		z = H
		A = x
		t = 4
		goto a
	}
	aG = eE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	goto ac
ad:
	bG = 1
	m.StepsLeft = b - 1
	eJ = Fn6899(m, F, 45, bG, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bG {
		q = F
		r = p
		s = E
		z = H
		A = x
		t = 5
		goto a
	}
	bH = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6495(m, I, N)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		q = N
		r = aa
		s = ab
		z = H
		A = x
		t = 6
		goto a
	}
	goto d
ag:
	m.G0 = K + 16
	goto ah
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, c int32
	var t, g, i, H, u, v, w, ay, h, az, aA, aB, aC, aD, aE, aF int32
	var x, aG, I, aH, aI, aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, J, aW, aX, K, aY, aZ, a0, a1, a2, a3, L, a4, a5 int32
	var a6, a7, a8, N, a9, b, ba, y, bb, O, P, z, Q, bc, o, R int32
	var A, S, bd, B, be, T, bf, U, V, W, bg, X, Y, p, q, k int32
	var C, D, bh, E, F, bi, Z, bj, G, bk, aa, r, ab, bl, s, ac int32
	var bm, ad, l, bn, ae, af, ag, ah, ai, aj, ak, bo, bp, bq, br, bs int32
	var bt, f, bu, bv, bw int32
	j = 0
	al = m.G1
	if al == 2 {
		goto k
	}
	c = l0
	t = l1
	g = l2
	i = l3
	H = j
	u = j
	v = j
	w = j
l:
	ay = m.G1
	if ay != 0 {
		goto m
	}
	h = 10
n:
	az = m.G1
	if az == 2 {
		goto o
	}
	x = j
p:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(x == I) != 0 {
		goto q
	}
	b = t
r:
	ba = m.G1
	if ba != 0 {
		goto s
	}
	y = base.B2i32(b == 0)
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	p = i
	q = h
	k = y
	C = v
	D = w
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	F = q
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(x == 1) != 0 {
		goto y
	}
z:
	G = F
g:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	ad = G
B:
	l = ad
a:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 32
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aq
	t = ax
	g = ar
	i = as
	H = at
	u = au
	v = av
	w = aw
	goto l
h:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ak
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 32
	m.StepsLeft = d
	return 0
m:
	h = H
	goto n
o:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	x = aF
	goto p
q:
	aH = m.G1
	if aH == 2 {
		goto D
	}
	n = c
E:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto F
	}
	J = 0
G:
	if base.B2i32(aO == 0)|base.B2i32(J == 0) != 0 {
		goto H
	}
	K = n
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G1
	if a9 == 1 {
		ae = t
		af = i
		ag = h
		ah = u
		ai = v
		aj = w
		ak = 0
		goto h
	}
	b = N
	goto r
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = aN
	goto E
K:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + L
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = n
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + L
	N = 0
	goto i
F:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	J = aV
	goto G
H:
	m.StepsLeft = d - 1
	aW = Fn6752(m, n)
	a = m.M
	d = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto K
	}
	K = aW
	goto I
J:
	N = K
	goto i
s:
	y = u
	goto t
u:
	if y != 0 {
		l = h
		goto a
	}
	O = 0
	P = base.B2i32(c == O) | base.B2i32(c&3 != O)
	if P != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 != 26 {
		goto b
	}
	if z&127002 == 53274 {
		goto b
	}
	if z&131072 != 0 {
		goto L
	}
	Q = 1610612736
M:
	o = Q
N:
	R = b & 3
	if R != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A&31 != 26 {
		goto c
	}
	if A&127002 == 53274 {
		goto c
	}
	if A&131072 != 0 {
		goto O
	}
	S = 1610612736
P:
	B = S
Q:
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if be != o&-1945632769 {
		l = h
		goto a
	}
	T = int32(uint32(B)>>19) & 127
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bf+B&524287*20+17))))
	if uint32(U) < uint32(T) {
		goto R
	}
	V = U
S:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(V) <= uint32(W) {
		l = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = 524287
	Y = bg&X | o&2146959360
	if Y == X {
		l = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W<<2+b+12))) = g
	p = Y
	q = base.B2i32(g == 0)
	k = o
	C = P
	D = R
	goto v
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = bc
	goto N
L:
	Q = 1879048193
	goto M
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b+8)))
	B = bd
	goto Q
O:
	S = 1879048193
	goto P
R:
	V = T
	goto S
w:
	if q != 0 {
		G = q
		goto g
	}
	E = g & 3
	if E != 0 {
		G = E
		goto g
	}
	F = E
	goto x
y:
	m.StepsLeft = d - 1
	Fn2743(m, b, g)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bj = m.G1
	if bj == Z {
		ae = b
		af = p
		ag = F
		ah = k
		ai = C
		aj = D
		ak = Z
		goto h
	}
	goto z
A:
	if p == k {
		goto d
	}
	aa = p & 470286335
	if C != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 26 {
		goto e
	}
	if r&127002 == 53274 {
		goto e
	}
	if k&268435456 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r & -131078
j:
	if D != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&31 != 26 {
		goto f
	}
	if s&127002 == 53274 {
		goto f
	}
	if k&268435456 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -131078
d:
	ad = g
	goto B
e:
	ab = c + 8
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl&1677197312 | aa
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = r | 131072
	goto j
f:
	ac = b + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa | bm&1677197312
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = s | 131072
	goto d
C:
	m.StepsLeft = d
	return l
}
func Fn6902(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a7, a8, a9, ba, bb, p, bc, bd, be, bf, bg, bh, e, ai, aj int32
	var R, S, ak, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, al, am, br int32
	var an, bs, y, T, r, bt, bu, z, bv, A, bw, ao, s, bx, by, bz int32
	var bA, bB, B, bC, bD, bE, bF, C, ap, aq, ar, bG, bH, bI, bJ, bK int32
	var bL, bM, as, bN, bO, U, at, au, av, aw, ax, bP, D, bQ, ay, E int32
	var az, F, bR, aA, bS, aB, aC, aD, aE, aF, bT, V, W, bU, aG, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, G, b3, b4, b5, b6, aH, b7, aI, aJ int32
	var b8, aK, b9, t, l, X, ca, cb, cc, H, I, cd, ce, aL, cf, u int32
	var cg, ch, J, ci, cj, ck, c, cl, aM, cm, K, v, cn, aN, co, Y int32
	var L, cp, aO, cq, cr, d, cs, ct, Z, cu, aP, aa, ab, cv, ac, cw int32
	var cx, cy, cz, cA, aQ, cB, cC, aR, aS, cD, cE, cF, cG, cH, cI, cJ int32
	var aT, cK, cL, aU, cM, N, O, cN, cO, aV, P, cP, aW, cQ, cR, aX int32
	var ad, cS, cT, cU, cV, cW, cX, cY, aY, cZ, c0, c1, aZ, c2, w, c3 int32
	var c4, a0, x, c5, c6, c7, c8, a1, a2, c9, da, db, ae, a3, af, a4 int32
	var a5, dc, dd, n, de, df, Q, dg, dh, ag, di, a6, dj, ah, dk, g int32
	var h, i, j, k, dl, dm, dn, do, dp, dq, q, dr, ds, dt int32
	_ = ct
	o = 0
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	e = l0
	ai = o
	aj = o
	R = o
	S = o
	ak = o
k:
	bi = m.G1
	if bi == 2 {
		goto l
	}
	f = o
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	y = ai
	T = aj
	r = ak
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	z = T
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	A = z
s:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(f == ao) != 0 {
		goto t
	}
u:
	aH = A
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	t = y
	l = aH
	X = S
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	H = R
	I = X
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	u = H
B:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	J = I
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	c = l
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	K = t
	v = J
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	Y = K
	L = u
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	d = Y
L:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	aa = L
	ab = v
N:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	w = aa
P:
	c3 = m.G1
	if c3 == 0 {
		goto Q
	}
	x = ab
R:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	c7 = m.G1
	c8 = m.G1
	if c8 != 0 {
		goto U
	}
	a1 = base.B2i32(c == 0)
V:
	if a1 != 0 {
		goto W
	}
	a2 = 1
X:
	if a2 != 0 {
		goto Y
	}
Z:
	db = m.G1
	if db == 0 {
		goto aa
	}
	a3 = d
ab:
	af = a3
	a4 = w
	a5 = x
ac:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	n = c
b:
	de = m.G1
	if de == 0 {
		goto af
	}
ag:
	ah = n
c:
	dk = m.G1
	if dk == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	be = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = bc
	ai = bg
	aj = bd
	R = bh
	S = be
	ak = bf
	goto k
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = k
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 24
	m.StepsLeft = b
	return 0
l:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto m
n:
	bq = m.G0
	al = bq - 16
	m.G0 = al
	am = 8
	br = *(*int32)(unsafe.Add(a, uint32(e+am)))
	an = *(*int32)(unsafe.Add(a, uint32(br+am)))
	bs = *(*int32)(unsafe.Add(a, uint32(an+4)))
	y = bs
	T = an
	r = al
	goto o
p:
	if y != 0 {
		ah = T
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, _consts[17]))
	z = bu
	goto q
r:
	if z != 0 {
		aH = z
		goto v
	}
	A = r + 12
	goto s
t:
	s = 0
	bx = m.G1
	if bx == 2 {
		goto ai
	}
	C = A
	ap = s
	aq = s
	ar = s
aj:
	bG = m.G1
	if bG == 2 {
		goto ak
	}
	as = s
al:
	bN = m.G1
	if bN == 0 {
		goto am
	}
	ay = s
	E = ap
	az = aq
	F = ar
an:
	bR = m.G1
	if bR == 0 {
		goto ao
	}
	W = az
ap:
	bU = m.G1
	aG = 0
	if base.B2i32(bU == aG)|base.B2i32(as == aG) != 0 {
		goto aq
	}
d:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
e:
	b6 = m.G1
	if b6 == 1 {
		g = y
		h = A
		i = R
		j = S
		k = 0
		goto a
	}
	goto u
ai:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	bD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bC
	ap = bF
	aq = bD
	ar = bE
	goto aj
as:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	goto e
ak:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	as = bM
	goto al
am:
	bO = m.G0
	U = bO - 16
	m.G0 = U
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	if au != 0 {
		D = au
		goto f
	}
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		D = aw
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	D = bP
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(D != bQ)
	E = U
	az = D
	F = at
	goto an
ao:
	if ay == 0 {
		goto at
	}
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	if aC != 0 {
		V = aC
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		V = aE
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	V = bT
g:
	W = V
	goto ap
at:
	aA = F + 48
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bS + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	goto d
aq:
	m.StepsLeft = b - 1
	Fn7358(m, W, F, C)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto as
	}
	goto d
ar:
	m.G0 = E + 16
	goto e
w:
	aI = 8
	aJ = e + aI
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(b8+aI)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	t = aJ
	l = aK
	X = b9
	goto x
y:
	if X != 0 {
		n = l
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l+16)))
	cc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = cc
	I = cb
	goto z
A:
	m.StepsLeft = b - 1
	ce = Fn6901(m, H, I)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cf = m.G1
	if cf == aL {
		g = t
		h = l
		i = H
		j = I
		k = aL
		goto a
	}
	u = ce
	goto B
C:
	ch = *(*int32)(unsafe.Add(a, uint32(e+12)))
	J = ch
	goto D
E:
	m.StepsLeft = b - 1
	cj = Fn6903(m, l, J, u)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		g = t
		h = l
		i = u
		j = J
		k = 2
		goto a
	}
	c = cj
	goto F
G:
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	cm = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	K = aM
	v = base.B2i32(cm != 1)
	goto H
I:
	if v != 0 {
		aN = K + 32
		co = *(*int32)(unsafe.Add(a, uint32(aN)))
		Y = aN
		L = co
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K+8))) = c
	if c == 0 {
		n = c
		goto b
	}
	if c&3 == 0 {
		af = c
		a4 = u
		a5 = v
		goto ac
	}
	n = c
	goto b
K:
	aO = 1
	m.StepsLeft = b - 1
	cq = Fn2751(m, aO, 48)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aO {
		g = Y
		h = c
		i = L
		j = v
		k = 3
		goto a
	}
	d = cq
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	ct = 18618340
	Z = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Z
	*(*int32)(unsafe.Add(a, _consts[90])) = Z + 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = cu&240 | 6
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aP)
	aa = Z
	ab = aP
	goto N
O:
	ac = 0
	cw = m.G1
	if cw == 2 {
		goto au
	}
	aR = ac
	aS = ac
av:
	cD = m.G1
	if cD == 2 {
		goto aw
	}
	aT = ac
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	N = aR
	O = aS
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	P = N
aB:
	cP = m.G1
	aW = 0
	if base.B2i32(cP == aW)|base.B2i32(aT == aW) != 0 {
		goto aC
	}
	aX = P
aD:
	ad = aX
h:
	cS = m.G1
	if cS == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c2 = m.G1
	if c2 == 1 {
		g = d
		h = c
		i = aa
		j = ab
		k = 4
		goto a
	}
	w = aZ
	goto P
au:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cC = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aR = cB
	aS = cC
	goto av
aF:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = O
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	aZ = 0
	goto i
aw:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aT = cJ
	goto ax
ay:
	cL = m.G0
	aU = cL - 16
	m.G0 = aU
	cM = *(*int32)(unsafe.Add(a, _consts[49]))
	N = cM
	O = aU
	goto az
aA:
	if N == 0 {
		goto aG
	}
	cO = *(*int32)(unsafe.Add(a, _consts[50]))
	if cO == 0 {
		ad = N
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aV
	P = aV
	goto aB
aG:
	ad = 18634480
	goto h
aC:
	m.StepsLeft = b - 1
	cQ = Fn7137(m, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aF
	}
	aX = cQ
	goto aD
aE:
	m.G0 = O + 16
	aZ = ad
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	c4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c4+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a0
	x = a0
	goto R
S:
	m.StepsLeft = b - 1
	Fn6904(m, e, d, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = d
		h = c
		i = w
		j = x
		k = 5
		goto a
	}
	goto T
U:
	a1 = x
	goto V
W:
	a2 = c7
	goto X
Y:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
aI:
	goto Z
aH:
	m.StepsLeft = b - 1
	Fn2743(m, e, c)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = d
		h = c
		i = w
		j = x
		k = 6
		goto a
	}
	goto aI
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ae == 0 {
		n = c
		goto b
	}
	if ae&3 != 0 {
		n = c
		goto b
	}
	a3 = ae
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn2743(m, e, af)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = af
		h = c
		i = a4
		j = a5
		k = 7
		goto a
	}
	goto ae
af:
	df = *(*int32)(unsafe.Add(a, _consts[17]))
	if df != 0 {
		ah = n
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	dg = *(*int32)(unsafe.Add(a, uint32(Q+184)))
	dh = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	if dg == dh {
	}
	ag = Q + 48
	di = *(*int32)(unsafe.Add(a, uint32(ag)))
	a6 = di - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
	*(*int32)(unsafe.Add(a, uint32(r+12))) = a6
	dj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dj == 0 {
		goto aJ
	}
aK:
	goto ag
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q+44))) = 0
	goto aK
ah:
	m.G0 = r + 16
	m.StepsLeft = b
	return ah
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, a2, a3, d int32
	var V, C, aj, D, ak, i, e, a4, a5, a6, a7, a8, a9, ba, n, bb int32
	var al, E, F, W, r, bc, am, bd, be, j, bf, s, bg, bh, t, bi int32
	var an, X, bj, Y, bk, bl, bm, bn, bo, ao, bp, bq, ap, aq, br, bs int32
	var bt, bu, bv, bw, bx, ar, by, bz, as, bA, G, H, bB, bC, at, I int32
	var bD, au, bE, bF, av, Z, bG, bH, bI, bJ, bK, bL, bM, aw, bN, bO int32
	var bP, ax, ay, bQ, f, bR, bS, bT, bU, az, o, J, bV, aa, bW, K int32
	var u, v, bX, bY, bZ, L, b0, aA, b1, aB, aC, p, N, O, P, b2 int32
	var aD, aE, aF, aG, ab, ac, ad, Q, b3, b4, aH, R, ae, af, ag, b5 int32
	var aI, b6, b7, k, b8, aJ, b9, aK, S, T, ah, ca, q, cb, cc, cd int32
	var U, ce, aL, cf, aM, aN, aO, ai, aP, cg, ch, ci, aQ, c, cj, w int32
	var x, y, z, A, B, ck, cl, cm, cn, co, cp, h, cq, cr, cs int32
	l = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	d = l0
	V = l1
	C = l2
	aj = l
	D = l
	ak = l
	i = l
	e = l
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	n = l
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	F = V
	W = aj
	r = ak
m:
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(n == am) != 0 {
		goto n
	}
	j = F
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	s = W
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	t = D
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	X = s
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	f = t
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	o = X
	J = i
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	K = f
	u = J
	v = e
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
	L = K
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	aB = o
	aC = L
E:
	p = aB
	N = aC
	O = u
	P = v
c:
	b2 = m.G1
	if b2 != 0 {
		goto F
	}
	aD = d + 16
	if p != 0 {
		goto G
	}
	aE = aD
H:
	aF = aD
	aG = aE
I:
	ab = aF
	ac = O
	ad = P
	Q = aG
d:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	aH = Q
K:
	R = aH
	ae = ab
	af = ac
	ag = ad
L:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	k = R
N:
	b8 = m.G1
	if b8 == 0 {
		goto O
	}
	S = j
	T = ae
	ah = af
P:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
	q = S
R:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
	U = k
T:
	ce = m.G1
	if ce == 0 {
		goto U
	}
	aN = T
V:
	aO = q
	ai = U
	aP = aN
W:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	aQ = aO
Y:
	c = aQ
a:
	cj = m.G1
	if cj == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aW
	V = a3
	C = aX
	aj = aY
	D = aZ
	ak = a0
	i = a1
	e = a2
	goto i
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = B
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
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
	n = ba
	goto k
l:
	al = m.G0
	E = al - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	F = E + 8
	W = al
	r = E
	goto m
n:
	m.StepsLeft = b - 1
	bd = Fn6230(m, F)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = F
		x = W
		y = D
		z = i
		A = e
		B = 0
		goto b
	}
	j = bd
	goto o
p:
	if j != 0 {
		s = d
		goto q
	}
	c = 0
	goto a
r:
	if C != 0 {
		R = s
		ae = D
		af = i
		ag = e
		goto L
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	t = base.B2i32(bh&1 == 0)
	goto s
t:
	if t == 0 {
		goto aa
	}
ab:
	ab = t
	ac = i
	ad = e
	Q = d + 16
	goto d
ac:
	X = an
	goto u
aa:
	an = *(*int32)(unsafe.Add(a, uint32(s+96)))
	if an != 0 {
		goto ac
	}
	goto ab
v:
	Y = 0
	bk = m.G1
	if bk == 2 {
		goto ad
	}
	ap = Y
	aq = Y
ae:
	br = m.G1
	if br == 2 {
		goto af
	}
	ar = Y
ag:
	by = m.G1
	if by == 0 {
		goto ah
	}
	G = ap
	H = aq
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
	I = G
ak:
	bD = m.G1
	au = 0
	if base.B2i32(bD == au)|base.B2i32(ar == au) != 0 {
		goto al
	}
	av = I
am:
	Z = av
e:
	bG = m.G1
	if bG == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = 1
	bQ = m.G1
	if bQ == ay {
		w = j
		x = X
		y = t
		z = i
		A = e
		B = ay
		goto b
	}
	f = ax
	goto w
ad:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bp
	aq = bq
	goto ae
ao:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = H
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	ax = 0
	goto f
af:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ar = bx
	goto ag
ah:
	bz = m.G0
	as = bz - 16
	m.G0 = as
	bA = *(*int32)(unsafe.Add(a, _consts[49]))
	G = bA
	H = as
	goto ai
aj:
	if G == 0 {
		goto ap
	}
	bC = *(*int32)(unsafe.Add(a, _consts[50]))
	if bC == 0 {
		Z = G
		goto e
	}
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = at
	I = at
	goto ak
ap:
	Z = 18634480
	goto e
al:
	m.StepsLeft = b - 1
	bE = Fn7137(m, I)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ao
	}
	av = bE
	goto am
an:
	m.G0 = H + 16
	ax = Z
	goto f
x:
	if f == 0 {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if bS != 0 {
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if bT == 0 {
		ab = f
		ac = i
		ad = e
		Q = d + 16
		goto d
	}
g:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	az = 0
	o = az
	J = base.B2i32(bU&1 == az)
	goto y
z:
	if J != 0 {
		p = o
		N = f
		O = J
		P = e
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if aa == 0 {
		p = o
		N = f
		O = aa
		P = e
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	K = bW
	u = aa
	v = r + 12
	goto A
B:
	m.StepsLeft = b - 1
	bY = Fn5738(m, u, K, v)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		w = j
		x = o
		y = K
		z = u
		A = v
		B = 2
		goto b
	}
	L = bY
	goto C
D:
	aA = base.B2i32(L == 0)
	if L == 0 {
		p = o
		N = aA
		O = u
		P = v
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = b1
	aC = aA
	goto E
F:
	aF = N
	aG = p
	goto I
G:
	aE = p
	goto H
J:
	b4 = *(*int32)(unsafe.Add(a, uint32(Q+44)))
	aH = b4
	goto K
M:
	aI = 0
	m.StepsLeft = b - 1
	b6 = Fn6943(m, R, j, aI, aI)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		w = j
		x = R
		y = ae
		z = af
		A = ag
		B = 3
		goto b
	}
	k = b6
	goto N
O:
	if k == 0 {
		goto aq
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aJ == 0 {
		goto ar
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aK = b9 & 15
	S = 0
	T = aK
	ah = aK - 7
	goto P
aq:
	c = 0
	goto a
ar:
	c = 0
	goto a
Q:
	switch ah {
	case 0:
		c = S
		goto a
	default:
		aO = S
		ai = k
		aP = T
		goto W
	case 4:
	}
	q = 0
	goto R
S:
	m.StepsLeft = b - 1
	cc = Fn6990(m, 2, k, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		w = q
		x = k
		y = T
		z = ah
		A = ag
		B = 4
		goto b
	}
	U = cc
	goto T
U:
	if U == 0 {
		c = q
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if aL == 0 {
		c = q
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = cf & 15
	if aM == 7 {
		c = q
		goto a
	}
	aN = aM
	goto V
X:
	if aP == 8 {
		goto as
	}
	if C == 0 {
		goto at
	}
au:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	aQ = int32(uint32(ci)>>18) & 3
	goto Y
as:
	c = 0
	goto a
at:
	ch = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	if ch != d {
		c = 0
		goto a
	}
	goto au
Z:
	m.G0 = r + 16
	m.StepsLeft = b
	return c
}
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, f, d, i int32
	var D, Y, k, aZ, a0, a1, a2, a3, a4, a5, l, a6, Z, aa, ab, ac int32
	var ad, g, E, F, n, G, a7, ae, af, a8, ag, ah, ai, aj, p, q int32
	var H, a9, ak, o, al, am, ba, I, bb, e, J, bc, K, an, ao, ap int32
	var r, aq, s, t, u, bd, be, ar, bf, bg, as, L, at, au, av, N int32
	var aw, ax, ay, O, bh, az, P, aA, v, w, bi, aB, bj, bk, Q, bl int32
	var x, R, S, bm, bn, aC, bo, T, bp, U, V, W, bq, aD, br, bs int32
	var bt, bu, bv, bw, bx, aE, by, bz, bA, bB, bC, bD, bE, aF, bF, bG int32
	var aG, aH, X, bH, aI, aJ, bI, bJ, bK, bL, bM, bN, bO, aK, bP, bQ int32
	var bR, bS, bT, bU, bV, y, aL, aM, bW, bX, bY, aN, bZ, z, A, B int32
	var C, b0, b1, b2, b3, b4, b5, j, b6, b7, b8 int32
	c = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	f = l0
	d = l1
	i = l2
	D = c
	Y = c
	k = c
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	l = c
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	g = c
	E = c
	F = c
	n = c
	G = Y
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	v = D
	w = k
l:
	bi = m.G1
	aB = 0
	if base.B2i32(bi == aB)|base.B2i32(l == aB) != 0 {
		goto m
	}
	Q = f
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	x = Q
	R = v
	S = w
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	T = x
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	U = T
	V = R
	W = S
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	y = U
	aL = V
	aM = W
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
	aN = y
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aT
	d = aY
	i = aU
	D = aV
	Y = aW
	k = aX
	goto f
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = C
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = b
	return 0
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto h
i:
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	ab = aa - Z
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ac
	E = ad & 8192
	F = ad
	n = aa
	G = ab
	goto j
k:
	if E == 0 {
		goto B
	}
	ag = 0
	ah = int32(uint32(F)>>15) & 127
	if ah == ag {
		al = ag
		goto C
	}
	ai = ah
	aj = g + 12
D:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2-4)))
	if q == p {
		o = p
		goto b
	}
	if q&3 != 0 {
		o = p
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H&8223 != 8200 {
		o = p
		goto b
	}
	if H&32768 != 0 {
		goto E
	}
	ak = int32(uint32(H)>>16) & 15
F:
	if ak != 0 {
		x = f
		R = D
		S = k
		goto p
	}
	o = 1
b:
	if E == 0 {
		am = o
		goto c
	}
	al = int32(uint32(F)>>15)&127 - o
C:
	e = al
	J = g + 12
G:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(i+20))) = uint8(bc)
	if uint32(d) <= uint32(n+e<<2+28) {
		U = f
		V = e
		W = k
		goto t
	}
	K = n - 8
	if e <= 0 {
		P = K
		goto d
	}
	an = e & 3
	ao = 0
	if 4 <= uint32(e) {
		goto H
	}
	au = K
	av = ao
I:
	N = J + av<<2
	aw = au
	ax = an
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 4
	O = aw + ay
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	az = ax - 1
	if az != 0 {
		N = N + ay
		aw = O
		ax = az
		goto J
	}
	P = O
d:
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(d+aA))) = P + aA
	v = e
	w = K
	goto l
c:
	ba = *(*int32)(unsafe.Add(a, uint32(g+12)))
	I = ba - am
	if 128 < I {
		y = f
		aL = I
		aM = k
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+20)))
	e = I
	J = bb
	goto G
B:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if af <= ae {
		am = ae
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ai = af
	aj = a8
	goto D
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ak = a9
	goto F
H:
	ap = 0
	r = ao
	aq = ap
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + n
	t = 4
	u = r + J
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(s-t))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(u+t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	ar = 8
	bf = *(*int32)(unsafe.Add(a, uint32(u+ar)))
	*(*int32)(unsafe.Add(a, uint32(s+t))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(s+ar))) = bg
	as = r + 16
	L = aq - t
	if ap-e&2147483644 != L {
		r = as
		aq = L
		goto K
	}
	at = as + n - 8
	if an == 0 {
		P = at
		goto d
	}
	au = at
	av = 0 - L
	goto I
m:
	m.StepsLeft = b - 1
	bj = Fn7239(m, f, d, i, v, G, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		z = f
		A = v
		B = w
		C = 0
		goto a
	}
	Q = bj
	goto n
o:
	m.StepsLeft = b
	return Q
q:
	m.StepsLeft = b - 1
	bn = Fn7194(m, x, d, i)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bo = m.G1
	if bo == aC {
		z = x
		A = R
		B = S
		C = aC
		goto a
	}
	T = bn
	goto r
s:
	m.StepsLeft = b
	return T
u:
	aD = 0
	br = m.G1
	if br == 2 {
		goto L
	}
	aE = aD
M:
	by = m.G1
	if by == 2 {
		goto N
	}
	aF = aD
O:
	bF = m.G1
	if bF == 0 {
		goto P
	}
	X = aE
Q:
	bH = m.G1
	aI = 0
	if base.B2i32(bH == aI)|base.B2i32(aF == aI) != 0 {
		goto R
	}
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
U:
	bU = m.G1
	if bU == 1 {
		z = U
		A = V
		B = W
		C = 2
		goto a
	}
	goto v
L:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aE = bx
	goto M
V:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aK
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = X
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aK
	goto U
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aF = bE
	goto O
P:
	bG = m.G0
	aG = bG - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	X = aH
	goto Q
R:
	aJ = 1
	m.StepsLeft = b - 1
	Fn6871(m, X, aJ)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == aJ {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	bX = Fn7194(m, y, d, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		z = y
		A = aL
		B = aM
		C = 3
		goto a
	}
	aN = bX
	goto z
A:
	m.StepsLeft = b
	return aN
}
func Fn7420(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, h, av, aw, H, i, n, I, q, J, j, k, bg, bh, bi int32
	var bj, bk, bl, bm, o, bn, bo, ax, r, e, bp, bq, ay, az, P, ai int32
	var s, br, K, aA, aj, ak, al, bs, aB, bt, bu, Q, R, bv, aC, bw int32
	var am, bx, by, S, l, bz, bA, bB, bC, bD, bE, bF, bG, T, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, aD, aE, bP, bQ, aF, bR, bS, bT, bU, bV int32
	var bW, aG, bX, bY, bZ, b0, b1, aH, aI, b2, g, b3, b4, U, b5, aJ int32
	var b6, b7, b8, b9, ca, V, cb, cc, cd, ce, an, ao, W, aK, cf, cg int32
	var ch, ci, cj, ck, cl, aL, cm, cn, L, ap, aq, co, aM, ar, cp, cq int32
	var aN, cr, cs, ct, cu, cv, cw, cx, X, cy, cz, cA, aO, cB, aP, cC int32
	var aQ, aR, aS, t, N, aT, p, aU, u, aV, cD, aW, cE, cF, aX, cG int32
	var cH, v, Y, w, cI, cJ, cK, as, cL, O, cM, aY, at, cN, cO, cP int32
	var aZ, au, cQ, Z, aa, ab, ac, ad, ae, af, ag, ah, cR, cS, cT, x int32
	var y, z, A, B, C, D, E, F, G, cU, cV, cW, cX, cY, cZ, f int32
	var c0, c1, c2 int32
	c = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	h = l0
	av = c
	aw = c
	H = c
	i = c
	n = c
	I = c
	q = c
	J = c
	j = c
	k = c
g:
	bg = m.G1
	if bg == 2 {
		goto h
	}
	o = c
i:
	bn = m.G1
	if bn == 0 {
		goto j
	}
	r = av
	e = aw
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	P = r
	ai = H
	s = I
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	ak = ai
	al = J
o:
	bs = m.G1
	aB = 0
	if base.B2i32(bs == aB)|base.B2i32(o == aB) != 0 {
		goto p
	}
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	Q = ak
	R = al
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	S = P
	l = q
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	g = n
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	U = S
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	aP = U
A:
	cC = m.G1
	if cC == 0 {
		goto B
	}
	aR = Q
	aS = s
	t = R
	N = j
C:
	aT = aP
	p = aR
	aU = i
	u = aS
	aV = k
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto E
	}
	v = aT
	Y = aU
	w = aV
F:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	as = Y
H:
	cL = m.G1
	if cL != 0 {
		goto I
	}
	O = base.B2i32(as == 0)
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	at = v
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
	aZ = at
N:
	au = aZ
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	Z = au
	aa = p
	ab = O
	ac = g
	ad = u
	ae = l
	af = t
	ag = N
	ah = w
b:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 5) != 0 {
		goto Q
	}
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 44
	a4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	be = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = a5
	av = bf
	aw = a6
	H = a7
	i = a8
	n = bb
	I = a9
	q = ba
	J = bc
	j = bd
	k = be
	goto g
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = G
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 44
	m.StepsLeft = b
	return 0
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	o = bm
	goto i
j:
	bo = m.G0
	ax = bo - 16
	m.G0 = ax
	r = base.B2i32(h == 0)
	e = ax
	goto k
l:
	if r != 0 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	if h&3 != 0 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq&31 != 12 {
		Z = r
		aa = H
		ab = i
		ac = n
		ad = I
		ae = q
		af = J
		ag = j
		ah = k
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+16)))
	az = ay & -2
	P = az
	ai = az
	s = ay
	goto m
n:
	K = ai
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = base.B2i32(K == 18012340)
	if K == 18012340 {
		Q = K
		R = aA
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aj != 0 {
		K = aj
		goto T
	}
	ak = aj
	al = aA
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, P, 18012340)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		x = P
		y = ak
		z = i
		A = n
		B = s
		C = q
		D = al
		E = j
		F = k
		G = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aC = h + 20
	if s&1 == 0 {
		goto U
	}
	am = aC
V:
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	S = by << 1
	l = am
	goto u
U:
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	am = bw
	goto V
v:
	bA = m.G1
	if bA == 2 {
		goto W
	}
	T = S
X:
	bH = m.G1
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	aD = 0
Z:
	if base.B2i32(bH == 0)|base.B2i32(aD == 0) != 0 {
		goto aa
	}
	aF = T
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = 1
	b2 = m.G1
	if b2 == aI {
		x = S
		y = Q
		z = i
		A = n
		B = s
		C = l
		D = R
		E = j
		F = k
		G = aI
		goto a
	}
	g = aH
	goto w
W:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	T = bG
	goto X
ad:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aE
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + aG
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aG
	aH = 0
	goto c
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aD = bO
	goto Z
aa:
	aE = 0
	m.StepsLeft = b - 1
	bP = Fn1339(m, aE, T)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ad
	}
	aF = bP
	goto ab
ac:
	aH = aF
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	U = b4
	goto y
z:
	aJ = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	an = U
	ao = 4235
	W = g
	aK = aJ
af:
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	aL = aJ
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	ap = ao
	aq = aK
aj:
	co = m.G1
	aM = 0
	if base.B2i32(co == aM)|base.B2i32(aL == aM) != 0 {
		goto ak
	}
	aN = W
al:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = m.G1
	if cB == 1 {
		x = U
		y = Q
		z = i
		A = g
		B = s
		C = l
		D = R
		E = j
		F = k
		G = 2
		goto a
	}
	aP = aO
	goto A
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+12))
	an = cb
	ao = cc
	W = cd
	aK = ce
	goto af
an:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ar
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aq
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aO = 0
	goto d
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aL = cl
	goto ah
ai:
	cn = m.G0
	L = cn - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	ap = L + 8
	aq = L
	goto aj
ak:
	ar = 0
	m.StepsLeft = b - 1
	cp = Fn5753(m, an, 3410, ar, ap, ar)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto an
	}
	aN = cp
	goto al
am:
	m.G0 = aq + 16
	aO = aN
	goto d
B:
	aQ = 0
	aR = aQ
	aS = aQ
	t = g + 12
	N = g + 20
	goto C
E:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW&8192 == 0 {
		goto ao
	}
	if p < int32(uint32(aW)>>15)&127 {
		aX = t
		goto e
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return h
e:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	cH = *(*int32)(unsafe.Add(a, uint32(aX+u)))
	v = cH
	Y = cG
	w = e + 8
	goto F
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if cE <= p {
		goto ap
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	aX = cF
	goto e
G:
	m.StepsLeft = b - 1
	cJ = Fn5738(m, Y, v, w)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		x = v
		y = p
		z = Y
		A = g
		B = u
		C = l
		D = t
		E = N
		F = w
		G = 3
		goto a
	}
	as = cJ
	goto H
I:
	O = as
	goto J
K:
	if O != 0 {
		au = v
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	at = aY
	goto L
M:
	m.StepsLeft = b - 1
	cO = Fn7052(m, 2, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		x = at
		y = p
		z = O
		A = g
		B = u
		C = l
		D = t
		E = N
		F = w
		G = 4
		goto a
	}
	aZ = cO
	goto N
P:
	aT = au
	p = p + 2
	aU = O
	u = u + 8
	aV = w
	goto D
Q:
	m.StepsLeft = b - 1
	Fn2296(m, h, 16822793)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		x = Z
		y = aa
		z = ab
		A = ac
		B = ad
		C = ae
		D = af
		E = ag
		F = ah
		G = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bf, bg, bh, bi, bj, d, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, c, Z, j, aJ, aK, aL, aa, q, aM, aN, r, bv, bw, bx int32
	var by, bz, bA, bB, J, bC, bD, ab, ac, ad, aO, aP, aQ, ae, aR, aS int32
	var v, K, k, af, L, w, bE, ag, N, aT, aU, ah, g, l, s, h int32
	var bF, aV, bG, aW, ai, O, aj, aX, aY, bH, x, P, Q, bI, aZ, bJ int32
	var bK, ak, bL, a0, R, al, am, bM, bN, a1, a2, an, y, z, S, n int32
	var o, t, bO, A, bP, T, a3, a4, U, i, p, u, bQ, bR, a5, ao int32
	var V, ap, a6, a7, bS, B, W, X, bT, bU, a8, bV, aq, bW, ar, Y int32
	var as, at, bX, au, av, aw, ax, ay, az, bY, C, D, E, F, G, H int32
	var I, bZ, a9, b0, b1, b2, b3, b4, b5, b6, ba, b7, b8, b9, ca, cb int32
	var cc, cd, bb, ce, cf, aA, cg, bc, bd, ch, ci, cj, ck, cl, cm, cn int32
	var co, be, cp, cq, cr, cs, ct, cu, cv, aB, aC, aD, aE, aF, aG, aH int32
	var aI, cw, cx, cy, cz, cA, cB, e, cC, cD, cE int32
	_ = ch
	f = 0
	bf = m.G1
	if bf == 2 {
		goto e
	}
	c = l0
	Z = l1
	j = l2
	aJ = f
	aK = f
	aL = f
	aa = f
	q = f
	aM = f
	aN = f
	r = f
f:
	bv = m.G1
	if bv == 2 {
		goto g
	}
	J = f
h:
	bC = m.G1
	if bC == 0 {
		goto i
	}
	v = Z
	K = aJ
	k = aK
	af = aL
	L = aM
	w = aN
j:
	bE = m.G1
	if bE == 0 {
		goto k
	}
	ah = v
	g = j
	l = K
	s = af
	h = aa
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	x = ah
	P = q
	Q = r
n:
	bI = m.G1
	aZ = 0
	if base.B2i32(bI == aZ)|base.B2i32(J == aZ) != 0 {
		goto o
	}
	ak = l
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
r:
	a0 = x
	R = ak
	al = P
	am = Q
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	a2 = a0
u:
	an = a2
	y = g
	z = R
	S = s
	n = h
	o = al
	t = am
c:
	bO = m.G1
	if bO != 0 {
		goto v
	}
	A = base.B2i32(k == 0)
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	U = A
	i = y
	p = z
	u = S
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	B = U
	W = n
	X = o
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(J == 1) != 0 {
		goto B
	}
	aq = p
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
E:
	ar = B
	Y = aq
	as = W
	at = X
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
H:
	au = ar
	av = i
	aw = Y
	ax = u
	ay = as
	az = at
d:
	bY = m.G1
	if bY == 0 {
		goto I
	}
	C = au
	D = av
	E = aw
	F = ax
	G = ay
	H = az
	I = t
a:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(J == 2) != 0 {
		goto J
	}
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	m.StepsLeft = b
	return
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 44
	bj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	br = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bk
	Z = bu
	j = bl
	aJ = bm
	aK = bn
	aL = bo
	aa = bp
	q = bq
	aM = br
	aN = bs
	r = bt
	goto f
b:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aI
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aH
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 44
	m.StepsLeft = b
	return
g:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	J = bB
	goto h
i:
	bD = m.G0
	ab = bD - 16
	m.G0 = ab
	ac = Z
	ad = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 15
	aP = ad + ab + aO
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac&aO)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	ae = ad - 1
	aR = int32(uint32(ac) >> 4)
	if aR != 0 {
		ac = aR
		ad = ae
		goto M
	}
	aS = 0 - ae
	v = base.B2i32(uint32(j) <= uint32(aS))
	K = aP
	k = ae
	af = aQ
	L = ab
	w = aS
	goto j
k:
	if v != 0 {
		an = v
		y = j
		z = K
		S = af
		n = aa
		o = q
		t = r
		goto c
	}
	ag = j + k
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(N^-1) < uint32(ag) {
		C = v
		D = j
		E = K
		F = N
		G = ag
		H = q
		I = r
		goto a
	}
	aT = k + (j + N)
	aU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = base.B2i32(uint32(aU) < uint32(aT))
	g = aT
	l = aU
	s = N
	h = ag
	goto l
m:
	if ah == 0 {
		goto N
	}
	aW = 1
	if uint32(l) <= uint32(aW) {
		goto O
	}
	ai = l
P:
	if 2 <= uint32(g) {
		goto Q
	}
	aX = ai
R:
	aY = c + 8
	bH = *(*int32)(unsafe.Add(a, uint32(aY)))
	x = aX
	P = aY
	Q = bH
	goto n
N:
	aV = c + 8
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	a0 = aV
	R = bG
	al = q
	am = r
	goto s
O:
	ai = aW
	goto P
Q:
	O = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O < 0 {
		C = O
		D = g
		E = l
		F = s
		G = h
		H = q
		I = r
		goto a
	}
	aj = O << 1
	if uint32(aj) < uint32(g) {
		O = aj
		goto S
	}
	aX = aj
	goto R
o:
	m.StepsLeft = b - 1
	bJ = Fn2883(m, Q, x, l)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aB = x
		aC = g
		aD = l
		aE = s
		aF = h
		aG = P
		aH = Q
		aI = 0
		goto b
	}
	ak = bJ
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = x
	*(*int32)(unsafe.Add(a, uint32(P))) = ak
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	bN = base.B2i32(h == 0)
	if h == 0 {
		an = bN
		y = g
		z = R
		S = s
		n = h
		o = al
		t = am
		goto c
	}
	a1 = R + s
	base.MemoryFill(m, a1, int32(48), h)
	a2 = a1
	goto u
v:
	A = an
	goto w
x:
	if A != 0 {
		au = A
		av = y
		aw = z
		ax = S
		ay = n
		az = o
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(T^-1) < uint32(w) {
		C = A
		D = y
		E = z
		F = T
		G = n
		H = o
		I = t
		goto a
	}
	a3 = T - k
	a4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	U = base.B2i32(uint32(a4) < uint32(a3))
	i = a3
	p = a4
	u = T
	goto y
z:
	if U == 0 {
		goto T
	}
	a5 = 1
	if uint32(p) <= uint32(a5) {
		goto U
	}
	ao = p
V:
	if 2 <= uint32(i) {
		goto W
	}
	a6 = ao
X:
	a7 = c + 8
	bS = *(*int32)(unsafe.Add(a, uint32(a7)))
	B = a6
	W = a7
	X = bS
	goto A
T:
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ar = U
	Y = bR
	as = n
	at = o
	goto F
U:
	ao = a5
	goto V
W:
	V = ao
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V < 0 {
		C = V
		D = i
		E = p
		F = u
		G = n
		H = o
		I = t
		goto a
	}
	ap = V << 1
	if uint32(ap) < uint32(i) {
		V = ap
		goto Y
	}
	a6 = ap
	goto X
B:
	m.StepsLeft = b - 1
	bU = Fn2883(m, X, B, p)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	bV = m.G1
	if bV == a8 {
		aB = B
		aC = i
		aD = p
		aE = u
		aF = W
		aG = X
		aH = t
		aI = a8
		goto b
	}
	aq = bU
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = B
	*(*int32)(unsafe.Add(a, uint32(W))) = aq
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if w == 0 {
		au = ar
		av = i
		aw = Y
		ax = u
		ay = as
		az = at
		goto d
	}
	base.MemoryCopy(m, Y+u, k+L+16, w)
	goto H
I:
	m.G0 = L + 16
	m.StepsLeft = b
	return
J:
	a9 = 0
	b0 = m.G1
	if b0 == 2 {
		goto Z
	}
	ba = a9
aa:
	b7 = m.G1
	if b7 == 2 {
		goto ab
	}
	bb = a9
ac:
	ce = m.G1
	if ce == 0 {
		goto ad
	}
	aA = ba
ae:
	cg = m.G1
	bc = 0
	if base.B2i32(cg == bc)|base.B2i32(bb == bc) != 0 {
		goto af
	}
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
ai:
	cu = m.G1
	if cu == 1 {
		aB = C
		aC = D
		aD = E
		aE = F
		aF = G
		aG = H
		aH = I
		aI = 2
		goto b
	}
	goto K
Z:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ba = b6
	goto aa
aj:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + be
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aA
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + be
	goto ai
ab:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	bb = cd
	goto ac
ad:
	cf = *(*int32)(unsafe.Add(a, _consts[42]))
	aA = cf
	goto ae
af:
	bd = 1
	m.StepsLeft = b - 1
	ch = Fn8092(m, 16963964, 33, bd, aA)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == bd {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var o, n, r, Q, R, S, T, U, V, aJ, aK, aL, aM, aN, aO, aP int32
	var W, aQ, aR, X, Y, s, B, e, C, aS, f, t, g, aT, aU, aV int32
	var Z, k, aa, aW, aX, aY, u, aZ, a0, a1, ab, p, D, ac, E, ad int32
	var a2, F, G, ae, af, ag, ah, ai, aj, ak, al, am, a3, an, v, ao int32
	var H, w, x, ap, q, y, I, l, J, a4, a5, aq, a6, a7, a8, a9 int32
	var ar, ba, K, L, N, z, O, bb, as, bc, bd, P, be, at, au, b int32
	var c, bf, A, bg, bh, bi, bj, bk, bl, bm, i, bn, bo, bp int32
	var bq, br int64
	j = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	o = l0
	n = l1
	r = l2
	Q = j
	R = j
	S = j
	T = j
	U = j
	V = j
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	W = j
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	s = Q
	B = T
	e = U
	C = V
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
	q = s
	y = R
	I = S
	l = B
	J = C
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	K = o
	L = n
	N = q
	z = l
	O = J
p:
	bb = m.G1
	as = 0
	if base.B2i32(bb == as)|base.B2i32(W == as) != 0 {
		goto q
	}
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	P = z
d:
	be = m.G1
	if be == 0 {
		goto t
	}
	at = y
	au = I
u:
	b = at
	c = au
a:
	bf = m.G1
	if bf == 0 {
		goto v
	}
w:
	A = c
c:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+32))
	o = aA
	n = aB
	r = aC
	Q = aD
	R = aI
	S = aE
	T = aF
	U = aG
	V = aH
	goto h
y:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 36
	m.StepsLeft = d
	return 0
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	W = aP
	goto j
k:
	aR = m.G0
	X = aR - 32
	m.G0 = X
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	s = n
	B = Y
	e = X
	C = base.B2i32(Y != 48)
	goto l
m:
	if C != 0 {
		p = s
		D = B
		goto e
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(s+24)))
	if t == f {
		goto z
	}
	g = 1
	aT = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if aT != g {
		b = f
		c = g
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if aU&8 != 0 {
		b = f
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if Z == 0 {
		b = f
		c = g
		goto a
	}
	k = Z
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aa != 11 {
		p = k
		D = aa
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if aW != 0 {
		b = f
		c = g
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if aX != 0 {
		b = f
		c = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k+36)))
	if aY != 0 {
		b = f
		c = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if u == 0 {
		b = f
		c = g
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if aZ != 1 {
		goto B
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	if a0&8 != 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ab != 0 {
		k = ab
		goto A
	}
	b = f
	c = g
	goto a
e:
	ac = *(*int32)(unsafe.Add(a, uint32(o+336)))
	E = 0
	if D != 86 {
		goto D
	}
	am = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	an = a3 & 1920
	if base.I32_popcnt(an) != am {
		b = E
		c = am
		goto a
	}
	v = 0
	switch base.I32_ctz(an) - 8 {
	case 0:
		ao = v
		H = ac
		goto f
	case 1:
		w = v
		x = 18019280
		goto b
	case 2:
		goto E
	default:
		A = v
		goto c
	}
z:
	b = f
	c = 1
	goto a
B:
	b = f
	c = g
	goto a
C:
	b = f
	c = g
	goto a
b:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	q = ap
	y = E
	I = w
	l = x
	J = base.B2i32(ap == 0)
	goto n
f:
	if H != 0 {
		w = ao
		x = H
		goto b
	}
	A = 0
	goto c
D:
	if D != 142 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ad == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p+40)))
	F = a2
	G = ad - 1
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	af = 0
	if ae < af {
		goto I
	}
	ag = 1
	if G != 0 {
		F = F + ag
		G = G - ag
		goto H
	}
I:
	ah = base.B2i32(af <= ae)
J:
	if ah != 0 {
		goto K
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	aj = ai & 4
	if aj != 0 {
		w = aj
		x = 18019280
		goto b
	}
	ak = 18019304
	if ai&8 != 0 {
		goto L
	}
	al = ac
M:
	ao = ak
	H = al
	goto f
F:
	b = E
	c = 1
	goto a
G:
	ah = 1
	goto J
K:
	A = 0
	goto c
L:
	al = ak
	goto M
E:
	w = v
	x = 18019304
	goto b
o:
	if J != 0 {
		P = l
		goto d
	}
	if q == l {
		P = l
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a5
	aq = 9
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q+aq))))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l+aq))))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ar = 8
	ba = *(*int32)(unsafe.Add(a, uint32(n+ar)))
	bq = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = br
	K = e + ar
	L = ba
	N = a9
	z = o + 276
	O = o + 4
	goto p
q:
	m.StepsLeft = d - 1
	Fn7502(m, O, z, L, N, 271, K, e)
	a = m.M
	d = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto y
	}
	goto r
s:
	b = y
	c = 2
	goto a
t:
	at = P
	au = 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	goto w
x:
	m.G0 = e + 32
	m.StepsLeft = d
	return A
}
func Fn7890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b3, b4, b5, b6, b7, u, b8, b9, ca, cb, cc, cd, ce, s, t int32
	var c, f, aM, ag, aN, cf, cg, ch, ci, cj, ck, cl, h, cm, cn, aO int32
	var d, K, co, aP, cp, cq, aQ, ah, aR, cr, cs, aS, e, L, ct, cu int32
	var aT, ai, cv, cw, cx, cy, cz, aU, cA, cB, w, aV, cC, cD, cE, cF int32
	var cG, cH, cI, aj, cJ, aW, N, aX, cK, O, cL, aY, cM, cN, ak, cO int32
	var A, aZ, cP, cQ, al, cR, cS, a0, cT, a1, cU, a2, a3, a4, cV, cW int32
	var cX, cY, cZ, c0, a5, c1, c2, c3, am, c4, P, c5, a6, B, i, c6 int32
	var c7, Q, R, c8, c9, a7, da, C, db, dc, D, dd, a8, de, S, df int32
	var dg, dh, di, dj, T, dk, dl, dm, dn, k, E, a9, ba, do, dp, dq int32
	var dr, ds, dt, du, an, dv, dw, bb, dx, bc, dy, bd, U, g, be, dz int32
	var F, dA, bf, dB, dC, ao, dD, dE, bg, ap, dF, bh, bi, dG, dH, aq int32
	var dI, bj, dJ, dK, bk, bl, bm, bn, dL, dM, dN, dO, dP, dQ, V, dR int32
	var dS, dT, bo, dU, ar, dV, dW, W, j, dX, dY, dZ, as, d0, bp, x int32
	var y, d1, G, d2, bq, br, d3, at, bs, d4, d5, bt, d6, d7, d8, X int32
	var d9, ea, eb, ec, ed, ee, bu, ef, eg, Y, au, eh, ei, ej, ek, el int32
	var em, en, av, eo, bv, ep, eq, aw, er, bw, es, et, bx, by, eu, ev int32
	var ew, ex, ey, ez, bz, eA, eB, eC, eD, eE, ax, eF, bA, bB, eG, ay int32
	var bC, eH, eI, bD, eJ, eK, eL, eM, eN, eO, eP, eQ, bE, eR, eS, Z int32
	var az, eT, eU, eV, eW, eX, eY, eZ, aA, e0, bF, e1, e2, aB, e3, bG int32
	var e4, e5, bH, bI, e6, e7, e8, e9, fa, fb, bJ, fc, fd, fe, ff, fg int32
	var bK, fh, bL, bM, fi, aC, bN, fj, fk, bO, fl, fm, fn, fo, aa, fp int32
	var fq, fr, aD, fs, bP, aE, aF, aG, ft, bQ, bR, fu, aH, bS, fv, fw int32
	var bT, fx, fy, fz, ab, fA, aI, fB, fC, fD, fE, fF, bU, fG, fH, H int32
	var bV, fI, fJ, fK, fL, fM, fN, fO, aJ, fP, fQ, bW, I, bX, fR, fS int32
	var bY, fT, fU, fV, fW, aK, fX, bZ, fY, fZ, b0, b1, f0, f1, f2, f3 int32
	var f4, f5, b2, f6, f7, f8, f9, ga, J, ac, ad, ae, af, gb, aL, gc int32
	var gd, l, n, o, p, q, r, ge, gf, gg, gh, gi, gj, v, gk, gl int32
	var gm int32
	z = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	s = l0
	t = l1
	c = l2
	f = l3
	aM = z
	ag = z
	aN = z
n:
	cf = m.G1
	if cf == 2 {
		goto o
	}
	h = z
p:
	cm = m.G1
	if cm == 0 {
		goto q
	}
	d = aM
	K = aN
r:
	co = m.G1
	if co == 0 {
		goto s
	}
	aS = z
	e = ag
	L = K
t:
	ct = m.G1
	if aS&base.B2i32(ct == 0) != 0 {
		B = s
		i = L
		goto d
	}
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(h == aT) != 0 {
		goto u
	}
	P = L
v:
	c5 = m.G1
	if c5 == 0 {
		goto w
	}
	B = s
	i = P
d:
	c6 = m.G1
	if c6 == 0 {
		goto x
	}
	Q = B
	R = t
y:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	C = Q
A:
	db = m.G1
	if db == 0 {
		goto B
	}
	D = R
C:
	dd = m.G1
	if D != 0 {
		goto D
	}
	a8 = 1
E:
	if a8 != 0 {
		goto F
	}
	bP = C
	aE = D
	aF = f
	aG = i
G:
	ft = m.G1
	if ft == 0 {
		goto H
	}
	ab = bP
I:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 7) != 0 {
		goto J
	}
K:
	ga = m.G1
	if ga == 0 {
		goto L
	}
	J = ab
	ac = aE
	ad = aF
	ae = e
	af = aG
b:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 8) != 0 {
		goto M
	}
N:
	gd = m.G1
	if gd == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 28
	b7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+24))
	s = b8
	t = b9
	c = ca
	f = cb
	aM = cc
	ag = ce
	aN = cd
	goto n
a:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = r
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 28
	m.StepsLeft = b
	return 0
o:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	h = cl
	goto p
q:
	cn = m.G0
	aO = cn - 16
	m.G0 = aO
	d = aO
	K = base.B2i32(s <= 0)
	goto r
s:
	if K != 0 {
		J = s
		ac = t
		ad = f
		ae = ag
		af = K
		goto b
	}
	aP = 2
	cp = *(*int32)(unsafe.Add(a, uint32(s<<(uint(aP)%32)+t-4)))
	cq = m.G0
	aQ = 16
	ah = cq - aQ
	m.G0 = ah
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aR
	cr = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	cs = Fn6861(m, cr)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + aQ
	aS = base.B2i32(cs == 0)
	e = cp
	L = aP
	goto t
u:
	ai = 0
	cv = m.G1
	if cv == 2 {
		goto P
	}
	w = e
	aV = ai
Q:
	cC = m.G1
	if cC == 2 {
		goto R
	}
	aj = ai
S:
	cJ = m.G1
	if cJ == 0 {
		goto T
	}
	N = aV
	aX = ai
U:
	cK = m.G1
	if cK == 0 {
		goto V
	}
	O = N
W:
	cL = m.G1
	aY = 0
	if base.B2i32(cL == aY)|base.B2i32(aj == aY) != 0 {
		goto X
	}
	ak = w
Y:
	cO = m.G1
	if cO == 0 {
		goto Z
	}
	A = ak
	aZ = O
aa:
	cP = m.G1
	if cP == 0 {
		goto ab
	}
	al = aZ
ac:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(aj == 1) != 0 {
		goto ad
	}
	a1 = A
ae:
	cU = m.G1
	if cU == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		l = s
		n = t
		o = f
		p = e
		q = L
		r = 0
		goto a
	}
	P = am
	goto v
P:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aU)))
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	w = cA
	aV = cB
	goto Q
e:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a4
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a2
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	am = 0
	goto c
R:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aj = cI
	goto S
T:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	N = aW
	aX = aW & 32768
	goto U
V:
	if aX != 0 {
		A = w
		aZ = N
		goto aa
	}
	O = int32(uint32(N)>>16) & 15
	goto W
X:
	m.StepsLeft = b - 1
	cM = Fn3019(m, w, O)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		a2 = w
		a3 = O
		a4 = 0
		goto e
	}
	ak = cM
	goto Y
Z:
	am = ak
	goto c
ab:
	cQ = *(*int32)(unsafe.Add(a, uint32(A+28)))
	al = cQ
	goto ac
ad:
	m.StepsLeft = b - 1
	cS = Fn3019(m, A, al)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cT = m.G1
	if cT == a0 {
		a2 = A
		a3 = al
		a4 = a0
		goto e
	}
	a1 = cS
	goto ae
af:
	am = a1
	goto c
w:
	a6 = s - 1
	if a6 != 0 {
		B = a6
		i = P
		goto d
	}
	J = 0
	ac = t
	ad = f
	ae = e
	af = P
	goto b
x:
	if B != 1 {
		J = B
		ac = t
		ad = f
		ae = e
		af = i
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = c7
	R = d + 12
	goto y
z:
	m.StepsLeft = b - 1
	c9 = Fn2424(m, 4286, Q, R)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	da = m.G1
	if da == a7 {
		l = Q
		n = R
		o = f
		p = e
		q = i
		r = a7
		goto a
	}
	C = c9
	goto A
B:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = dc
	goto C
D:
	a8 = dd
	goto E
F:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
	ar = C
ah:
	dV = m.G1
	if dV == 0 {
		goto ai
	}
	W = ar
	j = D
aj:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
	as = W
al:
	d0 = m.G1
	if d0 == 0 {
		goto am
	}
	x = f
	y = i
an:
	d1 = m.G1
	if d1 == 0 {
		goto ao
	}
	G = as
ap:
	d2 = m.G1
	if d2 == 0 {
		goto aq
	}
	X = G
ar:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 4) != 0 {
		goto as
	}
at:
	eE = m.G1
	if eE == 0 {
		goto au
	}
	ax = X
av:
	eF = m.G1
	if eF == 0 {
		goto aw
	}
ax:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 5) != 0 {
		goto ay
	}
az:
	fg = m.G1
	if fg == 0 {
		goto aA
	}
	bK = ax
aB:
	fh = m.G1
	if fh == 0 {
		goto aC
	}
	aa = bK
aD:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 6) != 0 {
		goto aE
	}
aF:
	fr = m.G1
	if fr == 0 {
		goto aG
	}
	aD = aa
aH:
	fs = m.G1
	if fs == 0 {
		goto aI
	}
	bP = aD
	aE = j
	aF = x
	aG = y
	goto G
ag:
	S = 0
	df = m.G1
	if df == 2 {
		goto aJ
	}
	k = c
	E = C
	a9 = S
	ba = S
aK:
	do = m.G1
	if do == 2 {
		goto aL
	}
	an = S
aM:
	dv = m.G1
	if dv == 0 {
		goto aN
	}
	U = a9
	g = ba
	be = S
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	F = E
aQ:
	dA = m.G1
	bf = 0
	if base.B2i32(dA == bf)|base.B2i32(an == bf) != 0 {
		goto aR
	}
	ao = U
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
aU:
	bg = F
	ap = ao
aV:
	dF = m.G1
	if dF == 0 {
		goto aW
	}
	bh = bg
	bi = ap
aX:
	dG = m.G1
	if dG == 0 {
		goto aY
	}
	aq = k
aZ:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(an == 1) != 0 {
		goto a0
	}
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dU = m.G1
	if dU == 1 {
		l = C
		n = D
		o = f
		p = e
		q = i
		r = 2
		goto a
	}
	ar = bo
	goto ah
aJ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(T)))
	dl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	k = dk
	E = dl
	a9 = dn
	ba = dm
	goto aK
g:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bn
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bm
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bo = 0
	goto f
aL:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	an = du
	goto aM
aN:
	dw = m.G0
	bb = dw - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	Fn7575(m, k, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn7579(m, k, 18009524, 3)
	a = m.M
	b = m.StepsLeft
	if dx != 0 {
		goto h
	}
	bc = int32(*(*int8)(unsafe.Add(a, _consts[92])))
	if 51 <= bc {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn7581(m, k)
	a = m.M
	b = m.StepsLeft
h:
	bd = 2
	U = bd
	g = bb
	be = base.B2i32(E != bd)
	goto aO
i:
	m.StepsLeft = b - 1
	Fn7582(m, k)
	a = m.M
	b = m.StepsLeft
	goto h
a3:
	if bc != 51 {
		goto i
	}
	dy = int32(*(*int8)(unsafe.Add(a, _consts[93])))
	if 50 < dy {
		goto i
	}
	goto a4
aP:
	if base.B2i32(be == 0)&base.B2i32(i == 2) != 0 {
		bg = E
		ap = U
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	F = g + 4
	goto aQ
aR:
	m.StepsLeft = b - 1
	dB = Fn2424(m, 4287, F, g)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bk = k
		bl = F
		bm = U
		bn = 0
		goto g
	}
	ao = dB
	goto aS
aT:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if dE != 0 {
		bh = F
		bi = ao
		goto aX
	}
	goto aU
aW:
	m.G0 = g + 16
	bo = ap
	goto f
aY:
	m.StepsLeft = b - 1
	Fn7570(m, k)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = dH
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2417(m, aq)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dJ = m.G1
	if dJ == bj {
		bk = aq
		bl = bh
		bm = bi
		bn = bj
		goto g
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	dW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	W = d + 8
	j = dW
	goto aj
ak:
	m.StepsLeft = b - 1
	dY = Fn7845(m, j, W)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		l = W
		n = j
		o = f
		p = e
		q = i
		r = 3
		goto a
	}
	as = dY
	goto al
am:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = base.B2i32(bp == 0)
	y = bp
	goto an
ao:
	if x != 0 {
		aD = as
		goto aH
	}
	G = y - 1
	goto ap
aq:
	switch G {
	case 0:
	case 1:
		ax = G
		goto av
	default:
		bK = G
		goto aB
	}
	bq = 0
	br = c + 32
	d3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if d3 != 0 {
		goto a5
	}
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2888(m, d7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, _consts[64]))
	X = d8
	goto ar
a5:
	at = bq
	bs = bq
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+at+4)))
	m.StepsLeft = b - 1
	Fn2888(m, d5)
	a = m.M
	b = m.StepsLeft
	bt = bs + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(bt) < uint32(d6) {
		at = at + 12
		bs = bt
		goto a7
	}
	goto a6
as:
	ea = m.G1
	if ea == 2 {
		goto a8
	}
	Y = X
	au = j
a9:
	eh = m.G1
	if eh == 2 {
		goto ba
	}
	av = 0
bb:
	eo = m.G1
	bv = 0
	if base.B2i32(eo == bv)|base.B2i32(av == bv) != 0 {
		goto bc
	}
	aw = Y
bd:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(av == 1) != 0 {
		goto be
	}
bf:
	et = m.G1
	if et == 0 {
		goto bg
	}
bh:
	eD = m.G1
	if eD == 1 {
		l = X
		n = j
		o = x
		p = e
		q = y
		r = 4
		goto a
	}
	goto at
a8:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 8
	ee = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bu)))
	eg = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Y = ef
	au = eg
	goto a9
j:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = by
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bx
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = au
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	goto bh
ba:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	av = en
	goto bb
bc:
	m.StepsLeft = b - 1
	ep = Fn2368(m, Y, au)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		bx = Y
		by = 0
		goto j
	}
	aw = ep
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2398(m, aw)
	a = m.M
	b = m.StepsLeft
	bw = 1
	es = m.G1
	if es == bw {
		bx = aw
		by = bw
		goto j
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bA = 0
	bB = c + 32
	eG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if eG != 0 {
		goto bi
	}
bj:
	eK = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2888(m, eK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	goto ax
bi:
	ay = bA
	bC = bA
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+36)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+ay+4)))
	m.StepsLeft = b - 1
	Fn2888(m, eI)
	a = m.M
	b = m.StepsLeft
	bD = bC + 1
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(bD) < uint32(eJ) {
		ay = ay + 12
		bC = bD
		goto bk
	}
	goto bj
ay:
	eM = m.G1
	if eM == 2 {
		goto bl
	}
	Z = 31
	az = j
bm:
	eT = m.G1
	if eT == 2 {
		goto bn
	}
	aA = 0
bo:
	e0 = m.G1
	bF = 0
	if base.B2i32(e0 == bF)|base.B2i32(aA == bF) != 0 {
		goto bp
	}
	aB = Z
bq:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(aA == 1) != 0 {
		goto br
	}
bs:
	e5 = m.G1
	if e5 == 0 {
		goto bt
	}
bu:
	ff = m.G1
	if ff == 1 {
		l = ax
		n = j
		o = x
		p = e
		q = y
		r = 5
		goto a
	}
	goto az
bl:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(bE)))
	eS = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Z = eR
	az = eS
	goto bm
k:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bI
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bH
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = az
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	goto bu
bn:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aA = eZ
	goto bo
bp:
	m.StepsLeft = b - 1
	e1 = Fn2368(m, Z, az)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		bH = Z
		bI = 0
		goto k
	}
	aB = e1
	goto bq
br:
	m.StepsLeft = b - 1
	Fn2398(m, aB)
	a = m.M
	b = m.StepsLeft
	bG = 1
	e4 = m.G1
	if e4 == bG {
		bH = aB
		bI = bG
		goto k
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bL = 0
	bM = c + 32
	fi = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fi != 0 {
		goto bv
	}
bw:
	fm = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2888(m, fm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = fn
	fo = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = fo
	goto aD
bv:
	aC = bL
	bN = bL
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+36)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+aC+4)))
	m.StepsLeft = b - 1
	Fn2888(m, fk)
	a = m.M
	b = m.StepsLeft
	bO = bN + 1
	fl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(bO) < uint32(fl) {
		aC = aC + 12
		bN = bO
		goto bx
	}
	goto bw
aE:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 16808510, d)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		l = aa
		n = j
		o = x
		p = e
		q = y
		r = 6
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.G0 = d + 16
	m.StepsLeft = b
	return aD
H:
	bQ = 0
	bR = c + 32
	fu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if fu != 0 {
		goto by
	}
bz:
	fy = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2888(m, fy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = fz
	goto I
by:
	aH = bQ
	bS = bQ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c+36)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+aH+4)))
	m.StepsLeft = b - 1
	Fn2888(m, fw)
	a = m.M
	b = m.StepsLeft
	bT = bS + 1
	fx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(bT) < uint32(fx) {
		aH = aH + 12
		bS = bT
		goto bA
	}
	goto bz
J:
	aI = 0
	fB = m.G1
	if fB == 2 {
		goto bB
	}
	H = ab
	bV = aI
bC:
	fI = m.G1
	if fI == 2 {
		goto bD
	}
	aJ = aI
bE:
	fP = m.G1
	if fP == 0 {
		goto bF
	}
	I = bV
	bX = aI
bG:
	fR = m.G1
	if fR == 0 {
		goto bH
	}
bI:
	fS = m.G1
	bY = 0
	if base.B2i32(fS == bY)|base.B2i32(aJ == bY) != 0 {
		goto bJ
	}
bK:
	fU = m.G1
	if fU == 0 {
		goto bL
	}
bM:
	fV = m.G1
	if fV == 0 {
		goto bN
	}
	aK = I
bO:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aJ == 1) != 0 {
		goto bP
	}
bQ:
	fZ = m.G1
	if fZ == 0 {
		goto bR
	}
bS:
	f9 = m.G1
	if f9 == 1 {
		l = ab
		n = aE
		o = aF
		p = e
		q = aG
		r = 7
		goto a
	}
	goto K
bB:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(bU)))
	fH = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	H = fG
	bV = fH
	goto bC
l:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = b1
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = H
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	goto bS
bD:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aJ = fO
	goto bE
bF:
	fQ = m.G0
	bW = fQ - 16
	m.G0 = bW
	I = bW
	bX = base.B2i32(4294967287 < uint32(H-9))
	goto bG
bH:
	if bX != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2289(m, 16882316, I)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		b0 = I
		b1 = 0
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	fW = Fn2403(m)
	a = m.M
	b = m.StepsLeft
	aK = fW
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn2418(m, aK, H)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fY = m.G1
	if fY == bZ {
		b0 = aK
		b1 = bZ
		goto l
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aL = 1
	m.StepsLeft = b - 1
	Fn6875(m, J, aL, aL)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == aL {
		l = J
		n = ac
		o = ad
		p = ae
		q = af
		r = 8
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bl, bm, bn, bo, bp, u, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, G, E, H, v, y, z, A, B, X, I, bA, bB, bC, bD, bE int32
	var bF, bG, e, bH, ar, as, bI, bJ, bK, bL, bM, bN, bO, Y, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, at, au, bX, bY, av, bZ, b0, b1, b2, b3 int32
	var b4, aw, b5, b6, b7, b8, b9, ax, ca, d, cb, ay, cc, cd, ce, cf int32
	var cg, J, ch, ci, cj, ck, cl, Z, aa, ab, ac, ad, cm, cn, co, cp int32
	var cq, cr, cs, ae, ct, az, cu, cv, O, cw, aA, cx, cy, aB, aC, cz int32
	var cA, cB, cC, cD, cE, K, cF, cG, cH, aD, aE, cI, c, cJ, cK, cL int32
	var r, cM, cN, cO, cP, af, cQ, cR, cS, P, cT, aF, cU, cV, cW, cX int32
	var cY, aG, cZ, c0, Q, aH, c1, ag, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var aI, da, db, ah, dc, aJ, aK, aL, dd, de, aM, df, dg, dh, di, dj int32
	var dk, aN, dl, dm, dn, aO, do, s, dp, dq, dr, R, f, ds, aP, dt int32
	var du, dv, dw, dx, aQ, dy, dz, S, aR, dA, dB, dC, dD, dE, dF, dG int32
	var aS, dH, dI, ai, dJ, aT, dK, dL, aU, dM, dN, dO, dP, dQ, dR, dS int32
	var aV, dT, dU, dV, aW, dW, t, dX, aj, dY, dZ, aX, T, L, ak, d0 int32
	var aY, d1, d2, d3, d4, d5, aZ, d6, d7, U, a0, d8, d9, ea, eb, ec int32
	var ed, ee, a1, ef, eg, al, eh, a2, ei, ej, a3, ek, el, em, en, eo int32
	var ep, eq, a4, er, es, et, a5, eu, x, ev, a6, a7, N, am, ew, a8 int32
	var ex, ey, ez, eA, eB, a9, eC, eD, V, ba, eE, eF, eG, eH, eI, eJ int32
	var eK, bb, eL, eM, an, eN, bc, eO, eP, bd, eQ, eR, eS, eT, eU, eV int32
	var eW, be, eX, eY, eZ, bf, e0, C, e1, e2, e3, D, e4, e5, e6, e7 int32
	var e8, e9, fa, W, fb, fc, ao, fd, fe, ff, bg, fg, fh, bh, ap, bi int32
	var bj, aq, bk, g, h, i, j, k, l, n, o, p, q, fi, fj, fk int32
	var fl, fm, fn, w, fo, fp, fq int32
	F = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	G = l0
	E = l1
	H = l2
	v = l3
	y = l4
	z = F
	A = F
	B = F
	X = F
	I = F
l:
	bA = m.G1
	if bA == 2 {
		goto m
	}
	e = F
n:
	bH = m.G1
	ar = 0
	if base.B2i32(bH == ar)|base.B2i32(e == ar) != 0 {
		goto o
	}
	d = X
p:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	c = H
r:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
	r = I
t:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	af = E
x:
	cQ = m.G1
	if cQ == 0 {
		goto y
	}
	P = af
z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
	s = y
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	R = P
	f = v
D:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 5) != 0 {
		goto E
	}
	t = R
F:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	T = z
	L = A
	ak = B
H:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 6) != 0 {
		goto I
	}
	x = T
J:
	ev = m.G1
	if ev == 0 {
		goto K
	}
	N = L
	am = ak
L:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 7) != 0 {
		goto M
	}
	C = am
N:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 8) != 0 {
		goto O
	}
	D = N
P:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 9) != 0 {
		goto Q
	}
R:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 10) != 0 {
		goto S
	}
T:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 11) != 0 {
		goto U
	}
	W = t
V:
	fb = m.G1
	if fb == 0 {
		goto W
	}
	ao = x
X:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 12) != 0 {
		goto Y
	}
	bg = W
Z:
	fg = m.G1
	if fg == 0 {
		goto aa
	}
b:
	fh = m.G1
	if fh == 0 {
		goto ab
	}
ac:
	m.StepsLeft = b
	return
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 40
	bp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+32))
	by = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = bq
	E = bz
	H = br
	v = bs
	y = bt
	z = bu
	A = bv
	B = bw
	X = bx
	I = by
	goto l
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = q
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = p
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 40
	m.StepsLeft = b
	return
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	e = bG
	goto n
o:
	as = 0
	bI = m.G1
	if bI == 2 {
		goto ad
	}
	Y = as
ae:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto af
	}
	at = as
ag:
	if base.B2i32(bP == 0)|base.B2i32(at == 0) != 0 {
		goto ah
	}
	av = Y
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ca = m.G1
	if ca == 1 {
		g = E
		h = H
		i = v
		j = y
		k = z
		l = A
		n = B
		o = X
		p = I
		q = 0
		goto a
	}
	d = ax
	goto p
ad:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	Y = bO
	goto ae
ak:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aw
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = Y
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + aw
	ax = 0
	goto c
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	at = bW
	goto ag
ah:
	au = 1
	m.StepsLeft = b - 1
	bX = Fn2751(m, au, 12)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == au {
		goto ak
	}
	av = bX
	goto ai
aj:
	ax = av
	goto c
q:
	ay = 0
	cc = m.G1
	if cc == 2 {
		goto al
	}
	Z = d
	aa = E
	ab = H
	ac = v
	ad = ay
am:
	cm = m.G1
	if cm == 2 {
		goto an
	}
	ae = ay
ao:
	ct = m.G1
	az = 0
	if base.B2i32(ct == az)|base.B2i32(ae == az) != 0 {
		goto ap
	}
	O = ad
aq:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ae == 1) != 0 {
		goto ar
	}
as:
	cy = m.G1
	if cy == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	cI = m.G1
	if cI == aE {
		g = E
		h = H
		i = v
		j = y
		k = z
		l = A
		n = B
		o = d
		p = I
		q = aE
		goto a
	}
	c = aD
	goto r
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	ci = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(J)+16))
	Z = ch
	aa = ci
	ab = cj
	ac = ck
	ad = cl
	goto am
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aC
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(K))) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aB
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	aD = 0
	goto d
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ae = cs
	goto ao
ap:
	m.StepsLeft = b - 1
	cu = Fn2867(m, 576)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aB = ad
		aC = 0
		goto e
	}
	O = cu
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7633(m, Z, O, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cx = m.G1
	if cx == aA {
		aB = O
		aC = aA
		goto e
	}
	goto as
at:
	aD = O
	goto d
s:
	m.StepsLeft = b - 1
	cK = Fn7640(m, c)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = E
		h = c
		i = v
		j = y
		k = z
		l = A
		n = B
		o = d
		p = I
		q = 2
		goto a
	}
	r = cK
	goto t
u:
	m.StepsLeft = b - 1
	Fn7892(m, G, c, v, y)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = E
		h = c
		i = v
		j = y
		k = z
		l = A
		n = B
		o = d
		p = r
		q = 3
		goto a
	}
	goto v
w:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	af = cP
	goto x
y:
	if af != 0 {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+336)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	P = cS
	goto z
A:
	aF = 0
	cU = m.G1
	if cU == 2 {
		goto au
	}
	Q = P
	aH = aF
av:
	c1 = m.G1
	if c1 != 0 {
		goto aw
	}
	ag = 0
ax:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto ay
	}
	aI = aF
az:
	if base.B2i32(c2 == 0)|base.B2i32(aI == 0) != 0 {
		goto aA
	}
	ah = Q
aB:
	dc = m.G1
	if dc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	do = m.G1
	if do == 1 {
		g = P
		h = c
		i = v
		j = y
		k = z
		l = A
		n = B
		o = d
		p = r
		q = 4
		goto a
	}
	s = aO
	goto B
aD:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Q
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ag
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	aO = 0
	goto f
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Q = cZ
	aH = c0
	goto av
aw:
	ag = aH
	goto ax
ay:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aI = c9
	goto az
aA:
	m.StepsLeft = b - 1
	da = Fn1844(m, Q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aD
	}
	ah = da
	goto aB
aC:
	aJ = 0
	if aJ < ah {
		goto aE
	}
	aK = aJ
aF:
	aL = aK & 16777215
	dd = *(*int32)(unsafe.Add(a, _consts[20]))
	if aL < dd {
		goto aG
	}
	aM = ag
aH:
	aO = aM
	goto f
aE:
	aK = ah
	goto aF
aG:
	de = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[21])))
	aM = de
	goto aH
C:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(v+50))))
	dr = *(*int32)(unsafe.Add(a, uint32(c+216)))
	R = dr
	f = dq
	goto D
E:
	aP = 0
	dt = m.G1
	if dt == 2 {
		goto aI
	}
	S = R
	aR = aP
aJ:
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	aS = aP
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	ai = aR
aN:
	dJ = m.G1
	aT = 0
	if base.B2i32(dJ == aT)|base.B2i32(aS == aT) != 0 {
		goto aO
	}
	aU = S
aP:
	dM = m.G1
	if dM == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dW = m.G1
	if dW == 1 {
		g = R
		h = c
		i = f
		j = s
		k = z
		l = A
		n = B
		o = d
		p = r
		q = 5
		goto a
	}
	t = aW
	goto F
aI:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dz = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	S = dy
	aR = dz
	goto aJ
aR:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = S
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ai
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	aW = 0
	goto g
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aS = dG
	goto aL
aM:
	dI = *(*int32)(unsafe.Add(a, _consts[37]))
	ai = dI
	goto aN
aO:
	m.StepsLeft = b - 1
	dK = Fn1339(m, ai, S)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aR
	}
	aU = dK
	goto aP
aQ:
	aW = aU
	goto g
G:
	aj = *(*int32)(unsafe.Add(a, uint32(c+240)))
	dY = base.B2i32(aj == 0)
	if aj == 0 {
		goto aS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+216)))
	aX = dZ
aT:
	T = aX
	L = aj
	ak = dY
	goto H
aS:
	aX = 0
	goto aT
I:
	aY = 0
	d1 = m.G1
	if d1 == 2 {
		goto aU
	}
	U = T
	a0 = aY
aV:
	d8 = m.G1
	if d8 == 2 {
		goto aW
	}
	a1 = aY
aX:
	ef = m.G1
	if ef == 0 {
		goto aY
	}
	al = a0
aZ:
	eh = m.G1
	a2 = 0
	if base.B2i32(eh == a2)|base.B2i32(a1 == a2) != 0 {
		goto a0
	}
	a3 = U
a1:
	ek = m.G1
	if ek == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eu = m.G1
	if eu == 1 {
		g = t
		h = c
		i = f
		j = s
		k = T
		l = L
		n = ak
		o = d
		p = r
		q = 6
		goto a
	}
	x = a5
	goto J
aU:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	U = d6
	a0 = d7
	goto aV
a3:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = U
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = al
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	a5 = 0
	goto h
aW:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	a1 = ee
	goto aX
aY:
	eg = *(*int32)(unsafe.Add(a, _consts[37]))
	al = eg
	goto aZ
a0:
	m.StepsLeft = b - 1
	ei = Fn1339(m, al, U)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto a3
	}
	a3 = ei
	goto a1
a2:
	a5 = a3
	goto h
K:
	a6 = L + 1
	if L != 0 {
		goto a4
	}
	a7 = 0
a5:
	N = a7
	am = a6
	goto L
a4:
	a7 = a6
	goto a5
M:
	a8 = 0
	ex = m.G1
	if ex == 2 {
		goto a6
	}
	V = N
	ba = a8
a7:
	eE = m.G1
	if eE == 2 {
		goto a8
	}
	bb = a8
a9:
	eL = m.G1
	if eL == 0 {
		goto ba
	}
	an = ba
bb:
	eN = m.G1
	bc = 0
	if base.B2i32(eN == bc)|base.B2i32(bb == bc) != 0 {
		goto bc
	}
	bd = V
bd:
	eQ = m.G1
	if eQ == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = N
		n = am
		o = d
		p = r
		q = 7
		goto a
	}
	C = bf
	goto N
a6:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(a9)))
	eD = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	V = eC
	ba = eD
	goto a7
bf:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(be))) = V
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = an
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	bf = 0
	goto i
a8:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bb = eK
	goto a9
ba:
	eM = *(*int32)(unsafe.Add(a, _consts[37]))
	an = eM
	goto bb
bc:
	m.StepsLeft = b - 1
	eO = Fn1339(m, an, V)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bf
	}
	bd = eO
	goto bd
be:
	bf = bd
	goto i
O:
	m.StepsLeft = b - 1
	e2 = Fn7863(m, c, s, t, x, C, f)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = N
		n = C
		o = d
		p = r
		q = 8
		goto a
	}
	D = e2
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7896(m, c, t, D, f)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = D
		n = C
		o = d
		p = r
		q = 9
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn7897(m, c, t, x, C, f)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = D
		n = C
		o = d
		p = r
		q = 10
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	e9 = Fn7864(m, c, r, s, D, f)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		g = t
		h = c
		i = f
		j = s
		k = x
		l = D
		n = C
		o = d
		p = r
		q = 11
		goto a
	}
	W = e9
	goto V
W:
	fc = *(*int32)(unsafe.Add(a, _consts[94]))
	ao = fc
	goto X
Y:
	m.StepsLeft = b - 1
	fe = Fn7898(m, ao, c, W, s, D, f)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		g = W
		h = c
		i = f
		j = s
		k = ao
		l = D
		n = C
		o = d
		p = r
		q = 12
		goto a
	}
	bg = fe
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_u(bg) << 32
	goto b
ab:
	m.StepsLeft = b - 1
	Fn7474(m, c+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7454(m, c+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7454(m, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh != 0 {
		goto bg
	}
bh:
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bj != 0 {
		goto bi
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, d)
	a = m.M
	b = m.StepsLeft
	goto ac
bg:
	ap = bh
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn2888(m, ap)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		ap = bi
		goto bj
	}
	goto bh
bi:
	aq = bj
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	Fn2888(m, aq)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		aq = bk
		goto bk
	}
	goto j
	goto j
}
func Fn8102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ax, ay, az, aA, aB, c, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, h, j, k, l, B, C, S, T, U, V, W int32
	var X, Y, Z, aQ, aR, aS, aT, aU, aV, aW, s, aX, aY, D, E, g int32
	var aZ, aa, ab, ac, F, t, G, H, u, n, ad, ae, a0, af, ag, ah int32
	var a1, o, i, I, a2, ai, a3, a4, J, a5, a6, p, aj, a7, a8, ak int32
	var a9, v, ba, bb, al, K, bc, bd, be, w, bf, bg, L, am, an, x int32
	var bh, ao, q, bi, ap, y, aq, ar, e, as, z, bj, at, r, N, au int32
	var O, P, A, av, bk, aw, bl, Q, R, bm, bn, bo, bp, bq, br, d int32
	var bs, bt, bu int32
	f = 0
	ax = m.G1
	if ax == 2 {
		goto c
	}
	h = l0
	j = l1
	k = l2
	l = l3
	B = l4
	C = l5
	S = f
	T = f
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
d:
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	s = f
f:
	aX = m.G1
	if aX == 0 {
		goto g
	}
	E = S
	g = X
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	aa = E
	ab = U
	ac = V
	F = Z
j:
	t = B
	G = aa
	H = T
	u = ab
	n = ac
	ad = W
	ae = Y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	o = G
	i = ad
	I = ae
m:
	a2 = m.G1
	ai = 0
	if base.B2i32(a2 == ai)|base.B2i32(s == ai) != 0 {
		goto n
	}
	J = H
o:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto p
	}
	p = base.B2i32(J < 0)
q:
	if p != 0 {
		goto r
	}
	aj = 1
s:
	if aj != 0 {
		goto t
	}
	K = p
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
	w = K
w:
	bf = m.G1
	if bf == 0 {
		goto x
	}
	ao = n
y:
	q = ao
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
a:
	bl = m.G1
	if bl == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
c:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 56
	aB = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aC
	j = aP
	k = aD
	l = aE
	B = aF
	C = aG
	S = aH
	T = aI
	U = aJ
	V = aK
	W = aL
	X = aM
	Y = aN
	Z = aO
	goto d
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = R
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 56
	m.StepsLeft = b
	return
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	s = aW
	goto f
g:
	aY = m.G0
	D = aY - 496
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	E = base.B2i32(B <= 1)
	g = D
	goto h
i:
	if E != 0 {
		goto a
	}
	aa = h
	ab = g | 4
	ac = 1
	F = 0 - j
	goto j
l:
	af = G + F
	ag = 2
	ah = t - ag
	a1 = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(ag)%32)+C)))
	o = af
	i = af - a1
	I = ah
	goto m
n:
	m.StepsLeft = b - 1
	a3 = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, i, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		Q = H
		R = 0
		goto b
	}
	J = a3
	goto o
p:
	p = J
	goto q
r:
	aj = a5
	goto s
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 1) != 0 {
		goto D
	}
	v = p
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	al = v
G:
	K = al
	goto u
D:
	m.StepsLeft = b - 1
	a8 = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, o, l)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a9 = m.G1
	if a9 == ak {
		Q = p
		R = ak
		goto b
	}
	v = a8
	goto E
F:
	bb = base.B2i32(0 <= v)
	if 0 <= v {
		q = n
		goto z
	}
	al = bb
	goto G
v:
	m.StepsLeft = b - 1
	bd = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, o, l)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		Q = K
		R = 2
		goto b
	}
	w = bd
	goto w
x:
	bg = base.B2i32(0 <= w)
	if 0 <= w {
		goto H
	}
	L = o
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	am = 1
	an = n + am
	if 0 <= w {
		goto J
	}
	x = I
K:
	bh = base.B2i32(1 < x)
	if 1 < x {
		t = x
		G = L
		H = bg
		u = u + 4
		n = an
		ad = i
		ae = bh
		goto k
	}
	ao = an
	goto y
H:
	L = i
	goto I
J:
	x = t - am
	goto K
A:
	if uint32(q) < 2 {
		goto a
	}
	ap = g + q<<2
	*(*int32)(unsafe.Add(a, uint32(ap))) = g + 240
	if j == 0 {
		goto a
	}
	y = j
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = 256
	if uint32(ar) <= uint32(y) {
		goto M
	}
	e = y
N:
	as = 0
	z = base.B2i32(e == as)
	if z == as {
		goto O
	}
P:
	at = q & -2
	r = g
	N = aq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = r + 4
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	if z == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(r))) = e + N
	P = r + 8
	A = *(*int32)(unsafe.Add(a, uint32(P)))
	if z == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(au))) = e + O
	av = at - 2
	if av != 0 {
		at = av
		r = P
		N = A
		goto Q
	}
	if q&1 != 0 {
		goto V
	}
W:
	aw = y - e
	if aw != 0 {
		y = aw
		goto L
	}
	goto a
M:
	e = ar
	goto N
O:
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	base.MemoryCopy(m, bj, aq, e)
	goto P
R:
	base.MemoryCopy(m, N, O, e)
	goto S
T:
	base.MemoryCopy(m, O, A, e)
	goto U
V:
	if z == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(P))) = e + A
	goto W
X:
	bk = *(*int32)(unsafe.Add(a, uint32(r+12)))
	base.MemoryCopy(m, A, bk, e)
	goto Y
B:
	m.G0 = g + 496
	goto C
}
