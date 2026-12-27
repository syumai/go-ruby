package p59

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p49"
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
	cM = base.B2i32(T == 17159216)
	if T == 17159216 {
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
	Fn2295(m, S, 17159216)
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
	Fn2269(m, ax, 16934528, cZ)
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
	gc = Fn2735(m, ay, c1, 32794, 1610612736, c1, 16)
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
	Fn2745(m)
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
	gh = Fn2867(m, W)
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
	hc = Fn1339(m, aG, E)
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
	Fn1343(m, t, 0, E, aF, t)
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
	Fn6705(m, s)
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
	hV = Fn4695(m, aO, bT, bU, bV, dO)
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
	iJ = Fn2739(m, aX, 8, aY)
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
	d3 = 17889440
c7:
	a0 = v + 16
	a1 = d3
	goto cS
c6:
	d3 = 17889328
	goto c7
cT:
	m.StepsLeft = b - 1
	iP = Fn5724(m, a0, a1, p)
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
	Fn2269(m, b7, 16934567, 0)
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
	Fn3074(m, u, L, n)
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
	Fn6705(m, n)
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
	jK = Fn4695(m, bb, ch, ci, cj, ep)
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
	Fn2888(m, ke)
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
	Fn2296(m, N, 16817952)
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
	Fn2269(m, cz, 16928276, cA)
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
	Fn2269(m, cD, 16928276, cE)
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
func Fn95(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, fd, fe, ff, fg, fh, G, fi, fj, fk, fl, fm, fn, fo, fp, au int32
	var d, e, dc, dd, de, df, B, fq, fr, fs, ft, fu, fv, fw, h, fx int32
	var fy, dg, fz, fA, ab, w, z, W, fB, av, fC, aw, fD, fE, dh, fF int32
	var fG, di, ac, fH, dj, dk, bH, ax, fI, D, dl, fJ, fK, dm, dn, fL int32
	var do, dp, fM, dq, dr, fN, ds, dt, fO, du, dv, fP, dw, dx, fQ, dy int32
	var dz, fR, fS, H, c, g, fT, ay, fU, fV, fW, bI, dA, dB, dC, dD int32
	var fX, ad, fY, dE, fZ, f0, dF, f1, bJ, f2, az, f3, bK, f4, f5, f6 int32
	var f7, f8, aA, f9, ga, gb, gc, aB, bL, bM, bN, gd, ge, gf, gg, gh int32
	var gi, gj, gk, dG, dH, gl, gm, dI, gn, gp, gq, gr, gs, gt, gu, aC int32
	var gv, gw, gx, dJ, gy, E, gz, gA, gB, bO, dK, dL, dM, dN, dO, dP int32
	var bP, I, A, gC, gD, gE, bQ, aD, gF, gG, gH, ae, f, dQ, gI, gJ int32
	var dR, dS, gK, y, gL, gM, gN, aE, gO, bR, gP, gQ, gR, gS, gT, aF int32
	var gU, gV, gW, gX, bS, aG, dT, dU, gY, gZ, g0, g1, g2, g3, g4, dV int32
	var g5, g6, bT, dW, bU, bV, g7, dX, dY, g8, g9, dZ, ha, hb, hc, hd int32
	var he, hf, hg, aH, hh, hi, hj, d0, hk, bW, hl, aI, hm, aJ, hn, d1 int32
	var bX, ho, hp, bY, hq, d2, d3, hr, hs, aK, ht, bZ, hu, hv, hw, hx int32
	var hy, aL, hz, hA, hB, hC, b0, aM, d4, d5, hD, hE, hF, hG, hH, hI int32
	var hJ, d6, hK, hL, b1, d7, b2, b3, hM, d8, d9, hN, hO, ea, hP, hQ int32
	var hR, hS, hT, hU, hV, aN, hW, hX, hY, eb, hZ, b4, h0, aO, h1, aP int32
	var h2, ec, b5, h3, h4, b6, h5, ed, ee, h6, ef, eg, eh, b7, h7, aQ int32
	var h8, h9, ia, ib, ic, aR, id, ie, ig, ih, b8, ei, ej, ek, ii, ij int32
	var ik, il, im, in, io, b9, ip, iq, ca, ir, aS, aT, cb, aU, is, el int32
	var it, iu, aV, iv, iw, em, en, ix, iy, eo, iz, ep, eq, iA, er, es int32
	var iB, iC, iD, iE, iF, iG, aW, iH, iI, iJ, et, iK, C, iL, eu, iM int32
	var iN, aX, iO, ev, J, aY, x, iP, aZ, iQ, a0, iR, iS, iT, iU, iV int32
	var af, iW, iX, iY, iZ, i0, N, a1, cc, ew, cd, i1, i2, i3, i4, i5 int32
	var i6, i7, a2, i8, i9, a3, a4, a5, ja, ex, jb, jc, a6, jd, ey, je int32
	var jf, jg, ce, a7, cf, a8, jh, ji, ez, jj, a9, jk, jl, eA, jm, cg int32
	var ch, ci, cj, jn, jo, jp, jq, jr, js, ag, jt, ju, jv, eB, jw, ba int32
	var jx, jy, jz, O, jA, K, jB, jC, jD, jE, jF, eC, P, Q, jG, ck int32
	var jH, jI, jJ, jK, jL, ah, jM, jN, jO, jP, jQ, R, bb, cl, eD, cm int32
	var jR, jS, jT, jU, jV, jW, jX, bc, jY, jZ, bd, be, bf, j0, eE, j1 int32
	var j2, bg, j3, eF, j4, j5, j6, cn, bh, co, bi, j7, j8, eG, j9, bj int32
	var ka, kb, eH, kc, cp, cq, cr, cs, kd, ke, kf, kg, kh, ki, ai, kj int32
	var kk, kl, eI, km, bk, kn, ct, ko, kp, kq, kr, ks, cu, kt, ku, kv int32
	var cv, eJ, cw, kw, kx, ky, kz, kA, kB, kC, bl, kD, kE, aj, bm, cx int32
	var kF, eK, eL, kG, kH, ak, kI, bn, kJ, cy, cz, kK, eM, kL, kM, S int32
	var kN, kO, kP, kQ, kR, cA, kS, cB, cC, cD, kT, kU, kV, kW, kX, kY int32
	var cE, kZ, k0, k1, eN, k2, bo, k3, k4, k5, bp, k6, al, eO, eP, X int32
	var k7, eQ, F, bq, k8, k9, cF, cG, la, lb, T, lc, cH, ld, le, lf int32
	var lg, lh, cI, li, lj, lk, cJ, eR, cK, ll, lm, ln, lo, lp, lq, lr int32
	var br, ls, lt, am, bs, cL, lu, eS, eT, lv, lw, an, lx, bt, ly, cM int32
	var cN, lz, eU, lA, lB, U, lC, lD, lE, lF, lG, cO, lH, cP, cQ, cR int32
	var lI, lJ, lK, lL, lM, lN, cS, lO, lP, lQ, eV, lR, bu, lS, lT, lU int32
	var bv, lV, ao, eW, Y, bw, bx, lW, lX, ap, lY, eX, lZ, Z, l3, l4 int32
	var l5, l6, l7, aq, l8, l9, ma, mb, mc, eY, eZ, e0, cT, by, md, me int32
	var mf, mg, mh, mi, mj, bz, mk, ml, e1, mm, mn, ar, bA, bB, mo, e2 int32
	var mp, e3, mq, mr, cU, ms, bC, mt, e4, bD, mu, mv, e5, mw, as, mx int32
	var e6, e7, cV, cW, my, mz, mA, e8, mB, e9, mC, cX, cY, cZ, c0, mD int32
	var mE, mF, mG, mH, mI, at, mJ, mK, mL, fa, mM, aa, mN, bE, mO, mP int32
	var mQ, fb, q, r, s, t, u, v, mR, fc, c1, c2, bF, c3, c4, mS int32
	var mT, bG, mU, mV, mW, c5, c6, c7, c8, c9, da, mX, mY, db, mZ, m0 int32
	var m1, i, j, k, l, n, o, p, m2, m3, m4, m5, m6, m7, L, m8 int32
	var m9, na int32
	V = 0
	fd = m.G1
	if fd == 2 {
		goto E
	}
	au = l0
	d = l1
	e = l2
	dc = V
	dd = V
	de = V
	df = V
	B = V
F:
	fq = m.G1
	if fq == 2 {
		goto G
	}
	h = V
H:
	fx = m.G1
	if fx == 0 {
		goto I
	}
	ab = dc
	w = dd
	z = de
	W = df
J:
	fB = m.G1
	if fB == 0 {
		goto K
	}
	av = au
L:
	fC = m.G1
	if fC == 0 {
		goto M
	}
	aw = av
N:
	fD = m.G1
	if fD|aw != 0 {
		goto O
	}
	ac = d >> 1
P:
	fH = m.G1
	if fH == 0 {
		goto Q
	}
	dk = aw
R:
	bH = dk
	ax = ac
S:
	fI = m.G1
	if fI == 0 {
		goto T
	}
	D = bH
	dl = ax
U:
	fJ = m.G1
	if fJ == 0 {
		goto V
	}
	H = dl
	c = z
	g = B
W:
	fT = m.G1
	if fT == 0 {
		goto X
	}
	ay = D
Y:
	fU = m.G1
	if fU == 0 {
		goto Z
	}
	ad = ay
aa:
	fY = m.G1
	if ad != 0 {
		goto ab
	}
	dE = 1
ac:
	if dE != 0 {
		goto ad
	}
	az = ad
ae:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(h == 2) != 0 {
		goto af
	}
	E = az
ag:
	gz = m.G1
	if gz == 0 {
		goto ah
	}
	dO = d
	dP = H
ai:
	bP = E
	I = dO
	A = dP
l:
	gC = m.G1
	if gC == 0 {
		goto aj
	}
	aD = bP
ak:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(h == 3) != 0 {
		goto al
	}
am:
	gH = m.G1
	if gH == 0 {
		q = aD
		r = I
		s = e
		t = A
		u = c
		v = g
		goto b
	}
	ae = aD
	f = I
	dQ = A
an:
	gI = m.G1
	if gI == 0 {
		goto ao
	}
	y = dQ
ap:
	gL = m.G1
	if gL == 0 {
		goto aq
	}
	aE = ae
ar:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(h == 4) != 0 {
		goto as
	}
	bW = aE
at:
	hl = m.G1
	if hl != 0 {
		goto au
	}
	aI = base.B2i32(bW == 0)
av:
	hm = m.G1
	if hm == 0 {
		goto aw
	}
	aJ = aI
ax:
	hn = m.G1
	if hn == 0 {
		goto ay
	}
	bX = aJ
az:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(h == 5) != 0 {
		goto aA
	}
aB:
	bY = bX
m:
	hq = m.G1
	if hq == 0 {
		goto aC
	}
	d3 = bY
aD:
	hr = m.G1
	if hr == 0 {
		goto aE
	}
	aK = d3
aF:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(h == 6) != 0 {
		goto aG
	}
	b4 = aK
aH:
	h0 = m.G1
	if h0 != 0 {
		goto aI
	}
	aO = base.B2i32(b4 == 0)
aJ:
	h1 = m.G1
	if h1 == 0 {
		goto aK
	}
	aP = aO
aL:
	h2 = m.G1
	if h2 == 0 {
		goto aM
	}
	b5 = aP
aN:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(h == 7) != 0 {
		goto aO
	}
aP:
	b6 = b5
n:
	h5 = m.G1
	if h5 == 0 {
		goto aQ
	}
	ee = b6
aR:
	h6 = m.G1
	if h6 == 0 {
		goto aS
	}
	b7 = ee
aT:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(h == 8) != 0 {
		goto aU
	}
	C = b7
aV:
	iL = m.G1
	if iL == 0 {
		goto aW
	}
	J = f
	aY = e
	x = y
aX:
	iP = m.G1
	if iP == 0 {
		goto aY
	}
	aZ = aY
aZ:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(h == 9) != 0 {
		goto a0
	}
	ba = aZ
a1:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 10) != 0 {
		goto a2
	}
	O = ba
a3:
	jA = m.G1
	if jA == 0 {
		goto a4
	}
	K = g
a5:
	jB = m.G1
	if jB == 0 {
		goto a6
	}
a7:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(h == 11) != 0 {
		goto a8
	}
c:
	jE = m.G1
	if jE == 0 {
		goto a9
	}
	P = J
	Q = O
ba:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(h == 12) != 0 {
		goto bb
	}
	bk = C
bc:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(h == 13) != 0 {
		goto bd
	}
	bo = bk
be:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(h == 14) != 0 {
		goto bf
	}
	bp = bo
bg:
	k6 = m.G1
	if k6 == 0 {
		goto bh
	}
	al = bp
	eO = P
	eP = Q
	X = K
bi:
	k7 = m.G1
	if k7 == 0 {
		goto bj
	}
	F = eO
	bq = eP
bk:
	k8 = m.G1
	if k8 == 0 {
		goto bl
	}
	cG = bq
bm:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(h == 15) != 0 {
		goto bn
	}
bo:
	T = cG
d:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(h == 16) != 0 {
		goto bp
	}
	bu = al
bq:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(h == 17) != 0 {
		goto br
	}
	bv = bu
bs:
	lV = m.G1
	if lV == 0 {
		goto bt
	}
	ao = bv
	eW = F
	Y = T
	bw = x
	bx = X
bu:
	lW = m.G1
	if lW == 0 {
		goto bv
	}
	ap = eW
bw:
	lY = m.G1
	if ap != 0 {
		goto bx
	}
	eX = 1
by:
	if eX != 0 {
		goto bz
	}
	bE = ap
bA:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(h == 19) != 0 {
		goto bB
	}
	fb = ao
bC:
	q = fb
	r = bE
	s = Y
	t = bw
	u = c
	v = bx
b:
	mR = m.G1
	if mR == 0 {
		goto bD
	}
	fc = q
	c1 = r
	c2 = s
	bF = t
	c3 = u
	c4 = v
bE:
	mS = m.G1
	if mS == 0 {
		goto bF
	}
	bG = fc
bG:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(h == 20) != 0 {
		goto bH
	}
bI:
	mW = m.G1
	if mW == 0 {
		goto bJ
	}
	c5 = bG
	c6 = c1
	c7 = c2
	c8 = bF
	c9 = c3
	da = c4
o:
	mX = m.G1
	if mX == 0 {
		goto bK
	}
	db = c5
bL:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(h == 21) != 0 {
		goto bM
	}
bN:
	m1 = m.G1
	if m1 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 32
	fh = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(G)))
	fj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+28))
	fp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	au = fi
	d = fp
	e = fj
	dc = fk
	dd = fl
	de = fm
	df = fn
	B = fo
	goto F
a:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = p
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = o
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 32
	m.StepsLeft = b
	return 0
G:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	h = fw
	goto H
I:
	fy = m.G0
	dg = fy - 16
	m.G0 = dg
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	fA = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = 0
	w = fz
	z = base.B2i32(fA != au)
	W = dg
	goto J
K:
	if z != 0 {
		D = au
		dl = ab
		goto U
	}
	av = base.B2i32(d&-3 == 0)
	goto L
M:
	if av != 0 {
		bH = av
		ax = ab
		goto S
	}
	aw = base.B2i32(d&1 == 0)
	goto N
O:
	fE = m.G1
	dh = 0
	if base.B2i32(fE == dh)|base.B2i32(h == dh) != 0 {
		goto bP
	}
	di = ab
bQ:
	ac = di
	goto P
bP:
	m.StepsLeft = b - 1
	fF = Fn4175(m, d)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = aw
		j = d
		k = e
		l = ab
		n = z
		o = B
		p = 0
		goto a
	}
	di = fF
	goto bQ
Q:
	dj = base.B2i32(ac < 0)
	if ac < 0 {
		fc = dj
		c1 = d
		c2 = e
		bF = ac
		c3 = z
		c4 = B
		goto bE
	}
	dk = dj
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ax
	q = bH
	r = d
	s = e
	t = ax
	u = z
	v = B
	goto b
V:
	fK = *(*int32)(unsafe.Add(a, _consts[5]))
	dm = base.B2i32(fK != D)
	if dm == 0 {
		goto bR
	}
	fL = *(*int32)(unsafe.Add(a, _consts[6]))
	do = base.B2i32(fL != D)
	if do == 0 {
		goto bS
	}
	fM = *(*int32)(unsafe.Add(a, _consts[7]))
	dq = base.B2i32(fM != D)
	if dq == 0 {
		goto bT
	}
	fN = *(*int32)(unsafe.Add(a, _consts[8]))
	ds = base.B2i32(fN != D)
	if ds == 0 {
		goto bU
	}
	fO = *(*int32)(unsafe.Add(a, _consts[9]))
	du = base.B2i32(fO != D)
	if du == 0 {
		goto bV
	}
	fP = *(*int32)(unsafe.Add(a, _consts[10]))
	dw = base.B2i32(fP != D)
	if dw == 0 {
		goto bW
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[11]))
	dy = base.B2i32(fQ != D)
	if dy == 0 {
		goto bX
	}
	fR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fS = *(*int32)(unsafe.Add(a, _consts[12]))
	H = 0
	c = fR
	g = base.B2i32(fS != D)
	goto W
bR:
	dn = base.B2i32(d&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(dn)
	q = dn
	r = d
	s = e
	t = dm
	u = z
	v = B
	goto b
bS:
	dp = base.B2i32(d&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(dp)
	q = dp
	r = d
	s = e
	t = do
	u = z
	v = B
	goto b
bT:
	dr = base.B2i32(d&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(dr)
	q = dr
	r = d
	s = e
	t = dq
	u = z
	v = B
	goto b
bU:
	dt = base.B2i32(d&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(w)+20)) = uint8(dt)
	q = dt
	r = d
	s = e
	t = ds
	u = z
	v = B
	goto b
bV:
	dv = base.B2i32(d&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(w)+21)) = uint8(dv)
	q = dv
	r = d
	s = e
	t = du
	u = z
	v = B
	goto b
bW:
	dx = base.B2i32(d&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(w)+22)) = uint8(dx)
	q = dx
	r = d
	s = e
	t = dw
	u = z
	v = B
	goto b
bX:
	dz = base.B2i32(d&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(w)+23)) = uint8(dz)
	q = dz
	r = d
	s = e
	t = dy
	u = z
	v = B
	goto b
X:
	if g != 0 {
		ae = D
		f = d
		dQ = H
		goto an
	}
	ay = base.B2i32(d&-3 == 0)
	goto Y
Z:
	if ay != 0 {
		bP = ay
		I = d
		A = H
		goto l
	}
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	if fV&31 != 12 {
		goto e
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bI = fW & -2
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == 17995232 {
		dB = 6
		goto bZ
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bI+52)))
	if dA != 0 {
		bI = dA
		goto bY
	}
e:
	dB = 0
bZ:
	dC = 0
	dD = base.B2i32(dB == dC)
	if dD != dC {
		fX = *(*int32)(unsafe.Add(a, _consts[13]))
		ad = fX
		goto aa
	}
	bP = dD
	I = d
	A = d
	goto l
ab:
	dE = fY
	goto ac
ad:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 1) != 0 {
		goto b0
	}
	bJ = ad
b1:
	f2 = m.G1
	if f2 == 0 {
		goto b2
	}
b3:
	az = bJ
	goto ae
b0:
	m.StepsLeft = b - 1
	f0 = Fn6212(m, 16883822, 7)
	a = m.M
	b = m.StepsLeft
	dF = 1
	f1 = m.G1
	if f1 == dF {
		i = ad
		j = d
		k = e
		l = H
		n = c
		o = g
		p = dF
		goto a
	}
	bJ = f0
	goto b1
b2:
	*(*int32)(unsafe.Add(a, _consts[13])) = bJ
	goto b3
af:
	bK = 0
	f4 = m.G1
	if f4 == 2 {
		goto b4
	}
	aB = d
	bL = az
	bM = bK
	bN = bK
b5:
	gd = m.G1
	ge = m.G1
	if ge == 2 {
		goto b6
	}
	dG = bK
b7:
	if base.B2i32(gd == 0)|base.B2i32(dG == 0) != 0 {
		goto b8
	}
	dI = aB
b9:
	gn = m.G1
	if gn == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		i = az
		j = d
		k = e
		l = H
		n = c
		o = g
		p = 2
		goto a
	}
	E = dJ
	goto ag
b4:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 16
	f8 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ga = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = f9
	bL = ga
	bM = gb
	bN = gc
	goto b5
cb:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = dH
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bN
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	dJ = 0
	goto p
b6:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	dG = gk
	goto b7
b8:
	dH = 0
	m.StepsLeft = b - 1
	gl = Fn6911(m, aB, bL, bM, bN, 10, dH)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto cb
	}
	dI = gl
	goto b9
ca:
	dJ = dI
	goto p
ah:
	if E == 10 {
		c5 = E
		c6 = d
		c7 = e
		c8 = H
		c9 = c
		da = g
		goto o
	}
	if E == 0 {
		goto f
	}
	if E&3 != 0 {
		goto f
	}
	gA = *(*int32)(unsafe.Add(a, uint32(E)))
	if gA&31 != 12 {
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E+16)))
	bO = gB & -2
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO == 17995232 {
		dL = 6
		goto cd
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bO+52)))
	if dK != 0 {
		bO = dK
		goto cc
	}
f:
	dL = 0
cd:
	if dL == 0 {
		c5 = E
		c6 = d
		c7 = e
		c8 = H
		c9 = c
		da = g
		goto o
	}
	dM = E & -3
	if dM != 0 {
		goto ce
	}
	dN = 0
cf:
	dO = dM
	dP = dN
	goto ai
ce:
	dN = E
	goto cf
aj:
	*(*int32)(unsafe.Add(a, uint32(w))) = A
	gD = base.B2i32(c == 0)
	if c == 0 {
		q = gD
		r = I
		s = e
		t = A
		u = c
		v = g
		goto b
	}
	gE = base.B2i32(A == 0)
	if A == 0 {
		q = gE
		r = I
		s = e
		t = A
		u = c
		v = g
		goto b
	}
	bQ = A & 3
	if bQ != 0 {
		q = bQ
		r = I
		s = e
		t = A
		u = c
		v = g
		goto b
	}
	aD = bQ
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2743(m, c, A)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		i = aD
		j = I
		k = e
		l = A
		n = c
		o = g
		p = 3
		goto a
	}
	goto am
ao:
	gJ = *(*int32)(unsafe.Add(a, _consts[14]))
	dR = base.B2i32(gJ != ae)
	if dR != 0 {
		gK = *(*int32)(unsafe.Add(a, _consts[15]))
		y = base.B2i32(gK != ae)
		goto ap
	}
	dS = base.B2i32(f&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(dS)
	q = dS
	r = f
	s = e
	t = dR
	u = c
	v = g
	goto b
aq:
	if y != 0 {
		ao = ae
		eW = f
		Y = e
		bw = y
		bx = g
		goto bu
	}
	gM = base.B2i32(f&-3 == 0)
	if f&-3 == 0 {
		q = gM
		r = f
		s = e
		t = y
		u = c
		v = g
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, _consts[16]))
	aE = gN
	goto ar
as:
	bR = 0
	gP = m.G1
	if gP == 2 {
		goto cg
	}
	bS = f
	aG = aE
	dT = bR
	dU = bR
ch:
	gY = m.G1
	if gY == 2 {
		goto ci
	}
	dV = bR
cj:
	g5 = m.G1
	if g5 == 0 {
		goto ck
	}
	bU = dT
	bV = dU
cl:
	g7 = m.G1
	dX = 0
	if base.B2i32(g7 == dX)|base.B2i32(dV == dX) != 0 {
		goto cm
	}
	dZ = aG
cn:
	ha = m.G1
	if ha == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hk = m.G1
	if hk == 1 {
		i = aE
		j = f
		k = e
		l = y
		n = c
		o = g
		p = 4
		goto a
	}
	bW = d0
	goto at
cg:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 16
	gT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)))
	gV = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bS = gU
	aG = gV
	dT = gX
	dU = gW
	goto ch
cp:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = dY
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bS
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bU
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	d0 = 0
	goto q
ci:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	dV = g4
	goto cj
ck:
	g6 = m.G0
	bT = g6 - 16
	m.G0 = bT
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = dW
	bU = dW
	bV = bT
	goto cl
cm:
	dY = 0
	m.StepsLeft = b - 1
	g8 = Fn6909(m, bU, bS, aG, dY)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto cp
	}
	dZ = g8
	goto cn
co:
	m.G0 = bV + 16
	d0 = dZ
	goto q
au:
	aI = bW
	goto av
aw:
	if aI != 0 {
		d3 = aI
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	aJ = f & 3
	goto ax
ay:
	if aJ != 0 {
		bY = aJ
		goto m
	}
	d1 = base.B2i32(c == 0)
	if c == 0 {
		bY = d1
		goto m
	}
	bX = d1
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2743(m, c, f)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		i = bX
		j = f
		k = e
		l = y
		n = c
		o = g
		p = 5
		goto a
	}
	goto aB
aC:
	d2 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d2
	q = d2
	r = f
	s = e
	t = y
	u = c
	v = g
	goto b
aE:
	hs = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = hs
	goto aF
aG:
	bZ = 0
	hu = m.G1
	if hu == 2 {
		goto cq
	}
	b0 = f
	aM = aK
	d4 = bZ
	d5 = bZ
cr:
	hD = m.G1
	if hD == 2 {
		goto cs
	}
	d6 = bZ
ct:
	hK = m.G1
	if hK == 0 {
		goto cu
	}
	b2 = d4
	b3 = d5
cv:
	hM = m.G1
	d8 = 0
	if base.B2i32(hM == d8)|base.B2i32(d6 == d8) != 0 {
		goto cw
	}
	ea = aM
cx:
	hP = m.G1
	if hP == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hZ = m.G1
	if hZ == 1 {
		i = aK
		j = f
		k = e
		l = y
		n = c
		o = g
		p = 6
		goto a
	}
	b4 = eb
	goto aH
cq:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 16
	hy = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(aL)))
	hA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	b0 = hz
	aM = hA
	d4 = hC
	d5 = hB
	goto cr
cz:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = d9
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = b0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b2
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 16
	eb = 0
	goto r
cs:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	d6 = hJ
	goto ct
cu:
	hL = m.G0
	b1 = hL - 16
	m.G0 = b1
	d7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = d7
	b2 = d7
	b3 = b1
	goto cv
cw:
	d9 = 0
	m.StepsLeft = b - 1
	hN = Fn6909(m, b2, b0, aM, d9)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		goto cz
	}
	ea = hN
	goto cx
cy:
	m.G0 = b3 + 16
	eb = ea
	goto r
aI:
	aO = b4
	goto aJ
aK:
	if aO != 0 {
		ee = aO
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	aP = f & 3
	goto aL
aM:
	if aP != 0 {
		b6 = aP
		goto n
	}
	ec = base.B2i32(c == 0)
	if c == 0 {
		b6 = ec
		goto n
	}
	b5 = ec
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2743(m, c, f)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		i = b5
		j = f
		k = e
		l = y
		n = c
		o = g
		p = 7
		goto a
	}
	goto aP
aQ:
	ed = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ed
	q = ed
	r = f
	s = e
	t = y
	u = c
	v = g
	goto b
aS:
	ef = f & 3
	if ef != 0 {
		q = ef
		r = f
		s = e
		t = y
		u = c
		v = g
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	eh = base.B2i32(eg&31 != 2)
	if eg&31 != 2 {
		q = eh
		r = f
		s = e
		t = y
		u = c
		v = g
		goto b
	}
	b7 = eh
	goto aT
aU:
	aQ = 0
	h8 = m.G1
	if h8 == 2 {
		goto cA
	}
	b8 = f
	ei = aQ
	ej = aQ
	ek = aQ
cB:
	ii = m.G1
	if ii == 2 {
		goto cC
	}
	b9 = aQ
cD:
	ip = m.G1
	if ip == 0 {
		goto cE
	}
	aS = b8
	aT = ei
	cb = ej
	aU = ek
cF:
	is = m.G1
	el = 0
	if base.B2i32(is == el)|base.B2i32(b9 == el) != 0 {
		goto cG
	}
	aV = aS
cH:
	iv = m.G1
	iw = m.G1
	if iw != 0 {
		goto cI
	}
	em = base.B2i32(aV == 2)
cJ:
	if em != 0 {
		goto cK
	}
	en = 1
cL:
	if en != 0 {
		goto cM
	}
	eq = aT
cN:
	iA = m.G1
	if iA == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iK = m.G1
	if iK == 1 {
		i = b7
		j = f
		k = e
		l = y
		n = c
		o = g
		p = 8
		goto a
	}
	C = et
	goto aV
cA:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 16
	ic = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(aR)))
	ie = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	b8 = id
	ei = ih
	ej = ie
	ek = ig
	goto cB
t:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = es
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = er
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aU
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 16
	et = 0
	goto s
cC:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	b9 = io
	goto cD
cE:
	iq = m.G0
	ca = iq - 16
	m.G0 = ca
	m.StepsLeft = b - 1
	ir = Fn4330(m, b8)
	a = m.M
	b = m.StepsLeft
	aS = ir
	aT = 2
	cb = ca
	aU = ca + 15
	goto cF
cG:
	m.StepsLeft = b - 1
	it = Fn6704(m, aS, aU, 3896)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		er = aS
		es = 0
		goto t
	}
	aV = it
	goto cH
cI:
	em = aU
	goto cJ
cK:
	en = iv
	goto cL
cM:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(b9 == 1) != 0 {
		goto cP
	}
	ep = aT
cQ:
	eq = ep
	goto cN
cP:
	m.StepsLeft = b - 1
	iy = Fn5834(m, aV)
	a = m.M
	b = m.StepsLeft
	eo = 1
	iz = m.G1
	if iz == eo {
		er = aV
		es = eo
		goto t
	}
	ep = iy
	goto cQ
cO:
	m.G0 = cb + 16
	et = eq
	goto s
aW:
	eu = C + 16
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if iM&32 != 0 {
		goto cR
	}
	aX = eu
cS:
	m.StepsLeft = b - 1
	iO = Fn8120(m, aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ev = Fn8111(m, aX, 58, iO+1)
	a = m.M
	b = m.StepsLeft
	J = aX
	aY = base.B2i32(ev == 0)
	x = ev
	goto aX
cR:
	iN = *(*int32)(unsafe.Add(a, uint32(eu)))
	aX = iN
	goto cS
aY:
	if aY != 0 {
		al = C
		eO = J
		eP = aY
		X = g
		goto bi
	}
	aZ = x + (J ^ -1)
	goto aZ
a0:
	a0 = 0
	iR = m.G1
	if iR == 2 {
		goto cT
	}
	N = C
	a1 = a0
	cc = aZ
	ew = a0
	cd = a0
cU:
	i1 = m.G1
	if i1 == 2 {
		goto cV
	}
	a2 = a0
cW:
	i8 = m.G1
	if i8 == 0 {
		goto cX
	}
	a4 = cc
	a5 = ew
cY:
	ja = m.G1
	ex = 0
	if base.B2i32(ja == ex)|base.B2i32(a2 == ex) != 0 {
		goto cZ
	}
	a6 = a1
c0:
	jd = m.G1
	if jd == 0 {
		goto c1
	}
	a7 = a6
	cf = a4
	a8 = cd
c2:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(a2 == 1) != 0 {
		goto c3
	}
	a9 = cf
c4:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(a2 == 2) != 0 {
		goto c5
	}
c6:
	eA = a9
c7:
	jm = m.G1
	if jm == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jw = m.G1
	if jw == 1 {
		i = C
		j = J
		k = aZ
		l = x
		n = c
		o = g
		p = 9
		goto a
	}
	ba = eB
	goto a1
cT:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 20
	iV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(af)))
	iX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	N = iW
	a1 = i0
	cc = iX
	ew = iY
	cd = iZ
	goto cU
g:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = cj
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = ci
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 20
	eB = 0
	goto u
cV:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	a2 = i7
	goto cW
cX:
	i9 = m.G0
	a3 = i9 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cc
	a4 = a3 + 12
	a5 = a3
	goto cY
cZ:
	m.StepsLeft = b - 1
	jb = Fn5897(m, N, a1, a4)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		cg = a1
		ch = a4
		ci = cd
		cj = 0
		goto g
	}
	a6 = jb
	goto c0
c1:
	if a6 == 0 {
		goto c9
	}
	ey = N + 16
	je = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if jf&32 != 0 {
		goto da
	}
	ce = ey
db:
	a7 = a6 - ce
	cf = ce
	a8 = je
	goto c2
c9:
	eA = 2
	goto c7
da:
	jg = *(*int32)(unsafe.Add(a, uint32(ey)))
	ce = jg
	goto db
c3:
	m.StepsLeft = b - 1
	ji = Fn5896(m, N, a7, a8)
	a = m.M
	b = m.StepsLeft
	ez = 1
	jj = m.G1
	if jj == ez {
		cg = a7
		ch = cf
		ci = a8
		cj = ez
		goto g
	}
	a9 = ji
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn5882(m, a9, N)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		cg = a7
		ch = a9
		ci = a8
		cj = 2
		goto g
	}
	goto c6
c8:
	m.G0 = a5 + 16
	eB = eA
	goto u
a2:
	m.StepsLeft = b - 1
	jy = Fn6709(m, ba)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		i = C
		j = J
		k = ba
		l = x
		n = c
		o = g
		p = 10
		goto a
	}
	O = jy
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = O
	K = base.B2i32(c == 0)
	goto a5
a6:
	if K != 0 {
		goto c
	}
	if O == 0 {
		goto c
	}
	if O&3 != 0 {
		goto c
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2743(m, c, O)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		i = C
		j = J
		k = O
		l = x
		n = c
		o = K
		p = 11
		goto a
	}
	goto c
a9:
	jF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eC = x - J + 1
	P = eC
	Q = jF - eC
	goto ba
bb:
	ck = 0
	jH = m.G1
	if jH == 2 {
		goto dc
	}
	R = C
	bb = P
	cl = Q
	eD = ck
	cm = ck
dd:
	jR = m.G1
	if jR == 2 {
		goto de
	}
	bc = ck
df:
	jY = m.G1
	if jY == 0 {
		goto dg
	}
	be = cl
	bf = eD
dh:
	j0 = m.G1
	eE = 0
	if base.B2i32(j0 == eE)|base.B2i32(bc == eE) != 0 {
		goto di
	}
	bg = bb
dj:
	j3 = m.G1
	if j3 == 0 {
		goto dk
	}
	bh = bg
	co = be
	bi = cm
dl:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(bc == 1) != 0 {
		goto dm
	}
	bj = co
dn:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(bc == 2) != 0 {
		goto do
	}
dp:
	eH = bj
dq:
	kc = m.G1
	if kc == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	km = m.G1
	if km == 1 {
		i = C
		j = P
		k = Q
		l = x
		n = c
		o = K
		p = 12
		goto a
	}
	bk = eI
	goto bc
dc:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 20
	jL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(ah)))
	jN = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	R = jM
	bb = jQ
	cl = jN
	eD = jO
	cm = jP
	goto dd
h:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = cs
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = R
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cr
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 20
	eI = 0
	goto v
de:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	bc = jX
	goto df
dg:
	jZ = m.G0
	bd = jZ - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cl
	be = bd + 12
	bf = bd
	goto dh
di:
	m.StepsLeft = b - 1
	j1 = Fn5897(m, R, bb, be)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		cp = bb
		cq = be
		cr = cm
		cs = 0
		goto h
	}
	bg = j1
	goto dj
dk:
	if bg == 0 {
		goto ds
	}
	eF = R + 16
	j4 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if j5&32 != 0 {
		goto dt
	}
	cn = eF
du:
	bh = bg - cn
	co = cn
	bi = j4
	goto dl
ds:
	eH = 2
	goto dq
dt:
	j6 = *(*int32)(unsafe.Add(a, uint32(eF)))
	cn = j6
	goto du
dm:
	m.StepsLeft = b - 1
	j8 = Fn5896(m, R, bh, bi)
	a = m.M
	b = m.StepsLeft
	eG = 1
	j9 = m.G1
	if j9 == eG {
		cp = bh
		cq = co
		cr = bi
		cs = eG
		goto h
	}
	bj = j8
	goto dn
do:
	m.StepsLeft = b - 1
	Fn5882(m, bj, R)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		cp = bh
		cq = bj
		cr = bi
		cs = 2
		goto h
	}
	goto dp
dr:
	m.G0 = bf + 16
	eI = eH
	goto v
bd:
	ct = 0
	ko = m.G1
	if ko == 2 {
		goto dv
	}
	cv = bk
	eJ = ct
	cw = ct
dw:
	kw = m.G1
	if kw == 2 {
		goto dx
	}
	bl = ct
dy:
	kD = m.G1
	if kD == 0 {
		goto dz
	}
	bm = cv
	cx = eJ
dA:
	kF = m.G1
	eK = 0
	if base.B2i32(kF == eK)|base.B2i32(bl == eK) != 0 {
		goto dB
	}
	ak = bm
dC:
	kI = m.G1
	if kI != 0 {
		goto dD
	}
	bn = base.B2i32(ak&1 == 0)
dE:
	kJ = m.G1
	if kJ == 0 {
		goto dF
	}
	cz = ak
dG:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(bl == 1) != 0 {
		goto dH
	}
dI:
	kM = m.G1
	if kM == 0 {
		goto dJ
	}
	S = cz
dK:
	kN = m.G1
	if kN == 0 {
		goto dL
	}
dM:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(bl == 2) != 0 {
		goto dN
	}
dO:
	kR = m.G1
	if kR == 0 {
		goto dP
	}
	cA = S
w:
	kS = m.G1
	if kS == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	k2 = m.G1
	if k2 == 1 {
		i = bk
		j = P
		k = Q
		l = x
		n = c
		o = K
		p = 13
		goto a
	}
	bo = eN
	goto be
dv:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 12
	ks = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(cu)))
	ku = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = kt
	eJ = kv
	cw = ku
	goto dw
i:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = cD
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cC
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 12
	eN = 0
	goto x
dx:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	bl = kC
	goto dy
dz:
	kE = m.G0
	aj = kE - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 0
	bm = aj + 8 | 1
	cx = aj
	goto dA
dB:
	eL = 1
	m.StepsLeft = b - 1
	kG = Fn5787(m, 18618320, bm, eL)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == eL {
		cB = bm
		cC = cw
		cD = 0
		goto i
	}
	ak = kG
	goto dC
dD:
	bn = cw
	goto dE
dF:
	if bn != 0 {
		S = ak
		goto dK
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ak&-2)))
	if cy&255 == 14 {
		cA = cy
		goto w
	}
	cz = cy
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn2289(m, 16832960, 0)
	a = m.M
	b = m.StepsLeft
	eM = 1
	kL = m.G1
	if kL == eM {
		cB = cz
		cC = bn
		cD = eM
		goto i
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	if S == 0 {
		goto y
	}
	if S&2 != 0 {
		goto y
	}
	kO = *(*int32)(unsafe.Add(a, uint32(S)))
	if kO&31 == 20 {
		cA = S
		goto w
	}
y:
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn2289(m, 16832960, 0)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		cB = S
		cC = bn
		cD = 2
		goto i
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	m.G0 = cx + 16
	eN = cA
	goto x
bf:
	m.StepsLeft = b - 1
	k4 = Fn6205(m, bo)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		i = bo
		j = P
		k = Q
		l = x
		n = c
		o = K
		p = 14
		goto a
	}
	bp = k4
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bp
	q = bp
	r = P
	s = Q
	t = x
	u = c
	v = K
	goto b
bj:
	eQ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = eQ
	F = eQ
	bq = base.B2i32(c == 0)
	goto bk
bl:
	if bq != 0 {
		T = bq
		goto d
	}
	k9 = base.B2i32(F == 0)
	if F == 0 {
		T = k9
		goto d
	}
	cF = F & 3
	if cF != 0 {
		T = cF
		goto d
	}
	cG = cF
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2743(m, c, F)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		i = al
		j = F
		k = cG
		l = x
		n = c
		o = X
		p = 15
		goto a
	}
	goto bo
bp:
	cH = 0
	ld = m.G1
	if ld == 2 {
		goto dR
	}
	cJ = al
	eR = cH
	cK = cH
dS:
	ll = m.G1
	if ll == 2 {
		goto dT
	}
	br = cH
dU:
	ls = m.G1
	if ls == 0 {
		goto dV
	}
	bs = cJ
	cL = eR
dW:
	lu = m.G1
	eS = 0
	if base.B2i32(lu == eS)|base.B2i32(br == eS) != 0 {
		goto dX
	}
	an = bs
dY:
	lx = m.G1
	if lx != 0 {
		goto dZ
	}
	bt = base.B2i32(an&1 == 0)
d0:
	ly = m.G1
	if ly == 0 {
		goto d1
	}
	cN = an
d2:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(br == 1) != 0 {
		goto d3
	}
d4:
	lB = m.G1
	if lB == 0 {
		goto d5
	}
	U = cN
d6:
	lC = m.G1
	if lC == 0 {
		goto d7
	}
d8:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(br == 2) != 0 {
		goto d9
	}
ea:
	lG = m.G1
	if lG == 0 {
		goto eb
	}
	cO = U
z:
	lH = m.G1
	if lH == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lR = m.G1
	if lR == 1 {
		i = al
		j = F
		k = T
		l = x
		n = c
		o = X
		p = 16
		goto a
	}
	bu = eV
	goto bq
dR:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 12
	lh = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(cI)))
	lj = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = li
	eR = lk
	cK = lj
	goto dS
j:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = cR
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cP
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = cQ
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 12
	eV = 0
	goto A
dT:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	br = lr
	goto dU
dV:
	lt = m.G0
	am = lt - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	bs = am + 8 | 1
	cL = am
	goto dW
dX:
	eT = 1
	m.StepsLeft = b - 1
	lv = Fn5787(m, 18618320, bs, eT)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == eT {
		cP = bs
		cQ = cK
		cR = 0
		goto j
	}
	an = lv
	goto dY
dZ:
	bt = cK
	goto d0
d1:
	if bt != 0 {
		U = an
		goto d6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(an&-2)))
	if cM&255 == 14 {
		cO = cM
		goto z
	}
	cN = cM
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn2289(m, 16832960, 0)
	a = m.M
	b = m.StepsLeft
	eU = 1
	lA = m.G1
	if lA == eU {
		cP = cN
		cQ = bt
		cR = eU
		goto j
	}
	goto d4
d5:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	if U == 0 {
		goto B
	}
	if U&2 != 0 {
		goto B
	}
	lD = *(*int32)(unsafe.Add(a, uint32(U)))
	if lD&31 == 20 {
		cO = U
		goto z
	}
B:
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn2289(m, 16832960, 0)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		cP = U
		cQ = bt
		cR = 2
		goto j
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	m.G0 = cL + 16
	eV = cO
	goto A
br:
	m.StepsLeft = b - 1
	lT = Fn6205(m, bu)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		i = bu
		j = F
		k = T
		l = x
		n = c
		o = X
		p = 17
		goto a
	}
	bv = lT
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bv
	q = bv
	r = F
	s = T
	t = x
	u = c
	v = X
	goto b
bv:
	lX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ap = lX
	goto bw
bx:
	eX = lY
	goto by
bz:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(h == 18) != 0 {
		goto ed
	}
	aa = ap
ee:
	mN = m.G1
	if mN == 0 {
		goto ef
	}
eg:
	bE = aa
	goto bA
ed:
	Z = 0
	l3 = m.G1
	if l3 == 2 {
		goto eh
	}
	eY = Z
	eZ = Z
	e0 = Z
	cT = Z
	by = Z
ei:
	md = m.G1
	if md == 2 {
		goto ej
	}
	bz = Z
ek:
	mk = m.G1
	if mk == 0 {
		goto el
	}
	ar = eY
	bA = eZ
	bB = e0
em:
	mo = m.G1
	if bA != 0 {
		goto en
	}
	e2 = 1
eo:
	if e2 != 0 {
		goto ep
	}
	bC = ar
eq:
	mt = m.G1
	if mt == 0 {
		goto er
	}
	bD = bA
es:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(bz == 1) != 0 {
		goto et
	}
	as = bC
eu:
	mx = m.G1
	if mx == 0 {
		goto ev
	}
	cV = bD
	cW = by
ew:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(bz == 2) != 0 {
		goto ex
	}
	e8 = cT
ey:
	mB = m.G1
	if mB == 0 {
		goto ez
	}
eA:
	e9 = as
eB:
	mC = m.G1
	if mC == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mM = m.G1
	if mM == 1 {
		i = ao
		j = ap
		k = Y
		l = bw
		n = c
		o = bx
		p = 18
		goto a
	}
	aa = fa
	goto ee
eh:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 20
	l7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	l9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ma = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	mb = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	eY = l8
	eZ = l9
	e0 = ma
	cT = mc
	by = mb
	goto ei
k:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = c0
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cX
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cT
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 20
	fa = 0
	goto C
ej:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 4
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	bz = mj
	goto ek
el:
	ml = m.G0
	e1 = ml - 16
	m.G0 = e1
	mm = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	mn = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	ar = mm
	bA = base.B2i32(mn == 0)
	bB = e1
	goto em
en:
	e2 = mo
	goto eo
ep:
	mp = m.G1
	e3 = 0
	if base.B2i32(mp == e3)|base.B2i32(bz == e3) != 0 {
		goto eD
	}
	cU = ar
eE:
	ms = m.G1
	if ms == 0 {
		e9 = cU
		goto eB
	}
	bC = cU
	goto eq
eD:
	m.StepsLeft = b - 1
	mq = Fn2739(m, ar, 8199, 24)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		cX = ar
		cY = bA
		cZ = by
		c0 = 0
		goto k
	}
	cU = mq
	goto eE
er:
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = e4
	bD = e4
	goto es
et:
	m.StepsLeft = b - 1
	mv = Fn2738(m, bD, bC, 7, 24)
	a = m.M
	b = m.StepsLeft
	e5 = 1
	mw = m.G1
	if mw == e5 {
		cX = bC
		cY = bD
		cZ = by
		c0 = e5
		goto k
	}
	as = mv
	goto eu
ev:
	e6 = as + 20
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = as + 12
	*(*int64)(unsafe.Add(a, uint32(e7))) = 0
	cV = e6
	cW = e7
	goto ew
ex:
	m.StepsLeft = b - 1
	mz = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		cX = as
		cY = cV
		cZ = cW
		c0 = 2
		goto k
	}
	e8 = mz
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	*(*int32)(unsafe.Add(a, uint32(cV))) = e8
	goto eA
eC:
	m.G0 = bB + 16
	fa = e9
	goto C
ef:
	if aa == 0 {
		goto D
	}
	if aa&3 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 0
D:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aa
	goto eg
bB:
	m.StepsLeft = b - 1
	mP = Fn1353(m, bE, ao)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		i = ao
		j = bE
		k = Y
		l = bw
		n = c
		o = bx
		p = 19
		goto a
	}
	fb = mP
	goto bC
bD:
	m.G0 = W + 16
	m.StepsLeft = b
	return 0
bF:
	*(*int32)(unsafe.Add(a, uint32(W))) = 16843641
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bF
	mT = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = mT
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn2269(m, bG, 16937462, W)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		i = bG
		j = c1
		k = c2
		l = bF
		n = c3
		o = c4
		p = 20
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	mY = *(*int32)(unsafe.Add(a, _consts[19]))
	db = mY
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn2269(m, db, 16884189, 0)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		i = db
		j = c6
		k = c7
		l = c8
		n = c9
		o = da
		p = 21
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eK, eL, eM, eN, eO, A, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e, D, ci, cj, ao, ap, aq, F, G, u, v, w, e1 int32
	var e2, e3, e4, e5, e6, e7, f, e8, e9, ck, ad, d, fa, fb, cl, cm int32
	var by, ar, aV, fc, as, cn, bz, bA, bB, fd, co, fe, ff, cp, aW, fg int32
	var cq, cr, fh, cs, bC, c, fi, fj, ct, fk, aX, fl, aY, fm, cu, fn int32
	var fo, ae, fp, cv, aZ, af, fq, cw, fr, aa, fs, ft, fu, cx, bD, bE int32
	var cy, bF, cz, cA, cB, cC, cD, cE, cF, bG, fv, fw, cG, cH, cI, fx int32
	var cJ, fy, fz, fA, cK, fB, cL, bH, fC, a0, fD, fE, fF, fG, fH, a1 int32
	var fI, fJ, fK, x, cM, cN, fL, fM, fN, fO, fP, fQ, fR, cO, fS, fT int32
	var cP, cQ, a2, cR, N, fU, fV, fW, bI, cS, cT, at, cU, cV, bJ, cW int32
	var cX, fX, cY, cZ, bK, fY, c0, fZ, f0, c1, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, a3, gd, ge, gf, gg, bL, R, H, I, gh int32
	var gi, ab, gj, c2, gk, gl, a4, gm, a5, gn, c3, gp, gq, O, gr, bM int32
	var gs, a6, c4, c5, c6, gt, gu, c7, c8, c9, da, db, gv, au, gw, dc int32
	var gx, gy, gz, bN, gA, a7, gB, a8, gC, dd, gD, gE, bO, gF, a9, gG int32
	var de, gH, gI, bP, gJ, df, J, ag, bQ, gK, dg, ba, ah, gL, dh, gM int32
	var ac, gN, gO, gP, di, dj, bR, dk, bS, dl, dm, dn, do, dp, dq, dr int32
	var bT, gQ, gR, ds, dt, du, gS, dv, gT, gU, dw, gV, dx, gW, dy, bU int32
	var gX, bb, gY, gZ, g0, g1, g2, bc, g3, g4, g5, y, dz, dA, g6, g7 int32
	var g8, g9, ha, hb, hc, dB, hd, he, dC, dD, bd, dE, P, hf, hg, hh int32
	var bV, dF, dG, av, dH, dI, bW, dJ, dK, hi, dL, dM, bX, hj, dN, hk int32
	var hl, dO, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, be, hy int32
	var hz, hA, hB, hC, hD, dP, bY, bf, bg, bh, hE, hF, ai, S, bi, hG int32
	var dQ, hH, hI, hJ, bj, aw, ax, ay, az, aA, hK, hL, hM, bk, hN, dR int32
	var aB, bZ, b0, b1, b2, b3, b4, hO, aC, bl, aD, aE, aF, aG, aH, hP int32
	var hQ, hR, bm, hS, dS, dT, dU, T, U, V, W, X, Y, hT, hU, hV int32
	var bn, bo, aj, hW, hX, hY, hZ, h0, bp, Z, h1, dV, h2, bq, h3, h4 int32
	var h5, h6, h7, br, h8, h9, ia, z, dW, dX, ib, ic, id, ie, ig, ih int32
	var ii, dY, ij, ik, dZ, d0, bs, d1, Q, il, im, in, b5, d2, d3, aI int32
	var d4, d5, b6, d6, d7, io, d8, d9, b7, ip, ea, iq, ir, eb, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, bt, iE, iF, iG, iH, iI int32
	var iJ, aJ, iK, iL, iM, ak, iN, al, iO, iP, iQ, ec, b8, iR, ed, iS int32
	var iT, bu, iU, iV, iW, b9, iX, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, iY, iZ, i0, ee, ef, eg, eh, ei, ej, ek, el, em, en, i1, i2 int32
	var ca, i3, i4, i5, g, h, i, j, k, l, n, o, p, q, r, s int32
	var i6, i7, i8, i9, ja, jb, B, jc, jd, je int32
	var jf, K, jg, am, bv, eo, ep, eq, er, es, et, cb, eu, ev, cc, jh float64
	var cd, ji, ew, L, jj, an, bw, ex, ey, ez, eA, eB, eC, ce, eD, eE float64
	var cf, jk, cg, jl, eF, bx, C, jm, ch, jn, eG, aU, eH, t float64
	var eI, eJ int64
	var jo float32
	E = 0
	eK = m.G1
	if eK == 2 {
		goto n
	}
	e = l0
	D = l1
	ci = E
	cj = E
	ao = E
	ap = E
	aq = E
	F = E
	G = E
	u = E
	v = E
	w = E
	K = float64(0)
o:
	e1 = m.G1
	if e1 == 2 {
		goto p
	}
	f = E
q:
	e8 = m.G1
	if e8 == 0 {
		goto r
	}
	ad = ci
	d = cj
s:
	fa = m.G1
	if fa == 0 {
		goto t
	}
	by = ad
	ar = ao
	aV = ap
u:
	fc = m.G1
	if fc == 0 {
		goto v
	}
	bA = by
	bB = aq
w:
	fd = m.G1
	co = 0
	if base.B2i32(fd == co)|base.B2i32(f == co) != 0 {
		goto x
	}
y:
	ff = m.G1
	if ff == 0 {
		goto z
	}
	cp = bA
	aW = bB
A:
	fg = m.G1
	if fg == 0 {
		goto B
	}
	bC = cp
	c = aV
C:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	aX = bC
E:
	fl = m.G1
	if fl == 0 {
		goto F
	}
	aY = ar
G:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	ae = aX
I:
	fp = m.G1
	if fp == 0 {
		goto J
	}
	aZ = aY
	af = aW
K:
	fq = m.G1
	if fq == 0 {
		goto L
	}
	aa = aZ
M:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	am = K
O:
	fu = m.G1
	if fu == 0 {
		goto P
	}
	bH = aa
	cc = am
Q:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
S:
	bL = bH
	R = af
	H = F
	I = G
	L = cc
c:
	gh = m.G1
	if gh == 0 {
		goto T
	}
	ab = bL
U:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	a4 = ae
W:
	gm = m.G1
	if gm == 0 {
		goto X
	}
	a5 = D
Y:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
	O = a4
aa:
	gr = m.G1
	if gr != 0 {
		goto ab
	}
	bM = base.B2i32(O&1 == 0)
ac:
	gs = m.G1
	if gs == 0 {
		goto ad
	}
	au = bM
ae:
	gw = m.G1
	if au != 0 {
		goto af
	}
	dc = 1
ag:
	if dc != 0 {
		goto ah
	}
	a7 = au
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	a8 = ab
ak:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	bO = a7
am:
	gF = m.G1
	if gF == 0 {
		goto an
	}
	a9 = a8
ao:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	bP = O
aq:
	gJ = m.G1
	if gJ != 0 {
		goto ar
	}
	df = bP >> 1
as:
	J = bO
	ag = df
	bQ = a9
d:
	gK = m.G1
	if gK == 0 {
		goto at
	}
	ba = bQ
	ah = R
au:
	gL = m.G1
	if gL == 0 {
		goto av
	}
	ac = ba
aw:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
	an = L
ay:
	gP = m.G1
	if gP == 0 {
		goto az
	}
	bU = ac
	cf = an
aA:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 11) != 0 {
		goto aB
	}
aC:
	hC = m.G1
	if hC == 0 {
		goto aD
	}
	dP = ah
aE:
	bY = bU
	bf = dP
	bg = H
	bh = I
	bx = cf
e:
	hE = m.G1
	if hE == 0 {
		goto aF
	}
	ai = ag
	S = bY
	bi = bf
aG:
	hG = m.G1
	if bi != 0 {
		goto aH
	}
	dQ = 1
aI:
	if dQ != 0 {
		goto aJ
	}
aK:
	hJ = m.G1
	if hJ == 0 {
		goto aL
	}
	bj = bi
	aw = bg
	ax = bh
	ay = u
	az = v
	aA = w
	C = bx
aM:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 13) != 0 {
		goto aN
	}
	bk = bj
aO:
	hN = m.G1
	if bk != 0 {
		goto aP
	}
	dR = 1
aQ:
	if dR != 0 {
		goto aR
	}
	dU = ai
	T = bk
	U = aw
	V = ax
	W = ay
	X = az
	Y = aA
aS:
	hT = m.G1
	if hT == 0 {
		goto aT
	}
	bn = J
	bo = dU
	aj = S
aU:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(f == 15) != 0 {
		goto aV
	}
aW:
	hY = m.G1
	if hY == 0 {
		goto aX
	}
	bp = bn
	Z = bo
aY:
	h1 = m.G1
	if bp != 0 {
		goto aZ
	}
	dV = 1
a0:
	if dV != 0 {
		goto a1
	}
a2:
	iI = m.G1
	if iI == 0 {
		goto a3
	}
	aJ = bp
a4:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(f == 17) != 0 {
		goto a5
	}
	ak = c
a6:
	iN = m.G1
	if iN != 0 {
		goto a7
	}
	al = d + 108
a8:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(f == 18) != 0 {
		goto a9
	}
ba:
	iQ = m.G1
	if iQ == 0 {
		goto bb
	}
	b8 = aJ
bc:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 19) != 0 {
		goto bd
	}
	bu = b8
be:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 20) != 0 {
		goto bf
	}
	b9 = Z
bg:
	iX = m.G1
	if iX == 0 {
		goto bh
	}
	aK = bu
	aL = b9
	aM = al
	aN = ak
	aO = T
	aP = U
	aQ = V
	aR = W
	aS = X
	aT = Y
	aU = C
b:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(f == 21) != 0 {
		goto bi
	}
bj:
	i0 = m.G1
	if i0 == 0 {
		goto bk
	}
	ee = aK
	ef = aL
	eg = aM
	eh = aN
	ei = aO
	ej = aP
	ek = aQ
	el = aR
	em = aS
	en = aT
	eH = aU
bl:
	i1 = m.G1
	if i1 == 0 {
		goto bm
	}
	ca = e
bn:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 22) != 0 {
		goto bo
	}
bp:
	i5 = m.G1
	if i5 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 56
	eO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(A)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jf = *(*float64)(unsafe.Add(a, uint32(A)+28))
	eV = *(*int32)(unsafe.Add(a, uint32(A)+36))
	eW = *(*int32)(unsafe.Add(a, uint32(A)+40))
	eX = *(*int32)(unsafe.Add(a, uint32(A)+44))
	eY = *(*int32)(unsafe.Add(a, uint32(A)+48))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+52))
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = eP
	D = e0
	ci = eQ
	cj = eR
	ao = eS
	ap = eT
	aq = eU
	F = eV
	G = eW
	u = eX
	v = eY
	w = eZ
	K = jf
	goto o
a:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = s
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(B)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = r
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 56
	m.StepsLeft = b
	return 0
p:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	f = e7
	goto q
r:
	e9 = m.G0
	ck = e9 - 112
	m.G0 = ck
	ad = base.B2i32(e == 0)
	d = ck
	goto s
t:
	if ad != 0 {
		aK = D
		aL = ad
		aM = ao
		aN = ap
		aO = aq
		aP = F
		aQ = G
		aR = u
		aS = v
		aT = w
		aU = K
		goto b
	}
	if e&3 != 0 {
		aK = D
		aL = ad
		aM = ao
		aN = ap
		aO = aq
		aP = F
		aQ = G
		aR = u
		aS = v
		aT = w
		aU = K
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if fb&31 != 12 {
		aK = D
		aL = ad
		aM = ao
		aN = ap
		aO = aq
		aP = F
		aQ = G
		aR = u
		aS = v
		aT = w
		aU = K
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cm = cl & -2
	by = cm
	ar = cl
	aV = cm
	goto u
v:
	as = by
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = base.B2i32(as == 17161812)
	if as == 17161812 {
		cp = as
		aW = cn
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(as)+52))
	if bz != 0 {
		as = bz
		goto br
	}
	bA = bz
	bB = cn
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, aV, 17161812)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = e
		h = D
		i = bA
		j = ar
		k = aV
		l = bB
		n = F
		o = G
		p = u
		q = v
		r = w
		t = K
		s = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cq = e + 20
	cr = ar & 1
	if cr != 0 {
		goto bs
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = fh
bt:
	bC = cr
	c = cs
	goto C
bs:
	cs = cq
	goto bt
D:
	m.StepsLeft = b - 1
	fj = Fn358(m, c)
	a = m.M
	b = m.StepsLeft
	ct = 1
	fk = m.G1
	if fk == ct {
		g = e
		h = D
		i = bC
		j = ar
		k = c
		l = aW
		n = F
		o = G
		p = u
		q = v
		r = w
		t = K
		s = ct
		goto a
	}
	aX = fj
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25
	aY = d + 80
	goto G
H:
	cu = 1
	m.StepsLeft = b - 1
	fn = Fn6899(m, aX, 42, cu, aY)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cu {
		g = e
		h = D
		i = aX
		j = aY
		k = c
		l = aW
		n = F
		o = G
		p = u
		q = v
		r = w
		t = K
		s = 2
		goto a
	}
	ae = fn
	goto I
J:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = cv
	af = cv & 128
	goto K
L:
	if af != 0 {
		bH = aZ
		cc = K
		goto Q
	}
	cw = aZ & 4
	if cw != 0 {
		bL = cw
		R = af
		H = F
		I = G
		L = K
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = fr
	goto M
N:
	m.StepsLeft = b - 1
	jg = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		g = e
		h = D
		i = ae
		j = aa
		k = c
		l = af
		n = F
		o = G
		p = u
		q = v
		r = w
		t = K
		s = 3
		goto a
	}
	am = jg
	goto O
P:
	cx = d + 108
	bD = d + 104
	bE = d + 100
	bv = base.F64_convert_i32_s(aa)
	if uint32(aa-538000001) < 3392967295 {
		goto f
	}
	if base.B2i32(base.F64_le(am, bv) == 0)&base.F64_ne(am, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	cy = aa << 2
	bF = cy - 6884477
	if bF < 0 {
		goto bu
	}
	cC = 146097
	cD = base.I32_div_u_s(bF, cC)
	cE = bF - cD*cC
	cF = cD
bv:
	eI = base.I64_extend_i32_u(cE|3) * 2939745
	bG = base.I32_wrap_i64(eI)
	fv = base.B2i32(3598247879 < uint32(bG))
	*(*int32)(unsafe.Add(a, uint32(cx))) = base.I32_wrap_i64(int64(uint64(eI)>>32)) + cF*100 + fv
	fw = base.I32_div_u_s(bG, int32(11758980))
	cG = fw*2141 + 197913
	cH = int32(uint32(cG) >> 16)
	if 3598247879 < uint32(bG) {
		goto bw
	}
	cI = cH
bx:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cI
	fx = base.I32_div_u_s(cG&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bE))) = fx + 1
by:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fz | 4
	fA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	cK = fA << 22
	fB = *(*int32)(unsafe.Add(a, uint32(d)+100))
	cL = cK | fB<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cL
	bL = cL
	R = cK
	H = bD
	I = bE
	L = am
	goto c
f:
	if base.F64_gt(am, bv) != 0 {
		goto bz
	}
	eo = base.F64_floor(base.F64_div(base.F64_add(bv, float64(-1.86721625e+06)), float64(36524.25)))
	ep = base.F64_sub(base.F64_add(eo, base.F64_convert_i32_s(aa+1)), base.F64_floor(base.F64_mul(eo, float64(0.25))))
bA:
	eq = base.F64_add(ep, float64(1524))
	er = float64(365.25)
	es = base.F64_floor(base.F64_div(base.F64_add(eq, float64(-122.1)), er))
	et = base.F64_sub(eq, base.F64_floor(base.F64_mul(es, er)))
	cb = base.F64_floor(base.F64_div(et, float64(30.6001)))
	cJ = base.F64_le(cb, float64(13))
	if cJ != 0 {
		goto bB
	}
	eu = float64(-4715)
bC:
	*(*int32)(unsafe.Add(a, uint32(cx))) = base.I32_trunc_sat_f64_s(base.F64_add(es, eu))
	if cJ != 0 {
		goto bD
	}
	ev = float64(-13)
bE:
	*(*int32)(unsafe.Add(a, uint32(bD))) = base.I32_trunc_sat_f64_s(base.F64_add(cb, ev))
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_trunc_sat_f64_s(base.F64_sub(et, base.F64_floor(base.F64_mul(cb, float64(30.6001)))))
	goto by
bu:
	cz = 6884476 - cy
	cA = 146097
	cB = base.I32_div_u_s(cz, cA)
	cE = cB*cA - cz + 146096
	cF = cB ^ -1
	goto bv
bw:
	cI = cH - 12
	goto bx
bz:
	ep = bv
	goto bA
bB:
	eu = float64(-4716)
	goto bC
bD:
	ev = float64(-1)
	goto bE
R:
	a0 = 0
	fD = m.G1
	if fD == 2 {
		goto bF
	}
	x = c
	cM = a0
	cN = a0
	cd = float64(0)
bG:
	fL = m.G1
	if fL == 2 {
		goto bH
	}
	cO = a0
bI:
	fS = m.G1
	if fS == 0 {
		goto bJ
	}
	a2 = cM
	cR = a0
	N = cN
bK:
	fU = m.G1
	if fU == 0 {
		goto bL
	}
	bK = a2
bM:
	fY = m.G1
	c0 = 0
	if base.B2i32(fY == c0)|base.B2i32(cO == c0) != 0 {
		goto bN
	}
	ew = cd
bO:
	f0 = m.G1
	if f0 == 0 {
		goto bP
	}
g:
	f6 = m.G1
	if f6 == 0 {
		goto bQ
	}
h:
	gg = m.G1
	if gg == 1 {
		g = e
		h = D
		i = ae
		j = bH
		k = c
		l = af
		n = F
		o = G
		p = u
		q = v
		r = w
		t = cc
		s = 4
		goto a
	}
	goto S
bF:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 20
	fH = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	jh = *(*float64)(unsafe.Add(a, uint32(a1)+12))
	x = fI
	cM = fJ
	cN = fK
	cd = jh
	goto bG
bR:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = x
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(a3)+12)) = cd
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 20
	goto h
bH:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cO = fR
	goto bI
bJ:
	fT = m.G0
	cP = fT - 16
	m.G0 = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = cQ
	cR = cQ & 4
	N = cP
	goto bK
bL:
	if cR != 0 {
		goto g
	}
	if a2&2 != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 | 2
	bI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cS = 63
	cT = *(*int32)(unsafe.Add(a, uint32(x)+28))
	at = bI&cS - cT + int32(uint32(bI)>>12)&31*3600 + int32(uint32(bI)>>6)&cS*60
	cU = 86400
	if 86399 < uint32(at) {
		goto bT
	}
	cV = at
bU:
	if at < 0 {
		goto bV
	}
	bJ = cV
bW:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bJ
	cW = bJ
	cX = cT
bX:
	fX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cY = cW + cX
	if cY < 0 {
		goto bY
	}
	cZ = base.B2i32(86399 < uint32(cY))
bZ:
	bK = fX + cZ
	goto bM
bS:
	fV = *(*int32)(unsafe.Add(a, uint32(x)+28))
	fW = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cW = fW
	cX = fV
	goto bX
bT:
	cV = at - cU
	goto bU
bV:
	bJ = at + cU
	goto bW
bY:
	cZ = -1
	goto bZ
bN:
	m.StepsLeft = b - 1
	ji = Fn360(m, x)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bR
	}
	ew = ji
	goto bO
bP:
	c1 = 4
	m.StepsLeft = b - 1
	Fn361(m, bK, ew, N+12, N+8, N+c1)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f2 | c1
	f3 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = f3&131071 | f4<<22 | f5<<17
	goto g
bQ:
	m.G0 = N + 16
	goto h
T:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = int32(uint32(gi)>>21)&30 - 1
	ab = d - -64
	goto U
V:
	c2 = 1
	m.StepsLeft = b - 1
	gk = Fn6899(m, ae, 43, c2, ab)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == c2 {
		g = e
		h = D
		i = ae
		j = ab
		k = c
		l = R
		n = H
		o = I
		p = u
		q = v
		r = w
		t = L
		s = 5
		goto a
	}
	a4 = gk
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = D
	a5 = d + 48
	goto Y
Z:
	c3 = 1
	m.StepsLeft = b - 1
	gp = Fn6899(m, a4, 43, c3, a5)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == c3 {
		g = e
		h = a5
		i = a4
		j = ab
		k = c
		l = R
		n = H
		o = I
		p = u
		q = v
		r = w
		t = L
		s = 6
		goto a
	}
	O = gp
	goto aa
ab:
	bM = a5
	goto ac
ad:
	if bM != 0 {
		gv = *(*int32)(unsafe.Add(a, _consts[20]))
		au = gv
		goto ae
	}
	a6 = O >> 1
	if !(a6 < 0) {
		c8 = 12
		c9 = base.I32_div_u_s(a6, c8)
		da = c9 * c8
		db = 1
		J = c9<<(uint(db)%32) | db
		ag = a6 - da
		bQ = da
		goto d
	}
	c4 = -1
	c5 = a6 ^ c4
	c6 = 12
	gt = base.I32_rem_u_s(c5, c6)
	gu = base.I32_div_u_s(c5, c6)
	c7 = 1
	J = (gu^c4)<<(uint(c7)%32) | c7
	ag = 11 - gt
	bQ = ab
	goto d
af:
	dc = gw
	goto ag
ah:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 7) != 0 {
		goto b0
	}
	bN = au
b1:
	gA = m.G1
	if gA == 0 {
		goto b2
	}
b3:
	a7 = bN
	goto ai
b0:
	m.StepsLeft = b - 1
	gy = Fn6212(m, 16783011, 3)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = e
		h = au
		i = O
		j = ab
		k = c
		l = R
		n = H
		o = I
		p = u
		q = v
		r = w
		t = L
		s = 7
		goto a
	}
	bN = gy
	goto b1
b2:
	*(*int32)(unsafe.Add(a, _consts[20])) = bN
	goto b3
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25
	a8 = d + 32
	goto ak
al:
	dd = 1
	m.StepsLeft = b - 1
	gD = Fn6899(m, O, a7, dd, a8)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dd {
		g = e
		h = a7
		i = O
		j = a8
		k = c
		l = R
		n = H
		o = I
		p = u
		q = v
		r = w
		t = L
		s = 8
		goto a
	}
	bO = gD
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25
	a9 = d + 16
	goto ao
ap:
	de = 1
	m.StepsLeft = b - 1
	gH = Fn6899(m, O, 37, de, a9)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == de {
		g = e
		h = bO
		i = O
		j = a9
		k = c
		l = R
		n = H
		o = I
		p = u
		q = v
		r = w
		t = L
		s = 9
		goto a
	}
	bP = gH
	goto aq
ar:
	df = bP
	goto as
at:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = dg & 128
	ah = dg
	goto au
av:
	if ba != 0 {
		bU = ba
		cf = L
		goto aA
	}
	dh = ah & 4
	if dh != 0 {
		bY = dh
		bf = ah
		bg = H
		bh = I
		bx = L
		goto e
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = gM
	goto aw
ax:
	m.StepsLeft = b - 1
	jj = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		g = e
		h = J
		i = ag
		j = ac
		k = c
		l = ah
		n = H
		o = I
		p = u
		q = v
		r = w
		t = L
		s = 10
		goto a
	}
	an = jj
	goto ay
az:
	di = d + 108
	dj = d + 104
	bR = d + 100
	bw = base.F64_convert_i32_s(ac)
	if uint32(ac-538000001) < 3392967295 {
		goto i
	}
	if base.B2i32(base.F64_le(an, bw) == 0)&base.F64_ne(an, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	dk = ac << 2
	bS = dk - 6884477
	if bS < 0 {
		goto b4
	}
	do = 146097
	dp = base.I32_div_u_s(bS, do)
	dq = bS - dp*do
	dr = dp
b5:
	eJ = base.I64_extend_i32_u(dq|3) * 2939745
	bT = base.I32_wrap_i64(eJ)
	gQ = base.B2i32(3598247879 < uint32(bT))
	*(*int32)(unsafe.Add(a, uint32(di))) = base.I32_wrap_i64(int64(uint64(eJ)>>32)) + dr*100 + gQ
	gR = base.I32_div_u_s(bT, int32(11758980))
	ds = gR*2141 + 197913
	dt = int32(uint32(ds) >> 16)
	if 3598247879 < uint32(bT) {
		goto b6
	}
	du = dt
b7:
	*(*int32)(unsafe.Add(a, uint32(dj))) = du
	gS = base.I32_div_u_s(ds&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bR))) = gS + 1
b8:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = gU | 4
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	gV = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dx = gV << 22
	gW = *(*int32)(unsafe.Add(a, uint32(d)+100))
	dy = dx | gW<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dy
	bY = dy
	bf = dw
	bg = dx
	bh = bR
	bx = an
	goto e
i:
	if base.F64_gt(an, bw) != 0 {
		goto b9
	}
	ex = base.F64_floor(base.F64_div(base.F64_add(bw, float64(-1.86721625e+06)), float64(36524.25)))
	ey = base.F64_sub(base.F64_add(ex, base.F64_convert_i32_s(ac+1)), base.F64_floor(base.F64_mul(ex, float64(0.25))))
ca:
	ez = base.F64_add(ey, float64(1524))
	eA = float64(365.25)
	eB = base.F64_floor(base.F64_div(base.F64_add(ez, float64(-122.1)), eA))
	eC = base.F64_sub(ez, base.F64_floor(base.F64_mul(eB, eA)))
	ce = base.F64_floor(base.F64_div(eC, float64(30.6001)))
	dv = base.F64_le(ce, float64(13))
	if dv != 0 {
		goto cb
	}
	eD = float64(-4715)
cc:
	*(*int32)(unsafe.Add(a, uint32(di))) = base.I32_trunc_sat_f64_s(base.F64_add(eB, eD))
	if dv != 0 {
		goto cd
	}
	eE = float64(-13)
ce:
	*(*int32)(unsafe.Add(a, uint32(dj))) = base.I32_trunc_sat_f64_s(base.F64_add(ce, eE))
	*(*int32)(unsafe.Add(a, uint32(bR))) = base.I32_trunc_sat_f64_s(base.F64_sub(eC, base.F64_floor(base.F64_mul(ce, float64(30.6001)))))
	goto b8
b4:
	dl = 6884476 - dk
	dm = 146097
	dn = base.I32_div_u_s(dl, dm)
	dq = dn*dm - dl + 146096
	dr = dn ^ -1
	goto b5
b6:
	du = dt - 12
	goto b7
b9:
	ey = bw
	goto ca
cb:
	eD = float64(-4716)
	goto cc
cd:
	eE = float64(-1)
	goto ce
aB:
	bb = 0
	gY = m.G1
	if gY == 2 {
		goto cf
	}
	y = c
	dz = bb
	dA = bb
	cg = float64(0)
cg:
	g6 = m.G1
	if g6 == 2 {
		goto ch
	}
	dB = bb
ci:
	hd = m.G1
	if hd == 0 {
		goto cj
	}
	bd = dz
	dE = bb
	P = dA
ck:
	hf = m.G1
	if hf == 0 {
		goto cl
	}
	bX = bd
cm:
	hj = m.G1
	dN = 0
	if base.B2i32(hj == dN)|base.B2i32(dB == dN) != 0 {
		goto cn
	}
	eF = cg
co:
	hl = m.G1
	if hl == 0 {
		goto cp
	}
j:
	hr = m.G1
	if hr == 0 {
		goto cq
	}
k:
	hB = m.G1
	if hB == 1 {
		g = e
		h = J
		i = ag
		j = bU
		k = c
		l = ah
		n = H
		o = I
		p = u
		q = v
		r = w
		t = cf
		s = 11
		goto a
	}
	goto aC
cf:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 20
	g2 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	jk = *(*float64)(unsafe.Add(a, uint32(bc)+12))
	y = g3
	dz = g4
	dA = g5
	cg = jk
	goto cg
cr:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(be))) = y
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(be)+12)) = cg
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 20
	goto k
ch:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	dB = hc
	goto ci
cj:
	he = m.G0
	dC = he - 16
	m.G0 = dC
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	bd = dD
	dE = dD & 4
	P = dC
	goto ck
cl:
	if dE != 0 {
		goto j
	}
	if bd&2 != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd | 2
	bV = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dF = 63
	dG = *(*int32)(unsafe.Add(a, uint32(y)+28))
	av = bV&dF - dG + int32(uint32(bV)>>12)&31*3600 + int32(uint32(bV)>>6)&dF*60
	dH = 86400
	if 86399 < uint32(av) {
		goto ct
	}
	dI = av
cu:
	if av < 0 {
		goto cv
	}
	bW = dI
cw:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bW
	dJ = bW
	dK = dG
cx:
	hi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dL = dJ + dK
	if dL < 0 {
		goto cy
	}
	dM = base.B2i32(86399 < uint32(dL))
cz:
	bX = hi + dM
	goto cm
cs:
	hg = *(*int32)(unsafe.Add(a, uint32(y)+28))
	hh = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dJ = hh
	dK = hg
	goto cx
ct:
	dI = av - dH
	goto cu
cv:
	bW = av + dH
	goto cw
cy:
	dM = -1
	goto cz
cn:
	m.StepsLeft = b - 1
	jl = Fn360(m, y)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto cr
	}
	eF = jl
	goto co
cp:
	dO = 4
	m.StepsLeft = b - 1
	Fn361(m, bX, eF, P+12, P+8, P+dO)
	a = m.M
	b = m.StepsLeft
	hm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = hn | dO
	ho = *(*int32)(unsafe.Add(a, uint32(y)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ho&131071 | hp<<22 | hq<<17
	goto j
cq:
	m.G0 = P + 16
	goto k
aD:
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	dP = hD
	goto aE
aF:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = int32(uint32(hF)>>17) & 31
	S = ag + 1
	bi = base.B2i32(bf&128 == 0)
	goto aG
aH:
	dQ = hG
	goto aI
aJ:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(f == 12) != 0 {
		goto cA
	}
cB:
	goto aK
cA:
	m.StepsLeft = b - 1
	Fn365(m, c)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		g = e
		h = J
		i = ai
		j = S
		k = c
		l = bi
		n = bg
		o = bh
		p = u
		q = v
		r = w
		t = bx
		s = 12
		goto a
	}
	goto cB
aL:
	jo = *(*float32)(unsafe.Add(a, uint32(c)+12))
	bj = d + 104
	aw = d + 108
	ax = d + 100
	ay = d + 92
	az = d + 96
	aA = d + 88
	C = base.F64_promote_f32(jo)
	goto aM
aN:
	m.StepsLeft = b - 1
	hL = Fn345(m, J, S, ai, C, bj, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		g = e
		h = J
		i = ai
		j = S
		k = c
		l = bj
		n = aw
		o = ax
		p = ay
		q = az
		r = aA
		t = C
		s = 13
		goto a
	}
	bk = hL
	goto aO
aP:
	dR = hN
	goto aQ
aR:
	aB = ai
	bZ = bk
	b0 = aw
	b1 = ax
	b2 = ay
	b3 = az
	b4 = aA
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto cD
	}
	aC = aB
	bl = bZ
	aD = b0
	aE = b1
	aF = b2
	aG = b3
	aH = b4
cE:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(f == 14) != 0 {
		goto cF
	}
	bm = bl
cG:
	hS = m.G1
	if hS == 0 {
		goto cH
	}
	dT = bm
cI:
	dU = aC
	T = dT
	U = aD
	V = aE
	W = aF
	X = aG
	Y = aH
	goto aS
cD:
	if aB <= 1 {
		ee = J
		ef = aB
		eg = S
		eh = c
		ei = bZ
		ej = b0
		ek = b1
		el = b2
		em = b3
		en = b4
		eH = C
		goto bl
	}
	aC = aB - 1
	bl = d + 104
	aD = d + 108
	aE = d + 100
	aF = d + 92
	aG = d + 96
	aH = d + 88
	goto cE
cF:
	m.StepsLeft = b - 1
	hQ = Fn345(m, J, S, aC, C, bl, aD, aE, aF, aG, aH)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		g = e
		h = J
		i = aC
		j = S
		k = c
		l = bl
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		t = C
		s = 14
		goto a
	}
	bm = hQ
	goto cG
cH:
	dS = base.B2i32(bm == 0)
	if bm == 0 {
		aB = aC
		bZ = dS
		b0 = aD
		b1 = aE
		b2 = aF
		b3 = aG
		b4 = aH
		goto cC
	}
	dT = dS
	goto cI
aT:
	hU = *(*int32)(unsafe.Add(a, uint32(d)+96))
	hV = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bn = hV
	bo = hU
	aj = d + 100
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn357(m, bn, bo, aj)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		g = e
		h = bn
		i = bo
		j = aj
		k = c
		l = T
		n = U
		o = V
		p = W
		q = X
		r = Y
		t = C
		s = 15
		goto a
	}
	goto aW
aX:
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+100))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bp = base.B2i32(h0&128 == 0)
	Z = hZ
	goto aY
aZ:
	dV = h1
	goto a0
a1:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 16) != 0 {
		goto cJ
	}
cK:
	goto a2
cJ:
	bq = 0
	h3 = m.G1
	if h3 == 2 {
		goto cL
	}
	z = c
	dW = bq
	dX = bq
	ch = float64(0)
cM:
	ib = m.G1
	if ib == 2 {
		goto cN
	}
	dY = bq
cO:
	ij = m.G1
	if ij == 0 {
		goto cP
	}
	bs = dW
	d1 = bq
	Q = dX
cQ:
	il = m.G1
	if il == 0 {
		goto cR
	}
	b7 = bs
cS:
	ip = m.G1
	ea = 0
	if base.B2i32(ip == ea)|base.B2i32(dY == ea) != 0 {
		goto cT
	}
	eG = ch
cU:
	ir = m.G1
	if ir == 0 {
		goto cV
	}
l:
	ix = m.G1
	if ix == 0 {
		goto cW
	}
m:
	iH = m.G1
	if iH == 1 {
		g = e
		h = bp
		i = Z
		j = aj
		k = c
		l = T
		n = U
		o = V
		p = W
		q = X
		r = Y
		t = C
		s = 16
		goto a
	}
	goto cK
cL:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 20
	h7 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(br)))
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(br)+8))
	jm = *(*float64)(unsafe.Add(a, uint32(br)+12))
	z = h8
	dW = h9
	dX = ia
	ch = jm
	goto cM
cX:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = z
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = Q
	*(*float64)(unsafe.Add(a, uint32(bt)+12)) = ch
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 20
	goto m
cN:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	dY = ii
	goto cO
cP:
	ik = m.G0
	dZ = ik - 16
	m.G0 = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	bs = d0
	d1 = d0 & 4
	Q = dZ
	goto cQ
cR:
	if d1 != 0 {
		goto l
	}
	if bs&2 != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bs | 2
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	d2 = 63
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aI = b5&d2 - d3 + int32(uint32(b5)>>12)&31*3600 + int32(uint32(b5)>>6)&d2*60
	d4 = 86400
	if 86399 < uint32(aI) {
		goto cZ
	}
	d5 = aI
c0:
	if aI < 0 {
		goto c1
	}
	b6 = d5
c2:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = b6
	d6 = b6
	d7 = d3
c3:
	io = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d8 = d6 + d7
	if d8 < 0 {
		goto c4
	}
	d9 = base.B2i32(86399 < uint32(d8))
c5:
	b7 = io + d9
	goto cS
cY:
	im = *(*int32)(unsafe.Add(a, uint32(z)+28))
	in = *(*int32)(unsafe.Add(a, uint32(z)+24))
	d6 = in
	d7 = im
	goto c3
cZ:
	d5 = aI - d4
	goto c0
c1:
	b6 = aI + d4
	goto c2
c4:
	d9 = -1
	goto c5
cT:
	m.StepsLeft = b - 1
	jn = Fn360(m, z)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto cX
	}
	eG = jn
	goto cU
cV:
	eb = 4
	m.StepsLeft = b - 1
	Fn361(m, b7, eG, Q+12, Q+8, Q+eb)
	a = m.M
	b = m.StepsLeft
	is = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = is
	it = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = it | eb
	iu = *(*int32)(unsafe.Add(a, uint32(z)+20))
	iv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = iu&131071 | iv<<22 | iw<<17
	goto l
cW:
	m.G0 = Q + 16
	goto m
a3:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = iJ
	goto a4
a5:
	m.StepsLeft = b - 1
	iL = Fn356(m, c)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		g = e
		h = aJ
		i = Z
		j = aj
		k = c
		l = T
		n = U
		o = V
		p = W
		q = X
		r = Y
		t = C
		s = 17
		goto a
	}
	ak = iL
	goto a6
a7:
	al = aj
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn357(m, aJ, ak, al)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		g = e
		h = aJ
		i = Z
		j = al
		k = ak
		l = T
		n = U
		o = V
		p = W
		q = X
		r = Y
		t = C
		s = 18
		goto a
	}
	goto ba
bb:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d))) = ec
	b8 = ec
	goto bc
bd:
	ed = 1
	m.StepsLeft = b - 1
	iS = Fn6899(m, Z, 45, ed, d)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == ed {
		g = e
		h = b8
		i = Z
		j = al
		k = ak
		l = T
		n = U
		o = V
		p = W
		q = X
		r = Y
		t = C
		s = 19
		goto a
	}
	bu = iS
	goto be
bf:
	m.StepsLeft = b - 1
	iV = Fn279(m, e, bu)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		g = e
		h = bu
		i = Z
		j = al
		k = ak
		l = T
		n = U
		o = V
		p = W
		q = X
		r = Y
		t = C
		s = 20
		goto a
	}
	b9 = iV
	goto bg
bh:
	m.G0 = d + 112
	m.StepsLeft = b
	return b9
bi:
	m.StepsLeft = b - 1
	Fn2296(m, e, 16854445)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		g = e
		h = aK
		i = aL
		j = aM
		k = aN
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = aT
		t = aU
		s = 21
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	i2 = *(*int32)(unsafe.Add(a, _consts[21]))
	ca = i2
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn2269(m, ca, 16854152, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		g = ca
		h = ee
		i = ef
		j = eg
		k = eh
		l = ei
		n = ej
		o = ek
		p = el
		q = em
		r = en
		t = eH
		s = 22
		goto a
	}
	goto bp
bq:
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
	bJ = 17882144
	bK = 17882080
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
	I = 17881952
	J = 17882016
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
func Fn1607(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4157(m, aZ, a0)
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
	eR = Fn6403(m, 2537, a1, aB, a2)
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
	Fn4158(m, aW, aX)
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
	fc = Fn1606(m, a4, S)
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
	fh = *(*int32)(unsafe.Add(a, _consts[22]))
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
	fj = Fn1529(m, a5, d, 0)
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
	fy = Fn1606(m, bg, bh)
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
	fC = Fn1606(m, bi, bj)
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
	fJ = *(*int32)(unsafe.Add(a, _consts[22]))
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
	fL = Fn1529(m, bm, t, 0)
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
	Fn1542(m, u)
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
	f6 = Fn1544(m, u)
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
	Fn1542(m, r)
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
	gi = Fn1544(m, r)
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
func Fn1608(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4157(m, au, av)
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
	d3 = Fn6403(m, 2537, aw, ae, ax)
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
	Fn4158(m, ar, as)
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
	eo = Fn1606(m, az, aA)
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
	eu = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ew = Fn1529(m, aC, i, 0)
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
	Fn1542(m, j)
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
	eN = Fn1544(m, j)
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
	eS = Fn1606(m, aQ, aR)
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
	eW = Fn1606(m, aS, aT)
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
	e3 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	e5 = Fn1529(m, ai, E, 0)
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
	Fn1542(m, F)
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
	fq = Fn1544(m, F)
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
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	gh = Fn6862(m, gg)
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
	Fn6875(m, g, dv, 2)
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
	gv = Fn6862(m, gu)
	a = m.M
	b = m.StepsLeft
	m.G0 = b6 + dE
	if gv == 0 {
		a3 = e + 8
		goto O
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = 1244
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
	gy = Fn6230(m, a3)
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
		gB = Fn6218(m, aa)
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
	gG = Fn6862(m, gF)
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
	aI = 16877429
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
	g2 = Fn7002(m)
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
	g6 = Fn7102(m, a6)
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
	hb = Fn2276(m, 0, a7, a8, aI, at)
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
	he = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ce
	hf = *(*int32)(unsafe.Add(a, _consts[24]))
	cf = he
	cg = hf
	ch = ab + 12
	goto bN
bO:
	dU = 1
	m.StepsLeft = b - 1
	hh = Fn6986(m, cf, cg, dU, ch)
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
	hw = Fn6230(m, a9)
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
	hA = Fn6218(m, ai)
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
	bb = 1245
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
	cq = 1245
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
	h0 = Fn6892(m, aK, cs, d9)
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
	im = Fn6205(m, z)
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
	is = *(*int32)(unsafe.Add(a, _consts[22]))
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
	iL = Fn6892(m, aO, cy, er)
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
	jm = Fn6909(m, cF, cC, cD, bn)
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
	jV = Fn4192(m, br, cK)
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
	ks = *(*int32)(unsafe.Add(a, _consts[22]))
	bx = ks
	by = eU ^ aS - eU
	goto cO
cP:
	cP = 1
	m.StepsLeft = b - 1
	ku = Fn1529(m, bx, cP, cP)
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
	kM = Fn1584(m, bz, K)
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
	k7 = Fn4192(m, bB, cZ)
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
	lH = Fn6923(m, bH, c0, c1, c2, fh)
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
	Fn6875(m, aX, fk, 2)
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
	fu = 1244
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
	mm = Fn2739(m, fy, 20506, 16)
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
	mX = Fn4687(m, aY, da, fD, -1)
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
	m1 = Fn7057(m, 3995, dg, df, dh)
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
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	eV = base.B2i32(az == 17886768)
	if az == 17886768 {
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
	Fn2295(m, bp, 17886768)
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
		aA = 18650180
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
	e0 = 18651740
b2:
	aA = e0
	goto c
b0:
	aA = 18650176
	goto c
bZ:
	aA = 18650172
	goto c
b1:
	e0 = 18650108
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
	iT = Fn6704(m, bu, bw, 3896)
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
	iY = Fn5834(m, bx)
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
	dr = 16912823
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
	jw = Fn5832(m, 120)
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
	Fn5719(m, ae, dx, dr, bB)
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
	kb = Fn6704(m, bF, bH, 3896)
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
	kg = Fn5834(m, bI)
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
	dD = 16913119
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
	kO = Fn5832(m, 120)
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
	Fn5719(m, ag, dJ, dD, bM)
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
	fV = base.B2i32(aH == 17887000)
	if aH == 17887000 {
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
	Fn2295(m, N, 17887000)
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
		aI = 18650180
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
	fY = 18651740
dm:
	aI = fY
	goto d
dk:
	aI = 18650176
	goto d
dj:
	aI = 18650172
	goto d
dl:
	fY = 18650108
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
	lD = Fn6986(m, bO, 2865, dT, dT)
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
	lG = Fn5860(m, bQ)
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
	lJ = Fn1896(m)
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
	lM = Fn1892(m)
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
	f7 = Fn1840(m, ak)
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
	lS = Fn5816(m, z)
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
	lW = Fn1845(m, z)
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
	l4 = Fn5816(m, z)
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
	l8 = Fn5933(m, z)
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
	mG = Fn6704(m, bX, bZ, 3896)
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
	mL = Fn5834(m, b0)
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
	d3 = 16913332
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
	nj = Fn5832(m, 120)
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
	Fn5719(m, al, d9, d3, b5)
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
	ed = 16958424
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
	nY = Fn5832(m, 120)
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
	Fn5719(m, ao, ej, ed, ca)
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
	if ce == 17887064 {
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
	Fn2295(m, cc, 17887064)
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
	oq = Fn6218(m, ep)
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
	oN = Fn6219(m, H)
	a = m.M
	b = m.StepsLeft
	g4 = oN
fe:
	aV = g4
	goto eZ
fb:
	m.StepsLeft = b - 1
	oO = Fn6203(m, ap)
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
	oQ = Fn5839(m, aT, 16916452, g6)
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
	oT = Fn5907(m, aT, aV)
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
	oW = Fn2224(m, eq, aT, er)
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
	Fn2272(m, ch, 20)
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
	pd = Fn5839(m, aW, 16913500, ha)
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
	ph = *(*int32)(unsafe.Add(a, _consts[25]))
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
	py = Fn6759(m, cn, ew, 2)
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
	p7 = Fn6704(m, ct, cv, 3896)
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
	qc = Fn5834(m, cw)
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
	eA = 16955676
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
	qK = Fn5832(m, 120)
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
	Fn5719(m, as, eG, eA, cA)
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
	q3 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	rk = Fn6759(m, cC, eH, 2)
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
	ry = *(*int32)(unsafe.Add(a, _consts[27]))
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
	rP = Fn6759(m, cE, eI, 2)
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
	so = Fn6219(m, J)
	a = m.M
	b = m.StepsLeft
	hQ = so
gw:
	a3 = hQ
	goto gg
gt:
	m.StepsLeft = b - 1
	sp = Fn6203(m, a0)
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
	sr = Fn5839(m, a1, 16916452, hS)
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
	su = Fn5907(m, a1, a3)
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
	sx = Fn2224(m, eJ, a1, eK)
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
	Fn2272(m, cH, 20)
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
	sO = Fn5839(m, cL, 16913500, hW)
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
	Fn2296(m, au, 16813714)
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
	Fn2296(m, av, 16813657)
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
	Fn2269(m, c5, 16813621, 0)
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
	Fn2296(m, bn, 16778210)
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
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bB = int32(*(*int8)(unsafe.Add(a, uint32(e5)+uint32(_consts[28]))))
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
	am = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[29]))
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
	fr = Fn7978(m, c2, 1000000000, bH)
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
	bK = 16873065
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
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 3407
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
	f4 = Fn5717(m, bM, bK, a1)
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
	bX = 16883695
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 3407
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
	gQ = Fn5717(m, bZ, bX, a9)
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
	hd = *(*int32)(unsafe.Add(a, _consts[30]))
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
	hs = *(*int32)(unsafe.Add(a, _consts[30]))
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
func Fn2345(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gm, gn, gp, gq, gr, J, gs, gt, gu, gv, gw, gx, gy, gz, gA int32
	var x, ap, aq, dI, dJ, W, v, ar, u, gB, gC, gD, gE, gF, gG, gH int32
	var f, gI, gJ, dK, ai, c, gK, gL, dL, dM, b8, aN, aO, gM, as, gN int32
	var dN, b9, ca, cb, gO, dO, gP, gQ, dP, cc, gR, dQ, gS, cd, dR, g int32
	var aP, aQ, e, gT, gU, K, aR, gV, dS, gW, gX, gY, gZ, g0, aS, g1 int32
	var g2, g3, g4, y, aT, at, ce, g5, g6, g7, g8, g9, ha, hb, dT, hc int32
	var hd, cf, he, dU, cg, hf, dV, hg, hh, ch, hi, hj, hk, hl, hm, hn int32
	var ho, hp, aU, hq, hr, hs, dW, dX, ht, X, hu, dY, hv, au, d, hw int32
	var aV, hx, hy, hz, hA, hB, hC, aW, hD, hE, hF, hG, z, aX, av, ci int32
	var hH, hI, hJ, hK, hL, hM, hN, dZ, hO, hP, cj, hQ, d0, ck, hR, d1 int32
	var hS, hT, cl, hU, hV, hW, hX, hY, hZ, h0, h1, aY, h2, h3, h4, d2 int32
	var h5, aZ, h6, a0, d3, h7, a1, h8, h9, ia, ib, ic, id, a2, ie, ig int32
	var ih, ii, A, a3, aw, cm, ij, ik, il, im, in, io, ip, d4, iq, ir int32
	var cn, is, d5, co, it, d6, iu, iv, cp, iw, ix, iy, iz, iA, iB, iC int32
	var iD, a4, iE, iF, iG, d7, iH, a5, iI, a6, d8, iJ, a7, iK, iL, iM int32
	var iN, iO, iP, a8, iQ, iR, iS, iT, B, a9, ax, cq, iU, iV, iW, iX int32
	var iY, iZ, i0, d9, i1, i2, cr, i3, ea, cs, i4, eb, i5, i6, ct, i7 int32
	var i8, i9, ja, jb, jc, jd, je, ba, jf, jg, jh, ec, ji, bb, jj, r int32
	var ed, jk, ee, jl, jm, jn, ef, bc, bd, w, jo, eg, jp, jq, jr, js int32
	var jt, eh, ju, jv, be, ei, jw, cu, jx, jy, jz, jA, jB, jC, jD, jE int32
	var ej, jF, jG, cv, jH, ek, jI, jJ, cw, jK, jL, jM, jN, jO, jP, el int32
	var jQ, jR, jS, em, jT, s, jU, jV, ay, jW, bf, jX, jY, jZ, aj, j0 int32
	var j1, cx, j2, j3, bg, j4, j5, j6, bh, j7, en, eo, cy, j8, ep, cz int32
	var j9, ka, kb, kc, kd, cA, ke, kf, kg, ae, eq, er, kh, ki, kj, kk int32
	var kl, km, kn, cB, ko, kp, es, cC, bi, kq, kr, bj, ks, et, kt, ku int32
	var cD, kv, kw, bk, kx, eu, ky, kz, cE, kA, ev, ew, ex, ey, kB, kC int32
	var kD, kE, kF, kG, cF, kH, kI, kJ, kK, az, bl, kL, ez, kM, kN, kO int32
	var kP, kQ, kR, kS, Y, kT, kU, kV, kW, kX, kY, kZ, eA, k0, eB, k1 int32
	var k2, k3, eC, k4, k5, eD, eE, k6, k7, k8, k9, la, lb, eF, lc, ld int32
	var le, lf, lg, eG, lh, ak, li, eH, cG, lj, cH, lk, ll, lm, ln, lo int32
	var cI, lp, lq, lr, L, eI, eJ, ls, lt, lu, lv, lw, lx, ly, cJ, lz int32
	var lA, eK, eL, aA, lB, bm, al, lC, eM, lD, lE, cK, lF, lG, lH, eN int32
	var lI, eO, lJ, eP, eQ, lK, lL, lM, lN, lO, lP, cL, lQ, lR, lS, eR int32
	var lT, eS, cM, t, lU, bn, lV, lW, aB, lX, bo, lY, lZ, l1, l2, l3 int32
	var l4, bp, l5, l6, l7, l8, C, bq, aC, cN, l9, ma, mb, mc, md, me int32
	var mf, eT, mg, mh, cO, mi, eU, cP, mj, eV, mk, ml, cQ, mm, mn, mo int32
	var mp, mq, mr, ms, mt, br, mu, mv, mw, eW, mx, cR, my, eX, mz, bs int32
	var mA, mB, mC, mD, mE, mF, bt, mG, mH, mI, mJ, D, bu, aD, cS, mK int32
	var mL, mM, mN, mO, mP, mQ, eY, mR, mS, cT, mT, eZ, cU, mU, e0, mV int32
	var mW, cV, mX, mY, mZ, m0, m1, m2, m3, m4, bv, m5, m6, m7, e1, m8 int32
	var cW, m9, e2, na, e3, nb, bw, e4, e5, e6, aE, bx, nc, e7, by, N int32
	var nd, e8, e9, ne, bz, nf, fa, ng, nh, ni, nj, nk, bA, nl, nm, nn int32
	var no, E, bB, aF, cX, np, nq, nr, ns, nt, nu, nv, fb, nw, nx, cY int32
	var ny, fc, cZ, nz, fd, nA, nB, c0, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var bC, nK, nL, nM, fe, nN, am, nO, ff, nP, nQ, nR, nS, nT, nU, nV int32
	var c1, nW, nX, nY, nZ, n0, n1, n2, n3, fg, n4, n5, fh, n6, n7, n8 int32
	var n9, oa, ob, oc, fi, od, oe, of, og, oh, fj, oi, bD, oj, fk, aG int32
	var bE, ok, ol, om, on, oo, op, bF, oq, or, os, ot, F, bG, aH, c2 int32
	var ou, ov, ow, ox, oy, oz, oA, fl, oB, oC, c3, oD, fm, c4, oE, fn int32
	var oF, oG, c5, oH, oI, oJ, oK, oL, oM, oN, oO, bH, oP, oQ, oR, fo int32
	var oS, c6, oT, bI, an, aI, O, oU, bJ, oV, oW, oX, oY, oZ, o0, bK int32
	var o1, o2, o3, o4, G, bL, aJ, c7, o5, o6, o7, o8, o9, pa, pb, fp int32
	var pc, pd, c8, pe, fq, c9, pf, fr, pg, ph, da, pi, pj, pk, pl, pm int32
	var pn, po, pp, bM, pq, pr, ps, fs, pt, ft, pu, pv, fu, db, pw, fv int32
	var fw, fx, Z, dc, H, bN, px, bO, py, pz, pA, bP, pB, pC, af, pD int32
	var bQ, pE, pF, pG, bR, pH, pI, pJ, fy, dd, pK, pL, pM, pN, pO, de int32
	var pP, pQ, pR, ag, fz, fA, pS, pT, pU, pV, pW, pX, pY, df, pZ, p0 int32
	var fB, dg, bS, p1, p2, bT, p3, fC, p4, p5, dh, p6, p7, bU, p8, fD int32
	var p9, qa, di, qb, fE, fF, fG, fH, qc, qd, qe, qf, qg, qh, dj, qi int32
	var qj, qk, ql, aK, qm, fI, qn, qo, qp, qq, qr, qs, qt, aa, qu, qv int32
	var qw, qx, qy, qz, qA, fJ, qB, fK, qC, qD, qE, fL, qF, qG, fM, fN int32
	var qH, qI, qJ, qK, qL, qM, fO, qN, qO, qP, qQ, qR, fP, qS, bV, qT int32
	var dk, dl, bW, dm, qU, dn, qV, qW, qX, qY, qZ, do, q0, q1, q2, P int32
	var fQ, fR, q3, q4, q5, q6, q7, q8, q9, dp, ra, rb, fS, fT, aL, rc int32
	var bX, ao, rd, fU, re, rf, dq, rg, rh, ri, fV, rj, fW, rk, fX, fY int32
	var rl, rm, rn, ro, rp, rq, dr, rr, rs, rt, fZ, ru, f0, Q, R, S int32
	var ab, ac, ad, rv, rw, bY, rx, ds, ry, rz, rA, rB, rC, dt, rD, rE int32
	var rF, T, f1, du, rG, rH, rI, rJ, rK, rL, rM, dv, rN, rO, f2, f3 int32
	var rP, dw, dx, rQ, f4, dy, rR, rS, ah, rT, dz, rU, rV, rW, rX, f5 int32
	var rY, f6, f7, rZ, f8, f9, ga, r0, r1, r2, r3, r4, r5, dA, r6, r7 int32
	var r8, dB, r9, dC, sa, bZ, sb, sc, sd, se, sf, sg, dD, sh, si, sj int32
	var b0, dE, dF, sk, sl, sm, sn, so, sp, sq, sr, gb, gc, ss, st, gd int32
	var su, sv, sw, sx, sy, sz, sA, dG, sB, sC, sD, ge, sE, gf, gg, dH int32
	var gh, gi, gj, gk, gl, sF, aM, b1, b2, b3, b4, b5, b6, b7, sG, sH int32
	var sI, h, i, j, k, l, n, o, p, q, sJ, sK, sL, sM, sN, sO int32
	var U, sP, sQ, sR int32
	var V int64
	I = 0
	gm = m.G1
	if gm == 2 {
		goto ab
	}
	x = l0
	ap = I
	aq = I
	dI = I
	dJ = I
	W = I
	v = I
	ar = I
	u = I
ac:
	gB = m.G1
	if gB == 2 {
		goto ad
	}
	f = I
ae:
	gI = m.G1
	if gI == 0 {
		goto af
	}
	ai = dI
	c = dJ
ag:
	gK = m.G1
	if gK == 0 {
		goto ah
	}
	b8 = ap
	aN = ai
	aO = ar
ai:
	gM = m.G1
	if gM == 0 {
		goto aj
	}
	ca = b8
	cb = aq
ak:
	gO = m.G1
	dO = 0
	if base.B2i32(gO == dO)|base.B2i32(f == dO) != 0 {
		goto al
	}
am:
	gQ = m.G1
	if gQ == 0 {
		goto an
	}
	dP = ca
	cc = cb
ao:
	gR = m.G1
	if gR == 0 {
		goto ap
	}
	g = x
	aP = dP
	aQ = aN
	e = aO
aq:
	gT = m.G1
	if gT == 0 {
		goto ar
	}
	K = cc
	aR = aQ
as:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(f == 1) != 0 {
		goto at
	}
	X = aP
au:
	hu = m.G1
	if hu == 0 {
		goto av
	}
	au = aR
	d = W
aw:
	hw = m.G1
	if hw == 0 {
		goto ax
	}
	aV = au
ay:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 2) != 0 {
		goto az
	}
	aZ = K
aA:
	h6 = m.G1
	if h6 == 0 {
		goto aB
	}
	a0 = aZ
	d3 = aV
aC:
	h7 = m.G1
	if h7 != 0 {
		goto aD
	}
	a1 = c + 40
aE:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
	a5 = a0
aG:
	iI = m.G1
	if iI == 0 {
		goto aH
	}
	a6 = a5
	d8 = a1
aI:
	iJ = m.G1
	if iJ != 0 {
		goto aJ
	}
	a7 = c + 40
aK:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(f == 4) != 0 {
		goto aL
	}
	bb = a6
aM:
	jj = m.G1
	if jj == 0 {
		goto aN
	}
	r = bb
	ed = a7
aO:
	jk = m.G1
	if jk == 0 {
		goto aP
	}
	bc = X
	bd = ed
	w = v
aQ:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 5) != 0 {
		goto aR
	}
	s = u
aS:
	jU = m.G1
	if jU == 0 {
		goto aT
	}
	ay = bc
aU:
	jW = m.G1
	if jW == 0 {
		goto aV
	}
	bf = bd
aW:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(f == 6) != 0 {
		goto aX
	}
	aj = ay
aY:
	j0 = m.G1
	if j0 == 0 {
		goto aZ
	}
	cx = bf
a0:
	j2 = m.G1
	if j2 == 0 {
		goto a1
	}
	bg = cx
a2:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(f == 7) != 0 {
		goto a3
	}
	bh = aj
a4:
	j7 = m.G1
	if j7 == 0 {
		goto a5
	}
	cy = bg
a6:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(f == 8) != 0 {
		goto a7
	}
a8:
	az = bh
	bl = cy
j:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(f == 9) != 0 {
		goto a9
	}
	ak = bl
ba:
	li = m.G1
	if li == 0 {
		goto bb
	}
	cG = az
bc:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(f == 10) != 0 {
		goto bd
	}
	eS = ak
be:
	cM = cG
	t = eS
k:
	lU = m.G1
	if lU != 0 {
		goto bf
	}
	bn = d & 3
bg:
	lV = m.G1
	if lV == 0 {
		goto bh
	}
	aB = bn
bi:
	lX = m.G1
	if lX == 0 {
		goto bj
	}
	bo = aB
bk:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(f == 11) != 0 {
		goto bl
	}
	cR = bo
bm:
	my = m.G1
	if my == 0 {
		Z = cR
		dc = r
		H = d
		bN = w
		goto l
	}
	eX = cR
bn:
	mz = m.G1
	if mz != 0 {
		goto bo
	}
	bs = c + 88
bp:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(f == 12) != 0 {
		goto bq
	}
	cW = bs
br:
	m9 = m.G1
	if m9 == 0 {
		Z = cW
		dc = r
		H = d
		bN = w
		goto l
	}
	e2 = cW
bs:
	na = m.G1
	if na == 0 {
		goto bt
	}
	e3 = e2
bu:
	nb = m.G1
	if nb == 0 {
		goto bv
	}
	e5 = e3
	e6 = w
bw:
	aE = e5
	bx = e6
e:
	nc = m.G1
	if nc == 0 {
		goto bx
	}
	by = aE
	N = bx
by:
	nd = m.G1
	if nd == 0 {
		goto bz
	}
	bz = by
bA:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(f == 13) != 0 {
		goto bB
	}
	am = bz
bC:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(f == 14) != 0 {
		goto bD
	}
	bD = N
bE:
	oj = m.G1
	if oj == 0 {
		goto bF
	}
	aG = d
	bE = bD
bG:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(f == 15) != 0 {
		goto bH
	}
	c6 = r
bI:
	oT = m.G1
	if oT == 0 {
		Q = am
		R = c6
		S = t
		ab = aG
		ac = bE
		ad = s
		goto b
	}
	bI = am
	an = c6
	aI = aG
	O = bE
f:
	oU = m.G1
	if oU != 0 {
		goto bJ
	}
	bJ = c + 88
bK:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(f == 16) != 0 {
		goto bL
	}
	ft = bJ
bM:
	pu = m.G1
	if pu == 0 {
		goto bN
	}
	fx = aI
bO:
	Z = ft
	dc = an
	H = fx
	bN = O
l:
	px = m.G1
	if px != 0 {
		goto bP
	}
	bO = c + 12
bQ:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(f == 17) != 0 {
		goto bR
	}
	bP = bO
bS:
	pB = m.G1
	if pB == 0 {
		goto bT
	}
	af = bN
bU:
	pD = m.G1
	if pD == 0 {
		goto bV
	}
	bQ = bP
bW:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(f == 18) != 0 {
		goto bX
	}
	bR = bQ
bY:
	pH = m.G1
	if pH == 0 {
		goto bZ
	}
b0:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(f == 19) != 0 {
		goto b1
	}
b2:
	aK = bR
m:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(f == 20) != 0 {
		goto b3
	}
	bV = aK
b4:
	qT = m.G1
	if base.B2i32(qT == 0)&base.B2i32(bV != 2) != 0 {
		Q = Z
		R = bV
		S = t
		ab = H
		ac = af
		ad = s
		goto b
	}
	dk = Z
	dl = bV
	bW = H
	dm = af
b5:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(f == 21) != 0 {
		goto b6
	}
	f0 = dl
b7:
	Q = dk
	R = f0
	S = t
	ab = bW
	ac = dm
	ad = s
b:
	rv = m.G1
	if rv == 0 {
		goto b8
	}
	bY = g
b9:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(f == 22) != 0 {
		goto ca
	}
	dC = bY
cb:
	sa = m.G1
	if sa == 0 {
		goto cc
	}
	bZ = dC
cd:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(f == 23) != 0 {
		goto ce
	}
	gf = Q
cf:
	gg = bZ
	dH = gf
	gh = R
	gi = S
	gj = ab
	gk = ac
	gl = ad
cg:
	sF = m.G1
	if sF == 0 {
		goto ch
	}
	aM = gg
	b1 = dH
	b2 = gh
	b3 = gi
	b4 = gj
	b5 = gk
	b6 = e
	b7 = gl
g:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(f == 24) != 0 {
		goto ci
	}
cj:
	sI = m.G1
	if sI == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 36
	gr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(J)))
	gt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(J)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(J)+24))
	gy = *(*int32)(unsafe.Add(a, uint32(J)+28))
	gz = *(*int32)(unsafe.Add(a, uint32(J)+32))
	gA = *(*int32)(unsafe.Add(a, uint32(J)+16))
	x = gs
	ap = gt
	aq = gA
	dI = gu
	dJ = gv
	W = gw
	v = gx
	ar = gy
	u = gz
	goto ac
a:
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = q
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN + 4
	sO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(U))) = h
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = p
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 36
	m.StepsLeft = b
	return 0
ad:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	f = gH
	goto ae
af:
	gJ = m.G0
	dK = gJ - 112
	m.G0 = dK
	ai = base.B2i32(x == 0)
	c = dK
	goto ag
ah:
	if ai != 0 {
		aM = x
		b1 = ap
		b2 = aq
		b3 = ai
		b4 = W
		b5 = v
		b6 = ar
		b7 = u
		goto g
	}
	if x&3 != 0 {
		aM = x
		b1 = ap
		b2 = aq
		b3 = ai
		b4 = W
		b5 = v
		b6 = ar
		b7 = u
		goto g
	}
	gL = *(*int32)(unsafe.Add(a, uint32(x)))
	if gL&31 != 12 {
		aM = x
		b1 = ap
		b2 = aq
		b3 = ai
		b4 = W
		b5 = v
		b6 = ar
		b7 = u
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dM = dL & -2
	b8 = dM
	aN = dM
	aO = dL
	goto ai
aj:
	as = b8
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = base.B2i32(as == 17888112)
	if as == 17888112 {
		dP = as
		cc = gN
		goto ao
	}
	dN = as + 52
	b9 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if b9 != 0 {
		as = b9
		goto cl
	}
	ca = b9
	cb = dN
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2295(m, aN, 17888112)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		h = x
		i = ca
		j = cb
		k = aN
		l = W
		n = v
		o = aO
		p = u
		q = 0
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dQ = x + 20
	if aO&1 == 0 {
		goto cm
	}
	cd = dQ
cn:
	dR = *(*int32)(unsafe.Add(a, uint32(cd)))
	g = cd
	aP = 2
	aQ = base.B2i32(dR == 2)
	e = dR
	goto aq
cm:
	gS = *(*int32)(unsafe.Add(a, uint32(dQ)))
	cd = gS
	goto cn
ar:
	if aQ != 0 {
		gg = g
		dH = aP
		gh = cc
		gi = aQ
		gj = W
		gk = v
		gl = u
		goto cg
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	gU = *(*int32)(unsafe.Add(a, _consts[31]))
	K = gU
	aR = c + 88
	goto as
at:
	dS = 0
	gW = m.G1
	if gW == 2 {
		goto co
	}
	y = aR
	aT = 16974672
	at = dS
	ce = K
cp:
	g5 = m.G1
	if g5 == 2 {
		goto cq
	}
	dT = dS
cr:
	hc = m.G1
	if hc == 0 {
		goto cs
	}
	cf = ce
ct:
	he = m.G1
	if he == 0 {
		goto cu
	}
	cg = aT
cv:
	hf = m.G1
	dV = 0
	if base.B2i32(hf == dV)|base.B2i32(dT == dV) != 0 {
		goto cw
	}
cx:
	hh = m.G1
	if hh == 0 {
		goto cy
	}
	ch = cg
n:
	hi = m.G1
	if hi == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dX = 1
	ht = m.G1
	if ht == dX {
		h = g
		i = aP
		j = K
		k = aR
		l = W
		n = v
		o = e
		p = u
		q = dX
		goto a
	}
	X = dW
	goto au
co:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 16
	g0 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	g2 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	y = g1
	aT = g2
	at = g3
	ce = g4
	goto cp
cA:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = y
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cf
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	dW = 0
	goto o
cq:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	dT = hb
	goto cr
cs:
	m.StepsLeft = b - 1
	hd = Fn1839(m, ce)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(y))) = -1073733627
	cf = hd
	goto ct
cu:
	if aT != 0 {
		ch = aT
		goto n
	}
	dU = 16974672
	if at == 0 {
		ch = dU
		goto n
	}
	cg = dU
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto cA
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(y))) = cf<<22 | -1073733627
	hj = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(y+20))) = at
	*(*int32)(unsafe.Add(a, uint32(y+16))) = ch
	*(*int32)(unsafe.Add(a, uint32(y+12))) = at
	*(*int32)(unsafe.Add(a, uint32(y+4))) = hj
	dW = y
	goto o
av:
	dY = g + 4
	hv = *(*int32)(unsafe.Add(a, uint32(dY)))
	au = dY
	d = hv
	goto aw
ax:
	switch d {
	case 0:
		a6 = K
		d8 = au
		goto aI
	default:
		r = K
		ed = au
		goto aO
	case 2:
	case 6:
		a0 = K
		d3 = au
		goto aC
	}
	aV = c + 40
	goto ay
az:
	hy = m.G1
	if hy == 2 {
		goto cB
	}
	z = aV
	aX = 16835561
	av = 3
	ci = K
cC:
	hH = m.G1
	if hH == 2 {
		goto cD
	}
	dZ = 0
cE:
	hO = m.G1
	if hO == 0 {
		goto cF
	}
	cj = ci
cG:
	hQ = m.G1
	if hQ == 0 {
		goto cH
	}
	ck = aX
cI:
	hR = m.G1
	d1 = 0
	if base.B2i32(hR == d1)|base.B2i32(dZ == d1) != 0 {
		goto cJ
	}
cK:
	hT = m.G1
	if hT == 0 {
		goto cL
	}
	cl = ck
p:
	hU = m.G1
	if hU == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h5 = m.G1
	if h5 == 1 {
		h = g
		i = X
		j = K
		k = aV
		l = d
		n = v
		o = e
		p = u
		q = 2
		goto a
	}
	aZ = d2
	goto aA
cB:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 16
	hC = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(aW)))
	hE = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	z = hD
	aX = hE
	av = hF
	ci = hG
	goto cC
cN:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = z
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cj
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 16
	d2 = 0
	goto q
cD:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dZ = hN
	goto cE
cF:
	m.StepsLeft = b - 1
	hP = Fn1839(m, ci)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(z))) = -1073733627
	cj = hP
	goto cG
cH:
	if aX != 0 {
		cl = aX
		goto p
	}
	d0 = 16974672
	if av == 0 {
		cl = d0
		goto p
	}
	ck = d0
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cN
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(z))) = cj<<22 | -1073733627
	hV = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(z+20))) = av
	*(*int32)(unsafe.Add(a, uint32(z+16))) = cl
	*(*int32)(unsafe.Add(a, uint32(z+12))) = av
	*(*int32)(unsafe.Add(a, uint32(z+4))) = hV
	d2 = z
	goto q
aB:
	Q = X
	R = aZ
	S = aZ
	ab = d
	ac = v
	ad = u
	goto b
aD:
	a1 = d3
	goto aE
aF:
	h9 = m.G1
	if h9 == 2 {
		goto cO
	}
	A = a1
	a3 = 16849923
	aw = 4
	cm = a0
cP:
	ij = m.G1
	if ij == 2 {
		goto cQ
	}
	d4 = 0
cR:
	iq = m.G1
	if iq == 0 {
		goto cS
	}
	cn = cm
cT:
	is = m.G1
	if is == 0 {
		goto cU
	}
	co = a3
cV:
	it = m.G1
	d6 = 0
	if base.B2i32(it == d6)|base.B2i32(d4 == d6) != 0 {
		goto cW
	}
cX:
	iv = m.G1
	if iv == 0 {
		goto cY
	}
	cp = co
r:
	iw = m.G1
	if iw == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iH = m.G1
	if iH == 1 {
		h = g
		i = X
		j = a0
		k = a1
		l = d
		n = v
		o = e
		p = u
		q = 3
		goto a
	}
	a5 = d7
	goto aG
cO:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(a2)))
	ig = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	A = ie
	a3 = ig
	aw = ih
	cm = ii
	goto cP
c0:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = A
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cn
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 16
	d7 = 0
	goto s
cQ:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	d4 = ip
	goto cR
cS:
	m.StepsLeft = b - 1
	ir = Fn1839(m, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(A))) = -1073733627
	cn = ir
	goto cT
cU:
	if a3 != 0 {
		cp = a3
		goto r
	}
	d5 = 16974672
	if aw == 0 {
		cp = d5
		goto r
	}
	co = d5
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto c0
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(A))) = cn<<22 | -1073733627
	ix = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(A+20))) = aw
	*(*int32)(unsafe.Add(a, uint32(A+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(A+12))) = aw
	*(*int32)(unsafe.Add(a, uint32(A+4))) = ix
	d7 = A
	goto s
aH:
	Q = X
	R = a5
	S = a5
	ab = d
	ac = v
	ad = u
	goto b
aJ:
	a7 = d8
	goto aK
aL:
	iL = m.G1
	if iL == 2 {
		goto c1
	}
	B = a7
	a9 = 16855421
	ax = 5
	cq = a6
c2:
	iU = m.G1
	if iU == 2 {
		goto c3
	}
	d9 = 0
c4:
	i1 = m.G1
	if i1 == 0 {
		goto c5
	}
	cr = cq
c6:
	i3 = m.G1
	if i3 == 0 {
		goto c7
	}
	cs = a9
c8:
	i4 = m.G1
	eb = 0
	if base.B2i32(i4 == eb)|base.B2i32(d9 == eb) != 0 {
		goto c9
	}
da:
	i6 = m.G1
	if i6 == 0 {
		goto db
	}
	ct = cs
t:
	i7 = m.G1
	if i7 == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ji = m.G1
	if ji == 1 {
		h = g
		i = X
		j = a6
		k = a7
		l = d
		n = v
		o = e
		p = u
		q = 4
		goto a
	}
	bb = ec
	goto aM
c1:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 16
	iP = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	iR = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	B = iQ
	a9 = iR
	ax = iS
	cq = iT
	goto c2
dd:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = B
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cr
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 16
	ec = 0
	goto u
c3:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	d9 = i0
	goto c4
c5:
	m.StepsLeft = b - 1
	i2 = Fn1839(m, cq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(B))) = -1073733627
	cr = i2
	goto c6
c7:
	if a9 != 0 {
		ct = a9
		goto t
	}
	ea = 16974672
	if ax == 0 {
		ct = ea
		goto t
	}
	cs = ea
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto dd
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(B))) = cr<<22 | -1073733627
	i8 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(B+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(B+16))) = ct
	*(*int32)(unsafe.Add(a, uint32(B+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(B+4))) = i8
	ec = B
	goto u
aN:
	Q = X
	R = bb
	S = bb
	ab = d
	ac = v
	ad = u
	goto b
aP:
	ee = e + 16
	jl = *(*int32)(unsafe.Add(a, uint32(e+12)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if jm&32 != 0 {
		goto de
	}
	ef = ee
df:
	bc = ef
	bd = 0
	w = jl
	goto aQ
de:
	jn = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = jn
	goto df
aR:
	eg = 0
	jp = m.G1
	if jp == 2 {
		goto dg
	}
	be = e
	ei = eg
dh:
	jw = m.G1
	if jw != 0 {
		goto di
	}
	cu = 0
dj:
	jx = m.G1
	jy = m.G1
	if jy == 2 {
		goto dk
	}
	ej = eg
dl:
	if base.B2i32(jx == 0)|base.B2i32(ej == 0) != 0 {
		goto dm
	}
	cv = be
dn:
	jH = m.G1
	if jH == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jT = m.G1
	if jT == 1 {
		h = g
		i = bc
		j = r
		k = bd
		l = d
		n = w
		o = e
		p = u
		q = 5
		goto a
	}
	s = em
	goto aS
dp:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = 0
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(el))) = be
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = cu
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 8
	em = 0
	goto v
dg:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 8
	jt = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(eh)))
	jv = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	be = ju
	ei = jv
	goto dh
di:
	cu = ei
	goto dj
dk:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	ej = jE
	goto dl
dm:
	m.StepsLeft = b - 1
	jF = Fn1843(m, be)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto dp
	}
	cv = jF
	goto dn
do:
	if cv < 0 {
		cw = cu
		goto w
	}
	ek = cv & 16777215
	jI = *(*int32)(unsafe.Add(a, _consts[33]))
	if jI <= ek {
		cw = 0
		goto w
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ek<<4)+uint32(_consts[34])))
	cw = jJ
w:
	em = cw
	goto v
aT:
	m.StepsLeft = b - 1
	jV = Fn5212(m, 16810384, 4, bc, w, s)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(jV < 0)
	goto aU
aV:
	if ay != 0 {
		cM = ay
		t = bd
		goto k
	}
	bf = c + 12
	goto aW
aX:
	m.StepsLeft = b - 1
	jY = Fn2424(m, 1532, d, bf)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		h = g
		i = ay
		j = r
		k = bf
		l = d
		n = w
		o = e
		p = s
		q = 6
		goto a
	}
	aj = jY
	goto aY
aZ:
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = j1
	goto a0
a1:
	if cx == 0 {
		goto dq
	}
dr:
	bg = c + 12
	goto a2
dq:
	j3 = base.B2i32(aj&-9 != 2)
	if aj&-9 != 2 {
		az = aj
		bl = j3
		goto j
	}
	goto dr
a3:
	m.StepsLeft = b - 1
	j5 = Fn2424(m, 1148, d, bg)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		h = g
		i = aj
		j = r
		k = bg
		l = d
		n = w
		o = e
		p = s
		q = 7
		goto a
	}
	bh = j5
	goto a4
a5:
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eo = base.B2i32(en == 0)
	if en == 0 {
		az = bh
		bl = eo
		goto j
	}
	cy = eo
	goto a6
a7:
	ep = 2
	cz = 0
	j9 = m.G1
	if j9 == ep {
		goto ds
	}
	ae = ep
	eq = cz
	er = cz
dt:
	kh = m.G1
	if kh == 2 {
		goto du
	}
	cB = cz
dv:
	ko = m.G1
	if ko == 0 {
		goto dw
	}
	cC = eq
	bi = er
dx:
	kq = m.G1
	if kq == 0 {
		goto dy
	}
	bj = cC
dz:
	ks = m.G1
	et = 0
	if base.B2i32(ks == et)|base.B2i32(cB == et) != 0 {
		goto dA
	}
	cD = bj
dB:
	kv = m.G1
	if kv == 0 {
		goto dC
	}
	bk = ae
dD:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(cB == 1) != 0 {
		goto dE
	}
dF:
	kz = m.G1
	if kz == 0 {
		goto dG
	}
	cE = bk
x:
	kA = m.G1
	if kA == 0 {
		goto dH
	}
y:
	kK = m.G1
	if kK == 1 {
		h = g
		i = bh
		j = r
		k = cy
		l = d
		n = w
		o = e
		p = s
		q = 8
		goto a
	}
	goto a8
ds:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 12
	kd = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = *(*int32)(unsafe.Add(a, uint32(cA)))
	kf = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	ae = ke
	eq = kg
	er = kf
	goto dt
z:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = ey
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ew
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = bi
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 12
	goto y
du:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	cB = kn
	goto dv
dw:
	kp = m.G0
	es = kp - 16
	m.G0 = es
	cC = base.B2i32(ae == 2)
	bi = es
	goto dx
dy:
	if cC != 0 {
		cE = ae
		goto x
	}
	kr = *(*int32)(unsafe.Add(a, _consts[35]))
	bj = kr
	goto dz
dA:
	m.StepsLeft = b - 1
	kt = Fn4349(m, ae, bj)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		ew = ae
		ex = bj
		ey = 0
		goto z
	}
	cD = kt
	goto dB
dC:
	if cD != 0 {
		cE = ae
		goto x
	}
	kw = *(*int32)(unsafe.Add(a, _consts[19]))
	bk = kw
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn2269(m, bk, 16948734, 0)
	a = m.M
	b = m.StepsLeft
	eu = 1
	ky = m.G1
	if ky == eu {
		ew = bk
		ex = cD
		ey = eu
		goto z
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(ev+76))) = cE
	m.G0 = bi + 16
	goto y
a9:
	ez = 0
	kM = m.G1
	if kM == 2 {
		goto dI
	}
	Y = az
dJ:
	kT = m.G1
	if kT == 2 {
		goto dK
	}
	eA = ez
dL:
	k0 = m.G1
	if k0 != 0 {
		goto dM
	}
	eB = base.B2i32(Y == 0)
dN:
	k1 = m.G1
	if k1 == 0 {
		goto dO
	}
dP:
	k3 = m.G1
	eC = 0
	if base.B2i32(k3 == eC)|base.B2i32(eA == eC) != 0 {
		goto dQ
	}
	eD = Y
dR:
	eE = eD
dS:
	k6 = m.G1
	if k6 == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lh = m.G1
	if lh == 1 {
		h = g
		i = az
		j = r
		k = bl
		l = d
		n = w
		o = e
		p = s
		q = 9
		goto a
	}
	ak = eG
	goto ba
dI:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	Y = kS
	goto dJ
dU:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = 0
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	eF = 4
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + eF
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = Y
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + eF
	eG = 0
	goto A
dK:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	eA = kZ
	goto dL
dM:
	eB = ez
	goto dN
dO:
	if eB != 0 {
		goto B
	}
	if Y&3 != 0 {
		goto B
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if k2&31 == 5 {
		eE = Y
		goto dS
	}
B:
	goto dP
dQ:
	m.StepsLeft = b - 1
	k4 = Fn4370(m, Y, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		goto dU
	}
	eD = k4
	goto dR
dT:
	eG = eE
	goto A
bb:
	eH = base.B2i32(ak != 2)
	if ak != 2 {
		cM = eH
		t = ak
		goto k
	}
	cG = eH
	goto bc
bd:
	cH = 0
	lk = m.G1
	if lk == 2 {
		goto dV
	}
	L = d
	eI = cH
	eJ = cH
dW:
	ls = m.G1
	if ls == 2 {
		goto dX
	}
	cJ = cH
dY:
	lz = m.G1
	if lz == 0 {
		goto dZ
	}
	bm = eI
	al = eJ
d0:
	lC = m.G1
	eM = 0
	if base.B2i32(lC == eM)|base.B2i32(cJ == eM) != 0 {
		goto d1
	}
	cK = bm
d2:
	lF = m.G1
	if lF == 0 {
		goto d3
	}
d4:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(cJ == 1) != 0 {
		goto d5
	}
	eO = L
d6:
	lJ = m.G1
	if lJ == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lT = m.G1
	if lT == 1 {
		h = g
		i = cG
		j = r
		k = ak
		l = d
		n = w
		o = e
		p = s
		q = 10
		goto a
	}
	eS = eR
	goto be
dV:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 12
	lo = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(cI)))
	lq = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	L = lp
	eI = lr
	eJ = lq
	goto dW
D:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = eQ
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = L
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = al
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 12
	eR = 0
	goto C
dX:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	cJ = ly
	goto dY
dZ:
	lA = m.G0
	eK = lA - 16
	m.G0 = eK
	if L == 0 {
		goto E
	}
	if L&3 != 0 {
		goto E
	}
	aA = L + 4
c:
	lB = *(*int32)(unsafe.Add(a, uint32(aA)))
	bm = lB
	al = eK
	goto d0
E:
	switch L {
	case 0:
		aA = 18650180
		goto c
	default:
	case 2:
		goto d8
	case 6:
		goto d9
	}
	if L&1 != 0 {
		goto ea
	}
	eL = 18651740
eb:
	aA = eL
	goto c
d9:
	aA = 18650176
	goto c
d8:
	aA = 18650172
	goto c
ea:
	eL = 18650108
	goto eb
d1:
	m.StepsLeft = b - 1
	lD = Fn6712(m, bm)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		eP = bm
		eQ = 0
		goto D
	}
	cK = lD
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(al))) = cK
	goto d4
d5:
	m.StepsLeft = b - 1
	lH = Fn5723(m, 16912610, al)
	a = m.M
	b = m.StepsLeft
	eN = 1
	lI = m.G1
	if lI == eN {
		eP = cK
		eQ = eN
		goto D
	}
	eO = lH
	goto d6
d7:
	m.G0 = al + 16
	eR = eO
	goto C
bf:
	bn = cM
	goto bg
bh:
	if bn != 0 {
		e3 = bn
		goto bu
	}
	lW = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = lW&31 - 2
	goto bi
bj:
	switch aB {
	case 0:
		eX = aB
		goto bn
	case 1:
	default:
		e2 = aB
		goto bs
	}
	bo = c + 88
	goto bk
bl:
	lZ = m.G1
	if lZ == 2 {
		goto ec
	}
	C = bo
	bq = 16949422
	aC = 7
	cN = r
ed:
	l9 = m.G1
	if l9 == 2 {
		goto ee
	}
	eT = 0
ef:
	mg = m.G1
	if mg == 0 {
		goto eg
	}
	cO = cN
eh:
	mi = m.G1
	if mi == 0 {
		goto ei
	}
	cP = bq
ej:
	mj = m.G1
	eV = 0
	if base.B2i32(mj == eV)|base.B2i32(eT == eV) != 0 {
		goto ek
	}
el:
	ml = m.G1
	if ml == 0 {
		goto em
	}
	cQ = cP
F:
	mm = m.G1
	if mm == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	mx = m.G1
	if mx == 1 {
		h = g
		i = bo
		j = r
		k = t
		l = d
		n = w
		o = e
		p = s
		q = 11
		goto a
	}
	cR = eW
	goto bm
ec:
	l1 = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 - 16
	l4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	l6 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	C = l5
	bq = l6
	aC = l7
	cN = l8
	goto ed
eo:
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = 0
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 4
	mt = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(br))) = C
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cO
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 16
	eW = 0
	goto G
ee:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	eT = mf
	goto ef
eg:
	m.StepsLeft = b - 1
	mh = Fn1839(m, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(C))) = -1073733627
	cO = mh
	goto eh
ei:
	if bq != 0 {
		cQ = bq
		goto F
	}
	eU = 16974672
	if aC == 0 {
		cQ = eU
		goto F
	}
	cP = eU
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		goto eo
	}
	goto el
em:
	base.Wasm_trap_unreachable()
	for {
	}
en:
	*(*int32)(unsafe.Add(a, uint32(C))) = cO<<22 | -1073733627
	mn = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(C+20))) = aC
	*(*int32)(unsafe.Add(a, uint32(C+16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(C+12))) = aC
	*(*int32)(unsafe.Add(a, uint32(C+4))) = mn
	eW = C
	goto G
bo:
	bs = eX
	goto bp
bq:
	mB = m.G1
	if mB == 2 {
		goto ep
	}
	D = bs
	bu = 16948934
	aD = 6
	cS = r
eq:
	mK = m.G1
	if mK == 2 {
		goto er
	}
	eY = 0
es:
	mR = m.G1
	if mR == 0 {
		goto et
	}
	cT = cS
eu:
	mT = m.G1
	if mT == 0 {
		goto ev
	}
	cU = bu
ew:
	mU = m.G1
	e0 = 0
	if base.B2i32(mU == e0)|base.B2i32(eY == e0) != 0 {
		goto ex
	}
ey:
	mW = m.G1
	if mW == 0 {
		goto ez
	}
	cV = cU
H:
	mX = m.G1
	if mX == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m8 = m.G1
	if m8 == 1 {
		h = g
		i = bs
		j = r
		k = t
		l = d
		n = w
		o = e
		p = s
		q = 12
		goto a
	}
	cW = e1
	goto br
ep:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 16
	mF = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(bt)))
	mH = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	D = mG
	bu = mH
	aD = mI
	cS = mJ
	goto eq
eB:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = 0
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = D
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cT
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 16
	e1 = 0
	goto I
er:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	eY = mQ
	goto es
et:
	m.StepsLeft = b - 1
	mS = Fn1839(m, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(D))) = -1073733627
	cT = mS
	goto eu
ev:
	if bu != 0 {
		cV = bu
		goto H
	}
	eZ = 16974672
	if aD == 0 {
		cV = eZ
		goto H
	}
	cU = eZ
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		goto eB
	}
	goto ey
ez:
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(D))) = cT<<22 | -1073733627
	mY = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(D+20))) = aD
	*(*int32)(unsafe.Add(a, uint32(D+16))) = cV
	*(*int32)(unsafe.Add(a, uint32(D+12))) = aD
	*(*int32)(unsafe.Add(a, uint32(D+4))) = mY
	e1 = D
	goto I
bt:
	aE = d + 4
	bx = w
	goto e
bv:
	bw = d - 2
	switch bw {
	case 0:
		aE = 18650172
		bx = bw
		goto e
	default:
	case 4:
		goto eC
	}
	if d&1 != 0 {
		goto eD
	}
	e4 = 18651740
eE:
	e5 = e4
	e6 = bw
	goto bw
eC:
	aE = 18650176
	bx = bw
	goto e
eD:
	e4 = 18650108
	goto eE
bx:
	e7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	by = base.B2i32(e7 == 0)
	N = e7
	goto by
bz:
	if by != 0 {
		bI = by
		an = r
		aI = d
		O = N
		goto f
	}
	e8 = N & 3
	if e8 != 0 {
		bI = e8
		an = r
		aI = d
		O = N
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ne = base.B2i32(e9&8223 != 8194)
	if e9&8223 != 8194 {
		bI = ne
		an = r
		aI = d
		O = N
		goto f
	}
	bz = c + 88
	goto bA
bB:
	fa = 0
	ng = m.G1
	if ng == 2 {
		goto eF
	}
	E = bz
	bB = 16974672
	aF = fa
	cX = r
eG:
	np = m.G1
	if np == 2 {
		goto eH
	}
	fb = fa
eI:
	nw = m.G1
	if nw == 0 {
		goto eJ
	}
	cY = cX
eK:
	ny = m.G1
	if ny == 0 {
		goto eL
	}
	cZ = bB
eM:
	nz = m.G1
	fd = 0
	if base.B2i32(nz == fd)|base.B2i32(fb == fd) != 0 {
		goto eN
	}
eO:
	nB = m.G1
	if nB == 0 {
		goto eP
	}
	c0 = cZ
J:
	nC = m.G1
	if nC == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	nN = m.G1
	if nN == 1 {
		h = g
		i = bz
		j = r
		k = t
		l = d
		n = N
		o = e
		p = s
		q = 13
		goto a
	}
	am = fe
	goto bC
eF:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 16
	nk = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(nk)))
	nl = *(*int32)(unsafe.Add(a, uint32(bA)))
	nm = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	no = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	E = nl
	bB = nm
	aF = nn
	cX = no
	goto eG
eR:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = E
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = cY
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 16
	fe = 0
	goto K
eH:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 4
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	fb = nv
	goto eI
eJ:
	m.StepsLeft = b - 1
	nx = Fn1839(m, cX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(E))) = -1073733627
	cY = nx
	goto eK
eL:
	if bB != 0 {
		c0 = bB
		goto J
	}
	fc = 16974672
	if aF == 0 {
		c0 = fc
		goto J
	}
	cZ = fc
	goto eM
eN:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		goto eR
	}
	goto eO
eP:
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	*(*int32)(unsafe.Add(a, uint32(E))) = cY<<22 | -1073733627
	nD = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(E+20))) = aF
	*(*int32)(unsafe.Add(a, uint32(E+16))) = c0
	*(*int32)(unsafe.Add(a, uint32(E+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(E+4))) = nD
	fe = E
	goto K
bD:
	ff = 0
	nP = m.G1
	if nP == 2 {
		goto eS
	}
	c1 = ff
eT:
	nW = m.G1
	nX = m.G1
	if nX == 2 {
		goto eU
	}
	fg = ff
eV:
	if base.B2i32(nW == 0)|base.B2i32(fg == 0) != 0 {
		goto eW
	}
	fh = c1
eX:
	n6 = m.G1
	if n6 == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	oi = m.G1
	if oi == 1 {
		h = g
		i = am
		j = r
		k = t
		l = d
		n = N
		o = e
		p = s
		q = 14
		goto a
	}
	bD = fj
	goto bE
eS:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	c1 = nV
	goto eT
eZ:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = 0
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	fi = 4
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + fi
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = c1
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + fi
	fj = 0
	goto L
eU:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 4
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	fg = n3
	goto eV
eW:
	m.StepsLeft = b - 1
	n4 = Fn1629(m)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		goto eZ
	}
	fh = n4
	goto eX
eY:
	n7 = *(*int32)(unsafe.Add(a, uint32(fh+8)))
	fj = n7
	goto L
bF:
	fk = base.B2i32(d != bD)
	if d != bD {
		dk = am
		dl = r
		bW = d
		dm = fk
		goto b5
	}
	aG = c - -64
	bE = fk
	goto bG
bH:
	ol = m.G1
	if ol == 2 {
		goto e0
	}
	F = aG
	bG = 16830997
	aH = 4
	c2 = r
e1:
	ou = m.G1
	if ou == 2 {
		goto e2
	}
	fl = 0
e3:
	oB = m.G1
	if oB == 0 {
		goto e4
	}
	c3 = c2
e5:
	oD = m.G1
	if oD == 0 {
		goto e6
	}
	c4 = bG
e7:
	oE = m.G1
	fn = 0
	if base.B2i32(oE == fn)|base.B2i32(fl == fn) != 0 {
		goto e8
	}
e9:
	oG = m.G1
	if oG == 0 {
		goto fa
	}
	c5 = c4
M:
	oH = m.G1
	if oH == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	oS = m.G1
	if oS == 1 {
		h = g
		i = am
		j = r
		k = t
		l = aG
		n = bE
		o = e
		p = s
		q = 15
		goto a
	}
	c6 = fo
	goto bI
e0:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 16
	op = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, uint32(bF)))
	or = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	os = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	F = oq
	bG = or
	aH = os
	c2 = ot
	goto e1
fc:
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = 0
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 4
	oO = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = F
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = c3
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 16
	fo = 0
	goto N
e2:
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox - 4
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	fl = oA
	goto e3
e4:
	m.StepsLeft = b - 1
	oC = Fn1839(m, c2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(F))) = -1073733627
	c3 = oC
	goto e5
e6:
	if bG != 0 {
		c5 = bG
		goto M
	}
	fm = 16974672
	if aH == 0 {
		c5 = fm
		goto M
	}
	c4 = fm
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		goto fc
	}
	goto e9
fa:
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(F))) = c3<<22 | -1073733627
	oI = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(F+20))) = aH
	*(*int32)(unsafe.Add(a, uint32(F+16))) = c5
	*(*int32)(unsafe.Add(a, uint32(F+12))) = aH
	*(*int32)(unsafe.Add(a, uint32(F+4))) = oI
	fo = F
	goto N
bJ:
	bJ = bI
	goto bK
bL:
	oW = m.G1
	if oW == 2 {
		goto fd
	}
	G = bJ
	bL = 16949308
	aJ = 15
	c7 = an
fe:
	o5 = m.G1
	if o5 == 2 {
		goto ff
	}
	fp = 0
fg:
	pc = m.G1
	if pc == 0 {
		goto fh
	}
	c8 = c7
fi:
	pe = m.G1
	if pe == 0 {
		goto fj
	}
	c9 = bL
fk:
	pf = m.G1
	fr = 0
	if base.B2i32(pf == fr)|base.B2i32(fp == fr) != 0 {
		goto fl
	}
fm:
	ph = m.G1
	if ph == 0 {
		goto fn
	}
	da = c9
O:
	pi = m.G1
	if pi == 0 {
		goto fo
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	pt = m.G1
	if pt == 1 {
		h = g
		i = bJ
		j = an
		k = t
		l = aI
		n = O
		o = e
		p = s
		q = 16
		goto a
	}
	ft = fs
	goto bM
fd:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 16
	o0 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(o0)))
	o1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	o2 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	o3 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	G = o1
	bL = o2
	aJ = o3
	c7 = o4
	goto fe
fp:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = 0
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 4
	pp = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = G
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = c8
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 16
	fs = 0
	goto P
ff:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	fp = pb
	goto fg
fh:
	m.StepsLeft = b - 1
	pd = Fn1839(m, c7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(G))) = -1073733627
	c8 = pd
	goto fi
fj:
	if bL != 0 {
		da = bL
		goto O
	}
	fq = 16974672
	if aJ == 0 {
		da = fq
		goto O
	}
	c9 = fq
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn2293(m, 16885303, 755, 16810532, 16920804)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		goto fp
	}
	goto fm
fn:
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(G))) = c8<<22 | -1073733627
	pj = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(G+20))) = aJ
	*(*int32)(unsafe.Add(a, uint32(G+16))) = da
	*(*int32)(unsafe.Add(a, uint32(G+12))) = aJ
	*(*int32)(unsafe.Add(a, uint32(G+4))) = pj
	fs = G
	goto P
bN:
	if O == 0 {
		goto fq
	}
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if pv&8220 != 0 {
		goto fr
	}
	fv = O
fs:
	fw = fv
ft:
	fx = fw
	goto bO
fq:
	fw = 0
	goto ft
fr:
	fu = O
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(fu+20)))
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if pw&8220 != 0 {
		fu = db
		goto fu
	}
	fv = db
	goto fs
bP:
	bO = dc
	goto bQ
bR:
	m.StepsLeft = b - 1
	pz = Fn2424(m, 1532, H, bO)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		h = g
		i = Z
		j = bO
		k = t
		l = H
		n = bN
		o = e
		p = s
		q = 17
		goto a
	}
	bP = pz
	goto bS
bT:
	pC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = pC
	goto bU
bV:
	if base.B2i32(af == 0)&base.B2i32(bP&-9 != 2) != 0 {
		aK = bP
		goto m
	}
	bQ = c + 12
	goto bW
bX:
	m.StepsLeft = b - 1
	pF = Fn2424(m, 1148, H, bQ)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		h = g
		i = Z
		j = bQ
		k = t
		l = H
		n = af
		o = e
		p = s
		q = 18
		goto a
	}
	bR = pF
	goto bY
bZ:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if pI == 0 {
		aK = bR
		goto m
	}
	goto b0
b1:
	fy = 2
	dd = 0
	pK = m.G1
	if pK == fy {
		goto fv
	}
	ag = fy
	fz = dd
	fA = dd
fw:
	pS = m.G1
	if pS == 2 {
		goto fx
	}
	df = dd
fy:
	pZ = m.G1
	if pZ == 0 {
		goto fz
	}
	dg = fz
	bS = fA
fA:
	p1 = m.G1
	if p1 == 0 {
		goto fB
	}
	bT = dg
fC:
	p3 = m.G1
	fC = 0
	if base.B2i32(p3 == fC)|base.B2i32(df == fC) != 0 {
		goto fD
	}
	dh = bT
fE:
	p6 = m.G1
	if p6 == 0 {
		goto fF
	}
	bU = ag
fG:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(df == 1) != 0 {
		goto fH
	}
fI:
	qa = m.G1
	if qa == 0 {
		goto fJ
	}
	di = bU
Q:
	qb = m.G1
	if qb == 0 {
		goto fK
	}
R:
	ql = m.G1
	if ql == 1 {
		h = g
		i = Z
		j = bR
		k = t
		l = H
		n = af
		o = e
		p = s
		q = 19
		goto a
	}
	goto b2
fv:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 12
	pO = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(de)))
	pQ = *(*int32)(unsafe.Add(a, uint32(de)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(de)+4))
	ag = pP
	fz = pR
	fA = pQ
	goto fw
S:
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = fH
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 4
	qh = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = fF
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = bS
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 12
	goto R
fx:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	df = pY
	goto fy
fz:
	p0 = m.G0
	fB = p0 - 16
	m.G0 = fB
	dg = base.B2i32(ag == 2)
	bS = fB
	goto fA
fB:
	if dg != 0 {
		di = ag
		goto Q
	}
	p2 = *(*int32)(unsafe.Add(a, _consts[35]))
	bT = p2
	goto fC
fD:
	m.StepsLeft = b - 1
	p4 = Fn4349(m, ag, bT)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		fF = ag
		fG = bT
		fH = 0
		goto S
	}
	dh = p4
	goto fE
fF:
	if dh != 0 {
		di = ag
		goto Q
	}
	p7 = *(*int32)(unsafe.Add(a, _consts[19]))
	bU = p7
	goto fG
fH:
	m.StepsLeft = b - 1
	Fn2269(m, bU, 16948734, 0)
	a = m.M
	b = m.StepsLeft
	fD = 1
	p9 = m.G1
	if p9 == fD {
		fF = bU
		fG = dh
		fH = fD
		goto S
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(fE+76))) = di
	m.G0 = bS + 16
	goto R
b3:
	fI = 0
	qn = m.G1
	if qn == 2 {
		goto fL
	}
	aa = aK
fM:
	qu = m.G1
	if qu == 2 {
		goto fN
	}
	fJ = fI
fO:
	qB = m.G1
	if qB != 0 {
		goto fP
	}
	fK = base.B2i32(aa == 0)
fQ:
	qC = m.G1
	if qC == 0 {
		goto fR
	}
fS:
	qE = m.G1
	fL = 0
	if base.B2i32(qE == fL)|base.B2i32(fJ == fL) != 0 {
		goto fT
	}
	fM = aa
fU:
	fN = fM
fV:
	qH = m.G1
	if qH == 0 {
		goto fW
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	qS = m.G1
	if qS == 1 {
		h = g
		i = Z
		j = aK
		k = t
		l = H
		n = af
		o = e
		p = s
		q = 20
		goto a
	}
	bV = fP
	goto b4
fL:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	aa = qt
	goto fM
fX:
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = 0
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	fO = 4
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + fO
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = aa
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + fO
	fP = 0
	goto T
fN:
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx - 4
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	fJ = qA
	goto fO
fP:
	fK = fI
	goto fQ
fR:
	if fK != 0 {
		goto U
	}
	if aa&3 != 0 {
		goto U
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if qD&31 == 5 {
		fN = aa
		goto fV
	}
U:
	goto fS
fT:
	m.StepsLeft = b - 1
	qF = Fn4370(m, aa, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		goto fX
	}
	fM = qF
	goto fU
fW:
	fP = fN
	goto T
b6:
	dn = 0
	qV = m.G1
	if qV == 2 {
		goto fY
	}
	P = bW
	fQ = dn
	fR = dn
fZ:
	q3 = m.G1
	if q3 == 2 {
		goto f0
	}
	dp = dn
f1:
	ra = m.G1
	if ra == 0 {
		goto f2
	}
	bX = fQ
	ao = fR
f3:
	rd = m.G1
	fU = 0
	if base.B2i32(rd == fU)|base.B2i32(dp == fU) != 0 {
		goto f4
	}
	dq = bX
f5:
	rg = m.G1
	if rg == 0 {
		goto f6
	}
f7:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(dp == 1) != 0 {
		goto f8
	}
	fW = P
f9:
	rk = m.G1
	if rk == 0 {
		goto ga
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ru = m.G1
	if ru == 1 {
		h = g
		i = dk
		j = dl
		k = t
		l = bW
		n = dm
		o = e
		p = s
		q = 21
		goto a
	}
	f0 = fZ
	goto b7
fY:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 12
	qZ = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q0 = *(*int32)(unsafe.Add(a, uint32(do)))
	q1 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	q2 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	P = q0
	fQ = q2
	fR = q1
	goto fZ
W:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = fY
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = P
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = ao
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 12
	fZ = 0
	goto V
f0:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 4
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	dp = q9
	goto f1
f2:
	rb = m.G0
	fS = rb - 16
	m.G0 = fS
	if P == 0 {
		goto X
	}
	if P&3 != 0 {
		goto X
	}
	aL = P + 4
d:
	rc = *(*int32)(unsafe.Add(a, uint32(aL)))
	bX = rc
	ao = fS
	goto f3
X:
	switch P {
	case 0:
		aL = 18650180
		goto d
	default:
	case 2:
		goto gb
	case 6:
		goto gc
	}
	if P&1 != 0 {
		goto gd
	}
	fT = 18651740
ge:
	aL = fT
	goto d
gc:
	aL = 18650176
	goto d
gb:
	aL = 18650172
	goto d
gd:
	fT = 18650108
	goto ge
f4:
	m.StepsLeft = b - 1
	re = Fn6712(m, bX)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		fX = bX
		fY = 0
		goto W
	}
	dq = re
	goto f5
f6:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq
	goto f7
f8:
	m.StepsLeft = b - 1
	ri = Fn5723(m, 16912610, ao)
	a = m.M
	b = m.StepsLeft
	fV = 1
	rj = m.G1
	if rj == fV {
		fX = dq
		fY = fV
		goto W
	}
	fW = ri
	goto f9
ga:
	m.G0 = ao + 16
	fZ = fW
	goto V
b8:
	rw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bY = rw
	goto b9
ca:
	ds = 0
	ry = m.G1
	if ry == 2 {
		goto gf
	}
	T = bY
	f1 = ds
	du = ds
gg:
	rG = m.G1
	if rG == 2 {
		goto gh
	}
	dv = ds
gi:
	rN = m.G1
	if rN == 0 {
		goto gj
	}
	dx = f1
gk:
	rQ = m.G1
	f4 = 0
	if base.B2i32(rQ == f4)|base.B2i32(dv == f4) != 0 {
		goto gl
	}
	ah = dx
gm:
	rT = m.G1
	if rT != 0 {
		goto gn
	}
	dz = base.B2i32(ah == 0)
gp:
	rU = m.G1
	if rU == 0 {
		goto gq
	}
gr:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(dv == 1) != 0 {
		goto gs
	}
	f6 = ah
gt:
	f7 = f6
gu:
	rZ = m.G1
	if rZ == 0 {
		goto gv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r9 = m.G1
	if r9 == 1 {
		h = bY
		i = Q
		j = R
		k = S
		l = ab
		n = ac
		o = e
		p = ad
		q = 22
		goto a
	}
	dC = dB
	goto cb
gf:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 12
	rC = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(rC)))
	rD = *(*int32)(unsafe.Add(a, uint32(dt)))
	rE = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	T = rD
	f1 = rF
	du = rE
	goto gg
Y:
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = ga
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 4
	r5 = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = T
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = f9
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 12
	dB = 0
	goto h
gh:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	dv = rM
	goto gi
gj:
	rO = base.B2i32(T == 0)
	if T == 0 {
		dw = rO
		goto i
	}
	f2 = T & 3
	if f2 != 0 {
		dw = f2
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(T)))
	rP = base.B2i32(f3&31 != 5)
	if f3&31 != 5 {
		dw = rP
		goto i
	}
	dB = T
	goto h
i:
	dx = dw
	goto gk
gl:
	dy = 0
	m.StepsLeft = b - 1
	rR = Fn6899(m, T, 3473, dy, dy)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		f8 = dx
		f9 = du
		ga = dy
		goto Y
	}
	ah = rR
	goto gm
gn:
	dz = du
	goto gp
gq:
	if dz != 0 {
		goto Z
	}
	if ah&3 != 0 {
		goto Z
	}
	rV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if rV&31 == 5 {
		f7 = ah
		goto gu
	}
Z:
	goto gr
gs:
	m.StepsLeft = b - 1
	rX = Fn4346(m, T)
	a = m.M
	b = m.StepsLeft
	f5 = 1
	rY = m.G1
	if rY == f5 {
		f8 = ah
		f9 = dz
		ga = f5
		goto Y
	}
	f6 = rX
	goto gt
gv:
	dB = f7
	goto h
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dC
	bZ = c + 16
	goto cd
ce:
	sc = m.G1
	if sc == 2 {
		goto gw
	}
	b0 = 4
	dE = bZ
	dF = e
gx:
	sk = m.G1
	sl = m.G1
	if sl == 2 {
		goto gy
	}
	gb = 0
gz:
	if base.B2i32(sk == 0)|base.B2i32(gb == 0) != 0 {
		goto gA
	}
	gd = b0
gB:
	su = m.G1
	if su == 0 {
		goto gC
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	sE = m.G1
	if sE == 1 {
		h = bZ
		i = Q
		j = R
		k = S
		l = ab
		n = ac
		o = e
		p = ad
		q = 23
		goto a
	}
	gf = ge
	goto cf
gw:
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf - 12
	sg = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(sg)))
	sh = *(*int32)(unsafe.Add(a, uint32(dD)))
	si = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	b0 = sh
	dE = si
	dF = sj
	goto gx
gD:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = gc
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 4
	sA = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = b0
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = dF
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 12
	ge = 0
	goto aa
gy:
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so - 4
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	gb = sr
	goto gz
gA:
	gc = 0
	m.StepsLeft = b - 1
	ss = Fn5709(m, b0, dE, dF, gc)
	a = m.M
	b = m.StepsLeft
	st = m.G1
	if st == 1 {
		goto gD
	}
	gd = ss
	goto gB
gC:
	ge = gd
	goto aa
ch:
	m.G0 = c + 112
	m.StepsLeft = b
	return dH
ci:
	m.StepsLeft = b - 1
	Fn2296(m, aM, 16842975)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		h = aM
		i = b1
		j = b2
		k = b3
		l = b4
		n = b5
		o = b6
		p = b7
		q = 24
		goto a
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, fM, fN, fO, fP, fQ, b8, fR, fS, fT, dq, n, aS, fU, fV, fW int32
	var fX, fY, fZ, f0, d, f1, f2, aT, c, dr, f3, f4, f5, S, f6, ds int32
	var f7, dt, f8, f9, b9, ga, T, gb, ca, gc, gd, ge, gf, gg, U, gh int32
	var gi, gj, gk, gl, aU, cb, cc, cd, ce, gm, gn, gp, gq, gr, gs, gt int32
	var gu, du, dv, gv, gw, dw, gx, gy, gz, gA, gB, gC, gD, V, gE, gF int32
	var gG, dx, dy, gH, cf, gI, aV, gJ, cg, gK, gL, gM, gN, gO, dz, gP int32
	var gQ, aW, dA, gR, gS, gT, gU, gV, gW, gX, dB, gY, dC, t, dD, gZ int32
	var g0, g1, dE, g2, g3, ch, g4, dF, g5, g6, g7, g8, g9, ha, hb, dG int32
	var hc, hd, he, dH, hf, dI, hg, hh, hi, dJ, dK, aX, g, hj, aY, hk int32
	var hl, hm, hn, ho, aZ, hp, hq, hr, hs, e, dL, dM, W, ht, hu, hv int32
	var hw, hx, hy, hz, D, hA, hB, dN, dO, a0, ci, hC, dP, cj, hD, dQ int32
	var hE, hF, q, hG, a1, hH, a2, dR, dS, X, ck, hI, hJ, dT, hK, Y int32
	var hL, hM, hN, a3, a4, hO, hP, hQ, dU, u, E, F, G, hR, hS, hT int32
	var a5, hU, hV, hW, dV, hX, Z, aa, ab, ac, ad, hY, hZ, h0, h1, h2 int32
	var h3, a6, h4, h5, h6, dW, h7, cl, h8, dX, cm, h9, dY, ia, ib, ae int32
	var ic, dZ, id, ie, ig, cn, ih, a7, ii, co, ij, ik, il, im, in, af int32
	var io, ip, iq, ir, is, a8, cp, cq, cr, cs, it, iu, iv, iw, ix, iy int32
	var iz, iA, d0, d1, iB, iC, d2, iD, iE, iF, iG, iH, iI, iJ, ag, iK int32
	var iL, iM, d3, iN, ct, iO, a9, iP, cu, iQ, iR, iS, iT, iU, d4, iV int32
	var iW, ba, d5, iX, iY, iZ, i0, i1, i2, i3, d6, i4, d7, v, d8, i5 int32
	var i6, i7, d9, i8, i9, cv, ja, ea, jb, jc, jd, je, jf, jg, jh, eb int32
	var ji, jj, jk, ec, jl, ed, jm, jn, ee, cw, bb, jo, bc, jp, jq, jr int32
	var js, jt, bd, ju, jv, jw, jx, f, ef, eg, ah, jy, jz, jA, jB, jC int32
	var jD, jE, H, jF, jG, eh, ei, be, cx, jH, ej, cy, jI, ek, jJ, jK int32
	var r, jL, bf, jM, bg, el, em, ai, cz, jN, jO, en, jP, aj, jQ, jR int32
	var jS, bh, bi, jT, jU, jV, eo, w, I, J, K, jW, jX, jY, bj, jZ int32
	var j0, j1, ep, j2, ak, al, am, an, ao, j3, j4, j5, j6, j7, j8, bk int32
	var j9, ka, kb, eq, kc, bl, kd, er, bm, ke, bn, kf, kg, kh, ki, kj int32
	var cA, kk, kl, km, ap, es, et, kn, ko, kp, kq, kr, ks, kt, aq, ku int32
	var kv, eu, ev, x, ew, ar, kw, kx, ky, ex, kz, kA, cB, kB, bo, kC int32
	var as, kD, kE, ey, kF, bp, kG, ez, kH, bq, kI, kJ, kK, cC, kL, cD int32
	var kM, kN, kO, br, bs, bt, kP, kQ, kR, kS, kT, kU, cE, kV, kW, kX int32
	var eA, kY, at, kZ, bu, k0, bv, k1, k2, k3, k4, k5, cF, k6, k7, k8 int32
	var au, eB, eC, k9, la, lb, lc, ld, le, lf, av, lg, lh, eD, eE, y int32
	var eF, aw, li, lj, lk, eG, ll, lm, cG, ln, bw, lo, ax, lp, lq, eH int32
	var lr, bx, ls, eI, lt, by, lu, lv, lw, cH, lx, cI, ly, lz, lA, bz int32
	var bA, bB, lB, lC, lD, lE, lF, lG, cJ, lH, lI, lJ, eJ, lK, bC, lL int32
	var lM, lN, lO, lP, lQ, z, lR, lS, lT, lU, lV, lW, lX, ay, az, s int32
	var eK, aA, bD, bE, lY, lZ, l3, l4, l5, l6, l7, L, l8, l9, eL, N int32
	var ma, mb, eM, eN, mc, md, me, mf, mg, aB, mh, mi, mj, mk, ml, bF int32
	var bG, bH, cK, eO, mm, mn, mo, mp, mq, mr, ms, cL, mt, mu, cM, bI int32
	var bJ, mv, bK, mw, eP, eQ, mx, my, cN, mz, cO, mA, mB, eR, mC, eS int32
	var eT, mD, eU, eV, mE, mF, mG, mH, mI, mJ, aC, mK, mL, mM, eW, mN int32
	var O, mO, mP, mQ, mR, bL, bM, bN, aD, mS, eX, mT, mU, mV, mW, mX int32
	var aE, mY, mZ, m0, m1, m2, bO, bP, bQ, cP, eY, m3, m4, m5, m6, m7 int32
	var m8, m9, cQ, na, nb, cR, bR, bS, nc, bT, nd, eZ, e0, ne, nf, cS int32
	var ng, cT, nh, ni, e1, nj, e2, e3, nk, e4, e5, nl, nm, nn, no, np int32
	var nq, aF, nr, ns, nt, e6, e7, nu, cU, nv, bU, e8, cV, cW, bV, nw int32
	var bW, nx, e9, ny, nz, aG, nA, nB, nC, bX, cX, cY, nD, fa, nE, nF int32
	var fb, P, cZ, c0, c1, fc, nG, nH, c2, nI, nJ, nK, nL, nM, nN, aH int32
	var nO, nP, nQ, nR, nS, c3, c4, c5, c6, c7, fd, nT, bY, nU, nV, nW int32
	var nX, nY, nZ, n0, n1, fe, n2, n3, n4, n5, n6, A, n7, n8, n9, oa int32
	var ob, oc, od, bZ, ff, fg, o, p, c8, c9, oe, of, og, oh, oi, oj int32
	var ok, fh, ol, om, b0, on, b1, oo, fi, b2, op, da, Q, fj, fk, fl int32
	var fm, db, fn, fo, fp, dc, fq, fr, oq, aI, fs, or, b3, os, b4, ot int32
	var ft, b5, ou, dd, R, fu, fv, fw, fx, de, fy, fz, fA, df, fB, fC int32
	var ov, aJ, fD, dg, dh, ow, fE, ox, oy, fF, oz, oA, oB, oC, oD, oE int32
	var oF, B, oG, oH, oI, fG, oJ, di, oK, fH, oL, oM, oN, oO, oP, oQ int32
	var aK, oR, oS, oT, dj, oU, dk, oV, b6, oW, fI, fJ, oX, aL, aM, aN int32
	var aO, aP, aQ, aR, oY, oZ, o0, o1, o2, o3, C, o4, o5, o6, fK, o7 int32
	var dl, o8, dm, o9, pa, pb, pc, b7, dn, do, pd, pe, pf, fL, pg, h int32
	var i, j, k, ph, pi, pj, pk, pl, pm, dp, pn, po, pp int32
	l = 0
	fM = m.G1
	if fM == 2 {
		goto I
	}
	dq = l0
	n = l1
	aS = l2
J:
	fU = m.G1
	if fU == 2 {
		goto K
	}
	d = l
L:
	f1 = m.G1
	if f1 == 0 {
		goto M
	}
	c = dq
	dr = l
N:
	f3 = m.G1
	if f3 == 0 {
		goto O
	}
	S = aS
P:
	f6 = m.G1
	if S != 0 {
		goto Q
	}
	ds = 1
R:
	if ds != 0 {
		goto S
	}
	T = S
T:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
	cf = n
V:
	gI = m.G1
	if gI == 0 {
		goto W
	}
	aV = cf
X:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 2) != 0 {
		goto Y
	}
	dI = aV
Z:
	hg = m.G1
	if hg == 0 {
		goto aa
	}
	dJ = dI
	dK = T
ab:
	aX = dJ
	g = dK
ac:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(d == 3) != 0 {
		goto ad
	}
	cl = aX
ae:
	h8 = m.G1
	if h8 == 0 {
		goto af
	}
	cm = cl
ag:
	h9 = m.G1
	if h9 == 0 {
		goto ah
	}
	ae = cm
ai:
	ic = m.G1
	if ae != 0 {
		goto aj
	}
	dZ = 1
ak:
	if dZ != 0 {
		goto al
	}
	a7 = ae
am:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(d == 5) != 0 {
		goto an
	}
	ct = a7
ao:
	iO = m.G1
	if iO == 0 {
		goto ap
	}
	a9 = ct
aq:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(d == 6) != 0 {
		goto ar
	}
	ed = a9
as:
	jm = m.G1
	if jm == 0 {
		goto at
	}
	ee = g
au:
	cw = ed
	bb = ee
av:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
	bl = bb
ax:
	kd = m.G1
	if kd == 0 {
		goto ay
	}
	bm = cw
az:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	at = bm
aB:
	kZ = m.G1
	if kZ != 0 {
		goto aC
	}
	bu = c + 4
aD:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	bC = bu
aF:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	dl = at
aH:
	o8 = m.G1
	if o8 != 0 {
		goto aI
	}
	dm = base.B2i32(0 <= dl)
aJ:
	o9 = m.G1
	if o9 == 0 {
		goto aK
	}
	b7 = c
	dn = dm
	do = bC
aL:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(d == 11) != 0 {
		goto aM
	}
aN:
	pf = m.G1
	if pf == 0 {
		goto aO
	}
	fL = b7
aP:
	pg = m.G1
	if pg == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(b8)))
	fS = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	dq = fR
	n = fS
	aS = fT
	goto J
a:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = k
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = h
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = j
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 12
	m.StepsLeft = b
	return 0
K:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	d = f0
	goto L
M:
	f2 = m.G0
	aT = f2 - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = n
	c = aT
	dr = base.B2i32(n == 0)
	goto N
O:
	if dr != 0 {
		goto o
	}
	if n&3 != 0 {
		goto o
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if f4&31 == 5 {
		aX = n
		g = aS
		goto ac
	}
o:
	f5 = *(*int32)(unsafe.Add(a, _consts[36]))
	S = f5
	goto P
Q:
	ds = f6
	goto R
S:
	f7 = m.G1
	dt = 0
	if base.B2i32(f7 == dt)|base.B2i32(d == dt) != 0 {
		goto aR
	}
	b9 = S
aS:
	ga = m.G1
	if ga == 0 {
		goto aT
	}
aU:
	T = b9
	goto T
aR:
	m.StepsLeft = b - 1
	f8 = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		h = c
		i = n
		j = S
		k = 0
		goto a
	}
	b9 = f8
	goto aS
aT:
	*(*int32)(unsafe.Add(a, _consts[36])) = b9
	goto aU
U:
	ca = 0
	gc = m.G1
	if gc == 2 {
		goto aV
	}
	aU = n
	cb = T
	cc = ca
	cd = ca
	ce = n
aW:
	gm = m.G1
	gn = m.G1
	if gn == 2 {
		goto aX
	}
	du = ca
aY:
	if base.B2i32(gm == 0)|base.B2i32(du == 0) != 0 {
		goto aZ
	}
	dw = aU
a0:
	gx = m.G1
	if gx == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dy = 1
	gH = m.G1
	if gH == dy {
		h = c
		i = n
		j = T
		k = dy
		goto a
	}
	cf = dx
	goto V
aV:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 20
	gg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(U)))
	gi = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aU = gh
	cb = gi
	cc = gj
	cd = gk
	ce = gl
	goto aW
a2:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = dv
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aU
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = ce
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 20
	dx = 0
	goto p
aX:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	du = gu
	goto aY
aZ:
	dv = 0
	m.StepsLeft = b - 1
	gv = Fn6911(m, aU, cb, cc, cd, ce, dv)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto a2
	}
	dw = gv
	goto a0
a1:
	dx = dw
	goto p
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf
	aV = c + 12
	goto X
Y:
	cg = 0
	gK = m.G1
	if gK == 2 {
		goto a3
	}
	aW = aV
	dA = cg
a4:
	gR = m.G1
	if gR == 2 {
		goto a5
	}
	dB = cg
a6:
	gY = m.G1
	if gY == 0 {
		goto a7
	}
	t = dA
	dD = cg
a8:
	gZ = m.G1
	if gZ == 0 {
		goto a9
	}
ba:
	g1 = m.G1
	dE = 0
	if base.B2i32(g1 == dE)|base.B2i32(dB == dE) != 0 {
		goto bb
	}
	ch = t
bc:
	g4 = m.G1
	if g4 == 0 {
		goto bd
	}
be:
	dF = ch
bf:
	g5 = m.G1
	if g5 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hf = m.G1
	if hf == 1 {
		h = c
		i = aV
		j = T
		k = 2
		goto a
	}
	dI = dH
	goto Z
a3:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 8
	gO = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dz)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	aW = gP
	dA = gQ
	goto a4
bh:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aW
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = t
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	dH = 0
	goto q
a5:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	dB = gX
	goto a6
a7:
	dC = *(*int32)(unsafe.Add(a, uint32(aW)))
	t = dC
	dD = base.B2i32(dC == 0)
	goto a8
a9:
	if dD != 0 {
		goto r
	}
	if t&3 != 0 {
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if g0&31 == 5 {
		dF = t
		goto bf
	}
r:
	goto ba
bb:
	m.StepsLeft = b - 1
	g2 = Fn4368(m, t, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto bh
	}
	ch = g2
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ch
	goto be
bg:
	dH = dF
	goto q
aa:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dJ = hi
	dK = hh
	goto ab
ad:
	aY = 0
	hk = m.G1
	if hk == 2 {
		goto bi
	}
	e = aX
	dL = aY
	dM = aY
	W = aY
bj:
	ht = m.G1
	if ht == 2 {
		goto bk
	}
	D = aY
bl:
	hA = m.G1
	if hA == 0 {
		goto bm
	}
	a0 = dL
	ci = dM
bn:
	hC = m.G1
	if a0 != 0 {
		goto bo
	}
	dP = 1
bp:
	cj = 0
	hD = m.G1
	if base.B2i32(hD == cj)|base.B2i32(D == cj) != 0 {
		goto bq
	}
	dQ = cj
br:
	if dQ != 0 {
		goto bs
	}
	q = ci
bt:
	hG = m.G1
	if hG != 0 {
		goto bu
	}
	a1 = base.B2i32(q&-3 == 0)
bv:
	hH = m.G1
	if hH == 0 {
		goto bw
	}
	X = a1
	ck = W
bx:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(D == 1) != 0 {
		goto by
	}
	Y = ck
bz:
	hL = m.G1
	if hL == 0 {
		goto bA
	}
	a3 = X
	a4 = q
bB:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(D == 2) != 0 {
		goto bC
	}
	dU = e
bD:
	u = dU
	E = a3
	F = a4
	G = Y
e:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(D == 3) != 0 {
		goto bE
	}
	a5 = u
bF:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(D == 4) != 0 {
		goto bG
	}
	dV = a5
bH:
	hX = m.G1
	if hX == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h7 = m.G1
	if h7 == 1 {
		h = c
		i = aX
		j = g
		k = 3
		goto a
	}
	cl = dW
	goto ae
bi:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 16
	ho = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hq = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	e = hp
	dL = hq
	dM = hs
	W = hr
	goto bj
b:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ad
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ac
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	dW = 0
	goto s
bk:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	D = hz
	goto bl
bm:
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	dN = 127
	dO = int32(uint32(hB)>>22) & dN
	a0 = base.B2i32(dO != dN)
	ci = dO
	goto bn
bo:
	dP = hC
	goto bp
bq:
	dQ = dP
	goto br
bs:
	m.StepsLeft = b - 1
	hE = Fn1843(m, e)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		Z = e
		aa = a0
		ab = ci
		ac = W
		ad = 0
		goto b
	}
	q = hE
	goto bt
bu:
	a1 = a0
	goto bv
bw:
	if a1 != 0 {
		u = e
		E = a1
		F = q
		G = W
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a2 == q {
		u = e
		E = a2
		F = q
		G = W
		goto e
	}
	m.StepsLeft = b - 1
	dR = Fn1896(m)
	a = m.M
	b = m.StepsLeft
	dS = base.B2i32(dR == 0)
	if dR == 0 {
		u = e
		E = a2
		F = q
		G = dS
		goto e
	}
	X = a2
	ck = dS
	goto bx
by:
	m.StepsLeft = b - 1
	hJ = Fn5816(m, e)
	a = m.M
	b = m.StepsLeft
	dT = 1
	hK = m.G1
	if hK == dT {
		Z = e
		aa = X
		ab = q
		ac = ck
		ad = dT
		goto b
	}
	Y = hJ
	goto bz
bA:
	if Y != 0 {
		u = e
		E = X
		F = q
		G = Y
		goto e
	}
	m.StepsLeft = b - 1
	hM = Fn1850(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hN = Fn1850(m, X)
	a = m.M
	b = m.StepsLeft
	a3 = hN
	a4 = hM
	goto bB
bC:
	m.StepsLeft = b - 1
	hP = Fn5840(m, e, a4, a3)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		Z = e
		aa = a3
		ab = a4
		ac = Y
		ad = 2
		goto b
	}
	dU = hP
	goto bD
bE:
	m.StepsLeft = b - 1
	hS = Fn2560(m, u)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		Z = u
		aa = E
		ab = F
		ac = G
		ad = 3
		goto b
	}
	a5 = hS
	goto bF
bG:
	m.StepsLeft = b - 1
	hV = Fn5846(m, a5)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		Z = a5
		aa = E
		ab = F
		ac = G
		ad = 4
		goto b
	}
	dV = hV
	goto bH
bI:
	dW = dV
	goto s
af:
	dX = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(dX))) = cl
	cm = base.B2i32(g == 0)
	goto ag
ah:
	if cm != 0 {
		goto t
	}
	if g&3 != 0 {
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	ia = base.B2i32(dY&31 == 5)
	if dY&31 == 5 {
		cw = ia
		bb = g
		goto av
	}
t:
	ib = *(*int32)(unsafe.Add(a, _consts[36]))
	ae = ib
	goto ai
aj:
	dZ = ic
	goto ak
al:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(d == 4) != 0 {
		goto bJ
	}
	cn = ae
bK:
	ih = m.G1
	if ih == 0 {
		goto bL
	}
bM:
	a7 = cn
	goto am
bJ:
	m.StepsLeft = b - 1
	ie = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		h = c
		i = ae
		j = g
		k = 4
		goto a
	}
	cn = ie
	goto bK
bL:
	*(*int32)(unsafe.Add(a, _consts[36])) = cn
	goto bM
an:
	co = 0
	ij = m.G1
	if ij == 2 {
		goto bN
	}
	a8 = g
	cp = a7
	cq = co
	cr = co
	cs = g
bO:
	it = m.G1
	iu = m.G1
	if iu == 2 {
		goto bP
	}
	d0 = co
bQ:
	if base.B2i32(it == 0)|base.B2i32(d0 == 0) != 0 {
		goto bR
	}
	d2 = a8
bS:
	iD = m.G1
	if iD == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iN = m.G1
	if iN == 1 {
		h = c
		i = a7
		j = g
		k = 5
		goto a
	}
	ct = d3
	goto ao
bN:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 20
	in = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	ip = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(af)+12))
	is = *(*int32)(unsafe.Add(a, uint32(af)+16))
	a8 = io
	cp = ip
	cq = iq
	cr = ir
	cs = is
	goto bO
bU:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = d1
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cs
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 20
	d3 = 0
	goto u
bP:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	d0 = iA
	goto bQ
bR:
	d1 = 0
	m.StepsLeft = b - 1
	iB = Fn6911(m, a8, cp, cq, cr, cs, d1)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto bU
	}
	d2 = iB
	goto bS
bT:
	d3 = d2
	goto u
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	a9 = c + 12
	goto aq
ar:
	cu = 0
	iQ = m.G1
	if iQ == 2 {
		goto bV
	}
	ba = a9
	d5 = cu
bW:
	iX = m.G1
	if iX == 2 {
		goto bX
	}
	d6 = cu
bY:
	i4 = m.G1
	if i4 == 0 {
		goto bZ
	}
	v = d5
	d8 = cu
b0:
	i5 = m.G1
	if i5 == 0 {
		goto b1
	}
b2:
	i7 = m.G1
	d9 = 0
	if base.B2i32(i7 == d9)|base.B2i32(d6 == d9) != 0 {
		goto b3
	}
	cv = v
b4:
	ja = m.G1
	if ja == 0 {
		goto b5
	}
b6:
	ea = cv
b7:
	jb = m.G1
	if jb == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jl = m.G1
	if jl == 1 {
		h = c
		i = a9
		j = g
		k = 6
		goto a
	}
	ed = ec
	goto as
bV:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 8
	iU = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(d4)))
	iW = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	ba = iV
	d5 = iW
	goto bW
b9:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ba
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = v
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 8
	ec = 0
	goto v
bX:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	d6 = i3
	goto bY
bZ:
	d7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	v = d7
	d8 = base.B2i32(d7 == 0)
	goto b0
b1:
	if d8 != 0 {
		goto w
	}
	if v&3 != 0 {
		goto w
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if i6&31 == 5 {
		ea = v
		goto b7
	}
w:
	goto b2
b3:
	m.StepsLeft = b - 1
	i8 = Fn4368(m, v, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto b9
	}
	cv = i8
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cv
	goto b6
b8:
	ec = ea
	goto v
at:
	jn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ee = jn
	goto au
aw:
	bc = 0
	jp = m.G1
	if jp == 2 {
		goto ca
	}
	f = bb
	ef = bc
	eg = bc
	ah = bc
cb:
	jy = m.G1
	if jy == 2 {
		goto cc
	}
	H = bc
cd:
	jF = m.G1
	if jF == 0 {
		goto ce
	}
	be = ef
	cx = eg
cf:
	jH = m.G1
	if be != 0 {
		goto cg
	}
	ej = 1
ch:
	cy = 0
	jI = m.G1
	if base.B2i32(jI == cy)|base.B2i32(H == cy) != 0 {
		goto ci
	}
	ek = cy
cj:
	if ek != 0 {
		goto ck
	}
	r = cx
cl:
	jL = m.G1
	if jL != 0 {
		goto cm
	}
	bf = base.B2i32(r&-3 == 0)
cn:
	jM = m.G1
	if jM == 0 {
		goto co
	}
	ai = bf
	cz = ah
cp:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(H == 1) != 0 {
		goto cq
	}
	aj = cz
cr:
	jQ = m.G1
	if jQ == 0 {
		goto cs
	}
	bh = ai
	bi = r
ct:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(H == 2) != 0 {
		goto cu
	}
	eo = f
cv:
	w = eo
	I = bh
	J = bi
	K = aj
f:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(H == 3) != 0 {
		goto cw
	}
	bj = w
cx:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(H == 4) != 0 {
		goto cy
	}
	ep = bj
cz:
	j2 = m.G1
	if j2 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kc = m.G1
	if kc == 1 {
		h = c
		i = cw
		j = bb
		k = 7
		goto a
	}
	bl = eq
	goto ax
ca:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 16
	jt = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(bd)))
	jv = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	f = ju
	ef = jv
	eg = jx
	ah = jw
	goto cb
c:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = ao
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ak
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = an
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 16
	eq = 0
	goto x
cc:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	H = jE
	goto cd
ce:
	jG = *(*int32)(unsafe.Add(a, uint32(f)))
	eh = 127
	ei = int32(uint32(jG)>>22) & eh
	be = base.B2i32(ei != eh)
	cx = ei
	goto cf
cg:
	ej = jH
	goto ch
ci:
	ek = ej
	goto cj
ck:
	m.StepsLeft = b - 1
	jJ = Fn1843(m, f)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		ak = f
		al = be
		am = cx
		an = ah
		ao = 0
		goto c
	}
	r = jJ
	goto cl
cm:
	bf = be
	goto cn
co:
	if bf != 0 {
		w = f
		I = bf
		J = r
		K = ah
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, _consts[37]))
	if bg == r {
		w = f
		I = bg
		J = r
		K = ah
		goto f
	}
	m.StepsLeft = b - 1
	el = Fn1896(m)
	a = m.M
	b = m.StepsLeft
	em = base.B2i32(el == 0)
	if el == 0 {
		w = f
		I = bg
		J = r
		K = em
		goto f
	}
	ai = bg
	cz = em
	goto cp
cq:
	m.StepsLeft = b - 1
	jO = Fn5816(m, f)
	a = m.M
	b = m.StepsLeft
	en = 1
	jP = m.G1
	if jP == en {
		ak = f
		al = ai
		am = r
		an = cz
		ao = en
		goto c
	}
	aj = jO
	goto cr
cs:
	if aj != 0 {
		w = f
		I = ai
		J = r
		K = aj
		goto f
	}
	m.StepsLeft = b - 1
	jR = Fn1850(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jS = Fn1850(m, ai)
	a = m.M
	b = m.StepsLeft
	bh = jS
	bi = jR
	goto ct
cu:
	m.StepsLeft = b - 1
	jU = Fn5840(m, f, bi, bh)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		ak = f
		al = bh
		am = bi
		an = aj
		ao = 2
		goto c
	}
	eo = jU
	goto cv
cw:
	m.StepsLeft = b - 1
	jX = Fn2560(m, w)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		ak = w
		al = I
		am = J
		an = K
		ao = 3
		goto c
	}
	bj = jX
	goto cx
cy:
	m.StepsLeft = b - 1
	j0 = Fn5846(m, bj)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		ak = bj
		al = I
		am = J
		an = K
		ao = 4
		goto c
	}
	ep = j0
	goto cz
cA:
	eq = ep
	goto x
ay:
	er = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = er
	*(*int32)(unsafe.Add(a, uint32(er))) = bl
	bm = c + 8
	goto az
aA:
	bn = 0
	kf = m.G1
	if kf == 2 {
		goto cB
	}
	ap = bm
	es = bn
	et = bn
cC:
	kn = m.G1
	if kn == 2 {
		goto cD
	}
	aq = bn
cE:
	ku = m.G1
	if ku == 0 {
		goto cF
	}
	x = es
	ew = bn
	ar = et
cG:
	kw = m.G1
	if kw == 0 {
		goto cH
	}
cI:
	ky = m.G1
	ex = 0
	if base.B2i32(ky == ex)|base.B2i32(aq == ex) != 0 {
		goto cJ
	}
	cB = x
cK:
	kB = m.G1
	if kB == 0 {
		goto cL
	}
cM:
	bo = cB
cN:
	kC = m.G1
	if kC != 0 {
		goto cO
	}
	as = ar + 12
cP:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(aq == 1) != 0 {
		goto cQ
	}
	bp = bo
cR:
	kG = m.G1
	if kG == 0 {
		goto cS
	}
	bq = bp
cT:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(aq == 2) != 0 {
		goto cU
	}
cV:
	kK = m.G1
	if kK == 0 {
		goto cW
	}
	cC = bq
cX:
	kL = m.G1
	if kL == 0 {
		goto cY
	}
	cD = cC
cZ:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(aq == 3) != 0 {
		goto c0
	}
c1:
	kO = m.G1
	if kO == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kY = m.G1
	if kY == 1 {
		h = c
		i = bm
		j = bl
		k = 8
		goto a
	}
	at = eA
	goto aB
cB:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 12
	kj = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(cA)))
	kl = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	km = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ap = kk
	es = kl
	et = km
	goto cC
g:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = bt
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = br
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = ar
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 12
	eA = 0
	goto y
cD:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	aq = kt
	goto cE
cF:
	kv = m.G0
	eu = kv - 16
	m.G0 = eu
	ev = *(*int32)(unsafe.Add(a, uint32(ap)))
	x = ev
	ew = base.B2i32(ev == 0)
	ar = eu
	goto cG
cH:
	if ew != 0 {
		goto z
	}
	if x&3 != 0 {
		goto z
	}
	kx = *(*int32)(unsafe.Add(a, uint32(x)))
	if kx&31 == 5 {
		bo = x
		goto cN
	}
z:
	goto cI
cJ:
	m.StepsLeft = b - 1
	kz = Fn4368(m, x, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		br = ap
		bs = x
		bt = 0
		goto g
	}
	cB = kz
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(ap))) = cB
	goto cM
cO:
	as = ap
	goto cP
cQ:
	m.StepsLeft = b - 1
	kE = Fn5888(m, bo, as)
	a = m.M
	b = m.StepsLeft
	ey = 1
	kF = m.G1
	if kF == ey {
		br = as
		bs = bo
		bt = ey
		goto g
	}
	bp = kE
	goto cR
cS:
	if bp != 0 {
		cC = bp
		goto cX
	}
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	kH = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if kH != 0 {
		cD = ez
		goto cZ
	}
	bq = ez
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn2269(m, bq, 16851166, 0)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		br = as
		bs = bq
		bt = 2
		goto g
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.G0 = ar + 16
	eA = cC
	goto y
c0:
	m.StepsLeft = b - 1
	Fn2269(m, cD, 16820888, 0)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		br = as
		bs = cD
		bt = 3
		goto g
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bu = bl
	goto aD
aE:
	bv = 0
	k1 = m.G1
	if k1 == 2 {
		goto c3
	}
	au = bu
	eB = bv
	eC = bv
c4:
	k9 = m.G1
	if k9 == 2 {
		goto c5
	}
	av = bv
c6:
	lg = m.G1
	if lg == 0 {
		goto c7
	}
	y = eB
	eF = bv
	aw = eC
c8:
	li = m.G1
	if li == 0 {
		goto c9
	}
da:
	lk = m.G1
	eG = 0
	if base.B2i32(lk == eG)|base.B2i32(av == eG) != 0 {
		goto db
	}
	cG = y
dc:
	ln = m.G1
	if ln == 0 {
		goto dd
	}
de:
	bw = cG
df:
	lo = m.G1
	if lo != 0 {
		goto dg
	}
	ax = aw + 12
dh:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(av == 1) != 0 {
		goto di
	}
	bx = bw
dj:
	ls = m.G1
	if ls == 0 {
		goto dk
	}
	by = bx
dl:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(av == 2) != 0 {
		goto dm
	}
dn:
	lw = m.G1
	if lw == 0 {
		goto do
	}
	cH = by
dp:
	lx = m.G1
	if lx == 0 {
		goto dq
	}
	cI = cH
dr:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(av == 3) != 0 {
		goto ds
	}
dt:
	lA = m.G1
	if lA == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lK = m.G1
	if lK == 1 {
		h = c
		i = at
		j = bu
		k = 9
		goto a
	}
	bC = eJ
	goto aF
c3:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 12
	k5 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	k7 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	au = k6
	eB = k7
	eC = k8
	goto c4
h:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = bB
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bz
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = aw
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 12
	eJ = 0
	goto A
c5:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	av = lf
	goto c6
c7:
	lh = m.G0
	eD = lh - 16
	m.G0 = eD
	eE = *(*int32)(unsafe.Add(a, uint32(au)))
	y = eE
	eF = base.B2i32(eE == 0)
	aw = eD
	goto c8
c9:
	if eF != 0 {
		goto B
	}
	if y&3 != 0 {
		goto B
	}
	lj = *(*int32)(unsafe.Add(a, uint32(y)))
	if lj&31 == 5 {
		bw = y
		goto df
	}
B:
	goto da
db:
	m.StepsLeft = b - 1
	ll = Fn4368(m, y, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		bz = au
		bA = y
		bB = 0
		goto h
	}
	cG = ll
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(au))) = cG
	goto de
dg:
	ax = au
	goto dh
di:
	m.StepsLeft = b - 1
	lq = Fn5888(m, bw, ax)
	a = m.M
	b = m.StepsLeft
	eH = 1
	lr = m.G1
	if lr == eH {
		bz = ax
		bA = bw
		bB = eH
		goto h
	}
	bx = lq
	goto dj
dk:
	if bx != 0 {
		cH = bx
		goto dp
	}
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	lt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if lt != 0 {
		cI = eI
		goto dr
	}
	by = eI
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn2269(m, by, 16851166, 0)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		bz = ax
		bA = by
		bB = 2
		goto h
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	m.G0 = aw + 16
	eJ = cH
	goto A
ds:
	m.StepsLeft = b - 1
	Fn2269(m, cI, 16820888, 0)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		bz = ax
		bA = cI
		bB = 3
		goto h
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	lM = m.G1
	if lM == 2 {
		goto dv
	}
	ay = at
	az = l
	s = bC
	eK = l
	aA = l
	bD = l
	bE = l
dw:
	lY = m.G1
	if lY == 2 {
		goto dx
	}
	L = l
dy:
	l8 = m.G1
	if l8 == 0 {
		goto dz
	}
	N = eK
dA:
	ma = m.G1
	if ma != 0 {
		goto dB
	}
	bU = ay
	e8 = az
	cV = aA
	cW = bD
	bV = bE
dC:
	nw = m.G1
	if nw != 0 {
		goto dD
	}
	bW = N + 8
dE:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(L == 2) != 0 {
		goto dF
	}
	aG = bW
dG:
	nA = m.G1
	if nA == 0 {
		goto dH
	}
	bX = bU
	cX = cV
	cY = cW
dI:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(L == 3) != 0 {
		goto dJ
	}
	fb = bX
dK:
	P = fb
	cZ = aG
	c0 = cX
	c1 = cY
	fc = bV
dL:
	nG = m.G1
	if nG == 0 {
		goto dM
	}
	c2 = s
dN:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(L == 4) != 0 {
		goto dO
	}
	dk = P
dP:
	oV = m.G1
	if oV == 0 {
		fJ = dk
		goto dQ
	}
	b6 = dk
m:
	oW = m.G1
	if oW == 0 {
		goto dR
	}
	fI = b6
dS:
	fJ = fI
dQ:
	oX = m.G1
	if oX == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	o7 = m.G1
	if o7 == 1 {
		h = c
		i = at
		j = bC
		k = 10
		goto a
	}
	dl = fK
	goto aH
dv:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 28
	lQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = *(*int32)(unsafe.Add(a, uint32(z)))
	lS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	lT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	lU = *(*int32)(unsafe.Add(a, uint32(z)+20))
	lV = *(*int32)(unsafe.Add(a, uint32(z)+24))
	lW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ay = lR
	az = lX
	s = lW
	eK = lS
	aA = lT
	bD = lU
	bE = lV
	goto dw
d:
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = aR
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 4
	o3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = aQ
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 28
	fK = 0
	goto C
dx:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	L = l7
	goto dy
dz:
	l9 = m.G0
	eL = l9 - 16
	m.G0 = eL
	N = eL
	goto dA
dB:
	mb = m.G1
	eM = 0
	if base.B2i32(mb == eM)|base.B2i32(L == eM) != 0 {
		goto dU
	}
	O = az
dV:
	mO = m.G1
	if mO == 0 {
		goto dW
	}
	bL = ay
	bM = aA
	bN = bD
	aD = bE
dX:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(L == 1) != 0 {
		goto dY
	}
	cU = bL
dZ:
	nv = m.G1
	if nv == 0 {
		P = cU
		cZ = O
		c0 = bM
		c1 = bN
		fc = aD
		goto dL
	}
	bU = cU
	e8 = O
	cV = bM
	cW = bN
	bV = aD
	goto dC
dU:
	eN = 0
	mc = m.G1
	if mc == 2 {
		goto d0
	}
	bF = ay
	bG = az
	bH = 18815644
	cK = aA
	eO = eN
d1:
	mm = m.G1
	if mm == 2 {
		goto d2
	}
	cL = eN
d3:
	mt = m.G1
	if mt == 0 {
		goto d4
	}
	bI = cK
	bJ = eO
d5:
	mv = m.G1
	if mv == 0 {
		goto d6
	}
	bK = bI
d7:
	mw = m.G1
	eP = 0
	if base.B2i32(mw == eP)|base.B2i32(cL == eP) != 0 {
		goto d8
	}
	cN = bK
d9:
	mz = m.G1
	if mz == 0 {
		eT = cN
		goto ea
	}
	cO = cN
eb:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(cL == 1) != 0 {
		goto ec
	}
	eS = cO
ed:
	eT = eS
ea:
	mD = m.G1
	if mD == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	mN = m.G1
	if mN == 1 {
		aL = ay
		aM = az
		aN = s
		aO = aA
		aP = bD
		aQ = bE
		aR = 0
		goto d
	}
	O = eW
	goto dV
d0:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 20
	mg = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(aB)))
	mi = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	mk = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bF = mh
	bG = ml
	bH = mi
	cK = mj
	eO = mk
	goto d1
E:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = eV
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bF
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = eU
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = bJ
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 20
	eW = 0
	goto D
d2:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	cL = ms
	goto d3
d4:
	mu = m.G0
	cM = mu - 16
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = cK
	bI = 0
	bJ = cM
	goto d5
d6:
	if bI != 0 {
		cO = bI
		goto eb
	}
	bK = bJ + 12
	goto d7
d8:
	eQ = 0
	m.StepsLeft = b - 1
	mx = Fn7997(m, bF, bG, bH, bK, eQ)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		eU = bK
		eV = eQ
		goto E
	}
	cN = mx
	goto d9
ec:
	m.StepsLeft = b - 1
	mB = Fn8015(m, bF, bG, bH)
	a = m.M
	b = m.StepsLeft
	eR = 1
	mC = m.G1
	if mC == eR {
		eU = cO
		eV = eR
		goto E
	}
	eS = mB
	goto ed
ee:
	m.G0 = bJ + 16
	eW = eT
	goto D
dW:
	mP = base.B2i32(O == -1)
	if O == -1 {
		b6 = mP
		goto m
	}
	mQ = *(*int32)(unsafe.Add(a, _consts[38]))
	mR = *(*int32)(unsafe.Add(a, _consts[39]))
	bL = N + 12
	bM = mQ
	bN = 18815636
	aD = mR
	goto dX
dY:
	eX = 0
	mT = m.G1
	if mT == 2 {
		goto ef
	}
	bO = s
	bP = bL
	bQ = 18815636
	cP = aD
	eY = eX
eg:
	m3 = m.G1
	if m3 == 2 {
		goto eh
	}
	cQ = eX
ei:
	na = m.G1
	if na == 0 {
		goto ej
	}
	bR = cP
	bS = eY
ek:
	nc = m.G1
	if nc == 0 {
		goto el
	}
	bT = bR
em:
	nd = m.G1
	eZ = 0
	if base.B2i32(nd == eZ)|base.B2i32(cQ == eZ) != 0 {
		goto en
	}
	cS = bT
eo:
	ng = m.G1
	if ng == 0 {
		e3 = cS
		goto ep
	}
	cT = cS
eq:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(cQ == 1) != 0 {
		goto er
	}
	e2 = cT
es:
	e3 = e2
ep:
	nk = m.G1
	if nk == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	e7 = 1
	nu = m.G1
	if nu == e7 {
		aL = bL
		aM = O
		aN = s
		aO = bM
		aP = bN
		aQ = aD
		aR = e7
		goto d
	}
	cU = e6
	goto dZ
ef:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 20
	mX = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(aE)))
	mZ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	m2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bO = mY
	bP = m2
	bQ = mZ
	cP = m0
	eY = m1
	goto eg
G:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = e5
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	nq = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bO
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = bS
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 20
	e6 = 0
	goto F
eh:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	cQ = m9
	goto ei
ej:
	nb = m.G0
	cR = nb - 16
	m.G0 = cR
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = cP
	bR = 0
	bS = cR
	goto ek
el:
	if bR != 0 {
		cT = bR
		goto eq
	}
	bT = bS + 12
	goto em
en:
	e0 = 0
	m.StepsLeft = b - 1
	ne = Fn7997(m, bO, bP, bQ, bT, e0)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		e4 = bT
		e5 = e0
		goto G
	}
	cS = ne
	goto eo
er:
	m.StepsLeft = b - 1
	ni = Fn8015(m, bO, bP, bQ)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	nj = m.G1
	if nj == e1 {
		e4 = cT
		e5 = e1
		goto G
	}
	e2 = ni
	goto es
et:
	m.G0 = bS + 16
	e6 = e3
	goto F
dD:
	bW = e8
	goto dE
dF:
	e9 = 1
	m.StepsLeft = b - 1
	ny = Fn7997(m, bU, bW, 18815644, 18815648, e9)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == e9 {
		aL = bU
		aM = bW
		aN = s
		aO = cV
		aP = cW
		aQ = bV
		aR = 2
		goto d
	}
	aG = ny
	goto dG
dH:
	nB = base.B2i32(aG == -1)
	if aG == -1 {
		b6 = nB
		goto m
	}
	nC = *(*int32)(unsafe.Add(a, _consts[38]))
	bX = N + 12
	cX = nC
	cY = 18815636
	goto dI
dJ:
	fa = 1
	m.StepsLeft = b - 1
	nE = Fn7997(m, s, bX, 18815636, 18815640, fa)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == fa {
		aL = bX
		aM = aG
		aN = s
		aO = cX
		aP = cY
		aQ = bV
		aR = 3
		goto d
	}
	fb = nE
	goto dK
dM:
	if P == -1 {
		b6 = P
		goto m
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = nH
	goto dN
dO:
	nJ = m.G1
	if nJ == 2 {
		goto eu
	}
	c3 = 0
	c4 = cZ
	c5 = c0
	c6 = P
	c7 = c2
ev:
	fd = 1
	nT = m.G1
	if nT != 0 {
		goto ew
	}
	bY = int32(uint32(c3)>>(uint(fd)%32)) & fd
ex:
	nU = m.G1
	nV = m.G1
	if nV == 2 {
		goto ey
	}
	fe = 0
ez:
	if base.B2i32(nU == 0)|base.B2i32(fe == 0) != 0 {
		goto eA
	}
	di = bY
eB:
	oK = m.G1
	if oK == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	oU = m.G1
	if oU == 1 {
		aL = P
		aM = cZ
		aN = c2
		aO = c0
		aP = c1
		aQ = fc
		aR = 4
		goto d
	}
	dk = dj
	goto dP
eD:
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = 0
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 4
	oQ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = c4
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = bY
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + 20
	dj = 0
	goto n
eu:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 20
	nN = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(aH)))
	nP = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	c3 = nS
	c4 = nO
	c5 = nP
	c6 = nQ
	c7 = nR
	goto ev
ew:
	bY = c3
	goto ex
ey:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 4
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	fe = n1
	goto ez
eA:
	n2 = m.G1
	if n2 == 2 {
		goto eE
	}
	bZ = c4
	ff = l
	fg = l
	o = c5
	p = c7
	c8 = bY
	c9 = c6
eF:
	oe = m.G1
	if oe == 2 {
		goto eG
	}
	fh = l
eH:
	ol = m.G1
	if ol == 0 {
		goto eI
	}
	dg = ff
	dh = fg
eJ:
	ow = m.G1
	fE = 0
	if base.B2i32(ow == fE)|base.B2i32(fh == fE) != 0 {
		goto eK
	}
	fF = bZ
eL:
	oz = m.G1
	if oz == 0 {
		fG = fF & 65535
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	oJ = m.G1
	if oJ == 1 {
		goto eD
	}
	di = fG
	goto eB
eE:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 28
	n6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = *(*int32)(unsafe.Add(a, uint32(A)))
	n8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(A)+16))
	oc = *(*int32)(unsafe.Add(a, uint32(A)+20))
	od = *(*int32)(unsafe.Add(a, uint32(A)+24))
	bZ = n7
	ff = od
	fg = oc
	o = n9
	p = ob
	c8 = n8
	c9 = oa
	goto eF
eM:
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = 0
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 4
	oF = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dh
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = dg
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 28
	fG = 0
	goto H
eG:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 4
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	fh = ok
	goto eH
eI:
	if o&3 == 0 {
		Q = o
		goto i
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if om == 0 {
		goto eN
	}
	b0 = o + 1
	if b0&3 == 0 {
		Q = b0
		goto i
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if on == 0 {
		aI = b0
		goto j
	}
	b1 = o + 2
	if b1&3 == 0 {
		Q = b1
		goto i
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if oo == 0 {
		aI = b1
		goto j
	}
	fi = 3
	b2 = o + fi
	if b2&fi == 0 {
		Q = b2
		goto i
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if op == 0 {
		aI = b2
		goto j
	}
	da = o + 4
	if da&3 != 0 {
		aI = da
		goto j
	}
	Q = da
i:
	fj = Q - 5
	fk = Q - 4
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = 4
	fm = fj + fl
	db = fk + fl
	fn = *(*int32)(unsafe.Add(a, uint32(db)))
	fo = -2139062144
	if (16843008-fn|fn)&fo == fo {
		fj = fm
		fk = db
		goto eO
	}
	fp = fm
	dc = db
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = 1
	fr = fp + fq
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if oq != 0 {
		fp = fr
		dc = dc + fq
		goto eP
	}
	aI = fr
j:
	fs = aI - o
eQ:
	if p&3 == 0 {
		R = p
		goto k
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if or == 0 {
		goto eR
	}
	b3 = p + 1
	if b3&3 == 0 {
		R = b3
		goto k
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if os == 0 {
		aJ = b3
		goto l
	}
	b4 = p + 2
	if b4&3 == 0 {
		R = b4
		goto k
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if ot == 0 {
		aJ = b4
		goto l
	}
	ft = 3
	b5 = p + ft
	if b5&ft == 0 {
		R = b5
		goto k
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if ou == 0 {
		aJ = b5
		goto l
	}
	dd = p + 4
	if dd&3 != 0 {
		aJ = dd
		goto l
	}
	R = dd
k:
	fu = R - 5
	fv = R - 4
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = 4
	fx = fu + fw
	de = fv + fw
	fy = *(*int32)(unsafe.Add(a, uint32(de)))
	fz = -2139062144
	if (16843008-fy|fy)&fz == fz {
		fu = fx
		fv = de
		goto eS
	}
	fA = fx
	df = de
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = 1
	fC = fA + fB
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if ov != 0 {
		fA = fC
		df = df + fB
		goto eT
	}
	aJ = fC
l:
	fD = aJ - p
eU:
	dg = fs
	dh = fD
	goto eJ
eN:
	fs = 0
	goto eQ
eR:
	fD = 0
	goto eU
eK:
	m.StepsLeft = b - 1
	ox = m.Wasi_snapshot_preview1.Path_link(m, bZ, c8, o, dg, c9, p, dh)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		goto eM
	}
	fF = ox
	goto eL
eC:
	fH = 0
	if di == fH {
		dj = fH
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = di
	dj = -1
	goto n
dR:
	*(*int32)(unsafe.Add(a, _consts[40])) = 44
	fI = -1
	goto dS
dT:
	m.G0 = N + 16
	fK = fJ
	goto C
aI:
	dm = dl
	goto aJ
aK:
	if dm != 0 {
		fL = c
		goto aP
	}
	pa = *(*int32)(unsafe.Add(a, _consts[40]))
	pb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = pc
	dn = pa
	do = pb
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2705(m, 16837945, dn, do, b7)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		h = b7
		i = dn
		j = do
		k = 11
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = fL + 16
	m.StepsLeft = b
	return 1
}
func Fn2905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c8 = Fn2739(m, X, 8, 40)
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
	dp = *(*int32)(unsafe.Add(a, _consts[19]))
	Z = dp
	goto I
J:
	m.StepsLeft = b - 1
	Fn2269(m, Z, 16831623, 0)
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
	dy = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = dy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16831525, 0)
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
	dD = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = dD
	goto W
X:
	m.StepsLeft = b - 1
	Fn2269(m, ac, 16818971, 0)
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
	bs = *(*int32)(unsafe.Add(a, _consts[41]))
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
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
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
	dK = *(*int32)(unsafe.Add(a, _consts[43]))
	if dK == 0 {
		goto b5
	}
	goto bY
bZ:
	dM = *(*int32)(unsafe.Add(a, _consts[30]))
	bu = dM + 616
	dN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dN != 0 {
		bv = bu
		goto b2
	}
	goto b0
b1:
	dO = *(*int32)(unsafe.Add(a, _consts[30]))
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
	dW = Fn3034(m, c, bz)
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
	ei = Fn2739(m, ag, 8, 40)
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
	ex = Fn3049(m, c, bI, ah)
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
	eA = Fn2906(m, d, q, F, 2)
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
	eD = Fn3034(m, c, 3)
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
	eZ = Fn2739(m, ai, 8, 40)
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
	fe = Fn3049(m, c, 3, aj)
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
	fi = Fn2906(m, d, ak, H, 2)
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
	fl = Fn3034(m, c, 5)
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
	fH = Fn2739(m, al, 8, 40)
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
	fW = Fn3049(m, c, 5, am)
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
	f0 = Fn2906(m, d, an, J, 2)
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
	f3 = Fn3034(m, c, 7)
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
	gq = Fn2739(m, ao, 8, 40)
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
	gF = Fn3049(m, c, 7, ap)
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
	gJ = Fn2906(m, d, aq, L, 2)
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
	gM = Fn3034(m, c, 9)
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
	g8 = Fn2739(m, ar, 8, 40)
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
	hn = Fn3049(m, c, 9, as)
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
	hr = Fn2906(m, d, P, O, 2)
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
	hA = Fn2906(m, o, S, c, 2)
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
	Fn2289(m, 16831525, 0)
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
	Fn2289(m, 16818971, 0)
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
	hL = Fn2906(m, A, ax, 2, c)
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
	Fn2289(m, 16831623, 0)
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
	Fn2269(m, aD, 16864293, 0)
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
	h1 = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(h1) <= uint32(aE) {
		a8 = U
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn2269(m, ba, 16957301, u)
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
func Fn2946(m *base.Module, l0 int32, l1 int32) int32 {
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
	f6 = Fn7944(m)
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
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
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
	f7 = Fn6326(m)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[30]))
	ep = *(*int32)(unsafe.Add(a, _consts[41]))
	if ep == 0 {
		goto aM
	}
aN:
	er = *(*int32)(unsafe.Add(a, uint32(a7+584)))
	if er != 0 {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, _consts[46]))
	if es != 0 {
		goto c
	}
	et = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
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
	Fn2958(m, d, i, g)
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
	aS = *(*int32)(unsafe.Add(a, _consts[48]))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if eN&16 != 0 {
		goto aT
	}
	eT = m.G0
	bi = eT - 16
	m.G0 = bi
	eU = 18658628
	eV = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = int32(int64(eV) | int64(int32(1)<<(uint(aS)%32)))
	cx = *(*int32)(unsafe.Add(a, _consts[30]))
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
	eO = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn2957(m, d, i)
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
	Fn2947(m, d)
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
	f9 = Fn7944(m)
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
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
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
	gc = Fn6326(m)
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
func Fn3346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	em = Fn4370(m, w, 7, 16780906, 3361)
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
	eY = Fn2749(m, ci, 96, 17995628)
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
	Fn4819(m, W, a8, a9, y)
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
	Fn2269(m, bd, 16875303, 0)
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
	fI = Fn4368(m, z, 5, 16845228, 3377)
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
	gl = Fn2749(m, cG, 96, 17995628)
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
	Fn4819(m, Y, bo, bp, A)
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
	Fn2269(m, bt, 16875303, 0)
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
	g8 = Fn3007(m, N, 2884, bA)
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
	if aJ == 17995628 {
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
	Fn2295(m, aI, 17995628)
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
	id = Fn2854(m, 24)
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
	ih = Fn2739(m, ae, 8199, 24)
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
	im = Fn2738(m, aQ, aP, 7, 24)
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
	iq = Fn2812(m, 0, 4)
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
	iG = Fn3007(m, aH, 2886, aS)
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
	Fn2296(m, ah, 16843307)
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
	Fn3340(m, aj, 0, ai, ak, C, D)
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
	a1 = 16782989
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
	bT = 16887030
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
	F = 16927349
	goto b
ao:
	m.StepsLeft = b - 1
	Fn2269(m, a2, 16782435, c)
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
	F = 16820970
	goto b
at:
	dv = v & 32768
	if dv != 0 {
		goto dc
	}
	dw = 16927334
dd:
	dx = dv
	dy = dw
	goto au
dc:
	dw = 16927319
	goto dd
av:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = jb
	a5 = c + 12
	goto aw
ax:
	m.StepsLeft = b - 1
	jd = Fn3347(m, E, F, a4, a5)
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
	jh = *(*int32)(unsafe.Add(a, _consts[50]))
	a6 = jh
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2269(m, a6, 16858328, 0)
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
	Fn2269(m, b4, 16875844, 0)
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
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bB, bC, bD, bE, bF, u, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, e, r, R, S, d, F, f, aF, aG, aH, aI, aJ int32
	var aK, bT, bU, bV, bW, bX, bY, bZ, g, b0, b1, aL, b2, b3, b4, aM int32
	var b5, ah, b6, aN, b7, b8, ai, s, T, U, aj, h, t, V, b9, aO int32
	var ca, cb, c, cc, cd, aP, aQ, aR, ce, cf, aS, aT, G, C, cg, aU int32
	var ch, aV, ci, cj, ck, cl, W, cm, aW, cn, co, H, cp, aX, aY, aZ int32
	var a0, ak, al, cq, a1, cr, cs, I, ct, am, a2, X, q, cu, a3, cv int32
	var cw, J, cx, a4, Y, cy, a5, cz, cA, B, cB, a6, cC, a7, cD, a8 int32
	var cE, cF, K, cG, a9, Z, cH, ba, cI, cJ, L, cK, bb, an, cL, ao int32
	var cM, bc, cN, cO, N, cP, ap, bd, cQ, aa, cR, be, cS, cT, ab, cU int32
	var bf, aq, cV, bg, ar, bh, cW, cX, w, x, cY, cZ, ac, c0, c1, c2 int32
	var O, c3, bi, c4, c5, as, c6, c7, bj, c8, ad, c9, P, da, bk, db int32
	var dc, at, dd, bl, au, de, ae, df, bm, dg, dh, D, di, av, aw, ax int32
	var ay, dj, bn, dk, dl, bo, af, E, bp, dm, az, aA, aB, y, dn, bq int32
	var do, dp, z, dq, br, aC, bs, aD, dr, bt, ds, bu, dt, du, Q, dv int32
	var aE, bv, bw, bx, dw, by, dx, dy, ag, dz, bz, i, j, k, l, n int32
	var o, p, dA, dB, dC, dD, dE, dF, v, dG, dH, dI int32
	var bA int64
	A = 0
	bB = m.G1
	if bB == 2 {
		goto b
	}
	e = l0
	r = l1
	R = l2
	S = l3
	d = l4
	F = l5
	f = l6
	aF = A
	aG = A
	aH = A
	aI = A
	aJ = A
	aK = A
c:
	bT = m.G1
	if bT == 2 {
		goto d
	}
	g = A
e:
	b0 = m.G1
	if b0 == 0 {
		goto f
	}
	s = S
	T = aF
	U = aG
	aj = aH
	h = aI
	t = aJ
	V = aK
g:
	b9 = m.G1
	aO = 0
	if base.B2i32(b9 == aO)|base.B2i32(g == aO) != 0 {
		goto h
	}
	c = aj
i:
	cc = m.G1
	if cc == 0 {
		goto j
	}
	G = T
	C = U
k:
	cg = m.G1
	if G != 0 {
		goto l
	}
	aU = 1
m:
	if aU != 0 {
		goto n
	}
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	W = G
q:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	H = C
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	a0 = W
u:
	ak = a0
	al = H
v:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	I = ak
x:
	ct = m.G1
	if ct == 0 {
		goto y
	}
	X = I
	q = al
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	J = X
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	Y = J
D:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 5) != 0 {
		goto E
	}
	B = Y
F:
	cB = m.G1
	if cB == 0 {
		goto G
	}
H:
	cC = m.G1
	if F != 0 {
		goto I
	}
	a7 = 1
J:
	if a7 != 0 {
		goto K
	}
	bd = B
L:
	cQ = m.G1
	if cQ == 0 {
		goto M
	}
	aa = bd
N:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 9) != 0 {
		goto O
	}
	ab = aa
P:
	cU = m.G1
	if cU == 0 {
		goto Q
	}
	bg = q
R:
	ar = ab
	bh = bg
S:
	cW = m.G1
	if cW == 0 {
		goto T
	}
	w = ar
	x = bh
U:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	ac = r
W:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 10) != 0 {
		goto X
	}
	O = ac
Y:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 11) != 0 {
		goto Z
	}
aa:
	c5 = m.G1
	if c5 == 0 {
		bj = O
		goto ab
	}
	as = O
ac:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 12) != 0 {
		goto ad
	}
ae:
	bj = as
ab:
	c8 = m.G1
	if c8 != 0 {
		goto af
	}
	ad = base.B2i32(F == 0)
ag:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	P = ad
ai:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 13) != 0 {
		goto aj
	}
	at = f
ak:
	dd = m.G1
	if dd == 0 {
		af = P
		E = at
		bp = x
		goto al
	}
	bl = P
	au = at
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	ae = bl
ao:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 14) != 0 {
		goto ap
	}
	D = x
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
	ax = ae
	ay = au
as:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 15) != 0 {
		goto at
	}
	bo = ay
au:
	af = ax
	E = bo
	bp = D
al:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	aB = d
	y = bp
aw:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 16) != 0 {
		goto ax
	}
	z = aB
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	aD = E
aA:
	dr = m.G1
	if F != 0 {
		goto aB
	}
	bt = 1
aC:
	if bt != 0 {
		goto aD
	}
	bw = z
	bx = c
aE:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 18) != 0 {
		goto aF
	}
	ag = e
aG:
	dz = m.G1
	if dz == 0 {
		goto aH
	}
aI:
	m.StepsLeft = b
	return
b:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 52
	bF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+40))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+48))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bG
	r = bS
	R = bH
	S = bI
	d = bJ
	F = bK
	f = bL
	aF = bM
	aG = bN
	aH = bO
	aI = bP
	aJ = bQ
	aK = bR
	goto c
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = p
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = V
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 52
	m.StepsLeft = b
	return
d:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	g = bZ
	goto e
f:
	b1 = m.G0
	aL = b1 - 128
	m.G0 = aL
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	b4 = *(*int32)(unsafe.Add(a, uint32(f+84)))
	aM = *(*int32)(unsafe.Add(a, uint32(r+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aM+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(b4+b5<<2-4)))
	if ah&1 != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	b6 = Fn6218(m, ah)
	a = m.M
	b = m.StepsLeft
	aN = b6
aK:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if b7&16 != 0 {
		goto aL
	}
	ai = 0
aM:
	s = b3
	T = ai + 44
	U = aM
	aj = ai
	h = aL
	t = b2
	V = aN
	goto g
aJ:
	aN = ah<<8 | 14
	goto aK
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ai = b8
	goto aM
h:
	m.StepsLeft = b - 1
	ca = Fn3692(m, T, 36)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		i = r
		j = d
		k = f
		l = T
		n = U
		o = aj
		p = 0
		goto a
	}
	c = ca
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	cd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aP = cd + 68
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + 1
	aR = c + 32
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cf = ce & 192
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cf)
	bA = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = bA
	aS = 16
	*(*int64)(unsafe.Add(a, uint32(c+aS))) = bA
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aQ
	aT = *(*int32)(unsafe.Add(a, uint32(U+aS)))
	G = base.B2i32(aT == 0)
	C = aT
	goto k
l:
	aU = cg
	goto m
n:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 1) != 0 {
		goto aN
	}
aO:
	cj = m.G1
	if cj == 0 {
		ak = G
		al = C
		goto v
	}
	goto o
aN:
	m.StepsLeft = b - 1
	Fn3718(m, e, C, d, 0, f)
	a = m.M
	b = m.StepsLeft
	aV = 1
	ci = m.G1
	if ci == aV {
		i = r
		j = d
		k = f
		l = G
		n = C
		o = c
		p = aV
		goto a
	}
	goto aO
p:
	cl = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = cl
	W = h + 112
	goto q
r:
	aW = 1
	m.StepsLeft = b - 1
	cn = Fn3691(m, e, s, t, 7, aW, W)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == aW {
		i = r
		j = d
		k = f
		l = W
		n = C
		o = c
		p = 2
		goto a
	}
	H = cn
	goto s
t:
	aX = d + 12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = H
	aZ = aY + 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = H
	a0 = aZ
	goto u
w:
	a1 = 0
	m.StepsLeft = b - 1
	cr = Fn3688(m, e, s, t, 18, a1, a1)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = r
		j = d
		k = f
		l = ak
		n = al
		o = c
		p = 3
		goto a
	}
	I = cr
	goto x
y:
	am = d + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = a2
	*(*int32)(unsafe.Add(a, uint32(am))) = I
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = 6
	X = h + 96
	q = am
	goto z
A:
	a3 = 1
	m.StepsLeft = b - 1
	cv = Fn3691(m, e, s, t, 7, a3, X)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == a3 {
		i = r
		j = d
		k = f
		l = X
		n = q
		o = c
		p = 4
		goto a
	}
	J = cv
	goto B
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = a4
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = J
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = V
	Y = h + 80
	goto D
E:
	a5 = 1
	m.StepsLeft = b - 1
	cz = Fn3691(m, e, s, t, 37, a5, Y)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == a5 {
		i = r
		j = d
		k = f
		l = Y
		n = q
		o = c
		p = 5
		goto a
	}
	B = cz
	goto F
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(B+8))) = a6
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = B
	goto H
I:
	a7 = cC
	goto J
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 6) != 0 {
		goto aP
	}
	K = B
aQ:
	cG = m.G1
	if cG == 0 {
		goto aR
	}
	Z = K
aS:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 7) != 0 {
		goto aT
	}
	L = Z
aU:
	cK = m.G1
	if cK == 0 {
		goto aV
	}
	ao = L
aW:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 8) != 0 {
		goto aX
	}
	N = ao
aY:
	cP = m.G1
	if cP == 0 {
		goto aZ
	}
	bd = N
	goto L
aP:
	a8 = 0
	m.StepsLeft = b - 1
	cE = Fn3688(m, e, s, t, 18, a8, a8)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = r
		j = d
		k = f
		l = B
		n = q
		o = c
		p = 6
		goto a
	}
	K = cE
	goto aQ
aR:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = c
	Z = h - -64
	goto aS
aT:
	ba = 1
	m.StepsLeft = b - 1
	cI = Fn3691(m, e, s, t, 15, ba, Z)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == ba {
		i = r
		j = d
		k = f
		l = Z
		n = q
		o = c
		p = 7
		goto a
	}
	L = cI
	goto aU
aV:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bb
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = L
	an = c + 28
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cL + 1
	ao = an
	goto aW
aX:
	bc = 0
	m.StepsLeft = b - 1
	cN = Fn3688(m, e, s, t, 9, bc, bc)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = r
		j = d
		k = f
		l = ao
		n = q
		o = c
		p = 8
		goto a
	}
	N = cN
	goto aY
aZ:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = N
	ar = N
	bh = ap
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c
	aa = h + 48
	goto N
O:
	be = 1
	m.StepsLeft = b - 1
	cS = Fn3691(m, e, s, t, 15, be, aa)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == be {
		i = r
		j = d
		k = f
		l = aa
		n = q
		o = c
		p = 9
		goto a
	}
	ab = cS
	goto P
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = bf
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = ab
	aq = c + 28
	cV = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV + 1
	bg = aq
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ar
	cX = *(*int32)(unsafe.Add(a, uint32(r+28)))
	w = base.B2i32(R == 0)
	x = cX
	goto U
V:
	if w != 0 {
		as = r
		goto ac
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r+16)))
	ac = cZ
	goto W
X:
	m.StepsLeft = b - 1
	c1 = Fn3877(m, ac, f)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = ac
		j = d
		k = f
		l = w
		n = x
		o = c
		p = 10
		goto a
	}
	O = c1
	goto Y
Z:
	bi = 1
	m.StepsLeft = b - 1
	Fn3878(m, e, x, R, O, d, f, bi)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == bi {
		i = O
		j = d
		k = f
		l = w
		n = x
		o = c
		p = 11
		goto a
	}
	goto aa
ad:
	m.StepsLeft = b - 1
	Fn3718(m, e, x, d, 0, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = as
		j = d
		k = f
		l = w
		n = x
		o = c
		p = 12
		goto a
	}
	goto ae
af:
	ad = bj
	goto ag
ah:
	if ad != 0 {
		bl = ad
		au = f
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 3
	P = h + 16
	goto ai
aj:
	bk = 1
	m.StepsLeft = b - 1
	db = Fn3691(m, e, s, t, 59, bk, P)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bk {
		i = P
		j = d
		k = f
		l = w
		n = x
		o = c
		p = 13
		goto a
	}
	at = db
	goto ak
an:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 5
	ae = h + 32
	goto ao
ap:
	bm = 1
	m.StepsLeft = b - 1
	dg = Fn3691(m, e, s, t, 56, bm, ae)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == bm {
		i = ae
		j = d
		k = au
		l = w
		n = x
		o = c
		p = 14
		goto a
	}
	D = dg
	goto aq
ar:
	av = d + 12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(av))) = D
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = D
	ax = aw
	ay = av
	goto as
at:
	bn = 0
	m.StepsLeft = b - 1
	dk = Fn3688(m, e, s, t, 57, bn, bn)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = ax
		j = d
		k = ay
		l = w
		n = D
		o = c
		p = 15
		goto a
	}
	bo = dk
	goto au
av:
	az = d + 12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aA
	*(*int32)(unsafe.Add(a, uint32(az))) = E
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = E
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	aB = aA
	y = az
	goto aw
ax:
	bq = 1
	m.StepsLeft = b - 1
	do = Fn3691(m, e, s, t, 38, bq, h)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == bq {
		i = af
		j = aB
		k = E
		l = w
		n = y
		o = c
		p = 16
		goto a
	}
	z = do
	goto ay
az:
	br = 8
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z+br))) = aC
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(aC+bs))) = z
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(c+br))) = z
	*(*int32)(unsafe.Add(a, uint32(z+bs))) = c
	aD = aC
	goto aA
aB:
	bt = dr
	goto aC
aD:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 17) != 0 {
		goto a0
	}
	Q = c
a1:
	dv = m.G1
	if dv == 0 {
		goto a2
	}
	bv = z
a3:
	bw = bv
	bx = Q
	goto aE
a0:
	bu = 0
	m.StepsLeft = b - 1
	dt = Fn3688(m, e, s, t, 57, bu, bu)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		i = af
		j = z
		k = aD
		l = w
		n = y
		o = c
		p = 17
		goto a
	}
	Q = dt
	goto a1
a2:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = aE
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = Q
	bv = aE
	goto a3
aF:
	by = 0
	m.StepsLeft = b - 1
	dx = Fn3688(m, e, s, t, 9, by, by)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		i = af
		j = bw
		k = aD
		l = w
		n = y
		o = bx
		p = 18
		goto a
	}
	ag = dx
	goto aG
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bz
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	*(*int32)(unsafe.Add(a, uint32(bz+4))) = ag
	m.G0 = h + 128
	goto aI
}
func Fn4248(m *base.Module, l0 int32, l1 int32) int32 {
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
	fe = *(*int32)(unsafe.Add(a, _consts[52]))
	ap = fe
	e = ao
	goto R
S:
	m.StepsLeft = b - 1
	fg = Fn4349(m, w, ap)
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
	Fn4157(m, ar, as)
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
	av = 2536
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
	fI = Fn2775(m, aw)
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
	fL = Fn2429(m)
	a = m.M
	b = m.StepsLeft
	bK = fL
	goto ca
cb:
	m.StepsLeft = b - 1
	fN = Fn6400(m, av, bF, bJ, bG, 0, bK)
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
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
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
	c3 = *(*int32)(unsafe.Add(a, _consts[32]))
	f5 = base.B2i32(N == c3)
	if N == c3 {
		bL = N
		bM = f5
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, _consts[54]))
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
	gs = Fn6898(m, aC, y, 140, aD)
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
	if gx != 2658 {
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
	gz = Fn6899(m, y, 140, bR, P)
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
	gR = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ha = Fn6892(m, U, bU, do)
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
	ht = *(*int32)(unsafe.Add(a, _consts[22]))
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
	hM = Fn6892(m, W, bZ, dy)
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
	im = Fn6911(m, aS, b3, b4, b5, 10, dD)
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
	iC = *(*int32)(unsafe.Add(a, _consts[22]))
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
	iV = Fn6892(m, Y, b8, dM)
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
	jf = *(*int32)(unsafe.Add(a, _consts[22]))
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
	jy = Fn6892(m, aa, cc, dW)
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
	j9 = Fn6911(m, a5, cg, ch, ci, 10, dZ)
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
	kp = *(*int32)(unsafe.Add(a, _consts[22]))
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
	kI = Fn6892(m, ac, cm, d9)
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
	k2 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ll = Fn6892(m, ae, cq, ej)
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
	lV = Fn6911(m, bi, ct, cu, cv, 10, eo)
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
	md = *(*int32)(unsafe.Add(a, _consts[22]))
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
	mw = Fn6892(m, ag, cx, ew)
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
	mR = *(*int32)(unsafe.Add(a, _consts[22]))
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
	na = Fn6892(m, ai, cB, eF)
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
	nL = Fn6911(m, bw, cE, cF, cG, 10, eJ)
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
	Fn1754(m, by, bz, 16824705)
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
	Fn1754(m, c, bA, 16824705)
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
	Fn1754(m, bB, bC, 16824705)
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
	Fn1754(m, c, bD, 16824705)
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
	oo = Fn6899(m, r, 45, eT, e)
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
func Fn4425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	hc = Fn6230(m, ap)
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
	hv = Fn6829(m, a7, cg, ch, ch)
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
	h3 = Fn4368(m, aj, 5, 16845228, 3377)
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
	iD = Fn1843(m, be)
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
	iG = *(*int32)(unsafe.Add(a, _consts[33]))
	if iG <= es {
		cr = 0
		goto u
	}
	iH = *(*int32)(unsafe.Add(a, uint32(es<<4)+uint32(_consts[34])))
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
	iX = *(*int32)(unsafe.Add(a, _consts[51]))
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
	jo = Fn5809(m, cE, cB, cC, bi)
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
	jr = Fn6204(m, au, cF)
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
	ju = Fn6231(m, au)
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
	j4 = Fn5809(m, cO, cL, cM, bl)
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
	j7 = Fn6204(m, aw, cP)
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
	ka = Fn6231(m, aw)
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
	kJ = Fn5896(m, bo, cT, bp)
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
	Fn5882(m, bq, bo)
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
	Fn6705(m, P)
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
	ln = Fn5885(m, bw)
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
	ls = Fn1845(m, by)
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
	lv = Fn6208(m, bx, bz, bA, 0)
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
		fj = Fn6218(m, f)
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
	ma = Fn6822(m, am, aP, aR)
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
	mh = Fn6803(m, am, aP, 0)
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
	ml = Fn6801(m, am, aP)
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
	mS = Fn6812(m, bJ, dd, fz, de, de)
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
	no = Fn6829(m, bK, dg, dh, dh)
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
	nT = Fn6812(m, bM, dj, dk, fM, dk)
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
	on = Fn6829(m, bN, dn, fS, fT)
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
	oS = Fn6812(m, bO, dq, dr, dr, fZ)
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
	o8 = *(*int32)(unsafe.Add(a, _consts[19]))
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
	pq = Fn5947(m, bR)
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
	Fn2269(m, aU, 16860299, c)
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
	bT = 17898640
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
	p1 = Fn5812(m, bT)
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
	Fn2397(m, dz, dw, dx)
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
	Fn2269(m, b3, 16938178, 0)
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
	Fn6875(m, b4, gh, 2)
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
	qL = Fn6822(m, ao, a3, a5)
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
	qS = Fn6803(m, ao, a3, 0)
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
	qW = Fn6801(m, ao, a3)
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
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dF = Fn5377(m, e, x, N)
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
	dZ = Fn5405(m, r, P, t, ai, ah)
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
	ec = Fn5405(m, r, u, O, ao, an)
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
	ei = Fn5405(m, r, u, O, as, ar)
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
	eo = Fn5405(m, r, u, O, aw, av)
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
	eu = Fn5405(m, r, u, -1, aA, az)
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
func Fn5446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	en = Fn5377(m, K, c, C)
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
	eM = Fn5377(m, D, c, h)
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
	e5 = Fn5377(m, S, c, W)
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
	fw = Fn5377(m, N, c, h)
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
	fP = Fn5377(m, P, c, h)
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
func Fn6292(m *base.Module, l0 int32, l1 int32) int32 {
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
	fx = Fn6286(m, e, cR)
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
	fW = *(*int32)(unsafe.Add(a, _consts[55]))
	aE = fW
	ar = cW
	goto a7
a8:
	bl = 0
	m.StepsLeft = d - 1
	fY = Fn7036(m, aD, aE, bl, bl)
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
	f2 = *(*int32)(unsafe.Add(a, _consts[56]))
	aG = f2
	goto bd
be:
	bn = 1
	m.StepsLeft = d - 1
	f4 = Fn6899(m, aD, aG, bn, ar)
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
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[57]))))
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
	bv = 3653
	bw = c
	bx = 3654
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
	gM = Fn2425(m, bz, bv, bw, bx, aK)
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
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[57]))))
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
	Fn6295(m, aL)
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
	hc = Fn7965(m, dw, dw)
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
	bI = 3655
	bJ = aj
	bK = 3656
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
	hG = Fn2425(m, bN, bI, bJ, bK, bL)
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
	h7 = *(*int32)(unsafe.Add(a, _consts[58]))
	a3 = h7
	goto av
aw:
	m.StepsLeft = d - 1
	Fn2269(m, a3, 16784067, 0)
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
	ic = *(*int32)(unsafe.Add(a, _consts[58]))
	a4 = ic
	goto aB
aC:
	m.StepsLeft = d - 1
	Fn2269(m, a4, 16845487, 0)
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
	ii = *(*int32)(unsafe.Add(a, _consts[58]))
	a5 = ii
	goto aH
aI:
	m.StepsLeft = d - 1
	Fn2269(m, a5, 16881259, 0)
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
	Fn2289(m, 16925357, 0)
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
func Fn6295(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, fH, fI, fJ, fK, fL, C, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, e, dB, aI, aJ, dC, W, X, af, Y, Z, y, fX, fY, fZ int32
	var f0, f1, f2, f3, g, f4, f5, bY, dD, f6, f7, f8, aa, c, f9, ga int32
	var aK, am, bZ, dE, aL, b0, b1, d, gb, dF, aM, A, b2, b3, b4, ab int32
	var ac, gc, gd, aN, dG, b5, ge, dH, ag, E, G, an, gf, gg, dI, dJ int32
	var b6, ad, ae, gh, ao, dK, b7, b8, b9, gi, dL, gj, gk, ca, ap, gl int32
	var dM, gm, aq, gn, ar, dN, dO, dP, dQ, cb, aO, aP, aQ, aR, gp, aS int32
	var dR, dS, dT, dU, aT, cc, aU, aV, aW, ah, gq, dV, aX, gr, dW, gs int32
	var gt, gu, gv, gw, cd, gx, gy, gz, aY, ce, dX, gA, gB, gC, gD, gE int32
	var gF, gG, dY, gH, gI, cf, gJ, dZ, d0, gK, gL, d1, gM, gN, gO, gP int32
	var gQ, gR, gS, cg, gT, gU, gV, d2, d3, gW, f, gX, gY, d4, gZ, g0 int32
	var g1, g2, g3, ch, g4, g5, g6, aZ, ci, d5, g7, g8, g9, ha, hb, hc int32
	var hd, d6, he, hf, cj, hg, d7, d8, hh, hi, d9, hj, hk, hl, hm, hn int32
	var ho, hp, ck, hq, hr, hs, ea, ht, w, hu, eb, ec, ed, hv, ee, ef int32
	var a0, a1, a2, a3, x, hw, eg, hx, hy, hz, hA, hB, a4, hC, hD, hE int32
	var hF, cl, cm, as, eh, hG, hH, hI, hJ, hK, hL, hM, ei, hN, hO, cn int32
	var co, hP, ej, hQ, hR, ek, hS, hT, hU, hV, hW, hX, hY, a5, hZ, h0 int32
	var h1, el, h2, em, h3, en, a6, cp, h4, eo, ep, h, eq, er, ai, es int32
	var h5, et, eu, h6, ev, ew, h7, ex, a7, cq, aj, z, h8, ey, h9, ia int32
	var ib, ic, id, a8, ie, ig, ih, ii, cr, cs, at, ez, ij, ik, il, im int32
	var in, io, ip, eA, iq, ir, ct, cu, is, eB, it, iu, eC, iv, iw, ix int32
	var iy, iz, iA, iB, a9, iC, iD, iE, eD, iF, eE, iG, eF, ak, F, iH int32
	var iI, eG, eH, cv, ba, bb, iJ, bc, cw, cx, iK, iL, iM, eI, iN, eJ int32
	var iO, cy, bd, eK, eL, cz, cA, iP, be, cB, cC, cD, iQ, eM, iR, iS int32
	var iT, iU, iV, bf, iW, iX, iY, iZ, cE, cF, au, eN, i0, i1, i2, i3 int32
	var i4, i5, i6, eO, i7, i8, cG, cH, i9, eP, ja, jb, eQ, jc, jd, je int32
	var jf, jg, jh, ji, bg, jj, jk, jl, eR, jm, eS, eT, eU, H, I, jn int32
	var eV, bh, cI, jo, eW, eX, av, jp, eY, cJ, jq, eZ, jr, js, jt, ju int32
	var jv, bi, jw, jx, jy, jz, cK, cL, aw, e0, jA, jB, jC, jD, jE, jF int32
	var jG, e1, jH, jI, cM, cN, jJ, e2, jK, jL, e3, jM, jN, jO, jP, jQ int32
	var jR, jS, bj, jT, jU, jV, e4, jW, cO, jX, cP, e5, cQ, K, jY, cR int32
	var jZ, j0, j1, j2, j3, bk, j4, j5, j6, j7, cS, cT, ax, e6, j8, j9 int32
	var ka, kb, kc, kd, ke, e7, kf, kg, cU, cV, kh, e8, ki, kj, e9, kk int32
	var kl, km, kn, ko, kp, kq, bl, kr, ks, kt, fa, ku, fb, kv, kw, bm int32
	var kx, fc, ky, kz, kA, kB, kC, cW, kD, kE, kF, bn, cX, cY, kG, kH int32
	var kI, kJ, kK, kL, kM, cZ, kN, fd, bo, kO, kP, bp, kQ, bq, kR, kS int32
	var kT, kU, kV, br, kW, kX, kY, kZ, i, ay, fe, az, k0, k1, k2, k3 int32
	var k4, k5, k6, aA, k7, al, k8, k9, ff, fg, c0, bs, bt, la, bu, c1 int32
	var c2, lb, fh, lc, ld, fi, le, fj, lf, c3, fk, lg, aB, aC, aD, lh int32
	var fl, li, lj, fm, lk, J, ll, lm, ln, lo, fn, lp, fo, fp, bv, aE int32
	var lq, aF, bw, bx, by, lr, ls, lt, bz, bA, bB, bC, bD, lu, lv, lw int32
	var lx, ly, lz, bE, lA, lB, lC, fq, fr, lD, fs, lE, ft, fu, lF, lG int32
	var lH, lI, lJ, lK, c4, lL, lM, lN, fv, lO, bF, lP, lQ, lR, bG, lS int32
	var lT, lU, c5, lV, c6, lW, lX, lY, lZ, l1, bH, l2, l3, l4, l5, c7 int32
	var c8, aG, fw, l6, l7, l8, l9, ma, mb, mc, fx, md, me, c9, da, mf int32
	var fy, mg, mh, fz, mi, mj, mk, ml, mm, mn, mo, bI, mp, mq, mr, fA int32
	var ms, fB, mt, bJ, fC, fD, fE, fF, fG, db, dc, dd, de, mu, mv, bK int32
	var bL, mw, mx, L, N, O, P, Q, R, S, T, U, V, my, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, mz, mA, mB, bM, bN, bO, aH, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, mC, mD, mE, dp, dq, bX, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, mF, mG, mH, j, k, l, n, o, p, q int32
	var r, s, t, u, v, mI, mJ, mK, mL, mM, mN, D, mO, mP, mQ int32
	var dA, mR, mS int64
	B = 0
	fH = m.G1
	if fH == 2 {
		goto t
	}
	e = l0
	dB = B
	aI = B
	aJ = B
	dC = B
	W = B
	X = B
	af = B
	Y = B
	Z = B
	y = B
u:
	fX = m.G1
	if fX == 2 {
		goto v
	}
	g = B
w:
	f4 = m.G1
	if f4 == 0 {
		goto x
	}
	aa = dB
	c = dC
y:
	f9 = m.G1
	if f9 == 0 {
		goto z
	}
	aL = aa
	b0 = aI
	b1 = aJ
	d = af
A:
	gb = m.G1
	if aL != 0 {
		goto B
	}
	dF = 1
C:
	if dF != 0 {
		goto D
	}
	dU = aL
	aT = b0
	cc = b1
	aU = W
	aV = X
	aW = Y
	ah = Z
E:
	gq = m.G1
	if gq == 0 {
		goto F
	}
	aX = dU
G:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	f = cc
I:
	gX = m.G1
	if gX == 0 {
		goto J
	}
K:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	w = aV
M:
	hu = m.G1
	if hu == 0 {
		goto N
	}
	a0 = aX
	a1 = aT
	a2 = aU
	a3 = aW
	x = y
O:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
	em = a0
Q:
	h3 = m.G1
	if h3 == 0 {
		goto R
	}
	a6 = e
	cp = em
S:
	h4 = m.G1
	if a6 != 0 {
		goto T
	}
	eo = 1
U:
	if eo != 0 {
		goto V
	}
	fF = a6
	fG = cp
	db = a1
	dc = a2
	dd = a3
	de = ah
W:
	mu = m.G1
	if mu == 0 {
		goto X
	}
	bK = fF
	bL = fG
Y:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(g == 13) != 0 {
		goto Z
	}
aa:
	L = bK
	N = bL
	O = db
	P = f
	Q = dc
	R = w
	S = d
	T = dd
	U = de
	V = x
b:
	my = m.G1
	if my == 0 {
		goto ab
	}
	df = L
	dg = N
	dh = O
	di = P
	dj = Q
	dk = R
	dl = S
	dm = T
	dn = U
	do = V
ac:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(g == 14) != 0 {
		goto ad
	}
ae:
	mB = m.G1
	if mB == 0 {
		goto af
	}
	bM = df
	bN = dg
	bO = dh
	aH = di
	bP = c
	bQ = g
	bR = dj
	bS = dk
	bT = dl
	bU = dm
	bV = dn
	bW = do
f:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(bQ == 15) != 0 {
		goto ag
	}
ah:
	mE = m.G1
	if mE == 0 {
		goto ai
	}
	dp = bM
	dq = bN
	bX = bO
	dr = aH
	ds = bP
	dt = bQ
	du = bR
	dv = bS
	dw = bT
	dx = bU
	dy = bV
	dz = bW
g:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(dt == 16) != 0 {
		goto aj
	}
ak:
	mH = m.G1
	if mH == 0 {
		goto al
	}
	m.StepsLeft = b
	return
t:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 44
	fL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(C)))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fV = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = fM
	dB = fW
	aI = fN
	aJ = fO
	dC = fP
	W = fQ
	X = fS
	af = fR
	Y = fT
	Z = fU
	y = fV
	goto u
a:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = v
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = u
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 44
	m.StepsLeft = b
	return
v:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	g = f3
	goto w
x:
	f5 = m.G0
	bY = f5 - 80
	m.G0 = bY
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = dD
	f6 = *(*int32)(unsafe.Add(a, uint32(dD+28)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+16)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+200))))
	aa = f8 & 8
	c = bY
	goto y
z:
	if aa != 0 {
		L = e
		N = aa
		O = aI
		P = aJ
		Q = W
		R = X
		S = af
		T = Y
		U = Z
		V = y
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e+208)))
	if 0 < ga {
		L = e
		N = aa
		O = aI
		P = aJ
		Q = W
		R = X
		S = af
		T = Y
		U = Z
		V = y
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+176)))
	am = *(*int32)(unsafe.Add(a, uint32(e+168)))
	if aK < am {
		L = e
		N = aa
		O = aK
		P = am
		Q = W
		R = X
		S = af
		T = Y
		U = Z
		V = y
		goto b
	}
	if am < aK {
		df = e
		dg = aa
		dh = aK
		di = am
		dj = W
		dk = X
		dl = af
		dm = Y
		dn = Z
		do = y
		goto ac
	}
	bZ = e + 160
	dE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aL = base.B2i32(dE == bZ)
	b0 = dE
	b1 = am
	d = bZ
	goto A
B:
	dF = gb
	goto C
D:
	aM = aL
	A = b0
	b2 = b1
	b3 = W
	b4 = X
	ab = Y
	ac = Z
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = m.G1
	if gc == 0 {
		goto an
	}
	ag = aM
	E = b2
	G = b3
	an = b4
ao:
	gf = m.G1
	if gf == 0 {
		goto ap
	}
	b6 = ag
	ad = an
	ae = ac
aq:
	gh = m.G1
	if gh == 0 {
		goto ar
	}
	b8 = b6
	b9 = ab
as:
	gi = m.G1
	dL = 0
	if base.B2i32(gi == dL)|base.B2i32(g == dL) != 0 {
		goto at
	}
au:
	gk = m.G1
	if gk == 0 {
		goto av
	}
	ca = b8
	ap = b9
aw:
	gl = m.G1
	if gl == 0 {
		goto ax
	}
	dP = ca
	dQ = E
ay:
	cb = dP
	aO = dQ
	aP = ad
	aQ = ap
	aR = ae
h:
	gp = m.G1
	if gp == 0 {
		goto az
	}
	dS = cb
	dT = A
aA:
	dU = dS
	aT = dT
	cc = aO
	aU = G
	aV = aP
	aW = aQ
	ah = aR
	goto E
an:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(A+160))))
	if gd&3 != 2 {
		L = e
		N = aM
		O = A
		P = b2
		Q = b3
		R = b4
		S = d
		T = ab
		U = ac
		V = y
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A+24)))
	dG = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	b5 = dG ^ -1
	ge = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	if b5&ge&10 != 0 {
		L = e
		N = aM
		O = A
		P = dG
		Q = aN
		R = b5
		S = d
		T = ab
		U = ac
		V = y
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A+204)))
	ag = base.B2i32(dH == 0)
	E = dH
	G = aN
	an = b5
	goto ao
ap:
	if ag != 0 {
		cb = ag
		aO = E
		aP = an
		aQ = ab
		aR = ac
		goto h
	}
	if E&3 != 0 {
		bM = e
		bN = ag
		bO = A
		aH = E
		bP = c
		bQ = g
		bR = G
		bS = an
		bT = d
		bU = ab
		bV = ac
		bW = y
		goto f
	}
	gg = *(*int32)(unsafe.Add(a, uint32(E)))
	if gg&31 != 12 {
		bM = e
		bN = ag
		bO = A
		aH = E
		bP = c
		bQ = g
		bR = G
		bS = an
		bT = d
		bU = ab
		bV = ac
		bW = y
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E+16)))
	dJ = dI & -2
	b6 = dJ
	ad = dJ
	ae = dI
	goto aq
ar:
	ao = b6
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = base.B2i32(ao == 18005248)
	if ao == 18005248 {
		ca = ao
		ap = dK
		goto aw
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if b7 != 0 {
		ao = b7
		goto aB
	}
	b8 = b7
	b9 = dK
	goto as
at:
	m.StepsLeft = b - 1
	Fn2295(m, ad, 18005248)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		j = e
		k = b8
		l = A
		n = E
		o = c
		p = G
		q = ad
		r = d
		s = b9
		t = ae
		u = y
		v = 0
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dM = E + 20
	if ae&1 == 0 {
		goto aC
	}
	aq = dM
aD:
	dA = *(*int64)(unsafe.Add(a, uint32(aq)))
	mR = *(*int64)(unsafe.Add(a, uint32(G+32)))
	if dA == mR {
		L = e
		N = ca
		O = A
		P = aq
		Q = G
		R = ad
		S = d
		T = ap
		U = ae
		V = y
		goto b
	}
	gn = base.B2i32(dA != 0)
	if dA != 0 {
		cb = gn
		aO = aq
		aP = ad
		aQ = ap
		aR = ae
		goto h
	}
	ar = aq + 16
	dN = *(*int32)(unsafe.Add(a, uint32(ar)))
	dO = base.B2i32(dN != ar)
	if dN != ar {
		L = e
		N = dO
		O = A
		P = ar
		Q = G
		R = ad
		S = d
		T = ap
		U = ae
		V = y
		goto b
	}
	dP = dO
	dQ = ar
	goto ay
aC:
	gm = *(*int32)(unsafe.Add(a, uint32(dM)))
	aq = gm
	goto aD
az:
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	dR = base.B2i32(d != aS)
	if d != aS {
		aM = dR
		A = aS
		b2 = aO
		b3 = G
		b4 = aP
		ab = aQ
		ac = aR
		goto am
	}
	dS = dR
	dT = aS
	goto aA
F:
	dV = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dV
	aX = dV
	goto G
H:
	dW = 0
	gs = m.G1
	if gs == 2 {
		goto aE
	}
	aY = 16911260
	ce = 31
	dX = dW
aF:
	gA = m.G1
	if gA == 2 {
		goto aG
	}
	dY = dW
aH:
	gH = m.G1
	if gH == 0 {
		goto aI
	}
	cf = dX
aJ:
	gJ = m.G1
	dZ = 0
	if base.B2i32(gJ == dZ)|base.B2i32(dY == dZ) != 0 {
		goto aK
	}
	d1 = aY
aL:
	gM = m.G1
	if gM == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d3 = 1
	gW = m.G1
	if gW == d3 {
		j = e
		k = aX
		l = aT
		n = cc
		o = c
		p = aU
		q = aV
		r = d
		s = aW
		t = ah
		u = y
		v = d3
		goto a
	}
	f = d2
	goto I
aE:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(cd)))
	gy = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	aY = gx
	ce = gy
	dX = gz
	goto aF
aN:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = d0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aY
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = cf
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 12
	d2 = 0
	goto i
aG:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	dY = gG
	goto aH
aI:
	gI = *(*int32)(unsafe.Add(a, _consts[32]))
	cf = gI
	goto aJ
aK:
	d0 = 0
	m.StepsLeft = b - 1
	gK = Fn5826(m, cf, aY, ce, d0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto aN
	}
	d1 = gK
	goto aL
aM:
	d2 = d1
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	goto K
L:
	d4 = 0
	gZ = m.G1
	if gZ == 2 {
		goto aO
	}
	aZ = 16955126
	ci = 4
	d5 = d4
aP:
	g7 = m.G1
	if g7 == 2 {
		goto aQ
	}
	d6 = d4
aR:
	he = m.G1
	if he == 0 {
		goto aS
	}
	cj = d5
aT:
	hg = m.G1
	d7 = 0
	if base.B2i32(hg == d7)|base.B2i32(d6 == d7) != 0 {
		goto aU
	}
	d9 = aZ
aV:
	hj = m.G1
	if hj == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ht = m.G1
	if ht == 1 {
		j = e
		k = aX
		l = aT
		n = f
		o = c
		p = aU
		q = aV
		r = d
		s = aW
		t = ah
		u = y
		v = 2
		goto a
	}
	w = ea
	goto M
aO:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	g5 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	aZ = g4
	ci = g5
	d5 = g6
	goto aP
aX:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = d8
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = cj
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	ea = 0
	goto j
aQ:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	d6 = hd
	goto aR
aS:
	hf = *(*int32)(unsafe.Add(a, _consts[32]))
	cj = hf
	goto aT
aU:
	d8 = 0
	m.StepsLeft = b - 1
	hh = Fn5826(m, cj, aZ, ci, d8)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto aX
	}
	d9 = hh
	goto aV
aW:
	ea = d9
	goto j
N:
	eb = *(*int32)(unsafe.Add(a, uint32(e+168)))
	ec = *(*int32)(unsafe.Add(a, uint32(e+176)))
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ed
	hv = *(*int32)(unsafe.Add(a, uint32(ed+28)))
	ee = e + 232
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ef
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hv
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eb
	a0 = c + 48
	a1 = eb
	a2 = ec
	a3 = ef
	x = ee
	goto O
P:
	eg = 0
	hx = m.G1
	if hx == 2 {
		goto aY
	}
	cl = f
	cm = 16962421
	as = a0
	eh = eg
aZ:
	hG = m.G1
	if hG == 2 {
		goto a0
	}
	ei = eg
a1:
	hN = m.G1
	if hN == 0 {
		goto a2
	}
	co = eh
a3:
	hP = m.G1
	ej = 0
	if base.B2i32(hP == ej)|base.B2i32(ei == ej) != 0 {
		goto a4
	}
	ek = as
a5:
	hS = m.G1
	if hS == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h2 = m.G1
	if h2 == 1 {
		j = e
		k = a0
		l = a1
		n = f
		o = c
		p = a2
		q = w
		r = d
		s = a3
		t = ah
		u = x
		v = 3
		goto a
	}
	em = el
	goto Q
aY:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 16
	hB = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(a4)))
	hD = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	cl = hC
	cm = hD
	as = hE
	eh = hF
	goto aZ
a7:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cl
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = co
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	el = 0
	goto k
a0:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	ei = hM
	goto a1
a2:
	hO = m.G0
	cn = hO - 16
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = as
	co = cn
	goto a3
a4:
	m.StepsLeft = b - 1
	hQ = Fn5714(m, cl, cm, as)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto a7
	}
	ek = hQ
	goto a5
a6:
	m.G0 = co + 16
	el = ek
	goto k
R:
	en = *(*int32)(unsafe.Add(a, uint32(e+160)))
	a6 = base.B2i32(d == en)
	cp = en
	goto S
T:
	eo = h4
	goto U
V:
	ep = a6
	h = cp
	eq = a1
	er = a2
	ai = a3
	es = ah
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = m.G1
	if h5 == 0 {
		goto a9
	}
	a7 = ep
	cq = eq
	aj = er
	z = es
ba:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(g == 4) != 0 {
		goto bb
	}
	eE = a7
bc:
	iG = m.G1
	if iG == 0 {
		goto bd
	}
	ak = eE
	F = cq
be:
	iH = m.G1
	if iH == 0 {
		goto bf
	}
	cv = ak
	ba = aj
	bb = ai
bg:
	iJ = m.G1
	if iJ == 0 {
		goto bh
	}
	cx = cv
bi:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(g == 5) != 0 {
		goto bj
	}
bk:
	iM = m.G1
	if iM == 0 {
		goto bl
	}
	eI = cx
bm:
	iN = m.G1
	if iN == 0 {
		goto bn
	}
	be = eI
	cB = F
	cC = ba
	cD = bb
bo:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(g == 6) != 0 {
		goto bp
	}
	eS = be
bq:
	eT = eS
	eU = cB
	H = cC
	I = cD
br:
	jn = m.G1
	if jn == 0 {
		goto bs
	}
	bh = eT
	cI = eU
bt:
	jo = m.G1
	if bh != 0 {
		goto bu
	}
	eW = 1
bv:
	if eW != 0 {
		goto bw
	}
	cQ = bh
	K = cI
bx:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 8) != 0 {
		goto by
	}
	fb = cQ
bz:
	kv = m.G1
	if kv == 0 {
		goto bA
	}
	bm = fb
bB:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(g == 9) != 0 {
		goto bC
	}
	bF = bm
bD:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(g == 10) != 0 {
		goto bE
	}
	bG = bF
bF:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(g == 11) != 0 {
		goto bG
	}
	c5 = bG
bH:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(g == 12) != 0 {
		goto bI
	}
	fB = c5
bJ:
	mt = m.G1
	if mt == 0 {
		goto bK
	}
	fD = fB
	fE = h
bL:
	fF = fD
	fG = fE
	db = K
	dc = H
	dd = I
	de = z
	goto W
a9:
	et = *(*int32)(unsafe.Add(a, uint32(h+8)))
	eu = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if eu != 0 {
		goto bM
	}
	ev = 16910136
bN:
	ew = h + 24
	h7 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(h7+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ev
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = et
	a7 = c + 32
	cq = et
	aj = ex
	z = ew
	goto ba
bM:
	h6 = *(*int32)(unsafe.Add(a, uint32(eu+8)))
	ev = h6
	goto bN
bb:
	ey = 0
	h9 = m.G1
	if h9 == 2 {
		goto bO
	}
	cr = f
	cs = 16783510
	at = a7
	ez = ey
bP:
	ij = m.G1
	if ij == 2 {
		goto bQ
	}
	eA = ey
bR:
	iq = m.G1
	if iq == 0 {
		goto bS
	}
	cu = ez
bT:
	is = m.G1
	eB = 0
	if base.B2i32(is == eB)|base.B2i32(eA == eB) != 0 {
		goto bU
	}
	eC = at
bV:
	iv = m.G1
	if iv == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iF = m.G1
	if iF == 1 {
		j = a7
		k = h
		l = cq
		n = f
		o = c
		p = aj
		q = w
		r = d
		s = ai
		t = z
		u = x
		v = 4
		goto a
	}
	eE = eD
	goto bc
bO:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(a8)))
	ig = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	cr = ie
	cs = ig
	at = ih
	ez = ii
	goto bP
bX:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cr
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cu
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 16
	eD = 0
	goto l
bQ:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	eA = ip
	goto bR
bS:
	ir = m.G0
	ct = ir - 16
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = at
	cu = ct
	goto bT
bU:
	m.StepsLeft = b - 1
	it = Fn5714(m, cr, cs, at)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto bX
	}
	eC = it
	goto bV
bW:
	m.G0 = cu + 16
	eD = eC
	goto l
bd:
	eF = *(*int32)(unsafe.Add(a, uint32(h+204)))
	ak = base.B2i32(eF == 0)
	F = eF
	goto be
bf:
	if ak != 0 {
		eT = ak
		eU = F
		H = aj
		I = ai
		goto br
	}
	if F&3 != 0 {
		dp = ak
		dq = h
		bX = F
		dr = f
		ds = c
		dt = g
		du = aj
		dv = w
		dw = d
		dx = ai
		dy = z
		dz = x
		goto g
	}
	iI = *(*int32)(unsafe.Add(a, uint32(F)))
	if iI&31 != 12 {
		dp = ak
		dq = h
		bX = F
		dr = f
		ds = c
		dt = g
		du = aj
		dv = w
		dw = d
		dx = ai
		dy = z
		dz = x
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(F+16)))
	eH = eG & -2
	cv = eH
	ba = eG
	bb = eH
	goto bg
bh:
	bc = cv
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == 18005248 {
		eI = bc
		goto bm
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bc+52)))
	if cw != 0 {
		bc = cw
		goto bY
	}
	cx = cw
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn2295(m, bb, 18005248)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = cx
		k = h
		l = F
		n = f
		o = c
		p = ba
		q = w
		r = d
		s = bb
		t = z
		u = x
		v = 5
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	eJ = F + 20
	if ba&1 == 0 {
		goto bZ
	}
	cy = eJ
b0:
	mS = *(*int64)(unsafe.Add(a, uint32(cy)))
	bd = cy + 16
	eK = bd
	eL = -1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = eL + 1
	cA = *(*int32)(unsafe.Add(a, uint32(eK)))
	iP = base.B2i32(bd != cA)
	if bd != cA {
		eK = cA
		eL = cz
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mS
	be = c + 16
	cB = cz
	cC = bd
	cD = iP
	goto bo
bZ:
	iO = *(*int32)(unsafe.Add(a, uint32(eJ)))
	cy = iO
	goto b0
bp:
	eM = 0
	iR = m.G1
	if iR == 2 {
		goto b2
	}
	cE = f
	cF = 16783075
	au = be
	eN = eM
b3:
	i0 = m.G1
	if i0 == 2 {
		goto b4
	}
	eO = eM
b5:
	i7 = m.G1
	if i7 == 0 {
		goto b6
	}
	cH = eN
b7:
	i9 = m.G1
	eP = 0
	if base.B2i32(i9 == eP)|base.B2i32(eO == eP) != 0 {
		goto b8
	}
	eQ = au
b9:
	jc = m.G1
	if jc == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jm = m.G1
	if jm == 1 {
		j = be
		k = h
		l = cB
		n = f
		o = c
		p = cC
		q = w
		r = d
		s = cD
		t = z
		u = x
		v = 6
		goto a
	}
	eS = eR
	goto bq
b2:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 16
	iV = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(bf)))
	iX = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	cE = iW
	cF = iX
	au = iY
	eN = iZ
	goto b3
cb:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cE
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cH
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 16
	eR = 0
	goto m
b4:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	eO = i6
	goto b5
b6:
	i8 = m.G0
	cG = i8 - 16
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = au
	cH = cG
	goto b7
b8:
	m.StepsLeft = b - 1
	ja = Fn5714(m, cE, cF, au)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		goto cb
	}
	eQ = ja
	goto b9
ca:
	m.G0 = cH + 16
	eR = eQ
	goto m
bs:
	eV = *(*int32)(unsafe.Add(a, uint32(h+220)))
	bh = base.B2i32(eV == 0)
	cI = eV
	goto bt
bu:
	eW = jo
	goto bv
bw:
	eX = bh
	av = cI
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = m.G1
	if jp == 0 {
		goto cd
	}
	cJ = eX
ce:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(g == 7) != 0 {
		goto cf
	}
	cO = cJ
cg:
	jX = m.G1
	if jX == 0 {
		goto ch
	}
	e5 = av
ci:
	cQ = cO
	K = e5
	goto bx
cd:
	eY = *(*int32)(unsafe.Add(a, uint32(av+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	cJ = eY
	goto ce
cf:
	eZ = 0
	jr = m.G1
	if jr == 2 {
		goto cj
	}
	cK = f
	cL = 16823401
	aw = c
	e0 = eZ
ck:
	jA = m.G1
	if jA == 2 {
		goto cl
	}
	e1 = eZ
cm:
	jH = m.G1
	if jH == 0 {
		goto cn
	}
	cN = e0
co:
	jJ = m.G1
	e2 = 0
	if base.B2i32(jJ == e2)|base.B2i32(e1 == e2) != 0 {
		goto cp
	}
	e3 = aw
cq:
	jM = m.G1
	if jM == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jW = m.G1
	if jW == 1 {
		j = cJ
		k = h
		l = av
		n = f
		o = c
		p = H
		q = w
		r = d
		s = I
		t = z
		u = x
		v = 7
		goto a
	}
	cO = e4
	goto cg
cj:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 16
	jv = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bi)))
	jx = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	cK = jw
	cL = jx
	aw = jy
	e0 = jz
	goto ck
cs:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cK
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cN
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 16
	e4 = 0
	goto n
cl:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	e1 = jG
	goto cm
cn:
	jI = m.G0
	cM = jI - 16
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = aw
	cN = cM
	goto co
cp:
	m.StepsLeft = b - 1
	jK = Fn5714(m, cK, cL, aw)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto cs
	}
	e3 = jK
	goto cq
cr:
	m.G0 = cN + 16
	e4 = e3
	goto n
ch:
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	if cP != 0 {
		eX = cO
		av = cP
		goto cc
	}
	e5 = cP
	goto ci
by:
	cR = 0
	jZ = m.G1
	if jZ == 2 {
		goto ct
	}
	cS = f
	cT = 16955126
	ax = cR
	e6 = cR
cu:
	j8 = m.G1
	if j8 == 2 {
		goto cv
	}
	e7 = cR
cw:
	kf = m.G1
	if kf == 0 {
		goto cx
	}
	cV = e6
cy:
	kh = m.G1
	e8 = 0
	if base.B2i32(kh == e8)|base.B2i32(e7 == e8) != 0 {
		goto cz
	}
	e9 = ax
cA:
	kk = m.G1
	if kk == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ku = m.G1
	if ku == 1 {
		j = cQ
		k = h
		l = K
		n = f
		o = c
		p = H
		q = w
		r = d
		s = I
		t = z
		u = x
		v = 8
		goto a
	}
	fb = fa
	goto bz
ct:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 16
	j3 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	j5 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cS = j4
	cT = j5
	ax = j6
	e6 = j7
	goto cu
cC:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = 0
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cS
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cV
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 16
	fa = 0
	goto o
cv:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	e7 = ke
	goto cw
cx:
	kg = m.G0
	cU = kg - 16
	m.G0 = cU
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = ax
	cV = cU
	goto cy
cz:
	m.StepsLeft = b - 1
	ki = Fn5714(m, cS, cT, ax)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		goto cC
	}
	e9 = ki
	goto cA
cB:
	m.G0 = cV + 16
	fa = e9
	goto o
bA:
	kw = *(*int32)(unsafe.Add(a, uint32(z)))
	bm = kw
	goto bB
bC:
	fc = 0
	ky = m.G1
	if ky == 2 {
		goto cD
	}
	bn = bm
	cX = -1
	cY = fc
cE:
	kG = m.G1
	if kG == 2 {
		goto cF
	}
	cZ = fc
cG:
	kN = m.G1
	fd = 0
	if base.B2i32(kN == fd)|base.B2i32(cZ == fd) != 0 {
		goto cH
	}
	bp = bn
cI:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(cZ == 1) != 0 {
		goto cJ
	}
	fs = bp
cK:
	lE = m.G1
	if lE == 0 {
		fv = fs
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lO = m.G1
	if lO == 1 {
		j = bm
		k = h
		l = K
		n = f
		o = c
		p = H
		q = w
		r = d
		s = I
		t = z
		u = x
		v = 9
		goto a
	}
	bF = fv
	goto bD
cD:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 12
	kC = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(cW)))
	kE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	bn = kD
	cX = kF
	cY = kE
	goto cE
q:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = fu
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ft
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = cX
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 12
	fv = 0
	goto p
cF:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	cZ = kM
	goto cG
cH:
	bo = 0
	m.StepsLeft = b - 1
	kO = Fn7324(m, bn, cY, cX, bo, bo, bo)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		ft = bn
		fu = bo
		goto q
	}
	bp = kO
	goto cI
cJ:
	bq = 0
	kR = m.G1
	if kR == 2 {
		goto cL
	}
	i = bp
	ay = bq
	fe = bq
	az = bq
cM:
	k0 = m.G1
	if k0 == 2 {
		goto cN
	}
	aA = bq
cO:
	k7 = m.G1
	if k7 != 0 {
		goto cP
	}
	al = base.B2i32(i == 0)
cQ:
	k8 = m.G1
	if k8 == 0 {
		goto cR
	}
	c0 = ay
	bs = al
	bt = az
cS:
	la = m.G1
	if la == 0 {
		goto cT
	}
	c2 = c0
cU:
	lb = m.G1
	fh = 0
	if base.B2i32(lb == fh)|base.B2i32(aA == fh) != 0 {
		goto cV
	}
cW:
	ld = m.G1
	if ld == 0 {
		goto cX
	}
	fi = c2
cY:
	le = m.G1
	if le == 0 {
		goto cZ
	}
	aB = fi
	aC = bs
	aD = bt
c0:
	lh = m.G1
	if aB != 0 {
		goto c1
	}
	fl = 1
c2:
	if fl == 0 {
		bv = i
		aE = aB
		goto d
	}
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(aA == 1) != 0 {
		goto c3
	}
	J = aB
c4:
	ll = m.G1
	if ll == 0 {
		goto c5
	}
c6:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(aA == 2) != 0 {
		goto c7
	}
c8:
	lo = m.G1
	if lo == 0 {
		goto c9
	}
	fo = i
	fp = J
da:
	bv = fo
	aE = fp
d:
	lq = m.G1
	if lq == 0 {
		goto db
	}
	aF = bv
	bw = aE
	bx = aC
	by = aD
e:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(aA == 3) != 0 {
		goto dc
	}
dd:
	lt = m.G1
	if lt == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fr = 1
	lD = m.G1
	if lD == fr {
		ft = bp
		fu = fr
		goto q
	}
	fs = fq
	goto cK
cL:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 16
	kV = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(br)))
	kX = *(*int32)(unsafe.Add(a, uint32(br)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(br)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(br)+4))
	i = kW
	ay = kZ
	fe = kX
	az = kY
	goto cM
c:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = bD
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bz
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bC
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 16
	fq = 0
	goto r
cN:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	aA = k6
	goto cO
cP:
	al = fe
	goto cQ
cR:
	if al != 0 {
		aF = i
		bw = ay
		bx = al
		by = az
		goto e
	}
	if i&3 != 0 {
		aF = i
		bw = ay
		bx = al
		by = az
		goto e
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if k9&31 != 12 {
		aF = i
		bw = ay
		bx = al
		by = az
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i+16)))
	fg = ff & -2
	c0 = fg
	bs = fg
	bt = ff
	goto cS
cT:
	bu = c0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 18011768 {
		fi = bu
		goto cY
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bu+52)))
	if c1 != 0 {
		bu = c1
		goto df
	}
	c2 = c1
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn2295(m, bs, 18011768)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		bz = i
		bA = c2
		bB = bs
		bC = bt
		bD = 0
		goto c
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	fj = i + 20
	if bt&1 == 0 {
		goto dg
	}
	c3 = fj
dh:
	fk = c3 + 4
	lg = *(*int32)(unsafe.Add(a, uint32(fk)))
	aB = lg
	aC = c3
	aD = fk
	goto c0
dg:
	lf = *(*int32)(unsafe.Add(a, uint32(fj)))
	c3 = lf
	goto dh
c1:
	fl = lh
	goto c2
c3:
	m.StepsLeft = b - 1
	lj = Fn7326(m, i)
	a = m.M
	b = m.StepsLeft
	fm = 1
	lk = m.G1
	if lk == fm {
		bz = i
		bA = aB
		bB = aC
		bC = aD
		bD = fm
		goto c
	}
	J = lj
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	if J == 0 {
		bv = i
		aE = J
		goto d
	}
	if J&3 != 0 {
		bv = i
		aE = J
		goto d
	}
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn2743(m, i, J)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		bz = i
		bA = J
		bB = aC
		bC = aD
		bD = 2
		goto c
	}
	goto c8
c9:
	fn = aC + 4
	lp = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = fn
	fp = lp
	goto da
db:
	fq = aE
	goto r
dc:
	m.StepsLeft = b - 1
	Fn2296(m, aF, 16870348)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		bz = aF
		bA = bw
		bB = bx
		bC = by
		bD = 3
		goto c
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	lQ = Fn1383(m, bF, w)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		j = bF
		k = h
		l = K
		n = f
		o = c
		p = H
		q = w
		r = d
		s = I
		t = z
		u = x
		v = 10
		goto a
	}
	bG = lQ
	goto bF
bG:
	m.StepsLeft = b - 1
	lT = Fn5910(m, f, bG)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		j = bG
		k = h
		l = K
		n = f
		o = c
		p = H
		q = w
		r = d
		s = I
		t = z
		u = x
		v = 11
		goto a
	}
	c5 = lT
	goto bH
bI:
	c6 = 0
	lW = m.G1
	if lW == 2 {
		goto di
	}
	c7 = f
	c8 = 16974669
	aG = c6
	fw = c6
dj:
	l6 = m.G1
	if l6 == 2 {
		goto dk
	}
	fx = c6
dl:
	md = m.G1
	if md == 0 {
		goto dm
	}
	da = fw
dn:
	mf = m.G1
	fy = 0
	if base.B2i32(mf == fy)|base.B2i32(fx == fy) != 0 {
		goto do
	}
	fz = aG
dp:
	mi = m.G1
	if mi == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ms = m.G1
	if ms == 1 {
		j = c5
		k = h
		l = K
		n = f
		o = c
		p = H
		q = w
		r = d
		s = I
		t = z
		u = x
		v = 12
		goto a
	}
	fB = fA
	goto bJ
di:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l1 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	l2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	l3 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	c7 = l2
	c8 = l3
	aG = l4
	fw = l5
	goto dj
dr:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = 0
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = c7
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = da
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 16
	fA = 0
	goto s
dk:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	fx = mc
	goto dl
dm:
	me = m.G0
	c9 = me - 16
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = aG
	da = c9
	goto dn
do:
	m.StepsLeft = b - 1
	mg = Fn5714(m, c7, c8, aG)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		goto dr
	}
	fz = mg
	goto dp
dq:
	m.G0 = da + 16
	fA = fz
	goto s
bK:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	fC = base.B2i32(d != bJ)
	if d != bJ {
		ep = fC
		h = bJ
		eq = K
		er = H
		ai = I
		es = z
		goto a8
	}
	fD = fC
	fE = bJ
	goto bL
X:
	mv = *(*int32)(unsafe.Add(a, uint32(x)))
	bK = mv
	bL = c + 68
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6382(m, bK, bL)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		j = bK
		k = bL
		l = db
		n = f
		o = c
		p = dc
		q = w
		r = d
		s = dd
		t = de
		u = x
		v = 13
		goto a
	}
	goto aa
ab:
	m.G0 = c + 80
	m.StepsLeft = b
	return
ad:
	m.StepsLeft = b - 1
	Fn2289(m, 16933239, 0)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		j = df
		k = dg
		l = dh
		n = di
		o = c
		p = dj
		q = dk
		r = dl
		s = dm
		t = dn
		u = do
		v = 14
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn2296(m, aH, 16781987)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		j = bM
		k = bN
		l = bO
		n = aH
		o = bP
		p = bR
		q = bS
		r = bT
		s = bU
		t = bV
		u = bW
		v = 15
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn2296(m, bX, 16781987)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		j = dp
		k = dq
		l = bX
		n = dr
		o = ds
		p = du
		q = dv
		r = dw
		s = dx
		t = dy
		u = dz
		v = 16
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, gU, gV, gW, gX, gY, w, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, Q, H, aQ, aR, I, A, d3, ai, R, d4 int32
	var S, T, cp, U, V, he, hf, hg, hh, hi, hj, hk, d, hl, d5, d6 int32
	var cq, s, hm, d7, aj, bn, hn, bo, d8, d9, ea, bp, bq, ho, eb, hp int32
	var hq, cr, hr, cs, ec, ct, hs, ht, br, bs, hu, hv, ed, hw, ee, E int32
	var aS, W, hx, hy, ak, hz, ef, hA, hB, hC, bt, hD, eg, hE, hF, hG int32
	var hH, hI, al, hJ, hK, hL, hM, hN, hO, cu, aT, aU, cv, cw, eh, hP int32
	var hQ, hR, hS, hT, hU, hV, cx, hW, bu, hX, hY, bv, hZ, ei, ej, h0 int32
	var h1, bw, h2, h3, cy, cz, cA, h4, h5, ek, h6, el, h7, em, en, eo int32
	var ep, eq, h8, h9, ia, ib, ic, id, am, ie, ig, ih, er, ii, cB, ij int32
	var an, es, ik, il, im, et, eu, bx, cC, by, in, ev, c, x, t, u int32
	var bz, cD, ew, X, cE, z, J, F, io, ip, iq, bA, ir, Y, ao, cF int32
	var bB, is, it, iu, aV, iv, cG, ex, cH, iw, ix, ap, bC, iy, ey, iz int32
	var bD, iA, cI, cJ, cK, iB, D, ez, eA, iC, eB, iD, eC, K, cL, iE int32
	var bE, iF, iG, iH, iI, iJ, aW, iK, iL, iM, iN, iO, cM, bF, eD, cN int32
	var eE, iP, iQ, iR, iS, iT, iU, iV, cO, iW, eF, cP, cQ, cR, iX, eG int32
	var iY, iZ, aq, i0, eH, i1, i2, eI, cS, i3, eJ, i4, i5, eK, eL, eM int32
	var i6, i7, i8, i9, ja, jb, aX, jc, jd, je, eN, jf, aY, jg, jh, ar int32
	var eO, ji, eP, jj, eQ, eR, jk, as, eS, jl, eT, jm, cT, aZ, at, jn int32
	var bG, jo, jp, jq, jr, js, cU, jt, ju, jv, a0, eU, eV, jw, jx, jy int32
	var jz, jA, jB, jC, cV, jD, jE, jF, bH, cW, jG, bI, jH, jI, jJ, au int32
	var av, a1, eW, jK, jL, jM, eX, a2, eY, jN, bJ, jO, eZ, jP, jQ, cX int32
	var jR, e0, cY, jS, jT, e1, jU, e2, a3, jV, jW, e3, cZ, jX, jY, e4 int32
	var bK, jZ, e5, e6, e7, j0, j1, j2, j3, j4, j5, c0, j6, j7, j8, e8 int32
	var j9, bL, ka, c1, e9, kb, kc, B, kd, c2, c3, bM, bN, fa, aw, a4 int32
	var L, fb, c4, ke, kf, kg, kh, fc, fd, ax, fe, ff, c5, fg, c6, fh int32
	var fi, bO, c7, fj, bP, fk, fl, fm, c8, ki, fn, fo, kj, c9, da, Z int32
	var bQ, N, O, P, kk, kl, km, aa, kn, ko, kp, kq, kr, ks, kt, fp int32
	var ku, kv, v, fq, kw, kx, db, ky, kz, kA, kB, kC, kD, kE, kF, fr int32
	var kG, fs, kH, dc, kI, ft, kJ, kK, kL, kM, kN, kO, kP, fu, kQ, kR int32
	var kS, fv, kT, ab, kU, fw, fx, a5, a6, kV, kW, kX, bR, kY, fy, kZ int32
	var k0, k1, k2, k3, ay, k4, k5, k6, k7, k8, k9, dd, a7, a8, de, df int32
	var fz, la, lb, lc, ld, le, lf, lg, dg, lh, bS, li, lj, bT, lk, fA int32
	var fB, ll, lm, bU, ln, lo, dh, di, dj, lp, lq, fC, lr, fD, ls, fE int32
	var fF, fG, fH, fI, lt, lu, lv, lw, lx, ly, az, lz, lA, lB, fJ, lC int32
	var dk, lD, lE, bV, lF, dl, lG, fK, dm, dn, fL, lH, a9, lI, lJ, bW int32
	var lK, fM, lL, fN, fO, bX, bY, do, dp, bZ, lM, lN, b0, lO, lP, lQ int32
	var fP, fQ, lR, lS, b1, b2, b3, b4, dq, aA, fR, b5, b6, b7, b8, b9 int32
	var lT, ca, fS, dr, ds, lU, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, lV, fT, lW, lX, lY, lZ, l6, l7, l8, fU, l9, ma, mb, mc int32
	var md, me, mf, fV, mg, mh, fW, fX, dF, mi, fY, fZ, mj, mk, ml, mm int32
	var mn, mo, mp, f0, mq, mr, ms, mt, mu, mv, mw, ac, dG, ba, f1, G int32
	var dH, bb, aB, bc, aC, bd, be, mx, my, ad, mz, bf, mA, mB, mC, mD int32
	var mE, cb, mF, mG, mH, mI, cc, f2, f3, f4, mJ, mK, mL, mM, mN, mO int32
	var mP, f5, mQ, mR, f6, f7, f8, f9, mS, ga, gb, gc, mT, mU, mV, dI int32
	var gd, dJ, dK, dL, ge, gf, dM, mW, gg, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, cd, m5, m6, m7, gh, m8, bg, m9, gi, na, dN, nb, gj, dO, dP int32
	var gk, nc, bh, nd, ne, ce, nf, cf, ng, bi, nh, ni, nj, nk, nl, aD int32
	var nm, nn, no, np, nq, nr, aE, bj, gl, gm, gn, gp, ns, nt, nu, nv int32
	var nw, nx, ny, dQ, nz, gq, gr, dR, gs, cg, gt, bk, nA, nB, nC, ch int32
	var nD, nE, nF, ci, nG, nH, cj, nI, gu, gv, nJ, nK, gw, nL, gx, gy int32
	var nM, gz, nN, nO, nP, gA, ck, nQ, nR, gB, gC, nS, nT, nU, nV, nW int32
	var nX, aF, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, dS, oa int32
	var ob, oc, od, oe, of, og, gD, oh, gE, oi, dT, oj, gF, ok, ol, om int32
	var on, oo, op, oq, gG, or, os, ot, ou, ov, ow, ox, aG, ae, af, ag int32
	var ah, aH, aI, aJ, aK, aL, aM, aN, oy, oz, oA, dU, oB, gH, oC, oD int32
	var oE, oF, oG, aO, oH, oI, oJ, oK, oL, oM, dV, bl, bm, dW, dX, gI int32
	var oN, oO, oP, oQ, oR, oS, oT, dY, oU, cl, oV, oW, cm, oX, gJ, gK int32
	var oY, oZ, cn, o0, o1, dZ, d0, d1, o2, o3, gL, o4, gM, o5, gN, gO int32
	var gP, gQ, gR, o6, o7, o8, o9, pa, pb, aP, pc, pd, pe, gS, pf, gT int32
	var d2, pg, e, f, g, h, i, j, k, l, n, o, p, q, r, ph int32
	var pi, pj, pk, pl, pm, y, pn, po, pp int32
	var co int64
	_ = nJ
	C = 0
	gU = m.G1
	if gU == 2 {
		goto D
	}
	Q = l0
	H = l1
	aQ = l2
	aR = l3
	I = l4
	A = l5
	d3 = C
	ai = C
	R = C
	d4 = C
	S = C
	T = C
	cp = C
	U = C
	V = C
E:
	he = m.G1
	if he == 2 {
		goto F
	}
	d = C
G:
	hl = m.G1
	if hl == 0 {
		goto H
	}
	cq = d3
	s = d4
I:
	hm = m.G1
	if hm == 0 {
		goto J
	}
	aj = cq
	bn = cp
K:
	hn = m.G1
	if hn == 0 {
		goto L
	}
	bp = aj
	bq = bn
M:
	ho = m.G1
	eb = 0
	if base.B2i32(ho == eb)|base.B2i32(d == eb) != 0 {
		goto N
	}
	cr = A
O:
	hr = m.G1
	if hr == 0 {
		E = cr
		aS = bp
		W = bq
		goto b
	}
	cs = cr
	ec = bp
	ct = bq
P:
	hs = m.G1
	if hs == 0 {
		goto Q
	}
	br = cs
	bs = ec
R:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(d == 1) != 0 {
		goto S
	}
	ee = br
T:
	E = ee
	aS = bs
	W = ct
b:
	hx = m.G1
	if hx == 0 {
		goto U
	}
	ak = aS
V:
	hz = m.G1
	if ak != 0 {
		goto W
	}
	ef = 1
X:
	if ef != 0 {
		goto Y
	}
	an = Q
	es = ak
Z:
	ik = m.G1
	if ik == 0 {
		goto aa
	}
	bx = es
	cC = ai
	by = W
ab:
	in = m.G1
	if in == 0 {
		goto ac
	}
	ev = bx
ad:
	c = an
	x = H
	t = I
	u = E
	bz = ev
	cD = cC
	ew = R
	X = S
	cE = T
	z = by
	J = U
	F = V
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = m.G1
	if io == 0 {
		goto af
	}
	bA = ew
ag:
	ir = m.G1
	if ir == 0 {
		goto ah
	}
	Y = cE
ai:
	ao = bz
	cF = cD
	bB = bA
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 4) != 0 {
		goto ak
	}
	aV = cF
al:
	iv = m.G1
	if iv == 0 {
		goto am
	}
	cI = ao
	cJ = aV
	cK = bB
an:
	iB = m.G1
	if iB == 0 {
		aG = c
		ae = x
		af = t
		ag = u
		ah = cI
		aH = cJ
		aI = cK
		aJ = X
		aK = Y
		aL = z
		aM = J
		aN = F
		goto c
	}
	D = cI
	ez = cJ
	eA = cK
ao:
	iC = m.G1
	if iC == 0 {
		goto ap
	}
	K = ez
	cL = eA
aq:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(d == 5) != 0 {
		goto ar
	}
	aY = cL
as:
	jg = m.G1
	if jg == 0 {
		goto at
	}
	aZ = X
	at = Y
au:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 6) != 0 {
		goto av
	}
	bL = J
aw:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(d == 7) != 0 {
		goto ax
	}
	B = F
ay:
	kd = m.G1
	if kd == 0 {
		goto az
	}
	da = D
	Z = K
	bQ = aY
	N = aZ
	O = at
	P = bL
aA:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 8) != 0 {
		goto aB
	}
	aa = da
aC:
	kn = m.G1
	if kn == 0 {
		goto aD
	}
aE:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(d == 9) != 0 {
		goto aF
	}
	ab = bQ
aG:
	kU = m.G1
	if kU == 0 {
		goto aH
	}
	a5 = aa
	a6 = z
aI:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(d == 10) != 0 {
		goto aJ
	}
	bR = x
aK:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
	dk = u
aM:
	lD = m.G1
	if lD == 0 {
		goto aN
	}
	bX = bR
	bY = t
	do = dk
	dp = a5
	bZ = Z
aO:
	lM = m.G1
	if lM == 0 {
		goto aP
	}
	b0 = c
aQ:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(d == 12) != 0 {
		goto aR
	}
	fP = b0
aS:
	fQ = fP
aT:
	lR = m.G1
	if lR == 0 {
		goto aU
	}
	b1 = fQ
	b2 = bX
	b3 = bY
	b4 = do
	dq = dp
	aA = bZ
	fR = ab
	b5 = N
	b6 = O
	b7 = a6
	b8 = P
	b9 = B
aV:
	lT = m.G1
	if lT == 0 {
		goto aW
	}
	dr = dq
	ds = fR
aX:
	lU = m.G1
	if lU == 0 {
		aG = b1
		ae = b2
		af = b3
		ag = b4
		ah = dr
		aH = aA
		aI = ds
		aJ = b5
		aK = b6
		aL = b7
		aM = b8
		aN = b9
		goto c
	}
	dt = b1
	du = b2
	dv = b3
	dw = b4
	dx = dr
	dy = aA
	dz = ds
	dA = b5
	dB = b6
	dC = b7
	dD = b8
	dE = b9
aY:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(d == 13) != 0 {
		goto aZ
	}
a0:
	mw = m.G1
	if mw == 0 {
		goto a1
	}
	ac = dt
	dG = du
	ba = dv
	f1 = dw
	G = dx
	dH = dy
	bb = dz
	aB = dA
	bc = dB
	aC = dC
	bd = dD
	be = dE
a2:
	mx = m.G1
	if mx == 0 {
		goto a3
	}
	ad = f1
a4:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(d == 14) != 0 {
		goto a5
	}
	bg = dH
a6:
	m9 = m.G1
	if m9 == 0 {
		goto a7
	}
	cf = dG
a8:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(d == 15) != 0 {
		goto a9
	}
ba:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(d == 16) != 0 {
		goto bb
	}
bc:
	ox = m.G1
	if ox == 0 {
		goto bd
	}
	aG = ac
	ae = cf
	af = ba
	ag = ad
	ah = G
	aH = bg
	aI = bb
	aJ = aB
	aK = bc
	aL = aC
	aM = bd
	aN = be
c:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(d == 17) != 0 {
		goto be
	}
	dU = aG
bf:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(d == 18) != 0 {
		goto bg
	}
	gT = ah
bh:
	d2 = gT
k:
	pg = m.G1
	if pg == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 60
	gY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(w)))
	g0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	g4 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	g5 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	g6 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	g7 = *(*int32)(unsafe.Add(a, uint32(w)+36))
	g8 = *(*int32)(unsafe.Add(a, uint32(w)+40))
	g9 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	ha = *(*int32)(unsafe.Add(a, uint32(w)+48))
	hb = *(*int32)(unsafe.Add(a, uint32(w)+52))
	hc = *(*int32)(unsafe.Add(a, uint32(w)+56))
	hd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Q = gZ
	H = hd
	aQ = g0
	aR = g1
	I = g2
	A = g3
	d3 = g4
	ai = g5
	R = g7
	d4 = g6
	S = g9
	T = g8
	cp = ha
	U = hb
	V = hc
	goto E
a:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = r
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = q
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 60
	m.StepsLeft = b
	return 0
F:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	d = hk
	goto G
H:
	d5 = m.G0
	d6 = d5 - 48
	m.G0 = d6
	cq = d5
	s = d6
	goto I
J:
	if A != 0 {
		d7 = A & 3
		aj = d7
		bn = d7 - 1
		goto K
	}
	E = 2
	aS = cq
	W = cp
	goto b
L:
	switch bn {
	case 0, 2:
		cs = A
		ec = aj
		ct = bn
		goto P
	default:
	}
	bo = base.B2i32(A&255 == 14)
	if bo == 0 {
		goto bj
	}
	ea = aj
bk:
	bp = ea
	bq = bo
	goto M
bj:
	if aj != 0 {
		E = A
		aS = aj
		W = bo
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	d9 = base.B2i32(d8&31 != 20)
	if d8&31 != 20 {
		E = A
		aS = d9
		W = bo
		goto b
	}
	ea = d9
	goto bk
N:
	m.StepsLeft = b - 1
	hp = Fn4691(m, A)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		e = Q
		f = H
		g = I
		h = A
		i = bp
		j = ai
		k = R
		l = S
		n = T
		o = bq
		p = U
		q = V
		r = 0
		goto a
	}
	cr = hp
	goto O
Q:
	ht = *(*int32)(unsafe.Add(a, _consts[60]))
	br = cs & -4
	bs = ht
	goto R
S:
	m.StepsLeft = b - 1
	hv = Fn6878(m, Q, br, bs, 0)
	a = m.M
	b = m.StepsLeft
	ed = 1
	hw = m.G1
	if hw == ed {
		e = Q
		f = H
		g = I
		h = br
		i = bs
		j = ai
		k = R
		l = S
		n = T
		o = ct
		p = U
		q = V
		r = ed
		goto a
	}
	ee = hv
	goto T
U:
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	ak = hy
	goto V
W:
	ef = hz
	goto X
Y:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 2) != 0 {
		goto bl
	}
	bt = Q
bm:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 3) != 0 {
		goto bn
	}
	cB = ak
bo:
	ij = m.G1
	if ij == 0 {
		d2 = cB
		goto k
	}
	an = bt
	es = cB
	goto Z
bl:
	m.StepsLeft = b - 1
	hB = Fn6205(m, H)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		e = Q
		f = H
		g = I
		h = E
		i = ak
		j = ai
		k = R
		l = S
		n = T
		o = W
		p = U
		q = V
		r = 2
		goto a
	}
	bt = hB
	goto bm
bn:
	eg = 0
	hE = m.G1
	if hE == 2 {
		goto bp
	}
	cu = bt
	aT = aQ
	aU = aR
	cv = I
	cw = E
	eh = eg
bq:
	hP = m.G1
	if hP == 2 {
		goto br
	}
	cx = eg
bs:
	hW = m.G1
	if hW != 0 {
		goto bt
	}
	bu = base.B2i32(0 < aT)
bu:
	hX = m.G1
	if hX == 0 {
		goto bv
	}
	bv = cu
bw:
	hZ = m.G1
	ei = 0
	if base.B2i32(hZ == ei)|base.B2i32(cx == ei) != 0 {
		goto bx
	}
by:
	h1 = m.G1
	if h1 == 0 {
		goto bz
	}
	bw = bv
bA:
	h2 = m.G1
	if h2 == 0 {
		goto bB
	}
	cy = aT
	cz = aU
	cA = bu
bC:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(cx == 1) != 0 {
		goto bD
	}
	el = bw
bE:
	h7 = m.G1
	if h7 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ii = m.G1
	if ii == 1 {
		e = bt
		f = H
		g = I
		h = E
		i = ak
		j = ai
		k = R
		l = S
		n = T
		o = W
		p = U
		q = V
		r = 3
		goto a
	}
	cB = er
	goto bo
bp:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 24
	hI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(al)))
	hK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(al)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(al)+16))
	hO = *(*int32)(unsafe.Add(a, uint32(al)+20))
	cu = hJ
	aT = hK
	aU = hL
	cv = hM
	cw = hN
	eh = hO
	goto bq
m:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = eq
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(am))) = em
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = ep
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 24
	er = 0
	goto l
br:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	cx = hV
	goto bs
bt:
	bu = eh
	goto bu
bv:
	if bu != 0 {
		bw = cu
		goto bA
	}
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = hY
	goto bw
bx:
	ej = 0
	m.StepsLeft = b - 1
	Fn2269(m, bv, 16831472, ej)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		em = bv
		en = aT
		eo = aU
		ep = bu
		eq = ej
		goto m
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	h3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	cy = aT - 1
	cz = aU + 4
	cA = h3
	goto bC
bD:
	m.StepsLeft = b - 1
	h5 = Fn7047(m, cA, bw, cy, cz, cw, cv)
	a = m.M
	b = m.StepsLeft
	ek = 1
	h6 = m.G1
	if h6 == ek {
		em = bw
		en = cy
		eo = cz
		ep = cA
		eq = ek
		goto m
	}
	el = h5
	goto bE
bF:
	er = el
	goto l
aa:
	il = *(*int32)(unsafe.Add(a, uint32(an)))
	im = *(*int32)(unsafe.Add(a, uint32(an+4)))
	et = il + im<<2
	eu = *(*int32)(unsafe.Add(a, uint32(an+8)))
	bx = base.B2i32(uint32(et) <= uint32(eu))
	cC = et
	by = eu
	goto ab
ac:
	if bx != 0 {
		aG = an
		ae = H
		af = I
		ag = E
		ah = bx
		aH = cC
		aI = R
		aJ = S
		aK = T
		aL = by
		aM = U
		aN = V
		goto c
	}
	ev = by
	goto ad
af:
	ip = *(*int32)(unsafe.Add(a, uint32(bz+16)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	bA = iq & 128
	goto ag
ah:
	if bA != 0 {
		b1 = c
		b2 = x
		b3 = t
		b4 = u
		dq = bz
		aA = cD
		fR = bA
		b5 = X
		b6 = cE
		b7 = z
		b8 = J
		b9 = F
		goto aV
	}
	Y = c + 4
	goto ai
ak:
	m.StepsLeft = b - 1
	it = Fn7138(m, c, ao)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		e = c
		f = x
		g = t
		h = u
		i = ao
		j = cF
		k = bB
		l = X
		n = Y
		o = z
		p = J
		q = F
		r = 4
		goto a
	}
	aV = it
	goto al
am:
	if aV != 0 {
		goto bG
	}
	ex = bB
bH:
	cH = ao + 28
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	ix = *(*int32)(unsafe.Add(a, uint32(Y)))
	ap = iw + ix<<2
	if uint32(ap) <= uint32(cH) {
		aG = c
		ae = x
		af = t
		ag = u
		ah = cH
		aH = ap
		aI = ex
		aJ = X
		aK = Y
		aL = z
		aM = J
		aN = F
		goto c
	}
	bC = cH
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	iz = base.B2i32(ey&128 == 0)
	if ey&128 == 0 {
		ao = bC
		cF = ap
		bB = iz
		goto aj
	}
	bD = bC + 28
	iA = base.B2i32(uint32(bD) < uint32(ap))
	if uint32(bD) < uint32(ap) {
		bC = bD
		goto bI
	}
	cI = bD
	cJ = ap
	cK = iA
	goto an
bG:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aV+73))))
	if cG != 0 {
		D = ao
		ez = aV
		eA = cG
		goto ao
	}
	ex = cG
	goto bH
ap:
	eB = *(*int32)(unsafe.Add(a, uint32(D+8)))
	iD = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(iD+32)))
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	K = eB
	cL = eC
	goto aq
ar:
	bE = 0
	iF = m.G1
	if iF == 2 {
		goto bJ
	}
	cM = 16956767
	bF = s
	eD = bE
	cN = bE
	eE = bE
bK:
	iP = m.G1
	if iP == 2 {
		goto bL
	}
	cO = bE
bM:
	iW = m.G1
	if iW == 0 {
		goto bN
	}
	cQ = eD
	cR = eE
bO:
	iX = m.G1
	eG = 0
	if base.B2i32(iX == eG)|base.B2i32(cO == eG) != 0 {
		goto bP
	}
	aq = cQ
bQ:
	i0 = m.G1
	if i0 == 0 {
		goto bR
	}
	cS = cN
bS:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(cO == 1) != 0 {
		goto bT
	}
bU:
	i5 = m.G1
	if i5 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jf = m.G1
	if jf == 1 {
		e = c
		f = x
		g = t
		h = u
		i = D
		j = K
		k = cL
		l = X
		n = Y
		o = z
		p = J
		q = F
		r = 5
		goto a
	}
	aY = eN
	goto as
bJ:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 20
	iJ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(aW)))
	iL = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cM = iK
	bF = iO
	eD = iL
	cN = iM
	eE = iN
	goto bK
o:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = eM
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cM
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = cR
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 20
	eN = 0
	goto n
bL:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cO = iV
	goto bM
bN:
	eF = m.G0
	cP = eF - 16
	m.G0 = cP
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bF
	cQ = eF
	cR = cP
	goto bO
bP:
	m.StepsLeft = b - 1
	iY = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		eK = cQ
		eL = cN
		eM = 0
		goto o
	}
	aq = iY
	goto bQ
bR:
	eH = aq + 16
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if i1&32 != 0 {
		goto bW
	}
	eI = eH
bX:
	cS = eI
	goto bS
bW:
	i2 = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = i2
	goto bX
bT:
	m.StepsLeft = b - 1
	Fn5719(m, aq, cS, cM, bF)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	i4 = m.G1
	if i4 == eJ {
		eK = aq
		eL = cS
		eM = eJ
		goto o
	}
	goto bU
bV:
	m.G0 = cR + 16
	eN = aq
	goto n
at:
	jh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(jh+28)))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ar == 0 {
		goto p
	}
	if ar&3 != 0 {
		goto p
	}
	if eO&31 == 5 {
		eQ = ar
		goto bY
	}
p:
	if eO&8192 != 0 {
		goto bZ
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ar+20)))
	eP = ji
b0:
	jj = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = jj
bY:
	eR = *(*int32)(unsafe.Add(a, uint32(K+4)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(eR+84))))
	if jk&64 != 0 {
		cT = 2
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(eR+28)))
	eS = *(*int32)(unsafe.Add(a, uint32(as)))
	if as == 0 {
		goto r
	}
	if as&3 != 0 {
		goto r
	}
	if eS&31 == 5 {
		cT = as
		goto q
	}
r:
	if eS&8192 != 0 {
		goto b1
	}
	jl = *(*int32)(unsafe.Add(a, uint32(as+20)))
	eT = jl
b2:
	jm = *(*int32)(unsafe.Add(a, uint32(eT+4)))
	cT = jm
q:
	aZ = cT
	at = eQ
	goto au
bZ:
	eP = ar + 12
	goto b0
b1:
	eT = as + 12
	goto b2
av:
	bG = 0
	jo = m.G1
	if jo == 2 {
		goto b3
	}
	a0 = D
	eU = bG
	eV = bG
b4:
	jw = m.G1
	if jw == 2 {
		goto b5
	}
	cV = bG
b6:
	jD = m.G1
	if jD == 0 {
		goto b7
	}
	bH = eU
	cW = eV
b8:
	jG = m.G1
	if jG == 0 {
		goto b9
	}
	au = a0
	av = bH
	a1 = cW
	eW = bG
ca:
	jK = m.G1
	if jK == 0 {
		goto cb
	}
	a2 = av
	eY = eW
cc:
	jN = m.G1
	if jN == 0 {
		goto cd
	}
	bJ = au
ce:
	jO = m.G1
	eZ = 0
	if base.B2i32(jO == eZ)|base.B2i32(cV == eZ) != 0 {
		goto cf
	}
	cX = a2
cg:
	jR = m.G1
	if jR == 0 {
		a3 = cX
		goto s
	}
	e0 = bJ
	cY = cX
ch:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(cV == 1) != 0 {
		goto ci
	}
	e2 = cY
cj:
	a3 = e2
s:
	jV = m.G1
	if jV == 0 {
		goto ck
	}
	e3 = a3
cl:
	cZ = e3
cm:
	jX = m.G1
	if jX == 0 {
		goto cn
	}
	e4 = cZ
co:
	bK = e4
f:
	jZ = m.G1
	if jZ == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j9 = m.G1
	if j9 == 1 {
		e = c
		f = x
		g = t
		h = u
		i = D
		j = K
		k = aY
		l = aZ
		n = at
		o = z
		p = J
		q = F
		r = 6
		goto a
	}
	bL = e8
	goto aw
b3:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 12
	js = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(cU)))
	ju = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	a0 = jt
	eU = ju
	eV = jv
	goto b4
u:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = e7
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = e5
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = a1
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 12
	e8 = 0
	goto t
b5:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	cV = jC
	goto b6
b7:
	jE = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	bH = 0
	cW = jF & 128
	goto b8
b9:
	if cW != 0 {
		bK = bH
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	jH = base.B2i32(bI == 0)
	if bI == 0 {
		bK = bH
		goto f
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	jJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	au = jJ
	av = jI
	a1 = bI
	eW = jH
	goto ca
cb:
	if au != 0 {
		eX = *(*int32)(unsafe.Add(a, uint32(av)))
		a2 = eX
		eY = base.B2i32(eX == au)
		goto cc
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(av+84))))
	if jL&31 == 0 {
		cZ = av
		goto cm
	}
	jM = *(*int32)(unsafe.Add(a, uint32(av+36)))
	a3 = jM
	goto s
cd:
	if eY != 0 {
		e0 = au
		cY = a2
		goto ch
	}
	bJ = (au - a2) >> 2
	goto ce
cf:
	m.StepsLeft = b - 1
	jP = Fn3949(m, a1, bJ)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		e5 = bJ
		e6 = a2
		e7 = 0
		goto u
	}
	cX = jP
	goto cg
ci:
	m.StepsLeft = b - 1
	jT = Fn3948(m, a1, 0)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	jU = m.G1
	if jU == e1 {
		e5 = e0
		e6 = cY
		e7 = e1
		goto u
	}
	e2 = jT
	goto cj
ck:
	if a3 != 0 {
		bK = a3
		goto f
	}
	jW = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	e3 = jW
	goto cl
cn:
	jY = *(*int32)(unsafe.Add(a, uint32(cZ+36)))
	e4 = jY
	goto co
cp:
	e8 = bK
	goto t
ax:
	c1 = 2
	e9 = 0
	m.StepsLeft = b - 1
	kb = Fn3930(m, c1, aY, at, aZ, bL, K, e9, c1, e9, c1)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		e = c
		f = x
		g = t
		h = u
		i = D
		j = K
		k = aY
		l = aZ
		n = at
		o = z
		p = bL
		q = F
		r = 7
		goto a
	}
	B = kb
	goto ay
az:
	c2 = 2
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = c2
	c3 = 4
	bM = *(*int32)(unsafe.Add(a, uint32(z+c3)))
	bN = *(*int32)(unsafe.Add(a, uint32(B+c3)))
	fa = 8
	aw = *(*int32)(unsafe.Add(a, uint32(bN+fa)))
	a4 = bM + aw<<(uint(c2)%32)
	L = *(*int32)(unsafe.Add(a, uint32(c+fa)))
	fb = 28
	c4 = L - fb
	ke = *(*int32)(unsafe.Add(a, uint32(bN+c3)))
	if uint32(c4) <= uint32(a4+ke<<(uint(c2)%32)+fb) {
		dt = c
		du = x
		dv = t
		dw = u
		dx = D
		dy = bN
		dz = bM
		dA = aw
		dB = at
		dC = z
		dD = L
		dE = B
		goto aY
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bN)))
	kg = *(*int32)(unsafe.Add(a, uint32(D+16)))
	kh = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if aw <= 0 {
		goto v
	}
	fc = aw & 7
	fd = 0
	if 8 <= uint32(aw) {
		goto cq
	}
	fg = fd
cr:
	c6 = bM + fg<<2
	fh = fc
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = 2
	fi = fh - 1
	if fi != 0 {
		c6 = c6 + 4
		fh = fi
		goto cs
	}
v:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO
	c7 = 8
	fj = a4 + c7
	*(*int32)(unsafe.Add(a, uint32(fj))) = 572653601
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = kg | 1
	*(*int64)(unsafe.Add(a, uint32(L-c7))) = 0
	*(*int32)(unsafe.Add(a, uint32(c4))) = kf
	bP = 12
	*(*int32)(unsafe.Add(a, uint32(L-bP))) = fj
	*(*int32)(unsafe.Add(a, uint32(L-20))) = B
	*(*int32)(unsafe.Add(a, uint32(L-24))) = a4 + bP
	fk = 16
	*(*int32)(unsafe.Add(a, uint32(L-fk))) = kh
	*(*int32)(unsafe.Add(a, uint32(c+c7))) = c4
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 10
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bO
	fl = *(*int32)(unsafe.Add(a, uint32(c+bP)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(c+28)))
	c8 = *(*int32)(unsafe.Add(a, uint32(fm+fk)))
	ki = *(*int32)(unsafe.Add(a, uint32(c8+44)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+bP)))
	fo = base.B2i32(ki != fn)
	if fo == bO {
		goto ct
	}
	c9 = bO
cu:
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = c9
	da = c9
	Z = fn
	bQ = fo
	N = fl
	O = c8
	P = L
	goto aA
cq:
	ax = bM
	fe = fd
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ax))) = co
	*(*int64)(unsafe.Add(a, uint32(ax+24))) = co
	*(*int64)(unsafe.Add(a, uint32(ax+16))) = co
	ff = 8
	*(*int64)(unsafe.Add(a, uint32(ax+ff))) = co
	c5 = fe + ff
	if aw&2147483640 != c5 {
		ax = ax + 32
		fe = c5
		goto cv
	}
	if fc == 0 {
		goto v
	}
	fg = c5
	goto cr
ct:
	kj = *(*int32)(unsafe.Add(a, uint32(c8+48)))
	c9 = kj
	goto cu
aB:
	m.StepsLeft = b - 1
	kl = Fn2867(m, 24600)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		e = c
		f = x
		g = t
		h = u
		i = da
		j = Z
		k = bQ
		l = N
		n = O
		o = z
		p = P
		q = B
		r = 8
		goto a
	}
	aa = kl
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[62]))) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aa
	goto aE
aF:
	kp = m.G1
	if kp == 2 {
		goto cw
	}
	v = aa
	fq = 0
cx:
	kw = m.G0
	kx = m.G1
	if kx != 0 {
		goto cy
	}
	db = kw
cz:
	ky = m.G1
	kz = m.G1
	if kz == 2 {
		goto cA
	}
	fr = 0
cB:
	if base.B2i32(ky == 0)|base.B2i32(fr == 0) != 0 {
		goto cC
	}
	ft = v
cD:
	kJ = m.G1
	if kJ == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kT = m.G1
	if kT == 1 {
		e = c
		f = x
		g = t
		h = u
		i = aa
		j = Z
		k = bQ
		l = N
		n = O
		o = z
		p = P
		q = B
		r = 9
		goto a
	}
	ab = fv
	goto aG
cF:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = 0
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = v
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = db
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 8
	fv = 0
	goto w
cw:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 8
	kt = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(fp)))
	kv = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	v = ku
	fq = kv
	goto cx
cy:
	db = fq
	goto cz
cA:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	fr = kF
	goto cB
cC:
	kG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	switch kG {
	case 0:
		goto cG
	case 1:
		goto cH
	default:
	case 3:
		goto cI
	}
	m.StepsLeft = b - 1
	Fn8019(m, 16944970, 16885197, 108, 16836918)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	kI = m.G1
	if kI == 1 {
		goto cF
	}
	ft = dc
	goto cD
cG:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63]))) = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = v
	*(*int32)(unsafe.Add(a, uint32(v+4))) = v + 24584
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 8
	*(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[65]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[66])) = v
	m.StepsLeft = b - 1
	Fn8141(m, v)
	a = m.M
	b = m.StepsLeft
	dc = -1
	goto g
cI:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = 2
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	dc = kH
	goto g
cH:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = 2
	fs = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = fs
	dc = fs
	goto g
cE:
	m.G0 = db
	fv = ft
	goto w
aH:
	if ab != 0 {
		ac = c
		dG = x
		ba = t
		f1 = u
		G = aa
		dH = Z
		bb = ab
		aB = N
		bc = O
		aC = z
		bd = P
		be = B
		goto a2
	}
	fw = c + 12
	fx = s + 16
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	a5 = fw
	a6 = fx
	goto aI
aJ:
	m.StepsLeft = b - 1
	kW = Fn6205(m, x)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		e = c
		f = x
		g = t
		h = u
		i = a5
		j = Z
		k = ab
		l = N
		n = O
		o = a6
		p = P
		q = B
		r = 10
		goto a
	}
	bR = kW
	goto aK
aL:
	fy = 0
	kZ = m.G1
	if kZ == 2 {
		goto cJ
	}
	dd = bR
	a7 = aQ
	a8 = aR
	de = t
	df = u
	fz = fy
cK:
	la = m.G1
	if la == 2 {
		goto cL
	}
	dg = fy
cM:
	lh = m.G1
	if lh != 0 {
		goto cN
	}
	bS = base.B2i32(0 < a7)
cO:
	li = m.G1
	if li == 0 {
		goto cP
	}
	bT = dd
cQ:
	lk = m.G1
	fA = 0
	if base.B2i32(lk == fA)|base.B2i32(dg == fA) != 0 {
		goto cR
	}
cS:
	lm = m.G1
	if lm == 0 {
		goto cT
	}
	bU = bT
cU:
	ln = m.G1
	if ln == 0 {
		goto cV
	}
	dh = a7
	di = a8
	dj = bS
cW:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(dg == 1) != 0 {
		goto cX
	}
	fD = bU
cY:
	ls = m.G1
	if ls == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lC = m.G1
	if lC == 1 {
		e = c
		f = bR
		g = t
		h = u
		i = a5
		j = Z
		k = ab
		l = N
		n = O
		o = a6
		p = P
		q = B
		r = 11
		goto a
	}
	dk = fJ
	goto aM
cJ:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 24
	k3 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	k5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	dd = k4
	a7 = k5
	a8 = k6
	de = k7
	df = k8
	fz = k9
	goto cK
y:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = fI
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(az))) = fE
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = fF
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = fG
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = fH
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 24
	fJ = 0
	goto x
cL:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	dg = lg
	goto cM
cN:
	bS = fz
	goto cO
cP:
	if bS != 0 {
		bU = dd
		goto cU
	}
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = lj
	goto cQ
cR:
	fB = 0
	m.StepsLeft = b - 1
	Fn2269(m, bT, 16831472, fB)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		fE = bT
		fF = a7
		fG = a8
		fH = bS
		fI = fB
		goto y
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	lo = *(*int32)(unsafe.Add(a, uint32(a8)))
	dh = a7 - 1
	di = a8 + 4
	dj = lo
	goto cW
cX:
	m.StepsLeft = b - 1
	lq = Fn7047(m, dj, bU, dh, di, df, de)
	a = m.M
	b = m.StepsLeft
	fC = 1
	lr = m.G1
	if lr == fC {
		fE = bU
		fF = dh
		fG = di
		fH = dj
		fI = fC
		goto y
	}
	fD = lq
	goto cY
cZ:
	fJ = fD
	goto x
aN:
	lE = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(a5))) = lE
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = dk
	bV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	lF = m.G0
	dl = lF - 16
	m.G0 = dl
	if bV == 0 {
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, _consts[30]))
	if lG != 0 {
		goto c0
	}
	m.StepsLeft = b - 1
	Fn8128(m, bV)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = dl + 16
	fM = c + 8
	lL = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bX = base.B2i32(fN&(fO^-1) == 0)
	bY = lL
	do = fN
	dp = fO
	bZ = fM
	goto aO
c0:
	fK = *(*int32)(unsafe.Add(a, _consts[41]))
	if fK == 0 {
		goto c1
	}
	a9 = fK
c2:
	if a9 == 0 {
		bW = a9
		goto d
	}
	lI = *(*int32)(unsafe.Add(a, _consts[43]))
	if lI != 0 {
		bW = a9
		goto d
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(a9+328)))
	m.StepsLeft = b - 1
	Fn2813(m, lJ, bV)
	a = m.M
	b = m.StepsLeft
	goto h
d:
	m.StepsLeft = b - 1
	lK = Fn2724(m, bW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, lK, bV)
	a = m.M
	b = m.StepsLeft
	goto h
c1:
	dm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = dm
	dn = 0
	if dm == dn {
		bW = dn
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	if fL == 0 {
		bW = dn
		goto d
	}
	lH = *(*int32)(unsafe.Add(a, uint32(fL+12)))
	a9 = lH
	goto c2
aP:
	if bX != 0 {
		fQ = c
		goto aT
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	b0 = lN
	goto aQ
aR:
	m.StepsLeft = b - 1
	lP = Fn6286(m, b0, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		e = b0
		f = bX
		g = bY
		h = do
		i = dp
		j = bZ
		k = ab
		l = N
		n = O
		o = a6
		p = P
		q = B
		r = 12
		goto a
	}
	fP = lP
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 28
	lS = *(*int32)(unsafe.Add(a, uint32(s)+44))
	d2 = lS
	goto k
aW:
	ca = dq + 28
	fS = base.B2i32(uint32(ca) < uint32(aA))
	if uint32(ca) < uint32(aA) {
		c = b1
		x = b2
		t = b3
		u = b4
		bz = ca
		cD = aA
		ew = fS
		X = b5
		cE = b6
		z = b7
		J = b8
		F = b9
		goto ae
	}
	dr = ca
	ds = fS
	goto aX
aZ:
	fT = 0
	lW = m.G1
	if lW == 2 {
		goto c3
	}
	fU = fT
c4:
	l9 = m.G1
	if l9 == 2 {
		goto c5
	}
	fV = fT
c6:
	mg = m.G1
	if mg == 0 {
		goto c7
	}
	dF = fU
c8:
	mi = m.G1
	fY = 0
	if base.B2i32(mi == fY)|base.B2i32(fV == fY) != 0 {
		goto c9
	}
da:
	mk = m.G1
	if mk == 0 {
		goto db
	}
dc:
	mv = m.G1
	if mv == 1 {
		e = dt
		f = du
		g = dv
		h = dw
		i = dx
		j = dy
		k = dz
		l = dA
		n = dB
		o = dC
		p = dD
		q = dE
		r = 13
		goto a
	}
	goto a0
c3:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	fU = l8
	goto c4
dd:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	f0 = 4
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + f0
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = dF
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + f0
	goto dc
c5:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	fV = mf
	goto c6
c7:
	mh = m.G0
	fW = mh - 16
	m.G0 = fW
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = fX
	dF = fX
	goto c8
c9:
	fZ = 1
	m.StepsLeft = b - 1
	Fn6871(m, dF, fZ)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == fZ {
		goto dd
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	my = *(*int32)(unsafe.Add(a, uint32(s)+40))
	ad = my
	goto a4
a5:
	bf = 0
	mA = m.G1
	if mA == 2 {
		goto de
	}
	cc = ad
	f2 = bf
	f3 = bf
	f4 = bf
df:
	mJ = m.G1
	if mJ == 2 {
		goto dg
	}
	f5 = bf
dh:
	mQ = m.G1
	mR = m.G1
	if mR != 0 {
		goto di
	}
	f6 = 12
	f7 = *(*int32)(unsafe.Add(a, uint32(cc+f6)))
	f8 = 16
	f9 = f7 + f8
	mS = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb+f8)))
	mT = *(*int32)(unsafe.Add(a, uint32(gc+44)))
	mU = *(*int32)(unsafe.Add(a, uint32(gb+f6)))
	if mT == mU {
		goto dj
	}
	dI = ga
dk:
	gd = *(*int32)(unsafe.Add(a, uint32(f7+20)))
	dJ = mS
	dK = gd
	dL = dI
	ge = base.B2i32(dI == gd)
dl:
	if ge != 0 {
		goto dm
	}
	gf = 1
dn:
	dM = 0
	mW = m.G1
	if base.B2i32(mW == dM)|base.B2i32(f5 == dM) != 0 {
		goto do
	}
	gg = dM
dp:
	if gg != 0 {
		goto dq
	}
dr:
	mY = m.G1
	if mY == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m8 = m.G1
	if m8 == 1 {
		e = ac
		f = dG
		g = ba
		h = ad
		i = G
		j = dH
		k = bb
		l = aB
		n = bc
		o = aC
		p = bd
		q = be
		r = 14
		goto a
	}
	bg = gh
	goto a6
de:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 16
	mE = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(cb)))
	mG = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = mF
	f2 = mI
	f3 = mG
	f4 = mH
	goto df
dt:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = 0
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = dJ
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 16
	gh = 0
	goto z
dg:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	f5 = mP
	goto dh
di:
	dJ = f2
	dK = f3
	dL = f4
	ge = bf
	goto dl
dj:
	mV = *(*int32)(unsafe.Add(a, uint32(gc+48)))
	dI = mV
	goto dk
dm:
	gf = mQ
	goto dn
do:
	gg = gf
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn7364(m, dK, dL)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		goto dt
	}
	goto dr
ds:
	gh = dJ
	goto z
a7:
	gi = ad + 12
	*(*int32)(unsafe.Add(a, uint32(gi))) = aB
	na = m.G0
	dN = na - 16
	m.G0 = dN
	if G == 0 {
		goto i
	}
	nb = *(*int32)(unsafe.Add(a, _consts[30]))
	if nb != 0 {
		goto du
	}
	m.StepsLeft = b - 1
	Fn8128(m, G)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = dN + 16
	cf = gi
	goto a8
du:
	gj = *(*int32)(unsafe.Add(a, _consts[41]))
	if gj == 0 {
		goto dv
	}
	bh = gj
dw:
	if bh == 0 {
		ce = bh
		goto e
	}
	nd = *(*int32)(unsafe.Add(a, _consts[43]))
	if nd != 0 {
		ce = bh
		goto e
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bh+328)))
	m.StepsLeft = b - 1
	Fn2813(m, ne, G)
	a = m.M
	b = m.StepsLeft
	goto i
e:
	m.StepsLeft = b - 1
	nf = Fn2724(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, nf, G)
	a = m.M
	b = m.StepsLeft
	goto i
dv:
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = dO
	dP = 0
	if dO == dP {
		ce = dP
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(dO+28)))
	if gk == 0 {
		ce = dP
		goto e
	}
	nc = *(*int32)(unsafe.Add(a, uint32(gk+12)))
	bh = nc
	goto dw
a9:
	bi = 0
	nh = m.G1
	if nh == 2 {
		goto dx
	}
	aE = ac
	bj = aC
	gl = bi
	gm = bi
	gn = bi
	gp = bi
dy:
	ns = m.G1
	if ns == 2 {
		goto dz
	}
	dQ = bi
dA:
	nz = m.G1
	if nz == 0 {
		goto dB
	}
	dR = gl
	gs = gn
	cg = gp
dC:
	gt = gm
	bk = gs
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = m.G1
	if nA == 0 {
		goto dE
	}
	ch = gt
dF:
	nD = m.G1
	if nD == 0 {
		goto dG
	}
	ci = ch
dH:
	nG = m.G1
	if nG == 0 {
		goto dI
	}
	cj = ci
dJ:
	nI = m.G1
	gu = 0
	if base.B2i32(nI == gu)|base.B2i32(dQ == gu) != 0 {
		goto dK
	}
dL:
	gw = cj
dM:
	nL = m.G1
	if nL == 0 {
		goto dN
	}
	gy = gw
dO:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(dQ == 1) != 0 {
		goto dP
	}
dQ:
	nO = m.G1
	if nO == 0 {
		goto dR
	}
	gA = bk
dS:
	ck = gA
dT:
	nQ = m.G1
	if nQ == 0 {
		goto dU
	}
j:
	n1 = m.G1
	if n1 == 1 {
		e = ac
		f = cf
		g = ba
		h = ad
		i = G
		j = bg
		k = bb
		l = aB
		n = bc
		o = aC
		p = bd
		q = be
		r = 15
		goto a
	}
	goto ba
dx:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 24
	nl = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(aD)))
	nn = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	no = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	np = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	nr = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	aE = nm
	bj = nn
	gl = nr
	gm = no
	gn = np
	gp = nq
	goto dy
A:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = gC
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = gB
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = dR
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 24
	goto j
dz:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 4
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	dQ = ny
	goto dA
dB:
	gq = aE + 8
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if gr == bj {
		goto j
	}
	dR = aE + 20
	gs = gr
	cg = gq
	goto dC
dE:
	nB = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	ch = base.B2i32(nC&2147418113 == 1431633921)
	goto dF
dG:
	if ch != 0 {
		gy = ch
		goto dO
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	nF = *(*int32)(unsafe.Add(a, uint32(dR)))
	ci = base.B2i32(nE&(nF^-1) == 0)
	goto dH
dI:
	if ci != 0 {
		gw = ci
		goto dM
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	cj = nH
	goto dJ
dK:
	gv = 0
	m.StepsLeft = b - 1
	nJ = Fn6286(m, cj, gv)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		gB = cj
		gC = gv
		goto A
	}
	goto dL
dN:
	gx = bk + 28
	*(*int32)(unsafe.Add(a, uint32(cg))) = gx
	ck = gx
	goto dT
dP:
	m.StepsLeft = b - 1
	Fn7060(m)
	a = m.M
	b = m.StepsLeft
	gz = 1
	nN = m.G1
	if nN == gz {
		gB = gy
		gC = gz
		goto A
	}
	goto dQ
dR:
	nP = *(*int32)(unsafe.Add(a, uint32(cg)))
	gA = nP
	goto dS
dU:
	nR = base.B2i32(bj != ck)
	if bj != ck {
		gt = nR
		bk = ck
		goto dD
	}
	goto j
bb:
	n3 = m.G1
	if n3 == 2 {
		goto dV
	}
	dS = ac
dW:
	oa = m.G1
	if oa == 2 {
		goto dX
	}
	gD = 0
dY:
	oh = m.G1
	if oh == 0 {
		goto dZ
	}
	dT = dS
d0:
	oj = m.G1
	gF = 0
	if base.B2i32(oj == gF)|base.B2i32(gD == gF) != 0 {
		goto d1
	}
d2:
	ol = m.G1
	if ol == 0 {
		goto d3
	}
d4:
	ow = m.G1
	if ow == 1 {
		e = ac
		f = cf
		g = ba
		h = ad
		i = G
		j = bg
		k = bb
		l = aB
		n = bc
		o = aC
		p = bd
		q = be
		r = 16
		goto a
	}
	goto bc
dV:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	dS = n9
	goto dW
d5:
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(on))) = 0
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	gG = 4
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + gG
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = dT
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + gG
	goto d4
dX:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 4
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	gD = og
	goto dY
dZ:
	gE = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	*(*int32)(unsafe.Add(a, uint32(gE+16))) = bg
	oi = *(*int32)(unsafe.Add(a, uint32(gE+8)))
	dT = oi
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn7931(m, dT)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		goto d5
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	oz = Fn6205(m, ae)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		e = aG
		f = ae
		g = af
		h = ag
		i = ah
		j = aH
		k = aI
		l = aJ
		n = aK
		o = aL
		p = aM
		q = aN
		r = 17
		goto a
	}
	dU = oz
	goto bf
bg:
	gH = 0
	oC = m.G1
	if oC == 2 {
		goto d6
	}
	dV = dU
	bl = aQ
	bm = aR
	dW = af
	dX = ag
	gI = gH
d7:
	oN = m.G1
	if oN == 2 {
		goto d8
	}
	dY = gH
d9:
	oU = m.G1
	if oU != 0 {
		goto ea
	}
	cl = base.B2i32(0 < bl)
eb:
	oV = m.G1
	if oV == 0 {
		goto ec
	}
	cm = dV
ed:
	oX = m.G1
	gJ = 0
	if base.B2i32(oX == gJ)|base.B2i32(dY == gJ) != 0 {
		goto ee
	}
ef:
	oZ = m.G1
	if oZ == 0 {
		goto eg
	}
	cn = cm
eh:
	o0 = m.G1
	if o0 == 0 {
		goto ei
	}
	dZ = bl
	d0 = bm
	d1 = cl
ej:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(dY == 1) != 0 {
		goto ek
	}
	gM = cn
el:
	o5 = m.G1
	if o5 == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	pf = m.G1
	if pf == 1 {
		e = dU
		f = ae
		g = af
		h = ag
		i = ah
		j = aH
		k = aI
		l = aJ
		n = aK
		o = aL
		p = aM
		q = aN
		r = 18
		goto a
	}
	gT = gS
	goto bh
d6:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 24
	oG = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(oG)))
	oH = *(*int32)(unsafe.Add(a, uint32(aO)))
	oI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	oK = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	oL = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	dV = oH
	bl = oI
	bm = oJ
	dW = oK
	dX = oL
	gI = oM
	goto d7
C:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = gR
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = gN
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = gO
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = gQ
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 24
	gS = 0
	goto B
d8:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	dY = oT
	goto d9
ea:
	cl = gI
	goto eb
ec:
	if cl != 0 {
		cn = dV
		goto eh
	}
	oW = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = oW
	goto ed
ee:
	gK = 0
	m.StepsLeft = b - 1
	Fn2269(m, cm, 16831472, gK)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		gN = cm
		gO = bl
		gP = bm
		gQ = cl
		gR = gK
		goto C
	}
	goto ef
eg:
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	o1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	dZ = bl - 1
	d0 = bm + 4
	d1 = o1
	goto ej
ek:
	m.StepsLeft = b - 1
	o3 = Fn7047(m, d1, cn, dZ, d0, dX, dW)
	a = m.M
	b = m.StepsLeft
	gL = 1
	o4 = m.G1
	if o4 == gL {
		gN = cn
		gO = dZ
		gP = d0
		gQ = d1
		gR = gL
		goto C
	}
	gM = o3
	goto el
em:
	gS = gM
	goto B
bi:
	m.G0 = s + 48
	m.StepsLeft = b
	return d2
}
func Fn7155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dH = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn2269(m, al, 16831525, b7)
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
	d4 = Fn2739(m, am, 8, 40)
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
	ej = Fn6212(m, 16800939, 28)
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
	en = Fn6218(m, O)
	a = m.M
	b = m.StepsLeft
	ch = en
	goto bG
G:
	m.StepsLeft = b - 1
	ep = Fn6212(m, 16802927, 21)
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
	es = Fn6218(m, P)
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
	eu = Fn6212(m, 16851694, 17)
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
	ex = Fn6218(m, Q)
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
	ez = Fn6212(m, 16874624, 13)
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
	eC = Fn6218(m, R)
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
	eE = Fn6212(m, 16848097, 16)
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
	eH = Fn6218(m, aa)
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
	aD = *(*int64)(unsafe.Add(a, _consts[68]))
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
	da = *(*int64)(unsafe.Add(a, _consts[68]))
	ap = base.B2i32(1073741823 < uint64(da))
	J = da
	goto Z
ab:
	m.StepsLeft = b - 1
	eN = Fn1565(m, J)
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
	eQ = Fn3049(m, s, v, G)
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
	aj = *(*int64)(unsafe.Add(a, _consts[67]))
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
	eY = Fn1565(m, aE)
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
	e1 = Fn3049(m, s, t, ar)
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
	bP = *(*int64)(unsafe.Add(a, _consts[69]))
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
	e6 = Fn1565(m, aG)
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
	dd = *(*int64)(unsafe.Add(a, _consts[69]))
	as = base.B2i32(1073741823 < uint64(dd))
	L = dd
	goto ax
az:
	m.StepsLeft = b - 1
	fc = Fn1565(m, L)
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
	ff = Fn3049(m, S, d, at)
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
	au = *(*int32)(unsafe.Add(a, _consts[70]))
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
	fk = Fn1565(m, aH)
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
	cN = *(*int32)(unsafe.Add(a, _consts[70]))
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
	fq = Fn1565(m, aI)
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
	ft = Fn3049(m, T, f, av)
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
	fx = *(*int32)(unsafe.Add(a, _consts[71]))
	fy = *(*int32)(unsafe.Add(a, _consts[72]))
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
	fA = Fn1565(m, aK)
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
	fE = *(*int32)(unsafe.Add(a, _consts[71]))
	fF = *(*int32)(unsafe.Add(a, _consts[72]))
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
	fI = Fn1565(m, aL)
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
	fL = Fn3049(m, af, g, ay)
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
	fS = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(fS) <= uint32(az) {
		br = ai
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn2269(m, aB, 16957301, Y)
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
	f4 = Fn1565(m, aM)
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
	Fn6875(m, aC, 0, c6)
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
	bW = *(*int64)(unsafe.Add(a, _consts[67]))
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
	gc = Fn1565(m, bX)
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
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, fc, fd, fe, ff, fg, B, fh, fi, fj, fk, fl, fm, fn, fo, e int32
	var c, f, v, cy, cz, U, V, fp, fq, fr, fs, ft, fu, fv, g, fw int32
	var G, fx, W, a7, fy, cA, cB, fz, am, an, C, fA, cC, cD, fB, cE int32
	var fC, fD, X, K, Y, fE, cF, cG, fF, fG, fH, fI, fJ, a8, fK, fL int32
	var fM, a9, w, cH, fN, fO, fP, fQ, fR, fS, fT, ba, fU, bb, fV, cI int32
	var ao, fW, ap, aq, fX, cJ, fY, fZ, bc, f0, Z, L, ar, f1, f2, cK int32
	var f3, cL, cM, bd, be, cN, f4, f5, cO, f6, cP, bf, f7, cQ, cR, cS int32
	var cT, f8, f9, ga, gb, gc, gd, bg, ge, gf, gg, bh, gh, k, gi, gj int32
	var cU, gk, bi, gl, as, gm, cV, cW, gn, bj, gp, cX, at, au, gq, cY int32
	var gr, gs, gt, cZ, gu, gv, gw, bk, gx, c0, c1, c2, c3, gy, bl, bm int32
	var bn, gz, gA, N, H, c4, y, bo, gB, c5, bp, gC, c6, gD, aa, D int32
	var E, gE, gF, gG, av, gH, O, c7, gI, c8, c9, gJ, aw, gK, bq, br int32
	var ax, z, gL, bs, gM, gN, gO, gP, gQ, bt, gR, gS, gT, ab, bu, I int32
	var gU, gV, gW, gX, gY, gZ, g0, da, g1, db, dc, dd, g2, de, df, g3 int32
	var g4, dg, dh, g5, g6, di, g7, g8, g9, ha, hb, hc, hd, bv, he, hf int32
	var hg, ac, hh, l, hi, dj, hj, bw, hk, hl, hm, dk, hn, dl, dm, ho int32
	var bx, hp, by, ay, hq, bz, hr, hs, ht, hu, hv, dn, hw, hx, P, do int32
	var hy, hz, hA, hB, hC, hD, hE, bA, hF, dp, az, dq, hG, aA, hH, dr int32
	var hI, hJ, bB, hK, ad, ds, hL, hM, bC, hN, hO, dt, hP, du, hQ, dv int32
	var dw, dx, hR, hS, hT, hU, hV, hW, dy, hX, hY, hZ, bD, h0, aB, h1 int32
	var h2, h3, dz, h4, h5, Q, ae, bE, bF, h6, h7, dA, bG, dB, h8, bH int32
	var af, aC, h9, dC, aD, aE, bI, bJ, ia, bK, ib, ic, id, ie, ig, dD int32
	var ih, ii, R, dE, ij, ik, il, im, in, io, ip, bL, iq, dF, aF, dG int32
	var ir, aG, is, dH, it, iu, bM, iv, ag, dI, iw, ix, bN, iy, iz, dJ int32
	var iA, dK, iB, dL, dM, dN, iC, iD, iE, iF, iG, iH, dO, iI, iJ, iK int32
	var bO, iL, bP, iM, iN, bQ, ah, dP, bR, bS, bT, bU, iO, dQ, dR, bV int32
	var aH, dS, dT, bW, bX, bY, iP, dU, dV, iQ, dW, iR, aI, aJ, ai, iS int32
	var dX, iT, iU, iV, iW, iX, bZ, iY, iZ, i0, b0, x, dY, i1, i2, i3 int32
	var i4, i5, i6, i7, b1, i8, b2, i9, dZ, aK, ja, aL, aM, jb, d0, jc int32
	var jd, b3, je, aj, S, aN, jf, jg, d1, jh, d2, d3, b4, b5, d4, ji int32
	var jj, d5, jk, d6, b6, jl, d7, d8, d9, ea, jm, jn, jo, jp, jq, jr int32
	var b7, js, jt, ju, b8, jv, T, jw, eb, jx, ec, jy, ed, jz, ee, b9 int32
	var ef, eg, eh, ei, ej, jA, ek, ca, cb, el, cc, em, en, eo, jB, jC int32
	var jD, jE, jF, jG, jH, h, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, cd, ep, eq, ce, cf, aO, er, cg, ch, aP, ci, cj, jU, jV int32
	var jW, jX, jY, jZ, j0, ck, j1, es, et, eu, cl, aQ, J, aR, j2, ev int32
	var aS, j3, j4, j5, j6, j7, aT, j8, j9, ka, kb, i, ew, cm, ak, kc int32
	var kd, ke, kf, kg, kh, ki, aU, kj, aV, kk, kl, ex, aW, aX, km, ey int32
	var kn, ko, A, kp, aY, kq, kr, ez, aZ, a0, ks, kt, eA, ku, eB, kv int32
	var kw, eC, eD, eE, eF, eG, kx, eH, eI, eJ, eK, ky, kz, cn, kA, kB int32
	var kC, co, cp, cq, cr, cs, kD, kE, kF, kG, kH, kI, a1, kJ, kK, kL int32
	var eL, kM, a2, kN, eM, eN, ct, cu, a3, cv, kO, eO, eP, eQ, al, a4 int32
	var cw, eR, eS, kP, kQ, kR, a5, a6, kS, kT, eT, kU, eU, kV, eV, eW int32
	var eX, eY, kW, kX, eZ, e0, kY, cx, e1, e2, kZ, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, k0, k1, k2, k3, k4, k5, j, k6, k7, k8, k9, n int32
	var o, p, q, r, s, t, u, la, lb, lc, ld, le, lf, F, lg, lh int32
	var li int32
	d = 0
	fc = m.G1
	if fc == 2 {
		goto w
	}
	e = l0
	c = l1
	f = l2
	v = l3
	cy = d
	cz = d
	U = d
	V = d
x:
	fp = m.G1
	if fp == 2 {
		goto y
	}
	g = d
z:
	fw = m.G1
	if fw != 0 {
		goto A
	}
	G = f & 1
B:
	fx = m.G1
	if fx == 0 {
		goto C
	}
	am = cy
	an = U
	C = V
D:
	fA = m.G1
	if fA == 0 {
		goto E
	}
	X = am
	K = G
	Y = an
F:
	fE = m.G1
	cF = 0
	if base.B2i32(fE == cF)|base.B2i32(g == cF) != 0 {
		goto G
	}
	k = f
H:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
	bi = X
J:
	gl = m.G1
	if gl == 0 {
		goto K
	}
	as = bi
L:
	gm = m.G1
	if gm == 0 {
		goto M
	}
	at = as
	au = K
N:
	gq = m.G1
	if au != 0 {
		goto O
	}
	cY = 1
P:
	if cY != 0 {
		goto Q
	}
	bk = e
R:
	gx = m.G1
	if gx == 0 {
		goto S
	}
	bl = bk
	bm = at
	bn = au
i:
	gz = m.G1
	if gz == 0 {
		goto T
	}
	N = bl
	H = k
	c4 = bm
	y = bn
	bo = Y
U:
	gB = m.G1
	if gB == 0 {
		goto V
	}
	aa = c4
	D = bo
	E = C
W:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	av = v
Y:
	gH = m.G1
	if gH == 0 {
		goto Z
	}
	bq = N
	br = H
	ax = av
	z = aa
aa:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	l = br
ac:
	hi = m.G1
	if hi == 0 {
		goto ad
	}
	bw = bq
ae:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
	dk = bw
ag:
	hn = m.G1
	if hn == 0 {
		goto ah
	}
	by = dk
	ay = ax
ai:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	aB = by
ak:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
	dz = aB
am:
	h4 = m.G1
	if h4 == 0 {
		goto an
	}
	Q = dz
	ae = l
	bE = ay
	bF = z
j:
	h6 = m.G1
	if h6 == 0 {
		goto ao
	}
	aD = ae
	aE = bE
	bI = bF
	bJ = y
ap:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
	bP = aD
ar:
	iM = m.G1
	if iM == 0 {
		goto as
	}
	bQ = Q
	ah = bP
	dP = aE
	bR = bI
	bS = bJ
	bT = D
	bU = E
at:
	iO = m.G1
	if iO == 0 {
		goto au
	}
	dR = dP
av:
	bV = bQ
	aH = ah
	dS = dR
	dT = bR
	bW = bS
	bX = bT
	bY = bU
aw:
	iP = m.G1
	if iP == 0 {
		goto ax
	}
	aI = bV
	aJ = dS
	ai = dT
ay:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(g == 9) != 0 {
		goto az
	}
	T = aH
aA:
	jw = m.G1
	if jw == 0 {
		goto aB
	}
	ee = aI
	b9 = T
	ef = aJ
	eg = ai
	eh = bW
	ei = bX
	ej = bY
aC:
	jA = m.G1
	if jA != 0 {
		goto aD
	}
	ek = int32(uint32(b9) >> 4)
aE:
	ca = ee
	cb = b9
	el = ef
	cc = ek
	em = eh
	en = ei
	eo = ej
aF:
	jB = m.G1
	if jB|cc&32 == 0 {
		goto a
	}
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(g == 10) != 0 {
		goto aG
	}
a:
	m.StepsLeft = b
	return
w:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 32
	fg = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(B)))
	fi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = fh
	c = fo
	f = fi
	v = fj
	cy = fk
	cz = fl
	U = fm
	V = fn
	goto x
b:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = u
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = t
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 32
	m.StepsLeft = b
	return
y:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	g = fv
	goto z
A:
	G = cz
	goto B
C:
	if G == 0 {
		goto aH
	}
	fy = base.B2i32(f&16 == 0)
	if f&16 == 0 {
		bQ = e
		ah = f
		dP = v
		bR = fy
		bS = G
		bT = U
		bU = V
		goto at
	}
	cA = int32(uint32(f) >> 4)
aI:
	cB = e + 4
	fz = *(*int32)(unsafe.Add(a, uint32(cB)))
	am = base.B2i32(cA&64 == 0)
	an = cB
	C = fz
	goto D
aH:
	W = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if W&1 != 0 {
		cA = W
		goto aI
	}
	a7 = W & 64
	if a7 != 0 {
		bV = e
		aH = f
		dS = a7
		dT = W
		bW = G
		bX = U
		bY = V
		goto aw
	}
	ca = e
	cb = f
	el = a7
	cc = W
	em = G
	en = U
	eo = V
	goto aF
E:
	if am != 0 {
		N = e
		H = f
		c4 = am
		y = G
		bo = an
		goto U
	}
	cC = C - 8
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	cD = c + 16
	fB = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = fB - 2
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	fC = *(*int32)(unsafe.Add(a, uint32(C-4)))
	fD = *(*int32)(unsafe.Add(a, uint32(cC)))
	X = fD
	K = fC
	Y = cE
	goto F
G:
	cG = 0
	fF = m.G1
	if fF == 2 {
		goto aJ
	}
	a9 = f
	w = K
	cH = cG
aK:
	fN = m.G1
	if fN == 2 {
		goto aL
	}
	ba = cG
aM:
	fU = m.G1
	if fU != 0 {
		goto aN
	}
	bb = base.B2i32(w == 0)
aO:
	fV = m.G1
	if fV == 0 {
		goto aP
	}
	ap = a9
	aq = bb
aQ:
	fX = m.G1
	cJ = 0
	if base.B2i32(fX == cJ)|base.B2i32(ba == cJ) != 0 {
		goto aR
	}
	bc = w
aS:
	f0 = m.G1
	if f0 == 0 {
		bd = ap
		be = bc
		cN = aq
		goto aT
	}
	Z = ap
	L = bc
	ar = aq
aU:
	f1 = m.G1
	if f1 == 0 {
		goto aV
	}
	cM = Z
aW:
	bd = cM
	be = L
	cN = ar
aT:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(ba == 1) != 0 {
		goto aX
	}
	cP = bd
aY:
	bf = cP
k:
	f7 = m.G1
	if f7 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gh = m.G1
	if gh == 1 {
		n = e
		o = f
		p = v
		q = X
		r = K
		s = Y
		t = C
		u = 0
		goto b
	}
	k = bh
	goto H
aJ:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(a8)))
	fL = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = fK
	w = fM
	cH = fL
	goto aK
l:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cT
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cQ
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = cS
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	bh = 0
	goto d
aL:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	ba = fT
	goto aM
aN:
	bb = cH
	goto aO
aP:
	if bb != 0 {
		goto m
	}
	if w&3 != 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	if cI&31 == 8 {
		Z = a9
		L = w
		ar = cI
		goto aU
	}
m:
	ao = 2
	fW = base.B2i32(w == ao)
	if w == ao {
		bf = ao
		goto k
	}
	ap = ao
	aq = fW
	goto aQ
aR:
	m.StepsLeft = b - 1
	fY = Fn3025(m, w)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		cQ = ap
		cR = w
		cS = aq
		cT = 0
		goto l
	}
	bc = fY
	goto aS
aV:
	if Z&1 != 0 {
		goto a0
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	cK = f2
a1:
	if cK&2048 != 0 {
		goto a2
	}
	if ar&32768 != 0 {
		goto a3
	}
	cL = int32(uint32(ar)>>16) & 15
a4:
	if cL == 0 {
		bf = L
		goto k
	}
	cM = L
	goto aW
a0:
	cK = int32(uint32(Z) >> 4)
	goto a1
a2:
	bh = L
	goto d
a3:
	f3 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	cL = f3
	goto a4
aX:
	m.StepsLeft = b - 1
	f5 = Fn3018(m, be)
	a = m.M
	b = m.StepsLeft
	cO = 1
	f6 = m.G1
	if f6 == cO {
		cQ = bd
		cR = be
		cS = cN
		cT = cO
		goto l
	}
	cP = f5
	goto aY
aZ:
	bh = bf
	goto d
I:
	m.StepsLeft = b - 1
	gj = Fn7196(m, e, c, X, v)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gk = m.G1
	if gk == cU {
		n = e
		o = k
		p = v
		q = X
		r = K
		s = Y
		t = C
		u = cU
		goto b
	}
	bi = gj
	goto J
K:
	if bi != 0 {
		goto a
	}
	as = base.B2i32(k == 2)
	goto L
M:
	if as != 0 {
		bl = e
		bm = as
		bn = K
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	cW = cV & 32768
	if cW == 0 {
		goto a5
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bj = gn
a6:
	gp = base.B2i32(bj == 0)
	if bj == 0 {
		bl = e
		bm = gp
		bn = cW
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+24)))
	at = cX
	au = base.B2i32(cX == 0)
	goto N
a5:
	bj = int32(uint32(cV)>>16) & 15
	goto a6
O:
	cY = gq
	goto P
Q:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(g == 2) != 0 {
		goto a7
	}
	cZ = e
a8:
	gu = m.G1
	if gu == 0 {
		goto a9
	}
	bk = cZ
	goto R
a7:
	m.StepsLeft = b - 1
	gs = Fn1353(m, at, k)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		n = e
		o = k
		p = v
		q = at
		r = au
		s = Y
		t = C
		u = 2
		goto b
	}
	cZ = gs
	goto a8
a9:
	gv = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gv | 8192
	if v == -3 {
		goto a
	}
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(gw)
	m.StepsLeft = b
	return
S:
	c0 = 4
	c1 = bk + c0
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = k
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2 + c0
	c3 = c + 16
	gy = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = gy + 1
	m.StepsLeft = b
	return
T:
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(gA)
	m.StepsLeft = b
	return
V:
	c5 = C - 4
	*(*int32)(unsafe.Add(a, uint32(bo))) = c5
	bp = c + 16
	gC = *(*int32)(unsafe.Add(a, uint32(bp)))
	c6 = gC - 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = c6
	gD = *(*int32)(unsafe.Add(a, uint32(c5)))
	aa = gD
	D = c6
	E = bp
	goto W
X:
	m.StepsLeft = b - 1
	gF = Fn7196(m, N, c, aa, v)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		n = N
		o = H
		p = v
		q = aa
		r = y
		s = D
		t = E
		u = 3
		goto b
	}
	av = gF
	goto Y
Z:
	if av != 0 {
		Q = N
		ae = H
		bE = av
		bF = aa
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	c7 = base.B2i32(O == 0)
	if O == 0 {
		Q = N
		ae = H
		bE = c7
		bF = O
		goto j
	}
	if y != 0 {
		goto ba
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H+12)))
	c8 = gI
bb:
	if c8&32 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c9&8192 != 0 {
		goto bc
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aw = gJ
bd:
	gK = base.B2i32(aw <= 0)
	if aw <= 0 {
		goto a
	}
	bq = gK
	br = aw
	ax = c7
	z = O
	goto aa
ba:
	c8 = int32(uint32(H) >> 4)
	goto bb
bc:
	aw = int32(uint32(c9)>>15) & 127
	goto bd
ab:
	bs = 0
	gM = m.G1
	if gM == 2 {
		goto be
	}
	ab = bs
	bu = bs
	I = z
bf:
	gU = m.G1
	if gU == 2 {
		goto bg
	}
	da = bs
bh:
	g1 = m.G1
	if g1|ab == 0 {
		goto bi
	}
	g4 = m.G1
	dg = 0
	if base.B2i32(g4 == dg)|base.B2i32(da == dg) != 0 {
		goto bj
	}
	di = ab
bk:
	g7 = m.G1
	if g7 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hh = m.G1
	if hh == 1 {
		n = bq
		o = br
		p = ax
		q = z
		r = y
		s = D
		t = E
		u = 4
		goto b
	}
	l = ac
	goto ac
be:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 12
	gQ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(bt)))
	gS = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	ab = gR
	bu = gS
	I = gT
	goto bf
bm:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ab
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = I
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 12
	ac = 0
	goto c
bg:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	da = g0
	goto bh
bi:
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if db&8192 == 0 {
		goto bn
	}
	dd = int32(uint32(db)>>15) & 127
	if dd == 0 {
		goto bo
	}
	de = dd
	df = I + 12
bp:
	g3 = *(*int32)(unsafe.Add(a, uint32(df+de<<2-4)))
	ac = g3
	goto c
bq:
	g2 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	de = dc
	df = g2
	goto bp
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dc != 0 {
		goto bq
	}
	ac = 2
	goto c
bo:
	ac = 2
	goto c
bj:
	dh = 1
	m.StepsLeft = b - 1
	g5 = Fn1370(m, ab, bu, I, dh)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == dh {
		goto bm
	}
	di = g5
	goto bk
bl:
	ac = di
	goto c
ad:
	if l == 0 {
		goto a
	}
	if l&3 != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	hj = base.B2i32(dj&8223 != 8200)
	if dj&8223 != 8200 {
		goto a
	}
	bw = hj
	goto ae
af:
	m.StepsLeft = b - 1
	hl = Fn1356(m, z)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		n = bw
		o = l
		p = ax
		q = z
		r = y
		s = D
		t = E
		u = 5
		goto b
	}
	dk = hl
	goto ag
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	dm = dl & 32768
	if dm == 0 {
		goto br
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bx = ho
bs:
	hp = base.B2i32(bx == 0)
	if bx == 0 {
		goto a
	}
	by = hp
	ay = dm
	goto ai
br:
	bx = int32(uint32(dl)>>16) & 15
	goto bs
aj:
	bz = 0
	hr = m.G1
	if hr == 2 {
		goto bt
	}
	P = l
	do = bz
bu:
	hy = m.G1
	if hy == 2 {
		goto bv
	}
	bA = bz
bw:
	hF = m.G1
	if hF == 0 {
		goto bx
	}
	az = do
	dq = bz
by:
	hG = m.G1
	if hG == 0 {
		goto bz
	}
	aA = az
bA:
	hH = m.G1
	dr = 0
	if base.B2i32(hH == dr)|base.B2i32(bA == dr) != 0 {
		goto bB
	}
	bB = P
bC:
	hK = m.G1
	if hK == 0 {
		goto bD
	}
	ad = bB
	ds = aA
bE:
	hL = m.G1
	if hL == 0 {
		goto bF
	}
	bC = ds
bG:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(bA == 1) != 0 {
		goto bH
	}
	du = ad
bI:
	hQ = m.G1
	if hQ == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h0 = m.G1
	if h0 == 1 {
		n = by
		o = l
		p = ay
		q = z
		r = y
		s = D
		t = E
		u = 6
		goto b
	}
	aB = bD
	goto ak
bt:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 8
	hv = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(dn)))
	hx = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	P = hw
	do = hx
	goto bu
n:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = dx
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dv
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dw
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 8
	bD = 0
	goto e
bv:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	bA = hE
	goto bw
bx:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	az = dp
	dq = dp & 32768
	goto by
bz:
	if dq != 0 {
		ad = P
		ds = az
		goto bE
	}
	aA = int32(uint32(az)>>16) & 15
	goto bA
bB:
	m.StepsLeft = b - 1
	hI = Fn3019(m, P, aA)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		dv = P
		dw = aA
		dx = 0
		goto n
	}
	bB = hI
	goto bC
bD:
	bD = bB
	goto e
bF:
	hM = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bC = hM
	goto bG
bH:
	m.StepsLeft = b - 1
	hO = Fn3019(m, ad, bC)
	a = m.M
	b = m.StepsLeft
	dt = 1
	hP = m.G1
	if hP == dt {
		dv = ad
		dw = bC
		dx = dt
		goto n
	}
	du = hO
	goto bI
bJ:
	bD = du
	goto e
al:
	m.StepsLeft = b - 1
	h2 = Fn1353(m, z, aB)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		n = aB
		o = l
		p = ay
		q = z
		r = y
		s = D
		t = E
		u = 7
		goto b
	}
	dz = h2
	goto am
an:
	h5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(h5)
	m.StepsLeft = b
	return
ao:
	if y != 0 {
		goto bK
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	dA = h7
bL:
	if dA&32 != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bG <= 0 {
		goto a
	}
	dB = 4
	h8 = *(*int32)(unsafe.Add(a, uint32(Q+dB)))
	bH = h8 - dB
	af = *(*int32)(unsafe.Add(a, uint32(bH)))
	if af == 0 {
		goto a
	}
	if af&3 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if aC&8223 != 8200 {
		goto a
	}
	if aC&32768 != 0 {
		goto bM
	}
	dC = int32(uint32(aC)>>16) & 15
bN:
	if dC == 0 {
		goto bO
	}
	aD = af
	aE = bH
	bI = bG
	bJ = aC
	goto ap
bK:
	dA = int32(uint32(ae) >> 4)
	goto bL
bM:
	h9 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	dC = h9
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = bH
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bG - 1
	m.StepsLeft = b
	return
aq:
	bK = 0
	ib = m.G1
	if ib == 2 {
		goto bP
	}
	R = aD
	dE = bK
bQ:
	ij = m.G1
	if ij == 2 {
		goto bR
	}
	bL = bK
bS:
	iq = m.G1
	if iq == 0 {
		goto bT
	}
	aF = dE
	dG = bK
bU:
	ir = m.G1
	if ir == 0 {
		goto bV
	}
	aG = aF
bW:
	is = m.G1
	dH = 0
	if base.B2i32(is == dH)|base.B2i32(bL == dH) != 0 {
		goto bX
	}
	bM = R
bY:
	iv = m.G1
	if iv == 0 {
		goto bZ
	}
	ag = bM
	dI = aG
b0:
	iw = m.G1
	if iw == 0 {
		goto b1
	}
	bN = dI
b2:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(bL == 1) != 0 {
		goto b3
	}
	dK = ag
b4:
	iB = m.G1
	if iB == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	iL = m.G1
	if iL == 1 {
		n = Q
		o = aD
		p = aE
		q = bI
		r = bJ
		s = D
		t = E
		u = 8
		goto b
	}
	bP = bO
	goto ar
bP:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 8
	ig = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(dD)))
	ii = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	R = ih
	dE = ii
	goto bQ
o:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = dN
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dL
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = dM
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 8
	bO = 0
	goto f
bR:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	bL = ip
	goto bS
bT:
	dF = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = dF
	dG = dF & 32768
	goto bU
bV:
	if dG != 0 {
		ag = R
		dI = aF
		goto b0
	}
	aG = int32(uint32(aF)>>16) & 15
	goto bW
bX:
	m.StepsLeft = b - 1
	it = Fn3019(m, R, aG)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		dL = R
		dM = aG
		dN = 0
		goto o
	}
	bM = it
	goto bY
bZ:
	bO = bM
	goto f
b1:
	ix = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	bN = ix
	goto b2
b3:
	m.StepsLeft = b - 1
	iz = Fn3019(m, ag, bN)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	iA = m.G1
	if iA == dJ {
		dL = ag
		dM = bN
		dN = dJ
		goto o
	}
	dK = iz
	goto b4
b5:
	bO = dK
	goto f
as:
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP
	m.StepsLeft = b
	return
au:
	dQ = base.B2i32(ah&1024 == 0)
	if ah&1024 == 0 {
		ee = bQ
		b9 = ah
		ef = dQ
		eg = bR
		eh = bS
		ei = bT
		ej = bU
		goto aC
	}
	dR = dQ
	goto av
ax:
	dU = 4
	dV = bV + dU
	iQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = iQ - dU
	iR = *(*int32)(unsafe.Add(a, uint32(dW)))
	aI = dV
	aJ = iR
	ai = dW
	goto ay
az:
	dX = 0
	iT = m.G1
	if iT == 2 {
		goto b6
	}
	b0 = aH
	x = aJ
	dY = dX
b7:
	i1 = m.G1
	if i1 == 2 {
		goto b8
	}
	b1 = dX
b9:
	i8 = m.G1
	if i8 != 0 {
		goto ca
	}
	b2 = base.B2i32(x == 0)
cb:
	i9 = m.G1
	if i9 == 0 {
		goto cc
	}
	aL = b0
	aM = b2
cd:
	jb = m.G1
	d0 = 0
	if base.B2i32(jb == d0)|base.B2i32(b1 == d0) != 0 {
		goto ce
	}
	b3 = x
cf:
	je = m.G1
	if je == 0 {
		b4 = aL
		b5 = b3
		d4 = aM
		goto cg
	}
	aj = aL
	S = b3
	aN = aM
ch:
	jf = m.G1
	if jf == 0 {
		goto ci
	}
	d3 = aj
cj:
	b4 = d3
	b5 = S
	d4 = aN
cg:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(b1 == 1) != 0 {
		goto ck
	}
	d6 = b4
cl:
	b6 = d6
p:
	jl = m.G1
	if jl == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jv = m.G1
	if jv == 1 {
		n = aI
		o = aH
		p = aJ
		q = ai
		r = bW
		s = bX
		t = bY
		u = 9
		goto b
	}
	T = b8
	goto aA
b6:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 12
	iX = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	iZ = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = iY
	x = i0
	dY = iZ
	goto b7
q:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = ea
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = d7
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = d9
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 12
	b8 = 0
	goto g
b8:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	b1 = i7
	goto b9
ca:
	b2 = dY
	goto cb
cc:
	if b2 != 0 {
		goto r
	}
	if x&3 != 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if dZ&31 == 8 {
		aj = b0
		S = x
		aN = dZ
		goto ch
	}
r:
	aK = 2
	ja = base.B2i32(x == aK)
	if x == aK {
		b6 = aK
		goto p
	}
	aL = aK
	aM = ja
	goto cd
ce:
	m.StepsLeft = b - 1
	jc = Fn3025(m, x)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		d7 = aL
		d8 = x
		d9 = aM
		ea = 0
		goto q
	}
	b3 = jc
	goto cf
ci:
	if aj&1 != 0 {
		goto cn
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	d1 = jg
co:
	if d1&2048 != 0 {
		goto cp
	}
	if aN&32768 != 0 {
		goto cq
	}
	d2 = int32(uint32(aN)>>16) & 15
cr:
	if d2 == 0 {
		b6 = S
		goto p
	}
	d3 = S
	goto cj
cn:
	d1 = int32(uint32(aj) >> 4)
	goto co
cp:
	b8 = S
	goto g
cq:
	jh = *(*int32)(unsafe.Add(a, uint32(S+28)))
	d2 = jh
	goto cr
ck:
	m.StepsLeft = b - 1
	jj = Fn3018(m, b5)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	jk = m.G1
	if jk == d5 {
		d7 = b4
		d8 = b5
		d9 = d4
		ea = d5
		goto q
	}
	d6 = jj
	goto cl
cm:
	b8 = b6
	goto g
aB:
	if T != 2 {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(aI))) = ai
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(jy)
	ed = c + 16
	jz = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = jz - 1
	m.StepsLeft = b
	return
cu:
	*(*int32)(unsafe.Add(a, uint32(ai))) = T
	m.StepsLeft = b
	return
cs:
	eb = *(*int32)(unsafe.Add(a, uint32(T)))
	if eb&32768 == 0 {
		goto cv
	}
	jx = *(*int32)(unsafe.Add(a, uint32(T+28)))
	ec = jx
cw:
	if ec != 0 {
		goto cu
	}
	goto ct
cv:
	ec = int32(uint32(eb)>>16) & 15
	goto cw
aD:
	ek = eg
	goto aE
aG:
	jD = m.G1
	if jD == 2 {
		goto cx
	}
	cd = cb
	ep = d
	eq = d
	ce = d
	cf = d
	aO = ca
	er = d
	cg = d
	ch = d
	aP = c
	ci = d
	cj = d
cy:
	jU = m.G1
	if jU == 2 {
		goto cz
	}
	ck = d
cA:
	j1 = m.G1
	if j1 == 0 {
		goto cB
	}
	cl = cd
	aQ = ep
	J = eq
	aR = er
cC:
	j2 = m.G1
	ev = 0
	if base.B2i32(j2 == ev)|base.B2i32(ck == ev) != 0 {
		goto cD
	}
	a2 = cg
cE:
	kN = m.G1
	if kN == 0 {
		goto cF
	}
	ct = cl
	cu = ce
	a3 = ch
	cv = ci
cG:
	kO = m.G1
	if kO == 0 {
		goto cH
	}
	eO = ct
	eP = aQ
	eQ = cu
cI:
	al = eO
	a4 = eP
	cw = eQ
	eR = cf
	eS = cj
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = m.G1
	if kP == 0 {
		goto cK
	}
	a5 = eR
	a6 = eS
cL:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(ck == 1) != 0 {
		goto cM
	}
	eU = a5
cN:
	kV = m.G1
	if kV == 0 {
		goto cO
	}
	eY = al
cP:
	kW = m.G1
	if kW == 0 {
		goto cQ
	}
	eZ = eY
cR:
	e0 = eZ
cS:
	kY = m.G1
	if kY == 0 {
		goto cT
	}
s:
	k9 = m.G1
	if k9 == 1 {
		n = ca
		o = cb
		p = el
		q = cc
		r = em
		s = en
		t = eo
		u = 10
		goto b
	}
	goto a
cx:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 48
	jH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(h)))
	jJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	jL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	jM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	jN = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jO = *(*int32)(unsafe.Add(a, uint32(h)+32))
	jP = *(*int32)(unsafe.Add(a, uint32(h)+36))
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	jR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	jS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cd = jT
	ep = jJ
	eq = jK
	ce = jL
	cf = jN
	aO = jI
	er = jM
	cg = jO
	ch = jP
	aP = jS
	ci = jQ
	cj = jR
	goto cy
t:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = fb
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e5
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e6
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e7
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = e8
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = e9
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = fa
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 48
	goto s
cz:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	ck = j0
	goto cA
cB:
	es = cd + 4
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	cl = es
	aQ = et
	J = eu
	aR = 0 - eu
	goto cC
cD:
	aS = 0
	j3 = m.G1
	if j3 == 2 {
		goto cU
	}
	i = J
	ew = aS
	cm = aS
	ak = aS
cV:
	kc = m.G1
	if kc == 2 {
		goto cW
	}
	aU = aS
cX:
	kj = m.G1
	if kj != 0 {
		goto cY
	}
	aV = base.B2i32(i < 0)
cZ:
	kk = m.G1
	if kk == 0 {
		goto c0
	}
	aW = aV
	aX = cm
c1:
	km = m.G1
	ey = 0
	if base.B2i32(km == ey)|base.B2i32(aU == ey) != 0 {
		goto c2
	}
	A = aW
c3:
	kp = m.G1
	if kp == 0 {
		goto c4
	}
	aY = aX
c5:
	kq = m.G1
	if kq == 0 {
		goto c6
	}
	aZ = aY
	a0 = ak
c7:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(aU == 1) != 0 {
		goto c8
	}
	eB = i
c9:
	kv = m.G1
	if kv == 0 {
		goto da
	}
	eD = eB
db:
	eE = eD
	eF = aZ
	eG = a0
dc:
	kx = m.G1
	if kx == 0 {
		goto dd
	}
	eH = eE
	eI = A
	eJ = eF
	eK = eG
de:
	ky = m.G1
	if ky == 0 {
		goto df
	}
	cn = eH
dg:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(aU == 2) != 0 {
		goto dh
	}
di:
	kC = m.G1
	if kC == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kM = m.G1
	if kM == 1 {
		e3 = cl
		e4 = aQ
		e5 = ce
		e6 = cf
		e7 = cg
		e8 = ch
		e9 = ci
		fa = cj
		fb = 0
		goto t
	}
	a2 = eL
	goto cE
cU:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 16
	j7 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	j9 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	i = j8
	ew = kb
	cm = j9
	ak = ka
	goto cV
h:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = cs
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 4
	kI = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = co
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cr
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 16
	eL = 0
	goto u
cW:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	aU = ki
	goto cX
cY:
	aV = ew
	goto cZ
c0:
	if aV != 0 {
		eH = i
		eI = aV
		eJ = cm
		eK = ak
		goto de
	}
	kl = *(*int32)(unsafe.Add(a, _consts[3]))
	if 4 < uint32(i) {
		goto v
	}
	if uint32(i) <= 2 {
		goto v
	}
	ex = i<<3 + 20
dk:
	aW = kl
	aX = ex
	goto c1
v:
	ex = 40
	goto dk
c2:
	m.StepsLeft = b - 1
	kn = Fn2739(m, aW, 8, aX)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		co = i
		cp = aW
		cq = aX
		cr = ak
		cs = 0
		goto h
	}
	A = kn
	goto c3
c4:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 2
	aY = base.B2i32(uint32(i) < 5)
	goto c5
c6:
	if aY != 0 {
		eE = i
		eF = aY
		eG = ak
		goto dc
	}
	kr = *(*int32)(unsafe.Add(a, uint32(A)))
	if kr&16777216 != 0 {
		goto dl
	}
	ez = 17889440
dm:
	aZ = A + 16
	a0 = ez
	goto c7
dl:
	ez = 17889328
	goto dm
c8:
	m.StepsLeft = b - 1
	kt = Fn5724(m, aZ, a0, i)
	a = m.M
	b = m.StepsLeft
	eA = 1
	ku = m.G1
	if ku == eA {
		co = i
		cp = A
		cq = aZ
		cr = a0
		cs = eA
		goto h
	}
	eB = kt
	goto c9
da:
	kw = *(*int32)(unsafe.Add(a, uint32(A)))
	eC = kw | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = eC
	eD = eC
	goto db
dd:
	eL = A
	goto u
df:
	kz = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = kz
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn2269(m, cn, 16934567, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		co = cn
		cp = eI
		cq = eJ
		cr = eK
		cs = 2
		goto h
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	eM = aO + 4
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	ct = eN
	cu = base.B2i32(J <= 0)
	a3 = eN
	cv = eM
	goto cG
cH:
	if cu != 0 {
		e0 = ct
		goto cS
	}
	eO = aQ + 8
	eP = a3 + aR<<2
	eQ = J
	goto cI
cK:
	kQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	kR = *(*int32)(unsafe.Add(a, uint32(al)))
	a5 = kR
	a6 = kQ
	goto cL
cM:
	m.StepsLeft = b - 1
	kT = Fn3049(m, a2, a5, a6)
	a = m.M
	b = m.StepsLeft
	eT = 1
	kU = m.G1
	if kU == eT {
		e3 = al
		e4 = a4
		e5 = cw
		e6 = a5
		e7 = a2
		e8 = a3
		e9 = cv
		fa = a6
		fb = eT
		goto t
	}
	eU = kT
	goto cN
cO:
	eV = 4
	eW = al + eV
	eX = cw - 1
	if eX != 0 {
		al = eW
		a4 = a4 + eV
		cw = eX
		eR = eU
		eS = a6
		goto cJ
	}
	eY = eW
	goto cP
cQ:
	kX = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	eZ = kX
	goto cR
cT:
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(aP+20))) = uint8(cx)
	e1 = 2
	*(*int32)(unsafe.Add(a, uint32(a3+aR<<(uint(e1)%32)))) = a2
	*(*int32)(unsafe.Add(a, uint32(cv))) = e0 + (cx-J)<<(uint(e1)%32)
	e2 = aP + 16
	kZ = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = kZ - J + cx
	goto s
}
func Fn7613(m *base.Module, l0 int32, l1 float64) {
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
	Fn7462(m, r, 16897411, 3)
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
	Fn7468(m, r, 45)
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
	Fn7462(m, r, 16777902, 8)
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
	Fn7462(m, r, 16920341, cS)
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
	io = Fn7614(m, aN, aa, L, F)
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
	ip = Fn7614(m, az, aa, L, aZ)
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
	iq = Fn7614(m, bw, aa, L, a0)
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
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 16844013
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 16885329
	*(*int32)(unsafe.Add(a, uint32(aq))) = 16797782
	bO = aq
	goto bO
bP:
	m.StepsLeft = b - 1
	fv = Fn8087(m, 18620688, 16972695, bO)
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
	Fn7462(m, r, s, N)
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
	Fn7468(m, r, 46)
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
	Fn7462(m, r, a8, a9)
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
	Fn7462(m, r, s, t)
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
	gs = Fn2883(m, bf, aG, aj)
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
	Fn7451(m)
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
	Fn7462(m, r, 16920342, 2)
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
	Fn7462(m, r, 16926299, 2)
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
	hk = Fn2883(m, bn, aJ, am)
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
	Fn7451(m)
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
	Fn7462(m, r, s, t)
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
	Fn7468(m, r, aK)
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
	Fn7468(m, r, 46)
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
	Fn7462(m, r, C, aL)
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
	Fn7468(m, r, 48)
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
	Fn7468(m, r, 101)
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
	Fn7468(m, r, br)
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
	Fn7468(m, r, bt)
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
	Fn7468(m, r, bv)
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
	Fn7468(m, r, cy)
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
func Fn7625(m *base.Module, l0 int32, l1 int32) {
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
	Fn7468(m, e, 45)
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
	Fn7461(m, e, az)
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
	eN = Fn2867(m, h)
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
	Fn7618(m, bk, bl, aJ, bi, aK, bg)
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
	Fn7626(m, aM, n, d, aj, af)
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
	Fn7461(m, e, ao)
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
	Fn7462(m, e, aw, 9)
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
	Fn2888(m, l)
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
	gd = Fn2867(m, ay)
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
	Fn7462(m, e, aZ, aY)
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
	Fn2888(m, ad)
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
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 16868600
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 16885132
	*(*int32)(unsafe.Add(a, uint32(ak))) = 16778080
	bU = ak
	goto bc
bd:
	m.StepsLeft = b - 1
	g2 = Fn8087(m, 18620688, 16972695, bU)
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
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(al))) = 16786954
	b4 = al
	goto bn
bo:
	m.StepsLeft = b - 1
	hz = Fn8087(m, 18620688, 16972695, b4)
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
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(am))) = 16786954
	ce = am
	goto by
bz:
	m.StepsLeft = b - 1
	h6 = Fn8087(m, 18620688, 16972695, ce)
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
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 16863526
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 16842869
	*(*int32)(unsafe.Add(a, uint32(an))) = 16786954
	cr = an
	goto bJ
bK:
	m.StepsLeft = b - 1
	iE = Fn8087(m, 18620688, 16972695, cr)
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
	i9 = *(*int32)(unsafe.Add(a, _consts[73]))
	cE = i9
	goto bU
bV:
	d4 = 1
	m.StepsLeft = b - 1
	jb = Fn8092(m, 16963964, 33, d4, cE)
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
func Fn7670(m *base.Module, l0 int32, l1 int32) int32 {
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
	ej = Fn7507(m, av, g, h)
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
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[74]))))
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
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[75]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[76]))))
	if ch == 0 {
		goto bo
	}
	if h == 1 {
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[75]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eB+ch<<4)+uint32(_consts[76]))))
	if ci == 0 {
		goto bp
	}
	if h == 2 {
		goto g
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[75]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(eD+ci<<4)+uint32(_consts[76]))))
	if cj == 0 {
		goto bq
	}
	if h == 3 {
		goto g
	}
	ck = 4
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[75]))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+cj<<(uint(ck)%32))+uint32(_consts[76]))))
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
	Fn8019(m, 16920667, 16885312, 365, 16841227)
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
	fg = Fn7452(m, bp, 36, 4)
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
	fC = Fn7507(m, aG, j, k)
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
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[74]))))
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
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[75]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[76]))))
	if cU == 0 {
		goto bM
	}
	if k == 1 {
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+uint32(_consts[75]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+cU<<4)+uint32(_consts[76]))))
	if cV == 0 {
		goto bN
	}
	if k == 2 {
		goto i
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[75]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(fW+cV<<4)+uint32(_consts[76]))))
	if cW == 0 {
		goto bO
	}
	if k == 3 {
		goto i
	}
	cX = 4
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[75]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+cW<<(uint(cX)%32))+uint32(_consts[76]))))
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
	Fn8019(m, 16920667, 16885312, 365, 16841227)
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
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C-32)>>3)&536870908)+uint32(_consts[77])))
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
	gD = Fn7452(m, bD, 36, 4)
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
	gY = Fn7452(m, aZ, 36, 4)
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
	Fn7635(m, a5, U)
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
	Fn7635(m, bT, aq)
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
func Fn7750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn8019(m, 16945077, 16885015, 723, 16843997)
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
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+uint32(_consts[78]))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+uint32(_consts[79]))))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dQ - b3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b3 + 18028208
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
	Fn7501(m, aL, aM, aJ, aI, 108, aK)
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
	Fn7641(m, c)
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
	Fn7791(m, c, ah, b6, 0, B)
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
	ed = Fn7694(m, c, ak, b8, b8, B)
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
	ei = Fn7732(m, c, U, ca)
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
	Fn7497(m, aO, aP, aQ, aN, 295)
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
	ev = Fn7537(m, aT, aS, aR, aU, aV, H, I, J, K)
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
	Fn7527(m, aX, aY, ao)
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
	fd = Fn7452(m, a4, 24, 4)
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
	bF = 16835151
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
	fO = Fn7491(m, bc, bE, bF, bG, 2)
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
	Fn7497(m, Y, bf, bg, bh, 24)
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
	bI = *(*int32)(unsafe.Add(a, uint32(ge*12)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 16853965
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(aa))) = 16945096
	bQ = aa
	goto bD
bE:
	m.StepsLeft = d - 1
	gB = Fn8087(m, 18620688, 16972695, bQ)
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
func Fn7766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn7527(m, I, an, d)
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
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 16802560
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(E))) = 16944994
	aJ = E
	goto ak
al:
	m.StepsLeft = c - 1
	dH = Fn8087(m, 18620688, 16972695, aJ)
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
	Fn7462(m, ax, H, aw)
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
	b5 = 18019304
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
	b7 = 18019280
	goto ar
T:
	m.StepsLeft = c - 1
	ec = Fn7765(m, e, aA, k, aB)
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
	Fn2888(m, ef)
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
	eX = Fn7452(m, aD, 40, 4)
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
func Fn7855(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn7613(m, c, aR)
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
	Fn7462(m, c, 16920352, 2)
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
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 16823044
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 16885030
	*(*int32)(unsafe.Add(a, uint32(L))) = 16945077
	a0 = L
	goto bY
bZ:
	m.StepsLeft = b - 1
	c7 = Fn8087(m, 18620688, 16972695, a0)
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
	Fn7468(m, c, 43)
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
	Fn7855(m, c, C, t)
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
	Fn7468(m, c, 42)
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
	Fn7462(m, c, 16933826, 2)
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
	Fn7625(m, c, aA)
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
	Fn7462(m, c, 16835561, 3)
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
	Fn7468(m, c, 40)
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
	Fn7625(m, c, S)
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
	Fn7468(m, c, 47)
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
	Fn7625(m, c, T)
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
	Fn7468(m, c, 41)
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
	Fn7468(m, p, 47)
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
	Fn7471(m, p, W, V)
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
	Fn7468(m, p, 47)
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
	Fn7468(m, p, 109)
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
	Fn7468(m, p, 105)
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
	Fn7468(m, p, 120)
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
	Fn7468(m, p, 110)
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
	Fn7462(m, y, 16915522, 11)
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
	Fn7462(m, y, ac, ad)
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
	Fn7468(m, y, 62)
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
	Fn7468(m, z, 34)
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
	Fn7471(m, z, ai, aj)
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
	Fn7468(m, z, 34)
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
	Fn7467(m, aF, aK, 0)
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
	Fn7468(m, A, 34)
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
	Fn7471(m, A, aq, ar)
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
	Fn7468(m, A, 34)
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
	Fn7468(m, N, 58)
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
	Fn7471(m, N, aO, aP)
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
	Fn7462(m, aQ, 16849923, 4)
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
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 16794291
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 16885030
	*(*int32)(unsafe.Add(a, uint32(O))) = 16945077
	bA = O
	goto ct
cu:
	m.StepsLeft = b - 1
	fv = Fn8087(m, 18620688, 16972695, bA)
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
	Fn7462(m, bB, 16855421, 5)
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
func Fn8104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cJ, cK, cL, cM, cN, ac, cO, cP, cQ, cR, aO, aP, aQ, aR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, bu, c0, c1, c2, c3, c4, e, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, bv, aS, bw int32
	var bx, by, aT, bz, bA, ad, d, aU, aV, q, r, aW, dk, dl, dm, dn int32
	var do, dp, dq, t, dr, bB, aX, bC, bD, aY, b, x, ds, ae, bE, dt int32
	var bF, bG, aZ, du, bH, bI, a0, a1, a2, af, dv, dw, bJ, dx, bK, bL int32
	var bM, bN, bO, u, a3, g, l, v, ag, n, w, p, ah, bP, bQ, dy int32
	var U, dz, ai, dA, bR, dB, dC, a4, bS, bT, V, dD, bU, bV, dE, a5 int32
	var aj, o, dF, W, X, dG, bW, dH, dI, a6, bX, dJ, ak, dK, dL, a7 int32
	var bY, dM, a8, bZ, b0, dN, b1, al, a9, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, y, am, ba, an, bb, ao, bc, ap, dO, Y, ca, aq, cb, cc, cd int32
	var ce, cf, cg, ch, Z, z, ci, cj, ar, bd, be, aa, as, at, bf, dP int32
	var au, av, dQ, dR, dS, bg, dT, dU, dV, bh, ck, cl, cm, cn, aw, h int32
	var j, k, ax, ay, az, s, dW, bi, dX, A, bj, co, cp, cq, bk, dY int32
	var bl, cr, cs, bm, ct, cu, dZ, aA, B, aB, aC, C, D, d0, cv, d1 int32
	var d2, cw, cx, cy, aD, bn, aE, d3, cz, d4, d5, d6, d7, aF, bo, bp int32
	var bq, aG, br, d8, cA, cB, cC, bs, aH, aI, aJ, E, aK, d9, cD, cE int32
	var cF, cG, cH, ab, F, G, aL, aM, ea, bt, eb, cI, ec, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, ed, ee, ef, eg, eh, ei, f int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, aN, et, eu, ev int32
	i = 0
	cJ = m.G1
	if cJ == 2 {
		goto i
	}
	aO = l0
	aP = l1
	aQ = l2
	aR = l3
j:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto k
	}
	bu = 0
l:
	if base.B2i32(cS == 0)|base.B2i32(bu == 0) != 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
i:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aO = cO
	aP = cP
	aQ = cQ
	aR = cR
	goto j
o:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aR
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	m.StepsLeft = c
	return
k:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bu = cZ
	goto l
m:
	c0 = m.G1
	if c0 == 2 {
		goto p
	}
	bv = i
	aS = aP
	bw = i
	bx = i
	by = i
	aT = i
	bz = i
	bA = i
	ad = aO
	d = aQ
	aU = i
	aV = i
	q = aR
	r = 4319
	aW = i
q:
	dk = m.G1
	if dk == 2 {
		goto r
	}
	t = i
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	bD = bv
	aY = aS
	b = bw
	x = bx
u:
	ds = m.G1
	if ds == 0 {
		goto v
	}
	bI = bD
	a0 = aY
	a1 = by
	a2 = bz
	af = bA
w:
	dv = m.G1
	if dv == 0 {
		goto x
	}
	bK = bI
	bL = a0
	bM = x
	bN = a1
	bO = a2
	u = aW
y:
	a3 = bK
	g = bL
	l = bM
	v = bN
	ag = aT
	n = bO
	w = af
	p = ad
	ah = aU
	bP = aV
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = 3
	dy = m.G1
	if dy != 0 {
		goto A
	}
	U = base.B2i32(l&bQ != bQ)
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	ai = a3
D:
	dA = m.G1
	bR = 0
	if base.B2i32(dA == bR)|base.B2i32(t == bR) != 0 {
		goto E
	}
F:
	dC = m.G1
	if dC == 0 {
		goto G
	}
	V = ai
H:
	dD = m.G1
	if dD == 0 {
		goto I
	}
	a5 = ag
	aj = ah
	o = U
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	W = a5
	X = aj
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(t == 1) != 0 {
		goto M
	}
N:
	dI = m.G1
	if dI == 0 {
		a7 = W
		bY = X
		goto O
	}
	a6 = W
	bX = X
P:
	dJ = m.G1
	if dJ != 0 {
		goto Q
	}
	ak = b + 16
R:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(t == 2) != 0 {
		goto S
	}
T:
	a7 = a6
	bY = ak
O:
	dM = m.G1
	if dM != 0 {
		goto U
	}
	a8 = base.B2i32(g != 1)
	if a8 == 0 {
		goto V
	}
	dN = base.B2i32(31 < uint32(o))
	if 31 < uint32(o) {
		goto W
	}
	b1 = V
X:
	if 31 < uint32(o) {
		goto Y
	}
	al = o
Z:
	if 31 < uint32(o) {
		goto aa
	}
	a9 = l
ab:
	b2 = int32(uint32(a9) >> (uint(32-al) % 32))
	b3 = int32(int64(b1<<(uint(al)%32)) | int64(b2))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	b4 = b3
	b5 = a9 << (uint(al) % 32)
	b6 = b2
	b7 = dN
	b8 = a8
	b9 = 1
ac:
	y = b4
	am = b5
	ba = b6
	an = a7
	bb = b7
	ao = b8
	bc = o
	ap = b9
d:
	dO = m.G1
	if dO == 0 {
		goto ad
	}
	cc = am
	cd = ba
	ce = bb
	cf = w
	cg = p
	ch = bc
ae:
	Z = y
	z = ap
	ci = cc
	cj = cd
	ar = an
	bd = ce
	be = cf
	aa = cg
	as = ao
	at = ch
	bf = u
af:
	dP = m.G1
	if dP == 0 {
		goto ag
	}
	au = ci
	av = cj
ah:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(t == 3) != 0 {
		goto ai
	}
aj:
	dS = m.G1
	if dS == 0 {
		goto ak
	}
	cl = au
	cm = av
	cn = aa
	aw = bf
al:
	h = Z
	j = z
	k = cl
	ax = cm
	ay = bd
	az = be
	s = cn
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dW = m.G1
	if dW != 0 {
		goto am
	}
	bi = base.B2i32(1 < j)
an:
	dX = m.G1
	if dX == 0 {
		goto ao
	}
	aA = h
	B = j
	aB = k
	aC = bi
	C = ay
	D = az
ap:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(t == 4) != 0 {
		goto aq
	}
ar:
	d2 = m.G1
	if d2 == 0 {
		goto as
	}
	aD = aA
	bn = aB
	aE = aC
at:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(t == 5) != 0 {
		goto au
	}
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aF = aD
	bo = B
	bp = bn
	bq = aE
	aG = C
	br = D
e:
	d8 = m.G1
	if d8 != 0 {
		goto ax
	}
	cA = aF
	cB = aG - 32
	cC = 0
ay:
	bs = aF
	aH = bo
	aI = cA
	aJ = aG
	E = cB
	aK = cC
f:
	d9 = m.G1
	if d9 == 0 {
		goto az
	}
	cF = bs
	cG = aH
	cH = aI
aA:
	ab = cF
	F = cG
	G = cH
	aL = aJ
	aM = E
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
c:
	ec = m.G1
	if ec == 0 {
		goto aD
	}
g:
	em = m.G1
	if em == 1 {
		goto o
	}
	goto n
p:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 60
	c4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	da = *(*int32)(unsafe.Add(a, uint32(e)+20))
	db = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	de = *(*int32)(unsafe.Add(a, uint32(e)+36))
	df = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+48))
	di = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bv = da
	aS = c6
	bw = db
	bx = dc
	by = dd
	aT = dj
	bz = de
	bA = df
	ad = c5
	d = c7
	aU = dg
	aV = dh
	q = c9
	r = c8
	aW = di
	goto q
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = T
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = L
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 60
	goto g
r:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	t = dq
	goto s
t:
	bB = m.G0
	aX = bB - 208
	m.G0 = aX
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 1
	bC = aS * d
	bD = bB
	aY = base.B2i32(bC == 0)
	b = aX
	x = bC
	goto u
v:
	if aY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	ae = b + 16
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = ae + 8
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	bF = ae + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aZ = dt + d + bG
	*(*int32)(unsafe.Add(a, uint32(bE))) = aZ
	du = base.B2i32(uint32(aZ) < uint32(x))
	if uint32(aZ) < uint32(x) {
		ae = bF
		goto aE
	}
	bH = x - d
	bI = du
	a0 = base.B2i32(0 < bH)
	a1 = bE
	a2 = bG
	af = bH
	goto w
x:
	if a0 != 0 {
		dw = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bJ = 1
		dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bK = dx
		bL = bJ
		bM = bJ
		bN = dw
		bO = 0
		u = af + ad
		goto y
	}
	Z = 0
	z = 1
	ci = x
	cj = a1
	ar = aT
	bd = a2
	be = af
	aa = ad
	as = aU
	at = aV
	bf = aW
	goto af
A:
	U = bP
	goto B
C:
	if U != 0 {
		V = a3
		goto H
	}
	ai = b + 16
	goto D
E:
	m.StepsLeft = c - 1
	Fn8102(m, p, d, r, q, g, ai)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		H = ai
		I = g
		J = l
		K = v
		L = ag
		N = n
		O = w
		P = p
		Q = ah
		R = U
		S = u
		T = 0
		goto a
	}
	goto F
G:
	a4 = 2
	bS = int32(uint32(n) >> (uint(a4) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = n << 30
	y = bS
	am = bT | int32(uint32(l)>>(uint(a4)%32))
	ba = bT
	an = ag
	bb = n
	ao = ah
	bc = U
	ap = g + a4
	goto d
I:
	bU = g - 1
	bV = bU << 2
	dE = *(*int32)(unsafe.Add(a, uint32(bV+(b+16))))
	a5 = bV
	aj = base.B2i32(uint32(dE) < uint32(w))
	o = bU
	goto J
K:
	if aj != 0 {
		a6 = a5
		bX = aj
		goto P
	}
	W = b + 16
	X = b + 8
	goto L
M:
	m.StepsLeft = c - 1
	Fn8103(m, p, d, r, q, X, g, 0, W)
	a = m.M
	c = m.StepsLeft
	bW = 1
	dH = m.G1
	if dH == bW {
		H = V
		I = g
		J = l
		K = v
		L = W
		N = n
		O = w
		P = p
		Q = X
		R = o
		S = u
		T = bW
		goto a
	}
	goto N
Q:
	ak = bX
	goto R
S:
	m.StepsLeft = c - 1
	Fn8102(m, p, d, r, q, g, ak)
	a = m.M
	c = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		H = V
		I = g
		J = l
		K = v
		L = a6
		N = n
		O = w
		P = p
		Q = ak
		R = o
		S = u
		T = 2
		goto a
	}
	goto T
U:
	b4 = V
	b5 = l
	b6 = v
	b7 = n
	b8 = bY
	b9 = g
	goto ac
V:
	bZ = 1
	b0 = n<<(uint(bZ)%32) | int32(uint32(l)>>31)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	y = b0
	am = l << (uint(bZ) % 32)
	ba = v
	an = a7
	bb = n
	ao = a8
	bc = o
	ap = 0
	goto d
W:
	b1 = v
	goto X
Y:
	al = g - 33
	goto Z
aa:
	a9 = 0
	goto ab
ad:
	Y = am | 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	ca = w - d
	aq = p + d
	cb = base.B2i32(uint32(aq) < uint32(u))
	if uint32(aq) < uint32(u) {
		a3 = y
		g = ap
		l = Y
		v = Y
		ag = an
		n = y
		w = ca
		p = aq
		ah = ao
		bP = cb
		goto z
	}
	cc = Y
	cd = Y
	ce = y
	cf = ca
	cg = aq
	ch = cb
	goto ae
ag:
	au = b + 16
	av = b + 8
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn8103(m, aa, d, r, q, av, z, 0, au)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		H = Z
		I = z
		J = au
		K = av
		L = ar
		N = bd
		O = be
		P = aa
		Q = as
		R = at
		S = bf
		T = 3
		goto a
	}
	goto aj
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dT = base.B2i32(z != 1)
	if z != 1 {
		bh = dT
		goto h
	}
	dU = base.B2i32(bg != 1)
	if bg != 1 {
		bh = dU
		goto h
	}
	dV = base.B2i32(Z == 0)
	if Z == 0 {
		goto c
	}
	bh = dV
h:
	ck = 0 - d
	cl = bg
	cm = bh
	cn = ck + aa
	aw = ck
	goto al
am:
	bi = ax
	goto an
ao:
	if bi != 0 {
		bl = 2
		cr = int32(uint32(k) >> 30)
		cs = h<<(uint(bl)%32) | cr
		bm = 1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(cs) >> (uint(bm) % 32))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = k<<(uint(bm)%32)&2147483646 | cr<<31 ^ 3
		ct = b + 16
		cu = j - bl
		dZ = *(*int32)(unsafe.Add(a, uint32(ct+cu<<(uint(bl)%32))))
		aA = j - bm
		B = cu
		aB = b + 8
		aC = s - dZ
		C = ct
		D = cs
		goto ap
	}
	A = base.I32_ctz(k - 1)
	if A == 0 {
		goto aF
	}
	bk = 32
	dY = base.B2i32(uint32(bk) <= uint32(A))
	if uint32(bk) <= uint32(A) {
		aF = h
		bo = j
		bp = k
		bq = dY
		aG = bk
		br = A
		goto e
	}
	bs = h
	aH = j
	aI = k
	aJ = A
	E = A
	aK = h
	goto f
aF:
	bj = base.I32_ctz(h)
	co = 0
	cp = base.B2i32(bj == co)
	if cp != co {
		cq = 0
		bs = h
		aH = j
		aI = k
		aJ = cq
		E = cq
		aK = h
		goto f
	}
	aF = h
	bo = j
	bp = k
	bq = cp
	aG = bj + 32
	br = bj
	goto e
aq:
	cv = 1
	m.StepsLeft = c - 1
	Fn8103(m, aC, d, r, q, aB, aA, cv, C)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == cv {
		H = aA
		I = B
		J = aB
		K = aC
		L = ar
		N = C
		O = D
		P = s
		Q = as
		R = at
		S = aw
		T = 4
		goto a
	}
	goto ar
as:
	cw = D & -2
	cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cw | int32(uint32(cx)>>31)
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx<<(uint(cy)%32) | cy
	aD = b + 8
	bn = cw
	aE = b + 16
	goto at
au:
	cz = 1
	m.StepsLeft = c - 1
	Fn8103(m, s, d, r, q, aD, B, cz, aE)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == cz {
		H = aD
		I = B
		J = bn
		K = aE
		L = ar
		N = C
		O = D
		P = s
		Q = as
		R = at
		S = aw
		T = 5
		goto a
	}
	goto av
aw:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = d6
	F = B
	G = d7
	aL = C
	aM = D
	goto aB
ax:
	cA = bp
	cB = br
	cC = bq
	goto ay
az:
	cD = int32(uint32(aK) >> (uint(E) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	cE = int32(int64(aK<<(uint(32-E)%32)) | int64(int32(uint32(aI)>>(uint(E)%32))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	cF = cD
	cG = aH + aJ
	cH = cE
	goto aA
aC:
	bt = s + aw
	eb = base.B2i32(F != 1)
	if F != 1 {
		h = ab
		j = F
		k = G
		ax = eb
		ay = aL
		az = aM
		s = bt
		goto b
	}
	cI = base.B2i32(G != 1)
	if G != 1 {
		h = ab
		j = F
		k = G
		ax = cI
		ay = aL
		az = aM
		s = bt
		goto b
	}
	if ab != 0 {
		h = ab
		j = F
		k = G
		ax = cI
		ay = aL
		az = aM
		s = bt
		goto b
	}
	goto c
aD:
	m.G0 = b + 208
	goto g
}
