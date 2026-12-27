package p80

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p70"
	"math"
	"unsafe"
)

func Fn91(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, fa, fb, fc, fd, fe, y, ff, fg, fh, fi, fj, fk, fl, q, cF int32
	var cG, cH, O, P, Q, fm, fn, fo, fp, fq, fr, fs, d, ft, fu, bk int32
	var aq, w, c, fv, cI, cJ, fw, cK, cL, bl, R, S, fx, T, cM, bm int32
	var bn, bo, fy, cN, fz, fA, cO, z, fB, cP, cQ, fC, cR, fD, r, bp int32
	var fE, fF, fG, cS, fH, cT, cU, bq, G, A, H, fI, U, ar, fJ, V int32
	var fK, fL, fM, fN, fO, B, fP, fQ, fR, fS, fT, fU, fV, br, W, bs int32
	var cV, cW, as, at, fW, fX, fY, fZ, f0, f1, f2, au, f3, f4, cX, av int32
	var aw, f5, f6, ax, f7, cY, cZ, f8, f9, X, ga, c0, ay, gb, c1, gc int32
	var c2, gd, I, ge, c3, gf, c4, bt, bu, gg, gh, gi, bv, gj, bw, bx int32
	var by, bz, bA, gk, gl, gm, gn, gp, gq, C, gr, gs, gt, c5, c6, gu int32
	var bB, gv, bC, bD, gw, bE, c7, c8, c9, da, Y, gx, db, dc, dd, de int32
	var df, az, bF, e, gy, bG, dg, gz, Z, aA, aB, gA, dh, gB, gC, gD int32
	var bH, gE, gF, di, aa, bI, gG, dj, dk, gH, dl, dm, dn, do, dp, dq int32
	var gI, gJ, dr, o, J, ds, dt, du, gK, gL, gM, dv, gN, gO, aC, D int32
	var ab, gP, dw, gQ, gR, dx, dy, dz, aD, ac, bJ, bK, gS, bL, gT, gU int32
	var gV, gW, gX, aE, gY, gZ, g0, g1, E, aF, dA, bM, g2, g3, g4, g5 int32
	var g6, g7, g8, bN, g9, ha, aG, hb, dB, hc, hd, t, he, bO, hf, hg int32
	var dC, hh, hi, dD, hj, dE, dF, dG, hk, hl, hm, hn, ho, hp, aH, hq int32
	var hr, hs, bP, ht, s, hu, dH, dI, dJ, hv, aI, bQ, aJ, hw, hx, dK int32
	var hy, bR, bS, hz, hA, ad, hB, dL, aK, aL, hC, aM, hD, dM, hE, hF int32
	var hG, hH, hI, aN, hJ, hK, hL, hM, aO, bT, bU, bV, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, dN, dO, hV, hW, dP, hX, hY, hZ, h0, h1, h2, h3 int32
	var aP, h4, h5, h6, dQ, h7, bW, h8, aQ, h9, bX, dR, ia, ae, bY, aR int32
	var ib, ic, aS, id, ie, ig, bZ, ih, ii, dS, af, b0, ij, dT, dU, ik int32
	var dV, b1, il, dW, dX, b2, b3, b4, im, dY, in, dZ, b5, K, u, io int32
	var aT, ip, iq, ir, is, it, aU, iu, iv, iw, ix, p, d0, b6, ag, iy int32
	var iz, iA, iB, iC, iD, iE, aV, iF, aW, iG, iH, d1, aX, aY, iI, d2 int32
	var iJ, iK, v, iL, aZ, iM, iN, d3, a0, a1, iO, iP, d4, iQ, d5, iR int32
	var iS, d6, d7, d8, d9, ea, iT, eb, ec, ed, ee, iU, iV, b7, iW, iX int32
	var iY, b8, b9, ca, cb, cc, iZ, i0, i1, i2, i3, i4, a2, i5, i6, i7 int32
	var ef, i8, n, i9, eg, ja, jb, L, jc, jd, je, eh, jf, ei, a3, jg int32
	var a4, jh, ji, ej, jj, cd, ek, jk, ce, a5, a6, jl, jm, el, jn, cf int32
	var cg, jo, jp, ah, jq, em, a7, a8, jr, a9, js, en, jt, ju, jv, jw int32
	var jx, ba, jy, jz, jA, jB, bb, ch, ci, cj, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, eo, ep, jK, jL, eq, jM, jN, jO, jP, jQ, jR, jS, bc, jT int32
	var jU, jV, er, jW, ck, jX, bd, jY, cl, es, jZ, cm, ai, be, j0, j1 int32
	var bf, j2, j3, j4, cn, j5, j6, et, co, aj, j7, eu, ev, j8, ew, cp int32
	var j9, ex, ey, ez, eA, eB, eC, eD, eE, eF, ka, eG, cq, eH, cr, ak int32
	var kb, eI, eJ, kc, bg, kd, eK, eL, eM, ke, eN, eO, eP, cs, eQ, eR int32
	var eS, kf, N, al, am, an, ao, ap, kg, kh, ki, ct, bh, cu, cv, cw int32
	var cx, kj, eT, kk, kl, km, kn, ko, eU, kp, kq, cy, eV, kr, ks, kt int32
	var ku, kv, kw, kx, eW, ky, kz, bi, kA, cz, cA, kB, eX, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, eY, kK, kL, kM, kN, kO, cB, eZ, e0, e1, e2 int32
	var e3, kP, e4, kQ, kR, kS, kT, kU, e5, kV, kW, cC, e6, kX, kY, kZ int32
	var k0, k1, k2, k3, e7, k4, k5, bj, k6, cD, cE, k7, e8, k8, k9, la int32
	var lb, lc, ld, le, lf, e9, lg, lh, li, lj, lk, f, g, h, i, j int32
	var k, l, ll, lm, ln, lo, lp, lq, F, lr, ls, lt int32
	x = 0
	fa = m.G1
	if fa == 2 {
		goto p
	}
	q = l0
	cF = x
	cG = x
	cH = x
	O = x
	P = x
	Q = x
q:
	fm = m.G1
	if fm == 2 {
		goto r
	}
	d = x
s:
	ft = m.G1
	if ft == 0 {
		goto t
	}
	aq = cF
	w = cG
	c = cH
u:
	fv = m.G1
	if fv == 0 {
		goto v
	}
	bl = aq
	R = O
	S = P
w:
	fx = m.G1
	if fx == 0 {
		goto x
	}
	bn = bl
	bo = Q
y:
	fy = m.G1
	cN = 0
	if base.B2i32(fy == cN)|base.B2i32(d == cN) != 0 {
		goto z
	}
A:
	fA = m.G1
	if fA == 0 {
		goto B
	}
	cO = bn
	z = bo
C:
	fB = m.G1
	if fB == 0 {
		goto D
	}
	r = q
	bp = cO
E:
	fE = m.G1
	if fE == 0 {
		goto F
	}
	G = bp
	A = R
	H = S
G:
	fI = m.G1
	if fI == 0 {
		goto H
	}
	U = G
	ar = w
I:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	bB = ar
K:
	gv = m.G1
	if gv == 0 {
		da = U
		Y = bB
		goto L
	}
	bC = U
	bD = bB
M:
	gw = m.G1
	if gw == 0 {
		goto N
	}
	c8 = bC
	c9 = bD
O:
	da = c8
	Y = c9
L:
	gx = m.G1
	if gx == 0 {
		goto P
	}
	az = r
	bF = da
	e = H
Q:
	gy = m.G1
	if gy == 0 {
		goto R
	}
	Z = az
	aA = bF
	aB = Y
S:
	gA = m.G1
	if aA != 0 {
		goto T
	}
	dh = 1
U:
	if dh != 0 {
		goto V
	}
	aa = Z
	bI = aB
W:
	gG = m.G1
	if gG == 0 {
		goto X
	}
	dm = aA
	dn = bI
Y:
	do = aa
	dp = dm
	dq = dn
Z:
	gI = m.G1
	if gI == 0 {
		goto aa
	}
	dr = do
	o = z
ab:
	J = dr
	ds = dp
	dt = dq
	du = A
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto ad
	}
	aC = ds
	D = dt
	ab = du
ae:
	gP = m.G1
	if gP == 0 {
		goto af
	}
	aD = J
	ac = aC
	bJ = D
	bK = ab
ag:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 3) != 0 {
		goto ah
	}
	s = bJ
ai:
	hu = m.G1
	if hu == 0 {
		goto aj
	}
	aI = aD
	bQ = ac
	aJ = bK
ak:
	hw = m.G1
	if hw == 0 {
		goto al
	}
	bS = aI
am:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 4) != 0 {
		goto an
	}
ao:
	ad = bS
b:
	hB = m.G1
	if hB == 0 {
		goto ap
	}
	aK = ad
	aL = bQ
aq:
	hC = m.G1
	if hC == 0 {
		goto ar
	}
	aM = s
as:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 5) != 0 {
		goto at
	}
	bW = aM
au:
	h8 = m.G1
	if h8 == 0 {
		goto av
	}
aw:
	aQ = bW
ax:
	h9 = m.G1
	if h9 == 0 {
		goto ay
	}
	ae = aK
	bY = aL
	aR = aJ
az:
	ib = m.G1
	if ib == 0 {
		goto aA
	}
	aS = bY
aB:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(d == 6) != 0 {
		goto aC
	}
	bZ = ae
aD:
	ih = m.G1
	if ih == 0 {
		goto aE
	}
	dS = aS
aF:
	af = bZ
	b0 = dS
aG:
	ij = m.G1
	if ij == 0 {
		goto aH
	}
	dX = af
	b2 = b0
	b3 = aQ
	b4 = aR
aI:
	im = m.G1
	if im == 0 {
		goto aJ
	}
	b5 = dX
	K = b2
	u = b3
aK:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 7) != 0 {
		goto aL
	}
	n = b5
aM:
	i9 = m.G1
	if i9 == 0 {
		goto aN
	}
	L = b4
aO:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 8) != 0 {
		goto aP
	}
aQ:
	je = m.G1
	if je == 0 {
		goto aR
	}
	a3 = K
aS:
	jg = m.G1
	if jg == 0 {
		goto aT
	}
	a4 = a3
aU:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 9) != 0 {
		goto aV
	}
aW:
	ej = a4
aX:
	jj = m.G1
	if jj == 0 {
		goto aY
	}
	ce = ej
	a5 = u
	a6 = L
aZ:
	jl = m.G1
	if jl == 0 {
		goto a0
	}
	cg = a5
a1:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(d == 10) != 0 {
		goto a2
	}
a3:
	ah = cg
c:
	jq = m.G1
	if jq == 0 {
		goto a4
	}
	a7 = ce
	a8 = ah
a5:
	jr = m.G1
	if jr == 0 {
		goto a6
	}
	a9 = n
a7:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(d == 11) != 0 {
		goto a8
	}
	ck = a9
a9:
	jX = m.G1
	if jX == 0 {
		goto ba
	}
bb:
	bd = ck
bc:
	jY = m.G1
	if jY == 0 {
		goto bd
	}
	cm = a7
	ai = a8
	be = a6
be:
	j0 = m.G1
	if j0 == 0 {
		goto bf
	}
	bf = cm
bg:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(d == 12) != 0 {
		goto bh
	}
	cn = ai
bi:
	j5 = m.G1
	if j5 == 0 {
		goto bj
	}
	et = bf
bk:
	co = et
	aj = cn
bl:
	j7 = m.G1
	if j7 == 0 {
		goto bm
	}
	ey = bd
	ez = co
	eA = aj
	eB = be
bn:
	eC = ey
	eD = ez
	eE = eA
	eF = eB
bo:
	ka = m.G1
	if ka != 0 {
		goto bp
	}
	eG = 10
bq:
	cq = eC
	eH = eD
	cr = eF
	ak = eG
br:
	kb = m.G1
	if kb == 0 {
		goto bs
	}
	eJ = eH
bt:
	kc = m.G1
	if kc == 0 {
		goto bu
	}
	eN = cq
bv:
	eO = eN
	eP = eJ
	cs = ak
	eQ = cr
	eR = e
	eS = o
bw:
	kf = m.G1
	if kf == 0 {
		goto bx
	}
	N = eO
	al = eP
	am = cs
	an = eQ
	ao = eR
	ap = eS
d:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 13) != 0 {
		goto by
	}
bz:
	ki = m.G1
	if ki == 0 {
		goto bA
	}
	ct = N
	bh = al
	cu = am
	cv = an
	cw = ao
	cx = ap
bB:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(d == 14) != 0 {
		goto bC
	}
bD:
	kO = m.G1
	if kO == 0 {
		goto bE
	}
	cB = ct
	eZ = bh
	e0 = cu
	e1 = cv
	e2 = cw
	e3 = cx
bF:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(d == 15) != 0 {
		goto bG
	}
bH:
	lk = m.G1
	if lk == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 28
	fe = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	fg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	q = ff
	cF = fg
	cG = fl
	cH = fh
	O = fi
	P = fj
	Q = fk
	goto q
a:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = l
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = k
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 28
	m.StepsLeft = b
	return 0
r:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	d = fs
	goto s
t:
	fu = m.G0
	bk = fu - 400
	m.G0 = bk
	aq = base.B2i32(q == 0)
	w = bk
	c = bk
	goto u
v:
	if aq != 0 {
		N = q
		al = aq
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cI = q & 3
	if cI != 0 {
		N = q
		al = cI
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	fw = base.B2i32(cJ&31 != 12)
	if cJ&31 != 12 {
		N = q
		al = fw
		am = w
		an = O
		ao = P
		ap = Q
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cL = cK & -2
	bl = cL
	R = cK
	S = cL
	goto w
x:
	T = bl
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = base.B2i32(T == 17194592)
	if T == 17194592 {
		cO = T
		z = cM
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if bm != 0 {
		T = bm
		goto bJ
	}
	bn = bm
	bo = cM
	goto y
z:
	m.StepsLeft = b - 1
	Fn3913(m, S, 17194592)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = q
		g = bn
		h = w
		i = R
		j = S
		k = bo
		l = 0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cP = q + 20
	cQ = c + 12
	if R&1 != 0 {
		goto bK
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = fC
bL:
	base.MemoryCopy(m, cQ, cR, int32(384))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 340
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 356
	fD = *(*int32)(unsafe.Add(a, uint32(c)+348))
	r = fD
	bp = cQ
	goto E
bK:
	cR = cP
	goto bL
F:
	if r == 0 {
		goto bM
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+368))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	cS = fF + fG<<4
	fH = *(*int32)(unsafe.Add(a, uint32(cS-16)))
	if fH == 2 {
		goto bN
	}
	cU = 0
bO:
	bq = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = bq
	G = bq
	A = cU
	H = base.B2i32(uint32(bq) < 256)
	goto G
bM:
	eO = r
	eP = bp
	cs = 2
	eQ = R
	eR = S
	eS = z
	goto bw
bN:
	cT = *(*int32)(unsafe.Add(a, uint32(cS-12)))
	cU = base.B2i32(cT == 3) | base.B2i32(cT == 5)
	goto bO
H:
	if H != 0 {
		bC = G
		bD = w
		goto M
	}
	if 1073741824 <= uint32(G) {
		ct = r
		bh = G
		cu = w
		cv = A
		cw = H
		cx = z
		goto bB
	}
	U = G << 2
	ar = c + 8
	goto I
J:
	V = 0
	fK = m.G1
	if fK == 2 {
		goto bP
	}
	br = ar
	W = U
	bs = 1
	cV = V
	cW = V
	as = V
	at = V
bQ:
	fW = m.G1
	if fW == 2 {
		goto bR
	}
	au = V
bS:
	f3 = m.G1
	if f3 == 0 {
		goto bT
	}
	av = cV
	aw = cW
bU:
	f5 = m.G1
	if f5 == 0 {
		goto bV
	}
	ax = br
bW:
	f7 = m.G1
	cY = 0
	if base.B2i32(f7 == cY)|base.B2i32(au == cY) != 0 {
		goto bX
	}
bY:
	f9 = m.G1
	if f9 == 0 {
		goto bZ
	}
	X = ax
b0:
	ga = m.G1
	if ga == 0 {
		goto b1
	}
	ay = av
b2:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(au == 1) != 0 {
		goto b3
	}
	I = ay
b4:
	ge = m.G1
	if ge == 0 {
		goto b5
	}
	bt = as
	bu = at
b6:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(au == 2) != 0 {
		goto b7
	}
	bv = X
b8:
	gj = m.G1
	if gj == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c6 = 1
	gu = m.G1
	if gu == c6 {
		f = r
		g = U
		h = ar
		i = A
		j = H
		k = z
		l = c6
		goto a
	}
	bB = c5
	goto K
bP:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 28
	fO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	fQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fU = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = fP
	W = fV
	bs = fQ
	cV = fR
	cW = fS
	as = fT
	at = fU
	goto bQ
e:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bA
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = bz
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 28
	c5 = 0
	goto i
bR:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	au = f2
	goto bS
bT:
	f4 = m.G0
	cX = f4 - 16
	m.G0 = cX
	av = base.B2i32(0 <= W)
	aw = cX
	goto bU
bV:
	if av != 0 {
		X = br
		goto b0
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = f6
	goto bW
bX:
	cZ = 0
	m.StepsLeft = b - 1
	Fn3887(m, ax, 16963171, cZ)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		bw = ax
		bx = av
		by = as
		bz = at
		bA = cZ
		goto e
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c0
	ay = c0
	goto b2
b3:
	c1 = 0
	m.StepsLeft = b - 1
	gc = Fn4353(m, ay, c1, 32794, 1610612736, c1, 16)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gd = m.G1
	if gd == c2 {
		bw = X
		bx = ay
		by = as
		bz = at
		bA = c2
		goto e
	}
	I = gc
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	c3 = I + 12
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(gf)
	c4 = I + 4
	*(*int64)(unsafe.Add(a, uint32(c4))) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = I
	bt = c3
	bu = c4
	goto b6
b7:
	m.StepsLeft = b - 1
	gh = Fn4485(m, W)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		bw = X
		bx = I
		by = bt
		bz = bu
		bA = 2
		goto e
	}
	bv = gh
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = W
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bs)
	m.G0 = aw + 16
	c5 = bv
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bE = bD - (bC<<2+15)&-16
	m.G0 = bE
	c7 = base.B2i32(1073741824 <= uint32(r))
	if 1073741824 <= uint32(r) {
		cB = r
		eZ = c7
		e0 = bE
		e1 = A
		e2 = H
		e3 = z
		goto bF
	}
	c8 = c7
	c9 = bE
	goto O
P:
	db = r << 2
	dc = 0
	dd = base.B2i32(db == dc)
	if dd == dc {
		goto ca
	}
	df = dd
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = Y
	az = base.B2i32(A == 0)
	bF = df
	e = c + 56
	goto Q
ca:
	de = *(*int32)(unsafe.Add(a, uint32(c)+352))
	base.MemoryCopy(m, Y, de, db)
	df = de
	goto cb
R:
	if az != 0 {
		do = az
		dp = bF
		dq = Y
		goto Z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	Z = bG
	aA = base.B2i32(uint32(dg) < uint32(gz))
	aB = dg
	goto S
T:
	dh = gA
	goto U
V:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 2) != 0 {
		goto cc
	}
	bH = Z
cd:
	gE = m.G1
	if gE != 0 {
		goto ce
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	di = gF
cf:
	aa = bH
	bI = di
	goto W
cc:
	m.StepsLeft = b - 1
	gC = Fn104(m, Z, 0, e)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		f = Z
		g = aA
		h = aB
		i = A
		j = e
		k = z
		l = 2
		goto a
	}
	bH = gC
	goto cd
ce:
	di = aB
	goto cf
X:
	dj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dk = 2
	*(*int32)(unsafe.Add(a, uint32(dj+bI<<(uint(dk)%32)))) = dk
	gH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dl = gH + 1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dl
	dm = dj
	dn = dl
	goto Y
aa:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dr = gJ
	o = c + 36
	goto ab
ad:
	gL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = gL + gM<<4
	gN = *(*int32)(unsafe.Add(a, uint32(dv-16)))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aC = dv
	D = gO
	ab = gN
	goto ae
af:
	switch ab - 1 {
	case 0:
		goto cg
	case 1:
		dX = J
		b2 = aC
		b3 = D
		b4 = ab
		goto aI
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(dw+gQ<<2-4)))
	cq = J
	eH = dw
	cr = ab
	ak = gR
	goto br
cg:
	dx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aC-8)))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aD = dz + dy<<2
	ac = dx - dy
	bJ = dz
	bK = dx
	goto ag
ah:
	bL = 0
	gT = m.G1
	if gT == 2 {
		goto ch
	}
	E = ac
	aF = aD
	dA = bL
	bM = bL
ci:
	g2 = m.G1
	if g2 == 2 {
		goto cj
	}
	bN = bL
ck:
	g9 = m.G1
	if g9 == 0 {
		goto cl
	}
	aG = dA
cm:
	hb = m.G1
	dB = 0
	if base.B2i32(hb == dB)|base.B2i32(bN == dB) != 0 {
		goto cn
	}
	t = aG
co:
	he = m.G1
	if he != 0 {
		goto cp
	}
	bO = base.B2i32(E <= 0)
cq:
	hf = m.G1
	if hf == 0 {
		goto cr
	}
cs:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(bN == 1) != 0 {
		goto ct
	}
cu:
	hi = m.G1
	if hi == 0 {
		goto cv
	}
f:
	hj = m.G1
	if hj == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ht = m.G1
	if ht == 1 {
		f = aD
		g = ac
		h = bJ
		i = bK
		j = e
		k = o
		l = 3
		goto a
	}
	s = bP
	goto ai
ch:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(aE)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	E = gY
	aF = g1
	dA = gZ
	bM = g0
	goto ci
j:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = dG
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = E
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dF
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	bP = 0
	goto g
cj:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	bN = g8
	goto ck
cl:
	ha = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = ha
	goto cm
cn:
	m.StepsLeft = b - 1
	hc = Fn2958(m, aG, E)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		dE = aG
		dF = bM
		dG = 0
		goto j
	}
	t = hc
	goto co
cp:
	bO = bM
	goto cq
cr:
	if bO != 0 {
		goto f
	}
	if aF == 0 {
		goto f
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn2962(m, t, 0, E, aF, t)
	a = m.M
	b = m.StepsLeft
	dC = 1
	hh = m.G1
	if hh == dC {
		dE = t
		dF = bO
		dG = dC
		goto j
	}
	goto cu
cv:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if dD&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dD&-4161537 | E<<15
	bP = t
	goto g
cw:
	bP = t
	goto g
aj:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	dJ = dI - ac
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = dJ
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	aI = base.B2i32(hv != 1)
	bQ = dJ
	aJ = dI
	goto ak
al:
	if aI != 0 {
		ad = aI
		goto b
	}
	hx = base.B2i32(s == 0)
	if s == 0 {
		ad = hx
		goto b
	}
	dK = s & 3
	if dK != 0 {
		ad = dK
		goto b
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bR = hy & 8
	if bR != 0 {
		ad = bR
		goto b
	}
	bS = bR
	goto am
an:
	m.StepsLeft = b - 1
	Fn8322(m, s)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		f = bS
		g = bQ
		h = s
		i = aJ
		j = e
		k = o
		l = 4
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = s
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = dL
	aL = base.B2i32(dL == 0)
	goto aq
ar:
	if aL != 0 {
		aQ = s
		goto ax
	}
	aM = c + 396
	goto as
at:
	dM = 2
	hE = m.G1
	if hE == dM {
		goto cx
	}
	aO = aK
	bT = 1
	bU = aM
	bV = dM
cy:
	hN = m.G1
	hO = m.G1
	if hO == 2 {
		goto cz
	}
	dN = 0
cA:
	if base.B2i32(hN == 0)|base.B2i32(dN == 0) != 0 {
		goto cB
	}
	dP = aO
cC:
	hX = m.G1
	if hX == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h7 = m.G1
	if h7 == 1 {
		f = aK
		g = aL
		h = aM
		i = aJ
		j = e
		k = o
		l = 5
		goto a
	}
	bW = dQ
	goto au
cx:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 16
	hI = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	hK = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = hJ
	bT = hK
	bU = hL
	bV = hM
	goto cy
cE:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = dO
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bV
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	dQ = 0
	goto k
cz:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	dN = hU
	goto cA
cB:
	dO = 0
	m.StepsLeft = b - 1
	hV = Fn6312(m, aO, bT, bU, bV, dO)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		goto cE
	}
	dP = hV
	goto cC
cD:
	dQ = dP
	goto k
av:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = bW
	goto aw
ay:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dR = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ae = bX
	bY = dR
	aR = base.B2i32(uint32(dR) < uint32(ia))
	goto az
aA:
	if aR != 0 {
		af = ae
		b0 = bY
		goto aG
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = ic
	goto aB
aC:
	m.StepsLeft = b - 1
	ie = Fn104(m, ae, aS, e)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		f = ae
		g = aS
		h = aQ
		i = aR
		j = e
		k = o
		l = 6
		goto a
	}
	bZ = ie
	goto aD
aE:
	ii = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	dS = ii
	goto aF
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dU = dT + b0<<2
	*(*int32)(unsafe.Add(a, uint32(dU))) = aQ
	ik = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ik + dV
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	il = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	dW = il - dV
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = dW
	eC = b1
	eD = dU
	eE = dW
	eF = dT
	goto bo
aJ:
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	in = *(*int32)(unsafe.Add(a, uint32(b2-8)))
	dZ = dY - in
	b5 = dY
	K = int32(uint32(dZ) >> 1)
	u = dZ
	goto aK
aL:
	aT = 0
	ip = m.G1
	if ip == 2 {
		goto cF
	}
	p = K
	d0 = aT
	b6 = aT
	ag = aT
cG:
	iy = m.G1
	if iy == 2 {
		goto cH
	}
	aV = aT
cI:
	iF = m.G1
	if iF != 0 {
		goto cJ
	}
	aW = base.B2i32(p < 0)
cK:
	iG = m.G1
	if iG == 0 {
		goto cL
	}
	aX = aW
	aY = b6
cM:
	iI = m.G1
	d2 = 0
	if base.B2i32(iI == d2)|base.B2i32(aV == d2) != 0 {
		goto cN
	}
	v = aX
cO:
	iL = m.G1
	if iL == 0 {
		goto cP
	}
	aZ = aY
cQ:
	iM = m.G1
	if iM == 0 {
		goto cR
	}
	a0 = aZ
	a1 = ag
cS:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(aV == 1) != 0 {
		goto cT
	}
	d5 = p
cU:
	iR = m.G1
	if iR == 0 {
		goto cV
	}
	d7 = d5
cW:
	d8 = d7
	d9 = a0
	ea = a1
cX:
	iT = m.G1
	if iT == 0 {
		goto cY
	}
	eb = d8
	ec = v
	ed = d9
	ee = ea
cZ:
	iU = m.G1
	if iU == 0 {
		goto c0
	}
	b7 = eb
c1:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(aV == 2) != 0 {
		goto c2
	}
c3:
	iY = m.G1
	if iY == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i8 = m.G1
	if i8 == 1 {
		f = b5
		g = K
		h = u
		i = b4
		j = e
		k = o
		l = 7
		goto a
	}
	n = ef
	goto aM
cF:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 16
	it = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(aU)))
	iv = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	p = iu
	d0 = ix
	b6 = iv
	ag = iw
	goto cG
h:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = cc
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 4
	i4 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = b8
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cb
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 16
	ef = 0
	goto l
cH:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	aV = iE
	goto cI
cJ:
	aW = d0
	goto cK
cL:
	if aW != 0 {
		eb = p
		ec = aW
		ed = b6
		ee = ag
		goto cZ
	}
	iH = *(*int32)(unsafe.Add(a, _consts[3]))
	if 4 < uint32(p) {
		goto m
	}
	if uint32(p) <= 2 {
		goto m
	}
	d1 = p<<3 + 20
c5:
	aX = iH
	aY = d1
	goto cM
m:
	d1 = 40
	goto c5
cN:
	m.StepsLeft = b - 1
	iJ = Fn4357(m, aX, 8, aY)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		b8 = p
		b9 = aX
		ca = aY
		cb = ag
		cc = 0
		goto h
	}
	v = iJ
	goto cO
cP:
	*(*int64)(unsafe.Add(a, uint32(v+12))) = 2
	aZ = base.B2i32(uint32(p) < 5)
	goto cQ
cR:
	if aZ != 0 {
		d8 = p
		d9 = aZ
		ea = ag
		goto cX
	}
	iN = *(*int32)(unsafe.Add(a, uint32(v)))
	if iN&16777216 != 0 {
		goto c6
	}
	d3 = 17959920
c7:
	a0 = v + 16
	a1 = d3
	goto cS
c6:
	d3 = 17959808
	goto c7
cT:
	m.StepsLeft = b - 1
	iP = Fn7340(m, a0, a1, p)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	iQ = m.G1
	if iQ == d4 {
		b8 = p
		b9 = v
		ca = a0
		cb = a1
		cc = d4
		goto h
	}
	d5 = iP
	goto cU
cV:
	iS = *(*int32)(unsafe.Add(a, uint32(v)))
	d6 = iS | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	d7 = d6
	goto cW
cY:
	ef = v
	goto l
c0:
	iV = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = iV
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn3887(m, b7, 16963210, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		b8 = b7
		b9 = ec
		ca = ed
		cb = ee
		cc = 2
		goto h
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ja = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	L = (ja-u)<<2 + jb
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4692(m, u, L, n)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		f = n
		g = K
		h = u
		i = L
		j = e
		k = o
		l = 8
		goto a
	}
	goto aQ
aR:
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	if eh&32768 == 0 {
		goto c8
	}
	jf = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ei = jf
c9:
	a3 = base.B2i32(uint32(K) <= uint32(ei))
	goto aS
c8:
	ei = int32(uint32(eh)>>16) & 15
	goto c9
aT:
	if a3 != 0 {
		ej = a3
		goto aX
	}
	a4 = c + 12
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn112(m, o, a4, u, L)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		f = n
		g = a4
		h = u
		i = L
		j = e
		k = o
		l = 9
		goto a
	}
	goto aW
aY:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ek - u
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	ce = cd
	a5 = base.B2i32(jk != 1)
	a6 = ek
	goto aZ
a0:
	if a5 != 0 {
		ah = a5
		goto c
	}
	jm = base.B2i32(n == 0)
	if n == 0 {
		ah = jm
		goto c
	}
	el = n & 3
	if el != 0 {
		ah = el
		goto c
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cf = jn & 8
	if cf != 0 {
		ah = cf
		goto c
	}
	cg = cf
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn8322(m, n)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		f = n
		g = ce
		h = cg
		i = a6
		j = e
		k = o
		l = 10
		goto a
	}
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = n
	em = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = base.B2i32(em == 0)
	a8 = em
	goto a5
a6:
	if a7 != 0 {
		bd = n
		goto bc
	}
	a9 = c + 396
	goto a7
a8:
	en = 2
	jt = m.G1
	if jt == en {
		goto da
	}
	bb = a8
	ch = 1
	ci = a9
	cj = en
db:
	jC = m.G1
	jD = m.G1
	if jD == 2 {
		goto dc
	}
	eo = 0
dd:
	if base.B2i32(jC == 0)|base.B2i32(eo == 0) != 0 {
		goto de
	}
	eq = bb
df:
	jM = m.G1
	if jM == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jW = m.G1
	if jW == 1 {
		f = a9
		g = a7
		h = a8
		i = a6
		j = e
		k = o
		l = 11
		goto a
	}
	ck = er
	goto a9
da:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 16
	jx = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(ba)))
	jz = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = jy
	ch = jz
	ci = jA
	cj = jB
	goto db
dh:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = ep
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cj
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 16
	er = 0
	goto n
dc:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	eo = jJ
	goto dd
de:
	ep = 0
	m.StepsLeft = b - 1
	jK = Fn6312(m, bb, ch, ci, cj, ep)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto dh
	}
	eq = jK
	goto df
dg:
	er = eq
	goto n
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = ck
	goto bb
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	es = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = es
	ai = cl
	be = base.B2i32(uint32(es) < uint32(jZ))
	goto be
bf:
	if be != 0 {
		co = cm
		aj = ai
		goto bl
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = j1
	goto bg
bh:
	m.StepsLeft = b - 1
	j3 = Fn104(m, ai, bf, e)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		f = bd
		g = bf
		h = ai
		i = be
		j = e
		k = o
		l = 12
		goto a
	}
	cn = j3
	goto bi
bj:
	j6 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	et = j6
	goto bk
bm:
	eu = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ev = eu + co<<2
	*(*int32)(unsafe.Add(a, uint32(ev))) = bd
	j8 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ew = 1
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = j8 + ew
	cp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j9 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ex = j9 - ew
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = ex
	ey = cp
	ez = ev
	eA = ex
	eB = eu
	goto bn
bp:
	eG = eE
	goto bq
bs:
	eI = base.B2i32(ak == 10)
	if ak == 10 {
		J = cq
		ds = eI
		dt = ak
		du = cr
		goto ac
	}
	eJ = eI
	goto bt
bu:
	bg = c + 8
	kd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if kd == 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bg)))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = eL
	if eK == eL {
		goto o
	}
	eM = eK + 4
	ke = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(eM))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, ke)
	a = m.M
	b = m.StepsLeft
o:
	eN = bg
	goto bv
bx:
	m.G0 = c + 400
	m.StepsLeft = b
	return cs
by:
	m.StepsLeft = b - 1
	Fn3914(m, N, 16827749)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		f = N
		g = al
		h = am
		i = an
		j = ao
		k = ap
		l = 13
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	eT = 0
	kk = m.G1
	if kk == 2 {
		goto di
	}
	cy = bh
	eV = eT
dj:
	kr = m.G1
	if kr == 2 {
		goto dk
	}
	eW = eT
dl:
	ky = m.G1
	if ky == 0 {
		goto dm
	}
	cz = cy
	cA = eV
dn:
	kB = m.G1
	eX = 0
	if base.B2i32(kB == eX)|base.B2i32(eW == eX) != 0 {
		goto do
	}
dp:
	kD = m.G1
	if kD == 0 {
		goto dq
	}
dr:
	kN = m.G1
	if kN == 1 {
		f = ct
		g = bh
		h = cu
		i = cv
		j = cw
		k = cx
		l = 14
		goto a
	}
	goto bD
di:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 8
	ko = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(eU)))
	kq = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	cy = kp
	eV = kq
	goto dj
ds:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = cz
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = cA
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 8
	goto dr
dk:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	eW = kx
	goto dl
dm:
	kz = m.G0
	bi = kz - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 4
	kA = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = kA
	cA = bi
	goto dn
do:
	m.StepsLeft = b - 1
	Fn3887(m, cz, 16956367, cA)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto ds
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	e4 = 0
	kQ = m.G1
	if kQ == 2 {
		goto dt
	}
	cC = 4
	e6 = e4
du:
	kX = m.G1
	if kX == 2 {
		goto dv
	}
	e7 = e4
dw:
	k4 = m.G1
	if k4 == 0 {
		goto dx
	}
	cD = cC
	cE = e6
dy:
	k7 = m.G1
	e8 = 0
	if base.B2i32(k7 == e8)|base.B2i32(e7 == e8) != 0 {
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
		f = cB
		g = eZ
		h = e0
		i = e1
		j = e2
		k = e3
		l = 15
		goto a
	}
	goto bH
dt:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 8
	kU = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(e5)))
	kW = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	cC = kV
	e6 = kW
	goto du
dD:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cD
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = cE
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 8
	goto dC
dv:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	e7 = k3
	goto dw
dx:
	k5 = m.G0
	bj = k5 - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = cC
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cB
	k6 = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = k6
	cE = bj
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn3887(m, cD, 16956367, cE)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto dD
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var R, q, b, ay, r, az, A, cb, n, aA, cc, cd, ce, aB, cf, cg int32
	var aC, ch, aD, ci, cj, ck, aE, cl, cm, S, aF, T, aG, cn, U, aH int32
	var co, cp, aI, aJ, aK, cq, h, i, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, V, W, aL, aM, aN, X, g, e, j, Y int32
	var Z, aa, cF, aO, B, aP, u, ab, aQ, aR, k, f, C, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, D, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, cG, E, F, bx, ac, by, bz, cH, bA int32
	var G, bB, bC, cI, cJ, ad, ae, bD, af, bE, bF, cK, v, bG, bH, bI int32
	var bJ, bK, s, H, I, J, K, bL, bM, cL, ag, bN, bO, bP, w, bQ int32
	var L, ah, bR, ai, x, o, N, bS, O, bT, cM, cN, aj, ak, al, am int32
	var an, y, bU, bV, bW, t, ao, bX, cO, bY, p, P, bZ, cP, cQ, l int32
	var ap, z, b0, b1, aq, b2, ar, cR, b3, b4, b5, as, b6, at, b7, au int32
	var b8, av, aw, b9, cS, ax, cT, cU, cV, ca, d int32
	var Q int64
	R = 0
	q = m.G0
	b = q + -64
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	if l2 != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = cq
i:
	i = 0
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	if cr != 0 {
		goto j
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	if cs != 0 {
		goto k
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if ct != 0 {
		goto l
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	if cu != 0 {
		goto m
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if cv != 0 {
		goto n
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	if cw != 0 {
		goto o
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if cx != 0 {
		goto p
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if cy != 0 {
		goto q
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if cz != 0 {
		goto r
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	if cA != 0 {
		goto s
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if cB != 0 {
		goto t
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	if cC != 0 {
		goto u
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if cD != 0 {
		goto v
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if cE != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = W + aL
	aM = 320
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aM)
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(aN)
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = X + aL
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aM)
	ca = 1
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ca
	d = 0
a:
	m.StepsLeft = c
	return d
e:
	f = -1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if 2 < uint32(C) {
		d = f
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	aT = (4-C<<1)&65534 - aS
	if aT < 0 {
		d = f
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	aV = aT<<1 - aU
	if aV < 0 {
		d = f
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	aX = aV<<1 - aW
	if aX < 0 {
		d = f
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	aZ = aX<<1 - aY
	if aZ < 0 {
		d = f
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	a1 = aZ<<1 - a0
	if a1 < 0 {
		d = f
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	a3 = a1<<1 - a2
	if a3 < 0 {
		d = f
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	a5 = a3<<1 - a4
	if a5 < 0 {
		d = f
		goto a
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	a7 = a5<<1 - a6
	if a7 < 0 {
		d = f
		goto a
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	a9 = a7<<1 - a8
	if a9 < 0 {
		d = f
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	bb = a9<<1 - ba
	if bb < 0 {
		d = f
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	bd = bb<<1 - bc
	if bd < 0 {
		d = f
		goto a
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	bf = bd<<1 - be
	if bf < 0 {
		d = f
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	bh = bf<<1 - bg
	if bh < 0 {
		d = f
		goto a
	}
	bi = bh << 1
	if uint32(bi) < uint32(ab) {
		d = f
		goto a
	}
	bj = 0
	if base.B2i32(l0 == bj)|aR != 0 {
		goto y
	}
	bk = bj
z:
	if bk != 0 {
		d = f
		goto a
	}
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	bl = C + aS
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bl)
	bm = bl + aU
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bm)
	bn = bm + aW
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bn)
	bo = bn + aY
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bo)
	bp = bo + a0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bp)
	bq = bp + a2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bq)
	br = bq + a4
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(br)
	bs = br + a6
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bs)
	bt = bs + a8
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(bt)
	bu = bt + ba
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bu)
	bv = bu + bc
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bv)
	bw = bv + be
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bw)
	cG = bw + bg
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(cG)
	if l2 == D {
		goto c
	}
	if l2 != 1 {
		goto A
	}
	ae = D
B:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ae<<1))))
	if bD == 0 {
		goto c
	}
	af = 1
	bE = b + bD<<(uint(af)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	cK = bF + af
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(cK)
	*(*uint16)(unsafe.Add(a, uint32(l5+bF<<(uint(af)%32)))) = uint16(ae)
c:
	v = 0
	switch l0 {
	case 0:
		s = 20
		H = v
		I = l5
		J = l5
		K = v
		goto d
	case 1:
		goto C
	default:
	}
	bG = 2
	bH = base.B2i32(l0 == bG)
	bI = 0
	bJ = 17917520
	bK = 17917456
	if l0 != bG {
		goto D
	}
	if 9 < uint32(k) {
		d = 1
		goto a
	}
	s = bI
	H = v
	I = bK
	J = bJ
	K = bH
d:
	bL = 1
	bM = bL << (uint(k) % 32)
	cL = *(*int32)(unsafe.Add(a, uint32(l3)))
	ag = 0
	bN = ag
	bO = aQ
	bP = k
	w = ag
	bQ = ag
	L = cL
	ah = bM
	bR = -1
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = int32(1) << (uint(bP) % 32)
	x = bN
	o = bO
	N = bQ
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5+N<<(uint(bS)%32)))))
	if uint32(O+bS) < uint32(s) {
		aj = O
		ak = 0
		goto g
	}
	if uint32(O) < uint32(s) {
		goto F
	}
	bT = (O - s) << 1
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(I+bT))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bT+J))))
	aj = cM
	ak = cN
g:
	al = 2
	am = o - w
	an = int32(-1) << (uint(am) % 32)
	y = L + (int32(uint32(x)>>(uint(w)%32))<<(uint(al)%32) + int32(int64(ai)+int64(an))<<(uint(al)%32))
	bU = ai
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(y+2))) = uint16(aj)
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(am)
	bV = int32(int64(an) + int64(bU))
	if bV != 0 {
		y = y + an<<(uint(al)%32)
		bU = bV
		goto G
	}
	bW = 1
	t = bW << (uint(o-bW) % 32)
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t&x != 0 {
		t = int32(uint32(t) >> 1)
		goto H
	}
	ao = 1
	bX = q + -32 + o<<(uint(ao)%32)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	bY = cO - ao
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(bY)
	if t != 0 {
		goto I
	}
	p = 0
J:
	P = N + 1
	if bY&65535 == 0 {
		goto K
	}
	l = o
L:
	if uint32(l) <= uint32(k) {
		x = p
		o = l
		N = P
		goto f
	}
	ap = p & (bM - bL)
	if ap == bR {
		x = p
		o = l
		N = P
		goto f
	}
	if w != 0 {
		goto M
	}
	z = k
N:
	b0 = l - z
	b1 = int32(1) << (uint(b0) % 32)
	if uint32(l) < uint32(u) {
		goto O
	}
	b6 = b1
	at = b0
P:
	b7 = 1
	au = b6 + ah
	if H&base.B2i32(852 < uint32(au)) != 0 {
		d = b7
		goto a
	}
	if K&base.B2i32(592 < uint32(au)) != 0 {
		d = b7
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	av = 2
	aw = b8 + ap<<(uint(av)%32)
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(at)
	b9 = L + ai<<(uint(av)%32)
	cS = int32(uint32(b9-b8) >> (uint(av) % 32))
	*(*uint16)(unsafe.Add(a, uint32(aw)+2)) = uint16(cS)
	bN = p
	bO = l
	bP = at
	w = z
	bQ = P
	L = b9
	ah = au
	bR = ap
	goto E
b:
	if uint32(g) < uint32(e) {
		goto Q
	}
	Y = e
R:
	Z = q + -32 | 2
	aa = 1
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if cF != 0 {
		B = aa
		goto T
	}
	aO = aa + 1
	if e != aO {
		Z = Z + 2
		aa = aO
		goto S
	}
	B = e
T:
	if uint32(B) < uint32(Y) {
		goto U
	}
	aP = B
V:
	u = e
	ab = j
	aQ = B
	aR = 1
	k = aP
	goto e
h:
	ay = l2 & 3
	if 4 <= uint32(l2) {
		goto W
	}
	aF = R
X:
	T = l1 + aF<<1
	aG = ay
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	U = 1
	aH = q + -32 + cn<<(uint(U)%32)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cp = co + U
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(cp)
	aI = aG - U
	if aI != 0 {
		T = T + 2
		aG = aI
		goto Y
	}
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	if aK == 0 {
		h = aJ
		goto i
	}
	g = aJ
	e = 15
	j = aK
	goto b
W:
	r = l1
	az = R
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = q + -32
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	n = 1
	aA = A + cb<<(uint(n)%32)
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	cd = cc + n
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	aB = A + ce<<(uint(n)%32)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	cg = cf + n
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(cg)
	aC = 4
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(r+aC))))
	aD = A + ch<<(uint(n)%32)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	cj = ci + n
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(r+6))))
	aE = A + ck<<(uint(n)%32)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	cm = cl + n
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cm)
	S = az + aC
	if l2&-4 != S {
		r = r + 8
		az = S
		goto aa
	}
	if ay == 0 {
		goto Z
	}
	aF = S
	goto X
j:
	g = h
	e = 14
	j = i
	goto b
k:
	g = h
	e = 13
	j = i
	goto b
l:
	g = h
	e = 12
	j = i
	goto b
m:
	g = h
	e = 11
	j = i
	goto b
n:
	g = h
	e = 10
	j = i
	goto b
o:
	g = h
	e = 9
	j = i
	goto b
p:
	g = h
	e = 8
	j = i
	goto b
q:
	g = h
	e = 7
	j = i
	goto b
r:
	g = h
	e = 6
	j = i
	goto b
s:
	g = h
	e = 5
	j = i
	goto b
t:
	g = h
	e = 4
	j = i
	goto b
u:
	g = h
	e = 3
	j = i
	goto b
v:
	g = h
	e = 2
	j = i
	goto b
w:
	V = 1
	u = V
	ab = i
	aQ = V
	aR = R
	k = V
	goto e
Q:
	Y = g
	goto R
U:
	aP = Y
	goto V
y:
	bk = base.B2i32(bi != ab)
	goto z
A:
	E = l1
	F = D
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bx != 0 {
		goto ac
	}
ad:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(E+2))))
	if bA != 0 {
		goto ae
	}
af:
	ad = F + 2
	if l2&-2 != ad {
		E = E + 4
		F = ad
		goto ab
	}
	if l2&1 == 0 {
		goto c
	}
	ae = ad
	goto B
ac:
	ac = 1
	by = b + bx<<(uint(ac)%32)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	cH = bz + ac
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(cH)
	*(*uint16)(unsafe.Add(a, uint32(l5+bz<<(uint(ac)%32)))) = uint16(F)
	goto ad
ae:
	G = 1
	bB = b + bA<<(uint(G)%32)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	cI = bC + G
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(cI)
	cJ = F + G
	*(*uint16)(unsafe.Add(a, uint32(l5+bC<<(uint(G)%32)))) = uint16(cJ)
	goto af
C:
	if 9 < uint32(k) {
		d = 1
		goto a
	}
	s = 257
	H = 1
	I = 17917328
	J = 17917392
	K = v
	goto d
D:
	s = bI
	H = v
	I = bK
	J = bJ
	K = bH
	goto d
ag:
	if p != 0 {
		goto ah
	}
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cV + ah<<2
	ca = k
	goto x
F:
	aj = 0
	ak = 96
	goto g
I:
	p = (t-ao)&x + t
	goto J
K:
	if u == o {
		goto ag
	}
	bZ = 1
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l5+P<<(uint(bZ)%32)))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cP<<(uint(bZ)%32)))))
	l = cQ
	goto L
M:
	z = w
	goto N
O:
	aq = l
	b2 = b1
	ar = q + -32 + l<<1
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	b3 = b2 - cR
	if 0 < b3 {
		goto ak
	}
	as = aq - z
al:
	b6 = int32(1) << (uint(as) % 32)
	at = as
	goto P
ak:
	b4 = 1
	b5 = aq + b4
	if uint32(b5) < uint32(u) {
		aq = b5
		b2 = b3 << (uint(b4) % 32)
		ar = ar + 2
		goto aj
	}
	as = u - z
	goto al
ah:
	ax = L + p<<2
	cT = 0
	*(*uint16)(unsafe.Add(a, uint32(ax)+2)) = uint16(cT)
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(am)
	cU = 64
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cU)
	goto ai
}
func Fn1378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, gz, gA, gB, gC, gD, D, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var c, e, dj, aB, dk, dl, J, dm, K, gN, gO, gP, gQ, gR, gS, gT int32
	var f, gU, gV, bS, dn, X, d, aC, y, gW, do, Y, gX, r, gY, dp int32
	var bT, gZ, g0, g1, g2, g3, aD, g4, g5, g6, g7, bU, aE, dq, dr, g8 int32
	var g9, ha, hb, hc, hd, he, ds, hf, hg, bV, bW, aF, hh, dt, hi, hj int32
	var du, hk, hl, dv, hm, hn, ho, hp, hq, hr, aG, hs, ht, hu, dw, hv int32
	var aH, hw, aI, hx, aJ, dx, aK, bX, hy, bY, hz, hA, hB, hC, hD, aL int32
	var hE, hF, hG, hH, bZ, aM, dy, dz, hI, hJ, hK, hL, hM, hN, hO, dA int32
	var hP, hQ, b0, b1, aN, hR, dB, hS, hT, dC, hU, hV, dD, hW, hX, hY int32
	var hZ, h0, h1, aO, h2, h3, h4, dE, dF, h5, Z, h6, dG, dH, w, dI int32
	var h7, dJ, h8, h9, dK, b2, dL, ia, aP, dM, ib, ic, dN, b3, dO, id int32
	var aQ, dP, ie, ig, dQ, b4, dR, ih, O, dS, dT, dU, dV, dW, b5, b6 int32
	var aa, H, ii, dX, ab, aR, ij, dY, b7, ik, dZ, b8, E, aS, il, im int32
	var aT, in, b9, io, ip, iq, ir, is, aU, it, iu, iv, iw, ca, aV, d0 int32
	var d1, ix, iy, iz, iA, iB, iC, iD, d2, iE, iF, cb, cc, aW, iG, d3 int32
	var iH, iI, d4, iJ, iK, d5, iL, iM, iN, iO, iP, iQ, aX, iR, iS, iT int32
	var d6, iU, aY, iV, aZ, iW, a0, d7, ac, cd, iX, ce, iY, iZ, i0, i1 int32
	var i2, a1, i3, i4, i5, i6, cf, a2, d8, d9, i7, i8, i9, ja, jb, jc int32
	var jd, ea, je, jf, cg, ch, a3, jg, eb, jh, ji, ec, jj, jk, ed, jl int32
	var jm, jn, jo, jp, jq, a4, jr, js, jt, ee, ju, ad, jv, ef, eg, eh int32
	var ei, t, jw, ej, jx, jy, ek, ci, el, jz, a5, em, jA, jB, en, cj int32
	var eo, jC, a6, ep, jD, jE, eq, ck, er, jF, ae, es, et, eu, a7, a8 int32
	var F, I, jG, jH, a9, af, jI, jJ, jK, cl, jL, ba, bb, jM, cm, jN int32
	var jO, jP, jQ, jR, bc, jS, jT, jU, jV, cn, bd, ev, ew, jW, jX, jY int32
	var jZ, j0, j1, j2, ex, j3, j4, co, cp, be, j5, ey, j6, j7, ez, j8 int32
	var j9, eA, ka, kb, kc, kd, ke, kf, bf, kg, kh, ki, eB, kj, s, kk int32
	var kl, bg, km, kn, ko, eC, kp, cq, eD, kq, kr, eE, cr, eF, ks, bh int32
	var eG, kt, ku, eH, cs, eI, kv, bi, eJ, kw, kx, eK, ct, eL, ky, P int32
	var eM, eN, eO, eP, eQ, eR, Q, bj, cu, x, cv, u, kz, eS, ag, v int32
	var A, kA, eT, kB, kC, kD, kE, kF, kG, bk, kH, kI, kJ, kK, R, eU int32
	var cw, eV, kL, kM, kN, kO, kP, kQ, kR, cx, kS, cy, bl, eW, cz, kT int32
	var eX, bm, kU, eY, eZ, e0, kV, e1, e2, bn, cA, bo, kW, e3, kX, kY int32
	var S, kZ, cB, bp, cC, e4, cD, cE, bq, e5, cF, e6, k0, br, e7, k1 int32
	var bs, k2, k3, k4, k5, k6, ah, k7, k8, k9, la, lb, cG, cH, ai, e8 int32
	var e9, lc, ld, le, lf, lg, lh, li, cI, lj, lk, cJ, fa, ll, cK, fb int32
	var bt, lm, ln, bu, lo, fc, fd, lp, lq, cL, lr, ls, lt, lu, cM, lv int32
	var lw, fe, lx, ff, ly, fg, fh, fi, lz, lA, lB, lC, lD, lE, aj, lF int32
	var lG, lH, fj, fk, lI, fl, lJ, fm, fn, fo, fp, lK, lL, lM, lN, lO int32
	var lP, bv, lQ, lR, lS, cN, lT, B, lU, lV, bw, C, lW, lX, lY, fq int32
	var lZ, cO, cP, l2, l3, l4, cQ, l5, bx, l6, cR, l7, l8, l9, ma, mb int32
	var fr, mc, md, by, fs, me, mf, mg, mh, mi, mj, mk, ft, ml, fu, L int32
	var fv, mm, mn, mo, fw, mp, mq, cS, mr, fx, ms, mt, mu, mv, mw, mx int32
	var my, fy, mz, mA, mB, fz, mC, cT, mD, bz, mE, mF, mG, mH, mI, bA int32
	var mJ, mK, mL, mM, ak, fA, fB, fC, mN, mO, mP, mQ, mR, mS, mT, cU int32
	var mU, fD, fE, cV, bB, bC, mV, fF, bD, fG, mW, mX, T, al, mY, fH int32
	var mZ, m0, fI, fJ, cW, fK, m1, fL, m2, m3, fM, cX, fN, fO, fP, fQ int32
	var m4, m5, m6, m7, m8, m9, bE, na, nb, nc, nd, ne, nf, am, ng, nh int32
	var ni, fR, nj, fS, U, an, nk, bF, nl, fT, nm, nn, no, np, nq, bG int32
	var nr, ns, nt, nu, bH, cY, cZ, c0, nv, nw, nx, ny, nz, nA, nB, nC int32
	var fU, fV, nD, nE, fW, nF, nG, nH, nI, nJ, nK, nL, bI, nM, nN, nO int32
	var fX, nP, c1, nQ, bJ, nR, c2, nS, nT, nU, nV, nW, fY, nX, nY, bK int32
	var fZ, nZ, n0, n1, n2, n3, n4, n5, f0, n6, f1, N, f2, n7, n8, n9 int32
	var f3, oa, ob, c3, oc, f4, od, oe, of, og, oh, oi, oj, f5, ok, ol int32
	var om, f6, on, f7, oo, op, bL, oq, or, ao, ap, aq, ar, as, at, V int32
	var au, os, av, c4, c5, c6, aw, c7, c8, c9, da, ot, bM, ou, ov, ow int32
	var ox, oy, bN, oz, oA, oB, oC, ax, f8, f9, ga, oD, oE, oF, oG, oH int32
	var oI, oJ, db, oK, gb, gc, dc, bO, bP, oL, gd, bQ, ge, oM, oN, W int32
	var ay, oO, gf, oP, oQ, gg, gh, dd, gi, oR, gj, oS, oT, gk, de, gl int32
	var gm, gn, gp, oU, oV, oW, oX, oY, oZ, bR, o0, o1, o2, o3, o4, o5 int32
	var df, o6, dg, o7, o8, o9, pa, pb, gq, pc, pd, az, gr, pe, pf, pg int32
	var ph, pi, pj, pk, dh, pl, pm, gs, aA, gt, pn, po, gu, pp, pq, pr int32
	var ps, di, pt, gv, pu, pv, gw, gx, pw, px, py, pz, pA, pB, gy, pC int32
	var pD, pE, pF, pG, g, h, i, j, k, l, n, o, p, q, pH, pI int32
	var pJ, pK, pL, pM, G, pN, pO, pP int32
	z = 0
	gz = m.G1
	if gz == 2 {
		goto L
	}
	c = l0
	e = l1
	dj = z
	aB = z
	dk = z
	dl = z
	J = z
	dm = z
	K = z
M:
	gN = m.G1
	if gN == 2 {
		goto N
	}
	f = z
O:
	gU = m.G1
	if gU == 0 {
		goto P
	}
	X = dj
	d = dk
	aC = dl
	y = dm
Q:
	gW = m.G1
	if gW == 0 {
		goto R
	}
	r = aC
S:
	gY = m.G1
	dp = 0
	if base.B2i32(gY == dp)|base.B2i32(f == dp) != 0 {
		goto T
	}
	aH = X
U:
	hw = m.G1
	if hw != 0 {
		goto V
	}
	aI = base.B2i32(aH != 2)
W:
	hx = m.G1
	if hx == 0 {
		goto X
	}
	aK = aH
	bX = aI
Y:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
	Z = aK
aa:
	h6 = m.G1
	if h6 == 0 {
		goto ab
	}
	dH = bX
ac:
	w = Z
	dI = dH
ad:
	h7 = m.G1
	if h7 == 0 {
		goto ae
	}
	dT = w
	dU = dI
	dV = J
	dW = K
af:
	b5 = dT
	b6 = dU
	aa = dV
	H = dW
g:
	ii = m.G1
	if ii == 0 {
		goto ag
	}
	E = b5
	aS = b6
ah:
	il = m.G1
	if il == 0 {
		goto ai
	}
	aT = aS
aj:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(f == 2) != 0 {
		goto ak
	}
	aY = aa
al:
	iV = m.G1
	if iV != 0 {
		goto am
	}
	aZ = base.B2i32(aY != 2)
an:
	iW = m.G1
	if iW == 0 {
		goto ao
	}
	ac = aZ
	cd = aY
ap:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(f == 3) != 0 {
		goto aq
	}
	ad = cd
ar:
	jv = m.G1
	if jv == 0 {
		goto as
	}
	eg = E
at:
	eh = eg
	ei = ac
	t = ad
au:
	jw = m.G1
	if jw == 0 {
		goto av
	}
	es = eh
	et = ei
	eu = H
aw:
	a7 = es
	a8 = et
	F = t
	I = eu
e:
	jG = m.G1
	if jG == 0 {
		goto ax
	}
	a9 = a7
	af = a8
ay:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(f == 4) != 0 {
		goto az
	}
aA:
	jK = m.G1
	if jK == 0 {
		goto aB
	}
	ba = a9
	bb = af
aC:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(f == 5) != 0 {
		goto aD
	}
	s = ba
aE:
	kk = m.G1
	if kk == 0 {
		goto aF
	}
	bg = bb
aG:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
	eC = r
aI:
	kp = m.G1
	if kp == 0 {
		goto aJ
	}
	eN = s
	eO = bg
	eP = eC
	eQ = y
	eR = I
aK:
	Q = eN
	bj = eO
	cu = eP
	x = F
	cv = eQ
	u = eR
h:
	kz = m.G1
	if kz == 0 {
		goto aL
	}
	ag = bj
	v = cu
	A = cv
aM:
	kA = m.G1
	if ag != 0 {
		goto aN
	}
	eT = 1
aO:
	if eT != 0 {
		goto aP
	}
	fS = e
	U = Q
	an = ag
aQ:
	nk = m.G1
	if nk != 0 {
		goto aR
	}
	bF = d + 108
aS:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
	c1 = bF
aU:
	nQ = m.G1
	if nQ == 0 {
		goto aV
	}
	bJ = c1
aW:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(f == 14) != 0 {
		goto aX
	}
	f7 = bJ
aY:
	oo = m.G1
	if oo == 0 {
		goto aZ
	}
	bL = f7
a0:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(f == 15) != 0 {
		goto a1
	}
a2:
	ao = c
	ap = bL
	aq = U
	ar = an
	as = v
	at = x
	V = A
	au = u
b:
	os = m.G1
	if os == 0 {
		goto a3
	}
	av = ao
	c4 = ap
	c5 = aq
	c6 = ar
	aw = d
	c7 = as
	c8 = at
	c9 = V
	da = au
a4:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(f == 16) != 0 {
		goto a5
	}
a6:
	o4 = m.G1
	if o4 == 0 {
		goto a7
	}
	df = av
a8:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(f == 17) != 0 {
		goto a9
	}
ba:
	pG = m.G1
	if pG == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 36
	gD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(D)))
	gF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = gE
	e = gM
	dj = gF
	aB = gG
	dk = gH
	dl = gI
	J = gJ
	dm = gK
	K = gL
	goto M
a:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = q
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = p
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 36
	m.StepsLeft = b
	return 0
N:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	f = gT
	goto O
P:
	gV = m.G0
	bS = gV - 112
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+108)) = e
	dn = *(*int32)(unsafe.Add(a, uint32(c)+96))
	X = dn
	d = bS
	aC = base.B2i32(dn == 2)
	y = 0
	goto Q
R:
	if aC != 0 {
		ao = c
		ap = e
		aq = X
		ar = aB
		as = aC
		at = J
		V = y
		au = K
		goto b
	}
	if e == 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	Y = e + 4
c:
	gX = *(*int32)(unsafe.Add(a, uint32(Y)))
	r = gX
	goto S
i:
	switch e {
	case 0:
		Y = 18728596
		goto c
	default:
	case 2:
		goto bc
	case 6:
		goto bd
	}
	if e&1 != 0 {
		goto be
	}
	do = 18730076
bf:
	Y = do
	goto c
bd:
	Y = 18728592
	goto c
bc:
	Y = 18728588
	goto c
be:
	do = 18728524
	goto bf
T:
	bT = 0
	gZ = m.G1
	if gZ == 2 {
		goto bg
	}
	bU = X
	aE = r
	dq = bT
	dr = bT
bh:
	g8 = m.G1
	if g8 == 2 {
		goto bi
	}
	ds = bT
bj:
	hf = m.G1
	if hf == 0 {
		goto bk
	}
	bW = dq
	aF = dr
bl:
	hh = m.G1
	dt = 0
	if base.B2i32(hh == dt)|base.B2i32(ds == dt) != 0 {
		goto bm
	}
	du = aE
bn:
	hk = m.G1
	if hk == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hv = m.G1
	if hv == 1 {
		g = c
		h = e
		i = X
		j = aB
		k = d
		l = r
		n = J
		o = y
		p = K
		q = 0
		goto a
	}
	aH = dw
	goto U
bg:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 16
	g3 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bU = g4
	aE = g5
	dq = g7
	dr = g6
	goto bh
bp:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = 0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bW
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 16
	dw = 0
	goto j
bi:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	ds = he
	goto bj
bk:
	hg = m.G0
	bV = hg - 16
	m.G0 = bV
	bW = bV + 12
	aF = bV
	goto bl
bm:
	m.StepsLeft = b - 1
	hi = Fn4651(m, bU, aE, bW)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		goto bp
	}
	du = hi
	goto bn
bo:
	hl = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.G0 = aF + 16
	if du != 0 {
		goto bq
	}
	dv = 2
br:
	dw = dv
	goto j
bq:
	dv = hl
	goto br
V:
	aI = aB
	goto W
X:
	if aI != 0 {
		w = aH
		dI = aI
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dx = base.B2i32(aJ&-3 == 0)
	if aJ&-3 == 0 {
		b5 = aJ
		b6 = dx
		aa = J
		H = K
		goto g
	}
	aK = aJ
	bX = dx
	goto Y
Z:
	bY = 0
	hz = m.G1
	if hz == 2 {
		goto bs
	}
	bZ = aK
	aM = r
	dy = bY
	dz = bY
bt:
	hI = m.G1
	if hI == 2 {
		goto bu
	}
	dA = bY
bv:
	hP = m.G1
	if hP == 0 {
		goto bw
	}
	b1 = dy
	aN = dz
bx:
	hR = m.G1
	dB = 0
	if base.B2i32(hR == dB)|base.B2i32(dA == dB) != 0 {
		goto by
	}
	dC = aM
bz:
	hU = m.G1
	if hU == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = 1
	h5 = m.G1
	if h5 == dF {
		g = c
		h = e
		i = aK
		j = bX
		k = d
		l = r
		n = J
		o = y
		p = K
		q = dF
		goto a
	}
	Z = dE
	goto aa
bs:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 16
	hD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(aL)))
	hF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bZ = hE
	aM = hF
	dy = hH
	dz = hG
	goto bt
bB:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = b1
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 16
	dE = 0
	goto k
bu:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	dA = hO
	goto bv
bw:
	hQ = m.G0
	b0 = hQ - 16
	m.G0 = b0
	b1 = b0 + 12
	aN = b0
	goto bx
by:
	m.StepsLeft = b - 1
	hS = Fn4651(m, bZ, aM, b1)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		goto bB
	}
	dC = hS
	goto bz
bA:
	hV = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.G0 = aN + 16
	if dC != 0 {
		goto bC
	}
	dD = 2
bD:
	dE = dD
	goto k
bC:
	dD = hV
	goto bD
ab:
	dG = base.B2i32(Z == 2)
	if Z == 2 {
		b5 = Z
		b6 = dG
		aa = J
		H = K
		goto g
	}
	dH = dG
	goto ac
ae:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if dJ&8192 != 0 {
		goto bE
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	h9 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	dK = h8
	b2 = h9
bF:
	dL = 2
	if b2 == 0 {
		aP = dL
		goto l
	}
	if b2 <= 0 {
		aP = dL
		goto l
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dK+0)))
	aP = ia
l:
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	if dM&8192 != 0 {
		goto bG
	}
	ib = *(*int32)(unsafe.Add(a, uint32(w+20)))
	ic = *(*int32)(unsafe.Add(a, uint32(w+12)))
	dN = ib
	b3 = ic
bH:
	dO = 2
	if b3 == 0 {
		aQ = dO
		goto m
	}
	if b3 <= 2 {
		aQ = dO
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	aQ = id
m:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if dP&8192 != 0 {
		goto bI
	}
	ie = *(*int32)(unsafe.Add(a, uint32(w+20)))
	ig = *(*int32)(unsafe.Add(a, uint32(w+12)))
	dQ = ie
	b4 = ig
bJ:
	dR = 2
	if b4 == 0 {
		O = dR
		goto n
	}
	if b4 <= 1 {
		O = dR
		goto n
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	O = ih
n:
	dS = base.B2i32(O != 2)
	if O != 2 {
		Q = O
		bj = aP
		cu = r
		x = dS
		cv = y
		u = aQ
		goto h
	}
	dT = O
	dU = aP
	dV = dS
	dW = aQ
	goto af
bE:
	dK = w + 12
	b2 = int32(uint32(dJ)>>15) & 127
	goto bF
bG:
	dN = w + 12
	b3 = int32(uint32(dM)>>15) & 127
	goto bH
bI:
	dQ = w + 12
	b4 = int32(uint32(dP)>>15) & 127
	goto bJ
ag:
	if e == 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	ab = e + 4
d:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR == 0 {
		goto bK
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if ij&8220 != 0 {
		goto bL
	}
	dZ = aR
bM:
	b8 = dZ
bN:
	E = b8
	aS = base.B2i32(r == b8)
	goto ah
o:
	switch e {
	case 0:
		ab = 18728596
		goto d
	default:
	case 2:
		goto bO
	case 6:
		goto bP
	}
	if e&1 != 0 {
		goto bQ
	}
	dX = 18730076
bR:
	ab = dX
	goto d
bP:
	ab = 18728592
	goto d
bO:
	ab = 18728588
	goto d
bQ:
	dX = 18728524
	goto bR
bK:
	b8 = 0
	goto bN
bL:
	dY = aR
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(dY+20)))
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if ik&8220 != 0 {
		dY = b7
		goto bS
	}
	dZ = b7
	goto bM
ai:
	if aS != 0 {
		a7 = E
		a8 = aS
		F = aa
		I = H
		goto e
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aT = im
	goto aj
ak:
	b9 = 0
	io = m.G1
	if io == 2 {
		goto bT
	}
	ca = aT
	aV = E
	d0 = b9
	d1 = b9
bU:
	ix = m.G1
	if ix == 2 {
		goto bV
	}
	d2 = b9
bW:
	iE = m.G1
	if iE == 0 {
		goto bX
	}
	cc = d0
	aW = d1
bY:
	iG = m.G1
	d3 = 0
	if base.B2i32(iG == d3)|base.B2i32(d2 == d3) != 0 {
		goto bZ
	}
	d4 = aV
b0:
	iJ = m.G1
	if iJ == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iU = m.G1
	if iU == 1 {
		g = c
		h = e
		i = E
		j = aT
		k = d
		l = r
		n = aa
		o = y
		p = H
		q = 2
		goto a
	}
	aY = d6
	goto al
bT:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 16
	is = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(aU)))
	iu = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ca = it
	aV = iu
	d0 = iw
	d1 = iv
	goto bU
b2:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = 0
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ca
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cc
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 16
	d6 = 0
	goto p
bV:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	d2 = iD
	goto bW
bX:
	iF = m.G0
	cb = iF - 16
	m.G0 = cb
	cc = cb + 12
	aW = cb
	goto bY
bZ:
	m.StepsLeft = b - 1
	iH = Fn4651(m, ca, aV, cc)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		goto b2
	}
	d4 = iH
	goto b0
b1:
	iK = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	m.G0 = aW + 16
	if d4 != 0 {
		goto b3
	}
	d5 = 2
b4:
	d6 = d5
	goto p
b3:
	d5 = iK
	goto b4
am:
	aZ = aT
	goto an
ao:
	if aZ != 0 {
		eh = E
		ei = aZ
		t = aY
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	d7 = base.B2i32(a0&-3 == 0)
	if a0&-3 == 0 {
		a7 = E
		a8 = a0
		F = d7
		I = H
		goto e
	}
	ac = a0
	cd = d7
	goto ap
aq:
	ce = 0
	iY = m.G1
	if iY == 2 {
		goto b5
	}
	cf = ac
	a2 = E
	d8 = ce
	d9 = ce
b6:
	i7 = m.G1
	if i7 == 2 {
		goto b7
	}
	ea = ce
b8:
	je = m.G1
	if je == 0 {
		goto b9
	}
	ch = d8
	a3 = d9
ca:
	jg = m.G1
	eb = 0
	if base.B2i32(jg == eb)|base.B2i32(ea == eb) != 0 {
		goto cb
	}
	ec = a2
cc:
	jj = m.G1
	if jj == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ju = m.G1
	if ju == 1 {
		g = c
		h = e
		i = E
		j = ac
		k = d
		l = r
		n = cd
		o = y
		p = H
		q = 3
		goto a
	}
	ad = ee
	goto ar
b5:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 16
	i2 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	i4 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	cf = i3
	a2 = i4
	d8 = i6
	d9 = i5
	goto b6
ce:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cf
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ch
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	ee = 0
	goto q
b7:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	ea = jd
	goto b8
b9:
	jf = m.G0
	cg = jf - 16
	m.G0 = cg
	ch = cg + 12
	a3 = cg
	goto ca
cb:
	m.StepsLeft = b - 1
	jh = Fn4651(m, cf, a2, ch)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		goto ce
	}
	ec = jh
	goto cc
cd:
	jk = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.G0 = a3 + 16
	if ec != 0 {
		goto cf
	}
	ed = 2
cg:
	ee = ed
	goto q
cf:
	ed = jk
	goto cg
as:
	ef = base.B2i32(ad == 2)
	if ad == 2 {
		a7 = ef
		a8 = ac
		F = ad
		I = H
		goto e
	}
	eg = ef
	goto at
av:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if ej&8192 != 0 {
		goto ch
	}
	jx = *(*int32)(unsafe.Add(a, uint32(t+20)))
	jy = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ek = jx
	ci = jy
ci:
	el = 2
	if ci == 0 {
		a5 = el
		goto r
	}
	if ci <= 0 {
		a5 = el
		goto r
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ek+0)))
	a5 = jz
r:
	em = *(*int32)(unsafe.Add(a, uint32(t)))
	if em&8192 != 0 {
		goto cj
	}
	jA = *(*int32)(unsafe.Add(a, uint32(t+20)))
	jB = *(*int32)(unsafe.Add(a, uint32(t+12)))
	en = jA
	cj = jB
ck:
	eo = 2
	if cj == 0 {
		a6 = eo
		goto s
	}
	if cj <= 2 {
		a6 = eo
		goto s
	}
	jC = *(*int32)(unsafe.Add(a, uint32(en+8)))
	a6 = jC
s:
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if ep&8192 != 0 {
		goto cl
	}
	jD = *(*int32)(unsafe.Add(a, uint32(t+20)))
	jE = *(*int32)(unsafe.Add(a, uint32(t+12)))
	eq = jD
	ck = jE
cm:
	er = 2
	if ck == 0 {
		ae = er
		goto t
	}
	if ck <= 1 {
		ae = er
		goto t
	}
	jF = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	ae = jF
t:
	if ae != 2 {
		Q = ae
		bj = a5
		cu = r
		x = t
		cv = y
		u = a6
		goto h
	}
	es = ae
	et = a5
	eu = a6
	goto aw
ch:
	ek = t + 12
	ci = int32(uint32(ej)>>15) & 127
	goto ci
cj:
	en = t + 12
	cj = int32(uint32(em)>>15) & 127
	goto ck
cl:
	eq = t + 12
	ck = int32(uint32(ep)>>15) & 127
	goto cm
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	jH = *(*int32)(unsafe.Add(a, uint32(c)+96))
	a9 = jH
	af = d + 24
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4626(m, a9, 915, af)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		g = c
		h = e
		i = a9
		j = af
		k = d
		l = r
		n = F
		o = y
		p = I
		q = 4
		goto a
	}
	goto aA
aB:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cl == 2 {
		ao = c
		ap = e
		aq = cl
		ar = af
		as = r
		at = F
		V = y
		au = I
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ba = cl
	bb = jL
	goto aC
aD:
	cm = 0
	jN = m.G1
	if jN == 2 {
		goto cn
	}
	cn = bb
	bd = ba
	ev = cm
	ew = cm
co:
	jW = m.G1
	if jW == 2 {
		goto cp
	}
	ex = cm
cq:
	j3 = m.G1
	if j3 == 0 {
		goto cr
	}
	cp = ev
	be = ew
cs:
	j5 = m.G1
	ey = 0
	if base.B2i32(j5 == ey)|base.B2i32(ex == ey) != 0 {
		goto ct
	}
	ez = bd
cu:
	j8 = m.G1
	if j8 == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kj = m.G1
	if kj == 1 {
		g = c
		h = e
		i = ba
		j = bb
		k = d
		l = r
		n = F
		o = y
		p = I
		q = 5
		goto a
	}
	s = eB
	goto aE
cn:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 16
	jR = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(bc)))
	jT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	cn = jS
	bd = jT
	ev = jV
	ew = jU
	goto co
cw:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = 0
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cn
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cp
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	eB = 0
	goto u
cp:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	ex = j2
	goto cq
cr:
	j4 = m.G0
	co = j4 - 16
	m.G0 = co
	cp = co + 12
	be = co
	goto cs
ct:
	m.StepsLeft = b - 1
	j6 = Fn4651(m, cn, bd, cp)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto cw
	}
	ez = j6
	goto cu
cv:
	j9 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	m.G0 = be + 16
	if ez != 0 {
		goto cx
	}
	eA = 2
cy:
	eB = eA
	goto u
cx:
	eA = j9
	goto cy
aF:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bg = kl
	goto aG
aH:
	m.StepsLeft = b - 1
	kn = Fn4667(m, bg, r, s)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		g = c
		h = e
		i = s
		j = bg
		k = d
		l = r
		n = F
		o = y
		p = I
		q = 6
		goto a
	}
	eC = kn
	goto aI
aJ:
	cq = 0
	eD = *(*int32)(unsafe.Add(a, uint32(s)))
	if eD&8192 != 0 {
		goto cz
	}
	kq = *(*int32)(unsafe.Add(a, uint32(s+20)))
	kr = *(*int32)(unsafe.Add(a, uint32(s+12)))
	eE = kq
	cr = kr
cA:
	eF = 2
	if cr == 0 {
		bh = eF
		goto v
	}
	if cr <= cq {
		bh = eF
		goto v
	}
	ks = *(*int32)(unsafe.Add(a, uint32(eE+0)))
	bh = ks
v:
	eG = *(*int32)(unsafe.Add(a, uint32(s)))
	if eG&8192 != 0 {
		goto cB
	}
	kt = *(*int32)(unsafe.Add(a, uint32(s+20)))
	ku = *(*int32)(unsafe.Add(a, uint32(s+12)))
	eH = kt
	cs = ku
cC:
	eI = 2
	if cs == 0 {
		bi = eI
		goto w
	}
	if cs <= 2 {
		bi = eI
		goto w
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eH+8)))
	bi = kv
w:
	eJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if eJ&8192 != 0 {
		goto cD
	}
	kw = *(*int32)(unsafe.Add(a, uint32(s+20)))
	kx = *(*int32)(unsafe.Add(a, uint32(s+12)))
	eK = kw
	ct = kx
cE:
	eL = 2
	if ct == 0 {
		P = eL
		goto x
	}
	if ct <= 1 {
		P = eL
		goto x
	}
	ky = *(*int32)(unsafe.Add(a, uint32(eK+4)))
	P = ky
x:
	eM = base.B2i32(P == 2)
	if P == 2 {
		ao = c
		ap = e
		aq = P
		ar = bh
		as = eM
		at = F
		V = cq
		au = bi
		goto b
	}
	eN = P
	eO = bh
	eP = eM
	eQ = cq
	eR = bi
	goto aK
cz:
	eE = s + 12
	cr = int32(uint32(eD)>>15) & 127
	goto cA
cB:
	eH = s + 12
	cs = int32(uint32(eG)>>15) & 127
	goto cC
cD:
	eK = s + 12
	ct = int32(uint32(eJ)>>15) & 127
	goto cE
aL:
	eS = 1
	ag = base.B2i32(u&2 == 0)
	v = bj >> (uint(eS) % 32)
	A = eS
	goto aM
aN:
	eT = kA
	goto aO
aP:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(f == 7) != 0 {
		goto cF
	}
	B = ag
cG:
	lU = m.G1
	if lU == 0 {
		goto cH
	}
	bw = e
	C = Q
cI:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(f == 8) != 0 {
		goto cJ
	}
	fq = bw
cK:
	lZ = m.G1
	if lZ == 0 {
		goto cL
	}
	cP = fq
cM:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(f == 9) != 0 {
		goto cN
	}
	cQ = cP
cO:
	l5 = m.G1
	if l5 == 0 {
		goto cP
	}
	bx = cQ
cQ:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(f == 10) != 0 {
		goto cR
	}
	cT = bx
cS:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(f == 11) != 0 {
		goto cT
	}
cU:
	ne = m.G1
	if ne == 0 {
		goto cV
	}
	am = cT
cW:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(f == 12) != 0 {
		goto cX
	}
cY:
	ni = m.G1
	if ni == 0 {
		goto cZ
	}
	fS = am
	U = C
	an = B
	goto aQ
cF:
	kC = m.G1
	if kC == 2 {
		goto c0
	}
	R = c
	eU = z
	cw = z
	eV = z
c1:
	kL = m.G1
	if kL == 2 {
		goto c2
	}
	cx = z
c3:
	kS = m.G1
	if kS == 0 {
		goto c4
	}
	bn = eU
	cA = cw
	bo = eV
c5:
	kW = m.G1
	e3 = 0
	if base.B2i32(kW == e3)|base.B2i32(cx == e3) != 0 {
		goto c6
	}
	S = cA
c7:
	kZ = m.G1
	if kZ == 0 {
		goto c8
	}
	br = R
	e7 = bn
c9:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(cx == 1) != 0 {
		goto da
	}
	fl = br
db:
	lJ = m.G1
	if lJ == 0 {
		cN = fl
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	lT = m.G1
	if lT == 1 {
		g = c
		h = e
		i = Q
		j = ag
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 7
		goto a
	}
	B = cN
	goto cG
c0:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 16
	kG = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(bk)))
	kI = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	R = kH
	eU = kI
	cw = kK
	eV = kJ
	goto c1
y:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = fp
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = fm
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bo
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 16
	cN = 0
	goto f
c2:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	cx = kR
	goto c3
c4:
	cy = *(*int32)(unsafe.Add(a, uint32(R)+32))
	bl = R + 8
	if cy == bl {
		goto dc
	}
	eW = 0
	cz = cy
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	eX = base.B2i32(kT != 0) + eW
	bm = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	kU = base.B2i32(bl != bm)
	if bl != bm {
		eW = eX
		cz = bm
		goto dd
	}
	eY = eX
	eZ = bm
	e0 = kU
de:
	kV = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	e1 = 0
	e2 = eY + base.B2i32(kV != e1)
	if e2 == e1 {
		cN = 2
		goto f
	}
	bn = e2<<2 + 4
	cA = e0
	bo = bl
	goto c5
dc:
	eY = 0
	eZ = cy
	e0 = cw
	goto de
c6:
	m.StepsLeft = b - 1
	kX = Fn4485(m, bn)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		fm = R
		fn = bn
		fo = cA
		fp = 0
		goto y
	}
	S = kX
	goto c7
c8:
	cB = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if cB == bo {
		goto df
	}
	bp = 0
	cC = cB
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	if e4 != 0 {
		goto dh
	}
	cD = bp
di:
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if bo != cE {
		bp = cD
		cC = cE
		goto dg
	}
	bq = cD
	e5 = cE
dj:
	cF = *(*int32)(unsafe.Add(a, uint32(e5)+16))
	if cF != 0 {
		goto dk
	}
	e6 = bq
dl:
	*(*int32)(unsafe.Add(a, uint32(S))) = e6
	k0 = *(*int32)(unsafe.Add(a, _consts[4]))
	br = k0
	e7 = cF
	goto c9
df:
	bq = 0
	e5 = cB
	goto dj
dh:
	*(*int32)(unsafe.Add(a, uint32(S+4+bp<<2))) = e4
	cD = bp + 1
	goto di
dk:
	*(*int32)(unsafe.Add(a, uint32(S+bq<<2)+4)) = cF
	e6 = bq + 1
	goto dl
da:
	bs = 0
	k2 = m.G1
	if k2 == 2 {
		goto dm
	}
	cG = br
	cH = S
	ai = 17920516
	e8 = bs
	e9 = bs
dn:
	lc = m.G1
	if lc == 2 {
		goto do
	}
	cI = bs
dp:
	lj = m.G1
	if lj == 0 {
		goto dq
	}
	cK = e8
	fb = bs
	bt = e9
dr:
	lm = m.G1
	if lm == 0 {
		goto ds
	}
	bu = cG
dt:
	lo = m.G1
	fc = 0
	if base.B2i32(lo == fc)|base.B2i32(cI == fc) != 0 {
		goto du
	}
dv:
	lq = m.G1
	if lq == 0 {
		goto dw
	}
	cL = bu
dx:
	lr = m.G1
	if lr == 0 {
		goto dy
	}
	cM = bt
dz:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(cI == 1) != 0 {
		goto dA
	}
	ff = ai
dB:
	ly = m.G1
	if ly == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fk = 1
	lI = m.G1
	if lI == fk {
		fm = br
		fn = e7
		fo = S
		fp = fk
		goto y
	}
	fl = fj
	goto db
dm:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 20
	k6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	k8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	la = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	cG = k7
	cH = k8
	ai = k9
	e8 = lb
	e9 = la
	goto dn
A:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = fi
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = cK
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 20
	fj = 0
	goto z
do:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	cI = li
	goto dp
dq:
	lk = m.G0
	cJ = lk - 16
	m.G0 = cJ
	fa = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = fa
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(ai+60))))
	cK = cJ
	fb = base.B2i32(ll&2 == 0)
	bt = fa
	goto dr
ds:
	if fb != 0 {
		cL = cG
		goto dx
	}
	ln = *(*int32)(unsafe.Add(a, _consts[5]))
	bu = ln
	goto dt
du:
	fd = 0
	m.StepsLeft = b - 1
	Fn3887(m, bu, 16908128, fd)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		fg = bu
		fh = bt
		fi = fd
		goto A
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	ls = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls+12)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt+328)))
	cM = lu
	goto dz
dA:
	m.StepsLeft = b - 1
	lw = Fn4365(m, cM, cL, 0, cH, ai, 24)
	a = m.M
	b = m.StepsLeft
	fe = 1
	lx = m.G1
	if lx == fe {
		fg = cL
		fh = cM
		fi = fe
		goto A
	}
	ff = lw
	goto dB
dC:
	m.G0 = cK + 16
	fj = ff
	goto z
cH:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = B
	base.MemoryCopy(m, d+24, c, int32(80))
	base.MemoryFill(m, c, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	lV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lV
	bw = d + 8
	C = d + 20
	goto cI
cJ:
	m.StepsLeft = b - 1
	lX = Fn4042(m, 916, bw, C)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		g = c
		h = bw
		i = C
		j = B
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 8
		goto a
	}
	fq = lX
	goto cK
cL:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cO != 0 {
		av = c
		c4 = cO
		c5 = C
		c6 = B
		aw = d
		c7 = v
		c8 = x
		c9 = A
		da = u
		goto a4
	}
	cP = cO
	goto cM
cN:
	m.StepsLeft = b - 1
	l3 = Fn1347(m, c)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		g = c
		h = cP
		i = C
		j = B
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 9
		goto a
	}
	cQ = l3
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cQ
	bx = d + 4
	goto cQ
cR:
	cR = 0
	l7 = m.G1
	if l7 == 2 {
		goto dD
	}
	by = bx
	fs = cR
dE:
	me = m.G1
	if me == 2 {
		goto dF
	}
	ft = cR
dG:
	ml = m.G1
	if ml == 0 {
		goto dH
	}
	L = fs
	fv = cR
dI:
	mm = m.G1
	if mm == 0 {
		goto dJ
	}
dK:
	mo = m.G1
	fw = 0
	if base.B2i32(mo == fw)|base.B2i32(ft == fw) != 0 {
		goto dL
	}
	cS = L
dM:
	mr = m.G1
	if mr == 0 {
		goto dN
	}
dO:
	fx = cS
dP:
	ms = m.G1
	if ms == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mC = m.G1
	if mC == 1 {
		g = c
		h = bx
		i = C
		j = B
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 10
		goto a
	}
	cT = fz
	goto cS
dD:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 8
	mb = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(fr)))
	md = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	by = mc
	fs = md
	goto dE
dR:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = 0
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = by
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = L
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 8
	fz = 0
	goto B
dF:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ft = mk
	goto dG
dH:
	fu = *(*int32)(unsafe.Add(a, uint32(by)))
	L = fu
	fv = base.B2i32(fu == 0)
	goto dI
dJ:
	if fv != 0 {
		goto C
	}
	if L&3 != 0 {
		goto C
	}
	mn = *(*int32)(unsafe.Add(a, uint32(L)))
	if mn&31 == 5 {
		fx = L
		goto dP
	}
C:
	goto dK
dL:
	m.StepsLeft = b - 1
	mp = Fn5985(m, L, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		goto dR
	}
	cS = mp
	goto dM
dN:
	*(*int32)(unsafe.Add(a, uint32(by))) = cS
	goto dO
dQ:
	fz = fx
	goto B
cT:
	bz = 0
	mE = m.G1
	if mE == 2 {
		goto dS
	}
	ak = c
	fA = bz
	fB = bz
	fC = bz
dT:
	mN = m.G1
	if mN == 2 {
		goto dU
	}
	cU = bz
dV:
	mU = m.G1
	if mU == 0 {
		goto dW
	}
	cV = fA
	bB = fB
	bC = fC
dX:
	mV = m.G1
	if bB != 0 {
		goto dY
	}
	fF = 1
dZ:
	if fF != 0 {
		goto d0
	}
	cW = cV
	fK = bB
d1:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(cU == 1) != 0 {
		goto d2
	}
d3:
	m3 = m.G1
	if m3 == 0 {
		goto d4
	}
D:
	nd = m.G1
	if nd == 1 {
		g = c
		h = cT
		i = C
		j = B
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 11
		goto a
	}
	goto cU
dS:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 16
	mI = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	mK = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = mJ
	fA = mK
	fB = mL
	fC = mM
	goto dT
E:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = fQ
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ak
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = fP
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bC
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 16
	goto D
dU:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	cU = mT
	goto dV
dW:
	fD = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	fE = ak + 8
	cV = fD
	bB = base.B2i32(fD == fE)
	bC = fE
	goto dX
dY:
	fF = mV
	goto dZ
d0:
	bD = cV
	fG = bB
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = m.G1
	if mW == 0 {
		goto d6
	}
	T = bD
	al = fG
d7:
	mY = m.G1
	fH = 0
	if base.B2i32(mY == fH)|base.B2i32(cU == fH) != 0 {
		goto d8
	}
d9:
	m0 = m.G1
	if m0 == 0 {
		goto ea
	}
	fJ = al
eb:
	cW = T
	fK = fJ
	goto d1
d6:
	mX = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	T = mX
	al = bD
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn1334(m, al)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		fO = T
		fP = al
		fQ = 0
		goto E
	}
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn4434(m, al)
	a = m.M
	b = m.StepsLeft
	fI = base.B2i32(T != bC)
	if T != bC {
		bD = T
		fG = fI
		goto d5
	}
	fJ = fI
	goto eb
d2:
	m.StepsLeft = b - 1
	Fn1334(m, cW)
	a = m.M
	b = m.StepsLeft
	fL = 1
	m2 = m.G1
	if m2 == fL {
		fO = cW
		fP = fK
		fQ = fL
		goto E
	}
	goto d3
d4:
	fM = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if fM != 0 {
		goto ec
	}
ed:
	goto D
ec:
	cX = fM
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	m.StepsLeft = b - 1
	Fn4434(m, cX)
	a = m.M
	b = m.StepsLeft
	if fN != 0 {
		cX = fN
		goto ee
	}
	goto ed
cV:
	base.MemoryCopy(m, c, d+24, int32(80))
	nf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = nf
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn1384(m, c, v, am)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		g = c
		h = am
		i = C
		j = B
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 12
		goto a
	}
	goto cY
cZ:
	fR = d + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fR
	nj = *(*int32)(unsafe.Add(a, uint32(fR)))
	ao = nj
	ap = am
	aq = C
	ar = B
	as = v
	at = x
	V = 1
	au = u
	goto b
aR:
	bF = fS
	goto aS
aT:
	fT = 2
	nm = m.G1
	if nm == fT {
		goto ef
	}
	bH = U
	cY = 1
	cZ = bF
	c0 = fT
eg:
	nv = m.G1
	nw = m.G1
	if nw == 2 {
		goto eh
	}
	fU = 0
ei:
	if base.B2i32(nv == 0)|base.B2i32(fU == 0) != 0 {
		goto ej
	}
	fW = bH
ek:
	nF = m.G1
	if nF == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	nP = m.G1
	if nP == 1 {
		g = c
		h = bF
		i = U
		j = an
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 13
		goto a
	}
	c1 = fX
	goto aU
ef:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 16
	nq = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(bG)))
	ns = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = nr
	cY = ns
	cZ = nt
	c0 = nu
	goto eg
em:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = fV
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 4
	nL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = c0
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 16
	fX = 0
	goto F
eh:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	fU = nC
	goto ei
ej:
	fV = 0
	m.StepsLeft = b - 1
	nD = Fn6312(m, bH, cY, cZ, c0, fV)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		goto em
	}
	fW = nD
	goto ek
el:
	fX = fW
	goto F
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c1
	bJ = d + 24
	goto aW
aX:
	c2 = 0
	nS = m.G1
	if nS == 2 {
		goto en
	}
	bK = bJ
	fZ = c2
eo:
	nZ = m.G1
	if nZ == 2 {
		goto ep
	}
	f0 = c2
eq:
	n6 = m.G1
	if n6 == 0 {
		goto er
	}
	N = fZ
	f2 = c2
es:
	n7 = m.G1
	if n7 == 0 {
		goto et
	}
eu:
	n9 = m.G1
	f3 = 0
	if base.B2i32(n9 == f3)|base.B2i32(f0 == f3) != 0 {
		goto ev
	}
	c3 = N
ew:
	oc = m.G1
	if oc == 0 {
		goto ex
	}
ey:
	f4 = c3
ez:
	od = m.G1
	if od == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	on = m.G1
	if on == 1 {
		g = c
		h = bJ
		i = U
		j = an
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 14
		goto a
	}
	f7 = f6
	goto aY
en:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 8
	nW = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(fY)))
	nY = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	bK = nX
	fZ = nY
	goto eo
eB:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = 0
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bK
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = N
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 8
	f6 = 0
	goto G
ep:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 4
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	f0 = n5
	goto eq
er:
	f1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	N = f1
	f2 = base.B2i32(f1 == 0)
	goto es
et:
	if f2 != 0 {
		goto H
	}
	if N&3 != 0 {
		goto H
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if n8&31 == 5 {
		f4 = N
		goto ez
	}
H:
	goto eu
ev:
	m.StepsLeft = b - 1
	oa = Fn5985(m, N, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		goto eB
	}
	c3 = oa
	goto ew
ex:
	*(*int32)(unsafe.Add(a, uint32(bK))) = c3
	goto ey
eA:
	f6 = f4
	goto G
aZ:
	op = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = op
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1384(m, c, v, bL)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		g = c
		h = bL
		i = U
		j = an
		k = d
		l = v
		n = x
		o = A
		p = u
		q = 15
		goto a
	}
	goto a2
a3:
	m.G0 = d + 112
	m.StepsLeft = b
	return V
a5:
	bM = 0
	ou = m.G1
	if ou == 2 {
		goto eC
	}
	ax = av
	f8 = bM
	f9 = bM
	ga = bM
eD:
	oD = m.G1
	if oD == 2 {
		goto eE
	}
	db = bM
eF:
	oK = m.G1
	if oK == 0 {
		goto eG
	}
	dc = f8
	bO = f9
	bP = ga
eH:
	oL = m.G1
	if bO != 0 {
		goto eI
	}
	gd = 1
eJ:
	if gd != 0 {
		goto eK
	}
	dd = dc
	gi = bO
eL:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(db == 1) != 0 {
		goto eM
	}
eN:
	oT = m.G1
	if oT == 0 {
		goto eO
	}
I:
	o3 = m.G1
	if o3 == 1 {
		g = av
		h = c4
		i = c5
		j = c6
		k = aw
		l = c7
		n = c8
		o = c9
		p = da
		q = 16
		goto a
	}
	goto a6
eC:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 16
	oy = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(oy)))
	oz = *(*int32)(unsafe.Add(a, uint32(bN)))
	oA = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ax = oz
	f8 = oA
	f9 = oB
	ga = oC
	goto eD
J:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = gp
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ax
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = gm
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = gn
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = bP
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 16
	goto I
eE:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	db = oJ
	goto eF
eG:
	gb = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	gc = ax + 8
	dc = gb
	bO = base.B2i32(gb == gc)
	bP = gc
	goto eH
eI:
	gd = oL
	goto eJ
eK:
	bQ = dc
	ge = bO
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = m.G1
	if oM == 0 {
		goto eQ
	}
	W = bQ
	ay = ge
eR:
	oO = m.G1
	gf = 0
	if base.B2i32(oO == gf)|base.B2i32(db == gf) != 0 {
		goto eS
	}
eT:
	oQ = m.G1
	if oQ == 0 {
		goto eU
	}
	gh = ay
eV:
	dd = W
	gi = gh
	goto eL
eQ:
	oN = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	W = oN
	ay = bQ
	goto eR
eS:
	m.StepsLeft = b - 1
	Fn1334(m, ay)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		gm = W
		gn = ay
		gp = 0
		goto J
	}
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn4434(m, ay)
	a = m.M
	b = m.StepsLeft
	gg = base.B2i32(W != bP)
	if W != bP {
		bQ = W
		ge = gg
		goto eP
	}
	gh = gg
	goto eV
eM:
	m.StepsLeft = b - 1
	Fn1334(m, dd)
	a = m.M
	b = m.StepsLeft
	gj = 1
	oS = m.G1
	if oS == gj {
		gm = dd
		gn = gi
		gp = gj
		goto J
	}
	goto eN
eO:
	gk = *(*int32)(unsafe.Add(a, uint32(ax)+36))
	if gk != 0 {
		goto eW
	}
eX:
	goto I
eW:
	de = gk
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(de)+12))
	m.StepsLeft = b - 1
	Fn4434(m, de)
	a = m.M
	b = m.StepsLeft
	if gl != 0 {
		de = gl
		goto eY
	}
	goto eX
a7:
	base.MemoryCopy(m, av, aw+24, int32(80))
	o5 = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	df = o5
	goto a8
a9:
	dg = 0
	o7 = m.G1
	if o7 == 2 {
		goto eZ
	}
	az = df
	gr = dg
e0:
	pe = m.G1
	if pe == 2 {
		goto e1
	}
	dh = dg
e2:
	pl = m.G1
	if pl == 0 {
		goto e3
	}
	aA = gr
	gt = dg
e4:
	pn = m.G1
	if pn == 0 {
		goto e5
	}
e6:
	po = m.G1
	gu = 0
	if base.B2i32(po == gu)|base.B2i32(dh == gu) != 0 {
		goto e7
	}
e8:
	pq = m.G1
	if pq == 0 {
		goto e9
	}
fa:
	pr = m.G1
	if pr == 0 {
		goto fb
	}
	di = aA
fc:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(dh == 1) != 0 {
		goto fd
	}
fe:
	pv = m.G1
	if pv == 0 {
		goto ff
	}
fg:
	pF = m.G1
	if pF == 1 {
		g = df
		h = c4
		i = c5
		j = c6
		k = aw
		l = c7
		n = c8
		o = c9
		p = da
		q = 17
		goto a
	}
	goto ba
eZ:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 8
	pb = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(gq)))
	pd = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	az = pc
	gr = pd
	goto e0
K:
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = gx
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 4
	pB = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = az
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = gw
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 8
	goto fg
e1:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	dh = pk
	goto e2
e3:
	pm = m.G0
	gs = pm - 16
	m.G0 = gs
	aA = gs
	gt = base.B2i32(4294967287 < uint32(az-9))
	goto e4
e5:
	if gt != 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn3907(m, 16903464, aA)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		gw = aA
		gx = 0
		goto K
	}
	goto e8
e9:
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	m.StepsLeft = b - 1
	ps = Fn4021(m)
	a = m.M
	b = m.StepsLeft
	di = ps
	goto fc
fd:
	m.StepsLeft = b - 1
	Fn4036(m, di, az)
	a = m.M
	b = m.StepsLeft
	gv = 1
	pu = m.G1
	if pu == gv {
		gw = di
		gx = gv
		goto K
	}
	goto fe
ff:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cf, cg, ch, ci, cj, y, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var c, f, e, u, bo, a2, a3, bp, x, ct, cu, cv, cw, cx, cy, cz int32
	var h, cA, bq, br, a4, v, cB, am, cC, bs, cD, cE, bt, cF, bu, cG int32
	var cH, cI, I, T, an, cJ, cK, bv, cL, ao, cM, ap, cN, cO, cP, aq int32
	var ar, r, cQ, cR, cS, a5, cT, bw, as, a6, cU, bx, J, cV, by, a7 int32
	var at, cW, au, cX, a8, bz, cY, cZ, K, av, L, c0, c1, c2, U, c3 int32
	var V, W, E, c4, c5, c6, aw, ax, ay, c7, c8, c9, X, da, bA, bB int32
	var bC, bD, g, w, db, Y, az, dc, dd, s, de, df, Z, dg, aA, bE int32
	var dh, di, dj, aa, d, a9, dk, ab, aB, dl, dm, dn, z, ac, do, dp int32
	var dq, ba, dr, bF, ds, dt, aC, du, bG, aD, bH, aE, aF, bb, dv, dw int32
	var dx, A, N, aG, dy, aH, dz, bI, aI, D, dA, bJ, dB, dC, dD, dE int32
	var aJ, dF, dG, aK, dH, dI, dJ, bK, bc, dK, dL, dM, dN, dO, dP, F int32
	var dQ, dR, dS, dT, dU, dV, dW, bL, bM, bN, ad, bO, bP, aL, dX, dY int32
	var dZ, d0, d1, d2, d3, bQ, d4, bR, bS, bT, bU, bV, bW, bX, bY, bd int32
	var aM, ae, be, d5, d6, bZ, d7, b0, aN, d8, d9, aO, ea, b1, eb, ec int32
	var bf, ed, ee, b2, b3, aP, b4, ef, bg, eg, eh, ei, ej, ek, el, em int32
	var G, en, eo, ep, eq, er, aQ, b5, aR, bh, es, et, bi, bj, bk, eu int32
	var bl, b6, ev, b7, aS, aT, bm, ew, ex, b8, aU, ey, ez, eA, aV, eB int32
	var aW, af, aX, ag, eC, B, eD, O, eE, H, eF, aY, eG, eH, eI, aZ int32
	var a0, a1, bn, eJ, b9, eK, P, Q, ah, ai, R, aj, ak, eL, eM, eN int32
	var ca, cb, eO, eP, eQ, S, eR, i, j, k, l, n, o, p, q, eS int32
	var eT, eU, eV, eW, eX, C, eY, eZ, e0 int32
	var e1, cc, al, e2, cd, e3, e4, ce, e5, e6, e7 int64
	t = 0
	cf = m.G1
	if cf == 2 {
		goto m
	}
	c = l0
	f = l1
	e = l2
	u = l3
	bo = t
	a2 = t
	a3 = t
	bp = t
	x = t
n:
	ct = m.G1
	if ct == 2 {
		goto o
	}
	h = t
p:
	cA = m.G1
	if cA == 0 {
		goto q
	}
	a4 = bo
	v = bp
r:
	cB = m.G1
	if cB == 0 {
		goto s
	}
	am = a2
t:
	cC = m.G1
	bs = 0
	if base.B2i32(cC == bs)|base.B2i32(h == bs) != 0 {
		goto u
	}
v:
	cE = m.G1
	if cE == 0 {
		S = am
		goto b
	}
	bt = am
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	I = a4
	T = bt
	an = a3
y:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	ao = an
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	aq = I
	ar = T
	r = ao
C:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	a5 = aq
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	as = a5
	a6 = ar
G:
	cU = m.G1
	if cU == 0 {
		goto H
	}
	K = as
	av = a6
	L = x
I:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	U = av
K:
	c3 = m.G1
	if c3 == 0 {
		goto L
	}
	V = K
	W = U
	E = L
c:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	aw = V
	ax = W
	ay = r
N:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	X = ay
P:
	da = m.G1
	if da == 0 {
		goto Q
	}
	bB = aw
R:
	bC = bB
	bD = ax
	g = X
	w = E
S:
	db = m.G1
	if db == 0 {
		goto T
	}
	aa = u
	d = bC
	a9 = bD
U:
	dk = m.G1
	if dk == 0 {
		goto V
	}
	ab = f
	aB = a9
W:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	dn = m.G1
	if dn == 0 {
		aW = ab
		af = e
		aX = aa
		ag = aB
		goto e
	}
	z = ab
	ac = aB
Z:
	do = m.G1
	if do == 0 {
		goto aa
	}
	ba = aa
ab:
	dr = m.G1
	if dr == 0 {
		goto ac
	}
	aC = ba
ad:
	du = m.G1
	if du == 0 {
		goto ae
	}
	aE = z
	aF = aC
	bb = ac
af:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 6) != 0 {
		goto ag
	}
ah:
	dx = m.G1
	if dx == 0 {
		goto ai
	}
	A = aE
	N = aF
	aG = bb
aj:
	dy = m.G1
	if dy != 0 {
		goto ak
	}
	aH = base.B2i32(aG == 0)
al:
	dz = m.G1
	if dz == 0 {
		goto am
	}
	aI = aH
	D = aG
an:
	dA = m.G1
	if aI != 0 {
		goto ao
	}
	bJ = 1
ap:
	if bJ != 0 {
		goto aq
	}
ar:
	dD = m.G1
	if dD == 0 {
		goto as
	}
	aJ = aI
at:
	dF = m.G1
	if dF == 0 {
		goto au
	}
	aK = aJ
av:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 8) != 0 {
		goto aw
	}
	bK = aK
ax:
	bc = bK
ay:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
aA:
	er = m.G1
	if er == 0 {
		goto aB
	}
	aR = A
	bh = bc
aC:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
aE:
	bi = aR
	bj = bh
	bk = D
h:
	eu = m.G1
	if eu == 0 {
		goto aF
	}
	b7 = bi
	aS = bj
	aT = N
	bm = bk
aG:
	ew = m.G1
	if ew == 0 {
		goto aH
	}
	aU = b7
aI:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 11) != 0 {
		goto aJ
	}
	aV = bm
aK:
	eB = m.G1
	if eB == 0 {
		goto aL
	}
	aW = aU
	af = aS
	aX = aT
	ag = aV
e:
	eC = m.G1
	if eC == 0 {
		goto aM
	}
	aZ = aW
	a0 = aX
	a1 = d
	bn = g
aN:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(h == 12) != 0 {
		goto aO
	}
aP:
	P = aZ
	Q = af
	ah = a0
	ai = a1
	R = ag
	aj = bn
	ak = w
d:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto aQ
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+228))
	e7 = *(*int64)(unsafe.Add(a, uint32(eN)+16))
	ca = base.B2i32(e7 != 0)
aR:
	if ca != 0 {
		goto aS
	}
	cb = 1
aT:
	if cb != 0 {
		goto aU
	}
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
aX:
	S = R
b:
	eR = m.G1
	if eR == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 36
	cj = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+16))
	co = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = ck
	f = cs
	e = cl
	u = cm
	bo = cn
	a2 = co
	a3 = cp
	bp = cq
	x = cr
	goto n
a:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = q
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = p
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 36
	m.StepsLeft = b
	return 0
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	h = cz
	goto p
q:
	bq = m.G0
	br = bq - 32
	m.G0 = br
	a4 = bq
	v = br
	goto r
s:
	if f != 0 {
		bt = a2
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 65924
	*(*int32)(unsafe.Add(a, uint32(v))) = 16837379
	am = 11
	goto t
u:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, v)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = f
		j = e
		k = u
		l = a4
		n = am
		o = a3
		p = x
		q = 0
		goto a
	}
	goto v
x:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cG = *(*int32)(unsafe.Add(a, uint32(bu)+52))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+41)))
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
	I = cH & 3
	T = cG
	an = cI
	goto y
z:
	m.StepsLeft = b - 1
	cK = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, T, f, I)
	a = m.M
	b = m.StepsLeft
	bv = 1
	cL = m.G1
	if cL == bv {
		i = f
		j = e
		k = u
		l = I
		n = T
		o = an
		p = x
		q = bv
		goto a
	}
	ao = cK
	goto A
B:
	if ao != 0 {
		bC = I
		bD = T
		g = ao
		w = x
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+41)))
	if cN == 2 {
		P = f
		Q = e
		ah = u
		ai = I
		R = 7
		aj = ap
		ak = x
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	cP = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = cO
	ar = cP
	r = ap
	goto C
D:
	m.StepsLeft = b - 1
	cR = m.T0[ar].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = f
		j = e
		k = u
		l = aq
		n = ar
		o = r
		p = x
		q = 2
		goto a
	}
	a5 = cR
	goto E
F:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+28))
	as = base.B2i32(a5 <= bw)
	a6 = bw
	goto G
H:
	if as != 0 {
		V = as
		W = a6
		E = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bx != 0 {
		goto aZ
	}
a0:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a7
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cW = base.B2i32(at == a7)
	if at == a7 {
		V = at
		W = cW
		E = x
		goto c
	}
	au = at
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int64)(unsafe.Add(a, uint32(au)+32))
	cX = base.B2i32(cc == 0)
	if cc == 0 {
		bz = au
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+44))
	if a8 != 0 {
		au = a8
		goto a1
	}
	V = a8
	W = cX
	E = x
	goto c
i:
	cY = *(*int32)(unsafe.Add(a, uint32(r)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+48))
	K = bz
	av = cZ
	L = cY
	goto I
a2:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = J
	bz = J
	goto i
aZ:
	J = bx
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(J)+32))
	if e1 == 0 {
		goto a4
	}
a5:
	by = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if by != 0 {
		J = by
		goto a3
	}
	goto a0
a4:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+28)))
	if cV&8 == 0 {
		goto a2
	}
	goto a5
J:
	m.StepsLeft = b - 1
	c1 = m.T0[L].(func(*base.Module, int32, int32) int32)(m, av, K)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = f
		j = e
		k = u
		l = K
		n = av
		o = r
		p = L
		q = 3
		goto a
	}
	U = c1
	goto K
L:
	switch U {
	case 0, 5:
		V = K
		W = U
		E = L
		goto c
	default:
		P = f
		Q = e
		ah = u
		ai = K
		R = U
		aj = r
		ak = L
		goto d
	}
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+52))
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = c5
	ax = 7
	ay = c6
	goto N
O:
	m.StepsLeft = b - 1
	c8 = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, f, 2)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = f
		j = e
		k = u
		l = aw
		n = ax
		o = ay
		p = E
		q = 4
		goto a
	}
	X = c8
	goto P
Q:
	bA = base.B2i32(X == 0)
	if X == 0 {
		P = f
		Q = e
		ah = u
		ai = bA
		R = ax
		aj = X
		ak = E
		goto d
	}
	bB = bA
	goto R
T:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+228))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if dc == 0 {
		goto a6
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = e4 + ce
	e5 = *(*int64)(unsafe.Add(a, uint32(az)+32))
	*(*int64)(unsafe.Add(a, uint32(az)+32)) = e5 + ce
	aA = az
a7:
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	bE = u & 1
	if bE != 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if dh == 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = di + 1
	S = 0
	goto b
a6:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = dd
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = al
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 48
	df = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = de
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dg == 0 {
		s = Z
		goto a8
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = e2 + cd
	e3 = *(*int64)(unsafe.Add(a, uint32(Z)+32))
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = e3 + cd
	aA = Z
	goto a7
j:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+164))
	aa = base.B2i32(dj != f)
	d = aA
	a9 = bE
	goto U
V:
	if aa != 0 {
		z = f
		ac = a9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 65956
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 16837379
	ab = v + 16
	aB = 11
	goto W
X:
	m.StepsLeft = b - 1
	Fn1577(m, 11, 16911088, ab)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = ab
		j = e
		k = aa
		l = d
		n = aB
		o = g
		p = w
		q = 5
		goto a
	}
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	dp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ba = base.B2i32(dq == 0)
	goto ab
ac:
	if ba != 0 {
		goto k
	}
	if ac != 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ds = base.B2i32(uint32(z) <= uint32(bF))
	if uint32(z) <= uint32(bF) {
		b7 = z
		aS = e
		aT = ds
		bm = ac
		goto aG
	}
k:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aC = base.B2i32(uint32(z) <= uint32(dt))
	goto ad
ae:
	if aC != 0 {
		A = z
		N = aC
		aG = ac
		goto aj
	}
	bG = 13
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bH = base.B2i32(uint32(aD) < uint32(z))
	if uint32(aD) < uint32(z) {
		aW = bH
		af = e
		aX = aD
		ag = bG
		goto e
	}
	aE = bH
	aF = aD
	bb = bG
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1638(m, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = aE
		j = e
		k = aF
		l = d
		n = bb
		o = g
		p = w
		q = 6
		goto a
	}
	goto ah
ai:
	P = aE
	Q = e
	ah = aF
	ai = d
	R = 13
	aj = g
	ak = w
	goto d
ak:
	aH = e
	goto al
am:
	if aH != 0 {
		bi = A
		bj = aH
		bk = aG
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = base.B2i32(bI == 0)
	D = bI
	goto an
ao:
	bJ = dA
	goto ap
aq:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(h == 7) != 0 {
		goto a9
	}
ba:
	goto ar
a9:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = A
		j = aI
		k = N
		l = d
		n = D
		o = g
		p = w
		q = 7
		goto a
	}
	goto ba
as:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJ = base.B2i32(uint32(dE) < uint32(A))
	goto at
au:
	if aJ != 0 {
		bc = aJ
		goto ay
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aK = dG
	goto av
aw:
	m.StepsLeft = b - 1
	dI = Fn1837(m, aK, A)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = A
		j = aK
		k = N
		l = d
		n = D
		o = g
		p = w
		q = 8
		goto a
	}
	bK = dI
	goto ax
az:
	dL = m.G1
	if dL == 2 {
		goto bb
	}
	bL = t
	bM = t
	bN = t
	ad = c
	bO = t
	bP = t
	aL = A
bc:
	dX = m.G1
	if dX == 2 {
		goto bd
	}
	bQ = t
be:
	d4 = m.G1
	if d4 == 0 {
		goto bf
	}
	bT = bM
	bU = bN
	bV = bO
	bW = bP
bg:
	bX = 0
	bY = bL
	bd = bT
	aM = bU
	ae = bV
	be = bW
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = m.G1
	if d5 == 0 {
		goto bi
	}
	b0 = bX
	aN = bY
bj:
	d8 = m.G1
	if d8 == 0 {
		goto bk
	}
	aO = bd
bl:
	ea = m.G1
	b1 = 0
	if base.B2i32(ea == b1)|base.B2i32(bQ == b1) != 0 {
		goto bm
	}
	bf = aO
bn:
	ed = m.G1
	if ed == 0 {
		goto bo
	}
	b2 = bf
	b3 = ae
bp:
	aP = b2
	b4 = b3
bq:
	ef = m.G1
	if ef == 0 {
		goto br
	}
f:
	eq = m.G1
	if eq == 1 {
		i = A
		j = bc
		k = N
		l = d
		n = D
		o = g
		p = w
		q = 9
		goto a
	}
	goto aA
bb:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 28
	dP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(F)+24))
	bL = dW
	bM = dS
	bN = dT
	ad = dQ
	bO = dV
	bP = dU
	aL = dR
	goto bc
bs:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aN
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 28
	goto f
bd:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bQ = d3
	goto be
bf:
	bR = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	if bR <= 0 {
		goto f
	}
	bS = 0
	bT = bR
	bU = 16
	bV = bS
	bW = bS
	goto bg
bi:
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+100))
	bZ = aM + d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	b0 = bZ
	aN = base.B2i32(uint32(d7) < uint32(aL))
	goto bj
bk:
	if aN != 0 {
		aP = bd
		b4 = ae
		goto bq
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aO = d9
	goto bl
bm:
	m.StepsLeft = b - 1
	eb = Fn1837(m, aO, aL)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bs
	}
	bf = eb
	goto bn
bo:
	ee = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	b2 = ee
	b3 = bf | ae
	goto bp
br:
	bg = be + 1
	eg = base.B2i32(bg < aP)
	if bg < aP {
		bX = eg
		bY = aN
		bd = aP
		aM = aM + 48
		ae = b4
		be = bg
		goto bh
	}
	goto f
aB:
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	b5 = base.B2i32(aQ == 0)
	if aQ == 0 {
		bi = aQ
		bj = b5
		bk = D
		goto h
	}
	aR = aQ
	bh = b5
	goto aC
aD:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		i = aR
		j = bh
		k = N
		l = d
		n = D
		o = g
		p = w
		q = 10
		goto a
	}
	goto aE
aF:
	bl = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if b6 == bl {
		S = bl
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryFill(m, ev, int32(0), b6)
	S = bl
	goto b
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+204))
	b8 = ex + 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = b8
	aU = b8
	goto aI
aJ:
	m.StepsLeft = b - 1
	ez = Fn1904(m, d)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = aU
		j = aS
		k = aT
		l = d
		n = bm
		o = g
		p = w
		q = 11
		goto a
	}
	aV = ez
	goto aK
aL:
	if aV != 0 {
		aW = aU
		af = aS
		aX = aT
		ag = aV
		goto e
	}
	S = 0
	goto b
aM:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if eD&2 == 0 {
		aY = g
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if d == eE {
		goto bt
	}
bu:
	H = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if H == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = O
	if O != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = H
	aY = H
g:
	e6 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = e6 - 1
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	eH = *(*int32)(unsafe.Add(a, _consts[10]))
	eI = *(*int32)(unsafe.Add(a, uint32(B)+52))
	aZ = eI
	a0 = eG
	a1 = eH
	bn = aY
	goto aN
bt:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = O
	goto bu
l:
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = H
	aY = H
	goto g
bw:
	eF = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+41)) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	aY = H
	goto g
bv:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = O
	if O == 0 {
		goto bw
	}
	goto l
aO:
	b9 = 1
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32, int32, int32))(m, aZ, a0, b9)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == b9 {
		i = aZ
		j = af
		k = a0
		l = a1
		n = ag
		o = bn
		p = w
		q = 12
		goto a
	}
	goto aP
aQ:
	ca = P
	goto aR
aS:
	cb = eL
	goto aT
aU:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 13) != 0 {
		goto bx
	}
by:
	goto aV
bx:
	m.StepsLeft = b - 1
	Fn1700(m, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		i = P
		j = Q
		k = ah
		l = ai
		n = R
		o = aj
		p = ak
		q = 13
		goto a
	}
	goto by
aW:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	goto aX
aY:
	m.G0 = v + 32
	m.StepsLeft = b
	return S
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bT, bU, bV, bW, bX, s, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, c, L, d, a5, B, C, x, t, a6, a7, b8, b9, ca, cb, cc int32
	var cd, ce, e, cf, cg, a8, ch, ci, aH, r, D, cj, a9, ck, cl, cm int32
	var ba, cn, co, ab, cp, aI, ac, cq, cr, ad, ae, af, cs, bb, ct, cu int32
	var ag, cv, bc, aJ, ah, aK, cw, bd, cx, w, ai, cy, E, cz, cA, cB int32
	var be, aL, cC, cD, cE, F, bf, bg, bh, bi, aM, aN, cF, cG, bj, cH int32
	var G, cI, cJ, aj, cK, cL, cM, aO, cN, cO, aP, cP, cQ, H, bk, bl int32
	var bm, bn, bo, ak, al, f, I, cR, cS, bp, bq, br, aQ, bs, cT, am int32
	var aR, cU, cV, cW, bt, cX, g, an, cY, cZ, c0, c1, ao, N, O, c2 int32
	var c3, c4, A, c5, c6, aS, c7, c8, bu, ap, aq, c9, da, db, bv, ar int32
	var as, dc, dd, at, de, df, bw, dg, bx, P, Q, dh, by, h, R, di int32
	var dj, dk, dl, dm, dn, do, bz, dp, dq, bA, dr, bB, ds, au, dt, du int32
	var dv, aT, dw, dx, dy, dz, av, dA, dB, aw, dC, dD, dE, aU, dF, dG int32
	var dH, dI, dJ, bC, bD, bE, dK, dL, ax, dM, dN, aV, aW, dO, dP, dQ int32
	var bF, bG, S, T, U, V, W, dR, dS, bH, aX, ay, u, az, aA, dT int32
	var dU, dV, dW, dX, dY, dZ, bI, d0, d1, aY, d2, d3, aB, d4, d5, d6 int32
	var X, d7, d8, d9, ea, aC, eb, ec, aD, ed, ee, ef, aZ, eg, eh, ei int32
	var ej, ek, bJ, bK, bL, a0, el, em, a1, en, eo, a2, ep, bM, bN, eq int32
	var bO, er, i, j, k, l, n, o, p, es, et, eu, ev, ew, ex, v int32
	var ey, ez, eA int32
	var eB, a3, J, Y, K, y, a4, bP, bQ, bR, aE, Z, aF, eC, eD, bS int64
	var aa, eE, aG, eF, q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cD, cP, dl, dn, dp, dx, dG, dI, dW, dY, d0, d8, eh, ej
	z = 0
	bT = m.G1
	if bT == 2 {
		goto h
	}
	c = l0
	L = l1
	d = l2
	a5 = z
	B = z
	C = z
	x = z
	t = z
	a6 = z
	a7 = z
	a3 = 0
i:
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	e = z
k:
	cf = m.G1
	if cf == 0 {
		goto l
	}
	aH = a5
	r = a6
	D = a7
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	ab = aH
	Y = a3
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	ad = ab
	ae = B
	af = C
q:
	cs = m.G1
	bb = 0
	if base.B2i32(cs == bb)|base.B2i32(e == bb) != 0 {
		goto r
	}
	ag = ad
s:
	cv = m.G1
	if ag != 0 {
		goto t
	}
	bc = 1
u:
	if bc == 0 {
		bN = ag
		goto v
	}
	aJ = ag
	ah = ae
	aK = af
d:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	w = aJ
	ai = aK
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	aM = ah
	aN = ai
	K = Y
z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	G = aN
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aj = aM
D:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aO = aj
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	bm = w
	bn = aO
	bo = x
H:
	ak = bm
	al = bn
	f = G
	I = bo
	y = K
c:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	am = ak
	aR = al
J:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	g = am
	an = aR
N:
	cY = m.G1
	if cY == 0 {
		goto O
	}
	ao = an
	N = I
	O = t
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	A = ao
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	ap = N
	aq = O
	aE = y
T:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	db = m.G1
	if db == 0 {
		goto W
	}
	ar = ap
	as = aq
X:
	dc = m.G1
	if dc == 0 {
		goto Y
	}
	at = as
Z:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	bw = at
ac:
	dg = m.G1
	if dg == 0 {
		goto ad
	}
ae:
	bx = A
	P = ar
	Q = bw
	Z = aE
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	h = g
	R = bx
ah:
	di = m.G1
	if di == 0 {
		goto ai
	}
	au = R
aj:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	aT = au
al:
	dw = m.G1
	if dw == 0 {
		goto am
	}
	av = aT
an:
	dA = m.G1
	if dA == 0 {
		goto ao
	}
	aw = av
ap:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	aU = aw
ar:
	dF = m.G1
	if dF == 0 {
		goto as
	}
	bD = aU
at:
	bE = bD
au:
	dK = m.G1
	if dK == 0 {
		goto av
	}
	ax = bE
aw:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	aV = h
	aW = ax
e:
	dO = m.G1
	if dO == 0 {
		goto az
	}
	bG = aV
	bS = Z
aA:
	S = bG
	T = aW
	U = f
	V = P
	W = Q
	aa = bS
b:
	dR = m.G1
	if dR == 0 {
		goto aB
	}
	aX = S
	ay = T
	u = U
	az = V
	aA = W
	aG = aa
aC:
	dT = m.G1
	if dT == 0 {
		goto aD
	}
	aB = d
aE:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 10) != 0 {
		goto aF
	}
	X = aX
aG:
	d7 = m.G1
	if d7 == 0 {
		goto aH
	}
	aC = aB
aI:
	eb = m.G1
	if eb == 0 {
		goto aJ
	}
	aD = aC
aK:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
	aZ = X
aM:
	eg = m.G1
	if eg == 0 {
		goto aN
	}
	bK = aD
aO:
	bL = bK
	a0 = aZ
aP:
	el = m.G1
	if el == 0 {
		goto aQ
	}
	a1 = bL
aR:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 12) != 0 {
		goto aS
	}
aT:
	a2 = a0
f:
	ep = m.G1
	if ep != 0 {
		goto aU
	}
	bM = 7
aV:
	bN = bM
v:
	eq = m.G1
	if eq == 0 {
		goto aW
	}
aX:
	bO = bN
aY:
	er = m.G1
	if er == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 48
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	eB = *(*int64)(unsafe.Add(a, uint32(s)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bY
	L = b7
	d = bZ
	a5 = b0
	B = b1
	C = b2
	x = b3
	t = b4
	a6 = b5
	a7 = b6
	a3 = eB
	goto i
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = p
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = D
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 48
	m.StepsLeft = b
	return 0
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	e = ce
	goto k
l:
	cg = m.G0
	a8 = cg - 16
	m.G0 = a8
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aH = base.B2i32(ci == 0)
	r = ch
	D = a8
	goto m
n:
	if aH == 0 {
		goto a0
	}
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+228))
	J = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	cl = base.B2i32(J != 0)
	if J != 0 {
		S = cl
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	cm = base.B2i32(r == 0)
	if r == 0 {
		S = cm
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cn = base.B2i32(r == ba)
	if r == ba {
		S = cn
		T = B
		U = C
		V = x
		W = t
		aa = J
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ab = base.B2i32(co == 0)
	Y = J
	goto o
a0:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 != 0 {
		S = a9
		T = B
		U = C
		V = x
		W = t
		aa = a3
		goto b
	}
	goto a1
p:
	if ab != 0 {
		aJ = ab
		ah = B
		aK = C
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(aI)))
	cq = base.B2i32(ac == 0)
	if ac == 0 {
		aJ = aI
		ah = cq
		aK = ac
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	ad = aI
	ae = D + 8
	af = cr
	goto q
r:
	m.StepsLeft = b - 1
	ct = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = d
		j = ad
		k = ae
		l = af
		n = x
		o = t
		q = Y
		p = 0
		goto a
	}
	ag = ct
	goto s
t:
	bc = cv
	goto u
w:
	bd = r + 8
	cx = *(*int32)(unsafe.Add(a, _consts[16]))
	w = bd
	ai = base.B2i32(cx < bd)
	goto x
y:
	if ai != 0 {
		bh = ah
		bi = ai
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	cz = base.B2i32(E == 0)
	if E == 0 {
		bh = cz
		bi = E
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, _consts[17])) = cA
	cB = 18703436
	be = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = be - 1
	aL = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[20])) = base.B2i32(be <= aL)
	cC = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(cC) < uint32(w) {
		goto a2
	}
a3:
	cD = 18703068
	cE = *(*int32)(unsafe.Add(a, _consts[22]))
	F = cE + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = F
	bf = *(*int32)(unsafe.Add(a, _consts[23]))
	bg = base.B2i32(uint32(F) <= uint32(bf))
	if uint32(F) <= uint32(bf) {
		ak = F
		al = bg
		f = E
		I = aL
		y = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = F
	ak = F
	al = bg
	f = E
	I = aL
	y = Y
	goto c
g:
	aM = bh
	aN = bi
	K = base.I64_extend_i32_s(w)
	goto z
a2:
	*(*int32)(unsafe.Add(a, _consts[21])) = w
	goto a3
A:
	m.StepsLeft = b - 1
	cG = Fn1588(m, K)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cH = m.G1
	if cH == bj {
		i = d
		j = w
		k = aM
		l = aN
		n = x
		o = t
		q = K
		p = bj
		goto a
	}
	G = cG
	goto B
C:
	if G == 0 {
		a2 = w
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = cJ
	goto D
E:
	m.StepsLeft = b - 1
	cL = m.T0[aj].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = d
		j = w
		k = aj
		l = G
		n = x
		o = t
		q = K
		p = 2
		goto a
	}
	aO = cL
	goto F
G:
	cO = *(*int32)(unsafe.Add(a, _consts[21]))
	aP = base.B2i32(uint32(w) <= uint32(cO))
	if aP == 0 {
		goto a4
	}
a5:
	cP = 18703072
	cQ = *(*int32)(unsafe.Add(a, _consts[13]))
	H = aO + cQ
	*(*int32)(unsafe.Add(a, _consts[13])) = H
	bk = *(*int32)(unsafe.Add(a, _consts[24]))
	bl = base.B2i32(uint32(H) <= uint32(bk))
	if uint32(H) <= uint32(bk) {
		ak = H
		al = bl
		f = G
		I = aP
		y = K
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = H
	bm = H
	bn = bl
	bo = aP
	goto H
a4:
	*(*int32)(unsafe.Add(a, _consts[21])) = w
	goto a5
I:
	*(*int64)(unsafe.Add(a, uint32(f+r))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cS + 1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bq = 0
	br = base.B2i32(bp == bq)
	if br == bq {
		goto a6
	}
a7:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+228))
	am = cT
	aR = br
	goto J
a6:
	aQ = bp
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = 1
	bs = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	if bs != 0 {
		aQ = bs
		goto a8
	}
	goto a7
K:
	m.StepsLeft = b - 1
	Fn1835(m, am, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = d
		j = am
		k = aR
		l = f
		n = I
		o = t
		q = y
		p = 3
		goto a
	}
	goto L
M:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cX = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	g = bt
	an = base.B2i32(cX == 0)
	goto N
O:
	if an != 0 {
		bx = an
		P = I
		Q = t
		Z = y
		goto af
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	c0 = *(*int32)(unsafe.Add(a, _consts[25]))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ao = c1 + 48
	N = cZ
	O = c0
	goto P
Q:
	m.StepsLeft = b - 1
	c3 = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, r, ao, N)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = g
		k = ao
		l = f
		n = N
		o = O
		q = y
		p = 4
		goto a
	}
	A = c3
	goto R
S:
	if A == 0 {
		aX = g
		ay = A
		u = f
		az = N
		aA = O
		aG = y
		goto aC
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[26]))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aS < 0 {
		goto a9
	}
	bR = y
	bu = aS
ba:
	ap = bu
	aq = c6
	aE = bR
	goto T
a9:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a4 = base.I64_div_s(0-base.I64_extend_i32_s(aS)<<10, base.I64_extend_i32_s(c7+c8))
	bP = 1000000000
	if a4 < bP {
		goto bb
	}
	bQ = bP
bc:
	bR = a4
	bu = base.I32_wrap_i64(bQ)
	goto ba
bb:
	bQ = a4
	goto bc
U:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, A, ap)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = d
		j = g
		k = A
		l = f
		n = ap
		o = aq
		q = aE
		p = 5
		goto a
	}
	goto V
W:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ar = bv
	as = base.B2i32(bv == 0)
	goto X
Y:
	if as != 0 {
		bw = as
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, _consts[27]))
	at = dd
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = d
		j = g
		k = A
		l = f
		n = ar
		o = at
		q = aE
		p = 6
		goto a
	}
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = A
	goto ae
ag:
	by = *(*int32)(unsafe.Add(a, uint32(c)+224))
	h = by
	R = base.B2i32(by == 0)
	goto ah
ai:
	if R != 0 {
		aV = h
		aW = R
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(h) < uint32(dj) {
		goto bd
	}
	dk = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(uint32(dk) <= uint32(h)) {
		dl = 18703432
		dm = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(h))) = dm
		*(*int32)(unsafe.Add(a, _consts[17])) = h
		dn = 18703068
		do = *(*int32)(unsafe.Add(a, _consts[22]))
		bz = 1
		*(*int32)(unsafe.Add(a, _consts[22])) = do - bz
		dp = 18703436
		dq = *(*int32)(unsafe.Add(a, _consts[18]))
		bA = dq + bz
		*(*int32)(unsafe.Add(a, _consts[18])) = bA
		dr = *(*int32)(unsafe.Add(a, _consts[19]))
		bB = base.B2i32(bA < dr)
		*(*int32)(unsafe.Add(a, _consts[20])) = bB
		aV = bB
		aW = R
		goto e
	}
bd:
	ds = *(*int32)(unsafe.Add(a, _consts[12]))
	au = ds
	goto aj
ak:
	m.StepsLeft = b - 1
	du = m.T0[au].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = d
		j = h
		k = au
		l = f
		n = P
		o = Q
		q = Z
		p = 7
		goto a
	}
	aT = du
	goto al
am:
	dx = 18703072
	dy = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = dy - aT
	dz = *(*int32)(unsafe.Add(a, _consts[14]))
	av = base.B2i32(dz == 0)
	goto an
ao:
	if av != 0 {
		bE = av
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = dB
	goto ap
aq:
	m.StepsLeft = b - 1
	dD = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		i = d
		j = h
		k = aw
		l = f
		n = P
		o = Q
		q = Z
		p = 8
		goto a
	}
	aU = dD
	goto ar
as:
	dG = 18703064
	dH = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = dH - aU
	dI = 18703100
	dJ = *(*int32)(unsafe.Add(a, _consts[30]))
	bC = dJ - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bC
	bD = bC
	goto at
av:
	dL = *(*int32)(unsafe.Add(a, _consts[15]))
	ax = dL
	goto aw
ax:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = d
		j = h
		k = ax
		l = f
		n = P
		o = Q
		q = Z
		p = 9
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f
	aF = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = aF
	dP = *(*int32)(unsafe.Add(a, _consts[31]))
	dQ = base.I32_div_u_s(dP, r)
	bF = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bF
	eC = *(*int64)(unsafe.Add(a, uint32(D)+8))
	eD = base.I64_div_s(eC+aF-1, aF)
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(eD)
	bG = bF
	bS = aF
	goto aA
aB:
	eE = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(eE)
	if d < 0 {
		goto be
	}
	bH = d
bf:
	*(*uint16)(unsafe.Add(a, uint32(c)+150)) = uint16(bH)
	bO = 0
	goto aY
be:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+150)))
	bH = dS
	goto bf
aD:
	dU = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(u) < uint32(dU) {
		goto bg
	}
	dV = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(uint32(dV) <= uint32(u)) {
		dW = 18703432
		dX = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(u))) = dX
		*(*int32)(unsafe.Add(a, _consts[17])) = u
		dY = 18703068
		dZ = *(*int32)(unsafe.Add(a, _consts[22]))
		bI = 1
		*(*int32)(unsafe.Add(a, _consts[22])) = dZ - bI
		d0 = 18703436
		d1 = *(*int32)(unsafe.Add(a, _consts[18]))
		aY = d1 + bI
		*(*int32)(unsafe.Add(a, _consts[18])) = aY
		d2 = *(*int32)(unsafe.Add(a, _consts[19]))
		*(*int32)(unsafe.Add(a, _consts[20])) = base.B2i32(aY < d2)
		a2 = aY
		goto f
	}
bg:
	d3 = *(*int32)(unsafe.Add(a, _consts[12]))
	aB = d3
	goto aE
aF:
	m.StepsLeft = b - 1
	d5 = m.T0[aB].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = aB
		j = aX
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 10
		goto a
	}
	X = d5
	goto aG
aH:
	d8 = 18703072
	d9 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = d9 - X
	ea = *(*int32)(unsafe.Add(a, _consts[14]))
	aC = base.B2i32(ea == 0)
	goto aI
aJ:
	if aC != 0 {
		bL = aC
		a0 = X
		goto aP
	}
	ec = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = ec
	goto aK
aL:
	m.StepsLeft = b - 1
	ee = m.T0[aD].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = aD
		j = X
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 11
		goto a
	}
	aZ = ee
	goto aM
aN:
	eh = 18703064
	ei = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ei - aZ
	ej = 18703100
	ek = *(*int32)(unsafe.Add(a, _consts[30]))
	bJ = ek - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bJ
	bK = bJ
	goto aO
aQ:
	em = *(*int32)(unsafe.Add(a, _consts[15]))
	a1 = em
	goto aR
aS:
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = a1
		j = a0
		k = ay
		l = u
		n = az
		o = aA
		q = aG
		p = 12
		goto a
	}
	goto aT
aU:
	bM = a2
	goto aV
aW:
	eF = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(eF)
	goto aX
aZ:
	m.G0 = D + 16
	m.StepsLeft = b
	return bO
}
func Fn1948(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cd, ce, cf, cg, ch, w, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var c, d, a5, U, V, W, X, Y, Z, cr, cs, ct, cu, cv, cw, cx int32
	var f, cy, cz, aa, cA, a6, cB, cC, a7, cD, ab, cE, a8, s, a9, ba int32
	var x, bb, F, q, cF, bc, bd, ac, r, e, cG, ad, cH, cI, cJ, be int32
	var cK, bf, bg, bh, ae, cL, bi, cM, cN, aL, cO, cP, af, cQ, cR, ag int32
	var cS, cT, cU, aM, cV, cW, bj, cX, cY, bk, bl, bm, bn, aN, cZ, c0 int32
	var ah, c1, c2, N, G, c3, bo, ai, aO, c4, bp, bq, D, br, aj, c5 int32
	var c6, c7, B, ak, c8, c9, al, da, db, dc, aP, dd, de, df, dg, dh int32
	var bs, bt, bu, am, di, dj, O, dk, dl, dm, bv, bw, bx, aQ, y, dn int32
	var by, an, v, do, bz, ao, H, dp, dq, ap, dr, ds, dt, bA, du, bB int32
	var dv, dw, aq, dx, dy, ar, dz, dA, dB, aR, dC, dD, bC, dE, dF, bD int32
	var bE, bF, bG, aS, dG, dH, as, dI, dJ, bH, aT, dK, bI, at, u, dL int32
	var bJ, au, I, dM, dN, av, dO, dP, dQ, bK, dR, bL, dS, dT, aw, dU int32
	var dV, ax, dW, dX, dY, aU, dZ, d0, bM, d1, d2, bN, bO, bP, bQ, aV int32
	var d3, d4, ay, d5, d6, bR, aW, d7, az, bS, bT, bU, bV, bW, aX, aA int32
	var J, aB, K, L, d8, d9, aC, ea, aD, bX, bY, bZ, b0, E, b1, aE int32
	var eb, ec, ed, C, aF, ee, ef, aG, eg, eh, ei, aY, ej, ek, el, em int32
	var en, b2, b3, b4, aH, eo, ep, P, eq, er, es, b5, aZ, a0, Q, R int32
	var et, S, b6, a1, t, eu, aI, ev, ew, ex, ey, ez, eA, b7, b8, a2 int32
	var eB, eC, eD, T, eE, eF, aJ, eG, eH, aK, eI, eJ, eK, a3, eL, eM int32
	var eN, eO, eP, b9, ca, cb, cc, eQ, eR, a4, eS, eT, eU, g, h, i int32
	var j, k, l, n, o, p, eV, eW, eX, eY, eZ, e0, z, e1, e2, e3 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cW, cX, de, dg, dD, dE, d0, d1, ek, em, eM, eO
	A = 0
	cd = m.G1
	if cd == 2 {
		goto g
	}
	c = l0
	d = l1
	a5 = A
	U = A
	V = A
	W = A
	X = A
	Y = A
	Z = A
h:
	cr = m.G1
	if cr == 2 {
		goto i
	}
	f = A
j:
	cy = m.G1
	if cy == 0 {
		goto k
	}
	aa = a5
l:
	cA = m.G1
	a6 = 0
	if base.B2i32(cA == a6)|base.B2i32(f == a6) != 0 {
		goto m
	}
n:
	cC = m.G1
	if cC == 0 {
		goto o
	}
	ab = aa
p:
	cE = m.G1
	if cE == 0 {
		goto q
	}
	a8 = Y
	s = Z
r:
	a9 = ab
	ba = U
	x = V
	bb = W
	F = X
	q = a8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto t
	}
	ac = a9
	r = ba
	e = bb
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	ad = ac
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	ae = ad
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
A:
	cN = m.G1
	if cN == 0 {
		N = ae
		G = x
		goto b
	}
	aL = ae
c:
	cO = m.G1
	if cO == 0 {
		goto B
	}
	af = aL
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	ag = af
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	aM = ag
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	bl = aM
	bm = x
I:
	bn = bl
	aN = bm
J:
	cZ = m.G1
	if cZ == 0 {
		goto K
	}
	ah = bn
L:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	N = ah
	G = aN
b:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	ai = N
	aO = r
P:
	c4 = m.G1
	if ai != 0 {
		goto Q
	}
	bp = 1
R:
	if bp != 0 {
		goto S
	}
	bw = ai
	bx = aO
	aQ = G
	y = F
T:
	dn = m.G1
	if dn == 0 {
		goto U
	}
	an = bw
	v = bx
V:
	do = m.G1
	if do == 0 {
		goto W
	}
	ao = an
	H = aQ
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	ap = ao
Z:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	bA = ap
ab:
	du = m.G1
	if du == 0 {
		goto ac
	}
ad:
	bB = bA
ae:
	dv = m.G1
	if dv == 0 {
		goto af
	}
	aq = bB
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	ar = aq
ai:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	aR = ar
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	bE = aR
	bF = H
am:
	bG = bE
	aS = bF
an:
	dG = m.G1
	if dG == 0 {
		goto ao
	}
	as = bG
ap:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	bH = as
	aT = aS
as:
	dK = m.G1
	if dK == 0 {
		goto at
	}
	at = bH
	u = v
au:
	dL = m.G1
	if dL == 0 {
		goto av
	}
	au = at
	I = aT
aw:
	dM = m.G1
	if dM == 0 {
		goto ax
	}
	av = au
ay:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 9) != 0 {
		goto az
	}
	bK = av
aA:
	dR = m.G1
	if dR == 0 {
		goto aB
	}
aC:
	bL = bK
aD:
	dS = m.G1
	if dS == 0 {
		goto aE
	}
	aw = bL
aF:
	dU = m.G1
	if dU == 0 {
		goto aG
	}
	ax = aw
aH:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 10) != 0 {
		goto aI
	}
	aU = ax
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	bO = aU
	bP = I
aL:
	bQ = bO
	aV = bP
aM:
	d3 = m.G1
	if d3 == 0 {
		goto aN
	}
	ay = bQ
aO:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 11) != 0 {
		goto aP
	}
aQ:
	bR = ay
	aW = aV
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
	bU = bR
	bV = q
aT:
	bW = bU
	aX = u
	aA = aW
	J = e
	aB = y
	K = bV
	L = s
aU:
	d8 = m.G1
	if d8 == 0 {
		goto aV
	}
	aC = bW
aW:
	ea = m.G1
	if ea == 0 {
		goto aX
	}
	bY = aC
	bZ = aX
aY:
	b0 = bY
	E = bZ
	b1 = aA
	aE = aB
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto a0
	}
	C = b0
	aF = b1
a1:
	ee = m.G1
	if ee == 0 {
		goto a2
	}
	aG = aF
a3:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 12) != 0 {
		goto a4
	}
	aY = aE
a5:
	ej = m.G1
	if ej == 0 {
		goto a6
	}
	b3 = aG
a7:
	b4 = b3
	aH = aY
a8:
	eo = m.G1
	if eo == 0 {
		goto a9
	}
	P = b4
ba:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 13) != 0 {
		goto bb
	}
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	b5 = E
be:
	aZ = C
	a0 = b5
	Q = P
	R = aH
d:
	et = m.G1
	if et == 0 {
		goto bf
	}
	a1 = aZ
	t = a0
bg:
	eu = m.G1
	if eu == 0 {
		goto bh
	}
	aI = a1
bi:
	ev = m.G1
	if ev == 0 {
		goto bj
	}
	a2 = aI
bk:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 14) != 0 {
		goto bl
	}
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
	T = a2
e:
	eE = m.G1
	if eE == 0 {
		goto bo
	}
	aJ = c
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
	aK = aJ
br:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 15) != 0 {
		goto bs
	}
	a3 = T
bt:
	eL = m.G1
	if eL == 0 {
		goto bu
	}
	ca = aK
bv:
	cb = ca
	cc = a3
bw:
	eQ = m.G1
	if eQ == 0 {
		goto bx
	}
	a4 = cb
by:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 16) != 0 {
		goto bz
	}
f:
	eU = m.G1
	if eU == 0 {
		goto bA
	}
bB:
	m.StepsLeft = b
	return
g:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 36
	ch = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+24))
	co = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ci
	d = cq
	a5 = cj
	U = ck
	V = cl
	W = cm
	X = co
	Y = cn
	Z = cp
	goto h
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = p
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = o
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 36
	m.StepsLeft = b
	return
i:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	f = cx
	goto j
k:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = cz
	goto l
m:
	m.StepsLeft = b - 1
	Fn1949(m, aa)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = c
		h = aa
		i = U
		j = V
		k = W
		l = X
		n = Y
		o = Z
		p = 0
		goto a
	}
	goto n
o:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a7
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	ab = base.B2i32(cD == a7)
	goto p
q:
	if ab != 0 {
		bW = ab
		aX = U
		aA = V
		J = W
		aB = X
		K = Y
		L = Z
		goto aU
	}
	a8 = 0
	s = d + 72
	goto r
t:
	bc = s + q*88
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	ac = base.B2i32(bd == 0)
	r = bd
	e = bc
	goto u
v:
	if ac != 0 {
		N = ac
		G = x
		goto b
	}
	ad = base.B2i32(c == 0)
	goto w
x:
	if ad != 0 {
		aL = ad
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cI) <= uint32(r) {
		goto bC
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(cJ) <= uint32(r) {
		goto bD
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(r) < uint32(cK)) {
		bf = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(r))) = bf
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = r
		N = bf
		G = x
		goto b
	}
bC:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bh = base.B2i32(bg == 0)
	if bg == 0 {
		aL = bh
		goto c
	}
	ae = bh
	goto y
bD:
	be = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = r
	N = be
	G = x
	goto b
z:
	m.StepsLeft = b - 1
	Fn1582(m, c, r)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cM = m.G1
	if cM == bi {
		g = c
		h = ae
		i = r
		j = x
		k = e
		l = F
		n = q
		o = s
		p = bi
		goto a
	}
	goto A
B:
	cP = *(*int32)(unsafe.Add(a, _consts[14]))
	af = base.B2i32(cP == 0)
	goto C
D:
	if af != 0 {
		bn = af
		aN = x
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = cR
	goto E
F:
	m.StepsLeft = b - 1
	cT = m.T0[ag].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = c
		h = ag
		i = r
		j = x
		k = e
		l = F
		n = q
		o = s
		p = 2
		goto a
	}
	aM = cT
	goto G
H:
	cW = 18703064
	bj = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bj - aM
	cX = 18703100
	cY = *(*int32)(unsafe.Add(a, _consts[30]))
	bk = cY - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bk
	bl = bk
	bm = bj
	goto I
K:
	c0 = *(*int32)(unsafe.Add(a, _consts[15]))
	ah = c0
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		g = c
		h = ah
		i = r
		j = aN
		k = e
		l = F
		n = q
		o = s
		p = 3
		goto a
	}
	goto N
O:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ai = base.B2i32(bo == 0)
	aO = bo
	goto P
Q:
	bp = c4
	goto R
S:
	bq = ai
	D = aO
	br = G
	aj = F
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 == 0 {
		goto bF
	}
	B = bq
	ak = br
bG:
	c8 = m.G1
	if c8 == 0 {
		goto bH
	}
	al = ak
bI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 4) != 0 {
		goto bJ
	}
	aP = aj
bK:
	dd = m.G1
	if dd == 0 {
		goto bL
	}
	bt = al
bM:
	bu = bt
	am = aP
bN:
	di = m.G1
	if di == 0 {
		goto bO
	}
	O = bu
bP:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 5) != 0 {
		goto bQ
	}
bR:
	dm = m.G1
	if dm == 0 {
		goto bS
	}
	bv = D
bT:
	bw = B
	bx = bv
	aQ = O
	y = am
	goto T
bF:
	c6 = *(*int32)(unsafe.Add(a, _consts[14]))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	B = c7
	ak = base.B2i32(c6 == 0)
	goto bG
bH:
	if ak != 0 {
		bu = ak
		am = aj
		goto bN
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[12]))
	al = c9
	goto bI
bJ:
	m.StepsLeft = b - 1
	db = m.T0[al].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		g = c
		h = B
		i = D
		j = al
		k = e
		l = aj
		n = q
		o = s
		p = 4
		goto a
	}
	aP = db
	goto bK
bL:
	de = 18703064
	df = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = df - aP
	dg = 18703100
	dh = *(*int32)(unsafe.Add(a, _consts[30]))
	bs = dh - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bs
	bt = bs
	goto bM
bO:
	dj = *(*int32)(unsafe.Add(a, _consts[15]))
	O = dj
	goto bP
bQ:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = c
		h = B
		i = D
		j = O
		k = e
		l = am
		n = q
		o = s
		p = 5
		goto a
	}
	goto bR
bS:
	if B != 0 {
		bq = B
		D = B
		br = O
		aj = am
		goto bE
	}
	bv = B
	goto bT
U:
	by = *(*int32)(unsafe.Add(a, uint32(e)+48))
	an = base.B2i32(by == 0)
	v = by
	goto V
W:
	if an != 0 {
		bH = an
		aT = aQ
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = bz
	H = base.B2i32(bz == 0)
	goto X
Y:
	if H != 0 {
		bB = ao
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = dq
	goto Z
aa:
	m.StepsLeft = b - 1
	ds = m.T0[ap].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = ap
		i = v
		j = H
		k = e
		l = y
		n = q
		o = s
		p = 6
		goto a
	}
	bA = ds
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto ad
af:
	dw = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = base.B2i32(dw == 0)
	goto ag
ah:
	if aq != 0 {
		bG = aq
		aS = H
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, _consts[12]))
	ar = dy
	goto ai
aj:
	m.StepsLeft = b - 1
	dA = m.T0[ar].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = c
		h = ar
		i = v
		j = H
		k = e
		l = y
		n = q
		o = s
		p = 7
		goto a
	}
	aR = dA
	goto ak
al:
	dD = 18703064
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bC - aR
	dE = 18703100
	dF = *(*int32)(unsafe.Add(a, _consts[30]))
	bD = dF - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bD
	bE = bD
	bF = bC
	goto am
ao:
	dH = *(*int32)(unsafe.Add(a, _consts[15]))
	as = dH
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = c
		h = as
		i = v
		j = aS
		k = e
		l = y
		n = q
		o = s
		p = 8
		goto a
	}
	goto ar
at:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+64))
	at = base.B2i32(bI == 0)
	u = bI
	goto au
av:
	if at != 0 {
		bR = at
		aW = aT
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	au = bJ
	I = base.B2i32(bJ == 0)
	goto aw
ax:
	if I != 0 {
		bL = au
		goto aD
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = dN
	goto ay
az:
	m.StepsLeft = b - 1
	dP = m.T0[av].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = c
		h = av
		i = u
		j = I
		k = e
		l = y
		n = q
		o = s
		p = 9
		goto a
	}
	bK = dP
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto aC
aE:
	dT = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = base.B2i32(dT == 0)
	goto aF
aG:
	if aw != 0 {
		bQ = aw
		aV = I
		goto aM
	}
	dV = *(*int32)(unsafe.Add(a, _consts[12]))
	ax = dV
	goto aH
aI:
	m.StepsLeft = b - 1
	dX = m.T0[ax].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = c
		h = ax
		i = u
		j = I
		k = e
		l = y
		n = q
		o = s
		p = 10
		goto a
	}
	aU = dX
	goto aJ
aK:
	d0 = 18703064
	bM = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bM - aU
	d1 = 18703100
	d2 = *(*int32)(unsafe.Add(a, _consts[30]))
	bN = d2 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bN
	bO = bN
	bP = bM
	goto aL
aN:
	d4 = *(*int32)(unsafe.Add(a, _consts[15]))
	ay = d4
	goto aO
aP:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		g = c
		h = ay
		i = u
		j = aV
		k = e
		l = y
		n = q
		o = s
		p = 11
		goto a
	}
	goto aQ
aS:
	base.MemoryFill(m, e, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	az = q + 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	bT = base.B2i32(uint32(az) < uint32(bS))
	if uint32(az) < uint32(bS) {
		a9 = bT
		ba = u
		x = aW
		bb = e
		F = y
		q = az
		goto s
	}
	bU = bT
	bV = az
	goto aT
aV:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aC = d9
	goto aW
aX:
	if aC != 0 {
		aZ = aC
		a0 = aX
		Q = aA
		R = aB
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bX = base.B2i32(aD == 0)
	if aD == 0 {
		aZ = bX
		a0 = aD
		Q = aA
		R = aB
		goto d
	}
	bY = bX
	bZ = aD
	goto aY
a0:
	ec = *(*int32)(unsafe.Add(a, _consts[14]))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+4))
	C = ed
	aF = base.B2i32(ec == 0)
	goto a1
a2:
	if aF != 0 {
		b4 = aF
		aH = aE
		goto a8
	}
	ef = *(*int32)(unsafe.Add(a, _consts[12]))
	aG = ef
	goto a3
a4:
	m.StepsLeft = b - 1
	eh = m.T0[aG].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = c
		h = C
		i = E
		j = aG
		k = J
		l = aE
		n = K
		o = L
		p = 12
		goto a
	}
	aY = eh
	goto a5
a6:
	ek = 18703064
	el = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = el - aY
	em = 18703100
	en = *(*int32)(unsafe.Add(a, _consts[30]))
	b2 = en - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = b2
	b3 = b2
	goto a7
a9:
	ep = *(*int32)(unsafe.Add(a, _consts[15]))
	P = ep
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = c
		h = C
		i = E
		j = P
		k = J
		l = aH
		n = K
		o = L
		p = 13
		goto a
	}
	goto bc
bd:
	if C != 0 {
		b0 = C
		E = C
		b1 = P
		aE = aH
		goto aZ
	}
	b5 = C
	goto be
bf:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = base.B2i32(b6 == S)
	t = b6
	goto bg
bh:
	if a1 != 0 {
		goto f
	}
	aI = base.B2i32(c == 0)
	goto bi
bj:
	if aI != 0 {
		T = aI
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ew) <= uint32(t) {
		goto bU
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ex) <= uint32(t) {
		goto bV
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(t) < uint32(ez)) {
		eA = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(t))) = eA
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
		m.StepsLeft = b
		return
	}
bU:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	b8 = base.B2i32(b7 == 0)
	if b7 == 0 {
		T = b8
		goto e
	}
	a2 = b8
	goto bk
bV:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(t))) = ey
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b
	return
bl:
	m.StepsLeft = b - 1
	Fn1582(m, c, t)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		g = c
		h = a2
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 14
		goto a
	}
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b
	return
bo:
	eF = *(*int32)(unsafe.Add(a, _consts[14]))
	aJ = base.B2i32(eF == 0)
	goto bp
bq:
	if aJ != 0 {
		cb = aJ
		cc = T
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = eH
	goto br
bs:
	m.StepsLeft = b - 1
	eJ = m.T0[aK].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		g = aK
		h = T
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 15
		goto a
	}
	a3 = eJ
	goto bt
bu:
	eM = 18703064
	eN = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = eN - a3
	eO = 18703100
	eP = *(*int32)(unsafe.Add(a, _consts[30]))
	b9 = eP - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = b9
	ca = b9
	goto bv
bx:
	eR = *(*int32)(unsafe.Add(a, _consts[15]))
	a4 = eR
	goto by
bz:
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		g = a4
		h = cc
		i = t
		j = Q
		k = J
		l = R
		n = K
		o = L
		p = 16
		goto a
	}
	goto f
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto bB
}
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dB, dC, dD, dE, dF, v, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, d, y, b6, bd, be, q, b7, bf, aj, H, I, dR, dS, dT int32
	var dU, dV, dW, dX, e, dY, dZ, w, bg, d0, ak, c, d1, d2, b8, d3 int32
	var J, al, K, d4, b9, ca, d5, d6, d7, d8, d9, am, ea, eb, ec, ed int32
	var bh, bi, an, cb, ee, ef, eg, eh, ei, ej, ek, cc, el, em, bj, bk int32
	var en, cd, eo, ep, eq, er, es, et, eu, ev, ao, ew, ex, ey, ez, eA int32
	var ce, cf, cg, ch, ci, cj, L, ck, cl, ap, eB, eC, aq, G, eD, cm int32
	var eE, eF, eG, eH, eI, ar, eJ, eK, eL, eM, bl, bm, as, cn, eN, eO int32
	var eP, eQ, eR, eS, eT, co, eU, eV, bn, bo, eW, cp, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, at, e5, e6, e7, cq, e8, e9, cr, au, cs, ct, bp int32
	var bq, br, fa, cu, cv, bs, bt, fb, fc, av, aw, fd, cw, fe, ff, fg int32
	var fh, fi, ax, fj, fk, fl, fm, bu, bv, ay, cx, fn, fo, fp, fq, fr int32
	var fs, ft, cy, fu, fv, bw, bx, fw, cz, fx, fy, fz, fA, fB, fC, fD int32
	var fE, az, fF, fG, fH, fI, fJ, cA, by, bz, bA, f, fK, cB, fL, cC int32
	var fM, N, aA, aB, bB, r, fN, cD, O, aC, fO, P, fP, fQ, fR, fS int32
	var fT, fU, aD, fV, fW, fX, B, bC, aE, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, cE, f7, f8, Q, f9, cF, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, aF, gj, gk, gl, gm, gn, bD, gp, gq, bE, cG, cH, cI, cJ, cK int32
	var gr, gs, gt, gu, cL, cM, cN, cO, R, aG, bF, S, gv, aH, gw, cP int32
	var T, aI, gx, U, gy, gz, gA, gB, gC, gD, aJ, gE, gF, gG, C, bG int32
	var aK, gH, gI, gJ, gK, gL, gM, gN, gO, gP, cQ, gQ, gR, V, gS, cR int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, aL, g2, g3, g4, g5, g6, bH int32
	var g7, cS, bI, cT, cU, cV, cW, g8, g9, ha, cX, cY, cZ, aM, bJ, c0 int32
	var t, hb, c1, W, u, hc, X, hd, he, hf, hg, hh, hi, aN, hj, hk int32
	var hl, D, bK, aO, hm, hn, ho, hp, hq, hr, hs, ht, hu, c2, hv, hw int32
	var Y, hx, c3, hy, hz, hA, hB, hC, hD, hE, hF, hG, aP, hH, hI, hJ int32
	var hK, hL, bL, hM, c4, c5, hN, c6, c7, c8, c9, hO, da, aQ, aR, hP int32
	var aS, bM, db, hQ, hR, dc, aT, bN, hS, bO, hT, hU, hV, hW, hX, aU int32
	var hY, hZ, h0, s, dd, de, h1, h2, h3, h4, h5, h6, h7, aV, h8, df int32
	var Z, aW, h9, dg, ia, dh, ib, ic, bP, id, bQ, ie, ig, di, ih, dj int32
	var A, ii, ij, ik, dk, il, im, in, io, ip, dl, dm, iq, ir, is, bR int32
	var bS, it, iu, iv, iw, ix, iy, aX, iz, iA, iB, bT, iC, dn, aY, aa int32
	var iD, ab, iE, iF, iG, aZ, iH, iI, a0, ac, iJ, do, iK, iL, iM, a1 int32
	var iN, iO, ad, iP, iQ, a2, iR, iS, a3, iT, iU, iV, ae, iW, iX, iY int32
	var a4, af, iZ, i0, i1, E, i2, i3, a5, i4, i5, i6, bU, i7, i8, i9 int32
	var bV, ja, jb, jc, bW, jd, dp, a6, bX, je, jf, a7, jg, jh, ji, ag int32
	var jj, a8, a9, ba, jk, jl, jm, bb, jn, jo, jp, jq, bY, jr, dq, dr int32
	var bZ, js, b0, z, b1, jt, ds, ah, ai, ju, g, h, i, j, k, l int32
	var n, o, p, jv, jw, jx, jy, jz, jA, x, jB, jC, jD int32
	var jE, jF, jG, dt, b2, jH, jI, du, b3, jJ, jK, jL, dv, b4, jM, dw int64
	var jN, bc, dx, dy, dz, dA, b5 int64
	_, _ = i8, jb
	F = 0
	dB = m.G1
	if dB == 2 {
		goto p
	}
	d = l0
	y = l1
	b6 = l2
	bd = l3
	be = l4
	q = l5
	b7 = F
	bf = F
	aj = F
	H = F
	I = F
q:
	dR = m.G1
	if dR == 2 {
		goto r
	}
	e = F
s:
	dY = m.G1
	if dY == 0 {
		goto t
	}
	ak = b6
	c = b7
u:
	d1 = m.G1
	if d1 == 0 {
		goto v
	}
	J = ak
	al = bd
	K = bf
w:
	d4 = m.G1
	b9 = 0
	if base.B2i32(d4 == b9)|base.B2i32(e == b9) != 0 {
		goto x
	}
y:
	eA = m.G1
	if eA == 0 {
		goto z
	}
	ch = J
	ci = al
	cj = aj
A:
	L = ch
	ck = ci
	cl = K
	ap = cj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = m.G1
	if eB == 0 {
		goto C
	}
	aq = ck
	G = cl
D:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	bp = L
	bq = aq
	br = ap
H:
	fa = m.G1
	if fa == 0 {
		by = bp
		bz = bq
		bA = G
		f = br
		goto g
	}
	cu = bp
	cv = bq
	bs = G
	bt = br
I:
	fb = m.G1
	if fb == 0 {
		goto J
	}
	av = cu
	aw = cv
K:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
M:
	fJ = m.G1
	if fJ != 0 {
		goto N
	}
	cA = 1
O:
	by = av
	bz = aw
	bA = bs
	f = cA
g:
	fK = m.G1
	if fK == 0 {
		goto P
	}
	N = by
	aA = bz
	aB = bA
	bB = H
	r = I
Q:
	fN = m.G1
	if fN == 0 {
		goto R
	}
	O = aA
	aC = bB
S:
	fO = m.G1
	if fO == 0 {
		goto T
	}
	P = N
U:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	gn = m.G1
	if gn == 0 {
		cJ = P
		cK = O
		goto X
	}
	bD = P
Y:
	gp = m.G1
	if gp == 0 {
		goto Z
	}
	cH = bD
	cI = O
aa:
	cJ = cH
	cK = cI
X:
	gr = m.G1
	if gr == 0 {
		goto ab
	}
	cL = cJ
	cM = cK
	cN = aB
	cO = aC
ac:
	R = cL
	aG = cM
	bF = cN
	S = cO
ad:
	gv = m.G1
	if gv != 0 {
		goto ae
	}
	aH = base.B2i32(uint32(bF&255) < 64)
af:
	gw = m.G1
	if gw == 0 {
		goto ag
	}
	T = aG
	aI = aH
ah:
	gx = m.G1
	if gx == 0 {
		goto ai
	}
	U = R
aj:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 4) != 0 {
		goto ak
	}
al:
	g6 = m.G1
	if g6 == 0 {
		cV = U
		cW = T
		goto am
	}
	bH = U
an:
	g7 = m.G1
	if g7 == 0 {
		goto ao
	}
	cT = bH
	cU = T
ap:
	cV = cT
	cW = cU
am:
	g8 = m.G1
	if g8 == 0 {
		goto aq
	}
	cX = cV
	cY = cW
	cZ = S
ar:
	aM = cX
	bJ = cY
	c0 = aI
	t = cZ
as:
	hb = m.G1
	if hb == 0 {
		goto at
	}
	W = bJ
	u = c0
au:
	hc = m.G1
	if hc == 0 {
		goto av
	}
	X = aM
aw:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(e == 5) != 0 {
		goto ax
	}
ay:
	hL = m.G1
	if hL == 0 {
		c8 = X
		c9 = W
		goto az
	}
	bL = X
aA:
	hM = m.G1
	if hM == 0 {
		goto aB
	}
	c6 = bL
	c7 = W
aC:
	c8 = c6
	c9 = c7
az:
	hO = m.G1
	if hO == 0 {
		goto aD
	}
	aQ = c8
	aR = c9
aE:
	hP = m.G1
	if hP == 0 {
		goto aF
	}
	aT = aQ
	bN = aR
aG:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(e == 6) != 0 {
		goto aH
	}
	dn = aT
aI:
	aY = dn
	aa = bN
c:
	iD = m.G1
	if iD != 0 {
		goto aJ
	}
	ab = c - -64
aK:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 7) != 0 {
		goto aL
	}
	aZ = aa
aM:
	iH = m.G1
	if iH == 0 {
		goto aN
	}
	a0 = ab
	ac = aZ
aO:
	iJ = m.G1
	if ac != 0 {
		goto aP
	}
	do = 1
aQ:
	if do == 0 {
		ad = ac
		goto h
	}
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 8) != 0 {
		goto aR
	}
	a1 = ac
aS:
	iN = m.G1
	if iN == 0 {
		goto aT
	}
	ad = a1
h:
	iP = m.G1
	if iP == 0 {
		goto aU
	}
	a2 = a0
aV:
	iR = m.G1
	if iR == 0 {
		goto aW
	}
	a3 = a2
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 9) != 0 {
		goto aY
	}
	ae = ad
aZ:
	iW = m.G1
	if iW == 0 {
		goto a0
	}
	a4 = a3
	af = q
a1:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(e == 10) != 0 {
		goto a2
	}
	E = ae
a3:
	i2 = m.G1
	if i2 == 0 {
		goto a4
	}
	a5 = a4
a5:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 11) != 0 {
		goto a6
	}
	bU = a5
a7:
	i7 = m.G1
	if i7 == 0 {
		goto a8
	}
	dp = bU
	a6 = E
	bX = af
a9:
	je = m.G1
	if je == 0 {
		goto ba
	}
	a7 = dp
bb:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 12) != 0 {
		goto bc
	}
	ag = a7
bd:
	jj = m.G1
	if jj == 0 {
		goto be
	}
	a8 = ag
	a9 = a6
	ba = bX
bf:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 13) != 0 {
		goto bg
	}
	bb = d
bh:
	jn = m.G1
	if jn == 0 {
		goto bi
	}
bj:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 14) != 0 {
		goto bk
	}
	bY = bb
bl:
	jr = m.G1
	if jr == 0 {
		goto bm
	}
bn:
	dq = bY
	dr = a8
	bZ = a9
bo:
	js = m.G1
	if js == 0 {
		goto bp
	}
	b0 = dq
	z = dr
	b1 = bZ
i:
	jt = m.G1
	if jt == 0 {
		goto bq
	}
	ds = b1
br:
	ah = z
	ai = ds
b:
	ju = m.G1
	if ju == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 44
	dF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(v)+40))
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = dG
	y = dQ
	b6 = dH
	bd = dI
	be = dJ
	q = dK
	b7 = dL
	bf = dM
	aj = dN
	H = dO
	I = dP
	goto q
a:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = p
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 44
	m.StepsLeft = b
	return 0
r:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	e = dX
	goto s
t:
	dZ = m.G0
	w = dZ - 288
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+272)) = 200
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(w)+264)) = bg
	*(*uint16)(unsafe.Add(a, uint32(w)+284)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(w)+280)) = 14
	jE = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(w)+64)) = jE
	jF = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(w)+70)) = jF
	*(*int32)(unsafe.Add(a, uint32(w)+268)) = w - -64
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	ak = base.B2i32(d0 == bg)
	c = w
	goto u
v:
	if ak != 0 {
		cu = ak
		cv = bd
		bs = bf
		bt = aj
		goto I
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 40
	b8 = d2 << 2
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d3
	J = b8
	al = c + 264
	K = c + 48
	goto w
x:
	ca = 0
	d5 = m.G1
	if d5 == 2 {
		goto bt
	}
	bh = al
	bi = 16978114
	an = K
	cb = ca
bu:
	ee = m.G1
	if ee == 2 {
		goto bv
	}
	cc = ca
bw:
	el = m.G1
	if el == 0 {
		goto bx
	}
	bk = cb
by:
	en = m.G1
	cd = 0
	if base.B2i32(en == cd)|base.B2i32(cc == cd) != 0 {
		goto bz
	}
bA:
	ep = m.G1
	if ep == 0 {
		goto bB
	}
j:
	ez = m.G1
	if ez == 1 {
		g = d
		h = J
		i = al
		j = q
		k = K
		l = aj
		n = H
		o = I
		p = 0
		goto a
	}
	goto y
bt:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	eb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bh = ea
	bi = eb
	an = ec
	cb = ed
	goto bu
bC:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bk
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	goto j
bv:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cc = ek
	goto bw
bx:
	em = m.G0
	bj = em - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = an
	bk = bj
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1592(m, bh, bi, an)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bC
	}
	goto bA
bB:
	m.G0 = bk + 16
	goto j
z:
	ce = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	cg = base.B2i32(uint32(cf) < 2)
	if uint32(cf) < 2 {
		by = J
		bz = cg
		bA = K
		f = ce
		goto g
	}
	ch = J + 17927652
	ci = cg
	cj = ce
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 44
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eC
	aq = c + 264
	G = c + 32
	goto D
E:
	cm = 0
	eE = m.G1
	if eE == 2 {
		goto bD
	}
	bl = aq
	bm = 16978114
	as = G
	cn = cm
bE:
	eN = m.G1
	if eN == 2 {
		goto bF
	}
	co = cm
bG:
	eU = m.G1
	if eU == 0 {
		goto bH
	}
	bo = cn
bI:
	eW = m.G1
	cp = 0
	if base.B2i32(eW == cp)|base.B2i32(co == cp) != 0 {
		goto bJ
	}
bK:
	eY = m.G1
	if eY == 0 {
		goto bL
	}
k:
	cq = 1
	e8 = m.G1
	if e8 == cq {
		g = d
		h = L
		i = aq
		j = q
		k = G
		l = ap
		n = H
		o = I
		p = cq
		goto a
	}
	goto F
bD:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	eK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bl = eJ
	bm = eK
	as = eL
	cn = eM
	goto bE
bM:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bl
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bo
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	goto k
bF:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	co = eT
	goto bG
bH:
	eV = m.G0
	bn = eV - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = as
	bo = bn
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1592(m, bl, bm, as)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bM
	}
	goto bK
bL:
	m.G0 = bo + 16
	goto k
G:
	cr = L + 4
	au = ap + 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+7)))
	ct = base.B2i32(uint32(au) < uint32(cs))
	if uint32(au) < uint32(cs) {
		L = cr
		ck = ct
		cl = G
		ap = au
		goto B
	}
	bp = cr
	bq = ct
	br = au
	goto H
J:
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fc
	av = c + 264
	aw = c + 16
	goto K
L:
	cw = 0
	fe = m.G1
	if fe == 2 {
		goto bN
	}
	bu = av
	bv = 16978121
	ay = aw
	cx = cw
bO:
	fn = m.G1
	if fn == 2 {
		goto bP
	}
	cy = cw
bQ:
	fu = m.G1
	if fu == 0 {
		goto bR
	}
	bx = cx
bS:
	fw = m.G1
	cz = 0
	if base.B2i32(fw == cz)|base.B2i32(cy == cz) != 0 {
		goto bT
	}
bU:
	fy = m.G1
	if fy == 0 {
		goto bV
	}
l:
	fI = m.G1
	if fI == 1 {
		g = d
		h = av
		i = aw
		j = q
		k = bs
		l = bt
		n = H
		o = I
		p = 2
		goto a
	}
	goto M
bN:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ax)))
	fk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bu = fj
	bv = fk
	ay = fl
	cx = fm
	goto bO
bW:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bu
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bx
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	goto l
bP:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cy = ft
	goto bQ
bR:
	fv = m.G0
	bw = fv - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ay
	bx = bw
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1592(m, bu, bv, ay)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bW
	}
	goto bU
bV:
	m.G0 = bx + 16
	goto l
N:
	cA = bt
	goto O
P:
	cB = 0
	fL = *(*int32)(unsafe.Add(a, uint32(c)+272))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+280))
	N = fM
	aA = fL
	aB = cC
	bB = cB
	r = base.B2i32(cC&32 == cB)
	goto Q
R:
	if r != 0 {
		R = N
		aG = aA
		bF = aB
		S = bB
		goto ad
	}
	cD = N + 11
	O = base.B2i32(uint32(cD) < uint32(aA))
	aC = cD
	goto S
T:
	if O != 0 {
		bD = N
		goto Y
	}
	P = c + 264
	goto U
V:
	fQ = m.G1
	if fQ == 2 {
		goto bX
	}
	B = P
	bC = 16922510
	aE = 11
	dt = 0
bY:
	fY = m.G1
	if fY != 0 {
		goto bZ
	}
	b2 = base.I64_extend_i32_s(aE)
b0:
	fZ = m.G1
	f0 = m.G1
	if f0 == 2 {
		goto b1
	}
	cE = 0
b2:
	if base.B2i32(fZ == 0)|base.B2i32(cE == 0) != 0 {
		goto b3
	}
	Q = aE
b4:
	f9 = m.G1
	cF = 0
	if base.B2i32(f9 == cF)&base.B2i32(cF < Q) != 0 {
		goto b5
	}
m:
	gm = m.G1
	if gm == 1 {
		g = d
		h = P
		i = O
		j = q
		k = aB
		l = f
		n = aC
		o = r
		p = 3
		goto a
	}
	goto W
bX:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 20
	fU = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(aD)))
	fW = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jG = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	B = fV
	bC = fX
	aE = fW
	dt = jG
	goto bY
b6:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = b2
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	goto m
bZ:
	b2 = dt
	goto b0
b1:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cE = f6
	goto b2
b3:
	m.StepsLeft = b - 1
	f7 = Fn1597(m, B, b2)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto b6
	}
	Q = f7
	goto b4
b5:
	if Q != 0 {
		goto b7
	}
b8:
	gc = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Q + gc
	goto m
b7:
	ga = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, ga+gb, bC, Q)
	goto b8
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aC
	gq = *(*int32)(unsafe.Add(a, uint32(c)+268))
	bE = gq + bD
	cG = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(bE)+7)) = cG
	jH = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(bE))) = jH
	cH = bE
	cI = cG
	goto aa
ab:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cL = gu
	cM = gt
	cN = gs
	cO = 1
	goto ac
ae:
	aH = bF
	goto af
ag:
	if aH != 0 {
		aM = R
		bJ = aG
		c0 = aH
		t = S
		goto as
	}
	cP = R + 14
	T = base.B2i32(uint32(cP) < uint32(aG))
	aI = cP
	goto ah
ai:
	if T != 0 {
		bH = R
		goto an
	}
	U = c + 264
	goto aj
ak:
	gz = m.G1
	if gz == 2 {
		goto b9
	}
	C = U
	bG = 16922522
	aK = 14
	du = 0
ca:
	gH = m.G1
	if gH != 0 {
		goto cb
	}
	b3 = base.I64_extend_i32_s(aK)
cc:
	gI = m.G1
	gJ = m.G1
	if gJ == 2 {
		goto cd
	}
	cQ = 0
ce:
	if base.B2i32(gI == 0)|base.B2i32(cQ == 0) != 0 {
		goto cf
	}
	V = aK
cg:
	gS = m.G1
	cR = 0
	if base.B2i32(gS == cR)&base.B2i32(cR < V) != 0 {
		goto ch
	}
n:
	g5 = m.G1
	if g5 == 1 {
		g = d
		h = U
		i = T
		j = q
		k = aI
		l = f
		n = S
		o = r
		p = 4
		goto a
	}
	goto al
b9:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 20
	gD = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	jI = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	C = gE
	bG = gG
	aK = gF
	du = jI
	goto ca
ci:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = C
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(aL)+12)) = b3
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 20
	goto n
cb:
	b3 = du
	goto cc
cd:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cQ = gP
	goto ce
cf:
	m.StepsLeft = b - 1
	gQ = Fn1597(m, C, b3)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto ci
	}
	V = gQ
	goto cg
ch:
	if V != 0 {
		goto cj
	}
ck:
	gV = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = V + gV
	goto n
cj:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, gT+gU, bG, V)
	goto ck
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aI
	cS = *(*int32)(unsafe.Add(a, uint32(c)+268))
	bI = cS + bH
	jJ = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(bI)+6)) = jJ
	jK = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(bI))) = jK
	cT = bI
	cU = cS
	goto ap
aq:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+280))
	cX = ha
	cY = g9
	cZ = S + 1
	goto ar
at:
	c1 = aM + 1
	W = base.B2i32(uint32(c1) < uint32(bJ))
	u = c1
	goto au
av:
	if W != 0 {
		bL = aM
		goto aA
	}
	X = c + 264
	goto aw
ax:
	he = m.G1
	if he == 2 {
		goto cl
	}
	D = X
	bK = 16973376
	aO = 1
	dv = 0
cm:
	hm = m.G1
	if hm != 0 {
		goto cn
	}
	b4 = base.I64_extend_i32_s(aO)
co:
	hn = m.G1
	ho = m.G1
	if ho == 2 {
		goto cp
	}
	c2 = 0
cq:
	if base.B2i32(hn == 0)|base.B2i32(c2 == 0) != 0 {
		goto cr
	}
	Y = aO
cs:
	hx = m.G1
	c3 = 0
	if base.B2i32(hx == c3)&base.B2i32(c3 < Y) != 0 {
		goto ct
	}
o:
	hK = m.G1
	if hK == 1 {
		g = d
		h = X
		i = W
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 5
		goto a
	}
	goto ay
cl:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 20
	hi = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(aN)))
	hk = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jL = *(*int64)(unsafe.Add(a, uint32(aN)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	D = hj
	bK = hl
	aO = hk
	dv = jL
	goto cm
cu:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(aP)+12)) = b4
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 20
	goto o
cn:
	b4 = dv
	goto co
cp:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	c2 = hu
	goto cq
cr:
	m.StepsLeft = b - 1
	hv = Fn1597(m, D, b4)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto cu
	}
	Y = hv
	goto cs
ct:
	if Y != 0 {
		goto cv
	}
cw:
	hA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = Y + hA
	goto o
cv:
	hy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, hy+hz, bK, Y)
	goto cw
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = u
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	c5 = c4 + bL
	hN = 41
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(hN)
	c6 = c5
	c7 = c4
	goto aC
aD:
	da = *(*int32)(unsafe.Add(a, uint32(c)+268))
	aQ = da
	aR = base.B2i32(da == 0)
	goto aE
aF:
	if aR != 0 {
		aY = aQ
		aa = aR
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+280))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aQ))) = uint8(bM)
	db = *(*int32)(unsafe.Add(a, uint32(c)+276))
	hQ = base.B2i32(db == bM)
	if db == bM {
		aY = hQ
		aa = aS
		goto c
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+285)))
	dc = hR & 4
	if dc != 0 {
		aY = dc
		aa = aS
		goto c
	}
	aT = c + 264
	bN = aS
	goto aG
aH:
	bO = 0
	hT = m.G1
	if hT == 2 {
		goto cx
	}
	s = aT
	dd = bO
	de = bO
	dw = 0
cy:
	h1 = m.G1
	if h1 == 2 {
		goto cz
	}
	aV = bO
cA:
	h8 = m.G1
	if h8 == 0 {
		goto cB
	}
	Z = dd
	aW = de
	bc = dw
cC:
	h9 = m.G1
	if aW != 0 {
		goto cD
	}
	dg = 1
cE:
	if dg != 0 {
		goto cF
	}
	bQ = Z
cG:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(aV == 1) != 0 {
		goto cH
	}
	dj = bQ
cI:
	A = dj
cJ:
	ii = m.G1
	ij = m.G1
	if ij != 0 {
		goto cK
	}
	if A != 0 {
		goto cL
	}
	io = 7
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(io)
	ip = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dl = base.B2i32(ip == 0)
cM:
	if dl != 0 {
		goto cN
	}
	dm = 1
cO:
	if dm != 0 {
		goto cP
	}
cQ:
	is = m.G1
	if is == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iC = m.G1
	if iC == 1 {
		g = d
		h = aT
		i = bN
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 6
		goto a
	}
	dn = bT
	goto aI
cx:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 20
	hX = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(aU)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jM = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	s = hY
	dd = h0
	de = hZ
	dw = jM
	goto cy
e:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = bS
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = s
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(aX)+12)) = bc
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	bT = 0
	goto d
cz:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aV = h7
	goto cA
cB:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	jN = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	Z = df
	aW = base.B2i32(df == 0)
	bc = jN + 1
	goto cC
cD:
	dg = h9
	goto cE
cF:
	ia = m.G1
	dh = 0
	if base.B2i32(ia == dh)|base.B2i32(aV == dh) != 0 {
		goto cS
	}
	bP = Z
cT:
	id = m.G1
	if id == 0 {
		A = bP
		goto cJ
	}
	bQ = bP
	goto cG
cS:
	m.StepsLeft = b - 1
	ib = Fn1603(m, Z, bc)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		bR = Z
		bS = 0
		goto e
	}
	bP = ib
	goto cT
cH:
	m.StepsLeft = b - 1
	ig = Fn1588(m, bc)
	a = m.M
	b = m.StepsLeft
	di = 1
	ih = m.G1
	if ih == di {
		bR = bQ
		bS = di
		goto e
	}
	dj = ig
	goto cI
cK:
	dl = aW
	goto cM
cL:
	ik = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dk = ik + 1
	if dk != 0 {
		goto cU
	}
cV:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(s)+21)))
	in = im | 4
	*(*uint8)(unsafe.Add(a, uint32(s)+21)) = uint8(in)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	bT = A
	goto d
cU:
	il = *(*int32)(unsafe.Add(a, uint32(s)+4))
	base.MemoryCopy(m, A, il, dk)
	goto cV
cN:
	dm = ii
	goto cO
cP:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aV == 2) != 0 {
		goto cW
	}
cX:
	goto cQ
cW:
	m.StepsLeft = b - 1
	Fn1599(m, s)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bR = A
		bS = 2
		goto e
	}
	goto cX
cR:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	bT = A
	goto d
aJ:
	ab = aY
	goto aK
aL:
	m.StepsLeft = b - 1
	iF = Fn1794(m, d, ab)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		g = d
		h = ab
		i = aa
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 7
		goto a
	}
	aZ = iF
	goto aM
aN:
	if aZ != 0 {
		a8 = ab
		a9 = aZ
		ba = q
		goto bf
	}
	iI = *(*int32)(unsafe.Add(a, _consts[39]))
	a0 = 0
	ac = iI
	goto aO
aP:
	do = iJ
	goto aQ
aR:
	m.StepsLeft = b - 1
	iL = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		g = d
		h = a0
		i = ac
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 8
		goto a
	}
	a1 = iL
	goto aS
aT:
	iO = base.B2i32(a1 == 0)
	if a1 == 0 {
		ad = iO
		goto h
	}
	ah = a0
	ai = 7
	goto b
aU:
	iQ = *(*int32)(unsafe.Add(a, _consts[14]))
	a2 = base.B2i32(iQ == 0)
	goto aV
aW:
	if a2 != 0 {
		dp = a2
		a6 = ad
		bX = q
		goto a9
	}
	iS = *(*int32)(unsafe.Add(a, _consts[40]))
	a3 = iS
	goto aX
aY:
	m.StepsLeft = b - 1
	iU = m.T0[a3].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		g = d
		h = a3
		i = ad
		j = q
		k = u
		l = f
		n = t
		o = r
		p = 9
		goto a
	}
	ae = iU
	goto aZ
a0:
	iX = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(iX) <= 23 {
		goto cY
	}
cZ:
	dx = *(*int64)(unsafe.Add(a, _consts[42]))
	if dx <= 0 {
		goto f
	}
	dy = base.I64_extend_i32_s(ae)
	dz = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if dx-dy <= dz {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
f:
	iY = *(*int32)(unsafe.Add(a, _consts[44]))
	a4 = 0
	af = iY
	goto a1
cY:
	*(*int32)(unsafe.Add(a, _consts[41])) = 24
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
	dA = *(*int64)(unsafe.Add(a, _consts[45]))
	if dA == 0 {
		goto f
	}
	if dz < dA-dy {
		goto f
	}
	ah = 0
	ai = 7
	goto b
a2:
	m.StepsLeft = b - 1
	i0 = m.T0[af].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		g = d
		h = a4
		i = ae
		j = af
		k = u
		l = f
		n = t
		o = r
		p = 10
		goto a
	}
	E = i0
	goto a3
a4:
	if E != 0 {
		i3 = *(*int32)(unsafe.Add(a, _consts[12]))
		a5 = i3
		goto a5
	}
	ah = a4
	ai = 7
	goto b
a6:
	m.StepsLeft = b - 1
	i5 = m.T0[a5].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		g = d
		h = a5
		i = E
		j = af
		k = u
		l = f
		n = t
		o = r
		p = 11
		goto a
	}
	bU = i5
	goto a7
a8:
	i8 = 18703064
	i9 = *(*int32)(unsafe.Add(a, _consts[29]))
	bV = i9 + bU
	*(*int32)(unsafe.Add(a, _consts[29])) = bV
	ja = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(ja) < uint32(bV) {
		goto c1
	}
c2:
	jb = 18703100
	jc = *(*int32)(unsafe.Add(a, _consts[30]))
	bW = jc + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = bW
	jd = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(jd) < uint32(bW) {
		goto c3
	}
c4:
	b0 = d
	z = E
	b1 = E
	goto i
c1:
	*(*int32)(unsafe.Add(a, _consts[46])) = bV
	goto c2
c3:
	*(*int32)(unsafe.Add(a, _consts[47])) = bW
	goto c4
ba:
	jf = *(*int32)(unsafe.Add(a, _consts[44]))
	a7 = jf
	goto bb
bc:
	m.StepsLeft = b - 1
	jh = m.T0[a7].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		g = d
		h = a7
		i = a6
		j = bX
		k = u
		l = f
		n = t
		o = r
		p = 12
		goto a
	}
	ag = jh
	goto bd
be:
	if ag != 0 {
		b0 = d
		z = ag
		b1 = a6
		goto i
	}
	dq = d
	dr = ag
	bZ = 7
	goto bo
bg:
	m.StepsLeft = b - 1
	jl = Fn1654(m, d)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		g = d
		h = a8
		i = a9
		j = ba
		k = u
		l = f
		n = t
		o = r
		p = 13
		goto a
	}
	bb = jl
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	goto bj
bk:
	m.StepsLeft = b - 1
	jp = Fn1608(m, 16819180, c)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		g = bb
		h = a8
		i = a9
		j = ba
		k = u
		l = f
		n = t
		o = r
		p = 14
		goto a
	}
	bY = jp
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bY
	goto bn
bp:
	ah = 0
	ai = bZ
	goto b
bq:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(z))) = b5
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = y
	*(*uint8)(unsafe.Add(a, uint32(z)+21)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b0
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(t)
	ds = 0
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(be))) = ah
	m.G0 = c + 288
	m.StepsLeft = b
	return ai
}
func Fn2203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, cD, cE, cF, cG, cH, f, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, T, e, d, bN, bO, ap, aH, aq, bP, bl, ar int32
	var as, at, au, cW, cX, cY, cZ, c0, c1, c2, g, c3, c4, bQ, bm, av int32
	var c5, c6, aI, c, c7, aw, c8, aJ, bR, bS, bT, bU, af, ax, bV, bW int32
	var aK, ay, bX, bY, bZ, c9, da, b0, ag, ah, b1, b2, b3, db, b4, b5 int32
	var U, ai, V, dc, dd, b6, de, df, dg, dh, aL, b7, b8, b9, ca, bn int32
	var bo, di, az, W, aA, dj, aM, cb, bp, bq, dk, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, dl, cc, dm, cd, ce, br, aB, bs, P, X, Y, Z int32
	var aa, ab, ac, dn, Q, cf, do, dp, cg, ch, dq, ci, cj, aW, aX, aY int32
	var bt, aZ, dr, ds, ck, dt, bu, du, cl, a0, aj, G, H, I, J, K int32
	var L, N, dv, dw, aC, cm, dx, dy, dz, bv, dA, a1, dB, dC, a2, dD int32
	var dE, a3, dF, dG, dH, ak, dI, dJ, dK, dL, a4, aD, dM, dN, dO, O int32
	var dP, dQ, dR, a5, dS, dT, dU, bw, dV, dW, dX, bx, dY, dZ, d0, by int32
	var d1, cn, co, bz, bA, d2, d3, a6, d4, d5, d6, cp, a7, a8, a9, d7 int32
	var bB, R, bC, d8, ad, E, F, v, w, x, y, z, A, B, d9, ea int32
	var aE, eb, cq, ec, ed, ee, ef, eg, eh, ei, ej, ek, ba, el, cr, em int32
	var en, eo, ep, eq, bb, er, es, bc, et, eu, ev, bD, ew, ex, ey, ez int32
	var eA, cs, ct, cu, bE, eB, eC, bd, eD, eE, eF, cv, S, eG, cw, be int32
	var eH, bF, aF, eI, eJ, eK, eL, eM, eN, bf, eO, cx, eP, eQ, eR, eS int32
	var eT, bg, eU, eV, bh, eW, eX, eY, bG, eZ, e0, e1, e2, e3, cy, cz int32
	var cA, cB, e4, e5, bH, e6, e7, e8, cC, al, e9, i, j, k, l, n int32
	var o, p, q, r, s, t, fa, fb, fc, fd, fe, ff, h, fg, fh, fi int32
	var fj, am, aG, an, bI, bJ, ae, bK, bi, ao, bL, bj, bM, bk, C, fk int64
	var fl, fm, u int64
	_, _, _, _, _, _ = dW, dZ, ex, ez, e0, e2
	D = 0
	cD = m.G1
	if cD == 2 {
		goto k
	}
	T = l0
	e = l1
	d = l2
	bN = D
	bO = D
	ap = D
	aH = D
	aq = D
	bP = D
	bl = D
	ar = D
	as = D
	at = D
	au = D
	am = 0
l:
	cW = m.G1
	if cW == 2 {
		goto m
	}
	g = D
n:
	c3 = m.G1
	if c3 == 0 {
		goto o
	}
	bm = bN
	av = bP
p:
	c5 = m.G1
	if c5 == 0 {
		goto q
	}
	aI = bm
	c = bO
r:
	c7 = m.G1
	if c7 == 0 {
		goto s
	}
	bS = aI
	bT = aH
	bU = aq
	af = bl
	ax = at
t:
	bV = bS
	bW = ap
	aK = bT
	ay = bU
	bX = ar
	bY = as
	bZ = au
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	b0 = bV
	ag = bZ
w:
	ah = b0
	b1 = bW
	b2 = bX
	b3 = bY
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db == 0 {
		goto y
	}
	U = b1
	ai = b2
	V = b3
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
B:
	dd = m.G1
	b6 = 0
	if base.B2i32(dd == b6)|base.B2i32(g == b6) != 0 {
		goto C
	}
D:
	df = m.G1
	if df == 0 {
		goto E
	}
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	b9 = U
	ca = ai
H:
	bn = b9
	bo = ca
I:
	di = m.G1
	if di == 0 {
		goto J
	}
	az = bn
	W = aK
	aA = bo
g:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	bp = ah
	bq = ay
L:
	dk = m.G1
	if dk == 0 {
		br = T
		aB = bp
		bs = az
		P = W
		X = bq
		Y = af
		Z = aA
		aa = V
		ab = ax
		ac = ag
		goto h
	}
	aN = bp
	aO = az
	aP = W
	aQ = bq
	aR = af
	aS = aA
	aT = V
	aU = ax
	aV = ag
i:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	cd = T
	ce = aP
N:
	br = cd
	aB = aN
	bs = aO
	P = ce
	X = aQ
	Y = aR
	Z = aS
	aa = aT
	ab = aU
	ac = aV
h:
	dn = m.G1
	if dn == 0 {
		goto O
	}
	aY = br
	bt = aB
	aZ = bs
	aG = am
P:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	bu = bt
R:
	du = m.G1
	if du == 0 {
		ad = aY
		E = bu
		F = aZ
		v = P
		w = X
		x = Y
		y = Z
		z = aa
		A = ab
		B = ac
		C = aG
		goto b
	}
	cl = aY
	a0 = bu
	aj = aZ
	G = P
	H = X
	I = Y
	J = Z
	K = aa
	L = ab
	N = ac
	an = aG
S:
	dv = m.G1
	dw = m.G1
	if dw != 0 {
		goto T
	}
	aC = base.B2i32(c == 0)
U:
	if aC != 0 {
		goto V
	}
	cm = 1
W:
	if cm != 0 {
		goto X
	}
	a1 = a0
Y:
	dB = m.G1
	if dB == 0 {
		goto Z
	}
	a2 = aC
aa:
	dD = m.G1
	if dD == 0 {
		goto ab
	}
	a3 = a2
ac:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 3) != 0 {
		goto ad
	}
	ak = aj
ae:
	dI = m.G1
	if dI == 0 {
		goto af
	}
	a4 = a3
	aD = a1
	ao = an
ag:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 4) != 0 {
		goto ah
	}
	O = ak
ai:
	dP = m.G1
	if dP == 0 {
		goto aj
	}
	a5 = a4
ak:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 5) != 0 {
		goto al
	}
	bw = a5
am:
	dV = m.G1
	if dV == 0 {
		goto an
	}
	co = bw
	bz = aD
	bA = O
	bL = ao
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	a6 = co
aq:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
	cp = bz
as:
	a7 = a6
	a8 = cp
	a9 = bA
	bj = bL
at:
	d7 = m.G1
	if d7 == 0 {
		goto au
	}
	bB = a7
	R = a8
	bC = a9
	bM = bj
j:
	d8 = m.G1
	if d8 == 0 {
		goto av
	}
aw:
	ad = bB
	E = R
	F = bC
	v = G
	w = H
	x = I
	y = J
	z = K
	A = L
	B = N
	C = bM
b:
	d9 = m.G1
	if d9 == 0 {
		goto ax
	}
	aE = ad
ay:
	eb = m.G1
	if aE != 0 {
		goto az
	}
	cq = 1
aA:
	if cq != 0 {
		goto aB
	}
	cv = aE
	S = E
aC:
	eG = m.G1
	if eG == 0 {
		goto aD
	}
	bF = cv
	aF = F
aE:
	eI = m.G1
	if eI == 0 {
		goto aF
	}
	bf = bF
aG:
	eO = m.G1
	if bf != 0 {
		goto aH
	}
	cx = 1
aI:
	if cx != 0 {
		goto aJ
	}
aK:
	eS = m.G1
	if eS == 0 {
		goto aL
	}
	bg = bf
aM:
	eU = m.G1
	if eU == 0 {
		goto aN
	}
	bh = bg
aO:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 12) != 0 {
		goto aP
	}
	bG = aF
aQ:
	eZ = m.G1
	if eZ == 0 {
		goto aR
	}
	cz = bh
aS:
	cA = cz
	cB = bG
aT:
	e4 = m.G1
	if e4 == 0 {
		goto aU
	}
	bH = cA
aV:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(g == 13) != 0 {
		goto aW
	}
d:
	e8 = m.G1
	if e8 != 0 {
		goto aX
	}
	cC = S
aY:
	al = cC
c:
	e9 = m.G1
	if e9 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + -64
	cH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fj = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = cI
	e = cV
	d = cJ
	bN = cK
	bO = cL
	ap = cM
	aH = cN
	aq = cO
	bP = cP
	bl = cQ
	ar = cR
	as = cS
	at = cT
	au = cU
	am = fj
	goto l
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = t
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = s
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - -64
	m.StepsLeft = b
	return 0
m:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	g = c2
	goto n
o:
	c4 = m.G0
	bQ = c4 - 16
	m.G0 = bQ
	bm = base.B2i32(d == 0)
	av = bQ
	goto p
q:
	if bm != 0 {
		al = e
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(T)))
	aI = base.B2i32(e == 0)
	c = c6
	goto r
s:
	if aI != 0 {
		aN = aI
		aO = ap
		aP = aH
		aQ = aq
		aR = bl
		aS = ar
		aT = as
		aU = at
		aV = au
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	c8 = base.B2i32(aw == 0)
	if aw == 0 {
		aN = c8
		aO = ap
		aP = aH
		aQ = aq
		aR = aw
		aS = ar
		aT = as
		aU = at
		aV = au
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = base.B2i32(aJ <= 0)
	if aJ <= 0 {
		br = T
		aB = bR
		bs = ap
		P = aJ
		X = aq
		Y = aw
		Z = ar
		aa = as
		ab = at
		ac = au
		goto h
	}
	bS = bR
	bT = aJ
	bU = 0
	af = aw
	ax = e + 12
	goto t
v:
	da = *(*int32)(unsafe.Add(a, uint32(ax+ay*24)))
	b0 = 0
	ag = da
	goto w
y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+af))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+ag))))
	U = b4
	ai = b5
	V = base.B2i32(b4 != b5)
	goto z
A:
	if V != 0 {
		goto F
	}
	if U != 0 {
		bn = U
		bo = ai
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = af
	goto B
C:
	m.StepsLeft = b - 1
	Fn1644(m, T, 16817024, av)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		i = T
		j = ah
		k = U
		l = aK
		n = ay
		o = af
		p = ai
		q = V
		r = ax
		s = ag
		u = am
		t = 0
		goto a
	}
	goto D
E:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	az = U
	W = dg
	aA = ai
	goto g
G:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[48]))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[48]))))
	b8 = base.B2i32(aL != b7)
	if aL != b7 {
		az = b8
		W = aK
		aA = aL
		goto g
	}
	b9 = b8
	ca = aL
	goto H
J:
	ah = ah + 1
	b1 = bn
	b2 = bo
	b3 = V
	goto x
K:
	aM = ay + 1
	cb = base.B2i32(aM < W)
	if aM < W {
		bV = cb
		bW = az
		aK = W
		ay = aM
		bX = aA
		bY = V
		bZ = ag
		goto u
	}
	bp = cb
	bq = aM
	goto L
M:
	cc = base.B2i32(e == 0)
	if e == 0 {
		cl = cc
		a0 = aN
		aj = aO
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = aU
		N = aV
		an = am
		goto S
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = cc
	ce = dm
	goto N
O:
	Q = P*24 + 36
	cf = *(*int32)(unsafe.Add(a, uint32(c)+380))
	do = base.B2i32(uint32(cf) <= uint32(e))
	if uint32(cf) <= uint32(e) {
		aW = do
		aX = aB
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(dp) <= uint32(e) {
		goto a0
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+376))
	dq = base.B2i32(uint32(e) < uint32(ch))
	if uint32(e) < uint32(ch) {
		aW = dq
		aX = aB
		goto e
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	cj = base.B2i32(uint32(Q) <= uint32(ci))
	if uint32(Q) <= uint32(ci) {
		ad = cj
		E = e
		F = Q
		v = P
		w = X
		x = Y
		y = Z
		z = aa
		A = ab
		B = ac
		C = am
		goto b
	}
	aW = cj
	aX = e
e:
	aY = aW
	bt = aX
	aZ = Q
	aG = base.I64_extend_i32_u(Q)
	goto P
a0:
	cg = base.B2i32(129 <= uint32(Q))
	if 129 <= uint32(Q) {
		aW = cg
		aX = e
		goto e
	}
	ad = cg
	E = e
	F = Q
	v = P
	w = X
	x = Y
	y = Z
	z = aa
	A = ab
	B = ac
	C = am
	goto b
Q:
	m.StepsLeft = b - 1
	ds = Fn1604(m, c, e, aG)
	a = m.M
	b = m.StepsLeft
	ck = 1
	dt = m.G1
	if dt == ck {
		i = aY
		j = bt
		k = aZ
		l = P
		n = X
		o = Y
		p = Z
		q = aa
		r = ab
		s = ac
		u = aG
		t = ck
		goto a
	}
	bu = ds
	goto R
T:
	aC = cl
	goto U
V:
	cm = dv
	goto W
X:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 2) != 0 {
		goto a1
	}
	bv = a0
a2:
	dA = m.G1
	if dA == 0 {
		a7 = aC
		a8 = bv
		a9 = aj
		bj = an
		goto at
	}
	a1 = bv
	goto Y
a1:
	m.StepsLeft = b - 1
	dy = Fn1603(m, c, 36)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = aC
		j = a0
		k = aj
		l = G
		n = H
		o = I
		p = J
		q = K
		r = L
		s = N
		u = an
		t = 2
		goto a
	}
	bv = dy
	goto a2
Z:
	dC = *(*int32)(unsafe.Add(a, _consts[14]))
	a2 = base.B2i32(dC == 0)
	goto aa
ab:
	if a2 != 0 {
		co = a2
		bz = a1
		bA = aj
		bL = an
		goto ao
	}
	dE = *(*int32)(unsafe.Add(a, _consts[40]))
	a3 = dE
	goto ac
ad:
	m.StepsLeft = b - 1
	dG = m.T0[a3].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		i = a3
		j = a1
		k = aj
		l = G
		n = H
		o = I
		p = J
		q = K
		r = L
		s = N
		u = an
		t = 3
		goto a
	}
	ak = dG
	goto ae
af:
	dJ = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(dJ) <= 35 {
		goto a3
	}
a4:
	bI = *(*int64)(unsafe.Add(a, _consts[42]))
	if bI <= 0 {
		bi = bI
		goto f
	}
	bJ = base.I64_extend_i32_s(ak)
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[29])))
	if bI-bJ <= ae {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	bi = ae
f:
	dL = *(*int32)(unsafe.Add(a, _consts[44]))
	a4 = dL
	aD = 0
	ao = bi
	goto ag
a3:
	*(*int32)(unsafe.Add(a, _consts[41])) = 36
	goto a4
a5:
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
	bK = *(*int64)(unsafe.Add(a, _consts[45]))
	if bK == 0 {
		bi = ae
		goto f
	}
	dK = base.B2i32(ae < bK-bJ)
	if ae < bK-bJ {
		bi = ae
		goto f
	}
	ad = dK
	E = 0
	F = ak
	v = G
	w = H
	x = I
	y = J
	z = K
	A = L
	B = N
	C = ae
	goto b
ah:
	m.StepsLeft = b - 1
	dN = m.T0[a4].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		i = a4
		j = aD
		k = ak
		l = G
		n = H
		o = I
		p = J
		q = K
		r = L
		s = N
		u = ao
		t = 4
		goto a
	}
	O = dN
	goto ai
aj:
	dQ = base.B2i32(O == 0)
	if O == 0 {
		ad = dQ
		E = aD
		F = O
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = ao
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, _consts[12]))
	a5 = dR
	goto ak
al:
	m.StepsLeft = b - 1
	dT = m.T0[a5].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		i = a5
		j = aD
		k = O
		l = G
		n = H
		o = I
		p = J
		q = K
		r = L
		s = N
		u = ao
		t = 5
		goto a
	}
	bw = dT
	goto am
an:
	dW = 18703064
	dX = *(*int32)(unsafe.Add(a, _consts[29]))
	bx = dX + bw
	*(*int32)(unsafe.Add(a, _consts[29])) = bx
	dY = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(dY) < uint32(bx) {
		goto a6
	}
a7:
	dZ = 18703100
	d0 = *(*int32)(unsafe.Add(a, _consts[30]))
	by = d0 + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = by
	d1 = *(*int32)(unsafe.Add(a, _consts[47]))
	cn = base.B2i32(uint32(by) <= uint32(d1))
	if cn == 0 {
		goto a8
	}
a9:
	bB = cn
	R = O
	bC = O
	bM = ao
	goto j
a6:
	*(*int32)(unsafe.Add(a, _consts[46])) = bx
	goto a7
a8:
	*(*int32)(unsafe.Add(a, _consts[47])) = by
	goto a9
ap:
	d3 = *(*int32)(unsafe.Add(a, _consts[44]))
	a6 = d3
	goto aq
ar:
	m.StepsLeft = b - 1
	d5 = m.T0[a6].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = a6
		j = bz
		k = bA
		l = G
		n = H
		o = I
		p = J
		q = K
		r = L
		s = N
		u = bL
		t = 6
		goto a
	}
	cp = d5
	goto as
au:
	if a8 != 0 {
		bB = a7
		R = a8
		bC = a9
		bM = bj
		goto j
	}
	ad = a7
	E = 0
	F = a9
	v = G
	w = H
	x = I
	y = J
	z = K
	A = L
	B = N
	C = bj
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = 0
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(R))) = bk
	goto aw
ax:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	aE = base.B2i32(ea == 0)
	goto ay
az:
	cq = eb
	goto aA
aB:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 7) != 0 {
		goto ba
	}
bb:
	ee = m.G1
	if ee == 0 {
		goto bc
	}
	ba = aE
bd:
	el = m.G1
	if ba != 0 {
		goto be
	}
	cr = 1
bf:
	if cr != 0 {
		goto bg
	}
bh:
	ep = m.G1
	if ep == 0 {
		goto bi
	}
	bb = ba
bj:
	er = m.G1
	if er == 0 {
		goto bk
	}
	bc = bb
bl:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 9) != 0 {
		goto bm
	}
	bD = E
bn:
	ew = m.G1
	if ew == 0 {
		goto bo
	}
	ct = bc
bp:
	cu = ct
	bE = bD
bq:
	eB = m.G1
	if eB == 0 {
		goto br
	}
	bd = cu
bs:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 10) != 0 {
		goto bt
	}
bu:
	eF = m.G1
	if eF == 0 {
		al = e
		goto c
	}
	cv = bd
	S = bE
	goto aC
ba:
	m.StepsLeft = b - 1
	Fn2041(m, c, d)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = aE
		j = E
		k = F
		l = v
		n = w
		o = x
		p = y
		q = z
		r = A
		s = B
		u = C
		t = 7
		goto a
	}
	goto bb
bc:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ef) <= uint32(d) {
		goto bv
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(eg) <= uint32(d) {
		goto bw
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(ei)) {
		ej = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ej
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		al = e
		goto c
	}
bv:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ba = base.B2i32(ek == 0)
	goto bd
bw:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	al = e
	goto c
be:
	cr = el
	goto bf
bg:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 8) != 0 {
		goto bx
	}
by:
	eo = m.G1
	if eo == 0 {
		al = e
		goto c
	}
	goto bh
bx:
	m.StepsLeft = b - 1
	Fn1582(m, c, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		i = ba
		j = E
		k = F
		l = v
		n = w
		o = x
		p = y
		q = z
		r = A
		s = B
		u = C
		t = 8
		goto a
	}
	goto by
bi:
	eq = *(*int32)(unsafe.Add(a, _consts[14]))
	bb = base.B2i32(eq == 0)
	goto bj
bk:
	if bb != 0 {
		cu = bb
		bE = E
		goto bq
	}
	es = *(*int32)(unsafe.Add(a, _consts[12]))
	bc = es
	goto bl
bm:
	m.StepsLeft = b - 1
	eu = m.T0[bc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		i = bc
		j = E
		k = F
		l = v
		n = w
		o = x
		p = y
		q = z
		r = A
		s = B
		u = C
		t = 9
		goto a
	}
	bD = eu
	goto bn
bo:
	ex = 18703064
	ey = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ey - bD
	ez = 18703100
	eA = *(*int32)(unsafe.Add(a, _consts[30]))
	cs = eA - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = cs
	ct = cs
	goto bp
br:
	eC = *(*int32)(unsafe.Add(a, _consts[15]))
	bd = eC
	goto bs
bt:
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		i = bd
		j = bE
		k = F
		l = v
		n = w
		o = x
		p = y
		q = z
		r = A
		s = B
		u = C
		t = 10
		goto a
	}
	goto bu
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cw + 1
	be = S + cw*24
	fk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(be+28))) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(be+20))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(be+12))) = fm
	eH = *(*int32)(unsafe.Add(a, uint32(c)+380))
	bF = base.B2i32(uint32(eH) <= uint32(d))
	aF = be
	goto aE
aF:
	if bF != 0 {
		goto bz
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(eJ) <= uint32(d) {
		goto bA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(eL)) {
		eM = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = eM
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		goto d
	}
bz:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bf = base.B2i32(eN == 0)
	goto aG
bA:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	goto d
aH:
	cx = eO
	goto aI
aJ:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 11) != 0 {
		goto bB
	}
bC:
	eR = m.G1
	if eR == 0 {
		goto d
	}
	goto aK
bB:
	m.StepsLeft = b - 1
	Fn1582(m, c, d)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = bf
		j = S
		k = aF
		l = v
		n = w
		o = x
		p = y
		q = z
		r = A
		s = B
		u = C
		t = 11
		goto a
	}
	goto bC
aL:
	eT = *(*int32)(unsafe.Add(a, _consts[14]))
	bg = base.B2i32(eT == 0)
	goto aM
aN:
	if bg != 0 {
		cA = bg
		cB = aF
		goto aT
	}
	eV = *(*int32)(unsafe.Add(a, _consts[12]))
	bh = eV
	goto aO
aP:
	m.StepsLeft = b - 1
	eX = m.T0[bh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		i = bh
		j = S
		k = aF
		l = v
		n = w
		o = x
		p = y
		q = z
		r = A
		s = B
		u = C
		t = 12
		goto a
	}
	bG = eX
	goto aQ
aR:
	e0 = 18703064
	e1 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = e1 - bG
	e2 = 18703100
	e3 = *(*int32)(unsafe.Add(a, _consts[30]))
	cy = e3 - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = cy
	cz = cy
	goto aS
aU:
	e5 = *(*int32)(unsafe.Add(a, _consts[15]))
	bH = e5
	goto aV
aW:
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		i = bH
		j = S
		k = cB
		l = v
		n = w
		o = x
		p = y
		q = z
		r = A
		s = B
		u = C
		t = 13
		goto a
	}
	goto d
aX:
	cC = e
	goto aY
aZ:
	m.G0 = av + 16
	m.StepsLeft = b
	return al
}
func Fn2243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, cS, cT, cU, cV, cW, B, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, C, I, a5, bE, bF, av, ae, bG, aw, ax, ay, az int32
	var af, da, db, dc, dd, de, df, dg, g, dh, di, bH, dj, dk, aA, c int32
	var D, dl, dm, bI, a6, a7, dn, a8, do, bJ, bK, dp, aB, bL, bM, a9 int32
	var bN, bO, bP, aj, bQ, dq, dr, bR, bS, ba, bT, aC, ds, bU, bV, bb int32
	var bW, ag, bX, dt, du, bc, ak, aD, aE, bY, dv, bZ, b0, bd, be, bf int32
	var aF, bg, bh, bi, bj, bk, dw, T, aG, ah, w, x, aH, h, y, z int32
	var dx, dy, b1, dz, dA, dB, dC, dD, aI, E, dE, dF, b2, dG, F, dH int32
	var J, dI, b3, al, aJ, dJ, dK, dL, aK, bl, dM, dN, dO, dP, b4, K int32
	var f, dQ, dR, aL, dS, dT, dU, b5, dV, b6, b7, b8, aM, dW, dX, dY int32
	var bm, dZ, d0, aN, d1, d2, aO, d3, d4, d5, bn, d6, d7, d8, d9, ea int32
	var b9, ca, cb, bo, eb, ec, aP, ed, ee, U, V, N, W, X, Y, Z int32
	var aa, ab, ac, ad, ef, eg, d, am, aQ, cc, ai, aR, an, ao, ap, aq int32
	var ar, eh, ei, aS, ej, ek, aT, el, em, en, e, eo, ep, as, eq, er int32
	var es, A, et, eu, bp, ev, ew, aU, ex, at, cd, ce, ey, cf, ez, eA int32
	var eB, eC, cg, eD, ch, eE, ci, eF, eG, cj, ck, bq, aV, O, P, L int32
	var Q, R, eH, eI, eJ, i, eK, aW, eL, aX, eM, aY, S, eN, eO, eP int32
	var cl, cm, eQ, cn, co, aZ, eR, eS, eT, br, bs, eU, cp, cq, eV, eW int32
	var eX, cr, eY, eZ, cs, ct, a0, au, e0, e1, cu, bt, a1, cv, cw, cx int32
	var cy, bu, bv, bw, e2, e3, e4, cz, a2, a3, a4, e5, cA, e6, e7, cB int32
	var bx, cC, e8, by, cD, cE, cF, cG, bz, cH, bA, cI, cJ, cK, cL, cM int32
	var e9, fa, bB, fb, cN, fc, bC, cO, cP, cQ, fd, fe, ff, fg, cR, bD int32
	var fh, j, k, l, n, o, p, q, r, s, t, u, v, fi, fj, fk int32
	var fl, fm, fn, G, fo, fp, fq int32
	_, _ = d7, d9
	H = 0
	cS = m.G1
	if cS == 2 {
		goto k
	}
	C = l0
	I = l1
	a5 = H
	bE = H
	bF = H
	av = H
	ae = H
	bG = H
	aw = H
	ax = H
	ay = H
	az = H
	af = H
l:
	da = m.G1
	if da == 2 {
		goto m
	}
	g = H
n:
	dh = m.G1
	if dh == 0 {
		goto o
	}
	aA = bE
	c = bF
	D = bG
p:
	dl = m.G1
	if dl == 0 {
		goto q
	}
	a6 = a5
	a7 = aA
r:
	dn = m.G1
	if dn == 0 {
		goto s
	}
	T = a6
	aG = a7
	ah = av
	w = ae
	x = aw
	aH = ax
	h = ay
	y = az
	z = af
t:
	dx = m.G1
	if dx == 0 {
		goto u
	}
v:
	dy = m.G1
	b1 = 0
	if base.B2i32(dy == b1)|base.B2i32(g == b1) != 0 {
		goto w
	}
x:
	dA = m.G1
	if dA == 0 {
		goto y
	}
z:
	dB = m.G1
	if dB == 0 {
		goto A
	}
	aI = aG
	E = aH
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	F = T
D:
	dH = m.G1
	if dH != 0 {
		goto E
	}
	J = base.B2i32(F == 0)
F:
	dI = m.G1
	if dI == 0 {
		goto G
	}
	al = I
	aJ = ah
H:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	dL = m.G1
	if dL == 0 {
		goto K
	}
	aK = al
	bl = aJ
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	b4 = bl
P:
	K = aK
	f = b4
Q:
	dQ = m.G1
	if dQ == 0 {
		goto R
	}
	aL = C
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	aM = aL
U:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	dY = m.G1
	if dY == 0 {
		U = aM
		V = K
		N = F
		W = J
		X = f
		Y = w
		Z = x
		aa = E
		ab = h
		ac = y
		ad = z
		goto b
	}
	bm = aM
e:
	dZ = m.G1
	if dZ == 0 {
		goto X
	}
	aN = bm
Y:
	d1 = m.G1
	if d1 == 0 {
		goto Z
	}
	aO = aN
aa:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	bn = w
ac:
	d6 = m.G1
	if d6 == 0 {
		goto ad
	}
	ca = aO
ae:
	cb = ca
	bo = bn
af:
	eb = m.G1
	if eb == 0 {
		goto ag
	}
	aP = cb
ah:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
aj:
	U = aP
	V = K
	N = F
	W = J
	X = f
	Y = bo
	Z = x
	aa = E
	ab = h
	ac = y
	ad = z
b:
	ef = m.G1
	if ef == 0 {
		goto ak
	}
	d = U
	am = V
	aQ = N
	cc = W
	ai = X
	aR = Y
	an = Z
	ao = aa
	ap = ab
	aq = ac
	ar = ad
al:
	eh = m.G1
	if eh == 0 {
		goto am
	}
	aS = cc
an:
	ej = m.G1
	if ej == 0 {
		goto ao
	}
	aT = am
ap:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
ar:
	en = m.G1
	if en == 0 {
		goto as
	}
	e = aT
at:
	eo = m.G1
	if eo == 0 {
		goto au
	}
	as = aS
av:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 8) != 0 {
		goto aw
	}
	A = aQ
ax:
	et = m.G1
	if et == 0 {
		goto ay
	}
	bq = as
	aV = aR
	O = an
	P = ao
	L = ap
	Q = aq
	R = ar
az:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
	i = ai
aB:
	eK = m.G1
	if eK == 0 {
		goto aC
	}
	aW = bq
aD:
	eL = m.G1
	if eL == 0 {
		goto aE
	}
	aY = aW
	S = aV
aF:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 10) != 0 {
		goto aG
	}
aH:
	eP = m.G1
	if eP == 0 {
		goto aI
	}
	aZ = aY
aJ:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 11) != 0 {
		goto aK
	}
aL:
	eT = m.G1
	if eT == 0 {
		a0 = aZ
		au = S
		goto c
	}
	br = aZ
	bs = S
aM:
	eU = m.G1
	if eU == 0 {
		goto aN
	}
	cp = br
	cq = bs
aO:
	eV = m.G1
	if eV == 0 {
		goto aP
	}
	ct = cp
aQ:
	a0 = ct
	au = cq
c:
	e0 = m.G1
	if e0 == 0 {
		goto aR
	}
	bu = a0
	bv = au
	bw = O
aS:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 12) != 0 {
		goto aT
	}
aU:
	e4 = m.G1
	if e4 != 0 {
		goto aV
	}
	cz = 0
aW:
	a2 = bu
	a3 = cz
	a4 = bw
f:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 13) != 0 {
		goto aX
	}
aY:
	e7 = m.G1
	if e7 == 0 {
		goto aZ
	}
	cD = A
	cE = a2
	cF = i
a0:
	cG = cD
	bz = cE
	cH = cF
	bA = a3
	cI = a4
	cJ = P
	cK = L
	cL = Q
	cM = R
a1:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto a2
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+78)))
	cN = fb | 2
	*(*uint16)(unsafe.Add(a, uint32(bB)+78)) = uint16(cN)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	bC = bB
	cO = cN
	cP = base.B2i32(fc == 0)
a3:
	if cP != 0 {
		goto a4
	}
	cQ = 1
a5:
	if cQ != 0 {
		goto a6
	}
a7:
	ff = m.G1
	if ff == 0 {
		goto a8
	}
	cR = bC
a9:
	bD = cR
g:
	fh = m.G1
	if fh == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 52
	cW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = cX
	I = c9
	a5 = cY
	bE = cZ
	bF = c0
	av = c1
	ae = c2
	bG = c3
	aw = c4
	ax = c5
	ay = c6
	az = c7
	af = c8
	goto l
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = v
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = u
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 52
	m.StepsLeft = b
	return 0
m:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	g = dg
	goto n
o:
	di = m.G0
	bH = di - 48
	m.G0 = bH
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(I)+43)))
	aA = base.B2i32(dk != 1)
	c = dj
	D = bH
	goto p
q:
	if aA != 0 {
		d = C
		am = I
		aQ = a5
		cc = aA
		ai = av
		aR = ae
		an = aw
		ao = ax
		ap = ay
		aq = az
		ar = af
		goto al
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dm + 1
	bI = *(*int32)(unsafe.Add(a, uint32(I)+52))
	a6 = bI
	a7 = base.B2i32(bI == 0)
	goto r
s:
	if a7 == 0 {
		goto bb
	}
bc:
	dp = *(*int32)(unsafe.Add(a, uint32(I)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(dp)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bL == 0 {
		goto bd
	}
	bM = bL
	a9 = aB + 1
	bN = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = (bN + bM&223) * -1640531535
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if bP != 0 {
		bM = bP
		a9 = a9 + 1
		bN = bO
		goto be
	}
	aj = bO
bf:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if bQ != 0 {
		goto bg
	}
	bS = c + 416
	ba = c + 420
bh:
	bT = 18703460
	aC = *(*int32)(unsafe.Add(a, uint32(bS)))
	ds = base.B2i32(aC == 0)
	if aC == 0 {
		aF = bT
		bg = ds
		bh = ae
		bi = ba
		bj = aC
		bk = af
		goto d
	}
	bU = ae
	bV = ba
	bb = aC
	bW = af
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	dt = base.B2i32(aj != bX)
	if aj != bX {
		b0 = dt
		bd = bU
		be = bW
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bc = du
	ak = aB
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aD == aE {
		goto bk
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[48]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[48]))))
	if bY != dv {
		b0 = ak
		bd = bY
		be = aE
		goto h
	}
bl:
	bZ = 1
	bc = bc + bZ
	ak = ak + bZ
	goto bj
bb:
	a8 = a6
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(a8)))
	bJ = base.B2i32(c != do)
	if bJ == 0 {
		goto bn
	}
	bK = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if bK != 0 {
		a8 = bK
		goto bm
	}
	goto bc
bn:
	U = C
	V = I
	N = 0
	W = bJ
	X = av
	Y = ae
	Z = aw
	aa = ax
	ab = ay
	ac = az
	ad = af
	goto b
bd:
	aj = 0
	goto bf
bg:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+412))
	dr = base.I32_rem_u_s(aj, dq)
	bR = bQ + dr<<3
	bS = bR
	ba = bR + 4
	goto bh
d:
	dw = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	T = dw
	aG = aF
	ah = bg
	w = bh
	x = aj
	aH = bi
	h = aB
	y = bj
	z = bk
	goto t
bo:
	aF = bT
	bg = b0
	bh = bd
	bi = ag
	bj = bf
	bk = be
	goto d
h:
	bf = bb - 1
	if bf != 0 {
		bU = bd
		bV = ag
		bb = bf
		bW = be
		goto bi
	}
	goto bo
bk:
	if aD != 0 {
		goto bl
	}
	aF = ag
	bg = ak
	bh = aD
	bi = ag
	bj = bb
	bk = aE
	goto d
u:
	if T != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	goto v
w:
	m.StepsLeft = b - 1
	Fn1644(m, C, 16817083, D)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = C
		k = I
		l = T
		n = aG
		o = ah
		p = w
		q = x
		r = aH
		s = h
		t = y
		u = z
		v = 0
		goto a
	}
	goto x
y:
	U = C
	V = I
	N = 1
	W = aG
	X = ah
	Y = w
	Z = x
	aa = aH
	ab = h
	ac = y
	ad = z
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	aI = D + 44
	E = dD
	goto B
C:
	m.StepsLeft = b - 1
	dF = Fn1773(m, c, I, T, E, aI)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	dG = m.G1
	if dG == b2 {
		j = C
		k = I
		l = T
		n = aI
		o = ah
		p = w
		q = x
		r = E
		s = h
		t = y
		u = z
		v = b2
		goto a
	}
	F = dF
	goto D
E:
	J = aI
	goto F
G:
	if J != 0 {
		aK = I
		bl = ah
		goto L
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+44))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = b3
	al = D + 16
	aJ = b3
	goto H
I:
	m.StepsLeft = b - 1
	Fn1644(m, C, 16819180, al)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = C
		k = al
		l = F
		n = J
		o = aJ
		p = w
		q = x
		r = E
		s = h
		t = y
		u = z
		v = 2
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = F
	K = al
	f = aJ
	goto Q
M:
	m.StepsLeft = b - 1
	Fn2374(m, c, aK)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		j = C
		k = aK
		l = F
		n = J
		o = bl
		p = w
		q = x
		r = E
		s = h
		t = y
		u = z
		v = 3
		goto a
	}
	goto N
O:
	dP = *(*int32)(unsafe.Add(a, uint32(D)+44))
	b4 = dP
	goto P
R:
	dR = base.B2i32(f == 0)
	if f == 0 {
		U = dR
		V = K
		N = F
		W = J
		X = f
		Y = w
		Z = x
		aa = E
		ab = h
		ac = y
		ad = z
		goto b
	}
	aL = base.B2i32(c == 0)
	goto S
T:
	if aL != 0 {
		bm = aL
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(dT) <= uint32(f) {
		goto bp
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(dU) <= uint32(f) {
		goto bq
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(f) < uint32(dV)) {
		b6 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = b6
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = f
		U = b6
		V = K
		N = F
		W = J
		X = f
		Y = w
		Z = x
		aa = E
		ab = h
		ac = y
		ad = z
		goto b
	}
bp:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	b8 = base.B2i32(b7 == 0)
	if b7 == 0 {
		bm = b8
		goto e
	}
	aM = b8
	goto U
bq:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = f
	U = b5
	V = K
	N = F
	W = J
	X = f
	Y = w
	Z = x
	aa = E
	ab = h
	ac = y
	ad = z
	goto b
V:
	m.StepsLeft = b - 1
	Fn1582(m, c, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = aM
		k = K
		l = F
		n = J
		o = f
		p = w
		q = x
		r = E
		s = h
		t = y
		u = z
		v = 4
		goto a
	}
	goto W
X:
	d0 = *(*int32)(unsafe.Add(a, _consts[14]))
	aN = base.B2i32(d0 == 0)
	goto Y
Z:
	if aN != 0 {
		cb = aN
		bo = w
		goto af
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = d2
	goto aa
ab:
	m.StepsLeft = b - 1
	d4 = m.T0[aO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = aO
		k = K
		l = F
		n = J
		o = f
		p = w
		q = x
		r = E
		s = h
		t = y
		u = z
		v = 5
		goto a
	}
	bn = d4
	goto ac
ad:
	d7 = 18703064
	d8 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = d8 - bn
	d9 = 18703100
	ea = *(*int32)(unsafe.Add(a, _consts[30]))
	b9 = ea - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = b9
	ca = b9
	goto ae
ag:
	ec = *(*int32)(unsafe.Add(a, _consts[15]))
	aP = ec
	goto ah
ai:
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = aP
		k = K
		l = F
		n = J
		o = f
		p = bo
		q = x
		r = E
		s = h
		t = y
		u = z
		v = 6
		goto a
	}
	goto aj
ak:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eg - 1
	bD = N
	goto g
am:
	ei = int32(*(*int16)(unsafe.Add(a, uint32(am)+34)))
	aS = base.B2i32(0 <= ei)
	goto an
ao:
	if aS != 0 {
		e = am
		goto at
	}
	ek = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = ek
	aT = D + 32
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1644(m, d, 16898742, aT)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		j = d
		k = aT
		l = aQ
		n = aS
		o = ai
		p = aR
		q = an
		r = ao
		s = ap
		t = aq
		u = ar
		v = 7
		goto a
	}
	goto ar
as:
	bD = 1
	goto g
au:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+44))
	as = ep
	goto av
aw:
	m.StepsLeft = b - 1
	er = Fn2248(m, c, as, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		j = d
		k = e
		l = aQ
		n = as
		o = ai
		p = aR
		q = an
		r = ao
		s = ap
		t = aq
		u = ar
		v = 8
		goto a
	}
	A = er
	goto ax
ay:
	if A == 0 {
		goto br
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(bp)
	ev = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if aU == bp {
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ex <= 0 {
		goto i
	}
	at = aU + 52
	cd = bp
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = at - 28
	ey = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 0 <= ey {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cf + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(at-31))))
	if ez&4 == 0 {
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(at)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+24))
	m.StepsLeft = b - 1
	Fn2265(m, d, eC)
	a = m.M
	b = m.StepsLeft
j:
	cg = cd + 1
	eD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cg < eD {
		at = at + 48
		cd = cg
		goto bs
	}
i:
	ch = e + 34
	eE = 65535
	*(*uint16)(unsafe.Add(a, uint32(ch))) = uint16(eE)
	ci = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(ci)
	eF = *(*int32)(unsafe.Add(a, uint32(c)+388))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = ci
	eG = *(*int32)(unsafe.Add(a, uint32(c)+328))
	cj = 1
	ck = eG + cj
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ck
	bq = ck
	aV = cj
	O = ev
	P = ew
	L = ch
	Q = eF
	R = eu
	goto az
br:
	cG = A
	bz = as
	cH = ai
	bA = 1
	cI = an
	cJ = ao
	cK = ap
	cL = aq
	cM = ar
	goto a1
aA:
	m.StepsLeft = b - 1
	eI = Fn2223(m, d, A, 64)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		j = d
		k = e
		l = A
		n = bq
		o = ai
		p = aV
		q = O
		r = P
		s = L
		t = Q
		u = R
		v = 9
		goto a
	}
	i = eI
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = Q
	aW = base.B2i32(i == 0)
	goto aD
aE:
	if aW != 0 {
		br = aW
		bs = aV
		goto aM
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eM = base.B2i32(aX == 0)
	if aX == 0 {
		cp = eM
		cq = aX
		goto aO
	}
	aY = e + 4
	S = aX
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2413(m, d, S, L, aY)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		j = d
		k = e
		l = A
		n = aY
		o = i
		p = S
		q = O
		r = P
		s = L
		t = Q
		u = R
		v = 10
		goto a
	}
	goto aH
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cl != 0 {
		a0 = cl
		au = S
		goto c
	}
	cm = int32(*(*int16)(unsafe.Add(a, uint32(L))))
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(eQ)))
	co = base.B2i32(cm != cn)
	if cm != cn {
		a0 = co
		au = S
		goto c
	}
	aZ = co
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2414(m, d, e, A, 64)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		j = d
		k = e
		l = A
		n = aZ
		o = i
		p = S
		q = O
		r = P
		s = L
		t = Q
		u = R
		v = 11
		goto a
	}
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+34)) = 0
	a2 = br
	a3 = bs
	a4 = O
	goto f
aP:
	eW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eW
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(i)+34)))
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(eX)
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cr
	*(*uint16)(unsafe.Add(a, uint32(i)+34)) = uint16(cr)
	eY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cs = eY | eZ&98
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cs
	ct = cs
	goto aQ
aR:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	*(*uint16)(unsafe.Add(a, uint32(e)+36)) = uint16(e1)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if cu == 0 {
		goto bt
	}
	cw = cu
	cx = au
	cy = O
bu:
	bu = cw
	bv = cx
	bw = cy
	goto aS
bt:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a1 = bt - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a1
	cv = 0
	if a1 != 0 {
		a2 = bt
		a3 = cv
		a4 = a1
		goto f
	}
	cw = bt
	cx = cv
	cy = a1
	goto bu
aT:
	m.StepsLeft = b - 1
	Fn1579(m, c, i)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		j = d
		k = e
		l = A
		n = bu
		o = i
		p = bv
		q = bw
		r = P
		s = L
		t = Q
		u = R
		v = 12
		goto a
	}
	goto aU
aV:
	cz = bv
	goto aW
aX:
	cA = 1
	m.StepsLeft = b - 1
	Fn2039(m, c, A, cA)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == cA {
		j = d
		k = e
		l = A
		n = a2
		o = i
		p = a3
		q = a4
		r = P
		s = L
		t = Q
		u = R
		v = 13
		goto a
	}
	goto aY
aZ:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+328))
	bx = cB - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bx
	cC = 0
	if bx == cC {
		goto bv
	}
	by = cC
bw:
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(R)
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(by)
	cD = by
	cE = cB
	cF = bx
	goto a0
bv:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	by = e8
	goto bw
a2:
	bC = cG
	cO = bz
	cP = bz
	goto a3
a4:
	cQ = e9
	goto a5
a6:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 14) != 0 {
		goto bx
	}
by:
	goto a7
bx:
	m.StepsLeft = b - 1
	Fn1979(m, c, e)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		j = d
		k = e
		l = bC
		n = cO
		o = cH
		p = bA
		q = cI
		r = cJ
		s = cK
		t = cL
		u = cM
		v = 14
		goto a
	}
	goto by
a8:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cR = bA + fg
	goto a9
ba:
	m.G0 = D + 48
	m.StepsLeft = b
	return bD
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, eY, eZ, e0, e1, e2, d, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, k, cs, I, aw, ct, bm, ax, bn, cu, ag, ah, J int32
	var cv, fg, fh, fi, fj, fk, fl, fm, j, fn, bo, fo, fp, cw, cx, bp int32
	var a3, ay, bq, fq, cy, fr, fs, cz, br, ft, cA, cB, fu, fv, cC, cD int32
	var g, fw, cE, cF, bs, ai, al, fx, cG, fy, fz, cH, fA, cI, cJ, bt int32
	var bu, bv, fB, fC, fD, fE, fF, fG, cK, fH, fI, a4, a5, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, cL, fR, fS, cM, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, cN, f1, f2, f3, bw, cO, f4, cP, aJ, c, f5, bx, cQ, cR, by int32
	var az, aK, f6, cS, f7, f8, cT, bz, f9, cU, ga, gb, cV, cW, h, gc int32
	var gd, a6, ge, cX, gf, cY, gg, gh, gi, cZ, c0, V, am, bA, gj, c1 int32
	var gk, gl, c2, aL, c3, c4, c5, c6, bB, bC, bD, bE, gm, gn, gp, gq int32
	var gr, gs, c7, gt, gu, a7, a8, gv, gw, gx, gy, gz, gA, gB, gC, c8 int32
	var gD, gE, c9, gF, gG, gH, gI, gJ, gK, gL, gM, da, gN, gO, gP, bF int32
	var gQ, db, aM, aN, aO, f, gR, bG, dc, dd, aA, a9, ba, gS, de, df int32
	var gT, dg, dh, bH, bI, gU, di, gV, gW, dj, dk, aB, R, gX, dl, dm int32
	var W, an, bJ, gY, dn, gZ, g0, do, aP, dp, dq, dr, ds, bK, bL, bM int32
	var bN, g1, g2, g3, g4, g5, g6, dt, g7, g8, bb, bc, g9, ha, hb, hc int32
	var hd, he, hf, hg, du, hh, hi, dv, hj, hk, hl, hm, hn, ho, hp, hq int32
	var dw, hr, hs, ht, bO, hu, dx, aQ, aR, ao, i, hv, dy, hw, hx, bd int32
	var aC, hy, hz, dz, hA, hB, dA, hC, aD, hD, dB, be, hE, hF, hG, aS int32
	var hH, dC, hI, dD, hJ, hK, hL, hM, hN, dE, hO, hP, aE, bP, hQ, hR int32
	var hS, hT, hU, hV, hW, bQ, hX, hY, dF, hZ, aT, dG, dH, h0, dI, h1 int32
	var h2, h3, h4, h5, bR, h6, dJ, h7, X, bS, h8, h9, ia, ib, dK, ic int32
	var dL, bT, id, dM, ie, ig, dN, dO, aU, ih, dP, dQ, dR, dS, ii, ij int32
	var ik, il, im, in, dT, io, ip, iq, ir, is, it, dU, dV, bf, bg, bU int32
	var iu, dW, dX, ap, dY, dZ, Y, aa, d0, iv, d1, d2, iw, bh, aq, aj int32
	var ix, bV, bW, d3, iy, iz, d4, bX, d5, d6, bY, iA, aV, iB, iC, bi int32
	var iD, d7, iE, iF, bZ, iG, ar, iH, b0, b1, aW, b2, iI, iJ, iK, aX int32
	var iL, d8, iM, d9, iN, iO, iP, iQ, iR, ea, iS, iT, aF, b3, iU, iV int32
	var iW, iX, iY, iZ, i0, b4, i1, i2, eb, i3, aY, ec, ed, i4, ee, i5 int32
	var i6, i7, i8, i9, b5, ja, ef, jb, Z, b6, jc, jd, je, jf, eg, jg int32
	var eh, b7, jh, ei, ji, jj, ej, ek, aZ, jk, el, em, en, eo, jl, jm int32
	var jn, jo, jp, jq, ep, jr, js, jt, ju, b8, b9, ca, jv, jw, jx, cb int32
	var cc, cd, jy, eq, er, ce, bj, jz, es, et, cf, eu, cg, ch, ci, jA int32
	var ev, ew, cj, ex, ey, a0, ez, eA, jB, eB, eC, jC, ck, jD, eD, jE int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, jF, jG, jH int32
	var jI, jJ, jK, e, jL, jM, jN int32
	var ae, jO, jP, jQ, jR, jS, jT, jU, jV, jW, S, K, T, ab, L, N int64
	var O, P, Q, aG, eE, eF, eG, eH, ak, as, at, au, av, ac, cl, af int64
	var a1, eI, eJ, jX, a2, ad, aH, cm, cn, co, eK, eL, eM, eN, cp, aI int64
	var cq, eO, eP, bk, eQ, bl, eR, eS, eT, eU, eV, eW, cr, eX, z, A int64
	var B, C, D, E, F, G, H int64
	U = 0
	ae = 0
	eY = m.G1
	if eY == 2 {
		goto o
	}
	k = l0
	cs = l1
	I = l2
	aw = U
	ct = U
	bm = U
	ax = U
	bn = U
	cu = U
	ag = U
	ah = U
	J = U
	cv = U
	S = ae
	K = ae
	T = ae
	ab = ae
	L = ae
	N = ae
	O = ae
	P = ae
	Q = ae
p:
	fg = m.G1
	if fg == 2 {
		goto q
	}
	j = U
r:
	fn = m.G1
	if fn == 0 {
		goto s
	}
	bp = cs
	a3 = ct
	ay = cu
	bq = cv
t:
	fq = m.G1
	if fq == 0 {
		goto u
	}
	br = bp
v:
	ft = m.G1
	cA = 0
	if base.B2i32(ft == cA)|base.B2i32(j == cA) != 0 {
		goto w
	}
	cC = ay
x:
	cD = br
	g = cC
y:
	fw = m.G1
	if fw == 0 {
		goto z
	}
	bs = cD
	ai = a3
	al = bm
A:
	fx = m.G1
	if fx == 0 {
		goto B
	}
	bu = bs
	bv = bn
C:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
	cP = bv
E:
	aJ = bu
	c = cP
e:
	f5 = m.G1
	if f5 == 0 {
		goto F
	}
	by = aJ
	az = ai
	aK = al
G:
	f6 = m.G1
	if f6 == 0 {
		goto H
	}
	bz = by
I:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	cV = az
K:
	cW = bz
	h = cV
L:
	gc = m.G1
	if gc == 0 {
		goto M
	}
	a6 = cW
N:
	ge = m.G1
	if a6 != 0 {
		goto O
	}
	cX = 1
P:
	if cX != 0 {
		goto Q
	}
R:
	gi = m.G1
	if gi == 0 {
		goto S
	}
	V = a6
	am = aw
	bA = ax
T:
	gj = m.G1
	if gj == 0 {
		goto U
	}
	bC = am
	bD = aK
	bE = bA
V:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
	db = bD
X:
	aM = V
	aN = bC
	aO = bE
	f = db
f:
	gR = m.G1
	if gR == 0 {
		goto Y
	}
	aA = aM
	a9 = aN
	ba = aO
Z:
	gS = m.G1
	if gS == 0 {
		goto aa
	}
	bH = a9
	bI = ba
ab:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
	dj = ah
ad:
	dk = bH
	aB = bI
	R = dj
ae:
	gX = m.G1
	if gX == 0 {
		goto af
	}
	W = aA
	an = I
	bJ = dk
ag:
	gY = m.G1
	if gY == 0 {
		goto ah
	}
	bL = an
	bM = bJ
	bN = ag
ai:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
	dx = bN
ak:
	aQ = W
	aR = bL
	ao = bM
	i = dx
g:
	hv = m.G1
	if hv == 0 {
		goto al
	}
	bd = aQ
	aC = aR
am:
	hy = m.G1
	if hy == 0 {
		goto an
	}
ao:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(j == 7) != 0 {
		goto ap
	}
	dA = k
aq:
	hC = m.G1
	if hC == 0 {
		goto ar
	}
	aD = dA
as:
	hD = m.G1
	if hD == 0 {
		goto at
	}
	be = bd
	aG = ab
au:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(j == 8) != 0 {
		goto av
	}
	aS = ao
aw:
	hH = m.G1
	if aS != 0 {
		goto ax
	}
	dC = 1
ay:
	if dC != 0 {
		goto az
	}
aA:
	it = m.G1
	if it == 0 {
		goto aB
	}
	bf = be
	bg = aC
	bU = aB
aC:
	iu = m.G1
	if iu == 0 {
		goto aD
	}
	dX = bf
	eG = S
	eH = T
	ak = L
	as = N
	at = O
	au = P
	av = Q
aE:
	ap = aD
	dY = dX
	dZ = bg
	Y = aS
	aa = bU
	d0 = J
	ac = eG
	cl = K
	af = eH
	a1 = aG
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = m.G1
	if iv == 0 {
		goto aG
	}
	bh = dY
	aq = dZ
	aj = d0
aH:
	ix = m.G1
	if ix == 0 {
		goto aI
	}
	bY = bh
aJ:
	iA = m.G1
	if iA == 0 {
		goto aK
	}
	aV = bY
	a2 = cl
	ad = a1
aL:
	iB = m.G1
	if iB == 0 {
		goto aM
	}
	bi = ap
aN:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(j == 10) != 0 {
		goto aO
	}
	bZ = bi
aP:
	iG = m.G1
	if iG == 0 {
		b8 = bZ
		b9 = aV
		ca = aq
		cm = a2
		goto aQ
	}
	ar = bZ
aR:
	iH = m.G1
	if iH == 0 {
		goto aS
	}
	aW = aV
	b2 = aq
	aH = a2
aT:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(j == 11) != 0 {
		goto aU
	}
	aX = b2
aV:
	iL = m.G1
	if aX != 0 {
		goto aW
	}
	d8 = 1
aX:
	if d8 == 0 {
		er = ar
		ce = aW
		bj = aX
		eK = aH
		eL = ad
		goto aY
	}
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(j == 12) != 0 {
		goto aZ
	}
a0:
	b8 = ar
	b9 = aW
	ca = aX
	cm = aH
aQ:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(j == 13) != 0 {
		goto a1
	}
a2:
	jx = m.G1
	if jx == 0 {
		goto b
	}
	cb = b8
	cc = b9
	cd = ca
	cn = cm
	co = ad
k:
	jy = m.G1
	if jy != 0 {
		goto a3
	}
	eq = Y
a4:
	er = cb
	ce = cc
	bj = eq
	eK = cn
	eL = co
aY:
	jz = m.G1
	if jz == 0 {
		goto a5
	}
	es = Y
	et = aa
	eM = ac
	eN = eK
a6:
	cf = er
	eu = ce
	cg = bj
	ch = es
	ci = et
	cp = eM
	aI = eN
	cq = eL
a7:
	jA = m.G1
	if jA == 0 {
		goto a8
	}
	ew = eu
	eP = af
a9:
	cj = cf
	ex = ew
	ey = cg
	a0 = ch
	ez = ci
	eA = aj
	bk = cp
	eQ = aI
	bl = eP
	eR = cq
	eS = ak
	eT = as
	eU = at
	eV = au
	eW = av
ba:
	jB = m.G1
	if jB == 0 {
		goto bb
	}
	ck = ey
	eX = eQ
bc:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(j == 14) != 0 {
		goto bd
	}
b:
	m.StepsLeft = b
	return
o:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 124
	e2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	jP = *(*int64)(unsafe.Add(a, uint32(d)+48))
	jQ = *(*int64)(unsafe.Add(a, uint32(d)+56))
	jR = *(*int64)(unsafe.Add(a, uint32(d)+64))
	fc = *(*int32)(unsafe.Add(a, uint32(d)+72))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+76))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+80))
	jS = *(*int64)(unsafe.Add(a, uint32(d)+84))
	jT = *(*int64)(unsafe.Add(a, uint32(d)+92))
	jU = *(*int64)(unsafe.Add(a, uint32(d)+100))
	jV = *(*int64)(unsafe.Add(a, uint32(d)+108))
	jW = *(*int64)(unsafe.Add(a, uint32(d)+116))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = e3
	cs = ff
	I = e4
	aw = e5
	ct = e6
	bm = e7
	ax = e8
	bn = e9
	cu = fa
	ag = fb
	ah = fc
	J = fd
	cv = fe
	S = jO
	K = jP
	T = jQ
	ab = jR
	L = jS
	N = jT
	O = jU
	P = jV
	Q = jW
	goto p
a:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = y
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = bq
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = H
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 124
	m.StepsLeft = b
	return
q:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	j = fm
	goto r
s:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if bo == 0 {
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(k)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+16)))
	cx = 514
	bp = base.B2i32(cw&cx != cx)
	a3 = cw
	ay = bo
	bq = fp
	goto t
u:
	if bp != 0 {
		goto be
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+18)))
	fr = base.B2i32(cy != 1)
	if cy == 1 {
		fs = *(*int32)(unsafe.Add(a, uint32(ay)+8))
		cD = fr
		g = fs
		goto y
	}
be:
	cz = a3 & 1
	if cz != 0 {
		goto b
	}
	br = cz
	goto v
w:
	cB = 1
	m.StepsLeft = b - 1
	fu = Fn1596(m, ay, cB)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == cB {
		l = k
		n = br
		o = I
		p = aw
		q = a3
		r = bm
		s = ax
		t = bn
		u = ay
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 0
		goto a
	}
	cC = fu
	goto x
z:
	if g == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+16)))
	bs = base.B2i32(cF&2 == 0)
	ai = cE
	al = cF
	goto A
B:
	if bs != 0 {
		goto bf
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+18)))
	fy = base.B2i32(cG != 1)
	if cG == 1 {
		fz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		aJ = fy
		c = fz
		goto e
	}
bf:
	if al&16 != 0 {
		goto bg
	}
	cJ = 0
	bt = al & 1
	if bt != 0 {
		aJ = bt
		c = cJ
		goto e
	}
	bu = bt
	bv = cJ
	goto C
bg:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fA = base.B2i32(al&1024 == 0)
	if al&1024 == 0 {
		aJ = fA
		c = cH
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = cI
	c = cH + cI
	goto e
D:
	fC = m.G1
	if fC == 2 {
		goto bh
	}
	a4 = ai
	a5 = 1
bi:
	fJ = m.G1
	fK = m.G1
	if fK == 2 {
		goto bj
	}
	cL = 0
bk:
	if base.B2i32(fJ == 0)|base.B2i32(cL == 0) != 0 {
		goto bl
	}
	cM = a5
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cO = 1
	f4 = m.G1
	if f4 == cO {
		l = k
		n = bu
		o = I
		p = aw
		q = ai
		r = al
		s = ax
		t = bv
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = cO
		goto a
	}
	cP = bw
	goto E
bh:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(cK)))
	fI = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	a4 = fH
	a5 = fI
	goto bi
bo:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = a4
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = a5
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	bw = 0
	goto h
bj:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cL = fQ
	goto bk
bl:
	m.StepsLeft = b - 1
	fR = Fn1596(m, a4, a5)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto bo
	}
	cM = fR
	goto bm
bn:
	if cM != 0 {
		fU = *(*int32)(unsafe.Add(a, uint32(a4)+12))
		bw = fU
		goto h
	}
	bw = 0
	goto h
F:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bx == 0 {
		goto b
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	cR = 514
	by = base.B2i32(cQ&cR != cR)
	az = bx
	aK = cQ
	goto G
H:
	if by != 0 {
		goto bp
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(az)+18)))
	f7 = base.B2i32(cS != 1)
	if cS == 1 {
		f8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
		cW = f7
		h = f8
		goto L
	}
bp:
	cT = aK & 1
	if cT != 0 {
		goto b
	}
	bz = cT
	goto I
J:
	cU = 1
	m.StepsLeft = b - 1
	ga = Fn1596(m, az, cU)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cU {
		l = k
		n = bz
		o = I
		p = aw
		q = az
		r = aK
		s = ax
		t = c
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 2
		goto a
	}
	cV = ga
	goto K
M:
	if h == 0 {
		goto b
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = gd
	goto N
O:
	cX = ge
	goto P
Q:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 3) != 0 {
		goto bq
	}
br:
	gh = m.G1
	if gh == 0 {
		goto bs
	}
	goto R
bq:
	cY = 1
	m.StepsLeft = b - 1
	Fn1719(m, k, g, c, cY, -1)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == cY {
		l = k
		n = a6
		o = I
		p = aw
		q = h
		r = aK
		s = ax
		t = c
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 3
		goto a
	}
	goto br
bs:
	m.StepsLeft = b
	return
S:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+16)))
	V = cZ
	am = c0
	bA = base.B2i32(c0&2 == 0)
	goto T
U:
	if bA != 0 {
		goto bt
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	gk = base.B2i32(c1 != 1)
	if c1 == 1 {
		gl = *(*int32)(unsafe.Add(a, uint32(V)+12))
		aM = V
		aN = am
		aO = gk
		f = gl
		goto f
	}
bt:
	c2 = 0
	aL = base.B2i32(am&16 == c2)
	if aL == c2 {
		goto bu
	}
	c6 = 0
	bB = am & 1
	if bB != 0 {
		aM = V
		aN = bB
		aO = aL
		f = c6
		goto f
	}
	bC = bB
	bD = c6
	bE = aL
	goto V
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c4 = base.B2i32(am&1024 == 0)
	if am&1024 == 0 {
		aM = V
		aN = c4
		aO = aL
		f = c3
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	aM = c5
	aN = c4
	aO = aL
	f = c3 + c5
	goto f
W:
	gn = m.G1
	if gn == 2 {
		goto bv
	}
	a7 = V
	a8 = 1
bw:
	gv = m.G1
	gw = m.G1
	if gw == 2 {
		goto bx
	}
	c8 = 0
by:
	if base.B2i32(gv == 0)|base.B2i32(c8 == 0) != 0 {
		goto bz
	}
	c9 = a8
bA:
	gF = m.G1
	if gF == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gQ = m.G1
	if gQ == 1 {
		l = k
		n = V
		o = I
		p = bC
		q = h
		r = bD
		s = bE
		t = c
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 4
		goto a
	}
	db = bF
	goto X
bv:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 8
	gs = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(c7)))
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	a7 = gt
	a8 = gu
	goto bw
bC:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a7
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = a8
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 8
	bF = 0
	goto i
bx:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	c8 = gC
	goto by
bz:
	m.StepsLeft = b - 1
	gD = Fn1596(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bC
	}
	c9 = gD
	goto bA
bB:
	if c9 != 0 {
		gG = *(*int32)(unsafe.Add(a, uint32(a7)+12))
		bF = gG
		goto i
	}
	bF = 0
	goto i
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bG == 0 {
		goto b
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+16)))
	dd = 514
	aA = bG
	a9 = dc
	ba = base.B2i32(dc&dd != dd)
	goto Z
aa:
	if ba != 0 {
		dg = ba
		goto l
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+18)))
	df = base.B2i32(de != 1)
	if de != 1 {
		dg = df
		goto l
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dk = a9
	aB = df
	R = gT
	goto ae
l:
	dh = a9 & 1
	if dh != 0 {
		goto b
	}
	bH = dh
	bI = dg
	goto ab
ac:
	di = 1
	m.StepsLeft = b - 1
	gV = Fn1596(m, aA, di)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == di {
		l = k
		n = aA
		o = I
		p = bH
		q = h
		r = f
		s = bI
		t = c
		u = g
		v = ag
		w = ah
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 5
		goto a
	}
	dj = gV
	goto ad
af:
	if R == 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+16)))
	W = dl
	an = dm
	bJ = base.B2i32(dm&2 == 0)
	goto ag
ah:
	if bJ != 0 {
		goto bD
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+18)))
	gZ = base.B2i32(dn != 1)
	if dn == 1 {
		g0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
		aQ = W
		aR = an
		ao = gZ
		i = g0
		goto g
	}
bD:
	do = 0
	aP = base.B2i32(an&16 == do)
	if aP == do {
		goto bE
	}
	ds = 0
	bK = an & 1
	if bK != 0 {
		aQ = W
		aR = bK
		ao = aP
		i = ds
		goto g
	}
	bL = bK
	bM = aP
	bN = ds
	goto ai
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dq = base.B2i32(an&1024 == 0)
	if an&1024 == 0 {
		aQ = W
		aR = dq
		ao = aP
		i = dp
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = dr
	aR = dq
	ao = aP
	i = dp + dr
	goto g
aj:
	g2 = m.G1
	if g2 == 2 {
		goto bF
	}
	bb = W
	bc = 1
bG:
	g9 = m.G1
	ha = m.G1
	if ha == 2 {
		goto bH
	}
	du = 0
bI:
	if base.B2i32(g9 == 0)|base.B2i32(du == 0) != 0 {
		goto bJ
	}
	dv = bc
bK:
	hj = m.G1
	if hj == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hu = m.G1
	if hu == 1 {
		l = k
		n = W
		o = bL
		p = bM
		q = h
		r = f
		s = aB
		t = c
		u = g
		v = bN
		w = R
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 6
		goto a
	}
	dx = bO
	goto ak
bF:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 8
	g6 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	bb = g7
	bc = g8
	goto bG
bM:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bc
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	bO = 0
	goto j
bH:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	du = hg
	goto bI
bJ:
	m.StepsLeft = b - 1
	hh = Fn1596(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto bM
	}
	dv = hh
	goto bK
bL:
	if dv != 0 {
		hk = *(*int32)(unsafe.Add(a, uint32(bb)+12))
		bO = hk
		goto j
	}
	bO = 0
	goto j
al:
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	hw = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+128))
	bd = base.B2i32(c < hx)
	aC = dy
	goto am
an:
	if bd != 0 {
		aD = k
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 18
	goto ao
ap:
	dz = 1
	m.StepsLeft = b - 1
	hA = Fn1648(m, aC, 16861637, -1, dz, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == dz {
		l = k
		n = bd
		o = aC
		p = ao
		q = h
		r = f
		s = aB
		t = c
		u = g
		v = i
		w = R
		x = J
		z = S
		A = K
		B = T
		C = ab
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 7
		goto a
	}
	dA = hA
	goto aq
ar:
	m.StepsLeft = b
	return
at:
	dB = c + 1
	be = dB
	aG = base.I64_extend_i32_s(dB)
	goto au
av:
	m.StepsLeft = b - 1
	hF = Fn1588(m, aG)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		l = aD
		n = be
		o = aC
		p = ao
		q = h
		r = f
		s = aB
		t = c
		u = g
		v = i
		w = R
		x = J
		z = S
		A = K
		B = T
		C = aG
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 8
		goto a
	}
	aS = hF
	goto aw
ax:
	dC = hH
	goto ay
az:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(j == 9) != 0 {
		goto bN
	}
bO:
	is = m.G1
	if is == 0 {
		goto bP
	}
	goto aA
bN:
	dD = 0
	hJ = m.G1
	if hJ == 2 {
		goto bQ
	}
	aE = aD
	bP = dD
bR:
	hQ = m.G1
	if hQ == 2 {
		goto bS
	}
	bQ = dD
bT:
	hX = m.G1
	hY = m.G1
	if hY != 0 {
		goto bU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+17)))
	aT = dF
	dG = base.B2i32(hZ&144 == 0)
bV:
	if dG != 0 {
		goto bW
	}
	dH = 1
bX:
	if dH != 0 {
		goto bY
	}
bZ:
	h4 = m.G1
	if h4 == 0 {
		goto b0
	}
b1:
	bR = aT
b2:
	h6 = m.G1
	if h6 == 0 {
		goto b3
	}
	X = aE
	bS = bR
b4:
	h8 = m.G1
	if h8 == 0 {
		goto b5
	}
	bT = bS
b6:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bQ == 1) != 0 {
		goto b7
	}
b8:
	ig = m.G1
	if ig == 0 {
		goto b9
	}
c:
	ir = m.G1
	if ir == 1 {
		l = aD
		n = be
		o = aC
		p = aS
		q = h
		r = f
		s = aB
		t = c
		u = g
		v = i
		w = R
		x = J
		z = S
		A = K
		B = T
		C = aG
		D = L
		E = N
		F = O
		G = P
		H = Q
		y = 9
		goto a
	}
	goto bO
bQ:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 8
	hN = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(dE)))
	hP = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	aE = hO
	bP = hP
	goto bR
m:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dS
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dR
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 8
	goto c
bS:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bQ = hW
	goto bT
bU:
	aT = bP
	dG = bP
	goto bV
bW:
	dH = hX
	goto bX
bY:
	h0 = m.G1
	dI = 0
	if base.B2i32(h0 == dI)|base.B2i32(bQ == dI) != 0 {
		goto ca
	}
cb:
	h2 = m.G1
	if h2 == 0 {
		goto cc
	}
	goto bZ
ca:
	m.StepsLeft = b - 1
	Fn1649(m, aT)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		dQ = aE
		dR = aT
		dS = 0
		goto m
	}
	goto cb
cc:
	h3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	bR = h3
	goto b2
b0:
	h5 = 1
	*(*uint16)(unsafe.Add(a, uint32(aT)+16)) = uint16(h5)
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = 7
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+83)))
	X = dJ
	bS = h7
	goto b4
b5:
	if bS != 0 {
		goto c
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+84)))
	if h9 != 0 {
		goto c
	}
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+83)) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(X)+220))
	if 0 < ib {
		goto cd
	}
ce:
	dK = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+332)) = uint16(dK)
	ic = *(*int32)(unsafe.Add(a, uint32(X)+328))
	*(*int32)(unsafe.Add(a, uint32(X)+328)) = ic + 1
	dL = *(*int32)(unsafe.Add(a, uint32(X)+288))
	if dL == dK {
		goto c
	}
	bT = dL
	goto b6
cd:
	*(*int32)(unsafe.Add(a, uint32(X)+320)) = 1
	goto ce
b7:
	m.StepsLeft = b - 1
	Fn1644(m, bT, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	dM = 1
	ie = m.G1
	if ie == dM {
		dQ = X
		dR = bT
		dS = dM
		goto m
	}
	goto b8
b9:
	dN = *(*int32)(unsafe.Add(a, uint32(X)+288))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = 7
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+164))
	if dO == 0 {
		goto c
	}
	aU = dO
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 7
	ih = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	*(*int32)(unsafe.Add(a, uint32(aU)+40)) = ih + 1
	dP = *(*int32)(unsafe.Add(a, uint32(aU)+164))
	if dP != 0 {
		aU = dP
		goto cf
	}
	goto c
bP:
	m.StepsLeft = b
	return
aB:
	dU = 0
	dV = c - f
	bf = base.B2i32(dU <= dV)
	bg = dV
	bU = dU
	goto aC
aD:
	if bf != 0 {
		dW = i - f
		eF = 0
		dX = dW
		eG = eF
		eH = eF
		ak = base.I64_extend_i32_s(bg)
		as = base.I64_extend_i32_s(f - 1)
		at = base.I64_extend_i32_s(c ^ -1)
		au = base.I64_extend_i32_u(dW)
		av = base.I64_extend_i32_u(i)
		goto aE
	}
	eE = 0
	cj = aD
	ex = bf
	ey = bg
	a0 = aS
	ez = bU
	eA = J
	bk = eE
	eQ = K
	bl = eE
	eR = aG
	eS = L
	eT = N
	eU = O
	eV = P
	eW = Q
	goto ba
aG:
	d1 = g + base.I32_wrap_i64(af)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bh = d1
	aq = d2
	aj = base.B2i32(d2 != iw)
	goto aH
aI:
	if aj == 0 {
		goto cg
	}
ch:
	*(*uint8)(unsafe.Add(a, uint32(Y+base.I32_wrap_i64(ac)))) = uint8(aq)
	cf = ap
	eu = bh
	cg = aq
	ch = Y
	ci = aa
	cp = ac + 1
	aI = af
	cq = a1
	goto a7
ci:
	bY = base.B2i32(f < i)
	goto aJ
cg:
	if f != 0 {
		goto cj
	}
ck:
	d6 = 0
cl:
	if d6 == 0 {
		goto ci
	}
	goto ch
cj:
	bV = bh
	bW = h
	d3 = f
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	d4 = iy - iz
	if d4 != 0 {
		d6 = d4
		goto cl
	}
	bX = 1
	d5 = d3 - bX
	if d5 != 0 {
		bV = bV + bX
		bW = bW + bX
		d3 = d5
		goto cm
	}
	goto ck
aK:
	if bY != 0 {
		eI = a1 + au
		eJ = eI - 1
		jX = int64(*(*int32)(unsafe.Add(a, uint32(bq)+128)))
		aV = base.B2i32(eJ <= jX)
		a2 = eJ
		ad = eI
		goto aL
	}
	cb = ap
	cc = aa
	cd = aq
	cn = cl
	co = a1
	goto k
aM:
	if aV != 0 {
		ar = ap
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = 18
	iC = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = iC
	goto aN
aO:
	d7 = 1
	m.StepsLeft = b - 1
	iE = Fn1648(m, bi, 16861637, -1, d7, 0)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == d7 {
		l = bi
		n = aV
		o = aq
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		v = i
		w = R
		x = aj
		z = ac
		A = a2
		B = af
		C = ad
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 10
		goto a
	}
	bZ = iE
	goto aP
aS:
	b0 = aa + 1
	b1 = aa & b0
	if b1 != 0 {
		cb = ar
		cc = b0
		cd = b1
		cn = a2
		co = ad
		goto k
	}
	aW = b0
	b2 = b1
	aH = base.I64_extend32_s(ad) + (ad + at)
	goto aT
aU:
	m.StepsLeft = b - 1
	iJ = Fn1591(m, Y, aH)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		l = ar
		n = aW
		o = b2
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		v = i
		w = R
		x = aj
		z = ac
		A = aH
		B = af
		C = ad
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 11
		goto a
	}
	aX = iJ
	goto aV
aW:
	d8 = iL
	goto aX
aZ:
	d9 = 0
	iN = m.G1
	if iN == 2 {
		goto cn
	}
	aF = ar
	b3 = d9
co:
	iU = m.G1
	if iU == 2 {
		goto cp
	}
	b4 = d9
cq:
	i1 = m.G1
	i2 = m.G1
	if i2 != 0 {
		goto cr
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+17)))
	aY = eb
	ec = base.B2i32(i3&144 == 0)
cs:
	if ec != 0 {
		goto ct
	}
	ed = 1
cu:
	if ed != 0 {
		goto cv
	}
cw:
	i8 = m.G1
	if i8 == 0 {
		goto cx
	}
cy:
	b5 = aY
cz:
	ja = m.G1
	if ja == 0 {
		goto cA
	}
	Z = aF
	b6 = b5
cB:
	jc = m.G1
	if jc == 0 {
		goto cC
	}
	b7 = b6
cD:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(b4 == 1) != 0 {
		goto cE
	}
cF:
	jj = m.G1
	if jj == 0 {
		goto cG
	}
d:
	ju = m.G1
	if ju == 1 {
		l = ar
		n = aW
		o = aX
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		v = i
		w = R
		x = aj
		z = ac
		A = aH
		B = af
		C = ad
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 12
		goto a
	}
	goto a0
cn:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 8
	iR = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(ea)))
	iT = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	aF = iS
	b3 = iT
	goto co
n:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = eo
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = em
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = en
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	goto d
cp:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	b4 = i0
	goto cq
cr:
	aY = b3
	ec = b3
	goto cs
ct:
	ed = i1
	goto cu
cv:
	i4 = m.G1
	ee = 0
	if base.B2i32(i4 == ee)|base.B2i32(b4 == ee) != 0 {
		goto cH
	}
cI:
	i6 = m.G1
	if i6 == 0 {
		goto cJ
	}
	goto cw
cH:
	m.StepsLeft = b - 1
	Fn1649(m, aY)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		em = aF
		en = aY
		eo = 0
		goto n
	}
	goto cI
cJ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b5 = i7
	goto cz
cx:
	i9 = 1
	*(*uint16)(unsafe.Add(a, uint32(aY)+16)) = uint16(i9)
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = 7
	ef = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+83)))
	Z = ef
	b6 = jb
	goto cB
cC:
	if b6 != 0 {
		goto d
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+84)))
	if jd != 0 {
		goto d
	}
	je = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+83)) = uint8(je)
	jf = *(*int32)(unsafe.Add(a, uint32(Z)+220))
	if 0 < jf {
		goto cK
	}
cL:
	eg = 0
	*(*uint16)(unsafe.Add(a, uint32(Z)+332)) = uint16(eg)
	jg = *(*int32)(unsafe.Add(a, uint32(Z)+328))
	*(*int32)(unsafe.Add(a, uint32(Z)+328)) = jg + 1
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	if eh == eg {
		goto d
	}
	b7 = eh
	goto cD
cK:
	*(*int32)(unsafe.Add(a, uint32(Z)+320)) = 1
	goto cL
cE:
	m.StepsLeft = b - 1
	Fn1644(m, b7, 16779079, 0)
	a = m.M
	b = m.StepsLeft
	ei = 1
	ji = m.G1
	if ji == ei {
		em = Z
		en = b7
		eo = ei
		goto n
	}
	goto cF
cG:
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = 7
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+164))
	if ek == 0 {
		goto d
	}
	aZ = ek
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 7
	jk = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	*(*int32)(unsafe.Add(a, uint32(aZ)+40)) = jk + 1
	el = *(*int32)(unsafe.Add(a, uint32(aZ)+164))
	if el != 0 {
		aZ = el
		goto cM
	}
	goto d
a1:
	m.StepsLeft = b - 1
	Fn1590(m, Y)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		l = b8
		n = b9
		o = ca
		p = Y
		q = h
		r = f
		s = aa
		t = c
		u = g
		v = i
		w = R
		x = aj
		z = ac
		A = cm
		B = af
		C = ad
		D = ak
		E = as
		F = at
		G = au
		H = av
		y = 13
		goto a
	}
	goto a2
a3:
	eq = cd
	goto a4
a5:
	if i != 0 {
		goto cN
	}
cO:
	es = bj
	et = ce
	eM = ac + av
	eN = af + as
	goto a6
cN:
	base.MemoryCopy(m, base.I32_wrap_i64(ac)+bj, R, i)
	goto cO
a8:
	eO = aI + 1
	ev = base.B2i32(aI < ak)
	if aI < ak {
		ap = cf
		dY = ev
		dZ = cg
		Y = ch
		aa = ci
		d0 = aj
		ac = cp
		cl = aI
		af = eO
		a1 = cq
		goto aF
	}
	ew = ev
	eP = eO
	goto a9
bb:
	cr = base.I64_extend_i32_u(c) - bl
	eB = base.I32_wrap_i64(cr)
	if eB != 0 {
		goto cP
	}
cQ:
	eC = base.I32_wrap_i64(bk + cr)
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+eC))) = uint8(jC)
	ck = eC
	eX = cr
	goto bc
cP:
	base.MemoryCopy(m, a0+base.I32_wrap_i64(bk), g+base.I32_wrap_i64(bl), eB)
	goto cQ
bd:
	eD = 1
	m.StepsLeft = b - 1
	Fn1719(m, cj, a0, ck, eD, 1078)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == eD {
		l = cj
		n = ex
		o = ck
		p = a0
		q = h
		r = f
		s = ez
		t = c
		u = g
		v = i
		w = R
		x = eA
		z = bk
		A = eX
		B = bl
		C = eR
		D = eS
		E = eT
		F = eU
		G = eV
		H = eW
		y = 14
		goto a
	}
	goto b
	goto b
}
func Fn3227(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dW, dX, dY, dZ, d0, e, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ad, f, cz, cA, av, aw, ax, am, k, ay, az int32
	var aA, ae, s, ef, eg, eh, ei, ej, ek, el, l, em, en, aT, aU, c int32
	var eo, ep, cB, cC, cD, bH, bI, eq, cE, aV, er, es, et, eu, ev, an int32
	var ew, ex, ey, ez, eA, eB, aW, aX, bJ, cF, cG, bK, eC, eD, eE, eF int32
	var eG, eH, eI, aY, eJ, eK, af, aZ, ao, a0, eL, cH, eM, eN, eO, eP int32
	var a1, aB, a2, eQ, eR, cI, eS, a3, eT, eU, cJ, cK, eV, eW, eX, eY int32
	var bL, bM, bN, bO, eZ, e0, e1, e2, e3, e4, ap, e5, e6, e7, cL, e8 int32
	var bP, e9, cM, cN, fa, a4, S, fb, fc, cO, fd, n, fe, cP, aq, cQ int32
	var cR, cS, bQ, ff, fg, cT, cU, fh, a5, a6, ag, j, i, o, d, fi int32
	var fj, fk, p, fl, ah, fm, q, fn, fo, cV, cW, cX, cY, cZ, c0, a7 int32
	var c1, a8, bR, a9, bS, ar, fp, c2, fq, c3, fr, bT, fs, ba, ft, c4 int32
	var c5, c6, c7, bU, bV, c8, fu, c9, da, bW, db, dc, dd, de, df, T int32
	var aC, aD, aE, fv, bb, dg, dh, di, bc, bX, bd, as, aF, aG, be, bf int32
	var fw, bg, bh, fx, fy, fz, U, fA, bi, bj, fB, fC, fD, bk, fE, dj int32
	var bY, bZ, dk, bl, b0, b1, b2, dl, fF, fG, dm, b3, fH, fI, dn, do int32
	var fJ, bm, J, aH, K, L, at, t, ai, fK, fL, fM, u, fN, dp, fO int32
	var aj, dq, b4, bn, bo, bp, dr, fP, fQ, b5, fR, fS, b6, b7, b8, bq int32
	var ds, dt, b9, du, ca, fT, fU, cb, br, N, cc, cd, bs, dv, ce, dw int32
	var cf, fV, dx, dy, dz, cg, dA, dB, bt, dC, ch, dD, ci, cj, bu, aI int32
	var fW, ck, fX, dE, fY, dF, dG, fZ, dH, dI, dJ, cl, cm, cn, co, cp int32
	var cq, cr, cs, dK, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, f0, dL int32
	var f1, f2, f3, dM, f4, ct, f5, f6, f7, cu, f8, cv, O, aJ, aK, aL int32
	var aM, aN, aO, aP, V, aQ, aR, au, f9, ga, bF, dN, dO, dP, ak, al int32
	var W, X, Y, Z, r, aa, P, ab, Q, R, ac, gb, cw, dQ, dR, dS int32
	var cx, bG, gc, dT, gd, ge, gf, dU, gg, cy, gh, gi, gj, dV, aS, gk int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, gl, gm int32
	var gn, gp, gq, gr, g, gs, gt, gu int32
	h = 0
	dW = m.G1
	if dW == 2 {
		goto j
	}
	ad = l0
	f = l1
	cz = h
	cA = h
	av = h
	aw = h
	ax = h
	am = h
	k = h
	ay = h
	az = h
	aA = h
	ae = h
	s = h
k:
	ef = m.G1
	if ef == 2 {
		goto l
	}
	l = h
m:
	em = m.G1
	if em == 0 {
		goto n
	}
	aU = cz
	c = cA
o:
	eo = m.G1
	if eo == 0 {
		goto p
	}
	bI = aU
q:
	eq = m.G1
	cE = 0
	if base.B2i32(eq == cE)|base.B2i32(l == cE) != 0 {
		goto r
	}
	bP = ad
s:
	e9 = m.G1
	if e9 == 0 {
		aS = bP
		goto c
	}
	cM = bP
	cN = bI
t:
	fa = m.G1
	if fa == 0 {
		goto u
	}
	a4 = cM
	S = cN
v:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	n = aA
x:
	fe = m.G1
	if fe == 0 {
		goto y
	}
	a5 = a4
	a6 = f
	ag = av
	j = aw
	i = ax
	o = ay
	d = az
z:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	p = am
B:
	fl = m.G1
	if fl == 0 {
		goto C
	}
	dh = a5
	di = a6
	bc = S
	bX = ag
	bd = j
	as = i
	aF = p
	aG = o
	be = d
	bf = n
D:
	fw = m.G1
	if fw == 0 {
		goto E
	}
	bg = dh
	bh = di
F:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	U = bX
H:
	fA = m.G1
	if fA == 0 {
		goto I
	}
	bi = bg
	bj = bh
J:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
	bk = bj
L:
	fE = m.G1
	if fE == 0 {
		goto M
	}
	bm = bi
	J = bk
	aH = bc
	K = bd
	L = k
	at = be
	t = bf
	ai = ae
N:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
	u = aF
P:
	fN = m.G1
	if fN == 0 {
		goto Q
	}
	bv = bm
	bw = J
	bx = aH
	by = U
	bz = K
	bA = as
	bB = L
	bC = aG
	bD = ai
	bE = s
R:
	f0 = m.G1
	if bv != 0 {
		goto S
	}
	dL = 1
T:
	if dL != 0 {
		goto U
	}
V:
	f3 = m.G1
	if f3 == 0 {
		goto W
	}
	ct = bv
X:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(l == 7) != 0 {
		goto Y
	}
	cu = ct
Z:
	f8 = m.G1
	if f8 == 0 {
		aS = cu
		goto c
	}
	cv = cu
	O = bw
	aJ = bx
	aK = by
	aL = bz
	aM = bA
	aN = u
	aO = bB
	aP = bC
	V = at
	aQ = t
	aR = bD
	au = bE
e:
	f9 = m.G1
	if f9 == 0 {
		goto aa
	}
	dO = cv
	dP = O
ab:
	ak = dO
	al = dP
	W = aJ
	X = aK
	Y = aL
	Z = aM
	r = aN
	aa = aO
	P = aP
	ab = V
	Q = aQ
	R = aR
	ac = au
b:
	gb = m.G1
	if gb == 0 {
		goto ac
	}
	cx = ak
	bG = al
ad:
	gc = m.G1
	if bG != 0 {
		goto ae
	}
	dT = 1
af:
	if dT != 0 {
		goto ag
	}
ah:
	gf = m.G1
	if gf == 0 {
		goto ai
	}
	cy = cx
aj:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(l == 9) != 0 {
		goto ak
	}
	dV = cy
al:
	aS = dV
c:
	gk = m.G1
	if gk == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 56
	d0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = d1
	f = ee
	cz = d2
	cA = d3
	av = d4
	aw = d5
	ax = d6
	am = d7
	k = d8
	ay = d9
	az = ea
	aA = eb
	ae = ec
	s = ed
	goto k
a:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = I
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = H
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 56
	m.StepsLeft = b
	return 0
l:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	l = el
	goto m
n:
	en = m.G0
	aT = en - 32
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = ad
	aU = f & 1
	c = aT
	goto o
p:
	if aU != 0 {
		cM = ad
		cN = aU
		goto t
	}
	ep = base.B2i32(f == 0)
	if f == 0 {
		bH = ep
		goto f
	}
	cB = f & 2
	if cB != 0 {
		bH = cB
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = base.B2i32(cC&31 == 10)
	if cC&31 == 10 {
		dh = ad
		di = f
		bc = cD
		bX = av
		bd = aw
		as = ax
		aF = am
		aG = ay
		be = az
		bf = aA
		goto D
	}
	bH = cD
f:
	bI = bH
	goto q
r:
	aV = 0
	er = m.G1
	if er == 2 {
		goto an
	}
	aW = ad
	aX = f
	bJ = 124
	cF = aV
	cG = aV
	bK = aV
ao:
	eC = m.G1
	if eC == 2 {
		goto ap
	}
	aY = aV
aq:
	eJ = m.G1
	if eJ == 0 {
		goto ar
	}
	aZ = bJ
	ao = cF
	a0 = cG
as:
	eL = m.G1
	cH = 0
	if base.B2i32(eL == cH)|base.B2i32(aY == cH) != 0 {
		goto at
	}
au:
	eN = m.G1
	if eN == 0 {
		goto av
	}
	a1 = aZ
	aB = a0
	a2 = bK
aw:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(aY == 1) != 0 {
		goto ax
	}
	a3 = a1
ay:
	eT = m.G1
	eU = m.G1
	if eU != 0 {
		goto az
	}
	cJ = base.B2i32(a3 != 10)
aA:
	if cJ != 0 {
		goto aB
	}
	cK = 1
aC:
	if cK != 0 {
		goto aD
	}
aE:
	eY = m.G1
	if eY == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e8 = m.G1
	if e8 == 1 {
		v = ad
		w = f
		x = bI
		y = av
		z = aw
		A = ax
		B = am
		C = k
		D = ay
		E = az
		F = aA
		G = ae
		H = s
		I = 0
		goto a
	}
	bP = cL
	goto s
an:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(an)))
	ex = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(an)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(an)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aW = ew
	aX = eB
	bJ = ex
	cF = ey
	cG = ez
	bK = eA
	goto ao
d:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bO
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = bN
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
	cL = 0
	goto g
ap:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aY = eI
	goto aq
ar:
	eK = m.G0
	af = eK - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bJ
	aZ = af + 8
	ao = af
	a0 = af + 12
	goto as
at:
	m.StepsLeft = b - 1
	Fn5774(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bL = aZ
		bM = a0
		bN = bK
		bO = 0
		goto d
	}
	goto au
av:
	eO = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	a1 = eP
	aB = eO
	a2 = ao + 4
	goto aw
ax:
	m.StepsLeft = b - 1
	eR = Fn8020(m, 3202, a1, aB, a2)
	a = m.M
	b = m.StepsLeft
	cI = 1
	eS = m.G1
	if eS == cI {
		bL = a1
		bM = aB
		bN = a2
		bO = cI
		goto d
	}
	a3 = eR
	goto ay
az:
	cJ = aB
	goto aA
aB:
	cK = eT
	goto aC
aD:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aY == 2) != 0 {
		goto aG
	}
aH:
	eX = m.G1
	if eX == 0 {
		goto aI
	}
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn5775(m, aW, aX)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bL = a3
		bM = aB
		bN = a2
		bO = 2
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = ao + 16
	cL = a3
	goto g
u:
	a4 = c + 20
	S = c + 12
	goto v
w:
	m.StepsLeft = b - 1
	fc = Fn3226(m, a4, S)
	a = m.M
	b = m.StepsLeft
	cO = 1
	fd = m.G1
	if fd == cO {
		v = a4
		w = f
		x = S
		y = av
		z = aw
		A = ax
		B = am
		C = k
		D = ay
		E = az
		F = aA
		G = ae
		H = s
		I = cO
		goto a
	}
	n = fc
	goto x
y:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq
	cQ = -1
	cR = f >> 1
	if cR == cQ {
		aS = cQ
		goto c
	}
	if cP == 0 {
		goto aJ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bQ&16384 == 0 {
		goto aK
	}
	cT = int32(uint32(bQ)>>15) & 511
	cU = aq + 12
aL:
	fh = *(*int32)(unsafe.Add(a, _consts[49]))
	a5 = fh
	a6 = bQ
	ag = aq
	j = cU
	i = cP
	o = cR
	d = cT
	goto z
aJ:
	if n != 0 {
		goto aM
	}
	cS = f
aN:
	aS = cS
	goto c
aM:
	cS = -1
	goto aN
aK:
	ff = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	fg = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	cT = ff
	cU = fg
	goto aL
A:
	m.StepsLeft = b - 1
	fj = Fn3147(m, a5, d, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		v = a5
		w = a6
		x = S
		y = ag
		z = j
		A = i
		B = am
		C = k
		D = o
		E = d
		F = n
		G = ae
		H = s
		I = 2
		goto a
	}
	p = fj
	goto B
C:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if ah&16384 != 0 {
		goto aO
	}
	fm = *(*int32)(unsafe.Add(a, uint32(p+16)))
	q = fm
aP:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o | fn
	fo = base.B2i32(d < 2)
	if d < 2 {
		ak = fo
		al = a6
		W = S
		X = ag
		Y = j
		Z = i
		r = p
		aa = k
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	cV = 0
	cW = base.B2i32(cV <= o)
	if cW == cV {
		goto aQ
	}
	cX = 1
	cY = base.B2i32(i < 2)
	if cY == 0 {
		goto aR
	}
	df = cY
	T = cX
	aC = S
	aD = ag
	aE = k
aS:
	if n != 0 {
		cv = df
		O = T
		aJ = aC
		aK = aD
		aL = j
		aM = i
		aN = p
		aO = aE
		aP = o
		V = d
		aQ = n
		aR = ah
		au = q
		goto e
	}
	fv = base.B2i32(uint32(d) <= uint32(T))
	if uint32(d) <= uint32(T) {
		ak = fv
		al = T
		W = aC
		X = aD
		Y = j
		Z = i
		r = p
		aa = aE
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	bb = (d - T) << 2
	if bb == 0 {
		ak = bb
		al = T
		W = aC
		X = aD
		Y = j
		Z = i
		r = p
		aa = aE
		P = o
		ab = d
		Q = n
		R = ah
		ac = q
		goto b
	}
	dg = q + T<<2
	base.MemoryFill(m, dg, int32(0), bb)
	ak = bb
	al = dg
	W = aC
	X = aD
	Y = j
	Z = i
	r = p
	aa = aE
	P = o
	ab = d
	Q = n
	R = ah
	ac = q
	goto b
aO:
	q = p + 12
	goto aP
aQ:
	cv = cW
	O = 1
	aJ = S
	aK = ag
	aL = j
	aM = i
	aN = p
	aO = k
	aP = o
	V = d
	aQ = n
	aR = ah
	au = q
	goto e
aR:
	cZ = i - 1
	c0 = 3
	a7 = cZ & c0
	if uint32(c0) <= uint32(i-2) {
		goto aT
	}
	c4 = ag
	c5 = k
	c6 = cX
aU:
	c7 = c6 << 2
	bU = c7 + q
	bV = j + c7
	c8 = a7
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fu
	c9 = 4
	da = bU + c9
	bW = c8 - 1
	if bW != 0 {
		bU = da
		bV = bV + c9
		c8 = bW
		goto aV
	}
	db = da
	dc = bW
	dd = c4
	de = c5
aW:
	df = db
	T = i
	aC = dc
	aD = dd
	aE = de
	goto aS
aT:
	c1 = 0
	a8 = c1
	bR = c1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 + q
	bS = 4
	ar = a8 + j
	fp = *(*int32)(unsafe.Add(a, uint32(ar+bS)))
	*(*int32)(unsafe.Add(a, uint32(a9+bS))) = fp
	c2 = 8
	fq = *(*int32)(unsafe.Add(a, uint32(ar+c2)))
	*(*int32)(unsafe.Add(a, uint32(a9+c2))) = fq
	c3 = 12
	fr = *(*int32)(unsafe.Add(a, uint32(ar+c3)))
	*(*int32)(unsafe.Add(a, uint32(a9+c3))) = fr
	bT = 16
	fs = *(*int32)(unsafe.Add(a, uint32(ar+bT)))
	*(*int32)(unsafe.Add(a, uint32(a9+bT))) = fs
	ba = bR + bS
	if cZ&-4 != ba {
		a8 = a8 + bT
		bR = ba
		goto aX
	}
	ft = base.B2i32(a7 == 0)
	if a7 == 0 {
		db = ft
		dc = a7
		dd = ar
		de = ba
		goto aW
	}
	c4 = ar
	c5 = ba
	c6 = bR + 5
	goto aU
E:
	bg = c + 20
	bh = c + 12
	goto F
G:
	m.StepsLeft = b - 1
	fy = Fn3226(m, bg, bh)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		v = bg
		w = bh
		x = bc
		y = bX
		z = bd
		A = as
		B = aF
		C = k
		D = aG
		E = be
		F = bf
		G = ae
		H = s
		I = 3
		goto a
	}
	U = fy
	goto H
I:
	bi = c + 16
	bj = c + 28
	goto J
K:
	m.StepsLeft = b - 1
	fC = Fn3226(m, bi, bj)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		v = bi
		w = bj
		x = bc
		y = U
		z = bd
		A = as
		B = aF
		C = k
		D = aG
		E = be
		F = bf
		G = ae
		H = s
		I = 4
		goto a
	}
	bk = fC
	goto L
M:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bZ <= bY {
		goto aY
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dj
	bl = dk
	b0 = bk
	b1 = bZ
	b2 = bY
	dl = U
aZ:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if fF&64 != 0 {
		goto a0
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	dm = fG
a1:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+1)))
	if fH&64 != 0 {
		goto a2
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b3+16)))
	dn = fI
a3:
	if b0 != 0 {
		goto a4
	}
	do = b1
a5:
	fJ = *(*int32)(unsafe.Add(a, _consts[49]))
	bm = fJ
	J = b0
	aH = b1
	K = b2
	L = dn
	at = dl
	t = do
	ai = dm
	goto N
aY:
	bl = dj
	b0 = U
	b1 = bY
	b2 = bZ
	dl = bk
	goto aZ
a0:
	dm = bl + 12
	goto a1
a2:
	dn = b3 + 12
	goto a3
a4:
	do = b2
	goto a5
O:
	m.StepsLeft = b - 1
	fL = Fn3147(m, bm, t, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		v = bm
		w = J
		x = aH
		y = U
		z = K
		A = as
		B = aF
		C = L
		D = aG
		E = at
		F = t
		G = ai
		H = s
		I = 5
		goto a
	}
	u = fL
	goto P
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if dp&16384 != 0 {
		goto a6
	}
	fO = *(*int32)(unsafe.Add(a, uint32(u+16)))
	aj = fO
a7:
	if K <= 0 {
		goto a8
	}
	dq = 0
	if K != 1 {
		goto a9
	}
	ds = aH
	dt = U
	b9 = dq
	du = s
ba:
	ca = b9 << 2
	fT = *(*int32)(unsafe.Add(a, uint32(ca+ai)))
	fU = *(*int32)(unsafe.Add(a, uint32(ca+L)))
	*(*int32)(unsafe.Add(a, uint32(aj+ca))) = fT | fU
	cb = ds
	br = dt
	N = K
	cc = b9
	cd = du
h:
	if t <= N {
		cm = cb
		cn = br
		co = cc
		cp = L
		cq = aj
		cr = ai
		goto i
	}
	bs = (t - N) & 3
	if bs != 0 {
		goto bb
	}
	dA = bs
	dB = br
	bt = N
	dC = ai
bc:
	if 4294967292 < uint32(N-t) {
		cm = dA
		cn = dB
		co = bt
		cp = L
		cq = aj
		cr = dC
		goto i
	}
	ch = bt << 2
	dD = t - bt
	ci = L
	cj = aj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = ch + cj
	aI = ch + ci
	fW = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = fW | J
	ck = 4
	fX = *(*int32)(unsafe.Add(a, uint32(aI+ck)))
	*(*int32)(unsafe.Add(a, uint32(bu+ck))) = fX | J
	dE = 8
	fY = *(*int32)(unsafe.Add(a, uint32(aI+dE)))
	dF = fY | J
	*(*int32)(unsafe.Add(a, uint32(bu+dE))) = dF
	dG = 12
	fZ = *(*int32)(unsafe.Add(a, uint32(aI+dG)))
	*(*int32)(unsafe.Add(a, uint32(bu+dG))) = fZ | J
	dH = 16
	dI = ci + dH
	dJ = cj + dH
	cl = dD - ck
	if cl != 0 {
		dD = cl
		ci = dI
		cj = dJ
		goto bd
	}
	cm = ch
	cn = aI
	co = cl
	cp = dI
	cq = dJ
	cr = dF
i:
	cs = J | at
	if cs != 0 {
		goto be
	}
	dK = 8192
bf:
	*(*int32)(unsafe.Add(a, uint32(u))) = dp&-8193 | dK
	bv = base.B2i32(cs == 0)
	bw = cs
	bx = cm
	by = cn
	bz = N
	bA = co
	bB = cp
	bC = cq
	bD = cr
	bE = cd
	goto R
a6:
	aj = u + 12
	goto a7
a8:
	cb = aH
	br = U
	N = 0
	cc = as
	cd = s
	goto h
a9:
	b4 = K & 2147483646
	bn = aj
	bo = ai
	bp = L
	dr = dq
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bp)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = fP | fQ
	b5 = 4
	fR = *(*int32)(unsafe.Add(a, uint32(bp+b5)))
	fS = *(*int32)(unsafe.Add(a, uint32(bo+b5)))
	*(*int32)(unsafe.Add(a, uint32(bn+b5))) = fR | fS
	b6 = 8
	b7 = bp + b6
	b8 = bo + b6
	bq = dr + 2
	if b4 != bq {
		bn = bn + b6
		bo = b8
		bp = b7
		dr = bq
		goto bg
	}
	if K&1 == 0 {
		cb = b8
		br = b7
		N = K
		cc = bq
		cd = b4
		goto h
	}
	ds = b8
	dt = b7
	b9 = bq
	du = b4
	goto ba
bb:
	dv = N << 2
	ce = L + dv
	dw = bs
	cf = dv + aj
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ce)))
	dx = fV | J
	*(*int32)(unsafe.Add(a, uint32(cf))) = dx
	dy = 4
	dz = cf + dy
	cg = dw - 1
	if cg != 0 {
		ce = ce + dy
		dw = cg
		cf = dz
		goto bh
	}
	dA = cg
	dB = dz
	bt = bs + N
	dC = dx
	goto bc
be:
	dK = 0
	goto bf
S:
	dL = f0
	goto T
U:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(l == 6) != 0 {
		goto bi
	}
bj:
	goto V
bi:
	m.StepsLeft = b - 1
	Fn3160(m, u)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		v = bv
		w = bw
		x = bx
		y = by
		z = bz
		A = bA
		B = u
		C = bB
		D = bC
		E = at
		F = t
		G = bD
		H = bE
		I = 6
		goto a
	}
	goto bj
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 20
	dM = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dM
	f4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	ct = f4
	goto X
Y:
	m.StepsLeft = b - 1
	f6 = Fn3162(m, u)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		v = ct
		w = bw
		x = bx
		y = by
		z = bz
		A = bA
		B = u
		C = bB
		D = bC
		E = at
		F = t
		G = bD
		H = bE
		I = 7
		goto a
	}
	cu = f6
	goto Z
aa:
	ga = base.B2i32(uint32(V) <= uint32(O))
	if uint32(V) <= uint32(O) {
		ak = ga
		al = O
		W = aJ
		X = aK
		Y = aL
		Z = aM
		r = aN
		aa = aO
		P = aP
		ab = V
		Q = aQ
		R = aR
		ac = au
		goto b
	}
	bF = (V - O) << 2
	if bF == 0 {
		ak = bF
		al = O
		W = aJ
		X = aK
		Y = aL
		Z = aM
		r = aN
		aa = aO
		P = aP
		ab = V
		Q = aQ
		R = aR
		ac = au
		goto b
	}
	dN = au + O<<2
	base.MemoryFill(m, dN, int32(255), bF)
	dO = bF
	dP = dN
	goto ab
ac:
	cw = 0
	dQ = base.B2i32(Q == cw) & base.B2i32(cw <= P)
	if dQ != 0 {
		goto bk
	}
	dR = cw
bl:
	dS = R&-8193 | dR
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	cx = dS
	bG = dQ
	goto ad
bk:
	dR = 8192
	goto bl
ae:
	dT = gc
	goto af
ag:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(l == 8) != 0 {
		goto bm
	}
bn:
	goto ah
bm:
	m.StepsLeft = b - 1
	Fn3160(m, r)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		v = cx
		w = bG
		x = W
		y = X
		z = Y
		A = Z
		B = r
		C = aa
		D = P
		E = ab
		F = Q
		G = R
		H = ac
		I = 8
		goto a
	}
	goto bn
ai:
	dU = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dU
	gg = *(*int32)(unsafe.Add(a, uint32(dU)))
	cy = gg
	goto aj
ak:
	m.StepsLeft = b - 1
	gi = Fn3162(m, r)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		v = cy
		w = bG
		x = W
		y = X
		z = Y
		A = Z
		B = r
		C = aa
		D = P
		E = ab
		F = Q
		G = R
		H = ac
		I = 9
		goto a
	}
	dV = gi
	goto al
am:
	m.G0 = c + 32
	m.StepsLeft = b
	return aS
}
func Fn3228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, da, db, dc, dd, de, d, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, R, e, bO, bP, Z, N, S, aa, ab, ac, ad, H, dr int32
	var ds, dt, du, dv, dw, dx, h, dy, dz, ao, ap, c, dA, dB, bQ, bR int32
	var bS, a2, a3, dC, bT, aq, dD, dE, dF, dG, dH, T, dI, dJ, dK, dL int32
	var dM, dN, ar, as, a4, bU, bV, a5, dO, dP, dQ, dR, dS, dT, dU, at int32
	var dV, dW, O, au, U, av, dX, bW, dY, dZ, d0, d1, aw, ae, ax, d2 int32
	var d3, bX, d4, ay, d5, d6, bY, bZ, d7, d8, d9, ea, a6, a7, a8, a9 int32
	var eb, ec, ed, ee, ef, eg, V, eh, ei, ej, b0, ek, ba, el, W, b1 int32
	var em, az, aA, en, eo, b2, ep, I, eq, er, af, b3, b4, es, et, b5 int32
	var b6, eu, aB, aC, bb, i, y, J, ev, ew, ex, j, ey, z, b7, ez int32
	var X, eA, b8, b9, ca, cb, cc, cd, aD, bc, aE, bd, aF, eB, ce, eC int32
	var cf, be, eD, bf, eE, cg, ch, ci, cj, bg, bh, ck, eF, cl, cm, cn int32
	var co, cp, A, cq, cr, B, bi, bj, cs, ct, bk, k, cu, cv, cw, cx int32
	var bl, eG, cy, cz, bm, ag, aG, aH, aI, aJ, eH, cA, eI, eJ, eK, cB int32
	var eL, bn, eM, eN, eO, bo, eP, cC, cD, aK, aL, aM, ah, aN, bp, aO int32
	var P, aP, eQ, aQ, aR, eR, eS, eT, K, eU, aS, aT, eV, eW, eX, Q int32
	var eY, cE, aU, bq, cF, aV, cG, cH, cI, eZ, e0, cJ, br, e1, e2, cK int32
	var e3, ai, L, aj, C, D, E, Y, e4, e5, e6, F, e7, cL, e8, ak int32
	var cM, bs, aW, aX, aY, cN, e9, fa, bt, fb, fc, bu, cO, bv, bw, cP int32
	var cQ, cR, aZ, fd, fe, a0, a1, G, bx, by, cS, bz, bA, cT, ff, cU int32
	var cV, cW, cX, cY, cZ, bB, c0, bC, bD, c1, al, am, fg, bE, fh, c2 int32
	var fi, c3, fj, c4, c5, c6, bF, bG, bH, fk, c7, bI, an, bJ, bK, bL int32
	var bM, fl, c8, fm, fn, fo, fp, fq, fr, c9, bN, fs, l, n, o, p int32
	var q, r, s, t, u, v, w, x, ft, fu, fv, fw, fx, fy, f, fz int32
	var fA, fB int32
	g = 0
	da = m.G1
	if da == 2 {
		goto i
	}
	R = l0
	e = l1
	bO = g
	bP = g
	Z = g
	N = g
	S = g
	aa = g
	ab = g
	ac = g
	ad = g
	H = g
j:
	dr = m.G1
	if dr == 2 {
		goto k
	}
	h = g
l:
	dy = m.G1
	if dy == 0 {
		goto m
	}
	ap = bO
	c = bP
n:
	dA = m.G1
	if dA == 0 {
		goto o
	}
	a3 = ap
p:
	dC = m.G1
	bT = 0
	if base.B2i32(dC == bT)|base.B2i32(h == bT) != 0 {
		goto q
	}
	ba = e
r:
	el = m.G1
	if el == 0 {
		bN = ba
		goto c
	}
	W = ba
	b1 = a3
s:
	em = m.G1
	if em == 0 {
		goto t
	}
	az = R
	aA = b1
u:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	I = ac
w:
	eq = m.G1
	if eq == 0 {
		goto x
	}
	aB = az
	aC = aA
	bb = Z
	i = aa
	y = ab
	J = ad
y:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	j = S
A:
	ey = m.G1
	if ey == 0 {
		goto B
	}
	bm = aB
	ag = W
	aG = aC
	aH = bb
	aI = N
	aJ = H
C:
	eH = m.G1
	if ag != 0 {
		goto D
	}
	cA = 1
E:
	if cA != 0 {
		goto F
	}
G:
	eK = m.G1
	if eK == 0 {
		goto H
	}
	bn = bm
I:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	bo = ag
K:
	eP = m.G1
	if eP == 0 {
		bN = bo
		goto c
	}
	cC = bn
	cD = bo
	aK = aG
	aL = aH
	aM = aI
	ah = j
	aN = i
	bp = y
	aO = I
	P = J
	aP = aJ
L:
	eQ = m.G1
	if eQ == 0 {
		goto M
	}
	aQ = cC
	aR = cD
N:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	K = bp
P:
	eU = m.G1
	if eU == 0 {
		goto Q
	}
	aS = aQ
	aT = aR
R:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	Q = aO
T:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	ai = aS
	L = aT
	aj = aK
	C = aL
	D = aM
	E = aN
	Y = aP
V:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
	F = ah
X:
	e7 = m.G1
	if e7 == 0 {
		goto Y
	}
	bI = ai
	an = L
	bJ = aj
	bK = C
	bL = D
	bM = P
Z:
	fl = m.G1
	if an != 0 {
		goto aa
	}
	c8 = 1
ab:
	if c8 != 0 {
		goto ac
	}
ad:
	fo = m.G1
	if fo == 0 {
		goto ae
	}
af:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 9) != 0 {
		goto ag
	}
	c9 = an
ah:
	bN = c9
c:
	fs = m.G1
	if fs == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 48
	de = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	di = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	do = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = df
	e = dq
	bO = dg
	bP = dh
	Z = di
	N = dj
	S = dk
	aa = dl
	ab = dm
	ac = do
	ad = dn
	H = dp
	goto j
a:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = x
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = w
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 48
	m.StepsLeft = b
	return 0
k:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	h = dx
	goto l
m:
	dz = m.G0
	ao = dz - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = R
	ap = e & 1
	c = ao
	goto n
o:
	if ap != 0 {
		W = e
		b1 = ap
		goto s
	}
	dB = base.B2i32(e == 0)
	if e == 0 {
		a2 = dB
		goto d
	}
	bQ = e & 2
	if bQ != 0 {
		a2 = bQ
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = base.B2i32(bR&31 == 10)
	if bR&31 == 10 {
		cC = R
		cD = e
		aK = bS
		aL = Z
		aM = N
		ah = S
		aN = aa
		bp = ab
		aO = ac
		P = ad
		aP = H
		goto L
	}
	a2 = bS
d:
	a3 = a2
	goto p
q:
	aq = 0
	dD = m.G1
	if dD == 2 {
		goto aj
	}
	ar = R
	as = e
	a4 = 94
	bU = aq
	bV = aq
	a5 = aq
ak:
	dO = m.G1
	if dO == 2 {
		goto al
	}
	at = aq
am:
	dV = m.G1
	if dV == 0 {
		goto an
	}
	au = a4
	U = bU
	av = bV
ao:
	dX = m.G1
	bW = 0
	if base.B2i32(dX == bW)|base.B2i32(at == bW) != 0 {
		goto ap
	}
aq:
	dZ = m.G1
	if dZ == 0 {
		goto ar
	}
	aw = au
	ae = av
	ax = a5
as:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(at == 1) != 0 {
		goto at
	}
	ay = aw
au:
	d5 = m.G1
	d6 = m.G1
	if d6 != 0 {
		goto av
	}
	bY = base.B2i32(ay != 10)
aw:
	if bY != 0 {
		goto ax
	}
	bZ = 1
ay:
	if bZ != 0 {
		goto az
	}
aA:
	ea = m.G1
	if ea == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ek = m.G1
	if ek == 1 {
		l = R
		n = e
		o = a3
		p = Z
		q = N
		r = S
		s = aa
		t = ab
		u = ac
		v = ad
		w = H
		x = 0
		goto a
	}
	ba = b0
	goto r
aj:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 24
	dH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(T)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ar = dI
	as = dN
	a4 = dJ
	bU = dK
	bV = dL
	a5 = dM
	goto ak
b:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = a9
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = a8
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 24
	b0 = 0
	goto e
al:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	at = dU
	goto am
an:
	dW = m.G0
	O = dW - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a4
	au = O + 8
	U = O
	av = O + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5774(m, au, av)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		a6 = au
		a7 = av
		a8 = a5
		a9 = 0
		goto b
	}
	goto aq
ar:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aw = d1
	ae = d0
	ax = U + 4
	goto as
at:
	m.StepsLeft = b - 1
	d3 = Fn8020(m, 3202, aw, ae, ax)
	a = m.M
	b = m.StepsLeft
	bX = 1
	d4 = m.G1
	if d4 == bX {
		a6 = aw
		a7 = ae
		a8 = ax
		a9 = bX
		goto b
	}
	ay = d3
	goto au
av:
	bY = ae
	goto aw
ax:
	bZ = d5
	goto ay
az:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(at == 2) != 0 {
		goto aC
	}
aD:
	d9 = m.G1
	if d9 == 0 {
		goto aE
	}
	goto aA
aC:
	m.StepsLeft = b - 1
	Fn5775(m, ar, as)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		a6 = ay
		a7 = ae
		a8 = ax
		a9 = 2
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.G0 = U + 16
	b0 = ay
	goto e
t:
	az = c + 20
	aA = c + 12
	goto u
v:
	m.StepsLeft = b - 1
	eo = Fn3226(m, az, aA)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	ep = m.G1
	if ep == b2 {
		l = az
		n = W
		o = aA
		p = Z
		q = N
		r = S
		s = aa
		t = ab
		u = ac
		v = ad
		w = H
		x = b2
		goto a
	}
	I = eo
	goto w
x:
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	b4 = b3 & 16384
	if b4 == 0 {
		goto aF
	}
	b5 = af + 12
	b6 = int32(uint32(b3)>>15) & 511
aG:
	eu = *(*int32)(unsafe.Add(a, _consts[49]))
	aB = W >> 1
	aC = eu
	bb = b4
	i = b6
	y = er
	J = b5
	goto y
aF:
	es = *(*int32)(unsafe.Add(a, uint32(af+16)))
	et = *(*int32)(unsafe.Add(a, uint32(af+12)))
	b5 = es
	b6 = et
	goto aG
z:
	m.StepsLeft = b - 1
	ew = Fn3147(m, aC, i, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		l = aB
		n = W
		o = aC
		p = bb
		q = N
		r = S
		s = i
		t = y
		u = I
		v = J
		w = H
		x = 2
		goto a
	}
	j = ew
	goto A
B:
	z = W >> 31
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7&16384 != 0 {
		goto aH
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j+16)))
	X = ez
aI:
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eA ^ aB
	if 2 <= y {
		goto aJ
	}
	A = 1
	cq = N
	cr = H
aK:
	if i <= A {
		bl = A
		goto f
	}
	B = z ^ I
	bi = (i - A) & 7
	if bi != 0 {
		goto aL
	}
	bk = A
aM:
	if 4294967288 < uint32(A-i) {
		bl = A
		goto f
	}
	k = X + bk<<2
	cu = i - bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k+28))) = B
	*(*int32)(unsafe.Add(a, uint32(k+24))) = B
	*(*int32)(unsafe.Add(a, uint32(k+20))) = B
	*(*int32)(unsafe.Add(a, uint32(k+16))) = B
	*(*int32)(unsafe.Add(a, uint32(k+12))) = B
	cv = 8
	*(*int32)(unsafe.Add(a, uint32(k+cv))) = B
	cw = k + 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = B
	cx = cu - cv
	if cx != 0 {
		k = k + 32
		cu = cx
		goto aN
	}
	bl = cw
f:
	eG = base.B2i32(z == I)
	if z == I {
		goto aO
	}
	cy = 0
aP:
	cz = b7&-8193 | cy
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	bm = cz
	ag = eG
	aG = z
	aH = bl
	aI = cq
	aJ = cr
	goto C
aH:
	X = j + 12
	goto aI
aJ:
	b8 = 1
	b9 = y - b8
	ca = 3
	cb = b9 & ca
	if uint32(ca) <= uint32(y-2) {
		goto aQ
	}
	ch = H
	ci = b8
aR:
	cj = ci << 2
	bg = cj + X
	bh = J + cj
	ck = cb
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bh)))
	cl = eF ^ z
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl
	cm = 4
	cn = ck - 1
	if cn != 0 {
		bg = bg + cm
		bh = bh + cm
		ck = cn
		goto aS
	}
	co = cl
	cp = ch
aT:
	A = y
	cq = co
	cr = cp
	goto aK
aQ:
	cc = b9 & -4
	cd = 0
	aD = cd
	bc = cd
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = aD + X
	bd = 4
	aF = aD + J
	eB = *(*int32)(unsafe.Add(a, uint32(aF+bd)))
	*(*int32)(unsafe.Add(a, uint32(aE+bd))) = eB ^ z
	ce = 8
	eC = *(*int32)(unsafe.Add(a, uint32(aF+ce)))
	*(*int32)(unsafe.Add(a, uint32(aE+ce))) = eC ^ z
	cf = 12
	be = aE + cf
	eD = *(*int32)(unsafe.Add(a, uint32(aF+cf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = eD ^ z
	bf = 16
	eE = *(*int32)(unsafe.Add(a, uint32(aF+bf)))
	*(*int32)(unsafe.Add(a, uint32(aE+bf))) = eE ^ z
	cg = bc + bd
	if cg != cc {
		aD = aD + bf
		bc = cg
		goto aU
	}
	if cb == 0 {
		co = cc
		cp = be
		goto aT
	}
	ch = be
	ci = bc + 5
	goto aR
aL:
	bj = X + A<<2
	cs = bi
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	ct = cs - 1
	if ct != 0 {
		bj = bj + 4
		cs = ct
		goto aV
	}
	bk = A + bi
	goto aM
aO:
	cy = 8192
	goto aP
D:
	cA = eH
	goto E
F:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(h == 3) != 0 {
		goto aW
	}
aX:
	goto G
aW:
	m.StepsLeft = b - 1
	Fn3160(m, j)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		l = bm
		n = ag
		o = aG
		p = aH
		q = aI
		r = j
		s = i
		t = y
		u = I
		v = J
		w = aJ
		x = 3
		goto a
	}
	goto aX
H:
	cB = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cB
	eL = *(*int32)(unsafe.Add(a, uint32(cB)))
	bn = eL
	goto I
J:
	m.StepsLeft = b - 1
	eN = Fn3162(m, j)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		l = bn
		n = ag
		o = aG
		p = aH
		q = aI
		r = j
		s = i
		t = y
		u = I
		v = J
		w = aJ
		x = 4
		goto a
	}
	bo = eN
	goto K
M:
	aQ = c + 20
	aR = c + 12
	goto N
O:
	m.StepsLeft = b - 1
	eS = Fn3226(m, aQ, aR)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		l = aQ
		n = aR
		o = aK
		p = aL
		q = aM
		r = ah
		s = aN
		t = bp
		u = aO
		v = P
		w = aP
		x = 5
		goto a
	}
	K = eS
	goto P
Q:
	aS = c + 16
	aT = c + 28
	goto R
S:
	m.StepsLeft = b - 1
	eW = Fn3226(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		l = aS
		n = aT
		o = aK
		p = aL
		q = aM
		r = ah
		s = aN
		t = K
		u = aO
		v = P
		w = aP
		x = 6
		goto a
	}
	Q = eW
	goto T
U:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aU <= bq {
		goto aY
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cE
	aV = cF
	cG = bq
	cH = aU
	cI = Q
aZ:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if eZ&64 != 0 {
		goto a0
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	cJ = e0
a1:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	if e1&64 != 0 {
		goto a2
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(br+16)))
	cK = e2
a3:
	e3 = *(*int32)(unsafe.Add(a, _consts[49]))
	ai = e3
	L = cI
	aj = aU
	C = cK
	D = cG
	E = cH
	Y = cJ
	goto V
aY:
	aV = cE
	cG = aU
	cH = bq
	cI = K
	goto aZ
a0:
	cJ = aV + 12
	goto a1
a2:
	cK = br + 12
	goto a3
W:
	m.StepsLeft = b - 1
	e5 = Fn3147(m, ai, E, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		l = ai
		n = L
		o = aj
		p = C
		q = D
		r = ah
		s = E
		t = K
		u = Q
		v = P
		w = Y
		x = 7
		goto a
	}
	F = e5
	goto X
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if cL&16384 != 0 {
		goto a4
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	ak = e8
a5:
	if D <= 0 {
		goto a6
	}
	cM = 0
	if D != 1 {
		goto a7
	}
	cP = aj
	cQ = cM
	cR = P
a8:
	aZ = cQ << 2
	fd = *(*int32)(unsafe.Add(a, uint32(aZ+Y)))
	fe = *(*int32)(unsafe.Add(a, uint32(aZ+C)))
	*(*int32)(unsafe.Add(a, uint32(ak+aZ))) = fd ^ fe
	a0 = aZ
	a1 = cP
	G = D
	bx = cR
g:
	if E <= G {
		bF = a0
		bG = a1
		bH = C
		goto h
	}
	by = (E - G) & 3
	if by != 0 {
		goto a9
	}
	cY = a0
	cZ = a1
	bB = G
ba:
	if 4294967292 < uint32(G-E) {
		bF = cY
		bG = cZ
		bH = C
		goto h
	}
	c0 = bB << 2
	bC = ak
	bD = C
	c1 = E - bB
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = bC + c0
	am = c0 + bD
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fg ^ L
	bE = 4
	fh = *(*int32)(unsafe.Add(a, uint32(am+bE)))
	*(*int32)(unsafe.Add(a, uint32(al+bE))) = fh ^ L
	c2 = 8
	fi = *(*int32)(unsafe.Add(a, uint32(am+c2)))
	*(*int32)(unsafe.Add(a, uint32(al+c2))) = fi ^ L
	c3 = 12
	fj = *(*int32)(unsafe.Add(a, uint32(am+c3)))
	*(*int32)(unsafe.Add(a, uint32(al+c3))) = fj ^ L
	c4 = 16
	c5 = bD + c4
	c6 = c1 - bE
	if c6 != 0 {
		bC = bC + c4
		bD = c5
		c1 = c6
		goto bb
	}
	bF = al
	bG = am
	bH = c5
h:
	fk = base.B2i32(K == Q)
	if K == Q {
		goto bc
	}
	c7 = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(F))) = cL&-8193 | c7
	bI = bF
	an = fk
	bJ = bG
	bK = bH
	bL = G
	bM = bx
	goto Z
a4:
	ak = F + 12
	goto a5
a6:
	a0 = ai
	a1 = aj
	G = 0
	bx = P
	goto g
a7:
	bs = D & 2147483646
	aW = ak
	aX = C
	aY = Y
	cN = cM
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = e9 ^ fa
	bt = 4
	fb = *(*int32)(unsafe.Add(a, uint32(aX+bt)))
	fc = *(*int32)(unsafe.Add(a, uint32(aY+bt)))
	*(*int32)(unsafe.Add(a, uint32(aW+bt))) = fb ^ fc
	bu = 8
	cO = aW + bu
	bv = aX + bu
	bw = cN + 2
	if bs != bw {
		aW = cO
		aX = bv
		aY = aY + bu
		cN = bw
		goto be
	}
	if D&1 == 0 {
		a0 = cO
		a1 = bv
		G = D
		bx = bs
		goto g
	}
	cP = bv
	cQ = bw
	cR = bs
	goto a8
a9:
	cS = G << 2
	bz = C + cS
	bA = ak + cS
	cT = by
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ff ^ L
	cU = 4
	cV = bz + cU
	cW = bA + cU
	cX = cT - 1
	if cX != 0 {
		bz = cV
		bA = cW
		cT = cX
		goto bf
	}
	cY = cV
	cZ = cW
	bB = by + G
	goto ba
bc:
	c7 = 8192
	goto bd
aa:
	c8 = fl
	goto ab
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 8) != 0 {
		goto bg
	}
bh:
	goto ad
bg:
	m.StepsLeft = b - 1
	Fn3160(m, F)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		l = bI
		n = an
		o = bJ
		p = bK
		q = bL
		r = F
		s = E
		t = K
		u = Q
		v = bM
		w = Y
		x = 8
		goto a
	}
	goto bh
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	goto af
ag:
	m.StepsLeft = b - 1
	fq = Fn3162(m, F)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		l = bI
		n = an
		o = bJ
		p = bK
		q = bL
		r = F
		s = E
		t = K
		u = Q
		v = bM
		w = Y
		x = 9
		goto a
	}
	c9 = fq
	goto ah
ai:
	m.G0 = c + 32
	m.StepsLeft = b
	return bN
}
func Fn3561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, fQ, fR, fS, fT, fU, D, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, g, ar, h, di, bY, dj, i, aB, f, c, d, f6, f7, f8 int32
	var f9, ga, gb, gc, j, gd, ge, bZ, dk, gf, b0, dl, gg, gh, a0, e int32
	var gi, a1, dm, gj, aC, dn, do, dp, b1, aD, dq, dr, ds, dt, b2, b3 int32
	var b4, gk, du, dv, gl, gm, aE, dw, dx, gn, dy, gp, gq, b5, gr, a2 int32
	var aF, dz, dA, dB, dC, dD, Z, as, x, w, gs, gt, dE, b6, dF, gu int32
	var gv, gw, a3, gx, gy, dG, gz, aa, gA, dH, dI, dJ, b7, dK, gB, gC int32
	var b8, b9, ca, dL, gD, gE, dM, cb, dN, gF, gG, a4, gH, dO, gI, aG int32
	var gJ, gK, gL, gM, gN, aH, gO, gP, gQ, gR, gS, aI, at, dP, dQ, cc int32
	var gT, gU, gV, gW, gX, gY, gZ, a5, g0, g1, dR, g2, g3, cd, ab, g4 int32
	var a6, g5, dS, g6, g7, a7, g8, g9, a8, ha, hb, dT, hc, ce, hd, he int32
	var hf, cf, cg, ch, hg, dU, hh, hi, hj, ci, cj, ck, cl, cm, hk, hl int32
	var hm, hn, ho, hp, aJ, hq, hr, hs, ht, hu, a9, hv, hw, hx, ai, hy int32
	var hz, dV, cn, dW, hA, dX, dY, co, cp, ba, hB, dZ, d0, y, hC, cq int32
	var hD, d1, d2, hE, bb, hF, d3, d4, hG, hH, bc, bd, hI, d5, hJ, hK int32
	var hL, hM, hN, cr, hO, hP, hQ, aK, cs, d6, hR, hS, hT, hU, hV, hW int32
	var hX, d7, hY, aL, hZ, d8, d9, h0, h1, be, h2, ea, h3, h4, bf, h5 int32
	var h6, h7, h8, h9, ia, ct, ib, ic, id, cu, ie, aM, ig, eb, ih, ec int32
	var cv, ii, aN, bg, ed, ee, ef, ij, eg, eh, ik, ei, ej, ek, k, cw int32
	var z, A, E, F, il, im, in, G, io, bh, ip, iq, el, em, ir, is int32
	var bi, it, en, iu, iv, iw, ix, iy, cx, iz, iA, iB, aO, cy, eo, iC int32
	var iD, iE, iF, iG, iH, iI, ep, iJ, aP, iK, eq, er, iL, iM, bj, iN int32
	var es, iO, iP, bk, iQ, iR, iS, iT, iU, iV, cz, iW, iX, iY, cA, iZ int32
	var bl, i0, et, cB, i1, bm, i2, i3, i4, i5, i6, aQ, i7, i8, i9, ja int32
	var jb, cC, cD, bn, eu, ev, jc, jd, je, jf, jg, jh, ji, ew, jj, jk int32
	var cE, ex, cF, cG, jl, ey, jm, jn, ez, jo, jp, jq, jr, js, jt, ju int32
	var aR, jv, jw, jx, eA, jy, bo, jz, jA, eB, eC, J, ac, aj, bp, eD int32
	var B, eE, ak, jB, eF, cH, au, jC, eG, jD, jE, eH, eI, eJ, eK, bq int32
	var cI, cJ, jF, jG, jH, jI, jJ, jK, eL, jL, jM, br, cK, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, eM, jV, jW, eN, jX, jY, jZ, j0, j1, j2, j3 int32
	var eO, j4, j5, j6, eP, j7, cL, j8, K, al, bs, cM, j9, eQ, bt, av int32
	var ka, bu, bv, bw, kb, cN, kc, kd, ke, kf, kg, cO, kh, ki, kj, aS int32
	var eR, eS, kk, kl, km, kn, ko, kp, kq, eT, kr, eU, ks, bx, by, kt int32
	var eV, cP, ku, kv, am, kw, cQ, eW, kx, eX, eY, ky, kz, kA, kB, kC int32
	var kD, cR, kE, kF, kG, eZ, kH, cS, kI, T, aT, kJ, kK, e0, e1, e2 int32
	var e3, bz, cT, cU, kL, kM, kN, e4, cV, cW, cX, cY, kO, an, aw, ax int32
	var U, kP, kQ, e5, bA, kR, kS, kT, kU, kV, kW, e6, kX, kY, bB, cZ int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, e7, k7, k8, e8, k9, la, lb, lc int32
	var ld, le, lf, e9, lg, lh, li, fa, lj, fb, ad, ae, af, V, ag, ah int32
	var W, X, lk, fc, aU, bC, ay, fd, bD, aV, ll, fe, lm, ln, ff, lo int32
	var aW, bE, bF, lp, lq, lr, ls, lt, lu, bG, lv, lw, lx, ly, bH, c0 int32
	var c1, c2, lz, lA, lB, lC, lD, lE, lF, lG, fg, fh, lH, lI, fi, lJ int32
	var lK, lL, lM, lN, lO, lP, bI, lQ, lR, lS, fj, lT, c3, lU, aX, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, lV, fk, lW, lX, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, lY, fu, C, Y, H, L, N, O, P, Q, R, lZ int32
	var l3, bR, l4, fv, fw, l5, l6, l7, l8, l9, bS, ma, mb, mc, md, c4 int32
	var c5, c6, c7, me, mf, mg, mh, mi, mj, mk, ml, fx, fy, mm, mn, ao int32
	var mo, mp, mq, mr, ms, mt, mu, mv, bT, mw, mx, my, fz, mz, bU, mA int32
	var bV, mB, mC, mD, mE, mF, az, mG, mH, mI, mJ, mK, mL, c8, bW, c9 int32
	var aY, da, fA, mM, mN, mO, mP, mQ, mR, mS, db, mT, mU, ap, dc, bX int32
	var dd, aZ, mV, fB, de, mW, fC, fD, mX, mY, df, mZ, fE, dg, dh, m0 int32
	var m1, fF, m2, fG, m3, fH, fI, fJ, fK, m4, m5, m6, m7, m8, m9, aA int32
	var na, nb, nc, fL, nd, fM, ne, fN, fO, fP, aq, nf, l, n, o, p int32
	var q, r, s, t, u, v, ng, nh, ni, nj, nk, nl, I, nm, nn, no int32
	_ = hh
	S = 0
	fQ = m.G1
	if fQ == 2 {
		goto y
	}
	g = l0
	ar = l1
	h = l2
	di = S
	bY = S
	dj = S
	i = S
	aB = S
	f = S
	c = S
	d = S
z:
	f6 = m.G1
	if f6 == 2 {
		goto A
	}
	j = S
B:
	gd = m.G1
	if gd == 0 {
		goto C
	}
	a0 = di
	e = dj
D:
	gi = m.G1
	if gi == 0 {
		goto E
	}
	b2 = ar
	b3 = a0
	b4 = bY
F:
	gk = m.G1
	du = 0
	if base.B2i32(gk == du)|base.B2i32(j == du) != 0 {
		goto G
	}
H:
	gm = m.G1
	if gm == 0 {
		goto I
	}
	aE = b2
	dw = b3
	dx = b4
J:
	gn = m.G1
	if gn == 0 {
		goto K
	}
	dA = aE
	dB = dw
	dC = dx
	dD = aB
L:
	Z = dA
	as = dB
	x = dC
	w = dD
M:
	gs = m.G1
	if gs == 0 {
		goto N
	}
	a3 = g
O:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(j == 1) != 0 {
		goto P
	}
	aa = a3
Q:
	gA = m.G1
	if gA == 0 {
		goto R
	}
	dL = aa
S:
	gD = m.G1
	if gD == 0 {
		goto T
	}
	a4 = dL
U:
	gH = m.G1
	if a4 != 0 {
		goto V
	}
	dO = 1
W:
	if dO != 0 {
		goto X
	}
Y:
	hu = m.G1
	if hu != 0 {
		goto Z
	}
	a9 = e + 4
aa:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(j == 3) != 0 {
		goto ab
	}
	ai = a9
ac:
	hy = m.G1
	if hy == 0 {
		goto ad
	}
	dX = Z
	dY = as
ae:
	co = ai
	cp = dX
	ba = dY
k:
	hB = m.G1
	if hB == 0 {
		goto af
	}
ag:
	dZ = co
	d0 = cp
	y = ba
ah:
	hC = m.G1
	if hC == 0 {
		goto ai
	}
	bc = dZ
	bd = d0
aj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(j == 4) != 0 {
		goto ak
	}
	aM = x
al:
	ig = m.G1
	if ig == 0 {
		goto am
	}
	k = bc
	cw = bd
	z = y
	A = aM
	E = i
	F = w
an:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(j == 5) != 0 {
		goto ao
	}
	G = f
ap:
	io = m.G1
	if io != 0 {
		goto aq
	}
	bh = base.B2i32(G != 43)
ar:
	ip = m.G1
	if ip == 0 {
		goto as
	}
	bi = bh
at:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(j == 6) != 0 {
		goto au
	}
	bl = bi
av:
	i0 = m.G1
	if i0 == 0 {
		goto aw
	}
	cB = bl
ax:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(j == 7) != 0 {
		goto ay
	}
	bo = cB
az:
	jz = m.G1
	if jz == 0 {
		goto aA
	}
	eB = bo
	eC = F
	J = c
	ac = d
aB:
	aj = k
	bp = eB
	eD = z
	B = A
	eE = E
	ak = eC
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = m.G1
	if jB == 0 {
		goto aD
	}
	cH = eD
	au = eE
aE:
	jC = m.G1
	if jC == 0 {
		goto aF
	}
	bq = bp
	cI = cH
	cJ = au
aG:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(j == 8) != 0 {
		goto aH
	}
	cL = aj
aI:
	j8 = m.G1
	if j8 == 0 {
		aq = cL
		goto d
	}
	K = cL
	al = bq
	bs = cI
	cM = cJ
l:
	j9 = m.G1
	if j9 == 0 {
		goto aJ
	}
	bt = bs
	av = cM
aK:
	ka = m.G1
	if ka == 0 {
		goto aL
	}
	bv = bt
	bw = ak
aM:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(j == 9) != 0 {
		goto aN
	}
	cS = bv
aO:
	kI = m.G1
	if kI == 0 {
		bz = cS
		cT = av
		cU = bw
		goto aP
	}
	T = cS
	aT = bw
aQ:
	kJ = m.G1
	if kJ == 0 {
		goto aR
	}
	e3 = av
aS:
	bz = T
	cT = e3
	cU = aT
aP:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(j == 10) != 0 {
		goto aT
	}
	e4 = K
aU:
	cV = e4
	cW = bz
	cX = cT
	cY = cU
aV:
	kO = m.G1
	if kO == 0 {
		goto aW
	}
	an = cV
	aw = cW
	ax = cX
	U = cY
e:
	kP = m.G1
	if kP == 0 {
		goto aX
	}
	bA = al
aY:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(j == 11) != 0 {
		goto aZ
	}
	fb = an
a0:
	ad = fb
	ae = bA
	af = aw
	V = B
	ag = ax
	ah = U
	W = J
	X = ac
c:
	lk = m.G1
	if lk == 0 {
		goto a1
	}
	fc = af
	aU = ag
	bC = ah
a2:
	ay = ad
	fd = ae
	bD = fc
	aV = V
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = m.G1
	if ll == 0 {
		goto a4
	}
	aW = fd
	bE = bD
	bF = aV
a5:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(j == 12) != 0 {
		goto a6
	}
	c3 = ay
a7:
	lU = m.G1
	if lU == 0 {
		ay = c3
		fd = aW
		bD = bE
		aV = bF
		goto a3
	}
	aX = c3
	bJ = aW
	bK = bE
	bL = bF
	bM = aU
	bN = bC
	bO = G
	bP = W
	bQ = X
m:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(j == 13) != 0 {
		goto a8
	}
a9:
	lX = m.G1
	if lX == 0 {
		goto ba
	}
	fl = aX
	fm = bJ
	fn = bK
	fo = bL
	fp = bM
	fq = bN
	fr = bO
	fs = bP
	ft = bQ
bb:
	lY = m.G1
	if lY == 0 {
		goto bc
	}
	fu = fl
bd:
	C = fu
	Y = fm
	H = fn
	L = fo
	N = fp
	O = fq
	P = fr
	Q = fs
	R = ft
b:
	lZ = m.G1
	if lZ == 0 {
		goto be
	}
	bR = Y
bf:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(j == 14) != 0 {
		goto bg
	}
	bU = H
bh:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(j == 15) != 0 {
		goto bi
	}
	fM = C
bj:
	ne = m.G1
	if ne == 0 {
		goto bk
	}
	fP = fM
bl:
	aq = fP
d:
	nf = m.G1
	if nf == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 44
	fU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(D)))
	fW = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+36))
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g = fV
	ar = f5
	h = fW
	di = fX
	bY = fY
	dj = fZ
	i = f0
	aB = f1
	f = f2
	c = f3
	d = f4
	goto z
a:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = v
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = u
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 44
	m.StepsLeft = b
	return 0
A:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	j = gc
	goto B
C:
	ge = m.G0
	bZ = 16
	dk = ge - bZ
	m.G0 = dk
	gf = m.G0
	b0 = gf - bZ
	m.G0 = b0
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = dl
	gg = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	m.StepsLeft = b - 1
	gh = Fn8479(m, gg)
	a = m.M
	b = m.StepsLeft
	m.G0 = b0 + bZ
	a0 = base.B2i32(base.B2i32(gh != 0) == 0)
	e = dk
	goto D
E:
	if a0 != 0 {
		aE = ar
		dw = a0
		dx = bY
		goto J
	}
	a1 = 0
	dm = base.B2i32(g < a1)
	if dm == a1 {
		goto bn
	}
	dr = ar
	ds = dm
	dt = a1
bo:
	b2 = dr
	b3 = ds
	b4 = dt
	goto F
bn:
	if g != 0 {
		goto bp
	}
	aC = a1
	dn = 2
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dn
	if uint32(g) <= uint32(aC) {
		goto br
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aC<<2+ar)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dp
	b1 = dp
	aD = aC + 1
bs:
	dq = base.B2i32(g == aD)
	if g == aD {
		Z = dq
		as = b1
		x = aD
		w = aB
		goto M
	}
	dr = dq
	ds = b1
	dt = aD
	goto bo
bp:
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	aC = 1
	dn = gj
	goto bq
br:
	do = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = do
	b1 = do
	aD = aC
	goto bs
G:
	dv = 0
	m.StepsLeft = b - 1
	Fn8492(m, g, dv, 2)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		l = g
		n = b2
		o = b3
		p = b4
		q = i
		r = aB
		s = f
		t = c
		u = d
		v = dv
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dy = 1
	gp = base.B2i32(g <= 0)
	if g <= 0 {
		aX = g
		bJ = aE
		bK = gp
		bL = dy
		bM = i
		bN = aB
		bO = f
		bP = c
		bQ = d
		goto m
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gq
	b5 = base.B2i32(g == 1)
	if b5 == 0 {
		goto bt
	}
	a2 = 2
	aF = dy
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	dz = base.B2i32(aF == 0)
	if aF == 0 {
		aX = g
		bJ = dz
		bK = a2
		bL = aF
		bM = i
		bN = b5
		bO = f
		bP = c
		bQ = d
		goto m
	}
	dA = dz
	dB = a2
	dC = aF
	dD = b5
	goto L
bt:
	gr = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	a2 = gr
	aF = base.B2i32(g == 2)
	goto bu
N:
	switch g - 1 {
	case 0:
	case 1:
		dL = g
		goto S
	default:
		fl = g
		fm = Z
		fn = as
		fo = x
		fp = i
		fq = w
		fr = f
		fs = c
		ft = d
		goto bb
	}
	gt = m.G0
	dE = 16
	b6 = gt - dE
	m.G0 = b6
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dF
	gu = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	m.StepsLeft = b - 1
	gv = Fn8479(m, gu)
	a = m.M
	b = m.StepsLeft
	m.G0 = b6 + dE
	if gv == 0 {
		a3 = e + 8
		goto O
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = 1909
	Y = Z
	H = gw
	L = x
	N = i
	O = w
	P = f
	Q = c
	R = d
	goto b
P:
	m.StepsLeft = b - 1
	gy = Fn7847(m, a3)
	a = m.M
	b = m.StepsLeft
	dG = 1
	gz = m.G1
	if gz == dG {
		l = a3
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = dG
		goto a
	}
	aa = gy
	goto Q
R:
	dH = 0
	dI = base.B2i32(aa == dH)
	if dI == dH {
		goto bv
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b8 = aa
	b9 = dI
	ca = gC
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	co = b8
	cp = b9
	ba = ca
	goto k
bv:
	dJ = 0
	b7 = base.B2i32(aa&1 == dJ)
	if b7 != dJ {
		m.StepsLeft = b - 1
		gB = Fn7835(m, aa)
		a = m.M
		b = m.StepsLeft
		b8 = aa
		b9 = b7
		ca = gB
		goto n
	}
	dK = aa << 8
	b8 = dK
	b9 = b7
	ca = dK | 14
	goto n
T:
	gE = m.G0
	dM = 16
	cb = gE - dM
	m.G0 = cb
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = dN
	gF = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	m.StepsLeft = b - 1
	gG = Fn8479(m, gF)
	a = m.M
	b = m.StepsLeft
	m.G0 = cb + dM
	a4 = base.B2i32(base.B2i32(gG != 0) == 0)
	goto U
V:
	dO = gH
	goto W
X:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(j == 2) != 0 {
		goto bw
	}
bx:
	goto Y
bw:
	aG = 0
	gJ = m.G1
	if gJ == 2 {
		goto by
	}
	aI = 16896927
	at = aG
	dP = aG
	dQ = aG
	cc = aG
bz:
	gT = m.G1
	if gT == 2 {
		goto bA
	}
	a5 = aG
bB:
	g0 = m.G1
	if g0 == 0 {
		goto bC
	}
	cd = dP
	ab = dQ
bD:
	g4 = m.G1
	if g4 == 0 {
		goto bE
	}
	a6 = cd
bF:
	g5 = m.G1
	dS = 0
	if base.B2i32(g5 == dS)|base.B2i32(a5 == dS) != 0 {
		goto bG
	}
	a7 = a6
bH:
	g8 = m.G1
	if g8 == 0 {
		goto bI
	}
	a8 = cc
bJ:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(a5 == 1) != 0 {
		goto bK
	}
	ce = at
bL:
	hd = m.G1
	if hd == 0 {
		goto bM
	}
	cf = aI
	cg = ce
	ch = a7
bN:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(a5 == 2) != 0 {
		goto bO
	}
o:
	hj = m.G1
	if hj == 0 {
		goto bP
	}
p:
	ht = m.G1
	if ht == 1 {
		l = a4
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 2
		goto a
	}
	goto bx
by:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 20
	gN = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(aH)))
	gP = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = gO
	at = gS
	dP = gP
	dQ = gQ
	cc = gR
	goto bz
f:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = cm
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ci
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = cl
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 20
	goto p
bA:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	a5 = gZ
	goto bB
bC:
	g1 = m.G0
	dR = g1 - 16
	m.G0 = dR
	m.StepsLeft = b - 1
	g2 = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cd = base.B2i32(g3&-3 == 0)
	ab = dR
	goto bD
bE:
	if cd != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = at
	a6 = ab + 8
	goto bF
bG:
	m.StepsLeft = b - 1
	g6 = Fn8720(m, a6)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		ci = aI
		cj = at
		ck = a6
		cl = cc
		cm = 0
		goto f
	}
	a7 = g6
	goto bH
bI:
	g9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	a8 = g9
	goto bJ
bK:
	m.StepsLeft = b - 1
	hb = Fn3894(m, 0, a7, a8, aI, at)
	a = m.M
	b = m.StepsLeft
	dT = 1
	hc = m.G1
	if hc == dT {
		ci = aI
		cj = at
		ck = a7
		cl = a8
		cm = dT
		goto f
	}
	ce = hb
	goto bL
bM:
	he = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ce
	hf = *(*int32)(unsafe.Add(a, _consts[51]))
	cf = he
	cg = hf
	ch = ab + 12
	goto bN
bO:
	dU = 1
	m.StepsLeft = b - 1
	hh = Fn8603(m, cf, cg, dU, ch)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == dU {
		ci = cf
		cj = cg
		ck = ch
		cl = a8
		cm = 2
		goto f
	}
	goto o
bP:
	m.G0 = ab + 16
	goto p
Z:
	a9 = a4
	goto aa
ab:
	m.StepsLeft = b - 1
	hw = Fn7847(m, a9)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		l = a9
		n = Z
		o = as
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 3
		goto a
	}
	ai = hw
	goto ac
ad:
	if ai == 0 {
		goto bQ
	}
	dV = 0
	cn = base.B2i32(ai&1 == dV)
	if cn == dV {
		goto bR
	}
	m.StepsLeft = b - 1
	hA = Fn7835(m, ai)
	a = m.M
	b = m.StepsLeft
	dX = cn
	dY = hA
	goto ae
bQ:
	hz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = ai
	d0 = Z
	y = hz
	goto ah
bR:
	dW = ai << 8
	co = dW
	cp = cn
	ba = dW | 14
	goto k
af:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ba
	goto ag
ai:
	if y&255 != 14 {
		goto bS
	}
bT:
	bb = 1910
	hF = base.B2i32(h == 0)
	if h == 0 {
		C = bb
		Y = hF
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	d3 = h & 3
	if d3 != 0 {
		C = bb
		Y = d3
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	hG = base.B2i32(d4&31 != 7)
	if d4&31 != 7 {
		C = bb
		Y = hG
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bc = bb
	bd = hH
	goto aj
bS:
	cq = 1910
	hD = base.B2i32(y == 0)
	if y == 0 {
		C = cq
		Y = hD
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	d1 = y & 3
	if d1 != 0 {
		C = cq
		Y = d1
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	hE = base.B2i32(d2&31 != 20)
	if d2&31 != 20 {
		C = cq
		Y = hE
		H = y
		L = x
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	goto bT
ak:
	d5 = 0
	hJ = m.G1
	if hJ == 2 {
		goto bU
	}
	aK = bd
	cs = 3169
	d6 = d5
bV:
	hR = m.G1
	if hR == 2 {
		goto bW
	}
	d7 = d5
bX:
	hY = m.G1
	if hY == 0 {
		goto bY
	}
	aL = d6
bZ:
	hZ = m.G1
	d8 = 0
	if base.B2i32(hZ == d8)|base.B2i32(d7 == d8) != 0 {
		goto b0
	}
	be = aK
b1:
	h2 = m.G1
	if h2 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ie = m.G1
	if ie == 1 {
		l = bc
		n = bd
		o = y
		p = x
		q = i
		r = w
		s = f
		t = c
		u = d
		v = 4
		goto a
	}
	aM = cu
	goto al
bU:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 12
	hN = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(cr)))
	hP = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	aK = hO
	cs = hP
	d6 = hQ
	goto bV
b3:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = d9
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aK
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = aL
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	cu = 0
	goto g
bW:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	d7 = hX
	goto bX
bY:
	if aK != 0 {
		aL = 0
		goto bZ
	}
	cu = 1
	goto g
b0:
	d9 = 0
	m.StepsLeft = b - 1
	h0 = Fn8509(m, aK, cs, d9)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		goto b3
	}
	be = h0
	goto b1
b2:
	if be == 0 {
		bf = aL
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if ea == 0 {
		bf = aL
		goto h
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if h3&15 == 7 {
		bf = aL
		goto h
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = int32(uint32(h4)>>20) & 1
h:
	cu = bf
	goto g
am:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ih = base.B2i32(aM == 0)
	if aM == 0 {
		C = bc
		Y = ih
		H = eb
		L = aM
		N = i
		O = w
		P = f
		Q = c
		R = d
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	cv = ec & 8192
	if cv != 0 {
		goto b4
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aN = ii
b5:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN == 0 {
		goto b6
	}
	ee = 0
	ef = base.B2i32(bg != 10)
	if ef == ee {
		goto b7
	}
	ei = bg
	ej = aN
	ek = ee
b8:
	k = ei
	cw = ej
	z = eb
	A = ek
	E = cv
	F = ef
	goto an
b4:
	aN = int32(uint32(ec)>>15) & 127
	goto b5
b6:
	if bg == 10 {
		goto b9
	}
	ed = bg
ca:
	aq = ed
	goto d
b9:
	ed = 2
	goto ca
b7:
	if cv != 0 {
		goto cb
	}
	ij = *(*int32)(unsafe.Add(a, uint32(h+20)))
	eg = ij
cc:
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ik = base.B2i32(aN == 1)
	if aN == 1 {
		aq = eh
		goto d
	}
	ei = eh
	ej = ik
	ek = 1
	goto b8
cb:
	eg = h + 12
	goto cc
ao:
	m.StepsLeft = b - 1
	im = Fn7822(m, z)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		l = k
		n = cw
		o = z
		p = A
		q = E
		r = F
		s = f
		t = c
		u = d
		v = 5
		goto a
	}
	G = im
	goto ap
aq:
	bh = cw
	goto ar
as:
	if bh != 0 {
		ad = k
		ae = bh
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	if k&1 == 0 {
		goto cd
	}
ce:
	is = *(*int32)(unsafe.Add(a, _consts[49]))
	bi = is
	goto at
cd:
	iq = base.B2i32(k == 0)
	if k == 0 {
		ad = k
		ae = iq
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	el = k & 2
	if el != 0 {
		ad = k
		ae = el
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	ir = base.B2i32(em&31 != 10)
	if em&31 != 10 {
		ad = k
		ae = ir
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	goto ce
au:
	en = 0
	iu = m.G1
	if iu == 2 {
		goto cf
	}
	aO = bi
	cy = 43
	eo = en
cg:
	iC = m.G1
	if iC == 2 {
		goto ch
	}
	ep = en
ci:
	iJ = m.G1
	if iJ == 0 {
		goto cj
	}
	aP = eo
ck:
	iK = m.G1
	eq = 0
	if base.B2i32(iK == eq)|base.B2i32(ep == eq) != 0 {
		goto cl
	}
	bj = aO
cm:
	iN = m.G1
	if iN == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iZ = m.G1
	if iZ == 1 {
		l = k
		n = bi
		o = z
		p = A
		q = E
		r = F
		s = G
		t = c
		u = d
		v = 6
		goto a
	}
	bl = cA
	goto av
cf:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 12
	iy = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(cx)))
	iA = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	aO = iz
	cy = iA
	eo = iB
	goto cg
co:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = er
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aO
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = aP
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	cA = 0
	goto i
ch:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	ep = iI
	goto ci
cj:
	if aO != 0 {
		aP = 0
		goto ck
	}
	cA = 1
	goto i
cl:
	er = 0
	m.StepsLeft = b - 1
	iL = Fn8509(m, aO, cy, er)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto co
	}
	bj = iL
	goto cm
cn:
	if bj == 0 {
		bk = aP
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	if es == 0 {
		bk = aP
		goto j
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if iO&15 == 7 {
		bk = aP
		goto j
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = int32(uint32(iP)>>20) & 1
j:
	cA = bk
	goto i
aw:
	et = base.B2i32(bl == 0)
	if bl == 0 {
		ad = k
		ae = et
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	cB = et
	goto ax
ay:
	bm = 0
	i2 = m.G1
	if i2 == 2 {
		goto cp
	}
	cC = k
	cD = 43
	bn = bm
	eu = bm
	ev = bm
cq:
	jc = m.G1
	if jc == 2 {
		goto cr
	}
	ew = bm
cs:
	jj = m.G1
	if jj == 0 {
		goto ct
	}
	cF = eu
	cG = ev
cu:
	jl = m.G1
	ey = 0
	if base.B2i32(jl == ey)|base.B2i32(ew == ey) != 0 {
		goto cv
	}
	ez = bn
cw:
	jo = m.G1
	if jo == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jy = m.G1
	if jy == 1 {
		l = k
		n = cB
		o = z
		p = A
		q = E
		r = F
		s = G
		t = c
		u = d
		v = 7
		goto a
	}
	bo = eA
	goto az
cp:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 20
	i6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	i8 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	cC = i7
	cD = i8
	bn = i9
	eu = jb
	ev = ja
	goto cq
cy:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cC
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = cF
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 20
	eA = 0
	goto q
cr:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	ew = ji
	goto cs
ct:
	jk = m.G0
	cE = jk - 16
	m.G0 = cE
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = ex
	cF = ex
	cG = cE
	goto cu
cv:
	m.StepsLeft = b - 1
	jm = Fn8526(m, cF, cC, cD, bn)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cy
	}
	ez = jm
	goto cw
cx:
	m.G0 = cG + 16
	eA = ez
	goto q
aA:
	jA = base.B2i32(bo == 0)
	if bo == 0 {
		ad = k
		ae = jA
		af = z
		V = A
		ag = E
		ah = F
		W = c
		X = d
		goto c
	}
	eB = A << 2
	eC = 0
	J = h + 12
	ac = h + 20
	goto aB
aD:
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	cH = eF & 8192
	au = eF
	goto aE
aF:
	if cH == 0 {
		goto cz
	}
	eH = base.B2i32(B < int32(uint32(au)>>15)&127)
	if B < int32(uint32(au)>>15)&127 {
		K = aj
		al = bp
		bs = J
		cM = eH
		goto l
	}
	eI = J
	eJ = eH
cA:
	if ak == 0 {
		aq = aj
		goto d
	}
	eK = 1
	bq = ak<<(uint(eK)%32) | eK
	cI = eI
	cJ = eJ
	goto aG
cz:
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	jD = base.B2i32(eG <= B)
	if eG <= B {
		eI = jD
		eJ = au
		goto cA
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ac)))
	K = aj
	al = bp
	bs = jE
	cM = au
	goto l
aH:
	jG = m.G1
	if jG == 2 {
		goto cB
	}
	br = bq
	cK = aj
cC:
	jN = m.G1
	jO = m.G1
	if jO == 2 {
		goto cD
	}
	eM = 0
cE:
	if base.B2i32(jN == 0)|base.B2i32(eM == 0) != 0 {
		goto cF
	}
	eN = br
cG:
	jX = m.G1
	if jX == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j7 = m.G1
	if j7 == 1 {
		l = aj
		n = bq
		o = cI
		p = B
		q = cJ
		r = ak
		s = G
		t = J
		u = ac
		v = 8
		goto a
	}
	cL = eP
	goto aI
cB:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 8
	jK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(eL)))
	jM = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	br = jL
	cK = jM
	goto cC
cI:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = br
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = cK
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 8
	eP = 0
	goto r
cD:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	eM = jU
	goto cE
cF:
	m.StepsLeft = b - 1
	jV = Fn5809(m, br, cK)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto cI
	}
	eN = jV
	goto cG
cH:
	eP = eN
	goto r
aJ:
	eQ = *(*int32)(unsafe.Add(a, uint32(al+bs)))
	bt = eQ
	av = base.B2i32(eQ&1 == 0)
	goto aK
aL:
	if av != 0 {
		T = bt
		aT = ak
		goto aQ
	}
	bu = ak + bt>>1
	if !(0 <= bu+1073741824) {
		bv = bu
		bw = 0
		goto aM
	}
	cV = K
	cW = bu
	cX = av
	cY = bu
	goto aV
aN:
	cN = 0
	kc = m.G1
	if kc == 2 {
		goto cJ
	}
	aS = bv
	eR = cN
	eS = cN
cK:
	kk = m.G1
	if kk == 2 {
		goto cL
	}
	eT = cN
cM:
	kr = m.G1
	if kr == 0 {
		goto cN
	}
	bx = eR
	by = eS
cO:
	kt = m.G1
	eV = 0
	if base.B2i32(kt == eV)|base.B2i32(eT == eV) != 0 {
		goto cP
	}
	am = bx
cQ:
	kw = m.G1
	if kw == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kH = m.G1
	if kH == 1 {
		l = K
		n = al
		o = bv
		p = B
		q = av
		r = bw
		s = G
		t = J
		u = ac
		v = 9
		goto a
	}
	cS = eZ
	goto aO
cJ:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(cO)))
	ki = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	aS = kh
	eR = ki
	eS = kj
	goto cK
cS:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = 0
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aS
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = by
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 12
	eZ = 0
	goto s
cL:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	eT = kq
	goto cM
cN:
	eU = aS >> 31
	ks = *(*int32)(unsafe.Add(a, _consts[49]))
	bx = ks
	by = eU ^ aS - eU
	goto cO
cP:
	cP = 1
	m.StepsLeft = b - 1
	ku = Fn3147(m, bx, cP, cP)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == cP {
		goto cS
	}
	am = ku
	goto cQ
cR:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ&16384 != 0 {
		goto cT
	}
	kx = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = by
	eX = cQ
	eY = 1
cU:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = eY
	if aS < 0 {
		goto cV
	}
cW:
	eZ = am
	goto s
cT:
	eW = cQ&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(am))) = eW
	eX = eW
	eY = by
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(am))) = eX & -8193
	goto cW
aR:
	kK = base.B2i32(T == 0)
	if T == 0 {
		an = K
		aw = T
		ax = kK
		U = aT
		goto e
	}
	e0 = T & 2
	if e0 != 0 {
		an = K
		aw = T
		ax = e0
		U = aT
		goto e
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	e2 = base.B2i32(e1&31 != 10)
	if e1&31 != 10 {
		an = K
		aw = T
		ax = e2
		U = aT
		goto e
	}
	e3 = e2
	goto aS
aT:
	m.StepsLeft = b - 1
	kM = Fn3204(m, bz, K)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		l = K
		n = al
		o = bz
		p = B
		q = cT
		r = cU
		s = G
		t = J
		u = ac
		v = 10
		goto a
	}
	e4 = kM
	goto aU
aW:
	aj = cV
	bp = al + 4
	eD = cW
	B = B + 1
	eE = cX
	ak = cY
	goto aC
aX:
	kQ = base.B2i32(U == 0)
	if U == 0 {
		ad = an
		ae = kQ
		af = aw
		V = B
		ag = ax
		ah = U
		W = J
		X = ac
		goto c
	}
	e5 = 1
	bA = U<<(uint(e5)%32) | e5
	goto aY
aZ:
	kS = m.G1
	if kS == 2 {
		goto cX
	}
	bB = bA
	cZ = an
cY:
	kZ = m.G1
	k0 = m.G1
	if k0 == 2 {
		goto cZ
	}
	e7 = 0
c0:
	if base.B2i32(kZ == 0)|base.B2i32(e7 == 0) != 0 {
		goto c1
	}
	e8 = bB
c2:
	k9 = m.G1
	if k9 == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lj = m.G1
	if lj == 1 {
		l = an
		n = bA
		o = aw
		p = B
		q = ax
		r = U
		s = G
		t = J
		u = ac
		v = 11
		goto a
	}
	fb = fa
	goto a0
cX:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 8
	kW = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(e6)))
	kY = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	bB = kX
	cZ = kY
	goto cY
c4:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bB
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = cZ
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 8
	fa = 0
	goto t
cZ:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	e7 = k6
	goto c0
c1:
	m.StepsLeft = b - 1
	k7 = Fn5809(m, bB, cZ)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto c4
	}
	e8 = k7
	goto c2
c3:
	fa = e8
	goto t
a1:
	fc = V << 2
	aU = h + 12
	bC = h + 20
	goto a2
a4:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if fe&8192 == 0 {
		goto c5
	}
	if int32(uint32(fe)>>15)&127 <= aV {
		aq = ay
		goto d
	}
	ff = aU
c6:
	lo = *(*int32)(unsafe.Add(a, uint32(ff+bD)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = lo
	aW = e + 12
	bE = bD + 4
	bF = aV + 1
	goto a5
c5:
	lm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if lm <= aV {
		aq = ay
		goto d
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bC)))
	ff = ln
	goto c6
a6:
	lq = m.G1
	if lq == 2 {
		goto c7
	}
	bH = ay
	c0 = G
	c1 = 1
	c2 = aW
c8:
	lz = m.G1
	lA = m.G1
	if lA == 2 {
		goto c9
	}
	fg = 0
da:
	if base.B2i32(lz == 0)|base.B2i32(fg == 0) != 0 {
		goto db
	}
	fi = bH
dc:
	lJ = m.G1
	if lJ == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lT = m.G1
	if lT == 1 {
		l = ay
		n = aW
		o = bE
		p = bF
		q = aU
		r = bC
		s = G
		t = W
		u = X
		v = 12
		goto a
	}
	c3 = fj
	goto a7
c7:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 16
	lu = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(bG)))
	lw = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = lv
	c0 = lw
	c1 = lx
	c2 = ly
	goto c8
de:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = fh
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = c2
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 16
	fj = 0
	goto u
c9:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	fg = lG
	goto da
db:
	fh = 0
	m.StepsLeft = b - 1
	lH = Fn8540(m, bH, c0, c1, c2, fh)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto de
	}
	fi = lH
	goto dc
dd:
	fj = fi
	goto u
a8:
	fk = 1
	m.StepsLeft = b - 1
	Fn8492(m, aX, fk, 2)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == fk {
		l = aX
		n = bJ
		o = bK
		p = bL
		q = bM
		r = bN
		s = bO
		t = bP
		u = bQ
		v = 13
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	fu = 1909
	goto bd
be:
	l3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = l3
	goto bf
bg:
	fv = 2
	fw = 0
	l5 = m.G1
	if l5 == fv {
		goto df
	}
	c4 = bR
	c5 = fv
	c6 = H
	c7 = fw
dg:
	me = m.G1
	mf = m.G1
	if mf == 2 {
		goto dh
	}
	fx = fw
di:
	if base.B2i32(me == 0)|base.B2i32(fx == 0) != 0 {
		goto dj
	}
	ao = c7
dk:
	mo = m.G1
	if mo == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mz = m.G1
	if mz == 1 {
		l = C
		n = bR
		o = H
		p = L
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = 14
		goto a
	}
	bU = fz
	goto bh
df:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 16
	l9 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(l9)))
	ma = *(*int32)(unsafe.Add(a, uint32(bS)))
	mb = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	md = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	c4 = ma
	c5 = mb
	c6 = mc
	c7 = md
	goto dg
dm:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = fy
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = c4
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = c7
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 16
	fz = 0
	goto v
dh:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	fx = ml
	goto di
dj:
	fy = 0
	m.StepsLeft = b - 1
	mm = Fn4357(m, fy, 20506, 16)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		goto dm
	}
	ao = mm
	goto dk
dl:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = c6
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = c5
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = c4
	mp = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = mp | 262144
	fz = ao
	goto v
bi:
	bV = 0
	mB = m.G1
	if mB == 2 {
		goto dn
	}
	c8 = h
	bW = 3169
	c9 = bV
	aY = C
	da = bU
	fA = bV
do:
	mM = m.G1
	if mM == 2 {
		goto dp
	}
	db = bV
dq:
	mT = m.G1
	if mT == 0 {
		goto dr
	}
	bX = c8
	dd = c9
	aZ = fA
ds:
	mV = m.G1
	if bX != 0 {
		goto dt
	}
	fB = 1
du:
	de = 0
	mW = m.G1
	if base.B2i32(mW == de)|base.B2i32(db == de) != 0 {
		goto dv
	}
	fC = de
dw:
	if fC != 0 {
		goto dx
	}
	df = dd
dy:
	mZ = m.G1
	if mZ == 0 {
		goto dz
	}
	dg = bX
	dh = bW
dA:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(db == 1) != 0 {
		goto dB
	}
	fG = aY
dC:
	m3 = m.G1
	if m3 == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nd = m.G1
	if nd == 1 {
		l = C
		n = bR
		o = bU
		p = L
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = 15
		goto a
	}
	fM = fL
	goto bj
dn:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 24
	mF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(az)))
	mH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(az)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(az)+20))
	c8 = mG
	bW = mH
	c9 = mI
	aY = mJ
	da = mK
	fA = mL
	goto do
x:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = fK
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = fH
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = aZ
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 24
	fL = 0
	goto w
dp:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 4
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	db = mS
	goto dq
dr:
	mU = m.G0
	ap = mU - 32
	m.G0 = ap
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dc
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = c9
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = c8
	bX = base.B2i32(aY == dc)
	dd = dc
	aZ = ap
	goto ds
dt:
	fB = mV
	goto du
dv:
	fC = fB
	goto dw
dx:
	fD = 0
	m.StepsLeft = b - 1
	mX = Fn6304(m, aY, da, fD, -1)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		fH = bX
		fI = bW
		fJ = dd
		fK = fD
		goto x
	}
	df = mX
	goto dy
dz:
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+28)) = fE
	dg = aZ + 8
	dh = fE
	goto dA
dB:
	m.StepsLeft = b - 1
	m1 = Fn8675(m, 4660, dg, df, dh)
	a = m.M
	b = m.StepsLeft
	fF = 1
	m2 = m.G1
	if m2 == fF {
		fH = dg
		fI = dh
		fJ = df
		fK = fF
		goto x
	}
	fG = m1
	goto dC
dD:
	m.G0 = aZ + 32
	fL = fG
	goto w
bk:
	fN = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if fN == 10 {
		goto dE
	}
	fO = fN
dF:
	fP = fO
	goto bl
dE:
	fO = 2
	goto dF
bm:
	m.G0 = e + 16
	m.StepsLeft = b
	return aq
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, hY, hZ, h0, h1, h2, C, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, w, eO, F, aw, eP, ax, ay, ad, t, u, v, ie, ig, ih int32
	var ii, ij, ik, il, f, im, in, eQ, bo, c, io, eR, eS, ip, eT, eU int32
	var dh, bp, y, iq, az, eV, di, dj, dk, ir, eW, is, it, eX, eY, iu int32
	var eZ, iv, dl, e0, aA, bq, iw, e1, dm, ix, e2, e3, dn, d, e, iy int32
	var br, e4, aB, aC, iz, bs, iA, iB, iC, iD, iE, bt, iF, iG, iH, iI int32
	var bu, e5, e6, e7, iJ, iK, iL, iM, iN, iO, iP, do, iQ, iR, dp, bv int32
	var bw, dq, iS, e8, iT, iU, bx, iV, iW, e9, fa, iX, iY, fb, iZ, fc int32
	var fd, i0, fe, ff, i1, i2, i3, i4, i5, i6, by, i7, i8, i9, fg, fh int32
	var ja, bz, jb, jc, bA, jd, je, jf, jg, jh, aD, ji, jj, jk, jl, jm int32
	var dr, bB, fi, ds, fj, jn, jo, jp, jq, jr, js, jt, dt, ju, fk, du int32
	var dv, dw, jv, fl, jw, jx, ae, jy, fm, jz, jA, fn, dx, jB, fo, jC int32
	var jD, fp, fq, fr, jE, jF, jG, jH, jI, jJ, aE, jK, jL, jM, fs, jN int32
	var dy, jO, bC, x, L, jP, jQ, af, ft, jR, bD, jS, jT, jU, jV, jW int32
	var bE, jX, jY, jZ, j0, bF, fu, fv, fw, j1, j2, j3, j4, j5, j6, j7 int32
	var dz, j8, j9, dA, bG, bH, dB, ka, fx, kb, kc, bI, kd, ke, fy, fz int32
	var kf, kg, fA, kh, fB, fC, ki, fD, fE, kj, kk, kl, km, kn, ko, bJ int32
	var kp, kq, kr, fF, ks, dC, kt, bK, ku, bL, kv, kw, kx, ky, kz, aF int32
	var kA, kB, kC, kD, kE, dD, bM, fG, dE, fH, kF, kG, kH, kI, kJ, kK int32
	var kL, dF, kM, fI, dG, dH, dI, kN, fJ, kO, kP, ag, kQ, fK, kR, kS int32
	var fL, dJ, kT, fM, kU, kV, fN, fO, fP, kW, kX, kY, kZ, k0, k1, aG int32
	var k2, k3, k4, fQ, k5, dK, k6, dL, k7, k8, V, k9, la, fR, fS, lb int32
	var fT, fU, dM, N, O, lc, aH, fV, dN, dO, dP, ld, le, lf, fW, W int32
	var lg, fX, lh, ah, li, ai, fY, aI, bN, lj, fZ, dQ, lk, f0, f1, aJ int32
	var aj, ll, f2, lm, dR, ln, lo, lp, lq, lr, dS, ls, lt, lu, bO, bP int32
	var aK, lv, lw, lx, ly, lz, lA, lB, S, lC, f3, dT, lD, lE, bQ, lF int32
	var lG, f4, lH, z, lI, lJ, aL, lK, f5, lL, lM, lN, f6, ak, lO, lP int32
	var dU, lQ, f7, f8, bR, lR, lS, lT, bS, lU, aM, dV, lV, lW, lX, aN int32
	var lY, lZ, dW, l3, l4, l5, dX, l6, f9, ga, gb, l7, l8, l9, gc, bT int32
	var ma, X, Y, Z, aa, mb, mc, md, me, mf, mg, dY, mh, mi, mj, gd int32
	var mk, dZ, ml, bU, mm, bV, mn, mo, mp, mq, mr, bW, ms, mt, mu, mv int32
	var bX, ge, gf, gg, mw, mx, my, mz, mA, mB, mC, d0, mD, mE, d1, bY int32
	var bZ, d2, mF, gh, mG, mH, b0, mI, mJ, gi, gj, mK, mL, gk, mM, gl int32
	var gm, mN, gn, gp, mO, mP, mQ, mR, mS, mT, b1, mU, mV, mW, gq, mX int32
	var b2, mY, b3, mZ, b4, m0, m1, m2, m3, m4, aO, m5, m6, m7, m8, m9 int32
	var d3, b5, gr, d4, gs, na, nb, nc, nd, ne, nf, ng, d5, nh, gt, d6 int32
	var d7, d8, ni, gu, nj, nk, al, nl, gv, nm, nn, gw, d9, no, gx, np int32
	var nq, gy, gz, gA, nr, ns, nt, nu, nv, nw, aP, nx, ny, nz, gB, nA int32
	var gC, gD, gE, nB, gF, B, D, b6, A, gG, gH, gI, ab, nC, gJ, b7 int32
	var gK, ea, nD, eb, gL, b8, am, an, ec, nE, b9, nF, nG, nH, nI, nJ int32
	var aQ, nK, nL, nM, nN, nO, ed, ca, gM, ee, gN, nP, nQ, nR, nS, nT int32
	var nU, nV, ef, nW, gO, eg, eh, ei, nX, gP, nY, nZ, ao, n0, gQ, n1 int32
	var n2, gR, ej, n3, gS, n4, n5, gT, gU, gV, n6, n7, n8, n9, oa, ob int32
	var aR, oc, od, oe, gW, of, G, og, ek, oh, oi, gX, T, oj, gY, gZ int32
	var cb, el, cc, cd, ok, ce, em, en, ol, om, on, g0, oo, g1, op, eo int32
	var ep, oq, g2, or, g3, os, ot, cf, aS, ap, aq, ou, ov, ow, ox, oy int32
	var oz, cg, oA, oB, oC, oD, H, eq, aT, er, oE, oF, oG, oH, oI, oJ int32
	var oK, aU, oL, oM, oN, oO, g4, aV, oP, g5, g6, oQ, oR, oS, oT, g7 int32
	var oU, g8, es, oV, oW, oX, et, oY, ch, oZ, o0, o1, ci, cj, o2, o3 int32
	var o4, o5, o6, o7, ck, o8, o9, pa, g9, pb, aW, pc, ha, pd, pe, eu int32
	var pf, I, hb, ev, ar, cl, P, Q, R, pg, ph, cm, pi, pj, pk, pl int32
	var pm, pn, hc, po, pp, cn, ew, pq, pr, ps, pt, pu, pv, pw, px, hd int32
	var py, pz, he, pA, pB, pC, pD, pE, pF, pG, hf, pH, pI, pJ, hg, pK int32
	var co, pL, hh, pM, hi, cp, cq, pN, cr, pO, pP, pQ, pR, pS, cs, pT int32
	var pU, pV, pW, ct, hj, hk, hl, pX, pY, pZ, p0, p1, p2, p3, ex, p4 int32
	var p5, ey, cu, cv, ez, p6, hm, p7, p8, cw, p9, qa, hn, ho, qb, qc int32
	var hp, qd, hq, hr, qe, hs, ht, qf, qg, qh, qi, qj, qk, cx, ql, qm int32
	var qn, hu, qo, U, qp, cy, qq, cz, qr, qs, qt, qu, qv, aX, qw, qx int32
	var qy, qz, qA, eA, cA, hv, eB, hw, qB, qC, qD, qE, qF, qG, qH, eC int32
	var qI, hx, eD, eE, eF, qJ, hy, qK, qL, as, qM, hz, qN, qO, hA, eG int32
	var qP, hB, qQ, qR, hC, hD, hE, qS, qT, qU, qV, qW, qX, aY, qY, qZ int32
	var q0, hF, q1, ac, q2, q3, cB, q4, q5, q6, q7, q8, q9, hG, ra, rb int32
	var cC, eH, rc, rd, re, rf, rg, rh, ri, rj, hH, rk, rl, hI, rm, rn int32
	var ro, rp, rq, rr, rs, hJ, rt, ru, rv, hK, rw, at, rx, ry, cD, rz int32
	var rA, rB, rC, rD, rE, hL, rF, rG, cE, eI, rH, rI, rJ, rK, rL, rM int32
	var rN, rO, hM, rP, rQ, hN, rR, rS, rT, rU, rV, rW, rX, hO, rY, rZ int32
	var r0, hP, r1, cF, r2, r3, r4, aZ, a0, r5, r6, r7, r8, r9, sa, cG int32
	var sb, sc, sd, se, J, eJ, a1, eK, sf, sg, sh, si, sj, sk, sl, a2 int32
	var sm, sn, so, sp, hQ, a3, sq, hR, hS, sr, ss, st, su, hT, sv, hU int32
	var eL, sw, sx, sy, eM, sz, cH, sA, sB, sC, cI, cJ, sD, sE, sF, sG int32
	var sH, sI, cK, sJ, sK, sL, hV, sM, cL, sN, hW, sO, sP, hX, a4, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, sQ, au, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, sR, sS, sT, be, av, bf, bg, bh, bi, bj, bk, bl, bm, sU int32
	var sV, sW, eN, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, sX, sY int32
	var c5, sZ, s0, s1, bn, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var s2, s3, s4, g, h, i, j, k, l, n, o, p, q, r, s, s5 int32
	var s6, s7, s8, s9, ta, E, tb, tc, td int32
	_, _ = oQ, sr
	K = 0
	hY = m.G1
	if hY == 2 {
		goto O
	}
	w = l0
	eO = l1
	F = l2
	aw = K
	eP = K
	ax = K
	ay = K
	ad = K
	t = K
	u = K
	v = K
P:
	ie = m.G1
	if ie == 2 {
		goto Q
	}
	f = K
R:
	im = m.G1
	if im == 0 {
		goto S
	}
	bo = eO
	c = eP
T:
	io = m.G1
	if io == 0 {
		goto U
	}
	dh = bo
	bp = aw
	y = ay
V:
	iq = m.G1
	if iq == 0 {
		goto W
	}
	dj = dh
	dk = ax
X:
	ir = m.G1
	eW = 0
	if base.B2i32(ir == eW)|base.B2i32(f == eW) != 0 {
		goto Y
	}
Z:
	it = m.G1
	if it == 0 {
		goto aa
	}
	eX = dj
	eY = dk
ab:
	iu = m.G1
	if iu == 0 {
		goto ac
	}
	dn = eX
	d = bp
	e = ad
ad:
	iy = m.G1
	if iy|dn == 0 {
		goto ae
	}
	aB = dn
	aC = eY
af:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	bz = w
ah:
	jb = m.G1
	if jb == 0 {
		goto ai
	}
aj:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 2) != 0 {
		goto ak
	}
	dy = bz
al:
	jO = m.G1
	if jO == 0 {
		a4 = dy
		cM = aB
		cN = F
		cO = d
		cP = aC
		cQ = y
		cR = t
		cS = u
		cT = v
		goto g
	}
	bC = dy
	x = aB
	L = aC
am:
	jP = m.G1
	jQ = m.G1
	if jQ != 0 {
		goto an
	}
	af = base.B2i32(F == 0)
ao:
	if af != 0 {
		goto ap
	}
	ft = 1
aq:
	if ft != 0 {
		goto ar
	}
	dL = bC
as:
	k7 = m.G1
	if k7 == 0 {
		goto at
	}
	V = af
au:
	k9 = m.G1
	if k9 == 0 {
		goto av
	}
	dM = dL
	N = V
	O = y
aw:
	lc = m.G1
	if lc == 0 {
		goto ax
	}
	dO = dM
	dP = L
ay:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
aA:
	lf = m.G1
	if lf == 0 {
		goto aB
	}
	fW = dO
	W = dP
aC:
	lg = m.G1
	if lg == 0 {
		goto aD
	}
	aJ = fW
	aj = x
aE:
	ll = m.G1
	if aj != 0 {
		goto aF
	}
	f2 = 1
aG:
	if f2 != 0 {
		goto aH
	}
	bU = aJ
aI:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(f == 7) != 0 {
		goto aJ
	}
	b2 = aj
aK:
	mY = m.G1
	if mY == 0 {
		goto aL
	}
	b3 = bU
aM:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(f == 8) != 0 {
		goto aN
	}
	gC = b3
aO:
	gD = gC
	gE = b2
aP:
	nB = m.G1
	if nB == 0 {
		goto aQ
	}
	gF = gE
	B = O
	D = v
aR:
	b6 = gD
	A = gF
	gG = N
	gH = W
	gI = t
	ab = u
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = m.G1
	if nC == 0 {
		goto aT
	}
	b8 = b6
	am = gG
	an = gH
	ec = gI
aU:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(f == 9) != 0 {
		goto aV
	}
	G = ec
aW:
	og = m.G1
	if og == 0 {
		goto aX
	}
	cb = b8
	el = am
	cc = an
	cd = ab
aY:
	ok = m.G1
	if ok == 0 {
		goto aZ
	}
	en = el
a0:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(f == 10) != 0 {
		goto a1
	}
a2:
	on = m.G1
	if on == 0 {
		goto a3
	}
	g0 = en
a4:
	oo = m.G1
	if oo == 0 {
		goto a5
	}
	cf = cb
	aS = g0
	ap = cc
	aq = cd
a6:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(f == 11) != 0 {
		goto a7
	}
	aW = cf
a8:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(f == 12) != 0 {
		goto a9
	}
	eu = aS
ba:
	pf = m.G1
	if pf == 0 {
		goto bb
	}
	I = aW
	hb = A
	ev = eu
	ar = ap
	cl = B
	P = G
	Q = aq
	R = D
bc:
	pg = m.G1
	if pg == 0 {
		goto bd
	}
	cm = hb
be:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(f == 13) != 0 {
		goto bf
	}
	co = cm
bg:
	pL = m.G1
	if pL == 0 {
		goto bh
	}
	cp = co
	cq = ev
bi:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(f == 14) != 0 {
		goto bj
	}
	U = cl
bk:
	qp = m.G1
	if qp == 0 {
		goto bl
	}
	cy = cp
bm:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(f == 15) != 0 {
		goto bn
	}
	ac = cy
bo:
	q2 = m.G1
	if q2 == 0 {
		goto bp
	}
	cB = cq
bq:
	q4 = m.G1
	if base.B2i32(q4 == 0)|base.B2i32(f == 16) != 0 {
		goto br
	}
	at = cB
bs:
	rx = m.G1
	if rx == 0 {
		goto bt
	}
	cD = ar
bu:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(f == 17) != 0 {
		goto bv
	}
	cF = I
bw:
	r2 = m.G1
	if r2 == 0 {
		goto bx
	}
	aZ = d
	a0 = cD
by:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(f == 18) != 0 {
		goto bz
	}
	cL = cF
bA:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(f == 19) != 0 {
		goto bB
	}
	hX = ac
bC:
	a4 = cL
	cM = hX
	cN = at
	cO = aZ
	cP = a0
	cQ = U
	cR = P
	cS = Q
	cT = R
g:
	sQ = m.G1
	if sQ == 0 {
		goto bD
	}
	au = a4
	a5 = cM
	a6 = cN
	a7 = cO
	a8 = cP
	a9 = cQ
	ba = e
	bb = cR
	bc = cS
	bd = cT
h:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(f == 20) != 0 {
		goto bE
	}
bF:
	sT = m.G1
	if sT == 0 {
		goto bG
	}
	be = au
	av = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
i:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(f == 21) != 0 {
		goto bH
	}
bI:
	sW = m.G1
	if sW == 0 {
		goto bJ
	}
	eN = be
	cU = av
	cV = bf
	cW = f
	cX = bg
	cY = c
	cZ = bh
	c0 = bi
	c1 = bj
	c2 = bk
	c3 = bl
	c4 = bm
l:
	sX = m.G1
	if sX == 0 {
		goto bK
	}
	c5 = eN
bL:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(cW == 22) != 0 {
		goto bM
	}
bN:
	s1 = m.G1
	if s1 == 0 {
		goto bO
	}
	bn = c5
	c6 = cU
	c7 = cV
	c8 = cW
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	de = c2
	df = c3
	dg = c4
j:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(c8 == 23) != 0 {
		goto bP
	}
bQ:
	s4 = m.G1
	if s4 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 44
	h2 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(C)))
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(C)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(C)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(C)+40))
	id = *(*int32)(unsafe.Add(a, uint32(C)+4))
	w = h3
	eO = id
	F = h4
	aw = h5
	eP = h6
	ax = h7
	ay = h8
	ad = h9
	t = ia
	u = ib
	v = ic
	goto P
a:
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 4
	ta = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = r
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 44
	m.StepsLeft = b
	return 0
Q:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	f = il
	goto R
S:
	in = m.G0
	eQ = in - 80
	m.G0 = eQ
	bo = base.B2i32(w == 0)
	c = eQ
	goto T
U:
	if bo != 0 {
		au = w
		a5 = bo
		a6 = F
		a7 = aw
		a8 = ax
		a9 = ay
		ba = ad
		bb = t
		bc = u
		bd = v
		goto h
	}
	eR = w & 3
	if eR != 0 {
		au = w
		a5 = eR
		a6 = F
		a7 = aw
		a8 = ax
		a9 = ay
		ba = ad
		bb = t
		bc = u
		bd = v
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(w)))
	ip = base.B2i32(eS&31 != 12)
	if eS&31 != 12 {
		au = w
		a5 = ip
		a6 = F
		a7 = aw
		a8 = ax
		a9 = ay
		ba = ad
		bb = t
		bc = u
		bd = v
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(w+16)))
	eU = eT & -2
	dh = eU
	bp = eU
	y = eT
	goto V
W:
	az = dh
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = base.B2i32(az == 17957248)
	if az == 17957248 {
		eX = az
		eY = eV
		goto ab
	}
	di = *(*int32)(unsafe.Add(a, uint32(az+52)))
	if di != 0 {
		az = di
		goto bS
	}
	dj = di
	dk = eV
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3913(m, bp, 17957248)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		g = w
		h = dj
		i = F
		j = bp
		k = c
		l = dk
		n = y
		o = ad
		p = t
		q = u
		r = v
		s = 0
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eZ = w + 20
	if y&1 == 0 {
		goto bT
	}
	dl = eZ
bU:
	if w == 0 {
		goto m
	}
	if w&3 != 0 {
		goto m
	}
	aA = w + 4
c:
	bq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bq == 0 {
		goto bV
	}
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if iw&8220 != 0 {
		goto bW
	}
	e2 = bq
bX:
	e3 = e2
bY:
	dn = base.B2i32(dl == 0)
	d = dl
	e = e3
	goto ad
bT:
	iv = *(*int32)(unsafe.Add(a, uint32(eZ)))
	dl = iv
	goto bU
m:
	switch w {
	case 0:
		aA = 18728596
		goto c
	default:
	case 2:
		goto bZ
	case 6:
		goto b0
	}
	if w&1 != 0 {
		goto b1
	}
	e0 = 18730076
b2:
	aA = e0
	goto c
b0:
	aA = 18728592
	goto c
bZ:
	aA = 18728588
	goto c
b1:
	e0 = 18728524
	goto b2
bV:
	e3 = 0
	goto bY
bW:
	e1 = bq
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e1+20)))
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(dm))))
	if ix&8220 != 0 {
		e1 = dm
		goto b3
	}
	e2 = dm
	goto bX
ae:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	e4 = base.B2i32(br != 10)
	if br != 10 {
		bC = w
		x = br
		L = e4
		goto am
	}
	aB = br
	aC = e4
	goto af
ag:
	bs = 0
	iA = m.G1
	if iA == 2 {
		goto b4
	}
	bu = e
	e5 = bs
	e6 = bs
	e7 = bs
b5:
	iJ = m.G1
	if iJ == 2 {
		goto b6
	}
	do = bs
b7:
	iQ = m.G1
	if iQ == 0 {
		goto b8
	}
	bv = e5
	bw = e6
	dq = e7
b9:
	iS = m.G1
	e8 = 0
	if base.B2i32(iS == e8)|base.B2i32(do == e8) != 0 {
		goto ca
	}
	bx = bu
cb:
	iV = m.G1
	iW = m.G1
	if iW != 0 {
		goto cc
	}
	e9 = base.B2i32(bx == 2)
cd:
	if e9 != 0 {
		goto ce
	}
	fa = 1
cf:
	if fa != 0 {
		goto cg
	}
	fd = bv
ch:
	i0 = m.G1
	if i0 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fh = 1
	ja = m.G1
	if ja == fh {
		g = w
		h = aB
		i = F
		j = d
		k = c
		l = aC
		n = y
		o = e
		p = t
		q = u
		r = v
		s = fh
		goto a
	}
	bz = fg
	goto ah
b4:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 16
	iE = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bt)))
	iG = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = iF
	e5 = iI
	e6 = iG
	e7 = iH
	goto b5
o:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = ff
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(by))) = fe
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = bv
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 16
	fg = 0
	goto n
b6:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	do = iP
	goto b7
b8:
	iR = m.G0
	dp = iR - 16
	m.G0 = dp
	bv = 2
	bw = dp + 15
	dq = dp
	goto b9
ca:
	m.StepsLeft = b - 1
	iT = Fn8321(m, bu, bw, 4561)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		fe = bu
		ff = 0
		goto o
	}
	bx = iT
	goto cb
cc:
	e9 = bw
	goto cd
ce:
	fa = iV
	goto cf
cg:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(do == 1) != 0 {
		goto cj
	}
	fc = bv
ck:
	fd = fc
	goto ch
cj:
	m.StepsLeft = b - 1
	iY = Fn7450(m, bx)
	a = m.M
	b = m.StepsLeft
	fb = 1
	iZ = m.G1
	if iZ == fb {
		fe = bx
		ff = fb
		goto o
	}
	fc = iY
	goto ck
ci:
	m.G0 = dq + 16
	fg = fd
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	goto aj
ak:
	bA = 0
	jd = m.G1
	if jd == 2 {
		goto cl
	}
	dr = 16938409
	bB = c
	fi = bA
	ds = bA
	fj = bA
cm:
	jn = m.G1
	if jn == 2 {
		goto cn
	}
	dt = bA
co:
	ju = m.G1
	if ju == 0 {
		goto cp
	}
	dv = fi
	dw = fj
cq:
	jv = m.G1
	fl = 0
	if base.B2i32(jv == fl)|base.B2i32(dt == fl) != 0 {
		goto cr
	}
	ae = dv
cs:
	jy = m.G1
	if jy == 0 {
		goto ct
	}
	dx = ds
cu:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(dt == 1) != 0 {
		goto cv
	}
cw:
	jD = m.G1
	if jD == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jN = m.G1
	if jN == 1 {
		g = bz
		h = aB
		i = F
		j = d
		k = c
		l = aC
		n = y
		o = e
		p = t
		q = u
		r = v
		s = 2
		goto a
	}
	dy = fs
	goto al
cl:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 20
	jh = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(aD)))
	jj = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dr = ji
	bB = jm
	fi = jj
	ds = jk
	fj = jl
	goto cm
q:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = fr
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = dr
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = dw
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 20
	fs = 0
	goto p
cn:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	dt = jt
	goto co
cp:
	fk = m.G0
	du = fk - 16
	m.G0 = du
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = bB
	dv = fk
	dw = du
	goto cq
cr:
	m.StepsLeft = b - 1
	jw = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		fp = dv
		fq = ds
		fr = 0
		goto q
	}
	ae = jw
	goto cs
ct:
	fm = ae + 16
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if jz&32 != 0 {
		goto cy
	}
	fn = fm
cz:
	dx = fn
	goto cu
cy:
	jA = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = jA
	goto cz
cv:
	m.StepsLeft = b - 1
	Fn7335(m, ae, dx, dr, bB)
	a = m.M
	b = m.StepsLeft
	fo = 1
	jC = m.G1
	if jC == fo {
		fp = ae
		fq = dx
		fr = fo
		goto q
	}
	goto cw
cx:
	m.G0 = dw + 16
	fs = ae
	goto p
an:
	af = F
	goto ao
ap:
	ft = jP
	goto aq
ar:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 3) != 0 {
		goto cA
	}
	dC = bC
cB:
	kt = m.G1
	if kt == 0 {
		goto cC
	}
	bK = dC
cD:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(f == 4) != 0 {
		goto cE
	}
	dK = bK
cF:
	k6 = m.G1
	if k6 == 0 {
		a4 = dK
		cM = x
		cN = af
		cO = d
		cP = L
		cQ = y
		cR = t
		cS = u
		cT = v
		goto g
	}
	dL = dK
	goto as
cA:
	bD = 0
	jS = m.G1
	if jS == 2 {
		goto cG
	}
	bF = e
	fu = bD
	fv = bD
	fw = bD
cH:
	j1 = m.G1
	if j1 == 2 {
		goto cI
	}
	dz = bD
cJ:
	j8 = m.G1
	if j8 == 0 {
		goto cK
	}
	bG = fu
	bH = fv
	dB = fw
cL:
	ka = m.G1
	fx = 0
	if base.B2i32(ka == fx)|base.B2i32(dz == fx) != 0 {
		goto cM
	}
	bI = bF
cN:
	kd = m.G1
	ke = m.G1
	if ke != 0 {
		goto cO
	}
	fy = base.B2i32(bI == 2)
cP:
	if fy != 0 {
		goto cQ
	}
	fz = 1
cR:
	if fz != 0 {
		goto cS
	}
	fC = bG
cT:
	ki = m.G1
	if ki == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ks = m.G1
	if ks == 1 {
		g = bC
		h = x
		i = af
		j = d
		k = c
		l = L
		n = y
		o = e
		p = t
		q = u
		r = v
		s = 3
		goto a
	}
	dC = fF
	goto cB
cG:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 16
	jW = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(bE)))
	jY = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = jX
	fu = j0
	fv = jY
	fw = jZ
	goto cH
s:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = fE
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fD
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bG
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 16
	fF = 0
	goto r
cI:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	dz = j7
	goto cJ
cK:
	j9 = m.G0
	dA = j9 - 16
	m.G0 = dA
	bG = 2
	bH = dA + 15
	dB = dA
	goto cL
cM:
	m.StepsLeft = b - 1
	kb = Fn8321(m, bF, bH, 4561)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		fD = bF
		fE = 0
		goto s
	}
	bI = kb
	goto cN
cO:
	fy = bH
	goto cP
cQ:
	fz = kd
	goto cR
cS:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(dz == 1) != 0 {
		goto cV
	}
	fB = bG
cW:
	fC = fB
	goto cT
cV:
	m.StepsLeft = b - 1
	kg = Fn7450(m, bI)
	a = m.M
	b = m.StepsLeft
	fA = 1
	kh = m.G1
	if kh == fA {
		fD = bI
		fE = fA
		goto s
	}
	fB = kg
	goto cW
cU:
	m.G0 = dB + 16
	fF = fC
	goto r
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dC
	bK = c - -64
	goto cD
cE:
	bL = 0
	kv = m.G1
	if kv == 2 {
		goto cX
	}
	dD = 16938706
	bM = bK
	fG = bL
	dE = bL
	fH = bL
cY:
	kF = m.G1
	if kF == 2 {
		goto cZ
	}
	dF = bL
c0:
	kM = m.G1
	if kM == 0 {
		goto c1
	}
	dH = fG
	dI = fH
c2:
	kN = m.G1
	fJ = 0
	if base.B2i32(kN == fJ)|base.B2i32(dF == fJ) != 0 {
		goto c3
	}
	ag = dH
c4:
	kQ = m.G1
	if kQ == 0 {
		goto c5
	}
	dJ = dE
c6:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(dF == 1) != 0 {
		goto c7
	}
c8:
	kV = m.G1
	if kV == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k5 = m.G1
	if k5 == 1 {
		g = bK
		h = x
		i = af
		j = d
		k = c
		l = L
		n = y
		o = e
		p = t
		q = u
		r = v
		s = 4
		goto a
	}
	dK = fQ
	goto cF
cX:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 20
	kz = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(aF)))
	kB = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dD = kA
	bM = kE
	fG = kB
	dE = kC
	fH = kD
	goto cY
u:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = fP
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = dD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = fN
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = dI
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 20
	fQ = 0
	goto t
cZ:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	dF = kL
	goto c0
c1:
	fI = m.G0
	dG = fI - 16
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = bM
	dH = fI
	dI = dG
	goto c2
c3:
	m.StepsLeft = b - 1
	kO = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		fN = dH
		fO = dE
		fP = 0
		goto u
	}
	ag = kO
	goto c4
c5:
	fK = ag + 16
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if kR&32 != 0 {
		goto da
	}
	fL = fK
db:
	dJ = fL
	goto c6
da:
	kS = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = kS
	goto db
c7:
	m.StepsLeft = b - 1
	Fn7335(m, ag, dJ, dD, bM)
	a = m.M
	b = m.StepsLeft
	fM = 1
	kU = m.G1
	if kU == fM {
		fN = ag
		fO = dJ
		fP = fM
		goto u
	}
	goto c8
c9:
	m.G0 = dI + 16
	fQ = ag
	goto t
at:
	k8 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	V = base.B2i32(k8 == 0)
	goto au
av:
	if V != 0 {
		I = dL
		hb = x
		ev = V
		ar = L
		cl = y
		P = t
		Q = u
		R = v
		goto bc
	}
	la = base.B2i32(x == 0)
	if x == 0 {
		be = la
		av = x
		bf = V
		bg = d
		bh = L
		bi = y
		bj = e
		bk = t
		bl = u
		bm = v
		goto i
	}
	fR = x & 3
	if fR != 0 {
		be = fR
		av = x
		bf = V
		bg = d
		bh = L
		bi = y
		bj = e
		bk = t
		bl = u
		bm = v
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(x)))
	lb = base.B2i32(fS&31 != 12)
	if fS&31 != 12 {
		be = lb
		av = x
		bf = V
		bg = d
		bh = L
		bi = y
		bj = e
		bk = t
		bl = u
		bm = v
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(x+16)))
	fU = fT & -2
	dM = fU
	N = fU
	O = fT
	goto aw
ax:
	aH = dM
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = base.B2i32(aH == 17957480)
	if aH == 17957480 {
		fW = aH
		W = fV
		goto aC
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aH+52)))
	if dN != 0 {
		aH = dN
		goto dc
	}
	dO = dN
	dP = fV
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3913(m, N, 17957480)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		g = dO
		h = x
		i = N
		j = d
		k = c
		l = dP
		n = O
		o = e
		p = t
		q = u
		r = v
		s = 5
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fX = x + 20
	if O&1 == 0 {
		goto dd
	}
	ah = fX
de:
	if ah == 0 {
		eN = ah
		cU = x
		cV = N
		cW = f
		cX = d
		cY = c
		cZ = W
		c0 = O
		c1 = e
		c2 = t
		c3 = u
		c4 = v
		goto l
	}
	li = *(*int32)(unsafe.Add(a, uint32(ah)))
	if li == 10 {
		eN = ah
		cU = x
		cV = N
		cW = f
		cX = d
		cY = c
		cZ = W
		c0 = O
		c1 = e
		c2 = t
		c3 = u
		c4 = v
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ai == 0 {
		goto v
	}
	if ai&3 != 0 {
		goto v
	}
	aI = ai + 4
d:
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bN == 0 {
		goto df
	}
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if lj&8220 != 0 {
		goto dg
	}
	f0 = bN
dh:
	f1 = f0
di:
	aJ = ai
	aj = base.B2i32(f1 != e)
	goto aE
dd:
	lh = *(*int32)(unsafe.Add(a, uint32(fX)))
	ah = lh
	goto de
v:
	switch ai {
	case 0:
		aI = 18728596
		goto d
	default:
	case 2:
		goto dj
	case 6:
		goto dk
	}
	if ai&1 != 0 {
		goto dl
	}
	fY = 18730076
dm:
	aI = fY
	goto d
dk:
	aI = 18728592
	goto d
dj:
	aI = 18728588
	goto d
dl:
	fY = 18728524
	goto dm
df:
	f1 = 0
	goto di
dg:
	fZ = bN
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(fZ+20)))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	if lk&8220 != 0 {
		fZ = dQ
		goto dn
	}
	f0 = dQ
	goto dh
aF:
	f2 = ll
	goto aG
aH:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(f == 6) != 0 {
		goto do
	}
	dZ = aJ
dp:
	ml = m.G1
	if ml == 0 {
		gD = dZ
		gE = aj
		goto aP
	}
	bU = dZ
	goto aI
do:
	dR = 0
	ln = m.G1
	if ln == 2 {
		goto dq
	}
	bO = aJ
	bP = dR
	aK = dR
dr:
	lv = m.G1
	if lv == 2 {
		goto ds
	}
	S = dR
dt:
	lC = m.G1
	f3 = 0
	if base.B2i32(lC == f3)|base.B2i32(S == f3) != 0 {
		goto du
	}
	bQ = bO
dv:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(S == 1) != 0 {
		goto dw
	}
	z = bQ
dx:
	lI = m.G1
	if lI == 0 {
		goto dy
	}
	aL = bP
dz:
	lK = m.G1
	if aL != 0 {
		goto dA
	}
	f5 = 1
dB:
	if f5 != 0 {
		goto dC
	}
	ak = aL
dD:
	lO = m.G1
	if lO == 0 {
		goto dE
	}
	dU = aK
dF:
	lQ = m.G1
	if lQ|dU == 0 {
		goto dG
	}
	bR = dU
dH:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(S == 3) != 0 {
		goto dI
	}
	bS = ak
dJ:
	lU = m.G1
	if lU == 0 {
		goto dK
	}
	aM = bS
	dV = bR
dL:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(S == 4) != 0 {
		goto dM
	}
	aN = dV
dN:
	lY = m.G1
	if lY == 0 {
		goto dO
	}
	dW = aM
dP:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(S == 5) != 0 {
		goto dQ
	}
	dX = dW
dR:
	l6 = m.G1
	if dX != 0 {
		goto dS
	}
	f9 = 1
dT:
	if f9 == 0 {
		bT = z
		goto k
	}
	ga = dX
	gb = aN
dU:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(S == 6) != 0 {
		goto dV
	}
	gc = z
dW:
	bT = gc
k:
	ma = m.G1
	if ma == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mk = m.G1
	if mk == 1 {
		g = aJ
		h = aj
		i = N
		j = d
		k = c
		l = W
		n = O
		o = e
		p = t
		q = u
		r = v
		s = 6
		goto a
	}
	dZ = gd
	goto dp
dq:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 12
	lr = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(dS)))
	lt = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	bO = ls
	bP = lu
	aK = lt
	goto dr
b:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = aa
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = X
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = Z
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 12
	gd = 0
	goto w
ds:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	S = lB
	goto dt
du:
	dT = 0
	m.StepsLeft = b - 1
	lD = Fn8603(m, bO, 2865, dT, dT)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		X = bO
		Y = bP
		Z = aK
		aa = dT
		goto b
	}
	bQ = lD
	goto dv
dw:
	m.StepsLeft = b - 1
	lG = Fn7476(m, bQ)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	lH = m.G1
	if lH == f4 {
		X = bQ
		Y = bP
		Z = aK
		aa = f4
		goto b
	}
	z = lG
	goto dx
dy:
	m.StepsLeft = b - 1
	lJ = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	aL = lJ
	goto dz
dA:
	f5 = lK
	goto dB
dC:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(S == 2) != 0 {
		goto dY
	}
	f6 = aL
dZ:
	ak = f6
	goto dD
dY:
	m.StepsLeft = b - 1
	lM = Fn3511(m)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		X = z
		Y = aL
		Z = aK
		aa = 2
		goto b
	}
	f6 = lM
	goto dZ
dE:
	lP = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	dU = base.B2i32(lP != 1)
	goto dF
dG:
	m.StepsLeft = b - 1
	f7 = Fn3459(m, ak)
	a = m.M
	b = m.StepsLeft
	f8 = base.B2i32(f7 == 0)
	if f7 == 0 {
		aM = ak
		dV = f8
		goto dL
	}
	bR = f8
	goto dH
dI:
	m.StepsLeft = b - 1
	lS = Fn7432(m, z)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		X = z
		Y = ak
		Z = bR
		aa = 3
		goto b
	}
	bS = lS
	goto dJ
dK:
	if bS == 0 {
		ga = bS
		gb = bR
		goto dU
	}
	bT = z
	goto k
dM:
	m.StepsLeft = b - 1
	lW = Fn3464(m, z)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		X = z
		Y = aM
		Z = dV
		aa = 4
		goto b
	}
	aN = lW
	goto dN
dO:
	lZ = base.B2i32(aM == aN)
	if aM == aN {
		bT = z
		goto k
	}
	dW = lZ
	goto dP
dQ:
	m.StepsLeft = b - 1
	l4 = Fn7432(m, z)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		X = z
		Y = dW
		Z = aN
		aa = 5
		goto b
	}
	dX = l4
	goto dR
dS:
	f9 = l6
	goto dT
dV:
	m.StepsLeft = b - 1
	l8 = Fn7549(m, z)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		X = z
		Y = ga
		Z = gb
		aa = 6
		goto b
	}
	gc = l8
	goto dW
dX:
	gd = bT
	goto w
aJ:
	bV = 0
	mn = m.G1
	if mn == 2 {
		goto d0
	}
	bX = e
	ge = bV
	gf = bV
	gg = bV
d1:
	mw = m.G1
	if mw == 2 {
		goto d2
	}
	d0 = bV
d3:
	mD = m.G1
	if mD == 0 {
		goto d4
	}
	bY = ge
	bZ = gf
	d2 = gg
d5:
	mF = m.G1
	gh = 0
	if base.B2i32(mF == gh)|base.B2i32(d0 == gh) != 0 {
		goto d6
	}
	b0 = bX
d7:
	mI = m.G1
	mJ = m.G1
	if mJ != 0 {
		goto d8
	}
	gi = base.B2i32(b0 == 2)
d9:
	if gi != 0 {
		goto ea
	}
	gj = 1
eb:
	if gj != 0 {
		goto ec
	}
	gm = bY
ed:
	mN = m.G1
	if mN == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mX = m.G1
	if mX == 1 {
		g = bU
		h = aj
		i = N
		j = d
		k = c
		l = W
		n = O
		o = e
		p = t
		q = u
		r = v
		s = 7
		goto a
	}
	b2 = gq
	goto aK
d0:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 16
	mr = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = *(*int32)(unsafe.Add(a, uint32(bW)))
	mt = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = ms
	ge = mv
	gf = mt
	gg = mu
	goto d1
y:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = gp
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = gn
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = bY
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 16
	gq = 0
	goto x
d2:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	d0 = mC
	goto d3
d4:
	mE = m.G0
	d1 = mE - 16
	m.G0 = d1
	bY = 2
	bZ = d1 + 15
	d2 = d1
	goto d5
d6:
	m.StepsLeft = b - 1
	mG = Fn8321(m, bX, bZ, 4561)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		gn = bX
		gp = 0
		goto y
	}
	b0 = mG
	goto d7
d8:
	gi = bZ
	goto d9
ea:
	gj = mI
	goto eb
ec:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(d0 == 1) != 0 {
		goto ef
	}
	gl = bY
eg:
	gm = gl
	goto ed
ef:
	m.StepsLeft = b - 1
	mL = Fn7450(m, b0)
	a = m.M
	b = m.StepsLeft
	gk = 1
	mM = m.G1
	if mM == gk {
		gn = b0
		gp = gk
		goto y
	}
	gl = mL
	goto eg
ee:
	m.G0 = d2 + 16
	gq = gm
	goto x
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	b3 = c + 48
	goto aM
aN:
	b4 = 0
	m0 = m.G1
	if m0 == 2 {
		goto eh
	}
	d3 = 16938919
	b5 = b3
	gr = b4
	d4 = b4
	gs = b4
ei:
	na = m.G1
	if na == 2 {
		goto ej
	}
	d5 = b4
ek:
	nh = m.G1
	if nh == 0 {
		goto el
	}
	d7 = gr
	d8 = gs
em:
	ni = m.G1
	gu = 0
	if base.B2i32(ni == gu)|base.B2i32(d5 == gu) != 0 {
		goto en
	}
	al = d7
eo:
	nl = m.G1
	if nl == 0 {
		goto ep
	}
	d9 = d4
eq:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d5 == 1) != 0 {
		goto er
	}
es:
	nq = m.G1
	if nq == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nA = m.G1
	if nA == 1 {
		g = b3
		h = b2
		i = N
		j = d
		k = c
		l = W
		n = O
		o = e
		p = t
		q = u
		r = v
		s = 8
		goto a
	}
	gC = gB
	goto aO
eh:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 20
	m4 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	m6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	m7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	m9 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	d3 = m5
	b5 = m9
	gr = m6
	d4 = m7
	gs = m8
	goto ei
A:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = gA
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d3
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = d8
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 20
	gB = 0
	goto z
ej:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 4
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	d5 = ng
	goto ek
el:
	gt = m.G0
	d6 = gt - 16
	m.G0 = d6
	*(*int32)(unsafe.Add(a, uint32(d6)+12)) = b5
	d7 = gt
	d8 = d6
	goto em
en:
	m.StepsLeft = b - 1
	nj = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		gy = d7
		gz = d4
		gA = 0
		goto A
	}
	al = nj
	goto eo
ep:
	gv = al + 16
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if nm&32 != 0 {
		goto eu
	}
	gw = gv
ev:
	d9 = gw
	goto eq
eu:
	nn = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = nn
	goto ev
er:
	m.StepsLeft = b - 1
	Fn7335(m, al, d9, d3, b5)
	a = m.M
	b = m.StepsLeft
	gx = 1
	np = m.G1
	if np == gx {
		gy = al
		gz = d9
		gA = gx
		goto A
	}
	goto es
et:
	m.G0 = d8 + 16
	gB = al
	goto z
aQ:
	gF = 0
	B = d + 36
	D = d + 4
	goto aR
aT:
	gJ = *(*int32)(unsafe.Add(a, uint32(B)))
	b7 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = 0
	ea = base.B2i32(b7&8192 == gK)
	if ea == gK {
		goto ew
	}
	nD = *(*int32)(unsafe.Add(a, uint32(gJ+12)))
	eb = nD
ex:
	gL = base.B2i32(eb <= A)
	if eb <= A {
		a4 = b6
		cM = A
		cN = gL
		cO = d
		cP = ea
		cQ = B
		cR = b7
		cS = ab
		cT = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	b8 = c + 32
	am = gL
	an = ea
	ec = b7
	goto aU
ew:
	eb = int32(uint32(b7)>>15) & 127
	goto ex
aV:
	b9 = 0
	nF = m.G1
	if nF == 2 {
		goto ey
	}
	ed = 16993787
	ca = b8
	gM = b9
	ee = b9
	gN = b9
ez:
	nP = m.G1
	if nP == 2 {
		goto eA
	}
	ef = b9
eB:
	nW = m.G1
	if nW == 0 {
		goto eC
	}
	eh = gM
	ei = gN
eD:
	nX = m.G1
	gP = 0
	if base.B2i32(nX == gP)|base.B2i32(ef == gP) != 0 {
		goto eE
	}
	ao = eh
eF:
	n0 = m.G1
	if n0 == 0 {
		goto eG
	}
	ej = ee
eH:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(ef == 1) != 0 {
		goto eI
	}
eJ:
	n5 = m.G1
	if n5 == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	of = m.G1
	if of == 1 {
		g = b8
		h = A
		i = am
		j = d
		k = c
		l = an
		n = B
		o = e
		p = ec
		q = ab
		r = D
		s = 9
		goto a
	}
	G = gW
	goto aW
ey:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 20
	nJ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	nL = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ed = nK
	ca = nO
	gM = nL
	ee = nM
	gN = nN
	goto ez
C:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = gV
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ed
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gU
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = ei
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 20
	gW = 0
	goto B
eA:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	ef = nV
	goto eB
eC:
	gO = m.G0
	eg = gO - 16
	m.G0 = eg
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = ca
	eh = gO
	ei = eg
	goto eD
eE:
	m.StepsLeft = b - 1
	nY = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		gT = eh
		gU = ee
		gV = 0
		goto C
	}
	ao = nY
	goto eF
eG:
	gQ = ao + 16
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if n1&32 != 0 {
		goto eL
	}
	gR = gQ
eM:
	ej = gR
	goto eH
eL:
	n2 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = n2
	goto eM
eI:
	m.StepsLeft = b - 1
	Fn7335(m, ao, ej, ed, ca)
	a = m.M
	b = m.StepsLeft
	gS = 1
	n4 = m.G1
	if n4 == gS {
		gT = ao
		gU = ej
		gV = gS
		goto C
	}
	goto eJ
eK:
	m.G0 = ei + 16
	gW = ao
	goto B
aX:
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+1)))
	if oh&32 != 0 {
		goto eN
	}
	oi = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	gX = oi
eO:
	T = *(*int32)(unsafe.Add(a, uint32(gX+A<<2)))
	if T == 0 {
		bn = T
		c6 = A
		c7 = am
		c8 = f
		c9 = d
		da = c
		db = an
		dc = B
		dd = e
		de = G
		df = ab
		dg = D
		goto j
	}
	if T&3 != 0 {
		bn = T
		c6 = A
		c7 = am
		c8 = f
		c9 = d
		da = c
		db = an
		dc = B
		dd = e
		de = G
		df = ab
		dg = D
		goto j
	}
	oj = *(*int32)(unsafe.Add(a, uint32(T)))
	if oj&31 != 12 {
		bn = T
		c6 = A
		c7 = am
		c8 = f
		c9 = d
		da = c
		db = an
		dc = B
		dd = e
		de = G
		df = ab
		dg = D
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(T+16)))
	gZ = gY & -2
	cb = T
	el = gZ
	cc = gZ
	cd = gY
	goto aY
eN:
	gX = ek + 12
	goto eO
aZ:
	ce = el
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 17957544 {
		g0 = ce
		goto a4
	}
	em = *(*int32)(unsafe.Add(a, uint32(ce+52)))
	if em != 0 {
		ce = em
		goto eP
	}
	en = em
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3913(m, cc, 17957544)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		g = cb
		h = A
		i = en
		j = d
		k = c
		l = cc
		n = B
		o = e
		p = G
		q = cd
		r = D
		s = 10
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	g1 = cb + 20
	if cd&1 == 0 {
		goto eQ
	}
	eo = g1
eR:
	ep = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	if ep&1 != 0 {
		goto eS
	}
	m.StepsLeft = b - 1
	oq = Fn7835(m, ep)
	a = m.M
	b = m.StepsLeft
	g2 = oq
eT:
	or = *(*int32)(unsafe.Add(a, uint32(D)))
	g3 = 8
	os = *(*int32)(unsafe.Add(a, uint32(d+g3)))
	ot = *(*int32)(unsafe.Add(a, uint32(eo+g3)))
	cf = ot
	aS = g2
	ap = or
	aq = os
	goto a6
eQ:
	op = *(*int32)(unsafe.Add(a, uint32(g1)))
	eo = op
	goto eR
eS:
	g2 = ep<<8 | 14
	goto eT
a7:
	ov = m.G1
	if ov == 2 {
		goto eU
	}
	H = aS
	eq = cf
	aT = G
	er = aq
eV:
	oE = m.G1
	if oE == 2 {
		goto eW
	}
	aU = 0
eX:
	oL = m.G1
	if oL == 0 {
		goto eY
	}
	aV = H
eZ:
	oP = m.G1
	g5 = 0
	if base.B2i32(oP == g5)|base.B2i32(aU == g5) != 0 {
		goto e0
	}
e1:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(aU == 1) != 0 {
		goto e2
	}
	g8 = aV
e3:
	es = g8
e4:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(aU == 2) != 0 {
		goto e5
	}
	et = es
e6:
	oY = m.G1
	if oY == 0 {
		goto e7
	}
	ch = et
D:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(aU == 3) != 0 {
		goto e8
	}
e9:
	o1 = m.G1
	if o1 == 0 {
		goto fa
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pb = m.G1
	if pb == 1 {
		g = cf
		h = A
		i = aS
		j = d
		k = c
		l = ap
		n = B
		o = e
		p = G
		q = aq
		r = D
		s = 11
		goto a
	}
	aW = g9
	goto a8
eU:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 16
	oz = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(oz)))
	oA = *(*int32)(unsafe.Add(a, uint32(cg)))
	oB = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	H = oA
	eq = oB
	aT = oC
	er = oD
	goto eV
e:
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = cj
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 4
	o7 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ci
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = er
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 16
	g9 = 0
	goto E
eW:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	aU = oK
	goto eX
eY:
	switch H {
	case 0:
		es = H
		goto e4
	default:
	case 2:
		goto fb
	}
	if H&255 != 14 {
		goto fc
	}
fd:
	m.StepsLeft = b - 1
	oN = Fn7836(m, H)
	a = m.M
	b = m.StepsLeft
	g4 = oN
fe:
	aV = g4
	goto eZ
fb:
	m.StepsLeft = b - 1
	oO = Fn7820(m, ap)
	a = m.M
	b = m.StepsLeft
	g4 = oO
	goto fe
fc:
	if H&3 != 0 {
		ch = H
		goto D
	}
	oM = *(*int32)(unsafe.Add(a, uint32(H)))
	if oM&31 != 20 {
		ch = H
		goto D
	}
	goto fd
e0:
	g6 = 1
	m.StepsLeft = b - 1
	oQ = Fn7455(m, aT, 16942521, g6)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == g6 {
		ci = aV
		cj = 0
		goto e
	}
	goto e1
e2:
	m.StepsLeft = b - 1
	oT = Fn7523(m, aT, aV)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	oU = m.G1
	if oU == g7 {
		ci = aV
		cj = g7
		goto e
	}
	g8 = oT
	goto e3
e5:
	m.StepsLeft = b - 1
	oW = Fn3843(m, eq, aT, er)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		ci = es
		cj = 2
		goto e
	}
	et = oW
	goto e6
e7:
	g9 = et
	goto E
e8:
	m.StepsLeft = b - 1
	Fn3890(m, ch, 20)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		ci = ch
		cj = 3
		goto e
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	ha = 1
	m.StepsLeft = b - 1
	pd = Fn7455(m, aW, 16939087, ha)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == ha {
		g = aW
		h = A
		i = aS
		j = d
		k = c
		l = ap
		n = B
		o = e
		p = G
		q = aq
		r = D
		s = 12
		goto a
	}
	eu = pd
	goto ba
bb:
	b6 = aW
	A = A + 1
	gG = eu
	gH = ap
	gI = G
	ab = aq
	goto aS
bd:
	ph = *(*int32)(unsafe.Add(a, _consts[52]))
	cm = ph
	goto be
bf:
	pj = m.G1
	if pj == 2 {
		goto ff
	}
	cn = I
	ew = cm
fg:
	pq = m.G1
	pr = m.G1
	if pr == 2 {
		goto fh
	}
	hd = 0
fi:
	if base.B2i32(pq == 0)|base.B2i32(hd == 0) != 0 {
		goto fj
	}
	he = cn
fk:
	pA = m.G1
	if pA == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pK = m.G1
	if pK == 1 {
		g = I
		h = cm
		i = ev
		j = d
		k = c
		l = ar
		n = cl
		o = e
		p = P
		q = Q
		r = R
		s = 13
		goto a
	}
	co = hg
	goto bg
ff:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 8
	pn = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(hc)))
	pp = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	cn = po
	ew = pp
	goto fg
fm:
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = 0
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 4
	pG = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = cn
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = ew
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 8
	hg = 0
	goto F
fh:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	hd = px
	goto fi
fj:
	m.StepsLeft = b - 1
	py = Fn8376(m, cn, ew, 2)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		goto fm
	}
	he = py
	goto fk
fl:
	hg = he
	goto F
bh:
	hh = base.B2i32(co != 2)
	if hh == 0 {
		goto fn
	}
	hi = co
fo:
	cp = hi
	cq = hh
	goto bi
fn:
	pM = *(*int32)(unsafe.Add(a, uint32(d)))
	hi = pM
	goto fo
bj:
	cr = 0
	pO = m.G1
	if pO == 2 {
		goto fp
	}
	ct = e
	hj = cr
	hk = cr
	hl = cr
fq:
	pX = m.G1
	if pX == 2 {
		goto fr
	}
	ex = cr
fs:
	p4 = m.G1
	if p4 == 0 {
		goto ft
	}
	cu = hj
	cv = hk
	ez = hl
fu:
	p6 = m.G1
	hm = 0
	if base.B2i32(p6 == hm)|base.B2i32(ex == hm) != 0 {
		goto fv
	}
	cw = ct
fw:
	p9 = m.G1
	qa = m.G1
	if qa != 0 {
		goto fx
	}
	hn = base.B2i32(cw == 2)
fy:
	if hn != 0 {
		goto fz
	}
	ho = 1
fA:
	if ho != 0 {
		goto fB
	}
	hr = cu
fC:
	qe = m.G1
	if qe == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	qo = m.G1
	if qo == 1 {
		g = I
		h = cp
		i = cq
		j = d
		k = c
		l = ar
		n = cl
		o = e
		p = P
		q = Q
		r = R
		s = 14
		goto a
	}
	U = hu
	goto bk
fp:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 16
	pS = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(pS)))
	pT = *(*int32)(unsafe.Add(a, uint32(cs)))
	pU = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	pW = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ct = pT
	hj = pW
	hk = pU
	hl = pV
	goto fq
H:
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = ht
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 4
	qk = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = hs
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = cu
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 16
	hu = 0
	goto G
fr:
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 - 4
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	ex = p3
	goto fs
ft:
	p5 = m.G0
	ey = p5 - 16
	m.G0 = ey
	cu = 2
	cv = ey + 15
	ez = ey
	goto fu
fv:
	m.StepsLeft = b - 1
	p7 = Fn8321(m, ct, cv, 4561)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		hs = ct
		ht = 0
		goto H
	}
	cw = p7
	goto fw
fx:
	hn = cv
	goto fy
fz:
	ho = p9
	goto fA
fB:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(ex == 1) != 0 {
		goto fE
	}
	hq = cu
fF:
	hr = hq
	goto fC
fE:
	m.StepsLeft = b - 1
	qc = Fn7450(m, cw)
	a = m.M
	b = m.StepsLeft
	hp = 1
	qd = m.G1
	if qd == hp {
		hs = cw
		ht = hp
		goto H
	}
	hq = qc
	goto fF
fD:
	m.G0 = ez + 16
	hu = hr
	goto G
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	cy = c + 16
	goto bm
bn:
	cz = 0
	qr = m.G1
	if qr == 2 {
		goto fG
	}
	eA = 16991039
	cA = cy
	hv = cz
	eB = cz
	hw = cz
fH:
	qB = m.G1
	if qB == 2 {
		goto fI
	}
	eC = cz
fJ:
	qI = m.G1
	if qI == 0 {
		goto fK
	}
	eE = hv
	eF = hw
fL:
	qJ = m.G1
	hy = 0
	if base.B2i32(qJ == hy)|base.B2i32(eC == hy) != 0 {
		goto fM
	}
	as = eE
fN:
	qM = m.G1
	if qM == 0 {
		goto fO
	}
	eG = eB
fP:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(eC == 1) != 0 {
		goto fQ
	}
fR:
	qR = m.G1
	if qR == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	q1 = m.G1
	if q1 == 1 {
		g = I
		h = cy
		i = cq
		j = d
		k = c
		l = ar
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 15
		goto a
	}
	ac = hF
	goto bo
fG:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 20
	qv = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(qv)))
	qw = *(*int32)(unsafe.Add(a, uint32(aX)))
	qx = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	qz = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	qA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	eA = qw
	cA = qA
	hv = qx
	eB = qy
	hw = qz
	goto fH
J:
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = hE
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 4
	qX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = hC
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = eF
	qY = m.G2
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = q0 + 20
	hF = 0
	goto I
fI:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	eC = qH
	goto fJ
fK:
	hx = m.G0
	eD = hx - 16
	m.G0 = eD
	*(*int32)(unsafe.Add(a, uint32(eD)+12)) = cA
	eE = hx
	eF = eD
	goto fL
fM:
	m.StepsLeft = b - 1
	qK = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		hC = eE
		hD = eB
		hE = 0
		goto J
	}
	as = qK
	goto fN
fO:
	hz = as + 16
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if qN&32 != 0 {
		goto fT
	}
	hA = hz
fU:
	eG = hA
	goto fP
fT:
	qO = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = qO
	goto fU
fQ:
	m.StepsLeft = b - 1
	Fn7335(m, as, eG, eA, cA)
	a = m.M
	b = m.StepsLeft
	hB = 1
	qQ = m.G1
	if qQ == hB {
		hC = as
		hD = eG
		hE = hB
		goto J
	}
	goto fR
fS:
	m.G0 = eF + 16
	hF = as
	goto I
bp:
	q3 = *(*int32)(unsafe.Add(a, _consts[53]))
	cB = q3
	goto bq
br:
	q5 = m.G1
	if q5 == 2 {
		goto fV
	}
	cC = I
	eH = cB
fW:
	rc = m.G1
	rd = m.G1
	if rd == 2 {
		goto fX
	}
	hH = 0
fY:
	if base.B2i32(rc == 0)|base.B2i32(hH == 0) != 0 {
		goto fZ
	}
	hI = cC
f0:
	rm = m.G1
	if rm == 0 {
		goto f1
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rw = m.G1
	if rw == 1 {
		g = I
		h = ac
		i = cB
		j = d
		k = c
		l = ar
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 16
		goto a
	}
	at = hK
	goto bs
fV:
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 - 8
	q9 = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = *(*int32)(unsafe.Add(a, uint32(hG)))
	rb = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	cC = ra
	eH = rb
	goto fW
f2:
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = 0
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 4
	rs = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = cC
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = eH
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 8
	hK = 0
	goto K
fX:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	hH = rj
	goto fY
fZ:
	m.StepsLeft = b - 1
	rk = Fn8376(m, cC, eH, 2)
	a = m.M
	b = m.StepsLeft
	rl = m.G1
	if rl == 1 {
		goto f2
	}
	hI = rk
	goto f0
f1:
	hK = hI
	goto K
bt:
	ry = *(*int32)(unsafe.Add(a, _consts[54]))
	cD = ry
	goto bu
bv:
	rA = m.G1
	if rA == 2 {
		goto f3
	}
	cE = I
	eI = cD
f4:
	rH = m.G1
	rI = m.G1
	if rI == 2 {
		goto f5
	}
	hM = 0
f6:
	if base.B2i32(rH == 0)|base.B2i32(hM == 0) != 0 {
		goto f7
	}
	hN = cE
f8:
	rR = m.G1
	if rR == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	r1 = m.G1
	if r1 == 1 {
		g = I
		h = ac
		i = at
		j = d
		k = c
		l = cD
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 17
		goto a
	}
	cF = hP
	goto bw
f3:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 8
	rE = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(rE)))
	rF = *(*int32)(unsafe.Add(a, uint32(hL)))
	rG = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	cE = rF
	eI = rG
	goto f4
ga:
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = 0
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 4
	rX = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = cE
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = eI
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 8
	hP = 0
	goto L
f5:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 4
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	hM = rO
	goto f6
f7:
	m.StepsLeft = b - 1
	rP = Fn8376(m, cE, eI, 2)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		goto ga
	}
	hN = rP
	goto f8
f9:
	hP = hN
	goto L
bx:
	r3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aZ = r4
	a0 = r3
	goto by
bz:
	r6 = m.G1
	if r6 == 2 {
		goto gb
	}
	J = at
	eJ = cF
	a1 = ac
	eK = aZ
gc:
	sf = m.G1
	if sf == 2 {
		goto gd
	}
	a2 = 0
ge:
	sm = m.G1
	if sm == 0 {
		goto gf
	}
	a3 = J
gg:
	sq = m.G1
	hR = 0
	if base.B2i32(sq == hR)|base.B2i32(a2 == hR) != 0 {
		goto gh
	}
gi:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(a2 == 1) != 0 {
		goto gj
	}
	hU = a3
gk:
	eL = hU
gl:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(a2 == 2) != 0 {
		goto gm
	}
	eM = eL
gn:
	sz = m.G1
	if sz == 0 {
		goto gp
	}
	cH = eM
M:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(a2 == 3) != 0 {
		goto gq
	}
gr:
	sC = m.G1
	if sC == 0 {
		goto gs
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sM = m.G1
	if sM == 1 {
		g = cF
		h = ac
		i = at
		j = aZ
		k = c
		l = a0
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 18
		goto a
	}
	cL = hV
	goto bA
gb:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 16
	sa = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(sa)))
	sb = *(*int32)(unsafe.Add(a, uint32(cG)))
	sc = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	se = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	J = sb
	eJ = sc
	a1 = sd
	eK = se
	goto gc
f:
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = cJ
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 4
	sI = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cI
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = eK
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 16
	hV = 0
	goto N
gd:
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si - 4
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	a2 = sl
	goto ge
gf:
	switch J {
	case 0:
		eL = J
		goto gl
	default:
	case 2:
		goto gt
	}
	if J&255 != 14 {
		goto gu
	}
gv:
	m.StepsLeft = b - 1
	so = Fn7836(m, J)
	a = m.M
	b = m.StepsLeft
	hQ = so
gw:
	a3 = hQ
	goto gg
gt:
	m.StepsLeft = b - 1
	sp = Fn7820(m, a0)
	a = m.M
	b = m.StepsLeft
	hQ = sp
	goto gw
gu:
	if J&3 != 0 {
		cH = J
		goto M
	}
	sn = *(*int32)(unsafe.Add(a, uint32(J)))
	if sn&31 != 20 {
		cH = J
		goto M
	}
	goto gv
gh:
	hS = 1
	m.StepsLeft = b - 1
	sr = Fn7455(m, a1, 16942521, hS)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == hS {
		cI = a3
		cJ = 0
		goto f
	}
	goto gi
gj:
	m.StepsLeft = b - 1
	su = Fn7523(m, a1, a3)
	a = m.M
	b = m.StepsLeft
	hT = 1
	sv = m.G1
	if sv == hT {
		cI = a3
		cJ = hT
		goto f
	}
	hU = su
	goto gk
gm:
	m.StepsLeft = b - 1
	sx = Fn3843(m, eJ, a1, eK)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		cI = eL
		cJ = 2
		goto f
	}
	eM = sx
	goto gn
gp:
	hV = eM
	goto N
gq:
	m.StepsLeft = b - 1
	Fn3890(m, cH, 20)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		cI = cH
		cJ = 3
		goto f
	}
	goto gr
gs:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	hW = 1
	m.StepsLeft = b - 1
	sO = Fn7455(m, cL, 16939087, hW)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == hW {
		g = cL
		h = ac
		i = at
		j = aZ
		k = c
		l = a0
		n = U
		o = e
		p = P
		q = Q
		r = R
		s = 19
		goto a
	}
	hX = sO
	goto bC
bD:
	m.G0 = c + 80
	m.StepsLeft = b
	return a4
bE:
	m.StepsLeft = b - 1
	Fn3914(m, au, 16823119)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == 1 {
		g = au
		h = a5
		i = a6
		j = a7
		k = c
		l = a8
		n = a9
		o = ba
		p = bb
		q = bc
		r = bd
		s = 20
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn3914(m, av, 16823062)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		g = be
		h = av
		i = bf
		j = bg
		k = c
		l = bh
		n = bi
		o = bj
		p = bk
		q = bl
		r = bm
		s = 21
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	sY = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = sY
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3887(m, c5, 16823026, 0)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		g = c5
		h = cU
		i = cV
		j = cX
		k = cY
		l = cZ
		n = c0
		o = c1
		p = c2
		q = c3
		r = c4
		s = 22
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	Fn3914(m, bn, 16778268)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		g = bn
		h = c6
		i = c7
		j = c9
		k = da
		l = db
		n = dc
		o = dd
		p = de
		q = df
		r = dg
		s = 23
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ei, ej, ek, el, em, d, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, aG, x, aH, bj, bk, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, eC, eD, eE, eF, eG, eH, eI, aI, eJ, cx, cy int32
	var cz, cA, bl, aJ, cB, e, B, F, eK, cC, bm, eL, cD, cE, cF, cG int32
	var aK, aL, aM, c, S, ah, cH, cI, ai, eM, bn, bo, t, aN, eN, bp int32
	var y, eO, j, aj, ak, cJ, eP, bq, cK, eQ, eR, br, eS, cL, aO, bs int32
	var cM, eT, cN, bt, bu, cO, al, am, cP, eU, eV, an, eW, eX, u, eY int32
	var z, k, T, eZ, e0, e1, bv, I, cQ, e2, ao, cR, cS, ap, bw, bx int32
	var by, aP, aq, ar, bz, C, J, U, e3, e4, cT, bA, V, as, e5, bB int32
	var bC, bD, cU, bE, aQ, e6, bF, aR, aS, aT, cV, aU, at, au, e7, cW int32
	var e8, cX, aV, e9, fa, fb, fc, fd, bG, fe, ff, fg, aW, cY, cZ, fh int32
	var fi, fj, fk, fl, fm, fn, c0, fo, fp, aX, bH, aY, fq, c1, c2, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, bI, fA, fB, fC, fD, fE, fF, aZ int32
	var av, fG, bJ, fH, fI, fJ, fK, fL, W, fM, fN, fO, fP, fQ, fR, K int32
	var a0, bK, a1, c3, c4, fS, fT, fU, fV, fW, fX, fY, c5, fZ, f0, c6 int32
	var a2, h, f1, c7, c8, f2, c9, bL, bM, bN, f3, da, f4, f5, bO, f6 int32
	var f7, f8, bP, f9, ga, gb, gc, gd, ge, gf, X, gg, gh, gi, db, dc int32
	var gj, dd, gk, gl, a3, gm, a4, gn, de, a5, gp, bQ, Y, df, dg, dh int32
	var di, bR, dj, dk, dl, bS, dm, dn, gq, aw, do, dp, dq, a6, a7, gr int32
	var bT, dr, ds, dt, bU, bV, gs, bW, gt, gu, gv, gw, gx, Z, gy, gz int32
	var gA, gB, gC, gD, L, a8, bX, a9, du, dv, gE, gF, gG, gH, gI, gJ int32
	var gK, dw, gL, gM, dx, ba, i, gN, dy, gO, dz, bY, bZ, dA, gP, dB int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, aa, g2, g3, g4 int32
	var g5, g6, g7, bb, g8, bc, g9, dC, bd, ha, b0, ab, dD, dE, dF, dG int32
	var b1, dH, dI, dJ, b2, dK, dL, hb, ax, dM, dN, dO, ac, hc, hd, ay int32
	var dP, he, hf, az, hg, hh, v, hi, A, l, ad, hj, hk, hl, b3, N int32
	var dQ, hm, aA, dR, dS, aB, b4, b5, b6, be, aC, aD, b7, D, O, ae int32
	var hn, ho, dT, dU, dV, dW, n, w, o, p, q, hp, af, dX, dY, dZ int32
	var d0, hq, d1, hr, hs, b8, d2, ht, hu, b9, hv, d3, bf, ca, d4, hw int32
	var d5, cb, cc, d6, aE, d7, d8, d9, ea, G, H, P, Q, E, hx, eb int32
	var bg, cd, ce, hy, hz, ec, cf, hA, cg, ch, ci, cj, ck, hB, hC, hD int32
	var hE, hF, hG, f, hH, hI, hJ int32
	var hK, ed, g, ee, bh, hL, ef, eg, cl, aF, bi, ag, r, eh, R, cm int64
	_, _ = fr, gQ
	s = 0
	ei = m.G1
	if ei == 2 {
		goto D
	}
	aG = l0
	x = l1
	aH = l2
	bj = l3
	bk = l4
	cn = s
	co = s
	cp = s
	cq = s
	cr = s
	cs = s
	ct = s
	cu = s
	cv = s
	cw = s
	ed = 0
E:
	eC = m.G1
	if eC == 2 {
		goto F
	}
	aI = s
G:
	eJ = m.G1
	if eJ == 0 {
		goto H
	}
	bl = bj
	aJ = cn
	cB = co
	e = cr
	B = cs
	F = ct
I:
	eK = m.G1
	if eK == 0 {
		goto J
	}
	cD = bl
	cE = aJ
	cF = cB
	cG = cq
	aK = cu
	aL = cv
	aM = cw
K:
	c = aH
	S = cD
	ah = cE
	cH = cF
	cI = cp
	ai = cG
	g = ed
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = m.G1
	if eM == 0 {
		goto M
	}
	bo = ah
	t = cH
	aN = cI
N:
	eN = m.G1
	if eN == 0 {
		goto O
	}
	bp = bo
	y = aN
P:
	eO = m.G1
	if eO == 0 {
		goto Q
	}
	aU = S
	at = bp
	au = ai
	bh = g
R:
	e7 = m.G1
	if aU != 0 {
		goto S
	}
	cW = 1
T:
	if cW != 0 {
		goto U
	}
	aF = bh
V:
	fF = m.G1
	if fF == 0 {
		goto W
	}
	aZ = aU
	av = t
X:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(aI == 1) != 0 {
		goto Y
	}
	dd = aZ
Z:
	gk = m.G1
	if gk == 0 {
		goto aa
	}
	dp = dd
	dq = at
	a6 = av
	a7 = au
	bi = aF
ab:
	gr = m.G1
	if gr == 0 {
		goto ac
	}
	bU = dp
	bV = dq
ad:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(aI == 2) != 0 {
		goto ae
	}
af:
	g6 = m.G1
	if g6 == 0 {
		goto ag
	}
	dN = bV
	dO = a6
	ac = a7
	ag = bi
ah:
	hc = m.G1
	if hc == 0 {
		goto ai
	}
	dT = c
	dU = dN
	dV = dO
	dW = y
aj:
	n = dT
	w = dU
	o = dV
	p = dW
	q = ac
	r = ag
a:
	hp = m.G1
	if hp == 0 {
		goto ak
	}
	af = n
	dX = w
	dY = o
	dZ = p
	d0 = q
	eh = r
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	d7 = af
	d8 = dX
	d9 = dY
	ea = dZ
an:
	G = d7
	H = d8
	P = d9
	Q = ea
	E = d0
	R = eh
b:
	hx = m.G1
	if hx == 0 {
		goto ao
	}
ap:
	bg = G
	cd = H
	ce = E
k:
	hy = m.G1
	if hy == 0 {
		goto aq
	}
	ec = cd
ar:
	cf = ec
l:
	hA = m.G1
	if hA == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 68
	em = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	er = *(*int32)(unsafe.Add(a, uint32(d)+20))
	es = *(*int32)(unsafe.Add(a, uint32(d)+24))
	et = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hK = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+60))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = en
	x = eB
	aH = eo
	bj = ep
	bk = eq
	cn = er
	co = es
	cp = et
	cq = eu
	cr = ev
	cs = ew
	ct = ex
	cu = ey
	cv = ez
	cw = eA
	ed = hK
	goto E
i:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = ck
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ci
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cj
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cm
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aM
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 68
	m.StepsLeft = b
	return 0
F:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aI = eI
	goto G
H:
	cx = m.G0
	cy = cx - 32
	m.G0 = cy
	cz = aH + bj
	cA = cz - 1
	bl = base.B2i32(uint32(cA) <= uint32(aH))
	aJ = 0
	cB = cx
	e = cA
	B = cy
	F = cz
	goto I
J:
	if bl != 0 {
		cf = aJ
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aG)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	eL = base.B2i32(bm == 0)
	if bm == 0 {
		cf = aJ
		goto l
	}
	cD = bm
	cE = 1
	cF = eL
	cG = cC
	aK = x + 4
	aL = x + 8
	aM = x + 24
	goto K
M:
	bn = ai + 1
	if bk == 0 {
		goto at
	}
	if S&255 == 32 {
		goto au
	}
	if !(uint32(base.I32_extend8_s(S)-14) <= 4294967290) {
		bg = c
		cd = ah
		ce = bn
		goto k
	}
at:
	bo = 0
	t = bn
	aN = ah & 1
	goto N
au:
	bg = c
	cd = ah
	ce = bn
	goto k
O:
	if aN != 0 {
		bp = 1
		y = base.B2i32(S&255 == 37)
		goto P
	}
	G = c
	H = bo
	P = t
	Q = aN
	E = t
	R = g
	goto b
Q:
	if y == 0 {
		goto av
	}
	j = ai + 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	ak = aj - 69
	switch ak {
	case 0:
		goto aw
	case 1:
		dN = ak
		dO = t
		ac = j
		ag = g
		goto ah
	default:
	case 32:
		goto ax
	case 33:
		af = c
		dX = ak
		dY = t
		dZ = y
		d0 = j
		eh = g
		goto al
	case 43:
		dp = aj
		dq = ak
		a6 = t
		a7 = j
		bi = g
		goto ab
	case 47:
		goto ay
	}
	cT = base.B2i32(aj&248 != 48)
	if aj&248 != 48 {
		bF = aj
		aR = 1
		aS = cT
		aT = j
		goto m
	}
	bA = 3
	V = t
	as = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(e5)+uint32(_consts[55]))))
	if bB == -1 {
		bE = V
		aQ = as
		goto o
	}
	if 7 < bB {
		bE = V
		aQ = as
		goto o
	}
	bC = V + 1
	bD = as<<3 + bB
	if bA < 0 {
		V = bC
		as = bD
		goto n
	}
	cU = bA - 1
	if cU != 0 {
		bA = cU
		V = bC
		as = bD
		goto n
	}
	bE = bC
	aQ = bD
o:
	*(*int32)(unsafe.Add(a, uint32(B+28))) = bE - t
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bF = aQ
	aR = base.B2i32(aQ&255 != 0)
	aS = cT
	aT = j + e6 - 1
m:
	cV = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		G = c
		H = aR
		P = cV
		Q = aS
		E = aT
		R = g
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bF)
	G = c + 1
	H = aR
	P = cV
	Q = aS
	E = aT
	R = g
	goto b
ay:
	ee = *(*int64)(unsafe.Add(a, uint32(aM)))
	aU = base.B2i32(ee != 0)
	at = ak
	au = j
	bh = ee
	goto R
av:
	bF = S
	aR = bp
	aS = y
	aT = t
	goto m
aw:
	am = *(*int32)(unsafe.Add(a, _consts[56]))
	cP = am + 16
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if eU&32 != 0 {
		goto az
	}
	an = cP
aA:
	eW = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		n = c
		w = am
		o = eW
		p = y
		q = j
		r = g
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(am+12)))
	u = eX + an
	eY = base.B2i32(uint32(u) <= uint32(an))
	if uint32(u) <= uint32(an) {
		n = c
		w = am
		o = eY
		p = u
		q = j
		r = g
		goto a
	}
	z = c
	k = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch T - 46 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	eZ = base.B2i32(T == 0)
	if T == 0 {
		n = z
		w = T
		o = eZ
		p = u
		q = j
		r = g
		goto a
	}
aE:
	if uint32(e) <= uint32(z) {
		C = z
		J = k
		U = T
		goto c
	}
	if uint32(u) <= uint32(k) {
		C = z
		J = k
		U = T
		goto c
	}
	ao = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = k + ao
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if cS == 0 {
		goto p
	}
	if cS == 47 {
		goto p
	}
	ap = ao + 1
	bw = ap + k
	bx = z + ap
	if uint32(e) <= uint32(bx) {
		by = ap
		aP = bx
		aq = bw
		goto q
	}
	if uint32(bw) < uint32(u) {
		ao = ap
		goto aF
	}
	by = ap
	aP = bx
	aq = bw
q:
	if uint32(aq) <= uint32(k) {
		bz = by
		goto r
	}
	ar = aq - k
	if ar == 0 {
		bz = ar
		goto r
	}
	base.MemoryCopy(m, aP-ar, k, ar)
	bz = ar
r:
	C = aP
	J = aq
	U = bz
c:
	e3 = base.B2i32(uint32(e) <= uint32(C))
	if uint32(e) <= uint32(C) {
		n = C
		w = U
		o = e3
		p = u
		q = j
		r = g
		goto a
	}
	e4 = base.B2i32(uint32(J) < uint32(u))
	if uint32(J) < uint32(u) {
		z = C
		k = J
		goto aB
	}
	n = C
	w = U
	o = e4
	p = u
	q = j
	r = g
	goto a
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if cJ != 0 {
		goto aG
	}
	bq = *(*int32)(unsafe.Add(a, _consts[56]))
	cK = bq + 16
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if eQ&32 != 0 {
		goto aH
	}
	br = cK
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	cL = br + eS
	aO = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = cL + aO
	if uint32(bs) <= uint32(br) {
		goto aK
	}
	cM = aO - 1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cL))))
	if eT != 47 {
		aO = cM
		goto aJ
	}
aK:
	cN = 0 - aO
	*(*int32)(unsafe.Add(a, uint32(aK))) = cN
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	bt = cN
	bu = bs
aL:
	cO = F - c
	if uint32(F) < uint32(c+bt) {
		goto aM
	}
	al = bt
aN:
	if al == 0 {
		goto s
	}
	if al == 0 {
		goto s
	}
	base.MemoryCopy(m, c, bu, al)
s:
	G = c + al
	H = 1
	P = bu
	Q = cO
	E = j
	R = g
	goto b
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(aK)))
	bt = eP
	bu = cJ
	goto aL
aH:
	eR = *(*int32)(unsafe.Add(a, uint32(cK)))
	br = eR
	goto aI
aM:
	al = cO
	goto aN
az:
	eV = *(*int32)(unsafe.Add(a, uint32(cP)))
	an = eV
	goto aA
t:
	I = k + 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) <= uint32(I) {
		C = bv
		J = I
		U = I
		goto c
	}
	cQ = I + 1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if e2 == 47 {
		I = cQ
		goto aO
	}
	C = bv
	J = I
	U = cQ
	goto c
aD:
	e1 = 33
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e1)
	bv = z + 1
	goto t
aC:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if e0 != 47 {
		goto aE
	}
	bv = z
	goto t
p:
	by = ao
	aP = z + ao
	aq = cR
	goto q
S:
	cW = e7
	goto T
U:
	e8 = m.G1
	cX = 0
	if base.B2i32(e8 == cX)|base.B2i32(aI == cX) != 0 {
		goto aP
	}
	cl = bh
aQ:
	fE = m.G1
	if fE == 0 {
		goto aR
	}
aS:
	aF = cl
	goto V
aP:
	aV = 0
	e9 = m.G1
	if e9 == 2 {
		goto aT
	}
	aW = aV
	cY = aV
	cZ = aV
aU:
	fh = m.G1
	if fh == 2 {
		goto aV
	}
	c0 = aV
aW:
	fo = m.G1
	if fo == 0 {
		goto aX
	}
	bH = cY
	aY = cZ
aY:
	fq = m.G1
	c1 = 0
	if base.B2i32(fq == c1)|base.B2i32(c0 == c1) != 0 {
		goto aZ
	}
a0:
	ft = m.G1
	if ft == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fD = m.G1
	if fD == 1 {
		cg = aU
		ch = at
		ci = t
		cj = au
		cm = bh
		ck = 0
		goto i
	}
	cl = eg
	goto aQ
aT:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 12
	fd = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bG)))
	ff = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aW = fe
	cY = fg
	cZ = ff
	goto aU
a2:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = c2
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aW
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	eg = 0
	goto u
aV:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	c0 = fn
	goto aW
aX:
	fp = m.G0
	aX = fp - 16
	m.G0 = aX
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 0
	bH = aX + 8
	aY = aX
	goto aY
aZ:
	c2 = 0
	m.StepsLeft = b - 1
	fr = Fn9597(m, c2, 1000000000, bH)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto a2
	}
	goto a0
a1:
	hL = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	ef = base.I64_div_u_s(hL, int64(1000000000))
	if aW != 0 {
		goto a3
	}
a4:
	m.G0 = aY + 16
	eg = ef
	goto u
a3:
	*(*int64)(unsafe.Add(a, uint32(aW))) = ef
	goto a4
aR:
	*(*int64)(unsafe.Add(a, uint32(aM))) = cl
	goto aS
W:
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aF
	aZ = B + 16
	av = F - c
	goto X
Y:
	bJ = 0
	fH = m.G1
	if fH == 2 {
		goto a5
	}
	K = c
	a0 = av
	bK = 16891901
	a1 = aZ
	c3 = bJ
	c4 = bJ
a6:
	fS = m.G1
	if fS == 2 {
		goto a7
	}
	c5 = bJ
a8:
	fZ = m.G1
	if fZ == 0 {
		goto a9
	}
	a2 = c3
	h = c4
ba:
	f1 = m.G1
	if f1 == 0 {
		goto bb
	}
	bM = a0
	bN = a2
bc:
	f3 = m.G1
	da = 0
	if base.B2i32(f3 == da)|base.B2i32(c5 == da) != 0 {
		goto bd
	}
	bO = bN
be:
	f6 = m.G1
	if f6 == 0 {
		goto bf
	}
bg:
	bP = bO
v:
	f9 = m.G1
	if f9 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dc = 1
	gj = m.G1
	if gj == dc {
		cg = aZ
		ch = at
		ci = av
		cj = au
		cm = aF
		ck = dc
		goto i
	}
	dd = db
	goto Z
a5:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 24
	fL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(W)))
	fN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(W)+20))
	K = fM
	a0 = fN
	bK = fO
	a1 = fP
	c3 = fR
	c4 = fQ
	goto a6
bi:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(X))) = K
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bN
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 24
	db = 0
	goto w
a7:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	c5 = fY
	goto a8
a9:
	f0 = m.G0
	c6 = f0 - 32
	m.G0 = c6
	a2 = base.B2i32(K == 0)
	h = c6
	goto ba
bb:
	if a2 == 0 {
		goto bj
	}
	c8 = a2
bk:
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	f2 = 520
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 4072
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c9
	if K != 0 {
		goto bl
	}
	bL = c9
bm:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bL
	bM = h + 4
	bN = c8
	goto bc
bj:
	c7 = -1
	if a0 <= 0 {
		bP = c7
		goto v
	}
	c8 = c7
	goto bk
bl:
	bL = a0 - 1
	goto bm
bd:
	m.StepsLeft = b - 1
	f4 = Fn7333(m, bM, bK, a1)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bi
	}
	bO = f4
	goto be
bf:
	if K == 0 {
		bP = bO
		goto v
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(f8)
	goto bg
bh:
	m.G0 = h + 32
	db = bP
	goto w
aa:
	if c&3 == 0 {
		Y = c
		goto d
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gl == 0 {
		goto bn
	}
	a3 = c + 1
	if a3&3 == 0 {
		Y = a3
		goto d
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if gm == 0 {
		aw = a3
		goto e
	}
	a4 = c + 2
	if a4&3 == 0 {
		Y = a4
		goto d
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if gn == 0 {
		aw = a4
		goto e
	}
	de = 3
	a5 = c + de
	if a5&de == 0 {
		Y = a5
		goto d
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if gp == 0 {
		aw = a5
		goto e
	}
	bQ = c + 4
	if bQ&3 != 0 {
		aw = bQ
		goto e
	}
	Y = bQ
d:
	df = Y - 5
	dg = Y - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = 4
	di = df + dh
	bR = dg + dh
	dj = *(*int32)(unsafe.Add(a, uint32(bR)))
	dk = -2139062144
	if (16843008-dj|dj)&dk == dk {
		df = di
		dg = bR
		goto bo
	}
	dl = di
	bS = bR
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 1
	dn = dl + dm
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if gq != 0 {
		dl = dn
		bS = bS + dm
		goto bp
	}
	aw = dn
e:
	do = aw - c
bq:
	n = do + c
	w = at
	o = av
	p = y
	q = au
	r = aF
	goto a
bn:
	do = 0
	goto bq
ac:
	bT = x + 16
	dr = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dr == 0 {
		goto br
	}
	dt = dr
bs:
	*(*int32)(unsafe.Add(a, uint32(B))) = dt
	bU = F - c
	bV = bT
	goto ad
br:
	ds = 42
	*(*int32)(unsafe.Add(a, uint32(bT))) = ds
	dt = ds
	goto bs
ae:
	bW = 0
	gt = m.G1
	if gt == 2 {
		goto bt
	}
	L = c
	a8 = bU
	bX = 16905244
	a9 = B
	du = bW
	dv = bW
bu:
	gE = m.G1
	if gE == 2 {
		goto bv
	}
	dw = bW
bw:
	gL = m.G1
	if gL == 0 {
		goto bx
	}
	ba = du
	i = dv
by:
	gN = m.G1
	if gN == 0 {
		goto bz
	}
	bZ = a8
	dA = ba
bA:
	gP = m.G1
	dB = 0
	if base.B2i32(gP == dB)|base.B2i32(dw == dB) != 0 {
		goto bB
	}
bC:
	gS = m.G1
	if gS == 0 {
		goto bD
	}
j:
	gV = m.G1
	if gV == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	g5 = m.G1
	if g5 == 1 {
		cg = bU
		ch = bV
		ci = a6
		cj = a7
		cm = bi
		ck = 2
		goto i
	}
	goto af
bt:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 24
	gx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(Z)))
	gz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	L = gy
	a8 = gz
	bX = gA
	a9 = gB
	du = gD
	dv = gC
	goto bu
bF:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = L
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dA
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 24
	goto x
bv:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dw = gK
	goto bw
bx:
	gM = m.G0
	dx = gM - 32
	m.G0 = dx
	ba = base.B2i32(L == 0)
	i = dx
	goto by
bz:
	if ba == 0 {
		goto bG
	}
	dy = ba
bH:
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	gO = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(gO)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 4072
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dz
	if L != 0 {
		goto bI
	}
	bY = dz
bJ:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bY
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bY
	bZ = i + 4
	dA = dy
	goto bA
bG:
	if a8 <= 0 {
		goto j
	}
	dy = -1
	goto bH
bI:
	bY = a8 - 1
	goto bJ
bB:
	m.StepsLeft = b - 1
	gQ = Fn7333(m, bZ, bX, a9)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bF
	}
	goto bC
bD:
	if L == 0 {
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(gU)
	goto j
bE:
	m.G0 = i + 32
	goto x
ag:
	if c&3 == 0 {
		ab = c
		goto f
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g7 == 0 {
		goto bK
	}
	bb = c + 1
	if bb&3 == 0 {
		ab = bb
		goto f
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if g8 == 0 {
		ax = bb
		goto g
	}
	bc = c + 2
	if bc&3 == 0 {
		ab = bc
		goto f
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if g9 == 0 {
		ax = bc
		goto g
	}
	dC = 3
	bd = c + dC
	if bd&dC == 0 {
		ab = bd
		goto f
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ha == 0 {
		ax = bd
		goto g
	}
	b0 = c + 4
	if b0&3 != 0 {
		ax = b0
		goto g
	}
	ab = b0
f:
	dD = ab - 5
	dE = ab - 4
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = 4
	dG = dD + dF
	b1 = dE + dF
	dH = *(*int32)(unsafe.Add(a, uint32(b1)))
	dI = -2139062144
	if (16843008-dH|dH)&dI == dI {
		dD = dG
		dE = b1
		goto bL
	}
	dJ = dG
	b2 = b1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 1
	dL = dJ + dK
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if hb != 0 {
		dJ = dL
		b2 = b2 + dK
		goto bM
	}
	ax = dL
g:
	dM = ax - c
bN:
	G = dM + c
	H = 1
	P = a6
	Q = y
	E = a7
	R = bi
	goto b
bK:
	dM = 0
	goto bN
ai:
	hd = *(*int32)(unsafe.Add(a, _consts[57]))
	ay = *(*int32)(unsafe.Add(a, uint32(hd+552)))
	dP = ay + 16
	he = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if he&32 != 0 {
		goto bO
	}
	az = dP
bP:
	hg = base.B2i32(uint32(e) <= uint32(c))
	if uint32(e) <= uint32(c) {
		n = c
		w = ay
		o = hg
		p = y
		q = ac
		r = ag
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	v = hh + az
	hi = base.B2i32(uint32(v) <= uint32(az))
	if uint32(v) <= uint32(az) {
		n = c
		w = ay
		o = hi
		p = v
		q = ac
		r = ag
		goto a
	}
	A = c
	l = az
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch ad - 46 {
	case 0:
		goto bR
	case 1:
		goto bS
	default:
	}
	hj = base.B2i32(ad == 0)
	if ad == 0 {
		n = A
		w = ad
		o = hj
		p = v
		q = ac
		r = ag
		goto a
	}
bT:
	if uint32(e) <= uint32(A) {
		D = A
		O = l
		ae = ad
		goto h
	}
	if uint32(v) <= uint32(l) {
		D = A
		O = l
		ae = ad
		goto h
	}
	aA = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = l + aA
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if dS == 0 {
		goto y
	}
	if dS == 47 {
		goto y
	}
	aB = aA + 1
	b4 = aB + l
	b5 = A + aB
	if uint32(e) <= uint32(b5) {
		b6 = aB
		be = b5
		aC = b4
		goto z
	}
	if uint32(b4) < uint32(v) {
		aA = aB
		goto bU
	}
	b6 = aB
	be = b5
	aC = b4
z:
	if uint32(aC) <= uint32(l) {
		b7 = b6
		goto A
	}
	aD = aC - l
	if aD == 0 {
		b7 = aD
		goto A
	}
	base.MemoryCopy(m, be-aD, l, aD)
	b7 = aD
A:
	D = be
	O = aC
	ae = b7
h:
	hn = base.B2i32(uint32(e) <= uint32(D))
	if uint32(e) <= uint32(D) {
		n = D
		w = ae
		o = hn
		p = v
		q = ac
		r = ag
		goto a
	}
	ho = base.B2i32(uint32(O) < uint32(v))
	if uint32(O) < uint32(v) {
		A = D
		l = O
		goto bQ
	}
	dT = D
	dU = ae
	dV = ho
	dW = v
	goto aj
bO:
	hf = *(*int32)(unsafe.Add(a, uint32(dP)))
	az = hf
	goto bP
B:
	N = l + 1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(N) {
		D = b3
		O = N
		ae = N
		goto h
	}
	dQ = N + 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if hm == 47 {
		N = dQ
		goto bV
	}
	D = b3
	O = N
	ae = dQ
	goto h
bS:
	hl = 33
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(hl)
	b3 = A + 1
	goto B
bR:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if hk != 47 {
		goto bT
	}
	b3 = A
	goto B
y:
	b6 = aA
	be = A + aA
	aC = dR
	goto z
ak:
	G = n
	H = 1
	P = o
	Q = p
	E = q
	R = r
	goto b
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d1 != 0 {
		goto bW
	}
	hs = *(*int32)(unsafe.Add(a, _consts[57]))
	b8 = *(*int32)(unsafe.Add(a, uint32(hs+552)))
	d2 = b8 + 16
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	if ht&32 != 0 {
		goto bX
	}
	b9 = d2
bY:
	hv = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	d3 = b9 + hv
	bf = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = d3 + bf
	if uint32(ca) <= uint32(b9) {
		goto b0
	}
	d4 = bf - 1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(d4+d3))))
	if hw != 47 {
		bf = d4
		goto bZ
	}
b0:
	d5 = 0 - bf
	*(*int32)(unsafe.Add(a, uint32(x+12))) = d5
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca
	cb = d5
	cc = ca
b1:
	d6 = F - af
	if uint32(F) < uint32(af+cb) {
		goto b2
	}
	aE = cb
b3:
	if aE == 0 {
		goto C
	}
	if aE == 0 {
		goto C
	}
	base.MemoryCopy(m, af, cc, aE)
C:
	d7 = af + aE
	d8 = 1
	d9 = cc
	ea = d6
	goto an
bW:
	hr = *(*int32)(unsafe.Add(a, uint32(x+12)))
	cb = hr
	cc = d1
	goto b1
bX:
	hu = *(*int32)(unsafe.Add(a, uint32(d2)))
	b9 = hu
	goto bY
b2:
	aE = d6
	goto b3
ao:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eb != 0 {
		c = G
		S = eb
		ah = H
		cH = P
		cI = Q
		ai = E
		g = R
		goto L
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(hz)
	ec = bg + 1
	goto ar
as:
	m.G0 = B + 32
	m.StepsLeft = b
	return cf
}
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, cv, cw, cx, cy, cz, s, cA, cB, cC, cD, cE, cF, bb, t, n int32
	var V, bc, p, cG, cH, cI, cJ, cK, cL, cM, e, cN, cO, bd, W, u int32
	var cP, be, aH, cQ, bf, bg, cR, cS, cT, cU, cV, cW, cX, bh, cY, cZ int32
	var c0, c1, c2, c3, c4, bi, c5, c6, X, c7, bj, c8, c9, aI, da, db int32
	var dc, dd, de, df, bk, dg, dh, di, dj, dk, bl, dl, c, dm, Y, dn int32
	var bm, do, dp, Z, dq, bn, dr, ds, bo, dt, aa, du, dv, bp, dw, bq int32
	var dx, dy, ab, dz, dA, dB, br, dC, dD, ac, dE, dF, dG, D, dH, aJ int32
	var bs, ad, dI, aK, bt, dJ, ae, aL, dK, af, aM, dL, dM, bu, dN, dO int32
	var dP, dQ, bv, dR, bw, dS, bx, by, d, v, l, dT, dU, q, dV, bz int32
	var dW, dX, E, dY, dZ, bA, bB, d0, bC, d1, d2, d3, d4, d5, d6, d7 int32
	var bD, d8, d9, ea, eb, ec, ed, ee, bE, ef, eg, ag, eh, bF, ei, ej int32
	var aN, ek, el, em, en, eo, ep, bG, eq, er, es, et, eu, bH, ev, ah int32
	var ew, bI, ex, ey, F, ez, eA, eB, aO, eC, eD, eE, G, eF, eG, w int32
	var bJ, eH, bK, eI, eJ, eK, eL, eM, eN, eO, bL, eP, eQ, eR, eS, eT int32
	var eU, eV, bM, eW, eX, ai, eY, bN, eZ, e0, aP, e1, e2, e3, e4, e5 int32
	var e6, bO, e7, e8, e9, fa, fb, bP, fc, aj, fd, fe, ff, bQ, H, bR int32
	var fg, ak, fh, fi, fj, aQ, fk, fl, fm, I, fn, fo, x, bS, fp, bT int32
	var fq, fr, fs, ft, fu, fv, fw, bU, fx, fy, fz, fA, fB, fC, fD, bV int32
	var fE, fF, al, fG, bW, fH, fI, aR, fJ, fK, fL, fM, fN, fO, bX, fP int32
	var fQ, fR, fS, fT, bY, fU, am, fV, fW, fX, bZ, J, b0, fY, an, fZ int32
	var f0, f1, aS, f2, f3, f4, K, f5, f6, y, b1, f7, b2, f8, f9, ga int32
	var gb, gc, gd, ge, b3, gf, gg, gh, gi, gj, gk, gl, b4, gm, gn, ao int32
	var gp, b5, gq, gr, aT, gs, gt, gu, gv, gw, gx, b6, gy, gz, gA, gB int32
	var gC, b7, gD, ap, gE, gF, gG, b8, L, b9, gH, aq, gI, gJ, gK, aU int32
	var gL, gM, gN, N, gO, gP, z, ca, gQ, cb, gR, gS, gT, gU, gV, gW int32
	var gX, cc, gY, gZ, g0, g1, g2, g3, g4, cd, g5, g6, ar, g7, ce, g8 int32
	var g9, aV, ha, hb, hc, hd, he, hf, cf, hg, hh, hi, hj, hk, cg, hl int32
	var as, hm, hn, ho, ch, O, ci, hp, P, hq, hr, hs, cj, ht, o, ck int32
	var Q, hu, R, hv, at, hw, au, r, hx, hy, aW, S, hz, hA, hB, aX int32
	var hC, av, aw, hD, hE, hF, aY, aZ, a0, hG, hH, hI, A, a1, T, hJ int32
	var ax, hK, hL, hM, cl, B, ay, az, hN, aA, aB, aC, hO, hP, hQ, cm int32
	var a2, a3, hR, hS, aD, hT, hU, hV, cn, co, cp, hW, hX, U, hY, a4 int32
	var hZ, h0, cq, aE, h1, a5, cr, h2, h3, a6, cs, h4, h5, a7, ct, h6 int32
	var h7, cu, aF, h8, a8, a9, ba, h9, ia, ib, f, g, h, i, j, k int32
	var ic, id, ie, ig, ih, ii, C, ij, ik, il int32
	_ = ex
	aG = 0
	cv = m.G1
	if cv == 2 {
		goto t
	}
	bb = l0
	t = l1
	n = l2
	V = l3
	bc = aG
	p = aG
u:
	cG = m.G1
	if cG == 2 {
		goto v
	}
	e = aG
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	W = bb
	u = bc
y:
	cP = m.G1
	if W != 0 {
		goto z
	}
	be = 1
A:
	aH = 0
	cQ = m.G1
	if base.B2i32(cQ == aH)|base.B2i32(e == aH) != 0 {
		goto B
	}
	bf = aH
C:
	if bf != 0 {
		goto D
	}
	c = V
E:
	dm = m.G1
	if dm != 0 {
		goto F
	}
	Y = base.B2i32(n != 2)
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	Z = Y
I:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	bo = Z
M:
	dt = m.G1
	if dt != 0 {
		goto N
	}
	aa = base.B2i32(n&1 == 0)
O:
	du = m.G1
	if du == 0 {
		goto P
	}
	ab = aa
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
S:
	dB = m.G1
	if dB == 0 {
		goto T
	}
	br = ab
U:
	dC = m.G1
	if dC == 0 {
		goto V
	}
	ac = br
W:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
Y:
	dG = m.G1
	if dG == 0 {
		goto Z
	}
	D = ac
b:
	dH = m.G1
	if dH == 0 {
		goto aa
	}
	d = D
	v = t
	l = p
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	q = v
ad:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(e == 4) != 0 {
		goto ae
	}
	E = n
af:
	dY = m.G1
	dZ = m.G1
	if dZ != 0 {
		goto ag
	}
	bA = base.B2i32(E != 2)
ah:
	if bA != 0 {
		goto ai
	}
	bB = 1
aj:
	if bB != 0 {
		goto ak
	}
	F = E
al:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	aO = q
an:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	G = F
ap:
	eF = m.G1
	eG = m.G1
	if eG != 0 {
		goto aq
	}
	w = base.B2i32(G != 2)
ar:
	if w != 0 {
		goto as
	}
	bJ = 1
at:
	if bJ != 0 {
		goto au
	}
	H = G
	bR = w
av:
	fg = m.G1
	if fg != 0 {
		goto aw
	}
	ak = d + 112
ax:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 11) != 0 {
		goto ay
	}
	aQ = ak
az:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
	I = H
aB:
	fn = m.G1
	fo = m.G1
	if fo != 0 {
		goto aC
	}
	x = base.B2i32(I != 2)
aD:
	if x != 0 {
		goto aE
	}
	bS = 1
aF:
	if bS != 0 {
		goto aG
	}
	J = I
	b0 = x
aH:
	fY = m.G1
	if fY != 0 {
		goto aI
	}
	an = d + 200
aJ:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 15) != 0 {
		goto aK
	}
	aS = an
aL:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 16) != 0 {
		goto aM
	}
	K = J
aN:
	f5 = m.G1
	f6 = m.G1
	if f6 != 0 {
		goto aO
	}
	y = base.B2i32(K != 2)
aP:
	if y != 0 {
		goto aQ
	}
	b1 = 1
aR:
	if b1 != 0 {
		goto aS
	}
	L = K
	b9 = y
aT:
	gH = m.G1
	if gH != 0 {
		goto aU
	}
	aq = d + 288
aV:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 19) != 0 {
		goto aW
	}
	aU = aq
aX:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 20) != 0 {
		goto aY
	}
	N = L
aZ:
	gO = m.G1
	gP = m.G1
	if gP != 0 {
		goto a0
	}
	z = base.B2i32(N != 2)
a1:
	if z != 0 {
		goto a2
	}
	ca = 1
a3:
	if ca != 0 {
		goto a4
	}
	O = N
	ci = z
a5:
	hp = m.G1
	if hp != 0 {
		goto a6
	}
	P = d + 376
a7:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(e == 23) != 0 {
		goto a8
	}
	cj = d
a9:
	ht = m.G1
	if ht == 0 {
		goto ba
	}
	o = cj
	ck = P
	Q = O
bb:
	hu = m.G1
	if hu != 0 {
		goto bc
	}
	R = base.B2i32(Q&1 == 0)
bd:
	hv = m.G1
	if hv == 0 {
		goto be
	}
	au = R
	r = Q
bf:
	hx = m.G1
	if hx == 0 {
		goto bg
	}
	S = au
bh:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 24) != 0 {
		goto bi
	}
	aX = o
bj:
	hC = m.G1
	if hC == 0 {
		B = aX
		ay = S
		az = r
		goto d
	}
	av = aX
	aw = S
e:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 25) != 0 {
		goto bk
	}
bl:
	hF = m.G1
	if hF == 0 {
		goto bm
	}
	aY = av
	aZ = aw
	a0 = r
bn:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 26) != 0 {
		goto bo
	}
bp:
	hI = m.G1
	if hI == 0 {
		goto bq
	}
	A = aY
	a1 = aZ
	T = a0
f:
	hJ = m.G1
	if hJ == 0 {
		goto br
	}
	ax = a1
bs:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(e == 27) != 0 {
		goto bt
	}
	cl = A
bu:
	B = cl
	ay = ax
	az = T
d:
	hN = m.G1
	if hN == 0 {
		goto bv
	}
	aA = B
	aB = ay
	aC = az
g:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 28) != 0 {
		goto bw
	}
bx:
	hQ = m.G1
	if hQ == 0 {
		goto by
	}
	cm = aA
	a2 = aB
	a3 = aC
bz:
	hR = m.G1
	if hR == 0 {
		goto bA
	}
	aD = cm
bB:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 29) != 0 {
		goto bC
	}
bD:
	hV = m.G1
	if hV == 0 {
		goto bE
	}
	cn = aD
	co = a2
	cp = a3
bF:
	hW = m.G1
	if hW == 0 {
		goto bG
	}
	ba = cn
bH:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 30) != 0 {
		goto bI
	}
bJ:
	ib = m.G1
	if ib == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = cA
	t = cF
	n = cB
	V = cC
	bc = cD
	p = cE
	goto u
a:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = k
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 24
	m.StepsLeft = b
	return 0
v:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	e = cM
	goto w
x:
	cO = m.G0
	bd = cO - 16
	m.G0 = bd
	W = base.B2i32(V != 2)
	u = bd
	goto y
z:
	be = cP
	goto A
B:
	bf = be
	goto C
D:
	bg = 0
	cR = m.G1
	if cR == 2 {
		goto bL
	}
	bh = bg
bM:
	cY = m.G1
	if cY == 2 {
		goto bN
	}
	bi = bg
bO:
	c5 = m.G1
	if c5 == 0 {
		goto bP
	}
	X = bh
bQ:
	c7 = m.G1
	bj = 0
	if base.B2i32(c7 == bj)|base.B2i32(bi == bj) != 0 {
		goto bR
	}
	aI = X
bS:
	da = m.G1
	if da == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dl = m.G1
	if dl == 1 {
		f = W
		g = t
		h = n
		i = V
		j = p
		k = 0
		goto a
	}
	c = bl
	goto E
bL:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bh = cX
	goto bM
bU:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + bk
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = X
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + bk
	bl = 0
	goto h
bN:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bi = c4
	goto bO
bP:
	c6 = *(*int32)(unsafe.Add(a, _consts[3]))
	X = c6
	goto bQ
bR:
	m.StepsLeft = b - 1
	c8 = Fn4357(m, X, 8, 40)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto bU
	}
	aI = c8
	goto bS
bT:
	*(*int64)(unsafe.Add(a, uint32(aI+12))) = 2
	bl = aI
	goto h
F:
	Y = W
	goto G
H:
	if Y != 0 {
		bo = Y
		goto M
	}
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	do = base.B2i32(bm&31 == 8)
	if bm&31 == 8 {
		D = do
		goto b
	}
i:
	dp = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = dp
	goto I
J:
	m.StepsLeft = b - 1
	Fn3887(m, Z, 16844731, 0)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dr = m.G1
	if dr == bn {
		f = Z
		g = t
		h = n
		i = c
		j = p
		k = bn
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aa = bo
	goto O
P:
	if aa != 0 {
		br = aa
		goto U
	}
	dv = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		D = dv
		goto b
	}
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = base.B2i32(bp&31 == 20)
	if bp&31 == 20 {
		D = dw
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = base.B2i32(bq&31 == 8)
	if bq&31 == 8 {
		D = dx
		goto b
	}
j:
	dy = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = dy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3887(m, ab, 16844633, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		f = ab
		g = t
		h = n
		i = c
		j = p
		k = 2
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dD = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = dD
	goto W
X:
	m.StepsLeft = b - 1
	Fn3887(m, ac, 16829159, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = ac
		g = t
		h = n
		i = c
		j = p
		k = 3
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aJ = 0
	bs = *(*int32)(unsafe.Add(a, _consts[58]))
	if bs == aJ {
		goto bV
	}
	ae = bs
	aL = p
bW:
	if ae != 0 {
		goto bX
	}
bY:
	af = ae
	aM = aL
k:
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if dL == 1 {
		goto bZ
	}
b0:
	if af == 0 {
		goto b1
	}
	bv = af + 328
b2:
	dR = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = dR
b3:
	bx = aM
	by = bw
b4:
	d = by
	v = base.B2i32(n != 2)
	l = bx
	goto ab
b5:
	dS = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	bx = aL
	by = dS
	goto b4
bV:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ad
	dI = base.B2i32(ad == 0)
	if ad == 0 {
		af = aJ
		aM = dI
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bt = base.B2i32(aK == 0)
	if aK == 0 {
		af = aJ
		aM = bt
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	ae = dJ
	aL = bt
	goto bW
bX:
	dK = *(*int32)(unsafe.Add(a, _consts[60]))
	if dK == 0 {
		goto b5
	}
	goto bY
bZ:
	dM = *(*int32)(unsafe.Add(a, _consts[57]))
	bu = dM + 616
	dN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dN != 0 {
		bv = bu
		goto b2
	}
	goto b0
b1:
	dO = *(*int32)(unsafe.Add(a, _consts[57]))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+32)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+328)))
	bw = dQ
	goto b3
ac:
	if v != 0 {
		o = d
		ck = v
		Q = n
		goto bb
	}
	if c&3 != 0 {
		aA = d
		aB = v
		aC = n
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU&31 != 8 {
		aA = d
		aB = v
		aC = n
		goto g
	}
	q = d + 24
	goto ad
ae:
	bz = 1
	m.StepsLeft = b - 1
	dW = Fn4652(m, c, bz)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bz {
		f = d
		g = q
		h = n
		i = c
		j = l
		k = 4
		goto a
	}
	E = dW
	goto af
ag:
	bA = l
	goto ah
ai:
	bB = dY
	goto aj
ak:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 5) != 0 {
		goto b6
	}
	ah = E
b7:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 6) != 0 {
		goto b8
	}
b9:
	F = ah
	goto al
b6:
	bC = 0
	d1 = m.G1
	if d1 == 2 {
		goto ca
	}
	bD = bC
cb:
	d8 = m.G1
	if d8 == 2 {
		goto cc
	}
	bE = bC
cd:
	ef = m.G1
	if ef == 0 {
		goto ce
	}
	ag = bD
cf:
	eh = m.G1
	bF = 0
	if base.B2i32(eh == bF)|base.B2i32(bE == bF) != 0 {
		goto cg
	}
	aN = ag
ch:
	ek = m.G1
	if ek == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ev = m.G1
	if ev == 1 {
		f = d
		g = q
		h = E
		i = c
		j = l
		k = 5
		goto a
	}
	ah = bH
	goto b7
ca:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bD = d7
	goto cb
cj:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bG = 4
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bG
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ag
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + bG
	bH = 0
	goto l
cc:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bE = ee
	goto cd
ce:
	eg = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = eg
	goto cf
cg:
	m.StepsLeft = b - 1
	ei = Fn4357(m, ag, 8, 40)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto cj
	}
	aN = ei
	goto ch
ci:
	*(*int64)(unsafe.Add(a, uint32(aN+12))) = 2
	bH = aN
	goto l
b8:
	bI = 1
	m.StepsLeft = b - 1
	ex = Fn4667(m, c, bI, ah)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bI {
		f = d
		g = q
		h = ah
		i = c
		j = l
		k = 6
		goto a
	}
	goto b9
am:
	m.StepsLeft = b - 1
	eA = Fn4524(m, d, q, F, 2)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		f = d
		g = q
		h = F
		i = c
		j = l
		k = 7
		goto a
	}
	aO = eA
	goto an
ao:
	m.StepsLeft = b - 1
	eD = Fn4652(m, c, 3)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		f = d
		g = aO
		h = F
		i = c
		j = l
		k = 8
		goto a
	}
	G = eD
	goto ap
aq:
	w = aO
	goto ar
as:
	bJ = eF
	goto at
au:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 9) != 0 {
		goto ck
	}
	aj = G
cl:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 10) != 0 {
		goto cm
	}
	bQ = w
cn:
	H = aj
	bR = bQ
	goto av
ck:
	bK = 0
	eI = m.G1
	if eI == 2 {
		goto co
	}
	bL = bK
cp:
	eP = m.G1
	if eP == 2 {
		goto cq
	}
	bM = bK
cr:
	eW = m.G1
	if eW == 0 {
		goto cs
	}
	ai = bL
ct:
	eY = m.G1
	bN = 0
	if base.B2i32(eY == bN)|base.B2i32(bM == bN) != 0 {
		goto cu
	}
	aP = ai
cv:
	e1 = m.G1
	if e1 == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fc = m.G1
	if fc == 1 {
		f = d
		g = w
		h = G
		i = c
		j = l
		k = 9
		goto a
	}
	aj = bP
	goto cl
co:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	bL = eO
	goto cp
cx:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + bO
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ai
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bO
	bP = 0
	goto m
cq:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bM = eV
	goto cr
cs:
	eX = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = eX
	goto ct
cu:
	m.StepsLeft = b - 1
	eZ = Fn4357(m, ai, 8, 40)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto cx
	}
	aP = eZ
	goto cv
cw:
	*(*int64)(unsafe.Add(a, uint32(aP+12))) = 2
	bP = aP
	goto m
cm:
	m.StepsLeft = b - 1
	fe = Fn4667(m, c, 3, aj)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		f = d
		g = w
		h = aj
		i = c
		j = l
		k = 10
		goto a
	}
	bQ = fe
	goto cn
aw:
	ak = bR
	goto ax
ay:
	m.StepsLeft = b - 1
	fi = Fn4524(m, d, ak, H, 2)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = d
		g = ak
		h = H
		i = c
		j = l
		k = 11
		goto a
	}
	aQ = fi
	goto az
aA:
	m.StepsLeft = b - 1
	fl = Fn4652(m, c, 5)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		f = d
		g = aQ
		h = H
		i = c
		j = l
		k = 12
		goto a
	}
	I = fl
	goto aB
aC:
	x = aQ
	goto aD
aE:
	bS = fn
	goto aF
aG:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 13) != 0 {
		goto cy
	}
	am = I
cz:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 14) != 0 {
		goto cA
	}
	bZ = x
cB:
	J = am
	b0 = bZ
	goto aH
cy:
	bT = 0
	fq = m.G1
	if fq == 2 {
		goto cC
	}
	bU = bT
cD:
	fx = m.G1
	if fx == 2 {
		goto cE
	}
	bV = bT
cF:
	fE = m.G1
	if fE == 0 {
		goto cG
	}
	al = bU
cH:
	fG = m.G1
	bW = 0
	if base.B2i32(fG == bW)|base.B2i32(bV == bW) != 0 {
		goto cI
	}
	aR = al
cJ:
	fJ = m.G1
	if fJ == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fU = m.G1
	if fU == 1 {
		f = d
		g = x
		h = I
		i = c
		j = l
		k = 13
		goto a
	}
	am = bY
	goto cz
cC:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bU = fw
	goto cD
cL:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + bX
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = al
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + bX
	bY = 0
	goto n
cE:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bV = fD
	goto cF
cG:
	fF = *(*int32)(unsafe.Add(a, _consts[3]))
	al = fF
	goto cH
cI:
	m.StepsLeft = b - 1
	fH = Fn4357(m, al, 8, 40)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto cL
	}
	aR = fH
	goto cJ
cK:
	*(*int64)(unsafe.Add(a, uint32(aR+12))) = 2
	bY = aR
	goto n
cA:
	m.StepsLeft = b - 1
	fW = Fn4667(m, c, 5, am)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		f = d
		g = x
		h = am
		i = c
		j = l
		k = 14
		goto a
	}
	bZ = fW
	goto cB
aI:
	an = b0
	goto aJ
aK:
	m.StepsLeft = b - 1
	f0 = Fn4524(m, d, an, J, 2)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		f = d
		g = an
		h = J
		i = c
		j = l
		k = 15
		goto a
	}
	aS = f0
	goto aL
aM:
	m.StepsLeft = b - 1
	f3 = Fn4652(m, c, 7)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = d
		g = aS
		h = J
		i = c
		j = l
		k = 16
		goto a
	}
	K = f3
	goto aN
aO:
	y = aS
	goto aP
aQ:
	b1 = f5
	goto aR
aS:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 17) != 0 {
		goto cM
	}
	ap = K
cN:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 18) != 0 {
		goto cO
	}
	b8 = y
cP:
	L = ap
	b9 = b8
	goto aT
cM:
	b2 = 0
	f8 = m.G1
	if f8 == 2 {
		goto cQ
	}
	b3 = b2
cR:
	gf = m.G1
	if gf == 2 {
		goto cS
	}
	b4 = b2
cT:
	gm = m.G1
	if gm == 0 {
		goto cU
	}
	ao = b3
cV:
	gp = m.G1
	b5 = 0
	if base.B2i32(gp == b5)|base.B2i32(b4 == b5) != 0 {
		goto cW
	}
	aT = ao
cX:
	gs = m.G1
	if gs == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gD = m.G1
	if gD == 1 {
		f = d
		g = y
		h = K
		i = c
		j = l
		k = 17
		goto a
	}
	ap = b7
	goto cN
cQ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	b3 = ge
	goto cR
cZ:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + b6
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = ao
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + b6
	b7 = 0
	goto o
cS:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	b4 = gl
	goto cT
cU:
	gn = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = gn
	goto cV
cW:
	m.StepsLeft = b - 1
	gq = Fn4357(m, ao, 8, 40)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto cZ
	}
	aT = gq
	goto cX
cY:
	*(*int64)(unsafe.Add(a, uint32(aT+12))) = 2
	b7 = aT
	goto o
cO:
	m.StepsLeft = b - 1
	gF = Fn4667(m, c, 7, ap)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		f = d
		g = y
		h = ap
		i = c
		j = l
		k = 18
		goto a
	}
	b8 = gF
	goto cP
aU:
	aq = b9
	goto aV
aW:
	m.StepsLeft = b - 1
	gJ = Fn4524(m, d, aq, L, 2)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		f = d
		g = aq
		h = L
		i = c
		j = l
		k = 19
		goto a
	}
	aU = gJ
	goto aX
aY:
	m.StepsLeft = b - 1
	gM = Fn4652(m, c, 9)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = d
		g = aU
		h = L
		i = c
		j = l
		k = 20
		goto a
	}
	N = gM
	goto aZ
a0:
	z = aU
	goto a1
a2:
	ca = gO
	goto a3
a4:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 21) != 0 {
		goto c0
	}
	as = N
c1:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(e == 22) != 0 {
		goto c2
	}
	ch = z
c3:
	O = as
	ci = ch
	goto a5
c0:
	cb = 0
	gR = m.G1
	if gR == 2 {
		goto c4
	}
	cc = cb
c5:
	gY = m.G1
	if gY == 2 {
		goto c6
	}
	cd = cb
c7:
	g5 = m.G1
	if g5 == 0 {
		goto c8
	}
	ar = cc
c9:
	g7 = m.G1
	ce = 0
	if base.B2i32(g7 == ce)|base.B2i32(cd == ce) != 0 {
		goto da
	}
	aV = ar
db:
	ha = m.G1
	if ha == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hl = m.G1
	if hl == 1 {
		f = d
		g = z
		h = N
		i = c
		j = l
		k = 21
		goto a
	}
	as = cg
	goto c1
c4:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	cc = gX
	goto c5
dd:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + cf
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = ar
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + cf
	cg = 0
	goto p
c6:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cd = g4
	goto c7
c8:
	g6 = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = g6
	goto c9
da:
	m.StepsLeft = b - 1
	g8 = Fn4357(m, ar, 8, 40)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto dd
	}
	aV = g8
	goto db
dc:
	*(*int64)(unsafe.Add(a, uint32(aV+12))) = 2
	cg = aV
	goto p
c2:
	m.StepsLeft = b - 1
	hn = Fn4667(m, c, 9, as)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = d
		g = z
		h = as
		i = c
		j = l
		k = 22
		goto a
	}
	ch = hn
	goto c3
a6:
	P = ci
	goto a7
a8:
	m.StepsLeft = b - 1
	hr = Fn4524(m, d, P, O, 2)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		f = d
		g = P
		h = O
		i = c
		j = l
		k = 23
		goto a
	}
	cj = hr
	goto a9
ba:
	B = c
	ay = P
	az = O
	goto d
bc:
	R = ck
	goto bd
be:
	if R != 0 {
		aY = o
		aZ = R
		a0 = Q
		goto bn
	}
	at = Q >> 1
	if 5 <= uint32(at) {
		cm = o
		a2 = R
		a3 = at
		goto bz
	}
	hw = base.B2i32(c&255 == 14)
	if c&255 == 14 {
		A = o
		a1 = hw
		T = at
		goto f
	}
	au = c & 3
	r = at
	goto bf
bg:
	if au != 0 {
		av = o
		aw = au
		goto e
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = hy&31 - 8
	switch aW {
	case 0:
	default:
		av = o
		aw = aW
		goto e
	case 12:
		A = o
		a1 = aW
		T = r
		goto f
	}
	S = r*88 + o + 24
	goto bh
bi:
	m.StepsLeft = b - 1
	hA = Fn4524(m, o, S, c, 2)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = o
		g = S
		h = r
		i = c
		j = l
		k = 24
		goto a
	}
	aX = hA
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3907(m, 16844633, 0)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		f = av
		g = aw
		h = r
		i = c
		j = l
		k = 25
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	Fn3907(m, 16829159, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		f = aY
		g = aZ
		h = a0
		i = c
		j = l
		k = 26
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	ax = T*88 + A + 24
	goto bs
bt:
	m.StepsLeft = b - 1
	hL = Fn4524(m, A, ax, 2, c)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		f = A
		g = ax
		h = T
		i = c
		j = l
		k = 27
		goto a
	}
	cl = hL
	goto bu
bv:
	if B == 10 {
		cn = B
		co = ay
		cp = az
		goto bF
	}
	m.G0 = u + 16
	m.StepsLeft = b
	return B
bw:
	m.StepsLeft = b - 1
	Fn3907(m, 16844731, 0)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		f = aA
		g = aB
		h = aC
		i = c
		j = l
		k = 28
		goto a
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	hS = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = hS
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3887(m, aD, 16882399, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		f = aD
		g = a2
		h = a3
		i = c
		j = l
		k = 29
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	hX = *(*int32)(unsafe.Add(a, _consts[0]))
	U = 0
	hY = m.G0
	a4 = hY - 16
	if c == U {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if hZ&31 != 20 {
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a9 = h0
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	ba = hX
	goto bH
c:
	if 44799 < uint32(c) {
		goto de
	}
	cq = 8
df:
	aE = int32(uint32(c) >> (uint(cq) % 32))
	if aE == 0 {
		a8 = U
		goto r
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(h1) <= uint32(aE) {
		a8 = U
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a5
	cr = a5 + 20
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+16))))
	if h2&1 == 0 {
		goto dg
	}
	a6 = cr
dh:
	cs = int32(uint32(aE) >> 9)
	h4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(h4) <= uint32(cs) {
		aF = U
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h5+cs<<2)))
	if a7 == 0 {
		aF = U
		goto s
	}
	ct = a7 + 20
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+16))))
	if h6&1 != 0 {
		goto di
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = h7
dj:
	aF = cu + aE&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a4 + 12
	if aF == 0 {
		goto dk
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	a8 = h8
r:
	a9 = a8
	goto q
de:
	cq = 12
	goto df
dg:
	h3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	a6 = h3
	goto dh
di:
	cu = ct
	goto dj
dk:
	a9 = 0
	goto q
bI:
	m.StepsLeft = b - 1
	Fn3887(m, ba, 16992664, u)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		f = ba
		g = co
		h = cp
		i = c
		j = l
		k = 30
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4564(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, c5, c6, c7, c8, c9, b, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, d, i int32
	var bM, bN, bO, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var bP, bQ, aF, aG, aH, dx, dy, dz, dA, dB, dC, dD, p, dE, dF, bR int32
	var a2, dG, dH, dI, bS, aj, g, a3, aI, dJ, bT, dK, aJ, dL, a4, bU int32
	var a5, dM, bV, dN, dO, dP, dQ, dR, bW, dS, j, dT, dU, dV, dW, dX int32
	var dY, dZ, bX, d0, bY, d1, d2, bZ, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, b0, ee, ef, eg, aK, eh, a6, ei, ej, aL, ek, b1, el int32
	var em, aM, en, eo, a7, ep, eq, er, es, et, a8, a9, b2, eu, ev, b3 int32
	var ba, bb, aN, b4, l, b5, b6, z, q, r, s, t, u, v, w, b7 int32
	var A, B, C, D, b8, ak, n, aO, E, ew, ex, h, ey, ez, eA, b9 int32
	var aP, aQ, bc, bd, ca, cb, al, eB, cc, eC, cd, be, ce, eD, eE, eF int32
	var cf, eG, cg, eH, ch, bf, eI, eJ, eK, eL, ci, cj, aR, ck, am, an int32
	var ao, cl, cm, cn, co, cp, bg, cq, ap, af, aq, eM, aS, eN, eO, eP int32
	var eQ, bh, cr, eR, cs, ct, cu, cv, cw, eS, eT, bi, eU, eV, cx, bj int32
	var eW, cy, eX, eY, cz, cA, cB, cC, eZ, bk, e0, bl, aT, e1, bm, e2 int32
	var cD, ag, bn, e3, e4, e5, bo, bp, e6, e7, aU, bq, e8, e9, br, fa int32
	var aV, ah, bs, fb, cE, bt, fc, fd, fe, ff, fg, fh, cF, fi, k, fj int32
	var fk, fl, fm, fn, fo, fp, cG, fq, cH, fr, fs, cI, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, cJ, fE, fF, fG, aW, fH, bu, fI, bv int32
	var fJ, cK, aX, cL, fK, fL, fM, bw, fN, fO, bx, fP, cM, aY, fQ, fR int32
	var cN, cO, fS, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, fT, fU, fV, fW, fX, fY, c, fZ, f0, f1 int32
	var by, f2, f3, f4, Z, x, y, f5, bz, f6, bA, cP, cQ, cR, aZ, cS int64
	var cT, bB, f7, bC, o, bD, f8, bE, f9, bF, cU, cV, cW, a0, cX, cY int64
	var ga, gb, bG, bH, a1, gc, bI, cZ, c0, c1, c2, aa, ab, ac int64
	var gd, ai, c3, bJ, bK, ad, ge, gf, ar, gg, bL, c4, ae float64
	_ = eU
	f = 0
	by = 0
	c5 = m.G1
	if c5 == 2 {
		goto n
	}
	d = l0
	i = l1
	bM = f
	bN = f
	bO = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
	aE = f
	bP = f
	bQ = f
	aF = f
	aG = f
	aH = f
	Z = by
	x = by
	y = by
	ai = float64(0)
o:
	dx = m.G1
	if dx == 2 {
		goto p
	}
	p = f
q:
	dE = m.G1
	if dE == 0 {
		goto r
	}
	bS = bM
	aj = bN
	g = bO
	a3 = bP
	aI = bQ
s:
	dJ = m.G1
	if dJ == 0 {
		goto t
	}
	aJ = bS
u:
	dL = m.G1
	if dL == 0 {
		goto v
	}
	a5 = aJ
w:
	dM = m.G1
	bV = 0
	if base.B2i32(dM == bV)|base.B2i32(p == bV) != 0 {
		goto x
	}
	a6 = a5
y:
	ei = m.G1
	if ei == 0 {
		goto z
	}
	aL = a6
	bB = Z
	bK = ai
A:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
	bC = bB
C:
	em = m.G1
	if em == 0 {
		goto D
	}
E:
	aM = aL
	o = bC
	ad = bK
e:
	en = m.G1
	if en == 0 {
		goto F
	}
	b4 = aM
	l = as
	b5 = at
	b6 = au
	z = av
	q = aw
	r = ax
	s = ay
	t = az
	u = aA
	v = aB
	w = aC
	b7 = aD
	A = aE
	B = aF
	C = aG
	D = aH
G:
	b8 = b4
	ak = aj
	n = b5
	aO = b6
	E = b7
H:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ew = m.G1
	if ew == 0 {
		goto I
	}
	h = b8
J:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
L:
	eA = m.G1
	if eA == 0 {
		goto M
	}
	cl = h
	cm = ak
	cn = n
	co = aO
	cp = E
N:
	bg = cl
	cq = cm
	ap = cn
	af = co
	aq = cp
O:
	eM = m.G1
	if eM == 0 {
		goto P
	}
	bl = bg
	aT = cq
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	ag = bl
	bn = aT
S:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
U:
	e5 = m.G1
	if e5 == 0 {
		goto V
	}
	bp = bn
W:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(p == 4) != 0 {
		goto X
	}
Y:
	aU = ag
	bq = bp
i:
	e8 = m.G1
	if e8 == 0 {
		goto Z
	}
	br = bq
aa:
	fa = m.G1
	if fa == 0 {
		goto ab
	}
	ah = aU
	bs = br
ac:
	fb = m.G1
	if fb == 0 {
		goto ad
	}
	bt = bs
	ar = ad
ae:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(p == 5) != 0 {
		goto af
	}
	bu = bt
ag:
	fI = m.G1
	if fI == 0 {
		goto ah
	}
	aX = ah
	cL = l
	bG = o
	bH = x
	a1 = y
ai:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(p == 6) != 0 {
		goto aj
	}
	bI = bG
ak:
	fM = m.G1
	if fM == 0 {
		goto al
	}
am:
	bw = aX
an:
	fN = m.G1
	if fN == 0 {
		goto ao
	}
	cM = bw
ap:
	aY = cM
f:
	fQ = m.G1
	if fQ != 0 {
		goto aq
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i+52)))
	cN = base.B2i32(fR != 0)
ar:
	cO = cN
as:
	fS = m.G1
	if fS == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 124
	c9 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	gd = *(*float64)(unsafe.Add(a, uint32(b)+40))
	df = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	di = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	do = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	du = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = da
	i = dw
	bM = db
	bN = dc
	bO = dd
	as = de
	at = df
	au = dg
	av = dh
	aw = di
	ax = dj
	ay = dk
	az = dl
	aA = dm
	aB = dn
	aC = do
	aD = dp
	aE = dq
	bP = dr
	bQ = ds
	aF = dt
	aG = du
	aH = dv
	Z = f2
	x = f3
	y = f4
	ai = gd
	goto o
a:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = Y
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = X
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 124
	m.StepsLeft = e
	return 0
p:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	p = dD
	goto q
r:
	dF = m.G0
	bR = dF - 32
	m.G0 = bR
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	dG = base.I32_div_u_s(int32(24576), a2)
	dH = base.I32_div_u_s(int32(49152), a2)
	dI = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	bS = a2
	aj = dI
	g = bR
	a3 = dG
	aI = dH
	goto s
t:
	bT = 0
	if aj == bT {
		cO = bT
		goto as
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d+560)))
	aJ = base.B2i32(dK == 0)
	goto u
v:
	if aJ != 0 {
		aM = aJ
		o = Z
		ad = ai
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+572)))
	if a4 == 0 {
		aM = a4
		o = Z
		ad = ai
		goto e
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(a4+8)))
	bU = base.B2i32(base.F64_gt(c3, float64(0)) == 0)
	if base.F64_gt(c3, float64(0)) == 0 {
		aM = bU
		o = Z
		ad = ai
		goto e
	}
	a5 = bU
	goto w
x:
	dN = m.G1
	if dN == 2 {
		goto au
	}
	j = g
	bz = 0
av:
	dT = m.G1
	if dT == 2 {
		goto aw
	}
	bX = 0
ax:
	d0 = m.G1
	if d0 != 0 {
		goto ay
	}
	bY = 0
az:
	d1 = m.G1
	if d1 == 0 {
		goto aA
	}
aB:
	d2 = m.G1
	bZ = 0
	if base.B2i32(d2 == bZ)|base.B2i32(bX == bZ) != 0 {
		goto aC
	}
	bA = bz
aD:
	d4 = m.G1
	if d4 == 0 {
		goto aE
	}
aF:
	d6 = m.G1
	if d6 == 0 {
		goto aG
	}
aH:
	d7 = m.G1
	if d7 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eh = m.G1
	if eh == 1 {
		F = a5
		G = aj
		H = as
		I = at
		J = au
		K = av
		L = aw
		N = ax
		O = ay
		P = az
		Q = aA
		R = aB
		S = aC
		T = aD
		U = aE
		V = aF
		W = aG
		X = aH
		aa = Z
		ab = x
		ac = y
		ae = ai
		Y = 0
		goto a
	}
	a6 = aK
	goto y
au:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bW)))
	f5 = *(*int64)(unsafe.Add(a, uint32(bW)+4))
	j = dS
	bz = f5
	goto av
aJ:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = j
	*(*int64)(unsafe.Add(a, uint32(b0)+4)) = bz
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	aK = 0
	goto b
aw:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bX = dZ
	goto ax
ay:
	bY = 1
	goto az
aA:
	switch bY {
	case 0:
	case 1:
		goto aF
	default:
		goto aH
	}
	goto aB
aC:
	m.StepsLeft = e - 1
	f6 = Fn9561(m)
	a = m.M
	e = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aJ
	}
	bA = f6
	goto aD
aE:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cP
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cP
	cQ = 1000000000
	cR = base.I64_div_u_s(bA, cQ)
	*(*int64)(unsafe.Add(a, uint32(j))) = cR
	d5 = base.I32_div_u_s(base.I32_wrap_i64(bA-cR*cQ), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(d5)
	aK = 0
	goto b
aG:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j))) = aZ
	aK = 0
	goto b
aI:
	*(*int32)(unsafe.Add(a, _consts[63])) = 28
	aK = -1
	goto b
z:
	if a6 != 0 {
		goto aK
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(g)))
	cT = cS
	bJ = base.F64_add(base.F64_mul(base.F64_convert_i32_s(ej*1000), float64(1e-09)), base.F64_convert_i64_s(cS))
aL:
	*(*float64)(unsafe.Add(a, uint32(d+640))) = bJ
	aL = d + 656
	bB = cT
	bK = bJ
	goto A
aK:
	cT = Z
	bJ = float64(0)
	goto aL
B:
	m.StepsLeft = e - 1
	f7 = Fn7943(m)
	a = m.M
	e = m.StepsLeft
	b1 = 1
	el = m.G1
	if el == b1 {
		F = aL
		G = aj
		H = as
		I = at
		J = au
		K = av
		L = aw
		N = ax
		O = ay
		P = az
		Q = aA
		R = aB
		S = aC
		T = aD
		U = aE
		V = aF
		W = aG
		X = aH
		aa = bB
		ab = x
		ac = y
		ae = bK
		Y = b1
		goto a
	}
	bC = f7
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(aL))) = bC
	goto E
F:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d+520))))
	a7 = *(*int32)(unsafe.Add(a, _consts[57]))
	ep = *(*int32)(unsafe.Add(a, _consts[58]))
	if ep == 0 {
		goto aM
	}
aN:
	er = *(*int32)(unsafe.Add(a, uint32(a7+584)))
	if er != 0 {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, _consts[64]))
	if es != 0 {
		goto c
	}
	et = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if et&1 != 0 {
		goto c
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(a7+32)))
	if a9 == a8 {
		ba = a9
		bb = a8
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a9+332)))
	eu = base.B2i32(b2 == 0)
	if b2 == 0 {
		ba = eu
		bb = a8
		goto j
	}
c:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	b3 = ev & 128
	ba = b3
	bb = base.B2i32(b3 == 0)
j:
	aN = 0
	b4 = ba
	l = g + 4
	b5 = aN
	b6 = aN
	z = bb
	q = i + 80
	r = d + 468
	s = i + 84
	t = d + 464
	u = i + 28
	v = i + 76
	w = d + 1320
	b7 = aN
	A = d + 17
	B = base.B2i32(eo != aN)
	C = i + 56
	D = i - -64
	goto G
aM:
	eq = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	if eq != 1 {
		goto c
	}
	goto aN
I:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bD
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(l))) = bD
	ex = aO & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ex)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	h = ak
	goto J
K:
	m.StepsLeft = e - 1
	Fn4576(m, d, i, g)
	a = m.M
	e = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		F = h
		G = ak
		H = l
		I = n
		J = aO
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = E
		U = A
		V = B
		W = C
		X = D
		aa = o
		ab = x
		ac = y
		ae = ad
		Y = 2
		goto a
	}
	goto L
M:
	b9 = 52
	aP = *(*int32)(unsafe.Add(a, uint32(h+b9)))
	aQ = aP - b9
	if aP != C {
		goto aO
	}
	bc = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = ca + cb
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(h+18))))
	if al != eB {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cc) <= 1 {
		goto aQ
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc - cd
	be = 0
	*(*int32)(unsafe.Add(a, uint32(h+32))) = be
	*(*int32)(unsafe.Add(a, uint32(h+16))) = be
	*(*uint16)(unsafe.Add(a, uint32(h+20))) = uint16(be)
	ce = *(*int32)(unsafe.Add(a, uint32(h+56)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = ce
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(h+40))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = eE - al
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	cf = eF + cd
	*(*int32)(unsafe.Add(a, uint32(t))) = cf
	am = cf
	an = n
	ao = E
g:
	if bc != 0 {
		b8 = am
		ak = aQ
		n = an
		aO = bd
		E = ao
		goto H
	}
	cl = am
	cm = aQ
	cn = an
	co = bd
	cp = ao
	goto N
aO:
	bc = aQ
	goto aP
k:
	if 0 < al {
		goto aS
	}
	cj = h + 40
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	am = cj
	an = n
	ao = E
	goto g
aQ:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if eC&32 == 0 {
		goto k
	}
	goto aR
h:
	*(*int32)(unsafe.Add(a, uint32(ch))) = h
	*(*int32)(unsafe.Add(a, uint32(h+40))) = bf
	aR = E + al
	ck = base.B2i32(aI < aR)
	if aI < aR {
		bg = ck
		cq = aQ
		ap = n
		af = bd
		aq = aR
		goto O
	}
	am = ck
	an = n
	ao = aR
	goto g
aS:
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cb + eG
	cg = i + 32
	eH = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ca + eH
	ch = i + 52
	bf = *(*int32)(unsafe.Add(a, uint32(ch)))
	if a3 <= n {
		goto h
	}
	if bf == 0 {
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bf+40)))
	if eI == 0 {
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(h+40))) = eJ
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(h+20))))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = eK + eL
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	am = ci
	an = n + al
	ao = E
	goto g
P:
	if af&1 == 0 {
		bk = bg
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, _consts[66]))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if eN&16 != 0 {
		goto aT
	}
	eT = m.G0
	bi = eT - 16
	m.G0 = bi
	eU = 18736964
	eV = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = int32(int64(eV) | int64(int32(1)<<(uint(aS)%32)))
	cx = *(*int32)(unsafe.Add(a, _consts[57]))
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bj
	if bj != 0 {
		goto aU
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cx+32)))
	cy = *(*int32)(unsafe.Add(a, uint32(eW+228)))
	if cy != 0 {
		goto aV
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cx+36)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+24)))
	cz = eY
aW:
	cA = cz
aX:
	cB = 16
	cC = cA + cB
	eZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = eZ | 4
	m.G0 = bi + cB
	bk = aS
l:
	e0 = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	bl = bk
	aT = e0
	goto Q
aT:
	eO = *(*int32)(unsafe.Add(a, _consts[57]))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+32)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bh = *(*int32)(unsafe.Add(a, uint32(eQ+20)))
	cr = bh + 244
	eR = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = int32(int64(eR) | int64(int32(1)<<(uint(aS)%32)))
	cs = *(*int32)(unsafe.Add(a, uint32(bh+228)))
	if cs == 0 {
		goto aY
	}
	cv = cs
aZ:
	cw = cv + 16
	eS = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = eS | 4
m:
	bk = aS
	goto l
aY:
	ct = *(*int32)(unsafe.Add(a, uint32(bh+232)))
	if ct == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct+24)))
	if cu == 0 {
		goto m
	}
	cv = cu
	goto aZ
aU:
	cA = bj
	goto aX
aV:
	cz = cy
	goto aW
R:
	if aT != 0 {
		aU = bl
		bq = aT
		goto i
	}
	bm = d + 1340
	e2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	cD = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cD
	ag = bm
	bn = cD
	goto S
T:
	m.StepsLeft = e - 1
	Fn4575(m, d, i)
	a = m.M
	e = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		F = ag
		G = bn
		H = l
		I = ap
		J = af
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = aq
		U = A
		V = B
		W = C
		X = D
		aa = o
		ab = x
		ac = y
		ae = ad
		Y = 3
		goto a
	}
	goto U
V:
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bo != 0 {
		aU = ag
		bq = bo
		goto i
	}
	bp = bo
	goto W
X:
	m.StepsLeft = e - 1
	Fn4565(m, d)
	a = m.M
	e = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		F = ag
		G = bp
		H = l
		I = ap
		J = af
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = aq
		U = A
		V = B
		W = C
		X = D
		aa = o
		ab = x
		ac = y
		ae = ad
		Y = 4
		goto a
	}
	goto Y
Z:
	e9 = *(*int32)(unsafe.Add(a, uint32(d+560)))
	br = base.B2i32(e9 == 0)
	goto aa
ab:
	if br != 0 {
		aY = aU
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+572)))
	if aV == 0 {
		aY = aV
		goto f
	}
	ge = *(*float64)(unsafe.Add(a, uint32(aV+8)))
	ah = aV
	bs = base.B2i32(base.F64_gt(ge, float64(0)) == 0)
	goto ac
ad:
	if bs != 0 {
		bw = ah
		goto an
	}
	cE = d + 640
	gf = *(*float64)(unsafe.Add(a, uint32(cE)))
	bt = cE
	ar = gf
	goto ae
af:
	fd = m.G1
	if fd == 2 {
		goto a0
	}
	k = g
	bE = 0
a1:
	fj = m.G1
	if fj == 2 {
		goto a2
	}
	cG = 0
a3:
	fq = m.G1
	if fq != 0 {
		goto a4
	}
	cH = 0
a5:
	fr = m.G1
	if fr == 0 {
		goto a6
	}
a7:
	fs = m.G1
	cI = 0
	if base.B2i32(fs == cI)|base.B2i32(cG == cI) != 0 {
		goto a8
	}
	bF = bE
a9:
	fu = m.G1
	if fu == 0 {
		goto ba
	}
bb:
	fw = m.G1
	if fw == 0 {
		goto bc
	}
bd:
	fx = m.G1
	if fx == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fH = m.G1
	if fH == 1 {
		F = ah
		G = bt
		H = l
		I = ap
		J = af
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = aq
		U = A
		V = B
		W = C
		X = D
		aa = o
		ab = x
		ac = y
		ae = ar
		Y = 5
		goto a
	}
	bu = aW
	goto ag
a0:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(cF)))
	f8 = *(*int64)(unsafe.Add(a, uint32(cF)+4))
	k = fi
	bE = f8
	goto a1
bf:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k
	*(*int64)(unsafe.Add(a, uint32(cJ)+4)) = bE
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	aW = 0
	goto d
a2:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cG = fp
	goto a3
a4:
	cH = 1
	goto a5
a6:
	switch cH {
	case 0:
	case 1:
		goto bb
	default:
		goto bd
	}
	goto a7
a8:
	m.StepsLeft = e - 1
	f9 = Fn9561(m)
	a = m.M
	e = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bf
	}
	bF = f9
	goto a9
ba:
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cU
	cV = 1000000000
	cW = base.I64_div_u_s(bF, cV)
	*(*int64)(unsafe.Add(a, uint32(k))) = cW
	fv = base.I32_div_u_s(base.I32_wrap_i64(bF-cW*cV), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(fv)
	aW = 0
	goto d
bc:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(k))) = a0
	aW = 0
	goto d
be:
	*(*int32)(unsafe.Add(a, _consts[63])) = 28
	aW = -1
	goto d
ah:
	bv = ah + 8
	gg = *(*float64)(unsafe.Add(a, uint32(bv)))
	if bu != 0 {
		goto bg
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(g)))
	cY = cX
	bL = base.F64_add(base.F64_mul(base.F64_convert_i32_s(fJ*1000), float64(1e-09)), base.F64_convert_i64_s(cX))
bh:
	if base.F64_lt(ar, bL) != 0 {
		goto bi
	}
	c4 = float64(0)
bj:
	*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(gg, c4)
	cK = ah + 24
	ga = *(*int64)(unsafe.Add(a, uint32(cK)))
	gb = *(*int64)(unsafe.Add(a, uint32(d+656)))
	aX = cK
	cL = bv
	bG = cY
	bH = gb
	a1 = ga
	goto ai
bg:
	cY = o
	bL = float64(0)
	goto bh
bi:
	c4 = base.F64_sub(bL, ar)
	goto bj
aj:
	m.StepsLeft = e - 1
	gc = Fn7943(m)
	a = m.M
	e = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		F = aX
		G = bu
		H = cL
		I = ap
		J = af
		K = z
		L = q
		N = r
		O = s
		P = t
		Q = u
		R = v
		S = w
		T = aq
		U = A
		V = B
		W = C
		X = D
		aa = bG
		ab = bH
		ac = a1
		ae = ar
		Y = 6
		goto a
	}
	bI = gc
	goto ak
al:
	cZ = bI - bH
	if uint64(bI) < uint64(cZ) {
		goto bk
	}
	c0 = cZ
bl:
	c1 = a1 + c0
	if uint64(c1) < uint64(a1) {
		goto bm
	}
	c2 = c1
bn:
	*(*int64)(unsafe.Add(a, uint32(aX))) = c2
	goto am
bk:
	c0 = 0
	goto bl
bm:
	c2 = -1
	goto bn
ao:
	fO = *(*int32)(unsafe.Add(a, uint32(d+552)))
	if fO == 0 {
		aY = bw
		goto f
	}
	bx = d + 564
	fP = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = fP | 16384
	cM = bx
	goto ap
aq:
	cN = aY
	goto ar
at:
	m.G0 = g + 32
	m.StepsLeft = e
	return cO
}
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, dI, dJ, dK, dL, dM, x, dN, dO, dP, dQ, dR, dS, dT, U, ao int32
	var f, g, b5, ap, t, dU, dV, dW, dX, dY, dZ, d0, e, d1, d2, aq int32
	var c, d3, b6, b7, d4, d5, d6, d7, d8, d9, ea, w, eb, ec, ed, ee int32
	var ef, eg, eh, b8, ei, b9, ej, ek, el, ca, em, en, cb, cc, eo, ep int32
	var eq, er, es, et, cd, eu, ev, ew, ex, ey, ce, ez, u, eA, ar, eB int32
	var a7, eC, eD, cf, cg, as, at, au, eE, V, eF, eG, eH, eI, eJ, H int32
	var eK, eL, eM, eN, eO, eP, W, a8, a9, ba, bb, bc, eQ, eR, eS, eT int32
	var eU, eV, eW, av, eX, ch, ci, eY, eZ, y, e0, cj, e1, e2, ck, aw int32
	var e3, cl, e4, e5, e6, e7, bd, e8, e9, fa, fb, be, bf, bg, bh, fc int32
	var fd, fe, ff, fg, fh, I, fi, fj, fk, cm, cn, fl, bi, fm, co, fn int32
	var cp, bj, X, fo, ax, fp, bk, fq, fr, fs, ft, fu, cq, fv, fw, ay int32
	var cr, fx, fy, fz, fA, fB, fC, fD, cs, fE, ct, z, cu, fF, fG, fH int32
	var cv, fI, fJ, bl, fK, cw, fL, fM, fN, fO, fP, fQ, fR, cx, fS, fT int32
	var fU, cy, fV, cz, fW, bm, fX, cA, cB, fY, fZ, az, cC, f0, cD, aA int32
	var bn, f1, cE, aB, f2, f3, f4, f5, f6, J, f7, f8, f9, ga, gb, gc int32
	var Y, bo, bp, bq, br, bs, gd, ge, gf, gg, gh, gi, gj, aC, gk, cF int32
	var cG, gl, gm, A, gn, cH, gp, gq, cI, aD, gr, cJ, gs, gt, gu, gv int32
	var bt, gw, gx, gy, gz, bu, bv, bw, bx, gA, gB, gC, gD, gE, gF, K int32
	var gG, gH, gI, cK, gJ, cL, d, cM, cN, gK, cO, aE, aF, gL, L, gM int32
	var cP, gN, gO, gP, gQ, gR, gS, by, gT, gU, gV, bz, N, cQ, gW, gX int32
	var gY, gZ, g0, g1, g2, cR, g3, g4, cS, cT, g5, cU, cV, B, g6, bA int32
	var g7, cW, g8, g9, ha, hb, cX, cY, hc, hd, he, hf, hg, hh, hi, bB int32
	var hj, hk, hl, cZ, hm, c0, aG, hn, c1, bC, ho, c2, hp, hq, hr, hs int32
	var ht, O, hu, hv, hw, hx, hy, hz, aH, c3, h, Z, c4, aa, hA, hB int32
	var hC, hD, hE, hF, hG, ab, hH, hI, bD, P, s, hJ, hK, c5, c6, bE int32
	var Q, aI, hL, aJ, bF, bG, hM, c7, hN, hO, c8, hP, c9, hQ, da, aK int32
	var R, ac, hR, db, hS, S, hT, hU, hV, hW, hX, ad, hY, hZ, h0, h1 int32
	var h2, dc, dd, de, bH, aL, h3, h4, h5, h6, h7, h8, h9, aM, ia, ib int32
	var df, ic, id, ae, aN, aO, ie, dg, ig, dh, ih, ii, bI, ij, aP, ik int32
	var di, aQ, il, im, dj, in, af, io, dk, dl, bJ, bK, ip, iq, ir, dm int32
	var is, dn, it, bL, bM, bN, bO, iu, iv, iw, ix, iy, iz, ag, iA, iB int32
	var iC, do, dp, iD, aR, iE, dq, aS, iF, iG, iH, iI, iJ, iK, dr, bP int32
	var iL, aT, ah, aU, aV, iM, iN, iO, aW, aX, aY, aZ, a0, iP, iQ, iR int32
	var iS, iT, iU, T, iV, iW, iX, iY, ai, bQ, bR, iZ, aj, ak, C, D int32
	var i0, i1, i2, al, v, am, bS, i3, bT, a1, ds, i4, a2, bU, i5, i6 int32
	var i7, a3, bV, i8, dt, du, i9, dv, dw, dx, dy, E, an, F, ja, jb int32
	var a4, a5, jc, jd, je, bW, jf, dz, bX, bY, bZ, b0, b1, b2, b3, jg int32
	var jh, a6, ji, jj, jk, dA, dB, dC, dD, dE, dF, dG, dH, jl, jm, b4 int32
	var jn, jo, jp, i, j, k, l, n, o, p, q, jq, jr, js, jt, ju int32
	var jv, G, jw, jx, jy int32
	_, _ = g8, iG
	r = 0
	dI = m.G1
	if dI == 2 {
		goto v
	}
	U = l0
	ao = l1
	f = l2
	g = l3
	b5 = r
	ap = r
	t = r
w:
	dU = m.G1
	if dU == 2 {
		goto x
	}
	e = r
y:
	d1 = m.G1
	if d1 == 0 {
		goto z
	}
	c = b5
A:
	d3 = m.G1
	b6 = 0
	if base.B2i32(d3 == b6)|base.B2i32(e == b6) != 0 {
		goto B
	}
	u = U
C:
	eA = m.G1
	if eA == 0 {
		goto D
	}
	ar = ao
E:
	eB = m.G1
	if eB == 0 {
		goto F
	}
	as = u
	at = ar
	au = ap
G:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
	bi = as
I:
	fm = m.G1
	if fm == 0 {
		goto J
	}
	cp = bi
	bj = at
	X = au
K:
	fo = m.G1
	if fo != 0 {
		goto L
	}
	ax = c + 44
M:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	cz = ax
O:
	fW = m.G1
	if fW == 0 {
		goto P
	}
	aA = cz
	bn = bj
Q:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	cL = aA
S:
	d = cL
	cM = bn
	cN = X
T:
	gK = m.G1
	if gK == 0 {
		goto U
	}
	aE = cM
	aF = cN
V:
	gL = m.G1
	if gL == 0 {
		goto W
	}
	L = aF
X:
	gM = m.G1
	if L != 0 {
		goto Y
	}
	cP = 1
Z:
	if cP != 0 {
		goto aa
	}
	aG = aE
ab:
	hn = m.G1
	if hn == 0 {
		goto ac
	}
	bC = g
ad:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
af:
	ai = aG
	bQ = bC
	bR = L
h:
	iZ = m.G1
	if iZ == 0 {
		goto ag
	}
	aj = f
	ak = bQ
	C = bR
	D = t
ah:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	i2 = m.G1
	if i2 == 0 {
		goto ak
	}
	v = ai
	am = aj
	bS = ak
al:
	i3 = m.G1
	if i3 == 0 {
		goto am
	}
	a2 = d
	bU = bS
an:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(e == 7) != 0 {
		goto ao
	}
ap:
	i7 = m.G1
	if i7 == 0 {
		goto aq
	}
	a3 = a2
	bV = bU
i:
	i8 = m.G1
	if i8 == 0 {
		goto ar
	}
	dt = a3
	du = bV
as:
	i9 = m.G1
	if i9 == 0 {
		goto at
	}
	dx = v
	dy = du
au:
	E = dt
	an = dx
	F = dy
b:
	ja = m.G1
	if ja == 0 {
		goto av
	}
	a4 = an
	a5 = am
aw:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	bW = E
ay:
	jf = m.G1
	if jf == 0 {
		goto az
	}
	dz = bW
	bX = a4
	bY = a5
	bZ = F
	b0 = c
	b1 = e
	b2 = C
	b3 = D
aA:
	jg = m.G1
	if jg == 0 {
		goto aB
	}
	a6 = dz
aC:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(b1 == 9) != 0 {
		goto aD
	}
aE:
	jk = m.G1
	if jk == 0 {
		goto aF
	}
	dA = a6
	dB = bX
	dC = bY
	dD = bZ
	dE = b0
	dF = b1
	dG = b2
	dH = b3
aG:
	jl = m.G1
	if jl == 0 {
		goto aH
	}
	b4 = dA
aI:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(dF == 10) != 0 {
		goto aJ
	}
aK:
	jp = m.G1
	if jp == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 28
	dM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(x)))
	dO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	U = dN
	ao = dT
	f = dO
	g = dP
	b5 = dQ
	ap = dR
	t = dS
	goto w
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = q
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = p
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 28
	m.StepsLeft = b
	return 0
x:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	e = d0
	goto y
z:
	d2 = m.G0
	aq = d2 - 48
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = U
	c = aq
	goto A
B:
	b7 = 0
	d4 = m.G1
	if d4 == 2 {
		goto aM
	}
	w = U
aN:
	eb = m.G1
	if eb == 2 {
		goto aO
	}
	b8 = b7
aP:
	ei = m.G1
	if ei != 0 {
		goto aQ
	}
	b9 = base.B2i32(w == 0)
aR:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
aT:
	el = m.G1
	ca = 0
	if base.B2i32(el == ca)|base.B2i32(b8 == ca) != 0 {
		goto aU
	}
	cb = w
aV:
	cc = cb
aW:
	eo = m.G1
	if eo == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ez = m.G1
	if ez == 1 {
		i = U
		j = ao
		k = f
		l = g
		n = c
		o = ap
		p = t
		q = 0
		goto a
	}
	u = ce
	goto C
aM:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	w = ea
	goto aN
aY:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + cd
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = w
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + cd
	ce = 0
	goto j
aO:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	b8 = eh
	goto aP
aQ:
	b9 = b7
	goto aR
aS:
	if b9 != 0 {
		goto k
	}
	if w&3 != 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if ek&31 == 7 {
		cc = w
		goto aW
	}
k:
	goto aT
aU:
	m.StepsLeft = b - 1
	em = Fn5987(m, w, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto aY
	}
	cb = em
	goto aV
aX:
	ce = cc
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	ar = base.B2i32(u == 2)
	goto E
F:
	if ar != 0 {
		cp = u
		bj = ar
		X = ap
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a7&8192 != 0 {
		goto aZ
	}
	eC = *(*int32)(unsafe.Add(a, uint32(u+20)))
	eD = *(*int32)(unsafe.Add(a, uint32(u+12)))
	cf = eC
	cg = eD
a0:
	as = cg
	at = cf
	au = a7
	goto G
aZ:
	cf = u + 12
	cg = int32(uint32(a7)>>15) & 127
	goto a0
H:
	V = 0
	eF = m.G1
	if eF == 2 {
		goto a1
	}
	W = as
	a8 = at
	a9 = V
	ba = V
	bb = V
	bc = V
a2:
	eQ = m.G1
	if eQ == 2 {
		goto a3
	}
	av = V
a4:
	eX = m.G1
	ch = 0
	if base.B2i32(eX == ch)|base.B2i32(av == ch) != 0 {
		goto a5
	}
	y = bb
a6:
	e0 = m.G1
	if e0 == 0 {
		goto a7
	}
	aw = ba
a8:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(av == 1) != 0 {
		goto a9
	}
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
	bd = W
bc:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(av == 2) != 0 {
		goto bd
	}
be:
	fa = m.G1
	if fa == 0 {
		goto bf
	}
l:
	fb = m.G1
	if fb == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cn = 1
	fl = m.G1
	if fl == cn {
		i = as
		j = at
		k = f
		l = g
		n = c
		o = au
		p = t
		q = cn
		goto a
	}
	bi = cm
	goto I
a1:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 24
	eJ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(H)))
	eL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	W = eK
	a8 = eP
	a9 = eL
	ba = eN
	bb = eO
	bc = eM
	goto a2
d:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = bh
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bg
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	cm = 0
	goto m
a3:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	av = eW
	goto a4
a5:
	ci = 0
	m.StepsLeft = b - 1
	eY = Fn4367(m, ci, 96, 18066108)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		be = W
		bf = ba
		bg = bb
		bh = ci
		goto d
	}
	y = eY
	goto a6
a7:
	cj = y + 20
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if e1&1 != 0 {
		goto bh
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = e2
bi:
	aw = ck
	goto a8
bh:
	ck = cj
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn6436(m, W, a8, a9, y)
	a = m.M
	b = m.StepsLeft
	cl = 1
	e4 = m.G1
	if e4 == cl {
		be = W
		bf = aw
		bg = y
		bh = cl
		goto d
	}
	goto ba
bb:
	if bc != 0 {
		goto l
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+33))))
	if e6&32 == 0 {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = e7
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3887(m, bd, 16894553, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		be = bd
		bf = aw
		bg = y
		bh = 2
		goto d
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cm = y
	goto m
J:
	co = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = co
	fn = *(*int32)(unsafe.Add(a, uint32(co)))
	d = bi
	cM = fn
	cN = au
	goto T
L:
	ax = cp
	goto M
N:
	bk = 0
	fq = m.G1
	if fq == 2 {
		goto bj
	}
	ay = ax
	cr = bk
bk:
	fx = m.G1
	if fx == 2 {
		goto bl
	}
	cs = bk
bm:
	fE = m.G1
	if fE == 0 {
		goto bn
	}
	z = cr
	cu = bk
bo:
	fF = m.G1
	if fF == 0 {
		goto bp
	}
bq:
	fH = m.G1
	cv = 0
	if base.B2i32(fH == cv)|base.B2i32(cs == cv) != 0 {
		goto br
	}
	bl = z
bs:
	fK = m.G1
	if fK == 0 {
		goto bt
	}
bu:
	cw = bl
bv:
	fL = m.G1
	if fL == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fV = m.G1
	if fV == 1 {
		i = ax
		j = bj
		k = f
		l = g
		n = c
		o = X
		p = t
		q = 2
		goto a
	}
	cz = cy
	goto O
bj:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 8
	fu = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(cq)))
	fw = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ay = fv
	cr = fw
	goto bk
bx:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ay
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = z
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 8
	cy = 0
	goto n
bl:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	cs = fD
	goto bm
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(ay)))
	z = ct
	cu = base.B2i32(ct == 0)
	goto bo
bp:
	if cu != 0 {
		goto o
	}
	if z&3 != 0 {
		goto o
	}
	fG = *(*int32)(unsafe.Add(a, uint32(z)))
	if fG&31 == 5 {
		cw = z
		goto bv
	}
o:
	goto bq
br:
	m.StepsLeft = b - 1
	fI = Fn5985(m, z, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bx
	}
	bl = fI
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl
	goto bu
bw:
	cy = cw
	goto n
P:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fX = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	cA = base.B2i32(fX != 1)
	if cA == 0 {
		goto by
	}
	cD = cA
bz:
	aA = c + 44
	bn = cD
	goto Q
by:
	cB = bm + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if fY&32 != 0 {
		goto bA
	}
	az = cB
bB:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	f0 = base.B2i32(cC == 45)
	if cC == 45 {
		dz = f0
		bX = az
		bY = f
		bZ = g
		b0 = c
		b1 = e
		b2 = X
		b3 = t
		goto aA
	}
	cD = az
	goto bz
bA:
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)))
	az = fZ
	goto bB
R:
	cE = 1
	aB = 0
	f2 = m.G1
	if f2 == 2 {
		goto bC
	}
	Y = cE
	bo = aA
	bp = cE
	bq = aB
	br = aB
	bs = aB
bD:
	gd = m.G1
	if gd == 2 {
		goto bE
	}
	aC = aB
bF:
	gk = m.G1
	cF = 0
	if base.B2i32(gk == cF)|base.B2i32(aC == cF) != 0 {
		goto bG
	}
	A = br
bH:
	gn = m.G1
	if gn == 0 {
		goto bI
	}
	aD = bq
bJ:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aC == 1) != 0 {
		goto bK
	}
bL:
	gt = m.G1
	if gt == 0 {
		goto bM
	}
	bt = Y
bN:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(aC == 2) != 0 {
		goto bO
	}
bP:
	gy = m.G1
	if gy == 0 {
		goto bQ
	}
p:
	gz = m.G1
	if gz == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gJ = m.G1
	if gJ == 1 {
		i = aA
		j = bn
		k = f
		l = g
		n = c
		o = X
		p = t
		q = 3
		goto a
	}
	cL = cK
	goto S
bC:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 24
	f6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(J)))
	f8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(J)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Y = f7
	bo = gc
	bp = f8
	bq = ga
	br = gb
	bs = f9
	goto bD
e:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bx
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bw
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 24
	cK = 0
	goto q
bE:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	aC = gj
	goto bF
bG:
	cG = 0
	m.StepsLeft = b - 1
	gl = Fn4367(m, cG, 96, 18066108)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		bu = Y
		bv = bq
		bw = br
		bx = cG
		goto e
	}
	A = gl
	goto bH
bI:
	cH = A + 20
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if gp&1 != 0 {
		goto bS
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = gq
bT:
	aD = cI
	goto bJ
bS:
	cI = cH
	goto bT
bK:
	m.StepsLeft = b - 1
	Fn6436(m, Y, bo, bp, A)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gs = m.G1
	if gs == cJ {
		bu = Y
		bv = aD
		bw = A
		bx = cJ
		goto e
	}
	goto bL
bM:
	if bs != 0 {
		goto p
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aD+33))))
	if gu&32 == 0 {
		goto p
	}
	gv = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = gv
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn3887(m, bt, 16894553, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		bu = bt
		bv = aD
		bw = A
		bx = 2
		goto e
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cK = A
	goto q
U:
	cO = 2
	aE = cO
	aF = base.B2i32(d != cO)
	goto V
W:
	if aF != 0 {
		L = base.B2i32(g == 2)
		goto X
	}
	ai = g
	bQ = g
	bR = aF
	goto h
Y:
	cP = gM
	goto Z
aa:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 4) != 0 {
		goto bU
	}
	c0 = aE
bV:
	aG = c0
	goto ab
bU:
	gO = m.G1
	if gO == 2 {
		goto bW
	}
	bz = d
	N = g
	cQ = r
bX:
	gW = m.G1
	if gW == 2 {
		goto bY
	}
	cR = r
bZ:
	g3 = m.G1
	if g3 == 0 {
		goto b0
	}
	cV = r
	B = cQ
b1:
	g6 = m.G1
	if g6 == 0 {
		goto b2
	}
	bA = bz
b3:
	g7 = m.G1
	cW = 0
	if base.B2i32(g7 == cW)|base.B2i32(cR == cW) != 0 {
		goto b4
	}
b5:
	ha = m.G1
	if ha != 0 {
		goto b6
	}
	hb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cX = hb
b7:
	cY = cX
b8:
	hc = m.G1
	if hc == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = m.G1
	if hm == 1 {
		i = d
		j = aE
		k = f
		l = g
		n = c
		o = L
		p = t
		q = 4
		goto a
	}
	c0 = cZ
	goto bV
bW:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 12
	gS = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(by)))
	gU = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = gT
	N = gU
	cQ = gV
	goto bX
ca:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = B
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 12
	cZ = 0
	goto r
bY:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cR = g2
	goto bZ
b0:
	g4 = m.G0
	cS = g4 - 16
	m.G0 = cS
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	if cT&32768 == 0 {
		goto cb
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	cU = g5
cc:
	cV = cU
	B = cS
	goto b1
cb:
	cU = int32(uint32(cT)>>16) & 15
	goto cc
b2:
	if cV == 0 {
		cY = 2
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bz
	bA = B + 8
	goto b3
b4:
	m.StepsLeft = b - 1
	g8 = Fn4625(m, N, 3549, bA)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto ca
	}
	goto b5
b6:
	cX = N
	goto b7
b9:
	m.G0 = B + 16
	cZ = cY
	goto r
ac:
	c1 = base.B2i32(f == 2)
	if f == 2 {
		ai = aG
		bQ = c1
		bR = L
		goto h
	}
	bC = c1
	goto ad
ae:
	c2 = 0
	hp = m.G1
	if hp == 2 {
		goto cd
	}
	aH = f
	c3 = c2
	h = d
	Z = c2
	c4 = r
	aa = r
ce:
	hA = m.G1
	if hA == 2 {
		goto cf
	}
	ab = r
cg:
	hH = m.G1
	if hH == 0 {
		goto ch
	}
	P = c3
	s = c4
ci:
	hJ = m.G1
	if hJ == 0 {
		goto cj
	}
	bE = P
	Q = Z
	aI = aa
ck:
	hL = m.G1
	if hL == 0 {
		goto cl
	}
	bG = bE
cm:
	hM = m.G1
	c7 = 0
	if base.B2i32(hM == c7)|base.B2i32(ab == c7) != 0 {
		goto cn
	}
co:
	hO = m.G1
	if hO == 0 {
		goto cp
	}
	c8 = bG
cq:
	hP = m.G1
	if hP == 0 {
		goto cr
	}
	aK = c8
	R = h
	ac = aI
cs:
	hR = m.G1
	if ac != 0 {
		goto ct
	}
	db = 1
cu:
	if db != 0 {
		goto cv
	}
	bP = aK
cw:
	iL = m.G1
	if iL == 0 {
		goto cx
	}
	aT = bP
	ah = R
	aU = Q
	aV = ac
f:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(ab == 3) != 0 {
		goto cy
	}
cz:
	iO = m.G1
	if iO == 0 {
		goto cA
	}
s:
	iY = m.G1
	if iY == 1 {
		i = d
		j = aG
		k = f
		l = bC
		n = c
		o = L
		p = t
		q = 5
		goto a
	}
	goto af
cd:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 24
	ht = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(O)))
	hv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(O)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aH = hz
	c3 = hv
	h = hu
	Z = hy
	c4 = hw
	aa = hx
	goto ce
c:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = a0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aX
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = aY
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 24
	goto s
cf:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	ab = hG
	goto cg
ch:
	hI = m.G0
	bD = hI - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = h
	P = base.B2i32(h == 0)
	s = bD
	goto ci
cj:
	if P != 0 {
		aT = P
		ah = h
		aU = Z
		aV = aa
		goto f
	}
	if h&3 != 0 {
		aT = P
		ah = h
		aU = Z
		aV = aa
		goto f
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)))
	if hK&31 != 12 {
		aT = P
		ah = h
		aU = Z
		aV = aa
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	c6 = c5 & -2
	bE = c6
	Q = c5
	aI = c6
	goto ck
cl:
	aJ = bE
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 18066108 {
		c8 = aJ
		goto cq
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	if bF != 0 {
		aJ = bF
		goto cB
	}
	bG = bF
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn3913(m, aI, 18066108)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		aW = bG
		aX = h
		aY = Q
		aZ = aI
		a0 = 0
		goto c
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	c9 = h + 20
	if Q&1 != 0 {
		goto cC
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = hQ
cD:
	aK = 0
	R = da
	ac = base.B2i32(aH == 2)
	goto cs
cC:
	da = c9
	goto cD
ct:
	db = hR
	goto cu
cv:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(ab == 1) != 0 {
		goto cE
	}
	aR = aK
cF:
	iE = m.G1
	if iE == 0 {
		goto cG
	}
	aS = aR
cH:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(ab == 2) != 0 {
		goto cI
	}
cJ:
	iI = m.G1
	if iI != 0 {
		goto cK
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(R+88))) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dr = iK
cL:
	bP = dr
	goto cw
cE:
	S = 0
	hT = m.G1
	if hT == 2 {
		goto cM
	}
	dc = S
	dd = S
	de = S
	bH = S
	aL = S
cN:
	h3 = m.G1
	if h3 == 2 {
		goto cO
	}
	aM = S
cP:
	ia = m.G1
	if ia == 0 {
		goto cQ
	}
	ae = dc
	aN = dd
	aO = de
cR:
	ie = m.G1
	if aN != 0 {
		goto cS
	}
	dg = 1
cT:
	if dg != 0 {
		goto cU
	}
	aP = ae
cV:
	ik = m.G1
	if ik == 0 {
		goto cW
	}
	aQ = aN
cX:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aM == 1) != 0 {
		goto cY
	}
	af = aP
cZ:
	io = m.G1
	if io == 0 {
		goto c0
	}
	bJ = aQ
	bK = aL
c1:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aM == 2) != 0 {
		goto c2
	}
	dm = bH
c3:
	is = m.G1
	if is == 0 {
		goto c4
	}
c5:
	dn = af
c6:
	it = m.G1
	if it == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dp = 1
	iD = m.G1
	if iD == dp {
		aW = aK
		aX = R
		aY = Q
		aZ = ac
		a0 = dp
		goto c
	}
	aR = do
	goto cF
cM:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 20
	hX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(ad)))
	hZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dc = hY
	dd = hZ
	de = h0
	bH = h2
	aL = h1
	goto cN
g:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = bO
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bL
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bH
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 20
	do = 0
	goto t
cO:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	aM = h9
	goto cP
cQ:
	ib = m.G0
	df = ib - 16
	m.G0 = df
	ic = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	id = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	ae = ic
	aN = base.B2i32(id == 0)
	aO = df
	goto cR
cS:
	dg = ie
	goto cT
cU:
	ig = m.G1
	dh = 0
	if base.B2i32(ig == dh)|base.B2i32(aM == dh) != 0 {
		goto c8
	}
	bI = ae
c9:
	ij = m.G1
	if ij == 0 {
		dn = bI
		goto c6
	}
	aP = bI
	goto cV
c8:
	m.StepsLeft = b - 1
	ih = Fn4357(m, ae, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		bL = ae
		bM = aN
		bN = aL
		bO = 0
		goto g
	}
	bI = ih
	goto c9
cW:
	di = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = di
	aQ = di
	goto cX
cY:
	m.StepsLeft = b - 1
	im = Fn4356(m, aQ, aP, 7, 24)
	a = m.M
	b = m.StepsLeft
	dj = 1
	in = m.G1
	if in == dj {
		bL = aP
		bM = aQ
		bN = aL
		bO = dj
		goto g
	}
	af = im
	goto cZ
c0:
	dk = af + 20
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = af + 12
	*(*int64)(unsafe.Add(a, uint32(dl))) = 0
	bJ = dk
	bK = dl
	goto c1
c2:
	m.StepsLeft = b - 1
	iq = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bL = af
		bM = bJ
		bN = bK
		bO = 2
		goto g
	}
	dm = iq
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dm
	goto c5
c7:
	m.G0 = aO + 16
	do = dn
	goto t
cG:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = dq
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR
	aS = s + 8
	goto cH
cI:
	m.StepsLeft = b - 1
	iG = Fn4625(m, aH, 3551, aS)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		aW = aS
		aX = R
		aY = Q
		aZ = ac
		a0 = 2
		goto c
	}
	goto cJ
cK:
	dr = aS
	goto cL
cx:
	*(*int32)(unsafe.Add(a, uint32(R+84))) = bP
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 4
	m.G0 = s + 16
	goto s
cy:
	m.StepsLeft = b - 1
	Fn3914(m, ah, 16857599)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		aW = aT
		aX = ah
		aY = aU
		aZ = aV
		a0 = 3
		goto c
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aj = c + 40
	ak = c + 32
	C = c + 28
	D = c + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4958(m, aj, 0, ai, ak, C, D)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		i = d
		j = ai
		k = aj
		l = ak
		n = c
		o = C
		p = D
		q = 6
		goto a
	}
	goto aj
ak:
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if al&16384 != 0 {
		dA = d
		dB = al
		dC = aj
		dD = ak
		dE = c
		dF = e
		dG = C
		dH = D
		goto aG
	}
	v = al
	am = int32(uint32(al)>>26) & 5
	bS = base.B2i32(al&1 == 0)
	goto al
am:
	if bS == 0 {
		goto da
	}
	a1 = 16783853
	switch am - 1 {
	case 0:
		a3 = d
		bV = a1
		goto i
	case 1, 2:
		goto u
	case 3:
		E = d
		an = v
		F = a1
		goto b
	case 4:
		dt = d
		du = a1
		goto as
	default:
		ds = a1
	}
db:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	i4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = i4
	bU = ds
	goto an
u:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	bT = 16908872
	switch am - 1 {
	case 0:
		a3 = d
		bV = bT
		goto i
	case 1, 2:
		goto u
	case 3:
		E = d
		an = v
		F = bT
		goto b
	case 4:
	default:
		ds = bT
		goto db
	}
	E = d
	an = v
	F = 16955407
	goto b
ao:
	m.StepsLeft = b - 1
	Fn3887(m, a2, 16783058, c)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		i = a2
		j = v
		k = am
		l = bU
		n = c
		o = C
		p = D
		q = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	E = a3
	an = v
	F = 16831444
	goto b
at:
	dv = v & 32768
	if dv != 0 {
		goto dc
	}
	dw = 16955392
dd:
	dx = dv
	dy = dw
	goto au
dc:
	dw = 16955377
	goto dd
av:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = jb
	a5 = c + 12
	goto aw
ax:
	m.StepsLeft = b - 1
	jd = Fn4965(m, E, F, a4, a5)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		i = E
		j = a4
		k = a5
		l = F
		n = c
		o = C
		p = D
		q = 8
		goto a
	}
	bW = jd
	goto ay
az:
	m.G0 = c + 48
	m.StepsLeft = b
	return bW
aB:
	jh = *(*int32)(unsafe.Add(a, _consts[68]))
	a6 = jh
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3887(m, a6, 16875336, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		i = a6
		j = bX
		k = bY
		l = bZ
		n = b0
		o = b2
		p = b3
		q = 9
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = jm
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3887(m, b4, 16895111, 0)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		i = b4
		j = dB
		k = dC
		l = dD
		n = dE
		o = dG
		p = dH
		q = 10
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bS, bT, bU, bV, bW, i, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, f, j, T, U, d, V, D, an, aV, ao int32
	var aW, aX, aY, aZ, a0, cc, cd, ce, cf, cg, ch, ci, h, cj, ck, a1 int32
	var cl, cm, cn, co, ap, cp, a2, W, a3, cq, cr, a4, X, aq, Y, g int32
	var u, v, w, cs, a5, ct, cu, e, cv, ar, cw, a6, a7, a8, as, cx int32
	var cy, cz, cA, at, Z, aa, au, av, cB, cC, a9, cD, c, cE, cF, ba int32
	var bb, bc, aw, cG, bd, ax, ay, az, cH, be, cI, cJ, E, cK, aA, bf int32
	var y, ab, cL, bg, cM, cN, F, cO, bh, ac, cP, bi, cQ, cR, z, cS int32
	var bj, aB, cT, K, G, cU, cV, cW, bk, cX, bl, cY, cZ, H, c0, aC int32
	var bm, ad, C, c1, bn, c2, c3, L, c4, bo, aD, c5, bp, aE, ae, c6 int32
	var bq, c7, c8, N, c9, aF, aG, br, aH, da, af, db, bs, dc, dd, ag int32
	var de, bt, aI, df, bu, bv, bw, A, I, J, dg, dh, ah, B, di, O int32
	var dj, aJ, dk, dl, bx, ai, dm, aK, by, dn, do, aL, bz, dp, dq, aM int32
	var bA, dr, ds, bB, aj, dt, aN, aO, P, du, bC, dv, dw, aP, dx, dy int32
	var ak, dz, bD, dA, bE, dB, dC, Q, dD, aQ, bF, bG, bH, bI, bJ, aR int32
	var aS, dE, al, dF, bK, dG, dH, R, dI, aT, aU, am, bL, dJ, bM, dK int32
	var dL, S, dM, bN, bO, bP, k, l, n, o, p, q, r, s, dN, dO int32
	var dP, dQ, dR, dS, t, dT, dU, dV int32
	var bQ, bR int64
	x = 0
	bS = m.G1
	if bS == 2 {
		goto f
	}
	f = l0
	j = l1
	T = l2
	U = l3
	d = l4
	V = l5
	D = l6
	an = x
	aV = x
	ao = x
	aW = x
	aX = x
	aY = x
	aZ = x
	a0 = x
g:
	cc = m.G1
	if cc == 2 {
		goto h
	}
	h = x
i:
	cj = m.G1
	if cj == 0 {
		goto j
	}
	X = U
	aq = aV
	Y = aW
	g = aX
	u = aY
	v = aZ
	w = a0
k:
	cs = m.G1
	a5 = 0
	if base.B2i32(cs == a5)|base.B2i32(h == a5) != 0 {
		goto l
	}
	e = X
m:
	cv = m.G1
	if cv == 0 {
		goto n
	}
	Z = an
	aa = aq
	au = ao
	av = Y
o:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	c = av
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	ax = Z
	ay = aa
	az = au
s:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	E = az
u:
	cK = m.G1
	if cK == 0 {
		goto v
	}
	y = ax
	ab = ay
w:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
	F = E
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	ac = ab
A:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto B
	}
	z = F
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	K = y
	G = ac
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 5) != 0 {
		goto F
	}
G:
	cW = m.G1
	if V != 0 {
		goto H
	}
	bk = 1
I:
	if bk != 0 {
		goto J
	}
	aG = K
	br = G
	aH = z
K:
	da = m.G1
	if da == 0 {
		goto L
	}
	af = br
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 9) != 0 {
		goto N
	}
	ag = aG
O:
	de = m.G1
	if de == 0 {
		goto P
	}
	bv = af
	bw = aH
Q:
	A = ag
	I = bv
	J = bw
R:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	ah = j
	B = e
T:
	di = m.G1
	if di == 0 {
		goto U
	}
	P = ah
V:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 10) != 0 {
		goto W
	}
X:
	dw = m.G1
	if dw == 0 {
		ak = P
		goto Y
	}
	aP = P
Z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 11) != 0 {
		goto aa
	}
ab:
	ak = aP
Y:
	dz = m.G1
	if V != 0 {
		goto ac
	}
	bD = 1
ad:
	if bD != 0 {
		goto ae
	}
	bJ = ak
	aR = B
	aS = A
af:
	dE = m.G1
	if dE == 0 {
		goto ag
	}
	al = bJ
ah:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 13) != 0 {
		goto ai
	}
	R = aS
aj:
	dI = m.G1
	if dI == 0 {
		goto ak
	}
	am = aR
	bL = d
al:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 14) != 0 {
		goto am
	}
	S = f
an:
	dM = m.G1
	if dM == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
f:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 60
	bW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = bX
	j = cb
	T = bY
	U = bZ
	d = b0
	V = b1
	D = b2
	an = b3
	aV = b4
	ao = b5
	aW = b7
	aX = b6
	aY = b8
	aZ = b9
	a0 = ca
	goto g
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = s
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = w
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 60
	m.StepsLeft = b
	return
h:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	h = ci
	goto i
j:
	ck = m.G0
	a1 = ck - 96
	m.G0 = a1
	cl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	cn = *(*int32)(unsafe.Add(a, uint32(D+84)))
	co = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(cn+co<<2-4)))
	if ap&1 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	cp = Fn7835(m, ap)
	a = m.M
	b = m.StepsLeft
	a2 = cp
ar:
	W = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cq = base.B2i32(a3&16 == W)
	if a3&16 == W {
		goto as
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a4 = cr
at:
	X = a4 + 44
	aq = cq
	Y = W
	g = a1
	u = cl
	v = cm
	w = a2
	goto k
aq:
	a2 = ap<<8 | 14
	goto ar
as:
	a4 = W
	goto at
l:
	m.StepsLeft = b - 1
	ct = Fn5309(m, X, 36)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		k = j
		l = X
		n = d
		o = an
		p = aq
		q = ao
		r = Y
		s = 0
		goto a
	}
	e = ct
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	ar = f + 8
	cw = *(*int32)(unsafe.Add(a, uint32(ar)))
	a6 = cw + 68
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7 + 1
	bQ = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bQ
	a8 = 16
	*(*int64)(unsafe.Add(a, uint32(e+a8))) = bQ
	*(*int32)(unsafe.Add(a, uint32(e+12))) = a7
	as = e + 32
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cy = cx & 192
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cy)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cz&a8 != 0 {
		goto au
	}
	at = Y
av:
	Z = ar
	aa = at + 44
	au = as
	av = at
	goto o
au:
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = cA
	goto av
p:
	m.StepsLeft = b - 1
	cC = Fn5309(m, aa, 36)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cD = m.G1
	if cD == a9 {
		k = j
		l = e
		n = d
		o = Z
		p = aa
		q = au
		r = av
		s = a9
		goto a
	}
	c = cC
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	ba = cF + 68
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc
	bR = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = bR
	*(*int64)(unsafe.Add(a, uint32(c+16))) = bR
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bb
	aw = c + 32
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bd = cG & 192
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bd)
	ax = aw
	ay = bd
	az = bc
	goto s
t:
	be = 0
	m.StepsLeft = b - 1
	cI = Fn5305(m, f, v, u, 14, be, be)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = j
		l = e
		n = d
		o = ax
		p = ay
		q = az
		r = c
		s = 2
		goto a
	}
	E = cI
	goto u
v:
	aA = d + 12
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = bf
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 13
	y = aA
	ab = g + 80
	goto w
x:
	bg = 3
	m.StepsLeft = b - 1
	cM = Fn5308(m, f, v, u, 62, bg, ab)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		k = j
		l = e
		n = d
		o = y
		p = ab
		q = E
		r = c
		s = bg
		goto a
	}
	F = cM
	goto y
z:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = F
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = e
	ac = g - -64
	goto A
B:
	bi = 1
	m.StepsLeft = b - 1
	cQ = Fn5308(m, f, v, u, 15, bi, ac)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == bi {
		k = j
		l = e
		n = d
		o = y
		p = ac
		q = F
		r = c
		s = 4
		goto a
	}
	z = cQ
	goto C
D:
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = bj
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = z
	aB = e + 28
	cT = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cT + 1
	K = aB
	G = j + 20
	goto E
F:
	m.StepsLeft = b - 1
	Fn5352(m, f, w, G, u, d, D)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		k = j
		l = e
		n = d
		o = K
		p = G
		q = z
		r = c
		s = 5
		goto a
	}
	goto G
H:
	bk = cW
	goto I
J:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	H = K
ax:
	c0 = m.G1
	if c0 == 0 {
		goto ay
	}
	ad = G
	C = z
az:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 7) != 0 {
		goto aA
	}
	L = H
aB:
	c4 = m.G1
	if c4 == 0 {
		goto aC
	}
	aE = L
	ae = ad
aD:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
	N = aE
aF:
	c9 = m.G1
	if c9 == 0 {
		goto aG
	}
	aG = N
	br = ae
	aH = C
	goto K
aw:
	bl = 0
	m.StepsLeft = b - 1
	cY = Fn5305(m, f, v, u, 18, bl, bl)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		k = j
		l = e
		n = d
		o = K
		p = G
		q = z
		r = c
		s = 6
		goto a
	}
	H = cY
	goto ax
ay:
	aC = d + 12
	bm = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bm
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c
	ad = g + 48
	C = aC
	goto az
aA:
	bn = 1
	m.StepsLeft = b - 1
	c2 = Fn5308(m, f, v, u, 21, bn, ad)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == bn {
		k = j
		l = e
		n = d
		o = H
		p = ad
		q = C
		r = c
		s = 7
		goto a
	}
	L = c2
	goto aB
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bo
	*(*int32)(unsafe.Add(a, uint32(C))) = L
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = L
	aD = c + 28
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	bp = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bp
	aE = aD
	ae = bp
	goto aD
aE:
	bq = 0
	m.StepsLeft = b - 1
	c7 = Fn5305(m, f, v, u, 9, bq, bq)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		k = j
		l = e
		n = d
		o = aE
		p = ae
		q = C
		r = c
		s = 8
		goto a
	}
	N = c7
	goto aF
aG:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = N
	A = N
	I = ae
	J = aF
	goto R
L:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = c
	af = g + 32
	goto M
N:
	bs = 1
	m.StepsLeft = b - 1
	dc = Fn5308(m, f, v, u, 21, bs, af)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == bs {
		k = j
		l = e
		n = d
		o = aG
		p = af
		q = aH
		r = c
		s = 9
		goto a
	}
	ag = dc
	goto O
P:
	bt = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bt
	*(*int32)(unsafe.Add(a, uint32(bt+4))) = ag
	aI = c + 28
	df = *(*int32)(unsafe.Add(a, uint32(aI)))
	bu = df + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu
	bv = bu
	bw = aI
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(A+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = A
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e
	dh = *(*int32)(unsafe.Add(a, uint32(j+36)))
	ah = base.B2i32(T == 0)
	B = dh
	goto T
U:
	if ah != 0 {
		aP = ah
		goto Z
	}
	O = 0
	dj = m.G0
	aJ = dj - 16
	if w == O {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if dk&31 != 20 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(w+16)))
	aO = dl
c:
	P = aO
	goto V
b:
	if 44799 < uint32(w) {
		goto aH
	}
	bx = 8
aI:
	ai = int32(uint32(w) >> (uint(bx) % 32))
	if ai == 0 {
		aN = O
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(dm) <= uint32(ai) {
		aN = O
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aK
	by = aK + 20
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if dn&1 == 0 {
		goto aJ
	}
	aL = by
aK:
	bz = int32(uint32(ai) >> 9)
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(dp) <= uint32(bz) {
		aj = O
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(dq+bz<<2)))
	if aM == 0 {
		aj = O
		goto e
	}
	bA = aM + 20
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aM+16))))
	if dr&1 != 0 {
		goto aL
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = ds
aM:
	aj = bB + ai&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aJ + 12
	if aj == 0 {
		goto aN
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aN = dt
d:
	aO = aN
	goto c
aH:
	bx = 12
	goto aI
aJ:
	do = *(*int32)(unsafe.Add(a, uint32(by)))
	aL = do
	goto aK
aL:
	bB = bA
	goto aM
aN:
	aO = 0
	goto c
W:
	bC = 1
	m.StepsLeft = b - 1
	Fn5495(m, f, B, T, P, d, D, bC)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bC {
		k = P
		l = B
		n = d
		o = A
		p = I
		q = J
		r = c
		s = 10
		goto a
	}
	goto X
aa:
	m.StepsLeft = b - 1
	Fn5335(m, f, B, d, 0, D)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		k = aP
		l = B
		n = d
		o = A
		p = I
		q = J
		r = c
		s = 11
		goto a
	}
	goto ab
ac:
	bD = dz
	goto ad
ae:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 12) != 0 {
		goto aO
	}
	Q = B
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
	bH = ak
	bI = A
aR:
	bJ = bH
	aR = Q
	aS = bI
	goto af
aO:
	bE = 0
	m.StepsLeft = b - 1
	dB = Fn5305(m, f, v, u, 18, bE, bE)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		k = ak
		l = B
		n = d
		o = A
		p = I
		q = J
		r = c
		s = 12
		goto a
	}
	Q = dB
	goto aP
aQ:
	aQ = d + 12
	bF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q
	bG = bF + 4
	*(*int32)(unsafe.Add(a, uint32(bG))) = Q
	bH = bG
	bI = aQ
	goto aR
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 7
	al = g + 16
	goto ah
ai:
	bK = 1
	m.StepsLeft = b - 1
	dG = Fn5308(m, f, v, u, 16, bK, al)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bK {
		k = al
		l = aR
		n = d
		o = aS
		p = I
		q = J
		r = c
		s = 13
		goto a
	}
	R = dG
	goto aj
ak:
	aT = d + 12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aU
	*(*int32)(unsafe.Add(a, uint32(aT))) = R
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = R
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	am = aT
	bL = aU
	goto al
am:
	bM = 1
	m.StepsLeft = b - 1
	dK = Fn5308(m, f, v, u, 38, bM, g)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bM {
		k = al
		l = am
		n = bL
		o = R
		p = I
		q = J
		r = c
		s = 14
		goto a
	}
	S = dK
	goto an
ao:
	bN = 8
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(S+bN))) = bO
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(bO+bP))) = S
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	*(*int32)(unsafe.Add(a, uint32(c+bN))) = S
	*(*int32)(unsafe.Add(a, uint32(S+bP))) = c
	m.G0 = g + 96
	goto ap
}
func Fn5865(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, eV, eW, eX, eY, eZ, H, e0, e1, e2, e3, e4, I, w, cO, an int32
	var cP, e5, e6, e7, e8, e9, fa, fb, f, fc, fd, ao, fe, ap, e, ff int32
	var cQ, fg, fh, aq, fi, ar, as, fj, cR, fk, fl, fm, fn, cS, cT, J int32
	var c, fo, at, au, fp, cU, fq, fr, fs, ft, fu, K, fv, fw, fx, fy int32
	var fz, av, bF, aw, bG, bH, fA, fB, fC, fD, fE, fF, fG, bI, fH, cV int32
	var fI, fJ, bJ, fK, fL, bK, fM, fN, cW, fO, cX, fP, cY, cZ, c0, fQ int32
	var fR, fS, fT, fU, fV, L, fW, fX, fY, c1, fZ, d, f0, x, f1, f2 int32
	var ax, f3, f4, c2, N, c3, f5, ay, c4, bL, bM, bN, az, f6, aA, f7 int32
	var f8, f9, ga, gb, O, gc, gd, ge, gf, gg, y, aB, c5, c6, c7, gh int32
	var gi, gj, gk, gl, gm, gn, bO, gp, gq, s, c8, P, aC, aD, gr, c9 int32
	var gs, gt, Q, gu, bP, gv, bQ, aE, gw, gx, da, aF, db, gy, bR, gz int32
	var gA, bS, gB, dc, dd, de, gC, df, dg, dh, gD, gE, gF, gG, gH, gI int32
	var R, gJ, gK, gL, di, gM, aG, gN, gO, S, T, gP, dj, l, aH, gQ int32
	var gR, aI, gS, dk, gT, gU, gV, gW, gX, bT, gY, gZ, g0, U, bU, dl int32
	var g1, g2, g3, g4, g5, g6, g7, dm, g8, V, g9, dn, do, ha, hb, aJ int32
	var hc, dp, hd, he, aK, hf, hg, hh, hi, hj, hk, bV, hl, hm, hn, bW int32
	var ho, aL, hp, bX, dq, dr, hq, hr, ds, dt, hs, ht, aM, hu, du, hv int32
	var hw, hx, hy, hz, bY, hA, hB, hC, W, bZ, dv, hD, hE, hF, hG, hH int32
	var hI, hJ, dw, hK, X, hL, dx, dy, hM, hN, aN, hO, dz, hP, hQ, aO int32
	var hR, hS, hT, hU, hV, hW, b0, hX, hY, hZ, b1, h0, aP, h1, b2, dA int32
	var dB, z, h2, aQ, h3, h4, h5, h6, h7, h8, aR, h9, ia, ib, ic, aS int32
	var b3, b4, b5, id, ie, ig, ih, ii, ij, ik, il, dC, dD, im, in, dE int32
	var io, ip, iq, ir, is, it, iu, aT, iv, iw, ix, dF, iy, t, iz, dG int32
	var dH, b6, p, iA, aU, iB, iC, aV, iD, dI, iE, iF, iG, iH, iI, b7 int32
	var iJ, iK, iL, Y, b8, dJ, iM, iN, iO, iP, iQ, iR, iS, dK, iT, Z int32
	var iU, dL, dM, iV, iW, aW, iX, dN, iY, iZ, aX, i0, i1, i2, i3, i4 int32
	var i5, b9, i6, i7, i8, ca, i9, aY, ja, jb, dO, dP, jc, jd, dQ, dR int32
	var je, jf, aZ, jg, dS, jh, ji, jj, jk, jl, cb, jm, jn, jo, aa, cc int32
	var dT, jp, jq, jr, js, jt, ju, jv, dU, jw, ab, jx, dV, dW, jy, jz int32
	var a0, jA, dX, jB, jC, a1, jD, jE, jF, jG, jH, jI, cd, jJ, jK, jL int32
	var ce, jM, a2, jN, jO, jP, cf, A, jQ, a3, jR, jS, jT, jU, jV, jW int32
	var a4, jX, jY, jZ, j0, a5, cg, ch, ci, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, dY, dZ, j9, ka, d0, kb, kc, kd, ke, kf, kg, kh, a6, ki, kj int32
	var kk, d1, kl, B, km, cj, ck, d2, d3, C, D, kn, d4, n, a7, ko int32
	var kp, a8, kq, d5, kr, ks, kt, ku, kv, cl, kw, kx, ky, ac, cm, d6 int32
	var kz, kA, kB, kC, kD, kE, kF, d7, kG, ad, kH, d8, d9, kI, kJ, a9 int32
	var kK, ea, kL, kM, ba, kN, kO, kP, kQ, kR, kS, cn, kT, kU, kV, co int32
	var kW, bb, kX, eb, kY, ec, kZ, k0, ed, ee, k1, k2, bc, k3, ef, k4 int32
	var k5, k6, k7, k8, cp, k9, la, lb, ae, cq, eg, lc, ld, le, lf, lg int32
	var lh, li, eh, lj, af, lk, ei, ej, ll, lm, bd, ln, ek, lo, lp, be int32
	var lq, lr, ls, lt, lu, lv, cr, lw, lx, ly, cs, lz, bf, lA, el, lB int32
	var em, E, lC, bg, lD, lE, lF, lG, lH, lI, bh, lJ, lK, lL, lM, bi int32
	var ct, cu, cv, lN, lO, lP, lQ, lR, lS, lT, lU, en, eo, lV, lW, ep int32
	var lX, lY, lZ, l2, l3, l4, l5, bj, l6, l7, l8, eq, l9, F, ma, er int32
	var bk, o, mb, bl, mc, md, bm, me, es, mf, mg, mh, mi, mj, cw, mk int32
	var ml, mm, ag, cx, et, mn, mo, mp, mq, mr, ms, mt, eu, mu, ah, mv int32
	var ev, ew, mw, mx, bn, my, ex, mz, mA, bo, mB, mC, mD, mE, mF, mG int32
	var cy, mH, mI, mJ, cz, mK, bp, mL, mM, mN, ey, mO, mP, ez, eA, mQ int32
	var mR, bq, mS, eB, mT, mU, mV, mW, mX, cA, mY, mZ, m0, ai, cB, eC int32
	var m1, m2, m3, m4, m5, m6, m7, eD, m8, aj, m9, eE, eF, na, nb, br int32
	var nc, eG, nd, ne, bs, nf, ng, nh, ni, nj, nk, cC, nl, nm, nn, cD int32
	var no, bt, np, nq, eH, nr, G, ns, bu, nt, nu, nv, nw, nx, ny, bv int32
	var nz, nA, nB, nC, bw, cE, cF, cG, nD, nE, nF, nG, nH, nI, nJ, nK int32
	var eI, eJ, nL, nM, eK, nN, nO, nP, nQ, nR, nS, nT, bx, nU, nV, nW int32
	var eL, nX, ak, nY, eM, by, cH, nZ, n0, bz, n1, n2, n3, eN, cI, cJ int32
	var n4, n5, bA, n6, n7, n8, eO, bB, cK, n9, oa, bC, ob, oc, od, eP int32
	var cL, cM, oe, of, bD, og, oh, oi, r, u, v, oj, ok, eQ, eR, ol int32
	var eS, om, bE, cN, on, eT, oo, op, eU, q, oq, g, h, i, j, k int32
	var or, os, ot, ou, ov, ow, al, ox, oy, oz int32
	var oA float64
	am = 0
	eV = m.G1
	if eV == 2 {
		goto M
	}
	I = l0
	w = l1
	cO = am
	an = am
	cP = am
N:
	e5 = m.G1
	if e5 == 2 {
		goto O
	}
	f = am
P:
	fc = m.G1
	if fc == 0 {
		goto Q
	}
	ap = cO
	e = cP
R:
	ff = m.G1
	cQ = 0
	if base.B2i32(ff == cQ)|base.B2i32(f == cQ) != 0 {
		goto S
	}
	aq = ap
T:
	fi = m.G1
	if fi == 0 {
		goto U
	}
	ar = I
	as = w
V:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 1) != 0 {
		goto W
	}
X:
	fl = m.G1
	if fl == 0 {
		goto Y
	}
	cS = ar
	cT = as
Z:
	J = cS
	c = cT
aa:
	fo = m.G1
	if fo == 0 {
		goto ab
	}
	at = aq
	au = an
ac:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 2) != 0 {
		goto ad
	}
	d = J
ae:
	f0 = m.G1
	if f0 != 0 {
		goto af
	}
	x = base.B2i32(d == 1)
ag:
	f1 = m.G1
	if f1 == 0 {
		goto ah
	}
	ax = at
ai:
	f3 = m.G1
	if f3 == 0 {
		goto aj
	}
	bN = ax
	az = x
ak:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 3) != 0 {
		goto al
	}
	aG = bN
am:
	gN = m.G1
	if gN == 0 {
		goto an
	}
	S = aG
	T = az
i:
	gP = m.G1
	if gP == 0 {
		goto ao
	}
	l = S
	aH = T
ap:
	gQ = m.G1
	if gQ == 0 {
		goto aq
	}
	aI = aH
ar:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 4) != 0 {
		goto as
	}
	aL = aI
at:
	hp = m.G1
	if hp == 0 {
		goto au
	}
	dr = aL
av:
	hq = m.G1
	if hq == 0 {
		goto aw
	}
	aM = dr
ax:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 5) != 0 {
		goto ay
	}
	aP = aM
az:
	h1 = m.G1
	if h1 == 0 {
		goto aA
	}
	z = aP
d:
	h2 = m.G1
	if h2 == 0 {
		goto aB
	}
	aQ = z
aC:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(f == 6) != 0 {
		goto aD
	}
	t = aQ
aE:
	iz = m.G1
	if iz == 0 {
		goto aF
	}
	dH = l
aG:
	b6 = dH
	p = t
C:
	iA = m.G1
	if iA != 0 {
		goto aH
	}
	aU = base.B2i32(c&1 == 0)
aI:
	iB = m.G1
	if iB == 0 {
		goto aJ
	}
	aV = aU
aK:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 7) != 0 {
		goto aL
	}
	aY = aV
aM:
	ja = m.G1
	if ja == 0 {
		goto aN
	}
	dP = aY
aO:
	jc = m.G1
	if jc == 0 {
		goto aP
	}
	aZ = dP
aQ:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(f == 8) != 0 {
		goto aR
	}
	a2 = aZ
aS:
	jN = m.G1
	if jN == 0 {
		goto aT
	}
	A = a2
e:
	jQ = m.G1
	if jQ == 0 {
		goto aU
	}
	a3 = A
aV:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 9) != 0 {
		goto aW
	}
	B = a3
aX:
	km = m.G1
	if km == 0 {
		goto aY
	}
	d2 = B
	d3 = p
aZ:
	C = d2
	D = d3
f:
	kn = m.G1
	if kn == 0 {
		goto a0
	}
	n = C
	a7 = D
a1:
	ko = m.G1
	if ko == 0 {
		goto a2
	}
	a8 = a7
a3:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(f == 10) != 0 {
		goto a4
	}
	bb = a8
a5:
	kX = m.G1
	if kX == 0 {
		goto a6
	}
	ec = bb
a7:
	kZ = m.G1
	if kZ == 0 {
		goto a8
	}
	bc = ec
a9:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(f == 11) != 0 {
		goto ba
	}
	bf = bc
bb:
	lA = m.G1
	if lA == 0 {
		goto bc
	}
	E = bf
g:
	lC = m.G1
	if lC == 0 {
		goto bd
	}
	bg = E
be:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(f == 12) != 0 {
		goto bf
	}
	F = bg
bg:
	ma = m.G1
	if ma == 0 {
		goto bh
	}
	bk = n
	o = F
l:
	mb = m.G1
	if mb != 0 {
		goto bi
	}
	bl = base.B2i32(c&1 == 0)
bj:
	mc = m.G1
	if mc == 0 {
		goto bk
	}
	bm = bl
bl:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(f == 13) != 0 {
		goto bm
	}
	bp = bm
bn:
	mL = m.G1
	if mL == 0 {
		goto bo
	}
	ey = bp
bp:
	mO = m.G1
	if mO == 0 {
		goto bq
	}
	bq = ey
br:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(f == 14) != 0 {
		goto bs
	}
	bt = bq
bt:
	np = m.G1
	if np == 0 {
		goto bu
	}
	G = bt
h:
	ns = m.G1
	if ns == 0 {
		goto bv
	}
	bu = G
bw:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(f == 15) != 0 {
		goto bx
	}
	ak = bu
by:
	nY = m.G1
	if nY == 0 {
		goto bz
	}
	by = ak
	cH = o
bA:
	nZ = m.G1
	if nZ == 0 {
		goto bB
	}
	bz = d
bC:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(f == 16) != 0 {
		goto bD
	}
bE:
	n3 = m.G1
	if n3 == 0 {
		goto bF
	}
	eN = bz
	cI = by
	cJ = cH
bG:
	n4 = m.G1
	if n4 == 0 {
		goto bH
	}
	bA = eN
bI:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(f == 17) != 0 {
		goto bJ
	}
bK:
	n8 = m.G1
	if n8 == 0 {
		goto bL
	}
	eO = bA
	bB = cI
	cK = cJ
bM:
	n9 = m.G1
	if n9 == 0 {
		goto bN
	}
	bC = eO
bO:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(f == 18) != 0 {
		goto bP
	}
bQ:
	od = m.G1
	if od == 0 {
		goto bR
	}
	eP = bC
	cL = bB
	cM = cK
bS:
	oe = m.G1
	if oe == 0 {
		goto bT
	}
	bD = eP
bU:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(f == 19) != 0 {
		goto bV
	}
bW:
	oi = m.G1
	if oi == 0 {
		goto bX
	}
	r = bD
	u = cL
	v = cM
c:
	oj = m.G1
	if oj == 0 {
		goto bY
	}
	cN = u
bZ:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(f == 20) != 0 {
		goto b0
	}
	eU = cN
b1:
	q = eU
b:
	oq = m.G1
	if oq == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 20
	eZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	e1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = e0
	w = e4
	cO = e1
	an = e2
	cP = e3
	goto N
a:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = k
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(al))) = g
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = e
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 20
	m.StepsLeft = b
	return 0
O:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	f = fb
	goto P
Q:
	fd = m.G0
	ao = fd - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = I
	fe = *(*int32)(unsafe.Add(a, _consts[69]))
	ap = fe
	e = ao
	goto R
S:
	m.StepsLeft = b - 1
	fg = Fn5966(m, w, ap)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		g = I
		h = w
		i = ap
		j = an
		k = 0
		goto a
	}
	aq = fg
	goto T
U:
	if aq != 0 {
		J = I
		c = w
		goto aa
	}
	ar = e + 20
	as = e + 16
	goto V
W:
	m.StepsLeft = b - 1
	Fn5774(m, ar, as)
	a = m.M
	b = m.StepsLeft
	cR = 1
	fk = m.G1
	if fk == cR {
		g = ar
		h = as
		i = aq
		j = an
		k = cR
		goto a
	}
	goto X
Y:
	fm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cS = fn
	cT = fm
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 37
	at = 1
	au = e + 24
	goto ac
ad:
	cU = 0
	fq = m.G1
	if fq == 2 {
		goto b3
	}
	av = 3201
	bF = c
	aw = J
	bG = au
	bH = cU
b4:
	fA = m.G1
	if fA == 2 {
		goto b5
	}
	bI = cU
b6:
	fH = m.G1
	cV = 0
	if base.B2i32(fH == cV)|base.B2i32(bI == cV) != 0 {
		goto b7
	}
	bJ = aw
b8:
	fK = m.G1
	if fK == 0 {
		goto b9
	}
	bK = bH
ca:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(bI == 1) != 0 {
		goto cb
	}
	cX = av
cc:
	fP = m.G1
	if fP == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	fZ = m.G1
	if fZ == 1 {
		g = J
		h = c
		i = at
		j = au
		k = 2
		goto a
	}
	d = c1
	goto ae
b3:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(K)))
	fw = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	av = fv
	bF = fz
	aw = fw
	bG = fx
	bH = fy
	goto b4
E:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = c0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(L))) = av
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cZ
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	c1 = 0
	goto D
b5:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bI = fG
	goto b6
b7:
	m.StepsLeft = b - 1
	fI = Fn4393(m, aw)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		cY = aw
		cZ = bH
		c0 = 0
		goto E
	}
	bJ = fI
	goto b8
b9:
	m.StepsLeft = b - 1
	fL = Fn4047(m)
	a = m.M
	b = m.StepsLeft
	bK = fL
	goto ca
cb:
	m.StepsLeft = b - 1
	fN = Fn8017(m, av, bF, bJ, bG, 0, bK)
	a = m.M
	b = m.StepsLeft
	cW = 1
	fO = m.G1
	if fO == cW {
		cY = bJ
		cZ = bK
		c0 = cW
		goto E
	}
	cX = fN
	goto cc
cd:
	c1 = cX
	goto D
af:
	x = au
	goto ag
ah:
	if x != 0 {
		q = at
		goto b
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ax = f2 & 32
	goto ai
aj:
	if ax != 0 {
		bL = ax
		bM = x
		goto F
	}
	f4 = base.B2i32(d == 0)
	if d == 0 {
		S = f4
		T = x
		goto i
	}
	c2 = d & 3
	if c2 != 0 {
		S = c2
		T = x
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c3 = *(*int32)(unsafe.Add(a, _consts[71]))
	f5 = base.B2i32(N == c3)
	if N == c3 {
		bL = N
		bM = f5
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, _consts[72]))
	c4 = base.B2i32(ay == N)
	if ay == N {
		S = c4
		T = ay
		goto i
	}
	bL = c4
	bM = ay
F:
	bN = bL
	az = bM
	goto ak
al:
	aA = 0
	f7 = m.G1
	if f7 == 2 {
		goto ce
	}
	y = d
	aB = 1
	c5 = aA
	c6 = aA
	c7 = aA
cf:
	gh = m.G1
	if gh == 2 {
		goto cg
	}
	bO = aA
ch:
	gp = m.G1
	if gp == 0 {
		goto ci
	}
	P = c5
	aC = c6
	aD = c7
cj:
	gr = m.G1
	c9 = 0
	if base.B2i32(gr == c9)|base.B2i32(bO == c9) != 0 {
		goto ck
	}
	Q = aC
cl:
	gu = m.G1
	if gu != 0 {
		goto cm
	}
	bP = base.B2i32(Q == 0)
cn:
	gv = m.G1
	if gv == 0 {
		goto co
	}
	db = Q
cp:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(bO == 1) != 0 {
		goto cq
	}
	bS = y
cr:
	gB = m.G1
	if gB != 0 {
		goto cs
	}
	if bS&-3 != 0 {
		goto ct
	}
	dc = 0
cu:
	dd = dc
cv:
	de = dd
cw:
	gC = m.G1
	if gC == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	gM = m.G1
	if gM == 1 {
		g = d
		h = c
		i = bN
		j = az
		k = 3
		goto a
	}
	aG = di
	goto am
ce:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 20
	gb = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	gd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	y = gc
	aB = gg
	c5 = gd
	c6 = ge
	c7 = gf
	goto cf
H:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = dh
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = dg
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 20
	di = 0
	goto G
cg:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	bO = gn
	goto ch
ci:
	gq = m.G0
	s = gq - 32
	m.G0 = s
	c8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = c8
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 303130
	P = s
	aC = c8
	aD = s + 8
	goto cj
ck:
	m.StepsLeft = b - 1
	gs = Fn8515(m, aC, y, 140, aD)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		df = aC
		dg = aD
		dh = 0
		goto H
	}
	Q = gs
	goto cl
cm:
	bP = aD
	goto cn
co:
	if bP != 0 {
		aF = Q
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if bQ == 0 {
		aF = bQ
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if gw&15 != 1 {
		aF = aE
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if gx != 3323 {
		aF = aE
		goto j
	}
	if y == aB {
		goto cy
	}
	da = 0
cz:
	de = da
	goto cw
j:
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
	db = aF
	goto cp
cy:
	da = 6
	goto cz
cq:
	bR = 1
	m.StepsLeft = b - 1
	gz = Fn8516(m, y, 140, bR, P)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == bR {
		df = db
		dg = bP
		dh = bR
		goto H
	}
	bS = gz
	goto cr
cs:
	dd = bS
	goto cv
ct:
	dc = 6
	goto cu
cx:
	m.G0 = P + 32
	di = de
	goto G
an:
	gO = base.B2i32(aG == 0)
	if aG == 0 {
		S = gO
		T = az
		goto i
	}
	q = d
	goto b
ao:
	dj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = dj
	aH = base.B2i32(dj&1 == 0)
	goto ap
aq:
	if aH != 0 {
		dr = aH
		goto av
	}
	gR = *(*int32)(unsafe.Add(a, _consts[49]))
	aI = gR
	goto ar
as:
	dk = 0
	gT = m.G1
	if gT == 2 {
		goto cA
	}
	U = aI
	bU = 60
	dl = dk
cB:
	g1 = m.G1
	if g1 == 2 {
		goto cC
	}
	dm = dk
cD:
	g8 = m.G1
	if g8 == 0 {
		goto cE
	}
	V = dl
cF:
	g9 = m.G1
	dn = 0
	if base.B2i32(g9 == dn)|base.B2i32(dm == dn) != 0 {
		goto cG
	}
	aJ = U
cH:
	hc = m.G1
	if hc == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ho = m.G1
	if ho == 1 {
		g = d
		h = c
		i = l
		j = aI
		k = 4
		goto a
	}
	aL = bW
	goto at
cA:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 12
	gX = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(bT)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	U = gY
	bU = gZ
	dl = g0
	goto cB
cJ:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = do
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = U
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = V
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	bW = 0
	goto m
cC:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	dm = g7
	goto cD
cE:
	if U != 0 {
		V = 0
		goto cF
	}
	bW = 1
	goto m
cG:
	do = 0
	m.StepsLeft = b - 1
	ha = Fn8509(m, U, bU, do)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto cJ
	}
	aJ = ha
	goto cH
cI:
	if aJ == 0 {
		aK = V
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if dp == 0 {
		aK = V
		goto n
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if hd&15 == 7 {
		aK = V
		goto n
	}
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = int32(uint32(he)>>20) & 1
n:
	bW = aK
	goto m
au:
	bX = base.B2i32(aL == 0)
	if aL == 0 {
		z = bX
		goto d
	}
	dq = base.B2i32(l < 0)
	if l < 0 {
		b6 = dq
		p = bX
		goto C
	}
	C = dq
	D = bX
	goto f
aw:
	hr = base.B2i32(l == 0)
	if l == 0 {
		z = hr
		goto d
	}
	ds = l & 2
	if ds != 0 {
		z = ds
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	hs = base.B2i32(dt&31 != 10)
	if dt&31 != 10 {
		z = hs
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, _consts[49]))
	aM = ht
	goto ax
ay:
	du = 0
	hv = m.G1
	if hv == 2 {
		goto cK
	}
	W = aM
	bZ = 60
	dv = du
cL:
	hD = m.G1
	if hD == 2 {
		goto cM
	}
	dw = du
cN:
	hK = m.G1
	if hK == 0 {
		goto cO
	}
	X = dv
cP:
	hL = m.G1
	dx = 0
	if base.B2i32(hL == dx)|base.B2i32(dw == dx) != 0 {
		goto cQ
	}
	aN = W
cR:
	hO = m.G1
	if hO == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h0 = m.G1
	if h0 == 1 {
		g = d
		h = c
		i = l
		j = aM
		k = 5
		goto a
	}
	aP = b1
	goto az
cK:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 12
	hz = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bY)))
	hB = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	W = hA
	bZ = hB
	dv = hC
	goto cL
cT:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = dy
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = W
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = X
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 12
	b1 = 0
	goto o
cM:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	dw = hJ
	goto cN
cO:
	if W != 0 {
		X = 0
		goto cP
	}
	b1 = 1
	goto o
cQ:
	dy = 0
	m.StepsLeft = b - 1
	hM = Fn8509(m, W, bZ, dy)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto cT
	}
	aN = hM
	goto cR
cS:
	if aN == 0 {
		aO = X
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if dz == 0 {
		aO = X
		goto p
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if hP&15 == 7 {
		aO = X
		goto p
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = int32(uint32(hQ)>>20) & 1
p:
	b1 = aO
	goto o
aA:
	b2 = base.B2i32(aP == 0)
	if aP == 0 {
		z = b2
		goto d
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	dB = base.B2i32(dA&32 == 0)
	if dA&32 == 0 {
		b6 = dB
		p = b2
		goto C
	}
	C = dB
	D = b2
	goto f
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	aQ = e + 24
	goto aC
aD:
	h4 = m.G1
	if h4 == 2 {
		goto cU
	}
	aS = l
	b3 = 60
	b4 = 1
	b5 = aQ
cV:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto cW
	}
	dC = 0
cX:
	if base.B2i32(id == 0)|base.B2i32(dC == 0) != 0 {
		goto cY
	}
	dE = aS
cZ:
	io = m.G1
	if io == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	iy = m.G1
	if iy == 1 {
		g = d
		h = c
		i = l
		j = aQ
		k = 6
		goto a
	}
	t = dF
	goto aE
cU:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 16
	h8 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ia = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = h9
	b3 = ia
	b4 = ib
	b5 = ic
	goto cV
c1:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = dD
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = b5
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 16
	dF = 0
	goto I
cW:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dC = il
	goto cX
cY:
	dD = 0
	m.StepsLeft = b - 1
	im = Fn8528(m, aS, b3, b4, b5, 10, dD)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto c1
	}
	dE = im
	goto cZ
c0:
	dF = dE
	goto I
aF:
	if t == 10 {
		by = l
		cH = t
		goto bA
	}
	dG = base.B2i32(t&-3 == 0)
	if t&-3 == 0 {
		C = dG
		D = t
		goto f
	}
	dH = dG
	goto aG
aH:
	aU = b6
	goto aI
aJ:
	if aU != 0 {
		dP = aU
		goto aO
	}
	iC = *(*int32)(unsafe.Add(a, _consts[49]))
	aV = iC
	goto aK
aL:
	dI = 0
	iE = m.G1
	if iE == 2 {
		goto c2
	}
	Y = aV
	b8 = 62
	dJ = dI
c3:
	iM = m.G1
	if iM == 2 {
		goto c4
	}
	dK = dI
c5:
	iT = m.G1
	if iT == 0 {
		goto c6
	}
	Z = dJ
c7:
	iU = m.G1
	dL = 0
	if base.B2i32(iU == dL)|base.B2i32(dK == dL) != 0 {
		goto c8
	}
	aW = Y
c9:
	iX = m.G1
	if iX == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i9 = m.G1
	if i9 == 1 {
		g = d
		h = c
		i = aV
		j = p
		k = 7
		goto a
	}
	aY = ca
	goto aM
c2:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 12
	iI = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	iK = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	Y = iJ
	b8 = iK
	dJ = iL
	goto c3
db:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = dM
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = Y
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = Z
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 12
	ca = 0
	goto q
c4:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	dK = iS
	goto c5
c6:
	if Y != 0 {
		Z = 0
		goto c7
	}
	ca = 1
	goto q
c8:
	dM = 0
	m.StepsLeft = b - 1
	iV = Fn8509(m, Y, b8, dM)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		goto db
	}
	aW = iV
	goto c9
da:
	if aW == 0 {
		aX = Z
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if dN == 0 {
		aX = Z
		goto r
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if iY&15 == 7 {
		aX = Z
		goto r
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = int32(uint32(iZ)>>20) & 1
r:
	ca = aX
	goto q
aN:
	jb = base.B2i32(aY == 0)
	if aY == 0 {
		A = jb
		goto e
	}
	dO = base.B2i32(c <= 1)
	if c <= 1 {
		C = dO
		D = p
		goto f
	}
	r = d
	u = dO
	v = p
	goto c
aP:
	jd = base.B2i32(c == 0)
	if c == 0 {
		A = jd
		goto e
	}
	dQ = c & 2
	if dQ != 0 {
		A = dQ
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	je = base.B2i32(dR&31 != 10)
	if dR&31 != 10 {
		A = je
		goto e
	}
	jf = *(*int32)(unsafe.Add(a, _consts[49]))
	aZ = jf
	goto aQ
aR:
	dS = 0
	jh = m.G1
	if jh == 2 {
		goto dc
	}
	aa = aZ
	cc = 62
	dT = dS
dd:
	jp = m.G1
	if jp == 2 {
		goto de
	}
	dU = dS
df:
	jw = m.G1
	if jw == 0 {
		goto dg
	}
	ab = dT
dh:
	jx = m.G1
	dV = 0
	if base.B2i32(jx == dV)|base.B2i32(dU == dV) != 0 {
		goto di
	}
	a0 = aa
dj:
	jA = m.G1
	if jA == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jM = m.G1
	if jM == 1 {
		g = d
		h = c
		i = aZ
		j = p
		k = 8
		goto a
	}
	a2 = ce
	goto aS
dc:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 12
	jl = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(cb)))
	jn = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aa = jm
	cc = jn
	dT = jo
	goto dd
dl:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = dW
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aa
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ab
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 12
	ce = 0
	goto s
de:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	dU = jv
	goto df
dg:
	if aa != 0 {
		ab = 0
		goto dh
	}
	ce = 1
	goto s
di:
	dW = 0
	m.StepsLeft = b - 1
	jy = Fn8509(m, aa, cc, dW)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		goto dl
	}
	a0 = jy
	goto dj
dk:
	if a0 == 0 {
		a1 = ab
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if dX == 0 {
		a1 = ab
		goto t
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if jB&15 == 7 {
		a1 = ab
		goto t
	}
	jC = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = int32(uint32(jC)>>20) & 1
t:
	ce = a1
	goto s
aT:
	jO = base.B2i32(a2 == 0)
	if a2 == 0 {
		A = jO
		goto e
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cf = jP & 32
	if cf != 0 {
		r = d
		u = cf
		v = p
		goto c
	}
	C = cf
	D = p
	goto f
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	a3 = e + 24
	goto aV
aW:
	jS = m.G1
	if jS == 2 {
		goto dm
	}
	a5 = c
	cg = 62
	ch = 1
	ci = a3
dn:
	j1 = m.G1
	j2 = m.G1
	if j2 == 2 {
		goto do
	}
	dY = 0
dp:
	if base.B2i32(j1 == 0)|base.B2i32(dY == 0) != 0 {
		goto dq
	}
	d0 = a5
dr:
	kb = m.G1
	if kb == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kl = m.G1
	if kl == 1 {
		g = d
		h = c
		i = a3
		j = p
		k = 9
		goto a
	}
	B = d1
	goto aX
dm:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 16
	jW = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(a4)))
	jY = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = jX
	cg = jY
	ch = jZ
	ci = j0
	goto dn
dt:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = dZ
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ci
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 16
	d1 = 0
	goto J
do:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	dY = j8
	goto dp
dq:
	dZ = 0
	m.StepsLeft = b - 1
	j9 = Fn8528(m, a5, cg, ch, ci, 10, dZ)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		goto dt
	}
	d0 = j9
	goto dr
ds:
	d1 = d0
	goto J
aY:
	cj = base.B2i32(B == 10)
	if B == 10 {
		eN = d
		cI = B
		cJ = cj
		goto bG
	}
	ck = B & -3
	if ck != 0 {
		r = d
		u = ck
		v = cj
		goto c
	}
	d2 = ck
	d3 = cj
	goto aZ
a0:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = d4
	a7 = base.B2i32(d4&1 == 0)
	goto a1
a2:
	if a7 != 0 {
		ec = a7
		goto a7
	}
	kp = *(*int32)(unsafe.Add(a, _consts[49]))
	a8 = kp
	goto a3
a4:
	d5 = 0
	kr = m.G1
	if kr == 2 {
		goto du
	}
	ac = a8
	cm = 62
	d6 = d5
dv:
	kz = m.G1
	if kz == 2 {
		goto dw
	}
	d7 = d5
dx:
	kG = m.G1
	if kG == 0 {
		goto dy
	}
	ad = d6
dz:
	kH = m.G1
	d8 = 0
	if base.B2i32(kH == d8)|base.B2i32(d7 == d8) != 0 {
		goto dA
	}
	a9 = ac
dB:
	kK = m.G1
	if kK == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kW = m.G1
	if kW == 1 {
		g = d
		h = c
		i = n
		j = a8
		k = 10
		goto a
	}
	bb = co
	goto a5
du:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 12
	kv = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(cl)))
	kx = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	ac = kw
	cm = kx
	d6 = ky
	goto dv
dD:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = d9
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ac
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = ad
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 12
	co = 0
	goto u
dw:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	d7 = kF
	goto dx
dy:
	if ac != 0 {
		ad = 0
		goto dz
	}
	co = 1
	goto u
dA:
	d9 = 0
	m.StepsLeft = b - 1
	kI = Fn8509(m, ac, cm, d9)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		goto dD
	}
	a9 = kI
	goto dB
dC:
	if a9 == 0 {
		ba = ad
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if ea == 0 {
		ba = ad
		goto v
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if kL&15 == 7 {
		ba = ad
		goto v
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = int32(uint32(kM)>>20) & 1
v:
	co = ba
	goto u
a6:
	eb = base.B2i32(bb == 0)
	if bb == 0 {
		E = eb
		goto g
	}
	kY = base.B2i32(1 < n)
	if 1 < n {
		bk = kY
		o = eb
		goto l
	}
	q = d
	goto b
a8:
	k0 = base.B2i32(n == 0)
	if n == 0 {
		E = k0
		goto g
	}
	ed = n & 2
	if ed != 0 {
		E = ed
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	k1 = base.B2i32(ee&31 != 10)
	if ee&31 != 10 {
		E = k1
		goto g
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[49]))
	bc = k2
	goto a9
ba:
	ef = 0
	k4 = m.G1
	if k4 == 2 {
		goto dE
	}
	ae = bc
	cq = 62
	eg = ef
dF:
	lc = m.G1
	if lc == 2 {
		goto dG
	}
	eh = ef
dH:
	lj = m.G1
	if lj == 0 {
		goto dI
	}
	af = eg
dJ:
	lk = m.G1
	ei = 0
	if base.B2i32(lk == ei)|base.B2i32(eh == ei) != 0 {
		goto dK
	}
	bd = ae
dL:
	ln = m.G1
	if ln == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lz = m.G1
	if lz == 1 {
		g = d
		h = c
		i = n
		j = bc
		k = 11
		goto a
	}
	bf = cs
	goto bb
dE:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 12
	k8 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	la = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ae = k9
	cq = la
	eg = lb
	goto dF
dN:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = ej
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ae
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = af
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 12
	cs = 0
	goto w
dG:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	eh = li
	goto dH
dI:
	if ae != 0 {
		af = 0
		goto dJ
	}
	cs = 1
	goto w
dK:
	ej = 0
	m.StepsLeft = b - 1
	ll = Fn8509(m, ae, cq, ej)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		goto dN
	}
	bd = ll
	goto dL
dM:
	if bd == 0 {
		be = af
		goto x
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	if ek == 0 {
		be = af
		goto x
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if lo&15 == 7 {
		be = af
		goto x
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = int32(uint32(lp)>>20) & 1
x:
	cs = be
	goto w
bc:
	el = base.B2i32(bf == 0)
	if bf == 0 {
		E = el
		goto g
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	em = lB & 32
	if em != 0 {
		bk = em
		o = el
		goto l
	}
	q = d
	goto b
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	bg = e + 24
	goto be
bf:
	lE = m.G1
	if lE == 2 {
		goto dO
	}
	bi = n
	ct = 62
	cu = 1
	cv = bg
dP:
	lN = m.G1
	lO = m.G1
	if lO == 2 {
		goto dQ
	}
	en = 0
dR:
	if base.B2i32(lN == 0)|base.B2i32(en == 0) != 0 {
		goto dS
	}
	ep = bi
dT:
	lX = m.G1
	if lX == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	l9 = m.G1
	if l9 == 1 {
		g = d
		h = c
		i = n
		j = bg
		k = 12
		goto a
	}
	F = eq
	goto bg
dO:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 16
	lI = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(lI)))
	lJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	lK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = lJ
	ct = lK
	cu = lL
	cv = lM
	goto dP
dV:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = eo
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 4
	l5 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cv
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 16
	eq = 0
	goto K
dQ:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	en = lU
	goto dR
dS:
	eo = 0
	m.StepsLeft = b - 1
	lV = Fn8528(m, bi, ct, cu, cv, 10, eo)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		goto dV
	}
	ep = lV
	goto dT
dU:
	eq = ep
	goto K
bh:
	if F == 10 {
		eO = d
		bB = n
		cK = F
		goto bM
	}
	er = F & -3
	if er != 0 {
		bk = er
		o = F
		goto l
	}
	q = d
	goto b
bi:
	bl = bk
	goto bj
bk:
	if bl != 0 {
		ey = bl
		goto bp
	}
	md = *(*int32)(unsafe.Add(a, _consts[49]))
	bm = md
	goto bl
bm:
	es = 0
	mf = m.G1
	if mf == 2 {
		goto dW
	}
	ag = bm
	cx = 60
	et = es
dX:
	mn = m.G1
	if mn == 2 {
		goto dY
	}
	eu = es
dZ:
	mu = m.G1
	if mu == 0 {
		goto d0
	}
	ah = et
d1:
	mv = m.G1
	ev = 0
	if base.B2i32(mv == ev)|base.B2i32(eu == ev) != 0 {
		goto d2
	}
	bn = ag
d3:
	my = m.G1
	if my == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mK = m.G1
	if mK == 1 {
		g = d
		h = c
		i = bm
		j = o
		k = 13
		goto a
	}
	bp = cz
	goto bn
dW:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 12
	mj = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(cw)))
	ml = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	ag = mk
	cx = ml
	et = mm
	goto dX
d5:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = ew
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = ag
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = ah
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 12
	cz = 0
	goto y
dY:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	eu = mt
	goto dZ
d0:
	if ag != 0 {
		ah = 0
		goto d1
	}
	cz = 1
	goto y
d2:
	ew = 0
	m.StepsLeft = b - 1
	mw = Fn8509(m, ag, cx, ew)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		goto d5
	}
	bn = mw
	goto d3
d4:
	if bn == 0 {
		bo = ah
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	if ex == 0 {
		bo = ah
		goto z
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if mz&15 == 7 {
		bo = ah
		goto z
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = int32(uint32(mA)>>20) & 1
z:
	cz = bo
	goto y
bo:
	mM = base.B2i32(bp == 0)
	if bp == 0 {
		G = mM
		goto h
	}
	mN = base.B2i32(c < 0)
	if c < 0 {
		r = d
		u = mN
		v = o
		goto c
	}
	q = d
	goto b
bq:
	mP = base.B2i32(c == 0)
	if c == 0 {
		G = mP
		goto h
	}
	ez = c & 2
	if ez != 0 {
		G = ez
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	mQ = base.B2i32(eA&31 != 10)
	if eA&31 != 10 {
		G = mQ
		goto h
	}
	mR = *(*int32)(unsafe.Add(a, _consts[49]))
	bq = mR
	goto br
bs:
	eB = 0
	mT = m.G1
	if mT == 2 {
		goto d6
	}
	ai = bq
	cB = 60
	eC = eB
d7:
	m1 = m.G1
	if m1 == 2 {
		goto d8
	}
	eD = eB
d9:
	m8 = m.G1
	if m8 == 0 {
		goto ea
	}
	aj = eC
eb:
	m9 = m.G1
	eE = 0
	if base.B2i32(m9 == eE)|base.B2i32(eD == eE) != 0 {
		goto ec
	}
	br = ai
ed:
	nc = m.G1
	if nc == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	no = m.G1
	if no == 1 {
		g = d
		h = c
		i = bq
		j = o
		k = 14
		goto a
	}
	bt = cD
	goto bt
d6:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 12
	mX = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(cA)))
	mZ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ai = mY
	cB = mZ
	eC = m0
	goto d7
ef:
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = eF
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 4
	nk = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ai
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = aj
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 12
	cD = 0
	goto A
d8:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	eD = m7
	goto d9
ea:
	if ai != 0 {
		aj = 0
		goto eb
	}
	cD = 1
	goto A
ec:
	eF = 0
	m.StepsLeft = b - 1
	na = Fn8509(m, ai, cB, eF)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		goto ef
	}
	br = na
	goto ed
ee:
	if br == 0 {
		bs = aj
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(br+8)))
	if eG == 0 {
		bs = aj
		goto B
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if nd&15 == 7 {
		bs = aj
		goto B
	}
	ne = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = int32(uint32(ne)>>20) & 1
B:
	cD = bs
	goto A
bu:
	nq = base.B2i32(bt == 0)
	if bt == 0 {
		G = nq
		goto h
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	nr = base.B2i32(eH&32 == 0)
	if eH&32 == 0 {
		r = d
		u = nr
		v = o
		goto c
	}
	q = d
	goto b
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	bu = e + 24
	goto bw
bx:
	nu = m.G1
	if nu == 2 {
		goto eg
	}
	bw = c
	cE = 60
	cF = 1
	cG = bu
eh:
	nD = m.G1
	nE = m.G1
	if nE == 2 {
		goto ei
	}
	eI = 0
ej:
	if base.B2i32(nD == 0)|base.B2i32(eI == 0) != 0 {
		goto ek
	}
	eK = bw
el:
	nN = m.G1
	if nN == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nX = m.G1
	if nX == 1 {
		g = d
		h = c
		i = bu
		j = o
		k = 15
		goto a
	}
	ak = eL
	goto by
eg:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 16
	ny = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(ny)))
	nz = *(*int32)(unsafe.Add(a, uint32(bv)))
	nA = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = nz
	cE = nA
	cF = nB
	cG = nC
	goto eh
en:
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = eJ
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 4
	nT = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cG
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 16
	eL = 0
	goto L
ei:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	eI = nK
	goto ej
ek:
	eJ = 0
	m.StepsLeft = b - 1
	nL = Fn8528(m, bw, cE, cF, cG, 10, eJ)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		goto en
	}
	eK = nL
	goto el
em:
	eL = eK
	goto L
bz:
	if ak == 10 {
		eP = d
		cL = ak
		cM = o
		goto bS
	}
	eM = ak & -3
	if eM != 0 {
		r = d
		u = eM
		v = o
		goto c
	}
	q = d
	goto b
bB:
	n0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bz = n0
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn3373(m, by, bz, 16835669)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		g = bz
		h = c
		i = by
		j = cH
		k = 16
		goto a
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	n5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bA = n5
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn3373(m, c, bA, 16835669)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		g = bA
		h = c
		i = cI
		j = cJ
		k = 17
		goto a
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	oa = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bC = oa
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn3373(m, bB, bC, 16835669)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		g = bC
		h = c
		i = bB
		j = cK
		k = 18
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	of = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bD = of
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3373(m, c, bD, 16835669)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		g = bD
		h = c
		i = cL
		j = cM
		k = 19
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	ok = base.B2i32(c == 0)
	if c == 0 {
		bE = ok
		goto k
	}
	eQ = c & 3
	if eQ != 0 {
		bE = eQ
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	ol = base.B2i32(eR&31 != 4)
	if eR&31 != 4 {
		bE = ol
		goto k
	}
	oA = *(*float64)(unsafe.Add(a, uint32(c+12)))
	eS = base.F64_ne(base.F64_abs(oA), math.Float64frombits(uint64(0x7ff0000000000000)))
	if eS != 0 {
		bE = eS
		goto k
	}
	om = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = om
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	cN = bE
	goto bZ
b0:
	eT = 1
	m.StepsLeft = b - 1
	oo = Fn8516(m, r, 45, eT, e)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == eT {
		g = r
		h = c
		i = cN
		j = v
		k = 20
		goto a
	}
	eU = oo
	goto b1
b2:
	m.G0 = e + 32
	m.StepsLeft = b
	return q
}
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, gE, gF, gG, gH, gI, I, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, aC, F, A, cb, dY, dZ, G, X, R, H, U, cc, gV int32
	var gW, gX, gY, gZ, g0, g1, i, g2, g3, d0, c, E, g4, cd, g5, d1 int32
	var ce, C, h, g6, g7, d2, d3, g8, g9, d4, cf, ha, ap, hb, d5, hc int32
	var hd, aq, he, hf, hg, hh, hi, hj, hk, d6, hl, hm, a7, cg, hn, ho int32
	var hp, hq, hr, hs, ht, hu, d7, ch, hv, hw, d8, hx, hy, hz, hA, hB int32
	var hC, hD, d9, hE, hF, hG, ea, eb, hH, ci, hI, a8, Y, S, hJ, a9 int32
	var hK, cj, hL, hM, hN, hO, hP, ck, hQ, hR, hS, ba, ec, ed, hT, hU int32
	var hV, hW, hX, hY, hZ, ee, h0, ef, bb, aj, h1, eg, cl, cm, cn, h2 int32
	var eh, h3, h4, bc, h5, h6, ei, ej, ek, h7, el, h8, em, h9, ia, ib int32
	var ic, id, ie, co, ig, ih, ii, en, ij, d, ik, il, bd, im, eo, in int32
	var io, ip, iq, ir, ep, is, it, be, eq, iu, cp, iv, iw, ix, iy, iz int32
	var iA, iB, iC, er, iD, iE, cq, iF, es, iG, iH, cr, iI, iJ, iK, iL int32
	var iM, iN, et, iO, iP, iQ, eu, iR, g, iS, ev, iT, iU, ew, cs, iV int32
	var Z, iW, ct, ex, ey, iX, cu, iY, ez, eA, cv, ar, iZ, eB, eC, eD int32
	var eE, eF, j, eG, N, z, bf, e, aD, eH, i0, cw, i1, cx, bg, eI int32
	var i2, eJ, cy, as, eK, aE, bh, cz, i3, cA, i4, i5, i6, i7, i8, aF int32
	var i9, ja, jb, jc, jd, cB, cC, bi, eL, eM, je, jf, jg, jh, ji, jj int32
	var jk, bj, jl, jm, at, cD, cE, jn, eN, jo, jp, au, jq, cF, jr, js int32
	var jt, ju, jv, eO, jw, cG, cH, jx, jy, jz, jA, jB, jC, aG, jD, jE int32
	var jF, eP, jG, cI, jH, aa, O, bk, eQ, jI, eR, cJ, jJ, cK, jK, jL int32
	var jM, jN, jO, aH, jP, jQ, jR, jS, jT, cL, cM, bl, eS, eT, jU, jV int32
	var jW, jX, jY, jZ, j0, bm, j1, j2, av, cN, cO, j3, eU, j4, j5, aw int32
	var j6, cP, j7, j8, j9, ka, kb, eV, kc, cQ, cR, kd, ke, kf, kg, kh int32
	var ki, aI, kj, kk, kl, eW, km, aJ, kn, ko, aK, eX, kp, eY, eZ, ax int32
	var aL, f, bn, kq, kr, ak, al, ks, kt, ku, kv, kw, kx, cS, ky, kz int32
	var kA, bo, cT, bp, kB, kC, kD, kE, kF, kG, kH, cU, kI, e0, kJ, kK int32
	var bq, kL, e1, kM, kN, e2, e3, kO, kP, kQ, kR, kS, kT, cV, kU, kV int32
	var kW, e4, kX, P, kY, br, kZ, e5, k0, cW, cX, k1, k2, aM, k3, bs int32
	var k4, k5, k6, k7, k8, bt, k9, la, lb, lc, cY, e6, cZ, c0, ld, le int32
	var lf, lg, lh, li, lj, bu, lk, ll, bv, bw, ay, lm, e7, ln, lo, bx int32
	var lp, e8, lq, by, bz, lr, ls, e9, lt, bA, lu, lv, lw, fa, lx, c1 int32
	var c2, c3, c4, ly, lz, lA, lB, lC, lD, bB, lE, lF, lG, fb, lH, c5 int32
	var lI, fc, fd, fe, y, B, D, lJ, ff, fg, fh, fi, fj, aN, lK, fk int32
	var lL, bC, lM, lN, lO, lP, lQ, aO, lR, lS, lT, lU, lV, am, aP, fl int32
	var fm, fn, lW, lX, lY, lZ, l3, l4, l5, bD, l6, l7, fo, fp, aQ, bE int32
	var aR, l8, fq, l9, fr, ma, mb, bF, mc, md, me, bG, c6, mf, az, mg int32
	var mh, fs, mi, c7, mj, ft, mk, ml, mm, fu, mn, c8, mo, fv, bH, mp int32
	var c9, da, db, mq, mr, ms, mt, mu, mv, aS, mw, mx, my, fw, mz, dc int32
	var mA, mB, bI, mC, mD, mE, mF, mG, mH, fx, mI, mJ, bJ, dd, mK, mL int32
	var mM, mN, mO, mP, mQ, mR, fy, fz, de, mS, mT, fA, mU, mV, mW, mX int32
	var mY, mZ, m0, fB, m1, m2, m3, fC, m4, df, m5, fD, an, m6, m7, aT int32
	var fE, m8, m9, na, nb, nc, nd, fF, ne, nf, bK, dg, ng, nh, ni, nj int32
	var nk, nl, nm, nn, fG, dh, no, np, fH, nq, nr, ns, nt, nu, nv, nw int32
	var fI, nx, ny, nz, fJ, nA, di, nB, nC, bL, nD, nE, nF, nG, nH, nI int32
	var fK, nJ, nK, bM, dj, nL, nM, nN, nO, nP, nQ, nR, nS, fL, dk, fM int32
	var nT, nU, fN, nV, nW, nX, nY, nZ, n0, n1, fO, n2, n3, n4, fP, n5 int32
	var dl, n6, dm, aA, n7, n8, n9, oa, ob, oc, fQ, od, oe, bN, dn, of int32
	var og, oh, oi, oj, ok, ol, om, fR, fS, fT, on, oo, fU, op, oq, or int32
	var os, ot, ou, ov, fV, ow, ox, oy, fW, oz, do, oA, oB, dp, oC, oD int32
	var oE, oF, oG, oH, fX, oI, oJ, bO, dq, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, fY, dr, fZ, oS, oT, f0, oU, oV, oW, oX, oY, oZ, o0, f1, o1 int32
	var o2, o3, f2, o4, f3, ds, T, o5, o6, f4, f5, f6, dt, du, f7, bP int32
	var o7, o8, o9, bQ, aU, pa, pb, pc, pd, pe, pf, pg, ph, bR, pi, pj int32
	var pk, pl, pm, pn, po, pp, f8, pq, pr, f9, ps, pt, pu, pv, pw, px int32
	var ga, py, pz, pA, pB, pC, gb, pD, bS, pE, pF, pG, pH, aV, aW, aX int32
	var aY, aZ, a0, a1, pI, pJ, gc, ab, ac, V, W, ad, ae, af, ag, ah int32
	var ai, pK, pL, pM, pN, pO, pP, dv, pQ, pR, pS, bT, dw, dx, pT, pU int32
	var pV, pW, pX, pY, pZ, dy, p0, gd, p1, p2, dz, p3, ge, p4, p5, gf int32
	var gg, p6, p7, p8, p9, qa, qb, dA, qc, qd, qe, qf, qg, dB, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, qh, qi, b3, qj, qk, ql, b4, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, qm, gh, qn, qo, gi, gj, dM, dN int32
	var dO, gk, gl, gm, dP, gn, gp, gq, qp, b5, qq, qr, qs, qt, qu, a2 int32
	var qv, qw, qx, qy, qz, ao, a3, gr, gs, gt, qA, qB, qC, qD, qE, qF int32
	var qG, b6, qH, qI, gu, gv, a4, b7, a5, qJ, gw, qK, gx, qL, qM, b8 int32
	var qN, qO, qP, b9, dQ, qQ, aB, qR, qS, gy, qT, dR, qU, gz, qV, qW int32
	var qX, gA, qY, dS, qZ, gB, ca, q0, dT, dU, dV, q1, q2, q3, q4, q5 int32
	var q6, a6, q7, q8, q9, gC, ra, gD, J, K, rb, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, rc, rd, re, rf, rg, rh, L, ri int32
	var rj, rk int32
	var dW, dX int64
	_, _, _ = iY, jr, j7
	Q = 0
	gE = m.G1
	if gE == 2 {
		goto N
	}
	aC = l0
	F = l1
	A = l2
	cb = Q
	dY = Q
	dZ = Q
	G = Q
	X = Q
	R = Q
	H = Q
	U = Q
	cc = Q
O:
	gV = m.G1
	if gV == 2 {
		goto P
	}
	i = Q
Q:
	g2 = m.G1
	if g2 == 0 {
		goto R
	}
	c = dY
	E = dZ
S:
	g4 = m.G1
	if g4 == 0 {
		goto T
	}
	ce = aC
	C = cb
	h = cc
U:
	g6 = m.G1
	if g6 == 0 {
		goto V
	}
	ap = ce
W:
	hb = m.G1
	d5 = 0
	if base.B2i32(hb == d5)|base.B2i32(i == d5) != 0 {
		goto X
	}
	aq = C
Y:
	he = m.G1
	if he == 0 {
		goto Z
	}
aa:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(i == 1) != 0 {
		goto ab
	}
	ci = R
ac:
	hI = m.G1
	if hI == 0 {
		J = c
		K = ci
		goto b
	}
	a8 = ap
	Y = aq
	S = ci
e:
	hJ = m.G1
	if hJ != 0 {
		goto ad
	}
	a9 = c + 12
ae:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 2) != 0 {
		goto af
	}
	d = X
ag:
	ik = m.G1
	if ik == 0 {
		goto ah
	}
	bd = a9
ai:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(i == 3) != 0 {
		goto aj
	}
	g = U
ak:
	iS = m.G1
	if iS == 0 {
		goto al
	}
	eB = bd
	eC = F
	eD = A
	eE = Y
	eF = E
	j = S
am:
	eG = eB
	N = eC
	z = eD
	bf = eE
	e = eF
	aD = G
	eH = H
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = m.G1
	if i0 != 0 {
		goto ao
	}
	cw = bf - e
ap:
	i1 = m.G1
	if i1 == 0 {
		goto aq
	}
	aE = cw
	bh = bf
	cz = eH
ar:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(i == 4) != 0 {
		goto as
	}
	cI = aD
at:
	jH = m.G1
	if jH == 0 {
		goto au
	}
	aa = aE
	O = bh
	bk = cI
	eQ = cz
av:
	jI = m.G1
	if jI == 0 {
		goto aw
	}
	cJ = eQ
ax:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(i == 5) != 0 {
		goto ay
	}
	aJ = bk
az:
	kn = m.G1
	if kn == 0 {
		goto aA
	}
	eY = O
	eZ = cJ
aB:
	ax = aa
	aL = eY
	f = aJ
	bn = eZ
n:
	kq = m.G1
	if kq == 0 {
		goto aC
	}
	ak = N
	al = bn
aD:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(i == 6) != 0 {
		goto aE
	}
	P = aL
aF:
	kY = m.G1
	if kY != 0 {
		goto aG
	}
	br = base.B2i32(P == 0)
aH:
	kZ = m.G1
	if kZ == 0 {
		goto aI
	}
	cX = br
aJ:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(i == 7) != 0 {
		goto aK
	}
aL:
	aM = cX
f:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(i == 8) != 0 {
		goto aM
	}
	c5 = aM
aN:
	lI = m.G1
	if lI == 0 {
		goto aO
	}
	fe = c5
	y = ak
	B = P
	D = al
aP:
	lJ = m.G1
	if lJ == 0 {
		goto aQ
	}
	aN = fe
aR:
	lK = m.G1
	if aN != 0 {
		goto aS
	}
	fk = 1
aT:
	if fk != 0 {
		goto aU
	}
	fD = aN
	an = z
aV:
	m6 = m.G1
	m7 = m.G1
	if m7 != 0 {
		goto aW
	}
	aT = base.B2i32(e != d)
aX:
	if aT != 0 {
		goto aY
	}
	fE = 1
aZ:
	if fE != 0 {
		goto a0
	}
	dm = aT
	aA = an
a1:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(i == 13) != 0 {
		goto a2
	}
	do = dm
a3:
	oA = m.G1
	if oA == 0 {
		goto a4
	}
	dp = do
a5:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(i == 14) != 0 {
		goto a6
	}
	f3 = aA
a7:
	ds = dp
	T = f3
o:
	o5 = m.G1
	if o5 == 0 {
		goto a8
	}
	f7 = ds
	bP = e
a9:
	o7 = m.G1
	if o7 == 0 {
		goto ba
	}
	bQ = f7
	aU = B
bb:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(i == 15) != 0 {
		goto bc
	}
	bS = bQ
bd:
	pE = m.G1
	if pE == 0 {
		goto be
	}
bf:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(i == 16) != 0 {
		goto bg
	}
bh:
	pH = m.G1
	if pH == 0 {
		goto bi
	}
	aV = bS
	aW = y
	aX = T
	aY = aU
	aZ = bP
	a0 = f
	a1 = D
d:
	pI = m.G1
	if pI == 0 {
		goto bj
	}
	gc = aY
bk:
	ab = aV
	ac = aW
	V = aX
	W = gc
	ad = aZ
	ae = a0
	af = d
	ag = j
	ah = a1
	ai = g
c:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(i == 17) != 0 {
		goto bl
	}
bm:
	qg = m.G1
	if qg == 0 {
		goto bn
	}
	dB = ab
	bU = ac
	bV = V
	bW = W
	bX = ad
	bY = ae
	bZ = af
	b0 = ag
	b1 = ah
	b2 = ai
p:
	qh = m.G1
	if qh == 0 {
		goto bo
	}
	b3 = dB
bp:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(i == 18) != 0 {
		goto bq
	}
br:
	ql = m.G1
	if ql == 0 {
		goto bs
	}
	b4 = b3
	dC = bU
	dD = bV
	dE = bW
	dF = bX
	dG = bY
	dH = bZ
	dI = b0
	dJ = b1
	dK = b2
	dL = h
bt:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(i == 19) != 0 {
		goto bu
	}
bv:
	qo = m.G1
	if qo == 0 {
		goto bw
	}
	gi = b4
	gj = dC
	dM = dD
	dN = dE
	dO = c
	gk = dF
	gl = dG
	gm = dH
	dP = dI
	gn = dJ
	gp = dK
	gq = dL
bx:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(i == 20) != 0 {
		goto by
	}
	gD = dP
bz:
	J = dO
	K = gD
b:
	rb = m.G1
	if rb == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 48
	gI = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(I)))
	gK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gP = *(*int32)(unsafe.Add(a, uint32(I)+28))
	gQ = *(*int32)(unsafe.Add(a, uint32(I)+32))
	gR = *(*int32)(unsafe.Add(a, uint32(I)+36))
	gS = *(*int32)(unsafe.Add(a, uint32(I)+40))
	gT = *(*int32)(unsafe.Add(a, uint32(I)+44))
	gU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aC = gJ
	F = gU
	A = gK
	cb = gL
	dY = gM
	dZ = gN
	G = gO
	X = gP
	R = gR
	H = gQ
	U = gT
	cc = gS
	goto O
a:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = x
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 4
	rh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = v
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 48
	m.StepsLeft = b
	return 0
P:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	i = g1
	goto Q
R:
	g3 = m.G0
	d0 = g3 - 16
	m.G0 = d0
	c = d0
	E = base.B2i32(uint32(aC-3) <= 4294967293)
	goto S
T:
	if E != 0 {
		b4 = aC
		dC = F
		dD = A
		dE = cb
		dF = E
		dG = G
		dH = X
		dI = R
		dJ = H
		dK = U
		dL = cc
		goto bt
	}
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd
	if aC != 1 {
		goto bB
	}
	d1 = 0
bC:
	ce = base.B2i32(cd&255 == 14)
	C = cd
	h = d1
	goto U
bB:
	g5 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	d1 = base.B2i32(g5&-3 == 0)
	goto bC
V:
	if ce == 0 {
		goto bD
	}
bE:
	if C&255 == 14 {
		goto bF
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	d4 = g9
bG:
	cf = base.B2i32(d4&14 == 10)
bH:
	ha = base.B2i32(cf == 0)
	if cf == 0 {
		ab = ha
		ac = F
		V = A
		W = C
		ad = E
		ae = G
		af = X
		ag = R
		ah = H
		ai = U
		goto c
	}
	ap = c + 12
	goto W
bD:
	g7 = base.B2i32(C == 0)
	if C == 0 {
		a8 = g7
		Y = C
		S = R
		goto e
	}
	d2 = C & 3
	if d2 != 0 {
		a8 = d2
		Y = C
		S = R
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	g8 = base.B2i32(d3&31 != 20)
	if d3&31 != 20 {
		a8 = g8
		Y = C
		S = R
		goto e
	}
	goto bE
bF:
	if uint32(C) < 44800 {
		cf = 0
		goto bH
	}
	d4 = int32(uint32(C) >> 8)
	goto bG
X:
	m.StepsLeft = b - 1
	hc = Fn7847(m, ap)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		k = ap
		l = F
		n = A
		o = C
		p = c
		q = E
		r = G
		s = X
		t = R
		u = H
		v = U
		w = h
		x = 0
		goto a
	}
	aq = hc
	goto Y
Z:
	if aq == 0 {
		goto bI
	}
	if h != 0 {
		gi = ap
		gj = F
		dM = A
		dN = aq
		dO = c
		gk = E
		gl = G
		gm = X
		dP = R
		gn = H
		gp = U
		gq = h
		goto bx
	}
	goto aa
bI:
	J = c
	K = 0
	goto b
ab:
	hg = m.G1
	if hg == 2 {
		goto bJ
	}
	a7 = A
	cg = aq
bK:
	hn = m.G1
	ho = m.G1
	if ho == 2 {
		goto bL
	}
	d7 = 0
bM:
	if base.B2i32(hn == 0)|base.B2i32(d7 == 0) != 0 {
		goto bN
	}
	d8 = a7
bO:
	hx = m.G1
	if hx == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eb = 1
	hH = m.G1
	if hH == eb {
		k = ap
		l = F
		n = A
		o = aq
		p = c
		q = E
		r = G
		s = X
		t = R
		u = H
		v = U
		w = h
		x = eb
		goto a
	}
	ci = ea
	goto ac
bJ:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 8
	hk = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(d6)))
	hm = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	a7 = hl
	cg = hm
	goto bK
bQ:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = ch
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = a7
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = cg
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 8
	ea = 0
	goto q
bL:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	d7 = hu
	goto bM
bN:
	ch = 0
	m.StepsLeft = b - 1
	hv = Fn8446(m, a7, cg, ch, ch)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto bQ
	}
	d8 = hv
	goto bO
bP:
	ea = d8
	goto q
ad:
	a9 = a8
	goto ae
af:
	cj = 0
	hL = m.G1
	if hL == 2 {
		goto bR
	}
	ba = a9
	ec = cj
	ed = cj
bS:
	hT = m.G1
	if hT == 2 {
		goto bT
	}
	ee = cj
bU:
	h0 = m.G1
	if h0 == 0 {
		goto bV
	}
	bb = ec
	aj = ed
bW:
	h1 = m.G1
	if h1 == 0 {
		goto bX
	}
	cn = bb
bY:
	h2 = m.G1
	eh = 0
	if base.B2i32(h2 == eh)|base.B2i32(ee == eh) != 0 {
		goto bZ
	}
	bc = aj
b0:
	h5 = m.G1
	if h5 == 0 {
		goto b1
	}
	ei = cn
b2:
	ej = ei
	ek = bc
b3:
	h7 = m.G1
	if h7 == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ij = m.G1
	if ij == 1 {
		k = a9
		l = F
		n = A
		o = Y
		p = c
		q = E
		r = G
		s = X
		t = S
		u = H
		v = U
		w = h
		x = 2
		goto a
	}
	d = en
	goto ag
bR:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	hR = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	ba = hQ
	ec = hS
	ed = hR
	goto bS
b5:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = 0
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ba
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = cn
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 12
	en = 0
	goto r
bT:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	ee = hZ
	goto bU
bV:
	ef = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = base.B2i32(ef == 0)
	aj = ef
	goto bW
bX:
	if bb != 0 {
		cm = bb
		goto s
	}
	eg = aj & 3
	if eg != 0 {
		cm = eg
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cl&31 == 5 {
		ej = cl
		ek = aj
		goto b3
	}
	cm = cl
s:
	cn = cm
	goto bY
bZ:
	m.StepsLeft = b - 1
	h3 = Fn5985(m, aj, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto b5
	}
	bc = h3
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc
	h6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	ei = h6
	goto b2
b4:
	el = ek + 16
	if ej&8192 != 0 {
		goto b6
	}
	em = el
b7:
	en = em
	goto r
b6:
	h8 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = h8
	goto b7
ah:
	il = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = il
	goto ai
aj:
	eo = 0
	in = m.G1
	if in == 2 {
		goto b8
	}
	be = bd
	eq = eo
b9:
	iu = m.G1
	if iu != 0 {
		goto ca
	}
	cp = 0
cb:
	iv = m.G1
	iw = m.G1
	if iw == 2 {
		goto cc
	}
	er = eo
cd:
	if base.B2i32(iv == 0)|base.B2i32(er == 0) != 0 {
		goto ce
	}
	cq = be
cf:
	iF = m.G1
	if iF == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iR = m.G1
	if iR == 1 {
		k = bd
		l = F
		n = A
		o = Y
		p = c
		q = E
		r = G
		s = d
		t = S
		u = H
		v = U
		w = h
		x = 3
		goto a
	}
	g = eu
	goto ak
ch:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(et))) = be
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = cp
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 8
	eu = 0
	goto t
b8:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 8
	ir = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(ep)))
	it = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	be = is
	eq = it
	goto b9
ca:
	cp = eq
	goto cb
cc:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	er = iC
	goto cd
ce:
	m.StepsLeft = b - 1
	iD = Fn3462(m, be)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto ch
	}
	cq = iD
	goto cf
cg:
	if cq < 0 {
		cr = cp
		goto u
	}
	es = cq & 16777215
	iG = *(*int32)(unsafe.Add(a, _consts[73]))
	if iG <= es {
		cr = 0
		goto u
	}
	iH = *(*int32)(unsafe.Add(a, uint32(es<<4)+uint32(_consts[74])))
	cr = iH
u:
	eu = cr
	goto t
al:
	ev = *(*int32)(unsafe.Add(a, uint32(g+12)))
	iT = base.B2i32(ev != 1)
	if ev != 1 {
		dB = iT
		bU = F
		bV = A
		bW = Y
		bX = E
		bY = G
		bZ = d
		b0 = S
		b1 = H
		b2 = g
		goto p
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	ew = iU & 1
	if ew != 0 {
		dB = ew
		bU = F
		bV = A
		bW = Y
		bX = E
		bY = G
		bZ = d
		b0 = S
		b1 = H
		b2 = g
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	Z = d + iV
	iW = base.B2i32(uint32(Z) <= uint32(d))
	if uint32(Z) <= uint32(d) {
		ab = iW
		ac = Z
		V = A
		W = cs
		ad = E
		ae = G
		af = d
		ag = S
		ah = H
		ai = g
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ct == 0 {
		ab = ct
		ac = Z
		V = A
		W = cs
		ad = E
		ae = G
		af = d
		ag = S
		ah = H
		ai = g
		goto c
	}
	ex = 6
	ey = d + 2
	if uint32(Z) <= uint32(ey) {
		cv = A
		ar = d
		goto v
	}
	if ct != 58 {
		cv = A
		ar = d
		goto v
	}
	iX = *(*int32)(unsafe.Add(a, _consts[75]))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	iY = base.B2i32(cu == 58)
	if cu == 58 {
		goto ci
	}
	ez = A
cj:
	if cu == 58 {
		goto ck
	}
	eA = d
cl:
	cv = ez
	ar = eA
v:
	iZ = base.B2i32(uint32(Z) <= uint32(ar))
	if uint32(Z) <= uint32(ar) {
		J = c
		K = ex
		goto b
	}
	eB = iZ
	eC = Z
	eD = cv
	eE = ar
	eF = ar
	j = ex
	goto am
ci:
	ez = iX
	goto cj
ck:
	eA = ey
	goto cl
ao:
	cw = eG
	goto ap
aq:
	cx = cw
	bg = bf
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	i2 = base.B2i32(eI == 58)
	if eI == 58 {
		aa = cx
		O = bg
		bk = aD
		eQ = i2
		goto av
	}
	eJ = 1
	cy = cx + eJ
	as = bg + eJ
	if uint32(as) < uint32(N) {
		cx = cy
		bg = as
		goto cm
	}
	eK = base.B2i32(as == e)
	if as == e {
		aV = cy
		aW = N
		aX = z
		aY = as
		aZ = e
		a0 = aD
		a1 = eK
		goto d
	}
	aE = cy
	bh = as
	cz = eK
	goto ar
as:
	cA = 0
	i4 = m.G1
	if i4 == 2 {
		goto cn
	}
	cB = e
	cC = aE
	bi = g
	eL = cA
	eM = cA
co:
	je = m.G1
	if je == 2 {
		goto cp
	}
	bj = cA
cq:
	jl = m.G1
	if jl == 0 {
		goto cr
	}
	cD = eL
	cE = eM
cs:
	jn = m.G1
	eN = 0
	if base.B2i32(jn == eN)|base.B2i32(bj == eN) != 0 {
		goto ct
	}
	au = bi
cu:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(bj == 1) != 0 {
		goto cv
	}
cw:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(bj == 2) != 0 {
		goto cx
	}
	eO = au
cy:
	jw = m.G1
	if jw == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jG = m.G1
	if jG == 1 {
		k = aE
		l = N
		n = z
		o = bh
		p = c
		q = e
		r = aD
		s = d
		t = j
		u = cz
		v = g
		w = h
		x = 4
		goto a
	}
	cI = eP
	goto at
cn:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 20
	i8 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ja = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cB = i9
	cC = jd
	bi = ja
	eL = jb
	eM = jc
	goto co
g:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = cH
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cB
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = cE
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 20
	eP = 0
	goto w
cp:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	bj = jk
	goto cq
cr:
	jm = m.G0
	at = jm - 32
	m.G0 = at
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = dW
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = dW
	cD = at
	cE = at + 8
	goto cs
ct:
	m.StepsLeft = b - 1
	jo = Fn7425(m, cE, cB, cC, bi)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		cG = bi
		cH = 0
		goto g
	}
	au = jo
	goto cu
cv:
	cF = 1
	m.StepsLeft = b - 1
	jr = Fn7821(m, au, cF)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == cF {
		cG = au
		cH = cF
		goto g
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	ju = Fn7848(m, au)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		cG = au
		cH = 2
		goto g
	}
	eO = ju
	goto cy
cz:
	m.G0 = cD + 32
	eP = eO
	goto w
au:
	ax = aE
	aL = bh
	f = cI
	bn = e
	goto n
aw:
	eR = base.B2i32(O == e)
	if O == e {
		aV = aa
		aW = N
		aX = z
		aY = O
		aZ = e
		a0 = bk
		a1 = eR
		goto d
	}
	cJ = eR
	goto ax
ay:
	cK = 0
	jK = m.G1
	if jK == 2 {
		goto cA
	}
	cL = e
	cM = aa
	bl = g
	eS = cK
	eT = cK
cB:
	jU = m.G1
	if jU == 2 {
		goto cC
	}
	bm = cK
cD:
	j1 = m.G1
	if j1 == 0 {
		goto cE
	}
	cN = eS
	cO = eT
cF:
	j3 = m.G1
	eU = 0
	if base.B2i32(j3 == eU)|base.B2i32(bm == eU) != 0 {
		goto cG
	}
	aw = bl
cH:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(bm == 1) != 0 {
		goto cI
	}
cJ:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(bm == 2) != 0 {
		goto cK
	}
	eV = aw
cL:
	kc = m.G1
	if kc == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	km = m.G1
	if km == 1 {
		k = aa
		l = N
		n = z
		o = O
		p = c
		q = e
		r = bk
		s = d
		t = j
		u = cJ
		v = g
		w = h
		x = 5
		goto a
	}
	aJ = eW
	goto az
cA:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 20
	jO = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(aH)))
	jQ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	jT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cL = jP
	cM = jT
	bl = jQ
	eS = jR
	eT = jS
	goto cB
h:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = cR
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cL
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = cO
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 20
	eW = 0
	goto x
cC:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	bm = j0
	goto cD
cE:
	j2 = m.G0
	av = j2 - 32
	m.G0 = av
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = dX
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = dX
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = dX
	cN = av
	cO = av + 8
	goto cF
cG:
	m.StepsLeft = b - 1
	j4 = Fn7425(m, cO, cL, cM, bl)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		cQ = bl
		cR = 0
		goto h
	}
	aw = j4
	goto cH
cI:
	cP = 1
	m.StepsLeft = b - 1
	j7 = Fn7821(m, aw, cP)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == cP {
		cQ = aw
		cR = cP
		goto h
	}
	goto cJ
cK:
	m.StepsLeft = b - 1
	ka = Fn7848(m, aw)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		cQ = aw
		cR = 2
		goto h
	}
	eV = ka
	goto cL
cM:
	m.G0 = cN + 32
	eW = eV
	goto x
aA:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ko != 58 {
		goto cN
	}
	aK = O + 2
	if uint32(N) <= uint32(aK) {
		aV = aa
		aW = N
		aX = z
		aY = O
		aZ = e
		a0 = aJ
		a1 = aK
		goto d
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	kp = base.B2i32(eX != 58)
	if eX != 58 {
		aV = aa
		aW = N
		aX = z
		aY = kp
		aZ = e
		a0 = aJ
		a1 = aK
		goto d
	}
	eY = aK
	eZ = aK
	goto aB
cN:
	ax = aa
	aL = O
	f = aJ
	bn = e
	goto n
aC:
	if f != 0 {
		fe = ax
		y = N
		B = aL
		D = bn
		goto aP
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = e - d
	al = kr
	goto aD
aE:
	kt = m.G1
	if kt == 2 {
		goto cO
	}
	bo = al
	cT = ak
	bp = ax
cP:
	kB = m.G1
	if kB == 2 {
		goto cQ
	}
	cU = 0
cR:
	kI = m.G1
	e0 = 0
	if base.B2i32(kI == e0)|base.B2i32(cU == e0) != 0 {
		goto cS
	}
	bq = bp
cT:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(cU == 1) != 0 {
		goto cU
	}
cV:
	kN = m.G1
	if kN == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kX = m.G1
	if kX == 1 {
		k = ax
		l = ak
		n = z
		o = aL
		p = c
		q = e
		r = f
		s = d
		t = j
		u = al
		v = g
		w = h
		x = 6
		goto a
	}
	P = e4
	goto aF
cO:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 12
	kx = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(cS)))
	kz = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	bo = ky
	cT = kz
	bp = kA
	goto cP
z:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = e3
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bo
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = e2
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 12
	e4 = 0
	goto y
cQ:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	cU = kH
	goto cR
cS:
	m.StepsLeft = b - 1
	kJ = Fn7512(m, bo, cT, bp)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		e2 = bp
		e3 = 0
		goto z
	}
	bq = kJ
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn7498(m, bq, bo)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	kM = m.G1
	if kM == e1 {
		e2 = bq
		e3 = e1
		goto z
	}
	goto cV
cW:
	e4 = bq
	goto y
aG:
	br = ax
	goto aH
aI:
	if br != 0 {
		aM = br
		goto f
	}
	e5 = P & 3
	if e5 != 0 {
		aM = e5
		goto f
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	cW = k0 & 8
	if cW != 0 {
		aM = cW
		goto f
	}
	cX = cW
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn8322(m, P)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		k = cX
		l = ak
		n = z
		o = P
		p = c
		q = e
		r = f
		s = d
		t = j
		u = al
		v = g
		w = h
		x = 7
		goto a
	}
	goto aL
aM:
	bs = 0
	k4 = m.G1
	if k4 == 2 {
		goto cX
	}
	cY = P
	e6 = bs
	cZ = bs
	c0 = bs
cY:
	ld = m.G1
	if ld == 2 {
		goto cZ
	}
	bu = bs
c0:
	lk = m.G1
	if lk == 0 {
		goto c1
	}
	bw = cY
	ay = e6
c2:
	lm = m.G1
	e7 = 0
	if base.B2i32(lm == e7)|base.B2i32(bu == e7) != 0 {
		goto c3
	}
	bx = cZ
c4:
	lp = m.G1
	if lp == 0 {
		goto c5
	}
	by = bw
	bz = c0
c6:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(bu == 1) != 0 {
		goto c7
	}
	bA = by
c8:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(bu == 2) != 0 {
		goto c9
	}
	fa = bA
da:
	lx = m.G1
	if lx == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lH = m.G1
	if lH == 1 {
		k = aM
		l = ak
		n = z
		o = P
		p = c
		q = e
		r = f
		s = d
		t = j
		u = al
		v = g
		w = h
		x = 8
		goto a
	}
	c5 = fb
	goto aN
cX:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 16
	k8 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	la = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	cY = k9
	e6 = la
	cZ = lc
	c0 = lb
	goto cY
i:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = c4
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = c1
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c2
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	fb = 0
	goto A
cZ:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	bu = lj
	goto c0
c1:
	ll = m.G0
	bv = ll - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cY
	bw = bv + 12
	ay = bv
	goto c2
c3:
	m.StepsLeft = b - 1
	ln = Fn7501(m, bw)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		c1 = bw
		c2 = cZ
		c3 = c0
		c4 = 0
		goto i
	}
	bx = ln
	goto c4
c5:
	e8 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(e8+12)))
	by = e8
	bz = lq
	goto c6
c7:
	m.StepsLeft = b - 1
	ls = Fn3464(m, by)
	a = m.M
	b = m.StepsLeft
	e9 = 1
	lt = m.G1
	if lt == e9 {
		c1 = by
		c2 = bx
		c3 = bz
		c4 = e9
		goto i
	}
	bA = ls
	goto c8
c9:
	m.StepsLeft = b - 1
	lv = Fn7825(m, bx, bz, bA, 0)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		c1 = bA
		c2 = bx
		c3 = bz
		c4 = 2
		goto i
	}
	fa = lv
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ay + 12
	m.G0 = ay + 16
	fb = base.B2i32(fa == 10)
	goto A
aO:
	fc = 0
	fd = base.B2i32(c5 == fc)
	if fd != fc {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
		ab = fd
		ac = ak
		V = z
		W = P
		ad = e
		ae = f
		af = d
		ag = j
		ah = al
		ai = g
		goto c
	}
	J = c
	K = 0
	goto b
aQ:
	if base.B2i32(f&14 == 10)&base.B2i32(174 < uint32(f)) != 0 {
		aN = base.B2i32(h == 0)
		goto aR
	}
	ff = 0
	fg = base.B2i32(f&1 == ff)
	if fg != ff {
		m.StepsLeft = b - 1
		fj = Fn7835(m, f)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = fj
		ab = fg
		ac = y
		V = z
		W = fj
		ad = e
		ae = f
		af = d
		ag = j
		ah = D
		ai = g
		goto c
	}
	fh = f << 8
	fi = fh | 14
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fi
	ab = fh
	ac = y
	V = z
	W = fi
	ad = e
	ae = f
	af = d
	ag = j
	ah = D
	ai = g
	goto c
aS:
	fk = lK
	goto aT
aU:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(i == 9) != 0 {
		goto dc
	}
	dc = aN
dd:
	mA = m.G1
	if mA == 0 {
		goto de
	}
	bI = dc
df:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(i == 10) != 0 {
		goto dg
	}
	df = z
dh:
	m5 = m.G1
	if m5 == 0 {
		ds = bI
		T = df
		goto o
	}
	fD = bI
	an = df
	goto aV
dc:
	bC = 0
	lM = m.G1
	if lM == 2 {
		goto di
	}
	am = z
	aP = f
	fl = bC
	fm = bC
	fn = bC
dj:
	lW = m.G1
	if lW == 2 {
		goto dk
	}
	bD = bC
dl:
	l6 = m.G1
	if l6 == 0 {
		goto dm
	}
	aQ = fl
	bE = fm
	aR = fn
dn:
	l8 = m.G1
	if bE != 0 {
		goto do
	}
	fq = 1
dp:
	if fq == 0 {
		bH = aQ
		goto j
	}
	l9 = m.G1
	fr = 0
	if base.B2i32(l9 == fr)|base.B2i32(bD == fr) != 0 {
		goto dq
	}
	bF = bE
dr:
	mc = m.G1
	if mc == 0 {
		goto ds
	}
	bG = aQ
	c6 = bF
dt:
	mf = m.G1
	if mf == 0 {
		goto du
	}
	az = bG
dv:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(bD == 1) != 0 {
		goto dw
	}
	c7 = c6
dx:
	mj = m.G1
	if c7 != 0 {
		goto dy
	}
	ft = 1
dz:
	if ft == 0 {
		c8 = az
		goto B
	}
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(bD == 2) != 0 {
		goto dA
	}
	fu = am
dB:
	mn = m.G1
	if fu|mn == 0 {
		bH = az
		goto j
	}
	c8 = az
B:
	mo = m.G1
	if mo != 0 {
		goto dC
	}
	fv = 6
dD:
	bH = fv
j:
	mp = m.G1
	if mp == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mz = m.G1
	if mz == 1 {
		k = aN
		l = y
		n = z
		o = B
		p = c
		q = e
		r = f
		s = d
		t = j
		u = D
		v = g
		w = h
		x = 9
		goto a
	}
	dc = fw
	goto dd
di:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 20
	lQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = *(*int32)(unsafe.Add(a, uint32(aO)))
	lS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	lV = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	am = lR
	aP = lV
	fl = lS
	fm = lT
	fn = lU
	goto dj
k:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = db
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = am
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = aR
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 20
	fw = 0
	goto C
dk:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	bD = l5
	goto dl
dm:
	l7 = m.G0
	fo = l7 - 16
	m.G0 = fo
	fp = 0
	aQ = fp
	bE = base.B2i32(am == fp)
	aR = fo
	goto dn
do:
	fq = l8
	goto dp
dq:
	m.StepsLeft = b - 1
	ma = Fn8439(m, am, aP, aR)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		c9 = aQ
		da = bE
		db = 0
		goto k
	}
	bF = ma
	goto dr
ds:
	md = base.B2i32(bF == 0)
	if bF == 0 {
		bH = aQ
		goto j
	}
	me = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	bG = base.B2i32(me != 10)
	c6 = md
	goto dt
du:
	if bG != 0 {
		c8 = bG
		goto B
	}
	az = 0
	goto dv
dw:
	m.StepsLeft = b - 1
	mh = Fn8420(m, am, aP, 0)
	a = m.M
	b = m.StepsLeft
	fs = 1
	mi = m.G1
	if mi == fs {
		c9 = az
		da = c6
		db = fs
		goto k
	}
	c7 = mh
	goto dx
dy:
	ft = mj
	goto dz
dA:
	m.StepsLeft = b - 1
	ml = Fn8418(m, am, aP)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		c9 = az
		da = c7
		db = 2
		goto k
	}
	fu = ml
	goto dB
dC:
	fv = c8
	goto dD
dE:
	m.G0 = aR + 16
	fw = bH
	goto C
de:
	if dc == 0 {
		goto dF
	}
	mB = base.B2i32(y == B)
	if y == B {
		J = c
		K = j
		goto b
	}
	bI = mB
	goto df
dF:
	J = c
	K = 0
	goto b
dg:
	mD = m.G1
	if mD == 2 {
		goto dG
	}
	bJ = z
	dd = f
dH:
	mK = m.G1
	mL = m.G1
	if mL == 2 {
		goto dI
	}
	fy = 0
dJ:
	if base.B2i32(mK == 0)|base.B2i32(fy == 0) != 0 {
		goto dK
	}
	fA = bJ
dL:
	mU = m.G1
	if mU == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m4 = m.G1
	if m4 == 1 {
		k = bI
		l = y
		n = z
		o = B
		p = c
		q = e
		r = f
		s = d
		t = j
		u = D
		v = g
		w = h
		x = 10
		goto a
	}
	df = fC
	goto dh
dG:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 8
	mH = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = *(*int32)(unsafe.Add(a, uint32(fx)))
	mJ = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	bJ = mI
	dd = mJ
	goto dH
dN:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = de
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bJ
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = dd
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 8
	fC = 0
	goto D
dI:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	fy = mR
	goto dJ
dK:
	fz = 1
	de = 0
	m.StepsLeft = b - 1
	mS = Fn8429(m, bJ, dd, fz, de, de)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == fz {
		goto dN
	}
	fA = mS
	goto dL
dM:
	fC = fA
	goto D
aW:
	aT = fD
	goto aX
aY:
	fE = m6
	goto aZ
a0:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(i == 11) != 0 {
		goto dO
	}
	di = aT
dP:
	nB = m.G1
	if nB == 0 {
		goto dQ
	}
	bL = di
dR:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(i == 12) != 0 {
		goto dS
	}
	dl = an
dT:
	n6 = m.G1
	if n6 == 0 {
		ds = bL
		T = dl
		goto o
	}
	dm = bL
	aA = dl
	goto a1
dO:
	m9 = m.G1
	if m9 == 2 {
		goto dU
	}
	bK = an
	dg = f
dV:
	ng = m.G1
	nh = m.G1
	if nh == 2 {
		goto dW
	}
	fG = 0
dX:
	if base.B2i32(ng == 0)|base.B2i32(fG == 0) != 0 {
		goto dY
	}
	fH = bK
dZ:
	nq = m.G1
	if nq == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nA = m.G1
	if nA == 1 {
		k = aT
		l = y
		n = an
		o = B
		p = c
		q = e
		r = f
		s = d
		t = j
		u = D
		v = g
		w = h
		x = 11
		goto a
	}
	di = fJ
	goto dP
dU:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 8
	nd = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = *(*int32)(unsafe.Add(a, uint32(fF)))
	nf = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	bK = ne
	dg = nf
	goto dV
d1:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = dh
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bK
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = dg
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 8
	fJ = 0
	goto E
dW:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	fG = nn
	goto dX
dY:
	dh = 0
	m.StepsLeft = b - 1
	no = Fn8446(m, bK, dg, dh, dh)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		goto d1
	}
	fH = no
	goto dZ
d0:
	fJ = fH
	goto E
dQ:
	if di == 0 {
		goto d2
	}
	nC = base.B2i32(y == B)
	if y == B {
		J = c
		K = j
		goto b
	}
	bL = nC
	goto dR
d2:
	J = c
	K = 0
	goto b
dS:
	nE = m.G1
	if nE == 2 {
		goto d3
	}
	bM = an
	dj = f
d4:
	nL = m.G1
	nM = m.G1
	if nM == 2 {
		goto d5
	}
	fL = 0
d6:
	if base.B2i32(nL == 0)|base.B2i32(fL == 0) != 0 {
		goto d7
	}
	fN = bM
d8:
	nV = m.G1
	if nV == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	n5 = m.G1
	if n5 == 1 {
		k = bL
		l = y
		n = an
		o = B
		p = c
		q = e
		r = f
		s = d
		t = j
		u = D
		v = g
		w = h
		x = 12
		goto a
	}
	dl = fP
	goto dT
d3:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 8
	nI = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(nI)))
	nJ = *(*int32)(unsafe.Add(a, uint32(fK)))
	nK = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	bM = nJ
	dj = nK
	goto d4
ea:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = dk
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bM
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = dj
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 8
	fP = 0
	goto F
d5:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	fL = nS
	goto d6
d7:
	dk = 0
	fM = 1
	m.StepsLeft = b - 1
	nT = Fn8429(m, bM, dj, dk, fM, dk)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == fM {
		goto ea
	}
	fN = nT
	goto d8
d9:
	fP = fN
	goto F
a2:
	n8 = m.G1
	if n8 == 2 {
		goto eb
	}
	bN = aA
	dn = f
ec:
	of = m.G1
	og = m.G1
	if og == 2 {
		goto ed
	}
	fR = 0
ee:
	if base.B2i32(of == 0)|base.B2i32(fR == 0) != 0 {
		goto ef
	}
	fU = bN
eg:
	op = m.G1
	if op == 0 {
		fW = fU
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oz = m.G1
	if oz == 1 {
		k = dm
		l = y
		n = aA
		o = B
		p = c
		q = e
		r = f
		s = d
		t = j
		u = D
		v = g
		w = h
		x = 13
		goto a
	}
	do = fW
	goto a3
eb:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 8
	oc = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(fQ)))
	oe = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	bN = od
	dn = oe
	goto ec
eh:
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(or))) = fT
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 4
	ov = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bN
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = dn
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 8
	fW = 0
	goto G
ed:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	fR = om
	goto ee
ef:
	fS = 1
	fT = 0
	m.StepsLeft = b - 1
	on = Fn8446(m, bN, dn, fS, fT)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == fS {
		goto eh
	}
	fU = on
	goto eg
a4:
	if do == 0 {
		goto ei
	}
	oB = base.B2i32(y == B)
	if y == B {
		J = c
		K = j
		goto b
	}
	dp = oB
	goto a5
ei:
	J = c
	K = 0
	goto b
a6:
	oD = m.G1
	if oD == 2 {
		goto ej
	}
	bO = aA
	dq = f
ek:
	oK = m.G1
	oL = m.G1
	if oL == 2 {
		goto el
	}
	fY = 0
em:
	if base.B2i32(oK == 0)|base.B2i32(fY == 0) != 0 {
		goto en
	}
	f0 = bO
eo:
	oU = m.G1
	if oU == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	o4 = m.G1
	if o4 == 1 {
		k = dp
		l = y
		n = aA
		o = B
		p = c
		q = e
		r = f
		s = d
		t = j
		u = D
		v = g
		w = h
		x = 14
		goto a
	}
	f3 = f2
	goto a7
ej:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 8
	oH = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(fX)))
	oJ = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	bO = oI
	dq = oJ
	goto ek
eq:
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = fZ
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 4
	o0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = bO
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = dq
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 8
	f2 = 0
	goto H
el:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 4
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	fY = oR
	goto em
en:
	dr = 1
	fZ = 0
	m.StepsLeft = b - 1
	oS = Fn8429(m, bO, dq, dr, dr, fZ)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == dr {
		goto eq
	}
	f0 = oS
	goto eo
ep:
	f2 = f0
	goto H
a8:
	if uint32(y) <= uint32(B) {
		J = c
		K = j
		goto b
	}
	o6 = base.B2i32(T == 0)
	if T == 0 {
		dt = o6
		du = e
		goto I
	}
	f4 = T & 3
	if f4 != 0 {
		dt = f4
		du = e
		goto I
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(T)))
	f6 = base.B2i32(f5&30 == 2)
	if f5&30 == 2 {
		eG = f6
		N = y
		z = T
		bf = B
		e = D
		aD = f
		eH = D
		goto an
	}
	dt = f6
	du = D
I:
	f7 = dt
	bP = du
	goto a9
ba:
	o8 = *(*int32)(unsafe.Add(a, _consts[5]))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = o9
	aU = o8
	goto bb
bc:
	pb = m.G1
	if pb == 2 {
		goto er
	}
	bR = bQ
es:
	pi = m.G1
	pj = m.G1
	if pj == 2 {
		goto et
	}
	f8 = 0
eu:
	if base.B2i32(pi == 0)|base.B2i32(f8 == 0) != 0 {
		goto ev
	}
	f9 = bR
ew:
	ps = m.G1
	if ps == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	pD = m.G1
	if pD == 1 {
		k = bQ
		l = y
		n = T
		o = aU
		p = c
		q = bP
		r = f
		s = d
		t = j
		u = D
		v = g
		w = h
		x = 15
		goto a
	}
	bS = gb
	goto bd
er:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 4
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	bR = ph
	goto es
ey:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = 0
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	ga = 4
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + ga
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = bR
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + ga
	gb = 0
	goto J
et:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	f8 = pp
	goto eu
ev:
	m.StepsLeft = b - 1
	pq = Fn7563(m, bR)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		goto ey
	}
	f9 = pq
	goto ew
ex:
	gb = f9
	goto J
be:
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn3887(m, aU, 16877456, c)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		k = bS
		l = y
		n = T
		o = aU
		p = c
		q = bP
		r = f
		s = d
		t = j
		u = D
		v = g
		w = h
		x = 16
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gc = pJ
	goto bk
bl:
	pL = m.G1
	if pL == 2 {
		goto ez
	}
	bT = 17969120
	dw = V
	dx = W
eA:
	pT = m.G1
	if pT == 2 {
		goto eB
	}
	dy = 0
eC:
	p0 = m.G1
	gd = 0
	if base.B2i32(p0 == gd)|base.B2i32(dy == gd) != 0 {
		goto eD
	}
	dz = bT
eE:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(dy == 1) != 0 {
		goto eF
	}
eG:
	p5 = m.G1
	if p5 == 0 {
		goto eH
	}
eI:
	qf = m.G1
	if qf == 1 {
		k = ab
		l = ac
		n = V
		o = W
		p = c
		q = ad
		r = ae
		s = af
		t = ag
		u = ah
		v = ai
		w = h
		x = 17
		goto a
	}
	goto bm
ez:
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO - 12
	pP = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(pP)))
	pQ = *(*int32)(unsafe.Add(a, uint32(dv)))
	pR = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	bT = pQ
	dw = pR
	dx = pS
	goto eA
K:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = gg
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = gf
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = dx
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 12
	goto eI
eB:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	dy = pZ
	goto eC
eD:
	m.StepsLeft = b - 1
	p1 = Fn7428(m, bT)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		gf = bT
		gg = 0
		goto K
	}
	dz = p1
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn4015(m, dz, dw, dx)
	a = m.M
	b = m.StepsLeft
	ge = 1
	p4 = m.G1
	if p4 == ge {
		gf = dz
		gg = ge
		goto K
	}
	goto eG
eH:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	qi = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = qi
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn3887(m, b3, 16967846, 0)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		k = b3
		l = bU
		n = bV
		o = bW
		p = c
		q = bX
		r = bY
		s = bZ
		t = b0
		u = b1
		v = b2
		w = h
		x = 18
		goto a
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	gh = 1
	m.StepsLeft = b - 1
	Fn8492(m, b4, gh, 2)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == gh {
		k = b4
		l = dC
		n = dD
		o = dE
		p = c
		q = dF
		r = dG
		s = dH
		t = dI
		u = dJ
		v = dK
		w = dL
		x = 19
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b5 = 0
	qq = m.G1
	if qq == 2 {
		goto eJ
	}
	ao = dM
	a3 = dN
	gr = b5
	gs = b5
	gt = b5
eK:
	qA = m.G1
	if qA == 2 {
		goto eL
	}
	b6 = b5
eM:
	qH = m.G1
	if qH == 0 {
		goto eN
	}
	a4 = gr
	b7 = gs
	a5 = gt
eO:
	qJ = m.G1
	if b7 != 0 {
		goto eP
	}
	gw = 1
eQ:
	if gw == 0 {
		ca = a4
		goto l
	}
	qK = m.G1
	gx = 0
	if base.B2i32(qK == gx)|base.B2i32(b6 == gx) != 0 {
		goto eR
	}
	b8 = b7
eS:
	qN = m.G1
	if qN == 0 {
		goto eT
	}
	b9 = a4
	dQ = b8
eU:
	qQ = m.G1
	if qQ == 0 {
		goto eV
	}
	aB = b9
eW:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(b6 == 1) != 0 {
		goto eX
	}
	dR = dQ
eY:
	qU = m.G1
	if dR != 0 {
		goto eZ
	}
	gz = 1
e0:
	if gz == 0 {
		dS = aB
		goto L
	}
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(b6 == 2) != 0 {
		goto e1
	}
	gA = ao
e2:
	qY = m.G1
	if gA|qY == 0 {
		ca = aB
		goto l
	}
	dS = aB
L:
	qZ = m.G1
	if qZ != 0 {
		goto e3
	}
	gB = 6
e4:
	ca = gB
l:
	q0 = m.G1
	if q0 == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ra = m.G1
	if ra == 1 {
		k = gi
		l = gj
		n = dM
		o = dN
		p = dO
		q = gk
		r = gl
		s = gm
		t = dP
		u = gn
		v = gp
		w = gq
		x = 20
		goto a
	}
	gD = gC
	goto bz
eJ:
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt - 20
	qu = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(qu)))
	qv = *(*int32)(unsafe.Add(a, uint32(a2)))
	qw = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	qy = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	qz = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ao = qv
	a3 = qz
	gr = qw
	gs = qx
	gt = qy
	goto eK
m:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = dV
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ao
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = a5
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 20
	gC = 0
	goto M
eL:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 4
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	b6 = qG
	goto eM
eN:
	qI = m.G0
	gu = qI - 16
	m.G0 = gu
	gv = 0
	a4 = gv
	b7 = base.B2i32(ao == gv)
	a5 = gu
	goto eO
eP:
	gw = qJ
	goto eQ
eR:
	m.StepsLeft = b - 1
	qL = Fn8439(m, ao, a3, a5)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		dT = a4
		dU = b7
		dV = 0
		goto m
	}
	b8 = qL
	goto eS
eT:
	qO = base.B2i32(b8 == 0)
	if b8 == 0 {
		ca = a4
		goto l
	}
	qP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	b9 = base.B2i32(qP != 10)
	dQ = qO
	goto eU
eV:
	if b9 != 0 {
		dS = b9
		goto L
	}
	aB = 0
	goto eW
eX:
	m.StepsLeft = b - 1
	qS = Fn8420(m, ao, a3, 0)
	a = m.M
	b = m.StepsLeft
	gy = 1
	qT = m.G1
	if qT == gy {
		dT = aB
		dU = dQ
		dV = gy
		goto m
	}
	dR = qS
	goto eY
eZ:
	gz = qU
	goto e0
e1:
	m.StepsLeft = b - 1
	qW = Fn8418(m, ao, a3)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		dT = aB
		dU = dR
		dV = 2
		goto m
	}
	gA = qW
	goto e2
e3:
	gB = dS
	goto e4
e5:
	m.G0 = a5 + 16
	gC = ca
	goto M
bA:
	m.G0 = J + 16
	m.StepsLeft = b
	return K
}
func Fn7021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.StepsLeft
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	a := m.M
	var s, cZ, c0, c1, c2, c3, n, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, r, u, t, W, X, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, dj, dk, dl, dm, dn, do, dp, w, dq, dr, aF int32
	var ds, bu, bv, bw, bx, by, Y, aG, b, aH, aI, bz, N, x, dt, O int32
	var bA, d, f, bB, bC, bD, du, bE, dv, k, c, e, Z, dw, bF, bG int32
	var bH, bI, bJ, dx, bK, bL, bM, bN, bO, dy, bP, dz, bQ, bR, dA, bS int32
	var bT, dB, aa, ab, dC, dD, bU, dE, bV, dF, dG, bW, bX, aJ, dH, bY int32
	var bZ, ac, dI, dJ, b0, b1, aK, dK, b2, b3, ad, dL, dM, b4, b5, ae int32
	var dN, dO, b6, aL, b7, dP, b8, b9, aM, dQ, ca, cb, af, aN, dR, cc int32
	var aO, dS, cd, ce, aP, dT, cf, cg, ch, aQ, dU, ci, cj, ck, ag, dV int32
	var cl, cm, cn, dW, dX, ah, P, ai, Q, dY, dZ, co, d0, v, d1, F int32
	var d2, d3, d4, cp, cq, cr, cs, ct, aj, ak, aR, al, cu, d5, d6, cv int32
	var aS, aT, aU, aV, d7, cw, cx, aW, aX, aY, aZ, d8, cy, cz, a0, a1 int32
	var a2, a3, d9, cA, a4, a5, cB, cC, am, ea, a6, an, ao, a7, eb, ec int32
	var ed, y, ee, R, ef, a8, ap, cD, cE, aq, eg, a9, ar, as, ba, eh int32
	var ei, ej, z, ek, S, el, bb, at, cF, cG, au, em, bc, av, aw, bd int32
	var en, eo, ep, A, eq, T, er, be, bf, cH, ax, ay, es, az, aA, et int32
	var eu, ev, B, ew, U, ex, cI, bg, bh, bi, bj, ey, cJ, cK, cL, cM int32
	var cN, cO, ez, cP, cQ, i, g, h, j, eA, V, cR, cS, cT, aB, aC int32
	var aD, aE, eB, cU, C, D, E, eC, cV, q, p, eD, cW, eE, cX, cY int32
	var eF, G, H, I, J, K, L, eG, eH, eI, eJ, eK, eL, o, eM, eN int32
	var eO int32
	s = 0
	cZ = m.G1
	if cZ == 2 {
		goto f
	}
	r = l0
	u = l1
	t = l2
	W = l3
	X = l4
	bk = s
	bl = s
	bm = s
	bn = s
	bo = s
	bp = s
	bq = s
	br = s
	bs = s
	bt = s
g:
	dj = m.G1
	if dj == 2 {
		goto h
	}
	w = s
i:
	dq = m.G1
	if dq == 0 {
		goto j
	}
	Y = bk
	aG = bl
	b = bm
	aH = bn
	aI = bo
	bz = bp
	N = br
	x = bs
k:
	dt = m.G1
	if dt == 0 {
		goto l
	}
	O = bq
m:
	bA = Y
	d = aG
	f = aH
	bB = aI
	bC = bz
	bD = bt
n:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	du = m.G1
	if du == 0 {
		goto o
	}
	k = bA
	c = bB
	e = bC
	Z = bD
p:
	dw = m.G1
	if dw == 0 {
		goto q
	}
	aa = k
	ab = d
r:
	dC = m.G1
	if dC|aa == 0 {
		goto s
	}
	dE = m.G1
	bV = 0
	if base.B2i32(dE == bV)|base.B2i32(w == bV) != 0 {
		goto t
	}
	bW = ab
u:
	bX = aa
	aJ = bW
v:
	dH = m.G1
	if dH == 0 {
		goto w
	}
	bZ = bX
	ac = aJ
x:
	dI = m.G1
	if dI == 0 {
		goto y
	}
	b1 = bZ
	aK = ac
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	b3 = b1
	ad = aK
B:
	dL = m.G1
	if dL == 0 {
		goto C
	}
	b5 = b3
	ae = ad
D:
	dN = m.G1
	if dN == 0 {
		goto E
	}
	aL = b5
	b7 = ae
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
	b9 = aL
	aM = b7
H:
	dQ = m.G1
	if dQ == 0 {
		goto I
	}
	af = b9
	aN = aM
J:
	dR = m.G1
	if dR == 0 {
		goto K
	}
	cc = af
	aO = aN
L:
	dS = m.G1
	if dS == 0 {
		goto M
	}
	ce = cc
	aP = aO
N:
	dT = m.G1
	if dT == 0 {
		goto O
	}
	ch = ce
	aQ = aP
P:
	dU = m.G1
	if dU == 0 {
		goto Q
	}
	ck = ch
	ag = aQ
R:
	dV = m.G1
	if dV == 0 {
		goto S
	}
	ah = ck
	P = ag
	ai = f
	Q = e
T:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(w == 1) != 0 {
		goto U
	}
	v = c
V:
	d1 = m.G1
	if d1 == 0 {
		goto W
	}
	aj = ah
	ak = P
	aR = ai
	al = v
	cu = Q
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
	cv = aj
	aS = ak
	aT = aR
	aU = al
	aV = cu
Z:
	d7 = m.G1
	if d7 == 0 {
		goto aa
	}
	cx = cv
	aW = aS
	aX = aT
	aY = aU
	aZ = aV
ab:
	d8 = m.G1
	if d8 == 0 {
		goto ac
	}
	cz = cx
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
ad:
	d9 = m.G1
	if d9 == 0 {
		goto ae
	}
	a4 = cz
	a5 = a0
	cB = a1
	cC = a2
	am = a3
af:
	ea = m.G1
	if ea == 0 {
		goto ag
	}
	an = a4
	ao = cB
	a7 = cC
ah:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(w == 2) != 0 {
		goto ai
	}
	y = a7
aj:
	ee = m.G1
	if ee == 0 {
		goto ak
	}
	a8 = an
	ap = a5
	cD = ao
	cE = y
	aq = am
al:
	eg = m.G1
	if eg == 0 {
		goto am
	}
	ar = a8
	as = cD
	ba = cE
an:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(w == 3) != 0 {
		goto ao
	}
	z = ba
ap:
	ek = m.G1
	if ek == 0 {
		goto aq
	}
	bb = ar
	at = ap
	cF = as
	cG = z
	au = aq
ar:
	em = m.G1
	if em == 0 {
		goto as
	}
	av = bb
	aw = cF
	bd = cG
at:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(w == 4) != 0 {
		goto au
	}
	A = bd
av:
	eq = m.G1
	if eq == 0 {
		goto aw
	}
	be = av
	bf = at
	cH = aw
	ax = A
	ay = au
ax:
	es = m.G1
	if es == 0 {
		goto ay
	}
	az = be
	aA = cH
az:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(w == 5) != 0 {
		goto aA
	}
	B = ax
aB:
	ew = m.G1
	if ew == 0 {
		goto aC
	}
	cI = az
	bg = bf
	bh = aA
	bi = B
	bj = ay
aD:
	ey = m.G1
	if ey == 0 {
		goto aE
	}
	cK = cI
	cL = bg
	cM = bh
	cN = bi
	cO = bj
aF:
	ez = m.G1
	if ez == 0 {
		goto aG
	}
	cQ = cK
aH:
	i = cQ
	g = cM
	h = cN
	j = cO
a:
	eA = m.G1
	if eA == 0 {
		goto aI
	}
	cS = i
	cT = j
aJ:
	aB = cS
	aC = g
	aD = h
	aE = cT
e:
	eB = m.G1
	if eB == 0 {
		goto aK
	}
	cU = aD
aL:
	C = aB
	D = aC
	E = cU
c:
	eC = m.G1
	if eC != 0 {
		goto aM
	}
	cV = D
aN:
	q = cV
	p = E
b:
	eD = m.G1
	if eD == 0 {
		goto aO
	}
	cW = p
aP:
	eE = m.G1
	if eE != 0 {
		goto aQ
	}
	cX = -13
aR:
	cY = cX
aS:
	eF = m.G1
	if eF == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 60
	c3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	da = *(*int32)(unsafe.Add(a, uint32(n)+28))
	db = *(*int32)(unsafe.Add(a, uint32(n)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+40))
	de = *(*int32)(unsafe.Add(a, uint32(n)+44))
	df = *(*int32)(unsafe.Add(a, uint32(n)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+56))
	di = *(*int32)(unsafe.Add(a, uint32(n)+4))
	r = c4
	u = di
	t = c5
	W = c6
	X = c7
	bk = c8
	bl = c9
	bm = da
	bn = db
	bo = dc
	bp = dd
	bq = de
	br = df
	bs = dg
	bt = dh
	goto g
d:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = L
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = Z
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 60
	m.StepsLeft = l
	return 0
h:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	w = dp
	goto i
j:
	dr = m.G0
	aF = dr - 16
	m.G0 = aF
	ds = *(*int32)(unsafe.Add(a, uint32(r+60)))
	bu = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bx
	by = bw + bu
	Y = base.B2i32(uint32(bv) < uint32(by))
	aG = bv
	b = aF
	aH = bx
	aI = bw
	bz = bu
	N = ds
	x = by
	goto k
l:
	if Y != 0 {
		O = t + 1
		goto m
	}
	aB = Y
	aC = aH
	aD = aI
	aE = aG
	goto e
o:
	bE = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = -1
	c = 0
	e = bE
	Z = dv
	goto p
q:
	switch Z {
	case 0, 1, 22, 23, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 59, 60, 63:
		i = k
		g = f
		h = c
		j = e
		goto a
	case 2:
		goto aU
	case 3:
		goto aV
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	case 8:
		goto a0
	case 9:
		goto a1
	case 10:
		goto a2
	case 11:
		goto a3
	case 12:
		goto a4
	case 13:
		goto a5
	case 14:
	case 15:
		bZ = k
		ac = d
		goto x
	case 16, 19:
		b1 = k
		aK = d
		goto z
	case 17, 20:
		b3 = k
		ad = d
		goto B
	case 18, 21:
		b5 = k
		ae = d
		goto D
	case 24, 25:
		aL = k
		b7 = d
		goto F
	case 26, 27:
		b9 = k
		aM = d
		goto H
	case 46, 47, 48, 49, 50, 51, 52, 70, 71, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95:
		q = k
		p = c
		goto b
	case 53, 54, 55, 56, 57, 58:
		af = k
		aN = d
		goto J
	case 61:
		cc = k
		aO = d
		goto L
	case 62:
		ce = k
		aP = d
		goto N
	case 64, 65:
		ch = k
		aQ = d
		goto P
	case 66, 67:
		ck = k
		ag = d
		goto R
	case 68, 69:
		aj = k
		ak = d
		aR = f
		al = c
		cu = e
		goto X
	case 72:
		cv = k
		aS = d
		aT = f
		aU = c
		aV = e
		goto Z
	case 73, 75:
		cx = k
		aW = d
		aX = f
		aY = c
		aZ = e
		goto ab
	case 74:
		cz = k
		a0 = d
		a1 = f
		a2 = c
		a3 = e
		goto ad
	case 76:
		a4 = k
		a5 = d
		cB = f
		cC = c
		am = e
		goto af
	case 77, 79, 81, 84:
		aB = k
		aC = f
		aD = c
		aE = e
		goto e
	case 78:
		a8 = k
		ap = d
		cD = f
		cE = c
		aq = e
		goto al
	case 80:
		be = k
		bf = d
		cH = f
		ax = c
		ay = e
		goto ax
	case 82:
		cI = k
		bg = d
		bh = f
		bi = c
		bj = e
		goto aD
	case 83:
		bb = k
		at = d
		cF = f
		cG = c
		au = e
		goto ar
	case 96, 97:
		cK = k
		cL = d
		cM = f
		cN = c
		cO = e
		goto aF
	default:
		cW = c
		goto aP
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N+8)))
	dB = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aa = base.B2i32(bT != dB)
	ab = bT
	goto r
a5:
	bR = *(*int32)(unsafe.Add(a, uint32(d+1)))
	dA = *(*int32)(unsafe.Add(a, uint32(d+5)))
	bS = d + bR*dA + 9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	i = bS
	g = f
	h = c
	j = bR
	goto a
a4:
	dz = *(*int32)(unsafe.Add(a, uint32(d+1)))
	bQ = d + dz*3 + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	i = bQ
	g = f
	h = c
	j = e
	goto a
a3:
	bO = 1
	dy = *(*int32)(unsafe.Add(a, uint32(d+bO)))
	bP = d + dy<<(uint(bO)%32) + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	i = bP
	g = f
	h = c
	j = e
	goto a
a2:
	bN = d + 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	i = bN
	g = f
	h = c
	j = e
	goto a
a1:
	bM = d + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	i = bM
	g = f
	h = c
	j = e
	goto a
a0:
	bL = d + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	i = bL
	g = f
	h = c
	j = e
	goto a
aZ:
	dx = *(*int32)(unsafe.Add(a, uint32(d+1)))
	bK = d + dx + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	i = bK
	g = f
	h = c
	j = e
	goto a
aY:
	bJ = d + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	i = bJ
	g = f
	h = c
	j = e
	goto a
aX:
	bI = d + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	i = bI
	g = f
	h = c
	j = e
	goto a
aW:
	bH = d + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	i = bH
	g = f
	h = c
	j = e
	goto a
aV:
	bG = d + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	i = bG
	g = f
	h = c
	j = e
	goto a
aU:
	bF = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	i = bF
	g = f
	h = c
	j = e
	goto a
s:
	dD = base.B2i32(uint32(e) < uint32(x))
	if uint32(e) < uint32(x) {
		goto a6
	}
	bU = 0
a7:
	bX = dD
	aJ = bU
	goto v
a6:
	bU = ab
	goto a7
t:
	m.StepsLeft = l - 1
	dF = Fn6993(m, e, x, N)
	a = m.M
	l = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		G = aa
		H = ab
		I = f
		J = c
		K = e
		L = 0
		goto d
	}
	bW = dF
	goto u
w:
	bY = aJ + e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	i = bY
	g = f
	h = c
	j = e
	goto a
y:
	dJ = *(*int32)(unsafe.Add(a, uint32(ac+1)))
	b0 = ac + dJ + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	i = b0
	g = f
	h = c
	j = e
	goto a
A:
	b2 = aK + 33
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2
	i = b2
	g = f
	h = c
	j = e
	goto a
C:
	dM = *(*int32)(unsafe.Add(a, uint32(ad+1)))
	b4 = ad + dM + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b4
	i = b4
	g = f
	h = c
	j = e
	goto a
E:
	dO = *(*int32)(unsafe.Add(a, uint32(ae+33)))
	b6 = ae + dO + 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	i = b6
	g = f
	h = c
	j = e
	goto a
G:
	b8 = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	i = aL
	g = b8
	h = c
	j = e
	goto a
I:
	ca = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	cb = aM + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	i = cb
	g = ca
	h = c
	j = e
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 3
	if t == 0 {
		i = af
		g = f
		h = c
		j = e
		goto a
	}
	q = af
	p = c
	goto b
M:
	cd = aO + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	i = cd
	g = f
	h = c
	j = e
	goto a
O:
	cf = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	cg = aP + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg
	i = cg
	g = cf
	h = c
	j = e
	goto a
Q:
	ci = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = aQ + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	i = cj
	g = ci
	h = c
	j = e
	goto a
S:
	cl = -1
	if u != cl {
		q = cl
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 7
	cm = int32(*(*int16)(unsafe.Add(a, uint32(ag+1))))
	cn = cm << 3
	dW = *(*int32)(unsafe.Add(a, uint32(r+56)))
	dX = *(*int32)(unsafe.Add(a, uint32(cn+dW)))
	if dX == 0 {
		goto a8
	}
a9:
	ah = b + 8
	P = cm
	ai = b + 12
	Q = cn
	goto T
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + 1
	goto a9
U:
	m.StepsLeft = l - 1
	dZ = Fn7021(m, r, P, t, ai, ah)
	a = m.M
	l = m.StepsLeft
	co = 1
	d0 = m.G1
	if d0 == co {
		G = ah
		H = P
		I = ai
		J = c
		K = Q
		L = co
		goto d
	}
	v = dZ
	goto V
W:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d2 = base.B2i32(v < 0)
	if v < 0 {
		C = d2
		D = F
		E = v
		goto c
	}
	d3 = base.B2i32(F < 0)
	if F < 0 {
		C = d3
		D = F
		E = v
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(r+56)))
	cp = d4 + P<<3
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	cs = base.B2i32(cr <= cq)
	if cr <= cq {
		i = cs
		g = F
		h = v
		j = Q
		goto a
	}
	ct = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	i = cs
	g = ct
	h = v
	j = Q
	goto a
Y:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(ak+1))))
	if d6 != u&65535 {
		q = aj
		p = al
		goto b
	}
	aB = aj
	aC = aR
	aD = al
	aE = ak + 3
	goto e
aa:
	cw = aS + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cw
	i = cw
	g = aT
	h = aU
	j = aV
	goto a
ac:
	cy = aW + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	i = cy
	g = aX
	h = aY
	j = aZ
	goto a
ae:
	cA = a0 + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	i = cA
	g = a1
	h = a2
	j = a3
	goto a
ag:
	a6 = 0
	if t < a6 {
		q = a4
		p = a6
		goto b
	}
	an = b + 8
	ao = b + 12
	a7 = a6
	goto ah
ai:
	m.StepsLeft = l - 1
	ec = Fn7021(m, r, u, O, ao, an)
	a = m.M
	l = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		G = an
		H = a5
		I = ao
		J = a7
		K = am
		L = 2
		goto d
	}
	y = ec
	goto aj
ak:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ef = base.B2i32(y < 0)
	if y < 0 {
		C = ef
		D = R
		E = y
		goto c
	}
	if 0 <= R {
		i = R
		g = R
		h = y
		j = am
		goto a
	}
	q = R
	p = y
	goto b
am:
	a9 = 0
	if t < a9 {
		q = a8
		p = a9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 5
	ar = b + 8
	as = b + 12
	ba = a9
	goto an
ao:
	m.StepsLeft = l - 1
	ei = Fn7021(m, r, u, O, as, ar)
	a = m.M
	l = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		G = ar
		H = ap
		I = as
		J = ba
		K = aq
		L = 3
		goto d
	}
	z = ei
	goto ap
aq:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	el = base.B2i32(z < 0)
	if z < 0 {
		C = el
		D = S
		E = z
		goto c
	}
	if 0 <= S {
		i = S
		g = S
		h = z
		j = aq
		goto a
	}
	q = S
	p = z
	goto b
as:
	bc = 0
	if t < bc {
		q = bb
		p = bc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 9
	av = b + 8
	aw = b + 12
	bd = bc
	goto at
au:
	m.StepsLeft = l - 1
	eo = Fn7021(m, r, u, O, aw, av)
	a = m.M
	l = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		G = av
		H = at
		I = aw
		J = bd
		K = au
		L = 4
		goto d
	}
	A = eo
	goto av
aw:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	er = base.B2i32(A < 0)
	if A < 0 {
		C = er
		D = T
		E = A
		goto c
	}
	if 0 <= T {
		i = T
		g = T
		h = A
		j = au
		goto a
	}
	q = T
	p = A
	goto b
ay:
	if t != 0 {
		q = be
		p = ax
		goto b
	}
	az = b + 8
	aA = b + 12
	goto az
aA:
	m.StepsLeft = l - 1
	eu = Fn7021(m, r, u, -1, aA, az)
	a = m.M
	l = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		G = az
		H = bf
		I = aA
		J = ax
		K = ay
		L = 5
		goto d
	}
	B = eu
	goto aB
aC:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ex = base.B2i32(B < 0)
	if B < 0 {
		C = ex
		D = U
		E = B
		goto c
	}
	if 0 <= U {
		i = U
		g = U
		h = B
		j = ay
		goto a
	}
	q = U
	p = B
	goto b
aE:
	cJ = bg + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	i = cJ
	g = bh
	h = bi
	j = bj
	goto a
aG:
	cP = cL + 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cP
	cQ = cP
	goto aH
aI:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cR = base.B2i32(uint32(V) < uint32(x))
	if uint32(V) < uint32(x) {
		bA = cR
		d = V
		f = g
		bB = h
		bC = V
		bD = Z
		goto n
	}
	cS = cR
	cT = V
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(W))) = aE
	cU = 0
	goto aL
aM:
	cV = C
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	cY = p
	goto aS
aQ:
	cX = cW
	goto aR
aT:
	m.G0 = b + 16
	m.StepsLeft = l
	return cY
}
func Fn7062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dr, ds, dt, du, dv, d, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, as, c, at, f int32
	var bN, aH, bO, bP, bj, bk, bQ, bl, bm, F, bn, bR, bo, Q, af, G int32
	var H, dR, dS, dT, dU, dV, dW, dX, i, dY, dZ, bS, d0, bT, bU, bV int32
	var bW, bX, aI, aJ, bp, h, aK, d1, d2, aL, au, d3, bY, d4, d5, aM int32
	var d6, bZ, d7, b0, b1, C, b2, b3, d8, T, ag, b4, I, J, bq, K int32
	var b5, br, U, d9, ea, bs, eb, ec, ed, aN, ee, ef, b6, eg, b7, eh int32
	var ei, b8, V, av, ej, ek, aO, el, b9, em, en, eo, ca, aw, ep, eq int32
	var aP, er, es, et, bt, eu, cb, cc, ev, bu, cd, aQ, ce, cf, cg, ch int32
	var ci, D, cj, ck, aR, ew, cl, cm, cn, co, ex, ey, cp, cq, ez, cr int32
	var ax, aS, R, aT, Y, j, E, eA, eB, eC, aU, eD, eE, eF, cs, eG int32
	var eH, ct, ay, cu, az, eI, eJ, aV, eK, cv, eL, eM, eN, cw, aA, eO int32
	var aW, eP, cx, bv, aX, bw, Z, bx, L, eQ, cy, cz, aB, cA, cB, W int32
	var aa, ah, ai, aj, cC, by, S, X, bz, eR, eS, bA, eT, eU, eV, aY int32
	var eW, eX, eY, cD, eZ, e0, cE, ab, aC, e1, e2, aZ, e3, cF, e4, e5 int32
	var e6, cG, a0, e7, e8, a1, e9, fa, fb, bB, fc, cH, cI, cJ, bC, cK int32
	var a2, cL, cM, cN, cO, a3, cP, fd, fe, cQ, a4, cR, ac, aD, a5, a6 int32
	var a7, a8, a9, ba, ff, cS, bD, bb, cT, bc, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, fg, fh, c3, c4, c5, bE, bF, N, O, ad, bG, ak, al int32
	var am, an, ae, ao, ap, fi, c6, fj, c7, bH, bd, aE, fk, fl, fm, be int32
	var fn, fo, fp, c8, fq, fr, c9, aq, aF, fs, ft, fu, da, db, fv, fw int32
	var fx, dc, bI, fy, dd, fz, bJ, bK, P, fA, fB, de, df, fC, bf, bg int32
	var bh, fD, fE, fF, bi, fG, fH, fI, dg, fJ, fK, dh, bL, bM, aG, fL int32
	var fM, fN, di, dj, fO, fP, fQ, dk, dl, fR, dm, dn, do, fS, dp, ar int32
	var fT, fU, dq, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, fV, fW, fX, fY, fZ, f0, e, f1, f2, f3 int32
	g = 0
	dr = m.G1
	if dr == 2 {
		goto e
	}
	as = l0
	c = l1
	at = l2
	f = l3
	bN = g
	aH = g
	bO = g
	bP = g
	bj = g
	bk = g
	bQ = g
	bl = g
	bm = g
	F = g
	bn = g
	bR = g
	bo = g
	Q = g
	af = g
	G = g
	H = g
f:
	dR = m.G1
	if dR == 2 {
		goto g
	}
	i = g
h:
	dY = m.G1
	if dY == 0 {
		goto i
	}
	aI = bN
	aJ = bO
	bp = bP
	h = bQ
	aK = bR
j:
	d1 = m.G1
	if d1 == 0 {
		goto k
	}
	aL = aI
	au = bp
l:
	d3 = m.G1
	bY = 0
	if base.B2i32(d3 == bY)|base.B2i32(i == bY) != 0 {
		goto m
	}
	aM = aH
n:
	d6 = m.G1
	if d6 == 0 {
		goto o
	}
	b0 = aL
	b1 = au
p:
	C = b0
	b2 = aM
	b3 = b1
q:
	d8 = m.G1
	if d8 == 0 {
		goto r
	}
	T = bk
	ag = bl
	b4 = bm
	I = bn
	J = bo
s:
	bq = b2
	K = aJ
	b5 = b3
	br = bj
	U = b4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto u
	}
	bs = b5
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	aN = bs
x:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	b7 = aN
z:
	eh = m.G1
	if eh != 0 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	b8 = ei
B:
	V = b7
	av = b8
C:
	ej = m.G1
	if ej == 0 {
		goto D
	}
	aO = br
E:
	el = m.G1
	if aO != 0 {
		goto F
	}
	b9 = 1
G:
	if b9 != 0 {
		goto H
	}
	aw = av
I:
	ep = m.G1
	if ep == 0 {
		goto J
	}
	aP = aO
K:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	bt = aP
M:
	eu = m.G1
	if eu == 0 {
		goto N
	}
	D = K
	cj = V
	ck = bt
	aR = U
O:
	ew = m.G1
	if ew == 0 {
		goto P
	}
	ax = C
	aS = aw
	R = cj
	aT = ck
	Y = ag
	j = aR
	E = af
Q:
	eA = m.G1
	if eA == 0 {
		goto R
	}
	aU = aT
S:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	cs = T
U:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	ct = aS
W:
	ay = ct
	cu = aU
	az = cs
X:
	eI = m.G1
	if eI == 0 {
		goto Y
	}
	aV = cu
Z:
	eK = m.G1
	if aV != 0 {
		goto aa
	}
	cv = 1
ab:
	if cv != 0 {
		goto ac
	}
	aA = ay
ad:
	eO = m.G1
	if eO != 0 {
		goto ae
	}
	aW = base.B2i32(az != 44)
af:
	eP = m.G1
	if eP == 0 {
		goto ag
	}
	aX = ax
	bw = D
	Z = aW
	bx = az
	L = Q
ah:
	eQ = m.G1
	if eQ == 0 {
		goto ai
	}
	cA = aX
	cB = bx
	W = Y
	aa = I
	ah = J
	ai = G
	aj = H
aj:
	cC = cA
	by = aA
	S = bw
	X = cB
	bz = F
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = m.G1
	if eR == 0 {
		goto al
	}
	bA = cC
am:
	eT = m.G1
	if eT == 0 {
		goto an
	}
	aY = bA
ao:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(i == 6) != 0 {
		goto ap
	}
	cD = by
aq:
	eZ = m.G1
	if eZ != 0 {
		goto ar
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	cE = e0
as:
	ab = cD
	aC = cE
at:
	e1 = m.G1
	if e1 == 0 {
		goto au
	}
	aZ = bz
av:
	e3 = m.G1
	if aZ != 0 {
		goto aw
	}
	cF = 1
ax:
	if cF != 0 {
		goto ay
	}
	a0 = aC
az:
	e7 = m.G1
	if e7 == 0 {
		goto aA
	}
	a1 = aZ
aB:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 8) != 0 {
		goto aC
	}
	bB = a1
aD:
	fc = m.G1
	if bB != 0 {
		goto aE
	}
	cH = 1
aF:
	if cH == 0 {
		goto aG
	}
	cM = a0
	cN = ab
	cO = S
	a3 = X
	cP = bB
aH:
	fd = m.G1
	if fd == 0 {
		goto aI
	}
	cQ = cM
aJ:
	a4 = cQ
	cR = cN
	ac = cO
	aD = a3
	a5 = W
	a6 = cP
	a7 = aa
	a8 = ah
	a9 = ai
	ba = aj
aK:
	ff = m.G1
	if ff == 0 {
		goto aL
	}
	bb = a4
	cT = cR
	bc = ac
	cU = Z
	cV = aD
	cW = a5
	cX = a6
	cY = a7
	cZ = a8
	c0 = L
	c1 = a9
	c2 = ba
aM:
	fg = m.G1
	if fg == 0 {
		goto aN
	}
	c3 = bb
	c4 = R
	c5 = cU
aO:
	bE = c3
	bF = cT
	N = bc
	O = c4
	ad = c5
	bG = cV
	ak = cW
	al = cX
	am = cY
	an = cZ
	ae = c0
	ao = c1
	ap = c2
d:
	fi = m.G1
	if fi == 0 {
		goto aP
	}
	bH = bE
	bd = bF
	aE = bG
aQ:
	fk = m.G1
	if fk == 0 {
		goto aR
	}
	be = bH
aS:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(i == 9) != 0 {
		goto aT
	}
	c8 = be
aU:
	fq = m.G1
	if fq == 0 {
		goto aV
	}
	c9 = bd
aW:
	aq = c8
	aF = c9
aX:
	fs = m.G1
	ft = m.G1
	if ft != 0 {
		goto aY
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	da = base.B2i32(fu == aF)
aZ:
	if da != 0 {
		goto a0
	}
	db = 1
a1:
	if db != 0 {
		goto a2
	}
	bI = aF
a3:
	fy = m.G1
	if fy == 0 {
		goto a4
	}
	bJ = f
	bK = bI
	P = N
a5:
	fA = m.G1
	if fA == 0 {
		goto a6
	}
	bf = bJ
	bg = bK
	bh = aE
a7:
	fD = m.G1
	if fD == 0 {
		goto a8
	}
	bi = bf
a9:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(i == 11) != 0 {
		goto ba
	}
	dg = aq
bb:
	fJ = m.G1
	if fJ == 0 {
		goto bc
	}
	dh = bg
bd:
	bL = bi
	bM = dg
	aG = dh
be:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto bf
	}
	fN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	di = base.B2i32(aG == fN)
bg:
	if di != 0 {
		goto bh
	}
	dj = 1
bi:
	if dj != 0 {
		goto bj
	}
	dl = aG
bk:
	fR = m.G1
	if fR != 0 {
		goto bl
	}
	dm = dl + P
bm:
	dn = bM
	do = dm
bn:
	fS = m.G1
	if fS == 0 {
		goto bo
	}
	dp = O
bp:
	ar = dp
c:
	fT = m.G1
	if fT == 0 {
		goto bq
	}
b:
	fU = m.G1
	if fU == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 84
	dv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+80))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = dw
	c = dQ
	at = dx
	f = dy
	bN = dz
	aH = dA
	bO = dB
	bP = dC
	bj = dD
	bk = dE
	bQ = dF
	bl = dG
	bm = dH
	F = dI
	bn = dJ
	bR = dK
	bo = dL
	Q = dM
	af = dN
	G = dO
	H = dP
	goto f
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = B
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = A
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 84
	m.StepsLeft = b
	return 0
g:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	i = dX
	goto h
i:
	dZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bS = 8
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+bS)))
	bT = d0 & bS
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	if !(uint32(c) <= uint32(bU)) {
		bW = f + 8
		bX = *(*int32)(unsafe.Add(a, uint32(bW)))
		aI = bX
		aJ = bU
		bp = bW
		h = bX
		aK = bT
		goto j
	}
	if bT != 0 {
		goto bs
	}
	bV = -100
bt:
	m.StepsLeft = b
	return bV
bs:
	bV = 1
	goto bt
k:
	if aK != 0 {
		C = aI
		b2 = aH
		b3 = bp
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	aL = d2
	au = -100
	goto l
m:
	m.StepsLeft = b - 1
	d4 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, c, h)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = f
		l = aL
		n = aH
		o = aJ
		p = au
		q = bj
		r = bk
		s = bl
		t = bm
		u = F
		v = bn
		w = bo
		x = Q
		y = af
		z = G
		A = H
		B = 0
		goto a
	}
	aM = d4
	goto n
o:
	if uint32(aM-40) < 2 {
		ar = au
		goto c
	}
	if aM == 124 {
		ar = au
		goto c
	}
	bZ = f + 8
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = d7
	b1 = bZ
	goto p
r:
	T = C + 8
	ag = C + 12
	b4 = 0
	I = C + 48
	J = C + 20
	goto s
u:
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	bs = base.B2i32(ea != 1)
	goto v
w:
	if bs != 0 {
		ed = *(*int32)(unsafe.Add(a, uint32(J)))
		aN = ed
		goto x
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	V = ec
	av = 1
	goto C
y:
	m.StepsLeft = b - 1
	ef = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, K, c, C)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eg = m.G1
	if eg == b6 {
		k = f
		l = C
		n = bq
		o = K
		p = aN
		q = br
		r = T
		s = ag
		t = U
		u = F
		v = I
		w = J
		x = Q
		y = af
		z = G
		A = H
		B = b6
		goto a
	}
	b7 = ef
	goto z
A:
	b8 = bq
	goto B
D:
	ek = *(*int32)(unsafe.Add(a, uint32(ag)))
	aO = base.B2i32(av == ek)
	goto E
F:
	b9 = el
	goto G
H:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 2) != 0 {
		goto bu
	}
	ca = av
bv:
	aw = ca
	goto I
bu:
	m.StepsLeft = b - 1
	en = Fn6993(m, K, c, C)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		k = f
		l = C
		n = av
		o = K
		p = V
		q = aO
		r = T
		s = ag
		t = U
		u = F
		v = I
		w = J
		x = Q
		y = af
		z = G
		A = H
		B = 2
		goto a
	}
	ca = en
	goto bv
J:
	eq = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = eq
	goto K
L:
	m.StepsLeft = b - 1
	es = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, V, 4, C)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		k = f
		l = C
		n = aw
		o = K
		p = V
		q = aP
		r = T
		s = ag
		t = U
		u = F
		v = I
		w = J
		x = Q
		y = af
		z = G
		A = H
		B = 3
		goto a
	}
	bt = es
	goto M
N:
	cb = 0
	cc = base.B2i32(bt == cb)
	if cc == cb {
		goto bw
	}
	cf = K
	cg = V
	ch = cc
	ci = U
bx:
	D = cf
	cj = cg
	ck = ch
	aR = ci
	goto O
bw:
	ev = base.I32_div_u_s(-2147483601-V, int32(10))
	bu = base.B2i32(uint32(U) <= uint32(ev))
	if bu == 0 {
		goto by
	}
	cd = U*10 + V - 48
	aQ = aw + K
	ce = base.B2i32(uint32(aQ) < uint32(c))
	if uint32(aQ) < uint32(c) {
		bq = aw
		K = aQ
		b5 = ce
		br = bu
		U = cd
		goto t
	}
	cf = aQ
	cg = ce
	ch = bu
	ci = cd
	goto bx
by:
	m.StepsLeft = b
	return -201
P:
	cl = -201
	if 100000 < uint32(aR) {
		ar = cl
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	cn = base.B2i32(D != cm)
	if cn == 0 {
		goto bz
	}
	cp = aR
bA:
	if uint32(c) <= uint32(D) {
		goto b
	}
	cq = h + 8
	ez = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = 1
	ax = cm
	aS = cr
	R = cl
	aT = base.B2i32(ez != cr)
	Y = cq
	j = cp
	E = cn
	goto Q
bz:
	co = 0
	ex = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+8))))
	if ey&16 == co {
		goto b
	}
	cp = co
	goto bA
R:
	if aT != 0 {
		eC = *(*int32)(unsafe.Add(a, uint32(h+20)))
		aU = eC
		goto S
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ay = aS
	cu = aT
	az = eB
	goto X
T:
	m.StepsLeft = b - 1
	eE = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, D, c, h)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		k = f
		l = ax
		n = aS
		o = D
		p = R
		q = aU
		r = T
		s = Y
		t = j
		u = F
		v = I
		w = J
		x = Q
		y = E
		z = G
		A = H
		B = 4
		goto a
	}
	cs = eE
	goto U
V:
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	ct = eH
	goto W
Y:
	eJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aV = base.B2i32(ay == eJ)
	goto Z
aa:
	cv = eK
	goto ab
ac:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(i == 5) != 0 {
		goto bB
	}
	cw = ay
bC:
	aA = cw
	goto ad
bB:
	m.StepsLeft = b - 1
	eM = Fn6993(m, D, c, h)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		k = f
		l = ax
		n = ay
		o = D
		p = R
		q = aV
		r = az
		s = Y
		t = j
		u = F
		v = I
		w = J
		x = Q
		y = E
		z = G
		A = H
		B = 5
		goto a
	}
	cw = eM
	goto bC
ae:
	aW = aV
	goto af
ag:
	if aW != 0 {
		bb = ax
		cT = aA
		bc = D
		cU = aW
		cV = az
		cW = Y
		cX = F
		cY = I
		cZ = J
		c0 = Q
		c1 = G
		c2 = H
		goto aM
	}
	cx = 0
	bv = aA + D
	aX = base.B2i32(uint32(c) <= uint32(bv))
	bw = bv
	Z = cx
	bx = cx
	L = bv
	goto ah
ai:
	if aX != 0 {
		a4 = aX
		cR = aA
		ac = bw
		aD = bx
		a5 = Y
		a6 = F
		a7 = I
		a8 = J
		a9 = G
		ba = H
		goto aK
	}
	cy = 8
	cz = f + cy
	aB = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = cz
	cB = 0
	W = aB
	aa = aB + cy
	ah = aB + 12
	ai = aB + 48
	aj = aB + 20
	goto aj
al:
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	bA = base.B2i32(eS != 1)
	goto am
an:
	if bA != 0 {
		eV = *(*int32)(unsafe.Add(a, uint32(aj)))
		aY = eV
		goto ao
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ab = eU
	aC = 1
	goto at
ap:
	m.StepsLeft = b - 1
	eX = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, S, c, W)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = f
		l = aY
		n = by
		o = S
		p = R
		q = Z
		r = X
		s = W
		t = j
		u = bz
		v = aa
		w = ah
		x = L
		y = E
		z = ai
		A = aj
		B = 6
		goto a
	}
	cD = eX
	goto aq
ar:
	cE = aY
	goto as
au:
	e2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aZ = base.B2i32(e2 == aC)
	goto av
aw:
	cF = e3
	goto ax
ay:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(i == 7) != 0 {
		goto bD
	}
	cG = aC
bE:
	a0 = cG
	goto az
bD:
	m.StepsLeft = b - 1
	e5 = Fn6993(m, S, c, W)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = f
		l = aC
		n = ab
		o = S
		p = R
		q = Z
		r = X
		s = W
		t = j
		u = aZ
		v = aa
		w = ah
		x = L
		y = E
		z = ai
		A = aj
		B = 7
		goto a
	}
	cG = e5
	goto bE
aA:
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a1 = e8
	goto aB
aC:
	m.StepsLeft = b - 1
	fa = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, ab, 4, W)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		k = f
		l = a0
		n = ab
		o = S
		p = R
		q = Z
		r = X
		s = W
		t = j
		u = a1
		v = aa
		w = ah
		x = L
		y = E
		z = ai
		A = aj
		B = 8
		goto a
	}
	bB = fa
	goto aD
aE:
	cH = fc
	goto aF
aG:
	cI = base.I32_div_u_s(-2147483601-ab, int32(10))
	cJ = base.B2i32(uint32(cI) < uint32(X))
	if uint32(cI) < uint32(X) {
		ar = R
		goto c
	}
	bC = X*10 + ab
	cK = bC - 48
	a2 = a0 + S
	cL = base.B2i32(uint32(a2) < uint32(c))
	if uint32(a2) < uint32(c) {
		cC = cL
		by = bC
		S = a2
		X = cK
		bz = cJ
		goto ak
	}
	cM = cL
	cN = bC
	cO = a2
	a3 = cK
	cP = cJ
	goto aH
aI:
	fe = base.B2i32(100000 < uint32(a3))
	if 100000 < uint32(a3) {
		ar = R
		goto c
	}
	cQ = fe
	goto aJ
aL:
	cS = base.B2i32(ac != L)
	if ac != L {
		goto bF
	}
	bD = -1
bG:
	if E != 0 {
		bE = a4
		bF = cS
		N = ac
		O = bD
		ad = Z
		bG = aD
		ak = a5
		al = a6
		am = a7
		an = a8
		ae = L
		ao = a9
		ap = ba
		goto d
	}
	if ac != L {
		bE = a4
		bF = cS
		N = ac
		O = bD
		ad = Z
		bG = aD
		ak = a5
		al = a6
		am = a7
		an = a8
		ae = L
		ao = a9
		ap = ba
		goto d
	}
	goto b
bF:
	bD = aD
	goto bG
aN:
	fh = base.B2i32(bb == bc)
	if bb == bc {
		goto b
	}
	c3 = fh
	c4 = j
	c5 = 2
	goto aO
aP:
	if uint32(c) <= uint32(N) {
		goto b
	}
	c6 = h + 8
	fj = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = 1
	bH = base.B2i32(fj != c7)
	bd = c7
	aE = c6
	goto aQ
aR:
	if bH != 0 {
		fm = *(*int32)(unsafe.Add(a, uint32(h+20)))
		be = fm
		goto aS
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aq = fl
	aF = bd
	goto aX
aT:
	m.StepsLeft = b - 1
	fo = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, N, c, h)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		k = f
		l = be
		n = bd
		o = N
		p = O
		q = ad
		r = aE
		s = ak
		t = j
		u = al
		v = am
		w = an
		x = ae
		y = E
		z = ao
		A = ap
		B = 9
		goto a
	}
	c8 = fo
	goto aU
aV:
	fr = *(*int32)(unsafe.Add(a, uint32(aE)))
	c9 = fr
	goto aW
aY:
	da = ae
	goto aZ
a0:
	db = fs
	goto a1
a2:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 10) != 0 {
		goto bH
	}
	dc = aF
bI:
	bI = dc
	goto a3
bH:
	m.StepsLeft = b - 1
	fw = Fn6993(m, N, c, h)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		k = f
		l = aq
		n = aF
		o = N
		p = O
		q = ad
		r = aE
		s = ak
		t = j
		u = al
		v = am
		w = an
		x = ae
		y = E
		z = ao
		A = ap
		B = 10
		goto a
	}
	dc = fw
	goto bI
a4:
	dd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+1)))
	bJ = base.B2i32(fz&2 == 0)
	bK = dd
	P = bI + N
	goto a5
a6:
	if bJ != 0 {
		dn = aq
		do = P
		goto bn
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bK+16)))
	if aq != fB {
		goto b
	}
	if uint32(c) <= uint32(P) {
		goto b
	}
	de = 1
	df = h + 8
	fC = *(*int32)(unsafe.Add(a, uint32(df)))
	bf = base.B2i32(fC != de)
	bg = de
	bh = df
	goto a7
a8:
	if bf != 0 {
		fF = *(*int32)(unsafe.Add(a, uint32(h+20)))
		bi = fF
		goto a9
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bL = bf
	bM = fE
	aG = bg
	goto be
ba:
	m.StepsLeft = b - 1
	fH = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, P, c, h)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		k = bi
		l = aq
		n = bg
		o = P
		p = O
		q = ad
		r = bh
		s = ak
		t = j
		u = al
		v = am
		w = an
		x = ae
		y = E
		z = ao
		A = ap
		B = 11
		goto a
	}
	dg = fH
	goto bb
bc:
	fK = *(*int32)(unsafe.Add(a, uint32(bh)))
	dh = fK
	goto bd
bf:
	di = bL
	goto bg
bh:
	dj = fL
	goto bi
bj:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(i == 12) != 0 {
		goto bJ
	}
	dk = aG
bK:
	dl = dk
	goto bk
bJ:
	m.StepsLeft = b - 1
	fP = Fn6993(m, P, c, h)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		k = bL
		l = bM
		n = aG
		o = P
		p = O
		q = ad
		r = bh
		s = ak
		t = j
		u = al
		v = am
		w = an
		x = ae
		y = E
		z = ao
		A = ap
		B = 12
		goto a
	}
	dk = fP
	goto bK
bl:
	dm = P
	goto bm
bo:
	if dn != 125 {
		goto b
	}
	if O == -1 {
		goto bL
	}
	if !(j <= O) {
		m.StepsLeft = b
		return -202
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(at+20))) = O
	*(*int32)(unsafe.Add(a, uint32(at+16))) = j
	*(*int32)(unsafe.Add(a, uint32(at))) = 11
	*(*int32)(unsafe.Add(a, uint32(as))) = do
	dp = ad
	goto bp
bq:
	m.StepsLeft = b
	return ar
br:
	if aK != 0 {
		goto bM
	}
	dq = -123
bN:
	m.StepsLeft = b
	return dq
bM:
	dq = 1
	goto bN
}
func Fn7909(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, eL, eM, eN, eO, eP, g, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, i, n, cz, cA, cB, cC, cD, ad int32
	var U, cE, cF, V, W, X, Y, Z, aa, e7, e8, e9, fa, fb, fc, fd int32
	var r, fe, ff, a8, cG, fg, aw, fh, fi, cH, fj, ax, s, b, c, e int32
	var k, l, fk, fl, fm, ay, fn, a9, ba, cI, cJ, cK, cL, az, fo, cM int32
	var bb, fp, cN, bc, ap, fq, fr, fs, bd, cO, ft, fu, be, fv, cP, bf int32
	var fw, cQ, cR, fx, fy, bg, fz, cS, bh, fA, fB, fC, aq, cT, bi, aA int32
	var fD, aB, fE, fF, fG, fH, fI, aC, fJ, fK, fL, fM, aD, cU, cV, bj int32
	var fN, fO, fP, fQ, fR, fS, fT, bk, fU, fV, cW, fW, aE, ar, fX, cX int32
	var bl, fY, fZ, aF, f0, bm, f1, f2, aG, f3, bn, f4, f5, cY, cZ, f6 int32
	var c0, c1, c2, f7, f8, f9, ga, gb, gc, aH, gd, ge, gf, c3, c4, gg int32
	var c5, aI, as, gh, c6, c7, bo, bp, bq, gi, c8, c9, o, p, q, t int32
	var u, x, da, br, ae, v, gj, gk, bs, db, dc, gl, gm, dd, aJ, gn int32
	var gp, de, df, dg, dh, bt, at, gq, bu, gr, gs, gt, gu, gv, af, gw int32
	var gx, gy, gz, gA, gB, bv, bw, bx, aK, di, dj, gC, gD, gE, gF, gG int32
	var gH, gI, dk, gJ, gK, by, dl, bz, bA, gL, dm, gM, gN, dn, gO, gP int32
	var gQ, gR, gS, gT, gU, ag, gV, gW, gX, do, gY, dp, gZ, g0, dq, bB int32
	var bC, g1, g2, g3, g4, g5, dr, ds, g6, dt, du, dv, g7, au, av, aL int32
	var g8, g9, ha, bD, bE, hb, dw, hc, hd, he, bF, dx, dy, hf, dz, hg int32
	var hh, dA, dB, dC, dD, bG, aM, ah, hi, aN, hj, dE, ai, aj, hk, bH int32
	var hl, hm, hn, ho, hp, ak, hq, hr, hs, ht, hu, hv, bI, bJ, bK, bL int32
	var dF, dG, hw, hx, hy, hz, hA, hB, hC, dH, hD, hE, bM, dI, bN, bO int32
	var hF, dJ, hG, hH, hI, hJ, hK, hL, hM, hN, hO, al, hP, hQ, hR, hS int32
	var hT, bP, dK, hU, dL, bQ, hV, am, dM, hW, an, hX, aO, dN, hY, dO int32
	var dP, dQ, dR, dS, aP, ao, ac, y, hZ, dT, aQ, h0, h1, h2, aR, h3 int32
	var dU, dV, dW, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, h4, bR int32
	var bS, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, h5, ef, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, h6 int32
	var h7, a3, h8, h9, ia, eg, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var ib, ic, a4, id, ie, ig, eh, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, ih, ii, a5, ij, ik, il, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var im, in, io, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, ip, iq, ir, is, it, iu, h, iv, iw, ix, eA int32
	var eB, iy, iz, eC, cu, iA, f, eD, ab, a6, eE, w, eF, iB, iC, iD int64
	var eG, eH, a7, eI, cv, cw, cx, cy, eJ, eK, S, T int64
	_, _ = hc, hG
	j = 0
	eB = 0
	eL = m.G1
	if eL == 2 {
		goto j
	}
	i = l0
	n = l1
	cz = j
	cA = j
	cB = j
	cC = j
	cD = j
	ad = j
	U = j
	cE = j
	cF = j
	V = j
	W = j
	X = j
	Y = j
	Z = j
	aa = j
	eC = eB
	cu = eB
k:
	e7 = m.G1
	if e7 == 2 {
		goto l
	}
	r = j
m:
	fe = m.G1
	if fe == 0 {
		goto n
	}
	ax = cz
	s = cA
	b = cB
	c = cC
	e = cD
	k = cE
	l = cF
	f = eC
o:
	fk = m.G1
	if fk == 0 {
		goto p
	}
	ay = ax
	ab = cu
q:
	fn = m.G1
	if fn == 0 {
		goto r
	}
	az = ay
s:
	fo = m.G1
	if fo == 0 {
		goto t
	}
	bc = az
	ap = ad
u:
	fq = m.G1
	if fq == 0 {
		goto v
	}
	bf = bc
w:
	fw = m.G1
	cQ = 0
	if base.B2i32(fw == cQ)|base.B2i32(r == cQ) != 0 {
		goto x
	}
	bg = bf
y:
	fz = m.G1
	if fz == 0 {
		goto z
	}
	bi = bg
	aA = s
A:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	c5 = bi
C:
	aI = c5
	as = aA
b:
	gh = m.G1
	if gh == 0 {
		goto D
	}
	c7 = aI
	eE = ab
E:
	bo = c7
	bp = as
	bq = ap
	w = eE
F:
	gi = m.G1
	if gi == 0 {
		goto G
	}
	c8 = bo
	c9 = U
	o = V
	p = W
	q = X
	t = Y
	u = Z
	x = aa
H:
	da = c8
	br = bp
	ae = bq
	v = c9
I:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gj = m.G1
	if gj == 0 {
		goto J
	}
	aJ = da
K:
	gn = m.G1
	if gn == 0 {
		goto L
	}
	bt = aJ
	at = br
M:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(r == 2) != 0 {
		goto N
	}
	dp = bt
O:
	gZ = m.G1
	if gZ == 0 {
		goto P
	}
	bB = dp
	bC = at
Q:
	g1 = m.G1
	if g1 == 0 {
		goto R
	}
	au = bB
	av = bC
	aL = ae
S:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(r == 3) != 0 {
		goto T
	}
U:
	ha = m.G1
	if ha == 0 {
		goto V
	}
	bE = aL
W:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(r == 4) != 0 {
		goto X
	}
Y:
	he = m.G1
	if he == 0 {
		goto Z
	}
	dB = au
	dC = av
	dD = bE
aa:
	bG = dB
	aM = dC
	ah = dD
e:
	hi = m.G1
	if hi != 0 {
		goto ab
	}
	aN = base.B2i32(n == 0)
ac:
	hj = m.G1
	if hj == 0 {
		goto ad
	}
	ai = aN
	aj = aM
ae:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(r == 5) != 0 {
		goto af
	}
ag:
	hT = m.G1
	if hT == 0 {
		goto ah
	}
	bP = ai
	dK = aj
ai:
	hU = m.G1
	if hU == 0 {
		goto aj
	}
	dP = bP
	dQ = dK
	dR = ah
	dS = v
ak:
	aP = dP
	ao = dQ
	ac = dR
	y = dS
c:
	hZ = m.G1
	if hZ == 0 {
		goto al
	}
	aQ = aP
am:
	h0 = m.G1
	if h0 == 0 {
		goto an
	}
	dV = i
	dW = ao
ao:
	aS = dV
	aT = aQ
	aU = dW
	aV = ac
	aW = y
	aX = o
	aY = p
	aZ = q
	a0 = t
	a1 = u
	a2 = x
	a7 = w
d:
	h4 = m.G1
	if h4 == 0 {
		goto ap
	}
	d1 = aS
	d2 = aT
	d3 = aU
aq:
	d4 = d1
	d5 = d2
	d6 = d3
	d7 = aV
	d8 = aW
	d9 = aX
	ea = aY
	eb = aZ
	ec = a0
	ed = a1
	ee = a2
	eI = a7
ar:
	h5 = m.G1
	if h5 == 0 {
		goto as
	}
	ef = d4
	bT = d5
	bU = d6
	bV = d7
	bW = d8
	bX = d9
	bY = ea
	bZ = eb
	b0 = ec
	b1 = ed
	b2 = ee
	cv = eI
at:
	h6 = m.G1
	if h6 == 0 {
		goto au
	}
	a3 = ef
av:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(r == 6) != 0 {
		goto aw
	}
ax:
	ia = m.G1
	if ia == 0 {
		goto ay
	}
	eg = a3
	b3 = bT
	b4 = bU
	b5 = bV
	b6 = bW
	b7 = bX
	b8 = bY
	b9 = bZ
	ca = b0
	cb = b1
	cc = b2
	cw = cv
az:
	ib = m.G1
	if ib == 0 {
		goto aA
	}
	a4 = eg
aB:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(r == 7) != 0 {
		goto aC
	}
aD:
	ig = m.G1
	if ig == 0 {
		goto aE
	}
	eh = a4
	cd = n
	ce = b3
	cf = b4
	cg = b
	ch = c
	ci = e
	cj = b5
	ck = r
	cl = b6
	cm = k
	cn = l
	co = b7
	cp = b8
	cq = b9
	cr = ca
	cs = cb
	ct = cc
	cx = f
	cy = cw
aF:
	ih = m.G1
	if ih == 0 {
		goto aG
	}
	a5 = eh
aH:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(ck == 8) != 0 {
		goto aI
	}
aJ:
	il = m.G1
	if il == 0 {
		goto aK
	}
	ei = a5
	ej = cd
	ek = ce
	el = cf
	em = cg
	en = ch
	eo = ci
	ep = cj
	eq = ck
	er = cl
	es = cm
	et = cn
	eu = co
	ev = cp
	ew = cq
	ex = cr
	ey = cs
	ez = ct
	eJ = cx
	eK = cy
aL:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(eq == 9) != 0 {
		goto aM
	}
aN:
	io = m.G1
	if io == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 84
	eP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iy = *(*int64)(unsafe.Add(a, uint32(g)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+40))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	iz = *(*int64)(unsafe.Add(a, uint32(g)+64))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = eQ
	n = e6
	cz = eR
	cA = eS
	cB = eT
	cC = eU
	cD = eV
	ad = eW
	U = eX
	cE = eY
	cF = eZ
	V = e0
	W = e1
	X = e2
	Y = e3
	Z = e4
	aa = e5
	eC = iy
	cu = iz
	goto k
a:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = R
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = N
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = Q
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 84
	m.StepsLeft = d
	return 0
l:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	r = fd
	goto m
n:
	ff = m.G0
	a8 = 32
	cG = ff - a8
	m.G0 = cG
	fg = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(i+8)))
	iA = *(*int64)(unsafe.Add(a, uint32(aw+a8)))
	fh = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	fi = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+1)))
	ax = fj & a8
	s = aw
	b = fg
	c = cG
	e = fi
	k = fh
	l = cH
	f = iA
	goto o
p:
	if ax == 0 {
		goto aP
	}
aQ:
	eD = *(*int64)(unsafe.Add(a, uint32(b)))
	ay = base.B2i32(eD != 0)
	ab = eD
	goto q
aP:
	fl = *(*int32)(unsafe.Add(a, uint32(e+24)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+20))))
	if fm&8 != 0 {
		ef = i
		bT = ax
		bU = s
		bV = ad
		bW = U
		bX = V
		bY = W
		bZ = X
		b0 = Y
		b1 = Z
		b2 = aa
		cv = cu
		goto at
	}
	goto aQ
r:
	if ay == 0 {
		goto aR
	}
	if f == ab {
		eg = i
		b3 = ay
		b4 = s
		b5 = ad
		b6 = U
		b7 = V
		b8 = W
		b9 = X
		ca = Y
		cb = Z
		cc = aa
		cw = ab
		goto az
	}
	az = base.B2i32(n == 0)
	goto s
aR:
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	a9 = e + 208
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	cI = 0
	cJ = base.B2i32(ba == cI)
	if cJ == cI {
		goto aS
	}
	cL = cJ
aT:
	*(*int32)(unsafe.Add(a, uint32(a9))) = b
	d4 = cL
	d5 = ba
	d6 = a9
	d7 = ad
	d8 = U
	d9 = V
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	eI = ab
	goto ar
aS:
	cK = b + 12
	*(*int32)(unsafe.Add(a, uint32(cK))) = ba
	cL = cK
	goto aT
t:
	if az != 0 {
		bo = az
		bp = s
		bq = ad
		w = ab
		goto F
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e+180)))
	bb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if bb&8192 != 0 {
		goto aU
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cM+12)))
	cN = fp
aV:
	bc = cN
	ap = bb
	goto u
aU:
	cN = int32(uint32(bb)>>15) & 127
	goto aV
v:
	if bc == 0 {
		goto aW
	}
	cO = e + 160
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	fu = ft & 127
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(fu)
	be = s + 16
	fv = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = fv | 2
	cP = be
aX:
	bf = cP
	goto w
aW:
	fr = *(*int32)(unsafe.Add(a, uint32(s+16)))
	fs = *(*int32)(unsafe.Add(a, uint32(s+20)))
	bd = fr & (fs ^ -1)
	if bd != 0 {
		cP = bd
		goto aX
	}
	aI = bd
	as = s
	goto b
x:
	cR = 1
	m.StepsLeft = d - 1
	fx = Fn7903(m, e, cR)
	a = m.M
	d = m.StepsLeft
	fy = m.G1
	if fy == cR {
		z = i
		A = n
		B = bf
		C = s
		D = b
		E = c
		F = e
		G = ap
		H = U
		I = k
		J = l
		K = V
		L = W
		N = X
		O = Y
		P = Z
		Q = aa
		S = f
		T = ab
		R = 0
		goto a
	}
	bg = fx
	goto y
z:
	if bg == 0 {
		goto aY
	}
aZ:
	fB = *(*int32)(unsafe.Add(a, uint32(e+248)))
	if fB != 0 {
		goto a0
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e+244)))
	aq = fC
a1:
	cT = base.B2i32(aq == 2)
	if aq == 2 {
		aI = cT
		as = aq
		goto b
	}
	bi = cT
	aA = aq
	goto A
aY:
	cS = *(*int32)(unsafe.Add(a, uint32(s+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(s+16)))
	fA = base.B2i32((cS^-1)&bh&10 == 0)
	if (cS^-1)&bh&10 == 0 {
		aI = fA
		as = bh
		goto b
	}
	goto aZ
a0:
	aq = 2
	goto a1
B:
	aB = 0
	fE = m.G1
	if fE == 2 {
		goto a2
	}
	aD = aA
	cU = aB
	cV = aB
	bj = aB
a3:
	fN = m.G1
	if fN == 2 {
		goto a4
	}
	bk = aB
a5:
	fU = m.G1
	if fU == 0 {
		goto a6
	}
	aE = cU
	ar = cV
a7:
	fX = m.G1
	cX = 0
	if base.B2i32(fX == cX)|base.B2i32(bk == cX) != 0 {
		goto a8
	}
	aF = aE
a9:
	f0 = m.G1
	if f0 != 0 {
		goto ba
	}
	bm = base.B2i32(aF != 10)
bb:
	f1 = m.G1
	if f1 == 0 {
		goto bc
	}
	aG = aF
bd:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(bk == 1) != 0 {
		goto be
	}
	cY = aG
bf:
	cZ = cY
bg:
	f6 = m.G1
	if f6 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c4 = 1
	gg = m.G1
	if gg == c4 {
		z = i
		A = n
		B = bi
		C = aA
		D = b
		E = c
		F = e
		G = ap
		H = U
		I = k
		J = l
		K = V
		L = W
		N = X
		O = Y
		P = Z
		Q = aa
		S = f
		T = ab
		R = c4
		goto a
	}
	c5 = c3
	goto C
a2:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	fK = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = fJ
	cU = fM
	cV = fK
	bj = fL
	goto a3
g:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = c2
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c1
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 16
	c3 = 0
	goto f
a4:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	bk = fT
	goto a5
a6:
	fV = m.G0
	cW = fV - 16
	m.G0 = cW
	fW = *(*int32)(unsafe.Add(a, _consts[76]))
	aE = fW
	ar = cW
	goto a7
a8:
	bl = 0
	m.StepsLeft = d - 1
	fY = Fn8653(m, aD, aE, bl, bl)
	a = m.M
	d = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		c0 = aE
		c1 = bj
		c2 = bl
		goto g
	}
	aF = fY
	goto a9
ba:
	bm = bj
	goto bb
bc:
	if bm != 0 {
		cZ = aF
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	f2 = *(*int32)(unsafe.Add(a, _consts[77]))
	aG = f2
	goto bd
be:
	bn = 1
	m.StepsLeft = d - 1
	f4 = Fn8516(m, aD, aG, bn, ar)
	a = m.M
	d = m.StepsLeft
	f5 = m.G1
	if f5 == bn {
		c0 = aG
		c1 = bm
		c2 = bn
		goto g
	}
	cY = f4
	goto bf
bh:
	m.G0 = ar + 16
	c3 = cZ
	goto f
D:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)))
	c6 = base.B2i32(a6 == 0)
	if a6 == 0 {
		aS = i
		aT = c6
		aU = as
		aV = ap
		aW = U
		aX = V
		aY = W
		aZ = X
		a0 = Y
		a1 = Z
		a2 = aa
		a7 = a6
		goto d
	}
	c7 = c6
	eE = a6
	goto E
G:
	if f == w {
		aS = i
		aT = bo
		aU = bp
		aV = bq
		aW = U
		aX = V
		aY = W
		aZ = X
		a0 = Y
		a1 = Z
		a2 = aa
		a7 = w
		goto d
	}
	eA = 24
	c8 = c + 12
	c9 = 0
	o = c + eA
	p = e + 160
	q = b + 20
	t = b + 16
	u = e + 204
	x = e + eA
	goto H
J:
	gk = m.G0
	bs = gk - 16
	m.G0 = bs
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(db+28)))
	gl = *(*int32)(unsafe.Add(a, uint32(dc+248)))
	if gl == 0 {
		goto bi
	}
	dd = 2
bj:
	m.G0 = bs + 16
	aJ = base.B2i32(dd == 2)
	goto K
bi:
	gm = *(*int32)(unsafe.Add(a, uint32(dc+244)))
	dd = gm
	goto bj
L:
	if aJ != 0 {
		bB = aJ
		bC = br
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	de = int32(uint32(gp)>>3) & 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	df = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(df))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = df
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	if de != 0 {
		goto bk
	}
	dg = k
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	dh = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dh
	bt = dh
	at = de
	goto M
bk:
	dg = 0
	goto bl
N:
	bu = 0
	gr = m.G1
	if gr == 2 {
		goto bm
	}
	bv = 4318
	bw = c
	bx = 4319
	aK = c
	di = bu
	dj = bu
bn:
	gC = m.G1
	if gC == 2 {
		goto bo
	}
	dk = bu
bp:
	gJ = m.G1
	if gJ == 0 {
		goto bq
	}
	bz = di
	bA = dj
br:
	gL = m.G1
	dm = 0
	if base.B2i32(gL == dm)|base.B2i32(dk == dm) != 0 {
		goto bs
	}
	dn = aK
bt:
	gO = m.G1
	if gO == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gY = m.G1
	if gY == 1 {
		z = i
		A = n
		B = bt
		C = at
		D = b
		E = c
		F = e
		G = ae
		H = v
		I = k
		J = l
		K = o
		L = p
		N = q
		O = t
		P = u
		Q = x
		S = f
		T = w
		R = 2
		goto a
	}
	dp = do
	goto O
bm:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 24
	gv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	gx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bv = gw
	bw = gx
	bx = gy
	aK = gz
	di = gB
	dj = gA
	goto bn
bv:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bv
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = bz
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 24
	do = 0
	goto h
bo:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	dk = gI
	goto bp
bq:
	gK = m.G0
	by = gK - 16
	m.G0 = by
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = dl
	bz = dl
	bA = by
	goto br
bs:
	m.StepsLeft = d - 1
	gM = Fn4043(m, bz, bv, bw, bx, aK)
	a = m.M
	d = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		goto bv
	}
	dn = gM
	goto bt
bu:
	m.G0 = bA + 16
	do = dn
	goto h
P:
	eF = *(*int64)(unsafe.Add(a, uint32(b)))
	g0 = base.B2i32(eF != 0)
	if eF != 0 {
		bG = g0
		aM = at
		ah = ae
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	dq = b + 8
	*(*int32)(unsafe.Add(a, uint32(dq))) = e
	bG = dq
	aM = at
	ah = ae
	goto e
R:
	g2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+200))))
	if g3&8 == 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	if int32(uint32(g5)>>3)&1 != 0 {
		goto by
	}
	dr = k
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dr
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	g6 = ds&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(g6)
	dt = e + 12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = du + 176
	g7 = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = g7 + 1
	au = dt
	av = ds
	aL = du
	goto S
bw:
	g4 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if e == g4 {
		eh = i
		cd = n
		ce = bB
		cf = bC
		cg = b
		ch = c
		ci = e
		cj = ae
		ck = r
		cl = v
		cm = k
		cn = l
		co = o
		cp = p
		cq = q
		cr = t
		cs = u
		ct = x
		cx = f
		cy = w
		goto aF
	}
	goto bx
by:
	dr = 0
	goto bz
T:
	m.StepsLeft = d - 1
	Fn7912(m, aL)
	a = m.M
	d = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		z = i
		A = n
		B = au
		C = av
		D = b
		E = c
		F = e
		G = aL
		H = v
		I = k
		J = l
		K = o
		L = p
		N = q
		O = t
		P = u
		Q = x
		S = f
		T = w
		R = 3
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bD
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	bE = bD
	goto W
X:
	dw = 0
	m.StepsLeft = d - 1
	hc = Fn9583(m, dw, dw)
	a = m.M
	d = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		z = i
		A = n
		B = au
		C = av
		D = b
		E = c
		F = e
		G = bE
		H = v
		I = k
		J = l
		K = o
		L = p
		N = q
		O = t
		P = u
		Q = x
		S = f
		T = w
		R = 4
		goto a
	}
	goto Y
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bF))) = dx
	*(*int32)(unsafe.Add(a, uint32(dx+4))) = bF
	dy = av & 3
	iB = *(*int64)(unsafe.Add(a, uint32(b)))
	if iB == 0 {
		goto bA
	}
bB:
	hf = *(*int32)(unsafe.Add(a, uint32(au)))
	dz = hf + 176
	hg = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = hg - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	dA = dy | hh&252
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(dA)
	dB = dA
	dC = dy
	dD = bF
	goto aa
bA:
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	goto bB
ab:
	aN = bG
	goto ac
ad:
	if aN != 0 {
		bP = aN
		dK = aM
		goto ai
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)))
	if iC == f {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	dE = c + 12
	ai = dE
	aj = dE
	goto ae
bC:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	goto bD
af:
	bH = 0
	hl = m.G1
	if hl == 2 {
		goto bE
	}
	bI = 4320
	bJ = aj
	bK = 4321
	bL = ai
	dF = bH
	dG = bH
bF:
	hw = m.G1
	if hw == 2 {
		goto bG
	}
	dH = bH
bH:
	hD = m.G1
	if hD == 0 {
		goto bI
	}
	bN = dF
	bO = dG
bJ:
	hF = m.G1
	dJ = 0
	if base.B2i32(hF == dJ)|base.B2i32(dH == dJ) != 0 {
		goto bK
	}
bL:
	hI = m.G1
	if hI == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hS = m.G1
	if hS == 1 {
		z = i
		A = n
		B = ai
		C = aj
		D = b
		E = c
		F = e
		G = ah
		H = v
		I = k
		J = l
		K = o
		L = p
		N = q
		O = t
		P = u
		Q = x
		S = f
		T = w
		R = 5
		goto a
	}
	goto ag
bE:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 24
	hp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(ak)))
	hr = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bI = hq
	bJ = hr
	bK = hs
	bL = ht
	dF = hv
	dG = hu
	goto bF
bN:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bI
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = bN
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 24
	goto i
bG:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	dH = hC
	goto bH
bI:
	hE = m.G0
	bM = hE - 16
	m.G0 = bM
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = dI
	bN = dI
	bO = bM
	goto bJ
bK:
	m.StepsLeft = d - 1
	hG = Fn4043(m, bN, bI, bJ, bK, bL)
	a = m.M
	d = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto bN
	}
	goto bL
bM:
	m.G0 = bO + 16
	goto i
ah:
	iD = *(*int64)(unsafe.Add(a, uint32(b)))
	if iD != 0 {
		aP = ai
		ao = aj
		ac = ah
		y = v
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	aP = ai
	ao = aj
	ac = ah
	y = v
	goto c
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = dL + 20
	hV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	am = dL + 16
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	if (hV^-1)&dM&10 == 0 {
		aP = bP
		ao = dM
		ac = am
		y = v
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(am)))
	an = hW
bO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if aO == an {
		goto bP
	}
	dN = aO
bQ:
	*(*int32)(unsafe.Add(a, uint32(am))) = dN
	if an != aO {
		an = aO
		goto bO
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dO = hY ^ -1
	dP = an
	dQ = dO
	dR = am
	dS = v | dO&an
	goto ak
bP:
	dN = an & hX
	goto bQ
al:
	eG = *(*int64)(unsafe.Add(a, uint32(b)))
	dT = base.B2i32(f != eG)
	if f != eG {
		da = dT
		br = ao
		ae = ac
		v = y
		goto I
	}
	aQ = dT
	goto am
an:
	h1 = base.B2i32(y == 0)
	if y == 0 {
		aS = h1
		aT = aQ
		aU = ao
		aV = ac
		aW = y
		aX = o
		aY = p
		aZ = q
		a0 = t
		a1 = u
		a2 = x
		a7 = w
		goto d
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aR = h2 + 16
	h3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = y | h3
	eH = *(*int64)(unsafe.Add(a, uint32(b)))
	dU = base.B2i32(f != eH)
	if f != eH {
		ei = dU
		ej = n
		ek = aQ
		el = aR
		em = b
		en = c
		eo = e
		ep = ac
		eq = r
		er = y
		es = k
		et = l
		eu = o
		ev = p
		ew = q
		ex = t
		ey = u
		ez = x
		eJ = f
		eK = w
		goto aL
	}
	dV = dU
	dW = aR
	goto ao
ap:
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	bR = e + 208
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	dX = 0
	dY = base.B2i32(bS == dX)
	if dY == dX {
		goto bR
	}
	d0 = dY
bS:
	*(*int32)(unsafe.Add(a, uint32(bR))) = b
	d1 = d0
	d2 = bS
	d3 = bR
	goto aq
bR:
	dZ = b + 12
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bS
	d0 = dZ
	goto bS
as:
	m.G0 = c + 32
	m.StepsLeft = d
	return l
au:
	h7 = *(*int32)(unsafe.Add(a, _consts[79]))
	a3 = h7
	goto av
aw:
	m.StepsLeft = d - 1
	Fn3887(m, a3, 16785255, 0)
	a = m.M
	d = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		z = a3
		A = n
		B = bT
		C = bU
		D = b
		E = c
		F = e
		G = bV
		H = bW
		I = k
		J = l
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		Q = b2
		S = f
		T = cv
		R = 6
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ic = *(*int32)(unsafe.Add(a, _consts[79]))
	a4 = ic
	goto aB
aC:
	m.StepsLeft = d - 1
	Fn3887(m, a4, 16860020, 0)
	a = m.M
	d = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		z = a4
		A = n
		B = b3
		C = b4
		D = b
		E = c
		F = e
		G = b5
		H = b6
		I = k
		J = l
		K = b7
		L = b8
		N = b9
		O = ca
		P = cb
		Q = cc
		S = f
		T = cw
		R = 7
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ii = *(*int32)(unsafe.Add(a, _consts[79]))
	a5 = ii
	goto aH
aI:
	m.StepsLeft = d - 1
	Fn3887(m, a5, 16901763, 0)
	a = m.M
	d = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		z = a5
		A = cd
		B = ce
		C = cf
		D = cg
		E = ch
		F = ci
		G = cj
		H = cl
		I = cm
		J = cn
		K = co
		L = cp
		N = cq
		O = cr
		P = cs
		Q = ct
		S = cx
		T = cy
		R = 8
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = d - 1
	Fn3907(m, 16953408, 0)
	a = m.M
	d = m.StepsLeft
	in = m.G1
	if in == 1 {
		z = ei
		A = ej
		B = ek
		C = el
		D = em
		E = en
		F = eo
		G = ep
		H = er
		I = es
		J = et
		K = eu
		L = ev
		N = ew
		O = ex
		P = ey
		Q = ez
		S = eJ
		T = eK
		R = 9
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dg, dh, di, dj, dk, y, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var V, W, bY, N, F, z, D, C, bZ, du, dv, dw, dx, dy, dz, dA int32
	var e, dB, dC, b0, X, Y, dD, ak, dE, b1, u, dF, b2, dG, b3, b4 int32
	var b5, aN, aO, dH, al, aP, aQ, dI, b6, b7, dJ, dK, aR, b8, aS, dL int32
	var aT, dM, b9, dN, dO, dP, dQ, dR, dS, dT, ca, dU, dV, dW, dX, dY int32
	var dZ, d0, cb, d1, d2, am, d3, cc, d4, d5, aU, d6, d7, d8, d9, ea int32
	var eb, cd, ec, ed, ee, ef, eg, ce, cf, eh, cg, s, c, Z, ei, ej int32
	var ek, O, el, em, en, ch, v, aV, eo, ep, eq, P, er, ci, es, cj int32
	var ck, aW, t, et, eu, ev, Q, ew, cl, ex, cm, cn, aX, d, ey, ez int32
	var eA, R, eB, co, eC, cp, cq, aY, f, eD, eE, eF, aa, eG, eH, cr int32
	var g, an, eI, eJ, cs, ao, eK, ap, ct, eL, eM, eN, eO, cu, G, eP int32
	var eQ, eR, aZ, eS, eT, cv, a0, H, eU, eV, eW, cw, a1, a2, eX, eY int32
	var eZ, cx, aq, ar, e0, e1, e2, cy, e3, cz, cA, a3, a4, e4, cB, cC int32
	var a5, e5, e6, e7, a6, e8, S, cD, ab, e9, as, cE, fa, fb, fc, fd int32
	var cF, at, fe, ff, fg, cG, fh, cH, cI, cJ, a7, a8, fi, au, cK, cL int32
	var a9, ba, fj, fk, fl, bb, fm, T, I, cM, ac, fn, cN, ad, U, fo int32
	var cO, fp, fq, fr, cP, av, fs, ft, fu, cQ, fv, cR, cS, cT, cU, bc int32
	var bd, be, fw, fx, fy, ae, cV, cW, bf, bg, fz, fA, fB, bh, fC, af int32
	var aw, cX, cY, ax, fD, fE, fF, bi, ag, ah, fG, cZ, fH, fI, fJ, c0 int32
	var ay, fK, fL, fM, bj, A, bk, bl, bm, fN, fO, ai, fP, bn, fQ, fR int32
	var c1, az, fS, bo, c2, fT, fU, bp, c3, fV, fW, bq, c4, fX, fY, c5 int32
	var aA, fZ, br, bs, aB, f0, f1, f2, bt, bu, bv, bw, bx, f3, f4, f5 int32
	var by, f6, aC, bz, bA, bB, bC, bD, bE, bF, f7, c6, f8, f9, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, ga, c7, c8, bO, gb, gc, gd, c9, w, ge int32
	var h, i, j, k, l, n, o, p, q, gf, gg, gh, gi, gj, gk, B int32
	var gl, gm, gn int32
	var gp, x, aD, da, J, aj, K, aE, aF, db, bP, aG, dc, dd, L, de int64
	var aH, bQ, aI, aJ, df, aK, bR, aL, bS, bT, aM, bU, bV, bW, bX, r int64
	_ = fL
	E = 0
	dg = m.G1
	if dg == 2 {
		goto k
	}
	V = l0
	W = l1
	bY = l2
	N = E
	F = E
	z = E
	D = E
	C = E
	bZ = E
	x = 0
l:
	du = m.G1
	if du == 2 {
		goto m
	}
	e = E
n:
	dB = m.G1
	if dB == 0 {
		goto o
	}
	X = bY
	Y = bZ
p:
	dD = m.G1
	if dD == 0 {
		goto q
	}
	ak = V
r:
	dE = m.G1
	if dE == 0 {
		goto s
	}
	al = ak
	aP = W
	aQ = X
t:
	dI = m.G1
	b6 = 0
	if base.B2i32(dI == b6)|base.B2i32(e == b6) != 0 {
		goto u
	}
v:
	dK = m.G1
	if dK == 0 {
		goto w
	}
	aR = al
	b8 = aP
	aS = aQ
x:
	dL = m.G1
	if dL != 0 {
		goto y
	}
	aT = 2
z:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	cg = aR
B:
	s = cg
	c = aT
	Z = aS
c:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	O = Z
D:
	el = m.G1
	if el == 0 {
		goto E
	}
	v = O
	aV = N
F:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	P = aV
H:
	er = m.G1
	if er == 0 {
		goto I
	}
	aW = P
	t = F
J:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	Q = aW
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	aX = Q
	d = D
N:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
	R = aX
P:
	eB = m.G1
	if eB == 0 {
		goto Q
	}
	aY = R
	f = C
R:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aa = aY
T:
	eG = m.G1
	if eG == 0 {
		goto U
	}
	g = aa
	an = z
V:
	eI = m.G1
	if eI == 0 {
		goto W
	}
	ao = an
X:
	eK = m.G1
	if eK == 0 {
		goto Y
	}
	ap = ao
	J = x
Z:
	ct = 1
	eL = m.G1
	if eL|ap == 0 {
		G = base.I32_wrap_i64(J)<<(uint(ct)%32) | ct
		goto aa
	}
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	cu = ap
ac:
	G = cu
aa:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
	aZ = v
ae:
	eS = m.G1
	if eS == 0 {
		goto af
	}
	a0 = aZ
	H = G
	K = J
ag:
	eU = m.G1
	if eU == 0 {
		goto ah
	}
	a1 = a0
	a2 = H
	aE = K
ai:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 9) != 0 {
		goto aj
	}
	cx = a1
ak:
	aq = a2
	aF = aE
	ar = cx
al:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 10) != 0 {
		goto am
	}
	cy = ar
an:
	e3 = m.G1
	if e3 == 0 {
		goto ao
	}
	cA = cy
ap:
	a3 = cA
	a4 = aq
	db = aF
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	a5 = s
	aG = db
as:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 11) != 0 {
		goto at
	}
	a6 = a5
au:
	e8 = m.G1
	if e8 == 0 {
		w = a6
		goto b
	}
	S = a6
	cD = a3
	ab = a4
	dc = aG
av:
	e9 = m.G1
	if e9 == 0 {
		goto aw
	}
	as = cD
	L = dc
ax:
	cE = 1
	fa = m.G1
	if fa|as == 0 {
		at = base.I32_wrap_i64(L)<<(uint(cE)%32) | cE
		goto ay
	}
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 12) != 0 {
		goto az
	}
	cF = as
aA:
	at = cF
ay:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 13) != 0 {
		goto aB
	}
	cG = at
aC:
	fh = m.G1
	if fh == 0 {
		goto aD
	}
	cI = cG
aE:
	cJ = S
	a7 = cI
	a8 = ab
	de = L
aF:
	fi = m.G1
	if fi == 0 {
		goto aG
	}
	a9 = cJ
	ba = c
	aH = de
aH:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 14) != 0 {
		goto aI
	}
	bb = a9
aJ:
	fm = m.G1
	if fm == 0 {
		w = bb
		goto b
	}
	T = bb
	I = ba
	cM = a7
	ac = a8
	bQ = aH
aK:
	fn = m.G1
	if fn == 0 {
		goto aL
	}
	ad = cM
	U = t
aM:
	fo = m.G1
	if fo == 0 {
		goto aN
	}
	aI = bQ
aO:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 15) != 0 {
		goto aP
	}
	cP = ad
aQ:
	aJ = aI
	av = cP
aR:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 16) != 0 {
		goto aS
	}
	cQ = av
aT:
	fv = m.G1
	if fv == 0 {
		goto aU
	}
	cS = cQ
aV:
	cT = T
	cU = I
	bc = cS
	bd = U
	be = ac
	df = aJ
aW:
	fw = m.G1
	if fw == 0 {
		goto aX
	}
	bf = cT
	bg = cU
	aK = df
aY:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 17) != 0 {
		goto aZ
	}
	bh = bf
a0:
	fC = m.G1
	if fC == 0 {
		w = bh
		goto b
	}
	af = bh
	aw = bg
	cX = bc
	cY = bd
	ax = be
	bR = aK
a1:
	fD = m.G1
	if fD == 0 {
		goto a2
	}
	ag = cX
	ah = cY
a3:
	fG = m.G1
	if fG == 0 {
		goto a4
	}
	aL = bR
a5:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 18) != 0 {
		goto a6
	}
	c0 = ag
a7:
	bS = aL
	ay = c0
a8:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 19) != 0 {
		goto a9
	}
ba:
	bj = af
	A = aw
	bk = ay
	bl = ah
	bm = ax
	bT = bS
bb:
	fN = m.G1
	if fN == 0 {
		goto bc
	}
	aB = bj
bd:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 20) != 0 {
		goto be
	}
bf:
	f2 = m.G1
	if f2 == 0 {
		goto bg
	}
	bt = aB
	bu = A
	bv = bk
	bw = bl
	bx = bm
	aM = bT
bh:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 21) != 0 {
		goto bi
	}
	by = bt
bj:
	f6 = m.G1
	if f6 == 0 {
		w = by
		goto b
	}
	aC = by
	bz = bu
	bA = bv
	bB = g
	bC = bw
	bD = bx
	bE = d
	bF = f
	bU = aM
bk:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 22) != 0 {
		goto bl
	}
bm:
	f9 = m.G1
	if f9 == 0 {
		goto bn
	}
	bG = aC
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	bM = bE
	bN = bF
	bV = bU
e:
	ga = m.G1
	if ga == 0 {
		goto bo
	}
	bO = bG
	bX = bV
bp:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 23) != 0 {
		goto bq
	}
	c9 = bO
br:
	w = c9
b:
	ge = m.G1
	if ge == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 44
	dk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gp = *(*int64)(unsafe.Add(a, uint32(y)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(y)+20))
	do = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+36))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = dl
	W = dt
	bY = dm
	N = dn
	F = do
	z = dp
	D = dq
	C = dr
	bZ = ds
	x = gp
	goto l
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = q
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = Y
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 44
	m.StepsLeft = b
	return 0
m:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	e = dA
	goto n
o:
	dC = m.G0
	b0 = dC - 16
	m.G0 = b0
	X = base.B2i32(2 <= uint32(V))
	Y = b0
	goto p
q:
	if X != 0 {
		aC = V
		bz = W
		bA = X
		bB = N
		bC = F
		bD = z
		bE = D
		bF = C
		bU = x
		goto bk
	}
	ak = base.B2i32(V != 1)
	goto r
s:
	if ak != 0 {
		aR = ak
		b8 = W
		aS = X
		goto x
	}
	b1 = 2
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	if u&255 == 14 {
		goto bt
	}
	dF = base.B2i32(u == 0)
	if u == 0 {
		aN = dF
		aO = u
		goto f
	}
	b2 = u & 3
	if b2 != 0 {
		aN = b2
		aO = u
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if dG&31 == 20 {
		goto bu
	}
	b3 = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	b5 = base.B2i32(b4&31 == 8)
	if b4&31 == 8 {
		s = u
		c = b3
		Z = b5
		goto c
	}
	aN = b3
	aO = b5
f:
	dH = *(*int32)(unsafe.Add(a, _consts[5]))
	al = dH
	aP = aN
	aQ = aO
	goto t
bt:
	s = b1
	c = u
	Z = u
	goto c
bu:
	s = b1
	c = u
	Z = u
	goto c
u:
	b7 = 0
	m.StepsLeft = b - 1
	Fn3887(m, al, 16844633, b7)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = al
		i = aP
		j = aQ
		k = N
		l = F
		n = z
		o = D
		p = C
		r = x
		q = b7
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aT = b8
	goto z
A:
	b9 = 0
	dN = m.G1
	if dN == 2 {
		goto bv
	}
	ca = b9
bw:
	dU = m.G1
	if dU == 2 {
		goto bx
	}
	cb = b9
by:
	d1 = m.G1
	if d1 == 0 {
		goto bz
	}
	am = ca
bA:
	d3 = m.G1
	cc = 0
	if base.B2i32(d3 == cc)|base.B2i32(cb == cc) != 0 {
		goto bB
	}
	aU = am
bC:
	d6 = m.G1
	if d6 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cf = 1
	eh = m.G1
	if eh == cf {
		h = aR
		i = aT
		j = aS
		k = N
		l = F
		n = z
		o = D
		p = C
		r = x
		q = cf
		goto a
	}
	cg = ce
	goto B
bv:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ca = dT
	goto bw
bE:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + cd
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = am
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + cd
	ce = 0
	goto g
bx:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	cb = d0
	goto by
bz:
	d2 = *(*int32)(unsafe.Add(a, _consts[3]))
	am = d2
	goto bA
bB:
	m.StepsLeft = b - 1
	d4 = Fn4357(m, am, 8, 40)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto bE
	}
	aU = d4
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(aU+12))) = 2
	ce = aU
	goto g
C:
	m.StepsLeft = b - 1
	ej = Fn7829(m, 16805721, 28)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		h = s
		i = c
		j = Z
		k = N
		l = F
		n = z
		o = D
		p = C
		r = x
		q = 2
		goto a
	}
	O = ej
	goto D
E:
	em = base.B2i32(O&1 == 0)
	if O&1 == 0 {
		goto bF
	}
	ch = O<<8 | 14
bG:
	v = ch
	aV = em
	goto F
bF:
	m.StepsLeft = b - 1
	en = Fn7835(m, O)
	a = m.M
	b = m.StepsLeft
	ch = en
	goto bG
G:
	m.StepsLeft = b - 1
	ep = Fn7829(m, 16808316, 21)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		h = s
		i = c
		j = v
		k = aV
		l = F
		n = z
		o = D
		p = C
		r = x
		q = 3
		goto a
	}
	P = ep
	goto H
I:
	if P&1 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	es = Fn7835(m, P)
	a = m.M
	b = m.StepsLeft
	cj = P
	ck = es
bI:
	aW = cj
	t = ck
	goto J
bH:
	ci = P << 8
	cj = ci
	ck = ci | 14
	goto bI
K:
	m.StepsLeft = b - 1
	eu = Fn7829(m, 16867307, 17)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		h = s
		i = c
		j = v
		k = aW
		l = t
		n = z
		o = D
		p = C
		r = x
		q = 4
		goto a
	}
	Q = eu
	goto L
M:
	if Q&1 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	ex = Fn7835(m, Q)
	a = m.M
	b = m.StepsLeft
	cm = Q
	cn = ex
bK:
	aX = cm
	d = cn
	goto N
bJ:
	cl = Q << 8
	cm = cl
	cn = cl | 14
	goto bK
O:
	m.StepsLeft = b - 1
	ez = Fn7829(m, 16893662, 13)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = s
		i = c
		j = v
		k = aX
		l = t
		n = z
		o = d
		p = C
		r = x
		q = 5
		goto a
	}
	R = ez
	goto P
Q:
	if R&1 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	eC = Fn7835(m, R)
	a = m.M
	b = m.StepsLeft
	cp = R
	cq = eC
bM:
	aY = cp
	f = cq
	goto R
bL:
	co = R << 8
	cp = co
	cq = co | 14
	goto bM
S:
	m.StepsLeft = b - 1
	eE = Fn7829(m, 16863007, 16)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = s
		i = c
		j = v
		k = aY
		l = t
		n = z
		o = d
		p = f
		r = x
		q = 6
		goto a
	}
	aa = eE
	goto T
U:
	if aa&1 != 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	eH = Fn7835(m, aa)
	a = m.M
	b = m.StepsLeft
	cr = eH
bO:
	g = cr
	an = base.B2i32(c != v)
	goto V
bN:
	cr = aa<<8 | 14
	goto bO
W:
	if an != 0 {
		ao = base.B2i32(s == 2)
		goto X
	}
	aD = *(*int64)(unsafe.Add(a, _consts[81]))
	eJ = base.B2i32(1073741823 < uint64(aD))
	if 1073741823 < uint64(aD) {
		bt = eJ
		bu = c
		bv = v
		bw = t
		bx = an
		aM = aD
		goto bh
	}
	cs = 1
	w = base.I32_wrap_i64(aD)<<(uint(cs)%32) | cs
	goto b
Y:
	if ao != 0 {
		a0 = v
		H = ao
		K = x
		goto ag
	}
	da = *(*int64)(unsafe.Add(a, _consts[81]))
	ap = base.B2i32(1073741823 < uint64(da))
	J = da
	goto Z
ab:
	m.StepsLeft = b - 1
	eN = Fn3183(m, J)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		h = s
		i = c
		j = v
		k = g
		l = t
		n = ap
		o = d
		p = f
		r = J
		q = 7
		goto a
	}
	cu = eN
	goto ac
ad:
	m.StepsLeft = b - 1
	eQ = Fn4667(m, s, v, G)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		h = s
		i = c
		j = v
		k = g
		l = t
		n = G
		o = d
		p = f
		r = J
		q = 8
		goto a
	}
	aZ = eQ
	goto ae
af:
	if c == t {
		bG = s
		bH = c
		bI = aZ
		bJ = g
		bK = t
		bL = G
		bM = d
		bN = f
		bV = J
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, _consts[80]))
	eT = base.B2i32(1073741823 < uint64(aj))
	if 1073741823 < uint64(aj) {
		a1 = eT
		a2 = G
		aE = aj
		goto ai
	}
	cv = 1
	aq = G
	aF = aj
	ar = base.I32_wrap_i64(aj)<<(uint(cv)%32) | cv
	goto al
ah:
	if c == t {
		bG = s
		bH = c
		bI = a0
		bJ = g
		bK = t
		bL = H
		bM = d
		bN = f
		bV = K
		goto e
	}
	eV = base.B2i32(c == d)
	if c == d {
		a3 = eV
		a4 = H
		db = K
		goto aq
	}
	eW = base.B2i32(c == f)
	if c == f {
		cJ = s
		a7 = eW
		a8 = H
		de = K
		goto aF
	}
	cw = base.B2i32(c == g)
	if c == g {
		cT = s
		cU = c
		bc = cw
		bd = t
		be = H
		df = K
		goto aW
	}
	bj = s
	A = c
	bk = cw
	bl = t
	bm = H
	bT = K
	goto bb
aj:
	m.StepsLeft = b - 1
	eY = Fn3183(m, aE)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		h = s
		i = c
		j = a1
		k = g
		l = t
		n = a2
		o = d
		p = f
		r = aE
		q = 9
		goto a
	}
	cx = eY
	goto ak
am:
	m.StepsLeft = b - 1
	e1 = Fn4667(m, s, t, ar)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		h = s
		i = c
		j = ar
		k = g
		l = t
		n = aq
		o = d
		p = f
		r = aF
		q = 10
		goto a
	}
	cy = e1
	goto an
ao:
	cz = base.B2i32(c != d)
	if c != d {
		S = s
		cD = cz
		ab = aq
		dc = aF
		goto av
	}
	cA = cz
	goto ap
ar:
	bP = *(*int64)(unsafe.Add(a, _consts[82]))
	cB = base.B2i32(1073741823 < uint64(bP))
	if cB != 0 {
		a5 = cB
		aG = bP
		goto as
	}
	cC = 1
	w = base.I32_wrap_i64(bP)<<(uint(cC)%32) | cC
	goto b
at:
	m.StepsLeft = b - 1
	e6 = Fn3183(m, aG)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = a5
		i = c
		j = a3
		k = g
		l = t
		n = a4
		o = d
		p = f
		r = aG
		q = 11
		goto a
	}
	a6 = e6
	goto au
aw:
	dd = *(*int64)(unsafe.Add(a, _consts[82]))
	as = base.B2i32(1073741823 < uint64(dd))
	L = dd
	goto ax
az:
	m.StepsLeft = b - 1
	fc = Fn3183(m, L)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		h = S
		i = c
		j = as
		k = g
		l = t
		n = ab
		o = d
		p = f
		r = L
		q = 12
		goto a
	}
	cF = fc
	goto aA
aB:
	m.StepsLeft = b - 1
	ff = Fn4667(m, S, d, at)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		h = S
		i = c
		j = at
		k = g
		l = t
		n = ab
		o = d
		p = f
		r = L
		q = 13
		goto a
	}
	cG = ff
	goto aC
aD:
	cH = base.B2i32(c != f)
	if c != f {
		T = S
		I = c
		cM = cH
		ac = ab
		bQ = L
		goto aK
	}
	cI = cH
	goto aE
aG:
	au = *(*int32)(unsafe.Add(a, _consts[83]))
	cK = base.B2i32(1073741823 < uint32(au))
	if cK != 0 {
		a9 = au
		ba = cK
		aH = base.I64_extend_i32_u(au)
		goto aH
	}
	cL = 1
	w = au<<(uint(cL)%32) | cL
	goto b
aI:
	m.StepsLeft = b - 1
	fk = Fn3183(m, aH)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = a9
		i = ba
		j = a7
		k = g
		l = t
		n = a8
		o = d
		p = f
		r = aH
		q = 14
		goto a
	}
	bb = fk
	goto aJ
aL:
	cN = *(*int32)(unsafe.Add(a, _consts[83]))
	ad = cN
	U = base.B2i32(1073741823 < uint32(cN))
	goto aM
aN:
	cO = 1
	if U == 0 {
		aJ = bQ
		av = ad<<(uint(cO)%32) | cO
		goto aR
	}
	aI = base.I64_extend_i32_u(ad)
	goto aO
aP:
	m.StepsLeft = b - 1
	fq = Fn3183(m, aI)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		h = T
		i = I
		j = ad
		k = g
		l = U
		n = ac
		o = d
		p = f
		r = aI
		q = 15
		goto a
	}
	cP = fq
	goto aQ
aS:
	m.StepsLeft = b - 1
	ft = Fn4667(m, T, f, av)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		h = T
		i = I
		j = av
		k = g
		l = U
		n = ac
		o = d
		p = f
		r = aJ
		q = 16
		goto a
	}
	cQ = ft
	goto aT
aU:
	cR = base.B2i32(I != g)
	if I != g {
		af = T
		aw = I
		cX = cR
		cY = U
		ax = ac
		bR = aJ
		goto a1
	}
	cS = cR
	goto aV
aX:
	fx = *(*int32)(unsafe.Add(a, _consts[84]))
	fy = *(*int32)(unsafe.Add(a, _consts[85]))
	if fy != 0 {
		goto bP
	}
	ae = 0
bQ:
	cV = base.B2i32(1073741823 < uint32(ae))
	if cV == 0 {
		goto bR
	}
	bf = ae
	bg = cV
	aK = base.I64_extend_i32_u(ae)
	goto aY
bP:
	ae = fx
	goto bQ
bR:
	cW = 1
	w = ae<<(uint(cW)%32) | cW
	goto b
aZ:
	m.StepsLeft = b - 1
	fA = Fn3183(m, aK)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		h = bf
		i = bg
		j = bc
		k = g
		l = bd
		n = be
		o = d
		p = f
		r = aK
		q = 17
		goto a
	}
	bh = fA
	goto a0
a2:
	fE = *(*int32)(unsafe.Add(a, _consts[84]))
	fF = *(*int32)(unsafe.Add(a, _consts[85]))
	if fF != 0 {
		goto bS
	}
	bi = 0
bT:
	ag = bi
	ah = base.B2i32(1073741823 < uint32(bi))
	goto a3
bS:
	bi = fE
	goto bT
a4:
	cZ = 1
	if ah == 0 {
		bS = bR
		ay = ag<<(uint(cZ)%32) | cZ
		goto a8
	}
	aL = base.I64_extend_i32_u(ag)
	goto a5
a6:
	m.StepsLeft = b - 1
	fI = Fn3183(m, aL)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		h = af
		i = aw
		j = ag
		k = g
		l = ah
		n = ax
		o = d
		p = f
		r = aL
		q = 18
		goto a
	}
	c0 = fI
	goto a7
a9:
	m.StepsLeft = b - 1
	fL = Fn4667(m, af, g, ay)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = af
		i = aw
		j = ay
		k = g
		l = ah
		n = ax
		o = d
		p = f
		r = bS
		q = 19
		goto a
	}
	goto ba
bc:
	if A == 2 {
		w = bj
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = 0
	fP = m.G0
	bn = fP - 16
	if A == ai {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if fQ&31 != 20 {
		goto d
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bs = fR
h:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs
	aB = fO
	goto bd
d:
	if 44799 < uint32(A) {
		goto bU
	}
	c1 = 8
bV:
	az = int32(uint32(A) >> (uint(c1) % 32))
	if az == 0 {
		br = ai
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(fS) <= uint32(az) {
		br = ai
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = bo
	c2 = bo + 20
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bo+16))))
	if fT&1 == 0 {
		goto bW
	}
	bp = c2
bX:
	c3 = int32(uint32(az) >> 9)
	fV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(fV) <= uint32(c3) {
		aA = ai
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(fW+c3<<2)))
	if bq == 0 {
		aA = ai
		goto j
	}
	c4 = bq + 20
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bq+16))))
	if fX&1 != 0 {
		goto bY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = fY
bZ:
	aA = c5 + az&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bn + 12
	if aA == 0 {
		goto b0
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	br = fZ
i:
	bs = br
	goto h
bU:
	c1 = 12
	goto bV
bW:
	fU = *(*int32)(unsafe.Add(a, uint32(c2)))
	bp = fU
	goto bX
bY:
	c5 = c4
	goto bZ
b0:
	bs = 0
	goto h
be:
	m.StepsLeft = b - 1
	Fn3887(m, aB, 16992664, Y)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		h = aB
		i = A
		j = bk
		k = g
		l = bl
		n = bm
		o = d
		p = f
		r = bT
		q = 20
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	f4 = Fn3183(m, aM)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = bt
		i = bu
		j = bv
		k = g
		l = bw
		n = bx
		o = d
		p = f
		r = aM
		q = 21
		goto a
	}
	by = f4
	goto bj
bl:
	c6 = 1
	m.StepsLeft = b - 1
	Fn8492(m, aC, 0, c6)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == c6 {
		h = aC
		i = bz
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		p = bF
		r = bU
		q = 22
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	bW = *(*int64)(unsafe.Add(a, _consts[80]))
	c7 = base.B2i32(1073741823 < uint64(bW))
	if c7 != 0 {
		bO = c7
		bX = bW
		goto bp
	}
	c8 = 1
	w = base.I32_wrap_i64(bW)<<(uint(c8)%32) | c8
	goto b
bq:
	m.StepsLeft = b - 1
	gc = Fn3183(m, bX)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		h = bO
		i = bH
		j = bI
		k = bJ
		l = bK
		n = bL
		o = bM
		p = bN
		r = bX
		q = 23
		goto a
	}
	c9 = gc
	goto br
bs:
	m.G0 = Y + 16
	m.StepsLeft = b
	return w
}
func Fn9230(m *base.Module, l0 int32, l1 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, eg, eh, ei, ej, ek, D, el, em, en, eo, ep, eq, er, es, et int32
	var eu, r, cJ, cK, bC, bD, cL, O, P, K, Q, ev, ew, ex, ey, ez int32
	var eA, eB, c, eC, eD, cM, B, Z, F, eE, cN, bE, eF, cO, eG, eH int32
	var bF, eI, eJ, aW, cP, eK, cQ, eL, eM, eN, aX, cR, eO, eP, eQ, eR int32
	var aY, eS, eT, cS, eU, eV, eW, eX, cT, cU, cV, cW, cX, bG, aa, L int32
	var eY, eZ, e0, aZ, e1, e2, e3, a0, e4, e5, e6, e7, cY, e8, cZ, c0 int32
	var a1, c1, e9, a2, bH, a3, a4, bI, c2, G, a5, fa, aD, R, bJ, fb int32
	var fc, c3, bK, bL, bM, bN, fd, c4, fe, ff, fg, fh, fi, fj, fk, c5 int32
	var fl, fm, fn, fo, fp, fq, fr, c6, fs, ft, aq, bO, fu, c7, fv, fw int32
	var fx, fy, fz, fA, fB, fC, c8, fD, fE, fF, fG, fH, fI, fJ, a6, c9 int32
	var da, db, fK, dc, dd, de, ar, s, u, fL, df, N, t, a7, fM, dg int32
	var aE, fN, fO, fP, fQ, fR, a8, a9, fS, fT, fU, I, C, bP, fV, fW int32
	var dh, y, di, dj, fX, fY, fZ, ah, f0, f1, f2, f3, f4, S, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ab, bQ, ai, dk, ba, bb, bR, as, at int32
	var ge, gf, gg, gh, gi, gj, gk, bS, gl, aF, gm, bc, dl, dm, aj, bd int32
	var ac, au, gn, gp, dn, bT, be, bU, do, dp, gq, aG, bf, bg, gr, dq int32
	var gs, gt, bV, gu, bh, bW, bX, bY, gv, bZ, b0, b1, b2, b3, b4, gw int32
	var b5, b6, b7, b8, b9, ca, gx, dr, gy, gz, ds, dt, du, dv, dw, dx int32
	var dy, gA, gB, gC, gD, gE, gF, T, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var dz, gO, H, dA, gP, gQ, gR, aH, gS, ak, gT, gU, gV, gW, gX, U int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, ad, cb, al, dB, bi, bj, cc int32
	var av, aw, g7, g8, g9, ha, hb, hc, hd, cd, he, aI, hf, bk, dC, dD int32
	var am, bl, ae, ax, hg, hh, dE, ce, bm, cf, dF, dG, hi, aJ, bn, bo int32
	var hj, dH, hk, hl, cg, hm, bp, ch, ci, cj, hn, ck, cl, cm, cn, co int32
	var cp, ho, cq, cr, cs, ct, cu, cv, hp, dI, hq, hr, dJ, dK, dL, dM int32
	var dN, dO, dP, hs, ht, hu, hv, hw, hx, V, hy, hz, hA, hB, hC, hD int32
	var hE, dQ, hF, aK, hG, hH, hI, hJ, hK, bq, hL, aL, hM, hN, hO, cw int32
	var hP, hQ, cx, hR, hS, hT, dR, br, hU, hV, hW, dS, dT, an, bs, hX int32
	var hY, bt, hZ, h0, dU, h1, dV, dW, h2, bu, bv, h3, h4, h5, cy, h6 int32
	var h7, h8, d, e, f, g, h, i, j, k, h9, ia, ib, ic, id, ie int32
	var E, ig, ih, ii int32
	var aM, ij, ik, il, im, in, dX, dY, dZ, W, ao, cz, d0, d1, ap, X int64
	var ay, cA, d2, d3, d4, aN, af, az, io, aO, ip, aP, bw, iq, cB, cC int64
	var d5, d6, cD, d7, cE, cF, d8, aQ, aR, bx, aA, ag, aS, aT, aB, by int64
	var bz, aU, aC, bA, d9, ea, cG, eb, v, w, x, Y, bB, aV, ir, ec int64
	var ed, cH, cI, ee, ef, z, A, l, n, o, p, q int64
	_, _ = eX, fv
	J = 0
	aM = 0
	eg = m.G1
	if eg == 2 {
		goto p
	}
	r = l0
	cJ = J
	cK = J
	bC = J
	bD = J
	cL = J
	O = J
	P = J
	K = J
	Q = J
	dX = aM
	dY = aM
	dZ = aM
	W = aM
	ao = aM
q:
	ev = m.G1
	if ev == 2 {
		goto r
	}
	c = J
s:
	eC = m.G1
	if eC == 0 {
		goto t
	}
	B = cJ
	Z = cK
	F = cL
	ap = dX
	X = dY
	ay = dZ
u:
	eE = m.G1
	if eE == 0 {
		goto v
	}
	bE = bC
w:
	eF = m.G1
	cO = 0
	if base.B2i32(eF == cO)|base.B2i32(c == cO) != 0 {
		goto x
	}
y:
	eH = m.G1
	if eH == 0 {
		goto b
	}
	bF = bE
d:
	eI = m.G1
	eJ = m.G1
	if eJ != 0 {
		goto z
	}
	aW = base.B2i32(0 <= ap)
A:
	if aW != 0 {
		goto B
	}
	cP = 1
C:
	if cP != 0 {
		goto D
	}
E:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto F
	}
	aX = base.B2i32(B != 2047)
G:
	if aX != 0 {
		goto H
	}
	cR = 1
I:
	if cR != 0 {
		goto J
	}
K:
	eR = m.G1
	if eR != 0 {
		goto L
	}
	aY = base.B2i32(X != 0)
M:
	eS = m.G1
	if eS == 0 {
		goto N
	}
O:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(c == 3) != 0 {
		goto P
	}
Q:
	eV = m.G1
	if eV == 0 {
		goto b
	}
e:
	eW = m.G1
	if eW == 0 {
		goto R
	}
	bG = B
	aa = Z
	L = aY
	aN = ap
	af = X
	az = ay
S:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 4) != 0 {
		goto T
	}
	aO = ao
U:
	e0 = m.G1
	if e0 != 0 {
		goto V
	}
	aZ = F + 31
W:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(c == 5) != 0 {
		goto X
	}
	aP = aN
Y:
	e3 = m.G1
	if e3 == 0 {
		goto Z
	}
	a0 = aZ
	bw = az
aa:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(c == 6) != 0 {
		goto ab
	}
	cB = W
ac:
	e6 = m.G1
	if e6 == 0 {
		goto ad
	}
	bI = a0
	c2 = aa
	G = L
	a5 = P
	cG = aP
	eb = af
	v = bw
	w = cB
	x = aO
ae:
	fa = m.G1
	if fa == 0 {
		goto af
	}
	bK = bI
	bL = c2
	bM = O
	bN = Q
	cH = cG
	cI = eb
ag:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 7) != 0 {
		goto ah
	}
ai:
	fJ = m.G1
	if fJ == 0 {
		goto aj
	}
	a6 = bK
	c9 = bL
	da = bM
	db = bN
	ee = cH
	ef = cI
ak:
	fK = m.G1
	if fK == 0 {
		goto al
	}
	dc = c9
	dd = da
am:
	de = a6
	ar = dc
	s = dd
	u = db
	z = ee
	A = ef
an:
	fL = m.G1
	if fL == 0 {
		goto ao
	}
	N = de
	t = a5
	a7 = K
ap:
	fM = m.G1
	if fM == 0 {
		goto aq
	}
	aE = a7
ar:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(c == 8) != 0 {
		goto as
	}
at:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(c == 9) != 0 {
		goto au
	}
av:
	fR = m.G1
	if fR == 0 {
		goto aw
	}
	a8 = N
	a9 = ar
ax:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(c == 10) != 0 {
		goto ay
	}
az:
	fU = m.G1
	if fU == 0 {
		goto b
	}
	I = a8
	C = a9
	bP = aE
f:
	fV = m.G1
	fW = m.G1
	if fW != 0 {
		goto aA
	}
	dh = I - 1
	y = dh
	di = base.B2i32(14 < uint32(dh))
aB:
	if di != 0 {
		goto aC
	}
	dj = 1
aD:
	if dj != 0 {
		goto aE
	}
aF:
	gN = m.G1
	dz = 3
	gO = m.G1
	if gO != 0 {
		goto aG
	}
	H = base.B2i32(uint32(dz) < uint32(I+dz))
aH:
	if H != 0 {
		goto aI
	}
	dA = 1
aJ:
	if dA != 0 {
		goto aK
	}
	dQ = I
aL:
	hF = m.G1
	if hF != 0 {
		goto aM
	}
	aK = u & 255
aN:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(c == 17) != 0 {
		goto aO
	}
aP:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(c == 18) != 0 {
		goto aQ
	}
aR:
	hK = m.G1
	if hK != 0 {
		goto aS
	}
	bq = base.B2i32(uint32(t) < 2)
aT:
	hL = m.G1
	if hL == 0 {
		goto aU
	}
	aL = bq
aV:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(c == 19) != 0 {
		goto aW
	}
aX:
	hO = m.G1
	if hO == 0 {
		cx = aL
		goto aY
	}
	cw = aL
aZ:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(c == 20) != 0 {
		goto a0
	}
a1:
	cx = cw
aY:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(c == 21) != 0 {
		goto a2
	}
a3:
	hT = m.G1
	if hT == 0 {
		goto a4
	}
	br = cx
a5:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(c == 22) != 0 {
		goto a6
	}
a7:
	hW = m.G1
	if hW == 0 {
		goto a8
	}
	an = br
	bs = C
a9:
	hX = m.G1
	if hX == 0 {
		goto ba
	}
	bt = bs
bb:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(c == 23) != 0 {
		goto bc
	}
bd:
	dU = bt
be:
	h1 = m.G1
	if h1 == 0 {
		goto bf
	}
	bu = dU
	bv = H
bg:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(c == 24) != 0 {
		goto bh
	}
bi:
	h5 = m.G1
	if h5 == 0 {
		goto bj
	}
	cy = an
bk:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(c == 25) != 0 {
		goto bl
	}
b:
	h8 = m.G1
	if h8 == 0 {
		goto bm
	}
bn:
	m.StepsLeft = b
	return
p:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 80
	ek = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	em = *(*int32)(unsafe.Add(a, uint32(D)+4))
	en = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ij = *(*int64)(unsafe.Add(a, uint32(D)+16))
	ik = *(*int64)(unsafe.Add(a, uint32(D)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(D)+32))
	eq = *(*int32)(unsafe.Add(a, uint32(D)+36))
	il = *(*int64)(unsafe.Add(a, uint32(D)+40))
	er = *(*int32)(unsafe.Add(a, uint32(D)+48))
	es = *(*int32)(unsafe.Add(a, uint32(D)+52))
	im = *(*int64)(unsafe.Add(a, uint32(D)+56))
	in = *(*int64)(unsafe.Add(a, uint32(D)+64))
	et = *(*int32)(unsafe.Add(a, uint32(D)+72))
	eu = *(*int32)(unsafe.Add(a, uint32(D)+76))
	r = el
	cJ = em
	cK = en
	bC = eo
	bD = eu
	cL = ep
	O = eq
	P = er
	K = es
	Q = et
	dX = ij
	dY = ik
	dZ = il
	W = im
	ao = in
	goto q
a:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = k
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = i
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = bD
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 80
	m.StepsLeft = b
	return
r:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	c = eB
	goto s
t:
	eD = m.G0
	cM = eD - 32
	m.G0 = cM
	cz = base.I64_reinterpret_f64(l1)
	d0 = int64(uint64(cz) >> 52)
	d1 = cz & 4503599627370495
	B = base.I32_wrap_i64(d0) & 2047
	Z = base.B2i32(d1 == 0)
	F = cM
	ap = cz
	X = d1
	ay = d0
	goto u
v:
	if Z != 0 {
		bF = bC
		goto d
	}
	cN = base.B2i32(B != 2047)
	if B != 2047 {
		bF = cN
		goto d
	}
	bE = cN
	goto w
x:
	m.StepsLeft = b - 1
	Fn9079(m, r, 16921240, 3)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		d = B
		e = Z
		f = bE
		g = O
		h = P
		i = K
		j = Q
		l = ap
		n = X
		o = ay
		p = W
		q = ao
		k = 0
		goto a
	}
	goto y
z:
	aW = bF
	goto A
B:
	cP = eI
	goto C
D:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 1) != 0 {
		goto bo
	}
bp:
	goto E
bo:
	m.StepsLeft = b - 1
	Fn9085(m, r, 45)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	eL = m.G1
	if eL == cQ {
		d = B
		e = Z
		f = aW
		g = O
		h = P
		i = K
		j = Q
		l = ap
		n = X
		o = ay
		p = W
		q = ao
		k = cQ
		goto a
	}
	goto bp
F:
	aX = aW
	goto G
H:
	cR = eM
	goto I
J:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 2) != 0 {
		goto bq
	}
br:
	eQ = m.G1
	if eQ == 0 {
		goto b
	}
	goto K
bq:
	m.StepsLeft = b - 1
	Fn9079(m, r, 16777933, 8)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		d = B
		e = Z
		f = aX
		g = O
		h = P
		i = K
		j = Q
		l = ap
		n = X
		o = ay
		p = W
		q = ao
		k = 2
		goto a
	}
	goto br
L:
	aY = aX
	goto M
N:
	if aY != 0 {
		goto e
	}
	if B != 0 {
		goto e
	}
	goto O
P:
	cS = 3
	m.StepsLeft = b - 1
	Fn9079(m, r, 16948328, cS)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		d = B
		e = Z
		f = aY
		g = O
		h = P
		i = K
		j = Q
		l = ap
		n = X
		o = ay
		p = W
		q = ao
		k = cS
		goto a
	}
	goto Q
R:
	if B != 0 {
		goto bs
	}
	cA = X
bt:
	d2 = cA << 2
	eX = base.B2i32(1 < uint32(B))
	if 1 < uint32(B) {
		goto bu
	}
	d3 = -2
bv:
	if Z != 0 {
		goto bw
	}
	d4 = -2
bx:
	if 1 < uint32(B) {
		goto by
	}
	cT = 1
bz:
	cU = 1077
	cV = cT - cU
	if uint32(B) < uint32(cU) {
		goto bA
	}
	cW = 0
bB:
	cX = base.I32_div_s(cV*78913+cW, int32(262144))
	bG = cX
	aa = cV
	L = cX - 1
	aN = d2 + d4
	af = cA
	az = d2
	goto S
bs:
	cA = X | 4503599627370496
	goto bt
bu:
	d3 = -1
	goto bv
bw:
	d4 = d3
	goto bx
by:
	cT = B
	goto bz
bA:
	cW = -262143
	goto bB
T:
	m.StepsLeft = b - 1
	io = Fn9231(m, aN, aa, L, F)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		d = bG
		e = aa
		f = L
		g = O
		h = P
		i = K
		j = Q
		l = aN
		n = af
		o = az
		p = W
		q = ao
		k = 4
		goto a
	}
	aO = io
	goto U
V:
	aZ = bG
	goto W
X:
	m.StepsLeft = b - 1
	ip = Fn9231(m, az, aa, L, aZ)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		d = aZ
		e = aa
		f = L
		g = O
		h = P
		i = K
		j = Q
		l = aN
		n = af
		o = az
		p = W
		q = aO
		k = 5
		goto a
	}
	aP = ip
	goto Y
Z:
	a0 = F + 30
	bw = az | 2
	goto aa
ab:
	m.StepsLeft = b - 1
	iq = Fn9231(m, bw, aa, L, a0)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		d = a0
		e = aa
		f = L
		g = O
		h = P
		i = K
		j = Q
		l = aP
		n = af
		o = bw
		p = W
		q = aO
		k = 6
		goto a
	}
	cB = iq
	goto ac
ad:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cC = 1
	d5 = aO + base.I64_extend_i32_u(e7|base.I32_wrap_i64(af))&cC
	d6 = 10
	cD = base.I64_div_u_s(d5+9, d6)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+30)))
	d7 = cB - base.I64_extend_i32_u(cY|base.B2i32(af&cC == 0)^-1)&cC
	cE = base.I64_div_u_s(d7, d6)
	if uint64(cE) < uint64(cD) {
		a3 = cY
		a4 = L
		aB = aP
		by = af
		bz = cD
		aU = d5
		aC = d7
		bA = cE
		goto c
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+31)))
	cZ = e8
	c0 = L
	cF = aP
	d8 = 0
	aQ = cD
	aR = cE
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = c0 + 1
	c1 = base.B2i32(d8 != 0) | cZ
	bx = 10
	aA = base.I64_div_u_s(cF, bx)
	ag = cF - aA*bx
	aS = base.I64_div_u_s(aQ+9, bx)
	aT = base.I64_div_u_s(aR, bx)
	if uint64(aS) <= uint64(aT) {
		cZ = c1
		c0 = a1
		cF = aA
		d8 = ag
		aQ = aS
		aR = aT
		goto bC
	}
	e9 = base.B2i32(5 < uint64(ag))
	if 5 < uint64(ag) {
		bH = e9
		goto g
	}
	a2 = base.B2i32(ag != 5)
	if ag != 5 {
		a3 = a2
		a4 = a1
		aB = aA
		by = ag
		bz = aS
		aU = aQ
		aC = aR
		bA = aT
		goto c
	}
	if c1&1 != 0 {
		bH = a2
		goto g
	}
	if aA&1 == 0 {
		a3 = a2
		a4 = a1
		aB = aA
		by = ag
		bz = aS
		aU = aQ
		aC = aR
		bA = aT
		goto c
	}
	bH = a2
g:
	a3 = bH
	a4 = a1
	aB = aA + 1
	by = ag
	bz = aS
	aU = aQ
	aC = aR
	bA = aT
c:
	if uint64(aB) < uint64(aC) {
		goto bD
	}
	d9 = aC
bE:
	if uint64(aB) < uint64(aU) {
		goto bF
	}
	ea = d9
bG:
	bI = F + 18
	c2 = a3
	G = a4
	a5 = F + 17
	cG = ea
	eb = by
	v = bz
	w = aC
	x = bA
	goto ae
bD:
	d9 = aB
	goto bE
bF:
	ea = aU
	goto bG
af:
	aD = bI
	Y = cG
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = aD - 2
	bB = 10
	aV = base.I64_div_u_s(Y, bB)
	bJ = base.I32_wrap_i64(Y-aV*bB) | 48
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bJ)
	fb = base.B2i32(uint64(Y) < uint64(bB))
	if uint64(Y) < uint64(bB) {
		a6 = aD
		c9 = R
		da = fb
		db = bJ
		ee = Y
		ef = aV
		goto ak
	}
	fc = base.B2i32(uint32(R) <= uint32(F))
	if uint32(R) <= uint32(F) {
		goto bI
	}
	ir = base.I64_rem_u_s(aV, int64(10))
	c3 = base.I32_wrap_i64(ir) | 48
	*(*uint8)(unsafe.Add(a, uint32(aD-3))) = uint8(c3)
	ec = 100
	ed = base.I64_div_u_s(Y, ec)
	if base.B2i32(uint64(Y) < uint64(ec)) == 0 {
		aD = R
		Y = ed
		goto bH
	}
	de = R
	ar = R
	s = R - 1
	u = c3
	z = ed
	A = aV
	goto an
bI:
	bK = aD
	bL = R
	bM = fc
	bN = bJ
	cH = Y
	cI = aV
	goto ag
ah:
	c4 = 0
	fe = m.G1
	if fe == 2 {
		goto bJ
	}
	c5 = c4
bK:
	fl = m.G1
	if fl == 2 {
		goto bL
	}
	c6 = c4
bM:
	fs = m.G1
	if fs == 0 {
		goto bN
	}
	bO = c5
bO:
	fu = m.G1
	c7 = 0
	if base.B2i32(fu == c7)|base.B2i32(c6 == c7) != 0 {
		goto bP
	}
bQ:
	fx = m.G1
	if fx == 0 {
		goto bR
	}
bS:
	fI = m.G1
	if fI == 1 {
		d = bK
		e = bL
		f = G
		g = bM
		h = a5
		i = K
		j = bN
		l = cH
		n = cI
		o = v
		p = w
		q = x
		k = 7
		goto a
	}
	goto ai
bJ:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	c5 = fk
	goto bK
bT:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + c8
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bO
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + c8
	goto bS
bL:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	c6 = fr
	goto bM
bN:
	ft = m.G0
	aq = ft - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 555
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 16858418
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 16906969
	*(*int32)(unsafe.Add(a, uint32(aq))) = 16801554
	bO = aq
	goto bO
bP:
	m.StepsLeft = b - 1
	fv = Fn9710(m, 18698112, 17008085, bO)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bT
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dc = a6 - 1
	dd = a6 - 2
	goto am
ao:
	df = a5 - s
	N = df + G
	t = df
	a7 = base.B2i32(0 <= G)
	goto ap
aq:
	if a7 != 0 {
		I = N
		C = ar
		bP = a7
		goto f
	}
	dg = base.B2i32(N <= 0)
	if N <= 0 {
		I = N
		C = ar
		bP = dg
		goto f
	}
	aE = dg
	goto ar
as:
	m.StepsLeft = b - 1
	Fn9079(m, r, s, N)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		d = N
		e = ar
		f = G
		g = s
		h = t
		i = aE
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 8
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn9085(m, r, 46)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		d = N
		e = ar
		f = G
		g = s
		h = t
		i = aE
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 9
		goto a
	}
	goto av
aw:
	a8 = N + s
	a9 = 0 - G
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn9079(m, r, a8, a9)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		d = a8
		e = a9
		f = G
		g = s
		h = t
		i = aE
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 10
		goto a
	}
	goto az
aA:
	y = bP
	di = bD
	goto aB
aC:
	dj = fV
	goto aD
aE:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 11) != 0 {
		goto bU
	}
bV:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(c == 12) != 0 {
		goto bW
	}
bX:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(c == 13) != 0 {
		goto bY
	}
bZ:
	gM = m.G1
	if gM == 0 {
		goto b
	}
	goto aF
bU:
	m.StepsLeft = b - 1
	Fn9079(m, r, s, t)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		d = I
		e = C
		f = G
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 11
		goto a
	}
	goto bV
bW:
	ah = 0
	f0 = m.G1
	if f0 == 2 {
		goto b0
	}
	ab = r
	bQ = 48
	ai = G
	dk = ah
	ba = ah
	bb = ah
	bR = ah
	as = ah
	at = ah
b1:
	ge = m.G1
	if ge == 2 {
		goto b2
	}
	bS = ah
b3:
	gl = m.G1
	if gl != 0 {
		goto b4
	}
	aF = base.B2i32(ai == 0)
b5:
	gm = m.G1
	if gm == 0 {
		goto b6
	}
	aj = aF
	bd = ba
	ac = bb
	au = bR
b7:
	gn = m.G1
	if gn == 0 {
		goto b8
	}
	aG = bd
	bf = as
	bg = at
b9:
	gr = m.G1
	dq = 0
	if base.B2i32(gr == dq)|base.B2i32(bS == dq) != 0 {
		goto ca
	}
	bV = aj
cb:
	gu = m.G1
	if gu == 0 {
		goto cc
	}
cd:
	bh = bV
	bW = aG
	bX = bf
	bY = bg
ce:
	gv = m.G1
	if gv == 0 {
		goto cf
	}
cg:
	bZ = bh
	b0 = bW
	b1 = ac
	b2 = au
	b3 = bX
	b4 = bY
h:
	gw = m.G1
	if gw == 0 {
		goto i
	}
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	ca = b4
j:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(bS == 1) != 0 {
		goto ch
	}
ci:
	gz = m.G1
	if gz == 0 {
		goto cj
	}
i:
	gJ = m.G1
	if gJ == 1 {
		d = I
		e = C
		f = G
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 12
		goto a
	}
	goto bX
b0:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 36
	f4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(S)))
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(S)+28))
	gc = *(*int32)(unsafe.Add(a, uint32(S)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ab = f5
	bQ = gd
	ai = f6
	dk = f7
	ba = f8
	bb = f9
	bR = ga
	as = gb
	at = gc
	goto b1
k:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dy
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ab
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = dv
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = dw
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = dx
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 36
	goto i
b2:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bS = gk
	goto b3
b4:
	aF = dk
	goto b5
b6:
	if aF != 0 {
		bZ = aF
		b0 = ba
		b1 = bb
		b2 = bR
		b3 = as
		b4 = at
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(bc^-1) < uint32(ai) {
		b5 = aF
		b6 = ba
		b7 = bb
		b8 = bc
		b9 = as
		ca = at
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	dm = ai + bc
	aj = dl
	bd = base.B2i32(uint32(dl) < uint32(dm))
	ac = dm
	au = bc
	goto b7
b8:
	if bd == 0 {
		goto ck
	}
	dn = 1
	if uint32(aj) <= uint32(dn) {
		goto cl
	}
	bT = aj
cm:
	if 2 <= uint32(ac) {
		goto cn
	}
	do = bT
co:
	dp = ab + 8
	gq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aG = do
	bf = gq
	bg = dp
	goto b9
ck:
	gp = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	bh = gp
	bW = bd
	bX = as
	bY = at
	goto ce
cl:
	bT = dn
	goto cm
cn:
	be = bT
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be < 0 {
		b5 = aj
		b6 = be
		b7 = ac
		b8 = au
		b9 = as
		ca = at
		goto j
	}
	bU = be << 1
	if uint32(bU) < uint32(ac) {
		be = bU
		goto cp
	}
	do = bU
	goto co
ca:
	m.StepsLeft = b - 1
	gs = Fn4501(m, bf, aG, aj)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		ds = aj
		dt = aG
		du = ac
		dv = au
		dw = bf
		dx = bg
		dy = 0
		goto k
	}
	bV = gs
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = aG
	*(*int32)(unsafe.Add(a, uint32(bg))) = bV
	goto cd
cf:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ai == 0 {
		bZ = bh
		b0 = bW
		b1 = ac
		b2 = au
		b3 = bX
		b4 = bY
		goto h
	}
	base.MemoryFill(m, bh+au, bQ, ai)
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn9068(m)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gy = m.G1
	if gy == dr {
		ds = b5
		dt = b6
		du = b7
		dv = b8
		dw = b9
		dx = ca
		dy = dr
		goto k
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	Fn9079(m, r, 16948329, 2)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		d = I
		e = C
		f = G
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 13
		goto a
	}
	goto bZ
aG:
	H = G
	goto aH
aI:
	dA = gN
	goto aJ
aK:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(c == 14) != 0 {
		goto cq
	}
cr:
	gR = m.G1
	if gR != 0 {
		goto cs
	}
	aH = 0 - I
ct:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(c == 15) != 0 {
		goto cu
	}
cv:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(c == 16) != 0 {
		goto cw
	}
cx:
	hE = m.G1
	if hE == 0 {
		goto b
	}
	dQ = aH
	goto aL
cq:
	m.StepsLeft = b - 1
	Fn9079(m, r, 16954357, 2)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		d = I
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 14
		goto a
	}
	goto cr
cs:
	aH = I
	goto ct
cu:
	ak = 0
	gT = m.G1
	if gT == 2 {
		goto cy
	}
	ad = r
	cb = 48
	al = aH
	dB = ak
	bi = ak
	bj = ak
	cc = ak
	av = ak
	aw = ak
cz:
	g7 = m.G1
	if g7 == 2 {
		goto cA
	}
	cd = ak
cB:
	he = m.G1
	if he != 0 {
		goto cC
	}
	aI = base.B2i32(al == 0)
cD:
	hf = m.G1
	if hf == 0 {
		goto cE
	}
	am = aI
	bl = bi
	ae = bj
	ax = cc
cF:
	hg = m.G1
	if hg == 0 {
		goto cG
	}
	aJ = bl
	bn = av
	bo = aw
cH:
	hj = m.G1
	dH = 0
	if base.B2i32(hj == dH)|base.B2i32(cd == dH) != 0 {
		goto cI
	}
	cg = am
cJ:
	hm = m.G1
	if hm == 0 {
		goto cK
	}
cL:
	bp = cg
	ch = aJ
	ci = bn
	cj = bo
cM:
	hn = m.G1
	if hn == 0 {
		goto cN
	}
cO:
	ck = bp
	cl = ch
	cm = ae
	cn = ax
	co = ci
	cp = cj
l:
	ho = m.G1
	if ho == 0 {
		goto m
	}
	cq = ck
	cr = cl
	cs = cm
	ct = cn
	cu = co
	cv = cp
n:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(cd == 1) != 0 {
		goto cP
	}
cQ:
	hr = m.G1
	if hr == 0 {
		goto cR
	}
m:
	hB = m.G1
	if hB == 1 {
		d = aH
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 15
		goto a
	}
	goto cv
cy:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 36
	gX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(U)))
	gZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(U)+24))
	g4 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	g5 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	g6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ad = gY
	cb = g6
	al = gZ
	dB = g0
	bi = g1
	bj = g2
	cc = g3
	av = g4
	aw = g5
	goto cz
o:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = dP
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ad
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = dL
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = dM
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = dN
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = dO
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 36
	goto m
cA:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	cd = hd
	goto cB
cC:
	aI = dB
	goto cD
cE:
	if aI != 0 {
		ck = aI
		cl = bi
		cm = bj
		cn = cc
		co = av
		cp = aw
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bk^-1) < uint32(al) {
		cq = aI
		cr = bi
		cs = bj
		ct = bk
		cu = av
		cv = aw
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	dD = al + bk
	am = dC
	bl = base.B2i32(uint32(dC) < uint32(dD))
	ae = dD
	ax = bk
	goto cF
cG:
	if bl == 0 {
		goto cS
	}
	dE = 1
	if uint32(am) <= uint32(dE) {
		goto cT
	}
	ce = am
cU:
	if 2 <= uint32(ae) {
		goto cV
	}
	dF = ce
cW:
	dG = ad + 8
	hi = *(*int32)(unsafe.Add(a, uint32(dG)))
	aJ = dF
	bn = hi
	bo = dG
	goto cH
cS:
	hh = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	bp = hh
	ch = bl
	ci = av
	cj = aw
	goto cM
cT:
	ce = dE
	goto cU
cV:
	bm = ce
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm < 0 {
		cq = am
		cr = bm
		cs = ae
		ct = ax
		cu = av
		cv = aw
		goto n
	}
	cf = bm << 1
	if uint32(cf) < uint32(ae) {
		bm = cf
		goto cX
	}
	dF = cf
	goto cW
cI:
	m.StepsLeft = b - 1
	hk = Fn4501(m, bn, aJ, am)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		dJ = am
		dK = aJ
		dL = ae
		dM = ax
		dN = bn
		dO = bo
		dP = 0
		goto o
	}
	cg = hk
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bo))) = cg
	goto cL
cN:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if al == 0 {
		ck = bp
		cl = ch
		cm = ae
		cn = ax
		co = ci
		cp = cj
		goto l
	}
	base.MemoryFill(m, bp+ax, cb, al)
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn9068(m)
	a = m.M
	b = m.StepsLeft
	dI = 1
	hq = m.G1
	if hq == dI {
		dJ = cq
		dK = cr
		dL = cs
		dM = ct
		dN = cu
		dO = cv
		dP = dI
		goto o
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn9079(m, r, s, t)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		d = aH
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 16
		goto a
	}
	goto cx
aM:
	aK = dQ
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn9085(m, r, aK)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		d = aK
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 17
		goto a
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn9085(m, r, 46)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		d = aK
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 18
		goto a
	}
	goto aR
aS:
	bq = aK
	goto aT
aU:
	if bq != 0 {
		cw = bq
		goto aZ
	}
	aL = t - 1
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9079(m, r, C, aL)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		d = aL
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 19
		goto a
	}
	goto aX
a0:
	m.StepsLeft = b - 1
	Fn9085(m, r, 48)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		d = cw
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 20
		goto a
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn9085(m, r, 101)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		d = cx
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 21
		goto a
	}
	goto a3
a4:
	if y < 0 {
		goto cY
	}
	dR = 43
cZ:
	br = dR
	goto a5
cY:
	dR = 45
	goto cZ
a6:
	m.StepsLeft = b - 1
	Fn9085(m, r, br)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		d = br
		e = C
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 22
		goto a
	}
	goto a7
a8:
	dS = y >> 31
	dT = y ^ dS - dS
	an = dT
	bs = base.B2i32(dT < 100)
	goto a9
ba:
	if bs != 0 {
		dU = bs
		goto be
	}
	hY = base.I32_div_u_s(an, int32(100))
	bt = (hY + 48) & 255
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn9085(m, r, bt)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		d = an
		e = bt
		f = H
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 23
		goto a
	}
	goto bd
bf:
	dV = 10
	dW = base.I32_div_s(an, dV)
	h2 = base.I32_rem_s(dW, dV)
	bu = dW
	bv = (h2 + 48) & 255
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn9085(m, r, bv)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		d = an
		e = bu
		f = bv
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 24
		goto a
	}
	goto bi
bj:
	cy = (an - bu*10 + 48) & 255
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn9085(m, r, cy)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		d = cy
		e = bu
		f = bv
		g = s
		h = t
		i = y
		j = u
		l = z
		n = A
		o = v
		p = w
		q = x
		k = 25
		goto a
	}
	goto b
bm:
	m.G0 = F + 32
	goto bn
}
func Fn9242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, eb, ec, ed, ee, ef, B, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, e, ae, cL, cM, E, F, bc, Y, U, Z, aa, er, es, et int32
	var eu, ev, ew, ex, j, ey, ez, cN, eA, aB, c, eB, cO, bd, eC, cP int32
	var eD, eE, cQ, ap, d, eF, cR, aC, eG, cS, eH, eI, ah, eJ, aq, eK int32
	var cT, eL, cU, cV, aD, aE, h, n, k, eM, eN, eO, l, eP, aF, cW int32
	var be, cX, cY, cZ, c0, V, bf, c1, ar, eQ, eR, c2, eS, aG, c3, ai int32
	var Q, eT, as, eU, eV, eW, eX, eY, ab, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, at, aH, aI, bg, c4, c5, c6, c7, e7, e8, e9, fa, fb, fc, fd int32
	var c8, fe, bh, c9, ff, fg, fh, fi, fj, aJ, aK, bi, bj, bk, bl, fk int32
	var da, fl, fm, bm, fn, bn, bo, fo, db, fp, fq, fr, fs, ft, fu, ac int32
	var fv, fw, fx, fy, fz, aL, dc, dd, de, df, fA, aM, aj, af, fB, fC int32
	var fD, au, dg, dh, bp, bq, fE, fF, fG, di, dj, aN, br, aO, fH, dk int32
	var dl, dm, dn, aP, av, do, dp, fI, fJ, W, R, bs, fK, X, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, dq, f6, aw, aQ, aR, f7, f8, f9, dr, bt, ds, dt, bu int32
	var bv, bw, bx, by, ga, ax, bz, bA, aS, ag, bB, bC, du, aT, gb, ay int32
	var gc, gd, ge, ad, gf, dv, aU, gg, S, aV, G, f, aW, bD, aX, dw int32
	var bE, gh, H, i, dx, I, dy, gi, dz, gj, gk, dA, gl, gm, gn, dB int32
	var gp, gq, gr, dC, gs, gt, gu, dD, gv, gw, gx, dE, gy, gz, gA, dF int32
	var gB, gC, gD, bF, gE, gF, C, J, K, L, N, aY, aZ, bG, bH, bI int32
	var bJ, bK, gG, gH, gI, bL, bM, bN, bO, bP, bQ, bR, bS, bT, gJ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, gK, dG, gL, gM, gN, gO, gP, gQ int32
	var gR, dH, gS, gT, gU, gV, gW, gX, gY, dI, gZ, g0, ak, bU, g1, dJ int32
	var g2, g3, g4, g5, g6, g7, g8, g9, dK, ha, hb, hc, hd, he, hf, hg int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, hh, dL, hi, hj, hk, hl, hm int32
	var hn, ho, dM, hp, hq, hr, hs, ht, hu, hv, dN, hw, hx, al, b4, hy int32
	var dO, hz, hA, hB, hC, hD, hE, hF, hG, dP, hH, hI, hJ, hK, hL, hM int32
	var hN, b5, b6, b7, b8, b9, ca, cb, cc, cd, hO, dQ, hP, hQ, hR, hS int32
	var hT, hU, hV, dR, hW, hX, hY, hZ, h0, h1, h2, dS, h3, h4, am, ce int32
	var h5, dT, h6, h7, h8, h9, ia, ib, ic, id, dU, ie, ig, ih, ii, ij int32
	var ik, il, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, im, dV int32
	var in, io, ip, iq, ir, is, it, dW, iu, iv, iw, ix, iy, iz, iA, dX int32
	var iB, iC, an, cr, iD, dY, iE, iF, iG, iH, iI, iJ, iK, iL, dZ, iM int32
	var iN, iO, iP, iQ, iR, iS, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, iT, d0, iU, iV, iW, iX, iY, iZ, i0, d1, i1, i2, i3, i4 int32
	var i5, i6, i7, d2, i8, i9, cE, ja, d3, d4, jb, jc, jd, je, jf, jg int32
	var jh, ji, d5, jj, jk, jl, jm, jn, jo, jp, o, p, q, r, s, t int32
	var u, v, w, x, y, z, jq, jr, js, jt, ju, jv, D, jw, jx, jy int32
	var jz, a9, jA, az, aA, d6, T, jB, ao, ba, d7, jC, d8, d9, ea, g int64
	var O, cF, cG, bb, cH, cI, cJ, cK, A int64
	_, _, _, _, _ = g2, hz, h6, iE, jb
	P = 0
	eb = m.G1
	if eb == 2 {
		goto h
	}
	e = l0
	ae = l1
	cL = P
	cM = P
	E = P
	F = P
	bc = P
	Y = P
	U = P
	Z = P
	aa = P
	a9 = 0
i:
	er = m.G1
	if er == 2 {
		goto j
	}
	j = P
k:
	ey = m.G1
	if ey == 0 {
		goto l
	}
	aB = cL
	c = cM
m:
	eB = m.G1
	if aB != 0 {
		goto n
	}
	cO = 1
o:
	bd = 0
	eC = m.G1
	if base.B2i32(eC == bd)|base.B2i32(j == bd) != 0 {
		goto p
	}
	cP = bd
q:
	if cP != 0 {
		goto r
	}
s:
	eE = m.G1
	if eE == 0 {
		goto t
	}
	ap = aB
	d = bc
u:
	eF = m.G1
	if eF == 0 {
		goto v
	}
	aC = ae
	az = a9
w:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
y:
	eI = m.G1
	if eI == 0 {
		bL = aC
		bM = ap
		bN = E
		bO = F
		bP = d
		bQ = Y
		bR = U
		bS = Z
		bT = aa
		cG = az
		goto d
	}
	ah = aC
	aA = az
z:
	eJ = m.G1
	if eJ != 0 {
		goto A
	}
	aq = base.B2i32(uint32(d) < 49)
B:
	eK = m.G1
	if eK == 0 {
		goto C
	}
	aD = ah
	aE = aq
	h = Y
	n = Z
	k = aa
	T = aA
D:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	l = U
F:
	eP = m.G1
	if eP == 0 {
		goto G
	}
	cY = aD
	cZ = aE
	c0 = F
H:
	V = cY
	bf = cZ
	c1 = E
	ar = c0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = m.G1
	if eQ == 0 {
		goto J
	}
	ai = bf
	Q = c1
K:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
M:
	fz = m.G1
	if fz == 0 {
		goto N
	}
	dd = V
	de = ai
	df = ar
O:
	fA = m.G1
	if fA == 0 {
		goto P
	}
	aM = dd
	aj = de
	af = df
Q:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
S:
	fD = m.G1
	if fD == 0 {
		goto T
	}
	bp = aM
	bq = aj
	ao = T
U:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	fG = m.G1
	if fG == 0 {
		goto X
	}
	aN = bp
	br = bq
	aO = af
Y:
	fH = m.G1
	if fH == 0 {
		goto Z
	}
	dl = aN
	dm = Q
aa:
	dn = dl
	aP = br
	av = dm
	do = aO
	dp = d
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = m.G1
	if fI == 0 {
		goto ac
	}
	aw = dn
	aQ = do
	aR = dp
ad:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(j == 6) != 0 {
		goto ae
	}
af:
	f9 = m.G1
	if f9 == 0 {
		goto ag
	}
	ds = aP
	dt = av
ah:
	bu = aw
	bv = ds
	bw = dt
	bx = aQ
	by = aR
ai:
	ga = m.G1
	if ga == 0 {
		goto aj
	}
	ax = bu
	bz = bv
	bA = bw
	aS = bx
	ag = by
	bB = h
	bC = l
	du = n
	aT = k
	ba = ao
ak:
	gb = m.G1
	if gb != 0 {
		goto al
	}
	ay = ag * 14
am:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(j == 7) != 0 {
		goto an
	}
	ad = bB
ao:
	gf = m.G1
	if gf == 0 {
		goto ap
	}
	aY = ax
	aZ = bz
	bG = bA
	bH = aS
	bI = ag
	bJ = bC
	bK = aT
	cF = ba
aq:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(j == 8) != 0 {
		goto ar
	}
as:
	gI = m.G1
	if gI == 0 {
		goto at
	}
au:
	bL = aY
	bM = aZ
	bN = bG
	bO = bH
	bP = bI
	bQ = ad
	bR = bJ
	bS = ay
	bT = bK
	cG = cF
d:
	gJ = m.G1
	if gJ == 0 {
		goto av
	}
	a0 = bL
	a1 = bM
	a2 = bN
	a3 = bO
	a4 = bP
	a5 = bQ
	a6 = bR
	a7 = bS
	a8 = bT
	bb = cG
e:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(j == 9) != 0 {
		goto aw
	}
ax:
	hg = m.G1
	if hg == 0 {
		goto ay
	}
	bV = a0
	bW = a1
	bX = a2
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = a7
	b3 = a8
	cH = bb
az:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(j == 10) != 0 {
		goto aA
	}
aB:
	hN = m.G1
	if hN == 0 {
		goto aC
	}
	b5 = bV
	b6 = bW
	b7 = bX
	b8 = bY
	b9 = bZ
	ca = b0
	cb = b1
	cc = b2
	cd = b3
	cI = cH
aD:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(j == 11) != 0 {
		goto aE
	}
aF:
	il = m.G1
	if il == 0 {
		goto aG
	}
	cf = e
	cg = b5
	ch = b6
	ci = c
	cj = b7
	ck = b8
	cl = b9
	cm = ca
	cn = j
	co = cb
	cp = cc
	cq = cd
	cJ = cI
aH:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(cn == 12) != 0 {
		goto aI
	}
aJ:
	iS = m.G1
	if iS == 0 {
		goto aK
	}
	cs = cf
	ct = cg
	cu = ch
	cv = ci
	cw = cj
	cx = ck
	cy = cl
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cK = cJ
f:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(cA == 13) != 0 {
		goto aL
	}
aM:
	jp = m.G1
	if jp == 0 {
		goto aN
	}
	m.StepsLeft = b
	return
h:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 52
	ef = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	eh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(B)+16))
	jz = *(*int64)(unsafe.Add(a, uint32(B)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(B)+28))
	el = *(*int32)(unsafe.Add(a, uint32(B)+32))
	em = *(*int32)(unsafe.Add(a, uint32(B)+36))
	en = *(*int32)(unsafe.Add(a, uint32(B)+40))
	eo = *(*int32)(unsafe.Add(a, uint32(B)+44))
	ep = *(*int32)(unsafe.Add(a, uint32(B)+48))
	eq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = eg
	ae = eq
	cL = eh
	cM = ei
	E = ej
	F = ek
	bc = el
	Y = em
	U = en
	Z = eo
	aa = ep
	a9 = jz
	goto i
a:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = z
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = y
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 52
	m.StepsLeft = b
	return
j:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	j = ex
	goto k
l:
	ez = m.G0
	cN = ez - 544
	m.G0 = cN
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ae+4))))
	aB = base.B2i32(eA != 1)
	c = cN
	goto m
n:
	cO = eB
	goto o
p:
	cP = cO
	goto q
r:
	m.StepsLeft = b - 1
	Fn9085(m, e, 45)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		o = e
		p = ae
		q = aB
		r = c
		s = E
		t = F
		u = bc
		v = Y
		w = U
		x = Z
		y = aa
		A = a9
		z = 0
		goto a
	}
	goto s
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	ap = base.B2i32(2 < uint32(cQ))
	d = cQ
	goto u
v:
	if ap != 0 {
		ah = ae
		aA = a9
		goto z
	}
	cR = ae + 8
	jA = *(*int64)(unsafe.Add(a, uint32(cR)))
	aC = cR
	az = jA
	goto w
x:
	m.StepsLeft = b - 1
	Fn9078(m, e, az)
	a = m.M
	b = m.StepsLeft
	cS = 1
	eH = m.G1
	if eH == cS {
		o = e
		p = aC
		q = ap
		r = c
		s = E
		t = F
		u = d
		v = Y
		w = U
		x = Z
		y = aa
		A = az
		z = cS
		goto a
	}
	goto y
A:
	aq = ap
	goto B
C:
	if aq != 0 {
		ax = ah
		bz = aq
		bA = E
		aS = F
		ag = d
		bB = Y
		bC = U
		du = Z
		aT = aa
		ba = aA
		goto ak
	}
	if 4009158167 <= uint32(d) {
		cs = e
		ct = ah
		cu = aq
		cv = c
		cw = E
		cx = F
		cy = d
		cz = Y
		cA = j
		cB = U
		cC = Z
		cD = aa
		cK = aA
		goto f
	}
	cT = base.B2i32(83524047 <= uint32(d))
	if 83524047 <= uint32(d) {
		cs = e
		ct = ah
		cu = cT
		cv = c
		cw = E
		cx = F
		cy = d
		cz = Y
		cA = j
		cB = U
		cC = Z
		cD = aa
		cK = aA
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	d6 = int64(uint64(base.I64_extend_i32_u(d)*1097) >> 10)
	cU = base.I32_wrap_i64(d6) + 2
	cV = cU * 48
	aD = cV
	aE = cT
	h = cV + 4096
	n = eL
	k = cU
	T = d6
	goto D
E:
	m.StepsLeft = b - 1
	eN = Fn4485(m, h)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		o = e
		p = aD
		q = aE
		r = c
		s = E
		t = F
		u = d
		v = h
		w = U
		x = n
		y = k
		A = T
		z = 2
		goto a
	}
	l = eN
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = h + l
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 0
	if uint32(h>>2) < uint32(k) {
		cf = e
		cg = aD
		ch = aE
		ci = c
		cj = E
		ck = F
		cl = d
		cm = h
		cn = j
		co = l
		cp = n
		cq = k
		cJ = T
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = l
	aF = k << 2
	cW = base.B2i32(uint32(h-aF) <= 4)
	if uint32(h-aF) <= 4 {
		b5 = aF
		b6 = cW
		b7 = E
		b8 = F
		b9 = d
		ca = h
		cb = l
		cc = n
		cd = k
		cI = T
		goto aD
	}
	be = aF + l
	*(*int64)(unsafe.Add(a, uint32(be))) = 17474836480
	cX = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = be + 8
	cY = c + 16
	cZ = cW
	c0 = cX
	goto H
J:
	eR = *(*int32)(unsafe.Add(a, uint32(V)))
	c2 = eR << 1
	eS = *(*int32)(unsafe.Add(a, uint32(c)+540))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if uint32((eS-aG)>>2) < uint32(c2) {
		bV = V
		bW = bf
		bX = aG
		bY = ar
		bZ = d
		b0 = h
		b1 = l
		b2 = n
		b3 = k
		cH = T
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(V+12))) = aG
	c3 = V + 8
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = c2<<2 + aG
	ai = c3
	Q = c + 536
	goto K
L:
	as = 0
	eU = m.G1
	if eU == 2 {
		goto aO
	}
	at = ai
	aH = V
	aI = V
	bg = Q
	c4 = as
	c5 = as
	c6 = as
	c7 = as
aP:
	e7 = m.G1
	if e7 == 2 {
		goto aQ
	}
	c8 = as
aR:
	fe = m.G1
	if fe == 0 {
		goto aS
	}
	aJ = aH
	aK = aI
	bi = c4
	bj = c5
	bk = c6
	bl = c7
aT:
	fk = m.G1
	da = 0
	if base.B2i32(fk == da)|base.B2i32(c8 == da) != 0 {
		goto aU
	}
aV:
	fm = m.G1
	if fm == 0 {
		goto aW
	}
c:
	fy = m.G1
	if fy == 1 {
		o = e
		p = V
		q = ai
		r = c
		s = Q
		t = ar
		u = d
		v = h
		w = l
		x = n
		y = k
		A = T
		z = 3
		goto a
	}
	goto M
aO:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 32
	eY = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	at = eZ
	aH = e0
	aI = e1
	bg = e2
	c4 = e6
	c5 = e3
	c6 = e4
	c7 = e5
	goto aP
aX:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = 0
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = at
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = bi
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 32
	goto c
aQ:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	c8 = fd
	goto aR
aS:
	bh = 4
	c9 = at + bh
	ff = *(*int32)(unsafe.Add(a, uint32(c9)))
	fg = *(*int32)(unsafe.Add(a, uint32(aH+bh)))
	fh = *(*int32)(unsafe.Add(a, uint32(aI+bh)))
	fi = *(*int32)(unsafe.Add(a, uint32(aI)))
	fj = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = fj
	aK = fi
	bi = fh
	bj = c9
	bk = ff
	bl = fg
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn9235(m, bk, bl, aJ, bi, aK, bg)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto aX
	}
	goto aV
aW:
	bm = aJ + aK
	if bm != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	goto c
aY:
	fn = *(*int32)(unsafe.Add(a, uint32(bj)))
	bn = bm
	bo = fn + bm<<2 - 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fo != 0 {
		goto a1
	}
	db = bn - 1
	if db != 0 {
		bn = db
		bo = bo - 4
		goto a0
	}
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(at))) = bn
	goto c
N:
	aL = ar << 1
	dc = base.B2i32(uint32(aL) < uint32(d))
	if uint32(aL) < uint32(d) {
		V = ai
		bf = dc
		c1 = Q
		ar = aL
		goto I
	}
	dd = ai
	de = dc
	df = aL
	goto O
P:
	aM = c + 528
	aj = c + 16
	af = c + 536
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9243(m, aM, n, d, aj, af)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		o = e
		p = aM
		q = aj
		r = c
		s = Q
		t = af
		u = d
		v = h
		w = l
		x = n
		y = k
		A = T
		z = 4
		goto a
	}
	goto S
T:
	au = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if au == 0 {
		a0 = au
		a1 = aj
		a2 = Q
		a3 = af
		a4 = d
		a5 = h
		a6 = l
		a7 = n
		a8 = k
		bb = T
		goto e
	}
	if uint32(k) <= uint32(au) {
		a0 = au
		a1 = aj
		a2 = Q
		a3 = af
		a4 = d
		a5 = h
		a6 = l
		a7 = n
		a8 = k
		bb = T
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+532))
	dh = dg + au<<2 - 4
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(dh))))
	bp = dh
	bq = dg
	ao = jB
	goto U
V:
	m.StepsLeft = b - 1
	Fn9078(m, e, ao)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = e
		p = bp
		q = bq
		r = c
		s = Q
		t = af
		u = d
		v = h
		w = l
		x = n
		y = k
		A = ao
		z = 5
		goto a
	}
	goto W
X:
	di = *(*int32)(unsafe.Add(a, uint32(c)+528))
	dj = di - 1
	aN = di
	br = dj
	aO = base.B2i32(dj == 0)
	goto Y
Z:
	if aO != 0 {
		bu = aN
		bv = br
		bw = Q
		bx = aO
		by = d
		goto ai
	}
	dk = aN << 2
	dl = dk
	dm = dk - 8
	goto aa
ac:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+532))
	W = *(*int32)(unsafe.Add(a, uint32(av+fJ)))
	R = 10
	bs = base.I32_div_u_s(W, R)
	fK = base.I32_rem_u_s(bs, R)
	X = 48
	fL = fK | X
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(fL)
	fM = base.I32_div_u_s(W, int32(100))
	fN = base.I32_rem_u_s(fM, R)
	fO = fN | X
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(fO)
	fP = base.I32_div_u_s(W, int32(1000))
	fQ = base.I32_rem_u_s(fP, R)
	fR = fQ | X
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(fR)
	fS = base.I32_div_u_s(W, int32(10000))
	fT = base.I32_rem_u_s(fS, R)
	fU = fT | X
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(fU)
	fV = base.I32_div_u_s(W, int32(100000))
	fW = base.I32_rem_u_s(fV, R)
	fX = fW | X
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(fX)
	fY = base.I32_div_u_s(W, int32(1000000))
	fZ = base.I32_rem_u_s(fY, R)
	f0 = fZ | X
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(f0)
	f1 = base.I32_div_u_s(W, int32(10000000))
	f2 = base.I32_rem_u_s(f1, R)
	f3 = f2 | X
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(f3)
	f4 = base.I32_div_u_s(W, int32(100000000))
	f5 = base.I32_rem_u_s(f4, R)
	dq = f5 | X
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(dq)
	f6 = W - bs*R | X
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f6)
	aw = c + 7
	aQ = bs
	aR = dq
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn9079(m, e, aw, 9)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		o = e
		p = aw
		q = aP
		r = c
		s = av
		t = aQ
		u = aR
		v = h
		w = l
		x = n
		y = k
		A = ao
		z = 6
		goto a
	}
	goto af
ag:
	dr = av - 4
	bt = aP - 1
	if bt != 0 {
		dn = aw
		aP = bt
		av = dr
		do = aQ
		dp = aR
		goto ab
	}
	ds = bt
	dt = dr
	goto ah
aj:
	m.StepsLeft = b - 1
	Fn4506(m, l)
	a = m.M
	b = m.StepsLeft
	bL = bu
	bM = bv
	bN = bw
	bO = bx
	bP = by
	bQ = h
	bR = l
	bS = n
	bT = k
	cG = ao
	goto d
al:
	ay = du
	goto am
an:
	m.StepsLeft = b - 1
	gd = Fn4485(m, ay)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		o = e
		p = ax
		q = bz
		r = c
		s = bA
		t = aS
		u = ag
		v = bB
		w = bC
		x = ay
		y = aT
		A = ba
		z = 7
		goto a
	}
	ad = gd
	goto ao
ap:
	dv = *(*int32)(unsafe.Add(a, uint32(ax)))
	aU = ag << 2
	if aU != 0 {
		goto a2
	}
a3:
	S = aU + ad
	aV = ag * 10
	if dv == 0 {
		C = aV
		J = aU
		K = aS
		L = ag
		N = aT
		O = ba
		goto b
	}
	G = ad - 4
	f = aV
	aW = dv
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = aW << 2
	aX = G + bD
	dw = aW
	d7 = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	d8 = jC | d7<<32
	d9 = 1000000000
	ea = base.I64_div_u_s(d8, d9)
	*(*uint32)(unsafe.Add(a, uint32(aX))) = uint32(ea)
	g = d8 - ea*d9
	bE = dw - 1
	if bE != 0 {
		aX = aX - 4
		dw = bE
		d7 = g
		goto a5
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bD+ad-4)))
	H = aW - base.B2i32(gh == 0)
	if H != 0 {
		goto g
	}
	if g != 0 {
		goto g
	}
	C = f
	J = bE
	K = f
	L = bD
	N = G
	O = g
b:
	aY = aV - C
	aZ = C + S
	bG = J
	bH = K
	bI = L
	bJ = aV
	bK = N
	cF = O
	goto aq
a2:
	gg = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	base.MemoryCopy(m, ad, gg, aU)
	goto a3
a6:
	C = bF
	J = i
	K = f
	L = I
	N = G
	O = g
	goto b
g:
	i = base.I32_wrap_i64(g)
	dx = 10
	I = base.I32_div_u_s(i, dx)
	dy = f - 1
	gi = i - I*dx | 48
	*(*uint8)(unsafe.Add(a, uint32(S+dy))) = uint8(gi)
	if base.B2i32(H == 0)&base.B2i32(uint64(g) < 10) != 0 {
		C = dy
		J = i
		K = f
		L = I
		N = G
		O = g
		goto b
	}
	dz = f - 2
	gj = base.I32_rem_u_s(I, int32(10))
	gk = gj | 48
	*(*uint8)(unsafe.Add(a, uint32(S+dz))) = uint8(gk)
	if base.B2i32(H == 0)&base.B2i32(uint64(g) < 100) != 0 {
		C = dz
		J = i
		K = f
		L = I
		N = G
		O = g
		goto b
	}
	dA = f - 3
	gl = base.I32_div_u_s(i, int32(100))
	gm = base.I32_rem_u_s(gl, int32(10))
	gn = gm | 48
	*(*uint8)(unsafe.Add(a, uint32(S+dA))) = uint8(gn)
	if base.B2i32(H == 0)&base.B2i32(uint64(g) < 1000) != 0 {
		C = dA
		J = i
		K = f
		L = I
		N = G
		O = g
		goto b
	}
	dB = f - 4
	gp = base.I32_div_u_s(i, int32(1000))
	gq = base.I32_rem_u_s(gp, int32(10))
	gr = gq | 48
	*(*uint8)(unsafe.Add(a, uint32(S+dB))) = uint8(gr)
	if base.B2i32(H == 0)&base.B2i32(uint64(g) < 10000) != 0 {
		C = dB
		J = i
		K = f
		L = I
		N = G
		O = g
		goto b
	}
	dC = f - 5
	gs = base.I32_div_u_s(i, int32(10000))
	gt = base.I32_rem_u_s(gs, int32(10))
	gu = gt | 48
	*(*uint8)(unsafe.Add(a, uint32(S+dC))) = uint8(gu)
	if base.B2i32(H == 0)&base.B2i32(uint64(g) < 100000) != 0 {
		C = dC
		J = i
		K = f
		L = I
		N = G
		O = g
		goto b
	}
	dD = f - 6
	gv = base.I32_div_u_s(i, int32(100000))
	gw = base.I32_rem_u_s(gv, int32(10))
	gx = gw | 48
	*(*uint8)(unsafe.Add(a, uint32(S+dD))) = uint8(gx)
	if base.B2i32(H == 0)&base.B2i32(uint64(g) < 1000000) != 0 {
		C = dD
		J = i
		K = f
		L = I
		N = G
		O = g
		goto b
	}
	dE = f - 7
	gy = base.I32_div_u_s(i, int32(1000000))
	gz = base.I32_rem_u_s(gy, int32(10))
	gA = gz | 48
	*(*uint8)(unsafe.Add(a, uint32(S+dE))) = uint8(gA)
	if base.B2i32(H == 0)&base.B2i32(uint64(g) < 10000000) != 0 {
		C = dE
		J = i
		K = f
		L = I
		N = G
		O = g
		goto b
	}
	dF = f - 8
	gB = base.I32_div_u_s(i, int32(10000000))
	gC = base.I32_rem_u_s(gB&255, int32(10))
	gD = gC | 48
	*(*uint8)(unsafe.Add(a, uint32(S+dF))) = uint8(gD)
	if base.B2i32(H == 0)&base.B2i32(uint64(g) <= 99999999) != 0 {
		C = dF
		J = i
		K = f
		L = I
		N = G
		O = g
		goto b
	}
	bF = f - 9
	gE = base.I32_div_u_s(i, int32(100000000))
	gF = gE | 48
	*(*uint8)(unsafe.Add(a, uint32(S+bF))) = uint8(gF)
	if H != 0 {
		f = bF
		aW = H
		goto a4
	}
	goto a6
ar:
	m.StepsLeft = b - 1
	Fn9079(m, e, aZ, aY)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		o = e
		p = aY
		q = aZ
		r = c
		s = bG
		t = bH
		u = bI
		v = ad
		w = bJ
		x = ay
		y = bK
		A = cF
		z = 8
		goto a
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn4506(m, ad)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.G0 = c + 544
	m.StepsLeft = b
	return
aw:
	dG = 0
	gL = m.G1
	if gL == 2 {
		goto a7
	}
	dH = dG
a8:
	gS = m.G1
	if gS == 2 {
		goto a9
	}
	dI = dG
ba:
	gZ = m.G1
	if gZ == 0 {
		goto bb
	}
	bU = dH
bc:
	g1 = m.G1
	dJ = 0
	if base.B2i32(g1 == dJ)|base.B2i32(dI == dJ) != 0 {
		goto bd
	}
be:
	g4 = m.G1
	if g4 == 0 {
		goto bf
	}
bg:
	hf = m.G1
	if hf == 1 {
		o = e
		p = a0
		q = a1
		r = c
		s = a2
		t = a3
		u = a4
		v = a5
		w = a6
		x = a7
		y = a8
		A = bb
		z = 9
		goto a
	}
	goto ax
a7:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	dH = gR
	goto a8
bh:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	dK = 4
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + dK
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = bU
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + dK
	goto bg
a9:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	dI = gY
	goto ba
bb:
	g0 = m.G0
	ak = g0 - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 596
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 16887008
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 16906772
	*(*int32)(unsafe.Add(a, uint32(ak))) = 16778133
	bU = ak
	goto bc
bd:
	m.StepsLeft = b - 1
	g2 = Fn9710(m, 18698112, 17008085, bU)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto bh
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dL = 0
	hi = m.G1
	if hi == 2 {
		goto bi
	}
	dM = dL
bj:
	hp = m.G1
	if hp == 2 {
		goto bk
	}
	dN = dL
bl:
	hw = m.G1
	if hw == 0 {
		goto bm
	}
	b4 = dM
bn:
	hy = m.G1
	dO = 0
	if base.B2i32(hy == dO)|base.B2i32(dN == dO) != 0 {
		goto bo
	}
bp:
	hB = m.G1
	if hB == 0 {
		goto bq
	}
br:
	hM = m.G1
	if hM == 1 {
		o = e
		p = bV
		q = bW
		r = c
		s = bX
		t = bY
		u = bZ
		v = b0
		w = b1
		x = b2
		y = b3
		A = cH
		z = 10
		goto a
	}
	goto aB
bi:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	dM = ho
	goto bj
bs:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	dP = 4
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + dP
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = b4
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + dP
	goto br
bk:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	dN = hv
	goto bl
bm:
	hx = m.G0
	al = hx - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(al))) = 16788747
	b4 = al
	goto bn
bo:
	m.StepsLeft = b - 1
	hz = Fn9710(m, 18698112, 17008085, b4)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto bs
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dQ = 0
	hP = m.G1
	if hP == 2 {
		goto bt
	}
	dR = dQ
bu:
	hW = m.G1
	if hW == 2 {
		goto bv
	}
	dS = dQ
bw:
	h3 = m.G1
	if h3 == 0 {
		goto bx
	}
	ce = dR
by:
	h5 = m.G1
	dT = 0
	if base.B2i32(h5 == dT)|base.B2i32(dS == dT) != 0 {
		goto bz
	}
bA:
	h8 = m.G1
	if h8 == 0 {
		goto bB
	}
bC:
	ik = m.G1
	if ik == 1 {
		o = e
		p = b5
		q = b6
		r = c
		s = b7
		t = b8
		u = b9
		v = ca
		w = cb
		x = cc
		y = cd
		A = cI
		z = 11
		goto a
	}
	goto aF
bt:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	dR = hV
	goto bu
bD:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = 0
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	dU = 4
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + dU
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ce
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + dU
	goto bC
bv:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dS = h2
	goto bw
bx:
	h4 = m.G0
	am = h4 - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(am))) = 16788747
	ce = am
	goto by
bz:
	m.StepsLeft = b - 1
	h6 = Fn9710(m, 18698112, 17008085, ce)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto bD
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dV = 0
	in = m.G1
	if in == 2 {
		goto bE
	}
	dW = dV
bF:
	iu = m.G1
	if iu == 2 {
		goto bG
	}
	dX = dV
bH:
	iB = m.G1
	if iB == 0 {
		goto bI
	}
	cr = dW
bJ:
	iD = m.G1
	dY = 0
	if base.B2i32(iD == dY)|base.B2i32(dX == dY) != 0 {
		goto bK
	}
bL:
	iG = m.G1
	if iG == 0 {
		goto bM
	}
bN:
	iR = m.G1
	if iR == 1 {
		o = cf
		p = cg
		q = ch
		r = ci
		s = cj
		t = ck
		u = cl
		v = cm
		w = co
		x = cp
		y = cq
		A = cJ
		z = 12
		goto a
	}
	goto aJ
bE:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	dW = it
	goto bF
bO:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	dZ = 4
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + dZ
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = cr
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + dZ
	goto bN
bG:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dX = iA
	goto bH
bI:
	iC = m.G0
	an = iC - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(an))) = 16788747
	cr = an
	goto bJ
bK:
	m.StepsLeft = b - 1
	iE = Fn9710(m, 18698112, 17008085, cr)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto bO
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	d0 = 0
	iU = m.G1
	if iU == 2 {
		goto bP
	}
	d1 = d0
bQ:
	i1 = m.G1
	if i1 == 2 {
		goto bR
	}
	d2 = d0
bS:
	i8 = m.G1
	if i8 == 0 {
		goto bT
	}
	cE = d1
bU:
	ja = m.G1
	d3 = 0
	if base.B2i32(ja == d3)|base.B2i32(d2 == d3) != 0 {
		goto bV
	}
bW:
	jd = m.G1
	if jd == 0 {
		goto bX
	}
bY:
	jo = m.G1
	if jo == 1 {
		o = cs
		p = ct
		q = cu
		r = cv
		s = cw
		t = cx
		u = cy
		v = cz
		w = cB
		x = cC
		y = cD
		A = cK
		z = 13
		goto a
	}
	goto aM
bP:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	d1 = i0
	goto bQ
bZ:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	d5 = 4
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + d5
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = cE
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + d5
	goto bY
bR:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	d2 = i7
	goto bS
bT:
	i9 = *(*int32)(unsafe.Add(a, _consts[86]))
	cE = i9
	goto bU
bV:
	d4 = 1
	m.StepsLeft = b - 1
	jb = Fn9715(m, 16999327, 33, d4, cE)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == d4 {
		goto bZ
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9287(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, dN, dO, dP, dQ, dR, q, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var b, f, bY, bZ, b0, b1, b2, ar, J, d1, d2, d3, d4, d5, d6, d7 int32
	var n, d8, d9, b3, b4, b5, E, ba, e, c, ea, b6, K, X, eb, as int32
	var b7, ec, bb, bc, b8, at, g, h, bd, ed, ee, ef, L, au, eg, b9 int32
	var eh, av, aw, ei, ca, ej, ek, be, el, Y, cb, em, cc, cd, Z, ax int32
	var en, eo, bf, bg, bh, ep, eq, er, es, et, eu, ev, ew, ce, ex, cf int32
	var cg, ey, ez, ch, eA, eB, ci, eC, eD, cj, ck, eE, eF, eG, bi, eH int32
	var cl, eI, eJ, eK, eL, eM, eN, eO, aa, cm, eP, cn, N, bj, ay, eQ int32
	var co, cp, bk, cq, bl, eR, eS, cr, eT, az, bm, eU, ab, eV, eW, eX int32
	var eY, eZ, aA, e0, e1, e2, e3, ac, F, cs, ct, e4, e5, e6, e7, e8 int32
	var e9, fa, cu, fb, cv, cw, aB, cx, cy, fc, fd, cz, O, fe, bn, cA int32
	var cB, aC, bo, bp, ff, cC, fg, fh, cD, B, fi, cE, cF, fj, fk, fl int32
	var fm, fn, fo, aD, fp, fq, fr, fs, ft, bq, br, bs, bt, fu, cG, i int32
	var ad, cH, cI, cJ, fv, ae, cK, cL, bu, cM, aE, o, j, bv, k, fw int32
	var fx, fy, P, aF, fz, cN, fA, aG, aH, fB, fC, fD, bw, fE, af, cO int32
	var fF, cP, cQ, ag, aI, fG, fH, bx, by, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, cR, fQ, cS, cT, fR, fS, cU, fT, fU, cV, fV, fW, cW, cX, fX int32
	var fY, fZ, bz, f0, cY, f1, f2, f3, f4, f5, f6, f7, ah, f8, cZ, ai int32
	var aJ, f9, ga, c0, c1, G, gb, aK, C, gc, c2, c3, c4, c5, aj, aL int32
	var ak, gd, ge, c6, gf, aM, bA, gg, al, gh, gi, gj, gk, gl, aN, gm int32
	var gn, gp, gq, am, H, c7, c8, gr, gs, gt, gu, gv, gw, gx, c9, gy int32
	var da, db, aO, dc, dd, gz, gA, de, Q, gB, bB, df, dg, aP, bC, bD int32
	var gC, dh, gD, gE, di, D, gF, dj, dk, gG, gH, gI, gJ, gK, gL, aQ int32
	var gM, gN, gO, gP, gQ, aR, aS, aT, aU, gR, dl, R, dm, dn, aV, aW int32
	var aX, gS, gT, do, gU, dp, dq, an, bE, aY, gV, dr, ds, S, gW, T int32
	var ao, ap, I, dt, bF, bG, bH, bI, bJ, aZ, bK, bL, bM, bN, gX, gY int32
	var gZ, du, bO, bP, p, a0, a1, a2, g0, dv, g1, dw, dx, dy, dz, U int32
	var a3, a4, V, g2, dA, a5, g3, g4, g5, dB, g6, dC, dD, bQ, a6, g7 int32
	var dE, dF, aq, bR, bS, W, g8, bT, g9, ha, hb, dG, hc, dH, dI, bU int32
	var a7, hd, bV, dJ, he, dK, dL, bW, hf, dM, l, hg, r, s, t, u int32
	var v, w, x, y, hh, hi, hj, hk, hl, hm, z, hn, ho, hp int32
	var a8, hq, hr, hs, ht, hu, hv, hw, hx, a9, hy, hz, hA, hB, hC, hD int64
	var hE, hF, bX, hG, hH int64
	A = 0
	dN = m.G1
	if dN == 2 {
		goto z
	}
	b = l0
	f = l1
	bY = A
	bZ = A
	b0 = A
	b1 = A
	b2 = A
	ar = A
	J = A
A:
	d1 = m.G1
	if d1 == 2 {
		goto B
	}
	n = A
C:
	d8 = m.G1
	if d8 == 0 {
		goto D
	}
	E = bY
	ba = bZ
	e = b0
	c = b1
E:
	ea = m.G1
	if ea == 0 {
		goto F
	}
	K = ba
	X = b2
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	at = E
	g = K
	h = X
	bd = ar
I:
	ed = m.G1
	if ed == 0 {
		goto J
	}
	L = at
	au = bd
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	av = L
	aw = au
M:
	ei = m.G1
	ca = 0
	if base.B2i32(ei == ca)|base.B2i32(n == ca) != 0 {
		goto N
	}
	be = av
O:
	el = m.G1
	if el == 0 {
		N = be
		bj = g
		ay = aw
		goto l
	}
	Y = be
	cb = aw
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
	cd = cb
R:
	Z = Y
	ax = cd
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	bg = Z
	bh = ax
U:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(n == 1) != 0 {
		goto V
	}
	cn = bg
W:
	N = cn
	bj = g
	ay = bh
l:
	eQ = m.G1
	if eQ == 0 {
		goto X
	}
	cp = bj
Y:
	bk = N
	cq = cp
	bl = ay
Z:
	eR = m.G1
	if eR == 0 {
		goto aa
	}
	az = f
	bm = cq
ab:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(n == 2) != 0 {
		goto ac
	}
ad:
	ft = m.G1
	if ft == 0 {
		goto ae
	}
	bq = az
	br = bk
	bs = bm
	bt = bl
m:
	fu = m.G1
	if fu == 0 {
		goto af
	}
	i = bq
	ad = br
	cH = bs
	cI = h
	cJ = bt
ag:
	fv = m.G1
	if fv == 0 {
		goto ah
	}
	aE = ad
	o = cH
	j = cI
	bv = cJ
	k = J
ai:
	fw = m.G1
	if fw == 0 {
		goto aj
	}
	P = aE
	aF = bv
ak:
	fz = m.G1
	if fz == 0 {
		goto al
	}
	aG = P
	aH = aF
am:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 3) != 0 {
		goto an
	}
	bw = aG
ao:
	fE = m.G1
	if fE == 0 {
		ai = bw
		aJ = aH
		goto n
	}
	af = bw
	cO = aH
ap:
	fF = m.G1
	if fF == 0 {
		goto aq
	}
	cQ = cO
ar:
	ag = af
	aI = cQ
as:
	fG = m.G1
	if fG == 0 {
		goto at
	}
	bx = ag
	by = aI
au:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(n == 4) != 0 {
		goto av
	}
	cZ = bx
aw:
	ai = cZ
	aJ = by
n:
	f9 = m.G1
	if f9 == 0 {
		goto ax
	}
	c0 = aJ
ay:
	c1 = ai
	G = c0
az:
	gb = m.G1
	if gb == 0 {
		goto aA
	}
	c4 = c1
	c5 = o
aB:
	aj = c4
	aL = c5
	ak = G
e:
	gd = m.G1
	if gd == 0 {
		goto aC
	}
	aM = i
	bA = aL
aD:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(n == 5) != 0 {
		goto aE
	}
aF:
	gQ = m.G1
	if gQ == 0 {
		goto aG
	}
	aR = aM
	aS = aj
	aT = bA
	aU = ak
f:
	gR = m.G1
	if gR == 0 {
		goto aH
	}
	R = aR
	dm = aS
	dn = aT
	aV = j
	aW = aU
	aX = k
aI:
	gS = m.G1
	if gS == 0 {
		goto aJ
	}
	an = dm
	bE = dn
	aY = e
aK:
	gV = m.G1
	if gV == 0 {
		goto aL
	}
	bJ = an
	aZ = bE
	bK = aY
	bL = aV
	bM = aW
	bN = aX
aM:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(n == 6) != 0 {
		goto aN
	}
	du = bK
aO:
	bO = bJ
	bP = aZ
	p = du
	a0 = bL
	a1 = bM
	a2 = bN
o:
	g0 = m.G1
	if g0 == 0 {
		goto aP
	}
	U = R
	a3 = bO
	a4 = bP
	V = p
aQ:
	g2 = m.G1
	if g2 == 0 {
		goto aR
	}
	a5 = a4
aS:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(n == 7) != 0 {
		goto aT
	}
aU:
	g5 = m.G1
	if g5 == 0 {
		goto aV
	}
	dC = a5
	dD = V
aW:
	bQ = dC
	a6 = dD
p:
	g7 = m.G1
	if g7 == 0 {
		goto aX
	}
	aq = U
	bR = a3
	bS = bQ
	W = a6
aY:
	g8 = m.G1
	if g8 == 0 {
		goto aZ
	}
	bT = bS
a0:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(n == 8) != 0 {
		goto a1
	}
a2:
	hb = m.G1
	if hb == 0 {
		goto a3
	}
	dH = b
	dI = W
a4:
	bU = dH
	a7 = dI
q:
	hd = m.G1
	if hd == 0 {
		goto a5
	}
	bV = bU
	dJ = a7
a6:
	he = m.G1
	if he == 0 {
		goto a7
	}
	dL = bV
a8:
	bW = dL
r:
	hf = m.G1
	if hf != 0 {
		goto a9
	}
	dM = 0
ba:
	l = dM
a:
	hg = m.G1
	if hg == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 36
	dR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	dT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = dS
	f = d0
	bY = dT
	bZ = dU
	b0 = dV
	b1 = dW
	b2 = dY
	ar = dX
	J = dZ
	goto A
b:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = y
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = x
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 36
	m.StepsLeft = d
	return 0
B:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	n = d7
	goto C
D:
	d9 = m.G0
	b3 = d9 - 160
	m.G0 = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b+176)))
	b5 = f + 1
	E = b4
	ba = base.B2i32(uint32(b5) < uint32(b4))
	e = b5
	c = b3
	goto E
F:
	if ba != 0 {
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		K = b6
		X = base.B2i32(b6 == 36)
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
H:
	if X != 0 {
		i = f
		ad = E
		cH = K
		cI = X
		cJ = ar
		goto ag
	}
	if K == 123 {
		R = f
		dm = E
		dn = K
		aV = X
		aW = ar
		aX = J
		goto aI
	}
	if K != 64 {
		bV = b
		dJ = e
		goto a6
	}
	as = f + 2
	if uint32(E) <= uint32(as) {
		goto bc
	}
	b7 = f + 3
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ec == 64 {
		goto bd
	}
	bb = as
be:
	if uint32(b7) < uint32(E) {
		goto bf
	}
	bc = as
bg:
	b8 = E - bc
	at = base.B2i32(b8 <= 0)
	g = bc
	h = b8
	bd = bb
	goto I
bc:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
bd:
	bb = b7
	goto be
bf:
	bc = bb
	goto bg
J:
	if at != 0 {
		bq = f
		br = at
		bs = g
		bt = bd
		goto m
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b+486))))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	L = ef
	au = base.B2i32(ee != 1)
	goto K
L:
	if au != 0 {
		Y = L
		cb = au
		goto P
	}
	b9 = base.B2i32(0 <= L)
	if 0 <= L {
		Z = L
		ax = b9
		goto S
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b+336)))
	av = eh
	aw = b9
	goto M
N:
	m.StepsLeft = d - 1
	ej = Fn9124(m, av, g, h)
	a = m.M
	d = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		r = f
		s = av
		t = g
		u = e
		v = h
		w = aw
		x = J
		y = 0
		goto b
	}
	be = ej
	goto O
Q:
	cc = base.B2i32(Y < 0)
	if Y < 0 {
		bg = Y
		bh = cc
		goto U
	}
	cd = cc
	goto R
T:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[87]))))
	bf = eo & 1
	if bf != 0 {
		bk = Z
		cq = bf
		bl = ax
		goto Z
	}
	N = base.B2i32(Z == 95)
	bj = bf
	ay = ax
	goto l
V:
	eq = m.G1
	if eq == 2 {
		goto bh
	}
	ce = 0
bi:
	ex = m.G1
	cf = 0
	if base.B2i32(ex == cf)&base.B2i32(cf <= h) != 0 {
		goto bj
	}
	eH = m.G1
	cl = 0
	if base.B2i32(eH == cl)|base.B2i32(ce == cl) != 0 {
		goto bk
	}
bl:
	eJ = m.G1
	if eJ == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cm = 1
	eP = m.G1
	if eP == cm {
		r = f
		s = bg
		t = g
		u = e
		v = h
		w = bh
		x = J
		y = cm
		goto b
	}
	cn = aa
	goto W
bn:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	aa = 0
	goto c
bh:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ce = ew
	goto bi
bj:
	cg = 0
	if h == cg {
		bi = cg
		goto s
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[88]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[89]))))
	if ch == 0 {
		goto bo
	}
	if h == 1 {
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[88]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eB+ch<<4)+uint32(_consts[89]))))
	if ci == 0 {
		goto bp
	}
	if h == 2 {
		goto g
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[88]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(eD+ci<<4)+uint32(_consts[89]))))
	if cj == 0 {
		goto bq
	}
	if h == 3 {
		goto g
	}
	ck = 4
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[88]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+cj<<(uint(ck)%32))+uint32(_consts[89]))))
	if eG == 0 {
		bi = ck
		goto s
	}
g:
	bi = 0
s:
	aa = bi
	goto c
bo:
	aa = 1
	goto c
bp:
	aa = 2
	goto c
bq:
	aa = 3
	goto c
bk:
	m.StepsLeft = d - 1
	Fn9640(m, 16948654, 16906952, 365, 16855314)
	a = m.M
	d = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bn
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	co = base.B2i32(N == 0)
	if N == 0 {
		bq = f
		br = N
		bs = co
		bt = ay
		goto m
	}
	cp = co
	goto Y
aa:
	eS = *(*int32)(unsafe.Add(a, uint32(b+200)))
	cr = base.B2i32(uint32(f) <= uint32(eS))
	if cr != 0 {
		a8 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = a8
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = 2
		*(*int64)(unsafe.Add(a, uint32(c)+136)) = a8
		*(*int64)(unsafe.Add(a, uint32(c)+144)) = a8
		*(*int64)(unsafe.Add(a, uint32(c)+152)) = a8
		hq = *(*int64)(unsafe.Add(a, uint32(c)+124))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = hq
		hr = *(*int64)(unsafe.Add(a, uint32(c)+132))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = hr
		hs = *(*int64)(unsafe.Add(a, uint32(c)+140))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = hs
		ht = *(*int64)(unsafe.Add(a, uint32(c)+148))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ht
		eT = *(*int32)(unsafe.Add(a, uint32(c)+156))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = eT
		az = c + 8
		bm = cr
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = f
	l = 154
	goto a
ac:
	ab = 0
	eV = m.G1
	if eV == 2 {
		goto br
	}
	ac = b
	F = az
	cs = ab
	ct = ab
bs:
	e4 = m.G1
	if e4 == 2 {
		goto bt
	}
	cu = ab
bu:
	fb = m.G1
	if fb == 0 {
		goto bv
	}
	aB = cs
	cx = ab
	cy = ab
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
	bo = aB
	bp = ct
by:
	ff = m.G1
	cC = 0
	if base.B2i32(ff == cC)|base.B2i32(cu == cC) != 0 {
		goto bz
	}
	cD = bo
bA:
	B = cD
t:
	fi = m.G1
	if fi == 0 {
		goto bB
	}
u:
	fs = m.G1
	if fs == 1 {
		r = az
		s = bk
		t = bm
		u = e
		v = h
		w = bl
		x = J
		y = 2
		goto b
	}
	goto ad
br:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 16
	eZ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ac = e0
	F = e3
	cs = e1
	ct = e2
	goto bs
bC:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ac
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bp
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	goto u
bt:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cu = fa
	goto bu
bv:
	cv = ac + 152
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aB = cw
	cx = cv
	cy = base.B2i32(cw == 0)
	goto bw
bx:
	if cy == 0 {
		goto bD
	}
	cz = ac + 16
	O = *(*int32)(unsafe.Add(a, uint32(cz)))
	if O == 0 {
		goto h
	}
	fe = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(O+8)))
	cA = fe - bn
	cB = O + bn
	aC = (-12 - cB) & 3
	if uint32(cA) < uint32(aC) {
		goto h
	}
	if uint32(cA-aC) < 36 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O+8))) = aC + bn + 36
	B = aC + (cB + 12)
	goto t
bD:
	fd = *(*int32)(unsafe.Add(a, uint32(aB+32)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = fd
	B = aB
	goto t
h:
	bo = O
	bp = cz
	goto by
bz:
	m.StepsLeft = d - 1
	fg = Fn9069(m, bp, 36, 4)
	a = m.M
	d = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bC
	}
	cD = fg
	goto bA
bB:
	cE = ac + 112
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	hu = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(B))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = hx
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(cE))) = B
	goto u
ae:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 53
	goto a
af:
	cG = b + 204
	*(*int32)(unsafe.Add(a, uint32(cG))) = e
	bW = cG
	goto r
ah:
	ae = i + 2
	if uint32(ad) <= uint32(ae) {
		goto bE
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cK != 45 {
		bu = ae
		goto v
	}
	cL = i + 3
	if uint32(cL) < uint32(ad) {
		bu = cL
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = ae
	l = 154
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 154
	goto a
v:
	cM = ad - bu
	aE = base.B2i32(cM <= 0)
	o = ae
	j = bu
	bv = cK
	k = cM
	goto ai
aj:
	if aE != 0 {
		c1 = aE
		G = bv
		goto az
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b+486))))
	fy = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	P = fy
	aF = base.B2i32(fx != 1)
	goto ak
al:
	if aF != 0 {
		af = P
		cO = aF
		goto ap
	}
	cN = base.B2i32(0 <= P)
	if 0 <= P {
		ag = P
		aI = cN
		goto as
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b+336)))
	aG = fA
	aH = cN
	goto am
an:
	m.StepsLeft = d - 1
	fC = Fn9124(m, aG, j, k)
	a = m.M
	d = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		r = i
		s = aG
		t = o
		u = e
		v = j
		w = aH
		x = k
		y = 3
		goto b
	}
	bw = fC
	goto ao
aq:
	cP = base.B2i32(af < 0)
	if af < 0 {
		bx = af
		by = cP
		goto au
	}
	cQ = cP
	goto ar
at:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[87]))))
	if fH&1 != 0 {
		aj = ag
		aL = o
		ak = aI
		goto e
	}
	ai = base.B2i32(ag == 95)
	aJ = aI
	goto n
av:
	fJ = m.G1
	if fJ == 2 {
		goto bF
	}
	cR = 0
bG:
	fQ = m.G1
	cS = 0
	if base.B2i32(fQ == cS)&base.B2i32(cS <= k) != 0 {
		goto bH
	}
	f0 = m.G1
	cY = 0
	if base.B2i32(f0 == cY)|base.B2i32(cR == cY) != 0 {
		goto bI
	}
bJ:
	f2 = m.G1
	if f2 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f8 = m.G1
	if f8 == 1 {
		r = i
		s = bx
		t = o
		u = e
		v = j
		w = by
		x = k
		y = 4
		goto b
	}
	cZ = ah
	goto aw
bL:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	ah = 0
	goto d
bF:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	cR = fP
	goto bG
bH:
	cT = 0
	if k == cT {
		bz = cT
		goto w
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[88]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[89]))))
	if cU == 0 {
		goto bM
	}
	if k == 1 {
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[88]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+cU<<4)+uint32(_consts[89]))))
	if cV == 0 {
		goto bN
	}
	if k == 2 {
		goto i
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[88]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(fW+cV<<4)+uint32(_consts[89]))))
	if cW == 0 {
		goto bO
	}
	if k == 3 {
		goto i
	}
	cX = 4
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[88]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+cW<<(uint(cX)%32))+uint32(_consts[89]))))
	if fZ == 0 {
		bz = cX
		goto w
	}
i:
	bz = 0
w:
	ah = bz
	goto d
bM:
	ah = 1
	goto d
bN:
	ah = 2
	goto d
bO:
	ah = 3
	goto d
bI:
	m.StepsLeft = d - 1
	Fn9640(m, 16948654, 16906952, 365, 16855314)
	a = m.M
	d = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bL
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if ai != 0 {
		aj = ai
		aL = o
		ak = aJ
		goto e
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c0 = ga
	goto ay
aA:
	aK = G & 255
	if aK == 45 {
		aR = i
		aS = aK
		aT = o
		aU = G
		goto f
	}
	if uint32((aK-48)&255) < 10 {
		aj = aK
		aL = o
		ak = G
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gc = base.B2i32(uint32((C-127)&255) < 162)
	if uint32((C-127)&255) < 162 {
		aR = i
		aS = C
		aT = gc
		aU = G
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C-32)>>3)&536870908)+uint32(_consts[90])))
	c3 = base.B2i32(int32(uint32(c2)>>(uint(C)%32))&1 == 0)
	if int32(uint32(c2)>>(uint(C)%32))&1 == 0 {
		aR = i
		aS = C
		aT = c3
		aU = G
		goto f
	}
	c4 = C
	c5 = c3
	goto aB
aC:
	ge = *(*int32)(unsafe.Add(a, uint32(b+200)))
	c6 = base.B2i32(uint32(i) <= uint32(ge))
	if c6 != 0 {
		a9 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+92)) = a9
		*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
		*(*int64)(unsafe.Add(a, uint32(c)+100)) = a9
		*(*int64)(unsafe.Add(a, uint32(c)+108)) = a9
		*(*int64)(unsafe.Add(a, uint32(c)+116)) = a9
		hy = *(*int64)(unsafe.Add(a, uint32(c)+88))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = hy
		hz = *(*int64)(unsafe.Add(a, uint32(c)+96))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = hz
		hA = *(*int64)(unsafe.Add(a, uint32(c)+104))
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = hA
		hB = *(*int64)(unsafe.Add(a, uint32(c)+112))
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = hB
		gf = *(*int32)(unsafe.Add(a, uint32(c)+120))
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = gf
		aM = c + 48
		bA = c6
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = i
	l = 154
	goto a
aE:
	al = 0
	gh = m.G1
	if gh == 2 {
		goto bP
	}
	am = b
	H = aM
	c7 = al
	c8 = al
bQ:
	gr = m.G1
	if gr == 2 {
		goto bR
	}
	c9 = al
bS:
	gy = m.G1
	if gy == 0 {
		goto bT
	}
	aO = c7
	dc = al
	dd = al
bU:
	gz = m.G1
	if gz == 0 {
		goto bV
	}
	bC = aO
	bD = c8
bW:
	gC = m.G1
	dh = 0
	if base.B2i32(gC == dh)|base.B2i32(c9 == dh) != 0 {
		goto bX
	}
	di = bC
bY:
	D = di
x:
	gF = m.G1
	if gF == 0 {
		goto bZ
	}
y:
	gP = m.G1
	if gP == 1 {
		r = aM
		s = aj
		t = bA
		u = e
		v = j
		w = ak
		x = k
		y = 5
		goto b
	}
	goto aF
bP:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aN)))
	gn = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	am = gm
	H = gq
	c7 = gn
	c8 = gp
	goto bQ
b0:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = am
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bD
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	goto y
bR:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	c9 = gx
	goto bS
bT:
	da = am + 152
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aO = db
	dc = da
	dd = base.B2i32(db == 0)
	goto bU
bV:
	if dd == 0 {
		goto b1
	}
	de = am + 16
	Q = *(*int32)(unsafe.Add(a, uint32(de)))
	if Q == 0 {
		goto j
	}
	gB = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	df = gB - bB
	dg = Q + bB
	aP = (-12 - dg) & 3
	if uint32(df) < uint32(aP) {
		goto j
	}
	if uint32(df-aP) < 36 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = aP + bB + 36
	D = aP + (dg + 12)
	goto x
b1:
	gA = *(*int32)(unsafe.Add(a, uint32(aO+32)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = gA
	D = aO
	goto x
j:
	bC = Q
	bD = de
	goto bW
bX:
	m.StepsLeft = d - 1
	gD = Fn9069(m, bD, 36, 4)
	a = m.M
	d = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto b0
	}
	di = gD
	goto bY
bZ:
	dj = am + 112
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	hC = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = hF
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dk
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = dk
	*(*int32)(unsafe.Add(a, uint32(dj))) = D
	goto y
aG:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = e
	l = 53
	goto a
aH:
	dl = b + 204
	*(*int32)(unsafe.Add(a, uint32(dl))) = e
	bW = dl
	goto r
aJ:
	gT = *(*int32)(unsafe.Add(a, uint32(b+200)))
	if !(uint32(gT) < uint32(R)) {
		do = b + 48
		gU = *(*int32)(unsafe.Add(a, uint32(do)))
		*(*int32)(unsafe.Add(a, uint32(do))) = gU + 1
		dp = b + 152
		dq = *(*int32)(unsafe.Add(a, uint32(dp)))
		an = dp
		bE = base.B2i32(dq == 0)
		aY = dq
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b+204))) = R
	l = 154
	goto a
aL:
	if bE == 0 {
		goto b2
	}
	ds = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(ds)))
	if S == 0 {
		bF = an
		bG = aV
		bH = aW
		bI = aX
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+8)))
	ao = gW - T
	ap = S + T
	I = (-12 - ap) & 3
	if uint32(ao) < uint32(I) {
		bF = I
		bG = T
		bH = ao
		bI = ap
		goto k
	}
	if uint32(ao-I) < 36 {
		bF = I
		bG = T
		bH = ao
		bI = ap
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S+8))) = I + T + 36
	dt = ap + 12
	bO = I
	bP = dt
	p = I + dt
	a0 = T
	a1 = ao
	a2 = ap
	goto o
b2:
	dr = *(*int32)(unsafe.Add(a, uint32(aY+32)))
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	bO = an
	bP = dr
	p = aY
	a0 = aV
	a1 = aW
	a2 = aX
	goto o
k:
	bJ = bF
	aZ = ds
	bK = S
	bL = bG
	bM = bH
	bN = bI
	goto aM
aN:
	m.StepsLeft = d - 1
	gY = Fn9069(m, aZ, 36, 4)
	a = m.M
	d = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		r = R
		s = bJ
		t = aZ
		u = bK
		v = bL
		w = bM
		x = bN
		y = 6
		goto b
	}
	du = gY
	goto aO
aP:
	dv = b + 112
	g1 = *(*int32)(unsafe.Add(a, uint32(dv)))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bX
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = bX
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = bX
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = dw
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = g1
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(dv))) = p
	*(*int32)(unsafe.Add(a, uint32(b+204))) = R + 2
	dy = b + 72
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	U = b - -64
	a3 = dy
	a4 = base.B2i32(dz == dw)
	V = dz
	goto aQ
aR:
	if a4 != 0 {
		bQ = a4
		a6 = V
		goto p
	}
	dA = V & 63
	if dA != 0 {
		bQ = dA
		a6 = V
		goto p
	}
	a5 = b + 16
	goto aS
aT:
	m.StepsLeft = d - 1
	Fn9252(m, a5, U)
	a = m.M
	d = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		r = U
		s = a3
		t = a5
		u = V
		v = a0
		w = a1
		x = a2
		y = 7
		goto b
	}
	goto aU
aV:
	dB = b + 72
	g6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = dB
	dD = g6
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a6 + 1
	hG = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = hG << 1
	dE = b + 96
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aq = b + 88
	bR = dE
	bS = base.B2i32(dF == 0)
	W = dF
	goto aY
aZ:
	if bS != 0 {
		bU = b
		a7 = W
		goto q
	}
	if W&63 != 0 {
		bU = b
		a7 = W
		goto q
	}
	bT = b + 16
	goto a0
a1:
	m.StepsLeft = d - 1
	Fn9252(m, bT, aq)
	a = m.M
	d = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		r = aq
		s = bR
		t = bT
		u = W
		v = a0
		w = a1
		x = a2
		y = 8
		goto b
	}
	goto a2
a3:
	dG = b + 96
	hc = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = dG
	dI = hc
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(bR))) = a7 + 1
	hH = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = hH << 1
	l = 52
	goto a
a7:
	dK = bV + 204
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ
	dL = dK
	goto a8
a9:
	dM = bW
	goto ba
bb:
	m.G0 = c + 160
	m.StepsLeft = d
	return l
}
func Fn9367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, cV, cW, cX, cY, cZ, g, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, N, c, x, f, B, bR, bS, aw, ax, ay int32
	var az, bT, C, D, E, df, dg, dh, di, dj, dk, dl, i, dm, dn, G int32
	var bU, b, aA, bk, do, dp, aB, dq, dr, ds, dt, du, ac, aC, aD, aE int32
	var aF, dv, bV, bW, dw, dx, dy, dz, dA, bX, dB, dC, aG, aH, dD, dE int32
	var dF, dG, dH, dI, dJ, bY, dK, dL, bZ, b0, dM, b1, dN, dO, dP, b2 int32
	var dQ, b3, dR, dS, dT, dU, dV, dW, b4, dX, dY, dZ, d0, d1, aI, aJ int32
	var aK, aL, aM, d2, b5, d3, bl, ad, ae, af, ag, d4, d5, d6, ah, d7 int32
	var b6, d8, d9, ea, b7, ai, aj, S, T, eb, ak, ec, b8, ed, ee, b9 int32
	var ef, eg, U, eh, ca, ei, ej, O, ek, el, em, en, aN, aO, aP, aQ int32
	var eo, ep, bm, F, bn, bo, bp, bq, br, eq, er, cb, es, cc, et, cd int32
	var ce, aR, aS, aT, aU, aV, H, I, J, K, eu, ev, ew, e, ex, cf int32
	var cg, ch, ey, al, V, P, am, ez, eA, eB, eC, eD, bs, an, eE, ci int32
	var bt, cj, ck, cl, eF, cm, eG, cn, co, eH, bu, bv, bw, aW, eI, cp int32
	var eJ, ao, aX, aY, eK, eL, eM, cq, eN, cr, eO, eP, aZ, a0, a1, a2 int32
	var a3, eQ, bx, eR, eS, eT, eU, eV, W, eW, eX, eY, eZ, e0, e1, a4 int32
	var by, bz, bA, bB, cs, e2, e3, e4, e5, e6, e7, e8, ct, e9, cu, Q int32
	var cv, fa, fb, bC, cw, cx, a5, fc, cy, fd, fe, cz, R, ff, fg, fh int32
	var fi, fj, fk, fl, fm, X, fn, fo, fp, cA, fq, cB, cC, a6, a7, a8 int32
	var bD, fr, fs, ft, cD, fu, fv, Y, a9, ba, fw, fx, fy, fz, fA, fB int32
	var bb, fC, fD, fE, fF, bc, bE, bF, bG, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, cE, fO, fP, cF, fQ, fR, fS, fT, fU, fV, fW, bd, fX, fY, fZ int32
	var cG, f0, bH, f1, f2, A, ap, f3, be, f4, L, f5, f6, cH, f7, f8 int32
	var f9, bf, bg, bh, ga, gb, aq, ar, as, gc, bi, at, bj, gd, ge, bI int32
	var cI, cJ, au, Z, av, gf, cK, cL, cM, gg, cN, cO, cP, gh, bJ, bK int32
	var bL, bM, bN, bO, bP, gi, cQ, gj, gk, gl, gm, gn, gp, gq, cR, gr int32
	var gs, gt, gu, gv, gw, gx, cS, gy, gz, aa, bQ, gA, cT, gB, gC, gD int32
	var gE, gF, gG, gH, gI, cU, gJ, gK, gL, gM, gN, gO, gP, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, gQ, gR, gS, gT, gU, gV int32
	var h, gW, gX, gY int32
	var ab, gZ, y, g0, g1, g2, g3, g4, g5 int64
	_ = gB
	z = 0
	cV = m.G1
	if cV == 2 {
		goto l
	}
	N = l0
	c = l1
	x = l2
	f = l3
	B = l4
	bR = z
	bS = z
	aw = z
	ax = z
	ay = z
	az = z
	bT = z
	C = z
	D = z
	E = z
m:
	df = m.G1
	if df == 2 {
		goto n
	}
	i = z
o:
	dm = m.G1
	if dm == 0 {
		goto p
	}
	b = bR
	aA = bS
	bk = bT
q:
	do = m.G1
	if do == 0 {
		goto r
	}
	aB = aA
s:
	dq = m.G1
	if dq == 0 {
		goto t
	}
	ac = aB
	aC = aw
	aD = ax
	aE = ay
	aF = az
u:
	dv = m.G1
	bV = 0
	if base.B2i32(dv == bV)|base.B2i32(i == bV) != 0 {
		goto v
	}
w:
	d1 = m.G1
	if d1 == 0 {
		goto x
	}
	aI = ac
	aJ = aC
	aK = aD
	aL = aE
	aM = aF
y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
A:
	bl = aI
	ad = aJ
	ae = aK
	af = aL
	ag = aM
B:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
D:
	d6 = m.G1
	if d6 != 0 {
		goto E
	}
	ah = b + 80
F:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	b7 = ah
	ai = ad
	aj = ae
	S = af
	T = ag
J:
	eb = m.G1
	if eb != 0 {
		goto K
	}
	ak = b + 80
L:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
	b9 = B
N:
	ef = m.G1
	if ef == 0 {
		goto O
	}
	U = b9
P:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
	O = x
R:
	ek = m.G1
	if ek == 0 {
		goto S
	}
	aN = O
	aO = ak
	aP = ai
	aQ = aj
T:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	bm = aN
	F = U
	bn = aO
	bo = aP
	bp = aQ
	bq = S
	br = T
e:
	eq = m.G1
	if eq == 0 {
		goto W
	}
	aR = bm
	aS = bn
	aT = bo
	aU = bp
	aV = bq
	H = br
	I = C
	J = D
	K = E
X:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 7) != 0 {
		goto Y
	}
	e = aR
Z:
	ex = m.G1
	if ex == 0 {
		goto aa
	}
	al = aS
	V = aT
	P = aU
	am = aV
ab:
	ez = m.G1
	if ez == 0 {
		goto ac
	}
	bu = F
	bv = al
	bw = V
	aW = am
ad:
	eI = m.G1
	if eI == 0 {
		goto ae
	}
	ao = bu
	aX = bv
	aY = bw
af:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(i == 8) != 0 {
		goto ag
	}
ah:
	eM = m.G1
	if eM == 0 {
		goto ai
	}
	aZ = ao
	a0 = aX
	a1 = aY
	a2 = P
	a3 = aW
aj:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(i == 9) != 0 {
		goto ak
	}
	cB = aZ
al:
	cC = a0
	a6 = a1
	a7 = a2
	a8 = a3
	bD = cB
am:
	fr = m.G1
	if fr == 0 {
		goto an
	}
	Y = f
	a9 = bD
	ba = cC
ao:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 10) != 0 {
		goto ap
	}
	bH = ba
aq:
	f1 = m.G1
	if f1 == 0 {
		goto ar
	}
	A = a9
	ap = bH
as:
	f3 = m.G1
	if f3 == 0 {
		goto at
	}
	be = ap
au:
	f4 = m.G1
	if f4 == 0 {
		goto av
	}
	bf = c
	bg = A
	bh = be
aw:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(i == 11) != 0 {
		goto ax
	}
ay:
	aq = bf
	ar = bg
	as = bh
c:
	gc = m.G1
	if gc == 0 {
		goto az
	}
	bi = aq
	at = ar
	bj = as
aA:
	gd = m.G1
	if gd == 0 {
		goto aB
	}
	au = bi
	Z = at
	av = bj
b:
	gf = m.G1
	if gf == 0 {
		goto aC
	}
aD:
	cK = au
	cL = Z
	cM = av
aE:
	gg = m.G1
	if gg == 0 {
		goto aF
	}
aG:
	cN = cK
	cO = cL
	cP = cM
aH:
	gh = m.G1
	if gh == 0 {
		goto aI
	}
	bJ = cN
	bK = Y
	bL = cO
	bM = cP
	bN = a6
	bO = a7
	bP = a8
f:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(i == 12) != 0 {
		goto aJ
	}
aK:
	gP = m.G1
	if gP == 0 {
		goto aL
	}
	m.StepsLeft = d
	return
l:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 60
	cZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	da = *(*int32)(unsafe.Add(a, uint32(g)+44))
	db = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+56))
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = c0
	c = de
	x = c1
	f = c2
	B = c3
	bR = c4
	bS = c5
	aw = c6
	ax = c7
	ay = c8
	az = c9
	bT = da
	C = db
	D = dc
	E = dd
	goto m
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = w
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = bk
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = v
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 60
	m.StepsLeft = d
	return
n:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	i = dl
	goto o
p:
	dn = m.G0
	G = dn - 176
	m.G0 = G
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(G)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = ab
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = G
	aA = base.B2i32(bU != 4)
	bk = bU
	goto q
r:
	if aA != 0 {
		b7 = aA
		ai = aw
		aj = ax
		S = ay
		T = az
		goto J
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+472)))
	aB = base.B2i32(2 < uint32(dp))
	goto s
t:
	if aB != 0 {
		bl = aB
		ad = aw
		ae = ax
		af = ay
		ag = az
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ds = *(*int32)(unsafe.Add(a, uint32(c+204)))
	dt = *(*int32)(unsafe.Add(a, uint32(c+196)))
	du = *(*int32)(unsafe.Add(a, uint32(c+200)))
	ac = du
	aC = dr
	aD = ds
	aE = b + 168
	aF = dt
	goto u
v:
	bW = 0
	dw = m.G1
	if dw == 2 {
		goto aM
	}
	aG = aE
	aH = aF
aN:
	dD = m.G1
	if dD == 2 {
		goto aO
	}
	bY = bW
aP:
	dK = m.G1
	dL = m.G1
	if dL != 0 {
		goto aQ
	}
	bZ = base.B2i32(4294967125 < uint32(aH-171))
aR:
	if bZ != 0 {
		goto aS
	}
	b0 = 1
aT:
	if b0 != 0 {
		goto aU
	}
aV:
	dP = m.G1
	if dP == 0 {
		goto aW
	}
g:
	d0 = m.G1
	if d0 == 1 {
		j = c
		k = x
		l = f
		n = B
		o = ac
		p = aC
		q = aD
		r = aE
		s = aF
		t = C
		u = D
		v = E
		w = 0
		goto a
	}
	goto w
aM:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bX)))
	dC = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	aG = dB
	aH = dC
	goto aN
aX:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aG
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aH
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	goto g
aO:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bY = dJ
	goto aP
aQ:
	bZ = bW
	goto aR
aS:
	b0 = dK
	goto aT
aU:
	dM = m.G1
	b1 = 0
	if base.B2i32(dM == b1)|base.B2i32(bY == b1) != 0 {
		goto aY
	}
aZ:
	dO = m.G1
	if dO == 0 {
		goto a0
	}
	goto aV
aY:
	m.StepsLeft = d - 1
	Fn9640(m, 16979541, 16906655, 723, 16858389)
	a = m.M
	d = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aX
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	b2 = aH << 1
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+uint32(_consts[91]))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+uint32(_consts[92]))))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dQ - b3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b3 + 18098688
	goto g
x:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gZ
	aI = aD - ac
	aJ = ac - aC
	aK = b + 72
	aL = c + 4
	aM = c + 276
	goto y
z:
	m.StepsLeft = d - 1
	Fn9118(m, aL, aM, aJ, aI, 108, aK)
	a = m.M
	d = m.StepsLeft
	b5 = 1
	d3 = m.G1
	if d3 == b5 {
		j = c
		k = x
		l = f
		n = B
		o = aI
		p = aJ
		q = aK
		r = aL
		s = aM
		t = C
		u = D
		v = E
		w = b5
		goto a
	}
	goto A
C:
	m.StepsLeft = d - 1
	Fn9258(m, c)
	a = m.M
	d = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = c
		k = x
		l = f
		n = B
		o = bl
		p = ad
		q = ae
		r = af
		s = ag
		t = C
		u = D
		v = E
		w = 2
		goto a
	}
	goto D
E:
	ah = bl
	goto F
G:
	b6 = 1
	m.StepsLeft = d - 1
	Fn9408(m, c, ah, b6, 0, B)
	a = m.M
	d = m.StepsLeft
	d8 = m.G1
	if d8 == b6 {
		j = c
		k = x
		l = f
		n = B
		o = ah
		p = ad
		q = ae
		r = af
		s = ag
		t = C
		u = D
		v = E
		w = 3
		goto a
	}
	goto H
I:
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	bm = x
	F = ea
	bn = ah
	bo = ad
	bp = ae
	bq = af
	br = ag
	goto e
K:
	ak = b7
	goto L
M:
	b8 = 0
	m.StepsLeft = d - 1
	ed = Fn9311(m, c, ak, b8, b8, B)
	a = m.M
	d = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = c
		k = x
		l = f
		n = B
		o = ak
		p = ai
		q = aj
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 4
		goto a
	}
	b9 = ed
	goto N
O:
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	U = eg
	goto P
Q:
	ca = 1
	m.StepsLeft = d - 1
	ei = Fn9349(m, c, U, ca)
	a = m.M
	d = m.StepsLeft
	ej = m.G1
	if ej == ca {
		j = c
		k = x
		l = f
		n = U
		o = ak
		p = ai
		q = aj
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 5
		goto a
	}
	O = ei
	goto R
S:
	el = base.B2i32(O == 0)
	if O == 0 {
		bm = O
		F = U
		bn = el
		bo = ai
		bp = aj
		bq = S
		br = T
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(O+8)))
	en = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aN = en
	aO = c + 4
	aP = c + 276
	aQ = em
	goto T
U:
	m.StepsLeft = d - 1
	Fn9114(m, aO, aP, aQ, aN, 295)
	a = m.M
	d = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		j = c
		k = aN
		l = f
		n = U
		o = aO
		p = aP
		q = aQ
		r = S
		s = T
		t = C
		u = D
		v = E
		w = 6
		goto a
	}
	goto V
W:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	cb = c + 28
	es = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = es + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	cd = 32
	if er == 134 {
		goto a1
	}
	ce = 0
a2:
	aR = ce
	aS = cc
	aT = et
	aU = b - -64
	aV = b + 56
	H = b + 48
	I = b + 40
	J = b + cd
	K = b + 24
	goto X
a1:
	ce = cd
	goto a2
Y:
	m.StepsLeft = d - 1
	ev = Fn9154(m, aT, aS, aR, aU, aV, H, I, J, K)
	a = m.M
	d = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = c
		k = aR
		l = f
		n = F
		o = aS
		p = aT
		q = aU
		r = aV
		s = H
		t = I
		u = J
		v = K
		w = 7
		goto a
	}
	e = ev
	goto Z
aa:
	cf = 8
	cg = *(*int32)(unsafe.Add(a, uint32(F+cf)))
	*(*int32)(unsafe.Add(a, uint32(e+cf))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+112))
	al = ey
	V = ch
	P = cg
	am = base.B2i32(ch == 0)
	goto ab
ac:
	if am == 0 {
		goto a3
	}
	if al != 0 {
		goto a4
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eD == 0 {
		goto a5
	}
	an = b + 96
d:
	eE = *(*int32)(unsafe.Add(a, uint32(an+4)))
	cj = an
	ck = eE
a6:
	cl = e + 16
	*(*int32)(unsafe.Add(a, uint32(cl))) = F
	eF = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = eF + (ck - P)
	cm = e + 20
	eG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(f+4)))
	co = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int64)(unsafe.Add(a, uint32(cm))) = base.I64_extend_i32_u(eG-cn)<<32 | base.I64_extend_i32_u(cn-co)
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = g0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bu = eH
	bv = cm
	bw = co
	aW = cl
	goto ad
a5:
	ci = b + 80
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bt == 0 {
		bJ = c
		bK = f
		bL = F
		bM = ci
		bN = bt
		bO = P
		bP = am
		goto f
	}
	cj = ci
	ck = bt
	goto a6
h:
	bs = V + 8
	if bs == 0 {
		bJ = c
		bK = f
		bL = F
		bM = bs
		bN = V
		bO = P
		bP = am
		goto f
	}
	an = bs
	goto d
a3:
	if al == 0 {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eB = *(*int32)(unsafe.Add(a, uint32(V+12)))
	eC = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if uint32(eA+al) <= uint32(eB+eC) {
		goto h
	}
	an = b + 108
	goto d
a4:
	an = b + 108
	goto d
ae:
	cp = 0
	if bu == cp {
		cC = bv
		a6 = bw
		a7 = P
		a8 = aW
		bD = cp
		goto am
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = b + 88
	aX = c + 156
	aY = eJ
	goto af
ag:
	m.StepsLeft = d - 1
	Fn9144(m, aX, aY, ao)
	a = m.M
	d = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		j = c
		k = e
		l = f
		n = ao
		o = aX
		p = aY
		q = P
		r = aW
		s = H
		t = I
		u = J
		v = K
		w = 8
		goto a
	}
	goto ah
ai:
	cq = c + 28
	eN = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = eN + 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g2
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+104)))
	aZ = eP
	a0 = cr
	a1 = eO
	a2 = b + 16
	a3 = b + 8
	goto aj
ak:
	bx = 0
	eR = m.G1
	if eR == 2 {
		goto a7
	}
	a4 = a1
	by = a0
	bz = aZ
	bA = a2
	bB = a3
	cs = bx
a8:
	e2 = m.G1
	if e2 == 2 {
		goto a9
	}
	ct = bx
ba:
	e9 = m.G1
	if e9 == 0 {
		goto bb
	}
	Q = cs
	cv = bx
bc:
	fa = m.G1
	if fa == 0 {
		goto bd
	}
be:
	fc = m.G1
	cy = 0
	if base.B2i32(fc == cy)|base.B2i32(ct == cy) != 0 {
		goto bf
	}
	cz = Q
bg:
	R = cz
bh:
	ff = m.G1
	if ff == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fq = m.G1
	if fq == 1 {
		j = c
		k = e
		l = f
		n = aZ
		o = a0
		p = a1
		q = a2
		r = a3
		s = H
		t = I
		u = J
		v = K
		w = 9
		goto a
	}
	cB = cA
	goto al
a7:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 24
	eV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	eX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a4 = eW
	by = e1
	bz = eX
	bA = eY
	bB = eZ
	cs = e0
	goto a8
bj:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = Q
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 24
	cA = 0
	goto i
a9:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	ct = e8
	goto ba
bb:
	cu = *(*int32)(unsafe.Add(a, uint32(a4)))
	Q = cu
	cv = base.B2i32(cu == 0)
	goto bc
bd:
	if cv != 0 {
		goto j
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cw = fb - bC
	cx = Q + bC
	a5 = (-12 - cx) & 3
	if uint32(cw) < uint32(a5) {
		goto j
	}
	if !(uint32(cw-a5) < 24) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = a5 + bC + 24
		R = a5 + (cx + 12)
		goto bh
	}
j:
	goto be
bf:
	m.StepsLeft = d - 1
	fd = Fn9069(m, a4, 24, 4)
	a = m.M
	d = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bj
	}
	cz = fd
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = by
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(bz)
	fg = 5
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(fg)
	g3 = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = g4
	cA = R
	goto i
an:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = bD
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(e+52))) = g5
	fs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(e+68))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if ft == 23 {
		goto bk
	}
bl:
	Y = c + 4
	a9 = e + 28
	ba = c + 364
	goto ao
bk:
	cD = e + 2
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	fv = fu | 4
	*(*uint16)(unsafe.Add(a, uint32(cD))) = uint16(fv)
	goto bl
ap:
	fx = m.G1
	if fx == 2 {
		goto bm
	}
	bc = Y
	bE = ba
	bF = 16848730
	bG = 4
bn:
	fG = m.G1
	fH = m.G1
	if fH == 2 {
		goto bo
	}
	cE = 0
bp:
	if base.B2i32(fG == 0)|base.B2i32(cE == 0) != 0 {
		goto bq
	}
	cF = bc
br:
	fQ = m.G1
	if fQ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f0 = m.G1
	if f0 == 1 {
		j = c
		k = e
		l = Y
		n = a9
		o = ba
		p = a6
		q = a7
		r = a8
		s = H
		t = I
		u = J
		v = K
		w = 10
		goto a
	}
	bH = cG
	goto aq
bm:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 16
	fB = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(bb)))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = fC
	bE = fD
	bF = fE
	bG = fF
	goto bn
bt:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bG
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	cG = 0
	goto k
bo:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cE = fN
	goto bp
bq:
	m.StepsLeft = d - 1
	fO = Fn9108(m, bc, bE, bF, bG, 2)
	a = m.M
	d = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bt
	}
	cF = fO
	goto br
bs:
	cG = cF
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bH
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	A = f2
	ap = bk - 4
	goto as
at:
	switch ap {
	case 0:
	case 1:
		bi = c
		at = A
		bj = ap
		goto aA
	default:
		au = c
		Z = A
		av = ap
		goto b
	}
	be = base.B2i32(A == 0)
	goto au
av:
	if be != 0 {
		aq = c
		ar = A
		as = be
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		au = c
		Z = A
		av = L
		goto b
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if f5 != 14 {
		au = c
		Z = A
		av = L
		goto b
	}
	f6 = base.B2i32(A != 3)
	if A != 3 {
		aq = c
		ar = f6
		as = L
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+472)))
	f7 = base.B2i32(3 < uint32(cH))
	if 3 < uint32(cH) {
		aq = c
		ar = f7
		as = L
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bf = c + 276
	bg = f8
	bh = f9
	goto aw
ax:
	m.StepsLeft = d - 1
	Fn9114(m, Y, bf, bg, bh, 24)
	a = m.M
	d = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = bf
		k = e
		l = Y
		n = bg
		o = bh
		p = a6
		q = a7
		r = a8
		s = H
		t = I
		u = J
		v = K
		w = 11
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 4
	cK = aq
	cL = ar
	cM = as
	goto aE
aB:
	if at != 0 {
		au = bi
		Z = at
		av = bj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	ge = *(*int32)(unsafe.Add(a, uint32(bi+196)))
	bI = *(*int32)(unsafe.Add(a, uint32(ge*12)+uint32(_consts[93])))
	if 8 < uint32(bI) {
		goto bu
	}
	cI = 0
bv:
	if bI == 50 {
		goto bw
	}
	cJ = cI
bx:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cJ
	cN = bI
	cO = at
	cP = bj
	goto aH
bu:
	cI = 2
	goto bv
bw:
	cJ = 5
	goto bx
aC:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = Z
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	goto aG
aI:
	m.G0 = b + 176
	m.StepsLeft = d
	return
aJ:
	cQ = 0
	gj = m.G1
	if gj == 2 {
		goto by
	}
	cR = cQ
bz:
	gr = m.G1
	if gr == 2 {
		goto bA
	}
	cS = cQ
bB:
	gy = m.G1
	if gy == 0 {
		goto bC
	}
	bQ = cR
bD:
	gA = m.G1
	cT = 0
	if base.B2i32(gA == cT)|base.B2i32(cS == cT) != 0 {
		goto bE
	}
bF:
	gD = m.G1
	if gD == 0 {
		goto bG
	}
bH:
	gO = m.G1
	if gO == 1 {
		j = bJ
		k = e
		l = bK
		n = bL
		o = bM
		p = bN
		q = bO
		r = bP
		s = H
		t = I
		u = J
		v = K
		w = 12
		goto a
	}
	goto aK
by:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cR = gq
	goto bz
bI:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	cU = 4
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + cU
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = bQ
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + cU
	goto bH
bA:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cS = gx
	goto bB
bC:
	gz = m.G0
	aa = gz - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 3217
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 16869588
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(aa))) = 16979560
	bQ = aa
	goto bD
bE:
	m.StepsLeft = d - 1
	gB = Fn9710(m, 18698112, 17008085, bQ)
	a = m.M
	d = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		goto bI
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, cC, cD, cE, cF, cG, f, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, e, i, k, d, v, bk, bl, ah, bm, ai int32
	var aF, aj, ak, al, am, cW, cX, cY, cZ, c0, c1, c2, D, c3, c4, bn int32
	var c5, I, b, an, c6, bo, c7, c8, c9, J, da, bp, bq, db, br, bs int32
	var bt, bu, bv, w, K, bw, ao, bx, n, L, l, by, dc, bz, bA, j int32
	var ap, aq, dd, q, de, bB, df, dg, bC, dh, x, di, N, O, dj, aG int32
	var dk, bD, dl, aH, y, z, A, bE, bF, dm, ar, bG, bH, bI, bJ, dn int32
	var do, bK, aI, dp, bL, dq, dr, ds, dt, du, dv, dw, bM, dx, dy, dz int32
	var dA, dB, dC, dD, bN, dE, dF, E, aJ, dG, bO, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, bP, dP, dQ, dR, dS, dT, bQ, dU, dV, as, at, P, au int32
	var dW, bR, bS, F, G, r, B, o, s, dX, bT, aK, aL, aM, dY, aN int32
	var bU, bV, Q, bW, av, bX, bY, dZ, d0, bZ, d1, d2, aw, ax, H, d3 int32
	var d4, d5, b0, ay, az, b1, b2, aO, b3, aP, d6, aQ, d7, b4, d8, d9 int32
	var ea, b5, b6, b7, aA, aR, aB, eb, ec, ed, b8, ee, b9, ef, ca, aS int32
	var aT, aU, aV, aW, R, aX, aY, aZ, a0, eg, cb, eh, cc, ei, cd, ce int32
	var ej, ek, cf, el, a1, em, a2, en, eo, ep, S, aC, cg, ch, eq, ci int32
	var er, es, cj, ck, cl, cm, et, cn, eu, a3, a4, ev, co, ew, cp, ex int32
	var a5, a6, a7, a8, a9, ba, cq, bb, cr, bc, ey, ez, eA, eB, eC, eD int32
	var t, eE, eF, eG, eH, eI, eJ, eK, eL, aD, cs, bd, be, bf, bg, bh int32
	var bi, eM, eN, eO, eP, eQ, eR, eS, ct, eT, cu, C, cv, eU, eV, bj int32
	var cw, cx, aE, eW, cy, eX, eY, cz, p, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, u, e7, e8, e9, cA, fa, cB, fb, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, fc, fd, fe, ff, fg, fh, g, fi, fj int32
	var fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs int64
	_ = dH
	h = 0
	cC = m.G1
	if cC == 2 {
		goto k
	}
	e = l0
	i = l1
	k = l2
	d = l3
	v = l4
	bk = h
	bl = h
	ah = h
	bm = h
	ai = h
	aF = h
	aj = h
	ak = h
	al = h
	am = h
l:
	cW = m.G1
	if cW == 2 {
		goto m
	}
	D = h
n:
	c3 = m.G1
	if c3 == 0 {
		goto o
	}
	I = bk
	b = bl
	an = bm
p:
	c6 = m.G1
	bo = 0
	if base.B2i32(c6 == bo)|base.B2i32(D == bo) != 0 {
		goto q
	}
r:
	c8 = m.G1
	if c8 == 0 {
		goto s
	}
	J = an
t:
	da = m.G1
	if da == 0 {
		goto u
	}
	br = I
	bs = ah
	bt = aF
	bu = aj
	bv = ak
	w = am
v:
	K = br
	bw = bs
	ao = J
	bx = ai
	n = bt
	L = bu
	l = bv
	by = al
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dc = m.G1
	if dc == 0 {
		goto x
	}
	j = bw
	ap = bx
	aq = by
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	aI = ap
A:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(D == 1) != 0 {
		goto B
	}
C:
	dV = m.G1
	if dV == 0 {
		goto D
	}
	as = j
	at = aI
	P = n
	au = l
c:
	dW = m.G1
	if dW == 0 {
		goto E
	}
	bR = P
	bS = au
F:
	F = as
	G = at
	r = bR
	B = L
	o = bS
	s = aq
d:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	aL = K
	aM = ao
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	bU = aL
	bV = aM
J:
	Q = bU
	bW = F
	av = bV
	bX = G
	bY = B
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dZ = m.G1
	if dZ == 0 {
		goto L
	}
	aw = bW
	ax = bX
	H = bY
M:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(D == 2) != 0 {
		goto N
	}
O:
	d5 = m.G1
	if d5 == 0 {
		goto P
	}
	b2 = Q
	aO = aw
	b3 = av
	aP = ax
Q:
	d6 = m.G1
	if d6 == 0 {
		goto R
	}
	aA = b2
	aR = aO
	aB = b3
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(D == 3) != 0 {
		goto T
	}
	b8 = k
U:
	ee = m.G1
	if ee == 0 {
		goto V
	}
	ca = b8
W:
	aS = ca
	aT = aA
	aU = aR
	aV = aB
	aW = aP
	R = r
	aX = H
	aY = o
	aZ = s
	a0 = w
e:
	eg = m.G1
	if eg == 0 {
		goto X
	}
	a7 = e
	a8 = i
	a9 = aS
	ba = d
	cq = aT
	bb = aU
	cr = aV
	bc = aW
Y:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(D == 4) != 0 {
		goto Z
	}
	cB = R
aa:
	fb = m.G1
	if fb == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 60
	cG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = cH
	i = cV
	k = cI
	d = cJ
	v = cK
	bk = cL
	bl = cM
	ah = cN
	bm = cO
	ai = cP
	aF = cQ
	aj = cR
	ak = cS
	al = cT
	am = cU
	goto l
b:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ag
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = af
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 60
	m.StepsLeft = c
	return 0
m:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	D = c2
	goto n
o:
	c4 = m.G0
	bn = c4 - 80
	m.G0 = bn
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	I = e + 156
	b = bn
	an = c5
	goto p
q:
	m.StepsLeft = c - 1
	Fn9144(m, I, an, d)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		T = e
		U = i
		V = k
		W = d
		X = I
		Y = ah
		Z = an
		aa = ai
		ab = aF
		ac = aj
		ad = ak
		ae = al
		af = am
		ag = 0
		goto b
	}
	goto r
s:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = c9
	goto t
u:
	if J != 0 {
		bp = 0
		bq = base.B2i32(J != 1)
		db = *(*int32)(unsafe.Add(a, uint32(d+4)))
		br = db
		bs = bq
		bt = 2
		bu = bp
		bv = bq & base.B2i32(k != bp)
		w = e + 172
		goto v
	}
	aS = k
	aT = I
	aU = ah
	aV = J
	aW = ai
	R = 2
	aX = aj
	aY = ak
	aZ = al
	a0 = am
	goto e
x:
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	j = bz
	ap = bA
	aq = bA - 48
	goto y
z:
	switch aq {
	case 0:
		goto ac
	case 1:
		y = j
		z = ap
		A = l
		goto a
	default:
	}
	bE = base.B2i32(ap != 142)
	if bE == 0 {
		goto ad
	}
	aI = bE
	goto A
a:
	as = y
	at = z
	P = n & 65533
	au = A
	goto c
ac:
	q = *(*int32)(unsafe.Add(a, uint32(j+24)))
	de = base.B2i32(q == 0)
	if q == 0 {
		y = q
		z = de
		A = l
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q+16)))
	df = base.B2i32(bB != 1)
	if bB != 1 {
		y = q
		z = df
		A = l
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	bC = dg & 8
	if bC != 0 {
		y = q
		z = bC
		A = l
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q+20)))
	x = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = base.B2i32(x == 0)
	if x == 0 {
		y = x
		z = di
		A = l
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	O = base.B2i32(N == 86)
	if O == 0 {
		goto ae
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	aH = dl & 32
	if aH != 0 {
		as = aH
		at = N
		P = n
		au = O
		goto c
	}
	y = aH
	z = N
	A = O
	goto a
ae:
	dj = base.B2i32(N != 142)
	if N != 142 {
		y = x
		z = dj
		A = O
		goto a
	}
	aG = x + 2
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	bD = dk | 18
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(bD)
	as = aG
	at = bD
	P = n
	au = O
	goto c
ad:
	bF = j + 2
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	ar = dm | 18
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(ar)
	bG = (L | (l ^ -1)) & 1
	if bG != 0 {
		F = j
		G = bG
		r = n
		B = L
		o = l
		s = ar
		goto d
	}
	bH = 1
	bI = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if bI != 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(j+40)))
		dn = *(*int32)(unsafe.Add(a, uint32(j+24)))
		do = *(*int32)(unsafe.Add(a, uint32(w)))
		bK = dn + do
		F = bK
		G = bJ
		r = n
		B = base.B2i32(bJ != bK)
		o = bH
		s = ar
		goto d
	}
	F = j
	G = bI
	r = n
	B = 0
	o = bH
	s = ar
	goto d
B:
	bL = 0
	dq = m.G1
	if dq == 2 {
		goto af
	}
	bM = bL
ag:
	dx = m.G1
	if dx == 2 {
		goto ah
	}
	bN = bL
ai:
	dE = m.G1
	if dE == 0 {
		goto aj
	}
	aJ = bM
ak:
	dG = m.G1
	bO = 0
	if base.B2i32(dG == bO)|base.B2i32(bN == bO) != 0 {
		goto al
	}
am:
	dJ = m.G1
	if dJ == 0 {
		goto an
	}
ao:
	bQ = 1
	dU = m.G1
	if dU == bQ {
		T = e
		U = i
		V = k
		W = d
		X = K
		Y = j
		Z = ao
		aa = aI
		ab = n
		ac = L
		ad = l
		ae = aq
		af = w
		ag = bQ
		goto b
	}
	goto C
af:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bM = dw
	goto ag
ap:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bP
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aJ
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bP
	goto ao
ah:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bN = dD
	goto ai
aj:
	dF = m.G0
	E = dF - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 5033
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 16807670
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(E))) = 16979458
	aJ = E
	goto ak
al:
	m.StepsLeft = c - 1
	dH = Fn9710(m, 18698112, 17008085, aJ)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bR = P | 4
	bS = 0
	goto F
G:
	bT = K + 4
	aK = ao - 1
	if aK != 0 {
		K = bT
		bw = F
		ao = aK
		bx = G
		n = r
		L = B
		l = o
		by = s
		goto w
	}
	aL = bT
	aM = aK
	goto H
I:
	if B&o == 0 {
		aS = k
		aT = aL
		aU = F
		aV = aM
		aW = G
		R = r
		aX = B
		aY = o
		aZ = s
		a0 = w
		goto e
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bU = aN
	bV = aN
	goto J
L:
	d0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d0+Q)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bZ+40)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bZ+44)))
	aw = d2
	ax = b - -64
	H = d1
	goto M
N:
	m.StepsLeft = c - 1
	Fn9079(m, ax, H, aw)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		T = e
		U = i
		V = k
		W = d
		X = Q
		Y = aw
		Z = av
		aa = ax
		ab = r
		ac = H
		ad = o
		ae = s
		af = w
		ag = 2
		goto b
	}
	goto O
P:
	b0 = Q + 4
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = av + 1
	b1 = base.B2i32(uint32(az) < uint32(ay))
	if uint32(az) < uint32(ay) {
		Q = b0
		bW = ay
		av = az
		bX = b1
		bY = H
		goto K
	}
	b2 = b0
	aO = ay
	b3 = az
	aP = b1
	goto Q
R:
	aQ = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(d+aQ)))
	b4 = 2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+aO<<(uint(b4)%32)-aQ)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	b5 = 18089784
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d8+b4))))
	if b6&aQ != 0 {
		goto aq
	}
	b7 = b5 & (b6 << 28 >> 31)
ar:
	aA = b7
	aR = b5
	aB = b + 56
	goto S
aq:
	b7 = 18089760
	goto ar
T:
	m.StepsLeft = c - 1
	ec = Fn9382(m, e, aA, k, aB)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		T = e
		U = i
		V = k
		W = d
		X = aA
		Y = aR
		Z = aB
		aa = aP
		ab = r
		ac = H
		ad = o
		ae = s
		af = w
		ag = 3
		goto b
	}
	b8 = ec
	goto U
V:
	b9 = b - -64
	ef = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	m.StepsLeft = c - 1
	Fn4506(m, ef)
	a = m.M
	c = m.StepsLeft
	ca = b9
	goto W
X:
	cb = e + 28
	eh = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = eh + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if v == 0 {
		goto as
	}
	ei = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cd = *(*int32)(unsafe.Add(a, uint32(e+172)))
	ce = ei - cd
	if i == 0 {
		a1 = ce
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = ce
	aC = ej - cd
g:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if cg != 0 {
		goto at
	}
	cl = S
au:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl - aC
	if i == 0 {
		goto av
	}
	et = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(i+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(e+172)))
	a3 = et - cn
	a4 = cn - eu
h:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	if v == 0 {
		goto aw
	}
	ew = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(e+172)))
	a5 = ew - cp
	a6 = cp - ex
ax:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	fm = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(d)))
	fo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fn
	a7 = R & 65535
	a8 = b + 24
	a9 = b + 16
	ba = b + 8
	cq = a6
	bb = cc
	cr = a5
	bc = ev
	goto Y
f:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if em == 0 {
		goto ay
	}
	en = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+8)))
	S = a1
	aC = ep
	goto g
az:
	ek = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(e+172)))
	el = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = ek - cf
	aC = el - cf
	goto g
as:
	if i != 0 {
		goto az
	}
	a1 = 0
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = a2
	a4 = a2
	goto h
at:
	ch = 4
	eq = *(*int32)(unsafe.Add(a, uint32(d+ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(eq+cg<<2-ch)))
	er = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	es = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	cj = er + es
	if uint32(S) < uint32(cj) {
		goto aA
	}
	ck = S
aB:
	cl = ck
	goto au
aA:
	ck = cj
	goto aB
av:
	cm = 0
	a3 = cm
	a4 = cm
	goto h
aw:
	co = 0
	a5 = co
	a6 = co
	goto ax
Z:
	ez = m.G1
	if ez == 2 {
		goto aC
	}
	aD = bc
	cs = h
	bd = bb
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = b
aD:
	eM = m.G1
	if eM == 2 {
		goto aE
	}
	ct = h
aF:
	eT = m.G1
	if eT == 0 {
		goto aG
	}
	C = cs
	cv = h
aH:
	eU = m.G1
	if eU == 0 {
		goto aI
	}
aJ:
	eW = m.G1
	cy = 0
	if base.B2i32(eW == cy)|base.B2i32(ct == cy) != 0 {
		goto aK
	}
	cz = C
aL:
	p = cz
aM:
	eZ = m.G1
	if eZ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fa = m.G1
	if fa == 1 {
		T = a7
		U = a8
		V = a9
		W = ba
		X = cq
		Y = bb
		Z = cr
		aa = bc
		ab = R
		ac = aX
		ad = aY
		ae = aZ
		af = a0
		ag = 4
		goto b
	}
	cB = cA
	goto aa
aC:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 32
	eD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(t)))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aD = eE
	cs = eK
	bd = eL
	be = eF
	bf = eG
	bg = eH
	bh = eI
	bi = eJ
	goto aD
aO:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = C
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 32
	cA = 0
	goto i
aE:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ct = eS
	goto aF
aG:
	cu = *(*int32)(unsafe.Add(a, uint32(aD)))
	C = cu
	cv = base.B2i32(cu == 0)
	goto aH
aI:
	if cv != 0 {
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cw = eV - bj
	cx = C + bj
	aE = (-12 - cx) & 3
	if uint32(cw) < uint32(aE) {
		goto j
	}
	if !(uint32(cw-aE) < 40) {
		*(*int32)(unsafe.Add(a, uint32(C+8))) = aE + bj + 40
		p = aE + (cx + 12)
		goto aM
	}
j:
	goto aJ
aK:
	m.StepsLeft = c - 1
	eX = Fn9069(m, aD, 40, 4)
	a = m.M
	c = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto aO
	}
	cz = eX
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bd
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(be)
	e0 = 87
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(e0)
	fp = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fs
	cA = p
	goto i
ab:
	m.G0 = b + 80
	m.StepsLeft = c
	return cB
}
func Fn9472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, cl, cm, cn, co, cp, K, cq, cr, cs, ct, cu, c, q, l, bH int32
	var n, cv, cw, cx, cy, cz, cA, cB, k, cC, cD, o, cE, bI, aU, cF int32
	var bJ, cG, cH, C, cI, bK, cJ, aV, t, cK, bL, cL, cM, aW, cN, D int32
	var x, aX, bM, bN, bO, cO, aY, aZ, cP, bP, cQ, cR, cS, cT, cU, cV int32
	var cW, bQ, cX, cY, cZ, c0, c1, c2, c3, bR, c4, c5, L, a0, c6, bS int32
	var c7, c8, c9, da, db, dc, dd, de, bT, df, dg, dh, di, dj, dk, dl int32
	var a1, a2, dm, a3, bU, aw, ax, dn, do, Q, E, dp, dq, dr, bV, ds int32
	var dt, R, ay, du, bW, dv, dw, dx, dy, dz, bX, az, a4, a5, dA, aA int32
	var dB, dC, dD, a6, a7, a8, a9, dE, dF, dG, ba, u, F, G, dH, dI int32
	var dJ, S, dK, dL, dM, dN, dO, T, dP, dQ, dR, dS, dT, p, bb, s int32
	var v, bc, U, dU, dV, dW, dX, dY, V, W, dZ, d0, d1, d2, d3, bY int32
	var bZ, aB, aC, H, d4, b0, d5, d6, d7, d8, b1, X, d9, ea, I, b2 int32
	var eb, ec, ed, ee, b3, Y, ef, eg, b4, b5, eh, ei, ej, ek, b6, aD int32
	var el, em, bd, en, eo, ep, y, aE, be, Z, aa, ab, eq, er, es, b7 int32
	var et, eu, ac, ad, ev, ew, ex, ey, ez, z, bf, ae, af, ag, ah, eA int32
	var eB, eC, eD, eE, ai, aj, eF, eG, eH, eI, eJ, aF, ak, bg, bh, bi int32
	var bj, eK, al, eL, eM, eN, aG, bk, aH, aI, eO, aJ, bl, b8, aK, bm int32
	var eP, eQ, eR, A, bn, am, an, ao, ap, eS, eT, eU, eV, eW, aq, ar int32
	var eX, eY, eZ, e0, e1, N, bo, as, aL, aM, aN, e2, e3, e4, e5, e6 int32
	var aO, aP, e7, e8, e9, aQ, bp, bq, br, bs, bt, fa, fb, fc, bu, bv int32
	var bw, bx, by, bz, fd, b9, fe, ff, fg, fh, fi, fj, fk, ca, fl, fm int32
	var fn, fo, fp, fq, fr, cb, fs, ft, O, bA, fu, cc, fv, fw, fx, fy int32
	var fz, fA, fB, fC, cd, fD, fE, fF, fG, fH, fI, fJ, bB, ce, cf, cg int32
	var ch, ci, fK, fL, d, e, f, g, h, i, fM, fN, fO, fP, fQ, fR int32
	var P, fS, fT, fU int32
	var fV, r, fW, aR, B, bC, bD, J, w, at, au, bE, av, aS, bF, bG float64
	var cj, j float64
	var ck int64
	_, _, _ = c7, eO, fv
	aT = 0
	cl = m.G1
	if cl == 2 {
		goto e
	}
	c = l0
	q = l1
	l = l2
	bH = aT
	n = aT
	r = float64(0)
f:
	cv = m.G1
	if cv == 2 {
		goto g
	}
	k = aT
h:
	cC = m.G1
	if cC == 0 {
		goto i
	}
	o = bH
j:
	cE = m.G1
	if cE == 0 {
		goto k
	}
	aU = q
	aR = r
l:
	cF = m.G1
	bJ = 0
	if base.B2i32(cF == bJ)|base.B2i32(k == bJ) != 0 {
		goto m
	}
n:
	cH = m.G1
	if cH == 0 {
		goto o
	}
	C = aU
	B = aR
p:
	cI = m.G1
	if cI == 0 {
		goto q
	}
	aV = l
	t = o
r:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	cM = m.G1
	if cM != 0 {
		goto u
	}
	aW = t
v:
	cN = m.G1
	if cN == 0 {
		goto w
	}
	aY = aW
	aZ = n
x:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	a1 = aY
	a2 = aZ
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
	bU = a1
D:
	aw = bU
	ax = a2
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	Q = aw
	E = ax
b:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	R = C
	ay = Q
J:
	du = m.G1
	if R != 0 {
		goto K
	}
	bW = 1
L:
	if bW != 0 {
		goto M
	}
N:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(k == 6) != 0 {
		goto O
	}
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	bX = R
	az = ay
	a4 = t
	a5 = E
	bC = B
R:
	dA = m.G1
	if dA != 0 {
		goto S
	}
	aA = az + 16
T:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(k == 7) != 0 {
		goto U
	}
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	a6 = aA
	a7 = az
	a8 = a4
	a9 = a5
	bD = bC
X:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 8) != 0 {
		goto Y
	}
Z:
	dG = m.G1
	if dG == 0 {
		goto aa
	}
	ba = a6
	u = a7
	F = a8
	G = a9
	J = bD
ab:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 9) != 0 {
		goto ac
	}
ad:
	dJ = m.G1
	if dJ != 0 {
		goto ae
	}
	S = u + 16
af:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(k == 10) != 0 {
		goto ag
	}
ah:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 11) != 0 {
		goto ai
	}
aj:
	dO = m.G1
	if dO != 0 {
		goto ak
	}
	T = u + 32
al:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(k == 12) != 0 {
		goto am
	}
an:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 13) != 0 {
		goto ao
	}
ap:
	dT = m.G1
	if dT == 0 {
		goto aq
	}
	p = c
	bb = T
	s = u
	v = k
	bc = F
	U = G
	w = J
ar:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(v == 14) != 0 {
		goto as
	}
at:
	dW = m.G1
	if dW == 0 {
		goto au
	}
	V = bb
	W = bc
av:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(v == 15) != 0 {
		goto aw
	}
ax:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(v == 16) != 0 {
		goto ay
	}
az:
	d3 = m.G1
	if d3 == 0 {
		goto aA
	}
	aB = V
	aC = W
	H = U
aB:
	d4 = m.G1
	if aC != 0 {
		goto aC
	}
	b0 = 1
aD:
	if b0 != 0 {
		goto aE
	}
	X = aB
aF:
	d9 = m.G1
	ea = m.G1
	if ea != 0 {
		goto aG
	}
	I = base.B2i32(X&4 == 0)
aH:
	if I != 0 {
		goto aI
	}
	b2 = 1
aJ:
	if b2 != 0 {
		goto aK
	}
	Y = X
aL:
	ef = m.G1
	eg = m.G1
	if eg != 0 {
		goto aM
	}
	b4 = base.B2i32(Y&8 == 0)
aN:
	if b4 != 0 {
		goto aO
	}
	b5 = 1
aP:
	if b5 != 0 {
		goto aQ
	}
	aD = Y
aR:
	el = m.G1
	if el == 0 {
		goto aS
	}
	bd = aD
aT:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(v == 20) != 0 {
		goto aU
	}
aV:
	ep = m.G1
	if ep == 0 {
		goto aW
	}
	y = p
	aE = bd
	be = s
	Z = v
	aa = I
	ab = H
	at = w
aX:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(Z == 21) != 0 {
		goto aY
	}
aZ:
	es = m.G1
	if es == 0 {
		goto a0
	}
	ac = aE
	ad = be
a1:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(Z == 22) != 0 {
		goto a2
	}
a3:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(Z == 23) != 0 {
		goto a4
	}
a5:
	ez = m.G1
	if ez == 0 {
		goto a6
	}
	z = y
	bf = ac
	ae = ad
	af = Z
	ag = aa
	ah = ab
	au = at
a7:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(af == 24) != 0 {
		goto a8
	}
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	ai = bf
	aj = ae
bb:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(af == 25) != 0 {
		goto bc
	}
bd:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(af == 26) != 0 {
		goto be
	}
bf:
	eJ = m.G1
	if eJ == 0 {
		goto bg
	}
	aF = z
	ak = ai
	bg = aj
	bh = af
	bi = ag
	bj = ah
	bE = au
bh:
	eK = m.G1
	if eK == 0 {
		goto bi
	}
	aK = ak
	bm = bg
bj:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(bh == 27) != 0 {
		goto bk
	}
bl:
	eR = m.G1
	if eR == 0 {
		goto bm
	}
	A = aF
	bn = aK
	am = bm
	an = bh
	ao = bi
	ap = bj
	av = bE
bn:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(an == 28) != 0 {
		goto bo
	}
bp:
	eU = m.G1
	if eU == 0 {
		goto bq
	}
	aq = bn
	ar = am
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(an == 29) != 0 {
		goto bs
	}
bt:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(an == 30) != 0 {
		goto bu
	}
bv:
	e1 = m.G1
	if e1 == 0 {
		goto bw
	}
	N = A
	bo = aq
	as = ar
	aL = an
	aM = ao
	aN = ap
	aS = av
bx:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aL == 31) != 0 {
		goto by
	}
bz:
	e4 = m.G1
	if e4 == 0 {
		goto bA
	}
	aO = bo
	aP = as
bB:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aL == 32) != 0 {
		goto bC
	}
bD:
	e9 = m.G1
	if e9 == 0 {
		goto bE
	}
	aQ = N
	bp = aO
	bq = aP
	br = aL
	bs = aM
	bt = aN
	bF = aS
bF:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(br == 33) != 0 {
		goto bG
	}
bH:
	fc = m.G1
	if fc == 0 {
		goto bI
	}
	bu = aQ
	bv = bp
	bw = bq
	bx = br
	by = bs
	bz = bt
	bG = bF
bJ:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(bx == 34) != 0 {
		goto bK
	}
bL:
	fJ = m.G1
	if fJ == 0 {
		goto bM
	}
	bB = bu
	ce = bv
	cf = bw
	cg = bx
	ch = by
	ci = bz
	cj = bG
bN:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(cg == 35) != 0 {
		goto bO
	}
c:
	m.StepsLeft = b
	return
e:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	cr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fV = *(*float64)(unsafe.Add(a, uint32(K)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = cq
	q = cu
	l = cr
	bH = cs
	n = ct
	r = fV
	goto f
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = i
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(P)+20)) = j
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 28
	m.StepsLeft = b
	return
g:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	k = cB
	goto h
i:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	o = cD - 52
	goto j
k:
	switch o {
	case 0:
		bB = c
		ce = q
		cf = l
		cg = k
		ch = o
		ci = n
		cj = r
		goto bN
	default:
		bu = c
		bv = q
		bw = l
		bx = k
		by = o
		bz = n
		bG = r
		goto bJ
	case 3:
	case 17:
		C = q
		B = r
		goto p
	case 31:
		bX = q
		az = l
		a4 = o
		a5 = n
		bC = r
		goto R
	case 56:
		a6 = q
		a7 = l
		a8 = o
		a9 = n
		bD = r
		goto X
	case 72:
		ba = q
		u = l
		F = o
		G = n
		J = r
		goto ab
	case 74:
		p = c
		bb = q
		s = l
		v = k
		bc = o
		U = n
		w = r
		goto ar
	case 85:
		y = c
		aE = q
		be = l
		Z = k
		aa = o
		ab = n
		at = r
		goto aX
	case 86:
		z = c
		bf = q
		ae = l
		af = k
		ag = o
		ah = n
		au = r
		goto a7
	case 87:
		aF = c
		ak = q
		bg = l
		bh = k
		bi = o
		bj = n
		bE = r
		goto bh
	case 90:
		A = c
		bn = q
		am = l
		an = k
		ao = o
		ap = n
		av = r
		goto bn
	case 92:
		N = c
		bo = q
		as = l
		aL = k
		aM = o
		aN = n
		aS = r
		goto bx
	case 93:
		aQ = c
		bp = q
		bq = l
		br = k
		bs = o
		bt = n
		bF = r
		goto bF
	}
	bI = l + 16
	fW = *(*float64)(unsafe.Add(a, uint32(bI)))
	aU = bI
	aR = fW
	goto l
m:
	m.StepsLeft = b - 1
	Fn9230(m, c, aR)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		d = c
		e = aU
		f = l
		g = o
		h = n
		j = aR
		i = 0
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return
q:
	bK = l + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(bK)))
	aV = bK
	t = cJ
	goto r
s:
	m.StepsLeft = b - 1
	Fn9079(m, c, 16948339, 2)
	a = m.M
	b = m.StepsLeft
	bL = 1
	cL = m.G1
	if cL == bL {
		d = c
		e = C
		f = aV
		g = t
		h = n
		j = B
		i = bL
		goto a
	}
	goto t
u:
	aW = aV
	goto v
w:
	D = aW
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if x != 69 {
		goto bQ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(D+16)))
	D = cO
	goto bP
bR:
	aY = D
	aZ = aX
	goto x
bQ:
	if x != 124 {
		goto bS
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D+20))))
	bO = base.B2i32(bN == 0)
	if bN == 0 {
		aw = bO
		ax = x
		goto d
	}
	Q = bO
	E = x
	goto b
bS:
	if x == 83 {
		a1 = D
		a2 = x
		goto B
	}
	aX = base.B2i32(x != 55)
	if x != 55 {
		goto bR
	}
	ck = *(*int64)(unsafe.Add(a, uint32(D+16)))
	bM = base.B2i32(int64(uint64(ck)>>63) == 0)
	if int64(uint64(ck)>>63) == 0 {
		aw = bM
		ax = aX
		goto d
	}
	Q = bM
	E = aX
	goto b
y:
	bP = 0
	cQ = m.G1
	if cQ == 2 {
		goto bT
	}
	bQ = bP
bU:
	cX = m.G1
	if cX == 2 {
		goto bV
	}
	bR = bP
bW:
	c4 = m.G1
	if c4 == 0 {
		goto bX
	}
	a0 = bQ
bY:
	c6 = m.G1
	bS = 0
	if base.B2i32(c6 == bS)|base.B2i32(bR == bS) != 0 {
		goto bZ
	}
b0:
	c9 = m.G1
	if c9 == 0 {
		goto b1
	}
b2:
	dk = m.G1
	if dk == 1 {
		d = c
		e = C
		f = aY
		g = t
		h = aZ
		j = B
		i = 2
		goto a
	}
	goto z
bT:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bQ = cW
	goto bU
b3:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + bT
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = a0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bT
	goto b2
bV:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bR = c3
	goto bW
bX:
	c5 = m.G0
	L = c5 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 412
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 16833901
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 16906670
	*(*int32)(unsafe.Add(a, uint32(L))) = 16979541
	a0 = L
	goto bY
bZ:
	m.StepsLeft = b - 1
	c7 = Fn9710(m, 18698112, 17008085, a0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto b3
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+20))))
	if a3 != 0 {
		Q = a3
		E = a2
		goto b
	}
	bU = a3
	goto D
E:
	m.StepsLeft = b - 1
	Fn9085(m, c, 43)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		d = c
		e = C
		f = aw
		g = t
		h = ax
		j = B
		i = 3
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn9472(m, c, C, t)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		d = c
		e = C
		f = Q
		g = t
		h = E
		j = B
		i = 4
		goto a
	}
	goto H
I:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	ds = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bV+ds-1))))
	R = base.B2i32(uint32((dt-48)&255) < 10)
	ay = bV
	goto J
K:
	bW = du
	goto L
M:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(k == 5) != 0 {
		goto b4
	}
b5:
	goto N
b4:
	m.StepsLeft = b - 1
	Fn9085(m, c, 42)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		d = c
		e = R
		f = ay
		g = t
		h = E
		j = B
		i = 5
		goto a
	}
	goto b5
O:
	m.StepsLeft = b - 1
	Fn9079(m, c, 16962469, 2)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		d = c
		e = R
		f = ay
		g = t
		h = E
		j = B
		i = 6
		goto a
	}
	goto P
Q:
	m.StepsLeft = b
	return
S:
	aA = bX
	goto T
U:
	m.StepsLeft = b - 1
	Fn9242(m, c, aA)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		d = c
		e = aA
		f = az
		g = a4
		h = a5
		j = bC
		i = 7
		goto a
	}
	goto V
W:
	m.StepsLeft = b
	return
Y:
	m.StepsLeft = b - 1
	Fn9079(m, c, 16849188, 3)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		d = c
		e = a6
		f = a7
		g = a8
		h = a9
		j = bD
		i = 8
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return
ac:
	m.StepsLeft = b - 1
	Fn9085(m, c, 40)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		d = c
		e = ba
		f = u
		g = F
		h = G
		j = J
		i = 9
		goto a
	}
	goto ad
ae:
	S = ba
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9242(m, c, S)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		d = c
		e = S
		f = u
		g = F
		h = G
		j = J
		i = 10
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn9085(m, c, 47)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		d = c
		e = S
		f = u
		g = F
		h = G
		j = J
		i = 11
		goto a
	}
	goto aj
ak:
	T = S
	goto al
am:
	m.StepsLeft = b - 1
	Fn9242(m, c, T)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		d = c
		e = T
		f = u
		g = F
		h = G
		j = J
		i = 12
		goto a
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9085(m, c, 41)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = c
		e = T
		f = u
		g = F
		h = G
		j = J
		i = 13
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b
	return
as:
	m.StepsLeft = b - 1
	Fn9085(m, p, 47)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		d = p
		e = bb
		f = s
		g = bc
		h = U
		j = w
		i = 14
		goto a
	}
	goto at
au:
	dX = *(*int32)(unsafe.Add(a, uint32(s+40)))
	dY = *(*int32)(unsafe.Add(a, uint32(s+44)))
	V = dY
	W = dX
	goto av
aw:
	m.StepsLeft = b - 1
	Fn9088(m, p, W, V)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		d = p
		e = V
		f = s
		g = W
		h = U
		j = w
		i = 15
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn9085(m, p, 47)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		d = p
		e = V
		f = s
		g = W
		h = U
		j = w
		i = 16
		goto a
	}
	goto az
aA:
	bY = s + 2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	aB = bZ
	aC = base.B2i32(bZ&16 == 0)
	H = bY
	goto aB
aC:
	b0 = d4
	goto aD
aE:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(v == 17) != 0 {
		goto b6
	}
b7:
	d7 = m.G1
	if d7 != 0 {
		goto b8
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	b1 = d8
b9:
	X = b1
	goto aF
b6:
	m.StepsLeft = b - 1
	Fn9085(m, p, 109)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		d = p
		e = aB
		f = s
		g = aC
		h = H
		j = w
		i = 17
		goto a
	}
	goto b7
b8:
	b1 = aB
	goto b9
aG:
	I = aC
	goto aH
aI:
	b2 = d9
	goto aJ
aK:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(v == 18) != 0 {
		goto ca
	}
cb:
	ed = m.G1
	if ed != 0 {
		goto cc
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	b3 = ee
cd:
	Y = b3
	goto aL
ca:
	m.StepsLeft = b - 1
	Fn9085(m, p, 105)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		d = p
		e = X
		f = s
		g = I
		h = H
		j = w
		i = 18
		goto a
	}
	goto cb
cc:
	b3 = X
	goto cd
aM:
	b4 = I
	goto aN
aO:
	b5 = ef
	goto aP
aQ:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(v == 19) != 0 {
		goto ce
	}
cf:
	ej = m.G1
	if ej != 0 {
		goto cg
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	b6 = ek
ch:
	aD = b6
	goto aR
ce:
	m.StepsLeft = b - 1
	Fn9085(m, p, 120)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		d = p
		e = Y
		f = s
		g = I
		h = H
		j = w
		i = 19
		goto a
	}
	goto cf
cg:
	b6 = Y
	goto ch
aS:
	em = base.B2i32(aD&128 == 0)
	if aD&128 == 0 {
		goto c
	}
	bd = em
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn9085(m, p, 110)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		d = p
		e = bd
		f = s
		g = I
		h = H
		j = w
		i = 20
		goto a
	}
	goto aV
aW:
	m.StepsLeft = b
	return
aY:
	m.StepsLeft = b - 1
	Fn9079(m, y, 16941591, 11)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		d = y
		e = aE
		f = be
		g = aa
		h = ab
		j = at
		i = 21
		goto a
	}
	goto aZ
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(aE+336)))
	et = *(*int32)(unsafe.Add(a, uint32(b7)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b7+9))))
	ac = et
	ad = eu
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn9079(m, y, ac, ad)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		d = y
		e = ac
		f = ad
		g = aa
		h = ab
		j = at
		i = 22
		goto a
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn9085(m, y, 62)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		d = y
		e = ac
		f = ad
		g = aa
		h = ab
		j = at
		i = 23
		goto a
	}
	goto a5
a6:
	m.StepsLeft = b
	return
a8:
	m.StepsLeft = b - 1
	Fn9085(m, z, 34)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		d = z
		e = bf
		f = ae
		g = ag
		h = ah
		j = au
		i = 24
		goto a
	}
	goto a9
ba:
	eD = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	eE = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	ai = eD
	aj = eE
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn9088(m, z, ai, aj)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		d = z
		e = ai
		f = aj
		g = ag
		h = ah
		j = au
		i = 25
		goto a
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn9085(m, z, 34)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = z
		e = ai
		f = aj
		g = ag
		h = ah
		j = au
		i = 26
		goto a
	}
	goto bf
bg:
	m.StepsLeft = b
	return
bi:
	al = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	eL = *(*int32)(unsafe.Add(a, uint32(ak+452)))
	eM = *(*int32)(unsafe.Add(a, uint32(ak+380)))
	eN = *(*int32)(unsafe.Add(a, uint32(ak+388)))
	aG = 0
	bk = eM - 1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(uint32(bk-aG)>>1) + aG
	aI = *(*int32)(unsafe.Add(a, uint32(eN+aH<<2)))
	if aI == al {
		b8 = aH
		goto cj
	}
	eO = base.B2i32(uint32(aI) < uint32(al))
	if uint32(aI) < uint32(al) {
		goto ck
	}
	aJ = aG
cl:
	if uint32(aI) < uint32(al) {
		goto cm
	}
	bl = aH - 1
cn:
	if uint32(aJ) <= uint32(bl) {
		aG = aJ
		bk = bl
		goto ci
	}
	b8 = aJ - 1
cj:
	aK = eL + b8
	bm = al
	goto bj
ck:
	aJ = aH + 1
	goto cl
cm:
	bl = bk
	goto cn
bk:
	m.StepsLeft = b - 1
	Fn9084(m, aF, aK, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		d = aF
		e = aK
		f = bm
		g = bi
		h = bj
		j = bE
		i = 27
		goto a
	}
	goto bl
bm:
	m.StepsLeft = b
	return
bo:
	m.StepsLeft = b - 1
	Fn9085(m, A, 34)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		d = A
		e = bn
		f = am
		g = ao
		h = ap
		j = av
		i = 28
		goto a
	}
	goto bp
bq:
	eV = *(*int32)(unsafe.Add(a, uint32(am+40)))
	eW = *(*int32)(unsafe.Add(a, uint32(am+44)))
	aq = eV
	ar = eW
	goto br
bs:
	m.StepsLeft = b - 1
	Fn9088(m, A, aq, ar)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		d = A
		e = aq
		f = ar
		g = ao
		h = ap
		j = av
		i = 29
		goto a
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn9085(m, A, 34)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		d = A
		e = aq
		f = ar
		g = ao
		h = ap
		j = av
		i = 30
		goto a
	}
	goto bv
bw:
	m.StepsLeft = b
	return
by:
	m.StepsLeft = b - 1
	Fn9085(m, N, 58)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		d = N
		e = bo
		f = as
		g = aM
		h = aN
		j = aS
		i = 31
		goto a
	}
	goto bz
bA:
	e5 = *(*int32)(unsafe.Add(a, uint32(as+40)))
	e6 = *(*int32)(unsafe.Add(a, uint32(as+44)))
	aO = e5
	aP = e6
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn9088(m, N, aO, aP)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		d = N
		e = aO
		f = aP
		g = aM
		h = aN
		j = aS
		i = 32
		goto a
	}
	goto bD
bE:
	m.StepsLeft = b
	return
bG:
	m.StepsLeft = b - 1
	Fn9079(m, aQ, 16865314, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		d = aQ
		e = bp
		f = bq
		g = bs
		h = bt
		j = bF
		i = 33
		goto a
	}
	goto bH
bI:
	m.StepsLeft = b
	return
bK:
	b9 = 0
	fe = m.G1
	if fe == 2 {
		goto co
	}
	ca = b9
cp:
	fl = m.G1
	if fl == 2 {
		goto cq
	}
	cb = b9
cr:
	fs = m.G1
	if fs == 0 {
		goto cs
	}
	bA = ca
ct:
	fu = m.G1
	cc = 0
	if base.B2i32(fu == cc)|base.B2i32(cb == cc) != 0 {
		goto cu
	}
cv:
	fx = m.G1
	if fx == 0 {
		goto cw
	}
cx:
	fI = m.G1
	if fI == 1 {
		d = bu
		e = bv
		f = bw
		g = by
		h = bz
		j = bG
		i = 34
		goto a
	}
	goto bL
co:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	ca = fk
	goto cp
cy:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cd
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bA
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + cd
	goto cx
cq:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cb = fr
	goto cr
cs:
	ft = m.G0
	O = ft - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 501
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 16797142
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 16906670
	*(*int32)(unsafe.Add(a, uint32(O))) = 16979541
	bA = O
	goto ct
cu:
	m.StepsLeft = b - 1
	fv = Fn9710(m, 18698112, 17008085, bA)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto cy
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	Fn9079(m, bB, 16871428, 5)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = bB
		e = ce
		f = cf
		g = ch
		h = ci
		j = cj
		i = 35
		goto a
	}
	goto c
	goto c
}
