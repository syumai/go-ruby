package p60

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p50"
	"math"
	"unsafe"
)

func Fn93(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, iP, iQ, iR, iS, iT, J, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, i7, i8, i9, c, az, e, gB, gC, gD, dP, ci, dQ int32
	var cj, dR, dS, dT, ck, dU, dV, ja, jb, jc, jd, je, jf, jg, f, jh int32
	var ji, gE, gF, cl, d, cm, jj, cn, jk, bu, dW, jl, dX, bv, jm, dY int32
	var bw, jn, dZ, bx, gG, jo, d0, a5, gH, jp, gI, d1, co, jq, a6, gJ int32
	var aA, ag, gK, F, V, W, B, E, D, y, z, G, A, C, jr, js int32
	var gL, gM, jt, ju, jv, jw, jx, d2, jy, jz, R, gN, jA, jB, jC, jD int32
	var jE, jF, jG, a7, jH, d3, jI, jJ, gO, gP, d4, jK, gQ, jL, jM, gR int32
	var jN, jO, a8, jP, jQ, gS, jR, jS, jT, jU, jV, jW, jX, jY, jZ, gT int32
	var j0, j1, gU, j2, by, bz, j3, j4, j5, j6, j7, j8, d5, j9, ka, kb int32
	var kc, kd, gV, gW, gX, gY, d6, d7, ke, bA, kf, kg, kh, ki, kj, bB int32
	var kk, kl, km, kn, ko, bC, a9, gZ, g0, d8, kp, kq, kr, ks, kt, ku int32
	var kv, cp, kw, kx, g1, ky, kz, d9, aG, kA, cq, kB, g2, kC, kD, cr int32
	var kE, kF, cs, kG, kH, g3, kI, ea, kJ, kK, kL, eb, ec, ed, kM, g4 int32
	var kN, kO, kP, ee, ef, eg, eh, ei, kQ, kR, kS, kT, kU, kV, bD, kW int32
	var kX, kY, g5, kZ, k0, ct, k1, cu, k2, k3, k4, cv, k5, k6, bE, k7 int32
	var k8, k9, la, lb, bF, lc, ld, le, lf, lg, bG, ba, g6, g7, ej, lh int32
	var li, lj, lk, ll, lm, ln, cw, lo, lp, g8, lq, lr, ek, aH, ls, cx int32
	var lt, g9, lu, lv, cy, lw, lx, cz, ly, lz, ha, lA, el, lB, lC, lD int32
	var em, en, eo, lE, hb, lF, lG, lH, ep, eq, er, es, et, lI, lJ, lK int32
	var lL, lM, lN, bH, lO, lP, lQ, lR, hc, lS, lT, cA, lU, lV, lW, cB int32
	var lX, lY, cC, lZ, l3, l4, bb, hd, l5, bI, l6, l7, l8, l9, he, aP int32
	var ma, hf, eu, ak, mb, mc, hg, hh, hi, hj, bc, hk, hl, hm, hn, ho int32
	var md, cD, bd, me, hp, mf, mg, cE, mh, hq, bJ, be, mi, ev, hr, bK int32
	var aI, X, ah, mj, mk, cF, ml, mm, mn, cG, mo, mp, cH, mq, mr, ms int32
	var bf, hs, mt, cI, mu, mv, mw, mx, ht, aQ, my, hu, O, ew, mz, mA int32
	var hv, hw, aR, hx, hy, hz, hA, mB, cJ, bg, mC, hB, mD, mE, cK, mF int32
	var hC, bh, bi, mG, hD, hE, hF, bL, aJ, aB, S, T, K, mH, mI, cL int32
	var mJ, mK, mL, cM, mM, mN, cN, mO, mP, mQ, bj, hG, mR, cO, mS, mT int32
	var mU, mV, hH, aK, mW, hI, P, ex, mX, mY, hJ, hK, hL, hM, bk, hN int32
	var hO, hP, hQ, hR, mZ, cP, bM, m0, hS, m1, m2, cQ, m3, hT, cR, cS int32
	var m4, hU, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, m5 int32
	var m6, m7, hV, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, m8 int32
	var m9, c6, c7, na, nb, nc, hW, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, nd, ne, c8, nf, ng, nh, hX, hY, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, ni, nj, c9, da, nk, nl, nm, hZ int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, nn, no, db int32
	var np, nq, nr, h0, h1, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, ns, nt, dc, dd, nu, nv, nw, h2, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, nx, ny, de, nz, nA, nB, fL, h3, fM, fN int32
	var fO, h4, fP, h5, h6, fQ, h7, fR, fS, fT, nC, h8, fU, df, dg, dh int32
	var di, bN, bO, dj, dk, dl, dm, dn, bP, do, dp, nD, h9, ia, ib, ai int32
	var aj, Y, L, fV, bl, Z, aa, aL, ab, bm, au, ac, ad, nE, nF, dq int32
	var nG, nH, nI, fW, nJ, dr, nK, ds, nL, nM, nN, av, nO, ic, fX, H int32
	var nP, nQ, fY, id, aS, fZ, ie, ig, ih, nR, dt, bQ, bn, nS, ii, nT int32
	var nU, bR, nV, ij, du, dv, nW, ik, f0, f1, f2, f3, f4, nX, nY, dw int32
	var dx, nZ, n0, n1, aT, bS, aU, aC, aV, aW, aX, n2, n3, n4, dy, f5 int32
	var n5, n6, n7, bT, al, bo, bU, bp, ao, ap, n8, aq, n9, bV, aD, oa int32
	var dz, aY, ob, oc, il, dA, f6, f7, f8, f9, ga, od, im, oe, of, in int32
	var og, io, ip, iq, gb, I, gc, dB, dC, aw, aM, ax, ay, dD, bW, dE int32
	var aN, aO, oh, dF, dG, oi, oj, ok, ir, is, gd, ol, om, ge, gf, am int32
	var aZ, dH, a0, a1, on, gg, oo, op, oq, or, os, bX, ot, ou, ov, ow int32
	var ox, gh, gi, dI, it, iu, oy, oz, oA, oB, oC, oD, oE, iv, oF, oG int32
	var gj, iw, oH, oI, oJ, gk, gl, oK, ix, oL, oM, iy, oN, oO, oP, oQ int32
	var oR, oS, oT, bY, oU, oV, oW, iz, oX, an, oY, iA, oZ, o0, gm, iB int32
	var o1, o2, o3, a2, ar, bq, a3, br, o4, o5, o6, o7, gn, gp, o8, o9 int32
	var iC, iD, iE, iF, iG, iH, iI, pa, dJ, pb, iJ, pc, pd, dK, pe, iK int32
	var bZ, pf, pg, ph, iL, dL, b0, pi, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, pj, pk, gq, pl, pm, pn, g, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, po, pp, pq int32
	var pr, ps, pt, N, pu, pv, pw int32
	var px, dM, aE, py, a4, pz, pA, gr, gs, pB, gt, gu, iM, pC, cg, bs float64
	var as, iN, bt, at, pD, ae, U, dN, gv, gw, gx, gy, gz, gA, iO, dO float64
	var af, aF, ch, x float64
	_, _ = kN, lF
	Q = 0
	iP = m.G1
	if iP == 2 {
		goto I
	}
	c = l0
	az = l1
	e = l2
	gB = Q
	gC = Q
	gD = Q
	dP = Q
	ci = Q
	dQ = Q
	cj = Q
	dR = Q
	dS = Q
	dT = Q
	ck = Q
	dU = Q
	dV = Q
	dM = float64(0)
J:
	ja = m.G1
	if ja == 2 {
		goto K
	}
	f = Q
L:
	jh = m.G1
	if jh == 0 {
		goto M
	}
	cl = gB
	d = gC
	cm = gD
N:
	jj = m.G1
	if jj == 0 {
		goto O
	}
	aA = az
	ag = cl
	gK = Q
	F = cm
	V = dP
	W = ci
	B = dQ
	E = cj
	D = dR
	y = dS
	z = dT
	G = ck
	A = dU
	C = dV
	aE = dM
P:
	jr = m.G1
	if jr == 0 {
		goto Q
	}
R:
	js = m.G1
	gL = 0
	if base.B2i32(js == gL)|base.B2i32(f == gL) != 0 {
		goto S
	}
	as = aE
T:
	kd = m.G1
	if kd == 0 {
		goto U
	}
	d7 = aA
V:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(f == 1) != 0 {
		goto W
	}
X:
	k0 = m.G1
	if k0 != 0 {
		goto Y
	}
	iN = float64(2.299161e+06)
Z:
	ct = d7
	bt = iN
l:
	k1 = m.G1
	if k1 != 0 {
		goto aa
	}
	cu = d + 168
ab:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 2) != 0 {
		goto ac
	}
	cv = cu
ad:
	k5 = m.G1
	if k5 == 0 {
		goto ae
	}
af:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 3) != 0 {
		goto ag
	}
t:
	hc = cv
	at = bt
ah:
	lS = m.G1
	if lS == 0 {
		goto ai
	}
	cA = hc
aj:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(f == 4) != 0 {
		goto ak
	}
	cB = cA
al:
	lX = m.G1
	if lX == 0 {
		goto am
	}
	cC = cB
an:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(f == 5) != 0 {
		goto ao
	}
	bb = cC
ap:
	hd = 1
	l5 = m.G1
	if l5 != 0 {
		goto aq
	}
	bI = base.B2i32(bb&hd == 0)
ar:
	l6 = m.G1
	if bI|l6 == 0 {
		aP = bb >> (uint(hd) % 32)
		goto as
	}
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(f == 6) != 0 {
		goto at
	}
	he = V
au:
	aP = he
as:
	ma = m.G1
	if ma == 0 {
		goto av
	}
	eu = bb
	ak = W
aw:
	mb = m.G1
	if mb == 0 {
		goto ax
	}
	cD = eu
	bd = bI
ay:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(f == 7) != 0 {
		goto az
	}
	cE = cD
aA:
	mh = m.G1
	if mh == 0 {
		goto aB
	}
	bJ = cE
	be = bd
d:
	mi = m.G1
	if mi == 0 {
		goto aC
	}
	hr = bJ
aD:
	bK = hr
	aI = be
	X = aP
	ah = ak
	ae = at
e:
	mj = m.G1
	if mj == 0 {
		goto aE
	}
	cF = bK
aF:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(f == 8) != 0 {
		goto aG
	}
	cG = cF
aH:
	mo = m.G1
	if mo == 0 {
		goto aI
	}
	cH = cG
aJ:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(f == 9) != 0 {
		goto aK
	}
	bf = cH
aL:
	hs = 1
	mt = m.G1
	if mt != 0 {
		goto aM
	}
	cI = base.B2i32(bf&hs == 0)
aN:
	mu = m.G1
	if cI|mu == 0 {
		aQ = bf >> (uint(hs) % 32)
		goto aO
	}
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	ht = G
aQ:
	aQ = ht
aO:
	my = m.G1
	if my == 0 {
		goto aR
	}
	O = bf
	ew = cI
aS:
	mz = m.G1
	if mz == 0 {
		goto aT
	}
	cJ = ew
	bg = F
aU:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(f == 11) != 0 {
		goto aV
	}
	cK = cJ
aW:
	mF = m.G1
	if mF == 0 {
		goto aX
	}
	bh = cK
	bi = bg
f:
	mG = m.G1
	if mG == 0 {
		goto aY
	}
	hE = O
	hF = ah
aZ:
	bL = hE
	aJ = bh
	aB = bi
	S = X
	T = hF
	K = aQ
	U = ae
g:
	mH = m.G1
	if mH == 0 {
		goto a0
	}
	cL = bL
a1:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(f == 12) != 0 {
		goto a2
	}
	cM = cL
a3:
	mM = m.G1
	if mM == 0 {
		goto a4
	}
	cN = cM
a5:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(f == 13) != 0 {
		goto a6
	}
	bj = cN
a7:
	hG = 1
	mR = m.G1
	if mR != 0 {
		goto a8
	}
	cO = base.B2i32(bj&hG == 0)
a9:
	mS = m.G1
	if cO|mS == 0 {
		aK = bj >> (uint(hG) % 32)
		goto ba
	}
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(f == 14) != 0 {
		goto bb
	}
	hH = aB
bc:
	aK = hH
ba:
	mW = m.G1
	if mW == 0 {
		goto bd
	}
	P = bj
	ex = cO
be:
	mX = m.G1
	if mX == 0 {
		goto bf
	}
	cP = ex
	bM = E
bg:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(f == 15) != 0 {
		goto bh
	}
	cQ = cP
bi:
	m3 = m.G1
	if cQ != 0 {
		goto bj
	}
	hT = 1
bk:
	if hT == 0 {
		df = c
		dg = P
		dh = cQ
		di = aK
		bN = S
		bO = T
		dj = B
		dk = bM
		dl = D
		dm = y
		dn = z
		bP = K
		do = A
		dp = C
		dO = U
		goto m
	}
	cR = cQ
	cS = bM
n:
	m4 = m.G1
	if m4 == 0 {
		goto bl
	}
	cT = P
	cU = cR
	cV = aK
	cW = S
	cX = T
	cY = B
	cZ = cS
	c0 = D
	c1 = y
	c2 = z
	c3 = K
	c4 = A
	c5 = C
	dN = U
u:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(f == 16) != 0 {
		goto bm
	}
bn:
	m7 = m.G1
	if m7 == 0 {
		goto bo
	}
	hV = cT
	ey = cU
	ez = cV
	eA = cW
	eB = cX
	eC = cY
	eD = cZ
	eE = c0
	eF = c1
	eG = c2
	eH = c3
	eI = c4
	eJ = c5
	gv = dN
bp:
	m8 = m.G1
	if m8 == 0 {
		goto bq
	}
	c6 = c
	c7 = hV
br:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(f == 17) != 0 {
		goto bs
	}
bt:
	nc = m.G1
	if nc == 0 {
		goto bu
	}
	hW = c6
	eK = c7
	eL = ey
	eM = ez
	eN = eA
	eO = eB
	eP = eC
	eQ = eD
	eR = eE
	eS = eF
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	gw = gv
bv:
	nd = m.G1
	if nd == 0 {
		goto bw
	}
	c8 = hW
bx:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(f == 18) != 0 {
		goto by
	}
bz:
	nh = m.G1
	if nh == 0 {
		goto bA
	}
	hX = c8
	hY = eK
	eX = eL
	eY = eM
	eZ = eN
	e0 = eO
	e1 = eP
	e2 = eQ
	e3 = eR
	e4 = eS
	e5 = eT
	e6 = eU
	e7 = eV
	e8 = eW
	gx = gw
bB:
	ni = m.G1
	if ni == 0 {
		goto bC
	}
	c9 = hX
	da = hY
bD:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
bF:
	nm = m.G1
	if nm == 0 {
		goto bG
	}
	hZ = c9
	e9 = da
	fa = eX
	fb = eY
	fc = eZ
	fd = e0
	fe = e1
	ff = e2
	fg = e3
	fh = e4
	fi = e5
	fj = e6
	fk = e7
	fl = e8
	gy = gx
bH:
	nn = m.G1
	if nn == 0 {
		goto bI
	}
	db = hZ
bJ:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(f == 20) != 0 {
		goto bK
	}
bL:
	nr = m.G1
	if nr == 0 {
		goto bM
	}
	h0 = db
	h1 = e9
	fm = fa
	fn = fb
	fo = fc
	fp = fd
	fq = fe
	fr = ff
	fs = fg
	ft = fh
	fu = fi
	fv = fj
	fw = fk
	fx = fl
	gz = gy
bN:
	ns = m.G1
	if ns == 0 {
		goto bO
	}
	dc = h0
	dd = h1
bP:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(f == 21) != 0 {
		goto bQ
	}
bR:
	nw = m.G1
	if nw == 0 {
		goto bS
	}
	h2 = dc
	fy = dd
	fz = fm
	fA = fn
	fB = fo
	fC = fp
	fD = fq
	fE = fr
	fF = fs
	fG = ft
	fH = fu
	fI = fv
	fJ = fw
	fK = fx
	gA = gz
bT:
	nx = m.G1
	if nx == 0 {
		goto bU
	}
	de = h2
bV:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 22) != 0 {
		goto bW
	}
bX:
	nB = m.G1
	if nB == 0 {
		goto bY
	}
	fL = de
	h3 = fy
	fM = fz
	fN = fA
	fO = fB
	h4 = fC
	fP = fD
	h5 = fE
	h6 = fF
	fQ = fG
	h7 = fH
	fR = fI
	fS = fJ
	fT = fK
	iO = gA
bZ:
	nC = m.G1
	if nC == 0 {
		goto b0
	}
	df = fL
	dg = h3
	dh = fM
	di = fN
	bN = fO
	bO = h4
	dj = fP
	dk = h5
	dl = h6
	dm = fQ
	dn = h7
	bP = fR
	do = fS
	dp = fT
	dO = iO
m:
	nD = m.G1
	if nD == 0 {
		goto b1
	}
	h9 = dg
	ia = dh
	ib = dk
b2:
	ai = df
	aj = h9
	Y = ia
	L = di
	fV = bN
	bl = bO
	Z = dj
	aa = ib
	aL = dl
	ab = dm
	bm = dn
	au = bP
	ac = do
	ad = dp
	af = dO
v:
	nE = m.G1
	if nE == 0 {
		goto b3
	}
	dq = fV
b4:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(f == 23) != 0 {
		goto b5
	}
	fW = dq
b6:
	nJ = m.G1
	if nJ != 0 {
		goto b7
	}
	dr = base.B2i32(fW&-3 == 0)
b8:
	nK = m.G1
	if nK == 0 {
		goto b9
	}
	ds = dr
ca:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(f == 24) != 0 {
		goto cb
	}
	av = bm
cc:
	nO = m.G1
	if nO == 0 {
		goto cd
	}
	fX = ds
	H = bl
ce:
	nP = m.G1
	if nP == 0 {
		goto cf
	}
	dt = fX
	bQ = aL
	bn = au
cg:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(f == 25) != 0 {
		goto ch
	}
	bR = dt
ci:
	nV = m.G1
	if nV == 0 {
		goto cj
	}
	ij = bR
	du = bQ
	dv = bn
ck:
	nW = m.G1
	if nW == 0 {
		goto cl
	}
	f0 = ij
	f1 = H
	f2 = du
	f3 = av
	f4 = dv
cm:
	nX = m.G1
	if nX == 0 {
		goto cn
	}
	dw = ai
	dx = aj
co:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(f == 26) != 0 {
		goto cp
	}
cq:
	n1 = m.G1
	if n1 == 0 {
		goto cr
	}
	aT = dw
	bS = dx
	aU = f0
	aC = f1
	aV = f2
	aW = f3
	aX = f4
h:
	n2 = m.G1
	if n2 == 0 {
		goto cs
	}
	dy = aT
	f5 = bS
ct:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(f == 27) != 0 {
		goto cu
	}
cv:
	n7 = m.G1
	if n7 == 0 {
		goto cw
	}
	bT = dy
	al = f5
	bo = aU
	bU = aC
	bp = aV
	ao = aW
	ap = aX
i:
	n8 = m.G1
	if n8 == 0 {
		goto cx
	}
	dA = bT
	f6 = Y
	f7 = bo
	f8 = bU
	f9 = aa
	ga = bp
cy:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(f == 28) != 0 {
		goto cz
	}
	in = al
cA:
	og = m.G1
	if og == 0 {
		goto cB
	}
	ip = f8
	iq = ga
cC:
	gb = dA
	I = in
	gc = f6
	dB = L
	dC = f7
	aw = ip
	aM = Z
	ax = f9
	ay = iq
	dD = ab
	bW = ao
	dE = ap
	aN = ac
	aO = ad
	aF = af
w:
	oh = m.G1
	if oh == 0 {
		goto cD
	}
	dF = gb
	dG = gc
cE:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(f == 29) != 0 {
		goto cF
	}
cG:
	ok = m.G1
	if ok == 0 {
		goto cH
	}
	ge = dF
	gf = dG
	am = dB
	aZ = dC
	dH = dD
	a0 = bW
	a1 = dE
cI:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(f == 30) != 0 {
		goto cJ
	}
	an = gf
cK:
	oY = m.G1
	if oY == 0 {
		goto cL
	}
	ar = ge
	bq = e
	a3 = am
	br = dH
cM:
	o4 = m.G1
	if o4 == 0 {
		goto cN
	}
cO:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(f == 31) != 0 {
		goto cP
	}
o:
	o7 = m.G1
	if o7 == 0 {
		goto cQ
	}
	gp = ar
cR:
	o8 = m.G1
	if o8 == 0 {
		goto cS
	}
	dJ = gp
cT:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(f == 32) != 0 {
		goto cU
	}
	dK = dJ
cV:
	pe = m.G1
	if dK != 0 {
		goto cW
	}
	iK = 1
cX:
	if iK == 0 {
		dL = dK
		b0 = an
		goto p
	}
	bZ = dK
q:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(f == 33) != 0 {
		goto cY
	}
	iL = an
cZ:
	dL = bZ
	b0 = iL
p:
	pi = m.G1
	if pi == 0 {
		goto c0
	}
	b1 = dL
	b2 = I
	b3 = bq
	b4 = b0
	b5 = a3
	b6 = aZ
	b7 = aw
	b8 = aM
	b9 = ax
	ca = ay
	cb = br
	cc = a0
	cd = a1
	ce = aN
	cf = aO
	ch = aF
j:
	pj = m.G1
	if pj == 0 {
		goto c1
	}
	gq = b1
c2:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(f == 34) != 0 {
		goto c3
	}
c4:
	pn = m.G1
	if pn == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 72
	iT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	iV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(J)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	i1 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	i2 = *(*int32)(unsafe.Add(a, uint32(J)+32))
	i3 = *(*int32)(unsafe.Add(a, uint32(J)+36))
	px = *(*float64)(unsafe.Add(a, uint32(J)+40))
	i4 = *(*int32)(unsafe.Add(a, uint32(J)+48))
	i5 = *(*int32)(unsafe.Add(a, uint32(J)+52))
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+56))
	i7 = *(*int32)(unsafe.Add(a, uint32(J)+60))
	i8 = *(*int32)(unsafe.Add(a, uint32(J)+64))
	i9 = *(*int32)(unsafe.Add(a, uint32(J)+68))
	c = iU
	az = iV
	e = iW
	gB = iX
	gC = iY
	gD = iZ
	dP = i0
	ci = i1
	dQ = i9
	cj = i2
	dR = i3
	dS = i4
	dT = i5
	ck = i6
	dU = i7
	dV = i8
	dM = px
	goto J
a:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = w
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 4
	pt = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = q
	*(*float64)(unsafe.Add(a, uint32(N)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = o
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 72
	m.StepsLeft = b
	return 0
K:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	f = jg
	goto L
M:
	ji = m.G0
	gE = ji - 176
	m.G0 = gE
	gF = 0
	cl = base.B2i32(c < gF)
	d = gE
	cm = gF
	goto N
O:
	if cl != 0 {
		cT = az
		cU = cl
		cV = cm
		cW = dP
		cX = ci
		cY = dQ
		cZ = cj
		c0 = dR
		c1 = dS
		c2 = dT
		c3 = ck
		c4 = dU
		c5 = dV
		dN = dM
		goto u
	}
	cn = 2
	if c != 0 {
		goto c6
	}
	bu = cm
	dW = cn
c7:
	if uint32(c) <= uint32(bu) {
		dX = cn
		bv = bu
		goto c8
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bu<<2+az)))
	dX = jl
	bv = bu + 1
c8:
	if uint32(c) <= uint32(bv) {
		goto c9
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bv<<2+az)))
	dY = jm
	bw = bv + 1
da:
	if uint32(c) <= uint32(bw) {
		goto db
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bw<<2+az)))
	dZ = jn
	bx = bw + 1
dc:
	gG = base.B2i32(uint32(bx) < uint32(c))
	if gG == 0 {
		goto dd
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bx<<2+az)))
	d0 = jo
	a5 = bx + 1
de:
	if uint32(c) <= uint32(a5) {
		goto df
	}
	gH = a5 << 2
	jp = *(*int32)(unsafe.Add(a, uint32(gH+az)))
	gI = gH
	d1 = jp
	co = a5 + 1
dg:
	jq = base.B2i32(co != c)
	if co != c {
		cT = jq
		cU = co
		cV = a5
		cW = gI
		cX = ci
		cY = d0
		cZ = cj
		c0 = dW
		c1 = dZ
		c2 = dX
		c3 = ck
		c4 = dY
		c5 = d1
		dN = dM
		goto u
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = a6
	gJ = 1
	aA = c
	ag = a6
	gK = c - gJ
	F = a6
	V = a6
	W = gJ
	B = d0
	E = a6
	D = dW
	y = dZ
	z = dX
	G = a6
	A = dY
	C = d1
	aE = float64(2.299161e+06)
	goto P
c6:
	jk = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = 1
	dW = jk
	goto c7
c9:
	dY = 2
	bw = bv
	goto da
db:
	dZ = cn
	bx = bw
	goto dc
dd:
	d0 = 2
	a5 = bx
	goto de
df:
	gI = gG
	d1 = cn
	co = a5
	goto dg
Q:
	switch gK {
	case 0:
		ai = c
		aj = aA
		Y = ag
		L = F
		fV = V
		bl = W
		Z = B
		aa = E
		aL = D
		ab = y
		bm = z
		au = G
		ac = A
		ad = C
		af = aE
		goto v
	case 1:
		bL = aA
		aJ = ag
		aB = F
		S = V
		T = W
		K = G
		U = aE
		goto g
	case 2:
		bK = aA
		aI = ag
		X = V
		ah = W
		ae = aE
		goto e
	case 3:
		hc = aA
		at = aE
		goto ah
	case 4:
		ct = aA
		bt = aE
		goto l
	case 5:
	default:
		fL = c
		h3 = aA
		fM = ag
		fN = F
		fO = V
		h4 = W
		fP = B
		h5 = E
		h6 = D
		fQ = y
		h7 = z
		fR = G
		fS = A
		fT = C
		iO = aE
		goto bZ
	}
	goto R
S:
	gM = 0
	jt = m.G1
	if jt == 2 {
		goto dh
	}
	R = C
	gN = gM
	a4 = float64(0)
di:
	jA = m.G1
	if jA == 2 {
		goto dj
	}
	a7 = gM
dk:
	jH = m.G1
	if jH != 0 {
		goto dl
	}
	d3 = base.B2i32(R == 0)
dm:
	jI = m.G1
	if jI == 0 {
		goto dn
	}
	d4 = d3
do:
	jK = m.G1
	gQ = 0
	if base.B2i32(jK == gQ)|base.B2i32(a7 == gQ) != 0 {
		goto dp
	}
dq:
	jM = m.G1
	if jM == 0 {
		goto dr
	}
	gR = d4
ds:
	jN = m.G1
	if jN == 0 {
		goto dt
	}
	a8 = gR
du:
	jP = m.G1
	if jP == 0 {
		goto dv
	}
dw:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(a7 == 1) != 0 {
		goto dx
	}
	gr = a4
dy:
	jS = m.G1
	if jS == 0 {
		goto dz
	}
	gs = gr
dA:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a7 == 2) != 0 {
		goto dB
	}
	gt = gs
dC:
	jV = m.G1
	if jV == 0 {
		goto dD
	}
	gu = gt
dE:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(a7 == 3) != 0 {
		goto dF
	}
dG:
	jY = m.G1
	if jY == 0 {
		goto dH
	}
	iM = gu
dI:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(a7 == 4) != 0 {
		goto dJ
	}
	gU = R
dK:
	j2 = m.G1
	if j2 == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	kc = m.G1
	if kc == 1 {
		g = c
		h = aA
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = aE
		w = 0
		goto a
	}
	as = bs
	goto T
dh:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 16
	jx = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(d2)))
	jz = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	py = *(*float64)(unsafe.Add(a, uint32(d2)+8))
	R = jy
	gN = jz
	a4 = py
	goto di
c:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = bz
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = R
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = by
	*(*float64)(unsafe.Add(a, uint32(d5)+8)) = cg
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 16
	bs = float64(0)
	goto b
dj:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	a7 = jG
	goto dk
dl:
	d3 = gN
	goto dm
dn:
	if d3 == 0 {
		goto dM
	}
dN:
	gO = 0
	gP = base.B2i32(R&1 == gO)
	if gP == gO {
		goto dO
	}
	d4 = gP
	goto do
dM:
	jJ = base.B2i32(R&3 == 0)
	if R&3 == 0 {
		gR = jJ
		goto ds
	}
	goto dN
dO:
	bs = base.F64_convert_i32_s(R >> 1)
	goto b
dp:
	m.StepsLeft = b - 1
	Fn3930(m, R, 16798671)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		by = d4
		cg = a4
		bz = 0
		goto c
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	jO = *(*int32)(unsafe.Add(a, uint32(R)))
	a8 = jO&31 - 4
	goto du
dv:
	switch a8 {
	case 0:
		goto dP
	case 1:
		gu = a4
		goto dE
	default:
		iM = a4
		goto dI
	case 6:
	case 11:
		gs = a4
		goto dA
	}
	goto dw
dP:
	pz = *(*float64)(unsafe.Add(a, uint32(R+12)))
	bs = pz
	goto b
dx:
	m.StepsLeft = b - 1
	pA = Fn3195(m, R)
	a = m.M
	b = m.StepsLeft
	gS = 1
	jR = m.G1
	if jR == gS {
		by = a8
		cg = a4
		bz = gS
		goto c
	}
	gr = pA
	goto dy
dz:
	bs = gr
	goto b
dB:
	m.StepsLeft = b - 1
	pB = Fn6006(m, R)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		by = a8
		cg = gs
		bz = 2
		goto c
	}
	gt = pB
	goto dC
dD:
	bs = gt
	goto b
dF:
	m.StepsLeft = b - 1
	Fn3930(m, R, 16798671)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		by = a8
		cg = gu
		bz = 3
		goto c
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	gT = 4
	m.StepsLeft = b - 1
	j0 = Fn5985(m, R, gT, 16798671, 3505)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		by = a8
		cg = iM
		bz = gT
		goto c
	}
	gU = j0
	goto dK
dL:
	pC = *(*float64)(unsafe.Add(a, uint32(gU+12)))
	bs = pC
	goto b
U:
	gV = base.F64_ne(as, as)
	if gV != 0 {
		d6 = gV
		goto x
	}
	gW = base.F64_eq(base.F64_abs(as), math.Float64frombits(uint64(0x7ff0000000000000)))
	if gW != 0 {
		ct = gW
		bt = as
		goto l
	}
	gX = base.F64_lt(as, float64(2.298874e+06))
	if gX != 0 {
		d6 = gX
		goto x
	}
	gY = base.B2i32(base.F64_gt(as, float64(2.426355e+06)) == 0)
	if base.F64_gt(as, float64(2.426355e+06)) == 0 {
		ct = gY
		bt = as
		goto l
	}
	d6 = gY
x:
	d7 = d6
	goto V
W:
	bA = 0
	kf = m.G1
	if kf == 2 {
		goto dQ
	}
	bC = 16897266
	a9 = bA
	gZ = bA
	g0 = bA
	d8 = bA
dR:
	kp = m.G1
	if kp == 2 {
		goto dS
	}
	cp = bA
dT:
	kw = m.G1
	if kw == 0 {
		goto dU
	}
	d9 = gZ
	aG = g0
dV:
	kA = m.G1
	if kA == 0 {
		goto dW
	}
	cq = d9
dX:
	kB = m.G1
	g2 = 0
	if base.B2i32(kB == g2)|base.B2i32(cp == g2) != 0 {
		goto dY
	}
	cr = cq
dZ:
	kE = m.G1
	if kE == 0 {
		goto d0
	}
	cs = d8
d1:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(cp == 1) != 0 {
		goto d2
	}
	ea = a9
d3:
	kJ = m.G1
	if kJ == 0 {
		goto d4
	}
	eb = bC
	ec = ea
	ed = cr
d5:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(cp == 2) != 0 {
		goto d6
	}
y:
	kP = m.G1
	if kP == 0 {
		goto d7
	}
z:
	g5 = 1
	kZ = m.G1
	if kZ == g5 {
		g = c
		h = d7
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = as
		w = g5
		goto a
	}
	goto X
dQ:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 20
	kj = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(bB)))
	kl = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	km = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = kk
	a9 = ko
	gZ = kl
	g0 = km
	d8 = kn
	goto dR
r:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = ei
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ee
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = eh
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 20
	goto z
dS:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	cp = kv
	goto dT
dU:
	kx = m.G0
	g1 = kx - 16
	m.G0 = g1
	m.StepsLeft = b - 1
	ky = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	d9 = base.B2i32(kz&-3 == 0)
	aG = g1
	goto dV
dW:
	if d9 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a9
	cq = aG + 8
	goto dX
dY:
	m.StepsLeft = b - 1
	kC = Fn8720(m, cq)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		ee = bC
		ef = a9
		eg = cq
		eh = d8
		ei = 0
		goto r
	}
	cr = kC
	goto dZ
d0:
	kF = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	cs = kF
	goto d1
d2:
	m.StepsLeft = b - 1
	kH = Fn3894(m, 0, cr, cs, bC, a9)
	a = m.M
	b = m.StepsLeft
	g3 = 1
	kI = m.G1
	if kI == g3 {
		ee = bC
		ef = a9
		eg = cr
		eh = cs
		ei = g3
		goto r
	}
	ea = kH
	goto d3
d4:
	kK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = ea
	kL = *(*int32)(unsafe.Add(a, _consts[2]))
	eb = kK
	ec = kL
	ed = aG + 12
	goto d5
d6:
	g4 = 1
	m.StepsLeft = b - 1
	kN = Fn8603(m, eb, ec, g4, ed)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == g4 {
		ee = eb
		ef = ec
		eg = ed
		eh = cs
		ei = 2
		goto r
	}
	goto y
d7:
	m.G0 = aG + 16
	goto z
Y:
	iN = as
	goto Z
aa:
	cu = ct
	goto ab
ac:
	m.StepsLeft = b - 1
	k3 = Fn375(m, B, cu)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		g = c
		h = cu
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = bt
		w = 2
		goto a
	}
	cv = k3
	goto ad
ae:
	if cv != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 0
	goto af
ag:
	bE = 0
	k7 = m.G1
	if k7 == 2 {
		goto d8
	}
	bG = 16897321
	ba = bE
	g6 = bE
	g7 = bE
	ej = bE
d9:
	lh = m.G1
	if lh == 2 {
		goto ea
	}
	cw = bE
eb:
	lo = m.G1
	if lo == 0 {
		goto ec
	}
	ek = g6
	aH = g7
ed:
	ls = m.G1
	if ls == 0 {
		goto ee
	}
	cx = ek
ef:
	lt = m.G1
	g9 = 0
	if base.B2i32(lt == g9)|base.B2i32(cw == g9) != 0 {
		goto eg
	}
	cy = cx
eh:
	lw = m.G1
	if lw == 0 {
		goto ei
	}
	cz = ej
ej:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(cw == 1) != 0 {
		goto ek
	}
	el = ba
el:
	lB = m.G1
	if lB == 0 {
		goto em
	}
	em = bG
	en = el
	eo = cy
en:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(cw == 2) != 0 {
		goto eo
	}
A:
	lH = m.G1
	if lH == 0 {
		goto ep
	}
B:
	lR = m.G1
	if lR == 1 {
		g = c
		h = cv
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = bt
		w = 3
		goto a
	}
	goto t
d8:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 20
	lb = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(bF)))
	ld = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	le = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	lg = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = lc
	ba = lg
	g6 = ld
	g7 = le
	ej = lf
	goto d9
s:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = et
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ep
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = es
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 20
	goto B
ea:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	cw = ln
	goto eb
ec:
	lp = m.G0
	g8 = lp - 16
	m.G0 = g8
	m.StepsLeft = b - 1
	lq = Fn8619(m)
	a = m.M
	b = m.StepsLeft
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ek = base.B2i32(lr&-3 == 0)
	aH = g8
	goto ed
ee:
	if ek != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ba
	cx = aH + 8
	goto ef
eg:
	m.StepsLeft = b - 1
	lu = Fn8720(m, cx)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		ep = bG
		eq = ba
		er = cx
		es = ej
		et = 0
		goto s
	}
	cy = lu
	goto eh
ei:
	lx = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	cz = lx
	goto ej
ek:
	m.StepsLeft = b - 1
	lz = Fn3894(m, 0, cy, cz, bG, ba)
	a = m.M
	b = m.StepsLeft
	ha = 1
	lA = m.G1
	if lA == ha {
		ep = bG
		eq = ba
		er = cy
		es = cz
		et = ha
		goto s
	}
	el = lz
	goto el
em:
	lC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = el
	lD = *(*int32)(unsafe.Add(a, _consts[2]))
	em = lC
	en = lD
	eo = aH + 12
	goto en
eo:
	hb = 1
	m.StepsLeft = b - 1
	lF = Fn8603(m, em, en, hb, eo)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == hb {
		ep = em
		eq = en
		er = eo
		es = cz
		et = 2
		goto s
	}
	goto A
ep:
	m.G0 = aH + 16
	goto B
ai:
	lT = *(*int32)(unsafe.Add(a, _consts[3]))
	cA = lT
	goto aj
ak:
	m.StepsLeft = b - 1
	lV = Fn5966(m, y, cA)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		g = c
		h = cA
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = at
		w = 4
		goto a
	}
	cB = lV
	goto al
am:
	lY = base.B2i32(cB&-3 == 0)
	if cB&-3 == 0 {
		hV = lY
		ey = ag
		ez = F
		eA = V
		eB = W
		eC = B
		eD = E
		eE = D
		eF = y
		eG = z
		eH = G
		eI = A
		eJ = C
		gv = at
		goto bp
	}
	cC = d + 172
	goto an
ao:
	m.StepsLeft = b - 1
	l3 = Fn376(m, y, cC)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		g = c
		h = cC
		i = e
		j = ag
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = at
		w = 5
		goto a
	}
	bb = l3
	goto ap
aq:
	bI = ag
	goto ar
at:
	m.StepsLeft = b - 1
	l8 = Fn5792(m, bb)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		g = c
		h = bb
		i = e
		j = bI
		k = F
		l = V
		n = W
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = at
		w = 6
		goto a
	}
	he = l8
	goto au
av:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+172))
	eu = base.B2i32(hf == 0)
	ak = hf
	goto aw
ax:
	if eu != 0 {
		goto C
	}
	if ak&3 != 0 {
		goto C
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ak)))
	bc = bI
	hk = mc & 31
eq:
	hl = hk - 10
	switch hl {
	case 0:
		bJ = hl
		be = bc
		goto d
	default:
	case 5:
		goto er
	case 11:
		goto es
	}
et:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 1
	md = *(*int32)(unsafe.Add(a, _consts[4]))
	cD = md
	bd = d + 144
	goto ay
er:
	hn = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	ho = base.B2i32(hn != 1)
	if hn != 1 {
		bJ = ho
		be = bc
		goto d
	}
	bK = ho
	aI = bc
	X = aP
	ah = 1
	ae = at
	goto e
es:
	hm = base.B2i32(2 <= uint32(ak))
	if 2 <= uint32(ak) {
		bJ = hm
		be = bc
		goto d
	}
	bK = hm
	aI = bc
	X = aP
	ah = 1
	ae = at
	goto e
C:
	hg = base.I32_rotl(ak, int32(31))
	hh = base.B2i32(5 < uint32(hg))
	hi = 1
	if hi<<(uint(hg)%32)&43 != 0 {
		goto eu
	}
	hj = hi
ev:
	if hj == 0 {
		goto et
	}
	bc = hh
	hk = ak&1 | 20
	goto eq
eu:
	hj = hh
	goto ev
az:
	hp = 1
	m.StepsLeft = b - 1
	mf = Fn8516(m, ak, cD, hp, bd)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == hp {
		g = c
		h = cD
		i = e
		j = bd
		k = F
		l = aP
		n = ak
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = at
		w = 7
		goto a
	}
	cE = mf
	goto aA
aB:
	hq = base.B2i32(cE == 0)
	if cE == 0 {
		bJ = hq
		be = bd
		goto d
	}
	bK = hq
	aI = bd
	X = aP
	ah = 1
	ae = at
	goto e
aC:
	pD = *(*float64)(unsafe.Add(a, _consts[5]))
	ev = base.F64_lt(pD, base.F64_convert_i32_u(c))
	if ev != 0 {
		hW = c
		eK = ev
		eL = be
		eM = F
		eN = aP
		eO = ak
		eP = B
		eQ = E
		eR = D
		eS = y
		eT = z
		eU = G
		eV = A
		eW = C
		gw = at
		goto bv
	}
	hr = ev
	goto aD
aE:
	mk = *(*int32)(unsafe.Add(a, _consts[3]))
	cF = mk
	goto aF
aG:
	m.StepsLeft = b - 1
	mm = Fn5966(m, A, cF)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		g = c
		h = cF
		i = e
		j = aI
		k = F
		l = X
		n = ah
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = ae
		w = 8
		goto a
	}
	cG = mm
	goto aH
aI:
	mp = base.B2i32(cG&-3 == 0)
	if cG&-3 == 0 {
		hX = c
		hY = mp
		eX = aI
		eY = F
		eZ = X
		e0 = ah
		e1 = B
		e2 = E
		e3 = D
		e4 = y
		e5 = z
		e6 = G
		e7 = A
		e8 = C
		gx = ae
		goto bB
	}
	cH = d + 172
	goto aJ
aK:
	m.StepsLeft = b - 1
	mr = Fn377(m, A, cH)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		g = c
		h = cH
		i = e
		j = aI
		k = F
		l = X
		n = ah
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = ae
		w = 9
		goto a
	}
	bf = mr
	goto aL
aM:
	cI = aI
	goto aN
aP:
	m.StepsLeft = b - 1
	mw = Fn5792(m, bf)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		g = c
		h = bf
		i = e
		j = cI
		k = F
		l = X
		n = ah
		o = B
		p = E
		q = D
		r = y
		s = z
		t = G
		u = A
		v = C
		x = ae
		w = 10
		goto a
	}
	ht = mw
	goto aQ
aR:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+172))
	O = hu
	ew = base.B2i32(hu == 0)
	goto aS
aT:
	if ew != 0 {
		goto D
	}
	if O&3 != 0 {
		goto D
	}
	mA = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = mA & 31
ew:
	hx = aR - 10
	switch hx {
	case 0:
		bh = hx
		bi = aR
		goto f
	default:
	case 5:
		goto ex
	case 11:
		goto ey
	}
ez:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 1
	mB = *(*int32)(unsafe.Add(a, _consts[4]))
	cJ = mB
	bg = d + 128
	goto aU
ex:
	hz = *(*int32)(unsafe.Add(a, uint32(O+12)))
	hA = base.B2i32(hz != 1)
	if hz != 1 {
		bh = hA
		bi = aR
		goto f
	}
	bL = O
	aJ = hA
	aB = aR
	S = X
	T = ah
	K = aQ
	U = ae
	goto g
ey:
	hy = base.B2i32(2 <= uint32(O))
	if 2 <= uint32(O) {
		bh = hy
		bi = aR
		goto f
	}
	bL = O
	aJ = hy
	aB = aR
	S = X
	T = ah
	K = aQ
	U = ae
	goto g
D:
	hv = base.I32_rotl(O, int32(31))
	if int32(1)<<(uint(hv)%32)&43 != 0 {
		goto eA
	}
	hw = 0
eB:
	if hw != 0 {
		goto ez
	}
	aR = O&1 | 20
	goto ew
eA:
	hw = base.B2i32(uint32(hv) <= 5)
	goto eB
aV:
	hB = 1
	m.StepsLeft = b - 1
	mD = Fn8516(m, O, cJ, hB, bg)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == hB {
		g = c
		h = O
		i = e
		j = cJ
		k = bg
		l = X
		n = ah
		o = B
		p = E
		q = D
		r = y
		s = z
		t = aQ
		u = A
		v = C
		x = ae
		w = 11
		goto a
	}
	cK = mD
	goto aW
aX:
	hC = base.B2i32(cK == 0)
	if cK == 0 {
		bh = hC
		bi = bg
		goto f
	}
	bL = O
	aJ = hC
	aB = bg
	S = X
	T = ah
	K = aQ
	U = ae
	goto g
aY:
	hD = base.B2i32(4 <= uint32(c))
	if 4 <= uint32(c) {
		hZ = c
		e9 = hD
		fa = bh
		fb = bi
		fc = X
		fd = O
		fe = B
		ff = E
		fg = D
		fh = y
		fi = z
		fj = aQ
		fk = A
		fl = C
		gy = ae
		goto bH
	}
	hE = hD
	hF = O
	goto aZ
a0:
	mI = *(*int32)(unsafe.Add(a, _consts[3]))
	cL = mI
	goto a1
a2:
	m.StepsLeft = b - 1
	mK = Fn5966(m, z, cL)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		g = c
		h = cL
		i = e
		j = aJ
		k = aB
		l = S
		n = T
		o = B
		p = E
		q = D
		r = y
		s = z
		t = K
		u = A
		v = C
		x = U
		w = 12
		goto a
	}
	cM = mK
	goto a3
a4:
	mN = base.B2i32(cM&-3 == 0)
	if cM&-3 == 0 {
		h0 = c
		h1 = mN
		fm = aJ
		fn = aB
		fo = S
		fp = T
		fq = B
		fr = E
		fs = D
		ft = y
		fu = z
		fv = K
		fw = A
		fx = C
		gz = U
		goto bN
	}
	cN = d + 172
	goto a5
a6:
	m.StepsLeft = b - 1
	mP = Fn378(m, z, cN)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		g = c
		h = cN
		i = e
		j = aJ
		k = aB
		l = S
		n = T
		o = B
		p = E
		q = D
		r = y
		s = z
		t = K
		u = A
		v = C
		x = U
		w = 13
		goto a
	}
	bj = mP
	goto a7
a8:
	cO = aJ
	goto a9
bb:
	m.StepsLeft = b - 1
	mU = Fn5792(m, bj)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		g = c
		h = bj
		i = e
		j = cO
		k = aB
		l = S
		n = T
		o = B
		p = E
		q = D
		r = y
		s = z
		t = K
		u = A
		v = C
		x = U
		w = 14
		goto a
	}
	hH = mU
	goto bc
bd:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+172))
	P = hI
	ex = base.B2i32(hI == 0)
	goto be
bf:
	if ex != 0 {
		goto E
	}
	if P&3 != 0 {
		goto E
	}
	mY = *(*int32)(unsafe.Add(a, uint32(P)))
	bk = E
	hN = mY & 31
eC:
	hO = hN - 10
	switch hO {
	case 0:
		cR = hO
		cS = bk
		goto n
	default:
	case 5:
		goto eD
	case 11:
		goto eE
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	mZ = *(*int32)(unsafe.Add(a, _consts[4]))
	cP = mZ
	bM = d + 112
	goto bg
eD:
	hQ = *(*int32)(unsafe.Add(a, uint32(P+12)))
	hR = base.B2i32(hQ != 1)
	if hQ != 1 {
		cR = hR
		cS = bk
		goto n
	}
	df = c
	dg = P
	dh = hR
	di = aK
	bN = S
	bO = T
	dj = B
	dk = bk
	dl = D
	dm = y
	dn = z
	bP = K
	do = A
	dp = C
	dO = U
	goto m
eE:
	hP = base.B2i32(uint32(P) < 2)
	if uint32(P) < 2 {
		df = c
		dg = P
		dh = hP
		di = aK
		bN = S
		bO = T
		dj = B
		dk = bk
		dl = D
		dm = y
		dn = z
		bP = K
		do = A
		dp = C
		dO = U
		goto m
	}
	cR = hP
	cS = bk
	goto n
E:
	hJ = base.I32_rotl(P, int32(31))
	hK = base.B2i32(5 < uint32(hJ))
	hL = 1
	if hL<<(uint(hJ)%32)&43 != 0 {
		goto eG
	}
	hM = hL
eH:
	if hM == 0 {
		goto eF
	}
	bk = hK
	hN = P&1 | 20
	goto eC
eG:
	hM = hK
	goto eH
bh:
	hS = 1
	m.StepsLeft = b - 1
	m1 = Fn8516(m, P, cP, hS, bM)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == hS {
		g = c
		h = P
		i = e
		j = cP
		k = aK
		l = S
		n = T
		o = B
		p = bM
		q = D
		r = y
		s = z
		t = K
		u = A
		v = C
		x = U
		w = 15
		goto a
	}
	cQ = m1
	goto bi
bj:
	hT = m3
	goto bk
bl:
	hU = base.B2i32(3 <= uint32(c))
	if 3 <= uint32(c) {
		h2 = c
		fy = P
		fz = K
		fA = aK
		fB = hU
		fC = T
		fD = B
		fE = S
		fF = D
		fG = y
		fH = z
		fI = K
		fJ = A
		fK = C
		gA = U
		goto bT
	}
	ai = c
	aj = P
	Y = K
	L = aK
	fV = hU
	bl = T
	Z = B
	aa = S
	aL = D
	ab = y
	bm = z
	au = K
	ac = A
	ad = C
	af = U
	goto v
bm:
	m.StepsLeft = b - 1
	Fn8492(m, c, 0, 6)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		g = c
		h = cT
		i = e
		j = cU
		k = cV
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = c4
		v = c5
		x = dN
		w = 16
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16890793
	m9 = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = m9
	c7 = d + 16
	goto br
bs:
	m.StepsLeft = b - 1
	Fn3887(m, c6, 16967051, c7)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		g = c6
		h = c7
		i = e
		j = ey
		k = ez
		l = eA
		n = eB
		o = eC
		p = eD
		q = eE
		r = eF
		s = eG
		t = eH
		u = eI
		v = eJ
		x = gv
		w = 17
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	ne = *(*int32)(unsafe.Add(a, _consts[6]))
	c8 = ne
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3887(m, c8, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		g = c8
		h = eK
		i = e
		j = eL
		k = eM
		l = eN
		n = eO
		o = eP
		p = eQ
		q = eR
		r = eS
		s = eT
		t = eU
		u = eV
		v = eW
		x = gw
		w = 18
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16866808
	nj = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = nj
	da = d + 32
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3887(m, c9, 16967051, da)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		g = c9
		h = da
		i = e
		j = eX
		k = eY
		l = eZ
		n = e0
		o = e1
		p = e2
		q = e3
		r = e4
		s = e5
		t = e6
		u = e7
		v = e8
		x = gx
		w = 19
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	no = *(*int32)(unsafe.Add(a, _consts[6]))
	db = no
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3887(m, db, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		g = db
		h = e9
		i = e
		j = fa
		k = fb
		l = fc
		n = fd
		o = fe
		p = ff
		q = fg
		r = fh
		s = fi
		t = fj
		u = fk
		v = fl
		x = gy
		w = 20
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16819813
	nt = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = nt
	dd = d + 48
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3887(m, dc, 16967051, dd)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		g = dc
		h = dd
		i = e
		j = fm
		k = fn
		l = fo
		n = fp
		o = fq
		p = fr
		q = fs
		r = ft
		s = fu
		t = fv
		u = fw
		v = fx
		x = gz
		w = 21
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	ny = *(*int32)(unsafe.Add(a, _consts[6]))
	de = ny
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3887(m, de, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		g = de
		h = fy
		i = e
		j = fz
		k = fA
		l = fB
		n = fC
		o = fD
		p = fE
		q = fF
		r = fG
		s = fH
		t = fI
		u = fJ
		v = fK
		x = gA
		w = 22
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	h8 = 1
	fU = 0
	gb = fL
	I = h8
	gc = fM
	dB = fN
	dC = fO
	aw = fU
	aM = fP
	ax = fU
	ay = fU
	dD = fQ
	bW = h8
	dE = fR
	aN = fS
	aO = fT
	aF = float64(2.299161e+06)
	goto w
b1:
	h9 = bO
	ia = bP
	ib = bN
	goto b2
b3:
	nF = *(*int32)(unsafe.Add(a, _consts[3]))
	dq = nF
	goto b4
b5:
	m.StepsLeft = b - 1
	nH = Fn5966(m, aL, dq)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = dq
		n = bl
		o = Z
		p = aa
		q = aL
		r = ab
		s = bm
		t = au
		u = ac
		v = ad
		x = af
		w = 23
		goto a
	}
	fW = nH
	goto b6
b7:
	dr = fW
	goto b8
b9:
	if dr != 0 {
		f0 = dr
		f1 = bl
		f2 = aL
		f3 = bm
		f4 = au
		goto cm
	}
	ds = d + 172
	goto ca
cb:
	m.StepsLeft = b - 1
	nM = Fn347(m, aL, ds)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = ds
		n = bl
		o = Z
		p = aa
		q = aL
		r = ab
		s = bm
		t = au
		u = ac
		v = ad
		x = af
		w = 24
		goto a
	}
	av = nM
	goto cc
cd:
	ic = *(*int32)(unsafe.Add(a, uint32(d)+172))
	fX = base.B2i32(ic == 0)
	H = ic
	goto ce
cf:
	if fX != 0 {
		goto F
	}
	if H&3 != 0 {
		goto F
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = nQ & 31
eI:
	fZ = aS - 10
	switch fZ {
	case 0:
		aT = ai
		bS = aj
		aU = fZ
		aC = H
		aV = aS
		aW = av
		aX = au
		goto h
	default:
		ih = aS
	case 5:
		goto eJ
	case 11:
		ij = fZ
		du = aS
		dv = au
		goto ck
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 1
	nR = *(*int32)(unsafe.Add(a, _consts[4]))
	dt = nR
	bQ = ih
	bn = d + 96
	goto cg
eJ:
	ie = *(*int32)(unsafe.Add(a, uint32(H+12)))
	ig = base.B2i32(ie != 1)
	if ie != 1 {
		aT = ai
		bS = aj
		aU = ig
		aC = H
		aV = aS
		aW = av
		aX = au
		goto h
	}
	bT = ai
	al = aj
	bo = ig
	bU = H
	bp = aS
	ao = av
	ap = au
	goto i
F:
	fY = base.I32_rotl(H, int32(31))
	if int32(1)<<(uint(fY)%32)&43 != 0 {
		goto eL
	}
	id = 0
eM:
	if id != 0 {
		ih = fY
		goto eK
	}
	aS = H&1 | 20
	goto eI
eL:
	id = base.B2i32(uint32(fY) <= 5)
	goto eM
ch:
	ii = 1
	m.StepsLeft = b - 1
	nT = Fn8516(m, H, dt, ii, bn)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == ii {
		g = ai
		h = aj
		i = e
		j = Y
		k = L
		l = dt
		n = H
		o = Z
		p = aa
		q = bQ
		r = ab
		s = av
		t = bn
		u = ac
		v = ad
		x = af
		w = 25
		goto a
	}
	bR = nT
	goto ci
cj:
	if bR != 0 {
		bT = ai
		al = aj
		bo = bR
		bU = H
		bp = bQ
		ao = av
		ap = bn
		goto i
	}
	aT = ai
	bS = aj
	aU = bR
	aC = H
	aV = bQ
	aW = av
	aX = bn
	goto h
cl:
	ik = base.B2i32(2 <= uint32(H))
	if 2 <= uint32(H) {
		aT = ai
		bS = aj
		aU = ik
		aC = H
		aV = du
		aW = av
		aX = dv
		goto h
	}
	bT = ai
	al = aj
	bo = ik
	bU = H
	bp = du
	ao = av
	ap = dv
	goto i
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 16893006
	nY = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = nY
	dx = d - -64
	goto co
cp:
	m.StepsLeft = b - 1
	Fn3887(m, dw, 16967051, dx)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		g = dw
		h = dx
		i = e
		j = Y
		k = L
		l = f0
		n = f1
		o = Z
		p = aa
		q = f2
		r = ab
		s = f3
		t = f4
		u = ac
		v = ad
		x = af
		w = 26
		goto a
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	n3 = base.B2i32(uint32(aT) < 2)
	if uint32(aT) < 2 {
		bT = n3
		al = aC
		bo = aU
		bU = aC
		bp = aV
		ao = aW
		ap = aX
		goto i
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[6]))
	dy = n4
	f5 = aC
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn3887(m, dy, 16840193, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		g = dy
		h = f5
		i = e
		j = Y
		k = L
		l = aU
		n = aC
		o = Z
		p = aa
		q = aV
		r = ab
		s = aW
		t = aX
		u = ac
		v = ad
		x = af
		w = 27
		goto a
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	if L < 0 {
		goto eN
	}
	aq = L
eO:
	n9 = base.B2i32(24 < uint32(aq))
	if 24 < uint32(aq) {
		b1 = n9
		b2 = al
		b3 = e
		b4 = Y
		b5 = L
		b6 = bo
		b7 = aq
		b8 = Z
		b9 = aa
		ca = bp
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		ch = af
		goto j
	}
	bV = base.B2i32(Y < 0)
	if Y < 0 {
		goto eP
	}
	aD = Y
eQ:
	oa = base.B2i32(59 < uint32(aD))
	if 59 < uint32(aD) {
		b1 = oa
		b2 = al
		b3 = e
		b4 = Y
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aa
		ca = aD
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		ch = af
		goto j
	}
	dz = base.B2i32(aa < 0)
	if aa < 0 {
		goto eR
	}
	aY = aa
eS:
	ob = base.B2i32(59 < uint32(aY))
	if 59 < uint32(aY) {
		b1 = ob
		b2 = al
		b3 = e
		b4 = dz
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aY
		ca = aD
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		ch = af
		goto j
	}
	oc = base.B2i32(aq != 24)
	if aq != 24 {
		gb = oc
		I = al
		gc = dz
		dB = L
		dC = bV
		aw = aq
		aM = Z
		ax = aY
		ay = aD
		dD = ab
		bW = ao
		dE = ap
		aN = ac
		aO = ad
		aF = af
		goto w
	}
	il = aY | aD
	if il != 0 {
		b1 = il
		b2 = al
		b3 = e
		b4 = dz
		b5 = L
		b6 = bV
		b7 = aq
		b8 = Z
		b9 = aY
		ca = aD
		cb = ab
		cc = ao
		cd = ap
		ce = ac
		cf = ad
		ch = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 3
	dA = d + 80
	f6 = dz
	f7 = bV
	f8 = aq
	f9 = 0
	ga = aD
	goto cy
eN:
	aq = L + 24
	goto eO
eP:
	aD = Y + 60
	goto eQ
eR:
	aY = aa + 60
	goto eS
cz:
	im = 1
	m.StepsLeft = b - 1
	oe = Fn8516(m, al, 43, im, dA)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == im {
		g = dA
		h = al
		i = e
		j = f6
		k = L
		l = f7
		n = f8
		o = Z
		p = f9
		q = ga
		r = ab
		s = ao
		t = ap
		u = ac
		v = ad
		x = af
		w = 28
		goto a
	}
	in = oe
	goto cA
cB:
	io = 0
	ip = io
	iq = io
	goto cC
cD:
	dF = d + 164
	dG = d + 160
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn348(m, bW, dF, dG)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		g = dF
		h = I
		i = e
		j = dG
		k = dB
		l = dC
		n = aw
		o = aM
		p = ax
		q = ay
		r = dD
		s = bW
		t = dE
		u = aN
		v = aO
		x = aF
		w = 29
		goto a
	}
	goto cG
cH:
	ir = aw * 3600
	is = *(*int32)(unsafe.Add(a, uint32(d)+168))
	gd = ir + (ax + ay*60) - is
	ol = *(*int32)(unsafe.Add(a, uint32(d)+164))
	om = *(*int32)(unsafe.Add(a, uint32(d)+160))
	ge = gd
	gf = ir
	am = ol
	aZ = om
	dH = base.B2i32(0 <= gd)
	a0 = is
	a1 = base.B2i32(86399 < uint32(gd))
	goto cI
cJ:
	gg = 0
	oo = m.G1
	if oo == 2 {
		goto eT
	}
	gh = e
	gi = 36
	dI = 17197188
	it = gg
	iu = gg
eU:
	oy = m.G1
	if oy == 2 {
		goto eV
	}
	iv = gg
eW:
	oF = m.G1
	if oF == 0 {
		goto eX
	}
	gk = it
	gl = iu
eY:
	oK = m.G1
	ix = 0
	if base.B2i32(oK == ix)|base.B2i32(iv == ix) != 0 {
		goto eZ
	}
	iy = dI
e0:
	oN = m.G1
	if oN == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	oX = m.G1
	if oX == 1 {
		g = ge
		h = I
		i = e
		j = gf
		k = am
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		r = dH
		s = a0
		t = a1
		u = aN
		v = aO
		x = aF
		w = 30
		goto a
	}
	an = iz
	goto cK
eT:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 20
	os = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = *(*int32)(unsafe.Add(a, uint32(bX)))
	ou = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	gh = ot
	gi = ou
	dI = ov
	it = ox
	iu = ow
	goto eU
e2:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = 0
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = gh
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = gl
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = gk
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 20
	iz = 0
	goto G
eV:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 4
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	iv = oE
	goto eW
eX:
	oG = m.G0
	gj = oG - 16
	m.G0 = gj
	iw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = iw
	oH = *(*int32)(unsafe.Add(a, uint32(iw+28)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH+12)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI+328)))
	gk = oJ
	gl = gj
	goto eY
eZ:
	m.StepsLeft = b - 1
	oL = Fn4368(m, gk, gh, gi, dI)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		goto e2
	}
	iy = oL
	goto e0
e1:
	m.G0 = gl + 16
	iz = iy
	goto G
cL:
	iA = an + 20
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if oZ&1 == 0 {
		goto e3
	}
	gm = iA
e4:
	if dH != 0 {
		goto e5
	}
	iB = -1
e6:
	if am == 0 {
		a2 = am
		goto k
	}
	if am&3 != 0 {
		a2 = am
		goto k
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if o1&31 != 15 {
		a2 = am
		goto k
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(am+16)))
	if o2 != 3 {
		a2 = am
		goto k
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(am+12)))
	a2 = o3
k:
	*(*int32)(unsafe.Add(a, uint32(gm)+8)) = a2
	ar = gm
	bq = base.B2i32(a2 == 0)
	a3 = a2
	br = aZ + iB
	goto cM
e3:
	o0 = *(*int32)(unsafe.Add(a, uint32(iA)))
	gm = o0
	goto e4
e5:
	iB = a1
	goto e6
cN:
	if bq != 0 {
		goto o
	}
	if a3&3 != 0 {
		goto o
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4361(m, an, a3)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		g = ar
		h = I
		i = bq
		j = an
		k = a3
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		x = aF
		w = 31
		goto a
	}
	goto o
cQ:
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = 1
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = gn
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(ar))) = 137
	*(*float32)(unsafe.Add(a, uint32(ar)+12)) = base.F32_demote_f64(aF)
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ax | (ay<<6 | aw<<12)
	gp = base.B2i32(I == gn)
	goto cR
cS:
	if gp != 0 {
		goto H
	}
	if I&3 != 0 {
		goto H
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(I)))
	iE = o9 & 31
e7:
	iF = iE - 10
	switch iF {
	case 0:
		bZ = iF
		goto q
	default:
	case 5:
		goto e8
	case 11:
		goto e9
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	pa = *(*int32)(unsafe.Add(a, _consts[4]))
	dJ = pa
	goto cT
e8:
	iH = *(*int32)(unsafe.Add(a, uint32(I+12)))
	iI = base.B2i32(iH != 1)
	if iH != 1 {
		bZ = iI
		goto q
	}
	dL = iI
	b0 = an
	goto p
e9:
	iG = base.B2i32(2 <= uint32(I))
	if 2 <= uint32(I) {
		bZ = iG
		goto q
	}
	dL = iG
	b0 = an
	goto p
H:
	iC = base.I32_rotl(I, int32(31))
	if int32(1)<<(uint(iC)%32)&43 != 0 {
		goto fb
	}
	iD = 0
fc:
	if iD != 0 {
		goto fa
	}
	iE = I&1 | 20
	goto e7
fb:
	iD = base.B2i32(uint32(iC) <= 5)
	goto fc
cU:
	iJ = 1
	m.StepsLeft = b - 1
	pc = Fn8516(m, I, dJ, iJ, d)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == iJ {
		g = dJ
		h = I
		i = bq
		j = an
		k = a3
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		x = aF
		w = 32
		goto a
	}
	dK = pc
	goto cV
cW:
	iK = pe
	goto cX
cY:
	m.StepsLeft = b - 1
	pg = Fn279(m, an, I)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		g = bZ
		h = I
		i = bq
		j = an
		k = a3
		l = aZ
		n = aw
		o = aM
		p = ax
		q = ay
		r = br
		s = a0
		t = a1
		u = aN
		v = aO
		x = aF
		w = 33
		goto a
	}
	iL = pg
	goto cZ
c0:
	m.G0 = d + 176
	m.StepsLeft = b
	return b0
c1:
	pk = *(*int32)(unsafe.Add(a, _consts[6]))
	gq = pk
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn3887(m, gq, 16869807, 0)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		g = gq
		h = b2
		i = b3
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
		u = ce
		v = cf
		x = ch
		w = 34
		goto a
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eU, eV, eW, eX, eY, C, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, z, w, x, y, u, cU, cV, cW, cX, bC, e9, fa, fb, fc, fd int32
	var fe, ff, e, fg, fh, cY, cZ, bD, bE, r, fi, c0, c1, bF, fj, c2 int32
	var c3, c4, c, ay, W, fk, K, bG, c5, fl, c6, c7, bH, fm, fn, c8 int32
	var X, c9, fo, bI, Y, bJ, fp, da, db, fq, fr, fs, ft, fu, bK, fv int32
	var fw, fx, az, bL, dc, fy, fz, fA, fB, fC, fD, fE, dd, fF, fG, bM int32
	var fH, de, fI, fJ, df, fK, fL, fM, fN, fO, fP, fQ, bN, fR, fS, fT int32
	var dg, fU, bO, fV, fW, aA, aB, fX, bP, fY, fZ, dh, f0, di, dj, dk int32
	var aC, d, f, f1, t, f2, f3, aD, f4, f5, f6, bQ, f7, Z, dl, f8 int32
	var aE, f9, ga, aa, gb, dm, gc, gd, ge, gf, gg, bR, gh, gi, gj, aF int32
	var bS, dn, gk, gl, gm, gn, gp, gq, gr, do, gs, gt, bT, gu, dp, gv int32
	var gw, dq, gx, gy, gz, gA, gB, gC, gD, bU, gE, gF, gG, dr, gH, bV int32
	var gI, gJ, aG, aH, gK, ds, gL, gM, dt, gN, aI, du, aJ, gO, gP, ab int32
	var gQ, dv, gR, gS, gT, gU, gV, bW, gW, gX, gY, aK, bX, dw, gZ, g0 int32
	var g1, g2, g3, g4, g5, dx, g6, g7, bY, g8, dy, g9, ha, dz, hb, hc int32
	var hd, he, hf, hg, hh, bZ, hi, hj, hk, dA, hl, b0, hm, hn, aL, ho int32
	var dB, hp, hq, dC, hr, N, dD, aM, hs, dE, ht, aN, aO, hu, dF, b1 int32
	var dG, hv, aP, dH, b2, dI, hw, ac, aQ, b3, aR, hx, dJ, hy, hz, hA int32
	var hB, hC, b4, hD, hE, hF, aS, b5, dK, hG, hH, hI, hJ, hK, hL, hM int32
	var dL, hN, hO, b6, hP, dM, hQ, hR, dN, hS, hT, hU, hV, hW, hX, hY int32
	var b7, hZ, h0, h1, dO, h2, b8, h3, h4, aT, aU, h5, dP, h6, h7, dQ int32
	var b9, ca, cb, cc, h8, h9, D, L, aV, I, ia, dR, ib, aW, ad, ic int32
	var dS, id, dT, dU, aX, dV, dW, dX, ie, ae, cd, aY, ig, dY, ih, ii int32
	var ij, ik, il, ce, im, in, io, aZ, cf, dZ, ip, iq, ir, is, it, iu int32
	var iv, d0, iw, ix, cg, iy, d1, iz, iA, d2, iB, iC, iD, iE, iF, iG int32
	var iH, ch, iI, iJ, iK, d3, iL, ci, iM, iN, a0, a1, iO, d4, iP, iQ int32
	var d5, a2, af, ag, iR, iS, iT, iU, iV, iW, a3, iX, iY, iZ, i0, ah int32
	var d6, cj, ai, i1, i2, i3, i4, i5, i6, i7, d7, i8, i9, a4, ja, d8 int32
	var jb, jc, B, jd, d9, je, jf, jg, jh, ji, jj, jk, jl, a5, jm, jn int32
	var jo, ea, jp, a6, jq, jr, js, jt, ju, jv, aj, jw, jx, jy, jz, jA int32
	var ck, ak, eb, cl, al, jB, jC, jD, jE, jF, jG, jH, ec, jI, jJ, a7 int32
	var jK, ed, jL, jM, A, jN, ee, jO, jP, jQ, jR, jS, jT, jU, jV, am int32
	var jW, jX, jY, ef, jZ, cm, j0, a8, eg, a9, ba, cn, O, j1, co, j2 int32
	var bb, bc, bd, j3, j4, j5, cp, j6, P, eh, be, Q, bf, G, bg, j7 int32
	var j8, bh, j9, cq, ka, kb, cr, kc, kd, bi, ke, cs, kf, kg, ct, kh int32
	var R, ei, bj, S, an, v, bk, ki, kj, bl, kk, kl, km, cu, kn, ko int32
	var bm, kp, kq, kr, cv, ks, kt, ku, kv, ao, ej, ap, T, U, H, V int32
	var kw, bn, kx, ky, aq, kz, ek, kA, kB, kC, kD, kE, cw, kF, kG, kH int32
	var bo, cx, el, kI, kJ, kK, kL, kM, kN, kO, em, kP, kQ, cy, kR, en int32
	var kS, kT, eo, kU, kV, kW, kX, kY, kZ, k0, cz, k1, k2, k3, ep, k4 int32
	var cA, k5, k6, bp, bq, k7, eq, k8, k9, er, la, br, es, cB, lb, lc int32
	var ar, ld, et, le, lf, lg, lh, li, cC, lj, lk, ll, bs, cD, eu, lm int32
	var ln, lo, lp, lq, lr, ls, ev, lt, lu, cE, lv, ew, lw, lx, ex, ly int32
	var lz, lA, lB, lC, lD, lE, cF, lF, lG, lH, ey, lI, cG, lJ, lK, bt int32
	var bu, lL, ez, lM, lN, eA, lO, as, eB, at, au, av, J, aw, lP, bv int32
	var lQ, lR, ax, lS, eC, lT, lU, lV, lW, lX, cH, lY, lZ, l5, bw, cI int32
	var eD, l6, l7, l8, l9, ma, mb, mc, eE, md, me, cJ, mf, eF, mg, mh int32
	var eG, mi, mj, mk, ml, mm, mn, mo, cK, mp, mq, mr, eH, ms, cL, mt int32
	var mu, bx, by, mv, eI, mw, mx, eJ, my, bz, eK, cM, mz, mA, bA, mB int32
	var eL, mC, mD, mE, mF, mG, cN, mH, mI, mJ, bB, cO, eM, mK, mL, mM int32
	var mN, mO, mP, mQ, eN, mR, mS, cP, mT, eO, mU, mV, eP, mW, mX, mY int32
	var mZ, m0, m1, m2, cQ, m3, m4, m5, eQ, m6, cR, m7, m8, cS, cT, m9 int32
	var eR, na, nb, s, nc, g, h, i, j, k, l, n, o, p, q, nd int32
	var ne, nf, ng, nh, ni, E, nj, nk, nl int32
	var eS, nm, nn, eT, no, np int64
	_ = na
	F = 0
	eU = m.G1
	if eU == 2 {
		goto v
	}
	z = l0
	w = l1
	x = l2
	y = l3
	u = l4
	cU = F
	cV = F
	cW = F
	cX = F
	bC = F
w:
	e9 = m.G1
	if e9 == 2 {
		goto x
	}
	e = F
y:
	fg = m.G1
	if fg == 0 {
		goto z
	}
	bD = cU
	bE = cV
	r = cW
A:
	fi = m.G1
	if fi == 0 {
		goto B
	}
	c = bD
	ay = bE
	W = cX
C:
	fk = m.G1
	if fk == 0 {
		goto D
	}
	bI = ay
	Y = W
	bJ = bC
E:
	fp = m.G1
	da = 0
	if base.B2i32(fp == da)|base.B2i32(e == da) != 0 {
		goto F
	}
	bO = bI
G:
	fV = m.G1
	if fV == 0 {
		goto H
	}
	aA = bO
	aB = bJ
I:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	dh = aA
K:
	f0 = m.G1
	if f0 == 0 {
		goto L
	}
	dj = dh
	dk = Y
M:
	aC = dj
	d = dk
	f = aB
c:
	f1 = m.G1
	if f1 != 0 {
		goto N
	}
	t = d&127 - 1
O:
	f2 = m.G1
	if f2 == 0 {
		goto P
	}
	aD = w
Q:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	bQ = z
S:
	f7 = m.G1
	if f7 == 0 {
		goto T
	}
	Z = bQ
	dl = aD
U:
	f8 = m.G1
	if f8 != 0 {
		goto V
	}
	aE = x - 1
W:
	f9 = m.G1
	if f9 == 0 {
		goto X
	}
	aa = aE
Y:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	bV = Z
aa:
	gI = m.G1
	if gI == 0 {
		goto ab
	}
	aG = bV
	aH = x
ac:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	dt = aG
ae:
	gN = m.G1
	if gN == 0 {
		s = c
		goto b
	}
	aI = dt
	du = aa
	aJ = aH
af:
	gO = m.G1
	if gO == 0 {
		goto ag
	}
	ab = du
ah:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 5) != 0 {
		goto ai
	}
	b0 = aI
aj:
	hm = m.G1
	if hm == 0 {
		goto ak
	}
	aL = b0
al:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
	dC = aL
an:
	hr = m.G1
	if hr == 0 {
		s = c
		goto b
	}
	N = dC
	dD = ab
	aM = aJ
ao:
	hs = m.G1
	if hs == 0 {
		goto ap
	}
	aN = dD
	aO = y
aq:
	hu = m.G1
	if hu == 0 {
		goto ar
	}
	ac = N
	aQ = aN
	b3 = aM
	aR = aO
as:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
	b8 = aQ
au:
	h3 = m.G1
	if h3 == 0 {
		goto av
	}
	aT = b8
	aU = b3
aw:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	dQ = ac
ay:
	b9 = dQ
	ca = aT
	cb = aU
	cc = aR
f:
	h8 = m.G1
	if h8 == 0 {
		goto az
	}
	D = b9
	L = ca
	aV = cb
	I = cc
aA:
	ia = m.G1
	if ia == 0 {
		goto aB
	}
	aW = u
	ad = c
aC:
	ic = m.G1
	if ic == 0 {
		goto aD
	}
	ae = aV
	cd = aW
	aY = ad
aE:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 9) != 0 {
		goto aF
	}
	ci = cd
aG:
	iM = m.G1
	if iM == 0 {
		goto aH
	}
	a0 = ci
	a1 = aY
aI:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
	d5 = ae
aK:
	a2 = d5
	af = a0
	ag = a1
g:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
	a6 = a2
aM:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
	cm = ag
aO:
	j0 = m.G1
	if j0 == 0 {
		s = cm
		goto b
	}
	a8 = D
	eg = L
	a9 = a6
	ba = I
	cn = af
	O = cm
aP:
	j1 = m.G1
	if j1 == 0 {
		goto aQ
	}
	bb = eg
	bc = cn
	bd = t
aR:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(e == 13) != 0 {
		goto aS
	}
	cp = a8
aT:
	j6 = m.G1
	if j6 == 0 {
		goto aU
	}
	P = cp
	eh = bb
	be = a9
	Q = ba
	bf = bc
	G = O
	bg = bd
aV:
	j7 = m.G1
	if j7 == 0 {
		goto aW
	}
	bh = eh
aX:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(e == 14) != 0 {
		goto aY
	}
	cr = bh
aZ:
	kc = m.G1
	if kc == 0 {
		goto a0
	}
	bi = cr
a1:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
	ct = P
a3:
	kh = m.G1
	if kh == 0 {
		goto a4
	}
	R = ct
	ei = bi
	bj = be
	S = Q
	an = bf
	v = G
	bk = bg
a5:
	ki = m.G1
	if ki == 0 {
		goto a6
	}
	bl = ei
a7:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(e == 16) != 0 {
		goto a8
	}
	cu = bl
a9:
	kn = m.G1
	if kn == 0 {
		goto ba
	}
	bm = cu
bb:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
	cv = R
bd:
	ks = m.G1
	if ks == 0 {
		goto be
	}
	ao = cv
	ej = bm
	ap = bj
	T = S
	U = an
	H = v
	V = bk
bf:
	kw = m.G1
	if kw != 0 {
		goto bg
	}
	bn = ap - 1
bh:
	kx = m.G1
	if kx == 0 {
		goto bi
	}
	aq = bn
bj:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(e == 18) != 0 {
		goto bk
	}
	cA = ao
bl:
	k5 = m.G1
	if k5 == 0 {
		goto bm
	}
	bp = cA
	bq = ap
bn:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(e == 19) != 0 {
		goto bo
	}
	er = bp
bp:
	la = m.G1
	if la == 0 {
		s = H
		goto b
	}
	br = er
	es = aq
	cB = bq
bq:
	lb = m.G1
	if lb == 0 {
		goto br
	}
	ar = es
bs:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(e == 20) != 0 {
		goto bt
	}
	cG = br
bu:
	lJ = m.G1
	if lJ == 0 {
		goto bv
	}
	bt = cG
	bu = cB
bw:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 21) != 0 {
		goto bx
	}
	eA = bt
by:
	lO = m.G1
	if lO == 0 {
		s = H
		goto b
	}
	as = eA
	eB = ar
	at = bu
	au = T
	av = U
	J = H
	aw = V
bz:
	lP = m.G1
	if lP != 0 {
		goto bA
	}
	bv = at - 1
bB:
	lQ = m.G1
	if lQ == 0 {
		goto bC
	}
	ax = bv
bD:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(e == 22) != 0 {
		goto bE
	}
	cL = as
bF:
	mt = m.G1
	if mt == 0 {
		goto bG
	}
	bx = cL
	by = at
bH:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 23) != 0 {
		goto bI
	}
	eJ = bx
bJ:
	my = m.G1
	if my == 0 {
		s = J
		goto b
	}
	bz = eJ
	eK = ax
	cM = by
bK:
	mz = m.G1
	if mz == 0 {
		goto bL
	}
	bA = eK
bM:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 24) != 0 {
		goto bN
	}
	cR = bz
bO:
	m7 = m.G1
	if m7 == 0 {
		goto bP
	}
	cS = cR
	cT = cM
bQ:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(e == 25) != 0 {
		goto bR
	}
bS:
	s = J
b:
	nc = m.G1
	if nc == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 40
	eY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	z = eZ
	w = e8
	x = e0
	y = e1
	u = e2
	cU = e3
	cV = e4
	cW = e5
	cX = e6
	bC = e7
	goto w
a:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = q
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = p
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 40
	m.StepsLeft = b
	return 0
x:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	e = ff
	goto y
z:
	fh = m.G0
	cY = fh - 144
	m.G0 = cY
	cZ = 0
	bD = cZ
	bE = base.B2i32(w == cZ)
	r = cY
	goto A
B:
	if bE != 0 {
		s = bD
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c0&32512 == 17920 {
		goto bU
	}
	c2 = w
	c3 = c0
bV:
	c4 = int32(uint32(c3) >> 8)
	c = c2
	ay = base.B2i32(6 < uint32(c4&127-24))
	W = c4
	goto C
bU:
	c1 = 0
	bF = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bF == c1 {
		s = c1
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bF)))
	c2 = bF
	c3 = fj
	goto bV
D:
	if ay != 0 {
		aC = ay
		d = W
		f = bC
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = base.B2i32(K == 0)
	if K == 0 {
		aC = K
		d = W
		f = bG
		goto c
	}
	if K == 0 {
		X = 1
		goto d
	}
	c5 = 0
	fl = *(*int32)(unsafe.Add(a, uint32(K)))
	switch int32(uint32(fl)>>8)&127 - 43 {
	case 0:
		c7 = K
		goto h
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto e
	case 2:
		goto bW
	default:
		X = c5
	}
d:
	c9 = base.B2i32(X == 0)
	if X == 0 {
		aC = c9
		d = W
		f = bG
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(z)+256))
	bI = c9
	Y = fo
	bJ = bG
	goto E
e:
	X = 1
	goto d
h:
	bH = c7
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bH)+24))
	m.StepsLeft = b - 1
	fn = Fn863(m, fm)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		X = c5
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	if c8 != 0 {
		bH = c8
		goto bX
	}
	goto e
bW:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if c6 == 0 {
		goto e
	}
	c7 = c6
	goto h
F:
	db = 0
	fq = m.G1
	if fq == 2 {
		goto bY
	}
	az = 16939867
	bL = 46
	dc = db
bZ:
	fy = m.G1
	if fy == 2 {
		goto b0
	}
	dd = db
b1:
	fF = m.G1
	if fF == 0 {
		goto b2
	}
	bM = dc
b3:
	fH = m.G1
	de = 0
	if base.B2i32(fH == de)|base.B2i32(dd == de) != 0 {
		goto b4
	}
	df = az
b5:
	fK = m.G1
	if fK == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fU = m.G1
	if fU == 1 {
		g = z
		h = w
		i = x
		j = y
		k = u
		l = c
		n = bI
		o = Y
		p = bJ
		q = 0
		goto a
	}
	bO = dg
	goto G
bY:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 12
	fu = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(bK)))
	fw = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	az = fv
	bL = fw
	dc = fx
	goto bZ
b7:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = az
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	dg = 0
	goto i
b0:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	dd = fE
	goto b1
b2:
	fG = *(*int32)(unsafe.Add(a, _consts[8]))
	bM = fG
	goto b3
b4:
	m.StepsLeft = b - 1
	fI = Fn7442(m, bM, az, bL, 2)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto b7
	}
	df = fI
	goto b5
b6:
	dg = df
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = bO
	fW = *(*int32)(unsafe.Add(a, _consts[9]))
	aA = fW
	aB = r + 128
	goto I
J:
	bP = 1
	m.StepsLeft = b - 1
	fY = Fn8516(m, Y, aA, bP, aB)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == bP {
		g = z
		h = w
		i = x
		j = y
		k = u
		l = c
		n = aA
		o = Y
		p = aB
		q = bP
		goto a
	}
	dh = fY
	goto K
L:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = di
	dk = int32(uint32(di) >> 8)
	goto M
N:
	t = aC
	goto O
P:
	switch t {
	case 0:
		a8 = z
		eg = w
		a9 = x
		ba = y
		cn = u
		O = c
		goto aP
	default:
		s = c
		goto b
	case 17:
	case 21, 22:
		P = z
		eh = w
		be = x
		Q = y
		bf = u
		G = c
		bg = t
		goto aV
	case 58, 59, 60, 61, 108, 110:
		as = z
		eB = w
		at = x
		au = y
		av = u
		J = c
		aw = t
		goto bz
	case 62, 63, 66, 109:
		Z = z
		dl = w
		goto U
	case 67:
		N = z
		dD = w
		aM = x
		goto ao
	case 68:
		D = z
		L = w
		aV = x
		I = y
		goto aA
	case 89, 90:
		R = z
		ei = w
		bj = x
		S = y
		an = u
		v = c
		bk = t
		goto a5
	case 100, 101:
		ao = z
		ej = w
		ap = x
		T = y
		U = u
		H = c
		V = t
		goto bf
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = f3
	goto Q
R:
	m.StepsLeft = b - 1
	f5 = Fn703(m, z, aD, x, y, u)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		g = z
		h = aD
		i = x
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 2
		goto a
	}
	bQ = f5
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ
	s = c
	goto b
V:
	aE = dl
	goto W
X:
	switch aE {
	case 0:
	case 1:
		aI = Z
		du = aE
		aJ = x
		goto af
	default:
		s = c
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Z)+256))
	aa = ga
	goto Y
Z:
	dm = 0
	gc = m.G1
	if gc == 2 {
		goto b8
	}
	aF = 16839289
	bS = 27
	dn = dm
b9:
	gk = m.G1
	if gk == 2 {
		goto ca
	}
	do = dm
cb:
	gs = m.G1
	if gs == 0 {
		goto cc
	}
	bT = dn
cd:
	gu = m.G1
	dp = 0
	if base.B2i32(gu == dp)|base.B2i32(do == dp) != 0 {
		goto ce
	}
	dq = aF
cf:
	gx = m.G1
	if gx == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gH = m.G1
	if gH == 1 {
		g = Z
		h = aa
		i = x
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 3
		goto a
	}
	bV = dr
	goto aa
b8:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 12
	gg = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(bR)))
	gi = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aF = gh
	bS = gi
	dn = gj
	goto b9
ch:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aF
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bT
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 12
	dr = 0
	goto j
ca:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	do = gr
	goto cb
cc:
	gt = *(*int32)(unsafe.Add(a, _consts[8]))
	bT = gt
	goto cd
ce:
	m.StepsLeft = b - 1
	gv = Fn7442(m, bT, aF, bS, 2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto ch
	}
	dq = gv
	goto cf
cg:
	dr = dq
	goto j
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bV
	gJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = gJ
	aH = r + 16
	goto ac
ad:
	ds = 1
	m.StepsLeft = b - 1
	gL = Fn8516(m, aa, aG, ds, aH)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == ds {
		g = aG
		h = aa
		i = aH
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 4
		goto a
	}
	dt = gL
	goto ae
ag:
	gP = *(*int32)(unsafe.Add(a, uint32(aI)+256))
	ab = gP
	goto ah
ai:
	dv = 0
	gR = m.G1
	if gR == 2 {
		goto ci
	}
	aK = 16832567
	bX = 27
	dw = dv
cj:
	gZ = m.G1
	if gZ == 2 {
		goto ck
	}
	dx = dv
cl:
	g6 = m.G1
	if g6 == 0 {
		goto cm
	}
	bY = dw
cn:
	g8 = m.G1
	dy = 0
	if base.B2i32(g8 == dy)|base.B2i32(dx == dy) != 0 {
		goto co
	}
	dz = aK
cp:
	hb = m.G1
	if hb == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hl = m.G1
	if hl == 1 {
		g = aI
		h = ab
		i = aJ
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 5
		goto a
	}
	b0 = dA
	goto aj
ci:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aK = gW
	bX = gX
	dw = gY
	goto cj
cr:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aK
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bY
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	dA = 0
	goto k
ck:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dx = g5
	goto cl
cm:
	g7 = *(*int32)(unsafe.Add(a, _consts[8]))
	bY = g7
	goto cn
co:
	m.StepsLeft = b - 1
	g9 = Fn7442(m, bY, aK, bX, 2)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto cr
	}
	dz = g9
	goto cp
cq:
	dA = dz
	goto k
ak:
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	hn = *(*int32)(unsafe.Add(a, _consts[9]))
	aL = hn
	goto al
am:
	dB = 1
	m.StepsLeft = b - 1
	hp = Fn8516(m, ab, aL, dB, r)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == dB {
		g = aL
		h = ab
		i = aJ
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 6
		goto a
	}
	dC = hp
	goto an
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(N)+148))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	aN = dE
	aO = base.B2i32(ht != 45)
	goto aq
ar:
	if aO != 0 {
		aP = aO
		goto l
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	b1 = base.B2i32(dF != 101)
	if dF != 101 {
		aP = b1
		goto l
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	hv = base.B2i32(dG == 0)
	if dG == 0 {
		b9 = N
		ca = hv
		cb = aM
		cc = b1
		goto f
	}
	aP = b1
l:
	dH = 16839234
	b2 = aM - 1
	switch b2 {
	case 0:
		dI = dH
	case 1:
		goto cs
	default:
		b9 = N
		ca = dH
		cb = b2
		cc = aP
		goto f
	}
ct:
	hw = *(*int32)(unsafe.Add(a, uint32(N)+256))
	ac = hw
	aQ = dI
	b3 = b2
	aR = aP
	goto as
cs:
	dI = 16832483
	goto ct
at:
	dJ = 0
	hy = m.G1
	if hy == 2 {
		goto cu
	}
	aS = aQ
	b5 = 26
	dK = dJ
cv:
	hG = m.G1
	if hG == 2 {
		goto cw
	}
	dL = dJ
cx:
	hN = m.G1
	if hN == 0 {
		goto cy
	}
	b6 = dK
cz:
	hP = m.G1
	dM = 0
	if base.B2i32(hP == dM)|base.B2i32(dL == dM) != 0 {
		goto cA
	}
	dN = aS
cB:
	hS = m.G1
	if hS == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h2 = m.G1
	if h2 == 1 {
		g = ac
		h = aQ
		i = b3
		j = aR
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 7
		goto a
	}
	b8 = dO
	goto au
cu:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 12
	hC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(b4)))
	hE = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	aS = hD
	b5 = hE
	dK = hF
	goto cv
cD:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aS
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b6
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 12
	dO = 0
	goto m
cw:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	dL = hM
	goto cx
cy:
	hO = *(*int32)(unsafe.Add(a, _consts[8]))
	b6 = hO
	goto cz
cA:
	m.StepsLeft = b - 1
	hQ = Fn7442(m, b6, aS, b5, 2)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cD
	}
	dN = hQ
	goto cB
cC:
	dO = dN
	goto m
av:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = b8
	h4 = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = h4
	aU = r + 32
	goto aw
ax:
	dP = 1
	m.StepsLeft = b - 1
	h6 = Fn8516(m, ac, aT, dP, aU)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == dP {
		g = ac
		h = aT
		i = aU
		j = aR
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 8
		goto a
	}
	dQ = h6
	goto ay
az:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h9&-32513 | 14336
	s = c
	goto b
aB:
	dR = *(*int32)(unsafe.Add(a, uint32(D)+148))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	aW = base.B2i32(ib != 45)
	ad = dR
	goto aC
aD:
	if aW != 0 {
		aX = aW
		goto n
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	id = base.B2i32(dS != 101)
	if dS != 101 {
		aX = id
		goto n
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	dU = base.B2i32(dT == 0)
	if dT == 0 {
		a2 = aV
		af = dU
		ag = ad
		goto g
	}
	aX = dU
n:
	dV = 16839234
	dW = aV - 1
	switch dW {
	case 0:
		dX = dV
	case 1:
		goto cE
	default:
		a2 = dW
		af = aX
		ag = dV
		goto g
	}
cF:
	ie = *(*int32)(unsafe.Add(a, uint32(D)+256))
	ae = ie
	cd = aX
	aY = dX
	goto aE
cE:
	dX = 16832483
	goto cF
aF:
	dY = 0
	ih = m.G1
	if ih == 2 {
		goto cG
	}
	aZ = aY
	cf = 26
	dZ = dY
cH:
	ip = m.G1
	if ip == 2 {
		goto cI
	}
	d0 = dY
cJ:
	iw = m.G1
	if iw == 0 {
		goto cK
	}
	cg = dZ
cL:
	iy = m.G1
	d1 = 0
	if base.B2i32(iy == d1)|base.B2i32(d0 == d1) != 0 {
		goto cM
	}
	d2 = aZ
cN:
	iB = m.G1
	if iB == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iL = m.G1
	if iL == 1 {
		g = D
		h = L
		i = ae
		j = I
		k = cd
		l = aY
		n = t
		o = d
		p = f
		q = 9
		goto a
	}
	ci = d3
	goto aG
cG:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(ce)))
	in = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	aZ = im
	cf = in
	dZ = io
	goto cH
cP:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = cg
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	d3 = 0
	goto o
cI:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	d0 = iv
	goto cJ
cK:
	ix = *(*int32)(unsafe.Add(a, _consts[8]))
	cg = ix
	goto cL
cM:
	m.StepsLeft = b - 1
	iz = Fn7442(m, cg, aZ, cf, 2)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cP
	}
	d2 = iz
	goto cN
cO:
	d3 = d2
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = ci
	iN = *(*int32)(unsafe.Add(a, _consts[10]))
	a0 = iN
	a1 = r + 48
	goto aI
aJ:
	d4 = 1
	m.StepsLeft = b - 1
	iP = Fn8516(m, ae, a0, d4, a1)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == d4 {
		g = D
		h = L
		i = ae
		j = I
		k = a0
		l = a1
		n = t
		o = d
		p = f
		q = 10
		goto a
	}
	d5 = iP
	goto aK
aL:
	iS = m.G1
	if iS == 2 {
		goto cQ
	}
	ah = I
	d6 = F
	cj = 4087
	ai = D
cR:
	i1 = m.G1
	if i1 == 2 {
		goto cS
	}
	d7 = F
cT:
	i8 = m.G1
	if i8 == 0 {
		goto cU
	}
	a4 = d6
cV:
	ja = m.G1
	d8 = 0
	if base.B2i32(ja == d8)|base.B2i32(d7 == d8) != 0 {
		goto cW
	}
	B = a4
cX:
	jd = m.G1
	if jd == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jp = m.G1
	if jp == 1 {
		g = D
		h = L
		i = a2
		j = I
		k = af
		l = ag
		n = t
		o = d
		p = f
		q = 11
		goto a
	}
	a6 = ea
	goto aM
cQ:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 16
	iW = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(a3)))
	iY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ah = iZ
	d6 = i0
	cj = iY
	ai = iX
	goto cR
cZ:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ai
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a4
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 16
	ea = 0
	goto p
cS:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	d7 = i7
	goto cT
cU:
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)+204))
	a4 = i9
	goto cV
cW:
	m.StepsLeft = b - 1
	jb = Fn5759(m, a4, 50, 28)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cZ
	}
	B = jb
	goto cX
cY:
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(B+4))) = eS
	*(*int64)(unsafe.Add(a, uint32(B+12))) = eS
	*(*int32)(unsafe.Add(a, uint32(B+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = 12800
	nm = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = nn
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cj
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+208))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(ai)+208)) = d9 + 1
	je = *(*int32)(unsafe.Add(a, uint32(B)))
	jf = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(B))) = je&32767 | jf<<15
	ea = B
	goto p
aN:
	jr = m.G1
	if jr == 2 {
		goto c0
	}
	ck = L
	ak = D
	eb = F
	cl = a6
	al = I
c1:
	jB = m.G1
	if jB == 2 {
		goto c2
	}
	ec = 0
c3:
	jI = m.G1
	if jI == 0 {
		goto c4
	}
	a7 = eb
c5:
	jK = m.G1
	ed = 0
	if base.B2i32(jK == ed)|base.B2i32(ec == ed) != 0 {
		goto c6
	}
	A = a7
c7:
	jN = m.G1
	if jN == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jZ = m.G1
	if jZ == 1 {
		g = D
		h = L
		i = a6
		j = I
		k = af
		l = ag
		n = t
		o = d
		p = f
		q = 12
		goto a
	}
	cm = ef
	goto aO
c0:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 20
	jv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(aj)))
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ck = jx
	ak = jw
	eb = jA
	cl = jy
	al = jz
	goto c1
c9:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = a7
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 20
	ef = 0
	goto q
c2:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ec = jH
	goto c3
c4:
	jJ = *(*int32)(unsafe.Add(a, uint32(ak)+204))
	a7 = jJ
	goto c5
c6:
	m.StepsLeft = b - 1
	jL = Fn5759(m, a7, 57, 36)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto c9
	}
	A = jL
	goto c7
c8:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(A+4))) = eT
	*(*int64)(unsafe.Add(a, uint32(A+12))) = eT
	*(*int32)(unsafe.Add(a, uint32(A+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = 14592
	no = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = no
	np = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = np
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ck
	ee = *(*int32)(unsafe.Add(a, uint32(ak)+208))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(ak)+208)) = ee + 1
	jO = *(*int32)(unsafe.Add(a, uint32(A)))
	jP = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jO&32767 | jP<<15
	ef = A
	goto q
aQ:
	co = *(*int32)(unsafe.Add(a, uint32(O)+28))
	j2 = *(*int32)(unsafe.Add(a, uint32(co)+24))
	bb = co
	bc = base.B2i32(co == O) & cn
	bd = j2
	goto aR
aS:
	m.StepsLeft = b - 1
	j4 = Fn703(m, a8, bd, a9, ba, bc)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		g = a8
		h = bb
		i = a9
		j = ba
		k = bc
		l = O
		n = bd
		o = d
		p = f
		q = 13
		goto a
	}
	cp = j4
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = cp
	s = O
	goto b
aW:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	bh = j8
	goto aX
aY:
	cq = 1
	m.StepsLeft = b - 1
	ka = Fn703(m, P, bh, cq, Q, cq)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == cq {
		g = P
		h = bh
		i = be
		j = Q
		k = bf
		l = G
		n = bg
		o = d
		p = f
		q = 14
		goto a
	}
	cr = ka
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = cr
	kd = *(*int32)(unsafe.Add(a, uint32(G)+28))
	bi = kd
	goto a1
a2:
	cs = 1
	m.StepsLeft = b - 1
	kf = Fn703(m, P, bi, cs, Q, cs)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == cs {
		g = P
		h = bi
		i = be
		j = Q
		k = bf
		l = G
		n = bg
		o = d
		p = f
		q = 15
		goto a
	}
	ct = kf
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ct
	s = G
	goto b
a6:
	if an == 0 {
		s = v
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bl = kj
	goto a7
a8:
	m.StepsLeft = b - 1
	kl = Fn864(m, R, bl, S)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		g = R
		h = bl
		i = bj
		j = S
		k = an
		l = v
		n = bk
		o = d
		p = f
		q = 16
		goto a
	}
	cu = kl
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = cu
	ko = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bm = ko
	goto bb
bc:
	m.StepsLeft = b - 1
	kq = Fn864(m, R, bm, S)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		g = R
		h = bm
		i = bj
		j = S
		k = an
		l = v
		n = bk
		o = d
		p = f
		q = 17
		goto a
	}
	cv = kq
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = cv
	kt = *(*int32)(unsafe.Add(a, uint32(v)))
	switch int32(uint32(kt)>>8)&127 - 90 {
	case 0:
		goto da
	case 1:
	default:
		s = v
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = kv&-32513 | 23808
	s = v
	goto b
da:
	ku = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ku&-32513 | 23552
	s = v
	goto b
bg:
	bn = ej
	goto bh
bi:
	switch bn {
	case 0:
	case 1:
		br = ao
		es = bn
		cB = ap
		goto bq
	default:
		s = H
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+256))
	aq = ky
	goto bj
bk:
	ek = 0
	kA = m.G1
	if kA == 2 {
		goto db
	}
	bo = 16839261
	cx = 27
	el = ek
dc:
	kI = m.G1
	if kI == 2 {
		goto dd
	}
	em = ek
de:
	kP = m.G1
	if kP == 0 {
		goto df
	}
	cy = el
dg:
	kR = m.G1
	en = 0
	if base.B2i32(kR == en)|base.B2i32(em == en) != 0 {
		goto dh
	}
	eo = bo
di:
	kU = m.G1
	if kU == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k4 = m.G1
	if k4 == 1 {
		g = ao
		h = aq
		i = ap
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 18
		goto a
	}
	cA = ep
	goto bl
db:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 12
	kE = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(cw)))
	kG = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	bo = kF
	cx = kG
	el = kH
	goto dc
dk:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = 0
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = bo
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = cy
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 12
	ep = 0
	goto r
dd:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	em = kO
	goto de
df:
	kQ = *(*int32)(unsafe.Add(a, _consts[8]))
	cy = kQ
	goto dg
dh:
	m.StepsLeft = b - 1
	kS = Fn7442(m, cy, bo, cx, 2)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		goto dk
	}
	eo = kS
	goto di
dj:
	ep = eo
	goto r
bm:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = cA
	k6 = *(*int32)(unsafe.Add(a, _consts[10]))
	bp = k6
	bq = r + 80
	goto bn
bo:
	eq = 1
	m.StepsLeft = b - 1
	k8 = Fn8516(m, aq, bp, eq, bq)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == eq {
		g = bp
		h = aq
		i = bq
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 19
		goto a
	}
	er = k8
	goto bp
br:
	lc = *(*int32)(unsafe.Add(a, uint32(br)+256))
	ar = lc
	goto bs
bt:
	et = 0
	le = m.G1
	if le == 2 {
		goto dl
	}
	bs = 16832539
	cD = 27
	eu = et
dm:
	lm = m.G1
	if lm == 2 {
		goto dn
	}
	ev = et
do:
	lt = m.G1
	if lt == 0 {
		goto dp
	}
	cE = eu
dq:
	lv = m.G1
	ew = 0
	if base.B2i32(lv == ew)|base.B2i32(ev == ew) != 0 {
		goto dr
	}
	ex = bs
ds:
	ly = m.G1
	if ly == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lI = m.G1
	if lI == 1 {
		g = br
		h = ar
		i = cB
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 20
		goto a
	}
	cG = ey
	goto bu
dl:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 12
	li = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(cC)))
	lk = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	bs = lj
	cD = lk
	eu = ll
	goto dm
du:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bs
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = cE
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 12
	ey = 0
	goto s
dn:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ev = ls
	goto do
dp:
	lu = *(*int32)(unsafe.Add(a, _consts[8]))
	cE = lu
	goto dq
dr:
	m.StepsLeft = b - 1
	lw = Fn7442(m, cE, bs, cD, 2)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto du
	}
	ex = lw
	goto ds
dt:
	ey = ex
	goto s
bv:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = cG
	lK = *(*int32)(unsafe.Add(a, _consts[10]))
	bt = lK
	bu = r - -64
	goto bw
bx:
	ez = 1
	m.StepsLeft = b - 1
	lM = Fn8516(m, ar, bt, ez, bu)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == ez {
		g = bt
		h = ar
		i = bu
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 21
		goto a
	}
	eA = lM
	goto by
bA:
	bv = eB
	goto bB
bC:
	switch bv {
	case 0:
	case 1:
		bz = as
		eK = bv
		cM = at
		goto bK
	default:
		s = J
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(as)+256))
	ax = lR
	goto bD
bE:
	eC = 0
	lT = m.G1
	if lT == 2 {
		goto dv
	}
	bw = 16839296
	cI = 20
	eD = eC
dw:
	l6 = m.G1
	if l6 == 2 {
		goto dx
	}
	eE = eC
dy:
	md = m.G1
	if md == 0 {
		goto dz
	}
	cJ = eD
dA:
	mf = m.G1
	eF = 0
	if base.B2i32(mf == eF)|base.B2i32(eE == eF) != 0 {
		goto dB
	}
	eG = bw
dC:
	mi = m.G1
	if mi == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ms = m.G1
	if ms == 1 {
		g = as
		h = ax
		i = at
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 22
		goto a
	}
	cL = eH
	goto bF
dv:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 12
	lX = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(cH)))
	lZ = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	bw = lY
	cI = lZ
	eD = l5
	goto dw
dE:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = 0
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bw
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = cJ
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 12
	eH = 0
	goto t
dx:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	eE = mc
	goto dy
dz:
	me = *(*int32)(unsafe.Add(a, _consts[8]))
	cJ = me
	goto dA
dB:
	m.StepsLeft = b - 1
	mg = Fn7442(m, cJ, bw, cI, 2)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		goto dE
	}
	eG = mg
	goto dC
dD:
	eH = eG
	goto t
bG:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = cL
	mu = *(*int32)(unsafe.Add(a, _consts[10]))
	bx = mu
	by = r + 112
	goto bH
bI:
	eI = 1
	m.StepsLeft = b - 1
	mw = Fn8516(m, ax, bx, eI, by)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == eI {
		g = bx
		h = ax
		i = by
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 23
		goto a
	}
	eJ = mw
	goto bJ
bL:
	mA = *(*int32)(unsafe.Add(a, uint32(bz)+256))
	bA = mA
	goto bM
bN:
	eL = 0
	mC = m.G1
	if mC == 2 {
		goto dF
	}
	bB = 16832574
	cO = 20
	eM = eL
dG:
	mK = m.G1
	if mK == 2 {
		goto dH
	}
	eN = eL
dI:
	mR = m.G1
	if mR == 0 {
		goto dJ
	}
	cP = eM
dK:
	mT = m.G1
	eO = 0
	if base.B2i32(mT == eO)|base.B2i32(eN == eO) != 0 {
		goto dL
	}
	eP = bB
dM:
	mW = m.G1
	if mW == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m6 = m.G1
	if m6 == 1 {
		g = bz
		h = bA
		i = cM
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 24
		goto a
	}
	cR = eQ
	goto bO
dF:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 12
	mG = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(cN)))
	mI = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	bB = mH
	cO = mI
	eM = mJ
	goto dG
dO:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = 0
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bB
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cP
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 12
	eQ = 0
	goto u
dH:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	eN = mQ
	goto dI
dJ:
	mS = *(*int32)(unsafe.Add(a, _consts[8]))
	cP = mS
	goto dK
dL:
	m.StepsLeft = b - 1
	mU = Fn7442(m, cP, bB, cO, 2)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		goto dO
	}
	eP = mU
	goto dM
dN:
	eQ = eP
	goto u
bP:
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = cR
	m8 = *(*int32)(unsafe.Add(a, _consts[10]))
	cS = m8
	cT = r + 96
	goto bQ
bR:
	eR = 1
	m.StepsLeft = b - 1
	na = Fn8516(m, bA, cS, eR, cT)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == eR {
		g = cS
		h = bA
		i = cT
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 25
		goto a
	}
	goto bS
bT:
	m.G0 = r + 144
	m.StepsLeft = b
	return s
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aw, ax, ay, az, aA, n, aB, aC, aD, aE, aF, aG, d, l, g int32
	var R, t, S, aH, aI, aJ, aK, aL, aM, aN, h, aO, T, U, V, p int32
	var aP, aQ, u, aR, W, aS, aT, v, aU, X, aV, w, x, aW, Y, E int32
	var Z, aX, F, aY, q, G, aZ, aa, a0, a1, a2, a3, a4, H, a5, a6 int32
	var a7, y, I, ab, a8, a9, ba, bb, bc, bd, be, ac, bf, bg, J, bh int32
	var ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, K, br, bs, bt, af int32
	var ag, bu, L, bv, bw, z, bx, ah, by, bz, ai, N, aj, bA, bB, r int32
	var bC, ak, bD, bE, bF, O, bG, A, bH, bI, B, bJ, bK, bL, f, bM int32
	var al, bN, bO, bP, C, bQ, bR, bS, c, bT, am, an, bU, bV, bW, D int32
	var bX, ao, bY, bZ, e, b0, ap, b1, b2, P, aq, b3, ar, b4, b5, as int32
	var Q, b6, i, j, k, b7, b8, b9, ca, cb, cc, o, cd, ce, cf int32
	var at, cg, ch, au, ci, cj, av, ck, cl int64
	s = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	d = l0
	l = l1
	g = l2
	R = s
	t = s
	S = s
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	h = s
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	V = R
	p = S
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	u = V
l:
	aR = m.G1
	W = 0
	if base.B2i32(aR == W)|base.B2i32(h == W) != 0 {
		goto m
	}
n:
	aT = m.G1
	if aT != 0 {
		goto o
	}
	v = base.B2i32(u&32512 != 15104)
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	w = v
	x = t
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	q = w
	G = x
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	L = G
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	z = L
x:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	ai = q
z:
	N = ai
	aj = z
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	r = aj
C:
	bC = m.G1
	if r != 0 {
		goto D
	}
	ak = 1
E:
	if ak != 0 {
		goto F
	}
	A = r
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	B = N
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	f = B
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	C = A
M:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	c = C
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	D = f
Q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	e = D
S:
	b0 = m.G1
	if b0 == 0 {
		goto T
	}
	P = e
	aq = c
U:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
	as = P
W:
	Q = as
b:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = aB
	l = aG
	g = aC
	R = aD
	t = aE
	S = aF
	goto f
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = p
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto h
i:
	T = m.G0
	U = T - 16
	m.G0 = U
	V = T
	p = U
	goto j
k:
	if l != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l)))
		u = aQ
		goto l
	}
	Q = 0
	goto b
m:
	m.StepsLeft = b - 1
	Fn722(m, d, l)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		i = u
		j = t
		k = 0
		goto a
	}
	goto n
o:
	v = u
	goto p
q:
	if v != 0 {
		P = v
		aq = t
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+148))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	w = X
	x = base.B2i32(aV != 45)
	goto r
s:
	if x != 0 {
		F = x
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	E = base.B2i32(Y != 101)
	if Y != 101 {
		F = E
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	aX = base.B2i32(Z == 0)
	if Z == 0 {
		N = aX
		aj = E
		goto A
	}
	F = E
c:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+256))
	q = aY
	G = F
	goto t
u:
	aa = 0
	a0 = m.G1
	if a0 == 2 {
		goto Y
	}
	y = 16832510
	I = 28
	ab = aa
Z:
	a8 = m.G1
	if a8 == 2 {
		goto aa
	}
	ac = aa
ab:
	bf = m.G1
	if bf == 0 {
		goto ac
	}
	J = ab
ad:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(ac == ad) != 0 {
		goto ae
	}
	ae = y
af:
	bk = m.G1
	if bk == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bu = m.G1
	if bu == ag {
		i = q
		j = G
		k = ag
		goto a
	}
	L = af
	goto v
Y:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	y = a5
	I = a6
	ab = a7
	goto Z
ah:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	af = 0
	goto d
aa:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ac = be
	goto ab
ac:
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	J = bg
	goto ad
ae:
	m.StepsLeft = b - 1
	bi = Fn7442(m, J, y, I, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ah
	}
	ae = bi
	goto af
ag:
	af = ae
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	z = bw
	goto x
y:
	ah = 1
	m.StepsLeft = b - 1
	by = Fn8516(m, q, z, ah, p)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == ah {
		i = q
		j = z
		k = 2
		goto a
	}
	ai = by
	goto z
B:
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	r = bB
	goto C
D:
	ak = bC
	goto E
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 3) != 0 {
		goto ai
	}
	O = r
aj:
	bG = m.G1
	if bG == 0 {
		goto ak
	}
al:
	A = O
	goto G
ai:
	m.StepsLeft = b - 1
	bE = Fn7829(m, 16955192, 2)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = r
		k = 3
		goto a
	}
	O = bE
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[11])) = O
	goto al
H:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+204))
	B = bI
	goto I
J:
	m.StepsLeft = b - 1
	bK = Fn5759(m, B, 50, 28)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = B
		j = A
		k = 4
		goto a
	}
	f = bK
	goto K
L:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = at
	*(*int64)(unsafe.Add(a, uint32(f+12))) = at
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 12800
	cg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	al = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = al + 1
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bN&32767 | bO<<15
	bP = *(*int32)(unsafe.Add(a, uint32(d)+204))
	C = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn5759(m, C, 43, 36)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = f
		j = C
		k = 5
		goto a
	}
	c = bR
	goto O
P:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = au
	*(*int64)(unsafe.Add(a, uint32(c+12))) = au
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	ci = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cj
	am = *(*int32)(unsafe.Add(a, uint32(d)+208))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = am + an
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bV&32767 | bU<<15
	bW = *(*int32)(unsafe.Add(a, uint32(d)+204))
	D = bW
	goto Q
R:
	ao = 36
	m.StepsLeft = b - 1
	bY = Fn5759(m, D, ao, ao)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		i = D
		j = c
		k = 6
		goto a
	}
	e = bY
	goto S
T:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = av
	*(*int64)(unsafe.Add(a, uint32(e+12))) = av
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 9216
	ck = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 140
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ap + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b1&32767 | b2<<15
	Q = e
	goto b
V:
	ar = 1
	m.StepsLeft = b - 1
	b4 = Fn703(m, d, l, 2, g, ar)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == ar {
		i = P
		j = aq
		k = 7
		goto a
	}
	as = b4
	goto W
X:
	m.G0 = p + 16
	m.StepsLeft = b
	return Q
}
func Fn904(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var df, d, j, k, bs, dg, bt, dh, an, di, bu, dj, dk, dl, ao, dm int32
	var l, c, n, o, dn, do, dp, ap, dq, p, q, dr, bv, r, s, ds int32
	var aq, dt, bw, du, bx, dv, t, u, v, w, x, y, z, dw, ar, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, as int32
	var by, ah, ai, aj, ak, bz, bA, dx, dy, al, bB, at, dz, au, a, bC int32
	var av, am, f, bD, b, aw, ax, bE, ay, bF, bG, az, aA, bH, bI, aB int32
	var aC, bJ, aD, bK, bL, aE, aF, bM, bN, aG, aH, bO, aI, bP, bQ, aJ int32
	var aK, bR, bS, aL, aM, aN, bT, bU, bV, bW, bX, bY, g, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, aO, aP, cz, aQ, h, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, cA, br, cB, cC, i, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, dA, c7, dB int32
	var c8, c9, da, dC, db, dc, dD, dd, de, dE int32
	df = *(*int32)(unsafe.Add(e, uint32(l1)+20))
	d = 16711935
	j = 8
	k = 24
	bs = base.I32_rotr(df&d, j) | base.I32_rotr(df, k)&d
	dg = *(*int32)(unsafe.Add(e, uint32(l1)+12))
	bt = base.I32_rotr(dg&d, j) | base.I32_rotr(dg, k)&d
	dh = *(*int32)(unsafe.Add(e, uint32(l1)+44))
	an = base.I32_rotr(dh&d, j) | base.I32_rotr(dh, k)&d
	di = *(*int32)(unsafe.Add(e, uint32(l1)+8))
	bu = base.I32_rotr(di&d, j) | base.I32_rotr(di, k)&d
	dj = *(*int32)(unsafe.Add(e, uint32(l1)))
	dk = base.I32_rotr(dj&d, j) | base.I32_rotr(dj, k)&d
	dl = *(*int32)(unsafe.Add(e, uint32(l1)+32))
	ao = base.I32_rotr(dl&d, j) | base.I32_rotr(dl, k)&d
	dm = *(*int32)(unsafe.Add(e, uint32(l1)+52))
	l = base.I32_rotr(dm&d, j) | base.I32_rotr(dm, k)&d
	c = 1
	n = base.I32_rotl(bu^dk^ao^l, c)
	o = base.I32_rotl(bs^bt^an^n, c)
	dn = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	do = base.I32_rotr(dn&d, j) | base.I32_rotr(dn, k)&d
	dp = *(*int32)(unsafe.Add(e, uint32(l1)+36))
	ap = base.I32_rotr(dp&d, j) | base.I32_rotr(dp, k)&d
	dq = *(*int32)(unsafe.Add(e, uint32(l1)+56))
	p = base.I32_rotr(dq&d, j) | base.I32_rotr(dq, k)&d
	q = base.I32_rotl(bt^do^ap^p, c)
	dr = *(*int32)(unsafe.Add(e, uint32(l1)+24))
	bv = base.I32_rotr(dr&d, j) | base.I32_rotr(dr, k)&d
	r = base.I32_rotl(ao^bv^p^o, c)
	s = base.I32_rotl(r^(an^ap^q), c)
	ds = *(*int32)(unsafe.Add(e, uint32(l1)+40))
	aq = base.I32_rotr(ds&d, j) | base.I32_rotr(ds, k)&d
	dt = *(*int32)(unsafe.Add(e, uint32(l1)+28))
	bw = base.I32_rotr(dt&d, j) | base.I32_rotr(dt, k)&d
	du = *(*int32)(unsafe.Add(e, uint32(l1)+16))
	bx = base.I32_rotr(du&d, j) | base.I32_rotr(du, k)&d
	dv = *(*int32)(unsafe.Add(e, uint32(l1)+60))
	t = base.I32_rotr(dv&d, j) | base.I32_rotr(dv, k)&d
	u = base.I32_rotl(bx^bu^aq^t, c)
	v = base.I32_rotl(bw^bs^l^u, c)
	w = base.I32_rotl(aq^ao^n^v, c)
	x = base.I32_rotl(w^(l^an^o), c)
	y = base.I32_rotl(x^(n^p^r), c)
	z = base.I32_rotl(o^q^s^y, c)
	dw = *(*int32)(unsafe.Add(e, uint32(l1)+48))
	ar = base.I32_rotr(dw&d, j) | base.I32_rotr(dw, k)&d
	A = base.I32_rotl(ar^(bv^bx)^q, c)
	B = base.I32_rotl(A^(ap^bw^t), c)
	C = base.I32_rotl(p^ar^A^s, c)
	D = base.I32_rotl(B^(q^t)^C, c)
	E = base.I32_rotl(A^r^C^z, c)
	F = base.I32_rotl(E^(s^B^D), c)
	G = base.I32_rotl(aq^ar^u^B, c)
	H = base.I32_rotl(G^(l^t^v), c)
	I = base.I32_rotl(H^(n^u^w), c)
	J = base.I32_rotl(I^(o^v^x), c)
	K = base.I32_rotl(J^(r^w^y), c)
	L = base.I32_rotl(K^(s^x^z), c)
	N = base.I32_rotl(L^(y^C^E), c)
	O = base.I32_rotl(z^D^F^N, c)
	P = base.I32_rotl(A^u^G^D, c)
	Q = base.I32_rotl(P^(v^B^H), c)
	R = base.I32_rotl(C^G^P^F, c)
	S = base.I32_rotl(Q^(D^H)^R, c)
	T = base.I32_rotl(E^P^R^O, c)
	U = base.I32_rotl(T^(F^Q^S), c)
	V = base.I32_rotl(w^G^I^Q, c)
	W = base.I32_rotl(V^(x^H^J), c)
	X = base.I32_rotl(W^(y^I^K), c)
	Y = base.I32_rotl(X^(z^J^L), c)
	Z = base.I32_rotl(Y^(E^K^N), c)
	aa = base.I32_rotl(Z^(F^L^O), c)
	ab = base.I32_rotl(aa^(N^R^T), c)
	ac = base.I32_rotl(O^S^U^ab, c)
	ad = base.I32_rotl(I^P^V^S, c)
	ae = base.I32_rotl(ad^(J^Q^W), c)
	af = base.I32_rotl(R^V^ad^U, c)
	ag = base.I32_rotl(ae^(S^W)^af, c)
	as = base.I32_rotl(T^ad^af^ac, c)
	by = base.I32_rotl(as^(U^ae^ag), c)
	ah = base.I32_rotl(K^V^X^ae, c)
	ai = base.I32_rotl(ah^(L^W^Y), c)
	aj = base.I32_rotl(ai^(N^X^Z), c)
	ak = base.I32_rotl(aj^(O^Y^aa), c)
	bz = base.I32_rotl(ak^(T^Z^ab), c)
	bA = base.I32_rotl(bz^(U^aa^ac), c)
	dx = base.I32_rotl(bA^(ab^af^as), c)
	dy = base.I32_rotl(ac^ag^by^dx, c)
	al = base.I32_rotl(X^ad^ah^ag, c)
	bB = base.I32_rotl(al^(af^ah)^by, c)
	at = base.I32_rotl(Y^ae^ai^al, c)
	dz = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(e, uint32(l0)))
	a = 5
	bC = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	f = 1518500249
	bD = dz + (dk + base.I32_rotl(au, a)) + (bC&(av^am) ^ av) + f
	b = 30
	aw = base.I32_rotl(bD, b)
	ax = base.I32_rotl(bC, b)
	bE = do + av + ((ax^am)&au ^ am) + base.I32_rotl(bD, a) + f
	ay = base.I32_rotl(au, b)
	bF = bu + am + (bD&(ax^ay) ^ ax) + base.I32_rotl(bE, a) + f
	bG = bt + ax + (bE&(aw^ay) ^ ay) + base.I32_rotl(bF, a) + f
	az = base.I32_rotl(bF, b)
	aA = base.I32_rotl(bE, b)
	bH = ay + bx + (bF&(aw^aA) ^ aw) + base.I32_rotl(bG, a) + f
	bI = bs + aw + (bG&(az^aA) ^ aA) + base.I32_rotl(bH, a) + f
	aB = base.I32_rotl(bI, b)
	aC = base.I32_rotl(bG, b)
	bJ = aA + bv + (bH&(az^aC) ^ az) + base.I32_rotl(bI, a) + f
	aD = base.I32_rotl(bH, b)
	bK = az + bw + (bI&(aD^aC) ^ aC) + base.I32_rotl(bJ, a) + f
	bL = ao + aC + (bJ&(aB^aD) ^ aD) + base.I32_rotl(bK, a) + f
	aE = base.I32_rotl(bK, b)
	aF = base.I32_rotl(bJ, b)
	bM = aD + ap + (bK&(aF^aB) ^ aB) + base.I32_rotl(bL, a) + f
	bN = aq + aB + (bL&(aE^aF) ^ aF) + base.I32_rotl(bM, a) + f
	aG = base.I32_rotl(bN, b)
	aH = base.I32_rotl(bL, b)
	bO = aF + an + (bM&(aH^aE) ^ aE) + base.I32_rotl(bN, a) + f
	aI = base.I32_rotl(bM, b)
	bP = aE + ar + (bN&(aI^aH) ^ aH) + base.I32_rotl(bO, a) + f
	bQ = l + aH + (bO&(aG^aI) ^ aI) + base.I32_rotl(bP, a) + f
	aJ = base.I32_rotl(bP, b)
	aK = base.I32_rotl(bO, b)
	bR = aI + p + (bP&(aG^aK) ^ aG) + base.I32_rotl(bQ, a) + f
	bS = t + aG + (bQ&(aJ^aK) ^ aK) + base.I32_rotl(bR, a) + f
	aL = base.I32_rotl(bS, b)
	aM = base.I32_rotl(bR, b)
	aN = base.I32_rotl(bQ, b)
	bT = n + aK + (bR&(aN^aJ) ^ aJ) + base.I32_rotl(bS, a) + f
	bU = q + aJ + (bS&(aM^aN) ^ aN) + base.I32_rotl(bT, a) + f
	bV = base.I32_rotl(bU, b)
	bW = base.I32_rotl(bT, b)
	bX = aN + u + (bT&(aM^aL) ^ aM) + base.I32_rotl(bU, a) + f
	bY = aM + o + (bU&(aL^bW) ^ aL) + base.I32_rotl(bX, a) + f
	g = 1859775393
	bZ = A + aL + (bV ^ bW ^ bX) + base.I32_rotl(bY, a) + g
	b0 = base.I32_rotl(bZ, b)
	b1 = base.I32_rotl(bY, b)
	b2 = base.I32_rotl(bX, b)
	b3 = bW + v + (b2 ^ bV ^ bY) + base.I32_rotl(bZ, a) + g
	b4 = r + bV + (b1 ^ b2 ^ bZ) + base.I32_rotl(b3, a) + g
	b5 = base.I32_rotl(b4, b)
	b6 = base.I32_rotl(b3, b)
	b7 = b2 + B + (b1 ^ b0 ^ b3) + base.I32_rotl(b4, a) + g
	b8 = b1 + w + (b0 ^ b6 ^ b4) + base.I32_rotl(b7, a) + g
	b9 = s + b0 + (b5 ^ b6 ^ b7) + base.I32_rotl(b8, a) + g
	ca = base.I32_rotl(b9, b)
	cb = base.I32_rotl(b8, b)
	cc = base.I32_rotl(b7, b)
	cd = b6 + G + (cc ^ b5 ^ b8) + base.I32_rotl(b9, a) + g
	ce = b5 + x + (cb ^ cc ^ b9) + base.I32_rotl(cd, a) + g
	cf = base.I32_rotl(ce, b)
	cg = base.I32_rotl(cd, b)
	ch = cc + C + (cb ^ ca ^ cd) + base.I32_rotl(ce, a) + g
	ci = cb + H + (ca ^ cg ^ ce) + base.I32_rotl(ch, a) + g
	cj = y + ca + (cf ^ cg ^ ch) + base.I32_rotl(ci, a) + g
	ck = base.I32_rotl(cj, b)
	cl = base.I32_rotl(ci, b)
	cm = base.I32_rotl(ch, b)
	cn = cg + D + (cm ^ cf ^ ci) + base.I32_rotl(cj, a) + g
	co = cf + I + (cl ^ cm ^ cj) + base.I32_rotl(cn, a) + g
	cp = base.I32_rotl(co, b)
	cq = base.I32_rotl(cn, b)
	cr = cm + z + (cl ^ ck ^ cn) + base.I32_rotl(co, a) + g
	cs = cl + P + (ck ^ cq ^ co) + base.I32_rotl(cr, a) + g
	ct = J + ck + (cp ^ cq ^ cr) + base.I32_rotl(cs, a) + g
	cu = base.I32_rotl(ct, b)
	cv = base.I32_rotl(cr, b)
	cw = cq + E + (cv ^ cp ^ cs) + base.I32_rotl(ct, a) + g
	cx = base.I32_rotl(cs, b)
	cy = cp + Q + (cv ^ cx ^ ct) + base.I32_rotl(cw, a) + g
	aO = K + cv + (cw ^ (cu ^ cx)) + base.I32_rotl(cy, a) + g
	aP = base.I32_rotl(cy, b)
	cz = base.I32_rotl(cw, b)
	aQ = cx + F + (cz ^ cu ^ cy) + base.I32_rotl(aO, a) + g
	h = 1894007588
	aR = V + cu + ((aO|aP)&cz | aO&aP) + base.I32_rotl(aQ, a) - h
	aS = base.I32_rotl(aR, b)
	aT = base.I32_rotl(aO, b)
	aU = cz + L + ((aT|aQ)&aP | aT&aQ) + base.I32_rotl(aR, a) - h
	aV = base.I32_rotl(aQ, b)
	aW = aP + R + ((aV|aR)&aT | aV&aR) + base.I32_rotl(aU, a) - h
	aX = W + aT + ((aU|aS)&aV | aU&aS) + base.I32_rotl(aW, a) - h
	aY = base.I32_rotl(aW, b)
	aZ = base.I32_rotl(aU, b)
	a0 = aV + N + ((aW|aZ)&aS | aW&aZ) + base.I32_rotl(aX, a) - h
	a1 = S + aS + ((aX|aY)&aZ | aX&aY) + base.I32_rotl(a0, a) - h
	a2 = base.I32_rotl(a1, b)
	a3 = base.I32_rotl(aX, b)
	a4 = aZ + X + ((a0|a3)&aY | a0&a3) + base.I32_rotl(a1, a) - h
	a5 = base.I32_rotl(a0, b)
	a6 = aY + O + ((a5|a1)&a3 | a5&a1) + base.I32_rotl(a4, a) - h
	a7 = ad + a3 + ((a4|a2)&a5 | a4&a2) + base.I32_rotl(a6, a) - h
	a8 = base.I32_rotl(a6, b)
	a9 = base.I32_rotl(a4, b)
	ba = a5 + Y + ((a6|a9)&a2 | a6&a9) + base.I32_rotl(a7, a) - h
	bb = T + a2 + ((a7|a8)&a9 | a7&a8) + base.I32_rotl(ba, a) - h
	bc = base.I32_rotl(bb, b)
	bd = base.I32_rotl(a7, b)
	be = a9 + ae + ((ba|bd)&a8 | ba&bd) + base.I32_rotl(bb, a) - h
	bf = base.I32_rotl(ba, b)
	bg = a8 + Z + ((bf|bb)&bd | bf&bb) + base.I32_rotl(be, a) - h
	bh = U + bd + ((be|bc)&bf | be&bc) + base.I32_rotl(bg, a) - h
	bi = base.I32_rotl(bg, b)
	bj = base.I32_rotl(be, b)
	bk = bf + ah + ((bg|bj)&bc | bg&bj) + base.I32_rotl(bh, a) - h
	bl = aa + bc + ((bh|bi)&bj | bh&bi) + base.I32_rotl(bk, a) - h
	bm = base.I32_rotl(bl, b)
	bn = base.I32_rotl(bh, b)
	bo = base.I32_rotl(bk, b)
	bp = bj + af + ((bk|bn)&bi | bk&bn) + base.I32_rotl(bl, a) - h
	bq = bi + ai + (bn&(bl|bo) | bl&bo) + base.I32_rotl(bp, a) - h
	cA = base.I32_rotl(bq, b)
	br = base.I32_rotl(bp, b)
	cB = bn + ab + ((bp|bm)&bo | bp&bm) + base.I32_rotl(bq, a) - h
	cC = bo + ag + ((bq|br)&bm | bq&br) + base.I32_rotl(cB, a) - h
	i = 899497514
	cD = aj + bm + (cA ^ br ^ cB) + base.I32_rotl(cC, a) - i
	cE = base.I32_rotl(cD, b)
	cF = base.I32_rotl(cC, b)
	cG = base.I32_rotl(cB, b)
	cH = br + ac + (cG ^ cA ^ cC) + base.I32_rotl(cD, a) - i
	cI = cA + al + (cF ^ cG ^ cD) + base.I32_rotl(cH, a) - i
	cJ = base.I32_rotl(cI, b)
	cK = base.I32_rotl(cH, b)
	cL = cG + ak + (cE ^ cF ^ cH) + base.I32_rotl(cI, a) - i
	cM = cF + as + (cK ^ cE ^ cI) + base.I32_rotl(cL, a) - i
	cN = at + cE + (cJ ^ cK ^ cL) + base.I32_rotl(cM, a) - i
	cO = base.I32_rotl(cN, b)
	cP = base.I32_rotl(cM, b)
	cQ = base.I32_rotl(cL, b)
	cR = cK + bz + (cQ ^ cJ ^ cM) + base.I32_rotl(cN, a) - i
	cS = cJ + by + (cP ^ cQ ^ cN) + base.I32_rotl(cR, a) - i
	cT = base.I32_rotl(cS, b)
	cU = base.I32_rotl(cR, b)
	cV = base.I32_rotl(Z^ah^aj^at, c)
	cW = cV + cQ + (cO ^ cP ^ cR) + base.I32_rotl(cS, a) - i
	cX = cP + bA + (cU ^ cO ^ cS) + base.I32_rotl(cW, a) - i
	cY = bB + cO + (cT ^ cU ^ cW) + base.I32_rotl(cX, a) - i
	cZ = base.I32_rotl(cY, b)
	c0 = base.I32_rotl(cX, b)
	c1 = base.I32_rotl(cW, b)
	c2 = base.I32_rotl(aa^ai^ak^cV, c)
	c3 = c2 + cU + (c1 ^ cT ^ cX) + base.I32_rotl(cY, a) - i
	c4 = cT + dx + (c0 ^ c1 ^ cY) + base.I32_rotl(c3, a) - i
	c5 = base.I32_rotl(c4, b)
	c6 = base.I32_rotl(c3, b)
	dA = base.I32_rotl(ag^ai^at^bB, c)
	c7 = dA + c1 + (cZ ^ c0 ^ c3) + base.I32_rotl(c4, a) - i
	dB = base.I32_rotl(ab^aj^bz^c2, c)
	c8 = dB + c0 + (c6 ^ cZ ^ c4) + base.I32_rotl(c7, a) - i
	c9 = dy + cZ + (c5 ^ c6 ^ c7) + base.I32_rotl(c8, a) - i
	da = base.I32_rotl(c9, b)
	*(*int32)(unsafe.Add(e, uint32(l0)+16)) = da + dz
	dC = base.I32_rotl(aj^al^cV^dA, c)
	db = base.I32_rotl(c7, b)
	dc = dC + c6 + (db ^ c5 ^ c8) + base.I32_rotl(c9, a) - i
	dD = base.I32_rotl(dc, b)
	*(*int32)(unsafe.Add(e, uint32(l0)+12)) = av + dD
	dd = base.I32_rotl(c8, b)
	de = base.I32_rotl(ac^ak^bA^dB, c) + c5 + (dd ^ db ^ c9) + base.I32_rotl(dc, a) - i
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = am + base.I32_rotl(de, b)
	dE = base.I32_rotl(al^as^bB^dy, c) + db + (dd ^ da ^ dc) + base.I32_rotl(de, a) - i
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = bC + dE
	*(*int32)(unsafe.Add(e, uint32(l0))) = au + base.I32_rotl(ak^at^c2^dC, c) + dd + (da ^ dD ^ de) + base.I32_rotl(dE, a) - i
	return
}
func Fn2146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, lI, lJ, lK, lL, lM, D, lN, lO, lP, lQ, lR, lS, lT, lU, lV int32
	var lW, lX, lY, lZ, l7, l8, l9, c, N, V, E, bu, bv, eM, bw, cg int32
	var ha, hb, W, ch, O, hc, X, ma, mb, mc, md, me, mf, mg, g, mh int32
	var mi, hd, he, mj, d, ci, aa, mk, hf, hg, eN, ml, cj, ck, bx, mm int32
	var hh, mn, mo, by, mp, cl, hi, cm, hj, hk, a4, mq, hl, hm, hn, bz int32
	var eO, mr, ms, ho, mt, a5, mu, hp, cn, eP, mv, mw, mx, eQ, eR, eS int32
	var hq, eT, my, eU, hr, hs, eV, ht, hu, hv, hw, mz, mA, hx, hy, co int32
	var cp, bA, cq, cr, eW, mB, eX, eY, eZ, e0, e1, e2, mC, mD, mE, hz int32
	var bB, aE, a6, bC, hA, mF, bD, mG, hB, hC, e3, e4, mH, mI, mJ, cs int32
	var I, ct, bE, aF, ab, mK, hD, cu, a7, mL, cv, mM, hE, aG, a8, mN int32
	var mO, mP, Q, mQ, hF, e5, e6, mR, hG, aH, bF, cw, hH, hI, hJ, mS int32
	var hK, hL, hM, mT, hN, hO, hP, hQ, hR, hS, hT, hU, hV, cx, R, bG int32
	var a9, ao, ap, mU, mV, bH, mW, hW, mX, mY, mZ, hX, hY, m0, hZ, m1 int32
	var cy, C, m2, m3, h0, m4, m5, m6, bI, af, aq, m7, h1, m8, h2, m9 int32
	var na, cz, nb, h3, e7, nc, h4, bJ, cA, nd, h5, h6, h7, ba, bb, h8 int32
	var ne, nf, ng, nh, cB, ni, cC, nj, nk, nl, cD, nm, h9, ia, nn, ib int32
	var cE, ic, id, ie, ig, ih, e8, e9, no, np, ii, nq, nr, ij, ik, fa int32
	var fb, fc, fd, fe, ns, nt, il, im, G, w, cF, in, io, e, x, y int32
	var nu, ip, iq, nv, nw, bK, cG, bL, nx, ny, nz, cH, nA, ff, ir, nB int32
	var is, nC, nD, it, nE, cI, bc, ag, B, A, nF, iu, iv, cJ, nG, nH int32
	var nI, cK, nJ, iw, cL, nK, fg, ix, fh, iy, nL, cM, cN, nM, nN, nO int32
	var cO, nP, iz, cP, bM, nQ, nR, cQ, nS, nT, iA, iB, cR, ah, ai, nU int32
	var nV, iC, bN, nW, nX, nY, bO, nZ, iD, iE, n0, bP, iF, iG, cS, n1 int32
	var fi, fj, fk, iH, n2, n3, iI, cT, fl, iJ, n4, n5, iK, iL, fm, iM int32
	var iN, iO, fn, iP, n6, n7, iQ, iR, iS, iT, iU, iV, iW, cU, n8, n9 int32
	var fo, fp, fq, iX, oa, ob, iY, iZ, fr, i0, i1, fs, i2, cV, oc, od int32
	var oe, cW, bQ, ac, of, og, oh, J, oi, oj, i3, ok, ol, i4, om, on int32
	var bR, ar, oo, i5, op, i6, oq, or, os, ot, ou, i7, ov, ow, aI, i8 int32
	var ox, oy, oz, oA, oB, oC, oD, i9, oE, oF, cX, oG, ja, oH, jb, jc int32
	var ft, oI, jd, oJ, oK, je, jf, oL, oM, oN, oO, oP, oQ, oR, jg, oS int32
	var oT, oU, jh, oV, f, oW, ji, cY, oX, cZ, oY, oZ, o0, o1, o2, fu int32
	var o3, o4, o5, c0, fv, jj, o6, o7, o8, o9, pa, pb, pc, jk, pd, jl int32
	var fw, jm, jn, as, c1, jo, jp, pe, pf, jq, pg, ph, pi, pj, pk, pl int32
	var pm, pn, po, pp, pq, pr, fx, ps, pt, pu, pv, pw, px, bS, jr, py int32
	var js, pz, pA, pB, pC, pD, fy, pE, pF, pG, aJ, c2, fz, pH, pI, pJ int32
	var pK, pL, pM, pN, jt, pO, pP, ju, pQ, bT, jv, jw, pR, jx, c3, pS int32
	var pT, fA, pU, fB, pV, pW, c4, pX, pY, pZ, p0, p1, p2, fC, p3, p4 int32
	var p5, fD, p6, jy, jz, p7, fE, jA, jB, jC, H, aj, K, p8, jD, jE int32
	var p9, qa, qb, qc, qd, bd, qe, qf, qg, qh, qi, qj, aK, c5, c6, c7 int32
	var c8, fF, qk, ql, qm, qn, qo, qp, qq, jF, qr, qs, jG, qt, bU, jH int32
	var jI, qu, jJ, qv, qw, fG, qx, fH, qy, qz, aL, fI, qA, qB, qC, qD int32
	var qE, qF, be, qG, qH, qI, fJ, qJ, jK, qK, fK, fL, qL, qM, qN, qO int32
	var qP, jL, qQ, qR, jM, fM, fN, bV, qS, jN, qT, qU, qV, qW, qX, c9 int32
	var qY, qZ, q0, q1, aM, da, db, fO, q2, q3, q4, q5, q6, q7, q8, jO int32
	var q9, ra, jP, rb, bW, jQ, jR, rc, jS, fP, rd, re, fQ, rf, fR, rg int32
	var rh, bf, fS, ri, rj, rk, rl, rm, rn, dc, ro, rp, rq, fT, rr, S int32
	var rs, jT, dd, rt, jU, jV, ru, rv, rw, rx, ry, bg, rz, rA, rB, rC int32
	var rD, rE, aN, de, df, dg, dh, fU, rF, rG, rH, rI, rJ, rK, rL, jW int32
	var rM, rN, jX, rO, bX, jY, jZ, rP, j0, rQ, rR, fV, rS, fW, rT, rU int32
	var aO, fX, rV, rW, rX, rY, rZ, r0, bh, r1, r2, r3, fY, r4, j1, r5 int32
	var r6, di, r7, j2, r8, r9, sa, sb, sc, bi, sd, se, sf, sg, sh, si int32
	var aP, dj, dk, dl, dm, fZ, sj, sk, sl, sm, sn, so, sp, j3, sq, sr int32
	var j4, ss, bY, j5, j6, st, j7, su, sv, f0, sw, f1, sx, sy, aQ, f2 int32
	var sz, sA, sB, sC, sD, sE, bj, sF, sG, sH, f3, sI, ad, sJ, sK, j8 int32
	var sL, sM, sN, f4, ak, al, j9, ka, sO, f5, sP, sQ, sR, sS, sT, bZ int32
	var sU, sV, sW, sX, sY, aR, dn, do, dp, f6, sZ, s0, s1, s2, s3, s4 int32
	var s5, kb, s6, s7, kc, s8, b0, kd, ke, s9, kf, kg, ta, tb, f7, tc int32
	var f8, td, te, aS, dq, tf, tg, th, ti, tj, tk, b1, tl, tm, tn, f9 int32
	var to, ga, tp, dr, tq, kh, tr, ts, tt, tu, tv, bk, tw, tx, ty, tz int32
	var tA, tB, aT, ds, dt, du, dv, gb, tC, tD, tE, tF, tG, tH, tI, ki int32
	var tJ, tK, kj, tL, b2, kk, kl, tM, km, tN, tO, gc, tP, gd, tQ, tR int32
	var aU, ge, tS, tT, tU, tV, tW, tX, bl, tY, tZ, t0, gf, t1, gg, t2 int32
	var aV, t3, t4, t5, t6, t7, t8, b3, t9, ua, ub, uc, ud, kn, Y, at int32
	var gh, dw, ue, uf, ug, uh, ui, uj, uk, dx, ul, um, dy, un, ko, uo int32
	var kp, kq, gi, up, kr, uq, ur, ks, au, us, dz, ut, gj, uu, uv, uw int32
	var kt, ku, gk, gl, ux, dA, uy, gm, dB, uz, uA, kv, uB, dC, kw, kx int32
	var uC, dD, uD, uE, uF, uG, uH, aW, uI, uJ, uK, uL, uM, uN, uO, am int32
	var dE, dF, dG, dH, gn, ky, uP, uQ, uR, uS, uT, uU, uV, kz, uW, uX int32
	var kA, uY, dI, kB, kC, uZ, kD, u0, u1, gp, u2, dJ, u3, u4, aX, gq int32
	var gr, u5, u6, u7, u8, kE, u9, va, vb, vc, vd, ve, vf, aY, vg, vh int32
	var vi, kF, vj, kG, vk, kH, vl, kI, vm, dK, vn, vo, gs, gt, gu, gv int32
	var vp, vq, vr, vs, vt, vu, b4, vv, vw, vx, vy, vz, gw, vA, vB, vC int32
	var vD, vE, b5, vF, vG, vH, vI, vJ, aZ, dL, dM, dN, gx, vK, vL, vM int32
	var vN, vO, vP, vQ, kJ, vR, vS, kK, vT, b6, kL, kM, vU, kN, kO, vV int32
	var vW, gy, vX, gz, vY, vZ, a0, dO, v0, v1, v2, v3, v4, v5, b7, v6 int32
	var v7, v8, gA, v9, gB, wa, wb, wc, gC, wd, gD, we, wf, wg, wh, wi int32
	var bm, wj, wk, wl, wm, wn, wo, a1, dP, dQ, dR, dS, gE, wp, wq, wr int32
	var ws, wt, wu, wv, kP, ww, wx, kQ, wy, b8, kR, kS, wz, kT, wA, wB int32
	var gF, wC, gG, wD, wE, a2, gH, wF, wG, wH, wI, wJ, wK, bn, wL, wM int32
	var wN, gI, wO, kU, wP, gJ, kV, kW, kX, kY, wQ, kZ, k0, gK, gL, wR int32
	var k1, wS, wT, wU, wV, wW, gM, wX, wY, wZ, a3, dT, gN, w0, w1, w2 int32
	var w3, w4, w5, w6, k2, w7, w8, k3, w9, b9, k4, k5, xa, k6, dU, xb int32
	var xc, gO, xd, gP, xe, xf, dV, xg, xh, xi, xj, xk, xl, gQ, xm, xn int32
	var xo, gR, xp, k7, xq, gS, bo, gT, gU, gV, gW, ca, gX, gY, xr, xs int32
	var k8, xt, bp, dW, dX, dY, dZ, d0, d1, d2, d3, xu, xv, xw, xx, xy int32
	var xz, xA, xB, d4, xC, xD, xE, xF, xG, xH, xI, k9, xJ, la, d5, lb int32
	var lc, gZ, xK, ld, xL, xM, xN, xO, xP, xQ, xR, le, xS, xT, xU, xV int32
	var xW, xX, xY, d6, xZ, x0, x1, x2, x3, d7, x4, x5, x6, x7, Z, lf int32
	var lg, g0, x8, x9, ya, yb, yc, yd, ye, g1, yf, yg, lh, yh, d8, d9 int32
	var yi, li, yj, lj, lk, g2, yk, ll, yl, ym, ea, yn, yo, lm, ln, T int32
	var yp, yq, lo, yr, eb, lp, lq, ys, yt, lr, yu, ls, yv, g3, yw, yx int32
	var ec, yy, yz, yA, yB, yC, yD, yE, lt, lu, lv, yF, yG, yH, yI, yJ int32
	var yK, ed, yL, yM, yN, yO, ae, av, aw, ax, ay, az, aA, aB, aC, yP int32
	var yQ, yR, aD, ee, ef, eg, cb, eh, bq, ei, ej, ek, cc, el, yS, yT int32
	var yU, yV, lw, lx, ly, em, en, eo, U, ep, P, eq, er, es, et, eu int32
	var yW, yX, yY, yZ, y0, y1, lz, lA, g4, y2, y3, y4, g5, ev, ew, ex int32
	var br, ey, ez, eA, eB, eC, eD, eE, y5, y6, eF, y7, y8, eG, y9, za int32
	var zb, g6, zc, zd, ze, zf, zg, lB, lC, lD, zh, zi, g7, zj, zk, zl int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, zm, zn, zo int32
	var zp, zq, zr, F, zs, zt, zu int32
	var zv, eH, lE, cd, zw, zx, bs, g8, lF, eI, g9, ce, bt, cf, an, zy int64
	var z, lG, zz, lH, eJ, eK, eL, v int64
	_, _, _, _ = pg, xL, zd, zf
	L = 0
	lI = m.G1
	if lI == 2 {
		goto N
	}
	c = l0
	N = l1
	V = l2
	E = l3
	bu = l4
	bv = l5
	eM = l6
	bw = L
	cg = L
	ha = L
	hb = L
	W = L
	ch = L
	O = L
	hc = L
	X = L
	eH = 0
O:
	ma = m.G1
	if ma == 2 {
		goto P
	}
	g = L
Q:
	mh = m.G1
	if mh == 0 {
		goto R
	}
	d = ha
	ci = hb
	aa = hc
S:
	mk = m.G1
	if mk == 0 {
		goto T
	}
	cj = cg
	ck = ci
	bx = ch
	cd = eH
U:
	mm = m.G1
	hh = 0
	if base.B2i32(mm == hh)|base.B2i32(g == hh) != 0 {
		goto V
	}
	by = bw
W:
	mp = m.G1
	if mp == 0 {
		goto X
	}
	cm = by
	hj = cj
	hk = ck
	a4 = bx
	bs = cd
Y:
	mq = m.G1
	if mq == 0 {
		goto Z
	}
	bz = hj
	eO = hk
aa:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
	a5 = cm
ac:
	mu = m.G1
	if mu == 0 {
		goto ad
	}
	cn = N
	eP = eO
ae:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
ag:
	mx = m.G1
	if mx == 0 {
		goto b
	}
	eQ = cn
	eR = a5
	eS = bz
	hq = eP
	eT = a4
	g8 = bs
ah:
	my = m.G1
	if my != 0 {
		goto ai
	}
	eU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if eU != 0 {
		eX = eQ
		eY = V
		eZ = eR
		e0 = eS
		e1 = eU
		e2 = eT
		g9 = g8
		goto aj
	}
	hr = eU
	hs = V + 4
ak:
	eV = eQ
	ht = eR
	hu = hr
	hv = eT
	lF = g8
	hw = hs
al:
	mz = m.G1
	if mz == 0 {
		goto am
	}
	hx = V
	hy = ht
an:
	co = eV
	cp = hx
	bA = hy
	cq = hw
	cr = hu
	eW = hv
	eI = lF
ao:
	mB = m.G1
	if mB == 0 {
		goto ap
	}
	eX = co
	eY = cp
	eZ = bA
	e0 = cq
	e1 = cr
	e2 = eW
	g9 = eI
aj:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(g == 3) != 0 {
		goto aq
	}
ar:
	mE = m.G1
	if mE == 0 {
		goto b
	}
	hz = eX
	bB = eY
	aE = eZ
	a6 = e0
	bC = e1
	hA = e2
	ce = g9
as:
	mF = m.G1
	if mF == 0 {
		goto at
	}
	e3 = hz
	e4 = hA
au:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(g == 4) != 0 {
		goto av
	}
aw:
	mJ = m.G1
	if mJ == 0 {
		goto b
	}
	cs = e3
	I = bB
	ct = aE
	bE = a6
	aF = bC
	ab = e4
	bt = ce
f:
	mK = m.G1
	if mK == 0 {
		goto ax
	}
	cu = cs
	a7 = ct
ay:
	mL = m.G1
	if mL == 0 {
		goto az
	}
	aG = cu
	a8 = bE
	cf = bt
aA:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(g == 5) != 0 {
		goto aB
	}
	Q = aF
aC:
	mQ = m.G1
	if mQ == 0 {
		goto aD
	}
	hR = aG
	hS = a7
	hT = a8
	hU = W
	hV = O
aE:
	cx = hR
	R = hS
	bG = hT
	a9 = Q
	ao = hU
	ap = hV
	an = cf
g:
	mU = m.G1
	if mU == 0 {
		goto aF
	}
	bH = cx
aG:
	mW = m.G1
	if bH != 0 {
		goto aH
	}
	hW = 1
aI:
	if hW != 0 {
		goto aJ
	}
	hY = bH
aK:
	m0 = m.G1
	if m0 == 0 {
		goto aL
	}
	cy = hY
	C = bG
aM:
	m2 = m.G1
	if m2 == 0 {
		goto aN
	}
	bI = cy
	af = a9
	aq = X
aO:
	m7 = m.G1
	if bI != 0 {
		goto aP
	}
	h1 = 1
aQ:
	if h1 != 0 {
		goto aR
	}
	e7 = ap
aS:
	nc = m.G1
	if nc == 0 {
		goto aT
	}
	bJ = bI
	cA = ao
aU:
	nd = m.G1
	if nd == 0 {
		goto aV
	}
	h6 = bJ
	h7 = cA
aW:
	ba = h6
	bb = h7
	h8 = e7
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ne = m.G1
	if ne == 0 {
		goto aY
	}
	cB = h8
aZ:
	ni = m.G1
	if ni == 0 {
		goto a0
	}
	cC = cB
a1:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(g == 8) != 0 {
		goto a2
	}
	cD = cC
a3:
	nm = m.G1
	if cD != 0 {
		goto a4
	}
	h9 = 1
a5:
	if h9 == 0 {
		aD = c
		ee = ba
		ef = I
		eg = E
		cb = R
		eh = C
		bq = d
		ei = af
		ej = bb
		ek = ab
		cc = cD
		el = aq
		eJ = an
		goto x
	}
	ia = cD
a6:
	nn = m.G1
	if nn == 0 {
		goto a7
	}
	id = ba
	ie = bb
	ig = ia
a8:
	ih = id
	e8 = ie
	e9 = ig
a9:
	no = m.G1
	if no == 0 {
		goto ba
	}
	ik = ih
bb:
	fa = ik
	fb = af
	fc = e8
	fd = e9
	fe = aq
y:
	ns = m.G1
	if ns == 0 {
		goto bc
	}
	il = fa
bd:
	im = il
	G = I
	w = R
	cF = C
	in = fb
	io = fc
	e = ab
	x = fd
	y = fe
	z = an
be:
	nu = m.G1
	if nu == 0 {
		goto bf
	}
	bK = im
	cG = in
	bL = io
bg:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(g == 9) != 0 {
		goto bh
	}
	cH = cG
bi:
	nA = m.G1
	if nA == 0 {
		goto bj
	}
	cI = bK
	bc = E
	ag = cF
	B = cH
	A = bL
bk:
	nF = m.G1
	if nF == 0 {
		goto bl
	}
	cJ = cI
bm:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(g == 10) != 0 {
		goto bn
	}
	cK = cJ
bo:
	nJ = m.G1
	if cK != 0 {
		goto bp
	}
	iw = 1
bq:
	if iw == 0 {
		ae = c
		av = cK
		aw = G
		ax = bc
		ay = w
		az = ag
		aA = d
		aB = B
		aC = A
		goto c
	}
	cL = cK
z:
	nK = m.G1
	if nK == 0 {
		goto br
	}
	cM = cL
	cN = bc
bs:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(g == 11) != 0 {
		goto bt
	}
	cO = cM
bu:
	nP = m.G1
	if cO != 0 {
		goto bv
	}
	iz = 1
bw:
	if iz == 0 {
		ae = c
		av = cO
		aw = G
		ax = cN
		ay = w
		az = ag
		aA = d
		aB = B
		aC = A
		goto c
	}
	cP = cO
	bM = cN
h:
	nQ = m.G1
	if nQ == 0 {
		goto bx
	}
	cQ = cP
by:
	nS = m.G1
	if nS == 0 {
		goto bz
	}
	cR = cQ
	ah = bM
	ai = ag
bA:
	nU = m.G1
	if nU == 0 {
		goto bB
	}
	bN = cR
bC:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(g == 12) != 0 {
		goto bD
	}
bE:
	nY = m.G1
	if nY == 0 {
		ae = c
		av = bN
		aw = G
		ax = ah
		ay = w
		az = ai
		aA = d
		aB = B
		aC = A
		goto c
	}
	bO = bN
bF:
	nZ = m.G1
	if nZ == 0 {
		goto bG
	}
	cV = bO
bH:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(g == 13) != 0 {
		goto bI
	}
bJ:
	oe = m.G1
	if oe == 0 {
		ae = c
		av = cV
		aw = G
		ax = ah
		ay = w
		az = ai
		aA = d
		aB = B
		aC = A
		goto c
	}
	cW = cV
	bQ = ah
	ac = ai
A:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(g == 14) != 0 {
		goto bK
	}
	J = cW
bL:
	oi = m.G1
	if oi == 0 {
		goto bM
	}
	bR = G
	ar = bQ
bN:
	oo = m.G1
	if bR != 0 {
		goto bO
	}
	i5 = 1
bP:
	if i5 == 0 {
		gS = c
		bo = J
		gT = bR
		gU = ar
		gV = w
		gW = ac
		ca = d
		gX = B
		gY = A
		goto B
	}
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(g == 15) != 0 {
		goto bQ
	}
	f = w
bR:
	oW = m.G1
	if oW == 0 {
		goto bS
	}
	cY = bR
bT:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(g == 16) != 0 {
		goto bU
	}
bV:
	pw = m.G1
	px = m.G1
	if px != 0 {
		goto bW
	}
	bS = base.B2i32(bv == 0)
bX:
	if bS != 0 {
		goto bY
	}
	jr = 1
bZ:
	if jr != 0 {
		goto b0
	}
	jz = bS
b1:
	p7 = m.G1
	if p7 == 0 {
		goto b2
	}
	H = jz
	aj = cY
	K = ac
b3:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(g == 18) != 0 {
		goto b4
	}
	jK = ar
b5:
	qK = m.G1
	if qK == 0 {
		goto b6
	}
	fN = jK
	bV = A
b7:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(g == 19) != 0 {
		goto b8
	}
	S = B
b9:
	rs = m.G1
	if rs == 0 {
		goto ca
	}
	dd = fN
cb:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(g == 20) != 0 {
		goto cc
	}
	j1 = dd
cd:
	r5 = m.G1
	if r5 == 0 {
		goto ce
	}
	di = j1
cf:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(g == 21) != 0 {
		goto cg
	}
	ad = di
ch:
	sJ = m.G1
	sK = m.G1
	if sK != 0 {
		goto ci
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	sL = *(*int32)(unsafe.Add(a, uint32(f)))
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(sL)+83)))
	if sM == 0 {
		goto cj
	}
	f4 = 18703480
ck:
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = j8
	ak = f4
	al = j8
	j9 = base.B2i32(bu|bv == 0)
cl:
	if j9 != 0 {
		goto cm
	}
	ka = 1
cn:
	if ka != 0 {
		goto co
	}
	dr = aj
cp:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(g == 23) != 0 {
		goto cq
	}
	gg = dr
cr:
	t2 = m.G1
	if t2 == 0 {
		goto cs
	}
ct:
	aV = gg
cu:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(g == 24) != 0 {
		goto cv
	}
cw:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(g == 25) != 0 {
		goto cx
	}
	gB = c
cy:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(g == 26) != 0 {
		goto cz
	}
	gC = gB
cA:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(g == 27) != 0 {
		goto cB
	}
	kU = gC
cC:
	wP = m.G1
	if wP == 0 {
		goto cD
	}
	gK = kU
	gL = H
cE:
	wR = m.G1
	if base.B2i32(wR == 0)|base.B2i32(g == 28) != 0 {
		goto cF
	}
	k7 = gK
cG:
	xq = m.G1
	if xq == 0 {
		goto b
	}
	gS = k7
	bo = gL
	gT = aV
	gU = ad
	gV = f
	gW = K
	ca = ak
	gX = S
	gY = al
B:
	xr = m.G1
	if xr == 0 {
		goto cH
	}
	bp = gS
	dW = bo
	dX = gT
	dY = gU
	dZ = gV
	d0 = gW
	d1 = ca
	d2 = gX
	d3 = gY
cI:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(g == 29) != 0 {
		goto cJ
	}
cK:
	xY = m.G1
	if base.B2i32(xY == 0)|base.B2i32(g == 30) != 0 {
		goto cL
	}
cM:
	ae = bp
	av = dW
	aw = dX
	ax = dY
	ay = dZ
	az = d0
	aA = d1
	aB = d2
	aC = d3
c:
	yP = m.G1
	if yP == 0 {
		goto cN
	}
	aD = ae
	ee = av
	ef = aw
	eg = ax
	cb = ay
	eh = az
	bq = aA
	ei = aB
	ej = aC
	ek = e
	cc = x
	el = y
	eJ = z
x:
	yS = m.G1
	if yS == 0 {
		goto cO
	}
	lx = aD
cP:
	ly = lx
	em = ee
	en = ef
	eo = eg
	U = cb
	ep = eh
	P = bq
	eq = ei
	er = ej
	es = ek
	et = cc
	eu = el
	eK = eJ
cQ:
	yW = m.G1
	if yW == 0 {
		goto cR
	}
	g4 = ly
cS:
	y2 = m.G1
	if base.B2i32(y2 == 0)|base.B2i32(g == 31) != 0 {
		goto cT
	}
cU:
	y4 = m.G1
	if y4 == 0 {
		goto b
	}
	g5 = g4
	ev = em
	ew = en
	ex = eo
	br = U
	ey = ep
	ez = P
	eA = eq
	eB = er
	eC = es
	eD = et
	eE = eu
	eL = eK
C:
	y5 = m.G1
	if y5 == 0 {
		goto cV
	}
	eF = g5
cW:
	y7 = m.G1
	if y7 == 0 {
		goto cX
	}
	eG = eF
cY:
	y9 = m.G1
	if base.B2i32(y9 == 0)|base.B2i32(g == 32) != 0 {
		goto cZ
	}
	g6 = eG
c0:
	zc = m.G1
	if zc == 0 {
		goto c1
	}
	lC = g6
c2:
	lD = lC
c3:
	zh = m.G1
	if zh == 0 {
		goto c4
	}
	g7 = lD
c5:
	zj = m.G1
	if base.B2i32(zj == 0)|base.B2i32(g == 33) != 0 {
		goto c6
	}
b:
	zl = m.G1
	if zl == 0 {
		goto c7
	}
c8:
	m.StepsLeft = b
	return
N:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 72
	lM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(D)))
	lO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	lQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(D)+24))
	lT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	lU = *(*int32)(unsafe.Add(a, uint32(D)+32))
	lV = *(*int32)(unsafe.Add(a, uint32(D)+36))
	lW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	lX = *(*int32)(unsafe.Add(a, uint32(D)+44))
	lY = *(*int32)(unsafe.Add(a, uint32(D)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(D)+52))
	l7 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	zv = *(*int64)(unsafe.Add(a, uint32(D)+60))
	l8 = *(*int32)(unsafe.Add(a, uint32(D)+68))
	l9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = lN
	N = l9
	V = lO
	E = lP
	bu = lQ
	bv = lR
	eM = lS
	bw = lT
	cg = lU
	ha = lV
	hb = lW
	W = lX
	ch = lY
	O = lZ
	hc = l7
	X = l8
	eH = zv
	goto O
a:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = u
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = eM
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(F)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = t
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 72
	m.StepsLeft = b
	return
P:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	g = mg
	goto Q
R:
	mi = m.G0
	hd = mi - 48
	m.G0 = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(he)+201)))
	d = he
	ci = base.B2i32(mj == 0)
	aa = hd
	goto S
T:
	if ci != 0 {
		cm = bw
		hj = cg
		hk = ci
		a4 = ch
		bs = eH
		goto Y
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+196))
	hg = base.B2i32(hf != 1)
	if hf != 1 {
		eQ = N
		eR = bw
		eS = cg
		hq = hg
		eT = ch
		g8 = eH
		goto ah
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	ml = base.B2i32(eN == 1)
	if eN == 1 {
		goto c9
	}
	lE = 14
da:
	cj = ml
	ck = hg
	bx = eN
	cd = lE
	goto U
c9:
	lE = 19
	goto da
V:
	m.StepsLeft = b - 1
	mn = Fn1603(m, d, cd)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		h = c
		i = N
		j = V
		k = E
		l = bw
		n = cj
		o = d
		p = ck
		q = W
		r = bx
		s = O
		t = X
		v = cd
		u = 0
		goto a
	}
	by = mn
	goto W
X:
	if by == 0 {
		goto db
	}
	if cj != 0 {
		goto dc
	}
	cl = 14
dd:
	if cl != 0 {
		goto de
	}
df:
	zx = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = zx
	im = N
	G = N
	w = by
	cF = cl
	in = ck
	io = W
	e = bx
	x = O
	y = X
	z = cd
	goto be
db:
	zw = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = zw
	goto b
dc:
	cl = 19
	goto dd
de:
	if bx == 1 {
		goto dg
	}
	hi = 16825689
dh:
	base.MemoryCopy(m, by, hi, cl)
	goto df
dg:
	hi = 16825670
	goto dh
Z:
	hl = V + 4
	hm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hn = base.B2i32(hm == 0)
	if hm == 0 {
		eV = N
		ht = cm
		hu = hn
		hv = a4
		lF = bs
		hw = hl
		goto al
	}
	bz = hl
	eO = hn
	goto aa
ab:
	m.StepsLeft = b - 1
	ms = Fn2212(m, d, N)
	a = m.M
	b = m.StepsLeft
	ho = 1
	mt = m.G1
	if mt == ho {
		h = c
		i = N
		j = V
		k = E
		l = cm
		n = bz
		o = d
		p = eO
		q = W
		r = a4
		s = O
		t = X
		v = bs
		u = ho
		goto a
	}
	a5 = ms
	goto ac
ad:
	hp = base.B2i32(0 <= a5)
	if 0 <= a5 {
		co = N
		cp = V
		bA = a5
		cq = bz
		cr = hp
		eW = a4
		eI = bs
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = N
	cn = aa + 32
	eP = hp
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16915491, cn)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		h = c
		i = cn
		j = V
		k = E
		l = a5
		n = bz
		o = d
		p = eP
		q = W
		r = a4
		s = O
		t = X
		v = bs
		u = 2
		goto a
	}
	goto ag
ai:
	hr = hq
	hs = eS
	goto ak
am:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	hx = eV
	hy = mA
	goto an
ap:
	if E != 0 {
		hz = co
		bB = cp
		aE = bA
		a6 = cq
		bC = cr
		hA = eW
		ce = eI
		goto as
	}
	cs = co
	I = cp
	ct = bA
	bE = cq
	aF = cr
	ab = bA
	bt = eI
	goto f
aq:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16872097, 0)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		h = c
		i = eX
		j = eY
		k = E
		l = eZ
		n = e0
		o = d
		p = e1
		q = W
		r = e2
		s = O
		t = X
		v = g9
		u = 3
		goto a
	}
	goto ar
at:
	bD = 1
	mG = base.B2i32(aE == bD)
	if aE == bD {
		cs = mG
		I = bB
		ct = aE
		bE = a6
		aF = bC
		ab = bD
		bt = ce
		goto f
	}
	hB = *(*int32)(unsafe.Add(a, uint32(a6)))
	hC = base.B2i32(hB == 0)
	if hB == 0 {
		cs = hC
		I = bB
		ct = aE
		bE = a6
		aF = bC
		ab = bD
		bt = ce
		goto f
	}
	e3 = hC
	e4 = bD
	goto au
av:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16899736, 0)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		h = c
		i = e3
		j = bB
		k = E
		l = aE
		n = a6
		o = d
		p = bC
		q = W
		r = e4
		s = O
		t = X
		v = ce
		u = 4
		goto a
	}
	goto aw
ax:
	hD = 0
	cu = base.B2i32(I == hD)
	a7 = hD
	goto ay
az:
	if cu != 0 {
		cx = cu
		R = a7
		bG = bE
		a9 = aF
		ao = W
		ap = O
		an = bt
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	mM = base.B2i32(cv == 0)
	if cv == 0 {
		cx = mM
		R = a7
		bG = cv
		a9 = aF
		ao = W
		ap = O
		an = bt
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aG = hE
	a8 = cv
	cf = base.I64_extend_i32_u(hE) + 1
	goto aA
aB:
	m.StepsLeft = b - 1
	mO = Fn1603(m, d, cf)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		h = c
		i = aG
		j = I
		k = E
		l = a7
		n = a8
		o = d
		p = aF
		q = W
		r = ab
		s = O
		t = X
		v = cf
		u = 5
		goto a
	}
	Q = mO
	goto aC
aD:
	hF = base.B2i32(Q == 0)
	if Q == 0 {
		cx = aG
		R = a7
		bG = a8
		a9 = Q
		ao = hF
		ap = O
		an = cf
		goto g
	}
	if aG != 0 {
		goto di
	}
dj:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+Q))) = uint8(e5)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	mR = int32(*(*int8)(unsafe.Add(a, uint32(e6)+uint32(_consts[12]))))
	hG = base.B2i32(e5 <= mR)
	if hG == e5 {
		goto dk
	}
	hN = hG
	hO = a8
	hP = hF
	hQ = O
dl:
	hR = hN
	hS = Q
	hT = hO
	hU = hP
	hV = hQ
	goto aE
di:
	base.MemoryCopy(m, Q, a8, aG)
	goto dj
dk:
	if e6 == 91 {
		goto dm
	}
	aH = e6
dn:
	bF = Q
	cw = 1
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(cw+Q))))
	if hH == aH {
		goto dp
	}
	hK = cw
	hL = hH
dq:
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(hL)
	hM = 1
	bF = bF + hM
	cw = hK + hM
	goto do
dm:
	aH = 93
	goto dn
dr:
	mT = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(mT)
	hN = bF
	hO = aH
	hP = aH
	hQ = mS
	goto dl
dp:
	hI = cw + 1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q+hI))))
	mS = base.B2i32(aH != hJ)
	if aH != hJ {
		goto dr
	}
	hK = hI
	hL = aH
	goto dq
aF:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	bH = base.B2i32(uint32(mV) < 2)
	goto aG
aH:
	hW = mW
	goto aI
aJ:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(g == 6) != 0 {
		goto ds
	}
	hX = bH
dt:
	hY = hX
	goto aK
ds:
	m.StepsLeft = b - 1
	mY = Fn2169(m, c, R, I)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		h = c
		i = bH
		j = I
		k = E
		l = R
		n = bG
		o = d
		p = a9
		q = ao
		r = ab
		s = ap
		t = X
		v = an
		u = 6
		goto a
	}
	hX = mY
	goto dt
aL:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+201)))
	cy = m1
	C = hZ
	goto aM
aN:
	if cy != 0 {
		fa = cy
		fb = a9
		fc = ao
		fd = ap
		fe = X
		goto y
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+77)))
	*(*uint8)(unsafe.Add(a, uint32(C)+80)) = uint8(m4)
	m5 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+78)))
	bI = m6 & 1
	af = c + 4
	aq = m5
	goto aO
aP:
	h1 = m7
	goto aQ
aR:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(g == 7) != 0 {
		goto du
	}
	cz = ap
dv:
	nb = m.G1
	if cz != 0 {
		goto dw
	}
	h3 = 1
dx:
	if h3 == 0 {
		aD = c
		ee = bI
		ef = I
		eg = E
		cb = R
		eh = C
		bq = d
		ei = af
		ej = ao
		ek = ab
		cc = cz
		el = aq
		eJ = an
		goto x
	}
	e7 = cz
	goto aS
du:
	h2 = 0
	m.StepsLeft = b - 1
	m9 = Fn1770(m, C, h2, af, h2)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		h = c
		i = bI
		j = I
		k = E
		l = R
		n = C
		o = d
		p = af
		q = ao
		r = ab
		s = ap
		t = aq
		v = an
		u = 7
		goto a
	}
	cz = m9
	goto dv
dw:
	h3 = nb
	goto dx
aT:
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bJ = h4
	cA = base.B2i32(h4 < 2)
	goto aU
aV:
	if cA != 0 {
		ih = bJ
		e8 = cA
		e9 = e7
		goto a9
	}
	h5 = 4
	h6 = bJ<<(uint(h5)%32) - h5
	h7 = bJ + 1
	goto aW
aY:
	nf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ng = *(*int32)(unsafe.Add(a, uint32(nf+ba)))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ng)+78)))
	cB = nh & 1
	goto aZ
a0:
	if cB != 0 {
		ia = cB
		goto a6
	}
	cC = bb - 2
	goto a1
a2:
	m.StepsLeft = b - 1
	nk = Fn1770(m, C, cC, af, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		h = c
		i = ba
		j = I
		k = E
		l = R
		n = C
		o = d
		p = af
		q = bb
		r = ab
		s = cC
		t = aq
		v = an
		u = 8
		goto a
	}
	cD = nk
	goto a3
a4:
	h9 = nm
	goto a5
a7:
	ib = ba - 16
	cE = bb - 1
	ic = base.B2i32(2 < uint32(cE))
	if 2 < uint32(cE) {
		ba = ib
		bb = cE
		h8 = ic
		goto aX
	}
	id = ib
	ie = cE
	ig = ic
	goto a8
ba:
	if aq&1 == 0 {
		goto dy
	}
dz:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(C)+91)))
	nq = base.B2i32(ii == 0)
	if ii == 0 {
		fa = nq
		fb = af
		fc = e8
		fd = e9
		fe = aq
		goto y
	}
	nr = *(*int32)(unsafe.Add(a, uint32(C)+24))
	ij = nr | 16
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = ij
	ik = ij
	goto bb
dy:
	np = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = np & -2
	goto dz
bc:
	zy = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = zy
	nt = base.B2i32(R == 0)
	if R == 0 {
		goto b
	}
	il = nt
	goto bd
bf:
	if bu != 0 {
		goto dA
	}
	ip = 16879672
dB:
	iq = e << 4
	nv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nw = *(*int32)(unsafe.Add(a, uint32(iq+nv)))
	bK = iq
	cG = nw
	bL = ip
	goto bg
dA:
	ip = 16783846
	goto dB
bh:
	m.StepsLeft = b - 1
	ny = Fn2213(m, c, w, bL, w, cG)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		h = c
		i = bK
		j = G
		k = E
		l = w
		n = cF
		o = d
		p = cG
		q = bL
		r = e
		s = x
		t = y
		v = z
		u = 9
		goto a
	}
	cH = ny
	goto bi
bj:
	if cH != 0 {
		ae = c
		av = bK
		aw = G
		ax = E
		ay = w
		az = cF
		aA = d
		aB = cH
		aC = bL
		goto c
	}
	ff = 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	nB = base.B2i32(ir == ff)
	if ir == ff {
		goto dC
	}
	is = E
dD:
	nC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+bK)))
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	nE = *(*int32)(unsafe.Add(a, uint32(it)+388))
	cI = it
	bc = base.B2i32(nE == 0)
	ag = is
	B = nB
	A = nD
	goto bk
dC:
	is = ff
	goto dD
bl:
	if bc != 0 {
		cL = cI
		goto z
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+201)))
	if iu != 0 {
		cL = iu
		goto z
	}
	if ag == 1 {
		goto dE
	}
	iv = 16825689
dF:
	cJ = iv
	goto bm
dE:
	iv = 16825670
	goto dF
bn:
	m.StepsLeft = b - 1
	nH = Fn2211(m, c, 18, cJ, 0, A)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		h = c
		i = cJ
		j = G
		k = bc
		l = w
		n = ag
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 10
		goto a
	}
	cK = nH
	goto bo
bp:
	iw = nJ
	goto bq
br:
	if bv != 0 {
		cP = cL
		bM = bc
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	ix = *(*int32)(unsafe.Add(a, uint32(fg)+388))
	fh = base.B2i32(ix == 0)
	if ix == 0 {
		cP = fg
		bM = fh
		goto h
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+201)))
	if iy != 0 {
		cP = iy
		bM = fh
		goto h
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(ag+bu<<1)+uint32(_consts[13]))))
	cM = nL
	cN = fh
	goto bs
bt:
	m.StepsLeft = b - 1
	nN = Fn2211(m, c, cM, w, 0, A)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		h = c
		i = cM
		j = G
		k = cN
		l = w
		n = ag
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 11
		goto a
	}
	cO = nN
	goto bu
bv:
	iz = nP
	goto bw
bx:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	cQ = nR
	goto by
bz:
	if cQ != 0 {
		cW = cQ
		bQ = bM
		ac = ag
		goto A
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(nT+e<<4)))
	m.StepsLeft = b - 1
	iB = Fn1771(m, d, w, iA)
	a = m.M
	b = m.StepsLeft
	cR = iA
	ah = base.B2i32(iB == 0)
	ai = iB
	goto bA
bB:
	if ah != 0 {
		bO = cR
		goto bF
	}
	if eM != 0 {
		bp = c
		dW = cR
		dX = G
		dY = ah
		dZ = w
		d0 = ai
		d1 = d
		d2 = B
		d3 = A
		goto cI
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+43)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = G
	if nV == 2 {
		goto dG
	}
	iC = 16879672
dH:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = iC
	bN = aa + 16
	goto bC
dG:
	iC = 16783846
	goto dH
bD:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16799832, bN)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		h = c
		i = bN
		j = G
		k = ah
		l = w
		n = ai
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 12
		goto a
	}
	goto bE
bG:
	iD = 0
	iE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if iD < iE {
		goto dI
	}
dJ:
	fs = 0
dK:
	i2 = base.B2i32(fs == 0)
	if fs == 0 {
		cW = i2
		bQ = ah
		ac = ai
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	cV = i2
	goto bH
dI:
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = iD
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = base.B2i32(uint32(bP) < 2)
	iG = n0 + (bP^iF)<<4
	cS = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	if bO == 0 {
		goto i
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(iG)))
	fi = n1
	fj = bO
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if fk == iH {
		goto dN
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[14]))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[14]))))
	if n2 != n3 {
		goto dO
	}
dP:
	iI = 1
	fi = fi + iI
	fj = fj + iI
	goto dM
j:
	i1 = bP + 1
	if i1 != iE {
		bP = i1
		goto dL
	}
	goto dJ
i:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if iK == 0 {
		goto dQ
	}
	iL = iK
	fm = w + 1
	iM = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = (iM + iL&223) * -1640531535
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if iO != 0 {
		iL = iO
		fm = fm + 1
		iM = iN
		goto dR
	}
	fn = iN
dS:
	iP = *(*int32)(unsafe.Add(a, uint32(cS)+36))
	if iP != 0 {
		goto dT
	}
	iR = cS + 28
	iS = cS + 32
dU:
	iT = 18703460
	iU = *(*int32)(unsafe.Add(a, uint32(iR)))
	if iU == 0 {
		fr = iT
		goto k
	}
	iV = iS
	iW = iU
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(iV)))
	n8 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	if fn != n8 {
		goto D
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	fo = n9
	fp = w
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if fq == iX {
		goto dX
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[14]))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+uint32(_consts[14]))))
	if oa != ob {
		goto D
	}
dY:
	iY = 1
	fo = fo + iY
	fp = fp + iY
	goto dW
dO:
	if iF != bP {
		goto j
	}
	cT = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[15]))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cT+bO))))
	if fl == iJ {
		goto d0
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[14]))))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[14]))))
	if n4 != n5 {
		goto j
	}
d1:
	cT = cT + 1
	goto dZ
dN:
	if fk != 0 {
		goto dP
	}
	goto i
d0:
	if fl != 0 {
		goto d1
	}
	goto i
dQ:
	fn = 0
	goto dS
dT:
	n6 = *(*int32)(unsafe.Add(a, uint32(cS)+24))
	n7 = base.I32_rem_u_s(fn, n6)
	iQ = iP + n7<<3
	iR = iQ
	iS = iQ + 4
	goto dU
k:
	i0 = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	if i0 != 0 {
		fs = i0
		goto dK
	}
	goto j
d2:
	fr = iT
	goto k
D:
	iZ = iW - 1
	if iZ != 0 {
		iV = cU
		iW = iZ
		goto dV
	}
	goto d2
dX:
	if fq != 0 {
		goto dY
	}
	fr = cU
	goto k
bI:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16814372, aa)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		h = c
		i = cV
		j = G
		k = ah
		l = w
		n = ai
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 13
		goto a
	}
	goto bJ
bK:
	m.StepsLeft = b - 1
	og = Fn1603(m, d, 80)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		h = c
		i = cW
		j = G
		k = bQ
		l = w
		n = ac
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 14
		goto a
	}
	J = og
	goto bL
bM:
	if J != 0 {
		i3 = 4
		base.MemoryFill(m, J+i3, int32(0), int32(76))
		ok = 65535
		*(*uint16)(unsafe.Add(a, uint32(J)+32)) = uint16(ok)
		*(*int32)(unsafe.Add(a, uint32(J))) = w
		ol = 200
		*(*uint16)(unsafe.Add(a, uint32(J)+38)) = uint16(ol)
		*(*int32)(unsafe.Add(a, uint32(J)+24)) = 1
		*(*int32)(unsafe.Add(a, uint32(c)+268)) = J
		i4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		om = *(*int32)(unsafe.Add(a, uint32(i4+e<<(uint(i3)%32))+12))
		*(*int32)(unsafe.Add(a, uint32(J)+60)) = om
		on = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
		bR = on
		ar = i4
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	oj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = oj + 1
	ae = c
	av = J
	aw = G
	ax = bQ
	ay = w
	az = ac
	aA = d
	aB = B
	aC = A
	goto c
bO:
	i5 = oo
	goto bP
bQ:
	i6 = 0
	oq = m.G1
	if oq == 2 {
		goto d3
	}
	aI = c
	i8 = i6
d4:
	ox = m.G1
	if ox == 2 {
		goto d5
	}
	i9 = i6
d6:
	oE = m.G1
	if oE == 0 {
		goto d7
	}
	cX = i8
d8:
	oG = m.G1
	if oG == 0 {
		goto d9
	}
	ft = cX
ea:
	oI = m.G1
	jd = 0
	if base.B2i32(oI == jd)|base.B2i32(i9 == jd) != 0 {
		goto eb
	}
	je = ft
ec:
	jf = je
ed:
	oL = m.G1
	if oL == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	oV = m.G1
	if oV == 1 {
		h = c
		i = J
		j = bR
		k = ar
		l = w
		n = ac
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 15
		goto a
	}
	f = jh
	goto bR
d3:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 8
	ou = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(i7)))
	ow = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	aI = ov
	i8 = ow
	goto d4
ef:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = 0
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = aI
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = ft
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 8
	jh = 0
	goto E
d5:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	i9 = oD
	goto d6
d7:
	oF = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cX = oF
	goto d8
d9:
	if cX != 0 {
		jf = cX
		goto ed
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if ja == 0 {
		goto eg
	}
	jc = ja
eh:
	ft = jc
	goto ea
eg:
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+27)))
	jb = oH | 128
	*(*uint16)(unsafe.Add(a, uint32(aI)+27)) = uint16(jb)
	jc = jb
	goto eh
eb:
	m.StepsLeft = b - 1
	oJ = Fn1764(m, aI)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		goto ef
	}
	je = oJ
	goto ec
ee:
	jh = jf
	goto E
bS:
	ji = base.B2i32(f == 0)
	if f == 0 {
		gS = c
		bo = J
		gT = ji
		gU = ar
		gV = f
		gW = ac
		ca = d
		gX = B
		gY = A
		goto B
	}
	cY = ji
	goto bT
bU:
	cZ = 0
	oY = m.G1
	if oY == 2 {
		goto ei
	}
	c0 = c
	fv = 1
	jj = cZ
ej:
	o6 = m.G1
	if o6 == 2 {
		goto ek
	}
	jk = cZ
el:
	pd = m.G1
	if pd == 0 {
		goto em
	}
	as = c0
	c1 = jj
	jo = cZ
	jp = cZ
en:
	pe = m.G1
	if pe == 0 {
		goto eo
	}
ep:
	pf = m.G1
	jq = 0
	if base.B2i32(pf == jq)|base.B2i32(jk == jq) != 0 {
		goto eq
	}
l:
	pi = m.G1
	if pi == 0 {
		goto er
	}
F:
	pv = m.G1
	if pv == 1 {
		h = c
		i = J
		j = cY
		k = ar
		l = f
		n = ac
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 16
		goto a
	}
	goto bV
ei:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 12
	o2 = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(o2)))
	o3 = *(*int32)(unsafe.Add(a, uint32(fu)))
	o4 = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	c0 = o3
	fv = o4
	jj = o5
	goto ej
es:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = 0
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = as
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = c1
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 12
	goto F
ek:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	jk = pc
	goto el
em:
	jl = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	if jl != 0 {
		goto et
	}
	fw = c0
eu:
	jm = *(*int32)(unsafe.Add(a, uint32(fw)+92))
	jn = int32(1) << (uint(e) % 32)
	as = fw
	c1 = jn
	jo = jm
	jp = jm & jn
	goto en
et:
	fw = jl
	goto eu
eo:
	if jp != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(as)+92)) = c1 | jo
	if e != 1 {
		goto l
	}
	goto ep
eq:
	m.StepsLeft = b - 1
	pg = Fn1661(m, as)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		goto es
	}
	goto l
er:
	pj = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = c1 | pj
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(as)+20)))
	pl = pk | fv
	*(*uint8)(unsafe.Add(a, uint32(as)+20)) = uint8(pl)
	goto F
bW:
	bS = J
	goto bX
bY:
	jr = pw
	goto bZ
b0:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(g == 17) != 0 {
		goto ev
	}
	jy = bS
ew:
	jz = jy
	goto b1
ev:
	js = 0
	pz = m.G1
	if pz == 2 {
		goto ex
	}
	aJ = f
	c2 = 174
	fz = js
ey:
	pH = m.G1
	if pH == 2 {
		goto ez
	}
	jt = js
eA:
	pO = m.G1
	pP = m.G1
	if pP != 0 {
		goto eB
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aJ)+108))
	pQ = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	bT = ju
	jv = base.B2i32(ju < pQ)
eC:
	if jv != 0 {
		goto eD
	}
	jw = 1
eE:
	if jw != 0 {
		goto eF
	}
	fB = aJ
eG:
	pV = m.G1
	if pV == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	p6 = m.G1
	if p6 == 1 {
		h = c
		i = bS
		j = cY
		k = ar
		l = f
		n = ac
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 17
		goto a
	}
	jy = fD
	goto ew
ex:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 12
	pD = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(fy)))
	pF = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	aJ = pE
	c2 = pF
	fz = pG
	goto ey
eI:
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = c3
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 4
	p2 = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = aJ
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = bT
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 12
	fD = 0
	goto m
ez:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	jt = pN
	goto eA
eB:
	bT = fz
	jv = fz
	goto eC
eD:
	jw = pO
	goto eE
eF:
	pR = m.G1
	jx = 0
	if base.B2i32(pR == jx)|base.B2i32(jt == jx) != 0 {
		goto eJ
	}
	fA = aJ
eK:
	pU = m.G1
	if pU == 0 {
		goto eL
	}
	fB = fA
	goto eG
eJ:
	c3 = 0
	m.StepsLeft = b - 1
	pS = Fn1777(m, aJ, c2, c3, c3, c3)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		goto eI
	}
	fA = pS
	goto eK
eL:
	fD = fA
	goto m
eH:
	*(*int32)(unsafe.Add(a, uint32(fB)+108)) = bT + 1
	pW = *(*int32)(unsafe.Add(a, uint32(fB)+104))
	c4 = pW + bT*20
	lG = 0
	*(*int64)(unsafe.Add(a, uint32(c4)+1)) = lG
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(c2)
	*(*int64)(unsafe.Add(a, uint32(c4)+9)) = lG
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = 0
	fD = bT
	goto m
b2:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jA = fE + 2
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = jA
	jB = fE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = jB
	jC = fE + 3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jC
	H = jC
	aj = jA
	K = jB
	goto b3
b4:
	jD = 2
	jE = 0
	p9 = m.G1
	if p9 == jD {
		goto eM
	}
	aK = f
	c5 = 100
	c6 = e
	c7 = H
	c8 = jD
	fF = jE
eN:
	qk = m.G1
	if qk == 2 {
		goto eO
	}
	jF = jE
eP:
	qr = m.G1
	qs = m.G1
	if qs != 0 {
		goto eQ
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aK)+108))
	qt = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	bU = jG
	jH = base.B2i32(jG < qt)
eR:
	if jH != 0 {
		goto eS
	}
	jI = 1
eT:
	if jI != 0 {
		goto eU
	}
	fH = aK
eV:
	qy = m.G1
	if qy == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	qJ = m.G1
	if qJ == 1 {
		h = c
		i = H
		j = aj
		k = ar
		l = f
		n = K
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 18
		goto a
	}
	jK = fJ
	goto b5
eM:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 24
	qd = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(bd)))
	qf = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	qi = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	qj = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	aK = qe
	c5 = qf
	c6 = qg
	c7 = qh
	c8 = qi
	fF = qj
	goto eN
eX:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = 0
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aK
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = bU
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 24
	fJ = 0
	goto n
eO:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	jF = qq
	goto eP
eQ:
	bU = fF
	jH = fF
	goto eR
eS:
	jI = qr
	goto eT
eU:
	qu = m.G1
	jJ = 0
	if base.B2i32(qu == jJ)|base.B2i32(jF == jJ) != 0 {
		goto eY
	}
	fG = aK
eZ:
	qx = m.G1
	if qx == 0 {
		goto e0
	}
	fH = fG
	goto eV
eY:
	m.StepsLeft = b - 1
	qv = Fn1777(m, aK, c5, c6, c7, c8)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		goto eX
	}
	fG = qv
	goto eZ
e0:
	fJ = fG
	goto n
eW:
	*(*int32)(unsafe.Add(a, uint32(fH)+108)) = bU + 1
	qz = *(*int32)(unsafe.Add(a, uint32(fH)+104))
	aL = qz + bU*20
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = fI
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = c6
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(fI)
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(aL)+1)) = uint8(fI)
	fJ = bU
	goto n
b6:
	fK = 1
	fL = fK << (uint(e) % 32)
	qL = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = int32(int64(fL) | int64(qL))
	qM = base.B2i32(e == fK)
	if e == fK {
		fM = qM
		goto G
	}
	qN = *(*int32)(unsafe.Add(a, uint32(f)))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+16))
	qP = *(*int32)(unsafe.Add(a, uint32(qO+e<<4)+4))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(qP)+9)))
	qQ = base.B2i32(jL == 0)
	if jL == 0 {
		fM = qQ
		goto G
	}
	qR = *(*int32)(unsafe.Add(a, uint32(f)+160))
	jM = int32(int64(fL) | int64(qR))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = jM
	fM = jM
G:
	fN = fM
	bV = fL
	goto b7
b8:
	jN = 0
	qT = m.G1
	if qT == 2 {
		goto e1
	}
	aM = f
	da = 16
	db = H
	fO = jN
e2:
	q2 = m.G1
	if q2 == 2 {
		goto e3
	}
	jO = jN
e4:
	q9 = m.G1
	ra = m.G1
	if ra != 0 {
		goto e5
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aM)+108))
	rb = *(*int32)(unsafe.Add(a, uint32(aM)+112))
	bW = jP
	jQ = base.B2i32(jP < rb)
e6:
	if jQ != 0 {
		goto e7
	}
	jR = 1
e8:
	if jR != 0 {
		goto e9
	}
	fR = aM
fa:
	rg = m.G1
	if rg == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	rr = m.G1
	if rr == 1 {
		h = c
		i = H
		j = aj
		k = fN
		l = f
		n = K
		o = d
		p = B
		q = bV
		r = e
		s = x
		t = y
		v = z
		u = 19
		goto a
	}
	S = fT
	goto b9
e1:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 16
	qX = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(c9)))
	qZ = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	q1 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	aM = qY
	da = qZ
	db = q0
	fO = q1
	goto e2
fc:
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = fP
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 4
	rn = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aM
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = bW
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 16
	fT = 0
	goto o
e3:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 4
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	jO = q8
	goto e4
e5:
	bW = fO
	jQ = fO
	goto e6
e7:
	jR = q9
	goto e8
e9:
	rc = m.G1
	jS = 0
	if base.B2i32(rc == jS)|base.B2i32(jO == jS) != 0 {
		goto fd
	}
	fQ = aM
fe:
	rf = m.G1
	if rf == 0 {
		goto ff
	}
	fR = fQ
	goto fa
fd:
	fP = 0
	m.StepsLeft = b - 1
	rd = Fn1777(m, aM, da, db, fP, fP)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		goto fc
	}
	fQ = rd
	goto fe
ff:
	fT = fQ
	goto o
fb:
	*(*int32)(unsafe.Add(a, uint32(fR)+108)) = bW + 1
	rh = *(*int32)(unsafe.Add(a, uint32(fR)+104))
	bf = rh + bW*20
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = fS
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = db
	*(*uint16)(unsafe.Add(a, uint32(bf)+2)) = uint16(fS)
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(bf)+1)) = uint8(fS)
	fT = bW
	goto o
ca:
	zz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if zz&2 == 0 {
		goto fg
	}
	jT = 1
fh:
	dd = jT
	goto cb
fg:
	jT = 4
	goto fh
cc:
	jU = 2
	jV = 0
	ru = m.G1
	if ru == jU {
		goto fi
	}
	aN = f
	de = 101
	df = e
	dg = jU
	dh = dd
	fU = jV
fj:
	rF = m.G1
	if rF == 2 {
		goto fk
	}
	jW = jV
fl:
	rM = m.G1
	rN = m.G1
	if rN != 0 {
		goto fm
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aN)+108))
	rO = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	bX = jX
	jY = base.B2i32(jX < rO)
fn:
	if jY != 0 {
		goto fo
	}
	jZ = 1
fp:
	if jZ != 0 {
		goto fq
	}
	fW = aN
fr:
	rT = m.G1
	if rT == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	r4 = m.G1
	if r4 == 1 {
		h = c
		i = H
		j = aj
		k = dd
		l = f
		n = K
		o = d
		p = S
		q = bV
		r = e
		s = x
		t = y
		v = z
		u = 20
		goto a
	}
	j1 = fY
	goto cd
fi:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 24
	ry = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(ry)))
	rz = *(*int32)(unsafe.Add(a, uint32(bg)))
	rA = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	rC = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	rD = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	rE = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	aN = rz
	de = rA
	df = rB
	dg = rC
	dh = rD
	fU = rE
	goto fj
ft:
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = 0
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 4
	r0 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aN
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = bX
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 24
	fY = 0
	goto p
fk:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	jW = rL
	goto fl
fm:
	bX = fU
	jY = fU
	goto fn
fo:
	jZ = rM
	goto fp
fq:
	rP = m.G1
	j0 = 0
	if base.B2i32(rP == j0)|base.B2i32(jW == j0) != 0 {
		goto fu
	}
	fV = aN
fv:
	rS = m.G1
	if rS == 0 {
		goto fw
	}
	fW = fV
	goto fr
fu:
	m.StepsLeft = b - 1
	rQ = Fn1777(m, aN, de, df, dg, dh)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		goto ft
	}
	fV = rQ
	goto fv
fw:
	fY = fV
	goto p
fs:
	*(*int32)(unsafe.Add(a, uint32(fW)+108)) = bX + 1
	rU = *(*int32)(unsafe.Add(a, uint32(fW)+104))
	aO = rU + bX*20
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = fX
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = df
	*(*uint16)(unsafe.Add(a, uint32(aO)+2)) = uint16(fX)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(aO)+1)) = uint8(fX)
	fY = bX
	goto p
ce:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	di = r6
	goto cf
cg:
	j2 = 0
	r8 = m.G1
	if r8 == 2 {
		goto fx
	}
	aP = f
	dj = 101
	dk = e
	dl = 5
	dm = di
	fZ = j2
fy:
	sj = m.G1
	if sj == 2 {
		goto fz
	}
	j3 = j2
fA:
	sq = m.G1
	sr = m.G1
	if sr != 0 {
		goto fB
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	ss = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	bY = j4
	j5 = base.B2i32(j4 < ss)
fC:
	if j5 != 0 {
		goto fD
	}
	j6 = 1
fE:
	if j6 != 0 {
		goto fF
	}
	f1 = aP
fG:
	sx = m.G1
	if sx == 0 {
		goto fH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	sI = m.G1
	if sI == 1 {
		h = c
		i = H
		j = aj
		k = di
		l = f
		n = K
		o = d
		p = S
		q = bV
		r = e
		s = x
		t = y
		v = z
		u = 21
		goto a
	}
	ad = f3
	goto ch
fx:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 24
	sc = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(sc)))
	sd = *(*int32)(unsafe.Add(a, uint32(bi)))
	se = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	sf = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	sg = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	sh = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	si = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	aP = sd
	dj = se
	dk = sf
	dl = sg
	dm = sh
	fZ = si
	goto fy
fI:
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = 0
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 4
	sE = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aP
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = bY
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 24
	f3 = 0
	goto q
fz:
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm - 4
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	j3 = sp
	goto fA
fB:
	bY = fZ
	j5 = fZ
	goto fC
fD:
	j6 = sq
	goto fE
fF:
	st = m.G1
	j7 = 0
	if base.B2i32(st == j7)|base.B2i32(j3 == j7) != 0 {
		goto fJ
	}
	f0 = aP
fK:
	sw = m.G1
	if sw == 0 {
		goto fL
	}
	f1 = f0
	goto fG
fJ:
	m.StepsLeft = b - 1
	su = Fn1777(m, aP, dj, dk, dl, dm)
	a = m.M
	b = m.StepsLeft
	sv = m.G1
	if sv == 1 {
		goto fI
	}
	f0 = su
	goto fK
fL:
	f3 = f0
	goto q
fH:
	*(*int32)(unsafe.Add(a, uint32(f1)+108)) = bY + 1
	sy = *(*int32)(unsafe.Add(a, uint32(f1)+104))
	aQ = sy + bY*20
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dk
	*(*uint16)(unsafe.Add(a, uint32(aQ)+2)) = uint16(f2)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(aQ)+1)) = uint8(f2)
	f3 = bY
	goto q
ci:
	ak = d
	al = bV
	j9 = ad
	goto cl
cj:
	sN = *(*int32)(unsafe.Add(a, uint32(f)+104))
	f4 = sN + S*20
	goto ck
cm:
	ka = sJ
	goto cn
co:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(g == 22) != 0 {
		goto fM
	}
	ga = aj
fN:
	tp = m.G1
	if tp == 0 {
		aV = ga
		goto cu
	}
	dr = ga
	goto cp
fM:
	f5 = 0
	sP = m.G1
	if sP == 2 {
		goto fO
	}
	aR = f
	dn = 72
	do = f5
	dp = aj
	f6 = f5
fP:
	sZ = m.G1
	if sZ == 2 {
		goto fQ
	}
	kb = f5
fR:
	s6 = m.G1
	s7 = m.G1
	if s7 != 0 {
		goto fS
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aR)+108))
	s8 = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	b0 = kc
	kd = base.B2i32(kc < s8)
fT:
	if kd != 0 {
		goto fU
	}
	ke = 1
fV:
	if ke != 0 {
		goto fW
	}
	f8 = aR
fX:
	td = m.G1
	if td == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	to = m.G1
	if to == 1 {
		h = c
		i = H
		j = aj
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 22
		goto a
	}
	ga = f9
	goto fN
fO:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 20
	sT = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	sV = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	sX = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	sY = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	aR = sU
	dn = sV
	do = sW
	dp = sX
	f6 = sY
	goto fP
fZ:
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = kg
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 4
	tk = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aR
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = b0
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 20
	f9 = 0
	goto r
fQ:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 4
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	kb = s5
	goto fR
fS:
	b0 = f6
	kd = f6
	goto fT
fU:
	ke = s6
	goto fV
fW:
	s9 = m.G1
	kf = 0
	if base.B2i32(s9 == kf)|base.B2i32(kb == kf) != 0 {
		goto f0
	}
	f7 = aR
f1:
	tc = m.G1
	if tc == 0 {
		goto f2
	}
	f8 = f7
	goto fX
f0:
	kg = 0
	m.StepsLeft = b - 1
	ta = Fn1777(m, aR, dn, do, dp, kg)
	a = m.M
	b = m.StepsLeft
	tb = m.G1
	if tb == 1 {
		goto fZ
	}
	f7 = ta
	goto f1
f2:
	f9 = f7
	goto r
fY:
	*(*int32)(unsafe.Add(a, uint32(f8)+108)) = b0 + 1
	te = *(*int32)(unsafe.Add(a, uint32(f8)+104))
	aS = te + b0*20
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = do
	*(*uint16)(unsafe.Add(a, uint32(aS)+2)) = uint16(dq)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(dq)
	f9 = b0
	goto r
cq:
	kh = 0
	tr = m.G1
	if tr == 2 {
		goto f3
	}
	aT = f
	ds = 151
	dt = e
	du = dr
	dv = 1
	gb = kh
f4:
	tC = m.G1
	if tC == 2 {
		goto f5
	}
	ki = kh
f6:
	tJ = m.G1
	tK = m.G1
	if tK != 0 {
		goto f7
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aT)+108))
	tL = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	b2 = kj
	kk = base.B2i32(kj < tL)
f8:
	if kk != 0 {
		goto f9
	}
	kl = 1
ga:
	if kl != 0 {
		goto gb
	}
	gd = aT
gc:
	tQ = m.G1
	if tQ == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t1 = m.G1
	if t1 == 1 {
		h = c
		i = H
		j = dr
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 23
		goto a
	}
	gg = gf
	goto cr
f3:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 24
	tv = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(tv)))
	tw = *(*int32)(unsafe.Add(a, uint32(bk)))
	tx = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	tA = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	tB = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	aT = tw
	ds = tx
	dt = ty
	du = tz
	dv = tA
	gb = tB
	goto f4
ge:
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = 0
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 4
	tX = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aT
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = b2
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 24
	gf = 0
	goto s
f5:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 4
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	ki = tI
	goto f6
f7:
	b2 = gb
	kk = gb
	goto f8
f9:
	kl = tJ
	goto ga
gb:
	tM = m.G1
	km = 0
	if base.B2i32(tM == km)|base.B2i32(ki == km) != 0 {
		goto gf
	}
	gc = aT
gg:
	tP = m.G1
	if tP == 0 {
		goto gh
	}
	gd = gc
	goto gc
gf:
	m.StepsLeft = b - 1
	tN = Fn1777(m, aT, ds, dt, du, dv)
	a = m.M
	b = m.StepsLeft
	tO = m.G1
	if tO == 1 {
		goto ge
	}
	gc = tN
	goto gg
gh:
	gf = gc
	goto s
gd:
	*(*int32)(unsafe.Add(a, uint32(gd)+108)) = b2 + 1
	tR = *(*int32)(unsafe.Add(a, uint32(gd)+104))
	aU = tR + b2*20
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = ge
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dt
	*(*uint16)(unsafe.Add(a, uint32(aU)+2)) = uint16(ge)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(aU)+1)) = uint8(ge)
	gf = b2
	goto s
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = gg
	goto ct
cv:
	t4 = m.G1
	if t4 == 2 {
		goto gi
	}
	kn = L
	Y = c
	at = e
	gh = L
	dw = L
gj:
	ue = m.G1
	if ue == 2 {
		goto gk
	}
	dx = L
gl:
	ul = m.G1
	if ul == 0 {
		goto gm
	}
	dy = kn
gn:
	un = m.G1
	if un == 0 {
		goto gp
	}
	gi = dy
gq:
	up = m.G1
	kr = 0
	if base.B2i32(up == kr)|base.B2i32(dx == kr) != 0 {
		goto gr
	}
	ks = gi
gs:
	au = ks
gt:
	us = m.G1
	if us != 0 {
		goto gu
	}
	dz = base.B2i32(at == 1)
gv:
	ut = m.G1
	if ut == 0 {
		goto gw
	}
	gk = dz
	gl = dw
gx:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(dx == 1) != 0 {
		goto gy
	}
gz:
	gm = gk
	dB = gl
H:
	uz = m.G1
	uA = m.G1
	if uA != 0 {
		goto gA
	}
	kv = *(*int32)(unsafe.Add(a, uint32(au)+108))
	uB = *(*int32)(unsafe.Add(a, uint32(au)+112))
	dC = kv
	kw = base.B2i32(kv < uB)
gB:
	if kw != 0 {
		goto gC
	}
	kx = 1
gD:
	if kx != 0 {
		goto gE
	}
	kH = at
gF:
	vl = m.G1
	if vl == 0 {
		goto gG
	}
I:
	vn = m.G1
	if vn == 0 {
		goto gH
	}
J:
	vy = m.G1
	if vy == 1 {
		h = c
		i = H
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 24
		goto a
	}
	goto cw
gi:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 20
	t8 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(t8)))
	t9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ua = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ub = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	uc = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	ud = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	kn = ua
	Y = t9
	at = ud
	gh = ub
	dw = uc
	goto gj
t:
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = gv
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt + 4
	vu = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = Y
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = gu
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 20
	goto J
gk:
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh - 4
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	dx = uk
	goto gl
gm:
	um = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dy = um
	goto gn
gp:
	if dy != 0 {
		au = dy
		goto gt
	}
	ko = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	if ko == 0 {
		goto gI
	}
	kq = ko
gJ:
	gi = kq
	goto gq
gI:
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+27)))
	kp = uo | 128
	*(*uint16)(unsafe.Add(a, uint32(Y)+27)) = uint16(kp)
	kq = kp
	goto gJ
gr:
	m.StepsLeft = b - 1
	uq = Fn1764(m, Y)
	a = m.M
	b = m.StepsLeft
	ur = m.G1
	if ur == 1 {
		gs = gi
		gt = gh
		gu = dw
		gv = 0
		goto t
	}
	ks = uq
	goto gs
gu:
	dz = gh
	goto gv
gw:
	if dz != 0 {
		gm = dz
		dB = dw
		goto H
	}
	gj = at << 4
	uu = *(*int32)(unsafe.Add(a, uint32(Y)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+16))
	uw = *(*int32)(unsafe.Add(a, uint32(gj+uv)+4))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(uw)+9)))
	ku = base.B2i32(kt == 0)
	if kt == 0 {
		gm = ku
		dB = gj
		goto H
	}
	gk = ku
	gl = gj
	goto gx
gy:
	dA = 1
	m.StepsLeft = b - 1
	Fn2377(m, Y, at, dA, dA, 16825689)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == dA {
		gs = au
		gt = gk
		gu = gl
		gv = dA
		goto t
	}
	goto gz
gA:
	dC = gm
	kw = dB
	goto gB
gC:
	kx = uz
	goto gD
gE:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(dx == 2) != 0 {
		goto gK
	}
	kG = at
gL:
	vk = m.G1
	if vk == 0 {
		goto I
	}
	kH = kG
	goto gF
gK:
	dD = 0
	uD = m.G1
	if uD == 2 {
		goto gM
	}
	am = au
	dE = 114
	dF = dD
	dG = 1
	dH = at
	gn = 5
	ky = dD
gN:
	uP = m.G1
	if uP == 2 {
		goto gO
	}
	kz = dD
gP:
	uW = m.G1
	uX = m.G1
	if uX != 0 {
		goto gQ
	}
	kA = *(*int32)(unsafe.Add(a, uint32(am)+108))
	uY = *(*int32)(unsafe.Add(a, uint32(am)+112))
	dI = kA
	kB = base.B2i32(kA < uY)
gR:
	if kB != 0 {
		goto gS
	}
	kC = 1
gT:
	if kC != 0 {
		goto gU
	}
	dJ = dI
gV:
	u3 = m.G1
	if u3 == 0 {
		goto gW
	}
gX:
	gr = dJ
gY:
	u5 = m.G1
	if u5 == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vj = m.G1
	if vj == 1 {
		gs = au
		gt = dC
		gu = dB
		gv = 2
		goto t
	}
	kG = kF
	goto gL
gM:
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG - 28
	uH = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(uH)))
	uI = *(*int32)(unsafe.Add(a, uint32(aW)))
	uJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	uL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	uM = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	uN = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	uO = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	am = uI
	dE = uJ
	dF = uK
	dG = uL
	dH = uM
	gn = uN
	ky = uO
	goto gN
g0:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = 0
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + 4
	vf = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = am
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = dH
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = gn
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = dI
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 28
	kF = 0
	goto K
gO:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 4
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	kz = uV
	goto gP
gQ:
	dI = ky
	kB = dD
	goto gR
gS:
	kC = uW
	goto gT
gU:
	uZ = m.G1
	kD = 0
	if base.B2i32(uZ == kD)|base.B2i32(kz == kD) != 0 {
		goto g1
	}
	gp = dI
g2:
	u2 = m.G1
	if u2 == 0 {
		gr = gp
		goto gY
	}
	dJ = gp
	goto gV
g1:
	m.StepsLeft = b - 1
	u0 = Fn1777(m, am, dE, dF, dG, dH)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		goto g0
	}
	gp = u0
	goto g2
gW:
	*(*int32)(unsafe.Add(a, uint32(am)+108)) = dJ + 1
	u4 = *(*int32)(unsafe.Add(a, uint32(am)+104))
	aX = u4 + dJ*20
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = gq
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dF
	*(*uint16)(unsafe.Add(a, uint32(aX)+2)) = uint16(gq)
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(aX)+1)) = uint8(gq)
	goto gX
gZ:
	u6 = *(*int32)(unsafe.Add(a, uint32(am)))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(u6)+83)))
	if u7 == 0 {
		goto g3
	}
g4:
	kF = gr
	goto K
g3:
	u8 = *(*int32)(unsafe.Add(a, uint32(am)+104))
	kE = u8 + gr*20
	*(*int32)(unsafe.Add(a, uint32(kE)+16)) = gn
	u9 = 253
	*(*uint8)(unsafe.Add(a, uint32(kE)+1)) = uint8(u9)
	goto g4
gG:
	kI = 1
	*(*int32)(unsafe.Add(a, uint32(au)+108)) = dC + kI
	vm = *(*int32)(unsafe.Add(a, uint32(au)+104))
	dK = vm + dC*20
	*(*int32)(unsafe.Add(a, uint32(dK)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = kH
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = kI
	*(*int64)(unsafe.Add(a, uint32(dK))) = 64882
	goto I
gH:
	vo = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	if vo == 0 {
		goto g5
	}
g6:
	goto J
g5:
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = 1
	goto g6
cx:
	gw = 0
	vA = m.G1
	if vA == 2 {
		goto g7
	}
	aZ = f
	dL = 128
	dM = gw
	dN = K
	gx = gw
g8:
	vK = m.G1
	if vK == 2 {
		goto g9
	}
	kJ = gw
ha:
	vR = m.G1
	vS = m.G1
	if vS != 0 {
		goto hb
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aZ)+108))
	vT = *(*int32)(unsafe.Add(a, uint32(aZ)+112))
	b6 = kK
	kL = base.B2i32(kK < vT)
hc:
	if kL != 0 {
		goto hd
	}
	kM = 1
he:
	if kM != 0 {
		goto hf
	}
	gz = aZ
hg:
	vY = m.G1
	if vY == 0 {
		goto hh
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v9 = m.G1
	if v9 == 1 {
		h = c
		i = H
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 25
		goto a
	}
	gB = gA
	goto cy
g7:
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD - 20
	vE = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(vE)))
	vF = *(*int32)(unsafe.Add(a, uint32(b5)))
	vG = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	vI = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	vJ = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	aZ = vF
	dL = vG
	dM = vH
	dN = vI
	gx = vJ
	goto g8
hi:
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = kO
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + 4
	v5 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = b6
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 + 20
	gA = 0
	goto u
g9:
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN - 4
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	kJ = vQ
	goto ha
hb:
	b6 = gx
	kL = gx
	goto hc
hd:
	kM = vR
	goto he
hf:
	vU = m.G1
	kN = 0
	if base.B2i32(vU == kN)|base.B2i32(kJ == kN) != 0 {
		goto hj
	}
	gy = aZ
hk:
	vX = m.G1
	if vX == 0 {
		goto hl
	}
	gz = gy
	goto hg
hj:
	kO = 0
	m.StepsLeft = b - 1
	vV = Fn1777(m, aZ, dL, dM, dN, kO)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		goto hi
	}
	gy = vV
	goto hk
hl:
	gA = gy
	goto u
hh:
	*(*int32)(unsafe.Add(a, uint32(gz)+108)) = b6 + 1
	vZ = *(*int32)(unsafe.Add(a, uint32(gz)+104))
	a0 = vZ + b6*20
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = dO
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dM
	*(*uint16)(unsafe.Add(a, uint32(a0)+2)) = uint16(dO)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dL)
	*(*uint8)(unsafe.Add(a, uint32(a0)+1)) = uint8(dO)
	gA = b6
	goto u
cz:
	m.StepsLeft = b - 1
	wb = Fn2208(m, f, 78, 6, H, 0, 17943432, -1)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		h = gB
		i = H
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 26
		goto a
	}
	gC = wb
	goto cA
cB:
	gD = 0
	we = m.G1
	if we == 2 {
		goto hm
	}
	a1 = f
	dP = 129
	dQ = gD
	dR = H
	dS = K
	gE = gD
hn:
	wp = m.G1
	if wp == 2 {
		goto ho
	}
	kP = gD
hp:
	ww = m.G1
	wx = m.G1
	if wx != 0 {
		goto hq
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(a1)+108))
	wy = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	b8 = kQ
	kR = base.B2i32(kQ < wy)
hr:
	if kR != 0 {
		goto hs
	}
	kS = 1
ht:
	if kS != 0 {
		goto hu
	}
	gG = a1
hv:
	wD = m.G1
	if wD == 0 {
		goto hw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	wO = m.G1
	if wO == 1 {
		h = gC
		i = H
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 27
		goto a
	}
	kU = gI
	goto cC
hm:
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh - 24
	wi = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(wi)))
	wj = *(*int32)(unsafe.Add(a, uint32(bm)))
	wk = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	wn = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	wo = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	a1 = wj
	dP = wk
	dQ = wl
	dR = wm
	dS = wn
	gE = wo
	goto hn
hx:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = 0
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = a1
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = dS
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = b8
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 24
	gI = 0
	goto v
ho:
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws - 4
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	kP = wv
	goto hp
hq:
	b8 = gE
	kR = gE
	goto hr
hs:
	kS = ww
	goto ht
hu:
	wz = m.G1
	kT = 0
	if base.B2i32(wz == kT)|base.B2i32(kP == kT) != 0 {
		goto hy
	}
	gF = a1
hz:
	wC = m.G1
	if wC == 0 {
		goto hA
	}
	gG = gF
	goto hv
hy:
	m.StepsLeft = b - 1
	wA = Fn1777(m, a1, dP, dQ, dR, dS)
	a = m.M
	b = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		goto hx
	}
	gF = wA
	goto hz
hA:
	gI = gF
	goto v
hw:
	*(*int32)(unsafe.Add(a, uint32(gG)+108)) = b8 + 1
	wE = *(*int32)(unsafe.Add(a, uint32(gG)+104))
	a2 = wE + b8*20
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = gH
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dQ
	*(*uint16)(unsafe.Add(a, uint32(a2)+2)) = uint16(gH)
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(a2)+1)) = uint8(gH)
	gI = b8
	goto v
cD:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	kV = 0
	kW = base.B2i32(gJ <= kV)
	if kW == kV {
		goto hB
	}
	kZ = gJ
	k0 = kW
hC:
	gK = kZ
	gL = k0
	goto cE
hB:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+104))
	kY = kX + gJ*20 - 18
	wQ = 8
	*(*uint16)(unsafe.Add(a, uint32(kY))) = uint16(wQ)
	kZ = kY
	k0 = kX
	goto hC
cF:
	k1 = 0
	wS = m.G1
	if wS == 2 {
		goto hD
	}
	a3 = f
	dT = 123
	gN = k1
hE:
	w0 = m.G1
	if w0 == 2 {
		goto hF
	}
	k2 = k1
hG:
	w7 = m.G1
	w8 = m.G1
	if w8 != 0 {
		goto hH
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(a3)+108))
	w9 = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	b9 = k3
	k4 = base.B2i32(k3 < w9)
hI:
	if k4 != 0 {
		goto hJ
	}
	k5 = 1
hK:
	if k5 != 0 {
		goto hL
	}
	gP = a3
hM:
	xe = m.G1
	if xe == 0 {
		goto hN
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	xp = m.G1
	if xp == 1 {
		h = gK
		i = gL
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 28
		goto a
	}
	k7 = gR
	goto cG
hD:
	wT = m.G2
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = wV - 12
	wW = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(wW)))
	wX = *(*int32)(unsafe.Add(a, uint32(gM)))
	wY = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	a3 = wX
	dT = wY
	gN = wZ
	goto hE
hO:
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = dU
	xi = m.G2
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = xk + 4
	xl = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = a3
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = b9
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo + 12
	gR = 0
	goto w
hF:
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 - 4
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	k2 = w6
	goto hG
hH:
	b9 = gN
	k4 = gN
	goto hI
hJ:
	k5 = w7
	goto hK
hL:
	xa = m.G1
	k6 = 0
	if base.B2i32(xa == k6)|base.B2i32(k2 == k6) != 0 {
		goto hP
	}
	gO = a3
hQ:
	xd = m.G1
	if xd == 0 {
		goto hR
	}
	gP = gO
	goto hM
hP:
	dU = 0
	m.StepsLeft = b - 1
	xb = Fn1777(m, a3, dT, dU, dU, dU)
	a = m.M
	b = m.StepsLeft
	xc = m.G1
	if xc == 1 {
		goto hO
	}
	gO = xb
	goto hQ
hR:
	gR = gO
	goto w
hN:
	*(*int32)(unsafe.Add(a, uint32(gP)+108)) = b9 + 1
	xf = *(*int32)(unsafe.Add(a, uint32(gP)+104))
	dV = xf + b9*20
	lH = 0
	*(*int64)(unsafe.Add(a, uint32(dV)+1)) = lH
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(dT)
	*(*int64)(unsafe.Add(a, uint32(dV)+9)) = lH
	*(*int32)(unsafe.Add(a, uint32(dV)+16)) = 0
	gR = b9
	goto w
cH:
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+202)))
	if xs&6 == 0 {
		goto b
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	*(*int32)(unsafe.Add(a, uint32(bo)+28)) = k8 | 131072
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+202)))
	if xt&4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+28)) = k8 | 131073
	goto b
cJ:
	xv = m.G1
	if xv == 2 {
		goto hS
	}
	d4 = bp
hT:
	xC = m.G1
	if xC == 2 {
		goto hU
	}
	k9 = 0
hV:
	xJ = m.G1
	if xJ == 0 {
		goto hW
	}
	gZ = d4
hX:
	xK = m.G1
	ld = 0
	if base.B2i32(xK == ld)|base.B2i32(k9 == ld) != 0 {
		goto hY
	}
d:
	xX = m.G1
	if xX == 1 {
		h = bp
		i = dW
		j = dX
		k = dY
		l = dZ
		n = d0
		o = d1
		p = d2
		q = d3
		r = e
		s = x
		t = y
		v = z
		u = 29
		goto a
	}
	goto cK
hS:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 4
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	d4 = xB
	goto hT
hZ:
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = 0
	xP = m.G2
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	le = 4
	*(*int32)(unsafe.Add(a, uint32(xP))) = xR + le
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = gZ
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW + le
	goto d
hU:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 4
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	k9 = xI
	goto hV
hW:
	la = *(*int32)(unsafe.Add(a, uint32(d4)+112))
	if la != 0 {
		goto h0
	}
	d5 = d4
h1:
	lb = *(*int32)(unsafe.Add(a, uint32(d5)+92))
	lc = int32(1) << (uint(e) % 32)
	if lb&lc != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d5)+92)) = int32(int64(lb) | int64(lc))
	if e != 1 {
		goto d
	}
	gZ = d5
	goto hX
h0:
	d5 = la
	goto h1
hY:
	m.StepsLeft = b - 1
	xL = Fn1661(m, gZ)
	a = m.M
	b = m.StepsLeft
	xM = m.G1
	if xM == 1 {
		goto hZ
	}
	goto d
cL:
	d6 = 0
	xZ = m.G1
	if xZ == 2 {
		goto h2
	}
	Z = bp
	lf = d6
	lg = d6
	g0 = d6
h3:
	x8 = m.G1
	if x8 == 2 {
		goto h4
	}
	g1 = d6
h5:
	yf = m.G1
	if yf == 0 {
		goto h6
	}
	d8 = lf
	d9 = lg
h7:
	yi = m.G1
	if yi == 0 {
		goto h8
	}
	g2 = d8
h9:
	yk = m.G1
	ll = 0
	if base.B2i32(yk == ll)|base.B2i32(g1 == ll) != 0 {
		goto ia
	}
	ea = g2
ib:
	yn = m.G1
	if yn == 0 {
		goto ic
	}
	lm = Z
id:
	ln = lm
	T = ea
ie:
	yp = m.G1
	yq = m.G1
	if yq != 0 {
		goto ig
	}
	lo = *(*int32)(unsafe.Add(a, uint32(T)+108))
	yr = *(*int32)(unsafe.Add(a, uint32(T)+112))
	eb = lo
	lp = base.B2i32(lo < yr)
ih:
	if lp != 0 {
		goto ii
	}
	lq = 1
ij:
	if lq != 0 {
		goto ik
	}
	g3 = eb
il:
	yw = m.G1
	if yw == 0 {
		goto im
	}
L:
	yy = m.G1
	if yy == 0 {
		goto in
	}
e:
	yO = m.G1
	if yO == 1 {
		h = bp
		i = dW
		j = dX
		k = dY
		l = dZ
		n = d0
		o = d1
		p = d2
		q = d3
		r = e
		s = x
		t = y
		v = z
		u = 30
		goto a
	}
	goto cM
h2:
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 - 16
	x3 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x4 = *(*int32)(unsafe.Add(a, uint32(d7)))
	x5 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	x6 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	x7 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	Z = x4
	lf = x7
	lg = x5
	g0 = x6
	goto h3
M:
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = lv
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ + 4
	yK = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = lt
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = lu
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = g0
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 16
	goto e
h4:
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb - 4
	yc = m.G2
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	g1 = ye
	goto h5
h6:
	yg = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	lh = yg + 1
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = lh
	yh = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d8 = yh
	d9 = lh
	goto h7
h8:
	if d8 != 0 {
		ln = Z
		T = d8
		goto ie
	}
	li = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	if li == 0 {
		goto io
	}
	lk = li
ip:
	g2 = lk
	goto h9
io:
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+27)))
	lj = yj | 128
	*(*uint16)(unsafe.Add(a, uint32(Z)+27)) = uint16(lj)
	lk = lj
	goto ip
ia:
	m.StepsLeft = b - 1
	yl = Fn1764(m, Z)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == 1 {
		lt = Z
		lu = g2
		lv = 0
		goto M
	}
	ea = yl
	goto ib
ic:
	yo = base.B2i32(ea == 0)
	if ea == 0 {
		goto e
	}
	lm = yo
	goto id
ig:
	eb = ln
	lp = g0
	goto ih
ii:
	lq = yp
	goto ij
ik:
	ys = m.G1
	if base.B2i32(ys == 0)|base.B2i32(g1 == 1) != 0 {
		goto iq
	}
	ls = eb
ir:
	yv = m.G1
	if yv == 0 {
		goto L
	}
	g3 = ls
	goto il
iq:
	m.StepsLeft = b - 1
	yt = Fn1777(m, T, 4, 0, d9, -1)
	a = m.M
	b = m.StepsLeft
	lr = 1
	yu = m.G1
	if yu == lr {
		lt = eb
		lu = T
		lv = lr
		goto M
	}
	ls = yt
	goto ir
im:
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = g3 + 1
	yx = *(*int32)(unsafe.Add(a, uint32(T)+104))
	ec = yx + g3*20
	*(*int32)(unsafe.Add(a, uint32(ec)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(ec))) = 4
	goto L
in:
	yz = *(*int32)(unsafe.Add(a, uint32(T)+156))
	*(*int32)(unsafe.Add(a, uint32(T)+156)) = yz | 1
	yA = *(*int32)(unsafe.Add(a, uint32(T)))
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+16))
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+4))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(yC)+9)))
	if yD == 0 {
		goto e
	}
	yE = *(*int32)(unsafe.Add(a, uint32(T)+160))
	*(*int32)(unsafe.Add(a, uint32(T)+160)) = yE | 1
	goto e
cN:
	yQ = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+27)))
	yR = yQ | 256
	*(*uint16)(unsafe.Add(a, uint32(ae)+27)) = uint16(yR)
	ly = ae
	em = av
	en = aw
	eo = ax
	U = ay
	ep = az
	P = aA
	eq = aB
	er = aC
	es = e
	et = x
	eu = y
	eK = z
	goto cQ
cO:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cc
	yT = *(*int32)(unsafe.Add(a, uint32(aD)+40))
	*(*int32)(unsafe.Add(a, uint32(aD)+40)) = yT + 1
	yU = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+27)))
	yV = yU | 256
	*(*uint16)(unsafe.Add(a, uint32(aD)+27)) = uint16(yV)
	if cb == 0 {
		goto b
	}
	lw = base.B2i32(bq == 0)
	if bq == 0 {
		g5 = lw
		ev = ee
		ew = ef
		ex = eg
		br = cb
		ey = eh
		ez = bq
		eA = ei
		eB = ej
		eC = ek
		eD = cc
		eE = el
		eL = eJ
		goto C
	}
	lx = lw
	goto cP
cR:
	yX = *(*int32)(unsafe.Add(a, uint32(P)+380))
	if uint32(yX) <= uint32(U) {
		goto is
	}
	yY = *(*int32)(unsafe.Add(a, uint32(P)+372))
	if uint32(yY) <= uint32(U) {
		goto it
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(P)+376))
	if !(uint32(U) < uint32(y0)) {
		y1 = *(*int32)(unsafe.Add(a, uint32(P)+360))
		*(*int32)(unsafe.Add(a, uint32(U))) = y1
		*(*int32)(unsafe.Add(a, uint32(P)+360)) = U
		goto b
	}
is:
	lz = *(*int32)(unsafe.Add(a, uint32(P)+552))
	lA = base.B2i32(lz == 0)
	if lz == 0 {
		g5 = lA
		ev = em
		ew = en
		ex = eo
		br = U
		ey = ep
		ez = P
		eA = eq
		eB = er
		eC = es
		eD = et
		eE = eu
		eL = eK
		goto C
	}
	g4 = lA
	goto cS
it:
	yZ = *(*int32)(unsafe.Add(a, uint32(P)+368))
	*(*int32)(unsafe.Add(a, uint32(U))) = yZ
	*(*int32)(unsafe.Add(a, uint32(P)+368)) = U
	goto b
cT:
	m.StepsLeft = b - 1
	Fn1582(m, P, U)
	a = m.M
	b = m.StepsLeft
	y3 = m.G1
	if y3 == 1 {
		h = g4
		i = em
		j = en
		k = eo
		l = U
		n = ep
		o = P
		p = eq
		q = er
		r = es
		s = et
		t = eu
		v = eK
		u = 31
		goto a
	}
	goto cU
cV:
	y6 = *(*int32)(unsafe.Add(a, _consts[16]))
	eF = base.B2i32(y6 == 0)
	goto cW
cX:
	if eF != 0 {
		lD = eF
		goto c3
	}
	y8 = *(*int32)(unsafe.Add(a, _consts[17]))
	eG = y8
	goto cY
cZ:
	m.StepsLeft = b - 1
	za = m.T0[eG].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	b = m.StepsLeft
	zb = m.G1
	if zb == 1 {
		h = eG
		i = ev
		j = ew
		k = ex
		l = br
		n = ey
		o = ez
		p = eA
		q = eB
		r = eC
		s = eD
		t = eE
		v = eL
		u = 32
		goto a
	}
	g6 = za
	goto c0
c1:
	zd = 18703064
	ze = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = ze - g6
	zf = 18703100
	zg = *(*int32)(unsafe.Add(a, _consts[19]))
	lB = zg - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = lB
	lC = lB
	goto c2
c4:
	zi = *(*int32)(unsafe.Add(a, _consts[20]))
	g7 = zi
	goto c5
c6:
	m.StepsLeft = b - 1
	m.T0[g7].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == 1 {
		h = g7
		i = ev
		j = ew
		k = ex
		l = br
		n = ey
		o = ez
		p = eA
		q = eB
		r = eC
		s = eD
		t = eE
		v = eL
		u = 33
		goto a
	}
	goto b
c7:
	m.G0 = aa + 48
	goto c8
}
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, h2, h3, h4, h5, h6, i, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, d, u, v int32
	var bw, a9, dj, eZ, bJ, bK, bL, e0, bx, ba, au, e1, an, dk, o, aq int32
	var ar, p, q, iu, iv, iw, ix, iy, iz, iA, A, iB, e2, e3, iC, dl int32
	var bM, ap, iD, e4, iE, e5, e6, dm, iF, e7, iG, iH, e8, e9, c, iI int32
	var fa, iJ, cg, iK, dn, bb, iL, aN, aO, fb, aK, do, iM, fc, bc, by int32
	var iN, iO, fd, bd, iP, bN, iQ, be, ch, fe, dp, ff, iR, bz, bA, bf int32
	var dq, iS, bg, bh, bi, bj, bk, fg, dr, ds, dt, du, dv, dw, iT, s int32
	var ci, cj, aP, av, t, aw, f, iU, fh, iV, B, fi, iW, fj, fk, fl int32
	var bB, fm, iX, iY, fn, bC, fo, iZ, bO, ck, bP, dx, cl, i0, fp, fq int32
	var fr, fs, i1, ft, i2, i3, dy, fu, fv, i4, dz, fw, fx, dA, fy, cm int32
	var bl, aL, aM, e, D, g, aA, w, i5, fz, dB, i6, i7, fA, i8, dC int32
	var i9, fB, ja, fC, fD, fE, jb, fF, jc, jd, je, fG, jf, jg, jh, cn int32
	var co, ji, jj, cp, bD, jk, cq, jl, jm, fH, fI, fJ, jn, bQ, bR, cr int32
	var jo, fK, jp, dD, jq, jr, dE, js, cs, jt, fL, fM, bS, ju, fN, fO int32
	var fP, dF, ct, bT, cu, jv, jw, jx, fQ, dG, jy, bU, jz, jA, jB, jC int32
	var jD, bm, jE, jF, jG, jH, jI, jJ, jK, bn, dH, cv, bV, fR, fS, dI int32
	var jL, jM, jN, jO, jP, jQ, jR, dJ, jS, jT, fT, jU, dK, cw, jV, jW int32
	var cx, jX, fU, jY, jZ, dL, j0, j1, fV, j2, cy, dM, dN, j3, j4, fW int32
	var j5, j6, j7, fX, fY, fZ, f0, f1, j8, j9, ka, kb, kc, kd, bo, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, f2, dO, dP, f3, dQ, dR, kn, f4 int32
	var f5, dS, dT, f6, f7, f8, ko, ax, bE, f9, bW, dU, kp, ga, gb, kq int32
	var gc, kr, ks, kt, ku, gd, kv, kw, dV, ge, kx, dW, ky, kz, kA, bX int32
	var bF, cz, kB, gf, gg, gh, kC, gi, dX, gj, dY, dZ, gk, d0, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, cA, as, gv, d1, d2, d3, gw, d4, d5 int32
	var d6, kD, cB, gx, gy, gz, aB, aC, k, aD, gA, gB, aQ, aR, r, aS int32
	var aT, aU, kE, gC, cC, at, kF, kG, d7, gD, kH, kI, gE, gF, d8, d9 int32
	var kJ, gG, gH, gI, gJ, ea, bY, ay, cD, kK, aE, eb, kL, gK, ec, ed int32
	var kM, gL, kN, kO, kP, kQ, gM, kR, kS, bZ, cE, kT, kU, ee, bp, aF int32
	var cF, kV, kW, ef, gN, cG, cH, kX, kY, kZ, cI, k0, gO, b0, cJ, cK int32
	var k1, k2, k3, gP, gQ, eg, b1, k4, eh, k5, ei, ej, ek, aV, k6, k7 int32
	var k8, k9, b2, b3, el, em, gR, la, gS, en, eo, ep, eq, lb, b4, b5 int32
	var b6, lc, ld, cL, gT, cM, cN, cO, cP, cQ, gU, gV, gW, gX, gY, gZ int32
	var le, g0, er, b7, bq, aW, aX, aY, lf, g1, g2, lg, b8, cR, cS, lh int32
	var g3, li, es, lj, lk, et, ll, cT, lm, g4, g5, b9, ln, g6, g7, g8 int32
	var g9, eu, br, ev, lo, lp, cU, lq, ca, lr, ls, lt, lu, lv, bs, lw int32
	var lx, ly, lz, lA, lB, lC, bt, ew, cV, cb, ha, hb, ex, lD, lE, lF int32
	var lG, lH, lI, lJ, ey, lK, lL, hc, lM, ez, cW, lN, lO, cX, lP, hd int32
	var lQ, lR, eA, lS, lT, he, lU, cY, eB, eC, lV, lW, hf, lX, lY, lZ int32
	var hg, hh, hi, hj, hk, l6, l7, l8, l9, ma, mb, bu, mc, md, me, mf int32
	var mg, mh, hl, mi, cc, bG, bH, mj, hm, mk, ml, mm, eD, mn, hn, mo int32
	var ho, bI, hp, hq, eE, cZ, mp, mq, mr, hr, ms, c0, c1, c2, mt, eF int32
	var eG, c3, mu, mv, c4, eH, c5, mw, mx, eI, eJ, eK, my, mz, mA, mB int32
	var mC, hs, aZ, a0, a1, a2, a3, a4, a5, a6, a7, mD, eL, ht, h, x int32
	var y, ao, E, C, am, F, G, H, I, J, K, L, N, O, mE, c6 int32
	var mF, mG, hu, mH, mI, c7, cd, mJ, mK, mL, hv, mM, hw, mN, hx, mO int32
	var mP, c8, c9, da, mQ, hy, mR, hz, mS, eM, eN, eO, hA, hB, eP, hC int32
	var mT, mU, mV, hD, hE, eQ, eR, db, dc, dd, ce, de, mW, mX, mY, mZ int32
	var hF, hG, m0, m1, m2, hH, cf, df, m3, dg, hI, m4, hJ, hK, m5, hL int32
	var m6, hM, dh, hN, hO, aG, aH, hP, hQ, eS, eT, hR, eU, eV, hS, hT int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, m7, m8, m9, na, nb, nc, j, nd, ne, nf int32
	var hU, ng, nh, l, n, hV, hW, hX, az, bv, eW, hY, aI, eX, hZ, di int64
	var eY, h0, aJ, h1, a8, ai, aj, ak, al int64
	_, _ = j4, lW
	z = 0
	hU = 0
	h2 = m.G1
	if h2 == 2 {
		goto C
	}
	d = l0
	u = l1
	v = l2
	bw = l3
	a9 = l4
	dj = l5
	eZ = z
	bJ = z
	bK = z
	bL = z
	e0 = z
	bx = z
	ba = z
	au = z
	e1 = z
	an = z
	dk = z
	o = z
	aq = z
	ar = z
	p = z
	q = z
	l = hU
	n = hU
D:
	iu = m.G1
	if iu == 2 {
		goto E
	}
	A = z
F:
	iB = m.G1
	if iB == 0 {
		goto G
	}
	dl = eZ
	bM = e0
	ap = e1
H:
	iD = m.G1
	if iD == 0 {
		goto I
	}
	dm = dl
J:
	iF = m.G1
	e7 = 0
	if base.B2i32(iF == e7)|base.B2i32(A == e7) != 0 {
		goto K
	}
	e8 = bM
L:
	e9 = dm
	c = e8
M:
	iI = m.G1
	if iI == 0 {
		goto N
	}
	s = bw
	ci = e9
	cj = bJ
	aP = bK
	av = bL
	t = bx
	aw = ba
	f = dk
O:
	iU = m.G1
	if iU == 0 {
		goto P
	}
	cm = ci
	bl = cj
	aL = aP
	aM = av
	e = aw
	D = au
	g = an
	aA = aq
	w = ar
Q:
	i5 = m.G1
	if i5 == 0 {
		goto R
	}
	dB = cm
S:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(A == 1) != 0 {
		goto T
	}
	dC = dB
U:
	i9 = m.G1
	if i9 == 0 {
		cp = dC
		bD = bl
		goto h
	}
	fB = dC
V:
	ja = m.G1
	if ja == 0 {
		goto W
	}
	fD = fB
X:
	fE = fD
Y:
	jb = m.G1
	if jb == 0 {
		goto Z
	}
	cn = fE
	co = bl
aa:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	cp = cn
	bD = co
h:
	jk = m.G1
	if jk != 0 {
		goto ad
	}
	cq = base.B2i32(e != 1)
ae:
	jl = m.G1
	if jl == 0 {
		goto af
	}
	bQ = v
	bR = cq
	cr = bD
ag:
	jo = m.G1
	if bQ != 0 {
		goto ah
	}
	fK = 1
ai:
	if fK != 0 {
		goto aj
	}
	cs = cr
ak:
	jt = m.G1
	if jt == 0 {
		goto al
	}
	fN = bQ
	fO = s
	fP = aL
am:
	dF = fN
	ct = fO
	bT = cs
	cu = fP
an:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(A == 4) != 0 {
		goto ao
	}
ap:
	jx = m.G1
	if jx == 0 {
		goto aq
	}
	dG = dF
ar:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(A == 5) != 0 {
		goto as
	}
at:
	ki = m.G1
	if ki == 0 {
		goto au
	}
	dO = dG
	dP = ct
	f3 = bR
	dQ = bT
	dR = cu
av:
	kn = m.G1
	if kn == 0 {
		goto aw
	}
	f5 = f3
ax:
	dS = dO
	dT = dP
	f6 = f5
	f7 = dQ
	f8 = dR
ay:
	ko = m.G1
	if ko == 0 {
		goto az
	}
	gm = f6
	gn = f7
	gp = f8
	gq = aM
	gr = t
	gs = o
	gt = p
	gu = q
aA:
	cA = dS
	as = dT
	gv = gm
	d1 = gn
	d2 = gp
	d3 = gq
	gw = gr
	d4 = gs
	d5 = gt
	d6 = gu
aB:
	kD = m.G1
	if kD == 0 {
		goto aC
	}
	gy = gv
	gz = gw
	aB = d5
	aC = d6
	hX = l
	az = n
aD:
	k = d
	aD = cA
	gA = gy
	gB = d1
	aQ = d2
	aR = d3
	r = gz
	aS = D
	aT = d4
	aU = aA
	bv = hX
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = m.G1
	if kE == 0 {
		goto aF
	}
	cC = gA
	at = gB
aG:
	kF = m.G1
	if kF == 0 {
		goto aH
	}
	d9 = cC
	eW = bv
aI:
	kJ = m.G1
	if kJ == 0 {
		goto aJ
	}
	gG = aT
	hY = eW
aK:
	gH = d9
	gI = at
	gJ = aQ
	ea = aR
	bY = aS
	ay = gG
	cD = aU
	aI = hY
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = m.G1
	if kK == 0 {
		goto aM
	}
	ee = gH
	bp = gI
	aF = gJ
	cF = ea
aN:
	kV = m.G1
	if kV == 0 {
		goto aO
	}
	cG = ee
	cH = cF
aP:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(A == 6) != 0 {
		goto aQ
	}
	cI = bY
aR:
	k0 = m.G1
	if cI != 0 {
		goto aS
	}
	gO = 1
aT:
	if gO == 0 {
		gQ = cG
		eg = cH
		b1 = cI
		goto aU
	}
	b0 = cG
	cJ = cH
	cK = cI
o:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(A == 7) != 0 {
		goto aV
	}
	gP = cK
aW:
	gQ = b0
	eg = cJ
	b1 = gP
aU:
	k4 = m.G1
	if k4 == 0 {
		goto aX
	}
	gU = gQ
	gV = bp
	gW = aF
	gX = eg
	gY = ay
	gZ = cD
	eY = aI
aY:
	le = m.G1
	if le != 0 {
		goto aZ
	}
	h0 = eY ^ az
a0:
	g0 = gU
	er = gV
	b7 = gW
	bq = gX
	aW = b1
	aX = gY
	aY = gZ
	aJ = h0
a1:
	lf = m.G1
	if lf == 0 {
		goto a2
	}
	b8 = aD
	cR = g0
	cS = er
a3:
	lh = m.G1
	if b8 != 0 {
		goto a4
	}
	g3 = 1
a5:
	if g3 != 0 {
		goto a6
	}
	cT = cS
a7:
	lm = m.G1
	if lm == 0 {
		goto a8
	}
	g6 = b8
	g7 = cR
	g8 = b7
a9:
	g9 = g6
	eu = g7
	br = cT
	ev = g8
ba:
	lo = m.G1
	if lo == 0 {
		goto bb
	}
	cU = g9
bc:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(A == 9) != 0 {
		goto bd
	}
be:
	mg = m.G1
	if mg == 0 {
		goto bf
	}
	cc = cU
	bG = eu
	bH = ev
bg:
	mj = m.G1
	if cc != 0 {
		goto bh
	}
	hm = 1
bi:
	if hm != 0 {
		goto bj
	}
	hn = cc
bk:
	mo = m.G1
	if mo == 0 {
		goto bl
	}
	hp = hn
	hq = bH
bm:
	eE = hp
	cZ = hq
bn:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(A == 11) != 0 {
		goto bo
	}
bp:
	mr = m.G1
	if mr == 0 {
		goto bq
	}
	c0 = eE
	c1 = bG
	c2 = bq
br:
	mt = m.G1
	if mt == 0 {
		goto bs
	}
	c4 = k
	eH = c0
	c5 = cZ
bt:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(A == 12) != 0 {
		goto bu
	}
bv:
	eI = c4
	eJ = eH
	eK = c5
p:
	my = m.G1
	if my == 0 {
		goto bw
	}
	aZ = eI
	a0 = eJ
	a1 = c1
	a2 = br
	a3 = eK
	a4 = c2
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aJ
d:
	mD = m.G1
	if mD == 0 {
		goto bx
	}
	ht = r
by:
	h = aZ
	x = a0
	y = as
	ao = a1
	E = a2
	C = a3
	am = a4
	F = ht
	G = e
	H = a5
	I = g
	J = a6
	K = a7
	L = w
	N = aB
	O = aC
	ai = a8
	aj = az
b:
	mE = m.G1
	if mE != 0 {
		goto bz
	}
	c6 = base.B2i32(x&1 == 0)
bA:
	mF = m.G1
	if mF == 0 {
		goto bB
	}
	c7 = c6
	cd = E
bC:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(A == 13) != 0 {
		goto bD
	}
	hv = c7
bE:
	mM = m.G1
	if mM == 0 {
		goto bF
	}
	c8 = hv
	c9 = cd
	da = C
i:
	mQ = m.G1
	if mQ == 0 {
		goto bG
	}
	db = x
	dc = c8
	dd = c9
	ce = da
	de = am
bH:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(A == 14) != 0 {
		goto bI
	}
bJ:
	mY = m.G1
	mZ = m.G1
	if mZ != 0 {
		goto bK
	}
	hF = base.B2i32(ce == 0)
bL:
	if hF != 0 {
		goto bM
	}
	hG = 1
bN:
	if hG != 0 {
		goto bO
	}
bP:
	m2 = m.G1
	if m2 == 0 {
		goto bQ
	}
	hH = de
bR:
	cf = hH
	df = f
j:
	m3 = m.G1
	if m3 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 104
	h6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(i)))
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(i)+24))
	id = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ig = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ih = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ii = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ij = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ik = *(*int32)(unsafe.Add(a, uint32(i)+52))
	il = *(*int32)(unsafe.Add(a, uint32(i)+56))
	im = *(*int32)(unsafe.Add(a, uint32(i)+60))
	ng = *(*int64)(unsafe.Add(a, uint32(i)+64))
	in = *(*int32)(unsafe.Add(a, uint32(i)+72))
	io = *(*int32)(unsafe.Add(a, uint32(i)+76))
	ip = *(*int32)(unsafe.Add(a, uint32(i)+80))
	iq = *(*int32)(unsafe.Add(a, uint32(i)+84))
	ir = *(*int32)(unsafe.Add(a, uint32(i)+88))
	is = *(*int32)(unsafe.Add(a, uint32(i)+92))
	nh = *(*int64)(unsafe.Add(a, uint32(i)+96))
	it = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = h7
	u = it
	v = h8
	bw = h9
	a9 = ia
	dj = ib
	eZ = ic
	bJ = id
	bK = ie
	bL = ig
	e0 = ih
	bx = ii
	ba = ij
	au = ik
	e1 = il
	an = im
	dk = in
	o = io
	aq = ip
	ar = iq
	p = ir
	q = is
	l = ng
	n = nh
	goto D
a:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = ah
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aa
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = al
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 104
	m.StepsLeft = b
	return 0
E:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	A = iA
	goto F
G:
	e2 = m.G0
	e3 = e2 - 48
	m.G0 = e3
	iC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = e2
	bM = iC
	ap = e3
	goto H
I:
	if bM != 0 {
		e9 = dl
		c = bM
		goto M
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if e4 == 0 {
		goto bT
	}
	e6 = e4
bU:
	dm = e6
	goto J
bT:
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	e5 = iE | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(e5)
	e6 = e5
	goto bU
K:
	m.StepsLeft = b - 1
	iG = Fn1764(m, d)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		P = d
		Q = v
		R = bw
		S = dm
		T = bJ
		U = bK
		V = bL
		W = bM
		X = bx
		Y = ba
		Z = au
		aa = an
		ab = dk
		ac = o
		ad = aq
		ae = ar
		af = p
		ag = q
		ak = l
		al = n
		ah = 0
		goto a
	}
	e8 = iG
	goto L
N:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fa + 1
	if bw == 0 {
		goto bV
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if iJ&16 == 0 {
		dr = bw
		ds = bJ
		dt = bK
		du = bL
		dv = bx
		dw = ba
		goto k
	}
	cg = 0
	iK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(iK)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(dn)))
	iL = base.B2i32(bb <= cg)
	if bb <= cg {
		bg = cg
		bh = dn
		bi = iL
		bj = bx
		bk = ba
		goto c
	}
	aN = cg
	aO = ba
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = dn + 8 + aN<<4
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(fb)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if 2 <= uint32(do-173) {
		goto bY
	}
	fb = aK + 12
	goto bX
k:
	iT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	s = dr
	ci = iT
	cj = ds
	aP = dt
	av = du
	t = dv
	aw = dw
	f = fa
	goto O
bV:
	dr = 0
	ds = bJ
	dt = bK
	du = bL
	dv = bx
	dw = ba
	goto k
c:
	if bg != bb {
		goto bZ
	}
	fg = 0
b0:
	dr = fg
	ds = bh
	dt = bi
	du = bb
	dv = bj
	dw = bk
	goto k
b1:
	bg = bb
	bh = iS
	bi = bz
	bj = bA
	bk = bf
	goto c
bY:
	if do == 176 {
		goto b2
	}
	fc = do
b3:
	bc = fc & 255
	by = bc - 154
	switch by {
	case 0, 1, 2:
		bz = bc
		bA = by
		bf = aO
		goto e
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		bg = aN
		bh = aK
		bi = bc
		bj = by
		bk = aO
		goto c
	case 14:
		goto b4
	default:
	}
	iN = base.B2i32(bc == 118)
	if bc == 118 {
		bz = bc
		bA = by
		bf = aO
		goto e
	}
	bg = aN
	bh = iN
	bi = bc
	bj = by
	bk = aO
	goto c
e:
	dq = aN + 1
	iS = base.B2i32(bb != dq)
	if bb != dq {
		aN = dq
		aO = bf
		goto bW
	}
	goto b1
b4:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+6)))
	fd = iO & 32
	if fd != 0 {
		bg = aN
		bh = aK
		bi = fd
		bj = by
		bk = aO
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	iP = base.B2i32(bd == 0)
	if bd == 0 {
		bg = aN
		bh = aK
		bi = bd
		bj = iP
		bk = aO
		goto c
	}
	bN = int32(*(*int16)(unsafe.Add(a, uint32(aK)+32)))
	iQ = base.B2i32(bN < 0)
	if bN < 0 {
		bz = bd
		bA = iQ
		bf = aO
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ch = base.B2i32(be == 0)
	if be == 0 {
		bz = bd
		bA = ch
		bf = be
		goto e
	}
	fe = int32(*(*int16)(unsafe.Add(a, uint32(bd)+34)))
	dp = base.B2i32(fe <= bN)
	if fe <= bN {
		bz = dp
		bA = ch
		bf = be
		goto e
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(be+bN*12)+4)))
	iR = base.B2i32(ff&15 == 0)
	if ff&15 == 0 {
		bg = aN
		bh = iR
		bi = dp
		bj = ch
		bk = be
		goto c
	}
	bz = dp
	bA = ch
	bf = be
	goto e
b2:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	fc = iM
	goto b3
bZ:
	fg = bw
	goto b0
P:
	if ci != 0 {
		h = d
		x = v
		y = s
		ao = ci
		E = cj
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iV = base.B2i32(fh&4160 != 4096)
	if fh&4160 != 4096 {
		h = d
		x = v
		y = s
		ao = iV
		E = cj
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if fi != 0 {
		h = d
		x = v
		y = s
		ao = fi
		E = B
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	fj = iW & 8
	if fj != 0 {
		h = d
		x = v
		y = s
		ao = fj
		E = B
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if fk != 0 {
		h = d
		x = v
		y = s
		ao = fk
		E = B
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if fl != 0 {
		h = d
		x = v
		y = s
		ao = fl
		E = B
		C = aP
		am = av
		F = t
		G = aw
		H = au
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(bB)))
	iX = base.B2i32(fm != 1)
	if fm != 1 {
		h = d
		x = v
		y = s
		ao = iX
		E = B
		C = bB
		am = av
		F = t
		G = aw
		H = au
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+21)))
	fn = iY & 4
	if fn != 0 {
		h = d
		x = v
		y = s
		ao = fn
		E = B
		C = bB
		am = av
		F = t
		G = aw
		H = au
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+43)))
	iZ = base.B2i32(fo == 1)
	if fo == 1 {
		h = d
		x = v
		y = s
		ao = iZ
		E = B
		C = bB
		am = av
		F = t
		G = aw
		H = bC
		I = an
		J = o
		K = aq
		L = ar
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ck = bO + 8
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 0 < bP {
		goto b5
	}
b6:
	ft = *(*int32)(unsafe.Add(a, uint32(bC)+60))
	if ft == 0 {
		goto b7
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+16))
	dy = i3 + 12
	fu = -1
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = fu + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ft != i4 {
		dy = dy + 16
		fu = fv
		goto b8
	}
	dz = fv
b9:
	fw = int32(1) << (uint(dz) % 32)
	fx = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if fx != 0 {
		goto ca
	}
	dA = d
cb:
	fy = *(*int32)(unsafe.Add(a, uint32(dA)+92))
	cm = fw
	bl = dA
	aL = fy
	aM = fw & fy
	e = bP
	D = bC
	g = dz
	aA = bO
	w = ck
	goto Q
b5:
	dx = bP
	cl = ck
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	fq = base.B2i32(fp != 168)
	if fp != 168 {
		h = d
		x = v
		y = s
		ao = dx
		E = B
		C = cl
		am = fq
		F = t
		G = bP
		H = bC
		I = an
		J = o
		K = bO
		L = ck
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	fr = cl + 16
	fs = dx - 1
	if fs != 0 {
		dx = fs
		cl = fr
		goto cc
	}
	i1 = base.B2i32(B == 0)
	if B == 0 {
		h = d
		x = v
		y = s
		ao = i1
		E = B
		C = fr
		am = fq
		F = t
		G = bP
		H = bC
		I = an
		J = o
		K = bO
		L = ck
		N = p
		O = q
		ai = l
		aj = n
		goto b
	}
	goto b6
b7:
	dz = -32768
	goto b9
ca:
	dA = fx
	goto cb
R:
	if aM != 0 {
		fB = cm
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+92)) = cm | aL
	fz = base.B2i32(g != 1)
	if g != 1 {
		fE = fz
		goto Y
	}
	dB = fz
	goto S
T:
	m.StepsLeft = b - 1
	i7 = Fn1661(m, bl)
	a = m.M
	b = m.StepsLeft
	fA = 1
	i8 = m.G1
	if i8 == fA {
		P = d
		Q = v
		R = s
		S = dB
		T = bl
		U = aL
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ab = f
		ac = o
		ad = aA
		ae = w
		af = p
		ag = q
		ak = l
		al = n
		ah = fA
		goto a
	}
	dC = i7
	goto U
W:
	fC = base.B2i32(g == 1)
	if g == 1 {
		cp = fC
		bD = bl
		goto h
	}
	fD = fC
	goto X
Z:
	fF = g << 4
	jc = *(*int32)(unsafe.Add(a, uint32(d)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+16))
	je = *(*int32)(unsafe.Add(a, uint32(fF+jd)+4))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(je)+9)))
	jf = base.B2i32(fG == 0)
	if fG == 0 {
		cp = jf
		bD = fF
		goto h
	}
	jg = *(*int32)(unsafe.Add(a, uint32(D)))
	jh = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cn = jh
	co = jg
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2377(m, d, g, cn, 0, co)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		P = d
		Q = v
		R = s
		S = cn
		T = co
		U = aL
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ab = f
		ac = o
		ad = aA
		ae = w
		af = p
		ag = q
		ak = l
		al = n
		ah = 2
		goto a
	}
	goto ac
ad:
	cq = cp
	goto ae
af:
	if cq != 0 {
		dO = v
		dP = s
		f3 = cq
		dQ = bD
		dR = aL
		goto av
	}
	jm = *(*int32)(unsafe.Add(a, uint32(w)))
	fH = int32(*(*int16)(unsafe.Add(a, uint32(jm)+32)))
	fI = base.B2i32(0 <= fH)
	if 0 <= fH {
		dS = v
		dT = s
		f6 = fI
		f7 = bD
		f8 = aL
		goto ay
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bQ = base.B2i32(fJ < jn)
	bR = fI
	cr = fJ
	goto ag
ah:
	fK = jo
	goto ai
aj:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(A == 3) != 0 {
		goto cd
	}
	dE = cr
ce:
	js = m.G1
	if js == 0 {
		dF = bQ
		ct = s
		bT = dE
		cu = aL
		goto an
	}
	cs = dE
	goto ak
cd:
	dD = 0
	m.StepsLeft = b - 1
	jq = Fn1777(m, c, 15, dD, dD, dD)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		P = d
		Q = bQ
		R = s
		S = bR
		T = cr
		U = aL
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ab = f
		ac = o
		ad = aA
		ae = w
		af = p
		ag = q
		ak = l
		al = n
		ah = 3
		goto a
	}
	dE = jq
	goto ce
al:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cs + 1
	fL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fM = cs * 20
	bS = fL + fM
	hV = 0
	*(*int64)(unsafe.Add(a, uint32(bS)+1)) = hV
	ju = 15
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(ju)
	*(*int64)(unsafe.Add(a, uint32(bS)+9)) = hV
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = 0
	fN = fL
	fO = fM
	fP = bS
	goto am
ao:
	m.StepsLeft = b - 1
	Fn2209(m, d, f, g, D, 113)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		P = d
		Q = dF
		R = ct
		S = bR
		T = bT
		U = cu
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ab = f
		ac = o
		ad = aA
		ae = w
		af = p
		ag = q
		ak = l
		al = n
		ah = 4
		goto a
	}
	goto ap
aq:
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = fQ
	dG = fQ
	goto ar
as:
	bU = 0
	jz = m.G1
	if jz == 2 {
		goto cf
	}
	bn = d
	dH = bU
	cv = 16918564
	bV = ap
	fR = bU
	fS = bU
	dI = bU
cg:
	jL = m.G1
	if jL == 2 {
		goto ch
	}
	dJ = bU
ci:
	jS = m.G1
	if jS == 0 {
		goto cj
	}
	dK = fR
	cw = fS
ck:
	jV = m.G1
	if jV == 0 {
		goto cl
	}
	cx = dK
cm:
	jX = m.G1
	fU = 0
	if base.B2i32(jX == fU)|base.B2i32(dJ == fU) != 0 {
		goto cn
	}
	dL = bV
co:
	j0 = m.G1
	if j0 == 0 {
		goto cp
	}
	cy = cv
	dM = cx
	dN = dI
cq:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(dJ == 1) != 0 {
		goto cr
	}
cs:
	j6 = m.G1
	if j6 == 0 {
		goto ct
	}
l:
	j7 = m.G1
	if j7 == 0 {
		goto cu
	}
q:
	kh = m.G1
	if kh == 1 {
		P = d
		Q = dG
		R = ct
		S = bR
		T = bT
		U = cu
		V = aM
		W = c
		X = t
		Y = e
		Z = D
		aa = g
		ab = f
		ac = o
		ad = aA
		ae = w
		af = p
		ag = q
		ak = l
		al = n
		ah = 5
		goto a
	}
	goto at
cf:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 28
	jD = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(bm)))
	jF = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	jI = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	jJ = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	jK = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = jE
	dH = jK
	cv = jF
	bV = jG
	fR = jH
	fS = jI
	dI = jJ
	goto cg
r:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = f1
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = fY
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(bo)+24)) = f0
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 28
	goto q
ch:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	dJ = jR
	goto ci
cj:
	jT = m.G0
	fT = jT - 16
	m.G0 = fT
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+241)))
	dK = base.B2i32(jU != 2)
	cw = fT
	goto ck
cl:
	if dK != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = bV
	jW = *(*int32)(unsafe.Add(a, uint32(bn)))
	cx = jW
	goto cm
cn:
	m.StepsLeft = b - 1
	jY = Fn1659(m, cx, cv, bV)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		fX = cv
		fY = bV
		fZ = cx
		f0 = dI
		f1 = 0
		goto r
	}
	dL = jY
	goto co
cp:
	j1 = *(*int32)(unsafe.Add(a, uint32(bn)+252))
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(fV)+108))
	cy = j2
	dM = fV
	dN = j1
	goto cq
cr:
	m.StepsLeft = b - 1
	j4 = Fn2208(m, dM, 192, cy, dN, 0, dL, -7)
	a = m.M
	b = m.StepsLeft
	fW = 1
	j5 = m.G1
	if j5 == fW {
		fX = cy
		fY = dL
		fZ = dM
		f0 = dN
		f1 = fW
		goto r
	}
	goto cs
ct:
	if dH == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+252)) = cy
	goto l
cu:
	m.G0 = cw + 16
	goto q
au:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	kk = *(*int32)(unsafe.Add(a, uint32(c)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(kk)+83)))
	if kl != 0 {
		goto cv
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f2 = km + bT*20
cw:
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = kj
	cf = 1
	df = f
	goto j
cv:
	f2 = 18703480
	goto cw
aw:
	f4 = base.B2i32(e <= 0)
	if e <= 0 {
		cA = dO
		as = dP
		gv = f4
		d1 = dQ
		d2 = dR
		d3 = aM
		gw = t
		d4 = o
		d5 = p
		d6 = q
		goto aB
	}
	f5 = f4
	goto ax
az:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	f9 = base.B2i32(bE != 176)
	bW = 8
	dU = 1
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE != 176 {
		goto cy
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	ga = kp
cz:
	gb = ga & 255
	if gb != 177 {
		goto cA
	}
	gc = ax
cB:
	kr = *(*int32)(unsafe.Add(a, uint32(gc)+20))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	if ks < 2 {
		dV = ax
		goto s
	}
	if bE != 139 {
		goto cC
	}
cD:
	ku = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	gd = ku
cE:
	kv = *(*int32)(unsafe.Add(a, uint32(gd)+20))
	kw = *(*int32)(unsafe.Add(a, uint32(bW+kv)))
	dV = kw
s:
	ge = 68
	kx = *(*int32)(unsafe.Add(a, uint32(bW+aA)))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(kx)+32)))
	if dW < 0 {
		bX = ge
		goto t
	}
	ky = int32(*(*int16)(unsafe.Add(a, uint32(D)+34)))
	if ky <= dW {
		bX = ge
		goto t
	}
	kz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz+dW*12)+5)))
	bX = kA
t:
	m.StepsLeft = b - 1
	bF = Fn2311(m, dV)
	a = m.M
	b = m.StepsLeft
	cz = base.I32_extend8_s(bX)
	if cz < 65 {
		goto u
	}
	kB = base.B2i32(bF < 65)
	if bF < 65 {
		goto u
	}
	gf = 67
	if 66 < uint32(bF) {
		goto cF
	}
	gg = 65
cG:
	if 66 < uint32(bX&255) {
		goto cH
	}
	gh = gg
cI:
	dX = kB
	gj = gh
cJ:
	dY = base.B2i32(uint32((gj-65)&255) < 2) | base.B2i32(66 < cz)
	dZ = base.B2i32(e <= dU)
	if dZ == 0 {
		goto cK
	}
	d0 = bW
cL:
	gl = base.B2i32(dY == 0)
	if dY == 0 {
		h = d
		x = dS
		y = dT
		ao = gl
		E = ax
		C = d0
		am = dZ
		F = cz
		G = e
		H = D
		I = g
		J = f9
		K = aA
		L = w
		N = bE
		O = dX
		ai = l
		aj = n
		goto b
	}
	gm = gl
	gn = ax
	gp = d0
	gq = dZ
	gr = cz
	gs = f9
	gt = bE
	gu = dX
	goto aA
cy:
	ga = bE
	goto cz
cA:
	if gb != 139 {
		dV = ax
		goto s
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	gc = kq
	goto cB
cC:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if kt != 139 {
		gd = ax
		goto cE
	}
	goto cD
u:
	kC = base.B2i32(bF < 65)
	if bF < 65 {
		goto cM
	}
	gi = bF
cN:
	dX = kC
	gj = gi | 64
	goto cJ
cF:
	gg = gf
	goto cG
cH:
	gh = gf
	goto cI
cM:
	gi = bX
	goto cN
cK:
	gk = bW + 16
	if dY != 0 {
		bW = gk
		dU = dU + 1
		goto cx
	}
	d0 = gk
	goto cL
aC:
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gx = base.B2i32(cB == 0)
	if cB == 0 {
		h = d
		x = cA
		y = as
		ao = gx
		E = d1
		C = d2
		am = d3
		F = cB
		G = e
		H = D
		I = g
		J = d4
		K = aA
		L = w
		N = d5
		O = d6
		ai = l
		aj = n
		goto b
	}
	hW = base.I64_extend_i32_u(e)
	gy = gx
	gz = cB
	aB = base.B2i32(uint32(cA) < 4)
	aC = base.B2i32(e <= 0)
	hX = hW
	az = int64(-1) << (uint(hW) % 64)
	goto aD
aF:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(r)+52)))
	cC = base.B2i32(gC < e)
	at = gC
	goto aG
aH:
	if cC != 0 {
		aZ = k
		a0 = aD
		a1 = cC
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = bv
		goto d
	}
	kG = base.B2i32(62 < uint32(at))
	if 62 < uint32(at) {
		aZ = k
		a0 = aD
		a1 = kG
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = bv
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if d7 != 0 {
		aZ = k
		a0 = aD
		a1 = d7
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = bv
		goto d
	}
	if aB != 0 {
		d8 = d7
		goto v
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(r)+50)))
	kH = base.B2i32(e < gD)
	if e < gD {
		aZ = k
		a0 = aD
		a1 = kH
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = bv
		goto d
	}
	kI = base.B2i32(uint32(at) <= uint32(e))
	if uint32(at) <= uint32(e) {
		d8 = kI
		goto v
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+54)))
	gF = base.B2i32(gE == 0)
	if gE == 0 {
		aZ = k
		a0 = aD
		a1 = gF
		a2 = at
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = bv
		goto d
	}
	d8 = gF
v:
	d9 = d8
	eW = az
	goto aI
aJ:
	if aC != 0 {
		g0 = d9
		er = at
		b7 = aQ
		bq = aR
		aW = aS
		aX = aT
		aY = aU
		aJ = eW
		goto a1
	}
	gG = 0
	hY = 0
	goto aK
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eb == 139 {
		bZ = aE
		cE = ea
		goto m
	}
	if eb == 176 {
		goto cO
	}
	gK = eb
cP:
	ec = gK & 255
	ed = base.B2i32(ec == 177)
	if ec == 177 {
		goto cQ
	}
	if ec != 139 {
		bZ = aE
		cE = ed
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	gL = kM
cR:
	kN = *(*int32)(unsafe.Add(a, uint32(gL)+20))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	if kO < 2 {
		bZ = aE
		cE = ed
		goto m
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	if kP == 139 {
		goto cS
	}
	gM = aE
cT:
	kR = *(*int32)(unsafe.Add(a, uint32(gM)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(kR+ay<<4)+8))
	bZ = kS
	cE = ed
m:
	kT = *(*int32)(unsafe.Add(a, uint32(w+ay<<4)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+5)))
	ee = base.B2i32(kU&2 == 0)
	bp = bZ
	aF = kT
	cF = cE
	goto aN
cO:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	gK = kL
	goto cP
cQ:
	gL = aE
	goto cR
cS:
	kQ = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	gM = kQ
	goto cT
aO:
	if ee == 0 {
		goto cU
	}
	if aF != 0 {
		goto cV
	}
	gN = cF
cW:
	cG = aF
	cH = gN
	goto aP
cU:
	b0 = bp
	cJ = cF
	cK = bY
	goto o
cV:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	ef = kW & 2
	if ef != 0 {
		b0 = aF
		cJ = ef
		cK = bY
		goto o
	}
	gN = ef
	goto cW
aQ:
	m.StepsLeft = b - 1
	kY = Fn1801(m, k, bp)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		P = k
		Q = aD
		R = as
		S = cG
		T = bp
		U = aF
		V = cH
		W = c
		X = r
		Y = e
		Z = bY
		aa = g
		ab = f
		ac = ay
		ad = cD
		ae = w
		af = aB
		ag = aC
		ak = aI
		al = az
		ah = 6
		goto a
	}
	cI = kY
	goto aR
aS:
	gO = k0
	goto aT
aV:
	m.StepsLeft = b - 1
	k2 = Fn1801(m, k, b0)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		P = k
		Q = aD
		R = as
		S = b0
		T = bp
		U = aF
		V = cJ
		W = c
		X = r
		Y = e
		Z = cK
		aa = g
		ab = f
		ac = ay
		ad = cD
		ae = w
		af = aB
		ag = aC
		ak = aI
		al = az
		ah = 7
		goto a
	}
	gP = k2
	goto aW
aX:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+32)))
	ei = bp
	ej = aF
	ek = eg
	aV = 0
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(eh+aV<<1))))
	if k5 != k6 {
		en = ei
		eo = ej
		ep = ek
		goto w
	}
	if b1 == 0 {
		b4 = ei
		b5 = ej
		b6 = ek
		goto x
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+aV<<2)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = k8
	b3 = k9
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if el == em {
		goto cZ
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[14]))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[14]))))
	if gR != la {
		en = b2
		eo = b3
		ep = gR
		goto w
	}
c0:
	gS = 1
	b2 = b2 + gS
	b3 = b3 + gS
	goto cY
f:
	gU = cM
	gV = cN
	gW = cO
	gX = cP
	gY = cQ
	gZ = eh
	eY = di
	goto aY
x:
	lc = base.B2i32(e == aV)
	if e == aV {
		cM = lc
		cN = b4
		cO = b5
		cP = b6
		cQ = ay
		di = aI
		goto f
	}
	eX = int64(1) << (uint(base.I64_extend_i32_u(aV)) % 64)
	ld = base.B2i32(eX&aI != 0)
	if eX&aI != 0 {
		cM = ld
		cN = b4
		cO = b5
		cP = b6
		cQ = ay
		di = aI
		goto f
	}
	if a9 != 0 {
		goto c1
	}
c2:
	hZ = aI | eX
	cL = ay + 1
	gT = base.B2i32(cL != e)
	if cL != e {
		gH = gT
		gI = b4
		gJ = b5
		ea = b6
		bY = b1
		ay = cL
		cD = eh
		aI = hZ
		goto aL
	}
	cM = gT
	cN = b4
	cO = b5
	cP = b6
	cQ = cL
	di = hZ
	goto f
c3:
	cM = lb
	cN = en
	cO = eo
	cP = ep
	cQ = ay
	di = aI
	goto f
w:
	eq = aV + 1
	lb = base.B2i32(eq != e)
	if eq != e {
		ei = en
		ej = eo
		ek = ep
		aV = eq
		goto cX
	}
	goto c3
cZ:
	if el != 0 {
		goto c0
	}
	b4 = b2
	b5 = b3
	b6 = em
	goto x
c1:
	*(*int32)(unsafe.Add(a, uint32(ay<<2+a9))) = aV
	goto c2
aZ:
	h0 = eY
	goto a0
a2:
	g1 = base.B2i32(aJ != -1)
	if aJ != -1 {
		aZ = k
		a0 = aD
		a1 = g1
		a2 = er
		a3 = b7
		a4 = bq
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aJ
		goto d
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b8 = base.B2i32(g2 < lg)
	cR = g1
	cS = g2
	goto a3
a4:
	g3 = lh
	goto a5
a6:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(A == 8) != 0 {
		goto c4
	}
	et = cS
c5:
	ll = m.G1
	if ll == 0 {
		g9 = b8
		eu = cR
		br = et
		ev = b7
		goto ba
	}
	cT = et
	goto a7
c4:
	es = 0
	m.StepsLeft = b - 1
	lj = Fn1777(m, c, 15, es, es, es)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		P = k
		Q = b8
		R = as
		S = cR
		T = cS
		U = b7
		V = bq
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ab = f
		ac = aX
		ad = aY
		ae = w
		af = aB
		ag = aC
		ak = aJ
		al = az
		ah = 8
		goto a
	}
	et = lj
	goto c5
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cT + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g5 = cT * 20
	b9 = g4 + g5
	h1 = 0
	*(*int64)(unsafe.Add(a, uint32(b9)+1)) = h1
	ln = 15
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ln)
	*(*int64)(unsafe.Add(a, uint32(b9)+9)) = h1
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = 0
	g6 = g4
	g7 = g5
	g8 = b9
	goto a9
bb:
	lp = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = lp
	cU = ap + 16
	goto bc
bd:
	ca = 0
	lr = m.G1
	if lr == 2 {
		goto c6
	}
	bt = k
	ew = ca
	cV = 16918533
	cb = cU
	ha = ca
	hb = ca
	ex = ca
c7:
	lD = m.G1
	if lD == 2 {
		goto c8
	}
	ey = ca
c9:
	lK = m.G1
	if lK == 0 {
		goto da
	}
	ez = ha
	cW = hb
db:
	lN = m.G1
	if lN == 0 {
		goto dc
	}
	cX = ez
dd:
	lP = m.G1
	hd = 0
	if base.B2i32(lP == hd)|base.B2i32(ey == hd) != 0 {
		goto de
	}
	eA = cb
df:
	lS = m.G1
	if lS == 0 {
		goto dg
	}
	cY = cV
	eB = cX
	eC = ex
dh:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(ey == 1) != 0 {
		goto di
	}
dj:
	lY = m.G1
	if lY == 0 {
		goto dk
	}
n:
	lZ = m.G1
	if lZ == 0 {
		goto dl
	}
y:
	mf = m.G1
	if mf == 1 {
		P = k
		Q = cU
		R = as
		S = eu
		T = br
		U = ev
		V = bq
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ab = f
		ac = aX
		ad = aY
		ae = w
		af = aB
		ag = aC
		ak = aJ
		al = az
		ah = 9
		goto a
	}
	goto be
c6:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 28
	lv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(bs)))
	lx = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	lB = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	lC = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = lw
	ew = lC
	cV = lx
	cb = ly
	ha = lz
	hb = lA
	ex = lB
	goto c7
z:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = hk
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = hh
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = hi
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = hj
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 28
	goto y
c8:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	ey = lJ
	goto c9
da:
	lL = m.G0
	hc = lL - 16
	m.G0 = hc
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+241)))
	ez = base.B2i32(lM != 2)
	cW = hc
	goto db
dc:
	if ez != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = cb
	lO = *(*int32)(unsafe.Add(a, uint32(bt)))
	cX = lO
	goto dd
de:
	m.StepsLeft = b - 1
	lQ = Fn1659(m, cX, cV, cb)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		hg = cV
		hh = cb
		hi = cX
		hj = ex
		hk = 0
		goto z
	}
	eA = lQ
	goto df
dg:
	lT = *(*int32)(unsafe.Add(a, uint32(bt)+252))
	he = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(he)+108))
	cY = lU
	eB = he
	eC = lT
	goto dh
di:
	m.StepsLeft = b - 1
	lW = Fn2208(m, eB, 192, cY, eC, 0, eA, -7)
	a = m.M
	b = m.StepsLeft
	hf = 1
	lX = m.G1
	if lX == hf {
		hg = cY
		hh = eA
		hi = eB
		hj = eC
		hk = hf
		goto z
	}
	goto dj
dk:
	if ew == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+252)) = cY
	goto n
dl:
	m.G0 = cW + 16
	goto y
bf:
	mh = *(*int32)(unsafe.Add(a, uint32(r)+44))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cc = base.B2i32(hl < mi)
	bG = mh
	bH = hl
	goto bg
bh:
	hm = mj
	goto bi
bj:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(A == 10) != 0 {
		goto dm
	}
	eD = cc
dn:
	mn = m.G1
	if mn == 0 {
		eE = eD
		cZ = bH
		goto bn
	}
	hn = eD
	goto bk
dm:
	m.StepsLeft = b - 1
	ml = Fn1777(m, c, 113, f, bG, g)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		P = k
		Q = cc
		R = as
		S = bG
		T = br
		U = bH
		V = bq
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ab = f
		ac = aX
		ad = aY
		ae = w
		af = aB
		ag = aC
		ak = aJ
		al = az
		ah = 10
		goto a
	}
	eD = ml
	goto dn
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bH + 1
	ho = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bI = ho + bH*20
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bI))) = 113
	hp = ho
	hq = bI
	goto bm
bo:
	m.StepsLeft = b - 1
	Fn2317(m, k, r)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		P = k
		Q = eE
		R = as
		S = bG
		T = br
		U = cZ
		V = bq
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ab = f
		ac = aX
		ad = aY
		ae = w
		af = aB
		ag = aC
		ak = aJ
		al = az
		ah = 11
		goto a
	}
	goto bp
bq:
	hr = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	c0 = base.B2i32(as == 0)
	c1 = ms
	c2 = hr
	goto br
bs:
	if c0 != 0 {
		eI = k
		eJ = c0
		eK = cZ
		goto p
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)+48))
	eG = 1
	c3 = eF + eG
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = c3
	*(*int32)(unsafe.Add(a, uint32(as))) = c3
	mu = base.B2i32(e != eG)
	if e != eG {
		eI = mu
		eJ = eF
		eK = c3
		goto p
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	c4 = mv
	eH = eF
	c5 = c3
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn2403(m, c, f, c5, c4)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		P = c4
		Q = eH
		R = as
		S = c1
		T = br
		U = c5
		V = c2
		W = c
		X = r
		Y = e
		Z = aW
		aa = g
		ab = f
		ac = aX
		ad = aY
		ae = w
		af = aB
		ag = aC
		ak = aJ
		al = az
		ah = 12
		goto a
	}
	goto bv
bw:
	mz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mA = *(*int32)(unsafe.Add(a, uint32(c)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA)+83)))
	if mB != 0 {
		goto do
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hs = mC + br*20
dp:
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = mz
	cf = c1 + 3
	df = f
	goto j
do:
	hs = 18703480
	goto dp
bx:
	eL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eL != 0 {
		k = aZ
		aD = a0
		gA = a1
		gB = a2
		aQ = a3
		aR = a4
		r = eL
		aS = a5
		aT = a6
		aU = a7
		bv = a8
		goto aE
	}
	ht = eL
	goto by
bz:
	c6 = ao
	goto bA
bB:
	if c6 != 0 {
		c8 = c6
		c9 = E
		da = C
		goto i
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	hu = mG & 16
	if hu != 0 {
		c8 = hu
		c9 = E
		da = C
		goto i
	}
	mH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = 1092
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 1093
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = h
	mI = 1
	*(*uint16)(unsafe.Add(a, uint32(ap)+40)) = uint16(mI)
	c7 = ap + 20
	cd = mH
	goto bC
bD:
	m.StepsLeft = b - 1
	mK = Fn1763(m, c7, u)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		P = h
		Q = x
		R = y
		S = c7
		T = cd
		U = C
		V = am
		W = c
		X = F
		Y = G
		Z = H
		aa = I
		ab = f
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		ak = ai
		al = aj
		ah = 13
		goto a
	}
	hv = mK
	goto bE
bF:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+40)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cd
	if hw != 0 {
		goto dq
	}
dr:
	mP = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = mP - 1
	cf = 5
	df = -1
	goto j
dq:
	mN = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(mN)))
	mO = base.B2i32(2 < hx)
	if 2 < hx {
		c8 = mO
		c9 = cd
		da = hw
		goto i
	}
	goto dr
bG:
	hy = x & 2
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if 4 <= uint32(x) {
		goto ds
	}
	if y == 0 {
		goto dt
	}
	mS = *(*int32)(unsafe.Add(a, uint32(h)+48))
	eM = mS + 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = eM
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	eN = eM
A:
	eO = int32(uint32(hy) >> 1)
	hA = 0
	hB = base.B2i32(hy == hA)
	if hB == hA {
		eQ = hB
		eR = eO
		goto B
	}
	eP = 0
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	mT = base.B2i32(hC&16 == eP)
	if hC&16 == eP {
		eQ = mT
		eR = eP
		goto B
	}
	mU = *(*int32)(unsafe.Add(a, uint32(u)+20))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU)+4)))
	hD = mV & 32
	if hD != 0 {
		goto du
	}
	hE = eO
dv:
	eQ = hD
	eR = hE
B:
	db = eQ
	dc = mR
	dd = eR
	ce = eN
	de = eO
	goto bH
ds:
	hz = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(hz)
	eN = hz
	goto A
dt:
	eN = 0
	goto A
du:
	hE = 1
	goto dv
bI:
	m.StepsLeft = b - 1
	Fn2404(m, h, u, f, dd)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		P = h
		Q = db
		R = y
		S = dc
		T = dd
		U = ce
		V = de
		W = c
		X = F
		Y = G
		Z = H
		aa = I
		ab = f
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		ak = ai
		al = aj
		ah = 14
		goto a
	}
	goto bJ
bK:
	hF = db
	goto bL
bM:
	hG = mY
	goto bN
bO:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(A == 15) != 0 {
		goto dw
	}
dx:
	goto bP
dw:
	m.StepsLeft = b - 1
	Fn2403(m, c, f, ce, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		P = h
		Q = db
		R = y
		S = dc
		T = dd
		U = ce
		V = de
		W = c
		X = F
		Y = G
		Z = H
		aa = I
		ab = f
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		ak = ai
		al = aj
		ah = 15
		goto a
	}
	goto dx
bQ:
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(dc)
	hH = 2
	goto bR
bS:
	if a9 == 0 {
		goto g
	}
	if 4294967293 < uint32(cf-5) {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if hI == 176 {
		goto dy
	}
	hJ = hI
dz:
	hK = hJ & 255
	if hK != 177 {
		goto dA
	}
	hL = dg
dB:
	m6 = *(*int32)(unsafe.Add(a, uint32(hL)+20))
	hM = *(*int32)(unsafe.Add(a, uint32(m6)))
	if hM <= 0 {
		goto g
	}
	dh = hM
dC:
	hN = dh & 7
	hO = 0
	if 8 <= uint32(dh) {
		goto dD
	}
	eT = hO
dE:
	hR = hN
	eU = eT
	eV = a9 + eT<<2
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = eU
	hS = 1
	hT = hR - hS
	if hT != 0 {
		hR = hT
		eU = eU + hS
		eV = eV + 4
		goto dF
	}
g:
	*(*int32)(unsafe.Add(a, uint32(dj))) = df
	m.G0 = ap + 48
	m.StepsLeft = b
	return cf
dy:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+2)))
	hJ = m4
	goto dz
dA:
	if hK != 139 {
		dh = 1
		goto dC
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(dg)+20))
	hL = m5
	goto dB
dD:
	aG = hO
	aH = a9
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH+28))) = aG + 7
	*(*int32)(unsafe.Add(a, uint32(aH+24))) = aG + 6
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = aG + 5
	hP = 4
	*(*int32)(unsafe.Add(a, uint32(aH+16))) = aG + hP
	*(*int32)(unsafe.Add(a, uint32(aH+12))) = aG + 3
	hQ = 8
	*(*int32)(unsafe.Add(a, uint32(aH+hQ))) = aG + 2
	*(*int32)(unsafe.Add(a, uint32(aH+hP))) = aG + 1
	eS = aG + hQ
	if eS != dh&2147483640 {
		aG = eS
		aH = aH + 32
		goto dG
	}
	if hN == 0 {
		goto g
	}
	eT = eS
	goto dE
}
func Fn2594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, h4, h5, h6, h7, h8, J, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, i, fu, e, fv, fw, aM, aD, d1, fx int32
	var fy, aA, cp, a8, fz, cq, a9, iq, ir, is, it, iu, iv, iw, j, ix int32
	var iy, fA, iz, iA, d2, fB, aN, cr, c, d, d3, ba, iB, cs, ct, iC int32
	var fC, fD, iD, d4, fE, d5, d6, d7, d8, iE, fF, fG, iF, iG, fH, cu int32
	var bB, q, iH, fI, aO, cv, iI, cw, cx, iJ, fJ, fK, iK, d9, ea, eb int32
	var ec, iL, ed, iM, iN, fL, cy, bC, h, iO, ee, fM, aP, cz, ef, bb int32
	var iP, cA, cB, iQ, fN, fO, iR, eg, fP, eh, ei, ej, ek, iS, fQ, iT int32
	var iU, fR, cC, bD, f, iV, fS, aQ, cD, iW, cE, cF, iX, fT, fU, iY int32
	var el, em, en, eo, iZ, fV, i0, i1, fW, cG, cH, l, i2, aR, aE, fX int32
	var fY, fZ, aS, i3, f0, f1, i4, f2, bE, i5, i6, i7, i8, aT, aU, ep int32
	var eq, bF, i9, ja, f3, jb, er, bG, f4, f5, cI, cJ, es, f6, cK, jc int32
	var jd, je, f7, et, cL, f8, f9, ga, jf, jg, gb, cM, eu, bH, jh, ev int32
	var cN, gc, ew, bI, ji, gd, ge, jj, gf, cO, bJ, cP, cQ, cR, gg, gh int32
	var gi, gj, gk, jk, gl, cS, bK, ag, am, aV, cT, bL, n, jl, jm, jn int32
	var cU, jo, gm, cV, g, k, jp, gn, cW, bM, jq, gp, jr, gq, js, cX int32
	var bN, aW, jt, ju, jv, gr, jw, cY, bO, jx, jy, jz, ex, jA, ey, gs int32
	var gt, jB, cZ, bP, ez, gu, jC, jD, gv, bc, gw, eA, bd, c0, c1, eB int32
	var eC, bQ, jE, jF, c2, bR, jG, jH, bS, eD, gx, gy, eE, gz, jI, be int32
	var bT, bf, bU, eF, bV, bW, bX, bY, c3, jJ, gA, gB, gC, gD, gE, aF int32
	var aX, gF, gG, aY, gH, jK, gI, gJ, bg, an, aB, jL, jM, jN, c4, c5 int32
	var jO, c6, jP, jQ, jR, jS, jT, bZ, jU, jV, jW, jX, jY, eG, b0, gK int32
	var gL, gM, jZ, j0, j1, j2, j3, j4, j5, gN, j6, eH, j7, eI, j8, gO int32
	var gP, gQ, c7, eJ, gR, gS, j9, gT, c8, c9, ka, kb, gU, kc, kd, gV int32
	var ke, kf, eK, eL, kg, kh, ki, kj, kk, kl, km, kn, b1, ko, kp, kq int32
	var eM, kr, gW, ks, kt, gX, gY, eN, ao, ku, kv, bh, kw, gZ, kx, eO int32
	var eP, eQ, ky, da, g0, g1, g2, g3, eR, eS, eT, eU, kz, eV, g4, db int32
	var eW, kA, dc, b2, kB, g5, g6, b3, eX, eY, eZ, kC, kD, g7, kE, g8 int32
	var g9, dd, de, df, dg, dh, kF, e0, ha, e1, bi, hb, aj, bj, kG, hc int32
	var di, aG, kH, aZ, kI, b4, kJ, b5, b6, kK, dj, hd, he, kL, hf, kM int32
	var hg, dk, dl, bk, dm, kN, dn, b7, do, kO, kP, kQ, e2, kR, hh, e3 int32
	var e4, kS, dp, a0, kT, b8, e5, a1, e6, kU, hi, kV, bl, kW, kX, hj int32
	var hk, kY, dq, b9, kZ, dr, hl, k0, hm, k1, hn, bm, a2, a3, ds, a4 int32
	var a5, a6, aC, k2, k3, k4, dt, k5, du, k6, k7, k8, e7, k9, la, lb int32
	var e8, dv, e9, dw, fa, ho, dx, fb, fc, dy, ca, lc, dz, ld, hp, le int32
	var dA, bn, fd, cb, fe, bo, ff, bp, lf, hq, lg, hr, dB, fg, hs, ht int32
	var hu, lh, hv, hw, fh, fi, cc, li, lj, cd, lk, ll, dC, ce, lm, ln int32
	var cf, fj, hx, hy, lo, cg, bq, br, aH, bs, bt, dD, lp, fk, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, fl, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, K, ad, Q, R, L, S, T, U, V, W, X, Y, Z, aa, N int32
	var O, ab, lq, dM, lr, hJ, ls, lt, hK, ai, aI, ak, bu, ae, aJ, ap int32
	var aq, p, ar, as, at, au, av, aw, ax, al, lu, hL, lv, ch, dN, lw int32
	var lx, ly, dO, fm, lz, lA, dP, lB, lC, lD, ci, cj, ck, lE, lF, lG int32
	var ay, dQ, fn, lH, lI, lJ, hM, cl, hN, lK, bv, bw, fo, dR, lL, hO int32
	var lM, bx, aK, by, lN, dS, lO, lP, lQ, hP, fp, hQ, lR, hR, hS, hT int32
	var cm, aL, lS, lT, lU, fq, ah, bz, lV, lW, hU, lX, hV, lY, cn, lZ int32
	var hW, l3, l4, l5, l6, l7, dT, l8, l9, dU, ma, mb, mc, fr, md, me int32
	var mf, mg, mh, hX, hY, hZ, fs, mi, mj, dV, mk, ml, dW, dX, mm, h0 int32
	var mn, dY, mo, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, mp, mq, mr, ms, mt, mu, P, mv, mw, mx int32
	var my, bA, mz, h1, mA, a7, co, dZ, h2, o, d0, ac, az, h3, I int64
	var ft float64
	_, _, _ = i8, me, mg
	af = 0
	h4 = m.G1
	if h4 == 2 {
		goto C
	}
	i = l0
	fu = l1
	e = l2
	fv = af
	fw = af
	aM = af
	aD = af
	d1 = af
	fx = af
	fy = af
	aA = af
	cp = af
	a8 = af
	fz = af
	cq = af
	a9 = af
	bA = 0
D:
	iq = m.G1
	if iq == 2 {
		goto E
	}
	j = af
F:
	ix = m.G1
	if ix == 0 {
		goto G
	}
	aN = fu
	cr = fv
	c = fw
	d = fx
	d3 = fy
	ba = fz
H:
	iB = m.G1
	if iB == 0 {
		goto I
	}
	d6 = cr
	d7 = d1
	d8 = d3
J:
	iE = m.G1
	fF = 0
	if base.B2i32(iE == fF)|base.B2i32(j == fF) != 0 {
		goto K
	}
	fH = d8
L:
	cu = d6
	bB = d7
	q = fH
j:
	iH = m.G1
	if iH == 0 {
		goto M
	}
	aO = aN
	cv = cu
N:
	iI = m.G1
	if iI == 0 {
		goto O
	}
	eb = cv
	ec = bB
P:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(j == 1) != 0 {
		goto Q
	}
	fL = ba
R:
	cy = eb
	bC = ec
	h = fL
k:
	iO = m.G1
	if iO == 0 {
		goto S
	}
	aP = aO
	cz = cy
	ef = cp
	bb = cq
T:
	iP = m.G1
	if iP == 0 {
		goto U
	}
	ei = cz
	ej = bC
	ek = ef
V:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(j == 2) != 0 {
		goto W
	}
	fR = ek
X:
	cC = ei
	bD = ej
	f = fR
l:
	iV = m.G1
	if iV == 0 {
		goto Y
	}
	aQ = aP
	cD = cC
Z:
	iW = m.G1
	if iW == 0 {
		goto aa
	}
	en = cD
	eo = bD
ab:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(j == 3) != 0 {
		goto ac
	}
	fW = bb
ad:
	cG = en
	cH = eo
	l = fW
m:
	i2 = m.G1
	if i2 == 0 {
		goto ae
	}
	ep = aQ
	eq = cG
	bF = cH
	co = bA
af:
	i9 = m.G1
	if i9 == 0 {
		goto ag
	}
	cS = ep
	bK = eq
	ag = aM
	am = aD
	aV = bF
	cT = aA
	bL = a8
	n = a9
ah:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(j == 4) != 0 {
		goto ai
	}
	cU = cS
aj:
	jo = m.G1
	if jo == 0 {
		goto ak
	}
	cV = cU
	g = cT
	k = bL
	o = co
al:
	jp = m.G1
	if jp == 0 {
		goto am
	}
	cW = cV
	bM = bK
an:
	jq = m.G1
	if jq == 0 {
		goto ao
	}
	cX = cW
	bN = bM
	aW = aV
ap:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(j == 5) != 0 {
		goto aq
	}
ar:
	jv = m.G1
	if jv == 0 {
		goto as
	}
	cY = cX
	bO = bN
at:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(j == 6) != 0 {
		goto au
	}
	ex = cY
av:
	jA = m.G1
	if jA == 0 {
		K = i
		ad = ex
		Q = e
		R = bO
		L = c
		S = ag
		T = am
		U = aW
		V = d
		W = q
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	ey = ex
	gs = bO
	gt = aW
aw:
	jB = m.G1
	if jB == 0 {
		goto ax
	}
	gA = ey
	gB = gs
	gC = ag
	gD = am
	gE = gt
	aF = q
ay:
	aX = gA
	gF = gB
	gG = gC
	aY = gD
	gH = gE
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = m.G1
	if jK == 0 {
		goto aA
	}
	bg = gF
	an = gG
	aB = gH
aB:
	jL = m.G1
	if jL == 0 {
		goto aC
	}
aD:
	jM = m.G1
	if jM == 0 {
		goto aE
	}
	c4 = aX
	c5 = bg
aF:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(j == 7) != 0 {
		goto aG
	}
	gW = c4
aH:
	ks = m.G1
	if ks == 0 {
		goto aI
	}
	gX = aY
aJ:
	gY = gW
	eN = c5
	ao = gX
aK:
	ku = m.G1
	if ku == 0 {
		goto aL
	}
	eO = gY
	eP = eN
	eQ = ao
aM:
	ky = m.G1
	if ky == 0 {
		goto aN
	}
	g2 = eP
	g3 = aB
aO:
	eR = eO
	eS = g2
	eT = eQ
	eU = g3
aP:
	kz = m.G1
	if kz == 0 {
		goto aQ
	}
	eV = eR
	g4 = eS
	db = eT
	eW = eU
aR:
	kA = m.G1
	if kA != 0 {
		goto aS
	}
	dc = eV
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if b2 == 0 {
		K = i
		ad = b2
		Q = e
		R = dc
		L = c
		S = an
		T = db
		U = eW
		V = d
		W = aF
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if db != kB {
		dc = b2
		goto aT
	}
	g5 = b2
	g6 = dc + 12
aU:
	b3 = g5
	eX = db
	eY = eW
	eZ = g6
aV:
	kC = m.G1
	if kC == 0 {
		goto aW
	}
	g9 = b3
	dd = eZ
	de = an
	df = eX
	dg = eY
	dh = aF
aX:
	kF = m.G1
	if kF == 0 {
		goto aY
	}
	ha = g9
	e1 = dd
	bi = de
	hb = df
	aj = dg
	bj = dh
aZ:
	kG = m.G1
	if kG == 0 {
		goto a0
	}
	di = ha
	aG = hb
a1:
	kH = m.G1
	if kH == 0 {
		goto a2
	}
	dn = di
	b7 = e1
	do = bi
a3:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(j == 8) != 0 {
		goto a4
	}
	e2 = dn
a5:
	kR = m.G1
	if kR == 0 {
		K = i
		ad = e2
		Q = e
		R = b7
		L = c
		S = do
		T = aG
		U = aj
		V = d
		W = bj
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	hh = e2
	e3 = b7
	e4 = do
a6:
	kS = m.G1
	if kS == 0 {
		goto a7
	}
	ds = hh
	a4 = e3
	a5 = e4
	a6 = aG
	aC = bj
a8:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(j == 9) != 0 {
		goto a9
	}
	dt = ds
ba:
	k5 = m.G1
	if k5 == 0 {
		goto bb
	}
	du = dt
bc:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(j == 10) != 0 {
		goto bd
	}
be:
	k8 = m.G1
	if k8 == 0 {
		goto bf
	}
	hA = du
	hB = a4
	hC = a5
	hD = a6
	hE = aj
	hF = aC
	hG = g
	hH = f
	hI = k
bg:
	K = i
	ad = hA
	Q = e
	R = hB
	L = c
	S = hC
	T = hD
	U = hE
	V = d
	W = hF
	X = j
	Y = hG
	Z = hH
	aa = hI
	N = h
	O = l
	ab = n
	ac = o
b:
	lq = m.G1
	if lq != 0 {
		goto bh
	}
	dM = L + 72
bi:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(X == 11) != 0 {
		goto bj
	}
	hK = dM
bk:
	ai = K
	aI = hK
	ak = Q
	bu = R
	ae = L
	aJ = S
	ap = T
	aq = U
	p = V
	ar = W
	as = X
	at = Y
	au = Z
	av = aa
	aw = N
	ax = O
	al = ab
	az = ac
n:
	lu = m.G1
	if lu == 0 {
		goto bl
	}
	ch = aI
	dN = bu
bm:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(as == 12) != 0 {
		goto bn
	}
bo:
	ly = m.G1
	if ly == 0 {
		bx = ch
		aK = ak
		by = dN
		goto g
	}
	dO = ch
	fm = dN
u:
	lz = m.G1
	if lz == 0 {
		goto bp
	}
	dP = fm
bq:
	lB = m.G1
	if lB == 0 {
		goto br
	}
	ci = dO
	cj = ak
	ck = dP
bs:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(as == 13) != 0 {
		goto bt
	}
bu:
	lG = m.G1
	if lG == 0 {
		bx = ci
		aK = cj
		by = ck
		goto g
	}
	ay = ci
	dQ = cj
	fn = ck
bv:
	lH = m.G1
	if lH == 0 {
		goto bw
	}
	fo = ay
	dR = fn
bx:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(as == 14) != 0 {
		goto by
	}
bz:
	bx = fo
	aK = dQ
	by = dR
g:
	lN = m.G1
	if lN != 0 {
		goto bA
	}
	dS = ae + 96
bB:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(as == 15) != 0 {
		goto bC
	}
bD:
	lQ = m.G1
	if lQ == 0 {
		goto bE
	}
	fp = dS
	hQ = by
bF:
	lR = m.G1
	if fp != 0 {
		goto bG
	}
	hR = 1
bH:
	if hR != 0 {
		goto bI
	}
bJ:
	mn = m.G1
	if mn == 0 {
		goto bK
	}
bL:
	dY = ae
o:
	mo = m.G1
	if mo == 0 {
		goto bM
	}
bN:
	m.StepsLeft = b
	return
C:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 72
	h8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ia = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(J)+16))
	id = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(J)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ih = *(*int32)(unsafe.Add(a, uint32(J)+32))
	ii = *(*int32)(unsafe.Add(a, uint32(J)+36))
	ij = *(*int32)(unsafe.Add(a, uint32(J)+40))
	ik = *(*int32)(unsafe.Add(a, uint32(J)+44))
	il = *(*int32)(unsafe.Add(a, uint32(J)+48))
	my = *(*int64)(unsafe.Add(a, uint32(J)+52))
	im = *(*int32)(unsafe.Add(a, uint32(J)+60))
	in = *(*int32)(unsafe.Add(a, uint32(J)+64))
	io = *(*int32)(unsafe.Add(a, uint32(J)+68))
	ip = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = h9
	fu = ip
	e = ia
	fv = ib
	fw = ic
	aM = id
	aD = ie
	d1 = ig
	fx = ih
	fy = ii
	aA = ij
	cp = ik
	a8 = il
	fz = im
	cq = in
	a9 = io
	bA = my
	goto D
a:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = H
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(P)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = G
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 72
	m.StepsLeft = b
	return
E:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	j = iw
	goto F
G:
	iy = m.G0
	fA = iy - 400
	m.G0 = fA
	iz = *(*int32)(unsafe.Add(a, uint32(i)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+20))
	d2 = 0
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = fB
	cr = base.B2i32(fB == d2)
	c = fA
	d = iA
	d3 = d2
	ba = d2
	goto H
I:
	if cr != 0 {
		cu = cr
		bB = d1
		q = d3
		goto j
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+16)))
	ct = 514
	iC = base.B2i32(cs&ct != ct)
	if cs&ct != ct {
		d4 = iC
		goto v
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+18)))
	fD = base.B2i32(fC != 1)
	if fC != 1 {
		d4 = fD
		goto v
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	cu = cs
	bB = fD
	q = iD
	goto j
v:
	fE = 0
	d5 = cs & 1
	if d5 != 0 {
		cu = d5
		bB = d4
		q = fE
		goto j
	}
	d6 = d5
	d7 = d4
	d8 = fE
	goto J
K:
	fG = 1
	m.StepsLeft = b - 1
	iF = Fn1596(m, aN, fG)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == fG {
		r = i
		s = aN
		t = e
		u = d6
		v = c
		w = aM
		x = aD
		y = d7
		z = d
		A = d8
		B = aA
		C = cp
		D = a8
		E = ba
		F = cq
		G = a9
		I = bA
		H = 0
		goto a
	}
	fH = iF
	goto L
M:
	fI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = fI
	cv = base.B2i32(fI == 0)
	goto N
O:
	if cv != 0 {
		cy = cv
		bC = bB
		h = ba
		goto k
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+16)))
	cx = 514
	iJ = base.B2i32(cw&cx != cx)
	if cw&cx != cx {
		d9 = iJ
		goto w
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+18)))
	fK = base.B2i32(fJ != 1)
	if fJ != 1 {
		d9 = fK
		goto w
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cy = cw
	bC = fK
	h = iK
	goto k
w:
	ea = cw & 1
	if ea != 0 {
		cy = ea
		bC = d9
		h = ba
		goto k
	}
	eb = ea
	ec = d9
	goto P
Q:
	ed = 1
	m.StepsLeft = b - 1
	iM = Fn1596(m, aO, ed)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == ed {
		r = i
		s = aO
		t = e
		u = eb
		v = c
		w = aM
		x = aD
		y = ec
		z = d
		A = q
		B = aA
		C = cp
		D = a8
		E = ba
		F = cq
		G = a9
		I = bA
		H = ed
		goto a
	}
	fL = iM
	goto R
S:
	ee = 0
	fM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = fM
	cz = base.B2i32(fM == ee)
	ef = ee
	bb = ee
	goto T
U:
	if cz != 0 {
		cC = cz
		bD = bC
		f = ef
		goto l
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+16)))
	cB = 514
	iQ = base.B2i32(cA&cB != cB)
	if cA&cB != cB {
		eg = iQ
		goto x
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+18)))
	fO = base.B2i32(fN != 1)
	if fN != 1 {
		eg = fO
		goto x
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	cC = cA
	bD = fO
	f = iR
	goto l
x:
	fP = 0
	eh = cA & 1
	if eh != 0 {
		cC = eh
		bD = eg
		f = fP
		goto l
	}
	ei = eh
	ej = eg
	ek = fP
	goto V
W:
	fQ = 1
	m.StepsLeft = b - 1
	iT = Fn1596(m, aP, fQ)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == fQ {
		r = i
		s = aP
		t = e
		u = ei
		v = c
		w = aM
		x = aD
		y = ej
		z = d
		A = q
		B = aA
		C = ek
		D = a8
		E = h
		F = bb
		G = a9
		I = bA
		H = 2
		goto a
	}
	fR = iT
	goto X
Y:
	fS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = fS
	cD = base.B2i32(fS == 0)
	goto Z
aa:
	if cD != 0 {
		cG = cD
		cH = bD
		l = bb
		goto m
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+16)))
	cF = 514
	iX = base.B2i32(cE&cF != cF)
	if cE&cF != cF {
		el = iX
		goto y
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+18)))
	fU = base.B2i32(fT != 1)
	if fT != 1 {
		el = fU
		goto y
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	cG = cE
	cH = fU
	l = iY
	goto m
y:
	em = cE & 1
	if em != 0 {
		cG = em
		cH = el
		l = bb
		goto m
	}
	en = em
	eo = el
	goto ab
ac:
	fV = 1
	m.StepsLeft = b - 1
	i0 = Fn1596(m, aQ, fV)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == fV {
		r = i
		s = aQ
		t = e
		u = en
		v = c
		w = aM
		x = aD
		y = eo
		z = d
		A = q
		B = aA
		C = f
		D = a8
		E = h
		F = bb
		G = a9
		I = bA
		H = 3
		goto a
	}
	fW = i0
	goto ad
ae:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+16)))
	fX = 0
	fY = base.B2i32(aE&36 == fX)
	if fY == fX {
		goto bO
	}
	fZ = 0
	aS = base.B2i32(aE&8 == fZ)
	if aS == fZ {
		goto bP
	}
	h1 = 0
	i3 = base.B2i32(aE&18 == 0)
	if aE&18 == 0 {
		aT = i3
		aU = aS
		a7 = h1
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	f1 = base.B2i32(f0 == 0)
	if f0 == 0 {
		aT = f1
		aU = aS
		a7 = h1
		goto c
	}
	i4 = m.G0
	f2 = 16
	bE = i4 - f2
	m.G0 = bE
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+18)))
	m.StepsLeft = b - 1
	i8 = Fn1757(m, i5, bE+8, i6, i7)
	a = m.M
	b = m.StepsLeft
	mA = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	m.G0 = bE + f2
	aT = f1
	aU = aS
	a7 = mA
c:
	ep = base.B2i32(h == 0)
	eq = aT
	bF = aU
	co = a7
	goto af
bO:
	mz = *(*int64)(unsafe.Add(a, uint32(aR)))
	aT = aE
	aU = fY
	a7 = mz
	goto c
bP:
	ft = *(*float64)(unsafe.Add(a, uint32(aR)))
	if base.F64_lt(ft, float64(-9.223372036854775e+18)) != 0 {
		goto bQ
	}
	if base.F64_gt(ft, float64(9.223372036854775e+18)) != 0 {
		goto bR
	}
	aT = aE
	aU = aS
	a7 = base.I64_trunc_sat_f64_s(ft)
	goto c
bQ:
	aT = aE
	aU = aS
	a7 = int64(-9223372036854775807 - 1)
	goto c
bR:
	aT = aE
	aU = aS
	a7 = 9223372036854775807
	goto c
ag:
	if ep != 0 {
		dY = c
		goto o
	}
	if f == 0 {
		dY = c
		goto o
	}
	if l == 0 {
		dY = c
		goto o
	}
	ja = *(*int32)(unsafe.Add(a, uint32(d)+388))
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = f3
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+91)))
	if jb == f3 {
		goto bS
	}
	gg = eq
	gh = aM
	gi = aD
	gj = bF
	gk = aA
bT:
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dZ
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dZ
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dZ
	m.StepsLeft = b - 1
	jk = Fn1771(m, d, f, q)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dZ
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = jk
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1183
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1184
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 72
	gl = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gl
	cS = gl
	bK = gg
	ag = gh
	am = gi
	aV = gj
	cT = gk
	bL = base.I32_wrap_i64(co)
	n = ja
	goto ah
bS:
	er = 1
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bG <= 0 {
		cO = bG
		bJ = er
		cP = aD
		cQ = bF
		cR = aA
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f5 = 0
	if bG != 1 {
		goto bU
	}
	ev = er
	cN = f5
	gc = bF
	ew = aA
bV:
	bI = *(*int32)(unsafe.Add(a, uint32(f4+cN<<4)+4))
	ji = base.B2i32(bI == 0)
	if bI == 0 {
		cO = ji
		bJ = ev
		cP = cN
		cQ = gc
		cR = ew
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = ge
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+9)))
	if jj != 0 {
		goto bW
	}
	gf = ev
bX:
	cO = gd
	bJ = gf
	cP = cN
	cQ = ge
	cR = ew
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+91)) = uint8(bJ)
	gg = cO
	gh = bJ
	gi = cP
	gj = cQ
	gk = cR
	goto bT
bU:
	cI = bG & 2147483646
	cJ = f4 + 20
	es = er
	f6 = f5
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ-16)))
	if cK != 0 {
		goto bZ
	}
	et = es
b0:
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f8 = 0
	f9 = base.B2i32(cL == f8)
	if f9 == f8 {
		goto b1
	}
	cM = et
	eu = f9
b2:
	bH = f6 + 2
	jh = base.B2i32(cI != bH)
	if cI != bH {
		cJ = cJ + 32
		es = cM
		f6 = bH
		goto bY
	}
	if bG&1 == 0 {
		cO = jh
		bJ = cM
		cP = bH
		cQ = eu
		cR = cI
		goto p
	}
	ev = cM
	cN = bH
	gc = eu
	ew = cI
	goto bV
bZ:
	jc = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = jd
	je = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+9)))
	if je != 0 {
		goto b3
	}
	f7 = es
b4:
	et = f7
	goto b0
b3:
	f7 = 0
	goto b4
b1:
	ga = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = jf
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+9)))
	if jg != 0 {
		goto b5
	}
	gb = et
b6:
	cM = gb
	eu = ga
	goto b2
b5:
	gb = 0
	goto b6
bW:
	gf = 0
	goto bX
ai:
	m.StepsLeft = b - 1
	jm = Fn2586(m, cS, q, d, h, bL)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		r = i
		s = cS
		t = e
		u = bK
		v = c
		w = ag
		x = am
		y = aV
		z = d
		A = q
		B = cT
		C = f
		D = bL
		E = h
		F = l
		G = n
		I = co
		H = 4
		goto a
	}
	cU = jm
	goto aj
ak:
	if cU != 0 {
		ai = i
		aI = cU
		ak = e
		bu = bK
		ae = c
		aJ = ag
		ap = am
		aq = aV
		p = d
		ar = q
		as = j
		at = cT
		au = f
		av = bL
		aw = h
		ax = l
		al = n
		az = co
		goto n
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+364))
	cV = base.B2i32(gm == 0)
	g = gm
	k = base.I32_wrap_i64(h2) & 67108864
	o = h2
	goto al
am:
	if cV != 0 {
		ha = cV
		e1 = bK
		bi = ag
		hb = am
		aj = aV
		bj = q
		goto aZ
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	cW = gn
	bM = base.B2i32(gn != 2)
	goto an
ao:
	if bM != 0 {
		ey = cW
		gs = bM
		gt = aV
		goto aw
	}
	if k != 0 {
		K = i
		ad = cW
		Q = e
		R = bM
		L = c
		S = ag
		T = am
		U = aV
		V = d
		W = q
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)+44))
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = d0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = d0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = d0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d0
	jr = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = jr & -2097153
	gq = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gq
	js = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cX = gq
	bN = js
	aW = c + 8
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2253(m, cX, bN, aW)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		r = i
		s = cX
		t = e
		u = bN
		v = c
		w = ag
		x = am
		y = aW
		z = d
		A = q
		B = g
		C = f
		D = k
		E = h
		F = l
		G = n
		I = o
		H = 5
		goto a
	}
	goto ar
as:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if gr != 0 {
		g9 = gr
		dd = bN
		de = ag
		df = am
		dg = aW
		dh = q
		goto aX
	}
	jw = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cY = c + 44
	bO = jw
	goto at
au:
	m.StepsLeft = b - 1
	jy = Fn2079(m, cY, bO)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		r = i
		s = cY
		t = e
		u = bO
		v = c
		w = ag
		x = am
		y = aW
		z = d
		A = q
		B = g
		C = f
		D = k
		E = h
		F = l
		G = n
		I = o
		H = 6
		goto a
	}
	ex = jy
	goto av
ax:
	cZ = base.B2i32(o&16384 == 0)
	bP = cZ & base.B2i32(k != 0)
	if bP != 0 {
		bV = bP
		bW = ag
		bX = cZ
		bY = q
		goto h
	}
	if ey == 1 {
		bV = bP
		bW = ag
		bX = cZ
		bY = q
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if ez == 0 {
		bV = bP
		bW = ag
		bX = cZ
		bY = ez
		goto h
	}
	gu = c + 396
	jC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gv = bP
	bc = jC
	gw = ag
	eA = ez
	bd = jD
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	if c0 == 0 {
		be = gv
		bT = bc
		bf = gw
		bU = bd
		goto e
	}
	c1 = 0
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c1+c0))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c1+f))))
	if eB == eC {
		goto b9
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[14]))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[14]))))
	jI = base.B2i32(eE != gz)
	if eE != gz {
		be = jI
		bT = bc
		bf = eE
		bU = bd
		goto e
	}
ca:
	c1 = c1 + 1
	goto b8
h:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	jJ = base.B2i32(c3 == 0)
	if c3 == 0 {
		K = i
		ad = jJ
		Q = e
		R = bV
		L = c
		S = bW
		T = c3
		U = bX
		V = d
		W = bY
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	gA = 0
	gB = bV
	gC = bW
	gD = c3
	gE = bX
	aF = bY
	goto ay
cb:
	bV = be
	bW = bf
	bX = gu
	bY = eF
	goto h
e:
	eF = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if eF != 0 {
		gv = be
		bc = bT
		gw = bf
		eA = eF
		bd = bU
		goto b7
	}
	goto cb
b9:
	if eB != 0 {
		goto ca
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+396))
	jE = base.B2i32(bQ == 0)
	if bQ == 0 {
		be = jE
		bT = bc
		bf = eC
		bU = bd
		goto e
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if jF != c0 {
		goto cc
	}
	bS = bQ
	eD = gu
cd:
	gx = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(eD))) = gx
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bS
	gy = bd + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gy
	be = eD
	bT = bS
	bf = gx
	bU = gy
	goto e
cc:
	c2 = bQ
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	jG = base.B2i32(bR == 0)
	if bR == 0 {
		be = c2
		bT = bc
		bf = jG
		bU = bd
		goto e
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if c0 != jH {
		c2 = bR
		goto ce
	}
	bS = bR
	eD = c2 + 12
	goto cd
aA:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aX+f))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+aY))))
	bg = gI
	an = gJ
	aB = base.B2i32(gI != gJ)
	goto aB
aC:
	if aB != 0 {
		eO = aX
		eP = bg
		eQ = aY
		goto aM
	}
	if bg != 0 {
		eR = aX
		eS = bg
		eT = aY
		eU = aB
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g
	goto aD
aE:
	if k != 0 {
		gY = aX
		eN = bg
		ao = aY
		goto aK
	}
	jN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c4 = c + 44
	c5 = jN
	goto aF
aG:
	c6 = 0
	jP = m.G1
	if jP == 2 {
		goto cf
	}
	eG = c4
	b0 = c5
	gK = c6
	gL = c6
	gM = c6
cg:
	jZ = m.G1
	if jZ == 2 {
		goto ch
	}
	gN = c6
ci:
	j6 = m.G1
	if j6 != 0 {
		goto cj
	}
	eH = base.B2i32(b0 == 0)
ck:
	j7 = m.G1
	if j7 == 0 {
		goto cl
	}
	gO = b0
	gP = eH
	gQ = gL
cm:
	c7 = gO
	eJ = gP
	gR = gQ
	gS = gM
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = m.G1
	if j9 == 0 {
		goto co
	}
	c8 = gR
	c9 = gS
cp:
	ka = m.G1
	if c9&base.B2i32(ka == 0) != 0 {
		goto z
	}
	kb = m.G1
	gU = 0
	if base.B2i32(kb == gU)|base.B2i32(gN == gU) != 0 {
		goto cq
	}
	gV = c8
cr:
	ke = m.G1
	if ke == 0 {
		goto cs
	}
z:
	kf = m.G1
	if kf == 0 {
		goto ct
	}
q:
	kh = m.G1
	if kh == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kr = m.G1
	if kr == 1 {
		r = i
		s = c4
		t = e
		u = c5
		v = c
		w = an
		x = aY
		y = aB
		z = d
		A = aF
		B = g
		C = f
		D = k
		E = h
		F = l
		G = n
		I = o
		H = 7
		goto a
	}
	gW = eM
	goto aH
cf:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 20
	jT = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	jV = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	eG = jU
	b0 = jY
	gK = jV
	gL = jW
	gM = jX
	goto cg
cv:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = 0
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = eG
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = c9
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 20
	eM = 0
	goto r
ch:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	gN = j5
	goto ci
cj:
	eH = gK
	goto ck
cl:
	if eH != 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b0)))
	j8 = base.B2i32(eI <= 0)
	if eI <= 0 {
		goto q
	}
	gO = b0 + 8
	gP = eI + 1
	gQ = j8
	goto cm
co:
	gT = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = gT
	c9 = base.B2i32(gT == 0)
	goto cp
cq:
	m.StepsLeft = b - 1
	kc = Fn1763(m, eG, c8)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		goto cv
	}
	gV = kc
	goto cr
cs:
	if gV == 0 {
		goto z
	}
	eM = 2
	goto r
ct:
	eK = 1
	eL = eJ - eK
	kg = base.B2i32(eK < eL)
	if eK < eL {
		c7 = c7 + 16
		eJ = eL
		gR = kg
		gS = c9
		goto cn
	}
	goto q
cu:
	eM = 0
	goto r
aI:
	kt = *(*int32)(unsafe.Add(a, uint32(g)))
	gX = kt
	goto aJ
aL:
	kv = base.B2i32(ao == 0)
	if ao == 0 {
		K = i
		ad = kv
		Q = e
		R = eN
		L = c
		S = an
		T = ao
		U = aB
		V = d
		W = aF
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+396))
	kw = base.B2i32(bh == 0)
	if bh == 0 {
		K = i
		ad = bh
		Q = e
		R = kw
		L = c
		S = an
		T = ao
		U = aB
		V = d
		W = aF
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	kx = base.B2i32(ao != gZ)
	if ao != gZ {
		eV = bh
		g4 = kx
		db = ao
		eW = aB
		goto aR
	}
	b3 = bh
	eX = ao
	eY = aB
	eZ = c + 396
	goto aV
aN:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[14]))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[14]))))
	g1 = base.B2i32(da != g0)
	if da != g0 {
		K = i
		ad = eO
		Q = e
		R = g1
		L = c
		S = an
		T = eQ
		U = da
		V = d
		W = aF
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	g2 = g1
	g3 = da
	goto aO
aQ:
	aX = eR + 1
	gF = eS
	gG = an
	aY = eT
	gH = eU
	goto az
aS:
	g5 = eV
	g6 = g4
	goto aU
aW:
	kD = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kD
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = g7
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b3
	kE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g8 = kE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g8
	K = i
	ad = g8
	Q = e
	R = g7
	L = c
	S = an
	T = eX
	U = eY
	V = d
	W = aF
	X = j
	Y = g
	Z = f
	aa = k
	N = h
	O = l
	ab = n
	ac = o
	goto b
aY:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if e0 != 0 {
		ai = i
		aI = e0
		ak = e
		bu = dd
		ae = c
		aJ = de
		ap = df
		aq = dg
		p = d
		ar = dh
		as = j
		at = g
		au = f
		av = k
		aw = h
		ax = l
		al = n
		az = o
		goto n
	}
	K = i
	ad = e0
	Q = e
	R = dd
	L = c
	S = de
	T = df
	U = dg
	V = d
	W = dh
	X = j
	Y = g
	Z = f
	aa = k
	N = h
	O = l
	ab = n
	ac = o
	goto b
a0:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+368))
	di = base.B2i32(hc == 0)
	aG = hc
	goto a1
a2:
	if di != 0 {
		hh = di
		e3 = e1
		e4 = bi
		goto a6
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	kI = base.B2i32(aZ == 0)
	if aZ == 0 {
		dk = kI
		dl = aZ
		bk = bi
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	if b4 == 0 {
		dk = b4
		dl = aZ
		bk = bi
		goto s
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if aZ == kJ {
		goto cw
	}
	b5 = b4
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if b6 == 0 {
		dk = b6
		dl = aZ
		bk = b5
		goto s
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if kK != aZ {
		b5 = b6
		goto cx
	}
	dj = b6
	hd = b5
	he = b5 + 12
cy:
	kL = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(he))) = kL
	hf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = hf
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dj
	kM = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hg = kM + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hg
	dk = hg
	dl = hf
	bk = hd
s:
	if k != 0 {
		K = i
		ad = dk
		Q = e
		R = dl
		L = c
		S = bk
		T = aG
		U = aj
		V = d
		W = bj
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	kN = base.B2i32(dm == 0)
	if dm == 0 {
		K = i
		ad = dm
		Q = e
		R = kN
		L = c
		S = bk
		T = aG
		U = aj
		V = d
		W = bj
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	dn = dm
	b7 = c + 44
	do = bk
	goto a3
cw:
	dj = b4
	hd = bi
	he = c + 396
	goto cy
a4:
	m.StepsLeft = b - 1
	kP = Fn1763(m, b7, dn)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		r = i
		s = dn
		t = e
		u = b7
		v = c
		w = do
		x = aG
		y = aj
		z = d
		A = bj
		B = g
		C = f
		D = k
		E = h
		F = l
		G = n
		I = o
		H = 8
		goto a
	}
	e2 = kP
	goto a5
a7:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+372))
	a0 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	kT = base.B2i32(a0 == 0)
	if a0 == 0 {
		bm = kT
		a2 = e3
		a3 = e4
		goto d
	}
	b8 = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+a0))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+f))))
	if e5 == a1 {
		goto cA
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[14]))))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[14]))))
	kY = base.B2i32(hj != hk)
	if hj != hk {
		bm = b8
		a2 = kY
		a3 = a1
		goto d
	}
cB:
	b8 = b8 + 1
	goto cz
d:
	if k != 0 {
		K = i
		ad = bm
		Q = e
		R = a2
		L = c
		S = a3
		T = a0
		U = aj
		V = d
		W = dp
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	ds = c + 96
	a4 = a2
	a5 = a3
	a6 = a0
	aC = dp
	goto a8
A:
	k0 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	*(*int32)(unsafe.Add(a, uint32(hl))) = k0
	hm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = hm
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dr
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hn = k1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hn
	bm = hn
	a2 = hm
	a3 = a1
	goto d
cC:
	dq = bl
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	if b9 == 0 {
		bm = b9
		a2 = dq
		a3 = a1
		goto d
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if a0 != kZ {
		dq = b9
		goto cD
	}
	dr = b9
	hl = dq + 12
	goto A
cA:
	if e5 != 0 {
		goto cB
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(dp)+28))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	hi = *(*int32)(unsafe.Add(a, uint32(kU)+60))
	kV = base.B2i32(e6 != hi)
	if e6 != hi {
		bm = kV
		a2 = e6
		a3 = a1
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+396))
	kW = base.B2i32(bl == 0)
	if bl == 0 {
		bm = bl
		a2 = kW
		a3 = a1
		goto d
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if a0 != kX {
		goto cC
	}
	dr = bl
	hl = c + 396
	goto A
a9:
	m.StepsLeft = b - 1
	k3 = Fn2589(m, ds)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		r = i
		s = ds
		t = e
		u = a4
		v = c
		w = a5
		x = a6
		y = aj
		z = d
		A = aC
		B = g
		C = f
		D = k
		E = h
		F = l
		G = n
		I = o
		H = 9
		goto a
	}
	dt = k3
	goto ba
bb:
	if dt != 0 {
		ai = i
		aI = dt
		ak = e
		bu = a4
		ae = c
		aJ = a5
		ap = a6
		aq = aj
		p = d
		ar = aC
		as = j
		at = g
		au = f
		av = k
		aw = h
		ax = l
		al = n
		az = o
		goto n
	}
	du = c + 44
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn2590(m, du, aC)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		r = i
		s = du
		t = e
		u = a4
		v = c
		w = a5
		x = a6
		y = aj
		z = d
		A = aC
		B = g
		C = f
		D = k
		E = h
		F = l
		G = n
		I = o
		H = 10
		goto a
	}
	goto be
bf:
	e7 = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	k9 = base.B2i32(e7 == 0)
	if e7 == 0 {
		K = i
		ad = k9
		Q = e
		R = a4
		L = c
		S = a5
		T = a6
		U = aj
		V = d
		W = aC
		X = j
		Y = g
		Z = f
		aa = k
		N = h
		O = l
		ab = n
		ac = o
		goto b
	}
	la = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	e8 = a4
	dv = a5
	e9 = a6
	dw = la
	fa = aC
	ho = g
	dx = f
	fb = k
	fc = e7
	dy = lb
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	lc = base.B2i32(ca == 0)
	if ca == 0 {
		fk = lc
		dE = e8
		dF = dv
		dG = e9
		dH = dw
		dI = fa
		dJ = ho
		dK = dx
		dL = fb
		fl = dy
		goto B
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ca)))
	ld = base.B2i32(dz <= 0)
	if dz <= 0 {
		fk = ld
		dE = e8
		dF = dv
		dG = e9
		dH = dw
		dI = fa
		dJ = dz
		dK = dx
		dL = fb
		fl = dy
		goto B
	}
	hp = ca + 8
	le = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dA = dv
	bn = dw
	fd = 0
	cb = dz
	fe = dx
	bo = dy
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = hp + fd*48
	bp = *(*int32)(unsafe.Add(a, uint32(ff)))
	lf = base.B2i32(bp == 0)
	if bp == 0 {
		cg = lf
		bq = dA
		br = bn
		aH = cb
		bs = fe
		bt = bo
		goto i
	}
	hq = ff + 44
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+15)))
	if lg&1 != 0 {
		goto cG
	}
	fh = hq
	fi = dA
	cc = fe
cH:
	li = *(*int32)(unsafe.Add(a, uint32(fh)))
	m.StepsLeft = b - 1
	lj = Fn1771(m, d, bp, li)
	a = m.M
	b = m.StepsLeft
	if lj != le {
		cg = fh
		bq = fi
		br = bn
		aH = cb
		bs = cc
		bt = bo
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+396))
	lk = base.B2i32(cd == 0)
	if cd == 0 {
		cg = lk
		bq = fi
		br = bn
		aH = cb
		bs = cc
		bt = bo
		goto i
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ll != bp {
		goto cI
	}
	cf = cd
	fj = c + 396
cJ:
	hx = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	*(*int32)(unsafe.Add(a, uint32(fj))) = hx
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = bn
	hy = bo + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hy
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cf
	lo = *(*int32)(unsafe.Add(a, uint32(ca)))
	cg = fj
	bq = hx
	br = cf
	aH = lo
	bs = cc
	bt = hy
i:
	dD = fd + 1
	lp = base.B2i32(dD < aH)
	if dD < aH {
		dA = bq
		bn = br
		fd = dD
		cb = aH
		fe = bs
		bo = bt
		goto cF
	}
	fk = lp
	dE = cg
	dF = bq
	dG = bp
	dH = br
	dI = dD
	dJ = aH
	dK = bs
	dL = hp
	fl = bt
B:
	hz = *(*int32)(unsafe.Add(a, uint32(fc)+36))
	if hz != 0 {
		e8 = dE
		dv = dF
		e9 = dG
		dw = dH
		fa = dI
		ho = dJ
		dx = dK
		fb = dL
		fc = hz
		dy = fl
		goto cE
	}
	hA = fk
	hB = dE
	hC = dF
	hD = dG
	hE = dH
	hF = dI
	hG = dJ
	hH = dK
	hI = dL
	goto bg
cG:
	hr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(hq)))
	if dB == 0 {
		goto cK
	}
	fg = hr + 12
	hs = -1
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = hs + 1
	hu = *(*int32)(unsafe.Add(a, uint32(fg)))
	lh = base.B2i32(hu != dB)
	if hu != dB {
		fg = fg + 16
		hs = ht
		goto cL
	}
	hv = ht
	hw = lh
cM:
	fh = hr + hv<<4
	fi = hw
	cc = dB
	goto cH
cK:
	hv = -32768
	hw = dA
	goto cM
cI:
	dC = cd
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	lm = base.B2i32(ce == 0)
	if ce == 0 {
		cg = dC
		bq = lm
		br = bn
		aH = cb
		bs = cc
		bt = bo
		goto i
	}
	ln = *(*int32)(unsafe.Add(a, uint32(ce)))
	if bp != ln {
		dC = ce
		goto cN
	}
	cf = ce
	fj = dC + 12
	goto cJ
bh:
	dM = ad
	goto bi
bj:
	hJ = 1
	m.StepsLeft = b - 1
	ls = Fn2591(m, K, dM, N, O, hJ)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == hJ {
		r = K
		s = dM
		t = Q
		u = R
		v = L
		w = S
		x = T
		y = U
		z = V
		A = W
		B = Y
		C = Z
		D = aa
		E = N
		F = O
		G = ab
		I = ac
		H = 11
		goto a
	}
	hK = ls
	goto bk
bl:
	switch aI {
	case 0:
		bx = aI
		aK = ak
		by = bu
		goto g
	case 1:
	default:
		dO = aI
		fm = bu
		goto u
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	hL = base.B2i32(h3&268435457 != 1)
	if h3&268435457 != 1 {
		dO = aI
		fm = hL
		goto u
	}
	lv = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ch = lv
	dN = hL
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1727(m, ai, ch)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		r = ai
		s = ch
		t = ak
		u = dN
		v = ae
		w = aJ
		x = ap
		y = aq
		z = p
		A = ar
		B = at
		C = au
		D = av
		E = aw
		F = ax
		G = al
		I = az
		H = 12
		goto a
	}
	goto bo
bp:
	lA = *(*int32)(unsafe.Add(a, uint32(ae)+100))
	dP = base.B2i32(lA == 0)
	goto bq
br:
	if dP != 0 {
		ay = dO
		dQ = ak
		fn = dP
		goto bv
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ci = lC
	cj = lD
	ck = ae + 96
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2592(m, ai, 17010062, ci, cj, ck)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		r = ai
		s = ci
		t = cj
		u = ck
		v = ae
		w = aJ
		x = ap
		y = aq
		z = p
		A = ar
		B = at
		C = au
		D = av
		E = aw
		F = ax
		G = al
		I = az
		H = 13
		goto a
	}
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ay
	lI = *(*int32)(unsafe.Add(a, uint32(ai)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI)+16)))
	if lJ&1 == 0 {
		bx = ay
		aK = dQ
		by = fn
		goto g
	}
	switch ay - 100 {
	case 0:
		goto cO
	case 1:
		goto cP
	default:
	}
	if ay == 516 {
		bv = ay
		bw = 16924375
		goto f
	}
	hM = 16823752
	cl = ay & 255
	if 28 < uint32(cl) {
		bv = cl
		bw = hM
		goto f
	}
	if int32(1)<<(uint(cl)%32)&21037060 != 0 {
		bv = cl
		bw = hM
		goto f
	}
	hN = cl << 2
	lK = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[21])))
	bv = hN
	bw = lK
f:
	fo = bv
	dR = bw
	goto bx
cP:
	bv = ay
	bw = 16879979
	goto f
cO:
	bv = ay
	bw = 16879957
	goto f
by:
	hO = 1
	m.StepsLeft = b - 1
	Fn1719(m, ai, dR, -1, hO, 0)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == hO {
		r = ai
		s = fo
		t = dQ
		u = dR
		v = ae
		w = aJ
		x = ap
		y = aq
		z = p
		A = ar
		B = at
		C = au
		D = av
		E = aw
		F = ax
		G = al
		I = az
		H = 14
		goto a
	}
	goto bz
bA:
	dS = ai
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2593(m, dS)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		r = dS
		s = bx
		t = aK
		u = by
		v = ae
		w = aJ
		x = ap
		y = aq
		z = p
		A = ar
		B = at
		C = au
		D = av
		E = aw
		F = ax
		G = al
		I = az
		H = 15
		goto a
	}
	goto bD
bE:
	hP = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	fp = base.B2i32(hP == 0)
	hQ = hP
	goto bF
bG:
	hR = lR
	goto bH
bI:
	hS = fp
	hT = bx
	cm = hQ
	aL = aJ
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = m.G1
	if lS == 0 {
		goto cR
	}
	fq = hS
	ah = hT
	bz = cm
cS:
	lV = m.G1
	if lV == 0 {
		goto cT
	}
	cn = fq
cU:
	lZ = m.G1
	if cn != 0 {
		goto cV
	}
	hW = 1
cW:
	if hW != 0 {
		goto cX
	}
cY:
	l6 = m.G1
	if l6 == 0 {
		goto cZ
	}
	dT = cn
c0:
	l8 = m.G1
	if l8 == 0 {
		goto c1
	}
	dU = dT
c2:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(as == 17) != 0 {
		goto c3
	}
	fr = aL
c4:
	md = m.G1
	if md == 0 {
		goto c5
	}
	hY = dU
c6:
	hZ = hY
	fs = fr
c7:
	mi = m.G1
	if mi == 0 {
		goto c8
	}
	dV = hZ
c9:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(as == 18) != 0 {
		goto da
	}
db:
	dW = dV
	dX = fs
t:
	mm = m.G1
	if bz != 0 {
		goto dc
	}
	h0 = 1
dd:
	if h0 == 0 {
		hS = dW
		hT = ah
		cm = bz
		aL = dX
		goto cQ
	}
	goto bJ
cR:
	lT = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(p)+380))
	fq = base.B2i32(uint32(lU) <= uint32(cm))
	ah = cm
	bz = lT
	goto cS
cT:
	if fq != 0 {
		goto de
	}
	lW = *(*int32)(unsafe.Add(a, uint32(p)+372))
	if uint32(lW) <= uint32(ah) {
		goto df
	}
	lX = *(*int32)(unsafe.Add(a, uint32(p)+376))
	if !(uint32(ah) < uint32(lX)) {
		hV = *(*int32)(unsafe.Add(a, uint32(p)+360))
		*(*int32)(unsafe.Add(a, uint32(ah))) = hV
		*(*int32)(unsafe.Add(a, uint32(p)+360)) = ah
		dW = hV
		dX = aL
		goto t
	}
de:
	lY = *(*int32)(unsafe.Add(a, uint32(p)+552))
	cn = base.B2i32(lY == 0)
	goto cU
df:
	hU = *(*int32)(unsafe.Add(a, uint32(p)+368))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hU
	*(*int32)(unsafe.Add(a, uint32(p)+368)) = ah
	dW = hU
	dX = aL
	goto t
cV:
	hW = lZ
	goto cW
cX:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(as == 16) != 0 {
		goto dg
	}
dh:
	l5 = m.G1
	if l5 == 0 {
		dW = cn
		dX = aL
		goto t
	}
	goto cY
dg:
	m.StepsLeft = b - 1
	Fn1582(m, p, ah)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		r = cn
		s = ah
		t = aK
		u = bz
		v = ae
		w = aL
		x = ap
		y = aq
		z = p
		A = ar
		B = at
		C = au
		D = av
		E = aw
		F = ax
		G = al
		I = az
		H = 16
		goto a
	}
	goto dh
cZ:
	l7 = *(*int32)(unsafe.Add(a, _consts[16]))
	dT = base.B2i32(l7 == 0)
	goto c0
c1:
	if dT != 0 {
		hZ = dT
		fs = aL
		goto c7
	}
	l9 = *(*int32)(unsafe.Add(a, _consts[17]))
	dU = l9
	goto c2
c3:
	m.StepsLeft = b - 1
	mb = m.T0[dU].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		r = dU
		s = ah
		t = aK
		u = bz
		v = ae
		w = aL
		x = ap
		y = aq
		z = p
		A = ar
		B = at
		C = au
		D = av
		E = aw
		F = ax
		G = al
		I = az
		H = 17
		goto a
	}
	fr = mb
	goto c4
c5:
	me = 18703064
	mf = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = mf - fr
	mg = 18703100
	mh = *(*int32)(unsafe.Add(a, _consts[19]))
	hX = mh - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = hX
	hY = hX
	goto c6
c8:
	mj = *(*int32)(unsafe.Add(a, _consts[20]))
	dV = mj
	goto c9
da:
	m.StepsLeft = b - 1
	m.T0[dV].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		r = dV
		s = ah
		t = aK
		u = bz
		v = ae
		w = fs
		x = ap
		y = aq
		z = p
		A = ar
		B = at
		C = au
		D = av
		E = aw
		F = ax
		G = al
		I = az
		H = 18
		goto a
	}
	goto db
dc:
	h0 = mm
	goto dd
bK:
	*(*int32)(unsafe.Add(a, uint32(p)+388)) = al
	goto bL
bM:
	m.G0 = dY + 400
	goto bN
}
func Fn2986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j7, j8, j9, ka, kb, W, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var L, X, f4, f5, f6, bl, f7, bm, Y, kl, km, kn, ko, kp, kq, kr int32
	var Q, ks, kt, f8, aD, G, ku, f9, kv, kw, bn, bo, eb, bp, cx, kx int32
	var ky, ec, ga, kz, kA, gb, kB, gc, bq, br, bV, bs, bt, kC, gd, kD int32
	var kE, kF, kG, kH, Z, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, cy, ge int32
	var gf, bW, cz, cA, cB, cC, cD, kR, kS, kT, kU, kV, kW, kX, bX, kY int32
	var kZ, ed, bY, cE, k0, gg, k1, k2, k3, k4, k5, aE, k6, k7, k8, k9 int32
	var la, lb, lc, gh, u, gi, aF, aa, aG, aH, ld, le, lf, lg, lh, li int32
	var lj, ak, lk, ll, cF, aI, lm, gj, ln, lo, ee, lp, aJ, lq, lr, gk int32
	var gl, ef, gm, al, eg, N, am, ls, bZ, lt, gn, eh, ei, ej, lu, gp int32
	var lv, lw, gq, gr, lx, ek, gs, ly, gt, lz, el, O, ab, lA, cG, em int32
	var en, lB, lC, lD, gu, lE, lF, gv, lG, eo, lH, cH, ep, eq, lI, lJ int32
	var lK, gw, lL, lM, gx, gy, gz, lN, b0, lO, gA, er, es, et, lP, lQ int32
	var lR, eu, gB, lS, lT, gC, lU, gD, cI, cJ, gE, cK, cL, lV, b1, b2 int32
	var lW, lX, lY, cM, lZ, l2, gF, gG, gH, ev, gI, gJ, gK, ew, l3, gL int32
	var gM, gN, ex, gO, gP, gQ, l4, cN, b3, cO, cP, cQ, cR, l5, l6, l7 int32
	var aK, aL, aM, aN, aO, aP, aQ, l8, l9, ma, mb, mc, md, aR, me, mf int32
	var mg, ey, ez, eA, eB, eC, eD, gR, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var gS, eM, eN, eO, eP, gT, mh, an, ao, b4, ap, aq, ar, eQ, as, at int32
	var e, au, av, aw, R, gU, aS, H, F, S, ac, mi, gV, gW, cS, aT int32
	var mj, mk, b5, ml, mm, mn, gX, mo, gY, I, mp, eR, mq, mr, ms, mt int32
	var eS, T, mu, gZ, cT, mv, mw, mx, my, g0, cU, mz, cV, b6, g1, mA int32
	var mB, eT, mC, mD, mE, mF, mG, eU, mH, mI, mJ, b7, g2, g3, mK, mL int32
	var mM, mN, mO, mP, mQ, g4, mR, g5, mS, cW, cX, mT, g6, eV, mU, mV int32
	var aU, mW, eW, g7, mX, g8, g9, mY, mZ, m0, m1, m2, m3, eX, m4, m5 int32
	var m6, ha, m7, hb, hc, m8, cY, eY, m9, hd, he, bu, eZ, na, nb, nc int32
	var nd, b8, b9, ne, hf, nf, ng, cZ, nh, ni, hg, nj, hh, nk, e0, nl int32
	var e1, c0, e2, nm, nn, no, ca, c1, c2, c3, cb, cc, np, nq, nr, e3 int32
	var c4, ns, nt, nu, hi, e4, nv, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, nw, nx, ny, nz, nA int32
	var nB, ad, nC, nD, nE, e5, e6, hj, e7, e8, e9, fa, fb, hk, fc, hl int32
	var nF, ax, cd, bv, ce, J, cf, c, c5, d, bw, nG, fd, hm, hn, ho int32
	var nH, hp, U, bf, ae, c6, j, nI, nJ, hq, c7, c8, hr, cg, hs, ht int32
	var hu, hv, ch, c9, bg, bh, bi, nK, hw, nL, da, nM, nN, nO, nP, nQ int32
	var bx, nR, nS, nT, nU, nV, nW, by, db, dc, hx, hy, hz, nX, nY, nZ int32
	var n0, n1, n2, n3, fe, n4, n5, dd, hA, hB, n6, n7, n8, de, ci, ff int32
	var n9, hC, hD, oa, ob, ay, oc, od, hE, bz, fg, df, fh, oe, hF, hG int32
	var hH, hI, of, hJ, hK, hL, hM, hN, og, hO, oh, oi, hP, hQ, hR, hS int32
	var hT, oj, ok, ol, om, on, oo, bA, op, oq, or, hU, hV, os, fi, ot int32
	var fj, ou, hW, dg, ov, fk, ow, ox, oy, oz, oA, bB, oB, oC, oD, oE int32
	var oF, oG, fl, dh, di, dj, hX, hY, oH, oI, oJ, oK, oL, oM, oN, fm int32
	var oO, oP, fn, hZ, oQ, oR, oS, dk, dl, fo, oT, h0, h1, oU, oV, az int32
	var oW, oX, h2, dm, dn, fp, oY, h3, h4, h5, oZ, h6, h7, h8, h9, o0 int32
	var ia, o1, o2, ib, ic, id, ie, o3, o4, o5, o6, o7, o8, bC, o9, pa int32
	var pb, ig, pc, bD, pd, ih, ii, cj, ck, pe, pf, pg, do, ph, K, V int32
	var cl, ij, P, af, ag, pi, ik, pj, cm, il, pk, pl, pm, fq, pn, bE int32
	var po, dp, pp, cn, pq, im, pr, dq, ps, pt, pu, pv, pw, bF, px, py int32
	var pz, pA, pB, pC, bG, dr, ds, in, io, ip, pD, pE, pF, pG, pH, pI int32
	var pJ, fr, pK, pL, dt, iq, ir, pM, pN, pO, du, co, fs, pP, is, it int32
	var pQ, pR, aA, pS, pT, iu, bH, ft, dv, fu, pU, iv, iw, ix, iy, pV int32
	var iz, iA, iB, iC, iD, pW, iE, pX, pY, iF, iG, iH, iI, iJ, pZ, p0 int32
	var p1, p2, p3, p4, bI, p5, p6, p7, iK, p8, fv, p9, fw, qa, iL, dw int32
	var qb, fx, qc, qd, qe, qf, qg, bJ, qh, qi, qj, qk, ql, qm, fy, dx int32
	var dy, dz, iM, iN, qn, qo, qp, qq, qr, qs, qt, fz, qu, qv, fA, iO int32
	var qw, qx, qy, dA, dB, fB, qz, iP, iQ, qA, qB, aB, qC, qD, iR, dC int32
	var dD, fC, qE, iS, iT, iU, qF, iV, iW, iX, iY, qG, iZ, qH, qI, i0 int32
	var i1, i2, i3, qJ, qK, qL, qM, qN, qO, bK, qP, qQ, qR, i4, qS, cp int32
	var qT, i5, i6, dE, dF, qU, i7, qV, qW, fD, qX, aC, i8, dG, dH, qY int32
	var i9, qZ, q0, ja, fE, cq, dI, dJ, q1, fF, fG, q2, q3, dK, q4, q5 int32
	var jb, bj, fH, dL, jc, dM, ah, q6, jd, je, jf, jg, cr, jh, ji, jj int32
	var fI, q7, fJ, fK, bL, k, bM, q8, q9, ra, g, rb, jk, dN, dO, rc int32
	var rd, re, jl, dP, dQ, rf, jm, jn, jo, jp, dR, jq, cs, dS, ct, jr int32
	var rg, fL, bN, dT, rh, fM, fN, ri, rj, dU, rk, js, jt, fO, ju, jv int32
	var jw, rl, rm, jx, jy, dV, fP, fQ, fR, fS, rn, jz, cu, jA, dW, fT int32
	var fU, dX, ro, rp, rq, jB, dY, dZ, rr, jC, rs, jD, jE, jF, d0, jG int32
	var cv, d1, cw, jH, rt, fV, bO, d2, ru, fW, fX, rv, rw, d3, rx, jI int32
	var jJ, fY, jK, jL, jM, jN, d4, d5, d6, d7, d8, ry, jO, jP, jQ, bk int32
	var d9, fZ, bP, f0, bQ, bR, bS, rz, rA, rB, ai, rC, jR, rD, rE, bT int32
	var bU, f1, ea, rF, rG, f2, jS, rH, jT, jU, jV, jW, l, n, h, o int32
	var p, q, i, r, s, t, rI, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, rJ, rK, f3, rL, rM, rN, v, w, x, y, z, A, B, C, D int32
	var E, rO, rP, rQ, rR, rS, rT, aj, rU, rV, rW int32
	f = 0
	j7 = m.G1
	if j7 == 2 {
		goto B
	}
	L = l0
	X = l1
	f4 = f
	f5 = f
	f6 = f
	bl = f
	f7 = f
	bm = f
	Y = f
C:
	kl = m.G1
	if kl == 2 {
		goto D
	}
	Q = f
E:
	ks = m.G1
	if ks == 0 {
		goto F
	}
	aD = f5
	G = f7
G:
	ku = m.G1
	if ku == 0 {
		goto H
	}
	bq = f4
	br = aD
	bV = f6
	bs = bl
	bt = bm
I:
	kC = m.G1
	gd = 0
	if base.B2i32(kC == gd)|base.B2i32(Q == gd) != 0 {
		goto J
	}
	ax = L
	cd = X
	bv = bq
	ce = br
	J = bV
	cf = bs
	c = G
	c5 = bt
	d = Q
	bw = Y
K:
	nG = m.G1
	if nG == 0 {
		goto L
	}
	U = cd
	bf = bv
	ae = ce
	c6 = cf
	j = c5
M:
	nI = m.G1
	if nI == 0 {
		goto N
	}
	ch = ax
	c9 = bf
	bg = ae
	bh = c6
	bi = bw
O:
	nK = m.G1
	if ch != 0 {
		goto P
	}
	hw = 1
Q:
	if hw != 0 {
		goto R
	}
	fj = c9
S:
	ou = m.G1
	if ou == 0 {
		goto T
	}
	dg = ch
U:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	bD = fj
W:
	pd = m.G1
	if pd == 0 {
		goto X
	}
	cj = dg
	ck = U
Y:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	do = J
aa:
	ph = m.G1
	if ph == 0 {
		goto ab
	}
	K = cj
	V = ck
	cl = bD
	ij = bg
	P = do
	af = bh
	ag = bi
ac:
	pi = m.G1
	ik = 1
	pj = m.G1
	if pj != 0 {
		goto ad
	}
	cm = base.B2i32(j != ik)
ae:
	if cm != 0 {
		goto af
	}
	il = ik
ag:
	if il != 0 {
		goto ah
	}
	bE = cl
ai:
	po = m.G1
	if po != 0 {
		goto aj
	}
	dp = base.B2i32(j < bE)
ak:
	pp = m.G1
	if pp == 0 {
		goto al
	}
	cn = dp
am:
	pq = m.G1
	if cn != 0 {
		goto an
	}
	im = 1
ao:
	if im != 0 {
		goto ap
	}
	fw = bE
aq:
	qa = m.G1
	if qa == 0 {
		goto ar
	}
	dw = cn
as:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(d == 6) != 0 {
		goto at
	}
	cp = fw
au:
	qT = m.G1
	if qT == 0 {
		goto av
	}
	dE = dw
	dF = P
aw:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(d == 7) != 0 {
		goto ax
	}
	fD = j
ay:
	qX = m.G1
	if qX == 0 {
		goto az
	}
aA:
	aC = cp
	i8 = dE
	dG = dF
	dH = fD
aB:
	qY = m.G1
	if qY == 0 {
		goto aC
	}
	cq = K
	dI = V
	dJ = i8
aD:
	q1 = m.G1
	if q1 == 0 {
		goto aE
	}
	fG = dI
aF:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(d == 8) != 0 {
		goto aG
	}
aH:
	dK = fG
l:
	q4 = m.G1
	if q4 == 0 {
		goto aI
	}
	bj = cq
	fH = dK
	dL = aC
	jc = dJ
	dM = dG
	ah = dH
aJ:
	q6 = m.G1
	if q6 == 0 {
		goto aK
	}
	fJ = fH
	fK = dL
	bL = jc
	k = af
	bM = ag
aL:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(d == 9) != 0 {
		goto aM
	}
	g = fK
aN:
	rb = m.G1
	if rb == 0 {
		goto aO
	}
	dN = fJ
	dO = dM
aP:
	rc = m.G1
	if rc == 0 {
		goto aQ
	}
	dP = bj
	dQ = dO
aR:
	rf = m.G1
	if rf == 0 {
		goto aS
	}
	jn = dN
	jo = bL
	jp = dQ
	dR = ah
aT:
	jq = dP
	cs = jn
	dS = jo
	ct = jp
	jr = bM
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rg = m.G1
	if rg == 0 {
		goto aV
	}
	bN = jq
	dT = jr
aW:
	rh = m.G1
	if rh == 0 {
		goto aX
	}
	fN = dT
aY:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(d == 10) != 0 {
		goto aZ
	}
a0:
	dU = fN
m:
	rk = m.G1
	if rk == 0 {
		goto a1
	}
	ju = cs
	jv = dS
	jw = ct
a2:
	rl = m.G1
	if rl == 0 {
		goto a3
	}
	jx = ju
a4:
	jy = bN
	dV = jx
	fP = jv
	fQ = jw
	fR = dR
	fS = dU
a5:
	rn = m.G1
	if rn == 0 {
		goto a6
	}
	cu = jy
	jA = dV
	dW = fP
	fT = fQ
	fU = fR
	dX = fS
a7:
	ro = m.G1
	if ro == 0 {
		goto a8
	}
	dY = cu
	dZ = jA
a9:
	rr = m.G1
	if rr == 0 {
		goto ba
	}
	jD = dZ
	jE = dW
	jF = fT
	d0 = fU
bb:
	jG = dY
	cv = jD
	d1 = jE
	cw = jF
	jH = dX
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = m.G1
	if rt == 0 {
		goto bd
	}
	bO = jG
	d2 = jH
be:
	ru = m.G1
	if ru == 0 {
		goto bf
	}
	fX = d2
bg:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(d == 11) != 0 {
		goto bh
	}
bi:
	d3 = fX
n:
	rx = m.G1
	if rx == 0 {
		goto bj
	}
	jK = cv
	jL = d1
	jM = cw
bk:
	jN = bO
	d4 = jK
	d5 = jL
	d6 = jM
	d7 = d0
	d8 = d3
bl:
	ry = m.G1
	if ry == 0 {
		goto bm
	}
	bk = jN
	d9 = d4
	fZ = g
	bP = d5
	f0 = d6
	bQ = k
	bR = d7
	bS = d8
bn:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(d == 12) != 0 {
		goto bo
	}
	ai = d9
bp:
	rC = m.G1
	if rC == 0 {
		goto bq
	}
	jT = bk
	jU = ai
	jV = fZ
	jW = f0
br:
	l = jT
	n = jU
	h = jV
	o = bP
	p = jW
	q = bQ
	i = c
	r = bR
	s = d
	t = bS
a:
	rI = m.G1
	if rI == 0 {
		goto bs
	}
	jX = l
	jY = n
	jZ = h
	j0 = o
	j1 = p
	j2 = q
	j3 = i
	j4 = r
	j5 = s
	j6 = t
bt:
	rJ = m.G1
	if rJ == 0 {
		goto bu
	}
	f3 = jX
bv:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(j5 == 13) != 0 {
		goto bw
	}
bx:
	rN = m.G1
	if rN == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 36
	kb = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(W)))
	kd = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(W)+16))
	kg = *(*int32)(unsafe.Add(a, uint32(W)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(W)+24))
	ki = *(*int32)(unsafe.Add(a, uint32(W)+28))
	kj = *(*int32)(unsafe.Add(a, uint32(W)+32))
	kk = *(*int32)(unsafe.Add(a, uint32(W)+4))
	L = kc
	X = kk
	f4 = kd
	f5 = ke
	f6 = kf
	bl = kg
	f7 = kh
	bm = ki
	Y = kj
	goto C
b:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = E
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = D
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 36
	m.StepsLeft = b
	return 0
D:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	Q = kr
	goto E
F:
	kt = m.G0
	f8 = kt - 32
	m.G0 = f8
	aD = base.B2i32(X&1 == 0)
	G = f8
	goto G
H:
	if aD == 0 {
		goto bz
	}
	kA = *(*int32)(unsafe.Add(a, _consts[22]))
	gb = *(*int32)(unsafe.Add(a, uint32(L)))
	if gb&8192 != 0 {
		goto bA
	}
	kB = *(*int32)(unsafe.Add(a, uint32(L+12)))
	gc = kB
bB:
	bq = gc
	br = G + 20
	bV = kA
	bs = G + 16
	bt = G + 12
	goto I
bz:
	f9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if f9&8192 != 0 {
		goto bC
	}
	kv = *(*int32)(unsafe.Add(a, uint32(L+20)))
	kw = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bn = kv
	bo = kw
bD:
	eb = 2
	if bo == 0 {
		l = bo
		n = X
		h = eb
		o = aD
		p = bn
		q = bl
		i = G
		r = bm
		s = Q
		t = Y
		goto a
	}
	bp = X >> 1
	if bp < 0 {
		goto bE
	}
	ky = base.B2i32(bo <= bp)
	if bo <= bp {
		l = ky
		n = bp
		h = eb
		o = aD
		p = bn
		q = bl
		i = G
		r = bm
		s = Q
		t = Y
		goto a
	}
	ec = bp
bF:
	ga = bn + ec<<2
	kz = *(*int32)(unsafe.Add(a, uint32(ga)))
	l = ga
	n = ec
	h = kz
	o = aD
	p = bn
	q = bl
	i = G
	r = bm
	s = Q
	t = Y
	goto a
bC:
	bn = L + 12
	bo = int32(uint32(f9)>>15) & 127
	goto bD
bE:
	cx = bo + bp
	kx = base.B2i32(0 <= cx)
	if 0 <= cx {
		ec = cx
		goto bF
	}
	l = kx
	n = cx
	h = eb
	o = aD
	p = bn
	q = bl
	i = G
	r = bm
	s = Q
	t = Y
	goto a
bA:
	gc = int32(uint32(gb)>>15) & 127
	goto bB
J:
	kD = m.G1
	if kD == 2 {
		goto bG
	}
	cy = bt
	ge = f
	gf = f
	bW = X
	cz = f
	cA = br
	cB = bq
	cC = bs
	cD = f
bH:
	kR = m.G1
	if kR == 2 {
		goto bI
	}
	bX = f
bJ:
	kY = m.G1
	if kY == 0 {
		goto bK
	}
	bY = ge
	cE = gf
bL:
	k0 = m.G1
	gg = 0
	if base.B2i32(k0 == gg)|base.B2i32(bX == gg) != 0 {
		goto bM
	}
	an = L
	ao = X
	b4 = cy
	ap = bq
	aq = br
	ar = bV
	eQ = bY
	as = bs
	at = G
	e = cE
	au = bt
	av = Q
	aw = Y
	R = bW
	gU = cz
	aS = bX
	H = cA
	F = cB
	S = cC
	ac = cD
bN:
	mi = m.G1
	if mi == 0 {
		goto bO
	}
	cS = eQ
	aT = gU
bP:
	mj = m.G1
	if mj == 0 {
		goto bQ
	}
	b5 = cS
bR:
	ml = m.G1
	if ml|b5 != 0 {
		goto bS
	}
	I = aT >> 1
bT:
	mp = m.G1
	if mp == 0 {
		goto bU
	}
	eR = b4
bV:
	mq = m.G1
	if mq == 0 {
		goto bW
	}
	eS = eR
	T = b5
bX:
	mu = m.G1
	if mu == 0 {
		goto bY
	}
	cT = eS
bZ:
	mv = m.G1
	if mv|cT != 0 {
		goto b0
	}
	cU = T >> 1
b1:
	mz = m.G1
	if mz == 0 {
		goto b2
	}
	cV = cU
	b6 = T
b3:
	g1 = 1
	mA = m.G1
	if mA|cV == 0 {
		hc = b6<<(uint(g1)%32) | g1
		goto b4
	}
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(aS == 3) != 0 {
		goto b5
	}
	hb = cV
b6:
	hc = hb
b4:
	m8 = m.G1
	if m8 == 0 {
		goto b7
	}
b8:
	cY = hc
	eY = b6
o:
	m9 = m.G1
	if m9 == 0 {
		goto b9
	}
	he = eY
ca:
	bu = cY
	eZ = he
cb:
	na = m.G1
	if na == 0 {
		goto cc
	}
	b8 = eZ
	b9 = ac
cd:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(aS == 4) != 0 {
		goto ce
	}
	cZ = bu
cf:
	nh = m.G1
	if nh == 0 {
		goto cg
	}
	e1 = cZ
	c0 = R
	e2 = H
ch:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(aS == 5) != 0 {
		goto ci
	}
cj:
	no = m.G1
	if no == 0 {
		goto ck
	}
	ca = e1
	c1 = b8
	c2 = c0
	c3 = I
	cb = e2
	cc = b9
e:
	np = m.G1
	if np == 0 {
		goto cl
	}
	e3 = c1
	c4 = c2
cm:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(aS == 6) != 0 {
		goto cn
	}
	hi = c4
co:
	e4 = hi
p:
	nv = m.G1
	if nv == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nF = m.G1
	if nF == 1 {
		v = e5
		w = e6
		x = hj
		y = e7
		z = e8
		A = e9
		B = fa
		C = fb
		D = fc
		E = 0
		goto b
	}
	ax = e5
	cd = e6
	bv = hl
	ce = e7
	J = e8
	cf = e9
	c = fa
	c5 = fb
	d = hk
	bw = fc
	goto K
bG:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 36
	kH = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(Z)))
	kJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	kL = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	kM = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	kN = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	kO = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	kP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cy = kQ
	ge = kM
	gf = kN
	bW = kI
	cz = kO
	cA = kP
	cB = kK
	cC = kJ
	cD = kL
	goto bH
c:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = be
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = a9
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 36
	e5 = aV
	e6 = aW
	hj = aY
	e7 = aZ
	e8 = a0
	e9 = a2
	fa = a3
	fb = a5
	hk = a6
	fc = a7
	hl = 0
	goto q
bI:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	bX = kX
	goto bJ
bK:
	kZ = m.G0
	ed = kZ - 32
	m.G0 = ed
	bY = ed + 16
	cE = ed
	goto bL
bM:
	k1 = m.G1
	if k1 == 2 {
		goto cq
	}
	gh = 0
	u = bW
	gi = f
	aF = f
	aa = bY
	aG = f
	aH = f
cr:
	ld = m.G1
	if ld == 2 {
		goto cs
	}
	ak = f
ct:
	lk = m.G1
	if lk == 0 {
		goto cu
	}
	cF = gh
	aI = gi
cv:
	lm = m.G1
	gj = 0
	if base.B2i32(lm == gj)|base.B2i32(ak == gj) != 0 {
		goto cw
	}
	ee = cF
cx:
	lp = m.G1
	if lp != 0 {
		goto cy
	}
	aJ = base.B2i32(ee == 0)
cz:
	lq = m.G1
	if lq == 0 {
		goto cA
	}
	gm = aJ
	al = aI
	eg = aF
	N = aG
	am = aH
cB:
	ls = m.G1
	if ls == 0 {
		goto cC
	}
	ei = gm
	ej = eg
cD:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(ak == 1) != 0 {
		goto cE
	}
cF:
	lw = m.G1
	if lw == 0 {
		goto cG
	}
	gq = ei
	gr = ej
cH:
	lx = m.G1
	if lx == 0 {
		goto cI
	}
	el = gq
	O = u
	ab = gr
cJ:
	lA = m.G1
	if lA == 0 {
		goto cK
	}
	en = el
cL:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(ak == 2) != 0 {
		goto cM
	}
cN:
	lD = m.G1
	if lD == 0 {
		goto cO
	}
	gu = en
cP:
	lE = m.G1
	if lE == 0 {
		goto cQ
	}
	eo = gu
cR:
	lH = m.G1
	if lH == 0 {
		goto cS
	}
	eq = eo
cT:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(ak == 3) != 0 {
		goto cU
	}
cV:
	lK = m.G1
	if lK == 0 {
		goto cW
	}
	gw = eq
cX:
	lL = m.G1
	if lL == 0 {
		goto cY
	}
	gz = gw
cZ:
	lN = m.G1
	if lN == 0 {
		goto c0
	}
	es = gz
	et = al
c1:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(ak == 4) != 0 {
		goto c2
	}
c3:
	lR = m.G1
	if lR == 0 {
		goto c4
	}
	eu = es
	gB = et
c5:
	lS = m.G1
	if lS == 0 {
		goto c6
	}
	gD = eu
	cI = O
	cJ = gB
	gE = ab
	cK = N
	cL = am
c7:
	lV = m.G1
	if lV == 0 {
		goto c8
	}
	b1 = gD
	b2 = gE
c9:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(ak == 5) != 0 {
		goto da
	}
	cM = cI
db:
	lZ = m.G1
	if lZ != 0 {
		goto dc
	}
	l2 = base.B2i32(cM == 0)
	if cM == 0 {
		gM = b1
		gN = l2
		ex = cJ
		gO = b2
		gP = cK
		gQ = cL
		goto dd
	}
	gF = 8
	gG = 3
de:
	gH = b1
	ev = gF
	gI = b2
	gJ = cK
	gK = cL
	ew = gG
df:
	l3 = m.G1
	if l3 == 0 {
		goto dg
	}
	gL = ev
dh:
	gM = gH
	gN = ew
	ex = gL
	gO = gI
	gP = gJ
	gQ = gK
dd:
	l4 = m.G1
	if l4 == 0 {
		ey = L
		ez = X
		eA = cy
		eB = bq
		eC = br
		eD = bV
		gR = bY
		eE = bs
		eF = G
		eG = cE
		eH = bt
		eI = Q
		eJ = Y
		eK = bW
		eL = cz
		gS = bX
		eM = cA
		eN = cB
		eO = cC
		eP = cD
		gT = ex
		goto r
	}
	cN = gM
	b3 = gN
	cO = ex
	cP = gO
	cQ = gP
	cR = gQ
f:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(ak == 6) != 0 {
		goto di
	}
dj:
	l7 = m.G1
	if l7 == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mh = m.G1
	if mh == 1 {
		aV = ey
		aW = ez
		aX = eA
		aY = eB
		aZ = eC
		a0 = eD
		a1 = gR
		a2 = eE
		a3 = eF
		a4 = eG
		a5 = eH
		a6 = eI
		a7 = eJ
		a8 = eK
		a9 = eL
		ba = eM
		bb = eN
		bc = eO
		bd = eP
		be = 0
		goto c
	}
	an = ey
	ao = ez
	b4 = eA
	ap = eB
	aq = eC
	ar = eD
	eQ = gT
	as = eE
	at = eF
	e = eG
	au = eH
	av = eI
	aw = eJ
	R = eK
	gU = eL
	aS = gS
	H = eM
	F = eN
	S = eO
	ac = eP
	goto bN
cq:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 28
	k5 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	k7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	la = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	lb = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	gh = lc
	u = k6
	gi = k7
	aF = k8
	aa = lb
	aG = k9
	aH = la
	goto cr
d:
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = aQ
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 4
	md = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aL
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = aP
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 28
	ey = L
	ez = X
	eA = cy
	eB = bq
	eC = br
	eD = bV
	gR = bY
	eE = bs
	eF = G
	eG = cE
	eH = bt
	eI = Q
	eJ = Y
	eK = bW
	eL = cz
	gS = bX
	eM = cA
	eN = cB
	eO = cC
	eP = cD
	gT = 0
	goto r
cs:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	ak = lj
	goto ct
cu:
	ll = *(*int32)(unsafe.Add(a, _consts[23]))
	cF = ll
	aI = 0
	goto cv
cw:
	m.StepsLeft = b - 1
	ln = Fn5966(m, u, cF)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		aK = cF
		aL = u
		aM = aI
		aN = aF
		aO = aG
		aP = aH
		aQ = 0
		goto d
	}
	ee = ln
	goto cx
cy:
	aJ = ee
	goto cz
cA:
	if aJ != 0 {
		gD = aJ
		cI = u
		cJ = aI
		gE = aF
		cK = aG
		cL = aH
		goto c7
	}
	if u == 0 {
		cN = aJ
		b3 = u
		cO = aI
		cP = aF
		cQ = aG
		cR = aH
		goto f
	}
	if u&3 != 0 {
		cN = aJ
		b3 = u
		cO = aI
		cP = aF
		cQ = aG
		cR = aH
		goto f
	}
	lr = *(*int32)(unsafe.Add(a, uint32(u)))
	if lr&31 != 12 {
		cN = aJ
		b3 = u
		cO = aI
		cP = aF
		cQ = aG
		cR = aH
		goto f
	}
	gk = u + 16
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ef = gl & -2
	gm = gk
	al = ef
	eg = ef
	N = ef
	am = gl
	goto cB
cC:
	bZ = eg
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = base.B2i32(bZ == 17957248)
	if bZ == 17957248 {
		gq = lt
		gr = bZ
		goto cH
	}
	gn = bZ + 52
	eh = *(*int32)(unsafe.Add(a, uint32(gn)))
	if eh != 0 {
		bZ = eh
		goto dl
	}
	ei = gn
	ej = eh
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3913(m, N, 17957248)
	a = m.M
	b = m.StepsLeft
	gp = 1
	lv = m.G1
	if lv == gp {
		aK = ei
		aL = u
		aM = al
		aN = ej
		aO = N
		aP = am
		aQ = gp
		goto d
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	ek = u + 20
	gs = am & 1
	if gs != 0 {
		goto dm
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ek)))
	gt = ly
dn:
	lz = *(*int32)(unsafe.Add(a, uint32(gt+48)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = lz
	el = al
	O = ek
	ab = gs
	goto cJ
dm:
	gt = ek
	goto dn
cK:
	cG = el
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG == 17957248 {
		gu = cG
		goto cP
	}
	em = *(*int32)(unsafe.Add(a, uint32(cG+52)))
	if em != 0 {
		cG = em
		goto do
	}
	en = em
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn3913(m, N, 17957248)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		aK = en
		aL = O
		aM = al
		aN = ab
		aO = N
		aP = am
		aQ = 2
		goto d
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	if ab != 0 {
		goto dp
	}
	lF = *(*int32)(unsafe.Add(a, uint32(O)))
	gv = lF
dq:
	lG = *(*int32)(unsafe.Add(a, uint32(gv+52)))
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = lG
	eo = al
	goto cR
dp:
	gv = O
	goto dq
cS:
	cH = eo
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 17957248 {
		gw = cH
		goto cX
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cH+52)))
	if ep != 0 {
		cH = ep
		goto dr
	}
	eq = ep
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn3913(m, N, 17957248)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		aK = eq
		aL = O
		aM = al
		aN = ab
		aO = N
		aP = am
		aQ = 3
		goto d
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	if ab != 0 {
		goto ds
	}
	lM = *(*int32)(unsafe.Add(a, uint32(O)))
	gx = lM
dt:
	gy = *(*int32)(unsafe.Add(a, uint32(gx+56)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = gy
	gz = gy
	goto cZ
ds:
	gx = O
	goto dt
c0:
	b0 = al
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = base.B2i32(b0 == 17957248)
	if b0 == 17957248 {
		eu = lO
		gB = b0
		goto c5
	}
	gA = b0 + 52
	er = *(*int32)(unsafe.Add(a, uint32(gA)))
	if er != 0 {
		b0 = er
		goto du
	}
	es = gA
	et = er
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn3913(m, N, 17957248)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		aK = es
		aL = O
		aM = et
		aN = ab
		aO = N
		aP = am
		aQ = 4
		goto d
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	if ab != 0 {
		goto dv
	}
	lT = *(*int32)(unsafe.Add(a, uint32(O)))
	gC = lT
dw:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(gC+60))))
	gH = eu
	ev = 12
	gI = ab
	gJ = N
	gK = am
	ew = lU
	goto df
dv:
	gC = O
	goto dw
c8:
	b1 = aa + 4
	b2 = aa + 12
	goto c9
da:
	m.StepsLeft = b - 1
	lX = Fn6708(m, cI, aa, b1, b2)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		aK = b1
		aL = cI
		aM = cJ
		aN = b2
		aO = cK
		aP = cL
		aQ = 5
		goto d
	}
	cM = lX
	goto db
dc:
	gF = cJ
	gG = cM
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(ev+aa))) = ew
	gL = 1
	goto dh
di:
	m.StepsLeft = b - 1
	Fn3914(m, b3, 16823119)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		aK = cN
		aL = b3
		aM = cO
		aN = cP
		aO = cQ
		aP = cR
		aQ = 6
		goto d
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	gV = 0
	if eQ == gV {
		e4 = gV
		goto p
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cS = base.B2i32(gW != 2)
	aT = gW
	goto bP
bQ:
	if cS != 0 {
		b5 = base.B2i32(aT&1 == 0)
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = 1
	mk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = mk
	c1 = cS
	c2 = R
	c3 = aT
	cb = H
	cc = ac
	goto e
bS:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(aS == 1) != 0 {
		goto dx
	}
	gY = aT
dy:
	I = gY
	goto bT
dx:
	m.StepsLeft = b - 1
	mn = Fn5792(m, aT)
	a = m.M
	b = m.StepsLeft
	gX = 1
	mo = m.G1
	if mo == gX {
		aV = an
		aW = ao
		aX = b4
		aY = ap
		aZ = aq
		a0 = ar
		a1 = b5
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = R
		a9 = aT
		ba = H
		bb = F
		bc = S
		bd = ac
		be = gX
		goto c
	}
	gY = mn
	goto dy
bU:
	*(*int32)(unsafe.Add(a, uint32(b4))) = I
	eR = base.B2i32(I < 0)
	goto bV
bW:
	if eR != 0 {
		ms = *(*int32)(unsafe.Add(a, uint32(e)+20))
		mt = *(*int32)(unsafe.Add(a, uint32(e)+28))
		eS = mt
		T = ms
		goto bX
	}
	mr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bu = mr
	eZ = b5
	goto cb
bY:
	if eS == 0 {
		goto dz
	}
	gZ = 2
	if T == gZ {
		cY = gZ
		eY = T
		goto o
	}
	cT = base.B2i32(T&1 == 0)
	goto bZ
dz:
	cY = T
	eY = T
	goto o
b0:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(aS == 2) != 0 {
		goto dA
	}
	g0 = cT
dB:
	cU = g0
	goto b1
dA:
	m.StepsLeft = b - 1
	mx = Fn5792(m, T)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		aV = an
		aW = ao
		aX = cT
		aY = ap
		aZ = aq
		a0 = ar
		a1 = T
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = R
		a9 = I
		ba = H
		bb = F
		bc = S
		bd = ac
		be = 2
		goto c
	}
	g0 = mx
	goto dB
b2:
	cV = base.B2i32(cU+1073741825 < 0)
	b6 = cU + 1
	goto b3
b5:
	eT = 0
	mC = m.G1
	if mC == 2 {
		goto dC
	}
	b7 = b6
	g2 = eT
	g3 = eT
dD:
	mK = m.G1
	if mK == 2 {
		goto dE
	}
	g4 = eT
dF:
	mR = m.G1
	if mR == 0 {
		goto dG
	}
	cW = g2
	cX = g3
dH:
	mT = m.G1
	g6 = 0
	if base.B2i32(mT == g6)|base.B2i32(g4 == g6) != 0 {
		goto dI
	}
	aU = cW
dJ:
	mW = m.G1
	if mW == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m7 = m.G1
	if m7 == 1 {
		aV = an
		aW = ao
		aX = cV
		aY = ap
		aZ = aq
		a0 = ar
		a1 = b6
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = R
		a9 = I
		ba = H
		bb = F
		bc = S
		bd = ac
		be = 3
		goto c
	}
	hb = ha
	goto b6
dC:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 12
	mG = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(eU)))
	mI = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	b7 = mH
	g2 = mI
	g3 = mJ
	goto dD
dL:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = 0
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = b7
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = cX
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 12
	ha = 0
	goto s
dE:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	g4 = mQ
	goto dF
dG:
	g5 = b7 >> 31
	mS = *(*int32)(unsafe.Add(a, _consts[24]))
	cW = mS
	cX = g5 ^ b7 - g5
	goto dH
dI:
	eV = 1
	m.StepsLeft = b - 1
	mU = Fn3147(m, cW, eV, eV)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == eV {
		goto dL
	}
	aU = mU
	goto dJ
dK:
	eW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eW&16384 != 0 {
		goto dM
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = cX
	g8 = eW
	g9 = 1
dN:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = g9
	if b7 < 0 {
		goto dO
	}
dP:
	ha = aU
	goto s
dM:
	g7 = eW&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aU))) = g7
	g8 = g7
	g9 = cX
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(aU))) = g8 & -8193
	goto dP
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto b8
b9:
	hd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hd
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cY
	he = hd
	goto ca
cc:
	if ac != 0 {
		ca = bu
		c1 = eZ
		c2 = R
		c3 = I
		cb = H
		cc = ac
		goto e
	}
	nb = base.B2i32(4294967292 < uint32(I-2))
	if 4294967292 < uint32(I-2) {
		ca = bu
		c1 = nb
		c2 = R
		c3 = I
		cb = H
		cc = ac
		goto e
	}
	nc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b8 = nd
	b9 = nc
	goto cd
ce:
	hf = 1
	m.StepsLeft = b - 1
	nf = Fn6709(m, bu, b9, b8, H, S, F, hf)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == hf {
		aV = an
		aW = ao
		aX = bu
		aY = ap
		aZ = aq
		a0 = ar
		a1 = b8
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = R
		a9 = I
		ba = H
		bb = F
		bc = S
		bd = b9
		be = 4
		goto c
	}
	cZ = nf
	goto cf
cg:
	ni = base.B2i32(cZ != 6)
	if cZ != 6 {
		e0 = H
		goto g
	}
	hg = *(*int32)(unsafe.Add(a, uint32(H)))
	nj = base.B2i32(F < hg)
	if F < hg {
		e0 = nj
		goto g
	}
	hh = *(*int32)(unsafe.Add(a, uint32(S)))
	nk = base.B2i32(F < hh)
	if F < hh {
		e0 = nk
		goto g
	}
	e4 = 6
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	nl = *(*int32)(unsafe.Add(a, _consts[25]))
	e1 = ni
	c0 = nl
	e2 = e0
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn3887(m, c0, 16882705, e)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		aV = an
		aW = ao
		aX = e1
		aY = ap
		aZ = aq
		a0 = ar
		a1 = b8
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = c0
		a9 = I
		ba = e2
		bb = F
		bc = S
		bd = b9
		be = 5
		goto c
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	nq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	e3 = nr
	c4 = nq
	goto cm
cn:
	m.StepsLeft = b - 1
	nt = Fn6709(m, ca, c4, e3, cb, S, F, cc)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		aV = an
		aW = ao
		aX = ca
		aY = ap
		aZ = aq
		a0 = ar
		a1 = e3
		a2 = as
		a3 = at
		a4 = e
		a5 = au
		a6 = av
		a7 = aw
		a8 = c4
		a9 = c3
		ba = cb
		bb = F
		bc = S
		bd = cc
		be = 6
		goto c
	}
	hi = nt
	goto co
cp:
	m.G0 = e + 32
	e5 = an
	e6 = ao
	hj = ap
	e7 = aq
	e8 = ar
	e9 = as
	fa = at
	fb = au
	hk = av
	fc = aw
	hl = e4
	goto q
L:
	switch bv {
	case 0:
		bk = ax
		d9 = cd
		fZ = bv
		bP = ce
		f0 = J
		bQ = cf
		bR = c5
		bS = bw
		goto bn
	default:
	case 2:
		l = ax
		n = cd
		h = bv
		o = ce
		p = J
		q = cf
		i = c
		r = c5
		s = d
		t = bw
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fd == 0 {
		jX = ax
		jY = cd
		jZ = bv
		j0 = ce
		j1 = J
		j2 = cf
		j3 = c
		j4 = fd
		j5 = d
		j6 = bw
		goto bt
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ho&8192 != 0 {
		goto dQ
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	hp = nH
dR:
	U = hm
	bf = hn
	ae = hp
	c6 = base.B2i32(hm|hn < 0)
	j = fd
	goto M
dQ:
	hp = int32(uint32(ho)>>15) & 127
	goto dR
N:
	if c6 == 0 {
		goto dS
	}
	hq = c6
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	hs = bf
	ht = ae
	hu = hq
	hv = bw
dU:
	ch = 0
	c9 = hs
	bg = ht
	bh = hu
	bi = hv
	goto O
dV:
	c7 = ae - U
	if ae < U+bf {
		goto dW
	}
	c8 = bf
dX:
	hr = base.B2i32(ae < bf)
	if ae < bf {
		goto dY
	}
	cg = c8
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cg
	if cg != 0 {
		K = ax
		V = U
		cl = cg
		ij = hr
		P = J
		af = c7
		ag = c8
		goto ac
	}
	hs = cg
	ht = hr
	hu = c7
	hv = c8
	goto dU
dS:
	nJ = base.B2i32(U <= ae)
	if U <= ae {
		goto dV
	}
	hq = nJ
	goto dT
dW:
	c8 = c7
	goto dX
dY:
	cg = c7
	goto dZ
P:
	hw = nK
	goto Q
R:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(d == 1) != 0 {
		goto d0
	}
	fi = c9
d1:
	ot = m.G1
	if ot == 0 {
		l = ch
		n = U
		h = fi
		o = bg
		p = J
		q = bh
		i = c
		r = j
		s = d
		t = bi
		goto a
	}
	fj = fi
	goto S
d0:
	da = 0
	nM = m.G1
	if nM == 2 {
		goto d2
	}
	by = J
	db = 8199
	dc = 24
	hx = da
	hy = da
	hz = da
d3:
	nX = m.G1
	if nX == 2 {
		goto d4
	}
	fe = da
d5:
	n4 = m.G1
	if n4 == 0 {
		goto d6
	}
	de = hx
	ci = hy
	ff = hz
d7:
	n9 = m.G1
	hC = 0
	if base.B2i32(n9 == hC)|base.B2i32(fe == hC) != 0 {
		goto d8
	}
	ay = dc
d9:
	oc = m.G1
	od = m.G1
	if od != 0 {
		goto ea
	}
	hE = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if ay&3 != 0 {
		fg = by
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bz&31 != 26 {
		fg = bz
		goto h
	}
	if bz&127002 == 53274 {
		fg = bz
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz & -131078
	hG = bz
	hH = hE
	hI = ci
eb:
	of = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	hJ = hG
	hK = hH
	hL = hI
	hM = base.B2i32(of&64 == 0)
ec:
	if hM != 0 {
		goto ed
	}
	hN = 1
ee:
	if hN != 0 {
		goto ef
	}
eg:
	oi = m.G1
	if oi == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hV = 1
	os = m.G1
	if os == hV {
		v = ch
		w = U
		x = c9
		y = bg
		z = J
		A = bh
		B = c
		C = j
		D = bi
		E = hV
		goto b
	}
	fi = hU
	goto d1
d2:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 24
	nQ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(bx)))
	nS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	nW = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = nR
	db = nW
	dc = nS
	hx = nT
	hy = nU
	hz = nV
	goto d3
u:
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = hT
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 4
	oo = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = hP
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = hR
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = hS
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = ff
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 24
	hU = 0
	goto t
d4:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 4
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	fe = n3
	goto d5
d6:
	n5 = m.G0
	dd = n5 - 16
	m.G0 = dd
	hA = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = hA
	hB = 12
	n6 = *(*int32)(unsafe.Add(a, uint32(hA+28)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6+hB)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+328)))
	de = dd
	ci = n8
	ff = dd + hB
	goto d7
d8:
	hD = 1
	m.StepsLeft = b - 1
	oa = Fn4354(m, ci, by, db, hD, dc, ff)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == hD {
		hP = by
		hQ = db
		hR = dc
		hS = ci
		hT = 0
		goto u
	}
	ay = oa
	goto d9
ea:
	hJ = by
	hK = db
	hL = ci
	hM = by
	goto ec
h:
	df = int32(uint32(hE-12) >> 2)
	fh = 127
	oe = base.B2i32(uint32(df) < uint32(fh))
	if uint32(df) < uint32(fh) {
		goto ei
	}
	hF = fh
ej:
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = hF<<19 | 1610612736
	hG = fg
	hH = df
	hI = oe
	goto eb
ei:
	hF = df
	goto ej
ed:
	hN = oc
	goto ee
ef:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(fe == 1) != 0 {
		goto ek
	}
el:
	goto eg
ek:
	m.StepsLeft = b - 1
	Fn4355(m, ay)
	a = m.M
	b = m.StepsLeft
	hO = 1
	oh = m.G1
	if oh == hO {
		hP = hJ
		hQ = hK
		hR = ay
		hS = hL
		hT = hO
		goto u
	}
	goto el
eh:
	m.G0 = de + 16
	hU = ay
	goto t
T:
	hW = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hW
	dg = hW
	goto U
V:
	fk = 0
	ow = m.G1
	if ow == 2 {
		goto em
	}
	fl = dg
	dh = J
	di = 7
	dj = 24
	hX = fk
	hY = fk
en:
	oH = m.G1
	if oH == 2 {
		goto eo
	}
	fm = fk
ep:
	oO = m.G1
	if oO == 0 {
		goto eq
	}
	dk = fl
	dl = hX
	fo = hY
er:
	oT = m.G1
	h0 = 0
	if base.B2i32(oT == h0)|base.B2i32(fm == h0) != 0 {
		goto es
	}
	az = dk
et:
	oW = m.G1
	oX = m.G1
	if oX != 0 {
		goto eu
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if az&3 != 0 {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm&31 != 26 {
		goto i
	}
	if dm&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dm & -131078
	h4 = dm
	h5 = h2
ev:
	oZ = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	h6 = h4
	h7 = h5
	h8 = base.B2i32(oZ&64 == 0)
ew:
	if h8 != 0 {
		goto ex
	}
	h9 = 1
ey:
	if h9 != 0 {
		goto ez
	}
eA:
	o2 = m.G1
	if o2 == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pc = m.G1
	if pc == 1 {
		v = dg
		w = U
		x = fj
		y = bg
		z = J
		A = bh
		B = c
		C = j
		D = bi
		E = 2
		goto b
	}
	bD = ig
	goto W
em:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 24
	oA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oB = *(*int32)(unsafe.Add(a, uint32(bB)))
	oC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	oE = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	oF = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	oG = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	fl = oB
	dh = oG
	di = oC
	dj = oD
	hX = oE
	hY = oF
	goto en
w:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = ie
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ib
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ic
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = id
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = fo
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 24
	ig = 0
	goto v
eo:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	fm = oN
	goto ep
eq:
	oP = m.G0
	fn = oP - 16
	m.G0 = fn
	hZ = 12
	oQ = *(*int32)(unsafe.Add(a, uint32(fl+28)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ+hZ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR+328)))
	dk = oS
	dl = fn
	fo = fn + hZ
	goto er
es:
	h1 = 1
	m.StepsLeft = b - 1
	oU = Fn4354(m, dk, dh, di, h1, dj, fo)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == h1 {
		ib = dk
		ic = di
		id = dj
		ie = 0
		goto w
	}
	az = oU
	goto et
eu:
	h6 = di
	h7 = dj
	h8 = dh
	goto ew
i:
	dn = int32(uint32(h2-12) >> 2)
	fp = 127
	oY = base.B2i32(uint32(dn) < uint32(fp))
	if uint32(dn) < uint32(fp) {
		goto eC
	}
	h3 = fp
eD:
	*(*int32)(unsafe.Add(a, uint32(az+8))) = h3<<19 | 1610612736
	h4 = oY
	h5 = dn
	goto ev
eC:
	h3 = dn
	goto eD
ex:
	h9 = oW
	goto ey
ez:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(fm == 1) != 0 {
		goto eE
	}
eF:
	goto eA
eE:
	m.StepsLeft = b - 1
	Fn4355(m, az)
	a = m.M
	b = m.StepsLeft
	ia = 1
	o1 = m.G1
	if o1 == ia {
		ib = az
		ic = h6
		id = h7
		ie = ia
		goto w
	}
	goto eF
eB:
	m.G0 = dl + 16
	ig = az
	goto v
X:
	ih = bD + 20
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = bD + 12
	*(*int64)(unsafe.Add(a, uint32(ii))) = 0
	cj = ih
	ck = ii
	goto Y
Z:
	m.StepsLeft = b - 1
	pf = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		v = cj
		w = ck
		x = bD
		y = bg
		z = J
		A = bh
		B = c
		C = j
		D = bi
		E = 3
		goto b
	}
	do = pf
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	*(*int32)(unsafe.Add(a, uint32(cj))) = do
	l = cj
	n = ck
	h = bD
	o = bg
	p = do
	q = bh
	i = c
	r = j
	s = d
	t = bi
	goto a
ad:
	cm = ij
	goto ae
af:
	il = pi
	goto ag
ah:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(d == 4) != 0 {
		goto eG
	}
	fq = cl
eH:
	pn = m.G1
	if pn == 0 {
		l = K
		n = V
		h = fq
		o = cm
		p = P
		q = af
		i = c
		r = j
		s = d
		t = ag
		goto a
	}
	bE = fq
	goto ai
eG:
	m.StepsLeft = b - 1
	pl = Fn2984(m, K, P, V, cl)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		v = K
		w = V
		x = cl
		y = cm
		z = P
		A = af
		B = c
		C = j
		D = ag
		E = 4
		goto b
	}
	fq = pl
	goto eH
aj:
	dp = cm
	goto ak
al:
	if dp != 0 {
		bj = K
		fH = V
		dL = bE
		jc = dp
		dM = P
		ah = j
		goto aJ
	}
	cn = 0
	goto am
an:
	im = pq
	goto ao
ap:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(d == 5) != 0 {
		goto eI
	}
	fv = bE
eJ:
	p9 = m.G1
	if p9 == 0 {
		aC = fv
		i8 = cn
		dG = P
		dH = j
		goto aB
	}
	fw = fv
	goto aq
eI:
	dq = 0
	ps = m.G1
	if ps == 2 {
		goto eK
	}
	bG = P
	dr = 8199
	ds = 24
	in = dq
	io = dq
	ip = dq
eL:
	pD = m.G1
	if pD == 2 {
		goto eM
	}
	fr = dq
eN:
	pK = m.G1
	if pK == 0 {
		goto eO
	}
	du = in
	co = io
	fs = ip
eP:
	pP = m.G1
	is = 0
	if base.B2i32(pP == is)|base.B2i32(fr == is) != 0 {
		goto eQ
	}
	aA = ds
eR:
	pS = m.G1
	pT = m.G1
	if pT != 0 {
		goto eS
	}
	iu = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if aA&3 != 0 {
		ft = bG
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bH&31 != 26 {
		ft = bH
		goto j
	}
	if bH&127002 == 53274 {
		ft = bH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bH & -131078
	iw = bH
	ix = iu
	iy = co
eT:
	pV = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	iz = iw
	iA = ix
	iB = iy
	iC = base.B2i32(pV&64 == 0)
eU:
	if iC != 0 {
		goto eV
	}
	iD = 1
eW:
	if iD != 0 {
		goto eX
	}
eY:
	pY = m.G1
	if pY == 0 {
		goto eZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	p8 = m.G1
	if p8 == 1 {
		v = K
		w = V
		x = bE
		y = cn
		z = P
		A = af
		B = c
		C = j
		D = ag
		E = 5
		goto b
	}
	fv = iK
	goto eJ
eK:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 24
	pw = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(bF)))
	py = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	pC = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = px
	dr = pC
	ds = py
	in = pz
	io = pA
	ip = pB
	goto eL
y:
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = iJ
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 + 4
	p4 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = iF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = iG
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = iH
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = iI
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = fs
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 + 24
	iK = 0
	goto x
eM:
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG - 4
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	fr = pJ
	goto eN
eO:
	pL = m.G0
	dt = pL - 16
	m.G0 = dt
	iq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = iq
	ir = 12
	pM = *(*int32)(unsafe.Add(a, uint32(iq+28)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM+ir)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN+328)))
	du = dt
	co = pO
	fs = dt + ir
	goto eP
eQ:
	it = 1
	m.StepsLeft = b - 1
	pQ = Fn4354(m, co, bG, dr, it, ds, fs)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == it {
		iF = bG
		iG = dr
		iH = ds
		iI = co
		iJ = 0
		goto y
	}
	aA = pQ
	goto eR
eS:
	iz = bG
	iA = dr
	iB = co
	iC = bG
	goto eU
j:
	dv = int32(uint32(iu-12) >> 2)
	fu = 127
	pU = base.B2i32(uint32(dv) < uint32(fu))
	if uint32(dv) < uint32(fu) {
		goto e0
	}
	iv = fu
e1:
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = iv<<19 | 1610612736
	iw = ft
	ix = dv
	iy = pU
	goto eT
e0:
	iv = dv
	goto e1
eV:
	iD = pS
	goto eW
eX:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(fr == 1) != 0 {
		goto e2
	}
e3:
	goto eY
e2:
	m.StepsLeft = b - 1
	Fn4355(m, aA)
	a = m.M
	b = m.StepsLeft
	iE = 1
	pX = m.G1
	if pX == iE {
		iF = iz
		iG = iA
		iH = aA
		iI = iB
		iJ = iE
		goto y
	}
	goto e3
eZ:
	m.G0 = du + 16
	iK = aA
	goto x
ar:
	iL = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iL
	dw = iL
	goto as
at:
	fx = 0
	qc = m.G1
	if qc == 2 {
		goto e4
	}
	fy = dw
	dx = P
	dy = 7
	dz = 24
	iM = fx
	iN = fx
e5:
	qn = m.G1
	if qn == 2 {
		goto e6
	}
	fz = fx
e7:
	qu = m.G1
	if qu == 0 {
		goto e8
	}
	dA = fy
	dB = iM
	fB = iN
e9:
	qz = m.G1
	iP = 0
	if base.B2i32(qz == iP)|base.B2i32(fz == iP) != 0 {
		goto fa
	}
	aB = dA
fb:
	qC = m.G1
	qD = m.G1
	if qD != 0 {
		goto fc
	}
	iR = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if aB&3 != 0 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dC&31 != 26 {
		goto k
	}
	if dC&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC & -131078
	iT = dC
	iU = iR
fd:
	qF = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	iV = iT
	iW = iU
	iX = base.B2i32(qF&64 == 0)
fe:
	if iX != 0 {
		goto ff
	}
	iY = 1
fg:
	if iY != 0 {
		goto fh
	}
fi:
	qI = m.G1
	if qI == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qS = m.G1
	if qS == 1 {
		v = K
		w = V
		x = fw
		y = dw
		z = P
		A = af
		B = c
		C = j
		D = ag
		E = 6
		goto b
	}
	cp = i4
	goto au
e4:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 24
	qg = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	qi = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	qm = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fy = qh
	dx = qm
	dy = qi
	dz = qj
	iM = qk
	iN = ql
	goto e5
A:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = i3
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = i0
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = i1
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = i2
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = fB
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 24
	i4 = 0
	goto z
e6:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	fz = qt
	goto e7
e8:
	qv = m.G0
	fA = qv - 16
	m.G0 = fA
	iO = 12
	qw = *(*int32)(unsafe.Add(a, uint32(fy+28)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw+iO)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx+328)))
	dA = qy
	dB = fA
	fB = fA + iO
	goto e9
fa:
	iQ = 1
	m.StepsLeft = b - 1
	qA = Fn4354(m, dA, dx, dy, iQ, dz, fB)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == iQ {
		i0 = dA
		i1 = dy
		i2 = dz
		i3 = 0
		goto A
	}
	aB = qA
	goto fb
fc:
	iV = dy
	iW = dz
	iX = dx
	goto fe
k:
	dD = int32(uint32(iR-12) >> 2)
	fC = 127
	qE = base.B2i32(uint32(dD) < uint32(fC))
	if uint32(dD) < uint32(fC) {
		goto fk
	}
	iS = fC
fl:
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = iS<<19 | 1610612736
	iT = qE
	iU = dD
	goto fd
fk:
	iS = dD
	goto fl
ff:
	iY = qC
	goto fg
fh:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(fz == 1) != 0 {
		goto fm
	}
fn:
	goto fi
fm:
	m.StepsLeft = b - 1
	Fn4355(m, aB)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	qH = m.G1
	if qH == iZ {
		i0 = aB
		i1 = iV
		i2 = iW
		i3 = iZ
		goto A
	}
	goto fn
fj:
	m.G0 = dB + 16
	i4 = aB
	goto z
av:
	i5 = cp + 20
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = cp + 12
	*(*int64)(unsafe.Add(a, uint32(i6))) = 4294967296
	dE = i6
	dF = i5
	goto aw
ax:
	i7 = 1
	m.StepsLeft = b - 1
	qV = Fn4430(m, i7, 4)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == i7 {
		v = K
		w = V
		x = cp
		y = dE
		z = dF
		A = af
		B = c
		C = j
		D = ag
		E = 7
		goto b
	}
	fD = qV
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	*(*int32)(unsafe.Add(a, uint32(dF))) = fD
	goto aA
aC:
	i9 = aC + 12
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if qZ&32 != 0 {
		goto fo
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(K+20)))
	ja = q0
fp:
	fE = *(*int32)(unsafe.Add(a, uint32(ja+V<<2)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = fE
	cq = fE
	dI = base.B2i32(fE == 0)
	dJ = i9
	goto aD
fo:
	ja = K + 12
	goto fp
aE:
	if dI != 0 {
		dK = dI
		goto l
	}
	fF = cq & 3
	if fF != 0 {
		dK = fF
		goto l
	}
	fG = fF
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4361(m, aC, cq)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		v = cq
		w = fG
		x = aC
		y = dJ
		z = dG
		A = af
		B = c
		C = dH
		D = ag
		E = 8
		goto b
	}
	goto aH
aI:
	q5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	jb = q5&-4161537 | 32768
	*(*int32)(unsafe.Add(a, uint32(aC))) = jb
	l = jb
	n = dK
	h = aC
	o = dJ
	p = dG
	q = af
	i = c
	r = dH
	s = d
	t = ag
	goto a
aK:
	jd = dL - 1
	je = 0
	jf = je - dL
	if uint32(jf) < uint32(ah) {
		goto fq
	}
	jg = jf
fr:
	if ah < 0 {
		goto fs
	}
	cr = ah
ft:
	if cr <= 0 {
		goto fu
	}
	jh = je
fv:
	ji = cr >> 31
	jj = cr ^ ji
	fI = jj - ji
	q7 = base.I32_div_s(jd+fI, fI)
	fJ = fI
	fK = jj
	bL = cr
	k = q7
	bM = jh + fH
	goto aL
fq:
	jg = ah
	goto fr
fs:
	cr = jg
	goto ft
fu:
	jh = jd
	goto fv
aM:
	m.StepsLeft = b - 1
	q9 = Fn2958(m, dM, k)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		v = bj
		w = fJ
		x = fK
		y = bL
		z = dM
		A = k
		B = c
		C = ah
		D = bM
		E = 9
		goto b
	}
	g = q9
	goto aN
aO:
	jk = *(*int32)(unsafe.Add(a, uint32(g)))
	dN = jk
	dO = base.B2i32(jk&8192 == 0)
	goto aP
aQ:
	if dO != 0 {
		cu = bj
		jA = dN
		dW = bL
		fT = dO
		fU = ah
		dX = bM
		goto a7
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if rd&32 != 0 {
		goto fw
	}
	re = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	jl = re
fx:
	dP = jl
	dQ = base.B2i32(k <= 0)
	goto aR
fw:
	jl = bj + 12
	goto fx
aS:
	if dQ != 0 {
		jy = dP
		dV = dN
		fP = bL
		fQ = dQ
		fR = ah
		fS = bM
		goto a5
	}
	jm = 2
	jn = g + 12
	jo = k
	jp = bM<<(uint(jm)%32) + dP
	dR = bL << (uint(jm) % 32)
	goto aT
aV:
	fL = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fL
	bN = fL
	dT = base.B2i32(fL == 0)
	goto aW
aX:
	if dT != 0 {
		dU = dT
		goto m
	}
	fM = bN & 3
	if fM != 0 {
		dU = fM
		goto m
	}
	fN = fM
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4361(m, g, bN)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		v = bN
		w = cs
		x = g
		y = dS
		z = ct
		A = k
		B = c
		C = dR
		D = fN
		E = 10
		goto b
	}
	goto a0
a1:
	js = ct + dR
	jt = cs + 4
	fO = dS - 1
	if fO != 0 {
		jq = bN
		cs = jt
		dS = fO
		ct = js
		jr = dU
		goto aU
	}
	ju = jt
	jv = fO
	jw = js
	goto a2
a3:
	rm = *(*int32)(unsafe.Add(a, uint32(g)))
	jx = rm
	goto a4
a6:
	jz = dV&-4161537 | k<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = jz
	l = jz
	n = dV
	h = g
	o = fP
	p = fQ
	q = k
	i = c
	r = fR
	s = d
	t = fS
	goto a
a8:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+1)))
	if rp&32 != 0 {
		goto fy
	}
	rq = *(*int32)(unsafe.Add(a, uint32(cu+20)))
	jB = rq
fz:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	dY = jB
	dZ = base.B2i32(k <= 0)
	goto a9
fy:
	jB = cu + 12
	goto fz
ba:
	if dZ != 0 {
		jN = dY
		d4 = dZ
		d5 = dW
		d6 = fT
		d7 = fU
		d8 = dX
		goto bl
	}
	jC = 2
	rs = *(*int32)(unsafe.Add(a, uint32(g+20)))
	jD = rs
	jE = k
	jF = dX<<(uint(jC)%32) + dY
	d0 = dW << (uint(jC) % 32)
	goto bb
bd:
	fV = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = fV
	bO = fV
	d2 = base.B2i32(fV == 0)
	goto be
bf:
	if d2 != 0 {
		d3 = d2
		goto n
	}
	fW = bO & 3
	if fW != 0 {
		d3 = fW
		goto n
	}
	fX = fW
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4361(m, g, bO)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		v = bO
		w = cv
		x = g
		y = d1
		z = cw
		A = k
		B = c
		C = d0
		D = fX
		E = 11
		goto b
	}
	goto bi
bj:
	jI = cw + d0
	jJ = cv + 4
	fY = d1 - 1
	if fY != 0 {
		jG = bO
		cv = jJ
		d1 = fY
		cw = jI
		jH = d3
		goto bc
	}
	jK = jJ
	jL = fY
	jM = jI
	goto bk
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	jO = *(*int32)(unsafe.Add(a, uint32(g)))
	if jO&8192 == 0 {
		jQ = g + 12
		*(*int32)(unsafe.Add(a, uint32(jQ))) = k
		l = jQ
		n = d4
		h = g
		o = d5
		p = d6
		q = k
		i = c
		r = d7
		s = d
		t = d8
		goto a
	}
	jP = jO&-4161537 | k<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = jP
	l = jP
	n = d4
	h = g
	o = d5
	p = d6
	q = k
	i = c
	r = d7
	s = d
	t = d8
	goto a
bo:
	m.StepsLeft = b - 1
	rA = Fn5792(m, d9)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		v = bk
		w = d9
		x = fZ
		y = bP
		z = f0
		A = bQ
		B = c
		C = bR
		D = bS
		E = 12
		goto b
	}
	ai = rA
	goto bp
bq:
	jR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if jR&8192 != 0 {
		goto fA
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	rE = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	bT = rD
	bU = rE
fB:
	f1 = 2
	if bU == 0 {
		l = bU
		n = ai
		h = f1
		o = bP
		p = bT
		q = bQ
		i = c
		r = bR
		s = d
		t = bS
		goto a
	}
	if ai < 0 {
		goto fC
	}
	rG = base.B2i32(bU <= ai)
	if bU <= ai {
		l = rG
		n = ai
		h = f1
		o = bP
		p = bT
		q = bQ
		i = c
		r = bR
		s = d
		t = bS
		goto a
	}
	f2 = ai
fD:
	jS = bT + f2<<2
	rH = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = jS
	jU = f2
	jV = rH
	jW = bT
	goto br
fA:
	bT = bk + 12
	bU = int32(uint32(jR)>>15) & 127
	goto fB
fC:
	ea = bU + ai
	rF = base.B2i32(0 <= ea)
	if 0 <= ea {
		f2 = ea
		goto fD
	}
	l = rF
	n = ea
	h = f1
	o = bP
	p = bT
	q = bQ
	i = c
	r = bR
	s = d
	t = bS
	goto a
bs:
	m.G0 = i + 32
	m.StepsLeft = b
	return h
bu:
	rK = *(*int32)(unsafe.Add(a, _consts[27]))
	f3 = rK
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3887(m, f3, 16835752, 0)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		v = f3
		w = jY
		x = jZ
		y = j0
		z = j1
		A = j2
		B = j3
		C = j4
		D = j6
		E = 13
		goto b
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fc, fd, fe, ff, fg, n, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, R, d, ap, c, k, g, s, e, t, z, bb int32
	var bc, bd, be, fv, fw, fx, fy, fz, fA, fB, aq, fC, cl, fD, fE, aa int32
	var bf, fF, cm, fG, cn, bg, j, h, f, I, fH, co, cp, cq, cr, J int32
	var S, bh, cs, ar, ct, cu, bi, cv, cw, cx, cy, cz, bj, cA, cB, cC int32
	var cD, cE, bk, cF, cG, fI, fJ, cH, cI, cJ, A, p, bl, u, fK, cK int32
	var T, cL, cM, cN, ab, cO, cP, bm, ac, fL, as, fM, cQ, fN, fO, cR int32
	var fP, fQ, cS, fR, fS, bn, cT, at, cU, fT, fU, cV, cW, au, cX, fV int32
	var bo, cY, cZ, c0, fW, c1, i, B, fX, bp, c2, fY, c3, v, ad, ae int32
	var bq, c4, c5, c6, c7, c8, br, c9, av, da, fZ, bs, bt, K, db, f0 int32
	var aw, dc, dd, f1, de, f2, df, f3, dg, ax, bu, dh, di, dj, dk, f4 int32
	var dl, f5, dm, ay, dn, az, do, dp, bv, dq, dr, ds, q, af, bw, bx int32
	var dt, du, by, U, ag, dv, dw, bz, dx, dy, dz, bA, aA, L, V, dA int32
	var dB, dC, bB, bC, N, aB, dD, W, aC, bD, dE, f6, dF, bE, dG, dH int32
	var dI, bF, dJ, F, dK, dL, dM, dN, dO, dP, dQ, bG, w, O, bH, f7 int32
	var f8, aD, f9, bI, aE, aF, dR, aG, aH, aI, bJ, bK, aJ, bL, ga, dS int32
	var gb, gc, gd, ge, gf, dT, gg, gh, bM, dU, gi, gj, gk, gl, gm, gn int32
	var gp, dV, gq, gr, aK, gs, bN, bO, gt, dW, gu, gv, gw, gx, gy, gz int32
	var gA, gB, dX, gC, gD, gE, dY, gF, gG, bP, dZ, bQ, aL, gH, d0, gI int32
	var gJ, gK, gL, gM, d1, gN, gO, bR, d2, gP, gQ, gR, gS, gT, gU, gV int32
	var d3, gW, gX, aM, gY, bS, bT, gZ, d4, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, d5, g8, g9, ha, hb, hc, bU, bV, bW, hd, d6, x, C, D, E int32
	var he, hf, d7, ah, hg, d8, d9, aN, ea, bX, eb, ec, ed, bY, ee, ef int32
	var eg, eh, aO, aP, aQ, bZ, aR, ei, ej, hh, ek, el, b0, hi, em, en int32
	var b1, b2, eo, aS, ep, hj, eq, aT, aU, hk, er, hl, es, b3, b4, X int32
	var b5, hm, et, hn, eu, l, G, r, ho, ev, ew, aV, ex, ey, P, ez int32
	var eA, H, ai, aW, eB, eC, eD, eE, eF, eG, eH, b6, eI, aX, eJ, eK int32
	var eL, eM, eN, aj, ak, al, Y, am, hp, eO, aY, eP, aZ, eQ, a0, a1 int32
	var hq, hr, eR, eS, eT, b7, eU, a2, a3, hs, ht, eV, eW, eX, eY, a4 int32
	var eZ, a5, a6, hu, hv, e0, e1, e2, e3, a7, a8, hw, hx, e4, e5, e6 int32
	var an, Q, hy, Z, hz, b8, b9, ca, cb, cc, cd, ce, cf, cg, hA, hB int32
	var hC, hD, hE, hF, o, hG, hH, hI int32
	var hJ, e7, hK, e8, hL, e9, fa, ch, ci, hM, cj, fb, a9, hN, ck, hO int64
	var ao, hP, ba int64
	_, _, _, _ = f4, f5, hf, hg
	y = 0
	fc = m.G1
	if fc == 2 {
		goto C
	}
	R = l0
	d = l1
	ap = l2
	c = l3
	k = l4
	g = l5
	s = l6
	e = l7
	t = y
	z = y
	bb = y
	bc = y
	bd = y
	be = y
D:
	fv = m.G1
	if fv == 2 {
		goto E
	}
	aq = y
F:
	fC = m.G1
	cl = 0
	if base.B2i32(fC == cl)|base.B2i32(aq == cl) != 0 {
		goto G
	}
H:
	fE = m.G1
	if fE == 0 {
		goto I
	}
	bg = ap
	j = bb
	h = bc
	f = bd
	I = be
J:
	fH = m.G1
	if fH == 0 {
		goto K
	}
	bJ = R
	bK = bg
	aJ = t
	bL = z
L:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aq == 1) != 0 {
		goto M
	}
N:
	gG = m.G1
	if gG == 0 {
		goto O
	}
	bP = bJ
	dZ = bK
	bQ = aJ
	aL = bL
P:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(aq == 2) != 0 {
		goto Q
	}
R:
	hc = m.G1
	if hc == 0 {
		goto S
	}
	bU = bP
	bV = bQ
	bW = aL
p:
	hd = m.G1
	if hd != 0 {
		goto T
	}
	d6 = f << 1
U:
	x = d6
	C = d
	D = bV
	E = bW
a:
	he = m.G1
	if he == 0 {
		goto V
	}
	b3 = C
	b4 = D
	X = E
	b5 = I
q:
	hm = m.G1
	if hm == 0 {
		goto W
	}
	eu = b5
X:
	l = X
	G = j
	r = eu
b:
	ho = m.G1
	if ho == 0 {
		goto Y
	}
	eN = G
Z:
	aj = l
	ak = eN
	al = h
	Y = f
	am = r
e:
	hp = m.G1
	if hp == 0 {
		goto aa
	}
	an = al
	Q = Y
f:
	hy = m.G1
	if hy == 0 {
		goto ab
	}
	Z = Q
d:
	hz = m.G1
	if hz == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 56
	fg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	fi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(n)+24))
	fn = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(n)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(n)+44))
	fs = *(*int32)(unsafe.Add(a, uint32(n)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+52))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = fh
	d = fu
	ap = fi
	c = fj
	k = fk
	g = fl
	s = fm
	e = fn
	t = fo
	z = fp
	bb = fq
	bc = fr
	bd = fs
	be = ft
	goto D
h:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = cg
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = cb
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = cd
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = cf
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 56
	m.StepsLeft = b
	return 0
E:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	aq = fB
	goto F
G:
	m.StepsLeft = b - 1
	Fn3170(m, k, g, s, e, 1267)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		b8 = R
		b9 = ap
		ca = t
		cb = z
		cc = bb
		cd = bc
		ce = bd
		cf = be
		cg = 0
		goto h
	}
	goto H
I:
	aa = ap << 2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = d + aa
	fF = base.B2i32(uint32(bf) <= uint32(d))
	if uint32(bf) <= uint32(d) {
		goto ae
	}
	cm = aa - 4
	fG = *(*int32)(unsafe.Add(a, uint32(cm+d)))
	if fG == 0 {
		aa = cm
		goto ad
	}
ae:
	if aa != 0 {
		goto af
	}
	cn = 0
ag:
	bg = e & 1024
	j = bf
	h = aa
	f = cn
	I = fF
	goto J
af:
	cn = R
	goto ag
K:
	if bg != 0 {
		goto r
	}
	if f == 0 {
		goto ah
	}
	cr = 0
	if base.B2i32(s == cr)&base.B2i32(k == 1) == cr {
		goto ai
	}
	J = e & 112
	if g == 1 {
		S = y
		goto s
	}
	if J == 64 {
		S = y
		goto s
	}
	S = int32(uint32(e&16) >> 4)
s:
	bh = 0
	if base.B2i32(e&128 != bh)&base.B2i32(f <= bh) == bh {
		goto aj
	}
	switch g - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		A = J
	case 3:
		goto am
	}
c:
	if s != 0 {
		goto i
	}
	if e&3 != 2 {
		goto i
	}
	if A == 16 {
		goto i
	}
	p = k * g
	bl = 0
	if h == bl {
		T = bl
		goto j
	}
	u = h
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d+u-1))))
	if fK != 0 {
		goto ao
	}
	cK = u - 1
	if cK != 0 {
		u = cK
		goto an
	}
	T = 0
j:
	cL = p - T
	if cL != 0 {
		goto ap
	}
aq:
	cM = T
	cN = bl
	ab = 1
ar:
	if e&128 == 0 {
		an = ab
		Q = f
		goto f
	}
	if 0 <= f {
		an = ab
		Q = f
		goto f
	}
	if p == 0 {
		goto as
	}
	cO = p & 3
	cP = 0
	if uint32(p) < 4 {
		cT = cP
		goto t
	}
	bm = cP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = c + bm
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	as = -1
	fM = fL ^ as
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fM)
	cQ = ac + 1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	fO = fN ^ as
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(fO)
	cR = ac + 2
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	fQ = fP ^ as
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(fQ)
	cS = ac + 3
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	fS = fR ^ as
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(fS)
	bn = bm + 4
	if p&-4 != bn {
		bm = bn
		goto at
	}
	if cO != 0 {
		cT = bn
		goto t
	}
au:
	au = c
	cX = p
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bo = fV + 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bo)
	if bo == bo&255 {
		an = ab
		Q = f
		goto f
	}
	cY = 1
	cZ = cX - cY
	if cZ != 0 {
		au = au + cY
		cX = cZ
		goto av
	}
as:
	if cN == 0 {
		an = ab
		Q = f
		goto f
	}
	c0 = cM
aw:
	if p != c0-1 {
		goto k
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if fW == 1 {
		Z = f
		goto d
	}
k:
	m.StepsLeft = b
	return f << 1
ax:
	bJ = fX
	bK = A
	aJ = B
	bL = i
	goto L
r:
	ax = k * g
	if ax == 0 {
		goto ay
	}
	if h == 0 {
		goto az
	}
	if uint32(ax+c) <= uint32(c) {
		x = R
		C = d
		D = t
		E = z
		goto a
	}
	if I != 0 {
		x = R
		C = d
		D = t
		E = z
		goto a
	}
	f4 = base.B2i32(e&112 == 16)
	if e&112 == 16 {
		goto aA
	}
	dl = 0
aB:
	f5 = base.B2i32(e&3 == 1)
	if e&3 == 1 {
		goto aC
	}
	dm = g
aD:
	ay = s & 7
	dn = 0
	az = g - int32(uint32(s)>>3) - base.B2i32(ay != dn)
	do = 1
	dp = (k - do) * g
	if e&3 == 1 {
		goto aE
	}
	bv = dp
aF:
	if e&3 == 1 {
		goto aG
	}
	dq = 0
aH:
	dr = 8 - ay
	if ay != 0 {
		goto aI
	}
	ds = 0
aJ:
	fa = base.I64_extend_i32_u(ds)
	if e&112 == 16 {
		goto aK
	}
	q = 1
aL:
	af = c + dq
	bw = d
	bx = 0
	dt = t
	ch = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = af + dl
	if az != 0 {
		goto aN
	}
	aA = du
	L = bw
	V = bx
	dA = dt
	a9 = ch
aO:
	if ay != 0 {
		goto aP
	}
	bC = aA
	N = L
	aB = V
	dD = dA
	ao = a9
	W = az
aQ:
	if uint32(g) <= uint32(W) {
		w = dD
		goto u
	}
	aC = (g - W) & 7
	if aC == 0 {
		goto aR
	}
	bD = bC
	dE = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(f6)
	dF = bD + q
	bE = dE - 1
	if bE != 0 {
		bD = dF
		dE = bE
		goto aS
	}
	dG = dF
	dH = bE
	dI = aC + W
aT:
	if 4294967288 < uint32(W-g) {
		w = dH
		goto u
	}
	bF = dG
	dJ = g - dI
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(F)
	dK = bF + q
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(F)
	dL = dK + q
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(F)
	dM = dL + q
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(F)
	dN = dM + q
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(F)
	dO = dN + q
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(F)
	dP = dO + q
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(F)
	dQ = dP + q
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(F)
	bG = dJ - 8
	if bG != 0 {
		bF = dQ + q
		dJ = bG
		goto aU
	}
	w = bG
u:
	O = base.B2i32(af != bv+c)
	if af != bv+c {
		af = af + dm
		bw = N
		bx = aB
		dt = w
		ch = ao
		goto aM
	}
	if uint32(j) <= uint32(N) {
		ba = ao
		bH = N
		goto v
	}
	if -33 < aB-65 {
		ba = ao
		bH = N
		goto v
	}
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	ba = hP<<(uint(base.I64_extend_i32_u(aB))%64) | ao
	bH = N + 4
v:
	if base.B2i32(bH == j)&base.B2i32(uint64(ba) < 2) == 0 {
		goto aV
	}
	if ba != 1 {
		goto aW
	}
	f7 = base.B2i32(e&128 == 0)
	if e&128 == 0 {
		bU = f7
		bV = w
		bW = O
		goto p
	}
	f8 = base.B2i32(0 <= f)
	if 0 <= f {
		bU = f8
		bV = w
		bW = O
		goto p
	}
	if I != 0 {
		aE = d
		goto w
	}
	aD = d
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if f9 != 0 {
		aE = aD
		goto w
	}
	bI = aD + 4
	if uint32(bI) < uint32(j) {
		aD = bI
		goto aX
	}
	aE = bI
w:
	if h != aE-d+4 {
		aG = d
		aH = w
		aI = O
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	dR = base.B2i32((aF-1)&aF == 0)
	if (aF-1)&aF == 0 {
		x = -1
		C = dR
		D = w
		E = O
		goto a
	}
	aG = dR
	aH = w
	aI = O
l:
	x = -2
	C = aG
	D = aH
	E = aI
	goto a
ah:
	co = 0
	cp = k * g
	if cp == co {
		Z = co
		goto d
	}
	cq = 0
	base.MemoryFill(m, c, cq, cp)
	m.StepsLeft = b
	return cq
ai:
	A = e & 112
	goto c
aj:
	switch g - 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
		A = J
		goto c
	case 3:
	}
	if c&3 != 0 {
		A = J
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = 16711935
	if S != 0 {
		goto a0
	}
	cw = bi
a1:
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)) % 32)
aZ:
	if c&1 != 0 {
		A = J
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = 8
	if S != 0 {
		goto a2
	}
	cu = ar
a3:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cu)
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)|base.B2i32(65535 < uint32(ar))) % 32)
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cs)
	m.StepsLeft = b
	return f << (uint(base.B2i32(4 < h)|base.B2i32(255 < uint32(cs))) % 32)
a2:
	cu = ar<<(uint(ct)%32) | int32(uint32(ar&65280)>>(uint(ct)%32))
	goto a3
a0:
	cw = base.I32_rotr(bi&cv, int32(8)) | base.I32_rotr(bi, int32(24))&cv
	goto a1
am:
	if c&3 != 0 {
		A = J
		goto c
	}
	hL = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e9 = 0 - hL
	bk = base.I32_wrap_i64(e9)
	cF = 16711935
	if S != 0 {
		goto a4
	}
	cG = bk
a5:
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if h != 8 {
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if fI != 1 {
		goto m
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if fJ != 0 {
		goto m
	}
	m.StepsLeft = b
	return -1
al:
	if c&1 != 0 {
		A = J
		goto c
	}
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e8 = 0 - hK
	bj = base.I32_wrap_i64(e8)
	cA = 8
	if S != 0 {
		goto a6
	}
	cB = bj
a7:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cB)
	cC = -2
	if uint64(e8) < 18446744073709486080 {
		goto a8
	}
	cD = -1
a9:
	if 4 < h {
		goto ba
	}
	cE = cD
bb:
	m.StepsLeft = b
	return cE
ak:
	hJ = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	e7 = 0 - hJ
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e7)
	cx = -2
	if uint64(e7) < 18446744073709551360 {
		goto bc
	}
	cy = -1
bd:
	if 4 < h {
		goto be
	}
	cz = cy
bf:
	m.StepsLeft = b
	return cz
bc:
	cy = cx
	goto bd
be:
	cz = cx
	goto bf
a6:
	cB = bj<<(uint(cA)%32) | int32(uint32(bj&65280)>>(uint(cA)%32))
	goto a7
a8:
	cD = cC
	goto a9
ba:
	cE = cC
	goto bb
a4:
	cG = base.I32_rotr(bk&cF, int32(8)) | base.I32_rotr(bk, int32(24))&cF
	goto a5
m:
	cH = -2
	if uint64(e9) < 18446744069414584320 {
		goto bg
	}
	cI = -1
bh:
	if 4 < h {
		goto bi
	}
	cJ = cI
bj:
	m.StepsLeft = b
	return cJ
bg:
	cI = cH
	goto bh
bi:
	cJ = cH
	goto bj
i:
	if s|(c|g)&3 != 0 {
		goto r
	}
	c1 = 2
	i = k * int32(uint32(g)>>(uint(c1)%32))
	B = h >> (uint(c1) % 32)
	if uint32(B) <= uint32(i) {
		goto bk
	}
	fY = base.B2i32(1073741824 <= uint32(i))
	if 1073741824 <= uint32(i) {
		bP = fY
		dZ = A
		bQ = B
		aL = i
		goto P
	}
	if i == 0 {
		goto bl
	}
	c3 = i << 2
	if c3 != 0 {
		goto bm
	}
bn:
	v = 1
n:
	if e&128 == 0 {
		l = i
		G = j
		r = v
		goto b
	}
	if 0 <= f {
		l = i
		G = j
		r = v
		goto b
	}
	if i != 0 {
		goto bo
	}
bp:
	if uint32(B) <= uint32(i) {
		l = i
		G = j
		r = v
		goto b
	}
	b3 = d
	b4 = B
	X = i
	b5 = v
	goto q
t:
	at = c + cT
	cU = cO
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	fU = fT ^ -1
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(fU)
	cV = 1
	cW = cU - cV
	if cW != 0 {
		at = at + cV
		cU = cW
		goto bq
	}
	goto au
br:
	if e&128 == 0 {
		goto k
	}
	if f < 0 {
		c0 = u
		goto aw
	}
	goto k
bs:
	if p == 0 {
		goto br
	}
	if p != 0 {
		goto bt
	}
bu:
	cM = u
	cN = 1
	ab = 0
	goto ar
ao:
	if uint32(p) < uint32(u) {
		goto bs
	}
	if u == 0 {
		T = u
		goto j
	}
	base.MemoryCopy(m, c, d, u)
	T = u
	goto j
ap:
	base.MemoryFill(m, T+c, int32(0), cL)
	goto aq
bt:
	base.MemoryCopy(m, c, d, p)
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - c4
	c7 = ae + 1
	if uint32(i) <= uint32(c7) {
		l = i
		G = j
		r = v
		goto b
	}
	c8 = i - ae
	br = c8 - 2
	if (c8-1)&3 != 0 {
		goto bw
	}
	bt = c7
bx:
	if uint32(br) < 3 {
		l = i
		G = br
		r = v
		goto b
	}
	K = c + bt<<2
	db = i - bt
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f0 ^ aw
	dc = 4
	dd = K + dc
	f1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = f1 ^ aw
	de = K + 8
	f2 = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = f2 ^ aw
	df = K + 12
	f3 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = f3 ^ aw
	dg = db - dc
	if dg != 0 {
		K = K + 16
		db = dg
		goto by
	}
	l = i
	G = br
	r = v
	goto b
bl:
	c6 = 0
	if base.B2i32(e&128 != c6)&base.B2i32(f < c6) != 0 {
		b3 = d
		b4 = B
		X = i
		b5 = I
		goto q
	}
	aj = i
	ak = base.B2i32(e&80 == 16)
	al = h
	Y = f
	am = 1
	goto e
bk:
	fX = base.B2i32(1073741824 <= uint32(B))
	if 1073741824 <= uint32(B) {
		goto ax
	}
	if h == 0 {
		goto x
	}
	if h == 0 {
		goto x
	}
	base.MemoryCopy(m, c, d, h)
x:
	bp = 0
	if B == i {
		v = bp
		goto n
	}
	c2 = i<<2 - h
	if c2 == 0 {
		v = bp
		goto n
	}
	base.MemoryFill(m, c+h, int32(0), c2)
	v = bp
	goto n
bm:
	base.MemoryCopy(m, c, d, c3)
	goto bn
bo:
	ad = c
	ae = 0
	bq = i + 3
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c4 != 0 {
		goto bv
	}
	c5 = ae + 1
	if i != c5 {
		ad = ad + 4
		ae = c5
		bq = bq + 3
		goto bz
	}
	goto bp
bw:
	c9 = 0
	av = ad + 4
	da = c9
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = fZ ^ -1
	bs = da - 1
	if c9-bq&3 != bs {
		av = av + 4
		da = bs
		goto bA
	}
	bt = ae - bs + 1
	goto bx
ay:
	bu = 0
	if base.B2i32(e&128 != bu)&base.B2i32(f < bu) == bu {
		goto bB
	}
	if h != 4 {
		aG = d
		aH = t
		aI = z
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	di = base.B2i32(dh != 1)
	if dh != 1 {
		aG = di
		aH = t
		aI = z
		goto l
	}
	x = -1
	C = di
	D = t
	E = z
	goto a
bB:
	x = f << 1
	C = d
	D = t
	E = z
	goto a
az:
	dj = 0
	if ax == dj {
		Z = dj
		goto d
	}
	dk = 0
	base.MemoryFill(m, c, dk, ax)
	m.StepsLeft = b
	return dk
aA:
	dl = g - 1
	goto aB
aC:
	dm = 0 - g
	goto aD
aE:
	bv = dn
	goto aF
aG:
	dq = dp
	goto aH
aI:
	ds = dr
	goto aJ
aK:
	q = -1
	goto aL
aN:
	by = du
	U = bw
	ag = bx
	dv = az
	ci = ch
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(U) {
		goto y
	}
	if -33 < ag-65 {
		goto y
	}
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	bz = U + 4
	cj = hM<<(uint(base.I64_extend_i32_u(ag))%64) | ci
	dx = ag + 32
bD:
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cj)
	dy = by + q
	dz = dx - 8
	fb = int64(uint64(cj) >> 8)
	bA = dv - 1
	if bA != 0 {
		by = dy
		U = bz
		ag = dz
		dv = bA
		ci = fb
		goto bC
	}
	aA = dy
	L = bz
	V = dz
	dA = bA
	a9 = fb
	goto aO
y:
	if U == j {
		goto bE
	}
	dw = ag
bF:
	bz = U
	cj = ci
	dx = dw
	goto bD
bE:
	dw = 64
	goto bF
aP:
	if uint32(j) <= uint32(L) {
		goto z
	}
	if -33 < V-65 {
		goto z
	}
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	dC = L + 4
	ck = hN<<(uint(base.I64_extend_i32_u(V))%64) | a9
	bB = V + 32
bG:
	hO = ck & (int64(-1)<<(uint(fa)%64) ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(hO)
	bC = aA + q
	N = dC
	aB = bB - dr
	dD = bB
	ao = int64(uint64(ck) >> (uint(fa) % 64))
	W = az + do
	goto aQ
z:
	if L == j {
		goto bH
	}
	dB = V
bI:
	dC = L
	ck = a9
	bB = dB
	goto bG
bH:
	dB = 64
	goto bI
aR:
	dG = bC
	dH = aC
	dI = W
	goto aT
aV:
	x = f << 1
	C = d
	D = w
	E = O
	goto a
aW:
	x = f
	C = d
	D = w
	E = O
	goto a
M:
	dS = 0
	gb = m.G1
	if gb == 2 {
		goto bJ
	}
	bM = 4
	dU = dS
bK:
	gi = m.G1
	if gi == 2 {
		goto bL
	}
	dV = dS
bM:
	gq = m.G1
	if gq == 0 {
		goto bN
	}
	bN = bM
	bO = dU
bO:
	gt = m.G1
	dW = 0
	if base.B2i32(gt == dW)|base.B2i32(dV == dW) != 0 {
		goto bP
	}
bQ:
	gv = m.G1
	if gv == 0 {
		goto bR
	}
bS:
	dY = 1
	gF = m.G1
	if gF == dY {
		b8 = bJ
		b9 = bK
		ca = aJ
		cb = bL
		cc = j
		cd = h
		ce = f
		cf = I
		cg = dY
		goto h
	}
	goto N
bJ:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(dT)))
	gh = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bM = gg
	dU = gh
	goto bK
bT:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bN
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bO
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	goto bS
bL:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	dV = gp
	goto bM
bN:
	gr = m.G0
	aK = gr - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = bM
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	gs = *(*int32)(unsafe.Add(a, _consts[27]))
	bN = gs
	bO = aK
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn3887(m, bN, 16956367, bO)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bT
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	d0 = 0
	gI = m.G1
	if gI == 2 {
		goto bU
	}
	bR = 4
	d2 = d0
bV:
	gP = m.G1
	if gP == 2 {
		goto bW
	}
	d3 = d0
bX:
	gW = m.G1
	if gW == 0 {
		goto bY
	}
	bS = bR
	bT = d2
bZ:
	gZ = m.G1
	d4 = 0
	if base.B2i32(gZ == d4)|base.B2i32(d3 == d4) != 0 {
		goto b0
	}
b1:
	g1 = m.G1
	if g1 == 0 {
		goto b2
	}
b3:
	hb = m.G1
	if hb == 1 {
		b8 = bP
		b9 = dZ
		ca = bQ
		cb = aL
		cc = j
		cd = h
		ce = f
		cf = I
		cg = 2
		goto h
	}
	goto R
bU:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 8
	gM = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(d1)))
	gO = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	bR = gN
	d2 = gO
	goto bV
b4:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bS
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = bT
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 8
	goto b3
bW:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	d3 = gV
	goto bX
bY:
	gX = m.G0
	aM = gX - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	gY = *(*int32)(unsafe.Add(a, _consts[27]))
	bS = gY
	bT = aM
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn3887(m, bS, 16956367, bT)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto b4
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d6 = bU
	goto U
V:
	if k == 0 {
		goto o
	}
	if e&128 == 0 {
		goto o
	}
	if 0 <= x {
		goto o
	}
	hf = base.B2i32(e&112 == 16)
	if e&112 == 16 {
		goto b5
	}
	d7 = 0
b6:
	ah = 1
	hg = base.B2i32(e&3 == ah)
	if e&3 == ah {
		goto b7
	}
	d8 = g
b8:
	d9 = -1
	aN = s & 7
	ea = 8 - aN
	if aN != 0 {
		goto b9
	}
	bX = 0
ca:
	eb = int32(uint32(s) >> 3)
	ec = 0
	ed = base.B2i32(aN != ec)
	bY = g - eb - ed
	ee = 1
	ef = g * (k - ee)
	if e&3 == ah {
		goto cb
	}
	eg = ef
cc:
	if e&3 == ah {
		goto cd
	}
	eh = 0
ce:
	if e&112 == 16 {
		goto cf
	}
	aO = 1
cg:
	aP = ah
	aQ = c + eh
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = aQ + d7
	if bY == 0 {
		aT = bZ
		aU = aP
		goto A
	}
	if base.B2i32(eb+1 == g-ed) == 0 {
		goto ci
	}
	aS = bZ
	ep = aP
cj:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	eq = ep + (hj ^ 255)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(eq)
	aT = aS + aO
	aU = eq >> 8
A:
	if aN != 0 {
		goto ck
	}
	es = aU
cl:
	if aQ != eg+c {
		aP = es
		aQ = aQ + d8
		goto ch
	}
o:
	Z = x
	goto d
b5:
	d7 = g - 1
	goto b6
b7:
	d8 = 0 - g
	goto b8
b9:
	bX = int32(int64(d9<<(uint(ea)%32)) ^ int64(d9))
	goto ca
cb:
	eg = ec
	goto cc
cd:
	eh = ef
	goto ce
cf:
	aO = -1
	goto cg
ci:
	aR = bZ
	ei = aP
	ej = bY & -2
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ek = 255
	el = ei + (hh ^ ek)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(el)
	b0 = aR + aO
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	em = 8
	en = hi ^ ek + el>>(uint(em)%32)
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(en)
	b1 = en >> (uint(em) % 32)
	b2 = b0 + aO
	eo = ej - 2
	if eo != 0 {
		aR = b2
		ei = b1
		ej = eo
		goto cm
	}
	if bY&ee == 0 {
		aT = b2
		aU = b1
		goto A
	}
	aS = b2
	ep = b1
	goto cj
ck:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	er = aU + bX&(hk^-1)
	hl = bX & er
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(hl)
	es = er >> (uint(ea) % 32)
	goto cl
W:
	et = 1
	if X != b4-et {
		l = X
		G = j
		r = et
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b3+X<<2)))
	eu = base.B2i32(hn != 1)
	goto X
Y:
	ev = e & 80
	ew = 16
	aV = base.B2i32(ev == ew)
	if ev != ew {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	if l == 0 {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	ex = l & 3
	ey = 0
	if 4 <= uint32(l) {
		goto cn
	}
	eI = ey
co:
	aX = c + eI<<2
	eJ = ex
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	eL = 16711935
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.I32_rotr(eK&eL, int32(8)) | base.I32_rotr(eK, int32(24))&eL
	eM = eJ - 1
	if eM != 0 {
		aX = aX + 4
		eJ = eM
		goto cp
	}
	eN = aV
	goto Z
cn:
	P = c
	ez = ey
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(P)))
	H = 16711935
	ai = 8
	aW = 24
	*(*int32)(unsafe.Add(a, uint32(P))) = base.I32_rotr(eA&H, ai) | base.I32_rotr(eA, aW)&H
	eB = 4
	eC = P + eB
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = base.I32_rotr(eD&H, ai) | base.I32_rotr(eD, aW)&H
	eE = P + ai
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = base.I32_rotr(eF&H, ai) | base.I32_rotr(eF, aW)&H
	eG = P + 12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = base.I32_rotr(eH&H, ai) | base.I32_rotr(eH, aW)&H
	b6 = ez + eB
	if l&-4 != b6 {
		P = P + 16
		ez = b6
		goto cq
	}
	if ex == 0 {
		aj = l
		ak = aV
		al = h
		Y = f
		am = r
		goto e
	}
	eI = b6
	goto co
aa:
	eO = e & 1
	if k == 0 {
		goto g
	}
	if ak^base.B2i32(eO == 0) != 0 {
		goto g
	}
	if k != 1 {
		goto cr
	}
	a4 = c
cs:
	eZ = a4 + g - 4
	if uint32(eZ) <= uint32(a4) {
		goto g
	}
	a5 = a4
	a6 = eZ
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a5)))
	hv = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = hv
	*(*int32)(unsafe.Add(a, uint32(a6))) = hu
	e0 = 4
	e1 = a5 + e0
	e2 = a6 - e0
	if uint32(e1) < uint32(e2) {
		a5 = e1
		a6 = e2
		goto ct
	}
g:
	if eO == 0 {
		goto B
	}
	e3 = c + aj<<2 - 4
	if uint32(e3) <= uint32(c) {
		goto B
	}
	a7 = e3
	a8 = c
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	hx = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	*(*int32)(unsafe.Add(a, uint32(a7))) = hw
	e4 = 4
	e5 = a7 - e4
	e6 = a8 + e4
	if uint32(e6) < uint32(e5) {
		a7 = e5
		a8 = e6
		goto cu
	}
B:
	m.StepsLeft = b
	return Y << (uint(am) % 32)
cr:
	aY = c
	eP = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + g
	eQ = aZ - 4
	if uint32(aY) < uint32(eQ) {
		goto cw
	}
cx:
	b7 = g + aZ
	eU = b7 - 4
	if uint32(aZ) < uint32(eU) {
		goto cy
	}
cz:
	eY = eP + 2
	if k&-2 != eY {
		aY = b7
		eP = eY
		goto cv
	}
	if k&1 == 0 {
		goto g
	}
	a4 = b7
	goto cs
cw:
	a0 = aY
	a1 = eQ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(a0)))
	hr = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = hr
	*(*int32)(unsafe.Add(a, uint32(a1))) = hq
	eR = 4
	eS = a0 + eR
	eT = a1 - eR
	if uint32(eS) < uint32(eT) {
		a0 = eS
		a1 = eT
		goto cA
	}
	goto cx
cy:
	a2 = aZ
	a3 = eU
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(a2)))
	ht = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ht
	*(*int32)(unsafe.Add(a, uint32(a3))) = hs
	eV = 4
	eW = a2 + eV
	eX = a3 - eV
	if uint32(eW) < uint32(eX) {
		a2 = eW
		a3 = eX
		goto cB
	}
	goto cz
ab:
	if an != 0 {
		Z = Q
		goto d
	}
	m.StepsLeft = b
	return Q << 1
ac:
	m.StepsLeft = b
	return Z
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, mW, mX, mY, mZ, m0, I, m1, m2, m3, m4, m5, m6, m7, m8, m9 int32
	var na, nb, nc, r, a6, N, ha, ed, hb, Z, aa, ab, ac, ad, ae, nd int32
	var ne, nf, ng, nh, ni, nj, c, nk, nl, ee, nm, bU, q, nn, hc, hd int32
	var he, aH, af, no, hf, np, hg, bV, nq, nr, ns, nt, nu, ef, nv, nw int32
	var nx, bW, eg, hh, ny, nz, nA, nB, nC, nD, nE, hi, nF, nG, eh, nH int32
	var hj, hk, nI, nJ, hl, nK, nL, nM, nN, nO, nP, nQ, ei, nR, nS, nT int32
	var hm, nU, bX, nV, hn, nW, bY, nX, ej, nY, nZ, n0, n1, n2, ho, n3 int32
	var n4, bZ, hp, n5, n6, n7, n8, n9, oa, ob, hq, oc, hr, aw, hs, od int32
	var oe, of, ht, og, oh, ek, oi, hu, oj, ok, ol, om, on, oo, op, hv int32
	var oq, or, os, hw, hx, ot, a7, ou, ov, ow, b0, ox, oy, b1, an, oz int32
	var b2, oA, oB, oC, oD, oE, el, oF, oG, oH, O, hy, hz, oI, oJ, oK int32
	var oL, oM, oN, oO, hA, oP, hB, b3, em, hC, oQ, hD, hE, en, b4, oR int32
	var hF, eo, oS, hG, oT, oU, ep, oV, oW, oX, oY, hH, hI, aI, eq, oZ int32
	var hJ, o0, er, hK, o1, o2, o3, o4, o5, o6, o7, o8, o9, es, pa, pb int32
	var pc, a8, pd, b5, pe, b6, b7, hL, b8, et, eu, pf, pg, a9, ba, bb int32
	var bc, ph, pi, pj, hM, F, A, y, B, hN, ao, J, b9, hO, ca, pk int32
	var hP, cb, bd, pl, cc, pm, pn, cd, po, pp, pq, pr, hQ, P, ps, hR int32
	var pt, pu, ce, ax, aJ, pv, hS, pw, ev, px, py, pz, pA, pB, cf, pC int32
	var pD, pE, pF, cg, ew, hT, hU, pG, pH, pI, pJ, pK, pL, pM, hV, pN int32
	var pO, pP, ex, ey, pQ, hW, pR, pS, hX, pT, pU, pV, pW, pX, pY, pZ int32
	var ch, p0, p1, p2, hY, p3, ci, p4, cj, p5, p6, p7, hZ, ck, h0, p8 int32
	var p9, cl, qa, qb, qc, qd, qe, qf, h1, qg, qh, be, bf, qi, qj, qk int32
	var ql, qm, qn, qo, ez, qp, h2, qq, h3, h4, qr, qs, eA, qt, cm, qu int32
	var qv, eB, qw, qx, h5, qy, h6, qz, h7, h8, h9, qA, qB, qC, qD, qE int32
	var qF, ia, qG, qH, qI, eC, qJ, ib, qK, qL, aK, eD, aL, qM, qN, ic int32
	var qO, qP, eE, eF, id, ie, ig, ih, ii, cn, C, co, G, qQ, qR, qS int32
	var ag, qT, H, qU, ij, cp, bg, qV, cq, qW, qX, cr, qY, qZ, q0, ik int32
	var q1, il, im, in, cs, q2, ct, q3, eG, q4, q5, q6, q7, q8, bh, q9 int32
	var ra, rb, rc, rd, io, ap, ip, ah, ay, re, rf, rg, rh, ri, rj, rk int32
	var cu, rl, eH, rm, rn, ro, rp, rq, iq, cv, cw, ir, is, rr, it, eI int32
	var rs, rt, ru, rv, rw, cx, rx, ry, rz, rA, cy, eJ, iu, iv, rB, rC int32
	var rD, rE, rF, rG, rH, iw, rI, rJ, rK, eK, eL, rL, ix, rM, rN, iy int32
	var rO, rP, rQ, rR, rS, rT, rU, cz, rV, rW, rX, iz, rY, cA, rZ, cB int32
	var r0, r1, iA, r2, iB, iC, eM, r3, r4, eN, r5, r6, r7, r8, r9, sa int32
	var iD, sb, sc, bi, bj, sd, se, sf, sg, sh, si, sj, eO, sk, iE, sl int32
	var iF, iG, sm, sn, iH, so, eP, sp, sq, eQ, sr, ss, iI, st, su, iJ int32
	var iK, iL, sv, sw, sx, sy, sz, sA, iM, sB, sC, sD, sE, sF, eR, sG int32
	var eS, iN, iO, eT, sH, sI, iP, eU, eV, eW, sJ, sK, sL, sM, sN, sO int32
	var bk, sP, sQ, sR, sS, eX, eY, sT, sU, sV, sW, sX, sY, sZ, s0, eZ int32
	var s1, s2, s3, s4, s5, s6, s7, s8, iQ, s9, ta, tb, tc, td, te, tf int32
	var iR, tg, th, ti, tj, tk, tl, tm, aM, e0, tn, iS, iT, to, iU, iV int32
	var cC, cD, cE, tp, iW, tq, aN, tr, ts, tt, tu, tv, aO, tw, tx, ty int32
	var tz, tA, tB, X, iX, e1, iY, iZ, i0, tC, tD, tE, tF, tG, tH, tI int32
	var i1, tJ, tK, tL, tM, i2, i3, tN, e2, i4, e3, tO, i5, i6, cF, bl int32
	var e4, i7, tP, tQ, tR, e5, tS, i8, tT, tU, tV, tW, e6, i9, tX, tY int32
	var tZ, t0, t1, t2, t3, t4, t5, t6, aP, t7, t8, t9, ua, ub, uc, ja int32
	var e7, jb, jc, ud, jd, je, cG, bm, az, ue, uf, cH, ug, uh, jf, ui int32
	var uj, ai, bn, uk, jg, ul, cI, um, un, uo, up, uq, e8, ur, us, ut int32
	var Q, jh, ji, uu, uv, uw, ux, uy, uz, uA, jj, uB, jk, cJ, e9, jl int32
	var uC, jm, jn, fa, cK, uD, jo, fb, uE, jp, uF, uG, fc, uH, uI, uJ int32
	var uK, jq, jr, aQ, fd, uL, js, uM, fe, jt, uN, uO, uP, uQ, uR, uS int32
	var uT, uU, uV, ff, uW, uX, uY, bo, uZ, cL, u0, cM, ju, fg, cN, u1 int32
	var u2, u3, jv, u4, u5, jw, aA, bp, fh, u6, jx, u7, cO, bq, u8, jy int32
	var u9, fi, va, vb, vc, vd, ve, jz, vf, vg, jA, jB, vh, vi, vj, vk int32
	var vl, vm, vn, jC, vo, vp, cP, vq, fj, jD, vr, vs, fk, fl, cQ, vt int32
	var jE, vu, vv, fm, vw, jF, vx, vy, jG, cR, vz, vA, vB, vC, vD, vE int32
	var vF, jH, vG, vH, vI, fn, vJ, jI, cS, vK, vL, vM, vN, vO, vP, jJ int32
	var vQ, vR, br, bs, vS, vT, vU, vV, vW, vX, vY, fo, vZ, jK, v0, jL int32
	var jM, v1, v2, fp, v3, cT, v4, v5, fq, v6, v7, jN, v8, jO, v9, jP int32
	var jQ, jR, wa, wb, wc, wd, we, wf, jS, wg, wh, wi, fr, wj, jT, wk int32
	var s, bt, v, jU, aj, fs, ak, aq, ar, jV, as, wl, jW, wm, ft, bu int32
	var wn, jX, wo, fu, wp, wq, wr, ws, wt, jY, wu, wv, jZ, j0, ww, wx int32
	var wy, wz, wA, wB, wC, j1, wD, wE, cU, wF, fv, j2, wG, wH, fw, fx int32
	var cV, wI, j3, wJ, wK, fy, wL, j4, wM, wN, j5, cW, wO, wP, wQ, wR int32
	var wS, wT, wU, j6, wV, wW, wX, fz, wY, j7, u, wZ, j8, j9, bv, aR int32
	var R, w0, ka, w1, cX, w2, w3, w4, w5, w6, cY, w7, w8, w9, xa, cZ int32
	var fA, kb, kc, xb, xc, xd, xe, xf, xg, xh, kd, xi, xj, xk, fB, fC int32
	var xl, ke, xm, xn, kf, xo, xp, xq, xr, xs, xt, xu, c0, xv, xw, xx int32
	var kg, xy, c1, xz, kh, xA, c2, xB, fD, xC, xD, xE, xF, xG, ki, xH int32
	var xI, c3, kj, xJ, xK, xL, xM, xN, xO, xP, kk, xQ, kl, aB, km, xR int32
	var xS, xT, kn, xU, xV, fE, xW, ko, xX, xY, xZ, x0, x1, x2, x3, kp int32
	var x4, x5, x6, kq, x7, bw, x8, x9, ya, c4, yb, yc, c5, at, yd, c6 int32
	var ye, yf, yg, yh, yi, fF, yj, yk, yl, S, kr, ks, ym, yn, yo, yp int32
	var yq, yr, ys, kt, yt, ku, c7, fG, kv, yu, kw, kx, fH, c8, yv, ky int32
	var fI, yw, kz, yx, yy, fJ, yz, yA, yB, yC, kA, kB, aS, fK, yD, kC int32
	var yE, fL, kD, yF, yG, yH, yI, yJ, yK, yL, yM, yN, fM, yO, yP, yQ int32
	var bx, yR, c9, yS, da, db, kE, dc, fN, fO, yT, yU, dd, de, df, dg int32
	var yV, kF, kG, w, kH, x, D, kI, aT, t, aC, z, yW, yX, kJ, yY int32
	var kK, by, yZ, kL, y0, dh, y1, y2, y3, y4, y5, di, y6, y7, y8, y9 int32
	var dj, fP, kM, kN, za, zb, zc, zd, ze, zf, zg, kO, zh, zi, zj, fQ int32
	var fR, zk, kP, zl, zm, kQ, zn, zo, zp, zq, zr, zs, zt, dk, zu, zv int32
	var zw, kR, zx, dl, zy, kS, zz, bz, zA, fS, zB, zC, zD, zE, zF, kT int32
	var zG, zH, dm, kU, zI, zJ, zK, zL, zM, zN, zO, kV, zP, kW, aD, kX int32
	var zQ, zR, zS, kY, zT, zU, fT, zV, kZ, zW, zX, zY, zZ, z0, z1, z2 int32
	var k0, z3, z4, z5, k1, z6, bA, z7, z8, z9, k2, dn, k3, au, do, fU int32
	var Aa, dp, Ab, Ac, Ad, Ae, Af, fV, Ag, Ah, Ai, T, k4, k5, Aj, Ak int32
	var Al, Am, An, Ao, Ap, k6, Aq, k7, dq, fW, k8, Ar, k9, la, fX, dr int32
	var As, lb, fY, At, lc, Au, Av, fZ, Aw, Ax, Ay, Az, ld, le, aU, f0 int32
	var AA, lf, AB, f1, lg, AC, AD, AE, AF, AG, AH, AI, AJ, AK, f2, AL int32
	var AM, AN, bB, AO, ds, AP, dt, lh, li, du, f3, AQ, AR, AS, AT, lj int32
	var aE, dv, bC, AU, AV, dw, AW, lk, AX, dx, AY, AZ, A0, A1, A2, dy int32
	var A3, A4, A5, A6, aF, ll, lm, ln, A7, A8, A9, Ba, Bb, Bc, Bd, dz int32
	var Be, f4, dA, bD, f5, Bf, lo, lp, f6, dB, Bg, lq, f7, Bh, lr, Bi int32
	var Bj, f8, Bk, Bl, ls, Bm, lt, lu, lv, dC, Bn, Bo, bE, Bp, Bq, lw int32
	var Br, f9, Bs, ga, Bt, Bu, gb, gc, gd, ge, Bv, Bw, Bx, By, Bz, BA int32
	var dD, BB, BC, BD, BE, BF, BG, lx, aV, BH, ly, BI, BJ, lz, lA, bF int32
	var Y, BK, gf, BL, BM, BN, BO, BP, dE, BQ, BR, BS, BT, E, gg, gh int32
	var lB, BU, BV, BW, BX, BY, BZ, B0, bG, B1, bH, B2, B3, dF, dG, lC int32
	var lD, B4, lE, B5, B6, B7, lF, aW, B8, B9, Ca, lG, Cb, gi, Cc, aX int32
	var bI, Cd, Ce, Cf, lH, lI, Cg, Ch, gj, Ci, Cj, Ck, dH, dI, dJ, Cl int32
	var Cm, Cn, Co, Cp, Cq, dK, Cr, Cs, Ct, lJ, Cu, lK, Cv, dL, aY, bJ int32
	var Cw, Cx, bK, Cy, Cz, CA, gk, CB, CC, K, bL, CD, CE, CF, CG, dM int32
	var CH, lL, lM, CI, CJ, gl, dN, dO, CK, CL, CM, gm, CN, lN, lO, dP int32
	var aZ, CO, CP, CQ, av, CR, dQ, CS, CT, CU, CV, CW, gn, CX, CY, CZ int32
	var U, lP, lQ, C0, C1, C2, C3, C4, C5, C6, lR, C7, lS, dR, gp, lT int32
	var C8, lU, lV, gq, dS, C9, lW, gr, Da, lX, Db, Dc, gs, Dd, De, Df int32
	var Dg, lY, lZ, a0, gt, Dh, l3, Di, gu, l4, Dj, Dk, Dl, Dm, Dn, Do int32
	var Dp, Dq, Dr, gv, Ds, Dt, Du, bM, Dv, a1, Dw, Dx, dT, Dy, l5, dU int32
	var gw, Dz, l6, dV, gx, DA, DB, gy, gz, DC, dW, dX, dY, dZ, d0, DD int32
	var gA, DE, DF, DG, DH, DI, l7, DJ, DK, l8, l9, DL, DM, DN, DO, DP int32
	var DQ, DR, ma, DS, DT, gB, mb, gC, gD, DU, mc, DV, DW, DX, DY, DZ int32
	var D0, D1, D2, md, D3, D4, D5, D6, D7, D8, d1, D9, Ea, Eb, gE, me int32
	var gF, gG, gH, gI, Ec, Ed, Ee, d2, d3, Ef, Eg, Eh, Ei, Ej, Ek, gJ int32
	var El, Em, En, d4, gK, gL, Eo, Ep, Eq, Er, Es, Et, Eu, gM, Ev, mf int32
	var Ew, Ex, gN, Ey, mg, Ez, EA, mh, mi, EB, EC, ED, EE, EF, EG, gO int32
	var EH, EI, EJ, EK, EL, aG, gP, bN, a2, a3, a4, EM, EN, al, bO, EO int32
	var mj, EP, d5, EQ, ER, ES, ET, EU, gQ, EV, EW, EX, V, mk, ml, EY int32
	var EZ, E0, E1, E2, E3, E4, mm, E5, mn, d6, gR, mo, E6, mp, mq, gS int32
	var d7, E7, mr, gT, E8, ms, E9, Fa, gU, Fb, Fc, Fd, Fe, mt, mu, a5 int32
	var gV, Ff, mv, Fg, gW, mw, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, gX int32
	var Fq, Fr, Fs, bP, Ft, bQ, Fu, gY, d8, Fv, Fw, Fx, mx, Fy, Fz, my int32
	var am, d9, gZ, FA, FB, bR, FC, mz, FD, g0, FE, FF, FG, FH, FI, mA int32
	var FJ, FK, mB, mC, FL, FM, FN, FO, FP, FQ, FR, mD, FS, FT, ea, FU int32
	var g1, mE, FV, FW, g2, g3, eb, FX, mF, FY, FZ, g4, F0, mG, F1, F2 int32
	var mH, ec, F3, F4, F5, F6, F7, F8, F9, mI, Ga, Gb, Gc, g5, Gd, mJ int32
	var g6, Ge, Gf, Gg, Gh, Gi, Gj, mK, Gk, Gl, bS, bT, Gm, Gn, Go, Gp int32
	var Gq, Gr, Gs, g7, Gt, mL, Gu, mM, mN, Gv, Gw, mO, Gx, g8, Gy, Gz int32
	var g9, GA, GB, mP, GC, GD, mQ, mR, mS, GE, GF, GG, GH, GI, GJ, mT int32
	var GK, GL, GM, GN, GO, GP, GQ, GR, mU, mV, GS, d, e, f, g, h int32
	var i, j, k, l, n, o, p, GT, GU, GV, GW, GX, GY, L, GZ, G3 int32
	var G4 int32
	_, _ = ss, GB
	W = 0
	mW = m.G1
	if mW == 2 {
		goto ah
	}
	r = l0
	a6 = l1
	N = l2
	ha = W
	ed = W
	hb = W
	Z = W
	aa = W
	ab = W
	ac = W
	ad = W
	ae = W
ai:
	nd = m.G1
	if nd == 2 {
		goto aj
	}
	c = W
ak:
	nk = m.G1
	if nk == 0 {
		goto al
	}
	bU = ha
	q = hb
am:
	nn = m.G1
	if nn == 0 {
		goto an
	}
	aH = bU
	af = ed
ao:
	no = m.G1
	if af != 0 {
		goto ap
	}
	hf = 1
aq:
	if hf != 0 {
		goto ar
	}
	hn = a6
as:
	nW = m.G1
	if nW != 0 {
		goto at
	}
	bY = q + 4
au:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(c == 1) != 0 {
		goto av
	}
	a7 = bY
aw:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(c == 2) != 0 {
		goto ax
	}
ay:
	ow = m.G1
	if ow == 0 {
		goto az
	}
	b1 = a7
	an = aH
aA:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(c == 3) != 0 {
		goto aB
	}
	b5 = Z
aC:
	pe = m.G1
	if pe == 0 {
		goto aD
	}
	b8 = b1
	et = b5
	eu = aa
aE:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(c == 4) != 0 {
		goto aF
	}
aG:
	a9 = b8
	ba = an
	bb = et
	bc = eu
o:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(c == 5) != 0 {
		goto aH
	}
aI:
	pj = m.G1
	if pj == 0 {
		goto aJ
	}
	hM = ba
	F = bb
	A = ab
	y = ad
	B = ae
aK:
	hN = a9
	ao = N
	J = hM
	b9 = af
	hO = bc
	ca = ac
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = m.G1
	if pk == 0 {
		goto aM
	}
	cb = hN
	bd = hO
aN:
	pl = m.G1
	if pl == 0 {
		goto aO
	}
	cc = b9
aP:
	pm = m.G1
	if pm == 0 {
		goto aQ
	}
	cd = cb
aR:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(c == 6) != 0 {
		goto aS
	}
aT:
	pq = m.G1
	if pq == 0 {
		goto aU
	}
	hQ = cd
aV:
	P = hQ
aW:
	ps = m.G1
	if ps == 0 {
		goto aX
	}
	ce = cc
	ax = bd
	aJ = ca
aY:
	pv = m.G1
	if aJ != 0 {
		goto aZ
	}
	hS = 1
a0:
	if hS != 0 {
		goto a1
	}
	cj = ce
a2:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(c == 8) != 0 {
		goto a3
	}
	hZ = ax
a4:
	ck = cj
	h0 = hZ
a5:
	p8 = m.G1
	if p8 == 0 {
		goto a6
	}
	cl = h0
a7:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(c == 9) != 0 {
		goto a8
	}
	ib = ck
a9:
	qK = m.G1
	if qK == 0 {
		goto ba
	}
	ie = P
	ig = ib
	ih = cl
	ii = aJ
bb:
	cn = ie
	C = ig
	co = ih
	G = ii
F:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(c == 10) != 0 {
		goto bc
	}
	ag = cn
bd:
	qT = m.G1
	if qT != 0 {
		goto be
	}
	H = base.B2i32(ag&-5 == 2)
bf:
	qU = m.G1
	if qU == 0 {
		goto bg
	}
	cp = ao
	bg = J
bh:
	qV = m.G1
	if qV == 0 {
		goto bi
	}
	cq = cp
bj:
	qW = m.G1
	if qW == 0 {
		goto bk
	}
	cr = cq
bl:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(c == 11) != 0 {
		goto bm
	}
bn:
	q0 = m.G1
	if q0 == 0 {
		goto bo
	}
	il = cr
	im = bg
bp:
	in = il
	cs = im
bq:
	q2 = m.G1
	if q2 != 0 {
		goto br
	}
	ct = q + 4
bs:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(c == 12) != 0 {
		goto bt
	}
bu:
	eX = ct
	eY = cs
bv:
	sT = m.G1
	if base.B2i32(sT == 0)|base.B2i32(c == 13) != 0 {
		goto bw
	}
bx:
	tm = m.G1
	if tm == 0 {
		goto by
	}
	aM = eX
	e0 = eY
bz:
	tn = m.G1
	if tn == 0 {
		goto bA
	}
	iT = ag
bB:
	to = m.G1
	if to == 0 {
		goto bC
	}
	cC = iT
	cD = e0
	cE = F
bD:
	tp = m.G1
	if cE != 0 {
		goto bE
	}
	iW = 1
bF:
	if iW != 0 {
		goto bG
	}
bH:
	uc = m.G1
	if uc == 0 {
		goto bI
	}
	cG = cC
	bm = cD
	az = cE
bJ:
	ue = m.G1
	if ue == 0 {
		goto bK
	}
	cH = cG
bL:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(c == 15) != 0 {
		goto bM
	}
bN:
	jf = cH
bO:
	ui = m.G1
	if ui == 0 {
		goto bP
	}
	ai = jf
	bn = aM
bQ:
	uk = m.G1
	if bn != 0 {
		goto bR
	}
	jg = 1
bS:
	if jg == 0 {
		aA = ai
		bp = bn
		fh = bm
		goto G
	}
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(c == 16) != 0 {
		goto bT
	}
	cL = bn
bU:
	u0 = m.G1
	if u0 == 0 {
		goto bV
	}
	fg = cL
	cN = bm
bW:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(c == 17) != 0 {
		goto bX
	}
	jv = ai
bY:
	u4 = m.G1
	if u4 == 0 {
		goto bZ
	}
	jw = jv
b0:
	aA = jw
	bp = fg
	fh = cN
G:
	u6 = m.G1
	if u6 == 0 {
		goto b1
	}
	cO = r
	bq = fh
b2:
	u8 = m.G1
	if bq != 0 {
		goto b3
	}
	jy = 1
b4:
	if jy != 0 {
		goto b5
	}
	cS = bq
b6:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(c == 19) != 0 {
		goto b7
	}
	jT = cO
b8:
	wk = m.G1
	if wk == 0 {
		mV = aA
		goto b9
	}
	s = jT
	bt = aA
	v = bp
	jU = cS
	aj = C
	fs = az
	ak = H
	aq = A
	ar = G
	jV = y
	as = B
ca:
	wl = m.G1
	if wl == 0 {
		goto cb
	}
	ft = jU
	bu = jV
cc:
	wn = m.G1
	if bu != 0 {
		goto cd
	}
	jX = 1
ce:
	if jX != 0 {
		goto cf
	}
	u = bu
cg:
	wZ = m.G1
	if wZ == 0 {
		goto ch
	}
	bv = bt
	aR = ft
	R = fs
ci:
	w0 = m.G1
	if bv != 0 {
		goto cj
	}
	ka = 1
ck:
	if ka != 0 {
		goto cl
	}
	kh = bv
cm:
	xA = m.G1
	if xA != 0 {
		goto cn
	}
	c2 = q + 4
co:
	xB = m.G1
	if base.B2i32(xB == 0)|base.B2i32(c == 22) != 0 {
		goto cp
	}
	bw = c2
cq:
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(c == 23) != 0 {
		goto cr
	}
cs:
	ya = m.G1
	if ya == 0 {
		goto ct
	}
	c5 = bw
	at = aR
cu:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(c == 24) != 0 {
		goto cv
	}
	c9 = aj
cw:
	yS = m.G1
	if yS == 0 {
		goto cx
	}
	dc = c5
	fN = c9
	fO = ak
cy:
	yT = m.G1
	if base.B2i32(yT == 0)|base.B2i32(c == 25) != 0 {
		goto cz
	}
cA:
	dd = dc
	de = at
	df = fN
	dg = fO
p:
	yV = m.G1
	if yV == 0 {
		goto cB
	}
	kG = dd
	w = dg
	kH = ar
	x = as
cC:
	D = kG
	kI = de
	aT = df
	t = R
	aC = aq
	z = kH
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yW = m.G1
	if yW == 0 {
		goto cE
	}
	by = kI
cF:
	yZ = m.G1
	if by != 0 {
		goto cG
	}
	kL = 1
cH:
	if kL != 0 {
		goto cI
	}
	kS = by
cJ:
	zz = m.G1
	if zz != 0 {
		goto cK
	}
	bz = q + 28
cL:
	zA = m.G1
	if base.B2i32(zA == 0)|base.B2i32(c == 27) != 0 {
		goto cM
	}
	bA = aT
cN:
	z7 = m.G1
	if base.B2i32(z7 == 0)|base.B2i32(c == 28) != 0 {
		goto cO
	}
cP:
	z9 = m.G1
	if z9 == 0 {
		goto cQ
	}
	au = bz
	do = bA
	fU = aC
cR:
	Aa = m.G1
	if base.B2i32(Aa == 0)|base.B2i32(c == 29) != 0 {
		goto cS
	}
	ds = fU
cT:
	AP = m.G1
	if AP == 0 {
		goto cU
	}
	du = do
	f3 = ds
cV:
	AQ = m.G1
	if base.B2i32(AQ == 0)|base.B2i32(c == 30) != 0 {
		goto cW
	}
cX:
	AS = m.G1
	if AS == 0 {
		goto cY
	}
	lj = au
cZ:
	aE = lj
	dv = du
	bC = f3
q:
	AU = m.G1
	if AU == 0 {
		goto c0
	}
	dw = dv
c1:
	AW = m.G1
	if dw != 0 {
		goto c2
	}
	lk = 1
c3:
	if lk != 0 {
		goto c4
	}
	aV = aE
c5:
	BH = m.G1
	if BH == 0 {
		goto c6
	}
	bF = dw
	Y = bC
c7:
	BK = m.G1
	if base.B2i32(BK == 0)|base.B2i32(c == 32) != 0 {
		goto c8
	}
	lK = aV
c9:
	Cv = m.G1
	if Cv == 0 {
		goto da
	}
	aY = lK
	bJ = bF
db:
	Cw = m.G1
	if Cw == 0 {
		goto dc
	}
	bK = D
dd:
	Cy = m.G1
	if base.B2i32(Cy == 0)|base.B2i32(c == 33) != 0 {
		goto de
	}
df:
	CA = m.G1
	if CA == 0 {
		aG = s
		gP = bK
		bN = aY
		a2 = bJ
		a3 = Y
		a4 = z
		goto H
	}
	gk = bK
dg:
	CB = m.G1
	if CB == 0 {
		goto dh
	}
	K = gk
	bL = bJ
di:
	CD = m.G1
	if base.B2i32(CD == 0)|base.B2i32(c == 34) != 0 {
		goto dj
	}
dk:
	CF = m.G1
	if CF == 0 {
		goto dl
	}
	dM = aY
dm:
	CH = m.G1
	if CH == 0 {
		goto dn
	}
	dN = dM
	dO = bL
do:
	CK = m.G1
	if base.B2i32(CK == 0)|base.B2i32(c == 35) != 0 {
		goto dp
	}
	gm = dN
dq:
	CN = m.G1
	if CN != 0 {
		goto dr
	}
	lN = gm + z
ds:
	lO = gm
	dP = dO
	aZ = lN
dt:
	CO = m.G1
	if CO == 0 {
		goto du
	}
	av = lO
dv:
	CR = m.G1
	if base.B2i32(CR == 0)|base.B2i32(c == 36) != 0 {
		goto dw
	}
	a1 = dP
dx:
	Dw = m.G1
	if Dw == 0 {
		goto dy
	}
	dT = Y
dz:
	Dy = m.G1
	if Dy == 0 {
		goto dA
	}
	dV = a1
	gx = dT
dB:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(c == 37) != 0 {
		goto dC
	}
dD:
	gy = dV
	gz = gx
dE:
	DC = m.G1
	if DC == 0 {
		goto dF
	}
	dW = K
	dX = av
	dY = gy
	dZ = gz
	d0 = aZ
dG:
	DD = m.G1
	if base.B2i32(DD == 0)|base.B2i32(c == 38) != 0 {
		goto dH
	}
dI:
	D7 = m.G1
	if D7 == 0 {
		goto dJ
	}
	d1 = s
dK:
	D9 = m.G1
	if base.B2i32(D9 == 0)|base.B2i32(c == 39) != 0 {
		goto dL
	}
dM:
	Eb = m.G1
	if Eb == 0 {
		goto dN
	}
	gE = d1
	me = dW
	gF = dX
	gG = dY
	gH = dZ
	gI = d0
dO:
	Ec = m.G1
	if Ec == 0 {
		goto dP
	}
	d2 = gE
	d3 = me
dQ:
	Ef = m.G1
	if base.B2i32(Ef == 0)|base.B2i32(c == 40) != 0 {
		goto dR
	}
dS:
	EL = m.G1
	if EL == 0 {
		goto dT
	}
	aG = d2
	gP = d3
	bN = gF
	a2 = gG
	a3 = gH
	a4 = gI
H:
	EM = m.G1
	if EM == 0 {
		goto dU
	}
	al = gP
	bO = v
dV:
	EO = m.G1
	if bO != 0 {
		goto dW
	}
	mj = 1
dX:
	if mj == 0 {
		am = al
		d9 = bO
		gZ = bN
		goto I
	}
	EP = m.G1
	if base.B2i32(EP == 0)|base.B2i32(c == 41) != 0 {
		goto dY
	}
	bQ = bO
dZ:
	Fu = m.G1
	if Fu == 0 {
		goto d0
	}
	d8 = bN
d1:
	Fv = m.G1
	if base.B2i32(Fv == 0)|base.B2i32(c == 42) != 0 {
		goto d2
	}
	mx = al
d3:
	Fy = m.G1
	if Fy == 0 {
		goto d4
	}
	my = mx
d5:
	am = my
	d9 = bQ
	gZ = d8
I:
	FA = m.G1
	if FA == 0 {
		goto d6
	}
	bR = gZ
d7:
	FC = m.G1
	if bR != 0 {
		goto d8
	}
	mz = 1
d9:
	if mz != 0 {
		goto ea
	}
	g6 = bR
eb:
	Ge = m.G1
	if base.B2i32(Ge == 0)|base.B2i32(c == 44) != 0 {
		goto ec
	}
ed:
	GO = m.G1
	if GO == 0 {
		goto ee
	}
	mU = am
ef:
	mV = mU
b9:
	GS = m.G1
	if GS == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 48
	m0 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = *(*int32)(unsafe.Add(a, uint32(I)))
	m2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m6 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m7 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	m8 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	m9 = *(*int32)(unsafe.Add(a, uint32(I)+36))
	na = *(*int32)(unsafe.Add(a, uint32(I)+40))
	nb = *(*int32)(unsafe.Add(a, uint32(I)+44))
	nc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	r = m1
	a6 = nc
	N = m2
	ha = m3
	ed = m4
	hb = m5
	Z = m6
	aa = m7
	ab = m8
	ac = m9
	ad = na
	ae = nb
	goto ai
a:
	GT = m.G2
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	*(*int32)(unsafe.Add(a, uint32(GU))) = p
	GV = m.G2
	GW = m.G2
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	*(*int32)(unsafe.Add(a, uint32(GV))) = GX + 4
	GY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(GY)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = o
	GZ = m.G2
	G3 = m.G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(GZ))) = G4 + 48
	m.StepsLeft = b
	return 0
aj:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 4
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	c = nj
	goto ak
al:
	nl = m.G0
	ee = nl - 32
	m.G0 = ee
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = N
	nm = *(*int32)(unsafe.Add(a, uint32(r+72)))
	bU = nm
	q = ee
	goto am
an:
	if bU == 0 {
		goto eh
	}
	he = bU
ei:
	aH = he
	af = base.B2i32(N != 2)
	goto ao
eh:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(r+13))))
	hd = base.B2i32(hc&16 == 0)
	if hc&16 == 0 {
		s = r
		bt = a6
		v = N
		jU = hd
		aj = ed
		fs = Z
		ak = aa
		aq = ab
		ar = ac
		jV = ad
		as = ae
		goto ca
	}
	he = hd
	goto ei
ap:
	hf = no
	goto aq
ar:
	np = m.G1
	hg = 0
	if base.B2i32(np == hg)|base.B2i32(c == hg) != 0 {
		goto ej
	}
	bX = a6
ek:
	nV = m.G1
	if nV == 0 {
		goto el
	}
	hn = bX
	goto as
ej:
	bV = 0
	nq = m.G1
	if nq == 2 {
		goto em
	}
	bW = bV
	eg = bV
	hh = bV
en:
	ny = m.G1
	if ny == 2 {
		goto eo
	}
	hi = bV
ep:
	nF = m.G1
	if nF == 0 {
		goto eq
	}
	eh = hh
er:
	nH = m.G1
	hj = 0
	if base.B2i32(nH == hj)|base.B2i32(hi == hj) != 0 {
		goto es
	}
	hl = bW
et:
	nK = m.G1
	if nK == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nU = m.G1
	if nU == 1 {
		d = r
		e = a6
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 0
		goto a
	}
	bX = hm
	goto ek
em:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 12
	nu = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(nu)))
	nv = *(*int32)(unsafe.Add(a, uint32(ef)))
	nw = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	bW = nv
	eg = nw
	hh = nx
	goto en
ev:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = hk
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bW
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = eh
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 12
	hm = 0
	goto J
eo:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 4
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	hi = nE
	goto ep
eq:
	nG = *(*int32)(unsafe.Add(a, _consts[8]))
	eh = nG
	goto er
es:
	hk = 0
	m.StepsLeft = b - 1
	nI = Fn7442(m, eh, bW, eg, hk)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto ev
	}
	hl = nI
	goto et
eu:
	hm = hl
	goto J
el:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bX
	a9 = bX
	ba = aH
	bb = Z
	bc = aa
	goto o
at:
	bY = hn
	goto au
av:
	ej = 0
	nY = m.G1
	if nY == 2 {
		goto ew
	}
	bZ = bY
	hp = ej
ex:
	n5 = m.G1
	if n5 == 2 {
		goto ey
	}
	hq = ej
ez:
	oc = m.G1
	if oc == 0 {
		goto eA
	}
	aw = hp
	hs = ej
eB:
	od = m.G1
	if od == 0 {
		goto eC
	}
eD:
	of = m.G1
	ht = 0
	if base.B2i32(of == ht)|base.B2i32(hq == ht) != 0 {
		goto eE
	}
	ek = aw
eF:
	oi = m.G1
	if oi == 0 {
		goto eG
	}
eH:
	hu = ek
eI:
	oj = m.G1
	if oj == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	hx = 1
	ot = m.G1
	if ot == hx {
		d = r
		e = bY
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = hx
		goto a
	}
	a7 = hw
	goto aw
ew:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 8
	n2 = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(ho)))
	n4 = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	bZ = n3
	hp = n4
	goto ex
eK:
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = 0
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 4
	op = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bZ
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = aw
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 8
	hw = 0
	goto K
ey:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 4
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	hq = ob
	goto ez
eA:
	hr = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aw = hr
	hs = base.B2i32(hr == 0)
	goto eB
eC:
	if hs != 0 {
		goto L
	}
	if aw&3 != 0 {
		goto L
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aw)))
	if oe&31 == 5 {
		hu = aw
		goto eI
	}
L:
	goto eD
eE:
	m.StepsLeft = b - 1
	og = Fn5985(m, aw, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		goto eK
	}
	ek = og
	goto eF
eG:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ek
	goto eH
eJ:
	hw = hu
	goto K
ax:
	m.StepsLeft = b - 1
	Fn7454(m, a7)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		d = r
		e = a7
		f = N
		g = aH
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 2
		goto a
	}
	goto ay
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	ox = base.B2i32(0 <= b0)
	if 0 <= b0 {
		a9 = b0
		ba = ox
		bb = Z
		bc = aa
		goto o
	}
	oy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = b0
	an = oy
	goto aA
aB:
	b2 = 0
	oA = m.G1
	if oA == 2 {
		goto eL
	}
	O = an
	hy = b2
	hz = b2
eM:
	oI = m.G1
	if oI == 2 {
		goto eN
	}
	hA = b2
eO:
	oP = m.G1
	if oP == 0 {
		goto eP
	}
	b3 = hy
	em = hz
	hC = b2
eQ:
	oQ = m.G1
	if oQ == 0 {
		goto eR
	}
	en = b3
	b4 = em
eS:
	oR = m.G1
	if b4 != 0 {
		goto eT
	}
	hF = 1
eU:
	eo = 0
	oS = m.G1
	if base.B2i32(oS == eo)|base.B2i32(hA == eo) != 0 {
		goto eV
	}
	hG = eo
eW:
	if hG != 0 {
		goto eX
	}
	ep = en
eY:
	oV = m.G1
	if oV == 0 {
		goto eZ
	}
	hH = ep
	hI = b4
e0:
	aI = hH
	eq = hI
e1:
	oZ = m.G1
	if oZ == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	pd = m.G1
	if pd == 1 {
		d = r
		e = b1
		f = N
		g = an
		h = af
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 3
		goto a
	}
	b5 = a8
	goto aC
eL:
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD - 12
	oE = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(oE)))
	oF = *(*int32)(unsafe.Add(a, uint32(el)))
	oG = *(*int32)(unsafe.Add(a, uint32(el)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(el)+8))
	O = oF
	hy = oG
	hz = oH
	goto eM
e3:
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = 0
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 4
	o9 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(es))) = O
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = b4
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 12
	a8 = 0
	goto b
eN:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 4
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	hA = oO
	goto eO
eP:
	hB = *(*int32)(unsafe.Add(a, uint32(O)))
	b3 = hB
	em = -17
	hC = base.B2i32(uint32(hB&532676608) < 12582912)
	goto eQ
eR:
	if hC != 0 {
		aI = b3
		eq = em
		goto e1
	}
	hD = 127
	hE = int32(uint32(b3)>>22) & hD
	en = hE
	b4 = base.B2i32(hE != hD)
	goto eS
eT:
	hF = oR
	goto eU
eV:
	hG = hF
	goto eW
eX:
	m.StepsLeft = b - 1
	oT = Fn3462(m, O)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		goto e3
	}
	ep = oT
	goto eY
eZ:
	m.StepsLeft = b - 1
	oW = Fn3469(m, ep)
	a = m.M
	b = m.StepsLeft
	oX = *(*int32)(unsafe.Add(a, uint32(oW+12)))
	oY = *(*int32)(unsafe.Add(a, uint32(O)))
	hH = oY
	hI = -16 - oX
	goto e0
e2:
	if aI&8192 == 0 {
		goto e4
	}
	if aI&1073745920 != 0 {
		goto e5
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(O+20)))
	a8 = o3
	goto b
e4:
	if O == 0 {
		goto h
	}
	if O&3 != 0 {
		goto h
	}
	if aI&31 != 26 {
		goto h
	}
	if aI&118810 == 53274 {
		goto h
	}
	if aI&131072 != 0 {
		goto e6
	}
	hJ = 1610612736
e7:
	er = hJ
e8:
	hK = 66584576
	if er&hK != hK {
		goto e9
	}
	m.StepsLeft = b - 1
	o1 = Fn4352(m, O)
	a = m.M
	b = m.StepsLeft
	a8 = o1 + eq
	goto b
h:
	o0 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	er = o0
	goto e8
e6:
	hJ = 1879048193
	goto e7
e9:
	a8 = eq + (int32(uint32(er)>>17)&508 + 12)
	goto b
e5:
	o2 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	a8 = o2
	goto b
aD:
	b6 = 0 - b1
	b7 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	hL = base.B2i32(uint32(b6) <= uint32(b5-b7))
	if uint32(b6) <= uint32(b5-b7) {
		a9 = b6
		ba = an
		bb = hL
		bc = b7
		goto o
	}
	b8 = b6
	et = hL
	eu = b7
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn7499(m, an, b8)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		d = r
		e = b8
		f = N
		g = an
		h = af
		i = et
		j = eu
		k = ab
		l = ac
		n = ad
		o = ae
		p = 4
		goto a
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4938(m, r, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		d = r
		e = a9
		f = N
		g = ba
		h = af
		i = bb
		j = bc
		k = ab
		l = ac
		n = ad
		o = ae
		p = 5
		goto a
	}
	goto aI
aJ:
	hM = r + 96
	F = r + 92
	A = r + 100
	y = r + 88
	B = r + 68
	goto aK
aM:
	hP = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = hP
	bd = base.B2i32(hP == 0)
	goto aN
aO:
	if bd != 0 {
		cn = cb
		C = b9
		co = bd
		G = ca
		goto F
	}
	cc = base.B2i32(b9 == 0)
	goto aP
aQ:
	if cc != 0 {
		P = cb
		goto aW
	}
	pn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cd = pn
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn7451(m, cd, 0)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		d = r
		e = cd
		f = ao
		g = J
		h = cc
		i = F
		j = bd
		k = A
		l = ca
		n = y
		o = B
		p = 6
		goto a
	}
	goto aT
aU:
	pr = *(*int32)(unsafe.Add(a, uint32(J)))
	hQ = pr
	goto aV
aX:
	hR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(y)))
	pu = *(*int32)(unsafe.Add(a, uint32(F)))
	ce = hR
	ax = pt + pu
	aJ = base.B2i32(hR != 2)
	goto aY
aZ:
	hS = pv
	goto a0
a1:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(c == 7) != 0 {
		goto fa
	}
	ci = ce
fb:
	p4 = m.G1
	if p4 == 0 {
		goto fc
	}
	cj = ci
	goto a2
fa:
	ev = 0
	px = m.G1
	if px == 2 {
		goto fd
	}
	cg = ax
	ew = P
	hT = ev
	hU = ev
fe:
	pG = m.G1
	if pG == 2 {
		goto ff
	}
	hV = ev
fg:
	pN = m.G1
	if pN == 0 {
		goto fh
	}
	ex = hT
	ey = hU
fi:
	pQ = m.G1
	hW = 0
	if base.B2i32(pQ == hW)|base.B2i32(hV == hW) != 0 {
		goto fj
	}
	hX = cg
fk:
	pT = m.G1
	if pT == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	p3 = m.G1
	if p3 == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = ce
		i = F
		j = ax
		k = A
		l = aJ
		n = y
		o = B
		p = 7
		goto a
	}
	ci = hY
	goto fb
fd:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 16
	pB = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(cf)))
	pD = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = pC
	ew = pD
	hT = pF
	hU = pE
	goto fe
fm:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = ex
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 16
	hY = 0
	goto M
ff:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 4
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	hV = pM
	goto fg
fh:
	pO = *(*int32)(unsafe.Add(a, _consts[28]))
	pP = *(*int32)(unsafe.Add(a, _consts[8]))
	ex = pP
	ey = pO
	goto fi
fj:
	m.StepsLeft = b - 1
	pR = Fn7417(m, ex, cg, ew, ey)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		goto fm
	}
	hX = pR
	goto fk
fl:
	hY = hX
	goto M
fc:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ci
	ck = ci
	h0 = ax
	goto a5
a3:
	m.StepsLeft = b - 1
	p6 = Fn7455(m, cj, ax, P)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = cj
		i = F
		j = ax
		k = A
		l = aJ
		n = y
		o = B
		p = 8
		goto a
	}
	hZ = p6
	goto a4
a6:
	p9 = *(*int32)(unsafe.Add(a, uint32(B)))
	cl = p9
	goto a7
a8:
	qb = m.G1
	if qb == 2 {
		goto fn
	}
	be = ck
	bf = cl
fo:
	qi = m.G1
	if qi == 2 {
		goto fp
	}
	ez = 0
fq:
	qp = m.G1
	if bf != 0 {
		goto fr
	}
	h2 = 1
fs:
	if h2 != 0 {
		goto ft
	}
	cm = be
fu:
	qu = m.G1
	if qu == 0 {
		goto fv
	}
	eB = bf
fw:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(ez == 1) != 0 {
		goto fx
	}
	h6 = cm
fy:
	qz = m.G1
	if qz == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	qJ = m.G1
	if qJ == 1 {
		d = r
		e = P
		f = ao
		g = J
		h = ck
		i = F
		j = cl
		k = A
		l = aJ
		n = y
		o = B
		p = 9
		goto a
	}
	ib = eC
	goto a9
fn:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 8
	qf = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = *(*int32)(unsafe.Add(a, uint32(h1)))
	qh = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	be = qg
	bf = qh
	goto fo
N:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = h9
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = h7
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = h8
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 8
	eC = 0
	goto r
fp:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 4
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	ez = qo
	goto fq
fr:
	h2 = qp
	goto fs
ft:
	qq = m.G1
	h3 = 0
	if base.B2i32(qq == h3)|base.B2i32(ez == h3) != 0 {
		goto fA
	}
	eA = be
fB:
	qt = m.G1
	if qt == 0 {
		goto fC
	}
	cm = eA
	goto fu
fA:
	h4 = 0
	m.StepsLeft = b - 1
	qr = Fn3491(m, be, h4)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		h7 = be
		h8 = bf
		h9 = h4
		goto N
	}
	eA = qr
	goto fB
fC:
	eC = eA
	goto r
fv:
	qv = *(*int32)(unsafe.Add(a, uint32(bf+68)))
	eB = qv & 16777215
	goto fw
fx:
	m.StepsLeft = b - 1
	qx = Fn3491(m, cm, eB)
	a = m.M
	b = m.StepsLeft
	h5 = 1
	qy = m.G1
	if qy == h5 {
		h7 = cm
		h8 = eB
		h9 = h5
		goto N
	}
	h6 = qx
	goto fy
fz:
	eC = h6
	goto r
ba:
	qL = *(*int32)(unsafe.Add(a, uint32(F)))
	aK = qL + P
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	eD = *(*int32)(unsafe.Add(a, uint32(J)))
	aL = eD - P
	*(*int32)(unsafe.Add(a, uint32(J))) = aL
	qM = base.B2i32(P == eD)
	if P == eD {
		eF = qM
		goto O
	}
	qN = *(*int32)(unsafe.Add(a, uint32(A)))
	ic = base.I32_div_s(qN, int32(2))
	qO = base.B2i32(aK <= ic)
	if aK <= ic {
		cn = qO
		C = 0
		co = aK
		G = aL
		goto F
	}
	qP = base.B2i32(aL == 0)
	if aL == 0 {
		eF = qP
		goto O
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, eE, aK+eE, aL)
	eF = eE
O:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = id
	ie = eF
	ig = id
	ih = aK
	ii = aL
	goto bb
bc:
	m.StepsLeft = b - 1
	qR = Fn4927(m, r, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		d = r
		e = cn
		f = ao
		g = J
		h = C
		i = F
		j = co
		k = A
		l = G
		n = y
		o = B
		p = 10
		goto a
	}
	ag = qR
	goto bd
be:
	H = co
	goto bf
bg:
	if H != 0 {
		aM = ao
		e0 = J
		goto bz
	}
	ij = *(*int32)(unsafe.Add(a, uint32(r+96)))
	cp = base.B2i32(ij == 0)
	bg = ij
	goto bh
bi:
	if cp != 0 {
		eX = cp
		eY = bg
		goto bv
	}
	cq = base.B2i32(C == 0)
	goto bj
bk:
	if cq != 0 {
		in = cq
		cs = bg
		goto bq
	}
	qX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cr = qX
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn7451(m, cr, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		d = r
		e = ag
		f = cr
		g = bg
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 11
		goto a
	}
	goto bn
bo:
	ik = r + 96
	q1 = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = ik
	im = q1
	goto bp
br:
	ct = in
	goto bs
bt:
	eG = 0
	q4 = m.G1
	if q4 == 2 {
		goto fD
	}
	io = eG
	ap = ct
	ip = eG
	ah = r
	ay = cs
fE:
	re = m.G1
	if re == 2 {
		goto fF
	}
	cu = eG
fG:
	rl = m.G1
	if rl != 0 {
		goto fH
	}
	eH = ap
fI:
	rm = base.B2i32(eH == 0)
	rn = m.G1
	ro = m.G1
	if ro != 0 {
		goto fJ
	}
	if eH == 0 {
		goto P
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ah+92)))
	rq = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	iq = *(*int32)(unsafe.Add(a, uint32(ap)))
	cv = rp + rq
	cw = iq
	ir = base.B2i32(iq != 2)
fK:
	if ir != 0 {
		goto fL
	}
	is = 1
fM:
	if is != 0 {
		goto fN
	}
	cB = cw
fO:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(cu == 1) != 0 {
		goto fP
	}
	iB = ap
fQ:
	iC = iB
	eM = cB
fR:
	r3 = m.G1
	if r3 == 0 {
		goto fS
	}
	eN = iC
fT:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(cu == 2) != 0 {
		goto fU
	}
P:
	sF = m.G1
	if sF == 0 {
		goto fV
	}
Q:
	sS = m.G1
	if sS == 1 {
		d = r
		e = ag
		f = ct
		g = cs
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 12
		goto a
	}
	goto bu
fD:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 20
	q8 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	ra = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	rd = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	io = rd
	ap = rb
	ip = rc
	ah = q9
	ay = ra
	goto fE
s:
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = eW
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN + 4
	sO = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ah
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = eV
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = cv
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 20
	goto Q
fF:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	cu = rk
	goto fG
fH:
	eH = 1
	goto fI
fJ:
	cv = io
	cw = ip
	ir = rm
	goto fK
fL:
	is = rn
	goto fM
fN:
	rr = m.G1
	it = 0
	if base.B2i32(rr == it)|base.B2i32(cu == it) != 0 {
		goto fW
	}
	cA = cw
fX:
	rZ = m.G1
	if rZ == 0 {
		goto fY
	}
	cB = cA
	goto fO
fW:
	eI = 0
	rs = m.G1
	if rs == 2 {
		goto fZ
	}
	cy = cv
	eJ = ay
	iu = eI
	iv = eI
f0:
	rB = m.G1
	if rB == 2 {
		goto f1
	}
	iw = eI
f2:
	rI = m.G1
	if rI == 0 {
		goto f3
	}
	eK = iu
	eL = iv
f4:
	rL = m.G1
	ix = 0
	if base.B2i32(rL == ix)|base.B2i32(iw == ix) != 0 {
		goto f5
	}
	iy = cy
f6:
	rO = m.G1
	if rO == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	rY = m.G1
	if rY == 1 {
		eU = ap
		eV = cw
		eW = 0
		goto s
	}
	cA = iz
	goto fX
fZ:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 16
	rw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(cx)))
	ry = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	rA = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = rx
	eJ = ry
	iu = rA
	iv = rz
	goto f0
f8:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = 0
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = eK
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 16
	iz = 0
	goto R
f1:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	iw = rH
	goto f2
f3:
	rJ = *(*int32)(unsafe.Add(a, _consts[28]))
	rK = *(*int32)(unsafe.Add(a, _consts[8]))
	eK = rK
	eL = rJ
	goto f4
f5:
	m.StepsLeft = b - 1
	rM = Fn7417(m, eK, cy, eJ, eL)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		goto f8
	}
	iy = rM
	goto f6
f7:
	iz = iy
	goto R
fY:
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA
	iC = ap
	eM = cA
	goto fR
fP:
	m.StepsLeft = b - 1
	r1 = Fn7455(m, cB, cv, ay)
	a = m.M
	b = m.StepsLeft
	iA = 1
	r2 = m.G1
	if r2 == iA {
		eU = ap
		eV = cB
		eW = iA
		goto s
	}
	iB = r1
	goto fQ
fS:
	r4 = *(*int32)(unsafe.Add(a, uint32(ah+68)))
	eN = r4
	goto fT
fU:
	r6 = m.G1
	if r6 == 2 {
		goto f9
	}
	bi = eM
	bj = eN
ga:
	sd = m.G1
	if sd == 2 {
		goto gb
	}
	eO = 0
gc:
	sk = m.G1
	if bj != 0 {
		goto gd
	}
	iE = 1
ge:
	if iE != 0 {
		goto gf
	}
	eP = bi
gg:
	sp = m.G1
	if sp == 0 {
		goto gh
	}
	eQ = bj
gi:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(eO == 1) != 0 {
		goto gj
	}
gk:
	su = m.G1
	if su == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	sE = m.G1
	if sE == 1 {
		eU = eN
		eV = eM
		eW = 2
		goto s
	}
	goto P
f9:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 8
	sa = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(sa)))
	sb = *(*int32)(unsafe.Add(a, uint32(iD)))
	sc = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	bi = sb
	bj = sc
	goto ga
S:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = iL
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 4
	sA = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iJ
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = iK
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 8
	goto t
gb:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 4
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	eO = sj
	goto gc
gd:
	iE = sk
	goto ge
gf:
	sl = m.G1
	iF = 0
	if base.B2i32(sl == iF)|base.B2i32(eO == iF) != 0 {
		goto gl
	}
	iH = bi
gm:
	so = m.G1
	if so == 0 {
		goto t
	}
	eP = iH
	goto gg
gl:
	iG = 0
	m.StepsLeft = b - 1
	sm = Fn3491(m, bi, iG)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		iJ = bi
		iK = bj
		iL = iG
		goto S
	}
	iH = sm
	goto gm
gh:
	sq = *(*int32)(unsafe.Add(a, uint32(bj+68)))
	eQ = sq & 16777215
	goto gi
gj:
	m.StepsLeft = b - 1
	ss = Fn3491(m, eP, eQ)
	a = m.M
	b = m.StepsLeft
	iI = 1
	st = m.G1
	if st == iI {
		iJ = eP
		iK = eQ
		iL = iI
		goto S
	}
	goto gk
fV:
	eR = ah + 92
	sG = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = sG + ay
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	iN = ah + 96
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	eT = iO - ay
	*(*int32)(unsafe.Add(a, uint32(iN))) = eT
	if iO == ay {
		goto T
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ah+100)))
	sI = base.I32_div_s(sH, int32(2))
	if eS <= sI {
		goto gn
	}
	if eT == 0 {
		goto T
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	base.MemoryCopy(m, iP, eS+iP, eT)
T:
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
gn:
	goto Q
bw:
	sU = m.G1
	if sU == 2 {
		goto gp
	}
	eZ = ag
gq:
	s1 = m.G1
	s2 = m.G1
	if s2 == 2 {
		goto gr
	}
	iQ = 0
gs:
	if base.B2i32(s1 == 0)|base.B2i32(iQ == 0) != 0 {
		goto gt
	}
gu:
	ta = m.G1
	if ta == 0 {
		goto gv
	}
gw:
	tl = m.G1
	if tl == 1 {
		d = r
		e = ag
		f = eX
		g = eY
		h = C
		i = F
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 13
		goto a
	}
	goto bx
gp:
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX - 4
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	eZ = s0
	goto gq
gx:
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = 0
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	iR = 4
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + iR
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(th))) = eZ
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk + iR
	goto gw
gr:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 4
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	iQ = s8
	goto gs
gt:
	m.StepsLeft = b - 1
	Fn4028(m, eZ, 6, 10)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		goto gx
	}
	goto gu
gv:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	iS = base.B2i32(ag != 2)
	if ag != 2 {
		hN = iS
		ao = aM
		J = e0
		b9 = C
		hO = H
		ca = G
		goto aL
	}
	iT = iS
	goto bB
bC:
	iU = r + 84
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cC = iU
	cD = iV
	cE = base.B2i32(iV == 0)
	goto bD
bE:
	iW = tp
	goto bF
bG:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(c == 14) != 0 {
		goto gy
	}
gz:
	ub = m.G1
	if ub == 0 {
		goto gA
	}
gB:
	goto bH
gy:
	aN = 0
	tr = m.G1
	if tr == 2 {
		goto gC
	}
	X = cD
	iX = aN
	e1 = aN
	iY = aN
	iZ = aN
	i0 = aN
gD:
	tC = m.G1
	if tC == 2 {
		goto gE
	}
	i1 = aN
gF:
	tJ = m.G1
	if tJ == 0 {
		goto gG
	}
	e2 = iX
	i4 = e1
	e3 = i0
gH:
	tO = m.G1
	if tO == 0 {
		goto gI
	}
	i5 = e2
	i6 = i4
	cF = iZ
gJ:
	bl = i5
	e4 = i6
	i7 = iY
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tP = m.G1
	if tP == 0 {
		goto gL
	}
	e5 = i7
gM:
	tS = m.G1
	i8 = 0
	if base.B2i32(tS == i8)|base.B2i32(i1 == i8) != 0 {
		goto gN
	}
gO:
	tU = m.G1
	if tU == 0 {
		goto gP
	}
U:
	tY = m.G1
	if tY == 0 {
		goto gQ
	}
V:
	ua = m.G1
	if ua == 1 {
		d = r
		e = cC
		f = aM
		g = cD
		h = C
		i = cE
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 14
		goto a
	}
	goto gz
gC:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 24
	tv = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(tv)))
	tw = *(*int32)(unsafe.Add(a, uint32(aO)))
	tx = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	tz = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	tA = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	tB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	X = tw
	iX = tB
	e1 = tx
	iY = ty
	iZ = tz
	i0 = tA
	goto gD
gR:
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = 0
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 4
	t6 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = X
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = e5
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = e3
	t7 = m.G2
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = t9 + 24
	goto V
gE:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 4
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	i1 = tI
	goto gF
gG:
	tK = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if tK != 0 {
		goto gS
	}
	i2 = e1
gT:
	i3 = X + 60
	tN = *(*int32)(unsafe.Add(a, uint32(i3)))
	e2 = base.B2i32(tN <= 0)
	i4 = i2
	e3 = i3
	goto gH
gS:
	tL = *(*int32)(unsafe.Add(a, uint32(X+16)))
	tM = *(*int32)(unsafe.Add(a, uint32(X+24)))
	m.StepsLeft = b - 1
	Fn4506(m, tL)
	a = m.M
	b = m.StepsLeft
	i2 = tM
	goto gT
gI:
	if e2 != 0 {
		goto U
	}
	i5 = 16
	i6 = 0
	cF = X + 48
	goto gJ
gL:
	tQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ+bl-16)))
	e5 = tR
	goto gM
gN:
	m.StepsLeft = b - 1
	Fn8232(m, e5)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		goto gR
	}
	goto gO
gP:
	tV = *(*int32)(unsafe.Add(a, uint32(cF)))
	tW = *(*int32)(unsafe.Add(a, uint32(tV+bl-12)))
	m.StepsLeft = b - 1
	Fn4506(m, tW)
	a = m.M
	b = m.StepsLeft
	e6 = e4 + 1
	i9 = *(*int32)(unsafe.Add(a, uint32(e3)))
	tX = base.B2i32(e6 < i9)
	if e6 < i9 {
		bl = bl + 24
		e4 = e6
		i7 = tX
		goto gK
	}
	goto U
gQ:
	tZ = *(*int32)(unsafe.Add(a, uint32(X+32)))
	m.StepsLeft = b - 1
	Fn4506(m, tZ)
	a = m.M
	b = m.StepsLeft
	t0 = *(*int32)(unsafe.Add(a, uint32(X+48)))
	m.StepsLeft = b - 1
	Fn4506(m, t0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, X)
	a = m.M
	b = m.StepsLeft
	goto V
gA:
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	goto gB
bI:
	ja = r + 88
	e7 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = 0
	jc = base.B2i32(e7 == jb)
	if jc == jb {
		goto gU
	}
	jd = jc
gV:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(r+100))) = je
	*(*int64)(unsafe.Add(a, uint32(r+92))) = 0
	cG = base.B2i32(C == je)
	bm = e7
	az = jd
	goto bJ
gU:
	ud = *(*int32)(unsafe.Add(a, uint32(r+100)))
	m.StepsLeft = b - 1
	Fn4506(m, e7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jd = ud
	goto gV
bK:
	if cG != 0 {
		jf = cG
		goto bO
	}
	uf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cH = uf
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn7451(m, cH, 0)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		d = r
		e = cH
		f = aM
		g = bm
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 15
		goto a
	}
	goto bN
bP:
	uj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ai = uj
	bn = base.B2i32(aM != 2)
	goto bQ
bR:
	jg = uk
	goto bS
bT:
	cI = 0
	um = m.G1
	if um == 2 {
		goto gW
	}
	Q = ai
	jh = cI
	ji = cI
gX:
	uu = m.G1
	if uu == 2 {
		goto gY
	}
	jj = cI
gZ:
	uB = m.G1
	if uB == 0 {
		goto g0
	}
	cJ = jh
	e9 = ji
	jl = cI
g1:
	uC = m.G1
	if uC == 0 {
		goto g2
	}
	fa = cJ
	cK = e9
g3:
	uD = m.G1
	if cK != 0 {
		goto g4
	}
	jo = 1
g5:
	fb = 0
	uE = m.G1
	if base.B2i32(uE == fb)|base.B2i32(jj == fb) != 0 {
		goto g6
	}
	jp = fb
g7:
	if jp != 0 {
		goto g8
	}
	fc = fa
g9:
	uH = m.G1
	if uH == 0 {
		goto ha
	}
	jq = fc
	jr = cK
hb:
	aQ = jq
	fd = jr
hc:
	uL = m.G1
	if uL == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	uZ = m.G1
	if uZ == 1 {
		d = r
		e = ai
		f = bn
		g = bm
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 16
		goto a
	}
	cL = bo
	goto bU
gW:
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up - 12
	uq = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(uq)))
	ur = *(*int32)(unsafe.Add(a, uint32(e8)))
	us = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	ut = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	Q = ur
	jh = us
	ji = ut
	goto gX
he:
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = 0
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 4
	uV = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = Q
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(ff)+8)) = cK
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY + 12
	bo = 0
	goto c
gY:
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux - 4
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	jj = uA
	goto gZ
g0:
	jk = *(*int32)(unsafe.Add(a, uint32(Q)))
	cJ = jk
	e9 = -17
	jl = base.B2i32(uint32(jk&532676608) < 12582912)
	goto g1
g2:
	if jl != 0 {
		aQ = cJ
		fd = e9
		goto hc
	}
	jm = 127
	jn = int32(uint32(cJ)>>22) & jm
	fa = jn
	cK = base.B2i32(jn != jm)
	goto g3
g4:
	jo = uD
	goto g5
g6:
	jp = jo
	goto g7
g8:
	m.StepsLeft = b - 1
	uF = Fn3462(m, Q)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == 1 {
		goto he
	}
	fc = uF
	goto g9
ha:
	m.StepsLeft = b - 1
	uI = Fn3469(m, fc)
	a = m.M
	b = m.StepsLeft
	uJ = *(*int32)(unsafe.Add(a, uint32(uI+12)))
	uK = *(*int32)(unsafe.Add(a, uint32(Q)))
	jq = uK
	jr = -16 - uJ
	goto hb
hd:
	if aQ&8192 == 0 {
		goto hf
	}
	if aQ&1073745920 != 0 {
		goto hg
	}
	uP = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	bo = uP
	goto c
hf:
	if Q == 0 {
		goto i
	}
	if Q&3 != 0 {
		goto i
	}
	if aQ&31 != 26 {
		goto i
	}
	if aQ&118810 == 53274 {
		goto i
	}
	if aQ&131072 != 0 {
		goto hh
	}
	js = 1610612736
hi:
	fe = js
hj:
	jt = 66584576
	if fe&jt != jt {
		goto hk
	}
	m.StepsLeft = b - 1
	uN = Fn4352(m, Q)
	a = m.M
	b = m.StepsLeft
	bo = uN + fd
	goto c
i:
	uM = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	fe = uM
	goto hj
hh:
	js = 1879048193
	goto hi
hk:
	bo = fd + (int32(uint32(fe)>>17)&508 + 12)
	goto c
hg:
	uO = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bo = uO
	goto c
bV:
	cM = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	ju = base.B2i32(uint32(cL-cM) < 4097)
	if uint32(cL-cM) < 4097 {
		aA = ai
		bp = ju
		fh = cM
		goto G
	}
	fg = ju
	cN = cM
	goto bW
bX:
	m.StepsLeft = b - 1
	u2 = Fn7418(m, ai, cN)
	a = m.M
	b = m.StepsLeft
	u3 = m.G1
	if u3 == 1 {
		d = r
		e = ai
		f = fg
		g = cN
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 17
		goto a
	}
	jv = u2
	goto bY
bZ:
	u5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jw = u5
	goto b0
b1:
	jx = r + 68
	u7 = *(*int32)(unsafe.Add(a, uint32(jx)))
	cO = jx
	bq = u7
	goto b2
b3:
	jy = u8
	goto b4
b5:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(c == 18) != 0 {
		goto hl
	}
	jI = bq
hm:
	cS = jI
	goto b6
hl:
	fi = 0
	va = m.G1
	if va == 2 {
		goto hn
	}
	jA = fi
	jB = fi
ho:
	vh = m.G1
	if vh == 2 {
		goto hp
	}
	jC = fi
hq:
	vo = m.G1
	if vo == 0 {
		goto hr
	}
	cP = jB
hs:
	vq = m.G1
	if vq == 0 {
		goto ht
	}
	fl = jA
	cQ = cP
hu:
	vt = m.G1
	jE = 0
	if base.B2i32(vt == jE)|base.B2i32(jC == jE) != 0 {
		goto hv
	}
	fm = fl
hw:
	vw = m.G1
	if vw == 0 {
		goto hx
	}
	jG = cQ
hy:
	cR = jG
u:
	vz = m.G1
	if vz == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	vJ = m.G1
	if vJ == 1 {
		d = cO
		e = aA
		f = bp
		g = bq
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 18
		goto a
	}
	jI = fn
	goto hm
hn:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 8
	ve = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(ve)))
	vf = *(*int32)(unsafe.Add(a, uint32(jz)))
	vg = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	jA = vg
	jB = vf
	goto ho
hA:
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = 0
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE + 4
	vF = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = cQ
	*(*int32)(unsafe.Add(a, uint32(jH)+4)) = fl
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI + 8
	fn = 0
	goto v
hp:
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk - 4
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	jC = vn
	goto hq
hr:
	vp = *(*int32)(unsafe.Add(a, _consts[29]))
	cP = vp
	goto hs
ht:
	if cP != 0 {
		cR = cP
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, _consts[30]))
	if !(0 <= fj) {
		fl = fj
		cQ = 0
		goto hu
	}
	jD = fj & 16777215
	vr = *(*int32)(unsafe.Add(a, _consts[31]))
	if jD < vr {
		goto hB
	}
	fk = 0
hC:
	*(*int32)(unsafe.Add(a, _consts[29])) = fk
	fn = fk
	goto v
hB:
	vs = *(*int32)(unsafe.Add(a, uint32(jD<<4)+uint32(_consts[32])))
	fk = vs
	goto hC
hv:
	m.StepsLeft = b - 1
	vu = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		goto hA
	}
	fm = vu
	goto hw
hx:
	if fm < 0 {
		cR = cQ
		goto u
	}
	jF = fm & 16777215
	vx = *(*int32)(unsafe.Add(a, _consts[31]))
	if vx <= jF {
		cR = 0
		goto u
	}
	vy = *(*int32)(unsafe.Add(a, uint32(jF<<4)+uint32(_consts[32])))
	jG = vy
	goto hy
hz:
	fn = cR
	goto v
b7:
	vL = m.G1
	if vL == 2 {
		goto hD
	}
	br = aA
	bs = cS
hE:
	vS = m.G1
	if vS == 2 {
		goto hF
	}
	fo = 0
hG:
	vZ = m.G1
	if bs != 0 {
		goto hH
	}
	jK = 1
hI:
	if jK != 0 {
		goto hJ
	}
	cT = br
hK:
	v4 = m.G1
	if v4 == 0 {
		goto hL
	}
	fq = bs
hM:
	v6 = m.G1
	if base.B2i32(v6 == 0)|base.B2i32(fo == 1) != 0 {
		goto hN
	}
	jO = cT
hO:
	v9 = m.G1
	if v9 == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	wj = m.G1
	if wj == 1 {
		d = cO
		e = aA
		f = bp
		g = cS
		h = C
		i = az
		j = H
		k = A
		l = G
		n = y
		o = B
		p = 19
		goto a
	}
	jT = fr
	goto b8
hD:
	vM = m.G2
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = vO - 8
	vP = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vQ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	vR = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	br = vQ
	bs = vR
	goto hE
W:
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = jR
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + 4
	wf = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jP
	*(*int32)(unsafe.Add(a, uint32(jS)+4)) = jQ
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi + 8
	fr = 0
	goto w
hF:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 4
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	fo = vY
	goto hG
hH:
	jK = vZ
	goto hI
hJ:
	v0 = m.G1
	jL = 0
	if base.B2i32(v0 == jL)|base.B2i32(fo == jL) != 0 {
		goto hQ
	}
	fp = br
hR:
	v3 = m.G1
	if v3 == 0 {
		goto hS
	}
	cT = fp
	goto hK
hQ:
	jM = 0
	m.StepsLeft = b - 1
	v1 = Fn3491(m, br, jM)
	a = m.M
	b = m.StepsLeft
	v2 = m.G1
	if v2 == 1 {
		jP = br
		jQ = bs
		jR = jM
		goto W
	}
	fp = v1
	goto hR
hS:
	fr = fp
	goto w
hL:
	v5 = *(*int32)(unsafe.Add(a, uint32(bs+68)))
	fq = v5 & 16777215
	goto hM
hN:
	m.StepsLeft = b - 1
	v7 = Fn3491(m, cT, fq)
	a = m.M
	b = m.StepsLeft
	jN = 1
	v8 = m.G1
	if v8 == jN {
		jP = cT
		jQ = fq
		jR = jN
		goto W
	}
	jO = v7
	goto hO
hP:
	fr = jO
	goto w
cb:
	jW = s + 68
	wm = *(*int32)(unsafe.Add(a, uint32(jW)))
	ft = jW
	bu = wm
	goto cc
cd:
	jX = wn
	goto ce
cf:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(c == 20) != 0 {
		goto hT
	}
	j7 = bu
hU:
	u = j7
	goto cg
hT:
	fu = 0
	wp = m.G1
	if wp == 2 {
		goto hV
	}
	jZ = fu
	j0 = fu
hW:
	ww = m.G1
	if ww == 2 {
		goto hX
	}
	j1 = fu
hY:
	wD = m.G1
	if wD == 0 {
		goto hZ
	}
	cU = j0
h0:
	wF = m.G1
	if wF == 0 {
		goto h1
	}
	fx = jZ
	cV = cU
h2:
	wI = m.G1
	j3 = 0
	if base.B2i32(wI == j3)|base.B2i32(j1 == j3) != 0 {
		goto h3
	}
	fy = fx
h4:
	wL = m.G1
	if wL == 0 {
		goto h5
	}
	j5 = cV
h6:
	cW = j5
x:
	wO = m.G1
	if wO == 0 {
		goto h7
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	wY = m.G1
	if wY == 1 {
		d = s
		e = bt
		f = v
		g = ft
		h = aj
		i = fs
		j = ak
		k = aq
		l = ar
		n = bu
		o = as
		p = 20
		goto a
	}
	j7 = fz
	goto hU
hV:
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws - 8
	wt = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(wt)))
	wu = *(*int32)(unsafe.Add(a, uint32(jY)))
	wv = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	jZ = wv
	j0 = wu
	goto hW
h8:
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = 0
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + 4
	wU = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = cV
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = fx
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 8
	fz = 0
	goto y
hX:
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz - 4
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	j1 = wC
	goto hY
hZ:
	wE = *(*int32)(unsafe.Add(a, _consts[29]))
	cU = wE
	goto h0
h1:
	if cU != 0 {
		cW = cU
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, _consts[30]))
	if !(0 <= fv) {
		fx = fv
		cV = 0
		goto h2
	}
	j2 = fv & 16777215
	wG = *(*int32)(unsafe.Add(a, _consts[31]))
	if j2 < wG {
		goto h9
	}
	fw = 0
ia:
	*(*int32)(unsafe.Add(a, _consts[29])) = fw
	fz = fw
	goto y
h9:
	wH = *(*int32)(unsafe.Add(a, uint32(j2<<4)+uint32(_consts[32])))
	fw = wH
	goto ia
h3:
	m.StepsLeft = b - 1
	wJ = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	wK = m.G1
	if wK == 1 {
		goto h8
	}
	fy = wJ
	goto h4
h5:
	if fy < 0 {
		cW = cV
		goto x
	}
	j4 = fy & 16777215
	wM = *(*int32)(unsafe.Add(a, _consts[31]))
	if wM <= j4 {
		cW = 0
		goto x
	}
	wN = *(*int32)(unsafe.Add(a, uint32(j4<<4)+uint32(_consts[32])))
	j5 = wN
	goto h6
h7:
	fz = cW
	goto y
ch:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	j8 = bt + 1
	if bt != 0 {
		goto ib
	}
	j9 = 1024
ic:
	bv = base.B2i32(v != 2)
	aR = j8
	R = j9
	goto ci
ib:
	j9 = j8
	goto ic
cj:
	ka = w0
	goto ck
cl:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(c == 21) != 0 {
		goto id
	}
	c1 = bv
ie:
	xz = m.G1
	if xz == 0 {
		goto ig
	}
	kh = c1
	goto cm
id:
	cX = 0
	w2 = m.G1
	if w2 == 2 {
		goto ih
	}
	cZ = cX
	fA = R
	kb = cX
	kc = cX
ii:
	xb = m.G1
	if xb == 2 {
		goto ij
	}
	kd = cX
ik:
	xi = m.G1
	if xi == 0 {
		goto il
	}
	fB = kb
	fC = kc
im:
	xl = m.G1
	ke = 0
	if base.B2i32(xl == ke)|base.B2i32(kd == ke) != 0 {
		goto in
	}
	kf = cZ
io:
	xo = m.G1
	if xo == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	xy = m.G1
	if xy == 1 {
		d = s
		e = bv
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 21
		goto a
	}
	c1 = kg
	goto ie
ih:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 16
	w6 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(w6)))
	w7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	w8 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = w7
	fA = w8
	kb = xa
	kc = w9
	goto ii
iq:
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = 0
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 4
	xu = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = fA
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = fC
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = fB
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 16
	kg = 0
	goto X
ij:
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe - 4
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	kd = xh
	goto ik
il:
	xj = *(*int32)(unsafe.Add(a, _consts[28]))
	xk = *(*int32)(unsafe.Add(a, _consts[8]))
	fB = xk
	fC = xj
	goto im
in:
	m.StepsLeft = b - 1
	xm = Fn7417(m, fB, cZ, fA, fC)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		goto iq
	}
	kf = xm
	goto io
ip:
	kg = kf
	goto X
ig:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c1
	dd = c1
	de = aR
	df = aj
	dg = ak
	goto p
cn:
	c2 = kh
	goto co
cp:
	fD = 0
	xC = m.G1
	if xC == 2 {
		goto ir
	}
	c3 = c2
	kj = fD
is:
	xJ = m.G1
	if xJ == 2 {
		goto it
	}
	kk = fD
iu:
	xQ = m.G1
	if xQ == 0 {
		goto iv
	}
	aB = kj
	km = fD
iw:
	xR = m.G1
	if xR == 0 {
		goto ix
	}
iy:
	xT = m.G1
	kn = 0
	if base.B2i32(xT == kn)|base.B2i32(kk == kn) != 0 {
		goto iz
	}
	fE = aB
iA:
	xW = m.G1
	if xW == 0 {
		goto iB
	}
iC:
	ko = fE
iD:
	xX = m.G1
	if xX == 0 {
		goto iE
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	x7 = m.G1
	if x7 == 1 {
		d = s
		e = c2
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 22
		goto a
	}
	bw = kq
	goto cq
ir:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 8
	xG = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(xG)))
	xH = *(*int32)(unsafe.Add(a, uint32(ki)))
	xI = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	c3 = xH
	kj = xI
	goto is
iF:
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = 0
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 + 4
	x3 = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = c3
	*(*int32)(unsafe.Add(a, uint32(kp)+4)) = aB
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 + 8
	kq = 0
	goto Y
it:
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM - 4
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	kk = xP
	goto iu
iv:
	kl = *(*int32)(unsafe.Add(a, uint32(c3)))
	aB = kl
	km = base.B2i32(kl == 0)
	goto iw
ix:
	if km != 0 {
		goto Z
	}
	if aB&3 != 0 {
		goto Z
	}
	xS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if xS&31 == 5 {
		ko = aB
		goto iD
	}
Z:
	goto iy
iz:
	m.StepsLeft = b - 1
	xU = Fn5985(m, aB, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	xV = m.G1
	if xV == 1 {
		goto iF
	}
	fE = xU
	goto iA
iB:
	*(*int32)(unsafe.Add(a, uint32(c3))) = fE
	goto iC
iE:
	kq = ko
	goto Y
cr:
	m.StepsLeft = b - 1
	Fn7454(m, bw)
	a = m.M
	b = m.StepsLeft
	x9 = m.G1
	if x9 == 1 {
		d = s
		e = bw
		f = v
		g = aR
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 23
		goto a
	}
	goto cs
ct:
	c4 = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	yb = base.B2i32(R <= c4)
	if R <= c4 {
		dd = c4
		de = yb
		df = aj
		dg = ak
		goto p
	}
	yc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c5 = c4
	at = yc
	goto cu
cv:
	c6 = 0
	ye = m.G1
	if ye == 2 {
		goto iG
	}
	S = at
	kr = c6
	ks = c6
iH:
	ym = m.G1
	if ym == 2 {
		goto iI
	}
	kt = c6
iJ:
	yt = m.G1
	if yt == 0 {
		goto iK
	}
	c7 = kr
	fG = ks
	kv = c6
iL:
	yu = m.G1
	if yu == 0 {
		goto iM
	}
	fH = c7
	c8 = fG
iN:
	yv = m.G1
	if c8 != 0 {
		goto iO
	}
	ky = 1
iP:
	fI = 0
	yw = m.G1
	if base.B2i32(yw == fI)|base.B2i32(kt == fI) != 0 {
		goto iQ
	}
	kz = fI
iR:
	if kz != 0 {
		goto iS
	}
	fJ = fH
iT:
	yz = m.G1
	if yz == 0 {
		goto iU
	}
	kA = fJ
	kB = c8
iV:
	aS = kA
	fK = kB
iW:
	yD = m.G1
	if yD == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	yR = m.G1
	if yR == 1 {
		d = s
		e = c5
		f = v
		g = at
		h = aj
		i = R
		j = ak
		k = aq
		l = ar
		n = u
		o = as
		p = 24
		goto a
	}
	c9 = bx
	goto cw
iG:
	yf = m.G2
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yh - 12
	yi = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(yi)))
	yj = *(*int32)(unsafe.Add(a, uint32(fF)))
	yk = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	yl = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	S = yj
	kr = yk
	ks = yl
	goto iH
iY:
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = 0
	yK = m.G2
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = yM + 4
	yN = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = S
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = c8
	yO = m.G2
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = yQ + 12
	bx = 0
	goto d
iI:
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp - 4
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	kt = ys
	goto iJ
iK:
	ku = *(*int32)(unsafe.Add(a, uint32(S)))
	c7 = ku
	fG = -17
	kv = base.B2i32(uint32(ku&532676608) < 12582912)
	goto iL
iM:
	if kv != 0 {
		aS = c7
		fK = fG
		goto iW
	}
	kw = 127
	kx = int32(uint32(c7)>>22) & kw
	fH = kx
	c8 = base.B2i32(kx != kw)
	goto iN
iO:
	ky = yv
	goto iP
iQ:
	kz = ky
	goto iR
iS:
	m.StepsLeft = b - 1
	yx = Fn3462(m, S)
	a = m.M
	b = m.StepsLeft
	yy = m.G1
	if yy == 1 {
		goto iY
	}
	fJ = yx
	goto iT
iU:
	m.StepsLeft = b - 1
	yA = Fn3469(m, fJ)
	a = m.M
	b = m.StepsLeft
	yB = *(*int32)(unsafe.Add(a, uint32(yA+12)))
	yC = *(*int32)(unsafe.Add(a, uint32(S)))
	kA = yC
	kB = -16 - yB
	goto iV
iX:
	if aS&8192 == 0 {
		goto iZ
	}
	if aS&1073745920 != 0 {
		goto i0
	}
	yH = *(*int32)(unsafe.Add(a, uint32(S+20)))
	bx = yH
	goto d
iZ:
	if S == 0 {
		goto j
	}
	if S&3 != 0 {
		goto j
	}
	if aS&31 != 26 {
		goto j
	}
	if aS&118810 == 53274 {
		goto j
	}
	if aS&131072 != 0 {
		goto i1
	}
	kC = 1610612736
i2:
	fL = kC
i3:
	kD = 66584576
	if fL&kD != kD {
		goto i4
	}
	m.StepsLeft = b - 1
	yF = Fn4352(m, S)
	a = m.M
	b = m.StepsLeft
	bx = yF + fK
	goto d
j:
	yE = *(*int32)(unsafe.Add(a, uint32(S+8)))
	fL = yE
	goto i3
i1:
	kC = 1879048193
	goto i2
i4:
	bx = fK + (int32(uint32(fL)>>17)&508 + 12)
	goto d
i0:
	yG = *(*int32)(unsafe.Add(a, uint32(S+12)))
	bx = yG
	goto d
cx:
	da = R - c5
	db = *(*int32)(unsafe.Add(a, uint32(at+12)))
	kE = base.B2i32(uint32(da) <= uint32(c9-db))
	if uint32(da) <= uint32(c9-db) {
		dd = da
		de = at
		df = kE
		dg = db
		goto p
	}
	dc = da
	fN = kE
	fO = db
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn7499(m, at, dc)
	a = m.M
	b = m.StepsLeft
	yU = m.G1
	if yU == 1 {
		d = s
		e = dc
		f = v
		g = at
		h = fN
		i = R
		j = fO
		k = aq
		l = ar
		n = u
		o = as
		p = 25
		goto a
	}
	goto cA
cB:
	kF = 0
	kG = kF
	w = s + 56
	kH = kF
	x = s + 8
	goto cC
cE:
	yX = *(*int32)(unsafe.Add(a, uint32(w)))
	if yX == 0 {
		goto i5
	}
i6:
	kK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = kK
	by = base.B2i32(kK != 2)
	goto cF
i5:
	kJ = *(*int32)(unsafe.Add(a, uint32(x)))
	yY = base.B2i32(kJ < 0)
	if kJ < 0 {
		dW = D
		dX = yY
		dY = aT
		dZ = aC
		d0 = z
		goto dG
	}
	goto i6
cG:
	kL = yZ
	goto cH
cI:
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(c == 26) != 0 {
		goto i7
	}
	dl = by
i8:
	zy = m.G1
	if zy == 0 {
		goto i9
	}
	kS = dl
	goto cJ
i7:
	dh = 0
	y1 = m.G1
	if y1 == 2 {
		goto ja
	}
	dj = dh
	fP = t
	kM = dh
	kN = dh
jb:
	za = m.G1
	if za == 2 {
		goto jc
	}
	kO = dh
jd:
	zh = m.G1
	if zh == 0 {
		goto je
	}
	fQ = kM
	fR = kN
jf:
	zk = m.G1
	kP = 0
	if base.B2i32(zk == kP)|base.B2i32(kO == kP) != 0 {
		goto jg
	}
	kQ = dj
jh:
	zn = m.G1
	if zn == 0 {
		goto ji
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	zx = m.G1
	if zx == 1 {
		d = s
		e = D
		f = v
		g = by
		h = aT
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 26
		goto a
	}
	dl = kR
	goto i8
ja:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 16
	y5 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(y5)))
	y6 = *(*int32)(unsafe.Add(a, uint32(di)))
	y7 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	y8 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	y9 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = y6
	fP = y7
	kM = y9
	kN = y8
	goto jb
jj:
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = 0
	zq = m.G2
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(zq))) = zs + 4
	zt = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = fQ
	zu = m.G2
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zu))) = zw + 16
	kR = 0
	goto aa
jc:
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd - 4
	ze = m.G2
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	kO = zg
	goto jd
je:
	zi = *(*int32)(unsafe.Add(a, _consts[28]))
	zj = *(*int32)(unsafe.Add(a, _consts[8]))
	fQ = zj
	fR = zi
	goto jf
jg:
	m.StepsLeft = b - 1
	zl = Fn7417(m, fQ, dj, fP, fR)
	a = m.M
	b = m.StepsLeft
	zm = m.G1
	if zm == 1 {
		goto jj
	}
	kQ = zl
	goto jh
ji:
	kR = kQ
	goto aa
i9:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dl
	aE = dl
	dv = aT
	bC = aC
	goto q
cK:
	bz = kS
	goto cL
cM:
	fS = 0
	zB = m.G1
	if zB == 2 {
		goto jk
	}
	dm = bz
	kU = fS
jl:
	zI = m.G1
	if zI == 2 {
		goto jm
	}
	kV = fS
jn:
	zP = m.G1
	if zP == 0 {
		goto jo
	}
	aD = kU
	kX = fS
jp:
	zQ = m.G1
	if zQ == 0 {
		goto jq
	}
jr:
	zS = m.G1
	kY = 0
	if base.B2i32(zS == kY)|base.B2i32(kV == kY) != 0 {
		goto js
	}
	fT = aD
jt:
	zV = m.G1
	if zV == 0 {
		goto ju
	}
jv:
	kZ = fT
jw:
	zW = m.G1
	if zW == 0 {
		goto jx
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	z6 = m.G1
	if z6 == 1 {
		d = s
		e = D
		f = v
		g = bz
		h = aT
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 27
		goto a
	}
	bA = k1
	goto cN
jk:
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE - 8
	zF = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(zF)))
	zG = *(*int32)(unsafe.Add(a, uint32(kT)))
	zH = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	dm = zG
	kU = zH
	goto jl
jy:
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zY))) = 0
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 + 4
	z2 = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(z2)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = dm
	*(*int32)(unsafe.Add(a, uint32(k0)+4)) = aD
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 + 8
	k1 = 0
	goto ab
jm:
	zJ = m.G2
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zL - 4
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	kV = zO
	goto jn
jo:
	kW = *(*int32)(unsafe.Add(a, uint32(dm)))
	aD = kW
	kX = base.B2i32(kW == 0)
	goto jp
jq:
	if kX != 0 {
		goto ac
	}
	if aD&3 != 0 {
		goto ac
	}
	zR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if zR&31 == 5 {
		kZ = aD
		goto jw
	}
ac:
	goto jr
js:
	m.StepsLeft = b - 1
	zT = Fn5985(m, aD, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	zU = m.G1
	if zU == 1 {
		goto jy
	}
	fT = zT
	goto jt
ju:
	*(*int32)(unsafe.Add(a, uint32(dm))) = fT
	goto jv
jx:
	k1 = kZ
	goto ab
cO:
	m.StepsLeft = b - 1
	Fn7454(m, bA)
	a = m.M
	b = m.StepsLeft
	z8 = m.G1
	if z8 == 1 {
		d = s
		e = D
		f = v
		g = bz
		h = bA
		i = t
		j = w
		k = aC
		l = z
		n = u
		o = x
		p = 28
		goto a
	}
	goto cP
cQ:
	k2 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	k3 = base.B2i32(t <= dn)
	if t <= dn {
		aE = k2
		dv = dn
		bC = k3
		goto q
	}
	au = k2
	do = dn
	fU = k3
	goto cR
cS:
	dp = 0
	Ab = m.G1
	if Ab == 2 {
		goto jz
	}
	T = au
	k4 = dp
	k5 = dp
jA:
	Aj = m.G1
	if Aj == 2 {
		goto jB
	}
	k6 = dp
jC:
	Aq = m.G1
	if Aq == 0 {
		goto jD
	}
	dq = k4
	fW = k5
	k8 = dp
jE:
	Ar = m.G1
	if Ar == 0 {
		goto jF
	}
	fX = dq
	dr = fW
jG:
	As = m.G1
	if dr != 0 {
		goto jH
	}
	lb = 1
jI:
	fY = 0
	At = m.G1
	if base.B2i32(At == fY)|base.B2i32(k6 == fY) != 0 {
		goto jJ
	}
	lc = fY
jK:
	if lc != 0 {
		goto jL
	}
	fZ = fX
jM:
	Aw = m.G1
	if Aw == 0 {
		goto jN
	}
	ld = fZ
	le = dr
jO:
	aU = ld
	f0 = le
jP:
	AA = m.G1
	if AA == 0 {
		goto jQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	AO = m.G1
	if AO == 1 {
		d = s
		e = D
		f = v
		g = au
		h = do
		i = t
		j = w
		k = fU
		l = z
		n = u
		o = x
		p = 29
		goto a
	}
	ds = bB
	goto cT
jz:
	Ac = m.G2
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	*(*int32)(unsafe.Add(a, uint32(Ac))) = Ae - 12
	Af = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(Af)))
	Ag = *(*int32)(unsafe.Add(a, uint32(fV)))
	Ah = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	Ai = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	T = Ag
	k4 = Ah
	k5 = Ai
	goto jA
jR:
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = 0
	AH = m.G2
	AI = m.G2
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = AJ + 4
	AK = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = T
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = dr
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN + 12
	bB = 0
	goto e
jB:
	Ak = m.G2
	Al = m.G2
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Am - 4
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	k6 = Ap
	goto jC
jD:
	k7 = *(*int32)(unsafe.Add(a, uint32(T)))
	dq = k7
	fW = -17
	k8 = base.B2i32(uint32(k7&532676608) < 12582912)
	goto jE
jF:
	if k8 != 0 {
		aU = dq
		f0 = fW
		goto jP
	}
	k9 = 127
	la = int32(uint32(dq)>>22) & k9
	fX = la
	dr = base.B2i32(la != k9)
	goto jG
jH:
	lb = As
	goto jI
jJ:
	lc = lb
	goto jK
jL:
	m.StepsLeft = b - 1
	Au = Fn3462(m, T)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		goto jR
	}
	fZ = Au
	goto jM
jN:
	m.StepsLeft = b - 1
	Ax = Fn3469(m, fZ)
	a = m.M
	b = m.StepsLeft
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax+12)))
	Az = *(*int32)(unsafe.Add(a, uint32(T)))
	ld = Az
	le = -16 - Ay
	goto jO
jQ:
	if aU&8192 == 0 {
		goto jS
	}
	if aU&1073745920 != 0 {
		goto jT
	}
	AE = *(*int32)(unsafe.Add(a, uint32(T+20)))
	bB = AE
	goto e
jS:
	if T == 0 {
		goto k
	}
	if T&3 != 0 {
		goto k
	}
	if aU&31 != 26 {
		goto k
	}
	if aU&118810 == 53274 {
		goto k
	}
	if aU&131072 != 0 {
		goto jU
	}
	lf = 1610612736
jV:
	f1 = lf
jW:
	lg = 66584576
	if f1&lg != lg {
		goto jX
	}
	m.StepsLeft = b - 1
	AC = Fn4352(m, T)
	a = m.M
	b = m.StepsLeft
	bB = AC + f0
	goto e
k:
	AB = *(*int32)(unsafe.Add(a, uint32(T+8)))
	f1 = AB
	goto jW
jU:
	lf = 1879048193
	goto jV
jX:
	bB = f0 + (int32(uint32(f1)>>17)&508 + 12)
	goto e
jT:
	AD = *(*int32)(unsafe.Add(a, uint32(T+12)))
	bB = AD
	goto e
cU:
	dt = t - do
	lh = *(*int32)(unsafe.Add(a, uint32(au+12)))
	li = base.B2i32(uint32(dt) <= uint32(ds-lh))
	if uint32(dt) <= uint32(ds-lh) {
		aE = au
		dv = dt
		bC = li
		goto q
	}
	du = dt
	f3 = li
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn7499(m, au, du)
	a = m.M
	b = m.StepsLeft
	AR = m.G1
	if AR == 1 {
		d = s
		e = D
		f = v
		g = au
		h = du
		i = t
		j = w
		k = f3
		l = z
		n = u
		o = x
		p = 30
		goto a
	}
	goto cX
cY:
	AT = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lj = AT
	goto cZ
c0:
	AV = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = AV
	goto c1
c2:
	lk = AW
	goto c3
c4:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(c == 31) != 0 {
		goto jY
	}
jZ:
	BF = m.G1
	if BF != 0 {
		goto j0
	}
	BG = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lx = BG
j1:
	aV = lx
	goto c5
jY:
	dx = 0
	AY = m.G1
	if AY == 2 {
		goto j2
	}
	aF = aE
	ll = dx
	lm = dx
	ln = dx
j3:
	A7 = m.G1
	if A7 == 2 {
		goto j4
	}
	dz = dx
j5:
	Be = m.G1
	if Be == 0 {
		goto j6
	}
	dA = ll
	bD = lm
	f5 = ln
j7:
	Bf = m.G1
	if Bf == 0 {
		goto j8
	}
	f6 = dA
	dB = f5
j9:
	Bg = m.G1
	if dB != 0 {
		goto ka
	}
	lq = 1
kb:
	f7 = 0
	Bh = m.G1
	if base.B2i32(Bh == f7)|base.B2i32(dz == f7) != 0 {
		goto kc
	}
	lr = f7
kd:
	if lr != 0 {
		goto ke
	}
	f8 = f6
kf:
	Bk = m.G1
	if Bk == 0 {
		goto kg
	}
	lt = f8
	lu = dB
kh:
	lv = lt
	dC = lu
ki:
	Bn = m.G1
	if Bn == 0 {
		goto kj
	}
	bE = lv
kk:
	Bp = m.G1
	if base.B2i32(Bp == 0)|base.B2i32(dz == 1) != 0 {
		goto kl
	}
	f9 = bD
km:
	Bs = m.G1
	if Bs != 0 {
		goto kn
	}
	ga = f9 - bE
ko:
	Bt = m.G1
	if base.B2i32(Bt == 0)|base.B2i32(dz == 2) != 0 {
		goto kp
	}
z:
	BE = m.G1
	if BE == 1 {
		d = s
		e = D
		f = v
		g = aE
		h = dw
		i = t
		j = w
		k = bC
		l = z
		n = u
		o = x
		p = 31
		goto a
	}
	goto jZ
j2:
	AZ = m.G2
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(AZ))) = A1 - 16
	A2 = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(A2)))
	A3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	A4 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	A6 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aF = A3
	ll = A6
	lm = A4
	ln = A5
	goto j3
A:
	Bv = m.G2
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)))
	*(*int32)(unsafe.Add(a, uint32(Bw))) = ge
	Bx = m.G2
	By = m.G2
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	*(*int32)(unsafe.Add(a, uint32(Bx))) = Bz + 4
	BA = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(BA)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aF
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = gb
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = gd
	BB = m.G2
	BC = m.G2
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = BD + 16
	goto z
j4:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 4
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	dz = Bd
	goto j5
j6:
	f4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if f4&8192 != 0 {
		goto z
	}
	dA = f4
	bD = base.B2i32(uint32(f4&532676608) < 12582912)
	f5 = 1
	goto j7
j8:
	if bD != 0 {
		lv = dA
		dC = f5
		goto ki
	}
	lo = 127
	lp = int32(uint32(dA)>>22) & lo
	f6 = lp
	dB = base.B2i32(lp != lo)
	goto j9
ka:
	lq = Bg
	goto kb
kc:
	lr = lq
	goto kd
ke:
	m.StepsLeft = b - 1
	Bi = Fn3462(m, aF)
	a = m.M
	b = m.StepsLeft
	Bj = m.G1
	if Bj == 1 {
		gb = f6
		gc = bD
		gd = dB
		ge = 0
		goto A
	}
	f8 = Bi
	goto kf
kg:
	m.StepsLeft = b - 1
	Bl = Fn3469(m, f8)
	a = m.M
	b = m.StepsLeft
	ls = Bl + 12
	Bm = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = ls
	lu = Bm
	goto kh
kj:
	Bo = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	bE = Bo
	goto kk
kl:
	m.StepsLeft = b - 1
	Bq = Fn7413(m, aF)
	a = m.M
	b = m.StepsLeft
	lw = 1
	Br = m.G1
	if Br == lw {
		gb = bE
		gc = bD
		gd = dC
		ge = lw
		goto A
	}
	f9 = Bq
	goto km
kn:
	ga = f9
	goto ko
kp:
	m.StepsLeft = b - 1
	Fn7411(m, aF, bE, ga, dC)
	a = m.M
	b = m.StepsLeft
	Bu = m.G1
	if Bu == 1 {
		gb = bE
		gc = ga
		gd = dC
		ge = 2
		goto A
	}
	goto z
j0:
	lx = aE
	goto j1
c6:
	ly = aV + 16
	BI = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if BI&32 != 0 {
		goto kq
	}
	lz = ly
kr:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	lA = t - D
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = lA
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = lz
	bF = q + 8
	Y = lA
	goto c7
kq:
	BJ = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = BJ
	goto kr
c8:
	gf = 0
	BL = m.G1
	if BL == 2 {
		goto ks
	}
	E = aV
	gg = 2741
	gh = bF
	lB = gf
kt:
	BU = m.G1
	if BU == 2 {
		goto ku
	}
	bG = gf
kv:
	B1 = m.G1
	if B1 != 0 {
		goto kw
	}
	bH = base.B2i32(E == 0)
kx:
	B2 = m.G1
	B3 = m.G1
	if B3 != 0 {
		goto ky
	}
	if bH != 0 {
		aX = E
		bI = bH
		goto B
	}
	if E&3 != 0 {
		aX = E
		bI = bH
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if dF&2048 != 0 {
		aX = E
		bI = dF
		goto B
	}
	dG = dF
	lC = base.B2i32(dF&16415 != 16389)
kz:
	if lC != 0 {
		goto kA
	}
	lD = 1
kB:
	if lD != 0 {
		goto kC
	}
	aW = dG
kD:
	B8 = m.G1
	if B8 == 0 {
		goto kE
	}
kF:
	B9 = m.G1
	if base.B2i32(B9 == 0)|base.B2i32(bG == 1) != 0 {
		goto kG
	}
	gi = E
kH:
	Cc = m.G1
	if Cc == 0 {
		goto kI
	}
	aX = gi
	bI = aW
B:
	Cd = m.G1
	if base.B2i32(Cd == 0)|base.B2i32(bG == 2) != 0 {
		goto kJ
	}
kK:
	Cf = m.G1
	if Cf == 0 {
		goto kL
	}
	lH = aX
	lI = bI
kM:
	Cg = m.G1
	if Cg == 0 {
		goto kN
	}
	gj = lH
kO:
	Ci = m.G1
	if base.B2i32(Ci == 0)|base.B2i32(bG == 3) != 0 {
		goto kP
	}
kQ:
	Ck = m.G1
	if Ck == 0 {
		goto kR
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Cu = m.G1
	if Cu == 1 {
		d = s
		e = D
		f = v
		g = aV
		h = bF
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 32
		goto a
	}
	lK = lJ
	goto c9
ks:
	BM = m.G2
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BM))) = BO - 16
	BP = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(BP)))
	BQ = *(*int32)(unsafe.Add(a, uint32(dE)))
	BR = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	BS = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	BT = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	E = BQ
	gg = BR
	gh = BS
	lB = BT
	goto kt
l:
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = dJ
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp + 4
	Cq = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dH
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = dI
	Cr = m.G2
	Cs = m.G2
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	*(*int32)(unsafe.Add(a, uint32(Cr))) = Ct + 16
	lJ = 0
	goto ad
ku:
	BV = m.G2
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	*(*int32)(unsafe.Add(a, uint32(BV))) = BX - 4
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	bG = B0
	goto kv
kw:
	bH = lB
	goto kx
ky:
	dG = bH
	lC = gf
	goto kz
kA:
	lD = B2
	goto kB
kC:
	B4 = m.G1
	lE = 0
	if base.B2i32(B4 == lE)|base.B2i32(bG == lE) != 0 {
		goto kS
	}
kT:
	B6 = m.G1
	if B6 != 0 {
		goto kU
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(E)))
	lF = B7
kV:
	aW = lF
	goto kD
kS:
	m.StepsLeft = b - 1
	Fn7454(m, E)
	a = m.M
	b = m.StepsLeft
	B5 = m.G1
	if B5 == 1 {
		dH = E
		dI = dG
		dJ = 0
		goto l
	}
	goto kT
kU:
	lF = dG
	goto kV
kE:
	if aW&524288 != 0 {
		lH = E
		lI = aW
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aW | 524288
	goto kF
kG:
	m.StepsLeft = b - 1
	Ca = Fn4044(m, gg, gh, 2920, E)
	a = m.M
	b = m.StepsLeft
	lG = 1
	Cb = m.G1
	if Cb == lG {
		dH = E
		dI = aW
		dJ = lG
		goto l
	}
	gi = Ca
	goto kH
kI:
	lJ = gi
	goto ad
kJ:
	m.StepsLeft = b - 1
	Fn3997(m, aX)
	a = m.M
	b = m.StepsLeft
	Ce = m.G1
	if Ce == 1 {
		dH = aX
		dI = bI
		dJ = 2
		goto l
	}
	goto kK
kL:
	base.Wasm_trap_unreachable()
	for {
	}
kN:
	Ch = *(*int32)(unsafe.Add(a, _consts[33]))
	gj = Ch
	goto kO
kP:
	m.StepsLeft = b - 1
	Fn3887(m, gj, 16859557, 0)
	a = m.M
	b = m.StepsLeft
	Cj = m.G1
	if Cj == 1 {
		dH = gj
		dI = lI
		dJ = 3
		goto l
	}
	goto kQ
kR:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if dL < 0 {
		gE = s
		me = D
		gF = dL
		gG = bF
		gH = Y
		gI = z
		goto dO
	}
	aY = dL
	bJ = D | dL
	goto db
dc:
	if bJ != 0 {
		gk = D
		goto dg
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bK = Cx
	goto dd
de:
	m.StepsLeft = b - 1
	Fn7451(m, bK, 0)
	a = m.M
	b = m.StepsLeft
	Cz = m.G1
	if Cz == 1 {
		d = s
		e = bK
		f = v
		g = aY
		h = bJ
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 33
		goto a
	}
	goto df
dh:
	CC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = gk + aY
	bL = CC
	goto di
dj:
	m.StepsLeft = b - 1
	Fn7451(m, bL, K)
	a = m.M
	b = m.StepsLeft
	CE = m.G1
	if CE == 1 {
		d = s
		e = K
		f = v
		g = aY
		h = bL
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 34
		goto a
	}
	goto dk
dl:
	CG = *(*int32)(unsafe.Add(a, uint32(q)))
	dM = base.B2i32(CG == 3145728)
	goto dm
dn:
	if dM != 0 {
		lO = dM
		dP = bL
		aZ = z
		goto dt
	}
	lL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lM = lL + 16
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+1)))
	if CI&32 != 0 {
		goto kW
	}
	gl = lM
kX:
	dN = K + gl
	dO = gl + z
	goto do
kW:
	CJ = *(*int32)(unsafe.Add(a, uint32(lM)))
	gl = CJ
	goto kX
dp:
	m.StepsLeft = b - 1
	CL = Fn7429(m, dO, dN, u, q)
	a = m.M
	b = m.StepsLeft
	CM = m.G1
	if CM == 1 {
		d = s
		e = K
		f = v
		g = dN
		h = dO
		i = t
		j = w
		k = Y
		l = z
		n = u
		o = x
		p = 35
		goto a
	}
	gm = CL
	goto dq
dr:
	lN = z
	goto ds
du:
	CP = base.B2i32(K < t)
	if K < t {
		aG = s
		gP = K
		bN = CP
		a2 = dP
		a3 = Y
		a4 = aZ
		goto H
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = CQ
	goto dv
dw:
	dQ = 0
	CS = m.G1
	if CS == 2 {
		goto kY
	}
	U = av
	lP = dQ
	lQ = dQ
kZ:
	C0 = m.G1
	if C0 == 2 {
		goto k0
	}
	lR = dQ
k1:
	C7 = m.G1
	if C7 == 0 {
		goto k2
	}
	dR = lP
	gp = lQ
	lT = dQ
k3:
	C8 = m.G1
	if C8 == 0 {
		goto k4
	}
	gq = dR
	dS = gp
k5:
	C9 = m.G1
	if dS != 0 {
		goto k6
	}
	lW = 1
k7:
	gr = 0
	Da = m.G1
	if base.B2i32(Da == gr)|base.B2i32(lR == gr) != 0 {
		goto k8
	}
	lX = gr
k9:
	if lX != 0 {
		goto la
	}
	gs = gq
lb:
	Dd = m.G1
	if Dd == 0 {
		goto lc
	}
	lY = gs
	lZ = dS
ld:
	a0 = lY
	gt = lZ
le:
	Dh = m.G1
	if Dh == 0 {
		goto lf
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Dv = m.G1
	if Dv == 1 {
		d = s
		e = K
		f = v
		g = av
		h = dP
		i = t
		j = w
		k = Y
		l = aZ
		n = u
		o = x
		p = 36
		goto a
	}
	a1 = bM
	goto dx
kY:
	CT = m.G2
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	*(*int32)(unsafe.Add(a, uint32(CT))) = CV - 12
	CW = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(CW)))
	CX = *(*int32)(unsafe.Add(a, uint32(gn)))
	CY = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	U = CX
	lP = CY
	lQ = CZ
	goto kZ
lg:
	Dm = m.G2
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	*(*int32)(unsafe.Add(a, uint32(Dn))) = 0
	Do = m.G2
	Dp = m.G2
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)))
	*(*int32)(unsafe.Add(a, uint32(Do))) = Dq + 4
	Dr = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = U
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = dS
	Ds = m.G2
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Du + 12
	bM = 0
	goto f
k0:
	C1 = m.G2
	C2 = m.G2
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	*(*int32)(unsafe.Add(a, uint32(C1))) = C3 - 4
	C4 = m.G2
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)))
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	lR = C6
	goto k1
k2:
	lS = *(*int32)(unsafe.Add(a, uint32(U)))
	dR = lS
	gp = -17
	lT = base.B2i32(uint32(lS&532676608) < 12582912)
	goto k3
k4:
	if lT != 0 {
		a0 = dR
		gt = gp
		goto le
	}
	lU = 127
	lV = int32(uint32(dR)>>22) & lU
	gq = lV
	dS = base.B2i32(lV != lU)
	goto k5
k6:
	lW = C9
	goto k7
k8:
	lX = lW
	goto k9
la:
	m.StepsLeft = b - 1
	Db = Fn3462(m, U)
	a = m.M
	b = m.StepsLeft
	Dc = m.G1
	if Dc == 1 {
		goto lg
	}
	gs = Db
	goto lb
lc:
	m.StepsLeft = b - 1
	De = Fn3469(m, gs)
	a = m.M
	b = m.StepsLeft
	Df = *(*int32)(unsafe.Add(a, uint32(De+12)))
	Dg = *(*int32)(unsafe.Add(a, uint32(U)))
	lY = Dg
	lZ = -16 - Df
	goto ld
lf:
	if a0&8192 == 0 {
		goto lh
	}
	if a0&1073745920 != 0 {
		goto li
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(U+20)))
	bM = Dl
	goto f
lh:
	if U == 0 {
		goto m
	}
	if U&3 != 0 {
		goto m
	}
	if a0&31 != 26 {
		goto m
	}
	if a0&118810 == 53274 {
		goto m
	}
	if a0&131072 != 0 {
		goto lj
	}
	l3 = 1610612736
lk:
	gu = l3
ll:
	l4 = 66584576
	if gu&l4 != l4 {
		goto lm
	}
	m.StepsLeft = b - 1
	Dj = Fn4352(m, U)
	a = m.M
	b = m.StepsLeft
	bM = Dj + gt
	goto f
m:
	Di = *(*int32)(unsafe.Add(a, uint32(U+8)))
	gu = Di
	goto ll
lj:
	l3 = 1879048193
	goto lk
lm:
	bM = gt + (int32(uint32(gu)>>17)&508 + 12)
	goto f
li:
	Dk = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bM = Dk
	goto f
dy:
	Dx = *(*int32)(unsafe.Add(a, uint32(av+12)))
	dT = base.B2i32(uint32(Dx+1024) <= uint32(a1))
	goto dz
dA:
	if dT != 0 {
		gy = a1
		gz = dT
		goto dE
	}
	l5 = 1024
	if uint32(a1) <= uint32(l5) {
		goto ln
	}
	dU = a1
lo:
	gw = 8388608
	Dz = base.B2i32(uint32(dU) < uint32(gw))
	if uint32(dU) < uint32(gw) {
		goto lp
	}
	l6 = gw
lq:
	dV = l6
	gx = Dz
	goto dB
ln:
	dU = l5
	goto lo
lp:
	l6 = dU
	goto lq
dC:
	m.StepsLeft = b - 1
	Fn7499(m, av, dV)
	a = m.M
	b = m.StepsLeft
	DB = m.G1
	if DB == 1 {
		d = s
		e = K
		f = v
		g = av
		h = dV
		i = t
		j = w
		k = gx
		l = aZ
		n = u
		o = x
		p = 37
		goto a
	}
	goto dD
dF:
	D = K
	kI = av
	aT = gy
	t = t + 1024
	aC = gz
	z = aZ
	goto cD
dH:
	gA = 0
	DE = m.G1
	if DE == 2 {
		goto lr
	}
	l8 = gA
	l9 = gA
ls:
	DL = m.G1
	if DL == 2 {
		goto lt
	}
	ma = gA
lu:
	DS = m.G1
	if DS == 0 {
		goto lv
	}
	gC = l8
	gD = l9
lw:
	DU = m.G1
	mc = 0
	if base.B2i32(DU == mc)|base.B2i32(ma == mc) != 0 {
		goto lx
	}
ly:
	DW = m.G1
	if DW == 0 {
		goto lz
	}
ae:
	D6 = m.G1
	if D6 == 1 {
		d = s
		e = dW
		f = v
		g = dX
		h = dY
		i = t
		j = w
		k = dZ
		l = d0
		n = u
		o = x
		p = 38
		goto a
	}
	goto dI
lr:
	DF = m.G2
	DG = m.G2
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	*(*int32)(unsafe.Add(a, uint32(DF))) = DH - 8
	DI = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(DI)))
	DJ = *(*int32)(unsafe.Add(a, uint32(l7)))
	DK = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l8 = DK
	l9 = DJ
	goto ls
lA:
	DX = m.G2
	DY = *(*int32)(unsafe.Add(a, uint32(DX)))
	*(*int32)(unsafe.Add(a, uint32(DY))) = 0
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 4
	D2 = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(D2)))
	*(*int32)(unsafe.Add(a, uint32(md))) = gD
	*(*int32)(unsafe.Add(a, uint32(md)+4)) = gC
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 + 8
	goto ae
lt:
	DM = m.G2
	DN = m.G2
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	*(*int32)(unsafe.Add(a, uint32(DM))) = DO - 4
	DP = m.G2
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)))
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	ma = DR
	goto lu
lv:
	DT = m.G0
	gB = DT - 16
	m.G0 = gB
	mb = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = mb
	gC = mb
	gD = gB
	goto lw
lx:
	m.StepsLeft = b - 1
	Fn7977(m, gC)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		goto lA
	}
	goto ly
lz:
	m.G0 = gD + 16
	goto ae
dJ:
	D8 = *(*int32)(unsafe.Add(a, _consts[34]))
	d1 = D8
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn3887(m, d1, 17960544, 0)
	a = m.M
	b = m.StepsLeft
	Ea = m.G1
	if Ea == 1 {
		d = d1
		e = dW
		f = v
		g = dX
		h = dY
		i = t
		j = w
		k = dZ
		l = d0
		n = u
		o = x
		p = 39
		goto a
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	Ed = *(*int32)(unsafe.Add(a, _consts[35]))
	Ee = *(*int32)(unsafe.Add(a, uint32(gE+24)))
	d2 = Ee
	d3 = Ed
	goto dQ
dR:
	Eg = m.G1
	if Eg == 2 {
		goto lB
	}
	d4 = 16901993
	gK = d3
	gL = d2
lC:
	Eo = m.G1
	if Eo == 2 {
		goto lD
	}
	gM = 0
lE:
	Ev = m.G1
	mf = 0
	if base.B2i32(Ev == mf)|base.B2i32(gM == mf) != 0 {
		goto lF
	}
	gN = d4
lG:
	Ey = m.G1
	if base.B2i32(Ey == 0)|base.B2i32(gM == 1) != 0 {
		goto lH
	}
lI:
	EA = m.G1
	if EA == 0 {
		goto lJ
	}
lK:
	EK = m.G1
	if EK == 1 {
		d = d2
		e = d3
		f = v
		g = gF
		h = gG
		i = t
		j = w
		k = gH
		l = gI
		n = u
		o = x
		p = 40
		goto a
	}
	goto dS
lB:
	Eh = m.G2
	Ei = m.G2
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	*(*int32)(unsafe.Add(a, uint32(Eh))) = Ej - 12
	Ek = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(Ek)))
	El = *(*int32)(unsafe.Add(a, uint32(gJ)))
	Em = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	En = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	d4 = El
	gK = Em
	gL = En
	goto lC
af:
	EB = m.G2
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	*(*int32)(unsafe.Add(a, uint32(EC))) = mi
	ED = m.G2
	EE = m.G2
	EF = *(*int32)(unsafe.Add(a, uint32(EE)))
	*(*int32)(unsafe.Add(a, uint32(ED))) = EF + 4
	EG = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(EG)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = mh
	*(*int32)(unsafe.Add(a, uint32(gO)+4)) = gK
	*(*int32)(unsafe.Add(a, uint32(gO)+8)) = gL
	EH = m.G2
	EI = m.G2
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	*(*int32)(unsafe.Add(a, uint32(EH))) = EJ + 12
	goto lK
lD:
	Ep = m.G2
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Ep))) = Er - 4
	Es = m.G2
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	gM = Eu
	goto lE
lF:
	m.StepsLeft = b - 1
	Ew = Fn3993(m, d4, gK, gL)
	a = m.M
	b = m.StepsLeft
	Ex = m.G1
	if Ex == 1 {
		mh = d4
		mi = 0
		goto af
	}
	gN = Ew
	goto lG
lH:
	m.StepsLeft = b - 1
	Fn4016(m, gN)
	a = m.M
	b = m.StepsLeft
	mg = 1
	Ez = m.G1
	if Ez == mg {
		mh = gN
		mi = mg
		goto af
	}
	goto lI
lJ:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	EN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = EN
	bO = base.B2i32(v != 2)
	goto dV
dW:
	mj = EO
	goto dX
dY:
	d5 = 0
	EQ = m.G1
	if EQ == 2 {
		goto lL
	}
	V = al
	mk = d5
	ml = d5
lM:
	EY = m.G1
	if EY == 2 {
		goto lN
	}
	mm = d5
lO:
	E5 = m.G1
	if E5 == 0 {
		goto lP
	}
	d6 = mk
	gR = ml
	mo = d5
lQ:
	E6 = m.G1
	if E6 == 0 {
		goto lR
	}
	gS = d6
	d7 = gR
lS:
	E7 = m.G1
	if d7 != 0 {
		goto lT
	}
	mr = 1
lU:
	gT = 0
	E8 = m.G1
	if base.B2i32(E8 == gT)|base.B2i32(mm == gT) != 0 {
		goto lV
	}
	ms = gT
lW:
	if ms != 0 {
		goto lX
	}
	gU = gS
lY:
	Fb = m.G1
	if Fb == 0 {
		goto lZ
	}
	mt = gU
	mu = d7
l0:
	a5 = mt
	gV = mu
l1:
	Ff = m.G1
	if Ff == 0 {
		goto l2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Ft = m.G1
	if Ft == 1 {
		d = aG
		e = al
		f = bO
		g = bN
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 41
		goto a
	}
	bQ = bP
	goto dZ
lL:
	ER = m.G2
	ES = m.G2
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	*(*int32)(unsafe.Add(a, uint32(ER))) = ET - 12
	EU = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(EU)))
	EV = *(*int32)(unsafe.Add(a, uint32(gQ)))
	EW = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	EX = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	V = EV
	mk = EW
	ml = EX
	goto lM
l3:
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = 0
	Fm = m.G2
	Fn = m.G2
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	*(*int32)(unsafe.Add(a, uint32(Fm))) = Fo + 4
	Fp = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(Fp)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = V
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(gX)+8)) = d7
	Fq = m.G2
	Fr = m.G2
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	*(*int32)(unsafe.Add(a, uint32(Fq))) = Fs + 12
	bP = 0
	goto g
lN:
	EZ = m.G2
	E0 = m.G2
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	*(*int32)(unsafe.Add(a, uint32(EZ))) = E1 - 4
	E2 = m.G2
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)))
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	mm = E4
	goto lO
lP:
	mn = *(*int32)(unsafe.Add(a, uint32(V)))
	d6 = mn
	gR = -17
	mo = base.B2i32(uint32(mn&532676608) < 12582912)
	goto lQ
lR:
	if mo != 0 {
		a5 = d6
		gV = gR
		goto l1
	}
	mp = 127
	mq = int32(uint32(d6)>>22) & mp
	gS = mq
	d7 = base.B2i32(mq != mp)
	goto lS
lT:
	mr = E7
	goto lU
lV:
	ms = mr
	goto lW
lX:
	m.StepsLeft = b - 1
	E9 = Fn3462(m, V)
	a = m.M
	b = m.StepsLeft
	Fa = m.G1
	if Fa == 1 {
		goto l3
	}
	gU = E9
	goto lY
lZ:
	m.StepsLeft = b - 1
	Fc = Fn3469(m, gU)
	a = m.M
	b = m.StepsLeft
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc+12)))
	Fe = *(*int32)(unsafe.Add(a, uint32(V)))
	mt = Fe
	mu = -16 - Fd
	goto l0
l2:
	if a5&8192 == 0 {
		goto l4
	}
	if a5&1073745920 != 0 {
		goto l5
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(V+20)))
	bP = Fj
	goto g
l4:
	if V == 0 {
		goto n
	}
	if V&3 != 0 {
		goto n
	}
	if a5&31 != 26 {
		goto n
	}
	if a5&118810 == 53274 {
		goto n
	}
	if a5&131072 != 0 {
		goto l6
	}
	mv = 1610612736
l7:
	gW = mv
l8:
	mw = 66584576
	if gW&mw != mw {
		goto l9
	}
	m.StepsLeft = b - 1
	Fh = Fn4352(m, V)
	a = m.M
	b = m.StepsLeft
	bP = Fh + gV
	goto g
n:
	Fg = *(*int32)(unsafe.Add(a, uint32(V+8)))
	gW = Fg
	goto l8
l6:
	mv = 1879048193
	goto l7
l9:
	bP = gV + (int32(uint32(gW)>>17)&508 + 12)
	goto g
l5:
	Fi = *(*int32)(unsafe.Add(a, uint32(V+12)))
	bP = Fi
	goto g
d0:
	gY = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if uint32(bQ-gY) < 4097 {
		am = al
		d9 = bQ
		gZ = gY
		goto I
	}
	d8 = gY
	goto d1
d2:
	m.StepsLeft = b - 1
	Fw = Fn7418(m, al, d8)
	a = m.M
	b = m.StepsLeft
	Fx = m.G1
	if Fx == 1 {
		d = aG
		e = al
		f = bQ
		g = d8
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 42
		goto a
	}
	mx = Fw
	goto d3
d4:
	Fz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	my = Fz
	goto d5
d6:
	FB = *(*int32)(unsafe.Add(a, uint32(aG+68)))
	bR = FB
	goto d7
d8:
	mz = FC
	goto d9
ea:
	FD = m.G1
	if base.B2i32(FD == 0)|base.B2i32(c == 43) != 0 {
		goto ma
	}
	mJ = bR
mb:
	g6 = mJ
	goto eb
ma:
	g0 = 0
	FE = m.G1
	if FE == 2 {
		goto mc
	}
	mB = g0
	mC = g0
md:
	FL = m.G1
	if FL == 2 {
		goto me
	}
	mD = g0
mf:
	FS = m.G1
	if FS == 0 {
		goto mg
	}
	ea = mC
mh:
	FU = m.G1
	if FU == 0 {
		goto mi
	}
	g3 = mB
	eb = ea
mj:
	FX = m.G1
	mF = 0
	if base.B2i32(FX == mF)|base.B2i32(mD == mF) != 0 {
		goto mk
	}
	g4 = g3
ml:
	F0 = m.G1
	if F0 == 0 {
		goto mm
	}
	mH = eb
mn:
	ec = mH
C:
	F3 = m.G1
	if F3 == 0 {
		goto mo
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Gd = m.G1
	if Gd == 1 {
		d = aG
		e = am
		f = d9
		g = bR
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 43
		goto a
	}
	mJ = g5
	goto mb
mc:
	FF = m.G2
	FG = m.G2
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	*(*int32)(unsafe.Add(a, uint32(FF))) = FH - 8
	FI = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(FI)))
	FJ = *(*int32)(unsafe.Add(a, uint32(mA)))
	FK = *(*int32)(unsafe.Add(a, uint32(mA)+4))
	mB = FK
	mC = FJ
	goto md
mp:
	F4 = m.G2
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	*(*int32)(unsafe.Add(a, uint32(F5))) = 0
	F6 = m.G2
	F7 = m.G2
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	*(*int32)(unsafe.Add(a, uint32(F6))) = F8 + 4
	F9 = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = eb
	*(*int32)(unsafe.Add(a, uint32(mI)+4)) = g3
	Ga = m.G2
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	*(*int32)(unsafe.Add(a, uint32(Ga))) = Gc + 8
	g5 = 0
	goto D
me:
	FM = m.G2
	FN = m.G2
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	*(*int32)(unsafe.Add(a, uint32(FM))) = FO - 4
	FP = m.G2
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	mD = FR
	goto mf
mg:
	FT = *(*int32)(unsafe.Add(a, _consts[29]))
	ea = FT
	goto mh
mi:
	if ea != 0 {
		ec = ea
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[30]))
	if !(0 <= g1) {
		g3 = g1
		eb = 0
		goto mj
	}
	mE = g1 & 16777215
	FV = *(*int32)(unsafe.Add(a, _consts[31]))
	if mE < FV {
		goto mq
	}
	g2 = 0
mr:
	*(*int32)(unsafe.Add(a, _consts[29])) = g2
	g5 = g2
	goto D
mq:
	FW = *(*int32)(unsafe.Add(a, uint32(mE<<4)+uint32(_consts[32])))
	g2 = FW
	goto mr
mk:
	m.StepsLeft = b - 1
	FY = Fn3508(m)
	a = m.M
	b = m.StepsLeft
	FZ = m.G1
	if FZ == 1 {
		goto mp
	}
	g4 = FY
	goto ml
mm:
	if g4 < 0 {
		ec = eb
		goto C
	}
	mG = g4 & 16777215
	F1 = *(*int32)(unsafe.Add(a, _consts[31]))
	if F1 <= mG {
		ec = 0
		goto C
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(mG<<4)+uint32(_consts[32])))
	mH = F2
	goto mn
mo:
	g5 = ec
	goto D
ec:
	Gf = m.G1
	if Gf == 2 {
		goto ms
	}
	bS = am
	bT = g6
mt:
	Gm = m.G1
	if Gm == 2 {
		goto mu
	}
	g7 = 0
mv:
	Gt = m.G1
	if bT != 0 {
		goto mw
	}
	mL = 1
mx:
	if mL != 0 {
		goto my
	}
	g8 = bS
mz:
	Gy = m.G1
	if Gy == 0 {
		goto mA
	}
	g9 = bT
mB:
	GA = m.G1
	if base.B2i32(GA == 0)|base.B2i32(g7 == 1) != 0 {
		goto mC
	}
mD:
	GD = m.G1
	if GD == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	GN = m.G1
	if GN == 1 {
		d = aG
		e = am
		f = d9
		g = g6
		h = a2
		i = t
		j = w
		k = a3
		l = a4
		n = u
		o = x
		p = 44
		goto a
	}
	goto ed
ms:
	Gg = m.G2
	Gh = m.G2
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)))
	*(*int32)(unsafe.Add(a, uint32(Gg))) = Gi - 8
	Gj = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(Gj)))
	Gk = *(*int32)(unsafe.Add(a, uint32(mK)))
	Gl = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	bS = Gk
	bT = Gl
	goto mt
ag:
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GF))) = mS
	GG = m.G2
	GH = m.G2
	GI = *(*int32)(unsafe.Add(a, uint32(GH)))
	*(*int32)(unsafe.Add(a, uint32(GG))) = GI + 4
	GJ = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(GJ)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mQ
	*(*int32)(unsafe.Add(a, uint32(mT)+4)) = mR
	GK = m.G2
	GL = m.G2
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	*(*int32)(unsafe.Add(a, uint32(GK))) = GM + 8
	goto E
mu:
	Gn = m.G2
	Go = m.G2
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)))
	*(*int32)(unsafe.Add(a, uint32(Gn))) = Gp - 4
	Gq = m.G2
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	g7 = Gs
	goto mv
mw:
	mL = Gt
	goto mx
my:
	Gu = m.G1
	mM = 0
	if base.B2i32(Gu == mM)|base.B2i32(g7 == mM) != 0 {
		goto mE
	}
	mO = bS
mF:
	Gx = m.G1
	if Gx == 0 {
		goto E
	}
	g8 = mO
	goto mz
mE:
	mN = 0
	m.StepsLeft = b - 1
	Gv = Fn3491(m, bS, mN)
	a = m.M
	b = m.StepsLeft
	Gw = m.G1
	if Gw == 1 {
		mQ = bS
		mR = bT
		mS = mN
		goto ag
	}
	mO = Gv
	goto mF
mA:
	Gz = *(*int32)(unsafe.Add(a, uint32(bT+68)))
	g9 = Gz & 16777215
	goto mB
mC:
	m.StepsLeft = b - 1
	GB = Fn3491(m, g8, g9)
	a = m.M
	b = m.StepsLeft
	mP = 1
	GC = m.G1
	if GC == mP {
		mQ = g8
		mR = g9
		mS = mP
		goto ag
	}
	goto mD
ee:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	GP = *(*int32)(unsafe.Add(a, uint32(q)))
	GQ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = GP | GQ&-3145729
	GR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mU = GR
	goto ef
eg:
	m.G0 = q + 32
	m.StepsLeft = b
	return mV
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, jn, jo, jp, jq, jr, T, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var B, ak, cC, e3, e4, e5, e6, e7, e8, jB, jC, jD, jE, jF, jG, jH int32
	var ac, jI, jJ, e9, cD, fa, bx, jK, jL, fb, a4, C, cE, by, bz, cF int32
	var jM, fc, jN, jO, h, jP, bA, fd, fe, cG, ff, fg, fh, cH, jQ, jR int32
	var fi, fj, jS, fk, cI, cJ, bB, aI, ad, jT, jU, fl, jV, D, jW, jX int32
	var jY, jZ, j0, j1, j2, fm, j3, j4, j, fn, j5, j6, cK, j7, j8, j9 int32
	var ka, kb, kc, kd, ke, fo, kf, fp, kg, cL, kh, fq, ki, kj, kk, kl int32
	var km, kn, ko, fr, kp, kq, kr, fs, ks, cM, kt, aJ, ku, kv, al, kw int32
	var a5, kx, ky, kz, kA, kB, bC, kC, kD, kE, kF, bD, ft, fu, fv, kG int32
	var kH, kI, kJ, kK, kL, kM, fw, kN, kO, fx, fy, fz, fA, kP, fB, fC int32
	var fD, kQ, kR, kS, cN, fE, cO, cP, cQ, fF, fG, cR, kT, fH, kU, kV int32
	var kW, kX, kY, kZ, k0, k1, bE, k2, k3, k4, fI, k5, a6, k6, fJ, k7 int32
	var cS, k8, fK, cT, cU, fL, k9, a7, la, lb, bF, lc, bG, ld, cV, le int32
	var lf, lg, lh, li, cW, lj, lk, ll, am, fM, fN, lm, ln, lo, lp, lq int32
	var lr, ls, fO, lt, bH, cX, fP, fQ, lu, cY, fR, lv, fS, fT, cZ, c0 int32
	var lw, fU, lx, ly, lz, lA, lB, lC, lD, lE, lF, c1, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, lP, lQ, lR, c2, lS, lT, lU, lV, lW, lX, lY int32
	var fV, lZ, fW, l3, c3, l4, fX, l5, l6, l7, l8, l9, ma, mb, fY, mc int32
	var md, me, mf, mg, mh, mi, c4, aK, fZ, mj, f0, c5, mk, ml, mm, mn int32
	var mo, mp, an, mq, mr, ms, mt, mu, mv, mw, c6, aL, ae, f1, f2, f3 int32
	var f4, mx, my, mz, mA, mB, mC, mD, a8, mE, mF, f5, f6, c7, f7, aM int32
	var bI, aN, a9, c8, mG, mH, f8, mI, mJ, mK, mL, mM, U, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, k, f9, ga, c9, da, db, dc, dd, E, mW int32
	var mX, mY, mZ, m0, m1, m2, i, m3, gb, gc, de, c, m4, gd, df, m5 int32
	var m6, m7, m8, m9, ge, na, nb, dg, dh, nc, nd, ne, nf, ng, nh, ni int32
	var di, nj, gf, nk, nl, dj, nm, nn, gg, no, aO, np, gh, gi, nq, nr int32
	var ns, nt, nu, nv, gj, nw, nx, ny, gk, nz, aP, nA, ba, dk, gl, gm int32
	var gn, dl, nB, nC, gp, nD, dm, aQ, dn, bJ, P, Q, nE, nF, gq, nG int32
	var V, nH, nI, nJ, nK, nL, nM, nN, gr, nO, nP, l, gs, nQ, nR, do int32
	var nS, nT, nU, nV, nW, nX, nY, nZ, gt, n0, gu, n1, dp, n2, gv, n3 int32
	var n4, n5, n6, n7, n8, n9, gw, oa, ob, oc, gx, od, aR, oe, gy, bK int32
	var bb, of, og, oh, oi, bL, oj, dq, ok, gz, dr, ds, gA, ol, bc, om int32
	var on, bM, oo, bN, op, oq, dt, or, gB, os, ot, e, ou, ov, gC, ao int32
	var W, bd, ow, gD, ox, oy, oz, bO, oA, oB, oC, oD, du, oE, bP, oF int32
	var oG, be, gE, oH, oI, oJ, dv, oK, dw, oL, dx, oM, oN, oO, oP, oQ int32
	var gF, oR, oS, dy, dz, oT, oU, oV, oW, oX, oY, oZ, dA, o0, gG, o1 int32
	var o2, dB, o3, o4, gH, o5, aS, o6, gI, gJ, o7, o8, o9, pa, pb, pc int32
	var gK, pd, pe, pf, gL, pg, dC, ph, bf, dD, gM, gN, gO, dE, gP, pi int32
	var gQ, gR, pj, dF, gS, X, dG, aT, bQ, ap, bR, pk, pl, pm, af, pn int32
	var po, pp, pq, pr, ps, pt, gT, pu, pv, n, gU, pw, px, dH, py, pz int32
	var pA, pB, pC, pD, pE, pF, gV, pG, gW, pH, dI, pI, gX, pJ, pK, pL int32
	var pM, pN, pO, pP, gY, pQ, pR, pS, gZ, pT, aq, pU, bg, pV, pW, bS int32
	var pX, bh, pY, pZ, p0, p1, p2, bT, p3, p4, p5, p6, bU, g0, g1, g2 int32
	var p7, p8, p9, qa, qb, qc, qd, g3, qe, qf, g4, g5, g6, g7, qg, g8 int32
	var g9, ha, qh, qi, qj, dJ, hb, dK, dL, dM, hc, hd, dN, qk, he, ql int32
	var qm, qn, qo, qp, qq, qr, qs, bV, qt, qu, qv, hf, qw, dO, qx, qy int32
	var bW, dP, qz, hg, bX, dQ, qA, qB, qC, dR, qD, qE, qF, hh, hi, hj int32
	var hk, ar, bY, dS, bZ, qG, qH, dT, qI, hl, dU, dV, hm, qJ, bi, qK int32
	var qL, b0, qM, dW, qN, qO, dX, as, bj, ag, b1, b2, bk, b3, qP, qQ int32
	var aU, qR, bl, qS, qT, qU, qV, qW, b4, qX, qY, qZ, q0, b5, hn, ho int32
	var hp, q1, q2, q3, q4, q5, q6, q7, hq, q8, q9, hr, hs, ht, hu, ra int32
	var hv, hw, hx, rb, rc, rd, dY, hy, dZ, d0, d1, hz, hA, d2, re, hB int32
	var rf, rg, rh, ri, rj, rk, rl, rm, b6, rn, ro, rp, hC, rq, b7, rr int32
	var rs, d3, rt, hD, d4, d5, hE, ru, bm, rv, rw, b8, rx, ry, rz, rA int32
	var rB, rC, rD, rE, rF, rG, rH, d6, rI, rJ, rK, rL, rM, rN, rO, hF int32
	var rP, hG, rQ, d7, rR, hH, rS, rT, rU, rV, rW, rX, rY, hI, rZ, r0 int32
	var r1, r2, r3, r4, r5, hJ, d8, hK, hL, hM, hN, d9, hO, hP, r6, r7 int32
	var r8, r9, sa, sb, sc, sd, ea, se, sf, sg, sh, si, sj, sk, hQ, sl int32
	var hR, sm, eb, sn, hS, so, sp, sq, sr, ss, st, su, hT, sv, sw, sx int32
	var sy, sz, sA, sB, o, p, q, r, s, t, u, v, w, x, sC, sD int32
	var sE, sF, sG, sH, Y, sI, sJ, sK, hU, sL, ec, sM, z, sN, bn, b9 int32
	var sO, ed, sP, ee, ef, aV, sQ, hV, sR, hW, sS, ca, sT, hX, eg, sU int32
	var at, sV, sW, sX, sY, sZ, ah, s0, s1, s2, s3, s4, s5, s6, s7, eh int32
	var hY, A, hZ, S, aW, cb, R, s8, s9, ta, tb, tc, td, te, F, tf int32
	var tg, h0, d, aX, th, h1, ei, ti, tj, tk, tl, tm, h2, tn, to, ej int32
	var ek, tp, tq, tr, ts, tt, tu, tv, el, tw, h3, tx, ty, em, tz, tA int32
	var h4, tB, aY, tC, h5, h6, tD, tE, tF, tG, tH, tI, h7, tJ, tK, tL int32
	var h8, tM, en, tN, h9, tO, cc, tP, tQ, ia, tR, eo, tS, cd, tT, tU int32
	var bo, ce, tV, ib, tW, ic, tX, tY, f, tZ, id, t0, Z, bp, au, t1 int32
	var ie, t2, t3, t4, cf, t5, t6, ig, t7, t8, ep, t9, cg, ua, ub, bq int32
	var ih, uc, ud, ue, eq, uf, er, ug, es, uh, ui, uj, uk, ul, ii, um int32
	var un, et, eu, uo, up, uq, ur, us, ut, uu, ev, uv, ij, uw, ux, ew int32
	var uy, uz, ik, uA, aZ, uB, il, im, uC, uD, uE, uF, uG, uH, in, uI int32
	var uJ, uK, io, uL, ex, uM, br, uN, bs, ip, iq, ir, ey, uO, uP, is int32
	var uQ, ez, eA, ch, ci, a0, aa, uR, uS, uT, ai, uU, uV, uW, uX, uY int32
	var uZ, u0, it, u1, u2, y, iu, u3, u4, eB, u5, u6, u7, u8, u9, va int32
	var vb, vc, iv, vd, iw, ve, eC, vf, ix, vg, vh, vi, vj, vk, vl, vm int32
	var iy, vn, vo, vp, iz, vq, av, vr, bt, vs, vt, cj, vu, bu, vv, vw int32
	var vx, vy, vz, ck, vA, vB, vC, vD, cl, iA, iB, iC, vE, vF, vG, vH int32
	var vI, vJ, vK, iD, vL, vM, iE, iF, iG, iH, vN, iI, iJ, iK, vO, vP int32
	var vQ, eD, iL, eE, eF, eG, iM, iN, eH, vR, iO, vS, vT, vU, vV, vW int32
	var vX, vY, vZ, cm, v0, v1, v2, iP, v3, eI, v4, v5, cn, eJ, v6, iQ int32
	var co, eK, v7, v8, v9, eL, wa, wb, wc, iR, iS, iT, iU, aw, eM, cp int32
	var cq, wd, we, eN, wf, iV, eO, eP, iW, wg, bv, wh, wi, cr, wj, eQ int32
	var wk, wl, iX, iY, eR, iZ, i0, i1, i2, wm, i3, i4, i5, eS, i6, i7 int32
	var eT, wn, wo, wp, wq, wr, ws, wt, wu, eU, wv, ww, wx, wy, wz, wA int32
	var wB, i8, wC, i9, wD, eV, wE, ja, wF, wG, wH, wI, wJ, wK, wL, jb int32
	var wM, wN, wO, wP, wQ, wR, wS, G, H, I, J, K, L, N, O, wT int32
	var wU, wV, wW, wX, wY, aj, wZ, w0, w1, jc, w2, cs, w3, jd, je, a1 int32
	var a2, a3, w4, w5, jf, eW, jg, w6, w7, eX, eY, ct, w8, jh, ax, ji int32
	var w9, xa, xb, xc, xd, jj, jk, xe, cu, eZ, xf, xg, xh, cv, cw, cx int32
	var cy, cz, xi, xj, xk, xl, xm, xn, ay, xo, xp, xq, xr, xs, xt, cA int32
	var xu, e0, xv, jl, e1, e2, jm, xw, bw, xx, xy, cB, xz, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, xA, xB, xC, xD, xE, xF, ab, xG, xH, xI int32
	g = 0
	jn = m.G1
	if jn == 2 {
		goto T
	}
	B = l0
	ak = l1
	cC = l2
	e3 = g
	e4 = g
	e5 = g
	e6 = g
	e7 = g
	e8 = g
U:
	jB = m.G1
	if jB == 2 {
		goto V
	}
	ac = g
W:
	jI = m.G1
	if jI == 0 {
		goto X
	}
	a4 = e3
	C = e4
	cE = e5
	by = e6
	bz = e7
	cF = e8
Y:
	jM = m.G1
	fc = 0
	if base.B2i32(jM == fc)|base.B2i32(ac == fc) != 0 {
		goto Z
	}
	h = cE
aa:
	jP = m.G1
	if jP == 0 {
		goto ab
	}
	cJ = a4
	bB = by
	aI = bz
	ad = cF
ac:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(ac == 1) != 0 {
		goto ad
	}
	D = cJ
ae:
	jW = m.G1
	if jW == 0 {
		goto af
	}
ag:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(ac == 2) != 0 {
		goto ah
	}
	cM = bB
ai:
	kt = m.G1
	if kt != 0 {
		goto aj
	}
	aJ = base.B2i32(cM == 0)
ak:
	ku = m.G1
	if ku == 0 {
		goto al
	}
	al = C
am:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(ac == 3) != 0 {
		goto an
	}
	a6 = aI
ao:
	k6 = m.G1
	if k6 == 0 {
		goto ap
	}
	bG = ak
aq:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(ac == 4) != 0 {
		goto ar
	}
as:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(ac == 5) != 0 {
		goto at
	}
au:
	mi = m.G1
	if mi == 0 {
		goto av
	}
	c4 = bG
	aK = al
	fZ = a6
aw:
	mj = m.G1
	if mj == 0 {
		goto ax
	}
	c5 = B
ay:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(ac == 6) != 0 {
		goto az
	}
aA:
	xs = m.G1
	if xs == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 36
	jr = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(T)))
	jt = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(T)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(T)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(T)+20))
	jx = *(*int32)(unsafe.Add(a, uint32(T)+24))
	jy = *(*int32)(unsafe.Add(a, uint32(T)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(T)+32))
	jA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	B = js
	ak = jA
	cC = jt
	e3 = ju
	e4 = jv
	e5 = jw
	e6 = jx
	e7 = jy
	e8 = jz
	goto U
c:
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = aH
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE + 4
	xF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = aG
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI + 36
	m.StepsLeft = b
	return 0
V:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ac = jH
	goto W
X:
	jJ = m.G0
	e9 = jJ - 32
	m.G0 = e9
	cD = 0
	fa = B + 28
	bx = *(*int32)(unsafe.Add(a, uint32(fa)))
	jK = base.B2i32(bx == cD)
	if bx == cD {
		goto aC
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	fb = jL
aD:
	a4 = fb
	C = e9
	cE = bx
	by = fa
	bz = cD
	cF = jK
	goto Y
aC:
	fb = 0
	goto aD
Z:
	m.StepsLeft = b - 1
	jN = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		az = B
		aA = ak
		aB = a4
		aC = C
		aD = cE
		aE = by
		aF = bz
		aG = cF
		aH = 0
		goto c
	}
	h = jN
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 2
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a4 + 100
	fd = a4 + 104
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fe
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(bA)
	cG = 12
	ff = h + cG
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bA
	fg = *(*int32)(unsafe.Add(a, uint32(B+cG)))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(by)))
	cH = *(*int32)(unsafe.Add(a, uint32(fh+16)))
	jQ = *(*int32)(unsafe.Add(a, uint32(cH+44)))
	jR = *(*int32)(unsafe.Add(a, uint32(fh+cG)))
	fi = base.B2i32(jQ != jR)
	if fi == bA {
		goto aE
	}
	fk = fi
	cI = bz
aF:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = cI
	cJ = fk
	bB = cH
	aI = cI
	ad = fg
	goto ac
aE:
	fj = cH + 48
	jS = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = fj
	cI = jS
	goto aF
ad:
	m.StepsLeft = b - 1
	jU = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	fl = 1
	jV = m.G1
	if jV == fl {
		az = B
		aA = ak
		aB = cJ
		aC = C
		aD = h
		aE = bB
		aF = aI
		aG = ad
		aH = fl
		goto c
	}
	D = jU
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36]))) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	goto ag
ah:
	jY = m.G1
	if jY == 2 {
		goto aG
	}
	j = D
	fn = 0
aH:
	j5 = m.G0
	j6 = m.G1
	if j6 != 0 {
		goto aI
	}
	cK = j5
aJ:
	j7 = m.G1
	j8 = m.G1
	if j8 == 2 {
		goto aK
	}
	fo = 0
aL:
	if base.B2i32(j7 == 0)|base.B2i32(fo == 0) != 0 {
		goto aM
	}
	fq = j
aN:
	ki = m.G1
	if ki == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ks = m.G1
	if ks == 1 {
		az = B
		aA = ak
		aB = D
		aC = C
		aD = h
		aE = bB
		aF = aI
		aG = ad
		aH = 2
		goto c
	}
	cM = fs
	goto ai
aP:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = j
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = cK
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 8
	fs = 0
	goto x
aG:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 8
	j2 = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(fm)))
	j4 = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	j = j3
	fn = j4
	goto aH
aI:
	cK = fn
	goto aJ
aK:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	fo = ke
	goto aL
aM:
	kf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	switch kf {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	case 3:
		goto aS
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kh = m.G1
	if kh == 1 {
		goto aP
	}
	fq = cL
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))) = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = j
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 24584
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 8
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[40])) = j
	m.StepsLeft = b - 1
	Fn9765(m, j)
	a = m.M
	b = m.StepsLeft
	cL = -1
	goto l
aS:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36]))) = 2
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	cL = kg
	goto l
aR:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36]))) = 2
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = fp
	cL = fp
	goto l
aO:
	m.G0 = cK
	fs = fq
	goto x
aj:
	aJ = cM
	goto ak
al:
	if aJ != 0 {
		c4 = ak
		aK = C
		fZ = aI
		goto aw
	}
	kv = *(*int32)(unsafe.Add(a, uint32(C)+28))
	al = kv
	goto am
an:
	a5 = 0
	kx = m.G1
	if kx == 2 {
		goto aT
	}
	bD = al
	ft = a5
	fu = a5
	fv = a5
aU:
	kG = m.G1
	if kG == 2 {
		goto aV
	}
	fw = a5
aW:
	kN = m.G1
	kO = m.G1
	if kO != 0 {
		goto aX
	}
	fx = 12
	fy = *(*int32)(unsafe.Add(a, uint32(bD+fx)))
	fz = 16
	fA = fy + fz
	kP = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+fz)))
	kQ = *(*int32)(unsafe.Add(a, uint32(fD+44)))
	kR = *(*int32)(unsafe.Add(a, uint32(fC+fx)))
	if kQ == kR {
		goto aY
	}
	cN = fB
aZ:
	fE = *(*int32)(unsafe.Add(a, uint32(fy+20)))
	cO = kP
	cP = fE
	cQ = cN
	fF = base.B2i32(cN == fE)
a0:
	if fF != 0 {
		goto a1
	}
	fG = 1
a2:
	cR = 0
	kT = m.G1
	if base.B2i32(kT == cR)|base.B2i32(fw == cR) != 0 {
		goto a3
	}
	fH = cR
a4:
	if fH != 0 {
		goto a5
	}
a6:
	kV = m.G1
	if kV == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k5 = m.G1
	if k5 == 1 {
		az = B
		aA = ak
		aB = D
		aC = al
		aD = h
		aE = aJ
		aF = aI
		aG = ad
		aH = 3
		goto c
	}
	a6 = fI
	goto ao
aT:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 16
	kB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kC = *(*int32)(unsafe.Add(a, uint32(bC)))
	kD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = kC
	ft = kF
	fu = kD
	fv = kE
	goto aU
a8:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = 0
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cO
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 16
	fI = 0
	goto y
aV:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	fw = kM
	goto aW
aX:
	cO = ft
	cP = fu
	cQ = fv
	fF = a5
	goto a0
aY:
	kS = *(*int32)(unsafe.Add(a, uint32(fD+48)))
	cN = kS
	goto aZ
a1:
	fG = kN
	goto a2
a3:
	fH = fG
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn8982(m, cP, cQ)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		goto a8
	}
	goto a6
a7:
	fI = cO
	goto y
ap:
	fJ = al + 12
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ad
	k7 = m.G0
	cS = k7 - 16
	m.G0 = cS
	if D == 0 {
		goto m
	}
	k8 = *(*int32)(unsafe.Add(a, _consts[41]))
	if k8 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn9752(m, D)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = cS + 16
	bG = fJ
	goto aq
a9:
	fK = *(*int32)(unsafe.Add(a, _consts[42]))
	if fK == 0 {
		goto ba
	}
	a7 = fK
bb:
	if a7 == 0 {
		bF = a7
		goto d
	}
	la = *(*int32)(unsafe.Add(a, _consts[43]))
	if la != 0 {
		bF = a7
		goto d
	}
	lb = *(*int32)(unsafe.Add(a, uint32(a7+328)))
	m.StepsLeft = b - 1
	Fn4431(m, lb, D)
	a = m.M
	b = m.StepsLeft
	goto m
d:
	m.StepsLeft = b - 1
	lc = Fn4342(m, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, lc, D)
	a = m.M
	b = m.StepsLeft
	goto m
ba:
	cT = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = cT
	cU = 0
	if cT == cU {
		bF = cU
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cT+28)))
	if fL == 0 {
		bF = cU
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(fL+12)))
	a7 = k9
	goto bb
ar:
	cV = 0
	le = m.G1
	if le == 2 {
		goto bc
	}
	am = h
	fM = cV
	fN = cV
bd:
	lm = m.G1
	if lm == 2 {
		goto be
	}
	fO = cV
bf:
	lt = m.G1
	if lt == 0 {
		goto bg
	}
	cY = fM
	fR = fN
bh:
	lv = m.G1
	if lv == 0 {
		goto bi
	}
	cZ = cY
	c0 = fR
bj:
	lw = m.G1
	fU = 0
	if base.B2i32(lw == fU)|base.B2i32(fO == fU) != 0 {
		goto bk
	}
bl:
	ly = m.G1
	if ly == 0 {
		goto bm
	}
n:
	lz = m.G1
	if lz == 0 {
		goto bn
	}
z:
	lJ = m.G1
	if lJ == 1 {
		az = B
		aA = bG
		aB = D
		aC = al
		aD = h
		aE = aJ
		aF = a6
		aG = ad
		aH = 4
		goto c
	}
	goto as
bc:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 12
	li = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(cW)))
	lk = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	am = lj
	fM = lk
	fN = ll
	goto bd
bo:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = 0
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = am
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = c0
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 12
	goto z
be:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	fO = ls
	goto bf
bg:
	bH = am + 12
	cX = *(*int32)(unsafe.Add(a, uint32(bH)))
	fP = am + 16
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(cX+4))) = fQ
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cX
	*(*int32)(unsafe.Add(a, uint32(fP))) = bH
	*(*int32)(unsafe.Add(a, uint32(bH))) = bH
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(am+21))))
	cY = base.B2i32(lu != 1)
	fR = cX
	goto bh
bi:
	if cY != 0 {
		goto n
	}
	fS = am + 8
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fT == 0 {
		goto n
	}
	cZ = fS
	c0 = fT
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn6519(m, c0)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto bo
	}
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	goto n
bn:
	m.StepsLeft = b - 1
	Fn4506(m, am)
	a = m.M
	b = m.StepsLeft
	goto z
at:
	lL = m.G1
	if lL == 2 {
		goto bp
	}
	c2 = B
bq:
	lS = m.G1
	if lS == 2 {
		goto br
	}
	fV = 0
bs:
	lZ = m.G1
	if lZ == 0 {
		goto bt
	}
	c3 = c2
bu:
	l4 = m.G1
	fX = 0
	if base.B2i32(l4 == fX)|base.B2i32(fV == fX) != 0 {
		goto bv
	}
bw:
	l6 = m.G1
	if l6 == 0 {
		goto bx
	}
by:
	mh = m.G1
	if mh == 1 {
		az = B
		aA = bG
		aB = D
		aC = al
		aD = h
		aE = aJ
		aF = a6
		aG = ad
		aH = 5
		goto c
	}
	goto au
bp:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	c2 = lR
	goto bq
bz:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	fY = 4
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + fY
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = c3
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + fY
	goto by
br:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	fV = lY
	goto bs
bt:
	fW = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	*(*int32)(unsafe.Add(a, uint32(fW+16))) = a6
	l3 = *(*int32)(unsafe.Add(a, uint32(fW+8)))
	c3 = l3
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn9548(m, c3)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		goto bz
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	f0 = B + 12
	*(*int32)(unsafe.Add(a, uint32(f0))) = aK + 4
	c5 = f0
	goto ay
az:
	ml = m.G1
	if ml == 2 {
		goto bA
	}
	c6 = cC
	aL = c4
	ae = h
	f1 = g
	f2 = g
	f3 = g
	f4 = g
bB:
	mx = m.G1
	if mx == 2 {
		goto bC
	}
	a8 = g
bD:
	mE = m.G1
	if mE == 0 {
		goto bE
	}
	aM = c6
	bI = f1
	aN = f2
	a9 = f3
	c8 = f4
bF:
	mG = m.G1
	if mG == 0 {
		goto bG
	}
bH:
	mH = m.G1
	f8 = 0
	if base.B2i32(mH == f8)|base.B2i32(a8 == f8) != 0 {
		goto bI
	}
	ec = aL
bJ:
	sM = m.G1
	if sM == 0 {
		goto bK
	}
	z = ec
bL:
	sN = m.G1
	if sN == 0 {
		goto bM
	}
	bn = aM
	b9 = bI
bN:
	sO = m.G1
	if sO == 0 {
		goto bO
	}
	ef = bn
	aV = b9
bP:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(a8 == 1) != 0 {
		goto bQ
	}
	ca = ef
bR:
	sT = m.G1
	if sT == 0 {
		goto bS
	}
	eg = ca
bT:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(a8 == 2) != 0 {
		goto bU
	}
	cs = eg
bV:
	w3 = m.G1
	if w3 == 0 {
		goto bW
	}
	jd = z
	je = aV
bX:
	a1 = cs
	a2 = jd
	a3 = je
e:
	w4 = m.G1
	if w4 == 0 {
		goto bY
	}
bZ:
	jf = a1
	eW = a2
	jg = a3
b0:
	w6 = m.G1
	if w6 == 0 {
		goto b1
	}
b2:
	eX = jf
	eY = eW
	ct = jg
A:
	w8 = m.G1
	if w8 == 0 {
		goto b3
	}
	jh = eX
	ax = eY
	ji = ct
b4:
	w9 = m.G1
	if w9 == 0 {
		goto b5
	}
	eZ = ae
b6:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(a8 == 3) != 0 {
		goto b7
	}
b8:
	xh = m.G1
	if xh == 0 {
		goto b9
	}
B:
	xr = m.G1
	if xr == 1 {
		az = c5
		aA = c4
		aB = D
		aC = aK
		aD = h
		aE = aJ
		aF = fZ
		aG = ad
		aH = 6
		goto c
	}
	goto aA
bA:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 28
	mp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(an)))
	mr = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(an)+16))
	mt = *(*int32)(unsafe.Add(a, uint32(an)+20))
	mu = *(*int32)(unsafe.Add(a, uint32(an)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c6 = mv
	aL = mw
	ae = mq
	f1 = mr
	f2 = ms
	f3 = mt
	f4 = mu
	goto bB
f:
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = cz
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm + 4
	xn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = c8
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq + 28
	goto B
bC:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	a8 = mD
	goto bD
bE:
	mF = m.G0
	f5 = mF - 16
	m.G0 = f5
	f6 = ae + 8
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	c7 = 1
	f7 = ae + 21
	*(*uint16)(unsafe.Add(a, uint32(f7))) = uint16(c7)
	aM = c6 - c7
	bI = c7
	aN = f6
	a9 = f5
	c8 = f7
	goto bF
bG:
	switch aM {
	case 0:
		jf = aM
		eW = aL
		jg = bI
		goto b0
	default:
		z = aL
		goto bL
	case 2:
	}
	goto bH
bI:
	mI = m.G1
	if mI == 2 {
		goto ca
	}
	k = aL
	f9 = g
	ga = g
	c9 = g
	da = g
	db = g
	dc = g
	dd = g
	E = aN
cb:
	mW = m.G1
	if mW == 2 {
		goto cc
	}
	i = g
cd:
	m3 = m.G1
	if m3 == 0 {
		goto ce
	}
	de = f9
	c = ga
cf:
	m4 = m.G1
	gd = 0
	if base.B2i32(m4 == gd)|base.B2i32(i == gd) != 0 {
		goto cg
	}
	aP = de
ch:
	nA = m.G1
	if nA == 0 {
		goto ci
	}
	aQ = c9
	dn = da
	bJ = db
	P = dc
	Q = dd
cj:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(i == 1) != 0 {
		goto ck
	}
	V = dn
cl:
	nH = m.G1
	if nH == 0 {
		goto cm
	}
cn:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(i == 2) != 0 {
		goto co
	}
	aR = bJ
cp:
	oe = m.G1
	if oe == 0 {
		goto cq
	}
	bK = aP
	bb = aQ
cr:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(i == 3) != 0 {
		goto cs
	}
ct:
	oh = m.G1
	if oh == 0 {
		goto cu
	}
	dt = bK
cv:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(i == 4) != 0 {
		goto cw
	}
	e = bb
cx:
	ou = m.G1
	if ou == 0 {
		goto cy
	}
	ao = dt
	W = V
	bd = aR
cz:
	ow = m.G1
	if bd != 0 {
		goto cA
	}
	gD = 1
cB:
	if gD != 0 {
		goto cC
	}
	bP = bd
cD:
	oF = m.G1
	oG = m.G1
	if oG != 0 {
		goto cE
	}
	be = base.B2i32(W == 0)
cF:
	if be != 0 {
		goto cG
	}
	gE = 1
cH:
	if gE != 0 {
		goto cI
	}
	dw = be
cJ:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(i == 8) != 0 {
		goto cK
	}
	dC = dw
cL:
	ph = m.G1
	if ph == 0 {
		goto cM
	}
	X = dC
	dG = W
	aT = bP
	bQ = P
	ap = Q
	bR = E
cN:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(i == 9) != 0 {
		goto cO
	}
	af = dG
cP:
	pn = m.G1
	if pn == 0 {
		goto cQ
	}
cR:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(i == 10) != 0 {
		goto cS
	}
	aq = bR
cT:
	pU = m.G1
	if pU != 0 {
		goto cU
	}
	bg = base.B2i32(aq == 0)
cV:
	pV = m.G1
	if pV == 0 {
		goto cW
	}
	bS = k
cX:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(i == 11) != 0 {
		goto cY
	}
	dO = bg
cZ:
	qx = m.G1
	if qx == 0 {
		goto c0
	}
	bW = bS
	dP = dO
c1:
	qz = m.G1
	if qz == 0 {
		goto c2
	}
	bX = af
	dQ = aT
c3:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(i == 12) != 0 {
		goto c4
	}
	dR = bW
c5:
	qD = m.G1
	if qD != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dR
	qE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hh = qE
	hi = qF
	hj = 0
	hk = X
c7:
	ar = hh
	bY = hi
	dS = hj
	bZ = hk
c8:
	qG = m.G1
	if qG == 0 {
		goto c9
	}
	dX = bZ
	as = X
	bj = e
	ag = ar
	b1 = bY
	b2 = dS
	bk = ap
	b3 = aq
da:
	qP = m.G1
	if qP == 0 {
		goto db
	}
	aU = c
dc:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(i == 13) != 0 {
		goto dd
	}
	b7 = dX
de:
	rr = m.G1
	if rr == 0 {
		goto df
	}
dg:
	rA = m.G1
	if base.B2i32(rA == 0)|base.B2i32(i == 14) != 0 {
		goto dh
	}
di:
	r5 = m.G1
	if r5 == 0 {
		goto dj
	}
	hJ = b7
	d8 = as
	hK = aU
	hL = bj
	hM = ag
	hN = b1
	d9 = b2
	hO = bk
	hP = b3
dk:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(i == 15) != 0 {
		goto dl
	}
dm:
	sB = m.G1
	if sB == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sL = m.G1
	if sL == 1 {
		cv = aM
		cw = aL
		cx = ae
		cy = bI
		cz = 0
		goto f
	}
	ec = hU
	goto bJ
ca:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 36
	mM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(U)))
	mO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	mQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(U)+20))
	mS = *(*int32)(unsafe.Add(a, uint32(U)+28))
	mT = *(*int32)(unsafe.Add(a, uint32(U)+32))
	mU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mV = *(*int32)(unsafe.Add(a, uint32(U)+24))
	k = mN
	f9 = mQ
	ga = mO
	c9 = mR
	da = mP
	db = mV
	dc = mS
	dd = mT
	E = mU
	goto cb
a:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = x
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + 4
	sH = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = v
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 36
	hU = 0
	goto C
cc:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	i = m2
	goto cd
ce:
	gb = m.G0
	gc = gb + -64
	m.G0 = gc
	de = gb
	c = gc
	goto cf
cg:
	df = 0
	m5 = m.G1
	if m5 == 2 {
		goto do
	}
	dg = df
	dh = df
dp:
	nc = m.G1
	if nc == 2 {
		goto dq
	}
	di = df
dr:
	nj = m.G1
	gf = 0
	if base.B2i32(nj == gf)|base.B2i32(di == gf) != 0 {
		goto ds
	}
	dj = dh
dt:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(di == 1) != 0 {
		goto du
	}
	aO = dg
dv:
	np = m.G1
	if np == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	nz = m.G1
	if nz == 1 {
		o = k
		p = de
		q = c
		r = c9
		s = da
		t = db
		u = dc
		v = dd
		w = E
		x = 0
		goto a
	}
	aP = gk
	goto ch
do:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 8
	m9 = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(ge)))
	nb = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	dg = na
	dh = nb
	goto dp
E:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = gi
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = dg
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = gh
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 8
	gk = 0
	goto D
dq:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 4
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	di = ni
	goto dr
ds:
	m.StepsLeft = b - 1
	nk = Fn4485(m, 48)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		gh = dh
		gi = 0
		goto E
	}
	dj = nk
	goto dt
du:
	m.StepsLeft = b - 1
	nn = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	gg = 1
	no = m.G1
	if no == gg {
		gh = dj
		gi = gg
		goto E
	}
	aO = nn
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = dj
	*(*int64)(unsafe.Add(a, uint32(aO)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 18073952
	*(*int64)(unsafe.Add(a, uint32(aO))) = 770
	gk = aO
	goto D
ci:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dk
	gl = 12
	gm = *(*int32)(unsafe.Add(a, uint32(ba+gl)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	dl = *(*int32)(unsafe.Add(a, uint32(gn+16)))
	nB = *(*int32)(unsafe.Add(a, uint32(dl+44)))
	nC = *(*int32)(unsafe.Add(a, uint32(gn+gl)))
	gp = base.B2i32(nB != nC)
	if gp == dk {
		goto dx
	}
	dm = dk
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dm
	aQ = ba
	dn = dm
	bJ = gp
	P = dl
	Q = gm
	goto cj
dx:
	nD = *(*int32)(unsafe.Add(a, uint32(dl+48)))
	dm = nD
	goto dy
ck:
	m.StepsLeft = b - 1
	nF = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	gq = 1
	nG = m.G1
	if nG == gq {
		o = k
		p = aP
		q = c
		r = aQ
		s = dn
		t = bJ
		u = P
		v = Q
		w = E
		x = gq
		goto a
	}
	V = nF
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	goto cn
co:
	nJ = m.G1
	if nJ == 2 {
		goto dz
	}
	l = V
	gs = 0
dA:
	nQ = m.G0
	nR = m.G1
	if nR != 0 {
		goto dB
	}
	do = nQ
dC:
	nS = m.G1
	nT = m.G1
	if nT == 2 {
		goto dD
	}
	gt = 0
dE:
	if base.B2i32(nS == 0)|base.B2i32(gt == 0) != 0 {
		goto dF
	}
	gv = l
dG:
	n3 = m.G1
	if n3 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	od = m.G1
	if od == 1 {
		o = k
		p = aP
		q = c
		r = aQ
		s = V
		t = bJ
		u = P
		v = Q
		w = E
		x = 2
		goto a
	}
	aR = gx
	goto cp
dI:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = 0
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = l
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = do
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 8
	gx = 0
	goto F
dz:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 8
	nN = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(gr)))
	nP = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	l = nO
	gs = nP
	goto dA
dB:
	do = gs
	goto dC
dD:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	gt = nZ
	goto dE
dF:
	n0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	switch n0 {
	case 0:
		goto dJ
	case 1:
		goto dK
	default:
	case 3:
		goto dL
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	n2 = m.G1
	if n2 == 1 {
		goto dI
	}
	gv = dp
	goto dG
dJ:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))) = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = l
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 24584
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 8
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[39]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[40])) = l
	m.StepsLeft = b - 1
	Fn9765(m, l)
	a = m.M
	b = m.StepsLeft
	dp = -1
	goto o
dL:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))) = 2
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	dp = n1
	goto o
dK:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))) = 2
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = gu
	dp = gu
	goto o
dH:
	m.G0 = do
	gx = gv
	goto F
cq:
	if aR != 0 {
		dX = k
		as = aP
		bj = aQ
		ag = V
		b1 = aR
		b2 = P
		bk = Q
		b3 = E
		goto da
	}
	gy = aQ + 12
	*(*int32)(unsafe.Add(a, uint32(gy))) = c + 28
	bK = c + 52
	bb = gy
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn6575(m, k, bK)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		o = k
		p = bK
		q = c
		r = bb
		s = V
		t = aR
		u = P
		v = Q
		w = E
		x = 3
		goto a
	}
	goto ct
cu:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bb))) = oi
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	oj = m.G0
	dq = oj - 16
	m.G0 = dq
	if bL == 0 {
		goto p
	}
	ok = *(*int32)(unsafe.Add(a, _consts[41]))
	if ok != 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	Fn9752(m, bL)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = dq + 16
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	op = *(*int32)(unsafe.Add(a, uint32(bN+20)))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if !(5 <= uint32(oq)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, op)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, bN)
	a = m.M
	b = m.StepsLeft
	dt = bN
	goto cv
dM:
	gz = *(*int32)(unsafe.Add(a, _consts[42]))
	if gz == 0 {
		goto dN
	}
	bc = gz
dO:
	if bc == 0 {
		bM = bc
		goto g
	}
	om = *(*int32)(unsafe.Add(a, _consts[43]))
	if om != 0 {
		bM = bc
		goto g
	}
	on = *(*int32)(unsafe.Add(a, uint32(bc+328)))
	m.StepsLeft = b - 1
	Fn4431(m, on, bL)
	a = m.M
	b = m.StepsLeft
	goto p
g:
	m.StepsLeft = b - 1
	oo = Fn4342(m, bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, oo, bL)
	a = m.M
	b = m.StepsLeft
	goto p
dN:
	dr = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = dr
	ds = 0
	if dr == ds {
		bM = ds
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dr+28)))
	if gA == 0 {
		bM = ds
		goto g
	}
	ol = *(*int32)(unsafe.Add(a, uint32(gA+12)))
	bc = ol
	goto dO
cw:
	gB = 1
	m.StepsLeft = b - 1
	os = Fn4369(m, gB, 36)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == gB {
		o = k
		p = dt
		q = c
		r = bb
		s = V
		t = aR
		u = P
		v = Q
		w = E
		x = 4
		goto a
	}
	e = os
	goto cx
cy:
	ov = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ao = gC
	W = ov
	bd = base.B2i32(gC == 0)
	goto cz
cA:
	gD = ow
	goto cB
cC:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(i == 5) != 0 {
		goto dP
	}
	bO = bd
dQ:
	oA = m.G1
	if oA == 0 {
		goto dR
	}
dS:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(i == 6) != 0 {
		goto dT
	}
	du = bO
dU:
	oE = m.G1
	if oE == 0 {
		goto dV
	}
dW:
	bP = du
	goto cD
dP:
	m.StepsLeft = b - 1
	oy = Fn4430(m, ao, 56)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		o = k
		p = ao
		q = c
		r = e
		s = W
		t = bd
		u = P
		v = Q
		w = E
		x = 5
		goto a
	}
	bO = oy
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	goto dS
dT:
	m.StepsLeft = b - 1
	oC = Fn4430(m, ao, 4)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		o = k
		p = ao
		q = c
		r = e
		s = W
		t = bO
		u = P
		v = Q
		w = E
		x = 6
		goto a
	}
	du = oC
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = du
	goto dW
cE:
	be = ao
	goto cF
cG:
	gE = oF
	goto cH
cI:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(i == 7) != 0 {
		goto dX
	}
	dv = be
dY:
	oK = m.G1
	if oK == 0 {
		goto dZ
	}
d0:
	dw = dv
	goto cJ
dX:
	m.StepsLeft = b - 1
	oI = Fn4430(m, W, 4)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		o = k
		p = be
		q = c
		r = e
		s = W
		t = bP
		u = P
		v = Q
		w = E
		x = 7
		goto a
	}
	dv = oI
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dv
	goto d0
cK:
	dx = 0
	oM = m.G1
	if oM == 2 {
		goto d1
	}
	dy = dx
	dz = dx
d2:
	oT = m.G1
	if oT == 2 {
		goto d3
	}
	dA = dx
d4:
	o0 = m.G1
	gG = 0
	if base.B2i32(o0 == gG)|base.B2i32(dA == gG) != 0 {
		goto d5
	}
	dB = dz
d6:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(dA == 1) != 0 {
		goto d7
	}
	aS = dy
d8:
	o6 = m.G1
	if o6 == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pg = m.G1
	if pg == 1 {
		o = k
		p = dw
		q = c
		r = e
		s = W
		t = bP
		u = P
		v = Q
		w = E
		x = 8
		goto a
	}
	dC = gL
	goto cL
d1:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 8
	oQ = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oR = *(*int32)(unsafe.Add(a, uint32(gF)))
	oS = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	dy = oR
	dz = oS
	goto d2
H:
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = gJ
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 4
	pc = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = dy
	*(*int32)(unsafe.Add(a, uint32(gK)+4)) = gI
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 8
	gL = 0
	goto G
d3:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 4
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	dA = oZ
	goto d4
d5:
	m.StepsLeft = b - 1
	o1 = Fn4485(m, 48)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		gI = dz
		gJ = 0
		goto H
	}
	dB = o1
	goto d6
d7:
	m.StepsLeft = b - 1
	o4 = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	gH = 1
	o5 = m.G1
	if o5 == gH {
		gI = dB
		gJ = gH
		goto H
	}
	aS = o4
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = dB
	*(*int64)(unsafe.Add(a, uint32(aS)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 18073952
	*(*int64)(unsafe.Add(a, uint32(aS))) = 770
	gL = aS
	goto G
cM:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dC
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dD
	gM = 12
	gN = *(*int32)(unsafe.Add(a, uint32(bf+gM)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	dE = *(*int32)(unsafe.Add(a, uint32(gO+16)))
	gP = *(*int32)(unsafe.Add(a, uint32(dE+44)))
	pi = *(*int32)(unsafe.Add(a, uint32(gO+gM)))
	gQ = base.B2i32(gP != pi)
	if gQ == dD {
		goto ea
	}
	dF = dD
	gS = gQ
eb:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dF
	X = bf
	dG = dF
	aT = gN
	bQ = dE
	ap = gP
	bR = gS
	goto cN
ea:
	gR = dE + 48
	pj = *(*int32)(unsafe.Add(a, uint32(gR)))
	dF = pj
	gS = gR
	goto eb
cO:
	m.StepsLeft = b - 1
	pl = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		o = k
		p = X
		q = c
		r = e
		s = dG
		t = aT
		u = bQ
		v = ap
		w = bR
		x = 9
		goto a
	}
	af = pl
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[36]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	goto cR
cS:
	pp = m.G1
	if pp == 2 {
		goto ec
	}
	n = af
	gU = 0
ed:
	pw = m.G0
	px = m.G1
	if px != 0 {
		goto ee
	}
	dH = pw
ef:
	py = m.G1
	pz = m.G1
	if pz == 2 {
		goto eg
	}
	gV = 0
eh:
	if base.B2i32(py == 0)|base.B2i32(gV == 0) != 0 {
		goto ei
	}
	gX = n
ej:
	pJ = m.G1
	if pJ == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	pT = m.G1
	if pT == 1 {
		o = k
		p = X
		q = c
		r = e
		s = af
		t = aT
		u = bQ
		v = ap
		w = bR
		x = 10
		goto a
	}
	aq = gZ
	goto cT
el:
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = 0
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 4
	pP = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = n
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = dH
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 8
	gZ = 0
	goto I
ec:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 8
	pt = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(gT)))
	pv = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	n = pu
	gU = pv
	goto ed
ee:
	dH = gU
	goto ef
eg:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	gV = pF
	goto eh
ei:
	pG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	switch pG {
	case 0:
		goto em
	case 1:
		goto en
	default:
	case 3:
		goto eo
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	pI = m.G1
	if pI == 1 {
		goto el
	}
	gX = dI
	goto ej
em:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))) = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = n
	*(*int32)(unsafe.Add(a, uint32(n+4))) = n + 24584
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 8
	*(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[40])) = n
	m.StepsLeft = b - 1
	Fn9765(m, n)
	a = m.M
	b = m.StepsLeft
	dI = -1
	goto q
eo:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))) = 2
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	dI = pH
	goto q
en:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))) = 2
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = gW
	dI = gW
	goto q
ek:
	m.G0 = dH
	gZ = gX
	goto I
cU:
	bg = bQ
	goto cV
cW:
	if bg != 0 {
		bW = k
		dP = bg
		goto c1
	}
	pW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bS = pW
	goto cX
cY:
	bh = 0
	pY = m.G1
	if pY == 2 {
		goto ep
	}
	bU = bS
	g0 = bh
	g1 = bh
	g2 = bh
eq:
	p7 = m.G1
	if p7 == 2 {
		goto er
	}
	g3 = bh
es:
	qe = m.G1
	qf = m.G1
	if qf != 0 {
		goto et
	}
	g4 = 12
	g5 = *(*int32)(unsafe.Add(a, uint32(bU+g4)))
	g6 = 16
	g7 = g5 + g6
	qg = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+g6)))
	qh = *(*int32)(unsafe.Add(a, uint32(ha+44)))
	qi = *(*int32)(unsafe.Add(a, uint32(g9+g4)))
	if qh == qi {
		goto eu
	}
	dJ = g8
ev:
	hb = *(*int32)(unsafe.Add(a, uint32(g5+20)))
	dK = qg
	dL = hb
	dM = dJ
	hc = base.B2i32(dJ == hb)
ew:
	if hc != 0 {
		goto ex
	}
	hd = 1
ey:
	dN = 0
	qk = m.G1
	if base.B2i32(qk == dN)|base.B2i32(g3 == dN) != 0 {
		goto ez
	}
	he = dN
eA:
	if he != 0 {
		goto eB
	}
eC:
	qm = m.G1
	if qm == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qw = m.G1
	if qw == 1 {
		o = bS
		p = X
		q = c
		r = e
		s = af
		t = aT
		u = bg
		v = ap
		w = aq
		x = 11
		goto a
	}
	dO = hf
	goto cZ
ep:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 16
	p2 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(p2)))
	p3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	p4 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = p3
	g0 = p6
	g1 = p4
	g2 = p5
	goto eq
eE:
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = 0
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 4
	qs = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dK
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv + 16
	hf = 0
	goto J
er:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	g3 = qd
	goto es
et:
	dK = g0
	dL = g1
	dM = g2
	hc = bh
	goto ew
eu:
	qj = *(*int32)(unsafe.Add(a, uint32(ha+48)))
	dJ = qj
	goto ev
ex:
	hd = qe
	goto ey
ez:
	he = hd
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn8982(m, dL, dM)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		goto eE
	}
	goto eC
eD:
	hf = dK
	goto J
c0:
	qy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = af
	bY = aT
	dS = dO
	bZ = qy
	goto c8
c2:
	hg = c + 28
	*(*int32)(unsafe.Add(a, uint32(X+12))) = hg
	bX = c + 16
	dQ = hg
	goto c3
c4:
	m.StepsLeft = b - 1
	qB = Fn6568(m, bX, bW)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		o = bW
		p = X
		q = c
		r = e
		s = bX
		t = dQ
		u = dP
		v = ap
		w = aq
		x = 12
		goto a
	}
	dR = qB
	goto c5
c6:
	hh = bX
	hi = dQ
	hj = dP
	hk = dR
	goto c7
c9:
	*(*int32)(unsafe.Add(a, uint32(bZ+12))) = bY
	qH = m.G0
	dT = qH - 16
	m.G0 = dT
	if ar == 0 {
		goto r
	}
	qI = *(*int32)(unsafe.Add(a, _consts[41]))
	if qI != 0 {
		goto eF
	}
	m.StepsLeft = b - 1
	Fn9752(m, ar)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = dT + 16
	dW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	qN = *(*int32)(unsafe.Add(a, uint32(dW+20)))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if !(5 <= uint32(qO)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, qN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, dW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	if aq != 0 {
		hJ = bZ
		d8 = X
		hK = c
		hL = e
		hM = ar
		hN = bY
		d9 = dS
		hO = ap
		hP = aq
		goto dk
	}
	m.G0 = c - -64
	hU = e
	goto C
eF:
	hl = *(*int32)(unsafe.Add(a, _consts[42]))
	if hl == 0 {
		goto eG
	}
	bi = hl
eH:
	if bi == 0 {
		b0 = bi
		goto h
	}
	qK = *(*int32)(unsafe.Add(a, _consts[43]))
	if qK != 0 {
		b0 = bi
		goto h
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bi+328)))
	m.StepsLeft = b - 1
	Fn4431(m, qL, ar)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	m.StepsLeft = b - 1
	qM = Fn4342(m, b0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, qM, ar)
	a = m.M
	b = m.StepsLeft
	goto r
eG:
	dU = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = dU
	dV = 0
	if dU == dV {
		b0 = dV
		goto h
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dU+28)))
	if hm == 0 {
		b0 = dV
		goto h
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(hm+12)))
	bi = qJ
	goto eH
db:
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = qQ
	goto dc
dd:
	bl = 0
	qS = m.G1
	if qS == 2 {
		goto eI
	}
	b5 = aU
	hn = bl
	ho = bl
	hp = bl
eJ:
	q1 = m.G1
	if q1 == 2 {
		goto eK
	}
	hq = bl
eL:
	q8 = m.G1
	q9 = m.G1
	if q9 != 0 {
		goto eM
	}
	hr = 12
	hs = *(*int32)(unsafe.Add(a, uint32(b5+hr)))
	ht = 16
	hu = hs + ht
	ra = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(hu))) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw+ht)))
	rb = *(*int32)(unsafe.Add(a, uint32(hx+44)))
	rc = *(*int32)(unsafe.Add(a, uint32(hw+hr)))
	if rb == rc {
		goto eN
	}
	dY = hv
eO:
	hy = *(*int32)(unsafe.Add(a, uint32(hs+20)))
	dZ = ra
	d0 = hy
	d1 = dY
	hz = base.B2i32(dY == hy)
eP:
	if hz != 0 {
		goto eQ
	}
	hA = 1
eR:
	d2 = 0
	re = m.G1
	if base.B2i32(re == d2)|base.B2i32(hq == d2) != 0 {
		goto eS
	}
	hB = d2
eT:
	if hB != 0 {
		goto eU
	}
eV:
	rg = m.G1
	if rg == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	rq = m.G1
	if rq == 1 {
		o = dX
		p = as
		q = aU
		r = bj
		s = ag
		t = b1
		u = b2
		v = bk
		w = b3
		x = 13
		goto a
	}
	b7 = hC
	goto de
eI:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 16
	qW = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(qW)))
	qX = *(*int32)(unsafe.Add(a, uint32(b4)))
	qY = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	q0 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = qX
	hn = q0
	ho = qY
	hp = qZ
	goto eJ
eX:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = 0
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dZ
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 16
	hC = 0
	goto K
eK:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 4
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	hq = q7
	goto eL
eM:
	dZ = hn
	d0 = ho
	d1 = hp
	hz = bl
	goto eP
eN:
	rd = *(*int32)(unsafe.Add(a, uint32(hx+48)))
	dY = rd
	goto eO
eQ:
	hA = q8
	goto eR
eS:
	hB = hA
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn8982(m, d0, d1)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto eX
	}
	goto eV
eW:
	hC = dZ
	goto K
df:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = bk
	rs = m.G0
	d3 = rs - 16
	m.G0 = d3
	if ag == 0 {
		goto s
	}
	rt = *(*int32)(unsafe.Add(a, _consts[41]))
	if rt != 0 {
		goto eY
	}
	m.StepsLeft = b - 1
	Fn9752(m, ag)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = d3 + 16
	ry = *(*int32)(unsafe.Add(a, uint32(as+20)))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if !(5 <= uint32(rz)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, ry)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, as)
	a = m.M
	b = m.StepsLeft
	goto dg
eY:
	hD = *(*int32)(unsafe.Add(a, _consts[42]))
	if hD == 0 {
		goto eZ
	}
	bm = hD
e0:
	if bm == 0 {
		b8 = bm
		goto i
	}
	rv = *(*int32)(unsafe.Add(a, _consts[43]))
	if rv != 0 {
		b8 = bm
		goto i
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bm+328)))
	m.StepsLeft = b - 1
	Fn4431(m, rw, ag)
	a = m.M
	b = m.StepsLeft
	goto s
i:
	m.StepsLeft = b - 1
	rx = Fn4342(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, rx, ag)
	a = m.M
	b = m.StepsLeft
	goto s
eZ:
	d4 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = d4
	d5 = 0
	if d4 == d5 {
		b8 = d5
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d4+28)))
	if hE == 0 {
		b8 = d5
		goto i
	}
	ru = *(*int32)(unsafe.Add(a, uint32(hE+12)))
	bm = ru
	goto e0
dh:
	rB = m.G1
	if rB == 2 {
		goto e1
	}
	d6 = bj
e2:
	rI = m.G1
	if rI == 2 {
		goto e3
	}
	hF = 0
e4:
	rP = m.G1
	if rP == 0 {
		goto e5
	}
	d7 = d6
e6:
	rR = m.G1
	hH = 0
	if base.B2i32(rR == hH)|base.B2i32(hF == hH) != 0 {
		goto e7
	}
e8:
	rT = m.G1
	if rT == 0 {
		goto e9
	}
fa:
	r4 = m.G1
	if r4 == 1 {
		o = b7
		p = as
		q = aU
		r = bj
		s = ag
		t = b1
		u = b2
		v = bk
		w = b3
		x = 14
		goto a
	}
	goto di
e1:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	d6 = rH
	goto e2
fb:
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = 0
	rW = m.G2
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	hI = 4
	*(*int32)(unsafe.Add(a, uint32(rW))) = rY + hI
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = d7
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + hI
	goto fa
e3:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 4
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	hF = rO
	goto e4
e5:
	hG = *(*int32)(unsafe.Add(a, uint32(d6+12)))
	*(*int32)(unsafe.Add(a, uint32(hG+16))) = b7
	rQ = *(*int32)(unsafe.Add(a, uint32(hG+8)))
	d7 = rQ
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn9548(m, d7)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		goto fb
	}
	goto e8
e9:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	r7 = m.G1
	if r7 == 2 {
		goto fc
	}
	ea = d8
fd:
	se = m.G1
	if se == 2 {
		goto fe
	}
	hQ = 0
ff:
	sl = m.G1
	if sl == 0 {
		goto fg
	}
	eb = ea
fh:
	sn = m.G1
	hS = 0
	if base.B2i32(sn == hS)|base.B2i32(hQ == hS) != 0 {
		goto fi
	}
fj:
	sp = m.G1
	if sp == 0 {
		goto fk
	}
fl:
	sA = m.G1
	if sA == 1 {
		o = hJ
		p = d8
		q = hK
		r = hL
		s = hM
		t = hN
		u = d9
		v = hO
		w = hP
		x = 15
		goto a
	}
	goto dm
fc:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	ea = sd
	goto fd
fm:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = 0
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	hT = 4
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + hT
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = eb
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + hT
	goto fl
fe:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 4
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	hQ = sk
	goto ff
fg:
	hR = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	*(*int32)(unsafe.Add(a, uint32(hR+16))) = d9
	sm = *(*int32)(unsafe.Add(a, uint32(hR+8)))
	eb = sm
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn9548(m, eb)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == 1 {
		goto fm
	}
	goto fj
fk:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	eX = aM
	eY = ec
	ct = 3
	goto A
bM:
	bn = base.B2i32(z == 0)
	b9 = 1
	goto bN
bO:
	if bn != 0 {
		a1 = bn
		a2 = z
		a3 = b9
		goto e
	}
	if z&3 != 0 {
		a1 = bn
		a2 = z
		a3 = b9
		goto e
	}
	ed = 1
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	ee = sP & ed
	if ee != 0 {
		a1 = ee
		a2 = z
		a3 = ed
		goto e
	}
	ef = ee
	aV = ed
	goto bP
bQ:
	hV = 0
	m.StepsLeft = b - 1
	sR = Fn6551(m, z, 3633, hV, hV)
	a = m.M
	b = m.StepsLeft
	hW = 1
	sS = m.G1
	if sS == hW {
		cv = ef
		cw = z
		cx = ae
		cy = aV
		cz = hW
		goto f
	}
	ca = sR
	goto bR
bS:
	hX = base.B2i32(ca == 0)
	if ca == 0 {
		a1 = hX
		a2 = z
		a3 = aV
		goto e
	}
	eg = hX
	goto bT
bU:
	at = 0
	sV = m.G1
	if sV == 2 {
		goto fn
	}
	eh = at
	hY = at
	A = z
	hZ = at
	S = at
	aW = at
	cb = at
	R = aN
fo:
	s8 = m.G1
	if s8 == 2 {
		goto fp
	}
	F = at
fq:
	tf = m.G1
	if tf == 0 {
		goto fr
	}
	d = hY
	aX = hZ
fs:
	th = m.G1
	h1 = 0
	if base.B2i32(th == h1)|base.B2i32(F == h1) != 0 {
		goto ft
	}
	en = eh
fu:
	tN = m.G1
	if tN == 0 {
		goto fv
	}
	cc = en
fw:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(F == 1) != 0 {
		goto fx
	}
	eo = cc
fy:
	tS = m.G1
	if tS == 0 {
		goto fz
	}
	bo = eo
	ce = cb
fA:
	tV = m.G1
	if bo != 0 {
		goto fB
	}
	ib = 1
fC:
	if ib != 0 {
		goto fD
	}
	iX = bo
	iY = A
	eR = aX
	iZ = S
	i0 = aW
	i1 = ce
	i2 = R
fE:
	wm = m.G1
	if wm == 0 {
		goto fF
	}
	i3 = iX
	i4 = iY
	i5 = eR
	eS = iZ
	i6 = i0
	i7 = i1
	eT = i2
fG:
	wn = m.G1
	if base.B2i32(wn == 0)|base.B2i32(F == 11) != 0 {
		goto fH
	}
fI:
	wS = m.G1
	if wS == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	w2 = m.G1
	if w2 == 1 {
		cv = eg
		cw = z
		cx = ae
		cy = aV
		cz = 2
		goto f
	}
	cs = jc
	goto bV
fn:
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY - 32
	sZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	s1 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	s3 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	s4 = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	s5 = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	s6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	s7 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eh = s7
	hY = s1
	A = s0
	hZ = s2
	S = s5
	aW = s4
	cb = s3
	R = s6
	goto fo
b:
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = O
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 4
	wY = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = J
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 + 32
	jc = 0
	goto L
fp:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 4
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	F = te
	goto fq
fr:
	tg = m.G0
	h0 = tg + -64
	m.G0 = h0
	d = h0
	aX = 0
	goto fs
ft:
	ei = 0
	ti = m.G1
	if ti == 2 {
		goto fK
	}
	ej = ei
	ek = ei
fL:
	tp = m.G1
	if tp == 2 {
		goto fM
	}
	el = ei
fN:
	tw = m.G1
	h3 = 0
	if base.B2i32(tw == h3)|base.B2i32(el == h3) != 0 {
		goto fO
	}
	em = ek
fP:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(el == 1) != 0 {
		goto fQ
	}
	aY = ej
fR:
	tC = m.G1
	if tC == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	tM = m.G1
	if tM == 1 {
		G = eh
		H = A
		I = aX
		J = S
		K = aW
		L = cb
		N = R
		O = 0
		goto b
	}
	en = h8
	goto fu
fK:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 8
	tm = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(tm)))
	tn = *(*int32)(unsafe.Add(a, uint32(h2)))
	to = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	ej = tn
	ek = to
	goto fL
N:
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = h6
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH + 4
	tI = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = ej
	*(*int32)(unsafe.Add(a, uint32(h7)+4)) = h5
	tJ = m.G2
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tL + 8
	h8 = 0
	goto M
fM:
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts - 4
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	el = tv
	goto fN
fO:
	m.StepsLeft = b - 1
	tx = Fn4485(m, 48)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		h5 = ek
		h6 = 0
		goto N
	}
	em = tx
	goto fP
fQ:
	m.StepsLeft = b - 1
	tA = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	h4 = 1
	tB = m.G1
	if tB == h4 {
		h5 = em
		h6 = h4
		goto N
	}
	aY = tA
	goto fR
fS:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = em
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 18073952
	*(*int64)(unsafe.Add(a, uint32(aY))) = 770
	h8 = aY
	goto M
fv:
	h9 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+61)) = uint16(h9)
	tO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(tO)
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = en
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(h9)
	cc = d + 48
	goto fw
fx:
	m.StepsLeft = b - 1
	tQ = Fn6567(m, A, cc)
	a = m.M
	b = m.StepsLeft
	ia = 1
	tR = m.G1
	if tR == ia {
		G = cc
		H = A
		I = aX
		J = S
		K = aW
		L = cb
		N = R
		O = ia
		goto b
	}
	eo = tQ
	goto fy
fz:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	tT = *(*int32)(unsafe.Add(a, uint32(cd+20)))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if !(5 <= uint32(tU)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, tT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, cd)
	a = m.M
	b = m.StepsLeft
	bo = base.B2i32(eo == 0)
	ce = cd
	goto fA
fB:
	ib = tV
	goto fC
fD:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(F == 2) != 0 {
		goto fT
	}
	f = aX
fU:
	tZ = m.G1
	if tZ == 0 {
		goto fV
	}
	Z = bo
	bp = aW
	au = ce
fW:
	t1 = m.G1
	if bp != 0 {
		goto fX
	}
	ie = 1
fY:
	if ie != 0 {
		goto fZ
	}
	cg = bp
f0:
	ua = m.G1
	ub = m.G1
	if ub != 0 {
		goto f1
	}
	bq = base.B2i32(Z == 0)
f2:
	if bq != 0 {
		goto f3
	}
	ih = 1
f4:
	if ih != 0 {
		goto f5
	}
	er = bq
f6:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(F == 6) != 0 {
		goto f7
	}
	ex = Z
f8:
	uM = m.G1
	if uM == 0 {
		goto f9
	}
	eA = ex
	ch = S
	ci = cg
	a0 = er
	aa = R
ga:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(F == 7) != 0 {
		goto gb
	}
	ai = eA
gc:
	uU = m.G1
	if uU == 0 {
		goto gd
	}
ge:
	uV = m.G1
	if base.B2i32(uV == 0)|base.B2i32(F == 8) != 0 {
		goto gf
	}
	av = ci
gg:
	vr = m.G1
	if vr != 0 {
		goto gh
	}
	bt = base.B2i32(av == 0)
gi:
	vs = m.G1
	if vs == 0 {
		goto gj
	}
	cj = A
gk:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(F == 9) != 0 {
		goto gl
	}
	eI = bt
gm:
	v4 = m.G1
	if v4 == 0 {
		goto gn
	}
	cn = cj
	eJ = eI
gp:
	v6 = m.G1
	if v6 == 0 {
		goto gq
	}
	co = ai
	eK = a0
gr:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(F == 10) != 0 {
		goto gs
	}
	eL = cn
gt:
	wa = m.G1
	if wa != 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = eL
	wb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	wc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iR = wb
	iS = 0
	iT = wc
	iU = aa
gv:
	aw = iR
	eM = iS
	cp = iT
	cq = iU
gw:
	wd = m.G1
	if wd == 0 {
		goto gx
	}
gy:
	iX = aw
	iY = cq
	eR = f
	iZ = eM
	i0 = av
	i1 = cp
	i2 = aa
	goto fE
fT:
	ic = 1
	m.StepsLeft = b - 1
	tX = Fn4369(m, ic, 36)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == ic {
		G = bo
		H = A
		I = aX
		J = S
		K = aW
		L = ce
		N = R
		O = 2
		goto b
	}
	f = tX
	goto fU
fV:
	id = *(*int32)(unsafe.Add(a, uint32(d)+52))
	t0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Z = t0
	bp = base.B2i32(id == 0)
	au = id
	goto fW
fX:
	ie = t1
	goto fY
fZ:
	t2 = m.G1
	if base.B2i32(t2 == 0)|base.B2i32(F == 3) != 0 {
		goto gz
	}
	cf = bp
gA:
	t5 = m.G1
	if t5 == 0 {
		goto gB
	}
gC:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(F == 4) != 0 {
		goto gD
	}
	ep = cf
gE:
	t9 = m.G1
	if t9 == 0 {
		goto gF
	}
gG:
	cg = ep
	goto f0
gz:
	m.StepsLeft = b - 1
	t3 = Fn4430(m, au, 56)
	a = m.M
	b = m.StepsLeft
	t4 = m.G1
	if t4 == 1 {
		G = Z
		H = A
		I = f
		J = S
		K = bp
		L = au
		N = R
		O = 3
		goto b
	}
	cf = t3
	goto gA
gB:
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	goto gC
gD:
	ig = 4
	m.StepsLeft = b - 1
	t7 = Fn4430(m, au, ig)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == 1 {
		G = Z
		H = A
		I = f
		J = S
		K = cf
		L = au
		N = R
		O = ig
		goto b
	}
	ep = t7
	goto gE
gF:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ep
	goto gG
f1:
	bq = au
	goto f2
f3:
	ih = ua
	goto f4
f5:
	uc = m.G1
	if base.B2i32(uc == 0)|base.B2i32(F == 5) != 0 {
		goto gH
	}
	eq = bq
gI:
	uf = m.G1
	if uf == 0 {
		goto gJ
	}
gK:
	er = eq
	goto f6
gH:
	m.StepsLeft = b - 1
	ud = Fn4430(m, Z, 4)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		G = Z
		H = A
		I = f
		J = S
		K = cg
		L = bq
		N = R
		O = 5
		goto b
	}
	eq = ud
	goto gI
gJ:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eq
	goto gK
f7:
	es = 0
	uh = m.G1
	if uh == 2 {
		goto gL
	}
	et = es
	eu = es
gM:
	uo = m.G1
	if uo == 2 {
		goto gN
	}
	ev = es
gO:
	uv = m.G1
	ij = 0
	if base.B2i32(uv == ij)|base.B2i32(ev == ij) != 0 {
		goto gP
	}
	ew = eu
gQ:
	uy = m.G1
	if base.B2i32(uy == 0)|base.B2i32(ev == 1) != 0 {
		goto gR
	}
	aZ = et
gS:
	uB = m.G1
	if uB == 0 {
		goto gT
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	uL = m.G1
	if uL == 1 {
		G = Z
		H = A
		I = f
		J = S
		K = cg
		L = er
		N = R
		O = 6
		goto b
	}
	ex = io
	goto f8
gL:
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk - 8
	ul = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ul)))
	um = *(*int32)(unsafe.Add(a, uint32(ii)))
	un = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	et = um
	eu = un
	goto gM
P:
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = im
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG + 4
	uH = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(in))) = et
	*(*int32)(unsafe.Add(a, uint32(in)+4)) = il
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK + 8
	io = 0
	goto O
gN:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 4
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	ev = uu
	goto gO
gP:
	m.StepsLeft = b - 1
	uw = Fn4485(m, 48)
	a = m.M
	b = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		il = eu
		im = 0
		goto P
	}
	ew = uw
	goto gQ
gR:
	m.StepsLeft = b - 1
	uz = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	ik = 1
	uA = m.G1
	if uA == ik {
		il = ew
		im = ik
		goto P
	}
	aZ = uz
	goto gS
gT:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = ew
	*(*int64)(unsafe.Add(a, uint32(aZ)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 18073952
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 770
	io = aZ
	goto O
f9:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ex
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	br = 0
	*(*int32)(unsafe.Add(a, uint32(d)+41)) = br
	uN = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(uN)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = br
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br
	ip = 12
	iq = *(*int32)(unsafe.Add(a, uint32(bs+ip)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ir+16)))
	uO = *(*int32)(unsafe.Add(a, uint32(ey+44)))
	uP = *(*int32)(unsafe.Add(a, uint32(ir+ip)))
	is = base.B2i32(uO != uP)
	if is == br {
		goto gU
	}
	ez = br
gV:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ez
	eA = ez
	ch = ey
	ci = is
	a0 = iq
	aa = bs
	goto ga
gU:
	uQ = *(*int32)(unsafe.Add(a, uint32(ey+48)))
	ez = uQ
	goto gV
gb:
	m.StepsLeft = b - 1
	uS = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	uT = m.G1
	if uT == 1 {
		G = eA
		H = A
		I = f
		J = ch
		K = ci
		L = a0
		N = aa
		O = 7
		goto b
	}
	ai = uS
	goto gc
gd:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[36]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	goto ge
gf:
	uW = m.G1
	if uW == 2 {
		goto gW
	}
	y = ai
	iu = 0
gX:
	u3 = m.G0
	u4 = m.G1
	if u4 != 0 {
		goto gY
	}
	eB = u3
gZ:
	u5 = m.G1
	u6 = m.G1
	if u6 == 2 {
		goto g0
	}
	iv = 0
g1:
	if base.B2i32(u5 == 0)|base.B2i32(iv == 0) != 0 {
		goto g2
	}
	ix = y
g3:
	vg = m.G1
	if vg == 0 {
		goto g4
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	vq = m.G1
	if vq == 1 {
		G = ai
		H = A
		I = f
		J = ch
		K = ci
		L = a0
		N = aa
		O = 8
		goto b
	}
	av = iz
	goto gg
g5:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = 0
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + 4
	vm = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = y
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = eB
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 8
	iz = 0
	goto Q
gW:
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ - 8
	u0 = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(u0)))
	u1 = *(*int32)(unsafe.Add(a, uint32(it)))
	u2 = *(*int32)(unsafe.Add(a, uint32(it)+4))
	y = u1
	iu = u2
	goto gX
gY:
	eB = iu
	goto gZ
g0:
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 - 4
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)))
	iv = vc
	goto g1
g2:
	vd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	switch vd {
	case 0:
		goto g6
	case 1:
		goto g7
	default:
	case 3:
		goto g8
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vf = m.G1
	if vf == 1 {
		goto g5
	}
	ix = eC
	goto g3
g6:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37]))) = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = y
	*(*int32)(unsafe.Add(a, uint32(y+4))) = y + 24584
	*(*int32)(unsafe.Add(a, uint32(y))) = y + 8
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[39]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[40])) = y
	m.StepsLeft = b - 1
	Fn9765(m, y)
	a = m.M
	b = m.StepsLeft
	eC = -1
	goto t
g8:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36]))) = 2
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	ve = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	eC = ve
	goto t
g7:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36]))) = 2
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = iw
	eC = iw
	goto t
g4:
	m.G0 = eB
	iz = ix
	goto Q
gh:
	bt = ch
	goto gi
gj:
	if bt != 0 {
		cn = A
		eJ = bt
		goto gp
	}
	vt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cj = vt
	goto gk
gl:
	bu = 0
	vv = m.G1
	if vv == 2 {
		goto g9
	}
	cl = cj
	iA = bu
	iB = bu
	iC = bu
ha:
	vE = m.G1
	if vE == 2 {
		goto hb
	}
	iD = bu
hc:
	vL = m.G1
	vM = m.G1
	if vM != 0 {
		goto hd
	}
	iE = 12
	iF = *(*int32)(unsafe.Add(a, uint32(cl+iE)))
	iG = 16
	iH = iF + iG
	vN = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(iH))) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ+iG)))
	vO = *(*int32)(unsafe.Add(a, uint32(iK+44)))
	vP = *(*int32)(unsafe.Add(a, uint32(iJ+iE)))
	if vO == vP {
		goto he
	}
	eD = iI
hf:
	iL = *(*int32)(unsafe.Add(a, uint32(iF+20)))
	eE = vN
	eF = iL
	eG = eD
	iM = base.B2i32(eD == iL)
hg:
	if iM != 0 {
		goto hh
	}
	iN = 1
hi:
	eH = 0
	vR = m.G1
	if base.B2i32(vR == eH)|base.B2i32(iD == eH) != 0 {
		goto hj
	}
	iO = eH
hk:
	if iO != 0 {
		goto hl
	}
hm:
	vT = m.G1
	if vT == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	v3 = m.G1
	if v3 == 1 {
		G = ai
		H = cj
		I = f
		J = bt
		K = av
		L = a0
		N = aa
		O = 9
		goto b
	}
	eI = iP
	goto gm
g9:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 16
	vz = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(vz)))
	vA = *(*int32)(unsafe.Add(a, uint32(ck)))
	vB = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	vC = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	vD = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	cl = vA
	iA = vD
	iB = vB
	iC = vC
	goto ha
ho:
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = 0
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY + 4
	vZ = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = eE
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + 16
	iP = 0
	goto R
hb:
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH - 4
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	iD = vK
	goto hc
hd:
	eE = iA
	eF = iB
	eG = iC
	iM = bu
	goto hg
he:
	vQ = *(*int32)(unsafe.Add(a, uint32(iK+48)))
	eD = vQ
	goto hf
hh:
	iN = vL
	goto hi
hj:
	iO = iN
	goto hk
hl:
	m.StepsLeft = b - 1
	Fn8982(m, eF, eG)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == 1 {
		goto ho
	}
	goto hm
hn:
	iP = eE
	goto R
gn:
	v5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aw = ai
	eM = eI
	cp = a0
	cq = v5
	goto gw
gq:
	iQ = d + 8
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = iQ
	co = d + 36
	eK = iQ
	goto gr
gs:
	m.StepsLeft = b - 1
	v8 = Fn6568(m, co, cn)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		G = co
		H = cn
		I = f
		J = eJ
		K = av
		L = eK
		N = aa
		O = 10
		goto b
	}
	eL = v8
	goto gt
gu:
	iR = co
	iS = eJ
	iT = eK
	iU = eL
	goto gv
gx:
	*(*int32)(unsafe.Add(a, uint32(cq+12))) = cp
	we = m.G0
	eN = we - 16
	m.G0 = eN
	if aw == 0 {
		goto u
	}
	wf = *(*int32)(unsafe.Add(a, _consts[41]))
	if wf != 0 {
		goto hp
	}
	m.StepsLeft = b - 1
	Fn9752(m, aw)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = eN + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	wk = *(*int32)(unsafe.Add(a, uint32(eQ+20)))
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if !(5 <= uint32(wl)) {
	}
	m.StepsLeft = b - 1
	Fn4506(m, wk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4506(m, eQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	if av != 0 {
		i3 = aw
		i4 = cq
		i5 = f
		eS = eM
		i6 = av
		i7 = cp
		eT = aa
		goto fG
	}
	goto gy
hp:
	iV = *(*int32)(unsafe.Add(a, _consts[42]))
	if iV == 0 {
		goto hq
	}
	bv = iV
hr:
	if bv == 0 {
		cr = bv
		goto j
	}
	wh = *(*int32)(unsafe.Add(a, _consts[43]))
	if wh != 0 {
		cr = bv
		goto j
	}
	wi = *(*int32)(unsafe.Add(a, uint32(bv+328)))
	m.StepsLeft = b - 1
	Fn4431(m, wi, aw)
	a = m.M
	b = m.StepsLeft
	goto u
j:
	m.StepsLeft = b - 1
	wj = Fn4342(m, cr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, wj, aw)
	a = m.M
	b = m.StepsLeft
	goto u
hq:
	eO = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = eO
	eP = 0
	if eO == eP {
		cr = eP
		goto j
	}
	iW = *(*int32)(unsafe.Add(a, uint32(eO+28)))
	if iW == 0 {
		cr = eP
		goto j
	}
	wg = *(*int32)(unsafe.Add(a, uint32(iW+12)))
	bv = wg
	goto hr
fF:
	m.G0 = d - -64
	jc = eR
	goto L
fH:
	wo = m.G1
	if wo == 2 {
		goto hs
	}
	eU = eT
ht:
	wv = m.G1
	if wv == 2 {
		goto hu
	}
	i8 = 0
hv:
	wC = m.G1
	if wC == 0 {
		goto hw
	}
	eV = eU
hx:
	wE = m.G1
	ja = 0
	if base.B2i32(wE == ja)|base.B2i32(i8 == ja) != 0 {
		goto hy
	}
hz:
	wG = m.G1
	if wG == 0 {
		goto hA
	}
hB:
	wR = m.G1
	if wR == 1 {
		G = i3
		H = i4
		I = i5
		J = eS
		K = i6
		L = i7
		N = eT
		O = 11
		goto b
	}
	goto fI
hs:
	wp = m.G2
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = wr - 4
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	eU = wu
	goto ht
hC:
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = 0
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	jb = 4
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL + jb
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wN))) = eV
	wO = m.G2
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wO))) = wQ + jb
	goto hB
hu:
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy - 4
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	i8 = wB
	goto hv
hw:
	i9 = *(*int32)(unsafe.Add(a, uint32(eU+12)))
	*(*int32)(unsafe.Add(a, uint32(i9+16))) = eS
	wD = *(*int32)(unsafe.Add(a, uint32(i9+8)))
	eV = wD
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn9548(m, eV)
	a = m.M
	b = m.StepsLeft
	wF = m.G1
	if wF == 1 {
		goto hC
	}
	goto hz
hA:
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if cs == 0 {
		jh = cs
		ax = z
		ji = aV
		goto b4
	}
	jd = 10
	je = 2
	goto bX
bY:
	w5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if w5 != 0 {
		eX = a1
		eY = a2
		ct = a3
		goto A
	}
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(aN))) = eW
	w7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(w7)
	goto b2
b3:
	*(*uint8)(unsafe.Add(a, uint32(ae+20))) = uint8(ct)
	m.G0 = a9 + 16
	goto B
b5:
	xa = *(*int32)(unsafe.Add(a, _consts[44]))
	if ax == 0 {
		goto S
	}
	if ax&3 != 0 {
		goto S
	}
	xb = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	cu = xb
v:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu
	eZ = xa
	goto b6
S:
	switch ax {
	case 0:
		jk = 18728596
		goto hD
	default:
	case 2:
		goto hE
	case 6:
		goto hF
	}
	if ax&1 != 0 {
		goto hG
	}
	jj = 18730076
hH:
	jk = jj
hD:
	xe = *(*int32)(unsafe.Add(a, uint32(jk)))
	cu = xe
	goto v
hF:
	xd = *(*int32)(unsafe.Add(a, _consts[45]))
	cu = xd
	goto v
hE:
	xc = *(*int32)(unsafe.Add(a, _consts[46]))
	cu = xc
	goto v
hG:
	jj = 18728524
	goto hH
b7:
	m.StepsLeft = b - 1
	Fn3887(m, eZ, 16950553, a9)
	a = m.M
	b = m.StepsLeft
	xg = m.G1
	if xg == 1 {
		cv = jh
		cw = ax
		cx = eZ
		cy = ji
		cz = 3
		goto f
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	xt = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	*(*int32)(unsafe.Add(a, uint32(c5))) = xt
	cA = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	xu = m.G0
	e0 = xu - 16
	m.G0 = e0
	if cA == 0 {
		goto w
	}
	xv = *(*int32)(unsafe.Add(a, _consts[41]))
	if xv != 0 {
		goto hI
	}
	m.StepsLeft = b - 1
	Fn9752(m, cA)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = e0 + 16
	m.G0 = aK + 32
	m.StepsLeft = b
	return h
hI:
	jl = *(*int32)(unsafe.Add(a, _consts[42]))
	if jl == 0 {
		goto hJ
	}
	bw = jl
hK:
	if bw == 0 {
		cB = bw
		goto k
	}
	xx = *(*int32)(unsafe.Add(a, _consts[43]))
	if xx != 0 {
		cB = bw
		goto k
	}
	xy = *(*int32)(unsafe.Add(a, uint32(bw+328)))
	m.StepsLeft = b - 1
	Fn4431(m, xy, cA)
	a = m.M
	b = m.StepsLeft
	goto w
k:
	m.StepsLeft = b - 1
	xz = Fn4342(m, cB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, xz, cA)
	a = m.M
	b = m.StepsLeft
	goto w
hJ:
	e1 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = e1
	e2 = 0
	if e1 == e2 {
		cB = e2
		goto k
	}
	jm = *(*int32)(unsafe.Add(a, uint32(e1+28)))
	if jm == 0 {
		cB = e2
		goto k
	}
	xw = *(*int32)(unsafe.Add(a, uint32(jm+12)))
	bw = xw
	goto hK
}
func Fn7536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, gV, gW, gX, gY, gZ, W, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, f, eb, ec, cN, cO, cP, cQ, cR, ed, cS, cT, cU, cV int32
	var cW, cX, ee, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, hs int32
	var ht, hu, hv, hw, hx, hy, n, hz, hA, bp, hB, hC, ef, da, aj, aL int32
	var hD, hE, eg, eh, bq, db, hF, ei, dc, hG, ej, hH, hI, br, hJ, dd int32
	var ek, el, hK, hL, aE, bs, em, hM, en, hN, de, eo, ep, eq, c, j int32
	var k, er, es, g, h, i, et, eu, o, p, q, ev, ew, ex, ey, ez int32
	var eA, Y, eB, r, Z, eC, eD, eE, eF, s, eG, hO, eH, eI, l, df int32
	var eJ, eK, eL, eM, af, aM, aN, au, ag, ay, hP, az, bt, dg, a8, aO int32
	var hQ, hR, eN, hS, d, hT, hU, hV, aF, eO, eP, hW, eQ, eR, bu, bv int32
	var dh, ap, hX, hY, hZ, e, h0, eS, di, h1, h2, bw, U, a9, h3, h4 int32
	var h5, aP, h6, h7, ba, h8, eT, h9, ia, ac, ib, ic, bb, bx, id, eU int32
	var ie, ig, by, ih, eV, eW, dj, bc, ad, ii, eX, eY, eZ, e0, dk, aa int32
	var ij, ik, il, dl, im, bz, in, io, bA, ip, iq, ir, bB, is, it, bC int32
	var iu, iv, iw, dm, ix, e1, dn, bd, iy, iz, iA, do, iB, bD, iC, iD int32
	var bE, iE, iF, iG, bF, iH, iI, bG, iJ, iK, iL, dp, iM, e2, dq, e3 int32
	var iN, e4, e5, e6, e7, ab, e8, e9, fa, as, ah, iO, iP, bH, aQ, iQ int32
	var fb, iR, iS, iT, bI, iU, iV, iW, bJ, iX, iY, iZ, a2, i0, i1, i2 int32
	var aR, bK, i3, i4, i5, bL, i6, i7, i8, aS, i9, ja, jb, dr, jc, jd int32
	var je, bM, jf, fc, fd, fe, aq, aG, aH, jg, bN, bO, jh, ff, fg, fh int32
	var ds, aT, dt, ji, jj, jk, av, jl, jm, bP, fi, fj, jn, du, bQ, bR int32
	var jo, fk, aA, fl, jp, bS, jq, jr, js, dv, jt, fm, dw, fn, fo, fp int32
	var fq, dx, dy, a3, ju, bT, fr, dz, bU, aU, jv, jw, bV, jx, jy, jz int32
	var bW, jA, jB, a4, jC, jD, jE, bX, jF, fs, aV, aw, ax, jG, jH, be int32
	var jI, ft, jJ, jK, jL, fu, dA, jM, dB, bY, bZ, b0, b1, b2, b3, jN int32
	var b4, aW, aX, at, aY, ak, al, am, an, ao, jO, bf, jP, jQ, jR, jS int32
	var jT, b5, jU, b6, jV, aI, dC, ai, dD, b7, aJ, aZ, jW, jX, jY, ae int32
	var jZ, b8, j0, fv, fw, b9, aK, j1, j2, j3, dE, j4, j5, ca, j6, j7 int32
	var j8, dF, j9, ka, bg, fx, kb, kc, kd, fy, fz, ke, kf, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, cb, cc, cd, ce, kg, kh, ki, cf, kj, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, kk, fR, fS, fT, fU, fV, bh, fW, cg int32
	var ch, ar, aB, kl, dG, ci, km, fX, fY, cj, ck, kn, fZ, ko, kp, kq int32
	var f0, cl, kr, f1, f2, ks, kt, dH, ku, kv, f3, f4, aC, a0, kw, cm int32
	var kx, f5, dI, dJ, f6, ky, dK, f7, kz, kA, dL, dM, cn, f8, a5, dN int32
	var co, dO, bi, kB, cp, kC, kD, kE, kF, kG, cq, kH, kI, kJ, kK, a1 int32
	var f9, ga, gb, kL, kM, kN, kO, kP, kQ, kR, cr, kS, kT, gc, kU, dP int32
	var aD, kV, gd, cs, kW, ge, dQ, kX, gf, kY, kZ, ct, k0, k1, gg, k2 int32
	var dR, k3, gh, gi, k4, k5, k6, dS, dT, dU, k7, k8, k9, la, lb, lc int32
	var cu, ld, le, lf, gj, lg, bj, lh, cv, li, dV, gk, gl, lj, dW, gm int32
	var gn, lk, ll, gp, dX, lm, gq, bk, gr, gs, gt, gu, ln, gv, lo, gw int32
	var lp, bl, a6, bm, cw, bn, bo, a7, lq, lr, gx, gy, cx, gz, gA, ls int32
	var lt, lu, gB, cy, lv, gC, gD, lw, lx, dY, gE, ly, gF, gG, gH, cz int32
	var lz, cA, cB, lA, lB, lC, dZ, lD, d0, d1, cC, d2, cD, cE, cF, cG int32
	var cH, lE, lF, lG, d3, d4, d5, gI, gJ, cI, gK, lH, gL, gM, gN, cJ int32
	var cK, d6, d7, lI, gO, lJ, lK, lL, gP, cL, lM, gQ, gR, lN, lO, d8 int32
	var lP, lQ, gS, lR, cM, d9, ea, lS, lT, lU, gT, lV, lW, lX, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, lY, lZ, l1, l2, l3, l4, X, l5 int32
	var l6, l7 int32
	var gU int64
	V = 0
	gV = m.G1
	if gV == 2 {
		goto w
	}
	f = l0
	eb = V
	ec = V
	cN = V
	cO = V
	cP = V
	cQ = V
	cR = V
	ed = V
	cS = V
	cT = V
	cU = V
	cV = V
	cW = V
	cX = V
	ee = V
	cY = V
	cZ = V
	c0 = V
	c1 = V
	c2 = V
	c3 = V
	c4 = V
	c5 = V
	c6 = V
	c7 = V
	c8 = V
	c9 = V
x:
	hs = m.G1
	if hs == 2 {
		goto y
	}
	n = V
z:
	hz = m.G1
	if hz == 0 {
		goto A
	}
	da = eb
	aj = ed
	aL = ee
B:
	hD = m.G1
	if hD == 0 {
		goto C
	}
	bq = da
	db = ec
D:
	hF = m.G1
	if bq != 0 {
		goto E
	}
	ei = 1
F:
	dc = 0
	hG = m.G1
	if base.B2i32(hG == dc)|base.B2i32(n == dc) != 0 {
		goto G
	}
	ej = dc
H:
	if ej != 0 {
		goto I
	}
	br = db
J:
	hJ = m.G1
	if hJ == 0 {
		goto K
	}
	ep = bq
	eq = br
	c = cP
	j = cS
	k = cT
	er = cU
	es = cW
	g = cX
	h = cY
	i = cZ
	et = c0
	eu = c5
	o = c6
	p = c7
	q = c8
L:
	ev = ep
	ew = eq
	ex = cN
	ey = cO
	ez = cQ
	eA = cR
	Y = er
	eB = cV
	r = es
	Z = et
	eC = c1
	eD = c2
	eE = c3
	eF = c4
	s = eu
	eG = c9
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto N
	}
	eI = ev
	l = eG
O:
	df = eI
	eJ = ew
	eK = ex
	eL = ey
	eM = ez
	af = eA
	aM = eB
	aN = eC
	au = eD
	ag = eE
	ay = eF
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	if hP != 0 {
		goto Q
	}
	az = df & 1
R:
	bt = eJ
	dg = eK
	a8 = eL
	aO = eM
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(n == 1) != 0 {
		goto T
	}
	d = bt
U:
	hT = m.G1
	if hT == 0 {
		goto V
	}
	dh = dg
	ap = a8
W:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(n == 2) != 0 {
		goto X
	}
	e = aO
Y:
	h0 = m.G1
	if h0 == 0 {
		goto Z
	}
	di = dh
aa:
	h1 = m.G1
	if h1 == 0 {
		goto ab
	}
	bw = az
	U = aM
	a9 = aN
ac:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(n == 3) != 0 {
		goto ad
	}
	aP = bw
ae:
	h6 = m.G1
	if h6 == 0 {
		goto af
	}
	ba = di
ag:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(n == 4) != 0 {
		goto ah
	}
	ac = ay
ai:
	ib = m.G1
	if ib == 0 {
		goto aj
	}
	bb = ba
	bx = a9
ak:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(n == 5) != 0 {
		goto al
	}
	by = aP
am:
	ih = m.G1
	if ih == 0 {
		goto an
	}
	eW = by
ao:
	dj = eW
	bc = bb
	ad = bx
ap:
	ii = m.G1
	if ii == 0 {
		goto aq
	}
	dk = dj
	aa = au
ar:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(n == 6) != 0 {
		goto as
	}
	dl = dk
at:
	im = m.G1
	if im != 0 {
		goto au
	}
	bz = base.B2i32(dl != 1)
av:
	in = m.G1
	if in == 0 {
		goto aw
	}
	bA = bz
ax:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(n == 7) != 0 {
		goto ay
	}
	bB = bA
az:
	is = m.G1
	if is == 0 {
		goto aA
	}
	bC = bc
aB:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(n == 8) != 0 {
		goto aC
	}
	dm = bB
aD:
	ix = m.G1
	if dm != 0 {
		goto aE
	}
	e1 = 1
aF:
	if e1 == 0 {
		goto c
	}
	dn = dm
	bd = bC
aG:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(n == 9) != 0 {
		goto aH
	}
	do = dn
aI:
	iB = m.G1
	if iB != 0 {
		goto aJ
	}
	bD = base.B2i32(do != 1)
aK:
	iC = m.G1
	if iC == 0 {
		goto aL
	}
	bE = bD
aM:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(n == 10) != 0 {
		goto aN
	}
	bF = bE
aO:
	iH = m.G1
	if iH == 0 {
		goto aP
	}
	bG = bd
aQ:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(n == 11) != 0 {
		goto aR
	}
	dp = bF
aS:
	iM = m.G1
	if dp != 0 {
		goto aT
	}
	e2 = 1
aU:
	if e2 == 0 {
		goto c
	}
	dq = dp
	e3 = bG
aV:
	iN = m.G1
	if iN == 0 {
		goto aW
	}
	e7 = dq
	ab = e3
	e8 = ag
aX:
	e9 = e7
	fa = ap
	as = af
	ah = e8
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = m.G1
	if iO == 0 {
		goto aZ
	}
	bH = e9
	aQ = fa
a0:
	iQ = m.G1
	if aQ != 0 {
		goto a1
	}
	fb = 1
a2:
	if fb != 0 {
		goto a3
	}
	fd = bH
	fe = aQ
a4:
	aq = fd
	aG = fe
	aH = as
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = m.G1
	if jg == 0 {
		goto a5
	}
	ds = aq
	aT = aG
	dt = aH
a6:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(n == 17) != 0 {
		goto a7
	}
	av = dt
a8:
	jl = m.G1
	if jl == 0 {
		goto a9
	}
	du = ds
	bQ = aT
	bR = av
ba:
	jo = m.G1
	if bQ != 0 {
		goto bb
	}
	fk = 1
bc:
	if fk == 0 {
		dx = du
		dy = bQ
		a3 = bR
		goto j
	}
	aA = du
	fl = bQ
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = m.G1
	if jp != 0 {
		goto be
	}
	bS = aA + d
bf:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(n == 18) != 0 {
		goto bg
	}
	dv = bS
bh:
	jt = m.G1
	if jt == 0 {
		goto bi
	}
	fp = aA
	fq = dv
bj:
	dx = fp
	dy = fq
	a3 = bR
j:
	ju = m.G1
	if ju == 0 {
		goto bk
	}
	dz = dx
	bU = dy
	aU = a3
k:
	jv = m.G1
	if jv == 0 {
		goto bl
	}
	bV = dz
bm:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(n == 19) != 0 {
		goto bn
	}
	bW = bV
bo:
	jA = m.G1
	if jA == 0 {
		goto bp
	}
	a4 = bU
bq:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(n == 20) != 0 {
		goto br
	}
	bX = bW
bs:
	jF = m.G1
	if jF == 0 {
		goto bt
	}
	aV = bX
	aw = a4
	ax = aU
d:
	jG = m.G1
	if jG == 0 {
		goto bu
	}
	be = aV
bv:
	jI = m.G1
	if be != 0 {
		goto bw
	}
	ft = 1
bx:
	if ft != 0 {
		goto by
	}
	dA = be
bz:
	jM = m.G1
	if jM == 0 {
		goto bA
	}
	dB = dA
	bY = ab
	bZ = aw
	b0 = ax
	b1 = ad
	b2 = aa
	b3 = ah
l:
	jN = m.G1
	if jN == 0 {
		goto bB
	}
	b4 = dB
	aW = bY
	aX = bZ
	at = e
	aY = b0
	ak = U
	al = b1
	am = b2
	an = b3
	ao = ac
e:
	jO = m.G1
	if jO != 0 {
		goto bC
	}
	bf = s
bD:
	jP = m.G1
	if bf|jP == 0 {
		goto bE
	}
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(n == 22) != 0 {
		goto bF
	}
	b5 = d
bG:
	jU = m.G1
	if jU != 0 {
		goto bH
	}
	b6 = base.B2i32(b5 == 0)
bI:
	jV = m.G1
	if jV == 0 {
		goto bJ
	}
	aI = aY
bK:
	dC = b6
	ai = b5
	dD = aW
	b7 = aX
	aJ = Y
	aZ = Z
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(n == 23) != 0 {
		goto bM
	}
	ae = dC
bN:
	jZ = m.G1
	if jZ != 0 {
		goto bO
	}
	b8 = base.B2i32(ae <= 0)
bP:
	j0 = m.G1
	if j0 == 0 {
		goto bQ
	}
	b9 = b8
	aK = b7
bR:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(n == 24) != 0 {
		goto bS
	}
	dE = b9
bT:
	j4 = m.G1
	if j4 == 0 {
		goto bU
	}
	ca = dE
bV:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(n == 25) != 0 {
		goto bW
	}
	dF = ca
bX:
	j9 = m.G1
	ka = m.G1
	if ka != 0 {
		goto bY
	}
	bg = base.B2i32(ae == dF)
bZ:
	if bg != 0 {
		goto b0
	}
	fx = 1
b1:
	if fx != 0 {
		goto b2
	}
	fz = bg
b3:
	ke = m.G1
	if ke == 0 {
		goto b4
	}
	fG = fz
	fH = aJ
	fI = aZ
b5:
	cb = fG
	cc = aK
	cd = fH
	ce = fI
b6:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(n == 27) != 0 {
		goto b7
	}
	cf = ai
b8:
	kj = m.G1
	if cf != 0 {
		goto b9
	}
	fJ = 1
ca:
	if fJ == 0 {
		dC = ae
		ai = cf
		dD = cb
		b7 = cc
		aJ = cd
		aZ = ce
		goto bL
	}
	fK = ae
	fL = cf
	fM = cb
	fN = cc
	fO = aI
	fP = cd
	fQ = ce
cb:
	kk = m.G1
	if kk == 0 {
		goto cc
	}
	fT = fK
	fU = fL
cd:
	fV = fT
	bh = fU
	fW = fM
	cg = fN
	ch = fO
	ar = fP
	aB = fQ
ce:
	kl = m.G1
	if kl == 0 {
		goto cf
	}
	dG = fV
	ci = fW
cg:
	km = m.G1
	if km == 0 {
		goto ch
	}
	cj = dG
	ck = bh
ci:
	kn = m.G1
	if cj != 0 {
		goto cj
	}
	fZ = 1
ck:
	if fZ != 0 {
		goto cl
	}
	cl = ck
cm:
	kr = m.G1
	if kr == 0 {
		goto cn
	}
	f3 = cj
	f4 = cl
co:
	aC = f3
	a0 = f4
cp:
	kw = m.G1
	if kw != 0 {
		goto cq
	}
	cm = a0 & 8192
cr:
	kx = m.G1
	if kx == 0 {
		goto cs
	}
	a5 = a0
	dN = cm
	co = cg
	dO = at
	bi = ch
ct:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(n == 29) != 0 {
		goto cu
	}
	bj = dO
cv:
	lh = m.G1
	if lh == 0 {
		goto cw
	}
	bk = a5
	gr = dN
	gs = co
	gt = bj
	gu = bi
cx:
	ln = m.G1
	if ln == 0 {
		goto cy
	}
	bl = gr
	a6 = gs
	bm = gt
	cw = gu
	bn = j
	bo = k
	a7 = r
cz:
	lq = m.G1
	lr = m.G1
	if lr != 0 {
		goto cA
	}
	if a7 != 0 {
		gH = bk
		cz = cw
		goto cB
	}
	gx = 127
	gy = int32(uint32(bk)>>22) & gx
	cx = gy
	gz = base.B2i32(gy != gx)
cC:
	if gz != 0 {
		goto cD
	}
	gA = 1
cE:
	if gA != 0 {
		goto cF
	}
	cy = cx
cG:
	lv = m.G1
	if lv == 0 {
		goto cH
	}
	gF = cy
	gG = cw
cI:
	gH = gF
	cz = gG
cB:
	lz = m.G1
	if lz == 0 {
		goto cJ
	}
	cA = aC
	cB = gH
cK:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(n == 31) != 0 {
		goto cL
	}
	dZ = cB
cM:
	lD = m.G1
	if lD == 0 {
		goto cN
	}
cO:
	d0 = cA
	d1 = dZ
	cC = bl
	d2 = a6
	cD = bm
	cE = cz
	cF = bn
	cG = bo
	cH = a7
m:
	lE = m.G1
	if lE == 0 {
		goto cP
	}
	cJ = d0
	cK = d1
	d6 = d2
	d7 = c
cQ:
	lI = m.G1
	if cJ != 0 {
		goto cR
	}
	gO = 1
cS:
	if gO != 0 {
		goto cT
	}
	cL = cK
cU:
	lM = m.G1
	if lM == 0 {
		goto cV
	}
	cM = cJ
	d9 = cL
	ea = g
cW:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(n == 33) != 0 {
		goto cX
	}
	gT = cM
cY:
	lV = m.G1
	if lV == 0 {
		goto cZ
	}
c:
	lX = m.G1
	if lX == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 112
	gZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(W)))
	g1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(W)+24))
	g6 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	g7 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	g8 = *(*int32)(unsafe.Add(a, uint32(W)+36))
	g9 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	ha = *(*int32)(unsafe.Add(a, uint32(W)+44))
	hb = *(*int32)(unsafe.Add(a, uint32(W)+48))
	hc = *(*int32)(unsafe.Add(a, uint32(W)+52))
	hd = *(*int32)(unsafe.Add(a, uint32(W)+56))
	he = *(*int32)(unsafe.Add(a, uint32(W)+60))
	hf = *(*int32)(unsafe.Add(a, uint32(W)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(W)+68))
	hh = *(*int32)(unsafe.Add(a, uint32(W)+72))
	hi = *(*int32)(unsafe.Add(a, uint32(W)+76))
	hj = *(*int32)(unsafe.Add(a, uint32(W)+80))
	hk = *(*int32)(unsafe.Add(a, uint32(W)+84))
	hl = *(*int32)(unsafe.Add(a, uint32(W)+88))
	hm = *(*int32)(unsafe.Add(a, uint32(W)+92))
	hn = *(*int32)(unsafe.Add(a, uint32(W)+96))
	ho = *(*int32)(unsafe.Add(a, uint32(W)+100))
	hp = *(*int32)(unsafe.Add(a, uint32(W)+104))
	hq = *(*int32)(unsafe.Add(a, uint32(W)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = g0
	eb = hr
	ec = g1
	cN = g2
	cO = g3
	cP = g4
	cQ = g5
	cR = g6
	ed = g7
	cS = g8
	cT = g9
	cU = ha
	cV = hb
	cW = hc
	cX = hd
	ee = he
	cY = hf
	cZ = hg
	c0 = hh
	c1 = hi
	c2 = hj
	c3 = hk
	c4 = hm
	c5 = hl
	c6 = hn
	c7 = ho
	c8 = hp
	c9 = hq
	goto x
a:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = T
	l1 = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 + 4
	l4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(X)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(X)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(X)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(X)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(X)+108)) = S
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 112
	m.StepsLeft = b
	return 0
y:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	n = hy
	goto z
A:
	hA = m.G0
	bp = hA - 16
	m.G0 = bp
	hB = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(bp)+3)) = hB
	hC = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(bp))) = hC
	ef = *(*int32)(unsafe.Add(a, uint32(f+12)))
	da = base.B2i32(ef == 0)
	aj = bp
	aL = ef
	goto B
C:
	if da != 0 {
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = 127
	eh = int32(uint32(hE)>>22) & eg
	bq = base.B2i32(eh != eg)
	db = eh
	goto D
E:
	ei = hF
	goto F
G:
	ej = ei
	goto H
I:
	m.StepsLeft = b - 1
	hH = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		t = bq
		u = db
		v = cN
		w = cO
		x = cP
		y = cQ
		z = cR
		A = cS
		B = cT
		C = cU
		D = cV
		E = cW
		F = cX
		G = cY
		H = cZ
		I = c0
		J = c1
		K = c2
		L = c3
		N = c4
		O = c5
		P = c6
		Q = c7
		R = c8
		S = c9
		T = 0
		goto a
	}
	br = hH
	goto J
K:
	dd = f + 16
	ek = 0
	if br < ek {
		aE = ek
		goto n
	}
	el = br & 16777215
	hK = *(*int32)(unsafe.Add(a, _consts[31]))
	if hK <= el {
		aE = 0
		goto n
	}
	hL = *(*int32)(unsafe.Add(a, uint32(el<<4)+uint32(_consts[32])))
	aE = hL
n:
	bs = 0
	em = 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	en = base.B2i32(hM&32 == bs)
	if en == bs {
		goto c1
	}
	de = dd
c2:
	eo = de + aL
	ep = en
	eq = eo
	c = aE
	j = de
	k = eo
	er = em
	es = bs
	g = dd
	h = aE + 48
	i = aE + 20
	et = bs
	eu = em
	o = aE + 12
	p = aE + 24
	q = aE + 28
	goto L
c1:
	hN = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = hN
	goto c2
N:
	eH = 0
	eI = eH
	l = base.B2i32(r != eH)
	goto O
Q:
	az = df
	goto R
T:
	m.StepsLeft = b - 1
	hR = Fn6996(m, c, j, bt, k)
	a = m.M
	b = m.StepsLeft
	eN = 1
	hS = m.G1
	if hS == eN {
		t = az
		u = bt
		v = dg
		w = a8
		x = c
		y = aO
		z = af
		A = j
		B = k
		C = Y
		D = aM
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = aN
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = eN
		goto a
	}
	d = hR
	goto U
V:
	hU = base.B2i32(d == 0)
	if d == 0 {
		b4 = az
		aW = hU
		aX = a8
		at = aO
		aY = af
		ak = aM
		al = aN
		am = au
		an = ag
		ao = ay
		goto e
	}
	hV = base.B2i32(az == 0)
	if az == 0 {
		bu = hV
		bv = a8
		goto f
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if 4294967270 <= uint32(aF&-33-91) {
		goto c3
	}
	hW = base.B2i32(uint32(aF-58) < 4294967286)
	if uint32(aF-58) < 4294967286 {
		bu = hW
		bv = aF
		goto f
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	eR = base.B2i32(4294967269 < uint32(eQ&-33-91))
	if 4294967269 < uint32(eQ&-33-91) {
		b4 = az
		aW = eR
		aX = aF
		at = aO
		aY = af
		ak = aM
		al = aN
		am = au
		an = ag
		ao = ay
		goto e
	}
	bu = eR
	bv = aF
f:
	dh = bu
	ap = bv
	goto W
c3:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	eP = base.B2i32(uint32(eO-58) < 4294967286)
	if uint32(eO-58) < 4294967286 {
		bu = eP
		bv = aF
		goto f
	}
	b4 = az
	aW = eP
	aX = aF
	at = aO
	aY = af
	ak = aM
	al = aN
	am = au
	an = ag
	ao = ay
	goto e
X:
	m.StepsLeft = b - 1
	hY = Fn3503(m, d, k, c)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		t = az
		u = d
		v = dh
		w = ap
		x = c
		y = aO
		z = af
		A = j
		B = k
		C = Y
		D = aM
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = aN
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 2
		goto a
	}
	e = hY
	goto Y
Z:
	eS = base.B2i32(e <= 0)
	if e <= 0 {
		bt = d
		dg = eS
		a8 = ap
		aO = e
		goto S
	}
	di = eS
	goto aa
ab:
	h2 = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = h2
	U = d + e
	a9 = 4
	goto ac
ad:
	m.StepsLeft = b - 1
	h4 = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		t = bw
		u = d
		v = di
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = a9
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 3
		goto a
	}
	aP = h4
	goto ae
af:
	h7 = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = h7
	goto ag
ah:
	eT = 4
	m.StepsLeft = b - 1
	h9 = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, aP, eT, c)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		t = aP
		u = d
		v = ba
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = a9
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = eT
		goto a
	}
	ac = h9
	goto ai
aj:
	if ac != 0 {
		dj = aP
		bc = ba
		ad = a9
		goto ap
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = ic
	bx = 1
	goto ak
al:
	eU = 1
	m.StepsLeft = b - 1
	ie = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, aP, eU, c)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == eU {
		t = aP
		u = d
		v = bb
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = bx
		K = au
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 5
		goto a
	}
	by = ie
	goto am
an:
	eV = base.B2i32(by == 0)
	if by == 0 {
		dB = eV
		bY = bb
		bZ = ap
		b0 = af
		b1 = bx
		b2 = au
		b3 = ag
		goto l
	}
	eW = eV
	goto ao
aq:
	eX = 0
	eY = base.B2i32(e == eX)
	if eY == eX {
		goto c4
	}
	e0 = dj
c5:
	dk = e0
	aa = eY
	goto ar
c4:
	eZ = aj + 9
	base.MemoryCopy(m, eZ, d, e)
	e0 = eZ
	goto c5
as:
	m.StepsLeft = b - 1
	ik = Fn7537(m, d, e, c)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		t = dk
		u = d
		v = bc
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 6
		goto a
	}
	dl = ik
	goto at
au:
	bz = dl
	goto av
aw:
	if bz != 0 {
		dn = bz
		bd = bc
		goto aG
	}
	io = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = io
	goto ax
ay:
	m.StepsLeft = b - 1
	iq = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		t = bA
		u = d
		v = bc
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 7
		goto a
	}
	bB = iq
	goto az
aA:
	it = *(*int32)(unsafe.Add(a, uint32(h)))
	bC = it
	goto aB
aC:
	m.StepsLeft = b - 1
	iv = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, bB, ad, c)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		t = bB
		u = d
		v = bC
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 8
		goto a
	}
	dm = iv
	goto aD
aE:
	e1 = ix
	goto aF
aH:
	m.StepsLeft = b - 1
	iz = Fn7537(m, d, e, c)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		t = dn
		u = d
		v = bd
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 9
		goto a
	}
	do = iz
	goto aI
aJ:
	bD = do
	goto aK
aL:
	if bD != 0 {
		dq = bD
		e3 = bd
		goto aV
	}
	iD = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = iD
	goto aM
aN:
	m.StepsLeft = b - 1
	iF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		t = bE
		u = d
		v = bd
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 10
		goto a
	}
	bF = iF
	goto aO
aP:
	iI = *(*int32)(unsafe.Add(a, uint32(h)))
	bG = iI
	goto aQ
aR:
	m.StepsLeft = b - 1
	iK = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bF, ad, c)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		t = bF
		u = d
		v = bG
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 11
		goto a
	}
	dp = iK
	goto aS
aT:
	e2 = iM
	goto aU
aW:
	if aa == 0 {
		goto c6
	}
	e5 = dq
c7:
	e6 = 1
	e7 = e5
	ab = e - e6
	e8 = e6
	goto aX
c6:
	e4 = aj + 9
	base.MemoryCopy(m, d, e4, e)
	e5 = e4
	goto c7
aZ:
	if aa == 0 {
		goto c8
	}
c9:
	iP = *(*int32)(unsafe.Add(a, uint32(o)))
	bH = ab
	aQ = base.B2i32(iP <= 1)
	goto a0
c8:
	base.MemoryCopy(m, aj+9, d, e)
	goto c9
a1:
	fb = iQ
	goto a2
a3:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(n == 12) != 0 {
		goto da
	}
	bI = bH
db:
	iU = m.G1
	if iU == 0 {
		goto dc
	}
	bJ = bI
dd:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(n == 13) != 0 {
		goto de
	}
	a2 = bJ
df:
	i0 = m.G1
	if i0 == 0 {
		goto dg
	}
	aR = a2
	bK = aQ
dh:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(n == 14) != 0 {
		goto di
	}
	bL = bK
dj:
	i6 = m.G1
	if i6 == 0 {
		goto dk
	}
	aS = bL
dl:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(n == 15) != 0 {
		goto dm
	}
	dr = aR
dn:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(n == 16) != 0 {
		goto do
	}
	bM = dr
dp:
	jf = m.G1
	if jf == 0 {
		goto dq
	}
	fd = bM
	fe = aS
	goto a4
da:
	m.StepsLeft = b - 1
	iS = Fn3503(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		t = bH
		u = d
		v = ab
		w = aQ
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 12
		goto a
	}
	bI = iS
	goto db
dc:
	iV = base.B2i32(bI <= 0)
	if bI <= 0 {
		aV = iV
		aw = aQ
		ax = as
		goto d
	}
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = iW
	goto dd
de:
	m.StepsLeft = b - 1
	iY = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		t = bJ
		u = d
		v = ab
		w = aQ
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 13
		goto a
	}
	a2 = iY
	goto df
dg:
	i1 = base.B2i32(a2 == 0)
	if a2 == 0 {
		aV = a2
		aw = i1
		ax = as
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = a2 - 1
	bK = i2
	goto dh
di:
	m.StepsLeft = b - 1
	i4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, aR, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		t = aR
		u = d
		v = ab
		w = bK
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 14
		goto a
	}
	bL = i4
	goto dj
dk:
	i7 = base.B2i32(bL != e)
	if bL != e {
		aV = aR
		aw = i7
		ax = as
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = i8
	goto dl
dm:
	m.StepsLeft = b - 1
	ja = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aR, d, c)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		t = aR
		u = d
		v = ab
		w = aS
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 15
		goto a
	}
	dr = ja
	goto dn
do:
	m.StepsLeft = b - 1
	jd = Fn3503(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		t = dr
		u = d
		v = ab
		w = aS
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 16
		goto a
	}
	bM = jd
	goto dp
dq:
	fc = base.B2i32(bM <= 0)
	if bM <= 0 {
		aV = fc
		aw = aS
		ax = as
		goto d
	}
	dz = fc
	bU = aS
	aU = as
	goto k
a5:
	bN = aq + d
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if bO != 0 {
		fh = bO - 1
		*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(fh)
		ds = bN
		aT = aq
		dt = fh
		goto a6
	}
	jh = 255
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(jh)
	ff = aq - 1
	fg = base.B2i32(0 < aq)
	if 0 < aq {
		aq = ff
		aG = fg
		aH = bO
		goto b
	}
	aV = ff
	aw = fg
	ax = bO
	goto d
a7:
	m.StepsLeft = b - 1
	jj = Fn3503(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		t = ds
		u = d
		v = ab
		w = aT
		x = c
		y = e
		z = dt
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 17
		goto a
	}
	av = jj
	goto a8
a9:
	if 0 < av {
		goto dr
	}
	fj = base.B2i32(av != -1)
	if av != -1 {
		aq = ab
		aG = aT
		aH = fj
		goto b
	}
	jn = base.B2i32(ab <= aT)
	if ab <= aT {
		aq = ab
		aG = jn
		aH = fj
		goto b
	}
	du = ab
	bQ = base.B2i32(e == 1)
	bR = 0
	goto ba
dr:
	jm = base.B2i32(e == av)
	if e == av {
		dz = jm
		bU = aT
		aU = av
		goto k
	}
	bP = e - av
	if bP == 0 {
		aq = ab
		aG = bP
		aH = av
		goto b
	}
	fi = d + av
	base.MemoryFill(m, fi, int32(0), bP)
	aq = ab
	aG = bP
	aH = fi
	goto b
bb:
	fk = jo
	goto bc
be:
	bS = fl
	goto bf
bg:
	m.StepsLeft = b - 1
	jr = Fn3503(m, d, bS, c)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		t = aA
		u = d
		v = ab
		w = bS
		x = c
		y = e
		z = bR
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 18
		goto a
	}
	dv = jr
	goto bh
bi:
	fm = base.B2i32(dv == -1)
	if fm == 0 {
		goto ds
	}
	dw = 1
	fn = base.B2i32(dw < aA)
	fo = aA - dw
	if dw < aA {
		aA = fo
		fl = fn
		goto bd
	}
	fp = fo
	fq = fn
	goto bj
ds:
	dx = aA
	dy = fm
	a3 = aA
	goto j
bk:
	bT = e + (a3 ^ -1)
	if bT == 0 {
		aq = ab
		aG = bT
		aH = a3
		goto b
	}
	fr = d + a3 + 1
	base.MemoryFill(m, fr, int32(0), bT)
	aq = ab
	aG = bT
	aH = fr
	goto b
bl:
	jw = *(*int32)(unsafe.Add(a, uint32(i)))
	bV = jw
	goto bm
bn:
	m.StepsLeft = b - 1
	jy = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		t = bV
		u = d
		v = ab
		w = bU
		x = c
		y = e
		z = aU
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 19
		goto a
	}
	bW = jy
	goto bo
bp:
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = jB
	goto bq
br:
	m.StepsLeft = b - 1
	jD = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, bW, ad, c)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		t = bW
		u = d
		v = ab
		w = a4
		x = c
		y = e
		z = aU
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 20
		goto a
	}
	bX = jD
	goto bs
bt:
	fs = base.B2i32(bX == 0)
	if bX == 0 {
		aV = fs
		aw = a4
		ax = aU
		goto d
	}
	e9 = fs
	fa = a4
	as = aU
	ah = ah + 1
	goto aY
bu:
	if aa == 0 {
		goto dt
	}
du:
	jH = base.B2i32(ah == 1)
	if ah == 1 {
		dB = jH
		bY = ab
		bZ = aw
		b0 = ax
		b1 = ad
		b2 = aa
		b3 = ah
		goto l
	}
	if aa == 0 {
		goto dv
	}
dw:
	be = base.B2i32(ac == 0)
	goto bv
dt:
	base.MemoryCopy(m, d, aj+9, e)
	goto du
dv:
	base.MemoryCopy(m, aj, aj+9, e)
	goto dw
bw:
	ft = jI
	goto bx
by:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(n == 21) != 0 {
		goto dx
	}
	fu = be
dy:
	dA = fu
	goto bz
dx:
	m.StepsLeft = b - 1
	jK = Fn7537(m, aj, e, c)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		t = be
		u = d
		v = ab
		w = aw
		x = c
		y = e
		z = ax
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 21
		goto a
	}
	fu = jK
	goto dy
bA:
	ev = dA
	ew = d
	ex = ab
	ey = aw
	ez = e
	eA = ax
	Y = e
	eB = U
	r = d
	Z = d - j
	eC = ad
	eD = aa
	eE = ah
	eF = ac
	s = 0
	eG = l
	goto M
bB:
	df = l
	eJ = d
	eK = bY
	eL = bZ
	eM = e
	af = b0
	aM = U
	aN = b1
	au = b2
	ag = b3
	ay = ac
	goto P
bC:
	bf = b4
	goto bD
bE:
	jQ = *(*int32)(unsafe.Add(a, uint32(f)))
	fV = bf
	bh = jQ
	fW = aW
	cg = aX
	ch = aY
	ar = Y
	aB = Z
	goto ce
bF:
	m.StepsLeft = b - 1
	jS = Fn6996(m, c, j, k, k)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		t = bf
		u = d
		v = aW
		w = aX
		x = c
		y = at
		z = aY
		A = j
		B = k
		C = Y
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 22
		goto a
	}
	b5 = jS
	goto bG
bH:
	b6 = bf
	goto bI
bJ:
	if b6 != 0 {
		fK = b6
		fL = b5
		fM = aW
		fN = aX
		fO = aY
		fP = Y
		fQ = Z
		goto cb
	}
	aI = c + 12
	goto bK
bM:
	m.StepsLeft = b - 1
	jX = Fn3503(m, ai, k, c)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		t = dC
		u = ai
		v = dD
		w = b7
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 23
		goto a
	}
	ae = jX
	goto bN
bO:
	b8 = dD
	goto bP
bQ:
	if b8 != 0 {
		cb = b8
		cc = b7
		cd = aJ
		ce = aZ
		goto b6
	}
	fv = 0
	fw = base.B2i32(ae == fv)
	if fw == fv {
		goto dz
	}
dA:
	b9 = aj + 9
	aK = fw
	goto bR
dz:
	base.MemoryCopy(m, aj+9, ai, ae)
	goto dA
bS:
	m.StepsLeft = b - 1
	j2 = Fn7537(m, b9, ae, c)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		t = ae
		u = ai
		v = b9
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 24
		goto a
	}
	dE = j2
	goto bT
bU:
	switch dE - 1 {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
	}
o:
	ca = ae + ai
	goto bV
dC:
	if aK != 0 {
		goto o
	}
	base.MemoryCopy(m, ai, aj+9, ae)
	goto o
dB:
	if aK == 0 {
		goto dD
	}
dE:
	j5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j5 & -3145729
	goto c
dD:
	base.MemoryCopy(m, ai, aj+9, ae)
	goto dE
bW:
	m.StepsLeft = b - 1
	j7 = Fn3503(m, ai, ca, c)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		t = ae
		u = ai
		v = ca
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 25
		goto a
	}
	dF = j7
	goto bX
bY:
	bg = dF
	goto bZ
b0:
	fx = j9
	goto b1
b2:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(n == 26) != 0 {
		goto dF
	}
	fy = bg
dG:
	fz = fy
	goto b3
dF:
	m.StepsLeft = b - 1
	kc = Fn7537(m, ai, ae, c)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		t = ae
		u = ai
		v = bg
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 26
		goto a
	}
	fy = kc
	goto dG
b4:
	kf = *(*int32)(unsafe.Add(a, uint32(aI)))
	fA = base.B2i32(kf != 1)
	if fA == 0 {
		goto dH
	}
	fD = fA
dI:
	if aK == 0 {
		goto dJ
	}
dK:
	fE = fD
	fF = ae
dL:
	fG = fE
	fH = fF
	fI = ai - j
	goto b5
dH:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	fC = base.B2i32(fB&1 == 0)
	if fB&1 == 0 {
		fE = fC
		fF = aJ
		goto dL
	}
	fD = fC
	goto dI
dJ:
	base.MemoryCopy(m, aj, ai, ae)
	goto dK
b7:
	m.StepsLeft = b - 1
	kh = Fn6996(m, c, j, ai, k)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		t = ae
		u = ai
		v = cb
		w = cc
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = cd
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = ce
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 27
		goto a
	}
	cf = kh
	goto b8
b9:
	fJ = kj
	goto ca
cc:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	fS = fR & -3145729
	*(*int32)(unsafe.Add(a, uint32(f))) = fS
	fT = fR
	fU = fS
	goto cd
cf:
	dG = 1
	ci = base.B2i32(uint32(bh&532676608) < 12582912)
	goto cg
ch:
	if ci != 0 {
		aC = dG
		a0 = bh
		goto cp
	}
	fX = 127
	fY = int32(uint32(bh)>>22) & fX
	cj = base.B2i32(fY != fX)
	ck = fY
	goto ci
cj:
	fZ = kn
	goto ck
cl:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(n == 28) != 0 {
		goto dM
	}
	f0 = ck
dN:
	cl = f0
	goto cm
dM:
	m.StepsLeft = b - 1
	kp = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		t = cj
		u = ck
		v = ci
		w = cg
		x = c
		y = at
		z = ch
		A = j
		B = k
		C = ar
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 28
		goto a
	}
	f0 = kp
	goto dN
cn:
	f1 = 0
	if cl < f1 {
		dH = f1
		goto p
	}
	f2 = cl & 16777215
	ks = *(*int32)(unsafe.Add(a, _consts[31]))
	if ks <= f2 {
		dH = 0
		goto p
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f2<<4)+uint32(_consts[32])))
	dH = kt
p:
	ku = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	kv = *(*int32)(unsafe.Add(a, uint32(f)))
	f3 = ku
	f4 = kv
	goto co
cq:
	cm = ci
	goto cr
cs:
	if cm != 0 {
		bk = a0
		gr = cm
		gs = cg
		gt = at
		gu = ch
		goto cx
	}
	f5 = 0
	dI = f & 3
	dJ = base.B2i32(f == f5) | base.B2i32(dI != f5)
	if dJ != 0 {
		goto g
	}
	if a0&31 != 26 {
		goto g
	}
	if a0&118810 == 53274 {
		goto g
	}
	if a0&131072 != 0 {
		goto dO
	}
	f6 = 1610612736
dP:
	dK = f6
dQ:
	f7 = 66584576
	if dK&f7 != f7 {
		goto dR
	}
	kz = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(kz+16))))
	dL = kA
dS:
	dM = ar + aL
	cn = dM + aC
	f8 = base.B2i32(cn <= dL-16)
	if cn <= dL-16 {
		d0 = aC
		d1 = dM
		cC = f8
		d2 = dJ
		cD = cn
		cE = dI
		cF = j
		cG = k
		cH = r
		goto m
	}
	a5 = dM
	dN = f8
	co = dJ
	dO = cn
	bi = dI
	goto ct
g:
	ky = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dK = ky
	goto dQ
dO:
	f6 = 1879048193
	goto dP
dR:
	dL = int32(uint32(dK)>>17)&508 + 12
	goto dS
cu:
	cp = 0
	kC = m.G1
	if kC == 2 {
		goto dT
	}
	a1 = a5
	f9 = cp
	ga = cp
	gb = cp
dU:
	kL = m.G1
	if kL == 2 {
		goto dV
	}
	cr = cp
dW:
	kS = m.G1
	if kS == 0 {
		goto dX
	}
	dP = f9
	aD = ga
	gU = 0
dY:
	kV = m.G1
	if kV == 0 {
		goto dZ
	}
	dQ = gb
d0:
	kX = m.G1
	gf = 0
	if base.B2i32(kX == gf)|base.B2i32(cr == gf) != 0 {
		goto d1
	}
d2:
	kZ = m.G1
	if kZ == 0 {
		goto d3
	}
	ct = dQ
d4:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(cr == 1) != 0 {
		goto d5
	}
	dR = a1
d6:
	k3 = m.G1
	if k3 == 0 {
		goto d7
	}
	gh = dR
	gi = ct
d8:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(cr == 2) != 0 {
		goto d9
	}
ea:
	k6 = m.G1
	if k6 == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lg = m.G1
	if lg == 1 {
		t = aC
		u = a5
		v = dN
		w = co
		x = c
		y = dO
		z = bi
		A = j
		B = k
		C = ar
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 29
		goto a
	}
	bj = gj
	goto cv
dT:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 16
	kG = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(cq)))
	kI = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	a1 = kH
	f9 = kK
	ga = kI
	gb = kJ
	goto dU
h:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = dU
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = dS
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = dP
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 16
	gj = 0
	goto q
dV:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	cr = kR
	goto dW
dX:
	kT = m.G0
	gc = kT - 32
	m.G0 = gc
	kU = *(*int32)(unsafe.Add(a, _consts[27]))
	dP = kU
	aD = gc
	gU = base.I64_extend_i32_u(a1)
	goto dY
dZ:
	gd = base.I32_wrap_i64(gU)
	cs = aC + gd
	if uint32(gd) <= uint32(cs) {
		ct = cs
		goto d4
	}
	m.StepsLeft = b - 1
	kW = Fn4344(m)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		gh = a1
		gi = cs
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aD+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aC
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ge
	dQ = cs
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn4345(m, dP, 16889450, aD)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		dS = a1
		dT = dQ
		dU = 0
		goto h
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	m.StepsLeft = b - 1
	k1 = Fn4485(m, ct)
	a = m.M
	b = m.StepsLeft
	gg = 1
	k2 = m.G1
	if k2 == gg {
		dS = a1
		dT = ct
		dU = gg
		goto h
	}
	dR = k1
	goto d6
d7:
	m.G0 = aD + 32
	gj = dR
	goto q
d9:
	m.StepsLeft = b - 1
	Fn4346(m)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		dS = gh
		dT = gi
		dU = 2
		goto h
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if cv&8192 != 0 {
		goto ec
	}
	dV = g
ed:
	gk = f + 12
	if co != 0 {
		goto i
	}
	if cv&31 != 26 {
		goto i
	}
	if cv&127002 == 53274 {
		goto i
	}
	if cv&131072 != 0 {
		goto ee
	}
	gl = 1610612736
ef:
	dW = gl
eg:
	gm = *(*int32)(unsafe.Add(a, uint32(gk)))
	gn = 66584576
	if dW&gn != gn {
		goto eh
	}
	lk = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(lk+16))))
	gp = ll
ei:
	dX = gp - 16
	if dX == 0 {
		goto r
	}
	if dX == 0 {
		goto r
	}
	base.MemoryCopy(m, bj, dV, dX)
r:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = gm
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bj
	if f == 0 {
		goto s
	}
	if bi != 0 {
		goto s
	}
	lm = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lm&-405505 | 8192
s:
	gq = f + 20
	*(*int32)(unsafe.Add(a, uint32(gq))) = a5
	d0 = gq
	d1 = a5
	cC = dV
	d2 = gm
	cD = bj
	cE = bi
	cF = j
	cG = gk
	cH = r
	goto m
ec:
	li = *(*int32)(unsafe.Add(a, uint32(g)))
	dV = li
	goto ed
i:
	lj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dW = lj
	goto eg
ee:
	gl = 1879048193
	goto ef
eh:
	gp = int32(uint32(dW)>>17)&508 + 12
	goto ei
cy:
	gv = f + 20
	lo = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = f + 16
	lp = *(*int32)(unsafe.Add(a, uint32(gw)))
	bl = gw
	a6 = ar + aL
	bm = gv
	cw = 1
	bn = lp
	bo = lo
	a7 = base.B2i32(uint32(bk&532676608) < 12582912)
	goto cz
cA:
	cx = bk
	gz = a7
	goto cC
cD:
	gA = lq
	goto cE
cF:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(n == 30) != 0 {
		goto ej
	}
	gB = cx
ek:
	cy = gB
	goto cG
ej:
	m.StepsLeft = b - 1
	lt = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		t = aC
		u = cx
		v = bl
		w = a6
		x = c
		y = bm
		z = cw
		A = bn
		B = bo
		C = ar
		D = ak
		E = a7
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 30
		goto a
	}
	gB = lt
	goto ek
cH:
	gC = 0
	if cy < gC {
		dY = gC
		goto t
	}
	gD = cy & 16777215
	lw = *(*int32)(unsafe.Add(a, _consts[31]))
	if lw <= gD {
		dY = 0
		goto t
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gD<<4)+uint32(_consts[32])))
	dY = lx
t:
	gE = dY + 12
	ly = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = gE
	gG = ly
	goto cI
cJ:
	cA = aC + a6
	cB = cz + bo
	goto cK
cL:
	m.StepsLeft = b - 1
	lB = Fn4501(m, bn, cA, cB)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		t = cA
		u = cB
		v = bl
		w = a6
		x = c
		y = bm
		z = cz
		A = bn
		B = bo
		C = ar
		D = ak
		E = a7
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 31
		goto a
	}
	dZ = lB
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(bm))) = a6
	*(*int32)(unsafe.Add(a, uint32(bl))) = dZ
	goto cO
cP:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if lF&32 != 0 {
		goto el
	}
	d3 = g
em:
	d4 = d3 + aB
	d5 = aL - aB
	if d5 != 0 {
		goto en
	}
eo:
	if ar != 0 {
		goto ep
	}
eq:
	gI = 12
	gJ = ar + aL
	*(*int32)(unsafe.Add(a, uint32(f+gI))) = gJ
	cI = *(*int32)(unsafe.Add(a, uint32(c+gI)))
	gK = gJ + d3
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(gK))) = uint8(lH)
	if cI < 2 {
		goto u
	}
	if cI == 0 {
		goto u
	}
	base.MemoryFill(m, gK, int32(0), cI)
u:
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if gL&3145728 != 0 {
		goto c
	}
	gM = 127
	gN = int32(uint32(gL)>>22) & gM
	cJ = base.B2i32(gN != gM)
	cK = gN
	d6 = d5
	d7 = cI
	goto cQ
el:
	lG = *(*int32)(unsafe.Add(a, uint32(g)))
	d3 = lG
	goto em
en:
	base.MemoryCopy(m, d4+ar, d4, d5)
	goto eo
ep:
	base.MemoryCopy(m, d4, aj, ar)
	goto eq
cR:
	gO = lI
	goto cS
cT:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(n == 32) != 0 {
		goto er
	}
	gP = cK
es:
	cL = gP
	goto cU
er:
	m.StepsLeft = b - 1
	lK = Fn3462(m, f)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		t = cJ
		u = cK
		v = cC
		w = d6
		x = d7
		y = cD
		z = cE
		A = cF
		B = cG
		C = ar
		D = ak
		E = cH
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 32
		goto a
	}
	gP = lK
	goto es
cV:
	gQ = 0
	if cL < gQ {
		d8 = gQ
		goto v
	}
	gR = cL & 16777215
	lN = *(*int32)(unsafe.Add(a, _consts[31]))
	if lN <= gR {
		d8 = 0
		goto v
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gR<<4)+uint32(_consts[32])))
	d8 = lO
v:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if lP&32 != 0 {
		goto et
	}
	gS = g
eu:
	lR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cM = lR
	d9 = d8
	ea = gS
	goto cW
et:
	lQ = *(*int32)(unsafe.Add(a, uint32(g)))
	gS = lQ
	goto eu
cX:
	m.StepsLeft = b - 1
	lT = Fn7430(m, ea, cM, d9)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		t = cM
		u = d9
		v = cC
		w = d6
		x = d7
		y = cD
		z = cE
		A = cF
		B = cG
		C = ar
		D = ak
		E = cH
		F = ea
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 33
		goto a
	}
	gT = lT
	goto cY
cZ:
	lW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lW&-3145729 | gT
	goto c
c0:
	m.G0 = aj + 16
	m.StepsLeft = b
	return f
}
func Fn7622(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, ih, ii, ij, ik, il, V, im, in, io, ip, iq, ir, is, it, iu int32
	var iv, t, fL, fM, cY, fN, bc, fO, fP, bE, B, iw, ix, iy, iz, iA int32
	var iB, iC, C, iD, iE, fQ, cZ, c0, fR, iF, iG, iH, fS, x, K, z int32
	var A, c1, iI, fT, fU, iJ, iK, iL, iM, iN, fV, iO, iP, bF, fW, iQ int32
	var c2, iR, iS, iT, iU, iV, iW, iX, iY, fX, iZ, i0, c3, i1, fY, i2 int32
	var i3, c4, i4, i5, i6, i7, i8, i9, fZ, ja, jb, jc, f0, jd, D, je int32
	var jf, bd, jg, jh, f1, ji, H, jj, jk, jl, aL, jm, bG, jn, be, jo int32
	var f2, f3, jp, jq, a0, jr, js, f4, bH, bI, jt, f5, f6, bJ, bK, ju int32
	var f7, jv, jw, jx, f8, bL, jy, f9, ga, jz, jA, c5, jB, jC, jD, gb int32
	var bM, bN, bO, jE, jF, jG, c6, jH, jI, gc, gd, ge, aq, ar, jJ, bP int32
	var jK, bQ, jL, jM, jN, c7, jO, aM, jP, gf, jQ, gg, jR, gh, gi, c8 int32
	var bR, c9, jS, gj, gk, gl, W, gm, gn, r, c, d, s, v, u, e int32
	var gp, jT, gq, O, bf, E, jU, jV, bg, jW, aN, jX, I, gr, P, as int32
	var gs, jY, bh, gt, gu, bi, jZ, bj, gv, gw, bk, j0, gx, bl, gy, gz int32
	var bm, j1, gA, Q, R, at, j2, bS, da, j3, gB, gC, gD, gE, db, dc int32
	var bT, a1, a2, bU, gF, j4, gG, gH, X, j5, gI, gJ, Y, bV, bn, j6 int32
	var bW, j7, j8, j9, ka, kb, gK, kc, kd, gL, gM, ke, kf, kg, kh, ki int32
	var kj, kk, gN, kl, km, gO, a3, dd, gP, kn, ko, gQ, de, kp, df, kq int32
	var gR, kr, ks, gS, gT, kt, ku, kv, kw, kx, ky, kz, gU, kA, kB, kC int32
	var gV, kD, aO, kE, gW, dg, kF, kG, kH, gX, gY, gZ, g0, kI, F, y int32
	var g1, kJ, bX, kK, kL, au, w, kM, kN, g2, kO, kP, dh, kQ, di, kR int32
	var dj, kS, dk, kT, dl, kU, dm, kV, dn, kW, g3, kX, g4, av, S, kY int32
	var bY, kZ, g5, k0, k1, do, k2, g6, dp, k3, bZ, k4, g7, b0, aP, k5 int32
	var g8, g9, dq, bo, a4, k6, ha, k7, k8, k9, la, lb, lc, hb, ld, le int32
	var bp, bq, lf, lg, lh, li, lj, lk, ll, dr, lm, hc, ln, hd, he, lo int32
	var lp, ds, lq, b1, lr, ls, dt, lt, lu, hf, lv, hg, lw, hh, hi, hj int32
	var lx, ly, lz, lA, lB, lC, hk, lD, lE, lF, du, lG, hl, lH, hm, J int32
	var lI, hn, lJ, ho, dv, b2, lK, hp, G, hq, hr, hs, lL, b3, ht, hu int32
	var br, b4, aw, lM, lN, hv, hw, hx, hy, dw, a5, bs, lO, dx, dy, dz int32
	var hz, dA, dB, hA, lP, T, b5, lQ, lR, lS, lT, b6, aQ, lU, lV, lW int32
	var ao, lX, b7, lY, lZ, b8, l1, l2, l3, hB, dC, hC, l4, l5, dD, dE int32
	var dF, l6, l7, b9, l8, l9, ma, hD, dG, dH, dI, mb, mc, ca, md, me int32
	var mf, hE, dJ, dK, dL, mg, mh, cb, mi, mj, mk, hF, dM, dN, dO, ml int32
	var mm, cc, mn, mo, mp, bt, cd, a6, bu, mq, ce, hG, hH, hI, hJ, dP int32
	var dQ, dR, mr, ms, cf, mt, mu, mv, hK, dS, dT, dU, dV, mw, mx, cg int32
	var my, mz, mA, hL, dW, dX, dY, dZ, mB, mC, ch, mD, mE, mF, hM, d0 int32
	var d1, d2, d3, d4, mG, mH, ci, mI, mJ, mK, hN, d5, d6, d7, d8, d9 int32
	var mL, mM, cj, mN, mO, mP, hO, ea, eb, ec, ed, ee, mQ, mR, ck, mS int32
	var mT, mU, cl, bv, cm, cn, co, cp, mV, hP, mW, mX, hQ, mY, bw, ef int32
	var cq, cr, cs, ct, cu, cv, cw, bx, cx, mZ, m0, m1, eg, m2, eh, hR int32
	var ei, aR, ax, L, ay, aS, aT, az, aU, m3, hS, aA, cy, m4, ej, a7 int32
	var by, m5, ek, el, em, hT, en, bz, hU, m6, eo, hV, bA, cz, m7, hW int32
	var m8, m9, ep, na, nb, eq, er, nc, nd, cA, ne, nf, ng, hX, es, et int32
	var nh, ni, cB, nj, nk, nl, hY, eu, ev, nm, nn, cC, no, np, nq, hZ int32
	var cD, Z, aV, aW, N, aX, cE, ap, aB, aY, nr, ew, a8, bB, ns, ex int32
	var ey, ez, h0, eA, a9, nt, nu, cF, cG, ba, nv, nw, nx, aC, ny, bC int32
	var nz, cH, nA, nB, nC, h1, h2, h3, nD, nE, h4, h5, h6, aZ, aD, aE int32
	var aa, aF, aG, aH, aI, aJ, aK, ab, nF, h7, h8, h9, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, nG, nH, cI, nI, nJ, nK, ia, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, nL, nM, cJ, nN, nO, nP, ib, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, nQ, nR, cK, nS, nT, nU, ic, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, nV, nW, cL, nX, nY, nZ, id int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, n0, n1, cM, n2, n3, n4 int32
	var ie, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, n5, n6, cN, n7, n8 int32
	var n9, fz, cO, cP, cQ, bD, bb, cR, cS, cT, cU, cV, oa, ob, oc, cW int32
	var od, oe, of, ig, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, og, oh int32
	var cX, oi, oj, ok, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, ol int32
	var om, fK, on, oo, op, f, g, h, i, j, k, l, n, o, p, q int32
	var oq, or, os, ot, ou, ov, an, ow, ox, oy int32
	var oz, oA, oB int64
	U = 0
	ih = m.G1
	if ih == 2 {
		goto z
	}
	t = l0
	fL = U
	fM = U
	cY = U
	fN = U
	bc = U
	fO = U
	fP = U
	bE = U
	B = U
A:
	iw = m.G1
	if iw == 2 {
		goto B
	}
	C = U
C:
	iD = m.G1
	if iD == 0 {
		goto D
	}
	x = fL
	K = fM
	z = fN
	A = fO
	c1 = fP
E:
	iI = m.G1
	fT = 0
	if base.B2i32(iI == fT)|base.B2i32(C == fT) != 0 {
		goto F
	}
	D = c1
G:
	je = m.G1
	if je == 0 {
		goto H
	}
	bd = cY
I:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(C == 1) != 0 {
		goto J
	}
	H = bE
K:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(C == 2) != 0 {
		goto L
	}
	aL = bd
M:
	jm = m.G1
	if jm != 0 {
		goto N
	}
	bG = base.B2i32(aL == -1)
O:
	jn = m.G1
	if jn == 0 {
		goto P
	}
	be = bG
Q:
	jo = m.G1
	if jo == 0 {
		goto R
	}
	bH = aL
	bI = be
S:
	jt = m.G1
	if jt == 0 {
		goto T
	}
	bJ = bH
	bK = bI
U:
	ju = m.G1
	if bK != 0 {
		goto V
	}
	f7 = 1
W:
	if f7 != 0 {
		goto X
	}
	bL = bJ
Y:
	jy = m.G1
	if jy == 0 {
		goto Z
	}
	bM = K
	bN = bL
	bO = bK
aa:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(C == 4) != 0 {
		goto ab
	}
	c6 = bN
ac:
	jH = m.G1
	if jH == 0 {
		goto ad
	}
	gd = bM
ae:
	ge = gd
	aq = c6
	ar = bO
af:
	jJ = m.G1
	if jJ != 0 {
		goto ag
	}
	bP = base.B2i32(aq != 1048576)
ah:
	jK = m.G1
	if jK == 0 {
		goto ai
	}
	bQ = bP
aj:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(C == 5) != 0 {
		goto ak
	}
	c7 = bQ
al:
	jO = m.G1
	if jO != 0 {
		goto am
	}
	aM = base.B2i32(c7 == 0)
an:
	jP = m.G1
	if jP == 0 {
		goto ao
	}
	c8 = t
	bR = x
	c9 = aq
ap:
	jS = m.G1
	if jS == 0 {
		goto aq
	}
	gk = ar
	gl = A
ar:
	W = c8
	gm = bR
	gn = aM
	r = C
	c = c9
	d = z
	s = gk
	v = gl
	u = D
	e = H
	gp = B
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = m.G1
	if jT == 0 {
		goto at
	}
	O = gm
	bf = gn
	E = gp
au:
	jU = m.G1
	if jU == 0 {
		goto av
	}
	bg = bf
aw:
	jW = m.G1
	if jW == 0 {
		goto ax
	}
	Y = W
	bV = O
	bn = bg
ay:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(r == 6) != 0 {
		goto az
	}
	aO = Y
aA:
	kE = m.G1
	if kE == 0 {
		goto aB
	}
	dg = bV
aC:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(r == 7) != 0 {
		goto aD
	}
	gX = aO
aE:
	gY = gX
	gZ = dg
	g0 = bn
aF:
	kI = m.G1
	if kI == 0 {
		goto aG
	}
	F = gY
	y = gZ
	g1 = g0
aH:
	kJ = m.G1
	if kJ != 0 {
		goto aI
	}
	bX = base.B2i32(uint32(c) <= uint32(y))
aJ:
	kK = m.G1
	if kK == 0 {
		goto aK
	}
	au = bX
	w = E
aL:
	kM = m.G1
	if kM == 0 {
		goto aM
	}
aN:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(r == 8) != 0 {
		goto aO
	}
	dh = y
aP:
	kQ = m.G1
	if kQ == 0 {
		aZ = dh
		aD = au
		aE = r
		aa = c
		aF = d
		aG = s
		aH = v
		aI = u
		aJ = e
		aK = w
		ab = F + 2
		goto e
	}
	di = dh
aQ:
	kR = m.G1
	if kR == 0 {
		goto aR
	}
	dj = di
aS:
	kS = m.G1
	if kS == 0 {
		goto aT
	}
	dk = dj
aU:
	kT = m.G1
	if kT == 0 {
		goto aV
	}
	dl = dk
aW:
	kU = m.G1
	if kU == 0 {
		goto aX
	}
	dm = dl
aY:
	kV = m.G1
	if kV == 0 {
		goto aZ
	}
	dn = dm
a0:
	kW = m.G1
	if kW == 0 {
		goto a1
	}
	g3 = dn
a2:
	kX = m.G1
	if kX != 0 {
		goto a3
	}
	g4 = 27
a4:
	av = g3
	S = g4
c:
	kY = m.G1
	if kY == 0 {
		goto a5
	}
	bY = av
a6:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(r == 9) != 0 {
		goto a7
	}
	do = bY
a8:
	k2 = m.G1
	if k2 == 0 {
		aZ = do
		aD = S
		aE = r
		aa = c
		aF = d
		aG = s
		aH = v
		aI = u
		aJ = e
		aK = w
		ab = F + 2
		goto e
	}
	g6 = do
	dp = S
a9:
	k3 = m.G1
	if k3 != 0 {
		goto ba
	}
	bZ = v & 1
bb:
	k4 = m.G1
	if k4 == 0 {
		goto bc
	}
	b0 = bZ
	aP = dp
bd:
	k5 = m.G1
	if k5 == 0 {
		goto be
	}
	bo = b0
	a4 = v
bf:
	k6 = m.G1
	if a4 != 0 {
		goto bg
	}
	ha = 1
bh:
	if ha != 0 {
		goto bi
	}
	J = u
bj:
	lI = m.G1
	if lI == 0 {
		goto bk
	}
	dv = F
	b2 = bo
bl:
	lK = m.G1
	if b2 != 0 {
		goto bm
	}
	hp = 1
bn:
	if hp != 0 {
		goto bo
	}
	hJ = dv
	dP = b2
	dQ = aP
	dR = a4
bp:
	mr = m.G1
	if mr == 0 {
		goto bq
	}
	cf = hJ
br:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(r == 17) != 0 {
		goto bs
	}
bt:
	mv = m.G1
	if mv == 0 {
		goto bu
	}
	hK = cf
	dS = dP
	dT = dQ
	dU = dR
	dV = J
bv:
	mw = m.G1
	if mw == 0 {
		goto bw
	}
	cg = hK
bx:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(r == 18) != 0 {
		goto by
	}
bz:
	mA = m.G1
	if mA == 0 {
		goto bA
	}
	hL = cg
	dW = dS
	dX = dT
	dY = dU
	dZ = dV
bB:
	mB = m.G1
	if mB == 0 {
		goto bC
	}
	ch = hL
bD:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(r == 19) != 0 {
		goto bE
	}
bF:
	mF = m.G1
	if mF == 0 {
		goto bG
	}
	hM = ch
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = dZ
	d4 = w
bH:
	mG = m.G1
	if mG == 0 {
		goto bI
	}
	ci = hM
bJ:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(r == 20) != 0 {
		goto bK
	}
bL:
	mK = m.G1
	if mK == 0 {
		goto bM
	}
	hN = ci
	d5 = d0
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = d4
bN:
	mL = m.G1
	if mL == 0 {
		goto bO
	}
	cj = hN
bP:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(r == 21) != 0 {
		goto bQ
	}
bR:
	mP = m.G1
	if mP == 0 {
		goto bS
	}
	hO = cj
	ea = d5
	eb = d6
	ec = d7
	ed = d8
	ee = d9
bT:
	mQ = m.G1
	if mQ == 0 {
		goto bU
	}
	ck = hO
bV:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(r == 22) != 0 {
		goto bW
	}
bX:
	mU = m.G1
	if mU == 0 {
		goto bY
	}
	cl = ck
	bv = ea
	cm = eb
	cn = ec
	co = ed
	cp = ee
bZ:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(r == 23) != 0 {
		goto b0
	}
	hQ = cl
b1:
	mY = m.G1
	if mY == 0 {
		aZ = bv
		aD = cm
		aE = r
		aa = c
		aF = d
		aG = s
		aH = cn
		aI = co
		aJ = e
		aK = cp
		ab = bv
		goto e
	}
	bw = hQ
	ef = bv
	cq = cm
	cr = r
	cs = c
	ct = d
	cu = s
	cv = cn
	cw = co
	bx = e
	cx = cp
b2:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(cr == 24) != 0 {
		goto b3
	}
	eg = ef
b4:
	m2 = m.G1
	if m2 == 0 {
		aZ = eg
		aD = cq
		aE = cr
		aa = cs
		aF = ct
		aG = cu
		aH = cv
		aI = cw
		aJ = bx
		aK = cx
		ab = bw + 2
		goto e
	}
	eh = bw
	hR = eg
	ei = cq
	aR = cr
	ax = cs
	L = ct
	ay = cu
	aS = cv
	aT = cw
	az = bx
	aU = cx
b5:
	m3 = m.G1
	if m3 == 0 {
		goto b6
	}
	aA = eh
	cy = hR
b7:
	m4 = m.G1
	if m4 == 0 {
		goto b8
	}
	bA = cy
	cz = ei
b9:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(aR == 25) != 0 {
		goto ca
	}
	ep = cz
cb:
	na = m.G1
	if na == 0 {
		goto cc
	}
	eq = bA
	er = ep
cd:
	nc = m.G1
	if nc == 0 {
		goto ce
	}
	cA = aA
cf:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(aR == 26) != 0 {
		goto cg
	}
ch:
	ng = m.G1
	if ng == 0 {
		goto ci
	}
	hX = cA
	es = eq
	et = er
cj:
	nh = m.G1
	if nh == 0 {
		goto ck
	}
	cB = hX
cl:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aR == 27) != 0 {
		goto cm
	}
cn:
	nl = m.G1
	if nl == 0 {
		goto co
	}
	hY = cB
	eu = es
	ev = et
cp:
	nm = m.G1
	if nm == 0 {
		goto cq
	}
	cC = hY
cr:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(aR == 28) != 0 {
		goto cs
	}
ct:
	nq = m.G1
	if nq == 0 {
		goto cu
	}
	hZ = cC
	cD = eu
	Z = ev
	aV = aR
	aW = ax
	N = L
	aX = ay
	cE = aS
	ap = aT
	aB = az
	aY = aU
cv:
	nr = m.G1
	if nr == 0 {
		goto cw
	}
	cF = hZ
	cG = cD
	ba = cE
cx:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(aV == 29) != 0 {
		goto cy
	}
	aC = cF
cz:
	ny = m.G1
	if ny != 0 {
		goto cA
	}
	bC = base.B2i32(aC == 0)
cB:
	nz = m.G1
	if nz == 0 {
		goto cC
	}
	cH = bC
cD:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(aV == 30) != 0 {
		goto cE
	}
	h1 = aC
cF:
	h2 = h1
	h3 = cH
cG:
	nD = m.G1
	if nD != 0 {
		goto cH
	}
	nE = *(*int32)(unsafe.Add(a, uint32(N)+28))
	h4 = 1
	h5 = 0
	h6 = Z + nE
cI:
	aZ = h3
	aD = Z
	aE = aV
	aa = aW
	aF = N
	aG = h4
	aH = h5
	aI = ap
	aJ = aB
	aK = aY
	ab = h6
e:
	nF = m.G1
	if nF == 0 {
		goto cJ
	}
	h8 = aZ
cK:
	h9 = ab
	eB = h8
	eC = aD
	eD = aE
	eE = aa
	eF = aF
	eG = aG
	eH = aH
	eI = aI
	eJ = aJ
	eK = aK
cL:
	nG = m.G1
	if nG == 0 {
		goto cM
	}
	cI = h9
cN:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(eD == 31) != 0 {
		goto cO
	}
cP:
	nK = m.G1
	if nK == 0 {
		goto cQ
	}
	ia = cI
	eL = eB
	eM = eC
	eN = eD
	eO = eE
	eP = eF
	eQ = eG
	eR = eH
	eS = eI
	eT = eJ
	eU = eK
cR:
	nL = m.G1
	if nL == 0 {
		goto cS
	}
	cJ = ia
cT:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(eN == 32) != 0 {
		goto cU
	}
cV:
	nP = m.G1
	if nP == 0 {
		goto cW
	}
	ib = cJ
	eV = eL
	eW = eM
	eX = eN
	eY = eO
	eZ = eP
	e0 = eQ
	e1 = eR
	e2 = eS
	e3 = eT
	e4 = eU
cX:
	nQ = m.G1
	if nQ == 0 {
		goto cY
	}
	cK = ib
cZ:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(eX == 33) != 0 {
		goto c0
	}
c1:
	nU = m.G1
	if nU == 0 {
		goto c2
	}
	ic = cK
	e5 = eV
	e6 = eW
	e7 = eX
	e8 = eY
	e9 = eZ
	fa = e0
	fb = e1
	fc = e2
	fd = e3
	fe = e4
c3:
	nV = m.G1
	if nV == 0 {
		goto c4
	}
	cL = ic
c5:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(e7 == 34) != 0 {
		goto c6
	}
c7:
	nZ = m.G1
	if nZ == 0 {
		goto c8
	}
	id = cL
	ff = e5
	fg = e6
	fh = e7
	fi = e8
	fj = e9
	fk = fa
	fl = fb
	fm = fc
	fn = fd
	fo = fe
c9:
	n0 = m.G1
	if n0 == 0 {
		goto da
	}
	cM = id
db:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(fh == 35) != 0 {
		goto dc
	}
dd:
	n4 = m.G1
	if n4 == 0 {
		goto de
	}
	ie = cM
	fp = ff
	fq = fg
	fr = fh
	fs = fi
	ft = fj
	fu = fk
	fv = fl
	fw = fm
	fx = fn
	fy = fo
df:
	n5 = m.G1
	if n5 == 0 {
		goto dg
	}
	cN = ie
dh:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(fr == 36) != 0 {
		goto di
	}
dj:
	n9 = m.G1
	if n9 == 0 {
		goto dk
	}
	fz = cN
	cO = fp
	cP = fq
	cQ = fr
	bD = fs
	bb = ft
	cR = fu
	cS = fv
	cT = fw
	cU = fx
	cV = fy
i:
	oa = m.G1
	if oa == 0 {
		goto dl
	}
	cW = fz
dm:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(cQ == 37) != 0 {
		goto dn
	}
do:
	of = m.G1
	if of == 0 {
		goto dp
	}
	ig = cW
	fA = cO
	fB = cP
	fC = cQ
	fD = bD
	fE = bb
	fF = cR
	fG = cS
	fH = cT
	fI = cU
	fJ = cV
dq:
	og = m.G1
	if og == 0 {
		goto dr
	}
	cX = ig
ds:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(fC == 38) != 0 {
		goto dt
	}
du:
	ok = m.G1
	if ok == 0 {
		goto dv
	}
	ac = cX
	ad = fA
	ae = fB
	af = fC
	ag = fD
	ah = fE
	ai = fF
	aj = fG
	ak = fH
	al = fI
	am = fJ
b:
	ol = m.G1
	if ol == 0 {
		goto dw
	}
	fK = ac
dx:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(af == 39) != 0 {
		goto dy
	}
dz:
	op = m.G1
	if op == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 40
	il = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(V)))
	in = *(*int32)(unsafe.Add(a, uint32(V)+8))
	io = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(V)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ir = *(*int32)(unsafe.Add(a, uint32(V)+24))
	is = *(*int32)(unsafe.Add(a, uint32(V)+28))
	it = *(*int32)(unsafe.Add(a, uint32(V)+32))
	iu = *(*int32)(unsafe.Add(a, uint32(V)+36))
	iv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	t = im
	fL = iv
	fM = in
	cY = io
	fN = ip
	bc = iq
	fO = ir
	fP = is
	bE = it
	B = iu
	goto A
a:
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(or))) = q
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 4
	ov = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+36)) = p
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 40
	m.StepsLeft = b
	return 0
B:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	C = iC
	goto C
D:
	iE = m.G0
	fQ = 32
	cZ = iE - fQ
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = t
	c0 = t + 16
	fR = t + 12
	iF = *(*int32)(unsafe.Add(a, uint32(fR)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if iG&fQ != 0 {
		goto dB
	}
	fS = c0
dC:
	x = fS
	K = c0
	z = cZ
	A = iF
	c1 = fR
	goto E
dB:
	iH = *(*int32)(unsafe.Add(a, uint32(c0)))
	fS = iH
	goto dC
F:
	fU = 0
	iJ = m.G1
	if iJ == 2 {
		goto dD
	}
	bF = t
	fW = fU
dE:
	iQ = m.G1
	if iQ != 0 {
		goto dF
	}
	c2 = 0
dG:
	iR = m.G1
	iS = m.G1
	if iS == 2 {
		goto dH
	}
	fX = fU
dI:
	if base.B2i32(iR == 0)|base.B2i32(fX == 0) != 0 {
		goto dJ
	}
	c3 = bF
dK:
	i1 = m.G1
	if i1 == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jd = m.G1
	if jd == 1 {
		f = t
		g = x
		h = K
		i = cY
		j = z
		k = bc
		l = A
		n = c1
		o = bE
		p = B
		q = 0
		goto a
	}
	D = f0
	goto G
dM:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bF
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = c2
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 8
	f0 = 0
	goto j
dD:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 8
	iN = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(fV)))
	iP = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	bF = iO
	fW = iP
	goto dE
dF:
	c2 = fW
	goto dG
dH:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	fX = iY
	goto dI
dJ:
	m.StepsLeft = b - 1
	iZ = Fn3462(m, bF)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		goto dM
	}
	c3 = iZ
	goto dK
dL:
	if c3 < 0 {
		c4 = c2
		goto k
	}
	fY = c3 & 16777215
	i2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if i2 <= fY {
		c4 = 0
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(fY<<4)+uint32(_consts[32])))
	c4 = i3
k:
	f0 = c4
	goto j
H:
	jf = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = jf
	goto I
J:
	m.StepsLeft = b - 1
	jh = Fn7417(m, bd, x, 0, D)
	a = m.M
	b = m.StepsLeft
	f1 = 1
	ji = m.G1
	if ji == f1 {
		f = t
		g = x
		h = K
		i = bd
		j = z
		k = bc
		l = A
		n = D
		o = bE
		p = B
		q = f1
		goto a
	}
	H = jh
	goto K
L:
	m.StepsLeft = b - 1
	jk = Fn3462(m, t)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		f = t
		g = x
		h = K
		i = bd
		j = z
		k = bc
		l = A
		n = D
		o = H
		p = B
		q = 2
		goto a
	}
	aL = jk
	goto M
N:
	bG = bc
	goto O
P:
	if bG != 0 {
		ig = t
		fA = x
		fB = K
		fC = C
		fD = aL
		fE = z
		fF = bG
		fG = A
		fH = D
		fI = H
		fJ = B
		goto dq
	}
	be = base.B2i32(uint32(aL) < 3)
	goto Q
R:
	if be == 0 {
		goto dN
	}
dO:
	f4 = *(*int32)(unsafe.Add(a, uint32(t)))
	bH = f4 & 3145728
	bI = f4
	goto S
dN:
	f2 = 0
	if aL < f2 {
		a0 = f2
		goto l
	}
	f3 = aL & 16777215
	jp = *(*int32)(unsafe.Add(a, _consts[31]))
	if jp <= f3 {
		a0 = 0
		goto l
	}
	jq = *(*int32)(unsafe.Add(a, uint32(f3<<4)+uint32(_consts[32])))
	a0 = jq
l:
	jr = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	if jr != 1 {
		fz = t
		cO = x
		cP = K
		cQ = C
		bD = a0
		bb = z
		cR = be
		cS = A
		cT = D
		cU = H
		cV = B
		goto i
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(a0+71))))
	if js&1 != 0 {
		fz = t
		cO = x
		cP = K
		cQ = C
		bD = a0
		bb = z
		cR = be
		cS = A
		cT = D
		cU = H
		cV = B
		goto i
	}
	goto dO
T:
	if bH != 0 {
		ge = K
		aq = bH
		ar = bI
		goto af
	}
	f5 = 127
	f6 = int32(uint32(bI)>>22) & f5
	bJ = f6
	bK = base.B2i32(f6 != f5)
	goto U
V:
	f7 = ju
	goto W
X:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(C == 3) != 0 {
		goto dP
	}
	f8 = bJ
dQ:
	bL = f8
	goto Y
dP:
	m.StepsLeft = b - 1
	jw = Fn3462(m, t)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		f = t
		g = x
		h = K
		i = bJ
		j = z
		k = bK
		l = A
		n = D
		o = H
		p = B
		q = 3
		goto a
	}
	f8 = jw
	goto dQ
Z:
	f9 = 0
	if bL < f9 {
		c5 = f9
		goto m
	}
	ga = bL & 16777215
	jz = *(*int32)(unsafe.Add(a, _consts[31]))
	if jz <= ga {
		c5 = 0
		goto m
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ga<<4)+uint32(_consts[32])))
	c5 = jA
m:
	jB = *(*int32)(unsafe.Add(a, uint32(t+12)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if jC&32 != 0 {
		goto dR
	}
	gb = K
dS:
	bM = gb
	bN = c5
	bO = jB
	goto aa
dR:
	jD = *(*int32)(unsafe.Add(a, uint32(K)))
	gb = jD
	goto dS
ab:
	m.StepsLeft = b - 1
	jF = Fn7430(m, bM, bO, bN)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		f = t
		g = x
		h = bM
		i = bN
		j = z
		k = bO
		l = A
		n = D
		o = H
		p = B
		q = 4
		goto a
	}
	c6 = jF
	goto ac
ad:
	jI = *(*int32)(unsafe.Add(a, uint32(t)))
	gc = c6 | jI&-3145729
	*(*int32)(unsafe.Add(a, uint32(t))) = gc
	gd = gc
	goto ae
ag:
	bP = ge
	goto ah
ai:
	if bP != 0 {
		ie = t
		fp = x
		fq = bP
		fr = C
		fs = aq
		ft = z
		fu = ar
		fv = A
		fw = D
		fx = H
		fy = B
		goto df
	}
	bQ = z + 12
	goto aj
ak:
	m.StepsLeft = b - 1
	jM = Fn7504(m, t, bQ)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		f = t
		g = x
		h = bQ
		i = aq
		j = z
		k = ar
		l = A
		n = D
		o = H
		p = B
		q = 5
		goto a
	}
	c7 = jM
	goto al
am:
	aM = c7
	goto an
ao:
	if aM != 0 {
		id = t
		ff = x
		fg = aM
		fh = C
		fi = aq
		fj = z
		fk = ar
		fl = A
		fm = D
		fn = H
		fo = B
		goto c9
	}
	gf = *(*int32)(unsafe.Add(a, uint32(t+12)))
	jQ = base.B2i32(gf < 2)
	if gf < 2 {
		ac = jQ
		ad = x
		ae = aM
		af = C
		ag = aq
		ah = z
		ai = ar
		aj = A
		ak = D
		al = H
		am = B
		goto b
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	jR = base.B2i32(gg != 34)
	if gg != 34 {
		ac = jR
		ad = x
		ae = aM
		af = C
		ag = aq
		ah = z
		ai = ar
		aj = A
		ak = D
		al = H
		am = B
		goto b
	}
	gh = x + 1
	gi = x + A
	c8 = gh
	bR = base.B2i32(uint32(gi) <= uint32(gh))
	c9 = gi
	goto ap
aq:
	if bR != 0 {
		h9 = c8
		eB = bR
		eC = aM
		eD = C
		eE = c9
		eF = z
		eG = ar
		eH = A
		eI = D
		eJ = H
		eK = B
		goto cL
	}
	gj = 0
	gk = gj
	gl = gj
	goto ar
at:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	O = W + 1
	bf = gq
	E = base.B2i32(gq == 92)
	goto au
av:
	if E != 0 {
		F = W
		y = O
		g1 = bf
		goto aH
	}
	jV = base.B2i32(bf != 34)
	if bf != 34 {
		cl = W
		bv = O
		cm = jV
		cn = v
		co = u
		cp = E
		goto bZ
	}
	bg = base.B2i32(O == c)
	goto aw
ax:
	if bg != 0 {
		gY = W
		gZ = O
		g0 = bg
		goto aF
	}
	if c-O < 5 {
		ac = W
		ad = O
		ae = bg
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	aN = W + 5
	jX = *(*int32)(unsafe.Add(a, uint32(W+1)))
	if jX == 1886741550 {
		goto dT
	}
	I = O
dU:
	if c-I < 18 {
		ac = I
		ad = O
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	oz = *(*int64)(unsafe.Add(a, uint32(I)))
	oA = *(*int64)(unsafe.Add(a, uint32(I+8)))
	oB = int64(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if oz^7304668598414304814|(oA^2911417083053957998)|(oB^34) != 0 {
		ac = I
		ad = O
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	gr = s & 1
	if gr != 0 {
		hO = I
		ea = gr
		eb = aN
		ec = v
		ed = u
		ee = E
		goto bT
	}
	P = I + 17
	as = c - P
	gs = 0
	if P&3 == gs {
		goto n
	}
	if as == 0 {
		goto n
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if jY == 34 {
		goto dV
	}
	bh = as - 1
	gt = 0
	gu = base.B2i32(bh != gt)
	bi = I + 18
	if bi&3 == gt {
		Q = bi
		R = bh
		at = gu
		goto d
	}
	if bh == 0 {
		Q = bi
		R = bh
		at = gu
		goto d
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if jZ == 34 {
		a1 = bi
		a2 = bh
		goto f
	}
	bj = as - 2
	gv = 0
	gw = base.B2i32(bj != gv)
	bk = I + 19
	if bk&3 == gv {
		Q = bk
		R = bj
		at = gw
		goto d
	}
	if bj == 0 {
		Q = bk
		R = bj
		at = gw
		goto d
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if j0 == 34 {
		a1 = bk
		a2 = bj
		goto f
	}
	gx = 3
	bl = as - gx
	gy = 0
	gz = base.B2i32(bl != gy)
	bm = I + 20
	if bm&gx == gy {
		Q = bm
		R = bl
		at = gz
		goto d
	}
	if bl == 0 {
		Q = bm
		R = bl
		at = gz
		goto d
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if j1 == 34 {
		a1 = bm
		a2 = bl
		goto f
	}
	gA = as - 4
	Q = I + 21
	R = gA
	at = base.B2i32(gA != 0)
d:
	if at == 0 {
		goto o
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if j2 == 34 {
		dc = Q
		bT = R
		goto p
	}
	if uint32(R) < 4 {
		dc = Q
		bT = R
		goto p
	}
	bS = Q
	da = R
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	gB = j3 ^ 572662306
	gC = -2139062144
	if (16843008-gB|gB)&gC != gC {
		a1 = bS
		a2 = da
		goto f
	}
	gD = 4
	gE = bS + gD
	db = da - gD
	if 3 < uint32(db) {
		bS = gE
		da = db
		goto dW
	}
	dc = gE
	bT = db
p:
	if bT == 0 {
		goto o
	}
	a1 = dc
	a2 = bT
f:
	bU = a1
	gF = a2
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if 34 == j4 {
		goto dY
	}
	gG = 1
	gH = gF - gG
	if gH != 0 {
		bU = bU + gG
		gF = gH
		goto dX
	}
o:
	X = 0
dZ:
	if X == 0 {
		ac = X
		ad = P
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	if c-X != 2 {
		ac = X
		ad = P
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if j5 != 34 {
		ac = X
		ad = P
		ae = aN
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	gJ = base.B2i32(gI != 41)
	if gI != 41 {
		ac = X
		ad = P
		ae = gJ
		af = r
		ag = c
		ah = d
		ai = s
		aj = v
		ak = u
		al = e
		am = E
		goto b
	}
	Y = X - P
	bV = P
	bn = gJ
	goto ay
dT:
	I = aN
	goto dU
n:
	Q = P
	R = as
	at = base.B2i32(as != gs)
	goto d
dV:
	a1 = P
	a2 = as
	goto f
dY:
	X = bU
	goto dZ
az:
	bW = 0
	j7 = m.G1
	if j7 == 2 {
		goto d0
	}
	gL = bW
	gM = bW
d1:
	ke = m.G1
	if ke == 2 {
		goto d2
	}
	gN = bW
d3:
	kl = m.G1
	if kl == 0 {
		goto d4
	}
	a3 = gL
	dd = gM
	gP = bW
d5:
	kn = m.G1
	if kn == 0 {
		goto d6
	}
	df = dd
d7:
	kq = m.G1
	gR = 0
	if base.B2i32(kq == gR)|base.B2i32(gN == gR) != 0 {
		goto d8
	}
	gS = df
d9:
	gT = gS
ea:
	kt = m.G1
	if kt == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kD = m.G1
	if kD == 1 {
		f = Y
		g = bV
		h = bn
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = E
		q = 6
		goto a
	}
	aO = gV
	goto aA
d0:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 8
	kb = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(gK)))
	kd = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	gL = kd
	gM = kc
	goto d1
ec:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = 0
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = df
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = a3
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 8
	gV = 0
	goto q
d2:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	gN = kk
	goto d3
d4:
	km = m.G0
	gO = km + -64
	m.G0 = gO
	a3 = gO
	dd = -1
	gP = base.B2i32(63 < Y)
	goto d5
d6:
	if gP != 0 {
		gT = dd
		goto ea
	}
	ko = base.B2i32(Y == 0)
	if Y == 0 {
		de = ko
		goto r
	}
	gQ = base.B2i32(Y == 0)
	if Y == 0 {
		de = gQ
		goto r
	}
	base.MemoryCopy(m, a3, bV, Y)
	de = gQ
r:
	kp = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+a3))) = uint8(kp)
	df = de
	goto d7
d8:
	m.StepsLeft = b - 1
	kr = Fn3463(m, a3)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		goto ec
	}
	gS = kr
	goto d9
eb:
	m.G0 = a3 - -64
	gV = gT
	goto q
aB:
	gW = base.B2i32(aO < 0)
	if aO < 0 {
		hN = aO
		d5 = gW
		d6 = bn
		d7 = v
		d8 = u
		d9 = E
		goto bN
	}
	dg = gW
	goto aC
aD:
	m.StepsLeft = b - 1
	kG = Fn3491(m, e, aO)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		f = aO
		g = dg
		h = bn
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = E
		q = 7
		goto a
	}
	gX = kG
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	m.G0 = d + 32
	m.StepsLeft = b
	return e
aI:
	bX = g1
	goto aJ
aK:
	if bX != 0 {
		hM = F
		d0 = y
		d1 = bX
		d2 = v
		d3 = u
		d4 = E
		goto bH
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	au = 10
	w = kL - 34
	goto aL
aM:
	switch w {
	case 0, 1, 58:
	default:
		bw = F
		ef = y
		cq = au
		cr = r
		cs = c
		ct = d
		cu = s
		cv = v
		cw = u
		bx = e
		cx = w
		goto b2
	case 63:
		dn = y
		goto a0
	case 64:
		dm = y
		goto aY
	case 67:
		g3 = y
		goto a2
	case 68:
		dk = y
		goto aU
	case 76:
		av = y
		S = au
		goto c
	case 80:
		di = y
		goto aQ
	case 82:
		dj = y
		goto aS
	case 83:
		g6 = y
		dp = au
		goto a9
	case 84:
		dl = y
		goto aW
	case 86:
		eh = F
		hR = y
		ei = au
		aR = r
		ax = c
		L = d
		ay = s
		aS = v
		aT = u
		az = e
		aU = w
		goto b5
	}
	goto aN
aO:
	g2 = 1
	m.StepsLeft = b - 1
	kO = Fn7453(m, e, y, g2, 0)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == g2 {
		f = F
		g = y
		h = au
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = w
		q = 8
		goto a
	}
	dh = kO
	goto aP
aR:
	av = di
	S = 13
	goto c
aT:
	av = dj
	S = 9
	goto c
aV:
	av = dk
	S = 12
	goto c
aX:
	av = dl
	S = 11
	goto c
aZ:
	av = dm
	S = 8
	goto c
a1:
	av = dn
	S = 7
	goto c
a3:
	g4 = au
	goto a4
a5:
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(S)
	bY = d + 20
	goto a6
a7:
	g5 = 1
	m.StepsLeft = b - 1
	k0 = Fn7453(m, e, bY, g5, 0)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == g5 {
		f = F
		g = bY
		h = S
		i = c
		j = d
		k = s
		l = v
		n = u
		o = e
		p = w
		q = 9
		goto a
	}
	do = k0
	goto a8
ba:
	bZ = g6
	goto bb
bc:
	if bZ != 0 {
		hL = F
		dW = bZ
		dX = dp
		dY = v
		dZ = u
		goto bB
	}
	g7 = F + 2
	b0 = base.B2i32(uint32(c) <= uint32(g7))
	aP = g7
	goto bd
be:
	if b0 != 0 {
		hK = F
		dS = b0
		dT = aP
		dU = v
		dV = u
		goto bv
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[49]))
	if g8 == 0 {
		goto ed
	}
	dq = g8
ee:
	bo = dq
	a4 = base.B2i32(dq == u)
	goto bf
ed:
	g9 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[49])) = g9
	dq = g9
	goto ee
bg:
	ha = k6
	goto bh
bi:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(r == 10) != 0 {
		goto ef
	}
	hl = u
eg:
	lH = m.G1
	if lH != 0 {
		goto eh
	}
	hm = bo
ei:
	J = hm
	goto bj
ef:
	k8 = m.G1
	if k8 == 2 {
		goto ej
	}
	bp = e
	bq = bo
ek:
	lf = m.G1
	if lf == 2 {
		goto el
	}
	dr = 0
em:
	lm = m.G1
	if bq != 0 {
		goto en
	}
	hc = 1
eo:
	if hc != 0 {
		goto ep
	}
	b1 = bp
eq:
	lr = m.G1
	if lr == 0 {
		goto er
	}
	dt = bq
es:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(dr == 1) != 0 {
		goto et
	}
	hg = b1
eu:
	lw = m.G1
	if lw == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lG = m.G1
	if lG == 1 {
		f = F
		g = bo
		h = aP
		i = c
		j = d
		k = s
		l = a4
		n = u
		o = e
		p = w
		q = 10
		goto a
	}
	hl = du
	goto eg
ej:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 8
	lc = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(hb)))
	le = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	bp = ld
	bq = le
	goto ek
s:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = hj
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hh
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = hi
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 8
	du = 0
	goto g
el:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	dr = ll
	goto em
en:
	hc = lm
	goto eo
ep:
	ln = m.G1
	hd = 0
	if base.B2i32(ln == hd)|base.B2i32(dr == hd) != 0 {
		goto ew
	}
	ds = bp
ex:
	lq = m.G1
	if lq == 0 {
		goto ey
	}
	b1 = ds
	goto eq
ew:
	he = 0
	m.StepsLeft = b - 1
	lo = Fn3491(m, bp, he)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		hh = bp
		hi = bq
		hj = he
		goto s
	}
	ds = lo
	goto ex
ey:
	du = ds
	goto g
er:
	ls = *(*int32)(unsafe.Add(a, uint32(bq+68)))
	dt = ls & 16777215
	goto es
et:
	m.StepsLeft = b - 1
	lu = Fn3491(m, b1, dt)
	a = m.M
	b = m.StepsLeft
	hf = 1
	lv = m.G1
	if lv == hf {
		hh = b1
		hi = dt
		hj = hf
		goto s
	}
	hg = lu
	goto eu
ev:
	du = hg
	goto g
eh:
	hm = hl
	goto ei
bk:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	lJ = base.B2i32(hn != 123)
	if hn != 123 {
		hZ = F
		cD = lJ
		Z = aP
		aV = r
		aW = c
		N = d
		aX = s
		cE = a4
		ap = J
		aB = e
		aY = w
		goto cv
	}
	ho = F + 3
	dv = ho
	b2 = base.B2i32(uint32(c) <= uint32(ho))
	goto bl
bm:
	hp = lK
	goto bn
bo:
	G = dv
	hq = b2
	hr = aP
	hs = a4
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = m.G1
	if lL == 0 {
		goto eA
	}
	br = hq
	b4 = hr
	aw = hs
eB:
	lM = m.G1
	if lM == 0 {
		goto eC
	}
	T = br
	b5 = b4
eD:
	lQ = m.G1
	if lQ == 0 {
		goto eE
	}
	b6 = b5
	aQ = aw
eF:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(r == 11) != 0 {
		goto eG
	}
	ao = T
eH:
	lX = m.G1
	if lX != 0 {
		goto eI
	}
	b7 = base.B2i32(ao == 0)
eJ:
	lY = m.G1
	if lY == 0 {
		goto eK
	}
	b8 = b7
eL:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(r == 12) != 0 {
		goto eM
	}
	hB = ao
eN:
	dC = hB
	hC = b8
eO:
	l4 = m.G1
	if l4 == 0 {
		goto eP
	}
	dD = dC
	dE = hC
	dF = aQ
eQ:
	l6 = m.G1
	if l6 == 0 {
		goto eR
	}
	b9 = G
eS:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(r == 13) != 0 {
		goto eT
	}
eU:
	ma = m.G1
	if ma == 0 {
		goto eV
	}
	hD = b9
	dG = dD
	dH = dE
	dI = dF
eW:
	mb = m.G1
	if mb == 0 {
		goto eX
	}
	ca = hD
eY:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(r == 14) != 0 {
		goto eZ
	}
e0:
	mf = m.G1
	if mf == 0 {
		goto e1
	}
	hE = ca
	dJ = dG
	dK = dH
	dL = dI
e2:
	mg = m.G1
	if mg == 0 {
		goto e3
	}
	cb = hE
e4:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(r == 15) != 0 {
		goto e5
	}
e6:
	mk = m.G1
	if mk == 0 {
		goto e7
	}
	hF = cb
	dM = dJ
	dN = dK
	dO = dL
e8:
	ml = m.G1
	if ml == 0 {
		goto e9
	}
	cc = hF
fa:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(r == 16) != 0 {
		goto fb
	}
fc:
	mp = m.G1
	if mp == 0 {
		goto fd
	}
	bt = cc
	cd = dM
	a6 = dN
	bu = dO
h:
	mq = m.G1
	if mq == 0 {
		goto fe
	}
	hH = bt
	hI = cd
ff:
	hJ = hH
	dP = hI
	dQ = a6
	dR = bu
	goto bp
eA:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ht = base.B2i32(b3 != 125)
	if ht != 0 {
		br = b3
		b4 = 1
		aw = base.B2i32(b3 == 32)
		goto eB
	}
	hu = 1
	aZ = b3
	aD = ht
	aE = r
	aa = c
	aF = d
	aG = hu
	aH = 0
	aI = J
	aJ = e
	aK = w
	ab = G + hu
	goto e
eC:
	if aw != 0 {
		bt = G
		cd = br
		a6 = b4
		bu = aw
		goto h
	}
	lN = base.B2i32(4294967291 <= uint32(base.I32_extend8_s(br)-14))
	if 4294967291 <= uint32(base.I32_extend8_s(br)-14) {
		bt = G
		cd = lN
		a6 = b4
		bu = aw
		goto h
	}
	hv = c - G
	hw = d + 28
	hx = 0
	if hv == hx {
		goto fg
	}
	dw = hv
	a5 = G
	bs = hx
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	dx = int32(*(*int8)(unsafe.Add(a, uint32(lO)+uint32(_consts[51]))))
	if dx == -1 {
		dA = a5
		dB = bs
		goto u
	}
	if 15 < dx {
		dA = a5
		dB = bs
		goto u
	}
	dy = a5 + 1
	dz = bs<<4 + dx
	if dw < 0 {
		a5 = dy
		bs = dz
		goto t
	}
	hz = dw - 1
	if hz != 0 {
		dw = hz
		a5 = dy
		bs = dz
		goto t
	}
	dA = dy
	dB = dz
u:
	*(*int32)(unsafe.Add(a, uint32(hw))) = dA - G
	hA = dB
fh:
	lP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = hA
	b5 = base.B2i32(uint32(lP-7) <= 4294967289)
	goto eD
fg:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy
	hA = hy
	goto fh
eE:
	if b5 != 0 {
		dD = T
		dE = b5
		dF = aw
		goto eQ
	}
	lR = base.B2i32(1114112 <= uint32(T))
	if 1114112 <= uint32(T) {
		hD = G
		dG = T
		dH = lR
		dI = aw
		goto eW
	}
	lS = base.B2i32(T&2095104 == 55296)
	if T&2095104 == 55296 {
		hE = G
		dJ = T
		dK = lS
		dL = aw
		goto e2
	}
	lT = *(*int32)(unsafe.Add(a, uint32(J+28)))
	b6 = d + 20
	aQ = lT
	goto eF
eG:
	m.StepsLeft = b - 1
	lV = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, T, b6, J)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		f = G
		g = T
		h = b6
		i = c
		j = d
		k = s
		l = aQ
		n = J
		o = e
		p = w
		q = 11
		goto a
	}
	ao = lV
	goto eH
eI:
	b7 = b6
	goto eJ
eK:
	if b7 != 0 {
		dC = ao
		hC = b7
		goto eO
	}
	lZ = base.B2i32(ao < 0)
	if ao < 0 {
		hF = G
		dM = ao
		dN = lZ
		dO = aQ
		goto e8
	}
	b8 = d + 20
	goto eL
eM:
	m.StepsLeft = b - 1
	l2 = Fn7453(m, e, b8, ao, 0)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		f = G
		g = ao
		h = b8
		i = c
		j = d
		k = s
		l = aQ
		n = J
		o = e
		p = w
		q = 12
		goto a
	}
	hB = l2
	goto eN
eP:
	l5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bt = G
	cd = dC
	a6 = l5
	bu = aQ
	goto h
eR:
	l7 = *(*int32)(unsafe.Add(a, _consts[33]))
	b9 = l7
	goto eS
eT:
	m.StepsLeft = b - 1
	Fn3887(m, b9, 16874393, 0)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		f = b9
		g = dD
		h = dE
		i = c
		j = d
		k = s
		l = dF
		n = J
		o = e
		p = w
		q = 13
		goto a
	}
	goto eU
eV:
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	mc = *(*int32)(unsafe.Add(a, _consts[33]))
	ca = mc
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn3887(m, ca, 16964627, 0)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		f = ca
		g = dG
		h = dH
		i = c
		j = d
		k = s
		l = dI
		n = J
		o = e
		p = w
		q = 14
		goto a
	}
	goto e0
e1:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	mh = *(*int32)(unsafe.Add(a, _consts[33]))
	cb = mh
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn3887(m, cb, 16788910, 0)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		f = cb
		g = dJ
		h = dK
		i = c
		j = d
		k = s
		l = dL
		n = J
		o = e
		p = w
		q = 15
		goto a
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	mm = *(*int32)(unsafe.Add(a, _consts[27]))
	cc = mm
	goto fa
fb:
	m.StepsLeft = b - 1
	Fn3887(m, cc, 16963247, 0)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		f = cc
		g = dM
		h = dN
		i = c
		j = d
		k = s
		l = dO
		n = J
		o = e
		p = w
		q = 16
		goto a
	}
	goto fc
fd:
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	ce = bt + a6
	hG = base.B2i32(uint32(ce) < uint32(c))
	if uint32(ce) < uint32(c) {
		G = ce
		hq = hG
		hr = a6
		hs = bu
		goto ez
	}
	hH = ce
	hI = hG
	goto ff
bq:
	ms = *(*int32)(unsafe.Add(a, _consts[33]))
	cf = ms
	goto br
bs:
	m.StepsLeft = b - 1
	Fn3887(m, cf, 16874416, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		f = cf
		g = dP
		h = dQ
		i = c
		j = d
		k = s
		l = dR
		n = J
		o = e
		p = w
		q = 17
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	mx = *(*int32)(unsafe.Add(a, _consts[33]))
	cg = mx
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3887(m, cg, 16874393, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		f = cg
		g = dS
		h = dT
		i = c
		j = d
		k = s
		l = dU
		n = dV
		o = e
		p = w
		q = 18
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	mC = *(*int32)(unsafe.Add(a, _consts[33]))
	ch = mC
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3887(m, ch, 16894200, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		f = ch
		g = dW
		h = dX
		i = c
		j = d
		k = s
		l = dY
		n = dZ
		o = e
		p = w
		q = 19
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	mH = *(*int32)(unsafe.Add(a, _consts[33]))
	ci = mH
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3887(m, ci, 16874444, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		f = ci
		g = d0
		h = d1
		i = c
		j = d
		k = s
		l = d2
		n = d3
		o = e
		p = d4
		q = 20
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	mM = *(*int32)(unsafe.Add(a, _consts[33]))
	cj = mM
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3887(m, cj, 16876338, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		f = cj
		g = d5
		h = d6
		i = c
		j = d
		k = s
		l = d7
		n = d8
		o = e
		p = d9
		q = 21
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	mR = *(*int32)(unsafe.Add(a, _consts[33]))
	ck = mR
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3887(m, ck, 16860472, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		f = ck
		g = ea
		h = eb
		i = c
		j = d
		k = s
		l = ec
		n = ed
		o = e
		p = ee
		q = 22
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	hP = 1
	m.StepsLeft = b - 1
	mW = Fn7453(m, e, cl, hP, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == hP {
		f = cl
		g = bv
		h = cm
		i = c
		j = d
		k = s
		l = cn
		n = co
		o = e
		p = cp
		q = 23
		goto a
	}
	hQ = mW
	goto b1
b3:
	m.StepsLeft = b - 1
	m0 = Fn7453(m, bx, bw, 2, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		f = bw
		g = ef
		h = cq
		i = cs
		j = ct
		k = cu
		l = cv
		n = cw
		o = bx
		p = cx
		q = 24
		goto a
	}
	eg = m0
	goto b4
b6:
	hS = eh + 2
	aA = hS
	cy = base.B2i32(uint32(ax) <= uint32(hS))
	goto b7
b8:
	if cy != 0 {
		eq = cy
		er = ei
		goto cd
	}
	ej = 2
	a7 = aA
	by = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	ek = int32(*(*int8)(unsafe.Add(a, uint32(m5)+uint32(_consts[51]))))
	if ek == -1 {
		en = a7
		bz = by
		goto w
	}
	if 15 < ek {
		en = a7
		bz = by
		goto w
	}
	el = a7 + 1
	em = by<<4 + ek
	if ej < 0 {
		a7 = el
		by = em
		goto v
	}
	hT = ej - 1
	if hT != 0 {
		ej = hT
		a7 = el
		by = em
		goto v
	}
	en = el
	bz = em
w:
	*(*int32)(unsafe.Add(a, uint32(L+28))) = en - aA
	*(*uint8)(unsafe.Add(a, uint32(L)+20)) = uint8(bz)
	hU = *(*int32)(unsafe.Add(a, uint32(L)+28))
	m6 = base.B2i32(hU != 2)
	if hU != 2 {
		hX = aA
		es = bz
		et = m6
		goto cj
	}
	eo = bz & 128
	hV = int32(uint32(eo)>>7) & ay
	if hV != 0 {
		hY = aA
		eu = eo
		ev = hV
		goto cp
	}
	bA = eo
	cz = L + 20
	goto b9
ca:
	hW = 1
	m.StepsLeft = b - 1
	m8 = Fn7453(m, az, cz, hW, 0)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == hW {
		f = aA
		g = bA
		h = cz
		i = ax
		j = L
		k = ay
		l = aS
		n = aT
		o = az
		p = aU
		q = 25
		goto a
	}
	ep = m8
	goto cb
cc:
	nb = *(*int32)(unsafe.Add(a, uint32(L)+28))
	aZ = bA
	aD = ep
	aE = aR
	aa = ax
	aF = L
	aG = ay
	aH = aS | base.B2i32(bA != 0)
	aI = aT
	aJ = az
	aK = aU
	ab = nb + aA
	goto e
ce:
	nd = *(*int32)(unsafe.Add(a, _consts[33]))
	cA = nd
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn3887(m, cA, 16874194, 0)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		f = cA
		g = eq
		h = er
		i = ax
		j = L
		k = ay
		l = aS
		n = aT
		o = az
		p = aU
		q = 26
		goto a
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	ni = *(*int32)(unsafe.Add(a, _consts[33]))
	cB = ni
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn3887(m, cB, 16874194, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		f = cB
		g = es
		h = et
		i = ax
		j = L
		k = ay
		l = aS
		n = aT
		o = az
		p = aU
		q = 27
		goto a
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	nn = *(*int32)(unsafe.Add(a, _consts[33]))
	cC = nn
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn3887(m, cC, 16894200, 0)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		f = cC
		g = eu
		h = ev
		i = ax
		j = L
		k = ay
		l = aS
		n = aT
		o = az
		p = aU
		q = 28
		goto a
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	ew = 4
	a8 = Z
	bB = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ex = int32(*(*int8)(unsafe.Add(a, uint32(ns)+uint32(_consts[51]))))
	if ex == -1 {
		eA = a8
		a9 = bB
		goto y
	}
	if 15 < ex {
		eA = a8
		a9 = bB
		goto y
	}
	ey = a8 + 1
	ez = bB<<4 + ex
	if ew < 0 {
		a8 = ey
		bB = ez
		goto x
	}
	h0 = ew - 1
	if h0 != 0 {
		ew = h0
		a8 = ey
		bB = ez
		goto x
	}
	eA = ey
	a9 = ez
y:
	*(*int32)(unsafe.Add(a, uint32(N+28))) = eA - Z
	nt = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if nt != 4 {
		ia = a9
		eL = cD
		eM = Z
		eN = aV
		eO = aW
		eP = N
		eQ = aX
		eR = cE
		eS = ap
		eT = aB
		eU = aY
		goto cR
	}
	if a9&-2048 == 55296 {
		ib = a9
		eV = cD
		eW = Z
		eX = aV
		eY = aW
		eZ = N
		e0 = aX
		e1 = cE
		e2 = ap
		e3 = aB
		e4 = aY
		goto cX
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	cF = a9
	cG = N + 20
	ba = nu
	goto cx
cy:
	m.StepsLeft = b - 1
	nw = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, cF, cG, ap)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		f = cF
		g = cG
		h = Z
		i = aW
		j = N
		k = aX
		l = ba
		n = ap
		o = aB
		p = aY
		q = 29
		goto a
	}
	aC = nw
	goto cz
cA:
	bC = cG
	goto cB
cC:
	if bC != 0 {
		h2 = aC
		h3 = bC
		goto cG
	}
	if aC < 0 {
		ic = aC
		e5 = bC
		e6 = Z
		e7 = aV
		e8 = aW
		e9 = N
		fa = aX
		fb = ba
		fc = ap
		fd = aB
		fe = aY
		goto c3
	}
	cH = N + 20
	goto cD
cE:
	m.StepsLeft = b - 1
	nB = Fn7453(m, aB, cH, aC, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		f = aC
		g = cH
		h = Z
		i = aW
		j = N
		k = aX
		l = ba
		n = ap
		o = aB
		p = aY
		q = 30
		goto a
	}
	h1 = nB
	goto cF
cH:
	h4 = aX
	h5 = ba
	h6 = h2
	goto cI
cJ:
	h7 = base.B2i32(uint32(ab) < uint32(aa))
	if uint32(ab) < uint32(aa) {
		W = ab
		gm = h7
		gn = aD
		r = aE
		c = aa
		d = aF
		s = aG
		v = aH
		u = aI
		e = aJ
		gp = aK
		goto as
	}
	h8 = h7
	goto cK
cM:
	nH = *(*int32)(unsafe.Add(a, _consts[33]))
	cI = nH
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn3887(m, cI, 16859432, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		f = cI
		g = eB
		h = eC
		i = eE
		j = eF
		k = eG
		l = eH
		n = eI
		o = eJ
		p = eK
		q = 31
		goto a
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	nM = *(*int32)(unsafe.Add(a, _consts[33]))
	cJ = nM
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn3887(m, cJ, 16874393, 0)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		f = cJ
		g = eL
		h = eM
		i = eO
		j = eP
		k = eQ
		l = eR
		n = eS
		o = eT
		p = eU
		q = 32
		goto a
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	nR = *(*int32)(unsafe.Add(a, _consts[33]))
	cK = nR
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn3887(m, cK, 16788910, 0)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		f = cK
		g = eV
		h = eW
		i = eY
		j = eZ
		k = e0
		l = e1
		n = e2
		o = e3
		p = e4
		q = 33
		goto a
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	nW = *(*int32)(unsafe.Add(a, _consts[27]))
	cL = nW
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn3887(m, cL, 16963247, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		f = cL
		g = e5
		h = e6
		i = e8
		j = e9
		k = fa
		l = fb
		n = fc
		o = fd
		p = fe
		q = 34
		goto a
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	n1 = *(*int32)(unsafe.Add(a, _consts[33]))
	cM = n1
	goto db
dc:
	m.StepsLeft = b - 1
	Fn3887(m, cM, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		f = cM
		g = ff
		h = fg
		i = fi
		j = fj
		k = fk
		l = fl
		n = fm
		o = fn
		p = fo
		q = 35
		goto a
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	n6 = *(*int32)(unsafe.Add(a, _consts[33]))
	cN = n6
	goto dh
di:
	m.StepsLeft = b - 1
	Fn3887(m, cN, 16895797, 0)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		f = cN
		g = fp
		h = fq
		i = fs
		j = ft
		k = fu
		l = fv
		n = fw
		o = fx
		p = fy
		q = 36
		goto a
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	ob = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ob
	oc = *(*int32)(unsafe.Add(a, _consts[52]))
	cW = oc
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn3887(m, cW, 16816460, bb)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		f = cW
		g = cO
		h = cP
		i = bD
		j = bb
		k = cR
		l = cS
		n = cT
		o = cU
		p = cV
		q = 37
		goto a
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	oh = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = oh
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn3887(m, cX, 16797881, 0)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		f = cX
		g = fA
		h = fB
		i = fD
		j = fE
		k = fF
		l = fG
		n = fH
		o = fI
		p = fJ
		q = 38
		goto a
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	om = *(*int32)(unsafe.Add(a, _consts[33]))
	fK = om
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn3887(m, fK, 16846434, 0)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		f = fK
		g = ad
		h = ae
		i = ag
		j = ah
		k = ai
		l = aj
		n = ak
		o = al
		p = am
		q = 39
		goto a
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, kU, kV, kW, kX, kY, ac, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, iw, H, cs, f, as, ix, N int32
	var aG, ak, a9, O, ee, aH, F, am, T, af, ap, lh, li, lj, lk, ll int32
	var lm, ln, g, lo, lp, iy, bU, c, lq, iz, iA, lr, ls, lt, lu, lv int32
	var lw, lx, aA, ly, lz, lA, lB, lC, lD, lE, iB, lF, iC, lG, lH, lI int32
	var iD, lJ, lK, iE, iF, lL, lM, lN, lO, lP, lQ, iG, lR, lS, lT, lU int32
	var lV, iH, lW, e, lX, lY, ct, iI, lZ, iJ, l5, l6, l7, l8, l9, iK int32
	var ma, mb, cu, iL, mc, ef, md, me, mf, mg, mh, mi, mj, mk, iM, ml int32
	var mm, eg, mn, iN, mo, mp, eh, mq, mr, ms, mt, mu, mv, iO, mw, mx int32
	var my, iP, iQ, mz, bV, mA, mB, ba, mC, mD, iR, cv, cw, mE, iS, ei int32
	var ej, mF, mG, mH, mI, mJ, mK, mL, mM, cx, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, iT, iU, mV, mW, iV, mX, mY, mZ, m0, m1, m2, iW, m3, m4 int32
	var m5, m6, m7, iX, m8, iY, ek, h, m9, iZ, bb, na, nb, av, aI, bW int32
	var i0, nc, bX, i1, nd, cy, i, bY, d, j, ne, i2, nf, ng, k, nh int32
	var ni, el, cz, aJ, bZ, em, en, nj, cA, aK, K, an, nk, nl, nm, G int32
	var nn, no, b0, np, cB, b1, nq, nr, ns, J, nt, nu, aL, bc, nv, aM int32
	var i3, i4, i5, eo, i6, i7, cC, cD, Q, b2, nw, nx, ny, U, nz, nA int32
	var i8, bd, cE, nB, aN, ep, nC, i9, ja, nD, cF, cG, eq, er, nE, nF int32
	var nG, es, b3, jb, et, nH, cH, b4, nI, nJ, nK, ag, nL, nM, jc, be int32
	var cI, nN, aO, eu, nO, jd, je, nP, cJ, cK, ev, ew, nQ, nR, nS, ex int32
	var aq, jf, ey, nT, cL, aP, nU, nV, nW, ao, nX, nY, b5, nZ, ez, aQ int32
	var n0, b6, n1, aR, n2, bf, n3, eA, cM, cN, cO, cP, bg, n4, n5, n6 int32
	var aS, n7, bh, n8, n9, jg, cQ, eB, jh, ji, jj, jk, eC, eD, eE, eF int32
	var eG, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, oa int32
	var ob, c5, oc, od, oe, b7, b8, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, of, og, c6, c7, oh, oi, oj, jl, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, ok, ol, c8, om, on, oo int32
	var c9, jm, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, op int32
	var oq, or, da, db, os, ot, ou, jn, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, ov, ow, dc, ox, oy, oz, jo, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, oA, oB, dd, oC, oD int32
	var oE, jp, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, oF, oG, de, oH, oI, oJ, fS, jq, fT, fU, fV, bv int32
	var fW, b9, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, oK, oL, df int32
	var dg, oM, oN, oO, jr, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, oP, oQ, dh, oR, oS, oT, gr, js, gs int32
	var gt, gu, bw, gv, ca, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var oU, oV, di, dj, oW, oX, oY, jt, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, oZ, o0, dk, o1, o2, o3 int32
	var cb, bx, aT, aU, aB, at, aV, ax, aC, aW, aX, aY, aD, aZ, a0, a1 int32
	var a2, a3, a4, o4, ju, o5, o6, o7, o8, o9, jv, pa, pb, dl, jw, pc int32
	var gZ, pd, pe, pf, pg, ph, pi, pj, pk, jx, pl, pm, g0, pn, jy, po int32
	var pp, g1, pq, pr, ps, pt, pu, pv, jz, pw, px, py, jA, pz, dm, pA int32
	var pB, pC, dn, pD, pE, jB, jC, pF, do, dp, pG, pH, pI, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, cc, bJ, bK, cd, bL, bM, bN, bO int32
	var pJ, jD, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, g2, dB, dC int32
	var g3, dD, g4, dE, dF, pK, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, pL, dG, jE, jF, jG, jH int32
	var ar, ah, a5, aw, aE, L, X, a6, I, P, a7, Y, V, W, Z, R int32
	var aa, ab, S, pM, ce, jI, dH, jJ, hp, jK, aF, hq, hr, jL, a8, jM int32
	var cf, jN, hs, jO, cg, dI, dJ, dK, dL, ht, ai, ad, pN, dM, hu, dN int32
	var jP, jQ, hv, jR, jS, dO, hw, au, pO, ch, ci, pP, pQ, pR, pS, pT int32
	var pU, hx, pV, pW, pX, dP, hy, dQ, pY, pZ, p0, p1, p2, p3, p4, hz int32
	var p5, jT, p6, p7, dR, p8, jU, p9, qa, jV, jW, qb, qc, qd, qe, qf int32
	var qg, hA, qh, qi, qj, jX, qk, hB, ql, jY, hC, hD, qm, jZ, j0, j1 int32
	var hE, ay, qn, qo, j2, dS, az, qp, dT, qq, qr, qs, qt, qu, qv, j3 int32
	var qw, qx, dU, hF, qy, qz, qA, qB, qC, qD, qE, qF, j4, qG, qH, j5 int32
	var qI, qJ, qK, qL, qM, qN, qO, j6, qP, qQ, qR, j7, qS, dV, qT, qU int32
	var qV, hG, qW, cj, qX, dW, qY, qZ, q0, q1, q2, q3, j8, q4, q5, dX int32
	var hH, q6, q7, q8, q9, ra, rb, rc, rd, j9, re, rf, ka, rg, rh, ri int32
	var rj, rk, rl, rm, kb, rn, ro, rp, kc, rq, dY, rr, kd, rs, rt, ru int32
	var rv, rw, hI, rx, ry, rz, dZ, hJ, ke, rA, rB, rC, rD, rE, rF, rG int32
	var kf, rH, rI, hK, rJ, kg, rK, rL, kh, rM, rN, rO, rP, rQ, rR, rS int32
	var hL, rT, rU, rV, ki, rW, kj, ck, rX, kk, hM, bP, bQ, bR, rY, rZ int32
	var r0, r1, r2, r3, r4, r5, hN, r6, r7, r8, r9, sa, sb, sc, sd, kl int32
	var km, se, sf, sg, sh, si, hO, sj, sk, sl, d0, hP, kn, sm, sn, so int32
	var sp, sq, sr, ss, ko, st, su, hQ, sv, kp, kq, sw, sx, kr, sy, sz int32
	var sA, sB, sC, sD, sE, hR, sF, sG, sH, ks, sI, kt, sJ, sK, sL, sM int32
	var sN, sO, ku, sP, sQ, sR, sS, sT, kv, sU, bS, sV, kw, d1, bT, sW int32
	var sX, sY, kx, sZ, s0, cl, s1, ky, s2, s3, s4, s5, s6, hS, s7, s8 int32
	var s9, hT, hU, kz, ta, tb, tc, td, te, tf, tg, hV, th, ti, cm, tj int32
	var d2, d3, tk, kA, tl, tm, kB, tn, d4, to, hW, tp, tq, kC, tr, kD int32
	var kE, ts, tt, tu, tv, tw, tx, hX, ty, tz, tA, kF, tB, d5, tC, tD int32
	var tE, tF, tG, tH, tI, tJ, hY, tK, tL, tM, tN, tO, tP, tQ, tR, kG int32
	var tS, tT, tU, tV, tW, tX, tY, kH, tZ, t0, t1, t2, t3, t4, t5, kI int32
	var hZ, h0, h1, h2, h3, t6, t7, d6, t8, t9, ua, h4, h5, h6, h7, h8 int32
	var d7, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, d8, ub, kJ int32
	var im, d9, in, ea, io, aj, ip, iq, ir, eb, is, cn, it, iu, co, cp int32
	var cq, cr, iv, uc, ec, ud, kK, ue, kL, kM, kN, kO, kP, kQ, ed, uf int32
	var ug, uh, kR, kS, kT, ui, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, uj, uk, ul, um, un, uo, ae int32
	var up, uq, ur int32
	var us, ut, uu int64
	al = 0
	kU = m.G1
	if kU == 2 {
		goto G
	}
	iw = l0
	H = l1
	cs = l2
	f = l3
	as = l4
	ix = al
	N = al
	aG = al
	ak = al
	a9 = al
	O = al
	ee = al
	aH = al
	F = al
	am = al
	T = al
	af = al
	ap = al
H:
	lh = m.G1
	if lh == 2 {
		goto I
	}
	g = al
J:
	lo = m.G1
	if lo == 0 {
		goto K
	}
	bU = iw
	c = ix
L:
	lq = m.G1
	iz = 0
	if base.B2i32(lq == iz)|base.B2i32(g == iz) != 0 {
		goto M
	}
	e = ee
N:
	lX = m.G1
	lY = m.G1
	if lY != 0 {
		goto O
	}
	ct = base.B2i32(e == 2)
P:
	if ct != 0 {
		goto Q
	}
	iI = 1
R:
	if iI != 0 {
		goto S
	}
	kS = bU
	kT = c
T:
	ui = m.G1
	if ui == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 72
	kY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	k3 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	k4 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	k7 = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	k8 = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	k9 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	la = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	lb = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	lc = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	ld = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	le = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	lf = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	lg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iw = kZ
	H = lg
	cs = k0
	f = k1
	as = k2
	ix = k3
	N = k4
	aG = k5
	ak = k6
	a9 = k7
	O = k8
	ee = k9
	aH = la
	F = lb
	am = lc
	T = ld
	af = le
	ap = lf
	goto H
a:
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = E
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 4
	uo = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = D
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur + 72
	m.StepsLeft = b
	return 0
I:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	g = ln
	goto J
K:
	lp = m.G0
	iy = lp - 176
	m.G0 = iy
	bU = 2
	c = iy
	goto L
M:
	iA = 0
	lr = m.G1
	if lr == 2 {
		goto V
	}
	aA = cs
W:
	ly = m.G1
	if ly == 2 {
		goto X
	}
	iB = iA
Y:
	lF = m.G1
	if lF != 0 {
		goto Z
	}
	iC = base.B2i32(aA == 0)
aa:
	lG = m.G1
	if lG == 0 {
		goto ab
	}
ac:
	lI = m.G1
	iD = 0
	if base.B2i32(lI == iD)|base.B2i32(iB == iD) != 0 {
		goto ad
	}
	iE = aA
ae:
	iF = iE
af:
	lL = m.G1
	if lL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lW = m.G1
	if lW == 1 {
		l = bU
		n = H
		o = cs
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = a9
		w = O
		x = ee
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 0
		goto a
	}
	e = iH
	goto N
V:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	aA = lx
	goto W
ah:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	iG = 4
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + iG
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = aA
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + iG
	iH = 0
	goto g
X:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	iB = lE
	goto Y
Z:
	iC = iA
	goto aa
ab:
	if iC != 0 {
		goto h
	}
	if aA&3 != 0 {
		goto h
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if lH&31 == 5 {
		iF = aA
		goto af
	}
h:
	goto ac
ad:
	m.StepsLeft = b - 1
	lJ = Fn5987(m, aA, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto ah
	}
	iE = lJ
	goto ae
ag:
	iH = iF
	goto g
O:
	ct = cs
	goto P
Q:
	iI = lX
	goto R
S:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
	bV = bU
aj:
	mA = m.G1
	if mA == 0 {
		goto ak
	}
	ba = ct
al:
	mC = m.G1
	if mC == 0 {
		goto am
	}
	cv = bV
	cw = a9
an:
	mE = m.G1
	if mE == 0 {
		goto ao
	}
	ej = cv
ap:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(g == 2) != 0 {
		goto aq
	}
	iY = cw
ar:
	ek = ej
	h = iY
i:
	m9 = m.G1
	if m9 == 0 {
		goto as
	}
	cy = ek
	i = ba
	bY = as
	d = aG
	j = aH
at:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(g == 3) != 0 {
		goto au
	}
	k = ap
av:
	nh = m.G1
	if nh == 0 {
		goto aw
	}
	cA = cy
	aK = bY
	K = ak
	an = am
ax:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(g == 4) != 0 {
		goto ay
	}
	G = af
az:
	nn = m.G1
	if nn == 0 {
		goto aA
	}
	cB = cA
	b1 = aK
aB:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(g == 5) != 0 {
		goto aC
	}
	J = T
aD:
	nt = m.G1
	if nt == 0 {
		goto aE
	}
	cC = cB
	cD = b1
	Q = N
	b2 = O
aF:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 6) != 0 {
		goto aG
	}
	U = an
aH:
	nz = m.G1
	if nz == 0 {
		goto aI
	}
	bd = cC
	cE = cD
aJ:
	nB = m.G1
	if nB == 0 {
		goto aK
	}
	cF = bd
	cG = H
	eq = cE
	er = b2
aL:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(g == 7) != 0 {
		goto aM
	}
aN:
	nG = m.G1
	if nG == 0 {
		goto aO
	}
	es = cF
	b3 = cG
	jb = eq
	et = er
aP:
	nH = m.G1
	if nH == 0 {
		goto aQ
	}
	cH = es
	b4 = jb
aR:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 8) != 0 {
		goto aS
	}
	ag = et
aT:
	nL = m.G1
	if nL == 0 {
		goto aU
	}
	be = cH
	cI = b4
aV:
	nN = m.G1
	if nN == 0 {
		goto aW
	}
	cJ = be
	cK = b3
	ev = cI
	ew = F
aX:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(g == 9) != 0 {
		goto aY
	}
aZ:
	nS = m.G1
	if nS == 0 {
		goto a0
	}
	ex = cJ
	aq = cK
	jf = ev
	ey = ew
a1:
	nT = m.G1
	if nT == 0 {
		goto a2
	}
	cL = ex
	aP = jf
a3:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(g == 10) != 0 {
		goto a4
	}
	ao = ey
a5:
	nX = m.G1
	if nX == 0 {
		goto a6
	}
	cM = cL
	cN = aP
	cO = Q
	cP = K
	bg = h
a7:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(g == 11) != 0 {
		goto a8
	}
	aS = cN
a9:
	n7 = m.G1
	if n7 == 0 {
		goto ba
	}
	eG = cM
	cR = aq
	cS = i
	cT = aS
	cU = cO
	cV = d
	cW = cP
	cX = bg
	cY = ag
	cZ = j
	c0 = ao
	c1 = U
	c2 = J
	c3 = G
	c4 = k
j:
	oa = m.G1
	if oa == 0 {
		goto bb
	}
	c5 = eG
bc:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(g == 12) != 0 {
		goto bd
	}
be:
	oe = m.G1
	if oe == 0 {
		goto bf
	}
	b7 = c5
	b8 = cR
	bi = cS
	bj = cT
	bk = cU
	bl = cV
	bm = cW
	bn = cX
	bo = cY
	bp = cZ
	bq = c0
	br = c1
	bs = c2
	bt = c3
	bu = c4
c:
	of = m.G1
	if of == 0 {
		goto bg
	}
	c6 = b7
	c7 = b8
bh:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 13) != 0 {
		goto bi
	}
bj:
	oj = m.G1
	if oj == 0 {
		goto bk
	}
	jl = c6
	eH = c7
	eI = bi
	eJ = bj
	eK = bk
	eL = bl
	eM = bm
	eN = bn
	eO = bo
	eP = bp
	eQ = bq
	eR = br
	eS = bs
	eT = bt
	eU = bu
bl:
	ok = m.G1
	if ok == 0 {
		goto bm
	}
	c8 = jl
bn:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(g == 14) != 0 {
		goto bo
	}
bp:
	oo = m.G1
	if oo == 0 {
		goto bq
	}
	c9 = c8
	jm = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = eM
	e0 = eN
	e1 = eO
	e2 = eP
	e3 = eQ
	e4 = eR
	e5 = eS
	e6 = eT
	e7 = eU
br:
	op = m.G1
	if op == 0 {
		goto bs
	}
	da = c9
	db = jm
bt:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(g == 15) != 0 {
		goto bu
	}
bv:
	ou = m.G1
	if ou == 0 {
		goto bw
	}
	jn = da
	e8 = db
	e9 = eV
	fa = eW
	fb = eX
	fc = eY
	fd = eZ
	fe = e0
	ff = e1
	fg = e2
	fh = e3
	fi = e4
	fj = e5
	fk = e6
	fl = e7
bx:
	ov = m.G1
	if ov == 0 {
		goto by
	}
	dc = jn
bz:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(g == 16) != 0 {
		goto bA
	}
bB:
	oz = m.G1
	if oz == 0 {
		goto bC
	}
	jo = dc
	fm = e8
	fn = e9
	fo = fa
	fp = fb
	fq = fc
	fr = fd
	fs = fe
	ft = ff
	fu = fg
	fv = fh
	fw = fi
	fx = fj
	fy = fk
	fz = fl
bD:
	oA = m.G1
	if oA == 0 {
		goto bE
	}
	dd = jo
bF:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(g == 17) != 0 {
		goto bG
	}
bH:
	oE = m.G1
	if oE == 0 {
		goto bI
	}
	jp = dd
	fA = fm
	fB = fn
	fC = f
	fD = fo
	fE = c
	fF = g
	fG = fp
	fH = fq
	fI = fr
	fJ = fs
	fK = ft
	fL = e
	fM = fu
	fN = fv
	fO = fw
	fP = fx
	fQ = fy
	fR = fz
bJ:
	oF = m.G1
	if oF == 0 {
		goto bK
	}
	de = jp
bL:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(fF == 18) != 0 {
		goto bM
	}
bN:
	oJ = m.G1
	if oJ == 0 {
		goto bO
	}
	fS = de
	jq = fA
	fT = fB
	fU = fC
	fV = fD
	bv = fE
	fW = fF
	b9 = fG
	fX = fH
	fY = fI
	fZ = fJ
	f0 = fK
	f1 = fL
	f2 = fM
	f3 = fN
	f4 = fO
	f5 = fP
	f6 = fQ
	f7 = fR
bP:
	oK = m.G1
	if oK == 0 {
		goto bQ
	}
	df = fS
	dg = jq
bR:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(fW == 19) != 0 {
		goto bS
	}
bT:
	oO = m.G1
	if oO == 0 {
		goto bU
	}
	jr = df
	f8 = dg
	f9 = fT
	ga = fU
	gb = fV
	gc = bv
	gd = fW
	ge = b9
	gf = fX
	gg = fY
	gh = fZ
	gi = f0
	gj = f1
	gk = f2
	gl = f3
	gm = f4
	gn = f5
	gp = f6
	gq = f7
bV:
	oP = m.G1
	if oP == 0 {
		goto bW
	}
	dh = jr
bX:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(gd == 20) != 0 {
		goto bY
	}
bZ:
	oT = m.G1
	if oT == 0 {
		goto b0
	}
	gr = dh
	js = f8
	gs = f9
	gt = ga
	gu = gb
	bw = gc
	gv = gd
	ca = ge
	gw = gf
	gx = gg
	gy = gh
	gz = gi
	gA = gj
	gB = gk
	gC = gl
	gD = gm
	gE = gn
	gF = gp
	gG = gq
b1:
	oU = m.G1
	if oU == 0 {
		goto b2
	}
	di = gr
	dj = js
b3:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(gv == 21) != 0 {
		goto b4
	}
b5:
	oY = m.G1
	if oY == 0 {
		goto b6
	}
	jt = di
	gH = dj
	gI = gs
	gJ = gt
	gK = gu
	gL = bw
	gM = gv
	gN = ca
	gO = gw
	gP = gx
	gQ = gy
	gR = gz
	gS = gA
	gT = gB
	gU = gC
	gV = gD
	gW = gE
	gX = gF
	gY = gG
b7:
	oZ = m.G1
	if oZ == 0 {
		goto b8
	}
	dk = jt
b9:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(gM == 22) != 0 {
		goto ca
	}
cb:
	o3 = m.G1
	if o3 == 0 {
		goto cc
	}
	cb = dk
	bx = gH
	aT = gI
	aU = gJ
	aB = gK
	at = gL
	aV = gM
	ax = gN
	aC = gO
	aW = gP
	aX = gQ
	aY = gR
	aD = gS
	aZ = gT
	a0 = gU
	a1 = gV
	a2 = gW
	a3 = gX
	a4 = gY
e:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(aV == 23) != 0 {
		goto cd
	}
	dm = cb
ce:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(aV == 24) != 0 {
		goto cf
	}
	dn = dm
cg:
	pD = m.G1
	if pD == 0 {
		goto ch
	}
	do = dn
	dp = bx
ci:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(aV == 25) != 0 {
		goto cj
	}
ck:
	pI = m.G1
	if pI == 0 {
		goto cl
	}
	by = do
	bz = dp
	bA = aT
	bB = aU
	bC = aB
	bD = at
	bE = aV
	bF = ax
	bG = aC
	bH = aW
	bI = aX
	cc = aY
	bJ = aD
	bK = aZ
	cd = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
d:
	pJ = m.G1
	if pJ == 0 {
		goto cm
	}
	dq = by
	dr = bz
	ds = bA
	dt = bB
	du = bC
	dv = bD
	dw = bE
	dx = bF
	dy = bG
	dz = bH
	dA = bI
	g2 = cc
	dB = bJ
	dC = bK
	g3 = cd
	dD = bL
	g4 = bM
	dE = bN
	dF = bO
k:
	pK = m.G1
	if pK == 0 {
		goto cn
	}
	g6 = dq
	g7 = dr
	g8 = ds
	g9 = dt
	ha = du
	hb = dv
	hc = dw
	hd = dx
	he = dy
	hf = dz
	hg = dA
	hh = g2
	hi = dB
	hj = dC
	hk = g3
	hl = dD
	hm = g4
	hn = dE
	ho = dF
l:
	pL = m.G1
	if pL == 0 {
		goto co
	}
	jE = hh
	jF = hk
	jG = hm
	jH = hn
cp:
	ar = g6
	ah = g7
	a5 = g8
	aw = g9
	aE = ha
	L = hb
	X = hc
	a6 = hd
	I = he
	P = hf
	a7 = hg
	Y = jE
	V = hi
	W = hj
	Z = jF
	R = hl
	aa = jG
	ab = jH
	S = ho
b:
	pM = m.G1
	if pM == 0 {
		goto cq
	}
	dK = ar
	dL = a5
	ht = aE
	ai = a6
	ad = a7
cr:
	pN = m.G1
	if pN == 0 {
		goto cs
	}
	dO = dK
	hw = dL
	au = ht
ct:
	pO = m.G1
	if pO == 0 {
		goto cu
	}
	ch = dO
	ci = hw
cv:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(X == 26) != 0 {
		goto cw
	}
	hB = aw
cx:
	ql = m.G1
	if ql == 0 {
		j1 = ch
		hE = ci
		ay = hB
		goto cy
	}
	jY = ch
	hC = ci
	hD = hB
cz:
	qm = m.G1
	if qm == 0 {
		goto cA
	}
	j0 = jY
cB:
	j1 = j0
	hE = hC
	ay = hD
cy:
	qn = m.G1
	if qn == 0 {
		goto cC
	}
	dS = j1
	az = hE
cD:
	qp = m.G1
	if qp == 0 {
		goto cE
	}
	dT = dS
cF:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(X == 27) != 0 {
		goto cG
	}
	dV = dT
cH:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(X == 28) != 0 {
		goto cI
	}
	hG = dV
cJ:
	qW = m.G1
	if qW == 0 {
		ck = hG
		goto cK
	}
	cj = hG
cL:
	qX = m.G1
	if qX == 0 {
		goto cM
	}
	dW = cj
cN:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(X == 29) != 0 {
		goto cO
	}
	dY = dW
cP:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(X == 30) != 0 {
		goto cQ
	}
	kj = dY
cR:
	ck = kj
cK:
	rX = m.G1
	if rX == 0 {
		goto cS
	}
	hM = ck
	bP = az
	bQ = ay
	bR = au
cT:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(X == 31) != 0 {
		goto cU
	}
	bS = hM
cV:
	sV = m.G1
	if sV == 0 {
		goto cW
	}
	d1 = ah
	bT = L
cX:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(X == 32) != 0 {
		goto cY
	}
	kx = d1
cZ:
	sZ = m.G1
	if sZ == 0 {
		goto c0
	}
	cl = kx
c1:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(X == 33) != 0 {
		goto c2
	}
	d5 = bS
c3:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(X == 34) != 0 {
		goto c4
	}
c5:
	t5 = m.G1
	if t5 == 0 {
		goto c6
	}
	kI = d5
	hZ = cl
	h0 = bP
	h1 = bQ
	h2 = bR
	h3 = bT
c7:
	t6 = m.G1
	if t6 == 0 {
		goto c8
	}
	d6 = kI
c9:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(X == 35) != 0 {
		goto da
	}
db:
	ua = m.G1
	if ua == 0 {
		goto dc
	}
	h4 = d6
	h5 = hZ
	h6 = h0
	h7 = h1
	h8 = h2
	d7 = h3
	h9 = X
	ia = ai
	ib = I
	ic = P
	id = ad
	ie = Y
	ig = V
	ih = W
	ii = Z
	ij = R
	ik = aa
	il = ab
	d8 = S
m:
	ub = m.G1
	if ub == 0 {
		goto dd
	}
	kJ = ic
de:
	im = h4
	d9 = h5
	in = h6
	ea = h7
	io = h8
	aj = d7
	ip = h9
	iq = ia
	ir = ib
	eb = kJ
	is = id
	cn = ie
	it = ig
	iu = ih
	co = ii
	cp = ij
	cq = ik
	cr = il
	iv = d8
n:
	uc = m.G1
	if uc == 0 {
		goto df
	}
	ed = im
dg:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(ip == 36) != 0 {
		goto dh
	}
	kR = ed
di:
	kS = kR
	kT = aj
	goto T
ai:
	iJ = 0
	l5 = m.G1
	if l5 == 2 {
		goto dj
	}
	cu = e
	iL = iJ
dk:
	mc = m.G1
	if mc != 0 {
		goto dl
	}
	ef = 0
dm:
	md = m.G1
	me = m.G1
	if me == 2 {
		goto dn
	}
	iM = iJ
do:
	if base.B2i32(md == 0)|base.B2i32(iM == 0) != 0 {
		goto dp
	}
	eg = cu
dq:
	mn = m.G1
	if mn == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iQ = 1
	mz = m.G1
	if mz == iQ {
		l = bU
		n = H
		o = ct
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = a9
		w = O
		x = e
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = iQ
		goto a
	}
	bV = iP
	goto aj
ds:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = 0
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = cu
	*(*int32)(unsafe.Add(a, uint32(iO)+4)) = ef
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	iP = 0
	goto o
dj:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 8
	l9 = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(l9)))
	ma = *(*int32)(unsafe.Add(a, uint32(iK)))
	mb = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	cu = ma
	iL = mb
	goto dk
dl:
	ef = iL
	goto dm
dn:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	iM = mk
	goto do
dp:
	m.StepsLeft = b - 1
	ml = Fn3462(m, cu)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		goto ds
	}
	eg = ml
	goto dq
dr:
	if eg < 0 {
		eh = ef
		goto p
	}
	iN = eg & 16777215
	mo = *(*int32)(unsafe.Add(a, _consts[31]))
	if mo <= iN {
		eh = 0
		goto p
	}
	mp = *(*int32)(unsafe.Add(a, uint32(iN<<4)+uint32(_consts[32])))
	eh = mp
p:
	iP = eh
	goto o
ak:
	mB = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	ba = base.B2i32(mB != 1)
	goto al
am:
	if ba != 0 {
		eG = bV
		cR = H
		cS = ba
		cT = as
		cU = N
		cV = aG
		cW = ak
		cX = a9
		cY = O
		cZ = aH
		c0 = F
		c1 = am
		c2 = T
		c3 = af
		c4 = ap
		goto j
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(bV+71))))
	iR = mD & 1
	if iR != 0 {
		eG = iR
		cR = H
		cS = ba
		cT = as
		cU = N
		cV = aG
		cW = ak
		cX = a9
		cY = O
		cZ = aH
		c0 = F
		c1 = am
		c2 = T
		c3 = af
		c4 = ap
		goto j
	}
	cv = base.B2i32(as == 2)
	cw = -1
	goto an
ao:
	if cv != 0 {
		ek = cv
		h = cw
		goto i
	}
	iS = 0
	ei = base.B2i32(as&1 == iS)
	if ei != iS {
		ej = ei
		goto ap
	}
	ek = ei
	h = as >> 1
	goto i
aq:
	mG = m.G1
	if mG == 2 {
		goto dt
	}
	cx = as
du:
	mN = m.G1
	mO = m.G1
	if mO == 2 {
		goto dv
	}
	iT = 0
dw:
	if base.B2i32(mN == 0)|base.B2i32(iT == 0) != 0 {
		goto dx
	}
	iV = cx
dy:
	mX = m.G1
	if mX == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m8 = m.G1
	if m8 == 1 {
		l = ej
		n = H
		o = ba
		p = f
		q = as
		r = c
		s = N
		t = aG
		u = ak
		v = cw
		w = O
		x = e
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 2
		goto a
	}
	iY = iX
	goto ar
dt:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	cx = mM
	goto du
dA:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = iU
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	iW = 4
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + iW
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = cx
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + iW
	iX = 0
	goto q
dv:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	iT = mU
	goto dw
dx:
	iU = 0
	m.StepsLeft = b - 1
	mV = Fn5817(m, cx, iU)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		goto dA
	}
	iV = mV
	goto dy
dz:
	iX = iV
	goto q
as:
	iZ = e + 16
	bb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if na&32 != 0 {
		goto dB
	}
	av = iZ
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = av
	aI = bb + av
	if uint32(av) < uint32(aI) {
		goto dD
	}
dE:
	cy = c + 172
	i = bb
	bY = c + 168
	d = aI
	j = av
	goto at
dB:
	nb = *(*int32)(unsafe.Add(a, uint32(iZ)))
	av = nb
	goto dC
dD:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	i0 = base.B2i32(bW == 32)
	if bW == 32 {
		b7 = bW
		b8 = H
		bi = bb
		bj = i0
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	nc = base.B2i32(4294967290 < uint32(bW-14))
	if 4294967290 < uint32(bW-14) {
		b7 = nc
		b8 = H
		bi = bb
		bj = i0
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aI-1))))
	i1 = base.B2i32(bX == 32)
	if bX == 32 {
		b7 = bX
		b8 = H
		bi = bb
		bj = i1
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	nd = base.B2i32(4294967291 <= uint32(bX-14))
	if 4294967291 <= uint32(bX-14) {
		b7 = nd
		b8 = H
		bi = bb
		bj = i1
		bk = N
		bl = aI
		bm = ak
		bn = h
		bo = O
		bp = av
		bq = F
		br = am
		bs = T
		bt = af
		bu = ap
		goto c
	}
	goto dE
au:
	i2 = 1
	m.StepsLeft = b - 1
	nf = Fn3176(m, j, i, cy, bY, 10, i2)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == i2 {
		l = cy
		n = H
		o = i
		p = f
		q = bY
		r = c
		s = N
		t = d
		u = ak
		v = h
		w = O
		x = e
		y = j
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 3
		goto a
	}
	k = nf
	goto av
aw:
	ni = base.B2i32(k == 2)
	if k == 2 {
		jl = ni
		eH = H
		eI = i
		eJ = bY
		eK = N
		eL = d
		eM = ak
		eN = h
		eO = O
		eP = j
		eQ = F
		eR = am
		eS = T
		eT = af
		eU = k
		goto bl
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cz = base.B2i32(uint32(el) <= 3)
	if uint32(el) <= 3 {
		c9 = el
		jm = H
		eV = i
		eW = cz
		eX = N
		eY = d
		eZ = ak
		e0 = h
		e1 = O
		e2 = j
		e3 = F
		e4 = am
		e5 = T
		e6 = af
		e7 = k
		goto br
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aJ == d {
		goto dF
	}
	em = 2
	en = -1
	if d-aJ <= 0 {
		g6 = aJ
		g7 = H
		g8 = i
		g9 = f
		ha = cz
		hb = c
		hc = g
		hd = N
		he = d
		hf = em
		hg = h
		hh = O
		hi = e
		hj = j
		hk = F
		hl = en
		hm = T
		hn = af
		ho = k
		goto l
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if nj != 45 {
		g6 = aJ
		g7 = H
		g8 = i
		g9 = f
		ha = cz
		hb = c
		hc = g
		hd = N
		he = d
		hf = em
		hg = h
		hh = O
		hi = e
		hj = j
		hk = F
		hl = en
		hm = T
		hn = af
		ho = k
		goto l
	}
	cA = aJ + 1
	aK = c + 172
	K = em
	an = en
	goto ax
dF:
	bZ = -1
	h4 = aJ
	h5 = H
	h6 = i
	h7 = f
	h8 = cz
	d7 = c
	h9 = g
	ia = N
	ib = d
	ic = ak
	id = h
	ie = bZ
	ig = e
	ih = j
	ii = bZ
	ij = bZ
	ik = bZ
	il = bZ
	d8 = k
	goto m
ay:
	m.StepsLeft = b - 1
	nl = Fn8200(m, cA, d, aK, 16837257)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
		l = cA
		n = H
		o = i
		p = f
		q = aK
		r = c
		s = N
		t = d
		u = K
		v = h
		w = O
		x = e
		y = j
		z = F
		A = an
		B = T
		C = af
		D = k
		E = 4
		goto a
	}
	G = nl
	goto az
aA:
	no = base.B2i32(16 <= uint32(G))
	if 16 <= uint32(G) {
		jn = no
		e8 = H
		e9 = i
		fa = aK
		fb = N
		fc = d
		fd = K
		fe = h
		ff = O
		fg = j
		fh = F
		fi = an
		fj = T
		fk = G
		fl = k
		goto bx
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-b0 <= 0 {
		dq = b0
		dr = H
		ds = i
		dt = f
		du = aK
		dv = c
		dw = g
		dx = N
		dy = d
		dz = K
		dA = h
		g2 = O
		dB = e
		dC = j
		g3 = F
		dD = an
		g4 = T
		dE = G
		dF = k
		goto k
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if np != 45 {
		dq = b0
		dr = H
		ds = i
		dt = f
		du = aK
		dv = c
		dw = g
		dx = N
		dy = d
		dz = K
		dA = h
		g2 = O
		dB = e
		dC = j
		g3 = F
		dD = an
		g4 = T
		dE = G
		dF = k
		goto k
	}
	cB = b0 + 1
	b1 = c + 172
	goto aB
aC:
	m.StepsLeft = b - 1
	nr = Fn8200(m, cB, d, b1, 16781452)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		l = cB
		n = H
		o = i
		p = f
		q = b1
		r = c
		s = N
		t = d
		u = K
		v = h
		w = O
		x = e
		y = j
		z = F
		A = an
		B = T
		C = G
		D = k
		E = 5
		goto a
	}
	J = nr
	goto aD
aE:
	nu = base.B2i32(32 <= uint32(J))
	if 32 <= uint32(J) {
		jo = nu
		fm = H
		fn = i
		fo = b1
		fp = N
		fq = d
		fr = K
		fs = h
		ft = O
		fu = j
		fv = F
		fw = an
		fx = J
		fy = G
		fz = k
		goto bD
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bc = d - aL
	nv = base.B2i32(bc <= 0)
	if bc <= 0 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = nv
		bG = d
		bH = K
		bI = h
		cc = O
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	i3 = base.B2i32(aM == 84)
	if i3 == 0 {
		goto dG
	}
	i5 = i3
dH:
	if bc == 1 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = i5
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	eo = aL + 1
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	i7 = base.B2i32(uint32((i6-58)&255) < 246)
	if uint32((i6-58)&255) < 246 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = i7
		bD = c
		bE = g
		bF = eo
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	cC = c + 172
	cD = i7
	Q = eo
	b2 = aM
	goto aF
dG:
	i4 = base.B2i32(aM != 32)
	if aM != 32 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = i4
		bG = d
		bH = K
		bI = h
		cc = aM
		bJ = e
		bK = j
		cd = F
		bL = an
		bM = J
		bN = G
		bO = k
		goto d
	}
	i5 = i4
	goto dH
aG:
	m.StepsLeft = b - 1
	nx = Fn8200(m, Q, d, cC, 16819813)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		l = cC
		n = H
		o = i
		p = f
		q = cD
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = b2
		x = e
		y = j
		z = F
		A = an
		B = J
		C = G
		D = k
		E = 6
		goto a
	}
	U = nx
	goto aH
aI:
	nA = base.B2i32(32 <= uint32(U))
	if 32 <= uint32(U) {
		jp = nA
		fA = H
		fB = i
		fC = f
		fD = cD
		fE = c
		fF = g
		fG = Q
		fH = d
		fI = K
		fJ = h
		fK = b2
		fL = e
		fM = j
		fN = F
		fO = U
		fP = J
		fQ = G
		fR = k
		goto bJ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bd = i8
	cE = base.B2i32(d-i8 <= 0)
	goto aJ
aK:
	if cE == 0 {
		goto dI
	}
	i9 = cE
	ja = b2
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bd - Q + 1
	nD = *(*int32)(unsafe.Add(a, _consts[27]))
	cF = nD
	cG = c + 48
	eq = i9
	er = ja
	goto aL
dI:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	ep = base.B2i32(aN == 58)
	if aN == 58 {
		es = bd
		b3 = H
		jb = aN
		et = ep
		goto aP
	}
	nC = base.B2i32(aN == 46)
	if aN == 46 {
		fS = bd
		jq = nC
		fT = i
		fU = f
		fV = aN
		bv = c
		fW = g
		b9 = Q
		fX = d
		fY = K
		fZ = h
		f0 = ep
		f1 = e
		f2 = j
		f3 = F
		f4 = U
		f5 = J
		f6 = G
		f7 = k
		goto bP
	}
	i9 = aN
	ja = ep
	goto dJ
aM:
	m.StepsLeft = b - 1
	Fn3887(m, cF, 16810941, cG)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		l = cF
		n = cG
		o = i
		p = f
		q = eq
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = er
		x = e
		y = j
		z = F
		A = U
		B = J
		C = G
		D = k
		E = 7
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cH = es + 1
	b4 = c + 172
	goto aR
aS:
	m.StepsLeft = b - 1
	nJ = Fn8200(m, cH, d, b4, 16843811)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		l = cH
		n = b3
		o = i
		p = f
		q = b4
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = et
		x = e
		y = j
		z = F
		A = U
		B = J
		C = G
		D = k
		E = 8
		goto a
	}
	ag = nJ
	goto aT
aU:
	nM = base.B2i32(64 <= uint32(ag))
	if 64 <= uint32(ag) {
		jr = nM
		f8 = b3
		f9 = i
		ga = f
		gb = b4
		gc = c
		gd = g
		ge = Q
		gf = d
		gg = K
		gh = h
		gi = ag
		gj = e
		gk = j
		gl = F
		gm = U
		gn = J
		gp = G
		gq = k
		goto bV
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	be = jc
	cI = base.B2i32(d-jc <= 0)
	goto aV
aW:
	if cI == 0 {
		goto dK
	}
	jd = cI
	je = F
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = be - Q + 1
	nP = *(*int32)(unsafe.Add(a, _consts[27]))
	cJ = nP
	cK = c + 80
	ev = jd
	ew = je
	goto aX
dK:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	eu = base.B2i32(aO == 58)
	if aO == 58 {
		ex = be
		aq = b3
		jf = aO
		ey = eu
		goto a1
	}
	nO = base.B2i32(aO == 46)
	if aO == 46 {
		gr = be
		js = nO
		gs = i
		gt = f
		gu = aO
		bw = c
		gv = g
		ca = Q
		gw = d
		gx = K
		gy = h
		gz = ag
		gA = e
		gB = j
		gC = eu
		gD = U
		gE = J
		gF = G
		gG = k
		goto b1
	}
	jd = aO
	je = eu
	goto dL
aY:
	m.StepsLeft = b - 1
	Fn3887(m, cJ, 16810964, cK)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		l = cJ
		n = cK
		o = i
		p = f
		q = ev
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = ag
		x = e
		y = j
		z = ew
		A = U
		B = J
		C = G
		D = k
		E = 9
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	cL = ex + 1
	aP = c + 172
	goto a3
a4:
	m.StepsLeft = b - 1
	nV = Fn8200(m, cL, d, aP, 16906490)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		l = cL
		n = aq
		o = i
		p = f
		q = aP
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = ag
		x = e
		y = j
		z = ey
		A = U
		B = J
		C = G
		D = k
		E = 10
		goto a
	}
	ao = nV
	goto a5
a6:
	nY = base.B2i32(64 <= uint32(ao))
	if 64 <= uint32(ao) {
		jt = nY
		gH = aq
		gI = i
		gJ = f
		gK = aP
		gL = c
		gM = g
		gN = Q
		gO = d
		gP = K
		gQ = h
		gR = ag
		gS = e
		gT = j
		gU = ao
		gV = U
		gW = J
		gX = G
		gY = k
		goto b7
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if d-b5 <= 0 {
		ar = b5
		ah = aq
		a5 = i
		aw = f
		aE = aP
		L = c
		X = g
		a6 = Q
		I = d
		P = K
		a7 = h
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if nZ != 46 {
		ar = b5
		ah = aq
		a5 = i
		aw = f
		aE = aP
		L = c
		X = g
		a6 = Q
		I = d
		P = K
		a7 = h
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ez
	aQ = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aQ
	n0 = base.B2i32(h == ez)
	if h == ez {
		cb = n0
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = K
		aX = h
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	b6 = d - aQ
	n1 = base.B2i32(b6 <= 0)
	if b6 <= 0 {
		cb = n1
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = b6
		aX = h
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	aR = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aQ))))
	if uint32((n2-58)&255) < 246 {
		goto dN
	}
	bf = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bf
	if uint32(h) <= uint32(bf) {
		eA = bf
		goto r
	}
	if bf < b6 {
		aR = bf
		goto dM
	}
	eA = bf
r:
	cM = eA
	cN = aQ
	cO = c + 172
	cP = 2
	bg = c + 168
	goto a7
dN:
	n3 = base.B2i32(aR == 0)
	if aR == 0 {
		cb = aR
		bx = aq
		aT = i
		aU = f
		aB = aQ
		at = c
		aV = g
		ax = Q
		aC = d
		aW = b6
		aX = n3
		aY = ag
		aD = e
		aZ = j
		a0 = ao
		a1 = U
		a2 = J
		a3 = G
		a4 = k
		goto e
	}
	eA = aR
	goto r
a8:
	m.StepsLeft = b - 1
	n5 = Fn3176(m, cN, cM, cO, bg, 10, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		l = cM
		n = aq
		o = i
		p = f
		q = cN
		r = c
		s = cO
		t = d
		u = cP
		v = bg
		w = ag
		x = e
		y = j
		z = ao
		A = U
		B = J
		C = G
		D = k
		E = 11
		goto a
	}
	aS = n5
	goto a9
ba:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+172))
	n8 = base.B2i32(aS == 2)
	if aS == 2 {
		ar = bh
		ah = aq
		a5 = i
		aw = f
		aE = aS
		L = c
		X = g
		a6 = n8
		I = d
		P = cP
		a7 = bg
		Y = ag
		V = e
		W = j
		Z = ao
		R = U
		aa = J
		ab = G
		S = k
		goto b
	}
	n9 = base.B2i32(uint32(d) <= uint32(bh))
	if uint32(d) <= uint32(bh) {
		eD = bh
		eE = i
		eF = n9
		goto s
	}
	jg = i + j
	cQ = bh
	eB = jg - bh
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	ji = base.B2i32(uint32(jh-58) < 4294967286)
	if uint32(jh-58) < 4294967286 {
		eD = cQ
		eE = eB
		eF = ji
		goto s
	}
	jj = 1
	jk = cQ + jj
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = jk
	eC = eB - jj
	if eC != 0 {
		cQ = jk
		eB = eC
		goto dO
	}
	eD = jg
	eE = eC
	eF = ji
s:
	ar = eD
	ah = aq
	a5 = eE
	aw = f
	aE = aS
	L = c
	X = g
	a6 = eF
	I = d
	P = aS
	a7 = bg
	Y = ag
	V = e
	W = j
	Z = ao
	R = U
	aa = J
	ab = G
	S = k
	goto b
bb:
	ob = *(*int32)(unsafe.Add(a, _consts[27]))
	c5 = ob
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3887(m, c5, 16860967, 0)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		l = c5
		n = cR
		o = cS
		p = f
		q = cT
		r = c
		s = cU
		t = cV
		u = cW
		v = cX
		w = cY
		x = e
		y = cZ
		z = c0
		A = c1
		B = c2
		C = c3
		D = c4
		E = 12
		goto a
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	og = *(*int32)(unsafe.Add(a, _consts[27]))
	c6 = og
	c7 = c + 128
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3887(m, c6, 16990870, c7)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		l = c6
		n = c7
		o = bi
		p = f
		q = bj
		r = c
		s = bk
		t = bl
		u = bm
		v = bn
		w = bo
		x = e
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		D = bu
		E = 13
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	ol = *(*int32)(unsafe.Add(a, _consts[27]))
	c8 = ol
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn3887(m, c8, 16990870, c)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		l = c8
		n = eH
		o = eI
		p = f
		q = eJ
		r = c
		s = eK
		t = eL
		u = eM
		v = eN
		w = eO
		x = e
		y = eP
		z = eQ
		A = eR
		B = eS
		C = eT
		D = eU
		E = 14
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	oq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oq - c9
	or = *(*int32)(unsafe.Add(a, _consts[27]))
	da = or
	db = c + 16
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3887(m, da, 16811022, db)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		l = da
		n = db
		o = eV
		p = f
		q = eW
		r = c
		s = eX
		t = eY
		u = eZ
		v = e0
		w = e1
		x = e
		y = e2
		z = e3
		A = e4
		B = e5
		C = e6
		D = e7
		E = 15
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	ow = *(*int32)(unsafe.Add(a, _consts[27]))
	dc = ow
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn3887(m, dc, 16882588, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		l = dc
		n = e8
		o = e9
		p = f
		q = fa
		r = c
		s = fb
		t = fc
		u = fd
		v = fe
		w = ff
		x = e
		y = fg
		z = fh
		A = fi
		B = fj
		C = fk
		D = fl
		E = 16
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	oB = *(*int32)(unsafe.Add(a, _consts[27]))
	dd = oB
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3887(m, dd, 16882355, 0)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		l = dd
		n = fm
		o = fn
		p = f
		q = fo
		r = c
		s = fp
		t = fq
		u = fr
		v = fs
		w = ft
		x = e
		y = fu
		z = fv
		A = fw
		B = fx
		C = fy
		D = fz
		E = 17
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	oG = *(*int32)(unsafe.Add(a, _consts[27]))
	de = oG
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3887(m, de, 16882570, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		l = de
		n = fA
		o = fB
		p = fC
		q = fD
		r = fE
		s = fG
		t = fH
		u = fI
		v = fJ
		w = fK
		x = fL
		y = fM
		z = fN
		A = fO
		B = fP
		C = fQ
		D = fR
		E = 18
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(bv)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = fS - b9 + 1
	oL = *(*int32)(unsafe.Add(a, _consts[27]))
	df = oL
	dg = bv - -64
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3887(m, df, 16811122, dg)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		l = df
		n = dg
		o = fT
		p = fU
		q = fV
		r = bv
		s = b9
		t = fX
		u = fY
		v = fZ
		w = f0
		x = f1
		y = f2
		z = f3
		A = f4
		B = f5
		C = f6
		D = f7
		E = 19
		goto a
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	oQ = *(*int32)(unsafe.Add(a, _consts[27]))
	dh = oQ
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3887(m, dh, 16882605, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		l = dh
		n = f8
		o = f9
		p = ga
		q = gb
		r = gc
		s = ge
		t = gf
		u = gg
		v = gh
		w = gi
		x = gj
		y = gk
		z = gl
		A = gm
		B = gn
		C = gp
		D = gq
		E = 20
		goto a
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(bw)+100)) = ca
	*(*int32)(unsafe.Add(a, uint32(bw)+96)) = gr - ca + 1
	oV = *(*int32)(unsafe.Add(a, _consts[27]))
	di = oV
	dj = bw + 96
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn3887(m, di, 16811159, dj)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		l = di
		n = dj
		o = gs
		p = gt
		q = gu
		r = bw
		s = ca
		t = gw
		u = gx
		v = gy
		w = gz
		x = gA
		y = gB
		z = gC
		A = gD
		B = gE
		C = gF
		D = gG
		E = 21
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	o0 = *(*int32)(unsafe.Add(a, _consts[27]))
	dk = o0
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn3887(m, dk, 16882668, 0)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		l = dk
		n = gH
		o = gI
		p = gJ
		q = gK
		r = gL
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = gS
		y = gT
		z = gU
		A = gV
		B = gW
		C = gX
		D = gY
		E = 22
		goto a
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	ju = 0
	o5 = m.G1
	if o5 == 2 {
		goto dP
	}
	dl = aD
	jw = ju
dQ:
	pc = m.G1
	if pc != 0 {
		goto dR
	}
	gZ = 0
dS:
	pd = m.G1
	pe = m.G1
	if pe == 2 {
		goto dT
	}
	jx = ju
dU:
	if base.B2i32(pd == 0)|base.B2i32(jx == 0) != 0 {
		goto dV
	}
	g0 = dl
dW:
	pn = m.G1
	if pn == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pz = m.G1
	if pz == 1 {
		l = cb
		n = bx
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 23
		goto a
	}
	dm = jA
	goto ce
dY:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = 0
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = dl
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = gZ
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 8
	jA = 0
	goto t
dP:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 8
	o9 = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = *(*int32)(unsafe.Add(a, uint32(jv)))
	pb = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	dl = pa
	jw = pb
	goto dQ
dR:
	gZ = jw
	goto dS
dT:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	jx = pk
	goto dU
dV:
	m.StepsLeft = b - 1
	pl = Fn3462(m, dl)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		goto dY
	}
	g0 = pl
	goto dW
dX:
	if g0 < 0 {
		g1 = gZ
		goto u
	}
	jy = g0 & 16777215
	po = *(*int32)(unsafe.Add(a, _consts[31]))
	if po <= jy {
		g1 = 0
		goto u
	}
	pp = *(*int32)(unsafe.Add(a, uint32(jy<<4)+uint32(_consts[32])))
	g1 = pp
u:
	jA = g1
	goto t
cf:
	m.StepsLeft = b - 1
	pB = Fn3503(m, aB, aC, dm)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		l = dm
		n = bx
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 24
		goto a
	}
	dn = pB
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(at)+116)) = ax
	pE = *(*int32)(unsafe.Add(a, uint32(at)+172))
	jB = 0
	if jB < dn {
		goto dZ
	}
	jC = jB
d0:
	*(*int32)(unsafe.Add(a, uint32(at)+112)) = pE + (jC - ax)
	pF = *(*int32)(unsafe.Add(a, _consts[27]))
	do = pF
	dp = at + 112
	goto ci
dZ:
	jC = dn
	goto d0
cj:
	m.StepsLeft = b - 1
	Fn3887(m, do, 16810987, dp)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		l = do
		n = dp
		o = aT
		p = aU
		q = aB
		r = at
		s = ax
		t = aC
		u = aW
		v = aX
		w = aY
		x = aD
		y = aZ
		z = a0
		A = a1
		B = a2
		C = a3
		D = a4
		E = 25
		goto a
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	jD = -1
	ar = by
	ah = bz
	a5 = bA
	aw = bB
	aE = bC
	L = bD
	X = bE
	a6 = bF
	I = bG
	P = bH
	a7 = bI
	Y = jD
	V = bJ
	W = bK
	Z = jD
	R = bL
	aa = bM
	ab = bN
	S = bO
	goto b
cn:
	g5 = -1
	ar = dq
	ah = dr
	a5 = ds
	aw = dt
	aE = du
	L = dv
	X = dw
	a6 = dx
	I = dy
	P = dz
	a7 = dA
	Y = g5
	V = dB
	W = dC
	Z = g5
	R = dD
	aa = g5
	ab = dE
	S = dF
	goto b
co:
	dG = -1
	jE = dG
	jF = dG
	jG = dG
	jH = dG
	goto cp
cq:
	if uint32(I) <= uint32(ar) {
		aF = ar
		hq = aE
		hr = ar
		goto v
	}
	ce = ar
	jI = I - ar
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	if dH == 32 {
		goto w
	}
	if 4294967291 <= uint32(dH-14) {
		goto w
	}
	aF = ce
	hq = dH
	hr = ce
v:
	if uint32(I) <= uint32(aF) {
		goto d2
	}
	jL = I - aF
	a8 = aF
	jM = jL
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if cf == 32 {
		goto d4
	}
	if 4294967290 < uint32(cf-14) {
		goto d5
	}
	jN = 1
	hs = a8 + jN
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hs
	jO = jM - jN
	if jO != 0 {
		a8 = hs
		jM = jO
		goto d3
	}
	cg = hs
	dI = cf
	dJ = jL + aF
f:
	dK = cg
	dL = base.B2i32(uint32(I) <= uint32(cg))
	ht = dI
	ai = dJ
	ad = hr
	goto cr
d6:
	aF = hp
	hq = dH
	hr = I
	goto v
w:
	jJ = 1
	hp = ce + jJ
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hp
	jK = jI - jJ
	if jK != 0 {
		ce = hp
		jI = jK
		goto d1
	}
	goto d6
d2:
	cg = aF
	dI = hq
	dJ = aF
	goto f
d4:
	cg = a8
	dI = cf
	dJ = a8
	goto f
d5:
	cg = a8
	dI = cf
	dJ = a8
	goto f
cs:
	if dL == 0 {
		goto d7
	}
	jR = dL
	jS = ht
d8:
	dO = base.B2i32(uint32(ai) <= uint32(ad))
	hw = jR
	au = jS
	goto ct
d7:
	dM = dK
	hu = I - dK
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	if base.B2i32(dN != 32)&base.B2i32(uint32(dN-14) < 4294967291) != 0 {
		hM = dM
		bP = hu
		bQ = aw
		bR = dN
		goto cT
	}
	jP = 1
	jQ = dM + jP
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = jQ
	hv = hu - jP
	if hv != 0 {
		dM = jQ
		hu = hv
		goto d9
	}
	jR = hv
	jS = dN
	goto d8
cu:
	if dO != 0 {
		jY = dO
		hC = hw
		hD = aw
		goto cz
	}
	ch = ad - W
	ci = ai - ad
	goto cv
cw:
	pQ = m.G1
	if pQ == 2 {
		goto ea
	}
	dP = V
	hy = ch
	dQ = ci
eb:
	pY = m.G1
	if pY == 2 {
		goto ec
	}
	hz = 0
ed:
	p5 = m.G1
	jT = 0
	if base.B2i32(p5 == jT)|base.B2i32(hz == jT) != 0 {
		goto ee
	}
	dR = dQ
ef:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(hz == 1) != 0 {
		goto eg
	}
eh:
	qa = m.G1
	if qa == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qk = m.G1
	if qk == 1 {
		l = ch
		n = ah
		o = ci
		p = aw
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 26
		goto a
	}
	hB = jX
	goto cx
ea:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 12
	pU = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(pU)))
	pV = *(*int32)(unsafe.Add(a, uint32(hx)))
	pW = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	dP = pV
	hy = pW
	dQ = pX
	goto eb
y:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = jW
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dP
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(hA)+8)) = jV
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 12
	jX = 0
	goto x
ec:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 4
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	hz = p4
	goto ed
ee:
	m.StepsLeft = b - 1
	p6 = Fn7512(m, dP, hy, dQ)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		jV = dQ
		jW = 0
		goto y
	}
	dR = p6
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn7498(m, dR, dP)
	a = m.M
	b = m.StepsLeft
	jU = 1
	p9 = m.G1
	if p9 == jU {
		jV = dR
		jW = jU
		goto y
	}
	goto eh
ei:
	jX = dR
	goto x
cA:
	jZ = base.B2i32(R == -1)
	if R == -1 {
		kI = jZ
		hZ = ah
		h0 = hC
		h1 = hD
		h2 = au
		h3 = L
		goto c7
	}
	j0 = jZ
	goto cB
cC:
	qo = base.B2i32(P == 2)
	if P == 2 {
		h4 = qo
		h5 = ah
		h6 = hE
		h7 = ay
		h8 = au
		d7 = L
		h9 = X
		ia = ai
		ib = I
		ic = P
		id = ad
		ie = Y
		ig = V
		ih = W
		ii = Z
		ij = R
		ik = aa
		il = ab
		d8 = S
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(L)+168))
	dS = j2
	az = base.B2i32(8 < uint32(j2))
	goto cD
cE:
	if az != 0 {
		cj = dS
		goto cL
	}
	dT = 9 - dS
	goto cF
cG:
	qr = m.G1
	if qr == 2 {
		goto ej
	}
	dU = 10
	hF = dT
ek:
	qy = m.G1
	qz = m.G1
	if qz == 2 {
		goto el
	}
	j4 = 0
em:
	if base.B2i32(qy == 0)|base.B2i32(j4 == 0) != 0 {
		goto en
	}
	j5 = dU
eo:
	qI = m.G1
	if qI == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qS = m.G1
	if qS == 1 {
		l = dT
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 27
		goto a
	}
	dV = j7
	goto cH
ej:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 8
	qv = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(qv)))
	qw = *(*int32)(unsafe.Add(a, uint32(j3)))
	qx = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	dU = qw
	hF = qx
	goto ek
eq:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = dU
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = hF
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	j7 = 0
	goto z
el:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 4
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	j4 = qF
	goto em
en:
	m.StepsLeft = b - 1
	qG = Fn5800(m, dU, hF)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		goto eq
	}
	j5 = qG
	goto eo
ep:
	j7 = j5
	goto z
cI:
	m.StepsLeft = b - 1
	qU = Fn5804(m, P, dV)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		l = dV
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 28
		goto a
	}
	hG = qU
	goto cJ
cM:
	if cj != 9 {
		dW = cj - 9
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	im = cj
	d9 = ah
	in = az
	ea = ay
	io = au
	aj = L
	ip = X
	iq = ai
	ir = I
	eb = P
	is = ad
	cn = Y
	it = V
	iu = W
	co = Z
	cp = R
	cq = aa
	cr = ab
	iv = S
	goto n
cO:
	qZ = m.G1
	if qZ == 2 {
		goto er
	}
	dX = 10
	hH = dW
es:
	q6 = m.G1
	q7 = m.G1
	if q7 == 2 {
		goto et
	}
	j9 = 0
eu:
	if base.B2i32(q6 == 0)|base.B2i32(j9 == 0) != 0 {
		goto ev
	}
	ka = dX
ew:
	rg = m.G1
	if rg == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rq = m.G1
	if rq == 1 {
		l = dW
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 29
		goto a
	}
	dY = kc
	goto cP
er:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 8
	q3 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(j8)))
	q5 = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	dX = q4
	hH = q5
	goto es
ey:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = 0
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = dX
	*(*int32)(unsafe.Add(a, uint32(kb)+4)) = hH
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 8
	kc = 0
	goto A
et:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	j9 = rd
	goto eu
ev:
	m.StepsLeft = b - 1
	re = Fn5800(m, dX, hH)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto ey
	}
	ka = re
	goto ew
ex:
	kc = ka
	goto A
cQ:
	kd = 0
	rs = m.G1
	if rs == 2 {
		goto ez
	}
	dZ = P
	hJ = dY
	ke = kd
eA:
	rA = m.G1
	if rA == 2 {
		goto eB
	}
	kf = kd
eC:
	rH = m.G1
	if rH == 0 {
		goto eD
	}
	hK = ke
eE:
	rJ = m.G1
	kg = 0
	if base.B2i32(rJ == kg)|base.B2i32(kf == kg) != 0 {
		goto eF
	}
	kh = dZ
eG:
	rM = m.G1
	if rM == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rW = m.G1
	if rW == 1 {
		l = dY
		n = ah
		o = az
		p = ay
		q = au
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 30
		goto a
	}
	kj = ki
	goto cR
ez:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 12
	rw = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(hI)))
	ry = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	dZ = rx
	hJ = ry
	ke = rz
	goto eA
eI:
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = 0
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR + 4
	rS = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = dZ
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = hJ
	*(*int32)(unsafe.Add(a, uint32(hL)+8)) = hK
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV + 12
	ki = 0
	goto B
eB:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	kf = rG
	goto eC
eD:
	rI = *(*int32)(unsafe.Add(a, _consts[53]))
	hK = rI
	goto eE
eF:
	m.StepsLeft = b - 1
	rK = Fn6761(m, hK, dZ, hJ)
	a = m.M
	b = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		goto eI
	}
	kh = rK
	goto eG
eH:
	ki = kh
	goto B
cS:
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	if ck == 2 {
		goto eJ
	}
	kk = ck
eK:
	im = ck
	d9 = ah
	in = az
	ea = ay
	io = au
	aj = L
	ip = X
	iq = ai
	ir = I
	eb = kk
	is = ad
	cn = Y
	it = V
	iu = W
	co = Z
	cp = R
	cq = aa
	cr = ab
	iv = S
	goto n
eJ:
	kk = 1
	goto eK
cU:
	rZ = m.G1
	if rZ == 2 {
		goto eL
	}
	hN = 0
eM:
	r6 = m.G1
	r7 = m.G1
	if r7 == 2 {
		goto eN
	}
	kl = 0
eO:
	if base.B2i32(r6 == 0)|base.B2i32(kl == 0) != 0 {
		goto eP
	}
	kt = hN
eQ:
	sJ = m.G1
	if sJ == 0 {
		kv = kt
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sU = m.G1
	if sU == 1 {
		l = hM
		n = ah
		o = bP
		p = bQ
		q = bR
		r = L
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 31
		goto a
	}
	bS = kv
	goto cV
eL:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	hN = r5
	goto eM
eR:
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = 0
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	ku = 4
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO + ku
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = hN
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + ku
	kv = 0
	goto C
eN:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	kl = sd
	goto eO
eP:
	km = 0
	se = m.G1
	if se == 2 {
		goto eS
	}
	d0 = 16985098
	hP = 16
	kn = km
eT:
	sm = m.G1
	if sm == 2 {
		goto eU
	}
	ko = km
eV:
	st = m.G1
	if st == 0 {
		goto eW
	}
	hQ = kn
eX:
	sv = m.G1
	kp = 0
	if base.B2i32(sv == kp)|base.B2i32(ko == kp) != 0 {
		goto eY
	}
	kr = d0
eZ:
	sy = m.G1
	if sy == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sI = m.G1
	if sI == 1 {
		goto eR
	}
	kt = ks
	goto eQ
eS:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 12
	si = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = *(*int32)(unsafe.Add(a, uint32(hO)))
	sk = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	d0 = sj
	hP = sk
	kn = sl
	goto eT
e1:
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = kq
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 4
	sE = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = d0
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(hR)+8)) = hQ
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 12
	ks = 0
	goto D
eU:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 4
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	ko = ss
	goto eV
eW:
	su = *(*int32)(unsafe.Add(a, _consts[8]))
	hQ = su
	goto eX
eY:
	kq = 0
	m.StepsLeft = b - 1
	sw = Fn7442(m, hQ, d0, hP, kq)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		goto e1
	}
	kr = sw
	goto eZ
e0:
	ks = kr
	goto D
cW:
	kw = *(*int32)(unsafe.Add(a, uint32(L)+172))
	d1 = I - kw
	bT = kw
	goto cX
cY:
	m.StepsLeft = b - 1
	sX = Fn7455(m, bS, bT, d1)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		l = bS
		n = d1
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 32
		goto a
	}
	kx = sX
	goto cZ
c0:
	s0 = *(*int32)(unsafe.Add(a, _consts[27]))
	cl = s0
	goto c1
c2:
	ky = 0
	s2 = m.G1
	if s2 == 2 {
		goto e2
	}
	hT = cl
	hU = bS
	kz = ky
e3:
	ta = m.G1
	if ta == 2 {
		goto e4
	}
	hV = ky
e5:
	th = m.G1
	if th == 0 {
		goto e6
	}
	d2 = hU
	d3 = kz
e7:
	tk = m.G1
	kA = 0
	if base.B2i32(tk == kA)|base.B2i32(hV == kA) != 0 {
		goto e8
	}
	kB = d2
e9:
	tn = m.G1
	if tn != 0 {
		goto fa
	}
	d4 = d3 + 8
fb:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(hV == 1) != 0 {
		goto fc
	}
	kC = d4
fd:
	tr = m.G1
	if tr == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tB = m.G1
	if tB == 1 {
		l = bS
		n = cl
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 33
		goto a
	}
	d5 = kF
	goto c3
e2:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 12
	s6 = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(s6)))
	s7 = *(*int32)(unsafe.Add(a, uint32(hS)))
	s8 = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	hT = s7
	hU = s9
	kz = s8
	goto e3
F:
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = kE
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 4
	tx = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hT
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = kD
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = d3
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 12
	kF = 0
	goto E
e4:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 4
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	hV = tg
	goto e5
e6:
	ti = m.G0
	cm = ti - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = hU
	tj = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = tj
	d2 = cm + 8
	d3 = cm
	goto e7
e8:
	m.StepsLeft = b - 1
	tl = Fn7496(m, d2)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		kD = d2
		kE = 0
		goto F
	}
	kB = tl
	goto e9
fa:
	d4 = kB
	goto fb
fc:
	hW = 1
	m.StepsLeft = b - 1
	tp = Fn5978(m, hW, d4, hT)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == hW {
		kD = d4
		kE = hW
		goto F
	}
	kC = tp
	goto fd
fe:
	m.G0 = d3 + 16
	kF = kC
	goto E
c4:
	tD = m.G1
	if tD == 2 {
		goto ff
	}
	hY = d5
fg:
	tK = m.G1
	tL = m.G1
	if tL == 2 {
		goto fh
	}
	kG = 0
fi:
	if base.B2i32(tK == 0)|base.B2i32(kG == 0) != 0 {
		goto fj
	}
fk:
	tT = m.G1
	if tT == 0 {
		goto fl
	}
fm:
	t4 = m.G1
	if t4 == 1 {
		l = d5
		n = cl
		o = bP
		p = bQ
		q = bR
		r = bT
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 34
		goto a
	}
	goto c5
ff:
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG - 4
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	hY = tJ
	goto fg
fn:
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = 0
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	kH = 4
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY + kH
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = hY
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + kH
	goto fm
fh:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 4
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	kG = tR
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn4028(m, hY, 6, 10)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		goto fn
	}
	goto fk
fl:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	t7 = *(*int32)(unsafe.Add(a, _consts[27]))
	d6 = t7
	goto c9
da:
	m.StepsLeft = b - 1
	Fn3887(m, d6, 16841347, 0)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		l = d6
		n = hZ
		o = h0
		p = h1
		q = h2
		r = h3
		s = ai
		t = I
		u = P
		v = ad
		w = Y
		x = V
		y = W
		z = Z
		A = R
		B = aa
		C = ab
		D = S
		E = 35
		goto a
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(d7)+144)) = d8
	kJ = 1
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(aj)+148)) = eb
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+152)) = ec
	ud = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(aj)+156)) = ud
	*(*uint16)(unsafe.Add(a, uint32(aj)+166)) = uint16(ec)
	if ec < co {
		goto fo
	}
	kK = ec
fp:
	ue = kK&63 | 448
	*(*uint16)(unsafe.Add(a, uint32(aj)+164)) = uint16(ue)
	kL = 0
	if kL < cp {
		goto fq
	}
	kM = kL
fr:
	kN = 0
	if kN < cn {
		goto fs
	}
	kO = kN
ft:
	if cq < 0 {
		goto fu
	}
	kP = cq << 13 & 253952
fv:
	if cr < 0 {
		goto fw
	}
	kQ = cr << 9 & 7680
fx:
	*(*int32)(unsafe.Add(a, uint32(aj)+160)) = kM<<18&8126464 | (kO<<23&528482304 | (kP | kQ))
	us = *(*int64)(unsafe.Add(a, uint32(aj)+144))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(aj)+152))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(aj)+160))
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = uu
	ed = aj + 24
	goto dg
fo:
	kK = co
	goto fp
fq:
	kM = cp
	goto fr
fs:
	kO = cn
	goto ft
fu:
	kP = 8192
	goto fv
fw:
	kQ = 512
	goto fx
dh:
	m.StepsLeft = b - 1
	ug = Fn8201(m, d9, ed, ea)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		l = ed
		n = d9
		o = in
		p = ea
		q = io
		r = aj
		s = iq
		t = ir
		u = eb
		v = is
		w = cn
		x = it
		y = iu
		z = co
		A = cp
		B = cq
		C = cr
		D = iv
		E = 36
		goto a
	}
	kR = ug
	goto di
U:
	m.G0 = kT + 176
	m.StepsLeft = b
	return kS
}
func Fn9235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, nM, nN, nO, nP, nQ, h, nR, nS, nT, nU, nV, nW, nX, nY, nZ int32
	var n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of int32
	var g, cx, r, cy, p, d, iF, bO, aT, iG, aU, iH, be, iI, aV, aW int32
	var aX, bP, aY, aZ, a0, bQ, cz, a1, a2, og, oh, oi, oj, ok, ol, om int32
	var k, on, iJ, iK, dG, iL, iM, dH, l, dI, c, n, e, oo, iN, cA int32
	var dJ, bf, iO, iP, dK, bR, dL, cB, iQ, iR, dM, dN, iS, iT, iU, iV int32
	var dO, iW, iX, iY, dP, iZ, i0, i1, dQ, dR, i2, op, i3, an, cC, o int32
	var oq, cD, i4, i5, cE, i6, bg, dS, or, i7, i8, i9, ja, jb, jc, jd int32
	var je, ao, jf, jg, a3, bS, bT, bU, bV, jh, bh, bW, ji, jj, cF, a4 int32
	var bi, jk, dT, cG, cH, os, jl, dU, ot, jm, bX, bY, cI, bj, ou, jn int32
	var ov, ow, cJ, a5, bk, dV, jo, dW, bZ, cK, jp, ox, jq, jr, js, jt int32
	var ju, cL, dX, jv, dY, oy, dZ, d0, bl, d1, cM, b0, jw, oz, oA, jx int32
	var bm, bn, bo, bp, bq, jy, jz, jA, cN, jB, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, oB, ed, s, t, ee, b1, b2, jC, cO, b3, ef int32
	var eg, cP, eh, ei, b4, ej, x, y, oC, f, oD, jD, oE, oF, jE, ek int32
	var jF, cQ, br, ag, ah, q, u, v, oG, oH, oI, ai, oJ, A, jG, el int32
	var em, cR, b5, cS, jH, oK, jI, jJ, jK, jL, jM, jN, cT, en, eo, ep int32
	var oL, eq, er, es, et, b6, b7, oM, jO, jP, oN, jQ, cU, cV, cW, ap int32
	var oO, ae, jR, eu, ev, ew, b8, cX, jS, oP, jT, jU, jV, jW, jX, jY int32
	var cY, ex, jZ, ey, ez, oQ, eA, eB, eC, cZ, eD, b9, ca, oR, j0, j1 int32
	var oS, j2, cb, cc, cd, eE, j3, c0, oT, c1, eF, aq, eG, eH, eI, B int32
	var a6, ar, af, aj, as, a7, oU, oV, oW, ce, c2, j4, oX, j5, j6, c3 int32
	var j7, j8, eJ, eK, j9, cf, ka, kb, c4, cg, kc, kd, eL, eM, ke, ch int32
	var c5, kf, oY, kg, kh, ki, kj, kk, kl, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, oZ int32
	var km, o0, o1, o2, o3, o4, o5, o6, kn, o7, o8, o9, pa, pb, pc, pd int32
	var ko, pe, pf, bs, e9, pg, kp, ph, pi, pj, pk, pl, pm, pn, po, kq int32
	var pp, pq, pr, ps, pt, pu, pv, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, pw, kr, px, py int32
	var pz, pA, pB, pC, pD, ks, pE, pF, pG, pH, pI, pJ, pK, kt, pL, pM int32
	var bt, fv, pN, ku, pO, pP, pQ, pR, pS, pT, pU, pV, kv, pW, pX, pY int32
	var pZ, p0, p1, p2, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, p3, kw int32
	var p4, p5, p6, p7, p8, p9, qa, kx, qb, qc, qd, qe, qf, qg, qh, ky int32
	var qi, qj, bu, fW, qk, kz, ql, qm, qn, qo, qp, qq, qr, qs, kA, qt int32
	var qu, qv, qw, qx, qy, qz, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var qA, kB, qB, qC, qD, qE, qF, qG, qH, kC, qI, qJ, qK, qL, qM, qN int32
	var qO, kD, qP, qQ, bv, gn, qR, kE, qS, qT, qU, qV, qW, qX, qY, qZ int32
	var kF, q0, q1, q2, q3, q4, q5, q6, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, q7, kG, q8, q9, ra, rb, rc, rd, re, kH, rf, rg, rh, ri int32
	var rj, rk, rl, kI, rm, rn, bw, gP, ro, kJ, rp, rq, rr, rs, rt, ru int32
	var rv, rw, kK, rx, ry, rz, rA, rB, rC, rD, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, rE, kL, rF, rG, rH, rI, rJ, rK, rL, kM, rM, rN int32
	var rO, rP, rQ, rR, rS, kN, rT, rU, bx, hg, rV, kO, rW, rX, rY, rZ int32
	var r0, r1, r2, r3, kP, r4, r5, r6, r7, r8, r9, sa, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, c6, ht, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, sb, kQ, kR, kS, kT, kU, kV, kW, hG, kX int32
	var kY, kZ, hH, k0, k1, k2, k3, k4, k5, k6, k7, hI, k8, k9, la, lb int32
	var lc, sc, hJ, hK, sd, ld, le, lf, c7, hL, c8, c9, da, db, dc, hM int32
	var ci, cj, dd, ck, de, cl, df, a8, a9, dg, dh, cm, di, dj, dk, dl int32
	var dm, dn, se, lg, cn, lh, li, do, co, lj, lk, hN, hO, hP, ll, lm int32
	var ln, at, lo, dp, dq, dr, by, lp, lq, lr, hQ, z, ak, hR, cp, ls int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, sf, hS, lt, lu, lv int32
	var ba, cq, hT, hU, hV, hW, sg, lw, lx, hX, ly, lz, hY, bK, hZ, bb int32
	var bc, h0, h1, cr, ds, lA, sh, lB, lC, lD, lE, lF, lG, h2, lH, lI int32
	var lJ, h3, h4, si, cs, h5, dt, bL, ct, bd, cu, cv, lK, lL, lM, lN int32
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, au, av, aw, ax int32
	var ay, al, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, am, aQ, aR, sj, l6, l7, l8, l9, ma, mb, mc, md, me int32
	var mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int32
	var mv, sk, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, sl, mW, sm, sn int32
	var so, sp, sq, sr, ss, mX, st, su, sv, sw, sx, sy, sz, mY, sA, sB int32
	var bM, h6, sC, mZ, sD, sE, sF, sG, sH, sI, sJ, sK, m0, sL, sM, sN int32
	var sO, sP, sQ, sR, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, sS, sT int32
	var sU, sV, sW, sX, i, sY, sZ, s0 int32
	var h7, s1, w, h8, du, m1, h9, s2, s3, ia, m2, m3, ib, ic, m4, id int64
	var dv, m5, m6, m7, s4, ie, m8, m9, na, s5, s6, ig, nb, s7, s8, s9 int64
	var ih, nc, ta, nd, ne, tb, tc, ii, nf, td, te, dw, ng, nh, tf, tg int64
	var ij, ni, th, ti, tj, ik, nj, tk, nk, nl, tl, tm, il, nm, tn, to int64
	var dx, nn, no, tp, tq, im, np, tr, ts, tt, in, nq, tu, nr, ns, tv int64
	var tw, io, nt, tx, ty, dy, nu, dz, tz, ip, nv, tA, cw, tB, dA, nw int64
	var tC, iq, nx, dB, tD, ir, ny, tE, dC, tF, is, nz, tG, nA, it, iu int64
	var iv, iw, ix, iy, iz, iA, dD, tH, dE, nB, tI, nC, dF, bN, nD, nE int64
	var tJ, tK, iB, nF, tL, tM, tN, iC, nG, tO, nH, nI, tP, tQ, iD, nJ int64
	var tR, tS, iE, aS, nK, nL, ad int64
	_, _, _, _, _, _, _ = ph, pO, ql, qS, rp, rW, sD
	j = 0
	h7 = 0
	nM = m.G1
	if nM == 2 {
		goto g
	}
	g = l0
	cx = l1
	r = l2
	cy = l3
	p = l4
	d = l5
	iF = j
	bO = j
	aT = j
	iG = j
	aU = j
	iH = j
	be = j
	iI = j
	aV = j
	aW = j
	aX = j
	bP = j
	aY = j
	aZ = j
	a0 = j
	bQ = j
	cz = j
	a1 = j
	a2 = j
	w = h7
h:
	og = m.G1
	if og == 2 {
		goto i
	}
	k = j
j:
	on = m.G1
	if on == 0 {
		goto k
	}
	dH = cx
	l = cy
	dI = iF
	c = iG
	n = iH
	e = iI
l:
	oo = m.G1
	if oo == 0 {
		goto m
	}
	an = dH
	cC = dI
	o = cz
n:
	oq = m.G1
	if oq == 0 {
		goto o
	}
	ja = an
	jb = r
	jc = p
	jd = cC
	je = bO
	ao = aU
	jf = be
	jg = aV
	a3 = bP
	bS = a0
	bT = bQ
	bU = a1
	bV = a2
p:
	jh = ja
	bh = jb
	bW = jc
	ji = jd
	jj = je
	cF = aT
	a4 = jf
	bi = jg
	jk = aW
	dT = aX
	cG = aY
	cH = aZ
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = m.G1
	if os == 0 {
		goto r
	}
	bX = jh
	bY = ji
	cI = jj
	bj = jk
s:
	ou = m.G1
	jn = 0
	if base.B2i32(ou == jn)|base.B2i32(k == jn) != 0 {
		goto t
	}
u:
	ow = m.G1
	if ow == 0 {
		goto v
	}
	d2 = bX
	d3 = bh
	d4 = bW
	d5 = bY
	d6 = cI
	d7 = cF
	d8 = a4
	d9 = bi
	ea = dT
	eb = cG
	ec = cH
w:
	oB = m.G1
	if oB == 0 {
		au = g
		av = d2
		aw = d3
		ax = l
		ay = d4
		al = d
		az = d5
		aA = d6
		aB = d7
		aC = c
		aD = ao
		aE = n
		aF = d8
		aG = e
		aH = d9
		aI = bj
		aJ = ea
		aK = a3
		aL = k
		aM = eb
		aN = ec
		aO = bS
		aP = bT
		am = o
		aQ = bU
		aR = bV
		aS = w
		goto b
	}
	ed = d2
	s = d3
	t = d4
	ee = d5
	b1 = d6
	b2 = d7
	jC = ao
	cO = d8
	b3 = d9
	ef = bj
	eg = ea
	cP = a3
	eh = eb
	ei = ec
	b4 = bS
	ej = bT
	x = bU
	y = bV
x:
	oC = m.G1
	if oC != 0 {
		goto y
	}
	f = int32(uint32(c) >> 1)
z:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
B:
	oF = m.G1
	if oF == 0 {
		goto C
	}
	cQ = ed
	br = ee
	ag = ef
	ah = eg
	q = eh
	u = ei
	v = ej
D:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
F:
	oI = m.G1
	if oI == 0 {
		goto G
	}
	eF = cQ
	aq = l
	eG = br
	eH = b1
	eI = b2
	B = n
	a6 = cO
	ar = b3
	af = ag
	aj = ah
	as = cP
	a7 = b4
H:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
J:
	oW = m.G1
	if oW == 0 {
		goto K
	}
	eO = eF
	eP = s
	eQ = aq
	eR = t
	eS = eG
	eT = eH
	eU = eI
	eV = f
	eW = B
	eX = a6
	eY = ar
	eZ = af
	e0 = aj
	e1 = as
	e2 = q
	e3 = u
	e4 = a7
	e5 = v
	e6 = o
	e7 = x
	e8 = y
	it = w
L:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
N:
	pv = m.G1
	if pv == 0 {
		goto O
	}
	fa = eO
	fb = eP
	fc = eQ
	fd = eR
	fe = eS
	ff = eT
	fg = eU
	fh = eV
	fi = eW
	fj = eX
	fk = eY
	fl = eZ
	fm = e0
	fn = e1
	fo = e2
	fp = e3
	fq = e4
	fr = e5
	fs = e6
	ft = e7
	fu = e8
	iu = it
P:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	p2 = m.G1
	if p2 == 0 {
		goto S
	}
	fw = g
	fx = fa
	fy = fb
	fz = fc
	fA = fd
	fB = d
	fC = fe
	fD = ff
	fE = fg
	fF = c
	fG = fh
	fH = fi
	fI = fj
	fJ = e
	fK = fk
	fL = fl
	fM = fm
	fN = fn
	fO = k
	fP = fo
	fQ = fp
	fR = fq
	fS = fr
	fT = fs
	fU = ft
	fV = fu
	iv = iu
T:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(fO == 6) != 0 {
		goto U
	}
V:
	qz = m.G1
	if qz == 0 {
		goto W
	}
	fX = fw
	fY = fx
	fZ = fy
	f0 = fz
	f1 = fA
	f2 = fB
	f3 = fC
	f4 = fD
	f5 = fE
	f6 = fF
	f7 = fG
	f8 = fH
	f9 = fI
	ga = fJ
	gb = fK
	gc = fL
	gd = fM
	ge = fN
	gf = fO
	gg = fP
	gh = fQ
	gi = fR
	gj = fS
	gk = fT
	gl = fU
	gm = fV
	iw = iv
X:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(gf == 7) != 0 {
		goto Y
	}
Z:
	q6 = m.G1
	if q6 == 0 {
		goto aa
	}
	gp = fX
	gq = fY
	gr = fZ
	gs = f0
	gt = f1
	gu = f2
	gv = f3
	gw = f4
	gx = f5
	gy = f6
	gz = f7
	gA = f8
	gB = f9
	gC = ga
	gD = gb
	gE = gc
	gF = gd
	gG = ge
	gH = gf
	gI = gg
	gJ = gh
	gK = gi
	gL = gj
	gM = gk
	gN = gl
	gO = gm
	ix = iw
ab:
	q7 = m.G1
	if base.B2i32(q7 == 0)|base.B2i32(gH == 8) != 0 {
		goto ac
	}
ad:
	rD = m.G1
	if rD == 0 {
		goto ae
	}
	gQ = gp
	gR = gq
	gS = gr
	gT = gs
	gU = gt
	gV = gu
	gW = gv
	gX = gw
	gY = gx
	gZ = gy
	g0 = gz
	g1 = gA
	g2 = gB
	g3 = gC
	g4 = gD
	g5 = gE
	g6 = gF
	g7 = gG
	g8 = gH
	g9 = gI
	ha = gJ
	hb = gK
	hc = gL
	hd = gM
	he = gN
	hf = gO
	iy = ix
af:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(g8 == 9) != 0 {
		goto ag
	}
ah:
	sa = m.G1
	if sa == 0 {
		goto ai
	}
	hh = gQ
	hi = gR
	hj = gS
	hk = gT
	hl = gU
	hm = gV
	hn = gW
	ho = gX
	hp = gY
	hq = gZ
	hr = g0
	hs = g1
	c6 = g2
	ht = g3
	hu = g4
	hv = g5
	hw = g6
	hx = g7
	hy = g8
	hz = g9
	hA = ha
	hB = hb
	hC = hc
	hD = hd
	hE = he
	hF = hf
	iz = iy
aj:
	sb = m.G1
	if sb|c6 == 0 {
		c7 = hh
		hL = hi
		c8 = hj
		c9 = hk
		da = hl
		db = hm
		dc = hn
		hM = ho
		ci = hp
		cj = hq
		dd = hr
		ck = hs
		de = c6
		cl = ht
		df = hu
		a8 = hv
		a9 = hw
		dg = hx
		dh = hy
		cm = hz
		di = hA
		dj = hB
		dk = hC
		dl = hD
		dm = hE
		dn = hF
		dF = iz
		goto ak
	}
	kQ = hh
	kR = hi
	kS = hj
	kT = hk
	kU = hl
	kV = hm
	kW = hn
	hG = ho
	kX = hp
	kY = hq
	kZ = hr
	hH = hs
	k0 = c6
	k1 = ht
	k2 = hu
	k3 = hv
	k4 = hw
	k5 = hx
	k6 = hy
	k7 = hz
	hI = hA
	k8 = hB
	k9 = hC
	la = hD
	lb = hE
	lc = hF
	iA = iz
al:
	sc = m.G1
	if sc == 0 {
		goto am
	}
	ld = kR
	le = kW
	lf = kX
	nC = iA
an:
	c7 = kQ
	hL = ld
	c8 = kS
	c9 = kT
	da = kU
	db = kV
	dc = le
	hM = hG
	ci = lf
	cj = kY
	dd = kZ
	ck = hH
	de = k0
	cl = k1
	df = k2
	a8 = k3
	a9 = k4
	dg = k5
	dh = k6
	cm = k7
	di = hI
	dj = k8
	dk = k9
	dl = la
	dm = lb
	dn = lc
	dF = nC
ak:
	se = m.G1
	if se == 0 {
		goto ao
	}
	ll = hL
	lm = dc
	ln = hM
ap:
	at = c7
	lo = ll
	dp = c8
	dq = c9
	dr = da
	by = db
	lp = lm
	lq = ln
	lr = ci
	hQ = cj
	z = dd
	ak = ck
	hR = de
	cp = cl
	ls = df
	bz = a8
	bA = a9
	bB = dg
	bC = dh
	bD = cm
	bE = di
	bF = dj
	bG = dk
	bH = dl
	bI = dm
	bJ = dn
	bN = dF
aq:
	sf = m.G1
	if sf == 0 {
		goto ar
	}
	lP = lo
	lQ = dp
	lR = dq
	lS = dr
	lT = lp
	lU = lq
	lV = lr
	lW = hQ
	lX = hR
	lY = cp
	lZ = ls
as:
	au = at
	av = lP
	aw = lQ
	ax = lR
	ay = lS
	al = by
	az = lT
	aA = lU
	aB = lV
	aC = lW
	aD = z
	aE = ak
	aF = lX
	aG = lY
	aH = lZ
	aI = bz
	aJ = bA
	aK = bB
	aL = bC
	aM = bD
	aN = bE
	aO = bF
	aP = bG
	am = bH
	aQ = bI
	aR = bJ
	aS = bN
b:
	sj = m.G1
	if sj == 0 {
		goto at
	}
au:
	l6 = au
	l7 = av
	l8 = aw
	l9 = ax
	ma = ay
	mb = al
	mc = az
	md = aA
	me = aB
	mf = aC
	mg = aD
	mh = aE
	mi = aF
	mj = aG
	mk = aH
	ml = aI
	mm = aJ
	mn = aK
	mo = aL
	mp = aM
	mq = aN
	mr = aO
	ms = aP
	mt = am
	mu = aQ
	mv = aR
	nK = aS
av:
	sk = m.G1
	if sk == 0 {
		goto aw
	}
	mw = l6
	mx = l7
	my = l8
	mz = l9
	mA = ma
	mB = mb
	mC = mc
	mD = md
	mE = me
	mF = mf
	mG = mg
	mH = mh
	mI = mi
	mJ = mj
	mK = mk
	mL = ml
	mM = mm
	mN = mn
	mO = mo
	mP = mp
	mQ = mq
	mR = mr
	mS = ms
	mT = mt
	mU = mu
	mV = mv
	nL = nK
ax:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(mO == 10) != 0 {
		goto ay
	}
az:
	sR = m.G1
	if sR == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
g:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 108
	nQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(h)))
	nS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	nW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	nX = *(*int32)(unsafe.Add(a, uint32(h)+28))
	nY = *(*int32)(unsafe.Add(a, uint32(h)+32))
	nZ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	n0 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	n1 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	s1 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	n2 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	n3 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	n4 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+68))
	n6 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	n7 = *(*int32)(unsafe.Add(a, uint32(h)+76))
	n8 = *(*int32)(unsafe.Add(a, uint32(h)+80))
	n9 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	oa = *(*int32)(unsafe.Add(a, uint32(h)+88))
	ob = *(*int32)(unsafe.Add(a, uint32(h)+92))
	oc = *(*int32)(unsafe.Add(a, uint32(h)+96))
	od = *(*int32)(unsafe.Add(a, uint32(h)+100))
	oe = *(*int32)(unsafe.Add(a, uint32(h)+104))
	of = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = nR
	cx = of
	r = nS
	cy = nT
	p = nU
	d = nV
	iF = nW
	bO = nX
	aT = nY
	iG = nZ
	aU = n0
	iH = n1
	be = n2
	iI = n3
	aV = n4
	aW = n5
	aX = n6
	bP = n7
	aY = n8
	aZ = n9
	a0 = oa
	bQ = ob
	cz = oc
	a1 = od
	a2 = oe
	w = s1
	goto h
a:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = ac
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = O
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = ab
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 108
	m.StepsLeft = b
	return
i:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	k = om
	goto j
k:
	iJ = base.B2i32(uint32(r) < uint32(p))
	if iJ == 0 {
		goto aB
	}
	iK = cy
	dG = r
	iL = cx
	iM = p
aC:
	dH = base.B2i32(23 < uint32(dG))
	l = iK
	dI = iJ
	c = dG
	n = iL
	e = iM
	goto l
aB:
	iK = cx
	dG = p
	iL = cy
	iM = r
	goto aC
m:
	if dH != 0 {
		op = *(*int32)(unsafe.Add(a, uint32(d)))
		i3 = c << 1
		an = i3
		cC = base.B2i32(uint32(e) < uint32(i3))
		o = op
		goto n
	}
	iN = r + p
	if c == 0 {
		goto f
	}
	if e == 0 {
		goto f
	}
	cA = iN - 1
	if cA != 0 {
		goto aD
	}
	m8 = h7
aE:
	*(*uint32)(unsafe.Add(a, uint32(cA<<2+g))) = uint32(m8)
	m.StepsLeft = b
	return
aD:
	bf = 0
	iO = bO
	iP = aT
	dK = n
	h8 = h7
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 0
	if uint32(c) <= uint32(bf) {
		goto aG
	}
	bR = 0
aH:
	dL = bf + 1
	if uint32(bf) < uint32(e) {
		goto aI
	}
	cB = e
aJ:
	iQ = base.B2i32(uint32(cB) <= uint32(bR))
	if iQ == 0 {
		goto aK
	}
	iZ = bR
	i0 = iQ
	i1 = cB
	dQ = iO
	dR = iP
	m4 = du
	id = du
aL:
	dv = 1000000000
	m5 = base.I64_div_u_s(h8, dv)
	m6 = h8 - m5*dv + m4
	m7 = base.I64_div_u_s(m6, dv)
	s4 = m6 - m7*dv
	*(*uint32)(unsafe.Add(a, uint32(bf<<2+g))) = uint32(s4)
	ie = id + m5 + m7
	i2 = dK + 4
	if cA != dL {
		bf = dL
		iO = dQ
		iP = dR
		dK = i2
		h8 = ie
		goto aF
	}
	if 1000000000 <= uint64(ie) {
		eO = iZ
		eP = i0
		eQ = l
		eR = p
		eS = i1
		eT = dQ
		eU = dR
		eV = aU
		eW = i2
		eX = cA
		eY = aV
		eZ = aW
		e0 = aX
		e1 = bP
		e2 = aY
		e3 = aZ
		e4 = a0
		e5 = bQ
		e6 = cz
		e7 = a1
		e8 = a2
		it = id
		goto L
	}
	m8 = ie
	goto aE
f:
	dJ = iN << 2
	if dJ == 0 {
		l6 = g
		l7 = dJ
		l8 = r
		l9 = l
		ma = p
		mb = d
		mc = dI
		md = bO
		me = aT
		mf = c
		mg = aU
		mh = n
		mi = be
		mj = e
		mk = aV
		ml = aW
		mm = aX
		mn = bP
		mo = k
		mp = aY
		mq = aZ
		mr = a0
		ms = bQ
		mt = cz
		mu = a1
		mv = a2
		nK = w
		goto av
	}
	base.MemoryFill(m, g, int32(0), dJ)
	m.StepsLeft = b
	return
aG:
	bR = bf - c + 1
	goto aH
aI:
	cB = dL
	goto aJ
aK:
	iR = bR << 2
	dM = iR + l
	dN = dK - iR
	iS = 0
	iT = cB - bR
	m1 = du
	h9 = du
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(dN))))
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(dM))))
	ia = s2*s3 + m1
	iU = iS + 1
	iV = base.B2i32(iU != 18)
	if iV == 0 {
		goto aN
	}
	dO = iU
	ib = ia
	ic = h9
aO:
	iW = 4
	iX = dM + iW
	iY = dN - iW
	dP = iT - 1
	if dP != 0 {
		dM = iX
		dN = iY
		iS = dO
		iT = dP
		m1 = ib
		h9 = ic
		goto aM
	}
	iZ = iX
	i0 = iV
	i1 = iY
	dQ = dO
	dR = dP
	m4 = ib
	id = ic
	goto aL
aN:
	m2 = 1000000000
	m3 = base.I64_div_u_s(ia, m2)
	dO = 0
	ib = ia - m3*m2
	ic = m3 + h9
	goto aO
o:
	if cC != 0 {
		ed = an
		s = r
		t = p
		ee = cC
		b1 = bO
		b2 = aT
		jC = aU
		cO = be
		b3 = aV
		ef = aW
		eg = aX
		cP = bP
		eh = aY
		ei = aZ
		b4 = a0
		ej = bQ
		x = a1
		y = a2
		goto x
	}
	cD = r + p
	i4 = cD << 2
	i5 = 0
	cE = base.B2i32(i4 == i5)
	if cE == i5 {
		goto aP
	}
aQ:
	i6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	dS = base.B2i32(uint32((i6-bg)>>2) < uint32(an))
	if uint32((i6-bg)>>2) < uint32(an) {
		fa = an
		fb = r
		fc = l
		fd = p
		fe = dS
		ff = cE
		fg = aT
		fh = aU
		fi = n
		fj = be
		fk = aV
		fl = aW
		fm = aX
		fn = bg
		fo = aY
		fp = aZ
		fq = a0
		fr = cD
		fs = o
		ft = a1
		fu = a2
		iu = w
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + an<<2
	if e == 0 {
		au = g
		av = an
		aw = r
		ax = l
		ay = p
		al = d
		az = dS
		aA = cE
		aB = aT
		aC = c
		aD = aU
		aE = n
		aF = be
		aG = e
		aH = aV
		aI = aW
		aJ = aX
		aK = bg
		aL = k
		aM = aY
		aN = aZ
		aO = a0
		aP = cD
		am = o
		aQ = a1
		aR = a2
		aS = w
		goto b
	}
	or = base.B2i32(uint32(p) < uint32(r))
	if uint32(p) < uint32(r) {
		goto aR
	}
	i7 = r
aS:
	i8 = 1
	i9 = 0
	ja = or
	jb = g
	jc = i9
	jd = dS
	je = cE
	ao = i7
	jf = i9
	jg = e
	a3 = bg
	bS = c << 2
	bT = cD
	bU = c + i8
	bV = c - i8
	goto p
aP:
	base.MemoryFill(m, g, int32(0), i4)
	goto aQ
aR:
	i7 = p
	goto aS
r:
	jl = a4 << 2
	dU = e - a4
	ot = base.B2i32(uint32(dU) < uint32(c))
	if uint32(dU) < uint32(c) {
		goto aT
	}
	jm = c
aU:
	bX = jm
	bY = jl + l
	cI = ot
	bj = jl
	goto s
aT:
	jm = dU
	goto aU
t:
	m.StepsLeft = b - 1
	Fn9235(m, a3, bY, bX, n, c, d)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		C = g
		D = bX
		E = bh
		F = l
		G = bW
		H = d
		I = bY
		J = cI
		K = cF
		L = c
		N = ao
		O = n
		P = a4
		Q = e
		R = bi
		S = bj
		T = dT
		U = a3
		V = cG
		W = cH
		X = bS
		Y = bT
		Z = o
		aa = bU
		ab = bV
		ad = w
		ac = 0
		goto a
	}
	goto u
v:
	cJ = bX + c
	if cJ == 0 {
		bm = bY
		bn = cI
		bo = cF
		bp = cG
		bq = cH
		goto c
	}
	if uint32(ao) < uint32(bi) {
		goto aV
	}
	a5 = bi
aW:
	bk = a5 + c
	dV = 0
	m9 = 0
	jo = e - bW*c
	if uint32(ao) < uint32(jo) {
		goto aX
	}
	dW = jo
aY:
	if dV-dW != bV {
		goto aZ
	}
	dX = dV
	ne = m9
a0:
	jv = dX << 2
	dY = jv + (g + bj)
	tb = int64(*(*uint32)(unsafe.Add(a, uint32(dY))))
	tc = int64(*(*uint32)(unsafe.Add(a, uint32(jv+a3))))
	ii = tb + ne + tc
	oy = base.B2i32(999999999 < uint64(ii))
	if 999999999 < uint64(ii) {
		goto a1
	}
	nf = 0
a2:
	td = ii + nf
	*(*uint32)(unsafe.Add(a, uint32(dY))) = uint32(td)
	dZ = dY
	d0 = dX
	bl = oy
a3:
	d1 = bT - a4
	if uint32(d1) <= uint32(cJ) {
		bm = dZ
		bn = d0
		bo = bl
		bp = bk
		bq = a5
		goto c
	}
	if bl == 0 {
		bm = dZ
		bn = d0
		bo = bl
		bp = bk
		bq = a5
		goto c
	}
	cM = bh + bk<<2
	b0 = a5 + bU
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	te = int64(*(*uint32)(unsafe.Add(a, uint32(cM))))
	dw = te + 1
	if dw != 1000000000 {
		goto a5
	}
	jw = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(cM))) = jw
	oz = base.B2i32(dw != 1000000000)
	if dw != 1000000000 {
		bm = b0
		bn = oz
		bo = bl
		bp = bk
		bq = a5
		goto c
	}
	oA = base.B2i32(uint32(b0) < uint32(d1))
	jx = b0 + 1
	if uint32(b0) < uint32(d1) {
		cM = cM + 4
		b0 = jx
		goto a4
	}
	bm = jx
	bn = oA
	bo = bl
	bp = bk
	bq = a5
c:
	jy = bi - c
	jz = bh + bS
	jA = bW + 1
	cN = c + a4
	jB = base.B2i32(uint32(cN) < uint32(e))
	if uint32(cN) < uint32(e) {
		jh = jB
		bh = jz
		bW = jA
		ji = bm
		jj = bn
		cF = bo
		a4 = cN
		bi = jy
		jk = bj
		dT = cJ
		cG = bp
		cH = bq
		goto q
	}
	d2 = jB
	d3 = jz
	d4 = jA
	d5 = bm
	d6 = bn
	d7 = bo
	d8 = cN
	d9 = jy
	ea = cJ
	eb = bp
	ec = bq
	goto w
aV:
	a5 = ao
	goto aW
aX:
	dW = ao
	goto aY
aZ:
	bZ = bh
	cK = a3
	jp = dV
	na = m9
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = int64(*(*uint32)(unsafe.Add(a, uint32(cK))))
	s6 = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	ig = s5 + (s6 + na)
	ox = base.B2i32(999999999 < uint64(ig))
	if 999999999 < uint64(ig) {
		goto a8
	}
	nb = 0
a9:
	s7 = ig + nb
	*(*uint32)(unsafe.Add(a, uint32(bZ))) = uint32(s7)
	jq = 4
	s8 = int64(*(*uint32)(unsafe.Add(a, uint32(cK+jq))))
	jr = bZ + jq
	s9 = int64(*(*uint32)(unsafe.Add(a, uint32(jr))))
	ih = s8 + (s9 + base.I64_extend_i32_u(ox))
	js = base.B2i32(999999999 < uint64(ih))
	if 999999999 < uint64(ih) {
		goto ba
	}
	nc = 0
bb:
	ta = ih + nc
	*(*uint32)(unsafe.Add(a, uint32(jr))) = uint32(ta)
	nd = base.I64_extend_i32_u(js)
	jt = 8
	ju = cK + jt
	cL = jp + 2
	if bk&-2 != cL {
		bZ = bZ + jt
		cK = ju
		jp = cL
		na = nd
		goto a7
	}
	if (dW+c)&1 == 0 {
		dZ = ju
		d0 = cL
		bl = js
		goto a3
	}
	dX = cL
	ne = nd
	goto a0
a8:
	nb = 3294967296
	goto a9
ba:
	nc = 3294967296
	goto bb
a1:
	nf = 3294967296
	goto a2
a5:
	jw = base.I32_wrap_i64(dw)
	goto a6
y:
	f = jC
	goto z
A:
	m.StepsLeft = b - 1
	Fn9235(m, g, l, f, n, f, d)
	a = m.M
	b = m.StepsLeft
	jD = 1
	oE = m.G1
	if oE == jD {
		C = g
		D = ed
		E = s
		F = l
		G = t
		H = d
		I = ee
		J = b1
		K = b2
		L = c
		N = f
		O = n
		P = cO
		Q = e
		R = b3
		S = ef
		T = eg
		U = cP
		V = eh
		W = ei
		X = b4
		Y = ej
		Z = o
		aa = x
		ab = y
		ad = w
		ac = jD
		goto a
	}
	goto B
C:
	jE = 2
	ek = f << (uint(jE) % 32)
	jF = c & -2
	cQ = ek
	br = l + ek
	ag = c - f
	ah = e - f
	q = jF
	u = jF<<(uint(jE)%32) + g
	v = ek + n
	goto D
E:
	m.StepsLeft = b - 1
	Fn9235(m, u, br, ah, v, ag, d)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		C = g
		D = cQ
		E = s
		F = l
		G = t
		H = d
		I = br
		J = b1
		K = b2
		L = c
		N = f
		O = n
		P = cO
		Q = e
		R = b3
		S = ag
		T = ah
		U = cP
		V = q
		W = u
		X = b4
		Y = v
		Z = o
		aa = x
		ab = y
		ad = w
		ac = 2
		goto a
	}
	goto F
G:
	ai = ah + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32((oJ-A)>>2) < uint32(ai) {
		fw = g
		fx = cQ
		fy = s
		fz = l
		fA = t
		fB = d
		fC = br
		fD = b1
		fE = b2
		fF = c
		fG = f
		fH = n
		fI = ai
		fJ = e
		fK = b3
		fL = ag
		fM = ah
		fN = A
		fO = k
		fP = q
		fQ = u
		fR = b4
		fS = v
		fT = o
		fU = x
		fV = y
		iv = w
		goto T
	}
	jG = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = A + ai<<(uint(jG)%32)
	el = ah << (uint(jG) % 32)
	if el != 0 {
		goto bc
	}
bd:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(el+A))) = em
	ng = 0
	cR = f - 1
	if cR != 0 {
		goto be
	}
	en = em
	nl = ng
bf:
	eo = en << 2
	ep = A + eo
	tl = int64(*(*uint32)(unsafe.Add(a, uint32(ep))))
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(eo+l))))
	il = tl + nl + tm
	oL = base.B2i32(999999999 < uint64(il))
	if 999999999 < uint64(il) {
		goto bg
	}
	nm = 0
bh:
	tn = il + nm
	*(*uint32)(unsafe.Add(a, uint32(ep))) = uint32(tn)
	eq = eo
	er = ep
	es = en
	et = oL
bi:
	if uint32(ai) <= uint32(f) {
		cU = eq
		cV = er
		cW = es
		goto d
	}
	if et == 0 {
		cU = eq
		cV = er
		cW = es
		goto d
	}
	b6 = A + f<<2
	b7 = f + 1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	to = int64(*(*uint32)(unsafe.Add(a, uint32(b6))))
	dx = to + 1
	oM = base.B2i32(dx == 1000000000)
	if dx == 1000000000 {
		goto bk
	}
	jO = base.I32_wrap_i64(dx)
bl:
	*(*int32)(unsafe.Add(a, uint32(b6))) = jO
	if dx != 1000000000 {
		cU = b6
		cV = b7
		cW = oM
		goto d
	}
	jP = b6 + 4
	oN = base.B2i32(uint32(b7) < uint32(ai))
	jQ = b7 + 1
	if uint32(b7) < uint32(ai) {
		b6 = jP
		b7 = jQ
		goto bj
	}
	cU = jP
	cV = jQ
	cW = oN
d:
	ap = ag + 1
	oO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32((oO-ae)>>2) < uint32(ap) {
		fX = g
		fY = cU
		fZ = s
		f0 = ae
		f1 = t
		f2 = d
		f3 = cV
		f4 = cW
		f5 = et
		f6 = c
		f7 = f
		f8 = n
		f9 = ai
		ga = e
		gb = ap
		gc = ag
		gd = ah
		ge = A
		gf = k
		gg = q
		gh = u
		gi = cR
		gj = v
		gk = o
		gl = x
		gm = y
		iw = w
		goto X
	}
	jR = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + ap<<(uint(jR)%32)
	eu = ag << (uint(jR) % 32)
	if eu != 0 {
		goto bm
	}
bn:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(eu+ae))) = ev
	nn = 0
	if cR != 0 {
		goto bo
	}
	ex = ev
	jZ = cR
	ns = nn
bp:
	ey = ex << 2
	ez = ae + ey
	tv = int64(*(*uint32)(unsafe.Add(a, uint32(ez))))
	tw = int64(*(*uint32)(unsafe.Add(a, uint32(ey+n))))
	io = tv + ns + tw
	oQ = base.B2i32(999999999 < uint64(io))
	if 999999999 < uint64(io) {
		goto bq
	}
	nt = 0
br:
	tx = io + nt
	*(*uint32)(unsafe.Add(a, uint32(ez))) = uint32(tx)
	eA = ey
	eB = ez
	eC = ex
	cZ = oQ
	eD = jZ
bs:
	if uint32(ap) <= uint32(f) {
		cb = eA
		cc = eB
		cd = eC
		goto e
	}
	if cZ == 0 {
		cb = eA
		cc = eB
		cd = eC
		goto e
	}
	b9 = ae + f<<2
	ca = f + 1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = int64(*(*uint32)(unsafe.Add(a, uint32(b9))))
	dy = ty + 1
	oR = base.B2i32(dy == 1000000000)
	if dy == 1000000000 {
		goto bu
	}
	j0 = base.I32_wrap_i64(dy)
bv:
	*(*int32)(unsafe.Add(a, uint32(b9))) = j0
	if dy != 1000000000 {
		cb = b9
		cc = ca
		cd = oR
		goto e
	}
	j1 = b9 + 4
	oS = base.B2i32(uint32(ca) < uint32(ap))
	j2 = ca + 1
	if uint32(ca) < uint32(ap) {
		b9 = j1
		ca = j2
		goto bt
	}
	cb = j1
	cc = j2
	cd = oS
e:
	eE = ag + ah
	j3 = 2
	c0 = eE + j3
	oT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32((oT-c1)>>(uint(j3)%32)) < uint32(c0) {
		gp = g
		gq = cb
		gr = s
		gs = ae
		gt = t
		gu = d
		gv = cc
		gw = cd
		gx = cZ
		gy = c
		gz = f
		gA = c1
		gB = ai
		gC = e
		gD = ap
		gE = eE
		gF = c0
		gG = A
		gH = k
		gI = q
		gJ = u
		gK = eD
		gL = v
		gM = o
		gN = x
		gO = y
		ix = w
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + c0<<2
	eF = cb
	aq = ae
	eG = cc
	eH = cd
	eI = cZ
	B = c1
	a6 = ai
	ar = ap
	af = eE
	aj = c0
	as = A
	a7 = eD
	goto H
bc:
	base.MemoryCopy(m, A, br, el)
	goto bd
be:
	b5 = A
	cS = l
	jH = em
	nh = ng
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tf = int64(*(*uint32)(unsafe.Add(a, uint32(cS))))
	tg = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	ij = tf + (tg + nh)
	oK = base.B2i32(999999999 < uint64(ij))
	if 999999999 < uint64(ij) {
		goto bx
	}
	ni = 0
by:
	th = ij + ni
	*(*uint32)(unsafe.Add(a, uint32(b5))) = uint32(th)
	jI = 4
	ti = int64(*(*uint32)(unsafe.Add(a, uint32(cS+jI))))
	jJ = b5 + jI
	tj = int64(*(*uint32)(unsafe.Add(a, uint32(jJ))))
	ik = ti + (tj + base.I64_extend_i32_u(oK))
	jK = base.B2i32(999999999 < uint64(ik))
	if 999999999 < uint64(ik) {
		goto bz
	}
	nj = 0
bA:
	tk = ik + nj
	*(*uint32)(unsafe.Add(a, uint32(jJ))) = uint32(tk)
	nk = base.I64_extend_i32_u(jK)
	jL = 8
	jM = cS + jL
	jN = b5 + jL
	cT = jH + 2
	if f&2147483646 != cT {
		b5 = jN
		cS = jM
		jH = cT
		nh = nk
		goto bw
	}
	if f&1 == 0 {
		eq = jN
		er = jM
		es = cT
		et = jK
		goto bi
	}
	en = cT
	nl = nk
	goto bf
bx:
	ni = 3294967296
	goto by
bz:
	nj = 3294967296
	goto bA
bg:
	nm = 3294967296
	goto bh
bk:
	jO = 0
	goto bl
bm:
	base.MemoryCopy(m, ae, v, eu)
	goto bn
bo:
	ew = f & 1
	b8 = ae
	cX = n
	jS = ev
	no = nn
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(cX))))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	im = tp + (tq + no)
	oP = base.B2i32(999999999 < uint64(im))
	if 999999999 < uint64(im) {
		goto bC
	}
	np = 0
bD:
	tr = im + np
	*(*uint32)(unsafe.Add(a, uint32(b8))) = uint32(tr)
	jT = 4
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(cX+jT))))
	jU = b8 + jT
	tt = int64(*(*uint32)(unsafe.Add(a, uint32(jU))))
	in = ts + (tt + base.I64_extend_i32_u(oP))
	jV = base.B2i32(999999999 < uint64(in))
	if 999999999 < uint64(in) {
		goto bE
	}
	nq = 0
bF:
	tu = in + nq
	*(*uint32)(unsafe.Add(a, uint32(jU))) = uint32(tu)
	nr = base.I64_extend_i32_u(jV)
	jW = 8
	jX = cX + jW
	jY = b8 + jW
	cY = jS + 2
	if f&2147483646 != cY {
		b8 = jY
		cX = jX
		jS = cY
		no = nr
		goto bB
	}
	if ew == 0 {
		eA = jY
		eB = jX
		eC = cY
		cZ = jV
		eD = ew
		goto bs
	}
	ex = cY
	jZ = ew
	ns = nr
	goto bp
bC:
	np = 3294967296
	goto bD
bE:
	nq = 3294967296
	goto bF
bq:
	nt = 3294967296
	goto br
bu:
	j0 = 0
	goto bv
I:
	m.StepsLeft = b - 1
	Fn9235(m, B, as, a6, aq, ar, d)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		C = g
		D = eF
		E = s
		F = aq
		G = t
		H = d
		I = eG
		J = eH
		K = eI
		L = c
		N = f
		O = B
		P = a6
		Q = e
		R = ar
		S = af
		T = aj
		U = as
		V = q
		W = u
		X = a7
		Y = v
		Z = o
		aa = x
		ab = y
		ad = w
		ac = 3
		goto a
	}
	goto J
K:
	ce = B
	c2 = g
	j4 = q
	nu = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(ce))))
	tz = int64(*(*uint32)(unsafe.Add(a, uint32(c2))))
	ip = tz + nu
	oX = base.B2i32(uint64(dz) < uint64(ip))
	if uint64(dz) < uint64(ip) {
		goto bH
	}
	nv = dz
bI:
	tA = nv - ip
	*(*uint32)(unsafe.Add(a, uint32(ce))) = uint32(tA)
	j5 = 4
	j6 = ce + j5
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(j6))))
	tB = int64(*(*uint32)(unsafe.Add(a, uint32(c2+j5))))
	dA = tB + base.I64_extend_i32_u(oX)
	c3 = base.B2i32(uint64(cw) < uint64(dA))
	if uint64(cw) < uint64(dA) {
		goto bJ
	}
	nw = cw
bK:
	tC = nw - dA
	*(*uint32)(unsafe.Add(a, uint32(j6))) = uint32(tC)
	iq = base.I64_extend_i32_u(c3)
	j7 = 8
	j8 = ce + j7
	eJ = c2 + j7
	eK = j4 - 2
	if eK != 0 {
		ce = j8
		c2 = eJ
		j4 = eK
		nu = iq
		goto bG
	}
	if uint64(cw) < uint64(dA) {
		goto bL
	}
	eL = j8
	eM = eJ
	ke = eK
bM:
	if af == 0 {
		at = g
		lo = eL
		dp = s
		dq = aq
		dr = t
		by = d
		lp = eM
		lq = ke
		lr = c3
		hQ = c
		z = f
		ak = B
		hR = a6
		cp = e
		ls = ar
		bz = af
		bA = aj
		bB = as
		bC = k
		bD = q
		bE = u
		bF = a7
		bG = v
		bH = o
		bI = x
		bJ = y
		bN = iq
		goto aq
	}
	if s+t == c|1 {
		goto bN
	}
	ch = B
	c5 = u
	kf = 0
	nx = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(ch))))
	tD = int64(*(*uint32)(unsafe.Add(a, uint32(c5))))
	ir = tD + nx
	oY = base.B2i32(uint64(dB) < uint64(ir))
	if uint64(dB) < uint64(ir) {
		goto bP
	}
	ny = dB
bQ:
	tE = ny - ir
	*(*uint32)(unsafe.Add(a, uint32(ch))) = uint32(tE)
	kg = 4
	kh = ch + kg
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(kh))))
	tF = int64(*(*uint32)(unsafe.Add(a, uint32(c5+kg))))
	is = tF + base.I64_extend_i32_u(oY)
	ki = base.B2i32(uint64(dC) < uint64(is))
	if uint64(dC) < uint64(is) {
		goto bR
	}
	nz = dC
bS:
	tG = nz - is
	*(*uint32)(unsafe.Add(a, uint32(kh))) = uint32(tG)
	nA = base.I64_extend_i32_u(ki)
	kj = 8
	kk = ch + kj
	kl = c5 + kj
	eN = kf + 2
	if af&-2 != eN {
		ch = kk
		c5 = kl
		kf = eN
		nx = nA
		goto bO
	}
	hh = g
	hi = kk
	hj = s
	hk = aq
	hl = t
	hm = d
	hn = kl
	ho = eN
	hp = ki
	hq = c
	hr = f
	hs = B
	c6 = af & 1
	ht = e
	hu = ar
	hv = af
	hw = aj
	hx = as
	hy = k
	hz = q
	hA = u
	hB = a7
	hC = v
	hD = o
	hE = x
	hF = y
	iz = nA
	goto aj
bH:
	nv = dz + 1000000000
	goto bI
bJ:
	nw = cw + 1000000000
	goto bK
bL:
	if uint32(aj) < uint32(q) {
		goto bT
	}
	j9 = aj
bU:
	cf = B + f<<3
	ka = eJ
	kb = q + (j9 ^ -1)
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = kb + 1
	if c4 == 0 {
		gQ = g
		gR = cf
		gS = s
		gT = aq
		gU = t
		gV = d
		gW = ka
		gX = c4
		gY = c3
		gZ = c
		g0 = f
		g1 = B
		g2 = a6
		g3 = e
		g4 = ar
		g5 = af
		g6 = aj
		g7 = as
		g8 = k
		g9 = q
		ha = u
		hb = a7
		hc = v
		hd = o
		he = x
		hf = y
		iy = iq
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg != 0 {
		goto bW
	}
	kc = 999999999
bX:
	*(*int32)(unsafe.Add(a, uint32(cf))) = kc
	kd = cf + 4
	if cg == 0 {
		cf = kd
		ka = cg
		kb = c4
		goto bV
	}
	eL = kd
	eM = cg
	ke = c4
	goto bM
bT:
	j9 = q
	goto bU
bW:
	kc = cg - 1
	goto bX
bN:
	kQ = g
	kR = eL
	kS = s
	kT = aq
	kU = t
	kV = d
	kW = eM
	hG = 0
	kX = c3
	kY = c
	kZ = f
	hH = B
	k0 = a6
	k1 = e
	k2 = ar
	k3 = af
	k4 = aj
	k5 = as
	k6 = k
	k7 = q
	hI = u
	k8 = a7
	k9 = v
	la = o
	lb = x
	lc = y
	iA = 0
	goto al
bP:
	ny = dB + 1000000000
	goto bQ
bR:
	nz = dC + 1000000000
	goto bS
M:
	km = 0
	o0 = m.G1
	if o0 == 2 {
		goto bY
	}
	kn = km
bZ:
	o7 = m.G1
	if o7 == 2 {
		goto b0
	}
	ko = km
b1:
	pe = m.G1
	if pe == 0 {
		goto b2
	}
	e9 = kn
b3:
	pg = m.G1
	kp = 0
	if base.B2i32(pg == kp)|base.B2i32(ko == kp) != 0 {
		goto b4
	}
b5:
	pj = m.G1
	if pj == 0 {
		goto b6
	}
b7:
	pu = m.G1
	if pu == 1 {
		C = g
		D = eO
		E = eP
		F = eQ
		G = eR
		H = d
		I = eS
		J = eT
		K = eU
		L = c
		N = eV
		O = eW
		P = eX
		Q = e
		R = eY
		S = eZ
		T = e0
		U = e1
		V = e2
		W = e3
		X = e4
		Y = e5
		Z = e6
		aa = e7
		ab = e8
		ad = it
		ac = 4
		goto a
	}
	goto N
bY:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	kn = o6
	goto bZ
b8:
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = 0
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	kq = 4
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + kq
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = e9
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + kq
	goto b7
b0:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 4
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	ko = pd
	goto b1
b2:
	pf = m.G0
	bs = pf - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 180
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 16851515
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 16906856
	*(*int32)(unsafe.Add(a, uint32(bs))) = 16948161
	e9 = bs
	goto b3
b4:
	m.StepsLeft = b - 1
	ph = Fn9710(m, 18698112, 17008085, e9)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		goto b8
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	kr = 0
	px = m.G1
	if px == 2 {
		goto b9
	}
	ks = kr
ca:
	pE = m.G1
	if pE == 2 {
		goto cb
	}
	kt = kr
cc:
	pL = m.G1
	if pL == 0 {
		goto cd
	}
	fv = ks
ce:
	pN = m.G1
	ku = 0
	if base.B2i32(pN == ku)|base.B2i32(kt == ku) != 0 {
		goto cf
	}
cg:
	pQ = m.G1
	if pQ == 0 {
		goto ch
	}
ci:
	p1 = m.G1
	if p1 == 1 {
		C = g
		D = fa
		E = fb
		F = fc
		G = fd
		H = d
		I = fe
		J = ff
		K = fg
		L = c
		N = fh
		O = fi
		P = fj
		Q = e
		R = fk
		S = fl
		T = fm
		U = fn
		V = fo
		W = fp
		X = fq
		Y = fr
		Z = fs
		aa = ft
		ab = fu
		ad = iu
		ac = 5
		goto a
	}
	goto R
b9:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 4
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	ks = pD
	goto ca
cj:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = 0
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	kv = 4
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + kv
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = fv
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + kv
	goto ci
cb:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	kt = pK
	goto cc
cd:
	pM = m.G0
	bt = pM - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(bt))) = 16788747
	fv = bt
	goto ce
cf:
	m.StepsLeft = b - 1
	pO = Fn9710(m, 18698112, 17008085, fv)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto cj
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	kw = 0
	p4 = m.G1
	if p4 == 2 {
		goto ck
	}
	kx = kw
cl:
	qb = m.G1
	if qb == 2 {
		goto cm
	}
	ky = kw
cn:
	qi = m.G1
	if qi == 0 {
		goto co
	}
	fW = kx
cp:
	qk = m.G1
	kz = 0
	if base.B2i32(qk == kz)|base.B2i32(ky == kz) != 0 {
		goto cq
	}
cr:
	qn = m.G1
	if qn == 0 {
		goto cs
	}
ct:
	qy = m.G1
	if qy == 1 {
		C = fw
		D = fx
		E = fy
		F = fz
		G = fA
		H = fB
		I = fC
		J = fD
		K = fE
		L = fF
		N = fG
		O = fH
		P = fI
		Q = fJ
		R = fK
		S = fL
		T = fM
		U = fN
		V = fP
		W = fQ
		X = fR
		Y = fS
		Z = fT
		aa = fU
		ab = fV
		ad = iv
		ac = 6
		goto a
	}
	goto V
ck:
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 - 4
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	kx = qa
	goto cl
cu:
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = 0
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	kA = 4
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + kA
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = fW
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + kA
	goto ct
cm:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	ky = qh
	goto cn
co:
	qj = m.G0
	bu = qj - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(bu))) = 16788747
	fW = bu
	goto cp
cq:
	m.StepsLeft = b - 1
	ql = Fn9710(m, 18698112, 17008085, fW)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		goto cu
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	kB = 0
	qB = m.G1
	if qB == 2 {
		goto cv
	}
	kC = kB
cw:
	qI = m.G1
	if qI == 2 {
		goto cx
	}
	kD = kB
cy:
	qP = m.G1
	if qP == 0 {
		goto cz
	}
	gn = kC
cA:
	qR = m.G1
	kE = 0
	if base.B2i32(qR == kE)|base.B2i32(kD == kE) != 0 {
		goto cB
	}
cC:
	qU = m.G1
	if qU == 0 {
		goto cD
	}
cE:
	q5 = m.G1
	if q5 == 1 {
		C = fX
		D = fY
		E = fZ
		F = f0
		G = f1
		H = f2
		I = f3
		J = f4
		K = f5
		L = f6
		N = f7
		O = f8
		P = f9
		Q = ga
		R = gb
		S = gc
		T = gd
		U = ge
		V = gg
		W = gh
		X = gi
		Y = gj
		Z = gk
		aa = gl
		ab = gm
		ad = iw
		ac = 7
		goto a
	}
	goto Z
cv:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	kC = qH
	goto cw
cF:
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = 0
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	kF = 4
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ + kF
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = gn
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + kF
	goto cE
cx:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 4
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	kD = qO
	goto cy
cz:
	qQ = m.G0
	bv = qQ - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(bv))) = 16788747
	gn = bv
	goto cA
cB:
	m.StepsLeft = b - 1
	qS = Fn9710(m, 18698112, 17008085, gn)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	kG = 0
	q8 = m.G1
	if q8 == 2 {
		goto cG
	}
	kH = kG
cH:
	rf = m.G1
	if rf == 2 {
		goto cI
	}
	kI = kG
cJ:
	rm = m.G1
	if rm == 0 {
		goto cK
	}
	gP = kH
cL:
	ro = m.G1
	kJ = 0
	if base.B2i32(ro == kJ)|base.B2i32(kI == kJ) != 0 {
		goto cM
	}
cN:
	rr = m.G1
	if rr == 0 {
		goto cO
	}
cP:
	rC = m.G1
	if rC == 1 {
		C = gp
		D = gq
		E = gr
		F = gs
		G = gt
		H = gu
		I = gv
		J = gw
		K = gx
		L = gy
		N = gz
		O = gA
		P = gB
		Q = gC
		R = gD
		S = gE
		T = gF
		U = gG
		V = gI
		W = gJ
		X = gK
		Y = gL
		Z = gM
		aa = gN
		ab = gO
		ad = ix
		ac = 8
		goto a
	}
	goto ad
cG:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	kH = re
	goto cH
cQ:
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = 0
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	kK = 4
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + kK
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = gP
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB + kK
	goto cP
cI:
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri - 4
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	kI = rl
	goto cJ
cK:
	rn = m.G0
	bw = rn - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(bw))) = 16788747
	gP = bw
	goto cL
cM:
	m.StepsLeft = b - 1
	rp = Fn9710(m, 18698112, 17008085, gP)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		goto cQ
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	kL = 0
	rF = m.G1
	if rF == 2 {
		goto cR
	}
	kM = kL
cS:
	rM = m.G1
	if rM == 2 {
		goto cT
	}
	kN = kL
cU:
	rT = m.G1
	if rT == 0 {
		goto cV
	}
	hg = kM
cW:
	rV = m.G1
	kO = 0
	if base.B2i32(rV == kO)|base.B2i32(kN == kO) != 0 {
		goto cX
	}
cY:
	rY = m.G1
	if rY == 0 {
		goto cZ
	}
c0:
	r9 = m.G1
	if r9 == 1 {
		C = gQ
		D = gR
		E = gS
		F = gT
		G = gU
		H = gV
		I = gW
		J = gX
		K = gY
		L = gZ
		N = g0
		O = g1
		P = g2
		Q = g3
		R = g4
		S = g5
		T = g6
		U = g7
		V = g9
		W = ha
		X = hb
		Y = hc
		Z = hd
		aa = he
		ab = hf
		ad = iy
		ac = 9
		goto a
	}
	goto ah
cR:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	kM = rL
	goto cS
c1:
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = 0
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	kP = 4
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + kP
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = hg
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + kP
	goto c0
cT:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	kN = rS
	goto cU
cV:
	rU = m.G0
	bx = rU - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 59
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 16798374
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 16906856
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16855092
	hg = bx
	goto cW
cX:
	m.StepsLeft = b - 1
	rW = Fn9710(m, 18698112, 17008085, hg)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == 1 {
		goto c1
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	hJ = hG << 2
	hK = hH + hJ
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(hK))))
	tH = int64(*(*uint32)(unsafe.Add(a, uint32(hJ+hI))))
	dE = tH + iA
	sd = base.B2i32(uint64(dD) < uint64(dE))
	if uint64(dD) < uint64(dE) {
		goto c2
	}
	nB = dD
c3:
	tI = nB - dE
	*(*uint32)(unsafe.Add(a, uint32(hK))) = uint32(tI)
	ld = hJ
	le = hK
	lf = sd
	nC = dE
	goto an
c2:
	nB = dD + 1000000000
	goto c3
ao:
	if ci != 0 {
		goto c4
	}
	hN = hL
	hO = dc
	hP = hM
c5:
	if a9 == 0 {
		au = c7
		av = hN
		aw = c8
		ax = c9
		ay = da
		al = db
		az = hO
		aA = hP
		aB = ci
		aC = cj
		aD = dd
		aE = ck
		aF = de
		aG = cl
		aH = df
		aI = a8
		aJ = a9
		aK = dg
		aL = dh
		aM = cm
		aN = di
		aO = dj
		aP = dk
		am = dl
		aQ = dm
		aR = dn
		aS = dF
		goto b
	}
	ll = hN
	lm = hO
	ln = hP
	goto ap
c4:
	if uint32(a9) < uint32(a8) {
		goto c6
	}
	lg = a9
c7:
	cn = ck + a8<<2
	lh = dc
	li = cj + cl + (lg ^ -1) - cm
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = li + 1
	if do == 0 {
		mw = c7
		mx = cn
		my = c8
		mz = c9
		mA = da
		mB = db
		mC = lh
		mD = do
		mE = ci
		mF = cj
		mG = dd
		mH = ck
		mI = de
		mJ = cl
		mK = df
		mL = a8
		mM = a9
		mN = dg
		mO = dh
		mP = cm
		mQ = di
		mR = dj
		mS = dk
		mT = dl
		mU = dm
		mV = dn
		nL = dF
		goto ax
	}
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co != 0 {
		goto c9
	}
	lj = 999999999
da:
	*(*int32)(unsafe.Add(a, uint32(cn))) = lj
	lk = cn + 4
	if co == 0 {
		cn = lk
		lh = co
		li = do
		goto c8
	}
	hN = lk
	hO = co
	hP = do
	goto c5
c6:
	lg = a8
	goto c7
c9:
	lj = co - 1
	goto da
ar:
	hS = hQ + cp
	lt = 2
	lu = hS << (uint(lt) % 32)
	lv = 0 - z<<1
	ba = dp + dr
	cq = lu - z<<(uint(lt)%32) + at + 8
	hT = ak + (lu - z<<3) + 4
	hU = -3 - hS
	hV = -2 - hS
	hW = ba ^ -1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = *(*int32)(unsafe.Add(a, uint32(hT)))
	if sg != 0 {
		goto dc
	}
	lw = 4
	lx = hT - lw
	hX = 1
	ly = hW + hX
	lz = cq - lw
	hY = hV + hX
	if lv != hY {
		cq = lz
		hT = lx
		hU = hU + hX
		hV = hY
		hW = ly
		goto db
	}
	au = at
	av = lz
	aw = dp
	ax = dq
	ay = dr
	al = by
	az = lx
	aA = hY
	aB = ly
	aC = lv
	aD = z
	aE = ak
	aF = hR
	aG = cp
	aH = ba
	aI = bz
	aJ = bA
	aK = bB
	aL = bC
	aM = bD
	aN = bE
	aO = bF
	aP = bG
	am = bH
	aQ = bI
	aR = bJ
	aS = bN
	goto b
dc:
	bK = z<<2 + at
	hZ = 0
	bb = hZ - z<<1
	bc = bb - hV
	nD = 0
	if bb != hW {
		goto dd
	}
	lH = dq
	lI = hZ
	lJ = cp
	nI = nD
de:
	h3 = lI << 2
	h4 = h3 + bK
	tP = int64(*(*uint32)(unsafe.Add(a, uint32(h4))))
	tQ = int64(*(*uint32)(unsafe.Add(a, uint32(h3+ak))))
	iD = tP + nI + tQ
	si = base.B2i32(999999999 < uint64(iD))
	if 999999999 < uint64(iD) {
		goto df
	}
	nJ = 0
dg:
	tR = iD + nJ
	*(*uint32)(unsafe.Add(a, uint32(h4))) = uint32(tR)
	cs = lH
	h5 = h3
	dt = h4
	bL = si
	ct = lJ
dh:
	bd = ba - z
	if uint32(bd) <= uint32(bc) {
		au = at
		av = cq
		aw = bK
		ax = cs
		ay = bb
		al = by
		az = h5
		aA = dt
		aB = bL
		aC = bd
		aD = z
		aE = ak
		aF = bc
		aG = ct
		aH = ba
		aI = bz
		aJ = bA
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		am = bH
		aQ = bI
		aR = bJ
		aS = bN
		goto b
	}
	if bL == 0 {
		au = at
		av = cq
		aw = bK
		ax = cs
		ay = bb
		al = by
		az = h5
		aA = dt
		aB = bL
		aC = bd
		aD = z
		aE = ak
		aF = bc
		aG = ct
		aH = ba
		aI = bz
		aJ = bA
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		am = bH
		aQ = bI
		aR = bJ
		aS = bN
		goto b
	}
	cu = cq
	cv = bb - hU
	lK = dt
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = int64(*(*uint32)(unsafe.Add(a, uint32(cu))))
	iE = tS + 1
	if iE != 1000000000 {
		goto dj
	}
	lL = 0
dk:
	*(*int32)(unsafe.Add(a, uint32(cu))) = lL
	if iE != 1000000000 {
		au = at
		av = cu
		aw = bK
		ax = cs
		ay = bb
		al = by
		az = cv
		aA = lK
		aB = bL
		aC = bd
		aD = z
		aE = ak
		aF = bc
		aG = ct
		aH = ba
		aI = bz
		aJ = bA
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		am = bH
		aQ = bI
		aR = bJ
		aS = bN
		goto b
	}
	lM = cu + 4
	lN = base.B2i32(uint32(cv) < uint32(bd))
	lO = cv + 1
	if uint32(cv) < uint32(bd) {
		cu = lM
		cv = lO
		lK = lN
		goto di
	}
	lP = lM
	lQ = bK
	lR = cs
	lS = bb
	lT = lO
	lU = lN
	lV = bL
	lW = bd
	lX = bc
	lY = ct
	lZ = ba
	goto as
dd:
	h0 = bc & 1
	h1 = bc & -2
	cr = bK
	ds = ak
	lA = hZ
	nE = nD
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tJ = int64(*(*uint32)(unsafe.Add(a, uint32(ds))))
	tK = int64(*(*uint32)(unsafe.Add(a, uint32(cr))))
	iB = tJ + (tK + nE)
	sh = base.B2i32(999999999 < uint64(iB))
	if 999999999 < uint64(iB) {
		goto dm
	}
	nF = 0
dn:
	tL = iB + nF
	*(*uint32)(unsafe.Add(a, uint32(cr))) = uint32(tL)
	lB = 4
	tM = int64(*(*uint32)(unsafe.Add(a, uint32(ds+lB))))
	lC = cr + lB
	tN = int64(*(*uint32)(unsafe.Add(a, uint32(lC))))
	iC = tM + (tN + base.I64_extend_i32_u(sh))
	lD = base.B2i32(999999999 < uint64(iC))
	if 999999999 < uint64(iC) {
		goto do
	}
	nG = 0
dp:
	tO = iC + nG
	*(*uint32)(unsafe.Add(a, uint32(lC))) = uint32(tO)
	nH = base.I64_extend_i32_u(lD)
	lE = 8
	lF = ds + lE
	lG = cr + lE
	h2 = lA + 2
	if h1 != h2 {
		cr = lG
		ds = lF
		lA = h2
		nE = nH
		goto dl
	}
	if h0 == 0 {
		cs = h0
		h5 = lG
		dt = lF
		bL = lD
		ct = h1
		goto dh
	}
	lH = h0
	lI = h2
	lJ = h1
	nI = nH
	goto de
dm:
	nF = 3294967296
	goto dn
do:
	nG = 3294967296
	goto dp
df:
	nJ = 3294967296
	goto dg
dj:
	lL = base.I32_wrap_i64(iE)
	goto dk
at:
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	goto au
aw:
	m.StepsLeft = b
	return
ay:
	mW = 0
	sm = m.G1
	if sm == 2 {
		goto dq
	}
	mX = mW
dr:
	st = m.G1
	if st == 2 {
		goto ds
	}
	mY = mW
dt:
	sA = m.G1
	if sA == 0 {
		goto du
	}
	h6 = mX
dv:
	sC = m.G1
	mZ = 0
	if base.B2i32(sC == mZ)|base.B2i32(mY == mZ) != 0 {
		goto dw
	}
dx:
	sF = m.G1
	if sF == 0 {
		goto dy
	}
dz:
	sQ = m.G1
	if sQ == 1 {
		C = mw
		D = mx
		E = my
		F = mz
		G = mA
		H = mB
		I = mC
		J = mD
		K = mE
		L = mF
		N = mG
		O = mH
		P = mI
		Q = mJ
		R = mK
		S = mL
		T = mM
		U = mN
		V = mP
		W = mQ
		X = mR
		Y = mS
		Z = mT
		aa = mU
		ab = mV
		ad = nL
		ac = 10
		goto a
	}
	goto az
dq:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 4
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	mX = ss
	goto dr
dA:
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = 0
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	m0 = 4
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + m0
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = h6
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + m0
	goto dz
ds:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 4
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	mY = sz
	goto dt
du:
	sB = m.G0
	bM = sB - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = 59
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = 16798374
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 16906856
	*(*int32)(unsafe.Add(a, uint32(bM))) = 16855092
	h6 = bM
	goto dv
dw:
	m.StepsLeft = b - 1
	sD = Fn9710(m, 18698112, 17008085, h6)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		goto dA
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9325(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var w, f7, f8, f9, ga, gb, y, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, b, v, a8, dH, dI, a9, ba, ag, aD, ah, dJ, cp, gp int32
	var gq, gr, gs, gt, gu, gv, f, gw, gx, bb, gy, dK, gz, bc, c, e int32
	var gA, dL, cq, gB, dM, gC, gD, gE, dN, bd, t, gF, dO, dP, ai, be int32
	var aE, bf, gG, cr, bg, cs, gH, dQ, gI, gJ, gK, dR, bh, ct, gL, dS int32
	var dT, dU, dV, dW, dX, gM, dY, dZ, gN, bi, bj, N, bk, gO, d0, cu int32
	var P, gP, gQ, aF, bl, aG, O, d1, d2, cv, cw, cx, cy, cz, cA, cB int32
	var cC, bm, cD, gR, gS, gT, d3, z, cE, cF, cG, cH, cI, gU, d4, d5 int32
	var gV, gW, gX, cJ, cK, cL, gY, d6, d7, aH, aI, aj, ak, al, am, u int32
	var gZ, d8, g0, g1, g2, g3, g4, bn, g5, g6, bo, bp, bq, g7, g8, g9 int32
	var d9, ea, eb, cM, ec, ha, ed, hb, hc, ee, ef, hd, eg, he, aJ, br int32
	var aK, aL, aM, bs, hf, aN, hg, hh, hi, hj, hk, I, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, bt, cN, cO, cP, cQ, cR, cS, eh, cT, hu, hv int32
	var hw, hx, hy, hz, hA, ei, hB, ej, Q, ek, hC, hD, cU, el, em, bu int32
	var hE, en, hF, hG, eo, F, hH, hI, hJ, hK, hL, hM, hN, hO, J, hP int32
	var hQ, hR, ep, hS, cV, hT, eq, hU, er, es, cW, aO, R, cX, hV, bv int32
	var bw, hW, et, hX, hY, an, hZ, eu, ev, bx, by, aP, h0, ew, h1, h2 int32
	var h3, h4, ex, aQ, h5, h6, h7, ey, h8, aR, bz, aS, aT, h9, ia, ib int32
	var ez, bA, bB, S, T, U, V, ic, id, ie, W, ig, eA, cY, cZ, ih int32
	var eB, ii, ij, ik, il, im, in, io, eC, ip, iq, ir, is, it, iu, iv int32
	var eD, iw, ix, ao, c0, iy, eE, iz, iA, iB, iC, iD, iE, iF, iG, eF int32
	var iH, iI, iJ, iK, iL, iM, iN, bC, bD, bE, bF, bG, X, iO, eG, c1 int32
	var iP, eH, eI, eJ, iQ, eK, eL, eM, eN, bH, eO, Y, Z, bI, x, iR int32
	var iS, bJ, eP, iT, iU, iV, iW, aa, bK, iX, ap, bL, iY, bM, iZ, i0 int32
	var i1, c2, i2, eQ, eR, eS, bN, bO, i3, i4, i5, eT, bP, i6, eU, i7 int32
	var eV, bQ, aU, bR, aV, bS, i8, i9, ja, eW, eX, K, ab, eY, aq, ar int32
	var eZ, jb, aW, aX, jc, bT, jd, je, jf, L, jg, jh, e0, ji, e1, e2 int32
	var c3, jj, e3, jk, jl, jm, jn, jo, jp, jq, e4, jr, js, jt, ju, jv int32
	var jw, jx, e5, jy, jz, as, c4, jA, e6, jB, jC, jD, jE, jF, jG, jH int32
	var jI, e7, jJ, jK, jL, jM, jN, jO, jP, bU, c5, jQ, jR, e8, e9, bV int32
	var jS, jT, fa, jU, fb, fc, fd, at, fe, bW, c6, jV, ff, jW, fg, jX int32
	var aY, aZ, a0, a1, a2, jY, ac, jZ, j0, j1, j2, j3, C, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, bX, c7, c8, c9, da, db, fh, dc int32
	var dd, de, df, kf, kg, kh, ki, kj, kk, kl, fi, km, fj, ad, fk, kn int32
	var ko, dg, fl, fm, bY, kp, fn, kq, kr, fo, A, ks, kt, ku, kv, kw int32
	var kx, ky, kz, D, kA, kB, kC, fp, kD, au, kE, bZ, kF, fq, kG, kH int32
	var kI, fr, kJ, fs, ft, fu, dh, di, av, dj, a3, aw, ax, ay, kK, dk int32
	var dl, az, a4, fv, kL, fw, b0, b1, b2, kM, a5, b3, b4, b5, kN, fx int32
	var kO, kP, kQ, kR, fy, kS, fz, b6, b7, b8, b9, dm, kT, kU, kV, fA int32
	var fB, fC, fD, ca, cb, cc, cd, aA, ae, aB, aC, kW, kX, ce, a6, kY int32
	var fE, cf, cg, a7, ch, kZ, k0, k1, ci, k2, k3, k4, dn, k5, fF, cj int32
	var fG, fH, do, dp, k6, fI, k7, ck, fJ, k8, k9, fK, fL, fM, la, fN int32
	var lb, fO, lc, fP, fQ, dq, dr, ds, fR, ld, le, dt, du, cl, dv, dw int32
	var dx, fS, fT, fU, lf, lg, lh, li, lj, lk, G, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, cm, dy, fV, dz, dA, dB, dC, dD, dE, dF, lv int32
	var lw, lx, ly, lz, lA, lB, fW, lC, fX, af, fY, lD, lE, dG, fZ, f0 int32
	var cn, lF, f1, lG, lH, f2, E, lI, lJ, lK, lL, lM, lN, lO, lP, H int32
	var lQ, lR, lS, f3, lT, f4, lU, g, h, i, j, k, l, n, o, p int32
	var q, r, s, lV, lW, lX, lY, lZ, l2, B, l3, l4, l5 int32
	var l6, l7, f5, l8, f6, l9, ma, mb, mc, md, me, mf, co, mg, mh, mi int64
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt int64
	_, _ = iz, jB
	w = 0
	f7 = m.G1
	if f7 == 2 {
		goto q
	}
	b = l0
	v = l1
	a8 = w
	dH = w
	dI = w
	a9 = w
	ba = w
	ag = w
	aD = w
	ah = w
	dJ = w
	cp = w
r:
	gp = m.G1
	if gp == 2 {
		goto s
	}
	f = w
t:
	gw = m.G1
	if gw == 0 {
		goto u
	}
	bc = dH
	c = dI
	e = dJ
v:
	gA = m.G1
	if bc != 0 {
		goto w
	}
	dL = 1
x:
	cq = 0
	gB = m.G1
	if base.B2i32(gB == cq)|base.B2i32(f == cq) != 0 {
		goto y
	}
	dM = cq
z:
	if dM != 0 {
		goto A
	}
B:
	gD = m.G1
	if gD == 0 {
		goto C
	}
	bd = bc
	t = cp
D:
	gF = m.G1
	if gF == 0 {
		goto E
	}
	ai = a8
	be = bd
	aE = a9
	bf = ba
F:
	gG = m.G1
	if gG == 0 {
		goto G
	}
	bg = aE
	cs = bf
H:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
J:
	gJ = m.G1
	if gJ == 0 {
		goto K
	}
	dR = bg
L:
	bh = dR
	ct = cs
f:
	gL = m.G1
	if gL == 0 {
		goto M
	}
	dT = bh
N:
	dU = ai
	dV = be
	dW = dT
	dX = ct
O:
	gM = m.G1
	if gM == 0 {
		goto P
	}
	bi = dU
	bj = dV
	N = dW
	bk = dX
Q:
	gO = m.G1
	if gO == 0 {
		goto R
	}
	cz = bi
	cA = bj
	cB = bk
	cC = ag
	bm = aD
	cD = ah
S:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	d3 = cz
U:
	z = d3
	cE = cA
	cF = cB
	cG = cC
	cH = bm
	cI = cD
g:
	gU = m.G1
	if gU == 0 {
		goto V
	}
	aH = z
	aI = cE
	aj = N
	ak = cF
	al = cG
	am = cH
	u = cI
W:
	gZ = m.G1
	if aI != 0 {
		goto X
	}
	d8 = 1
Y:
	if d8 != 0 {
		goto Z
	}
	bH = aH
	eO = aI
	Y = aj
	Z = ak
	bI = al
	x = am
aa:
	iR = m.G1
	iS = m.G1
	if iS != 0 {
		goto ab
	}
	bJ = base.B2i32(bH != 15)
ac:
	if bJ != 0 {
		goto ad
	}
	eP = 1
ae:
	if eP != 0 {
		goto af
	}
ag:
	iV = m.G1
	if iV == 0 {
		goto ah
	}
	aa = bH
	bK = bJ
ai:
	iX = m.G1
	if iX == 0 {
		goto aj
	}
	ap = bK
	bL = bI
ak:
	iY = m.G1
	if iY == 0 {
		goto al
	}
	bM = v
am:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(f == 12) != 0 {
		goto an
	}
	c2 = bL
ao:
	i2 = m.G1
	if i2 == 0 {
		goto ap
	}
	eS = bM
aq:
	bN = eS
	bO = c2
ar:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 13) != 0 {
		goto as
	}
at:
	i5 = m.G1
	if i5 == 0 {
		ca = bN
		cb = aa
		cc = ap
		cd = Y
		aA = Z
		ae = bO
		aB = u
		aC = t
		goto b
	}
	eT = bN
	bP = bO
au:
	i6 = m.G1
	if i6 == 0 {
		goto av
	}
	bQ = eT
	aU = aa
	bR = ap
	aV = Y
	bS = Z
aw:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(f == 14) != 0 {
		goto ax
	}
ay:
	ja = m.G1
	if ja == 0 {
		goto az
	}
	K = bQ
	ab = aU
	eY = bR
	aq = aV
	ar = bS
	eZ = bP
aA:
	jb = m.G1
	if jb == 0 {
		goto aB
	}
	aW = eY
	aX = eZ
aC:
	jc = m.G1
	if jc == 0 {
		goto aD
	}
	bT = aW
aE:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(f == 15) != 0 {
		goto aF
	}
	L = aX
aG:
	jg = m.G1
	if jg == 0 {
		goto aH
	}
	c3 = bT
aI:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(f == 16) != 0 {
		goto aJ
	}
aK:
	jP = m.G1
	if jP == 0 {
		goto aL
	}
	bU = c3
	c5 = L
h:
	jQ = m.G1
	if jQ == 0 {
		goto aM
	}
	e9 = bU
	bV = c5
aN:
	jS = m.G1
	if jS != 0 {
		goto aO
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c)+124))
	fa = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	jU = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	fb = jT
	fc = fa
	fd = fa + jU
aP:
	at = fb
	fe = fc
	bW = bV
	c6 = fd
aQ:
	jV = m.G1
	if jV == 0 {
		goto aR
	}
	aY = fe
	aZ = c6
	a0 = ar
	a1 = u
	a2 = t
aS:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(f == 17) != 0 {
		goto aT
	}
	au = bW
aU:
	kE = m.G1
	if kE != 0 {
		goto aV
	}
	bZ = (K + 2) & 65535
aW:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 18) != 0 {
		goto aX
	}
aY:
	kH = m.G1
	if kH == 0 {
		goto aZ
	}
	ft = bZ
	fu = aY
a0:
	dh = ft
	di = at
	av = fu
	dj = aZ
	a3 = a0
	aw = au
	ax = a1
	ay = a2
i:
	kK = m.G1
	if kK == 0 {
		goto a1
	}
	a5 = dh
	b3 = di
	b4 = av
	b5 = dj
a2:
	kN = m.G1
	if a5 != 0 {
		goto a3
	}
	fx = 1
a4:
	if fx != 0 {
		goto a5
	}
a6:
	kR = m.G1
	if kR == 0 {
		goto a7
	}
	b6 = a5
	b7 = b3
	b8 = b4
	b9 = b5
	dm = a3
a8:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 20) != 0 {
		goto a9
	}
ba:
	kV = m.G1
	if kV == 0 {
		goto bb
	}
	fC = b6
	fD = b8
bc:
	ca = fC
	cb = b7
	cc = fD
	cd = b9
	aA = dm
	ae = aw
	aB = ax
	aC = ay
b:
	kW = m.G1
	if kW == 0 {
		goto bd
	}
	cf = ca
	cg = cb
	a7 = cc
	ch = cd
be:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 21) != 0 {
		goto bf
	}
bg:
	k1 = m.G1
	if k1 != 0 {
		goto bh
	}
	ci = c + 120
bi:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 22) != 0 {
		goto bj
	}
	dn = aB
bk:
	k5 = m.G1
	if k5 == 0 {
		goto bl
	}
	dt = b
	du = ci
	cl = cg
	dv = a7
	dw = ch
	dx = aA
	fS = x
	fT = e
	fU = aC
bm:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(f == 23) != 0 {
		goto bn
	}
	f4 = cl
bo:
	lU = m.G1
	if lU == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 48
	gb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	gd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+36))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(y)+44))
	gn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = gc
	v = gn
	a8 = gd
	dH = ge
	dI = gf
	a9 = gg
	ba = gh
	ag = gi
	aD = gj
	ah = gk
	dJ = gl
	cp = gm
	goto r
a:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = s
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = r
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 48
	m.StepsLeft = d
	return 0
s:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	f = gv
	goto t
u:
	gx = m.G0
	bb = gx - 160
	m.G0 = bb
	gy = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(bb)+128)) = gy
	dK = b + 184
	l6 = *(*int64)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(bb)+120)) = l6
	gz = *(*int32)(unsafe.Add(a, uint32(b+196)))
	bc = base.B2i32(gz != 15)
	c = bb
	e = dK
	goto v
w:
	dL = gA
	goto x
y:
	dM = dL
	goto z
A:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		g = b
		h = v
		i = a8
		j = bc
		k = a9
		l = ba
		n = ag
		o = aD
		p = ah
		q = e
		r = cp
		s = 0
		goto a
	}
	goto B
C:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dN = gE - 32
	bd = base.B2i32(4294967293 < uint32(dN))
	t = dN
	goto D
E:
	if bd != 0 {
		dU = a8
		dV = bd
		dW = a9
		dX = ba
		goto O
	}
	dO = b + 96
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ai = b + 88
	be = dO
	aE = dP
	bf = base.B2i32(dP == 0)
	goto F
G:
	if bf != 0 {
		bh = aE
		ct = bf
		goto f
	}
	cr = aE & 63
	if cr != 0 {
		bh = aE
		ct = cr
		goto f
	}
	bg = b + 16
	cs = cr
	goto H
I:
	m.StepsLeft = d - 1
	Fn9252(m, bg, ai)
	a = m.M
	d = m.StepsLeft
	dQ = 1
	gI = m.G1
	if gI == dQ {
		g = b
		h = v
		i = ai
		j = be
		k = bg
		l = cs
		n = ag
		o = aD
		p = ah
		q = e
		r = t
		s = dQ
		goto a
	}
	goto J
K:
	gK = *(*int32)(unsafe.Add(a, uint32(b+96)))
	dR = gK
	goto L
M:
	dS = bh + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = dS
	l7 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = l7 << 1
	dT = dS
	goto N
P:
	dY = b + 312
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	gN = *(*int32)(unsafe.Add(a, uint32(b+288)))
	bi = dZ
	bj = dY
	N = gN
	bk = base.B2i32(dZ == 0)
	goto Q
R:
	if bk == 0 {
		goto bq
	}
	cu = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	gP = base.B2i32(P == 0)
	if P == 0 {
		cv = gP
		cw = bk
		cx = ag
		cy = ah
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(P+8)))
	bl = gQ - aF
	aG = P + aF
	O = (-12 - aG) & 3
	if uint32(bl) < uint32(O) {
		cv = O
		cw = aF
		cx = bl
		cy = aG
		goto c
	}
	d1 = base.B2i32(uint32(bl-O) < 32)
	if uint32(bl-O) < 32 {
		cv = O
		cw = aF
		cx = d1
		cy = aG
		goto c
	}
	d2 = O + aF + 32
	*(*int32)(unsafe.Add(a, uint32(P+8))) = d2
	z = aG + 12 + O
	cE = O
	cF = d2
	cG = d1
	cH = cu
	cI = aG
	goto g
bq:
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = d0
	z = bi
	cE = bj
	cF = d0
	cG = ag
	cH = aD
	cI = ah
	goto g
c:
	cz = P
	cA = cv
	cB = cw
	cC = cx
	bm = cu
	cD = cy
	goto S
T:
	m.StepsLeft = d - 1
	gS = Fn9069(m, bm, 32, 4)
	a = m.M
	d = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		g = b
		h = v
		i = cz
		j = cA
		k = N
		l = cB
		n = cC
		o = bm
		p = cD
		q = e
		r = t
		s = 2
		goto a
	}
	d3 = gS
	goto U
V:
	d4 = *(*int32)(unsafe.Add(a, uint32(b+296)))
	d5 = 0
	if N == d5 {
		goto br
	}
	gV = *(*int32)(unsafe.Add(a, uint32(N+8)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(N+29))))
	gX = *(*int32)(unsafe.Add(a, uint32(N+12)))
	cJ = gV + 1
	cK = gW
	cL = gX
bs:
	f5 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	*(*int64)(unsafe.Add(a, uint32(z)+21)) = f5
	gY = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+30)) = uint16(gY)
	*(*uint8)(unsafe.Add(a, uint32(z)+29)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(b+288))) = z
	d6 = b + 196
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aH = d7
	aI = base.B2i32(d7 != 18)
	aj = d6
	ak = cJ
	al = cL
	am = d5
	u = cK
	goto W
br:
	cJ = 1
	cK = 0
	cL = d4
	goto bs
X:
	d8 = gZ
	goto Y
Z:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 3) != 0 {
		goto bt
	}
bu:
	g2 = m.G1
	if g2 == 0 {
		goto bv
	}
	bn = aI
bw:
	g5 = m.G1
	if g5 == 0 {
		goto bx
	}
	bo = aH
	bp = bn
	bq = aj
by:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 4) != 0 {
		goto bz
	}
bA:
	g9 = m.G1
	if g9 == 0 {
		goto bB
	}
	aJ = bo
	br = bp
	aK = bq
	aL = ak
	aM = al
	bs = am
bC:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(f == 5) != 0 {
		goto bD
	}
	cV = bs
bE:
	hT = m.G1
	if hT == 0 {
		goto bF
	}
	er = aJ
	es = br
	cW = aK
	aO = aL
	R = aM
	cX = cV
bG:
	hV = m.G1
	if hV == 0 {
		goto bH
	}
	bv = er
	bw = es
bI:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(f == 6) != 0 {
		goto bJ
	}
	an = cX
bK:
	hZ = m.G1
	if hZ == 0 {
		goto bL
	}
	bx = bv
	by = bw
	aP = cW
bM:
	h0 = m.G1
	if by != 0 {
		goto bN
	}
	ew = 1
bO:
	if ew != 0 {
		goto bP
	}
	aQ = bx
bQ:
	h5 = m.G1
	if h5 == 0 {
		goto bR
	}
	aR = aQ
	bz = by
	aS = aP
	aT = aO
bS:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(f == 8) != 0 {
		goto bT
	}
bU:
	ib = m.G1
	if ib == 0 {
		goto bV
	}
	bA = aR
	bB = bz
	S = aS
	T = aT
	U = R
	V = an
j:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 9) != 0 {
		goto bW
	}
bX:
	ie = m.G1
	if ie == 0 {
		goto bY
	}
	cY = bA
	cZ = bB
bZ:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 10) != 0 {
		goto b0
	}
b1:
	iN = m.G1
	if iN == 0 {
		goto b2
	}
	bC = cY
	bD = cZ
	bE = S
	bF = T
	bG = U
	X = V
d:
	iO = m.G1
	if iO != 0 {
		goto b3
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b+192)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	iP = *(*int32)(unsafe.Add(a, uint32(X+8)))
	*(*int32)(unsafe.Add(a, uint32(X+12))) = eG - (c1 + iP)
	eH = X + 36
	eI = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int64)(unsafe.Add(a, uint32(eH))) = base.I64_extend_i32_u(eG-eI)<<32 | base.I64_extend_i32_u(eI-c1)
	eJ = b + 196
	iQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = eJ
	eL = c1
	eM = eH
	eN = iQ
b4:
	bH = eN
	eO = eK
	Y = eL
	Z = eM
	bI = bG
	x = X
	goto aa
bt:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		g = b
		h = v
		i = aH
		j = aI
		k = aj
		l = ak
		n = al
		o = am
		p = u
		q = e
		r = t
		s = 3
		goto a
	}
	goto bu
bv:
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g3
	l8 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = l8
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bn = base.B2i32(g4 != 18)
	goto bw
bx:
	if bn != 0 {
		er = aH
		es = bn
		cW = aj
		aO = ak
		R = al
		cX = am
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = g6
	bp = b + 156
	bq = c + 96
	goto by
bz:
	m.StepsLeft = d - 1
	Fn9144(m, bp, bo, bq)
	a = m.M
	d = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = b
		h = v
		i = bo
		j = bp
		k = bq
		l = ak
		n = al
		o = am
		p = u
		q = e
		r = t
		s = 4
		goto a
	}
	goto bA
bB:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eb = *(*int32)(unsafe.Add(a, uint32(b+172)))
	cM = ea - eb
	ec = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if ec != 0 {
		goto b5
	}
	ee = d9 - eb
b6:
	ef = b + 28
	hd = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = hd + 1
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ee - cM
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d9 - ea
	f6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = f6
	he = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f6
	l9 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = mb
	aJ = he
	br = c + 88
	aK = c + 80
	aL = eg
	aM = c + 72
	bs = c - -64
	goto bC
b5:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ed = *(*int32)(unsafe.Add(a, uint32(ha+ec<<2-4)))
	hb = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	hc = *(*int32)(unsafe.Add(a, uint32(ed+8)))
	ee = hb + hc
	goto b6
bD:
	aN = 0
	hg = m.G1
	if hg == 2 {
		goto b7
	}
	bt = aJ
	cN = aL
	cO = br
	cP = aN
	cQ = aK
	cR = aM
	cS = bs
	eh = aN
	cT = aN
b8:
	hu = m.G1
	if hu == 2 {
		goto b9
	}
	ei = aN
ca:
	hB = m.G1
	if hB == 0 {
		goto cb
	}
	Q = eh
	ek = aN
cc:
	hC = m.G1
	if hC == 0 {
		goto cd
	}
ce:
	hE = m.G1
	en = 0
	if base.B2i32(hE == en)|base.B2i32(ei == en) != 0 {
		goto cf
	}
	eo = Q
cg:
	F = eo
ch:
	hH = m.G1
	if hH == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hS = m.G1
	if hS == 1 {
		g = b
		h = v
		i = aJ
		j = br
		k = aK
		l = aL
		n = aM
		o = bs
		p = u
		q = e
		r = t
		s = 5
		goto a
	}
	cV = ep
	goto bE
b7:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 36
	hk = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(I)))
	hm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(I)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(I)+24))
	hr = *(*int32)(unsafe.Add(a, uint32(I)+28))
	hs = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ht = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bt = hl
	cN = ht
	cO = hn
	cP = ho
	cQ = hp
	cR = hq
	cS = hr
	eh = hs
	cT = hm
	goto b8
cj:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = cS
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = Q
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 36
	ep = 0
	goto k
b9:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	ei = hA
	goto ca
cb:
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	Q = ej
	ek = base.B2i32(ej == 0)
	goto cc
cd:
	if ek != 0 {
		goto l
	}
	hD = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	el = hD - cU
	em = Q + cU
	bu = (-12 - em) & 3
	if uint32(el) < uint32(bu) {
		goto l
	}
	if !(uint32(el-bu) < 44) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = bu + cU + 44
		F = bu + (em + 12)
		goto ch
	}
l:
	goto ce
cf:
	m.StepsLeft = d - 1
	hF = Fn9069(m, bt, 44, 4)
	a = m.M
	d = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto cj
	}
	eo = hF
	goto cg
ci:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cN
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(cT)
	hI = 16
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(hI)
	mc = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(F)+36)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = md
	me = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = mf
	ep = F
	goto k
bF:
	eq = b + 481
	hU = 1
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(hU)
	bA = aJ
	bB = eq
	S = aK
	T = aL
	U = aM
	V = cV
	goto j
bH:
	bv = (v + 1) & 65535
	bw = c + 104
	goto bI
bJ:
	et = 1
	m.StepsLeft = d - 1
	hX = Fn9400(m, b, et, bw, 0, bv)
	a = m.M
	d = m.StepsLeft
	hY = m.G1
	if hY == et {
		g = b
		h = v
		i = bv
		j = bw
		k = cW
		l = aO
		n = R
		o = cX
		p = u
		q = e
		r = t
		s = 6
		goto a
	}
	an = hX
	goto bK
bL:
	eu = b + 196
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bx = ev
	by = base.B2i32(ev != 15)
	aP = eu
	goto bM
bN:
	ew = h0
	goto bO
bP:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 7) != 0 {
		goto ck
	}
cl:
	h3 = m.G1
	if h3 != 0 {
		goto cm
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ex = h4
cn:
	aQ = ex
	goto bQ
ck:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		g = b
		h = v
		i = bx
		j = by
		k = aP
		l = aO
		n = R
		o = an
		p = u
		q = e
		r = t
		s = 7
		goto a
	}
	goto cl
cm:
	ex = bx
	goto cn
bR:
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(h6)
	h7 = base.B2i32(aQ == 18)
	if aQ == 18 {
		bA = aQ
		bB = h7
		S = aP
		T = aO
		U = R
		V = an
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b+192)))
	h8 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aR = ey
	bz = b + 4
	aS = b + 276
	aT = ey - h8
	goto bS
bT:
	m.StepsLeft = d - 1
	Fn9114(m, bz, aS, aT, 0, 36)
	a = m.M
	d = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = b
		h = v
		i = aR
		j = bz
		k = aS
		l = aT
		n = R
		o = an
		p = u
		q = e
		r = t
		s = 8
		goto a
	}
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	ez = b + 188
	*(*int32)(unsafe.Add(a, uint32(ez))) = aR
	bC = aR
	bD = ez
	bE = aS
	bF = aT
	bG = R
	X = an
	goto d
bW:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	id = m.G1
	if id == 1 {
		g = b
		h = v
		i = bA
		j = bB
		k = S
		l = T
		n = U
		o = V
		p = u
		q = e
		r = t
		s = 9
		goto a
	}
	goto bX
bY:
	W = *(*int32)(unsafe.Add(a, uint32(b+184)))
	ig = base.B2i32(uint32(W-17) < 2)
	if uint32(W-17) < 2 {
		bC = W
		bD = ig
		bE = S
		bF = T
		bG = U
		X = V
		goto d
	}
	eA = base.B2i32(W == 0)
	if W == 0 {
		bC = W
		bD = eA
		bE = S
		bF = T
		bG = U
		X = V
		goto d
	}
	cY = W
	cZ = eA
	goto bZ
b0:
	eB = 0
	ii = m.G1
	if ii == 2 {
		goto co
	}
	eC = eB
cp:
	ip = m.G1
	if ip == 2 {
		goto cq
	}
	eD = eB
cr:
	iw = m.G1
	if iw == 0 {
		goto cs
	}
	c0 = eC
ct:
	iy = m.G1
	eE = 0
	if base.B2i32(iy == eE)|base.B2i32(eD == eE) != 0 {
		goto cu
	}
cv:
	iB = m.G1
	if iB == 0 {
		goto cw
	}
cx:
	iM = m.G1
	if iM == 1 {
		g = b
		h = v
		i = cY
		j = cZ
		k = S
		l = T
		n = U
		o = V
		p = u
		q = e
		r = t
		s = 10
		goto a
	}
	goto b1
co:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	eC = io
	goto cp
cy:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	eF = 4
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + eF
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = c0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + eF
	goto cx
cq:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	eD = iv
	goto cr
cs:
	ix = m.G0
	ao = ix - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 2950
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 16795501
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(ao))) = 16948800
	c0 = ao
	goto ct
cu:
	m.StepsLeft = d - 1
	iz = Fn9710(m, 18698112, 17008085, c0)
	a = m.M
	d = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cy
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	eK = bD
	eL = bE
	eM = bF
	eN = bC
	goto b4
ab:
	bJ = eO
	goto ac
ad:
	eP = iR
	goto ae
af:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(f == 11) != 0 {
		goto cz
	}
cA:
	goto ag
cz:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		g = b
		h = v
		i = bH
		j = bJ
		k = Y
		l = Z
		n = bI
		o = x
		p = u
		q = e
		r = t
		s = 11
		goto a
	}
	goto cA
ah:
	iW = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aa = iW
	bK = base.B2i32(uint32(t) < 4294967294)
	goto ai
aj:
	if bK != 0 {
		K = v
		ab = aa
		eY = bK
		aq = Y
		ar = Z
		eZ = bI
		goto aA
	}
	ap = base.B2i32(aa == 2)
	bL = 0
	goto ak
al:
	if ap != 0 {
		bN = v
		bO = bL
		goto ar
	}
	bM = (v + 1) & 65535
	goto am
an:
	m.StepsLeft = d - 1
	i0 = Fn9259(m, b, 2, bM)
	a = m.M
	d = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		g = b
		h = bM
		i = aa
		j = ap
		k = Y
		l = Z
		n = bL
		o = x
		p = u
		q = e
		r = t
		s = 12
		goto a
	}
	c2 = i0
	goto ao
ap:
	eQ = *(*int32)(unsafe.Add(a, uint32(b+196)))
	eR = base.B2i32(eQ != 2)
	if eQ != 2 {
		eT = eR
		bP = c2
		goto au
	}
	eS = eR
	goto aq
as:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		g = b
		h = bN
		i = aa
		j = ap
		k = Y
		l = Z
		n = bO
		o = x
		p = u
		q = e
		r = t
		s = 13
		goto a
	}
	goto at
av:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+124))
	i7 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bQ = b + 4
	aU = eV - eU
	bR = b + 276
	aV = eU - i7
	bS = eV
	goto aw
ax:
	m.StepsLeft = d - 1
	Fn9114(m, bQ, bR, aV, aU, 37)
	a = m.M
	d = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = b
		h = bQ
		i = aU
		j = bR
		k = aV
		l = bS
		n = bP
		o = x
		p = u
		q = e
		r = t
		s = 14
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	eW = b + 188
	eX = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	ca = eW
	cb = aU
	cc = eX
	cd = aV
	aA = bS
	ae = bP
	aB = u
	aC = t
	goto b
aB:
	aW = ab - 7
	aX = 0
	goto aC
aD:
	switch aW {
	case 0, 2:
		dh = K
		di = ab
		av = aW
		dj = aq
		a3 = ar
		aw = aX
		ax = u
		ay = t
		goto i
	default:
	case 3, 5:
		bU = aW
		c5 = aX
		goto h
	}
	bT = (K + 1) & 65535
	goto aE
aF:
	m.StepsLeft = d - 1
	je = Fn9259(m, b, 3, bT)
	a = m.M
	d = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		g = b
		h = K
		i = ab
		j = bT
		k = aq
		l = ar
		n = aX
		o = x
		p = u
		q = e
		r = t
		s = 15
		goto a
	}
	L = je
	goto aG
aH:
	jh = *(*int32)(unsafe.Add(a, uint32(b+196)))
	e0 = jh - 10
	switch e0 {
	case 0, 2:
	default:
		dh = K
		di = ab
		av = e0
		dj = aq
		a3 = ar
		aw = L
		ax = u
		ay = t
		goto i
	}
	ji = base.B2i32(L == 0)
	if L == 0 {
		bU = ji
		c5 = L
		goto h
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	e2 = base.B2i32(e1 == 141)
	if e1 == 141 {
		e9 = e2
		bV = L
		goto aN
	}
	c3 = e2
	goto aI
aJ:
	e3 = 0
	jk = m.G1
	if jk == 2 {
		goto cB
	}
	e4 = e3
cC:
	jr = m.G1
	if jr == 2 {
		goto cD
	}
	e5 = e3
cE:
	jy = m.G1
	if jy == 0 {
		goto cF
	}
	c4 = e4
cG:
	jA = m.G1
	e6 = 0
	if base.B2i32(jA == e6)|base.B2i32(e5 == e6) != 0 {
		goto cH
	}
cI:
	jD = m.G1
	if jD == 0 {
		goto cJ
	}
cK:
	jO = m.G1
	if jO == 1 {
		g = b
		h = K
		i = ab
		j = c3
		k = aq
		l = ar
		n = L
		o = x
		p = u
		q = e
		r = t
		s = 16
		goto a
	}
	goto aK
cB:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	e4 = jq
	goto cC
cL:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = 0
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	e7 = 4
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + e7
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = c4
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + e7
	goto cK
cD:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	e5 = jx
	goto cE
cF:
	jz = m.G0
	as = jz - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 15614
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 16852261
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 16906871
	*(*int32)(unsafe.Add(a, uint32(as))) = 16969537
	c4 = as
	goto cG
cH:
	m.StepsLeft = d - 1
	jB = Fn9710(m, 18698112, 17008085, c4)
	a = m.M
	d = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto cL
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	jR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	e8 = 0
	at = jR
	fe = bU
	bW = e8
	c6 = e8
	goto aQ
aO:
	fb = ab
	fc = e9
	fd = aq
	goto aP
aR:
	ff = b + 28
	jW = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = jW + 1
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	co = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = co
	jX = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = co
	mg = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mg
	aY = fg
	aZ = jX
	a0 = c + 56
	a1 = c + 48
	a2 = c + 40
	goto aS
aT:
	ac = 0
	jZ = m.G1
	if jZ == 2 {
		goto cM
	}
	bX = aZ
	c7 = aY
	c8 = a0
	c9 = a1
	da = bW
	db = a2
	fh = ac
	dc = ac
	dd = ac
	de = ac
	df = ac
cN:
	kf = m.G1
	if kf == 2 {
		goto cO
	}
	fi = ac
cP:
	km = m.G1
	if km == 0 {
		goto cQ
	}
	ad = fh
	fk = ac
cR:
	kn = m.G1
	if kn == 0 {
		goto cS
	}
cT:
	kp = m.G1
	fn = 0
	if base.B2i32(kp == fn)|base.B2i32(fi == fn) != 0 {
		goto cU
	}
	fo = ad
cV:
	A = fo
cW:
	ks = m.G1
	if ks == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kD = m.G1
	if kD == 1 {
		g = b
		h = K
		i = at
		j = aY
		k = aZ
		l = a0
		n = bW
		o = x
		p = a1
		q = e
		r = a2
		s = 17
		goto a
	}
	au = fp
	goto aU
cM:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 44
	j3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(C)))
	j5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	j9 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	ka = *(*int32)(unsafe.Add(a, uint32(C)+28))
	kb = *(*int32)(unsafe.Add(a, uint32(C)+32))
	kc = *(*int32)(unsafe.Add(a, uint32(C)+36))
	kd = *(*int32)(unsafe.Add(a, uint32(C)+40))
	ke = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bX = j4
	c7 = ke
	c8 = j6
	c9 = j7
	da = j8
	db = kc
	fh = kd
	dc = kb
	dd = ka
	de = j9
	df = j5
	goto cN
cY:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = 0
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = de
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = dd
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dc
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = db
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ad
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 44
	fp = 0
	goto m
cO:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	fi = kl
	goto cP
cQ:
	fj = *(*int32)(unsafe.Add(a, uint32(bX)))
	ad = fj
	fk = base.B2i32(fj == 0)
	goto cR
cS:
	if fk != 0 {
		goto n
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	fl = ko - dg
	fm = ad + dg
	bY = (-12 - fm) & 3
	if uint32(fl) < uint32(bY) {
		goto n
	}
	if !(uint32(fl-bY) < 48) {
		*(*int32)(unsafe.Add(a, uint32(ad+8))) = bY + dg + 48
		A = bY + (fm + 12)
		goto cW
	}
n:
	goto cT
cU:
	m.StepsLeft = d - 1
	kq = Fn9069(m, bX, 48, 4)
	a = m.M
	d = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		goto cY
	}
	fo = kq
	goto cV
cX:
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = dc
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = dd
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = de
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c7
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(df)
	kt = 11
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(kt)
	mh = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = mj
	fp = A
	goto m
aV:
	bZ = K
	goto aW
aX:
	fq = 0
	m.StepsLeft = d - 1
	Fn9386(m, b, fq, fq, au, 3, bZ)
	a = m.M
	d = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		g = b
		h = bZ
		i = at
		j = aY
		k = aZ
		l = a0
		n = au
		o = x
		p = a1
		q = e
		r = a2
		s = 18
		goto a
	}
	goto aY
aZ:
	kI = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(au+8))) = at - kI
	fr = au + 12
	kJ = *(*int32)(unsafe.Add(a, uint32(b+204)))
	fs = kJ - at
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	ft = fr
	fu = fs
	goto a0
a1:
	dk = b + 96
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl == 0 {
		b0 = dl
		b1 = av
		b2 = dk
		goto e
	}
	az = dl - 1
	*(*int32)(unsafe.Add(a, uint32(dk))) = az
	a4 = b + 88
	mk = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = int64(uint64(mk) >> 1)
	if az == 0 {
		b0 = az
		b1 = av
		b2 = a4
		goto e
	}
	if az&63 != 0 {
		b0 = az
		b1 = av
		b2 = a4
		goto e
	}
	fv = int32(uint32(az) >> 3)
	kL = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fw = fv + kL - 8
	ml = *(*int64)(unsafe.Add(a, uint32(fw)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = ml
	b0 = fv
	b1 = fw
	b2 = a4
e:
	kM = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a5 = base.B2i32(kM != 9)
	b3 = b0
	b4 = b1
	b5 = b2
	goto a2
a3:
	fx = kN
	goto a4
a5:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(f == 19) != 0 {
		goto cZ
	}
c0:
	kQ = m.G1
	if kQ == 0 {
		ca = a5
		cb = b3
		cc = b4
		cd = b5
		aA = a3
		ae = aw
		aB = ax
		aC = ay
		goto b
	}
	goto a6
cZ:
	m.StepsLeft = d - 1
	Fn9258(m, b)
	a = m.M
	d = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		g = b
		h = a5
		i = b3
		j = b4
		k = b5
		l = a3
		n = aw
		o = x
		p = ax
		q = e
		r = ay
		s = 19
		goto a
	}
	goto c0
a7:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+124))
	kS = *(*int32)(unsafe.Add(a, uint32(b+172)))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b6 = b + 4
	b7 = fz - fy
	b8 = b + 276
	b9 = fy - kS
	dm = fz
	goto a8
a9:
	m.StepsLeft = d - 1
	Fn9114(m, b6, b8, b9, b7, 38)
	a = m.M
	d = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		g = b
		h = b6
		i = b7
		j = b8
		k = b9
		l = dm
		n = aw
		o = x
		p = ax
		q = e
		r = ay
		s = 20
		goto a
	}
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	fA = b + 188
	fB = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	fC = fA
	fD = fB
	goto bc
bd:
	kX = *(*int32)(unsafe.Add(a, uint32(b+288)))
	ce = kX
c1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if a6 != 0 {
		goto c2
	}
	fE = ce
c3:
	cf = c + 136
	cg = fE
	a7 = base.B2i32(a6 == 0)
	ch = a6
	goto be
c2:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(ce+30))))
	if kY != 1 {
		ce = a6
		goto c1
	}
	fE = a6
	goto c3
bf:
	m.StepsLeft = d - 1
	Fn9261(m, b, cf, a7)
	a = m.M
	d = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		g = b
		h = cf
		i = cg
		j = a7
		k = ch
		l = aA
		n = ae
		o = x
		p = aB
		q = e
		r = aC
		s = 21
		goto a
	}
	goto bg
bh:
	ci = cf
	goto bi
bj:
	m.StepsLeft = d - 1
	k3 = Fn9402(m, b, x, ci, e)
	a = m.M
	d = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		g = b
		h = ci
		i = cg
		j = a7
		k = ch
		l = aA
		n = ae
		o = x
		p = aB
		q = e
		r = aC
		s = 22
		goto a
	}
	dn = k3
	goto bk
bl:
	fF = b + 288
	cj = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = cj + 4
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	do = b + 296
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if uint32(fH) < uint32(dp) {
		goto c4
	}
	fM = fH
c5:
	*(*int32)(unsafe.Add(a, uint32(do))) = fM
	la = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = la
	fN = b + 312
	lb = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = lb
	*(*int32)(unsafe.Add(a, uint32(fN))) = cj
	fO = b + 28
	lc = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = lc + 1
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(b+192)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fQ - dq
	dr = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ds = dq - dr
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ds
	fR = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fQ - fR
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fR - dr
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ds
	ld = *(*int32)(unsafe.Add(a, uint32(b)))
	le = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = le - dq
	mm = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mp
	dt = ld
	du = c + 32
	cl = c + 16
	dv = c + 24
	dw = fP
	dx = c + 8
	fS = dr
	fT = ds
	fU = do
	goto bm
c4:
	k6 = *(*int32)(unsafe.Add(a, uint32(b+292)))
	fI = 24
	k7 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	ck = k6 + dp*fI - fI
	fJ = dp
c6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	k9 = *(*int32)(unsafe.Add(a, uint32(ck+20)))
	*(*int32)(unsafe.Add(a, uint32(k7+k8<<2))) = k9
	fK = *(*int32)(unsafe.Add(a, uint32(fG)))
	fL = fJ - 1
	if uint32(fK) < uint32(fL) {
		ck = ck - 24
		fJ = fL
		goto c6
	}
	fM = fK
	goto c5
bn:
	lg = m.G1
	if lg == 2 {
		goto c7
	}
	cm = dt
	dy = dw
	fV = w
	dz = du
	dA = dv
	dB = dn
	dC = ae
	dD = cl
	dE = dx
	dF = w
c8:
	lv = m.G1
	if lv == 2 {
		goto c9
	}
	fW = w
da:
	lC = m.G1
	if lC == 0 {
		goto db
	}
	af = fV
	fY = w
dc:
	lD = m.G1
	if lD == 0 {
		goto dd
	}
de:
	lF = m.G1
	f1 = 0
	if base.B2i32(lF == f1)|base.B2i32(fW == f1) != 0 {
		goto df
	}
	f2 = af
dg:
	E = f2
dh:
	lI = m.G1
	if lI == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lT = m.G1
	if lT == 1 {
		g = dt
		h = du
		i = cl
		j = dv
		k = dw
		l = dx
		n = ae
		o = fS
		p = dn
		q = fT
		r = fU
		s = 23
		goto a
	}
	f4 = f3
	goto bo
c7:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 40
	lk = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = *(*int32)(unsafe.Add(a, uint32(G)))
	lm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(G)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(G)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(G)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(G)+24))
	lr = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ls = *(*int32)(unsafe.Add(a, uint32(G)+32))
	lt = *(*int32)(unsafe.Add(a, uint32(G)+36))
	lu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = ll
	dy = lu
	fV = lt
	dz = ln
	dA = lo
	dB = lp
	dC = lq
	dD = lr
	dE = ls
	dF = lm
	goto c8
dj:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = dC
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = dD
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = dE
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = af
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 40
	f3 = 0
	goto o
c9:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	fW = lB
	goto da
db:
	fX = *(*int32)(unsafe.Add(a, uint32(cm)))
	af = fX
	fY = base.B2i32(fX == 0)
	goto dc
dd:
	if fY != 0 {
		goto p
	}
	lE = *(*int32)(unsafe.Add(a, uint32(af+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(af+8)))
	fZ = lE - dG
	f0 = af + dG
	cn = (-12 - f0) & 3
	if uint32(fZ) < uint32(cn) {
		goto p
	}
	if !(uint32(fZ-cn) < 48) {
		*(*int32)(unsafe.Add(a, uint32(af+8))) = cn + dG + 48
		E = cn + (f0 + 12)
		goto dh
	}
p:
	goto de
df:
	m.StepsLeft = d - 1
	lG = Fn9069(m, cm, 48, 4)
	a = m.M
	d = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dj
	}
	f2 = lG
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = dC
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = dB
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dy
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(dF)
	lJ = 14
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(lJ)
	mq = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(dA)))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = mt
	f3 = E
	goto o
bp:
	m.G0 = c + 160
	m.StepsLeft = d
	return f4
}
func Fn9334(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, gN, gO, gP, gQ, gR, B, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, e, ay, eE, eF, eG, ab, eH, ac, ad, ae, af, v int32
	var w, g5, g6, g7, g8, g9, ha, hb, f, hc, hd, eI, eJ, eK, ag, b int32
	var V, Q, he, hf, eL, hg, eM, eN, hh, eO, eP, hi, eQ, eR, hj, eS int32
	var eT, eU, aS, bp, bq, az, br, aT, aU, aV, aW, hk, eV, da, hl, hm int32
	var hn, ho, hp, R, hq, hr, hs, ht, hu, hv, hw, hx, hy, bs, db, dc int32
	var dd, de, df, dg, dh, eW, hz, hA, hB, hC, hD, hE, hF, eX, hG, eY int32
	var ah, eZ, hH, hI, di, e0, e1, bt, hJ, e2, hK, hL, e3, L, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, S, hU, hV, hW, e4, hX, aX, hY, e5, e6 int32
	var dj, hZ, bu, bv, dk, e7, e8, dl, dm, dn, do, h0, e9, h1, h2, aY int32
	var bw, fa, fb, fc, fd, dp, dq, ai, h3, dr, fe, h4, ds, h5, dt, aj int32
	var aZ, ak, h6, h7, h8, h9, ff, ia, a0, W, bx, al, ib, du, fg, by int32
	var dv, ic, id, ie, fh, ig, fi, ih, fj, fk, fl, a1, N, bz, ii, a2 int32
	var ij, fm, ik, il, im, in, fn, io, bA, bB, bC, bD, ip, iq, ir, fo int32
	var fp, fq, fr, fs, ft, is, it, fu, iu, iv, fv, fw, iw, ix, K, iy int32
	var iz, fx, am, dw, iA, iB, iC, bE, iD, iE, iF, fy, iG, C, fz, iH int32
	var fA, fB, fC, dx, fD, iI, bF, bG, bH, bI, bJ, bK, dy, iJ, iK, iL int32
	var iM, iN, iO, X, iP, iQ, iR, iS, iT, iU, iV, iW, dz, fE, dA, bL int32
	var dB, dC, dD, dE, iX, iY, iZ, i0, i1, i2, i3, fF, i4, fG, an, fH int32
	var i5, i6, dF, fI, fJ, bM, i7, fK, i8, i9, fL, T, ja, jb, jc, jd int32
	var je, jf, jg, jh, Y, ji, jj, jk, fM, jl, dG, jm, d, fN, bN, dH int32
	var dI, dJ, dK, dL, E, F, jn, fO, dM, jo, jp, jq, fP, jr, fQ, fR int32
	var js, y, O, G, H, x, I, J, jt, ju, jv, jw, jx, jy, dN, jz int32
	var dO, jA, jB, jC, fS, jD, fT, fU, bO, fV, jE, fW, jF, jG, a3, ao int32
	var aA, bP, aB, aC, bQ, jH, jI, fX, jJ, bR, bS, bT, jK, jL, jM, jN int32
	var jO, jP, bU, jQ, jR, jS, jT, bV, dP, dQ, dR, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, fY, fZ, j2, j3, f0, j4, j5, j6, j7, j8, j9, ka, bW int32
	var kb, kc, kd, f1, ke, dS, kf, f2, a4, bX, bY, bZ, kg, b0, kh, b1 int32
	var ki, kj, kk, kl, km, aD, kn, ko, kp, kq, kr, ks, b2, dT, dU, dV int32
	var f3, dW, kt, ku, kv, kw, kx, ky, kz, f4, kA, f5, ap, f6, kB, kC int32
	var dX, f7, f8, b3, kD, f9, kE, kF, ga, aq, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, aE, kO, kP, kQ, gb, kR, dY, kS, b4, aF, a5, a6, a7, a8 int32
	var a9, ba, bb, kT, kU, kV, kW, kX, dZ, kY, b5, aG, bc, bd, be, bf int32
	var bg, bh, bi, kZ, k0, k1, k2, k3, d0, k4, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, k5, k6, k7, cf, d1, d2, d3, d4, d5, d6, d7, d8, k8 int32
	var gc, gd, ge, cg, ch, gf, gg, d9, ea, eb, ec, k9, la, ci, cj, ck int32
	var lb, lc, ld, gh, gi, gj, cl, cm, cn, co, cp, cq, le, lf, lg, gk int32
	var lh, gl, li, cr, bj, bk, lj, bl, lk, ll, lm, ln, lo, aH, lp, lq int32
	var lr, ls, lt, lu, cs, ed, ee, ef, gm, eg, lv, lw, lx, ly, lz, lA int32
	var lB, gn, lC, gp, ar, gq, lD, lE, eh, gr, gs, ct, lF, gt, lG, lH int32
	var gu, as, lI, lJ, lK, lL, lM, lN, lO, lP, aI, lQ, lR, lS, gv, lT int32
	var ei, lU, bm, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, lV, lW int32
	var lX, ej, lY, bn, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, lZ int32
	var l2, at, gw, gx, gy, gz, ek, el, em, en, eo, ep, eq, l3, er, l4 int32
	var l5, cQ, cR, es, cS, cT, l6, l7, l8, aJ, cU, cV, bo, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, l9, ma, mb, mc, md, gA, U, Z, P, z, aK int32
	var aL, au, aM, aN, aO, aP, aQ, aR, me, gB, mf, gC, mg, et, mh, mi int32
	var mj, eu, ev, ew, ex, mk, c4, ml, mm, mn, mo, mp, av, mq, mr, ms int32
	var mt, mu, mv, mw, ey, gD, c5, ez, eA, eB, eC, mx, my, mz, mA, mB int32
	var mC, mD, gE, mE, gF, aw, gG, mF, mG, eD, gH, gI, c6, mH, gJ, mI int32
	var mJ, gK, aa, mK, mL, mM, mN, mO, mP, mQ, mR, ax, mS, mT, mU, gL int32
	var mV, gM, c7, c8, mW, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, mX, mY, mZ, m0, m1, m2, D, m3, m4, m5 int32
	var c9, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int64
	var nl, nm, nn, no, np, nq, nr int64
	A = 0
	gN = m.G1
	if gN == 2 {
		goto s
	}
	e = l0
	ay = l1
	eE = A
	eF = A
	eG = A
	ab = A
	eH = A
	ac = A
	ad = A
	ae = A
	af = A
	v = A
	w = A
t:
	g5 = m.G1
	if g5 == 2 {
		goto u
	}
	f = A
v:
	hc = m.G1
	if hc == 0 {
		goto w
	}
	ag = eE
	b = eF
	V = eG
	Q = eH
x:
	he = m.G1
	if he == 0 {
		goto y
	}
	aS = ay
	bp = ag
	bq = V
	az = ab
	br = Q
	aT = ac
	aU = ad
	aV = ae
	aW = af
z:
	hk = m.G1
	eV = 0
	if base.B2i32(hk == eV)|base.B2i32(f == eV) != 0 {
		goto A
	}
	aX = bp
B:
	hY = m.G1
	if hY == 0 {
		goto C
	}
	dl = aS
	dm = bq
	dn = az
	do = br
D:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	h2 = m.G1
	if h2 == 0 {
		c7 = aX
		c8 = b
		goto d
	}
	aY = dl
	bw = aX
	fa = dm
	fb = dn
	fc = do
	fd = aT
	dp = aU
	dq = aV
	ai = aW
G:
	h3 = m.G1
	if h3 == 0 {
		goto H
	}
	dt = fa
	aj = fb
	aZ = fc
	ak = fd
I:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	h8 = m.G1
	if h8 == 0 {
		goto L
	}
	a0 = bw
	W = dt
	bx = dp
	al = dq
M:
	ib = m.G1
	if ib == 0 {
		goto N
	}
	by = aY
	dv = bx
O:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	fh = aZ
Q:
	ig = m.G1
	if ig == 0 {
		goto R
	}
	fj = by
	fk = a0
S:
	fl = fj
	a1 = fk
	N = fh
	bz = dv
T:
	ii = m.G1
	if ii == 0 {
		goto U
	}
	a2 = fl
V:
	ij = m.G1
	if a2 != 0 {
		goto W
	}
	fm = 1
X:
	if fm != 0 {
		goto Y
	}
Z:
	in = m.G1
	if in == 0 {
		goto aa
	}
	bA = a2
	bB = a1
	bC = aj
	bD = ak
ab:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	ir = m.G1
	if ir == 0 {
		goto ae
	}
	fp = bA
af:
	fq = fp
	fr = bB
	fs = bC
	ft = bD
ag:
	is = m.G1
	if is == 0 {
		goto ah
	}
	bF = e
	bG = fq
	bH = fr
	bI = W
	bJ = fs
	bK = ft
	dy = bz
ai:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	dG = bH
ak:
	jm = m.G1
	if jm == 0 {
		c7 = dG
		c8 = b
		goto d
	}
	d = bF
	fN = bG
	bN = dG
	dH = bI
	dI = bJ
	dJ = N
	dK = bK
	dL = dy
	E = al
	F = ai
al:
	jn = m.G1
	if jn == 0 {
		goto am
	}
	dM = fN
an:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
ap:
	jq = m.G1
	if jq == 0 {
		goto aq
	}
	y = dM
	O = bN
	G = dH
	H = dI
	x = dJ
	I = dK
	J = dL
ar:
	jt = m.G1
	if jt == 0 {
		goto as
	}
at:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
av:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	dN = O
ax:
	jz = m.G1
	if jz == 0 {
		U = d
		Z = y
		P = dN
		z = b
		aK = G
		aL = H
		au = x
		aM = I
		aN = J
		aO = E
		aP = F
		aQ = v
		aR = w
		goto c
	}
	dO = dN
ay:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	jC = m.G1
	if jC == 0 {
		goto aB
	}
	a3 = dO
	ao = G
	aA = H
	bP = I
	aB = J
	aC = E
	bQ = F
aC:
	jH = m.G1
	if jH == 0 {
		goto aD
	}
	bR = bQ
	bS = v
	bT = w
aE:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(f == 11) != 0 {
		goto aF
	}
	dS = bP
aG:
	kf = m.G1
	if kf == 0 {
		goto aH
	}
aI:
	f2 = a3
	a4 = dS
	bX = bR
	bY = bS
	bZ = bT
aJ:
	kg = m.G1
	if kg == 0 {
		goto aK
	}
	b0 = f2
aL:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
	dY = b0
aN:
	kS = m.G1
	if kS == 0 {
		U = d
		Z = y
		P = dY
		z = b
		aK = ao
		aL = aA
		au = x
		aM = a4
		aN = aB
		aO = aC
		aP = bX
		aQ = bY
		aR = bZ
		goto c
	}
	b4 = dY
	aF = ao
	a5 = aA
	a6 = a4
	a7 = aB
	a8 = aC
	a9 = bX
	ba = bY
	bb = bZ
aO:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 13) != 0 {
		goto aP
	}
aQ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(f == 14) != 0 {
		goto aR
	}
	dZ = b4
aS:
	kY = m.G1
	if kY == 0 {
		U = d
		Z = y
		P = dZ
		z = b
		aK = aF
		aL = a5
		au = x
		aM = a6
		aN = a7
		aO = a8
		aP = a9
		aQ = ba
		aR = bb
		goto c
	}
	b5 = dZ
	aG = aF
	bc = a5
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
aT:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 15) != 0 {
		goto aU
	}
aV:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(f == 16) != 0 {
		goto aW
	}
	d0 = b5
aX:
	k4 = m.G1
	if k4 == 0 {
		U = d
		Z = y
		P = d0
		z = b
		aK = aG
		aL = bc
		au = x
		aM = bd
		aN = be
		aO = bf
		aP = bg
		aQ = bh
		aR = bi
		goto c
	}
	b6 = d0
	b7 = aG
	b8 = bc
	b9 = bd
	ca = be
	cb = bf
	cc = bg
	cd = bh
	ce = bi
aY:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(f == 17) != 0 {
		goto aZ
	}
a0:
	k7 = m.G1
	if k7 == 0 {
		gh = b6
		gi = b7
		gj = b8
		cl = b9
		cm = ca
		cn = cb
		co = cc
		cp = cd
		cq = ce
		goto a1
	}
	cf = b6
	d1 = b7
	d2 = b8
	d3 = b9
	d4 = ca
	d5 = cb
	d6 = cc
	d7 = cd
	d8 = ce
a2:
	k8 = m.G1
	if k8 == 0 {
		goto a3
	}
	gd = cf
a4:
	ge = gd
	cg = d1
	ch = d2
	gf = d3
	gg = d4
	d9 = d5
	ea = d6
	eb = d7
	ec = d8
a5:
	k9 = m.G1
	if k9 == 0 {
		goto a6
	}
	ci = ge
	cj = gf
	ck = gg
a7:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(f == 18) != 0 {
		goto a8
	}
a9:
	ld = m.G1
	if ld == 0 {
		goto ba
	}
bb:
	gh = ci
	gi = cg
	gj = ch
	cl = cj
	cm = ck
	cn = d9
	co = ea
	cp = eb
	cq = ec
a1:
	le = m.G1
	if le == 0 {
		goto bc
	}
	cr = gh
	bj = gi
	bk = gj
bd:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(f == 19) != 0 {
		goto be
	}
	ei = cr
bf:
	lU = m.G1
	if lU == 0 {
		U = d
		Z = y
		P = ei
		z = b
		aK = bj
		aL = bk
		au = x
		aM = cl
		aN = cm
		aO = cn
		aP = co
		aQ = cp
		aR = cq
		goto c
	}
	bm = d
	cu = y
	cv = ei
	cw = bj
	cx = bk
	cy = x
	cz = cl
	cA = cm
	cB = cn
	cC = co
	cD = cp
	cE = cq
bg:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(f == 20) != 0 {
		goto bh
	}
	ej = cu
bi:
	lY = m.G1
	if lY == 0 {
		at = bm
		gw = ej
		gx = cv
		gy = cw
		gz = cx
		ek = cy
		el = cz
		em = cA
		en = cB
		eo = cC
		ep = cD
		eq = cE
		goto bj
	}
	bn = bm
	cF = ej
	cG = cv
	cH = cw
	cI = cx
	cJ = cy
	cK = cz
	cL = cA
	cM = cB
	cN = cC
	cO = cD
	cP = cE
f:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(f == 21) != 0 {
		goto bk
	}
bl:
	at = bn
	gw = cF
	gx = cG
	gy = cH
	gz = cI
	ek = cJ
	el = cK
	em = cL
	en = cM
	eo = cN
	ep = cO
	eq = cP
bj:
	l3 = m.G1
	if l3 == 0 {
		goto bm
	}
	cQ = at
	cR = gw
	es = gx
	cS = gy
	cT = gz
bn:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(f == 22) != 0 {
		goto bo
	}
bp:
	l8 = m.G1
	if l8 == 0 {
		goto bq
	}
	aJ = cQ
	cU = cR
	cV = es
	bo = cS
	cW = cT
	cX = ek
	cY = el
	cZ = em
	c0 = en
	c1 = eo
	c2 = ep
	c3 = eq
br:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(f == 23) != 0 {
		goto bs
	}
bt:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(f == 24) != 0 {
		goto bu
	}
	gA = cV
bv:
	U = aJ
	Z = cU
	P = gA
	z = b
	aK = bo
	aL = cW
	au = cX
	aM = cY
	aN = cZ
	aO = c0
	aP = c1
	aQ = c2
	aR = c3
c:
	me = m.G1
	if me == 0 {
		goto bw
	}
	eu = U
	ev = Z
	ew = aK
	ex = aL
bx:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(f == 25) != 0 {
		goto by
	}
	gM = P
bz:
	c7 = gM
	c8 = z
d:
	mW = m.G1
	if mW == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 52
	gR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(B)))
	gT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gY = *(*int32)(unsafe.Add(a, uint32(B)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	g2 = *(*int32)(unsafe.Add(a, uint32(B)+44))
	g3 = *(*int32)(unsafe.Add(a, uint32(B)+48))
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = gS
	ay = g4
	eE = gT
	eF = gU
	eG = gV
	ab = gW
	eH = gX
	ac = gY
	ad = gZ
	ae = g0
	af = g1
	v = g3
	w = g2
	goto t
a:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = u
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = s
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 52
	m.StepsLeft = c
	return 0
u:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	f = hb
	goto v
w:
	hd = m.G0
	eI = hd - 128
	m.G0 = eI
	eJ = e + 196
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ag = eJ
	b = eI
	V = eK - 52
	Q = eK
	goto x
y:
	switch V {
	case 0:
		aY = ay
		bw = ag
		fa = V
		fb = ab
		fc = Q
		fd = ac
		dp = ad
		dq = ae
		ai = af
		goto G
	case 1:
		d = e
		fN = ay
		bN = ag
		dH = V
		dI = ab
		dJ = Q
		dK = ac
		dL = ad
		E = ae
		F = af
		goto al
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		bn = e
		cF = ay
		cG = ag
		cH = V
		cI = ab
		cJ = Q
		cK = ac
		cL = ad
		cM = ae
		cN = af
		cO = v
		cP = w
		goto f
	case 16:
		bm = e
		cu = ay
		cv = ag
		cw = V
		cx = ab
		cy = Q
		cz = ac
		cA = ad
		cB = ae
		cC = af
		cD = v
		cE = w
		goto bg
	default:
	}
	hf = base.B2i32(Q != 154)
	if Q != 154 {
		bn = e
		cF = hf
		cG = ag
		cH = V
		cI = ab
		cJ = Q
		cK = ac
		cL = ad
		cM = ae
		cN = af
		cO = v
		cP = w
		goto f
	}
	eL = e + 28
	hg = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = 1
	eN = hg + eM
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN
	hh = *(*int32)(unsafe.Add(a, uint32(e+204)))
	eO = *(*int32)(unsafe.Add(a, uint32(e+200)))
	eP = hh - eO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eP
	hi = *(*int32)(unsafe.Add(a, uint32(e+172)))
	eQ = eO - hi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eQ
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e+477))))
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	eS = e + 416
	m8 = *(*int64)(unsafe.Add(a, uint32(eS)))
	*(*int64)(unsafe.Add(a, uint32(b))) = m8
	if eR == eM {
		goto bB
	}
	eT = 0
bC:
	if eR == 255 {
		goto bD
	}
	eU = eT
bE:
	aS = 0
	bp = eU
	bq = hj
	az = eS
	br = eN
	aT = b + 32
	aU = b + 24
	aV = b + 16
	aW = b + 8
	goto z
bB:
	eT = 18
	goto bC
bD:
	eU = 32
	goto bE
A:
	da = 0
	hl = m.G1
	if hl == 2 {
		goto bF
	}
	bs = bq
	db = br
	dc = bp
	dd = aT
	de = aU
	df = aV
	dg = aW
	dh = b
	eW = da
bG:
	hz = m.G1
	if hz == 2 {
		goto bH
	}
	eX = da
bI:
	hG = m.G1
	if hG == 0 {
		goto bJ
	}
	ah = eW
	eZ = da
bK:
	hH = m.G1
	if hH == 0 {
		goto bL
	}
bM:
	hJ = m.G1
	e2 = 0
	if base.B2i32(hJ == e2)|base.B2i32(eX == e2) != 0 {
		goto bN
	}
	e3 = ah
bO:
	L = e3
bP:
	hM = m.G1
	if hM == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hX = m.G1
	if hX == 1 {
		g = e
		h = aS
		i = bp
		j = b
		k = bq
		l = az
		n = br
		o = aT
		p = aU
		q = aV
		r = aW
		s = v
		t = w
		u = 0
		goto a
	}
	aX = e4
	goto B
bF:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 36
	hp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(R)))
	hr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(R)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(R)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+28))
	hx = *(*int32)(unsafe.Add(a, uint32(R)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bs = hq
	db = hy
	dc = hr
	dd = hs
	de = ht
	df = hu
	dg = hv
	dh = hw
	eW = hx
	goto bG
bR:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = de
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = df
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = dg
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = ah
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 36
	e4 = 0
	goto g
bH:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	eX = hF
	goto bI
bJ:
	eY = *(*int32)(unsafe.Add(a, uint32(bs)))
	ah = eY
	eZ = base.B2i32(eY == 0)
	goto bK
bL:
	if eZ != 0 {
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	di = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	e0 = hI - di
	e1 = ah + di
	bt = (-12 - e1) & 3
	if uint32(e0) < uint32(bt) {
		goto h
	}
	if !(uint32(e0-bt) < 48) {
		*(*int32)(unsafe.Add(a, uint32(ah+8))) = bt + di + 48
		L = bt + (e1 + 12)
		goto bP
	}
h:
	goto bM
bN:
	m.StepsLeft = c - 1
	hK = Fn9069(m, bs, 48, 4)
	a = m.M
	c = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto bR
	}
	e3 = hK
	goto bO
bQ:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = db
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(dc)
	hN = 142
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(hN)
	m9 = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = nd
	e4 = L
	goto g
C:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(e+420))) = e5
	*(*int32)(unsafe.Add(a, uint32(az))) = 18097944
	e6 = *(*int32)(unsafe.Add(a, uint32(e+456)))
	if e6 == e5 {
		bu = aS
		bv = az
		goto e
	}
	if e6 == 18089760 {
		goto bS
	}
	dj = 18089772
	hZ = *(*int32)(unsafe.Add(a, uint32(e+336)))
	if dj != hZ {
		bu = aS
		bv = dj
		goto e
	}
	bu = 8
	bv = dj
e:
	dk = aX + 2
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	e8 = e7 | bu
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(e8)
	dl = e8
	dm = e7
	dn = bv
	do = dk
	goto D
bS:
	bu = 4
	bv = az
	goto e
E:
	m.StepsLeft = c - 1
	Fn9258(m, e)
	a = m.M
	c = m.StepsLeft
	e9 = 1
	h1 = m.G1
	if h1 == e9 {
		g = e
		h = dl
		i = aX
		j = b
		k = dm
		l = dn
		n = do
		o = aT
		p = aU
		q = aV
		r = aW
		s = v
		t = w
		u = e9
		goto a
	}
	goto F
H:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(e+456))) = dr
	fe = e + 44
	h4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 1
	ds = e + 56
	h5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr
	dt = ds
	aj = h4
	aZ = dr
	ak = h5
	goto I
J:
	m.StepsLeft = c - 1
	Fn9258(m, e)
	a = m.M
	c = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		g = e
		h = aY
		i = bw
		j = b
		k = dt
		l = aj
		n = aZ
		o = ak
		p = dp
		q = dq
		r = ai
		s = v
		t = w
		u = 2
		goto a
	}
	goto K
L:
	h9 = *(*int32)(unsafe.Add(a, uint32(e+192)))
	ff = *(*int32)(unsafe.Add(a, uint32(bw)))
	ia = *(*int32)(unsafe.Add(a, uint32(e+188)))
	a0 = ff
	W = ia
	bx = base.B2i32(5 < uint32(ff))
	al = h9
	goto M
N:
	if bx == 0 {
		goto bT
	}
	fg = bx
bU:
	by = (aY + 1) & 65535
	dv = fg
	goto O
bT:
	du = int32(1) << (uint(a0) % 32) & 50
	if du != 0 {
		fl = aY
		a1 = a0
		N = aZ
		bz = du
		goto T
	}
	fg = du
	goto bU
P:
	m.StepsLeft = c - 1
	id = Fn9259(m, e, 14, by)
	a = m.M
	c = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = e
		h = by
		i = a0
		j = b
		k = W
		l = aj
		n = aZ
		o = ak
		p = dv
		q = al
		r = ai
		s = v
		t = w
		u = 3
		goto a
	}
	fh = id
	goto Q
R:
	fi = e + 196
	ih = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = fi
	fk = ih
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = aj
	*(*int32)(unsafe.Add(a, uint32(e+56))) = ak
	a2 = base.B2i32(a1 != 4)
	goto V
W:
	fm = ij
	goto X
Y:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(f == 4) != 0 {
		goto bV
	}
bW:
	im = m.G1
	if im == 0 {
		fq = a2
		fr = a1
		fs = aj
		ft = ak
		goto ag
	}
	goto Z
bV:
	m.StepsLeft = c - 1
	Fn9258(m, e)
	a = m.M
	c = m.StepsLeft
	il = m.G1
	if il == 1 {
		g = e
		h = a2
		i = a1
		j = b
		k = W
		l = aj
		n = N
		o = ak
		p = bz
		q = al
		r = ai
		s = v
		t = w
		u = 4
		goto a
	}
	goto bW
aa:
	fn = *(*int32)(unsafe.Add(a, uint32(e+192)))
	io = *(*int32)(unsafe.Add(a, uint32(e+172)))
	bA = e + 4
	bB = fn
	bC = e + 276
	bD = fn - io
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn9114(m, bA, bC, bD, 0, 74)
	a = m.M
	c = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		g = e
		h = bA
		i = bB
		j = b
		k = W
		l = bC
		n = N
		o = bD
		p = bz
		q = al
		r = ai
		s = v
		t = w
		u = 5
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e+184))) = 0
	fo = e + 188
	*(*int32)(unsafe.Add(a, uint32(fo))) = bB
	fp = fo
	goto af
ah:
	if N != 0 {
		goto bX
	}
bY:
	C = 0
b:
	fz = e + 28
	iH = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = iH + 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(e+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fB - W
	fC = *(*int32)(unsafe.Add(a, uint32(e+172)))
	dx = W - fC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al - W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	fD = *(*int32)(unsafe.Add(a, uint32(e+188)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB - fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fD - fC
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	ne = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ng
	bF = iI
	bG = C
	bH = fA
	bI = b + 56
	bJ = b + 48
	bK = b + 40
	dy = dx
	goto ai
bZ:
	fu = N + 20
	iu = *(*int32)(unsafe.Add(a, uint32(fu)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	fv = 2
	fw = iv + fv
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	ix = iw & 65534
	*(*uint16)(unsafe.Add(a, uint32(fw))) = uint16(ix)
	K = 0
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(N+fv))))
	if iy&8 != 0 {
		C = K
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(fu)))
	fx = *(*int32)(unsafe.Add(a, uint32(iz)))
	if fx == 0 {
		C = K
		goto b
	}
	am = fx
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if dw != 11 {
		goto b1
	}
	iA = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if iA != 0 {
		C = K
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(am+32)))
	if iB != 0 {
		C = K
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(am+36)))
	if iC != 0 {
		C = K
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(am+24)))
	if bE == 0 {
		C = K
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	if iD != 1 {
		C = K
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bE+2))))
	if iE&8 != 0 {
		C = K
		goto b
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	fy = *(*int32)(unsafe.Add(a, uint32(iF)))
	if fy != 0 {
		am = fy
		goto b0
	}
	C = K
	goto b
bX:
	it = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if it == 1 {
		goto bZ
	}
	goto bY
i:
	C = 4
	goto b
b2:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	if iG&16 == 0 {
		C = K
		goto b
	}
	goto i
b1:
	if dw == 86 {
		goto b2
	}
	if dw == 142 {
		goto i
	}
	C = K
	goto b
aj:
	iK = m.G1
	if iK == 2 {
		goto b3
	}
	dz = bK
	fE = A
	dA = bG
	bL = bF
	dB = bH
	dC = bI
	dD = bJ
	dE = N
b4:
	iX = m.G1
	if iX == 2 {
		goto b5
	}
	fF = A
b6:
	i4 = m.G1
	if i4 == 0 {
		goto b7
	}
	an = fE
	fH = A
b8:
	i5 = m.G1
	if i5 == 0 {
		goto b9
	}
ca:
	i7 = m.G1
	fK = 0
	if base.B2i32(i7 == fK)|base.B2i32(fF == fK) != 0 {
		goto cb
	}
	fL = an
cc:
	T = fL
cd:
	ja = m.G1
	if ja == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jl = m.G1
	if jl == 1 {
		g = bF
		h = bG
		i = bH
		j = b
		k = bI
		l = bJ
		n = N
		o = bK
		p = dy
		q = al
		r = ai
		s = v
		t = w
		u = 6
		goto a
	}
	dG = fM
	goto ak
b3:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 32
	iO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(X)))
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(X)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(X)+16))
	iT = *(*int32)(unsafe.Add(a, uint32(X)+20))
	iU = *(*int32)(unsafe.Add(a, uint32(X)+28))
	iV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(X)+24))
	dz = iW
	fE = iU
	dA = iQ
	bL = iP
	dB = iV
	dC = iR
	dD = iS
	dE = iT
	goto b4
cf:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = dz
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = an
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 32
	fM = 0
	goto j
b5:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	fF = i3
	goto b6
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(bL)))
	an = fG
	fH = base.B2i32(fG == 0)
	goto b8
b9:
	if fH != 0 {
		goto k
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(an+8)))
	fI = i6 - dF
	fJ = an + dF
	bM = (-12 - fJ) & 3
	if uint32(fI) < uint32(bM) {
		goto k
	}
	if !(uint32(fI-bM) < 36) {
		*(*int32)(unsafe.Add(a, uint32(an+8))) = bM + dF + 36
		T = bM + (fJ + 12)
		goto cd
	}
k:
	goto ca
cb:
	m.StepsLeft = c - 1
	i8 = Fn9069(m, bL, 36, 4)
	a = m.M
	c = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		goto cf
	}
	fL = i8
	goto cc
ce:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dB
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(dA)
	jb = 48
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(jb)
	nh = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(T)+28)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = nj
	fM = T
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 1
	fO = d + 456
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	dM = fO
	goto an
ao:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		g = d
		h = dM
		i = bN
		j = b
		k = dH
		l = dI
		n = dJ
		o = dK
		p = dL
		q = E
		r = F
		s = v
		t = w
		u = 7
		goto a
	}
	goto ap
aq:
	fP = d + 192
	jr = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	fR = d + 188
	js = *(*int32)(unsafe.Add(a, uint32(fR)))
	y = js
	O = fQ
	G = d + 184
	H = fR
	x = jr
	I = fP
	J = fQ - 26
	goto ar
as:
	switch J {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 41, 42, 44:
		ge = O
		cg = G
		ch = H
		gf = I
		gg = J
		d9 = E
		ea = F
		eb = v
		ec = w
		goto a5
	case 15:
		b5 = O
		aG = G
		bc = H
		bd = I
		be = J
		bf = E
		bg = F
		bh = v
		bi = w
		goto aT
	case 37:
		dO = O
		goto ay
	case 43:
		b6 = O
		b7 = G
		b8 = H
		b9 = I
		ca = J
		cb = E
		cc = F
		cd = v
		ce = w
		goto aY
	case 45:
		b4 = O
		aF = G
		a5 = H
		a6 = I
		a7 = J
		a8 = E
		a9 = F
		ba = v
		bb = w
		goto aO
	default:
		cf = O
		d1 = G
		d2 = H
		d3 = I
		d4 = J
		d5 = E
		d6 = F
		d7 = v
		d8 = w
		goto a2
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		g = d
		h = y
		i = O
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 8
		goto a
	}
	goto av
aw:
	m.StepsLeft = c - 1
	jx = Fn9317(m, d, G)
	a = m.M
	c = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		g = d
		h = y
		i = O
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 9
		goto a
	}
	dN = jx
	goto ax
az:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		g = d
		h = y
		i = dO
		j = b
		k = G
		l = H
		n = x
		o = I
		p = J
		q = E
		r = F
		s = v
		t = w
		u = 10
		goto a
	}
	goto aA
aB:
	fS = d + 28
	jD = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = jD + 1
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(I)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	fV = fU - bO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	jE = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO - jE
	fW = d + 32
	jF = *(*int32)(unsafe.Add(a, uint32(fW)))
	jG = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = bO
	ao = fU
	aA = jG
	bP = fV
	aB = fW
	aC = fT
	bQ = base.B2i32(jF != bO)
	goto aC
aD:
	if bQ != 0 {
		goto cg
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if jI == ao {
		fX = d + 40
		jJ = *(*int32)(unsafe.Add(a, uint32(fX)))
		f2 = fX
		a4 = jJ
		bX = bQ
		bY = v
		bZ = w
		goto aJ
	}
cg:
	bR = d + 40
	bS = d + 364
	bT = d + 4
	goto aE
aF:
	jL = m.G1
	if jL == 2 {
		goto ch
	}
	bV = bT
	dP = bS
	dQ = a3
	dR = bP
ci:
	jU = m.G1
	jV = m.G1
	if jV == 2 {
		goto cj
	}
	fY = 0
ck:
	if base.B2i32(jU == 0)|base.B2i32(fY == 0) != 0 {
		goto cl
	}
	f0 = bV
cm:
	j4 = m.G1
	if j4 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ke = m.G1
	if ke == 1 {
		g = d
		h = y
		i = a3
		j = b
		k = ao
		l = aA
		n = x
		o = bP
		p = aB
		q = aC
		r = bR
		s = bS
		t = bT
		u = 11
		goto a
	}
	dS = f1
	goto aG
ch:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 16
	jP = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	jR = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bV = jQ
	dP = jR
	dQ = jS
	dR = jT
	goto ci
co:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = fZ
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dR
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	f1 = 0
	goto l
cj:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	fY = j1
	goto ck
cl:
	fZ = 0
	m.StepsLeft = c - 1
	j2 = Fn9108(m, bV, dP, dQ, dR, fZ)
	a = m.M
	c = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		goto co
	}
	f0 = j2
	goto cm
cn:
	f1 = f0
	goto l
aH:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dS
	*(*int32)(unsafe.Add(a, uint32(d+36))) = ao
	*(*int32)(unsafe.Add(a, uint32(aB))) = a3
	goto aI
aK:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nk
	b0 = b + 88
	goto aL
aM:
	b1 = 0
	ki = m.G1
	if ki == 2 {
		goto cp
	}
	b2 = aA
	dT = aC
	dU = b0
	dV = a4
	f3 = b1
	dW = b1
cq:
	kt = m.G1
	if kt == 2 {
		goto cr
	}
	f4 = b1
cs:
	kA = m.G1
	if kA == 0 {
		goto ct
	}
	ap = f3
	f6 = b1
cu:
	kB = m.G1
	if kB == 0 {
		goto cv
	}
cw:
	kD = m.G1
	f9 = 0
	if base.B2i32(kD == f9)|base.B2i32(f4 == f9) != 0 {
		goto cx
	}
	ga = ap
cy:
	aq = ga
cz:
	kG = m.G1
	if kG == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kR = m.G1
	if kR == 1 {
		g = d
		h = y
		i = b0
		j = b
		k = ao
		l = aA
		n = x
		o = a4
		p = aB
		q = aC
		r = bX
		s = bY
		t = bZ
		u = 12
		goto a
	}
	dY = gb
	goto aN
cp:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 24
	km = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(aD)))
	ko = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	kp = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	ks = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b2 = kn
	dT = ks
	dU = kp
	dV = kq
	f3 = kr
	dW = ko
	goto cq
cB:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 0
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = ap
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 24
	gb = 0
	goto m
cr:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	f4 = kz
	goto cs
ct:
	f5 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ap = f5
	f6 = base.B2i32(f5 == 0)
	goto cu
cv:
	if f6 != 0 {
		goto n
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	f7 = kC - dX
	f8 = ap + dX
	b3 = (-12 - f8) & 3
	if uint32(f7) < uint32(b3) {
		goto n
	}
	if !(uint32(f7-b3) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ap+8))) = b3 + dX + 20
		aq = b3 + (f8 + 12)
		goto cz
	}
n:
	goto cw
cx:
	m.StepsLeft = c - 1
	kE = Fn9069(m, b2, 20, 4)
	a = m.M
	c = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto cB
	}
	ga = kE
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = dV
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dT
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(dW)
	kH = 63
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(kH)
	nl = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = nl
	gb = aq
	goto m
aP:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		g = d
		h = y
		i = b4
		j = b
		k = aF
		l = a5
		n = x
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = bb
		u = 13
		goto a
	}
	goto aQ
aR:
	m.StepsLeft = c - 1
	kW = Fn9318(m, d, aF)
	a = m.M
	c = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		g = d
		h = y
		i = b4
		j = b
		k = aF
		l = a5
		n = x
		o = a6
		p = a7
		q = a8
		r = a9
		s = ba
		t = bb
		u = 14
		goto a
	}
	dZ = kW
	goto aS
aU:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		g = d
		h = y
		i = b5
		j = b
		k = aG
		l = bc
		n = x
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = bi
		u = 15
		goto a
	}
	goto aV
aW:
	m.StepsLeft = c - 1
	k2 = Fn9313(m, d, aG)
	a = m.M
	c = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		g = d
		h = y
		i = b5
		j = b
		k = aG
		l = bc
		n = x
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = bi
		u = 16
		goto a
	}
	d0 = k2
	goto aX
aZ:
	m.StepsLeft = c - 1
	Fn9258(m, d)
	a = m.M
	c = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		g = d
		h = y
		i = b6
		j = b
		k = b7
		l = b8
		n = x
		o = b9
		p = ca
		q = cb
		r = cc
		s = cd
		t = ce
		u = 17
		goto a
	}
	goto a0
a3:
	gc = base.B2i32(cf == 128)
	if cf == 128 {
		aJ = d
		cU = y
		cV = gc
		bo = d1
		cW = d2
		cX = x
		cY = d3
		cZ = d4
		c0 = d5
		c1 = d6
		c2 = d7
		c3 = d8
		goto br
	}
	gd = gc
	goto a4
a6:
	la = *(*int32)(unsafe.Add(a, uint32(d+172)))
	ci = d + 4
	cj = d + 276
	ck = x - la
	goto a7
a8:
	m.StepsLeft = c - 1
	Fn9114(m, ci, cj, ck, 0, 75)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		g = d
		h = y
		i = ci
		j = b
		k = cg
		l = ch
		n = x
		o = cj
		p = ck
		q = d9
		r = ea
		s = eb
		t = ec
		u = 18
		goto a
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	*(*int32)(unsafe.Add(a, uint32(ch))) = x
	goto bb
bc:
	lf = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lg = *(*int32)(unsafe.Add(a, uint32(d+192)))
	gk = d + 28
	lh = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = lh + 1
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lg - lf
	li = *(*int32)(unsafe.Add(a, uint32(d)))
	nm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nm
	cr = li
	bj = b + 80
	bk = gl
	goto bd
be:
	bl = 0
	lk = m.G1
	if lk == 2 {
		goto cC
	}
	cs = cr
	ed = bk
	ee = bj
	ef = bl
	gm = bl
	eg = bl
cD:
	lv = m.G1
	if lv == 2 {
		goto cE
	}
	gn = bl
cF:
	lC = m.G1
	if lC == 0 {
		goto cG
	}
	ar = gm
	gq = bl
cH:
	lD = m.G1
	if lD == 0 {
		goto cI
	}
cJ:
	lF = m.G1
	gt = 0
	if base.B2i32(lF == gt)|base.B2i32(gn == gt) != 0 {
		goto cK
	}
	gu = ar
cL:
	as = gu
cM:
	lI = m.G1
	if lI == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lT = m.G1
	if lT == 1 {
		g = d
		h = y
		i = cr
		j = b
		k = bj
		l = bk
		n = x
		o = cl
		p = cm
		q = cn
		r = co
		s = cp
		t = cq
		u = 19
		goto a
	}
	ei = gv
	goto bf
cC:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 24
	lo = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(aH)))
	lq = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	lu = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cs = lp
	ed = lu
	ee = lr
	ef = ls
	gm = lt
	eg = lq
	goto cD
cO:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cs
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = ar
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 24
	gv = 0
	goto o
cE:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	gn = lB
	goto cF
cG:
	gp = *(*int32)(unsafe.Add(a, uint32(cs)))
	ar = gp
	gq = base.B2i32(gp == 0)
	goto cH
cI:
	if gq != 0 {
		goto p
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	gr = lE - eh
	gs = ar + eh
	ct = (-12 - gs) & 3
	if uint32(gr) < uint32(ct) {
		goto p
	}
	if !(uint32(gr-ct) < 20) {
		*(*int32)(unsafe.Add(a, uint32(ar+8))) = ct + eh + 20
		as = ct + (gs + 12)
		goto cM
	}
p:
	goto cJ
cK:
	m.StepsLeft = c - 1
	lG = Fn9069(m, cs, 20, 4)
	a = m.M
	c = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto cO
	}
	gu = lG
	goto cL
cN:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ed
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(eg)
	lJ = 51
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(lJ)
	nn = *(*int64)(unsafe.Add(a, uint32(ee)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = nn
	gv = as
	goto o
bh:
	m.StepsLeft = c - 1
	lW = Fn9295(m, bm, cu, 0)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		g = bm
		h = cu
		i = cv
		j = b
		k = cw
		l = cx
		n = cy
		o = cz
		p = cA
		q = cB
		r = cC
		s = cD
		t = cE
		u = 20
		goto a
	}
	ej = lW
	goto bi
bk:
	m.StepsLeft = c - 1
	Fn9258(m, bn)
	a = m.M
	c = m.StepsLeft
	l2 = m.G1
	if l2 == 1 {
		g = bn
		h = cF
		i = cG
		j = b
		k = cH
		l = cI
		n = cJ
		o = cK
		p = cL
		q = cM
		r = cN
		s = cO
		t = cP
		u = 21
		goto a
	}
	goto bl
bm:
	er = *(*int32)(unsafe.Add(a, uint32(at+188)))
	l4 = *(*int32)(unsafe.Add(a, uint32(at+172)))
	l5 = *(*int32)(unsafe.Add(a, uint32(at+192)))
	cQ = l5 - er
	cR = at + 4
	es = er
	cS = at + 276
	cT = er - l4
	goto bn
bo:
	m.StepsLeft = c - 1
	Fn9114(m, cR, cS, cT, cQ, 40)
	a = m.M
	c = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		g = cQ
		h = cR
		i = es
		j = b
		k = cS
		l = cT
		n = ek
		o = el
		p = em
		q = en
		r = eo
		s = ep
		t = eq
		u = 22
		goto a
	}
	goto bp
bq:
	c7 = 0
	c8 = b
	goto d
bs:
	m.StepsLeft = c - 1
	Fn9258(m, aJ)
	a = m.M
	c = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		g = aJ
		h = cU
		i = cV
		j = b
		k = bo
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = 23
		goto a
	}
	goto bt
bu:
	m.StepsLeft = c - 1
	mc = Fn9315(m, aJ, bo)
	a = m.M
	c = m.StepsLeft
	md = m.G1
	if md == 1 {
		g = aJ
		h = cU
		i = cV
		j = b
		k = bo
		l = cW
		n = cX
		o = cY
		p = cZ
		q = c0
		r = c1
		s = c2
		t = c3
		u = 24
		goto a
	}
	gA = mc
	goto bv
bw:
	gB = U + 28
	mf = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = mf + 1
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	*(*int32)(unsafe.Add(a, uint32(z)+116)) = au - Z
	mg = *(*int32)(unsafe.Add(a, uint32(U+172)))
	et = Z - mg
	*(*int32)(unsafe.Add(a, uint32(z)+112)) = et
	*(*int32)(unsafe.Add(a, uint32(z)+120)) = et
	mh = *(*int32)(unsafe.Add(a, uint32(P+12)))
	mi = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(z)+124)) = mh + mi - et
	mj = *(*int32)(unsafe.Add(a, uint32(U)))
	no = *(*int64)(unsafe.Add(a, uint32(z)+112))
	*(*int64)(unsafe.Add(a, uint32(z)+64)) = no
	np = *(*int64)(unsafe.Add(a, uint32(z)+120))
	*(*int64)(unsafe.Add(a, uint32(z)+72)) = np
	eu = mj
	ev = z + 72
	ew = gC
	ex = z - -64
	goto bx
by:
	c4 = 0
	ml = m.G1
	if ml == 2 {
		goto cP
	}
	ey = P
	gD = c4
	c5 = eu
	ez = ew
	eA = ev
	eB = ex
	eC = c4
cQ:
	mx = m.G1
	if mx == 2 {
		goto cR
	}
	gE = c4
cS:
	mE = m.G1
	if mE == 0 {
		goto cT
	}
	aw = gD
	gG = c4
cU:
	mF = m.G1
	if mF == 0 {
		goto cV
	}
cW:
	mH = m.G1
	gJ = 0
	if base.B2i32(mH == gJ)|base.B2i32(gE == gJ) != 0 {
		goto cX
	}
	gK = aw
cY:
	aa = gK
cZ:
	mK = m.G1
	if mK == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mV = m.G1
	if mV == 1 {
		g = eu
		h = ev
		i = P
		j = z
		k = ew
		l = ex
		n = au
		o = aM
		p = aN
		q = aO
		r = aP
		s = aQ
		t = aR
		u = 25
		goto a
	}
	gM = gL
	goto bz
cP:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 28
	mp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(av)))
	mr = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(av)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(av)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(av)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ey = mw
	gD = mu
	c5 = mq
	ez = mv
	eA = ms
	eB = mt
	eC = mr
	goto cQ
c1:
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = 0
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 4
	mR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c5
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = eB
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = ey
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = aw
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 28
	gL = 0
	goto q
cR:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	gE = mD
	goto cS
cT:
	gF = *(*int32)(unsafe.Add(a, uint32(c5)))
	aw = gF
	gG = base.B2i32(gF == 0)
	goto cU
cV:
	if gG != 0 {
		goto r
	}
	mG = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	gH = mG - eD
	gI = aw + eD
	c6 = (-12 - gI) & 3
	if uint32(gH) < uint32(c6) {
		goto r
	}
	if !(uint32(gH-c6) < 28) {
		*(*int32)(unsafe.Add(a, uint32(aw+8))) = c6 + eD + 28
		aa = c6 + (gI + 12)
		goto cZ
	}
r:
	goto cW
cX:
	m.StepsLeft = c - 1
	mI = Fn9069(m, c5, 28, 4)
	a = m.M
	c = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		goto c1
	}
	gK = mI
	goto cY
c0:
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = ey
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ez
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(eC)
	mL = 49
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(mL)
	nq = *(*int64)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = nr
	gL = aa
	goto q
bA:
	m.G0 = c8 + 128
	m.StepsLeft = c
	return c7
}
